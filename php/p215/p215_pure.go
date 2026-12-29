//go:build !arm64 && !amd64

package p215
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p214"
"unsafe"
)
func Fn259(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,w,b,n,x,o,y,g,z,A,p,q,B,r,s,t int32
var u,C,h,D,c,i,E,F,G,H,I,J,f,K,v,j int32
var L,N,O,P,Q,R,S,T,U,V,W,d,e,X,Y,Z int32
var aa,ab,ac,k,ad int32
_,_=I,V
l=0
w=m.G0
b=w-48
m.G0=b
n=1
x= *_i32(a,uint32(l0)+28)
if x!=n{goto f
}
g=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto g
}
p=1
q=Fn11520(m,g,p)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if q!=0{h=q
goto c
}
r=9
s=g
t=p
u=4
h:Fn11503(m,r,t,0,u,s)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d:m.G0=b+48
return
c:D= *_i32(a,uint32(h)+16)
c=0
*_i32(a,uint32(b)+44)=c
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=c
i=h+20
Fn394(m,i,D,b+44,b+40,b+36,b+32,b+28)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+28)
G= *_i32(a,uint32(F)+8)
if 0<G{goto i
}
v= *_i32(a,uint32(b)+36)
if v!=0{goto j
}
j= *_i32(a,uint32(b)+44)
if j==0{goto e
}
L= *_i32(a,uint32(b)+40)
if L==0{goto e
}
Fn387(m,j,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+40)
Fn387(m,O,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+44)
R= *_i32(a,uint32(b)+40)
S=Fn398(m,Q,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d=S
e=1
b:X= *_i32(a,uint32(b)+28)
Fn378(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+44)
Fn11415(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+40)
Fn11415(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if e==0{goto d
}
k= *_i32(a,uint32(l0)+16)
ad=1
*_u8(a,uint32(k-8))=uint8(ad)
*_i32(a,uint32(k-16))=d
*_i32(a,uint32(k-12))=2
goto d
f:o=1
Fn11502(m,o,o)
a=m.M
y=m.ExcPending
if y==0{r=n
s=l
t=l
u=0
goto h
}
a:return
g:A= *_i32(a,uint32(g))
h=A
goto c
i: *_i32(a,uint32(b))=i
H= *(*int32)(unsafe.Add(a,_consts[0]))
I=Fn11991(m,H,0,9520352,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f= *_i32(a,uint32(b)+36)
if f==0{d=f
e=c
goto b
}
Fn373(m,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=f
e=c
goto b
j:d=v
e=1
goto b
e: *_i32(a,uint32(b)+16)=i
U= *(*int32)(unsafe.Add(a,_consts[0]))
V=Fn11991(m,U,0,9520925,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=j
e=c
goto b
}
func Fn469(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,y,b,j,k,z,e,A,B,l,n,C,c,f,D,o int32
var E,F,p,q,r,s,t,u,v,G,H,I,J,K,L,g int32
var N,O,P,Q,R,d,S,T,U,V,W,X,Y,w,Z,aa int32
var ab,ac,ad int32
var x,ae,h int64
_,_,_=Q,T,W
i=0
y=m.G0
b=y-16
m.G0=b
*_i64(a,uint32(b))=2
j= *_i32(a,uint32(l0)+28)
if uint32(j-3)<=4294967293{goto i
}
e=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==6{goto j
}
l=1
n=Fn11520(m,e,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if n!=0{c=n
goto c
}
p=e
q=l
r=4
k:s=9
t=r
u=p
v=q
l:Fn11503(m,s,v,0,t,u)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b+16
return
m:V= *(*int32)(unsafe.Add(a,_consts[1]))
W=Fn11547(m,l1,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l1))
*_i32(a,uint32(Y-8))=d
*_i32(a,uint32(b)+12)=0
w=b+12
if w!=0{goto n
}
o:aa= *(*int32)(unsafe.Add(a,_consts[1]))
ab= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(b)+12)
Fn11638(m,aa,ab,9021539,2,d+588,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
d:S= *(*int32)(unsafe.Add(a,_consts[2]))
T=Fn11970(m,S,9145700,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
e:if d!=0{goto m
}
goto d
f:L= *_i32(a,uint32(c)+16)
g=Fn17258(m,c+20,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if g==0{goto d
}
O=Fn16576(m,g)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn17198(m,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=O
goto e
g:if 2<uint64(h){goto h
}
switch base.I32_wrap_i64(h)-1{case 0:goto h
case 1:goto f
default:}
*_i32(a,uint32(b)+12)=c+20
I= *_i32(a,uint32(c)+16)
J=Fn16351(m,0,b+12,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=J
goto e
p:ae= *_i64(a,uint32(b))
h=ae
goto g
i:k=1
Fn11502(m,k,2)
a=m.M
z=m.ExcPending
if z==0{s=k
t=0
u=i
v=i
goto l
}
a:return
c:if j==1{goto f
}
f=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D==4{goto q
}
o=2
E=Fn11526(m,f,b,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto p
}
p=f
q=o
r=0
goto k
j:B= *_i32(a,uint32(e))
c=B
goto c
q:x= *_i64(a,uint32(f))
*_i64(a,uint32(b))=x
h=x
goto g
h:Fn11511(m,2,9254441,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
n:Z= *_i32(a,uint32(d)+584)
*_i32(a,uint32(w))=Z
goto o
}
func Fn504(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,N,s,O,f,P,c,t,n,b,g,Q,u,R,o,p int32
var v,w,x,h,y,i,z,S,T,A,U,B,V,C,W,X int32
var Y,D,j,e,q,Z,E,r,aa,F,ab,G,ac,H,I,ad int32
var d,J,ae,k,af,ag,K,ah,ai,aj int32
var L int64
l=0
N= *_i32(a,uint32(l0)+28)
if N!=2{goto g
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==8{goto h
}
A=t
i:if A&255==6{goto j
}
B=Fn11520(m,c,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if B!=0{D=B
goto d
}
C= *(*int32)(unsafe.Add(a,_consts[3]))
if C==0{goto k
}
X= *_i32(a,uint32(C)+4)
Fn11503(m,5,1,X+20,0,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return
g:s=2
Fn11502(m,s,s)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
P=m.ExcPending
if P==0{return
}
a:return
b:q=Fn567(m,j,e,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if q==0{goto l
}
E=0
r=Fn577(m,l0- -64,1,E,E,2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if r!=0{goto m
}
L= -1
n:if e!=0{goto o
}
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=L
return
d:j=0
e=D
goto b
h:n= *_i32(a,uint32(c))
b= *(*int32)(unsafe.Add(a,_consts[3]))
if b==0{j=n
e=l
goto b
}
g= *_i32(a,uint32(n)+16)
if g==b{j=n
e=l
goto b
}
Q=int32(*_u8(a,uint32(b)+16))
if Q&1!=0{goto p
}
x=g
q:h= *_i32(a,uint32(x)+8)
y=base.B2i32(h==b)
if h==b{i=y
goto c
}
if h!=0{x=h
goto q
}
i=y
c:z=i
r:if z!=0{goto s
}
T=int32(*_u8(a,uint32(l0)+56))
A=T
goto i
p:u= *_i32(a,uint32(g)+312)
if u==0{goto t
}
R= *_i32(a,uint32(g)+328)
o=R
p=u-1
u:v= *_i32(a,uint32(o))
w=base.B2i32(v==b)
if v==b{i=w
goto c
}
if p!=0{o=o+4
p=p-1
goto u
}
i=w
goto c
t:z=0
goto r
s:S= *_i32(a,uint32(c))
j=S
e=l
goto b
j:U= *_i32(a,uint32(c))
D=U
goto d
k:Fn11503(m,9,1,0,34,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return
l: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))= -1
return
m:F=Fn19953(m,q,r)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if 0<=F{goto f
}
G=Fn17917(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if G==0{goto f
}
H= *(*int32)(unsafe.Add(a,_consts[4]))
if H==0{goto v
}
d=H
w:J=G
x:ae= *_i32(a,uint32(d)+64)
k=base.I32_rem_s(ae+1,int32(16))
*_i32(a,uint32(d)+64)=k
af= *_i32(a,uint32(d)+68)
if af==k{goto y
}
z: *_i32(a,uint32(d+k<<2))=J
K=Fn17917(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if K!=0{J=K
goto x
}
f:Fn18570(m,r)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
L=base.I64_extend_i32_s(F)
goto n
v:I=Fn11492(m,1,72)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[4]))=I
d=I
goto w
y:ag=base.I32_rem_s(base.I32_extend8_s(k+1),int32(16))
*_i32(a,uint32(d)+68)=ag
goto z
o:Fn20024(m,q)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto e
goto e
}
func Fn624(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,f,o,g,p,q,j,r,s,t,u,v,k,w,x int32
var l,y,n,h,z,i,A,c,B,C,D,e int32
var E,F,G,H,I,J int64
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(b)+60)=0
f= *_i32(a,uint32(l3<<2)+uint32(_consts[5]))
if l4!=0{goto d
}
g=0
p=Fn11607(m,l2,g,g,g,d+-24,d+-4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto e
}
v= *_i32(a,uint32(l1)+96)
if v==0{goto f
}
g:x= *_i32(a,uint32(b)+40)
if x==28090144{goto h
}
i:h= *_i32(a,uint32(b)+52)
if h!=0{goto j
}
k:i= *_i32(a,uint32(b)+56)
if i!=0{goto l
}
m:c= *_i32(a,uint32(l1)+96)
switch l3-1{case 0:goto n
case 1:goto o
default:}
B= *_i32(a,uint32(b)+56)
*_i32(a,uint32(c)+20)=B
E= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+12)=E
F= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+4)=F
c:e=0
b:m.G0=b- -64
return e
d: *_i32(a,uint32(b))=f
Fn11193(m,l0,0,2,1,41,8570170,b)
a=m.M
o=m.ExcPending
if o==0{e= -1
goto b
}
a:return 0
e:j= *_i32(a,uint32(b)+60)
if j!=0{goto p
}
*_i32(a,uint32(b)+16)=f
Fn13878(m,8812292,d+-48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e= -1
goto b
p: *_i32(a,uint32(b)+36)=j
*_i32(a,uint32(b)+32)=f
Fn13878(m,8633854,d+-32)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+60)
Fn11415(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e= -1
goto b
f:k=Fn11470(m,1,64)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(k))=1
*_i32(a,uint32(l1)+96)=k
goto g
h:l=Fn11446(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
n= *_i32(a,uint32(b)+40)
base.MemoryCopy(m,l,n,int32(156))
*_i32(a,uint32(n)+8)=0
*_i32(a,uint32(b)+40)=l
goto i
j:z= *_i32(a,uint32(h))
*_i32(a,uint32(h))=z+1
goto k
l:A= *_i32(a,uint32(i))
*_i32(a,uint32(i))=A+1
goto m
o:D= *_i32(a,uint32(b)+56)
*_i32(a,uint32(c)+60)=D
I= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+52)=I
J= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+44)=J
goto c
n:C= *_i32(a,uint32(b)+56)
*_i32(a,uint32(c)+40)=C
G= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+32)=G
H= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+24)=H
goto c
}
func Fn1075(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var w,b,g,x,h,y,i,j,z,A,e,B,C,D,E,k int32
var l,n,o,p,q,r,F,s,G,H,I,J,t,u,f,c int32
var d,K,v,L,N,O,P,Q int32
var R,S int64
w=m.G0
b=w-16
m.G0=b
g=1
x= *_i32(a,uint32(l0)+28)
if x!=g{goto d
}
j=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==9{goto e
}
f:k= *(*int32)(unsafe.Add(a,_consts[6]))
if k!=0{goto g
}
l=14
h:if k!=0{goto i
}
n=9
j:o=l
p=j
q=n
r=1
k:Fn11503(m,q,r,0,o,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+16
return
c:s= *_i32(a,uint32(e)+20)
G= *_i32(a,uint32(s))
if G!=10391488{goto l
}
I= *_i32(a,uint32(s)+4)
J= *_i32(a,uint32(I))
t= *_i32(a,uint32(J)+uint32(_consts[7]))
u=t&(t>>31)
*_i32(a,uint32(b+12))=u
f= *_i32(a,uint32(24050512-u<<2))
switch l2-1{case 0:goto m
case 1:goto n
default:}
*_i32(a,uint32(l1)+8)=4
R=int64(*_i32(a,uint32(b)+12))
*_i64(a,uint32(l1))=R
goto b
d:h=1
Fn11502(m,h,h)
a=m.M
y=m.ExcPending
if y==0{i=0
o=i
p=0
q=g
r=i
goto k
}
a:return
e:A= *(*int32)(unsafe.Add(a,_consts[8]))
e= *_i32(a,uint32(j))
B= *_i32(a,uint32(e)+16)
if A==B{goto c
}
C= *(*int32)(unsafe.Add(a,_consts[9]))
D= *_i32(a,uint32(e)+16)
if C==D{goto c
}
Fn11510(m,1,8987137,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto f
g:l=0
goto h
i:n=1
goto j
l:Fn11510(m,1,8783544,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
n:N=Fn13254(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=N
S=int64(*_i32(a,uint32(b)+12))
Fn11550(m,l1,8699358,5,S)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn11555(m,l1,8635788,6,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
m:c=Fn37997(m,f)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
v=d+20
if c!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
L=0
*_u8(a,uint32(c+v))=uint8(L)
goto b
o:base.MemoryCopy(m,v,f,c)
goto p
}
func Fn1170(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,p,b,q,g,r,c,d,s,j,t,e,f,u,k,v int32
var l,w,x,y,z,A,B,C,h,D,E,F,n int32
var o int64
i=0
p=m.G0
b=p-96
m.G0=b
q= *_i32(a,uint32(l0)+140)
if q==i{goto c
}
g=1
r= *_i32(a,uint32(l0)+504)
*_i32(a,uint32(l0)+504)=r+g
*_i32(a,uint32(b)+24)=776
*_i32(a,uint32(b)+16)=l0+504
c=Fn37997(m,l1)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if c!=0{goto d
}
e:t=0
*_u8(a,uint32(c+j))=uint8(t)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=d
e=Fn37997(m,l2)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
k=f+20
if e!=0{goto f
}
g:v=0
*_u8(a,uint32(k+e))=uint8(v)
l=4
*_i32(a,uint32(b)+88)=l
*_i64(a,uint32(b)+80)=base.I64_extend_i32_s(l4)
*_i32(a,uint32(b)+72)=l
*_i64(a,uint32(b)+64)=base.I64_extend_i32_s(l3)
*_i32(a,uint32(b)+56)=262
*_i32(a,uint32(b)+48)=f
Fn1191(m,l0,l0+140,b,5,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*_u8(a,uint32(b)+8))
if x==0{h=g
goto b
}
Fn1136(m,l0,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(b)+8))
if z==4{goto h
}
Fn13803(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn13878(m,9184893,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h=g
b:Fn13803(m,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn13803(m,b+32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn13803(m,b+48)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
n=h
i:m.G0=b+96
return n
c:n=i
goto i
a:return 0
d:base.MemoryCopy(m,j,l1,c)
goto e
f:base.MemoryCopy(m,k,l2,e)
goto g
h:o= *_i64(a,uint32(b))
if uint64(o)<=1{goto j
}
Fn13880(m,9184893,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h=g
goto b
j:h=base.I32_wrap_i64(o)
goto b
}
func Fn1366(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,e,b,x,y,z,A,n,o,p,B,C,D,E,q,r int32
var F,G,H,d,I,s,J,f,K,L,c,N,O,P,Q,t int32
var i,R,u,j,S,T,l,U,V,v,W,X,g,Y,Z,k int32
var h,aa int32
w=0
e=m.G0
b=e+ -64
m.G0=b
x= *_i32(a,uint32(l0)+28)
*_u8(a,uint32(b)+59)=uint8(w)
y= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(b)+36)=y
*_i32(a,uint32(b)+40)=e+ -5
*_i32(a,uint32(b)+32)=e+ -4
z=Fn11538(m,x,9136265,e+-32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto b
}
n= *_i32(a,uint32(l0)+16)
o=n-16
p= *_i32(a,uint32(o))
if p==0{goto g
}
E= *_i32(a,uint32(b)+60)
q= *_i32(a,uint32(E))
r= *_i32(a,uint32(q-16))
if r==0{goto h
}
d= *_i32(a,uint32(r))
I= *_i32(a,uint32(d)+4)
switch I-9{case 0,4:goto i
default:}
f= *_i32(a,uint32(p))
K= *_i32(a,uint32(d)+32)
if f==K{goto j
}
L=int32(*_u8(a,uint32(b)+59))
c=Fn1765(m,0,d,f,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if c==0{goto k
}
O= *_i32(a,uint32(c)+4)
if O!=2{h=c
goto c
}
P= *_i32(a,uint32(d)+36)
if P==0{h=c
goto c
}
Q= *_i32(a,uint32(c)+36)
if Q!=0{h=c
goto c
}
if f==0{goto e
}
t= *_i32(a,uint32(f)+12)
if t==0{goto e
}
i=t
l:R= *_i32(a,uint32(i)+4)
if R==1{goto m
}
u= *_i32(a,uint32(i)+24)
if u!=0{i=u
goto l
}
e:j=0
n:S= *_i32(a,uint32(d)+36)
T= *_i32(a,uint32(S)+8)
l=Fn15434(m,j,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if l!=0{goto o
}
f:v= *_i32(a,uint32(d)+36)
W= *_i32(a,uint32(v)+8)
X= *_i32(a,uint32(v)+12)
g=Fn1781(m,j,W,e+-12,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if j!=0{k=g
goto d
}
if g==0{k=g
goto d
}
Fn414(m,f,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
k=g
d: *_i32(a,uint32(c)+36)=k
h=c
c:Fn1735(m,h,l1,o)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b:m.G0=b- -64
return
a:return
g:B= *_i32(a,uint32(n)+16)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(b))=C
Fn13876(m,0,9202913,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
h:F= *_i32(a,uint32(q)+16)
G= *_i32(a,uint32(F)+4)
*_i32(a,uint32(b)+16)=G
Fn13876(m,0,9202913,e+-48)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
i:s=0
Fn10898(m,s,2,9033272,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j:h=d
goto c
k: *_i32(a,uint32(l1)+8)=2
goto b
m:j=i
goto n
o:V= *_i32(a,uint32(l)+12)
if V!=0{k=l
goto d
}
goto f
goto f
}
func Fn1554(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,e,D,f,k,E,F,l,n,s,G,t,u,v,o int32
var p,H,q,w,h,c,r,I,J,K,L,x,N,O,P,Q int32
var R,S,T,U,V,y,W,X,Y,Z,aa,ab,ac,ad,z,A int32
var ae,af,ag,ah,ai,aj,ak,al,B,am,an,ao,ap,aq,ar,as int32
var at,C,au,av,aw,ax,ay,az,aA,aB,i,d int32
var j int64
if l2!=0{goto g
}
g=9357787
h:b=l1
e=l1
f:D=m.G0
f=D-32
m.G0=f
k=int32(*_u8(a,uint32(g)))
if k!=0{goto i
}
j:F=Fn37989(m,e,base.I32_extend8_s(k))
a=m.M
h=F
e:m.G0=f+32
c=h-e+e
r=int32(*_u8(a,uint32(c)))
switch r-34{case 0:goto k
case 1,2,3,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,27:i=b
goto c
case 4:goto l
case 26:goto m
case 28:goto n
default:}
if r==194{goto o
}
if r!=0{i=b
goto c
}
I= *_i32(a,uint32(l0)+8)
J= *_i32(a,uint32(l0)+4)
K=m.T0[J].(func(*base.Module,int32,int32,int32)int32)(m,I,b,c-b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return K
g:g=9582959
goto h
p:return d
b:goto p
c:b=i
e=c+1
goto f
d:i=c+1
goto c
n:C= -1
au= *_i32(a,uint32(l0)+8)
av= *_i32(a,uint32(l0)+4)
aw=m.T0[av].(func(*base.Module,int32,int32,int32)int32)(m,au,b,c-b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{d=C
goto b
}
ay= *_i32(a,uint32(l0)+8)
az= *_i32(a,uint32(l0)+4)
aA=m.T0[az].(func(*base.Module,int32,int32,int32)int32)(m,ay,9359065,4)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{d=C
goto b
}
goto d
m:B= -1
am= *_i32(a,uint32(l0)+8)
an= *_i32(a,uint32(l0)+4)
ao=m.T0[an].(func(*base.Module,int32,int32,int32)int32)(m,am,b,c-b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{d=B
goto b
}
aq= *_i32(a,uint32(l0)+8)
ar= *_i32(a,uint32(l0)+4)
as=m.T0[ar].(func(*base.Module,int32,int32,int32)int32)(m,aq,9359060,4)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto d
}
d=B
goto b
k:A= -1
ae= *_i32(a,uint32(l0)+8)
af= *_i32(a,uint32(l0)+4)
ag=m.T0[af].(func(*base.Module,int32,int32,int32)int32)(m,ae,b,c-b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{d=A
goto b
}
ai= *_i32(a,uint32(l0)+8)
aj= *_i32(a,uint32(l0)+4)
ak=m.T0[aj].(func(*base.Module,int32,int32,int32)int32)(m,ai,9359053,6)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{d=A
goto b
}
goto d
o:V=int32(*_u8(a,uint32(c)+1))
if V!=160{i=b
goto c
}
y= -1
W= *_i32(a,uint32(l0)+8)
X= *_i32(a,uint32(l0)+4)
Y=m.T0[X].(func(*base.Module,int32,int32,int32)int32)(m,W,b,c-b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{d=y
goto b
}
aa= *_i32(a,uint32(l0)+8)
ab= *_i32(a,uint32(l0)+4)
ac=m.T0[ab].(func(*base.Module,int32,int32,int32)int32)(m,aa,9359122,6)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{d=y
goto b
}
z=c+2
b=z
e=z
goto f
l:x= -1
N= *_i32(a,uint32(l0)+8)
O= *_i32(a,uint32(l0)+4)
P=m.T0[O].(func(*base.Module,int32,int32,int32)int32)(m,N,b,c-b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{d=x
goto b
}
R= *_i32(a,uint32(l0)+8)
S= *_i32(a,uint32(l0)+4)
T=m.T0[S].(func(*base.Module,int32,int32,int32)int32)(m,R,9359271,5)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{d=x
goto b
}
goto d
q:j=0
*_i64(a,uint32(f)+24)=j
*_i64(a,uint32(f)+16)=j
*_i64(a,uint32(f)+8)=j
*_i64(a,uint32(f))=j
l=g+1
n=k
r:s=f+int32(uint32(n)>>3)&28
G= *_i32(a,uint32(s))
t=1
*_i32(a,uint32(s))=int32(int64(G)|int64(t<<(uint(n)%32)))
u=int32(*_u8(a,uint32(l)))
if u!=0{l=l+t
n=u
goto r
}
v=int32(*_u8(a,uint32(e)))
if v==0{h=e
goto e
}
o=e
p=v
s:H= *_i32(a,uint32(f+int32(uint32(p)>>3)&28))
if int32(uint32(H)>>(uint(p)%32))&1!=0{h=o
goto e
}
q=o+1
w=int32(*_u8(a,uint32(q)))
if w!=0{o=q
p=w
goto s
}
h=q
goto e
i:E=int32(*_u8(a,uint32(g)+1))
if E!=0{goto q
}
goto j
a:return 0
}
func Fn1578(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,X,c,z,p,q,d,g,A,r,Y,Z,h,aa,s,B int32
var C,D,e,b,ab,E,ac,t,ad,F,u,G,i,j,H,ae int32
var af,I,v,J,w,k,x,ag,K,ah,ai,aj,ak,L,al,am int32
var N,an,O,l,P,Q,R,S,T,U,f,n,ao,ap,aq,V int32
var W,ar,as,y,at int64
_,_,_=ai,ao,ar
o=0
X=m.G0
c=X-16
m.G0=c
z= *_i32(a,uint32(l1)+48)
if z==o{goto b
}
p=l0+8
q= *_i32(a,uint32(l1)+44)
d=z
g=o
A=o
g:r= *_i32(a,uint32(d))
*_i32(a,uint32(l1)+48)=r
*_i32(a,uint32(d))=0
Y= *_i32(a,uint32(l1)+32)
Fn414(m,Y,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
h=Fn1577(m,l0,l1,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
s= *_i32(a,uint32(d)+8)
if s==0{goto h
}
B=Fn37997(m,s)
a=m.M
C=0
if C<B{goto i
}
D=C
j:e=D
k:b=Fn11462(m,(e+28)&-8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
E=b+20
if e!=0{goto l
}
m:ac=0
*_u8(a,uint32(e+E))=uint8(ac)
W= *_i64(a,uint32(b)+8)
if W==0{goto n
}
y=W
o:t= *_i32(a,uint32(p)+16)
ad= *_i32(a,uint32(p)+12)
F= *_i32(a,uint32(t+(ad|base.I32_wrap_i64(y))<<2))
if F== -1{goto p
}
u=F+t
G= *_i32(a,uint32(u)+24)
if G==b{w=u
goto d
}
i=u
j=G
q:at= *_i64(a,uint32(i)+16)
if at!=y{goto c
}
if j==0{goto c
}
H= *_i32(a,uint32(j)+16)
ae= *_i32(a,uint32(b)+16)
if H!=ae{goto c
}
af=Fn37983(m,j+20,b+20,H)
a=m.M
if af==0{w=i
goto d
}
c:I= *_i32(a,uint32(i)+12)
if I== -1{goto r
}
v=I+t
J= *_i32(a,uint32(v)+24)
if J!=b{i=v
j=J
goto q
}
w=v
d:k=w
e:if k==0{goto s
}
ak= *_i32(a,uint32(k))
L=ak
t:al=int32(*_u8(a,uint32(b)+4))
if al&64!=0{goto f
}
am= *_i32(a,uint32(b))
N=am-1
*_i32(a,uint32(b))=N
if N!=0{goto f
}
Fn11415(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f:if g!=0{goto u
}
O=h
v:l= *_i32(a,uint32(d)+12)
if l==0{goto w
}
if l==0{goto x
}
P=Fn37997(m,l)
a=m.M
Q=0
if Q<P{goto y
}
R=Q
z:S=R
A:T=l
U=S
B:if h!=0{goto C
}
f=g
D:if h!=0{goto E
}
n=A
F: *_i32(a,uint32(c)+8)=12
*_i32(a,uint32(c))=d
ao=Fn13291(m,L,T,U,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if r!=0{d=r
g=f
A=n
goto g
}
if f==0{goto b
}
if q==0{goto b
}
aq= *_i32(a,uint32(f)+28)
V=0
*_i32(a,uint32(aq)+24)=V
*_i32(a,uint32(f)+28)=V
*_i32(a,uint32(l1)+44)=f
*_i32(a,uint32(n)+24)=q
*_i32(a,uint32(q)+28)=n
b:m.G0=c+16
return
a:return
h:e=0
goto k
i:D=B
goto j
l:base.MemoryCopy(m,E,s,e)
goto m
n:ar=Fn13772(m,b)
a=m.M
as= *_i64(a,uint32(b)+8)
y=as
goto o
p:k=0
goto e
r:k=0
goto e
s:x=Fn11440(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
K=0
Fn13253(m,x,K,844,K)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=x
ai=Fn13285(m,p,b,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
L=x
goto t
u:O=g
goto v
w:T=9844351
U=0
goto B
x:S=0
goto A
y:R=P
goto z
C:f=O
goto D
E:n=h
goto F
}
func Fn1752(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var P,Q,R,w,i,j,x,y,S,d,z,A,c,o,k,T int32
var p,q,f,B,r,C,D,E,s,U,F,G,H,V,e,W int32
var l,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,g int32
var I,t,J,u,n,K,ak,L,al,h,am int64
var b,N,v,O float64
P=m.G0
Q=m.G4
if P-Q<65536{goto h
}
R=m.G0
w=16
i=R-w
m.G0=i
j=l0-w
x=int32(*_u8(a,uint32(l1)+8))
if x==10{goto i
}
d=l1
z=x
j:switch z&255-4{case 0:goto k
case 1:goto l
case 2:goto m
default:}
ah= *_i32(a,uint32(l0)+16)
ai= *_i32(a,uint32(ah)+4)
Fn13877(m,ai,d,3)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d:g=0
c:m.G0=i+16
return g
h:base.Wasm_trap_unreachable()
for{}
l:b= *_f64(a,uint32(d))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto n
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto o
}
h=base.I64_trunc_sat_f64_s(b)
g:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{goto e
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto e
}
if base.F64_eq(b,base.F64_convert_i64_s(h))!=0{goto e
}
Fn13652(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
e:if h<0{goto d
}
am=Fn1564(m,j)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
g=base.B2i32(h<am)
goto c
k:L= *_i64(a,uint32(d))
if L<0{goto d
}
al=Fn1564(m,j)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
g=base.B2i32(L<al)
goto c
m:A= *_i32(a,uint32(j))
c= *_i32(a,uint32(d))
o=int32(*_i8(a,uint32(c)+20))
if 57<o{l=c
goto f
}
k= *_i32(a,uint32(c)+16)
if o<=47{goto p
}
q:p=c+20
q=i+8
f=0
B=int32(*_u8(a,uint32(p)))
r=base.B2i32(B==45)
C=p+r
I=int64(*_i8(a,uint32(C)))
if base.B2i32(1<uint32(k))&base.B2i32(I==48)!=0{e=f
goto b
}
if 19<k-r{e=f
goto b
}
t=I-48
*_i64(a,uint32(q))=t
if B==45{goto r
}
D=1
s:if k!=D{goto t
}
n=t
u:V=int32(*_u8(a,uint32(p)))
if V==45{goto v
}
if n<0{e=f
goto b
}
w:e=1
b:if e!=0{goto x
}
W= *_i32(a,uint32(d))
l=W
f:X= *_i32(a,uint32(A)+52)
Y= *_i32(a,uint32(X)+12)
Z=m.T0[Y].(func(*base.Module,int32,int32,int32)int32)(m,A,l,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
g=Z
goto c
i:y= *_i32(a,uint32(l1))
S=int32(*_u8(a,uint32(y)+16))
d=y+8
z=S
goto j
x:K= *_i64(a,uint32(i)+8)
if K<0{goto d
}
ak=Fn1564(m,j)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
g=base.B2i32(K<ak)
goto c
p:if o!=45{l=c
goto f
}
T=int32(*_u8(a,uint32(c)+21))
if uint32((T-58)&255)<246{l=c
goto f
}
goto q
r:D=2
goto s
t:E=r^ -1+k
J=t
s=C+1
y:U=int32(*_u8(a,uint32(s)))
F=U-48
if 9<uint32(F&255){e=f
goto b
}
u=J*10+base.I64_extend_i32_u(F)&255
*_i64(a,uint32(q))=u
G=1
H=E-G
if H!=0{E=H
J=u
s=s+G
goto y
}
n=u
goto u
v:if n-1<0{e=f
goto b
}
*_i64(a,uint32(q))=0-n
goto w
a:return 0
n:Fn13653(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
h=0
goto g
o:Fn13653(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
N=float64(1.8446744073709552e+19)
v=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),N)),b)
if base.F64_lt(v,float64(0))!=0{goto z
}
O=v
A:h=base.I64_trunc_sat_f64_u(O)
goto g
z:O=base.F64_add(v,N)
goto A
}
func Fn1825(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,U,u,V,f,W,v,w,X,x,g,Y,Z,b,h,aa int32
var y,z,ab,A,i,ac,ad,j,k,d,ae,af,B,C,ag,D int32
var ah,E,ai,aj,ak,F,al,G,am,H,an,ao,e,ap,o,aq int32
var I,p,J,l,n,K,ar,as,L,q,N,r,c,at,au,av int32
var aw,O,ax,P,Q,R,S,ay int32
var T,az,aA,s,aB int64
_=az
t=0
U= *_i32(a,uint32(l0)+28)
if U!=2{goto i
}
f=l0+48
W=int32(*_u8(a,uint32(l0)+56))
if W!=6{goto j
}
x= *_i32(a,uint32(f))
if x!=0{g=x
goto d
}
b=0
k:h=l0- -64
aa=int32(*_u8(a,uint32(l0)+72))
if aa!=6{goto l
}
A= *_i32(a,uint32(h))
if A!=0{i=A
goto e
}
d=0
m:ae= *_i32(a,uint32(b)+16)
if ae==0{goto n
}
B=b+20
C= *(*int32)(unsafe.Add(a,_consts[11]))
ag=Fn37992(m,B,C)
a=m.M
D=ag+B
ah=int32(*_u8(a,uint32(D)))
if ah!=0{goto o
}
E=0
p:if E!=0{goto q
}
aj= *_i32(a,uint32(d)+16)
if aj==0{goto r
}
F=d+20
al=Fn37992(m,F,C)
a=m.M
G=al+F
am=int32(*_u8(a,uint32(G)))
if am!=0{goto s
}
H=0
t:if H!=0{goto u
}
ao= *_i32(a,uint32(l0)+16)
e=ao-80
Fn1813(m,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
T= *_i64(a,uint32(b)+8)
if T==0{goto v
}
s=T
w:o= *_i32(a,uint32(e)+16)
aq= *_i32(a,uint32(e)+12)
I= *_i32(a,uint32(o+(aq|base.I32_wrap_i64(s))<<2))
if I== -1{goto x
}
p=I+o
J= *_i32(a,uint32(p)+24)
if J==b{r=p
goto f
}
l=p
n=J
y:aB= *_i64(a,uint32(l)+16)
if aB!=s{goto c
}
if n==0{goto c
}
K= *_i32(a,uint32(n)+16)
ar= *_i32(a,uint32(b)+16)
if K!=ar{goto c
}
as=Fn37983(m,n+20,b+20,K)
a=m.M
if as==0{r=l
goto f
}
c:L= *_i32(a,uint32(l)+12)
if L== -1{goto z
}
q=L+o
N= *_i32(a,uint32(q)+24)
if N!=b{l=q
n=N
goto y
}
r=q
f:c=r
g:if c==0{goto A
}
at=Fn13306(m,e,c,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto B
}
*_i32(a,uint32(c))=d
aw= *_i32(a,uint32(d)+4)
if aw&64!=0{goto C
}
O=262
D: *_i32(a,uint32(c)+8)=O
E:Fn1822(m,e)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
return
h:Fn11503(m,Q,S,0,P,R)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
return
i:u=2
Fn11502(m,u,u)
a=m.M
V=m.ExcPending
if V==0{P=0
Q=1
R=t
S=t
goto h
}
a:return
b:P=16
Q=9
R=j
S=k
goto h
d:Y= *_i32(a,uint32(g)+16)
Z=Fn37997(m,g+20)
a=m.M
if Y==Z{b=g
goto k
}
j=f
k=1
goto b
j:v=1
w=Fn11520(m,f,v)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if w==0{j=f
k=v
goto b
}
g=w
goto d
e:ac= *_i32(a,uint32(i)+16)
ad=Fn37997(m,i+20)
a=m.M
if ac==ad{d=i
goto m
}
j=h
k=2
goto b
l:y=2
z=Fn11520(m,h,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if z==0{j=h
k=y
goto b
}
i=z
goto e
n:Fn1427(m,12,8763780,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return
o:E=D
goto p
q:Fn1427(m,5,8993907,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return
r:Fn1427(m,12,8763780,1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
return
s:H=G
goto t
u:Fn1427(m,5,8993907,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
return
v:az=Fn13772(m,b)
a=m.M
aA= *_i64(a,uint32(b)+8)
s=aA
goto w
x:c=0
goto g
z:c=0
goto g
A: *_i32(a,uint32(l1)+8)=2
return
B:Fn13308(m,e,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto E
C:O=6
goto D
}
func Fn1907(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,c,f,o,h,p,j,w,x,y,z,A,q,B int32
var C,D,b,k,r,E,F,G,H,I,l,J,K,g,L,N int32
var O,P,s,Q,i,R,n,S,T,d,U,V,e,W int32
t=m.G0
u=m.G4
if t-u<65536{goto d
}
v=m.G0
m.G0=v-32
c= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(c))
o= *_i32(a,uint32(f)+16)
h= *_i32(a,uint32(f)+20)
if h==0{goto e
}
*_i32(a,uint32(c))=h
*_i32(a,uint32(l0))=1244
*_i32(a,uint32(h)+16)=o
e=h
a:W=m.G0
m.G0=W+32
return e
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(f)+12)
j= *_i32(a,uint32(p)+40)
if j==0{goto f
}
T= *_i32(a,uint32(l0)+4)
d=Fn3761(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
*_i32(a,uint32(d)+24)=f
*_i32(a,uint32(d)+16)=o
*_i32(a,uint32(d)+12)=j
*_i32(a,uint32(f)+20)=d
*_i32(a,uint32(c))=d
*_i32(a,uint32(l0))=1244
V= *_i32(a,uint32(j)+4)
*_i32(a,uint32(d)+8)=V
e=d
goto a
f: *_i32(a,uint32(l0))=1244
w= *_i32(a,uint32(c)+16)
x= *_i32(a,uint32(p)+48)
y= *_i32(a,uint32(x)+24)
z= *_i32(a,uint32(c)+12)
A= *_i32(a,uint32(c)+8)
q=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,w,y,z)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
*_i32(a,uint32(l0)+20)=q
C=int32(*_u8(a,uint32(l0)+16))
if C&4!=0{goto c
}
D= *_i32(a,uint32(c)+20)
if D!=0{goto c
}
if q!=0{goto c
}
b= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(b)+24)
r= *_i32(a,uint32(k)+12)
E= *_i32(a,uint32(r)+48)
F= *_i32(a,uint32(E)+12)
if F==0{goto g
}
*_i32(a,uint32(l0))=1244
l= *_i32(a,uint32(k)+28)
if l!=0{goto h
}
K= *_i32(a,uint32(l0)+4)
g=Fn3761(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(k)+28)=g
N= *_i32(a,uint32(b)+16)
*_i32(a,uint32(g)+16)=N
O= *_i32(a,uint32(r)+48)
P= *_i32(a,uint32(O)+12)
s= *_i32(a,uint32(P))
*_i32(a,uint32(g)+12)=s
Q= *_i32(a,uint32(s)+4)
*_i32(a,uint32(g)+8)=Q
i=g
i: *_i32(a,uint32(b))=i
*_i32(a,uint32(b)+24)=i
e=i
goto a
b:return 0
c:R= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(R)+20)
if n==0{goto j
}
*_i32(a,uint32(l0)+12)=n
S= *_i32(a,uint32(n))
e=S
goto a
g:G= *_i32(a,uint32(b)+20)
if G!=0{H= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0))=H
I= *_i32(a,uint32(b))
e=I
goto a
}
e=0
goto a
h:J= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l)+16)=J
i=l
goto i
j:e=0
goto a
}
func Fn1946(m*base.Module,l0 int32){a:=m.M
var r,s,t,I,J,u,i,e,v,f,j,K,L,w,N,x int32
var O,P,d,k,Q,R,y,S,l,z,A,T,n,g,o,B int32
var b,c,h,C,D,U,V,W,E,X,Y,F,p,q,G,H int32
var Z,aa,ab,ac int64
r=0
s= *_i32(a,uint32(l0)+16)
t=s<<2
if t!=0{goto b
}
c:J= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=J
u= *_i32(a,uint32(l0)+12)
if u==0{goto d
}
i=s-1
e= *_i32(a,uint32(l0))
v= *_i32(a,uint32(l0)+8)
if v==u{goto e
}
P=int32(*_u8(a,uint32(e)+8))
if P==0{goto f
}
d=e
k=r
g:Q= *_i32(a,uint32(l0)+4)
R= *_i32(a,uint32(d+12))
y=Q+R&i<<2
S= *_i32(a,uint32(y))
*_i32(a,uint32(d+28))=S
*_i32(a,uint32(y))=k
l=k+1
z= *_i32(a,uint32(l0)+8)
if uint32(z)<=uint32(l){goto a
}
A=d+32
T=int32(*_u8(a,uint32(d+40)))
if T!=0{d=A
k=l
goto g
}
n=A
g=l
o=z
h:B=g+1
if uint32(B)<uint32(o){goto i
}
H=g
j: *_i32(a,uint32(l0)+8)=H
a:return
b:I= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,I,int32(255),t)
goto c
d: *_i32(a,uint32(l0)+8)=0
return
e:f=e+28
j=0
k:K= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(f-16))
w=K+L&i<<2
N= *_i32(a,uint32(w))
*_i32(a,uint32(f))=N
*_i32(a,uint32(w))=j
x=j+1
O= *_i32(a,uint32(l0)+8)
if uint32(x)<uint32(O){f=f+32
j=x
goto k
}
goto a
f:n=e
g=r
o=v
goto h
i:b=n
c=n+32
h=g
C=o
D=B
l:U=int32(*_u8(a,uint32(c+8)))
if U!=0{goto m
}
F=b
p=h
q=C
n:G=D+1
if uint32(G)<uint32(q){b=F
c=c+32
h=p
C=q
D=G
goto l
}
H=p
goto j
m:Z= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=Z
aa= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=aa
ab= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=ab
ac= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ac
V= *_i32(a,uint32(l0)+4)
W= *_i32(a,uint32(b)+12)
E=V+W&i<<2
X= *_i32(a,uint32(E))
*_i32(a,uint32(b)+28)=X
*_i32(a,uint32(E))=h
Y= *_i32(a,uint32(l0)+8)
F=b+32
p=h+1
q=Y
goto n
}
func Fn2313(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int64
var f,g,h,i,j,k,l,n,o,p,q,r,d,s,c,t int32
var u,v,w,x,y,z,A,B,C,D,e,E,F,G int32
b= *_i64(a,uint32(l1)+24)
f=int32(*_u8(a,uint32(l1)))
if f&8!=0{goto d
}
if b!=0{goto e
}
f:E=int32(*_u8(a,uint32(l1)+9))
if E&64==0{goto c
}
g:F=int32(*_u16(a,uint32(l0)))
G=F^ -1
*_u16(a,uint32(l0))=uint16(G)
c:return 0
d:if b!=0{goto h
}
i:s=int32(*_u8(a,uint32(l1)+9))
if s&64!=0{goto g
}
goto c
h:g=int32(*_u8(a,uint32(l1)+9))
switch g&7-1{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
default:}
h=int32(*_u16(a,uint32(l0)))
d=h&base.I32_wrap_i64(b)
a: *_u16(a,uint32(l0))=uint16(d)
goto i
p:if b&65535==0{goto q
}
q=int32(*_u16(a,uint32(l0)))
r=base.I32_rem_u_s(q,base.I32_wrap_i64(b)&65535)
d=r
goto a
o:if b&65535==0{goto r
}
o=int32(*_u16(a,uint32(l0)))
p=base.I32_div_u_s(o,base.I32_wrap_i64(b)&65535)
d=p
goto a
n:n=int32(*_u16(a,uint32(l0)))
d=n*base.I32_wrap_i64(b)
goto a
m:l=int32(*_u16(a,uint32(l0)))
d=l-base.I32_wrap_i64(b)
goto a
l:k=int32(*_u16(a,uint32(l0)))
d=k+base.I32_wrap_i64(b)
goto a
k:j=int32(*_u16(a,uint32(l0)))
d=j^base.I32_wrap_i64(b)
goto a
j:i=int32(*_u16(a,uint32(l0)))
d=i|base.I32_wrap_i64(b)
goto a
r:return-1
q:return-1
e:c=base.I32_wrap_i64(b)
t=int32(*_u8(a,uint32(l1)+9))
switch t&7-1{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
case 5:goto x
case 6:goto y
default:}
u=int32(*_u16(a,uint32(l0)))
e=u&c
b: *_u16(a,uint32(l0))=uint16(e)
goto f
y:if c&65535==0{goto z
}
C=int32(*_i16(a,uint32(l0)))
D=base.I32_rem_s(C,base.I32_extend16_s(c))
e=D
goto b
x:if c&65535==0{goto A
}
A=int32(*_i16(a,uint32(l0)))
B=base.I32_div_s(A,base.I32_extend16_s(c))
e=B
goto b
w:z=int32(*_u16(a,uint32(l0)))
e=z*c
goto b
v:y=int32(*_u16(a,uint32(l0)))
e=y-c
goto b
u:x=int32(*_u16(a,uint32(l0)))
e=x+c
goto b
t:w=int32(*_u16(a,uint32(l0)))
e=w^c
goto b
s:v=int32(*_u16(a,uint32(l0)))
e=v|c
goto b
A:return-1
z:return-1
}
func Fn2367(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,j,k,l,c,d,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,e,O,P,f,Q,R,S int32
_,_,_,_,_,_,_,_,_,_,_,_=p,r,t,v,x,z,B,D,F,H,J,R
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
b=i-384
m.G0=b
base.MemoryFill(m,b+8,int32(0),int32(376))
j= *(*int32)(unsafe.Add(a,_consts[12]))
k=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,8724282,14,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=0
*_i32(a,uint32(b)+368)=c
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=k
d=Fn11597(m,b+8,c,536879136)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[13]))=d
*_i32(a,uint32(d)+292)=1553
o=27976012
base.MemoryCopy(m,o,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[14]))=1554
*(*int32)(unsafe.Add(a,_consts[15]))=8
*(*int32)(unsafe.Add(a,_consts[16]))=1555
*(*int32)(unsafe.Add(a,_consts[17]))=0
p=Fn11936(m,9271999,9,1,1,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn11936(m,9180298,8,1,1,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn11936(m,9168311,10,2,1,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn11936(m,9305823,9,2,1,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn11936(m,9298715,14,-1,1,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn11936(m,9323003,15,0,1,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn11936(m,9268142,12,1,1,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn11936(m,9208006,18,2,1,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn11936(m,9317504,10,0,1,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn11936(m,9318157,12,1,1,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn11936(m,9328434,12,2,1,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[18]))
N=Fn13251(m,L,8747439,9)
a=m.M
e= *_i32(a,uint32(N))
O= *(*int32)(unsafe.Add(a,_consts[19]))
P= *_i32(a,uint32(O)+328)
f=0
Q=int32(*_u8(a,uint32(e)))
R=Fn11708(m,e+32,P,f,base.B2i32(Q!=2),3,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
m.G0=b+384
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn2403(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,l,c,n,o,p,q,r,s,b,t,u,v,w,x,y int32
var z,A,B,f,g,h,i,C,D,E,j,k,d,F,G int32
_=u
e=0
l=m.G0
c=l-48
m.G0=c
n= *_i32(a,uint32(l0)+28)
o= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(c)+20)=o
*_i32(a,uint32(c)+16)=c+44
*_i32(a,uint32(c)+24)=c+40
*_i32(a,uint32(c)+28)=c+36
p=Fn11538(m,n,8603560,c+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto c
}
r= *_i32(a,uint32(c)+44)
s= *_i32(a,uint32(r))
b= *_i32(a,uint32(s-8))
if b==0{goto f
}
w= *_i32(a,uint32(c)+40)
x= *_i32(a,uint32(c)+36)
if b==0{d=e
goto b
}
y=Fn2415(m,b,9291406,4,w,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{d=e
goto b
}
*_i32(a,uint32(b)+144)=0
A=Fn2408(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{d=e
goto b
}
f=b+148
g:g=int32(*_u8(a,uint32(f)))
if 9<uint32((g-48)&255){goto d
}
h=int32(*_u8(a,uint32(b)+149))
if 9<uint32((h-48)&255){goto d
}
i=int32(*_u8(a,uint32(b)+150))
if 9<uint32((i-48)&255){goto d
}
C=int32(*_u8(a,uint32(b)+151))
if C==32{goto h
}
d:D=Fn2408(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto g
}
d=e
b:if d==0{goto i
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=c+48
return
a:return
f:t= *(*int32)(unsafe.Add(a,_consts[20]))
u=Fn11970(m,t,9048492,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
h:j=g*100+h*10+i-5328
*_i32(a,uint32(b)+144)=j
base.MemoryCopy(m,f,b+152,int32(4092))
k= *_i32(a,uint32(b)+uint32(_consts[21]))
if k!=0{goto j
}
k:d=base.B2i32(uint32(j-200)<100)
goto b
j: *_i32(a,uint32(b)+uint32(_consts[21]))=k-4
goto k
i:F=int32(*_u8(a,uint32(b)+148))
if F!=0{goto l
}
e: *_i32(a,uint32(l1)+8)=2
goto c
l: *_i32(a,uint32(c))=b+148
Fn10898(m,0,2,8635152,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto e
goto e
}
func Fn2445(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,F,p,G,d,H,e,c,I,J,f,K,q,L,i int32
var j,r,s,t,g,u,h,v,N,k,O,w,x,y,P,z int32
var Q,l,n,R,S,T,A,U,V,W,X,Y,o,Z,aa,ab int32
var B,ac int32
var C,ad,D int64
E=m.G0
b=E-16
m.G0=b
F= *_i32(a,uint32(l0)+28)
if F!=3{goto g
}
e=l0+48
c= *(*int32)(unsafe.Add(a,_consts[22]))
I=int32(*_u8(a,uint32(l0)+56))
if I==8{goto h
}
k=c
i:if k!=0{goto j
}
Fn11503(m,9,1,0,18,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=b+16
return
g:p=3
Fn11502(m,p,p)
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
e:if uint64(D-2147483648)<=18446744071562067968{goto k
}
Y= *_i32(a,uint32(e))
o= *_i32(a,uint32(Y-8))
*_i32(a,uint32(o)+uint32(_consts[23]))=1
*_i32(a,uint32(o)+uint32(_consts[24]))=0
Z= *_i32(a,uint32(b)+8)
aa=Fn2693(m,o,l,Z,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto l
}
B=0
Fn10898(m,B,2,8888831,B)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:ad= *_i64(a,uint32(b)+8)
D=ad
goto e
j:V= *_i32(a,uint32(k)+4)
Fn11503(m,3,1,V+20,0,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
c:w=int32(*_u8(a,uint32(l0)+72))
if w==3{l=1
goto f
}
if w!=2{goto n
}
l=0
f:n=l0+80
R=int32(*_u8(a,uint32(l0)+88))
if R==4{goto o
}
S=Fn11526(m,n,b+8,3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto m
}
A=0
Fn11503(m,9,3,A,A,n)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
h:if c==0{goto c
}
J= *_i32(a,uint32(e))
f= *_i32(a,uint32(J)+16)
if f==c{goto c
}
K=int32(*_u8(a,uint32(c)+16))
if K&1!=0{goto p
}
t=f
q:g= *_i32(a,uint32(t)+8)
u=base.B2i32(g==c)
if g==c{h=u
goto d
}
if g!=0{t=g
goto q
}
h=u
d:v=h
r:if v!=0{goto c
}
N= *(*int32)(unsafe.Add(a,_consts[22]))
k=N
goto i
p:q= *_i32(a,uint32(f)+312)
if q==0{goto s
}
L= *_i32(a,uint32(f)+328)
i=L
j=q-1
t:r= *_i32(a,uint32(i))
s=base.B2i32(r==c)
if r==c{h=s
goto d
}
if j!=0{i=i+4
j=j-1
goto t
}
h=s
goto d
s:v=0
goto r
n:x=l0- -64
y=Fn11523(m,x,2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if y!=2{l=base.B2i32(y!=0)
goto f
}
z=2
Fn11503(m,9,z,0,z,x)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
o:C= *_i64(a,uint32(n))
*_i64(a,uint32(b)+8)=C
D=C
goto e
k: *_i32(a,uint32(b))=2147483647
Fn11511(m,3,9101694,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
l: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn2816(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,aE,b,aF,F,aG,x,l,aH,aI,aJ,G,H,aK,I,J int32
var aL,aM,aN,K,c,aO,y,n,aP,aQ,aR,L,N,aS,O,P int32
var aT,aU,aV,Q,d,aW,z,o,aX,aY,aZ,R,S,a0,T,U int32
var a1,a2,a3,V,e,a4,j,k,W,a5,A,a6,X,a7,Y,Z int32
var a8,aa,a9,f,s,ab,ba,bb,bc,i,bd,be,p,bf,B,bg int32
var ac,t,C,bh,ad,bi,bj,ae,u,af,bk,q,r,ag,bl,D int32
var ah,ai,bm,aj,bn,ak,al,am,v,an,w,ao,ap,aq,ar,as int32
var at,g,h,au,av,aw,ax,ay,az,aA,aB,bo,bp,bq int32
var aC,aD,br,bs,bt,bu,bv,bw,bx,by,bz,bA int64
E=0
aE=m.G0
b=aE-48
m.G0=b
aF= *_i32(a,uint32(l0)+28)
if aF!=3{goto i
}
x=1
l=l0+48
aH=Fn2785(m,l,b+44,x,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{goto j
}
y=2
n=l0- -64
aP=Fn2785(m,n,b+40,y,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{goto k
}
z=3
o=l0+80
aX=Fn2785(m,o,b+36,z,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto l
}
aZ= *(*int32)(unsafe.Add(a,_consts[6]))
if aZ!=0{j=o
k=z
goto e
}
R=int32(*_u8(a,uint32(o)+8))
if R==10{goto m
}
T=o
U=R
n:switch U&255-2{case 0:goto o
case 1:goto p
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
case 16:goto B
case 17:goto C
default:V=8793884
}
D:e=V
b: *_i32(a,uint32(b))=e
Fn11510(m,3,8752155,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
j=o
k=z
e:W=0
Fn11503(m,1,k,W,W,j)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
f:m.G0=b+48
return
l:A= *_i32(a,uint32(b)+40)
a6= *_i32(a,uint32(A))
if a6==0{goto E
}
X=1
a7= *_i32(a,uint32(A)+8)
if a7==X{goto F
}
Y=X
G:Z=Y
H:if Z<0{goto I
}
aa= *_i32(a,uint32(b)+36)
aC=0
a9=m.G0
f=a9-32
m.G0=f
*_i64(a,uint32(f)+8)=3
s=base.I32_wrap_i64(aC)&268435455
*_i32(a,uint32(f)+20)=s
*_i32(a,uint32(f)+24)=s
*_u32(a,uint32(f)+28)=uint32(aC)
if s!=0{goto J
}
ab=base.B2i32(s!=0)
K: *_i32(a,uint32(f)+4)=ab
*_i32(a,uint32(f)+16)=f+20
ba=Fn31598(m,aa,f+4)
a=m.M
m.G0=f+32
if ba==0{goto L
}
i= *(*int32)(unsafe.Add(a,_consts[25]))
bd= *_i32(a,uint32(i)+24)
be= *_i32(a,uint32(i)+16)
p=Fn11462(m,(bd-int32(uint32(be^-1)>>30)&1)<<4- -64)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
aD=0
*_i64(a,uint32(p)+8)=aD
*_i64(a,uint32(p))=aD
B=p+16
Fn13598(m,B,i)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ac=0
*_i32(a,uint32(B)+24)=ac
t= *_i32(a,uint32(i)+24)
if t==ac{goto g
}
C=p+48
bh=int32(*_u8(a,uint32(i)+19))
if bh&2==0{goto h
}
ad= *_i32(a,uint32(i)+216)
if ad==0{goto h
}
bi= *(*int32)(unsafe.Add(a,_consts[26]))
bj= *_i32(a,uint32(bi+ad))
ae=bj
M:u= *_i32(a,uint32(ae))
af=u+t<<4
bk=int32(*_u8(a,uint32(i)))
if bk!=1{goto N
}
am=t&3
if am!=0{goto O
}
as=C
at=u
P:if uint32((t-1)&268435455)<3{goto g
}
g=as
h=at
Q:bt= *_i64(a,uint32(h)+8)
*_i64(a,uint32(g)+8)=bt
bu= *_i64(a,uint32(h))
*_i64(a,uint32(g))=bu
au=24
bv= *_i64(a,uint32(h+au))
*_i64(a,uint32(g+au))=bv
av=16
bw= *_i64(a,uint32(h+av))
*_i64(a,uint32(g+av))=bw
aw=40
bx= *_i64(a,uint32(h+aw))
*_i64(a,uint32(g+aw))=bx
ax=32
by= *_i64(a,uint32(h+ax))
*_i64(a,uint32(g+ax))=by
ay=48
bz= *_i64(a,uint32(h+ay))
*_i64(a,uint32(g+ay))=bz
az=56
bA= *_i64(a,uint32(h+az))
*_i64(a,uint32(g+az))=bA
aA= -64
aB=h-aA
if aB!=af{g=g-aA
h=aB
goto Q
}
g:Fn14160(m,p)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=B
bp= *_i32(a,uint32(b)+44)
Fn14187(m,p,bp,A,aa)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto f
i:F=3
Fn11502(m,F,F)
a=m.M
aG=m.ExcPending
if aG==0{j=E
k=E
goto e
}
a:return
j:aJ= *(*int32)(unsafe.Add(a,_consts[6]))
if aJ!=0{j=l
k=x
goto e
}
G=int32(*_u8(a,uint32(l)+8))
if G==10{goto R
}
I=l
J=G
S:switch J&255-2{case 0:goto T
case 1:goto U
case 2:goto V
case 3:goto W
case 4:goto X
case 5:goto Y
case 6:goto Z
case 7:goto aa
case 8,9,13,15:goto ab
case 10:goto ac
case 11:goto ad
case 12:goto ae
case 14:goto af
case 16:goto ag
case 17:goto ah
default:K=8793884
}
ai:c=K
c: *_i32(a,uint32(b)+32)=c
Fn11510(m,1,8752155,b+32)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
j=l
k=x
goto e
ag:K=8787396
goto ai
U:c=8879606
goto c
T:c=8905609
goto c
ab:base.Wasm_trap_unreachable()
for{}
ah:c=8524527
goto c
af:c=9023364
goto c
ae:c=9017202
goto c
Y:c=8423666
goto c
ad:c=8952703
goto c
ac:c=8952984
goto c
aa:c=8987399
goto c
X:c=8850815
goto c
W:c=8524692
goto c
V:c=8482294
goto c
Z:aL= *_i32(a,uint32(I))
aM= *_i32(a,uint32(aL)+16)
aN= *_i32(a,uint32(aM)+4)
c=aN+20
goto c
R:H= *_i32(a,uint32(l))
aK=int32(*_u8(a,uint32(H)+16))
I=H+8
J=aK
goto S
k:aR= *(*int32)(unsafe.Add(a,_consts[6]))
if aR!=0{j=n
k=y
goto e
}
L=int32(*_u8(a,uint32(n)+8))
if L==10{goto aj
}
O=n
P=L
ak:switch P&255-2{case 0:goto al
case 1:goto am
case 2:goto an
case 3:goto ao
case 4:goto ap
case 5:goto aq
case 6:goto ar
case 7:goto as
case 8,9,13,15:goto at
case 10:goto au
case 11:goto av
case 12:goto aw
case 14:goto ax
case 16:goto ay
case 17:goto az
default:Q=8793884
}
aA:d=Q
d: *_i32(a,uint32(b)+16)=d
Fn11510(m,2,8752155,b+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
j=n
k=y
goto e
ay:Q=8787396
goto aA
am:d=8879606
goto d
al:d=8905609
goto d
at:base.Wasm_trap_unreachable()
for{}
az:d=8524527
goto d
ax:d=9023364
goto d
aw:d=9017202
goto d
aq:d=8423666
goto d
av:d=8952703
goto d
au:d=8952984
goto d
as:d=8987399
goto d
ap:d=8850815
goto d
ao:d=8524692
goto d
an:d=8482294
goto d
ar:aT= *_i32(a,uint32(O))
aU= *_i32(a,uint32(aT)+16)
aV= *_i32(a,uint32(aU)+4)
d=aV+20
goto d
aj:N= *_i32(a,uint32(n))
aS=int32(*_u8(a,uint32(N)+16))
O=N+8
P=aS
goto ak
B:V=8787396
goto D
p:e=8879606
goto b
o:e=8905609
goto b
w:base.Wasm_trap_unreachable()
for{}
C:e=8524527
goto b
A:e=9023364
goto b
z:e=9017202
goto b
t:e=8423666
goto b
y:e=8952703
goto b
x:e=8952984
goto b
v:e=8987399
goto b
s:e=8850815
goto b
r:e=8524692
goto b
q:e=8482294
goto b
u:a1= *_i32(a,uint32(T))
a2= *_i32(a,uint32(a1)+16)
a3= *_i32(a,uint32(a2)+4)
e=a3+20
goto b
m:S= *_i32(a,uint32(o))
a0=int32(*_u8(a,uint32(S)+16))
T=S+8
U=a0
goto n
E:Z=0
goto H
F:Y= -1
goto G
I:Fn11511(m,2,9434711,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto f
J:ab=2
goto K
L:bb= *(*int32)(unsafe.Add(a,_consts[27]))
Fn11514(m,bb,3,8698476,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto f
h:ae=i+32
goto M
N:q=C
r=u
aB:ag=4
bl= *_i32(a,uint32(r+ag))
D= *_i32(a,uint32(r))
ah=8
ai= *_i32(a,uint32(r+ah))
*_i32(a,uint32(q+ah))=ai
*_i32(a,uint32(q+ag))=bl
*_i32(a,uint32(q))=D
if ai&65280!=0{goto aC
}
aD:aj=12
bn= *_i32(a,uint32(r+aj))
*_i32(a,uint32(q+aj))=bn
ak=16
al=r+ak
if al!=af{q=q+ak
r=al
goto aB
}
goto g
aC:bm= *_i32(a,uint32(D))
*_i32(a,uint32(D))=bm+1
goto aD
O:v=C
an=am
w=u
aE:br= *_i64(a,uint32(w)+8)
*_i64(a,uint32(v)+8)=br
bs= *_i64(a,uint32(w))
*_i64(a,uint32(v))=bs
ao=16
ap=v+ao
aq=w+ao
ar=an-1
if ar!=0{v=ap
an=ar
w=aq
goto aE
}
as=ap
at=aq
goto P
}
func Fn3027(m*base.Module,l0 int32)int32{a:=m.M
var ah,ai,aj,e,ak,al,b,am,h,an,u,i,o,ao,v,ap int32
var aq,w,j,x,ar,f,g,y,as,p,z,A,at,B,au,C int32
var D,E,k,F,l,G,H,I,J,K,L,c,d,N,O,P int32
var Q,R,S,T,U,V,av,aw,ax,ay,az,q,W,n,X,aA int32
var Y,Z,aa,aB,aC,r,aD,aE,aF,ab,aG,aH,aI,aJ,aK,ac int32
var s,aL,aM,ad,aN,aO,ae,aP,af,aQ,ag,aR int32
var t,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2 int64
_=ax
ah=m.G0
ai=m.G4
if ah-ai<65536{goto e
}
aj=m.G0
m.G0=aj-32
e= *_i32(a,uint32(l0)+16)
ak= *_i32(a,uint32(e)+24)
al= *_i32(a,uint32(e)+16)
b=Fn11462(m,(ak-int32(uint32(al^-1)>>30)&1)<<4+72)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
t=0
*_i64(a,uint32(b)+16)=t
*_i64(a,uint32(b)+8)=t
*_i64(a,uint32(b))=t
h=b+24
Fn13598(m,h,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
u=0
*_i32(a,uint32(h)+24)=u
i= *_i32(a,uint32(e)+24)
if i==u{goto c
}
o=b+56
ao=int32(*_u8(a,uint32(e)+19))
if ao&2==0{goto d
}
v= *_i32(a,uint32(e)+216)
if v==0{goto d
}
ap= *(*int32)(unsafe.Add(a,_consts[26]))
aq= *_i32(a,uint32(ap+v))
w=aq
f:j= *_i32(a,uint32(w))
x=j+i<<4
ar=int32(*_u8(a,uint32(e)))
if ar!=1{goto g
}
E=i&3
if E!=0{goto h
}
K=o
L=j
i:if uint32((i-1)&268435455)<3{goto c
}
c=K
d=L
j:aU= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aU
aV= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aV
N=24
aW= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=aW
O=16
aX= *_i64(a,uint32(d+O))
*_i64(a,uint32(c+O))=aX
P=40
aY= *_i64(a,uint32(d+P))
*_i64(a,uint32(c+P))=aY
Q=32
aZ= *_i64(a,uint32(d+Q))
*_i64(a,uint32(c+Q))=aZ
R=48
a0= *_i64(a,uint32(d+R))
*_i64(a,uint32(c+R))=a0
S=56
a1= *_i64(a,uint32(d+S))
*_i64(a,uint32(c+S))=a1
T= -64
U=d-T
if U!=x{c=c-T
d=U
goto j
}
c: *_i32(a,uint32(b)+44)=27981124
V=l0-20
av= *_i32(a,uint32(V))
if av==0{goto k
}
Fn13604(m,h,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
q= *_i32(a,uint32(l0-24))
*_i32(a,uint32(b))=q
a2= *_i64(a,uint32(l0-16))
*_i64(a,uint32(b)+8)=a2
W= *_i32(a,uint32(q)+40)
n= *_i32(a,uint32(q)+48)
if n!=0{goto l
}
aB=Fn11470(m,1,W)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
r=aB
m: *_i32(a,uint32(b)+4)=r
aD= *_i32(a,uint32(b))
aE= *_i32(a,uint32(aD)+4)
m.T0[aE].(func(*base.Module,int32,int32))(m,r,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
ab= *_i32(a,uint32(b))
aG= *_i32(a,uint32(V))
aH= *_i32(a,uint32(b)+4)
aI= *_i32(a,uint32(ab)+16)
aJ=m.T0[aI].(func(*base.Module,int32,int32,int32)int32)(m,ab,aG,aH)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
ac= *_i32(a,uint32(b))
if aJ!=0{goto n
}
aO= *_i32(a,uint32(ac)+36)
ae=Fn11470(m,1,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(b)+16)=ae
af= *_i32(a,uint32(l0-8))
if af==0{goto b
}
aQ= *_i32(a,uint32(b))
ag= *_i32(a,uint32(aQ)+36)
if ag==0{goto b
}
base.MemoryCopy(m,ae,af,ag)
b:aR=m.G0
m.G0=aR+32
return h
e:base.Wasm_trap_unreachable()
for{}
a:return 0
d:w=e+32
goto f
g:f=o
g=j
o:y=4
as= *_i32(a,uint32(g+y))
p= *_i32(a,uint32(g))
z=8
A= *_i32(a,uint32(g+z))
*_i32(a,uint32(f+z))=A
*_i32(a,uint32(f+y))=as
*_i32(a,uint32(f))=p
if A&65280!=0{goto p
}
q:B=12
au= *_i32(a,uint32(g+B))
*_i32(a,uint32(f+B))=au
C=16
D=g+C
if D!=x{f=f+C
g=D
goto o
}
goto c
p:at= *_i32(a,uint32(p))
*_i32(a,uint32(p))=at+1
goto q
h:k=o
F=E
l=j
r:aS= *_i64(a,uint32(l)+8)
*_i64(a,uint32(k)+8)=aS
aT= *_i64(a,uint32(l))
*_i64(a,uint32(k))=aT
G=16
H=k+G
I=l+G
J=F-1
if J!=0{k=H
F=J
l=I
goto r
}
K=H
L=I
goto i
k:aw= *(*int32)(unsafe.Add(a,_consts[20]))
ax=Fn11970(m,aw,8450147,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
l:X=Fn11470(m,1,n+W)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Y=1
Z=n-X&(n-Y)
aa=X+Z
*_u8(a,uint32(aa-Y))=uint8(Z)
r=aa
goto m
n:s= *_i32(a,uint32(b)+4)
aL= *_i32(a,uint32(ac)+48)
if aL!=0{goto s
}
ad=s
t:Fn11415(m,ad)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto b
s:aM=int32(*_u8(a,uint32(s-1)))
ad=s-aM
goto t
}
func Fn3058(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,F,h,G,H,s,t,I,o,u,v,J,p,i,K,w int32
var L,j,x,d,f,q,y,z,k,N,A,O,P,Q,l,R int32
var B,S,T,U,b,n,r,C,g,V,W,D,X,E,Y,Z int32
var aa,ab,ac,ad,ae,af,c int32
e=0
F=m.G0
h=F-16
m.G0=h
G=Fn11128(m,l1,h+12)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{c=e
goto b
}
s=46
t=Fn37989(m,l0,s)
a=m.M
I=int32(*_u8(a,uint32(t)))
if I==s{goto c
}
o=0
d:if o==0{c=e
goto b
}
u=46
v=Fn37989(m,o+1,u)
a=m.M
J=int32(*_u8(a,uint32(v)))
if J==u{goto e
}
p=0
f:if p==0{c=e
goto b
}
i=p+1
K=Fn37992(m,i,9490443)
a=m.M
w=K+i
L=int32(*_u8(a,uint32(w)))
if L!=0{goto g
}
j=0
h:if j==0{c=e
goto b
}
x=j+1
d=Fn37997(m,x)
a=m.M
f=j-i
if 63<uint32(f){c=e
goto b
}
if 63<uint32(d){c=e
goto b
}
q=1
y=f+q
z=d+q
if l2==0{goto i
}
l=Fn11413(m,156)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
B=Fn11413(m,z)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l)+12)=d
*_i32(a,uint32(l)+8)=B
T=Fn11413(m,y)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b=l
n=B
r=l+8
C=q
g=T
j: *_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=g
if d!=0{goto k
}
l:V=0
*_u8(a,uint32(d+n))=uint8(V)
if f!=0{goto m
}
n:W=0
*_u8(a,uint32(f+g))=uint8(W)
D=Fn14354(m,n,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b))=D
if D== -1{goto o
}
*_i32(a,uint32(b)+152)=0
*_i32(a,uint32(b)+4)=C
ad= *_i32(a,uint32(h)+12)
ae=Fn11127(m,21324728,b,l2,1,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c=ae
b:m.G0=h+16
return c
a:return 0
c:o=t
goto d
e:p=v
goto f
g:j=w
goto h
i:k=Fn11446(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
A=Fn11462(m,z)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(k)+12)=d
*_i32(a,uint32(k)+8)=A
P=Fn11462(m,y)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b=k
n=A
r=k+8
C=0
g=P
goto j
k:base.MemoryCopy(m,n,x,d)
goto l
m:base.MemoryCopy(m,g,i,f)
goto n
o:E= *_i32(a,uint32(b)+16)
if l2!=0{goto p
}
Fn11415(m,E)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(r))
Fn11415(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn11415(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c=0
goto b
p:Fn38023(m,E)
a=m.M
Y= *_i32(a,uint32(r))
Fn38023(m,Y)
a=m.M
Fn38023(m,b)
a=m.M
c=0
goto b
}
func Fn3116(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,u,g,i,v,p,j,w,k,b,x,q,h,y,l,z int32
var r,A,n,s,B,e,C,D,f,E,F,d,G,t,H,I int32
var c int32
o=0
u=m.G0
g=u-16
m.G0=g
i=int32(*_u16(a,uint32(l0)+4))
if i&1!=0{c=o
goto a
}
v= *_i32(a,uint32(l0)+8)
p=base.I32_extend16_s(i)
if p<0{goto e
}
j=p>>5
f:if 715827883<=j{goto g
}
if uint32(i)<=31{goto h
}
k=j*3
b=Fn11462(m,(k+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
q=b+20
h=int32(*_i16(a,uint32(l0)+4))
if h&17!=0{l=0
goto c
}
if h&2!=0{l=l0+6
goto c
}
y= *_i32(a,uint32(l0)+16)
l=y
c:z= *_i32(a,uint32(l0)+8)
if h<0{goto i
}
r=h>>5
j:Fn35786(m,q,k+1,g+12,l,r,-1,l1)
a=m.M
A= *_i32(a,uint32(l1))
if 0<A{goto k
}
e= *_i32(a,uint32(g)+12)
C=int32(*_u8(a,uint32(b)+4))
if C&64!=0{goto d
}
D= *_i32(a,uint32(b))
if D!=1{goto d
}
f=Fn11467(m,b,1,e,24)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f)+16)=e
F= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=F& -513
c=f
a:m.G0=g+16
return c
e:j=v
goto f
g: *_i32(a,uint32(l1))=15
c=o
goto a
h:w= *(*int32)(unsafe.Add(a,_consts[28]))
c=w
goto a
b:return 0
i:r=z
goto j
k:n=0
s= *_i32(a,uint32(b)+4)
if s&64!=0{c=n
goto a
}
if s&128!=0{goto l
}
Fn11415(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
c=n
goto a
l:Fn38023(m,b)
a=m.M
c=n
goto a
d:d=Fn11462(m,(e+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
*_i32(a,uint32(d)+16)=e
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
t=e+1
if t!=0{goto m
}
n:H=int32(*_u8(a,uint32(b)+4))
if H&64!=0{c=d
goto a
}
I= *_i32(a,uint32(b))
*_i32(a,uint32(b))=I-1
c=d
goto a
m:base.MemoryCopy(m,d+20,q,t)
goto n
}
func Fn3455(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,A,b,B,k,l,C,f,D,n,E,F,o,p,q,r int32
var G,H,c,s,I,J,t,K,L,N,O,P,Q,d,u,R int32
var S,g,T,h,v,U,e,w,V,W,i int32
var x,X,y,z int64
_=O
j=0
A=m.G0
b=A-16
m.G0=b
*_i64(a,uint32(b)+8)=0
Fn3096(m,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k= *_i32(a,uint32(l0)+28)
if 2<=uint32(k){goto e
}
if k==0{goto c
}
f=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==4{goto f
}
n=1
E=Fn11526(m,f,b+8,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto g
}
o=9
p=f
q=n
h:r=0
Fn11503(m,o,q,r,r,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b+16
return
a:return
c:c=l0+16
s= *_i32(a,uint32(c))
Fn3096(m,s-40)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(s-32))
if J==0{goto i
}
L= *_i32(a,uint32(b)+8)
N= *(*int32)(unsafe.Add(a,_consts[29]))
O=Fn11547(m,l1,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l1))
d=Q-8
u=Fn11446(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(d))=u
Fn13459(m,u)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
g= *_i32(a,uint32(c))
T= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(d))
v= *_i32(a,uint32(c)+8)
*_i32(a,uint32(h)+56)=v
*_i32(a,uint32(h)+52)=T
*_i32(a,uint32(h)+48)=g
if v&65280!=0{goto j
}
k:e= *_i32(a,uint32(d))
w=0
*_i32(a,uint32(e)+104)=w
*_i32(a,uint32(e)+112)=2452
z=0
*_i64(a,uint32(e)+72)=z
*_i32(a,uint32(e)+64)=21351904
V= *_i32(a,uint32(d))
*_i32(a,uint32(V)+88)=w
W= *_i32(a,uint32(c))
i= *_i32(a,uint32(d))
*_i64(a,uint32(i)+128)=z
*_i32(a,uint32(i)+120)=L
*_i32(a,uint32(i)+124)=W-40
goto b
d:if uint64(y)<3{goto c
}
Fn11511(m,1,9193709,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
g:X= *_i64(a,uint32(b)+8)
y=X
goto d
e:l=1
Fn11502(m,0,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
o=l
p=j
q=0
goto h
f:x= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=x
y=x
goto d
i:t=0
Fn13876(m,t,8641601,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
j:U= *_i32(a,uint32(g))
*_i32(a,uint32(g))=U+1
goto k
}
func Fn3560(m*base.Module,l0 int32)int32{a:=m.M
var y,z,A,j,B,C,D,f,E,F,g,n,l,h,G,e int32
var H,o,i,I,J,K,L,N,c,d,b,O,p,P,Q,k int32
var R,S,T,U,V,q,W,X,r,Y,Z,s,aa,ab,ac,t int32
var ad,ae,u,af,v,ag,ah,ai,w,aj,x,ak int32
y=m.G0
z=m.G4
if y-z<65536{goto e
}
A=m.G0
j=A-16
m.G0=j
B= *_i32(a,uint32(l0)+16)
C= *(*int32)(unsafe.Add(a,_consts[30]))
D= *_i32(a,uint32(C)+292)
f=m.T0[D].(func(*base.Module,int32)int32)(m,B)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn13604(m,f,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g= *_i32(a,uint32(l0-8))
if g!=0{goto f
}
x=0
Fn13876(m,x,8664696,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c:m.G0=j+16
return f
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:n=0
*_i32(a,uint32(j)+12)=n
l=f-8
h=j+12
G= *_i32(a,uint32(h))
if G<=n{goto g
}
h:d=0
d:if d!=0{goto i
}
s=0
j:t=s
k: *_i32(a,uint32(l))=t
ad= *_i32(a,uint32(j)+12)
if ad<=0{goto c
}
Fn13600(m,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
u= *_i32(a,uint32(l))
if u!=0{goto l
}
m:v=f-4
ag= *_i32(a,uint32(v))
Fn3094(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(v))=0
Fn3096(m,f-16)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
w=0
Fn13876(m,w,8664667,w)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto c
n:aa= *_i32(a,uint32(b))
ab= *_i32(a,uint32(aa)+4)
m.T0[ab].(func(*base.Module,int32))(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:if g==0{goto o
}
e=3
H= *_i32(a,uint32(g)+4)
if H!=944111087{c=e
goto b
}
o= *_i32(a,uint32(g)+12)
if o==0{d=g
goto d
}
i= *_i32(a,uint32(o))
if i==0{c=e
goto b
}
I= *_i32(a,uint32(i))
if I!=944111087{c=e
goto b
}
J=int32(*_u8(a,uint32(i)+4))
if J!=2{c=e
goto b
}
K=int32(*_u8(a,uint32(i)+5))
if K!=0{c=e
goto b
}
L=int32(*_u8(a,uint32(i)+6))
if L!=0{c=e
goto b
}
N=int32(*_u8(a,uint32(i)+7))
if N==0{d=g
goto d
}
c=e
b: *_i32(a,uint32(h))=c
goto h
o:c=1
goto b
i:b=Fn34278(m,28)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if b==0{goto p
}
p=0
*_i32(a,uint32(b)+20)=p
*_i64(a,uint32(b)+12)=0
*_i32(a,uint32(b))=25889172
*_i64(a,uint32(b)+4)=281471625854447
P= *_i32(a,uint32(h))
if P<=p{goto q
}
r:Z= *_i32(a,uint32(h))
if 0<Z{goto n
}
s=b
goto j
p: *_i32(a,uint32(h))=7
t=0
goto k
q:Q= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=Q
k= *_i32(a,uint32(d)+12)
if k!=0{goto s
}
t:S= *_i32(a,uint32(d)+16)
T=Fn35418(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+16)=T
V= *_i32(a,uint32(d)+20)
q=Fn34289(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+20)=q
X= *_i32(a,uint32(b)+16)
if q!=0{goto u
}
r=0
v:if r==0{goto w
}
x:Y= *_i32(a,uint32(d)+24)
*_i32(a,uint32(b)+24)=Y
goto r
s:R= *_i32(a,uint32(k)+16)
*_i32(a,uint32(k)+16)=R+1
*_i32(a,uint32(b)+12)=k
goto t
u:r=X
goto v
w: *_i32(a,uint32(h))=7
goto x
l:Fn33899(m,u)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l))=0
goto m
}
func Fn3781(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,l,c,h,e,d,n,f,o,p,x,q,g,y,r,z int32
var A,s,B,i,t,j,u,v,C,k,D,w,E,F,G int32
b=(l2+3)& -4
l= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l))
h= *_i32(a,uint32(c)+4)
e=l1-4
d= *_i32(a,uint32(e))
if uint32(h)<uint32(d){goto b
}
n= *_i32(a,uint32(c))
f=h-d
if n+f!=l1{goto b
}
o= *_i32(a,uint32(c)+8)
p=b+f
if uint32(p)<uint32(o){goto d
}
if f==4{goto e
}
*_i32(a,uint32(e))=(d-h+o)& -4
z= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+4)=z
b:if uint32(b)<uint32(d){goto f
}
k=Fn3779(m,l0,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if k==0{goto g
}
if d==0{goto c
}
if d==0{goto c
}
base.MemoryCopy(m,k,l1,d)
c:w= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(e))
Fn3753(m,w,w+4,E,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=G-1
return k
d:if b!=0{*_i32(a,uint32(c)+4)=p
*_i32(a,uint32(e))=b
return l1
}
*_i32(a,uint32(c)+4)=f-4
return 0
e:x= *_i32(a,uint32(l)+8)
q=(b+x+7)& -4
g=Fn4328(m,n,q)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if g==0{goto h
}
*_i32(a,uint32(c)+8)=q
*_i32(a,uint32(c))=g
r=4
*_i32(a,uint32(c)+4)=b+r
*_i32(a,uint32(g))=b
return g+r
a:return 0
h:return 0
f:if b==0{goto i
}
i=(d-b)& -4
if uint32(i)<5{goto j
}
*_i32(a,uint32(e))=b
t=l1+i
j=4
u=i-j
*_i32(a,uint32(t))=u
v= *_i32(a,uint32(l0)+4)
Fn3753(m,v,v+j,u,t+j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return l1
i:A= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=A-1
s= *_i32(a,uint32(l0)+4)
Fn3753(m,s,s+4,d,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
j:return l1
g:return 0
}
func Fn3838(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,f,u,g,v,w,x,y,h,i,j,z,A,k,B int32
var e,C,D,E,F,G,H,I,l,n,o,J,K,L,c,N int32
var O,p,q,r,s,P,Q,R,t,S int32
b= *_i32(a,uint32(l0)+4)
d=l1
f:f= *_i32(a,uint32(d)+56)
if f!=10{goto g
}
Fn3865(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+12)=0
g=Fn3864(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if g!=0{d=g
goto f
}
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+52)
y=0
*_u8(a,uint32(l0)+160)=uint8(y)
*_i32(a,uint32(l0)+164)=x
return 1
b:S= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(S)+4)=2712
return 1
d:p= *_i32(a,uint32(l0)+32)
q=12
r=p-q
*_i32(a,uint32(l0)+32)=r
s= *_i32(a,uint32(l0)+20)
P= *_i32(a,uint32(r))
*_i32(a,uint32(s)+4)=P
Q= *_i32(a,uint32(p-8))
*_i32(a,uint32(s)+16)=Q
*_i32(a,uint32(l0)+164)=q
R= *_i32(a,uint32(l0)+20)
t=1
*_u8(a,uint32(R)+51)=uint8(t)
return t
e:O= *_i32(a,uint32(b)+12)
if O==0{goto b
}
goto d
c: *_i32(a,uint32(b)+12)=c
Fn3865(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
h:c=3
goto c
i:L= *_i32(a,uint32(b)+12)
if L==0{goto b
}
goto d
j:l= *_i32(a,uint32(l0)+32)
n=l-12
*_i32(a,uint32(l0)+32)=n
o= *_i32(a,uint32(l0)+20)
J= *_i32(a,uint32(n))
*_i32(a,uint32(o)+4)=J
K= *_i32(a,uint32(l-8))
*_i32(a,uint32(o)+16)=K
return 1
k:k= *_i32(a,uint32(d)+12)
switch k-43{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto e
case 19:c=2
goto c
default:}
switch k-124{case 0:goto l
default:goto e
case 2:goto m
}
n:h= *_i32(a,uint32(l0)+32)
i=h-12
*_i32(a,uint32(l0)+32)=i
j= *_i32(a,uint32(l0)+20)
z= *_i32(a,uint32(i))
*_i32(a,uint32(j)+4)=z
A= *_i32(a,uint32(h-8))
*_i32(a,uint32(j)+16)=A
return 1
g:switch f-12{case 0:goto k
default:goto i
case 8:goto j
case 16:goto n
}
a:return 0
l:B= *_i32(a,uint32(l0))
e=Fn3911(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if e==0{goto o
}
G= *_i32(a,uint32(e)+56)
if G!=12{goto b
}
H= *_i32(a,uint32(e)+12)
if H!=124{goto b
}
Fn3865(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=5
goto c
m:c=4
goto c
o:D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(D)+52)
F=0
*_u8(a,uint32(l0)+160)=uint8(F)
*_i32(a,uint32(l0)+164)=E
return 1
}
func Fn4074(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,j,k,c,l,v,n,w,o,x,p,y,f,b,g,h int32
var i,q,r,s,t,z,u,A,e int32
d=l3
if uint32(d)<=127{goto c
}
c= *_i32(a,uint32(l1))
if d!=8254{goto d
}
n=1
*_i32(a,uint32(l1))=c+n
w=126
*_u8(a,uint32(c))=uint8(w)
return n
c:j= *_i32(a,uint32(l1))
k=1
*_i32(a,uint32(l1))=j+k
*_u8(a,uint32(j))=uint8(d)
return k
e:if uint32(l2)<uint32(c+2){e=254
goto a
}
if uint32(d-65377)<=62{goto f
}
f=255
if d==8722{goto g
}
b=d
h:if 65510<uint32(b){e=f
goto a
}
if uint32(b)<=13261{goto i
}
if uint32(b)<19968{e=f
goto a
}
if uint32(b)<40865{goto j
}
if uint32(b)<63785{e=f
goto a
}
if b==65510{e=f
goto a
}
g=27807296
h= -127570
b:i=int32(*_u16(a,uint32(h+(g+b<<1))))
if i==65535{e=f
goto a
}
q=1
*_i32(a,uint32(l1))=c+q
r=94
s=base.I32_div_u_s(i&65535,r)
t=95
z=s-t
*_u8(a,uint32(c))=uint8(z)
u= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=u+q
A=i-s*r-t
*_u8(a,uint32(u))=uint8(A)
k:e=2
a:return base.I32_extend8_s(e)
d:if d!=165{goto e
}
l=1
*_i32(a,uint32(l1))=c+l
v=92
*_u8(a,uint32(c))=uint8(v)
return l
f:o=1
*_i32(a,uint32(l1))=c+o
x=142
*_u8(a,uint32(c))=uint8(x)
p= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=p+o
y=d- -64
*_u8(a,uint32(p))=uint8(y)
goto k
g:b=65293
goto h
i:if uint32(b-167)<939{goto l
}
if uint32(b)<=8207{e=f
goto a
}
g=27755376
h= -16416
goto b
l:g=27753488
h= -334
goto b
j:g=27765488
h= -39936
goto b
}
func Fn4584(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,h,w,x,i,y,p,e,j,k,l,q,r,s,z,A int32
var B,J,C,t,D,E,F,b,f,g,G,c,d,n,H,I int32
var u,o int32
v=base.B2i32(l3!=0)
h= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l1))
x=h+w
i=x-1
if w<2{goto d
}
if l3==0{goto e
}
y=l2+l3<<2
p=l2
e=h
f:j=e+1
k=int32(*_i8(a,uint32(e)))
l=k&255
if 0<=k{goto g
}
q= -1
if uint32(l-254)<2{goto h
}
if l==128{goto i
}
r=e+2
s=int32(*_u8(a,uint32(e)+1))
if 189<uint32((s-65)&255){goto j
}
if uint32(k)<4294967239{goto k
}
if uint32(s)<161{C=0
goto l
}
z=22832304
A=188
B= -37734
m:J=int32(*_u16(a,uint32(B+(z+l*A+s<<1))))
C=J
l:t=C&65535
if t!=0{goto n
}
D=j
o:if k== -55{goto p
}
E=r
q:if t!=0{goto r
}
F= -1
s:b=E
f=F
a: *_i32(a,uint32(p))=f
g=p+4
G=base.B2i32(uint32(g)<uint32(y))
if uint32(i)<=uint32(b){c=g
d=b
n=G
goto b
}
if uint32(g)<uint32(y){p=g
e=b
goto f
}
c=g
d=b
n=G
b:if d!=i{goto t
}
if n==0{goto u
}
H=int32(*_i8(a,uint32(i)))
if H<0{goto v
}
I=H&255
w: *_i32(a,uint32(c))=I
u=c+4
o=x
c: *_i32(a,uint32(l0))=o
*_i32(a,uint32(l1))=i-o+1
return(u-l2)>>2
d:c=l2
d=h
n=v
goto b
e:c=l2
d=h
n=v
goto b
g:b=j
f=l
goto a
h:b=j
f=q
goto a
i:b=j
f=q
goto a
j:b=r
f=q
goto a
k:z=22805696
A=380
B= -49150
goto m
n:D=r
goto o
p:E=D
goto q
r:F=t
goto s
t:u=c
o=d
goto c
u:u=c
o=d
goto c
v:I= -1
goto w
}
func Fn4897(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,Q,d,q,e,R,f,S,T,r,U,s,t,u,g,v int32
var h,V,i,W,X,w,Y,x,y,z,A,Z,B,aa,j,C int32
var k,ab,l,ac,ad,D,ae,E,F,G,H,af,I,n,J,o int32
var ag,p,ah,ai,K,aj,L,N,O,P,ak,c,al int32
_,_,_,_=S,W,ac,ah
b=l1
if uint32(b)<=31{goto c
}
if uint32(b)<=255{goto d
}
if uint32(b)<=65535{goto e
}
I=8
n= *_i32(a,uint32(l0))
if n==0{goto f
}
J= *_i32(a,uint32(n)+16)
o=J+5
ag= *_i32(a,uint32(l0)+4)
if uint32(o)<uint32(ag){L=n
N=J
O=o
goto g
}
p=o
h:ah=Fn13743(m,l0,p,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
K= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(K)+16)
L=K
N=aj
O=p
g:P=L+N
*_i32(a,uint32(P)+21)=int32(uint32((b^base.I32_rotr(b,int32(16)))&-16711936)>>(uint(I)%32))^base.I32_rotr(b,I)
ak=219
*_u8(a,uint32(P)+20)=uint8(ak)
c=O
b:al= *_i32(a,uint32(l0))
*_i32(a,uint32(al)+16)=c
return
c:Q=b| -96
d= *_i32(a,uint32(l0))
if d==0{goto i
}
q= *_i32(a,uint32(d)+16)
e=q+1
R= *_i32(a,uint32(l0)+4)
if uint32(e)<uint32(R){s=d
t=q
u=e
goto j
}
f=e
k:S=Fn13743(m,l0,f,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
r= *_i32(a,uint32(l0))
U= *_i32(a,uint32(r)+16)
s=r
t=U
u=f
j: *_u8(a,uint32(s+t)+20)=uint8(Q)
c=u
goto b
i:f=1
goto k
a:return
d:g= *_i32(a,uint32(l0))
if g==0{goto l
}
v= *_i32(a,uint32(g)+16)
h=v+2
V= *_i32(a,uint32(l0)+4)
if uint32(h)<uint32(V){x=g
y=h
z=v
goto m
}
i=h
n:W=Fn13743(m,l0,i,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
w= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(w)+16)
x=w
y=i
z=Y
m:A=x+z
*_u8(a,uint32(A)+21)=uint8(b)
Z=217
*_u8(a,uint32(A)+20)=uint8(Z)
c=y
goto b
l:i=2
goto n
e:B=8
aa=b<<(uint(B)%32)|int32(uint32(b)>>(uint(B)%32))
j= *_i32(a,uint32(l0))
if j==0{goto o
}
C= *_i32(a,uint32(j)+16)
k=C+3
ab= *_i32(a,uint32(l0)+4)
if uint32(k)<uint32(ab){E=j
F=C
G=k
goto p
}
l=k
q:ac=Fn13743(m,l0,l,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
D= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(D)+16)
E=D
F=ae
G=l
p:H=E+F
*_u16(a,uint32(H)+21)=uint16(aa)
af=218
*_u8(a,uint32(H)+20)=uint8(af)
c=G
goto b
o:l=3
goto q
f:p=5
goto h
}
func Fn5000(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,b,r,s,t,f,u,v,w,d,e,x,y,z int32
var A,B,C,D,c,g,E,F,G,h,i,H,I,J,K,L int32
var N,O,j,P,Q,R,S,T,k,U,V,W,X,Y,l,Z int32
var aa,ab,ac,ad,n,ae,af,ag,ah,ai int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
b=q-80
m.G0=b
r= *_i32(a,uint32(l0)+28)
s=int32(*_u8(a,uint32(l0)+24))
t= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+52)=t
*_i32(a,uint32(b)+48)=b+76
*_i32(a,uint32(b)+56)=b+72
*_i32(a,uint32(b)+60)=b+68
if s==8{goto e
}
f=0
f:u=Fn11539(m,r,f,8603560,b+48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
w= *_i32(a,uint32(b)+76)
d= *_i32(a,uint32(w))
e= *_i32(a,uint32(d-8))
if e==0{goto g
}
A= *_i32(a,uint32(e)+8)
if uint32(A)<=1{goto h
}
c= *_i32(a,uint32(e))
g= *_i32(a,uint32(c))
if g==0{goto i
}
h= *_i32(a,uint32(g))
i= *_i32(a,uint32(b)+72)
H=Fn37997(m,i)
a=m.M
I= *_i32(a,uint32(h)+864)
J= *_i32(a,uint32(I)+56)
K=m.T0[J].(func(*base.Module,int32,int32,int32)int32)(m,h,i,H)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto j
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+80
return
d:base.Wasm_trap_unreachable()
for{}
e:f=l0+16
goto f
a:return
g:x= *_i32(a,uint32(d)+16)
y= *_i32(a,uint32(x)+4)
*_i32(a,uint32(b))=y
Fn13876(m,0,9048228,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
h:B= *_i32(a,uint32(d)+16)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(b)+16)=C
Fn13876(m,0,9022407,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
i:E= *_i32(a,uint32(d)+16)
F= *_i32(a,uint32(E)+4)
*_i32(a,uint32(b)+32)=F
Fn13876(m,0,9022407,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
j:N=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if N&1==0{goto c
}
O= *_i32(a,uint32(c))
j= *_i32(a,uint32(O))
P= *_i32(a,uint32(j)+864)
Q= *_i32(a,uint32(P)+68)
R=m.T0[Q].(func(*base.Module,int32)int32)(m,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto c
}
T= *_i32(a,uint32(c))
k= *_i32(a,uint32(T))
U= *_i32(a,uint32(k)+864)
V= *_i32(a,uint32(U)+76)
W=m.T0[V].(func(*base.Module,int32)int32)(m,k)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(c))
l= *_i32(a,uint32(Y))
Z= *_i32(a,uint32(l)+864)
aa= *_i32(a,uint32(Z)+68)
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,l)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(c))
n= *_i32(a,uint32(ad))
ae= *_i32(a,uint32(n)+864)
af= *_i32(a,uint32(ae)+72)
ag=m.T0[af].(func(*base.Module,int32)int32)(m,n)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn5089(m,W,ab,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5128(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,b,p,q,r,g,s,t,u,v,w,h,x,y,z,i int32
var A,B,d,e,C,D,E,F,G,H,I,f,J,K,L,c int32
var N,O,j,P,Q,R,S,T,U,V,W,X,Y int32
var k,l,n int64
o=m.G0
b=o-80
m.G0=b
if l2!=0{goto d
}
*_i64(a,uint32(b)+64)=3
u= *_i32(a,uint32(l0)+28)
v=int32(*_u8(a,uint32(l0)+24))
w= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(b)+36)=w
*_i32(a,uint32(b)+32)=b+76
*_i32(a,uint32(b)+40)=b- -64
if v==8{goto e
}
h=0
f:x=Fn11539(m,u,h,8784391,b+32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto b
}
l= *_i64(a,uint32(b)+64)
if 18446744073709551612<uint64(l-4){n=l
goto c
}
z=int32(*_u8(a,uint32(l0)+24))
if z==8{goto g
}
i=2
h:Fn11511(m,i,9273004,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=b+80
return
c:B= *_i32(a,uint32(b)+76)
d= *_i32(a,uint32(B))
e= *_i32(a,uint32(d-8))
if e==0{goto i
}
F= *_i32(a,uint32(e)+8)
if uint32(F)<=1{goto j
}
f= *_i32(a,uint32(e))
J= *_i32(a,uint32(f)+48)
m.T0[J].(func(*base.Module,int32,int32,int32))(m,f,base.I32_wrap_i64(n),l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if L&1==0{goto b
}
c= *_i32(a,uint32(f))
if c==0{goto b
}
N= *_i32(a,uint32(c)+864)
O= *_i32(a,uint32(N)+68)
j=m.T0[O].(func(*base.Module,int32)int32)(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if j==0{goto b
}
Q= *_i32(a,uint32(c)+864)
R= *_i32(a,uint32(Q)+76)
S=m.T0[R].(func(*base.Module,int32)int32)(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(c)+864)
V= *_i32(a,uint32(U)+72)
W=m.T0[V].(func(*base.Module,int32)int32)(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn5089(m,S,j,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
d:p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(b)+52)=r
*_i32(a,uint32(b)+48)=b+76
if q==8{goto k
}
g=0
l:s=Fn11539(m,p,g,9242667,b+48)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
k=base.I64_extend_i32_u(l2)
*_i64(a,uint32(b)+64)=k
n=k
goto c
k:g=l0+16
goto l
a:return
e:h=l0+16
goto f
g:i=1
goto h
i:C= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b))=D
Fn13876(m,0,9048228,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
j:G= *_i32(a,uint32(d)+16)
H= *_i32(a,uint32(G)+4)
*_i32(a,uint32(b)+16)=H
Fn13876(m,0,9022407,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
goto b
}
func Fn5359(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,x,y,z,d,i,j,A,k,B,b,g,l,n,o,C int32
var p,q,r,s,D,E,e,F,G,H,I,J,K,L,N,t int32
var c,O,u,P,Q,R,S,v,T,h,U,V,W,X,w int32
f=0
x=m.G0
y=m.G4
if x-y<65536{goto e
}
z=m.G0
d=z-16
m.G0=d
i= *_i32(a,uint32(l0)+28)
if 2<=uint32(i){goto f
}
B= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(B-8))
if i==0{e=f
goto b
}
g=l0+48
l=int32(*_u8(a,uint32(l0)+56))
if l==6{goto g
}
n=1
if l==n{e=f
goto b
}
o=Fn11520(m,g,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if o!=0{e=o
goto b
}
p=9
q=g
r=n
s=5
h:Fn11503(m,p,r,0,s,q)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:m.G0=d+16
return
e:base.Wasm_trap_unreachable()
for{}
b:F= *_i32(a,uint32(b)+60)
if F==0{goto i
}
K=int32(*(*uint16)(unsafe.Add(a,_consts[34])))
*_u16(a,uint32(b)+36)=uint16(K)
L= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(b)+32)=L
N= *_i32(a,uint32(b)+88)
if N!=0{goto j
}
k:S= *_i32(a,uint32(b))
v= *_i32(a,uint32(S)+32)
if v==0{goto l
}
h=m.T0[v].(func(*base.Module,int32,int32)int32)(m,b,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if h==0{goto m
}
*_i32(a,uint32(l1))=h
X= *_i32(a,uint32(h)+4)
if X&64!=0{goto n
}
w=262
o: *_i32(a,uint32(l1)+8)=w
goto c
g:E= *_i32(a,uint32(g))
e=E
goto b
f:j=1
Fn11502(m,0,j)
a=m.M
A=m.ExcPending
if A==0{k=0
p=j
q=k
r=f
s=k
goto h
}
a:return
i:G= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(G)+16)
I= *_i32(a,uint32(H)+4)
*_i32(a,uint32(d))=I+20
Fn13876(m,0,9022203,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
j:t=0
*_i32(a,uint32(b)+88)=t
c= *_i32(a,uint32(b)+92)
O= *_i32(a,uint32(c))
u=O-1
*_i32(a,uint32(c))=u
if u==t{goto p
}
Q= *_i32(a,uint32(c)+4)
if Q&-1008!=0{goto d
}
Fn13207(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d: *_i32(a,uint32(b)+92)=0
goto k
p:Fn13596(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto d
l:Fn5342(m,b,0,9424061,9556713)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
m:V=Fn37990(m,b+32,9432357)
a=m.M
if V!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=2
goto c
q:Fn5343(m,b,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto r
n:w=6
goto o
}
func Fn5456(m*base.Module,l0 int32)int32{a:=m.M
var w,x,y,b,c,z,A,n,B,d,o,C,e,D,p,E int32
var q,F,G,r,H,I,J,f,K,L,N,g,O,P,Q,h int32
var R,S,T,U,V,i,j,W,X,Y,Z,k,aa,ab,s,ac int32
var ad,ae,af,ag,ah,t,ai,aj,ak,al,am,an,u,ao,ap,l int32
var aq,ar,as,at,au,av,v,aw,ax,ay,az,aA,aB int32
_,_,_=L,T,as
w=m.G0
x=m.G4
if w-x<65536{goto f
}
y=m.G0
m.G0=y-32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+4)
if c!=0{goto g
}
h:g= *_i32(a,uint32(b)+24)
if g!=0{goto i
}
j:h= *_i32(a,uint32(b)+28)
if h!=0{goto k
}
l:V=int32(*_u8(a,uint32(b)+44))
if V&2!=0{goto b
}
i=0
j= *_i32(a,uint32(l0)+68)
if j==i{k=i
goto c
}
W= *(*int32)(unsafe.Add(a,_consts[36]))
X= *_i32(a,uint32(j)+8)
Y=int32(*_u8(a,uint32(W+X<<2)))
if Y&1!=0{k=i
goto c
}
Z=int32(*_u8(a,uint32(j)+5))
k=base.B2i32(Z&2==0)
c:if k==0{goto b
}
aa= *_i32(a,uint32(b))
ab= *_i32(a,uint32(aa))
s= *_i32(a,uint32(ab))
ac= *_i32(a,uint32(s)+864)
ad= *_i32(a,uint32(ac)+36)
ae=m.T0[ad].(func(*base.Module,int32)int32)(m,s)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto b
}
m:ag= *_i32(a,uint32(b))
ah= *_i32(a,uint32(ag))
t= *_i32(a,uint32(ah))
ai= *_i32(a,uint32(t)+864)
aj= *_i32(a,uint32(ai)+32)
ak=m.T0[aj].(func(*base.Module,int32)int32)(m,t)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto b
}
am= *_i32(a,uint32(b))
an= *_i32(a,uint32(am))
u= *_i32(a,uint32(an))
ao= *_i32(a,uint32(u)+864)
ap= *_i32(a,uint32(ao)+28)
l=m.T0[ap].(func(*base.Module,int32)int32)(m,u)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if l!=0{goto n
}
d:au= *_i32(a,uint32(b))
av= *_i32(a,uint32(au))
v= *_i32(a,uint32(av))
aw= *_i32(a,uint32(v)+864)
ax= *_i32(a,uint32(aw)+36)
ay=m.T0[ax].(func(*base.Module,int32)int32)(m,v)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto m
}
b:Fn11415(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=m.G0
m.G0=aB+32
return 1
f:base.Wasm_trap_unreachable()
for{}
g:z= *_i32(a,uint32(b)+40)
if z!=0{goto o
}
f=c
p:K= *_i32(a,uint32(f)+108)
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,f,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto h
o:A= *_i32(a,uint32(c)+60)
n=m.T0[A].(func(*base.Module,int32)int32)(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if n!=0{goto q
}
r:H= *_i32(a,uint32(b)+40)
Fn11415(m,H)
a=m.M
I=m.ExcPending
if I==0{*_i32(a,uint32(b)+40)=0
J= *_i32(a,uint32(b)+4)
f=J
goto p
}
a:return 0
q:d=0
o=n
s:C= *_i32(a,uint32(b)+40)
e=C+d
D=int32(*_u8(a,uint32(e+9)))
if D==0{goto e
}
p= *_i32(a,uint32(e))
E= *_i32(a,uint32(p))
q=E-1
*_i32(a,uint32(p))=q
if q!=0{goto e
}
F= *_i32(a,uint32(e))
Fn13802(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e:r=o-1
if r!=0{d=d+16
o=r
goto s
}
goto r
i:O= *_i32(a,uint32(l0)+64)
P=int32(*_u8(a,uint32(O)+16))
if P&1!=0{goto t
}
Fn11415(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
u: *_i32(a,uint32(b)+24)=0
goto j
t:Fn38023(m,g)
a=m.M
goto u
k:R= *_i32(a,uint32(h)+4)
S= *_i32(a,uint32(R)+48)
T=m.T0[S].(func(*base.Module,int32,int32)int32)(m,h,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+28)=0
goto l
n:ar= *_i32(a,uint32(l)+108)
as=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,l,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto d
goto d
}
func Fn5682(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,D,c,E,d,b,F,G,e,H,q,I,k,l,r,s int32
var t,f,u,g,v,J,n,K,h,L,w,N,O,x,i,P int32
var Q,R,S,T,o,y,z,A,U,V,j,W,B,C,X,Y int32
var Z,aa,ab,ac,ad,ae,af int32
p= *_i32(a,uint32(l0)+28)
if p&-2!=2{goto g
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[37]))
F=int32(*_u8(a,uint32(l0)+56))
if F==8{goto h
}
n=b
i:if n!=0{goto j
}
Fn11503(m,9,1,0,18,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
g:Fn11502(m,2,3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
E=m.ExcPending
if E==0{return
}
a:return
e:if p==2{j=0
goto b
}
y=int32(*_u8(a,uint32(l0)+88))
if y==3{j=1
goto b
}
if y!=2{goto k
}
j=0
b:W= *_i32(a,uint32(d))
B= *_i32(a,uint32(W-16))
if B==0{goto l
}
Y= *_i32(a,uint32(o)+16)
if Y==0{goto m
}
aa=Fn13254(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aa
ac=Fn5681(m,B,o,l1,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac== -1{goto n
}
o:return
j:S= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,S+20,0,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return
c:h=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L!=6{goto p
}
x= *_i32(a,uint32(h))
if x!=0{i=x
goto f
}
o=0
goto e
h:if b==0{goto c
}
G= *_i32(a,uint32(d))
e= *_i32(a,uint32(G)+16)
if e==b{goto c
}
H=int32(*_u8(a,uint32(b)+16))
if H&1!=0{goto q
}
t=e
r:f= *_i32(a,uint32(t)+8)
u=base.B2i32(f==b)
if f==b{g=u
goto d
}
if f!=0{t=f
goto r
}
g=u
d:v=g
s:if v!=0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[37]))
n=J
goto i
q:q= *_i32(a,uint32(e)+312)
if q==0{goto t
}
I= *_i32(a,uint32(e)+328)
k=I
l=q-1
u:r= *_i32(a,uint32(k))
s=base.B2i32(r==b)
if r==b{g=s
goto d
}
if l!=0{k=k+4
l=l-1
goto u
}
g=s
goto d
t:v=0
goto s
f:P= *_i32(a,uint32(i)+16)
Q=Fn37997(m,i+20)
a=m.M
if P==Q{o=i
goto e
}
Fn11503(m,9,2,0,16,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
p:w=Fn11520(m,h,2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if w!=0{i=w
goto f
}
Fn11503(m,9,2,0,16,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
k:z=l0+80
A=Fn11523(m,z,3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if A!=2{j=base.B2i32(A!=0)
goto b
}
Fn11503(m,9,3,0,2,z)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return
l:C=0
Fn13876(m,C,9048978,C)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
return
m:Fn11516(m,2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return
n:ae= *_i32(a,uint32(l1))
Fn13315(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto o
}
func Fn5778(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,k,b,l,n,o,h,p,q,d,r,s,t,e,u,v int32
var w,x,y,z,A,B,C,D,E,F,G,H,I,J,K,L int32
var f,i,N,j,O int32
var g int64
_,_,_,_,_,_=s,w,z,D,H,K
c=0
k=m.G0
b=k-32
m.G0=b
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=c
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b)+8)=b+16
n=Fn11538(m,l,9599881,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
h= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(h)+20)
q= *_i32(a,uint32(p))
d= *_i32(a,uint32(h-q))
if d==0{goto e
}
e=int32(*_u16(a,uint32(d)+268))
u=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if u!=1{goto d
}
if e&128!=0{goto d
}
v= *(*int32)(unsafe.Add(a,_consts[40]))
w=Fn11991(m,v,0,8408039,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=b+32
return
a:return
e:r= *(*int32)(unsafe.Add(a,_consts[38]))
s=Fn11991(m,r,0,8520894,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
d:if e&32!=0{goto f
}
g= *_i64(a,uint32(b)+24)
if g==0{goto g
}
if g!=8192{goto h
}
F=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if F!=0{goto i
}
G= *(*int32)(unsafe.Add(a,_consts[38]))
H=Fn11991(m,G,0,8815625,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
f:y= *(*int32)(unsafe.Add(a,_consts[40]))
z=Fn11991(m,y,0,8739293,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
c:if e&64!=0{goto j
}
i=1
k:N= *_i32(a,uint32(b)+20)
j=Fn5761(m,d,i,N,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if j!=0{goto l
}
*_i32(a,uint32(l1)+8)=1
goto b
g:f=c
goto c
m:J= *(*int32)(unsafe.Add(a,_consts[38]))
K=Fn11991(m,J,0,9404884,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
h:if g!=4096{goto m
}
B=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if B!=0{goto n
}
C= *(*int32)(unsafe.Add(a,_consts[38]))
D=Fn11991(m,C,0,8815483,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
n:f=1048576
goto c
i:f=2097152
goto c
j:i=2
goto k
l: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=j
goto b
}
func Fn5813(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,b,E,F,G,p,H,I,d,e,J,K,L,N,O,P int32
var Q,R,S,q,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae int32
var r,af,c,i,ag,s,j,t,f,g,u,ah,ai,v,k,w int32
var l,h,aj,n,x,ak,al,am,y,an,z,ao,ap,A,aq,ar int32
var as,at,au,av,B,aw,ax,ay,az,aA int32
var C,aB,aC,o,aD int64
_,_,_,_,_,_,_=K,R,U,ac,au,ax,aB
D=m.G0
b=D-48
m.G0=b
E= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+40
F=Fn11538(m,E,8391991,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F== -1{goto b
}
p= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(p)+20)
I= *_i32(a,uint32(H))
d=p-I
e= *_i32(a,uint32(d))
if e==0{goto g
}
N=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if N!=1{goto d
}
O= *_i32(a,uint32(e)+104)
P=int32(*_u8(a,uint32(O)+268))
if P&128!=0{goto d
}
Q= *(*int32)(unsafe.Add(a,_consts[38]))
R=Fn11991(m,Q,0,8407218,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:m.G0=b+48
return
a:return
g:J= *(*int32)(unsafe.Add(a,_consts[38]))
K=Fn11991(m,J,0,8521345,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
d:q=int32(*_u16(a,uint32(e)+122))
if q&32!=0{goto h
}
if q&256!=0{goto i
}
x=e
j:ak= *_i32(a,uint32(b)+40)
al=Fn5798(m,x+24,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto b
}
y= *_i32(a,uint32(d))
an=int32(*_u16(a,uint32(y)+122))
z=2
ao=an|z
*_u16(a,uint32(y)+122)=uint16(ao)
ap= *_i32(a,uint32(d))
A= *_i32(a,uint32(ap)+104)
aq=int32(*_u16(a,uint32(A)+268))
ar=aq|z
*_u16(a,uint32(A)+268)=uint16(ar)
as= *_i32(a,uint32(d))
at= *_i32(a,uint32(as)+104)
au=Fn5833(m,at,b+44)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
B= *_i32(a,uint32(b)+44)
if B==0{goto b
}
*_i32(a,uint32(b))=B
aw= *(*int32)(unsafe.Add(a,_consts[43]))
ax=Fn11991(m,aw,0,8635152,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(b)+44)
Fn11415(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
h:T= *(*int32)(unsafe.Add(a,_consts[38]))
U=Fn11991(m,T,0,9142198,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
i:W= *_i32(a,uint32(e)+104)
*_i32(a,uint32(b)+44)=W
X=Fn5895(m,b+44)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X== -1{goto k
}
ae= *_i32(a,uint32(b)+44)
r=ae+40
af= *_i32(a,uint32(d))
c= *_i32(a,uint32(af)+48)
C= *_i64(a,uint32(c)+8)
if C==0{goto l
}
o=C
m:i= *_i32(a,uint32(r)+16)
ag= *_i32(a,uint32(r)+12)
s= *_i32(a,uint32(i+(ag|base.I32_wrap_i64(o))<<2))
if s== -1{goto n
}
j=s+i
t= *_i32(a,uint32(j)+24)
if t==c{l=j
goto e
}
f=j
g=t
o:aD= *_i64(a,uint32(f)+16)
if aD!=o{goto c
}
if g==0{goto c
}
u= *_i32(a,uint32(g)+16)
ah= *_i32(a,uint32(c)+16)
if u!=ah{goto c
}
ai=Fn37983(m,g+20,c+20,u)
a=m.M
if ai==0{l=f
goto e
}
c:v= *_i32(a,uint32(f)+12)
if v== -1{goto p
}
k=v+i
w= *_i32(a,uint32(k)+24)
if w!=c{f=k
g=w
goto o
}
l=k
e:h=l
f:if h!=0{goto q
}
n=0
r: *_i32(a,uint32(d))=n
x=n
goto j
k:Z= *_i32(a,uint32(b)+44)
aa= *_i32(a,uint32(Z))
*_i32(a,uint32(b)+16)=aa
ab= *(*int32)(unsafe.Add(a,_consts[43]))
ac=Fn11991(m,ab,0,8889906,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
l:aB=Fn13772(m,c)
a=m.M
aC= *_i64(a,uint32(c)+8)
o=aC
goto m
n:h=0
goto f
p:h=0
goto f
q:aj= *_i32(a,uint32(h))
n=aj
goto r
}
func Fn6375(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,y,b,z,n,A,g,B,C,o,p,D,q,r,E,h int32
var i,j,k,F,e,l,G,H,I,s,J,t,K,d,u,L int32
var N,v,O,P,Q,w,R,S,T,x,U,V,f int32
c=0
y=m.G0
b=y-32
m.G0=b
*_i32(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=0
*_u16(a,uint32(b)+14)=uint16(c)
z= *_i32(a,uint32(l0)+28)
if z!=2{goto f
}
g=l0+48
B=int32(*_u8(a,uint32(l0)+56))
if B==6{goto g
}
o=1
p=Fn11520(m,g,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if p!=0{q=p
goto d
}
h=g
i=4
j=o
k=9
e:Fn11503(m,k,j,0,i,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f= -1
b:m.G0=b+32
return f
h:e= *_i32(a,uint32(r))
l= *_i32(a,uint32(e)+24)
if l==0{f= -1
goto b
}
Fn6483(m,b+16,l+2,9295343,10)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn6526(m,b+16,q,l1,l4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn6521(m,b+16,base.I64_extend_i32_u(l))
a=m.M
I=m.ExcPending
if I!=0{goto a
}
s= *_i32(a,uint32(e)+20)
if s!=0{goto i
}
j:U= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l2))=U
V= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3))=V
f=0
goto b
f:n=2
Fn11502(m,n,n)
a=m.M
A=m.ExcPending
if A==0{h=c
i=c
j=c
k=1
goto e
}
a:return 0
d:r=l0- -64
E=int32(*_u8(a,uint32(l0)+72))
if E==7{goto h
}
h=r
i=6
j=2
k=9
goto e
g:C= *_i32(a,uint32(g))
q=C
goto d
i:J= *_i32(a,uint32(e)+8)
if l4!=0{goto k
}
t=0
l:K= *_i32(a,uint32(e)+16)
d=K
u=s
m:L=int32(*_u8(a,uint32(d+8)))
switch L{case 0:goto c
default:v=d
case 10:goto n
}
o:Fn6527(m,b+16,v,l1,t)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if l4==0{goto c
}
P=int32(*_u16(a,uint32(l4)))
Q=int32(*_u16(a,uint32(b)+14))
if P==Q{goto c
}
w=0
Fn10898(m,w,2,8476398,w)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+16)
Fn11415(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f= -1
goto b
k:t=b+14
goto l
c:x=u-1
if x!=0{d=d+(32-J<<2&16)
u=x
goto m
}
goto j
n:N= *_i32(a,uint32(d))
v=N+8
goto o
}
func Fn6506(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,b,h,l,n,e,c,f,o,d,p,i,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,g int32
var H,j,I int64
_,_,_=u,z,F
k=m.G0
b=k-48
m.G0=b
h= -1
l=Fn6494(m,l1,b+44,b+32)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<0{g=h
goto c
}
e= *_i32(a,uint32(b)+44)
switch e-36{case 0:goto d
default:case 6:goto e
case 7,9:goto f
case 22:goto g
}
*_i32(a,uint32(b))=e
y= *(*int32)(unsafe.Add(a,_consts[44]))
z=Fn11991(m,y,0,9758054,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=h
c:m.G0=b+48
return g
a:return 0
b:C=int32(*_u16(a,uint32(l1)+148))
if C==0{goto h
}
E= *_i32(a,uint32(l4))
F=Fn13302(m,E,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i:g=0
goto c
f:Fn6556(m,l1,e,l2,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
e:j= *_i64(a,uint32(b)+32)
if 0<=j{goto j
}
if l3!=0{goto k
}
w=Fn13254(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=w
goto b
d:c= *_i32(a,uint32(b)+32)
f=Fn6495(m,l1,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if f==0{goto l
}
d=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
if c!=0{goto m
}
n:q=0
*_u8(a,uint32(c+i))=uint8(q)
*_i32(a,uint32(b)+24)=262
*_i32(a,uint32(b)+16)=d
Fn11415(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
g: *_i32(a,uint32(b)+24)=4
H= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+16)=H
goto b
l: *_i32(a,uint32(b)+24)=2
goto b
m:base.MemoryCopy(m,i,f,c)
goto n
j:s=Fn13254(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=s
u=Fn6554(m,l1,j,l2,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
k: *_i32(a,uint32(b)+24)=1
goto b
h:D= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+8)=D
I= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0))=I
goto i
}
func Fn6553(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var z,b,A,B,C,D,E,F,G,H,j,l,I,J,d,n int32
var K,e,o,L,N,p,O,q,P,r,s,h,Q,t,k,f int32
var R,g,S,T,U,V,c,W,X,Y,Z,aa,ab,ac,ad,ae int32
var af,u,ag,v,ah,w,ai,x,aj,y,ak,al int32
var i,am,an int64
_,_=G,X
z=m.G0
b=z-32
m.G0=b
if 0<=l2{goto e
}
A=int32(*_u8(a,uint32(l1)+186))
if A!=1{goto e
}
*_i32(a,uint32(l0)+8)=1
b:m.G0=b+32
return 0
e:B=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=B
if l3==0{goto i
}
E=Fn13254(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=E
G=Fn6554(m,l1,l2,0,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j= *_i32(a,uint32(b)+16)
l= *_i32(a,uint32(j)+20)
if l!=0{goto j
}
k:ai=int32(*_u8(a,uint32(b)+25))
if ai==0{goto b
}
x= *_i32(a,uint32(b)+16)
aj= *_i32(a,uint32(x))
y=aj-1
*_i32(a,uint32(x))=y
if y!=0{goto b
}
ak= *_i32(a,uint32(b)+16)
Fn13802(m,ak)
a=m.M
al=m.ExcPending
if al==0{goto b
}
a:return 0
i:Fn6500(m,l1,l0,base.I32_wrap_i64(l2),0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
j:I= *_i32(a,uint32(j)+8)
J= *_i32(a,uint32(j)+16)
d=J
n=l
l:K=int32(*_u8(a,uint32(d+8)))
if K==0{goto c
}
e= *_i32(a,uint32(d))
i=0
o=0
L=int32(*_u8(a,uint32(e)+8))
if L&4!=0{goto m
}
q= *_i32(a,uint32(e)+16)
P= *_i32(a,uint32(e)+12)
r= *_i32(a,uint32(q+(P|base.I32_wrap_i64(i))<<2))
if r== -1{k=o
goto d
}
s=r
n:h=s+q
an= *_i64(a,uint32(h)+16)
if an!=i{goto f
}
Q= *_i32(a,uint32(h)+24)
if Q!=0{goto f
}
f=h
g:R=int32(*_u8(a,uint32(f)+8))
if R==6{goto o
}
U=Fn13655(m,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=U
h:W= *_i32(a,uint32(d))
X=Fn13312(m,W,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(d))
Fn13318(m,Z,4918)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(d))
ac=Fn13323(m,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=ac
ae= *_i32(a,uint32(c)+16)
Fn11557(m,l0,c+20,ae,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
u= *_i32(a,uint32(c)+4)
if u&64!=0{goto c
}
ag= *_i32(a,uint32(c))
v=ag-1
*_i32(a,uint32(c))=v
if v!=0{goto c
}
if u&128!=0{goto p
}
Fn11415(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:w=n-1
if w!=0{d=d+(32-I<<2&16)
n=w
goto l
}
goto k
d:f=k
goto g
m:am=int64(*_u32(a,uint32(e)+20))
if uint64(i)<uint64(am){goto q
}
r:f=0
goto g
q:N= *_i32(a,uint32(e)+16)
p=N+base.I32_wrap_i64(i)<<4
O=int32(*_u8(a,uint32(p)+8))
if O!=0{k=p
goto d
}
goto r
s:k=o
goto d
f:t= *_i32(a,uint32(h)+12)
if t!= -1{s=t
goto n
}
goto s
o:g= *_i32(a,uint32(f))
S=int32(*_u8(a,uint32(g)+4))
if S&64!=0{c=g
goto h
}
T= *_i32(a,uint32(g))
*_i32(a,uint32(g))=T+1
c=g
goto h
p:Fn38023(m,c)
a=m.M
goto c
}
func Fn6554(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var n,o,p,b,q,r,s,t,u,g,v,w,x,y,z,c int32
var e,A,d,B,h,C,D,E,F,G,H,I,J,K,L,N int32
var O,P,Q,i int32
var j,R,f,k,l int64
_,_,_,_,_=t,x,F,L,P
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
b=p-32
m.G0=b
if 0<l1{goto f
}
g:i=0
h:m.G0=b+32
return i
e:base.Wasm_trap_unreachable()
for{}
f:j=l1+1
i:q=Fn6494(m,l0,b+20,b+24)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto j
}
g= *_i32(a,uint32(b)+20)
switch g-36{case 0:goto k
default:case 6:goto l
case 7,9:goto m
case 22:goto n
}
b:k=1
l=j-k
if k<l{j=l
goto i
}
goto g
a:return 0
j:s= *(*int32)(unsafe.Add(a,_consts[44]))
t=Fn11991(m,s,0,9759804,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i= -1
goto h
l:f= *_i64(a,uint32(b)+24)
if 0<=f{goto c
}
H=int32(*_u8(a,uint32(l0)+186))
if H!=1{goto c
}
Fn11566(m,l3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
k:c= *_i32(a,uint32(b)+24)
e=Fn6495(m,l0,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if e==0{goto o
}
d=Fn11462(m,(c+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
if c!=0{goto p
}
q:C=0
*_u8(a,uint32(c+h))=uint8(C)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=d
Fn11415(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
r:E= *_i32(a,uint32(l3))
F=Fn13301(m,E,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
n:R= *_i64(a,uint32(b)+24)
Fn11565(m,l3,R)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
m:Fn6556(m,l0,g,l2,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l3))
x=Fn13301(m,w,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
o: *_i32(a,uint32(b)+8)=2
goto r
p:base.MemoryCopy(m,h,e,c)
goto q
c:J=Fn13254(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=J
if 0<f{goto s
}
d:O= *_i32(a,uint32(l3))
P=Fn13301(m,O,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
s:L=Fn6554(m,l0,f,l2,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto d
goto d
}
func Fn6580(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var E,b,F,G,H,h,I,J,K,f,L,p,N,i,O,P int32
var Q,R,j,S,T,U,V,W,d,X,Y,Z,aa,q,g,e int32
var k,r,s,t,ab,u,v,w,x,l,y,ac,z,ad,ae,A int32
var af,ag,ah,ai,aj,c int32
var ak,B,C,D,n,o int64
_=V
E=m.G0
b=E-32
m.G0=b
switch l4+559038242{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
default:}
if l4!=0{goto j
}
F=int32(*_u8(a,uint32(l2)+186))
G=Fn6506(m,l1,l2,0,F,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=G
b:m.G0=b+32
return c
j:ai=Fn6582(m,l1,l2,l3,4920)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c=ai
goto b
i:ag=Fn6582(m,l1,l2,l3,4919)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c=ag
goto b
h:d=Fn6501(m,l2,b+8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if d!=0{goto k
}
l:Z=int32(*_u16(a,uint32(l2)+148))
if Z==0{goto m
}
Fn11567(m,l3,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
n:q= -1
if d!=0{A=q
goto c
}
c=q
goto b
g:i=Fn6501(m,l2,b+28)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if i==0{goto o
}
P= *_i32(a,uint32(b)+28)
Fn6502(m,l2,i,P,b+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn11415(m,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
j=0
p:S=int32(*_u16(a,uint32(l2)+148))
if S==0{goto q
}
U= *_i32(a,uint32(l3))
V=Fn13302(m,U,b+8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=j
goto b
f:h=Fn6501(m,l2,b+8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if h!=0{goto r
}
f=0
s:L=int32(*_u16(a,uint32(l2)+148))
if L==0{goto t
}
Fn11567(m,l3,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
u:c=f-1
goto b
a:return 0
r:J=int32(*_u8(a,uint32(h)))
Fn11415(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f=base.B2i32(J==43)
goto s
t:if f!=0{goto v
}
p=2
w: *_i32(a,uint32(l1)+8)=p
goto u
v:p=3
goto w
o: *_i32(a,uint32(b)+16)=2
j= -1
goto p
q:T= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=T
ak= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=ak
c=j
goto b
c:Fn11415(m,d)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c=A
goto b
x:B=0
g=d+1
d:e=g+1
k=int32(*_i8(a,uint32(g)))
r=k&255
if r==32{g=e
goto d
}
if 4294967290<uint32(k-14){g=e
goto d
}
s=1
switch r-43{case 0:t=s
goto e
default:case 2:goto y
}
u=e-1
v=k
w=s
z:x=v-48
if uint32(x)<=9{goto A
}
n=B
B:if w!=0{goto C
}
o=n
D:ad=int32(*_u16(a,uint32(l2)+148))
if ad==0{goto E
}
Fn11565(m,l3,o)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
F:A=0
goto c
k:Y=int32(*_u8(a,uint32(d)))
if Y==58{goto x
}
goto l
m: *_i32(a,uint32(l1)+8)=2
goto n
e:ab=int32(*_i8(a,uint32(e)))
u=e
v=ab
w=t
goto z
y:t=0
goto e
A:l=u+1
y=x
C=B
G:D=C*10-base.I64_extend_i32_u(y)
ac=int32(*_i8(a,uint32(l)))
z=ac-48
if uint32(z)<10{l=l+1
y=z
C=D
goto G
}
n=D
goto B
C:o=0-n
goto D
E: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=o
goto F
}
func Fn6583(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var k,l,n,s,t,o int64
var c,b,g,u,v,h,w,x,p,d,y,z,A,q,i,e int32
var B,C,j,D,E,F,G,H,I,J,K,L,N,O,P,Q int32
var R,S,T,r,U,V,W,X,f int32
var Y float64
_=V
k=0
c=m.G0
b=c+ -64
m.G0=b
if k<l2{goto e
}
f:f=0
c:m.G0=b- -64
return f
d:Fn11415(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f=g
goto c
e:l=k
g:g= -1
u=Fn6499(m,l0,c+-52)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<0{f=g
goto c
}
h= *_i32(a,uint32(b)+12)
if h&1!=0{f=g
goto c
}
w=Fn13254(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=w
if 0<h{goto h
}
i:U= *_i32(a,uint32(l1))
V=Fn13301(m,U,c+-48)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
o=l+1
if o!=l2{l=o
goto g
}
goto f
a:return 0
h:p=0
j:d=Fn6501(m,l0,c+-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d==0{f=g
goto c
}
z=Fn6494(m,l0,c+-4,c+-32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z<0{goto d
}
q= *_i32(a,uint32(b)+60)
if q!=58{goto k
}
P= *_i32(a,uint32(b)+56)
t= *_i64(a,uint32(b)+32)
Fn11550(m,c+-48,d,P,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:Fn11415(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
r=p+2
if r<h{p=r
goto j
}
goto i
l:R= *_i32(a,uint32(b)+56)
Fn11551(m,c+-48,d,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
k:if q!=36{goto l
}
n= *_i64(a,uint32(b)+32)
if 2147483647<n{goto d
}
i=base.I32_wrap_i64(n)
e=Fn6495(m,l0,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if e==0{goto d
}
C=int32(*_i8(a,uint32(e)))
if 57<C{goto m
}
j=0
D=Fn13637(m,e,i,c+-16,c+-24,j,j,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
switch D-4{case 0:goto n
case 1:goto o
default:}
m:L= *_i32(a,uint32(b)+56)
Fn11556(m,c+-48,d,L,e,i)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn11415(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
o:I= *_i32(a,uint32(b)+56)
Y= *_f64(a,uint32(b)+40)
Fn11553(m,c+-48,d,I,Y)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn11415(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
n:F= *_i32(a,uint32(b)+56)
s= *_i64(a,uint32(b)+48)
Fn11550(m,c+-48,d,F,s)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn11415(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
goto b
}
func Fn6654(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,q,b,r,s,t,h,u,v,i,w,x,d,c,y,z int32
var A,B,C,D,j,e,f,k,E,F,G,H,l,I,J,n int32
var K,L,o,N,p,O,P int32
var Q,R int64
_=F
g=0
q=m.G0
b=q-96
m.G0=b
r= *_i32(a,uint32(l0)+28)
s=int32(*_u8(a,uint32(l0)+24))
t= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b))=b+76
*_i32(a,uint32(b)+8)=b+24
if s==8{goto d
}
h=g
e:u=Fn11539(m,r,h,8805101,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto f
}
i= *_i32(a,uint32(b)+76)
w=int32(*_u8(a,uint32(i)+8))
if w==8{goto g
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+96
return
d:h=l0+16
goto e
a:return
f: *_i32(a,uint32(l1)+8)=2
goto b
i:c=Fn11437(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c)+16)=9
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
z=0
*_u8(a,uint32(c)+29)=uint8(z)
Q= *(*int64)(unsafe.Add(a,_consts[46]))
*_i64(a,uint32(c)+20)=Q
A=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
*_u8(a,uint32(c)+28)=uint8(A)
*_i32(a,uint32(b)+64)=262
*_i32(a,uint32(b)+56)=c
*_i32(a,uint32(b)+40)=4
R= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+32)=R
B=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=B
D= *_i32(a,uint32(d))
if 0<D{goto j
}
c:o= *_i32(a,uint32(b)+56)
N= *_i32(a,uint32(o))
p=N-1
*_i32(a,uint32(o))=p
if p!=0{goto b
}
O= *_i32(a,uint32(b)+56)
Fn13802(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
g:x= *_i32(a,uint32(i))
d= *_i32(a,uint32(x-8))
if d!=0{goto i
}
goto h
j:j=0
e=j
f=j
k=g
k:E= *_i32(a,uint32(d)+8)
F=Fn12020(m,E+e,b+56,b+80,1,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(d)+4)
l= *_i32(a,uint32(H+f))
I= *_i32(a,uint32(l)+16)
Fn11557(m,l1,l+20,I,b+80)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=k+1
K= *_i32(a,uint32(d))
if n<K{e=e+16
f=f+4
k=n
goto k
}
L=int32(*_u8(a,uint32(b)+65))
if L==0{goto b
}
goto c
goto c
}
func Fn6656(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,q,b,r,s,t,h,u,v,i,w,x,d,c,y,z int32
var A,B,C,D,E,j,e,f,k,F,G,H,I,l,J,K int32
var n,L,N,o,O,p,P,Q int32
var R int64
_=G
g=0
q=m.G0
b=q-96
m.G0=b
r= *_i32(a,uint32(l0)+28)
s=int32(*_u8(a,uint32(l0)+24))
t= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b))=b+76
*_i32(a,uint32(b)+8)=b+24
if s==8{goto d
}
h=g
e:u=Fn11539(m,r,h,8805101,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto f
}
i= *_i32(a,uint32(b)+76)
w=int32(*_u8(a,uint32(i)+8))
if w==8{goto g
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+96
return
d:h=l0+16
goto e
a:return
f: *_i32(a,uint32(l1)+8)=2
goto b
i:c=Fn11437(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c)+16)=6
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
z=0
*_u8(a,uint32(c)+26)=uint8(z)
A= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(c)+20)=A
B=int32(*(*uint16)(unsafe.Add(a,_consts[49])))
*_u16(a,uint32(c)+24)=uint16(B)
*_i32(a,uint32(b)+64)=262
*_i32(a,uint32(b)+56)=c
*_i32(a,uint32(b)+40)=4
R= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+32)=R
C=Fn13254(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=C
E= *_i32(a,uint32(d))
if 0<E{goto j
}
c:o= *_i32(a,uint32(b)+56)
O= *_i32(a,uint32(o))
p=O-1
*_i32(a,uint32(o))=p
if p!=0{goto b
}
P= *_i32(a,uint32(b)+56)
Fn13802(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
g:x= *_i32(a,uint32(i))
d= *_i32(a,uint32(x-8))
if d!=0{goto i
}
goto h
j:j=0
e=j
f=j
k=g
k:F= *_i32(a,uint32(d)+8)
G=Fn12020(m,F+e,b+56,b+80,1,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(d)+4)
l= *_i32(a,uint32(I+f))
J= *_i32(a,uint32(l)+16)
Fn11557(m,l1,l+20,J,b+80)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
n=k+1
L= *_i32(a,uint32(d))
if n<L{e=e+16
f=f+4
k=n
goto k
}
N=int32(*_u8(a,uint32(b)+65))
if N==0{goto b
}
goto c
goto c
}
func Fn6949(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,b,e,i,p,T,g,U,q,V,j,r,s,k,l,t int32
var u,W,v,w,x,y,z,A,B,c,d,C,D,X,E,F int32
var Y,G,H,Z,I,J,aa,K,L,n,N,ab,ac,ad,ae,h int32
var o,af,O,ag,ah,ai,aj,ak,al,am,P,an,ao,ap,aq,ar int32
var as,at,au,av,aw,f,ax,ay,az,Q,aA,R,aB,aC,aD int32
var aE,aF,aG,aH,aI int64
_=aq
S=m.G0
b=S-16
m.G0=b
e= *_i32(a,uint32(l0)+28)
i= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+8)=0
if e<=1{goto e
}
g=Fn11462(m,e<<4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[50]))
V= *_i32(a,uint32(q)+28)
if uint32(V)<uint32(e){n= -1
goto c
}
j=0
if e==j{n=j
goto c
}
r=q+48
s=e&3
if s==0{goto f
}
k=g
l=r
t=s
g:aE= *_i64(a,uint32(l))
u=8
W= *_i32(a,uint32(l+u))
*_i32(a,uint32(k+u))=W
*_i64(a,uint32(k))=aE
v=16
w=l+v
x=k+v
y=t-1
if y!=0{k=x
l=w
t=y
goto g
}
z=x
A=w
B=e& -4
h:if uint32(e)<4{n=j
goto c
}
c=z
d=A
C=B
i:aF= *_i64(a,uint32(d))
D=8
X= *_i32(a,uint32(d+D))
*_i32(a,uint32(c+D))=X
*_i64(a,uint32(c))=aF
E=16
aG= *_i64(a,uint32(d+E))
F=24
Y= *_i32(a,uint32(d+F))
*_i32(a,uint32(c+F))=Y
*_i64(a,uint32(c+E))=aG
G=32
aH= *_i64(a,uint32(d+G))
H=40
Z= *_i32(a,uint32(d+H))
*_i32(a,uint32(c+H))=Z
*_i64(a,uint32(c+G))=aH
I=48
aI= *_i64(a,uint32(d+I))
J=56
aa= *_i32(a,uint32(d+J))
*_i32(a,uint32(c+J))=aa
*_i64(a,uint32(c+I))=aI
K= -64
L=C-4
if L!=0{c=c-K
d=d-K
C=L
goto i
}
n=j
c:if n== -1{goto j
}
ad=Fn6350(m,g+16,e-1,b+8,b+12)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto k
}
l:O= *_i32(a,uint32(b)+8)
if O!=0{goto m
}
n:Fn11415(m,g)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
e:p=0
Fn10898(m,p,2,9475992,p)
a=m.M
T=m.ExcPending
if T==0{*_i32(a,uint32(l1)+8)=2
goto b
}
a:return
f:z=g
A=r
B=e
goto h
j:N=0
Fn10898(m,N,2,9449170,N)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn11415(m,g)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
o:Fn11415(m,g)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+8)
ak= *_i32(a,uint32(b)+12)
al= *_i32(a,uint32(h))
am=int32(*_u16(a,uint32(al)+148))
if am==1{goto p
}
P= -1
q:an=Fn6956(m,h,o,aj,ak,P)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an<0{goto r
}
au= *_i32(a,uint32(h))
av=int32(*_u16(a,uint32(au)+148))
if av!=1{goto s
}
f=Fn11436(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i64(a,uint32(f)+8)=0
*_u16(a,uint32(f)+4)=uint16(o)
*_i32(a,uint32(f))=5008
ay= *_i32(a,uint32(h))
az=int32(*_u8(a,uint32(ay)+200))
*_u8(a,uint32(f)+16)=uint8(az)
Q=i-17756
aA= *_i32(a,uint32(Q))
if aA==0{goto t
}
R=i-17752
aB= *_i32(a,uint32(R))
*_i32(a,uint32(aB)+12)=f
*_i32(a,uint32(R))=f
d:aC= *_i32(a,uint32(b)+8)
Fn11415(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
k:h=i-83320
o=Fn6884(m,h,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if 0<=o{goto o
}
goto l
m:Fn11415(m,O)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto n
p:P=43
goto q
r:ap= *(*int32)(unsafe.Add(a,_consts[51]))
aq=Fn11970(m,ap,8968614,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+8)
Fn11415(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
s:Fn7003(m,l0,l1,h,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto d
t: *_i32(a,uint32(Q))=f
*_i32(a,uint32(i-17752))=f
goto d
}
func Fn7171(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,b,k,z,A,l,B,C,D,E,g,F,G,n int32
var H,I,J,o,K,c,p,L,N,d,h,O,i,P,Q,q int32
var R,j,S,T,e,U,r,s,V,f,W,t,X,Y,Z,aa int32
var u,v int32
_=Z
w= *_i32(a,uint32(l0)+28)
if w!=0{goto d
}
y= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(y-16))
if b==0{goto e
}
C=Fn11543(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto c
}
E= *_i32(a,uint32(b)+28)
if E==0{goto f
}
g= *_i32(a,uint32(b)+40)
if g&1!=0{goto g
}
n=g
h:if n==0{goto i
}
j:I=Fn13254(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=I
o= *_i32(a,uint32(b)+124)
if o==0{goto c
}
K= *_i32(a,uint32(b)+120)
c=K
p=o<<5
k:L=int32(*_u8(a,uint32(c+8)))
if L==0{goto b
}
N= *_i32(a,uint32(c+24))
d= *_i32(a,uint32(c))
h= *_i32(a,uint32(d)+4)
if h&4!=0{goto l
}
if h&16==0{goto b
}
m:i= *_i32(a,uint32(b)+40)
if i&1!=0{goto n
}
q=i
o:R= *_i32(a,uint32(d))
j=q+R<<4
S=int32(*_u8(a,uint32(j)+8))
if S==12{goto p
}
e=j
q:U= *_i32(a,uint32(d)+28)
r=int32(*_u8(a,uint32(e)+8))
if r!=0{goto r
}
s=U&33554431
s:if s!=0{goto b
}
if r==10{goto t
}
f=e
u:W=int32(*_u8(a,uint32(f)+9))
if W!=0{goto v
}
w:Y= *_i32(a,uint32(l1))
Z=Fn13286(m,Y,N,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b:u=32
v=p-u
if v!=0{c=c+u
p=v
goto k
}
c:return
d:Fn11501(m)
a=m.M
x=m.ExcPending
if x==0{return
}
a:return
e:k= *(*int32)(unsafe.Add(a,_consts[6]))
if k!=0{goto x
}
y:l=0
Fn13876(m,l,8521472,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
x:z= *_i32(a,uint32(k)+16)
A= *(*int32)(unsafe.Add(a,_consts[52]))
if z==A{goto c
}
goto y
f: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
return
g:F= *(*int32)(unsafe.Add(a,_consts[26]))
G= *_i32(a,uint32(F+g))
n=G
goto h
i:Fn13581(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto j
l:if h&16==0{goto b
}
O= *_i32(a,uint32(d)+20)
if O==b{goto m
}
goto b
n:P= *(*int32)(unsafe.Add(a,_consts[26]))
Q= *_i32(a,uint32(P+i))
q=Q
goto o
p:T= *_i32(a,uint32(j))
e=T
goto q
r:s=0
goto s
t:V= *_i32(a,uint32(e))
f=V+8
goto u
v:t= *_i32(a,uint32(f))
X= *_i32(a,uint32(t))
*_i32(a,uint32(t))=X+1
goto w
}
func Fn7284(m*base.Module,l0 int32,l1 int32){a:=m.M
var W,X,Y,v,w,Z,aa,x,ab,ac,ad,y,z,ae,e,A int32
var af,b,h,ag,d,ah,B,C,D,l,E,n,f,g,o,ai int32
var aj,F,G,H,i,j,ak,al,am,c,I,an,J,K,L,p int32
var q,N,ao,O,ap,P,r,Q,s,aq,t,ar,R,as,at,au int32
var u,S,k,av,aw,T,ax,ay,az,U,V int32
_,_=at,ay
W= *_i32(a,uint32(l0)+28)
if W!=0{goto i
}
Y= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(Y-16))
if v==0{goto j
}
ac=Fn13254(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ac
y= *(*int32)(unsafe.Add(a,_consts[53]))
z= *_i32(a,uint32(y)+20)
if z==0{goto d
}
ae= *_i32(a,uint32(y)+16)
e=ae
A=z<<5
k:af=int32(*_u8(a,uint32(e+8)))
if af!=0{goto l
}
m:U=32
V=A-U
if V!=0{e=e+U
A=V
goto k
}
d:return
i:Fn11501(m)
a=m.M
X=m.ExcPending
if X==0{return
}
a:return
j:w= *(*int32)(unsafe.Add(a,_consts[6]))
if w!=0{goto n
}
o:x=0
Fn13876(m,x,8521472,x)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return
n:Z= *_i32(a,uint32(w)+16)
aa= *(*int32)(unsafe.Add(a,_consts[52]))
if Z==aa{goto d
}
goto o
l:b= *_i32(a,uint32(e))
h= *_i32(a,uint32(e+24))
ag=m.G0
d=ag-16
m.G0=d
ah=int32(*_u8(a,uint32(b)))
if ah!=1{goto b
}
B= *_i32(a,uint32(b)+364)
if B==0{goto b
}
C= *_i32(a,uint32(B)+20)
D= *_i32(a,uint32(v)+20)
l=0
E=int32(*_u8(a,uint32(C)))
if E==l{i=D
j=l
goto c
}
n=C+1
f=D
g=E
p:o=int32(*_u8(a,uint32(f)))
if o==0{goto q
}
if g==o{goto e
}
ai=Fn37838(m,g)
a=m.M
aj=Fn37838(m,o)
a=m.M
if ai==aj{goto e
}
i=f
j=g
c:ak=Fn37838(m,j)
a=m.M
al=int32(*_u8(a,uint32(i)))
am=Fn37838(m,al)
a=m.M
if ak-am!=0{goto b
}
c= *_i32(a,uint32(h)+16)
I= *_i32(a,uint32(b)+4)
an= *_i32(a,uint32(I)+16)
if c!=an{t=h
goto f
}
J=20
K=I+J
L=h+J
if K==L{goto r
}
if c==0{goto g
}
p=K
q=L
N=c
s:ao=int32(*_u8(a,uint32(p)))
O=int32(*_u8(a,uint32(ao)+uint32(_consts[54])))
ap=int32(*_u8(a,uint32(q)))
P=int32(*_u8(a,uint32(ap)+uint32(_consts[54])))
if O==P{goto t
}
s=O-P
h:if s!=0{t=h
goto f
}
aq= *_i32(a,uint32(b)+4)
t=aq
f:ar= *_i32(a,uint32(b)+16)
if ar&268435456!=0{goto u
}
R=27996664
v:as= *_i32(a,uint32(R))
at=Fn11547(m,d,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
u= *_i32(a,uint32(d))
*_i32(a,uint32(u-8))=0
*_i32(a,uint32(u-16))=b
*_i32(a,uint32(u-12))=b
S= *_i32(a,uint32(d))
k= *_i32(a,uint32(b)+4)
*_i32(a,uint32(S)+32)=k
av=int32(*_u8(a,uint32(k)+4))
if av&64!=0{goto w
}
aw= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aw+1
T=262
x: *_i32(a,uint32(S)+40)=T
ax= *_i32(a,uint32(l1))
ay=Fn13286(m,ax,t,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b:m.G0=d+16
goto m
y:i=G
j=l
goto c
q:i=f
j=g
goto c
e:F=1
G=f+F
H=int32(*_u8(a,uint32(n)))
if H!=0{n=n+F
f=G
g=H
goto p
}
goto y
r:s=0
goto h
g:s=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto h
t:r=1
Q=N-r
if Q!=0{p=p+r
q=q+r
N=Q
goto s
}
goto g
u:R=27996660
goto v
w:T=6
goto x
}
func Fn7774(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,b,E,r,F,e,G,f,c,H,l,g,I,s,J,n int32
var o,t,u,v,h,w,i,x,K,j,y,L,z,N,O,p int32
var P,Q,R,S,T,U,k,V,W,A,B,X,d,Y,Z,q int32
var C,aa,ab,ac int32
_=T
D=m.G0
b=D-144
m.G0=b
*_i32(a,uint32(b)+12)=128
E= *_i32(a,uint32(l0)+28)
if E!=1{goto f
}
f=l0+48
c= *(*int32)(unsafe.Add(a,_consts[55]))
H=int32(*_u8(a,uint32(l0)+56))
if H==8{goto g
}
p=c
h:if p==0{goto i
}
Q= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,Q+20,0,f)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=b+144
return
f:r=1
Fn11502(m,r,r)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
G=m.ExcPending
if G==0{goto b
}
a:return
j:S= *(*int32)(unsafe.Add(a,_consts[55]))
T=Fn11547(m,l1,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
k= *_i32(a,uint32(l1))
V= *_i32(a,uint32(y))
W= *_i32(a,uint32(j-20))
if W!=0{goto k
}
A=24576
l:B=Fn14025(m,V,b+16,b+12,A)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(k-32))=B
if B<0{goto m
}
*_i64(a,uint32(k-24))=4294967296
ac=int32(*_u16(a,uint32(b)+16))
*_i32(a,uint32(k-28))=ac
goto b
g:l= *_i32(a,uint32(f))
if c==0{j=l
goto d
}
g= *_i32(a,uint32(l)+16)
if g==c{j=l
goto d
}
I=int32(*_u8(a,uint32(c)+16))
if I&1!=0{goto n
}
v=g
o:h= *_i32(a,uint32(v)+8)
w=base.B2i32(h==c)
if h==c{i=w
goto c
}
if h!=0{v=h
goto o
}
i=w
c:x=i
p:if x==0{goto q
}
K= *_i32(a,uint32(f))
j=K
d:y=j-32
L= *_i32(a,uint32(y))
if 0<=L{goto j
}
z=0
Fn11514(m,z,1,9049039,z)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
q:O= *(*int32)(unsafe.Add(a,_consts[55]))
p=O
goto h
n:s= *_i32(a,uint32(g)+312)
if s==0{goto r
}
J= *_i32(a,uint32(g)+328)
n=J
o=s-1
s:t= *_i32(a,uint32(n))
u=base.B2i32(t==c)
if t==c{i=u
goto c
}
if o!=0{n=n+4
o=o-1
goto s
}
i=u
goto c
r:x=0
goto p
i:Fn11503(m,9,1,0,18,f)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
k:A=8192
goto l
m:d= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[57]))=d
*_i32(a,uint32(k-24))=d
if d==6{goto e
}
if d==26{goto e
}
if d<= -10001{goto t
}
Z=Fn37789(m,d)
a=m.M
q=Z
u:if q!=0{goto v
}
C=9844351
w: *_i32(a,uint32(b)+8)=C
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=8723780
Fn10898(m,0,2,8631619,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
e:Fn13803(m,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
t:Y=Fn14059(m,-10000-d)
a=m.M
q=Y
goto u
v:C=q
goto w
}
func Fn7775(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,e,D,q,E,f,F,g,b,G,k,h,H,r,I,l int32
var n,s,t,u,i,v,j,w,J,c,x,K,y,L,N,o int32
var O,P,Q,R,S,T,z,U,A,V,W,X,Y,Z,d,aa int32
var ab,p,B,ac int32
C=m.G0
e=C-16
m.G0=e
D= *_i32(a,uint32(l0)+28)
if D!=1{goto g
}
g=l0+48
b= *(*int32)(unsafe.Add(a,_consts[55]))
G=int32(*_u8(a,uint32(l0)+56))
if G==8{goto h
}
o=b
i:if o==0{goto j
}
P= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,P+20,0,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=e+16
return
g:q=1
Fn11502(m,q,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
F=m.ExcPending
if F==0{goto b
}
a:return
k:R=int32(*_u8(a,uint32(c-8)))
if R==0{goto c
}
S= *(*int32)(unsafe.Add(a,_consts[8]))
T= *(*int32)(unsafe.Add(a,_consts[9]))
z=Fn13506(m,c-16,0,S,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if z==0{goto c
}
A=0
V=Fn11214(m,z,1,A,A)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V== -1{goto c
}
*_i32(a,uint32(c-20))=0
*_i32(a,uint32(l1)+8)=3
goto b
h:k= *_i32(a,uint32(g))
if b==0{c=k
goto e
}
h= *_i32(a,uint32(k)+16)
if h==b{c=k
goto e
}
H=int32(*_u8(a,uint32(b)+16))
if H&1!=0{goto l
}
u=h
m:i= *_i32(a,uint32(u)+8)
v=base.B2i32(i==b)
if i==b{j=v
goto d
}
if i!=0{u=i
goto m
}
j=v
d:w=j
n:if w==0{goto o
}
J= *_i32(a,uint32(g))
c=J
e:x=c-32
K= *_i32(a,uint32(x))
if 0<=K{goto k
}
y=0
Fn11514(m,y,1,9049039,y)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
o:N= *(*int32)(unsafe.Add(a,_consts[55]))
o=N
goto i
l:r= *_i32(a,uint32(h)+312)
if r==0{goto p
}
I= *_i32(a,uint32(h)+328)
l=I
n=r-1
q:s= *_i32(a,uint32(l))
t=base.B2i32(s==b)
if s==b{j=t
goto d
}
if n!=0{l=l+4
n=n-1
goto q
}
j=t
goto d
p:w=0
goto n
j:Fn11503(m,9,1,0,18,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
c:X= *_i32(a,uint32(x))
Y=Fn10951(m,X,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto r
}
d= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[57]))=d
*_i32(a,uint32(c-24))=d
if d==6{goto f
}
if d==26{goto f
}
if d<= -10001{goto s
}
ab=Fn37789(m,d)
a=m.M
p=ab
t:if p!=0{goto u
}
B=9844351
v: *_i32(a,uint32(e)+8)=B
*_i32(a,uint32(e)+4)=d
*_i32(a,uint32(e))=8971364
Fn10898(m,0,2,8631619,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
goto b
r: *_i32(a,uint32(c-20))=0
*_i32(a,uint32(l1)+8)=3
goto b
s:aa=Fn14059(m,-10000-d)
a=m.M
p=aa
goto t
u:B=p
goto v
}
func Fn7776(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,e,D,q,E,f,F,g,b,G,k,h,H,r,I,l int32
var n,s,t,u,i,v,j,w,J,c,x,K,y,L,N,o int32
var O,P,Q,R,S,T,z,U,A,V,W,X,Y,Z,d,aa int32
var ab,p,B,ac int32
C=m.G0
e=C-16
m.G0=e
D= *_i32(a,uint32(l0)+28)
if D!=1{goto g
}
g=l0+48
b= *(*int32)(unsafe.Add(a,_consts[55]))
G=int32(*_u8(a,uint32(l0)+56))
if G==8{goto h
}
o=b
i:if o==0{goto j
}
P= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,P+20,0,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=e+16
return
g:q=1
Fn11502(m,q,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
F=m.ExcPending
if F==0{goto b
}
a:return
k:R=int32(*_u8(a,uint32(c-8)))
if R==0{goto c
}
S= *(*int32)(unsafe.Add(a,_consts[8]))
T= *(*int32)(unsafe.Add(a,_consts[9]))
z=Fn13506(m,c-16,0,S,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if z==0{goto c
}
A=1
V=Fn11214(m,z,A,A,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V== -1{goto c
}
*_i32(a,uint32(c-20))=1
*_i32(a,uint32(l1)+8)=3
goto b
h:k= *_i32(a,uint32(g))
if b==0{c=k
goto e
}
h= *_i32(a,uint32(k)+16)
if h==b{c=k
goto e
}
H=int32(*_u8(a,uint32(b)+16))
if H&1!=0{goto l
}
u=h
m:i= *_i32(a,uint32(u)+8)
v=base.B2i32(i==b)
if i==b{j=v
goto d
}
if i!=0{u=i
goto m
}
j=v
d:w=j
n:if w==0{goto o
}
J= *_i32(a,uint32(g))
c=J
e:x=c-32
K= *_i32(a,uint32(x))
if 0<=K{goto k
}
y=0
Fn11514(m,y,1,9049039,y)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
o:N= *(*int32)(unsafe.Add(a,_consts[55]))
o=N
goto i
l:r= *_i32(a,uint32(h)+312)
if r==0{goto p
}
I= *_i32(a,uint32(h)+328)
l=I
n=r-1
q:s= *_i32(a,uint32(l))
t=base.B2i32(s==b)
if s==b{j=t
goto d
}
if n!=0{l=l+4
n=n-1
goto q
}
j=t
goto d
p:w=0
goto n
j:Fn11503(m,9,1,0,18,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
c:X= *_i32(a,uint32(x))
Y=Fn10951(m,X,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto r
}
d= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[57]))=d
*_i32(a,uint32(c-24))=d
if d==6{goto f
}
if d==26{goto f
}
if d<= -10001{goto s
}
ab=Fn37789(m,d)
a=m.M
p=ab
t:if p!=0{goto u
}
B=9844351
v: *_i32(a,uint32(e)+8)=B
*_i32(a,uint32(e)+4)=d
*_i32(a,uint32(e))=8971437
Fn10898(m,0,2,8631619,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
goto b
r: *_i32(a,uint32(c-20))=1
*_i32(a,uint32(l1)+8)=3
goto b
s:aa=Fn14059(m,-10000-d)
a=m.M
p=aa
goto t
u:B=p
goto v
}
func Fn8295(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,l,x,y,e,n,z,A,B,h,C,o,f,D,p int32
var g,E,F,G,H,q,i,b,c,r,I,J,s,t,u,v int32
var K,L,w,d int32
var N,O,P,Q,R,S,T,U,V,W,X,Y int64
j=1
k= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(l0)+16)
if uint32(k)<uint32(l+j){goto b
}
h=l
c:C= *_i32(a,uint32(l0)+20)
o=C|2
*_i32(a,uint32(l0)+20)=o
if h==0{goto d
}
f=h
e:D= *_i32(a,uint32(l0))
p=1
g=int32(uint32(f-p)>>(uint(p)%32))
E= *_i32(a,uint32(l0)+28)
F= *_i32(a,uint32(l0)+12)
G=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,D+g*E,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if 0<=G{r=f
goto f
}
q= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+28)
b=q+i*g
c=q+f*i
if i==32{goto g
}
R= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+8)=R
S= *_i64(a,uint32(b))
*_i64(a,uint32(c))=S
h:if g!=0{f=g
goto e
}
r=0
f:I= *_i32(a,uint32(l0)+16)
J= *_i32(a,uint32(l0)+20)
s=r
t=J
u=I+1
i: *_i32(a,uint32(l0)+16)=u
v=t& -3
*_i32(a,uint32(l0)+20)=v
K= *(*int32)(unsafe.Add(a,_consts[6]))
if K!=0{goto j
}
k:L= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l0)+28)
d=L+w*s
if w==32{goto l
}
X= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(d)+8)=X
Y= *_i64(a,uint32(l1))
*_i64(a,uint32(d))=Y
return
b:x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+28)
e=y*k
n=Fn11467(m,x,2,e,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0))=n
if e!=0{goto m
}
n:A= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=A<<1
B= *_i32(a,uint32(l0)+16)
h=B
goto c
a:return
m:base.MemoryFill(m,n+e,int32(0),e)
goto n
d:s=0
t=o
u=j
goto i
g:N= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+24)=N
O= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+16)=O
P= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+8)=P
Q= *_i64(a,uint32(b))
*_i64(a,uint32(c))=Q
goto h
j: *_i32(a,uint32(l0)+20)=v|1
goto k
l:T= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(d)+24)=T
U= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(d)+16)=U
V= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(d)+8)=V
W= *_i64(a,uint32(l1))
*_i64(a,uint32(d))=W
return
}
func Fn8324(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,J,b,o,K,p,L,q,N,r,s,t,u,O,d,c int32
var P,Q,R,S,T,v,U,V,w,W,x,X,y,z,g,Y int32
var A,k,e,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,B int32
var al,am,C,an,D,ao,E,F,h,ap,G,l,f,aq,ar,as int32
var at,au,av,H,I,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH int32
var i,aI,aJ,j,aK,aL int64
_,_,_,_,_,_=S,ac,aj,at,aA,aG
n=0
J=m.G0
b=J-80
m.G0=b
o=1
K= *_i32(a,uint32(l0)+28)
if K!=o{goto i
}
q=l0+48
N=int32(*_u8(a,uint32(l0)+56))
if N==7{goto j
}
r=q
s=9
t=6
u=1
k:Fn11503(m,s,u,0,t,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=b+80
return
j:d= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(q))
P= *_i32(a,uint32(c)+24)
if P!=2{goto l
}
i=0
v=0
U=int32(*_u8(a,uint32(c)+8))
if U&4!=0{goto m
}
x= *_i32(a,uint32(c)+16)
X= *_i32(a,uint32(c)+12)
y= *_i32(a,uint32(x+(X|base.I32_wrap_i64(i))<<2))
if y== -1{k=v
goto c
}
z=y
n:g=z+x
aJ= *_i64(a,uint32(g)+16)
if aJ!=i{goto e
}
Y= *_i32(a,uint32(g)+24)
if Y!=0{goto e
}
e=g
f:if e!=0{goto o
}
p:aa= *_i32(a,uint32(d)+16)
ab= *_i32(a,uint32(aa)+4)
*_i32(a,uint32(b))=ab
ac=Fn11991(m,0,0,8522588,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
i:p=1
Fn11502(m,p,p)
a=m.M
L=m.ExcPending
if L==0{r=n
s=o
t=n
u=0
goto k
}
a:return
l:Q= *_i32(a,uint32(d)+16)
R= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(b)+64)=R
S=Fn11991(m,0,0,8522588,b- -64)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
q:ae= *_i32(a,uint32(e))
Fn11546(m,d,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(a,_consts[6]))
if ag!=0{goto r
}
j=1
B=0
al=int32(*_u8(a,uint32(c)+8))
if al&4!=0{goto s
}
D= *_i32(a,uint32(c)+16)
ao= *_i32(a,uint32(c)+12)
E= *_i32(a,uint32(D+(ao|base.I32_wrap_i64(j))<<2))
if E== -1{l=B
goto d
}
F=E
t:h=F+D
aL= *_i64(a,uint32(h)+16)
if aL!=j{goto g
}
ap= *_i32(a,uint32(h)+24)
if ap!=0{goto g
}
f=h
h:if f!=0{goto u
}
v:ar= *_i32(a,uint32(d)+16)
as= *_i32(a,uint32(ar)+4)
*_i32(a,uint32(b)+16)=as
at=Fn11991(m,0,0,8522588,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
c:e=k
goto f
m:aI=int64(*_u32(a,uint32(c)+20))
if uint64(i)<uint64(aI){goto w
}
x:e=0
goto f
w:V= *_i32(a,uint32(c)+16)
w=V+base.I32_wrap_i64(i)<<4
W=int32(*_u8(a,uint32(w)+8))
if W!=0{k=w
goto c
}
goto x
y:k=v
goto c
e:A= *_i32(a,uint32(g)+12)
if A!= -1{z=A
goto n
}
goto y
o:Z=int32(*_u8(a,uint32(e)+8))
if Z==7{goto q
}
goto p
r:ah= *_i32(a,uint32(d)+16)
ai= *_i32(a,uint32(ah)+4)
*_i32(a,uint32(b)+48)=ai
aj=Fn11991(m,0,0,8522588,b+48)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
z:av= *_i32(a,uint32(f))
H=16
I=d-H
aw=Fn8325(m,av,I,l0+H,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto A
}
aC= *(*int32)(unsafe.Add(a,_consts[6]))
if aC!=0{goto b
}
aD= *_i32(a,uint32(I))
aE=int32(*_u8(a,uint32(aD)+20))
if aE&1==0{goto b
}
aF= *(*int32)(unsafe.Add(a,_consts[58]))
aG=Fn11970(m,aF,9477748,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
d:f=l
goto h
s:aK=int64(*_u32(a,uint32(c)+20))
if uint64(j)<uint64(aK){goto B
}
C:f=0
goto h
B:am= *_i32(a,uint32(c)+16)
C=am+base.I32_wrap_i64(j)<<4
an=int32(*_u8(a,uint32(C)+8))
if an!=0{l=C
goto d
}
goto C
D:l=B
goto d
g:G= *_i32(a,uint32(h)+12)
if G!= -1{F=G
goto t
}
goto D
u:aq=int32(*_u8(a,uint32(f)+8))
if aq==7{goto z
}
goto v
A:ay= *_i32(a,uint32(d)+16)
az= *_i32(a,uint32(ay)+4)
*_i32(a,uint32(b)+32)=az
aA=Fn11991(m,0,0,8522588,b+32)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
goto b
}
func Fn8416(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,d,o,p,b,q,j,r,s,t,u,v,w,e,x,f int32
var y,z,k,A,g,B,h,C,D,l,E,c,F,G,H int32
var i int64
_=v
n=m.G0
d=n-16
m.G0=d
o= *_i32(a,uint32(l0)+28)
if o!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(b-56))
if q== -1{goto d
}
i= *_i64(a,uint32(b-48))
if i&15==0{goto e
}
if i&2!=0{goto f
}
if i&4!=0{goto g
}
c= *_i32(a,uint32(b-40))
if c!=0{goto h
}
*_i32(a,uint32(l1)+8)=6
H= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(l1))=H
a:m.G0=d+16
return
c:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{goto a
}
b:return
d:j=0
Fn13876(m,j,9057933,j)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
e:s= *_i32(a,uint32(b)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(d))=t
u= *(*int32)(unsafe.Add(a,_consts[38]))
v=Fn11991(m,u,0,9516261,d)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
f:e= *_i32(a,uint32(b-80))
x= *_i32(a,uint32(b-76))
f= *_i32(a,uint32(b-72))
*_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1)+4)=x
*_i32(a,uint32(l1))=e
if f&65280!=0{goto i
}
k=f
j:if k&255==6{goto a
}
Fn13646(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto a
i:y= *_i32(a,uint32(e))
*_i32(a,uint32(e))=y+1
z=int32(*_u8(a,uint32(l1)+8))
k=z
goto j
g:g= *_i32(a,uint32(b-96))
B= *_i32(a,uint32(b-92))
h= *_i32(a,uint32(b-88))
*_i32(a,uint32(l1)+8)=h
*_i32(a,uint32(l1)+4)=B
*_i32(a,uint32(l1))=g
if h&65280!=0{goto k
}
l=h
l:if l&255==6{goto a
}
Fn13646(m,l1)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto a
k:C= *_i32(a,uint32(g))
*_i32(a,uint32(g))=C+1
D=int32(*_u8(a,uint32(l1)+8))
l=D
goto l
h: *_i32(a,uint32(l1))=c
F=int32(*_u8(a,uint32(c)+4))
if F&64==0{G= *_i32(a,uint32(c))
*_i32(a,uint32(c))=G+1
*_i32(a,uint32(l1)+8)=262
goto a
}
*_i32(a,uint32(l1)+8)=6
goto a
}
func Fn8856(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,q,O,r,P,d,s,Q,t,R,e,u,v,w,b,f int32
var x,g,y,z,h,i,j,A,B,C,k,D,l,S,T,E int32
var n,F,G,o,H,I int32
var J,U,K,p,V,L,W,X,Y,N int64
c= *(*int32)(unsafe.Add(a,_consts[59]))
if c!=0{goto g
}
h:d= *(*int32)(unsafe.Add(a,_consts[60]))
if d!=0{goto i
}
j:if l0!=0{goto k
}
l:return
g:q= *_i32(a,uint32(c)+4)
if q&64!=0{goto a
}
O= *_i32(a,uint32(c))
r=O-1
*_i32(a,uint32(c))=r
if r!=0{goto a
}
if q&128!=0{goto m
}
Fn11415(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
a: *(*int32)(unsafe.Add(a,_consts[59]))=0
goto h
m:Fn38023(m,c)
a=m.M
goto a
d:return
i:s= *_i32(a,uint32(d)+4)
if s&64!=0{goto b
}
Q= *_i32(a,uint32(d))
t=Q-1
*_i32(a,uint32(d))=t
if t!=0{goto b
}
if s&128!=0{goto n
}
Fn11415(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
b: *(*int32)(unsafe.Add(a,_consts[60]))=0
goto j
n:Fn38023(m,d)
a=m.M
goto b
k:if l1!=0{goto o
}
n=0
p:F=n<<2
G= *_i32(a,uint32(F)+uint32(_consts[61]))
if G!=0{goto q
}
e: *_i32(a,uint32(F)+uint32(_consts[61]))=0
I=n+1
if I!=1024{n=I
goto p
}
*(*int64)(unsafe.Add(a,_consts[62]))=0
goto l
o:if l2==0{goto r
}
e=l1
J=2166136261
s:U=int64(*_i8(a,uint32(e)))
K=U^J*16777619
u=e+1
if uint32(u)<uint32(l1+l2){e=u
J=K
goto s
}
p=K
t:v=base.I32_wrap_i64(p)&1023<<2
w= *_i32(a,uint32(v)+uint32(_consts[61]))
if w!=0{goto u
}
v:return
r:p=2166136261
goto t
u:f=w
g=v+28095864
b=f
x=g
w:V= *_i64(a,uint32(b))
if p!=V{goto c
}
y=int32(*_u16(a,uint32(b)+32))
if l2!=y{goto c
}
z= *_i32(a,uint32(b)+8)
h=0
if l2==h{l=h
goto f
}
i=l1
j=z
A=l2
x:B=int32(*_u8(a,uint32(i)))
C=int32(*_u8(a,uint32(j)))
if B==C{goto y
}
l=B-C
f:if l!=0{goto c
}
L=base.I64_extend_i32_u(y)
S= *_i32(a,uint32(b)+16)
*_i32(a,uint32(x))=S
T= *_i32(a,uint32(b)+12)
if T==z{goto z
}
X= *(*int64)(unsafe.Add(a,_consts[62]))
Y=int64(*_u16(a,uint32(b)+34))
N=X-(L+Y)-42
A: *(*int64)(unsafe.Add(a,_consts[62]))=N
Fn38023(m,b)
a=m.M
B:goto v
c:E= *_i32(a,uint32(b)+16)
if E!=0{f=E
g=b+16
b=f
x=g
goto w
}
goto B
y:k=1
D=A-k
if D!=0{i=i+k
j=j+k
A=D
goto x
}
l=h
goto f
z:W= *(*int64)(unsafe.Add(a,_consts[62]))
N=W-L-41
goto A
q:o=G
C:H= *_i32(a,uint32(o)+16)
Fn38023(m,o)
a=m.M
if H!=0{o=H
goto C
}
goto e
goto e
}
func Fn9176(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,ad,b,C,D,ae,af,E,ag,ah,ai,f,aj,ak,n,F int32
var o,G,r,al,g,am,H,an,s,ao,ap,h,c,aq,I,t int32
var i,d,u,v,ar,w,as,x,at,J,K,au,p,y,L,N int32
var O,av,aw,P,ax,ay,Q,az,R,S,aA,aB,T,aC,aD,U int32
var aE,V,W,aF,X,q,z,aG,j,aH,Y,aI,A,aJ,aK,k int32
var B int32
var Z,aa,aL,aM,l,aN,ab,aO,ac int64
e=0
Z=0
ad=m.G0
b=ad-48
m.G0=b
*_i32(a,uint32(b)+44)=e
aa=16
if l4==e{goto k
}
C=8658246
D=8477697
ae= *_i32(a,uint32(l4)+8)
af=Fn37997(m,C)
a=m.M
E=Fn13251(m,ae,C,af)
a=m.M
if E==0{goto l
}
ag= *_i32(a,uint32(E))
ah=Fn37997(m,D)
a=m.M
ai=Fn13251(m,ag,D,ah)
a=m.M
f=ai
m:if f==0{l=aa
n=e
goto c
}
aj=int32(*_u8(a,uint32(f)+8))
if aj==4{goto n
}
aM=Fn13641(m,f,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
l=aM
n=1
c:F=8390833
o=b+44
if l1!=0{r=l1
goto f
}
G= *_i32(a,uint32(o))
if G!=0{r=G
goto f
}
h=0
d:if h==0{B=e
goto g
}
c=h
o:if l2!=0{goto p
}
ab=Z
q:if l3!=0{goto r
}
ac=Z
s:if base.B2i32(ab!=l)&base.B2i32(ac!=l)==0{goto t
}
u:I=Fn37997(m,c)
a=m.M
if I!=0{goto v
}
O=c
w:av=0
*_u8(a,uint32(O))=uint8(av)
if l2==0{goto h
}
aw=int32(*_u16(a,uint32(l0)+80))
P=Fn11126(m,c,0,aw&1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if P!=0{goto x
}
Q= *_i32(a,uint32(l0)+116)
if Q!=0{goto y
}
R=0
z: *_i32(a,uint32(b)+16)=c
S=0
Fn11192(m,S,R,8,2,S,22,9520805,b+16)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
h:if l3==0{goto i
}
aB=int32(*_u16(a,uint32(l0)+80))
T=Fn11126(m,c,0,aB&1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if T!=0{goto A
}
U= *_i32(a,uint32(l0)+116)
if U!=0{goto B
}
V=0
C: *_i32(a,uint32(b))=c
W=0
Fn11192(m,W,V,8,2,W,22,9520805,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
i:X=8390833
q=b+44
z= *_i32(a,uint32(q))
if z!=0{goto D
}
k=0
e:if k!=0{c=k
goto o
}
B=0
g:m.G0=b+48
return B
k:l=aa
n=e
goto c
l:f=0
goto m
n:aL= *_i64(a,uint32(f))
l=aL
n=1
goto c
a:return 0
f:al=Fn38005(m,r,F)
a=m.M
g=al+r
am=int32(*_u8(a,uint32(g)))
if am==0{goto E
}
an=Fn37992(m,g,F)
a=m.M
s=an+g
ao=int32(*_u8(a,uint32(s)))
if ao!=0{goto F
}
*_i32(a,uint32(o))=0
h=g
goto d
E:H=0
*_i32(a,uint32(o))=H
h=H
goto d
F:ap=0
*_u8(a,uint32(s))=uint8(ap)
*_i32(a,uint32(o))=s+1
h=g
goto d
p:aN= *_i64(a,uint32(l0)+16)
ab=aN
goto q
r:aO= *_i64(a,uint32(l0)+40)
ac=aO
goto s
t:if n!=0{goto G
}
*_i64(a,uint32(b)+32)=16
Fn13870(m,8192,9006588,b+32)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto u
G:B= -1
goto g
v:t=I
i=c
d=c
H:u=t-1
v=int32(*_u8(a,uint32(d)))
if v==43{goto I
}
if uint32(u)<2{goto b
}
if v!=37{goto b
}
w=int32(*_u8(a,uint32(d)+1))
as=Fn37837(m,w)
a=m.M
if as==0{goto b
}
x=int32(*_u8(a,uint32(d)+2))
at=Fn37837(m,x)
a=m.M
if at==0{goto b
}
J=6
K=9
au=int32(uint32(x)>>(uint(J)%32))*K+(x&15|(int32(uint32(w)>>(uint(J)%32))*K+w)<<4)
*_u8(a,uint32(i))=uint8(au)
p=t-3
y=d+2
j:L=1
N=i+L
if p!=0{t=p
i=N
d=y+L
goto H
}
O=N
goto w
I:ar=32
*_u8(a,uint32(i))=uint8(ar)
p=u
y=d
goto j
b: *_u8(a,uint32(i))=uint8(v)
p=u
y=d
goto j
x:Fn11132(m,l0+8,P)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto h
y:az= *_i32(a,uint32(Q)+20)
R=az
goto z
A:Fn11132(m,l0+32,T)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto i
B:aE= *_i32(a,uint32(U)+20)
V=aE
goto C
D:aG=Fn38005(m,z,X)
a=m.M
j=aG+z
aH=int32(*_u8(a,uint32(j)))
if aH==0{goto J
}
aI=Fn37992(m,j,X)
a=m.M
A=aI+j
aJ=int32(*_u8(a,uint32(A)))
if aJ!=0{goto K
}
*_i32(a,uint32(q))=0
k=j
goto e
J:Y=0
*_i32(a,uint32(q))=Y
k=Y
goto e
K:aK=0
*_u8(a,uint32(A))=uint8(aK)
*_i32(a,uint32(q))=A+1
k=j
goto e
}
func Fn9274(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,Z,j,aa,p,q,D,ab,r,s,ac,f,t,b,g,h int32
var ad,u,ae,E,F,G,H,v,af,I,J,k,l,n,o,K int32
var L,N,O,P,Q,R,c,d,w,S,x,y,z,T,U,V int32
var A,W,B,X,e,i,ag,Y,ah int32
_=af
C=0
Z=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if Z==C{goto f
}
j=l0+l1-1
g:if uint32(j)<uint32(l0){goto h
}
aa=int32(*_u8(a,uint32(j)))
p=j-1
if aa==47{j=p
goto g
}
q=p+2
D=p+1
if uint32(D)<=uint32(l0){c=l0
d=q
goto a
}
r=D
i:s=r-1
ac=int32(*_u8(a,uint32(s)))
if ac!=47{goto j
}
c=r
d=q
a:w=d-c
if l2==0{e=w
goto b
}
if uint32(w)<=uint32(l3){e=w
goto b
}
S=d-l3
x=0
if l3==x{B=x
goto c
}
y=S
z=l2
T=l3
k:U=int32(*_u8(a,uint32(y)))
V=int32(*_u8(a,uint32(z)))
if U==V{goto l
}
B=U-V
c:if B!=0{goto m
}
X=S
n:e=X-c
b:i=Fn11462(m,(e+28)&-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto o
}
*_i32(a,uint32(i)+16)=e
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
Y=i+20
if e!=0{goto p
}
q:ah=0
*_u8(a,uint32(Y+e))=uint8(ah)
return i
r:f=l0
t=l1
b=l0
g=C
h=l0
s:ad=int32(*_u8(a,uint32(b)))
if ad==0{goto d
}
u=Fn37901(m,0,b,t)
a=m.M
switch u{case 0:N=f
O=b
P=g
Q=h
goto t
case 1:goto u
default:}
if u<0{goto v
}
I=u
w:if g!=0{goto x
}
J=b
y:k=J
l=I
n=h
o=1
e:K=b+l
L=t-l
if L!=0{f=k
t=L
b=K
g=o
h=n
goto s
}
N=k
O=K
P=o
Q=n
t:if P==1{goto z
}
R=Q
A:c=N
d=R
goto a
f:if l1!=0{goto r
}
c=l0
d=l0
goto a
h:ab= *(*int32)(unsafe.Add(a,_consts[28]))
return ab
j:if uint32(l0)<uint32(s){r=s
goto i
}
c=l0
d=q
goto a
d:if g!=0{goto B
}
G=b
C:H=1
k=G
l=H
n=h
o=H
goto e
u:ae=int32(*_u8(a,uint32(b)))
if ae!=47{goto d
}
E=1
if g==E{goto D
}
F=h
E:k=f
l=E
n=F
o=0
goto e
D:F=b
goto E
B:G=f
goto C
v:v=0
af=Fn37901(m,v,v,v)
a=m.M
I=1
goto w
x:J=f
goto y
z:R=O
goto A
l:A=1
W=T-A
if W!=0{y=y+A
z=z+A
T=W
goto k
}
B=x
goto c
m:X=d
goto n
o:return 0
p:base.MemoryCopy(m,Y,c,e)
goto q
}
func Fn9308(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,C,d,n,o,D,g,E,F,p,q,G,e,h,H,I int32
var r,s,J,i,K,t,u,L,N,O,c,b,P,j,v,Q int32
var R,S,k,f,T,U,V,W,w,x,y,z,A,B,X int32
l=0
C=m.G0
d=C-256
m.G0=d
n= *_i32(a,uint32(l0)+28)
if uint32(n-3)<=4294967293{goto e
}
g=l0+48
E=int32(*_u8(a,uint32(l0)+56))
if E==6{goto f
}
p=1
q=Fn11520(m,g,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if q==0{w=g
x=p
goto c
}
e=q
g:if n==1{goto h
}
h=l0- -64
H=int32(*_u8(a,uint32(l0)+72))
if H==6{goto i
}
r=2
s=Fn11520(m,h,r)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if s==0{w=h
x=r
goto c
}
i=s
j:K= *_i32(a,uint32(i)+16)
t=i+20
u=K
k:L= *_i32(a,uint32(e)+16)
if L==0{goto l
}
Fn9251(m,t,u,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c= *_i32(a,uint32(e)+16)
b=Fn11462(m,(c+28)&-8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
j=b+20
if c!=0{goto m
}
n:v=j+c
Q=0
*_u8(a,uint32(v))=uint8(Q)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
R=int32(*_u8(a,uint32(b)+20))
S=int32(*_u8(a,uint32(R)+uint32(_consts[64])))
*_u8(a,uint32(b)+20)=uint8(S)
if c<2{goto b
}
k=j
o:f=k+1
T=int32(*_u8(a,uint32(k)))
U=int32(*_u8(a,uint32(d+T)))
if U!=0{goto p
}
q:if uint32(f)<uint32(v-1){k=f
goto o
}
b:m.G0=d+256
return
d:Fn11503(m,y,A,0,B,z)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
e:o=1
Fn11502(m,o,2)
a=m.M
D=m.ExcPending
if D==0{y=o
z=l
A=l
B=0
goto d
}
a:return
c:y=9
z=w
A=x
B=4
goto d
f:F= *_i32(a,uint32(g))
e=F
goto g
h:t=9718194
u=6
goto k
i:I= *_i32(a,uint32(h))
i=I
goto j
l: *_i32(a,uint32(l1)+8)=6
N= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(l1))=N
goto b
m:base.MemoryCopy(m,j,e+20,c)
goto n
p:V=int32(*_u8(a,uint32(f)))
W=int32(*_u8(a,uint32(V)+uint32(_consts[64])))
*_u8(a,uint32(f))=uint8(W)
goto q
}
func Fn9755(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,H,w,I,d,J,K,e,L,f,N,x,g,O,h,P int32
var y,i,Q,z,j,R,c,A,B,S,k,T,C,l,U,D int32
var V,n,W,E,o,X,F,p,q,Y,r,Z,aa,s,ab,t int32
var ac,G,ad,u,ae,b int32
v=0
if uint32(l2)<=uint32(l1){b=v
goto a
}
H=int32(*_u8(a,uint32(l1)))
w=H-48
switch w{case 0:goto c
case 1:goto d
case 2:goto e
case 3,4,5,6,7,8,9:goto f
default:b=v
}
a:return b
f:aa=w&255
s=int32(*_u8(a,uint32(l0)))
if uint32(s)<=2{goto g
}
h:t=l1+1
if uint32(l2)<=uint32(t){b=l2
goto a
}
ac=int32(*_u8(a,uint32(t)))
G=ac-48
if 9<uint32(G&255){b=t
goto a
}
ad=G&255
u=int32(*_u8(a,uint32(l0)))
if uint32(u)<=2{goto i
}
j:b=l1+2
goto a
e:z=2
j=int32(*_u8(a,uint32(l0)))
if uint32(j)<=uint32(z){goto k
}
l:c=l1+1
if uint32(l2)<=uint32(c){goto m
}
A=int32(*_u8(a,uint32(c)))
B=A-48
switch B{case 0,1,2,3,4:goto n
case 5:goto o
case 6,7,8,9:goto p
default:b=c
goto a
}
d:K=1
e=int32(*_u8(a,uint32(l0)))
if uint32(e)<=2{goto q
}
r:f=l1+1
if uint32(l2)<=uint32(f){goto s
}
N=int32(*_u8(a,uint32(f)))
x=(N-48)&255
if 9<uint32(x){b=f
goto a
}
g=int32(*_u8(a,uint32(l0)))
if uint32(g)<=2{goto t
}
u:h=l1+2
if uint32(l2)<=uint32(h){b=l2
goto a
}
P=int32(*_u8(a,uint32(h)))
y=(P-48)&255
if 9<uint32(y){b=h
goto a
}
i=int32(*_u8(a,uint32(l0)))
if uint32(i)<=2{goto v
}
w:return l1+3
c:I=0
d=int32(*_u8(a,uint32(l0)))
if uint32(d)<=2{goto x
}
y:return l1+1
x:J=d+1
*_u8(a,uint32(l0))=uint8(J)
*_u8(a,uint32(l0+d)+1)=uint8(I)
goto y
q:L=e+1
*_u8(a,uint32(l0))=uint8(L)
*_u8(a,uint32(l0+e)+1)=uint8(K)
goto r
s:return l2
t:O=g+1
*_u8(a,uint32(l0))=uint8(O)
*_u8(a,uint32(l0+g)+1)=uint8(x)
goto u
v:Q=i+1
*_u8(a,uint32(l0))=uint8(Q)
*_u8(a,uint32(l0+i)+1)=uint8(y)
goto w
k:R=j+1
*_u8(a,uint32(l0))=uint8(R)
*_u8(a,uint32(l0+j)+1)=uint8(z)
goto l
m:return l2
b:Y=q&255
r=int32(*_u8(a,uint32(l0)))
if uint32(r)<=2{goto z
}
A:return c+p
p:p=1
q=B
goto b
o:V=5
n=int32(*_u8(a,uint32(l0)))
if uint32(n)<=2{goto B
}
C:E=2
o=l1+E
if uint32(l2)<=uint32(o){b=l2
goto a
}
X=int32(*_u8(a,uint32(o)))
F=X-48
if uint32(F&255)<6{p=E
q=F
goto b
}
b=o
goto a
n:S=(A-48)&255
k=int32(*_u8(a,uint32(l0)))
if uint32(k)<=2{goto D
}
E:C=2
l=l1+C
if uint32(l2)<=uint32(l){b=l2
goto a
}
U=int32(*_u8(a,uint32(l)))
D=U-48
if uint32(D&255)<10{p=C
q=D
goto b
}
b=l
goto a
D:T=k+1
*_u8(a,uint32(l0))=uint8(T)
*_u8(a,uint32(l0+k)+1)=uint8(S)
goto E
B:W=n+1
*_u8(a,uint32(l0))=uint8(W)
*_u8(a,uint32(l0+n)+1)=uint8(V)
goto C
z:Z=r+1
*_u8(a,uint32(l0))=uint8(Z)
*_u8(a,uint32(l0+r)+1)=uint8(Y)
goto A
g:ab=s+1
*_u8(a,uint32(l0))=uint8(ab)
*_u8(a,uint32(l0+s)+1)=uint8(aa)
goto h
i:ae=u+1
*_u8(a,uint32(l0))=uint8(ae)
*_u8(a,uint32(l0+u)+1)=uint8(ad)
goto j
}
func Fn9887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,Q,R,S,i,s,T,t,u,v,U,V,W,X,Y,Z int32
var w,f,g,b,x,j,d,y,aa,ab,ac,z,ad,k,l,n int32
var A,B,C,o,D,p,E,ae,af,F,e,G,H,I,J,K int32
var ag,h,c,L,q,N,ah,O,P,ai int32
r=0
Q=m.G0
R=m.G4
if Q-R<65536{goto c
}
S=m.G0
m.G0=S-32
if l1!=0{goto d
}
X= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(l0)+12)
Z=base.I32_rem_u_s(int32(-1237862857),Y)
w=X+Z<<2
f=r
g=0
e:b= *_i32(a,uint32(w))
x= *_i32(a,uint32(b))
if x!=0{goto f
}
g:e=Fn38022(m,16)
a=m.M
if l1!=0{goto h
}
H=0
I=r
J=1
i: *_i32(a,uint32(e)+4)=I
*_i32(a,uint32(e)+8)=H
*_i32(a,uint32(e)+12)=J
*_i32(a,uint32(e))=l3
K= *_i32(a,uint32(b)+4)
if K==0{goto j
}
h=K
k:c=Fn38022(m,12)
a=m.M
*_i32(a,uint32(c))=e
L= *_i32(a,uint32(b)+12)
if L==0{goto l
}
*_i32(a,uint32(c)+4)=h
q= *_i32(a,uint32(h)+8)
*_i32(a,uint32(c)+8)=q
if q!=0{goto m
}
N=b
n: *_i32(a,uint32(N)+4)=c
*_i32(a,uint32(h)+8)=c
o: *_i32(a,uint32(b)+12)=L+1
ah= *_i32(a,uint32(l0)+16)
O=1
*_i32(a,uint32(l0)+16)=ah+O
P=O
p:ai=m.G0
m.G0=ai+32
return P
c:base.Wasm_trap_unreachable()
for{}
d:if l2==0{goto q
}
i=l1
s=5381
r:T=int32(*_i8(a,uint32(i)))
t=T^s*33
u=i+1
if uint32(u)<uint32(l1+l2){i=u
s=t
goto r
}
v=t
s:U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(l0)+12)
W=base.I32_rem_u_s(v,V)
w=U+W<<2
f=l2
g=l1
goto e
q:v=5381
goto s
f:j=x
t:d= *_i32(a,uint32(j))
y= *_i32(a,uint32(d)+12)
if l1==0{goto u
}
if y==1{goto a
}
ab= *_i32(a,uint32(d)+8)
if f!=ab{goto a
}
ac=int32(*_u8(a,uint32(g)))
z= *_i32(a,uint32(d)+4)
ad=int32(*_u8(a,uint32(z)))
if ac!=ad{goto a
}
k=0
if f==k{p=k
goto b
}
l=g
n=z
A=f
v:B=int32(*_u8(a,uint32(l)))
C=int32(*_u8(a,uint32(n)))
if B==C{goto w
}
p=B-C
b:if p!=0{goto a
}
x:E= *_i32(a,uint32(l0)+4)
if E!=0{goto y
}
z: *_i32(a,uint32(d))=l3
P=1
goto p
a:F= *_i32(a,uint32(j)+8)
if F!=0{j=F
goto t
}
goto g
u:if y==0{goto a
}
aa= *_i32(a,uint32(d)+4)
if aa==g{goto x
}
goto a
w:o=1
D=A-o
if D!=0{l=l+o
n=n+o
A=D
goto v
}
p=k
goto b
y:ae= *_i32(a,uint32(d))
m.T0[E].(func(*base.Module,int32))(m,ae)
a=m.M
af=m.ExcPending
if af==0{goto z
}
return 0
h:G=Fn38022(m,l2)
a=m.M
if l2!=0{goto A
}
B:H=l2
I=G
J=0
goto i
A:base.MemoryCopy(m,G,l1,l2)
goto B
j:ag= *_i32(a,uint32(b)+4)
h=ag
goto k
l: *_i64(a,uint32(c)+4)=0
*_i32(a,uint32(b))=c
*_i32(a,uint32(b)+4)=c
goto o
m:N=q
goto n
}
func Fn10157(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,u,h,v,w,i,x,y,z,A,j,c,k,B int32
var l,n,C,D,E,o,F,G,g,H,I,J,K,L,N,p int32
var O,P,d,Q,R,S,T,U,V,W,X,q,r,Y,s,Z int32
var t,aa,ab int32
var ac int64
_=y
e=m.G0
b=e+ -64
m.G0=b
f= *_i32(a,uint32(l1))
if f==0{goto b
}
u= *_i32(a,uint32(l0))
h= *_i32(a,uint32(f)+8)
v=Fn37990(m,h,8574157)
a=m.M
if v==0{goto b
}
w=Fn37990(m,h,9214356)
a=m.M
if w==0{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[50]))
if i==0{goto c
}
x=int32(*_u8(a,uint32(i)+26))
if x&16!=0{goto c
}
y=Fn12041(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:A= *(*int32)(unsafe.Add(a,_consts[65]))
j= *(*int32)(unsafe.Add(a,_consts[50]))
if j==0{goto d
}
c=j
g:k= *_i32(a,uint32(c)+12)
if k!=0{goto h
}
i:l= *_i32(a,uint32(c)+32)
if l!=0{c=l
goto g
}
d:Fn9966(m,e+-16,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[65]))=A
E=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if E!=0{g=23640456
goto e
}
o=23640464
ac= *(*int64)(unsafe.Add(a,_consts[67]))
if ac!=1{g=o
goto e
}
F= *(*int32)(unsafe.Add(a,_consts[68]))
if F== -1{goto j
}
k:g=o
e:H=int32(*_u8(a,uint32(b)+56))
if H==0{goto l
}
if u!=0{goto m
}
p=0
O=Fn9978(m,e+-16,p,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=O
n:if d==0{goto o
}
T= *_i32(a,uint32(f)+8)
U= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+36)=U
*_i32(a,uint32(b)+32)=T
V= *_i32(a,uint32(g))
Fn9948(m,l2,V,e+-32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(d)+12)
q=X-1
*_i32(a,uint32(d)+12)=q
if q==0{goto p
}
f:Y=int32(*_u8(a,uint32(b)+57))
if Y==0{goto b
}
s= *_i32(a,uint32(b)+48)
Z= *_i32(a,uint32(s))
t=Z-1
*_i32(a,uint32(s))=t
if t!=0{goto b
}
aa= *_i32(a,uint32(b)+48)
Fn13802(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:m.G0=b- -64
return
a:return
q: *(*int32)(unsafe.Add(a,_consts[69]))=c
if c!=0{goto r
}
n=0
s: *(*int32)(unsafe.Add(a,_consts[70]))=n
C= *_i32(a,uint32(c)+36)
*(*int32)(unsafe.Add(a,_consts[65]))=C
goto d
h:B=int32(*_u8(a,uint32(k)))
if B!=1{goto q
}
goto i
r:n=c+16
goto s
j:G=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[68]))=G
goto k
l:I= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b))=I
J= *_i32(a,uint32(g)+4)
Fn9948(m,l2,J,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
m:L=Fn9976(m,e+-16,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d=L
goto n
o:Q= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+16)=Q
R= *_i32(a,uint32(g)+4)
Fn9948(m,l2,R,e+-48)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto f
p:r= *_i32(a,uint32(d)+8)
if r!=0{goto t
}
u:Fn38023(m,d)
a=m.M
goto f
t:Fn38023(m,r)
a=m.M
goto u
}
func Fn10987(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,c,s,t,u,v,w,b,h,g,x,y,z,A int32
var B,C,D,i,j,k,E,F,G,H,I,J,K,l,L,e int32
var N,n,O,d,o,P,Q,R int32
var f int64
_,_,_,_=y,C,G,I
p=m.G0
q=m.G4
if p-q<65536{goto g
}
r=m.G0
c=r-16
m.G0=c
s= *_i32(a,uint32(l0)+28)
if s!=0{goto h
}
u= *(*int32)(unsafe.Add(a,_consts[71]))
if u==0{goto i
}
w=m.G0
b=w-48
m.G0=b
h= -1
g= *(*int32)(unsafe.Add(a,_consts[71]))
if g==0{d=h
goto b
}
x=int32(*_u8(a,uint32(g)+4))
if x&32==0{d=h
goto b
}
f=0
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=4
y=Fn10965(m,g,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+32)
if A==0{goto d
}
B= *_i32(a,uint32(b)+40)
if B==0{goto d
}
C=28086616
D= *(*int32)(unsafe.Add(a,_consts[72]))
*(*int32)(unsafe.Add(a,_consts[72]))=D-1
i= *_i32(a,uint32(b)+40)
j= *_i32(a,uint32(b)+32)
k= *(*int32)(unsafe.Add(a,_consts[73]))
if k&1048576!=0{goto j
}
if k&2!=0{goto e
}
F= *(*int32)(unsafe.Add(a,_consts[74]))
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,j,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e:I=Fn13753(m,28086616,28086632)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d:K=int32(*_u8(a,uint32(b)+28))
if K&1==0{goto f
}
l= *_i32(a,uint32(b)+16)
if l==0{goto f
}
Fn11415(m,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+16)=0
f:e=0
N=int32(*_u8(a,uint32(b)+44))
if N&1==e{d=e
goto b
}
n= *_i32(a,uint32(b)+32)
if n==0{d=e
goto b
}
Fn11415(m,n)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=e
b:m.G0=b+48
if d!=0{goto k
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=c+16
return
g:base.Wasm_trap_unreachable()
for{}
h:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto c
}
a:return
i:Fn10898(m,8786758,8,8828726,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
j:Fn10963(m,j,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto e
k:o= *(*int32)(unsafe.Add(a,_consts[71]))
P= *_i32(a,uint32(o))
Q= *_i32(a,uint32(o)+8)
*_i32(a,uint32(c)+4)=Q
*_i32(a,uint32(c))=P+20
Fn10898(m,8786758,8,9535682,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn11931(m*base.Module,l0 int32){a:=m.M
var b,t,u,j,v,k,w,x,e,y,z,l,A,f,B,C int32
var n,D,c,E,F,o,G,H,I,J,K,L,i,N,p,g int32
var O,P,q,h,Q,R,r,d,S,T,s,U,V,W int32
b= *_i32(a,uint32(l0))
t=int32(*_u8(a,uint32(b)+12))
if t&1==0{goto j
}
L=int32(*_u8(a,uint32(b)+9))
if L==0{goto h
}
i= *_i32(a,uint32(b))
N= *_i32(a,uint32(i))
p=N-1
*_i32(a,uint32(i))=p
if p!=0{goto h
}
Fn38023(m,i)
a=m.M
h:g= *_i32(a,uint32(b)+16)
if g==0{goto b
}
O=int32(*_u8(a,uint32(g)+4))
if O&64!=0{goto b
}
P= *_i32(a,uint32(g))
q=P-1
*_i32(a,uint32(g))=q
if q!=0{goto b
}
Fn38023(m,g)
a=m.M
b:h= *_i32(a,uint32(b)+20)
if h==0{goto c
}
Q=int32(*_u8(a,uint32(h)+4))
if Q&64!=0{goto c
}
R= *_i32(a,uint32(h))
r=R-1
*_i32(a,uint32(h))=r
if r!=0{goto c
}
Fn38023(m,h)
a=m.M
c:d= *_i32(a,uint32(b)+24)
if d==0{goto d
}
S=int32(*_u8(a,uint32(d)+4))
if S&64!=0{goto d
}
T= *_i32(a,uint32(d))
s=T-1
*_i32(a,uint32(d))=s
if s!=0{goto d
}
Fn13313(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=int32(*_u8(a,uint32(d)+4))
if V&128!=0{goto k
}
Fn11415(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d:Fn38023(m,b)
a=m.M
return
j:u=int32(*_u8(a,uint32(b)+9))
if u==0{goto i
}
j= *_i32(a,uint32(b))
v= *_i32(a,uint32(j))
k=v-1
*_i32(a,uint32(j))=k
if k!=0{goto i
}
w= *_i32(a,uint32(b))
Fn13802(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i:e= *_i32(a,uint32(b)+16)
if e==0{goto e
}
y=int32(*_u8(a,uint32(e)+4))
if y&64!=0{goto e
}
z= *_i32(a,uint32(e))
l=z-1
*_i32(a,uint32(e))=l
if l!=0{goto e
}
Fn11415(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e:f= *_i32(a,uint32(b)+20)
if f==0{goto f
}
B=int32(*_u8(a,uint32(f)+4))
if B&64!=0{goto f
}
C= *_i32(a,uint32(f))
n=C-1
*_i32(a,uint32(f))=n
if n!=0{goto f
}
Fn11415(m,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f:c= *_i32(a,uint32(b)+24)
if c==0{goto g
}
E=int32(*_u8(a,uint32(c)+4))
if E&64!=0{goto g
}
F= *_i32(a,uint32(c))
o=F-1
*_i32(a,uint32(c))=o
if o!=0{goto g
}
Fn13313(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_u8(a,uint32(c)+4))
if H&128!=0{goto l
}
Fn11415(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g:Fn11415(m,b)
a=m.M
K=m.ExcPending
if K==0{return
}
a:return
l:Fn38023(m,c)
a=m.M
Fn11415(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
k:Fn38023(m,d)
a=m.M
Fn38023(m,b)
a=m.M
return
}
func Fn11972(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var o,b,p,q,g,c,h,r,s,t,u,v,w,x,d,i int32
var y,z,A,B,C,D,E,F,j,G,e,k,H,l,n,I int32
var J,K,L,N,O,P,f int32
var Q,R int64
o=m.G0
b=o-16
m.G0=b
if l1==0{goto c
}
*_i32(a,uint32(b))=l1
p=int32(*_u8(a,uint32(l1)+4))
if p&64==0{goto f
}
g=6
g: *_i32(a,uint32(b)+8)=g
c= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(c)+16)
r= *_i32(a,uint32(h)+320)
if r!=0{goto h
}
Fn13804(m,c+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+40)=g
*_i32(a,uint32(c)+32)=l1
i:x= *(*int32)(unsafe.Add(a,_consts[6]))
if x==0{goto c
}
f= -1
b:m.G0=b+16
return f
c:if l2==0{goto d
}
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=l2
d= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(d)+16)
y= *_i32(a,uint32(i)+320)
if y!=0{goto j
}
Fn13804(m,d- -64)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+72)=E
Q= *_i64(a,uint32(b))
*_i64(a,uint32(d)+64)=Q
k:F= *(*int32)(unsafe.Add(a,_consts[6]))
if F==0{goto d
}
f= -1
goto b
f:q= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=q+1
g=262
goto g
h:s= *(*int32)(unsafe.Add(a,_consts[19]))
t= *_i32(a,uint32(s)+112)
Fn11630(m,h,c,t,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn13803(m,b)
a=m.M
v=m.ExcPending
if v==0{goto i
}
a:return 0
d:if l3==0{goto e
}
j= *_i32(a,uint32(l3))
G= *_i32(a,uint32(j))
*_i32(a,uint32(j))=G+1
e= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(e)+16)
H= *_i32(a,uint32(k)+320)
if H!=0{goto l
}
Fn13804(m,e+128)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
R= *_i64(a,uint32(l3))
O= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(e)+136)=O
*_i64(a,uint32(e)+128)=R
m:P= *(*int32)(unsafe.Add(a,_consts[6]))
if P==0{goto e
}
f= -1
goto b
j:z= *(*int32)(unsafe.Add(a,_consts[19]))
A= *_i32(a,uint32(z)+108)
Fn11630(m,i,d,A,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn13803(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto k
e:f=0
goto b
l:l= *(*int32)(unsafe.Add(a,_consts[75]))
if l!=0{goto n
}
n=k
o:I= *(*int32)(unsafe.Add(a,_consts[19]))
J= *_i32(a,uint32(I)+104)
Fn11630(m,n,e,J,l3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn13803(m,l3)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto m
n:n=l
goto o
}
func Fn12155(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,v,f,w,c,b,j,x,k,y,z,l,A,B,n,C int32
var D,E,o,d,F,p,g,G,q,H,r,I,J,s,K,L int32
var N,O,P,h,Q,t,R,u,S,T,U,e int32
_=N
i= *_i32(a,uint32(l1)+4)
v= *_i32(a,uint32(l1)+8)
f=l0+v
w=int32(*_u8(a,uint32(f)+8))
if w==6{goto d
}
*_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(l1)+12)
N=Fn13677(m,l0+L,i,f)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *_i32(a,uint32(l1)+8)
h=l0+P
Q=int32(*_u8(a,uint32(h)+9))
if Q==0{goto c
}
t= *_i32(a,uint32(h))
R= *_i32(a,uint32(t))
u=R-1
*_i32(a,uint32(t))=u
if u!=0{goto c
}
S= *_i32(a,uint32(h))
Fn13802(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
c:U= *_i32(a,uint32(l0))
e=U
a:return e+28
d:c= *_i32(a,uint32(i))
b= *_i32(a,uint32(f))
j= *_i32(a,uint32(b)+16)
if j==0{goto e
}
C= *_i32(a,uint32(b)+4)
D= *_i32(a,uint32(c)+4)
E= *_i32(a,uint32(c)+16)
o=E+j
d=Fn11462(m,(o+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(d)+16)=o
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d))=1
p=d+20
g= *_i32(a,uint32(c)+16)
if g!=0{goto f
}
g:G= *_i32(a,uint32(b)+16)
q=G+1
if q!=0{goto h
}
i: *_i32(a,uint32(d)+4)=C&D&512|22
H= *_i32(a,uint32(l1)+12)
r=l0+H
*_i32(a,uint32(r))=d
*_i32(a,uint32(r)+8)=262
I=int32(*_u8(a,uint32(b)+4))
if I&64!=0{e=l1
goto a
}
J= *_i32(a,uint32(b))
s=J-1
*_i32(a,uint32(b))=s
if s!=0{e=l1
goto a
}
j:Fn11415(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
e=l1
goto a
e:x= *_i32(a,uint32(l1)+12)
k=l0+x
*_i32(a,uint32(k))=c
y=int32(*_u8(a,uint32(c)+4))
if y&64!=0{goto k
}
z= *_i32(a,uint32(c))
*_i32(a,uint32(c))=z+1
l=262
l: *_i32(a,uint32(k)+8)=l
A=int32(*_u8(a,uint32(b)+4))
if A&64!=0{e=l1
goto a
}
B= *_i32(a,uint32(b))
n=B-1
*_i32(a,uint32(b))=n
if n==0{goto j
}
e=l1
goto a
k:l=6
goto l
b:return 0
f:base.MemoryCopy(m,p,c+20,g)
goto g
h:base.MemoryCopy(m,p+g,b+20,q)
goto i
}
func Fn12268(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,w,x,b,y,i,z,A,c,B,C,j,D,E,F int32
var G,q,H,d,e,I,J,f,k,K,r,L,N,s,O,P int32
var Q,g,R,S,h,l,T,t,U,V,n,W,u,X,v,Y int32
var Z,aa int32
*_i32(a,uint32(l0))=l1
o= *_i32(a,uint32(l1)+8)
p=l0+o
w=int32(*_u8(a,uint32(p)+8))
if w==0{goto e
}
b=p
f:y= *_i32(a,uint32(l1)+4)
i=l0+y
z=int32(*_u8(a,uint32(i)+8))
if z==12{goto g
}
c=i
h:B=int32(*_u8(a,uint32(c)+9))
if B==0{g=c
goto c
}
C=int32(*_u8(a,uint32(c)+8))
if C==10{goto i
}
d=c
j:e= *_i32(a,uint32(d))
I=int32(*_u8(a,uint32(b)+8))
if I==10{goto k
}
f=b
l:k= *_i32(a,uint32(f))
K= *_i32(a,uint32(f)+4)
r= *_i32(a,uint32(f)+8)
*_i32(a,uint32(d)+8)=r
*_i32(a,uint32(d)+4)=K
*_i32(a,uint32(d))=k
if r&65280!=0{goto m
}
n:N= *_i32(a,uint32(e))
s=N-1
*_i32(a,uint32(e))=s
if s==0{goto o
}
P= *_i32(a,uint32(e)+4)
if P&-1008!=0{goto a
}
Fn13207(m,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
a:V= *_i32(a,uint32(l1)+4)
n=l0+V
W=int32(*_u8(a,uint32(n)+9))
if W==0{goto d
}
u= *_i32(a,uint32(n))
X= *_i32(a,uint32(u))
v=X-1
*_i32(a,uint32(u))=v
if v!=0{goto d
}
Y= *_i32(a,uint32(n))
Fn13802(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
d:aa= *_i32(a,uint32(l0))
return aa+28
e:Fn12090(m,o,l0)
a=m.M
x=m.ExcPending
if x==0{b=28089048
goto f
}
b:return 0
g:A= *_i32(a,uint32(i))
c=A
goto h
c:R=int32(*_u8(a,uint32(b)+8))
if R==10{goto p
}
h=b
q:l= *_i32(a,uint32(h))
T= *_i32(a,uint32(h)+4)
t= *_i32(a,uint32(h)+8)
*_i32(a,uint32(g)+8)=t
*_i32(a,uint32(g)+4)=T
*_i32(a,uint32(g))=l
if t&65280==0{goto a
}
U= *_i32(a,uint32(l))
*_i32(a,uint32(l))=U+1
goto a
i:j= *_i32(a,uint32(c))
D= *_i32(a,uint32(j)+24)
if D!=0{goto r
}
q=j+8
H=int32(*_u8(a,uint32(j)+17))
if H==0{g=q
goto c
}
d=q
goto j
r:E= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(E)+4)
Fn12093(m,c,b,8,int32(uint32(F)>>31))
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto a
k:J= *_i32(a,uint32(b))
f=J+8
goto l
m:L= *_i32(a,uint32(k))
*_i32(a,uint32(k))=L+1
goto n
o:Fn13802(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto a
p:S= *_i32(a,uint32(b))
h=S+8
goto q
}
func Fn12562(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,c,r,e,s,b,t,f,g,u,h,v,w,x,y,i int32
var z,A,B,C,j,k,D,E,F,l,G,H,I,J,K,n int32
var L,N,o,O,P,Q,R,S,T,U,V,p,W,d int32
_=A
q=m.G0
c=q-16
m.G0=c
r= *_i32(a,uint32(l0))
e= *_i32(a,uint32(r)+16)
s= *_i32(a,uint32(e)+296)
b=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,e,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[6]))
if f!=0{goto f
}
g=b
g:if g==0{goto h
}
*_i64(a,uint32(b)+72)=0
j= *_i32(a,uint32(b)+64)
k= *_i32(a,uint32(j)+20)
if k!=0{goto i
}
l=j
j:G= *_i32(a,uint32(l)+4)
H=m.T0[G].(func(*base.Module,int32)int32)(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[6]))
if J==0{goto k
}
K= *_i32(a,uint32(b))
n=K-1
*_i32(a,uint32(b))=n
if n!=0{goto l
}
Fn13596(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d:U= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l3+U)+8)=0
d=1
b:m.G0=c+16
return d
a:return 0
f:g=0
goto g
h:if b!=0{goto m
}
i=f
n:if i==0{goto o
}
p:C= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l3+C)+8)=0
d=1
goto b
m:u= *_i32(a,uint32(b))
h=u-1
*_i32(a,uint32(b))=h
if h==0{goto q
}
w= *_i32(a,uint32(b)+4)
if w&-1008!=0{goto e
}
Fn13207(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e:y= *(*int32)(unsafe.Add(a,_consts[6]))
i=y
goto n
q:Fn13596(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto e
o:z= *_i32(a,uint32(e)+4)
*_i32(a,uint32(c))=z
A=Fn11991(m,0,0,8642025,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto p
k: *_i64(a,uint32(b)+72)= -1
V= *_i32(a,uint32(l2)+12)
p=l3+V
*_i32(a,uint32(p)+8)=776
*_i32(a,uint32(p))=b
W= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l3+W)+12)= -1
d=base.B2i32(H!=0)
goto b
l:S= *_i32(a,uint32(b)+4)
if S&-1008!=0{goto d
}
Fn13207(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto d
r:N= *_i32(a,uint32(b))
o=N-1
*_i32(a,uint32(b))=o
if o==0{goto s
}
P= *_i32(a,uint32(b)+4)
if P&-1008!=0{goto c
}
Fn13207(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c:R= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l3+R)+8)=0
d=1
goto b
i:m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[6]))
if E!=0{goto r
}
F= *_i32(a,uint32(b)+64)
l=F
goto j
s:Fn13596(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
goto c
}
func Fn12710(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,c,u,v,f,h,w,x,l,y,d,i,b,z int32
var A,j,B,C,D,e,E,F,g,G,H,I,J,K,n,L int32
var N,o,O,P,k,Q,p,R,q,S,T,U int32
var V int64
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
c=t-16
m.G0=c
*_i32(a,uint32(l0))=l1
u= *_i32(a,uint32(l1)+8)
v= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
f= *_i32(a,uint32(l0)+16)
h=l0+u
w=int32(*_u8(a,uint32(h)+8))
if w==6{goto f
}
l=Fn13655(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=l
i=l
g:b=l0+v
z= *_i32(a,uint32(f)+20)
A= *_i32(a,uint32(z)+36)
j=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,i,5,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if j==0{goto h
}
K=int32(*_u8(a,uint32(j)+8))
switch K{case 0:goto i
default:n=j
case 15:goto j
}
k: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=n
b:if d==0{goto c
}
L=int32(*_u8(a,uint32(d)+4))
if L&64!=0{goto c
}
N= *_i32(a,uint32(d))
o=N-1
*_i32(a,uint32(d))=o
if o!=0{goto c
}
Fn11415(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c:P= *_i32(a,uint32(l1)+8)
k=l0+P
Q=int32(*_u8(a,uint32(k)+9))
if Q==0{goto d
}
p= *_i32(a,uint32(k))
R= *_i32(a,uint32(p))
q=R-1
*_i32(a,uint32(p))=q
if q!=0{goto d
}
S= *_i32(a,uint32(k))
Fn13802(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d:U= *_i32(a,uint32(l0))
m.G0=c+16
return U+28
e:base.Wasm_trap_unreachable()
for{}
f:x= *_i32(a,uint32(h))
d=0
i=x
goto g
a:return 0
h:C= *_i32(a,uint32(f)+20)
D= *_i32(a,uint32(C)+20)
e=m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,i,5,c,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b==e{goto l
}
J= *(*int32)(unsafe.Add(a,_consts[6]))
if J==0{n=e
goto k
}
*_i32(a,uint32(b)+8)=15
goto b
l:F=int32(*_u8(a,uint32(e)+8))
if F!=10{goto b
}
g= *_i32(a,uint32(e))
G= *_i32(a,uint32(g))
if G!=1{goto b
}
V= *_i64(a,uint32(g)+8)
H= *_i32(a,uint32(g)+16)
*_i32(a,uint32(e)+8)=H
*_i64(a,uint32(e))=V
Fn11458(m,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
i: *_i32(a,uint32(b)+8)=1
goto b
j: *_i32(a,uint32(b)+8)=15
goto b
}
func Fn12869(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,l,F,G,b,H,I,g,J,n,K,o,L,N,O,P int32
var Q,d,R,p,S,h,i,q,r,s,e,t,f,u,c,T int32
var j,U,v,V,w,W,X,Y,Z,x,aa,y,ab,ac,z,A int32
var ad,ae,af,B,C,ag,D,ah,ai,k int32
_,_=ab,ae
*_i32(a,uint32(l0))=l1
E= *_i32(a,uint32(l1)+4)
l=l0+E
F=int32(*_u8(a,uint32(l)+8))
if F!=8{c=0
goto c
}
G= *_i32(a,uint32(l1)+8)
b=Fn12035(m,0,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if b==0{goto h
}
Q= *_i32(a,uint32(l))
d= *_i32(a,uint32(Q)+16)
if b==d{c=1
goto c
}
R=int32(*_u8(a,uint32(b)+16))
if R&1!=0{goto i
}
s=d
j:e= *_i32(a,uint32(s)+8)
t=base.B2i32(e==b)
if e==b{f=t
goto b
}
if e!=0{s=e
goto j
}
f=t
b:u=f
k:c=u
c:T= *_i32(a,uint32(l1)+4)
j=l0+T
U=int32(*_u8(a,uint32(j)+9))
if U==0{goto d
}
v= *_i32(a,uint32(j))
V= *_i32(a,uint32(v))
w=V-1
*_i32(a,uint32(v))=w
if w!=0{goto d
}
W= *_i32(a,uint32(j))
Fn13802(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d:Y= *(*int32)(unsafe.Add(a,_consts[6]))
if Y!=0{goto l
}
x=int32(*_u8(a,uint32(l1)+27))
if x!=18{goto m
}
if c!=0{goto n
}
ab=27830836
ac= *(*int32)(unsafe.Add(a,_consts[76]))
z=ac-1
*(*int32)(unsafe.Add(a,_consts[76]))=z
A= *_i32(a,uint32(l1)+36)
if z==0{goto o
}
p:ad=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
if ad==1{D=A
goto e
}
k=A
f:return k
a:return 0
h:I= *_i32(a,uint32(l1)+4)
g=l0+I
J=int32(*_u8(a,uint32(g)+9))
if J==0{goto g
}
n= *_i32(a,uint32(g))
K= *_i32(a,uint32(n))
o=K-1
*_i32(a,uint32(n))=o
if o!=0{goto g
}
L= *_i32(a,uint32(g))
Fn13802(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g:O= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+O)+8)=0
P= *_i32(a,uint32(l0))
return P
i:p= *_i32(a,uint32(d)+312)
if p==0{goto q
}
S= *_i32(a,uint32(d)+328)
h=S
i=p-1
r:q= *_i32(a,uint32(h))
r=base.B2i32(q==b)
if q==b{f=r
goto b
}
if i!=0{h=h+4
i=i-1
goto r
}
f=r
goto b
q:u=0
goto k
l:Z= *_i32(a,uint32(l0))
return Z
e:ah=Fn12112(m,l0,D)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
k=ah
goto f
s:if c==0{goto t
}
ae=27830836
af= *(*int32)(unsafe.Add(a,_consts[76]))
B=af-1
*(*int32)(unsafe.Add(a,_consts[76]))=B
C= *_i32(a,uint32(l1)+36)
if B==0{goto u
}
v:ag=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
if ag!=1{k=C
goto f
}
D=C
goto e
m:if x==34{goto s
}
aa= *_i32(a,uint32(l1)+12)
if c!=0{goto w
}
y=2
x: *_i32(a,uint32(l0+aa)+8)=y
return l1+28
w:y=3
goto x
n:return l1+56
o: *(*int32)(unsafe.Add(a,_consts[76]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
t:return l1+56
u: *(*int32)(unsafe.Add(a,_consts[76]))=65536
m.Gophper.Yield(m)
a=m.M
goto v
}
func Fn12968(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,b,z,l,A,B,C,n,D,o,f,e,E,F,G,H int32
var I,J,K,L,N,p,O,P,d,c,Q,q,R,h,S,T int32
var U,V,W,i,X,Y,j,Z,aa,r,s,t,ab,k,u,ac int32
var g,ad,v,w,x,ae int32
var af int64
_=J
y=m.G0
b=y-32
m.G0=b
*_i32(a,uint32(l0))=l1
z= *_i32(a,uint32(l1)+16)
l=z& -4
A=int32(*_u8(a,uint32(l1)+25))
if A!=1{goto b
}
B=int32(*_u8(a,uint32(l1)+26))
switch B{case 0:goto i
case 1:goto c
default:}
b:p=Fn12088(m,b+20,l,2,l1,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if p==0{goto d
}
P= *_i32(a,uint32(b)+20)
d=P
c=p
e:Q=int32(*_u8(a,uint32(d)+5))
if Q&28==0{j=c
goto f
}
q= *(*int32)(unsafe.Add(a,_consts[78]))
if q==0{goto j
}
h=q
k:S= *_i32(a,uint32(d)+20)
if h==S{goto l
}
T=int32(*_u8(a,uint32(d)+5))
if T&8==0{goto m
}
U= *_i32(a,uint32(d)+32)
V= *_i32(a,uint32(U)+20)
W=Fn13547(m,V,h)
a=m.M
i=W
g:if i!=0{j=c
goto f
}
X=int32(*_u8(a,uint32(c)+8))
if X==8{goto n
}
Fn12056(m,d,8411317)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d:j=28089048
f:Z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Z))=j
aa= *_i32(a,uint32(l1)+12)
w=aa
x=12
o: *_i32(a,uint32(l0+w)+8)=x
ae= *_i32(a,uint32(l0))
m.G0=b+32
return ae+28
n:r= *_i32(a,uint32(c)+8)
if r&65280==0{g=c
goto h
}
if r&255==10{goto p
}
k=c
q:u= *_i32(a,uint32(k))
ac= *_i32(a,uint32(u))
*_i32(a,uint32(u))=ac+1
g=k
h:ad= *_i32(a,uint32(g)+8)
v= *_i32(a,uint32(l1)+12)
af= *_i64(a,uint32(g))
*_i64(a,uint32(l0+v))=af
w=v
x=ad
goto o
c:D= *_i32(a,uint32(l0)+40)
o=D+l
f= *_i32(a,uint32(o+4))
if f==0{goto b
}
e= *_i32(a,uint32(o+8))
E=int32(*_u8(a,uint32(f)+8))
if E!=0{d=e
c=f
goto e
}
F= *_i32(a,uint32(e)+28)
if F&33554431==0{d=e
c=f
goto e
}
G= *_i32(a,uint32(e)+20)
H= *_i32(a,uint32(G)+4)
I= *_i32(a,uint32(e)+8)
J=Fn11837(m,I,b+28,b+24,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b))=H
L= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+4)=L
Fn13876(m,0,8726332,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto d
i:C= *_i32(a,uint32(l1)+8)
n=1
if uint32(n)<uint32(C&15-n){goto b
}
goto c
a:return 0
j:R=Fn12017(m)
a=m.M
h=R
goto k
l:i=1
goto g
m:i=0
goto g
p:s= *_i32(a,uint32(c))
t=s+8
ab=int32(*_u8(a,uint32(s)+17))
if ab==0{g=t
goto h
}
k=t
goto q
}
func Fn13307(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,e,E,k,l,f,n,F,h,i,G,g,b,o,p,q int32
var c,j,r,s,H,I,t,u,v,d,J,w,x,y,K,z int32
var A,B,C,L,N,O,P int32
var Q int64
D=m.G0
e=D-16
m.G0=e
E= *_i32(a,uint32(l0)+24)
k=1
*_i32(a,uint32(l0)+24)=E-k
l= *_i32(a,uint32(l0)+20)
f=l-k
n= *_i32(a,uint32(l0)+16)
if f!=int32(uint32(l1-n)>>4)&134217727{goto a
}
F= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+20)=f
if f==0{b=f
goto b
}
h=l<<4+n-24
i=f
c:G=int32(*_u8(a,uint32(h)))
if G!=0{b=i
goto b
}
g=i-1
*_i32(a,uint32(l0)+20)=g
if g!=0{h=h-16
i=g
goto c
}
b=g
b:o= *_i32(a,uint32(l0)+32)
if uint32(o)<uint32(b){goto d
}
p=b
e: *_i32(a,uint32(l0)+32)=p
if F&16711680==0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[79]))
if q==0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[80]))
j=12
r=q*j
s=r-j
H=base.I32_div_u_s(s,j)
if H&1==0{goto f
}
v=c
g:if uint32(s)<12{goto a
}
d=v
h:J= *_i32(a,uint32(d))
if l0==J{goto i
}
j:K= *_i32(a,uint32(d+12))
if l0==K{goto k
}
l:C=d+24
if C!=c+r{d=C
goto h
}
a:L= *_i32(a,uint32(l0)+48)
if L!=0{goto m
}
*_i32(a,uint32(l1)+8)=0
n:m.G0=e+16
return
d:p=o
goto e
f:I= *_i32(a,uint32(c))
if l0==I{goto o
}
p:v=c+12
goto g
o:t= *_i32(a,uint32(c)+4)
if uint32(t)<uint32(b){goto q
}
u=b
r: *_i32(a,uint32(c)+4)=u
goto p
q:u=t
goto r
i:w=d+4
x= *_i32(a,uint32(w))
if uint32(x)<uint32(b){goto s
}
y=b
t: *_i32(a,uint32(w))=y
goto j
s:y=x
goto t
k:z=d+16
A= *_i32(a,uint32(z))
if uint32(A)<uint32(b){goto u
}
B=b
v: *_i32(a,uint32(z))=B
goto l
u:B=A
goto v
m:N= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=0
*_i32(a,uint32(e)+8)=N
Q= *_i64(a,uint32(l1))
*_i64(a,uint32(e))=Q
O= *_i32(a,uint32(l0)+48)
m.T0[O].(func(*base.Module,int32))(m,e)
a=m.M
P=m.ExcPending
if P==0{goto n
}
return
}
func Fn13369(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,D,c,f,q,E,r,b,g,j,F,k,s,t,u,G int32
var l,d,h,v,w,H,e,x,I,J,K,L,N,y,z,n int32
var O,A,B,P,Q,R,S,T,o,U,C,p,V,W,X,Y int32
_=L
i=0
D=m.G0
c=D-16
m.G0=c
f= *_i32(a,uint32(l0)+312)
q= *_i32(a,uint32(l0)+8)
if q!=0{goto e
}
r=i
f:if f==0{n=i
goto b
}
b=0
g=f
j=i
g:F= *_i32(a,uint32(l0)+328)
k=F+b<<2
s= *_i32(a,uint32(k))
if s==0{goto h
}
if l1!=s{l=b
d=g
h=j
goto c
}
if uint32(r)<=uint32(b){goto i
}
l=b
d=g
h=1
c:v=l+1
if uint32(v)<uint32(d){b=v
g=d
j=h
goto g
}
if h==0{n=d
goto b
}
w= *_i32(a,uint32(l1)+180)
if w==0{goto d
}
H= *_i32(a,uint32(l1)+176)
e=H
x=w<<5
j:I=int32(*_u8(a,uint32(e+8)))
if I!=0{goto k
}
l:y=32
z=x-y
if z!=0{e=e+y
x=z
goto j
}
d:m.G0=c+16
return
e:E= *_i32(a,uint32(q)+312)
r=E
goto f
i:W= *_i32(a,uint32(l0)+4)
X= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c)+4)=X
*_i32(a,uint32(c))=W
Fn13872(m,64,9204635,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:if uint32(n)<uint32(f){goto m
}
A=f<<2+4
B= *_i32(a,uint32(l0)+328)
P=int32(*_u8(a,uint32(l0)))
if P==1{goto n
}
S=Fn11463(m,B,A)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
o=S
o: *_i32(a,uint32(l0)+328)=o
U= *_i32(a,uint32(l0)+312)
C=o
p=U
p: *_i32(a,uint32(l0)+312)=p+1
*_i32(a,uint32(C+p<<2))=l1
Fn13370(m,l0,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto d
h:t=g-1
*_i32(a,uint32(l0)+312)=t
u=(t-b)<<2
if u!=0{goto q
}
r:G= *_i32(a,uint32(l0)+312)
l=b-1
d=G
h=j
goto c
q:base.MemoryCopy(m,k,k+4,u)
goto r
k:J= *_i32(a,uint32(e))
K= *_i32(a,uint32(e+24))
L=Fn13362(m,l0,J,K)
a=m.M
N=m.ExcPending
if N==0{goto l
}
a:return
m:O= *_i32(a,uint32(l0)+328)
C=O
p=n
goto p
n:Q=Fn11469(m,B,A)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
o=Q
goto o
}
func Fn13823(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,Y,Z,u,aa,ab,v,ac,w,ad,x,y,f,ae,z,k int32
var g,A,c,B,af,h,C,ag,D,d,E,ah,ai,F,aj,G int32
var ak,H,I,i,al,J,l,n,K,am,an,ao,L,ap,aq,o int32
var ar,as,at,p,au,N,O,P,av,aw,Q,ax,R,ay,S,T int32
var j,az,U,q,r,V,aA,aB,aC,W,aD,aE,s,aF,aG,aH int32
var t,aI,X,aJ int32
var b,aK,aL,aM,aN,aO,aP int64
_=Z
e=28090392
Y= *(*int32)(unsafe.Add(a,_consts[81]))
*(*int32)(unsafe.Add(a,_consts[82]))=Y
Z=28090328
b=base.I64_extend_i32_u(int32(uint32(l0)>>3))
u=0
aa=int32(*(*uint8)(unsafe.Add(a,_consts[83])))
if aa&4!=0{goto m
}
w= *(*int32)(unsafe.Add(a,_consts[84]))
ad= *(*int32)(unsafe.Add(a,_consts[85]))
x= *_i32(a,uint32(w+(ad|base.I32_wrap_i64(b))<<2))
if x== -1{k=u
goto b
}
y=x
n:f=y+w
aL= *_i64(a,uint32(f)+16)
if aL!=b{goto f
}
ae= *_i32(a,uint32(f)+24)
if ae!=0{goto f
}
g=f
g:if g==0{goto a
}
A= *_i32(a,uint32(g))
c=A& -4
switch A&3-1{case 0:goto o
case 1:goto p
default:}
a:X= *(*int32)(unsafe.Add(a,_consts[81]))
*_i32(a,uint32(l1))=X
aJ= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(l2))=(aJ-X)>>4
return
b:g=k
goto g
m:aK=int64(*(*uint32)(unsafe.Add(a,_consts[86])))
if uint64(b)<uint64(aK){goto q
}
r:g=0
goto g
q:ab= *(*int32)(unsafe.Add(a,_consts[84]))
v=ab+base.I32_wrap_i64(b)<<4
ac=int32(*_u8(a,uint32(v)+8))
if ac!=0{k=v
goto b
}
goto r
s:k=u
goto b
f:z= *_i32(a,uint32(f)+12)
if z!= -1{y=z
goto n
}
goto s
o:P=0
av=int32(*_u8(a,uint32(c)+8))
if av&4!=0{goto t
}
R= *_i32(a,uint32(c)+16)
ay= *_i32(a,uint32(c)+12)
S= *_i32(a,uint32(R+(ay|base.I32_wrap_i64(b))<<2))
if S== -1{q=P
goto c
}
T=S
u:j=T+R
aP= *_i64(a,uint32(j)+16)
if aP!=b{goto h
}
az= *_i32(a,uint32(j)+24)
if az!=0{goto h
}
r=j
i:V= *(*int32)(unsafe.Add(a,_consts[82]))
aA= *(*int32)(unsafe.Add(a,_consts[87]))
if V==aA{goto v
}
W=V
w: *_i32(a,uint32(W))=r
aD= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(aD)+8)=13
aE= *(*int32)(unsafe.Add(a,_consts[82]))
s=aE+16
*(*int32)(unsafe.Add(a,_consts[82]))=s
aF= *(*int32)(unsafe.Add(a,_consts[87]))
if aF==s{goto x
}
t=s
y: *_i32(a,uint32(t)+8)=776
*_i32(a,uint32(t))=c+56
aI= *(*int32)(unsafe.Add(a,_consts[82]))
*(*int32)(unsafe.Add(a,_consts[82]))=aI+16
goto a
p:B= *_i32(a,uint32(c)+20)
if B==0{goto a
}
af= *_i32(a,uint32(c)+16)
h=af
C=B<<5
z:ag=int32(*_u8(a,uint32(h+8)))
if ag==0{goto j
}
D= *_i32(a,uint32(h))
if D&3!=1{goto j
}
d=D& -4
E=0
ah=int32(*_u8(a,uint32(d)+8))
if ah&4!=0{goto A
}
G= *_i32(a,uint32(d)+16)
ak= *_i32(a,uint32(d)+12)
H= *_i32(a,uint32(G+(ak|base.I32_wrap_i64(b))<<2))
if H== -1{l=E
goto d
}
I=H
B:i=I+G
aN= *_i64(a,uint32(i)+16)
if aN!=b{goto k
}
al= *_i32(a,uint32(i)+24)
if al!=0{goto k
}
n=i
l:K= *(*int32)(unsafe.Add(a,_consts[82]))
am= *(*int32)(unsafe.Add(a,_consts[87]))
if K==am{goto C
}
L=K
D: *_i32(a,uint32(L))=n
ap= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(ap)+8)=13
aq= *(*int32)(unsafe.Add(a,_consts[82]))
o=aq+16
*(*int32)(unsafe.Add(a,_consts[82]))=o
ar= *(*int32)(unsafe.Add(a,_consts[87]))
if ar==o{goto E
}
p=o
F: *_i32(a,uint32(p)+8)=776
*_i32(a,uint32(p))=d+56
au= *(*int32)(unsafe.Add(a,_consts[82]))
*(*int32)(unsafe.Add(a,_consts[82]))=au+16
j:N=32
O=C-N
if O!=0{h=h+N
C=O
goto z
}
goto a
d:n=l
goto l
A:aM=int64(*_u32(a,uint32(d)+20))
if uint64(b)<uint64(aM){goto G
}
H:n=0
goto l
G:ai= *_i32(a,uint32(d)+16)
F=ai+base.I32_wrap_i64(b)<<4
aj=int32(*_u8(a,uint32(F)+8))
if aj!=0{l=F
goto d
}
goto H
I:l=E
goto d
k:J= *_i32(a,uint32(i)+12)
if J!= -1{I=J
goto B
}
goto I
C:Fn13218(m,e)
a=m.M
an=m.ExcPending
if an==0{ao= *(*int32)(unsafe.Add(a,_consts[82]))
L=ao
goto D
}
e:return
E:Fn13218(m,e)
a=m.M
as=m.ExcPending
if as!=0{goto e
}
at= *(*int32)(unsafe.Add(a,_consts[82]))
p=at
goto F
c:r=q
goto i
t:aO=int64(*_u32(a,uint32(c)+20))
if uint64(b)<uint64(aO){goto J
}
K:r=0
goto i
J:aw= *_i32(a,uint32(c)+16)
Q=aw+base.I32_wrap_i64(b)<<4
ax=int32(*_u8(a,uint32(Q)+8))
if ax!=0{q=Q
goto c
}
goto K
L:q=P
goto c
h:U= *_i32(a,uint32(j)+12)
if U!= -1{T=U
goto u
}
goto L
v:Fn13218(m,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto e
}
aC= *(*int32)(unsafe.Add(a,_consts[82]))
W=aC
goto w
x:Fn13218(m,e)
a=m.M
aG=m.ExcPending
if aG!=0{goto e
}
aH= *(*int32)(unsafe.Add(a,_consts[82]))
t=aH
goto y
}
func Fn13903(m*base.Module){a:=m.M
var f,n,b,c,o,g,d,p,h,e,q,r,s,t,u,v int32
var w,x,y,z,A,i,B,C,D,E,F,G,H,j,I,J int32
var K,L,N,O,k,P,Q,R,S,T,l,U,V,W,X,Y int32
_,_,_,_,_,_=u,w,y,N,S,X
f=0
n=m.G0
b=n-96
m.G0=b
c=Fn11241(m,8748140,9137603,f,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
d=Fn11241(m,8453712,9136329,g,g,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=0
e=Fn11241(m,8636889,9136329,h,h,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c!=0{goto e
}
f:if d!=0{goto g
}
h:if e==0{goto b
}
t= *_i32(a,uint32(e)+100)
*_i32(a,uint32(e)+100)=t|512
if c==0{goto b
}
if d!=0{goto i
}
b:if c!=0{goto j
}
k:if d!=0{goto l
}
c:if e==0{goto d
}
y=Fn11207(m,e,3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d:m.G0=b+96
return
a:return
e:r= *_i32(a,uint32(c)+100)
*_i32(a,uint32(c)+100)=r|512
goto f
g:s= *_i32(a,uint32(d)+100)
*_i32(a,uint32(d)+100)=s|512
goto h
i:A=int32(*_u16(a,uint32(c)+80))
i=16
B=A|i
*_u16(a,uint32(c)+80)=uint16(B)
C= *_i32(a,uint32(c)+104)
D=int32(*_u16(a,uint32(d)+80))
E=D|i
*_u16(a,uint32(d)+80)=uint16(E)
*(*int32)(unsafe.Add(a,_consts[88]))=c
F= *_i32(a,uint32(d)+104)
G=int32(*_u16(a,uint32(e)+80))
H=G|i
*_u16(a,uint32(e)+80)=uint16(H)
j=265
*_i32(a,uint32(b)+40)=j
*_i32(a,uint32(b)+8)=j
*_i64(a,uint32(b)+72)=265
*_i32(a,uint32(b)+64)=C
*_i32(a,uint32(b)+32)=F
I= *_i32(a,uint32(e)+104)
*_i32(a,uint32(b))=I
J= *(*int32)(unsafe.Add(a,_consts[12]))
K=m.T0[J].(func(*base.Module,int32,int32,int32)int32)(m,9249501,5,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+80)=K
N=Fn11933(m,b- -64)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
k=0
*_i32(a,uint32(b)+44)=k
P= *(*int32)(unsafe.Add(a,_consts[12]))
Q=m.T0[P].(func(*base.Module,int32,int32,int32)int32)(m,9181679,6,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+48)=Q
S=Fn11933(m,b+32)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
l=0
*_i32(a,uint32(b)+12)=l
U= *(*int32)(unsafe.Add(a,_consts[12]))
V=m.T0[U].(func(*base.Module,int32,int32,int32)int32)(m,9224920,6,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+16)=V
X=Fn11933(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto d
j:u=Fn11207(m,c,3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto k
l:w=Fn11207(m,d,3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
goto c
}
func Fn14047(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,f,g,b,Q,t,u,v,R,o,e,w,d,h,x,y int32
var c,S,z,A,B,T,p,i,C,D,U,V,j,E,k,F int32
var l,W,G,X,H,Y,I,Z,q,J,K,r,s,L,aa,N int32
var O,ab,ac int32
var P int64
n=0
if l1==n{goto c
}
f=l0
g=1
i:b= *_i32(a,uint32(f))
if 0<=b{goto j
}
if uint32(g)<uint32(l1){goto d
}
c:ab=Fn14048(m,l0,l1,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto e
}
return ab
d:f=f+8
g=g+1
goto i
f:if e==w{goto c
}
d=Fn38022(m,l1<<3)
a=m.M
if d!=0{goto k
}
*(*int32)(unsafe.Add(a,_consts[56]))=48
return-1
j:if b<0{goto l
}
Q= *(*int32)(unsafe.Add(a,_consts[89]))
if Q<=b{goto m
}
t= *(*int32)(unsafe.Add(a,_consts[90]))
if t==0{goto n
}
u=t+b*20
v= *_i32(a,uint32(u))
if 0<=v{o=v
goto g
}
R=int32(*_u8(a,uint32(u)+8))
if R!=1{o=b
goto g
}
*(*int32)(unsafe.Add(a,_consts[56]))=8
o= -1
g:e=o
a:w= *_i32(a,uint32(f))
if uint32(l1)<=uint32(g){goto f
}
if e!=w{goto f
}
goto d
l:e=b
goto a
m:e=b
goto a
n:e=b
goto a
k:h=0
x=l1
o:y=h+d
P= *_i64(a,uint32(l0+h))
*_i64(a,uint32(y))=P
c=base.I32_wrap_i64(P)
if 0<=c{goto p
}
q:C=x-1
if C!=0{h=h+8
x=C
goto o
}
D=l1&3
U=Fn14048(m,d,l1,l2)
a=m.M
V=m.ExcPending
if V!=0{goto e
}
if 4<=uint32(l1){goto r
}
J=n
s:K=J<<3|6
r=d+K
s=l0+K
L=D
t:aa=int32(*_u16(a,uint32(r)))
*_u16(a,uint32(s))=uint16(aa)
N=8
O=L-1
if O!=0{r=r+N
s=s+N
L=O
goto t
}
u:Fn38023(m,d)
a=m.M
return U
p:if c<0{goto v
}
S= *(*int32)(unsafe.Add(a,_consts[89]))
if S<=c{goto w
}
z= *(*int32)(unsafe.Add(a,_consts[90]))
if z==0{goto x
}
A=z+c*20
B= *_i32(a,uint32(A))
if 0<=B{p=B
goto h
}
T=int32(*_u8(a,uint32(A)+8))
if T!=1{p=c
goto h
}
*(*int32)(unsafe.Add(a,_consts[56]))=8
p= -1
h:i=p
b: *_i32(a,uint32(y))=i
goto q
v:i=c
goto b
w:i=c
goto b
x:i=c
goto b
e:return 0
r:j=0
E=n
y:k=l0+j
F=6
l=j+d
W=int32(*_u16(a,uint32(l+F)))
*_u16(a,uint32(k+F))=uint16(W)
G=14
X=int32(*_u16(a,uint32(l+G)))
*_u16(a,uint32(k+G))=uint16(X)
H=22
Y=int32(*_u16(a,uint32(l+H)))
*_u16(a,uint32(k+H))=uint16(Y)
I=30
Z=int32(*_u16(a,uint32(l+I)))
*_u16(a,uint32(k+I))=uint16(Z)
q=E+4
if l1&-4!=q{j=j+32
E=q
goto y
}
if D==0{goto u
}
J=q
goto s
}
func Fn14245(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,v,w,e,x,y,f,j,z,k,l,A int32
var c,B,n,g,C,D,E,h,i,d,F,o,G,p,q,H int32
_=D
r=m.G0
b=r-32
m.G0=b
s=int32(*(*uint8)(unsafe.Add(a,_consts[91])))
if s==1{goto f
}
g:e= *(*int32)(unsafe.Add(a,_consts[92]))
if l0<e{goto h
}
f=e
i:if f<l0{goto j
}
A= *(*int32)(unsafe.Add(a,_consts[93]))
c=A
k: *(*int32)(unsafe.Add(a,_consts[92]))=l0
if c<=l1{i=c
goto c
}
if l1+1<c-l1{goto l
}
g=c
m:if g<=l1{i=g
goto c
}
n:Fn14242(m,9844194)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=28158412
E= *(*int32)(unsafe.Add(a,_consts[93]))
h=E-1
*(*int32)(unsafe.Add(a,_consts[93]))=h
if l1<h{goto n
}
i=h
c:d=l1-i
if d<=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[93]))=l1
if d!=1{goto o
}
d:o=d+1
p:Fn14242(m,9320516)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
p=1
q=o-p
if uint32(p)<uint32(q){o=q
goto p
}
b:m.G0=b+32
return
f:t=0
*(*uint8)(unsafe.Add(a,_consts[91]))=uint8(t)
if l1!=0{goto e
}
u= *(*int32)(unsafe.Add(a,_consts[92]))
if l0!=u+1{goto e
}
Fn14242(m,9718153)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[92]))=l0
*(*int32)(unsafe.Add(a,_consts[93]))=0
goto b
e:Fn14242(m,9718170)
a=m.M
w=m.ExcPending
if w==0{*(*int32)(unsafe.Add(a,_consts[93]))=0
goto g
}
a:return
h: *_i32(a,uint32(b)+16)=e-l0
Fn14243(m,9327289,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[92]))
f=y
goto i
j:j=l0-f
q:Fn14242(m,9843598)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=0
*(*int32)(unsafe.Add(a,_consts[93]))=k
l=j-1
if l!=0{j=l
goto q
}
c=k
goto k
l:Fn14242(m,9718170)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
n=0
*(*int32)(unsafe.Add(a,_consts[93]))=n
g=n
goto m
r: *_i32(a,uint32(b))=d
Fn14243(m,9320321,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
o:F=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if F&1!=0{goto r
}
goto d
goto d
}
func Fn14945(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,D,k,c,f,d,E,b,l,F,G,n,H,I,o,J int32
var K,p,L,g,q,h,r,N,s,t,O,u,v,P,Q,R int32
var w,x,y,S,e,T,U,z,V,W,X,i,Y,A,B,Z int32
var C,aa int32
j=0
D= *_i32(a,uint32(l0)+64)
if D!=2{goto b
}
c:Q= *_i32(a,uint32(l0)+4)
if 64<=uint32(l1){goto d
}
R=int32(*_u8(a,uint32(l1)+uint32(_consts[95])))
w=R
e:x=2
y=Q+w<<(uint(x)%32)
S= *_i32(a,uint32(y))
e=1
*_i32(a,uint32(y))=S+e
T= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=T+e
U= *_i32(a,uint32(l0)+12)
z=U+(31-base.I32_clz(l3))<<(uint(x)%32)
V= *_i32(a,uint32(z))
*_i32(a,uint32(z))=V+e
W= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=W+e
X= *_i32(a,uint32(l0)+8)
i=l4-3
if 128<=uint32(i){goto f
}
Y=int32(*_u8(a,uint32(i)+uint32(_consts[96])))
A=Y
g:B=X+A<<2
Z= *_i32(a,uint32(B))
C=1
*_i32(a,uint32(B))=Z+C
aa= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=aa+C
return
b:if l1==0{goto a
}
k=l1&3
c= *_i32(a,uint32(l0))
if 4<=uint32(l1){goto h
}
q=j
i:h=l2+q
r=k
j:N=int32(*_u8(a,uint32(h)))
s=2
t=c+N<<(uint(s)%32)
O= *_i32(a,uint32(t))
*_i32(a,uint32(t))=O+s
u=1
v=r-u
if v!=0{h=h+u
r=v
goto j
}
a:P= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=P+l1<<1
goto c
h:f=j
k:d=l2+f
E=int32(*_u8(a,uint32(d)))
b=2
l=c+E<<(uint(b)%32)
F= *_i32(a,uint32(l))
*_i32(a,uint32(l))=F+b
G=int32(*_u8(a,uint32(d+1)))
n=c+G<<(uint(b)%32)
H= *_i32(a,uint32(n))
*_i32(a,uint32(n))=H+b
I=int32(*_u8(a,uint32(d+b)))
o=c+I<<(uint(b)%32)
J= *_i32(a,uint32(o))
*_i32(a,uint32(o))=J+b
K=int32(*_u8(a,uint32(d+3)))
p=c+K<<(uint(b)%32)
L= *_i32(a,uint32(p))
*_i32(a,uint32(p))=L+b
g=f+4
if l1&-4!=g{f=g
goto k
}
if k==0{goto a
}
q=g
goto i
d:w=50-base.I32_clz(l1)
goto e
f:A=67-base.I32_clz(i)
goto g
}
func Fn15031(m*base.Module,l0 int32)int32{a:=m.M
var b,z,j,k,l,q,A,B,C,D,E,F,G,H,I,J int32
var c,K,L,g,r,n,s,N,O,P,o,e,Q,f,R,S int32
var T,U,V,W,d,X,Y,h,t,p,u,Z,v,i int32
var w,x,y int64
b=l0+112
z= *_i32(a,uint32(l0)+28)
if z!=0{goto f
}
j= *_i32(a,uint32(l0)+32)
k=Fn38022(m,j)
a=m.M
*_i32(a,uint32(l0)+36)=k
l=Fn38022(m,j<<1)
a=m.M
*_i32(a,uint32(l0)+40)=l
if l!=0{goto g
}
q=0
h:if q==0{goto i
}
*_i32(a,uint32(l0)+152)=0
w=0
*_i64(a,uint32(l0)+144)=w
*_i32(a,uint32(l0)+28)=j
*_i64(a,uint32(l0)+112)=w
B=Fn15006(m,b,31)
a=m.M
C=m.ExcPending
if C!=0{goto e
}
if B==0{goto f
}
D= *_i32(a,uint32(l0)+40)
Fn38023(m,D)
a=m.M
E= *_i32(a,uint32(l0)+36)
Fn38023(m,E)
a=m.M
*_i32(a,uint32(l0)+28)=0
Fn15027(m,l0,-4,8402340)
a=m.M
F=m.ExcPending
if F!=0{goto e
}
return-1
f:G= *_i32(a,uint32(l0)+44)
if G!= -1{goto j
}
k:if b==0{goto a
}
I= *_i32(a,uint32(b)+32)
if I==0{goto a
}
J= *_i32(a,uint32(b)+36)
if J==0{goto a
}
c= *_i32(a,uint32(b)+28)
if c==0{goto a
}
K= *_i32(a,uint32(c))
if K!=b{goto a
}
L= *_i32(a,uint32(c)+4)
if 31<uint32(L-16180){goto a
}
g=0
*_i32(a,uint32(c)+52)=g
x=0
*_i64(a,uint32(c)+44)=x
*_i32(a,uint32(c)+32)=g
*_i32(a,uint32(b)+44)=g
*_i64(a,uint32(b)+20)=x
*_i32(a,uint32(b)+8)=g
r= *_i32(a,uint32(c)+12)
if r!=0{goto l
}
m: *_i64(a,uint32(c)+60)=0
*_i32(a,uint32(c)+36)=0
*_i32(a,uint32(c)+24)=32768
*_i64(a,uint32(c)+16)= -4294967296
*_i64(a,uint32(c)+4)=16180
*_i64(a,uint32(c)+uint32(_consts[97]))= -4294967295
n=c+1332
*_i32(a,uint32(c)+112)=n
*_i32(a,uint32(c)+84)=n
*_i32(a,uint32(c)+80)=n
a: *_i32(a,uint32(l0)+52)=2
s=0
*_i32(a,uint32(l0)+44)=s
N= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=base.B2i32(N!= -1)
return s
g:q=k
goto h
i:Fn38023(m,l)
a=m.M
Fn38023(m,k)
a=m.M
Fn15027(m,l0,-4,8402340)
a=m.M
A=m.ExcPending
if A==0{return-1
}
e:return 0
n:O=Fn15032(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto e
}
if O== -1{i= -1
goto d
}
o=0
e= *_i32(a,uint32(l0)+116)
if e==o{i=o
goto d
}
if uint32(e)<=3{goto o
}
p:f= *_i32(a,uint32(b))
if uint32(e)<4{goto c
}
R=int32(*_u8(a,uint32(f)))
if R!=31{goto c
}
S=int32(*_u8(a,uint32(f)+1))
if S!=139{goto c
}
T=int32(*_u8(a,uint32(f)+2))
if T!=8{goto c
}
U=int32(*_u8(a,uint32(f)+3))
if 31<uint32(U){goto c
}
if b==0{goto b
}
V= *_i32(a,uint32(b)+32)
if V==0{goto b
}
W= *_i32(a,uint32(b)+36)
if W==0{goto b
}
d= *_i32(a,uint32(b)+28)
if d==0{goto b
}
X= *_i32(a,uint32(d))
if X!=b{goto b
}
Y= *_i32(a,uint32(d)+4)
if 31<uint32(Y-16180){goto b
}
h=0
*_i32(a,uint32(d)+52)=h
y=0
*_i64(a,uint32(d)+44)=y
*_i32(a,uint32(d)+32)=h
*_i32(a,uint32(b)+44)=h
*_i64(a,uint32(b)+20)=y
*_i32(a,uint32(b)+8)=h
t= *_i32(a,uint32(d)+12)
if t!=0{goto q
}
r: *_i64(a,uint32(d)+60)=0
*_i32(a,uint32(d)+36)=0
*_i32(a,uint32(d)+24)=32768
*_i64(a,uint32(d)+16)= -4294967296
*_i64(a,uint32(d)+4)=16180
*_i64(a,uint32(d)+uint32(_consts[97]))= -4294967295
p=d+1332
*_i32(a,uint32(d)+112)=p
*_i32(a,uint32(d)+84)=p
*_i32(a,uint32(d)+80)=p
b: *_i32(a,uint32(l0)+52)=2
*_i64(a,uint32(l0)+44)=4294967296
return 0
j:H= *_i32(a,uint32(l0)+48)
if H!=0{goto n
}
goto k
l: *_i32(a,uint32(b)+48)=r&1
goto m
d:return i
o:Q= *_i32(a,uint32(l0)+56)
if Q!=0{i=o
goto d
}
goto p
c:u= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+4)=u
if e!=0{goto s
}
t: *_i32(a,uint32(l0)+52)=1
Z= *_i32(a,uint32(l0)+116)
v=0
*_i32(a,uint32(l0)+116)=v
*_i32(a,uint32(l0))=Z
i=v
goto d
q: *_i32(a,uint32(b)+48)=t&1
goto r
s:base.MemoryCopy(m,u,f,e)
goto t
}
func Fn15192(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,B,c,d,o,e,C,f,p,q,r,i,D,E,s int32
var F,G,H,t,u,v,w,I,J,j,x,g,K,L,k,N int32
var O,P,Q,R,l,n,y,h,S,b int32
z=m.G0
A=m.G4
if z-A<65536{goto d
}
B=m.G0
c=B-32
m.G0=c
d= -1
if l0==0{b=d
goto b
}
if l1==0{b=d
goto b
}
o= *_i32(a,uint32(l0)+40)
e= *_i32(a,uint32(l0)+44)
if e<=o{goto e
}
t=o
f:u=0
if t!=0{j=u
goto c
}
v= *_i32(a,uint32(l1)+4)
if v==0{j=u
goto c
}
w=Fn15575(m,v)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if w!=0{j=w
goto c
}
Fn15273(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b=d
b:m.G0=c+32
return b
d:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(c)+16)=9075175
h=0
Fn15275(m,l0,1,114,3,h,h,h,h,8635152,c+16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b=d
goto b
e:if e<=0{goto h
}
C=int32(*_u8(a,uint32(l0)+362))
if C&8!=0{goto i
}
f=20
j:if uint32(f)<=uint32(e){goto g
}
p=1
q=int32(uint32(e+p)>>(uint(p)%32))
if uint32(f-q)<uint32(e){goto k
}
r=q+e
l:i=r
m:D= *_i32(a,uint32(l0)+48)
E= *(*int32)(unsafe.Add(a,_consts[98]))
s=m.T0[E].(func(*base.Module,int32,int32)int32)(m,D,i<<2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if s==0{goto n
}
*_i32(a,uint32(l0)+44)=i
*_i32(a,uint32(l0)+48)=s
H= *_i32(a,uint32(l0)+40)
t=H
goto f
h:i=5
goto m
i:f=40
goto j
k:r=f
goto l
a:return 0
n:Fn15273(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b=d
goto b
c:x= *_i32(a,uint32(l0)+464)
if x==2147483647{goto o
}
L= *_i32(a,uint32(l0)+48)
k= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(L+k<<2))=l1
*_i32(a,uint32(l0)+36)=l1
if k==0{goto p
}
l=x
n=k
q: *_i32(a,uint32(l1)+56)=l
y=1
*_i32(a,uint32(l0)+464)=l+y
*_i32(a,uint32(l0)+40)=n+y
b=n
goto b
o: *_i32(a,uint32(c))=9723693
g=0
Fn15275(m,l0,1,114,3,g,g,g,g,8635152,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=d
goto b
p:N= *_i32(a,uint32(l0)+180)
O= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[O].(func(*base.Module,int32))(m,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+180)=j
Q= *_i32(a,uint32(l0)+40)
R= *_i32(a,uint32(l0)+464)
l=R
n=Q
goto q
}
func Fn15612(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,G,f,j,H,u,v,w,x,y,d,e,I,J,g,z int32
var K,k,l,h,c,n,o,p,A,L,B,N,q,r,s,C int32
var O,D,E,P,t,F,Q,R,S,T,U,b int32
i=0
G=m.G0
f=G-16
m.G0=f
if l0==i{goto f
}
if l1==0{goto g
}
v= *_i32(a,uint32(l1)+8)
if v!=0{goto h
}
w=9844351
i:x= *_i32(a,uint32(l1)+12)
if x!=0{goto j
}
y=9844351
k:d=w
e=y
l:I=int32(*_u8(a,uint32(e)))
if I==0{goto m
}
g=i
n:z= *_i32(a,uint32(l0)+16)
if z==0{b=g
goto a
}
K= *_i32(a,uint32(l0))
k=K
o:if k<=0{b=g
goto a
}
l=k
p:h=l-1
c= *_i32(a,uint32(z+h<<2))
if c==0{goto b
}
n= *_i32(a,uint32(c)+12)
if e==n{goto c
}
if n==0{goto b
}
o=n
p=e
q:A=int32(*_u8(a,uint32(p)))
L=int32(*_u8(a,uint32(o)))
if A!=L{goto r
}
B=1
if A!=0{o=o+B
p=p+B
goto q
}
c:q= *_i32(a,uint32(c)+8)
if d==q{t=c
goto d
}
if q==0{E=c
goto e
}
r=q
s=d
s:C=int32(*_u8(a,uint32(s)))
O=int32(*_u8(a,uint32(r)))
if C!=O{goto t
}
D=1
if C!=0{r=r+D
s=s+D
goto s
}
t=c
d:F= *_i32(a,uint32(l2)+4)
if F==0{goto u
}
Q= *_i32(a,uint32(l2)+8)
R= *_i32(a,uint32(l0)+20)
S= *_i32(a,uint32(R+h<<2))
T=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,Q,t,S)
a=m.M
U=m.ExcPending
if U!=0{goto v
}
b=T
a:m.G0=f+16
return b
f:j=0
*_i32(a,uint32(f))=j
Fn15604(m,l2,j,115,j,9726295,f)
a=m.M
H=m.ExcPending
if H==0{b=i
goto a
}
v:return 0
g:u=9844351
d=u
e=u
goto l
h:w=v
goto i
j:y=x
goto k
m:J=int32(*_u8(a,uint32(d)))
g=base.B2i32(J==0)
goto n
w:b=g
goto a
r:if base.B2i32(l<2)==0{l=h
goto p
}
goto w
e:P=int32(*_u8(a,uint32(d)))
if P==0{t=E
goto d
}
b=0
goto a
b:N=int32(*_u8(a,uint32(e)))
if N!=0{k=h
goto o
}
if c!=0{goto c
}
E=0
goto e
t:b=0
goto a
u:b=1
goto a
}
func Fn15793(m*base.Module,l0 int32){a:=m.M
var A,B,C,D,g,d,h,E,F,b,i,j,k,e,l,n int32
var G,c,o,H,I,p,J,K,L,N,O,f,q,P,r,Q int32
var R,s,S,T,U,t,V,u,v,W,w,X,Y,x,Z,aa int32
var y,ab,ac,z,ad,ae,af,ag int32
A=m.G0
B=m.G4
if A-B<65536{goto e
}
C=m.G0
m.G0=C-32
if l0!=0{goto f
}
g:ag=m.G0
m.G0=ag+32
return
e:base.Wasm_trap_unreachable()
for{}
f:D= *_i32(a,uint32(l0))
if D!=7{goto b
}
g= *_i32(a,uint32(l0)+36)
if g==0{goto b
}
d= *_i32(a,uint32(l0)+20)
if d==0{goto b
}
h= *_i32(a,uint32(d)+24)
if h==0{goto b
}
E= *_i32(a,uint32(d)+4)
m.T0[h].(func(*base.Module,int32,int32))(m,E,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:b= *_i32(a,uint32(l0)+20)
if b==0{goto c
}
i= *_i32(a,uint32(l0))
if i==19{goto h
}
u=b
v=i
i:if v!=17{goto c
}
Fn15165(m,u,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c:w= *_i32(a,uint32(l0)+8)
if w!=0{goto j
}
k:x= *_i32(a,uint32(l0)+12)
if x!=0{goto l
}
m:y= *_i32(a,uint32(l0)+16)
if y!=0{goto n
}
o:z= *_i32(a,uint32(l0)+52)
if z!=0{goto p
}
d:ae= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[ae].(func(*base.Module,int32))(m,l0)
a=m.M
af=m.ExcPending
if af==0{goto g
}
a:return
h:j= *_i32(a,uint32(b)+12)
if j!=0{goto q
}
r:s= *_i32(a,uint32(b)+4)
if s!=0{goto s
}
t:T= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[T].(func(*base.Module,int32))(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
t= *_i32(a,uint32(l0)+20)
if t==0{goto c
}
V= *_i32(a,uint32(l0))
u=t
v=V
goto i
q:k= *_i32(a,uint32(b))
if 0<k{goto u
}
r=j
v:Q= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[Q].(func(*base.Module,int32))(m,r)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto r
u:e=0
l=k
n=0
w:G= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(G+e))
if c!=0{goto x
}
f=l
y:q=n+1
if q<f{e=e+4
l=f
n=q
goto w
}
P= *_i32(a,uint32(b)+12)
r=P
goto v
x:o= *_i32(a,uint32(c)+4)
if o!=0{goto z
}
A:p= *_i32(a,uint32(c)+8)
if p!=0{goto B
}
C:L= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[L].(func(*base.Module,int32))(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b))
f=O
goto y
z:H= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[H].(func(*base.Module,int32))(m,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto A
B:J= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[J].(func(*base.Module,int32))(m,p)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto C
s:Fn15165(m,s,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto t
j:X= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[X].(func(*base.Module,int32))(m,w)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto k
l:Z= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[Z].(func(*base.Module,int32))(m,x)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto m
n:ab= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[ab].(func(*base.Module,int32))(m,y)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto o
p:Fn15766(m,z)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto d
goto d
}
func Fn16129(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var v,b,k,c,f,l,w,n,e,g,h,i,j,o,x,p int32
var d,q,y,r,s,z,A,B,C,D,E,F,G,t,u,H int32
var I,J,K,L,N,O int32
_,_,_,_,_,_=z,B,E,H,J,N
v=m.G0
b=v-96
m.G0=b
k= *_i32(a,uint32(l1)+4)
if 19<uint32(k){goto e
}
if int32(1)<<(uint(k)%32)&533006==0{goto e
}
c=l1
g:f= *_i32(a,uint32(c)+4)
if 19<uint32(f){goto c
}
l=int32(1)<<(uint(f)%32)
if l&12!=0{goto f
}
if l&524290==0{goto h
}
n=c+48
i:e= *_i32(a,uint32(n))
if e==0{goto f
}
if l2==e{goto a
}
g= *_i32(a,uint32(e)+12)
h= *_i32(a,uint32(l2)+12)
if g==h{goto j
}
if g==0{goto k
}
if h==0{goto l
}
i=g
j=h
m:o=int32(*_u8(a,uint32(i)))
x=int32(*_u8(a,uint32(j)))
if o!=x{goto n
}
p=1
if o!=0{i=i+p
j=j+p
goto m
}
d=1
d:if d==0{n=e
goto i
}
e:G= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=G+1
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l2)+12)
if u==0{goto o
}
*_i32(a,uint32(b)+32)=5030
J=Fn37939(m,t,9614525,b+32)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
L= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=u
N=Fn37939(m,L,9760619,b+16)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
a:m.G0=b+96
return
p:y= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=y+1
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l2)+12)
if s==0{goto q
}
*_i32(a,uint32(b)+80)=5031
B=Fn37939(m,r,9614525,b+80)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+64)=s
E=Fn37939(m,D,9742303,b- -64)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto a
c:goto p
f:q= *_i32(a,uint32(c)+20)
if q!=0{c=q
goto g
}
goto c
h:if int32(1)<<(uint(f)%32)&8704==0{goto c
}
w= *_i32(a,uint32(c)+52)
if w!=l2{goto c
}
goto a
j:d=1
goto d
k:d=0
goto d
l:d=0
goto d
n:d=0
goto d
q: *_i32(a,uint32(b)+52)=9742255
*_i32(a,uint32(b)+48)=5031
z=Fn37939(m,r,8631356,b+48)
a=m.M
A=m.ExcPending
if A==0{goto a
}
b:return
o: *_i32(a,uint32(b)+4)=9760574
*_i32(a,uint32(b))=5030
H=Fn37939(m,t,8631356,b)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto a
goto a
}
func Fn16542(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,f,s,t,u,b,v,w,x,g,y,z,A,B,C int32
var D,E,h,F,G,H,d,I,J,K,i,L,N,O,P,Q int32
var R,j,S,T,U,k,V,W,X,Y,l,c,Z,aa,n,ab int32
var ac,ad,o,ae,af,ag,ah,ai,p,aj,e,ak,al int32
_,_,_,_,_,_=t,z,G,T,ac,ak
if l1==0{goto d
}
b=Fn17197(m,24127332)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{goto e
}
B=Fn17205(m,b,108,3,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<=0{goto f
}
switch l2-1{case 0:goto g
case 1:goto h
default:}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9134436,208,8943159)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
j=0
Fn17930(m,20,124,j,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn17198(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9134436,177,8943159)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,20,786690,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn17198(m,0)
a=m.M
u=m.ExcPending
if u==0{return 0
}
a:return 0
e:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9134436,183,8943159)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
Fn17930(m,20,524295,g,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn17198(m,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
f:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9134436,188,8943159)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
h=0
Fn17930(m,20,524290,h,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn17198(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
b:ak=Fn17198(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
return e
c:if c==0{goto i
}
o=0
ae= *_i32(a,uint32(l0))
if ae==o{goto j
}
p=o
k:Fn18570(m,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e=p
goto b
h:k= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(k))
W= *_i32(a,uint32(k)+672)
X=Fn19959(m,b,V,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
l=524301
c=X
goto c
g:d=0
if l0==d{e=d
goto b
}
I= *_i32(a,uint32(l0))
if I!=0{e=d
goto b
}
J= *_i32(a,uint32(l0)+4084)
K= *_i32(a,uint32(l0)+4088)
i= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(i))
N= *_i32(a,uint32(i)+672)
O=Fn19136(m,b,J,K,L,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
l=524297
c=O
goto c
i:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9134436,212,8943159)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
n=0
Fn17930(m,20,l,n,n)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn17198(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return 0
j:af= *_i32(a,uint32(l0)+1784)
ag= *_i32(a,uint32(l0)+4)
ah=Fn16541(m,af,c,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
p=ah
goto k
}
func Fn16575(m*base.Module,l0 int32,l1 int64){a:=m.M
var u,v,w,x,y,b,z,k,A,l,n,f,g,c,B,C int32
var D,d,e,o,E,F,G,H,p,I,J,q,i,j,r,K int32
var L,N,h,s,O,P,Q,t,R,S int32
var T int64
_=C
u=m.G0
v=m.G4
if u-v<65536{goto g
}
w=m.G0
m.G0=w-32
x= *_i32(a,uint32(l0)+604)
y= *_i32(a,uint32(x))
if y==1{goto h
}
i:S=m.G0
m.G0=S+32
return
g:base.Wasm_trap_unreachable()
for{}
h:b=Fn19435(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b!=0{goto j
}
k:k= *_i32(a,uint32(l0)+24)
A= *_i32(a,uint32(k)+48)
l=0
*_i32(a,uint32(k)+48)=l
n= *_i32(a,uint32(l0)+36)
if n==l{goto c
}
f=l0+36
g=l0+32
c=n
l:if l1!=0{goto m
}
n:B= *_i32(a,uint32(l0)+24)
C=Fn18715(m,B,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d= *_i32(a,uint32(c)+796)
if d==0{goto d
}
e= *_i32(a,uint32(c)+792)
if e==0{goto d
}
if d==f{goto o
}
if g==e{goto p
}
*_i32(a,uint32(d)+792)=e
E= *_i32(a,uint32(c)+792)
*_i32(a,uint32(E)+796)=d
b: *_i32(a,uint32(c)+796)=0
*_i64(a,uint32(c)+788)=0
d: *_i32(a,uint32(c)+664)=1
if b!=0{goto q
}
r:Fn16556(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
s:p= *_i32(a,uint32(f))
if p!=0{c=p
goto l
}
c:I= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(I)+48)=A
if b==0{goto t
}
J= *_i32(a,uint32(b))
q=J
u:if 0<q{goto e
}
v:Fn19439(m,b)
a=m.M
R=m.ExcPending
if R==0{goto i
}
a:return
j: *_i32(a,uint32(b)+24)=10646
goto k
m:T= *_i64(a,uint32(c)+704)
if uint64(l1*1000000000)<=uint64(T){goto c
}
goto n
o:if g!=e{*_i32(a,uint32(e)+796)=f
*_i32(a,uint32(f))=e
goto b
}
o=0
*_i32(a,uint32(f))=o
*_i32(a,uint32(g))=o
goto b
p: *_i32(a,uint32(d)+792)=g
*_i32(a,uint32(g))=d
goto b
q:F=Fn19448(m,b,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto s
}
goto r
t:q= -1
goto u
e:i=0
if b==i{h=i
goto f
}
j= *_i32(a,uint32(b))
if j==0{h=i
goto f
}
r=j-1
*_i32(a,uint32(b))=r
K= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=base.B2i32(K!=0)|base.B2i32(j<3)
L= *_i32(a,uint32(b)+4)
N= *_i32(a,uint32(L+r<<2))
h=N
f:s= *_i32(a,uint32(l0)+60)
if s!=0{goto w
}
x:Fn16556(m,h)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if b==0{goto y
}
Q= *_i32(a,uint32(b))
t=Q
z:if 0<t{goto e
}
goto v
w:m.T0[s].(func(*base.Module,int32,int32))(m,l0,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto x
y:t= -1
goto z
}
func Fn16816(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,e,r,N,O,s,P,t,Q,R,u,S,v,w,x int32
var y,f,T,U,z,V,W,X,A,Y,g,h,i,j,B,C int32
var D,k,E,l,Z,aa,F,ab,d,n,o,G,H,I,p,J int32
var q,ac,ad,K,ae,L int32
b= *_i32(a,uint32(l0)+896)
c= *_i32(a,uint32(l0)+828)
e=b+c
if e==0{goto b
}
if b!=0{goto e
}
r=0
f:if r!=0{goto b
}
Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9121362,1598,8894712)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s=0
Fn16899(m,l0,80,786691,s,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return 0
b:t= *_i32(a,uint32(l1)+8)
if t==0{goto g
}
v= *_i32(a,uint32(l1))
w=int32(*_u8(a,uint32(v)))
x=1
y=t-x
*_i32(a,uint32(l1)+8)=y
f=v+x
*_i32(a,uint32(l1))=f
if y!=w{goto h
}
if e!=w{goto i
}
if uint32(c)<=uint32(e){goto j
}
k:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9121362,1624,8894712)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
F=0
Fn16899(m,l0,47,337,F,F)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return 0
e:r=c
goto f
a:return 0
g:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9121362,1604,8894712)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
u=0
Fn16899(m,l0,50,336,u,u)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return 0
h:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9121362,1610,8894712)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
z=0
Fn16899(m,l0,50,336,z,z)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return 0
i:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9121362,1616,8894712)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
A=0
Fn16899(m,l0,47,337,A,A)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return 0
l:d=0
*_i32(a,uint32(l1)+8)=d
*_i32(a,uint32(l1))=g+b
if b==d{q=d
goto c
}
n=g
o=l0+832
G=b
m:H=int32(*_u8(a,uint32(n)))
I=int32(*_u8(a,uint32(o)))
if H==I{goto n
}
q=H-I
c:if q!=0{goto o
}
L=1
*_i32(a,uint32(l0)+900)=L
return L
j: *_i32(a,uint32(l1)+8)=b
g=c+f
*_i32(a,uint32(l1))=g
h=0
if c==h{l=h
goto d
}
i=f
j=l0+764
B=c
p:C=int32(*_u8(a,uint32(i)))
D=int32(*_u8(a,uint32(j)))
if C==D{goto q
}
l=C-D
d:if l==0{goto l
}
goto k
q:k=1
E=B-k
if E!=0{i=i+k
j=j+k
B=E
goto p
}
l=h
goto d
n:p=1
J=G-p
if J!=0{n=n+p
o=o+p
G=J
goto m
}
q=d
goto c
o:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9121362,1632,8894712)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
K=0
Fn16899(m,l0,47,337,K,K)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
return 0
}
func Fn16978(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,b,h,i,j,k,c,d int32
e= *_i32(a,uint32(l0)+116)
switch e-21{case 0:goto b
default:case 2:goto c
case 3:goto d
case 4:goto e
case 6:goto f
case 7:goto g
case 8:goto h
case 16:goto i
case 17:goto j
case 18:goto k
case 19:goto l
case 20:goto m
case 23:goto n
case 25:goto o
case 29:goto p
}
Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9123781,1247,8964062)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=0
Fn16899(m,l0,80,236,b,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
o: *_i32(a,uint32(l2))=24
*_i32(a,uint32(l1))=10890
return 1
m: *_i32(a,uint32(l2))=8
*_i32(a,uint32(l1))=10916
return 1
p: *_i32(a,uint32(l2))= -1
*_i32(a,uint32(l1))=0
return 1
l: *_i32(a,uint32(l2))=20
*_i32(a,uint32(l1))=10889
return 1
j: *_i32(a,uint32(l2))=22
*_i32(a,uint32(l1))=10915
return 1
i: *_i32(a,uint32(l2))=4
*_i32(a,uint32(l1))=10914
return 1
h: *_i32(a,uint32(l2))=14
*_i32(a,uint32(l1))=10913
return 1
g: *_i32(a,uint32(l2))=13
*_i32(a,uint32(l1))=10912
return 1
f: *_i32(a,uint32(l2))=12
*_i32(a,uint32(l1))=10911
return 1
n: *_i32(a,uint32(l2))=15
*_i32(a,uint32(l1))=10887
return 1
e: *_i32(a,uint32(l2))=11
*_i32(a,uint32(l1))=10910
return 1
d: *_i32(a,uint32(l2))=2
*_i32(a,uint32(l1))=10909
return 1
b:d=0
*_i32(a,uint32(l2))=d
*_i32(a,uint32(l1))=d
return 1
c: *_i32(a,uint32(l2))=3
*_i32(a,uint32(l1))=10908
return 1
k:i= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(i)+116)
k= *_i32(a,uint32(j)+40)
*_i32(a,uint32(l2))=257
if k&8!=0{goto q
}
c=10882
r: *_i32(a,uint32(l1))=c
return 1
a:return 0
q:c=10881
goto r
}
func Fn17279(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,j,x,y,k,c,l,z,A,S,B,C,n,e,D,T int32
var U,V,W,E,X,F,b,G,Y,Z,aa,f,o,p,H,q int32
var I,r,J,ab,K,ac,s,L,N,O,t,P,ad,u,d,ae int32
var h,v,af,Q,w,R,ag,ah,ai,i int32
g=0
if l1==g{goto a
}
j=int32(*_u8(a,uint32(l1)))
if j==0{i=j
goto c
}
if j==45{goto e
}
y=l1
k=g
f:c=g
l=28
g:z=y+c
A=int32(*_i8(a,uint32(z)))
if uint32(A)<=127{goto h
}
B=0
i:if B!=0{goto j
}
if c==0{goto a
}
n=c+k
if l0==0{i=n
goto c
}
e= *_i32(a,uint32(l0))
if e==0{goto k
}
U= *_i32(a,uint32(e)+16)
if U&2!=0{goto l
}
F=0
*_i32(a,uint32(e)+4)=F
*_i32(a,uint32(e)+12)=F
b=e
m:if 536870904<uint32(c){goto d
}
G=int32(uint32(l)>>5)
Y= *_i32(a,uint32(b)+8)
if Y<G{goto n
}
o:f=c
o=g
p=z
p:H=8
if uint32(H)<=uint32(f){goto q
}
q=f
r:I=0
r=p-q
J=q+1
s:ab=int32(*_u8(a,uint32(r)))
K=(ab-48)&255
if uint32(K)<=54{goto t
}
s= -1
u:L=0
if L<s{goto v
}
N=L
w:O=I<<4|N
t=1
P=J-t
if uint32(t)<uint32(P){I=O
r=r+t
J=P
goto s
}
ad= *_i32(a,uint32(b))
*_i32(a,uint32(ad+o<<2))=O
u=8
d=o+1
if u<f{f=f-u
o=d
p=p-u
goto p
}
*_i32(a,uint32(b)+4)=d
if 0<d{goto x
}
R=d
y:if R==0{goto z
}
A: *_i32(a,uint32(l0))=b
ag= *_i32(a,uint32(b)+4)
if ag==0{i=n
goto c
}
*_i32(a,uint32(b)+12)=k
return n
c:return i
a:i=0
goto c
e:x=1
y=l1+x
k=x
goto f
h:S=int32(*_u16(a,uint32(A<<1)+uint32(_consts[100])))
B=base.B2i32(16&S!=0)
goto i
j:C=c+1
if C!=536870912{c=C
l=l+4
goto g
}
goto a
k:D=Fn17308(m)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if D!=0{b=D
goto m
}
goto a
b:return 0
l:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
Fn17929(m,9120571,151,8765825)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
E=0
Fn17930(m,3,524550,E,E)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
return 0
d:ah= *_i32(a,uint32(l0))
if ah!=0{goto a
}
Fn17307(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
goto a
n:Z=Fn17310(m,b,G)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z==0{goto d
}
goto o
q:q=H
goto r
t:ac= *_i32(a,uint32(K<<2)+uint32(_consts[101]))
s=ac
goto u
v:N=s
goto w
x:ae= *_i32(a,uint32(b))
h=d
v=ae+d<<2-4
B:af= *_i32(a,uint32(v))
if af!=0{w=h
goto C
}
Q=1
if Q<h{h=h-Q
v=v-4
goto B
}
w=0
C: *_i32(a,uint32(b)+4)=w
R=w
goto y
z: *_i32(a,uint32(b)+12)=0
goto A
}
func Fn17649(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bA,bB,ak,bC,bD,bE,bF,bG,al,bH,v,w,x,bI,am,bJ int32
var y,h,an,ao,ap,z,aq,ar,A,B,as,at,C,D,au,E int32
var F,av,G,H,aw,ax,ay,az,aA,aB,aC,aD,bK,I,aE,aF int32
var J,aG,K,L,aH,N,O,aI,P,Q,aJ,aK,c,aL,R,S int32
var aM,bL,bM,bN,T,U,V,aN,bO,bP,bQ,W,aO,aP,bR,bS int32
var aQ,aR,X,i,bT,d,aS,aT,aU,bU,bV,Y,Z,aV,aW,aX int32
var aY,aZ,j,k,bW,bX,a0,a1,aa,l,bY,e,a2,a3,a4,bZ int32
var b0,ab,ac,a5,a6,a7,a8,a9,n,o,b1,b2,ba,b3,b4,bb int32
var b5,bc,bd,ad,p,b6,f,be,bf,bg,b7,b8,ae,af,bh,bi int32
var bj,bk,bl,q,r,bm,bn,b9,ca,bo,cb,cc,bp,cd,bq,br int32
var ag,s,ce,g,bs,bt,bu,cf,cg,ah,ai,bv,bw,bx,by,bz int32
var t,u,aj,b int32
if l0==0{goto u
}
bD= *_i32(a,uint32(l1)+12)
if bD==0{goto v
}
w:Fn17928(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn17929(m,9132514,145,8960178)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
al=0
Fn17930(m,3,115,al,al)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
b=0
b:return b
u:Fn17928(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn17929(m,9132514,140,8960178)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
ak=0
Fn17930(m,3,786690,ak,ak)
a=m.M
bC=m.ExcPending
if bC==0{b=0
goto b
}
a:return 0
x:v=0
w= *_i32(a,uint32(l1)+4)
x=w-1
bI=int32(*_u8(a,uint32(l1)+16))
if bI&4!=0{goto y
}
if w==0{goto z
}
bK= *_i32(a,uint32(l1))
I= *_i32(a,uint32(bK+x<<2))
aE=0
aF=16
J=int32(uint32(I)>>(uint(aF)%32))
if J!=0{goto A
}
aG=aE
B:if J!=0{goto C
}
K=I
D:L=int32(uint32(K)>>8)
if L!=0{goto E
}
aH=0
F:if L!=0{goto G
}
N=K
H:O=int32(uint32(N)>>4)
if O!=0{goto I
}
aI=0
J:if O!=0{goto K
}
P=N
L:Q=int32(uint32(P)>>2)
if Q!=0{goto M
}
aJ=0
N:if Q!=0{goto O
}
aK=P
P:c=x<<5|base.B2i32(I!=aE)|aG|aH|aI|aJ+base.B2i32(1<uint32(aK))
m:if c==1{goto Q
}
R=c-2
S=0
if R<S{T=S
goto n
}
aM=int32(uint32(R)>>5)
bL= *_i32(a,uint32(l1)+4)
if bL<=aM{T=S
goto n
}
bM= *_i32(a,uint32(l1))
bN= *_i32(a,uint32(bM+aM<<2))
T=int32(uint32(bN)>>(uint(R)%32))&1
n:if T!=0{goto o
}
U=c-3
V=0
if U<V{W=V
goto p
}
aN=int32(uint32(U)>>5)
bO= *_i32(a,uint32(l1)+4)
if bO<=aN{W=V
goto p
}
bP= *_i32(a,uint32(l1))
bQ= *_i32(a,uint32(bP+aN<<2))
W=int32(uint32(bQ)>>(uint(U)%32))&1
p:if W!=0{goto o
}
aO= -100
R:aP=0
bR=Fn17647(m,2,l0,c+1,-1,aP,l2)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR==0{b=aP
goto b
}
if l1!=0{goto S
}
aQ=0
T:if aQ==0{goto U
}
X= *_i32(a,uint32(l0)+12)
if X!=0{goto V
}
i=1
W:bT= *_i32(a,uint32(l1)+12)
if X!=bT{j=i
goto c
}
d= *_i32(a,uint32(l0)+4)
aS= *_i32(a,uint32(l1)+4)
if aS<d{j=i
goto c
}
if X!=0{goto X
}
aT= -1
Y:if d<aS{goto q
}
if d<=0{goto Z
}
aU=d<<2-4
bU= *_i32(a,uint32(l0))
bV= *_i32(a,uint32(l1))
Y=aU+bU
Z=bV+aU
aV=d+1
aa:aW= *_i32(a,uint32(Y))
aX= *_i32(a,uint32(Z))
if uint32(aX)<uint32(aW){j=i
goto c
}
if uint32(aW)<uint32(aX){goto q
}
aY=4
aZ=aV-1
if 2<=aZ{Y=Y-aY
Z=Z-aY
aV=aZ
goto aa
}
k=0
g:if k<0{goto h
}
bW=Fn17351(m,l0,l0,l1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW==0{b=0
goto b
}
if l1!=0{goto ab
}
a0=0
ac:if a0==0{goto ad
}
aa= *_i32(a,uint32(l0)+12)
if aa!=0{goto ae
}
l=1
af:bY= *_i32(a,uint32(l1)+12)
if aa!=bY{n=l
goto d
}
e= *_i32(a,uint32(l0)+4)
a2= *_i32(a,uint32(l1)+4)
if a2<e{n=l
goto d
}
if aa!=0{goto ag
}
a3= -1
ah:if e<a2{goto r
}
if e<=0{goto ai
}
a4=e<<2-4
bZ= *_i32(a,uint32(l0))
b0= *_i32(a,uint32(l1))
ab=a4+bZ
ac=b0+a4
a5=e+1
aj:a6= *_i32(a,uint32(ab))
a7= *_i32(a,uint32(ac))
if uint32(a7)<uint32(a6){n=l
goto d
}
if uint32(a6)<uint32(a7){goto r
}
a8=4
a9=a5-1
if 2<=a9{ab=ab-a8
ac=ac-a8
a5=a9
goto aj
}
o=0
i:if o<0{goto h
}
b1=Fn17351(m,l0,l0,l1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1!=0{goto h
}
b=0
goto b
v:bE= *_i32(a,uint32(l1)+4)
if base.B2i32(bE==0)==0{goto x
}
goto w
y:am= *_i32(a,uint32(l1)+8)
if 0<am{goto ak
}
aC=v
al:if w!=0{goto am
}
aD=0
an:c=aD
goto m
ak:bJ= *_i32(a,uint32(l1))
y=bJ
h=x
an=v
ao=am
ap=v
ao:if h!=0{goto ap
}
z= -1
aq:aq=0
ar=16
A= *_i32(a,uint32(y))
B=int32(uint32(A)>>(uint(ar)%32))
if B!=0{goto ar
}
as=aq
as:at=0
if B!=0{goto at
}
C=A
au:D=int32(uint32(C)>>8)
if D!=0{goto av
}
au=at
aw:if D!=0{goto ax
}
E=C
ay:F=int32(uint32(E)>>4)
if F!=0{goto az
}
av=0
aA:if F!=0{goto aB
}
G=E
aC:H=int32(uint32(G)>>2)
if H!=0{goto aD
}
aw=0
aE:if H!=0{goto aF
}
ax=G
aG:if h!=0{goto aH
}
ay=as|base.B2i32(A!=at)|au|av|aw+base.B2i32(1<uint32(ax))
aI:az=(z^-1)&32+an+ay
aA=1
aB=ao-aA
if aB!=0{y=y+4
h=h-aA
an=az
ao=aB
ap=z
goto ao
}
aC=az
goto al
ap:z=ap
goto aq
ar:as=ar
goto as
at:C=B
goto au
av:au=8
goto aw
ax:E=D
goto ay
az:av=4
goto aA
aB:G=F
goto aC
aD:aw=2
goto aE
aF:ax=H
goto aG
aH:ay=aq
goto aI
am:aD=aC
goto an
z:c=0
goto m
A:aG=aF
goto B
C:K=J
goto D
E:aH=8
goto F
G:N=L
goto H
I:aI=4
goto J
K:P=O
goto L
M:aJ=2
goto N
O:aK=Q
goto P
Q:aL=0
*_i32(a,uint32(l0)+4)=aL
*_i32(a,uint32(l0)+12)=aL
b=1
goto b
j:b=aj
goto b
o:bm= -100
aJ:bn=0
b9=Fn17647(m,2,l0,c,-1,bn,l2)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{aj=bn
goto j
}
bo=bm+1
if bo==0{goto aK
}
if l1!=0{goto aL
}
bq=0
aM:if bq==0{goto aN
}
ag= *_i32(a,uint32(l0)+12)
if ag!=0{goto aO
}
s=1
aP:ce= *_i32(a,uint32(l1)+12)
if ag!=ce{t=s
goto e
}
g= *_i32(a,uint32(l0)+4)
bs= *_i32(a,uint32(l1)+4)
if bs<g{t=s
goto e
}
if ag!=0{goto aQ
}
bt= -1
aR:if g<bs{goto s
}
if g<=0{goto aS
}
bu=g<<2-4
cf= *_i32(a,uint32(l0))
cg= *_i32(a,uint32(l1))
ah=bu+cf
ai=cg+bu
bv=g+1
aT:bw= *_i32(a,uint32(ah))
bx= *_i32(a,uint32(ai))
if uint32(bx)<uint32(bw){t=s
goto e
}
if uint32(bw)<uint32(bx){goto s
}
by=4
bz=bv-1
if 2<=bz{ah=ah-by
ai=ai-by
bv=bz
goto aT
}
u=0
k:if 0<=u{bm=bo
goto aJ
}
aj=1
goto j
aU:aj=1
goto j
h:ba=aO+1
if ba==0{goto aV
}
if l1!=0{goto aW
}
bc=0
aX:if bc==0{goto aY
}
ad= *_i32(a,uint32(l0)+12)
if ad!=0{goto aZ
}
p=1
a0:b6= *_i32(a,uint32(l1)+12)
if ad!=b6{q=p
goto f
}
f= *_i32(a,uint32(l0)+4)
be= *_i32(a,uint32(l1)+4)
if be<f{q=p
goto f
}
if ad!=0{goto a1
}
bf= -1
a2:if f<be{goto t
}
if f<=0{goto a3
}
bg=f<<2-4
b7= *_i32(a,uint32(l0))
b8= *_i32(a,uint32(l1))
ae=bg+b7
af=b8+bg
bh=f+1
a4:bi= *_i32(a,uint32(ae))
bj= *_i32(a,uint32(af))
if uint32(bj)<uint32(bi){q=p
goto f
}
if uint32(bi)<uint32(bj){goto t
}
bk=4
bl=bh-1
if 2<=bl{ae=ae-bk
af=af-bk
bh=bl
goto a4
}
r=0
l:if 0<=r{aO=ba
goto R
}
goto aU
S:aQ=l0
goto T
U:if l0!=0{goto a5
}
aR=base.B2i32(l1!=0)
a6:k=aR
goto g
a5:aR= -1
goto a6
V:i= -1
goto W
c:k=j
goto g
X:aT=1
goto Y
q:j=aT
goto c
Z:k=0
goto g
ab:a0=l0
goto ac
ad:if l0!=0{goto a7
}
a1=base.B2i32(l1!=0)
a8:o=a1
goto i
a7:a1= -1
goto a8
ae:l= -1
goto af
d:o=n
goto i
ag:a3=1
goto ah
r:n=a3
goto d
ai:o=0
goto i
aV:Fn17928(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17929(m,9132514,180,8960178)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
bb=0
Fn17930(m,3,113,bb,bb)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b=0
goto b
aW:bc=l0
goto aX
aY:if l0!=0{goto a9
}
bd=base.B2i32(l1!=0)
ba:r=bd
goto l
a9:bd= -1
goto ba
aZ:p= -1
goto a0
f:r=q
goto l
a1:bf=1
goto a2
t:q=bf
goto f
a3:r=0
goto l
aK:Fn17928(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn17929(m,9132514,193,8960178)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
bp=0
Fn17930(m,3,113,bp,bp)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
b=0
goto b
aL:bq=l0
goto aM
aN:if l0!=0{goto bb
}
br=base.B2i32(l1!=0)
bc:u=br
goto k
bb:br= -1
goto bc
aO:s= -1
goto aP
e:u=t
goto k
aQ:bt=1
goto aR
s:t=bt
goto e
aS:u=0
goto k
}
func Fn18329(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,D,E,e,d,g,F,h,i,G,j,k,b,H,c,l int32
var n,o,p,q,r,s,t,u,v,w,x int32
var y,I,z,J,A,B,C int64
f=0
D=m.G0
E= *_i32(a,uint32(l1))
e=f-E&1
*_i32(a,uint32(D-16)+12)=e
d=f
y=0
for{g=l0+d
F= *_i32(a,uint32(d)+uint32(_consts[102]))
h=l1+d
I=int64(*_u32(a,uint32(h)))
z=base.I64_extend_i32_u(F&e)+(y+I)
*_u32(a,uint32(g))=uint32(z)
i=4
G= *_i32(a,uint32(d)+uint32(_consts[103]))
J=int64(*_u32(a,uint32(h+i)))
A=32
B=base.I64_extend_i32_u(G&e)+(J+int64(uint64(z)>>(uint(A)%64)))
*_u32(a,uint32(g+i))=uint32(B)
C=int64(uint64(B)>>(uint(A)%64))
j=d+8
if j!=56{d=j
y=C
continue
}
break
break
}
k= *_i32(a,uint32(l0)+4)
b=31
H= *_i32(a,uint32(l0))
c=1
*_i32(a,uint32(l0))=k<<(uint(b)%32)|int32(uint32(H)>>(uint(c)%32))
l= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=l<<(uint(b)%32)|int32(uint32(n)>>(uint(c)%32))
*_i32(a,uint32(l0)+4)=n<<(uint(b)%32)|int32(uint32(k)>>(uint(c)%32))
o= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+12)=o<<(uint(b)%32)|int32(uint32(l)>>(uint(c)%32))
p= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+16)=p<<(uint(b)%32)|int32(uint32(o)>>(uint(c)%32))
q= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+20)=q<<(uint(b)%32)|int32(uint32(p)>>(uint(c)%32))
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+24)=r<<(uint(b)%32)|int32(uint32(q)>>(uint(c)%32))
s= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+28)=s<<(uint(b)%32)|int32(uint32(r)>>(uint(c)%32))
t= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+32)=t<<(uint(b)%32)|int32(uint32(s)>>(uint(c)%32))
u= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+36)=u<<(uint(b)%32)|int32(uint32(t)>>(uint(c)%32))
v= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+40)=v<<(uint(b)%32)|int32(uint32(u)>>(uint(c)%32))
w= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+44)=w<<(uint(b)%32)|int32(uint32(v)>>(uint(c)%32))
x= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=base.I32_wrap_i64(C)<<(uint(b)%32)|int32(uint32(x)>>(uint(c)%32))
*_i32(a,uint32(l0)+48)=x<<(uint(b)%32)|int32(uint32(w)>>(uint(c)%32))
return
}
func Fn18338(m*base.Module,l0 int32,l1 int32){a:=m.M
var Z,b,aa,ab,ac,ad,c,y,ae,af,q,j,r,ag,z,ah int32
var A,B,e,ai,f,C,D,E,F,G,H,I,J,K,L,N int32
var O,aj,ak,s,k,t,P,g,u,al,d,h,i,v,w,x int32
var Q,am,an int32
var R,ao,ap,aq,ar,as,at,S,au,T,av,U,V,W,aw,ax int64
var ay,az,aA,aB,aC,aD,aE,X,aF,aG,aH,aI,aJ,aK,aL,aM int64
var l,n,aN,aO,aP,o,p,Y int64
_=aw
Z=m.G0
b=Z-768
m.G0=b
R= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+320)=R
ao= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(b)+368)=ao
ap= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+328)=ap
aq= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+336)=aq
ar= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+344)=ar
as= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+352)=as
at= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+360)=at
aa=base.I32_wrap_i64(R)&252
*_u8(a,uint32(b)+320)=uint8(aa)
ab=int32(*_u8(a,uint32(b)+375))
ac=ab|128
*_u8(a,uint32(b)+375)=uint8(ac)
Fn18328(m,b+256,b+320,56)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=b+256
y=0
ae=m.G0
af= *_i32(a,uint32(c))
q=y-af&1
*_i32(a,uint32(ae-16)+12)=q
j=y
S=0
c:r=c+j
ag= *_i32(a,uint32(j)+uint32(_consts[102]))
au=int64(*_u32(a,uint32(r)))
T=base.I64_extend_i32_u(ag&q)+(S+au)
*_u32(a,uint32(r))=uint32(T)
z=r+4
ah= *_i32(a,uint32(j)+uint32(_consts[103]))
av=int64(*_u32(a,uint32(z)))
U=32
V=base.I64_extend_i32_u(ah&q)+(av+int64(uint64(T)>>(uint(U)%64)))
*_u32(a,uint32(z))=uint32(V)
W=int64(uint64(V)>>(uint(U)%64))
A=j+8
if A!=56{j=A
S=W
goto c
}
B= *_i32(a,uint32(c)+4)
e=31
ai= *_i32(a,uint32(c))
f=1
*_i32(a,uint32(c))=B<<(uint(e)%32)|int32(uint32(ai)>>(uint(f)%32))
C= *_i32(a,uint32(c)+12)
D= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=C<<(uint(e)%32)|int32(uint32(D)>>(uint(f)%32))
*_i32(a,uint32(c)+4)=D<<(uint(e)%32)|int32(uint32(B)>>(uint(f)%32))
E= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+12)=E<<(uint(e)%32)|int32(uint32(C)>>(uint(f)%32))
F= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+16)=F<<(uint(e)%32)|int32(uint32(E)>>(uint(f)%32))
G= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+20)=G<<(uint(e)%32)|int32(uint32(F)>>(uint(f)%32))
H= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+24)=H<<(uint(e)%32)|int32(uint32(G)>>(uint(f)%32))
I= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+28)=I<<(uint(e)%32)|int32(uint32(H)>>(uint(f)%32))
J= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+32)=J<<(uint(e)%32)|int32(uint32(I)>>(uint(f)%32))
K= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+36)=K<<(uint(e)%32)|int32(uint32(J)>>(uint(f)%32))
L= *_i32(a,uint32(c)+44)
*_i32(a,uint32(c)+40)=L<<(uint(e)%32)|int32(uint32(K)>>(uint(f)%32))
N= *_i32(a,uint32(c)+48)
*_i32(a,uint32(c)+44)=N<<(uint(e)%32)|int32(uint32(L)>>(uint(f)%32))
O= *_i32(a,uint32(c)+52)
*_i32(a,uint32(c)+52)=base.I32_wrap_i64(W)<<(uint(e)%32)|int32(uint32(O)>>(uint(f)%32))
*_i32(a,uint32(c)+48)=O<<(uint(e)%32)|int32(uint32(N)>>(uint(f)%32))
aj= *(*int32)(unsafe.Add(a,_consts[104]))
Fn18331(m,b,aj,b+256)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
s=b+384
base.MemoryCopy(m,s,b,int32(256))
k=b+704
Fn18315(m,k,s)
a=m.M
t=b+640
aw=Fn18323(m,t,k)
a=m.M
Fn18315(m,k,t)
a=m.M
Fn18313(m,t,k,s)
a=m.M
ax= *_i64(a,uint32(b)+696)
*_i64(a,uint32(b)+632)=ax
ay= *_i64(a,uint32(b)+688)
*_i64(a,uint32(b)+624)=ay
az= *_i64(a,uint32(b)+680)
*_i64(a,uint32(b)+616)=az
aA= *_i64(a,uint32(b)+672)
*_i64(a,uint32(b)+608)=aA
aB= *_i64(a,uint32(b)+664)
*_i64(a,uint32(b)+600)=aB
aC= *_i64(a,uint32(b)+656)
*_i64(a,uint32(b)+592)=aC
aD= *_i64(a,uint32(b)+648)
*_i64(a,uint32(b)+584)=aD
aE= *_i64(a,uint32(b)+640)
*_i64(a,uint32(b)+576)=aE
P=b+512
g=b+448
Fn18313(m,P,b+576,g)
a=m.M
Fn18315(m,g,P)
a=m.M
u=0
X=0
al=m.G0
d=al-80
m.G0=d
aF= *_i64(a,uint32(g)+56)
*_i64(a,uint32(d)+72)=aF
aG= *_i64(a,uint32(g)+48)
*_i64(a,uint32(d)+64)=aG
aH= *_i64(a,uint32(g)+40)
*_i64(a,uint32(d)+56)=aH
aI= *_i64(a,uint32(g)+32)
*_i64(a,uint32(d)+48)=aI
aJ= *_i64(a,uint32(g)+24)
*_i64(a,uint32(d)+40)=aJ
aK= *_i64(a,uint32(g)+16)
*_i64(a,uint32(d)+32)=aK
aL= *_i64(a,uint32(g)+8)
*_i64(a,uint32(d)+24)=aL
aM= *_i64(a,uint32(g))
*_i64(a,uint32(d)+16)=aM
Fn18317(m,d+16)
a=m.M
h=u
l=X
n=X
i=u
v=u
d:if 7<uint32(h){w=h
o=l
p=n
x=i
goto b
}
if 7<uint32(i){w=h
o=l
p=n
x=i
goto b
}
aN= *_i64(a,uint32(d+16+i<<3))
Fn38031(m,d,aN,0,h)
a=m.M
aO= *_i64(a,uint32(d)+8)
aP= *_i64(a,uint32(d))
w=h|56
o=aO|l
p=aP|n
x=i+1
b: *_u8(a,uint32(l0+v))=uint8(p)
Y=8
Q=v+1
if Q!=56{h=w-8
l=int64(uint64(o)>>(uint(Y)%64))
n=o<<56|int64(uint64(p)>>(uint(Y)%64))
i=x
v=Q
goto d
}
m.G0=d+80
Fn18832(m,b+384,256)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn18832(m,b,256)
a=m.M
an=m.ExcPending
if an==0{m.G0=b+768
return
}
a:return
}
func Fn18456(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,t,b,k,u,v,l,w,c,x,y,d,z,A,f int32
var B,n,g,C,D,E,F,G,o,h,H,p,q,i,I,J int32
var K,L,j,N,O,P,Q,R,S,T,U,V,W,X,e int32
_,_=I,U
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
b=t-32
m.G0=b
k= *_i32(a,uint32(l0)+8)
if k&2048!=0{goto f
}
c= *_i32(a,uint32(l0)+12)
if c==0{goto c
}
x= *_i32(a,uint32(c))
if x!=256{goto c
}
y= *_i32(a,uint32(c)+24)
if y==0{goto c
}
d= *_i32(a,uint32(c)+20)
if d!=0{goto g
}
c:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9124258,511,8803505)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=0
Fn17930(m,6,134,f,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=f
b:m.G0=b+32
return e
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9124258,503,8803505)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
l=0
Fn17930(m,6,188,l,l)
a=m.M
w=m.ExcPending
if w==0{e=0
goto b
}
a:return 0
g:n= *_i32(a,uint32(d)+8)
if n!=0{goto h
}
g=9844351
i:C= *_i32(a,uint32(d)+96)
if C==0{goto j
}
o=0
if k&512==o{goto k
}
q=c
i=o
l:I=Fn17932(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(q)+24)
L= *_i32(a,uint32(d)+96)
j=m.T0[L].(func(*base.Module,int32,int32,int32)int32)(m,K,l1,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if j!=0{goto d
}
O=Fn17934(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto d
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9124258,533,8803505)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+20)=g
*_i32(a,uint32(b)+16)=S
Fn17930(m,6,234,8608799,b+16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d:U=Fn17935(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if i==0{goto m
}
Fn18622(m,i)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=j
goto b
h:g=n
goto i
j:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9124258,518,8803505)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=F
Fn17930(m,6,237,8608799,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=0
goto b
k:h=Fn18627(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if h!=0{goto n
}
p=c
o:q=p
i=h
goto l
n:p=h
goto o
m:W= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=W|2048
e=j
goto b
}
func Fn19165(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var G,b,r,H,I,k,J,K,s,L,N,O,P,Q,R,S int32
var T,h,U,V,W,t,X,u,Y,Z,aa,d,ab,l,c,ac int32
var i,ad,ae,af,ag,v,ah,ai,aj,ak,al,am,n,an,ao,ap int32
var aq,w,ar,f,as,at,x,au,y,g,j,z,A,av,B,aw int32
var C,ax,ay,o,p,q,D,az,aA,E,F,e int32
G=m.G0
b=G-80
m.G0=b
r= *_i32(a,uint32(l0)+4)
if r==0{goto f
}
K= *_i32(a,uint32(r))
s=b+4
if s!=0{goto g
}
h:N= *_i32(a,uint32(b)+4)
if b!=0{goto i
}
j:P= *_i32(a,uint32(b))
Q=Fn19065(m,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==162{goto k
}
aj=Fn19164(m,l0,l1,l2,b+16,b+12,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto e
}
Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9127078,348,9117817)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
n=0
Fn17930(m,35,109,n,n)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
e=n
c:m.G0=b+80
return e
f:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9127078,321,9117817)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=0
Fn17930(m,35,108,k,k)
a=m.M
J=m.ExcPending
if J==0{e=k
goto c
}
a:return 0
g:L= *_i32(a,uint32(K))
*_i32(a,uint32(s))=L
goto h
i:O= *_i32(a,uint32(N))
*_i32(a,uint32(b))=O
goto j
e:ap= *_i32(a,uint32(l0)+4)
aq= *_i32(a,uint32(ap))
w=b+8
if w!=0{goto l
}
m:f= *_i32(a,uint32(b)+12)
as= *_i32(a,uint32(b)+8)
at= *_i32(a,uint32(as))
if f!=at{e=0
goto c
}
x=b+16
au= *_i32(a,uint32(b)+8)
y= *_i32(a,uint32(au)+8)
g=0
if f==g{goto n
}
if f!=1{goto o
}
q=g
D=g
p:az=int32(*_u8(a,uint32(x+q)))
aA=int32(*_u8(a,uint32(y+q)))
E=D|(az^aA)
q:F=E
r:e=base.B2i32(F==0)
goto c
s:Fn17541(m,h)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto e
k:S= *_i32(a,uint32(b)+4)
T= *_i32(a,uint32(S)+4)
h=Fn17040(m,24147152,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if h==0{goto t
}
u=b+8
Y= *_i32(a,uint32(h)+4)
if u!=0{goto u
}
v:aa= *_i32(a,uint32(b)+8)
d=Fn19065(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
l=0
if d<=987{goto w
}
switch d-1102{case 0:goto x
case 1:goto y
case 2:goto z
case 3:goto A
default:}
switch d-988{case 0:goto B
case 1:goto C
default:}
switch d-1193{case 0:goto D
case 1:goto E
default:i=l
}
d:ad=Fn19164(m,l0,l1,l2,b+16,b+12,i)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto s
}
Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9127078,341,9117817)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
v=0
Fn17930(m,35,109,v,v)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17541(m,h)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e=0
goto c
t:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9127078,334,9117817)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
t=0
Fn17930(m,35,524556,t,t)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=0
goto c
u:Z= *_i32(a,uint32(Y))
*_i32(a,uint32(u))=Z
goto v
b:ac= *_i32(a,uint32(c))
i=ac
goto d
E:c=24170192
goto b
D:c=24170184
goto b
A:c=24170176
goto b
z:c=24170168
goto b
y:c=24170160
goto b
x:c=24170152
goto b
C:c=24170144
goto b
B:c=24170136
goto b
F:c=24170128
goto b
G:c=24170120
goto b
H:c=24170112
goto b
I:c=24170104
goto b
J:c=24170096
goto b
K:c=24170088
goto b
w:switch d-797{case 0:goto K
case 1:goto J
case 2:goto I
case 3:goto H
case 4:goto G
case 5,6,7,8,9,10,11,12:i=l
goto d
case 13:goto F
default:}
if d==163{c=24170080
goto b
}
i=l
goto d
l:ar= *_i32(a,uint32(aq)+4)
*_i32(a,uint32(w))=ar
goto m
n:F=0
goto r
o:j=g
z=g
L:A=x+j
av=int32(*_u8(a,uint32(A)))
B=y+j
aw=int32(*_u8(a,uint32(B)))
C=1
ax=int32(*_u8(a,uint32(A+C)))
ay=int32(*_u8(a,uint32(B+C)))
o=z|(av^aw)|(ax^ay)
p=j+2
if f&-2!=p{j=p
z=o
goto L
}
if f&1==0{E=o
goto q
}
q=p
D=o
goto p
}
func Fn19199(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,l,c,n,h,o,p,q,r,s,i,t,d,u,v,w int32
var x,y,z,A,B,e,C,D,E,F,G,H,I,J,f,K int32
var L,N,O,P,Q,R,S,g,T,U,V,W,X,Y,j,Z int32
var k int32
b=Fn19055(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
switch l1-21{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
default:}
Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9134218,179,8915890)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
j=0
Fn17930(m,33,112,j,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
b:k=0
i:return k
a:return 0
g: *_i32(a,uint32(l0)+16)=b
g=Fn17099(m,24340440)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+20)=g
if g==0{goto b
}
U= *_i32(a,uint32(g))
V=Fn17000(m,U,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto b
}
return 1
h: *_i32(a,uint32(l0)+16)=b
f=Fn17099(m,24340364)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+20)=f
if f==0{goto b
}
L= *_i32(a,uint32(f))
N=Fn17000(m,L,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto b
}
P=Fn19055(m,21)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0)+20)
S= *_i32(a,uint32(R)+4)
*_i32(a,uint32(S))=P
return 1
e: *_i32(a,uint32(l0)+16)=b
e=Fn17099(m,24339848)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+20)=e
if e==0{goto b
}
D= *_i32(a,uint32(e))
E=Fn17000(m,D,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto b
}
G=Fn19055(m,21)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+20)
J= *_i32(a,uint32(I)+8)
*_i32(a,uint32(J))=G
return 1
f: *_i32(a,uint32(l0)+16)=b
d=Fn17099(m,24340188)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+20)=d
if d==0{goto b
}
v= *_i32(a,uint32(d))
w=Fn17000(m,v,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto b
}
y=Fn19055(m,21)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+20)
B= *_i32(a,uint32(A)+20)
*_i32(a,uint32(B))=y
return 1
c: *_i32(a,uint32(l0)+16)=b
i=Fn17054(m,4)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+20)=i
if i==0{goto b
}
return 1
d: *_i32(a,uint32(l0)+16)=b
c=Fn17099(m,24339412)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+20)=c
if c==0{goto b
}
h=1
o= *_i32(a,uint32(c))
p=Fn17000(m,o,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{k=h
goto i
}
r= *_i32(a,uint32(l0)+20)
Fn17094(m,r,24339412)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
goto b
}
func Fn19554(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,v,b,w,g,c,x,e,h,y,z,A,d,i,B,C int32
var D,n,E,F,G,H,o,p,I,j,J,K,q,L,N,O int32
var P,Q,r,f,R,s,S,T,U,V,W,X,Y,t,Z,aa int32
var u,ab,l int32
_=F
k=0
v=m.G0
b=v-16
m.G0=b
if l2==k{goto e
}
w= *_i32(a,uint32(l2))
g=w
f:c=Fn19436(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c!=0{goto g
}
h:if c!=0{goto i
}
Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9125255,115,9208216)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
u=0
Fn17930(m,34,524303,u,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
l=k
d:m.G0=b+16
return l
e:g= -1
goto f
a:return 0
g: *_i32(a,uint32(c)+20)=11989
goto h
i:if 0<g{goto j
}
k:l=c
goto d
j:e=k
l:h=0
if l2==h{d=h
goto c
}
if e<0{d=h
goto c
}
y= *_i32(a,uint32(l2))
if y<=e{d=h
goto c
}
z= *_i32(a,uint32(l2)+4)
A= *_i32(a,uint32(z+e<<2))
d=A
c:i=Fn17099(m,24349412)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if i==0{goto m
}
F=Fn19448(m,c,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(d)+4)
o=59
p=Fn37989(m,H,o)
a=m.M
I=int32(*_u8(a,uint32(p)))
if I==o{goto n
}
j=0
o:if j==0{goto p
}
*_i32(a,uint32(b)+8)=j+1
N= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+12)=N
O= *_i32(a,uint32(i)+4)
P=Fn19743(m,O,l1,b+4,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto b
}
r= *_i32(a,uint32(d)+4)
f=Fn18841(m,r,j-r,9125255,134)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if f==0{goto b
}
s=Fn19059(m,f,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(i))=s
if s!=0{goto q
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9125255,138,9208216)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b))=f
Fn17930(m,34,119,8607791,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn18829(m,f,9125255,140)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:Fn19451(m,c,11990)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
l=0
goto d
q:Fn18829(m,f,9125255,143)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
t=e+1
if g!=t{e=t
goto l
}
goto k
m:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9125255,121,9208216)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
n=0
Fn17930(m,34,524301,n,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
n:j=p
goto o
p:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9125255,127,9208216)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
q=0
Fn17930(m,34,143,q,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
goto b
}
func Fn19626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,b,t,u,v,k,w,l,n,f,d,g,x,y,z,e int32
var A,B,h,C,D,E,F,G,H,i,I,J,K,L,N,O int32
var j,P,Q,R,S,o,p,q,T,r,U,V,c int32
_,_,_,_,_=t,D,J,Q,U
s=m.G0
b=s-80
m.G0=b
if l1==0{c=1
goto b
}
*_i32(a,uint32(b)+72)=l3
*_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=l2
t=Fn17237(m,l0,9792191,b- -64)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l1))
switch v{case 0:goto e
case 1:goto f
default:c=0
}
b:m.G0=b+80
return c
a:return 0
e: *_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l2+2
U=Fn17237(m,l0,9727555,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=1
goto b
f:k= *_i32(a,uint32(l1)+4)
if k==0{goto g
}
w= *_i32(a,uint32(k))
l=w
h:if l<=0{c=1
goto b
}
n=l2+2
f=0
i:d=0
g= *_i32(a,uint32(l1)+4)
if g==d{e=d
goto c
}
if f<0{e=d
goto c
}
x= *_i32(a,uint32(g))
if x<=f{e=d
goto c
}
y= *_i32(a,uint32(g)+4)
z= *_i32(a,uint32(y+f<<2))
e=z
c:A= *_i32(a,uint32(e))
switch A{case 0:goto j
case 1:goto k
default:c=d
goto b
}
g:l= -1
goto h
l:c=o
goto b
d:o=1
p=f+o
q= *_i32(a,uint32(l1)+4)
if q==0{goto m
}
T= *_i32(a,uint32(q))
r=T
n:if p<r{f=p
goto i
}
goto l
k:G= *_i32(a,uint32(e)+4)
H= *_i32(a,uint32(G))
i=Fn19785(m,0,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if i==0{c=d
goto b
}
*_i32(a,uint32(b)+56)=i
*_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=n
J=Fn17237(m,l0,9510116,b+48)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn18829(m,i,9132601,89)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(e)+4)
O= *_i32(a,uint32(N)+4)
j=Fn19785(m,0,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if j==0{c=d
goto b
}
*_i32(a,uint32(b)+32)=j
Q=Fn17237(m,l0,9742251,b+32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn18829(m,j,9132601,93)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto d
j:B= *_i32(a,uint32(e)+4)
h=Fn19785(m,0,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if h==0{c=d
goto b
}
*_i32(a,uint32(b)+24)=h
*_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=n
D=Fn17237(m,l0,9732637,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn18829(m,h,9132601,83)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto d
m:r= -1
goto n
}
func Fn19648(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,E,F,v,f,g,G,H,I,d,h,J,i,j,w,k int32
var K,L,N,O,l,n,x,o,P,Q,R,S,p,q,y,r int32
var T,U,V,W,s,t,z,u,X,Y,Z,A,aa,B,ab,ac int32
var C,ad,b,c,ae,af,D,ag,ah int32
e=Fn17099(m,24353848)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if e!=0{goto e
}
Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
Fn17929(m,9121009,43,8787137)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
C=0
Fn17930(m,34,524301,C,C)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
return 0
a:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
Fn17929(m,9121009,c,8787137)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
D=0
Fn17930(m,34,b,D,D)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
Fn17094(m,e,24353848)
a=m.M
ah=m.ExcPending
if ah==0{return 0
}
b:return 0
e:if l2==0{goto f
}
F= *_i32(a,uint32(l2))
v=F
g:if 0<v{goto h
}
i:return e
f:v= -1
goto g
h:f=0
j:g=0
if l2==g{d=g
goto d
}
if f<0{d=g
goto d
}
G= *_i32(a,uint32(l2))
if G<=f{d=g
goto d
}
H= *_i32(a,uint32(l2)+4)
I= *_i32(a,uint32(H+f<<2))
d=I
d:if d==0{goto c
}
h= *_i32(a,uint32(d)+4)
J=Fn37990(m,h,8787401)
a=m.M
if J==0{goto k
}
O=Fn37990(m,h,8787455)
a=m.M
if O==0{goto l
}
S=Fn37990(m,h,8471219)
a=m.M
if S==0{goto m
}
W=Fn37990(m,h,8471232)
a=m.M
if W!=0{goto n
}
s=524301
t=77
z= *_i32(a,uint32(e)+12)
if z==0{b=s
c=t
goto a
}
u= *_i32(a,uint32(d)+8)
if u==0{b=s
c=t
goto a
}
X=Fn37997(m,u)
a=m.M
Y=Fn17049(m,z,u,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if Y==0{b=s
c=t
goto a
}
c:A=f+1
if l2==0{goto o
}
aa= *_i32(a,uint32(l2))
B=aa
p:if A<B{f=A
goto j
}
goto i
k:i=524301
j=56
w= *_i32(a,uint32(e))
if w==0{b=i
c=j
goto a
}
k= *_i32(a,uint32(d)+8)
if k==0{b=i
c=j
goto a
}
K=Fn37997(m,k)
a=m.M
L=Fn17049(m,w,k,K)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L==0{b=i
c=j
goto a
}
goto c
l:l=524301
n=63
x= *_i32(a,uint32(e)+4)
if x==0{b=l
c=n
goto a
}
o= *_i32(a,uint32(d)+8)
if o==0{b=l
c=n
goto a
}
P=Fn37997(m,o)
a=m.M
Q=Fn17049(m,x,o,P)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if Q==0{b=l
c=n
goto a
}
goto c
m:p=524301
q=70
y= *_i32(a,uint32(e)+8)
if y==0{b=p
c=q
goto a
}
r= *_i32(a,uint32(d)+8)
if r==0{b=p
c=q
goto a
}
T=Fn37997(m,r)
a=m.M
U=Fn17049(m,y,r,T)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if U!=0{goto c
}
b=p
c=q
goto a
n:b=524550
c=81
goto a
o:B= -1
goto p
}
func Fn19800(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,C,e,q,r,D,g,s,l,E,F,t,d,u,G,h int32
var n,H,I,v,f,w,J,i,x,o,K,y,L,z,A,j int32
var N,k,B,p,O,c int32
b=0
C=int32(*_u8(a,uint32(l1)))
e=l1
q=b
r=C
f:if base.B2i32(uint32(base.I32_extend8_s(r)-48)<10)==0{c=b
goto a
}
D=int32(*_i8(a,uint32(e)))
g=D+q*10-48
if 255<uint32(g){c=b
goto a
}
s=e+1
l=int32(*_u8(a,uint32(s)))
if l==0{goto b
}
if l==46{goto b
}
if g!=0{e=s
q=g
r=l
goto f
}
c=b
a:return c
g: *_u8(a,uint32(l0))=uint8(g)
E=int32(*_u8(a,uint32(e+1)))
if E!=46{c=b
goto a
}
F=int32(*_u8(a,uint32(e+2)))
t=0
d=e+4
u=F
h:if base.B2i32(uint32(base.I32_extend8_s(u)-48)<10)==0{c=b
goto a
}
G=int32(*_i8(a,uint32(d-2)))
h=G+t*10-48
if 255<uint32(h){c=b
goto a
}
n=int32(*_u8(a,uint32(d-1)))
if n==0{goto c
}
if n==46{goto c
}
if h!=0{t=h
d=d+1
u=n
goto h
}
c=b
goto a
b:goto g
i: *_u8(a,uint32(l0)+1)=uint8(h)
H=int32(*_u8(a,uint32(d-1)))
if H!=46{c=b
goto a
}
I=int32(*_u8(a,uint32(d)))
v=0
f=d
w=I
j:if base.B2i32(uint32(base.I32_extend8_s(w)-48)<10)==0{c=b
goto a
}
J=int32(*_i8(a,uint32(f)))
i=J+v*10-48
if 255<uint32(i){c=b
goto a
}
x=f+1
o=int32(*_u8(a,uint32(x)))
if o==0{goto d
}
if o==46{goto d
}
if i!=0{v=i
f=x
w=o
goto j
}
c=b
goto a
c:goto i
k: *_u8(a,uint32(l0)+2)=uint8(i)
K=int32(*_u8(a,uint32(f+1)))
if K!=46{c=b
goto a
}
y=f+2
L=int32(*_u8(a,uint32(y)))
z=0
A=L
j=y
l:if base.B2i32(uint32(base.I32_extend8_s(A)-48)<10)==0{c=b
goto a
}
N=int32(*_i8(a,uint32(j)))
k=N+z*10-48
if 255<uint32(k){c=b
goto a
}
B=j+1
p=int32(*_u8(a,uint32(B)))
if p==0{goto e
}
if p==46{goto e
}
if k!=0{z=k
A=p
j=B
goto l
}
c=b
goto a
d:goto k
m: *_u8(a,uint32(l0)+3)=uint8(k)
O=int32(*_u8(a,uint32(j+1)))
c=base.B2i32(O==0)
goto a
e:goto m
}
func Fn20634(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,aw,b,h,O,P,Q,R,u,J,S,v,w,l,T,ax int32
var U,n,V,e,ay,f,x,W,X,Y,Z,y,K,aa,z,A int32
var o,ab,az,ac,p,ad,aA,aB,aC,aD,aE,ae,aF,aG,af,g int32
var B,ag,ah,ai,aj,C,L,ak,D,E,q,al,aH,am,r,an int32
var F,i,ao,ap,aq,ar,G,N,as,H,I,s,at,aI,au,t int32
var av,aJ,aK,aL,aM,d int32
var j,k int64
_,_,_,_=ay,aC,aJ,aK
c=0
aw=m.G0
b=aw-96
m.G0=b
if l0==c{d=c
goto a
}
if l1!=48{d=c
goto a
}
h=48
O= *_i32(a,uint32(l0)+20)
P= *_i32(a,uint32(l0)+16)
Q=P+384
if uint32(Q)<uint32(P){goto g
}
R=O
h: *_i32(a,uint32(l0)+16)=Q
*_i32(a,uint32(l0)+20)=R+0
u= *_i32(a,uint32(l0)+88)
if u!=0{goto i
}
w=l2
l=h
j:T=int32(uint32(l)>>6)
if T!=0{goto k
}
U=w
n=l
l:if n==0{goto c
}
*_i32(a,uint32(l0)+88)=n
if n==0{goto c
}
base.MemoryCopy(m,l0+24,U,n)
c:V=1
m:if V==0{d=c
goto a
}
e=l0+92
ay=Fn20515(m,e,l2,48)
a=m.M
j=3906369333256140342
*_i64(a,uint32(b)+88)=j
*_i64(a,uint32(b)+80)=j
*_i64(a,uint32(b)+72)=j
*_i64(a,uint32(b)+64)=j
*_i64(a,uint32(b)+56)=j
*_i64(a,uint32(b)+48)=j
f=48
x=b+f
W= *_i32(a,uint32(l0)+20)
X= *_i32(a,uint32(l0)+16)
Y=X+384
if uint32(Y)<uint32(X){goto n
}
Z=W
o: *_i32(a,uint32(l0)+16)=Y
*_i32(a,uint32(l0)+20)=Z+0
y= *_i32(a,uint32(l0)+88)
if y!=0{goto p
}
A=x
o=f
q:ab=int32(uint32(o)>>6)
if ab!=0{goto r
}
ac=A
p=o
s:if p==0{goto d
}
*_i32(a,uint32(l0)+88)=p
if p==0{goto d
}
base.MemoryCopy(m,l0+24,ac,p)
d:ad=1
t:if ad==0{d=c
goto a
}
aA=Fn20624(m,b+32,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if aA==0{d=c
goto a
}
aC=Fn20515(m,e,b+48,40)
a=m.M
aD=Fn20518(m,b,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if aD==0{d=c
goto a
}
base.MemoryFill(m,l0+16,int32(0),int32(76))
*_i64(a,uint32(l0)+8)=1167088121787636990
*_i64(a,uint32(l0))= -1167088121787636991
base.MemoryFill(m,l0+112,int32(0),int32(76))
*_i32(a,uint32(e)+16)= -1009589776
*_i64(a,uint32(e)+8)=1167088121787636990
*_i64(a,uint32(e))= -1167088121787636991
ae=48
aF=Fn20621(m,l0,l2,ae)
a=m.M
if aF==0{goto u
}
aG=Fn20519(m,l0+92,l2,ae)
a=m.M
af=aG
v:if af<=0{d=c
goto a
}
k=6655295901103053916
*_i64(a,uint32(b)+88)=k
*_i64(a,uint32(b)+80)=k
*_i64(a,uint32(b)+72)=k
*_i64(a,uint32(b)+64)=k
*_i64(a,uint32(b)+56)=k
*_i64(a,uint32(b)+48)=k
g=48
B=b+g
ag= *_i32(a,uint32(l0)+20)
ah= *_i32(a,uint32(l0)+16)
ai=ah+384
if uint32(ai)<uint32(ah){goto w
}
aj=ag
x: *_i32(a,uint32(l0)+16)=ai
*_i32(a,uint32(l0)+20)=aj+0
C= *_i32(a,uint32(l0)+88)
if C!=0{goto y
}
E=B
q=g
z:al=int32(uint32(q)>>6)
if al!=0{goto A
}
am=E
r=q
B:if r==0{goto e
}
*_i32(a,uint32(l0)+88)=r
if r==0{goto e
}
base.MemoryCopy(m,l0+24,am,r)
e:an=1
C:if an==0{d=c
goto a
}
F=b+32
i=16
ao= *_i32(a,uint32(l0)+20)
ap= *_i32(a,uint32(l0)+16)
aq=ap+128
if uint32(aq)<uint32(ap){goto D
}
ar=ao
E: *_i32(a,uint32(l0)+16)=aq
*_i32(a,uint32(l0)+20)=ar+0
G= *_i32(a,uint32(l0)+88)
if G!=0{goto F
}
I=F
s=i
G:at=int32(uint32(s)>>6)
if at!=0{goto H
}
au=I
t=s
I:if t==0{goto f
}
*_i32(a,uint32(l0)+88)=t
if t==0{goto f
}
base.MemoryCopy(m,l0+24,au,t)
f:av=1
J:if av==0{d=c
goto a
}
aJ=Fn20515(m,e,b+48,40)
a=m.M
aK=Fn20515(m,e,b,20)
a=m.M
Fn18832(m,b+32,16)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
Fn18832(m,b,20)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
d=1
a:m.G0=b+96
return d
g:R=O+1
goto h
k:Fn20622(m,l0,w,T)
a=m.M
U=w+l&-64
n=l&63
goto l
K:base.MemoryCopy(m,S,l2,h)
ax= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=ax+h
V=1
goto m
i:J=l0+24
S=J+u
if uint32(h+u|h)<64{goto K
}
v=64-u
if v!=0{goto L
}
M:Fn20622(m,l0,J,1)
a=m.M
base.MemoryFill(m,J,int32(0),int32(68))
w=l2+v
l=h-v
goto j
L:base.MemoryCopy(m,S,l2,v)
goto M
n:Z=W+1
goto o
r:Fn20622(m,l0,A,ab)
a=m.M
ac=A+o&-64
p=o&63
goto s
N:base.MemoryCopy(m,aa,x,f)
az= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=az+f
ad=1
goto t
p:K=l0+24
aa=K+y
if uint32(f+y|f)<64{goto N
}
z=64-y
if z!=0{goto O
}
P:Fn20622(m,l0,K,1)
a=m.M
base.MemoryFill(m,K,int32(0),int32(68))
A=x+z
o=f-z
goto q
O:base.MemoryCopy(m,aa,x,z)
goto P
b:return 0
u:af=0
goto v
w:aj=ag+1
goto x
A:Fn20622(m,l0,E,al)
a=m.M
am=E+q&-64
r=q&63
goto B
Q:base.MemoryCopy(m,ak,B,g)
aH= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=aH+g
an=1
goto C
y:L=l0+24
ak=L+C
if uint32(g+C|g)<64{goto Q
}
D=64-C
if D!=0{goto R
}
S:Fn20622(m,l0,L,1)
a=m.M
base.MemoryFill(m,L,int32(0),int32(68))
E=B+D
q=g-D
goto z
R:base.MemoryCopy(m,ak,B,D)
goto S
D:ar=ao+1
goto E
H:Fn20622(m,l0,I,at)
a=m.M
au=I+s&-64
t=s&63
goto I
T:base.MemoryCopy(m,as,F,i)
aI= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=aI+i
av=1
goto J
F:N=l0+24
as=N+G
if uint32(i+G|i)<64{goto T
}
H=64-G
if H!=0{goto U
}
V:Fn20622(m,l0,N,1)
a=m.M
base.MemoryFill(m,N,int32(0),int32(68))
I=F+H
s=i-H
goto G
U:base.MemoryCopy(m,as,F,H)
goto V
}
func Fn20797(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c int32
var f,g,h,i,d,j,e,k,l,n,o,p,q,r,s,t int64
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,J int64
var K,L,N int64
b=0
if l0==b{c=b
}else{if l2==0{c=b
}else{if l3!=424{c=b
}else{f= *_i64(a,uint32(l2))
if f!=3564118898783765835{c=b
}else{g= *_i64(a,uint32(l2)+8)
if g!=base.I64_extend_i32_u(l1){c=b
}else{h= *_i64(a,uint32(l2)+16)
i=int64(*_u32(a,uint32(l0)+372))
if h!=i{c=b
}else{d= *_i64(a,uint32(l2)+24)
j=int64(*_u32(a,uint32(l0)+368))
if d!=j{c=b
}else{e= *_i64(a,uint32(l2)+32)
if uint64(d)<uint64(e){c=b
}else{*_u32(a,uint32(l0)+376)=uint32(e)
k= *_i64(a,uint32(l2)+40)
l=int64(*_u8(a,uint32(l0)+380))
if k!=l{c=b
}else{n= *_i64(a,uint32(l2)+48)
*_u32(a,uint32(l0)+396)=uint32(n)
o= *_i64(a,uint32(l2)+56)
*_i64(a,uint32(l0))=o
p= *_i64(a,uint32(l2)+64)
*_i64(a,uint32(l0)+8)=p
q= *_i64(a,uint32(l2)+72)
*_i64(a,uint32(l0)+16)=q
r= *_i64(a,uint32(l2)+80)
*_i64(a,uint32(l0)+24)=r
s= *_i64(a,uint32(l2)+88)
*_i64(a,uint32(l0)+32)=s
t= *_i64(a,uint32(l2)+96)
*_i64(a,uint32(l0)+40)=t
u= *_i64(a,uint32(l2)+104)
*_i64(a,uint32(l0)+48)=u
v= *_i64(a,uint32(l2)+112)
*_i64(a,uint32(l0)+56)=v
w= *_i64(a,uint32(l2)+120)
*_i64(a,uint32(l0)+64)=w
x= *_i64(a,uint32(l2)+128)
*_i64(a,uint32(l0)+72)=x
y= *_i64(a,uint32(l2)+136)
*_i64(a,uint32(l0)+80)=y
z= *_i64(a,uint32(l2)+144)
*_i64(a,uint32(l0)+88)=z
A= *_i64(a,uint32(l2)+152)
*_i64(a,uint32(l0)+96)=A
B= *_i64(a,uint32(l2)+160)
*_i64(a,uint32(l0)+104)=B
C= *_i64(a,uint32(l2)+168)
*_i64(a,uint32(l0)+112)=C
D= *_i64(a,uint32(l2)+176)
*_i64(a,uint32(l0)+120)=D
E= *_i64(a,uint32(l2)+184)
*_i64(a,uint32(l0)+128)=E
F= *_i64(a,uint32(l2)+192)
*_i64(a,uint32(l0)+136)=F
G= *_i64(a,uint32(l2)+200)
*_i64(a,uint32(l0)+144)=G
H= *_i64(a,uint32(l2)+208)
*_i64(a,uint32(l0)+152)=H
I= *_i64(a,uint32(l2)+216)
*_i64(a,uint32(l0)+160)=I
J= *_i64(a,uint32(l2)+224)
*_i64(a,uint32(l0)+168)=J
K= *_i64(a,uint32(l2)+232)
*_i64(a,uint32(l0)+176)=K
L= *_i64(a,uint32(l2)+240)
*_i64(a,uint32(l0)+184)=L
N= *_i64(a,uint32(l2)+248)
*_i64(a,uint32(l0)+192)=N
base.MemoryCopy(m,l0+200,l2+256,int32(168))
c=1
}
}
}
}
}
}
}
}
}
return c
}
func Fn20920(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var K,b,c,e,p,L,N,O,q,d,f,g,r,s,P,h int32
var i,t,u,v,Q,w,x,j,y,z,A,B,k,C,D,R int32
var E,l,F,G,S,H,n,I,o,J,T int32
var U,V,W,X int64
K=m.G0
b=K-48
m.G0=b
U= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(b)+24)=U
V= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(b)+16)=V
W= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(b)+8)=W
X= *_i64(a,uint32(l3))
*_i64(a,uint32(b))=X
c=l0
e=l4
a:p=int32(*_u8(a,uint32(l2)))
L=p+1
*_u8(a,uint32(l2))=uint8(L)
*_u8(a,uint32(b)+32)=uint8(p)
N=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,b,l5,l6)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N==0{goto c
}
q=24445584
d=128
d:f=q
g=0
e:r=f+2
s=g+d<<1
P=int32(*_u16(a,uint32(f)+2))
h=s
i=g
f:t=c+h
u=c+i
v=int32(*_u16(a,uint32(u)))
Q=int32(*_u16(a,uint32(t)))
w=Q*P
x=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(w)*5039)>>24))*62207+w
j=base.I32_extend16_s(x-3329)
y=0
if y<j{goto g
}
z=y
h:A=j>>15&x|z
B=v-A
k=base.I32_extend16_s(B)
C=0
if C<k{goto i
}
D=C
j:R=int32(uint32(k)>>15)&(B+3329)|D
*_u16(a,uint32(t))=uint16(R)
E=v+A
l=base.I32_extend16_s(E-3329)
F=0
if F<l{goto k
}
G=F
l:S=int32(uint32(l)>>15)&E|G
*_u16(a,uint32(u))=uint16(S)
H=2
n=h+H
I=i+H
if uint32(c+I)<uint32(c+s){h=n
i=I
goto f
}
if n-2<510{f=r
g=n
goto e
}
if 3<uint32(d){q=r
d=int32(uint32(d)>>1)
goto d
}
o=1
if o<e{c=c+512
e=e-o
goto a
}
J=o
m:Fn18832(m,b,33)
a=m.M
T=m.ExcPending
if T==0{m.G0=b+48
return J
}
b:return 0
c:J=0
goto m
g:z=j
goto h
i:D=k
goto j
k:G=l
goto l
}
func Fn21927(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,A,c,q,r,e,h,i,k,j,l,B,C,D,s,E int32
var F,G,n,d,o,f,t,u,v,H,I,J,K,w,L,x int32
var y,z,N,O,P,Q,R,p,S,T,b int32
g=0
A=m.G0
c=A-16
m.G0=c
if l0==g{goto g
}
q=1
if l1==0{b=q
goto b
}
r= *_i32(a,uint32(l1))
if r==0{b=q
goto b
}
e=l1
h=0
i=r
k=g
j=g
l=g
h:B=int32(*_u8(a,uint32(i)))
switch B-112{case 0:goto i
default:n=h
d=k
o=j
f=l
case 3:goto j
}
c:t=e+20
u= *_i32(a,uint32(t))
if u!=0{e=t
h=n
i=u
k=d
j=o
l=f
goto h
}
if d!=0{goto k
}
l:if f==0{goto m
}
x=l0+16
*_i32(a,uint32(l0)+80)=x
y=64
*_i32(a,uint32(c)+12)=y
z=l0+80
N=Fn18914(m,f,z,y,c+12)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto n
}
d:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9121808,713,8569249)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
p=0
Fn17930(m,57,154,p,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn18832(m,x,64)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(z))=0
b=p
b:m.G0=c+16
return b
g:b=g
goto b
e:n=h
d=k
o=j
f=l
goto c
f:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9109779,s,8675794)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(c))=i
Fn17930(m,57,252,9040380,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b=0
goto b
j:D=Fn37990(m,9072677,i+1)
a=m.M
if D!=0{goto e
}
if j==0{n=h
d=k
o=e
f=e
goto c
}
s=374
goto f
i:C=Fn37990(m,8594314,i+1)
a=m.M
if C!=0{goto e
}
if h==0{n=e
d=e
o=j
f=l
goto c
}
s=363
goto f
a:return 0
k:v=0
H= *_i32(a,uint32(d)+4)
if H!=4{b=v
goto b
}
I= *_i32(a,uint32(l0)+4)
Fn18829(m,I,9121808,699)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(d)+8)
w=Fn18840(m,K,9121808,700)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+4)=w
if w==0{b=v
goto b
}
goto l
m:b=1
goto b
n:P= *_i32(a,uint32(c)+12)
if P==64{b=1
goto b
}
goto d
goto d
}
func Fn23207(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,k,c,g,l,n,e,h,o,p,z,b,q,A,B,r int32
var s,t,C,D,u,v,E,w,x,d,F,y,G,H,I,i int32
var j int32
var J,K,L,N,O,P,Q,R,S,T,U,V int64
f=1
*_u8(a,uint32(l0)+64)=uint8(f)
k= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(k))
*_i32(a,uint32(l0)+88)=l1
g= *_i32(a,uint32(l0)+84)
l=16
n= -16711936
e=8
h=int32(uint32((g^base.I32_rotr(g,l))&n)>>(uint(e)%32))^base.I32_rotr(g,e)+f
o=int32(uint32((h^base.I32_rotr(h,l))&n)>>(uint(e)%32))^base.I32_rotr(h,e)
*_i32(a,uint32(l0)+84)=o
*_i32(a,uint32(l0)+68)=0
p=3007000
*_i32(a,uint32(l0)+52)=p
z= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=z+f
b= *_i32(a,uint32(k))
q= *_i32(a,uint32(l0)+56)
A= *_i32(a,uint32(l0)+64)
B= *_i32(a,uint32(l0)+60)
r=q+B+6014000
s=q+A+r+p
t=s+r
C= *_i32(a,uint32(l0)+76)
D= *_i32(a,uint32(l0)+72)
u=s+D+t
v=t+C+u
E= *_i32(a,uint32(l0)+80)
w=u+E+v
x=o+v+w
*_i32(a,uint32(l0)+92)=x
*_i32(a,uint32(l0)+96)=l1+w+x
J= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(b)+80)=J
K= *_i64(a,uint32(l0)+60)
*_i64(a,uint32(b)+56)=K
L= *_i64(a,uint32(l0)+52)
*_i64(a,uint32(b)+48)=L
N= *_i64(a,uint32(l0)+92)
*_i64(a,uint32(b)+88)=N
O= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(b)+72)=O
P= *_i64(a,uint32(l0)+68)
*_i64(a,uint32(b)+64)=P
d=l0+52
F=int32(*_u8(a,uint32(l0)+43))
if F!=2{goto a
}
b:Q= *_i64(a,uint32(d)+40)
*_i64(a,uint32(b)+40)=Q
R= *_i64(a,uint32(d)+32)
*_i64(a,uint32(b)+32)=R
S= *_i64(a,uint32(d)+24)
*_i64(a,uint32(b)+24)=S
T= *_i64(a,uint32(d)+16)
*_i64(a,uint32(b)+16)=T
U= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+8)=U
V= *_i64(a,uint32(d))
*_i64(a,uint32(b))=V
i=0
*_i32(a,uint32(c)+96)=i
*_i32(a,uint32(c)+128)=i
*_i32(a,uint32(c)+104)=i
j= -1
*_i32(a,uint32(c)+108)=j
*_i32(a,uint32(c)+112)=j
*_i32(a,uint32(c)+116)=j
return
a:y= *_i32(a,uint32(l0)+4)
G= *_i32(a,uint32(y))
H= *_i32(a,uint32(G)+60)
m.T0[H].(func(*base.Module,int32))(m,y)
a=m.M
I=m.ExcPending
if I==0{goto b
}
return
}
func Fn23282(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var b,j,t int64
var E,e,f,k,g,F,l,n,G,H,u,v,d,o,h,w int32
var I,x,y,J,K,L,z,i,A,B,p,q,C,N,r,D int32
var s,c,O,P,Q,R,S,T,U,V int32
b=l1
if!(uint64(b)<=72057594037927935){*_u8(a,uint32(l0)+8)=uint8(b)
s=base.I32_wrap_i64(b)
c=128
O=int32(uint32(s)>>8)|c
*_u8(a,uint32(l0)+7)=uint8(O)
P=int32(uint32(s)>>15)|c
*_u8(a,uint32(l0)+6)=uint8(P)
Q=int32(uint32(s)>>22)|c
*_u8(a,uint32(l0)+5)=uint8(Q)
R=base.I32_wrap_i64(int64(uint64(b)>>29))|c
*_u8(a,uint32(l0)+4)=uint8(R)
S=base.I32_wrap_i64(int64(uint64(b)>>36))|c
*_u8(a,uint32(l0)+3)=uint8(S)
T=base.I32_wrap_i64(int64(uint64(b)>>43))|c
*_u8(a,uint32(l0)+2)=uint8(T)
U=base.I32_wrap_i64(int64(uint64(b)>>50))|c
*_u8(a,uint32(l0)+1)=uint8(U)
V=base.I32_wrap_i64(int64(uint64(b)>>57))|c
*_u8(a,uint32(l0))=uint8(V)
return 9
}
E=m.G0
e=E-16
j=b
f=1
k=e+3
g=0
a:F=base.I32_wrap_i64(j)|128
*_u8(a,uint32(g+(e+6)))=uint8(F)
l=1
n=g+l
t=int64(uint64(j)>>7)
if t!=0{j=t
f=f+l
k=k+l
g=n
goto a
}
G=int32(*_u8(a,uint32(e)+6))
H=G&127
*_u8(a,uint32(e)+6)=uint8(H)
u=f&3
v=0
if 4<=uint32(f){goto b
}
A=g
B=v
c:p=l0+B
q=e+6+A
C=u
d:N=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(p))=uint8(N)
r=1
D=C-r
if D!=0{p=p+r
q=q-r
C=D
goto d
}
e:return n
b:d=k
o=v
f:h=l0+o
w=3
I=int32(*_u8(a,uint32(d+w)))
*_u8(a,uint32(h))=uint8(I)
x=1
y=2
J=int32(*_u8(a,uint32(d+y)))
*_u8(a,uint32(h+x))=uint8(J)
K=int32(*_u8(a,uint32(d+x)))
*_u8(a,uint32(h+y))=uint8(K)
L=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(h+w))=uint8(L)
z=4
i=o+z
if f&-4!=i{d=d-z
o=i
goto f
}
if u==0{goto e
}
A=i^ -1+n
B=i
goto c
}
func Fn23308(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,p,b,j,q,r,s,t,u,v,w,x,c,k,l,y int32
var z,A,B,C,d,e,n,o,D,E,F,G,g,h,H,I int32
var J,K,L,N,O,i,P,Q,R,S int32
var T,U,V,W int64
f=0
p=m.G0
b=p-80
m.G0=b
*_i32(a,uint32(b)+64)=f
*_i32(a,uint32(b)+24)=f
j= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+60)=j
*_i32(a,uint32(b)+20)=j
T= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+40)=T
U= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+48)=U
q= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+56)=q
r=int32(*_u8(a,uint32(l0)+17))
if r&32==f{goto h
}
i:u= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+16)=u
V= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=V
W= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=W
v=int32(*_u8(a,uint32(l1)+17))
if v&32==0{goto j
}
k:c=int32(*_u8(a,uint32(l2)+4))
k=int32(*_u16(a,uint32(b)+56))
l=514
if k&l!=l{goto b
}
y=int32(*_u8(a,uint32(b)+58))
if y!=c&255{goto b
}
z= *_i32(a,uint32(b)+48)
d=c
e=z
c:n=int32(*_u16(a,uint32(b)+16))
o=514
if n&o!=o{goto d
}
D=int32(*_u8(a,uint32(b)+18))
if D!=d&255{goto d
}
E= *_i32(a,uint32(b)+8)
g=E
l:if e==0{goto e
}
if g!=0{goto m
}
e:h=0
if l3==h{i=h
goto f
}
H=7
*_u8(a,uint32(l3))=uint8(H)
i=h
f:P= *_i32(a,uint32(b)+64)
if P!=0{goto n
}
o:R= *_i32(a,uint32(b)+24)
if R!=0{goto p
}
g:m.G0=b+80
return i
h:s=int32(*_u16(a,uint32(b)+56))
t=s&36863|16384
*_u16(a,uint32(b)+56)=uint16(t)
goto i
j:w=int32(*_u16(a,uint32(b)+16))
x=w&36863|16384
*_u16(a,uint32(b)+16)=uint16(x)
goto k
b:if k&1!=0{d=c
e=0
goto c
}
A=Fn22866(m,b+40,c&255)
a=m.M
B=m.ExcPending
if B==0{C=int32(*_u8(a,uint32(l2)+4))
d=C
e=A
goto c
}
a:return 0
m:I= *_i32(a,uint32(l2)+8)
J= *_i32(a,uint32(b)+52)
K= *_i32(a,uint32(b)+12)
L= *_i32(a,uint32(l2)+12)
N=m.T0[L].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,I,J,e,K,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i=N
goto f
d:if n&1!=0{goto e
}
F=Fn22866(m,b,d&255)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g=F
goto l
n:Fn22978(m,b+40)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto o
p:Fn22978(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto g
goto g
}
func Fn23535(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,p,q,L,r,s,N,t,u,O,c,v,i,j,w,x int32
var y,P,Q,d,z,e,A,k,l,B,C,D,R,S,f,E int32
var g,F,n,o,G,H,I,T,U,h,J,K int32
if l0!=0{b=l0
for{p= *_i32(a,uint32(b)+28)
if p==0{}else{q= *_i32(a,uint32(p)+24)
L= *_i32(a,uint32(l1))
if q<=L{}else{*_i32(a,uint32(l1))=q
}
}
r= *_i32(a,uint32(b)+36)
if r==0{}else{s= *_i32(a,uint32(r)+24)
N= *_i32(a,uint32(l1))
if s<=N{}else{*_i32(a,uint32(l1))=s
}
}
t= *_i32(a,uint32(b)+52)
if t==0{}else{u= *_i32(a,uint32(t)+24)
O= *_i32(a,uint32(l1))
if u<=O{}else{*_i32(a,uint32(l1))=u
}
}
c= *_i32(a,uint32(b)+20)
if c==0{}else{v= *_i32(a,uint32(c))
if v<=0{}else{i=c+8
j=v
w=0
for{x= *_i32(a,uint32(i))
if x==0{d=j
}else{y= *_i32(a,uint32(x)+24)
P= *_i32(a,uint32(l1))
if y<=P{d=j
}else{*_i32(a,uint32(l1))=y
Q= *_i32(a,uint32(c))
d=Q
}
}
z=w+1
if z<d{i=i+16
j=d
w=z
continue
}
break
break
}
}
}
e= *_i32(a,uint32(b)+32)
if e==0{}else{A= *_i32(a,uint32(e))
if A<=0{}else{k=e+8
l=A
B=0
for{C= *_i32(a,uint32(k))
if C==0{f=l
}else{D= *_i32(a,uint32(C)+24)
R= *_i32(a,uint32(l1))
if D<=R{f=l
}else{*_i32(a,uint32(l1))=D
S= *_i32(a,uint32(e))
f=S
}
}
E=B+1
if E<f{k=k+16
l=f
B=E
continue
}
break
break
}
}
}
g= *_i32(a,uint32(b)+40)
if g==0{}else{F= *_i32(a,uint32(g))
if F<=0{}else{n=g+8
o=F
G=0
for{H= *_i32(a,uint32(n))
if H==0{h=o
}else{I= *_i32(a,uint32(H)+24)
T= *_i32(a,uint32(l1))
if I<=T{h=o
}else{*_i32(a,uint32(l1))=I
U= *_i32(a,uint32(g))
h=U
}
}
J=G+1
if J<h{n=n+16
o=h
G=J
continue
}
break
break
}
}
}
K= *_i32(a,uint32(b)+44)
if K!=0{b=K
continue
}
break
break
}
}else{}
return
}
func Fn23591(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,l,c,d,B,C,f,n,o,g,D,h,E,i,j,k int32
var p,F,G,q,r,s,H,t,u,v,e,I,J,w,x,K int32
var L,y,N,b,z int32
A=int32(*_u8(a,uint32(l5)+43))
if A==2{goto d
}
if l1==0{goto e
}
if l2!=0{goto f
}
l=129
g:c=l1
d=0
h:B=int32(*_u8(a,uint32(c)+8))
if B!=l{b=d
goto a
}
C=int32(*_u8(a,uint32(c)+9))
if l4&C==0{b=d
goto a
}
if l2==0{goto b
}
f= *_i32(a,uint32(c)+16)
if f==0{goto b
}
n= *_i32(a,uint32(l2))
if n<=0{goto i
}
o= *_i32(a,uint32(f))
if o<=0{goto j
}
g=0
k:D= *_i32(a,uint32(l2+g<<4)+12)
h=0
l:E= *_i32(a,uint32(f+4+h<<2))
i=D
j=E
m:k=int32(*_u8(a,uint32(j)))
p=int32(*_u8(a,uint32(i)))
if k==p{goto n
}
F=int32(*_u8(a,uint32(k)+uint32(_consts[105])))
G=int32(*_u8(a,uint32(p)+uint32(_consts[105])))
if F!=G{goto o
}
p:q=1
i=i+q
j=j+q
goto m
d:return-1
e:return 0
f:l=130
goto g
q:return b
a:z= *_i32(a,uint32(c)+32)
if z!=0{c=z
d=b
goto h
}
goto q
b:H=int32(*_u8(a,uint32(c)+10))
if H!=0{b= -1
goto a
}
t= *_i32(a,uint32(l0)+120)
if t!=0{goto r
}
u=l0
s:v= *_i32(a,uint32(u)+128)
if v!=0{goto t
}
u:x=Fn23770(m,l0,c,l5,l6)
a=m.M
K=m.ExcPending
if K!=0{goto v
}
L= *_i32(a,uint32(l0))
*_i32(a,uint32(L)+68)= -1
if x!=0{y=x
goto c
}
b=d
goto a
i:b=d
goto a
j:b=d
goto a
w:b=d
goto a
x:s=g+1
if s!=n{g=s
goto k
}
goto w
o:r=h+1
if r!=o{h=r
goto l
}
goto x
n:if k!=0{goto p
}
goto b
c:N= *_i32(a,uint32(y+l3<<2)+16)
b=N|d
goto a
r:u=t
goto s
t:e=v
y:I= *_i32(a,uint32(e))
if c==I{goto z
}
A:w= *_i32(a,uint32(e)+4)
if w!=0{e=w
goto y
}
goto u
z:J= *_i32(a,uint32(e)+12)
if J==l6{y=e
goto c
}
goto A
v:return 0
}
func Fn23657(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,x,V,y,z,W,A,X,Y,g,Z,aa,l,B,ab,ac int32
var ad,ae,h,i,n,C,o,af,D,E,ag,F,ah,ai,aj,ak int32
var G,al,am,p,b,an,j,ao,H,q,I,r,ap,aq,ar,as int32
var at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,J,aF,s,aG int32
var aH,e,aI,aJ,c,aK,k,aL,K,t,L,u,aM,aN,aO,aP int32
var aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,N,a2,v,a3 int32
var a4,f,O,P,Q,R,w,S,T,a5 int32
var U int64
d= *_i32(a,uint32(l1)+12)
x=int32(*_u8(a,uint32(d)))
if x==176{goto p
}
y=x
q:z=y&255
if z!=177{goto r
}
A=d
s:X= *_i32(a,uint32(A)+20)
Y= *_i32(a,uint32(X))
g=Y
t:Z=int32(*_u8(a,uint32(l1)+5))
if Z&16!=0{goto u
}
l=0
v:U=base.I64_extend_i32_s(g)+1
B= *_i32(a,uint32(l0))
if B!=0{goto w
}
ad=Fn22859(m,U)
a=m.M
ae=m.ExcPending
if ae!=0{goto x
}
h=ad
y:if h!=0{goto z
}
A:return h
p:V=int32(*_u8(a,uint32(d)+2))
y=V
goto q
r:if z!=139{g=1
goto t
}
W= *_i32(a,uint32(d)+20)
A=W
goto s
u:aa= *_i32(a,uint32(l1)+20)
l=aa
goto v
w:ab=Fn22872(m,B,U)
a=m.M
ac=m.ExcPending
if ac==0{h=ab
goto y
}
x:return 0
z:if 0<g{goto B
}
C:a5=0
*_u8(a,uint32(g+h))=uint8(a5)
goto A
B:i=8
n=h
C=g
D:o=int32(*_u8(a,uint32(d)))
if o==176{goto E
}
D=o
F:E=D&255
if E!=177{goto G
}
F=d
H:ah= *_i32(a,uint32(F)+20)
ai= *_i32(a,uint32(ah))
if ai<2{p=d
goto e
}
if o!=139{goto I
}
J:ak= *_i32(a,uint32(d)+20)
G=ak
K:al= *_i32(a,uint32(G)+20)
am= *_i32(a,uint32(al+i))
p=am
e:b=p
a:an=int32(*_u8(a,uint32(b)))
j=an
L:switch j-139{case 0:goto M
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto c
case 29:goto N
case 31:goto O
case 33:goto P
case 38:goto f
case 39:goto Q
default:}
if j==36{goto R
}
c:aD=int32(*_u16(a,uint32(b)+5))
if aD&1056!=0{goto S
}
if j==176{goto T
}
U:aF=int32(*_u8(a,uint32(b)+1))
s=aF
g:e=base.I32_extend8_s(s)
h:if l==0{w=e
goto i
}
aI= *_i32(a,uint32(l)+20)
aJ= *_i32(a,uint32(aI+i))
c=aJ
b:aK=int32(*_u8(a,uint32(c)))
k=aK
V:switch k-139{case 0:goto W
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto d
case 29:goto X
case 31:goto Y
case 33:goto Z
case 38:goto j
case 39:goto aa
default:}
if k==36{goto ab
}
d:a0=int32(*_u16(a,uint32(c)+5))
if a0&1056!=0{goto ac
}
if k==176{goto ad
}
ae:a2=int32(*_u8(a,uint32(c)+1))
v=a2
k:f=base.I32_extend8_s(v)
l:if e<65{goto m
}
if f<65{goto m
}
O=67
if 66<uint32(f){goto af
}
P=65
ag:if 66<uint32(e){goto ah
}
Q=P
ai:w=Q
i: *_u8(a,uint32(n))=uint8(w)
S=1
T=C-S
if T!=0{i=i+16
n=n+S
C=T
goto D
}
goto C
E:af=int32(*_u8(a,uint32(d)+2))
D=af
goto F
G:if E!=139{p=d
goto e
}
ag= *_i32(a,uint32(d)+20)
F=ag
goto H
I:aj=int32(*_u8(a,uint32(d)+2))
if aj!=139{G=d
goto K
}
goto J
R:aG= *_i32(a,uint32(b)+8)
aH=Fn23415(m,aG,0)
a=m.M
e=base.I32_extend8_s(aH)
goto h
f:aB= *_i32(a,uint32(b)+20)
aC= *_i32(a,uint32(aB+8))
b=aC
goto a
P:aA=int32(*_u8(a,uint32(b)+1))
if aA!=88{goto c
}
goto f
Q:av= *_i32(a,uint32(b)+12)
aw= *_i32(a,uint32(av)+20)
ax= *_i32(a,uint32(aw)+20)
ay=int32(*_i16(a,uint32(b)+32))
az= *_i32(a,uint32(ax+ay<<4+8))
b=az
goto a
M:as= *_i32(a,uint32(b)+20)
at= *_i32(a,uint32(as)+20)
au= *_i32(a,uint32(at+8))
b=au
goto a
n:I=68
r=int32(*_i16(a,uint32(b)+32))
if r<0{s=I
goto g
}
ap=int32(*_i16(a,uint32(q)+34))
if ap<=r{s=I
goto g
}
aq= *_i32(a,uint32(q)+4)
ar=int32(*_u8(a,uint32(aq+r*12)+5))
e=base.I32_extend8_s(ar)
goto h
O:H= *_i32(a,uint32(b)+44)
if H==0{goto c
}
q=H
goto n
N:ao= *_i32(a,uint32(b)+44)
q=ao
goto n
S:aE= *_i32(a,uint32(b+12))
b=aE
goto a
T:J=int32(*_u8(a,uint32(b)+2))
if J!=176{j=J
goto L
}
goto U
ab:a3= *_i32(a,uint32(c)+8)
a4=Fn23415(m,a3,0)
a=m.M
f=base.I32_extend8_s(a4)
goto l
j:aY= *_i32(a,uint32(c)+20)
aZ= *_i32(a,uint32(aY+8))
c=aZ
goto b
Z:aX=int32(*_u8(a,uint32(c)+1))
if aX!=88{goto d
}
goto j
aa:aS= *_i32(a,uint32(c)+12)
aT= *_i32(a,uint32(aS)+20)
aU= *_i32(a,uint32(aT)+20)
aV=int32(*_i16(a,uint32(c)+32))
aW= *_i32(a,uint32(aU+aV<<4+8))
c=aW
goto b
W:aP= *_i32(a,uint32(c)+20)
aQ= *_i32(a,uint32(aP)+20)
aR= *_i32(a,uint32(aQ+8))
c=aR
goto b
o:L=68
u=int32(*_i16(a,uint32(c)+32))
if u<0{v=L
goto k
}
aM=int32(*_i16(a,uint32(t)+34))
if aM<=u{v=L
goto k
}
aN= *_i32(a,uint32(t)+4)
aO=int32(*_u8(a,uint32(aN+u*12)+5))
f=base.I32_extend8_s(aO)
goto l
Y:K= *_i32(a,uint32(c)+44)
if K==0{goto d
}
t=K
goto o
X:aL= *_i32(a,uint32(c)+44)
t=aL
goto o
ac:a1= *_i32(a,uint32(c+12))
c=a1
goto b
ad:N=int32(*_u8(a,uint32(c)+2))
if N!=176{k=N
goto V
}
goto ae
m:if f<65{goto aj
}
R=f
ak:w=R|64
goto i
af:P=O
goto ag
ah:Q=O
goto ai
aj:R=e
goto ak
}
func Fn23802(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,E,F,G,r,H,I,J,e,f,K,L,N,s,O int32
var P,Q,R,d,t,l,g,u,n,o,v,w,x,y,p,z int32
var h,i,j,A,B,k,S,T,U,q,V,W,X int32
var C,D int64
b= *_i32(a,uint32(l2))
c=int32(*_u16(a,uint32(b)+16))
E=int32(*_u8(a,uint32(c&63)+uint32(_consts[106])))
switch E-1{case 0,1,3:goto g
case 2:goto h
default:}
q= *_i32(a,uint32(l0))
V=int32(*_u8(a,uint32(q)+17))
if V&144!=0{goto i
}
X=1
*_u16(a,uint32(q)+16)=uint16(X)
c:return
h:s=514
if c&s!=s{goto d
}
O=int32(*_u8(a,uint32(b)+18))
if O!=1{goto d
}
P= *_i32(a,uint32(b)+8)
d=P
j:if d==0{goto c
}
t=int32(*_u8(a,uint32(d)))
if t==0{goto k
}
l=d
g=d
u=t
l:n=l+1
o=int32(*_i8(a,uint32(l)+1))
if uint32(u&255)<192{goto m
}
if-65<o{goto n
}
v=n
w=g
o:x=1
y=w+x
p=v+x
z=int32(*_i8(a,uint32(p)))
if z< -64{v=p
w=y
goto o
}
h=p
i=y
j=z
e:if j!=0{l=h
g=i
u=j
goto l
}
A=h
B=i
p:D=base.I64_extend_i32_s(A-B)
k= *_i32(a,uint32(l0))
S=int32(*_u8(a,uint32(k)+17))
if S&144!=0{goto q
}
U=4
*_u16(a,uint32(k)+16)=uint16(U)
*_i64(a,uint32(k))=D
return
g:if c&2==0{goto f
}
F=int32(*_u8(a,uint32(b)+18))
if F!=1{goto f
}
G= *_i32(a,uint32(b)+12)
e=G
b:C=base.I64_extend_i32_s(e)
f= *_i32(a,uint32(l0))
K=int32(*_u8(a,uint32(f)+17))
if K&144!=0{goto r
}
N=4
*_u16(a,uint32(f)+16)=uint16(N)
*_i64(a,uint32(f))=C
return
f:if c&16!=0{goto s
}
if c&1!=0{e=0
goto b
}
I=Fn22983(m,b,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=I
goto b
s:r= *_i32(a,uint32(b)+12)
if c&1024==0{e=r
goto b
}
H= *_i32(a,uint32(b))
e=H+r
goto b
a:return
r:Fn22916(m,f,C)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
d:if c&1!=0{goto c
}
Q=Fn22866(m,b,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=Q
goto j
k:A=d
B=d
goto p
m:h=n
i=g
j=o
goto e
n:h=n
i=g
j=o
goto e
q:Fn22916(m,k,D)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return
i:Fn22918(m,q)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return
}
func Fn23810(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,k,l,y,z,A,B,C,c,e,f,D,E,n,F,G int32
var H,b,o,I,J,K,L,g,N,p,h,q,r,s,O,t int32
var u,P,v,w,Q,R,i,j,x,S,T,U,V int32
_=K
d= *_i32(a,uint32(l2))
k=int32(*_u16(a,uint32(d)+16))
l=514
if k&l!=l{goto c
}
y=int32(*_u8(a,uint32(d)+18))
if y!=1{goto c
}
z= *_i32(a,uint32(d)+8)
c=d
e=z
d:f=int32(*_u16(a,uint32(c)+16))
if f&2==0{goto e
}
D=int32(*_u8(a,uint32(c)+18))
if D!=1{goto e
}
E= *_i32(a,uint32(c)+12)
b=E
b:if e!=0{goto g
}
h:return
c:if k&1!=0{c=d
e=0
goto d
}
A=Fn22866(m,d,1)
a=m.M
B=m.ExcPending
if B==0{C= *_i32(a,uint32(l2))
c=C
e=A
goto d
}
a:return
e:if f&16!=0{goto i
}
if f&1!=0{b=0
goto b
}
G=Fn22983(m,c,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=G
goto b
i:n= *_i32(a,uint32(c)+12)
if f&1024==0{b=n
goto b
}
F= *_i32(a,uint32(c))
b=F+n
goto b
j:Fn22993(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return
g:o= *_i32(a,uint32(l0))
I= *_i32(a,uint32(o)+20)
J= *_i32(a,uint32(I)+120)
if J<=b{goto k
}
g=Fn22859(m,base.I64_extend_i32_s(b)+1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if g==0{goto j
}
if b<=0{goto f
}
p=0
if b!=1{goto l
}
j=p
m:x=int32(*_u8(a,uint32(j+e)))
S=int32(*_u8(a,uint32(x)+uint32(_consts[107])))
T=x&(S^ -1|223)
*_u8(a,uint32(j+g))=uint8(T)
f:Fn22991(m,l0,g,b,1,15565)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto h
k: *_i32(a,uint32(l0)+20)=18
K=Fn22917(m,o,8861223,-1,1,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
l:h=p
n:q=h+g
r=h+e
s=int32(*_u8(a,uint32(r)))
O=int32(*_u8(a,uint32(s)+uint32(_consts[107])))
t= -1
u=223
P=s&(O^t|u)
*_u8(a,uint32(q))=uint8(P)
v=1
w=int32(*_u8(a,uint32(r+v)))
Q=int32(*_u8(a,uint32(w)+uint32(_consts[107])))
R=w&(Q^t|u)
*_u8(a,uint32(q+v))=uint8(R)
i=h+2
if b&2147483646!=i{h=i
goto n
}
if b&1==0{goto f
}
j=i
goto m
}
func Fn23904(m*base.Module,l0 int32){a:=m.M
var I,J,K,g,L,h,i,N,j,e,k,l,n,o,p,O int32
var P,Q,R,q,r,S,T,s,t,d,u,U,V,W,v,w int32
var X,x,y,Y,z,Z,aa,ab,ac,ad,A,B,ae,af,ag,ah int32
var f,ai,C,D,aj int32
var E,b,F,c,G,H,ak,al int64
var am float64
I=int32(*_u8(a,uint32(l0)+41))
if I!=0{goto b
}
J=int32(*_u8(a,uint32(l0)+40))
if J==0{goto c
}
E= *_i64(a,uint32(l0))
if 464269060800000<=uint64(E){goto d
}
F=base.I64_div_u_s(E+43200000,int64(86400000))
g=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(F),float64(32044.75)),float64(36524.25)))
L=base.I32_div_s(g+48,int32(-4))
h=base.I32_wrap_i64(F)+g+L+1498
i=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(h),float64(-122.1)),float64(365.25)))
N=base.I32_div_u_s(i&32767*36525,int32(100))
j=h-N
e=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(j),float64(30.6001)))
if e<14{goto e
}
k= -13
f:l=k+e
*_i32(a,uint32(l0)+12)=l
*_i32(a,uint32(l0)+16)=j-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(e),float64(30.6001)))
if 2<l{goto g
}
n= -4715
h:o=n+i
p=8
i:O=1
*_u8(a,uint32(l0)+41)=uint8(O)
*_i32(a,uint32(l0+p))=o
b:P=int32(*_u8(a,uint32(l0)+42))
if P==0{goto j
}
k:return
c: *_i64(a,uint32(l0)+8)=4294969296
o=1
p=16
goto i
d:b=0
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
K=2
*_u8(a,uint32(l0)+44)=uint8(K)
goto b
e:k= -1
goto f
g:n= -4716
goto h
j:Q=int32(*_u8(a,uint32(l0)+40))
if Q!=0{goto a
}
R=int32(*_u8(a,uint32(l0)+41))
if R==0{goto l
}
r= *_i32(a,uint32(l0)+8)
if uint32(r-10000)<4294952583{goto m
}
S= *_i32(a,uint32(l0)+16)
T= *_i32(a,uint32(l0)+12)
s=r
t=S
d=T
n:u=int32(*_u8(a,uint32(l0)+44))
if u&1==0{goto o
}
m:c=0
*_i64(a,uint32(l0)+40)=c
*_i64(a,uint32(l0)+32)=c
*_i64(a,uint32(l0)+24)=c
*_i64(a,uint32(l0)+16)=c
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0))=c
U=2
*_u8(a,uint32(l0)+44)=uint8(U)
p:af=1
*_u8(a,uint32(l0)+42)=uint8(af)
ag=int32(*_u8(a,uint32(l0)+44))
ah=ag&254
*_u8(a,uint32(l0)+44)=uint8(ah)
ak= *_i64(a,uint32(l0))
al=base.I64_rem_s(ak+43200000,int64(86400000))
f=base.I32_wrap_i64(al)
ai=base.I32_div_s(f,int32(3600000))
*_i32(a,uint32(l0)+20)=ai
C=60000
D=base.I32_div_s(f,C)
aj=base.I32_rem_s(base.I32_extend16_s(D),int32(60))
*_i32(a,uint32(l0)+24)=aj
*_f64(a,uint32(l0)+32)=base.F64_div(base.F64_convert_i32_s(f-D*C),float64(1000))
goto k
a:goto p
o:V=1
*_u8(a,uint32(l0)+40)=uint8(V)
W=base.B2i32(d<3)
if d<3{goto q
}
v=d
r:w=306001
X=base.I32_div_s(v*w+w,int32(10000))
x=s-W
y=100
Y=base.I32_div_u_s(x*36525+172251900,y)
z=(x+4800)&65535
Z=base.I32_div_u_s(z,y)
aa=base.I32_div_u_s(z,int32(400))
G=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(t+X+Y-Z+aa+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(l0))=G
ab=int32(*_u8(a,uint32(l0)+42))
if ab==0{goto a
}
ac= *_i32(a,uint32(l0)+24)
ad= *_i32(a,uint32(l0)+20)
am= *_f64(a,uint32(l0)+32)
H=base.I64_extend_i32_s(ac*60000+ad*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(am,float64(1000)),float64(0.5)))+G)
*_i64(a,uint32(l0))=H
A= *_i32(a,uint32(l0)+28)
if A==0{goto a
}
B=0
*_u16(a,uint32(l0)+41)=uint16(B)
*_i32(a,uint32(l0)+28)=B
ae=u&230|8
*_u8(a,uint32(l0)+44)=uint8(ae)
*_i64(a,uint32(l0))=H-base.I64_extend_i32_s(A*60000)
goto a
l:q=1
s=2000
t=q
d=q
goto n
q:v=d+12
goto r
}
func Fn24174(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var c,d,l,e,J,n,b,K,o,p,q,r,f,g,L,s int32
var h,t,u,v,N,w,i,x,y,O,z,P,A,j,B,k int32
var Q,R,S,C,D,E,F,G,H,I int64
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+4)
Q=base.I64_div_u_s(l3,base.I64_extend_i32_s(l2))
l= *_i32(a,uint32(l0)+4)
e=int32(*_u8(a,uint32(c)))
J=base.B2i32(e==4)
if e==4{goto c
}
n=3
d:if l<=16{goto e
}
b=int32(uint32(l-8)>>(uint(n)%32))
f:R=base.I64_rem_u_s(Q,base.I64_extend_i32_u(b))
if J&base.B2i32(4294967296<=uint64(l3))!=0{k=2
goto b
}
if l3==0{goto g
}
o=8
p=int32(uint32((d^base.I32_rotr(d,int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(d,o)
if l1==0{goto h
}
i:r=base.I32_wrap_i64(R)
f=p+1
g=8
*_i32(a,uint32(c)+4)=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(g)%32))^base.I32_rotr(f,g)
L= *_i32(a,uint32(l0))
s=L+g
if e!=4{goto j
}
i=r
x=b+1
k:y=s+i<<2
O= *_i32(a,uint32(y))
if O!=0{goto l
}
j=base.I32_wrap_i64(l3)
B=8
*_i32(a,uint32(y))=int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(B)%32))^base.I32_rotr(j,B)
a:k=0
b:return k
c:n=2
goto d
e:b=1
goto f
g:K=1
*_u8(a,uint32(c)+1)=uint8(K)
goto a
h:q=1
if int32(uint32(b)>>(uint(q)%32))<=p{k=q
goto b
}
goto i
m:C=56
D=65280
E=40
F=16711680
G=24
H=4278190080
I=8
*_i64(a,uint32(u))=l3<<(uint(C)%64)|l3&D<<(uint(E)%64)|(l3&F<<(uint(G)%64)|l3&H<<(uint(I)%64))|(int64(uint64(l3)>>(uint(I)%64))&H|int64(uint64(l3)>>(uint(G)%64))&F|(int64(uint64(l3)>>(uint(E)%64))&D|int64(uint64(l3)>>(uint(C)%64))))
goto a
j:h=r
t=b+1
n:u=s+h<<3
S= *_i64(a,uint32(u))
if S==0{goto m
}
v=1
N=base.I32_rem_u_s(h+v,b)
w=t-v
if w!=0{h=N
t=w
goto n
}
goto a
l:z=1
P=base.I32_rem_u_s(i+z,b)
A=x-z
if A!=0{i=P
x=A
goto k
}
goto a
goto a
}
func Fn24179(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var t,u,v,h,i,w,e,c,T,x,U,y,V,z,W,j int32
var A,B,C,D,E,k,l,F,X,G,H,I,f,n,J,d int32
var Y,Z,aa,o,p,q,K,L,N,r,O,s,P,g,ab,ac int32
var b,ad,Q,R,ae,S int32
t=0
*_i32(a,uint32(l4))=t
if l0!=0{goto e
}
S=t
f:return S
e:if l3<=0{goto g
}
u=l3&3
v=13
if 4<=uint32(l3){goto h
}
D=v
E=l3
i:k=D
l=l2+E-1
F=u
j:X=int32(*_i8(a,uint32(l)))
G=X^k<<3^k
H=1
I=F-H
if I!=0{k=G
l=l-H
F=I
goto j
}
f=G
a:n=l0+(l1^f<<3^f)&511<<2
J= *_i32(a,uint32(n))
if J!=0{goto k
}
l:g=l3+16
ab=Fn22857(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if ab==0{goto m
}
n:if g!=0{goto o
}
Q=0
p:return Q
g:f=13
goto a
h:h=v
i=l3
w=l3&2147483644
q:e=i+(l2-4)
c=3
T=int32(*_i8(a,uint32(e+c)))
x=T^h<<(uint(c)%32)^h
U=int32(*_i8(a,uint32(e+2)))
y=x<<(uint(c)%32)^U^x
V=int32(*_i8(a,uint32(e+1)))
z=y<<(uint(c)%32)^V^y
W=int32(*_i8(a,uint32(e)))
j=z<<(uint(c)%32)^W^z
A=4
B=i-A
C=w-A
if C!=0{h=j
i=B
w=C
goto q
}
if u==0{f=j
goto a
}
D=j
E=B
goto i
k:d=J
r:Y= *_i32(a,uint32(d)+8)
if Y!=l1{goto c
}
Z= *_i32(a,uint32(d)+4)
if Z!=l3{goto c
}
aa= *_i32(a,uint32(d))
o=0
if l3==o{s=o
goto d
}
p=aa
q=l2
K=l3
s:L=int32(*_u8(a,uint32(p)))
N=int32(*_u8(a,uint32(q)))
if L==N{goto t
}
s=L-N
d:if s==0{*_i32(a,uint32(l4))=1
return 0
}
c:P= *_i32(a,uint32(d)+12)
if P!=0{d=P
goto r
}
goto l
t:r=1
O=K-r
if O!=0{p=p+r
q=q+r
K=O
goto s
}
s=o
goto d
u:if g!=0{goto v
}
w: *_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=l3
R=b+16
*_i32(a,uint32(b))=R
if l3!=0{goto x
}
y:ae= *_i32(a,uint32(n))
*_i32(a,uint32(b)+12)=ae
*_i32(a,uint32(n))=b
S=0
goto f
b:return 0
m:b=Fn22859(m,base.I64_extend_i32_u(g))
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if b!=0{goto u
}
goto n
o:Q=7
goto p
v:base.MemoryFill(m,b,int32(0),g)
goto w
x:base.MemoryCopy(m,R,l2,l3)
goto y
}
func Fn24180(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,n,B,o,c,p,q,r,s,e,t,C,D,u,E,F int32
var f,g,G,H,v,h,i,w,I,J,x,K,L,j,k,N int32
var O,l,y,z,b,P,A int32
d=0
if l1&1==d{goto d
}
A=d
e:return A
d:n= *_i32(a,uint32(l0))
if 0<n{goto f
}
i= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l0)+8)
if i!=w{goto g
}
J= *_i32(a,uint32(l0)+12)
x=7
K=Fn22857(m)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if K!=0{b=x
goto a
}
if i!=0{goto h
}
j=64
i:k=Fn22861(m,J,base.I64_extend_i32_u(j<<2))
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if k==0{b=x
goto a
}
*_i32(a,uint32(l0)+4)=j
*_i32(a,uint32(l0)+12)=k
O= *_i32(a,uint32(l0)+8)
l=O
y=k
j: *_i32(a,uint32(l0)+8)=l+1
z=0
*_i32(a,uint32(y+l<<2))=z
b=z
a:P= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=P+1
A=b
goto e
f:if l4<=0{goto k
}
B= *_i32(a,uint32(l0)+16)
o=l4-1
c=o
l:p=int32(*_u8(a,uint32(c+B)))
q=p-9
if 23<uint32(q){goto c
}
if int32(1)<<(uint(q)%32)&8388627==0{goto c
}
if 0<c{c=c-1
goto l
}
r= -1
m:s=0
if r==o{b=s
goto a
}
switch p-46{case 0,12:goto n
default:b=s
goto a
}
k:b=d
goto a
o:r=c
goto m
c:goto o
n:e= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(l0)+8)
if e!=t{goto p
}
D= *_i32(a,uint32(l0)+12)
u=7
E=Fn22857(m)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E!=0{b=u
goto a
}
if e!=0{goto q
}
f=64
r:g=Fn22861(m,D,base.I64_extend_i32_u(f<<2))
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if g==0{b=u
goto a
}
*_i32(a,uint32(l0)+4)=f
*_i32(a,uint32(l0)+12)=g
H= *_i32(a,uint32(l0)+8)
v=g
h=H
s: *_i32(a,uint32(l0)+8)=h+1
*_i32(a,uint32(v+h<<2))=n
b=0
goto a
p:C= *_i32(a,uint32(l0)+12)
v=C
h=t
goto s
b:return 0
q:f=e<<1
goto r
g:I= *_i32(a,uint32(l0)+12)
l=w
y=I
goto j
h:j=i<<1
goto i
}
func Fn24349(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,B,i,b,C,p,D,E,F,G,c,H,q,I,J int32
var K,L,N,d,e,O,r,P,Q,f,R,S,j,T,U,l int32
var s,t,g,h,n,V,u,v,w,x,W,X,Y,Z,y,o int32
var k,aa,ab,ac,ad,ae,af,ag,ah int32
_,_=Y,ae
z=m.G0
A=m.G4
if z-A<65536{goto i
}
B=m.G0
i=B-16
m.G0=i
b= *_i32(a,uint32(l0)+8)
if l1==0{goto c
}
C=int32(*_u8(a,uint32(l1)+1075))
if C&64==0{goto c
}
p= *_i32(a,uint32(l1)+2064)
if p!=0{goto j
}
k:E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E)+8)
if F<=0{goto c
}
Fn24491(m,l1,l0,8406178,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:if b!=0{goto l
}
m:m.G0=i+16
return
i:base.Wasm_trap_unreachable()
for{}
j:D= *_i32(a,uint32(p)+4)
if D<=0{goto c
}
goto k
a:return
l:c= *_i32(a,uint32(b)+160)
if c!= -1{goto n
}
o:Fn24796(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[ag].(func(*base.Module,int32))(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto m
n:if l1==0{d=c
goto d
}
H=int32(*_u8(a,uint32(l1)+1075))
if H&64==0{d=c
goto d
}
q= *_i32(a,uint32(l1)+2064)
if q!=0{goto p
}
q:J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+8)
if K<=0{d=c
goto d
}
*_i32(a,uint32(i))=c
Fn24491(m,l1,l0,9094133,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+160)
d=N
d:e= *_i32(a,uint32(l0)+12)
O=int32(*_i8(a,uint32(l0)+16))
r=e+O<<2+216
P= *_i32(a,uint32(r))
if P==d{goto r
}
f=d
s:R=int32(*_u8(a,uint32(b)+317))
S=m.G0
j=S-16
m.G0=j
if f== -1{goto b
}
if e==0{goto f
}
if base.B2i32(R&4==0)==0{goto f
}
T= *_i32(a,uint32(e)+264)
if T==0{goto g
}
Fn24762(m,l1,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
l=j+8
s=0
t=16386
*_u16(a,uint32(l)+4)=uint16(s)
if l1==0{goto e
}
g= *_i32(a,uint32(l1)+20)
if g==0{goto e
}
h=int32(*_u16(a,uint32(g)+84))
if h==0{goto t
}
n=h<<1
u:V=int32(*_u16(a,uint32(n+(g+84))))
if t==V{goto e
}
u=n-2
if u!=0{n=u
goto u
}
if 14<uint32(h){goto e
}
v=h
v:w=1
*_u16(a,uint32(g+v<<(uint(w)%32))+86)=uint16(t)
*_i32(a,uint32(l))=g
x=h+w
*_u16(a,uint32(g)+84)=uint16(x)
*_u16(a,uint32(l)+4)=uint16(x)
e:W= *_i32(a,uint32(e)+268)
X= *_i32(a,uint32(e)+264)
Y=m.T0[X].(func(*base.Module,int32,int32)int32)(m,W,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
y=j+8
o=int32(*_u16(a,uint32(y)+4))
if o==0{goto b
}
k= *_i32(a,uint32(y))
if k==0{goto b
}
aa= *_i32(a,uint32(k))
if aa!=764702{goto b
}
ab=int32(*_u16(a,uint32(k)+84))
if uint32(ab)<uint32(o){goto b
}
ac=o-1
*_u16(a,uint32(k)+84)=uint16(ac)
b:m.G0=j+16
goto o
p:I= *_i32(a,uint32(q)+4)
if I<=0{d=c
goto d
}
goto q
r: *_i32(a,uint32(r))= -1
Q= *_i32(a,uint32(b)+160)
f=Q
goto s
h:ae=Fn14042(m,f)
a=m.M
goto b
g:Fn24762(m,l1,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto h
f:if e==0{goto h
}
goto g
t:v=s
goto v
}
func Fn24982(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,c,z,b,A,l,B,C,D,E,n,F,o,f,e,G int32
var H,I,p,J,q,r,K,s,t,j,k,L,N,u,O,v int32
var h,g,P,Q,R,w,x,S,T,d,U,V,W,X,i int32
var Y int64
y=m.G0
c=y-16
m.G0=c
z= *_i32(a,uint32(l0)+16)
b=Fn25192(m,z,8746218)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
l=0
*_i32(a,uint32(c)+12)=l
if b==l{goto e
}
B=int32(*_u8(a,uint32(l0)+277))
if B&1==0{goto f
}
g:if l2==0{d=0
goto b
}
E=int32(*_u8(a,uint32(b)+28))
if E&1==0{goto h
}
f=l1
e=l2
i:G=int32(*_u16(a,uint32(l0)+277))
if G&1==0{h=f
g=e
goto c
}
if e==0{h=f
g=e
goto c
}
H=int32(*_u8(a,uint32(b)+28))
I=H|1
*_u8(a,uint32(b)+28)=uint8(I)
p=Fn24592(m,l0,f,e,c+12)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if p!=0{d=p
goto b
}
q= *_i32(a,uint32(c)+12)
r=int32(*_u8(a,uint32(b)+28))
K=int32(*_u8(a,uint32(l0)+277))
if K&1==0{goto j
}
t=r
k:j=e-q
k=f+q
if t&1!=0{h=k
g=j
goto c
}
Y= *_i64(a,uint32(l0)+120)
if Y<0{goto l
}
m:u=Fn24983(m,l0,b,k,j,c+12)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if u!=0{d=u
goto b
}
v= *_i32(a,uint32(c)+12)
h=k+v
g=j-v
c:P= *_i32(a,uint32(b)+24)
if P!=0{goto n
}
o:if l3==0{goto p
}
q:if l3!=0{goto r
}
x=1
s:S=Fn25019(m,l0,x,h,g)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d=S
b:U=int32(*_u8(a,uint32(l0)+1058))
if U!=11{i=d
goto d
}
V= *_i32(a,uint32(b)+24)
if V!=0{i=d
goto d
}
W=int32(*_u16(a,uint32(l0)+277))
X=W|8
*_u16(a,uint32(l0)+277)=uint16(X)
i=d
d:m.G0=c+16
return i
a:return 0
e:i=2
goto d
f:C=int32(*_u8(a,uint32(b)+28))
D=C&254
*_u8(a,uint32(b)+28)=uint8(D)
goto g
h:n=Fn24983(m,l0,b,l1,l2,c+12)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if n!=0{d=n
goto b
}
o= *_i32(a,uint32(c)+12)
f=l1+o
e=l2-o
goto i
j:s=r&254
*_u8(a,uint32(b)+28)=uint8(s)
t=s
goto k
l: *_i64(a,uint32(l0)+120)=0
L=int32(*_u16(a,uint32(l0)+277))
N=L|8
*_u16(a,uint32(l0)+277)=uint16(N)
goto m
n:Q=int32(*_u16(a,uint32(l0)+277))
R=Q&65533
*_u16(a,uint32(l0)+277)=uint16(R)
goto o
p:w=0
if g==w{d=w
goto b
}
goto q
r:x=129
goto s
}
func Fn25009(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,C,b,D,o,p,q,E,r,s,j,t,k,l,n,u int32
var e,d,F,v,f,w,G,g,x,H,y,z,I,J,h,K int32
var A,L,N,c int32
var B,O,P int64
i=0
C=m.G0
b=C-16
m.G0=b
*_i32(a,uint32(b)+12)=i
D=int32(*_u8(a,uint32(l0)+20))
if D&1!=0{c=23
goto a
}
switch l2-1{case 0,1:goto g
case 2:goto h
default:}
c: *_i32(a,uint32(l5))=l4
d:c=0
a:m.G0=b+16
return c
i:L=Fn25010(m,l1,j,t,2,l3,l4,b+12)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
c=L
goto a
e:if l4==0{goto d
}
e=l3
d=l4
j:F=int32(*_u8(a,uint32(l1)+204))
if F&1!=0{goto d
}
if uint32(d)<uint32(n){goto k
}
v=n
l:if u!=0{goto m
}
f=v
n:if l2==1{goto o
}
z=Fn25010(m,l1,l,k,l2,e,f,b+12)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if z!=0{c=z
goto a
}
J= *_i32(a,uint32(b)+12)
h=J
p:K= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=K+h
A=d-h
if A!=0{e=e+h
d=A
goto j
}
goto d
q:t= *_i32(a,uint32(l1)+292)
*_i32(a,uint32(l5))=0
if l2==2{goto i
}
k=t
l=j
n=16384
u=i
goto e
g:j= *_i32(a,uint32(l1)+336)
if j!=0{goto q
}
goto c
h:o= *_i32(a,uint32(l1)+300)
p= *_i32(a,uint32(l1)+340)
if p==0{goto r
}
r=o
s=p
s: *_i32(a,uint32(l5))=0
k=r
l=s
n=i
u=1
goto e
r:if o==0{goto c
}
q= *_i32(a,uint32(l1)+336)
if q==0{goto c
}
E= *_i32(a,uint32(l1)+300)
r=E
s=q
goto s
k:v=d
goto l
m:f=d
goto n
o:w=0
B= *_i64(a,uint32(l1)+752)
if B==0{g=w
goto f
}
O= *_i64(a,uint32(l1)+1336)
if base.I64_extend_i32_u(f)<=B-O{g=w
goto f
}
Fn24486(m,l1,8871953,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
g=63
f:if g!=0{c=g
goto a
}
x=Fn25010(m,l1,l,k,1,e,f,b+12)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if x!=0{c=x
goto a
}
P= *_i64(a,uint32(l1)+1336)
y= *_i32(a,uint32(b)+12)
*_i64(a,uint32(l1)+1336)=P+base.I64_extend_i32_u(y)
h=y
goto p
b:return 0
}
func Fn25886(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var C,b,D,h,c,n,o,i,d,E,F,G,j,p,q,H int32
var r,I,e,s,t,k,J,f,K,L,N,O,u,v,P,w int32
var l,g,x,Q,y,R,S,T,z,U,A,B int32
C=m.G0
b=C-1024
m.G0=b
D= *_i32(a,uint32(l0)+228)
if l1==D{goto f
}
*_i32(a,uint32(l0)+256)=9057725
B= -2
g:m.G0=b+1024
return B
a:if l4==0{goto h
}
i:x= *_i32(a,uint32(l0)+236)
Q= *_i32(a,uint32(l0)+248)
y=Q+l
if y!=0{goto j
}
k:if x!=0{goto l
}
m:T= *_i32(a,uint32(l0)+256)
if T==0{goto n
}
o:B=g
goto g
b: *_i32(a,uint32(l0)+256)=9527423
l=w
g= -3
goto a
f: *_i32(a,uint32(l0)+232)=l2
h= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l5))
if l4!=0{goto p
}
*_i32(a,uint32(l0)+236)=h
*_i32(a,uint32(l0)+244)=b
n=1024
if uint32(n)<=uint32(c){goto q
}
o=c
r:i=o
s: *_i32(a,uint32(l0)+248)=i
d=c-i
E=int32(*_u8(a,uint32(l0)+448))
if E==0{goto c
}
if h==0{goto c
}
F=int32(*_i8(a,uint32(l2)))
if F<0{w=d
goto b
}
G=0
*_u8(a,uint32(l0)+448)=uint8(G)
c:j=l0+232
if d!=0{goto t
}
p=4
u:q=Fn15008(m,j,p)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
if q!=0{l=d
g=q
goto a
}
r=d
v:I= *_i32(a,uint32(l0)+248)
e=I+r
if l4==0{goto w
}
k=e
x:J= *_i32(a,uint32(l0)+236)
*_i32(a,uint32(l0)+248)=k
f=e-k
K=int32(*_u8(a,uint32(l0)+448))
if K==0{goto e
}
if J==0{goto e
}
L= *_i32(a,uint32(j))
N=int32(*_i8(a,uint32(L)))
if N<0{w=f
goto b
}
O=0
*_u8(a,uint32(l0)+448)=uint8(O)
e:if f!=0{goto y
}
u=4
z:v=Fn15008(m,j,u)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
if v==0{r=f
goto v
}
l=f
g=v
goto a
p: *_i32(a,uint32(l0)+244)=l4
*_i32(a,uint32(l0)+236)=h
i=c
goto s
q:o=n
goto r
t:p=0
goto u
d:return 0
w: *_i32(a,uint32(l0)+244)=b
s=1024
if uint32(s)<=uint32(e){goto A
}
t=e
B:k=t
goto x
A:t=s
goto B
y:u=0
goto z
h: *_i32(a,uint32(l0)+244)=0
goto i
j:R= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=R-y
goto k
l:S= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=S-x
goto m
n:z=g+7
if uint32(z)<=9{goto C
}
A=8984415
D: *_i32(a,uint32(l0)+256)=A
goto o
C:U= *_i32(a,uint32(z<<2)+uint32(_consts[109]))
A=U
goto D
}
func Fn25933(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,c,d,i,j,s,k,e,C,f,t,u,l,v,w,x int32
var y,D,E,n,o,g,F,G,p,H,I,q,h,J,K,r int32
var b int32
var z,L,A,N int64
B=m.G0
c=B-16
m.G0=c
d=24
i= *_i32(a,uint32(l0))
if i==0{b=d
goto a
}
j= *_i32(a,uint32(l0)+4)
if j==0{b=d
goto a
}
s= *_i32(a,uint32(l0)+8)
if uint32(s-17)<4294967280{b=d
goto a
}
k=base.B2i32(8<uint32(s))
if k&base.B2i32(i<0)!=0{b=d
goto a
}
e=i<<(uint(k)%32)
C=base.I32_div_u_s(int32(2147483647),e)
if uint32(C)<uint32(j){b=d
goto a
}
f=e*j
if l1&1==0{goto b
}
t= *_i32(a,uint32(l0)+12)
if t==0{goto b
}
u=0
*_i32(a,uint32(c)+12)=u
*_i32(a,uint32(c)+8)=u
l=1
switch t-2{case 0:w=l
x=c+12
goto d
case 1:v=l
goto e
case 2:goto f
default:y=l
}
g: *_i32(a,uint32(l0)+48)=1
D= *_i32(a,uint32(l0)+24)
if D==0{goto h
}
i:if y==0{goto b
}
z=int64(*_i32(a,uint32(c)+12))
L=int64(*_u32(a,uint32(l0)))
o=base.I32_wrap_i64(int64(uint64(z+L)>>(uint(z)%64)))<<(uint(k)%32)
A=int64(*_i32(a,uint32(c)+8))
N=int64(*_u32(a,uint32(l0)+4))
g=o*base.I32_wrap_i64(int64(uint64(A+N)>>(uint(A)%64)))
F= *_i32(a,uint32(l0)+28)
if F==0{goto j
}
k:H= *_i32(a,uint32(l0)+32)
if H!=0{goto b
}
if g==0{goto l
}
I=Fn38022(m,g)
a=m.M
q=I
m: *_i32(a,uint32(l0)+32)=q
if q==0{goto c
}
*_i32(a,uint32(l0)+44)=o
b:h=0
if l1&2==h{b=h
goto a
}
*_i32(a,uint32(l0)+60)=1
J= *_i32(a,uint32(l0)+52)
if J!=0{b=h
goto a
}
if f==0{goto n
}
K=Fn38022(m,f)
a=m.M
r=K
o: *_i32(a,uint32(l0)+52)=r
if r==0{goto p
}
*_i32(a,uint32(l0)+56)=e
b=h
a:m.G0=c+16
return b
c:b=26
goto a
d: *_i32(a,uint32(x))=1
y=w
goto g
e: *_i32(a,uint32(c)+12)=1
w=v
x=c+8
goto d
f:v=0
goto e
h:if f==0{goto q
}
E=Fn38022(m,f)
a=m.M
n=E
r: *_i32(a,uint32(l0)+24)=n
if n==0{goto c
}
*_i32(a,uint32(l0)+36)=e
goto i
q:n=0
goto r
j:if g==0{goto s
}
G=Fn38022(m,g)
a=m.M
p=G
t: *_i32(a,uint32(l0)+28)=p
if p==0{goto c
}
*_i32(a,uint32(l0)+40)=o
goto k
s:p=0
goto t
l:q=0
goto m
n:r=0
goto o
p:b=26
goto a
}
func Fn26039(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,x,y,z,A,B,C,D,E,F,G,H,I,J,K int32
var L,n,e,N,O,o,f,P,Q,p,g,R,S,q,h,T int32
var U,r,i,V,W,s,j,X,Y,t,k,Z,aa,u,l,v int32
var w,ab,ac,ad,ae,d int32
var af,ag,ah,ai,aj,ak int64
c=0
*_i32(a,uint32(l1))=c
b= *_i32(a,uint32(l0)+348)
x= *_i32(a,uint32(b)+404)
if x==c{return 1
}
y= *_i32(a,uint32(b)+56)
z= *_i32(a,uint32(l0))
if y!=z{d=c
}else{A= *_i32(a,uint32(b)+60)
B= *_i32(a,uint32(l0)+4)
if A!=B{d=c
}else{C= *_i32(a,uint32(b)+64)
D= *_i32(a,uint32(l0)+8)
if C!=D{d=c
}else{E= *_i32(a,uint32(b)+68)
F= *_i32(a,uint32(l0)+12)
if E!=F{d=c
}else{af= *_i64(a,uint32(b)+72)
ag= *_i64(a,uint32(l0)+16)
if af!=ag{d=c
}else{G= *_i32(a,uint32(b)+80)
H= *_i32(a,uint32(l0)+24)
if G!=H{d=c
}else{I= *_i32(a,uint32(b)+84)
J= *_i32(a,uint32(l0)+28)
if I!=J{d=c
}else{K= *_i32(a,uint32(b)+448)
L= *_i32(a,uint32(b)+32)
if K!=L{n=64
*_i32(a,uint32(l1))=n
e=n
}else{e=c
}
N= *_i32(a,uint32(b)+452)
O= *_i32(a,uint32(b)+36)
if N!=O{o=e|128
*_i32(a,uint32(l1))=o
f=o
}else{f=e
}
P= *_i32(a,uint32(b)+96)
Q= *_i32(a,uint32(l0)+40)
if P!=Q{p=f|1
*_i32(a,uint32(l1))=p
g=p
}else{g=f
}
R= *_i32(a,uint32(b)+100)
S= *_i32(a,uint32(l0)+44)
if R!=S{q=g|2
*_i32(a,uint32(l1))=q
h=q
}else{h=g
}
T= *_i32(a,uint32(b)+104)
U= *_i32(a,uint32(l0)+48)
if T!=U{r=h|4
*_i32(a,uint32(l1))=r
i=r
}else{i=h
}
V= *_i32(a,uint32(b)+108)
W= *_i32(a,uint32(l0)+52)
if V!=W{s=i|8
*_i32(a,uint32(l1))=s
j=s
}else{j=i
}
X= *_i32(a,uint32(b)+456)
Y= *_i32(a,uint32(b)+44)
if X!=Y{t=j|16
*_i32(a,uint32(l1))=t
k=t
}else{k=j
}
Z= *_i32(a,uint32(b)+460)
aa= *_i32(a,uint32(b)+48)
if Z!=aa{u=k|32
*_i32(a,uint32(l1))=u
l=u
}else{l=k
}
ah= *_i64(a,uint32(b)+124)
ai= *_i64(a,uint32(l0)+68)
aj= *_i64(a,uint32(b+132))
ak= *_i64(a,uint32(l0+76))
if ah^ai|(aj^ak)!=0{v=l|256
*_i32(a,uint32(l1))=v
w=v
}else{w=l
}
ab= *_i32(a,uint32(l0)+352)
ac= *_i32(a,uint32(ab)+8)
if ac!=0{*_i32(a,uint32(l1))=w|1073741824
}else{}
ad= *_i32(a,uint32(b)+440)
ae= *_i32(a,uint32(l0)+384)
d=base.B2i32(ad==ae)
}
}
}
}
}
}
}
return d
}
func Fn26083(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var o,p,i,q,d,b,r,H,s,I,t,u,J,e,K,L int32
var N,v,w,j,x,y,z,A,O,P,Q,B,C,c,f,D int32
var R,E,S,g,T,h,U,V,W,F,k,G,l,n,X,Y int32
var Z int32
o=0
if l4!=0{goto b
}
B=l3<<1
if B!=0{base.MemoryCopy(m,l0,l1,B)
return
}
a:return
c:if l3<=0{goto a
}
if l3!=1{goto d
}
G=o
e:l=1
n=G<<(uint(l)%32)
X=int32(*_u16(a,uint32(l1+n)))
Y=int32(*_u16(a,uint32(n+p)))
Z=int32(uint32(X+Y+l)>>(uint(l)%32))
*_u16(a,uint32(l0+n))=uint16(Z)
goto a
b:p=l1+l2<<1
if l4==128{goto c
}
if l3<=0{goto a
}
i=256-l4
if l3!=1{goto f
}
y=l0
z=l1
A=p
g:O=int32(*_u16(a,uint32(z)))
P=int32(*_u16(a,uint32(A)))
Q=int32(uint32(i*O+l4*P+128)>>8)
*_u16(a,uint32(y))=uint16(Q)
return
f:q=1
d=l0
b=l1
r=l3&2147483646
h:H=int32(*_u16(a,uint32(b)))
s=b+l2<<(uint(q)%32)
I=int32(*_u16(a,uint32(s)))
t=128
u=8
J=int32(uint32(i*H+l4*I+t)>>(uint(u)%32))
*_u16(a,uint32(d))=uint16(J)
e=2
K=int32(*_u16(a,uint32(b+e)))
L=int32(*_u16(a,uint32(s+e)))
N=int32(uint32(i*K+l4*L+t)>>(uint(u)%32))
*_u16(a,uint32(d+e))=uint16(N)
v=4
w=d+v
j=b+v
x=r-e
if x!=0{d=w
b=j
r=x
goto h
}
if l3&q==0{goto a
}
y=w
z=j
A=j+l2<<1
goto g
d:C=1
c=l1
f=l0
D=o
i:R=int32(*_u16(a,uint32(c)))
E=c+l2<<(uint(C)%32)
S=int32(*_u16(a,uint32(E)))
g=1
T=int32(uint32(R+S+g)>>(uint(g)%32))
*_u16(a,uint32(f))=uint16(T)
h=2
U=int32(*_u16(a,uint32(c+h)))
V=int32(*_u16(a,uint32(E+h)))
W=int32(uint32(U+V+g)>>(uint(g)%32))
*_u16(a,uint32(f+h))=uint16(W)
F=4
k=D+h
if l3&2147483646!=k{c=c+F
f=f+F
D=k
goto i
}
if l3&C==0{goto a
}
G=k
goto e
}
func Fn27149(m*base.Module,l0 int32)int32{a:=m.M
var b,c,s,i,j,Q,R,g,S,T,t,u,h,U,v,V int32
var w,x,k,l,y,n,z,A,B,f,W,o,C,X,D,E int32
var F,G,H,I,Y,p,J,Z,q,K,L,N,r,e,aa,ab int32
var ac,O,ad,P,d int32
b= *_i32(a,uint32(l0)+4056)
c= *_i32(a,uint32(l0)+4060)
s=int32(*_u8(a,uint32(l0)+4053))
i=int32(*_u8(a,uint32(l0)+4052))
if s&i&1!=0{goto d
}
r=2
if(i|s)&255==0{d=r
goto a
}
if i&1!=0{goto e
}
e=b
f:aa=int32(*_u8(a,uint32(e)+155))
if aa&128==0{goto g
}
h:ac=int32(*_i8(a,uint32(e)+17))
if ac<=0{d=r
goto a
}
O=int32(*_i8(a,uint32(e)+17))
if O<=0{goto i
}
ad=int32(*_i8(a,uint32(e)+16))
P=base.B2i32(uint32(O)<5)^base.B2i32(4<ad)
j:d=P<<2
a:return d
b:return 2
d:j=0
Q=int32(*_u8(a,uint32(c)+155))
if Q&128==j{goto k
}
g=j
l:S=int32(*_u8(a,uint32(b)+155))
if S&128==0{goto m
}
u=j
n:if(g|u)&1!=0{goto o
}
k=int32(*_u8(a,uint32(b)+16))
l=int32(*_u8(a,uint32(c)+16))
y=int32(*_i8(a,uint32(b)+17))
n=int32(*_i8(a,uint32(c)+17))
if 0<n{goto c
}
if 0<y{goto c
}
z=3
A=255
if base.B2i32(uint32((l-5)&A)<uint32(z))^base.B2i32(uint32((k-8)&A)<253)!=0{goto p
}
B=1
q:return B
k:R=int32(*_i8(a,uint32(c)+16))
g=base.B2i32(R<=0)
goto l
m:T=int32(*_i8(a,uint32(b)+16))
t=base.B2i32(T<=0)
if g&t!=0{goto b
}
u=t
goto n
o:if g!=0{goto r
}
h=c
s:U=int32(*_i8(a,uint32(h)+17))
if U<=0{goto b
}
v=int32(*_i8(a,uint32(h)+17))
if v<=0{goto t
}
V=int32(*_i8(a,uint32(h)+16))
w=base.B2i32(uint32(v)<5)^base.B2i32(4<V)
u:x=1
return w<<(uint(x)%32)|x
r:h=b
goto s
t:w=0
goto u
c:f=0
W=base.B2i32(n<=f)
if base.B2i32(W==f)&base.B2i32(f<y)==f{goto v
}
H=0
I=int32(*_i8(a,uint32(c)+17))
if I<=H{goto w
}
Y=int32(*_i8(a,uint32(c)+16))
p=base.B2i32(uint32(I)<5)^base.B2i32(4<Y)
x:J=int32(*_i8(a,uint32(b)+17))
if J<=0{goto y
}
Z=int32(*_i8(a,uint32(b)+16))
q=base.B2i32(uint32(J)<5)^base.B2i32(4<Z)
z:if p|q==0{d=H
goto a
}
K=2
if p==0{d=K
goto a
}
if q==0{d=K
goto a
}
L=5
if base.B2i32(l==L)^base.B2i32(k!=L)!=0{goto A
}
N=3
B:return N
p:B=z
goto q
v:if n<=f{goto C
}
o=c
D:C=int32(*_i8(a,uint32(o)+17))
if C<=0{goto E
}
X=int32(*_i8(a,uint32(o)+16))
D=base.B2i32(uint32(C)<5)^base.B2i32(4<X)
F:if D==0{d=1
goto a
}
E=3
F=255
if base.B2i32(uint32((l-5)&F)<uint32(E))^base.B2i32(uint32((k-8)&F)<253)!=0{goto G
}
G=E
H:return G
C:o=b
goto D
E:D=0
goto F
G:G=4
goto H
w:p=0
goto x
y:q=0
goto z
A:N=4
goto B
e:e=c
goto f
g:ab=int32(*_i8(a,uint32(e)+16))
if ab<=0{d=r
goto a
}
goto h
i:P=0
goto j
}
func Fn28613(m*base.Module,l0 int32,l1 float64){a:=m.M
var v,e,f,g,h,w,i,x,y,l,z,A float64
var ab,ac,B,b,n,C,D,E,F,G,H,o,I,J,ad,ae int32
var K,L,p,j,N,O,P,c,q,Q,r,R,s,t,k,af int32
var ag,d,u,S int32
var ah,T,U,V,ai,W,X,Y,aj,Z,aa int64
if base.F64_lt(l1,float64(0.1))!=0{goto b
}
v=l1
c: *_f64(a,uint32(l0)+uint32(_consts[110]))=v
ab= *_i32(a,uint32(l0)+uint32(_consts[111]))
ac= *_i32(a,uint32(l0)+uint32(_consts[112]))
B=7
b=2
n= *_i32(a,uint32(l0)+uint32(_consts[113]))
*_i32(a,uint32(l0)+uint32(_consts[114]))=n
ah= *_i64(a,uint32(l0)+uint32(_consts[115]))
e= *_f64(a,uint32(l0)+uint32(_consts[110]))
f=base.F64_div(base.F64_convert_i64_s(ah),e)
T=base.I64_reinterpret_f64(f)
C=base.I32_wrap_i64(int64(uint64(T)>>52))&2047
if uint32(C)<=1074{goto d
}
y=f
e:l=y
f:if base.F64_ge(l,float64(2.147483647e+09))!=0{goto g
}
z=l
h:D=base.I32_trunc_sat_f64_s(z)
*_i32(a,uint32(l0)+uint32(_consts[116]))=D
U=2147483647
V=base.I64_extend_i32_s(D)
ai=int64(*_i32(a,uint32(l0)+uint32(_consts[117])))
W=base.I64_div_s(V*ai,int64(100))
if U<=W{goto i
}
X=W
j:E=base.I32_wrap_i64(X)
if E<=200{goto k
}
F=E
l: *_i32(a,uint32(l0)+uint32(_consts[118]))=F
G=((ac+B)>>(uint(b)%32)+b)>>(uint(b)%32)*(((ab+B)>>(uint(b)%32)+b)>>(uint(b)%32))*250
Y=2147483647
aj=int64(*_i32(a,uint32(l0)+uint32(_consts[119])))
Z=base.I64_div_s(V*aj,int64(100))
if Y<=Z{goto m
}
aa=Z
n:H=base.I32_wrap_i64(aa)
if H<G{goto o
}
o=H
p:if o<=2025000{goto q
}
I=o
r: *_i32(a,uint32(l0)+uint32(_consts[120]))=I
J= *_i32(a,uint32(l0)+uint32(_consts[121]))
if J==0{goto s
}
c=J
t:if n==0{goto u
}
k=n
v:af= *_i32(a,uint32(l0))
ag= *_i32(a,uint32(af)+uint32(_consts[122]))
if ag!=0{goto w
}
d=250
x: *_i32(a,uint32(l0)+uint32(_consts[123]))=d
if d<k{goto y
}
u=k
z:if c<u{goto A
}
S=u
B: *_i32(a,uint32(l0)+uint32(_consts[124]))=S
return
b:v=float64(30)
goto c
d:if uint32(C)<=1021{goto C
}
g=base.F64_abs(f)
h=base.F64_sub(base.F64_add(base.F64_add(g,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),g)
if base.F64_gt(h,float64(0.5))!=0{goto D
}
w=base.F64_add(g,h)
if base.F64_le(h,float64(-0.5))==0{i=w
goto a
}
i=base.F64_add(w,float64(1))
a:if T<0{goto E
}
x=i
F:y=x
goto e
C:l=base.F64_mul(f,float64(0))
goto f
D:i=base.F64_add(base.F64_add(g,h),float64(-1))
goto a
E:x=base.F64_neg(i)
goto F
g:z=float64(2.147483647e+09)
goto h
i:X=U
goto j
k:F=200
goto l
m:aa=Y
goto n
o:o=G
goto p
q:I=2025000
goto r
s:ad= *_i32(a,uint32(l0)+uint32(_consts[125]))
ae= *_i32(a,uint32(l0)+uint32(_consts[126]))
K=4
L=base.I32_trunc_sat_f64_s(base.F64_mul(e,float64(0.125)))
if L<=K{goto G
}
p=L
H:if 32<=p{goto I
}
j=p
J:A=base.F64_mul(e,base.F64_mul(base.F64_convert_i32_s(ad),base.F64_convert_i32_s(ae)))
if base.F64_le(A,float64(1.65888e+08))!=0{goto K
}
N=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_div(base.F64_mul(A,float64(4)),float64(1.65888e+08)),float64(0.5)))
if N<j{goto L
}
O=N
M:P=O
N:c=P
goto t
G:p=K
goto H
I:j=32
goto J
K:P=j
goto N
L:O=j
goto M
u:q=32
Q=base.I32_trunc_sat_f64_s(base.F64_mul(e,float64(0.75)))
if q<=Q{goto O
}
r=Q
P:R=r&1+r
if c<R{goto Q
}
s=c
R:if s<=32{goto S
}
t=s
T: *_i32(a,uint32(l0)+uint32(_consts[114]))=t
k=t
goto v
O:r=q
goto P
Q:s=R
goto R
S:t=q
goto T
w:d=k+1
goto x
y: *_i32(a,uint32(l0)+uint32(_consts[114]))=d
u=d
goto z
A:S=c
goto B
}
func Fn29746(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,ai,b,c,d,I,J,j,e,g,k,l,h,n,o,p int32
var q,r,K,f,L,N,O,s,t,P,u,v,w,x,Q,R int32
var S,T int32
var y,z,U,V,A,W,X int64
var B,C float64
var D,E,F,Y,Z,aa,G,H,ab,ac,ad,ae,af,ag,ah float32
i=0
ai=m.G0
b=ai-16
m.G0=b
c=l2>>(uint(base.B2i32(l3<=l2))%32)
d=l3>>(uint(base.B2i32(l2<=l3))%32)
I=c*d
J=1
j=l0
e=2
g=i
y=0
B=float64(0)
D=float32(0)
k=i
l=i
for{if k<l3{h=l4+e<<2
n=e
o=g
z=y
C=B
E=D
p=l
q=0
r=j
for{if l2<=q{break
}
K=b+12
f=0
U=0
*_i64(a,uint32(b))=U
*_i32(a,uint32(K))=f
if f<d{L=d
}else{L=f
}
N=0
if N<c{O=c
}else{O=N
}
s=r
t=f
V=U
P=f
for{if t==L{break
}
u=s
v=O
A=V
w=P
for{if v!=0{x=int32(*_i16(a,uint32(u)))
Q=w+x
*_i32(a,uint32(K))=Q
W=A+base.I64_extend_i32_u(x*x)
*_i64(a,uint32(b))=W
u=u+2
v=v-1
A=W
w=Q
continue
}
break
break
}
s=s+l1<<1
t=t+1
V=A
P=w
continue
break
}
R= *_i32(a,uint32(b)+12)
F=base.F32_div(base.F32_convert_i32_s(R),base.F32_convert_i32_s(I))
*_f32(a,uint32(h))=F
X= *_i64(a,uint32(b))
Y=base.F32_mul(F,F)
Z=base.F32_sub(base.F32_demote_f64(base.F64_div(base.F64_convert_i64_s(X),base.F64_convert_i32_s(I))),Y)
aa=float32(0)
if base.F32_gt(Z,aa)!=0{G=base.F32_sqrt(Z)
}else{G=aa
}
*_f32(a,uint32(h+4))=G
h=h+8
n=n+2
o=o+1
z=z+X
C=base.F64_add(C,base.F64_promote_f32(Y))
E=base.F32_add(E,G)
p=p+R
q=c+q
r=r+c<<(uint(J)%32)
continue
break
}
j=j+l1*d<<(uint(J)%32)
e=n
g=o
y=z
B=C
D=E
k=d+k
l=p
continue
}
break
break
}
S=l2*l3
H=base.F32_div(base.F32_convert_i32_s(l),base.F32_convert_i32_s(S))
*_f32(a,uint32(l4))=H
ab=base.F32_mul(base.F32_neg(H),H)
ac=base.F32_add(ab,base.F32_demote_f64(base.F64_div(base.F64_convert_i64_s(y),base.F64_convert_i32_s(S))))
ad=float32(0)
if base.F32_gt(ac,ad)!=0{ae=base.F32_sqrt(ac)
}else{ae=ad
}
*_f32(a,uint32(l4)+4)=ae
T=l4+e<<2
*_f32(a,uint32(T+4))=base.F32_div(D,base.F32_convert_i32_s(g))
af=base.F32_add(ab,base.F32_demote_f64(base.F64_div(B,base.F64_convert_i32_s(g))))
ag=float32(0)
if base.F32_gt(af,ag)!=0{ah=base.F32_sqrt(af)
}else{ah=ag
}
*_f32(a,uint32(T))=ah
m.G0=b+16
return e+2
}
func Fn29834(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,w,p,c,O,x,h,d,P,i,e,f,j,y,Q int32
var R,S,T,U,q,r,z,s,t,A,B,C,D,k,E,u int32
var v,F,l,V,G,H,n,o,I,W,J,X,Y,Z,K,L int32
var aa,ab,N,ac,ad int32
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l0)+12)
w=2
p=base.I32_div_s(b+1,w)
c= *_i32(a,uint32(l1))
O= *_i32(a,uint32(c)+16)
x= *_i32(a,uint32(c)+20)
h= *_i32(a,uint32(l0)+8)
d=O+x*h
P= *_i32(a,uint32(c))
i= *_i32(a,uint32(P<<(uint(w)%32))+uint32(_consts[127]))
e= *_i32(a,uint32(l0)+28)
f= *_i32(a,uint32(l0)+24)
j= *_i32(a,uint32(l0)+20)
if h==0{goto c
}
R= *_i32(a,uint32(l1)+4)
S= *_i32(a,uint32(l1)+8)
T= *_i32(a,uint32(l1)+12)
m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32))(m,R,j,S,T,f,e,d-x,d,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
q=g+1
d:r=h+g
if 3<=g{goto e
}
H=j
n=e
o=f
I=d
f:W= *_i32(a,uint32(l0)+32)
J=H+W
X= *_i32(a,uint32(l0)+88)
Y= *_i32(a,uint32(l0)+84)
if Y+r<X{goto g
}
if r&1==0{goto h
}
b:return q
c:y=0
m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32))(m,j,y,f,e,f,e,d,y,b)
a=m.M
Q=m.ExcPending
if Q==0{q=g
goto d
}
a:return 0
e:z=j
s=e
t=f
A=h+2
B=d
i:C= *_i32(a,uint32(l0)+32)
D=1
k=z+C<<(uint(D)%32)
E= *_i32(a,uint32(l0)+36)
u=t+E
v=E+s
F= *_i32(a,uint32(c)+20)
l=B+F<<(uint(D)%32)
m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32))(m,k-C,k,t,s,u,v,l-F,l,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
G=A+2
if G<r{z=k
s=v
t=u
A=G
B=l
goto i
}
H=k
n=v
o=u
I=l
goto f
g:if b!=0{goto j
}
k:K=0
L=base.B2i32(p==K)
if L==K{goto l
}
m:if L==0{goto n
}
o:return q-1
j:Z= *_i32(a,uint32(l1)+4)
base.MemoryCopy(m,Z,J,b)
goto k
l:aa= *_i32(a,uint32(l1)+8)
base.MemoryCopy(m,aa,o,p)
goto m
n:ab= *_i32(a,uint32(l1)+12)
base.MemoryCopy(m,ab,n,p)
goto o
h:N=0
ac= *_i32(a,uint32(c)+20)
m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32))(m,J,N,o,n,o,n,I+ac,N,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
goto b
}
func Fn30006(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,b,d,e,i,I,J,j,k,K,L,N,l,O,n,o int32
var P,p,q,r,s,t,u,v,f,w,Q,R,x,y,S,T int32
var U,z,V,A,B,W,C,D,E,F,g,G,h,H int32
if 0<l3{c=l4+8
b=l0
d=l1
e=l2
i=l3
for{I= *_i32(a,uint32(l4)+228)
J= *_i32(a,uint32(l4))
j=2
k=c+J<<(uint(j)%32)
K= *_i32(a,uint32(k))
L= *_i32(a,uint32(l4)+4)
N= *_i32(a,uint32(c+L<<(uint(j)%32)))
l=K-N
*_i32(a,uint32(k))=l&2147483647
O= *_i32(a,uint32(l4)+4)
n=O+1
if n!=55{o=n
}else{o=0
}
*_i32(a,uint32(l4)+4)=o
P= *_i32(a,uint32(l4))
p=P+1
if p!=55{q=p
}else{q=0
}
*_i32(a,uint32(l4))=q
r=int32(*_u16(a,uint32(b)))
s=int32(*_u16(a,uint32(b+2)))
t=int32(*_u16(a,uint32(b+4)))
u=(r*-9719+s*-19081+t*28800+I*(l<<1>>14)>>8+33685504)>>18
v=0
if v<u{f=u
}else{f=v
}
if 255<=f{w=255
}else{w=f
}
*_u8(a,uint32(d))=uint8(w)
Q= *_i32(a,uint32(l4)+228)
R= *_i32(a,uint32(l4))
x=2
y=c+R<<(uint(x)%32)
S= *_i32(a,uint32(y))
T= *_i32(a,uint32(l4)+4)
U= *_i32(a,uint32(c+T<<(uint(x)%32)))
z=S-U
*_i32(a,uint32(y))=z&2147483647
V= *_i32(a,uint32(l4))
A=V+1
if A!=55{B=A
}else{B=0
}
*_i32(a,uint32(l4))=B
W= *_i32(a,uint32(l4)+4)
C=W+1
if C!=55{D=C
}else{D=0
}
*_i32(a,uint32(l4)+4)=D
E=(r*28800+s*-24116+t*-4684+Q*(z<<1>>14)>>8+33685504)>>18
F=0
if F<E{g=E
}else{g=F
}
if 255<=g{G=255
}else{G=g
}
*_u8(a,uint32(e))=uint8(G)
h=1
H=i-h
if H!=0{b=b+8
d=d+h
e=e+h
i=H
continue
}
break
break
}
}else{}
return
}
func Fn30160(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var N,O,P,aV,e,aW,aX,Q,R,S,T,U,V,f,W,aY int32
var b,X,k,Y,l,n,o,p,aZ,a0,Z,a1,aa,ab,a2,a3 int32
var a4,ac,q,a5,ad,r,ae,s,a6,a7,t,u,af,ag,ah,a8 int32
var g,a9,ba,ai,aj,ak,al,am,an,h,ao,bb,c,ap,v,aq int32
var w,x,y,z,bc,bd,ar,be,as,at,bf,bg,bh,au,A,bi int32
var av,B,aw,C,bj,bk,ax,ay,D,az,aA,aB,bl,i,bm,bn int32
var aC,aD,aE,aF,aG,aH,j,aI,bo,d,aJ,E,aK,F,G,H int32
var I,bp,bq,aL,br,aM,aN,bs,bt,bu,aO,J,bv,aP,K,aQ int32
var L,bw,bx,aR int32
var aS,aT,aU int64
N= *_i32(a,uint32(l0))
O=N>>1
if l1!=0{goto k
}
e=O
l: *_i32(a,uint32(l0))=e
if 126<e{goto a
}
aW=int32(*_u8(a,uint32(e)+uint32(_consts[128])))
*_i32(a,uint32(l0))=aW
aX= *_i32(a,uint32(l0)+4)
Q=1
*_i32(a,uint32(l0)+4)=aX<<(uint(Q)%32)
R= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=R+Q
if R<0{goto a
}
S= *_i32(a,uint32(l0)+12)
T=8
*_i32(a,uint32(l0)+12)=S-T
U= *_i32(a,uint32(l0)+4)
V=S+T
f=U>>(uint(V)%32)
*_i32(a,uint32(l0)+4)=U-f<<(uint(V)%32)
W=255
if f&W!=W{goto m
}
a7= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=a7+1
a:if l1==0{goto d
}
if l1<0{goto n
}
ay=1
D=ay<<(uint(l2)%32)
o:az= *_i32(a,uint32(l0))
aA=az>>1
if D&(l1<<(uint(ay)%32))!=0{goto p
}
i=aA
q: *_i32(a,uint32(l0))=i
if 126<i{goto b
}
bm=int32(*_u8(a,uint32(i)+uint32(_consts[128])))
*_i32(a,uint32(l0))=bm
bn= *_i32(a,uint32(l0)+4)
aC=1
*_i32(a,uint32(l0)+4)=bn<<(uint(aC)%32)
aD= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aD+aC
if aD<0{goto b
}
aE= *_i32(a,uint32(l0)+12)
aF=8
*_i32(a,uint32(l0)+12)=aE-aF
aG= *_i32(a,uint32(l0)+4)
aH=aE+aF
j=aG>>(uint(aH)%32)
*_i32(a,uint32(l0)+4)=aG-j<<(uint(aH)%32)
aI=255
if j&aI!=aI{goto r
}
bx= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=bx+1
b:aR=int32(uint32(D)>>1)
if aR!=0{D=aR
goto o
}
d:return
k:P=O+1
aV= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=P+aV
e=N-P
goto l
m:aY= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(l0)+20)
aS=base.I64_extend_i32_u(aY+1)+base.I64_extend_i32_u(b)
if 4294967296<=uint64(aS){goto s
}
X= *_i32(a,uint32(l0)+24)
k=base.I32_wrap_i64(aS)
if uint32(X)<uint32(k){goto t
}
u:Z=f&256
if Z==0{goto e
}
if b==0{goto e
}
a1= *_i32(a,uint32(l0)+16)
aa=1
ab=a1+b-aa
a2=int32(*_u8(a,uint32(ab)))
a3=a2+aa
*_u8(a,uint32(ab))=uint8(a3)
e:a4= *_i32(a,uint32(l0)+8)
if 0<a4{goto v
}
s=b
w:a6= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(a6+s))=uint8(f)
*_i32(a,uint32(l0)+20)=s+1
goto a
s: *_i32(a,uint32(l0)+28)=1
goto a
t:Y=X<<1
if uint32(k)<uint32(Y){goto x
}
l=k
y:if uint32(l)<=1024{goto z
}
n=l
A:o=Fn30193(m,1,n)
a=m.M
if o==0{goto B
}
p= *_i32(a,uint32(l0)+20)
if p==0{goto f
}
if p==0{goto f
}
aZ= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,o,aZ,p)
f:a0= *_i32(a,uint32(l0)+16)
Fn38023(m,a0)
a=m.M
*_i32(a,uint32(l0)+24)=n
*_i32(a,uint32(l0)+16)=o
goto u
x:l=Y
goto y
z:n=1024
goto A
B: *_i32(a,uint32(l0)+28)=1
goto a
v:if Z!=0{goto C
}
ac= -1
D:q=b
E:a5= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(a5+q))=uint8(ac)
ad= *_i32(a,uint32(l0)+8)
r=1
*_i32(a,uint32(l0)+8)=ad-r
ae=q+r
if r<ad{q=ae
goto E
}
s=ae
goto w
C:ac=0
goto D
n:t=1
u=t<<(uint(l2)%32)
F:af= *_i32(a,uint32(l0))
ag=af>>1
if u&(t-l1<<(uint(t)%32))!=0{goto G
}
g=ag
H: *_i32(a,uint32(l0))=g
if 126<g{goto c
}
a9=int32(*_u8(a,uint32(g)+uint32(_consts[128])))
*_i32(a,uint32(l0))=a9
ba= *_i32(a,uint32(l0)+4)
ai=1
*_i32(a,uint32(l0)+4)=ba<<(uint(ai)%32)
aj= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aj+ai
if aj<0{goto c
}
ak= *_i32(a,uint32(l0)+12)
al=8
*_i32(a,uint32(l0)+12)=ak-al
am= *_i32(a,uint32(l0)+4)
an=ak+al
h=am>>(uint(an)%32)
*_i32(a,uint32(l0)+4)=am-h<<(uint(an)%32)
ao=255
if h&ao!=ao{goto I
}
bk= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=bk+1
c:ax=int32(uint32(u)>>1)
if ax!=0{u=ax
goto F
}
goto d
G:ah=ag+1
a8= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ah+a8
g=af-ah
goto H
I:bb= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+20)
aT=base.I64_extend_i32_u(bb+1)+base.I64_extend_i32_u(c)
if 4294967296<=uint64(aT){goto J
}
ap= *_i32(a,uint32(l0)+24)
v=base.I32_wrap_i64(aT)
if uint32(ap)<uint32(v){goto K
}
L:ar=h&256
if ar==0{goto g
}
if c==0{goto g
}
be= *_i32(a,uint32(l0)+16)
as=1
at=be+c-as
bf=int32(*_u8(a,uint32(at)))
bg=bf+as
*_u8(a,uint32(at))=uint8(bg)
g:bh= *_i32(a,uint32(l0)+8)
if 0<bh{goto M
}
C=c
N:bj= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(bj+C))=uint8(h)
*_i32(a,uint32(l0)+20)=C+1
goto c
J: *_i32(a,uint32(l0)+28)=1
goto c
K:aq=ap<<1
if uint32(v)<uint32(aq){goto O
}
w=v
P:if uint32(w)<=1024{goto Q
}
x=w
R:y=Fn30193(m,1,x)
a=m.M
if y==0{goto S
}
z= *_i32(a,uint32(l0)+20)
if z==0{goto h
}
if z==0{goto h
}
bc= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,y,bc,z)
h:bd= *_i32(a,uint32(l0)+16)
Fn38023(m,bd)
a=m.M
*_i32(a,uint32(l0)+24)=x
*_i32(a,uint32(l0)+16)=y
goto L
O:w=aq
goto P
Q:x=1024
goto R
S: *_i32(a,uint32(l0)+28)=1
goto c
M:if ar!=0{goto T
}
au= -1
U:A=c
V:bi= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(bi+A))=uint8(au)
av= *_i32(a,uint32(l0)+8)
B=1
*_i32(a,uint32(l0)+8)=av-B
aw=A+B
if B<av{A=aw
goto V
}
C=aw
goto N
T:au=0
goto U
p:aB=aA+1
bl= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aB+bl
i=az-aB
goto q
r:bo= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+20)
aU=base.I64_extend_i32_u(bo+1)+base.I64_extend_i32_u(d)
if 4294967296<=uint64(aU){goto W
}
aJ= *_i32(a,uint32(l0)+24)
E=base.I32_wrap_i64(aU)
if uint32(aJ)<uint32(E){goto X
}
Y:aL=j&256
if aL==0{goto i
}
if d==0{goto i
}
br= *_i32(a,uint32(l0)+16)
aM=1
aN=br+d-aM
bs=int32(*_u8(a,uint32(aN)))
bt=bs+aM
*_u8(a,uint32(aN))=uint8(bt)
i:bu= *_i32(a,uint32(l0)+8)
if 0<bu{goto Z
}
L=d
aa:bw= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(bw+L))=uint8(j)
*_i32(a,uint32(l0)+20)=L+1
goto b
W: *_i32(a,uint32(l0)+28)=1
goto b
X:aK=aJ<<1
if uint32(E)<uint32(aK){goto ab
}
F=E
ac:if uint32(F)<=1024{goto ad
}
G=F
ae:H=Fn30193(m,1,G)
a=m.M
if H==0{goto af
}
I= *_i32(a,uint32(l0)+20)
if I==0{goto j
}
if I==0{goto j
}
bp= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,H,bp,I)
j:bq= *_i32(a,uint32(l0)+16)
Fn38023(m,bq)
a=m.M
*_i32(a,uint32(l0)+24)=G
*_i32(a,uint32(l0)+16)=H
goto Y
ab:F=aK
goto ac
ad:G=1024
goto ae
af: *_i32(a,uint32(l0)+28)=1
goto b
Z:if aL!=0{goto ag
}
aO= -1
ah:J=d
ai:bv= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(bv+J))=uint8(aO)
aP= *_i32(a,uint32(l0)+8)
K=1
*_i32(a,uint32(l0)+8)=aP-K
aQ=J+K
if K<aP{J=aQ
goto ai
}
L=aQ
goto aa
ag:aO=0
goto ah
}
func Fn30413(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,u,g,h,i,H,v,w,j,b,k,x,e,l,y,z int32
var f,n,A,o,p,B,q,C,D,r,c,E,s,t,I,F int32
var G int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+112)
if d==0{goto a
}
u=d&3
g=l2
h=l3
i=l4
b:H= *_i32(a,uint32(l1))
v= *_i32(a,uint32(H+g<<2))
w= *_i32(a,uint32(h))
j=0
if base.B2i32(uint32(d)<4)==j{goto c
}
C=w
D=j
d:r=D+v
c=C
E=u
e:s=1
t=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(c+s))=uint8(t)
*_u8(a,uint32(c+2))=uint8(t)
I=255
*_u8(a,uint32(c+3))=uint8(I)
*_u8(a,uint32(c))=uint8(t)
F=E-s
if F!=0{r=r+s
c=c+4
E=F
goto e
}
f:G=1
if 2<=i{g=g+G
h=h+4
i=i-G
goto b
}
a:return
c:b=w
k=j
g:x=1
e=k+v
l=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(b+x))=uint8(l)
y=2
*_u8(a,uint32(b+y))=uint8(l)
z=3
f=255
*_u8(a,uint32(b+z))=uint8(f)
*_u8(a,uint32(b))=uint8(l)
n=int32(*_u8(a,uint32(e+x)))
*_u8(a,uint32(b+5))=uint8(n)
*_u8(a,uint32(b+6))=uint8(n)
*_u8(a,uint32(b+7))=uint8(f)
A=4
*_u8(a,uint32(b+A))=uint8(n)
o=int32(*_u8(a,uint32(e+y)))
*_u8(a,uint32(b+9))=uint8(o)
*_u8(a,uint32(b+10))=uint8(o)
*_u8(a,uint32(b+11))=uint8(f)
*_u8(a,uint32(b+8))=uint8(o)
p=int32(*_u8(a,uint32(e+z)))
*_u8(a,uint32(b+13))=uint8(p)
*_u8(a,uint32(b+14))=uint8(p)
*_u8(a,uint32(b+15))=uint8(f)
*_u8(a,uint32(b+12))=uint8(p)
B=b+16
q=k+A
if d&-4!=q{b=B
k=q
goto g
}
if u==0{goto f
}
C=B
D=q
goto d
}
func Fn30416(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,u,g,h,i,H,v,w,j,b,k,x,e,l,y,z int32
var f,n,A,o,p,B,q,C,D,r,c,E,s,t,I,F int32
var G int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+112)
if d==0{goto a
}
u=d&3
g=l2
h=l3
i=l4
b:H= *_i32(a,uint32(l1))
v= *_i32(a,uint32(H+g<<2))
w= *_i32(a,uint32(h))
j=0
if base.B2i32(uint32(d)<4)==j{goto c
}
C=w
D=j
d:r=D+v
c=C
E=u
e:s=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(c+3))=uint8(s)
*_u8(a,uint32(c+2))=uint8(s)
t=1
*_u8(a,uint32(c+t))=uint8(s)
I=255
*_u8(a,uint32(c))=uint8(I)
F=E-t
if F!=0{r=r+t
c=c+4
E=F
goto e
}
f:G=1
if 2<=i{g=g+G
h=h+4
i=i-G
goto b
}
a:return
c:b=w
k=j
g:x=3
e=k+v
l=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(b+x))=uint8(l)
y=2
*_u8(a,uint32(b+y))=uint8(l)
z=1
*_u8(a,uint32(b+z))=uint8(l)
f=255
*_u8(a,uint32(b))=uint8(f)
n=int32(*_u8(a,uint32(e+z)))
*_u8(a,uint32(b+7))=uint8(n)
*_u8(a,uint32(b+6))=uint8(n)
*_u8(a,uint32(b+5))=uint8(n)
A=4
*_u8(a,uint32(b+A))=uint8(f)
o=int32(*_u8(a,uint32(e+y)))
*_u8(a,uint32(b+11))=uint8(o)
*_u8(a,uint32(b+10))=uint8(o)
*_u8(a,uint32(b+9))=uint8(o)
*_u8(a,uint32(b+8))=uint8(f)
p=int32(*_u8(a,uint32(e+x)))
*_u8(a,uint32(b+15))=uint8(p)
*_u8(a,uint32(b+14))=uint8(p)
*_u8(a,uint32(b+13))=uint8(p)
*_u8(a,uint32(b+12))=uint8(f)
B=b+16
q=k+A
if d&-4!=q{b=B
k=q
goto g
}
if u==0{goto f
}
C=B
D=q
goto d
}
func Fn30417(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,u,g,h,i,H,v,w,j,b,k,x,e,l,y,z int32
var f,n,A,o,p,B,q,C,D,r,c,E,s,t,I,F int32
var G int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+112)
if d==0{goto a
}
u=d&3
g=l2
h=l3
i=l4
b:H= *_i32(a,uint32(l1))
v= *_i32(a,uint32(H+g<<2))
w= *_i32(a,uint32(h))
j=0
if base.B2i32(uint32(d)<4)==j{goto c
}
C=w
D=j
d:r=D+v
c=C
E=u
e:s=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(c+2))=uint8(s)
*_u8(a,uint32(c+3))=uint8(s)
t=1
*_u8(a,uint32(c+t))=uint8(s)
I=255
*_u8(a,uint32(c))=uint8(I)
F=E-t
if F!=0{r=r+t
c=c+4
E=F
goto e
}
f:G=1
if 2<=i{g=g+G
h=h+4
i=i-G
goto b
}
a:return
c:b=w
k=j
g:x=2
e=k+v
l=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(b+x))=uint8(l)
y=3
*_u8(a,uint32(b+y))=uint8(l)
z=1
*_u8(a,uint32(b+z))=uint8(l)
f=255
*_u8(a,uint32(b))=uint8(f)
n=int32(*_u8(a,uint32(e+z)))
*_u8(a,uint32(b+6))=uint8(n)
*_u8(a,uint32(b+7))=uint8(n)
*_u8(a,uint32(b+5))=uint8(n)
A=4
*_u8(a,uint32(b+A))=uint8(f)
o=int32(*_u8(a,uint32(e+x)))
*_u8(a,uint32(b+10))=uint8(o)
*_u8(a,uint32(b+11))=uint8(o)
*_u8(a,uint32(b+9))=uint8(o)
*_u8(a,uint32(b+8))=uint8(f)
p=int32(*_u8(a,uint32(e+y)))
*_u8(a,uint32(b+14))=uint8(p)
*_u8(a,uint32(b+15))=uint8(p)
*_u8(a,uint32(b+13))=uint8(p)
*_u8(a,uint32(b+12))=uint8(f)
B=b+16
q=k+A
if d&-4!=q{b=B
k=q
goto g
}
if u==0{goto f
}
C=B
D=q
goto d
}
func Fn30538(m*base.Module,l0 int32){a:=m.M
var o,p,q,b,r,d,s,t,u,e,v,w,x,y,z,A int32
var B,C,D,E,f,F,G,H,I,J,K,L,N,O,P,Q int32
var R,S,T,U,V,W,X,Y,Z,aa,g,ab,h,ac,ad,ae int32
var i,af,ag,ah,c,j,ai,k,l,aj,ak,al,am,n,an int32
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
m.G0=q-32
b= *_i32(a,uint32(l0)+420)
r= *_i32(a,uint32(b)+8)
if r!=0{goto f
}
y= *_i32(a,uint32(l0)+84)
if y==0{goto b
}
z= *_i32(a,uint32(l0)+136)
if z!=0{goto b
}
A= *_i32(a,uint32(l0)+92)
if A==0{goto d
}
B= *_i32(a,uint32(l0)+108)
if B==0{goto d
}
*_i32(a,uint32(b)+8)=1
C= *_i32(a,uint32(b)+140)
*_i32(a,uint32(l0)+460)=C
b:H= *_i32(a,uint32(l0)+448)
I= *_i32(a,uint32(H))
m.T0[I].(func(*base.Module,int32))(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0)+428)
L= *_i32(a,uint32(K)+8)
m.T0[L].(func(*base.Module,int32))(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+68)
if O!=0{goto g
}
P= *_i32(a,uint32(b)+132)
if P==0{goto h
}
i:T= *_i32(a,uint32(l0)+452)
U= *_i32(a,uint32(T))
m.T0[U].(func(*base.Module,int32))(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0)+84)
if W!=0{goto j
}
k:g=0
ab= *_i32(a,uint32(b)+8)
if ab!=0{goto l
}
h=g
m:ac= *_i32(a,uint32(l0)+432)
ad= *_i32(a,uint32(ac))
m.T0[ad].(func(*base.Module,int32,int32))(m,l0,h)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
i=g
n:af= *_i32(a,uint32(l0)+424)
ag= *_i32(a,uint32(af))
m.T0[ag].(func(*base.Module,int32,int32))(m,l0,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
g:c= *_i32(a,uint32(l0)+8)
if c==0{goto c
}
j= *_i32(a,uint32(b)+128)
*_i32(a,uint32(c)+12)=j
ai= *_i32(a,uint32(b)+8)
if ai!=0{goto o
}
k=1
p:l=j+k
*_i32(a,uint32(c)+16)=l
aj= *_i32(a,uint32(l0)+64)
if aj==0{goto c
}
ak= *_i32(a,uint32(l0)+436)
al= *_i32(a,uint32(ak)+20)
if al!=0{goto c
}
am= *_i32(a,uint32(l0)+108)
if am!=0{goto q
}
n=1
r: *_i32(a,uint32(c)+16)=n+l
c:an=m.G0
m.G0=an+32
return
e:base.Wasm_trap_unreachable()
for{}
f:d=0
*_i32(a,uint32(b)+8)=d
s= *_i32(a,uint32(l0)+460)
t= *_i32(a,uint32(s))
m.T0[t].(func(*base.Module,int32,int32))(m,l0,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=2
v= *_i32(a,uint32(l0)+432)
w= *_i32(a,uint32(v))
m.T0[w].(func(*base.Module,int32,int32))(m,l0,e)
a=m.M
x=m.ExcPending
if x==0{i=e
goto n
}
a:return
d:D= *_i32(a,uint32(l0)+100)
if D!=0{goto s
}
f= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+20)=46
F= *_i32(a,uint32(f))
m.T0[F].(func(*base.Module,int32))(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
s:E= *_i32(a,uint32(b)+136)
*_i32(a,uint32(l0)+460)=E
goto b
h:Q= *_i32(a,uint32(l0)+456)
R= *_i32(a,uint32(Q))
m.T0[R].(func(*base.Module,int32))(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto i
j:X= *_i32(a,uint32(b)+8)
Y= *_i32(a,uint32(l0)+460)
Z= *_i32(a,uint32(Y))
m.T0[Z].(func(*base.Module,int32,int32))(m,l0,X)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto k
l:h=3
goto m
o:k=2
goto p
q:n=2
goto r
}
func Fn30787(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,B,C,k,c,i,d,D,b,E,F,q,r,G,e,f int32
var l,H,s,I,t,J,u,K,v,n,o,w,L,x,N,y int32
var O,P,Q,p,z,j,g,h,R,S,T int32
var U int64
A=m.G0
B=m.G4
if A-B<65536{goto g
}
C=m.G0
m.G0=C-32
k=6
if l0==0{h=k
goto b
}
if l2==0{h=k
goto b
}
c= *_i32(a,uint32(l2))
if c==0{h=k
goto b
}
i= *_i32(a,uint32(l0))
if i<=0{goto h
}
d= *_i32(a,uint32(c)+100)
D= *_i32(a,uint32(d)+4)
b=m.T0[D].(func(*base.Module,int32,int32)int32)(m,d,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b==0{goto i
}
if i!=0{goto j
}
k:F= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=F
U= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=U
*_i32(a,uint32(b)+12)=l0
q= *_i32(a,uint32(l0)+4)
if q!=0{goto l
}
m:e= *_i32(a,uint32(c)+40)
f= *_i32(a,uint32(c)+36)
l=f+1
if l|f<0{n=e
o=6
goto d
}
if l==0{goto n
}
if 536870910<f{n=e
o=10
goto d
}
if f==0{goto o
}
t=2
J= *_i32(a,uint32(d)+12)
u=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,f<<(uint(t)%32),l<<(uint(t)%32),e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if u!=0{p=u
goto e
}
v=e
p:n=v
o=64
d: *_i32(a,uint32(c)+40)=n
w=o
q:L= *_i32(a,uint32(b))
x= *_i32(a,uint32(L)+100)
N= *_i32(a,uint32(b)+12)
y= *_i32(a,uint32(N)+8)
if y!=0{goto r
}
f:P= *_i32(a,uint32(x)+8)
m.T0[P].(func(*base.Module,int32,int32))(m,x,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
j=0
g=w
c:if l3==0{h=g
goto b
}
*_i32(a,uint32(l3))=j
h=g
b:T=m.G0
m.G0=T+32
return h
g:base.Wasm_trap_unreachable()
for{}
n:R= *_i32(a,uint32(d)+8)
m.T0[R].(func(*base.Module,int32,int32))(m,d,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:j=0
g=6
goto c
a:return 0
i:j=0
g=64
goto c
j:base.MemoryFill(m,b,int32(0),i)
goto k
e: *_i32(a,uint32(c)+40)=p
z= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+36)=z+1
*_i32(a,uint32(p+z<<2))=b
j=b
g=0
goto c
l:r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if r!=0{w=r
goto q
}
goto m
o:H= *_i32(a,uint32(d)+4)
s=m.T0[H].(func(*base.Module,int32,int32)int32)(m,d,4)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if s!=0{p=s
goto e
}
v=0
goto p
r:m.T0[y].(func(*base.Module,int32))(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto f
goto f
}
func Fn31014(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,B,b,C,h,l,D,E,e,n,o,i,F,G,H int32
var j,c,p,q,r,I,s,J,t,k,K,L,u,f,g,v int32
var N,O,P,w,Q,R,S,x,T,U,y,d int32
z=m.G0
A=m.G4
if z-A<65536{goto c
}
B=m.G0
b=B-208
m.G0=b
C= *_i32(a,uint32(l0)+100)
h= *_i32(a,uint32(l0)+532)
*_i32(a,uint32(b)+8)=0
l=16
D= *_i32(a,uint32(l1)+60)
m.T0[D].(func(*base.Module,int32,int32,int32,int32))(m,l1,b+l,l,b+12)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
e= *_i32(a,uint32(b)+12)
if e<0{goto d
}
n=3
if uint32(e-17)<4294967280{d=n
goto a
}
if h!=0{goto e
}
f:i=Fn31011(m,l0,e,0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(b)+8)=i
if i!=0{d=i
goto a
}
G= *_i32(a,uint32(l0)+532)
H= *_i32(a,uint32(b)+12)
j=H
c=G
g:p= *_i32(a,uint32(c)+136)
if p==0{goto h
}
t=p
k=j
i: *_i32(a,uint32(c)+140)=t+k<<2
K= *_i32(a,uint32(l1)+8)
L= *_i32(a,uint32(l1))
if k<=0{goto j
}
u=0
f=b+16
g=u
v=u
k:N= *_i32(a,uint32(f))
*_i32(a,uint32(l1))=N
O= *_i32(a,uint32(f+4))
*_i32(a,uint32(l1)+8)=O
P= *_i32(a,uint32(l1)+40)
w=m.T0[P].(func(*base.Module,int32,int32)int32)(m,l1,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
R= *_i32(a,uint32(c)+136)
*_i32(a,uint32(R+g))=w
S= *_i32(a,uint32(c)+140)
*_i32(a,uint32(S+g))=w
x=v+1
T= *_i32(a,uint32(b)+12)
if x<T{f=f+12
g=g+4
v=x
goto k
}
U= *_i32(a,uint32(b)+8)
y=U
l: *_i32(a,uint32(l1)+8)=K
*_i32(a,uint32(l1))=L
d=y
a: *_i32(a,uint32(l1)+12)=d
m.G0=b+208
return
c:base.Wasm_trap_unreachable()
for{}
b:return
d:d=162
goto a
m:if e!=o{d=n
goto a
}
j=e
c=h
goto g
e:o= *_i32(a,uint32(h))
if o!=0{goto m
}
goto f
h:q=0
r=Fn30786(m,C,4,q,j<<1,q,b+8)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
*_i32(a,uint32(c)+136)=r
s= *_i32(a,uint32(b)+8)
if s!=0{d=s
goto a
}
J= *_i32(a,uint32(b)+12)
t=r
k=J
goto i
j:y=0
goto l
}
func Fn31366(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var g,aO,C,aP,aQ,O,P,e,k,l,aR,q,Q,r,R,s int32
var S,a,aS,D,T,U,E,V,W,t,u,n,X,Y,Z,aa int32
var ab,ac,v,ad,ae,af,w,aT,o,aU,F,ag,x,G,ah,ai int32
var aj,ak,al,am,an,p,ao,ap,aq,ar,as,f,at,au,c,av int32
var aw,i,aV,H,I,h,j,y,d,ax,ay,J,az,aA,z,aB int32
var aC,A,aD,aE,aF,aG,B,aH,K,aI,aJ,aK,L,N,aL,aW int32
var aM,aN int32
_,_,_=aT,aU,aW
g=0
aO= *(*int32)(unsafe.Add(b,uint32(l0)+2752))
C=aO&4
if C!=0{e=64
goto c
}
aP=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+12)))
if aP&1==0{goto d
}
aQ=int32(*(*uint8)(unsafe.Add(b,uint32(l2)+12)))
if aQ&1==0{goto d
}
if l4!=0{goto k
}
O=49
l:e=O
c:k= *(*int32)(unsafe.Add(b,uint32(l1)+4))
l= *(*int32)(unsafe.Add(b,uint32(l2)+4))
aR=base.I32_div_s(k+l,int32(2))
q=l-k
Q=0
r= *(*int32)(unsafe.Add(b,uint32(l0)+2752))
if r&4!=0{goto m
}
i=q
n:aV=base.I32_div_s(i,int32(-2))
H=aR+l3+aV
I=H&63
if I==0{d=g
goto b
}
h=(i+H)&63
if h==0{d=g
goto b
}
j=64-I
if i<=e{goto o
}
if C==0{goto p
}
q:y=i&63
if 31<uint32(y){goto r
}
if uint32(j)<=uint32(y){d=g
goto b
}
if uint32(y)<uint32(h){J=y
goto e
}
d=g
b:ax= -14
if d<=ax{goto s
}
ay=d
t:aJ=ay
aK=d
u:if C!=0{goto v
}
L=aJ
w:N=L+H
aL=i+N
aW=base.B2i32(k<l)
if k<l{goto x
}
aM=aL
y: *(*int32)(unsafe.Add(b,uint32(l1)+8))=aM
if k<l{goto z
}
aN=N
A: *(*int32)(unsafe.Add(b,uint32(l2)+8))=aN
return L
d:if l4!=0{goto B
}
P=59
C:e=P
goto c
k:O=55
goto l
B:P=61
goto C
f:aH= -14
if B<=aH{goto D
}
K=B
E:if 14<=K{goto F
}
aI=K
G:aJ=aI
aK=B
goto u
e:az=e-h
aA=h-J
if az<aA{goto H
}
z=0-aA
I:aB=j-J
aC=e-j
if aB<aC{goto J
}
A=0-aC
K:aD=31
aE=A>>(uint(aD)%32)
aF=z>>(uint(aD)%32)
if uint32(z^aF-aF)<uint32(A^aE-aE){goto L
}
aG=A
M:B=aG
goto f
r:J=64-e
goto e
m:R= *(*int32)(unsafe.Add(b,uint32(l0)+2756))
s=R+l4*452+48
S=q>>31
a=q^S-S
if l4!=0{goto N
}
if r&1!=0{goto g
}
O:aS= *(*int32)(unsafe.Add(b,uint32(s)+8))
if aS==0{goto h
}
D= *(*int32)(unsafe.Add(b,uint32(s)+16))
if 78<uint32(a-D+39){goto h
}
T=48
if D<=T{goto P
}
U=D
Q:c=U
a:av=0
if q<av{goto R
}
aw=c
S:i=aw
goto n
g:t= *(*int32)(unsafe.Add(b,uint32(s)+8))
if t!=0{goto T
}
ap=(a+32)&2147483584
aq=a
U:if a<ap|48{goto V
}
ar=a
W:f=ar
X:if l4!=0{goto Y
}
if r&8!=0{goto Z
}
if f<=47{goto aa
}
if uint32(f)<=127{goto ab
}
c=(f+32)&2147483584
goto a
N:if r&2==0{goto O
}
goto g
h:if uint32(a)<=53{goto ac
}
if 191<uint32(a){c=a
goto a
}
E=a&63
if uint32(E)<10{c=a
goto a
}
V=a&192
if uint32(E)<=21{goto ad
}
if uint32(E-42)<12{goto ae
}
W=a
af:c=W
goto a
P:U=T
goto Q
ac:c=int32(uint32(54-a)>>1)+a
goto a
ad:c=V|10
goto a
ae:W=V|54
goto af
ag:if ao-48<a{goto ah
}
as=a
ai:f=as
goto X
i:ao=(p+32)& -64
if a<p{goto ag
}
ap=ao
aq=p
goto U
j:ak= *(*int32)(unsafe.Add(b,uint32(s+aj*12)+16))
al=a-ak
am=al>>31
if uint32(al^am-am)<uint32(ah){goto aj
}
an=ai
ak:p=an
goto i
al:u=l4*452+R+76
n=98
X=a
Y=Q
am:Z= *(*int32)(unsafe.Add(b,uint32(u)))
aa=a-Z
ab=31
ac=aa>>(uint(ab)%32)
v=aa^ac-ac
ad= *(*int32)(unsafe.Add(b,uint32(u-12)))
ae=a-ad
af=ae>>(uint(ab)%32)
w=ae^af-af
aT=base.B2i32(uint32(w)<uint32(n))
if uint32(w)<uint32(n){goto an
}
o=n
ao:aU=base.B2i32(uint32(v)<uint32(o))
if uint32(v)<uint32(o){goto ap
}
F=o
aq:if uint32(w)<uint32(n){goto ar
}
ag=X
as:if uint32(v)<uint32(o){goto at
}
x=ag
au:G=Y+2
if t&-2!=G{u=u+24
n=F
X=x
Y=G
goto am
}
if t&1==0{p=x
goto i
}
ah=F
ai=x
aj=G
goto j
T:if t!=1{goto al
}
ah=98
ai=a
aj=Q
goto j
an:o=w
goto ao
ap:F=v
goto aq
ar:ag=ad
goto as
at:x=Z
goto au
aj:an=ak
goto ak
V:ar=aq
goto W
ah:as=p
goto ai
Y:at=64
if f<at{c=at
goto a
}
c=(f+16)&2147483584
goto a
Z:au=64
if f<au{c=au
goto a
}
c=(f+32)&2147483584
goto a
aa:c=f>>1+32
goto a
ab:c=(f+22)&192
goto a
R:aw=av-c
goto S
o:if i<=h{d=g
goto b
}
if uint32(j)<=uint32(h){B=j
goto f
}
d=0-h
goto b
p:if uint32(e)<=uint32(I){d=g
goto b
}
if uint32(e)<=uint32(j){d=g
goto b
}
if uint32(e)<=uint32(h){d=g
goto b
}
if uint32(e)<=uint32(64-h){d=g
goto b
}
goto q
s:ay=ax
goto t
H:z=az
goto I
J:A=aB
goto K
L:aG=z
goto M
D:K=aH
goto E
F:aI=14
goto G
v:L=aK
goto w
x:aM=N
goto y
z:aN=aL
goto A
}
func Fn31727(m*base.Module,l0 int32,l1 float64,l2 float64,l3 int32)int32{a:=m.M
var e,j,b,k,c,l,n,o,p,q,r,s,t,u,f,v int32
var g,w,x,y,z,A,B,C,D,E,F,G,H,I,J,K int32
var L,h,N,O,P,Q,R,S,T,U,V,W,X,i int32
var d float64
e=0
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l3))
if k<=e{goto f
}
i=e
g:m.G0=b+16
return i
f:d=base.F64_add(l1,l2)
c= *_i32(a,uint32(l0)+136)
if c==0{goto d
}
l=Fn15043(m,c,25885348,25866540,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto c
}
o=Fn15043(m,c,25885348,25882064,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto c
}
q=Fn15043(m,c,25885348,25880176,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto c
}
s=Fn15043(m,c,25885348,25894624,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto d
}
c:u=int32(*_u16(a,uint32(l0)+141))
if u&7==1{goto h
}
f=4
i:v=int32(*_u8(a,uint32(l0)+140))
if v&224==32{goto j
}
g=12
k:w= *_i32(a,uint32(c))
x= *_i32(a,uint32(w)+80)
m.T0[x].(func(*base.Module,int32,float64,int32,int32,int32,int32,int32))(m,c,d,f,g,b+12,b+8,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:W= *_i32(a,uint32(b)+8)
X= *_i32(a,uint32(b)+12)
i=W+X
goto g
d:z= *_i32(a,uint32(c))
A= *_i32(a,uint32(z)+24)
m.T0[A].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,c,d,1,b+12,b+8,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(l0)+140))
if C&224!=32{goto e
}
D= *_i32(a,uint32(b)+8)
E= *_i32(a,uint32(b)+12)
F= *_i32(a,uint32(c))
G= *_i32(a,uint32(F)+24)
m.T0[G].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,c,base.F64_add(base.F64_sub(d,base.F64_convert_i32_s(D+E)),float64(-2.16e+07)),0,b+4,b,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+8)
J= *_i32(a,uint32(b)+12)
K= *_i32(a,uint32(b)+4)
L= *_i32(a,uint32(b))
h=I+J-(K+L)
if 0<=h{goto e
}
N= *_i32(a,uint32(c))
O= *_i32(a,uint32(N)+24)
m.T0[O].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,c,base.F64_add(d,base.F64_convert_i32_s(h)),1,b+12,b+8,l3)
a=m.M
P=m.ExcPending
if P==0{goto b
}
a:return 0
h:f=12
goto i
j:g=4
goto k
e:Q=int32(*_u16(a,uint32(l0)+141))
if Q&7!=1{goto b
}
R= *_i32(a,uint32(b)+8)
S= *_i32(a,uint32(b)+12)
T= *_i32(a,uint32(c))
U= *_i32(a,uint32(T)+24)
m.T0[U].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,c,base.F64_sub(d,base.F64_convert_i32_s(R+S)),0,b+12,b+8,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
goto b
}
func Fn32898(m*base.Module,l0 int32)int32{a:=m.M
var f,o,j,g,p,k,b,q,r,s,t,h,u,l,i,v int32
var n,c,w,x,y,z,A,B,C int32
var d,e int64
_,_,_=s,y,B
*_i64(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+12)=2
f=l0+24
o=17
*_u8(a,uint32(f)+10)=uint8(o)
j=0
*_u16(a,uint32(f)+8)=uint16(j)
*_i32(a,uint32(f)+4)=j
*_i32(a,uint32(f))=25849780
g=l0+36
p=17
*_u8(a,uint32(g)+10)=uint8(p)
k=0
*_u16(a,uint32(g)+8)=uint16(k)
*_i32(a,uint32(g)+4)=k
*_i32(a,uint32(g))=25849780
b=0
*_u8(a,uint32(l0)+116)=uint8(b)
*_i32(a,uint32(l0)+96)= -2
q=65533
*_u16(a,uint32(l0)+84)=uint16(q)
*_i32(a,uint32(l0)+80)=4
*_i32(a,uint32(l0)+72)=b
*_i32(a,uint32(l0)+48)=b
d=0
*_i64(a,uint32(l0)+176)=d
*_u16(a,uint32(l0)+172)=uint16(b)
*_i64(a,uint32(l0)+164)=d
*_i32(a,uint32(l0)+140)=2
*_u8(a,uint32(l0)+136)=uint8(b)
*_i64(a,uint32(l0)+128)=38654705671
*_i64(a,uint32(l0)+120)=d
r=65535
*_u16(a,uint32(l0)+108)=uint16(r)
*_i64(a,uint32(l0)+144)=d
*_i64(a,uint32(l0)+152)=d
*_u16(a,uint32(l0)+160)=uint16(b)
*_i64(a,uint32(l0)+184)=12884901888
s=Fn34399(m,l0+192)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(l0)+248)=0
*_i32(a,uint32(l0)+244)=2
h=l0+256
u=17
*_u8(a,uint32(h)+10)=uint8(u)
l=0
*_u16(a,uint32(h)+8)=uint16(l)
*_i32(a,uint32(h)+4)=l
*_i32(a,uint32(h))=25849780
i=l0+268
v=17
*_u8(a,uint32(i)+10)=uint8(v)
n=0
*_u16(a,uint32(i)+8)=uint16(n)
*_i32(a,uint32(i)+4)=n
*_i32(a,uint32(i))=25849780
c=0
*_u8(a,uint32(l0)+348)=uint8(c)
*_i32(a,uint32(l0)+328)= -2
w=65533
*_u16(a,uint32(l0)+316)=uint16(w)
*_i32(a,uint32(l0)+312)=4
*_i32(a,uint32(l0)+304)=c
*_i32(a,uint32(l0)+280)=c
e=0
*_i64(a,uint32(l0)+408)=e
*_u16(a,uint32(l0)+404)=uint16(c)
*_i64(a,uint32(l0)+396)=e
*_i32(a,uint32(l0)+372)=2
*_u8(a,uint32(l0)+368)=uint8(c)
*_i64(a,uint32(l0)+360)=38654705671
*_i64(a,uint32(l0)+352)=e
x=65535
*_u16(a,uint32(l0)+340)=uint16(x)
*_i64(a,uint32(l0)+376)=e
*_i64(a,uint32(l0)+384)=e
*_u16(a,uint32(l0)+392)=uint16(c)
*_i64(a,uint32(l0)+416)=12884901888
y=Fn34399(m,l0+424)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i64(a,uint32(l0)+476)=8589934592
A=1
*_u8(a,uint32(l0)+472)=uint8(A)
B=Fn34399(m,l0+484)
a=m.M
C=m.ExcPending
if C==0{return l0
}
a:return 0
}
func Fn33237(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,c,t,j,u,v,w,x,f,g,k,l,d,n,h,o int32
var y,z,A,B,b int32
var C,i,p,q,e,r int64
s=m.G0
c=s-128
m.G0=c
t= *_i32(a,uint32(l3))
if 0<t{goto f
}
if 32<=uint32(l2){goto g
}
j= *_i32(a,uint32(l0)+16)
if j!=0{goto h
}
i: *_i32(a,uint32(l3))=27
b=0
a:m.G0=c+128
return b
f:b=0
goto a
g: *_i32(a,uint32(l3))=1
b=0
goto a
j:switch l2{case 0:b=l2
goto a
case 1:goto k
case 2:goto l
default:}
b:f=l1
g=c
k=l2
m:e= *_i64(a,uint32(f))
r=int64(uint64(e)>>32)
l=base.I32_wrap_i64(r)
d=base.I32_wrap_i64(e)
if e&281470698455295!=0{goto n
}
n=int32(uint32(d)>>8)&255|int32(uint32(d)>>16)|l
if n==1{goto c
}
h=n
d: *_i32(a,uint32(g))=h
o=k-1
if o!=0{f=f+8
g=g+4
k=o
goto m
}
y=Fn33236(m,l0,c,l2,l3)
a=m.M
z=m.ExcPending
if z!=0{goto e
}
b=y
goto a
h:u= *_i32(a,uint32(j)+52)
if base.B2i32(u==0)==0{goto j
}
goto i
l:x=int32(*_u8(a,uint32(l0)+609))
if x!=0{goto b
}
i= *_i64(a,uint32(l1))
if i&72057594037862655!=83886080{goto b
}
p=int64(uint64(i)>>32)
if p==0{goto b
}
q= *_i64(a,uint32(l1)+8)
if q&-4278190081!=1280{goto b
}
b=base.I32_wrap_i64(int64(uint64(q)>>16))|(base.I32_wrap_i64(p)|base.I32_wrap_i64(i)<<8)|196
goto a
k:C= *_i64(a,uint32(l1))
v=Fn33233(m,l0,C,l3)
a=m.M
w=m.ExcPending
if w==0{b=v
goto a
}
e:return 0
c:A=Fn33235(m,l0,l1,l2,l3)
a=m.M
B=m.ExcPending
if B!=0{goto e
}
b=A
goto a
n:if e&1099511627775==83887360{goto o
}
if r!=0{goto c
}
if d&255!=0{goto c
}
h=d|194
goto d
o:h=l|193
goto d
}
func Fn33598(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aZ,b,a0,a1,a2,ab,i,j,u,k,a3,v,a4,l,ac,ad int32
var w,ae,af,ag,ah,ai,aj,c,a5,ak,x,a6,d,a7,al,y int32
var n,z,am,an,ao,A,ap,B,C,a8,a9,D,E,ba,aq,o int32
var ar,bb,F,G,bc,p,H,as,at,au,av,aw,ax,I,bd,be int32
var ay,q,J,bf,e,bg,az,K,r,aA,aB,L,aC,aD,aE,N int32
var aF,O,P,bh,bi,bj,bk,bl,bm,aG,Q,f,bn,g,bo,aH int32
var R,s,S,aI,aJ,aK,T,aL,U,V,bp,bq,br,bs,bt,bu int32
var aM,bv,aN,aO,bw,bx,by,bz,aP,aQ,bA,h,bB,aR,W,t int32
var aS,aT,X,aU,Y,aV,Z,aa,bC,bD,aW,bE,aX,aY,bF,bG int32
var bH,bI,bJ,bK int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=a8,bd,bh,bj,bl,bp,br,bt,bw,by,bC,bF,bH,bJ
aZ=m.G0
b=aZ-144
m.G0=b
Fn35503(m,l1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l2))
if 0<a1{goto b
}
a2= *_i32(a,uint32(l0)+8)
ab=int32(*_i16(a,uint32(l0)+4))
if ab<0{goto g
}
i=ab>>5
h:j=i&(i>>31)
u=i-j
k=int32(*_i16(a,uint32(l0)+4))
if k&1!=0{c= -1
goto i
}
a3= *_i32(a,uint32(l0)+16)
if k&2!=0{goto j
}
v=a3
k:a4= *_i32(a,uint32(l0)+8)
if k<0{goto l
}
l=k>>5
m:if j<l{goto n
}
ac=l
o:ad=0
if ad<=j{goto p
}
w=ad
q:ae=l-w
if u<ae{goto r
}
af=ae
s:ag=0
if ag<=u{goto t
}
ah=ag
u:ai=Fn35764(m,v+w<<1,ah,25885858,2)
a=m.M
if ai!=0{goto v
}
aj= -1
w:c=aj
i:if c<0{goto x
}
a5=2
*_u16(a,uint32(b)+84)=uint16(a5)
*_i32(a,uint32(b)+80)=26254004
ak=16
x=0
a6=m.G0
d=a6-ak
m.G0=d
a7= *_i32(a,uint32(l0)+8)
al=int32(*_u16(a,uint32(l0)+4))
y=base.I32_extend16_s(al)
if y<x{goto y
}
n=y>>5
z:if x<n{goto A
}
z=n
B:if al&17==0{goto C
}
D:B= -2
C=l0+6
c: *_i32(a,uint32(d)+12)=C+z<<1
a8=Fn35510(m,b+ak,0,d+12,B)
a=m.M
a9= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+8)=a9
m.G0=d+16
D=b+16
E=0
ba= *_i32(a,uint32(b)+24)
aq=int32(*_i16(a,uint32(b)+20))
if aq<E{goto E
}
o=aq>>5
F:ar=int32(*_u16(a,uint32(D)+4))
if ar&1!=0{goto G
}
bb= *_i32(a,uint32(D)+16)
F=base.I32_extend16_s(ar)
if F&2!=0{goto H
}
G=bb
I:bc= *_i32(a,uint32(D)+8)
if F<0{goto J
}
p=F>>5
K:if E<p{goto L
}
H=p
M:as=p-H
if o<as{goto N
}
at=as
O:au=0
if au<=o{goto P
}
av=au
Q:aw=Fn35769(m,G+H<<1,72,av)
a=m.M
if aw!=0{goto R
}
ax= -1
S:I=ax
T:bd=Fn35521(m,b+16)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if 0<=I{goto U
}
V:aG=16
Q=0
f=c+2
bn=m.G0
g=bn-aG
m.G0=g
bo= *_i32(a,uint32(l0)+8)
aH=int32(*_u16(a,uint32(l0)+4))
R=base.I32_extend16_s(aH)
if R<Q{goto W
}
s=R>>5
X:if Q<s{goto Y
}
S=s
Z:if aH&17==0{goto aa
}
ab:U= -2
V=l0+6
d: *_i32(a,uint32(g)+12)=V+S<<1
bp=Fn35510(m,b+aG,0,g+12,U)
a=m.M
bq= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+8)=bq
m.G0=g+16
br=Fn35515(m,l1,b+16,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=Fn35521(m,b+16)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
aM=0
bv= *_i32(a,uint32(b)+88)
aN=int32(*_i16(a,uint32(b)+84))
if aN<aM{goto ac
}
aO=aN>>5
ad:bw=Fn35560(m,l1,b+80,aM,aO)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=Fn35502(m,l1,25885864,0,-1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(b)+12)=25885864
aP=16
aQ=2147483647
bA=m.G0
h=bA-aP
m.G0=h
bB= *_i32(a,uint32(l0)+8)
aR=int32(*_u16(a,uint32(l0)+4))
W=base.I32_extend16_s(aR)
if W<0{goto ae
}
t=W>>5
af:if f<t{goto ag
}
aS=t
ah:aT=0
if aT<=f{goto ai
}
X=aT
aj:if aR&17==0{goto ak
}
al:Z= -2
aa=l0+6
e: *_i32(a,uint32(h)+12)=aa+X<<1
bC=Fn35510(m,b+aP,0,h+12,Z)
a=m.M
bD= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+8)=bD
m.G0=h+16
aW=0
bE= *_i32(a,uint32(b)+24)
aX=int32(*_i16(a,uint32(b)+20))
if aX<aW{goto am
}
aY=aX>>5
an:bF=Fn35560(m,l1,b+16,aW,aY)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=Fn35521(m,b+16)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn35521(m,b+80)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
b:m.G0=b+144
return
a:return
g:i=a2
goto h
j:v=l0+6
goto k
l:l=a4
goto m
n:ac=j
goto o
p:w=ac
goto q
r:af=u
goto s
t:ah=af
goto u
v:aj=(ai-v)>>1
goto w
x: *_i32(a,uint32(l2))=1
goto b
y:n=a7
goto z
A:z=x
goto B
C:am=n-z
if c<am{goto ao
}
an=am
ap:ao=0
if ao<=c{goto aq
}
A=ao
ar:if y&2!=0{goto as
}
ap= *_i32(a,uint32(l0)+16)
if ap!=0{B=A
C=ap
goto c
}
goto D
ao:an=c
goto ap
aq:A=an
goto ar
as:B=A
C=l0+6
goto c
E:o=ba
goto F
G:I= -1
goto T
H:G=b+22
goto I
J:p=bc
goto K
L:H=E
goto M
N:at=o
goto O
P:av=at
goto Q
R:ax=(aw-G)>>1
goto S
U:ay=16
q=I+1
J=c-q
bf=m.G0
e=bf-ay
m.G0=e
bg= *_i32(a,uint32(l0)+8)
az=int32(*_u16(a,uint32(l0)+4))
K=base.I32_extend16_s(az)
if K<0{goto at
}
r=K>>5
au:if q<r{goto av
}
aA=r
aw:aB=0
if aB<=q{goto ax
}
L=aB
ay:if az&17==0{goto az
}
aA:O= -2
P=l0+6
f: *_i32(a,uint32(e)+12)=P+L<<1
bh=Fn35510(m,b+ay,0,e+12,O)
a=m.M
bi= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+8)=bi
m.G0=e+16
bj=Fn35529(m,b+80,b+16)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn35521(m,b+16)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto V
at:r=bg
goto au
av:aA=q
goto aw
ax:L=aA
goto ay
az:aC=r-L
if J<aC{goto aB
}
aD=aC
aC:aE=0
if aE<=J{goto aD
}
N=aE
aE:if K&2!=0{goto aF
}
aF= *_i32(a,uint32(l0)+16)
if aF!=0{O=N
P=aF
goto f
}
goto aA
aB:aD=J
goto aC
aD:N=aD
goto aE
aF:O=N
P=l0+6
goto f
W:s=bo
goto X
Y:S=Q
goto Z
aa:aI=s-S
if f<aI{goto aG
}
aJ=aI
aH:aK=0
if aK<=f{goto aI
}
T=aK
aJ:if R&2!=0{goto aK
}
aL= *_i32(a,uint32(l0)+16)
if aL!=0{U=T
V=aL
goto d
}
goto ab
aG:aJ=f
goto aH
aI:T=aJ
goto aJ
aK:U=T
V=l0+6
goto d
ac:aO=bv
goto ad
ae:t=bB
goto af
ag:aS=f
goto ah
ai:X=aS
goto aj
ak:aU=t-X
if aQ<aU{goto aL
}
Y=aU
aM:if W&2!=0{goto aN
}
aV= *_i32(a,uint32(l0)+16)
if aV!=0{Z=Y
aa=aV
goto e
}
goto al
aL:Y=aQ
goto aM
aN:Z=Y
aa=l0+6
goto e
am:aY=bE
goto an
}
func Fn34478(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var o,p,q,c,b,r,e,s,i,j,f,g,k,l,t,u int32
var v,w,x,h,n,y,d int32
o=l3
p=l4
q= *_i32(a,uint32(l5))
if q<=0{goto d
}
e:return
a: *_i32(a,uint32(l5))=7
return
d:c= *_i32(a,uint32(l0)+80)
b= *_i32(a,uint32(l0)+72)
r= *_i32(a,uint32(b)+4)
if r<=c{goto f
}
h=c
n=b
g: *_i32(a,uint32(l0)+80)=h+1
y= *_i32(a,uint32(n))
d=y+h<<4
*_i32(a,uint32(d)+12)=0
*_u16(a,uint32(d)+10)=uint16(p)
*_u16(a,uint32(d)+8)=uint16(o)
*_i32(a,uint32(d)+4)=l2
*_i32(a,uint32(d))=l1
goto e
f:if c<=0{goto a
}
e=Fn34278(m,c<<5)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if e==0{goto a
}
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(b)+4)
if c<j{goto h
}
f=j
i:g=c<<1
if f<g{goto j
}
k=g
k:l=k<<4
if l!=0{goto l
}
m:t=int32(*_u8(a,uint32(b)+8))
if t!=0{goto n
}
c:v=1
*_u8(a,uint32(b)+8)=uint8(v)
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=e
w= *_i32(a,uint32(l0)+72)
x= *_i32(a,uint32(l0)+80)
h=x
n=w
goto g
b:return
h:f=c
goto i
j:k=f
goto k
l:base.MemoryCopy(m,e,i,l)
goto m
n:Fn34280(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto c
goto c
}
func Fn34656(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,f,b,s,i,g,t,u,h,d,v,w,e,x,y,z int32
var A,c,B,k,l,n,C,D,j,o,E,F,G,H,I,J int32
var p,q int64
_,_,_=v,y,C
r=m.G0
f=r-16
m.G0=f
b=Fn34213(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i64(a,uint32(b)+120)=481036337152
*_i64(a,uint32(b)+112)=878368812
*_i32(a,uint32(b))=25985636
i=0
base.MemoryFill(m,b+128,i,int32(132))
g=b+264
*_i32(a,uint32(b)+260)=g
*_i32(a,uint32(f)+12)=25985740
*_i32(a,uint32(g)+16)=i
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+4)=i
*_i32(a,uint32(g))=26224340
*_i32(a,uint32(g))=26224548
t= *_i32(a,uint32(f+12))
*_i32(a,uint32(g)+20)=t
u= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+4)=u
h=0
*_u8(a,uint32(b)+296)=uint8(h)
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+288)=uint8(h)
*_i32(a,uint32(f)+8)=h
if l1!=0{goto d
}
d=f+8
e:v=Fn35804(m,b+112,h,0,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=Fn34278(m,44)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e!=0{goto f
}
A= *_i32(a,uint32(d))
if 0<A{goto b
}
*_i32(a,uint32(d))=7
b:c=Fn34278(m,812)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if c==0{goto g
}
*_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c))=25985800
C=Fn35894(m,c+792,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
q=0
*_i64(a,uint32(c)+8)=q
j=0
*_u16(a,uint32(c)+536)=uint16(j)
*_i64(a,uint32(c)+16)=q
*_i32(a,uint32(c)+24)=j
o= *_i32(a,uint32(d))
if o<=j{goto h
}
*_i32(a,uint32(b)+228)=o
E= *_i32(a,uint32(c))
F= *_i32(a,uint32(E)+4)
m.T0[F].(func(*base.Module,int32))(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i:if e==0{goto c
}
H=Fn34686(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn33742(m,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:m.G0=f+16
return b
a:return 0
d:d=l1
goto e
f: *_i32(a,uint32(e))=b
y=Fn35894(m,e+4,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
p=0
*_i64(a,uint32(e)+28)=p
*_i32(a,uint32(e)+24)= -1
*_i64(a,uint32(e)+36)=p
goto b
g:k= *_i32(a,uint32(d))
if k<=0{goto j
}
n=k
k: *_i32(a,uint32(b)+228)=n
goto i
j:l=7
*_i32(a,uint32(d))=l
n=l
goto k
h: *_i32(a,uint32(b)+240)=c
*_i32(a,uint32(b)+244)=e
goto c
}
func Fn34714(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,aD,v,aE,J,K,d,w,L,aF,n,N,aG,aH,aI,aJ int32
var aK,O,aL,P,aM,Q,R,aN,j,x,aO,e,aP,aQ,o,p int32
var aR,y,z,aS,A,S,c,T,U,V,h,W,X,aT,B,aU int32
var Y,Z,f,C,aa,aV,q,ab,aW,aX,aY,aZ,a0,ac,a1,ad int32
var a2,ae,af,a3,k,D,a4,i,a5,r,a6,a7,ag,ah,ai,a8 int32
var E,a9,aj,ak,g,F,al,ba,s,am,bb,bc,bd,be,bf,an int32
var bg,ao,bh,ap,aq,bi,l,G,bj,b,ar,as,at,bk,H,bl int32
var bm,au,av,bn,bo,I,bp,aw,bq,br,bs,bt,ax,ay,az,bu int32
var t,aA,bv,bw,aB,aC int32
var bx,by,bz,bA int64
u= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+8)=u
aD= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(aD)+16)
aE= *_i32(a,uint32(v)+8)
J=int32(*_i16(a,uint32(v)+4))
if J<0{goto s
}
K=J>>5
t:if K<=u{goto u
}
d=Fn35538(m,v,u)
a=m.M
w= *_i32(a,uint32(l0)+4)
if d&-2048==55296{goto v
}
aG= *_i32(a,uint32(w)+16)
aH= *_i32(a,uint32(l0)+12)
aI=Fn35541(m,aG,aH,1)
a=m.M
*_i32(a,uint32(l0)+12)=aI
switch d-10{case 0:goto w
case 1,2:goto x
case 3:goto e
default:}
if d==133{goto e
}
if d==8232{goto e
}
x:aJ= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=aJ+1
*_i32(a,uint32(l0)+28)=d
e=d
b:aP=0
*_u8(a,uint32(l1)+4)=uint8(aP)
*_i32(a,uint32(l1))=e
if e==39{goto y
}
r=e
z:if r== -1{goto l
}
a6=int32(*_u8(a,uint32(l0)+16))
if a6!=0{goto A
}
ag=l0+12
if r!=35{I=r
goto m
}
ah= *_i32(a,uint32(l0)+8)
B:ai= *_i32(a,uint32(l0)+12)
a8= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(a8)+16)
a9= *_i32(a,uint32(E)+8)
aj=int32(*_i16(a,uint32(E)+4))
if aj<0{goto C
}
ak=aj>>5
D:if ak<=ai{goto E
}
g=Fn35538(m,E,ai)
a=m.M
F= *_i32(a,uint32(l0)+4)
if g&-2048==55296{goto F
}
bb= *_i32(a,uint32(F)+16)
bc= *_i32(a,uint32(l0)+12)
bd=Fn35541(m,bb,bc,1)
a=m.M
*_i32(a,uint32(l0)+12)=bd
switch g-10{case 0:goto G
case 1,2:goto H
case 3:goto f
default:}
if g==133{goto f
}
if g==8232{goto f
}
H:be= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=be+1
*_i32(a,uint32(l0)+28)=g
b=g
c: *_i32(a,uint32(l1))=b
ar=1
as=b+ar
if ar<<(uint(as)%32)&18433!=0{goto I
}
at=0
J:if at!=0{goto n
}
if b==8232{goto n
}
if b!=133{goto B
}
n:bk= *_i32(a,uint32(ag))
if bk-1<=ah{I=b
goto m
}
H=ah
K:bl= *_i32(a,uint32(l0)+4)
Fn35556(m,bl+20,H,32)
a=m.M
bm=m.ExcPending
if bm!=0{goto o
}
au=1
av=H+au
bn= *_i32(a,uint32(l0)+12)
if av<bn-au{H=av
goto K
}
bo= *_i32(a,uint32(l1))
I=bo
m:if I!=92{goto l
}
bp=1
*_u8(a,uint32(l1)+4)=uint8(bp)
aw= *_i32(a,uint32(l0)+12)
bq= *_i32(a,uint32(l0)+4)
br= *_i32(a,uint32(bq)+16)
bs=Fn35531(m,br,ag)
a=m.M
bt=m.ExcPending
if bt!=0{goto o
}
*_i32(a,uint32(l1))=bs
ax= *_i32(a,uint32(l0)+12)
if aw!=ax{goto h
}
ay= *_i32(a,uint32(l0)+4)
az= *_i32(a,uint32(ay)+8)
bu= *_i32(a,uint32(az))
if 0<bu{goto h
}
*_i32(a,uint32(az))=66049
t= *_i32(a,uint32(ay)+12)
if t==0{goto h
}
aA=0
*_u16(a,uint32(t)+40)=uint16(aA)
*_u16(a,uint32(t)+8)=uint16(aA)
bA= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(t))=bA
h:bv= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=bv+(ax-aw)
l:return
s:K=aE
goto t
u:e= -1
goto b
v:L= *_i32(a,uint32(w)+8)
aF= *_i32(a,uint32(L))
if 0<aF{goto L
}
*_i32(a,uint32(L))=12
n= *_i32(a,uint32(w)+12)
if n==0{goto M
}
N=0
*_u16(a,uint32(n)+40)=uint16(N)
*_u16(a,uint32(n)+8)=uint16(N)
bx= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(n))=bx
e= -1
goto b
L:e= -1
goto b
M:e= -1
goto b
i: *_i32(a,uint32(l0)+28)=d
e=d
goto b
e:O=0
*_i32(a,uint32(l0)+24)=O
aL= *_i32(a,uint32(l0)+20)
P=aL+1
*_i32(a,uint32(l0)+20)=P
aM=int32(*_u8(a,uint32(l0)+16))
if aM==O{goto i
}
Q= *_i32(a,uint32(l0)+4)
R= *_i32(a,uint32(Q)+8)
aN= *_i32(a,uint32(R))
if 0<aN{goto p
}
*_i32(a,uint32(R))=66056
j= *_i32(a,uint32(Q)+12)
if j==0{goto p
}
x=0
*_u16(a,uint32(j)+40)=uint16(x)
*_u16(a,uint32(j)+8)=uint16(x)
*_i32(a,uint32(j)+4)=x
*_i32(a,uint32(j))=P
p:aO=0
*_u8(a,uint32(l0)+16)=uint8(aO)
goto i
w:aK= *_i32(a,uint32(l0)+28)
if aK==13{goto i
}
goto e
N:bw=0
*_u8(a,uint32(l1)+4)=uint8(bw)
aB=int32(*_u8(a,uint32(l0)+16))
if aB!=0{goto O
}
aC=40
P: *_i32(a,uint32(l1))=aC
*_u8(a,uint32(l0)+16)=uint8(base.B2i32(aB==0))
return
y:aQ= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(aQ)+16)
p= *_i32(a,uint32(l0)+12)
aR= *_i32(a,uint32(o)+8)
y=int32(*_i16(a,uint32(o)+4))
if y<0{goto Q
}
z=y>>5
R:if uint32(z)<=uint32(p){h=65535
goto a
}
aS= *_i32(a,uint32(o)+16)
if y&2!=0{goto S
}
A=aS
T:S=A+p<<1
c=int32(*_u16(a,uint32(S)))
if c&63488!=55296{h=c
goto a
}
if c&1024==0{goto U
}
if p<=0{h=c
goto a
}
V=int32(*_u16(a,uint32(S-2)))
if V&64512!=55296{h=c
goto a
}
h=c+V<<10-56613888
a:W=h
V:if W!=39{goto N
}
X= *_i32(a,uint32(l0)+12)
aT= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(aT)+16)
aU= *_i32(a,uint32(B)+8)
Y=int32(*_i16(a,uint32(B)+4))
if Y<0{goto W
}
Z=Y>>5
X:if Z<=X{goto Y
}
f=Fn35538(m,B,X)
a=m.M
C= *_i32(a,uint32(l0)+4)
if f&-2048==55296{goto Z
}
aW= *_i32(a,uint32(C)+16)
aX= *_i32(a,uint32(l0)+12)
aY=Fn35541(m,aW,aX,1)
a=m.M
*_i32(a,uint32(l0)+12)=aY
switch f-10{case 0:goto aa
case 1,2:goto ab
case 3:goto g
default:}
if f==133{goto g
}
if f==8232{goto g
}
ab:aZ= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=aZ+1
*_i32(a,uint32(l0)+28)=f
i=f
d:a5=1
*_u8(a,uint32(l1)+4)=uint8(a5)
*_i32(a,uint32(l1))=i
r=i
goto z
Q:z=aR
goto R
S:A=o+6
goto T
U:T=p+1
if T==z{h=c
goto a
}
U=int32(*_u16(a,uint32(A+T<<1)))
if U&64512!=56320{h=c
goto a
}
W=c<<10+U-56613888
goto V
W:Z=aU
goto X
Y:i= -1
goto d
Z:aa= *_i32(a,uint32(C)+8)
aV= *_i32(a,uint32(aa))
if 0<aV{goto ac
}
*_i32(a,uint32(aa))=12
q= *_i32(a,uint32(C)+12)
if q==0{goto ad
}
ab=0
*_u16(a,uint32(q)+40)=uint16(ab)
*_u16(a,uint32(q)+8)=uint16(ab)
by= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(q))=by
i= -1
goto d
ac:i= -1
goto d
ad:i= -1
goto d
j: *_i32(a,uint32(l0)+28)=f
i=f
goto d
g:ac=0
*_i32(a,uint32(l0)+24)=ac
a1= *_i32(a,uint32(l0)+20)
ad=a1+1
*_i32(a,uint32(l0)+20)=ad
a2=int32(*_u8(a,uint32(l0)+16))
if a2==ac{goto j
}
ae= *_i32(a,uint32(l0)+4)
af= *_i32(a,uint32(ae)+8)
a3= *_i32(a,uint32(af))
if 0<a3{goto q
}
*_i32(a,uint32(af))=66056
k= *_i32(a,uint32(ae)+12)
if k==0{goto q
}
D=0
*_u16(a,uint32(k)+40)=uint16(D)
*_u16(a,uint32(k)+8)=uint16(D)
*_i32(a,uint32(k)+4)=D
*_i32(a,uint32(k))=ad
q:a4=0
*_u8(a,uint32(l0)+16)=uint8(a4)
goto j
aa:a0= *_i32(a,uint32(l0)+28)
if a0==13{goto j
}
goto g
A:a7=1
*_u8(a,uint32(l1)+4)=uint8(a7)
return
C:ak=a9
goto D
E:b= -1
goto c
F:al= *_i32(a,uint32(F)+8)
ba= *_i32(a,uint32(al))
if 0<ba{goto ae
}
*_i32(a,uint32(al))=12
s= *_i32(a,uint32(F)+12)
if s==0{goto af
}
am=0
*_u16(a,uint32(s)+40)=uint16(am)
*_u16(a,uint32(s)+8)=uint16(am)
bz= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(s))=bz
b= -1
goto c
ae:b= -1
goto c
af:b= -1
goto c
k: *_i32(a,uint32(l0)+28)=g
b=g
goto c
f:an=0
*_i32(a,uint32(l0)+24)=an
bg= *_i32(a,uint32(l0)+20)
ao=bg+1
*_i32(a,uint32(l0)+20)=ao
bh=int32(*_u8(a,uint32(l0)+16))
if bh==an{goto k
}
ap= *_i32(a,uint32(l0)+4)
aq= *_i32(a,uint32(ap)+8)
bi= *_i32(a,uint32(aq))
if 0<bi{goto r
}
*_i32(a,uint32(aq))=66056
l= *_i32(a,uint32(ap)+12)
if l==0{goto r
}
G=0
*_u16(a,uint32(l)+40)=uint16(G)
*_u16(a,uint32(l)+8)=uint16(G)
*_i32(a,uint32(l)+4)=G
*_i32(a,uint32(l))=ao
r:bj=0
*_u8(a,uint32(l0)+16)=uint8(bj)
goto k
G:bf= *_i32(a,uint32(l0)+28)
if bf==13{goto k
}
goto f
I:at=base.B2i32(uint32(as)<=14)
goto J
o:return
O:aC=41
goto P
}
func Fn34863(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,C,D,i,j,k,b,l,n,E,f,o,d,g,F,G int32
var H,I,p,q,c,r,J,K,L,N,O,P,Q,R,S,T int32
var U,s,V,t,e,h,u,v,w,W,X,x,y,Y,Z,aa int32
var ab,ac,ad,ae,z,af,A,ag int32
_,_=N,aa
B=m.G0
C=m.G4
if B-C<65536{goto c
}
D=m.G0
m.G0=D-32
i= *_i32(a,uint32(l0)+36)
j=i<<2+l0
k=12
b= *_i32(a,uint32(j+k))
l=l0+k
if b!=0{goto d
}
n=l
e:E= *_i32(a,uint32(n))
f=j+8
o=i
f:d= *_i32(a,uint32(f))
if d==0{goto b
}
g= *_i32(a,uint32(d)+8)
if 0<=g{goto b
}
if E<=g{goto g
}
h:G= *_i32(a,uint32(d))
H= *_i32(a,uint32(G)+20)
m.T0[H].(func(*base.Module,int32,int32))(m,d,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:p=1
q=o-p
if p<q{f=f-4
o=q
goto f
}
c= *_i32(a,uint32(l0)+36)
r=c-1
if b==0{goto i
}
P= *_i32(a,uint32(b))
Q= *_i32(a,uint32(P)+20)
m.T0[Q].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
j:S=int32(*_u16(a,uint32(l0+r<<1+60)))
T= *_i32(a,uint32(l1))
U= *_i32(a,uint32(T)+60)
s=m.T0[U].(func(*base.Module,int32,int32)int32)(m,l1,S)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l0)+8)=s
if 2<=c{goto k
}
l:ag=m.G0
m.G0=ag+32
return
c:base.Wasm_trap_unreachable()
for{}
d:n=b+8
goto e
g:F= *_i32(a,uint32(l))
if g<=F{goto b
}
goto h
a:return
i:J= *_i32(a,uint32(l0+r<<2+40))
K= *_i32(a,uint32(l1))
L= *_i32(a,uint32(K)+68)
N=m.T0[L].(func(*base.Module,int32,int32,int32)int32)(m,l1,J,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto j
k:t=1
e=c<<2+l0+32
h=c<<(uint(t)%32)+l0+56
u=s
v=c-t
m:w= *_i32(a,uint32(e-24))
if w==0{goto n
}
X= *_i32(a,uint32(w)+8)
x=u-X
y=0
o:Y= *_i32(a,uint32(l1))
Z= *_i32(a,uint32(Y)+68)
aa=m.T0[Z].(func(*base.Module,int32,int32,int32)int32)(m,l1,x,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=int32(*_u16(a,uint32(h)))
ad= *_i32(a,uint32(l1))
ae= *_i32(a,uint32(ad)+60)
z=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,l1,ac)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l0)+8)=z
A=v-1
if 0<A{e=e-4
h=h-2
u=z
v=A
goto m
}
goto l
n:W= *_i32(a,uint32(e))
x=W
y=1
goto o
}
func Fn34909(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var f,a,n,o,p,h,q,r,d,s,i,b,t,u,j,v int32
var w,x,e,y,k,l,g int32
f=0
if l0==f{goto f
}
a=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,l1,l2)
c=m.M
n=m.ExcPending
if n!=0{goto c
}
if a<0{g=f
goto d
}
if 55296<=uint32(a){goto g
}
r=int32(*(*uint16)(unsafe.Add(c,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[129]))))
d=a&31+r<<2
a:s=int32(*(*uint16)(unsafe.Add(c,uint32(d<<1)+uint32(_consts[129]))))
i=s&7
if 4<=uint32(i){goto e
}
l=i
h:g=base.B2i32(l!=0)
d:return g
f:return 0
c:return 0
g:if 65536<=uint32(a){goto i
}
if uint32(a)<56320{goto j
}
h=0
k:q=int32(*(*uint16)(unsafe.Add(c,uint32(int32(uint32(a)>>4)&268435454+h)+uint32(_consts[129]))))
d=a&31+q<<2
goto a
i:if 1114111<uint32(a){d=3596
goto a
}
if 919551<uint32(a){d=13540
goto a
}
o=int32(*(*uint16)(unsafe.Add(c,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[130]))))
p=int32(*(*uint16)(unsafe.Add(c,uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[129]))))
d=a&31+p<<2
goto a
j:h=640
goto k
e:b=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,l1,0)
c=m.M
t=m.ExcPending
if t!=0{goto c
}
if b<0{g=f
goto d
}
if uint32(b)<=55295{goto l
}
if uint32(b)<=65535{goto m
}
if 1114111<uint32(b){e=3596
goto b
}
if 919551<uint32(b){e=13540
goto b
}
w=int32(*(*uint16)(unsafe.Add(c,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[130]))))
x=int32(*(*uint16)(unsafe.Add(c,uint32(int32(uint32(b)>>4)&126+w<<1)+uint32(_consts[129]))))
e=b&31+x<<2
b:y=int32(*(*uint16)(unsafe.Add(c,uint32(e<<1)+uint32(_consts[129]))))
k=y&7
if 3<uint32(k){goto e
}
l=k
goto h
l:u=int32(*(*uint16)(unsafe.Add(c,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[129]))))
e=b&31+u<<2
goto b
m:if uint32(b)<56320{goto n
}
j=0
o:v=int32(*(*uint16)(unsafe.Add(c,uint32(int32(uint32(b)>>4)&268435454+j)+uint32(_consts[129]))))
e=b&31+v<<2
goto b
n:j=640
goto o
}
func Fn35607(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aJ,aK,aL,b,aM,z,V,aN,aO,aP,aQ,aR,aS,aT,t,u int32
var aU,W,aV,A,X,aW,B,C,aX,D,f,Y,j,v,Z,aY int32
var w,aa,c,ab,aZ,ac,a0,a1,a2,k,l,ad,h,ae,d,af int32
var ag,E,ah,ai,aj,ak,a3,al,a4,a5,F,am,an,ao,a6,ap int32
var a7,a8,n,aq,g,a9,G,ba,ar,as,x,bb,bc,at,H,bd int32
var e,be,o,i,I,au,av,aw,ax,ay,az,aA,J,aB,aC,K int32
var aD,bf,p,L,aE,bg,q,bh,N,O,P,aF,Q,aG,aH,R int32
var aI,S,T,y,U,r,s,bi,bj int32
_=bi
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto p
}
aL=m.G0
b=aL-192
m.G0=b
aM=2
*_u16(a,uint32(b)+132)=uint16(aM)
*_i32(a,uint32(b)+128)=26254004
z=0
*_i32(a,uint32(b)+124)=z
V=Fn34496(m,b+124)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
aO= *_i32(a,uint32(b)+124)
if 0<aO{s=z
goto c
}
aP= *_i32(a,uint32(V))
aQ= *_i32(a,uint32(aP)+28)
aR=m.T0[aQ].(func(*base.Module,int32,int32,int32)int32)(m,V,l1,b+128)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
if aR!=0{goto q
}
if l1<0{s=z
goto c
}
c=l1
k:ab=0
*_i32(a,uint32(b))=ab
if uint32(c)<=55295{goto r
}
if uint32(c)<=65535{goto s
}
if 1114111<uint32(c){k=3596
goto d
}
if 919551<uint32(c){k=13540
goto d
}
a1=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[130])))
a2=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+a1<<1)+uint32(_consts[129])))
k=c&31+a2<<2
d:l=int32(*_u16(a,uint32(k<<1)+uint32(_consts[129])))
if l&8==0{goto t
}
ad=int32(uint32(l)>>3)&8190
h=ad+26021906
ae=int32(*_i16(a,uint32(ad)+uint32(_consts[131])))
d=ae&65535
if ae<0{goto u
}
if d&128==0{goto h
}
af=int32(*_u8(a,uint32(d&127)+uint32(_consts[132])))
ag=2
if d&256!=0{goto v
}
E=h+af<<1
w:ah=int32(*_u16(a,uint32(E)))
ai=int32(uint32(ah)>>4)&15
if ai==0{goto h
}
*_i32(a,uint32(b))=E+ah&15<<1+2
g=ai
a:s=base.B2i32(0<=g)
c:bi=Fn35521(m,b+128)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
m.G0=b+192
return s
p:base.Wasm_trap_unreachable()
for{}
b:return 0
i:ba= *_i32(a,uint32(b)+136)
ar=base.I32_extend16_s(w)
if ar<0{goto x
}
as=ar>>5
y:x=Fn35746(m,1,b,62,G,as,22932,b+124)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
bc= *_i32(a,uint32(b)+124)
if 0<bc{s=aa
goto c
}
at=int32(*_u16(a,uint32(b)+132))
H=base.I32_extend16_s(at)
if at&17!=0{e=0
goto l
}
if H&2!=0{e=b+134
goto l
}
bd= *_i32(a,uint32(b)+144)
e=bd
l:be= *_i32(a,uint32(b)+136)
if H<0{goto z
}
o=H>>5
A:i=0
if e==i{r=i
goto e
}
if o< -1{r=i
goto e
}
if b==0{r=i
goto e
}
if x< -1{r=i
goto e
}
if x&o<0{goto B
}
if o<0{goto C
}
p=o
D:if x<0{goto E
}
q=x
F:bh=base.B2i32(p<q)
N=base.B2i32(q<p)-bh
if e==b{y=N
goto j
}
if p<q{goto G
}
O=q
H:if O==0{y=N
goto j
}
P=b
aF=O<<1
Q=e
I:aG=int32(*_u16(a,uint32(Q)))
aH=int32(*_u16(a,uint32(P)))
if aG==aH{goto J
}
S=aH
T=aG
m:y=T&65535-S
j:U=y
n:r=U
e:s=base.B2i32(r!=0)
goto c
K:a9= *_i32(a,uint32(b)+144)
G=a9
goto i
q:aT= *_i32(a,uint32(b)+136)
t=int32(*_i16(a,uint32(b)+132))
if t<0{goto L
}
u=t>>5
M:if u==1{goto N
}
if u<=2{goto O
}
w=t
P:aa=0
if w&17!=0{G=aa
goto i
}
if w&2==0{goto K
}
G=b+134
goto i
L:u=aT
goto M
N:aU= *_i32(a,uint32(b)+144)
if t&2!=0{goto Q
}
W=aU
R:aV=int32(*_u16(a,uint32(W)))
c=aV
goto k
Q:W=b+134
goto R
O:A=b+128
X=0
aW= *_i32(a,uint32(A)+8)
B=int32(*_i16(a,uint32(A)+4))
if B<X{goto S
}
C=B>>5
T:if uint32(C)<=uint32(X){j=65535
goto f
}
aX= *_i32(a,uint32(A)+16)
if B&2!=0{goto U
}
D=aX
V:f=int32(*_u16(a,uint32(D+0)))
if f&63488!=55296{j=f
goto f
}
if f&1024==0{goto W
}
j=f
f:v=j
X:if 0<=v{goto Y
}
Z:aY=int32(*_u16(a,uint32(b)+132))
w=aY
goto P
S:C=aW
goto T
U:D=b+134
goto V
W:if 1==C{j=f
goto f
}
Y=int32(*_u16(a,uint32(D+2)))
if Y&64512!=56320{j=f
goto f
}
v=f<<10+Y-56613888
goto X
Y:if uint32(v)<65536{goto aa
}
Z=2
ab:if u==Z{c=v
goto k
}
goto Z
aa:Z=1
goto ab
ac:g=c^ -1
goto a
g:if n==c{goto ad
}
aq=ab
ae:g=aq^n
goto a
r:aZ=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[129])))
k=c&31+aZ<<2
goto d
s:if uint32(c)<56320{goto af
}
ac=0
ag:a0=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+ac)+uint32(_consts[129])))
k=c&31+a0<<2
goto d
af:ac=640
goto ag
t:if l&2==0{n=c
goto g
}
n=c+base.I32_extend16_s(l)>>7
goto g
h:if d&512!=0{goto ah
}
if l&2==0{goto o
}
if d&16==0{goto o
}
aj=int32(*_u8(a,uint32(d&15)+uint32(_consts[132])))
ak=0
if d&256==ak{goto ai
}
al=h+aj<<2
a4=int32(*_u16(a,uint32(al)))
a5=int32(*_u16(a,uint32(al)+2))
F=a4<<16|a5
aj:if d&1024!=0{goto ak
}
am=F
al:g=am+c
goto a
u:if c==73{goto am
}
if c!=304{goto h
}
*_i32(a,uint32(b))=26020256
g=2
goto a
am:g=105
goto a
v:E=h+af<<(uint(ag)%32)+ag
goto w
ah:g=c^ -1
goto a
o:if d&2!=0{goto an
}
if d&1==0{goto ac
}
an=0
ao:ao=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(an)%32))^int64(int32(-1)))&d)+uint32(_consts[132])))
if d&256==0{goto ap
}
ap=h+ao<<2
a7=int32(*_u16(a,uint32(ap)))
a8=int32(*_u16(a,uint32(ap)+2))
n=a7<<16|a8
goto g
ai:a3=int32(*_u16(a,uint32(h+aj<<1)))
F=a3
goto aj
ak:am=ak-F
goto al
an:an=1
goto ao
ap:a6=int32(*_u16(a,uint32(h+ao<<1)))
n=a6
goto g
ad:aq= -1
goto ae
x:as=ba
goto y
z:o=be
goto A
B:if e==b{U=0
goto n
}
I=int32(*_u16(a,uint32(e)))
au=int32(*_u16(a,uint32(b)))
if I!=au{S=au
T=I
goto m
}
av=b
aw=e
ax=I
aq:ay=0
if ax&65535==ay{U=ay
goto n
}
az=2
aA=aw+az
J=int32(*_u16(a,uint32(aA)))
aB=av+az
aC=int32(*_u16(a,uint32(aB)))
if J==aC{av=aB
aw=aA
ax=J
goto aq
}
S=aC
T=J
goto m
C:K=i
ar:aD=K+2
bf=int32(*_u16(a,uint32(e+K)))
if bf!=0{K=aD
goto ar
}
p=(aD-2)>>1
goto D
E:L=0
as:aE=L+2
bg=int32(*_u16(a,uint32(b+L)))
if bg!=0{L=aE
goto as
}
q=(aE-2)>>1
goto F
G:O=p
goto H
J:R=2
aI=aF-R
if aI!=0{P=P+R
aF=aI
Q=Q+R
goto I
}
y=N
goto j
}
func Fn35608(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,R,b,u,S,T,c,U,V,v,w,x,W,y,X,Y int32
var z,o,Z,g,aa,A,B,ab,ac,C,d,ad,h,i,ae,D int32
var e,af,f,j,ag,p,q,E,k,F,ah,l,ai,G,aj,H int32
var ak,I,r,al,s,J,K,am,L,an,ao,N,ap,n,O,aq int32
var ar,as,at,P int32
var Q int64
_,_,_=ab,aq,as
t=0
R=m.G0
b=R-176
m.G0=b
*_i32(a,uint32(b)+172)=t
u=Fn34340(m,b+172)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+172)
if T<=0{goto f
}
P=t
g:m.G0=b+176
return P
a:return 0
f:c=b+108
U=2
*_u16(a,uint32(c)+4)=uint16(U)
*_i32(a,uint32(c))=26254004
if uint32(l1)<=65535{goto h
}
if 1114111<uint32(l1){goto i
}
V=int32(uint32(l1)>>10)-10304
*_u16(a,uint32(c)+6)=uint16(V)
v=l1&1023| -9216
w=8
x=66
j: *_u16(a,uint32(c+w))=uint16(v)
*_u16(a,uint32(c)+4)=uint16(x)
i:W=2
*_u16(a,uint32(b)+48)=uint16(W)
*_i32(a,uint32(b)+44)=26254004
Q=0
*_i64(a,uint32(b)+16)=Q
*_i32(a,uint32(b)+8)=u
*_i64(a,uint32(b)+24)=Q
y=0
*_u8(a,uint32(b)+32)=uint8(y)
*_i32(a,uint32(b)+12)=b+44
X=Fn34544(m,b+8,5,b+172)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto k
}
l:C= *_i32(a,uint32(b)+16)
if C!=0{goto m
}
n:l=0
ai= *_i32(a,uint32(b)+172)
if ai<=l{goto o
}
O=l
p:aq=Fn35521(m,b+44)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn35521(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
P=O&1
goto g
h:v=l1
w=6
x=34
goto j
k:z=int32(*_u16(a,uint32(c)+4))
o=base.I32_extend16_s(z)
if z&17!=0{g=y
goto c
}
if o&2!=0{goto q
}
Z= *_i32(a,uint32(c)+16)
g=Z
c:aa= *_i32(a,uint32(c)+8)
if o<0{goto r
}
A=o>>5
s:B=1
ab=Fn34569(m,u,g,g+A<<(uint(B)%32),0,B,b+8,b+172)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto l
q:g=b+114
goto c
r:A=aa
goto s
m:d= *_i32(a,uint32(b)+12)
ad= *_i32(a,uint32(b)+24)
h=(ad-C)>>1
if h< -1{goto d
}
i=int32(*_u16(a,uint32(d)+4))
if i&16==0{goto d
}
ae= *_i32(a,uint32(d)+12)
D=i&2
if D!=0{goto t
}
e=ae
u:if h== -1{goto v
}
if h<e{goto w
}
E=e
x:k=E
y:if k<=1023{goto z
}
*_i32(a,uint32(d)+8)=k
F=i| -32
A:ah=F&65519
*_u16(a,uint32(d)+4)=uint16(ah)
d:goto n
t:e=29
goto u
v:af= *_i32(a,uint32(d)+16)
if D!=0{goto B
}
f=af
C:if e<=0{q=f
goto e
}
j=f
D:ag=int32(*_u16(a,uint32(j)))
if ag==0{q=j
goto e
}
p=j+2
if uint32(p)<uint32(f+e<<1){j=p
goto D
}
q=p
e:k=(q-f)>>1
goto y
B:f=d+6
goto C
w:E=h
goto x
z:F=i&31|k<<5
goto A
o:G=int32(*_u16(a,uint32(b)+48))
if G&1!=0{goto E
}
H=int32(*_u16(a,uint32(c)+4))
if H&1!=0{n=l
goto b
}
ak= *_i32(a,uint32(b)+52)
I=base.I32_extend16_s(G)
if I<0{goto F
}
r=I>>5
G:al= *_i32(a,uint32(c)+8)
s=base.I32_extend16_s(H)
if s<0{goto H
}
J=s>>5
I:if r!=J{n=l
goto b
}
K=b+44
am= *_i32(a,uint32(c)+16)
if s&2!=0{goto J
}
L=am
K:an= *_i32(a,uint32(K)+16)
ao=int32(*_u16(a,uint32(K)+4))
if ao&2!=0{goto L
}
N=an
M:ap=Fn37983(m,N,L,r<<1)
a=m.M
n=base.B2i32(base.B2i32(ap==0)!=0)
b:O=n^1
goto p
E:aj=int32(*_u16(a,uint32(c)+4))
n=aj
goto b
F:r=ak
goto G
H:J=al
goto I
J:L=b+114
goto K
L:N=b+50
goto M
}
func Fn35711(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,k,l,e,n,f,o,g,E,p,F,G,q,r,s int32
var t,h,H,I,u,v,i,w,J,x,y,z,A,B,j,K int32
var C,D,L,b int32
c= -1
if l2<0{b=c
goto a
}
d=l1&268435455
switch int32(uint32(l1)>>28)-2{case 0:goto b
default:b=c
case 2:goto c
case 3:goto d
}
a:return b
c:if d==0{b=c
goto a
}
y= *_i32(a,uint32(l0)+4)
z=y+d<<2
A= *_i32(a,uint32(z))
if A<=l2{b=c
goto a
}
B=z+4
if l3!=0{goto e
}
f:D=2
L= *_i32(a,uint32(B+A<<(uint(D)%32)+l2<<(uint(D)%32)))
b=L
goto a
d:G= *_i32(a,uint32(l0)+8)
q=G+d<<1
r=int32(*_u16(a,uint32(q)))
if uint32(r)<=uint32(l2){b=c
goto a
}
s=q+2
if l3!=0{goto g
}
h:v=1
i=int32(*_u16(a,uint32(s+l2<<(uint(v)%32)+r<<(uint(v)%32))))
w= *_i32(a,uint32(l0)+32)
if w<=i{goto i
}
x=i
j:return x|1610612736
b:if d==0{b=c
goto a
}
k= *_i32(a,uint32(l0)+4)
l=k+d<<2
e=int32(*_u16(a,uint32(l)))
if uint32(e)<=uint32(l2){b=c
goto a
}
n=l+2
f=1
if l3!=0{goto k
}
l:F= *_i32(a,uint32(n+e<<(uint(f)%32)+(e^-1)&f<<(uint(f)%32)+l2<<2))
return F
k:o= *_i32(a,uint32(l0)+20)
g=int32(*_u16(a,uint32(n+l2<<1)))
if g<o{goto m
}
E= *_i32(a,uint32(l0)+12)
p=E+g-o
n: *_i32(a,uint32(l3))=p
goto l
m:p=g+k
goto n
g:t= *_i32(a,uint32(l0)+20)
h=int32(*_u16(a,uint32(s+l2<<1)))
if h<t{goto o
}
I= *_i32(a,uint32(l0)+12)
u=I+h-t
p: *_i32(a,uint32(l3))=u
goto h
o:H= *_i32(a,uint32(l0)+4)
u=H+h
goto p
i:J= *_i32(a,uint32(l0)+28)
x=J+(i-w)
goto j
e:j= *_i32(a,uint32(B+l2<<2))
if 0<=j{goto q
}
K= *_i32(a,uint32(l0)+12)
C=K+j&2147483647
r: *_i32(a,uint32(l3))=C
goto f
q:C=j+y
goto r
}
func Fn35718(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,c,v,w,j,x,k,l,h,y,z,n,A,o,B int32
var e,i,C,D,E,p,q,F,r,G,s,H,t,u,I,J int32
var d,K,L,N,b int32
f=0
g=m.G0
c=g+ -64
m.G0=c
v= *_i32(a,uint32(l3))
if f<v{b=f
goto a
}
if l0==0{goto f
}
if l1==0{goto j
}
if 0<=l2{goto g
}
f: *_i32(a,uint32(l3))=1
b=f
a:m.G0=c- -64
return b
g:w=Fn37997(m,l0)
a=m.M
j=Fn37984(m,l0,45,w+1)
a=m.M
if j==0{goto k
}
l=j
l:h=1
switch l-l0-3{case 0:goto m
default:e=h
case 4:goto n
}
d: *_i32(a,uint32(c)+60)=0
i=Fn35719(m,l0,l1,l2,l3)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if i!=0{b=i
goto a
}
D= *_i32(a,uint32(l3))
if 0<D{b=i
goto a
}
Fn34443(m,g+-60,l0,g+-4)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
p=0
q= *_i32(a,uint32(c)+60)
if p<q{goto h
}
if q== -124{goto h
}
F= *_i32(a,uint32(c)+4)
r=Fn35719(m,F,l1,l2,l3)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
s=0
H= *_i32(a,uint32(l3))
if base.B2i32(r==s)&base.B2i32(H<=s)&e!=0{goto i
}
d=r
c:K=int32(*_u8(a,uint32(c)+12))
if K==0{b=d
goto a
}
L= *_i32(a,uint32(c)+4)
Fn34280(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
b=d
goto a
j:if l2!=0{goto f
}
goto g
e:n=Fn34588(m,4106,l0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if n== -1{goto o
}
o=0
B= *_i32(a,uint32(l3))
if o<B{b=o
goto a
}
if l2==0{goto p
}
*_i32(a,uint32(l1))=n
b=1
goto a
k:x=Fn37997(m,l0)
a=m.M
k=Fn37984(m,l0,95,x+1)
a=m.M
if k==0{goto e
}
l=k
goto l
m:z=Fn37997(m,l0)
a=m.M
if uint32(z)<=8{e=h
goto d
}
goto e
n:y=Fn37997(m,l0)
a=m.M
if y!=11{e=h
goto d
}
goto e
b:return 0
o:e=0
goto d
p: *_i32(a,uint32(l3))=15
b=1
goto a
i:t=0
u=Fn34588(m,4106,l0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if u== -1{d=t
goto c
}
J= *_i32(a,uint32(l3))
if 0<J{d=t
goto c
}
if l2==0{goto q
}
*_i32(a,uint32(l1))=u
r:d=1
goto c
h:if e==0{d=p
goto c
}
goto i
q: *_i32(a,uint32(l3))=15
goto r
}
func Fn35952(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,q,f,g,k,r,l,s,b,c,h,i,n,t,o,u int32
var d,p,j,v,w int32
if l0!=0{goto f
}
Fn37790(m,9260736,9126149,2232,8762775)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
g:Fn37790(m,9260621,9126149,2233,8762775)
a=m.M
w=m.ExcPending
if w!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
f:if l2==0{goto g
}
e=0
*_i32(a,uint32(l2))=e
q= *_i32(a,uint32(l0))
if q==e{j=e
goto a
}
if l1&4!=0{j= -1
goto a
}
f= *_i32(a,uint32(l0)+4)
g=int32(*_u8(a,uint32(f)))
switch g{case 0:p=g
goto e
default:case 9,10,13,32,34,35,43,44,59,60,61,62,92:b=2
goto b
}
k=1
r=int32(*_u8(a,uint32(f)+1))
if r!=0{b=k
goto b
}
l=(g-9)&255
if 83<uint32(l){b=k
goto b
}
s=int32(*_u8(a,uint32(l)+uint32(_consts[133])))
b=s
b:c=f+2
h=b
h:i=int32(*_u8(a,uint32(c-1)))
switch i-34{case 0,9,10,25,26,27,28,58:d=2
goto c
case 1,2,3,4,5,6,7,8,11,12,13,14,15,16,17,18,19,20,21,22,23,24,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57:goto i
default:}
if i==0{goto j
}
i:n=1
t=int32(*_u8(a,uint32(c)))
if t!=0{d=n
goto c
}
o=(i-9)&255
if 83<uint32(o){d=n
goto c
}
u=int32(*_u8(a,uint32(o)+uint32(_consts[133])))
d=u
c:c=c+1
h=h+d
goto h
a:return j
e: *_i32(a,uint32(l2))=p
j=0
goto a
j:p=h
goto e
d:return 0
}
func Fn36081(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,i,s,t,e,u,v,j,d,f,c,w,x,y int32
var h,z,A,B,C,D,k,E,l,g,F,n,G,o,p,H int32
var I,J int32
_=E
q=m.G0
b=q-80
m.G0=b
if l0!=0{goto c
}
Fn37790(m,9260908,9121416,191,8479248)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:r=10
*_u16(a,uint32(b))=uint16(r)
if l1==0{goto b
}
i=32
base.MemoryFill(m,b,i,int32(78))
s=58
*_u8(a,uint32(b)+6)=uint8(s)
*_i32(a,uint32(b)+2)=808464432
t=10
*_u16(a,uint32(b)+78)=uint16(t)
e=int32(*_u8(a,uint32(l0)))
u=int32(*_u8(a,uint32(e&15)+uint32(_consts[134])))
*_u8(a,uint32(b)+10)=uint8(u)
v=int32(*_u8(a,uint32(int32(uint32(e)>>4))+uint32(_consts[134])))
*_u8(a,uint32(b)+9)=uint8(v)
if 95<=uint32((e-i)&255){goto d
}
j=e
e: *_u8(a,uint32(b)+60)=uint8(j)
if l1==1{goto b
}
d=1
f:f=base.I32_rem_u_s(d,int32(65535))
c=d&15
if c==0{goto g
}
h:k=b+c*3
E=base.B2i32(7<uint32(c))
if 7<uint32(c){goto i
}
l=9
j:g=int32(*_u8(a,uint32(l0+d)))
F=int32(*_u8(a,uint32(int32(uint32(g)>>4))+uint32(_consts[134])))
*_u8(a,uint32(k+l))=uint8(F)
if 7<uint32(c){goto k
}
n=10
l:G=int32(*_u8(a,uint32(g&15)+uint32(_consts[134])))
*_u8(a,uint32(k+n))=uint8(G)
if 95<=uint32((g-32)&255){goto m
}
o=g
n: *_u8(a,uint32(b|c)+60)=uint8(o)
p=d+1
if l1!=p{d=p
goto f
}
b:H= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[H].(func(*base.Module,int32))(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
m.G0=b+80
return
d:j=46
goto e
g:w= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[w].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x==0{base.MemoryFill(m,b,int32(32),int32(78))
y=58
*_u8(a,uint32(b)+6)=uint8(y)
h=15
z=int32(*_u8(a,uint32(f&h)+uint32(_consts[134])))
*_u8(a,uint32(b)+5)=uint8(z)
A=int32(*_u8(a,uint32(int32(uint32(f)>>4)&h)+uint32(_consts[134])))
*_u8(a,uint32(b)+4)=uint8(A)
B=int32(*_u8(a,uint32(int32(uint32(f)>>8)&h)+uint32(_consts[134])))
*_u8(a,uint32(b)+3)=uint8(B)
C=int32(*_u8(a,uint32(int32(uint32(f)>>12))+uint32(_consts[134])))
*_u8(a,uint32(b)+2)=uint8(C)
D=10
*_u16(a,uint32(b)+78)=uint16(D)
goto h
}
a:return
i:l=10
goto j
k:n=11
goto l
m:o=46
goto n
}
func Fn36204(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ce,cf,cg,b,ch,H,I,ci,cj,ck,c,cl,J,ai,aj,ak int32
var K,cm,cn,co,cp,cq,cr,al,cs,ct,am,cu,an,ao,ap,aq int32
var cv,ar,cw,as,at,cx,au,l,x,cy,av,F,cz,cA,cB,d int32
var cC,L,aw,ax,ay,N,cD,cE,cF,cG,cH,cI,az,cJ,cK,aA int32
var cL,aB,aC,aD,aE,cM,aF,cN,aG,aH,cO,aI,n,w,cP,cQ int32
var cR,cS,cT,cU,cV,aJ,cW,cX,O,cY,cZ,c0,e,c1,P,aK int32
var aL,aM,Q,c2,c3,c4,c5,c6,c7,aN,c8,c9,aO,da,aP,aQ int32
var aR,aS,db,aT,dc,aU,aV,dd,aW,o,y,de,df,dg,dh,di int32
var f,dj,R,aX,aY,aZ,S,dk,dl,dm,dn,do,dp,a0,dq,dr int32
var a1,ds,a2,a3,a4,a5,dt,a6,du,a7,a8,dv,a9,p,z,dw int32
var ba,T,dx,dy,dz,g,dA,U,bb,bc,bd,V,dB,dC,dD,dE int32
var dF,dG,be,dH,dI,bf,dJ,bg,bh,bi,bj,dK,bk,dL,bl,bm int32
var dM,bn,q,A,dN,dO,W,dP,dQ,dR,h,dS,X,bo,bp,bq int32
var Y,dT,dU,dV,dW,dX,dY,br,dZ,d0,bs,d1,bt,bu,bv,bw int32
var d2,bx,d3,by,bz,d4,bA,r,B,d5,d6,Z,d7,d8,d9,i int32
var ea,aa,bB,bC,bD,ab,eb,ec,ed,ee,ef,eg,bE,eh,ei,bF int32
var ej,bG,bH,bI,bJ,ek,bK,el,bL,bM,em,bN,s,C,en,ac int32
var eo,ep,eq,j,er,ad,bO,bP,bQ,ae,es,et,eu,ev,ew,ex int32
var bR,ey,ez,bS,eA,bT,bU,bV,bW,eB,bX,eC,bY,bZ,eD,b0 int32
var t,D,eE,eF,af,eG,eH,eI,k,eJ,ag,b1,b2,b3,ah,eK int32
var eL,eM,eN,eO,eP,b4,eQ,eR,b5,eS,b6,b7,b8,b9,eT,ca int32
var eU,cb,cc,eV,cd,u,E,eW,v,G,eX int32
ce=m.G0
cf=m.G4
if ce-cf<65536{goto F
}
cg=m.G0
m.G0=cg-32
b= *_i32(a,uint32(l0))
ch= *_i32(a,uint32(b))
switch ch-4{case 0:goto G
case 1:goto H
case 2:goto I
case 3,4:goto J
default:}
a:G=0
u:eX=m.G0
m.G0=eX+32
return G
F:base.Wasm_trap_unreachable()
for{}
k:G=v
goto u
I:eF= *_i32(a,uint32(b)+12)
if eF==0{goto a
}
af=b+12
eG=m.G0
eH=m.G4
if eG-eH<65536{goto K
}
eI=m.G0
m.G0=eI-32
k= *_i32(a,uint32(af))
eJ= *_i32(a,uint32(k))
switch eJ-4{case 0:goto L
case 1:goto M
case 2:goto N
case 3,4:goto O
default:}
b:E=0
v:eW=m.G0
m.G0=eW+32
if E<0{v=E
goto k
}
goto a
H:cT= *_i32(a,uint32(b)+16)
switch cT{case 0:goto P
default:case 3:goto Q
}
ac=b+12
eo=m.G0
ep=m.G4
if eo-ep<65536{goto R
}
eq=m.G0
m.G0=eq-32
j= *_i32(a,uint32(ac))
er= *_i32(a,uint32(j))
switch er-4{case 0:goto S
case 1:goto T
case 2:goto U
case 3,4:goto V
default:}
c:D=0
w:eE=m.G0
m.G0=eE+32
if D<0{v=D
goto k
}
goto a
G:F=b+12
cz=m.G0
cA=m.G4
if cz-cA<65536{goto W
}
cB=m.G0
m.G0=cB-32
d= *_i32(a,uint32(F))
cC= *_i32(a,uint32(d))
switch cC-4{case 0:goto X
case 1:goto Y
case 2:goto Z
case 3,4:goto aa
default:}
d:w=0
x:cP=m.G0
m.G0=cP+32
if w<0{v=w
goto k
}
if w!=1{goto a
}
cQ= *_i32(a,uint32(F))
cR= *_i32(a,uint32(cQ))
if cR!=4{goto a
}
cS=Fn36142(m,b)
a=m.M
G=cS
goto u
J:H=b
ab:I=H+12
ci=m.G0
cj=m.G4
if ci-cj<65536{goto ac
}
ck=m.G0
m.G0=ck-32
c= *_i32(a,uint32(I))
cl= *_i32(a,uint32(c))
switch cl-4{case 0:goto ad
case 1:goto ae
case 2:goto af
case 3,4:goto ag
default:}
e:x=0
y:cy=m.G0
m.G0=cy+32
if x<0{v=x
goto k
}
av= *_i32(a,uint32(H)+16)
if av!=0{H=av
goto ab
}
goto a
ac:base.Wasm_trap_unreachable()
for{}
l:x=l
goto y
af:cx= *_i32(a,uint32(c)+12)
if cx==0{goto e
}
au=Fn36204(m,c+12,l1,l2)
a=m.M
if au<0{l=au
goto l
}
goto e
ae:cp= *_i32(a,uint32(c)+16)
switch cp{case 0:goto ah
default:case 3:goto ai
}
at=Fn36204(m,c+12,l1,l2)
a=m.M
if at<0{l=at
goto l
}
goto e
ad:ak=c+12
K=Fn36204(m,ak,l1,l2)
a=m.M
if K<0{l=K
goto l
}
if K!=1{goto e
}
cm= *_i32(a,uint32(ak))
cn= *_i32(a,uint32(cm))
if cn!=4{goto e
}
co=Fn36142(m,c)
a=m.M
x=co
goto y
ag:J=c
aj:ai=Fn36204(m,J+12,l1,l2)
a=m.M
if ai<0{l=ai
goto l
}
aj= *_i32(a,uint32(J)+16)
if aj!=0{J=aj
goto aj
}
goto e
ai:aq=Fn36204(m,c+12,l1,l2)
a=m.M
if aq<0{l=aq
goto l
}
cv= *_i32(a,uint32(c)+20)
if cv!=0{goto ak
}
al:cw= *_i32(a,uint32(c)+24)
if cw==0{goto e
}
as=Fn36204(m,c+24,l1,l2)
a=m.M
if as<0{l=as
goto l
}
goto e
ah:cq=int32(*_u8(a,uint32(c)+5))
if cq&2!=0{goto am
}
cu= *_i32(a,uint32(c)+12)
*_i32(a,uint32(I))=cu
an=0
*_i32(a,uint32(c)+12)=an
Fn36135(m,c)
a=m.M
ao=Fn36204(m,I,l1,l2)
a=m.M
if an<=ao{goto an
}
ap=ao
ao:x=ap
goto y
am:cr= *_i32(a,uint32(l2))
al=cr+1
*_i32(a,uint32(l2))=al
cs= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l1+cs<<2))=al
ct= *_i32(a,uint32(l2))
*_i32(a,uint32(c)+20)=ct
am=Fn36204(m,c+12,l1,l2)
a=m.M
if 0<=am{goto e
}
l=am
goto l
an:ap=1
goto ao
ak:ar=Fn36204(m,c+20,l1,l2)
a=m.M
if ar<0{l=ar
goto l
}
goto al
W:base.Wasm_trap_unreachable()
for{}
m:w=n
goto x
Z:cO= *_i32(a,uint32(d)+12)
if cO==0{goto d
}
aI=Fn36204(m,d+12,l1,l2)
a=m.M
if aI<0{n=aI
goto m
}
goto d
Y:cG= *_i32(a,uint32(d)+16)
switch cG{case 0:goto ap
default:case 3:goto aq
}
aH=Fn36204(m,d+12,l1,l2)
a=m.M
if aH<0{n=aH
goto m
}
goto d
X:ay=d+12
N=Fn36204(m,ay,l1,l2)
a=m.M
if N<0{n=N
goto m
}
if N!=1{goto d
}
cD= *_i32(a,uint32(ay))
cE= *_i32(a,uint32(cD))
if cE!=4{goto d
}
cF=Fn36142(m,d)
a=m.M
w=cF
goto x
aa:L=d
ar:aw=Fn36204(m,L+12,l1,l2)
a=m.M
if aw<0{n=aw
goto m
}
ax= *_i32(a,uint32(L)+16)
if ax!=0{L=ax
goto ar
}
goto d
aq:aE=Fn36204(m,d+12,l1,l2)
a=m.M
if aE<0{n=aE
goto m
}
cM= *_i32(a,uint32(d)+20)
if cM!=0{goto as
}
at:cN= *_i32(a,uint32(d)+24)
if cN==0{goto d
}
aG=Fn36204(m,d+24,l1,l2)
a=m.M
if aG<0{n=aG
goto m
}
goto d
ap:cH=int32(*_u8(a,uint32(d)+5))
if cH&2!=0{goto au
}
cL= *_i32(a,uint32(d)+12)
*_i32(a,uint32(F))=cL
aB=0
*_i32(a,uint32(d)+12)=aB
Fn36135(m,d)
a=m.M
aC=Fn36204(m,F,l1,l2)
a=m.M
if aB<=aC{goto av
}
aD=aC
aw:w=aD
goto x
au:cI= *_i32(a,uint32(l2))
az=cI+1
*_i32(a,uint32(l2))=az
cJ= *_i32(a,uint32(d)+20)
*_i32(a,uint32(l1+cJ<<2))=az
cK= *_i32(a,uint32(l2))
*_i32(a,uint32(d)+20)=cK
aA=Fn36204(m,d+12,l1,l2)
a=m.M
if 0<=aA{goto d
}
n=aA
goto m
av:aD=1
goto aw
as:aF=Fn36204(m,d+20,l1,l2)
a=m.M
if aF<0{n=aF
goto m
}
goto at
Q:T=b+12
dx=m.G0
dy=m.G4
if dx-dy<65536{goto ax
}
dz=m.G0
m.G0=dz-32
g= *_i32(a,uint32(T))
dA= *_i32(a,uint32(g))
switch dA-4{case 0:goto ay
case 1:goto az
case 2:goto aA
case 3,4:goto aB
default:}
f:A=0
z:dN=m.G0
m.G0=dN+32
if A<0{v=A
goto k
}
dO= *_i32(a,uint32(b)+20)
if dO!=0{goto aC
}
aD:d6= *_i32(a,uint32(b)+24)
if d6==0{goto a
}
Z=b+24
d7=m.G0
d8=m.G4
if d7-d8<65536{goto aE
}
d9=m.G0
m.G0=d9-32
i= *_i32(a,uint32(Z))
ea= *_i32(a,uint32(i))
switch ea-4{case 0:goto aF
case 1:goto aG
case 2:goto aH
case 3,4:goto aI
default:}
g:C=0
A:en=m.G0
m.G0=en+32
if C<0{v=C
goto k
}
goto a
P:cU=int32(*_u8(a,uint32(b)+5))
if cU&2!=0{goto aJ
}
df= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0))=df
*_i32(a,uint32(b)+12)=0
if b!=0{goto aK
}
aL:dg=m.G0
dh=m.G4
if dg-dh<65536{goto aM
}
di=m.G0
m.G0=di-32
f= *_i32(a,uint32(l0))
dj= *_i32(a,uint32(f))
switch dj-4{case 0:goto aN
case 1:goto aO
case 2:goto aP
case 3,4:goto aQ
default:}
h:z=0
B:dw=m.G0
m.G0=dw+32
if 0<=z{goto aR
}
ba=z
aS:G=ba
goto u
aJ:cV= *_i32(a,uint32(l2))
aJ=cV+1
*_i32(a,uint32(l2))=aJ
cW= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1+cW<<2))=aJ
cX= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+20)=cX
O=b+12
cY=m.G0
cZ=m.G4
if cY-cZ<65536{goto aT
}
c0=m.G0
m.G0=c0-32
e= *_i32(a,uint32(O))
c1= *_i32(a,uint32(e))
switch c1-4{case 0:goto aU
case 1:goto aV
case 2:goto aW
case 3,4:goto aX
default:}
i:y=0
C:de=m.G0
m.G0=de+32
if 0<=y{goto a
}
v=y
goto k
aT:base.Wasm_trap_unreachable()
for{}
n:y=o
goto C
aW:dd= *_i32(a,uint32(e)+12)
if dd==0{goto i
}
aW=Fn36204(m,e+12,l1,l2)
a=m.M
if aW<0{o=aW
goto n
}
goto i
aV:c5= *_i32(a,uint32(e)+16)
switch c5{case 0:goto aY
default:case 3:goto aZ
}
aV=Fn36204(m,e+12,l1,l2)
a=m.M
if aV<0{o=aV
goto n
}
goto i
aU:aM=e+12
Q=Fn36204(m,aM,l1,l2)
a=m.M
if Q<0{o=Q
goto n
}
if Q!=1{goto i
}
c2= *_i32(a,uint32(aM))
c3= *_i32(a,uint32(c2))
if c3!=4{goto i
}
c4=Fn36142(m,e)
a=m.M
y=c4
goto C
aX:P=e
a0:aK=Fn36204(m,P+12,l1,l2)
a=m.M
if aK<0{o=aK
goto n
}
aL= *_i32(a,uint32(P)+16)
if aL!=0{P=aL
goto a0
}
goto i
aZ:aS=Fn36204(m,e+12,l1,l2)
a=m.M
if aS<0{o=aS
goto n
}
db= *_i32(a,uint32(e)+20)
if db!=0{goto a1
}
a2:dc= *_i32(a,uint32(e)+24)
if dc==0{goto i
}
aU=Fn36204(m,e+24,l1,l2)
a=m.M
if aU<0{o=aU
goto n
}
goto i
aY:c6=int32(*_u8(a,uint32(e)+5))
if c6&2!=0{goto a3
}
da= *_i32(a,uint32(e)+12)
*_i32(a,uint32(O))=da
aP=0
*_i32(a,uint32(e)+12)=aP
Fn36135(m,e)
a=m.M
aQ=Fn36204(m,O,l1,l2)
a=m.M
if aP<=aQ{goto a4
}
aR=aQ
a5:y=aR
goto C
a3:c7= *_i32(a,uint32(l2))
aN=c7+1
*_i32(a,uint32(l2))=aN
c8= *_i32(a,uint32(e)+20)
*_i32(a,uint32(l1+c8<<2))=aN
c9= *_i32(a,uint32(l2))
*_i32(a,uint32(e)+20)=c9
aO=Fn36204(m,e+12,l1,l2)
a=m.M
if 0<=aO{goto i
}
o=aO
goto n
a4:aR=1
goto a5
a1:aT=Fn36204(m,e+20,l1,l2)
a=m.M
if aT<0{o=aT
goto n
}
goto a2
aK:Fn36136(m,b)
a=m.M
Fn38023(m,b)
a=m.M
goto aL
aM:base.Wasm_trap_unreachable()
for{}
o:z=p
goto B
aP:dv= *_i32(a,uint32(f)+12)
if dv==0{goto h
}
a9=Fn36204(m,f+12,l1,l2)
a=m.M
if a9<0{p=a9
goto o
}
goto h
aO:dn= *_i32(a,uint32(f)+16)
switch dn{case 0:goto a6
default:case 3:goto a7
}
a8=Fn36204(m,f+12,l1,l2)
a=m.M
if a8<0{p=a8
goto o
}
goto h
aN:aZ=f+12
S=Fn36204(m,aZ,l1,l2)
a=m.M
if S<0{p=S
goto o
}
if S!=1{goto h
}
dk= *_i32(a,uint32(aZ))
dl= *_i32(a,uint32(dk))
if dl!=4{goto h
}
dm=Fn36142(m,f)
a=m.M
z=dm
goto B
aQ:R=f
a8:aX=Fn36204(m,R+12,l1,l2)
a=m.M
if aX<0{p=aX
goto o
}
aY= *_i32(a,uint32(R)+16)
if aY!=0{R=aY
goto a8
}
goto h
a7:a5=Fn36204(m,f+12,l1,l2)
a=m.M
if a5<0{p=a5
goto o
}
dt= *_i32(a,uint32(f)+20)
if dt!=0{goto a9
}
ba:du= *_i32(a,uint32(f)+24)
if du==0{goto h
}
a7=Fn36204(m,f+24,l1,l2)
a=m.M
if a7<0{p=a7
goto o
}
goto h
a6:do=int32(*_u8(a,uint32(f)+5))
if do&2!=0{goto bb
}
ds= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l0))=ds
a2=0
*_i32(a,uint32(f)+12)=a2
Fn36135(m,f)
a=m.M
a3=Fn36204(m,l0,l1,l2)
a=m.M
if a2<=a3{goto bc
}
a4=a3
bd:z=a4
goto B
bb:dp= *_i32(a,uint32(l2))
a0=dp+1
*_i32(a,uint32(l2))=a0
dq= *_i32(a,uint32(f)+20)
*_i32(a,uint32(l1+dq<<2))=a0
dr= *_i32(a,uint32(l2))
*_i32(a,uint32(f)+20)=dr
a1=Fn36204(m,f+12,l1,l2)
a=m.M
if 0<=a1{goto h
}
p=a1
goto o
bc:a4=1
goto bd
a9:a6=Fn36204(m,f+20,l1,l2)
a=m.M
if a6<0{p=a6
goto o
}
goto ba
aR:ba=1
goto aS
ax:base.Wasm_trap_unreachable()
for{}
p:A=q
goto z
aA:dM= *_i32(a,uint32(g)+12)
if dM==0{goto f
}
bn=Fn36204(m,g+12,l1,l2)
a=m.M
if bn<0{q=bn
goto p
}
goto f
az:dE= *_i32(a,uint32(g)+16)
switch dE{case 0:goto be
default:case 3:goto bf
}
bm=Fn36204(m,g+12,l1,l2)
a=m.M
if bm<0{q=bm
goto p
}
goto f
ay:bd=g+12
V=Fn36204(m,bd,l1,l2)
a=m.M
if V<0{q=V
goto p
}
if V!=1{goto f
}
dB= *_i32(a,uint32(bd))
dC= *_i32(a,uint32(dB))
if dC!=4{goto f
}
dD=Fn36142(m,g)
a=m.M
A=dD
goto z
aB:U=g
bg:bb=Fn36204(m,U+12,l1,l2)
a=m.M
if bb<0{q=bb
goto p
}
bc= *_i32(a,uint32(U)+16)
if bc!=0{U=bc
goto bg
}
goto f
bf:bj=Fn36204(m,g+12,l1,l2)
a=m.M
if bj<0{q=bj
goto p
}
dK= *_i32(a,uint32(g)+20)
if dK!=0{goto bh
}
bi:dL= *_i32(a,uint32(g)+24)
if dL==0{goto f
}
bl=Fn36204(m,g+24,l1,l2)
a=m.M
if bl<0{q=bl
goto p
}
goto f
be:dF=int32(*_u8(a,uint32(g)+5))
if dF&2!=0{goto bj
}
dJ= *_i32(a,uint32(g)+12)
*_i32(a,uint32(T))=dJ
bg=0
*_i32(a,uint32(g)+12)=bg
Fn36135(m,g)
a=m.M
bh=Fn36204(m,T,l1,l2)
a=m.M
if bg<=bh{goto bk
}
bi=bh
bl:A=bi
goto z
bj:dG= *_i32(a,uint32(l2))
be=dG+1
*_i32(a,uint32(l2))=be
dH= *_i32(a,uint32(g)+20)
*_i32(a,uint32(l1+dH<<2))=be
dI= *_i32(a,uint32(l2))
*_i32(a,uint32(g)+20)=dI
bf=Fn36204(m,g+12,l1,l2)
a=m.M
if 0<=bf{goto f
}
q=bf
goto p
bk:bi=1
goto bl
bh:bk=Fn36204(m,g+20,l1,l2)
a=m.M
if bk<0{q=bk
goto p
}
goto bi
aC:W=b+20
dP=m.G0
dQ=m.G4
if dP-dQ<65536{goto bm
}
dR=m.G0
m.G0=dR-32
h= *_i32(a,uint32(W))
dS= *_i32(a,uint32(h))
switch dS-4{case 0:goto bn
case 1:goto bo
case 2:goto bp
case 3,4:goto bq
default:}
j:B=0
D:d5=m.G0
m.G0=d5+32
if B<0{v=B
goto k
}
goto aD
bm:base.Wasm_trap_unreachable()
for{}
q:B=r
goto D
bp:d4= *_i32(a,uint32(h)+12)
if d4==0{goto j
}
bA=Fn36204(m,h+12,l1,l2)
a=m.M
if bA<0{r=bA
goto q
}
goto j
bo:dW= *_i32(a,uint32(h)+16)
switch dW{case 0:goto br
default:case 3:goto bs
}
bz=Fn36204(m,h+12,l1,l2)
a=m.M
if bz<0{r=bz
goto q
}
goto j
bn:bq=h+12
Y=Fn36204(m,bq,l1,l2)
a=m.M
if Y<0{r=Y
goto q
}
if Y!=1{goto j
}
dT= *_i32(a,uint32(bq))
dU= *_i32(a,uint32(dT))
if dU!=4{goto j
}
dV=Fn36142(m,h)
a=m.M
B=dV
goto D
bq:X=h
bt:bo=Fn36204(m,X+12,l1,l2)
a=m.M
if bo<0{r=bo
goto q
}
bp= *_i32(a,uint32(X)+16)
if bp!=0{X=bp
goto bt
}
goto j
bs:bw=Fn36204(m,h+12,l1,l2)
a=m.M
if bw<0{r=bw
goto q
}
d2= *_i32(a,uint32(h)+20)
if d2!=0{goto bu
}
bv:d3= *_i32(a,uint32(h)+24)
if d3==0{goto j
}
by=Fn36204(m,h+24,l1,l2)
a=m.M
if by<0{r=by
goto q
}
goto j
br:dX=int32(*_u8(a,uint32(h)+5))
if dX&2!=0{goto bw
}
d1= *_i32(a,uint32(h)+12)
*_i32(a,uint32(W))=d1
bt=0
*_i32(a,uint32(h)+12)=bt
Fn36135(m,h)
a=m.M
bu=Fn36204(m,W,l1,l2)
a=m.M
if bt<=bu{goto bx
}
bv=bu
by:B=bv
goto D
bw:dY= *_i32(a,uint32(l2))
br=dY+1
*_i32(a,uint32(l2))=br
dZ= *_i32(a,uint32(h)+20)
*_i32(a,uint32(l1+dZ<<2))=br
d0= *_i32(a,uint32(l2))
*_i32(a,uint32(h)+20)=d0
bs=Fn36204(m,h+12,l1,l2)
a=m.M
if 0<=bs{goto j
}
r=bs
goto q
bx:bv=1
goto by
bu:bx=Fn36204(m,h+20,l1,l2)
a=m.M
if bx<0{r=bx
goto q
}
goto bv
aE:base.Wasm_trap_unreachable()
for{}
r:C=s
goto A
aH:em= *_i32(a,uint32(i)+12)
if em==0{goto g
}
bN=Fn36204(m,i+12,l1,l2)
a=m.M
if bN<0{s=bN
goto r
}
goto g
aG:ee= *_i32(a,uint32(i)+16)
switch ee{case 0:goto bz
default:case 3:goto bA
}
bM=Fn36204(m,i+12,l1,l2)
a=m.M
if bM<0{s=bM
goto r
}
goto g
aF:bD=i+12
ab=Fn36204(m,bD,l1,l2)
a=m.M
if ab<0{s=ab
goto r
}
if ab!=1{goto g
}
eb= *_i32(a,uint32(bD))
ec= *_i32(a,uint32(eb))
if ec!=4{goto g
}
ed=Fn36142(m,i)
a=m.M
C=ed
goto A
aI:aa=i
bB:bB=Fn36204(m,aa+12,l1,l2)
a=m.M
if bB<0{s=bB
goto r
}
bC= *_i32(a,uint32(aa)+16)
if bC!=0{aa=bC
goto bB
}
goto g
bA:bJ=Fn36204(m,i+12,l1,l2)
a=m.M
if bJ<0{s=bJ
goto r
}
ek= *_i32(a,uint32(i)+20)
if ek!=0{goto bC
}
bD:el= *_i32(a,uint32(i)+24)
if el==0{goto g
}
bL=Fn36204(m,i+24,l1,l2)
a=m.M
if bL<0{s=bL
goto r
}
goto g
bz:ef=int32(*_u8(a,uint32(i)+5))
if ef&2!=0{goto bE
}
ej= *_i32(a,uint32(i)+12)
*_i32(a,uint32(Z))=ej
bG=0
*_i32(a,uint32(i)+12)=bG
Fn36135(m,i)
a=m.M
bH=Fn36204(m,Z,l1,l2)
a=m.M
if bG<=bH{goto bF
}
bI=bH
bG:C=bI
goto A
bE:eg= *_i32(a,uint32(l2))
bE=eg+1
*_i32(a,uint32(l2))=bE
eh= *_i32(a,uint32(i)+20)
*_i32(a,uint32(l1+eh<<2))=bE
ei= *_i32(a,uint32(l2))
*_i32(a,uint32(i)+20)=ei
bF=Fn36204(m,i+12,l1,l2)
a=m.M
if 0<=bF{goto g
}
s=bF
goto r
bF:bI=1
goto bG
bC:bK=Fn36204(m,i+20,l1,l2)
a=m.M
if bK<0{s=bK
goto r
}
goto bD
R:base.Wasm_trap_unreachable()
for{}
s:D=t
goto w
U:eD= *_i32(a,uint32(j)+12)
if eD==0{goto c
}
b0=Fn36204(m,j+12,l1,l2)
a=m.M
if b0<0{t=b0
goto s
}
goto c
T:ev= *_i32(a,uint32(j)+16)
switch ev{case 0:goto bH
default:case 3:goto bI
}
bZ=Fn36204(m,j+12,l1,l2)
a=m.M
if bZ<0{t=bZ
goto s
}
goto c
S:bQ=j+12
ae=Fn36204(m,bQ,l1,l2)
a=m.M
if ae<0{t=ae
goto s
}
if ae!=1{goto c
}
es= *_i32(a,uint32(bQ))
et= *_i32(a,uint32(es))
if et!=4{goto c
}
eu=Fn36142(m,j)
a=m.M
D=eu
goto w
V:ad=j
bJ:bO=Fn36204(m,ad+12,l1,l2)
a=m.M
if bO<0{t=bO
goto s
}
bP= *_i32(a,uint32(ad)+16)
if bP!=0{ad=bP
goto bJ
}
goto c
bI:bW=Fn36204(m,j+12,l1,l2)
a=m.M
if bW<0{t=bW
goto s
}
eB= *_i32(a,uint32(j)+20)
if eB!=0{goto bK
}
bL:eC= *_i32(a,uint32(j)+24)
if eC==0{goto c
}
bY=Fn36204(m,j+24,l1,l2)
a=m.M
if bY<0{t=bY
goto s
}
goto c
bH:ew=int32(*_u8(a,uint32(j)+5))
if ew&2!=0{goto bM
}
eA= *_i32(a,uint32(j)+12)
*_i32(a,uint32(ac))=eA
bT=0
*_i32(a,uint32(j)+12)=bT
Fn36135(m,j)
a=m.M
bU=Fn36204(m,ac,l1,l2)
a=m.M
if bT<=bU{goto bN
}
bV=bU
bO:D=bV
goto w
bM:ex= *_i32(a,uint32(l2))
bR=ex+1
*_i32(a,uint32(l2))=bR
ey= *_i32(a,uint32(j)+20)
*_i32(a,uint32(l1+ey<<2))=bR
ez= *_i32(a,uint32(l2))
*_i32(a,uint32(j)+20)=ez
bS=Fn36204(m,j+12,l1,l2)
a=m.M
if 0<=bS{goto c
}
t=bS
goto s
bN:bV=1
goto bO
bK:bX=Fn36204(m,j+20,l1,l2)
a=m.M
if bX<0{t=bX
goto s
}
goto bL
K:base.Wasm_trap_unreachable()
for{}
t:E=u
goto v
N:eV= *_i32(a,uint32(k)+12)
if eV==0{goto b
}
cd=Fn36204(m,k+12,l1,l2)
a=m.M
if cd<0{u=cd
goto t
}
goto b
M:eN= *_i32(a,uint32(k)+16)
switch eN{case 0:goto bP
default:case 3:goto bQ
}
cc=Fn36204(m,k+12,l1,l2)
a=m.M
if cc<0{u=cc
goto t
}
goto b
L:b3=k+12
ah=Fn36204(m,b3,l1,l2)
a=m.M
if ah<0{u=ah
goto t
}
if ah!=1{goto b
}
eK= *_i32(a,uint32(b3))
eL= *_i32(a,uint32(eK))
if eL!=4{goto b
}
eM=Fn36142(m,k)
a=m.M
E=eM
goto v
O:ag=k
bR:b1=Fn36204(m,ag+12,l1,l2)
a=m.M
if b1<0{u=b1
goto t
}
b2= *_i32(a,uint32(ag)+16)
if b2!=0{ag=b2
goto bR
}
goto b
bQ:b9=Fn36204(m,k+12,l1,l2)
a=m.M
if b9<0{u=b9
goto t
}
eT= *_i32(a,uint32(k)+20)
if eT!=0{goto bS
}
E:eU= *_i32(a,uint32(k)+24)
if eU==0{goto b
}
cb=Fn36204(m,k+24,l1,l2)
a=m.M
if cb<0{u=cb
goto t
}
goto b
bP:eO=int32(*_u8(a,uint32(k)+5))
if eO&2!=0{goto bT
}
eS= *_i32(a,uint32(k)+12)
*_i32(a,uint32(af))=eS
b6=0
*_i32(a,uint32(k)+12)=b6
Fn36135(m,k)
a=m.M
b7=Fn36204(m,af,l1,l2)
a=m.M
if b6<=b7{goto bU
}
b8=b7
bV:E=b8
goto v
bT:eP= *_i32(a,uint32(l2))
b4=eP+1
*_i32(a,uint32(l2))=b4
eQ= *_i32(a,uint32(k)+20)
*_i32(a,uint32(l1+eQ<<2))=b4
eR= *_i32(a,uint32(l2))
*_i32(a,uint32(k)+20)=eR
b5=Fn36204(m,k+12,l1,l2)
a=m.M
if 0<=b5{goto b
}
u=b5
goto t
bU:b8=1
goto bV
bS:ca=Fn36204(m,k+20,l1,l2)
a=m.M
if ca<0{u=ca
goto t
}
goto E
goto E
}
func Fn36228(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var S,T,U,z,c,A,o,V,B,b,W,p,C,q,X,Y int32
var j,f,r,D,Z,E,s,aa,ab,ac,F,d,G,t,ad,H int32
var e,ae,u,I,v,af,ag,k,g,w,J,ah,K,x,L,N int32
var ai,aj,ak,al,l,h,O,y,am,P,an,ao,ap,aq,n,i int32
var Q,R,ar int32
S=m.G0
T=m.G4
if S-T<65536{goto g
}
U=m.G0
m.G0=U-32
z= *_i32(a,uint32(l1))
if uint32(z)<uint32(l2){goto h
}
i:R=1
j:ar=m.G0
m.G0=ar+32
return R
g:base.Wasm_trap_unreachable()
for{}
h:c=z
k:A= *_i32(a,uint32(c))
if A!=32816{goto l
}
ao= *_i32(a,uint32(c)+4)
ap= *_i32(a,uint32(l0))
if ao!=ap{i=c
goto a
}
aq= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1))=c
*_i32(a,uint32(l0)+8)=aq-l3
n=0
c:R=n
goto j
a:Q=i+20
if uint32(Q)<uint32(l2){c=Q
goto k
}
goto i
l:if A!=16{i=c
goto a
}
o= *_i32(a,uint32(c)+4)
if 31<o{i=c
goto a
}
V= *_i32(a,uint32(l4)+44)
if int32(uint32(V)>>(uint(o)%32))&1==0{i=c
goto a
}
B= -5
b=Fn38022(m,24)
a=m.M
if b==0{n=B
goto c
}
*_i64(a,uint32(b)+12)=0
*_i32(a,uint32(b)+20)=0
*_i64(a,uint32(b)+4)= -1
*_i32(a,uint32(b))=o
W= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+4)=W-l3
p= *_i32(a,uint32(l0)+20)
C= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(l0)+12)
if q<=C{goto m
}
E=p
s=C
n: *_i32(a,uint32(l0)+16)=s+1
*_i32(a,uint32(l1))=c+20
*_i32(a,uint32(E+s<<2))=b
aa=m.G0
ab=m.G4
if aa-ab<65536{goto o
}
ac=m.G0
m.G0=ac-32
F= *_i32(a,uint32(l1))
if uint32(F)<uint32(l2){goto p
}
q:y=1
r:am=m.G0
m.G0=am+32
if y!=0{n=y
goto c
}
P= *_i32(a,uint32(l1))
an= *_i32(a,uint32(P)+8)
*_i32(a,uint32(b)+8)=an-l3
i=P
goto a
m:if p==0{goto s
}
Y=Fn38025(m,p,q<<3)
a=m.M
j=q<<1
f=Y
t: *_i32(a,uint32(l0)+20)=f
if f==0{n=B
goto c
}
r= *_i32(a,uint32(l0)+12)
if j<=r{goto e
}
D=(j-r)<<2
if D==0{goto e
}
base.MemoryFill(m,f+r<<2,int32(0),D)
e: *_i32(a,uint32(l0)+12)=j
Z= *_i32(a,uint32(l0)+16)
E=f
s=Z
goto n
s:X=Fn38022(m,32)
a=m.M
j=8
f=X
goto t
o:base.Wasm_trap_unreachable()
for{}
p:d=F
u:G= *_i32(a,uint32(d))
if G!=32816{goto v
}
aj= *_i32(a,uint32(d)+4)
ak= *_i32(a,uint32(b))
if aj!=ak{h=d
goto b
}
al= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1))=d
*_i32(a,uint32(b)+8)=al-l3
l=0
d:y=l
goto r
b:O=h+20
if uint32(O)<uint32(l2){d=O
goto u
}
goto q
v:if G!=16{h=d
goto b
}
t= *_i32(a,uint32(d)+4)
if 31<t{h=d
goto b
}
ad= *_i32(a,uint32(l4)+44)
if int32(uint32(ad)>>(uint(t)%32))&1==0{h=d
goto b
}
H= -5
e=Fn38022(m,24)
a=m.M
if e==0{l=H
goto d
}
*_i64(a,uint32(e)+12)=0
*_i32(a,uint32(e)+20)=0
*_i64(a,uint32(e)+4)= -1
*_i32(a,uint32(e))=t
ae= *_i32(a,uint32(d)+8)
*_i32(a,uint32(e)+4)=ae-l3
u= *_i32(a,uint32(b)+20)
I= *_i32(a,uint32(b)+16)
v= *_i32(a,uint32(b)+12)
if v<=I{goto w
}
K=u
x=I
x: *_i32(a,uint32(b)+16)=x+1
*_i32(a,uint32(l1))=d+20
*_i32(a,uint32(K+x<<2))=e
L=Fn36228(m,e,l1,l2,l3,l4)
a=m.M
if L!=0{l=L
goto d
}
N= *_i32(a,uint32(l1))
ai= *_i32(a,uint32(N)+8)
*_i32(a,uint32(e)+8)=ai-l3
h=N
goto b
w:if u==0{goto y
}
ag=Fn38025(m,u,v<<3)
a=m.M
k=v<<1
g=ag
z: *_i32(a,uint32(b)+20)=g
if g==0{l=H
goto d
}
w= *_i32(a,uint32(b)+12)
if k<=w{goto f
}
J=(k-w)<<2
if J==0{goto f
}
base.MemoryFill(m,g+w<<2,int32(0),J)
f: *_i32(a,uint32(b)+12)=k
ah= *_i32(a,uint32(b)+16)
K=g
x=ah
goto x
y:af=Fn38022(m,32)
a=m.M
k=8
g=af
goto z
}
func Fn36761(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aB,b,z,A,B,h,o,p,C,W,D,X,q,r,Y,E int32
var aC,F,Z,G,H,aD,aa,aE,ab,i,I,aF,J,K,L,j int32
var s,t,N,ac,O,ad,k,aG,ae,aH,af,aI,c,aJ,ag,ah int32
var ai,P,f,Q,l,aj,R,ak,al,u,v,am,an,aK,ao,ap int32
var S,g,T,n,aq,U,ar,as,w,x,at,au,aL,y,av,aM int32
var aw,ax,aN,ay,aO,aP,V,e,az,aQ,aR,aA,aS,d int32
aB=m.G0
b=aB-80
m.G0=b
z=l1
A=9439059
B=7
m:h=int32(*_u8(a,uint32(z)))
o=int32(*_u8(a,uint32(A)))
if h==o{W=h
goto g
}
if uint32((h-65)&255)<26{goto n
}
p=h
o:if uint32((o-65)&255)<26{goto p
}
C=o
q:if p==C{W=p
goto g
}
X=p-C
r:if X!=0{goto s
}
k=l1+8
t:aG=Fn37992(m,k,9582936)
a=m.M
ae=aG+k
aH=int32(*_u8(a,uint32(ae)))
if aH!=0{goto u
}
af=0
v:if af!=0{goto w
}
c=Fn38006(m,k,9437310)
a=m.M
if c==0{goto x
}
ag=c+13
ah=8729665
ai=int32(*_u8(a,uint32(ag)))
if ai==0{goto y
}
P=c+14
f=ah
Q=19
l=ai
z:aj=int32(*_u8(a,uint32(f)))
if l!=aj{u=f
v=l
goto d
}
if aj==0{u=f
v=l
goto d
}
if Q==0{u=f
v=l
goto d
}
R=1
ak=f+R
al=int32(*_u8(a,uint32(P)))
if al!=0{P=P+R
f=ak
Q=Q-R
l=al
goto z
}
u=ak
v=0
d:am=u
an=v
A:aK=int32(*_u8(a,uint32(am)))
if an-aK!=0{goto B
}
y=c+33
C:av=int32(*_u8(a,uint32(y)))
if av==0{goto h
}
if av==47{goto D
}
E: *_i32(a,uint32(b)+16)=l1
Fn36713(m,l0,8427016,b+16)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
d=0
a:m.G0=b+80
return d
e: *_i32(a,uint32(b)+64)=l1
Fn36713(m,l0,9210663,b- -64)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
d=0
goto a
i:X=0
goto r
g:if W==0{goto i
}
D=1
if B!=0{z=z+D
A=A+D
B=B-D
goto m
}
goto i
n:p=h|32
goto o
p:C=o|32
goto q
s:q=9277581
r=0
Fn37763(m)
a=m.M
Y=Fn37989(m,q,61)
a=m.M
if q==Y{goto F
}
E=Y-q
aC=int32(*_u8(a,uint32(E)+uint32(_consts[136])))
if aC!=0{i=r
goto c
}
F= *(*int32)(unsafe.Add(a,_consts[137]))
if F==0{i=r
goto c
}
Z= *_i32(a,uint32(F))
if Z==0{i=r
goto c
}
G=Z
H=F+4
G:aD=Fn38000(m,q,G,E)
a=m.M
if aD==0{goto H
}
I:ab= *_i32(a,uint32(H))
if ab!=0{G=ab
H=H+4
goto G
}
i=r
c:I=i
J:if I==0{goto e
}
aF=Fn37990(m,I,9305927)
a=m.M
if aF!=0{goto e
}
J=l1
K=9439210
L=6
K:j=int32(*_u8(a,uint32(J)))
s=int32(*_u8(a,uint32(K)))
if j==s{ac=j
goto j
}
if uint32((j-65)&255)<26{goto L
}
t=j
M:if uint32((s-65)&255)<26{goto N
}
N=s
O:if t==N{ac=t
goto j
}
ad=t-N
P:if ad!=0{goto e
}
k=l1+7
goto t
F:I=0
goto J
Q:i=aa+1
goto c
H:aa=G+E
aE=int32(*_u8(a,uint32(aa)))
if aE==61{goto Q
}
goto I
k:ad=0
goto P
j:if ac==0{goto k
}
O=1
if L!=0{J=J+O
K=K+O
L=L-O
goto K
}
goto k
L:t=j|32
goto M
N:N=s|32
goto O
u:af=ae
goto v
w: *_i32(a,uint32(b)+48)=l1
Fn36713(m,l0,8536112,b+48)
a=m.M
aI=m.ExcPending
if aI==0{d=0
goto a
}
b:return 0
x: *_i32(a,uint32(b))=l1
Fn36713(m,l0,9270718,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
d=0
goto a
h:aP=Fn37997(m,l1)
a=m.M
V=aP+1
e=Fn38022(m,V)
a=m.M
if e==0{goto l
}
if V==0{goto l
}
base.MemoryCopy(m,e,l1,V)
l:if e==0{goto R
}
aR=Fn37997(m,y)
a=m.M
aA=aR+1
if aA==0{d=e
goto a
}
base.MemoryCopy(m,e+(c-l1),e+(y-l1),aA)
d=e
goto a
D:aw=47
ax=Fn37989(m,k,aw)
a=m.M
aN=int32(*_u8(a,uint32(ax)))
if aN==aw{goto S
}
ay=0
T:if ay==c{goto h
}
*_i32(a,uint32(b)+32)=l1
Fn36713(m,l0,8526312,b+32)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
d=0
goto a
y:am=ah
an=0
goto A
B:ao=8653892
ap=int32(*_u8(a,uint32(ag)))
if ap==0{goto U
}
S=c+14
g=ao
T=25
n=ap
V:aq=int32(*_u8(a,uint32(g)))
if n!=aq{w=g
x=n
goto f
}
if aq==0{w=g
x=n
goto f
}
if T==0{w=g
x=n
goto f
}
U=1
ar=g+U
as=int32(*_u8(a,uint32(S)))
if as!=0{S=S+U
g=ar
T=T-U
n=as
goto V
}
w=ar
x=0
f:at=w
au=x
W:aL=int32(*_u8(a,uint32(at)))
if au-aL!=0{goto E
}
y=c+39
goto C
U:at=ao
au=0
goto W
S:ay=ax
goto T
R:az=0
Fn36713(m,l0,8402340,az)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
d=az
goto a
}
func Fn37076(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{j:=m.M
var q,r,s,k,t,l,u,n,v,w,x,y,z,e,o,A int32
var a,c,B,f,C,D,E,L,g,h,F,G,b,d,H,i int32
var I,J,N,p,O,K int32
q= -1
r=3
s=base.I32_div_u_s(l3,r)
k=s<<2
switch s*r^q+l3{case 0:t=k
goto a
case 1:goto c
default:l=k
}
d:if uint32(l)<uint32(l1){goto e
}
K=q
f:return K
a:l=t+2
goto d
c:t=k|1
goto a
e:if l3==0{p=l0
goto b
}
u=l0
n=l2
v=l3
w=0
x=0
g:y=int32(*(*uint8)(unsafe.Add(j,uint32(n))))
z=y|x<<8
e=u
o=w
h:A=o+2
a=int32(uint32(z)>>(uint(A)%32))&63
c=8
B=int32(uint32(a+65510)>>(uint(c)%32))
f= -1
C=int32(uint32(a+65484)>>(uint(c)%32))
D=16321
E=1
L=(a+71)&(B^f)&C|B&(a+65)|int32(uint32(a+D^f)>>(uint(c)%32))&47|(a+252)&int32(uint32(a+65474)>>(uint(c)%32))&(C^f)|int32(uint32(a^D+E^f)>>(uint(c)%32))&43
*(*uint8)(unsafe.Add(j,uint32(e)))=uint8(L)
g=o-6
h=e+E
if 5<uint32(A){e=h
o=g
goto h
}
F=1
G=v-F
if G!=0{u=h
n=n+F
v=G
w=g+8
x=z
goto g
}
if g== -8{p=h
goto b
}
b=y<<(uint(-2-g)%32)&63
d=8
H=int32(uint32(b+65510)>>(uint(d)%32))
i= -1
I=int32(uint32(b+65484)>>(uint(d)%32))
J=16321
N=(b+71)&(H^i)&I|H&(b+65)|int32(uint32(b+J^i)>>(uint(d)%32))&47|(b+252)&int32(uint32(b+65474)>>(uint(d)%32))&(I^i)|int32(uint32(b^J+1^i)>>(uint(d)%32))&43
*(*uint8)(unsafe.Add(j,uint32(h)))=uint8(N)
p=e+2
b:O=0
*(*uint8)(unsafe.Add(j,uint32(p)))=uint8(O)
K=l
goto f
}
func Fn37238(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aE,N,O,P,b,aF,aG,c,aH,Q,j,e,aI,k,aJ,R int32
var S,T,U,t,V,W,X,u,Y,Z,aa,ab,ac,v,ad,ae int32
var w,x,y,af,aK,aL,aM,f,ag,aN,aO,ah,g,l,n,o int32
var aP,p,aQ,ai,aj,ak,al,z,am,an,ao,A,ap,aq,ar,as int32
var q,B,at,C,au,av,aw,D,ax,ay,E,F,G,az,aA,H int32
var I,J,aB,aR,aS,aT,h,K,aU,aV,aW,aX,aY,aZ,r,a0 int32
var a1,a2,a3,L,a4,s,a5,a6,a7,a8,a9,ba,d,bb,bc,i int32
var bd,aC,be,aD int32
if l2==0{goto l
}
if l1!=0{goto m
}
n: *_i32(a,uint32(l0)+180)=0
o:if l2==0{goto p
}
N=Fn37997(m,l2)
a=m.M
O=0
if O<N{goto q
}
P=O
r:b=P
s:aF= *_i32(a,uint32(l0)+4)
if aF!=0{goto b
}
if l1==0{goto b
}
aG= *_i32(a,uint32(l0))
c= *_i32(a,uint32(aG)+28)
if c==0{goto b
}
aH= *_i32(a,uint32(l1)+4)
if aH!=1{goto b
}
Q= *_i32(a,uint32(l1)+36)
if Q!=0{goto t
}
j= *_i32(a,uint32(l1)+8)
e=0
aI=m.G0
k=aI-16
m.G0=k
if c==e{f=e
goto c
}
if j==0{f=e
goto c
}
aJ= *_i32(a,uint32(c)+4)
if aJ==0{f=e
goto c
}
R= *_i32(a,uint32(c)+16)
S=base.I32_rotl(R,int32(15))
T=R^15104
U=int32(*_u8(a,uint32(j)))
if U!=0{goto u
}
aa=S
ab=T
v:ac=ab*9
v=0
ad=ac*9
ae=5
w=base.I32_rotl(base.I32_rotl(aa+ac,int32(7))*5+ad,int32(7))*ae
x=w^ad+base.I32_rotl(w,int32(14))
y=x^w+base.I32_rotl(x,int32(26))
af=y^x+base.I32_rotl(y,ae)
aK=Fn15170(m,c,j,e,v,af^y+base.I32_rotl(af,int32(24)),k+12)
a=m.M
aL= *_i32(a,uint32(k)+12)
if aL==v{f=v
goto c
}
aM= *_i32(a,uint32(aK)+16)
f=aM
c:m.G0=k+16
if f!=0{goto w
}
ag= *_i32(a,uint32(l1)+36)
if ag==0{goto b
}
aN= *_i32(a,uint32(l0))
aO= *_i32(a,uint32(aN)+28)
ah=ag
g=aO
x:l= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(ah)+8)
o=0
aP=m.G0
p=aP-16
m.G0=p
if g==o{h=o
goto d
}
if l==0{h=o
goto d
}
aQ= *_i32(a,uint32(g)+4)
if aQ==0{h=o
goto d
}
ai= *_i32(a,uint32(g)+16)
aj=base.I32_rotl(ai,int32(15))
ak=ai^15104
al=int32(*_u8(a,uint32(l)))
if al!=0{goto y
}
ar=aj
as=ak
z:q=as*9
B=base.I32_rotl(ar+q,int32(7))*5
if n==0{E=B
F=q
goto h
}
at=int32(*_u8(a,uint32(n)))
if at==0{E=B
F=q
goto h
}
C=n+1
au=at
av=B
aw=q
A:D=(aw+au&255)*9
ax=base.I32_rotl(D+av,int32(7))*5
ay=int32(*_u8(a,uint32(C)))
if ay!=0{C=C+1
au=ay
av=ax
aw=D
goto A
}
E=ax
F=D
h:G=0
az=F*9
aA=5
H=base.I32_rotl(E+az,int32(7))*aA
I=H^az+base.I32_rotl(H,int32(14))
J=I^H+base.I32_rotl(I,int32(26))
aB=J^I+base.I32_rotl(J,aA)
aR=Fn15170(m,g,l,n,G,aB^J+base.I32_rotl(aB,int32(24)),p+12)
a=m.M
aS= *_i32(a,uint32(p)+12)
if aS==G{h=G
goto d
}
aT= *_i32(a,uint32(aR)+16)
h=aT
d:m.G0=p+16
if h==0{goto b
}
w:K= *_i32(a,uint32(l1)+16)
if K==0{goto i
}
aU= *_i32(a,uint32(K)+4)
if aU!=4{goto i
}
aV=Fn37239(m,l0,K,l2,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
return aV
l:return 0
m:aE= *_i32(a,uint32(l1)+12)
if aE!=0{goto o
}
goto n
p:b=0
goto s
q:P=N
goto r
j:aC=0
Fn37099(m,l0,aC,l1,9767115,aC)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
aD=0
*_i32(a,uint32(l0)+180)=aD
return aD
g:if l1==0{i=d
goto k
}
if d==0{i=d
goto k
}
bb=Fn15399(m,l1,d)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
i=bb
k:if i==0{goto j
}
*_i32(a,uint32(l0)+188)=b
*_i32(a,uint32(l0)+184)=b
bd= *_i32(a,uint32(i)+40)
*_i32(a,uint32(l0)+180)=bd
return i
b:if l3!=0{goto B
}
if l1==0{goto e
}
s= *_i32(a,uint32(l1)+16)
if s==0{goto e
}
a5= *_i32(a,uint32(s)+4)
if a5!=3{goto e
}
a6= *_i32(a,uint32(s)+8)
if a6!=24056016{goto e
}
a7=Fn37239(m,l0,s,l2,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
return a7
t:ah=Q
g=c
goto x
u:t=j+1
V=U
W=S
X=T
C:u=(X+V&255)*9
Y=base.I32_rotl(u+W,int32(7))*5
Z=int32(*_u8(a,uint32(t)))
if Z!=0{t=t+1
V=Z
W=Y
X=u
goto C
}
aa=Y
ab=u
goto v
y:z=l+1
am=al
an=aj
ao=ak
D:A=(ao+am&255)*9
ap=base.I32_rotl(A+an,int32(7))*5
aq=int32(*_u8(a,uint32(z)))
if aq!=0{z=z+1
am=aq
an=ap
ao=A
goto D
}
ar=ap
as=A
goto z
i:aX= *_i32(a,uint32(l0)+80)
aY=Fn15388(m,aX,l2,b)
a=m.M
aZ=m.ExcPending
if aZ==0{d=aY
goto g
}
a:return 0
B:if l1==0{goto f
}
r= *_i32(a,uint32(l1)+16)
if r==0{goto f
}
a0= *_i32(a,uint32(r)+4)
if a0!=3{goto f
}
a1= *_i32(a,uint32(r)+8)
if a1!=24056021{goto f
}
a2=Fn37239(m,l0,r,l2,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
return a2
f:L=Fn15385(m,l2,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if L==0{goto j
}
*_i32(a,uint32(L)+8)=24056021
d=L
goto g
e:a9=Fn15385(m,l2,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
d=a9
goto g
}
func Fn37759(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,n,c,x,f,G,H,I,aI,d,y,J,aJ,o,aK,K int32
var L,aL,i,z,g,N,O,aM,e,A,P,aN,p,aO,Q,R int32
var aP,q,aQ,aR,S,b,T int32
var h,j,U,r,V,W,B,X,Y,Z,s,aa,ab,ac,ad,ae int64
var af,aS,aT,ag,aU,aV,ah,ai,C,aj,ak,al,am,an,k,l int64
var ao,t,ap,aq,D,ar,as,at,u,au,av,aw,ax,ay,az,aW int64
var aX,aA,aY,aZ,aB,aC,E,aD,aE,aF,aG,aH,v,w int64
F=0
h=0
n=m.G0
c=n+ -64
m.G0=c
if l2==F{goto h
}
x= *_i32(a,uint32(l2)+8)
switch x+2{case 0:i=F
k=h
goto c
case 1:goto i
default:}
f=28
if 999999999<uint32(x){b=f
goto a
}
j= *_i64(a,uint32(l2))
if j<0{b=f
goto a
}
G=0
*_i32(a,uint32(c)+60)=G
H=n+ -32
I=n+ -4
aI=m.G0
d=aI-48
m.G0=d
*_i32(a,uint32(I))=G
if j|int64(-9223372036854775807-1)==0{goto d
}
if uint64(j)<2{goto e
}
y=16
J=d+y
aJ=m.G0
o=aJ-y
m.G0=o
aK=m.G0
K=aK-y
m.G0=K
U=3087900671
r=3671234140
j:if 4294967295<uint64(r){goto k
}
B=r
l:X= -4-B*-1266874889709551616
Y=4000000000
Z=base.I64_div_u_s(X,Y)
s=Z
aa=X-Z*Y
m:if 4294967295<uint64(s){goto n
}
ad=s
o:ae=ad+B<<32
*_i64(a,uint32(o))=ae
af=9223372036
*_i64(a,uint32(o)+8)=af
L=16
m.G0=K+L
*_i64(a,uint32(J))=ae
*_i64(a,uint32(J)+8)=af
m.G0=o+L
aS= *_i64(a,uint32(d)+24)
aT= *_i64(a,uint32(d)+16)
if base.B2i32(aS==0)&base.B2i32(uint64(aT)<uint64(j))!=0{goto d
}
e:ag=0
Fn38032(m,d,1000000000,ag,j,ag)
a=m.M
aU= *_i64(a,uint32(d)+8)
*_i64(a,uint32(H)+8)=aU
aV= *_i64(a,uint32(d))
*_i64(a,uint32(H))=aV
m.G0=d+48
aL= *_i32(a,uint32(c)+60)
ah=0
ai= *_i64(a,uint32(c)+40)
C=ah-ai&1
if aL|base.B2i32(C^ai!=ah)!=0{b=f
goto a
}
if C<0{b=f
goto a
}
aj=0
ak= *_i64(a,uint32(c)+32)
al=ak+base.I64_extend_i32_u(x)
am=base.I64_extend_i32_u(base.B2i32(uint64(al)<uint64(ak)))+C
an=aj-am&1
if an^am!=aj{b=f
goto a
}
if an<0{b=f
goto a
}
i=1
k=al
c:z= *_i32(a,uint32(l2)+24)
switch z+2{case 0:q=i
v=k
w=h
goto b
case 1:goto p
default:}
g=28
if 999999999<uint32(z){b=g
goto a
}
l= *_i64(a,uint32(l2)+16)
if l<0{b=g
goto a
}
N=0
*_i32(a,uint32(c)+28)=N
O=n+ -36
aM=m.G0
e=aM-48
m.G0=e
*_i32(a,uint32(O))=N
if l|int64(-9223372036854775807-1)==0{goto f
}
if uint64(l)<2{goto g
}
A=16
P=e+A
aN=m.G0
p=aN-A
m.G0=p
aO=m.G0
Q=aO-A
m.G0=Q
ao=3087900671
t=3671234140
q:if 4294967295<uint64(t){goto r
}
D=t
s:ar= -4-D*-1266874889709551616
as=4000000000
at=base.I64_div_u_s(ar,as)
u=at
au=ar-at*as
t:if 4294967295<uint64(u){goto u
}
ax=u
v:ay=ax+D<<32
*_i64(a,uint32(p))=ay
az=9223372036
*_i64(a,uint32(p)+8)=az
R=16
m.G0=Q+R
*_i64(a,uint32(P))=ay
*_i64(a,uint32(P)+8)=az
m.G0=p+R
aW= *_i64(a,uint32(e)+24)
aX= *_i64(a,uint32(e)+16)
if base.B2i32(aW==0)&base.B2i32(uint64(aX)<uint64(l))!=0{goto f
}
g:aA=0
Fn38032(m,e,1000000000,aA,l,aA)
a=m.M
aY= *_i64(a,uint32(e)+8)
*_i64(a,uint32(c)+8)=aY
aZ= *_i64(a,uint32(e))
*_i64(a,uint32(c))=aZ
m.G0=e+48
aP= *_i32(a,uint32(c)+28)
aB=0
aC= *_i64(a,uint32(c)+8)
E=aB-aC&1
if aP|base.B2i32(E^aC!=aB)!=0{b=g
goto a
}
if E<0{b=g
goto a
}
aD=0
aE= *_i64(a,uint32(c))
aF=aE+base.I64_extend_i32_u(z)
aG=base.I64_extend_i32_u(base.B2i32(uint64(aF)<uint64(aE)))+E
aH=aD-aG&1
if aH^aG!=aD{b=g
goto a
}
if aH<0{b=g
goto a
}
q=i|4
v=k
w=aF
b:aQ=Fn37997(m,l1)
a=m.M
aR=m.Wasi_snapshot_preview1.Path_filestat_set_times(m,l0,int32(1),l1,aQ,v,w,q)
a=m.M
S=aR&65535
if S!=0{b=S
goto a
}
T=0
w:m.G0=c- -64
return T
a: *(*int32)(unsafe.Add(a,_consts[56]))=b
T= -1
goto w
h:q=10
v=h
w=h
goto b
i:i=2
k=h
goto c
d: *_i32(a,uint32(I))=1
goto e
k:V=r-1
W=U+4000000000
if uint64(W)<4294967296{U=W
r=V
goto j
}
B=V
goto l
n:ab=s-1
ac=aa+4000000000
if uint64(ac)<4294967296{s=ab
aa=ac
goto m
}
ad=ab
goto o
p:q=i|8
v=k
w=h
goto b
f: *_i32(a,uint32(O))=1
goto g
r:ap=t-1
aq=ao+4000000000
if uint64(aq)<4294967296{ao=aq
t=ap
goto q
}
D=ap
goto s
u:av=u-1
aw=au+4000000000
if uint64(aw)<4294967296{u=av
au=aw
goto t
}
ax=av
goto v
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
