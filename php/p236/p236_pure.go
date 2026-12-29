//go:build !arm64 && !amd64

package p236
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p235"
"math"
"unsafe"
)
func Fn197(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,Q,c,o,R,p,S,f,T,q,U,V,r,s,t,u int32
var W,v,X,w,Y,Z,aa,e,g,ab,b,ac,h,x,y,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am int32
var i,j,z,A,B,C,D,k,E,F,G,d,an,ao,H,ap int64
var l,aq,ar,I,J,K,L,N,O,P,as int64
var at float64
n=0
Q=m.G0
c=Q-32
m.G0=c
o=1
R= *_i32(a,uint32(l0)+28)
if R!=o{goto e
}
f=l0+48
T=int32(*_u8(a,uint32(l0)+56))
if T&254==4{goto f
}
q=1
U=Fn11530(m,f,c+28,q)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto c
}
r=f
s=9
t=q
u=22
g:Fn11503(m,s,t,0,u,r)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:m.G0=c+32
return
c:v= *_i32(a,uint32(l0)+16)
X= *(*int32)(unsafe.Add(a,_consts[0]))
if v!=0{goto h
}
w=X
i:Y=Fn11547(m,c+8,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto b
}
aa= *_i32(a,uint32(c)+8)
e=aa-8
g= *_i32(a,uint32(c)+28)
ab=int32(*_u8(a,uint32(g)+8))
if ab==4{goto j
}
at= *_f64(a,uint32(g))
aj=Fn188(m,e,at)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto d
}
Fn13803(m,c+8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
e:p=1
Fn11502(m,p,p)
a=m.M
S=m.ExcPending
if S==0{r=n
s=o
t=n
u=0
goto g
}
a:return
f: *_i32(a,uint32(c)+28)=f
goto c
h:w=v
goto i
d: *_i32(a,uint32(l1)+8)=776
am= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1))=am
goto b
j:i= *_i64(a,uint32(g))
b=Fn368(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+216)=1
*_i32(a,uint32(e))=b
h=0
*_i32(a,uint32(b)+212)=h
*_i64(a,uint32(b)+204)=4294967297
*_i64(a,uint32(b)+176)=i
*_i32(a,uint32(b)+68)=h
*_i32(a,uint32(b)+56)=h
j=86400
z=base.I64_div_s(i,j)
A=i-z*j
B=A>>63
C=B&j+A
x=base.I32_wrap_i64(C)
y=60
ad=base.I32_rem_u_s(x,y)
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(ad)
ae=base.I32_div_u_s(x,int32(3600))
D=base.I64_extend_i32_u(ae)
*_i64(a,uint32(b)+24)=D
af=base.I32_div_s(base.I32_wrap_i64(D*4294963696+C),y)
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(af)
k=z+B
E=k+719468
if k< -719468{goto k
}
F=E
l:G=base.I64_div_s(F,int64(146097))
d=G*-146097+E
an=base.I64_div_u_s(d,int64(36524))
ao=base.I64_div_u_s(d,int64(146096))
H=1460
ap=base.I64_div_u_s(d,H)
l=d+an-(ao+ap)
aq=base.I64_div_u_s(l,H)
ar=base.I64_div_u_s(l,int64(36500))
I=base.I64_div_u_s(l,int64(365))
J=d-aq+ar+I*-365
K=J*5+2
if uint64(K)<1530{goto m
}
L= -9
n:N=153
O=base.I64_div_u_s(K,N)
P=L+O
*_i64(a,uint32(b)+8)=P
as=base.I64_div_u_s(O*N+2,int64(5))
*_i64(a,uint32(b)+16)=J-as+1
*_i64(a,uint32(b))=base.I64_extend_i32_u(base.B2i32(P<3))+(I+G*400)
ag= *_i32(a,uint32(e))
Fn387(m,ag,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(e))
*_i64(a,uint32(ai)+48)=0
goto d
k:F=k+573372
goto l
m:L=3
goto n
}
func Fn200(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,Q,c,o,R,p,S,f,T,q,U,V,r,s,t,u int32
var W,v,X,w,Y,Z,aa,e,g,ab,b,ac,h,x,y,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am int32
var i,j,z,A,B,C,D,k,E,F,G,d,an,ao,H,ap int64
var l,aq,ar,I,J,K,L,N,O,P,as int64
var at float64
n=0
Q=m.G0
c=Q-32
m.G0=c
o=1
R= *_i32(a,uint32(l0)+28)
if R!=o{goto e
}
f=l0+48
T=int32(*_u8(a,uint32(l0)+56))
if T&254==4{goto f
}
q=1
U=Fn11530(m,f,c+28,q)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto c
}
r=f
s=9
t=q
u=22
g:Fn11503(m,s,t,0,u,r)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:m.G0=c+32
return
c:v= *_i32(a,uint32(l0)+16)
X= *(*int32)(unsafe.Add(a,_consts[1]))
if v!=0{goto h
}
w=X
i:Y=Fn11547(m,c+8,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto b
}
aa= *_i32(a,uint32(c)+8)
e=aa-8
g= *_i32(a,uint32(c)+28)
ab=int32(*_u8(a,uint32(g)+8))
if ab==4{goto j
}
at= *_f64(a,uint32(g))
aj=Fn188(m,e,at)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto d
}
Fn13803(m,c+8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
e:p=1
Fn11502(m,p,p)
a=m.M
S=m.ExcPending
if S==0{r=n
s=o
t=n
u=0
goto g
}
a:return
f: *_i32(a,uint32(c)+28)=f
goto c
h:w=v
goto i
d: *_i32(a,uint32(l1)+8)=776
am= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1))=am
goto b
j:i= *_i64(a,uint32(g))
b=Fn368(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+216)=1
*_i32(a,uint32(e))=b
h=0
*_i32(a,uint32(b)+212)=h
*_i64(a,uint32(b)+204)=4294967297
*_i64(a,uint32(b)+176)=i
*_i32(a,uint32(b)+68)=h
*_i32(a,uint32(b)+56)=h
j=86400
z=base.I64_div_s(i,j)
A=i-z*j
B=A>>63
C=B&j+A
x=base.I32_wrap_i64(C)
y=60
ad=base.I32_rem_u_s(x,y)
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(ad)
ae=base.I32_div_u_s(x,int32(3600))
D=base.I64_extend_i32_u(ae)
*_i64(a,uint32(b)+24)=D
af=base.I32_div_s(base.I32_wrap_i64(D*4294963696+C),y)
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(af)
k=z+B
E=k+719468
if k< -719468{goto k
}
F=E
l:G=base.I64_div_s(F,int64(146097))
d=G*-146097+E
an=base.I64_div_u_s(d,int64(36524))
ao=base.I64_div_u_s(d,int64(146096))
H=1460
ap=base.I64_div_u_s(d,H)
l=d+an-(ao+ap)
aq=base.I64_div_u_s(l,H)
ar=base.I64_div_u_s(l,int64(36500))
I=base.I64_div_u_s(l,int64(365))
J=d-aq+ar+I*-365
K=J*5+2
if uint64(K)<1530{goto m
}
L= -9
n:N=153
O=base.I64_div_u_s(K,N)
P=L+O
*_i64(a,uint32(b)+8)=P
as=base.I64_div_u_s(O*N+2,int64(5))
*_i64(a,uint32(b)+16)=J-as+1
*_i64(a,uint32(b))=base.I64_extend_i32_u(base.B2i32(P<3))+(I+G*400)
ag= *_i32(a,uint32(e))
Fn387(m,ag,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(e))
*_i64(a,uint32(ai)+48)=0
goto d
k:F=k+573372
goto l
m:L=3
goto n
}
func Fn566(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,q,c,e,r,s,t,u,f,v,w,x,y,g,z,k int32
var A,b,B,C,l,D,n,E,F,o,G,h,p,i,H,I int32
var J,K,d int32
j=0
q=m.G0
c=q-4096
m.G0=c
e= *_i32(a,uint32(l0)+16)
if uint32(e)<8{goto c
}
r= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(l0+23))
if r^1701603686|(s^791624293)!=0{goto c
}
t=Fn493(m,l0+20,e,c,l1,1,l2,l3,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{d=j
goto b
}
f=Fn17250(m,c,8685424)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if f==0{goto f
}
x=Fn601(m,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
p=f
i=x
g:H=Fn17198(m,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto h
}
d:if i!=0{d=i
goto b
}
i:Fn492(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=0
b:m.G0=c+4096
return d
c:g=Fn17258(m,l0+20,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if g==0{goto i
}
k=0
A=m.G0
b=A-16
m.G0=b
B= *(*int32)(unsafe.Add(a,_consts[2]))
C= *(*int32)(unsafe.Add(a,_consts[3]))
l=Fn20027(m,B,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+12)=l
if l==0{h=k
goto e
}
n=0
E=Fn19127(m,312,9292999,g,b+12,n,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o= *_i32(a,uint32(b)+12)
if E!=0{goto j
}
Fn20024(m,o)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=k
e:m.G0=b+16
p=g
i=h
goto g
a:return 0
f:Fn492(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=j
goto b
j:h=o
goto e
h:Fn492(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto d
goto d
}
func Fn625(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,q,g,h,r,s,t,u,l,c,d,v,w,x,y int32
var n,z,A,B,C,D,e,o,E,f,F,G,i,H,I,j int32
var J,K,k,L,N int32
_=w
p=m.G0
b=p-32
m.G0=b
q= *(*int32)(unsafe.Add(a,_consts[4]))
g=Fn18785(m,l0+24,q)
a=m.M
if g==0{goto b
}
h= *_i32(a,uint32(g)+4)
if h==0{goto b
}
r= *_i32(a,uint32(h)+96)
if r==0{goto b
}
s= *_i32(a,uint32(l1)+800)
*_i32(a,uint32(l1)+800)=s+1
*_i32(a,uint32(b)+8)=265
t= *_i32(a,uint32(g)+104)
*_i32(a,uint32(b))=t
u=m.G0
l=16
c=u-l
m.G0=c
d=b+l
v= *(*int32)(unsafe.Add(a,_consts[5]))
w=Fn11547(m,d,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(d))
*_i32(a,uint32(y-8))=l1
*_i32(a,uint32(c)+12)=0
n=c+12
if n!=0{goto d
}
e:A= *(*int32)(unsafe.Add(a,_consts[5]))
B= *_i32(a,uint32(d))
C= *_i32(a,uint32(c)+12)
Fn11638(m,A,B,9021539,2,l1+588,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
m.G0=c+16
e= *_i32(a,uint32(h)+96)
o= *_i32(a,uint32(e)+4)
E=int32(*_u8(a,uint32(o)+6))
if E&4==0{j=o
goto c
}
f=Fn11446(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(e)+4)
base.MemoryCopy(m,f,G,int32(156))
i= *_i32(a,uint32(f)+8)
H=int32(*_u8(a,uint32(i)+4))
if H&64!=0{j=f
goto c
}
I= *_i32(a,uint32(i))
*_i32(a,uint32(i))=I+1
j=f
c:J= *_i32(a,uint32(e)+16)
K= *_i32(a,uint32(e)+12)
k=0
Fn12023(m,j,J,K,k,2,b,k,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn13803(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b+32
return 0
a:return 0
d:z= *_i32(a,uint32(l1)+584)
*_i32(a,uint32(n))=z
goto e
}
func Fn949(m*base.Module,l0 int32){a:=m.M
var g,p,d,q,r,e,s,h,t,f,c,i,u,j,v,w int32
var x,y,z,A,B,C,D,b,k,E,l,F,G,H,n,o int32
var I,J,K,L,N int32
g=l0-96
p=int32(*_u16(a,uint32(g)))
if p!=0{goto f
}
g:Fn13600(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return
f:d=l0-68
q= *_i32(a,uint32(d))
r= *_i32(a,uint32(q)+8)
if 0<r{goto d
}
h:A= *_i32(a,uint32(d))
Fn927(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0+-64))
Fn927(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b= *_i32(a,uint32(l0-48))
if b!=0{goto i
}
j:n=l0-44
o= *_i32(a,uint32(n))
if o!=0{goto k
}
e:L=0
*_u16(a,uint32(g))=uint16(L)
goto g
d:e= *_i32(a,uint32(d))
s= *_i32(a,uint32(e)+8)
h=s-1
*_i32(a,uint32(e)+8)=h
t= *_i32(a,uint32(e))
f= *_i32(a,uint32(t+h<<2))
c= *_i32(a,uint32(f))
i= *_i32(a,uint32(c)+4)
if i&64!=0{goto b
}
u= *_i32(a,uint32(c))
j=u-1
*_i32(a,uint32(c))=j
if j!=0{goto b
}
if i&128!=0{goto l
}
Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:Fn13803(m,f+8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn11415(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(d))
z= *_i32(a,uint32(y)+8)
if 0<z{goto d
}
goto h
l:Fn38023(m,c)
a=m.M
goto b
a:return
i:k= *_i32(a,uint32(b)+4)
if k&64!=0{goto c
}
E= *_i32(a,uint32(b))
l=E-1
*_i32(a,uint32(b))=l
if l!=0{goto c
}
if k&128!=0{goto m
}
Fn11415(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *_i32(a,uint32(l0-52))
Fn673(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto j
m:Fn38023(m,b)
a=m.M
goto c
k:Fn13313(m,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(n))
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto e
goto e
}
func Fn1163(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,I,d,J,s,K,h,b,L,N,e,O,t,P,i,j int32
var u,v,w,f,x,g,y,Q,k,z,l,R,A,S,T,U int32
var V,W,B,X,C,D,E,F,n,o,p,q,r,Y int32
var G,Z,H int64
c=0
I=m.G0
d=I-16
m.G0=d
J= *_i32(a,uint32(l0)+28)
if J!=3{goto f
}
h=l0+48
b= *(*int32)(unsafe.Add(a,_consts[6]))
L=int32(*_u8(a,uint32(l0)+56))
if L==8{goto g
}
k=b
h:z=1
if k!=0{goto i
}
n=9
o=h
p=z
q=c
r=18
d:Fn11503(m,n,p,q,r,o)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
j:m.G0=d+16
return
f:s=3
Fn11502(m,s,s)
a=m.M
K=m.ExcPending
if K==0{n=1
o=c
p=c
q=c
r=0
goto d
}
a:return
e:n=F
o=C
p=D
q=E
r=0
goto d
i:X= *_i32(a,uint32(k)+4)
C=h
D=z
E=X+20
F=3
goto e
b:l=l0- -64
R=int32(*_u8(a,uint32(l0)+72))
if R==4{goto k
}
A=2
S=Fn11526(m,l,d+8,A)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto l
}
Z= *_i64(a,uint32(d)+8)
H=Z
m:U= *_i32(a,uint32(l0)+48)
V=Fn1164(m,U-504,H,l0+80,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto n
}
B=3
o: *_i32(a,uint32(l1)+8)=B
goto j
g:if b==0{goto b
}
N= *_i32(a,uint32(h))
e= *_i32(a,uint32(N)+16)
if e==b{goto b
}
O=int32(*_u8(a,uint32(b)+16))
if O&1!=0{goto p
}
w=e
q:f= *_i32(a,uint32(w)+8)
x=base.B2i32(f==b)
if f==b{g=x
goto c
}
if f!=0{w=f
goto q
}
g=x
c:y=g
r:if y!=0{goto b
}
Q= *(*int32)(unsafe.Add(a,_consts[6]))
k=Q
goto h
p:t= *_i32(a,uint32(e)+312)
if t==0{goto s
}
P= *_i32(a,uint32(e)+328)
i=P
j=t-1
t:u= *_i32(a,uint32(i))
v=base.B2i32(u==b)
if u==b{g=v
goto c
}
if j!=0{i=i+4
j=j-1
goto t
}
g=v
goto c
s:y=0
goto r
k:G= *_i64(a,uint32(l))
*_i64(a,uint32(d)+8)=G
H=G
goto m
l:C=l
D=A
E=c
F=9
goto e
n:B=2
goto o
}
func Fn1191(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,l,n,g,o,h,p,d,q,r,e,s,t,f,u int32
var v,i,w,x,j,y,z,A,B,k,C,D,E int32
b= *_i32(a,uint32(l1)+16)
c= *_i32(a,uint32(l1)+12)
if c!=0{goto e
}
f:if b!=0{goto g
}
h:g=int32(*_u8(a,uint32(l0)+456))
o=1
*_u8(a,uint32(l0)+456)=uint8(o)
h= *_i32(a,uint32(l1))
p=int32(*_u8(a,uint32(h)+6))
if p&4==0{f=h
goto c
}
d=Fn11446(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l1))
base.MemoryCopy(m,d,r,int32(156))
e= *_i32(a,uint32(d)+8)
s=int32(*_u8(a,uint32(e)+4))
if s&64!=0{f=d
goto c
}
t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
f=d
c:u= *_i32(a,uint32(l1)+12)
v= *_i32(a,uint32(l1)+8)
i=0
Fn12023(m,f,u,v,l2,l3,l4,i,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{goto b
}
x= *_i32(a,uint32(c))
j=x-1
*_i32(a,uint32(c))=j
if j==0{goto i
}
z= *_i32(a,uint32(c)+4)
if z&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:if b==0{goto d
}
B= *_i32(a,uint32(b))
k=B-1
*_i32(a,uint32(b))=k
if k==0{goto j
}
D= *_i32(a,uint32(b)+4)
if D&-1008!=0{goto d
}
Fn13207(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d: *_u8(a,uint32(l0)+456)=uint8(g)
return
e:l= *_i32(a,uint32(c))
*_i32(a,uint32(c))=l+1
goto f
g:n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=n+1
goto h
a:return
i:Fn13596(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:Fn13596(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_u8(a,uint32(l0)+456)=uint8(g)
return
}
func Fn1461(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,q,r,d,e,s,t,u,v,w,x int32
var y,z,c,A,f,B,C,D,E,F,g,G,h,H,I,J int32
var i,K,j,L int32
_=x
k=m.G0
b=k-32
m.G0=b
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
n=Fn11538(m,l,9240643,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p= *_i32(a,uint32(b)+28)
q= *_i32(a,uint32(p)+16)
if q<0{goto c
}
d= *_i32(a,uint32(l0)+16)
e=d-16
s= *_i32(a,uint32(e))
if s==0{goto d
}
w= *(*int32)(unsafe.Add(a,_consts[7]))
x=Fn11547(m,l1,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l1))
c=Fn11440(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=0
Fn13253(m,c,f,f,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+28)
D= *_i32(a,uint32(d-12))
E=int32(*_u8(a,uint32(D)+25))
Fn1807(m,c,C+20,base.B2i32(E<<8==256))
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=z-16
G= *_i32(a,uint32(c)+24)
if G==0{goto e
}
i=0
Fn1672(m,e,g,i,i,i,10399704)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
j= *_i32(a,uint32(g))
L=1
*_u8(a,uint32(j)+58)=uint8(L)
*_i32(a,uint32(j)+16)=c
b:m.G0=b+32
return
a:return
c:Fn11511(m,1,8841766,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
d:t= *_i32(a,uint32(d)+16)
u= *_i32(a,uint32(t)+4)
*_i32(a,uint32(b))=u
Fn13876(m,0,9202913,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
e:h=0
Fn1672(m,e,g,h,h,h,10399848)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn13313(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn11459(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
goto b
}
func Fn1473(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,d,g,v,w,x,y,z,c,A,B,h int32
var i,j,C,D,e,k,E,l,F,G,n,o,p,H,f,q int32
r=m.G0
b=r-48
m.G0=b
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+24)=b+39
*_i32(a,uint32(b)+20)=b+40
*_i32(a,uint32(b)+16)=b+44
t=Fn11538(m,s,9137559,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
d= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(d-16))
if g==0{goto d
}
y= *_i32(a,uint32(g))
z= *_i32(a,uint32(b)+44)
c=Fn15437(m,y,z,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c!=0{goto e
}
f:h= *_i32(a,uint32(d-12))
if h!=0{goto g
}
h:j=10401464
i:C=int32(*_u8(a,uint32(j)+9))
Fn1428(m,8,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=b+48
return
a:return
d:v= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9202913,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
j:e= *_i32(a,uint32(d-12))
k= *_i32(a,uint32(c)+40)
E=int32(*_u8(a,uint32(b)+39))
if E==1{goto k
}
if k!=2{goto c
}
F= *_i32(a,uint32(c)+32)
Fn15509(m,F,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=0
l: *_i32(a,uint32(c)+40)=n
c:if e==0{goto b
}
o= *_i32(a,uint32(e)+8)
p=2
H=int32(*_u8(a,uint32(e)+24))
if H==p{goto m
}
f=3
n:if uint32(f)<uint32(o){goto o
}
q=f
p: *_i32(a,uint32(e)+8)=q
goto b
e:B= *_i32(a,uint32(c)+4)
if B!=16{goto j
}
goto f
g:i= *_i32(a,uint32(h)+4)
if i!=0{j=i
goto i
}
goto h
k:l=2
if k!=l{n=l
goto l
}
goto c
m:f=p
goto n
o:q=o
goto p
}
func Fn1987(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,q,r,s,b,t,u,v,w,x,d,c,l,e,n,y int32
var z,A,o,f,g,B,C,D,h,i,E,F,j,p,G,H int32
var I int32
k=0
q=m.G0
r=m.G4
if q-r<65536{goto b
}
s=m.G0
m.G0=s-32
b= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+4)
if b==t{goto c
}
d=b
d:if d==0{h=k
goto a
}
c=d
e:l=1
e=int32(uint32(c-l)>>(uint(l)%32))
n=e<<4
y= *_i32(a,uint32(l0))
z=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,l1,n+y)
a=m.M
A=m.ExcPending
if A!=0{goto f
}
if z<=0{goto g
}
o= *_i32(a,uint32(l0))
f=o+c<<4
g=n+o
B= *_i32(a,uint32(g)+8)
*_i32(a,uint32(f)+8)=B
C= *_i32(a,uint32(g)+4)
*_i32(a,uint32(f)+4)=C
D= *_i32(a,uint32(g))
*_i32(a,uint32(f))=D
if e!=0{c=e
goto e
}
h=k
a:i= *_i32(a,uint32(l1))
E= *_i32(a,uint32(l1)+4)
F= *_i32(a,uint32(l0))
j=F+h<<4
p= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(j)+8)=p
*_i32(a,uint32(j)+4)=E
*_i32(a,uint32(j))=i
if p&65280!=0{goto h
}
i:H= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=H+1
I=m.G0
m.G0=I+32
return
b:base.Wasm_trap_unreachable()
for{}
c:u= *_i32(a,uint32(l0))
v=Fn11463(m,u,b<<5)
a=m.M
w=m.ExcPending
if w==0{*_i32(a,uint32(l0)+4)=b<<1
*_i32(a,uint32(l0))=v
x= *_i32(a,uint32(l0)+8)
d=x
goto d
}
f:return
g:h=c
goto a
h:G= *_i32(a,uint32(i))
*_i32(a,uint32(i))=G+1
goto i
}
func Fn2419(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,l,c,e,n,o,p,q,f,g,h,i,r,s,t,j int32
var k,b int32
d=0
if l0==d{b=d
goto a
}
l= *_i32(a,uint32(l0)+uint32(_consts[8]))
if l1==l{b=1
goto a
}
c=0
switch l1-1{case 0:e=9332724
goto d
case 1:goto e
default:b=c
}
a:return b
d:n=Fn2415(m,l0,9297061,4,e,1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n==0{b=c
goto a
}
*_i32(a,uint32(l0)+144)=0
p=Fn2408(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{b=c
goto a
}
f=l0+148
f:g=int32(*_u8(a,uint32(f)))
if 9<uint32((g-48)&255){goto c
}
h=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((h-48)&255){goto c
}
i=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((i-48)&255){goto c
}
r=int32(*_u8(a,uint32(l0)+151))
if r==32{goto g
}
c:s=Fn2408(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s!=0{goto f
}
b=c
goto a
e:e=9272573
goto d
b:return 0
g:j=g*100+h*10+i-5328
*_i32(a,uint32(l0)+144)=j
base.MemoryCopy(m,f,l0+152,int32(4092))
k= *_i32(a,uint32(l0)+uint32(_consts[9]))
if k!=0{goto h
}
i:if j!=200{b=c
goto a
}
*_i32(a,uint32(l0)+uint32(_consts[8]))=l1
b=1
goto a
h: *_i32(a,uint32(l0)+uint32(_consts[9]))=k-4
goto i
}
func Fn2731(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,q,r,s,t,u,g,v,w,x,y,z,c,A,B,h int32
var C,d,i,j,b,e,k,l,f,n,o int32
p= *_i32(a,uint32(l0)+uint32(_consts[10]))
if l2<p{goto a
}
q= *_i32(a,uint32(l0)+uint32(_consts[11]))
if q<l2{goto a
}
r= *_i32(a,uint32(l0)+uint32(_consts[12]))
if l1<r{goto a
}
s= *_i32(a,uint32(l0)+uint32(_consts[13]))
if s<l1{goto a
}
t= *_i32(a,uint32(l0)+uint32(_consts[14]))
if t!=0{goto c
}
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x+l2<<2))
z=int32(*_u8(a,uint32(y+l1)))
c=z
d:if c==l3{goto a
}
if l4!=0{goto e
}
b:B= *_i32(a,uint32(l0)+uint32(_consts[15]))
h=2
C= *_i32(a,uint32(B+l2<<(uint(h)%32)))
d=255
i=l3&d
j=(c&d-i)*l4
b=8
e=128
k=int32(uint32(l3)>>(uint(b)%32))&d
l=(int32(uint32(c)>>(uint(b)%32))&d-k)*l4
f=16
n=int32(uint32(l3)>>(uint(f)%32))&d
o=(int32(uint32(c)>>(uint(f)%32))&d-n)*l4
*_i32(a,uint32(C+l1<<(uint(h)%32)))=(j+j>>(uint(b)%32)+e)>>(uint(b)%32)+i+(l+k<<(uint(b)%32)+l>>(uint(b)%32)+e)&-256+(int32(uint32(o+int32(uint32(o)>>(uint(b)%32))+e)>>(uint(b)%32))+n)<<(uint(f)%32)
a:return
c:u= *_i32(a,uint32(l0)+uint32(_consts[15]))
g=2
v= *_i32(a,uint32(u+l2<<(uint(g)%32)))
w= *_i32(a,uint32(v+l1<<(uint(g)%32)))
c=w
goto d
e:A= *_i32(a,uint32(l0)+uint32(_consts[16]))
if c==A{goto a
}
goto b
goto b
}
func Fn2760(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float32)int32{a:=m.M
var B,b,e,f,g,h,i,j,c,C,d,D,k,E,F,l int32
var G,H,n,I,J,o,p,q,r,s,t,u,v,w,x,y int32
var z int32
var A float32
B= *_i32(a,uint32(l0)+uint32(_consts[14]))
if B!=0{b=255
e=24
f=127
g=8
h=16
o=int32(uint32(l2)>>(uint(h)%32))&b
p=l2&b
q=l1&b
r=int32(uint32(l1)>>(uint(g)%32))&b
s=int32(uint32(l2)>>(uint(e)%32))&f
t=int32(uint32(l1)>>(uint(e)%32))&f
u=int32(uint32(l2)>>(uint(g)%32))&b
v=int32(uint32(l1)>>(uint(h)%32))&b
}else{i=l0+6200
j=2
c=l2<<(uint(j)%32)
C= *_i32(a,uint32(i+c))
d=l1<<(uint(j)%32)
D= *_i32(a,uint32(i+d))
k=l0+2064
E= *_i32(a,uint32(k+c))
F= *_i32(a,uint32(d+k))
l=l0+1040
G= *_i32(a,uint32(l+c))
H= *_i32(a,uint32(d+l))
n=l0+16
I= *_i32(a,uint32(n+c))
J= *_i32(a,uint32(n+d))
o=I
p=E
q=F
r=H
s=C
t=D
u=G
v=J
}
A=base.F32_div(l3,float32(100))
w=r-u
x=v-o
y=q-p
z=(t-s)<<1
return base.B2i32(w*w+x*x+y*y+z*z<=base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(A,A),float32(260100))))
}
func Fn2800(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,g,ag,u,ah,h,ai,aj,v,ak,w,x,al,y,z,am int32
var an,ao,A,b,ap,p,q,B,aq,f,ar,as,e,at,r,au int32
var C,k,s,av,D,aw,ax,E,l,F,ay,i,j,G,az,t int32
var H,I,aA,J,aB,K,L,N,n,O,o,P,Q,R,S,T int32
var U,c,d,V,W,X,Y,Z,aa,ab,ac,aC,aD,ad,aE,aF int32
var aG,aH,aI int32
var ae,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS int64
af=m.G0
g=af-16
m.G0=g
ag= *_i32(a,uint32(l0)+28)
if ag!=1{goto f
}
h=l0+48
ai=Fn2785(m,h,g+12,1,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if ai!=0{goto g
}
v=1
ak= *(*int32)(unsafe.Add(a,_consts[17]))
if ak!=0{p=h
q=v
goto d
}
w=int32(*_u8(a,uint32(h)+8))
if w==10{goto h
}
y=h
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
a: *_i32(a,uint32(g))=b
Fn11510(m,1,8752155,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
p=h
q=v
d:B=0
Fn11503(m,1,q,B,B,p)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
z:m.G0=g+16
return
g:f= *(*int32)(unsafe.Add(a,_consts[18]))
ar= *_i32(a,uint32(f)+24)
as= *_i32(a,uint32(f)+16)
e=Fn11462(m,(ar-int32(uint32(as^-1)>>30)&1)<<4- -64)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
ae=0
*_i64(a,uint32(e)+8)=ae
*_i64(a,uint32(e))=ae
r=e+16
Fn13598(m,r,f)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
C=0
*_i32(a,uint32(r)+24)=C
k= *_i32(a,uint32(f)+24)
if k==C{goto c
}
s=e+48
av=int32(*_u8(a,uint32(f)+19))
if av&2==0{goto e
}
D= *_i32(a,uint32(f)+216)
if D==0{goto e
}
aw= *(*int32)(unsafe.Add(a,_consts[19]))
ax= *_i32(a,uint32(aw+D))
E=ax
A:l= *_i32(a,uint32(E))
F=l+k<<4
ay=int32(*_u8(a,uint32(f)))
if ay!=1{goto B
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
E:aL= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aL
aM= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aM
V=24
aN= *_i64(a,uint32(d+V))
*_i64(a,uint32(c+V))=aN
W=16
aO= *_i64(a,uint32(d+W))
*_i64(a,uint32(c+W))=aO
X=40
aP= *_i64(a,uint32(d+X))
*_i64(a,uint32(c+X))=aP
Y=32
aQ= *_i64(a,uint32(d+Y))
*_i64(a,uint32(c+Y))=aQ
Z=48
aR= *_i64(a,uint32(d+Z))
*_i64(a,uint32(c+Z))=aR
aa=56
aS= *_i64(a,uint32(d+aa))
*_i64(a,uint32(c+aa))=aS
ab= -64
ac=d-ab
if ac!=F{c=c-ab
d=ac
goto E
}
c:Fn14160(m,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=r
aD= *_i32(a,uint32(g)+12)
ad=Fn31601(m,aD,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if ad!=0{goto F
}
aG= *_i32(a,uint32(e))
if aG!=0{goto G
}
H:goto z
f:u=1
Fn11502(m,u,u)
a=m.M
ah=m.ExcPending
if ah==0{p=0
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
p:am= *_i32(a,uint32(y))
an= *_i32(a,uint32(am)+16)
ao= *_i32(a,uint32(an)+4)
b=ao+20
goto a
h:x= *_i32(a,uint32(h))
al=int32(*_u8(a,uint32(x)+16))
y=x+8
z=al
goto i
e:E=f+32
goto A
B:i=s
j=l
I:G=4
az= *_i32(a,uint32(j+G))
t= *_i32(a,uint32(j))
H=8
I= *_i32(a,uint32(j+H))
*_i32(a,uint32(i+H))=I
*_i32(a,uint32(i+G))=az
*_i32(a,uint32(i))=t
if I&65280!=0{goto J
}
K:J=12
aB= *_i32(a,uint32(j+J))
*_i32(a,uint32(i+J))=aB
K=16
L=j+K
if L!=F{i=i+K
j=L
goto I
}
goto c
J:aA= *_i32(a,uint32(t))
*_i32(a,uint32(t))=aA+1
goto K
C:n=s
O=N
o=l
L:aJ= *_i64(a,uint32(o)+8)
*_i64(a,uint32(n)+8)=aJ
aK= *_i64(a,uint32(o))
*_i64(a,uint32(n))=aK
P=16
Q=n+P
R=o+P
S=O-1
if S!=0{n=Q
O=S
o=R
goto L
}
T=Q
U=R
goto D
M:Fn14149(m,9722699)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
F:if ad== -2{goto M
}
Fn14151(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
G:aH= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=base.B2i32(aH!=1)
goto H
}
func Fn3401(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,b,h,u,v,w,x,i,y,z,A,j,B,e int32
var k,C,D,E,f,F,G,H,l,n,o,p,g,c,d,I int32
var q,J int32
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
b=t-16
m.G0=b
h=0
*_i32(a,uint32(b)+12)=h
Fn3096(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+28)
w=int32(*_u8(a,uint32(l0)+24))
x= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(b)+4)=x
*_i32(a,uint32(b))=b+12
if w==8{goto f
}
i=0
g:y=Fn11539(m,v,i,9242667,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
A= *_i32(a,uint32(b)+12)
j= *_i32(a,uint32(A))
Fn3096(m,j-32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e= *_i32(a,uint32(j-24))
if e==0{goto h
}
if e!=0{goto i
}
g=9844351
j:c=Fn37997(m,g)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
q=d+20
if c!=0{goto k
}
l: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
J=0
*_u8(a,uint32(c+q))=uint8(J)
b:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:i=l0+16
goto g
h:k=0
Fn13876(m,k,8656438,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i:D= *_i32(a,uint32(e))
E= *_i32(a,uint32(D)+36)
f=m.T0[E].(func(*base.Module,int32)int32)(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=int32(*_u8(a,uint32(f)+4))
switch G{case 0:o=9844351
goto c
case 1:goto m
case 2:goto n
default:}
base.Wasm_trap_unreachable()
for{}
d:g=p
goto j
c:p=o
goto d
m:o=f+19
goto c
n:H= *_i32(a,uint32(f)+28)
l= *_i32(a,uint32(H)+4)
if l!=0{goto o
}
n=9844351
p:p=n
goto d
o:n=l
goto p
k:base.MemoryCopy(m,q,g,c)
goto l
}
func Fn3542(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,t,b,j,k,u,d,l,n,v,w,x,o,p,q,r int32
var s,y,f,g,h,i,z,e,A,B,C,D int32
var E,F int64
_=C
c=0
t=m.G0
b=t-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i64(a,uint32(b))=0
j= *_i32(a,uint32(l0)+28)
if uint32(j-3)<=4294967293{goto e
}
d=l0+48
l=int32(*_u8(a,uint32(l0)+56))
if l!=6{goto f
}
x= *_i32(a,uint32(d))
*_i32(a,uint32(b)+12)=x
c:o=1
if j==o{e=o
goto a
}
p=int32(*_u8(a,uint32(l0)+72))
if p==3{e=1
goto a
}
q=2
if p==q{goto g
}
r=l0- -64
s=Fn11523(m,r,2)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if s!=2{goto h
}
f=9
g=r
h=q
i=2
d:Fn11503(m,f,i,0,h,g)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
i:m.G0=b+16
return
a:A= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(b)+12)
F= *_i64(a,uint32(b))
C=Fn3540(m,A,B,F,l1,e,1)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto i
h:e=base.B2i32(s!=0)
goto a
g:e=0
goto a
e:k=1
Fn11502(m,k,2)
a=m.M
u=m.ExcPending
if u==0{f=k
g=c
h=c
i=c
goto d
}
b:return
f:if l==4{goto j
}
n=1
v=Fn11533(m,d,b+12,b,n)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v!=0{goto c
}
f=9
g=d
h=28
i=n
goto d
j: *_i32(a,uint32(b)+12)=0
E= *_i64(a,uint32(d))
*_i64(a,uint32(b))=E
goto c
}
func Fn3565(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,A,c,B,o,C,p,D,k,E,q,F,G,r,s,t int32
var u,H,l,I,g,v,J,w,i,K,f,L,x,h,N,O int32
var P,Q,R,d,j,y,b,S,T,U,V,W,X,Y,Z,z int32
var e,aa int32
var ab int64
n=0
A=m.G0
c=A-16
m.G0=c
Fn3096(m,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
o=1
C= *_i32(a,uint32(l0)+28)
if C!=o{goto g
}
k=l0+48
E=int32(*_u8(a,uint32(l0)+56))
if E==4{goto h
}
q=1
F=Fn11526(m,k,c+8,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto e
}
r=k
s=9
t=q
i:u=0
Fn11503(m,s,t,u,u,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d:m.G0=c+16
return
a:return
e:l= *_i32(a,uint32(l0)+16)
Fn3096(m,l-16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
g= *_i32(a,uint32(l-8))
if g==0{goto j
}
w= *_i32(a,uint32(c)+8)
i=l-12
K= *_i32(a,uint32(i))
if K<=0{goto k
}
l:j=0
f:if j!=0{goto m
}
n:y= *_i32(a,uint32(i))
if y<=0{goto d
}
*(*int32)(unsafe.Add(a,_consts[21]))=y
b= *_i32(a,uint32(i))
if uint32(b)<=31{goto o
}
if uint32(b+128)<=8{goto p
}
if uint32(b-65536)<=34{goto q
}
if uint32(b-65792)<=32{goto r
}
if uint32(b-66048)<=13{goto s
}
if uint32(b-66304)<=21{goto t
}
if uint32(b-66560)<=8{goto u
}
if b&-2==66816{goto v
}
z=9160398
w:e=z
b: *_i32(a,uint32(c)+4)=e
*_i32(a,uint32(c))=b
Fn10898(m,0,2,8634750,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto d
g:p=1
Fn11502(m,p,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
r=0
s=o
t=n
goto i
h:ab= *_i64(a,uint32(k))
*_i64(a,uint32(c)+8)=ab
goto e
j:v=0
Fn13876(m,v,8664634,v)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto d
k:if g==0{goto x
}
f=3
L= *_i32(a,uint32(g)+4)
if L!=944111087{d=f
goto c
}
x= *_i32(a,uint32(g)+12)
if x==0{j=g
goto f
}
h= *_i32(a,uint32(x))
if h==0{d=f
goto c
}
N= *_i32(a,uint32(h))
if N!=944111087{d=f
goto c
}
O=int32(*_u8(a,uint32(h)+4))
if O!=2{d=f
goto c
}
P=int32(*_u8(a,uint32(h)+5))
if P!=0{d=f
goto c
}
Q=int32(*_u8(a,uint32(h)+6))
if Q!=0{d=f
goto c
}
R=int32(*_u8(a,uint32(h)+7))
if R==0{j=g
goto f
}
d=f
c: *_i32(a,uint32(i))=d
goto l
x:d=1
goto c
m:if w&-1073807360!=0{goto y
}
*_i32(a,uint32(j)+8)=w
z:goto n
y: *_i32(a,uint32(i))=1
goto z
o:S= *_i32(a,uint32(b<<2)+uint32(_consts[22]))
e=S
goto b
p:T= *_i32(a,uint32(b<<2)+uint32(_consts[23]))
e=T
goto b
q:U= *_i32(a,uint32(b<<2)+uint32(_consts[24]))
e=U
goto b
r:V= *_i32(a,uint32(b<<2)+uint32(_consts[25]))
e=V
goto b
s:W= *_i32(a,uint32(b<<2)+uint32(_consts[26]))
e=W
goto b
t:X= *_i32(a,uint32(b<<2)+uint32(_consts[27]))
e=X
goto b
u:Y= *_i32(a,uint32(b<<2)+uint32(_consts[28]))
e=Y
goto b
v:Z= *_i32(a,uint32(b<<2)+uint32(_consts[29]))
z=Z
goto w
}
func Fn3576(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,r,b,s,t,f,u,c,g,h,v,w,x,e,y,i int32
var z,A,j,k,l,n,o,p,q,B,C,D,E,F,G,H int32
var I int32
var J,K,L int64
d=0
r=m.G0
b=r-32
m.G0=b
Fn3096(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i64(a,uint32(b))=0
t= *_i32(a,uint32(l0)+28)
if t!=2{goto e
}
c=l0+48
g=int32(*_u8(a,uint32(l0)+56))
if g!=6{goto f
}
x= *_i32(a,uint32(c))
*_i32(a,uint32(b)+12)=x
b:e=l0- -64
y=int32(*_u8(a,uint32(l0)+72))
if y==4{goto g
}
i=2
z=Fn11526(m,e,b+16,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto c
}
j=e
k=i
l=0
h:n=l
o=j
p=k
q=9
i:Fn11503(m,q,p,0,n,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d:m.G0=b+32
return
a:return
c:C= *_i32(a,uint32(b)+12)
L= *_i64(a,uint32(b))
D=Fn3575(m,b+28,C,L)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto j
}
F= *_i32(a,uint32(b)+28)
G= *_i32(a,uint32(b)+16)
H=Fn35586(m,F,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(H)
goto d
e:f=2
Fn11502(m,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
n=0
o=d
p=d
q=1
goto i
f:if g==4{goto k
}
h=1
v=Fn11533(m,c,b+12,b,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto b
}
j=c
k=h
l=28
goto h
k: *_i32(a,uint32(b)+12)=0
J= *_i64(a,uint32(c))
*_i64(a,uint32(b))=J
goto b
g:K= *_i64(a,uint32(e))
*_i64(a,uint32(b)+16)=K
goto c
j: *_i32(a,uint32(l1)+8)=1
goto d
}
func Fn3596(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,e,f,d,k,l,c,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A int32
g=m.G0
b=g-16
m.G0=b
Fn3096(m,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+8)=0
i=Fn3572(m,l0,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto d
}
e= *_i32(a,uint32(b)+12)
f=0
d=Fn35592(m,e,f,f,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d==0{goto e
}
c=Fn11465(m,2,d+1,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+8)=0
o=Fn35592(m,e,c,d,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+8)
if q<=0{goto c
}
Fn11415(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[21]))=s
t= *_i32(a,uint32(b)+8)
if t<=0{goto c
}
Fn3097(m,0,8910245)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
d: *_i32(a,uint32(l1)+8)=1
goto b
e: *_i32(a,uint32(l1)+8)=6
l= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(l1))=l
goto b
c: *_i32(a,uint32(b)+8)=0
v=Fn3090(m,c,o,b+8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn11415(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[21]))=y
z= *_i32(a,uint32(b)+8)
if!(0<z){*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=v
goto b
}
Fn3097(m,0,9367178)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3622(m*base.Module,l0 int32,l1 int32){b:=m.M
var n,c,o,p,q,f,a,g,h,r,i,s,t,u,d,v int32
var e,j,k,l int32
n=m.G0
c=n-16
m.G0=c
Fn3096(m,0)
b=m.M
o=m.ExcPending
if o!=0{goto b
}
p=Fn3572(m,l0,c+12)
b=m.M
q=m.ExcPending
if q!=0{goto b
}
if p== -1{goto d
}
f=0
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if a<=159{goto e
}
if uint32(a)<=55295{goto f
}
if uint32(a)<=65535{goto g
}
if 1114111<uint32(a){d=4756
goto a
}
t=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[31]))))
u=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+t<<1)+uint32(_consts[32]))))
d=a&31+u<<2
a:v=int32(*(*uint16)(unsafe.Add(b,uint32(d<<1)+uint32(_consts[32]))))
e=base.B2i32(v&31==16)
c:j=e
h:if j!=0{goto i
}
k=2
j:l=k
k: *(*int32)(unsafe.Add(b,uint32(l1)+8))=l
m.G0=c+16
return
b:return
d:l=1
goto k
e:if 159<uint32(a){e=f
goto c
}
g=a-32
if uint32(g)<95{e=f
goto c
}
h=14
j=base.B2i32(uint32(g)<4294967273)|base.B2i32(uint32(a-h)<uint32(h))
goto h
f:r=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[32]))))
d=a&31+r<<2
goto a
g:if uint32(a)<56320{goto l
}
i=0
m:s=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+i)+uint32(_consts[32]))))
d=a&31+s<<2
goto a
l:i=640
goto m
i:k=3
goto j
}
func Fn3716(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,r,s,t,u,c,f,v,w,x,d,g int32
var y,z,A,h,i,e,B,j,k,l,C,D int32
n=m.G0
b=n-32
m.G0=b
o= *_i32(a,uint32(l0)+28)
p= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(b)+4)=p
q= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+12)=q
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
r=Fn11538(m,o,9241041,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto b
}
t= *_i32(a,uint32(b)+28)
u= *_i32(a,uint32(t))
c= *_i32(a,uint32(u-24))
if c==0{goto c
}
w= *_i32(a,uint32(b)+24)
x= *_i32(a,uint32(w))
d= *_i32(a,uint32(x-8))
if d==0{goto d
}
if c!=0{goto e
}
Fn37790(m,9260851,9123493,66,8597874)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+32
return
a:return
c:f=0
Fn13876(m,f,9048938,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
d:g=0
Fn13876(m,g,9048812,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(l)
goto b
g:Fn37790(m,9560263,9123493,67,8597874)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:z= *_i32(a,uint32(c))
A=int32(*_u16(a,uint32(z)+48))
if A!=2{goto g
}
h=0
if d!=0{goto h
}
l=h
i:goto f
h:i=h
e=d
j:B= *_i32(a,uint32(e)+4)
j=i+base.B2i32(B==115)
k= *_i32(a,uint32(e)+12)
if k!=0{i=j
e=k
goto j
}
l=j
goto i
}
func Fn3872(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,k,l,d,e,f,n,o,g,p,h,q,i,r,c,j int32
var s,t int32
b= *_i32(a,uint32(l1)+60)
k= *_i32(a,uint32(l2)+32)
if uint32(b)<uint32(k){goto a
}
l= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l2)+32)=l+b
d= *_i32(a,uint32(l1)+56)
switch d-2{case 0,21:goto d
default:case 19:c=22
goto b
case 20,24:goto e
case 22:goto f
case 23:goto g
case 25:f=2721
goto c
}
a:return l1
b:j=Fn3809(m,l0,c)
a=m.M
s=m.ExcPending
if s!=0{goto h
}
if j!=0{goto i
}
t= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(l2)+36)=t+1
goto a
d:c=24
goto b
e:h= *_i32(a,uint32(l2)+36)
if h==0{goto a
}
q= *_i32(a,uint32(l0)+44)
i=q-4
r= *_i32(a,uint32(i))
if r!=d{goto a
}
*_i32(a,uint32(l0)+44)=i
*_i32(a,uint32(l2)+36)=h-1
return l1
j:o= *_i32(a,uint32(l0)+44)
g=o-4
p= *_i32(a,uint32(g))
if p!=24{goto a
}
*_i32(a,uint32(l0)+44)=g
*_i32(a,uint32(l2)+36)=e-1
return l1
c:n=1
*_u8(a,uint32(l2)+49)=uint8(n)
*_i32(a,uint32(l2))=f
*_i32(a,uint32(l0)+108)=b
return l0+48
f:e= *_i32(a,uint32(l2)+36)
if e!=0{goto j
}
f=2724
goto c
g:c=26
goto b
h:return 0
i: *_i32(a,uint32(l0)+164)=j
return 0
}
func Fn4036(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(344))
d=p*12+21425660
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21425648
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4039(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(343))
d=p*12+21429804
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21429792
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4040(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(345))
d=p*12+21433932
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21433920
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4041(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(407))
d=p*12+21438092
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21438080
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4042(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(344))
d=p*12+21442988
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21442976
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4043(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(413))
d=p*12+21447132
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21447120
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4044(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(368))
d=p*12+21452108
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21452096
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4045(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(343))
d=p*12+21456540
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21456528
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4046(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(343))
d=p*12+21460668
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21460656
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4047(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(343))
d=p*12+21464796
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21464784
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4048(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(343))
d=p*12+21468924
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21468912
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4049(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(344))
d=p*12+21473052
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21473040
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4050(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(347))
d=p*12+21477196
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21477184
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4051(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(486))
d=p*12+21481372
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21481360
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4052(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(380))
d=p*12+21487228
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21487216
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4057(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(343))
d=p*12+21491804
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21491792
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4058(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(432))
d=p*12+21496028
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21496016
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4059(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(362))
d=p*12+21501228
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21501216
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4060(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(373))
d=p*12+21505596
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21505584
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4061(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(354))
d=p*12+21510092
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21510080
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4062(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(354))
d=p*12+21514364
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21514352
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4063(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(467))
d=p*12+21518636
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21518624
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4064(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(343))
d=p*12+21524252
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21524240
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4065(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(355))
d=p*12+21528540
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21528528
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4066(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(405))
d=p*12+21532812
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21532800
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4067(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(359))
d=p*12+21537692
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21537680
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4068(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,e,n,o,p,d,q,i,j,r,f,k,s,t int32
var u,g,v,w,x,l int32
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(l2){goto c
}
d:return 0
a: *_i32(a,uint32(l1))=b
return 15
c:b=h
e:c= *_i32(a,uint32(b))
if uint32(c)<=127{goto f
}
p=base.I32_rem_u_s(c,int32(373))
d=p*12+21542012
g:q= *_i32(a,uint32(d))
if q==c{goto h
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i*12+21542000
goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto i
}
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+12)
if uint32(r)<uint32(f+k){goto a
}
if f!=0{goto j
}
k:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=t+u
b:l=b+4
if uint32(l)<uint32(l2){b=l
goto e
}
goto d
f:e= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if e==n{goto a
}
*_i32(a,uint32(l0)+12)=e+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+e))=uint8(c)
goto b
h:g= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if g==v{goto a
}
*_i32(a,uint32(l0)+12)=g+1
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(d)+4)
*_u8(a,uint32(w+g))=uint8(x)
goto b
i: *_i32(a,uint32(l1))=b
return 1
j:s= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,s+k,j,f)
goto k
}
func Fn4914(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,g,e,h int64
var p,i,d,j,k,b,q,l,r,f,c,s,t,u,v,w int32
var n int32
o= *_i64(a,uint32(l0)+16)
if o<=0{goto c
}
i= *_i32(a,uint32(l0)+uint32(_consts[35]))
if i!=0{goto d
}
k=0
e:b=Fn11454(m,16400)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
l=0
*_i32(a,uint32(b)+8)=l
*_i64(a,uint32(b))=0
r= *_i32(a,uint32(l0)+uint32(_consts[36]))
if r==l{goto f
}
*_i32(a,uint32(k)+8)=b
g: *_i32(a,uint32(l0)+uint32(_consts[35]))=b
f=b
e=0
h: *_i64(a,uint32(f))=e+1
c=f+base.I32_wrap_i64(e)<<4+16
i: *_i32(a,uint32(l2))=c
if l1==0{goto j
}
h= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=h+1
*_i32(a,uint32(l0)+12)=l1
n=0
*_i32(a,uint32(l0)+8)=n
*_i64(a,uint32(l0+base.I32_wrap_i64(h)<<3+24))=base.I64_extend_i32_u(l1)
*_i32(a,uint32(c)+8)=1
return n
c:p= *_i32(a,uint32(l0))
c=p
goto i
d:d=i
k:g= *_i64(a,uint32(d))
if g!=1024{f=d
e=g
goto h
}
j= *_i32(a,uint32(d)+8)
if j!=0{d=j
goto k
}
k=d
goto e
a:return 0
f: *_i32(a,uint32(l0)+uint32(_consts[36]))=b
goto g
j: *_i64(a,uint32(l0)+8)=0
s=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if s==0{goto l
}
b:Fn11549(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
m:v=Fn13254(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=v
return 0
l:t=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if t&1!=0{goto m
}
goto b
goto b
}
func Fn4968(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,c,b,l,n,f,o,g,p,q,r,d,e,s,t int32
var u,v,w,x,y,z,h,A,B,C,i,D,E,F,G int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
f=0
*_i32(a,uint32(b)+60)=f
o= *(*int32)(unsafe.Add(a,_consts[39]))
*_i32(a,uint32(b)+52)=o
*_i32(a,uint32(b)+48)=c+ -4
if n==8{goto d
}
g=f
e:p=Fn11539(m,l,g,9242667,c+-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(r))
e= *_i32(a,uint32(d-8))
if e==0{goto f
}
v= *_i32(a,uint32(e)+8)
if uint32(v)<=1{goto g
}
z= *_i32(a,uint32(e))
h= *_i32(a,uint32(z))
if h==0{goto h
}
i= *_i32(a,uint32(h))
D= *_i32(a,uint32(i)+864)
E= *_i32(a,uint32(D)+104)
F=m.T0[E].(func(*base.Module,int32)int32)(m,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(F)
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:g=l0+16
goto e
a:return
f:s= *_i32(a,uint32(d)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b))=t
Fn13876(m,0,9048228,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:w= *_i32(a,uint32(d)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b)+16)=x
Fn13876(m,0,9022407,c+-48)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h:A= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+32)=B
Fn13876(m,0,9022407,c+-32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
goto b
}
func Fn5304(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,b,i,B,j,C,f,D,k,E,F,l,n,o,p,G int32
var q,r,H,I,s,J,K,t,L,u,N,v,w,e,O,x int32
var g,d,h,P,y,Q int32
var z,R,c,S,T int64
_=I
A=m.G0
b=A-16
m.G0=b
i=1
B= *_i32(a,uint32(l0)+28)
if B!=i{goto g
}
f=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==4{goto h
}
k=1
E=Fn11526(m,f,b+8,k)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E!=0{goto i
}
l=k
n=f
o=9
j:p=0
Fn11503(m,o,l,p,p,n)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
a:m.G0=b+16
return
d:q=int32(*(*uint16)(unsafe.Add(a,_consts[40])))
if base.B2i32(c<base.I64_extend_i32_u(q))&base.B2i32(0<c)==0{goto k
}
I=27990432
s=0
J=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if J&4!=0{goto l
}
u= *(*int32)(unsafe.Add(a,_consts[42]))
N= *(*int32)(unsafe.Add(a,_consts[43]))
v= *_i32(a,uint32(u+(N|base.I32_wrap_i64(c))<<2))
if v== -1{g=s
goto c
}
w=v
m:e=w+u
T= *_i64(a,uint32(e)+16)
if T!=c{goto e
}
O= *_i32(a,uint32(e)+24)
if O!=0{goto e
}
d=e
f:if d!=0{goto n
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto a
i:R= *_i64(a,uint32(b)+8)
c=R
goto d
g:j=1
Fn11502(m,j,j)
a=m.M
C=m.ExcPending
if C==0{l=0
n=0
o=i
goto j
}
b:return
h:z= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=z
c=z
goto d
k:r=1
*_i32(a,uint32(b))=q-r
Fn11511(m,r,9101694,b)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto a
c:d=g
goto f
l:S=int64(*(*uint32)(unsafe.Add(a,_consts[44])))
if uint64(c)<uint64(S){goto o
}
p:d=0
goto f
o:K= *(*int32)(unsafe.Add(a,_consts[42]))
t=K+base.I32_wrap_i64(c)<<4
L=int32(*_u8(a,uint32(t)+8))
if L!=0{g=t
goto c
}
goto p
q:g=s
goto c
e:x= *_i32(a,uint32(e)+12)
if x!= -1{w=x
goto m
}
goto q
n:h= *_i32(a,uint32(d))
P= *_i32(a,uint32(d)+4)
y= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1)+8)=y
*_i32(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=h
if y&65280==0{goto a
}
Q= *_i32(a,uint32(h))
*_i32(a,uint32(h))=Q+1
goto a
}
func Fn5387(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,g,h,q,d,r,i,s,t,j,k,l,n,u,c int32
var o,v,w,x,y,e,z,A,f,B,C,D,E,F,G,H int32
var I int64
p=m.G0
b=p-16
m.G0=b
*_i64(a,uint32(b)+8)=0
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto e
}
if g==0{goto b
}
d=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==4{goto f
}
i=1
s=Fn11526(m,d,b+8,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto b
}
j=9
k=d
l=i
g:n=0
Fn11503(m,j,l,n,n,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:m.G0=b+16
return
b:c= *_i32(a,uint32(l0)+16)
o=c-32
v= *_i32(a,uint32(o))
if v==0{goto h
}
e=c-88
z=int32(*(*uint16)(unsafe.Add(a,_consts[45])))
*_u16(a,uint32(e)+4)=uint16(z)
A= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(e))=A
f=c-96
B=Fn5383(m,f,0,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto i
}
G= *_i32(a,uint32(b)+8)
Fn5384(m,f,l1,G,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto c
e:h=1
Fn11502(m,0,h)
a=m.M
q=m.ExcPending
if q==0{j=h
k=0
l=0
goto g
}
a:return
f:I= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=I
goto b
h:w= *_i32(a,uint32(c)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b))=x+20
Fn13876(m,0,9022203,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto c
i:D=Fn37990(m,e,9432357)
a=m.M
if D!=0{goto j
}
d: *_i32(a,uint32(l1)+8)=2
goto c
j:E= *_i32(a,uint32(o))
Fn5343(m,E,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto d
goto d
}
func Fn5461(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,v,d,f,w,i,l,n,x,b,g,o,p,q,j,y int32
var z,A,B,C,D,E,F,h,G,H,r,k,s,t,u,e int32
var I,J int64
c=0
v=m.G0
d=v-16
m.G0=d
f= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(f)+4)
if w==c{e=c
goto a
}
i= *_i32(a,uint32(l0)+32)
if i<=l1{e=c
goto a
}
l=1
n= *_i32(a,uint32(l0)+28)
x= *_i32(a,uint32(n))
if x!=0{e=l
goto a
}
if i<=0{e=l
goto a
}
b=n
g=c
o=i
p=c
b:q= *_i32(a,uint32(f)+8)
j=q+g
y= *_i32(a,uint32(f))
z=int32(*_u8(a,uint32(y)+4))
if z&16!=0{goto c
}
h= *_i32(a,uint32(j))
G=int32(*_u8(a,uint32(h)+4))
if G&64==0{goto d
}
e: *_i32(a,uint32(b))=h
r=q
k=o
f:s=r+g
I=int64(*_u32(a,uint32(s+88)))
*_i64(a,uint32(b+16))=I
J= *_i64(a,uint32(s+48))
*_i64(a,uint32(b+8))=J
t=1
u=p+t
if u<k{b=b+24
g=g+112
o=k
p=u
goto b
}
e=t
a:m.G0=d+16
return e
c:A= *_i32(a,uint32(j+24))
B= *_i32(a,uint32(j+16))
*_i32(a,uint32(d)+4)=B
*_i32(a,uint32(d))=A
C=Fn13852(m,0,8610122,d)
a=m.M
D=m.ExcPending
if D==0{*_i32(a,uint32(b))=C
E= *_i32(a,uint32(l0)+32)
F= *_i32(a,uint32(f)+8)
r=F
k=E
goto f
}
return 0
d:H= *_i32(a,uint32(h))
*_i32(a,uint32(h))=H+1
goto e
}
func Fn5604(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var S,t,T,e,U,f,b,V,k,g,W,u,X,l,n,v int32
var w,x,h,y,i,z,Y,o,c,A,Z,aa,p,ab,ac,ad int32
var ae,B,af,C,ag,ah,j,d,q,D,E,F,ai,G,H,I int32
var J,K,r,L,N,O,P,aj,Q,s,R int32
S= *_i32(a,uint32(l0)+28)
if S!=1{goto f
}
f=l0+48
b= *(*int32)(unsafe.Add(a,_consts[47]))
V=int32(*_u8(a,uint32(l0)+56))
if V==8{goto g
}
p=b
h:if p==0{goto i
}
ac= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,ac+20,0,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return
f:t=1
Fn11502(m,t,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
U=m.ExcPending
if U==0{return
}
a:return
j:switch l2-2{case 0:goto k
case 1:goto l
default:}
if c==0{goto m
}
ae= *_i32(a,uint32(c))
B=ae
n: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(B)
return
g:k= *_i32(a,uint32(f))
if b==0{o=k
goto c
}
g= *_i32(a,uint32(k)+16)
if g==b{o=k
goto c
}
W=int32(*_u8(a,uint32(b)+16))
if W&1!=0{goto o
}
x=g
p:h= *_i32(a,uint32(x)+8)
y=base.B2i32(h==b)
if h==b{i=y
goto b
}
if h!=0{x=h
goto p
}
i=y
b:z=i
q:if z==0{goto r
}
Y= *_i32(a,uint32(f))
o=Y
c:c= *_i32(a,uint32(o-12))
if c!=0{goto j
}
A=0
Fn13876(m,A,9048848,A)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return
r:aa= *(*int32)(unsafe.Add(a,_consts[47]))
p=aa
goto h
o:u= *_i32(a,uint32(g)+312)
if u==0{goto s
}
X= *_i32(a,uint32(g)+328)
l=X
n=u-1
t:v= *_i32(a,uint32(l))
w=base.B2i32(v==b)
if v==b{i=w
goto b
}
if n!=0{l=l+4
n=n-1
goto t
}
i=w
goto b
s:z=0
goto q
i:Fn11503(m,9,1,0,18,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return
l:ag=Fn36672(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
j=ag
d:d=j+1
q=int32(*_i8(a,uint32(j)))
D=q&255
if D==32{j=d
goto d
}
if 4294967290<uint32(q-14){j=d
goto d
}
E=1
switch D-43{case 0:F=E
goto e
default:case 2:goto u
}
G=d-1
H=q
I=E
v:J=0
K=H-48
if uint32(K)<=9{goto w
}
s=J
x:if I!=0{goto y
}
R=s
z: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(R)
return
k:if c==0{goto A
}
af= *_i32(a,uint32(c)+4)
C=af
B: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(C)
return
m:B=0
goto n
A:C=0
goto B
e:ai=int32(*_i8(a,uint32(d)))
G=d
H=ai
I=F
goto v
u:F=0
goto e
w:r=G+1
L=K
N=J
C:O=10
P=N*O-L
aj=int32(*_i8(a,uint32(r)))
Q=aj-48
if uint32(Q)<uint32(O){r=r+1
L=Q
N=P
goto C
}
s=P
goto x
y:R=0-s
goto z
}
func Fn5633(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,C,c,D,d,n,h,b,e,E,o,F,i,j,p,q int32
var r,f,s,g,t,G,k,u,v,H,I,w,x,J,K,L int32
var y,z,N,O,A,P,B,Q int32
l= *_i32(a,uint32(l0)+28)
if 2<=uint32(l){goto f
}
if l==0{goto c
}
d=l0+48
n=int32(*_u8(a,uint32(l0)+56))
if n==8{goto g
}
w=n
h:if w&255==1{goto c
}
x= *(*int32)(unsafe.Add(a,_consts[48]))
if x==0{goto i
}
K= *_i32(a,uint32(x)+4)
Fn11503(m,4,1,K+20,0,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
f:Fn11502(m,0,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
D=m.ExcPending
if D==0{return
}
a:return
j:B=0
Fn13876(m,B,8505735,B)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
d:Fn36733(m,A)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
return
c:y= *(*int32)(unsafe.Add(a,_consts[49]))
z=0
Fn10898(m,z,8192,9042920,z)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if y==0{goto j
}
O= *_i32(a,uint32(y-16))
A=O
goto d
g:h= *_i32(a,uint32(d))
b= *(*int32)(unsafe.Add(a,_consts[48]))
if b==0{k=h
goto e
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto e
}
E=int32(*_u8(a,uint32(b)+16))
if E&1!=0{goto k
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
G= *_i32(a,uint32(d))
k=G
e:u= *_i32(a,uint32(k-16))
if u!=0{A=u
goto d
}
v=0
Fn13876(m,v,9048978,v)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
n:I=int32(*_u8(a,uint32(l0)+56))
w=I
goto h
k:o= *_i32(a,uint32(e)+312)
if o==0{goto o
}
F= *_i32(a,uint32(e)+328)
i=F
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
i:Fn11503(m,9,1,0,19,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
}
func Fn5662(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,r,C,e,D,f,b,E,j,g,F,s,G,k,l,t int32
var u,v,h,w,i,x,H,n,o,I,p,J,K,L,y,z int32
var q,c,d,N,A,O int32
B= *_i32(a,uint32(l0)+28)
if B!=1{goto d
}
f=l0+48
b= *(*int32)(unsafe.Add(a,_consts[47]))
E=int32(*_u8(a,uint32(l0)+56))
if E==8{goto e
}
p=b
f:if p==0{goto g
}
K= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,K+20,0,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
d:r=1
Fn11502(m,r,r)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
D=m.ExcPending
if D==0{return
}
a:return
h:if o==0{goto i
}
y= *_i32(a,uint32(o)+128)
if y!=0{goto j
}
z=9844351
k:q=z
l:c=Fn37997(m,q)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
A=d+20
if c!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
O=0
*_u8(a,uint32(c+A))=uint8(O)
return
e:j= *_i32(a,uint32(f))
if b==0{n=j
goto c
}
g= *_i32(a,uint32(j)+16)
if g==b{n=j
goto c
}
F=int32(*_u8(a,uint32(b)+16))
if F&1!=0{goto o
}
v=g
p:h= *_i32(a,uint32(v)+8)
w=base.B2i32(h==b)
if h==b{i=w
goto b
}
if h!=0{v=h
goto p
}
i=w
b:x=i
q:if x==0{goto r
}
H= *_i32(a,uint32(f))
n=H
c:o= *_i32(a,uint32(n-12))
if o!=0{goto h
}
*_i32(a,uint32(l1)+8)=2
return
r:I= *(*int32)(unsafe.Add(a,_consts[47]))
p=I
goto f
o:s= *_i32(a,uint32(g)+312)
if s==0{goto s
}
G= *_i32(a,uint32(g)+328)
k=G
l=s-1
t:t= *_i32(a,uint32(k))
u=base.B2i32(t==b)
if t==b{i=u
goto b
}
if l!=0{k=k+4
l=l-1
goto t
}
i=u
goto b
s:x=0
goto q
g:Fn11503(m,9,1,0,18,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
i:q=9844351
goto l
j:z=y
goto k
m:base.MemoryCopy(m,A,q,c)
goto n
}
func Fn5806(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,e,p,q,c,r,s,t,u,v,f int32
var w,g,x,h,y,i,z,A,B int32
var d int64
_,_=s,A
j=m.G0
b=j-32
m.G0=b
k=1
*_u8(a,uint32(b)+23)=uint8(k)
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+23
n=Fn11538(m,l,9600723,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n== -1{goto a
}
e= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(e)+20)
q= *_i32(a,uint32(p))
c= *_i32(a,uint32(e-q))
if c==0{goto c
}
u=int32(*_u8(a,uint32(b)+23))
if u==1{goto d
}
d= *_i64(a,uint32(b)+24)
if d!=4096{goto e
}
x= *_i32(a,uint32(c)+16)
if x&4096!=0{goto f
}
h=2
g: *_i32(a,uint32(l1)+8)=h
a:m.G0=b+32
return
b:return
c:r= *(*int32)(unsafe.Add(a,_consts[50]))
s=Fn11991(m,r,0,8521345,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
d:v= *_i32(a,uint32(c)+16)
if v&61440!=0{goto h
}
f=2
i: *_i32(a,uint32(l1)+8)=f
goto a
h:f=3
goto i
j:z= *(*int32)(unsafe.Add(a,_consts[50]))
A=Fn11991(m,z,0,9070045,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto a
k:y= *_i32(a,uint32(c)+16)
if y&8192!=0{goto l
}
i=2
m: *_i32(a,uint32(l1)+8)=i
goto a
e:if d==8192{goto k
}
if d!=9021976{goto j
}
w= *_i32(a,uint32(c)+16)
if w&61440!=0{goto n
}
g=2
o: *_i32(a,uint32(l1)+8)=g
goto a
n:g=3
goto o
f:h=3
goto g
l:i=3
goto m
}
func Fn5913(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,q,b,r,f,s,c,t,g,u,v,d,w,h,x,y int32
var i,j,k,l,n,o,z,A,B,C,D,E int32
var F,G,p int64
e=0
q=m.G0
b=q-32
m.G0=b
r= *_i32(a,uint32(l0)+28)
if r!=2{goto d
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==4{goto e
}
g=1
u=Fn11526(m,c,b+24,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{i=c
j=g
goto f
}
g:d=l0- -64
w=int32(*_u8(a,uint32(l0)+72))
if w==4{goto h
}
h=2
x=Fn11526(m,d,b+16,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto c
}
i=d
j=h
f:k=i
l=j
n=9
i:o=0
Fn11503(m,n,l,o,o,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+32
return
c:p= *_i64(a,uint32(b)+24)
if uint64(p-2147483648)<=18446744069414584319{goto j
}
B= *_i32(a,uint32(b)+16)
C=Fn14081(m,base.I32_wrap_i64(p),B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C<0{goto k
}
*_i32(a,uint32(l1)+8)=3
goto b
d:f=2
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{k=e
l=e
n=1
goto i
}
a:return
e:F= *_i64(a,uint32(c))
*_i64(a,uint32(b)+24)=F
goto g
h:G= *_i64(a,uint32(d))
*_i64(a,uint32(b)+16)=G
goto c
j: *_i64(a,uint32(b)+8)=2147483647
*_i64(a,uint32(b))= -2147483648
Fn11511(m,1,9012386,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
k: *_i32(a,uint32(l1)+8)=2
E= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[52]))=E
goto b
}
func Fn5958(m*base.Module){a:=m.M
var G,ao,h,ap,aq,ar,as,p,q,r,f,s,g,t,u,v int32
var w,x,y,z,A,H,I,J,K,L,at,b,N,au,i,O int32
var d,P,Q,av,R,B,S,T,j,U,V,aw,k,W,X,ax int32
var Y,Z,ay,C,aa,c,D,az,ab,ac,l,aA,ad,ae,e,af int32
var E,aB,ag,n,ah,ai,F,aj,ak,aC,o,al,am,aD,an,aE int32
var aF int64
G=0
ao=m.G0
h=ao-16
m.G0=h
*_i32(a,uint32(h)+12)=G
ap=Fn5951(m,h+12,4,G)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!= -1{goto c
}
aF=Fn5991(m,27992962)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
p=base.I32_wrap_i64(aF)
d: *(*int32)(unsafe.Add(a,_consts[53]))=p
r=p
s=4
t=27993016
v=1
q=r
f=s
g=t
u=v
e:w=30
x=1812433253
y=f+(int32(uint32(q)>>(uint(w)%32))^q)*x-3
*_i32(a,uint32(g-12))=y
z=f+(int32(uint32(y)>>(uint(w)%32))^y)*x-2
*_i32(a,uint32(g-8))=z
A=f+(int32(uint32(z)>>(uint(w)%32))^z)*x-1
*_i32(a,uint32(g-4))=A
if f!=624{goto f
}
J=27992992
*(*int32)(unsafe.Add(a,_consts[54]))=624
K=0
L= *(*int32)(unsafe.Add(a,_consts[53]))
at= *(*int32)(unsafe.Add(a,_consts[55]))
if at!=0{goto g
}
b=K
N=L
h:au= *_i32(a,uint32(b)+uint32(_consts[56]))
i= *_i32(a,uint32(b)+uint32(_consts[57]))
O=1
*_i32(a,uint32(b)+uint32(_consts[53]))=au^int32(uint32(i&2147483646|N&-2147483648)>>(uint(O)%32))^(0-i&O)&-1727483681
if b==904{goto i
}
ay= *_i32(a,uint32(b)+uint32(_consts[58]))
C= *_i32(a,uint32(b)+uint32(_consts[59]))
aa=1
*_i32(a,uint32(b)+uint32(_consts[57]))=ay^int32(uint32(C&2147483646|i&-2147483648)>>(uint(aa)%32))^(0-C&aa)&-1727483681
b=b+8
N=C
goto h
a:return
c:ar= *_i32(a,uint32(h)+12)
p=ar
goto d
f:H=(int32(uint32(A)>>30)^A)*1812433253
*_i32(a,uint32(g))=f+H
I=4
r=H+(u+3)
s=f+I
t=g+16
v=u+I
q=r
f=s
g=t
u=v
goto e
j:m.G0=h+16
return
b: *(*int32)(unsafe.Add(a,_consts[54]))=0
goto j
g:c=K
D=L
k:az= *_i32(a,uint32(c)+uint32(_consts[56]))
ab=0
ac=1
l= *_i32(a,uint32(c)+uint32(_consts[57]))
*_i32(a,uint32(c)+uint32(_consts[53]))=az^(ab-D&ac)&-1727483681^int32(uint32(l&2147483646|D&-2147483648)>>(uint(ac)%32))
if base.B2i32(c==904)==ab{goto l
}
e=J+c-896
af= -396
E=l
m:aB= *_i32(a,uint32(e))
ag=0
n=1
ah= -1727483681
ai=e+912
F= *_i32(a,uint32(ai))
aj=2147483646
ak= -2147483648
*_i32(a,uint32(e+908))=aB^(ag-E&n)&ah^int32(uint32(F&aj|E&ak)>>(uint(n)%32))
aC= *_i32(a,uint32(e+4))
o= *_i32(a,uint32(e+916))
*_i32(a,uint32(ai))=aC^(ag-F&n)&ah^int32(uint32(o&aj|F&ak)>>(uint(n)%32))
al=e+8
am=af+2
if am!=0{e=al
af=am
E=o
goto m
}
aD= *_i32(a,uint32(al))
an=1
aE= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(e+916))=aD^(0-o&an)&-1727483681^int32(uint32(aE&2147483646|o&-2147483648)>>(uint(an)%32))
goto b
i:d=J+b-896
P= -396
Q=i
n:av= *_i32(a,uint32(d))
R=d+912
B= *_i32(a,uint32(R))
S=2147483646
T= -2147483648
j=1
U=0
V= -1727483681
*_i32(a,uint32(d+908))=av^int32(uint32(B&S|Q&T)>>(uint(j)%32))^(U-B&j)&V
aw= *_i32(a,uint32(d+4))
k= *_i32(a,uint32(d+916))
*_i32(a,uint32(R))=aw^int32(uint32(k&S|B&T)>>(uint(j)%32))^(U-k&j)&V
W=d+8
X=P+2
if X!=0{d=W
P=X
Q=k
goto n
}
ax= *_i32(a,uint32(W))
Y= *(*int32)(unsafe.Add(a,_consts[53]))
Z=1
*_i32(a,uint32(d+916))=ax^int32(uint32(Y&2147483646|k&-2147483648)>>(uint(Z)%32))^(0-Y&Z)&-1727483681
goto b
l:aA= *_i32(a,uint32(c)+uint32(_consts[58]))
ad=1
ae= *_i32(a,uint32(c)+uint32(_consts[59]))
*_i32(a,uint32(c)+uint32(_consts[57]))=aA^(0-l&ad)&-1727483681^int32(uint32(ae&2147483646|l&-2147483648)>>(uint(ad)%32))
c=c+8
D=ae
goto k
}
func Fn6378(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,t,b,h,u,i,v,j,w,k,l,n,o,x,c,y int32
var f,z,p,A,B,q,C,D,d,r,E,F,s,G,H,g int32
e=0
t=m.G0
b=t-16
m.G0=b
*_i32(a,uint32(b)+8)=e
*_i64(a,uint32(b))=0
h=1
u= *_i32(a,uint32(l0)+28)
if u!=h{goto d
}
j=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==7{goto e
}
k=j
l=6
n=9
o=1
f:Fn11503(m,n,o,0,l,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g= -1
b:m.G0=b+16
return g
e:c= *_i32(a,uint32(j))
y= *_i32(a,uint32(c)+24)
if y==0{g= -1
goto b
}
f=Fn11470(m,1,80)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(f))=l2
p= *_i32(a,uint32(c)+24)
*_i32(a,uint32(f)+4)=p
A=Fn37997(m,l2)
a=m.M
Fn6483(m,b,p,l2,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
q= *_i32(a,uint32(c)+20)
if q!=0{goto g
}
h:G= *_i32(a,uint32(b))
*_i32(a,uint32(l3))=G
H= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l4))=H
*_i32(a,uint32(l6))=f
g=0
goto b
d:i=1
Fn11502(m,i,i)
a=m.M
v=m.ExcPending
if v==0{k=e
l=e
n=h
o=0
goto f
}
a:return 0
g:C= *_i32(a,uint32(c)+8)
D= *_i32(a,uint32(c)+16)
d=D
r=q
i:E=int32(*_u8(a,uint32(d+8)))
if E!=0{goto j
}
c:s=r-1
if s!=0{d=d+(32-C<<2&16)
r=s
goto i
}
goto h
j:Fn6527(m,b,d,l1,l5)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
goto c
}
func Fn6499(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,b,h,G,H,I,n,d,c,o,J,p,K,e,L,q int32
var N,i,f,j,r,s,t,O,u,v,w,x,y,k,z,A int32
var B,C,P,D,l,E,g int32
F=m.G0
b=F-4112
m.G0=b
h= -1
G=Fn6487(m,l0,b+16,4095,b+12)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G<0{g=h
goto a
}
I=int32(*_u8(a,uint32(b)+16))
switch I-42{case 0:goto f
default:g=h
case 3:goto g
}
a:m.G0=b+4112
return g
b:return 0
f:i=b+16|1
d:f=i+1
j=int32(*_i8(a,uint32(i)))
r=j&255
if r==32{i=f
goto d
}
if 4294967290<uint32(j-14){i=f
goto d
}
s=1
switch r-43{case 0:t=s
goto e
default:case 2:goto h
}
u=f-1
v=j
w=s
i:x=0
y=v-48
if uint32(y)<=9{goto j
}
l=x
k:if w!=0{goto l
}
E=l
m: *_i32(a,uint32(l1))=E
g=0
goto a
g:n= *_i32(a,uint32(b)+12)
d=n-1
c= *_i32(a,uint32(l0)+176)
if c!=0{goto n
}
o:if d<=0{g=h
goto a
}
e=Fn11462(m,(n+27)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
q=e+20
if d!=0{goto p
}
q: *_i32(a,uint32(l0)+176)=e
N=0
*_u8(a,uint32(d+q))=uint8(N)
g=h
goto a
n:o= *_i32(a,uint32(c)+4)
if o&64!=0{goto c
}
J= *_i32(a,uint32(c))
p=J-1
*_i32(a,uint32(c))=p
if p!=0{goto c
}
if o&128!=0{goto r
}
Fn11415(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
c: *_i32(a,uint32(l0)+176)=0
goto o
r:Fn38023(m,c)
a=m.M
goto c
p:base.MemoryCopy(m,q,b+16|1,d)
goto q
e:O=int32(*_i8(a,uint32(f)))
u=f
v=O
w=t
goto i
h:t=0
goto e
j:k=u+1
z=y
A=x
s:B=10
C=A*B-z
P=int32(*_i8(a,uint32(k)))
D=P-48
if uint32(D)<uint32(B){k=k+1
z=D
A=C
goto s
}
l=C
goto k
l:E=0-l
goto m
}
func Fn6567(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,n,b,o,p,q,g,h,d,r,s,t,u,v,w,x int32
var y,z,A,B,i,C,D,E,e,F,G,j,H,k,I,J int32
var l,K,c int32
f=0
n=m.G0
b=n-32
m.G0=b
if l1<=f{goto e
}
o=Fn6499(m,l0,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<0{e=f
goto c
}
q= *_i32(a,uint32(b)+12)
if q!=2{e=f
goto c
}
g= -1
h=l1
f:d=Fn6501(m,l0,b+4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d==0{c=g
goto b
}
s=Fn6499(m,l0,b+8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s<0{l=d
goto d
}
u=Fn13254(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=u
w= *_i32(a,uint32(b)+8)
x=Fn6565(m,l0,w,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<0{goto g
}
z= *_i32(a,uint32(b)+4)
Fn11557(m,l2,d,z,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn11415(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=h-1
if i==0{goto h
}
C=Fn6499(m,l0,b+12)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C<0{e=d
goto c
}
E= *_i32(a,uint32(b)+12)
if E==2{h=i
goto f
}
e=d
c:if e!=0{l=e
goto d
}
c= -1
b:m.G0=b+32
return c
e:c=f
goto b
d:Fn11415(m,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c= -1
goto b
g:Fn11415(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=int32(*_u8(a,uint32(b)+25))
if G==0{c=g
goto b
}
j= *_i32(a,uint32(b)+16)
H= *_i32(a,uint32(j))
k=H-1
*_i32(a,uint32(j))=k
if k!=0{c=g
goto b
}
I= *_i32(a,uint32(b)+16)
Fn13802(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=g
goto b
h:c=0
goto b
a:return 0
}
func Fn6572(m*base.Module,l0 int32,l1 int32,l2 int64)int32{b:=m.M
var e,f,h,g int64
var i,a,j,d,k,l,n,o,p,q,r,s,t,u,v,w int32
var x,y,z,c,A int32
e=0
i=m.G0
a=i-544
m.G0=a
if l2&-9223372036854775807!=e{goto d
}
j=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+8)))
if j!=7{goto d
}
if l2!=0{goto e
}
f:c=0
b:m.G0=a+544
return c
d:Fn13872(m,1,8645738,0)
b=m.M
A=m.ExcPending
if A!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:f=e
g:d= -1
k=Fn6494(m,l0,a+28,a+8)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if k<0{c=d
goto b
}
n= *(*int32)(unsafe.Add(b,uint32(a)+28))
if n!=43{c=d
goto b
}
o=Fn6487(m,l0,a+288,256,a+24)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<0{c=d
goto b
}
q=Fn6494(m,l0,a+28,a+8)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{c=d
goto b
}
s= *(*int32)(unsafe.Add(b,uint32(a)+28))
switch s-43{case 0:goto h
default:c=d
goto b
case 15:goto i
}
j:goto f
a:return 0
c:g=f+2
if g<l2{f=g
goto g
}
goto j
i:y= *(*int32)(unsafe.Add(b,uint32(a)+24))
h= *(*int64)(unsafe.Add(b,uint32(a)+8))
Fn11550(m,l1,a+288,y,h)
b=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
h:t=Fn6487(m,l0,a+32,256,a+20)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
if t<0{c=d
goto b
}
v= *(*int32)(unsafe.Add(b,uint32(a)+24))
w= *(*int32)(unsafe.Add(b,uint32(a)+20))
Fn11556(m,l1,a+288,v,a+32,w)
b=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
goto c
}
func Fn6641(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,f,b,l,n,o,g,p,q,h,r,s,d,c,t,u int32
var i,v,e,w,j,x int32
k=m.G0
f=16
b=k-f
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+12
if n==8{goto b
}
g=0
c:p=Fn11539(m,l,g,9242667,b)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
if p== -1{goto e
}
h= *_i32(a,uint32(b)+12)
r=int32(*_u8(a,uint32(h)+8))
if r==8{goto f
}
g: *_i32(a,uint32(l1)+8)=2
a:m.G0=b+16
return
b:g=l0+f
goto c
d:return
e: *_i32(a,uint32(l1)+8)=2
goto a
h:c= *_i32(a,uint32(d)+24)
t=int32(*_u8(a,uint32(d)+32))
if t!=10{goto i
}
e= *_i32(a,uint32(c)+8)
w= *_i32(a,uint32(c)+12)
j= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=j
*_i32(a,uint32(l1)+4)=w
*_i32(a,uint32(l1))=e
if j&65280==0{goto a
}
x= *_i32(a,uint32(e))
*_i32(a,uint32(e))=x+1
goto a
f:s= *_i32(a,uint32(h))
d= *_i32(a,uint32(s-8))
if d!=0{goto h
}
goto g
i:u= *_i32(a,uint32(d)+28)
i= *_i32(a,uint32(d)+32)
*_i32(a,uint32(l1)+8)=i
*_i32(a,uint32(l1)+4)=u
*_i32(a,uint32(l1))=c
if i&65280==0{goto a
}
v= *_i32(a,uint32(c))
*_i32(a,uint32(c))=v+1
goto a
}
func Fn6642(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,f,b,l,n,o,g,p,q,h,r,s,d,c,t,u int32
var i,v,e,w,j,x int32
k=m.G0
f=16
b=k-f
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+12
if n==8{goto b
}
g=0
c:p=Fn11539(m,l,g,9242667,b)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
if p== -1{goto e
}
h= *_i32(a,uint32(b)+12)
r=int32(*_u8(a,uint32(h)+8))
if r==8{goto f
}
g: *_i32(a,uint32(l1)+8)=2
a:m.G0=b+16
return
b:g=l0+f
goto c
d:return
e: *_i32(a,uint32(l1)+8)=2
goto a
h:c= *_i32(a,uint32(d)+40)
t=int32(*_u8(a,uint32(d)+48))
if t!=10{goto i
}
e= *_i32(a,uint32(c)+8)
w= *_i32(a,uint32(c)+12)
j= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=j
*_i32(a,uint32(l1)+4)=w
*_i32(a,uint32(l1))=e
if j&65280==0{goto a
}
x= *_i32(a,uint32(e))
*_i32(a,uint32(e))=x+1
goto a
f:s= *_i32(a,uint32(h))
d= *_i32(a,uint32(s-8))
if d!=0{goto h
}
goto g
i:u= *_i32(a,uint32(d)+44)
i= *_i32(a,uint32(d)+48)
*_i32(a,uint32(l1)+8)=i
*_i32(a,uint32(l1)+4)=u
*_i32(a,uint32(l1))=c
if i&65280==0{goto a
}
v= *_i32(a,uint32(c))
*_i32(a,uint32(c))=v+1
goto a
}
func Fn6893(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,b,j,k,l,n,c,o,e,p,q,f,r,s,d int32
var t,u,g,v,w,x,y,z,A,B,C,D,E,F int32
_=z
h=0
i=m.G0
b=i-48
m.G0=b
j= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(b)+39)=uint8(h)
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+40
*_i32(a,uint32(b)+20)=b+39
l=Fn11538(m,k,9136227,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto c
}
c=j-83320
o= *_i32(a,uint32(b)+40)
e=Fn6884(m,c,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e<0{goto d
}
q=int32(*_u8(a,uint32(b)+39))
if q==1{goto e
}
d=0
t=Fn6514(m,d,d,b+44,l2,9844351,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=t
f:v= *_i32(a,uint32(b)+44)
w=Fn6956(m,c,e,v,g,43)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w<0{goto g
}
Fn6979(m,l0,l1,c,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+44)
Fn11415(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+48
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e: *_i32(a,uint32(b)+4)=5
*_i32(a,uint32(b))=9321440
f=0
r=Fn6514(m,f,f,b+44,l2,8635180,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=r
goto f
g:y= *(*int32)(unsafe.Add(a,_consts[61]))
z=Fn11970(m,y,8968751,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+44)
Fn11415(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn7118(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,f,g,q,r,h,s,t,i,d,c,u int32
var v,w,x,y,z,A,e,B,j int32
var k,C,D int64
l=m.G0
b=l-16
m.G0=b
n= *_i32(a,uint32(l0)+28)
if n!=0{goto d
}
p= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(p-16))
if f==0{goto e
}
t=int32(*_u8(a,uint32(f)+8))
k= *_i64(a,uint32(f))
*_u32(a,uint32(b)+8)=uint32(k)
i=base.I32_wrap_i64(int64(uint64(k)>>32))
if t!=0{goto f
}
d=i
g: *_i32(a,uint32(b)+12)=d
if d&2097152!=0{goto h
}
D= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b))=D
z=Fn11835(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=z
c: *_i32(a,uint32(l1))=e
B= *_i32(a,uint32(e)+4)
if B&64!=0{goto i
}
j=262
j: *_i32(a,uint32(l1)+8)=j
b:m.G0=b+16
return
d:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{goto b
}
a:return
e:g= *(*int32)(unsafe.Add(a,_consts[17]))
if g!=0{goto k
}
l:h=0
Fn13876(m,h,8521472,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
k:q= *_i32(a,uint32(g)+16)
r= *(*int32)(unsafe.Add(a,_consts[62]))
if q==r{goto b
}
goto l
f:d=i& -3
goto g
h:if d&2==0{x= *(*int32)(unsafe.Add(a,_consts[63]))
y= *_i32(a,uint32(x)+228)
e=y
goto c
}
c=Fn11437(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c)+16)=9
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
v=0
*_u8(a,uint32(c)+29)=uint8(v)
C= *(*int64)(unsafe.Add(a,_consts[64]))
*_i64(a,uint32(c)+20)=C
w=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
*_u8(a,uint32(c)+28)=uint8(w)
e=c
goto c
i:j=6
goto j
}
func Fn7140(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,g,k,s,t,l,u,b,v,h,i,j,f,w int32
var n,c,d,e,x,o,y,z,A int32
p= *_i32(a,uint32(l0)+28)
if p!=0{goto e
}
r= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(r-16))
if g==0{goto f
}
b= *_i32(a,uint32(g)+8)
v= *_i32(a,uint32(g)+4)
if v&12582912==4194304{goto a
}
h=b+20
i= *_i32(a,uint32(b)+16)
j=0
if i==j{c=j
goto b
}
f=i
g:w=int32(*_u8(a,uint32(f+(h-1))))
if 92!=w{goto h
}
c=h+f-1
b:if c==0{goto a
}
d=h+i+(c^ -1)
e=Fn11462(m,(d+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
o=e+20
if d!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
y=0
*_u8(a,uint32(d+o))=uint8(y)
return
e:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{return
}
c:return
d:return
f:k= *(*int32)(unsafe.Add(a,_consts[17]))
if k!=0{goto k
}
l:l=0
Fn13876(m,l,8521472,l)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
return
k:s= *_i32(a,uint32(k)+16)
t= *(*int32)(unsafe.Add(a,_consts[62]))
if s==t{goto d
}
goto l
a: *_i32(a,uint32(l1))=b
z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{goto m
}
A= *_i32(a,uint32(b))
*_i32(a,uint32(b))=A+1
*_i32(a,uint32(l1)+8)=262
goto d
h:n=f-1
if n!=0{f=n
goto g
}
c=j
goto b
i:base.MemoryCopy(m,o,c+1,d)
goto j
m: *_i32(a,uint32(l1)+8)=6
return
}
func Fn7265(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,e,f,o,p,g,q,c,h,d,r,s int32
var i,t,u,v,w int32
var x,y,z int64
j=m.G0
b=j-32
m.G0=b
k= *_i32(a,uint32(l0)+28)
if k!=0{goto d
}
n= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(n-16))
if e==0{goto e
}
c= *_i32(a,uint32(e))
if c==0{goto f
}
h= *_i32(a,uint32(c)+36)
if h==0{goto c
}
d= *_i32(a,uint32(h)+4)
r=int32(*_u8(a,uint32(c)+5))
if r&2!=0{goto g
}
if d==0{goto c
}
h:i= *_i32(a,uint32(d)+28)
t= *_i32(a,uint32(i)+8)
if t&33554431==0{goto i
}
y= *_i64(a,uint32(i)+4)
*_i64(a,uint32(b)+16)=y
Fn7101(m,b+16,l1,1)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
a:m.G0=b+32
return
d:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto a
}
b:return
e:f= *(*int32)(unsafe.Add(a,_consts[17]))
if f!=0{goto j
}
k:g=0
Fn13876(m,g,8521472,g)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
j:o= *_i32(a,uint32(f)+16)
p= *(*int32)(unsafe.Add(a,_consts[62]))
if o==p{goto a
}
goto k
f: *_i32(a,uint32(l1)+8)=1
goto a
c:v= *_i32(a,uint32(c)+28)
if v&33554431==0{goto l
}
z= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+8)=z
Fn7101(m,b+8,l1,1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
g:if d!=0{goto h
}
x= *(*int64)(unsafe.Add(a,_consts[66]))
*_i64(a,uint32(b)+24)=x
Fn7101(m,b+24,l1,1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto a
i: *_i32(a,uint32(l1)+8)=1
goto a
l: *_i32(a,uint32(l1)+8)=1
goto a
}
func Fn7832(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var G,H,I,b,p,q,d,c,J,r,K,s,L,f,t,i int32
var N,j,g,u,k,v,w,x,l,O,y,z,A,P,e,Q int32
var R,S,T,U,B,V,W,X,Y,Z,C,D int32
var E,n,F,o,h,aa int64
G=m.G0
H=m.G4
if G-H<65536{goto f
}
I=m.G0
b=I-32
m.G0=b
p= *_i32(a,uint32(l2))
if p==0{goto d
}
q=l3+72
d=l2
c=p
g:J= *_i32(a,uint32(l3)+56)
if J!=0{goto d
}
r=d+20
K= *_i32(a,uint32(r))
if K!=0{goto h
}
*_i32(a,uint32(b))=c
Fn7834(m,l3,9563600,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d:m.G0=b+32
return
f:base.Wasm_trap_unreachable()
for{}
i:goto d
e:Fn13516(m,q,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(d+12))
X= *_i32(a,uint32(r))
m.T0[X].(func(*base.Module,int32,int32,int32))(m,l0+W,B,l3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn13519(m,q)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
C=d+24
D= *_i32(a,uint32(C))
if D!=0{d=C
c=D
goto g
}
goto i
c:T=Fn13293(m,t,c,f,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
B=T
goto e
h:s=1
*_i32(a,uint32(b)+16)=s
L= *_i32(a,uint32(d+4))
f=L-s
t= *_i32(a,uint32(l1))
i=int32(*_i8(a,uint32(c)))
if 57<i{goto c
}
if i<=47{goto j
}
k:j=b+24
g=0
u=int32(*_u8(a,uint32(c)))
k=base.B2i32(u==45)
v=c+k
E=int64(*_i8(a,uint32(v)))
if base.B2i32(1<uint32(f))&base.B2i32(E==48)!=0{e=g
goto b
}
if 19<f-k{e=g
goto b
}
n=E-48
*_i64(a,uint32(j))=n
if u==45{goto l
}
w=1
m:if f!=w{goto n
}
h=n
o:P=int32(*_u8(a,uint32(c)))
if P==45{goto p
}
if h<0{e=g
goto b
}
q:e=1
b:if e==0{goto c
}
aa= *_i64(a,uint32(b)+24)
Q=Fn13303(m,t,aa,b+8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
B=Q
goto e
j:if i!=45{goto c
}
N=int32(*_u8(a,uint32(c)+1))
if uint32((N-58)&255)<246{goto c
}
goto k
l:w=2
goto m
n:x=k^ -1+f
F=n
l=v+1
r:O=int32(*_u8(a,uint32(l)))
y=O-48
if 9<uint32(y&255){e=g
goto b
}
o=F*10+base.I64_extend_i32_u(y)&255
*_i64(a,uint32(j))=o
z=1
A=x-z
if A!=0{x=A
F=o
l=l+z
goto r
}
h=o
goto o
p:if h-1<0{e=g
goto b
}
*_i64(a,uint32(j))=0-h
goto q
a:return
}
func Fn7835(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,g,l,n,o,h,i,d,e,p,q,f,r,s,t int32
var u,v,w,x,y,j,z,A,k int32
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+28)=c+ -32
g=Fn13254(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=g
Fn13263(m,g)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+20)
if uint32(o)<12{goto b
}
h= *_i32(a,uint32(l0)+16)
if h==0{goto b
}
i=l2+72
d=h
e=1
c:p= *_i32(a,uint32(l2)+56)
if p!=0{goto b
}
*_i32(a,uint32(b)+16)=1
q= *_i32(a,uint32(l1))
f=Fn13301(m,q,c+-56)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b))=e
s=Fn11088(m,c+-32,20,8444882,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if 20<=uint32(s){goto d
}
e:Fn13516(m,i,c+-36)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn13254(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=v
Fn7832(m,d,f,23386800,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn13519(m,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j= *_i32(a,uint32(d))
if uint32(j)<12{goto b
}
z= *_i32(a,uint32(l0)+16)
A= *_i32(a,uint32(l0)+20)
k=(j+3)& -4
if uint32(k+12)<uint32(z+A-d){d=d+k
e=e+1
goto c
}
b:m.G0=b- -64
return
a:return
d: *_i64(a,uint32(b)+32)=32772479204551781
goto e
}
func Fn7836(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,c,g,p,q,i,r,s,j,e,f,h,t,k,b,d int32
var u,l,v,w,x,y,z,A,n int32
_=z
o=m.G0
c=o-16
m.G0=c
g= *_i32(a,uint32(l0)+12)
p=Fn13257(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=p
i=Fn13251(m,l2,8510794,11)
a=m.M
if i==0{goto c
}
s= *_i32(a,uint32(i))
j= *_i32(a,uint32(s))
if j<=0{goto b
}
if g==0{goto b
}
e=j
f=0
h=1
d:t= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(t+f+4))
if uint32(k)<uint32(e){goto e
}
b=e
f:d=Fn11462(m,(b+28)&-8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i64(a,uint32(d))=94489280513
*_i32(a,uint32(d)+16)=b
*_i64(a,uint32(d)+8)=0
l=d+20
if b!=0{goto g
}
h:x=0
*_u8(a,uint32(b+l))=uint8(x)
*_i32(a,uint32(c)+8)=262
*_i32(a,uint32(c))=d
y= *_i32(a,uint32(l1))
z=Fn13301(m,y,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
n=e-b
if n<=0{goto b
}
if uint32(h)<uint32(g){e=n
f=f+8
h=h+1
goto d
}
b:m.G0=c+16
return
a:return
c:Fn7834(m,l2,8835818,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
e:b=k
goto f
g:v= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(v+f))
base.MemoryCopy(m,l,w,b)
goto h
}
func Fn8117(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,d,v,w,h,x,i,y,n,j,k,l,z,f,o,p int32
var q,r,b,e,A,s,B,c,C,D,g,E,t,F int32
u=m.G0
d=u-16
m.G0=d
v= *_i32(a,uint32(l0)+28)
if v!=0{goto f
}
h= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(h-4148))
if x!=1{goto a
}
i= *_i32(a,uint32(h-4128))
if i==0{goto a
}
y= *_i32(a,uint32(i))
if y!=23672768{goto a
}
n=0
*_i32(a,uint32(d)+12)=n
j=d+12
k= *_i32(a,uint32(i)+4)
if k==n{goto b
}
l= *_i32(a,uint32(k)+56)
if l==0{goto b
}
if j==0{q=l
goto g
}
z= *_i32(a,uint32(k)+60)
o=z
p=l
h: *_i32(a,uint32(j))=o
q=p
g:r=q
i:b= *_i32(a,uint32(d)+12)
if b==0{goto c
}
e=Fn11462(m,(b+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto j
}
*_i32(a,uint32(e)+16)=b
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
s=e+20
if b!=0{goto k
}
l:B=0
*_u8(a,uint32(b+s))=uint8(B)
g=e
d: *_i32(a,uint32(l1))=g
E= *_i32(a,uint32(g)+4)
if E&64!=0{goto m
}
t=262
n: *_i32(a,uint32(l1)+8)=t
e:m.G0=d+16
return
f:Fn11501(m)
a=m.M
w=m.ExcPending
if w==0{goto e
}
j:return
c: *_i32(a,uint32(l1)+8)=6
F= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(l1))=F
goto e
a:c= *_i32(a,uint32(h-4160))
if c==0{goto c
}
C=int32(*_u8(a,uint32(c)+4))
if C&64!=0{g=c
goto d
}
D= *_i32(a,uint32(c))
*_i32(a,uint32(c))=D+1
g=c
goto d
b:f=0
if j==f{r=f
goto i
}
o=f
p=f
goto h
k:base.MemoryCopy(m,s,r,b)
goto l
m:t=6
goto n
}
func Fn8177(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,b,n,e,o,f,g,h,p,q,r,i,c,s,t int32
var u,v,w,d,x,j,y int32
_=q
k= *_i32(a,uint32(l0)+28)
if k!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(b-4128))
if n==0{goto e
}
f=b-4096
g= *_i32(a,uint32(f))
if g==0{goto f
}
c=g
g:s=int32(*_u8(a,uint32(b-4144)))
if s&8!=0{goto h
}
i: *_i32(a,uint32(l1))=c
u=int32(*_u8(a,uint32(c)+4))
if u&64!=0{goto j
}
v= *_i32(a,uint32(c))
*_i32(a,uint32(c))=v+1
*_i32(a,uint32(l1)+8)=262
return
d:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
b:return
e:e=0
Fn13876(m,e,9022530,e)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
return
c:return
k: *_i32(a,uint32(l1)+8)=2
goto c
a:d= *_i32(a,uint32(b-4112))
x= *_i32(a,uint32(b-4108))
j= *_i32(a,uint32(b-4104))
*_i32(a,uint32(l1)+8)=j
*_i32(a,uint32(l1)+4)=x
*_i32(a,uint32(l1))=d
if j&65280==0{goto c
}
y= *_i32(a,uint32(d))
*_i32(a,uint32(d))=y+1
return
l:w=int32(*_u8(a,uint32(h)))
if w==0{goto k
}
goto a
f:h=b-4104
p=int32(*_u8(a,uint32(h)))
if p!=0{goto a
}
q=Fn8172(m,l0+16,b-4168)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
i= *_i32(a,uint32(f))
if i==0{goto l
}
c=i
goto g
h:t=int32(*_u8(a,uint32(b-4104)))
if t!=0{goto a
}
goto i
j: *_i32(a,uint32(l1)+8)=6
return
}
func Fn8356(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,d,s,t,u,v,w,h,i,x,j,e,k,l,n int32
var y,f,o,z,c,A int32
var p,g,B,q,C int64
r=m.G0
b=r-32
m.G0=b
d= *_i32(a,uint32(l0)+16)
s=1
*_u8(a,uint32(b)+23)=uint8(s)
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+23
u=Fn11538(m,t,9600723,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u== -1{goto a
}
w=int32(*_u8(a,uint32(b)+23))
if w==1{goto e
}
g= *_i64(a,uint32(b)+24)
if 0<=g{goto f
}
g: *_i32(a,uint32(l1)+8)=1
a:m.G0=b+32
return
b:return
c:h= *_i32(a,uint32(d-88))
if h==0{goto h
}
j=h+base.I32_wrap_i64(q)*40
e=j+8
k= *_i32(a,uint32(j)+16)
if k&65280==0{c=e
goto d
}
if k&255==10{goto i
}
f=e
j:o= *_i32(a,uint32(f))
z= *_i32(a,uint32(o))
*_i32(a,uint32(o))=z+1
c=f
d:C= *_i64(a,uint32(c))
A= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=A
*_i64(a,uint32(l1))=C
goto a
e:p=int64(*_i32(a,uint32(d-84)))
*_i64(a,uint32(b)+24)=p
q=p
goto c
f:B=int64(*_i32(a,uint32(d-84)))
if g<=B{q=g
goto c
}
goto g
h:i=0
Fn13876(m,i,9057933,i)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto a
i:l= *_i32(a,uint32(e))
n=l+8
y=int32(*_u8(a,uint32(l)+17))
if y==0{c=n
goto d
}
f=n
goto j
}
func Fn8470(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,d,e,l,n,b,o,f,p,i,q,r,s,c,t,u int32
var j,v,g,w,h int32
var x,y int64
k=m.G0
d=k-16
m.G0=d
x=int64(*_u32(a,uint32(l1)+8))
e=Fn13305(m,l0,x)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(e)+8))
if n!=1{goto d
}
*_i32(a,uint32(e)+8)=13
*_i32(a,uint32(e))=0
c=Fn11436(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(c))=l1
u= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=u+1
if l2!=0{goto e
}
*_i32(a,uint32(c)+16)=1
b: *_i32(a,uint32(e))=c
h=c
c:m.G0=d+16
return h
a:return 0
d:b= *_i32(a,uint32(e))
y= *_i64(a,uint32(b)+8)
o= *_i32(a,uint32(b)+16)
*_i32(a,uint32(d)+8)=o
*_i64(a,uint32(d))=y
if l2!=0{goto f
}
*_i32(a,uint32(b)+16)=1
g:Fn13803(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=b
goto c
f:f= *_i32(a,uint32(l2))
p= *_i32(a,uint32(l2)+4)
i= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+16)=i
*_i32(a,uint32(b)+12)=p
*_i32(a,uint32(b)+8)=f
if i&65280==0{goto g
}
q= *_i32(a,uint32(f))
*_i32(a,uint32(f))=q+1
Fn13803(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=b
goto c
e:j= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(c)+16)=j
v= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(c)+12)=v
g= *_i32(a,uint32(l2))
*_i32(a,uint32(c)+8)=g
if j&65280==0{goto b
}
w= *_i32(a,uint32(g))
*_i32(a,uint32(g))=w+1
goto b
}
func Fn8765(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,E,l,F,e,G,H,n,o,I,p,q,r,s,J int32
var f,b,t,u,c,g,v,K,w,d,L,x,y,N,O,h int32
var z,A,B,i,P,Q,C int32
var D int64
j=0
k=1
E= *_i32(a,uint32(l0)+28)
if E!=k{goto c
}
e=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==6{goto d
}
n=1
o=Fn11520(m,e,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if o!=0{f=o
goto b
}
p=e
q=9
r=n
s=4
e:Fn11503(m,q,r,0,s,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
b:b= *_i32(a,uint32(f)+16)
if b!=0{goto f
}
D=0
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=D
return
c:l=1
Fn11502(m,l,l)
a=m.M
F=m.ExcPending
if F==0{p=j
q=k
r=j
s=0
goto e
}
a:return
d:H= *_i32(a,uint32(e))
f=H
goto b
f:t=f+20
u= -1
if b!=1{goto h
}
B=t
i=u
i:P=int32(*_u8(a,uint32(B)))
Q= *_i32(a,uint32((P^i)&255<<2)+uint32(_consts[67]))
C=Q^int32(uint32(i)>>8)
j:D=base.I64_extend_i32_u(C^ -1)
goto g
h:c=t
g=u
v=b& -2
k:K=int32(*_u8(a,uint32(c)))
w=255
d=2
L= *_i32(a,uint32((K^g)&w<<(uint(d)%32))+uint32(_consts[67]))
x=8
y=L^int32(uint32(g)>>(uint(x)%32))
N=int32(*_u8(a,uint32(c+1)))
O= *_i32(a,uint32((y^N)&w<<(uint(d)%32))+uint32(_consts[67]))
h=O^int32(uint32(y)>>(uint(x)%32))
z=c+d
A=v-d
if A!=0{c=z
g=h
v=A
goto k
}
if b&1==0{C=h
goto j
}
B=z
i=h
goto i
}
func Fn8807(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,u,b,j,v,k,w,x,c,y,z,A,B,l,n,o int32
var p,d,q,C,r,D,E,e,f,g,h,F,G,s,t,H int32
var I int32
var J,K int64
i=0
u=m.G0
b=u-16
m.G0=b
*_i64(a,uint32(b)+8)=0
j= *_i32(a,uint32(l0)+28)
if j&-2!=2{goto e
}
k=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==9{goto f
}
g:l=1
n= *(*int32)(unsafe.Add(a,_consts[17]))
if n!=0{goto h
}
o=9
i:if n!=0{goto j
}
p=14
k:e=o
f=k
g=l
h=p
b:Fn11503(m,e,g,0,h,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l:m.G0=b+16
return
c:Fn11185(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
K= *_i64(a,uint32(b)+8)
s=2
if j!=s{goto m
}
t=0
n:Fn8806(m,q,K,s,t,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn11188(m,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto l
e:Fn11502(m,2,3)
a=m.M
v=m.ExcPending
if v==0{e=1
f=i
g=i
h=0
goto b
}
a:return
d:d=l0- -64
q= *_i32(a,uint32(c)+20)
C=int32(*_u8(a,uint32(l0)+72))
if C==4{goto o
}
r=2
D=Fn11526(m,d,b+8,r)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto c
}
e=9
f=d
g=r
h=0
goto b
f:x= *(*int32)(unsafe.Add(a,_consts[68]))
c= *_i32(a,uint32(k))
y= *_i32(a,uint32(c)+16)
if x==y{goto d
}
z= *(*int32)(unsafe.Add(a,_consts[69]))
A= *_i32(a,uint32(c)+16)
if z==A{goto d
}
Fn11510(m,1,8987137,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto g
h:o=l
goto i
j:p=0
goto k
o:J= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=J
goto c
m:t=l0+80
goto n
}
func Fn8949(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,A,B,C,d,k,l int64
var D,b,n,e,E,c,F,o,p,q,r,G,s,t,u,f int32
var H,v,w,x,y,I,z,J,K int32
g=0
D=m.G0
b=D-32
m.G0=b
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
n=16
e=b+n
E=m.G0
c=E-n
m.G0=c
F= *(*int32)(unsafe.Add(a,_consts[70]))
o=Fn37745(m,F,1,c+8)
a=m.M
if o!=0{goto e
}
*_i32(a,uint32(e)+12)=0
h= *_i64(a,uint32(c)+8)
i=1000000000
j=base.I64_div_u_s(h,i)
*_i64(a,uint32(e))=j
A=h-j*i
*_u32(a,uint32(e)+8)=uint32(A)
f:m.G0=c+16
p= *_i32(a,uint32(l0)+28)
if 2<=uint32(p){goto g
}
B=int64(*_i32(a,uint32(b)+24))
C= *_i64(a,uint32(b)+16)
d=B+C*1000000000
if p==0{goto a
}
s=int32(*_u8(a,uint32(l0)+56))
if s==3{goto c
}
if s==2{goto a
}
t=1
u=l0+48
f=Fn11523(m,u,t)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if f==0{goto a
}
if f!=2{goto c
}
v=f
w=t
x=9
y=u
h:Fn11503(m,x,w,0,v,y)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
d:m.G0=b+32
return
e: *(*int32)(unsafe.Add(a,_consts[51]))=o
goto f
a:z=4
*_i32(a,uint32(b)+24)=z
*_i32(a,uint32(b)+8)=z
k=1000000000
l=base.I64_div_u_s(d,k)
*_i64(a,uint32(b)+16)=l
*_i64(a,uint32(b))=d-l*k
J=Fn13259(m,b+16,b)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=J
goto d
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
goto d
g:q=1
r=0
Fn11502(m,r,q)
a=m.M
G=m.ExcPending
if G==0{v=0
w=r
x=q
y=0
goto h
}
b:return
}
func Fn8975(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,c,i,j,x,d,k,y,z,l,A,f,n,B,o,C int32
var p,D,q,r,E,s,t,F,G,H,u,b,I,v,h int32
var g,J,e int64
w=m.G0
c=w-32
m.G0=c
if l0!=0{goto e
}
v=0
*_u8(a,uint32(l1<<4)+uint32(_consts[72]))=uint8(v)
h=v
d:m.G0=c+32
return h
e:i=int32(*_u8(a,uint32(l0)+8))
if i==10{goto f
}
d=l0
k=i
g:switch k&255-4{case 0:goto h
default:case 2:goto i
}
q=int32(*_u8(a,uint32(d)+8))
if q==10{goto j
}
s=d
t=q
k:switch t&255-2{case 0:goto l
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
default:u=8793884
}
A:b=u
a: *_i32(a,uint32(c))=b
Fn13880(m,8486676,c)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
h= -1
goto d
b:p=l1<<4
*_i64(a,uint32(p)+uint32(_consts[71]))=e
D=1
*_u8(a,uint32(p)+uint32(_consts[72]))=uint8(D)
h=0
goto d
h:J= *_i64(a,uint32(d))
e=J
goto b
i:y= *_i32(a,uint32(d))
g=Fn13418(m,y,c+28)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
l= *_i32(a,uint32(c)+28)
if l==0{e=g
goto b
}
*_i32(a,uint32(c)+16)=l
Fn13870(m,2,9204975,c+16)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
f= *_i32(a,uint32(c)+28)
n= *_i32(a,uint32(f)+4)
if n&64!=0{e=g
goto b
}
B= *_i32(a,uint32(f))
o=B-1
*_i32(a,uint32(f))=o
if o!=0{e=g
goto b
}
if n&128!=0{goto B
}
Fn11415(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
e=g
goto b
f:j= *_i32(a,uint32(l0))
x=int32(*_u8(a,uint32(j)+16))
d=j+8
k=x
goto g
c:return 0
B:Fn38023(m,f)
a=m.M
e=g
goto b
y:u=8787396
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
r:F= *_i32(a,uint32(s))
G= *_i32(a,uint32(F)+16)
H= *_i32(a,uint32(G)+4)
b=H+20
goto a
j:r= *_i32(a,uint32(d))
E=int32(*_u8(a,uint32(r)+16))
s=r+8
t=E
goto k
}
func Fn9065(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,b,c,n,o,p,e,d,q,r,s,f,i,j,g,t int32
var u,v,h,k int32
_,_,_=o,r,u
l=m.G0
b=l-16
m.G0=b
c=Fn37930(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if c== -1{goto a
}
if 0<l1{goto c
}
d:if l2!=0{goto e
}
f:d=Fn37930(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if d== -1{goto a
}
if 0<l1{goto g
}
h:if l2!=0{goto i
}
j:i=c<<8&65280|d&255-2
if i==0{goto a
}
j=i
k:g=Fn37930(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if g== -1{goto a
}
if base.B2i32(l1<=0)==0{goto l
}
m:if l2!=0{goto n
}
o:k=j-1
if k!=0{j=k
goto k
}
a:m.G0=b+16
return
b:return
c: *_u8(a,uint32(b)+13)=uint8(c)
o=Fn10962(m,b+13,1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto d
e:e= *_i32(a,uint32(l2))
if uint32(l3)<=uint32(e){goto a
}
*_i32(a,uint32(l2))=e+1
*_u8(a,uint32(e))=uint8(c)
goto f
g: *_u8(a,uint32(b)+14)=uint8(d)
r=Fn10962(m,b+14,1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto h
i:f= *_i32(a,uint32(l2))
if uint32(l3)<=uint32(f){goto a
}
*_i32(a,uint32(l2))=f+1
*_u8(a,uint32(f))=uint8(d)
goto j
l: *_u8(a,uint32(b)+15)=uint8(g)
u=Fn10962(m,b+15,1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto m
n:h= *_i32(a,uint32(l2))
if uint32(l3)<=uint32(h){goto a
}
*_i32(a,uint32(l2))=h+1
*_u8(a,uint32(h))=uint8(g)
goto o
}
func Fn9131(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,s,b,t,g,u,d,v,h,w,x,e,y,i,z,A int32
var j,k,l,n,o,p,B,C,D,E,F,G,H int32
var I,q,J,c,r,K int64
_,_=D,G
f=0
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l0)+28)
if t!=2{goto e
}
d=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto f
}
h=1
w=Fn11526(m,d,b+8,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{j=d
k=h
goto g
}
h:e=l0- -64
y=int32(*_u8(a,uint32(l0)+72))
if y==4{goto i
}
i=2
z=Fn11526(m,e,b,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto j
}
j=e
k=i
g:l=j
n=k
o=9
k:p=0
Fn11503(m,o,n,p,p,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+16
return
c:if c==0{goto l
}
r= *_i64(a,uint32(b)+8)
if c!= -1{goto d
}
if r!=int64(-9223372036854775807-1){goto d
}
F= *(*int32)(unsafe.Add(a,_consts[73]))
G=Fn11991(m,F,0,8668426,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
j:J= *_i64(a,uint32(b))
c=J
goto c
e:g=2
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{l=f
n=f
o=1
goto k
}
a:return
f:I= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=I
goto h
i:q= *_i64(a,uint32(e))
*_i64(a,uint32(b))=q
c=q
goto c
l:C= *(*int32)(unsafe.Add(a,_consts[74]))
D=Fn11991(m,C,0,8698491,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=4
K=base.I64_div_s(r,c)
*_i64(a,uint32(l1))=K
goto b
}
func Fn9277(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,h,C,l,D,E,F,r,G,s,H,I,i,e,f int32
var d,J,c,n,o,j,p,t,u,K,q,v,L,w,N,k int32
var O,x,P,y,z,Q,R,g,A,S int32
B=m.G0
b=B-16
m.G0=b
h= *_i32(a,uint32(l1))
C=int32(*_u8(a,uint32(l1)+8))
if C==6{i=l1
e=h
goto c
}
*_i32(a,uint32(b))=h
l= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=l
D= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=D
if l&65280!=0{goto d
}
r=l
e:if r&255==6{goto f
}
s=Fn11532(m,b,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if s!=0{i=b
e=s
goto c
}
Fn11508(m,1,4,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
A=b
g:Fn13803(m,A)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
h:m.G0=b+16
return
c:f= *_i32(a,uint32(e)+16)
d=Fn11462(m,(f+28)&-8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
c=d+20
if f!=0{goto i
}
j:n=0
*_u8(a,uint32(f+c))=uint8(n)
o= *_i32(a,uint32(e)+16)
if o==n{goto k
}
j=c+o
p=n
l:t=p+(j-1)
if uint32(t)<uint32(c){goto m
}
u=p-1
K=int32(*_u8(a,uint32(t)))
if K==47{p=u
goto l
}
q=u
n:v=q+(j-1)
if uint32(v)<uint32(c){goto o
}
w=q-1
N=int32(*_u8(a,uint32(v)))
if N!=47{q=w
goto n
}
k=w
p:O=int32(*_u8(a,uint32(k+j)))
if O!=47{goto q
}
x=k-1
if uint32(c)<=uint32(j+x){k=x
goto p
}
P=47
*_u16(a,uint32(c))=uint16(P)
g=1
b: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=d
*_i32(a,uint32(d)+16)=g
if i!=b{goto h
}
A=i
goto g
d:E= *_i32(a,uint32(h))
*_i32(a,uint32(h))=E+1
F=int32(*_u8(a,uint32(b)+8))
r=F
goto e
f:G= *_i32(a,uint32(b))
i=b
e=G
goto c
a:return
i:base.MemoryCopy(m,c,e+20,f)
goto j
k:g=0
goto b
m:R=47
*_u16(a,uint32(c))=uint16(R)
g=1
goto b
o:L=46
*_u16(a,uint32(c))=uint16(L)
g=1
goto b
q:y=o+k
z=1
Q=0
*_u8(a,uint32(y+c+z))=uint8(Q)
g=y+z
goto b
}
func Fn9397(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,c,n,H,I,o,J,u,i,v,p,K,d,L,w,N int32
var q,O,P,e,j,x,k,y,z,r,A,B,f,C,b,Q int32
var R,S,T,U,V,D,E,l,s,W,g,X,F,Y,t,Z int32
var aa,h,ab int32
_=S
G=m.G0
c=G-16
m.G0=c
*_i32(a,uint32(c)+12)=0
if l1!=0{goto f
}
n=28001496
g:Fn13316(m,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+16)
o=Fn11472(m,l0+20,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
u=9510910
i=c+12
if o!=0{p=o
goto e
}
v= *_i32(a,uint32(i))
if v!=0{p=v
goto e
}
e=0
b:if e!=0{goto h
}
i:Fn11415(m,o)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
m.G0=c+16
return
f:n=28001344
goto g
a:return
e:K=Fn38005(m,p,u)
a=m.M
d=K+p
L=int32(*_u8(a,uint32(d)))
if L==0{goto j
}
N=Fn37992(m,d,u)
a=m.M
q=N+d
O=int32(*_u8(a,uint32(q)))
if O!=0{goto k
}
*_i32(a,uint32(i))=0
e=d
goto b
j:w=0
*_i32(a,uint32(i))=w
e=w
goto b
k:P=0
*_u8(a,uint32(q))=uint8(P)
*_i32(a,uint32(i))=q+1
e=d
goto b
h:j=e
l:x=int32(*_u8(a,uint32(j)))
if x==0{goto c
}
k=0
y=x
m:z=k+j
r=y&255
if uint32(r-65)<26{goto n
}
A=r
o: *_u8(a,uint32(z))=uint8(A)
B=1
f=k+B
C=int32(*_u8(a,uint32(z+B)))
if C!=0{k=f
y=C
goto m
}
b=Fn11413(m,(k+29)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
if f!=0{goto p
}
q:R=0
*_u8(a,uint32(f+b+20))=uint8(R)
S=Fn13298(m,n,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=int32(*_u8(a,uint32(b)+4))
if U&64!=0{goto c
}
V= *_i32(a,uint32(b))
D=V-1
*_i32(a,uint32(b))=D
if D!=0{goto c
}
Fn38023(m,b)
a=m.M
c:E=9510910
l=c+12
s= *_i32(a,uint32(l))
if s!=0{goto r
}
h=0
d:if h!=0{j=h
goto l
}
goto i
n:A=r|32
goto o
p:base.MemoryCopy(m,b+20,j,f)
goto q
r:W=Fn38005(m,s,E)
a=m.M
g=W+s
X=int32(*_u8(a,uint32(g)))
if X==0{goto s
}
Y=Fn37992(m,g,E)
a=m.M
t=Y+g
Z=int32(*_u8(a,uint32(t)))
if Z!=0{goto t
}
*_i32(a,uint32(l))=0
h=g
goto d
s:F=0
*_i32(a,uint32(l))=F
h=F
goto d
t:aa=0
*_u8(a,uint32(t))=uint8(aa)
*_i32(a,uint32(l))=t+1
h=g
goto d
}
func Fn9487(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,v,w,x,y,d,c,e,f,g,h,i int32
var z,j,k,l,n,o,p,A,B,C,D,E int32
var q,F int64
_=x
r=m.G0
b=r-48
m.G0=b
*_i64(a,uint32(b)+32)=438
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+40
*_i32(a,uint32(b)+20)=b+32
t=Fn11538(m,s,8784366,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
q= *_i64(a,uint32(b)+40)
if 4294967296<=uint64(q+2147483648){goto c
}
w= *(*int32)(unsafe.Add(a,_consts[75]))
x=Fn11547(m,l1,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d= *_i32(a,uint32(l1))
c=base.I32_wrap_i64(q)
*_i32(a,uint32(d-16))=c
if c==0{goto d
}
f=d-8
g=0
h=Fn14145(m,c,g)
a=m.M
*_i64(a,uint32(f))=base.I64_extend_i32_s(h)
if g<=h{goto b
}
i=f
e:z= *_i32(a,uint32(b)+32)
j=Fn14145(m,c,z|1536)
a=m.M
*_i64(a,uint32(i))=base.I64_extend_i32_s(j)
if 0<=j{goto b
}
F= *_i64(a,uint32(b)+40)
k= *(*int32)(unsafe.Add(a,_consts[51]))
l= *(*int32)(unsafe.Add(a,_consts[76]))
if l==0{goto f
}
o=l
g:if uint32(k)<=76{goto h
}
p=0
i:A=int32(*_u16(a,uint32(p<<1)+uint32(_consts[77])))
B= *_i32(a,uint32(o)+20)
C=Fn37851(m,A+26781896,B)
a=m.M
*_i32(a,uint32(b)+8)=C
*_i64(a,uint32(b))=F
Fn10898(m,0,2,8620945,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn13803(m,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
a:return
c:Fn11511(m,1,8961243,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
d:e=d-8
*_i64(a,uint32(e))= -1
i=e
goto e
f:n=28255024
*(*int32)(unsafe.Add(a,_consts[76]))=n
o=n
goto g
h:p=k
goto i
}
func Fn9585(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,e,k,l,g,f,n,o,b,p,h,q,r,s,d,t int32
var i,u,c int32
_=r
j=m.G0
e=j-16
m.G0=e
if l1==1{goto c
}
if l2!=0{goto d
}
d=Fn11476(m,l1,1,24)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if d==0{goto e
}
*_i32(a,uint32(d)+16)=l1
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
if l1!=0{goto f
}
g:u=0
*_u8(a,uint32(l1+i))=uint8(u)
c=d
a:m.G0=e+16
return c
c:k=int32(*_u8(a,uint32(l0)))
l= *_i32(a,uint32(k<<2)+uint32(_consts[78]))
c=l
goto a
d:g=Fn13251(m,l2,l0,l1)
a=m.M
if g!=0{goto h
}
b=Fn11476(m,l1,1,24)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if b==0{goto i
}
*_i32(a,uint32(b)+16)=l1
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
h=b+20
if l1!=0{goto j
}
k:q=0
*_u8(a,uint32(l1+h))=uint8(q)
*_i32(a,uint32(e)+8)=13
*_i32(a,uint32(e))=b
r=Fn13285(m,l2,b,e)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=b
goto a
h:f= *_i32(a,uint32(g))
n=int32(*_u8(a,uint32(f)+4))
if n&64!=0{c=f
goto a
}
o= *_i32(a,uint32(f))
*_i32(a,uint32(f))=o+1
c=f
goto a
b:return 0
i:c=0
goto a
j:base.MemoryCopy(m,h,l0,l1)
goto k
e:c=0
goto a
f:base.MemoryCopy(m,i,l0,l1)
goto g
}
func Fn9593(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,A,d,B,i,C,D,o,E,F,p,e,q,j,b,f int32
var G,r,H,k,l,s,t,u,g,v,h,w,I,J,x,y int32
var K,L,N,c,z,O int32
n= *_i32(a,uint32(l0)+28)
if uint32(n-3)<=4294967293{goto e
}
i=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==6{goto f
}
o=Fn11520(m,i,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if o!=0{p=o
goto d
}
Fn11503(m,9,1,0,4,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
e:Fn11502(m,1,2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
B=m.ExcPending
if B==0{return
}
a:return
d:if n==1{c=0
goto b
}
e=l0- -64
q=int32(*_u8(a,uint32(l0)+72))
if q==8{goto g
}
x=q
h:if x&255==1{c=0
goto b
}
y= *(*int32)(unsafe.Add(a,_consts[79]))
if y==0{goto i
}
L= *_i32(a,uint32(y)+4)
Fn11503(m,4,2,L+20,0,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return
f:D= *_i32(a,uint32(i))
p=D
goto d
b:if c!=0{goto j
}
z=0
k:Fn9590(m,l0,l1,p,z,l2,l2,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
g:j= *_i32(a,uint32(e))
b= *(*int32)(unsafe.Add(a,_consts[79]))
if b==0{c=j
goto b
}
f= *_i32(a,uint32(j)+16)
if f==b{c=j
goto b
}
G=int32(*_u8(a,uint32(b)+16))
if G&1!=0{goto l
}
u=f
m:g= *_i32(a,uint32(u)+8)
v=base.B2i32(g==b)
if g==b{h=v
goto c
}
if g!=0{u=g
goto m
}
h=v
c:w=h
n:if w!=0{goto o
}
J=int32(*_u8(a,uint32(l0)+72))
x=J
goto h
l:r= *_i32(a,uint32(f)+312)
if r==0{goto p
}
H= *_i32(a,uint32(f)+328)
k=H
l=r-1
q:s= *_i32(a,uint32(k))
t=base.B2i32(s==b)
if s==b{h=t
goto c
}
if l!=0{k=k+4
l=l-1
goto q
}
h=t
goto c
p:w=0
goto n
o:I= *_i32(a,uint32(e))
c=I
goto b
i:Fn11503(m,9,2,0,19,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
j:z=c-8
goto k
}
func Fn9797(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,b,j,d,o,p,q,r,s,e,h,t,u,v,f,k int32
var w,i,x,l,y,c int32
var g,z,A int64
n=m.G0
b=n-144
m.G0=b
j=2
if l1==0{c=j
goto a
}
if l2==0{c=j
goto a
}
if l3==0{goto f
}
d=0
if l3==d{e=d
goto b
}
o= *_i32(a,uint32(l3))
if o==0{e=d
goto b
}
p= *_i32(a,uint32(l3)+4)
if p==0{e=d
goto b
}
q= *_i32(a,uint32(l3)+8)
if q==0{e=d
goto b
}
r= *_i32(a,uint32(l3)+12)
if r==0{e=d
goto b
}
s= *_i32(a,uint32(l3)+16)
e=base.B2i32(s!=0)
b:if e==1{h=l3
goto c
}
c=10
a:m.G0=b+144
return c
c:if uint32(l2)<=uint32(l1){goto d
}
t=int32(*_u8(a,uint32(l1)))
if t|32!=118{goto d
}
c=1
goto a
f:h=27826728
goto c
d:g=0
*_i64(a,uint32(b)+96)=g
*_i32(a,uint32(b)+136)=0
*_i64(a,uint32(b)+128)=g
*_i64(a,uint32(b)+120)=g
*_i64(a,uint32(b)+112)=g
*_i64(a,uint32(b)+104)=g
u=91
*_u8(a,uint32(b)+98)=uint8(u)
v=12079
*_u16(a,uint32(b)+96)=uint16(v)
f=l2-l1
if 39<uint32(f){c=1
goto a
}
k=b+96|3
if f!=0{goto g
}
h:w=93
*_u16(a,uint32(f+k))=uint16(w)
i=Fn9781(m,b+12,b+96,f+b+100,h)
a=m.M
x=m.ExcPending
if x!=0{goto e
}
if i!=0{c=i
goto a
}
if l0!=0{goto i
}
j:Fn9780(m,b+12,h)
a=m.M
y=m.ExcPending
if y!=0{goto e
}
c=i
goto a
g:base.MemoryCopy(m,k,l1,f)
goto h
e:return 0
i:l= *_i32(a,uint32(b)+40)
z= *_i64(a,uint32(l))
*_i64(a,uint32(l0))=z
A= *_i64(a,uint32(l)+8)
*_i64(a,uint32(l0)+8)=A
goto j
}
func Fn9803(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,f,t,c,i,j,u,e,v,w,x,y,z,d,k int32
var A,B,C,g,l,h,D,n,E,o,F,G,H,I,p,J int32
var K,L,q,b int32
_=u
r=m.G0
s=m.G4
if r-s<65536{goto g
}
f=23633176
t=m.G0
c=t-16
m.G0=c
i=2
if l0==0{b=i
goto a
}
j=0
if base.B2i32(l1==j)==base.B2i32(l2!=j){b=i
goto a
}
u=23633176
e=0
v= *(*int32)(unsafe.Add(a,_consts[80]))
if v==0{d=e
goto b
}
w= *(*int32)(unsafe.Add(a,_consts[81]))
if w==0{d=e
goto b
}
x= *(*int32)(unsafe.Add(a,_consts[82]))
if x==0{d=e
goto b
}
y= *(*int32)(unsafe.Add(a,_consts[83]))
if y==0{d=e
goto b
}
z= *(*int32)(unsafe.Add(a,_consts[84]))
d=base.B2i32(z!=0)
b:if d!=1{goto h
}
if l1==0{goto d
}
if l0==0{goto i
}
k=1
A= *_i32(a,uint32(l0)+16)
if A!=0{g=k
goto e
}
B= *_i32(a,uint32(l0)+24)
if B!=0{g=k
goto e
}
C= *_i32(a,uint32(l0)+28)
g=base.B2i32(C!=0)
e:l=g
j:if l==0{goto k
}
if l2==0{goto l
}
if uint32(l2)<=uint32(l1){goto d
}
h=l1
m:D=int32(*_u8(a,uint32(h)))
if 10<=uint32((D-48)&255){b=1
goto a
}
n=h+1
if n!=l2{h=n
goto m
}
d:E= *_i32(a,uint32(l0)+76)
if E!=1{goto f
}
o= *_i32(a,uint32(l0)+40)
F= *_i32(a,uint32(l0)+44)
if o==F{goto f
}
G= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[G].(func(*base.Module,int32,int32))(m,f,o)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
f: *_i64(a,uint32(l0)+40)=0
if l1==0{goto n
}
I= *_i32(a,uint32(l0)+76)
if I==0{goto o
}
p: *_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
K=Fn9741(m,l0+40,c+8,f)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
if K!=0{goto q
}
q=3
r:b=q
a:m.G0=c+16
return b
g:base.Wasm_trap_unreachable()
for{}
h:b=10
goto a
i:l=0
goto j
k:b=13
goto a
l:b=1
goto a
c:return 0
n:b=0
goto a
o:p=Fn9771(m,l0,f)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
if p!=0{b=p
goto a
}
goto p
q:q=0
goto r
}
func Fn9850(m*base.Module,l0 int32){a:=m.M
var p,b,e,q,f,r,g,s,d,h,t,c,i,u,j,v int32
var w,x,k,y,z,l,n,A,o,B int32
Fn9833(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b= *_i32(a,uint32(l0)+72)
if b==0{goto b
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
b:g= *_i32(a,uint32(l0)+32)
if g!=0{goto e
}
f:n= *_i32(a,uint32(l0)+40)
if n!=0{goto g
}
h:o= *_i32(a,uint32(l0)+128)
if o!=0{goto i
}
j:return
a:return
d:Fn38023(m,b)
a=m.M
goto b
e:s=int32(*_u16(a,uint32(l0)+30))
if s!=0{goto k
}
l=g
l:Fn38023(m,l)
a=m.M
goto f
k:d=8
h=0
m:t= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(t+d-8))
if c==0{goto c
}
i= *_i32(a,uint32(c)+4)
if i&64!=0{goto c
}
u= *_i32(a,uint32(c))
j=u-1
*_i32(a,uint32(c))=j
if j!=0{goto c
}
if i&128!=0{goto n
}
Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:w= *_i32(a,uint32(l0)+32)
Fn13803(m,w+d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=h+1
y=int32(*_u16(a,uint32(l0)+30))
if uint32(k)<uint32(y){d=d+32
h=k
goto m
}
z= *_i32(a,uint32(l0)+32)
l=z
goto l
n:Fn38023(m,c)
a=m.M
goto c
g:Fn9926(m,n,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+40)=0
goto h
i:Fn9926(m,o,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+128)=0
goto j
}
func Fn9963(m*base.Module,l0 int32)int32{var s,t,A,b,c,u,B,d,e,v,C,f,g,w,D,h int32
var i,x,E,j,k,y,F,l,n,a,G,o,p,z,H,q int32
var r int32
s=8647186
if l0<=127{goto l
}
if 2047<l0{goto m
}
if l0<=511{goto n
}
if l0==512{goto b
}
if l0!=1024{goto a
}
o:t=8993159
A=Fn37997(m,t)
b=A+1
c=Fn38022(m,b)
if c==0{goto d
}
if b==0{goto d
}
base.MemoryCopy(m,c,t,b)
d:return c
a:z=8646096
H=Fn37997(m,z)
q=H+1
r=Fn38022(m,q)
if r==0{goto e
}
if q==0{goto e
}
base.MemoryCopy(m,r,z,q)
e:return r
c:G=Fn37997(m,a)
o=G+1
p=Fn38022(m,o)
if p==0{goto f
}
if o==0{goto f
}
base.MemoryCopy(m,p,a,o)
f:return p
p:a=8835703
goto c
q:y=8599061
F=Fn37997(m,y)
l=F+1
n=Fn38022(m,l)
if n==0{goto g
}
if l==0{goto g
}
base.MemoryCopy(m,n,y,l)
g:return n
r:x=8648264
E=Fn37997(m,x)
j=E+1
k=Fn38022(m,j)
if k==0{goto h
}
if j==0{goto h
}
base.MemoryCopy(m,k,x,j)
h:return k
b:w=8852598
D=Fn37997(m,w)
h=D+1
i=Fn38022(m,h)
if i==0{goto i
}
if h==0{goto i
}
base.MemoryCopy(m,i,w,h)
i:return i
m:if l0<=8191{goto s
}
if base.B2i32(l0!=8192)&base.B2i32(l0!=16384)!=0{goto a
}
v=9045584
C=Fn37997(m,v)
f=C+1
g=Fn38022(m,f)
if g==0{goto j
}
if f==0{goto j
}
base.MemoryCopy(m,g,v,f)
j:return g
l:switch l0{case 0:goto p
case 1,16,64:a=s
goto c
case 2,32:goto b
default:goto a
case 4:goto r
case 8:goto o
}
n:if l0==128{goto b
}
if l0==256{a=s
goto c
}
goto a
s:if l0==2048{goto q
}
if l0!=4096{goto a
}
u=8647126
B=Fn37997(m,u)
d=B+1
e=Fn38022(m,d)
if e==0{goto k
}
if d==0{goto k
}
base.MemoryCopy(m,e,u,d)
k:return e
}
func Fn9976(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aK,aL,c,b,X,d,x,y,e,Y,Z,aa,ab,ac,h,ad int32
var aM,i,z,A,aN,aO,ae,j,aP,af,ag,B,C,aQ,aR,aS int32
var aT,aU,ah,D,ai,E,F,aV,aj,aW,k,aX,aY,aZ,ak,G int32
var al,H,I,a0,am,a1,f,an,a2,ao,J,ap,K,L,a3,aq int32
var a4,g,ar,as,at,l,N,a5,au,n,a6,a7,a8,a9,ba,av int32
var bb,bc,O,o,bd,be,bf,aw,ax,p,P,bg,ay,q,bh,bi int32
var bj,bk,bl,az,bm,bn,Q,r,bo,bp,bq,aA,aB,s,R,br int32
var aC,t,bs,bt,bu,bv,bw,aD,bx,by,S,u,bz,bA,bB,v int32
var T,U,bC,bD,aE,w,bE,aF,aG,V,W,bF,bG,bH,bI,bJ int32
var aH,aI,aJ int64
aK=0
aL=m.G0
c=aL-48
m.G0=c
*_i32(a,uint32(c)+44)=l0
b=Fn38022(m,20)
a=m.M
*_u8(a,uint32(b)+16)=uint8(aK)
*_i64(a,uint32(b)+8)=4294967296
*_i64(a,uint32(b))=0
X=0
d=Fn38022(m,36)
a=m.M
*_i32(a,uint32(d)+24)=1
*_i32(a,uint32(d)+12)=X
*_i64(a,uint32(d)+16)=0
x= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(d))=x
y= *(*int32)(unsafe.Add(a,_consts[86]))
*_i32(a,uint32(d)+4)=y
e= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(d)+8)=e
if x== -1{goto u
}
if 0<x{goto v
}
Y=X
w: *_i32(a,uint32(d))=Y
v:if y== -1{goto x
}
Z=0
if Z<y{goto y
}
aa=Z
z: *_i32(a,uint32(d)+4)=aa
y:ab=1023
if e== -1{h=ab
goto m
}
if 1023<e{h=ab
goto m
}
ac=0
if ac<e{ad=e
goto A
}
h=ac
m: *_i32(a,uint32(d)+8)=h
ad=h
A:aM=Fn38024(m,ad+1,16)
a=m.M
*_i32(a,uint32(d)+32)=0
*_i32(a,uint32(d)+28)=aM
i=39
z= *_i32(a,uint32(b)+4)
if z==0{goto e
}
A= *_i32(a,uint32(b))
if A==0{goto e
}
if uint32(z-1)<uint32(i+A){goto e
}
aN= *_i32(a,uint32(b)+8)
B=aN
C=A
n:base.MemoryCopy(m,B+C,int32(9357956),i)
aQ= *_i32(a,uint32(b)+8)
aR= *_i32(a,uint32(b))
aS=0
*_u8(a,uint32(aQ+aR+i))=uint8(aS)
aT= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aT+i
if l1!=0{goto o
}
aU= *_i32(a,uint32(d)+24)
if aU==0{goto o
}
ah= *(*int32)(unsafe.Add(a,_consts[88]))
if ah!=0{k=ah
goto f
}
D=0
ai= *(*int32)(unsafe.Add(a,_consts[89]))
if ai==D{k=D
goto f
}
E=ai
B:F= *_i32(a,uint32(E)+12)
if F!=0{goto C
}
D:aj= *_i32(a,uint32(E)+32)
if aj!=0{E=aj
goto B
}
k=D
f:Fn9866(m,c+40,8869252,k)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *(*int32)(unsafe.Add(a,_consts[90]))
aZ=int32(*_u8(a,uint32(aY)))
if aZ==0{goto p
}
ak= *(*int32)(unsafe.Add(a,_consts[88]))
if ak!=0{f=ak
goto g
}
G=0
al= *(*int32)(unsafe.Add(a,_consts[89]))
if al==G{f=G
goto g
}
H=al
E:I= *_i32(a,uint32(H)+12)
if I!=0{goto F
}
G:am= *_i32(a,uint32(H)+32)
if am!=0{H=am
goto E
}
f=G
g:if f!=0{goto H
}
an=9160371
I:a2=Fn37990(m,an,8707961)
a=m.M
if a2==0{goto p
}
ao= *(*int32)(unsafe.Add(a,_consts[88]))
if ao!=0{g=ao
goto h
}
J=0
ap= *(*int32)(unsafe.Add(a,_consts[89]))
if ap==J{g=J
goto h
}
K=ap
J:L= *_i32(a,uint32(K)+12)
if L!=0{goto K
}
L:aq= *_i32(a,uint32(K)+32)
if aq!=0{K=aq
goto J
}
g=J
h:if g!=0{goto M
}
ar=9160371
N:as=0
aH= *(*int64)(unsafe.Add(a,_consts[91]))
if aH== -1{goto O
}
o=base.I32_wrap_i64(aH)
i:Fn9865(m,c+36,ar,o)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(c)+36)
bf= *_i32(a,uint32(c)+40)
aw=0
aI= *(*int64)(unsafe.Add(a,_consts[91]))
if aI== -1{goto P
}
r=base.I32_wrap_i64(aI)
j: *_i32(a,uint32(c)+24)=r
*_i32(a,uint32(c)+20)=bf
*_i32(a,uint32(c)+16)=be
Fn9948(m,b,9338904,c+16)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(c)+36)
Fn38023(m,bp)
a=m.M
Q:bA= *_i32(a,uint32(c)+40)
Fn38023(m,bA)
a=m.M
o:Fn9975(m,c+44,b,1,l1,d)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
v=6
T= *_i32(a,uint32(b)+4)
if T==0{goto k
}
U= *_i32(a,uint32(b))
if U==0{goto k
}
if uint32(T-1)<uint32(v+U){goto k
}
bC= *_i32(a,uint32(b)+8)
V=bC
W=U
q:base.MemoryCopy(m,V+W,int32(9342182),v)
bF= *_i32(a,uint32(b)+8)
bG= *_i32(a,uint32(b))
bH=0
*_u8(a,uint32(bF+bG+v))=uint8(bH)
bI= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bI+v
bJ= *_i32(a,uint32(d)+28)
Fn38023(m,bJ)
a=m.M
Fn38023(m,d)
a=m.M
m.G0=c+48
return b
u:Y=2147483647
goto w
x:aa=2147483647
goto z
e:aO= *_i32(a,uint32(b)+8)
ae=1063
j=Fn38025(m,aO,z+ae)
a=m.M
*_i32(a,uint32(b)+8)=j
aP= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aP+ae
af= *_i32(a,uint32(b))
if af!=0{B=j
C=af
goto n
}
ag=0
*_u8(a,uint32(j))=uint8(ag)
B=j
C=ag
goto n
R:aW= *_i32(a,uint32(F)+104)
k=aW
goto f
C:aV=int32(*_u8(a,uint32(F)))
if aV!=1{goto R
}
goto D
a:return 0
p:bq= *_i32(a,uint32(c)+40)
aA=0
aJ= *(*int64)(unsafe.Add(a,_consts[91]))
if aJ== -1{goto S
}
u=base.I32_wrap_i64(aJ)
l: *_i32(a,uint32(c)+4)=u
*_i32(a,uint32(c))=bq
Fn9948(m,b,9338881,c)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto Q
T:a1= *_i32(a,uint32(I)+104)
f=a1
goto g
F:a0=int32(*_u8(a,uint32(I)))
if a0!=1{goto T
}
goto G
H:an=f+20
goto I
U:a4= *_i32(a,uint32(L)+104)
g=a4
goto h
K:a3=int32(*_u8(a,uint32(L)))
if a3!=1{goto U
}
goto L
M:ar=g+20
goto N
O:at= *(*int32)(unsafe.Add(a,_consts[89]))
if at==0{O=as
goto r
}
l=at
V:N= *_i32(a,uint32(l)+12)
if N!=0{goto W
}
X:au= *_i32(a,uint32(l)+32)
if au!=0{l=au
goto V
}
O=as
r:o=O
goto i
Y:n= *_i32(a,uint32(l))
if n==0{goto Z
}
a8= *(*int32)(unsafe.Add(a,_consts[17]))
if a8==0{goto b
}
a9=int32(*_u8(a,uint32(n)+24))
if a9!=149{goto b
}
ba= *_i32(a,uint32(n)+20)
if ba!=0{goto b
}
av= *(*int32)(unsafe.Add(a,_consts[92]))
if av==0{goto b
}
bb= *_i32(a,uint32(av)+20)
o=bb
goto i
W:a5=int32(*_u8(a,uint32(N)))
if a5!=1{goto Y
}
goto X
Z:a6= *_i32(a,uint32(N)+68)
a7= *_i32(a,uint32(a6)+20)
o=a7
goto i
b:bc= *_i32(a,uint32(n)+20)
O=bc
goto r
P:ax= *(*int32)(unsafe.Add(a,_consts[89]))
if ax==0{Q=aw
goto s
}
p=ax
aa:P= *_i32(a,uint32(p)+12)
if P!=0{goto ab
}
ac:ay= *_i32(a,uint32(p)+32)
if ay!=0{p=ay
goto aa
}
Q=aw
s:r=Q
goto j
ad:q= *_i32(a,uint32(p))
if q==0{goto ae
}
bj= *(*int32)(unsafe.Add(a,_consts[17]))
if bj==0{goto c
}
bk=int32(*_u8(a,uint32(q)+24))
if bk!=149{goto c
}
bl= *_i32(a,uint32(q)+20)
if bl!=0{goto c
}
az= *(*int32)(unsafe.Add(a,_consts[92]))
if az==0{goto c
}
bm= *_i32(a,uint32(az)+20)
r=bm
goto j
ab:bg=int32(*_u8(a,uint32(P)))
if bg!=1{goto ad
}
goto ac
ae:bh= *_i32(a,uint32(P)+68)
bi= *_i32(a,uint32(bh)+20)
r=bi
goto j
c:bn= *_i32(a,uint32(q)+20)
Q=bn
goto s
S:aB= *(*int32)(unsafe.Add(a,_consts[89]))
if aB==0{S=aA
goto t
}
s=aB
af:R= *_i32(a,uint32(s)+12)
if R!=0{goto ag
}
ah:aC= *_i32(a,uint32(s)+32)
if aC!=0{s=aC
goto af
}
S=aA
t:u=S
goto l
ai:t= *_i32(a,uint32(s))
if t==0{goto aj
}
bu= *(*int32)(unsafe.Add(a,_consts[17]))
if bu==0{goto d
}
bv=int32(*_u8(a,uint32(t)+24))
if bv!=149{goto d
}
bw= *_i32(a,uint32(t)+20)
if bw!=0{goto d
}
aD= *(*int32)(unsafe.Add(a,_consts[92]))
if aD==0{goto d
}
bx= *_i32(a,uint32(aD)+20)
u=bx
goto l
ag:br=int32(*_u8(a,uint32(R)))
if br!=1{goto ai
}
goto ah
aj:bs= *_i32(a,uint32(R)+68)
bt= *_i32(a,uint32(bs)+20)
u=bt
goto l
d:by= *_i32(a,uint32(t)+20)
S=by
goto t
k:bD= *_i32(a,uint32(b)+8)
aE=1030
w=Fn38025(m,bD,T+aE)
a=m.M
*_i32(a,uint32(b)+8)=w
bE= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=bE+aE
aF= *_i32(a,uint32(b))
if aF!=0{V=w
W=aF
goto q
}
aG=0
*_u8(a,uint32(w))=uint8(aG)
V=w
W=aG
goto q
}
func Fn10212(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,e,q,r,f,s,t,u,g,v,b,c,w,h int32
var x,d,i,j,y,z,A,k,l,B,C,D int32
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
e=32
m.G0=p-e
q=int32(*(*uint8)(unsafe.Add(a,_consts[93])))
if q&e==0{goto d
}
f= *(*int32)(unsafe.Add(a,_consts[94]))
if f==0{goto e
}
t= *(*int32)(unsafe.Add(a,_consts[95]))
u= *_i32(a,uint32(t)+16)
g=m.T0[u].(func(*base.Module,int32)int32)(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=Fn37997(m,g)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
x=0
*_u8(a,uint32(b+h))=uint8(x)
d= *(*int32)(unsafe.Add(a,_consts[94]))
if d!=0{goto h
}
b:D=m.G0
m.G0=D+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn13870(m,8,9066203,0)
a=m.M
r=m.ExcPending
if r==0{goto b
}
a:return
e:Fn13870(m,8,9033858,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:base.MemoryCopy(m,h,g,b)
goto g
h:i= *(*int32)(unsafe.Add(a,_consts[95]))
j= *_i32(a,uint32(i)+12)
if j!=0{goto i
}
k=i
l=d
j:B= *_i32(a,uint32(k)+4)
m.T0[B].(func(*base.Module,int32))(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[94]))=0
goto b
i:m.T0[j].(func(*base.Module,int32))(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[95]))
A= *(*int32)(unsafe.Add(a,_consts[94]))
k=z
l=A
goto j
}
func Fn10245(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,f,o,p,q,r,c,s,g,t,u,v,w,x int32
var h,y,i,d,z,e,A int32
var j,B,k int64
l= *_i32(a,uint32(l0))
if l!=0{goto e
}
f:w= *_i32(a,uint32(l1))
if w==0{goto d
}
x= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=x
B= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=B
k= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=k
if base.I32_wrap_i64(k)==28090144{goto g
}
h:d= *_i32(a,uint32(l0)+12)
if d!=0{goto i
}
j:e= *_i32(a,uint32(l0)+16)
if e==0{goto d
}
A= *_i32(a,uint32(e))
*_i32(a,uint32(e))=A+1
d:return
e:b= *_i32(a,uint32(l0)+12)
if b==0{goto b
}
n= *_i32(a,uint32(b))
f=n-1
*_i32(a,uint32(b))=f
if f==0{goto k
}
p= *_i32(a,uint32(b)+4)
if p&-1008!=0{goto b
}
Fn13207(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:Fn11603(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c= *_i32(a,uint32(l0)+16)
if c==0{goto c
}
s= *_i32(a,uint32(c))
g=s-1
*_i32(a,uint32(c))=g
if g==0{goto l
}
u= *_i32(a,uint32(c)+4)
if u&-1008!=0{goto c
}
Fn13207(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:j=0
*_i64(a,uint32(l0)+12)=j
*_i64(a,uint32(l0)+4)=j
*_i32(a,uint32(l0))=0
goto f
k:Fn13596(m,b)
a=m.M
o=m.ExcPending
if o==0{goto b
}
a:return
l:Fn13596(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto c
g:h=Fn11446(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i= *_i32(a,uint32(l0))
base.MemoryCopy(m,h,i,int32(156))
*_i32(a,uint32(i)+8)=0
*_i32(a,uint32(l0))=h
goto h
i:z= *_i32(a,uint32(d))
*_i32(a,uint32(d))=z+1
goto j
}
func Fn10324(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,q,b,r,s,t,u,e,c,v,w,f,g,x,y,z int32
var A,B,h,i,C,j,k,D,l,E,n,F,o,G,H,p int32
var I int32
d=0
q=m.G0
b=q-32
m.G0=b
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=d
s= *(*int32)(unsafe.Add(a,_consts[96]))
*_i32(a,uint32(b)+20)=s
*_i32(a,uint32(b)+16)=b+28
t=Fn11538(m,r,9602952,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
e= *_i32(a,uint32(b)+28)
if e!=0{goto c
}
h=d
i=0
d:C= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(C-16))
if j!=0{goto e
}
p=0
Fn13876(m,p,8858859,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:m.G0=b+32
return
a:return
c:c= *_i32(a,uint32(e))
v= *_i32(a,uint32(c)+20)
w= *_i32(a,uint32(v))
f=c-w
g= *_i32(a,uint32(f))
if g!=0{A= *_i32(a,uint32(g))
B= *_i32(a,uint32(A)+32)
h=B
i=f
goto d
}
x= *_i32(a,uint32(c)+16)
y= *_i32(a,uint32(x)+4)
*_i32(a,uint32(b))=y
Fn10898(m,0,2,9202913,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e:k=Fn15696(m,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if k==0{goto f
}
n=Fn15415(m,k,h,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if n==0{goto g
}
Fn1735(m,n,l1,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
f:l=0
Fn10898(m,l,2,8858896,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:o=0
Fn10898(m,o,8,8922090,o)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn10333(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,f,r,s,t,u,g,h,v,c,i,j int32
var d,w,e,k,x,y,z,A,B,C,D,l int32
n=m.G0
b=n-80
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[97]))
*_i32(a,uint32(b)+20)=q
*_i32(a,uint32(b+32))=b+76
*_i32(a,uint32(b+36))=b- -64
*_i32(a,uint32(b+40))=b+68
*_i32(a,uint32(b+44))=b+56
*_i32(a,uint32(b)+16)=b+52
*_i32(a,uint32(b)+24)=b+72
*_i32(a,uint32(b)+28)=b+60
if p==8{goto d
}
f=0
e:r=Fn11539(m,o,f,9600094,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(b)+52)
u= *_i32(a,uint32(t))
g= *_i32(a,uint32(u-8))
if g==0{goto f
}
c= *_i32(a,uint32(b)+76)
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
w=int32(*_u8(a,uint32(d)))
e=base.B2i32(w&255!=0)
c:k=e
h:if k!=0{goto i
}
z= *_i32(a,uint32(b)+72)
A= *_i32(a,uint32(b)+76)
B= *_i32(a,uint32(b)+68)
C=Fn16104(m,g,z,A,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto j
}
l=3
k: *_i32(a,uint32(l1)+8)=l
b:m.G0=b+80
return
d:f=l0+16
goto e
a:return
f:h=0
Fn13876(m,h,8520852,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:k= -1
goto h
i: *_i32(a,uint32(b))=8938838
x= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+4)=x
Fn11511(m,3,8759905,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:l=2
goto k
}
func Fn10337(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,f,r,s,t,u,g,h,v,c,i,j int32
var d,w,e,k,x,y,z,A,B,C,D,l int32
n=m.G0
b=n-80
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[97]))
*_i32(a,uint32(b)+20)=q
*_i32(a,uint32(b+32))=b+76
*_i32(a,uint32(b+36))=b- -64
*_i32(a,uint32(b+40))=b+68
*_i32(a,uint32(b+44))=b+56
*_i32(a,uint32(b)+16)=b+52
*_i32(a,uint32(b)+24)=b+72
*_i32(a,uint32(b)+28)=b+60
if p==8{goto d
}
f=0
e:r=Fn11539(m,o,f,9600094,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(b)+52)
u= *_i32(a,uint32(t))
g= *_i32(a,uint32(u-8))
if g==0{goto f
}
c= *_i32(a,uint32(b)+76)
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
w=int32(*_u8(a,uint32(d)))
e=base.B2i32(w&255!=0)
c:k=e
h:if k!=0{goto i
}
z= *_i32(a,uint32(b)+72)
A= *_i32(a,uint32(b)+76)
B= *_i32(a,uint32(b)+68)
C=Fn16103(m,g,z,A,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto j
}
l=3
k: *_i32(a,uint32(l1)+8)=l
b:m.G0=b+80
return
d:f=l0+16
goto e
a:return
f:h=0
Fn13876(m,h,8520852,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:k= -1
goto h
i: *_i32(a,uint32(b))=8937192
x= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+4)=x
Fn11511(m,3,8759905,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:l=2
goto k
}
func Fn10419(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32){a:=m.M
var x,e,b,f,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,d,L,N,k,i,O,g,l,n,o,P,Q,j,p,q int32
var r,s,t,u,v,h,R int32
var w,S,c int64
x=m.G0
e=x-16
m.G0=e
b=l0+248
g:f=1
y=Fn10417(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{d=f
goto b
}
A= *_i32(a,uint32(b))
switch A-2{case 0:goto j
case 1:goto k
default:goto g
}
b:L= *_i32(a,uint32(l0)+304)
if L!=0{goto l
}
m:if d==0{goto h
}
R=int32(*_u8(a,uint32(l3)+8))
if R==0{goto h
}
*_i32(a,uint32(l3)+8)=0
h:m.G0=e+16
return
i:d=0
goto b
n:C=Fn13254(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+320)=775
*_i32(a,uint32(l0)+312)=C
Fn10418(m,l0,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn13803(m,l0+312)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if l3==0{goto f
}
G=Fn10417(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto f
}
I= *_i32(a,uint32(b))
if I==4{goto f
}
Fn13803(m,l3)
a=m.M
J=m.ExcPending
if J==0{*_i32(a,uint32(l3)+8)=0
d=f
goto b
}
a:return
k:w= *_i64(a,uint32(l2))
if l1!=w{goto o
}
goto n
j:if l1==0{*_i32(a,uint32(l3)+8)=1
goto i
}
*_i64(a,uint32(e))=l1
Fn10898(m,0,2,9011449,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=f
goto b
o: *_i64(a,uint32(l2))=w+1
goto g
f:K=int32(*_u8(a,uint32(l3)+8))
if K==0{d=f
goto b
}
S= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=S+1
goto i
l:N= *_i32(a,uint32(b))
switch N-3{case 0:goto p
default:case 2:goto q
case 3:goto r
case 4:goto s
case 6:goto t
}
c:c=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
goto m
d:Fn38023(m,h)
a=m.M
goto c
e:v= *_i32(a,uint32(b)+8)
if v==0{goto c
}
h=v
goto d
t:u= *_i32(a,uint32(b)+4)
if u==0{goto e
}
Fn38023(m,u)
a=m.M
goto e
s:t= *_i32(a,uint32(b)+4)
if t==0{goto e
}
Fn38023(m,t)
a=m.M
goto e
r:q= *_i32(a,uint32(b)+4)
if q!=0{goto u
}
v:r= *_i32(a,uint32(b)+8)
if r!=0{goto w
}
x:s= *_i32(a,uint32(b)+12)
if s!=0{h=s
goto d
}
goto c
q:p= *_i32(a,uint32(b)+4)
if p!=0{h=p
goto d
}
goto c
p:k= *_i32(a,uint32(b)+4)
if k!=0{goto y
}
z:i= *_i32(a,uint32(b)+8)
O= *_i32(a,uint32(b)+12)
if i!=O{goto A
}
j=i
B:if j!=0{h=j
goto d
}
goto c
y:Fn38023(m,k)
a=m.M
goto z
A:g=i
C:l= *_i32(a,uint32(g))
if l!=0{goto D
}
E:n= *_i32(a,uint32(g+4))
if n!=0{goto F
}
G:o=g+8
P= *_i32(a,uint32(b)+12)
if o!=P{g=o
goto C
}
Q= *_i32(a,uint32(b)+8)
j=Q
goto B
D:Fn38023(m,l)
a=m.M
goto E
F:Fn38023(m,n)
a=m.M
goto G
u:Fn38023(m,q)
a=m.M
goto v
w:Fn38023(m,r)
a=m.M
goto x
}
func Fn10424(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,c,h,i,u,f,j,v,k,w,x,y,z,b int32
var d,A,B,C,l,n,o,D,E,e,p,F,G,q,H,g int32
_=B
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
c=t-16
m.G0=c
h=int32(*_u8(a,uint32(l1)+8))
if h==10{goto f
}
f=l1
j=h
g:switch j&255-7{case 0:goto h
case 1:goto i
default:}
a:m.G0=c+16
return
e:base.Wasm_trap_unreachable()
for{}
c:if b==0{goto a
}
d= *_i32(a,uint32(b)+4)
if d&64==0{goto j
}
n=d
k:o= *_i32(a,uint32(b)+20)
if o!=0{goto l
}
g=n
m:if g&64!=0{goto a
}
*_i32(a,uint32(b)+4)=g& -97
goto a
i:k= *_i32(a,uint32(f))
w= *_i32(a,uint32(k)+20)
x= *_i32(a,uint32(w)+56)
y=m.T0[x].(func(*base.Module,int32)int32)(m,k)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
b=y
goto c
h:v= *_i32(a,uint32(f))
b=v
goto c
f:i= *_i32(a,uint32(l1))
u=int32(*_u8(a,uint32(i)+16))
f=i+8
j=u
goto g
b:return
j:if d&32==0{l=d|32
*_i32(a,uint32(b)+4)=l
n=l
goto k
}
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=base.I64_extend_i32_u(b)
A= *_i32(a,uint32(l0)+4)
B=Fn13301(m,A,c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto a
l:D= *_i32(a,uint32(b)+8)
E= *_i32(a,uint32(b)+16)
e=E
p=o
n:F=int32(*_u8(a,uint32(e+8)))
if F!=0{goto o
}
d:q=p-1
if q!=0{e=e+(32-D<<2&16)
p=q
goto n
}
H= *_i32(a,uint32(b)+4)
g=H
goto m
o:Fn10424(m,l0,e)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto d
goto d
}
func Fn10481(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,b,l,n,o,d,f,p,q,r,g,h,s,i,t int32
var u,v,w,x,j int32
var k,y,z int64
e=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+60)=e
*_i32(a,uint32(b)+56)=e
k=0
*_i64(a,uint32(b)+48)=k
*_i64(a,uint32(b)+40)=k
*_i64(a,uint32(b)+24)=8192
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -24
*_i32(a,uint32(c+-44))=c+ -40
*_i32(a,uint32(b))=c+ -28
*_i32(a,uint32(b)+4)=c+ -4
*_i32(a,uint32(b)+8)=c+ -8
*_i32(a,uint32(b)+12)=c+ -16
n=Fn11538(m,l,8794519,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
d= *_i32(a,uint32(b)+36)
f= *_i32(a,uint32(d)+16)
if f==0{goto d
}
q= *_i32(a,uint32(b)+56)
if q==0{goto e
}
f:r= *_i32(a,uint32(l0)+16)
g=r-32
h= *_i32(a,uint32(g))
if h==0{goto c
}
s=int32(*_u8(a,uint32(h)+14))
if s!=1{goto c
}
i=0
Fn13876(m,i,9049254,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b- -64
return
a:return
d:Fn11516(m,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e: *_i32(a,uint32(b)+56)=f
*_i32(a,uint32(b)+60)=d+20
goto f
c:u= *_i32(a,uint32(b)+60)
y= *_i64(a,uint32(b)+48)
z= *_i64(a,uint32(b)+40)
v= *_i32(a,uint32(b)+24)
w=Fn10479(m,g,d+20,u,y,z,-1,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto g
}
j=3
h: *_i32(a,uint32(l1)+8)=j
goto b
g:j=2
goto h
}
func Fn10620(m*base.Module,l0 int32){a:=m.M
var g,h,i,j,k,l,n,o,p,e,q,r,s,b,t,u int32
var v,w,c,x,y,z,A,B,d,C,D,E,f,F,G,H int32
var I,J,K int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+864)
k= *_i32(a,uint32(j)+148)
m.T0[k].(func(*base.Module,int32))(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+864)
o= *_i32(a,uint32(n)+152)
m.T0[o].(func(*base.Module,int32))(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e= *_i32(a,uint32(l0)+136)
if e!=0{goto d
}
e:b= *_i32(a,uint32(l0))
if b!=0{goto f
}
g:c= *_i32(a,uint32(l0)+4)
if c!=0{goto h
}
i:d= *_i32(a,uint32(l0)+8)
if d!=0{goto j
}
k:f= *_i32(a,uint32(l0)+788)
if f!=0{goto l
}
b:H=int32(*_u8(a,uint32(l0)+868))
I= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[I].(func(*base.Module,int32,int32))(m,l0,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=m.G0
m.G0=K+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:q= *_i32(a,uint32(e)+556)
r= *_i32(a,uint32(q))
m.T0[r].(func(*base.Module,int32))(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+136)=0
goto e
f:t= *_i32(a,uint32(l0)+788)
if b!=0{goto m
}
n: *_i32(a,uint32(l0))=0
goto g
m:u= *_i32(a,uint32(b)+8)
v= *_i32(a,uint32(u)+32)
m.T0[v].(func(*base.Module,int32,int32,int32))(m,b,t,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto n
h:x= *_i32(a,uint32(l0)+788)
y= *_i32(a,uint32(l0)+136)
if c!=0{goto o
}
p: *_i32(a,uint32(l0)+4)=0
goto i
o:z= *_i32(a,uint32(c))
A= *_i32(a,uint32(z)+60)
m.T0[A].(func(*base.Module,int32,int32,int32))(m,c,x,y)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto p
j:if d!=0{goto q
}
r: *_i32(a,uint32(l0)+8)=0
goto k
q:C=int32(*_u8(a,uint32(d)+4))
D= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[D].(func(*base.Module,int32,int32))(m,d,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto r
l:F=int32(*_u8(a,uint32(l0)+868))
Fn10803(m,f,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
goto b
}
func Fn10789(m*base.Module,l0 int32){a:=m.M
var i,s,t,u,v,j,c,d,k,w,e,x,l,y,n,z int32
var A,B,b,o,C,f,D,E,F,g,G,p,H,q,I,h int32
var J,K,L,N,r,O,P,Q int32
i=0
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
m.G0=u-32
v=int32(*_u8(a,uint32(l0)+16))
if v==1{goto e
}
f:f= *_i32(a,uint32(l0)+20)
if f!=0{goto g
}
h:g= *_i32(a,uint32(l0)+28)
if g!=0{goto i
}
h= *_i32(a,uint32(l0)+24)
if h==0{goto b
}
J= *_i32(a,uint32(h)+20)
m.T0[J].(func(*base.Module,int32))(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
b:L= *_i32(a,uint32(l0)+32)
Fn10551(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
r= *_i32(a,uint32(l0)+32)
O= *_i32(a,uint32(r))
P= *_i32(a,uint32(O))
*_i32(a,uint32(r)+4)=P
Q=m.G0
m.G0=Q+32
return
d:base.Wasm_trap_unreachable()
for{}
e:j= *_i32(a,uint32(l0)+8)
if j!=0{goto j
}
k:C=0
*_u8(a,uint32(l0)+16)=uint8(C)
goto f
j:c=i
d=j
k=i
l:w= *_i32(a,uint32(l0)+12)
e=w+c
x=int32(*_u8(a,uint32(e+9)))
if x==0{b=d
goto c
}
l= *_i32(a,uint32(e))
y= *_i32(a,uint32(l))
n=y-1
*_i32(a,uint32(l))=n
if n!=0{b=d
goto c
}
z= *_i32(a,uint32(e))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+8)
b=B
c:o=k+1
if uint32(o)<uint32(b){c=c+16
d=b
k=o
goto l
}
goto k
a:return
g:D= *_i32(a,uint32(f)+4)
E= *_i32(a,uint32(D)+28)
m.T0[E].(func(*base.Module,int32))(m,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
goto h
i:G= *_i32(a,uint32(g)+16)
p= *_i32(a,uint32(l0))
if p!=0{goto m
}
q=0
n:m.T0[G].(func(*base.Module,int32,int32))(m,g,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
goto b
m:H= *_i32(a,uint32(p)+788)
q=H
goto n
}
func Fn11048(m*base.Module,l0 int32)int32{a:=m.M
var i,w,h,q,x,r,y,j,k,b,c,d,s,t,u,v int32
var l,n,o,p,z,A,e,f,g,B,C int32
_=B
i=0
w=m.G0
h=w-16
m.G0=h
q=Fn13254(m)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(h)+8)=775
*_i32(a,uint32(h))=q
r= *(*int32)(unsafe.Add(a,_consts[99]))
y= *(*int32)(unsafe.Add(a,_consts[100]))
if r!=0{goto e
}
j=y
f:if j==0{goto d
}
k=j
b=i
c=i
d=i
g:s=int32(*_u8(a,uint32(k)))
switch s-67{case 0,32:goto h
case 1,2,3,5,6,7,8,9,10,11,12,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,33,34,35,37,38,39,40,41,42,43,44:e=b
f=c
g=d
goto a
case 4,36:goto i
case 13,45:goto j
default:}
if s==0{goto d
}
e=b
f=c
g=d
a:k=k+1
b=e
c=f
d=g
goto g
b:return 0
d:B=Fn13286(m,28089216,l0,h)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
m.G0=h+16
return 0
e:j=r
goto f
c:z= *_i32(a,uint32(l))
Fn11051(m,q,z)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
e=n
f=o
g=p
goto a
h:v=1
if b!=0{e=v
f=c
g=d
goto a
}
l=28086392
n=v
o=c
p=d
goto c
j:u=1
if c==0{l=28086360
n=b
o=u
p=d
goto c
}
e=b
f=u
g=d
goto a
i:t=1
if d==0{l=28086376
n=b
o=c
p=t
goto c
}
e=b
f=c
g=t
goto a
}
func Fn11201(m*base.Module)int32{a:=m.M
var b,g,e,f,d,w,h,x,i,j,k,l,c,n,y,o int32
var z,p,q,r,A,s,B,t,u,v int32
b= *(*int32)(unsafe.Add(a,_consts[101]))
if b==0{}else{g= *(*int32)(unsafe.Add(a,_consts[102]))
e=32-g<<2&16
f= *(*int32)(unsafe.Add(a,_consts[69]))
d= *(*int32)(unsafe.Add(a,_consts[103]))
if b&1!=0{w=int32(*_u8(a,uint32(d)+8))
if w==0{}else{h= *_i32(a,uint32(d))
x= *_i32(a,uint32(h)+16)
if x!=f{}else{i= *_i32(a,uint32(h)+20)
j=0
*_i32(a,uint32(i)+116)=j
*_i32(a,uint32(i)+104)=j
}
}
k=d+e
l=b-1
}else{k=d
l=b
}
if b==1{}else{c=k
n=l
for{y=int32(*_u8(a,uint32(c+8)))
if y==0{}else{o= *_i32(a,uint32(c))
z= *_i32(a,uint32(o)+16)
if z!=f{}else{p= *_i32(a,uint32(o)+20)
q=0
*_i32(a,uint32(p)+116)=q
*_i32(a,uint32(p)+104)=q
}
}
r=c+(0-g<<2&16)
A=int32(*_u8(a,uint32(r+40)))
if A==0{}else{s= *_i32(a,uint32(r+32))
B= *_i32(a,uint32(s)+16)
if B!=f{}else{t= *_i32(a,uint32(s)+20)
u=0
*_i32(a,uint32(t)+116)=u
*_i32(a,uint32(t)+104)=u
}
}
v=n-2
if v!=0{c=c+e+e
n=v
continue
}
break
break
}
}
}
return 0
}
func Fn11418(m*base.Module,l0 int32)int32{a:=m.M
var n,c,b,d,e,o,h,p,q,r,i,s,t,f,u,v int32
var w,x,j,g,y,z int32
var k,l int64
_=v
n=m.G0
c=n-32
m.G0=c
b= *(*int32)(unsafe.Add(a,_consts[104]))
d= *_i32(a,uint32(b)+148)
e= *_i32(a,uint32(b)+140)
if base.B2i32(uint32(e)<=uint32(d))&base.B2i32(uint32(l0)<=uint32(d-e))!=0{goto c
}
o= *_i32(a,uint32(b)+152)
h=int32(*_u8(a,uint32(b)+172))
if base.B2i32(uint32(o-e)<uint32(l0))&base.B2i32(h&1==0)!=0{goto e
}
p= *(*int32)(unsafe.Add(a,_consts[105]))
if p!=0{goto f
}
*_i32(a,uint32(c)+4)=l0
*_i32(a,uint32(c))=d
Fn11419(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(b)+172))
i=r
g:if i==0{goto c
}
g=0
d:m.G0=c+32
return g
h:Fn11422(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn11421(m,b,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:k= *_i64(a,uint32(b)+248)
if k==0{goto b
}
l=k-1
*_i64(a,uint32(b)+248)=l
if l!=0{goto b
}
s=Fn11420(m,b,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!= -1{goto b
}
g=0
goto d
f:i=h
goto g
a:return 0
b:f=Fn38022(m,l0)
a=m.M
if f==0{goto h
}
*_i32(a,uint32(c)+24)=4
*_i64(a,uint32(c)+16)=base.I64_extend_i32_u(l0)
u= *_i32(a,uint32(b)+236)
v=Fn13300(m,u,base.I64_extend_i32_u(int32(uint32(f)>>3)),c+16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+8)
j=x+l0
*_i32(a,uint32(b)+140)=j
*_i32(a,uint32(b)+8)=j
g=f
goto d
}
func Fn11637(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var k,l,n,d,e,c,o,f,g,p,q,b,r,h,i,s int32
var t,u,v,w,x,j,y int32
_,_=p,u
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
d=n-16
m.G0=d
e=Fn37997(m,l4)
a=m.M
c=Fn11462(m,(e+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=0
*_i32(a,uint32(c)+4)=22
f=c+20
if e!=0{goto d
}
e:g=0
*_u8(a,uint32(e+f))=uint8(g)
*_i32(a,uint32(c))=g
p=28089396
q= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=l0
*_i32(a,uint32(d)+8)=262
*_i32(a,uint32(d))=c
b=Fn11462(m,(l3+28)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+16)=l3
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
h=b+20
if l3!=0{goto f
}
g:i=0
*_u8(a,uint32(l3+h))=uint8(i)
s= *_i32(a,uint32(l1)+20)
t= *_i32(a,uint32(s)+24)
u=m.T0[t].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,b,d,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=int32(*_u8(a,uint32(b)+4))
if w&64!=0{goto b
}
x= *_i32(a,uint32(b))
j=x-1
*_i32(a,uint32(b))=j
if j!=0{goto b
}
Fn11415(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[106]))=q
m.G0=d+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:base.MemoryCopy(m,f,l4,e)
goto e
f:base.MemoryCopy(m,h,l2,l3)
goto g
}
func Fn11662(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,d,g,e,h,i,f,c,t,b,u,v,j,k,l,n int32
var w,o,p,q,r,x int32
s=l0
d= *(*int32)(unsafe.Add(a,_consts[107]))
g= *_i32(a,uint32(d)+4)
e= *_i32(a,uint32(d))
if 32<=uint32(g-e){goto a
}
h=48
i=g-d
if uint32(i)<=uint32(h){goto b
}
f=i
c:c=Fn11462(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
*_i32(a,uint32(c)+8)=d
*(*int32)(unsafe.Add(a,_consts[107]))=c
*_i32(a,uint32(c)+4)=c+f
*_i32(a,uint32(c))=c+48
b=c+16
e: *_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=2
u=0
*_u16(a,uint32(b)+2)=uint16(u)
*_u16(a,uint32(b))=uint16(s)
if l1!=0{goto f
}
if l2!=0{goto g
}
*_i32(a,uint32(b)+8)=0
x= *(*int32)(unsafe.Add(a,_consts[108]))
*_i32(a,uint32(b)+4)=x
return b
a: *_i32(a,uint32(d))=e+32
b=e
goto e
b:f=h
goto c
d:return 0
f:v=int32(*_u16(a,uint32(l1)))
if v&65534==64{goto h
}
j=4
i:k= *_i32(a,uint32(l1+j))
l= *(*int32)(unsafe.Add(a,_consts[108]))
if uint32(k)<uint32(l){goto j
}
n=l
k: *_i32(a,uint32(b)+4)=n
return b
h:j=20
goto i
j:n=k
goto k
g:w=int32(*_u16(a,uint32(l2)))
if w&65534==64{goto l
}
o=4
m:p= *_i32(a,uint32(l2+o))
q= *(*int32)(unsafe.Add(a,_consts[108]))
if uint32(p)<uint32(q){goto n
}
r=q
o: *_i32(a,uint32(b)+4)=r
return b
l:o=20
goto m
n:r=p
goto o
}
func Fn11955(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,c,i,j,k,l,b,n,o,d,p,q,e,r,s,t int32
var f,g,u,v,w,x,y,z,A int32
_=x
h=m.G0
c=h-384
m.G0=c
base.MemoryFill(m,c+8,int32(0),int32(376))
i=Fn37997(m,l0)
a=m.M
j= *(*int32)(unsafe.Add(a,_consts[109]))
k=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(c)+368)=l2
*_i32(a,uint32(c)+288)=23768808
*_i32(a,uint32(c)+12)=k
b=Fn11599(m,c+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+348)=l1
o= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=o|268435456
if l1==0{goto c
}
d=Fn11413(m,56)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn13253(m,d,0,501,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e= *_i32(a,uint32(b)+216)
if e==0{goto b
}
r=int32(*_u8(a,uint32(b)))
if r!=2{goto b
}
s= *(*int32)(unsafe.Add(a,_consts[19]))
t= *_i32(a,uint32(s+e))
*_i32(a,uint32(t)+12)=d
d:f=23689120
g=28090788
e:Fn11954(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[110]))
w=int32(*_u8(a,uint32(v)+76))
x=Fn11583(m,b,f,b+48,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(g))
*_i32(a,uint32(c))=z
Fn11598(m,b,1,c)
a=m.M
A=m.ExcPending
if A==0{*_i32(a,uint32(b)+280)=28090792
m.G0=c+384
return b
}
a:return 0
c:f=23689056
g=28090784
goto e
b: *_i32(a,uint32(b)+352)=d
goto d
}
func Fn12087(m*base.Module,l0 int32)int32{a:=m.M
var e,h,i,j,k,l,n,f,d,o,p,q,t,b,c,u int32
var v,w,x,y,z,A,B,r,C,s,D,g int32
var E int64
_=y
e=1
h= *_i32(a,uint32(l0)+24)
if h&e==0{goto d
}
i=h& -2
j= *_i32(a,uint32(i))
if j==0{g=e
goto c
}
k=i+8
l=k
n=k+j<<2
e:f=l
f:d= *_i32(a,uint32(f))
o= *_i32(a,uint32(d)+28)
if o&128!=0{goto g
}
p=o&33554431
h:if p==0{goto i
}
t=m.G0
b=t-32
m.G0=b
E= *_i64(a,uint32(d)+24)
*_i64(a,uint32(b)+16)=E
c=Fn11835(m,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(d)+20)
w= *_i32(a,uint32(v)+4)
x= *_i32(a,uint32(d)+8)
y=Fn11837(m,x,b+28,b+24,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b))=w
*_i32(a,uint32(b)+8)=c
A= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+4)=A
Fn13878(m,9203332,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
r= *_i32(a,uint32(c)+4)
if r&64!=0{goto b
}
C= *_i32(a,uint32(c))
s=C-1
*_i32(a,uint32(c))=s
if s!=0{goto b
}
if r&128!=0{goto j
}
Fn11415(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=b+32
g=0
c:return g
d:l=l0+24
n=l0+28
goto e
g:p=0
goto h
i:q=f+4
if uint32(q)<uint32(n){f=q
goto f
}
g=e
goto c
a:return 0
j:Fn38023(m,c)
a=m.M
goto b
}
func Fn12266(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,c,p,f,q,r,b,s,t,g,u,v,w,x,j,y int32
var e,z,d,A,k,B,C,D,h,E,F,i,G,l,H,n int32
var I,J,K int32
var L,N int64
*_i32(a,uint32(l0))=l1
o= *_i32(a,uint32(l1)+8)
c=o+l0
p= *_i32(a,uint32(l1)+4)
f=l0+p
q=int32(*_u8(a,uint32(f)+8))
if q==12{goto e
}
b=f
f:s=int32(*_u8(a,uint32(b)+9))
if s==0{h=b
goto c
}
t=int32(*_u8(a,uint32(b)+8))
if t==10{goto g
}
e=b
h:z= *_i32(a,uint32(c))
L= *_i64(a,uint32(c)+4)
*_i64(a,uint32(e)+4)=L
d= *_i32(a,uint32(e))
*_i32(a,uint32(e))=z
A= *_i32(a,uint32(d))
k=A-1
*_i32(a,uint32(d))=k
if k==0{goto i
}
C= *_i32(a,uint32(d)+4)
if C&-1008!=0{goto a
}
Fn13207(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
a:F= *_i32(a,uint32(l1)+4)
i=l0+F
G=int32(*_u8(a,uint32(i)+9))
if G==0{goto d
}
l= *_i32(a,uint32(i))
H= *_i32(a,uint32(l))
n=H-1
*_i32(a,uint32(l))=n
if n!=0{goto d
}
I= *_i32(a,uint32(i))
Fn13802(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
d:K= *_i32(a,uint32(l0))
return K+28
e:r= *_i32(a,uint32(f))
b=r
goto f
c:N= *_i64(a,uint32(c))
E= *_i32(a,uint32(c)+8)
*_i32(a,uint32(h)+8)=E
*_i64(a,uint32(h))=N
goto a
g:g= *_i32(a,uint32(b))
u= *_i32(a,uint32(g)+24)
if u!=0{goto j
}
j=g+8
y=int32(*_u8(a,uint32(g)+17))
if y==0{h=j
goto c
}
e=j
goto h
j:v= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(v)+4)
Fn12093(m,b,c,2,int32(uint32(w)>>31))
a=m.M
x=m.ExcPending
if x==0{goto a
}
b:return 0
i:Fn13802(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto a
goto a
}
func Fn12344(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,q,i,j,r,s,e,k,b,t,f,l,u,v,w int32
var c,x,y,z,A,d,B,g,C,D,h,n,E,F,G int32
_=z
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
*_i32(a,uint32(l0))=l1
i= *_i32(a,uint32(l1)+8)
j=l0+i
r=int32(*_u8(a,uint32(j)+8))
if r==0{goto e
}
e=j
f:k= *_i32(a,uint32(l1)+4)
b=l0+k
t=int32(*_u8(a,uint32(b)+8))
switch t{case 0:goto g
default:c=b
case 10:goto h
}
b:x= *_i32(a,uint32(l1)+16)
y= *_i32(a,uint32(x<<2)+uint32(_consts[111]))
z=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,c,c,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=c
i:B=int32(*_u8(a,uint32(l1)+27))
if B==0{goto c
}
g= *_i32(a,uint32(d))
C= *_i32(a,uint32(d)+4)
D= *_i32(a,uint32(l1)+12)
h=l0+D
n= *_i32(a,uint32(d)+8)
*_i32(a,uint32(h)+8)=n
*_i32(a,uint32(h)+4)=C
*_i32(a,uint32(h))=g
if n&65280==0{goto c
}
E= *_i32(a,uint32(g))
*_i32(a,uint32(g))=E+1
c:F= *_i32(a,uint32(l0))
G=m.G0
m.G0=G+32
return F+28
d:base.Wasm_trap_unreachable()
for{}
e:Fn12090(m,i,l0)
a=m.M
s=m.ExcPending
if s==0{e=28089048
goto f
}
a:return 0
g:Fn12090(m,k,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+8)=1
c=b
goto b
h:f= *_i32(a,uint32(b))
l=f+8
u= *_i32(a,uint32(f)+24)
if u==0{c=l
goto b
}
Fn12339(m,f,e,l1,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=l
goto i
}
func Fn12808(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,o,c,b,h,i,e,j,p,k,q,r,s,t,l,u int32
var d,v,w,f,x,n,y,z int32
var A int64
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l1)+12)
c=g+o
b= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(l1)+8)
i=h-1
e= *_i32(a,uint32(g)+12)
j= *_i32(a,uint32(e)+20)
if uint32(j)<=uint32(i){goto d
}
k=i
e:q= *_i32(a,uint32(e)+28)
r=int32(*_u8(a,uint32(q+k*20)+11))
if r&2==0{goto a
}
Fn12078(m,e,h)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t=int32(*_u8(a,uint32(b)+9))
if t!=0{goto f
}
g:d=Fn11437(m)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i64(a,uint32(d))=111669149697
A= *_i64(a,uint32(b))
w= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=w
*_i64(a,uint32(d)+8)=A
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
c:z= *_i32(a,uint32(l0))
return z+28
a:f= *_i32(a,uint32(b))
x= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=n
*_i32(a,uint32(c)+4)=x
*_i32(a,uint32(c))=f
if n&65280==0{goto c
}
y= *_i32(a,uint32(f))
*_i32(a,uint32(f))=y+1
goto c
d:p=int32(*_u8(a,uint32(e)+5))
if p&64==0{goto a
}
k=j
goto e
b:return 0
f:l= *_i32(a,uint32(b))
u= *_i32(a,uint32(l))
*_i32(a,uint32(l))=u+1
goto g
}
func Fn12904(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,d,l,n,e,o,p,f,g,q,r,s,t,h,u int32
var v,i,j,w,x,y,z,b int32
_,_=o,u
k= *_i32(a,uint32(l1)+4)
c=l0+k
d=int32(*_u8(a,uint32(c)+8))
if uint32(d)<2{goto b
}
if d==10{goto d
}
e:e=int32(*_u8(a,uint32(l1)+27))
if e!=34{goto f
}
o=27830836
p= *(*int32)(unsafe.Add(a,_consts[112]))
f=p-1
*(*int32)(unsafe.Add(a,_consts[112]))=f
g= *_i32(a,uint32(l1)+36)
if f==0{goto g
}
h:q=int32(*(*uint8)(unsafe.Add(a,_consts[113])))
if q!=1{b=g
goto a
}
r=Fn12112(m,l0,g)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
return r
i:return l1+56
a:return b
b:h=int32(*_u8(a,uint32(l1)+27))
if h==34{goto i
}
if h==18{goto j
}
z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+z)+8)=2
b=l1+28
goto a
d:l= *_i32(a,uint32(c))
n=int32(*_u8(a,uint32(l)+16))
if n==1{goto b
}
goto e
k:t= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+t)+8)=3
return l1+28
f:if e!=18{goto k
}
return l1+56
g: *(*int32)(unsafe.Add(a,_consts[112]))=65536
m.Gophper.Yield(m)
a=m.M
goto h
c:return 0
j:u=27830836
v= *(*int32)(unsafe.Add(a,_consts[112]))
i=v-1
*(*int32)(unsafe.Add(a,_consts[112]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto l
}
m:w=int32(*(*uint8)(unsafe.Add(a,_consts[113])))
if w!=1{b=j
goto a
}
x=Fn12112(m,l0,j)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
return x
l: *(*int32)(unsafe.Add(a,_consts[112]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn13220(m*base.Module,l0 int32){a:=m.M
var s,c,h,e,d,t,i,j,u,v,w,k,l,n,f,x int32
var g,y,z,b,o,A,p,q,B,r,C,D,E int32
s= *_i32(a,uint32(l0)+52)
c=s
h=0
a:e= *_i32(a,uint32(c)+28)
d= *_i32(a,uint32(c)+12)
t= *_i32(a,uint32(d)+44)
i=e+t+3
j= *_i32(a,uint32(c)+24)
u= *_i32(a,uint32(c)+16)
v=int32(*_u8(a,uint32(d)))
if v!=1{goto b
}
n=i
c:f=n<<4
x= *(*int32)(unsafe.Add(a,_consts[114]))
g= *(*int32)(unsafe.Add(a,_consts[115]))
if uint32(x-g)<uint32(f){goto d
}
*(*int32)(unsafe.Add(a,_consts[115]))=g+f
b=g
o=j& -262145
e: *_i32(a,uint32(b)+28)=e
*_i32(a,uint32(b)+24)=o
*_i32(a,uint32(b)+16)=u
*_i32(a,uint32(b)+12)=d
A= *_i32(a,uint32(c)+28)
p=A<<4
if p!=0{goto f
}
g: *_i32(a,uint32(b)+32)=h
B= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+44)=B
r= *_i32(a,uint32(c)+32)
if r!=0{c=r
h=b
goto a
}
C= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(C)+4)=b
D= *_i32(a,uint32(l0)+52)
Fn11415(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto h
}
*_i32(a,uint32(l0)+52)=0
return
b:w= *_i32(a,uint32(d)+60)
k= *_i32(a,uint32(d)+20)
if uint32(k)<uint32(e){goto i
}
l=e
j:n=w+i-l
goto c
i:l=k
goto j
d:y=Fn12045(m,f)
a=m.M
z=m.ExcPending
if z==0{b=y
o=j|262144
goto e
}
h:return
f:q=48
base.MemoryCopy(m,b+q,c+q,p)
goto g
}
func Fn13277(m*base.Module,l0 int32){a:=m.M
var G,H,I,s,t,u,b,d,v,w,J,e,f,x,K,L int32
var N,O,P,y,z,A,c,g,B,C,Q,h,i,D,R,S int32
var T,j,U,k,l,V,E,n,W,X,o,Y,p,q,Z,F int32
var r,aa int32
G=m.G0
H=m.G4
if G-H<65536{goto e
}
I=m.G0
m.G0=I-32
s= *(*int32)(unsafe.Add(a,_consts[116]))
t=s+l0*12
u= *_i32(a,uint32(t)+8)
if l0!=u{goto f
}
g: *_i32(a,uint32(t)+8)=l0
aa=m.G0
m.G0=aa+32
return
e:base.Wasm_trap_unreachable()
for{}
f:b=u
h:d=b*12
v=s+d
w= *_i32(a,uint32(v)+8)
*_i32(a,uint32(v)+8)=b
J= *(*int32)(unsafe.Add(a,_consts[116]))
e=J+d
f= *_i32(a,uint32(e))
if 4294967293<uint32(f-1){goto a
}
x=int32(*_u8(a,uint32(f)+10))
if x==255{goto a
}
K=x-1
*_u8(a,uint32(f)+10)=uint8(K)
a: *_i32(a,uint32(e))=0
L= *_i32(a,uint32(e)+8)
if b!=L{goto i
}
j:X= *(*int32)(unsafe.Add(a,_consts[117]))
if X-1==b{goto k
}
l:if w!=l0{b=w
goto h
}
goto g
i:N=m.G0
O=m.G4
if N-O<65536{goto m
}
P=m.G0
m.G0=P-32
y= *(*int32)(unsafe.Add(a,_consts[116]))
z=y+b*12
A= *_i32(a,uint32(z)+8)
if b!=A{goto n
}
o: *_i32(a,uint32(z)+8)=b
W=m.G0
m.G0=W+32
goto j
m:base.Wasm_trap_unreachable()
for{}
n:c=A
p:g=c*12
B=y+g
C= *_i32(a,uint32(B)+8)
*_i32(a,uint32(B)+8)=c
Q= *(*int32)(unsafe.Add(a,_consts[116]))
h=Q+g
i= *_i32(a,uint32(h))
if 4294967293<uint32(i-1){goto b
}
D=int32(*_u8(a,uint32(i)+10))
if D==255{goto b
}
R=D-1
*_u8(a,uint32(i)+10)=uint8(R)
b: *_i32(a,uint32(h))=0
S= *_i32(a,uint32(h)+8)
if c!=S{goto q
}
r:T= *(*int32)(unsafe.Add(a,_consts[117]))
if T-1==c{goto s
}
t:if C!=b{c=C
goto p
}
goto o
q:Fn13277(m,c)
a=m.M
goto r
s:j=0
if c==j{n=j
goto c
}
U= *(*int32)(unsafe.Add(a,_consts[116]))
k=c
l=U+g-12
u:V= *_i32(a,uint32(l))
if V!=0{goto v
}
E=k-1
if E!=0{k=E
l=l-12
goto u
}
n=j
c: *(*int32)(unsafe.Add(a,_consts[117]))=n
goto t
v:n=k
goto c
k:o=0
if b==o{r=o
goto d
}
Y= *(*int32)(unsafe.Add(a,_consts[116]))
p=b
q=Y+d-12
w:Z= *_i32(a,uint32(q))
if Z!=0{goto x
}
F=p-1
if F!=0{p=F
q=q-12
goto w
}
r=o
d: *(*int32)(unsafe.Add(a,_consts[117]))=r
goto l
x:r=p
goto d
}
func Fn13505(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,k,e,l,n,N,O,aN,aO,aP,P,aQ,Q,R,S int32
var T,o,U,aR,V,f,aS,p,q,r,W,X,aT,aU,aV,Y int32
var aW,s,Z,aa,ab,ac,aX,t,ad,aY,aZ,u,g,v,w,ae int32
var af,a0,a1,a2,ag,a3,ah,ai,aj,ak,x,al,a4,am,h,a5 int32
var y,z,A,an,ao,a6,a7,a8,ap,a9,B,aq,ar,as,at,ba int32
var C,au,bb,av,bc,bd,D,i,E,F,aw,ax,be,bf,bg,ay int32
var bh,az,aA,aB,aC,G,aD,bi,aE,j,bj,H,I,J,aF,aG int32
var bk,bl,bm,aH,bn,K,aI,aJ,aK,aL,bo,L,aM,bp,c int32
d=m.G0
b=d+ -64
m.G0=b
if l0==0{goto o
}
aZ=int32(*_u8(a,uint32(l0)+8))
if aZ!=9{goto p
}
av= *_i32(a,uint32(l0))
bc= *_i32(a,uint32(av)+16)
if bc==l2{goto q
}
D=0
if l1==D{c=D
goto a
}
i=d+ -4
E= *(*int32)(unsafe.Add(a,_consts[89]))
if E==0{goto r
}
F= *_i32(a,uint32(E)+12)
aw=int32(*_u8(a,uint32(F)))
if aw!=1{goto s
}
aC=F
t:G= *_i32(a,uint32(aC)+12)
if i!=0{goto u
}
v:if G==0{goto w
}
bi= *_i32(a,uint32(G)+4)
j=bi+20
b:bj= *_i32(a,uint32(b)+60)
H=0
I= *(*int32)(unsafe.Add(a,_consts[89]))
if I==H{L=H
goto f
}
J= *_i32(a,uint32(I)+12)
aF=int32(*_u8(a,uint32(J)))
if aF==1{aL=J
goto g
}
aG= *_i32(a,uint32(I))
bk=int32(*_u8(a,uint32(aG)+24))
if bk&252==204{goto x
}
K=J
aI=aF
y:switch aI-1{case 0:aL=K
goto g
case 1:goto z
default:L=H
}
f:aM=L
A: *_i32(a,uint32(b)+28)=l1
*_i32(a,uint32(b)+24)=aM
*_i32(a,uint32(b)+20)=bj
*_i32(a,uint32(b)+16)=j
Fn13878(m,8987082,d+-48)
a=m.M
bp=m.ExcPending
if bp!=0{goto e
}
c=D
a:m.G0=b- -64
return c
o:k=0
if l1==k{c=k
goto a
}
e=d+ -4
l= *(*int32)(unsafe.Add(a,_consts[89]))
if l==0{goto B
}
n= *_i32(a,uint32(l)+12)
N=int32(*_u8(a,uint32(n)))
if N!=1{goto C
}
T=n
D:o= *_i32(a,uint32(T)+12)
if e!=0{goto E
}
F:if o==0{goto G
}
aR= *_i32(a,uint32(o)+4)
f=aR+20
c:aS= *_i32(a,uint32(b)+60)
p=0
q= *(*int32)(unsafe.Add(a,_consts[89]))
if q==p{t=p
goto h
}
r= *_i32(a,uint32(q)+12)
W=int32(*_u8(a,uint32(r)))
if W==1{ac=r
goto i
}
X= *_i32(a,uint32(q))
aT=int32(*_u8(a,uint32(X)+24))
if aT&252==204{goto H
}
s=r
Z=W
I:switch Z-1{case 0:ac=s
goto i
case 1:goto J
default:t=p
}
h:ad=t
K: *_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=ad
*_i32(a,uint32(b)+4)=aS
*_i32(a,uint32(b))=f
Fn13878(m,9068165,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto e
}
c=k
goto a
j:V=9844351
*_i32(a,uint32(e))=V
f=V
goto c
B:if e!=0{goto j
}
f=9844351
goto c
L:if e!=0{goto j
}
f=9844351
goto c
C:O= *_i32(a,uint32(l))
aN=int32(*_u8(a,uint32(O)+24))
if aN&252==204{goto M
}
Q=n
R=N
N:S=1
if uint32(S)<uint32((R-S)&255){goto L
}
T=Q
goto D
M:aO= *(*int32)(unsafe.Add(a,_consts[118]))
aP= *_i32(a,uint32(O)+16)
P= *_i32(a,uint32(aO+aP<<2))
aQ=int32(*_u8(a,uint32(P)))
Q=P
R=aQ
goto N
E:if o!=0{goto O
}
U=9844351
P: *_i32(a,uint32(e))=U
goto F
O:U=9362338
goto P
G:f=9844351
goto c
i:aX= *_i32(a,uint32(ac)+8)
t=aX+20
goto h
J:aa= *_i32(a,uint32(s)+8)
if aa!=0{goto Q
}
ab=8749315
R:ad=ab
goto K
H:aU= *(*int32)(unsafe.Add(a,_consts[118]))
aV= *_i32(a,uint32(X)+16)
Y= *_i32(a,uint32(aU+aV<<2))
aW=int32(*_u8(a,uint32(Y)))
s=Y
Z=aW
goto I
Q:ab=aa+20
goto R
e:return 0
p:u=0
if l1==u{c=u
goto a
}
g=d+ -4
v= *(*int32)(unsafe.Add(a,_consts[89]))
if v==0{goto S
}
w= *_i32(a,uint32(v)+12)
ae=int32(*_u8(a,uint32(w)))
if ae!=1{goto T
}
ak=w
U:x= *_i32(a,uint32(ak)+12)
if g!=0{goto V
}
W:if x==0{goto X
}
a4= *_i32(a,uint32(x)+4)
h=a4+20
d:a5= *_i32(a,uint32(b)+60)
y=0
z= *(*int32)(unsafe.Add(a,_consts[89]))
if z==y{C=y
goto k
}
A= *_i32(a,uint32(z)+12)
an=int32(*_u8(a,uint32(A)))
if an==1{at=A
goto l
}
ao= *_i32(a,uint32(z))
a6=int32(*_u8(a,uint32(ao)+24))
if a6&252==204{goto Y
}
B=A
aq=an
Z:switch aq-1{case 0:at=B
goto l
case 1:goto aa
default:C=y
}
k:au=C
ab: *_i32(a,uint32(b)+44)=l1
*_i32(a,uint32(b)+40)=au
*_i32(a,uint32(b)+36)=a5
*_i32(a,uint32(b)+32)=h
Fn13878(m,8987027,d+-32)
a=m.M
bb=m.ExcPending
if bb!=0{goto e
}
c=u
goto a
m:am=9844351
*_i32(a,uint32(g))=am
h=am
goto d
S:if g!=0{goto m
}
h=9844351
goto d
ac:if g!=0{goto m
}
h=9844351
goto d
T:af= *_i32(a,uint32(v))
a0=int32(*_u8(a,uint32(af)+24))
if a0&252==204{goto ad
}
ah=w
ai=ae
ae:aj=1
if uint32(aj)<uint32((ai-aj)&255){goto ac
}
ak=ah
goto U
ad:a1= *(*int32)(unsafe.Add(a,_consts[118]))
a2= *_i32(a,uint32(af)+16)
ag= *_i32(a,uint32(a1+a2<<2))
a3=int32(*_u8(a,uint32(ag)))
ah=ag
ai=a3
goto ae
V:if x!=0{goto af
}
al=9844351
ag: *_i32(a,uint32(g))=al
goto W
af:al=9362338
goto ag
X:h=9844351
goto d
l:ba= *_i32(a,uint32(at)+8)
C=ba+20
goto k
aa:ar= *_i32(a,uint32(B)+8)
if ar!=0{goto ah
}
as=8749315
ai:au=as
goto ab
Y:a7= *(*int32)(unsafe.Add(a,_consts[118]))
a8= *_i32(a,uint32(ao)+16)
ap= *_i32(a,uint32(a7+a8<<2))
a9=int32(*_u8(a,uint32(ap)))
B=ap
aq=a9
goto Z
ah:as=ar+20
goto ai
q:bd= *_i32(a,uint32(av)+20)
c=bd
goto a
n:aE=9844351
*_i32(a,uint32(i))=aE
j=aE
goto b
r:if i!=0{goto n
}
j=9844351
goto b
aj:if i!=0{goto n
}
j=9844351
goto b
s:ax= *_i32(a,uint32(E))
be=int32(*_u8(a,uint32(ax)+24))
if be&252==204{goto ak
}
az=F
aA=aw
al:aB=1
if uint32(aB)<uint32((aA-aB)&255){goto aj
}
aC=az
goto t
ak:bf= *(*int32)(unsafe.Add(a,_consts[118]))
bg= *_i32(a,uint32(ax)+16)
ay= *_i32(a,uint32(bf+bg<<2))
bh=int32(*_u8(a,uint32(ay)))
az=ay
aA=bh
goto al
u:if G!=0{goto am
}
aD=9844351
an: *_i32(a,uint32(i))=aD
goto v
am:aD=9362338
goto an
w:j=9844351
goto b
g:bo= *_i32(a,uint32(aL)+8)
L=bo+20
goto f
z:aJ= *_i32(a,uint32(K)+8)
if aJ!=0{goto ao
}
aK=8749315
ap:aM=aK
goto A
x:bl= *(*int32)(unsafe.Add(a,_consts[118]))
bm= *_i32(a,uint32(aG)+16)
aH= *_i32(a,uint32(bl+bm<<2))
bn=int32(*_u8(a,uint32(aH)))
K=aH
aI=bn
goto y
ao:aK=aJ+20
goto ap
}
func Fn13507(m*base.Module,l0 int32){a:=m.M
var t,u,v,d,j,b,w,x,k,y,z,l,A,n,B,o int32
var p,f,C,q,h,i,D,r,E,c,F,G,H,I,J,e int32
var K,s,L,N int32
var O,P,Q,g,R,S int64
_=x
t=m.G0
u=m.G4
if t-u<65536{goto g
}
v=m.G0
d=v-32
m.G0=d
j=0
*_i32(a,uint32(l0)+8)=j
b= *_i32(a,uint32(l0))
w= *_i32(a,uint32(b)+16)
if w<j{goto c
}
O= *_i64(a,uint32(b)+16)
*_i64(a,uint32(d)+24)=O
*_i64(a,uint32(b)+16)=4294967295
P= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d)+16)=P
Q= *_i64(a,uint32(b))
*_i64(a,uint32(d)+8)=Q
x=28094152
g=int64(*_i32(a,uint32(d)+24))
k=0
y=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if y&4!=0{goto h
}
n= *(*int32)(unsafe.Add(a,_consts[120]))
B= *(*int32)(unsafe.Add(a,_consts[121]))
o= *_i32(a,uint32(n+(B|base.I32_wrap_i64(g))<<2))
if o== -1{h=k
goto b
}
p=o
i:f=p+n
S= *_i64(a,uint32(f)+16)
if S!=g{goto d
}
C= *_i32(a,uint32(f)+24)
if C!=0{goto d
}
i=f
e:D= *_i32(a,uint32(i))
r= *_i32(a,uint32(D))
if r==0{goto c
}
m.T0[r].(func(*base.Module,int32))(m,d+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c:c= *(*int32)(unsafe.Add(a,_consts[104]))
F= *_i32(a,uint32(c))
if F!=0{goto j
}
I= *_i32(a,uint32(b&-2097152))
if c==I{goto k
}
Fn11412(m,9034478)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
b:i=h
goto e
h:R=int64(*(*uint32)(unsafe.Add(a,_consts[122])))
if uint64(g)<uint64(R){goto l
}
m:i=0
goto e
l:z= *(*int32)(unsafe.Add(a,_consts[120]))
l=z+base.I32_wrap_i64(g)<<4
A=int32(*_u8(a,uint32(l)+8))
if A!=0{h=l
goto b
}
goto m
n:h=k
goto b
d:q= *_i32(a,uint32(f)+12)
if q!= -1{p=q
goto i
}
goto n
a:return
f:m.G0=d+32
return
j:G= *_i32(a,uint32(c)+220)
m.T0[G].(func(*base.Module,int32))(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto f
o:Fn11412(m,9530259)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
k:J= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=J-24
e= *_i32(a,uint32(c)+28)
if b==e{goto o
}
*_i32(a,uint32(b))=e
K= *_i32(a,uint32(c)+16)
s=8
*_i32(a,uint32(b)+20)=K^(b+20^(int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(s)%32))^base.I32_rotr(e,s)))
*_i32(a,uint32(c)+28)=b
goto f
}
func Fn13575(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,q,f,r,c,s,g,t,u,v,w,d,x,e int32
var y,h,z,A,b,i,B,j,C,k,l,D,E int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
q= *_i32(a,uint32(l0)+28)
if q!=1{goto e
}
g= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(t)+68)
v= *_i32(a,uint32(g)+20)
w= *_i32(a,uint32(v)+24)
d=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,u,l0+48,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e= *_i32(a,uint32(d))
y= *_i32(a,uint32(d)+4)
h= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1)+8)=h
*_i32(a,uint32(l1)+4)=y
*_i32(a,uint32(l1))=e
if h&65280==0{goto c
}
z= *_i32(a,uint32(e))
*_i32(a,uint32(e))=z+1
c:A= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(A)+8)
i= *_i32(a,uint32(b)+4)
if i&64!=0{goto b
}
B= *_i32(a,uint32(b))
j=B-1
*_i32(a,uint32(b))=j
if j!=0{goto b
}
if i&128!=0{goto f
}
Fn11415(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:k= *_i32(a,uint32(l0)+12)
if k==28090144{goto g
}
Fn11415(m,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h: *_i32(a,uint32(l0)+12)=0
E=m.G0
m.G0=E+32
return
d:base.Wasm_trap_unreachable()
for{}
e:f=1
Fn11502(m,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
s=m.ExcPending
if s==0{goto c
}
a:return
f:Fn38023(m,b)
a=m.M
goto b
g:l=0
*(*int32)(unsafe.Add(a,_consts[123]))=l
*(*int32)(unsafe.Add(a,_consts[124]))=l
goto h
}
func Fn13578(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=e
Fn13876(m,0,9557364,b)
a=m.M
g=m.ExcPending
if g!=0{return
}
m.G0=b+16
return
}
func Fn13725(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var G,g,c,H,h,ag,i,j,k,I,J,K,l,L,n,N int32
var d,O,o,ah,P,p,q,r,Q,R,S,s,T,t,e,U int32
var u,ai,V,v,w,x,W,X,Y,y,Z,z,f,aa,A,aj int32
var ab,B,C,D,ac,ad,ae,E,af,F,b int32
if l1!=0{goto j
}
k:d= *_i32(a,uint32(l0))
if d==0{goto b
}
O=1
if l2==d{b=O
goto a
}
o= *_i32(a,uint32(d)+16)
ah= *_i32(a,uint32(l2)+16)
if o!=ah{goto b
}
P=20
p=0
if o==p{t=p
goto c
}
q=d+P
r=l2+P
Q=o
l:R=int32(*_u8(a,uint32(q)))
S=int32(*_u8(a,uint32(r)))
if R==S{goto m
}
t=R-S
c:if t==0{b=O
goto a
}
b:e= *_i32(a,uint32(l0)+4)
if e==0{goto d
}
U=1
if l2==e{b=U
goto a
}
u= *_i32(a,uint32(e)+16)
ai= *_i32(a,uint32(l2)+16)
if u!=ai{goto d
}
V=20
v=0
if u==v{z=v
goto e
}
w=e+V
x=l2+V
W=u
n:X=int32(*_u8(a,uint32(w)))
Y=int32(*_u8(a,uint32(x)))
if X==Y{goto o
}
z=X-Y
e:if z==0{b=U
goto a
}
d:f= *_i32(a,uint32(l0)+8)
if f==0{goto f
}
aa=1
if l2==f{b=aa
goto a
}
A= *_i32(a,uint32(f)+16)
aj= *_i32(a,uint32(l2)+16)
if A!=aj{goto f
}
ab=20
B=0
if A==B{F=B
goto g
}
C=f+ab
D=l2+ab
ac=A
p:ad=int32(*_u8(a,uint32(C)))
ae=int32(*_u8(a,uint32(D)))
if ad==ae{goto q
}
F=ad-ae
g:if F==0{b=aa
goto a
}
f:b=0
a:return b
j:G=l1
g=l0+12
r:c= *_i32(a,uint32(g))
if c==0{goto h
}
H=1
if l2==c{b=H
goto a
}
h= *_i32(a,uint32(c)+16)
ag= *_i32(a,uint32(l2)+16)
if h!=ag{goto h
}
i=0
if h==i{n=i
goto i
}
j=c+20
k=l2+20
I=h
s:J=int32(*_u8(a,uint32(j)))
K=int32(*_u8(a,uint32(k)))
if J==K{goto t
}
n=J-K
i:if n==0{b=H
goto a
}
h:N=G-1
if N!=0{G=N
g=g+4
goto r
}
goto k
t:l=1
L=I-l
if L!=0{j=j+l
k=k+l
I=L
goto s
}
n=i
goto i
m:s=1
T=Q-s
if T!=0{q=q+s
r=r+s
Q=T
goto l
}
t=p
goto c
o:y=1
Z=W-y
if Z!=0{w=w+y
x=x+y
W=Z
goto n
}
z=v
goto e
q:E=1
af=ac-E
if af!=0{C=C+E
D=D+E
ac=af
goto p
}
F=B
goto g
}
func Fn14339(m*base.Module){a:=m.M
var e,z,b,n,o,p,q,r,f,s,g,h,c,d,i,t int32
var A,B,j,u,C,D,E,F,v,w,k,x,y,G,l,H int32
var I int64
_=A
e=0
z=m.G0
b=z-192
m.G0=b
n= -1
o=e
p=e
q=e
c:if n!=1{goto d
}
r=1
e:f=r
s=o
g=p
h=q
a:if f==0{goto f
}
if s!=0{goto g
}
C= *_i32(a,uint32(g)+16)
D= *_i32(a,uint32(C)+104)
Fn13501(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto h
}
g: *(*int32)(unsafe.Add(a,_consts[125]))=h
f=0
goto a
d:r=0
goto e
i:m.G0=b+192
return
f:c= *(*int32)(unsafe.Add(a,_consts[126]))
if c==0{goto i
}
d= *_i32(a,uint32(c)+24)
i= *_i32(a,uint32(c)+20)
if i!=0{goto j
}
*(*int32)(unsafe.Add(a,_consts[126]))=d
k:if d!=0{goto l
}
m: *_i64(a,uint32(c)+20)=0
t=0
*_u8(a,uint32(c)+12)=uint8(t)
A=28089328
B= *(*int32)(unsafe.Add(a,_consts[125]))
j=b+16
*(*int32)(unsafe.Add(a,_consts[125]))=j
u=b+12
if u==0{goto n
}
*_i32(a,uint32(j)+4)=1
*_i32(a,uint32(j))=u
f=1
s=t
g=c
h=B
goto a
j: *_i32(a,uint32(i)+24)=d
goto k
l: *_i32(a,uint32(d)+20)=i
goto m
n:base.Wasm_trap_unreachable()
for{}
h:F=int32(m.ExcTag)
I=int64(m.ExcVals[0])
m.ExcPending=0
if F==0{goto o
}
m.ExcPending=1
p:return
o:v=int32(I)
m.G0=b
w= *_i32(a,uint32(v+4))
k= *_i32(a,uint32(v))
x=b+12
y= *_i32(a,uint32(k)+4)
if y==0{goto b
}
if x==0{goto b
}
G= *_i32(a,uint32(k))
if G==x{goto q
}
l=0
r:if l==0{goto s
}
n=l
o=w
p=g
q=h
goto c
b:base.Wasm_trap_unreachable()
for{}
q:l=y
goto r
s:Fn14365(m,k,w)
a=m.M
H=m.ExcPending
if H!=0{goto p
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14356(m*base.Module,l0 int32)int32{a:=m.M
var w,b,h,i,x,o,j,y,p,e,c,f,d,z,k,l int32
var g,A,q,B,C,D,r,s,E,F,t,u,n int32
var v int64
w=m.G0
b=w-32
m.G0=b
h=Fn37846(m,9304314)
a=m.M
if h== -1{goto d
}
i=Fn37846(m,l0)
a=m.M
if i== -1{goto d
}
x=int32(*_u8(a,uint32(h)+uint32(_consts[127])))
if uint32(x)<216{goto f
}
d: *(*int32)(unsafe.Add(a,_consts[51]))=28
c= -1
a:if c== -1{goto g
}
v=base.I64_extend_i32_u(int32(65536))*base.I64_extend_i32_u(int32(2))
if base.I32_wrap_i64(int64(uint64(v)>>32))!=0{goto h
}
f=base.I32_wrap_i64(v)
i:d=Fn38022(m,f)
a=m.M
if d==0{goto c
}
z=int32(*_u8(a,uint32(d-4)))
if z&3==0{goto c
}
if f==0{goto c
}
base.MemoryFill(m,d,int32(0),f)
c:if d!=0{goto j
}
if c&1==0{goto k
}
l: *(*int32)(unsafe.Add(a,_consts[51]))=48
n=0
e:m.G0=b+32
return n
f:o=1
j=h<<(uint(o)%32)|i<<16|o
y=int32(*_u8(a,uint32(i)+uint32(_consts[127])))
p=y-202
if 8<uint32(p){goto m
}
if int32(1)<<(uint(p)%32)&263==0{goto n
}
e=Fn38022(m,8)
a=m.M
if e==0{goto o
}
*_i32(a,uint32(e)+4)=0
*_i32(a,uint32(e))=j
c=e
goto a
m:c=j
goto a
n:c=j
goto a
o:c= -1
goto a
g:n=0
goto e
h:f= -1
goto i
j:k=129
l=33088
p:g=0
q: *_u8(a,uint32(b)+30)=uint8(k)
A=g- -64
*_u8(a,uint32(b)+31)=uint8(A)
*_i32(a,uint32(b)+24)=b+30
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=2
q=8
*_i32(a,uint32(b)+4)=q
B=Fn37847(m,c,b+24,b+q,b+12,b+4)
a=m.M
C=m.ExcPending
if C!=0{goto r
}
if B!=0{goto b
}
D= *_i32(a,uint32(b)+4)
if D!=4{goto b
}
r= *_i32(a,uint32(b)+16)
if 65535<uint32(r){goto b
}
s=d+r<<1
E=int32(*_u16(a,uint32(s)))
if E!=0{goto b
}
F=g+l
*_u16(a,uint32(s))=uint16(F)
b:t=g+1
if t!=191{g=t
goto q
}
u=k+1
if u!=255{k=u
l=l+256
goto p
}
if c&1==0{goto s
}
t:n=d
goto e
r:return 0
s:Fn38023(m,c)
a=m.M
goto t
k:Fn38023(m,c)
a=m.M
goto l
}
func Fn14473(m*base.Module,l0 int32)int32{a:=m.M
var F,G,cl,cm,cn,H,I,J,K,c,L,co,d,cp,cq,N int32
var O,cr,cs,P,Q,R,S,ct,cu,cv,T,U,V,W,e,X int32
var cw,f,cx,cy,Y,Z,cz,cA,aa,ab,ac,ad,cB,cC,cD,ae int32
var af,ag,ah,g,ai,cE,h,cF,cG,aj,ak,cH,cI,al,am,an int32
var ao,cJ,cK,cL,ap,aq,ar,as,i,at,cM,j,cN,cO,au,av int32
var cP,cQ,aw,ax,ay,az,cR,cS,cT,aA,aB,aC,aD,k,aE,cU int32
var l,cV,cW,aF,aG,cX,cY,aH,aI,aJ,aK,cZ,c0,c1,aL,aM int32
var aN,aO,n,aP,c2,o,c3,c4,aQ,aR,c5,c6,aS,aT,aU,aV int32
var c7,c8,c9,aW,aX,aY,aZ,p,a0,da,q,db,dc,a1,a2,dd int32
var de,a3,a4,a5,a6,df,dg,dh,a7,a8,a9,ba,r,bb,di,s int32
var dj,dk,bc,bd,dl,dm,be,bf,bg,bh,dn,do,dp,bi,bj,bk int32
var bl,t,bm,dq,u,dr,ds,bn,bo,dt,du,bp,bq,br,bs,dv int32
var dw,dx,bt,bu,bv,bw,v,bx,dy,w,dz,dA,by,bz,dB,dC int32
var bA,bB,bC,bD,dD,dE,dF,bE,bF,bG,bH,x,bI,dG,y,dH int32
var dI,bJ,bK,dJ,dK,bL,bM,bN,bO,dL,dM,dN,bP,bQ,bR,bS int32
var z,bT,dO,A,dP,dQ,bU,bV,dR,dS,bW,bX,bY,bZ,dT,dU int32
var dV,b0,b1,b2,b3,B,b4,dW,C,dX,dY,b5,b6,dZ,d0,b7 int32
var b8,b9,ca,d1,d2,d3,cb,cc,cd,ce,D,cf,d4,E,d5,d6 int32
var cg,ch,d7,d8,ci,cj,b,d9,ck int32
F=8817607
G=int32(*_i8(a,uint32(l0)))
cl=Fn14713(m,G)
a=m.M
cm=int32(*(*int8)(unsafe.Add(a,_consts[128])))
cn=Fn14713(m,cm)
a=m.M
if cl==cn{goto b
}
N=l0
O=F
c:cr=int32(*_i8(a,uint32(N)))
cs=int32(*_i8(a,uint32(O)))
if cs<cr{goto d
}
P= -1
e:Q=P
f:if Q==0{b=23817200
goto a
}
R=9426785
S=int32(*_i8(a,uint32(l0)))
ct=Fn14713(m,S)
a=m.M
cu=int32(*(*int8)(unsafe.Add(a,_consts[129])))
cv=Fn14713(m,cu)
a=m.M
if ct==cv{goto g
}
Y=l0
Z=R
h:cz=int32(*_i8(a,uint32(Y)))
cA=int32(*_i8(a,uint32(Z)))
if cA<cz{goto i
}
aa= -1
j:ab=aa
k:if ab==0{b=23817212
goto a
}
ac=9417986
ad=int32(*_i8(a,uint32(l0)))
cB=Fn14713(m,ad)
a=m.M
cC=int32(*(*int8)(unsafe.Add(a,_consts[130])))
cD=Fn14713(m,cC)
a=m.M
if cB==cD{goto l
}
aj=l0
ak=ac
m:cH=int32(*_i8(a,uint32(aj)))
cI=int32(*_i8(a,uint32(ak)))
if cI<cH{goto n
}
al= -1
o:am=al
p:if am==0{b=23817224
goto a
}
an=9366198
ao=int32(*_i8(a,uint32(l0)))
cJ=Fn14713(m,ao)
a=m.M
cK=int32(*(*int8)(unsafe.Add(a,_consts[131])))
cL=Fn14713(m,cK)
a=m.M
if cJ==cL{goto q
}
au=l0
av=an
r:cP=int32(*_i8(a,uint32(au)))
cQ=int32(*_i8(a,uint32(av)))
if cQ<cP{goto s
}
aw= -1
t:ax=aw
u:if ax==0{b=23817236
goto a
}
ay=9118166
az=int32(*_i8(a,uint32(l0)))
cR=Fn14713(m,az)
a=m.M
cS=int32(*(*int8)(unsafe.Add(a,_consts[132])))
cT=Fn14713(m,cS)
a=m.M
if cR==cT{goto v
}
aF=l0
aG=ay
w:cX=int32(*_i8(a,uint32(aF)))
cY=int32(*_i8(a,uint32(aG)))
if cY<cX{goto x
}
aH= -1
y:aI=aH
z:if aI==0{b=23817248
goto a
}
aJ=9406865
aK=int32(*_i8(a,uint32(l0)))
cZ=Fn14713(m,aK)
a=m.M
c0=int32(*(*int8)(unsafe.Add(a,_consts[133])))
c1=Fn14713(m,c0)
a=m.M
if cZ==c1{goto A
}
aQ=l0
aR=aJ
B:c5=int32(*_i8(a,uint32(aQ)))
c6=int32(*_i8(a,uint32(aR)))
if c6<c5{goto C
}
aS= -1
D:aT=aS
E:if aT==0{b=23817260
goto a
}
aU=9368257
aV=int32(*_i8(a,uint32(l0)))
c7=Fn14713(m,aV)
a=m.M
c8=int32(*(*int8)(unsafe.Add(a,_consts[134])))
c9=Fn14713(m,c8)
a=m.M
if c7==c9{goto F
}
a1=l0
a2=aU
G:dd=int32(*_i8(a,uint32(a1)))
de=int32(*_i8(a,uint32(a2)))
if de<dd{goto H
}
a3= -1
I:a4=a3
J:if a4==0{b=23817272
goto a
}
a5=8956711
a6=int32(*_i8(a,uint32(l0)))
df=Fn14713(m,a6)
a=m.M
dg=int32(*(*int8)(unsafe.Add(a,_consts[135])))
dh=Fn14713(m,dg)
a=m.M
if df==dh{goto K
}
bc=l0
bd=a5
L:dl=int32(*_i8(a,uint32(bc)))
dm=int32(*_i8(a,uint32(bd)))
if dm<dl{goto M
}
be= -1
N:bf=be
O:if bf==0{b=23817284
goto a
}
bg=8996192
bh=int32(*_i8(a,uint32(l0)))
dn=Fn14713(m,bh)
a=m.M
do=int32(*(*int8)(unsafe.Add(a,_consts[136])))
dp=Fn14713(m,do)
a=m.M
if dn==dp{goto P
}
bn=l0
bo=bg
Q:dt=int32(*_i8(a,uint32(bn)))
du=int32(*_i8(a,uint32(bo)))
if du<dt{goto R
}
bp= -1
S:bq=bp
T:if bq==0{b=23817296
goto a
}
br=9382076
bs=int32(*_i8(a,uint32(l0)))
dv=Fn14713(m,bs)
a=m.M
dw=int32(*(*int8)(unsafe.Add(a,_consts[137])))
dx=Fn14713(m,dw)
a=m.M
if dv==dx{goto U
}
by=l0
bz=br
V:dB=int32(*_i8(a,uint32(by)))
dC=int32(*_i8(a,uint32(bz)))
if dC<dB{goto W
}
bA= -1
X:bB=bA
Y:if bB==0{b=23817308
goto a
}
bC=9384744
bD=int32(*_i8(a,uint32(l0)))
dD=Fn14713(m,bD)
a=m.M
dE=int32(*(*int8)(unsafe.Add(a,_consts[138])))
dF=Fn14713(m,dE)
a=m.M
if dD==dF{goto Z
}
bJ=l0
bK=bC
aa:dJ=int32(*_i8(a,uint32(bJ)))
dK=int32(*_i8(a,uint32(bK)))
if dK<dJ{goto ab
}
bL= -1
ac:bM=bL
ad:if bM==0{b=23817320
goto a
}
bN=8573942
bO=int32(*_i8(a,uint32(l0)))
dL=Fn14713(m,bO)
a=m.M
dM=int32(*(*int8)(unsafe.Add(a,_consts[139])))
dN=Fn14713(m,dM)
a=m.M
if dL==dN{goto ae
}
bU=l0
bV=bN
af:dR=int32(*_i8(a,uint32(bU)))
dS=int32(*_i8(a,uint32(bV)))
if dS<dR{goto ag
}
bW= -1
ah:bX=bW
ai:if bX==0{b=23817332
goto a
}
bY=9408296
bZ=int32(*_i8(a,uint32(l0)))
dT=Fn14713(m,bZ)
a=m.M
dU=int32(*(*int8)(unsafe.Add(a,_consts[140])))
dV=Fn14713(m,dU)
a=m.M
if dT==dV{goto aj
}
b5=l0
b6=bY
ak:dZ=int32(*_i8(a,uint32(b5)))
d0=int32(*_i8(a,uint32(b6)))
if d0<dZ{goto al
}
b7= -1
am:b8=b7
an:if b8==0{b=23817344
goto a
}
b9=8436996
ca=int32(*_i8(a,uint32(l0)))
d1=Fn14713(m,ca)
a=m.M
d2=int32(*(*int8)(unsafe.Add(a,_consts[141])))
d3=Fn14713(m,d2)
a=m.M
if d1==d3{goto ao
}
cg=l0
ch=b9
ap:d7=int32(*_i8(a,uint32(cg)))
d8=int32(*_i8(a,uint32(ch)))
if d8<d7{goto aq
}
ci= -1
ar:cj=ci
as:if cj!=0{ck= -1
goto at
}
b=23817356
a:d9= *_i32(a,uint32(b))
ck=d9
at:return ck
b:H=l0
I=F
J=G
au:if J&255==0{goto av
}
K=1
c=H+K
L=int32(*_i8(a,uint32(c)))
co=Fn14713(m,L)
a=m.M
d=I+K
cp=int32(*_i8(a,uint32(d)))
cq=Fn14713(m,cp)
a=m.M
if co==cq{H=c
I=d
J=L
goto au
}
N=c
O=d
goto c
av:Q=0
goto f
d:P=1
goto e
g:T=l0
U=R
V=S
aw:if V&255==0{goto ax
}
W=1
e=T+W
X=int32(*_i8(a,uint32(e)))
cw=Fn14713(m,X)
a=m.M
f=U+W
cx=int32(*_i8(a,uint32(f)))
cy=Fn14713(m,cx)
a=m.M
if cw==cy{T=e
U=f
V=X
goto aw
}
Y=e
Z=f
goto h
ax:ab=0
goto k
i:aa=1
goto j
l:ae=l0
af=ac
ag=ad
ay:if ag&255==0{goto az
}
ah=1
g=ae+ah
ai=int32(*_i8(a,uint32(g)))
cE=Fn14713(m,ai)
a=m.M
h=af+ah
cF=int32(*_i8(a,uint32(h)))
cG=Fn14713(m,cF)
a=m.M
if cE==cG{ae=g
af=h
ag=ai
goto ay
}
aj=g
ak=h
goto m
az:am=0
goto p
n:al=1
goto o
q:ap=l0
aq=an
ar=ao
aA:if ar&255==0{goto aB
}
as=1
i=ap+as
at=int32(*_i8(a,uint32(i)))
cM=Fn14713(m,at)
a=m.M
j=aq+as
cN=int32(*_i8(a,uint32(j)))
cO=Fn14713(m,cN)
a=m.M
if cM==cO{ap=i
aq=j
ar=at
goto aA
}
au=i
av=j
goto r
aB:ax=0
goto u
s:aw=1
goto t
v:aA=l0
aB=ay
aC=az
aC:if aC&255==0{goto aD
}
aD=1
k=aA+aD
aE=int32(*_i8(a,uint32(k)))
cU=Fn14713(m,aE)
a=m.M
l=aB+aD
cV=int32(*_i8(a,uint32(l)))
cW=Fn14713(m,cV)
a=m.M
if cU==cW{aA=k
aB=l
aC=aE
goto aC
}
aF=k
aG=l
goto w
aD:aI=0
goto z
x:aH=1
goto y
A:aL=l0
aM=aJ
aN=aK
aE:if aN&255==0{goto aF
}
aO=1
n=aL+aO
aP=int32(*_i8(a,uint32(n)))
c2=Fn14713(m,aP)
a=m.M
o=aM+aO
c3=int32(*_i8(a,uint32(o)))
c4=Fn14713(m,c3)
a=m.M
if c2==c4{aL=n
aM=o
aN=aP
goto aE
}
aQ=n
aR=o
goto B
aF:aT=0
goto E
C:aS=1
goto D
F:aW=l0
aX=aU
aY=aV
aG:if aY&255==0{goto aH
}
aZ=1
p=aW+aZ
a0=int32(*_i8(a,uint32(p)))
da=Fn14713(m,a0)
a=m.M
q=aX+aZ
db=int32(*_i8(a,uint32(q)))
dc=Fn14713(m,db)
a=m.M
if da==dc{aW=p
aX=q
aY=a0
goto aG
}
a1=p
a2=q
goto G
aH:a4=0
goto J
H:a3=1
goto I
K:a7=l0
a8=a5
a9=a6
aI:if a9&255==0{goto aJ
}
ba=1
r=a7+ba
bb=int32(*_i8(a,uint32(r)))
di=Fn14713(m,bb)
a=m.M
s=a8+ba
dj=int32(*_i8(a,uint32(s)))
dk=Fn14713(m,dj)
a=m.M
if di==dk{a7=r
a8=s
a9=bb
goto aI
}
bc=r
bd=s
goto L
aJ:bf=0
goto O
M:be=1
goto N
P:bi=l0
bj=bg
bk=bh
aK:if bk&255==0{goto aL
}
bl=1
t=bi+bl
bm=int32(*_i8(a,uint32(t)))
dq=Fn14713(m,bm)
a=m.M
u=bj+bl
dr=int32(*_i8(a,uint32(u)))
ds=Fn14713(m,dr)
a=m.M
if dq==ds{bi=t
bj=u
bk=bm
goto aK
}
bn=t
bo=u
goto Q
aL:bq=0
goto T
R:bp=1
goto S
U:bt=l0
bu=br
bv=bs
aM:if bv&255==0{goto aN
}
bw=1
v=bt+bw
bx=int32(*_i8(a,uint32(v)))
dy=Fn14713(m,bx)
a=m.M
w=bu+bw
dz=int32(*_i8(a,uint32(w)))
dA=Fn14713(m,dz)
a=m.M
if dy==dA{bt=v
bu=w
bv=bx
goto aM
}
by=v
bz=w
goto V
aN:bB=0
goto Y
W:bA=1
goto X
Z:bE=l0
bF=bC
bG=bD
aO:if bG&255==0{goto aP
}
bH=1
x=bE+bH
bI=int32(*_i8(a,uint32(x)))
dG=Fn14713(m,bI)
a=m.M
y=bF+bH
dH=int32(*_i8(a,uint32(y)))
dI=Fn14713(m,dH)
a=m.M
if dG==dI{bE=x
bF=y
bG=bI
goto aO
}
bJ=x
bK=y
goto aa
aP:bM=0
goto ad
ab:bL=1
goto ac
ae:bP=l0
bQ=bN
bR=bO
aQ:if bR&255==0{goto aR
}
bS=1
z=bP+bS
bT=int32(*_i8(a,uint32(z)))
dO=Fn14713(m,bT)
a=m.M
A=bQ+bS
dP=int32(*_i8(a,uint32(A)))
dQ=Fn14713(m,dP)
a=m.M
if dO==dQ{bP=z
bQ=A
bR=bT
goto aQ
}
bU=z
bV=A
goto af
aR:bX=0
goto ai
ag:bW=1
goto ah
aj:b0=l0
b1=bY
b2=bZ
aS:if b2&255==0{goto aT
}
b3=1
B=b0+b3
b4=int32(*_i8(a,uint32(B)))
dW=Fn14713(m,b4)
a=m.M
C=b1+b3
dX=int32(*_i8(a,uint32(C)))
dY=Fn14713(m,dX)
a=m.M
if dW==dY{b0=B
b1=C
b2=b4
goto aS
}
b5=B
b6=C
goto ak
aT:b8=0
goto an
al:b7=1
goto am
ao:cb=l0
cc=b9
cd=ca
aU:if cd&255==0{goto aV
}
ce=1
D=cb+ce
cf=int32(*_i8(a,uint32(D)))
d4=Fn14713(m,cf)
a=m.M
E=cc+ce
d5=int32(*_i8(a,uint32(E)))
d6=Fn14713(m,d5)
a=m.M
if d4==d6{cb=D
cc=E
cd=cf
goto aU
}
cg=D
ch=E
goto ap
aV:cj=0
goto as
aq:ci=1
goto ar
}
func Fn14599(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,d,q,r,b,s,e,f,g,k,t,u,h,i int32
var j,l,v,w,x,y,c int32
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
d=p-16
m.G0=d
q=Fn14600(m,l0,l1,d+12)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto d
}
x= *_i32(a,uint32(l1)+8)
Fn14612(m,l0,x)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c=0
a:m.G0=d+16
return c
c:base.Wasm_trap_unreachable()
for{}
b:return 0
d:b=1
s= *_i32(a,uint32(l1)+12)
switch s-b{case 0:case 1:goto e
default:c=b
goto a
}
h= *_i32(a,uint32(l1))
if 103<uint32(h){c=b
goto a
}
i= *_i32(a,uint32(d)+12)
j=l0+h<<2+72
l= *_i32(a,uint32(l0)+uint32(_consts[142]))
if l!=0{goto f
}
*_i32(a,uint32(j))=i
c=b
goto a
e:e= *_i32(a,uint32(l1))
if 103<uint32(e){c=b
goto a
}
f= *_i32(a,uint32(d)+12)
g=l0+e<<2+72
k= *_i32(a,uint32(l0)+uint32(_consts[142]))
if k==0{*_i32(a,uint32(g))=f
c=b
goto a
}
t= *_i32(a,uint32(g))
*_i32(a,uint32(g))=f
if f==t{c=b
goto a
}
m.T0[k].(func(*base.Module,int32,int32))(m,l0,e<<5+24002304)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
c=b
goto a
f:v= *_i32(a,uint32(j))
*_i32(a,uint32(j))=i
if i==v{c=b
goto a
}
m.T0[l].(func(*base.Module,int32,int32))(m,l0,h<<5+24002304)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
c=b
goto a
}
func Fn14636(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,x,q,l,Z,aa,ab,f,r,y,z,A,B,C,D,s int32
var g,b,n,h,E,ac,o,ad,F,G,i,j,H,ae,I,p int32
var J,t,K,L,N,O,af,P,u,Q,R,k,ag,v,S,T int32
var ah,e,U,w,V,c,ai,W,X,aj,ak,al,am,Y,an,ao int32
var ap int32
_=ad
d=0
x= *_i32(a,uint32(l0)+128)
q= *_i32(a,uint32(l0)+68)
l= *_i32(a,uint32(q)+36)
Z= *_i32(a,uint32(l0)+472)
if Z!=0{goto d
}
aa= *_i32(a,uint32(q)+28)
if aa!=0{goto d
}
f=0
g:r=0
y=base.B2i32(l&8188!=r)|base.B2i32(uint32(x-3)<2)
if y!=0{goto h
}
z=base.B2i32(x&-3==r)
i:if l==0{goto j
}
if base.B2i32(l!=393216)|f!=0{goto k
}
I=131072
l:p=I
b:if p==131072{goto m
}
if l1==0{e=d
goto a
}
P=int32(*_u8(a,uint32(l1)))
if P==0{e=d
goto a
}
u=l1+1
Q=d
R=P
n:k=base.I32_extend8_s(R)
if 127<uint32(k){v=k
goto e
}
ag= *_i32(a,uint32(k<<2)+uint32(_consts[143]))
if ag&64==0{v=k
goto e
}
v=k+32
e:S=base.I32_extend8_s(v)+Q*31
T=int32(*_u8(a,uint32(u)))
if T!=0{u=u+1
Q=S
R=T
goto n
}
ah=base.I32_rem_u_s(S,int32(1021))
e=ah
a:U=l0+1644+e<<2
w=0
V=U
o:c= *_i32(a,uint32(V))
if c==0{goto p
}
ai= *_i32(a,uint32(c)+4)
if ai!=l2{w=c
V=c
goto o
}
W= *_i32(a,uint32(c))
if w!=0{goto q
}
*_i32(a,uint32(U))=W
r:X= *_i32(a,uint32(l0)+uint32(_consts[144]))
aj= *_i32(a,uint32(c)+8)
ak= *_i32(a,uint32(X))
al= *_i32(a,uint32(ak)+8)
m.T0[al].(func(*base.Module,int32,int32))(m,X,aj)
a=m.M
am=m.ExcPending
if am!=0{goto f
}
p:Y= *_i32(a,uint32(l0)+uint32(_consts[144]))
an= *_i32(a,uint32(Y))
ao= *_i32(a,uint32(an)+8)
m.T0[ao].(func(*base.Module,int32,int32))(m,Y,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto f
}
return
d:ab= *_i32(a,uint32(l0)+204)
f=base.B2i32(ab==0)
goto g
h:z=r
goto i
j:A=131072
if f!=0{goto s
}
B=A
t:if l!=0{goto u
}
C=B
v:p=C
goto b
s:B=262144
goto t
u:C=A
goto v
k:D= *_i32(a,uint32(q)+32)
if z&f==0{goto w
}
if D&393216==262144{p=262144
goto b
}
w:s=0
g=s
b=s
n=24027152
h=s
x:if int32(1)<<(uint(g)%32)&659455!=0{goto y
}
E=0
z:if E!=0{i=b
j=h
goto c
}
if y&base.B2i32(uint32(g-17)<4294967285)!=0{i=b
j=h
goto c
}
ac= *_i32(a,uint32(n+4))
if ac&D==0{i=b
j=h
goto c
}
o= *_i32(a,uint32(n))
ad=base.B2i32(uint32(b-1)<uint32(o))
if uint32(b-1)<uint32(o){goto A
}
F=g
B:if uint32(b-1)<uint32(o){goto C
}
G=o
D:i=G
j=F
c:H=g+1
if H!=19{g=H
b=i
n=n+28
h=j
goto x
}
if i==0{goto E
}
ae= *_i32(a,uint32(j*28)+uint32(_consts[145]))
I=ae
goto l
y:E=f
goto z
A:F=h
goto B
C:G=b
goto D
E:p=0
goto b
m:if l1==0{e=d
goto a
}
J=int32(*_u8(a,uint32(l1)))
if J==0{e=d
goto a
}
t=l1+1
K=d
L=J
F:N=base.I32_extend8_s(L)+K*31
O=int32(*_u8(a,uint32(t)))
if O!=0{t=t+1
K=N
L=O
goto F
}
af=base.I32_rem_u_s(N,int32(1021))
e=af
goto a
q: *_i32(a,uint32(w))=W
goto r
f:return
}
func Fn14802(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var S,gt,k,Y,b,y,gu,c,p,bf,gv,nW,bg,gw,gx,gy int32
var gz,Z,bh,bi,ax,nX,bj,bk,gA,nY,bl,gB,gC,gD,gE,gF int32
var bm,bn,bo,bp,bq,gG,gH,br,ay,nZ,gI,bs,n0,bt,gJ,gK int32
var gL,gM,bu,gN,n1,gO,gP,n2,bv,gQ,bw,gR,gS,gT,bx,gU int32
var gV,gW,gX,n3,by,gY,gZ,aa,bz,bA,az,n4,bB,bC,g0,n5 int32
var bD,g1,g2,g3,bE,bF,bG,bH,bI,g4,g5,bJ,aA,n6,aB,bK int32
var n7,bL,g6,g7,g8,g9,ha,hb,hc,hd,bM,n8,he,n9,bN,hf int32
var bO,hg,hh,hi,hj,hk,hl,hm,oa,bP,hn,ho,ab,bQ,bR,aC int32
var ob,bS,bT,hp,oc,bU,hq,hr,hs,bV,bW,bX,bY,bZ,ht,hu int32
var b0,aD,od,aE,b1,oe,b2,hv,hw,hx,hy,hz,hA,hB,b3,of int32
var hC,og,b4,hD,b5,hE,hF,hG,hH,hI,hJ,ac,hK,b6,hL,hM int32
var hN,hO,ad,oh,b7,oi,b8,b9,hP,ca,hQ,hR,hS,hT,hU,oj int32
var cb,cc,cd,hV,ae,ce,cf,aF,ok,hW,ol,aG,cg,om,ch,hX int32
var hY,on,ci,hZ,h0,h1,cj,ck,cl,cm,cn,h2,h3,aH,T,oo int32
var L,co,op,cp,cq,oq,cr,h4,h5,h6,h7,h8,h9,or,ia,os int32
var cs,ot,ct,ib,cu,ic,id,ie,ig,ih,cv,t,z,A,ii,ij int32
var ik,cw,u,l,cx,g,B,il,d,q,cy,im,ou,cz,in,io int32
var ip,iq,af,cA,cB,aI,ov,cC,cD,ir,ow,cE,is,it,iu,iv int32
var iw,cF,cG,cH,cI,cJ,ix,iy,cK,aJ,ox,iz,cL,oy,cM,iA int32
var iB,iC,iD,cN,iE,oz,iF,iG,oA,cO,iH,cP,iI,iJ,iK,cQ int32
var iL,iM,iN,iO,oB,cR,iP,iQ,ag,cS,cT,aK,oC,cU,cV,iR int32
var oD,cW,iS,iT,iU,cX,cY,cZ,c0,c1,iV,iW,c2,aL,oE,aM int32
var c3,oF,c4,iX,iY,iZ,i0,i1,i2,i3,i4,c5,oG,i5,oH,c6 int32
var i6,c7,i7,i8,i9,ja,jb,jc,jd,oI,c8,je,jf,ah,c9,da int32
var aN,oJ,db,dc,jg,oK,dd,jh,ji,jj,de,df,dg,dh,di,jk int32
var jl,dj,aO,oL,aP,dk,oM,dl,jm,jn,jo,jp,jq,jr,js,dm int32
var oN,jt,oO,dn,ju,do,jv,jw,jx,jy,jz,jA,ai,jB,dp,jC int32
var jD,jE,jF,aj,oP,dq,oQ,dr,ds,jG,dt,jH,jI,jJ,jK,jL int32
var oR,du,dv,dw,jM,ak,dx,dy,aQ,oS,jN,oT,aR,dz,oU,dA int32
var jO,jP,oV,dB,jQ,jR,jS,dC,dD,dE,dF,dG,jT,jU,aS,U int32
var oW,N,dH,oX,dI,dJ,oY,dK,jV,jW,jX,jY,jZ,j0,oZ,j1 int32
var o0,dL,o1,dM,j2,dN,j3,j4,j5,j6,j7,dO,v,C,D,j8 int32
var j9,ka,dP,E,n,dQ,h,F,kb,e,r,dR,kc,o2,dS,kd int32
var ke,kf,kg,al,dT,dU,aT,o3,dV,dW,kh,o4,dX,ki,kj,kk int32
var kl,km,dY,dZ,d0,d1,d2,kn,ko,d3,aU,o5,kp,d4,o6,d5 int32
var kq,kr,ks,kt,d6,ku,o7,kv,kw,o8,d7,kx,d8,ky,kz,kA int32
var d9,kB,kC,kD,kE,o9,ea,kF,kG,am,eb,ec,aV,pa,ed,ee int32
var kH,pb,ef,kI,kJ,kK,eg,eh,ei,ej,ek,kL,kM,el,aW,pc int32
var aX,em,pd,en,kN,kO,kP,kQ,kR,kS,kT,kU,eo,pe,kV,pf int32
var ep,kW,eq,kX,kY,kZ,k0,k1,k2,k3,pg,er,k4,k5,an,es int32
var et,aY,ph,eu,ev,k6,pi,ew,k7,k8,k9,ex,ey,ez,eA,eB int32
var la,lb,eC,aZ,pj,a0,eD,pk,eE,lc,ld,le,lf,lg,lh,li int32
var eF,pl,lj,pm,eG,lk,eH,ll,lm,ln,lo,lp,lq,ao,lr,eI int32
var ls,lt,lu,lv,ap,pn,eJ,po,eK,eL,lw,eM,lx,ly,lz,lA int32
var lB,pp,eN,eO,eP,lC,aq,eQ,eR,a1,pq,lD,pr,a2,eS,ps int32
var eT,lE,lF,pt,eU,lG,lH,lI,eV,eW,eX,eY,eZ,lJ,lK,a3 int32
var V,pu,O,e0,pv,e1,e2,pw,e3,lL,lM,lN,lO,lP,lQ,px int32
var lR,py,e4,pz,e5,lS,e6,lT,lU,lV,lW,lX,e7,w,G,H int32
var lY,lZ,l5,e8,P,j,e9,i,o,I,l6,f,s,fa,l7,pA int32
var fb,l8,l9,ma,mb,ar,fc,fd,a4,pB,fe,ff,mc,pC,fg,md int32
var me,mf,mg,mh,fh,fi,fj,fk,fl,mi,mj,fm,a5,pD,mk,fn int32
var pE,fo,ml,mm,mn,mo,fp,mp,pF,mq,mr,pG,fq,ms,fr,mt int32
var mu,mv,fs,mw,mx,my,mz,pH,ft,mA,mB,as,fu,fv,a6,pI int32
var fw,fx,mC,pJ,fy,mD,mE,mF,fz,fA,fB,fC,fD,mG,mH,fE int32
var a7,pK,a8,fF,pL,fG,mI,mJ,mK,mL,mM,mN,mO,mP,fH,pM int32
var mQ,pN,fI,mR,fJ,mS,mT,mU,mV,mW,mX,mY,pO,fK,mZ,m0 int32
var at,fL,fM,a9,pP,fN,fO,m1,pQ,fP,m2,m3,m4,fQ,fR,fS int32
var fT,fU,m5,m6,fV,ba,pR,bb,fW,pS,fX,m7,m8,m9,na,nb int32
var nc,nd,fY,pT,ne,pU,fZ,nf,f0,ng,nh,ni,nj,nk,nl,au int32
var nm,f1,nn,no,np,nq,av,pV,f2,pW,f3,f4,nr,f5,ns,nt int32
var nu,nv,nw,pX,f6,f7,f8,nx,aw,f9,ga,bc,pY,ny,pZ,bd int32
var gb,p0,gc,nz,nA,p1,gd,nB,nC,nD,ge,gf,gg,gh,gi,nE int32
var nF,be,W,p2,Q,gj,p3,gk,gl,p4,gm,nG,nH,nI,nJ,nK int32
var nL,p5,nM,p6,gn,p7,gp,nN,gq,nO,nP,nQ,nR,nS,gr,x int32
var J,K,nT,nU,nV,gs,X,R int32
S=0
if uint32(l1)<17{R=S
goto e
}
if uint32(l3)<12{R=S
goto e
}
gt=6
k=l0+gt
Y=l1-gt
b=int32(uint32(l3+3)>>2)
y=0
if uint32(Y)<8{u=y
goto f
}
gu=4
c=l4+gu
p=k+Y-gu
bf=int32(*_u8(a,uint32(l4)))
if base.B2i32(uint32(int32(uint32(bf*b)>>3)+8)<=uint32(Y))&base.B2i32(uint32(bf)<12)==0{goto j
}
switch bf-8{case 0,1,2:goto k
case 3:goto l
default:}
ac=base.I32_rem_s(b,int32(3))
if ac<=0{goto m
}
hK=0
if ac!=1{goto n
}
hS=b
hT=hK
hU=y
o:oj=int32(*_u8(a,uint32(hS+l2-1)))
cb= *_i32(a,uint32(c+oj<<2))
cc=int32(uint32(hT)>>(uint(cb)%32))|cb&-256
cd=cb+hU
p:hV=cd&255
*_i32(a,uint32(k))=int32(uint32(cc)>>(uint(32-hV)%32))
ae=b-ac
ce=cc
cf=cd&7
aF=k+int32(uint32(hV)>>3)
q:ok=base.I32_rem_s(ae,int32(6))
if ok!=0{goto r
}
cj=aF
ck=ae
cl=ce
cm=cf
s:if ck<=0{t=cj
z=cl
A=cm
goto a
}
cn=cj
h2=cl
h3=cm
aH=ck-6
t:T=l2+aH
oo=int32(*_u8(a,uint32(T+5)))
L=2
co= *_i32(a,uint32(c+oo<<(uint(L)%32)))
op=int32(*_u8(a,uint32(T+4)))
cp= *_i32(a,uint32(c+op<<(uint(L)%32)))
cq=3
oq=int32(*_u8(a,uint32(T+cq)))
cr= *_i32(a,uint32(c+oq<<(uint(L)%32)))
h4=int32(uint32(int32(uint32(int32(uint32(h2)>>(uint(co)%32))|co)>>(uint(cp)%32))|cp)>>(uint(cr)%32))|cr
h5=32
h6=cr+(cp+(h3+co))
h7=255
h8=h6&h7
*_i32(a,uint32(cn))=int32(uint32(h4)>>(uint(h5-h8)%32))
h9=cn+int32(uint32(h8)>>(uint(cq)%32))
or=int32(*_u8(a,uint32(T+L)))
ia= *_i32(a,uint32(c+or<<(uint(L)%32)))
os=int32(*_u8(a,uint32(T+1)))
cs= *_i32(a,uint32(c+os<<(uint(L)%32)))
ot=int32(*_u8(a,uint32(T)))
ct= *_i32(a,uint32(c+ot<<(uint(L)%32)))
ib=ct+(cs+ia)
cu=int32(uint32(int32(uint32(ia)>>(uint(cs)%32))|cs)>>(uint(ct)%32))|int32(uint32(h4)>>(uint(ib)%32))|ct
ic=7
id=ib+h6&ic
ie=id&h7
*_i32(a,uint32(h9))=int32(uint32(cu)>>(uint(h5-ie)%32))
ig=id&ic
ih=h9+int32(uint32(ie)>>(uint(cq)%32))
cv=6
if uint32(cv)<uint32(aH+cv){cn=ih
h2=cu
h3=ig
aH=aH-cv
goto t
}
t=ih
z=cu
A=ig
a:ii=A-2147483647
ij=ii&15
*_i32(a,uint32(t))=int32(uint32(int32(uint32(z)>>1)|-2147483648)>>(uint(32-ij)%32))
ik=t+int32(uint32(ij)>>3)
if uint32(p)<uint32(ik){goto u
}
cw=ik
v:if uint32(p)<=uint32(cw){u=y
goto f
}
u=base.B2i32(ii&7!=0)-k+cw
f:if 4294967176<uint32(u){goto w
}
if uint32(u-65536)<4294901761{R=S
goto e
}
*_u16(a,uint32(l0))=uint16(u)
l=u+k
cx=Y-u
g=l2+b
B=0
if uint32(cx)<8{E=B
goto g
}
il=4
d=l4+il
q=l+cx-il
cy=int32(*_u8(a,uint32(l4)))
if base.B2i32(uint32(int32(uint32(cy*b)>>3)+8)<=uint32(cx))&base.B2i32(uint32(cy)<12)==0{goto x
}
switch cy-8{case 0,1,2:goto y
case 3:goto z
default:}
ai=base.I32_rem_s(b,int32(3))
if ai<=0{goto A
}
jB=0
if ai!=1{goto B
}
jJ=b
jK=jB
jL=B
C:oR=int32(*_u8(a,uint32(jJ+g-1)))
du= *_i32(a,uint32(d+oR<<2))
dv=int32(uint32(jK)>>(uint(du)%32))|du&-256
dw=du+jL
D:jM=dw&255
*_i32(a,uint32(l))=int32(uint32(dv)>>(uint(32-jM)%32))
ak=b-ai
dx=dv
dy=dw&7
aQ=l+int32(uint32(jM)>>3)
E:oS=base.I32_rem_s(ak,int32(6))
if oS!=0{goto F
}
dC=aQ
dD=ak
dE=dx
dF=dy
G:if dD<=0{v=dC
C=dE
D=dF
goto b
}
dG=dC
jT=dE
jU=dF
aS=dD-6
H:U=g+aS
oW=int32(*_u8(a,uint32(U+5)))
N=2
dH= *_i32(a,uint32(d+oW<<(uint(N)%32)))
oX=int32(*_u8(a,uint32(U+4)))
dI= *_i32(a,uint32(d+oX<<(uint(N)%32)))
dJ=3
oY=int32(*_u8(a,uint32(U+dJ)))
dK= *_i32(a,uint32(d+oY<<(uint(N)%32)))
jV=int32(uint32(int32(uint32(int32(uint32(jT)>>(uint(dH)%32))|dH)>>(uint(dI)%32))|dI)>>(uint(dK)%32))|dK
jW=32
jX=dK+(dI+(jU+dH))
jY=255
jZ=jX&jY
*_i32(a,uint32(dG))=int32(uint32(jV)>>(uint(jW-jZ)%32))
j0=dG+int32(uint32(jZ)>>(uint(dJ)%32))
oZ=int32(*_u8(a,uint32(U+N)))
j1= *_i32(a,uint32(d+oZ<<(uint(N)%32)))
o0=int32(*_u8(a,uint32(U+1)))
dL= *_i32(a,uint32(d+o0<<(uint(N)%32)))
o1=int32(*_u8(a,uint32(U)))
dM= *_i32(a,uint32(d+o1<<(uint(N)%32)))
j2=dM+(dL+j1)
dN=int32(uint32(int32(uint32(j1)>>(uint(dL)%32))|dL)>>(uint(dM)%32))|int32(uint32(jV)>>(uint(j2)%32))|dM
j3=7
j4=j2+jX&j3
j5=j4&jY
*_i32(a,uint32(j0))=int32(uint32(dN)>>(uint(jW-j5)%32))
j6=j4&j3
j7=j0+int32(uint32(j5)>>(uint(dJ)%32))
dO=6
if uint32(dO)<uint32(aS+dO){dG=j7
jT=dN
jU=j6
aS=aS-dO
goto H
}
v=j7
C=dN
D=j6
b:j8=D-2147483647
j9=j8&15
*_i32(a,uint32(v))=int32(uint32(int32(uint32(C)>>1)|-2147483648)>>(uint(32-j9)%32))
ka=v+int32(uint32(j9)>>3)
if uint32(q)<uint32(ka){goto I
}
dP=ka
J:if uint32(q)<=uint32(dP){E=B
goto g
}
E=base.B2i32(j8&7!=0)-l+dP
g:if 4294967176<uint32(E){goto K
}
if uint32(E-65536)<4294901761{R=S
goto e
}
*_u16(a,uint32(l0)+2)=uint16(E)
n=E+l
dQ=Y-(E+u)
h=b+g
F=0
if uint32(dQ)<8{P=F
goto h
}
kb=4
e=l4+kb
r=n+dQ-kb
dR=int32(*_u8(a,uint32(l4)))
if base.B2i32(uint32(int32(uint32(dR*b)>>3)+8)<=uint32(dQ))&base.B2i32(uint32(dR)<12)==0{goto L
}
switch dR-8{case 0,1,2:goto M
case 3:goto N
default:}
ao=base.I32_rem_s(b,int32(3))
if ao<=0{goto O
}
lr=0
if ao!=1{goto P
}
lz=b
lA=lr
lB=F
Q:pp=int32(*_u8(a,uint32(lz+h-1)))
eN= *_i32(a,uint32(e+pp<<2))
eO=int32(uint32(lA)>>(uint(eN)%32))|eN&-256
eP=eN+lB
R:lC=eP&255
*_i32(a,uint32(n))=int32(uint32(eO)>>(uint(32-lC)%32))
aq=b-ao
eQ=eO
eR=eP&7
a1=n+int32(uint32(lC)>>3)
S:pq=base.I32_rem_s(aq,int32(6))
if pq!=0{goto T
}
eV=a1
eW=aq
eX=eQ
eY=eR
U:if eW<=0{w=eV
G=eX
H=eY
goto c
}
eZ=eV
lJ=eX
lK=eY
a3=eW-6
V:V=h+a3
pu=int32(*_u8(a,uint32(V+5)))
O=2
e0= *_i32(a,uint32(e+pu<<(uint(O)%32)))
pv=int32(*_u8(a,uint32(V+4)))
e1= *_i32(a,uint32(e+pv<<(uint(O)%32)))
e2=3
pw=int32(*_u8(a,uint32(V+e2)))
e3= *_i32(a,uint32(e+pw<<(uint(O)%32)))
lL=int32(uint32(int32(uint32(int32(uint32(lJ)>>(uint(e0)%32))|e0)>>(uint(e1)%32))|e1)>>(uint(e3)%32))|e3
lM=32
lN=e3+(e1+(lK+e0))
lO=255
lP=lN&lO
*_i32(a,uint32(eZ))=int32(uint32(lL)>>(uint(lM-lP)%32))
lQ=eZ+int32(uint32(lP)>>(uint(e2)%32))
px=int32(*_u8(a,uint32(V+O)))
lR= *_i32(a,uint32(e+px<<(uint(O)%32)))
py=int32(*_u8(a,uint32(V+1)))
e4= *_i32(a,uint32(e+py<<(uint(O)%32)))
pz=int32(*_u8(a,uint32(V)))
e5= *_i32(a,uint32(e+pz<<(uint(O)%32)))
lS=e5+(e4+lR)
e6=int32(uint32(int32(uint32(lR)>>(uint(e4)%32))|e4)>>(uint(e5)%32))|int32(uint32(lL)>>(uint(lS)%32))|e5
lT=7
lU=lS+lN&lT
lV=lU&lO
*_i32(a,uint32(lQ))=int32(uint32(e6)>>(uint(lM-lV)%32))
lW=lU&lT
lX=lQ+int32(uint32(lV)>>(uint(e2)%32))
e7=6
if uint32(e7)<uint32(a3+e7){eZ=lX
lJ=e6
lK=lW
a3=a3-e7
goto V
}
w=lX
G=e6
H=lW
c:lY=H-2147483647
lZ=lY&15
*_i32(a,uint32(w))=int32(uint32(int32(uint32(G)>>1)|-2147483648)>>(uint(32-lZ)%32))
l5=w+int32(uint32(lZ)>>3)
if uint32(r)<uint32(l5){goto W
}
e8=l5
X:if uint32(r)<=uint32(e8){P=F
goto h
}
P=base.B2i32(lY&7!=0)-n+e8
h:if 4294967176<uint32(P){goto Y
}
if uint32(P-65536)<4294901761{R=S
goto e
}
*_u16(a,uint32(l0)+4)=uint16(P)
j=P+n
e9=l0+l1-j
i=h+b
o=b*-3+l3
I=0
if uint32(e9)<8{X=I
goto i
}
l6=4
f=l4+l6
s=j+e9-l6
fa=int32(*_u8(a,uint32(l4)))
if base.B2i32(uint32(int32(uint32(fa*o)>>3)+8)<=uint32(e9))&base.B2i32(uint32(fa)<12)==0{goto Z
}
switch fa-8{case 0,1,2:goto aa
case 3:goto ab
default:}
au=base.I32_rem_s(o,int32(3))
if au<=0{goto ac
}
nm=0
if au!=1{goto ad
}
nu=o
nv=nm
nw=I
ae:pX=int32(*_u8(a,uint32(nu+i-1)))
f6= *_i32(a,uint32(f+pX<<2))
f7=int32(uint32(nv)>>(uint(f6)%32))|f6&-256
f8=f6+nw
af:nx=f8&255
*_i32(a,uint32(j))=int32(uint32(f7)>>(uint(32-nx)%32))
aw=o-au
f9=f7
ga=f8&7
bc=j+int32(uint32(nx)>>3)
ag:pY=base.I32_rem_s(aw,int32(6))
if pY!=0{goto ah
}
ge=bc
gf=aw
gg=f9
gh=ga
ai:if gf<=0{x=ge
J=gg
K=gh
goto d
}
gi=ge
nE=gg
nF=gh
be=gf-6
aj:W=i+be
p2=int32(*_u8(a,uint32(W+5)))
Q=2
gj= *_i32(a,uint32(f+p2<<(uint(Q)%32)))
p3=int32(*_u8(a,uint32(W+4)))
gk= *_i32(a,uint32(f+p3<<(uint(Q)%32)))
gl=3
p4=int32(*_u8(a,uint32(W+gl)))
gm= *_i32(a,uint32(f+p4<<(uint(Q)%32)))
nG=int32(uint32(int32(uint32(int32(uint32(nE)>>(uint(gj)%32))|gj)>>(uint(gk)%32))|gk)>>(uint(gm)%32))|gm
nH=32
nI=gm+(gk+(nF+gj))
nJ=255
nK=nI&nJ
*_i32(a,uint32(gi))=int32(uint32(nG)>>(uint(nH-nK)%32))
nL=gi+int32(uint32(nK)>>(uint(gl)%32))
p5=int32(*_u8(a,uint32(W+Q)))
nM= *_i32(a,uint32(f+p5<<(uint(Q)%32)))
p6=int32(*_u8(a,uint32(W+1)))
gn= *_i32(a,uint32(f+p6<<(uint(Q)%32)))
p7=int32(*_u8(a,uint32(W)))
gp= *_i32(a,uint32(f+p7<<(uint(Q)%32)))
nN=gp+(gn+nM)
gq=int32(uint32(int32(uint32(nM)>>(uint(gn)%32))|gn)>>(uint(gp)%32))|int32(uint32(nG)>>(uint(nN)%32))|gp
nO=7
nP=nN+nI&nO
nQ=nP&nJ
*_i32(a,uint32(nL))=int32(uint32(gq)>>(uint(nH-nQ)%32))
nR=nP&nO
nS=nL+int32(uint32(nQ)>>(uint(gl)%32))
gr=6
if uint32(gr)<uint32(be+gr){gi=nS
nE=gq
nF=nR
be=be-gr
goto aj
}
x=nS
J=gq
K=nR
d:nT=K-2147483647
nU=nT&15
*_i32(a,uint32(x))=int32(uint32(int32(uint32(J)>>1)|-2147483648)>>(uint(32-nU)%32))
nV=x+int32(uint32(nU)>>3)
if uint32(s)<uint32(nV){goto ak
}
gs=nV
al:if uint32(s)<=uint32(gs){X=I
goto i
}
X=base.B2i32(nT&7!=0)-j+gs
i:if 4294967176<uint32(X){goto am
}
if uint32(X-65536)<4294901761{R=S
goto e
}
R=X+j-l0
e:return R
j:if b&-2147483647!=1{goto an
}
gv=b-1
nW=int32(*_u8(a,uint32(l2+gv)))
bg= *_i32(a,uint32(c+nW<<2))
gw=bg& -256
gx=bg&255
*_i32(a,uint32(k))=int32(uint32(gw)>>(uint(32-gx)%32))
gy=k+int32(uint32(gx)>>3)
if uint32(p)<uint32(gy){goto ao
}
gz=gy
ap:Z=gv
bh=gw
bi=bg&7
ax=gz
aq:if Z&3!=0{goto ar
}
bm=ax
bn=Z
bo=bh
bp=bi
as:if bn<=0{t=bm
z=bo
A=bp
goto a
}
bq=bm
gG=bo
gH=bp
br=bn+4
at:ay=l2+br
nZ=int32(*_u8(a,uint32(ay-5)))
gI=2
bs= *_i32(a,uint32(c+nZ<<(uint(gI)%32)))
n0=int32(*_u8(a,uint32(ay-6)))
bt= *_i32(a,uint32(c+n0<<(uint(gI)%32)))
gJ=int32(uint32(int32(uint32(gG)>>(uint(bs)%32))|bs)>>(uint(bt)%32))|bt&-256
gK=bt+(gH+bs)
gL=gK&255
*_i32(a,uint32(bq))=int32(uint32(gJ)>>(uint(32-gL)%32))
gM=bq+int32(uint32(gL)>>3)
if uint32(p)<uint32(gM){goto au
}
bu=gM
av:gN=7
n1=int32(*_u8(a,uint32(ay-gN)))
gO=2
gP= *_i32(a,uint32(c+n1<<(uint(gO)%32)))
n2=int32(*_u8(a,uint32(ay-8)))
bv= *_i32(a,uint32(c+n2<<(uint(gO)%32)))
gQ=bv+gP
bw=int32(uint32(gP)>>(uint(bv)%32))|bv&-256|int32(uint32(gJ)>>(uint(gQ)%32))
gR=gQ+gK&gN
gS=gR&255
*_i32(a,uint32(bu))=int32(uint32(bw)>>(uint(32-gS)%32))
gT=bu+int32(uint32(gS)>>3)
if uint32(p)<uint32(gT){goto aw
}
bx=gT
ax:gU=gR&7
gV=4
gW=br-gV
if uint32(gV)<uint32(gW){bq=bx
gG=bw
gH=gU
br=gW
goto at
}
t=bx
z=bw
A=gU
goto a
an:Z=b
bh=0
bi=y
ax=k
goto aq
ao:gz=p
goto ap
ar:nX=int32(*_u8(a,uint32(l2+Z-1)))
bj=2
bk= *_i32(a,uint32(c+nX<<(uint(bj)%32)))
gA=Z-bj
nY=int32(*_u8(a,uint32(l2+gA)))
bl= *_i32(a,uint32(c+nY<<(uint(bj)%32)))
gB=int32(uint32(int32(uint32(bh)>>(uint(bk)%32))|bk)>>(uint(bl)%32))|bl&-256
gC=bl+(bi+bk)
gD=gC&255
*_i32(a,uint32(ax))=int32(uint32(gB)>>(uint(32-gD)%32))
gE=ax+int32(uint32(gD)>>3)
if uint32(p)<uint32(gE){goto ay
}
gF=gE
az:bm=gF
bn=gA
bo=gB
bp=gC&7
goto as
ay:gF=p
goto az
au:bu=p
goto av
aw:bx=p
goto ax
k:if b&-2147483647!=1{goto aA
}
hm=b-1
oa=int32(*_u8(a,uint32(l2+hm)))
bP= *_i32(a,uint32(c+oa<<2))
hn=bP& -256
ho=bP&255
*_i32(a,uint32(k))=int32(uint32(hn)>>(uint(32-ho)%32))
ab=hm
bQ=hn
bR=bP&7
aC=k+int32(uint32(ho)>>3)
aB:if ab&3!=0{goto aC
}
bV=aC
bW=ab
bX=bQ
bY=bR
aD:if bW<=0{t=bV
z=bX
A=bY
goto a
}
bZ=bV
ht=bX
hu=bY
b0=bW+4
aE:aD=l2+b0
od=int32(*_u8(a,uint32(aD-5)))
aE=2
b1= *_i32(a,uint32(c+od<<(uint(aE)%32)))
oe=int32(*_u8(a,uint32(aD-6)))
b2= *_i32(a,uint32(c+oe<<(uint(aE)%32)))
hv=int32(uint32(int32(uint32(ht)>>(uint(b1)%32))|b1)>>(uint(b2)%32))|b2
hw=32
hx=b2+(hu+b1)
hy=255
hz=hx&hy
*_i32(a,uint32(bZ))=int32(uint32(hv)>>(uint(hw-hz)%32))
hA=3
hB=bZ+int32(uint32(hz)>>(uint(hA)%32))
b3=7
of=int32(*_u8(a,uint32(aD-b3)))
hC= *_i32(a,uint32(c+of<<(uint(aE)%32)))
og=int32(*_u8(a,uint32(aD-8)))
b4= *_i32(a,uint32(c+og<<(uint(aE)%32)))
hD=b4+hC
b5=int32(uint32(hC)>>(uint(b4)%32))|int32(uint32(hv)>>(uint(hD)%32))|b4
hE=hD+hx&b3
hF=hE&hy
*_i32(a,uint32(hB))=int32(uint32(b5)>>(uint(hw-hF)%32))
hG=hE&b3
hH=hB+int32(uint32(hF)>>(uint(hA)%32))
hI=4
hJ=b0-hI
if uint32(hI)<uint32(hJ){bZ=hH
ht=b5
hu=hG
b0=hJ
goto aE
}
t=hH
z=b5
A=hG
goto a
l:if b&-2147483647!=1{goto aF
}
gX=b-1
n3=int32(*_u8(a,uint32(l2+gX)))
by= *_i32(a,uint32(c+n3<<2))
gY=by& -256
gZ=by&255
*_i32(a,uint32(k))=int32(uint32(gY)>>(uint(32-gZ)%32))
aa=gX
bz=gY
bA=by&7
az=k+int32(uint32(gZ)>>3)
aG:if aa&3!=0{goto aH
}
bE=az
bF=aa
bG=bz
bH=bA
aI:if bF<=0{t=bE
z=bG
A=bH
goto a
}
bI=bE
g4=bG
g5=bH
bJ=bF+4
aJ:aA=l2+bJ
n6=int32(*_u8(a,uint32(aA-5)))
aB=2
bK= *_i32(a,uint32(c+n6<<(uint(aB)%32)))
n7=int32(*_u8(a,uint32(aA-6)))
bL= *_i32(a,uint32(c+n7<<(uint(aB)%32)))
g6= -256
g7=int32(uint32(int32(uint32(g4)>>(uint(bK)%32))|bK)>>(uint(bL)%32))|bL&g6
g8=32
g9=bL+(g5+bK)
ha=255
hb=g9&ha
*_i32(a,uint32(bI))=int32(uint32(g7)>>(uint(g8-hb)%32))
hc=3
hd=bI+int32(uint32(hb)>>(uint(hc)%32))
bM=7
n8=int32(*_u8(a,uint32(aA-bM)))
he= *_i32(a,uint32(c+n8<<(uint(aB)%32)))
n9=int32(*_u8(a,uint32(aA-8)))
bN= *_i32(a,uint32(c+n9<<(uint(aB)%32)))
hf=bN+he
bO=int32(uint32(he)>>(uint(bN)%32))|bN&g6|int32(uint32(g7)>>(uint(hf)%32))
hg=hf+g9&bM
hh=hg&ha
*_i32(a,uint32(hd))=int32(uint32(bO)>>(uint(g8-hh)%32))
hi=hg&bM
hj=hd+int32(uint32(hh)>>(uint(hc)%32))
hk=4
hl=bJ-hk
if uint32(hk)<uint32(hl){bI=hj
g4=bO
g5=hi
bJ=hl
goto aJ
}
t=hj
z=bO
A=hi
goto a
aF:aa=b
bz=0
bA=y
az=k
goto aG
aH:n4=int32(*_u8(a,uint32(l2+aa-1)))
bB=2
bC= *_i32(a,uint32(c+n4<<(uint(bB)%32)))
g0=aa-bB
n5=int32(*_u8(a,uint32(l2+g0)))
bD= *_i32(a,uint32(c+n5<<(uint(bB)%32)))
g1=int32(uint32(int32(uint32(bz)>>(uint(bC)%32))|bC)>>(uint(bD)%32))|bD&-256
g2=bD+(bA+bC)
g3=g2&255
*_i32(a,uint32(az))=int32(uint32(g1)>>(uint(32-g3)%32))
bE=az+int32(uint32(g3)>>3)
bF=g0
bG=g1
bH=g2&7
goto aI
aA:ab=b
bQ=0
bR=y
aC=k
goto aB
aC:ob=int32(*_u8(a,uint32(l2+ab-1)))
bS=2
bT= *_i32(a,uint32(c+ob<<(uint(bS)%32)))
hp=ab-bS
oc=int32(*_u8(a,uint32(l2+hp)))
bU= *_i32(a,uint32(c+oc<<(uint(bS)%32)))
hq=int32(uint32(int32(uint32(bQ)>>(uint(bT)%32))|bT)>>(uint(bU)%32))|bU
hr=bU+(bR+bT)
hs=hr&255
*_i32(a,uint32(aC))=int32(uint32(hq)>>(uint(32-hs)%32))
bV=aC+int32(uint32(hs)>>3)
bW=hp
bX=hq
bY=hr&7
goto aD
m:ae=b
ce=0
cf=y
aF=k
goto q
n:b6=b
hL=hK
hM=y
hN=ac&2147483646
aK:hO=b6+l2
ad=2
oh=int32(*_u8(a,uint32(hO-ad)))
b7= *_i32(a,uint32(c+oh<<(uint(ad)%32)))
oi=int32(*_u8(a,uint32(hO-1)))
b8= *_i32(a,uint32(c+oi<<(uint(ad)%32)))
b9=b7+(b8+hM)
hP= -256
ca=b7&hP|int32(uint32(b8&hP|int32(uint32(hL)>>(uint(b8)%32)))>>(uint(b7)%32))
hQ=b6-ad
hR=hN-ad
if hR!=0{b6=hQ
hL=ca
hM=b9
hN=hR
goto aK
}
if ac&1==0{cc=ca
cd=b9
goto p
}
hS=hQ
hT=ca
hU=b9
goto o
r:hW=l2+ae
ol=int32(*_u8(a,uint32(hW-1)))
aG=2
cg= *_i32(a,uint32(c+ol<<(uint(aG)%32)))
om=int32(*_u8(a,uint32(hW-aG)))
ch= *_i32(a,uint32(c+om<<(uint(aG)%32)))
hX=3
hY=ae-hX
on=int32(*_u8(a,uint32(l2+hY)))
ci= *_i32(a,uint32(c+on<<(uint(aG)%32)))
hZ=int32(uint32(int32(uint32(int32(uint32(ce)>>(uint(cg)%32))|cg)>>(uint(ch)%32))|ch)>>(uint(ci)%32))|ci
h0=ci+(ch+(cf+cg))
h1=h0&255
*_i32(a,uint32(aF))=int32(uint32(hZ)>>(uint(32-h1)%32))
cj=aF+int32(uint32(h1)>>(uint(hX)%32))
ck=hY
cl=hZ
cm=h0&7
goto s
u:cw=p
goto v
w:return u
x:if b&-2147483647!=1{goto aL
}
im=b-1
ou=int32(*_u8(a,uint32(g+im)))
cz= *_i32(a,uint32(d+ou<<2))
in=cz& -256
io=cz&255
*_i32(a,uint32(l))=int32(uint32(in)>>(uint(32-io)%32))
ip=l+int32(uint32(io)>>3)
if uint32(q)<uint32(ip){goto aM
}
iq=ip
aN:af=im
cA=in
cB=cz&7
aI=iq
aO:if af&3!=0{goto aP
}
cF=aI
cG=af
cH=cA
cI=cB
aQ:if cG<=0{v=cF
C=cH
D=cI
goto b
}
cJ=cF
ix=cH
iy=cI
cK=cG+4
aR:aJ=g+cK
ox=int32(*_u8(a,uint32(aJ-5)))
iz=2
cL= *_i32(a,uint32(d+ox<<(uint(iz)%32)))
oy=int32(*_u8(a,uint32(aJ-6)))
cM= *_i32(a,uint32(d+oy<<(uint(iz)%32)))
iA=int32(uint32(int32(uint32(ix)>>(uint(cL)%32))|cL)>>(uint(cM)%32))|cM&-256
iB=cM+(iy+cL)
iC=iB&255
*_i32(a,uint32(cJ))=int32(uint32(iA)>>(uint(32-iC)%32))
iD=cJ+int32(uint32(iC)>>3)
if uint32(q)<uint32(iD){goto aS
}
cN=iD
aT:iE=7
oz=int32(*_u8(a,uint32(aJ-iE)))
iF=2
iG= *_i32(a,uint32(d+oz<<(uint(iF)%32)))
oA=int32(*_u8(a,uint32(aJ-8)))
cO= *_i32(a,uint32(d+oA<<(uint(iF)%32)))
iH=cO+iG
cP=int32(uint32(iG)>>(uint(cO)%32))|cO&-256|int32(uint32(iA)>>(uint(iH)%32))
iI=iH+iB&iE
iJ=iI&255
*_i32(a,uint32(cN))=int32(uint32(cP)>>(uint(32-iJ)%32))
iK=cN+int32(uint32(iJ)>>3)
if uint32(q)<uint32(iK){goto aU
}
cQ=iK
aV:iL=iI&7
iM=4
iN=cK-iM
if uint32(iM)<uint32(iN){cJ=cQ
ix=cP
iy=iL
cK=iN
goto aR
}
v=cQ
C=cP
D=iL
goto b
aL:af=b
cA=0
cB=B
aI=l
goto aO
aM:iq=q
goto aN
aP:ov=int32(*_u8(a,uint32(g+af-1)))
cC=2
cD= *_i32(a,uint32(d+ov<<(uint(cC)%32)))
ir=af-cC
ow=int32(*_u8(a,uint32(g+ir)))
cE= *_i32(a,uint32(d+ow<<(uint(cC)%32)))
is=int32(uint32(int32(uint32(cA)>>(uint(cD)%32))|cD)>>(uint(cE)%32))|cE&-256
it=cE+(cB+cD)
iu=it&255
*_i32(a,uint32(aI))=int32(uint32(is)>>(uint(32-iu)%32))
iv=aI+int32(uint32(iu)>>3)
if uint32(q)<uint32(iv){goto aW
}
iw=iv
aX:cF=iw
cG=ir
cH=is
cI=it&7
goto aQ
aW:iw=q
goto aX
aS:cN=q
goto aT
aU:cQ=q
goto aV
y:if b&-2147483647!=1{goto aY
}
jd=b-1
oI=int32(*_u8(a,uint32(g+jd)))
c8= *_i32(a,uint32(d+oI<<2))
je=c8& -256
jf=c8&255
*_i32(a,uint32(l))=int32(uint32(je)>>(uint(32-jf)%32))
ah=jd
c9=je
da=c8&7
aN=l+int32(uint32(jf)>>3)
aZ:if ah&3!=0{goto a0
}
de=aN
df=ah
dg=c9
dh=da
a1:if df<=0{v=de
C=dg
D=dh
goto b
}
di=de
jk=dg
jl=dh
dj=df+4
a2:aO=g+dj
oL=int32(*_u8(a,uint32(aO-5)))
aP=2
dk= *_i32(a,uint32(d+oL<<(uint(aP)%32)))
oM=int32(*_u8(a,uint32(aO-6)))
dl= *_i32(a,uint32(d+oM<<(uint(aP)%32)))
jm=int32(uint32(int32(uint32(jk)>>(uint(dk)%32))|dk)>>(uint(dl)%32))|dl
jn=32
jo=dl+(jl+dk)
jp=255
jq=jo&jp
*_i32(a,uint32(di))=int32(uint32(jm)>>(uint(jn-jq)%32))
jr=3
js=di+int32(uint32(jq)>>(uint(jr)%32))
dm=7
oN=int32(*_u8(a,uint32(aO-dm)))
jt= *_i32(a,uint32(d+oN<<(uint(aP)%32)))
oO=int32(*_u8(a,uint32(aO-8)))
dn= *_i32(a,uint32(d+oO<<(uint(aP)%32)))
ju=dn+jt
do=int32(uint32(jt)>>(uint(dn)%32))|int32(uint32(jm)>>(uint(ju)%32))|dn
jv=ju+jo&dm
jw=jv&jp
*_i32(a,uint32(js))=int32(uint32(do)>>(uint(jn-jw)%32))
jx=jv&dm
jy=js+int32(uint32(jw)>>(uint(jr)%32))
jz=4
jA=dj-jz
if uint32(jz)<uint32(jA){di=jy
jk=do
jl=jx
dj=jA
goto a2
}
v=jy
C=do
D=jx
goto b
z:if b&-2147483647!=1{goto a3
}
iO=b-1
oB=int32(*_u8(a,uint32(g+iO)))
cR= *_i32(a,uint32(d+oB<<2))
iP=cR& -256
iQ=cR&255
*_i32(a,uint32(l))=int32(uint32(iP)>>(uint(32-iQ)%32))
ag=iO
cS=iP
cT=cR&7
aK=l+int32(uint32(iQ)>>3)
a4:if ag&3!=0{goto a5
}
cX=aK
cY=ag
cZ=cS
c0=cT
a6:if cY<=0{v=cX
C=cZ
D=c0
goto b
}
c1=cX
iV=cZ
iW=c0
c2=cY+4
a7:aL=g+c2
oE=int32(*_u8(a,uint32(aL-5)))
aM=2
c3= *_i32(a,uint32(d+oE<<(uint(aM)%32)))
oF=int32(*_u8(a,uint32(aL-6)))
c4= *_i32(a,uint32(d+oF<<(uint(aM)%32)))
iX= -256
iY=int32(uint32(int32(uint32(iV)>>(uint(c3)%32))|c3)>>(uint(c4)%32))|c4&iX
iZ=32
i0=c4+(iW+c3)
i1=255
i2=i0&i1
*_i32(a,uint32(c1))=int32(uint32(iY)>>(uint(iZ-i2)%32))
i3=3
i4=c1+int32(uint32(i2)>>(uint(i3)%32))
c5=7
oG=int32(*_u8(a,uint32(aL-c5)))
i5= *_i32(a,uint32(d+oG<<(uint(aM)%32)))
oH=int32(*_u8(a,uint32(aL-8)))
c6= *_i32(a,uint32(d+oH<<(uint(aM)%32)))
i6=c6+i5
c7=int32(uint32(i5)>>(uint(c6)%32))|c6&iX|int32(uint32(iY)>>(uint(i6)%32))
i7=i6+i0&c5
i8=i7&i1
*_i32(a,uint32(i4))=int32(uint32(c7)>>(uint(iZ-i8)%32))
i9=i7&c5
ja=i4+int32(uint32(i8)>>(uint(i3)%32))
jb=4
jc=c2-jb
if uint32(jb)<uint32(jc){c1=ja
iV=c7
iW=i9
c2=jc
goto a7
}
v=ja
C=c7
D=i9
goto b
a3:ag=b
cS=0
cT=B
aK=l
goto a4
a5:oC=int32(*_u8(a,uint32(g+ag-1)))
cU=2
cV= *_i32(a,uint32(d+oC<<(uint(cU)%32)))
iR=ag-cU
oD=int32(*_u8(a,uint32(g+iR)))
cW= *_i32(a,uint32(d+oD<<(uint(cU)%32)))
iS=int32(uint32(int32(uint32(cS)>>(uint(cV)%32))|cV)>>(uint(cW)%32))|cW&-256
iT=cW+(cT+cV)
iU=iT&255
*_i32(a,uint32(aK))=int32(uint32(iS)>>(uint(32-iU)%32))
cX=aK+int32(uint32(iU)>>3)
cY=iR
cZ=iS
c0=iT&7
goto a6
aY:ah=b
c9=0
da=B
aN=l
goto aZ
a0:oJ=int32(*_u8(a,uint32(g+ah-1)))
db=2
dc= *_i32(a,uint32(d+oJ<<(uint(db)%32)))
jg=ah-db
oK=int32(*_u8(a,uint32(g+jg)))
dd= *_i32(a,uint32(d+oK<<(uint(db)%32)))
jh=int32(uint32(int32(uint32(c9)>>(uint(dc)%32))|dc)>>(uint(dd)%32))|dd
ji=dd+(da+dc)
jj=ji&255
*_i32(a,uint32(aN))=int32(uint32(jh)>>(uint(32-jj)%32))
de=aN+int32(uint32(jj)>>3)
df=jg
dg=jh
dh=ji&7
goto a1
A:ak=b
dx=0
dy=B
aQ=l
goto E
B:dp=b
jC=jB
jD=B
jE=ai&2147483646
a8:jF=dp+g
aj=2
oP=int32(*_u8(a,uint32(jF-aj)))
dq= *_i32(a,uint32(d+oP<<(uint(aj)%32)))
oQ=int32(*_u8(a,uint32(jF-1)))
dr= *_i32(a,uint32(d+oQ<<(uint(aj)%32)))
ds=dq+(dr+jD)
jG= -256
dt=dq&jG|int32(uint32(dr&jG|int32(uint32(jC)>>(uint(dr)%32)))>>(uint(dq)%32))
jH=dp-aj
jI=jE-aj
if jI!=0{dp=jH
jC=dt
jD=ds
jE=jI
goto a8
}
if ai&1==0{dv=dt
dw=ds
goto D
}
jJ=jH
jK=dt
jL=ds
goto C
F:jN=g+ak
oT=int32(*_u8(a,uint32(jN-1)))
aR=2
dz= *_i32(a,uint32(d+oT<<(uint(aR)%32)))
oU=int32(*_u8(a,uint32(jN-aR)))
dA= *_i32(a,uint32(d+oU<<(uint(aR)%32)))
jO=3
jP=ak-jO
oV=int32(*_u8(a,uint32(g+jP)))
dB= *_i32(a,uint32(d+oV<<(uint(aR)%32)))
jQ=int32(uint32(int32(uint32(int32(uint32(dx)>>(uint(dz)%32))|dz)>>(uint(dA)%32))|dA)>>(uint(dB)%32))|dB
jR=dB+(dA+(dy+dz))
jS=jR&255
*_i32(a,uint32(aQ))=int32(uint32(jQ)>>(uint(32-jS)%32))
dC=aQ+int32(uint32(jS)>>(uint(jO)%32))
dD=jP
dE=jQ
dF=jR&7
goto G
I:dP=q
goto J
K:return E
L:if b&-2147483647!=1{goto a9
}
kc=b-1
o2=int32(*_u8(a,uint32(h+kc)))
dS= *_i32(a,uint32(e+o2<<2))
kd=dS& -256
ke=dS&255
*_i32(a,uint32(n))=int32(uint32(kd)>>(uint(32-ke)%32))
kf=n+int32(uint32(ke)>>3)
if uint32(r)<uint32(kf){goto ba
}
kg=kf
bb:al=kc
dT=kd
dU=dS&7
aT=kg
bc:if al&3!=0{goto bd
}
dY=aT
dZ=al
d0=dT
d1=dU
be:if dZ<=0{w=dY
G=d0
H=d1
goto c
}
d2=dY
kn=d0
ko=d1
d3=dZ+4
bf:aU=h+d3
o5=int32(*_u8(a,uint32(aU-5)))
kp=2
d4= *_i32(a,uint32(e+o5<<(uint(kp)%32)))
o6=int32(*_u8(a,uint32(aU-6)))
d5= *_i32(a,uint32(e+o6<<(uint(kp)%32)))
kq=int32(uint32(int32(uint32(kn)>>(uint(d4)%32))|d4)>>(uint(d5)%32))|d5&-256
kr=d5+(ko+d4)
ks=kr&255
*_i32(a,uint32(d2))=int32(uint32(kq)>>(uint(32-ks)%32))
kt=d2+int32(uint32(ks)>>3)
if uint32(r)<uint32(kt){goto bg
}
d6=kt
bh:ku=7
o7=int32(*_u8(a,uint32(aU-ku)))
kv=2
kw= *_i32(a,uint32(e+o7<<(uint(kv)%32)))
o8=int32(*_u8(a,uint32(aU-8)))
d7= *_i32(a,uint32(e+o8<<(uint(kv)%32)))
kx=d7+kw
d8=int32(uint32(kw)>>(uint(d7)%32))|d7&-256|int32(uint32(kq)>>(uint(kx)%32))
ky=kx+kr&ku
kz=ky&255
*_i32(a,uint32(d6))=int32(uint32(d8)>>(uint(32-kz)%32))
kA=d6+int32(uint32(kz)>>3)
if uint32(r)<uint32(kA){goto bi
}
d9=kA
bj:kB=ky&7
kC=4
kD=d3-kC
if uint32(kC)<uint32(kD){d2=d9
kn=d8
ko=kB
d3=kD
goto bf
}
w=d9
G=d8
H=kB
goto c
a9:al=b
dT=0
dU=F
aT=n
goto bc
ba:kg=r
goto bb
bd:o3=int32(*_u8(a,uint32(h+al-1)))
dV=2
dW= *_i32(a,uint32(e+o3<<(uint(dV)%32)))
kh=al-dV
o4=int32(*_u8(a,uint32(h+kh)))
dX= *_i32(a,uint32(e+o4<<(uint(dV)%32)))
ki=int32(uint32(int32(uint32(dT)>>(uint(dW)%32))|dW)>>(uint(dX)%32))|dX&-256
kj=dX+(dU+dW)
kk=kj&255
*_i32(a,uint32(aT))=int32(uint32(ki)>>(uint(32-kk)%32))
kl=aT+int32(uint32(kk)>>3)
if uint32(r)<uint32(kl){goto bk
}
km=kl
bl:dY=km
dZ=kh
d0=ki
d1=kj&7
goto be
bk:km=r
goto bl
bg:d6=r
goto bh
bi:d9=r
goto bj
M:if b&-2147483647!=1{goto bm
}
k3=b-1
pg=int32(*_u8(a,uint32(h+k3)))
er= *_i32(a,uint32(e+pg<<2))
k4=er& -256
k5=er&255
*_i32(a,uint32(n))=int32(uint32(k4)>>(uint(32-k5)%32))
an=k3
es=k4
et=er&7
aY=n+int32(uint32(k5)>>3)
bn:if an&3!=0{goto bo
}
ex=aY
ey=an
ez=es
eA=et
bp:if ey<=0{w=ex
G=ez
H=eA
goto c
}
eB=ex
la=ez
lb=eA
eC=ey+4
bq:aZ=h+eC
pj=int32(*_u8(a,uint32(aZ-5)))
a0=2
eD= *_i32(a,uint32(e+pj<<(uint(a0)%32)))
pk=int32(*_u8(a,uint32(aZ-6)))
eE= *_i32(a,uint32(e+pk<<(uint(a0)%32)))
lc=int32(uint32(int32(uint32(la)>>(uint(eD)%32))|eD)>>(uint(eE)%32))|eE
ld=32
le=eE+(lb+eD)
lf=255
lg=le&lf
*_i32(a,uint32(eB))=int32(uint32(lc)>>(uint(ld-lg)%32))
lh=3
li=eB+int32(uint32(lg)>>(uint(lh)%32))
eF=7
pl=int32(*_u8(a,uint32(aZ-eF)))
lj= *_i32(a,uint32(e+pl<<(uint(a0)%32)))
pm=int32(*_u8(a,uint32(aZ-8)))
eG= *_i32(a,uint32(e+pm<<(uint(a0)%32)))
lk=eG+lj
eH=int32(uint32(lj)>>(uint(eG)%32))|int32(uint32(lc)>>(uint(lk)%32))|eG
ll=lk+le&eF
lm=ll&lf
*_i32(a,uint32(li))=int32(uint32(eH)>>(uint(ld-lm)%32))
ln=ll&eF
lo=li+int32(uint32(lm)>>(uint(lh)%32))
lp=4
lq=eC-lp
if uint32(lp)<uint32(lq){eB=lo
la=eH
lb=ln
eC=lq
goto bq
}
w=lo
G=eH
H=ln
goto c
N:if b&-2147483647!=1{goto br
}
kE=b-1
o9=int32(*_u8(a,uint32(h+kE)))
ea= *_i32(a,uint32(e+o9<<2))
kF=ea& -256
kG=ea&255
*_i32(a,uint32(n))=int32(uint32(kF)>>(uint(32-kG)%32))
am=kE
eb=kF
ec=ea&7
aV=n+int32(uint32(kG)>>3)
bs:if am&3!=0{goto bt
}
eg=aV
eh=am
ei=eb
ej=ec
bu:if eh<=0{w=eg
G=ei
H=ej
goto c
}
ek=eg
kL=ei
kM=ej
el=eh+4
bv:aW=h+el
pc=int32(*_u8(a,uint32(aW-5)))
aX=2
em= *_i32(a,uint32(e+pc<<(uint(aX)%32)))
pd=int32(*_u8(a,uint32(aW-6)))
en= *_i32(a,uint32(e+pd<<(uint(aX)%32)))
kN= -256
kO=int32(uint32(int32(uint32(kL)>>(uint(em)%32))|em)>>(uint(en)%32))|en&kN
kP=32
kQ=en+(kM+em)
kR=255
kS=kQ&kR
*_i32(a,uint32(ek))=int32(uint32(kO)>>(uint(kP-kS)%32))
kT=3
kU=ek+int32(uint32(kS)>>(uint(kT)%32))
eo=7
pe=int32(*_u8(a,uint32(aW-eo)))
kV= *_i32(a,uint32(e+pe<<(uint(aX)%32)))
pf=int32(*_u8(a,uint32(aW-8)))
ep= *_i32(a,uint32(e+pf<<(uint(aX)%32)))
kW=ep+kV
eq=int32(uint32(kV)>>(uint(ep)%32))|ep&kN|int32(uint32(kO)>>(uint(kW)%32))
kX=kW+kQ&eo
kY=kX&kR
*_i32(a,uint32(kU))=int32(uint32(eq)>>(uint(kP-kY)%32))
kZ=kX&eo
k0=kU+int32(uint32(kY)>>(uint(kT)%32))
k1=4
k2=el-k1
if uint32(k1)<uint32(k2){ek=k0
kL=eq
kM=kZ
el=k2
goto bv
}
w=k0
G=eq
H=kZ
goto c
br:am=b
eb=0
ec=F
aV=n
goto bs
bt:pa=int32(*_u8(a,uint32(h+am-1)))
ed=2
ee= *_i32(a,uint32(e+pa<<(uint(ed)%32)))
kH=am-ed
pb=int32(*_u8(a,uint32(h+kH)))
ef= *_i32(a,uint32(e+pb<<(uint(ed)%32)))
kI=int32(uint32(int32(uint32(eb)>>(uint(ee)%32))|ee)>>(uint(ef)%32))|ef&-256
kJ=ef+(ec+ee)
kK=kJ&255
*_i32(a,uint32(aV))=int32(uint32(kI)>>(uint(32-kK)%32))
eg=aV+int32(uint32(kK)>>3)
eh=kH
ei=kI
ej=kJ&7
goto bu
bm:an=b
es=0
et=F
aY=n
goto bn
bo:ph=int32(*_u8(a,uint32(h+an-1)))
eu=2
ev= *_i32(a,uint32(e+ph<<(uint(eu)%32)))
k6=an-eu
pi=int32(*_u8(a,uint32(h+k6)))
ew= *_i32(a,uint32(e+pi<<(uint(eu)%32)))
k7=int32(uint32(int32(uint32(es)>>(uint(ev)%32))|ev)>>(uint(ew)%32))|ew
k8=ew+(et+ev)
k9=k8&255
*_i32(a,uint32(aY))=int32(uint32(k7)>>(uint(32-k9)%32))
ex=aY+int32(uint32(k9)>>3)
ey=k6
ez=k7
eA=k8&7
goto bp
O:aq=b
eQ=0
eR=F
a1=n
goto S
P:eI=b
ls=lr
lt=F
lu=ao&2147483646
bw:lv=eI+h
ap=2
pn=int32(*_u8(a,uint32(lv-ap)))
eJ= *_i32(a,uint32(e+pn<<(uint(ap)%32)))
po=int32(*_u8(a,uint32(lv-1)))
eK= *_i32(a,uint32(e+po<<(uint(ap)%32)))
eL=eJ+(eK+lt)
lw= -256
eM=eJ&lw|int32(uint32(eK&lw|int32(uint32(ls)>>(uint(eK)%32)))>>(uint(eJ)%32))
lx=eI-ap
ly=lu-ap
if ly!=0{eI=lx
ls=eM
lt=eL
lu=ly
goto bw
}
if ao&1==0{eO=eM
eP=eL
goto R
}
lz=lx
lA=eM
lB=eL
goto Q
T:lD=h+aq
pr=int32(*_u8(a,uint32(lD-1)))
a2=2
eS= *_i32(a,uint32(e+pr<<(uint(a2)%32)))
ps=int32(*_u8(a,uint32(lD-a2)))
eT= *_i32(a,uint32(e+ps<<(uint(a2)%32)))
lE=3
lF=aq-lE
pt=int32(*_u8(a,uint32(h+lF)))
eU= *_i32(a,uint32(e+pt<<(uint(a2)%32)))
lG=int32(uint32(int32(uint32(int32(uint32(eQ)>>(uint(eS)%32))|eS)>>(uint(eT)%32))|eT)>>(uint(eU)%32))|eU
lH=eU+(eT+(eR+eS))
lI=lH&255
*_i32(a,uint32(a1))=int32(uint32(lG)>>(uint(32-lI)%32))
eV=a1+int32(uint32(lI)>>(uint(lE)%32))
eW=lF
eX=lG
eY=lH&7
goto U
W:e8=r
goto X
Y:return P
Z:if o&-2147483647!=1{goto bx
}
l7=o-1
pA=int32(*_u8(a,uint32(i+l7)))
fb= *_i32(a,uint32(f+pA<<2))
l8=fb& -256
l9=fb&255
*_i32(a,uint32(j))=int32(uint32(l8)>>(uint(32-l9)%32))
ma=j+int32(uint32(l9)>>3)
if uint32(s)<uint32(ma){goto by
}
mb=ma
bz:ar=l7
fc=l8
fd=fb&7
a4=mb
bA:if ar&3!=0{goto bB
}
fh=a4
fi=ar
fj=fc
fk=fd
bC:if fi<=0{x=fh
J=fj
K=fk
goto d
}
fl=fh
mi=fj
mj=fk
fm=fi+4
bD:a5=i+fm
pD=int32(*_u8(a,uint32(a5-5)))
mk=2
fn= *_i32(a,uint32(f+pD<<(uint(mk)%32)))
pE=int32(*_u8(a,uint32(a5-6)))
fo= *_i32(a,uint32(f+pE<<(uint(mk)%32)))
ml=int32(uint32(int32(uint32(mi)>>(uint(fn)%32))|fn)>>(uint(fo)%32))|fo&-256
mm=fo+(mj+fn)
mn=mm&255
*_i32(a,uint32(fl))=int32(uint32(ml)>>(uint(32-mn)%32))
mo=fl+int32(uint32(mn)>>3)
if uint32(s)<uint32(mo){goto bE
}
fp=mo
bF:mp=7
pF=int32(*_u8(a,uint32(a5-mp)))
mq=2
mr= *_i32(a,uint32(f+pF<<(uint(mq)%32)))
pG=int32(*_u8(a,uint32(a5-8)))
fq= *_i32(a,uint32(f+pG<<(uint(mq)%32)))
ms=fq+mr
fr=int32(uint32(mr)>>(uint(fq)%32))|fq&-256|int32(uint32(ml)>>(uint(ms)%32))
mt=ms+mm&mp
mu=mt&255
*_i32(a,uint32(fp))=int32(uint32(fr)>>(uint(32-mu)%32))
mv=fp+int32(uint32(mu)>>3)
if uint32(s)<uint32(mv){goto bG
}
fs=mv
bH:mw=mt&7
mx=4
my=fm-mx
if uint32(mx)<uint32(my){fl=fs
mi=fr
mj=mw
fm=my
goto bD
}
x=fs
J=fr
K=mw
goto d
bx:ar=o
fc=0
fd=I
a4=j
goto bA
by:mb=s
goto bz
bB:pB=int32(*_u8(a,uint32(i+ar-1)))
fe=2
ff= *_i32(a,uint32(f+pB<<(uint(fe)%32)))
mc=ar-fe
pC=int32(*_u8(a,uint32(i+mc)))
fg= *_i32(a,uint32(f+pC<<(uint(fe)%32)))
md=int32(uint32(int32(uint32(fc)>>(uint(ff)%32))|ff)>>(uint(fg)%32))|fg&-256
me=fg+(fd+ff)
mf=me&255
*_i32(a,uint32(a4))=int32(uint32(md)>>(uint(32-mf)%32))
mg=a4+int32(uint32(mf)>>3)
if uint32(s)<uint32(mg){goto bI
}
mh=mg
bJ:fh=mh
fi=mc
fj=md
fk=me&7
goto bC
bI:mh=s
goto bJ
bE:fp=s
goto bF
bG:fs=s
goto bH
aa:if o&-2147483647!=1{goto bK
}
mY=o-1
pO=int32(*_u8(a,uint32(i+mY)))
fK= *_i32(a,uint32(f+pO<<2))
mZ=fK& -256
m0=fK&255
*_i32(a,uint32(j))=int32(uint32(mZ)>>(uint(32-m0)%32))
at=mY
fL=mZ
fM=fK&7
a9=j+int32(uint32(m0)>>3)
bL:if at&3!=0{goto bM
}
fQ=a9
fR=at
fS=fL
fT=fM
bN:if fR<=0{x=fQ
J=fS
K=fT
goto d
}
fU=fQ
m5=fS
m6=fT
fV=fR+4
bO:ba=i+fV
pR=int32(*_u8(a,uint32(ba-5)))
bb=2
fW= *_i32(a,uint32(f+pR<<(uint(bb)%32)))
pS=int32(*_u8(a,uint32(ba-6)))
fX= *_i32(a,uint32(f+pS<<(uint(bb)%32)))
m7=int32(uint32(int32(uint32(m5)>>(uint(fW)%32))|fW)>>(uint(fX)%32))|fX
m8=32
m9=fX+(m6+fW)
na=255
nb=m9&na
*_i32(a,uint32(fU))=int32(uint32(m7)>>(uint(m8-nb)%32))
nc=3
nd=fU+int32(uint32(nb)>>(uint(nc)%32))
fY=7
pT=int32(*_u8(a,uint32(ba-fY)))
ne= *_i32(a,uint32(f+pT<<(uint(bb)%32)))
pU=int32(*_u8(a,uint32(ba-8)))
fZ= *_i32(a,uint32(f+pU<<(uint(bb)%32)))
nf=fZ+ne
f0=int32(uint32(ne)>>(uint(fZ)%32))|int32(uint32(m7)>>(uint(nf)%32))|fZ
ng=nf+m9&fY
nh=ng&na
*_i32(a,uint32(nd))=int32(uint32(f0)>>(uint(m8-nh)%32))
ni=ng&fY
nj=nd+int32(uint32(nh)>>(uint(nc)%32))
nk=4
nl=fV-nk
if uint32(nk)<uint32(nl){fU=nj
m5=f0
m6=ni
fV=nl
goto bO
}
x=nj
J=f0
K=ni
goto d
ab:if o&-2147483647!=1{goto bP
}
mz=o-1
pH=int32(*_u8(a,uint32(i+mz)))
ft= *_i32(a,uint32(f+pH<<2))
mA=ft& -256
mB=ft&255
*_i32(a,uint32(j))=int32(uint32(mA)>>(uint(32-mB)%32))
as=mz
fu=mA
fv=ft&7
a6=j+int32(uint32(mB)>>3)
bQ:if as&3!=0{goto bR
}
fz=a6
fA=as
fB=fu
fC=fv
bS:if fA<=0{x=fz
J=fB
K=fC
goto d
}
fD=fz
mG=fB
mH=fC
fE=fA+4
bT:a7=i+fE
pK=int32(*_u8(a,uint32(a7-5)))
a8=2
fF= *_i32(a,uint32(f+pK<<(uint(a8)%32)))
pL=int32(*_u8(a,uint32(a7-6)))
fG= *_i32(a,uint32(f+pL<<(uint(a8)%32)))
mI= -256
mJ=int32(uint32(int32(uint32(mG)>>(uint(fF)%32))|fF)>>(uint(fG)%32))|fG&mI
mK=32
mL=fG+(mH+fF)
mM=255
mN=mL&mM
*_i32(a,uint32(fD))=int32(uint32(mJ)>>(uint(mK-mN)%32))
mO=3
mP=fD+int32(uint32(mN)>>(uint(mO)%32))
fH=7
pM=int32(*_u8(a,uint32(a7-fH)))
mQ= *_i32(a,uint32(f+pM<<(uint(a8)%32)))
pN=int32(*_u8(a,uint32(a7-8)))
fI= *_i32(a,uint32(f+pN<<(uint(a8)%32)))
mR=fI+mQ
fJ=int32(uint32(mQ)>>(uint(fI)%32))|fI&mI|int32(uint32(mJ)>>(uint(mR)%32))
mS=mR+mL&fH
mT=mS&mM
*_i32(a,uint32(mP))=int32(uint32(fJ)>>(uint(mK-mT)%32))
mU=mS&fH
mV=mP+int32(uint32(mT)>>(uint(mO)%32))
mW=4
mX=fE-mW
if uint32(mW)<uint32(mX){fD=mV
mG=fJ
mH=mU
fE=mX
goto bT
}
x=mV
J=fJ
K=mU
goto d
bP:as=o
fu=0
fv=I
a6=j
goto bQ
bR:pI=int32(*_u8(a,uint32(i+as-1)))
fw=2
fx= *_i32(a,uint32(f+pI<<(uint(fw)%32)))
mC=as-fw
pJ=int32(*_u8(a,uint32(i+mC)))
fy= *_i32(a,uint32(f+pJ<<(uint(fw)%32)))
mD=int32(uint32(int32(uint32(fu)>>(uint(fx)%32))|fx)>>(uint(fy)%32))|fy&-256
mE=fy+(fv+fx)
mF=mE&255
*_i32(a,uint32(a6))=int32(uint32(mD)>>(uint(32-mF)%32))
fz=a6+int32(uint32(mF)>>3)
fA=mC
fB=mD
fC=mE&7
goto bS
bK:at=o
fL=0
fM=I
a9=j
goto bL
bM:pP=int32(*_u8(a,uint32(i+at-1)))
fN=2
fO= *_i32(a,uint32(f+pP<<(uint(fN)%32)))
m1=at-fN
pQ=int32(*_u8(a,uint32(i+m1)))
fP= *_i32(a,uint32(f+pQ<<(uint(fN)%32)))
m2=int32(uint32(int32(uint32(fL)>>(uint(fO)%32))|fO)>>(uint(fP)%32))|fP
m3=fP+(fM+fO)
m4=m3&255
*_i32(a,uint32(a9))=int32(uint32(m2)>>(uint(32-m4)%32))
fQ=a9+int32(uint32(m4)>>3)
fR=m1
fS=m2
fT=m3&7
goto bN
ac:aw=o
f9=0
ga=I
bc=j
goto ag
ad:f1=o
nn=nm
no=I
np=au&2147483646
bU:nq=f1+i
av=2
pV=int32(*_u8(a,uint32(nq-av)))
f2= *_i32(a,uint32(f+pV<<(uint(av)%32)))
pW=int32(*_u8(a,uint32(nq-1)))
f3= *_i32(a,uint32(f+pW<<(uint(av)%32)))
f4=f2+(f3+no)
nr= -256
f5=f2&nr|int32(uint32(f3&nr|int32(uint32(nn)>>(uint(f3)%32)))>>(uint(f2)%32))
ns=f1-av
nt=np-av
if nt!=0{f1=ns
nn=f5
no=f4
np=nt
goto bU
}
if au&1==0{f7=f5
f8=f4
goto af
}
nu=ns
nv=f5
nw=f4
goto ae
ah:ny=i+aw
pZ=int32(*_u8(a,uint32(ny-1)))
bd=2
gb= *_i32(a,uint32(f+pZ<<(uint(bd)%32)))
p0=int32(*_u8(a,uint32(ny-bd)))
gc= *_i32(a,uint32(f+p0<<(uint(bd)%32)))
nz=3
nA=aw-nz
p1=int32(*_u8(a,uint32(i+nA)))
gd= *_i32(a,uint32(f+p1<<(uint(bd)%32)))
nB=int32(uint32(int32(uint32(int32(uint32(f9)>>(uint(gb)%32))|gb)>>(uint(gc)%32))|gc)>>(uint(gd)%32))|gd
nC=gd+(gc+(ga+gb))
nD=nC&255
*_i32(a,uint32(bc))=int32(uint32(nB)>>(uint(32-nD)%32))
ge=bc+int32(uint32(nD)>>(uint(nz)%32))
gf=nA
gg=nB
gh=nC&7
goto ai
ak:gs=s
goto al
am:return X
}
func Fn15069(m*base.Module,l0 int32){a:=m.M
var i,j,k,c,d,l,n,o,p,e,q,b,r,f,s,t int32
var u,g,v,w,x,h,y,z,A,B,C,D,E,F,G,H int32
var I int32
_=H
i=m.G0
j=m.G4
if i-j<65536{goto f
}
k=m.G0
c=k-16
m.G0=c
if l0==0{goto b
}
d= *_i32(a,uint32(l0))
l=int32(*_u8(a,uint32(l0)+uint32(_consts[146])))
if l!=0{goto g
}
e=0
*_i32(a,uint32(l0)+uint32(_consts[148]))=e
q=int32(*_u8(a,uint32(l0)+uint32(_consts[149])))
if q==e{goto c
}
b= *_i32(a,uint32(l0)+uint32(_consts[150]))
if b==0{goto c
}
r= *_i32(a,uint32(b))
if r!=l0+5012{goto c
}
f= *_i32(a,uint32(b)+3148)
if f!=0{goto h
}
i:g= *_i32(a,uint32(b)+3152)
if g!=0{goto j
}
k:h= *_i32(a,uint32(b)+3156)
if h!=0{goto l
}
d:B= *_i32(a,uint32(l0)+uint32(_consts[151]))
C= *_i32(a,uint32(l0)+uint32(_consts[150]))
D= *_i32(a,uint32(l0)+uint32(_consts[152]))
m.T0[D].(func(*base.Module,int32,int32))(m,B,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c:Fn38023(m,l0)
a=m.M
e:F= *(*int32)(unsafe.Add(a,_consts[147]))
if d==F{goto b
}
G= *(*int32)(unsafe.Add(a,_consts[153]))
if d==G{goto b
}
H=Fn37923(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:m.G0=c+16
return
f:base.Wasm_trap_unreachable()
for{}
g:Fn15066(m,c+12,l0,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(c)+12)
if o==0{goto e
}
Fn15066(m,0,l0,1)
a=m.M
p=m.ExcPending
if p==0{goto e
}
a:return
h:s= *_i32(a,uint32(l0)+uint32(_consts[151]))
t= *_i32(a,uint32(l0)+uint32(_consts[152]))
m.T0[t].(func(*base.Module,int32,int32))(m,s,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto i
j:v= *_i32(a,uint32(l0)+uint32(_consts[151]))
w= *_i32(a,uint32(l0)+uint32(_consts[152]))
m.T0[w].(func(*base.Module,int32,int32))(m,v,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto k
l:y= *_i32(a,uint32(l0)+uint32(_consts[151]))
z= *_i32(a,uint32(l0)+uint32(_consts[152]))
m.T0[z].(func(*base.Module,int32,int32))(m,y,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto d
goto d
}
func Fn15204(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,U,f,D,E,g,j,o,p,V,W,X,F,Y,u,Z int32
var G,aa,ab,H,ac,I,ad,v,k,J,b,K,w,ae,e,q int32
var r,af,c,L,x,d,y,N,O,h,l,s,t,ag,ah,ai int32
var P,aj,z,ak,Q,al,am,R,an,S,ao,A,n,T,ap,B int32
var i int32
C=0
U=m.G0
f=U-16
m.G0=f
D=(C-l2&1)&58
E=int32(*_i8(a,uint32(l0)))
if E<C{goto o
}
J=E&255
if D==J{i=l0
goto d
}
*_i32(a,uint32(f)+12)=1
b=J
p:K=2
w=int32(uint32(l2)>>(uint(K)%32))&1
if l2&K!=0{goto q
}
if w==0{goto r
}
switch b-47{case 0,15:goto e
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto s
default:}
if b==32{goto e
}
s:if b<=255{goto t
}
r=1
af=Fn15188(m,b,24055140)
a=m.M
if af!=0{c=r
goto a
}
if b==12295{c=r
goto a
}
if uint32(b-19968)<20902{c=r
goto a
}
if uint32(b-12321)<9{c=r
goto a
}
e:c=0
a:L=c
u:if L==0{i=l0
goto d
}
v:x= *_i32(a,uint32(f)+12)
if uint32(l1)<uint32(x){goto j
}
d=l0+x
y=l1-x
w:N=int32(*_i8(a,uint32(d)))
if 0<=N{goto x
}
*_i32(a,uint32(f)+12)=4
h=f+12
if d==0{goto k
}
if h==0{goto k
}
l=int32(*_i8(a,uint32(d)))
s=l&255
t= *_i32(a,uint32(h))
if 0<=l{goto y
}
if t<2{goto b
}
ag=int32(*_i8(a,uint32(d)+1))
if-65<ag{goto b
}
if uint32(l)<=4294967263{goto z
}
if t==2{goto b
}
ai=int32(*_i8(a,uint32(d)+2))
if-65<ai{goto b
}
if uint32(l)<=4294967279{goto A
}
if uint32(t)<4{goto b
}
al=int32(*_i8(a,uint32(d)+3))
if-65<al{goto b
}
*_i32(a,uint32(h))=4
am=int32(*_u8(a,uint32(d)+1))
R=s<<18&1835008|am&63<<12
if uint32(R-1114112)<4293918720{goto b
}
an=int32(*_u8(a,uint32(d)+3))
S=63
ao=int32(*_u8(a,uint32(d)+2))
n=an&S|ao&S<<6|R
f:if n<0{i=d
goto d
}
T=n
B:ap=Fn15205(m,T,w)
a=m.M
if ap==0{i=d
goto d
}
B= *_i32(a,uint32(f)+12)
if uint32(y)<uint32(B){goto j
}
d=d+B
y=y-B
goto w
d:m.G0=f+16
return i
o: *_i32(a,uint32(f)+12)=4
g=f+12
if l0==0{goto l
}
if g==0{goto l
}
j=int32(*_i8(a,uint32(l0)))
o=j&255
p= *_i32(a,uint32(g))
if 0<=j{goto C
}
if p<2{goto c
}
V=int32(*_i8(a,uint32(l0)+1))
if-65<V{goto c
}
if uint32(j)<=4294967263{goto D
}
if p==2{goto c
}
X=int32(*_i8(a,uint32(l0)+2))
if-65<X{goto c
}
if uint32(j)<=4294967279{goto E
}
if uint32(p)<4{goto c
}
aa=int32(*_i8(a,uint32(l0)+3))
if-65<aa{goto c
}
*_i32(a,uint32(g))=4
ab=int32(*_u8(a,uint32(l0)+1))
H=o<<18&1835008|ab&63<<12
if uint32(H-1114112)<4293918720{goto c
}
ac=int32(*_u8(a,uint32(l0)+3))
I=63
ad=int32(*_u8(a,uint32(l0)+2))
k=ac&I|ad&I<<6|H
g:if 0<=k{b=k
goto p
}
i=l0
goto d
h:k=v
goto g
m:v= -1
goto h
c: *_i32(a,uint32(g))=0
goto m
l:if g==0{goto m
}
goto c
C:if p<=0{goto c
}
*_i32(a,uint32(g))=1
k=o
goto g
D:if uint32(j)<4294967234{goto c
}
*_i32(a,uint32(g))=2
W=int32(*_u8(a,uint32(l0)+1))
k=o<<6&1984|W&63
goto g
E: *_i32(a,uint32(g))=3
F=o<<12&61440
Y=int32(*_u8(a,uint32(l0)+1))
u=F|Y&63<<6
if uint32(u)<2048{goto c
}
Z=int32(*_u8(a,uint32(l0)+2))
G=u|Z&63
if uint32(u)<55296{v=G
goto h
}
if uint32(F)<57344{goto c
}
v=G
goto h
q:ae=Fn15205(m,b,w)
a=m.M
if ae!=0{goto v
}
i=l0
goto d
r:switch b-47{case 0,15:goto e
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto F
default:}
if b==32{goto e
}
F:e=1
if uint32(b&-33-65)<26{c=e
goto a
}
if b==58{c=e
goto a
}
if b==95{c=e
goto a
}
if uint32(b-65536)<917504{c=e
goto a
}
if uint32(b-65008)<526{c=e
goto a
}
if uint32(b-63744)<1232{c=e
goto a
}
if uint32(b-12289)<43007{c=e
goto a
}
if uint32(b-11264)<1008{c=e
goto a
}
if uint32(b-8304)<288{c=e
goto a
}
if b&-2==8204{c=e
goto a
}
if uint32(b-895)<7297{c=e
goto a
}
if uint32(b-880)<14{c=e
goto a
}
if uint32(b-248)<520{c=e
goto a
}
if uint32(b-192)<23{c=e
goto a
}
if 31<=uint32(b-216){goto e
}
c=e
goto a
t:q=1
if uint32(b-192)<23{c=q
goto a
}
if uint32(b&-33-65)<26{c=q
goto a
}
if 247<b{c=q
goto a
}
if uint32(b-216)<31{c=q
goto a
}
L=base.B2i32(b==95)|base.B2i32(b==58)
goto u
j:i=0
goto d
x:O=N&255
if D==O{i=d
goto d
}
*_i32(a,uint32(f)+12)=1
T=O
goto B
i:n=A
goto f
n:A= -1
goto i
b: *_i32(a,uint32(h))=0
goto n
k:if h==0{goto n
}
goto b
y:if t<=0{goto b
}
*_i32(a,uint32(h))=1
n=s
goto f
z:if uint32(l)<4294967234{goto b
}
*_i32(a,uint32(h))=2
ah=int32(*_u8(a,uint32(d)+1))
n=s<<6&1984|ah&63
goto f
A: *_i32(a,uint32(h))=3
P=s<<12&61440
aj=int32(*_u8(a,uint32(d)+1))
z=P|aj&63<<6
if uint32(z)<2048{goto b
}
ak=int32(*_u8(a,uint32(d)+2))
Q=z|ak&63
if uint32(z)<55296{A=Q
goto i
}
if uint32(P)<57344{goto b
}
A=Q
goto i
}
func Fn15343(m*base.Module,l0 int32){a:=m.M
var b,c int32
if l0==0{return
}
*_i32(a,uint32(l0)+124)=0
*_i32(a,uint32(l0)+120)=10351
*_i32(a,uint32(l0)+116)=10352
*_i32(a,uint32(l0)+60)=10334
*_i32(a,uint32(l0)+56)=10333
*_i32(a,uint32(l0)+108)= -554844497
*_i32(a,uint32(l0)+104)=10341
*_i32(a,uint32(l0))=10319
*_i32(a,uint32(l0)+96)=10339
*_i32(a,uint32(l0)+20)=10324
*_i32(a,uint32(l0)+16)=10323
*_i32(a,uint32(l0)+12)=10322
*_i32(a,uint32(l0)+8)=10321
*_i32(a,uint32(l0)+4)=10320
*_i32(a,uint32(l0)+36)=10328
*_i32(a,uint32(l0)+32)=10327
*_i32(a,uint32(l0)+24)=10325
*_i32(a,uint32(l0)+100)=10340
b=10336
*_i32(a,uint32(l0)+68)=b
*_i32(a,uint32(l0)+64)=10335
*_i32(a,uint32(l0)+52)=10332
*_i32(a,uint32(l0)+48)=10331
*_i32(a,uint32(l0)+44)=10330
*_i32(a,uint32(l0)+40)=10329
*_i32(a,uint32(l0)+28)=10326
c=10317
*_i32(a,uint32(l0)+92)=c
*_i32(a,uint32(l0)+88)=c
*_i32(a,uint32(l0)+84)=10316
*_i32(a,uint32(l0)+80)=10338
*_i32(a,uint32(l0)+76)=10337
*_i32(a,uint32(l0)+72)=b
return
}
func Fn15542(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,n int64
var c,o,p,h,q,i,b,r,s,t,u,v,w,x,y,d int32
var j,z,A,e,B,C,k,D,l,E,f,F,G int32
_,_,_,_=s,w,z,G
if l2&8==0{goto b
}
g=Fn14067(m,l1,0,1)
a=m.M
c=Fn14065(m,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c== -1{goto e
}
b=Fn15026(m,c,9137603)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto f
}
if b!=0{goto g
}
d=0
h:if d==0{goto d
}
if g<0{goto d
}
n=Fn14067(m,l1,g,0)
a=m.M
if 0<=n{goto i
}
d:j=0
*_i32(a,uint32(l0)+24)=base.B2i32(d==j)
*_i32(a,uint32(l0)+8)=10370
*_i32(a,uint32(l0)+4)=10371
*_i32(a,uint32(l0))=b
return j
b:e=Fn14065(m,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if e== -1{goto j
}
E= *(*int32)(unsafe.Add(a,_consts[155]))
f=m.T0[E].(func(*base.Module,int32)int32)(m,4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if f==0{goto k
}
*_i32(a,uint32(l0)+8)=10372
*_i32(a,uint32(l0)+4)=10373
*_i32(a,uint32(l0))=f
*_i32(a,uint32(f))=e
return 0
a:return 0
e:p= *(*int32)(unsafe.Add(a,_consts[51]))
h=p-2
if uint32(h)<=73{goto l
}
i=1500
m:return i
l:q=int32(*_u16(a,uint32(h<<1)+uint32(_consts[154])))
i=q
goto m
f:s=Fn14042(m,c)
a=m.M
goto b
i:z=Fn15025(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
g:t= *_i32(a,uint32(b)+16)
if t!=7247{goto c
}
u= *_i32(a,uint32(b)+52)
if u!=0{goto c
}
v= *_i32(a,uint32(b))
if v!=0{goto c
}
w=Fn15031(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c:y= *_i32(a,uint32(b)+44)
d=base.B2i32(y==1)
goto h
j:C= *(*int32)(unsafe.Add(a,_consts[51]))
k=C-2
if uint32(k)<=73{goto n
}
l=1500
o:return l
n:D=int32(*_u16(a,uint32(k<<1)+uint32(_consts[154])))
l=D
goto o
k:G=Fn14042(m,e)
a=m.M
return 2
}
func Fn15572(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,l,b,n,d,e,f,o,p,g,q,r,s,h,c int32
var t,i,u,v,w,x int32
_=u
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
b=l-1040
m.G0=b
if l0==0{goto a
}
if l1==0{goto a
}
n= *_i32(a,uint32(l0)+28)
if n!=0{goto a
}
d=Fn37997(m,l1)
a=m.M
if 2147483647<=uint32(d){goto d
}
if l2!=0{goto e
}
c=Fn15537(m,l1,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if c==0{goto f
}
i=Fn37997(m,c)
a=m.M
if 2147483647<=uint32(i){goto g
}
u=Fn15539(m,l0,i,c)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[w].(func(*base.Module,int32))(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
a:m.G0=b+1040
return
c:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l0)+28)=114
goto a
e:if d==0{goto a
}
e=l1
f=d
h: *_i32(a,uint32(b)+12)=1024
*_i32(a,uint32(b)+8)=f
o=m.T0[l2].(func(*base.Module,int32,int32,int32,int32)int32)(m,b+16,b+12,e,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o<0{goto i
}
g= *_i32(a,uint32(b)+8)
q= *_i32(a,uint32(b)+12)
r=Fn15539(m,l0,q,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r<0{goto a
}
h=f-g
if h!=0{e=e+g
f=h
goto h
}
goto a
b:return
i: *_i32(a,uint32(l0)+28)=2
goto a
f: *_i32(a,uint32(l0)+28)=2
goto a
g: *_i32(a,uint32(l0)+28)=114
goto a
}
func Fn15574(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,i,g,j,k,l,n,o,h,p,q,r,s,z,A,f int32
var c,t,u,B,C,D,E,v,F,G,d,H,I,J,w,K int32
var L,e,N,O,P,x,Q,R,b,S,T int32
_,_,_,_,_,_,_,_,_=z,B,D,F,H,K,N,Q,S
if l0==0{goto c
}
y= *_i32(a,uint32(l0)+28)
if y!=0{goto c
}
if l1==0{goto d
}
i=int32(*_u8(a,uint32(l1)))
if i==0{goto d
}
g=l1
j=i
g:if 34==j{goto h
}
k=g+1
l=int32(*_u8(a,uint32(k)))
if l!=0{g=k
j=l
goto g
}
d:n=0
i:if n!=0{goto j
}
e=9599225
N=Fn15539(m,l0,1,e)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if l1==0{b=e
goto a
}
P= *_i32(a,uint32(l0)+28)
if P!=0{b=e
goto a
}
x=Fn37997(m,l1)
a=m.M
if x<=0{b=e
goto a
}
Q=Fn15539(m,l0,x,l1)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
b=e
a:S=Fn15539(m,l0,1,b)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
c:return
h:n=g
goto i
j:if l1==0{goto e
}
o=int32(*_u8(a,uint32(l1)))
if o==0{goto e
}
h=l1
p=o
k:if 39==p{goto l
}
q=h+1
r=int32(*_u8(a,uint32(q)))
if r!=0{h=q
p=r
goto k
}
e:s=0
m:if s!=0{goto n
}
d=9582284
H=Fn15539(m,l0,1,d)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if l1==0{b=d
goto a
}
J= *_i32(a,uint32(l0)+28)
if J!=0{b=d
goto a
}
w=Fn37997(m,l1)
a=m.M
if w<=0{b=d
goto a
}
K=Fn15539(m,l0,w,l1)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
b=d
goto a
l:s=h
goto m
n:z=Fn15539(m,l0,1,9599225)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
f=l1
o:c=0
p:t=f+c
u=int32(*_u8(a,uint32(t)))
if u!=0{goto q
}
v=9599225
if c==0{b=v
goto a
}
F=Fn15539(m,l0,c,f)
a=m.M
G=m.ExcPending
if G==0{b=v
goto a
}
b:return
q:if u!=34{c=c+1
goto p
}
if c!=0{goto r
}
f:D=Fn15539(m,l0,6,9359053)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
f=t+1
goto o
r:B=Fn15539(m,l0,c,f)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto f
goto f
}
func Fn15592(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,n,o,p,c,d,q,e,r,s,t,u,g,v,w,k int32
var h,l,x,f,y,z,A,B,i,b,C int32
j=0
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
if l1==0{goto e
}
if l0!=0{goto f
}
d=Fn37997(m,l1)
a=m.M
if d<0{i=j
goto c
}
q= *(*int32)(unsafe.Add(a,_consts[155]))
e=m.T0[q].(func(*base.Module,int32)int32)(m,d+1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if e==0{i=j
goto c
}
if d!=0{goto g
}
h:s=0
*_u8(a,uint32(d+e))=uint8(s)
b=e
a:C=m.G0
m.G0=C+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:b=l0
goto a
c:b=i
goto a
i:if c<0{goto j
}
g=Fn37997(m,l0)
a=m.M
if c^2147483647<g{goto k
}
k=0
if k<g{goto l
}
h=k
m:l=h+c
x= *(*int32)(unsafe.Add(a,_consts[157]))
f=m.T0[x].(func(*base.Module,int32,int32)int32)(m,l0,l+1)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if f==0{goto n
}
if c!=0{goto o
}
p:B=0
*_u8(a,uint32(f+l))=uint8(B)
i=f
goto c
f:c=Fn37997(m,l1)
a=m.M
if c!=0{goto i
}
b=l0
goto a
b:return 0
g:base.MemoryCopy(m,e,l1,d)
goto h
j:t= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=0
goto a
k:v= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[v].(func(*base.Module,int32))(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=0
goto a
l:h=g
goto m
n:z= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[z].(func(*base.Module,int32))(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
b=0
goto a
o:base.MemoryCopy(m,f+h,l1,c)
goto p
}
func Fn15683(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var u,b,v,o,g,j,d,w,k,x,p,y,z,q,r,h int32
var A,s,B,t,i,e,f,l,C,D,E,n,F,G,H,c int32
var I,J int32
u=m.G0
b=u-112
m.G0=b
Fn15344(m)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if l0==0{goto c
}
if l2==0{goto c
}
base.MemoryFill(m,b+16,int32(0),int32(96))
*_i32(a,uint32(b)+20)=l0
if l4!=0{goto g
}
o=9370927
h: *_i32(a,uint32(b)+12)=o
*_i32(a,uint32(b)+28)=0
if l3!=0{goto i
}
g=32
j:j= *(*int32)(unsafe.Add(a,_consts[158]))
if j==0{goto d
}
d=Fn37997(m,j)
a=m.M
if uint32(d-61)<4294967236{goto d
}
*_i32(a,uint32(b)+104)=d
w=base.I32_div_u_s(int32(60),d&255)
*_i32(a,uint32(b)+100)=w
k=0
k:if d!=0{goto l
}
m:p=k+1
y= *_i32(a,uint32(b)+100)
if p<y{k=p
goto k
}
d:if g&1!=0{goto n
}
o:z= *(*int32)(unsafe.Add(a,_consts[159]))
if z!=0{goto p
}
q=g
q: *_i32(a,uint32(b)+24)=q
if l1==0{goto r
}
r= *_i32(a,uint32(l1)+12)
if r!=0{goto s
}
t:B= *_i32(a,uint32(l1)+44)
t=B
u:i=t
v:if i==0{goto e
}
e= *_i32(a,uint32(i)+56)
f= *_i32(a,uint32(i)+52)
if e|f==0{c= -1
goto a
}
if f!=0{goto w
}
x:if e!=0{goto y
}
f:c=0
a:if c<=0{goto e
}
Fn15670(m,b+12,l2)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
c:m.G0=b+112
return
b:return
g:o=l4
goto h
i:g=33
goto j
l:x= *_i32(a,uint32(b)+104)
base.MemoryCopy(m,b+36+x*k,j,d)
goto m
n: *_i32(a,uint32(b)+32)=1
goto o
p:q=g|4
goto q
e:Fn15671(m,b+12,l2)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto c
r:i=0
goto v
s:h=r
z:A= *_i32(a,uint32(h)+4)
if A==14{t=h
goto u
}
s= *_i32(a,uint32(h)+24)
if s!=0{h=s
goto z
}
goto t
w:l=1
C=Fn15581(m,f,9251038)
a=m.M
if C!=0{c=l
goto a
}
D=Fn15581(m,f,9251003)
a=m.M
if D!=0{c=l
goto a
}
E=Fn15581(m,f,9251148)
a=m.M
if E!=0{c=l
goto a
}
goto x
y:n=1
F=Fn15581(m,e,8997261)
a=m.M
if F!=0{c=n
goto a
}
G=Fn15581(m,e,8997070)
a=m.M
if G!=0{c=n
goto a
}
H=Fn15581(m,e,8997370)
a=m.M
if H!=0{c=n
goto a
}
goto f
goto f
}
func Fn15732(m*base.Module,l0 int32)int32{a:=m.M
var d,n,o,e,f,r,g,s,t,u,b,j,v,w,h,p int32
var x,y,z,q,A,k,l,B,C,i,D,E,F,G,H,I int32
var c int32
d=0
if l0==d{c=d
goto a
}
n= *_i32(a,uint32(l0)+64)
if n==0{c=d
goto a
}
o= *_i32(a,uint32(l0)+68)
if o!=0{goto f
}
e=n
g:f= *_i32(a,uint32(e)+4)
if 18<uint32(f){c=d
goto a
}
if int32(1)<<(uint(f)%32)&408==0{goto h
}
I= *_i32(a,uint32(e)+40)
c=I
a:return c
f:e=o
goto g
h:if f!=2{goto i
}
g= *_i32(a,uint32(e)+12)
if g==0{goto c
}
s= *_i32(a,uint32(g)+4)
if s!=3{goto c
}
t= *_i32(a,uint32(g)+24)
if t!=0{goto c
}
u= *_i32(a,uint32(g)+40)
return u
i:if f!=18{c=d
goto a
}
r= *_i32(a,uint32(e)+8)
return r
c:b= *_i32(a,uint32(l0)+84)
if b==0{goto j
}
if b==0{goto d
}
w=int32(*_u8(a,uint32(b)+20))
if w&7!=0{goto d
}
h= *_i32(a,uint32(b)+4)
if h==0{goto d
}
p=0
*_i32(a,uint32(b)+8)=p
x= *_i32(a,uint32(b))
*_i32(a,uint32(b))=h
y= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=y+(x-h)
*_u8(a,uint32(h))=uint8(p)
d:z= *_i32(a,uint32(l0)+84)
q=z
k:Fn15369(m,q,e)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
k= *_i32(a,uint32(l0)+84)
l=0
if k==l{i=l
goto e
}
B=int32(*_u8(a,uint32(k)+20))
if B&3!=0{i=l
goto e
}
C= *_i32(a,uint32(k))
i=C
e:if i!=0{c=i
goto a
}
Fn15697(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E= *_i32(a,uint32(l0)+84)
Fn15073(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
G=Fn15070(m,50)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i32(a,uint32(l0)+84)=G
return 0
j:j=Fn15070(m,50)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(l0)+84)=j
if j!=0{q=j
goto k
}
c=d
goto a
b:return 0
}
func Fn15985(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,q,r,f,g,s,t,b,h,i,j,k,l,u,v,w int32
var x,y,z,e,A,B,n,d,C,D,E,c,F,o,G int32
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
if l0==0{goto a
}
f= *_i32(a,uint32(l0)+8)
if f==0{goto c
}
g= *_i32(a,uint32(f)+68)
if g==0{goto c
}
s= *_i32(a,uint32(l0)+16)
m.T0[g].(func(*base.Module,int32,int32,int32))(m,s,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
c:b= *_i32(a,uint32(l0)+148)
if b==0{goto a
}
h= *_i32(a,uint32(b)+96)
if h<0{goto a
}
i= *_i32(a,uint32(b)+176)
if base.B2i32(i!= -1)&base.B2i32(i<=h)!=0{goto a
}
j= *_i32(a,uint32(b)+108)
k= *_i32(a,uint32(j)+32)
if k&32!=0{goto g
}
h:l=3
u=Fn15959(m,b,l,l1,l2,l)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u!= -1{goto a
}
w=Fn15578(m,9716496)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y=Fn15592(m,w,9551394)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
e=Fn15592(m,y,9822789)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(b))
switch B-1{case 0:goto i
case 1:n=1818
goto d
default:}
j:if e!=0{goto k
}
e: *_i32(a,uint32(b)+52)= -1
c= *_i32(a,uint32(b)+40)
if c==0{goto a
}
*_i32(a,uint32(c)+212)=2
F= *_i32(a,uint32(c)+84)
if F!=0{goto a
}
o=111
*_i32(a,uint32(c)+388)=o
*_i32(a,uint32(c)+84)=o
*_i32(a,uint32(c)+12)=0
a:G=m.G0
m.G0=G+32
return
f:base.Wasm_trap_unreachable()
for{}
b:return
g: *_i32(a,uint32(j)+32)=k& -33
goto h
d:d=0
Fn15894(m,b,2,n,d,d,e,8724768,d,d,d)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto j
i:n=3069
goto d
k:D= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[D].(func(*base.Module,int32))(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto e
goto e
}
func Fn15986(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,q,r,f,g,s,t,b,h,i,j,k,l,u,v,w int32
var x,y,z,e,A,B,n,d,C,D,E,c,F,o,G int32
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
if l0==0{goto a
}
f= *_i32(a,uint32(l0)+8)
if f==0{goto c
}
g= *_i32(a,uint32(f)+72)
if g==0{goto c
}
s= *_i32(a,uint32(l0)+16)
m.T0[g].(func(*base.Module,int32,int32,int32))(m,s,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
c:b= *_i32(a,uint32(l0)+148)
if b==0{goto a
}
h= *_i32(a,uint32(b)+96)
if h<0{goto a
}
i= *_i32(a,uint32(b)+176)
if base.B2i32(i!= -1)&base.B2i32(i<=h)!=0{goto a
}
j= *_i32(a,uint32(b)+108)
k= *_i32(a,uint32(j)+32)
if k&32!=0{goto g
}
h:l=3
u=Fn15959(m,b,l,l1,l2,l)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u!= -1{goto a
}
w=Fn15578(m,9716496)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y=Fn15592(m,w,9551394)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
e=Fn15592(m,y,9822789)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(b))
switch B-1{case 0:goto i
case 1:n=1818
goto d
default:}
j:if e!=0{goto k
}
e: *_i32(a,uint32(b)+52)= -1
c= *_i32(a,uint32(b)+40)
if c==0{goto a
}
*_i32(a,uint32(c)+212)=2
F= *_i32(a,uint32(c)+84)
if F!=0{goto a
}
o=111
*_i32(a,uint32(c)+388)=o
*_i32(a,uint32(c)+84)=o
*_i32(a,uint32(c)+12)=0
a:G=m.G0
m.G0=G+32
return
f:base.Wasm_trap_unreachable()
for{}
b:return
g: *_i32(a,uint32(j)+32)=k& -33
goto h
d:d=0
Fn15894(m,b,2,n,d,d,e,8724768,d,d,d)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto j
i:n=3069
goto d
k:D= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[D].(func(*base.Module,int32))(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto e
goto e
}
func Fn15987(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,p,q,f,g,r,s,b,h,i,j,k,t,u,v,w int32
var x,y,e,z,A,l,d,B,C,D,c,E,n,F int32
o=m.G0
p=m.G4
if o-p<65536{goto f
}
q=m.G0
m.G0=q-32
if l0==0{goto a
}
f= *_i32(a,uint32(l0)+8)
if f==0{goto c
}
g= *_i32(a,uint32(f)+100)
if g==0{goto c
}
r= *_i32(a,uint32(l0)+16)
m.T0[g].(func(*base.Module,int32,int32,int32))(m,r,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c:b= *_i32(a,uint32(l0)+148)
if b==0{goto a
}
h= *_i32(a,uint32(b)+96)
if h<0{goto a
}
i= *_i32(a,uint32(b)+176)
if base.B2i32(i!= -1)&base.B2i32(i<=h)!=0{goto a
}
j= *_i32(a,uint32(b)+108)
k= *_i32(a,uint32(j)+32)
if k&32!=0{goto g
}
h:t=Fn15959(m,b,4,l1,l2,3)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t!= -1{goto a
}
v=Fn15578(m,9716496)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x=Fn15592(m,v,9551394)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
e=Fn15592(m,x,9822789)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A= *_i32(a,uint32(b))
switch A-1{case 0:goto i
case 1:l=1818
goto d
default:}
j:if e!=0{goto k
}
e: *_i32(a,uint32(b)+52)= -1
c= *_i32(a,uint32(b)+40)
if c==0{goto a
}
*_i32(a,uint32(c)+212)=2
E= *_i32(a,uint32(c)+84)
if E!=0{goto a
}
n=111
*_i32(a,uint32(c)+388)=n
*_i32(a,uint32(c)+84)=n
*_i32(a,uint32(c)+12)=0
a:F=m.G0
m.G0=F+32
return
f:base.Wasm_trap_unreachable()
for{}
b:return
g: *_i32(a,uint32(j)+32)=k& -33
goto h
d:d=0
Fn15894(m,b,2,l,d,d,e,8724768,d,d,d)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto j
i:l=3069
goto d
k:C= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[C].(func(*base.Module,int32))(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto e
goto e
}
func Fn16148(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var j,k,l,n,o,p,g,q,h float64
var r,b,e,f,s,t,u,v,i,w,x,y,c,d,z,A int32
var B,C,D,E,F int32
if l1==0{goto d
}
r= *_i32(a,uint32(l1))
switch r{case 0:goto e
case 1,9:goto f
case 2:goto g
case 3:goto h
case 4:goto i
default:h=float64(0)
case 8:goto j
}
k:return h
d:j= *(*float64)(unsafe.Add(a,_consts[160]))
return j
j:q= *(*float64)(unsafe.Add(a,_consts[160]))
h=q
goto k
g:F= *_i32(a,uint32(l1)+8)
if F!=0{goto l
}
g=float64(0)
m:return g
h:p= *_f64(a,uint32(l1)+16)
return p
i:E= *_i32(a,uint32(l1)+24)
o=Fn16149(m,E)
a=m.M
return o
f:b= *_i32(a,uint32(l1)+4)
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e==0{goto b
}
f= *_i32(a,uint32(b)+8)
if f!=0{goto n
}
b:s=Fn15578(m,9844351)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=s
o:if c==0{goto p
}
n=Fn16149(m,c)
a=m.M
C= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[C].(func(*base.Module,int32))(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return n
e:k= *(*float64)(unsafe.Add(a,_consts[160]))
return k
n:if 2<=e{goto q
}
i=f
r:w= *_i32(a,uint32(i))
x=Fn15408(m,w)
a=m.M
y=m.ExcPending
if y==0{c=x
goto o
}
a:return float64(0)
q:Fn16135(m,f,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+8)
i=v
goto r
p:if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=15
d= *_i32(a,uint32(l0)+12)
if d==0{goto c
}
z= *_i32(a,uint32(d)+132)
A= *_i32(a,uint32(d)+128)
Fn15147(m,z,0,A,12,d+136)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:l= *(*float64)(unsafe.Add(a,_consts[160]))
return l
l:g=float64(1)
goto m
}
func Fn16655(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var c,l,b,n,o,g,p,f,e,q,r,s,h,t,u,i int32
var v,w,x,y,z,A,B,C,j,D,E,F,G,H,I,k int32
var J,K,L,N,O,d,P int32
c=0
l=m.G0
b=l-208
m.G0=b
n= *_i32(a,uint32(l0)+4)
o=Fn16340(m,l0)
a=m.M
g=o&255
if uint32(g)<=14{goto c
}
f=c
d:e=Fn17984(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if e==0{d=c
goto b
}
if f==0{d=c
goto b
}
r= *_i32(a,uint32(l0)+896)
if r!=0{goto e
}
h=0
f:if h==0{d=c
goto b
}
t=Fn17991(m,e,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t<=0{d=c
goto b
}
if l7!=0{goto g
}
i=0
h:v=Fn17992(m,e,l5,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<=0{d=c
goto b
}
x=Fn17994(m,e,b+80,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<=0{d=c
goto b
}
z=Fn17991(m,e,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z<=0{d=c
goto b
}
B=Fn17994(m,e,b+16,b+8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<=0{d=c
goto b
}
j= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(j))
E= *_i32(a,uint32(j)+672)
F= *_i32(a,uint32(b)+8)
G= *_i32(a,uint32(b)+12)
H=Fn16642(m,D,E,f,l0+1656,l3,l4,b+16,F,b+144,G,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{d=c
goto b
}
k= *_i32(a,uint32(l0)+4)
J= *_i32(a,uint32(k))
K= *_i32(a,uint32(k)+672)
L= *_i32(a,uint32(b)+12)
N=Fn16642(m,J,K,f,b+144,24122284,8,b+80,L,l1,l2,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=N
b:Fn17985(m,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
m.G0=b+208
return d
c:p= *_i32(a,uint32(n+g<<2)+840)
f=p
goto d
a:return 0
e:s= *_i32(a,uint32(l0)+116)
h=base.B2i32(s!=40)
goto f
g:i=l6
goto h
}
func Fn16930(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,n,o,e,f,g,p,q,h,r,i,s,t,u,v,w int32
var x,j,y,c,k,z,A,B,C,d,D,l int32
b= *_i32(a,uint32(l1)+4)
n= *_i32(a,uint32(l1)+16)
o= *_i32(a,uint32(l1)+12)
if uint32(n+o)<=uint32(b){goto b
}
c:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9123273,465,8489886)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h=0
Fn16899(m,l0,47,152,h,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
d:i= *_i32(a,uint32(l0)+940)
s= *_i32(a,uint32(i)+332)
if s==0{goto e
}
A= *_i32(a,uint32(i)+324)
if A!=b{goto f
}
l=1
g:return l
b:e=17740
f= *_i32(a,uint32(l0)+2028)
if uint32(f)<=uint32(e){goto h
}
g=f
i:if uint32(b)<=uint32(g){goto d
}
goto c
h:g=e
goto i
a:return 0
e:t= *_i32(a,uint32(l0)+172)
u=Fn17403(m,t,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{*_i32(a,uint32(l0)+600)=b
c= *_i32(a,uint32(l0)+940)
*_i32(a,uint32(c)+324)=b
k=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(c)+320)=uint8(k)
*_i32(a,uint32(l0)+604)=k
z=int32(*_u16(a,uint32(l1)+8))
*_u16(a,uint32(c)+328)=uint16(z)
return 1
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123273,475,8489886)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=0
Fn16899(m,l0,80,524295,j,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
f:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9123273,489,8489886)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=0
Fn16899(m,l0,47,152,d,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
l=d
goto g
}
func Fn17196(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,b,g,h,q,r,s,c,i,d,e,t,u,v,w,x int32
var j,k,y,z,f,l,n,o,A,B,C,D,E int32
_,_,_,_,_,_=r,t,w,y,A,D
p=m.G0
b=p-80
m.G0=b
if 0<l3{goto c
}
d:m.G0=b+80
return
c:g=1
h=l3-g
if l3==g{goto b
}
q=int32(*_u8(a,uint32(l2)))
*_i32(a,uint32(b)+64)=q
r=Fn17237(m,l0,9362121,b- -64)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=1
if h!=c{goto e
}
o=c
f:if o!=0{goto b
}
*_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l1
A=Fn17237(m,l0,8605332,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:C=int32(*_u8(a,uint32(l2+h)))
*_i32(a,uint32(b))=C
D=Fn17237(m,l0,9176511,b)
a=m.M
E=m.ExcPending
if E==0{goto d
}
a:return
e:i=l3-2
d=c
e=l2+1
g:if d==0{goto h
}
i:v=int32(*_u8(a,uint32(e)))
*_i32(a,uint32(b)+32)=v
w=Fn17237(m,l0,9362121,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=d+1
if 16<=j{goto j
}
f=j
k:l=1
n=i-l
if n!=0{i=n
d=f
e=e+l
goto g
}
o=f
goto f
h: *_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=l1
t=Fn17237(m,l0,8605332,b+48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto i
j:k=0
y=Fn17237(m,l0,9843598,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=k
goto k
}
func Fn17678(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,E,F,G,H,d,I,r,J,s,i,K,b,t,L,u int32
var N,c,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,e,v,al,w,j,am,f int32
var x,g,k,l,y,z,an,ao,n,o,p,A,ap,aq,q,ar int32
var as,B,C,at,h,au int32
D=m.G0
E=m.G4
if D-E<65536{goto g
}
F=m.G0
m.G0=F-32
G=Fn17777(m,l0,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{h=1
goto c
}
d= -1
I= *_i32(a,uint32(l1)+20)
if I==0{h=d
goto c
}
r= *_i32(a,uint32(l0))
J= *_i32(a,uint32(r)+132)
s= *_i32(a,uint32(r)+128)
if l2==0{goto h
}
b=l2
t=0
i:Fn17286(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
u=Fn17288(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=Fn17288(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if c==0{e=d
goto b
}
P= *_i32(a,uint32(l1)+8)
Q= *_i32(a,uint32(l0)+68)
R=Fn17652(m,c,P,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{e=d
goto b
}
T= *_i32(a,uint32(l1)+8)
U=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,c,c,T,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{e=d
goto b
}
W= *_i32(a,uint32(l1)+12)
X=Fn17652(m,c,c,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{e=d
goto b
}
Z= *_i32(a,uint32(l1)+8)
aa=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,c,c,Z,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{e=d
goto b
}
ac= *_i32(a,uint32(l0)+72)
ad=Fn17652(m,c,c,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{e=d
goto b
}
af= *_i32(a,uint32(l1)+12)
ag=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,u,af,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{e=d
goto b
}
ai=Fn17652(m,c,c,u)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{e=d
goto b
}
ak= *_i32(a,uint32(c)+4)
e=base.B2i32(ak==0)
b:if b!=0{goto j
}
d:Fn17285(m,t)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
h=e
c:au=m.G0
m.G0=au+32
return h
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:i=Fn17282(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if i==0{h=d
goto c
}
b=i
t=i
goto i
j:v= *_i32(a,uint32(b)+36)
if v!=0{goto k
}
al= *_i32(a,uint32(b)+24)
w=al-1
*_i32(a,uint32(b)+24)=w
j= *_i32(a,uint32(b)+32)
am= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(am+w<<2))
if uint32(j)<=uint32(f){goto e
}
x= *_i32(a,uint32(b)+12)
g=j-f
*_i32(a,uint32(b)+12)=x-g
k=1
l=(x-k)&15
if g&k==0{n=g
o=l
goto f
}
y=1
z=g-y
if l!=0{n=z
o=l-y
goto f
}
an= *_i32(a,uint32(b)+4)
ao= *_i32(a,uint32(an)+320)
*_i32(a,uint32(b)+4)=ao
n=z
o=15
f:if j==f+k{goto e
}
p=o
A=n
l:if p==0{goto m
}
q=p-1
n:if q!=0{goto o
}
ar= *_i32(a,uint32(b)+4)
as= *_i32(a,uint32(ar)+320)
*_i32(a,uint32(b)+4)=as
B=15
p:C=A-2
if C!=0{p=B
A=C
goto l
}
e: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=f
goto d
k: *_i32(a,uint32(b)+36)=v-1
goto d
m:ap= *_i32(a,uint32(b)+4)
aq= *_i32(a,uint32(ap)+320)
*_i32(a,uint32(b)+4)=aq
q=15
goto n
o:B=q-1
goto p
}
func Fn18100(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,o,b,p,q,h,r,e,s,t,u,v,w,i,j,f int32
var k,l,x,y,z,A,g,B,C,D,E,d,F,G,n int32
_=F
c=0
o=m.G0
b=o-16
m.G0=b
*_i32(a,uint32(b)+12)=c
if l2==c{goto d
}
e=Fn17197(m,24127388)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if e==0{d=c
goto b
}
t=Fn18098(m,l0,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{d=c
goto b
}
v=Fn17205(m,e,115,0,b+12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<=0{d=c
goto b
}
if l1!=0{goto e
}
D= *_i32(a,uint32(b)+12)
E= *_i32(a,uint32(D))
*_i32(a,uint32(l2))=E
c:d=1
b:F=Fn17198(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=d
f:m.G0=b+16
return n
d:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9133638,128,9143418)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h=0
Fn17930(m,59,786690,h,h)
a=m.M
r=m.ExcPending
if r==0{n=c
goto f
}
a:return 0
e:i= *_i32(a,uint32(l1))
if i==0{g= *_i32(a,uint32(b)+12)
B= *_i32(a,uint32(g)+4)
*_i32(a,uint32(l1))=B
C= *_i32(a,uint32(g))
*_i32(a,uint32(l2))=C
*_i32(a,uint32(g)+4)=0
goto c
}
j= *_i32(a,uint32(l2))
f= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(f))
if uint32(j)<uint32(k){d=c
goto b
}
*_i32(a,uint32(l2))=j-k
l= *_i32(a,uint32(f))
if l!=0{goto g
}
h:y= *_i32(a,uint32(l1))
z= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(z))
*_i32(a,uint32(l1))=y+A
goto c
g:x= *_i32(a,uint32(f)+4)
base.MemoryCopy(m,i,x,l)
goto h
}
func Fn18133(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,bG,bH,bI,b,bJ,bK,c,bL,ax,bM,bN,bO,ay,bP,bQ int32
var bR,bS,bT,r,az,bU,bV,bW,bX,s,bY,bZ,b0,b1,b2,b3 int32
var f,aA,aB,t,j,b4,g,aC,aD,aE,b5,b6,u,v,aF,aG int32
var aH,aI,aJ,k,l,b7,h,w,x,y,b8,aK,b9,z,n,aL int32
var aM,aN,A,aO,aP,B,C,aQ,aR,D,E,aS,F,G,aT,H int32
var I,aU,aV,aW,aX,aY,aZ,a0,a1,ca,J,a2,a3,K,a4,L int32
var N,a5,O,P,a6,Q,R,a7,a8,S,cb,T,i,U,V,W int32
var cc,a9,cd,X,o,ba,bb,bc,Y,bd,be,Z,aa,bf,bg,ab int32
var ac,bh,ad,ae,bi,af,ag,bj,bk,bl,bm,bn,bo,bp,bq,ce int32
var ah,br,bs,ai,bt,aj,ak,bu,al,am,bv,an,ao,bw,bx,ap int32
var cf,d,by,cg,bz,aq,ch,p,bA,q,ar,as,bB,bC,ci,cj int32
var at,au,av,bD,ck,cl,aw,cm,cn,bE,bF,co int32
e=0
*_i32(a,uint32(l1))=e
bG= *_i32(a,uint32(l0)+8)
if bG!=0{goto m
}
n: *_i32(a,uint32(l1))=9
return 1
o:bI= *_i32(a,uint32(l0)+96)
b=Fn17281(m,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if b==0{d=e
goto b
}
Fn17286(m,b)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
c=Fn17288(m,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if c==0{d=e
goto b
}
ax= *_i32(a,uint32(l0)+8)
bM= *_i32(a,uint32(ax)+4)
if bM<=0{goto p
}
bN= *_i32(a,uint32(ax))
bO= *_i32(a,uint32(bN))
ay=bO&1
q:if ay==0{goto r
}
s:bQ= *_i32(a,uint32(l0)+16)
bR= *_i32(a,uint32(bQ)+12)
if bR!=0{goto e
}
bS= *_i32(a,uint32(l0)+16)
bT= *_i32(a,uint32(bS)+4)
if bT==0{goto e
}
r= *_i32(a,uint32(l0)+16)
az=0
bU= *_i32(a,uint32(r)+4)
if bU!=1{s=az
goto f
}
bV= *_i32(a,uint32(r))
bW= *_i32(a,uint32(bV))
if bW!=1{s=az
goto f
}
bX= *_i32(a,uint32(r)+12)
s=base.B2i32(bX==0)
f:if s==0{goto t
}
e:bY= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=bY|8
t:bZ= *_i32(a,uint32(l0)+8)
b0=Fn17312(m,c,bZ)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0==0{d=e
goto b
}
b2=Fn17398(m,c,1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2==0{d=e
goto b
}
f= *_i32(a,uint32(l0)+16)
if c!=0{goto u
}
aA=0
v:if aA==0{goto w
}
t= *_i32(a,uint32(f)+12)
if t!=0{goto x
}
j=1
y:b4= *_i32(a,uint32(c)+12)
if t!=b4{k=j
goto c
}
g= *_i32(a,uint32(f)+4)
aC= *_i32(a,uint32(c)+4)
if aC<g{k=j
goto c
}
if t!=0{goto z
}
aD= -1
A:if g<aC{goto g
}
if g<=0{goto B
}
aE=g<<2-4
b5= *_i32(a,uint32(f))
b6= *_i32(a,uint32(c))
u=aE+b5
v=b6+aE
aF=g+1
C:aG= *_i32(a,uint32(u))
aH= *_i32(a,uint32(v))
if uint32(aH)<uint32(aG){k=j
goto c
}
if uint32(aG)<uint32(aH){goto g
}
aI=4
aJ=aF-1
if 2<=aJ{u=u-aI
v=v-aI
aF=aJ
goto C
}
l=0
d:if 0<=l{goto D
}
E:h= *_i32(a,uint32(l0)+8)
w=0
x= *_i32(a,uint32(h)+4)
y=x-1
b8=int32(*_u8(a,uint32(h)+16))
if b8&4!=0{goto F
}
if x==0{goto G
}
ca= *_i32(a,uint32(h))
J= *_i32(a,uint32(ca+y<<2))
a2=0
a3=16
K=int32(uint32(J)>>(uint(a3)%32))
if K!=0{goto H
}
a4=a2
I:if K!=0{goto J
}
L=J
K:N=int32(uint32(L)>>8)
if N!=0{goto L
}
a5=0
M:if N!=0{goto N
}
O=L
O:P=int32(uint32(O)>>4)
if P!=0{goto P
}
a6=0
Q:if P!=0{goto R
}
Q=O
S:R=int32(uint32(Q)>>2)
if R!=0{goto T
}
a7=0
U:if R!=0{goto V
}
a8=Q
W:S=y<<5|base.B2i32(J!=a2)|a4|a5|a6|a7+base.B2i32(1<uint32(a8))
h:if S<=511{goto X
}
Y:T=1
i= *_i32(a,uint32(l0)+8)
U=0
V= *_i32(a,uint32(i)+4)
W=V-T
cc=int32(*_u8(a,uint32(i)+16))
if cc&4!=0{goto Z
}
if V==0{goto aa
}
ce= *_i32(a,uint32(i))
ah= *_i32(a,uint32(ce+W<<2))
br=0
bs=16
ai=int32(uint32(ah)>>(uint(bs)%32))
if ai!=0{goto ab
}
bt=br
ac:if ai!=0{goto ad
}
aj=ah
ae:ak=int32(uint32(aj)>>8)
if ak!=0{goto af
}
bu=0
ag:if ak!=0{goto ah
}
al=aj
ai:am=int32(uint32(al)>>4)
if am!=0{goto aj
}
bv=0
ak:if am!=0{goto al
}
an=al
am:ao=int32(uint32(an)>>2)
if ao!=0{goto an
}
bw=0
ao:if ao!=0{goto ap
}
bx=an
aq:ap=W<<5|base.B2i32(ah!=br)|bt|bu|bv|bw+base.B2i32(1<uint32(bx))
i:if ap<10001{d=T
goto b
}
cf= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=cf|256
d=T
b:if b!=0{goto ar
}
j:Fn17285(m,b)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
return d
m:bH= *_i32(a,uint32(l0)+16)
if bH!=0{goto o
}
goto n
a:return 0
p:ay=0
goto q
r:bP= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=bP|1
goto s
u:aA=f
goto v
w:if f!=0{goto as
}
aB=base.B2i32(c!=0)
at:l=aB
goto d
as:aB= -1
goto at
x:j= -1
goto y
c:l=k
goto d
z:aD=1
goto A
g:k=aD
goto c
B:l=0
goto d
D:b7= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=b7|8
goto E
F:aK= *_i32(a,uint32(h)+8)
if 0<aK{goto au
}
a0=w
av:if x!=0{goto aw
}
a1=0
ax:S=a1
goto h
au:b9= *_i32(a,uint32(h))
z=b9
n=y
aL=w
aM=aK
aN=w
ay:if n!=0{goto az
}
A= -1
aA:aO=0
aP=16
B= *_i32(a,uint32(z))
C=int32(uint32(B)>>(uint(aP)%32))
if C!=0{goto aB
}
aQ=aO
aC:aR=0
if C!=0{goto aD
}
D=B
aE:E=int32(uint32(D)>>8)
if E!=0{goto aF
}
aS=aR
aG:if E!=0{goto aH
}
F=D
aI:G=int32(uint32(F)>>4)
if G!=0{goto aJ
}
aT=0
aK:if G!=0{goto aL
}
H=F
aM:I=int32(uint32(H)>>2)
if I!=0{goto aN
}
aU=0
aO:if I!=0{goto aP
}
aV=H
aQ:if n!=0{goto aR
}
aW=aQ|base.B2i32(B!=aR)|aS|aT|aU+base.B2i32(1<uint32(aV))
aS:aX=(A^-1)&32+aL+aW
aY=1
aZ=aM-aY
if aZ!=0{z=z+4
n=n-aY
aL=aX
aM=aZ
aN=A
goto ay
}
a0=aX
goto av
az:A=aN
goto aA
aB:aQ=aP
goto aC
aD:D=C
goto aE
aF:aS=8
goto aG
aH:F=E
goto aI
aJ:aT=4
goto aK
aL:H=G
goto aM
aN:aU=2
goto aO
aP:aV=I
goto aQ
aR:aW=aO
goto aS
aw:a1=a0
goto ax
G:S=0
goto h
H:a4=a3
goto I
J:L=K
goto K
L:a5=8
goto M
N:O=N
goto O
P:a6=4
goto Q
R:Q=P
goto S
T:a7=2
goto U
V:a8=R
goto W
X:cb= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=cb|128
goto Y
Z:a9= *_i32(a,uint32(i)+8)
if 0<a9{goto aT
}
bp=U
aU:if V!=0{goto aV
}
bq=0
aW:ap=bq
goto i
aT:cd= *_i32(a,uint32(i))
X=cd
o=W
ba=U
bb=a9
bc=U
aX:if o!=0{goto aY
}
Y= -1
aZ:bd=0
be=16
Z= *_i32(a,uint32(X))
aa=int32(uint32(Z)>>(uint(be)%32))
if aa!=0{goto a0
}
bf=bd
a1:bg=0
if aa!=0{goto a2
}
ab=Z
a3:ac=int32(uint32(ab)>>8)
if ac!=0{goto a4
}
bh=bg
a5:if ac!=0{goto a6
}
ad=ab
a7:ae=int32(uint32(ad)>>4)
if ae!=0{goto a8
}
bi=0
a9:if ae!=0{goto ba
}
af=ad
bb:ag=int32(uint32(af)>>2)
if ag!=0{goto bc
}
bj=0
bd:if ag!=0{goto be
}
bk=af
bf:if o!=0{goto bg
}
bl=bf|base.B2i32(Z!=bg)|bh|bi|bj+base.B2i32(1<uint32(bk))
bh:bm=(Y^-1)&32+ba+bl
bn=1
bo=bb-bn
if bo!=0{X=X+4
o=o-bn
ba=bm
bb=bo
bc=Y
goto aX
}
bp=bm
goto aU
aY:Y=bc
goto aZ
a0:bf=be
goto a1
a2:ab=aa
goto a3
a4:bh=8
goto a5
a6:ad=ac
goto a7
a8:bi=4
goto a9
ba:af=ae
goto bb
bc:bj=2
goto bd
be:bk=ag
goto bf
bg:bl=bd
goto bh
aV:bq=bp
goto aW
aa:ap=0
goto i
ab:bt=bs
goto ac
ad:aj=ai
goto ae
af:bu=8
goto ag
ah:al=ak
goto ai
aj:bv=4
goto ak
al:an=am
goto am
an:bw=2
goto ao
ap:bx=ao
goto aq
ar:by= *_i32(a,uint32(b)+36)
if by!=0{goto bi
}
cg= *_i32(a,uint32(b)+24)
bz=cg-1
*_i32(a,uint32(b)+24)=bz
aq= *_i32(a,uint32(b)+32)
ch= *_i32(a,uint32(b)+20)
p= *_i32(a,uint32(ch+bz<<2))
if uint32(aq)<=uint32(p){goto k
}
bA= *_i32(a,uint32(b)+12)
q=aq-p
*_i32(a,uint32(b)+12)=bA-q
ar=1
as=(bA-ar)&15
if q&ar==0{at=q
au=as
goto l
}
bB=1
bC=q-bB
if as!=0{at=bC
au=as-bB
goto l
}
ci= *_i32(a,uint32(b)+4)
cj= *_i32(a,uint32(ci)+320)
*_i32(a,uint32(b)+4)=cj
at=bC
au=15
l:if aq==p+ar{goto k
}
av=au
bD=at
bj:if av==0{goto bk
}
aw=av-1
bl:if aw!=0{goto bm
}
cm= *_i32(a,uint32(b)+4)
cn= *_i32(a,uint32(cm)+320)
*_i32(a,uint32(b)+4)=cn
bE=15
bn:bF=bD-2
if bF!=0{av=bE
bD=bF
goto bj
}
k: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=p
goto j
bi: *_i32(a,uint32(b)+36)=by-1
goto j
bk:ck= *_i32(a,uint32(b)+4)
cl= *_i32(a,uint32(ck)+320)
*_i32(a,uint32(b)+4)=cl
aw=15
goto bl
bm:bE=aw-1
goto bn
}
func Fn18162(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,k,b,l,n,o,g,p,q,h,d,f,i,r,s,t int32
var u,v,j,w,x,y,z,c int32
e=0
k=m.G0
b=k-32
m.G0=b
if l2==e{goto c
}
l=Fn17217(m,l0,l3,128)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{c=e
goto b
}
o=int32(*_u8(a,uint32(l1)))
if l2-1!=0{goto d
}
g=9844351
e: *_i32(a,uint32(b)+20)=g
*_i32(a,uint32(b)+16)=o
p=Fn17237(m,l0,8605389,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p<=0{c=e
goto b
}
if l2==1{goto c
}
h=1
d=0
f:f=d+1
if f&15==0{goto g
}
h:v=int32(*_u8(a,uint32(d+(l1+h))))
if d==l2-2{goto i
}
j=9362624
j: *_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=v
w=Fn17237(m,l0,8605389,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if 0<w{goto k
}
c=0
b:m.G0=b+32
return c
c:y=Fn17210(m,l0,9843598,1)
a=m.M
z=m.ExcPending
if z==0{c=base.B2i32(0<y)
goto b
}
a:return 0
d:g=9362624
goto e
g:i=0
r=Fn17213(m,l0,9843598)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r<=0{c=i
goto b
}
t=Fn17217(m,l0,l3,128)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{c=i
goto b
}
goto h
i:j=9844351
goto j
k:if l2-h==f{goto c
}
d=f
goto f
}
func Fn18208(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,r,s,t,e,j,k,l,n,o,p,c,u,v,w,x int32
var y,z,A,B,C,g,D,E,h,F,G,q,i,H,I,J int32
var K,d,L,f,N int32
b=0
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
m.G0=t-32
e= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(e)+8)
k= *_i32(a,uint32(e)+16)
l= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+64)
o= *_i32(a,uint32(e)+68)
p= *_i32(a,uint32(e)+72)
if j==0{f=b
goto c
}
if k==0{f=b
goto c
}
c=Fn18877(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==0{f=b
goto c
}
v=Fn18882(m,c,8696614,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{d=b
goto b
}
x=Fn18882(m,c,8863197,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{d=b
goto b
}
if l!=0{goto e
}
f:if n<=0{goto g
}
B=Fn18881(m,c,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{d=b
goto b
}
g=132
h:if o!=0{goto i
}
h=g
j:if p!=0{goto k
}
q=h
l:i=Fn18887(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if i==0{d=b
goto b
}
I=m.T0[l2].(func(*base.Module,int32,int32,int32)int32)(m,l1,q,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn18935(m,i)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=I
b:Fn18878(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f=d
c:N=m.G0
m.G0=N+32
return f
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:z=Fn18882(m,c,8686703,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{d=b
goto b
}
goto f
g:g=4
goto h
i:D=Fn18882(m,c,9137268,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{d=b
goto b
}
h=g|2
goto j
k:F=Fn18882(m,c,8438167,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{d=b
goto b
}
q=h|1
goto l
}
func Fn18634(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,k,b,l,n,o,g,p,q,r,s,t,u,h,v,w int32
var x,y,z,c,f,A,B,C,D,i,E,d int32
var j,F,G int64
_,_=r,w
e=0
k=m.G0
b=k-160
m.G0=b
base.MemoryFill(m,b+32,e,int32(80))
if l0!=0{goto c
}
d:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9134002,665,9009001)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
Fn17930(m,6,147,g,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d= -2
b:m.G0=b+160
return d
e:q= *_i32(a,uint32(l0)+24)
if q==0{goto f
}
c=b+112
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=80
*_i32(a,uint32(c)+8)=b+32
*_i32(a,uint32(c)+4)=4
*_i32(a,uint32(c))=8464842
f=b+12
*_i32(a,uint32(f)+16)=0
j=0
*_i64(a,uint32(f)+8)=j
*_i64(a,uint32(f))=j
A= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+148)=A
F= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+140)=F
G= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+132)=G
B=Fn18630(m,l0,b+112)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{d=e
goto b
}
D= *_i32(a,uint32(l0)+4)
i=Fn18478(m,D,b+32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if i==0{d=e
goto b
}
*_i32(a,uint32(l1))=i
d=1
goto b
c:l=int32(*_u16(a,uint32(l0)))
if l&49648!=0{goto e
}
goto d
a:return 0
f:r=Fn17932(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9134002,1183,9143746)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
Fn17930(m,6,147,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn17933(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn18635(m,l0,-1,49648,13,0,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=y
goto b
}
func Fn18640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var j,b,k,l,n,h,o,p,q,e,r,s,t,u,v,w int32
var x,y,z,A,f,B,d,g,C,D,E,c int32
var i,F,G int64
_,_,_=p,s,u
j=m.G0
b=j-80
m.G0=b
if l0!=0{goto c
}
d:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9134002,746,8846989)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h=0
Fn17930(m,6,147,h,h)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c= -2
b:m.G0=b+80
return c
e:if l1!=0{goto f
}
if l6<0{goto g
}
d=b+32
*_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=l6
*_i32(a,uint32(d)+8)=l5
*_i32(a,uint32(d)+4)=5
*_i32(a,uint32(d))=l2
g=b+12
*_i32(a,uint32(g)+16)=0
i=0
*_i64(a,uint32(g)+8)=i
*_i64(a,uint32(g))=i
C= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=C
F= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=F
G= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=G
D=Fn18629(m,l0,b+32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=D
goto b
c:k= *_i32(a,uint32(l0))
if k&l3!=0{goto e
}
goto d
a:return 0
f:p=Fn17932(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=Fn18637(m,l0,-1,l3,l4,l5,l6)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if e== -2{goto h
}
u=Fn17935(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if e<=0{c=e
goto b
}
w= *_i32(a,uint32(l0))
if w==0{c=1
goto b
}
i:x=Fn18635(m,l0,-1,l3,l4,l6,l5)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
goto b
h:s=Fn17933(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto i
g:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9134002,757,8846989)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=0
Fn17930(m,6,221,f,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=f
goto b
}
func Fn19607(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var e,f,r,s,l,b,g,a,t,u,n,h,i,o,p,j int32
var k,q,v,d int32
e=0
if l2==e{b=e
goto c
}
f=e
d:r=int32(*(*uint8)(unsafe.Add(c,uint32(l0+f))))
s=int32(*(*uint8)(unsafe.Add(c,uint32(l1+f))))
if r!=s{b=f
goto c
}
l=f+1
if l2!=l{f=l
goto d
}
b=l2
c:g= -1
if l2==0{goto e
}
a=l2-1
f:t=int32(*(*uint8)(unsafe.Add(c,uint32(l0+a))))
if t!=0{goto g
}
u=int32(*(*uint8)(unsafe.Add(c,uint32(l1+a))))
if u!=255{goto h
}
n=1
if 2<=a+n{a=a-n
goto f
}
h= -1
i=e
b:if b<h{d=g
goto a
}
if i<=b{goto i
}
o=int32(*(*uint8)(unsafe.Add(c,uint32(l1+b))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(l0+b))))
j=o^p
k=base.I32_rotl(j-1,int32(31))
if 63<uint32(k){d=g
goto a
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-9223372034707259253))>>(uint(base.I64_extend_i32_u(k))%64)))&1==0{d=g
goto a
}
if p&j&255!=0{d=g
goto a
}
q=255
if j&o&q!=j&q{d=g
goto a
}
v=int32(*(*uint8)(unsafe.Add(c,uint32(k)+uint32(_consts[161]))))
d=v|b<<3
a:return d
e:h= -1
i=e
goto b
g:h=a
i=a+1
goto b
h:h=a
i=a+1
goto b
i:return b<<3
}
func Fn20273(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,r,c,e,l,f,h,i,n,s,o,g,p,q,t,u int32
var v,w,j,x,y,z,A,B,k,C,D,E,F,b int32
d=0
r=m.G0
c=r-16
m.G0=c
*_i32(a,uint32(c)+12)=d
if l0==d{b=d
goto b
}
e=1
if l1==0{b=e
goto b
}
l= *_i32(a,uint32(l1))
if l==0{b=e
goto b
}
f=l1
h=l
i=d
n=d
c:s=Fn37990(m,8762350,h)
a=m.M
if s!=0{goto d
}
if i!=0{goto e
}
o=f
g=f
f:p=f+20
q= *_i32(a,uint32(p))
if q!=0{f=p
h=q
i=o
n=g
goto c
}
if g==0{b=e
goto b
}
t=Fn18900(m,g,c+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto g
}
y= *_i32(a,uint32(l0)+60)
z= *_i32(a,uint32(c)+12)
if y==z{b=e
goto b
}
Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9124718,299,8567797)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k=0
Fn17930(m,57,105,k,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b=k
b:m.G0=c+16
return b
e:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9110464,38,8672674)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c))=h
Fn17930(m,57,252,9040380,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b=0
goto b
d:o=i
g=n
goto f
a:return 0
g:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9124718,295,8567797)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=0
Fn17930(m,57,103,j,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=j
goto b
}
func Fn21103(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var f,g,c,h,i,j,k,l,n,o,d,p,q,b,r,s int32
var t,u,v,w,x,y,z,e,A int32
_,_=s,w
if l3!=0{goto b
}
if l4&1!=0{goto c
}
if l4&2!=0{goto d
}
if l4&132!=0{goto e
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9118415,1508,8977961)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9118415,1508,8977961)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,57,524550,c,c)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
c:i=Fn21093(m,l0,l1,l2,116,9171599,0,13345,l5,l6,13349,13350)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
d:k=Fn21093(m,l0,l1,l2,116,9172263,0,13345,l5,l6,13349,13351)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return k
e:if l2==0{goto f
}
q= *_i32(a,uint32(l0))
b=Fn20062(m,q,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto g
}
u=Fn21090(m,b,l2,b,b,b,13352,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn17198(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return u
f:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
Fn17930(m,57,786690,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
g:s=Fn17198(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
}
func Fn21970(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var j,t,b,h,k,u,v,l,n,d,o,p,q,w,g,x int32
var y,z,e,f,r,A,s,B,C,D,i,E int32
var c,F,G int64
j=0
t=m.G0
b=t-96
m.G0=b
*_i32(a,uint32(b)+88)=j
c=0
*_i64(a,uint32(b)+80)=c
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
h= *_i32(a,uint32(l3)+12)
k= *_i32(a,uint32(h)+20)
if k==l4{goto c
}
v= *_i32(a,uint32(h)+4)
l=l7
n=(1-k)*l6
d=v
o=h
p=l3+20
d:q=0
w= *_i32(a,uint32(o))
g=Fn18620(m,l0,w,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if g==0{i=q
goto b
}
y=Fn18616(m,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y<=0{i=q
goto b
}
e=b+32
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=l
*_i32(a,uint32(e)+8)=l5+n
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=l2
if d!=0{goto e
}
f:C=Fn18617(m,g,p,5,b+32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=base.B2i32(0<C)
b:Fn18622(m,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
m.G0=b+96
return i
c:u= *_i32(a,uint32(l3)+8)
l=l6
n=l4*l7
d=j
o=u
p=l3+16
goto d
a:return 0
e:f=b+12
r=0
if d==r{s=r
goto g
}
A=Fn37997(m,d)
a=m.M
s=A
g: *_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=s
*_i32(a,uint32(f)+8)=d
*_i32(a,uint32(f)+4)=4
*_i32(a,uint32(f))=8687675
B= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=B
F= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=F
G= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=G
goto f
}
func Fn22216(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,A,B,f,g,c,h,i,j,k,l,n,o,p,q,r int32
var s,t,d,C,u,D,E,v,w,x,y,z,b int32
e=0
A= *_i32(a,uint32(l0)+12)
if uint32(A)<uint32(l3){b=e
goto a
}
B= *_i32(a,uint32(l0)+4)
if B!=0{goto c
}
C= *_i32(a,uint32(l0)+28)
u= *_i32(a,uint32(l0)+32)
if uint32(C-u)<uint32(l2){b=e
goto a
}
if l2!=0{goto d
}
e:E= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=E+l2
return 1
a:return b
b:w= *_i32(a,uint32(l0)+44)
x=w<<13^w
y=int32(uint32(x)>>17)^x
z=y<<5^y
*_i32(a,uint32(l0)+44)=z
*_u8(a,uint32(l1+v))=uint8(z)
b=f
goto a
c:f=1
if l2==0{b=f
goto a
}
g=0
if l2==1{v=g
goto b
}
c=g
f:h= *_i32(a,uint32(l0)+44)
i=13
j=h<<(uint(i)%32)^h
k=17
l=int32(uint32(j)>>(uint(k)%32))^j
n=5
o=l<<(uint(n)%32)^l
*_i32(a,uint32(l0)+44)=o
p=l1+c
*_u8(a,uint32(p))=uint8(o)
q= *_i32(a,uint32(l0)+44)
r=q<<(uint(i)%32)^q
s=int32(uint32(r)>>(uint(k)%32))^r
t=s<<(uint(n)%32)^s
*_i32(a,uint32(l0)+44)=t
*_u8(a,uint32(p+1))=uint8(t)
d=c+2
if l2&-2!=d{c=d
goto f
}
if l2&1!=0{v=d
goto b
}
return 1
d:D= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,l1,D+u,l2)
goto e
}
func Fn22364(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,t,b,o,c,e,f,g,j,k,u,v,w,p,x,y int32
var z,l,n,h,i,q,r,A,B,s int32
d=0
t=m.G0
b=t-16
m.G0=b
if l0==d{goto c
}
*_i64(a,uint32(b)+8)=0
if l1==0{goto d
}
o= *_i32(a,uint32(l1))
if o==0{goto d
}
c=l1
e=o
f=d
g=d
j=d
k=d
g:u=int32(*_u8(a,uint32(e)))
switch u-99{case 0:goto h
default:l=f
n=g
h=j
i=k
case 6:goto i
}
b:q=c+20
r= *_i32(a,uint32(q))
if r!=0{c=q
e=r
f=l
g=n
j=h
k=i
goto g
}
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+12)=i
d:A=Fn22376(m,l0,b+8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
s=A
j:m.G0=b+16
return s
c:s=0
goto j
e:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9111368,p,8673854)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b))=e
Fn17930(m,57,252,9040380,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
k:if g==0{l=f
n=c
h=j
i=c
goto b
}
p=110
goto e
f:l=f
n=g
h=j
i=k
goto b
i:w=Fn37990(m,8991726,e+1)
a=m.M
if w==0{goto k
}
goto f
h:v=Fn37990(m,8847668,e+1)
a=m.M
if v!=0{goto f
}
if f==0{l=c
n=g
h=c
i=k
goto b
}
p=99
goto e
a:return 0
}
func Fn22910(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,c,n,f,o,p,q,r,s,g,t,u,v int32
var w,x,y,z,A int32
var B,d,h,C,i int64
var D,e float64
_,_,_=o,r,z
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
b=l-16
m.G0=b
c= *_i32(a,uint32(l0))
n= *_i32(a,uint32(c))
if n<2{goto b
}
f= *_i32(a,uint32(c)+72)
if f==0{goto b
}
o=m.T0[f].(func(*base.Module,int32,int32)int32)(m,c,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
B= *_i64(a,uint32(b))
h=B
f:C= *_i64(a,uint32(l1)+136)
i=(h-C)*1000000
*_i64(a,uint32(b)+8)=i
g= *_i32(a,uint32(l0)+224)
if g!=0{goto g
}
h:w=int32(*_u8(a,uint32(l0)+94))
if w&2!=0{goto i
}
c: *_i64(a,uint32(l1)+136)=0
m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
b:q= *_i32(a,uint32(c)+64)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,c,b+8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
D= *_f64(a,uint32(b)+8)
e=base.F64_mul(D,float64(8.64e+07))
if base.F64_lt(e,float64(-9.223372036854775e+18))!=0{d=int64(-9223372036854775807-1)
goto d
}
if base.F64_gt(e,float64(9.223372036854775e+18))!=0{d=9223372036854775807
goto d
}
d=base.I64_trunc_sat_f64_s(e)
d: *_i64(a,uint32(b))=d
h=d
goto f
a:return
g:t= *_i32(a,uint32(l0)+228)
u= *_i32(a,uint32(l1)+200)
m.T0[g].(func(*base.Module,int32,int32,int64))(m,t,u,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto h
i:x= *_i32(a,uint32(l0)+220)
y= *_i32(a,uint32(l0)+216)
z=m.T0[y].(func(*base.Module,int32,int32,int32,int32)int32)(m,2,x,l1,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
goto c
}
func Fn22930(m*base.Module,l0 int32){a:=m.M
var f,g,h,d,b,e,c,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A int32
_,_=u,w
f=m.G0
g=m.G4
if f-g<65536{goto e
}
h=m.G0
m.G0=h-32
d= *_i32(a,uint32(l0))
if d!=0{goto f
}
g: *_i32(a,uint32(l0))=0
*_i64(a,uint32(l0)+20)=281474976710656
*_i64(a,uint32(l0)+8)=0
A=m.G0
m.G0=A+32
return
e:base.Wasm_trap_unreachable()
for{}
f:b=d
h:e= *_i32(a,uint32(b))
c= *_i32(a,uint32(l0)+4)
if c==0{goto c
}
i= *_i32(a,uint32(c)+356)
if uint32(i)<=uint32(b){goto d
}
j= *_i32(a,uint32(c)+348)
if uint32(j)<=uint32(b){goto i
}
l= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(l){goto d
}
n= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=n
*_i32(a,uint32(c)+336)=b
a:if e!=0{b=e
goto h
}
goto g
c:q= *(*int32)(unsafe.Add(a,_consts[162]))
if q!=0{goto j
}
k:y= *(*int32)(unsafe.Add(a,_consts[163]))
m.T0[y].(func(*base.Module,int32))(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto a
d:o= *_i32(a,uint32(c)+528)
if o==0{goto c
}
Fn22852(m,c,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
i:k= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=k
*_i32(a,uint32(c)+344)=b
goto a
b:return
j:r= *(*int32)(unsafe.Add(a,_consts[164]))
s=m.T0[r].(func(*base.Module,int32)int32)(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u=28166848
v= *(*int32)(unsafe.Add(a,_consts[165]))
*(*int32)(unsafe.Add(a,_consts[165]))=v-s
w=28166884
x= *(*int32)(unsafe.Add(a,_consts[166]))
*(*int32)(unsafe.Add(a,_consts[166]))=x-1
goto k
}
func Fn22950(m*base.Module,l0 int32){a:=m.M
var f,g,h,i,d,b,c,j,k,l,n,o,e,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I int32
_,_,_=l,C,E
f=m.G0
g=m.G4
if f-g<65536{goto e
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+12)
d=i-1
*_i32(a,uint32(l0)+12)=d
if d==0{goto f
}
a:I=m.G0
m.G0=I+32
return
e:base.Wasm_trap_unreachable()
for{}
f:b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+8)
if c!=0{goto g
}
e=b
h:p= *_i32(a,uint32(l0)+4)
Fn22975(m,e,p)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if b==0{goto c
}
r= *_i32(a,uint32(b)+356)
if uint32(r)<=uint32(l0){goto d
}
s= *_i32(a,uint32(b)+348)
if uint32(s)<=uint32(l0){goto i
}
u= *_i32(a,uint32(b)+352)
if uint32(l0)<uint32(u){goto d
}
v= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l0))=v
*_i32(a,uint32(b)+336)=l0
goto a
g:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+16)
l=m.T0[k].(func(*base.Module,int32)int32)(m,c)
a=m.M
n=m.ExcPending
if n==0{o= *_i32(a,uint32(l0))
e=o
goto h
}
b:return
c:y= *(*int32)(unsafe.Add(a,_consts[162]))
if y!=0{goto j
}
k:G= *(*int32)(unsafe.Add(a,_consts[163]))
m.T0[G].(func(*base.Module,int32))(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto a
d:w= *_i32(a,uint32(b)+528)
if w==0{goto c
}
Fn22852(m,b,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto a
i:t= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l0))=t
*_i32(a,uint32(b)+344)=l0
goto a
j:z= *(*int32)(unsafe.Add(a,_consts[164]))
A=m.T0[z].(func(*base.Module,int32)int32)(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C=28166848
D= *(*int32)(unsafe.Add(a,_consts[165]))
*(*int32)(unsafe.Add(a,_consts[165]))=D-A
E=28166884
F= *(*int32)(unsafe.Add(a,_consts[166]))
*(*int32)(unsafe.Add(a,_consts[166]))=F-1
goto k
}
func Fn23022(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32,l5 int32)int32{a:=m.M
var h,g,n,f,o,b,p,q,r,s,i,t,u,v,w,x int32
var d,y,j,z,k,A,B,C,c,l,D,E,F,G,H,e int32
h=l1-1
g=Fn23021(m,l0,h)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if g==0{goto e
}
if 4294967293<uint32(l4-1){e=g
goto b
}
m.T0[l4].(func(*base.Module,int32))(m,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=g
b:return e
a:return 0
e:f=0
if l2==f{e=f
goto b
}
o= *_i32(a,uint32(l0)+100)
b=o+h*40
switch l5-1{case 0:goto f
default:case 15:goto g
}
i=Fn22917(m,b,l2,l3,l5,l4)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if l5!=0{d=i
goto c
}
u= *_i32(a,uint32(l0))
v=int32(*_u8(a,uint32(u)+84))
*_u8(a,uint32(b)+18)=uint8(v)
c=i
d:if c==0{e=f
goto b
}
l= *_i32(a,uint32(l0))
*_i32(a,uint32(l)+64)=c
Fn22921(m,l,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0))
F=Fn22912(m,E,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return F
c:if l5==0{c=d
goto d
}
if d!=0{c=d
goto d
}
y= *_i32(a,uint32(l0))
j=int32(*_u8(a,uint32(y)+84))
z=int32(*_u8(a,uint32(b)+16))
if z&2==0{goto h
}
k=j&255
A=int32(*_u8(a,uint32(b)+18))
if k==A{e=f
goto b
}
B=Fn22994(m,b,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=B
goto d
f:w=Fn22992(m,b,l2,l3,l4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=w
goto c
g:p=Fn22992(m,b,l2,l3,l4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u16(a,uint32(b)+16))
s=r|512
*_u16(a,uint32(b)+16)=uint16(s)
d=p
goto c
h: *_u8(a,uint32(b)+18)=uint8(j)
return 0
}
func Fn23106(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,x,y,i,j,k,l,n,o,p,b,z,A,c,e int32
var q,B,C,r,f,s,t,u,v,d,D,E,w int32
g=l1
*_u8(a,uint32(l0)+84)=uint8(g)
h= *_i32(a,uint32(l0)+444)
if h!=0{goto d
}
j=l0+436
k=l0+440
e:l=28167332
n= *_i32(a,uint32(j))
if n==0{f=l
goto a
}
o=k
p=n
f:b= *_i32(a,uint32(o))
z= *_i32(a,uint32(b)+16)
if z!= -1458796171{goto b
}
A= *_i32(a,uint32(b)+12)
c=0
g:e=int32(*_u8(a,uint32(c+A)))
q=int32(*_u8(a,uint32(c)+uint32(_consts[167])))
if e==q{goto h
}
B=int32(*_u8(a,uint32(e)+uint32(_consts[168])))
C=int32(*_u8(a,uint32(q)+uint32(_consts[168])))
if B!=C{goto b
}
i:c=c+1
goto g
d:x= *_i32(a,uint32(l0)+432)
y=base.I32_rem_u_s(int32(-1458796171),x)
i=h+y<<3
j=i
k=i+4
goto e
a:s= *_i32(a,uint32(f)+8)
t=20
if s!=0{goto j
}
u=0
k: *_i32(a,uint32(l0)+8)=u
v= *_i32(a,uint32(l0)+4)
if v!=0{goto l
}
c:return
m:f=l
goto a
b:r=p-1
if r!=0{o=b
p=r
goto f
}
goto m
h:if e!=0{goto i
}
f=b
goto a
j:u=s+g*t-t
goto k
l:d=v
n:D=int32(*_u16(a,uint32(d)+152))
E=D&65532|2
*_u16(a,uint32(d)+152)=uint16(E)
w= *_i32(a,uint32(d)+8)
if w!=0{d=w
goto n
}
goto c
goto c
}
func Fn23121(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,j,k,l,n,b,o,e,p,q,f,r,c,d int32
var s,t,u,v,w,x,y,z,A,B,C,D int32
_,_,_=l,w,y
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+8)
Fn22887(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn23122(m,l0,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(j)+24)
if o!=0{goto d
}
if b==0{goto b
}
e:q= *_i32(a,uint32(b)+36)
f=q-1
*_i32(a,uint32(b)+36)=f
if f!=0{goto b
}
Fn23123(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c= *_i32(a,uint32(b)+44)
d= *_i32(a,uint32(b)+48)
if d!=0{goto f
}
*(*int32)(unsafe.Add(a,_consts[169]))=c
g:if c!=0{goto h
}
i:s= *(*int32)(unsafe.Add(a,_consts[162]))
if s!=0{goto j
}
k:A= *(*int32)(unsafe.Add(a,_consts[163]))
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:Fn23124(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=m.G0
m.G0=D+32
return 0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d: *_i32(a,uint32(l0)+12)= -1
e= *_i32(a,uint32(l0)+28)
p= *_i32(a,uint32(b)+32)
*_i32(a,uint32(e)+8)=p
*_i32(a,uint32(b)+32)=e
*_i32(a,uint32(l0)+28)=0
goto e
f: *_i32(a,uint32(d)+44)=c
goto g
h: *_i32(a,uint32(c)+48)=d
goto i
j:t= *(*int32)(unsafe.Add(a,_consts[164]))
u=m.T0[t].(func(*base.Module,int32)int32)(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=28166848
x= *(*int32)(unsafe.Add(a,_consts[165]))
*(*int32)(unsafe.Add(a,_consts[165]))=x-u
y=28166884
z= *(*int32)(unsafe.Add(a,_consts[166]))
*(*int32)(unsafe.Add(a,_consts[166]))=z-1
goto k
}
func Fn23421(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,n,e,o,b,p,q,r,g,s,h,d,t,i,j,f int32
var u,k,v,w,x,y,z int32
var c int64
l=l1
n=m.G0
e=n-16
m.G0=e
o= *_i32(a,uint32(l0))
b=Fn22872(m,o,52)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b!=0{goto e
}
if l2!=0{goto f
}
c:if l3==0{goto b
}
y= *_i32(a,uint32(l0))
Fn22853(m,y,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=e+16
return b
a:return 0
e:c=0
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
q=65535
*_u16(a,uint32(b)+34)=uint16(q)
*_u8(a,uint32(b))=uint8(l)
if l3!=0{goto g
}
h=0
d=1
h: *_i32(a,uint32(b)+24)=d
if l2==0{f=d
goto d
}
*_i32(a,uint32(b)+12)=l2
t= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=h|t&4194824
i= *_i32(a,uint32(l2)+24)
if i<d{f=d
goto d
}
j=i+1
*_i32(a,uint32(b)+24)=j
f=j
d:u= *_i32(a,uint32(l0))
k= *_i32(a,uint32(u)+132)
if f<=k{goto b
}
*_i32(a,uint32(e))=k
Fn22913(m,l0,9538071,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g: *_i32(a,uint32(b)+16)=l3
r= *_i32(a,uint32(l3)+4)
g=r&4194824
*_i32(a,uint32(b)+4)=g
s= *_i32(a,uint32(l3)+24)
h=g
d=s+1
goto h
f:w= *_i32(a,uint32(l0))
Fn22853(m,w,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
goto c
}
func Fn23872(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,h,d,i,c,b,j,e,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F int32
_,_,_=l,z,B
f=m.G0
g=m.G4
if f-g<65536{goto e
}
h=m.G0
d=h-16
m.G0=d
i= *_i32(a,uint32(l0))
c= *_i32(a,uint32(i)+20)
*_i32(a,uint32(d)+12)=l2
b=Fn22929(m,c,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto f
}
Fn22993(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=d+16
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:e=1
*_i32(a,uint32(l0)+20)=e
k= *_i32(a,uint32(l0))
l=Fn22917(m,k,b,-1,e,-1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto c
}
o= *_i32(a,uint32(c)+356)
if uint32(o)<=uint32(b){goto d
}
p= *_i32(a,uint32(c)+348)
if uint32(p)<=uint32(b){goto g
}
r= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(r){goto d
}
s= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=s
*_i32(a,uint32(c)+336)=b
goto b
c:v= *(*int32)(unsafe.Add(a,_consts[162]))
if v!=0{goto h
}
i:D= *(*int32)(unsafe.Add(a,_consts[163]))
m.T0[D].(func(*base.Module,int32))(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
d:t= *_i32(a,uint32(c)+528)
if t==0{goto c
}
Fn22852(m,c,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:q= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=q
*_i32(a,uint32(c)+344)=b
goto b
h:w= *(*int32)(unsafe.Add(a,_consts[164]))
x=m.T0[w].(func(*base.Module,int32)int32)(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=28166848
A= *(*int32)(unsafe.Add(a,_consts[165]))
*(*int32)(unsafe.Add(a,_consts[165]))=A-x
B=28166884
C= *(*int32)(unsafe.Add(a,_consts[166]))
*(*int32)(unsafe.Add(a,_consts[166]))=C-1
goto i
}
func Fn23887(m*base.Module,l0 int32){a:=m.M
var i,t,u,v,w,b,c,x,y,z,d,A,B,C,e,D int32
var E,F int32
var f,j,g,G,k,h,l,n,o,p,q,H,r,I,s int64
i= *_i32(a,uint32(l0)+8)
t=int32(*_i16(a,uint32(i)+16))
if 0<=t{goto c
}
w= *_i32(a,uint32(i)+8)
b=w
d:if b==0{goto b
}
f= *_i64(a,uint32(b)+8)
if f<=0{goto b
}
j= *_i64(a,uint32(b))
g=base.I64_div_s(j,f)
if base.I32_wrap_i64(g)==0{goto e
}
h= *_i64(a,uint32(b)+16)
l=base.I64_extend32_s(g)
n=j-l*f
o=32
p=(g<<(uint(o)%64)+4294967296)>>(uint(o)%64)
q=n*p
if h<q{goto f
}
I=base.I64_div_s(h-q,l)
s=n+I+1
e= *_i32(a,uint32(l0))
D=int32(*_u8(a,uint32(e)+17))
if D&144!=0{goto g
}
F=4
*_u16(a,uint32(e)+16)=uint16(F)
*_i64(a,uint32(e))=s
b:return
c:u=Fn23012(m,l0,24)
a=m.M
v=m.ExcPending
if v==0{b=u
goto d
}
a:return
e:G= *_i64(a,uint32(b)+16)
k=G+1
c= *_i32(a,uint32(l0))
x=int32(*_u8(a,uint32(c)+17))
if x&144==0{z=4
*_u16(a,uint32(c)+16)=uint16(z)
*_i64(a,uint32(c))=k
return
}
Fn22916(m,c,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
f:H=base.I64_div_s(h,p)
r=H+1
d= *_i32(a,uint32(l0))
A=int32(*_u8(a,uint32(d)+17))
if A&144==0{C=4
*_u16(a,uint32(d)+16)=uint16(C)
*_i64(a,uint32(d))=r
return
}
Fn22916(m,d,r)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
g:Fn22916(m,e,s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
}
func Fn24082(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,o,f,w,x,y,i,z,p,A,j,B,C,q,D int32
var E,d,e,F,G,r,H,I,J,K,L,k,s,N,t,O int32
var l,P,n,u,Q,v,R,S int32
var h,g,T,U,V int64
b= *_i32(a,uint32(l1)+44)
c= *_i32(a,uint32(l1)+40)
f:o= *_i32(a,uint32(c)+4)
if o!=0{goto g
}
f=0
w= *_i32(a,uint32(b)+4)
if w!=0{goto h
}
h= *_i64(a,uint32(b)+24)
g= *_i64(a,uint32(c)+24)
x= *_i32(a,uint32(l0)+12)
if x==0{goto i
}
if h<g{goto j
}
if g<h{goto c
}
j=0
d:B= *_i32(a,uint32(b)+8)
if B!=0{d=j
e=f
goto a
}
C= *_i32(a,uint32(c)+16)
q=m.T0[C].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,c,0,0)
a=m.M
D=m.ExcPending
if D!=0{goto e
}
if q==0{goto f
}
E= *_i32(a,uint32(c)+4)
d=q
e=E
a: *_i32(a,uint32(l1)+4)=e
F= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=F
V= *_i64(a,uint32(c)+24)
*_i64(a,uint32(l1)+24)=V
G= *_i32(a,uint32(c)+4)
if G!=0{goto k
}
l:return d
g:d=0
e=o
goto a
h:d=0
e=f
goto a
c:y= *_i32(a,uint32(b)+16)
i=m.T0[y].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,b,1,g)
a=m.M
z=m.ExcPending
if z!=0{goto e
}
p= *_i32(a,uint32(c)+4)
A= *_i32(a,uint32(b)+4)
if p|A!=0{goto m
}
T= *_i64(a,uint32(c)+24)
U= *_i64(a,uint32(b)+24)
if T!=U{d=i
e=f
goto a
}
j=i
goto d
n:if h<g{goto c
}
j=0
goto d
i:if h<=g{goto n
}
d=0
e=f
goto a
j:d=0
e=f
goto a
e:return 0
m:d=i
e=p
goto a
k:r=0
H=m.G0
I=m.G4
if H-I<65536{goto o
}
J=m.G0
m.G0=J-32
K= *_i32(a,uint32(b))
switch K-4{case 0,5:goto p
default:}
L= *_i32(a,uint32(b)+36)
if L<=0{goto b
}
k=b+40
s=r
q:N= *_i32(a,uint32(k))
Fn24098(m,N)
a=m.M
t=s+1
O= *_i32(a,uint32(b)+36)
if t<O{k=k+4
s=t
goto q
}
b:S=m.G0
m.G0=S+32
goto l
o:base.Wasm_trap_unreachable()
for{}
p:l= *_i32(a,uint32(b)+32)
P= *_i32(a,uint32(l)+8)
if P<=0{goto b
}
n=l+12
u=r
r:Q= *_i32(a,uint32(n))
*_i32(a,uint32(Q)+8)=0
v=u+1
R= *_i32(a,uint32(l)+8)
if v<R{n=n+4
u=v
goto r
}
goto b
goto b
}
func Fn24232(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,k,l,n,o,e,p,f,g,q,r,s,h,t,b,i int32
var u,v,w,x,y,z,A,B,C,D,E,c,F int32
var G,j int64
_,_=z,B
d=0
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
if l1==0{c=d
goto b
}
o= *_i32(a,uint32(l1)+16)
e=o-1
*_i32(a,uint32(l1)+16)=e
if e!=0{c=d
goto b
}
p= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=p-1
G= *_i64(a,uint32(l1)+8)
if G==1{goto d
}
e:f= *_i32(a,uint32(l1))
if f!=0{goto f
}
g:r=Fn24249(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=r
h:j= *_i64(a,uint32(l1)+8)
if j!=0{goto i
}
j:v= *(*int32)(unsafe.Add(a,_consts[162]))
if v!=0{goto k
}
l:D= *(*int32)(unsafe.Add(a,_consts[163]))
m.T0[D].(func(*base.Module,int32))(m,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=h
b:F=m.G0
m.G0=F+32
return c
c:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l0)+28)= -1
goto e
f:g=Fn24232(m,l0,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if g!=0{h=g
goto h
}
goto g
a:return 0
i:t=base.I32_rem_u_s(base.I32_wrap_i64(j),int32(97))
b=l0+t<<2+112
m:i= *_i32(a,uint32(b))
if l1!=i{b=i+28
goto m
}
u= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b))=u
*_i32(a,uint32(l1)+28)=0
goto j
k:w= *(*int32)(unsafe.Add(a,_consts[164]))
x=m.T0[w].(func(*base.Module,int32)int32)(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=28166848
A= *(*int32)(unsafe.Add(a,_consts[165]))
*(*int32)(unsafe.Add(a,_consts[165]))=A-x
B=28166884
C= *(*int32)(unsafe.Add(a,_consts[166]))
*(*int32)(unsafe.Add(a,_consts[166]))=C-1
goto l
}
func Fn24237(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,i,p,q,c,j,g,k,r,s,l,t,u,v,d,n int32
var o,h,w,x,y,z,b,e int32
var A,B,C,D,E,F,G,H,I int64
f=int32(*_u8(a,uint32(l0)+5))
if f!=0{c=l0+40
goto b
}
i=0
p= *_i32(a,uint32(l0)+24)
if p==i{c=i
goto b
}
q= *_i32(a,uint32(l0)+32)
c=q
b:j=0
g=l0+(j-f)<<2+68
k= *_i32(a,uint32(g))
if k==j{goto c
}
d=0
n=k
d:if d!=0{e=d
goto a
}
if c==0{e=d
goto a
}
o=int32(*_u8(a,uint32(c)+18))
h= *_i32(a,uint32(n)+24)
w=int32(*_u8(a,uint32(h)+2))
x=int32(*_u8(a,uint32(h)+3))
if uint32(w<<8|x)<=uint32(o){e=4
goto a
}
y= *_i32(a,uint32(l0))
z=int32(*_u8(a,uint32(y)+23))
b=h+z*o
B=int64(*_u8(a,uint32(b+5)))
C=int64(*_u8(a,uint32(b+4)))
D=int64(*_u8(a,uint32(b+6)))
E=int64(*_u8(a,uint32(b+7)))
F=int64(*_u8(a,uint32(b+8)))
G=int64(*_u8(a,uint32(b+9)))
H=int64(*_u8(a,uint32(b+10)))
I=int64(*_u8(a,uint32(b+11)))
*_i64(a,uint32(l1))=B<<48|C<<56|D<<40|E<<32|F<<24|G<<16|H<<8+I
e=0
a:return e
c:r= *_i32(a,uint32(l0))
if f!=1{goto e
}
l=l0+48
f:A= *_i64(a,uint32(l))
t=Fn24230(m,r,A,0,g)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
v= *_i32(a,uint32(g))
d=t
n=v
goto d
e:s= *_i32(a,uint32(l0)+32)
l=s+8
goto f
g:return 0
}
func Fn24253(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,z,A,c,B,h,i,j,C,e,f,k,g,l,n,o int32
var D,E,p,q,r,F int32
var b,s,t,u,v,w,x,y int64
d= *_i32(a,uint32(l1)+24)
z=int32(*_u8(a,uint32(d)+2))
A=int32(*_u8(a,uint32(d)+3))
c=z<<8|A
B= *_i32(a,uint32(l0)+16)
h=int32(*_u8(a,uint32(l0)+23))
i=base.I32_div_s(B-4,h)
if c<i{j=d+h*c
b= *_i64(a,uint32(l2))
s=56
t=65280
u=40
v=16711680
w=24
x=4278190080
y=8
*_i64(a,uint32(j+4))=b<<(uint(s)%64)|b&t<<(uint(u)%64)|(b&v<<(uint(w)%64)|b&x<<(uint(y)%64))|(int64(uint64(b)>>(uint(y)%64))&x|int64(uint64(b)>>(uint(w)%64))&v|(int64(uint64(b)>>(uint(u)%64))&t|int64(uint64(b)>>(uint(s)%64))))
C=int32(*_u8(a,uint32(l0)+21))
if C!=0{e=j+12
f=l2+8
k=0
for{g= *_i32(a,uint32(f))
l=8
*_i32(a,uint32(e))=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(l)%32))^base.I32_rotr(g,l)
n=4
o=k+1
D=int32(*_u8(a,uint32(l0)+21))
if uint32(o)<uint32(D){e=e+n
f=f+n
k=o
continue
}
break
break
}
}else{}
E= *_i32(a,uint32(l1)+24)
p=1
q=c+p
r=8
F=q<<(uint(r)%32)|int32(uint32(q&65280)>>(uint(r)%32))
*_u16(a,uint32(E)+2)=uint16(F)
*_i32(a,uint32(l1)+20)=p
}else{}
return base.B2i32(c==i)
}
func Fn24480(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var F,b,c,G,j,f,H,I,k,J,K,L,N,O,P,g int32
var Q,l,R,S,T,U,n,o,h,V,p,q,r,i,W,X int32
var s,t,d,u,Y,Z,v,w,x,y,z,e,A,aa,ab,B int32
var C,D,ac,ad,E int32
F=m.G0
b=F-32
m.G0=b
if l2==258{goto d
}
E=0
e:m.G0=b+32
return E
d:c= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=l1
j=c+112
f= *_i32(a,uint32(j))
if f==0{goto f
}
H= *_i32(a,uint32(f)+8)
I= *_i32(a,uint32(f)+12)
k=base.B2i32(uint32(I)<=uint32(H))
g:if k==0{goto h
}
i:O=Fn24474(m,l0,l1)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
g=O
j:if l1==0{goto a
}
Q=int32(*_u8(a,uint32(l1)+1075))
if Q&64==0{goto a
}
l= *_i32(a,uint32(l1)+2064)
if l!=0{goto k
}
l:S= *_i32(a,uint32(l0))
T= *_i32(a,uint32(S)+8)
if T<=0{goto a
}
U= *_i32(a,uint32(c))
n= *_i32(a,uint32(c)+148)
o= -1
h=Fn25435(m,U,base.I64_extend_i32_s(n))
a=m.M
if h==0{i=o
goto c
}
V=int32(*_u8(a,uint32(h)+92))
if V&2!=0{i=o
goto c
}
p= *_i32(a,uint32(h)+60)
q=0
if q<p{goto m
}
r=q
n:i=r
c:W= *_i32(a,uint32(c))
X= *_i32(a,uint32(W)+1516)
s=0
t= *_i32(a,uint32(j))
if t==s{goto o
}
d=t
u=s
p:Y= *_i32(a,uint32(d)+12)
Z= *_i32(a,uint32(d)+8)
v=Y+u-Z
w= *_i32(a,uint32(d))
if w!=0{d=w
u=v
goto p
}
x=v
q:y=0
z= *_i32(a,uint32(c+40))
if z==y{goto r
}
e=z
A=y
s:aa= *_i32(a,uint32(e)+12)
ab= *_i32(a,uint32(e)+8)
B=aa+A-ab
C= *_i32(a,uint32(e))
if C!=0{e=C
A=B
goto s
}
D=B
t: *_i32(a,uint32(b+20))=D
*_i32(a,uint32(b+16))=x
*_i32(a,uint32(b)+12)=X
*_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=n
Fn24491(m,l1,l0,9525566,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
a:ad= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(ad)+4)=G
E=g
goto e
f:k=1
goto g
h:J= *_i32(a,uint32(c))
K= *_i32(a,uint32(c)+148)
L=Fn25521(m,J,K)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L< -900{g=55
goto j
}
goto i
b:return 0
k:R= *_i32(a,uint32(l)+4)
if R<=0{goto a
}
goto l
m:r=p
goto n
o:x=0
goto q
r:D=0
goto t
}
func Fn24584(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,s,b,t,u,i,d,v,f,w,x,g,j,k,l,e int32
var y,z,n,A,o,p,B,C,D,E,F,q,r,G,H,I int32
var J,K,c int32
var L,N int64
_=H
h=0
s=m.G0
b=s-160
m.G0=b
t=int32(*_u8(a,uint32(l0)+1066))
if t==h{c=h
goto a
}
L= *_i64(a,uint32(l0)+512)
u=m.G0
i=16
d=u-i
m.G0=d
*_i64(a,uint32(d)+8)=L
v=Fn37814(m,d+8,b+112)
a=m.M
m.G0=d+i
if v!=0{goto c
}
f=43
d:if f!=0{goto e
}
x=int32(*_u8(a,uint32(l0)+1066))
g=(x-1)&255
if 2<uint32(g){c=43
goto a
}
j= *_i32(a,uint32(g<<2)+uint32(_consts[170]))
k=int32(*_u8(a,uint32(g)+uint32(_consts[171])))
l= *_i32(a,uint32(l0)+488)
if l!=0{goto f
}
g:p=0
h:if p!=0{c=0
goto a
}
B= *_i32(a,uint32(b)+132)
*_i32(a,uint32(b+16))=B+1900
C= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b+20))=C
N= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b+24))=base.I64_rotl(N,int64(32))
*_i32(a,uint32(b))=j
D= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+8)=D
E= *_i32(a,uint32(b)+128)
F= *_i32(a,uint32(E<<2)+uint32(_consts[172]))
*_i32(a,uint32(b)+12)=F
q= *_i32(a,uint32(b)+136)
if q!=0{goto i
}
r=6
j:G= *_i32(a,uint32(r<<2)+uint32(_consts[173]))
*_i32(a,uint32(b)+4)=G
H=Fn24725(m,b+32,80,9835451,b)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J=Fn25395(m,l1,b+32)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
c=J
a:m.G0=b+160
return c
c:f=0
goto d
e:Fn24486(m,l0,9290466,0)
a=m.M
w=m.ExcPending
if w==0{c=f
goto a
}
b:return 0
f:e=l
k:y= *_i32(a,uint32(e))
z=Fn25110(m,y,j,k)
a=m.M
if z!=0{goto l
}
m:o= *_i32(a,uint32(e)+4)
if o!=0{e=o
goto k
}
goto g
l:n= *_i32(a,uint32(e))
A=int32(*_u8(a,uint32(n+k)))
if A&254==58{p=n
goto h
}
goto m
i:r=q-1
goto j
}
func Fn24624(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var v,b,w,h,i,j,x,y,c,o,p,k,q,z,A,r int32
var g,B,C,d,l,D,E,f,F,s,G,H,I,J,K,L int32
var n,N,O,t,u,e int32
v=m.G0
b=v-32
m.G0=b
if l1==0{goto g
}
w= *_i32(a,uint32(l6)+8)
h= -902
i=0
j=Fn25435(m,l0,base.I64_extend_i32_s(l1))
a=m.M
if j==i{c=i
goto c
}
x=int32(*_u8(a,uint32(j)+92))
if x&2!=0{c=i
goto c
}
y= *_i32(a,uint32(j)+44)
c=y
c:if c==0{e=h
goto a
}
o=w+104
p= *_i32(a,uint32(c)+4)
k=0
q= *_i32(a,uint32(o))
if q==k{d=k
goto d
}
z= *_i32(a,uint32(o)+8)
A=base.I32_rem_u_s(p,z)
r=q+A<<2
h:g= *_i32(a,uint32(r))
if g==0{d=k
goto d
}
B= *_i32(a,uint32(g)+8)
if p!=B{r=g
goto h
}
C= *_i32(a,uint32(g)+4)
d=C
d:if d==0{e=h
goto a
}
l=Fn24283(m,d,l2,l3,b+28)
a=m.M
D=m.ExcPending
if D!=0{goto e
}
if l==81{goto i
}
if l!=0{e=h
goto a
}
E= *_i32(a,uint32(b)+28)
f=E
j:F=int32(*_u8(a,uint32(c)+1075))
if F&64==0{goto b
}
s= *_i32(a,uint32(c)+2064)
if s!=0{goto k
}
l:H= *_i32(a,uint32(l6))
I= *_i32(a,uint32(H)+8)
if I<=0{goto b
}
J=int32(*_u8(a,uint32(d)+144))
*_i32(a,uint32(b+16))=l
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+8)=int32(uint32(J)>>6)&1
Fn24491(m,c,l6,9106266,b)
a=m.M
K=m.ExcPending
if K!=0{goto e
}
b:L=int32(*_u8(a,uint32(d)+144))
if L&64==0{goto f
}
n= *_i32(a,uint32(d))
if n==0{goto m
}
N= *_i32(a,uint32(n)+8)
O= *_i32(a,uint32(n)+12)
t=base.B2i32(uint32(O)<=uint32(N))
n:if t==0{goto f
}
*_i32(a,uint32(l4))=1
e=f
a:m.G0=b+32
return e
g:e= -501
goto a
e:return 0
i:f=0
goto j
k:G= *_i32(a,uint32(s)+4)
if G<=0{goto b
}
goto l
f:if f!=0{goto o
}
u= -508
p:e=u
goto a
m:t=1
goto n
o:u=f
goto p
}
func Fn24874(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,b,k,l,e,n,o,f,p,q,d,g,r,h,s,t int32
var u,v,w,c,x,i int32
j=m.G0
b=j-16
m.G0=b
k=Fn24834(m,l0,l2,b+12,l4)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
e= *_i32(a,uint32(b)+12)
n=int32(*_u8(a,uint32(l1)+155))
if n&64==0{goto d
}
e: *_i32(a,uint32(l3))=e
if e==421{goto f
}
i=k
g:m.G0=b+16
return i
b:return 0
d: *_i32(a,uint32(l0)+2332)=e
goto e
f:if l0==0{goto h
}
o=int32(*_u8(a,uint32(l0)+1075))
if o&64==0{goto c
}
f= *_i32(a,uint32(l0)+2064)
if f!=0{goto i
}
j:Fn24489(m,l0,8453550,0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c:d=l1+152
g=int32(*_u8(a,uint32(l1)+152))
if g==0{c=d
goto a
}
r=int32(*_u8(a,uint32(l0)+1075))
if r&64==0{c=d
goto a
}
h= *_i32(a,uint32(l0)+2064)
if h!=0{goto k
}
u= *(*int32)(unsafe.Add(a,_consts[174]))
if u<=0{c=d
goto a
}
l: *_i32(a,uint32(b)+4)=9237888
v= *_i32(a,uint32(g<<2)+uint32(_consts[175]))
*_i32(a,uint32(b))=v
Fn24498(m,l0,9158798,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
c=d
a:x=0
*_u8(a,uint32(c))=uint8(x)
i=28
goto g
h:c=l1+152
goto a
i:p= *_i32(a,uint32(f)+4)
if p<=0{goto c
}
goto j
k:s= *_i32(a,uint32(h)+4)
if s<=0{c=d
goto a
}
t= *(*int32)(unsafe.Add(a,_consts[174]))
if 0<t{goto l
}
c=d
goto a
}
func Fn24898(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,j,f,k,o,p,g,l,h,n,q,r,s,t int32
var u,v,w,c,i int32
d=m.G0
b=d+ -64
m.G0=b
e= *_i32(a,uint32(l2)+8)
if e!=0{goto d
}
g= *_i32(a,uint32(l2)+12)
if g!=0{goto e
}
Fn24486(m,l0,9483252,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=3
c:m.G0=b- -64
return i
b:if c!=0{i=c
goto c
}
*_i32(a,uint32(l1)+128)=9
i=0
goto c
f: *_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+32)=e
v=Fn24897(m,l0,l1,9158636,d+-32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=v
goto b
d:j= *_i32(a,uint32(l2)+16)
if j!=0{goto g
}
f=9844351
h:k= *_i32(a,uint32(l2)+20)
if k==0{goto f
}
*_i32(a,uint32(b)+56)=k
*_i32(a,uint32(b)+52)=f
*_i32(a,uint32(b)+48)=e
o=Fn24897(m,l0,l1,9336636,d+-16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=o
goto b
g:f=j
goto h
a:return 0
e:l= *_i32(a,uint32(l2)+16)
if l!=0{goto i
}
h=9844351
j:n= *_i32(a,uint32(l2)+20)
if n!=0{goto k
}
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=g
s=Fn24897(m,l0,l1,9158640,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=s
goto b
i:h=l
goto j
k: *_i32(a,uint32(b)+24)=n
*_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+16)=g
q=Fn24897(m,l0,l1,9336640,d+-48)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=q
goto b
}
func Fn25395(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,d,g,e,b,t,u,v,h,c,l,n,o,p,f,q int32
var w,i,x,y,z,A,j,B,r,s int32
k= *_i32(a,uint32(l0)+4)
d=Fn37997(m,l1)
a=m.M
g=k+d
e=g+1
b= *_i32(a,uint32(l0)+12)
if uint32(b)<uint32(e){goto b
}
h= *_i32(a,uint32(l0)+8)
if h!=0{goto c
}
n=32
if uint32(e)<=uint32(n){goto d
}
o=e
e:if uint32(b)<32{goto f
}
p=o
g:f=p
h:q= *_i32(a,uint32(l0))
if f!=h{goto i
}
j=q
j:if d!=0{goto k
}
r=j
l: *_i32(a,uint32(l0)+4)=g
s=0
*_u8(a,uint32(r+g))=uint8(s)
return s
b:t= *_i32(a,uint32(l0))
u= *(*int32)(unsafe.Add(a,_consts[176]))
m.T0[u].(func(*base.Module,int32))(m,t)
a=m.M
v=m.ExcPending
if v==0{*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
return 100
}
a:return 0
c:c=h
m:if uint32(c)<uint32(e){c=c<<1
goto m
}
if uint32(c)<uint32(b){goto n
}
l=b
o:f=l
goto h
n:l=c
goto o
d:o=n
goto e
f:p=b
goto g
i:w= *(*int32)(unsafe.Add(a,_consts[177]))
i=m.T0[w].(func(*base.Module,int32,int32)int32)(m,q,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if i!=0{*_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l0))=i
j=i
goto j
}
y= *_i32(a,uint32(l0))
z= *(*int32)(unsafe.Add(a,_consts[176]))
m.T0[z].(func(*base.Module,int32))(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
return 27
k:if d!=0{goto p
}
q:B= *_i32(a,uint32(l0))
r=B
goto l
p:base.MemoryCopy(m,j+k,l1,d)
goto q
}
func Fn25648(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aO,b,ae,aP,d,e,af,o,B,aQ,ag,C,ah,D,E,ai int32
var aj,F,aR,G,f,aS,ak,al,H,k,I,p,am,J,an,ao int32
var u,v,ap,aq,aT,w,ar,K,l,L,q,as,N,at,au,x int32
var y,av,aw,aU,ax,O,n,P,r,ay,Q,az,aA,z,A,aB int32
var aC,aV,g,aD,s,R,aW,aE,S,aF,T,U,aG,aH,V,aX int32
var W,h,i,aI,t,X,aY,aJ,Y,aK,Z,aa,aL,aM,ab,aZ int32
var ac,j,ad,a0,a1,a2,a3,a4,a5,a6,aN,a7,a8,a9,c int32
aO=m.G0
b=aO-48
m.G0=b
ae= *_i32(a,uint32(l3))
if ae!=0{goto i
}
j:d= -1
if uint32(l2)<19{c=d
goto a
}
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=l1
e=b+8
af=b+20
o= -1
if e==0{f=o
goto b
}
B= *_i32(a,uint32(e)+8)
aQ= *_i32(a,uint32(e))
ag=B+aQ
C= *_i32(a,uint32(e)+4)
ah=ag-C
if uint32(ah)<4{f=o
goto b
}
if uint32(B)<uint32(ah){f=o
goto b
}
D= *_i32(a,uint32(C))
E=C+4
*_i32(a,uint32(e)+4)=E
ai=ag-E
if uint32(B)<uint32(ai){f=o
goto b
}
aj=8
F=int32(uint32((D^base.I32_rotr(D,int32(16)))&-16711936)>>(uint(aj)%32))^base.I32_rotr(D,aj)
if uint32(ai)<uint32(F){f=o
goto b
}
*_i32(a,uint32(b+32))=E
aR= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=aR+F
G=0
if af==G{f=G
goto b
}
*_i32(a,uint32(af))=F
f=G
b:if f!=0{c=d
goto a
}
aS= *_i32(a,uint32(b)+20)
switch aS-7{case 0:goto k
default:c=d
case 5:goto l
}
a:m.G0=b+48
return c
i:Fn18570(m,ae)
a=m.M
aP=m.ExcPending
if aP==0{*_i32(a,uint32(l3))=0
goto j
}
m:return 0
e:g=b+8
aD=b+28
s= -1
if g==0{h=s
goto c
}
R= *_i32(a,uint32(g)+8)
aW= *_i32(a,uint32(g))
aE=R+aW
S= *_i32(a,uint32(g)+4)
aF=aE-S
if uint32(aF)<4{h=s
goto c
}
if uint32(R)<uint32(aF){h=s
goto c
}
T= *_i32(a,uint32(S))
U=S+4
*_i32(a,uint32(g)+4)=U
aG=aE-U
if uint32(R)<uint32(aG){h=s
goto c
}
aH=8
V=int32(uint32((T^base.I32_rotr(T,int32(16)))&-16711936)>>(uint(aH)%32))^base.I32_rotr(T,aH)
if uint32(aG)<uint32(V){h=s
goto c
}
*_i32(a,uint32(b+40))=U
aX= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=aX+V
W=0
if aD==W{h=W
goto c
}
*_i32(a,uint32(aD))=V
h=W
c:if h!=0{c=d
goto a
}
i=b+8
aI=b+24
t= -1
if i==0{j=t
goto d
}
X= *_i32(a,uint32(i)+8)
aY= *_i32(a,uint32(i))
aJ=X+aY
Y= *_i32(a,uint32(i)+4)
aK=aJ-Y
if uint32(aK)<4{j=t
goto d
}
if uint32(X)<uint32(aK){j=t
goto d
}
Z= *_i32(a,uint32(Y))
aa=Y+4
*_i32(a,uint32(i)+4)=aa
aL=aJ-aa
if uint32(X)<uint32(aL){j=t
goto d
}
aM=8
ab=int32(uint32((Z^base.I32_rotr(Z,int32(16)))&-16711936)>>(uint(aM)%32))^base.I32_rotr(Z,aM)
if uint32(aL)<uint32(ab){j=t
goto d
}
*_i32(a,uint32(b+36))=aa
aZ= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=aZ+ab
ac=0
if aI==ac{j=ac
goto d
}
*_i32(a,uint32(aI))=ab
j=ac
d:if j!=0{c=d
goto a
}
ad=b+8
a0= *_i32(a,uint32(ad)+4)
a1= *_i32(a,uint32(ad))
a2= *_i32(a,uint32(ad)+8)
if base.B2i32(uint32(a1+a2)<=uint32(a0))==0{c=d
goto a
}
a3= *_i32(a,uint32(b)+40)
a4= *_i32(a,uint32(b)+28)
a5= *_i32(a,uint32(b)+36)
a6= *_i32(a,uint32(b)+24)
aN=0
a7=Fn25611(m,b+44,a3,a4,a5,a6,aN,aN)
a=m.M
a8=m.ExcPending
if a8!=0{goto m
}
if a7!=0{c=d
goto a
}
a9= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l3))=a9
c=0
goto a
l:w= *_i32(a,uint32(b)+32)
ar=int32(*(*uint8)(unsafe.Add(a,_consts[178])))
if ar==0{goto n
}
K=9380755
l=w
L=11
q=ar
o:as=int32(*_u8(a,uint32(l)))
if q!=as{x=l
y=q
goto f
}
if as==0{x=l
y=q
goto f
}
if L==0{x=l
y=q
goto f
}
N=1
at=l+N
au=int32(*_u8(a,uint32(K)))
if au!=0{K=K+N
l=at
L=L-N
q=au
goto o
}
x=at
y=0
f:av=x
aw=y
p:aU=int32(*_u8(a,uint32(av)))
if aw-aU==0{goto e
}
ax=int32(*(*uint8)(unsafe.Add(a,_consts[179])))
if ax==0{goto q
}
O=9409945
n=w
P=11
r=ax
r:ay=int32(*_u8(a,uint32(n)))
if r!=ay{z=n
A=r
goto g
}
if ay==0{z=n
A=r
goto g
}
if P==0{z=n
A=r
goto g
}
Q=1
az=n+Q
aA=int32(*_u8(a,uint32(O)))
if aA!=0{O=O+Q
n=az
P=P-Q
r=aA
goto r
}
z=az
A=0
g:aB=z
aC=A
s:aV=int32(*_u8(a,uint32(aB)))
if aC-aV!=0{c=d
goto a
}
goto e
k:ak= *_i32(a,uint32(b)+32)
al=int32(*(*uint8)(unsafe.Add(a,_consts[180])))
if al==0{goto t
}
H=9149531
k=ak
I=6
p=al
u:am=int32(*_u8(a,uint32(k)))
if p!=am{u=k
v=p
goto h
}
if am==0{u=k
v=p
goto h
}
if I==0{u=k
v=p
goto h
}
J=1
an=k+J
ao=int32(*_u8(a,uint32(H)))
if ao!=0{H=H+J
k=an
I=I-J
p=ao
goto u
}
u=an
v=0
h:ap=u
aq=v
v:aT=int32(*_u8(a,uint32(ap)))
if aq-aT==0{goto e
}
c=d
goto a
t:ap=ak
aq=0
goto v
n:av=w
aw=0
goto p
q:aB=w
aC=0
goto s
}
func Fn25835(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E int32
_=u
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
if b==0{goto b
}
Fn25790(m,b,0)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn25790(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0))=0
Fn25804(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(b)+764)
Fn25824(m,b,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+764)=0
h= *_i32(a,uint32(b)+836)
Fn25824(m,b,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+836)=0
j= *_i32(a,uint32(b)+820)
Fn25824(m,b,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+820)=0
l= *_i32(a,uint32(b)+664)
Fn25824(m,b,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+664)=0
o= *_i32(a,uint32(b)+668)
Fn25824(m,b,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+668)=0
q= *_i32(a,uint32(b)+420)
Fn25824(m,b,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+420)=0
s= *_i32(a,uint32(b)+580)
Fn25824(m,b,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+580)=0
u=Fn15010(m,b+232)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+620)
Fn25824(m,b,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+620)=0
y= *_i32(a,uint32(b)+804)
Fn25824(m,b,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+804)=0
A= *_i32(a,uint32(b)+728)
Fn25824(m,b,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+728)=0
C= *_i32(a,uint32(b)+740)
Fn25824(m,b,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+740)=0
Fn25823(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:return
a:return
}
func Fn25981(m*base.Module,l0 int32)int32{a:=m.M
var v,i,j,w,x,h,k,c,y,l,z,d,n,A,o,B int32
var e,p,C,q,D,f,r,E,s,F,g,t,G,u,b int32
v= *_i32(a,uint32(l0)+8)
if v!=1684632167{goto b
}
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(i)+8)
if j==0{goto b
}
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(i))
h=x
k=j
c:c= *_i32(a,uint32(h))
y= *_i32(a,uint32(c)+152)
if w!=y{goto d
}
z= *_i32(a,uint32(c)+8)
d=0
n= *_i32(a,uint32(c)+100)
if n==d{b=d
goto a
}
A= *_i32(a,uint32(c)+92)
if z==825259617{goto e
}
o=24779699
f:B= *_i32(a,uint32(d+o))
e=A
p=n
g:C= *_i32(a,uint32(e))
if B!=C{goto h
}
return e
a:return b
b:D= *_i32(a,uint32(l0)+8)
f=0
r= *_i32(a,uint32(l0)+100)
if r==f{b=f
goto a
}
E= *_i32(a,uint32(l0)+92)
if D==825259617{goto i
}
s=24779699
j:F= *_i32(a,uint32(f+s))
g=E
t=r
k:G= *_i32(a,uint32(g))
if F!=G{goto l
}
b=g
goto a
d:l=k-1
if l!=0{h=h+4
k=l
goto c
}
goto b
e:o=9324513
goto f
h:q=p-1
if q!=0{e=e+72
p=q
goto g
}
b=d
goto a
i:s=9324513
goto j
l:u=t-1
if u!=0{g=g+72
t=u
goto k
}
b=f
goto a
}
func Fn27508(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var l,n,c,b,f,g,o,h,d,p,q,r,s,t,e,u int32
var v,w,x,y,z,i,A,B,j,C,k,D,E,F,G,H int32
l=l10
n= *_i32(a,uint32(l3))
c=n-l9
b=Fn26906(m,base.I64_extend_i32_u(c))
a=m.M
if c!=0{goto b
}
c:g=0
o=m.G0
h=16
d=o-h
m.G0=d
*_i32(a,uint32(d)+12)=g
p=Fn26908(m,base.I64_extend_i32_u(c),4,l4+l9,d+12)
a=m.M
m.G0=d+h
if p!=g{goto d
}
e:s= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=s+b
t= *_i32(a,uint32(l3))
e=t+b
*_i32(a,uint32(l3))=e
u= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=u+b
v= *_i32(a,uint32(l0)+uint32(_consts[182]))
if v==1{goto f
}
g:x= *_i32(a,uint32(l8))
if x!=0{goto a
}
y=int32(*_u8(a,uint32(l0)+uint32(_consts[183])))
if y!=1{goto a
}
if e!=0{goto h
}
i:i= *_i32(a,uint32(l1)+8)
if i!=0{goto j
}
k: *_i32(a,uint32(l7))=0
B= *_i32(a,uint32(l1)+4)
j=l4+B
C= *_i32(a,uint32(l0)+uint32(_consts[184]))
k=int32(*_u8(a,uint32(C)+244))
D=k<<2|58
*_u8(a,uint32(j))=uint8(D)
if k==1{goto l
}
m:E= *_i32(a,uint32(l3))
F= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l3))=E+F
G= *_i32(a,uint32(l5))
H= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l5))=G+H
a: *_i32(a,uint32(l8))=0
return
b:f=l9+l4
base.MemoryCopy(m,f+b,f,c)
goto c
d:q= *_i32(a,uint32(l0)+uint32(_consts[181]))
Fn26098(m,q,1,8793992,0)
a=m.M
r=m.ExcPending
if r==0{goto e
}
return
f:w= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=w+b
goto g
h:z= *_i32(a,uint32(l1)+8)
base.MemoryCopy(m,l4+z,l4,e)
goto i
j:A= *_i32(a,uint32(l1))
base.MemoryCopy(m,l4,A,i)
goto k
l: *_u8(a,uint32(j)+1)=uint8(l)
goto m
}
func Fn27618(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var l,e,n,b,o,d,p,q,f,g,h,i,r,j,s,k int32
var t int32
var c int64
l=l4
e=l5
n=m.G0
b=n-96
m.G0=b
if l3!=0{goto a
}
b:d=l1+l3*1336
p= *_i32(a,uint32(d+248))
q= *_i32(a,uint32(d+244))
c=0
*_i64(a,uint32(b)+88)=c
*_i64(a,uint32(b)+80)=c
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
f=0
*_u16(a,uint32(b)+30)=uint16(f)
*_u8(a,uint32(b)+29)=uint8(e)
*_u8(a,uint32(b)+28)=uint8(l)
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=l0
g=int32(*_u8(a,uint32(p+(l2<<2+24791040+q<<1))))
*_i32(a,uint32(b)+24)=b+32
*_i32(a,uint32(b)+20)=b- -64
if e!=0{goto c
}
d:Fn27610(m,l1+224,g&255,l3,17520,b+8)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
f:m.G0=b+96
return
a:o=int32(*_u8(a,uint32(l1)+236))
if o!=1{goto f
}
goto b
c:h=g&255
i=d+240
r= *_i32(a,uint32(i)+76)
j=int32(*_u8(a,uint32(h)+uint32(_consts[185])))
if j!=0{goto g
}
h:k=int32(*_u8(a,uint32(h)+uint32(_consts[186])))
if k!=0{goto i
}
j:goto d
g:s= *_i32(a,uint32(i)+72)
base.MemoryCopy(m,b- -64,s,j)
goto h
i:base.MemoryCopy(m,b+32,r,k)
goto j
e:return
}
func Fn29275(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var E,c,h,i,j,d,p,k,l,q,F,G,H,r,I,J int32
var K,L,N,s,O,P,Q,t,u,R,S,T,U,V,W,f int32
var X,v,Y,Z,aa,w,g,ab,e,x,ac,ad,y,ae,n,z int32
var A,B,af,ag,o,C,D,ah,b int32
var ai int64
E=m.G0
c=E-16
m.G0=c
h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(j)+16)
p= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(p)+16)
l= *_i32(a,uint32(p))
q= *_i32(a,uint32(l0)+20)
if q!=0{goto d
}
s=l2+8
O=int32(*_i16(a,uint32(l1)+2))
P= *_i32(a,uint32(j))
Q=int32(*_i16(a,uint32(l1)))
t=O+(P+d*Q)
if h!=0{goto e
}
U= *_i32(a,uint32(i)+12)
V=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l,k,t,d,s)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
f=V
c: *_i32(a,uint32(l2)+4)=f
X=int32(*_u16(a,uint32(l1)))
v=3
Y=X<<(uint(v)%32)
*_u16(a,uint32(c)+12)=uint16(Y)
Z=int32(*_u16(a,uint32(l1)+2))
aa=Z<<(uint(v)%32)
*_u16(a,uint32(c)+14)=uint16(aa)
w=c+12
g=l0+100
ab=m.G0
e=ab-16
m.G0=e
x=int32(*_u8(a,uint32(g)+8))
if x==4{b=0
goto a
}
ai=int64(*_i32(a,uint32(g)+24))
ac= *_i32(a,uint32(g)+12)
ad=int32(*_u16(a,uint32(w)+2))
y= *_i32(a,uint32(g))
ae=int32(*_u16(a,uint32(y)+2))
n=ad-ae
*_u16(a,uint32(e)+14)=uint16(n)
z=15
A=base.I32_extend16_s(n)>>(uint(z)%32)
B=n^A-A
af=int32(*_u16(a,uint32(w)))
ag=int32(*_u16(a,uint32(y)))
o=af-ag
*_u16(a,uint32(e)+12)=uint16(o)
C=base.I32_extend16_s(o)>>(uint(z)%32)
D=o^C-C
switch x{case 0:goto f
case 1:goto g
default:b=0
case 3:goto h
}
a:m.G0=e+16
*_i32(a,uint32(l2))=b
m.G0=c+16
return b+f
d:F=int32(*_i16(a,uint32(l1)+2))
G= *_i32(a,uint32(j))
H=int32(*_i16(a,uint32(l1)))
r=0
I= *_i32(a,uint32(l0)+24)
J= *_i32(a,uint32(l0)+28)
K= *_i32(a,uint32(i)+40)
L=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,F+(G+d*H),d,r,r,l,k,h,q,I,J,l2+8)
a=m.M
N=m.ExcPending
if N==0{f=L
goto c
}
b:return 0
e:u=0
R= *_i32(a,uint32(i)+20)
S=m.T0[R].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,t,d,u,u,l,k,s,h)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
f=S
goto c
h:b=(base.I32_extend16_s(B)+base.I32_extend16_s(D))>>3
goto a
g:b=(base.I32_extend16_s(B)+base.I32_extend16_s(D))>>2
goto a
f:ah=Fn29264(m,e+12,ac,l0+116)
a=m.M
b=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(ah)*ai- -8192)>>14))
goto a
}
func Fn29666(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32){a:=m.M
var p,bf,b,bg,bh,bi,q,bj,r,bk,ae,af,d,ag,ah,ai int32
var aj,bl,bm,ak,al,am,an,ao,s,ap,bn,c,aq,ar,as,at int32
var t,u,v,w,bo,bp,au,x,av,aw,ax,g,ay,y,z,A int32
var B,h,C,az,aA,D,e,bq,br,aB,bs,aC,bt,bu,aD,E int32
var aE,aF,aG,aH,aI,aJ,F,G,H,i,I,J,aK,aL,aM,j int32
var K,L,bv,bw,aN,bx,aO,aP,k,aQ,aR,aS,aT,aU,N,aV int32
var aW,aX,O,aY,P,Q,R,S,l,T,aZ,a0,U,f,by,bz int32
var a1,bA,a2,bB,V,a3,W,a4,a5,a6,a7,a8,X,Y,Z,n int32
var aa,ab,a9,ba,bb,o,ac,ad,bC,bD,bc,bE,bd int32
var be int64
p=0
bf=m.G0
b=bf-192
m.G0=b
if l0==p{s=p
goto a
}
bg= *_i32(a,uint32(l0)+4048)
bh= *_i32(a,uint32(bg))
bi=int32(*_u16(a,uint32(bh)+155))
q=int32(uint32(bi)>>7)&1
if q!=0{goto b
}
bj= *_i32(a,uint32(l0)+uint32(_consts[187]))
r=bj
c:bk=Fn26782(m,r)
a=m.M
if bk==0{s=p
goto a
}
ae=0
*_i32(a,uint32(b)+92)=ae
be=0
*_i64(a,uint32(b)+84)=be
*_i32(a,uint32(b)+72)=ae
*_i64(a,uint32(b)+64)=be
af=11
d= *_i32(a,uint32(l0)+uint32(_consts[188]))
if d<af{goto d
}
ag=21-d
e: *_i32(a,uint32(b)+80)=ag
ah=10
if d<=ah{goto f
}
ai=d
g: *_i32(a,uint32(b)+76)=ai-7
aj=0
*_i32(a,uint32(b)+16)=aj
bl= *_i32(a,uint32(l0)+uint32(_consts[189]))
bm= *_i32(a,uint32(bl)+140)
ak= *_i32(a,uint32(l0)+24)
al= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+12)=aj
am=1
an=2
if q!=0{goto h
}
ao=48
i:Fn29652(m,b+20,l6,l7,l2<<(uint(an)%32)>>(uint(ak)%32),l3<<(uint(an)%32)>>(uint(al)%32),al,ak,d,int32(uint32(bm)>>3)&am,q,r,l0+ao,b+12)
a=m.M
Fn29651(m,l5,l6,l4,b+20)
a=m.M
s=am
a:m.G0=b+192
if s==0{goto j
}
k:return
b:r=l1+252
goto c
d:ag=af
goto e
f:ai=ah
goto g
h:ao=28
goto i
j:ap=l13-1
if uint32(ap)<=2{goto l
}
c=0
m:if l8|l9==0{goto n
}
if l9==0{goto o
}
if l8==0{goto p
}
aP=1
k=int32(*_u16(a,uint32(c)+4))
aQ=2147483647
aR= *_i32(a,uint32(c))
aS=aR+k*l8<<2
aT=3
aU=(l7<<(uint(aT)%32)+l9-8)>>(uint(aT)%32)+k
N=0
if N<aU{goto q
}
aV=N
r:aW=0
if aW<l6{goto s
}
aX=aW
t:O=1
aY=int32(uint32(aS)>>4)
P=l5&aQ<<(uint(O)%32)
Q=((aP-int32(uint32(k)>>(uint(aP)%32)))*l11+l10)&aQ<<(uint(O)%32)-6
R=N
u:if R!=aV{goto v
}
bB=int32(*_u16(a,uint32(c)+4))
V=1
a3=aR+k*l9<<2
W=0
if W<l6{goto w
}
a4=W
x:a5=0
if a5<l7{goto y
}
a6=a5
z:a7=256
a8=int32(uint32(a3)>>4)
X= -768+int32(uint32(bB<<7&8388352+l5<<(uint(V)%32)-256)>>(uint(V)%32))<<(uint(V)%32)
Y=l5<<1
Z=W
A:if Z!=a4{goto B
}
goto k
l:bn= *_i32(a,uint32(ap<<2)+uint32(_consts[190]))
c=bn
goto m
n:aq=1
ar=0
if ar<l7{goto C
}
as=ar
D:at=1
t=l6<<(uint(at)%32)
u=l10<<(uint(aq)%32)
v=l5<<(uint(aq)%32)
w=as
E:if w!=0{goto F
}
return
C:as=l7
goto D
F:if t!=0{goto G
}
H:u=u+l11<<(uint(at)%32)
v=v+t
w=w-1
goto E
G:base.MemoryCopy(m,v,u,t)
goto H
o:bo= *_i32(a,uint32(c))
bp=int32(*_u16(a,uint32(c)+4))
au=bo+l8*bp<<2
x=0
if x<l7{goto I
}
av=x
J:aw=0
if aw<l6{goto K
}
ax=aw
L:g=1
ay=int32(uint32(au)>>4)
y=l5<<(uint(g)%32)
z=l10<<(uint(g)%32)-6
A=x
M:if A!=av{goto N
}
return
I:av=l7
goto J
K:ax=l6
goto L
N:B=ay
h=0
C=ay&15
O:if h==ax{goto P
}
az=4
aA=0
D=aA
e=aA
Q:if e!=16{goto R
}
aB=1
bs=Fn26126(m,(D- -64)>>7,l12)
a=m.M
*_u16(a,uint32(y+h<<(uint(aB)%32)))=uint16(bs)
aC=16
B=B+aC
h=h+aB
C=C+aC
goto O
P:y=y+l6<<(uint(g)%32)
z=z+l11<<(uint(g)%32)
A=A+1
goto M
R:bq=int32(*_i16(a,uint32(au&-256+B&15<<(uint(az)%32)+e)))
br=int32(*_u16(a,uint32(z+C>>(uint(az)%32)<<1+e)))
D=bq*br+D
e=e+2
goto Q
p:bt= *_i32(a,uint32(c))
bu=int32(*_u16(a,uint32(c)+4))
aD=bt+l9*bu<<2
E=0
if E<l6{goto S
}
aE=E
T:aF=0
if aF<l7{goto U
}
aG=aF
V:aH=1
aI=l11<<(uint(aH)%32)
aJ=int32(uint32(aD)>>4)
F=l11*-6+l10<<1
G=l5<<(uint(aH)%32)
H=E
W:if H!=aE{goto X
}
return
S:aE=l6
goto T
U:aG=l7
goto V
X:i=0
I=aJ
J=aJ&15
Y:if i==aG{goto Z
}
aL=4
aM=0
j=aM
K=F+aI*(J>>(uint(aL)%32))
L=aM
aa:if j!=16{goto ab
}
aN=1
bx=Fn26126(m,(L- -64)>>7,l12)
a=m.M
*_u16(a,uint32(G+i*l6<<(uint(aN)%32)))=uint16(bx)
aO=16
i=i+aN
I=I+aO
J=J+aO
goto Y
Z:aK=2
F=F+aK
G=G+aK
H=H+1
goto W
ab:bv=int32(*_i16(a,uint32(j+(aD&-256+I&15<<(uint(aL)%32)))))
bw=int32(*_u16(a,uint32(K)))
j=j+2
K=aI+K
L=bv*bw+L
goto aa
q:aV=aU
goto r
s:aX=l6
goto t
v:S=aY
l=0
T=aY&15
ac:if l==aX{goto ad
}
aZ=4
a0=0
U=a0
f=a0
ae:if f!=16{goto af
}
a1=1
bA=Fn26126(m,(U- -64)>>7,l12)
a=m.M
*_u16(a,uint32(P+l<<(uint(a1)%32)))=uint16(bA)
a2=16
S=S+a2
l=l+a1
T=T+a2
goto ac
ad:P=P+256
Q=Q+l11<<(uint(O)%32)
R=R+1
goto u
af:by=int32(*_i16(a,uint32(aS&-256+S&15<<(uint(aZ)%32)+f)))
bz=int32(*_u16(a,uint32(Q+T>>(uint(aZ)%32)<<1+f)))
U=by*bz+U
f=f+2
goto ae
w:a4=l6
goto x
y:a6=l7
goto z
B:n=0
aa=a8
ab=a8&15
ag:if n==a6{goto ah
}
ba=4
bb=0
o=bb
ac=X+a7*(ab>>(uint(ba)%32))
ad=bb
ai:if o!=16{goto aj
}
bc=1
bE=Fn26126(m,(ad- -64)>>7,l12)
a=m.M
*_u16(a,uint32(Y+n*l6<<(uint(bc)%32)))=uint16(bE)
bd=16
n=n+bc
aa=aa+bd
ab=ab+bd
goto ag
ah:a9=2
X=X+a9
Y=Y+a9
Z=Z+1
goto A
aj:bC=int32(*_i16(a,uint32(o+(a3&-256+aa&15<<(uint(ba)%32)))))
bD=int32(*_u16(a,uint32(ac)))
o=o+2
ac=a7+ac
ad=bC*bD+ad
goto ai
}
func Fn29715(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var A,k,l,n,o,p,q,B,C,r,R,s,S,g,T,U float64
var V,D,E,F,W,X,c,t,Y,Z,aa,ab,ac,u,G,v float64
var H,d,I,J,K,L,N,b float64
var w,O,ad,e,ae,af,ag,h,ah,i,j,f,P,Q int32
var ai,aj,ak,al,am,x,y,an,z int64
A=float64(0)
w=int32(*_u8(a,uint32(l0)+4))
O=int32(1)<<(uint(w)%32)
ad= *_i32(a,uint32(l0)+uint32(_consts[191]))
e=ad+l1*80
ae= *_i32(a,uint32(e)+60)
af= *_i32(a,uint32(e)+48)
ag= *_i32(a,uint32(e)+4)
h=0
k=A
l=float64(1)
n=A
c:if h<ae{goto d
}
g=base.F64_div(base.F64_sub(k,n),l)
x=base.I64_reinterpret_f64(g)
f=base.I32_wrap_i64(int64(uint64(x)>>52))&2047
if uint32(f-969)<63{goto e
}
if uint32(f)<969{goto f
}
if uint32(f)<1033{P=0
goto b
}
if x== -4503599627370496{goto g
}
if f==2047{goto h
}
if x<0{goto i
}
U=Fn37871(m,0)
a=m.M
b=U
a:return b
d:ah= *_i32(a,uint32(e)+64)
i=0
o=k
p=l
q=n
j:if ah<=i{goto k
}
j=ag+h>>(uint(w)%32)*af*200+i>>(uint(w)%32)*200
ai= *_i64(a,uint32(j)+8)
aj= *_i64(a,uint32(j)+24)
B=base.F64_convert_i64_s(aj<<7)
C=float64(1)
if base.F64_gt(B,C)!=0{goto l
}
r=C
m:ak= *_i64(a,uint32(j)+72)
al= *_i64(a,uint32(j)+64)
am=int64(*_i32(a,uint32(e)+68))
R=Fn37880(m,base.F64_add(r,base.F64_convert_i64_s(ak<<7+(al*am+256)>>9)))
a=m.M
s=base.F64_convert_i64_s(ai)
S=Fn37880(m,r)
a=m.M
i=int32(int64(i)+int64(O))
o=base.F64_add(base.F64_mul(R,s),o)
p=base.F64_add(p,s)
q=base.F64_add(base.F64_mul(S,s),q)
goto j
k:h=int32(int64(h)+int64(O))
k=o
l=p
n=q
goto c
l:r=B
goto m
b:V= *(*float64)(unsafe.Add(a,_consts[192]))
D= *(*float64)(unsafe.Add(a,_consts[193]))
E=base.F64_add(base.F64_mul(g,V),D)
F=base.F64_sub(E,D)
W= *(*float64)(unsafe.Add(a,_consts[194]))
X= *(*float64)(unsafe.Add(a,_consts[195]))
c=base.F64_add(base.F64_mul(F,W),base.F64_add(base.F64_mul(F,X),g))
t=base.F64_mul(c,c)
Y= *(*float64)(unsafe.Add(a,_consts[196]))
Z= *(*float64)(unsafe.Add(a,_consts[197]))
aa= *(*float64)(unsafe.Add(a,_consts[198]))
ab= *(*float64)(unsafe.Add(a,_consts[199]))
y=base.I64_reinterpret_f64(E)
Q=base.I32_wrap_i64(y)<<4&2032
ac= *_f64(a,uint32(Q)+uint32(_consts[200]))
u=base.F64_add(base.F64_mul(base.F64_mul(t,t),base.F64_add(base.F64_mul(c,Y),Z)),base.F64_add(base.F64_mul(t,base.F64_add(base.F64_mul(c,aa),ab)),base.F64_add(ac,c)))
an= *_i64(a,uint32(Q)+uint32(_consts[201]))
z=an+y<<45
if P==0{goto n
}
N=base.F64_reinterpret_i64(z)
b=base.F64_add(base.F64_mul(N,u),N)
goto a
e:P=f
goto b
f:b=float64(1)
goto a
g:b=float64(0)
goto a
h:b=base.F64_add(g,float64(1))
goto a
i:T=Fn37870(m,0)
a=m.M
b=T
goto a
n:if y&2147483648==0{goto o
}
v=base.F64_reinterpret_i64(z+4602678819172646912)
H=base.F64_mul(v,u)
d=base.F64_add(H,v)
if base.F64_lt(d,float64(1))!=0{goto p
}
K=d
q:L=base.F64_mul(K,float64(2.2250738585072014e-308))
r:b=L
goto a
o:G=base.F64_reinterpret_i64(z-4544132024016830464)
L=base.F64_mul(base.F64_add(base.F64_mul(G,u),G),float64(5.486124068793689e+303))
goto r
p:I=float64(1)
J=base.F64_add(d,I)
K=base.F64_add(base.F64_add(J,base.F64_add(base.F64_add(H,base.F64_sub(v,d)),base.F64_add(d,base.F64_sub(I,J)))),float64(-1))
goto q
}
func Fn29793(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32){a:=m.M
var f,r,s,c,g,h,i,j,d,b,l,n,o,e,k,t int32
var u,p,q int32
var v int64
if l3==9223372036854775807{goto a
}
if l4==0{goto a
}
f= *_i32(a,uint32(l1)+uint32(_consts[202]))
r=int32(*_u8(a,uint32(l0)+uint32(_consts[203])))
if r&253!=0{goto c
}
d:c= *_i32(a,uint32(l4<<2)+uint32(_consts[204]))
g= *_i32(a,uint32(l1)+uint32(_consts[205]))
if g==0{e=0
goto b
}
h=0
if h<g{goto e
}
i=h
f:j=f+200
d=h
g:if d!=i{goto h
}
b=i
i:if b==c{goto a
}
if c-1<=b{e=b
goto b
}
l=(c+(b^ -1))*16608
if l==0{e=b
goto b
}
n=16608
o=f+b*n
base.MemoryCopy(m,o+n,o,l)
e=b
b:k=f+e*16608
base.MemoryCopy(m,k,l2,int32(160))
t=0
*_u8(a,uint32(k)+uint32(_consts[206]))=uint8(t)
*_i64(a,uint32(k)+200)=l3
u= *_i32(a,uint32(l1)+uint32(_consts[205]))
p=u+1
if p<c{goto j
}
q=c
k: *_i32(a,uint32(l1)+uint32(_consts[205]))=q
a:return
c:s=int32(*_u8(a,uint32(l2)+130))
if s!=0{goto a
}
goto d
e:i=g
goto f
l:j=j+16608
d=d+1
goto g
h:v= *_i64(a,uint32(j))
if v<=l3{goto l
}
b=d
goto i
j:q=p
goto k
}
func Fn30069(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,b,f,i,j,c,k,d,l,n,o,g,p,z,q,r int32
var s,A,h,t,u,v,w,x,B,y int32
if l3<=0{goto a
}
if l2<=0{goto a
}
e=base.I32_extend8_s(l4)
b=l0
f=l3
b:i=0
if l2!=1{goto c
}
t=i
d:u=2
v= *_i32(a,uint32(b+t<<(uint(u)%32)))
w=16
x=l5+(int32(uint32(v)>>(uint(w)%32))-int32(uint32(v<<(uint(w)%32)>>24*e)>>5))&255<<(uint(u)%32)
B= *_i32(a,uint32(x))
*_i32(a,uint32(x))=B+1
e:y=1
if y<f{b=b+l1<<2
f=f-y
goto b
}
a:return
c:j=i
c=b
f:k= *_i32(a,uint32(c))
d=16
l=24
n=5
o=255
g=2
p=l5+(int32(uint32(k)>>(uint(d)%32))-int32(uint32(k<<(uint(d)%32)>>(uint(l)%32)*e)>>(uint(n)%32)))&o<<(uint(g)%32)
z= *_i32(a,uint32(p))
q=1
*_i32(a,uint32(p))=z+q
r= *_i32(a,uint32(c+4))
s=l5+(int32(uint32(r)>>(uint(d)%32))-int32(uint32(r<<(uint(d)%32)>>(uint(l)%32)*e)>>(uint(n)%32)))&o<<(uint(g)%32)
A= *_i32(a,uint32(s))
*_i32(a,uint32(s))=A+q
h=j+g
if l2&2147483646!=h{j=h
c=c+8
goto f
}
if l2&1==0{goto e
}
t=h
goto d
}
func Fn30540(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var s,t,u,c,b,v,w,x,y,z,e,f,i,g,A,B int32
var j,k,l,n,C,o,p,d,D,E,F,q,r,G,H,I int32
var h,J,K,L,N int32
s=m.G0
t=m.G4
if s-t<65536{goto a
}
u=m.G0
c=u-16
m.G0=c
b= *_i32(a,uint32(l0)+452)
v= *_i32(a,uint32(b)+60)
if v!=0{goto b
}
l= *_i32(a,uint32(l5))
n=l4+l<<2
C= *_i32(a,uint32(n))
*_i32(a,uint32(c)+8)=C
o= *_i32(a,uint32(b)+68)
p=l6-l
if uint32(o)<uint32(p){goto c
}
d=p
d:D=base.B2i32(uint32(d)<2)
if D==0{goto e
}
*_i32(a,uint32(b)+60)=1
F= *_i32(a,uint32(b)+56)
q=F
f:if uint32(d)<2{goto g
}
r=2
h: *_i32(a,uint32(c)+12)=q
G= *_i32(a,uint32(l2))
H= *_i32(a,uint32(b)+36)
m.T0[H].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,G,c+8)
a=m.M
I=m.ExcPending
if I!=0{goto i
}
h=r
j:J= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=J+h
K= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+68)=K-h
L= *_i32(a,uint32(b)+60)
if L==0{goto k
}
l:m.G0=c+16
return
a:base.Wasm_trap_unreachable()
for{}
b:w= *_i32(a,uint32(l5))
x= *_i32(a,uint32(l0)+44)
if x!=16{goto m
}
z= *_i32(a,uint32(l0)+112)
e=z<<1
n:f=b+56
i=1
g=l4+w<<2+0
o:if e!=0{goto p
}
q:j=4
k=i-1
if k!=0{f=f+j
i=k
g=g+j
goto o
}
*_i32(a,uint32(b)+60)=0
h=1
goto j
m:y= *_i32(a,uint32(b)+64)
e=y
goto n
p:A= *_i32(a,uint32(g))
B= *_i32(a,uint32(f))
base.MemoryCopy(m,A,B,e)
goto q
c:d=o
goto d
e:E= *_i32(a,uint32(n+4))
q=E
goto f
g:r=d
goto h
i:return
k:N= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=N+1
goto l
}
func Fn30558(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var u,v,w,c,b,x,y,z,A,B,h,i,j,k,e,f int32
var C,D,l,n,o,p,E,q,r,d,F,G,H,s,t,I int32
var J,K,g,L,N,O,P int32
u=m.G0
v=m.G4
if u-v<65536{goto a
}
w=m.G0
c=w-16
m.G0=c
b= *_i32(a,uint32(l0)+452)
x= *_i32(a,uint32(b)+60)
if x!=0{goto b
}
o= *_i32(a,uint32(l5))
p=l4+o<<2
E= *_i32(a,uint32(p))
*_i32(a,uint32(c)+8)=E
q= *_i32(a,uint32(b)+68)
r=l6-o
if uint32(q)<uint32(r){goto c
}
d=r
d:F=base.B2i32(uint32(d)<2)
if F==0{goto e
}
*_i32(a,uint32(b)+60)=1
H= *_i32(a,uint32(b)+56)
s=H
f:if uint32(d)<2{goto g
}
t=2
h: *_i32(a,uint32(c)+12)=s
I= *_i32(a,uint32(l2))
J= *_i32(a,uint32(b)+36)
m.T0[J].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,I,c+8)
a=m.M
K=m.ExcPending
if K!=0{goto i
}
g=t
j:L= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=L+g
N= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+68)=N-g
O= *_i32(a,uint32(b)+60)
if O==0{goto k
}
l:m.G0=c+16
return
a:base.Wasm_trap_unreachable()
for{}
b:y= *_i32(a,uint32(l5))
z= *_i32(a,uint32(l0)+44)
if z!=16{goto m
}
B= *_i32(a,uint32(l0)+112)
h=B<<1
n:i=1
j=h<<(uint(i)%32)
k=i
e=l4+y<<2+0
f=b+56
o:if j!=0{goto p
}
q:l=4
n=k-1
if n!=0{k=n
e=e+l
f=f+l
goto o
}
*_i32(a,uint32(b)+60)=0
g=1
goto j
m:A= *_i32(a,uint32(b)+64)
h=A
goto n
p:C= *_i32(a,uint32(e))
D= *_i32(a,uint32(f))
base.MemoryCopy(m,C,D,j)
goto q
c:d=q
goto d
e:G= *_i32(a,uint32(p+4))
s=G
goto f
g:t=d
goto h
i:return
k:P= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=P+1
goto l
}
func Fn30731(m*base.Module,l0 int32){a:=m.M
var j,k,l,b,d,n,o,e,p,q,f,r,s,g,t,u int32
var h,v,w,c,x,y,z int32
var i,A,B,C,D int64
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
if l0!=0{goto d
}
e:z=m.G0
m.G0=z+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+24)
if d!=0{goto f
}
g: *_i32(a,uint32(l0)+24)=0
e= *_i32(a,uint32(l0)+28)
if e!=0{goto h
}
i: *_i32(a,uint32(l0)+28)=0
f= *_i32(a,uint32(l0)+32)
if f!=0{goto j
}
k: *_i32(a,uint32(l0)+32)=0
g= *_i32(a,uint32(l0)+40)
if g!=0{goto l
}
m: *_i32(a,uint32(l0)+40)=0
h= *_i32(a,uint32(l0)+52)
if h!=0{goto n
}
b:c=0
*_i32(a,uint32(l0)+20)=c
*_i32(a,uint32(l0)+36)=c
*_i32(a,uint32(l0)+44)=c
i=0
*_i64(a,uint32(l0)+48)=i
*_i32(a,uint32(l0)+88)=c
A= *_i64(a,uint32(l0)+28)
*_i64(a,uint32(l0)+64)=A
B= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(l0)+56)=B
C= *_i64(a,uint32(l0)+36)
*_i64(a,uint32(l0)+72)=C
D= *_i64(a,uint32(l0)+44)
*_i64(a,uint32(l0)+80)=D
*_i32(a,uint32(l0)+12)=c
*_i64(a,uint32(l0)+4)=i
x= *_i32(a,uint32(b)+8)
m.T0[x].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto e
f:n= *_i32(a,uint32(b)+8)
m.T0[n].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
o=m.ExcPending
if o==0{goto g
}
a:return
h:p= *_i32(a,uint32(b)+8)
m.T0[p].(func(*base.Module,int32,int32))(m,b,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto i
j:r= *_i32(a,uint32(b)+8)
m.T0[r].(func(*base.Module,int32,int32))(m,b,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto k
l:t= *_i32(a,uint32(b)+8)
m.T0[t].(func(*base.Module,int32,int32))(m,b,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto m
n:v= *_i32(a,uint32(b)+8)
m.T0[v].(func(*base.Module,int32,int32))(m,b,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn30735(m*base.Module,l0 int32){a:=m.M
var e,w,x,b,f,y,z,A,g,h,i,B,c,C,D,j int32
var E,k,F,l,n,o,p,q,d,r,s,t,G,H,I,u int32
var v int32
e=0
if l0!=0{w=int32(*_u16(a,uint32(l0)+56))
if w!=0{x= *_i32(a,uint32(l0)+68)
b=x
f=e
for{y=int32(*_u16(a,uint32(b)))
z=int32(*_u16(a,uint32(l0)+22))
A=y+z
*_u16(a,uint32(b))=uint16(A)
g=f+1
h=int32(*_u16(a,uint32(l0)+56))
if uint32(g)<uint32(h){b=b+2
f=g
continue
}
break
break
}
i=h
}else{i=e
}
B= *_i32(a,uint32(l0)+84)
c=0
*_i32(a,uint32(l0)+84)=c
C=int32(*_u16(a,uint32(l0)+58))
*_i32(a,uint32(l0)+56)=c
D=int32(*_u16(a,uint32(l0)+22))
j=C+D
*_u16(a,uint32(l0)+22)=uint16(j)
E=int32(*_u16(a,uint32(l0)+20))
k=E+i
*_u16(a,uint32(l0)+20)=uint16(k)
F= *_i32(a,uint32(l0)+48)
l=B+F
*_i32(a,uint32(l0)+48)=l
n= *_i32(a,uint32(l0)+28)
o=j&65535
if n!=0{p=n+o
}else{p=c
}
*_i32(a,uint32(l0)+64)=p
q= *_i32(a,uint32(l0)+24)
d=o<<3
if q!=0{r=q+d
}else{r=0
}
*_i32(a,uint32(l0)+60)=r
s= *_i32(a,uint32(l0)+32)
if s!=0{t=s+k&65535<<1
}else{t=0
}
*_i32(a,uint32(l0)+68)=t
G=int32(*_u8(a,uint32(l0)+16))
if G!=0{H= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+76)=H+d
I= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+80)=I+d
}else{}
u= *_i32(a,uint32(l0)+52)
if u!=0{v=u+l<<5
}else{v=0
}
*_i32(a,uint32(l0)+88)=v
}else{}
return
}
func Fn30893(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var by,bz,bA,s,t,bB,bC,bD,ai,bE,T,e,bF,d,bG,U int32
var f,aj,ak,bH,i,bI,bJ,al,am,u,bK,an,ao,V,W,ap int32
var X,v,aq,bL,bM,bN,bO,ar,bP,bQ,as,c,at,b,bR,au int32
var av,bS,bT,bU,bV,bW,bX,bY,w,x,bZ,b0,aw,y,z,ax int32
var ay,az,g,l,A,aA,b1,j,B,aB,b2,h,aC,n,b3,aD int32
var aE,C,b4,aF,Y,aG,aH,aI,o,k,Z,aJ,aK,b5,aL,D int32
var E,aM,F,G,p,aN,aO,aP,aQ,aR,aS,H,aT,aU,aV,aa int32
var I,b6,b7,aW,ab,aX,b8,b9,aY,aZ,a0,ca,q,J,cb,ac int32
var a1,a2,a3,r int32
var K,a4,a5,a6,cc,a7,a8,cd,ad,ce,a9,L,N,O,cf,ba int64
var cg,bb,ch,bc,bd,ae,af,be,ci,bf,bg,bh,cj,ck,bi,bj int64
var bk,cl,ag,bl,bm,bn,bo,bp,bq,ah,cm,br,P,Q,R,cn int64
var bs,co,bt,cp,bu,bv,S,bw,bx,cq int64
_,_,_,_,_=bK,bM,b3,b4,cb
by=m.G0
bz=m.G4
if by-bz<65536{goto l
}
bA=m.G0
s=bA-16
m.G0=s
t= *_i32(a,uint32(l0))
bB=int32(*_u8(a,uint32(t)+8))
if bB&2!=0{goto m
}
as=0
c=t
n:at=0
b= *_i32(a,uint32(c)+88)
bR=int32(*_u8(a,uint32(c)+8))
if bR&1!=0{goto o
}
E=b+12
*_i32(a,uint32(E)+24)=0
ag=0
*_i64(a,uint32(E)+16)=ag
*_i64(a,uint32(E)+8)=ag
*_i64(a,uint32(E))=ag
aM=65536
*_i32(a,uint32(b)+16)=aM
aU=20
aV=aM
p: *_i32(a,uint32(aU+b))=aV
aa=0
d:I=aa
e:if I!=0{r=I
goto a
}
b6= *_i32(a,uint32(l0))
b7=int32(*_u8(a,uint32(b6)+8))
if b7&1==0{r=as
goto a
}
aW=Fn30894(m,l0)
a=m.M
if aW!=0{r=aW
goto a
}
ab=int32(*_u16(a,uint32(l0)+92))
aX= *_i32(a,uint32(l0)+44)
b8=int32(*_u16(a,uint32(aX)))
b9=int32(*_u16(a,uint32(aX)+2))
if uint32(b9)<uint32(b8){goto q
}
aY=16
r:aZ= *_i32(a,uint32(l1+aY))
if aZ!=0{goto s
}
a0=72
t:ca= *_i32(a,uint32(l1))
if ca==4{goto u
}
q=a0
v:J=0
bv=base.I64_extend_i32_s(q)
cb=base.B2i32(q<J)
if q<J{goto w
}
S=bv
x:if S==0{goto y
}
bw=base.I64_extend_i32_s(ab)
if ab<0{goto z
}
bx=bw
A:cq=base.I64_div_u_s(base.I64_extend_i32_s(int32(4608))*bx+int64(uint64(S)>>1),S)
ac=base.I32_wrap_i64(cq)
B:a1=ab>>31|1
if q<J{goto C
}
a2=a1
D:if a2<0{goto E
}
a3=ac
F: *_i32(a,uint32(l0)+104)=a3
f:r=0
a:m.G0=s+16
return r
l:base.Wasm_trap_unreachable()
for{}
m:bC= *_i32(a,uint32(t)+580)
bD= *_i32(a,uint32(bC)+112)
ai=m.T0[bD].(func(*base.Module,int32,int32,int32)int32)(m,t,l1,s+12)
a=m.M
bE=m.ExcPending
if bE!=0{goto g
}
if ai==0{goto G
}
*_i32(a,uint32(l0)+100)= -1
bQ= *_i32(a,uint32(l0))
as=ai
c=bQ
goto n
g:return 0
G:T= *_i32(a,uint32(s)+12)
*_i32(a,uint32(l0)+100)=T
e= *_i32(a,uint32(l0))
bF=int32(*_u8(a,uint32(e)+8))
if bF&1!=0{goto H
}
bN= *_i32(a,uint32(e)+580)
bO= *_i32(a,uint32(bN)+116)
ar=m.T0[bO].(func(*base.Module,int32,int32,int32)int32)(m,e,T,l0+12)
a=m.M
bP=m.ExcPending
if bP!=0{goto g
}
if ar==0{goto f
}
*_i32(a,uint32(l0)+100)= -1
r=ar
goto a
H:d= *_i32(a,uint32(e)+88)
bG= *_i32(a,uint32(e)+32)
U=bG+T<<4
f= *_i32(a,uint32(U)+8)
aj=32
ak=6
bH=int32(uint32(f+aj)>>(uint(ak)%32))
*_u16(a,uint32(d)+12)=uint16(bH)
i= *_i32(a,uint32(U)+12)
bI=int32(uint32(i+aj)>>(uint(ak)%32))
*_u16(a,uint32(d)+14)=uint16(bI)
bJ=int32(*_u8(a,uint32(e)+8))
if bJ&1!=0{goto I
}
*_i32(a,uint32(d)+28)=0
*_i32(a,uint32(d)+24)=i
*_i64(a,uint32(d)+16)=281474976776192
bL=int32(*_i16(a,uint32(U)))
*_i32(a,uint32(d)+32)=bL<<6
*_i32(a,uint32(d)+36)=f
J:bM=Fn30894(m,l0)
a=m.M
goto f
I:K=int64(*_u16(a,uint32(e)+68))
if K==0{goto K
}
u=0
a4=int64(uint64(K)>>1)
a5=base.I64_extend_i32_s(f)
bK=base.B2i32(f<u)
if f<u{goto L
}
a6=a5
M:cc=base.I64_div_u_s(a4|a6<<16,K)
an=base.I32_wrap_i64(cc)
if f<u{goto N
}
ao=an
O:a7=base.I64_extend_i32_s(i)
if i<0{goto P
}
a8=a7
Q:cd=base.I64_div_u_s(a4|a8<<16,K)
V=ao
W=base.I32_wrap_i64(cd)
ap=int32(uint32(i)>>31)
R: *_i32(a,uint32(d)+16)=V
if ap!=0{goto S
}
X=W
T: *_i32(a,uint32(d)+20)=X
ad=base.I64_extend_i32_s(X)
ce=int64(*_i16(a,uint32(e)+72))
a9=ad*ce
L=63
N=32768
O=16
v= -64
*_i32(a,uint32(d)+28)=base.I32_wrap_i64(int64(uint64(a9+a9>>(uint(L)%64)+N)>>(uint(O)%64)))&v
cf=int64(*_i16(a,uint32(e)+70))
ba=cf*ad
*_i32(a,uint32(d)+24)=(base.I32_wrap_i64(int64(uint64(ba+ba>>(uint(L)%64)+N)>>(uint(O)%64)))+63)&v
cg=int64(*_i16(a,uint32(e)+74))
bb=cg*ad
aq=32
*_i32(a,uint32(d)+32)=(base.I32_wrap_i64(int64(uint64(bb+bb>>(uint(L)%64)+N)>>(uint(O)%64)))+aq)&v
ch=int64(*_i16(a,uint32(e)+76))
bc=ch*base.I64_extend_i32_s(V)
*_i32(a,uint32(d)+36)=(base.I32_wrap_i64(int64(uint64(bc+bc>>(uint(L)%64)+N)>>(uint(O)%64)))+aq)&v
goto J
K:al=2147483647
if f<0{goto U
}
am=al
V:V=am
W=al
ap=int32(uint32(i)>>31)
goto R
U:am= -2147483647
goto V
L:a6=0-a5
goto M
N:ao=u-an
goto O
P:a8=0-a7
goto Q
S:X=0-W
goto T
h:aQ=23
aR=(aN+32)>>6
if 65535<aR{aa=aQ
goto d
}
aS=(aP+32)>>6
if 65535<aS{aa=aQ
goto d
}
*_u16(a,uint32(b)+14)=uint16(aS)
*_u16(a,uint32(b)+12)=uint16(aR)
ah=int64(*_i32(a,uint32(b)+20))
cm=int64(*_i16(a,uint32(c)+72))
br=ah*cm
P=63
Q=32768
R=16
H= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(br+br>>(uint(P)%64)+Q)>>(uint(R)%64)))&H
cn=int64(*_i16(a,uint32(c)+70))
bs=ah*cn
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(bs+bs>>(uint(P)%64)+Q)>>(uint(R)%64)))+63)&H
co=int64(*_i16(a,uint32(c)+74))
bt=ah*co
aT=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(bt+bt>>(uint(P)%64)+Q)>>(uint(R)%64)))+aT)&H
cp=int64(*_i16(a,uint32(c)+76))
bu=cp*base.I64_extend_i32_s(aO)
aU=36
aV=(base.I32_wrap_i64(int64(uint64(bu+bu>>(uint(P)%64)+Q)>>(uint(R)%64)))+aT)&H
goto p
b:bl=int64(*_u16(a,uint32(c)+68))
bm=bl*base.I64_extend_i32_s(G)
bn=63
bo=32768
bp=16
bq=base.I64_extend_i32_s(p)*bl
aN=base.I32_wrap_i64(int64(uint64(bq+bq>>(uint(bn)%64)+bo)>>(uint(bp)%64)))
aO=p
aP=base.I32_wrap_i64(int64(uint64(bm+bm>>(uint(bn)%64)+bo)>>(uint(bp)%64)))
goto h
i: *_i32(a,uint32(b)+20)=F
G=F
p=F
goto b
o:au= *_i32(a,uint32(l1))
switch au{case 0:goto W
case 1:goto X
case 2:goto Y
case 3:goto Z
case 4:goto aa
default:g=at
l=at
}
j:A= *_i32(a,uint32(l1)+4)
aA= *_i32(a,uint32(l1)+12)
if aA!=0{goto ab
}
j=A
ac:B= *_i32(a,uint32(l1)+8)
aB= *_i32(a,uint32(l1)+16)
if aB!=0{goto ad
}
h=B
ae:if A!=0{goto af
}
aC=1
ag:if aC!=0{goto ah
}
ai:if g==0{goto aj
}
C=0
bf=base.I64_extend_i32_s(j)
b4=base.B2i32(j<C)
if j<C{goto ak
}
bg=bf
al:bh=base.I64_extend_i32_u(g)
cj=base.I64_div_u_s(bg<<16+int64(uint64(bh)>>1),bh)
aF=base.I32_wrap_i64(cj)
if j<C{goto am
}
Y=aF
an: *_i32(a,uint32(b)+16)=Y
o=j
k=Y
ao:if B==0{goto ap
}
aK=h
aq:switch au{case 0:aN=o
aO=k
aP=aK
goto h
default:case 3:goto ar
}
b5= *_i32(a,uint32(b)+20)
G=b5
p=k
goto b
k: *_i32(a,uint32(b)+16)=D
G=D
p=D
goto b
c:ax=31
ay=z>>(uint(ax)%32)
az=y>>(uint(ax)%32)
g=y^az-az
l=ay^z-ay
goto j
X:bZ=int32(*_i16(a,uint32(c)+70))
b0=int32(*_i16(a,uint32(c)+72))
aw=bZ-b0
y=aw
z=aw
goto c
aa:w= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+16)=w
x= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+20)=x
if w==0{D=x
goto k
}
if x!=0{G=x
p=w
goto b
}
F=w
goto i
Z:bW=int32(*_i16(a,uint32(c)+76))
bX=int32(*_i16(a,uint32(c)+70))
bY=int32(*_i16(a,uint32(c)+72))
y=bW
z=bX-bY
goto c
Y:bS= *_i32(a,uint32(c)+60)
bT= *_i32(a,uint32(c)+52)
bU= *_i32(a,uint32(c)+64)
bV= *_i32(a,uint32(c)+56)
y=bS-bT
z=bU-bV
goto c
W:av=int32(*_u16(a,uint32(c)+68))
g=av
l=av
goto j
ab:b1=base.I32_div_s(A*aA+36,int32(72))
j=b1
goto ac
ad:b2=base.I32_div_s(aB*B+36,int32(72))
h=b2
goto ae
as:aG= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=aG
ck=base.I64_div_u_s(ae*base.I64_extend_i32_u(g)+be,af)
aH=base.I32_wrap_i64(ck)
if h<n{goto at
}
aI=aH
au:o=aI
k=aG
goto ao
af:aC=B
goto ag
ah:if l==0{goto av
}
n=0
bd=base.I64_extend_i32_s(h)
b3=base.B2i32(h<n)
if h<n{goto aw
}
ae=bd
ax:af=base.I64_extend_i32_u(l)
be=int64(uint64(af)>>1)
ci=base.I64_div_u_s(ae<<16+be,af)
aD=base.I32_wrap_i64(ci)
if h<n{goto ay
}
aE=aD
az: *_i32(a,uint32(b)+20)=aE
if A==0{goto as
}
goto ai
av:I=133
goto e
aw:ae=0-bd
goto ax
ay:aE=n-aD
goto az
aj:I=133
goto e
ak:bg=0-bf
goto al
am:Y=C-aF
goto an
at:aI=0-aH
goto au
ap: *_i32(a,uint32(b)+20)=k
if g!=0{goto aA
}
Z=2147483647
aB:if o<0{goto aC
}
aJ=Z
aD:aK=aJ
goto aq
aA:bi=base.I64_extend_i32_s(o)
if o<0{goto aE
}
bj=bi
aF:bk=base.I64_extend_i32_u(g)
cl=base.I64_div_u_s(base.I64_extend_i32_u(l)*bj+int64(uint64(bk)>>1),bk)
Z=base.I32_wrap_i64(cl)
goto aB
aE:bj=0-bi
goto aF
aC:aJ=0-Z
goto aD
ar:aL= *_i32(a,uint32(b)+20)
if k<aL{F=k
goto i
}
D=aL
goto k
q:aY=12
goto r
s:a0=aZ
goto t
u:q=72
goto v
w:S=0-bv
goto x
y:ac=2147483647
goto B
z:bx=0-bw
goto A
C:a2=0-a1
goto D
E:a3=J-ac
goto F
}
func Fn31532(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,j,b,d,w,k,x,y,g,l,z,c,h,n,i,o int32
var p,q,A,r,B,C,D,E,s,F,t,e,u,v,G,H int32
var I,J int32
f=0
j= *_i32(a,uint32(l0)+28)
b= *_i32(a,uint32(j)+20)
if b==f{goto a
}
d=int32(*_u16(a,uint32(b)))
if 2<=uint32(d){goto d
}
if d!=0{g=f
goto c
}
y=int32(*_u16(a,uint32(b)+2))
c=y
h=f
n=1
e:i=c&65535
if uint32(i)<2{e=c
goto b
}
o= *_i32(a,uint32(b)+4)
p=3
q=o+h<<(uint(p)%32)
A= *_i32(a,uint32(q))
r=o+i<<(uint(p)%32)
B= *_i32(a,uint32(r-8))
if A!=B{e=c
goto b
}
C= *_i32(a,uint32(q)+4)
D= *_i32(a,uint32(r-4))
if C!=D{e=c
goto b
}
E= *_i32(a,uint32(b)+8)
s=1
F=int32(*_u8(a,uint32(E+i-s)))
if F!=s{e=c
goto b
}
t=c-1
*_u16(a,uint32(b)+2)=uint16(t)
e=t
b:if n!=0{goto a
}
u=e&65535-1
if u==h{goto f
}
I= *_i32(a,uint32(b)+12)
*_u16(a,uint32(I+d<<1-2))=uint16(u)
a:J=0
*_u8(a,uint32(j)+44)=uint8(J)
return
c:l=int32(*_u16(a,uint32(b)+2))
if g!=l{c=l
h=g
n=f
goto e
}
z=d-1
*_u16(a,uint32(b))=uint16(z)
goto a
d:w= *_i32(a,uint32(b)+12)
k=1
x=int32(*_u16(a,uint32(w+d<<(uint(k)%32)-4)))
g=x+k
goto c
f:v=1
G=e-v
*_u16(a,uint32(b)+2)=uint16(G)
H=d-v
*_u16(a,uint32(b))=uint16(H)
goto a
}
func Fn31796(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,E,c,F,b,G,H,I,J,K,L,k,l,n,g,o int32
var p,N,q,h int32
var i,r,e,O,P,Q,R,s,t,u,v,w,x,j,d,S float64
var T,y,z,A,U,B,C,V,W float64
var D int64
f=0
E=m.G0
c=E-80
m.G0=c
F= *_i32(a,uint32(l2))
if f<F{h=f
goto a
}
i=base.F64_mul(base.F64_convert_i32_s(l1),float64(8.64e+07))
b=c+8
if l0!=0{goto b
}
r=base.F64_add(i,float64(-2.88e+07))
c:D=0
*_i64(a,uint32(b)+40)=D
*_f64(a,uint32(b))=r
*_i64(a,uint32(b)+48)=D
k=0
*_u8(a,uint32(b)+56)=uint8(k)
*_u8(a,uint32(b)+56)=uint8(k)
e=math.Float64frombits(uint64(0x7ff8000000000000))
*_f64(a,uint32(b)+32)=e
*_f64(a,uint32(b)+24)=e
*_f64(a,uint32(b)+16)=e
*_f64(a,uint32(b)+8)=e
l=c+24
O= *_f64(a,uint32(b)+16)
if 9218868437227405312<uint64(base.I64_reinterpret_f64(O)&9223372036854775807){goto d
}
e:V= *_f64(a,uint32(l))
W= *(*float64)(unsafe.Add(a,_consts[207]))
n=12
g=base.I32_rem_s(base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(V,float64(6)),W))+2,n)
if g<=0{goto f
}
o=g
g:p=0
N= *_i32(a,uint32(l2))
if N<=p{goto h
}
q=p
i:h=q
a:m.G0=c+80
return h
b:G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+24)
m.T0[H].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,l0,i,0,c+8,c+76,l2)
a=m.M
I=m.ExcPending
if I!=0{goto j
}
J= *_i32(a,uint32(l2))
if 0<J{h=f
goto a
}
K= *_i32(a,uint32(c)+76)
L= *_i32(a,uint32(c)+8)
r=base.F64_sub(i,base.F64_convert_i32_s(K+L))
goto c
j:return 0
d:P= *_f64(a,uint32(b)+8)
if base.B2i32(9218868437227405312<uint64(base.I64_reinterpret_f64(P)&9223372036854775807))==0{goto k
}
R= *_f64(a,uint32(b))
s=base.F64_div(base.F64_add(R,float64(2.1086676e+14)),float64(8.64e+07))
*_f64(a,uint32(b)+8)=s
t=s
l:u=base.F64_mul(base.F64_add(t,float64(-2.4478915e+06)),float64(0.017202791632524146))
v=float64(6.283185307179586)
w=float64(-6.283185307179586)
x=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(u,v)),w),u),float64(4.87650757829735)),float64(-4.935239984568769))
j=base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(x,v)),w),x)
*_f64(a,uint32(c+32))=j
d=j
m:S=Fn37866(m,d)
a=m.M
T=Fn37892(m,d)
a=m.M
y=float64(-0.016713)
z=base.F64_sub(base.F64_add(base.F64_mul(T,y),d),j)
A=base.F64_sub(d,base.F64_div(z,base.F64_add(base.F64_mul(S,y),float64(1))))
if base.F64_gt(base.F64_abs(z),float64(1e-05))!=0{d=A
goto m
}
U=Fn37895(m,base.F64_mul(A,float64(0.5)))
a=m.M
B=Fn37860(m,base.F64_mul(U,float64(1.016855026112798)))
a=m.M
C=base.F64_add(base.F64_add(B,B),float64(4.935239984568769))
*_f64(a,uint32(l))=base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(C,float64(6.283185307179586))),float64(-6.283185307179586)),C)
goto e
k:Q= *_f64(a,uint32(b)+8)
t=Q
goto l
f:o=g+n
goto g
h:q=o
goto i
}
func Fn31934(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,b,p,q,r,c,s,g,d,h,f,t,j,u,v,w int32
var x,k,y,i,z,l,A,B,C,D,E,F,G int32
var e,n int64
_,_,_,_=s,B,D,F
o=m.G0
b=o-416
m.G0=b
p= *_i32(a,uint32(l4))
if 0<p{goto b
}
q= *_i32(a,uint32(l0)+112)
if q==0{goto d
}
c=b+24
*_i32(a,uint32(c))=25842336
s=Fn32068(m,b+28)
a=m.M
g=0
*_i32(a,uint32(c)+280)=g
*_u8(a,uint32(c)+148)=uint8(g)
*_i32(a,uint32(c)+144)=8
*_i32(a,uint32(c)+140)=b+176
*_u8(a,uint32(c)+136)=uint8(g)
*_i32(a,uint32(c))=25858020
d=b+312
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
f=b+376
t=17
*_u8(a,uint32(f)+10)=uint8(t)
j=0
*_u16(a,uint32(f)+8)=uint16(j)
*_i32(a,uint32(f)+4)=j
*_i32(a,uint32(f))=25849780
*_i32(a,uint32(c)+364)=9844351
n= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+16)=n
*_i64(a,uint32(b)+8)=n
Fn32431(m,d,b+8,l4)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+112)
Fn32450(m,v+752,c,l4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if l3==0{goto c
}
x= *_i32(a,uint32(l4))
if 0<x{goto c
}
k=int32(*_i16(a,uint32(l2)+4))
y= *_i32(a,uint32(l2)+8)
i=Fn32104(m,b+392,l3,l4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if k<0{goto e
}
l=k>>5
f: *_i32(a,uint32(i)+4)=l
Fn32095(m,c,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn32105(m,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c: *_i32(a,uint32(b)+396)=l2
*_i32(a,uint32(b)+392)=26254056
D=Fn32091(m,c,b+392,l4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn32623(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b+416
return l2
d: *_i32(a,uint32(l4))=7
Fn35503(m,l2)
a=m.M
r=m.ExcPending
if r==0{goto b
}
a:return 0
e:l=y
goto f
}
func Fn32178(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{b:=m.M
var o,f,p,q,r,H,g int64
var I,c,J,h,s,K,t,L,e,u,N,O,v,i,w,d int32
var a,x,P,Q,j,y,R,S,k,T,z,U,V,W,A,l int32
var B,C int32
var D,n,E,F,G float64
o=0
I=m.G0
c=I-16
m.G0=c
*(*int32)(unsafe.Add(b,uint32(c)+8))=l2
*(*int32)(unsafe.Add(b,uint32(c)+12))=l1
J= *(*int32)(unsafe.Add(b,uint32(l4)))
if 0<J{g=o
goto a
}
if 12<=uint32(l2){goto d
}
v=l1
i=l2
e:w=1
if i==12{goto f
}
d=i+w
g:a=v+78
if a&3==0{goto h
}
i:j=22
n=float64(30)
b:f=base.I64_extend_i32_s(a)-1
p=f*365
if 0<a{goto j
}
k=0-a
T=base.I32_div_u_s(k,int32(400))
z= -1
U=base.I32_div_u_s(k,int32(100))
q=base.I64_extend_i32_s(1721422-int32(uint32(k)>>2))+base.I64_extend_i32_s(T^z)+p
r=base.I64_extend_i32_s(U^z)
k:if a&3!=0{l=0
goto c
}
V=base.I32_rem_s(a,int32(100))
if V!=0{l=12
goto c
}
W=base.I32_rem_s(a,int32(400))
if W!=0{goto l
}
A=12
m:l=A
c:H=int64(*(*int16)(unsafe.Add(b,uint32(l<<1)+uint32(_consts[208]))))
E=base.F64_add(base.F64_convert_i64_s(H+(base.I64_extend_i32_s(j)+q-r)-2440586+2440588),float64(-0.5))
if d!=1{goto n
}
G=E
o:g=base.I64_trunc_sat_f64_s(G)
a:m.G0=c+16
return g
p: *(*int32)(unsafe.Add(b,uint32(l4)))=1
g=o
goto a
d:h=12
s=c+8
if 0<=l2{goto q
}
t=1
L=base.I32_div_s(l2+t,h)
e=L-t
r:if s!=0{goto s
}
t:u=l1+e
*(*int32)(unsafe.Add(b,uint32(c+12)))=u
if base.B2i32(e<0)^base.B2i32(u<l1)!=0{goto p
}
N= *(*int32)(unsafe.Add(b,uint32(c)+8))
O= *(*int32)(unsafe.Add(b,uint32(c)+12))
v=O
i=N
goto e
q:K=base.I32_div_s(l2,h)
e=K
goto r
s: *(*int32)(unsafe.Add(b,uint32(s)))=l2-h*e
goto t
f:d=w
goto g
h:D=float64(31)
x=21
P=base.I32_rem_s(a,int32(100))
if P!=0{j=x
n=D
goto b
}
Q=base.I32_rem_s(a,int32(400))
if Q==0{j=x
n=D
goto b
}
goto i
j:y=base.I32_wrap_i64(f)
R=base.I32_div_u_s(y,int32(400))
S=base.I32_div_u_s(y,int32(100))
q=base.I64_extend_i32_u(R)+(p+int64(uint64(f)>>2)&1073741823)+1721423
r=base.I64_extend_i32_u(S)
goto k
l:A=0
goto m
n:if 7<d{goto u
}
F=math.Float64frombits(uint64(0x8000000000000000))
v:B=7
if B<=d{goto w
}
C=d
x:G=base.F64_add(F,base.F64_add(base.F64_add(n,E),base.F64_convert_i32_s(C*31-62)))
goto o
u:F=base.F64_convert_i32_u(d*30-210)
goto v
w:C=B
goto x
}
func Fn32291(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,l,h,d,b,n,o,e,p,q,r,f,s,t,u,i int32
var g,j,v,w,x,y,k,z int32
var A int64
c=0
*_i64(a,uint32(l0)+56)=0
*_i32(a,uint32(l0)+52)=c
*_u8(a,uint32(l0)+16)=uint8(c)
*_i32(a,uint32(l0)+12)=8
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0)+8)=l0+20
l= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=l
h= *_i32(a,uint32(l1)+52)
if h!=0{goto e
}
d=9844351
f:b=Fn37997(m,d)
a=m.M
if b==0{goto g
}
Fn33742(m,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=Fn34278(m,b+1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+52)=e
if e!=0{goto h
}
i:q= *_i32(a,uint32(l1)+52)
if q==0{goto b
}
c: *_i32(a,uint32(l2))=7
d:return
b:A= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(l0)+56)=A
u= *_i32(a,uint32(l1)+4)
if u<=0{goto d
}
i=0
g=i
j=i
j:v= *_i32(a,uint32(l1)+8)
w= *_i32(a,uint32(v+g))
x=Fn32296(m,l0+4,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto c
}
k=j+1
z= *_i32(a,uint32(l1)+4)
if k<z{g=g+4
j=k
goto j
}
goto d
h:if b!=0{goto k
}
l:r= *_i32(a,uint32(l0)+52)
f=0
*_u8(a,uint32(r+b))=uint8(f)
s= *_i32(a,uint32(l0)+52)
t= *_i32(a,uint32(l1)+52)
if base.B2i32(s==f)^base.B2i32(t==f)!=0{goto c
}
goto b
e:d=h
goto f
g:Fn33742(m,0)
a=m.M
n=m.ExcPending
if n==0{*_i32(a,uint32(l0)+52)=0
goto i
}
a:return
k:base.MemoryCopy(m,e,d,b)
goto l
}
func Fn32315(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,aw,ax,ay,f,az,D,aA,aB,aC,aD,aE,E,g,d,h int32
var aF,aG,F,aH,G,aI,H,r,aJ,s,I,aK,J,aL,t,aM int32
var u,aN,K,aO,L,k,N,i,aP,j,aQ,O,aR,aS,P,aT int32
var aU,Q,aV,aW,R,aX,aY,S,b,e,T,U,V,W,aZ,a0 int32
var X,Y,v,a1,a2,Z,aa,w,a3,x,l,a4,ab,ac,y,z int32
var a5,a6,ad,ae,af,ag,ah,ai,aj,a7,ak,n,A,a8,al,B int32
var am,an,ao,ap,aq,a9,ar,o,C,ba,as,p,at,bb,bc,au int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,av,c int32
q=0
aw=m.G0
ax=m.G4
if aw-ax<65536{goto j
}
ay=m.G0
f=ay-16
m.G0=f
if l0==l1{goto d
}
az= *_i32(a,uint32(l0))
D=4
aA= *_i32(a,uint32(az-D))
aB= *_i32(a,uint32(aA)+4)
aC= *_i32(a,uint32(l1))
aD= *_i32(a,uint32(aC-D))
aE= *_i32(a,uint32(aD)+4)
if base.B2i32(aB==aE)==0{c=q
goto a
}
E=112
g=l0+E
d=l1+E
h=0
if g==d{goto k
}
aF= *_i32(a,uint32(g)+4)
aG= *_i32(a,uint32(d)+4)
if aF!=aG{b=h
goto b
}
F=int32(*_u16(a,uint32(g)+12))
if F&1!=0{goto l
}
G=int32(*_u16(a,uint32(d)+12))
if G&1!=0{b=h
goto b
}
aI= *_i32(a,uint32(g)+16)
H=base.I32_extend16_s(F)
if H<0{goto m
}
r=H>>5
n:aJ= *_i32(a,uint32(d)+16)
s=base.I32_extend16_s(G)
if s<0{goto o
}
I=s>>5
p:if r!=I{b=h
goto b
}
aK= *_i32(a,uint32(d)+24)
if s&2!=0{goto q
}
J=aK
r:aL=Fn35533(m,l0+120,J,r)
a=m.M
if aL==0{b=h
goto b
}
s:t= *_i32(a,uint32(g)+80)
aM= *_i32(a,uint32(d)+80)
if t!=aM{b=h
goto b
}
u=1
if t<=0{b=u
goto b
}
aN= *_i32(a,uint32(g)+72)
K= *_i32(a,uint32(aN))
aO= *_i32(a,uint32(d)+72)
L= *_i32(a,uint32(aO))
if K==L{b=u
goto b
}
k=0
N=t
t:i=k+K
aP= *_i32(a,uint32(i))
j=k+L
aQ= *_i32(a,uint32(j))
if aP!=aQ{goto u
}
O=4
aR= *_i32(a,uint32(i+O))
aS= *_i32(a,uint32(j+O))
if aR!=aS{goto v
}
P=8
aT=int32(*_u16(a,uint32(i+P)))
aU=int32(*_u16(a,uint32(j+P)))
if aT!=aU{goto w
}
Q=10
aV=int32(*_u16(a,uint32(i+Q)))
aW=int32(*_u16(a,uint32(j+Q)))
if aV!=aW{goto x
}
R=12
aX= *_i32(a,uint32(i+R))
aY= *_i32(a,uint32(j+R))
if aX!=aY{goto y
}
S=N-1
if S!=0{k=k+16
N=S
goto t
}
b=u
b:e=b
c:if e==0{c=q
goto a
}
T=76
U=l0+T
V=l1+T
W=9844351
aZ=int32(*_u8(a,uint32(V)+4))
switch aZ{case 0:v=W
goto e
case 1:goto z
case 2:goto A
default:}
B:base.Wasm_trap_unreachable()
for{}
j:base.Wasm_trap_unreachable()
for{}
a:m.G0=f+16
return c
d:c=1
goto a
k:e=1
goto c
l:aH=int32(*_u16(a,uint32(d)+12))
if aH&1!=0{goto s
}
b=h
goto b
m:r=aI
goto n
o:I=aJ
goto p
q:J=l1+126
goto r
u:e=0
goto c
v:e=0
goto c
w:e=0
goto c
x:e=0
goto c
y:e=0
goto c
C:if base.B2i32(a3==0)==0{c=q
goto a
}
x= *_i32(a,uint32(l0)+248)
l=0
a4=base.B2i32(x==l)
ab= *_i32(a,uint32(l1)+248)
ac=base.B2i32(a4^base.B2i32(ab==l)==l)
if x==l{c=ac
goto a
}
if ab==0{c=ac
goto a
}
y=0
z= *_i32(a,uint32(x)+24)
a5= *_i32(a,uint32(l1)+248)
a6= *_i32(a,uint32(a5)+24)
if z!=a6{c=y
goto a
}
ad= -1
*_i32(a,uint32(f)+12)=ad
*_i32(a,uint32(f)+8)=ad
if z<=0{goto d
}
ae=z
D:af= *_i32(a,uint32(l0)+248)
ag=f+12
ah= *_i32(a,uint32(ag))
ai=ah+1
aj= *_i32(a,uint32(af)+28)
if aj<=ai{goto E
}
a7= *_i32(a,uint32(af))
ak=12
n=a7+ah*ak+ak
A=ai
F:a8= *_i32(a,uint32(n))
if 0<=a8{goto G
}
al=A+1
if al<aj{n=n+12
A=al
goto F
}
B=0
h:am= *_i32(a,uint32(l1)+248)
an=f+8
ao= *_i32(a,uint32(an))
ap=ao+1
aq= *_i32(a,uint32(am)+28)
if aq<=ap{goto H
}
a9= *_i32(a,uint32(am))
ar=12
o=a9+ao*ar+ar
C=ap
I:ba= *_i32(a,uint32(o))
if 0<=ba{goto J
}
as=C+1
if as<aq{o=o+12
C=as
goto I
}
p=0
i:at= *_i32(a,uint32(B)+8)
bb= *_i32(a,uint32(p)+8)
if at!=bb{c=y
goto a
}
bc= *_i32(a,uint32(l0)+244)
au=Fn35250(m,bc,at)
a=m.M
bd=m.ExcPending
if bd!=0{goto f
}
be= *_i32(a,uint32(l1)+244)
bf= *_i32(a,uint32(p)+8)
bg=Fn35250(m,be,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto f
}
bi= *_i32(a,uint32(au))
bj= *_i32(a,uint32(bi)+12)
bk=m.T0[bj].(func(*base.Module,int32,int32)int32)(m,au,bg)
a=m.M
bl=m.ExcPending
if bl!=0{goto f
}
if bk==0{c=y
goto a
}
av=ae-1
if av!=0{ae=av
goto D
}
goto d
g:a3=Fn37990(m,v,w)
a=m.M
goto C
K:w=l0+95
goto g
e:a1=int32(*_u8(a,uint32(U)+4))
switch a1{case 0:w=W
goto g
case 1:goto K
case 2:goto L
default:goto B
}
z:v=l1+95
goto e
A:a0= *_i32(a,uint32(V)+28)
X= *_i32(a,uint32(a0)+4)
if X!=0{goto M
}
Y=9844351
N:v=Y
goto e
M:Y=X
goto N
L:a2= *_i32(a,uint32(U)+28)
Z= *_i32(a,uint32(a2)+4)
if Z!=0{goto O
}
aa=9844351
P:w=aa
goto g
O:aa=Z
goto P
E:B=0
goto h
G: *_i32(a,uint32(ag))=A
B=n
goto h
H:p=0
goto i
J: *_i32(a,uint32(an))=C
p=o
goto i
f:return 0
}
func Fn32367(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,d,s,b,t,g,c,h,f,u,j,v,w,x,y,z int32
var A,B,k,i,C,D,E,l,n,o,F,p,q,G,H,I int32
var J,K,L int32
var e int64
_,_,_,_=t,G,I,K
r=m.G0
d=r-432
m.G0=d
s= *_i32(a,uint32(l4))
if s<=0{goto d
}
e:m.G0=d+432
return l2
d:b=d- -64
*_i32(a,uint32(b))=25842336
t=Fn32068(m,b+4)
a=m.M
g=0
*_i32(a,uint32(b)+280)=g
*_u8(a,uint32(b)+148)=uint8(g)
*_i32(a,uint32(b)+144)=8
*_i32(a,uint32(b)+140)=b+152
*_u8(a,uint32(b)+136)=uint8(g)
*_i32(a,uint32(b))=25858020
c=b+288
e=0
*_i64(a,uint32(c)+8)=e
h=0
*_u8(a,uint32(c)+4)=uint8(h)
*_u16(a,uint32(c)+16)=uint16(h)
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+48)=e
*_u16(a,uint32(c)+56)=uint16(h)
*_i32(a,uint32(c))=25855028
f=b+352
u=17
*_u8(a,uint32(f)+10)=uint8(u)
j=0
*_u16(a,uint32(f)+8)=uint16(j)
*_i32(a,uint32(f)+4)=j
*_i32(a,uint32(f))=25849780
*_i32(a,uint32(b)+364)=9844351
Fn32057(m,l1,c,l4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l4))
if 0<w{goto b
}
Fn32450(m,l0+80,b,l4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l4))
if 0<y{goto b
}
*_i64(a,uint32(l3)+8)=0
z=Fn32094(m,b,l3,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto c
}
B= *_i32(a,uint32(l2)+8)
k=int32(*_i16(a,uint32(l2)+4))
if k<0{goto f
}
i=k>>5
g:if i==0{goto c
}
C= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l3)+8)=C+i
D= *_i32(a,uint32(l3)+12)
E= *_i32(a,uint32(l2)+8)
l=int32(*_i16(a,uint32(l2)+4))
if l<0{goto h
}
n=l>>5
i: *_i32(a,uint32(l3)+12)=D+n
c:Fn32083(m,d,b+4)
a=m.M
o=0
F= *_i32(a,uint32(d)+8)
p=int32(*_i16(a,uint32(d)+4))
if p<o{goto j
}
q=p>>5
k:G=Fn35560(m,l2,d,o,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn35521(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:K=Fn32623(m,b)
a=m.M
L=m.ExcPending
if L==0{goto e
}
a:return 0
f:i=B
goto g
h:n=E
goto i
j:q=F
goto k
}
func Fn32376(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,j,y,z,k,d,f,l,n,c,o,p,q,r,s int32
var t,g,h,u,v,w,x,i,A int32
e=0
b=int32(*_i16(a,uint32(l0)))
if b==e{goto a
}
j=base.I32_div_s(l1,int32(28))
y=int32(*_u16(a,uint32(l0)+2))
z=j+y
*_u16(a,uint32(l0)+2)=uint16(z)
if 128<=b{goto b
}
if b<=0{goto a
}
k=28
d=l1-j*k
f=k-d
l=l0+4
n=0
if b!=1{goto c
}
u=n
v=e
d:w=l+v<<2
x= *_i32(a,uint32(w))
*_i32(a,uint32(w))=int32(int64(x<<(uint(d)%32))+int64(u))&268435455
i=int32(uint32(x)>>(uint(f)%32))
e:if i==0{goto a
}
A=b+1
*_u16(a,uint32(l0))=uint16(A)
*_i32(a,uint32(l+b<<2))=i
a:return
b:base.Wasm_trap_unreachable()
for{}
c:c=l0+8
o=n
p=e
f:q=c-4
r= *_i32(a,uint32(q))
s=268435455
*_i32(a,uint32(q))=int32(int64(r<<(uint(d)%32))+int64(o))&s
t= *_i32(a,uint32(c))
*_i32(a,uint32(c))=int32(int64(t<<(uint(d)%32))+int64(int32(uint32(r)>>(uint(f)%32))))&s
g=int32(uint32(t)>>(uint(f)%32))
h=p+2
if b&32766!=h{c=c+8
o=g
p=h
goto f
}
if b&1==0{i=g
goto e
}
u=g
v=h
goto d
}
func Fn32439(m*base.Module,l0 int32){a:=m.M
var e,d,h,i,j,c,f,k,l,n,o,p,q,g,r,s int32
var t,u,v,w,x int32
var b int64
e=1
*_u8(a,uint32(l0)+8)=uint8(e)
*_u8(a,uint32(l0))=uint8(e)
d= *_i32(a,uint32(l0)+32)
if d!=0{goto b
}
c:c=0
*_i32(a,uint32(l0)+44)=c
f=1
*_u8(a,uint32(l0)+36)=uint8(f)
*_i32(a,uint32(l0)+32)=c
*_u8(a,uint32(l0)+48)=uint8(c)
b= -1
*_i64(a,uint32(l0)+68)=b
*_i32(a,uint32(l0)+64)=c
*_u8(a,uint32(l0)+60)=uint8(f)
*_i64(a,uint32(l0)+52)=b
*_i64(a,uint32(l0)+76)=b
*_i64(a,uint32(l0)+84)=b
*_i64(a,uint32(l0)+92)=b
*_i64(a,uint32(l0)+100)=1
Fn35503(m,l0+108)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn35503(m,l0+172)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn35503(m,l0+236)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn35503(m,l0+300)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=1
*_u8(a,uint32(l0)+364)=uint8(p)
Fn35503(m,l0+372)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+452)=2
g=0
*_u16(a,uint32(l0)+448)=uint16(g)
r=1
*_u8(a,uint32(l0)+440)=uint8(r)
*_u16(a,uint32(l0)+436)=uint16(g)
Fn35503(m,l0+456)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn35503(m,l0+520)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn35503(m,l0+584)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn35503(m,l0+648)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=0
*_u8(a,uint32(l0)+732)=uint8(w)
*_i32(a,uint32(l0)+728)= -1
x=1
*_u8(a,uint32(l0)+720)=uint8(x)
*_i64(a,uint32(l0)+712)=0
return
b:h= *_i32(a,uint32(d))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,d)
a=m.M
j=m.ExcPending
if j==0{goto c
}
a:return
}
func Fn32464(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,b,i,c,j,k,l,n,o,p,y,e,z,d,A,B int32
var C,D,q,E,F,G,H,f,I,r,g,s,t,J,u,K int32
var L,h,v,N,O,P,Q,R,S,T,U,w int32
var V,W int64
_=T
x=m.G0
b=x-176
m.G0=b
i= *_i32(a,uint32(l0)+4)
if i==0{goto d
}
w=i
e:m.G0=b+176
return w
d:c=b+16
j= *_i32(a,uint32(l0)+4)
if j!=0{goto f
}
n= -1
o=int32(*_i8(a,uint32(l0)+10))
if o<0{e=n
goto b
}
p=int32(*_i16(a,uint32(l0)+8))
if p<0{e=n
goto b
}
y= *_i32(a,uint32(o<<2)+uint32(_consts[209]))
e=y+p
b:z= *_i32(a,uint32(e<<2)+uint32(_consts[210]))
d=z
g: *_i32(a,uint32(c))=d
if d==0{goto h
}
A=Fn37997(m,d)
a=m.M
*_i32(a,uint32(c)+4)=A
i:V= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=V
Fn32465(m,b+24,b+8,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn32466(m,b+112,b+24,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+112)
*_i32(a,uint32(l1))=D
q=4
Fn32467(m,l1+q,b+112|q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l1)+52)
Fn33742(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+164)
*_i32(a,uint32(l1)+52)=H
W= *_i64(a,uint32(b)+168)
*_i64(a,uint32(l1)+56)=W
f=0
*_i32(a,uint32(b)+164)=f
Fn33742(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
r= *_i32(a,uint32(b)+116)
if 0<r{goto j
}
k:N=int32(*_u8(a,uint32(b)+128))
if N!=0{goto l
}
m:Q=int32(*_u8(a,uint32(b)+60))
if Q!=0{goto n
}
c:T=Fn32234(m,b+36)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
w=l1
goto e
f:k= *_i32(a,uint32(j)+52)
if k!=0{goto o
}
l=9844351
p:d=l
goto g
o:l=k
goto p
h: *_i32(a,uint32(c)+4)=0
goto i
a:return 0
j:g=f
s=r
t=0
q:J= *_i32(a,uint32(b)+120)
u= *_i32(a,uint32(J+g))
if u!=0{goto r
}
h=s
s:v=t+1
if v<h{g=g+4
s=h
t=v
goto q
}
goto k
r:Fn33742(m,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+116)
h=L
goto s
l:O= *_i32(a,uint32(b)+120)
Fn34280(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto m
n:R= *_i32(a,uint32(b)+52)
Fn34280(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
goto c
}
func Fn32995(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var v,c,w,x,y,b,j,z,A,o,p,g,k,B,d,C int32
var D,E,F,h,q,G,H,I,r,l,J,K,L,s,N,O int32
var n,P,e,Q,R,S,T,i,t,U,V,W,u,X,Y,Z int32
var aa,ab int32
var f,ac,ad int64
_,_=N,aa
v=m.G0
c=v-80
m.G0=c
w= *_i32(a,uint32(l5))
if 0<w{goto d
}
x=int32(*_u8(a,uint32(l0)+16))
if x==0{goto f
}
b=c+8
f=0
*_i64(a,uint32(b)+8)=f
j=0
*_u8(a,uint32(b)+4)=uint8(j)
*_u16(a,uint32(b)+16)=uint16(j)
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+48)=f
*_u16(a,uint32(b)+56)=uint16(j)
*_i32(a,uint32(b))=25855028
Fn32429(m,b,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn32412(m,b,-20,4,l5)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
o= *_i32(a,uint32(b)+40)
p= *_i32(a,uint32(b)+8)
if o<p{goto g
}
g=p
h:if g<0{goto i
}
X= *_i32(a,uint32(l0)+8)
Y= *_i32(a,uint32(l0)+4)
Fn32966(m,X,0,l2,Y+l3,l4,l5)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e:aa=Fn32393(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d:m.G0=c+80
return
f:Fn32983(m,l0,l1,l2,l3,l4,l5)
a=m.M
y=m.ExcPending
if y==0{goto d
}
a:return
g:g=o
goto h
i:k=0
B= *_i32(a,uint32(b)+8)
d=g-B
C=int32(*_u8(a,uint32(b)+56))
if C==1{goto j
}
if 15<uint32(d){h=k
goto b
}
ac= *_i64(a,uint32(b)+48)
h=base.I32_wrap_i64(int64(uint64(ac)>>(uint(base.I64_extend_i32_u(d<<2))%64)))&15
b:q=base.I32_extend8_s(h)
k:G= *_i32(a,uint32(l0)+8)
H= *_i32(a,uint32(l0)+4)
Fn32966(m,G,base.I64_extend_i32_s(q),l2,H+l3,l4,l5)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
r=g+1
if r==0{goto e
}
l=r
l:J=int32(*_u8(a,uint32(l0)+17))
if J!=0{goto m
}
n:n=0
P= *_i32(a,uint32(b)+8)
e=l-P
Q=int32(*_u8(a,uint32(b)+56))
if Q==1{goto o
}
if 15<uint32(e){i=n
goto c
}
ad= *_i64(a,uint32(b)+48)
i=base.I32_wrap_i64(int64(uint64(ad)>>(uint(base.I64_extend_i32_u(e<<2))%64)))&15
c:t=base.I32_extend8_s(i)
p:U= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(l0)+4)
Fn32966(m,U,base.I64_extend_i32_s(t),l2,V+l3,l4,l5)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
u=l+1
if u!=0{l=u
goto l
}
goto e
j:if d<0{h=k
goto b
}
D= *_i32(a,uint32(b)+12)
if D<=d{h=k
goto b
}
E= *_i32(a,uint32(b)+48)
F=int32(*_u8(a,uint32(E+d)))
q=base.I32_extend8_s(F)
goto k
m:K= *_i32(a,uint32(l0)+4)
L=32
*_u16(a,uint32(c)+78)=uint16(L)
s=0
N=Fn35518(m,l2,l3+K,s,c+78,s,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto n
o:if e<0{i=n
goto c
}
R= *_i32(a,uint32(b)+12)
if R<=e{i=n
goto c
}
S= *_i32(a,uint32(b)+48)
T=int32(*_u8(a,uint32(S+e)))
t=base.I32_extend8_s(T)
goto p
}
func Fn33104(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,c,q,r,d,s,t,e,u,v,w,f,x,g int32
var y,z,h,A,i,B,j,C,D,k,E,l,b,F int32
_,_,_=q,s,u
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
*_i32(a,uint32(l0))=25874360
c=4
q=Fn35514(m,l0+c,l1+c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i64(a,uint32(l0)+68)=0
d=76
s=Fn35514(m,l0+d,l1+d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=140
u=Fn35514(m,l0+e,l1+e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=int32(*_u16(a,uint32(l1)+204))
*_u16(a,uint32(l0)+204)=uint16(w)
f= *_i32(a,uint32(l1)+208)
*_i32(a,uint32(l0)+208)=f
if 0<f{goto b
}
x= *_i32(a,uint32(l1)+72)
if x==0{goto c
}
g=Fn34278(m,16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if g==0{goto f
}
z= *_i32(a,uint32(l1)+72)
h=Fn33125(m,g,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+72)=h
i= *_i32(a,uint32(h)+12)
if 0<i{b=i
goto d
}
c:B= *_i32(a,uint32(l1)+68)
if B==0{goto b
}
j=Fn34278(m,212)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if j==0{goto g
}
D= *_i32(a,uint32(l1)+68)
k=Fn33104(m,j,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+68)=k
l= *_i32(a,uint32(k)+208)
if l<=0{goto b
}
b=l
d: *_i32(a,uint32(l0)+208)=b
b:F=m.G0
m.G0=F+32
return l0
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f: *_i32(a,uint32(l0)+208)=7
*_i32(a,uint32(l0)+72)=0
goto c
g: *_i32(a,uint32(l0)+68)=0
b=7
goto d
}
func Fn33452(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,r,s,t,b,u,v,w,x,y,z,A,B,C int32
var f,c,g,h,D,d,i,E,F,G,e,j,H,I,J,k int32
var K,l,L,n,N,O int32
_,_,_,_=s,x,z,B
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
*_i32(a,uint32(l0))=25883060
r= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(r)+20)=21691
s=Fn35521(m,l0+376)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b= *_i32(a,uint32(l0)+372)
if b!=0{goto d
}
e:x=Fn35521(m,l0+308)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn35521(m,l0+244)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn35874(m,l0+220)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f= *_i32(a,uint32(l0)+172)
if 0<f{goto f
}
g:H=int32(*_u8(a,uint32(l0)+184))
if H!=0{goto h
}
i:k= *_i32(a,uint32(l0)+116)
if k!=0{goto j
}
k:l= *_i32(a,uint32(l0)+60)
if l!=0{goto l
}
m:n= *_i32(a,uint32(l0)+4)
if n!=0{goto n
}
b:O=m.G0
m.G0=O+32
return l0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:c=0
g=f
h=0
o:D= *_i32(a,uint32(l0)+176)
d= *_i32(a,uint32(D+c))
if d!=0{goto p
}
e=g
q:j=h+1
if j<e{c=c+4
g=e
h=j
goto o
}
goto g
p:i= *_i32(a,uint32(d))
if i!=0{goto r
}
s:Fn33742(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+172)
e=G
goto q
r:Fn35245(m,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto s
h:I= *_i32(a,uint32(l0)+176)
Fn34280(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto i
j:Fn35245(m,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto k
l:Fn35245(m,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto m
n:Fn35245(m,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
goto b
}
func Fn33904(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,q,b,r,d,s,k,e,t,u,v,w,x,c,y,z int32
var l,A,B,g,C,D,n,h,E,i,F,o,G,p,H,I int32
var J,K,j int32
var L int64
_,_=H,J
f=0
q=m.G0
b=q-160
m.G0=b
r= *_i32(a,uint32(l5))
if r<=f{goto h
}
c:y= *_i32(a,uint32(l5))
if 0<y{j=f
goto d
}
if l2< -1{goto e
}
if l4<0{goto e
}
if l3==0{goto f
}
if l4!=0{goto f
}
e: *_i32(a,uint32(l5))=1
j=f
d:m.G0=b+160
return j
h:if l0==0{goto i
}
d=3
s= *_i32(a,uint32(l0)+4)
if s!=944111087{c=d
goto a
}
k= *_i32(a,uint32(l0)+12)
if k==0{goto c
}
e= *_i32(a,uint32(k))
if e==0{c=d
goto a
}
t= *_i32(a,uint32(e))
if t!=944111087{c=d
goto a
}
u=int32(*_u8(a,uint32(e)+4))
if u!=2{c=d
goto a
}
v=int32(*_u8(a,uint32(e)+5))
if v!=0{c=d
goto a
}
w=int32(*_u8(a,uint32(e)+6))
if w!=0{c=d
goto a
}
x=int32(*_u8(a,uint32(e)+7))
if x==0{goto c
}
c=d
a: *_i32(a,uint32(l5))=c
goto c
i:c=1
goto a
f:if l2<0{goto j
}
l=l2
k: *_i32(a,uint32(b)+92)=l
*_i32(a,uint32(b)+88)=l1
L= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+8)=L
Fn35523(m,b+96,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B=2
*_u16(a,uint32(b)+28)=uint16(B)
*_i32(a,uint32(b)+24)=26254004
g=Fn33902(m,l0,b+96,b+24,l5)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *_i32(a,uint32(l5))
if D<=0{goto l
}
p=f
m:H=Fn35521(m,g)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J=Fn35521(m,b+96)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
j=p
goto d
j:z=Fn37997(m,l1)
a=m.M
l=z
goto k
b:return 0
l:n=0
*_i32(a,uint32(b)+20)=n
h=int32(*_i16(a,uint32(b)+28))
if h&17!=0{i=n
goto g
}
if h&2!=0{i=g+6
goto g
}
E= *_i32(a,uint32(g)+16)
i=E
g:F= *_i32(a,uint32(g)+8)
if h<0{goto n
}
o=h>>5
o:Fn35786(m,l3,l4,b+20,i,o,-1,l5)
a=m.M
G= *_i32(a,uint32(b)+20)
p=G
goto m
n:o=F
goto o
}
func Fn34173(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var n,o,p,q,r,s,t,u,d,e,b,f,v,w,x,y int32
var z,g,h,i,A,B,j,k,c,C,D,E,F,l,G,H int32
var I,J int32
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
q= *_i32(a,uint32(l4))
if 0<q{goto c
}
r= *_i32(a,uint32(l1))
s= *_i32(a,uint32(r)+32)
t=m.T0[s].(func(*base.Module,int32)int32)(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d= *_i32(a,uint32(l2))
if d<0{goto b
}
e= *_i32(a,uint32(l2)+8)
if e<d{goto b
}
b= *_i32(a,uint32(l2)+12)
if b<e{goto b
}
f= *_i32(a,uint32(l2)+4)
if f<b{goto b
}
if f<=t{goto f
}
b: *_i32(a,uint32(l4))=1
g:J=m.G0
m.G0=J+32
return
e:base.Wasm_trap_unreachable()
for{}
c:goto g
a:return
f:if l3!=0{goto h
}
c=b
i:if 0<c{goto j
}
d:l=1
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+48)
m.T0[H].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1,l2,l,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
h:v= *_i32(a,uint32(l1))
w= *_i32(a,uint32(v)+16)
m.T0[w].(func(*base.Module,int32,int32,int32,int32))(m,l1,b,b,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l2)+12)
z= *_i32(a,uint32(l3)+8)
g=int32(*_i16(a,uint32(l3)+4))
if g<0{goto k
}
h=g>>5
l:i=y+h
*_i32(a,uint32(l2)+12)=i
A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(l3)+8)
j=int32(*_i16(a,uint32(l3)+4))
if j<0{goto m
}
k=j>>5
n: *_i32(a,uint32(l2)+4)=A+k
c=i
goto i
k:h=z
goto l
m:k=B
goto n
j:C= *_i32(a,uint32(l1))
D= *_i32(a,uint32(C)+36)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,l1,c-1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E&64512==55296{goto c
}
goto d
goto d
}
func Fn34248(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,h,r,s,t,i,u,f,v,c,g,j,b,d int32
var w,x,y,k,e,z,A,l,n,B,C,D,E,F,G,H int32
var I,J,K int32
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
h= *_i32(a,uint32(l0)+24)
r= *_i32(a,uint32(h))
s= *_i32(a,uint32(r)+20)
m.T0[s].(func(*base.Module,int32,int32))(m,h,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i= *_i32(a,uint32(l1)+24)
if i==0{goto b
}
u= *_i32(a,uint32(l0)+28)
f= *_i32(a,uint32(l0)+20)
v= *_i32(a,uint32(l1)+32)
c=f+v
g= *_i32(a,uint32(l1)+28)
if g<c{goto d
}
l=g
n=i
e: *_i32(a,uint32(l1)+32)=c
if f==0{goto b
}
base.MemoryCopy(m,n+(l-c),u,f)
b:B= *_i32(a,uint32(l1))
C= *_i32(a,uint32(B)+48)
D=m.T0[C].(func(*base.Module,int32)int32)(m,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+20)
G= *_i32(a,uint32(l1))
H= *_i32(a,uint32(G)+60)
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,l1,D+F-1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+8)=I
K=m.G0
m.G0=K+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:j=g
f:b=j<<1
if b<=c{j=b
goto f
}
d=Fn34278(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if d==0{goto g
}
k= *_i32(a,uint32(l1)+24)
e= *_i32(a,uint32(l1)+32)
if e!=0{goto h
}
i:Fn34280(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l1)+28)=b
*_i32(a,uint32(l1)+24)=d
l=b
n=d
goto e
g:x= *_i32(a,uint32(l1)+24)
Fn34280(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i64(a,uint32(l1)+24)=0
goto b
h:z= *_i32(a,uint32(l1)+28)
base.MemoryCopy(m,d+(b-e),k+(z-e),e)
goto i
}
func Fn34387(m*base.Module)int32{a:=m.M
var c,f,d,g,h,i,j,e,p,q,k,l,b,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,n,o int32
var I int32
_,_,_,_,_,_,_,_,_=p,r,t,v,x,z,B,D,F
c= *(*int32)(unsafe.Add(a,_consts[211]))
if c!=0{goto c
}
d:n=0
*(*int32)(unsafe.Add(a,_consts[212]))=n
*(*int32)(unsafe.Add(a,_consts[211]))=n
o= *(*int32)(unsafe.Add(a,_consts[213]))
if o!=0{goto e
}
f: *(*int32)(unsafe.Add(a,_consts[214]))=0
return 1
c:f=c-4
d= *_i32(a,uint32(f))
if d==0{goto b
}
g=c+d*36
h=d&7
if h!=0{goto g
}
l=g
h:if uint32((d-1)&1073741823)<7{goto b
}
b=l-288
i:r=Fn34397(m,b+252)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn34397(m,b+216)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn34397(m,b+180)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn34397(m,b+144)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn34397(m,b+108)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn34397(m,b+72)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn34397(m,b+36)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn34397(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if b!=c{b=b-288
goto i
}
b:Fn33742(m,f)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
g:i=g
j=h
j:e=i-36
p=Fn34397(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
k=j-1
if k!=0{i=e
j=k
goto j
}
l=e
goto h
a:return 0
e:Fn35245(m,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[213]))=0
goto f
}
func Fn34545(m*base.Module,l0 int32)int32{a:=m.M
var i,e,C,j,d,D,n,o,b,p,E,c,F,G,H,I int32
var J,f,K,q,L,r,s,k,t,u,N,l,v,w,O,x int32
var P,y,Q,g,z,A,B,h int32
i=0
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+32)=e
C= *_i32(a,uint32(l0)+12)
if uint32(e)<=uint32(C){h=i
}else{j=e-2
*_i32(a,uint32(l0)+28)=j
d=int32(*_u16(a,uint32(j)))
if d&64512!=56320{b=d
}else{D= *_i32(a,uint32(l0)+8)
if uint32(j)<=uint32(D){b=d
}else{n=e-4
o=int32(*_u16(a,uint32(n)))
if o&64512!=55296{b=d
}else{*_i32(a,uint32(l0)+28)=n
b=d+o<<10-56613888
}
}
}
if b&-1024==55296{h=i
}else{p= *_i32(a,uint32(l0))
E=int32(*_u16(a,uint32(p)+6))
if uint32(b)<uint32(E){h=i
}else{c= *_i32(a,uint32(p)+32)
F= *_i32(a,uint32(c)+4)
if uint32(b)<=65535{G= *_i32(a,uint32(c))
H=int32(*_u16(a,uint32(G+int32(uint32(b)>>5)&134217726)))
g=H+b&63
}else{if uint32(b)<=1114111{I= *_i32(a,uint32(c)+16)
if I<=b{J= *_i32(a,uint32(c)+12)
g=J-2
}else{f= *_i32(a,uint32(c))
K=int32(*_u8(a,uint32(c)+22))
if K!=0{q=128
}else{q=2040
}
L=int32(*_u16(a,uint32(f+b>>14<<1+q)))
r=int32(*_i16(a,uint32(f+int32(uint32(b)>>8)&62+L<<1)))
s=r&65535
k=int32(uint32(b)>>4)
t=k&31
if 0<=r{u=1
N=int32(*_u16(a,uint32(f+t<<(uint(u)%32)+s<<(uint(u)%32))))
y=N
}else{l=1
v=2
w=f+s&32767<<(uint(l)%32)+k&24<<(uint(l)%32)+int32(uint32(t)>>(uint(v)%32))&6
O=int32(*_u16(a,uint32(w)))
x=k&7<<(uint(l)%32)
P=int32(*_u16(a,uint32(w+x)+2))
y=O<<(uint(x+v)%32)&196608|P
}
g=y+b&15
}
}else{Q= *_i32(a,uint32(c)+12)
g=Q-1
}
}
z=1
A=int32(*_u16(a,uint32(F+g<<(uint(z)%32))))
if 64511<uint32(A){B=int32(uint32(A)>>(uint(z)%32))
}else{B=0
}
h=B
}
}
}
return h&255
}
func Fn34862(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,z,A,B,r,c,h,i,C,D,E,F,b,s,j,k int32
var G,H,I,J,d,e,t,l,f,u,n,K,L,N,O,o int32
var p,P,Q,R,S,q,v,w,g,x,T int32
y=m.G0
z=m.G4
if y-z<65536{goto d
}
A=m.G0
m.G0=A-32
B= *_i32(a,uint32(l0)+8)
if B==0{goto e
}
x=l1
f:T=m.G0
m.G0=T+32
return x
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l0)+12)=l1
r=l0+16
c= *_i32(a,uint32(l0)+36)
h=c-1
i= *_i32(a,uint32(r+h<<2))
if i!=0{goto g
}
b=l1
h:if c<2{g=b
goto b
}
if h&1==0{d=b
e=h
goto c
}
s=2
j=c-s
k= *_i32(a,uint32(r+j<<(uint(s)%32)))
if k==0{d=b
e=j
goto c
}
G= *_i32(a,uint32(k))
H= *_i32(a,uint32(G)+16)
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,k,b-1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=I
e=j
c:if c==2{g=d
goto b
}
t=2
l=d
f=e<<(uint(t)%32)+l0+12
u=e+t
i:n= *_i32(a,uint32(f))
if n!=0{goto j
}
o=l
k:p= *_i32(a,uint32(f-4))
if p!=0{goto l
}
q=o
m:v=2
w=u-v
if v<w{l=q
f=f-8
u=w
goto i
}
g=q
b: *_i32(a,uint32(l0)+8)=g
x=g
goto f
g:C= *_i32(a,uint32(i))
D= *_i32(a,uint32(C)+16)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,i,l1)
a=m.M
F=m.ExcPending
if F==0{b=E
goto h
}
a:return 0
j:K= *_i32(a,uint32(n))
L= *_i32(a,uint32(K)+16)
N=m.T0[L].(func(*base.Module,int32,int32)int32)(m,n,l-1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
o=N
goto k
l:P= *_i32(a,uint32(p))
Q= *_i32(a,uint32(P)+16)
R=m.T0[Q].(func(*base.Module,int32,int32)int32)(m,p,o-1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
q=R
goto m
}
func Fn34887(m*base.Module,l0 int32)int32{a:=m.M
var i,d,j,k,l,b,e,f,c,g,h,n int32
if uint32(l0)<=55295{goto c
}
if uint32(l0)<=65535{goto d
}
if 1114111<uint32(l0){b=3796
goto a
}
k=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[215])))
l=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+k<<1)+uint32(_consts[216])))
b=l0&31+l<<2
a:e=int32(*_u16(a,uint32(b<<1)+uint32(_consts[216])))
if e&768==0{goto b
}
f=base.I32_extend16_s(e)>>13
if f!= -4{goto e
}
c= -156
f:g= *_i32(a,uint32(c)+uint32(_consts[217]))
h=g&2097151
if h==l0{goto g
}
if l0<h{goto b
}
if c!=0{c=c+4
goto f
}
b:return l0
e:return l0+f
c:i=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[216])))
b=l0&31+i<<2
goto a
d:if uint32(l0)<56320{goto h
}
d=0
i:j=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+d)+uint32(_consts[216])))
b=l0&31+j<<2
goto a
h:d=640
goto i
g:n= *_i32(a,uint32(int32(uint32(g)>>19)&8188)+uint32(_consts[218]))
return n&2097151
}
func Fn35372(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var B,aj,ak,al,d,am,C,an,D,E,e,ao,F,G,c,H int32
var ap,aq,ar,I,k,J,K,L,l,N,f,as,n,at,O,o int32
var p,P,g,q,r,Q,R,s,t,S,T,U,h,u,V,au int32
var W,v,w,X,Y,x,Z,aa,ab,i,y,j,ac,z,ad,A int32
var ae,av,aw,ax,b,ay,af,az,ag,ah,ai int32
B=0
if l4==B{goto i
}
aj= *_i32(a,uint32(l4))
if aj<=0{goto j
}
ai=B
k:return ai
i:return 0
j:if 3<l1{goto e
}
if l3<0{goto e
}
if l2!=0{goto f
}
if l3==0{goto f
}
e: *_i32(a,uint32(l4))=1
return 0
f:if uint32(l0)<=1114111{goto l
}
m:d=0
if l4==d{goto b
}
am= *_i32(a,uint32(l4))
if 0<am{goto b
}
if d<l3{goto n
}
if l3==d{goto o
}
D=15
p:E=D
q: *_i32(a,uint32(l4))=E
b:return d
r:e= *(*int32)(unsafe.Add(a,_consts[219]))
ao= *_i32(a,uint32(e)+12)
F=e+ao
G= *_i32(a,uint32(F))
if G!=0{goto s
}
t:if l1==2{goto u
}
aw=Fn35374(m,e,l0,l1,l2,l3&65535)
a=m.M
b=aw
c:if l4==0{goto a
}
if b<0{goto a
}
ay= *_i32(a,uint32(l4))
if 0<ay{goto a
}
if b<l3{goto v
}
if l3==b{goto w
}
ag=15
x:ah=ag
y: *_i32(a,uint32(l4))=ah
a:ai=b
goto k
l:ak=Fn35373(m,l4)
a=m.M
al=m.ExcPending
if al!=0{goto z
}
if ak!=0{goto r
}
goto m
z:return 0
n:C=0
*_u8(a,uint32(l2+d))=uint8(C)
an= *_i32(a,uint32(l4))
if an== -124{E=C
goto q
}
goto b
o:D= -124
goto p
A:ax=Fn35376(m,c,l0,l1,l2,l3&65535)
a=m.M
b=ax
goto c
s:c=F+4
H=G
B:ap= *_i32(a,uint32(c))
if uint32(ap)<=uint32(l0){goto C
}
D:ar=int32(*_u16(a,uint32(c)+10))
I=H-1
if I!=0{c=c+ar
H=I
goto B
}
goto t
C:aq= *_i32(a,uint32(c)+4)
if uint32(l0)<=uint32(aq){goto A
}
goto D
u:k=l3&65535
J=Fn35374(m,e,l0,2,l2,k)
a=m.M
if J!=0{b=J
goto c
}
if l0<64976{goto g
}
K=30
if uint32(l0)<65008{f=K
goto d
}
if 1114111<uint32(l0){goto g
}
L=65534
if l0&L==L{f=K
goto d
}
g:l=Fn34915(m,l0)
a=m.M
if l==18{goto E
}
if 32<uint32(l){n=8707918
goto F
}
f=l
d:as= *_i32(a,uint32(f<<2)+uint32(_consts[220]))
n=as
F:if k!=0{goto G
}
o=l2
p=0
H:P=int32(*_u8(a,uint32(n)))
if P!=0{goto I
}
h=o
u=p
V=3
J:if u&65535!=0{goto K
}
v=h
w=0
L:if l0!=0{goto M
}
i=4
N:if w&65535==0{goto h
}
y=l0
j=i
ac=w
O:z=y&15
if uint32(z)<10{goto P
}
ad=z+55
Q: *_u8(a,uint32(j+(v-1)))=uint8(ad)
A=ac-1
ae=y>>4
if base.B2i32(ae==0)&base.B2i32(j<2)!=0{goto R
}
if A&65535!=0{y=ae
j=j-1
ac=A
goto O
}
R:if A&65535==0{goto h
}
av=62
*_u8(a,uint32(v+i))=uint8(av)
h:b=(i+V)&65535
goto c
E:if l0&-1024==55296{goto S
}
N=32
T:f=N
goto d
S:N=31
goto T
G:at=60
*_u8(a,uint32(l2))=uint8(at)
O=1
o=l2+O
p=k-O
goto H
I:g=o
q=p
r=1
Q=P
U:if q&65535!=0{goto V
}
s=g
t=0
W:S=1
T=r+S
U=int32(*_u8(a,uint32(n+T&65535-S)))
if U!=0{g=s
q=t
r=T
Q=U
goto U
}
h=s
u=t
V=r+3
goto J
V: *_u8(a,uint32(g))=uint8(Q)
R=1
s=g+R
t=q-R
goto W
K:au=45
*_u8(a,uint32(h))=uint8(au)
W=1
v=h+W
w=u-W
goto L
M:X=0
Y=l0
X:x=X+1
Z=Y>>4
if Z!=0{X=x
Y=Z
goto X
}
aa=4
if uint32(x)<=uint32(aa){goto Y
}
ab=x
Z:i=ab
goto N
Y:ab=aa
goto Z
P:ad=z|48
goto Q
v:af=0
*_u8(a,uint32(l2+b))=uint8(af)
az= *_i32(a,uint32(l4))
if az== -124{ah=af
goto y
}
goto a
w:ag= -124
goto x
}
func Fn35563(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,c,C,b,D,f,l,d,E,n,o,g,p,q,r,s int32
var F,t,e,u,v,h,w,i,x,y,z,j,A,B,G,H int32
var I int32
_=G
if l2<=l1{goto c
}
k=l2-l1
c=Fn34278(m,k<<1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c==0{goto c
}
b=int32(*_i16(a,uint32(l0)+4))
if 0<=l1{goto d
}
d=0
e:if l2<0{goto f
}
n= *_i32(a,uint32(l0)+8)
o=b>>5
if b<0{goto g
}
g=o
h:if l2<g{goto i
}
p=g
j:q=o
r=n
s=p
k:F= *_i32(a,uint32(l0)+16)
if b&2!=0{goto l
}
t=F
m:if b<0{goto n
}
e=q
o:if d<e{goto p
}
u=e
q:v=0
if v<=d{goto r
}
h=v
s:w=t+h<<1
if w==c{goto b
}
i=s-d
x=e-h
if i<x{goto t
}
y=x
u:z=0
if z<=i{goto v
}
j=z
w:if j<=0{goto b
}
A=j<<1
if A==0{goto b
}
base.MemoryCopy(m,c,w,A)
b:B=0
G=Fn35518(m,l0,l3,B,c,B,k)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn34280(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c:return
a:return
d:D= *_i32(a,uint32(l0)+8)
if b<0{goto x
}
f=b>>5
y:if l1<f{goto z
}
l=f
A:d=l
goto e
x:f=D
goto y
z:l=l1
goto A
f:E= *_i32(a,uint32(l0)+8)
q=b>>5
r=E
s=0
goto k
g:g=n
goto h
i:p=l2
goto j
l:t=l0+6
goto m
n:e=r
goto o
p:u=d
goto q
r:h=u
goto s
t:y=i
goto u
v:j=y
goto w
}
func Fn35912(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,q,r,j,k,d,s,g,e,t,u,h,i,l,v int32
var w,c,n,x,y,z,A,o,B,f int32
p=m.G0
b=p-16
m.G0=b
if l0!=0{goto e
}
Fn37790(m,9260851,9122177,1405,8890566)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+16
return f
c:l= *_i32(a,uint32(h)+20)
if i==0{goto f
}
*_i32(a,uint32(i)+20)=l
g:v=int32(*(*uint8)(unsafe.Add(a,_consts[221])))
if v&1!=0{goto h
}
d:c=h
i:n= *_i32(a,uint32(c)+12)
x= *_i32(a,uint32(c)+4)
y= *_i32(a,uint32(c)+8)
Fn36070(m,y,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn36083(m,c,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if n!=0{c=n
goto i
}
o=x-100
if 21<uint32(o){f=0
goto b
}
B= *_i32(a,uint32(o<<2)+uint32(_consts[222]))
f=B
goto b
e:q=int32(*(*uint8)(unsafe.Add(a,_consts[221])))
if q&1!=0{goto j
}
k:j= -1
k= *_i32(a,uint32(l0))
d= *_i32(a,uint32(k)+16)
if d==0{f=j
goto b
}
s= *_i32(a,uint32(d))
if s==l1{h=d
i=0
goto c
}
g=d
l:e= *_i32(a,uint32(g)+20)
if e==0{f=j
goto b
}
t= *_i32(a,uint32(e))
if l1!=t{g=e
goto l
}
h=e
i=g
goto c
j: *_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
Fn36001(m,1,9770057,b)
a=m.M
r=m.ExcPending
if r==0{goto k
}
a:return 0
f: *_i32(a,uint32(k)+16)=l
goto g
h:Fn36001(m,1,9762353,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto d
goto d
}
func Fn35936(m*base.Module,l0 int32)int32{g:=m.M
var a,f,d,e,h,i,j,c,b int32
a=l0
d:f=int32(*(*uint8)(unsafe.Add(g,uint32(a))))
if f!=92{goto e
}
d=0
e=int32(*(*uint8)(unsafe.Add(g,uint32(a)+1)))
if e==d{b=d
goto a
}
h=a+1
if uint32((e-48)&255)<10{goto c
}
switch e-40{case 0,1,2,52:c=h
goto b
default:b=d
case 25,26,27,28,29,30,57,58,59,60,61,62:goto c
}
a:return b
f:b=0
goto a
b:a=c+1
goto d
e:switch f-40{case 0,1:goto f
case 2:b=a
goto a
default:}
if f!=0{c=a
goto b
}
b=a
goto a
c:i=a+2
j=int32(*(*uint8)(unsafe.Add(g,uint32(a)+2)))
if uint32((j-48)&255)<10{c=i
goto b
}
switch j&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:c=i
goto b
default:}
if e!=92{b=d
goto a
}
c=h
goto b
}
func Fn35980(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var y,z,A,j,k,b,l,c,n,B,e,C,o,f,p,D int32
var E,q,F,r,g,s,G,H,t,u,I,h,J,v,i,w int32
var K,L,x,d,N,O int32
_,_=y,N
y=Fn36101(m,l1,2,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0))
j=A+172
k=j
d:b= *_i32(a,uint32(k))
if b==0{goto e
}
u= *_i32(a,uint32(b)+4)
I= *_i32(a,uint32(u))
h=m.T0[I].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l3,l4,u)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if h==0{k=b
goto d
}
v= *_i32(a,uint32(j))
if v==b{d=h
goto b
}
i=v
f:w= *_i32(a,uint32(i)+4)
K= *_i32(a,uint32(w)+4)
m.T0[K].(func(*base.Module,int32,int32,int32))(m,l0,l1,w)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
x= *_i32(a,uint32(i))
if x!=b{i=x
goto f
}
d=h
b:N=Fn36101(m,l1,1,l2)
a=m.M
O=m.ExcPending
if O==0{return d
}
a:return 0
e:l=27933340
g:c= *_i32(a,uint32(l))
if c==0{goto h
}
n= *_i32(a,uint32(c)+4)
B= *_i32(a,uint32(n))
e=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l3,l4,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if e==0{l=c
goto g
}
o= *(*int32)(unsafe.Add(a,_consts[223]))
if c!=o{goto i
}
c:F= *_i32(a,uint32(l0))
r= *_i32(a,uint32(F)+172)
if r==0{d=e
goto b
}
g=r
j:s= *_i32(a,uint32(g)+4)
G= *_i32(a,uint32(s)+4)
m.T0[G].(func(*base.Module,int32,int32,int32))(m,l0,l1,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
t= *_i32(a,uint32(g))
if t!=0{g=t
goto j
}
d=e
goto b
h:return 0
i:f=o
k:p= *_i32(a,uint32(f)+4)
D= *_i32(a,uint32(p)+4)
m.T0[D].(func(*base.Module,int32,int32,int32))(m,l0,l1,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q= *_i32(a,uint32(f))
if q!=c{f=q
goto k
}
goto c
goto c
}
func Fn35992(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,b,i,c,u,d,j,k,e,v,f,l,w,n,x,y int32
var o,g,p,z,q,A,r,s,B,h,C,D int32
t=m.G0
b=t-16
m.G0=b
if l0!=0{goto d
}
Fn37790(m,9260335,9127409,1373,8481177)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn37790(m,9260683,9127409,1374,8481177)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:if l1==0{goto e
}
*_i32(a,uint32(l0))=0
if l2!=0{goto f
}
i=9716809
g:c=Fn36004(m,l1,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==0{goto h
}
d=c-8
j=0
i:k=d+4
e=j+1
v= *_i32(a,uint32(d+8))
if v!=0{d=k
j=e
goto i
}
if e!=1{goto j
}
k:Fn36002(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=0
b:m.G0=b+16
return h
f:i=l2
goto g
a:return 0
h:h=1
goto b
j:f=k
l=e
l:w= *_i32(a,uint32(f))
n=Fn35985(m,w,b+12,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if n!=0{goto m
}
q= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(l0))
*_i32(a,uint32(q))=A
*_i32(a,uint32(l0))=q
r=1
s=l-r
if r<s{f=f-4
l=s
goto l
}
goto k
m:Fn36002(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
o= *_i32(a,uint32(l0))
if o!=0{goto n
}
c: *_i32(a,uint32(l0))=0
h=n
goto b
n:g=o
o:p= *_i32(a,uint32(g))
Fn35987(m,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if p!=0{g=p
goto o
}
goto c
goto c
}
func Fn36573(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,h,c,i,j,B,k,C,D,l,n,o,p,d,e,E int32
var F,q,r,G,s,t,H,u,v,f,w,x,y,z,A,g int32
b=0
if l0==b{g=b
}else{if l1==0{g=b
}else{h=int32(uint32(l1)>>2)
if h!=0{c=l0
i=b
j=h
for{B=int32(*_u8(a,uint32(c+2)))
k=11
C=int32(*_u8(a,uint32(c+3)))
D=int32(*_u16(a,uint32(c)))
l=D+i
n=B<<(uint(k)%32)|C<<19^l<<16^l
o=int32(uint32(n)>>(uint(k)%32))+n
p=j-1
if p!=0{c=c+4
i=o
j=p
continue
}
break
break
}
d=l0+l1&-4
e=o
}else{d=l0
e=b
}
switch l1&3-1{case 0:H=int32(*_u8(a,uint32(d)))
u=e+H
v=u<<10^u
f=int32(uint32(v)>>1)+v
case 1:G=int32(*_u16(a,uint32(d)))
s=G+e
t=s<<11^s
f=int32(uint32(t)>>17)+t
case 2:E=int32(*_i8(a,uint32(d)+2))
F=int32(*_u16(a,uint32(d)))
q=F+e
r=E<<18^q<<16^q
f=int32(uint32(r)>>11)+r
default:f=e
}
w=f<<3^f
x=int32(uint32(w)>>5)+w
y=x<<4^x
z=int32(uint32(y)>>17)+y
A=z<<25^z
g=int32(uint32(A)>>6)+A
}
}
return g
}
func Fn36820(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var i,j,f,b,g,k,a,l,n,y,o,p,z,A,q,d int32
var h,B,r,e,s,t,u,v,w,x,C int32
i=0
if l2<=i{goto c
}
f=l0
b=l1
g=i
k=l2+1
d:a= *(*int32)(unsafe.Add(c,uint32(f)))
if a!=0{goto e
}
w=b
x=g
f:C=0
*(*uint8)(unsafe.Add(c,uint32(w)))=uint8(C)
return x
c:j=0
*(*uint8)(unsafe.Add(c,uint32(l1)))=uint8(j)
return j
e:if uint32(a)<=127{goto g
}
if uint32(a)<=2047{goto h
}
if uint32(a)<=65535{goto i
}
o=63
p=128
z=int32(uint32(a)>>6)&o|p
*(*uint8)(unsafe.Add(c,uint32(b)+2))=uint8(z)
A=int32(uint32(a)>>12)&o|p
*(*uint8)(unsafe.Add(c,uint32(b)+1))=uint8(A)
q=int32(uint32(a)>>18)&7| -16
*(*uint8)(unsafe.Add(c,uint32(b)))=uint8(q)
d=q
h=3
a:B=a&63|128
*(*uint8)(unsafe.Add(c,uint32(h+b)))=uint8(B)
if d&224==192{e=2
goto b
}
if d&240==224{goto j
}
r=4
k:e=r
b:s=e+b
t=e+g
u=1
v=k-u
if u<v{f=f+4
b=s
g=t
k=v
goto d
}
w=s
x=t
goto f
g: *(*uint8)(unsafe.Add(c,uint32(b)))=uint8(a)
e=1
goto b
h:l=int32(uint32(a)>>6)| -64
*(*uint8)(unsafe.Add(c,uint32(b)))=uint8(l)
d=l
h=1
goto a
i:n=int32(uint32(a)>>12)| -32
*(*uint8)(unsafe.Add(c,uint32(b)))=uint8(n)
y=int32(uint32(a)>>6)&63|128
*(*uint8)(unsafe.Add(c,uint32(b)+1))=uint8(y)
d=n
h=2
goto a
j:r=3
goto k
}
func Fn36985(m*base.Module,l0 int32)int32{b:=m.M
var c,a,i,j,k,l,n,o,p,e,z,q,A,r,B,s int32
var C,t,D,u,E,v,F,w,x,G,y,g,h,f,d int32
c=0
a=c
i=c
j=c
k=c
l=c
n=c
o=c
p=c
for{e=int32(*(*uint8)(unsafe.Add(b,uint32(l0+a))))
z=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[224]))))
q=i|(e^z)
A=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[225]))))
r=p|(e^A)
B=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[226]))))
s=o|(e^B)
C=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[227]))))
t=n|(e^C)
D=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[228]))))
u=l|(e^D)
E=int32(*(*uint8)(unsafe.Add(b,uint32(a+26720112- -64))))
v=k|(e^E)
F=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[229]))))
w=j|(e^F)
x=a+1
if x!=31{a=x
i=q
j=w
k=v
l=u
n=t
o=s
p=r
continue
}
break
break
}
G=int32(*(*uint8)(unsafe.Add(b,uint32(l0+31))))
y=127
g=G&y
h=g^y
f=255
d=1
return int32(uint32((r|h)&f-d|((h|s)&f-d|((h|t)&f-d|((u|(g^122))&f-d|((v|(g^5))&f-d|((g|w)&f-d|((g|q)&f-d)))))))>>8)&d
}
func Fn37070(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ai,u,s,aj,t,cy,ak,d,b,cz,f,cA,cB,cC,cD,cE int32
var cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,al,am,an,v,w,ao int32
var cP,ap,e,c,cQ,g,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0 int32
var c1,c2,c3,c4,c5,aq,x,ar,y,c6,z,q,A,c7,r int32
var c8,as,c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,at int64
var B,C,D,E,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,dm int64
var dn,do,dp,aF,h,aG,aH,i,aI,aJ,dq,dr,aK,aL,aM,aN int64
var aO,j,aP,aQ,k,aR,aS,ds,dt,aT,aU,aV,aW,aX,aY,aZ int64
var du,dv,a0,a1,a2,a3,a4,a5,a6,a7,a8,F,G,H,a9,dw int64
var dx,ba,bb,bc,bd,be,bf,bg,I,J,K,bh,dy,dz,bi,bj int64
var bk,bl,bm,bn,L,N,O,bo,dA,dB,bp,bq,br,bs,bt,P int64
var Q,R,bu,dC,dD,dE,dF,dG,dH,dI,dJ,bv,dK,dL,dM,dN int64
var dO,dP,dQ,dR,dS,dT,dU,dV,dW,bw,S,T,U,V,bx,by int64
var bz,bA,bB,bC,bD,bE,bF,bG,bH,dX,dY,dZ,d0,bI,l,bJ int64
var bK,n,bL,bM,d1,d2,bN,bO,bP,bQ,bR,o,bS,bT,p,bU int64
var bV,d3,d4,bW,bX,bY,bZ,b0,b1,b2,d5,d6,b3,b4,b5,b6 int64
var b7,b8,b9,ca,cb,W,X,Y,cc,d7,d8,cd,ce,cf,cg,ch int64
var ci,cj,Z,aa,ab,ck,d9,ea,cl,cm,cn,co,cp,cq,ac,ad int64
var ae,cr,eb,ec,cs,ct,cu,cv,cw,af,ag,ah,cx,ed,ee,ef int64
var eg,eh,ei,ej,ek int64
ai=0
if l2==ai{r=ai
}else{u= -1
if l0==0{r=u
}else{if l1==0{r=u
}else{c8= *_i64(a,uint32(l0)+80)
if c8!=0{r=u
}else{s= *_i32(a,uint32(l0)+224)
if uint32(s+l2)<129{z=l1
q=l2
A=s
}else{aj=l0+96
t=128-s
if t!=0{base.MemoryCopy(m,s+aj,l1,t)
}else{}
as= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l0)+64)=as+128
c9= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l0)+72)=c9+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(as)))
cy=m.G0
ak=128
d=cy-ak
base.MemoryCopy(m,d,aj,ak)
da= *_i64(a,uint32(l0)+88)
db= *_i64(a,uint32(l0)+80)
dc= *_i64(a,uint32(l0)+72)
dd= *_i64(a,uint32(l0)+64)
de= *_i64(a,uint32(l0)+56)
df= *_i64(a,uint32(l0)+48)
dg= *_i64(a,uint32(l0)+40)
dh= *_i64(a,uint32(l0)+32)
di= *_i64(a,uint32(l0)+24)
dj= *_i64(a,uint32(l0)+16)
dk= *_i64(a,uint32(l0)+8)
dl= *_i64(a,uint32(l0))
b=0
at=dl
B=de
C=df
D=dg
E=dh
au=da^6620516959819538809
av=dc^ -7276294671716946913
aw=dd^5840696475078001361
ax=di
ay=dj
az=dk
aA= -6534734903238641935
aB=db^2270897969802886507
aC=4354685564936845355
aD= -4942790177534073029
aE=7640891576956012808
for{cz= *_i32(a,uint32(b)+uint32(_consts[230]))
f=3
dm= *_i64(a,uint32(d+cz<<(uint(f)%32)))
cA= *_i32(a,uint32(b)+uint32(_consts[231]))
dn= *_i64(a,uint32(d+cA<<(uint(f)%32)))
cB= *_i32(a,uint32(b)+uint32(_consts[232]))
do= *_i64(a,uint32(d+cB<<(uint(f)%32)))
cC= *_i32(a,uint32(b)+uint32(_consts[233]))
dp= *_i64(a,uint32(d+cC<<(uint(f)%32)))
aF=dp+(B+ax)
h=32
aG=base.I64_rotl(au^aF,h)
aH=aA+aG
i=40
aI=base.I64_rotl(aH^B,i)
aJ=do+(aI+aF)
cD= *_i32(a,uint32(b)+uint32(_consts[234]))
dq= *_i64(a,uint32(d+cD<<(uint(f)%32)))
cE= *_i32(a,uint32(b)+uint32(_consts[235]))
dr= *_i64(a,uint32(d+cE<<(uint(f)%32)))
aK=dr+(at+E)
aL=base.I64_rotl(aw^aK,h)
aM=aE+aL
aN=base.I64_rotl(aM^E,i)
aO=dq+(aN+aK)
j=48
aP=base.I64_rotl(aO^aL,j)
aQ=aP+aM
k=1
aR=base.I64_rotl(aQ^aN,k)
aS=dn+(aJ+aR)
cF= *_i32(a,uint32(b)+uint32(_consts[236]))
ds= *_i64(a,uint32(d+cF<<(uint(f)%32)))
cG= *_i32(a,uint32(b)+uint32(_consts[237]))
dt= *_i64(a,uint32(d+cG<<(uint(f)%32)))
aT=dt+(C+ay)
aU=base.I64_rotl(aB^aT,h)
aV=aC+aU
aW=base.I64_rotl(aV^C,i)
aX=ds+(aW+aT)
aY=base.I64_rotl(aX^aU,j)
aZ=base.I64_rotl(aS^aY,h)
cH= *_i32(a,uint32(b)+uint32(_consts[238]))
du= *_i64(a,uint32(d+cH<<(uint(f)%32)))
cI= *_i32(a,uint32(b)+uint32(_consts[239]))
dv= *_i64(a,uint32(d+cI<<(uint(f)%32)))
a0=dv+(D+az)
a1=base.I64_rotl(av^a0,h)
a2=aD+a1
a3=base.I64_rotl(a2^D,i)
a4=du+(a3+a0)
a5=base.I64_rotl(a4^a1,j)
a6=a5+a2
a7=aZ+a6
a8=base.I64_rotl(a7^aR,i)
F=dm+(a8+aS)
G=base.I64_rotl(F^aZ,j)
H=G+a7
a9=base.I64_rotl(H^a8,k)
cJ= *_i32(a,uint32(b)+uint32(_consts[240]))
dw= *_i64(a,uint32(d+cJ<<(uint(f)%32)))
cK= *_i32(a,uint32(b)+uint32(_consts[241]))
dx= *_i64(a,uint32(d+cK<<(uint(f)%32)))
ba=base.I64_rotl(aG^aJ,j)
bb=ba+aH
bc=base.I64_rotl(bb^aI,k)
bd=dx+(bc+aX)
be=base.I64_rotl(bd^a5,h)
bf=be+aQ
bg=base.I64_rotl(bf^bc,i)
I=dw+(bg+bd)
J=base.I64_rotl(I^be,j)
K=J+bf
bh=base.I64_rotl(K^bg,k)
cL= *_i32(a,uint32(b)+uint32(_consts[242]))
dy= *_i64(a,uint32(d+cL<<(uint(f)%32)))
cM= *_i32(a,uint32(b)+uint32(_consts[243]))
dz= *_i64(a,uint32(d+cM<<(uint(f)%32)))
bi=aV+aY
bj=base.I64_rotl(bi^aW,k)
bk=dz+(bj+a4)
bl=base.I64_rotl(bk^aP,h)
bm=bl+bb
bn=base.I64_rotl(bm^bj,i)
L=dy+(bn+bk)
N=base.I64_rotl(L^bl,j)
O=N+bm
bo=base.I64_rotl(O^bn,k)
cN= *_i32(a,uint32(b)+uint32(_consts[244]))
dA= *_i64(a,uint32(d+cN<<(uint(f)%32)))
cO= *_i32(a,uint32(b)+uint32(_consts[245]))
dB= *_i64(a,uint32(d+cO<<(uint(f)%32)))
bp=base.I64_rotl(a3^a6,k)
bq=dB+(bp+aO)
br=base.I64_rotl(bq^ba,h)
bs=br+bi
bt=base.I64_rotl(bs^bp,i)
P=dA+(bt+bq)
Q=base.I64_rotl(P^br,j)
R=Q+bs
bu=base.I64_rotl(R^bt,k)
al=b- -64
if al!=768{b=al
at=P
B=bh
C=bo
D=bu
E=a9
au=Q
av=J
aw=N
ax=F
ay=I
az=L
aA=O
aB=G
aC=R
aD=H
aE=K
continue
}
break
break
}
dC= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=P^dC^K
dD= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=L^dD^H
dE= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=I^dE^R
dF= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=F^dF^O
dG= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=a9^dG^N
dH= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=bu^dH^J
dI= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=bo^dI^G
dJ= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=bh^dJ^Q
am=0
*_i32(a,uint32(l0)+224)=am
an=l1+t
v=l2-t
if uint32(v)<129{z=an
q=v
A=am
}else{w=an
ao=v
for{bv= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l0)+64)=bv+128
dK= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l0)+72)=dK+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(bv)))
cP=m.G0
ap=128
e=cP-ap
base.MemoryCopy(m,e,w,ap)
dL= *_i64(a,uint32(l0)+88)
dM= *_i64(a,uint32(l0)+80)
dN= *_i64(a,uint32(l0)+72)
dO= *_i64(a,uint32(l0)+64)
dP= *_i64(a,uint32(l0)+56)
dQ= *_i64(a,uint32(l0)+48)
dR= *_i64(a,uint32(l0)+40)
dS= *_i64(a,uint32(l0)+32)
dT= *_i64(a,uint32(l0)+24)
dU= *_i64(a,uint32(l0)+16)
dV= *_i64(a,uint32(l0)+8)
dW= *_i64(a,uint32(l0))
c=0
bw=dW
S=dP
T=dQ
U=dR
V=dS
bx=dL^6620516959819538809
by=dN^ -7276294671716946913
bz=dO^5840696475078001361
bA=dT
bB=dU
bC=dV
bD= -6534734903238641935
bE=dM^2270897969802886507
bF=4354685564936845355
bG= -4942790177534073029
bH=7640891576956012808
for{cQ= *_i32(a,uint32(c)+uint32(_consts[230]))
g=3
dX= *_i64(a,uint32(e+cQ<<(uint(g)%32)))
cR= *_i32(a,uint32(c)+uint32(_consts[231]))
dY= *_i64(a,uint32(e+cR<<(uint(g)%32)))
cS= *_i32(a,uint32(c)+uint32(_consts[232]))
dZ= *_i64(a,uint32(e+cS<<(uint(g)%32)))
cT= *_i32(a,uint32(c)+uint32(_consts[233]))
d0= *_i64(a,uint32(e+cT<<(uint(g)%32)))
bI=d0+(S+bA)
l=32
bJ=base.I64_rotl(bx^bI,l)
bK=bD+bJ
n=40
bL=base.I64_rotl(bK^S,n)
bM=dZ+(bL+bI)
cU= *_i32(a,uint32(c)+uint32(_consts[234]))
d1= *_i64(a,uint32(e+cU<<(uint(g)%32)))
cV= *_i32(a,uint32(c)+uint32(_consts[235]))
d2= *_i64(a,uint32(e+cV<<(uint(g)%32)))
bN=d2+(bw+V)
bO=base.I64_rotl(bz^bN,l)
bP=bH+bO
bQ=base.I64_rotl(bP^V,n)
bR=d1+(bQ+bN)
o=48
bS=base.I64_rotl(bR^bO,o)
bT=bS+bP
p=1
bU=base.I64_rotl(bT^bQ,p)
bV=dY+(bM+bU)
cW= *_i32(a,uint32(c)+uint32(_consts[236]))
d3= *_i64(a,uint32(e+cW<<(uint(g)%32)))
cX= *_i32(a,uint32(c)+uint32(_consts[237]))
d4= *_i64(a,uint32(e+cX<<(uint(g)%32)))
bW=d4+(T+bB)
bX=base.I64_rotl(bE^bW,l)
bY=bF+bX
bZ=base.I64_rotl(bY^T,n)
b0=d3+(bZ+bW)
b1=base.I64_rotl(b0^bX,o)
b2=base.I64_rotl(bV^b1,l)
cY= *_i32(a,uint32(c)+uint32(_consts[238]))
d5= *_i64(a,uint32(e+cY<<(uint(g)%32)))
cZ= *_i32(a,uint32(c)+uint32(_consts[239]))
d6= *_i64(a,uint32(e+cZ<<(uint(g)%32)))
b3=d6+(U+bC)
b4=base.I64_rotl(by^b3,l)
b5=bG+b4
b6=base.I64_rotl(b5^U,n)
b7=d5+(b6+b3)
b8=base.I64_rotl(b7^b4,o)
b9=b8+b5
ca=b2+b9
cb=base.I64_rotl(ca^bU,n)
W=dX+(cb+bV)
X=base.I64_rotl(W^b2,o)
Y=X+ca
cc=base.I64_rotl(Y^cb,p)
c0= *_i32(a,uint32(c)+uint32(_consts[240]))
d7= *_i64(a,uint32(e+c0<<(uint(g)%32)))
c1= *_i32(a,uint32(c)+uint32(_consts[241]))
d8= *_i64(a,uint32(e+c1<<(uint(g)%32)))
cd=base.I64_rotl(bJ^bM,o)
ce=cd+bK
cf=base.I64_rotl(ce^bL,p)
cg=d8+(cf+b0)
ch=base.I64_rotl(cg^b8,l)
ci=ch+bT
cj=base.I64_rotl(ci^cf,n)
Z=d7+(cj+cg)
aa=base.I64_rotl(Z^ch,o)
ab=aa+ci
ck=base.I64_rotl(ab^cj,p)
c2= *_i32(a,uint32(c)+uint32(_consts[242]))
d9= *_i64(a,uint32(e+c2<<(uint(g)%32)))
c3= *_i32(a,uint32(c)+uint32(_consts[243]))
ea= *_i64(a,uint32(e+c3<<(uint(g)%32)))
cl=bY+b1
cm=base.I64_rotl(cl^bZ,p)
cn=ea+(cm+b7)
co=base.I64_rotl(cn^bS,l)
cp=co+ce
cq=base.I64_rotl(cp^cm,n)
ac=d9+(cq+cn)
ad=base.I64_rotl(ac^co,o)
ae=ad+cp
cr=base.I64_rotl(ae^cq,p)
c4= *_i32(a,uint32(c)+uint32(_consts[244]))
eb= *_i64(a,uint32(e+c4<<(uint(g)%32)))
c5= *_i32(a,uint32(c)+uint32(_consts[245]))
ec= *_i64(a,uint32(e+c5<<(uint(g)%32)))
cs=base.I64_rotl(b6^b9,p)
ct=ec+(cs+bR)
cu=base.I64_rotl(ct^cd,l)
cv=cu+cl
cw=base.I64_rotl(cv^cs,n)
af=eb+(cw+ct)
ag=base.I64_rotl(af^cu,o)
ah=ag+cv
cx=base.I64_rotl(ah^cw,p)
aq=c- -64
if aq!=768{c=aq
bw=af
S=ck
T=cr
U=cx
V=cc
bx=ag
by=aa
bz=ad
bA=W
bB=Z
bC=ac
bD=ae
bE=X
bF=ah
bG=Y
bH=ab
continue
}
break
break
}
ed= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=af^ed^ab
ee= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=ac^ee^Y
ef= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=Z^ef^ah
eg= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=W^eg^ae
eh= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=cc^eh^ad
ei= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=cx^ei^aa
ej= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=cr^ej^X
ek= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=ck^ek^ag
x=128
ar=w+x
y=ao-x
if uint32(x)<uint32(y){w=ar
ao=y
continue
}
break
break
}
c6= *_i32(a,uint32(l0)+224)
z=ar
q=y
A=c6
}
}
if q!=0{base.MemoryCopy(m,l0+A+96,z,q)
}else{}
c7= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=c7+q
r=0
}
}
}
}
return r
}
func Fn37260(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,p,d,q,l,r,e,b,s,t,u,v,w,x,y,h int32
var n,z,A,B,o,C,D,E,F,G,H int32
var f,i,g,j,c float64
k=0
if l1!=1{goto f
}
d= *_i32(a,uint32(l0)+16)
if d==0{e=k
goto c
}
q= *_i32(a,uint32(d)+8)
if q==0{e=k
goto c
}
l=0
*_i32(a,uint32(d)+8)=l
r= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=l
e=r
c:b=Fn16153(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+8)
if t!=0{goto d
}
if b==0{goto g
}
u= *_i32(a,uint32(b))
if u==0{goto h
}
v= *_i32(a,uint32(b)+8)
w= *_i32(a,uint32(v))
f=Fn16178(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if base.F64_ne(f,f)!=0{goto i
}
y= *_i32(a,uint32(b))
if y<2{c=f
goto b
}
i=f
h=4
n=1
j:z= *_i32(a,uint32(b)+8)
A= *_i32(a,uint32(z+h))
g=Fn16178(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if base.F64_ne(g,g)!=0{goto k
}
if base.F64_lt(i,g)!=0{goto l
}
j=i
m:o=n+1
C= *_i32(a,uint32(b))
if o<C{i=j
h=h+4
n=o
goto j
}
c=j
b:Fn16157(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e!=0{goto n
}
e:F=Fn16173(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn16145(m,l0,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d:return
f:Fn16139(m,l0,12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if l0==0{goto d
}
*_i32(a,uint32(l0)+8)=12
return
a:return
g:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
h:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
i:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
k:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
l:j=g
goto m
n:Fn15364(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto e
goto e
}
func Fn37291(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var P,Q,R,b,S,c,f,T,g,U,u,v,w,x,i,y int32
var z,A,j,B,C,D,E,h,k,F,l,G,H,I,n,J int32
var K,o,p,q,L,N,r,s,t,O,V,W,X,d,Y,e int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap int32
var aq int64
P=m.G0
Q=m.G4
if P-Q<65536{goto e
}
R=m.G0
b=R-32
m.G0=b
if l0==0{goto a
}
if l1==0{goto a
}
if l2==0{goto a
}
if l3==0{goto a
}
S= *_i32(a,uint32(l1))
if S==0{goto a
}
c= *_i32(a,uint32(l1)+4)
if c==0{goto a
}
f=0
T=m.G0
g=T-16
m.G0=g
if c==f{d=f
goto c
}
if l2==0{d=f
goto c
}
U= *_i32(a,uint32(c)+4)
if U==0{d=f
goto c
}
u= *_i32(a,uint32(c)+16)
v=base.I32_rotl(u,int32(15))
w=u^15104
x=int32(*_u8(a,uint32(l2)))
if x!=0{goto f
}
D=v
E=w
g:h=E*9
k=base.I32_rotl(D+h,int32(7))*5
if l3==0{o=k
p=h
goto d
}
F=int32(*_u8(a,uint32(l3)))
if F==0{o=k
p=h
goto d
}
l=l3+1
G=F
H=k
I=h
h:n=(I+G&255)*9
J=base.I32_rotl(n+H,int32(7))*5
K=int32(*_u8(a,uint32(l)))
if K!=0{l=l+1
G=K
H=J
I=n
goto h
}
o=J
p=n
d:q=0
L=p*9
N=5
r=base.I32_rotl(o+L,int32(7))*N
s=r^L+base.I32_rotl(r,int32(14))
t=s^r+base.I32_rotl(s,int32(26))
O=t^s+base.I32_rotl(t,N)
V=Fn15170(m,c,l2,l3,q,O^t+base.I32_rotl(O,int32(24)),g+12)
a=m.M
W= *_i32(a,uint32(g)+12)
if W==q{d=q
goto c
}
X= *_i32(a,uint32(V)+16)
d=X
c:m.G0=g+16
if d!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[155]))
e=m.T0[Y].(func(*base.Module,int32)int32)(m,8)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if e==0{goto i
}
*_i64(a,uint32(e))=0
aq= *_i64(a,uint32(l0))
*_i64(a,uint32(e))=aq
ad= *_i32(a,uint32(l1)+4)
ae=Fn15173(m,ad,l2,l3,e)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae<0{goto j
}
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+20)=l3
al= *(*int32)(unsafe.Add(a,_consts[246]))
am= *(*int32)(unsafe.Add(a,_consts[247]))
m.T0[am].(func(*base.Module,int32,int32,int32))(m,al,9732490,b+16)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
ao= *_i32(a,uint32(l1))
Fn37164(m,ao,l3,l2,23575)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
a:m.G0=b+32
return
e:base.Wasm_trap_unreachable()
for{}
f:i=l2+1
y=x
z=v
A=w
k:j=(A+y&255)*9
B=base.I32_rotl(j+z,int32(7))*5
C=int32(*_u8(a,uint32(i)))
if C!=0{i=i+1
y=C
z=B
A=j
goto k
}
D=B
E=j
goto g
b:return
i:aa= *(*int32)(unsafe.Add(a,_consts[248]))
ab= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[ab].(func(*base.Module,int32,int32,int32))(m,aa,9722303,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
goto a
j: *_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+4)=l3
ag= *(*int32)(unsafe.Add(a,_consts[248]))
ah= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[ah].(func(*base.Module,int32,int32,int32))(m,ag,9732576,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
aj= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[aj].(func(*base.Module,int32))(m,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto a
goto a
}
func Fn37308(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,s,h,b,t,u,v,i,w,c,x,j,d,k int32
var l,y,z,A,B,C,e,D,E,F,G,H,I int32
var n,o,f,g float64
p=m.G0
q=m.G4
if p-q<65536{goto g
}
r=m.G0
m.G0=r-32
if 2<=uint32(l1){goto h
}
h=1
if l1==h{goto i
}
j:i=Fn37335(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if i!=0{goto k
}
g=math.Float64frombits(uint64(0x7ff8000000000000))
d:F=Fn16173(m,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn16145(m,l0,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:I=m.G0
m.G0=I+32
return
g:base.Wasm_trap_unreachable()
for{}
h:Fn16139(m,l0,12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
c:D= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[D].(func(*base.Module,int32))(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=f
goto d
e:B= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=b
f=n
goto c
f:y= *_i32(a,uint32(d)+8)
z= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[z].(func(*base.Module,int32))(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
o=base.F64_convert_i32_u(int32(uint32(y)>>4)&31)
if k!=0{g=o
goto d
}
e=l
f=o
goto c
l:n=math.Float64frombits(uint64(0x7ff8000000000000))
c=Fn37328(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{e=b
f=n
goto c
}
j= *_i32(a,uint32(c))
if 15<uint32(j){goto e
}
if int32(1)<<(uint(j)%32)&49220==0{goto e
}
d=c
k=0
l=b
goto f
i:b=Fn16150(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+8)
if u!=0{goto m
}
if b!=0{goto l
}
goto j
m:Fn16139(m,l0,11)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
k:d=i
k=h
l=0
goto f
}
func Fn37312(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,s,h,b,t,u,v,i,w,c,x,y,d,j int32
var k,z,A,B,l,C,D,E,e,F,G,H,I,J,K int32
var n,o,f,g float64
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
if 2<=uint32(l1){goto g
}
h=1
if l1==h{goto h
}
i:i=Fn37335(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if i!=0{goto j
}
g=math.Float64frombits(uint64(0x7ff8000000000000))
d:H=Fn16173(m,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn16145(m,l0,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:K=m.G0
m.G0=K+32
return
f:base.Wasm_trap_unreachable()
for{}
g:Fn16139(m,l0,12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
c:F= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[F].(func(*base.Module,int32))(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g=f
goto d
k:D= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[D].(func(*base.Module,int32))(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=b
f=n
goto c
e:z= *_i32(a,uint32(d)+8)
A= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[A].(func(*base.Module,int32))(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l=1
C=base.I32_div_s(int32(uint32(z)>>4)&31-l,int32(7))
o=base.F64_convert_i32_u((C+l)&255)
if k!=0{g=o
goto d
}
e=j
f=o
goto c
l:n=math.Float64frombits(uint64(0x7ff8000000000000))
c=Fn37328(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{e=b
f=n
goto c
}
y= *_i32(a,uint32(c))
if y&-2!=14{goto k
}
d=c
j=b
k=0
goto e
h:b=Fn16150(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+8)
if u!=0{goto m
}
if b!=0{goto l
}
goto i
m:Fn16139(m,l0,11)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
j:d=i
j=0
k=h
goto e
}
func Fn37315(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,r,h,b,s,t,u,i,v,c,w,x,y,z int32
var d,j,k,A,B,C,e,D,E,F,G,H,I int32
var l,n,f,g float64
o=m.G0
p=m.G4
if o-p<65536{goto f
}
q=m.G0
m.G0=q-32
if 2<=uint32(l1){goto g
}
h=1
if l1==h{goto h
}
i:i=Fn37335(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i!=0{goto j
}
g=math.Float64frombits(uint64(0x7ff8000000000000))
d:F=Fn16173(m,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn16145(m,l0,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:I=m.G0
m.G0=I+32
return
f:base.Wasm_trap_unreachable()
for{}
g:Fn16139(m,l0,12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
c:D= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[D].(func(*base.Module,int32))(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=f
goto d
e:A= *_i32(a,uint32(d)+8)
B= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[B].(func(*base.Module,int32))(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n=base.F64_convert_i32_u(int32(uint32(A)>>9)&31)
if k!=0{g=n
goto d
}
e=j
f=n
goto c
k:l=math.Float64frombits(uint64(0x7ff8000000000000))
c=Fn37328(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{e=b
f=l
goto c
}
x= *_i32(a,uint32(c))
switch x-1{case 0,14:d=c
j=b
k=0
goto e
default:}
y= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[y].(func(*base.Module,int32))(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=b
f=l
goto c
h:b=Fn16150(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+8)
if t!=0{goto l
}
if b!=0{goto k
}
goto i
l:Fn16139(m,l0,11)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
j:d=i
j=0
k=h
goto e
}
func Fn37317(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,r,h,b,s,t,u,i,v,c,w,x,y,z int32
var d,j,k,A,B,C,e,D,E,F,G,H,I int32
var l,n,f,g float64
o=m.G0
p=m.G4
if o-p<65536{goto f
}
q=m.G0
m.G0=q-32
if 2<=uint32(l1){goto g
}
h=1
if l1==h{goto h
}
i:i=Fn37335(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i!=0{goto j
}
g=math.Float64frombits(uint64(0x7ff8000000000000))
d:F=Fn16173(m,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn16145(m,l0,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:I=m.G0
m.G0=I+32
return
f:base.Wasm_trap_unreachable()
for{}
g:Fn16139(m,l0,12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
c:D= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[D].(func(*base.Module,int32))(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=f
goto d
e:A= *_i32(a,uint32(d)+8)
B= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[B].(func(*base.Module,int32))(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n=base.F64_convert_i32_u(int32(uint32(A)>>14)&63)
if k!=0{g=n
goto d
}
e=j
f=n
goto c
k:l=math.Float64frombits(uint64(0x7ff8000000000000))
c=Fn37328(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{e=b
f=l
goto c
}
x= *_i32(a,uint32(c))
switch x-1{case 0,14:d=c
j=b
k=0
goto e
default:}
y= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[y].(func(*base.Module,int32))(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=b
f=l
goto c
h:b=Fn16150(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+8)
if t!=0{goto l
}
if b!=0{goto k
}
goto i
l:Fn16139(m,l0,11)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
j:d=i
j=0
k=h
goto e
}
func Fn37327(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,s,t,h,b,u,v,w,i,x,c,y,j,d,k int32
var l,n,z,A,B,C,e,D,E,F,G,H,I int32
var o,p,f,g float64
q=m.G0
r=m.G4
if q-r<65536{goto g
}
s=m.G0
m.G0=s-32
if 2<=uint32(l1){goto h
}
h=1
if l1==h{goto i
}
j:i=Fn37335(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if i!=0{goto k
}
g=math.Float64frombits(uint64(0x7ff8000000000000))
d:F=Fn16173(m,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn16145(m,l0,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:I=m.G0
m.G0=I+32
return
g:base.Wasm_trap_unreachable()
for{}
h:Fn16139(m,l0,12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
c:D= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[D].(func(*base.Module,int32))(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=f
goto d
e:B= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=b
f=o
goto c
f:n= *_i32(a,uint32(d)+4)
z= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[z].(func(*base.Module,int32))(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
p=base.F64_convert_i32_s(n-base.B2i32(n<=0))
if k!=0{g=p
goto d
}
e=l
f=p
goto c
l:o=math.Float64frombits(uint64(0x7ff8000000000000))
c=Fn37328(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if c==0{e=b
f=o
goto c
}
j= *_i32(a,uint32(c))
if 15<uint32(j){goto e
}
if int32(1)<<(uint(j)%32)&53504==0{goto e
}
d=c
k=0
l=b
goto f
i:b=Fn16150(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+8)
if v!=0{goto m
}
if b!=0{goto l
}
goto j
m:Fn16139(m,l0,11)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
k:d=i
k=h
l=0
goto f
}
func Fn37708(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,e int64
var h,s,c,t,i,f,n,u,v,o,p,q,j,b,d,r int32
var k,l int32
g=0
*_i64(a,uint32(l0)+40)=g
*_i64(a,uint32(l0)+32)=g
*_i64(a,uint32(l0)+24)=g
h=1
s=int32(*_u8(a,uint32(l0)+4))
if s==h{goto c
}
b=Fn38022(m,95808)
a=m.M
if b!=0{goto d
}
e: *_i32(a,uint32(l0)+16)=b
if b!=0{l=h
goto a
}
r=0
k= *_i32(a,uint32(l0))
if k!=0{goto f
}
g:l=r
a:return l
c:c=Fn38022(m,3808)
a=m.M
if c!=0{goto h
}
i: *_i32(a,uint32(l0)+20)=c
if c==0{goto j
}
f= *_i32(a,uint32(l0)+8)
n=0
*_i32(a,uint32(c)+2452)=n
*_i64(a,uint32(c)+608)=0
*_i32(a,uint32(c)+2432)=n
Fn14812(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto k
}
*_i32(a,uint32(c)+2480)=0
v= *_i32(a,uint32(c)+2432)
if v!=0{goto l
}
m:o= -131072
if f<o{j=o
goto b
}
p=22
if p<f{j=p
goto b
}
if f!=0{goto n
}
q=3
o:j=q
b: *_i32(a,uint32(c)+52)=j
l=h
goto a
h:base.MemoryFill(m,c,int32(0),int32(3808))
Fn14812(m,c)
a=m.M
t=m.ExcPending
if t==0{base.MemoryFill(m,c+8,int32(0),int32(180))
*_i32(a,uint32(c)+40)=1
*_i32(a,uint32(c)+52)=3
goto i
}
k:return 0
j:i= *_i32(a,uint32(l0))
if i!=0{goto p
}
q:return 0
p: *_i32(a,uint32(i)+4)=0
*_i32(a,uint32(i))=14
goto q
l: *_i32(a,uint32(c)+4)=1
goto m
n:q=f
goto o
d:d=0
*_i32(a,uint32(b)+uint32(_consts[250]))=d
*_i32(a,uint32(b)+uint32(_consts[251]))=d
*_i32(a,uint32(b)+uint32(_consts[252]))=d
e=0
*_i64(a,uint32(b)+uint32(_consts[253]))=e
*_i32(a,uint32(b)+uint32(_consts[254]))=d
*_i32(a,uint32(b)+uint32(_consts[255]))=d
*_i64(a,uint32(b)+uint32(_consts[256]))=e
*_i64(a,uint32(b)+uint32(_consts[257]))=e
*_i32(a,uint32(b)+uint32(_consts[258]))=d
*_i32(a,uint32(b)+uint32(_consts[259]))=d
*_i64(a,uint32(b)+uint32(_consts[260]))=e
*_i64(a,uint32(b)+uint32(_consts[261]))=e
*_i32(a,uint32(b)+uint32(_consts[262]))=d
*_i64(a,uint32(b)+uint32(_consts[263]))=1
*_i64(a,uint32(b)+uint32(_consts[264]))=e
*_i32(a,uint32(b)+uint32(_consts[265]))=134217729
*_i64(a,uint32(b)+uint32(_consts[266]))=e
*_i32(a,uint32(b)+uint32(_consts[267]))=d
goto e
f: *_i32(a,uint32(k)+4)=r
*_i32(a,uint32(k))=14
goto g
}
func Fn37735(m*base.Module,l0 int32)int32{a:=m.M
var U,V,b,W,n,o,p,X,c,j,q,Y,f,Z,r,s int32
var aa,ab,ac,t,u int32
var d,e,v,g,w,x,k,y,z,A,h,B,C,D,E,F int64
var G,ad,ae,H,af,ag,I,J,K,l,L,N,O,P,Q,R int64
var S,T,i int64
U=0
d=0
V=m.G0
b=V-112
m.G0=b
*_i64(a,uint32(b)+104)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_u16(a,uint32(b)+104)=uint16(U)
W= *(*int32)(unsafe.Add(a,_consts[268]))
*_i32(a,uint32(b)+80)=W
n= *_i32(a,uint32(l0)+8)
if 999999999<uint32(n){u=28
goto d
}
e= *_i64(a,uint32(l0))
if e<0{i=d
goto a
}
o=0
*_i32(a,uint32(b)+20)=o
p=b+20
X=m.G0
c=X-48
m.G0=c
*_i32(a,uint32(p))=o
if e|int64(-9223372036854775807-1)==0{goto b
}
if uint64(e)<2{goto c
}
j=16
q=c+j
Y=m.G0
f=Y-j
m.G0=f
Z=m.G0
r=Z-j
m.G0=r
v=3087900671
g=3671234140
e:if 4294967295<uint64(g){goto f
}
k=g
g:y= -4-k*-1266874889709551616
z=4000000000
A=base.I64_div_u_s(y,z)
h=A
B=y-A*z
h:if 4294967295<uint64(h){goto i
}
E=h
j:F=E+k<<32
*_i64(a,uint32(f))=F
G=9223372036
*_i64(a,uint32(f)+8)=G
s=16
m.G0=r+s
*_i64(a,uint32(q))=F
*_i64(a,uint32(q)+8)=G
m.G0=f+s
ad= *_i64(a,uint32(c)+24)
ae= *_i64(a,uint32(c)+16)
if base.B2i32(ad==0)&base.B2i32(uint64(ae)<uint64(e))!=0{goto b
}
c:H=0
Fn38032(m,c,1000000000,H,e,H)
a=m.M
af= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=af
ag= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ag
m.G0=c+48
I= -1
aa= *_i32(a,uint32(b)+20)
J=0
K= *_i64(a,uint32(b)+8)
l=J-K&1
if aa|base.B2i32(l^K!=J)!=0{i=I
goto a
}
if l<0{i=I
goto a
}
L= -1
N= *_i64(a,uint32(b))
O=N+base.I64_extend_i32_u(n)
P=0
Q=base.I64_extend_i32_u(base.B2i32(uint64(O)<uint64(N)))+l
R=P-Q&1
if R<P{goto k
}
S=O
l:if R^Q!=0{goto m
}
T=S
n:i=T
a: *_i64(a,uint32(b)+88)=i
ab=Fn37752(m,b- -64,b+24,1,b+60)
a=m.M
ac=int32(*_u16(a,uint32(b)+32))
if(ab|ac)&65535!=0{goto o
}
t=0
p:u=t
d:m.G0=b+112
return u
b: *_i32(a,uint32(p))=1
goto c
f:w=g-1
x=v+4000000000
if uint64(x)<4294967296{v=x
g=w
goto e
}
k=w
goto g
i:C=h-1
D=B+4000000000
if uint64(D)<4294967296{h=C
B=D
goto h
}
E=C
goto j
k:S=L
goto l
m:T=L
goto n
o:t=58
goto p
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
