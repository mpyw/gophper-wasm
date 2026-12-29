//go:build !arm64 && !amd64

package p212
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p211"
"math"
"unsafe"
)
func Fn340(m*base.Module,l0 int32,l1 int32,l2 int32)int64{a:=m.M
var l,n,e,h,C,o,b,D,p,E,c,i,f,g,q,F int32
var G,j,r,s,t,u,d,v,w,x,H,I,J,K,y,k int32
var z,A int32
var L,B int64
l= *_i32(a,uint32(l1))
n=int32(*_u8(a,uint32(l)))
if 245<uint32((n-58)&255){goto b
}
e=l+1
h=n
f:switch h-43{case 0,2:goto b
case 1:goto c
default:}
if h!=0{goto c
}
Fn338(m,l0,519,9146815)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d:B=0
g:return B
b:b=Fn11470(m,1,l2+2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
p=43
*_u8(a,uint32(b))=uint8(p)
E= *_i32(a,uint32(l1))
c=E
i=p
h:f=int32(*_u8(a,uint32(c)))
switch f-43{case 0:z=i
goto e
default:case 2:goto i
}
if uint32((f-58)&255)<=245{goto j
}
s=c
t=f
k:u=t
d=1
l:v=s+d
*_i32(a,uint32(l1))=v
*_u8(a,uint32(d+b))=uint8(u)
w=int32(*_u8(a,uint32(v)))
if 9<uint32((w-48)&255){goto m
}
if uint32(d)<uint32(l2){u=w
d=d+1
goto l
}
m:x=0
*(*int32)(unsafe.Add(a,_consts[0]))=x
L=Fn37979(m,b,x,10)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[0]))
Fn11415(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=68{B=L
goto g
}
Fn338(m,l0,550,8961406)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto d
c: *_i32(a,uint32(l1))=e
o=int32(*_u8(a,uint32(e)))
if uint32((o-58)&255)<246{e=e+1
h=o
goto f
}
goto b
a:return 0
e:A=c+1
*_i32(a,uint32(l1))=A
c=A
i=z
goto h
i:y=43
if i&255==y{goto n
}
k=y
o: *_u8(a,uint32(b))=uint8(k)
z=k
goto e
j:g=c+1
q=f
p:if q==0{goto q
}
*_i32(a,uint32(l1))=g
j=int32(*_u8(a,uint32(g)))
r=g+1
if uint32((j-58)&255)<246{g=r
q=j
goto p
}
s=r-1
t=j
goto k
q:Fn11415(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn338(m,l0,519,9146815)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto d
n:k=45
goto o
}
func Fn707(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,O,b,f,P,c,p,Q,q,r,R,S,s,t,u,d int32
var v,T,w,x,U,V,y,z,A,e,B,W,C,D,X,Y int32
var E,F,G,g,H,Z,aa,ab,I,J,ac,h,i,j,k,l int32
var n,ad int32
var K,ae,L,N int64
o=0
O=m.G0
b=O-16
m.G0=b
*_i64(a,uint32(b)+8)= -1
f= *_i32(a,uint32(l0)+28)
if uint32(f-6)<=4294967292{goto d
}
c=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p!=6{goto e
}
S= *_i32(a,uint32(c))
s=S
f:t=s
u=0
g:d=l0- -64
v=int32(*_u8(a,uint32(l0)+72))
if v!=6{goto h
}
V= *_i32(a,uint32(d))
y=V
i:z=y
A=0
j:e=l0+80
B=int32(*_u8(a,uint32(l0)+88))
if B!=6{goto k
}
Y= *_i32(a,uint32(e))
E=Y
l:F=E
G=0
m:if f==3{goto n
}
g=l0+96
H=4
Z=int32(*_u8(a,uint32(l0)+104))
if Z==H{goto o
}
aa=Fn11526(m,g,b+8,4)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto p
}
ae= *_i64(a,uint32(b)+8)
L=ae
q:if f==5{goto r
}
I=0
s:N=L
J=I
t:Fn708(m,l1,u,t,A,z,G,F,N,J,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
u:m.G0=b+16
return
b:Fn11503(m,n,l,0,k,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto u
d:Fn11502(m,3,5)
a=m.M
P=m.ExcPending
if P==0{j=o
k=0
l=o
n=1
goto b
}
a:return
c:j=h
k=26
l=i
n=9
goto b
e:if p==7{goto v
}
q=1
r=Fn11520(m,c,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if r!=0{s=r
goto f
}
h=c
i=q
goto c
v:Q= *_i32(a,uint32(c))
t=0
u=Q
goto g
h:if v==7{goto w
}
w=2
x=Fn11520(m,d,w)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if x==0{h=d
i=w
goto c
}
y=x
goto i
w:T= *_i32(a,uint32(d))
z=0
A=T
goto j
k:if B==7{goto x
}
C=3
D=Fn11520(m,e,C)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if D==0{h=e
i=C
goto c
}
E=D
goto l
x:W= *_i32(a,uint32(e))
F=0
G=W
goto m
n:N= -1
J=0
goto t
o:K= *_i64(a,uint32(g))
*_i64(a,uint32(b)+8)=K
L=K
goto q
p:j=g
k=0
l=H
n=9
goto b
r:I=l0+112
goto s
}
func Fn821(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,g,b,n,u,o,c,v,w,x,p,q,r,y,z,A int32
var e,B,C,h,D,E,f,F,s,G,H,i,I,J,k,t int32
var K,L,l int32
var d int64
_,_=w,z
j=0
g=m.G0
b=g+ -64
m.G0=b
d=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i32(a,uint32(b)+44)=435
*_i32(a,uint32(b)+40)=436
n=Fn14994(m,g+-56,l3,8,l2,9,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if n==0{goto e
}
k=n
f:if uint32(k-3)<4294967287{goto g
}
t=2-k
h:K= *_i32(a,uint32(t<<2)+uint32(_consts[1]))
*_i32(a,uint32(b))=K
Fn10898(m,0,2,8635152,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
l=j
b:m.G0=b- -64
return l
a:return 0
e:o=base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(l1),float64(1.015)))
c=Fn11474(m,(o+51)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{goto i
}
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
p=o+23
*_i32(a,uint32(c)+16)=p
*_i32(a,uint32(b)+8)=l0
*_i32(a,uint32(b)+12)=l1
q=c+20
*_i32(a,uint32(b)+20)=q
*_i32(a,uint32(b)+24)=p
r=Fn14998(m,g+-56,4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn14995(m,g+-56)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if r==1{goto j
}
Fn11415(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
k=r
goto f
i:w=Fn14995(m,g+-56)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
l=j
goto b
j:e= *_i32(a,uint32(b)+28)
B=int32(*_u8(a,uint32(c)+4))
if B&64!=0{goto c
}
C= *_i32(a,uint32(c))
if C!=1{goto c
}
h=Fn11467(m,c,1,e,24)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+16)=e
E= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=E& -513
i=h
d:I=0
*_u8(a,uint32(e+i)+20)=uint8(I)
l=i
goto b
c:f=Fn11462(m,(e+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
s=e+1
if s!=0{goto k
}
l:G=int32(*_u8(a,uint32(c)+4))
if G&64!=0{i=f
goto d
}
H= *_i32(a,uint32(c))
*_i32(a,uint32(c))=H-1
i=f
goto d
k:base.MemoryCopy(m,f+20,q,s)
goto l
g:t=9
goto h
}
func Fn891(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,b,j,x,e,y,z,g,A,B,C,D,E,F,G,H int32
var I,k,h,l,J,K,c,n,o,p,L,i,q,N,O,P int32
var Q,R,S,T,U,r,V,s,t,W,d,f,X,Y,Z,u int32
var v int64
_=T
w=m.G0
b=w-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
if uint32(j-3)<=4294967293{goto h
}
v=Fn934(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=l0+48
A=int32(*_u8(a,uint32(l0)+56))
switch A-6{case 0:goto d
case 1:goto e
default:}
Fn13646(m,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(l0)+56))
switch C-6{case 0:goto d
case 1:goto e
default:}
t=0
Fn10898(m,t,2,9450796,t)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=1
b:if j==1{goto f
}
f= *_i32(a,uint32(l0)+64)
X= *_i32(a,uint32(f)+24)
if X!=0{goto i
}
Fn13804(m,f+8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if d!=0{goto j
}
u=3
k: *_i32(a,uint32(f)+16)=u
f:if d==0{goto g
}
*_i32(a,uint32(l1)+8)=2
g:m.G0=b+16
return
h:Fn11502(m,1,2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
y=m.ExcPending
if y==0{goto g
}
a:return
e:H=Fn13254(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=H
k=0
h= *_i32(a,uint32(g))
l= *_i32(a,uint32(h)+20)
if l==k{d=k
goto b
}
J= *_i32(a,uint32(h)+8)
K= *_i32(a,uint32(h)+16)
c=K
n=l
l:o=int32(*_u8(a,uint32(c+8)))
switch o{case 0:goto c
default:i=c
q=o
case 10:goto m
}
n:if q&255==6{goto o
}
r=0
Fn10898(m,r,2,9450796,r)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:s=n-1
if s!=0{c=c+(32-J<<2&16)
n=s
goto l
}
d=0
goto b
d:D= *(*int32)(unsafe.Add(a,_consts[2]))
E= *_i32(a,uint32(g))
F=Fn913(m,D,E,v,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=F^1
goto b
m:p= *_i32(a,uint32(c))
L=int32(*_u8(a,uint32(p)+16))
i=p+8
q=L
goto n
o: *_i32(a,uint32(b)+8)=0
N= *(*int32)(unsafe.Add(a,_consts[2]))
O= *_i32(a,uint32(i))
P=Fn913(m,N,O,v,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto c
}
R= *_i32(a,uint32(l1))
S= *_i32(a,uint32(i))
T=Fn13286(m,R,S,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
i:Fn11615(m,f,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto f
j:u=2
goto k
}
func Fn1071(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var Q,h,y,n,c,o,d,p,R,S,q,z,A,B,i,j int32
var T,U,V,C,W,D,e,X,Y,r,Z,f,g,aa,E,ab int32
var F,b,ac,ad,ae,af,s,ag,G,ah,ai,t,k,H,I,aj int32
var u,ak,al,am,an,v,J,ao,ap,K,aq,L,w,x,N,ar int32
var as,l,O,at,au,P int32
_,_,_=ai,ap,at
Q=m.G0
h=Q-16
m.G0=h
y=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if y!=0{goto g
}
B=l1
h:i=B
j=0
c:T=Fn37838(m,j)
a=m.M
U=int32(*_u8(a,uint32(i)))
V=Fn37838(m,U)
a=m.M
C=int32(*_u8(a,uint32(l2)))
switch C-114{case 0,5:goto i
case 1,2,3,4:goto j
default:}
if C==0{goto b
}
j:W=int32(*_u8(a,uint32(l2)+1))
if W!=0{goto b
}
i:if T-V!=0{goto k
}
D=17
l:e=l1+D
X=Fn10881(m,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto b
}
r=Fn15067(m,e,-1,l2,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if l4==0{goto d
}
if r==0{goto d
}
f=Fn37997(m,e)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
E=g+20
if f!=0{goto m
}
n: *_i32(a,uint32(l4))=g
ab=0
*_u8(a,uint32(f+E))=uint8(ab)
o:K=Fn11434(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(K)+4)=0
L=0
w=K
x=r
p: *_i32(a,uint32(w))=x
N=Fn11205(m,10391488,w,0,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if N!=0{P=N
goto q
}
Fn15069(m,x)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
l=L
e:if l==0{goto b
}
O=l
r:at=Fn11207(m,O,3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:P=0
q:m.G0=h+16
return P
g:n=9439327
c=l1
o=16
d=y
s:p=int32(*_u8(a,uint32(c)))
if p==0{i=c
j=d
goto c
}
if o==0{i=c
j=d
goto c
}
if d!=p{goto t
}
u:q=1
z=c+q
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+q
c=z
o=o-q
d=A
goto s
}
B=z
goto h
t:R=Fn37838(m,d)
a=m.M
S=Fn37838(m,p)
a=m.M
if R!=S{i=c
j=d
goto c
}
goto u
k:D=0
goto l
a:return 0
d:if r!=0{goto o
}
F=0
b=Fn11241(m,e,l2,l3|32,l4,F)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if b!=0{goto v
}
if l4==0{goto b
}
w:al=int32(*_u8(a,uint32(l2)))
if al!=119{l=b
goto e
}
am= *_i32(a,uint32(l4))
an=m.G0
v=an-16
m.G0=v
J=Fn14097(m,am+20,v+12,28254700,28254704,1)
a=m.M
if J== -1{goto x
}
ao= *(*int32)(unsafe.Add(a,_consts[4]))
ap=Fn37760(m,J,ao)
a=m.M
y:m.G0=v+16
l=b
goto e
m:base.MemoryCopy(m,E,e,f)
goto n
v:ad=Fn11115(m,b,1,h+12,8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto z
}
k=F
A:if k!=0{goto B
}
H=l4
C:if H!=0{goto w
}
if k==0{O=b
goto r
}
I=Fn11434(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
u= *_i32(a,uint32(b)+104)
*_i32(a,uint32(I)+4)=u
ak= *_i32(a,uint32(u))
*_i32(a,uint32(u))=ak+1
L=b
w=I
x=k
goto p
z:af= *_i32(a,uint32(h)+12)
s=Fn14065(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if s== -1{t=0
goto f
}
G=Fn15068(m,s,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if G!=0{t=G
goto f
}
ai=Fn14042(m,s)
a=m.M
t=0
f:k=t
goto A
B:H=0
goto C
x: *(*int32)(unsafe.Add(a,_consts[0]))=44
goto y
}
func Fn1201(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,c,x,L,g,N,h,b,O,n,i,P,y,Q,o,p int32
var z,A,B,j,C,k,D,R,l,S,d,T,U,q,V,W int32
var X,e,Y,Z,aa,ab,ac,ad,ae,af,r,E,F,s,t,f int32
var ag,ah,G,u,H,v,I,w,ai,aj,J,ak,al int32
var am,an,ao,ap int64
K=m.G0
c=K-16
m.G0=c
x= *_i32(a,uint32(l0)+28)
if uint32(x-3)<=4294967293{goto f
}
h=l0+48
b= *(*int32)(unsafe.Add(a,_consts[5]))
O=int32(*_u8(a,uint32(l0)+56))
if O==8{goto g
}
q=b
h:if q==0{goto i
}
W= *_i32(a,uint32(q)+4)
Fn11503(m,3,1,W+20,0,h)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:m.G0=c+16
return
f:Fn11502(m,1,2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
N=m.ExcPending
if N==0{goto b
}
a:return
j:if x==1{goto d
}
e= *_i32(a,uint32(l0)+64)
Y= *_i32(a,uint32(e)+24)
if Y!=0{goto k
}
Fn13804(m,e+8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(e)+16)=4
an=int64(*_i32(a,uint32(c)+8))
*_i64(a,uint32(e)+8)=an
d:ab=Fn13254(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ab
ao=int64(*_u32(a,uint32(d)))
Fn11550(m,l1,8836281,3,ao)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ap=int64(*_u32(a,uint32(d)+8))
Fn11550(m,l1,8496566,6,ap)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(d)+4)
r=l-52
E=c+12
if E!=0{goto l
}
F=r+24
m:s= *_i32(a,uint32(r))
*_i32(a,uint32(F))=s
if s!=0{goto n
}
t=0
o:if t==0{goto b
}
f=t
p:ag= *_i32(a,uint32(f))
ah= *_i32(a,uint32(ag-504))
if af!=ah{goto q
}
ai= *_i32(a,uint32(f))
aj= *_i32(a,uint32(d)+8)
*_i32(a,uint32(ai-52))=aj
J= *_i32(a,uint32(f))
ak= *_i32(a,uint32(J))
*_i32(a,uint32(J))=ak+1
Fn11557(m,l1,8949013,6,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
g:n= *_i32(a,uint32(h))
if b==0{l=n
goto e
}
i= *_i32(a,uint32(n)+16)
if i==b{l=n
goto e
}
P=int32(*_u8(a,uint32(b)+16))
if P&1!=0{goto r
}
B=i
s:j= *_i32(a,uint32(B)+8)
C=base.B2i32(j==b)
if j==b{k=C
goto c
}
if j!=0{B=j
goto s
}
k=C
c:D=k
t:if D==0{goto u
}
R= *_i32(a,uint32(h))
l=R
e:S= *_i32(a,uint32(l-56))
d=Fn24761(m,S,c+8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if d!=0{goto j
}
*_i32(a,uint32(l1)+8)=2
goto b
u:U= *(*int32)(unsafe.Add(a,_consts[5]))
q=U
goto h
r:y= *_i32(a,uint32(i)+312)
if y==0{goto v
}
Q= *_i32(a,uint32(i)+328)
o=Q
p=y-1
w:z= *_i32(a,uint32(o))
A=base.B2i32(z==b)
if z==b{k=A
goto c
}
if p!=0{o=o+4
p=p-1
goto w
}
k=A
goto c
v:D=0
goto t
i:Fn11503(m,9,1,0,18,h)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
k:am=int64(*_i32(a,uint32(c)+8))
Fn11616(m,e,am)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto d
l:F=E
goto m
n:t=s+8
goto o
q:G=c+12
if G!=0{goto x
}
u=r+24
y:H= *_i32(a,uint32(u))
if H==0{goto z
}
v= *_i32(a,uint32(H))
*_i32(a,uint32(u))=v
if v!=0{goto A
}
I=0
B:w=I
C:if w!=0{f=w
goto p
}
goto b
x:u=G
goto y
z:w=0
goto C
A:I=v+8
goto B
}
func Fn1277(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,I,J,K,r,L,e,N,f,s,O,t,P,Q,R,u int32
var v,k,g,b,S,l,h,T,w,U,n,o,x,y,z,i int32
var A,j,B,V,p,c,C,W,X,q,Y,Z,aa,ab,D,ac int32
var d,ad,ae,af,ag,ah,E,ai,aj,F,ak,al,am,an,ao,G int32
var ap int32
H=m.G0
I=m.G4
if H-I<65536{goto f
}
J=m.G0
m.G0=J-32
K= *_i32(a,uint32(l0)+28)
if K!=2{goto g
}
f=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s!=6{goto h
}
R= *_i32(a,uint32(f))
u=R
i:v=u
k=0
j:g=l0- -64
b= *(*int32)(unsafe.Add(a,_consts[6]))
S=int32(*_u8(a,uint32(l0)+72))
if S==8{goto k
}
q=b
l:if q==0{goto m
}
Z= *_i32(a,uint32(q)+4)
Fn11503(m,3,2,Z+20,0,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b:ap=m.G0
m.G0=ap+32
return
f:base.Wasm_trap_unreachable()
for{}
g:r=2
Fn11502(m,r,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
N=m.ExcPending
if N==0{goto b
}
a:return
h:if s==7{goto n
}
t=Fn11520(m,f,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if t!=0{u=t
goto i
}
Fn11503(m,9,1,0,26,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
n:O= *_i32(a,uint32(f))
v=0
k=O
goto j
o:ab= *_i32(a,uint32(c)+8)
if 3<=uint32(ab-2){goto p
}
if k!=0{goto q
}
al= *_i32(a,uint32(c)+44)
am= *_i32(a,uint32(al)+28)
an=m.T0[am].(func(*base.Module,int32,int32)int32)(m,c,v)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto r
}
G=3
s: *_i32(a,uint32(l1)+8)=G
c:goto b
k:l= *_i32(a,uint32(g))
if b==0{p=l
goto e
}
h= *_i32(a,uint32(l)+16)
if h==b{p=l
goto e
}
T=int32(*_u8(a,uint32(b)+16))
if T&1!=0{goto t
}
z=h
u:i= *_i32(a,uint32(z)+8)
A=base.B2i32(i==b)
if i==b{j=A
goto d
}
if i!=0{z=i
goto u
}
j=A
d:B=j
v:if B==0{goto w
}
V= *_i32(a,uint32(g))
p=V
e:c= *_i32(a,uint32(p-8))
if c!=0{goto o
}
C=0
Fn13876(m,C,9049024,C)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
w:X= *(*int32)(unsafe.Add(a,_consts[6]))
q=X
goto l
t:w= *_i32(a,uint32(h)+312)
if w==0{goto x
}
U= *_i32(a,uint32(h)+328)
n=U
o=w-1
y:x= *_i32(a,uint32(n))
y=base.B2i32(x==b)
if x==b{j=y
goto d
}
if o!=0{n=n+4
o=o-1
goto y
}
j=y
goto d
x:B=0
goto v
m:Fn11503(m,9,2,0,18,g)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
p:D=0
Fn10898(m,D,2,8907307,D)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
q:d=Fn1272(m,k)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if d==0{goto c
}
ae= *_i32(a,uint32(c)+44)
af= *_i32(a,uint32(ae)+28)
ag=m.T0[af].(func(*base.Module,int32,int32)int32)(m,c,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto z
}
E=3
A: *_i32(a,uint32(l1)+8)=E
ai=int32(*_u8(a,uint32(d)+4))
if ai&64!=0{goto c
}
aj= *_i32(a,uint32(d))
F=aj-1
*_i32(a,uint32(d))=F
if F!=0{goto c
}
Fn11415(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
z:E=2
goto A
r:G=2
goto s
}
func Fn1462(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,L,N,b,s,O,P,Q,n,t,R,S,T,U,u,v int32
var V,o,g,h,c,w,x,p,W,y,q,r,z,X,A,i int32
var Y,B,d,Z,aa,C,D,j,E,ab,F,k,G,H,ac,ad int32
var l,e,f,ae,I,J,af,ag int32
K=m.G0
L=m.G4
if K-L<65536{goto k
}
N=m.G0
b=N-48
m.G0=b
s=0
*_i32(a,uint32(b)+44)=s
*_i32(a,uint32(b)+40)=s
O= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=b+40
*_i32(a,uint32(b)+24)=b+32
*_i32(a,uint32(b)+20)=b+44
*_i32(a,uint32(b)+16)=b+36
P=Fn11538(m,O,8635165,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto b
}
n= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(n-16))
if t==0{goto l
}
U= *_i32(a,uint32(b)+44)
u=n-12
v= *_i32(a,uint32(u))
if v!=0{goto m
}
o=0
n:g= *_i32(a,uint32(t))
h= *_i32(a,uint32(b)+32)
c= *_i32(a,uint32(b)+36)
if o!=0{goto o
}
w=c
p:if U!=0{goto q
}
x=w
r:p=Fn15440(m,g,h,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if p!=0{l=p
goto f
}
if o!=0{goto d
}
y=9437078
if c==y{goto s
}
if c==0{goto t
}
q=c
r=y
u:z=int32(*_u8(a,uint32(q)))
X=int32(*_u8(a,uint32(r)))
if z!=X{goto v
}
A=1
if z!=0{q=q+A
r=r+A
goto u
}
i=1
e:if i==0{goto d
}
if g==0{goto c
}
if h!=0{goto w
}
x:B= *_i32(a,uint32(g)+48)
if B==0{goto c
}
d=B
y:Z= *_i32(a,uint32(d)+12)
if Z!=0{goto g
}
aa= *_i32(a,uint32(d)+8)
if aa==0{goto g
}
k=d
h:if k==0{goto d
}
G= *_i32(a,uint32(k)+8)
if G!=0{l=G
goto f
}
d:H= *_i32(a,uint32(u))
if H==0{goto i
}
ac=int32(*_u8(a,uint32(H)+24))
if ac!=2{goto i
}
*_i32(a,uint32(l1)+8)=1
b:m.G0=b+48
return
k:base.Wasm_trap_unreachable()
for{}
a:return
l:R= *_i32(a,uint32(n)+16)
S= *_i32(a,uint32(R)+4)
*_i32(a,uint32(b))=S
Fn13876(m,0,9202913,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
m:V=int32(*_u8(a,uint32(v)+24))
o=base.B2i32(V==2)
goto n
o:w=0
goto p
q:x=c
goto r
f:e=Fn37997(m,l)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
I=f+20
if e!=0{goto z
}
A: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
J=0
*_u8(a,uint32(e+I))=uint8(J)
if p==J{goto b
}
af= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[af].(func(*base.Module,int32))(m,l)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
s:i=1
goto e
t:i=0
goto e
v:i=0
goto e
c:k=0
goto h
B:D= *_i32(a,uint32(g)+48)
if D==0{goto c
}
j=D
C:E= *_i32(a,uint32(j)+12)
if E==0{goto j
}
ab=Fn15581(m,h,E)
a=m.M
if ab==0{goto j
}
k=j
goto h
w:Y=int32(*_u8(a,uint32(h)))
if Y!=0{goto B
}
goto x
g:C= *_i32(a,uint32(d))
if C!=0{d=C
goto y
}
goto c
j:F= *_i32(a,uint32(j))
if F!=0{j=F
goto C
}
goto c
i: *_i32(a,uint32(l1)+8)=6
ad= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(l1))=ad
goto b
z:base.MemoryCopy(m,I,l,e)
goto A
}
func Fn1561(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,C,X,b,Y,t,j,f,u,D,Z,aa,E,ab,g,F int32
var v,G,w,x,H,ac,I,h,ad,k,ae,af,d,ag,i,e int32
var J,ah,ai,K,aj,L,ak,N,O,l,al,P,y,n,am,an int32
var o,ao,c,ap,aq,ar,as,at,au,av,aw,ax,ay,az,Q,R int32
var aA,z,aB,aC,aD,aE,S,aF,aG,p,aH,aI,T,aJ,A,q int32
var U,aK,V,aL,aM,aN,aO,W int32
var r,aP,aQ,B int64
_=aF
s=0
if l0==s{b=s
goto f
}
C= *_i32(a,uint32(l0))
if C==0{b=s
goto f
}
X= *_i32(a,uint32(C))
b=X
f:if b==0{goto l
}
t= *(*int32)(unsafe.Add(a,_consts[9]))
j=0
f= *_i32(a,uint32(b)+36)
if f==j{g=j
goto b
}
u= *_i32(a,uint32(f)+16)
if t==u{goto m
}
if u&1!=0{goto n
}
D=u
o:if D!=0{g=j
goto b
}
Z= *_i32(a,uint32(f)+8)
aa=Fn15581(m,Z,t)
a=m.M
if aa==0{g=j
goto b
}
E=1
ab= *_i32(a,uint32(f)+16)
if ab!=0{g=E
goto b
}
*_i32(a,uint32(f)+16)=t
g=E
b:F=g
p:if F!=0{goto q
}
aI= *_i32(a,uint32(l1))
T=Fn1560(m,l0,b,aI,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if T!=0{A=T
q=b
goto c
}
return-1
l:Fn1428(m,11,1)
a=m.M
Y=m.ExcPending
if Y==0{return-1
}
a:return 0
g:return W
c:U= *_i32(a,uint32(l0)+4)
aK= *_i32(a,uint32(U)+8)
V=aK+1
if V!=0{goto r
}
s:Fn1784(m,q)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0)+4)
aN=Fn1717(m,aM,A,q,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
W=aN-1
goto g
m:F=1
goto p
n:D=0
goto o
q:v= *_i32(a,uint32(b)+8)
G=8894421
if v==G{goto t
}
if v==0{goto u
}
w=v
x=G
v:H=int32(*_u8(a,uint32(w)))
ac=int32(*_u8(a,uint32(x)))
if H!=ac{goto w
}
I=1
if H!=0{w=w+I
x=x+I
goto v
}
h=1
d:ad= *_i32(a,uint32(l1))
k=Fn1560(m,l0,b,ad,base.B2i32(h!=0))
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if k==0{W= -1
goto g
}
if h==0{A=k
q=b
goto c
}
af= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(af)+12)
ag=m.G0
i=ag-16
m.G0=i
e= *_i32(a,uint32(d)+72)
if e==0{goto h
}
r=base.I64_rotl(base.I64_extend_i32_u(b),int64(60))
J=0
ah=int32(*_u8(a,uint32(e)+8))
if ah&4!=0{goto x
}
L= *_i32(a,uint32(e)+16)
ak= *_i32(a,uint32(e)+12)
N= *_i32(a,uint32(L+(ak|base.I32_wrap_i64(r))<<2))
if N== -1{y=J
goto e
}
O=N
y:l=O+L
aQ= *_i64(a,uint32(l)+16)
if aQ!=r{goto i
}
al= *_i32(a,uint32(l)+24)
if al!=0{goto i
}
n=l
j:if n==0{goto h
}
am= *_i32(a,uint32(n))
p=am
k:m.G0=i+16
if p!=0{A=k
q=p
goto c
}
Fn15359(m,k)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
return-1
t:h=1
goto d
u:h=0
goto d
w:h=0
goto d
h:an= *_i32(a,uint32(b)+32)
o=Fn15381(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if o==0{goto z
}
*_i32(a,uint32(o)+20)=b
c=Fn11413(m,24)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
B=0
*_i64(a,uint32(c)+16)=B
*_i64(a,uint32(c)+8)=B
*_i64(a,uint32(c))=B
aq= *_i32(a,uint32(b)+36)
ar= *_i32(a,uint32(aq)+12)
as=Fn15578(m,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(c)+12)=as
au= *_i32(a,uint32(b)+36)
av= *_i32(a,uint32(au)+8)
aw=Fn15578(m,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(c)+16)=d|1
*_i32(a,uint32(c)+4)=18
*_i32(a,uint32(c)+8)=aw
*_i32(a,uint32(b)+36)=c
ay= *_i32(a,uint32(b)+32)
Fn414(m,ay,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Q= *_i32(a,uint32(d)+72)
if Q==0{goto A
}
S=Q
B: *_i32(a,uint32(i)+8)=13
*_i32(a,uint32(i))=o
aF=Fn13300(m,S,base.I64_rotl(base.I64_extend_i32_u(b),int64(60)),i)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
p=o
goto k
e:n=y
goto j
x:aP=int64(*_u32(a,uint32(e)+20))
if uint64(r)<uint64(aP){goto C
}
D:n=0
goto j
C:ai= *_i32(a,uint32(e)+16)
K=ai+base.I32_wrap_i64(r)<<4
aj=int32(*_u8(a,uint32(K)+8))
if aj!=0{y=K
goto e
}
goto D
E:y=J
goto e
i:P= *_i32(a,uint32(l)+12)
if P!= -1{O=P
goto y
}
goto E
z:p=0
goto k
A:R=Fn11440(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(d)+72)=R
z=0
Fn13253(m,R,z,z,z)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(d)+72)
Fn13265(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(d)+72)
S=aE
goto B
r: *_i32(a,uint32(U)+8)=V
goto s
}
func Fn1772(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int64)int32{a:=m.M
var c,au,av,Q,aw,ax,u,R,ay,S,az,g,h,b,aA,v int32
var w,x,T,aB,U,i,aC,aD,y,q,j,z,V,aE,aF,W int32
var aG,k,X,d,e,Y,r,A,Z,aa,B,f,C,l,ab,D int32
var ac,ad,s,t,ae,af,aH,ag,ah,aI,E,F,G,ai,aJ,aj int32
var n,H,I,ak,aK,al,o,J,aL,K,L,N,am,aM,an,p int32
var aN,ao,O,ap,P,aq,aO,ar,as int32
var aP,at,aQ int64
c=0
if l1==c{goto b
}
au=int32(*_u8(a,uint32(l3)))
if au==42{goto p
}
Q=c
q:if l2!=0{goto r
}
u=1
R= *_i32(a,uint32(l0))
if R==0{g=c
h=u
goto c
}
ay= *_i32(a,uint32(R)+8)
S= *_i32(a,uint32(ay)+4)
if S==0{g=c
h=u
goto c
}
az=int32(*_u8(a,uint32(S)+24))
g=base.B2i32(az==2)
h=u
c:aP= *_i64(a,uint32(l5))
if l6<aP{goto b
}
b=l1
s:aA= *_i32(a,uint32(b)+4)
if aA!=1{goto k
}
if Q!=0{goto d
}
if g==0{goto t
}
aC= *_i32(a,uint32(b)+32)
aD= *_i32(a,uint32(aC)+4)
if aD==13{goto u
}
v:d=l3
w:e= *_i32(a,uint32(b)+8)
Y= *_i32(a,uint32(b)+36)
if Y==0{goto l
}
r= *_i32(a,uint32(Y)+12)
if r==0{goto l
}
A=Fn37997(m,r)
a=m.M
if A==0{goto x
}
Z=int32(*_u8(a,uint32(d)))
if Z==0{goto y
}
aa=1
B=d+aa
f=r
C=A-aa
l=Z
z:ab=int32(*_u8(a,uint32(f)))
if l!=ab{s=f
t=l
goto j
}
if ab==0{s=f
t=l
goto j
}
if C==0{s=f
t=l
goto j
}
D=1
ac=f+D
ad=int32(*_u8(a,uint32(B)))
if ad!=0{B=B+D
f=ac
C=C-D
l=ad
goto z
}
s=ac
t=0
j:ae=s
af=t
A:aH=int32(*_u8(a,uint32(ae)))
ag=af-aH
B:if ag!=0{goto a
}
ah=d+A
aI=int32(*_u8(a,uint32(ah)))
if aI!=58{goto a
}
E=ah+1
if E==e{goto C
}
if E==0{goto D
}
if e==0{goto E
}
F=E
G=e
F:ai=int32(*_u8(a,uint32(F)))
aJ=int32(*_u8(a,uint32(G)))
if ai!=aJ{goto G
}
aj=1
if ai!=0{F=F+aj
G=G+aj
goto F
}
n=1
e:if n!=0{goto d
}
a:aN= *_i32(a,uint32(b)+4)
if aN!=1{goto k
}
ao= *_i32(a,uint32(b)+12)
if ao!=0{ar=ao
goto m
}
k:O=b
H:ap= *_i32(a,uint32(O)+24)
if ap!=0{ar=ap
goto m
}
P= *_i32(a,uint32(O)+20)
if P==l0{goto b
}
if P!=0{O=P
goto H
}
aq=0
Fn13876(m,aq,9479599,aq)
a=m.M
aO=m.ExcPending
if aO!=0{goto I
}
return 0
n:return as
b:as=0
goto n
p:av=int32(*_u8(a,uint32(l3)+1))
Q=base.B2i32(av==0)
goto q
r:aw=int32(*_u8(a,uint32(l2)))
if aw==42{ax=int32(*_u8(a,uint32(l2)+1))
g=c
h=base.B2i32(ax==0)
goto c
}
g=c
h=c
goto c
m:aQ= *_i64(a,uint32(l5))
if aQ<=l6{b=ar
goto s
}
goto b
d:if h!=0{goto o
}
J= *_i32(a,uint32(b)+36)
aL=int32(*_u8(a,uint32(l2)))
if aL==0{goto J
}
if J==0{goto a
}
K:K= *_i32(a,uint32(J)+8)
if K==l2{goto L
}
if K==0{goto M
}
if l2==0{goto N
}
L=K
N=l2
O:am=int32(*_u8(a,uint32(L)))
aM=int32(*_u8(a,uint32(N)))
if am!=aM{goto P
}
an=1
if am!=0{L=L+an
N=N+an
goto O
}
p=1
f:if p==0{goto a
}
o:at= *_i64(a,uint32(l5))
if at==l6{as=b
goto n
}
*_i64(a,uint32(l5))=at+1
goto a
t:v= *_i32(a,uint32(b)+8)
if v==l3{goto Q
}
if v==0{goto R
}
if l3==0{goto S
}
w=v
x=l3
T:T=int32(*_u8(a,uint32(w)))
aB=int32(*_u8(a,uint32(x)))
if T!=aB{goto U
}
U=1
if T!=0{w=w+U
x=x+U
goto T
}
i=1
g:if i!=0{goto d
}
goto a
Q:i=1
goto g
R:i=0
goto g
S:i=0
goto g
U:i=0
goto g
u:y= *(*int32)(unsafe.Add(a,_consts[9]))
q=0
j= *_i32(a,uint32(b)+36)
if j==q{k=q
goto h
}
z= *_i32(a,uint32(j)+16)
if y==z{goto V
}
if z&1!=0{goto W
}
V=z
X:if V!=0{k=q
goto h
}
aE= *_i32(a,uint32(j)+8)
aF=Fn15581(m,aE,y)
a=m.M
if aF==0{k=q
goto h
}
W=1
aG= *_i32(a,uint32(j)+16)
if aG!=0{k=W
goto h
}
*_i32(a,uint32(j)+16)=y
k=W
h:X=k
Y:if X!=0{d=l4+20
goto w
}
goto v
V:X=1
goto Y
W:V=0
goto X
l:if e==d{goto Z
}
if e==0{goto aa
}
if d==0{goto ab
}
H=e
I=d
ac:ak=int32(*_u8(a,uint32(H)))
aK=int32(*_u8(a,uint32(I)))
if ak!=aK{goto ad
}
al=1
if ak!=0{H=H+al
I=I+al
goto ac
}
o=1
i:if o==0{goto a
}
goto d
x:ag=0
goto B
y:ae=r
af=0
goto A
C:n=1
goto e
D:n=0
goto e
E:n=0
goto e
G:n=0
goto e
Z:o=1
goto i
aa:o=0
goto i
ab:o=0
goto i
ad:o=0
goto i
J:if J!=0{goto K
}
goto o
L:p=1
goto f
M:p=0
goto f
N:p=0
goto f
P:p=0
goto f
I:return 0
}
func Fn1824(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,W,d,l,x,X,e,Y,y,z,Z,A,f,aa,ab,b int32
var B,C,ac,n,D,E,F,ad,o,p,q,G,H,I,J,ae int32
var K,g,h,af,ag,L,ah,ai,N,aj,O,ak,al,c,am,r int32
var an,P,s,Q,i,j,R,ao,ap,S,t,T,u,k,aq,ar int32
var as,U,at,au,av int32
var V,aw,ax,v,ay int64
_,_=at,aw
w=0
W=m.G0
d=W-16
m.G0=d
l= *_i32(a,uint32(l0)+28)
if uint32(l-3)<=4294967293{goto i
}
e=l0+48
Y=int32(*_u8(a,uint32(l0)+56))
if Y!=6{goto j
}
A= *_i32(a,uint32(e))
if A!=0{f=A
goto e
}
b=0
k:B=1
if l==B{g=l
h=B
goto c
}
C=3
ac=int32(*_u8(a,uint32(l0)+72))
n=(ac-1)&255
if uint32(n)<uint32(C){goto l
}
D=2
E=l0- -64
F=Fn11523(m,E,D)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if F!=2{goto m
}
o=E
p=C
q=D
f:G=9
H=o
I=p
J=q
n:Fn11503(m,G,J,0,I,H)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:m.G0=d+16
return
c:af= *_i32(a,uint32(b)+16)
if af==0{goto o
}
L=b+20
ah= *(*int32)(unsafe.Add(a,_consts[10]))
ai=Fn37992(m,L,ah)
a=m.M
N=ai+L
aj=int32(*_u8(a,uint32(N)))
if aj!=0{goto p
}
O=0
q:if O!=0{goto r
}
al= *_i32(a,uint32(l0)+16)
c=al-80
Fn1813(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
V= *_i64(a,uint32(b)+8)
if V==0{goto s
}
v=V
t:r= *_i32(a,uint32(c)+16)
an= *_i32(a,uint32(c)+12)
P= *_i32(a,uint32(r+(an|base.I32_wrap_i64(v))<<2))
if P== -1{goto u
}
s=P+r
Q= *_i32(a,uint32(s)+24)
if Q==b{u=s
goto g
}
i=s
j=Q
v:ay= *_i64(a,uint32(i)+16)
if ay!=v{goto d
}
if j==0{goto d
}
R= *_i32(a,uint32(j)+16)
ao= *_i32(a,uint32(b)+16)
if R!=ao{goto d
}
ap=Fn37983(m,j+20,b+20,R)
a=m.M
if ap==0{u=i
goto g
}
d:S= *_i32(a,uint32(i)+12)
if S== -1{goto w
}
t=S+r
T= *_i32(a,uint32(t)+24)
if T!=b{i=t
j=T
goto v
}
u=t
g:k=u
h:if k!=0{goto x
}
if(h|g)&1!=0{goto y
}
*_i32(a,uint32(l1)+8)=2
goto b
m:K=0
g=base.B2i32(F!=K)
h=K
goto c
l:g=base.B2i32(n==2)
h=base.B2i32(n==0)
goto c
i:x=1
Fn11502(m,x,2)
a=m.M
X=m.ExcPending
if X==0{G=x
H=w
I=0
J=w
goto n
}
a:return
e:aa= *_i32(a,uint32(f)+16)
ab=Fn37997(m,f+20)
a=m.M
if aa==ab{b=f
goto k
}
o=e
p=16
q=1
goto f
j:y=1
z=Fn11520(m,e,y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if z!=0{f=z
goto e
}
o=e
p=16
q=y
goto f
o:Fn1427(m,12,8763780,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
p:O=N
goto q
r:Fn1427(m,5,8993907,1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
s:aw=Fn13772(m,b)
a=m.M
ax= *_i64(a,uint32(b)+8)
v=ax
goto t
u:k=0
goto h
w:k=0
goto h
x:if g&(h^1)!=0{*_i32(a,uint32(l1)+8)=3
goto b
}
Fn13308(m,c,k)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn1822(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
y: *_i32(a,uint32(d))=b
as= *_i32(a,uint32(b)+4)
if as&64!=0{goto z
}
U=262
A: *_i32(a,uint32(d)+8)=U
at=Fn13284(m,c,b,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn1822(m,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
z:U=6
goto A
}
func Fn1885(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,n,C,o,D,d,E,e,F,p,q,G,r,f,H int32
var I,c,g,J,s,t,K,u,h,L,N,v,w,O,P,i int32
var x,y,Q,R,S,T,U,V,W,X,z,A,j,k,l,Y int32
var Z,aa,ab int64
B=m.G0
b=B-80
m.G0=b
n= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=0
if C!=3{goto h
}
e=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F!=6{goto i
}
r= *_i32(a,uint32(e))
if r!=0{f=r
goto d
}
c=0
j:g=l0- -64
J=int32(*_u8(a,uint32(l0)+72))
if J!=6{goto k
}
u= *_i32(a,uint32(g))
if u!=0{h=u
goto e
}
v=0
l:w=l0+80
O=Fn11608(m,w,b+32,b+12,b+8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto m
}
R= *_i32(a,uint32(c)+16)
if R!=20{goto f
}
Z= *_i64(a,uint32(c)+20)
aa= *_i64(a,uint32(c+28))
ab=int64(*_u32(a,uint32(c+36)))
if Z^8083731784194618472|(aa^8660268587445809256)|(ab^1752457584)!=0{goto f
}
Fn11603(m,b+12)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn11511(m,1,9239484,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=b+80
return
h:o=3
Fn11502(m,o,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
E=m.ExcPending
if E==0{goto b
}
a:return
c:Fn11503(m,l,k,0,16,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
g:j=z
k=A
l=9
goto c
d:H= *_i32(a,uint32(f)+16)
I=Fn37997(m,f+20)
a=m.M
if H==I{c=f
goto j
}
j=e
k=1
l=9
goto c
i:p=1
q=Fn11520(m,e,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if q!=0{f=q
goto d
}
z=e
A=p
goto g
e:L= *_i32(a,uint32(h)+16)
N=Fn37997(m,h+20)
a=m.M
if L==N{v=h
goto l
}
j=g
k=2
l=9
goto c
k:s=2
t=Fn11520(m,g,s)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if t==0{z=g
A=s
goto g
}
h=t
goto e
m:i= *_i32(a,uint32(b)+8)
if i!=0{goto n
}
x=9
o:if i!=0{goto p
}
y=12
q:Fn11503(m,x,3,i,y,w)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
n:x=2
goto o
p:y=0
goto q
f:U= *_i32(a,uint32(n-16))
V=Fn1862(m,n-40,U,c,v,b+12,1237)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto b
}
Fn11603(m,b+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
goto b
}
func Fn1939(m*base.Module,l0 int32)int32{a:=m.M
var d,D,E,f,F,G,l,H,n,I,g,J,K,o,L,e int32
var b,c,p,N,q,O,h,r,P,s,i,t,Q,u,v,R int32
var w,S,x,T,y,U,V,z,A,B,W,X,j,k,C int32
d=Fn11470(m,1,28)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+16)
f=Fn11470(m,E,32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(d))=f
G= *_i32(a,uint32(l0)+16)
l=Fn11462(m,G<<2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(d)+4)=l
n= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(d)+16)=n
I= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(d)+12)=I
g= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(d)+8)=g
J= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(d)+20)=J
K= *_i32(a,uint32(l0))
o=n<<2
if o!=0{goto c
}
d:if g!=0{goto e
}
f:return d
a:return 0
c:L= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,l,L,o)
goto d
e:e=0
g:b=e+f
c=e+K
p=c+8
N=int32(*_u8(a,uint32(p)))
if N!=0{goto h
}
y=b+24
U=int32(*_u8(a,uint32(y)))
if U!=0{goto i
}
j:z= -1
A=28
B=b+8
W=int32(*_u8(a,uint32(B)))
if W==0{j=z
k=A
goto b
}
Fn13803(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(B))=0
j=z
k=A
b: *_i32(a,uint32(f+(k+e)))=j
C=e+32
if g<<5!=C{e=C
goto g
}
goto f
h:q=4
O= *_i32(a,uint32(c+q))
h= *_i32(a,uint32(c))
r= *_i32(a,uint32(p))
*_i32(a,uint32(b+8))=r
*_i32(a,uint32(b+q))=O
*_i32(a,uint32(b))=h
if r&65280!=0{goto k
}
l:s=16
i= *_i32(a,uint32(c+s))
t=20
Q= *_i32(a,uint32(c+t))
u=24
v= *_i32(a,uint32(c+u))
*_i32(a,uint32(b+u))=v
*_i32(a,uint32(b+t))=Q
*_i32(a,uint32(b+s))=i
if v&65280!=0{goto m
}
n:w=28
S= *_i32(a,uint32(c+w))
*_i32(a,uint32(b+w))=S
x=12
T= *_i32(a,uint32(c+x))
j=T
k=x
goto b
k:P= *_i32(a,uint32(h))
*_i32(a,uint32(h))=P+1
goto l
m:R= *_i32(a,uint32(i))
*_i32(a,uint32(i))=R+1
goto n
i:Fn13803(m,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(y))=0
goto j
}
func Fn2267(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,e,f,h,u,b,v,T,p,d,w,x,y,g,i,z int32
var j,A,U,V,B,k,C,D,q,E,F,G,H,I,J,K int32
var L,N,O,P,r,l,n,Q,s,t,R,S,c int32
o=0
if l2!=0{goto e
}
f:if l1==0{goto g
}
e=o
f=o
h=o
h:u=int32(*_i8(a,uint32(l0+e)))
b=u&255
if 0<=u{goto i
}
d= -1
if b&64==0{c=d
goto a
}
w=int32(*_u8(a,uint32(b)+uint32(_consts[11])))
if w==241{c=d
goto a
}
x=b&32
if x==0{goto j
}
if b&16==0{goto k
}
if b&8==0{goto l
}
y=4
if b&y==0{g=y
i=3
goto b
}
if b&2!=0{c=d
goto a
}
g=5
i=1
b:z=e+1
if uint32(l1)<=uint32(z){s=f
t=h
goto c
}
j=int32(*_u8(a,uint32(l0+z)))
A=int32(uint32(w)>>3)&30
U=int32(*_u8(a,uint32(A)+uint32(_consts[12])))
if uint32(j)<uint32(U){c=d
goto a
}
V=int32(*_u8(a,uint32(A)+uint32(_consts[13])))
if uint32(V)<uint32(j){c=d
goto a
}
if 0<=base.I32_extend8_s(j){c=d
goto a
}
if j&64!=0{c=d
goto a
}
B=j&63|b&i<<6
if x!=0{goto m
}
H=B
n:I=e+g
J=1
if l2==0{r=I
l=f
n=J
goto d
}
K=H
L=I
N=f
O=J
o:P= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=P+1
*_i32(a,uint32(l2+P<<2))=K
r=L
l=N
n=O
d:Q=r+1
if uint32(Q)<uint32(l1){e=Q
f=l
h=n
goto h
}
s=l
t=n
c:if t!=0{goto p
}
R=1
q:if s!=0{goto r
}
S=R
s:c=S
a:return c
e: *_i32(a,uint32(l3))=0
goto f
g:return 1
i:v=1
T=int32(*_u8(a,uint32(b)+uint32(_consts[14])))
if T!=v{goto t
}
p=f
u:if l2!=0{K=b
L=e
N=p
O=h
goto o
}
r=e
l=p
n=h
goto d
t:p=v
goto u
j:g=1
i=31
goto b
k:g=2
i=15
goto b
l:g=3
i=7
goto b
m:k=e+2
C=B
D=g-1
v:if uint32(l1)<=uint32(k){s=f
t=h
goto c
}
q=int32(*_i8(a,uint32(l0+k)))
if 0<=q{c=d
goto a
}
if q&64!=0{c=d
goto a
}
E=q&63|C<<6
F=1
G=D-F
if G!=0{k=k+F
C=E
D=G
goto v
}
H=E
goto n
p:R=2
goto q
r:S=0
goto s
}
func Fn2288(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,v,K,L,N,O,b,P,w,x,Q,R,y,S,T,U int32
var V,c,W,X,Y,d,Z,f,g,z,l,aa,n,A,o,p int32
var ab,B,ac,C,e,q,ad,ae,D,h,af,i,j,E,F,G int32
var ag,k,ah,r,ai,H,aj,s,I,ak,al,am,an,ao,ap,t int32
var aq,u int32
_=K
if l0==0{goto e
}
J=m.G0
v=J-16
m.G0=v
K=Fn2276(m,l0,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if N==0{goto f
}
g:U= *_i32(a,uint32(l0))
Fn2243(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=Fn11470(m,1,20)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l0))=c
*_i32(a,uint32(c)+12)=c
*_i32(a,uint32(c)+16)=c
X= *_i32(a,uint32(l0)+4)
Fn2243(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=Fn11470(m,1,20)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(d)+12)=d
*_i32(a,uint32(d)+16)=d
if l1!=0{D=l1
goto c
}
f=9322547
g=0
Fn37763(m)
a=m.M
z=Fn37989(m,f,61)
a=m.M
if f==z{goto h
}
l=z-f
aa=int32(*_u8(a,uint32(l)+uint32(_consts[16])))
if aa!=0{e=g
goto b
}
n= *(*int32)(unsafe.Add(a,_consts[17]))
if n==0{e=g
goto b
}
A= *_i32(a,uint32(n))
if A==0{e=g
goto b
}
o=A
p=n+4
i:ab=Fn38000(m,f,o,l)
a=m.M
if ab==0{goto j
}
k:C= *_i32(a,uint32(p))
if C!=0{o=C
p=p+4
goto i
}
e=g
b:q=e
l:if q!=0{D=q
goto c
}
ad=Fn2245(m,l0,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
u=ad
d:m.G0=v+16
return u
e:return-1
a:return 0
f:O=1
*(*uint8)(unsafe.Add(a,_consts[15]))=uint8(O)
b=21232112
m:P= *_i32(a,uint32(b+20))
w=2
x=P<<(uint(w)%32)
Q= *_i32(a,uint32(b+24))
*_i32(a,uint32(x)+uint32(_consts[18]))=Q
*_i32(a,uint32(x)+uint32(_consts[19]))=b
R= *_i32(a,uint32(b+48))
y=R<<(uint(w)%32)
S= *_i32(a,uint32(b+52))
*_i32(a,uint32(y)+uint32(_consts[18]))=S
*_i32(a,uint32(y)+uint32(_consts[19]))=b+28
T= *_i32(a,uint32(b+72))
if T!=0{b=b+56
goto m
}
goto g
c:h=Fn11471(m,D)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if h!=0{goto n
}
Fn11415(m,h)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
o:am= *_i32(a,uint32(l0))
Fn2243(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l0))=0
ao= *_i32(a,uint32(l0)+4)
Fn2243(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
t=0
*_i32(a,uint32(l0)+4)=t
Fn2270(m,l0,t,9600166,t)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
u= -1
goto d
h:q=0
goto l
p:e=B+1
goto b
j:B=o+l
ac=int32(*_u8(a,uint32(B)))
if ac==61{goto p
}
goto k
n:i=h
j= -1
q:E=0
F=58
G=Fn37989(m,i,F)
a=m.M
ag=int32(*_u8(a,uint32(G)))
if ag==F{goto r
}
k=E
s:if k!=0{goto t
}
r=E
u:ai=int32(*_u8(a,uint32(i)))
if ai!=0{goto v
}
I=j
w:Fn11415(m,h)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if I== -1{goto o
}
u=0
goto d
r:k=G
goto s
t:ah=0
*_u8(a,uint32(k))=uint8(ah)
r=k+1
goto u
v:H=Fn2245(m,l0,i)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if H<j{goto x
}
s=H
y:if r!=0{i=r
j=s
goto q
}
I=s
goto w
x:s=j
goto y
}
func Fn2405(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b,G,H,I,J,K,L,g,N,O,P,f,Q,k,l int32
var R,n,o,S,T,U,p,c,V,W,X,h,q,r,s,Y int32
var t,u,Z,aa,ab,v,d,ac,w,i,x,y,z,ad,A,B int32
var ae,af,ag,C,e,ah,D,ai int32
var E,j int64
_=O
F=m.G0
b=F-96
m.G0=b
G= *_i32(a,uint32(l0)+28)
H= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(b)+68)=H
*_i32(a,uint32(b)+64)=b+92
*_i32(a,uint32(b)+72)=b+80
*_i32(a,uint32(b)+76)=b+88
I=Fn11538(m,G,8391713,b- -64)
a=m.M
J=m.ExcPending
if J!=0{goto e
}
if I== -1{goto d
}
K= *_i32(a,uint32(b)+92)
L= *_i32(a,uint32(K))
g= *_i32(a,uint32(L-8))
if g==0{goto f
}
E= *_i64(a,uint32(b)+80)
if uint64(E)<=2{goto g
}
Fn11511(m,2,9207957,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto e
}
d:m.G0=b+96
return
e:return
f:N= *(*int32)(unsafe.Add(a,_consts[21]))
O=Fn11970(m,N,9048492,0)
a=m.M
P=m.ExcPending
if P!=0{goto e
}
goto d
g:switch base.I32_wrap_i64(E)-1{case 0:goto h
case 1:goto i
default:}
f= *_i32(a,uint32(b)+88)
Q=int32(*_u8(a,uint32(f)+8))
if Q!=4{goto j
}
j= *_i64(a,uint32(f))
if j<=0{goto k
}
if 18446744073709<=uint64(j){goto l
}
*_i64(a,uint32(g)+uint32(_consts[22]))=j
*_i32(a,uint32(l1)+8)=3
goto d
i:i= *_i32(a,uint32(b)+88)
x=int32(*_u8(a,uint32(i)+8))
if x&254!=2{goto m
}
D=3
*_i32(a,uint32(g)+uint32(_consts[23]))=base.B2i32(x==D)
*_i32(a,uint32(l1)+8)=D
goto d
h:h= *_i32(a,uint32(b)+88)
q=int32(*_u8(a,uint32(h)+8))
if q&254!=2{goto n
}
w=3
*_i32(a,uint32(g)+uint32(_consts[24]))=base.B2i32(q==w)
*_i32(a,uint32(l1)+8)=w
goto d
j:k=int32(*_u8(a,uint32(f)+8))
if k==10{goto o
}
n=f
o=k
p:switch o&255-2{case 0:goto q
case 1:goto r
case 2:goto s
case 3:goto t
case 4:goto u
case 5:goto v
case 6:goto w
case 7:goto x
case 8,9,13,15:goto y
case 10:goto z
case 11:goto A
case 12:goto B
case 14:goto C
case 16:goto D
case 17:goto E
default:p=8793884
}
F:c=p
a: *_i32(a,uint32(b)+16)=c
Fn11510(m,3,8755060,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto e
}
goto d
D:p=8787396
goto F
r:c=8879606
goto a
q:c=8905609
goto a
y:base.Wasm_trap_unreachable()
for{}
E:c=8524527
goto a
C:c=9023364
goto a
B:c=9017202
goto a
v:c=8423666
goto a
A:c=8952703
goto a
z:c=8952984
goto a
x:c=8987399
goto a
u:c=8850815
goto a
t:c=8524692
goto a
s:c=8482294
goto a
w:S= *_i32(a,uint32(n))
T= *_i32(a,uint32(S)+16)
U= *_i32(a,uint32(T)+4)
c=U+20
goto a
o:l= *_i32(a,uint32(f))
R=int32(*_u8(a,uint32(l)+16))
n=l+8
o=R
goto p
k:Fn11511(m,3,8714574,0)
a=m.M
W=m.ExcPending
if W!=0{goto e
}
goto d
l: *_i64(a,uint32(b))=18446744073709
Fn11511(m,3,8714520,b)
a=m.M
X=m.ExcPending
if X!=0{goto e
}
goto d
n:r=int32(*_u8(a,uint32(h)+8))
if r==10{goto G
}
t=h
u=r
H:switch u&255-2{case 0:goto I
case 1:goto J
case 2:goto K
case 3:goto L
case 4:goto M
case 5:goto N
case 6:goto O
case 7:goto P
case 8,9,13,15:goto Q
case 10:goto R
case 11:goto S
case 12:goto T
case 14:goto U
case 16:goto V
case 17:goto W
default:v=8793884
}
X:d=v
b: *_i32(a,uint32(b)+32)=d
Fn11510(m,3,8755001,b+32)
a=m.M
ac=m.ExcPending
if ac!=0{goto e
}
goto d
V:v=8787396
goto X
J:d=8879606
goto b
I:d=8905609
goto b
Q:base.Wasm_trap_unreachable()
for{}
W:d=8524527
goto b
U:d=9023364
goto b
T:d=9017202
goto b
N:d=8423666
goto b
S:d=8952703
goto b
R:d=8952984
goto b
P:d=8987399
goto b
M:d=8850815
goto b
L:d=8524692
goto b
K:d=8482294
goto b
O:Z= *_i32(a,uint32(t))
aa= *_i32(a,uint32(Z)+16)
ab= *_i32(a,uint32(aa)+4)
d=ab+20
goto b
G:s= *_i32(a,uint32(h))
Y=int32(*_u8(a,uint32(s)+16))
t=s+8
u=Y
goto H
m:y=int32(*_u8(a,uint32(i)+8))
if y==10{goto Y
}
A=i
B=y
Z:switch B&255-2{case 0:goto aa
case 1:goto ab
case 2:goto ac
case 3:goto ad
case 4:goto ae
case 5:goto af
case 6:goto ag
case 7:goto ah
case 8,9,13,15:goto ai
case 10:goto aj
case 11:goto ak
case 12:goto al
case 14:goto am
case 16:goto an
case 17:goto ao
default:C=8793884
}
ap:e=C
c: *_i32(a,uint32(b)+48)=e
Fn11510(m,3,8754864,b+48)
a=m.M
ah=m.ExcPending
if ah!=0{goto e
}
goto d
an:C=8787396
goto ap
ab:e=8879606
goto c
aa:e=8905609
goto c
ai:base.Wasm_trap_unreachable()
for{}
ao:e=8524527
goto c
am:e=9023364
goto c
al:e=9017202
goto c
af:e=8423666
goto c
ak:e=8952703
goto c
aj:e=8952984
goto c
ah:e=8987399
goto c
ae:e=8850815
goto c
ad:e=8524692
goto c
ac:e=8482294
goto c
ag:ae= *_i32(a,uint32(A))
af= *_i32(a,uint32(ae)+16)
ag= *_i32(a,uint32(af)+4)
e=ag+20
goto c
Y:z= *_i32(a,uint32(i))
ad=int32(*_u8(a,uint32(z)+16))
A=z+8
B=ad
goto Z
}
func Fn2711(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,z,A,B,C,D,E,b,F,l,G,H,n,d,h,o int32
var I,p,q,i,J,K,L,r,s,N,t,O,P,u,j,k int32
var f,v,w,e int32
var x,g,y int64
c=0
z=Fn2686(m,l0,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{e=c
goto b
}
B=Fn2686(m,4,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{e=c
goto b
}
D=Fn2686(m,1,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{e=c
goto b
}
b=Fn11475(m,1,7300)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if b==0{e=c
goto b
}
l=Fn11474(m,l1<<2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b))=l
if l==0{goto c
}
x=0
*_i64(a,uint32(b)+uint32(_consts[25]))=x
n=0
*_i32(a,uint32(b)+uint32(_consts[26]))=n
*_i64(a,uint32(b)+uint32(_consts[27]))=x
if n<l1{goto d
}
e:j=0
*_i32(a,uint32(b)+uint32(_consts[28]))=j
*_i64(a,uint32(b)+uint32(_consts[29]))=4294967296
*_i32(a,uint32(b)+uint32(_consts[30]))= -1
*_i32(a,uint32(b)+12)=j
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=l0
base.MemoryFill(m,b+16,j,int32(3072))
k=c
f:f=b+k
g=4294967297
*_i64(a,uint32(f+3112))=g
*_i64(a,uint32(f+3104))=g
*_i64(a,uint32(f+3096))=g
*_i64(a,uint32(f+3088))=g
v=k+32
if v!=1024{k=v
goto f
}
*_i64(a,uint32(b)+uint32(_consts[31]))=412316860512
y=0
*_i64(a,uint32(b)+uint32(_consts[32]))=y
*_i64(a,uint32(b)+uint32(_consts[33]))=y
*_i64(a,uint32(b)+uint32(_consts[34]))=3
w=1
*_i32(a,uint32(b)+uint32(_consts[35]))=l1-w
*_i32(a,uint32(b)+uint32(_consts[36]))=l0-w
e=b
b:return e
a:return 0
c:Fn11415(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
d:d=0
h=c
g:o=Fn11475(m,l0,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
p= *_i32(a,uint32(b))
*_i32(a,uint32(p+d))=o
if o==0{goto h
}
u=h+1
if l1!=u{d=d+4
h=u
goto g
}
goto e
h:if d!=0{goto i
}
t=p
j:Fn11415(m,t)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn11415(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return 0
i:q=h+1
i=d-4
k:J= *_i32(a,uint32(b))
K= *_i32(a,uint32(J+i))
Fn11415(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
r=1
s=q-r
if r<s{q=s
i=i-4
goto k
}
N= *_i32(a,uint32(b))
t=N
goto j
}
func Fn2767(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,H,b,I,o,J,e,K,L,p,q,N,f,g,O,P int32
var r,s,Q,h,i,R,t,S,T,U,V,W,X,u,Y,j int32
var Z,aa,k,v,l,c,d,ab,w,ac,x,y,z,A,B,C int32
var D,E,F,ad int32
var ae,G int64
n=0
H=m.G0
b=H-16
m.G0=b
I= *_i32(a,uint32(l0)+28)
if I!=3{goto e
}
e=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto f
}
p=1
q=Fn11520(m,e,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if q==0{x=e
y=p
goto c
}
f=q
g:g=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==6{goto h
}
r=2
s=Fn11520(m,g,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if s==0{x=g
y=r
goto c
}
h=s
i:i=l0+80
R=int32(*_u8(a,uint32(l0)+88))
if R==4{goto j
}
t=3
S=Fn11526(m,i,b+8,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto d
}
z=i
A=t
B=0
k:C=B
D=z
E=A
F=9
l:Fn11503(m,F,E,0,C,D)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b:m.G0=b+16
return
e:o=3
Fn11502(m,o,o)
a=m.M
J=m.ExcPending
if J==0{C=0
D=n
E=n
F=1
goto l
}
a:return
c:z=x
A=y
B=4
goto k
f:L= *_i32(a,uint32(e))
f=L
goto g
h:P= *_i32(a,uint32(g))
h=P
goto i
d:U= *_i32(a,uint32(f)+16)
if 4097<=uint32(U){goto m
}
W= *_i32(a,uint32(h)+16)
if 4097<=uint32(W){goto n
}
u=20
G= *_i64(a,uint32(b)+8)
Y= *(*int32)(unsafe.Add(a,_consts[0]))
j=f+u
if j!=0{goto o
}
k=0
p: *(*int32)(unsafe.Add(a,_consts[0]))=Y
if G==1{goto q
}
v=h+u
r:if k!=0{goto s
}
l=v
t:c=Fn37997(m,l)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
w=d+20
if c!=0{goto u
}
v: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
ac=0
*_u8(a,uint32(c+w))=uint8(ac)
goto b
j:ae= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=ae
goto d
m:Fn11511(m,1,8841766,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
n:Fn11511(m,2,8841766,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
o:Z=Fn14224(m,0,j,1,G,5)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
k=Z
goto p
q:v=j
goto r
s:l=k
goto t
u:base.MemoryCopy(m,w,l,c)
goto v
}
func Fn3145(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,p,b,q,r,s,t,i,u,v,w,e,g,x,h,y int32
var z,A,j,B,C,D,k,E,l,F,G,H,I,J,K,n int32
var f,L,N,O,c,P,Q,R,S,o,T,U,V,W int32
d=0
p=m.G0
b=p-48
m.G0=b
*_i32(a,uint32(b)+44)=d
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=d
*_i32(a,uint32(b)+28)=d
Fn3096(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+28)
s=int32(*_u8(a,uint32(l0)+24))
t= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+44
*_i32(a,uint32(b)+12)=b+40
if s==8{goto c
}
i=0
d:u=Fn11539(m,r,i,8603560,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
w= *_i32(a,uint32(b)+28)
e= *_i32(a,uint32(w))
g=e-16
Fn3096(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=e-8
y= *_i32(a,uint32(h))
if y==0{goto e
}
C= *_i32(a,uint32(b)+44)
D= *_i32(a,uint32(b)+40)
k=e-12
Fn3088(m,b+36,b+32,C,D,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
l= *_i32(a,uint32(k))
if 0<l{goto f
}
I= *_i32(a,uint32(h))
J= *_i32(a,uint32(b)+36)
K= *_i32(a,uint32(b)+32)
n=0
f=Fn33795(m,I,J,K,n,n)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if f==0{goto g
}
c=Fn11462(m,(f+28)&-8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i64(a,uint32(c))=94489280513
*_i32(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=0
Q= *_i32(a,uint32(h))
R= *_i32(a,uint32(b)+36)
S= *_i32(a,uint32(b)+32)
o=Fn33795(m,Q,R,S,c+20,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+36)
Fn11415(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if o==0{goto h
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
*_i32(a,uint32(c)+16)=o-1
b:m.G0=b+48
return
a:return
c:i=l0+16
goto d
e:z= *_i32(a,uint32(e-12))
*(*int32)(unsafe.Add(a,_consts[38]))=z
Fn3104(m,g,9022530)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=0
Fn13876(m,j,9022530,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
f: *(*int32)(unsafe.Add(a,_consts[38]))=l
Fn3104(m,g,9382619)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+36)
Fn11415(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:N= *_i32(a,uint32(b)+36)
Fn11415(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
h:Fn11415(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3478(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,z,A,b,B,C,D,E,F,G,H,I,J,g,l,K int32
var n,L,o,N,O,P,Q,R,S,i,p,j,q,d,T,U int32
var V,W,X,Y,Z,k,r,s,e,h,f,t,aa,ab,ac,ad int32
var u,ae int32
var c,v,af,w,ag,ah,ai,aj,ak,x int64
y=m.G0
z=m.G4
if y-z<65536{goto e
}
A=m.G0
m.G0=A-32
b= *_i32(a,uint32(l0)+112)
c=base.I64_extend_i32_s(l1)
v= *_i64(a,uint32(b)+32)
if v<=c{goto f
}
g:B= *_i32(a,uint32(b)+52)
C= *_i32(a,uint32(B)+24)
D=m.T0[C].(func(*base.Module,int32,int64,int32)int32)(m,b,c,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{h= -1
goto c
}
F= *_i32(a,uint32(b)+40)
g=F
d:l=1
*_i32(a,uint32(b)+40)=g+l
K= *_i32(a,uint32(b)+48)
n=int32(*_u16(a,uint32(K+g<<(uint(l)%32))))
if n&63488!=55296{e=n
goto b
}
Fn35793(m,b,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
o= *_i32(a,uint32(b)+40)
N= *_i32(a,uint32(b)+44)
if N<=o{goto h
}
i=o
i:p=1
j=i+p
*_i32(a,uint32(b)+40)=j
q= *_i32(a,uint32(b)+48)
d=int32(*_u16(a,uint32(q+i<<(uint(p)%32))))
if d&64512!=55296{e=d
goto b
}
T= *_i32(a,uint32(b)+44)
if T<=j{goto j
}
k=j
r=q
k:s=int32(*_u16(a,uint32(r+k<<1)))
if s&64512!=56320{e=d
goto b
}
*_i32(a,uint32(b)+40)=k+1
e=d<<10+s-56613888
b:h=e
c: *_i32(a,uint32(l0)+116)=h
if h!= -1{goto l
}
u= -1
m:ae=m.G0
m.G0=ae+32
return u
e:base.Wasm_trap_unreachable()
for{}
n:w=c-v
ag=int64(*_i32(a,uint32(b)+28))
if w<=ag{goto o
}
G= *_i32(a,uint32(b)+52)
H= *_i32(a,uint32(G)+44)
I=m.T0[H].(func(*base.Module,int32,int64)int32)(m,b,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g=I
goto d
f:af= *_i64(a,uint32(b)+16)
if c<af{goto n
}
goto g
a:return 0
o:g=base.I32_wrap_i64(w)
goto d
h:ah= *_i64(a,uint32(b)+16)
O= *_i32(a,uint32(b)+52)
P= *_i32(a,uint32(O)+24)
Q=m.T0[P].(func(*base.Module,int32,int64,int32)int32)(m,b,ah,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{h= -1
goto c
}
S= *_i32(a,uint32(b)+40)
i=S
goto i
j:ai= *_i64(a,uint32(b)+16)
U= *_i32(a,uint32(b)+52)
V= *_i32(a,uint32(U)+24)
W=m.T0[V].(func(*base.Module,int32,int64,int32)int32)(m,b,ai,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{e=d
goto b
}
Y= *_i32(a,uint32(b)+48)
Z= *_i32(a,uint32(b)+40)
k=Z
r=Y
goto k
l:f= *_i32(a,uint32(l0)+112)
t= *_i32(a,uint32(f)+40)
aa= *_i32(a,uint32(f)+28)
if t<=aa{goto p
}
ab= *_i32(a,uint32(f)+52)
ac= *_i32(a,uint32(ab)+40)
ak=m.T0[ac].(func(*base.Module,int32)int64)(m,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
x=ak
q:u=base.I32_wrap_i64(x)
goto m
p:aj= *_i64(a,uint32(f)+32)
x=aj+base.I64_extend_i32_u(t)
goto q
}
func Fn3583(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,x,b,y,h,i,z,d,j,k,A,B,C,f,D,l int32
var E,F,n,o,p,q,r,s,t,G,H,I,J,u,K,v int32
var g,L,c,N,O,P,Q,R,S,T,U,V int32
var w,W,X,Y int64
_=P
e=0
x=m.G0
b=x-32
m.G0=b
Fn3096(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
w=0
*_i64(a,uint32(b)+16)=w
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b))=w
h= *_i32(a,uint32(l0)+28)
if uint32(h-3)<=4294967293{goto f
}
d=l0+48
j=int32(*_u8(a,uint32(l0)+56))
if j!=6{goto g
}
C= *_i32(a,uint32(d))
*_i32(a,uint32(b)+24)=C
d:if h==1{goto b
}
f=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D==4{goto h
}
l=2
E=Fn11526(m,f,b,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto b
}
n=f
o=l
p=0
i:q=9
r=p
s=n
t=o
j:Fn11503(m,q,t,0,r,s)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:m.G0=b+32
return
a:return
b:H= *_i32(a,uint32(b)+24)
Y= *_i64(a,uint32(b)+16)
I=Fn3575(m,b+28,H,Y)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I== -1{goto k
}
u= *_i32(a,uint32(b)+28)
K= *_i32(a,uint32(b))
v=0
g=Fn35372(m,u,K,v,v,b+12)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=Fn11462(m,(g+28)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
*_i32(a,uint32(b)+12)=0
O= *_i32(a,uint32(b))
P=Fn35372(m,u,O,c+20,g+1,b+12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+12)
if R<=0{goto e
}
Fn11415(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[38]))=T
U= *_i32(a,uint32(b)+12)
if U<=0{goto e
}
Fn3097(m,0,8937941)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
f:i=1
Fn11502(m,i,2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
q=i
r=0
s=e
t=e
goto j
g:if j==4{goto l
}
k=1
A=Fn11533(m,d,b+24,b+16,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto d
}
n=d
o=k
p=28
goto i
l: *_i32(a,uint32(b)+24)=0
W= *_i64(a,uint32(d))
*_i64(a,uint32(b)+16)=W
goto d
h:X= *_i64(a,uint32(f))
*_i64(a,uint32(b))=X
goto b
k: *_i32(a,uint32(l1)+8)=1
goto c
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
goto c
}
func Fn3824(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,w,d,n,x,o,y,z,A,B,g,p,C,D,E int32
var e,F,G,b,H,I,J,K,L,h,N,O,P,Q,R,c int32
var S,T,U,i,V,W,X,Y,Z,j,aa,ab,ac,q,ad,k int32
var ae,af,r,s,ag,ah,f,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,l,t,as,at,au,av int32
_,_=al,ap
u= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(u)+4)
w= *_i32(a,uint32(v)+4)
d=l1
c:n= *_i32(a,uint32(d)+56)
if n!=10{goto d
}
Fn3865(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
o=Fn3864(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if o!=0{d=o
goto c
}
z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z)+52)
return base.B2i32(A!=0)
e:E= *_i32(a,uint32(d)+12)
e= *_i32(a,uint32(d)+16)
F= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(F)+4)
b=Fn3779(m,G,12)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if b==0{goto f
}
J=0
*_u8(a,uint32(b)+8)=uint8(J)
K= *_i32(a,uint32(l0)+8)
L= *_i32(a,uint32(K)+4)
h=Fn3779(m,L,e+1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b))=h
if h==0{goto g
}
if e!=0{goto h
}
i: *_i32(a,uint32(b)+4)=e
P= *_i32(a,uint32(b))
Q=0
*_u8(a,uint32(P+e))=uint8(Q)
*_i32(a,uint32(w)+28)=b
j:Fn3865(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=Fn3864(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if c==0{goto k
}
i= *_i32(a,uint32(c)+56)
if i==10{goto j
}
if i!=28{goto l
}
m:ag= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ag))=0
ah= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(ah)+4)=2682
return 1
n:Fn3815(m,l0,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g= *_i32(a,uint32(l0)+20)
p=1
*_u8(a,uint32(g)+51)=uint8(p)
C= *_i32(a,uint32(g)+28)
D= *_i32(a,uint32(C))
*_i32(a,uint32(g)+4)=D
return p
d:switch n-1{case 0,4:goto e
default:goto n
}
a:return 0
f:I=0
*_u8(a,uint32(l0)+160)=uint8(I)
*_i32(a,uint32(l0)+164)=2
return 1
g:O=0
*_u8(a,uint32(l0)+160)=uint8(O)
*_i32(a,uint32(l0)+164)=2
return 1
h:base.MemoryCopy(m,h,E,e)
goto i
k:T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T)+52)
return base.B2i32(U!=0)
o:au= *_i32(a,uint32(l0))
av= *_i32(a,uint32(au)+52)
return base.B2i32(av!=0)
b:ai= *_i32(a,uint32(l0)+8)
aj= *_i32(a,uint32(ai)+4)
ak= *_i32(a,uint32(b))
al=Fn3782(m,aj,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+8)
ao= *_i32(a,uint32(an)+4)
ap=Fn3782(m,ao,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn3815(m,l0,f)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
l= *_i32(a,uint32(l0)+20)
t=1
*_u8(a,uint32(l)+51)=uint8(t)
as= *_i32(a,uint32(l)+28)
at= *_i32(a,uint32(as))
*_i32(a,uint32(l)+4)=at
return t
l:if i!=1{f=c
goto b
}
V= *_i32(a,uint32(c)+16)
if V!=1{f=c
goto b
}
W= *_i32(a,uint32(c)+12)
X=int32(*_u8(a,uint32(W)))
if X|32!=105{f=c
goto b
}
Y=1
*_u8(a,uint32(b)+8)=uint8(Y)
Fn3865(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
j=Fn3864(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if j==0{goto p
}
q= *_i32(a,uint32(j)+56)
if q==10{goto q
}
r=j
s=q
r:if s!=28{f=r
goto b
}
goto m
p:ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(ab)+52)
return base.B2i32(ac!=0)
q:Fn3865(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
k=Fn3864(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if k==0{goto o
}
af= *_i32(a,uint32(k)+56)
r=k
s=af
goto r
}
func Fn3904(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ac,h,ad,ae,l,af,ag,C,f,d,s,D,E,o,F,t int32
var G,H,i,I,p,J,K,L,N,u,v,w,b,n,ah,ai int32
var O,P,g,e,x,Q,R,q,S,y,T,U,j,V,r,W int32
var X,Y,Z,z,A,B,c,aj,aa,ab,k int32
ac=m.G0
h=ac-16
m.G0=h
*_i32(a,uint32(h)+8)=l2
if uint32(l3)<uint32(l2+3){goto f
}
ad=int32(*_u8(a,uint32(l2)+2))
ae=int32(*_u8(a,uint32(l2)+1))
if uint32(ad|ae<<8-49088)<4294959296{goto f
}
l=Fn3881(m,l0,l1,l2,l3)
a=m.M
af=m.ExcPending
if af!=0{goto g
}
if l==0{goto n
}
if uint32(l3)<=uint32(l){goto h
}
ag=int32(*_u8(a,uint32(l)))
if ag!=40{goto h
}
*_i32(a,uint32(l1)+56)=2
k=l+1
d:m.G0=h+16
return k
f:C=h+8
f= *_i32(a,uint32(C))
d=int32(*_u8(a,uint32(f)))
if uint32(d)<=223{goto o
}
if uint32(d)<=239{goto p
}
i=2097151
if 244<uint32(d){b=i
goto a
}
I=f+3
if uint32(l3)<=uint32(I){b=i
goto a
}
p=int32(*_i8(a,uint32(f)+1))
switch d-240{case 0:goto q
default:case 4:goto r
}
if-65<p{b=i
goto a
}
i:J=int32(*_i8(a,uint32(f)+2))
if-65<J{b=i
goto a
}
K=int32(*_i8(a,uint32(I)))
if-65<K{b=i
goto a
}
L=6
N=63
u=K
v=4
w=(d<<(uint(L)%32)&448|p&N)<<12|J&N<<(uint(L)%32)
j: *_i32(a,uint32(C))=v+f
b=w|u&63
a:if b==2097151{goto c
}
if uint32(b)<=12271{goto s
}
if uint32(b)<12289{goto e
}
if uint32(b)<=64975{goto t
}
if uint32(b)<65008{goto e
}
if uint32(b)<65534{goto c
}
if uint32(b-65536)<1048576{goto c
}
e:if uint32(b-8255)<2{goto c
}
if 1<uint32(b-8204){goto u
}
c:n=Fn3881(m,l0,l1,l2,l3)
a=m.M
ah=m.ExcPending
if ah!=0{goto g
}
if n==0{goto v
}
if uint32(l3)<=uint32(n){goto k
}
ai=int32(*_u8(a,uint32(n)))
if ai!=40{goto k
}
*_i32(a,uint32(l1)+56)=2
k=n+1
goto d
g:return 0
n:k=0
goto d
h: *_i32(a,uint32(l1)+56)=1
k=l
goto d
u: *_i32(a,uint32(h)+12)=l2
O=int32(*_i8(a,uint32(l2)))
if 0<=O{goto w
}
P=h+12
g= *_i32(a,uint32(P))
e=int32(*_u8(a,uint32(g)))
if uint32(e)<=223{goto x
}
if uint32(e)<=239{goto y
}
j=2097151
if 244<uint32(e){c=j
goto b
}
V=g+3
if uint32(l3)<=uint32(V){c=j
goto b
}
r=int32(*_i8(a,uint32(g)+1))
switch e-240{case 0:goto z
default:case 4:goto A
}
if-65<r{c=j
goto b
}
l:W=int32(*_i8(a,uint32(g)+2))
if-65<W{c=j
goto b
}
X=int32(*_i8(a,uint32(V)))
if-65<X{c=j
goto b
}
Y=6
Z=63
z=X
A=4
B=(e<<(uint(Y)%32)&448|r&Z)<<12|W&Z<<(uint(Y)%32)
m: *_i32(a,uint32(P))=A+g
c=B|z&63
b:aj= *_i32(a,uint32(h)+12)
aa=c
ab=aj
B: *_i32(a,uint32(l1)+12)=aa
*_i32(a,uint32(l1)+56)=12
k=ab
goto d
o:s=2097151
if uint32(d)<194{b=s
goto a
}
D=f+1
if uint32(l3)<=uint32(D){b=s
goto a
}
E=int32(*_i8(a,uint32(D)))
if-65<E{b=s
goto a
}
u=E
v=2
w=d<<6&1984
goto j
p:o=2097151
F=f+2
if uint32(l3)<=uint32(F){b=o
goto a
}
t=int32(*_i8(a,uint32(f)+1))
if d==224{goto C
}
if-65<t{b=o
goto a
}
D:G=int32(*_i8(a,uint32(F)))
if-65<G{b=o
goto a
}
H=6
u=G
v=3
w=(d<<(uint(H)%32)&960|t&63)<<(uint(H)%32)
goto j
C:if 224<=uint32((t- -64)&255){goto D
}
b=o
goto a
r:if p<= -113{goto i
}
b=i
goto a
q:if 208<=uint32((p- -64)&255){goto i
}
b=i
goto a
s:if uint32(b)<=8191{goto E
}
if uint32(b)<8304{goto e
}
if 4294964624<=uint32(b-11264){goto e
}
goto c
E:if 894<uint32(b){goto c
}
if 645<=uint32(b-248){goto e
}
goto c
t:if 4294960896<=uint32(b-63744){goto e
}
goto c
v:k=0
goto d
k: *_i32(a,uint32(l1)+56)=1
k=n
goto d
w:aa=O
ab=l2+1
goto B
x:x=2097151
if uint32(e)<194{c=x
goto b
}
Q=g+1
if uint32(l3)<=uint32(Q){c=x
goto b
}
R=int32(*_i8(a,uint32(Q)))
if-65<R{c=x
goto b
}
z=R
A=2
B=e<<6&1984
goto m
y:q=2097151
S=g+2
if uint32(l3)<=uint32(S){c=q
goto b
}
y=int32(*_i8(a,uint32(g)+1))
if e==224{goto F
}
if-65<y{c=q
goto b
}
G:T=int32(*_i8(a,uint32(S)))
if-65<T{c=q
goto b
}
U=6
z=T
A=3
B=(e<<(uint(U)%32)&960|y&63)<<(uint(U)%32)
goto m
F:if 224<=uint32((y- -64)&255){goto G
}
c=q
goto b
A:if r<= -113{goto l
}
c=j
goto b
z:if 208<=uint32((r- -64)&255){goto l
}
c=j
goto b
}
func Fn4232(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,c,l,n,o,f,p,q,r,g,s,t,d,u int32
var v,w,x,y,z,A,B,C,D,E,F,G,H,I,J,h int32
var b,K int32
var e int64
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
if l1==l2{goto e
}
c=l1
f:l=int32(*_u8(a,uint32(c)))
switch l{case 0:goto g
default:case 9,10,12,13,32:goto h
case 47:goto i
case 61:goto j
case 62:goto k
}
l:B=int32(*_u8(a,uint32(l0)+120))
if B&16==0{goto m
}
n:D= *_i32(a,uint32(l0)+32)
E= *_i32(a,uint32(l0)+40)
F=Fn4150(m,D,E)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F==0{goto o
}
*_i32(a,uint32(l0))=3158
H= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=H
I= *_i32(a,uint32(l0)+32)
J= *_i32(a,uint32(I)+28)
*_i32(a,uint32(J))=c
b=c
a:K=m.G0
m.G0=K+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:b=l1
goto a
p:b=l2
goto a
c:goto p
h:h=c+1
if h!=l2{c=h
goto f
}
goto c
g:x=int32(*_u8(a,uint32(l0)+128))
if x!=1{goto l
}
y= *_i32(a,uint32(l0)+44)
z= *_i32(a,uint32(l0)+80)
Fn3912(m,y,z,16)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
b=l2
goto a
k: *_i32(a,uint32(l0))=3087
n=int32(*_u8(a,uint32(l0)+120))
if n&16==0{goto q
}
r:f= *_i32(a,uint32(l0)+32)
p=int32(*_u8(a,uint32(f)+44))
if p&1!=0{goto s
}
g=f
t:s= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
d=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,l0,g,s)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto u
}
e=0
*_i64(a,uint32(d)+40)=e
*_i64(a,uint32(d)+32)=e
*_i64(a,uint32(d)+24)=e
*_i64(a,uint32(d)+16)=e
*_i64(a,uint32(d)+8)=e
*_i64(a,uint32(d))=e
w= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=w
b=c+1
goto a
j: *_i32(a,uint32(l0))=3160
b=c+1
goto a
i: *_i32(a,uint32(l0))=3124
b=c+1
goto a
q:Fn4163(m,l0)
a=m.M
o=m.ExcPending
if o==0{goto r
}
b:return 0
s:Fn4164(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *_i32(a,uint32(l0)+32)
g=r
goto t
u:v= *_i32(a,uint32(l0)+124)
if v!=0{goto c
}
*_i32(a,uint32(l0)+124)=1
b=l2
goto a
m:Fn4163(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto n
o: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
}
func Fn4310(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,b,h,C,o,D,p,q,r,s,E,F,G,H,I,e int32
var i,j,k,J,t,u,v,d,l,K,w,L,n,N,O,x int32
var P,Q,R,S,T,U,y,V,z,A,W,X,c int32
var f,Y,Z,aa,ab,ac,ad,g int64
B=m.G0
b=B-48
m.G0=b
h= *_i32(a,uint32(l1)+40)
C=int32(*_u8(a,uint32(l1)+44))
if C&1!=0{goto h
}
switch h-97{case 0,42:goto i
case 1,2,3,5,6,7,8,9,10,11,12,13,14,15,16,17,19,20,21,22,23,24,25,26,28,29,30,31,32,33,34,35,36,37,38,39,40:goto c
case 4:goto j
case 18,27,41:goto d
default:}
switch h-2{case 0:goto k
case 1,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,23,24:goto c
case 2,22,25:goto d
case 3:goto l
default:}
if h==173{goto d
}
c:y=0
Fn4265(m,l0,l1,y)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
z= *_i32(a,uint32(l0)+16)
A= *_i32(a,uint32(z)+8)
if A==0{goto f
}
*_i32(a,uint32(z)+8)=A-1
f: *_i32(a,uint32(l0)+48)=3191
c=y
a:m.G0=b+48
return c
h:if h!=139{goto m
}
r= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(r)+8)
if s==0{goto n
}
*_i32(a,uint32(r)+8)=s-1
n: *_i32(a,uint32(l0)+48)=3191
c=1
goto a
o:Fn4265(m,l0,l1,0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
c=1
goto a
m:if h!=32{goto o
}
o=0
Fn4265(m,l0,l1,o)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
p= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(p)+8)
if q==0{goto p
}
*_i32(a,uint32(p)+8)=q-1
p: *_i32(a,uint32(l0)+48)=3191
c=o
goto a
b:return 0
d:W=Fn4311(m,l0,l1)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
c=W
goto a
k:f=0
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
Y= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+40)=Y
Z= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=Z
aa= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=aa
ab= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=ab
ac= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=ac
ad= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=ad
e= *_i32(a,uint32(l1)+16)
i= *_i32(a,uint32(l1)+20)
if uint32(i)<=uint32(e){d=e
l=e
goto e
}
j=e
k=e
q:J=int32(*_u8(a,uint32(j)))
t=J-9
if 23<uint32(t){d=j
l=k
goto e
}
if int32(1)<<(uint(t)%32)&8388627==0{d=j
l=k
goto e
}
u=1
v=j+u
if v!=i{j=v
k=k+u
goto q
}
d=i
l=i
e: *_i32(a,uint32(l1)+16)=d
K= *_i32(a,uint32(l1))
w=K+(l-e)
*_i32(a,uint32(l1))=w
if d!=i{goto r
}
s:n=0
t: *_i32(a,uint32(l0)+60)=n
if n==0{goto u
}
v:Q= *_i32(a,uint32(l0)+60)
if Q==0{goto w
}
x:R= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(R)+8)=0
S= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(S)+144)=3
c=1
goto a
i:Fn4265(m,l0,l1,0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
c=1
goto a
j:G=Fn4303(m,l0,l1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
c=G
goto a
l:Fn4265(m,l0,l1,16)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
c=1
goto a
r:L= *_i32(a,uint32(b)+16)
if L!=d{*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+4)=w
goto s
}
g=0
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
n=0
goto t
g:T= *_i32(a,uint32(l1)+16)
U= *_i32(a,uint32(l1)+20)
if T!=U{goto c
}
c=1
goto a
u:N= *_i32(a,uint32(b)+16)
O= *_i32(a,uint32(b)+20)
if N==O{goto g
}
x=Fn4272(m,l0,b)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(l0)+60)=x
if x==0{goto g
}
goto v
w: *_i32(a,uint32(l0)+60)=16
goto x
goto f
}
func Fn4416(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,G,b,f,H,g,I,J,o,p,K,q,h,L,N,r int32
var s,O,t,i,P,u,Q,R,j,v,w,x,S,T,d,y int32
var U,e,V,z,W,X,Y,A,B,k,l,n,C,D,E,F int32
var Z int32
var aa,ab int64
c=0
G=m.G0
b=G-16
m.G0=b
*_i64(a,uint32(b)+8)=0
f= *_i32(a,uint32(l0)+28)
if uint32(f-5)<=4294967292{goto h
}
g=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I==6{goto i
}
o=1
p=Fn11520(m,g,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if p==0{A=g
B=o
goto e
}
q=p
j:h=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==6{goto k
}
r=2
s=Fn11520(m,h,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if s==0{A=h
B=r
goto e
}
t=s
l:if f==2{d=c
goto b
}
i=l0+80
P=int32(*_u8(a,uint32(l0)+88))
if P==4{goto m
}
u=3
Q=Fn11526(m,i,b+8,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto f
}
k=i
l=u
n=0
g:C=k
D=n
E=l
F=9
n:Fn11503(m,F,E,0,D,C)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d:m.G0=b+16
return
h:Fn11502(m,2,4)
a=m.M
H=m.ExcPending
if H==0{C=c
D=0
E=c
F=1
goto n
}
a:return
e:k=A
l=B
n=4
goto g
i:J= *_i32(a,uint32(g))
q=J
goto j
k:N= *_i32(a,uint32(h))
t=N
goto l
b:y=Fn4414(m,d,4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if y==0{goto d
}
ab= *_i64(a,uint32(b)+8)
e=Fn4417(m,q,t,y,ab,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if uint32(e)<=4294967279{goto o
}
if e== -1{goto c
}
switch e+16{case 0:goto p
default:case 12:goto q
}
Fn13880(m,8646083,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto d
f:if f!=4{d=c
goto b
}
j=l0+96
v=int32(*_u8(a,uint32(l0)+104))
if v!=6{goto r
}
T= *_i32(a,uint32(j))
d=T
goto b
m:aa= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=aa
goto f
r:if v==1{d=c
goto b
}
w=4
x=Fn11520(m,j,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if x!=0{d=x
goto b
}
k=j
l=w
n=5
goto g
o: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(e)
goto d
p:Fn11511(m,3,9526658,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
q:z=0
Fn10898(m,z,2,8646784,z)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
goto c
}
func Fn4418(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,G,b,f,H,g,I,J,o,p,K,q,h,L,N,r int32
var s,O,t,i,P,u,Q,R,j,v,w,x,S,T,d,y int32
var U,e,V,z,W,X,Y,A,B,k,l,n,C,D,E,F int32
var Z int32
var aa,ab int64
c=0
G=m.G0
b=G-16
m.G0=b
*_i64(a,uint32(b)+8)=0
f= *_i32(a,uint32(l0)+28)
if uint32(f-5)<=4294967292{goto h
}
g=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I==6{goto i
}
o=1
p=Fn11520(m,g,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if p==0{A=g
B=o
goto e
}
q=p
j:h=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==6{goto k
}
r=2
s=Fn11520(m,h,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if s==0{A=h
B=r
goto e
}
t=s
l:if f==2{d=c
goto b
}
i=l0+80
P=int32(*_u8(a,uint32(l0)+88))
if P==4{goto m
}
u=3
Q=Fn11526(m,i,b+8,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto f
}
k=i
l=u
n=0
g:C=k
D=n
E=l
F=9
n:Fn11503(m,F,E,0,D,C)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d:m.G0=b+16
return
h:Fn11502(m,2,4)
a=m.M
H=m.ExcPending
if H==0{C=c
D=0
E=c
F=1
goto n
}
a:return
e:k=A
l=B
n=4
goto g
i:J= *_i32(a,uint32(g))
q=J
goto j
k:N= *_i32(a,uint32(h))
t=N
goto l
b:y=Fn4414(m,d,4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if y==0{goto d
}
ab= *_i64(a,uint32(b)+8)
e=Fn4417(m,q,t,y,ab,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if uint32(e)<=4294967279{goto o
}
if e== -1{goto c
}
switch e+16{case 0:goto p
default:case 12:goto q
}
Fn13880(m,8646083,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto d
f:if f!=4{d=c
goto b
}
j=l0+96
v=int32(*_u8(a,uint32(l0)+104))
if v!=6{goto r
}
T= *_i32(a,uint32(j))
d=T
goto b
m:aa= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=aa
goto f
r:if v==1{d=c
goto b
}
w=4
x=Fn11520(m,j,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if x!=0{d=x
goto b
}
k=j
l=w
n=5
goto g
o: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(e)
goto d
p:Fn11511(m,3,9526658,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
q:z=0
Fn10898(m,z,2,8646784,z)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
goto c
}
func Fn4419(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,G,b,f,H,g,I,J,o,p,K,q,h,L,N,r int32
var s,O,t,i,P,u,Q,R,j,v,w,x,S,T,d,y int32
var U,e,V,z,W,X,Y,A,B,k,l,n,C,D,E,F int32
var Z int32
var aa,ab int64
c=0
G=m.G0
b=G-16
m.G0=b
*_i64(a,uint32(b)+8)=0
f= *_i32(a,uint32(l0)+28)
if uint32(f-5)<=4294967292{goto h
}
g=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I==6{goto i
}
o=1
p=Fn11520(m,g,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if p==0{A=g
B=o
goto e
}
q=p
j:h=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==6{goto k
}
r=2
s=Fn11520(m,h,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if s==0{A=h
B=r
goto e
}
t=s
l:if f==2{d=c
goto b
}
i=l0+80
P=int32(*_u8(a,uint32(l0)+88))
if P==4{goto m
}
u=3
Q=Fn11526(m,i,b+8,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto f
}
k=i
l=u
n=0
g:C=k
D=n
E=l
F=9
n:Fn11503(m,F,E,0,D,C)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d:m.G0=b+16
return
h:Fn11502(m,2,4)
a=m.M
H=m.ExcPending
if H==0{C=c
D=0
E=c
F=1
goto n
}
a:return
e:k=A
l=B
n=4
goto g
i:J= *_i32(a,uint32(g))
q=J
goto j
k:N= *_i32(a,uint32(h))
t=N
goto l
b:y=Fn4414(m,d,4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if y==0{goto d
}
ab= *_i64(a,uint32(b)+8)
e=Fn4420(m,0,q,t,ab,y)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if uint32(e)<=4294967279{goto o
}
if e== -1{goto c
}
switch e+16{case 0:goto p
default:case 12:goto q
}
Fn13880(m,8646083,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto d
f:if f!=4{d=c
goto b
}
j=l0+96
v=int32(*_u8(a,uint32(l0)+104))
if v!=6{goto r
}
T= *_i32(a,uint32(j))
d=T
goto b
m:aa= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=aa
goto f
r:if v==1{d=c
goto b
}
w=4
x=Fn11520(m,j,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if x!=0{d=x
goto b
}
k=j
l=w
n=5
goto g
o: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(e)
goto d
p:Fn11511(m,3,9526658,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
q:z=0
Fn10898(m,z,2,8646784,z)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
goto c
}
func Fn4421(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,G,b,f,H,g,I,J,o,p,K,q,h,L,N,r int32
var s,O,t,i,P,u,Q,R,j,v,w,x,S,T,d,y int32
var U,e,V,z,W,X,Y,A,B,k,l,n,C,D,E,F int32
var Z int32
var aa,ab int64
c=0
G=m.G0
b=G-16
m.G0=b
*_i64(a,uint32(b)+8)=0
f= *_i32(a,uint32(l0)+28)
if uint32(f-5)<=4294967292{goto h
}
g=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I==6{goto i
}
o=1
p=Fn11520(m,g,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if p==0{A=g
B=o
goto e
}
q=p
j:h=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==6{goto k
}
r=2
s=Fn11520(m,h,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if s==0{A=h
B=r
goto e
}
t=s
l:if f==2{d=c
goto b
}
i=l0+80
P=int32(*_u8(a,uint32(l0)+88))
if P==4{goto m
}
u=3
Q=Fn11526(m,i,b+8,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto f
}
k=i
l=u
n=0
g:C=k
D=n
E=l
F=9
n:Fn11503(m,F,E,0,D,C)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d:m.G0=b+16
return
h:Fn11502(m,2,4)
a=m.M
H=m.ExcPending
if H==0{C=c
D=0
E=c
F=1
goto n
}
a:return
e:k=A
l=B
n=4
goto g
i:J= *_i32(a,uint32(g))
q=J
goto j
k:N= *_i32(a,uint32(h))
t=N
goto l
b:y=Fn4414(m,d,4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if y==0{goto d
}
ab= *_i64(a,uint32(b)+8)
e=Fn4420(m,1,q,t,ab,y)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if uint32(e)<=4294967279{goto o
}
if e== -1{goto c
}
switch e+16{case 0:goto p
default:case 12:goto q
}
Fn13880(m,8646083,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto d
f:if f!=4{d=c
goto b
}
j=l0+96
v=int32(*_u8(a,uint32(l0)+104))
if v!=6{goto r
}
T= *_i32(a,uint32(j))
d=T
goto b
m:aa= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=aa
goto f
r:if v==1{d=c
goto b
}
w=4
x=Fn11520(m,j,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if x!=0{d=x
goto b
}
k=j
l=w
n=5
goto g
o: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(e)
goto d
p:Fn11511(m,3,9526658,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
q:z=0
Fn10898(m,z,2,8646784,z)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
goto c
}
func Fn4975(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,b,s,t,u,f,v,w,x,g,y,z,d,e int32
var A,B,C,D,E,F,G,c,h,H,I,J,i,K,L,N int32
var O,P,Q,j,R,S,T,U,V,k,W,X,Y,Z,aa,l int32
var ab,ac,ad,ae,af,n,ag,ah,ai,aj,ak int32
var o int64
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
b=r-80
m.G0=b
s= *_i32(a,uint32(l0)+28)
t=int32(*_u8(a,uint32(l0)+24))
u= *(*int32)(unsafe.Add(a,_consts[39]))
*_i32(a,uint32(b)+52)=u
*_i32(a,uint32(b)+48)=b+76
*_i32(a,uint32(b)+56)=b- -64
if t==8{goto e
}
f=0
f:v=Fn11539(m,s,f,8805101,b+48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
o= *_i64(a,uint32(b)+64)
if o<=0{goto g
}
z= *_i32(a,uint32(b)+76)
d= *_i32(a,uint32(z))
e= *_i32(a,uint32(d-8))
if e==0{goto h
}
D= *_i32(a,uint32(e)+8)
if uint32(D)<=1{goto i
}
c= *_i32(a,uint32(e))
h= *_i32(a,uint32(c))
if h==0{goto j
}
i= *_i32(a,uint32(h))
K= *_i32(a,uint32(i)+864)
L= *_i32(a,uint32(K)+52)
N=m.T0[L].(func(*base.Module,int32,int32)int32)(m,i,base.I32_wrap_i64(o))
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto k
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+80
return
d:base.Wasm_trap_unreachable()
for{}
e:f=l0+16
goto f
a:return
g:x=int32(*_u8(a,uint32(l0)+24))
if x==8{goto l
}
g=2
m:Fn11511(m,g,9435437,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
l:g=1
goto m
h:A= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b))=B
Fn13876(m,0,9048228,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i:E= *_i32(a,uint32(d)+16)
F= *_i32(a,uint32(E)+4)
*_i32(a,uint32(b)+16)=F
Fn13876(m,0,9022407,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
j:H= *_i32(a,uint32(d)+16)
I= *_i32(a,uint32(H)+4)
*_i32(a,uint32(b)+32)=I
Fn13876(m,0,9022407,b+32)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
k:P=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if P&1==0{goto c
}
Q= *_i32(a,uint32(c))
j= *_i32(a,uint32(Q))
R= *_i32(a,uint32(j)+864)
S= *_i32(a,uint32(R)+68)
T=m.T0[S].(func(*base.Module,int32)int32)(m,j)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto c
}
V= *_i32(a,uint32(c))
k= *_i32(a,uint32(V))
W= *_i32(a,uint32(k)+864)
X= *_i32(a,uint32(W)+76)
Y=m.T0[X].(func(*base.Module,int32)int32)(m,k)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(c))
l= *_i32(a,uint32(aa))
ab= *_i32(a,uint32(l)+864)
ac= *_i32(a,uint32(ab)+68)
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,l)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(c))
n= *_i32(a,uint32(af))
ag= *_i32(a,uint32(n)+864)
ah= *_i32(a,uint32(ag)+72)
ai=m.T0[ah].(func(*base.Module,int32)int32)(m,n)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn5089(m,Y,ad,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5276(m*base.Module,l0 int32){a:=m.M
var i,y,e,j,z,d,A,B,k,C,l,D,n,o,E,p int32
var F,f,q,G,r,g,b,H,I,s,J,t,K,L,h,c int32
var N,O,u,P,v,Q,w,x int32
var R,S,T,U,V,W,X,Y,Z int64
i= *_i32(a,uint32(l0)+68)
if i!=0{y= *_i32(a,uint32(l0)+64)
e=y
j=i<<5
for{z=int32(*_u8(a,uint32(e+8)))
if z==0{}else{d= *_i32(a,uint32(e))
A=int32(*_u8(a,uint32(d)+6))
if A&16==0{}else{B= *_i32(a,uint32(d)+84)
k=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(B),int64(61)))
a=m.M
if k==0{l=0
}else{C= *_i32(a,uint32(k))
l=C
}
R= *_i64(a,uint32(d)+48)
S= *_i64(a,uint32(d)+12)
D= *_i32(a,uint32(d)+76)
T= *_i64(a,uint32(d)+4)
base.MemoryCopy(m,d,l,int32(156))
*_i64(a,uint32(d)+4)=T
*_i32(a,uint32(d)+76)=D
*_i64(a,uint32(d)+12)=S
*_i64(a,uint32(d)+48)=R
}
}
n=32
o=j-n
if o!=0{e=e+n
j=o
continue
}
break
break
}
}else{}
E= *_i32(a,uint32(l0)+320)
if E==0{}else{p= *_i32(a,uint32(l0)+124)
if p==0{}else{F= *_i32(a,uint32(l0)+120)
f=F
q=p<<5
for{G=int32(*_u8(a,uint32(f+8)))
if G==0{}else{r= *_i32(a,uint32(f))
g= *_i32(a,uint32(r)+36)
if g==0{}else{b= *_i32(a,uint32(g))
if b==0{h=g
}else{H=int32(*_u8(a,uint32(b)+6))
if H&16==0{h=g
}else{I= *_i32(a,uint32(b)+84)
s=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(I),int64(61)))
a=m.M
if s==0{t=0
}else{J= *_i32(a,uint32(s))
t=J
}
U= *_i64(a,uint32(b)+48)
V= *_i64(a,uint32(b)+12)
K= *_i32(a,uint32(b)+76)
W= *_i64(a,uint32(b)+4)
base.MemoryCopy(m,b,t,int32(156))
*_i64(a,uint32(b)+4)=W
*_i32(a,uint32(b)+76)=K
*_i64(a,uint32(b)+12)=V
*_i64(a,uint32(b)+48)=U
L= *_i32(a,uint32(r)+36)
h=L
}
}
c= *_i32(a,uint32(h)+4)
if c==0{}else{N=int32(*_u8(a,uint32(c)+6))
if N&16==0{}else{O= *_i32(a,uint32(c)+84)
u=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(O),int64(61)))
a=m.M
if u==0{v=0
}else{P= *_i32(a,uint32(u))
v=P
}
X= *_i64(a,uint32(c)+48)
Y= *_i64(a,uint32(c)+12)
Q= *_i32(a,uint32(c)+76)
Z= *_i64(a,uint32(c)+4)
base.MemoryCopy(m,c,v,int32(156))
*_i64(a,uint32(c)+4)=Z
*_i32(a,uint32(c)+76)=Q
*_i64(a,uint32(c)+12)=Y
*_i64(a,uint32(c)+48)=X
}
}
}
}
w=32
x=q-w
if x!=0{f=f+w
q=x
continue
}
break
break
}
}
}
return
}
func Fn5371(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,r,b,s,g,t,u,v,w,x,h,i,y,z int32
var c,A,B,d,C,D,e,E,F,f,G,H,I,J,j,K int32
var k,L,N,l,O,n,P,Q,R,S,T int32
o=m.G0
p=m.G4
if o-p<65536{goto k
}
q=m.G0
m.G0=q-32
r= *_i32(a,uint32(l0)+88)
if r!=0{goto l
}
m:if l1!=0{goto b
}
w=int32(*_u8(a,uint32(l0)+16))
if w&1==0{goto b
}
x= *_i32(a,uint32(l0)+48)
h=x-1
*_i32(a,uint32(l0)+48)=h
if h!=0{goto c
}
b:i= *_i32(a,uint32(l0))
if i!=0{goto n
}
o:c= *_i32(a,uint32(l0)+24)
if c==0{goto d
}
A=int32(*_u8(a,uint32(l0)+16))
if A&1!=0{goto p
}
Fn11415(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d:d= *_i32(a,uint32(l0)+8)
if d==0{goto e
}
C=int32(*_u8(a,uint32(l0)+16))
if C&1!=0{goto q
}
Fn11415(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e:e= *_i32(a,uint32(l0)+12)
if e==0{goto f
}
E=int32(*_u8(a,uint32(l0)+16))
if E&1!=0{goto r
}
Fn11415(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f:f= *_i32(a,uint32(l0)+40)
if f==0{goto g
}
G=int32(*_u8(a,uint32(l0)+16))
if G&1!=0{goto s
}
Fn11415(m,f)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g:I=int32(*_u8(a,uint32(l0)+80))
if I!=0{goto t
}
u:j= *_i32(a,uint32(l0)+52)
if j==0{goto h
}
Fn13313(m,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
k= *_i32(a,uint32(l0)+52)
L=int32(*_u8(a,uint32(l0)+16))
if L&1!=0{goto v
}
Fn11415(m,k)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h:l= *_i32(a,uint32(l0)+56)
if l==0{goto i
}
Fn13313(m,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
n= *_i32(a,uint32(l0)+56)
P=int32(*_u8(a,uint32(l0)+16))
if P&1==0{goto w
}
Fn38023(m,n)
a=m.M
i:R=int32(*_u8(a,uint32(l0)+16))
if R&1!=0{goto x
}
Fn11415(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c:T=m.G0
m.G0=T+32
return
k:base.Wasm_trap_unreachable()
for{}
l:b= *_i32(a,uint32(l0)+92)
s= *_i32(a,uint32(b))
g=s-1
*_i32(a,uint32(b))=g
if g==0{goto y
}
u= *_i32(a,uint32(b)+4)
if u&-1008!=0{goto j
}
Fn13207(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j: *_i64(a,uint32(l0)+88)=0
goto m
y:Fn13596(m,b)
a=m.M
t=m.ExcPending
if t==0{goto j
}
a:return
n:y= *_i32(a,uint32(i))
m.T0[y].(func(*base.Module,int32))(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto o
p:Fn38023(m,c)
a=m.M
goto d
q:Fn38023(m,d)
a=m.M
goto e
r:Fn38023(m,e)
a=m.M
goto f
s:Fn38023(m,f)
a=m.M
goto g
t:Fn13803(m,l0+72)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto u
v:Fn38023(m,k)
a=m.M
goto h
w:Fn11415(m,n)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto i
x:Fn38023(m,l0)
a=m.M
goto c
}
func Fn5495(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,b,l,w,x,i,y,h,n,d,j,z,o,A,e,B int32
var C,D,E,F,f,G,H,I,J,p,K,L,N,k,c,g int32
var O,q,P,r,s,Q,t,u,R int32
v=m.G0
b=v-48
m.G0=b
l= *_i32(a,uint32(l0)+4)
if l2==3{goto c
}
F= *_i32(a,uint32(l1)+16)
f=Fn11465(m,2,F,3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=39
*_u8(a,uint32(f))=uint8(H)
I= *_i32(a,uint32(l))
J= *_i32(a,uint32(l1)+16)
p=Fn36679(m,I,f+1,l1+20,J,b+44)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+44)
if L!=0{r=f
s=0
goto d
}
N=39
*_u16(a,uint32(f+p+1))=uint16(N)
k=f
c=p+2
e:g=Fn11462(m,(c+28)&-8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(g)+16)=c
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
q=g+20
if c!=0{goto f
}
g:P=0
*_u8(a,uint32(c+q))=uint8(P)
r=k
s=g
d:Fn11415(m,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
t=s
h:m.G0=b+48
return t
i:u=1
*_i32(a,uint32(b)+8)=u
*_i64(a,uint32(b))= -4294967295
Fn13872(m,u,9513995,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:w= *_i32(a,uint32(l))
x= *_i32(a,uint32(l1)+16)
i=Fn36684(m,w,l1+20,x,b+44)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if i==0{goto j
}
h= *_i32(a,uint32(b)+44)
n=1
d=h-n
j=h+n
switch j{case 0:goto k
case 1:goto l
default:}
if j== -1{goto i
}
e=Fn11462(m,h+2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=39
*_u8(a,uint32(e))=uint8(C)
if d==0{goto b
}
if d==0{goto b
}
base.MemoryCopy(m,e+1,i,d)
b:D=39
*_u8(a,uint32(e+h))=uint8(D)
E=0
*_u8(a,uint32(e+d+2))=uint8(E)
Fn38023(m,i)
a=m.M
k=e
c=j
goto e
a:return 0
j:t=0
goto h
k:o=1
*_i32(a,uint32(b)+40)=o
*_i64(a,uint32(b)+32)= -4294967295
Fn13872(m,o,9513995,b+32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l: *_i32(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=4294967297
Fn13872(m,1,9513995,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:base.MemoryCopy(m,q,k,c)
goto g
}
func Fn5716(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,b,g,s,t,u,v,w,x,y,e,h,z,A int32
var c,B,i,C,D,E,j,k,F,f,G,d,H,I,J,l int32
var K,L,N,O,n,o,P,Q,R int32
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
b=r-48
m.G0=b
g=0
*_u8(a,uint32(b)+35)=uint8(g)
*_i32(a,uint32(b)+28)=g
s=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if s!=1{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[43]))
u= *(*int32)(unsafe.Add(a,_consts[44]))
if t|u&8==0{goto g
}
h:w= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+28
*_i32(a,uint32(b)+12)=b+35
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+4)=b+40
*_i32(a,uint32(b))=b+44
x=Fn11534(m,w,9600449,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto b
}
e= *_i32(a,uint32(b)+44)
h=int32(*_u8(a,uint32(b)+35))
if h==0{goto i
}
j:c=Fn5714(m,e,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if c==0{goto b
}
i= *_i32(a,uint32(b)+28)
if i!=0{goto k
}
j= *(*int32)(unsafe.Add(a,_consts[46]))
if j!=0{f=j
goto d
}
k=Fn11243(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[46]))=k
f=k
d:G= *_i32(a,uint32(b)+40)
d=Fn11241(m,c+20,G,8,0,f)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(c)+4))
if I&64!=0{goto e
}
J= *_i32(a,uint32(c))
l=J-1
*_i32(a,uint32(c))=l
if l!=0{goto e
}
Fn11415(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e:if d==0{goto l
}
L= *_i32(a,uint32(d)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=L
N=int32(*_u16(a,uint32(d)+80))
O=N|16
*_u16(a,uint32(d)+80)=uint16(O)
n= *_i32(a,uint32(b)+28)
if n==0{goto c
}
o= *_i32(a,uint32(n))
P= *_i32(a,uint32(o))
*_i32(a,uint32(o))=P+1
c:m.G0=b+48
return
f:base.Wasm_trap_unreachable()
for{}
b:Q= *(*int32)(unsafe.Add(a,_consts[42]))
m.T0[Q].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
g:v=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if v&8!=0{goto b
}
goto h
a:return
i:z=int32(*_u8(a,uint32(e)+20))
if z==47{goto b
}
A=Fn38006(m,e+20,9439340)
a=m.M
if A!=0{goto b
}
goto j
k:C= *(*int32)(unsafe.Add(a,_consts[47]))
D=Fn13505(m,i,8450230,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=D
goto d
l: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn6452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var c,f,a,g,h,i,j,d,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,e int32
var F,G,H,I int64
c=0
f=m.G0
a=f-112
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+104))=c
*(*int64)(unsafe.Add(b,uint32(a)+96))=0
*(*int64)(unsafe.Add(b,uint32(a)+48))= -1
*(*uint8)(unsafe.Add(b,uint32(a)+47))=uint8(c)
g= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+40)))=a+47
*(*int32)(unsafe.Add(b,uint32(a+36)))=a+48
*(*int32)(unsafe.Add(b,uint32(a+32)))=a- -64
*(*int32)(unsafe.Add(b,uint32(a+28)))=a+80
*(*int32)(unsafe.Add(b,uint32(a+24)))=a+56
*(*int32)(unsafe.Add(b,uint32(a+20)))=a+68
*(*int32)(unsafe.Add(b,uint32(a+16)))=a+84
*(*int32)(unsafe.Add(b,uint32(a)+12))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+88
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+76
*(*int32)(unsafe.Add(b,uint32(a)))=a+92
h=Fn11538(m,g,9138366,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!= -1{goto c
}
e= -1
d:m.G0=a+112
return e
a:return 0
c:j=int32(*(*uint8)(unsafe.Add(b,uint32(a)+47)))
F= *(*int64)(unsafe.Add(b,uint32(a)+48))
if 0<F{goto e
}
d=5
f:Fn6483(m,a+96,j+d,9254191,10)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(b,uint32(a)+92))
n= *(*int32)(unsafe.Add(b,uint32(a)+76))
Fn6525(m,a+96,l,n,l1,l4)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *(*int32)(unsafe.Add(b,uint32(a)+88))
q= *(*int32)(unsafe.Add(b,uint32(a)+72))
Fn6484(m,a+96,p,q)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(b,uint32(a)+84))
t= *(*int32)(unsafe.Add(b,uint32(a)+68))
Fn6484(m,a+96,s,t)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
G= *(*int64)(unsafe.Add(b,uint32(a)+56))
Fn6521(m,a+96,G)
b=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *(*int32)(unsafe.Add(b,uint32(a)+80))
x= *(*int32)(unsafe.Add(b,uint32(a)+64))
Fn6484(m,a+96,w,x)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
H= *(*int64)(unsafe.Add(b,uint32(a)+48))
if 0<H{goto g
}
h:B=int32(*(*uint8)(unsafe.Add(b,uint32(a)+47)))
if B==1{goto i
}
b: *(*int32)(unsafe.Add(b,uint32(l5)))= -559038242
D= *(*int32)(unsafe.Add(b,uint32(a)+100))
*(*int32)(unsafe.Add(b,uint32(l3)))=D
E= *(*int32)(unsafe.Add(b,uint32(a)+96))
*(*int32)(unsafe.Add(b,uint32(l2)))=E
e=0
goto d
e:d=7
goto f
g:Fn6484(m,a+96,9187542,5)
b=m.M
z=m.ExcPending
if z!=0{goto a
}
I= *(*int64)(unsafe.Add(b,uint32(a)+48))
Fn6521(m,a+96,I)
b=m.M
A=m.ExcPending
if A!=0{goto a
}
goto h
i:Fn6484(m,a+96,9313203,6)
b=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
goto b
}
func Fn6470(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,c,l,g,n,o,p,h,f,d,e,q,i,r,b int32
var s,j,t,u,v,w,x,y,z,A,B,C,D,E,F,G int64
var H float64
k=m.G0
c=k-16
m.G0=c
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+8
g=2
n=Fn11538(m,l,8805266,c)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
if n== -1{b=g
goto b
}
s= *_i64(a,uint32(c)+8)
j=s-1
if 14<uint64(j){b=g
goto b
}
switch base.I32_wrap_i64(j)-1{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
case 6:goto j
case 7:goto k
case 8:goto l
case 9:goto m
case 10:goto n
case 11:goto o
case 12:goto p
case 13:goto q
default:}
t=int64(*_u32(a,uint32(l2)+112))
*_i64(a,uint32(l1))=t
a:b=4
b: *_i32(a,uint32(l1)+8)=b
m.G0=c+16
return
c:return
p:F= *_i64(a,uint32(l2)+72)
G=base.I64_div_u_s(F,int64(1000))
*_i64(a,uint32(l1))=G
goto a
o:D= *_i64(a,uint32(l2)+64)
E=base.I64_div_u_s(D,int64(1000))
*_i64(a,uint32(l1))=E
goto a
n:C=int64(*_u32(a,uint32(l2)+56))
*_i64(a,uint32(l1))=C
goto a
m:B=int64(*_i32(a,uint32(l2)+48))
*_i64(a,uint32(l1))=B
goto a
g:A=int64(*_i16(a,uint32(l3)+18))
*_i64(a,uint32(l1))=A
goto a
l:z=int64(*_u8(a,uint32(l2)+186))
*_i64(a,uint32(l1))=z
goto a
j:y=int64(*_u8(a,uint32(l2)+185))
*_i64(a,uint32(l1))=y
goto a
f:x=int64(*_i32(a,uint32(l2)+180))
*_i64(a,uint32(l1))=x
goto a
h:w=int64(*_u8(a,uint32(l2)+187))
*_i64(a,uint32(l1))=w
goto a
e:H= *_f64(a,uint32(l2)+32)
*_f64(a,uint32(l1))=H
b=5
goto b
d:f= *_i32(a,uint32(l2)+136)
if f==0{goto r
}
d= *_i32(a,uint32(f)+16)
e=Fn11462(m,(d+28)&-8)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
i=e+20
if d!=0{goto s
}
t: *_i32(a,uint32(l1))=e
r=0
*_u8(a,uint32(i+d))=uint8(r)
b=262
goto b
q:p=int32(*_u8(a,uint32(l2)+116))
if p!=0{goto u
}
h=2
v:b=h
goto b
k:v=int64(*_i32(a,uint32(l2)+124))
*_i64(a,uint32(l1))=v
goto a
i:u=int64(*_i32(a,uint32(l2)+120))
*_i64(a,uint32(l1))=u
goto a
u:h=3
goto v
r:b=1
goto b
s:base.MemoryCopy(m,i,f+20,d)
goto t
}
func Fn7298(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,V,b,W,B,X,C,Y,g,d,D,E,Z,aa,n,o int32
var p,q,ab,ac,F,c,G,ad,ae,H,af,I,ag,J,K,h int32
var ah,L,r,s,t,ai,N,u,O,i,j,P,aj,ak,Q,v int32
var R,w,x,e,al,am,an,ao,y,ap,aq,ar,as,at,au,z int32
var av,k,S,aw int32
var T,ax,f,ay,az,U,aA,aB,A,aC int64
_,_,_=am,at,aA
l=0
V=m.G0
b=V-16
m.G0=b
*_i32(a,uint32(b)+12)=l
*_i64(a,uint32(b))=0
W= *_i32(a,uint32(l0)+28)
if W!=2{goto o
}
C=9
Y=int32(*_u8(a,uint32(l0)+56))
if Y!=7{goto p
}
g=l0- -64
d= *_i32(a,uint32(l0)+48)
D=int32(*_u8(a,uint32(l0)+72))
if D==6{goto q
}
if D==4{goto r
}
E=2
Z=Fn11533(m,g,b+12,b,E)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto s
}
n=g
o=E
p=C
q=28
e:Fn11503(m,p,o,0,q,n)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:m.G0=b+16
return
f:if e==0{goto t
}
ao=int32(*_u8(a,uint32(e)+8))
if ao!=10{goto g
}
y= *_i32(a,uint32(e))
ap= *_i32(a,uint32(y))
if ap!=1{goto h
}
aq=int32(*_u8(a,uint32(y)+16))
if aq!=7{goto g
}
ar= *_i32(a,uint32(y)+8)
if ar==d{goto h
}
g: *_i32(a,uint32(l1)+8)=1
goto b
u:U= *_i64(a,uint32(c)+8)
if U==0{goto v
}
A=U
w:t= *_i32(a,uint32(d)+16)
ai= *_i32(a,uint32(d)+12)
N= *_i32(a,uint32(t+(ai|base.I32_wrap_i64(A))<<2))
if N== -1{goto x
}
u=N+t
O= *_i32(a,uint32(u)+24)
if O==c{w=u
goto i
}
i=u
j=O
y:aC= *_i64(a,uint32(i)+16)
if aC!=A{goto c
}
if j==0{goto c
}
P= *_i32(a,uint32(j)+16)
aj= *_i32(a,uint32(c)+16)
if P!=aj{goto c
}
ak=Fn37983(m,j+20,c+20,P)
a=m.M
if ak==0{w=i
goto i
}
c:Q= *_i32(a,uint32(i)+12)
if Q== -1{goto z
}
v=Q+t
R= *_i32(a,uint32(v)+24)
if R!=c{i=v
j=R
goto y
}
w=v
i:x=w
j:e=x
goto f
k:G=0
ad=int32(*_u8(a,uint32(d)+8))
if ad&4!=0{goto A
}
I= *_i32(a,uint32(d)+16)
ag= *_i32(a,uint32(d)+12)
J= *_i32(a,uint32(I+(ag|base.I32_wrap_i64(f))<<2))
if J== -1{r=G
goto d
}
K=J
B:h=K+I
az= *_i64(a,uint32(h)+16)
if az!=f{goto l
}
ah= *_i32(a,uint32(h)+24)
if ah!=0{goto l
}
s=h
m:e=s
goto f
n:if c!=0{goto u
}
ax= *_i64(a,uint32(b))
f=ax
goto k
q:F= *_i32(a,uint32(g))
*_i32(a,uint32(b)+12)=F
c=F
goto n
s:ac= *_i32(a,uint32(b)+12)
c=ac
goto n
o:B=2
Fn11502(m,B,B)
a=m.M
X=m.ExcPending
if X==0{n=l
o=l
p=1
q=0
goto e
}
a:return
p:n=l0+48
o=1
p=C
q=6
goto e
r: *_i32(a,uint32(b)+12)=0
T= *_i64(a,uint32(g))
*_i64(a,uint32(b))=T
f=T
goto k
d:s=r
goto m
A:ay=int64(*_u32(a,uint32(d)+20))
if uint64(f)<uint64(ay){goto C
}
D:s=0
goto m
C:ae= *_i32(a,uint32(d)+16)
H=ae+base.I32_wrap_i64(f)<<4
af=int32(*_u8(a,uint32(H)+8))
if af!=0{r=H
goto d
}
goto D
E:r=G
goto d
l:L= *_i32(a,uint32(h)+12)
if L!= -1{K=L
goto B
}
goto E
v:aA=Fn13772(m,c)
a=m.M
aB= *_i64(a,uint32(c)+8)
A=aB
goto w
x:x=0
goto j
z:x=0
goto j
t:al= *(*int32)(unsafe.Add(a,_consts[48]))
am=Fn11970(m,al,9001908,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
h:as= *(*int32)(unsafe.Add(a,_consts[49]))
at=Fn11547(m,l1,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
z= *_i32(a,uint32(e))
av= *_i32(a,uint32(e)+4)
k= *_i32(a,uint32(l1))
S= *_i32(a,uint32(e)+8)
*_i32(a,uint32(k-24))=S
*_i32(a,uint32(k-28))=av
*_i32(a,uint32(k-32))=z
if S&65280!=0{goto F
}
G: *_i32(a,uint32(k-8))=0
goto b
F:aw= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aw+1
goto G
}
func Fn7449(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,c,t,u,v,g,e,w,h,i,f,x,y,j int32
var z,A,k,B,d,C,l,n,D,o,E,b,F,p,G,H int32
var I,J,K,L,N int64
q=m.G0
r=m.G4
if q-r<65536{goto b
}
s=m.G0
c=s-384
m.G0=c
base.MemoryFill(m,c+8,int32(0),int32(376))
t= *(*int32)(unsafe.Add(a,_consts[50]))
u=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,8690109,5,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=0
*_i32(a,uint32(c)+368)=g
*_i32(a,uint32(c)+288)=23768808
*_i32(a,uint32(c)+12)=u
e=Fn11597(m,c+8,g,536879136)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[51]))=e
*_i32(a,uint32(e)+292)=5676
h=27997308
*_i32(a,uint32(e)+280)=h
base.MemoryCopy(m,h,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[52]))=5677
*(*int32)(unsafe.Add(a,_consts[53]))=5678
i=32
*(*int32)(unsafe.Add(a,_consts[54]))=i
*(*int32)(unsafe.Add(a,_consts[55]))=207
f=0
*(*int32)(unsafe.Add(a,_consts[56]))=f
x= *(*int32)(unsafe.Add(a,_consts[57]))
y=Fn13251(m,x,8902735,11)
a=m.M
j= *_i32(a,uint32(y))
z= *(*int32)(unsafe.Add(a,_consts[58]))
A= *_i32(a,uint32(z)+336)
k=2
B=int32(*_u8(a,uint32(j)))
d=Fn11708(m,j+i,A,k,base.B2i32(B!=k),f,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[58]))
n= *_i32(a,uint32(l)+356)
*_i32(a,uint32(d)+40)=n
D= *_i32(a,uint32(n)+4)
if D&64!=0{goto c
}
o=262
d: *_i32(a,uint32(d)+48)=o
E= *_i32(a,uint32(l)+340)
*_i32(a,uint32(d)+32)=E
b=Fn11413(m,64)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+16)=40
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
p=0
*_u8(a,uint32(b)+60)=uint8(p)
I= *(*int64)(unsafe.Add(a,_consts[59]))
*_i64(a,uint32(b)+20)=I
J= *(*int64)(unsafe.Add(a,_consts[60]))
*_i64(a,uint32(b)+28)=J
K= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(b)+36)=K
L= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(b)+44)=L
N= *(*int64)(unsafe.Add(a,_consts[63]))
*_i64(a,uint32(b)+52)=N
*_i32(a,uint32(d)+64)=b
*_i32(a,uint32(d)+72)=262
G= *(*int32)(unsafe.Add(a,_consts[58]))
H= *_i32(a,uint32(G)+112)
*_i32(a,uint32(d)+56)=H
m.G0=c+384
return p
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:o=6
goto d
}
func Fn7817(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var c,b,s,e,t,f,u,v,k,g,l,w,x,d,y,z int32
var h,A,B,C,n,D,o,E,F,G,H,p,I,q,J,K int32
var i,L,r,N,O,P int32
var Q float64
var R,S,T,j int64
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+56)=1
s=int32(*_u8(a,uint32(l0)+8))
if s==4{i=l0
goto b
}
e= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+56)=e
t= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+52)=t
f= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+48)=f
if e&65280!=0{goto i
}
k=e
j:g=c+ -16
l=k&255
switch l-4{case 0:i=g
goto b
case 1:goto c
case 2,4:goto k
default:}
*_i32(a,uint32(b))=8921908
Fn7818(m,l1,8635152,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d:j=0
e:Fn13803(m,c+-16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
m.G0=b- -64
return j
f: *_i32(a,uint32(b)+16)=r+20
Fn7818(m,l1,9571510,c+-48)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto d
l:L= *_i32(a,uint32(b)+48)
r=L
goto f
b:T= *_i64(a,uint32(i))
j=T
goto e
i:u= *_i32(a,uint32(f))
*_i32(a,uint32(f))=u+1
v=int32(*_u8(a,uint32(b)+56))
k=v
goto j
m:H=int32(*_u8(a,uint32(b)+57))
if H==0{goto g
}
p= *_i32(a,uint32(b)+48)
I= *_i32(a,uint32(p))
q=I-1
*_i32(a,uint32(p))=q
if q!=0{goto g
}
J= *_i32(a,uint32(b)+48)
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g: *_i32(a,uint32(b)+56)=4
S= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+48)=S
i=g
goto b
c:Fn13640(m,c+-16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
R= *_i64(a,uint32(g))
j=R
goto e
k:if l==6{goto n
}
w=Fn13648(m,c+-16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{*_i32(a,uint32(l1)+56)=1
goto d
}
n:d= *_i32(a,uint32(b)+48)
y=int32(*_i8(a,uint32(d)+20))
if 57<y{r=d
goto f
}
z= *_i32(a,uint32(d)+16)
h=0
A=Fn13637(m,d+20,z,c+-24,c+-32,h,h,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
switch A-4{case 0:goto m
case 1:goto o
default:goto l
}
a:return 0
o:C=int32(*_u8(a,uint32(b)+57))
if C==0{goto h
}
n= *_i32(a,uint32(b)+48)
D= *_i32(a,uint32(n))
o=D-1
*_i32(a,uint32(n))=o
if o!=0{goto h
}
E= *_i32(a,uint32(b)+48)
Fn11415(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h: *_i32(a,uint32(b)+56)=5
Q= *_f64(a,uint32(b)+32)
*_f64(a,uint32(b)+48)=Q
goto c
}
func Fn7869(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,q,r,s,d,t,u,e,c,v,g int32
var w int32
var h,i,j,x,y,f int64
k=m.G0
b=k-112
m.G0=b
*_i64(a,uint32(b)+88)=0
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+64)=b+104
*_i32(a,uint32(b)+68)=b+96
*_i32(a,uint32(b)+72)=b+88
n=Fn11538(m,l,8784345,b- -64)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
h= *_i64(a,uint32(b)+104)
if uint64(h-2147483648)<=18446744069414584319{goto e
}
i= *_i64(a,uint32(b)+96)
if uint64(i-2147483648)<=18446744069414584319{goto f
}
j= *_i64(a,uint32(b)+88)
if uint64(j-2147483648)<=18446744069414584319{goto g
}
if j<0{goto h
}
d=Fn7866(m,base.I32_wrap_i64(h),base.I32_wrap_i64(i))
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if d==0{goto i
}
e= *_i32(a,uint32(d))
f= *_i64(a,uint32(b)+88)
c= *_i32(a,uint32(d)+4)
if c==0{goto c
}
v=base.I32_div_u_s(e^-1,c)
if f<=base.I64_extend_i32_u(v){goto j
}
d:Fn11511(m,3,8959646,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+112
return
a:return
e: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,1,9101494,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
f: *_i64(a,uint32(b)+16)=9223372034707292160
Fn11511(m,2,9101494,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
g: *_i64(a,uint32(b)+32)=9223372034707292160
Fn11511(m,3,9101494,b+32)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
h:Fn11511(m,3,9434711,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
i:x= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+48)=x
y= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+56)=y
Fn13880(m,9030054,b+48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=(base.I64_extend_i32_u(e)+f*base.I64_extend_i32_u(c)+3)&4294967292+12
goto b
j:g=c*base.I32_wrap_i64(f)+e
if uint32(g)<=uint32((g+3)&-4+12){goto c
}
goto d
goto d
}
func Fn8125(m*base.Module,l0 int32)int32{a:=m.M
var e,F,b,G,H,r,I,J,l,K,s,n,o,p,L,k int32
var t,u,v,w,c,h,N,x,O,y,P,f,Q,R,z,S int32
var T,g,A,B,C,U,V,W,X,D,Y,q,i,j,Z,E int32
var aa,d int32
e=0
F=m.G0
b=F-16
m.G0=b
G= *_i32(a,uint32(l0)+16)
if G!=0{d=e
goto a
}
H= *_i32(a,uint32(l0)+20)
switch H{case 0,2:goto f
case 1:goto g
default:d=e
}
a:m.G0=b+16
return d
g:J=47
*_u8(a,uint32(b)+11)=uint8(J)
l= *_i32(a,uint32(l0)+40)
if l==0{goto c
}
K= *_i32(a,uint32(l))
if K!=23672768{goto c
}
s=0
*_i32(a,uint32(b)+12)=s
n=b+12
o= *_i32(a,uint32(l)+4)
if o==s{goto d
}
p= *_i32(a,uint32(o)+56)
if p==0{goto d
}
if n==0{v=p
goto h
}
L= *_i32(a,uint32(o)+60)
t=L
u=p
i: *_i32(a,uint32(n))=t
v=u
h:w=v
j:c= *_i32(a,uint32(b)+12)
if c==0{goto k
}
h=Fn11462(m,(c+28)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i32(a,uint32(h)+16)=c
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
x=h+20
if c!=0{goto l
}
m:O=0
*_u8(a,uint32(c+x))=uint8(O)
y=l0+68
P=Fn37997(m,y)
a=m.M
g=h
A=c
B=y
C=P
n:U=Fn13786(m,g+20,A,b+11,1,B,C)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
*_i32(a,uint32(l0)+16)=U
W=int32(*_u8(a,uint32(g)+4))
if W&64!=0{d=e
goto a
}
X= *_i32(a,uint32(g))
D=X-1
*_i32(a,uint32(g))=D
if D!=0{d=e
goto a
}
Fn11415(m,g)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
d=e
goto a
f:r=0
Fn13876(m,r,9022530,r)
a=m.M
I=m.ExcPending
if I==0{d= -1
goto a
}
b:return 0
e:i=Fn37997(m,q)
a=m.M
j=Fn11462(m,(i+28)&-8)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
E=j+20
if i!=0{goto o
}
p: *_i32(a,uint32(l0)+16)=j
aa=0
*_u8(a,uint32(i+E))=uint8(aa)
d=e
goto a
c:f= *_i32(a,uint32(l0)+8)
if f==0{goto q
}
Q=int32(*_u8(a,uint32(f)+4))
if Q&64==0{goto r
}
s:z=l0+68
S=Fn37997(m,z)
a=m.M
T= *_i32(a,uint32(f)+16)
g=f
A=T
B=z
C=S
goto n
d:k=0
if n==k{w=k
goto j
}
t=k
u=k
goto i
k:q=l0+68
goto e
l:base.MemoryCopy(m,x,w,c)
goto m
q:q=l0+68
goto e
r:R= *_i32(a,uint32(f))
*_i32(a,uint32(f))=R+1
goto s
o:base.MemoryCopy(m,E,q,i)
goto p
}
func Fn8188(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,b,e,q,r,s,t,u,g,v,h,w,i,x,y int32
var z,j,k,A,B,C,l,n,D,o,E,F,G,H,I,f int32
var J,K,L,p,N int32
d=0
c=m.G0
b=c+ -64
m.G0=b
e= *_i32(a,uint32(l0)+16)
q=int32(*_i8(a,uint32(e-4059)))
r=int32(*_i8(a,uint32(e-4060)))
*_i32(a,uint32(b)+60)=d
*_i32(a,uint32(b)+56)=d
*_i32(a,uint32(b)+52)=d
*_i32(a,uint32(b)+48)=d
*_i32(a,uint32(b)+44)=d
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(b)+36)=d
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -16
*_i32(a,uint32(c+-44))=c+ -24
*_i32(a,uint32(c+-40))=c+ -28
*_i32(a,uint32(b))=c+ -20
*_i32(a,uint32(b)+4)=c+ -4
*_i32(a,uint32(b)+8)=c+ -12
*_i32(a,uint32(b)+12)=c+ -8
t=Fn11538(m,s,9207451,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
g=e-4128
v= *_i32(a,uint32(g))
if v==0{goto c
}
i= *_i32(a,uint32(b)+60)
if i!=0{goto d
}
j=r
e:k= *_i32(a,uint32(b)+56)
if k!=0{goto f
}
l=q
g:n= *_i32(a,uint32(b)+40)
if n==0{goto h
}
H=Fn8842(m,n,4)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f=H
i:if f== -500{goto b
}
J= *_i32(a,uint32(g))
K= *_i32(a,uint32(b)+44)
L= *_i32(a,uint32(b)+36)
p=Fn8844(m,J,K,j,l,f,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if p<0{goto j
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(p)
b:m.G0=b- -64
return
a:return
c:h=0
Fn13876(m,h,9022530,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
d:x= *_i32(a,uint32(b)+52)
if x==1{z=int32(*_i8(a,uint32(i)))
j=z
goto e
}
Fn11511(m,2,8660953,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f:A= *_i32(a,uint32(b)+48)
if A==1{C=int32(*_i8(a,uint32(k)))
l=C
goto g
}
Fn11511(m,3,8660953,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
h:D=int32(*_u8(a,uint32(e-4052)))
if D==1{goto k
}
l:G= *_i32(a,uint32(e-4056))
f=G
goto i
k:o=0
Fn10898(m,o,8192,9555068,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[64]))
if F!=0{goto b
}
goto l
j: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn8320(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,b,g,u,v,w,k,x,y,e,z,d,A,B,C,D int32
var E,F,h,G,l,H,i,j,I,J,c,K,L,N,O,n int32
var P,Q,o,R,p,S,T,U,V,W,X,Y,q,Z,r,aa int32
var ab,f,s,ac int64
_,_=U,W
t=m.G0
b=t-48
m.G0=b
g=l1-16
u= *_i32(a,uint32(l1)+12)
if 1073741824<=uint32(u){goto d
}
k= *_i32(a,uint32(l1)+24)
if k!=0{e=k
goto b
}
x=Fn13538(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=x
b:z= *_i32(a,uint32(e)+24)
d=Fn13257(m,z+3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn13322(m,d,e,1836)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+40)=4
ab=int64(*_i32(a,uint32(l1-12)))
*_i64(a,uint32(b)+32)=ab
Fn8291(m,l0,8577833,5,d,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(g))
E= *_i32(a,uint32(D)+20)
*_i32(a,uint32(b)+40)=E&1|2
Fn8291(m,l0,9034559,11,d,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h=Fn13254(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=h
l= *_i32(a,uint32(g))
H= *_i32(a,uint32(l)+16)
if H!=0{goto e
}
f:Fn8291(m,l0,8695643,4,d,b+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
m.G0=b+48
return d
d:v=Fn13497(m,l1)
a=m.M
w=m.ExcPending
if w==0{e=v
goto b
}
a:return 0
e:i=l
j=0
f=0
g:I= *_i32(a,uint32(i))
J= *_i32(a,uint32(i)+28)
c=I+J*j
K= *(*int32)(unsafe.Add(a,_consts[65]))
if K==l0{goto h
}
W=Fn13303(m,h,f,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=int32(*_u8(a,uint32(c)+9))
if Y==0{goto c
}
q= *_i32(a,uint32(c))
Z= *_i32(a,uint32(q))
*_i32(a,uint32(q))=Z+1
c:s=f+1
r= *_i32(a,uint32(g))
ac=int64(*_u32(a,uint32(r)+16))
if uint64(s)<uint64(ac){i=r
j=j+1
f=s
goto g
}
goto f
h:L=Fn13254(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=L
O=int32(*_u8(a,uint32(c)+9))
if O!=0{goto i
}
j:Fn11557(m,b,9147760,4,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
o=c+16
R=int32(*_u8(a,uint32(c)+25))
if R!=0{goto k
}
l:Fn11557(m,b,8396805,8,o)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn13303(m,h,f,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto c
i:n= *_i32(a,uint32(c))
P= *_i32(a,uint32(n))
*_i32(a,uint32(n))=P+1
goto j
k:p= *_i32(a,uint32(o))
S= *_i32(a,uint32(p))
*_i32(a,uint32(p))=S+1
goto l
}
func Fn8549(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,j,Y,D,Z,k,aa,l,ab,ac,E,n,ad,o,p int32
var d,q,ae,F,af,r,ag,s,ah,ai,G,t,aj,u,v,e int32
var ak,w,x,y,H,al,I,am,J,z,K,A,L,N,O,P int32
var B,f,Q,R,g,S,T,C,h,U,V,i,W,X int64
c=m.G0
b=c+ -64
m.G0=b
j= *_i32(a,uint32(l0)+24)
if j!=0{goto c
}
D=c+ -12
B= *_i64(a,uint32(l0)+16)
if B<0{goto d
}
ac=0
*_u8(a,uint32(b)+52)=uint8(ac)
g=B
E=D
e:n=E-1
S=10
T=base.I64_div_u_s(g,S)
ad=base.I32_wrap_i64(g-T*S)|48
*_u8(a,uint32(n))=uint8(ad)
if 9<uint64(g){g=T
E=n
goto e
}
o=n
f:p=o
d=D-o
g:q= *_i32(a,uint32(l1)+24)
if q!=0{goto h
}
F=c+ -44
C= *_i64(a,uint32(l1)+16)
if C<0{goto i
}
ai=0
*_u8(a,uint32(b)+20)=uint8(ai)
i=C
G=F
j:t=G-1
W=10
X=base.I64_div_u_s(i,W)
aj=base.I32_wrap_i64(i-X*W)|48
*_u8(a,uint32(t))=uint8(aj)
if 9<uint64(i){i=X
G=t
goto j
}
u=t
k:v=u
e=F-u
l:if p==v{goto m
}
ak=base.B2i32(uint32(d)<uint32(e))
if uint32(d)<uint32(e){goto n
}
w=e
o:if w==0{goto a
}
x=p
y=v
H=w
p:al=int32(*_u8(a,uint32(x)))
I=int32(*_u8(a,uint32(al)+uint32(_consts[66])))
am=int32(*_u8(a,uint32(y)))
J=int32(*_u8(a,uint32(am)+uint32(_consts[66])))
if I==J{goto q
}
A=I-J
b:m.G0=b- -64
L=0-A
if L!=0{goto r
}
N= *_i32(a,uint32(l0)+12)
O= *_i32(a,uint32(l1)+12)
P=base.B2i32(uint32(O)<uint32(N))-base.B2i32(uint32(N)<uint32(O))
s:return P
c:Y= *_i32(a,uint32(j)+16)
p=j+20
d=Y
goto g
d:Z=0
*_u8(a,uint32(b)+52)=uint8(Z)
f=0-B
k=c+ -13
t:Q=10
R=base.I64_div_u_s(f,Q)
aa=base.I32_wrap_i64(f-R*Q)|48
*_u8(a,uint32(k))=uint8(aa)
l=k-1
if 9<uint64(f){f=R
k=l
goto t
}
ab=45
*_u8(a,uint32(l))=uint8(ab)
o=l
goto f
h:ae= *_i32(a,uint32(q)+16)
v=q+20
e=ae
goto l
i:af=0
*_u8(a,uint32(b)+20)=uint8(af)
h=0-C
r=c+ -45
u:U=10
V=base.I64_div_u_s(h,U)
ag=base.I32_wrap_i64(h-V*U)|48
*_u8(a,uint32(r))=uint8(ag)
s=r-1
if 9<uint64(h){h=V
r=s
goto u
}
ah=45
*_u8(a,uint32(s))=uint8(ah)
u=s
goto k
m:A=0
goto b
a:A=base.B2i32(uint32(e)<uint32(d))-ak
goto b
n:w=d
goto o
q:z=1
K=H-z
if K!=0{x=x+z
y=y+z
H=K
goto p
}
goto a
r:P=L
goto s
}
func Fn8726(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,ab,b,s,t,ac,e,ad,u,v,ae,w,c,af,ag,x int32
var y,z,f,A,B,C,D,E,ah,g,h,i,j,ai,k,aj int32
var ak,al,am,an,ao,l,ap,F,aq,G,ar,H,n,I,as,J int32
var at,K,au,L,o,N,av,O,aw,P,ax,Q,p,R,ay,S int32
var az,T,aA,U,q,V,aB,W,aC,X,aD,Y,r,Z,aE,aF int32
var aG,aH,aI,aa,aJ int32
d=0
ab=m.G0
b=ab-32
m.G0=b
s= *_i32(a,uint32(l0)+28)
if uint32(s-3)<=4294967293{goto j
}
e=l0+48
ad=int32(*_u8(a,uint32(l0)+56))
if ad!=6{goto k
}
w= *_i32(a,uint32(e))
if w!=0{c=w
goto d
}
z=0
l:f=z+20
A=0
if s==1{k=A
goto c
}
B=int32(*_u8(a,uint32(l0)+72))
if B==3{goto m
}
C=2
if B==C{k=A
goto c
}
D=l0- -64
E=Fn11523(m,D,2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if E!=2{goto n
}
g=9
h=D
i=2
j=C
e:Fn11503(m,g,i,0,j,h)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b:m.G0=b+32
return
o:aa=0
Fn13876(m,aa,8663968,aa)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
f:ap= *(*int32)(unsafe.Add(a,_consts[67]))
F=Fn13251(m,ap,8489132,17)
a=m.M
if F!=0{goto p
}
n=0
q:if n!=0{goto r
}
I=0
s: *_i32(a,uint32(b)+16)=I
as= *(*int32)(unsafe.Add(a,_consts[67]))
J=Fn13251(m,as,8497028,17)
a=m.M
if J!=0{goto t
}
o=0
u:if o!=0{goto v
}
N=0
w: *_i32(a,uint32(b)+20)=N
av= *(*int32)(unsafe.Add(a,_consts[67]))
O=Fn13251(m,av,8792260,14)
a=m.M
if O!=0{goto x
}
p=0
y:if p!=0{goto z
}
R=0
A: *_i32(a,uint32(b)+12)=R
ay= *(*int32)(unsafe.Add(a,_consts[67]))
S=Fn13251(m,ay,8997949,17)
a=m.M
if S!=0{goto B
}
q=0
C:if q!=0{goto D
}
V=0
E: *_i32(a,uint32(b)+28)=V
aB= *(*int32)(unsafe.Add(a,_consts[67]))
W=Fn13251(m,aB,8847650,16)
a=m.M
if W!=0{goto F
}
r=0
G:if r!=0{goto H
}
Z=0
I: *_i32(a,uint32(b)+24)=Z
aE=Fn13482(m,f,b+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE== -1{goto J
}
if l!=0{goto K
}
*_i32(a,uint32(l1)+8)=3
goto b
g:an=Fn10972(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto o
}
l=1
goto f
h: *_i32(a,uint32(l1)+8)=2
goto b
m:al=Fn10881(m,f)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto g
}
goto h
c:aj=Fn10881(m,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto h
}
if k!=0{goto g
}
l=0
goto f
n:k=base.B2i32(E!=0)
goto c
j:t=1
Fn11502(m,t,2)
a=m.M
ac=m.ExcPending
if ac==0{g=t
h=d
i=d
j=d
goto e
}
a:return
i:g=y
h=e
i=x
j=16
goto e
d:af= *_i32(a,uint32(c)+16)
ag=Fn37997(m,c+20)
a=m.M
if af==ag{z=c
goto l
}
x=1
y=9
goto i
k:u=1
v=Fn11520(m,e,u)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if v!=0{c=v
goto d
}
x=u
y=9
goto i
p:aq= *_i32(a,uint32(F))
G= *_i32(a,uint32(aq+20))
ar= *(*int32)(unsafe.Add(a,_consts[8]))
if G!=0{goto L
}
H=ar
M:n=H
goto q
L:H=G
goto M
r:I=n+20
goto s
t:at= *_i32(a,uint32(J))
K= *_i32(a,uint32(at+20))
au= *(*int32)(unsafe.Add(a,_consts[8]))
if K!=0{goto N
}
L=au
O:o=L
goto u
N:L=K
goto O
v:N=o+20
goto w
x:aw= *_i32(a,uint32(O))
P= *_i32(a,uint32(aw+20))
ax= *(*int32)(unsafe.Add(a,_consts[8]))
if P!=0{goto P
}
Q=ax
Q:p=Q
goto y
P:Q=P
goto Q
z:R=p+20
goto A
B:az= *_i32(a,uint32(S))
T= *_i32(a,uint32(az+20))
aA= *(*int32)(unsafe.Add(a,_consts[8]))
if T!=0{goto R
}
U=aA
S:q=U
goto C
R:U=T
goto S
D:V=q+20
goto E
F:aC= *_i32(a,uint32(W))
X= *_i32(a,uint32(aC+20))
aD= *(*int32)(unsafe.Add(a,_consts[8]))
if X!=0{goto T
}
Y=aD
U:r=Y
goto G
T:Y=X
goto U
H:Z=r+20
goto I
J:if l!=0{goto V
}
W: *_i32(a,uint32(l1)+8)=2
goto b
V:Fn10966(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto W
K:Fn10971(m,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn10969(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
goto b
}
func Fn8744(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,w,b,x,y,z,A,n,B,o,g,C,h,D,p,E int32
var F,G,d,q,H,i,e,j,I,J,k,r,K,s,L,t int32
var c,N,u,O,P,v,Q int32
var f int64
l=0
w=m.G0
b=w-112
m.G0=b
f=0
*_i64(a,uint32(b)+104)=f
*_i64(a,uint32(b)+96)=f
*_i64(a,uint32(b)+88)=f
*_i64(a,uint32(b)+80)=f
*_i32(a,uint32(b)+28)=l
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+104
*_i32(a,uint32(b))=b+32
*_i32(a,uint32(b)+4)=b+80
*_i32(a,uint32(b)+8)=b+28
y=Fn11538(m,x,9511161,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!= -1{goto c
}
d:m.G0=b+112
return
a:return
c:A= *_i32(a,uint32(b)+80)
if A==28090144{goto e
}
f:g= *_i32(a,uint32(b)+92)
if g!=0{goto g
}
h:h= *_i32(a,uint32(b)+96)
if h!=0{goto i
}
j:p= *_i32(a,uint32(b)+104)
if p==0{goto b
}
E=Fn11465(m,p,16,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+100)=E
G= *_i32(a,uint32(b)+104)
if G==0{goto b
}
d=4
q=l
k:H= *_i32(a,uint32(b)+28)
i=H+d
e=4
j= *_i32(a,uint32(i-e))
I= *_i32(a,uint32(i))
J= *_i32(a,uint32(b)+100)
k=J+d
r= *_i32(a,uint32(i+e))
*_i32(a,uint32(k+e))=r
*_i32(a,uint32(k))=I
*_i32(a,uint32(k-e))=j
if r&65280!=0{goto l
}
m:s=q+1
L= *_i32(a,uint32(b)+104)
if uint32(s)<uint32(L){d=d+16
q=s
goto k
}
b:t= *(*int32)(unsafe.Add(a,_consts[68]))
if t!=0{goto n
}
c=Fn11437(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[68]))=c
u=0
*_u8(a,uint32(c)+20)=uint8(u)
*_i32(a,uint32(c)+16)=6650
*_i32(a,uint32(c)+12)=32
*_i32(a,uint32(c)+8)=u
*_i64(a,uint32(c))=0
Fn11029(m,6651)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[68]))
v=P
o:Fn13516(m,v,b+80)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto d
e:n=Fn11446(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
o= *_i32(a,uint32(b)+80)
base.MemoryCopy(m,n,o,int32(156))
*_i32(a,uint32(o)+8)=0
*_i32(a,uint32(b)+80)=n
goto f
g:C= *_i32(a,uint32(g))
*_i32(a,uint32(g))=C+1
goto h
i:D= *_i32(a,uint32(h))
*_i32(a,uint32(h))=D+1
goto j
l:K= *_i32(a,uint32(j))
*_i32(a,uint32(j))=K+1
goto m
n:v=t
goto o
}
func Fn8752(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,D,b,h,t,E,e,F,u,v,G,w,f,H,I,c int32
var x,y,z,A,B,J,i,j,K,C,L,N,k,l,n,o int32
var p,q,r,O,P,Q,R,s,S,T,U,V,W,X,Y,Z int32
var aa,ab int32
var ac,d int64
g=0
D=m.G0
b=D-48
m.G0=b
*_i64(a,uint32(b)+40)=0
h= *_i32(a,uint32(l0)+28)
if uint32(h-4)<=4294967292{goto j
}
e=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F!=6{goto k
}
w= *_i32(a,uint32(e))
if w!=0{f=w
goto d
}
c=0
l:x=1
if h==x{goto m
}
y=int32(*_u8(a,uint32(l0)+72))
if y==3{i=x
goto e
}
z=2
if y!=z{goto n
}
i=0
e:if h!=3{goto b
}
j=l0+80
K=int32(*_u8(a,uint32(l0)+88))
if K==4{goto o
}
C=3
L=Fn11526(m,j,b+40,C)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto b
}
k=j
l=C
n=0
f:o=9
p=k
q=n
r=l
g:Fn11503(m,o,r,0,q,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
h:m.G0=b+48
return
c:d=0
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
S=int32(*_u8(a,uint32(c)+4))
if S&64==0{goto p
}
q: *_i32(a,uint32(b)+20)=c
U=Fn13254(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=U
W= *_i32(a,uint32(b)+40)
X=Fn13390(m,b,0,W,s,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X== -1{goto r
}
s:Fn13768(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto h
t:if i==0{s=6654
goto c
}
*(*int32)(unsafe.Add(a,_consts[69]))=0
s=6655
goto c
i:Fn11516(m,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto h
b:Q= *_i32(a,uint32(c)+16)
if Q!=0{goto t
}
goto i
m:P= *_i32(a,uint32(c)+16)
if P==0{goto i
}
s=6654
goto c
j:t=1
Fn11502(m,t,3)
a=m.M
E=m.ExcPending
if E==0{o=t
p=g
q=g
r=g
goto g
}
a:return
d:H= *_i32(a,uint32(f)+16)
I=Fn37997(m,f+20)
a=m.M
if H==I{c=f
goto l
}
k=e
l=1
n=16
goto f
k:u=1
v=Fn11520(m,e,u)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if v!=0{f=v
goto d
}
k=e
l=u
n=16
goto f
n:A=l0- -64
B=Fn11523(m,A,2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if B!=2{i=base.B2i32(B!=0)
goto e
}
o=9
p=A
q=z
r=2
goto g
o:ac= *_i64(a,uint32(j))
*_i64(a,uint32(b)+40)=ac
goto b
p:T= *_i32(a,uint32(c))
*_i32(a,uint32(c))=T+1
goto q
r:Z= *_i32(a,uint32(l1))
Fn13315(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto s
}
func Fn8849(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,ad,b,A,ae,g,af,B,C,ag,D,ah,h,E,ai,F int32
var G,i,aj,H,I,ak,J,al,j,K,am,L,N,u,an,O int32
var ao,ap,aq,ar,P,v,k,c,as,d,Q,l,w,n,x,R int32
var S,e,o,at,T,y,z,au,p,U,av,V,aw,f,W,X int32
var Y,q,r,s,Z,aa,ab,ac,ax int32
var ay int64
t=0
ad=m.G0
b=ad-32
m.G0=b
*_i64(a,uint32(b)+24)=0
A= *_i32(a,uint32(l0)+28)
if A&-2!=2{goto m
}
g=l0+48
af=int32(*_u8(a,uint32(l0)+56))
if af!=6{goto n
}
D= *_i32(a,uint32(g))
if D!=0{h=D
goto f
}
ah= *_i32(a,16)
F=0
G=ah
o:i=l0- -64
aj=int32(*_u8(a,uint32(l0)+72))
if aj!=6{goto p
}
J= *_i32(a,uint32(i))
if J!=0{j=J
goto g
}
al= *_i32(a,16)
L=0
N=al
q:if A==2{goto c
}
u=l0+80
an=int32(*_u8(a,uint32(l0)+88))
if an==4{goto r
}
O=3
ao=Fn11526(m,u,b+24,O)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{goto c
}
q=u
r=O
s=0
d:Z=q
aa=s
ab=r
ac=9
s:Fn11503(m,ac,ab,0,aa,Z)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e:m.G0=b+32
return
m:Fn11502(m,2,3)
a=m.M
ae=m.ExcPending
if ae==0{Z=t
aa=t
ab=t
ac=1
goto s
}
a:return
h:q=X
r=Y
s=16
goto d
f:E= *_i32(a,uint32(h)+16)
ai=Fn37997(m,h+20)
a=m.M
if E==ai{F=h
G=E
goto o
}
q=g
r=1
s=16
goto d
n:B=1
C=Fn11520(m,g,B)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if C!=0{h=C
goto f
}
X=g
Y=B
goto h
g:K= *_i32(a,uint32(j)+16)
am=Fn37997(m,j+20)
a=m.M
if K==am{L=j
N=K
goto q
}
q=i
r=2
s=16
goto d
p:H=2
I=Fn11520(m,i,H)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if I==0{X=i
Y=H
goto h
}
j=I
goto g
c:if 4096<=uint32(N){goto t
}
if 4096<=uint32(G){goto u
}
P=20
v=F+P
k=L+P
c= *_i32(a,uint32(b)+24)
as=m.G0
d=as-16
m.G0=d
Q=c&8
if c&1!=0{goto v
}
if Q==0{goto i
}
p=0
w:U=int32(*_u8(a,uint32(k+p)))
if U!=47{goto x
}
av=Fn37913(m,v,-1,k,p,c)
a=m.M
if av!=0{goto j
}
f=0
b:m.G0=d+16
if f!=0{goto y
}
W=3
z: *_i32(a,uint32(l1)+8)=W
goto e
r:ay= *_i64(a,uint32(u))
*_i64(a,uint32(b)+24)=ay
goto c
t: *_i32(a,uint32(b))=4096
Fn10898(m,0,2,8554073,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto e
u: *_i32(a,uint32(b)+16)=4096
Fn10898(m,0,2,8554013,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto e
v:l=v
w=k
A:n=0
B:x=w+n
R=int32(*_u8(a,uint32(x)))
if R!=0{goto C
}
S=0
D:if S!=0{goto E
}
e=l
F:o=Fn37912(m,e,-1,d+12,c)
a=m.M
if o==0{goto k
}
if o==47{goto k
}
at= *_i32(a,uint32(d)+12)
e=e+at
goto F
C:S=base.B2i32(R!=47)
goto D
E:n=n+1
goto B
G:T=int32(*_i8(a,uint32(x)))
if o==T{goto l
}
y=0
if base.B2i32(Q==y)|base.B2i32(T==y)==y{goto l
}
f=1
goto b
k:goto G
l:z=Fn37913(m,l,e-l,w,n,c)
a=m.M
if o==0{f=z
goto b
}
if z!=0{f=z
goto b
}
au= *_i32(a,uint32(d)+12)
l=e+au
w=x+1
goto A
i:V= -1
aw=Fn37913(m,v,V,k,V,c)
a=m.M
f=aw
goto b
j:p=p+1
goto w
x:if U==0{goto i
}
goto j
y:W=2
goto z
}
func Fn8959(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,L,c,h,q,N,l,O,P,r,s,Q,n,g,o,R int32
var t,S,T,p,u,v,w,U,V,d,x,y,z,A,B,W int32
var i,j,k,C,D,E,F,X,b,e,G,Y,H,Z,I,J int32
var aa,ab,K int32
var ac int64
f=0
L=m.G0
c=L-16
m.G0=c
*_i64(a,uint32(c)+8)=11
h= *_i32(a,uint32(l0)+28)
if uint32(h-5)<=4294967291{goto h
}
l=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==6{goto i
}
r=1
s=Fn11520(m,l,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if s!=0{n=s
goto d
}
i=l
j=4
k=r
c:C=9
D=i
E=j
F=k
j:Fn11503(m,C,F,0,E,D)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e:m.G0=c+16
return
b:G= *_i32(a,uint32(n)+16)
if G==0{goto k
}
H=20
Z= *_i32(a,uint32(c)+8)
if b!=0{goto l
}
I=0
m:J=Fn8957(m,n+H,G,l2,Z,I,e,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1))=J
ab= *_i32(a,uint32(J)+4)
if ab&64!=0{goto n
}
K=262
o: *_i32(a,uint32(l1)+8)=K
goto e
p:b=d
e=base.B2i32(B!=0)
goto b
q:b=d
e=0
goto b
h:q=1
Fn11502(m,q,4)
a=m.M
N=m.ExcPending
if N==0{C=q
D=f
E=0
F=f
goto j
}
a:return
d:g=1
if h==g{b=f
e=g
goto b
}
o=l0- -64
R=int32(*_u8(a,uint32(l0)+72))
if R==4{goto r
}
t=2
S=Fn11526(m,o,c+8,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto f
}
i=o
j=0
k=t
goto c
i:P= *_i32(a,uint32(l))
n=P
goto d
f:if uint32(h)<3{b=f
e=g
goto b
}
p=l0+80
u=int32(*_u8(a,uint32(l0)+88))
if u!=6{goto s
}
V= *_i32(a,uint32(p))
d=V
g:if h!=4{b=d
e=g
goto b
}
x=int32(*_u8(a,uint32(l0)+104))
if x==3{b=d
e=g
goto b
}
y=2
if x==y{goto q
}
z=4
A=l0+96
B=Fn11523(m,A,z)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if B!=2{goto p
}
i=A
j=y
k=z
goto c
r:ac= *_i64(a,uint32(o))
*_i64(a,uint32(c)+8)=ac
goto f
s:if u==1{d=f
goto g
}
v=3
w=Fn11520(m,p,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if w!=0{d=w
goto g
}
i=p
j=5
k=v
goto c
k: *_i32(a,uint32(l1)+8)=6
Y= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(l1))=Y
goto e
l:I=b+H
goto m
n:K=6
goto o
}
func Fn9072(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var S,T,U,p,j,q,V,r,W,X,Y,s,d,t,Z,u int32
var aa,ab,ac,ad,v,b,w,ae,x,af,ag,ah,ai,y,z,e int32
var A,B,aj,k,ak,al,am,C,l,D,an,E,ao,ap,aq,F int32
var f,G,ar,H,as,at,au,av,I,c,J,aw,K,ax,ay,az int32
var aA,L,N,g,O,P,aB,aC,aD,aE,n,Q,h,aF,aG,o int32
var R,i,aH int32
var aI,aJ int64
S=m.G0
T=m.G4
if S-T<65536{goto k
}
U=m.G0
m.G0=U-32
p=int32(*_u8(a,uint32(l0)+101))
if p!=0{goto l
}
m:if l2==3{goto i
}
z=int32(*_u8(a,uint32(l0)+52))
if z==0{goto i
}
e=l0+54
A=0
B=z
n:aj=int32(*_u8(a,uint32(e)))
if aj==l1{goto o
}
o=B
p:R=A+1
if uint32(R)<uint32(o){e=e+3
A=R
B=o
goto n
}
i:i=1
g:aH=m.G0
m.G0=aH+32
return i
k:base.Wasm_trap_unreachable()
for{}
l:j=0
q:q=l0+102+j<<1
V=int32(*_u8(a,uint32(q)+1))
if l1!=V{goto a
}
r=int32(*_u8(a,uint32(q)))
W=int32(*_u8(a,uint32(l0)+3))
if l1!=W{goto c
}
X= *_i32(a,uint32(l0)+8)
if X!=0{goto r
}
s:s=int32(*_u8(a,uint32(l0)+166))
if s==0{goto c
}
d=l0+176
t=s
t:Z=int32(*_u8(a,uint32(d-8)))
if r!=Z{goto u
}
aI= *_i64(a,uint32(d-4))
*_i64(a,uint32(l0)+8)=aI
aa= *_i32(a,uint32(l0)+16)
if aa==0{goto d
}
ab= *_i32(a,uint32(l0)+20)
if ab==0{goto d
}
i=0
goto g
a:y=j+1
if y!=p{j=y
goto q
}
goto m
d:v=int32(*_u8(a,uint32(l0)+264))
if v==0{goto a
}
b=l0+267
w=v
v:ae=int32(*_u8(a,uint32(b-2)))
if r!=ae{goto w
}
af=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(l0)+20)=af
ag=int32(*_u8(a,uint32(b-1)))
*_i32(a,uint32(l0)+16)=ag
ah= *_i32(a,uint32(l0)+8)
if ah==0{goto a
}
ai= *_i32(a,uint32(l0)+12)
if ai==0{goto a
}
i=0
goto g
c:ac= *_i32(a,uint32(l0)+16)
if ac==0{goto d
}
ad= *_i32(a,uint32(l0)+20)
if ad!=0{goto a
}
goto d
r:Y= *_i32(a,uint32(l0)+12)
if Y!=0{goto c
}
goto s
u:u=t-1
if u!=0{d=d+12
t=u
goto t
}
goto c
w:x=w-1
if x!=0{b=b+3
w=x
goto v
}
goto a
o:k=int32(*_u8(a,uint32(e-1)))
ak=m.G0
al=m.G4
if ak-al<65536{goto x
}
am=m.G0
m.G0=am-32
C=int32(*_u8(a,uint32(l0)+101))
if C!=0{goto y
}
z:if l2+1==3{goto j
}
N=int32(*_u8(a,uint32(l0)+52))
if N==0{goto j
}
g=l0+54
O=0
P=N
A:aB=int32(*_u8(a,uint32(g)))
if aB==k{goto B
}
n=P
C:Q=O+1
if uint32(Q)<uint32(n){g=g+3
O=Q
P=n
goto A
}
j:h=1
h:aF=m.G0
m.G0=aF+32
if h==0{goto D
}
aG=int32(*_u8(a,uint32(l0)+52))
o=aG
goto p
x:base.Wasm_trap_unreachable()
for{}
y:l=0
E:D=l0+102+l<<1
an=int32(*_u8(a,uint32(D)+1))
if k!=an{goto b
}
E=int32(*_u8(a,uint32(D)))
ao=int32(*_u8(a,uint32(l0)+3))
if k!=ao{goto e
}
ap= *_i32(a,uint32(l0)+8)
if ap!=0{goto F
}
G:F=int32(*_u8(a,uint32(l0)+166))
if F==0{goto e
}
f=l0+176
G=F
H:ar=int32(*_u8(a,uint32(f-8)))
if E!=ar{goto I
}
aJ= *_i64(a,uint32(f-4))
*_i64(a,uint32(l0)+8)=aJ
as= *_i32(a,uint32(l0)+16)
if as==0{goto f
}
at= *_i32(a,uint32(l0)+20)
if at==0{goto f
}
h=0
goto h
b:L=l+1
if L!=C{l=L
goto E
}
goto z
f:I=int32(*_u8(a,uint32(l0)+264))
if I==0{goto b
}
c=l0+267
J=I
J:aw=int32(*_u8(a,uint32(c-2)))
if E!=aw{goto K
}
ax=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(l0)+20)=ax
ay=int32(*_u8(a,uint32(c-1)))
*_i32(a,uint32(l0)+16)=ay
az= *_i32(a,uint32(l0)+8)
if az==0{goto b
}
aA= *_i32(a,uint32(l0)+12)
if aA==0{goto b
}
h=0
goto h
e:au= *_i32(a,uint32(l0)+16)
if au==0{goto f
}
av= *_i32(a,uint32(l0)+20)
if av!=0{goto b
}
goto f
F:aq= *_i32(a,uint32(l0)+12)
if aq!=0{goto e
}
goto G
I:H=G-1
if H!=0{f=f+12
G=H
goto H
}
goto e
K:K=J-1
if K!=0{c=c+3
J=K
goto J
}
goto b
B:aC=int32(*_u8(a,uint32(g-1)))
aD=Fn9072(m,l0,aC,l2+2)
a=m.M
if aD!=0{aE=int32(*_u8(a,uint32(l0)+52))
n=aE
goto C
}
h=0
goto h
D:i=0
goto g
}
func Fn9256(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,h,t,k,u,v,w,n,x,o,y,z,i,c,f int32
var d,l,p,A,j,e,B,C,D,E,g,F,q,r,G int32
s=m.G0
b=s-16
m.G0=b
h= *_i32(a,uint32(l1))
t=int32(*_u8(a,uint32(l1)+8))
if t==6{i=l1
c=h
goto b
}
*_i32(a,uint32(b))=h
k= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=k
u= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=u
if k&65280!=0{goto e
}
n=k
f:if n&255==6{goto g
}
o=Fn11532(m,b,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if o!=0{i=b
c=o
goto b
}
Fn11508(m,1,4,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
r=b
h:Fn13803(m,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i:m.G0=b+16
return
b:f= *_i32(a,uint32(c)+16)
if f==0{goto j
}
d=0
k:l=int32(*_u8(a,uint32(d+(c+f+19))))
if 32<uint32(l){goto l
}
if l&59==9{goto d
}
switch l{case 0,10,11,12,32:goto d
default:}
l:if d!=0{goto m
}
j:D=int32(*_u8(a,uint32(c)+4))
if D&64!=0{g=c
goto c
}
E= *_i32(a,uint32(c))
*_i32(a,uint32(c))=E+1
g=c
c: *_i32(a,uint32(l0))=g
F= *_i32(a,uint32(g)+4)
if F&64!=0{goto n
}
q=262
o: *_i32(a,uint32(l0)+8)=q
if i!=b{goto i
}
r=i
goto h
e:v= *_i32(a,uint32(h))
*_i32(a,uint32(h))=v+1
w=int32(*_u8(a,uint32(b)+8))
n=w
goto f
g:x= *_i32(a,uint32(b))
i=b
c=x
goto b
a:return
m:j=d+f
e=Fn11462(m,(j+20)&-8+8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(e)+16)=j
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
if j!=0{goto p
}
q:C=0
*_u8(a,uint32(e+f+d+20))=uint8(C)
g=e
goto c
r:A= *(*int32)(unsafe.Add(a,_consts[8]))
g=A
goto c
d:p=d-1
if f+p!=0{d=p
goto k
}
goto r
p:base.MemoryCopy(m,e+20,c+20,j)
goto q
n:q=6
goto o
}
func Fn9259(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,g,y,k,z,A,B,o,C,p,D,E,h,c,l int32
var i,q,j,d,r,n,s,t,u,F,e,G,H,I,J,f int32
var K,v,w,L int32
x=m.G0
b=x-16
m.G0=b
g= *_i32(a,uint32(l1))
y=int32(*_u8(a,uint32(l1)+8))
if y==6{h=l1
c=g
goto b
}
*_i32(a,uint32(b))=g
k= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=k
z= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=z
if k&65280!=0{goto g
}
o=k
h:if o&255==6{goto i
}
p=Fn11532(m,b,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if p!=0{h=b
c=p
goto b
}
Fn11508(m,1,4,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
w=b
j:Fn13803(m,w)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
k:m.G0=b+16
return
b:l=c+20
i= *_i32(a,uint32(c)+16)
q=l+i
if i!=0{goto l
}
u=l
m:if q-u==i{goto d
}
F= *(*int32)(unsafe.Add(a,_consts[8]))
f=F
c: *_i32(a,uint32(l0))=f
K= *_i32(a,uint32(f)+4)
if K&64!=0{goto n
}
v=262
o: *_i32(a,uint32(l0)+8)=v
if h!=b{goto k
}
w=h
goto j
g:A= *_i32(a,uint32(g))
*_i32(a,uint32(g))=A+1
B=int32(*_u8(a,uint32(b)+8))
o=B
goto h
i:C= *_i32(a,uint32(b))
h=b
c=C
goto b
a:return
d:I=int32(*_u8(a,uint32(c)+4))
if I&64!=0{f=c
goto c
}
J= *_i32(a,uint32(c))
*_i32(a,uint32(c))=J+1
f=c
goto c
e:if j==0{goto d
}
e=Fn11462(m,(d+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
if d!=0{goto p
}
q:H=0
*_u8(a,uint32(e+d+20))=uint8(H)
f=e
goto c
l:j=0
d=i
r:r=j+l
n=int32(*_u8(a,uint32(r)))
if 32<uint32(n){goto e
}
if n&59==9{goto f
}
switch n{case 0,10,11,12,32:goto f
default:goto e
}
s:u=q
goto m
f:s=1
t=d-s
if t!=0{j=j+s
d=t
goto r
}
goto s
p:base.MemoryCopy(m,e+20,r,d)
goto q
n:v=6
goto o
}
func Fn9272(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,L,o,N,p,g,O,P,q,r,Q,s,t,u,v,R int32
var c,S,T,w,x,h,y,z,A,B,C,i,D,U,e,b int32
var V,j,W,X,k,E,F,f,G,H,I,d,Y,l,Z,J int32
var K,aa,ab int32
n=1
L= *_i32(a,uint32(l0)+28)
if L!=n{goto d
}
g=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==6{goto e
}
q=1
r=Fn11520(m,g,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if r!=0{c=r
goto b
}
s=q
t=9
u=g
v=4
f:Fn11503(m,t,s,0,v,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
b:S= *_i32(a,uint32(c)+16)
if S==0{goto g
}
w= *_i32(a,uint32(c)+16)
if w==0{goto h
}
x=c+20
h=x
i:y=0
z=int32(*_u8(a,uint32(h)))
if uint32((z-123)&255)<181{i=y
goto c
}
A=z-58
if uint32(A&255)<=38{goto j
}
k:B=1
C=h+B
if uint32(C)<uint32(x+w){h=C
goto i
}
i=B
c:D=i
l:if D==0{goto m
}
e= *_i32(a,uint32(c)+16)
b=Fn11462(m,(e+28)&-8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
j=b+20
if e!=0{goto n
}
o:W=0
*_u8(a,uint32(e+j))=uint8(W)
X= *_i32(a,uint32(c)+16)
k=X
p:E=b+k
F=E+19
f=int32(*_u8(a,uint32(F)))
if f==57{goto q
}
if base.B2i32(f!=122)&base.B2i32(f!=90)!=0{goto r
}
G=f-25
s: *_u8(a,uint32(F))=uint8(G)
H=k-1
if H!=0{k=H
goto p
}
I= *_i32(a,uint32(b)+16)
d=Fn11462(m,(I+29)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(d)+16)=I+1
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
l= *_i32(a,uint32(b)+16)
if l!=0{goto t
}
u:Z=0
*_u8(a,uint32(d+l+21))=uint8(Z)
J=int32(*_u8(a,uint32(b)+20))
if J==48{goto v
}
K=J
w: *_u8(a,uint32(d)+20)=uint8(K)
Fn11415(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
return
d:o=1
Fn11502(m,o,o)
a=m.M
N=m.ExcPending
if N==0{p=0
s=p
t=n
u=0
v=p
goto f
}
a:return
e:P= *_i32(a,uint32(g))
c=P
goto b
g:Fn11516(m,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return
h:D=1
goto l
j:if base.I32_wrap_i64(int64(base.Ui64(int64(541165879423))>>(uint(base.I64_extend_i32_u(A))%64)))&1!=0{i=y
goto c
}
goto k
m:Fn11511(m,1,8554169,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return
n:base.MemoryCopy(m,j,c+20,e)
goto o
r: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
ab=f+1
*_u8(a,uint32(E+19))=uint8(ab)
return
q:G=48
goto s
t:base.MemoryCopy(m,d+21,j,l)
goto u
v:K=49
goto w
}
func Fn9311(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,T,p,c,U,V,q,r,W,s,X,t,d,Y int32
var Z,u,v,aa,e,f,ab,ac,w,x,ad,g,h,ae,af,y int32
var z,ag,i,j,A,B,C,D,ah,k,ai,E,F,G,H,I int32
var aj,ak,J,l,K,al,L,N,O,P,Q,R,S,am,an,ao int32
var ap,aq int32
n=0
b= *_i32(a,uint32(l0)+28)
if uint32(b)<=2{goto h
}
if b!=3{goto i
}
d=l0+48
Y=int32(*_u8(a,uint32(l0)+56))
if Y==6{goto j
}
u=1
v=Fn11520(m,d,u)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if v==0{i=d
j=u
goto b
}
e=v
k:f=l0- -64
ab=int32(*_u8(a,uint32(l0)+72))
if ab==6{goto l
}
w=2
x=Fn11520(m,f,w)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if x==0{i=f
j=w
goto b
}
g=x
m:h=l0+80
ae=int32(*_u8(a,uint32(l0)+88))
if ae==6{goto n
}
y=3
z=Fn11520(m,h,y)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if z!=0{k=z
goto c
}
i=h
j=y
b:A=4
B=i
C=j
D=9
o:Fn11503(m,D,C,0,A,B)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
return
p:ap= *_i32(a,uint32(K))
Fn9313(m,l1,l,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
return
d: *_i32(a,uint32(l1)+8)=6
ao= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(l1))=ao
return
q:an= *_i32(a,uint32(l)+16)
if an!=0{goto p
}
goto d
e:Fn11503(m,S,R,0,P,Q)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
return
f:P=O
Q=L
R=N
S=9
goto e
g:K=l0- -64
al=int32(*_u8(a,uint32(l0)+72))
if al==7{goto q
}
L=K
N=2
O=6
goto f
h:if b!=2{goto r
}
c=l0+48
U=int32(*_u8(a,uint32(l0)+56))
if U==6{goto s
}
q=1
r=Fn11520(m,c,q)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if r!=0{l=r
goto g
}
L=c
N=q
O=4
goto f
r:o=2
Fn11502(m,o,o)
a=m.M
T=m.ExcPending
if T==0{p=0
P=p
Q=p
R=n
S=1
goto e
}
a:return
s:V= *_i32(a,uint32(c))
l=V
goto g
c:ai= *_i32(a,uint32(e)+16)
if ai==0{goto d
}
E=20
F= *_i32(a,uint32(g)+16)
G= *_i32(a,uint32(k)+16)
if uint32(F)<uint32(G){goto t
}
H=G
u:I=Fn9312(m,e,g+E,k+E,H)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l1))=I
ak= *_i32(a,uint32(I)+4)
if ak&64!=0{goto v
}
J=262
w: *_i32(a,uint32(l1)+8)=J
return
i:s=3
Fn11502(m,s,s)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
t=0
A=t
B=t
C=n
D=1
goto o
j:Z= *_i32(a,uint32(d))
e=Z
goto k
l:ac= *_i32(a,uint32(f))
g=ac
goto m
n:af= *_i32(a,uint32(h))
k=af
goto c
t:H=F
goto u
v:J=6
goto w
}
func Fn9341(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,s,L,d,N,O,t,u,P,e,v,f,Q,R,w int32
var x,S,g,y,h,T,U,z,A,V,i,W,j,X,Y,B int32
var C,Z,k,aa,ab,ac,D,E,ad,F,G,H,I,ae,af,J int32
var ag,ah,ai,K,l,n,o,p,q,r,aj int32
b=0
c= *_i32(a,uint32(l0)+28)
if uint32(c-5)<=4294967291{goto f
}
d=l0+48
N=int32(*_u8(a,uint32(l0)+56))
if N==6{goto g
}
t=1
u=Fn11520(m,d,t)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if u==0{l=d
n=t
goto b
}
e=u
h:v=34
if c==1{goto i
}
f=l0- -64
Q=int32(*_u8(a,uint32(l0)+72))
if Q==6{goto j
}
w=2
x=Fn11520(m,f,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if x==0{l=f
n=w
goto b
}
g=x
k:y= *_i32(a,uint32(g)+16)
if 3<=uint32(c){goto l
}
if y==1{D=v
E=b
goto e
}
m:Fn11511(m,2,8660953,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return
c:Fn11503(m,o,q,0,r,p)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
return
f:s=1
Fn11502(m,s,4)
a=m.M
L=m.ExcPending
if L==0{o=s
p=b
q=b
r=0
goto c
}
a:return
b:o=9
p=l
q=n
r=4
goto c
g:O= *_i32(a,uint32(d))
e=O
goto h
i:F=v
G=b
H=44
n:I=Fn8842(m,G,4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if I!= -500{goto o
}
p:return
j:R= *_i32(a,uint32(f))
g=R
goto k
e:ad=int32(*_u8(a,uint32(g)+20))
F=D
G=E
H=ad
goto n
q:ac=int32(*_u8(a,uint32(i)+20))
D=ac
E=k
goto e
d:if y!=1{goto m
}
if W==1{goto q
}
Fn11511(m,3,8660953,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return
l:h=l0+80
T=int32(*_u8(a,uint32(l0)+88))
if T==6{goto r
}
z=3
A=Fn11520(m,h,z)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if A==0{l=h
n=z
goto b
}
i=A
s:W= *_i32(a,uint32(i)+16)
if c!=4{goto t
}
j=l0+96
X=int32(*_u8(a,uint32(l0)+104))
if X==6{goto u
}
B=4
C=Fn11520(m,j,B)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if C!=0{k=C
goto d
}
o=9
p=j
q=B
r=4
goto c
r:U= *_i32(a,uint32(h))
i=U
goto s
t:k=b
goto d
u:Y= *_i32(a,uint32(j))
k=Y
goto d
o:af= *_i32(a,uint32(e)+16)
J=Fn8846(m,0,base.I32_extend8_s(H),base.I32_extend8_s(F),I,af,e+20)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if J==0{goto v
}
K=J
w: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=K
goto p
v:ah=Fn8847(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
K=ah
goto w
}
func Fn9497(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,y,b,i,j,z,A,B,k,C,D,E,F,e,l,G int32
var f,g,n,o,H,I,J,K,L,h,N,O,d,P,p,q int32
var r,s,Q,R,S,t,u,T,v,U,V,w,W,c int32
x=0
y=m.G0
b=y-80
m.G0=b
*_u8(a,uint32(b)+75)=uint8(x)
i= *(*int32)(unsafe.Add(a,_consts[70]))
j= *_i32(a,uint32(l0)+28)
if l2!=0{goto d
}
*_i32(a,uint32(b)+52)=i
*_i32(a,uint32(b)+48)=b+76
D=Fn11538(m,j,9242667,b+48)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto c
}
F= *_i32(a,uint32(b)+76)
e= *_i32(a,uint32(F))
l=e-16
G= *_i32(a,uint32(e-8))
if G==0{goto e
}
f=e
g=1
n=l
o=0
f: *_u16(a,uint32(b)+70)=uint16(g)
H=0
*_u16(a,uint32(b)+68)=uint16(H)
I=o<<11|4096
*_u16(a,uint32(b)+72)=uint16(I)
g:J= *_i32(a,uint32(f-12))
K=Fn14143(m,J,b+68,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!= -1{goto h
}
h=2
N= *(*int32)(unsafe.Add(a,_consts[0]))
if N==29{c=h
goto b
}
O=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if O!=0{c=h
goto b
}
d= *(*int32)(unsafe.Add(a,_consts[0]))
if d==27{goto g
}
if d==6{c=h
goto b
}
P= *_i32(a,uint32(n))
p= *(*int32)(unsafe.Add(a,_consts[72]))
if p==0{goto i
}
r=p
j:if uint32(d)<=76{goto k
}
s=0
l:Q=int32(*_u16(a,uint32(s<<1)+uint32(_consts[73])))
R= *_i32(a,uint32(r)+20)
S=Fn37851(m,Q+26781896,R)
a=m.M
*_i32(a,uint32(b)+8)=S
*_i32(a,uint32(b)+4)=P
if l2!=0{goto m
}
t=8906407
n: *_i32(a,uint32(b))=t
u=2
Fn10898(m,0,u,8621091,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=u
b: *_i32(a,uint32(l1)+8)=c
c:m.G0=b+80
return
e:V= *_i32(a,uint32(l))
*_i32(a,uint32(b)+32)=V
w=2
Fn10898(m,0,w,9051780,b+32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=w
goto b
d: *_i32(a,uint32(b)+20)=i
*_i32(a,uint32(b)+24)=b+75
*_i32(a,uint32(b)+16)=b+76
z=Fn11538(m,j,9136265,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto c
}
B= *_i32(a,uint32(b)+76)
k= *_i32(a,uint32(B))
C=int32(*_u8(a,uint32(b)+75))
f=k
g= -1
n=k-16
o=C
goto f
a:return
h:v=f-8
U= *_i32(a,uint32(v))
*_i32(a,uint32(v))=U-g
c=3
goto b
i:q=28255024
*(*int32)(unsafe.Add(a,_consts[72]))=q
r=q
goto j
k:s=d
goto l
m:t=8913274
goto n
}
func Fn9694(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,r,K,L,e,N,O,P,Q,R,S,T,U,s,b,t int32
var u,v,V,W,X,g,w,x,h,y,z,i,f,A,Y,Z int32
var j,B,k,C,c,aa,ab,l,D,n,d,ac,E,o,p,ad int32
var ae,F,G,q,H,af,ag,I int32
if l1!=0{goto e
}
b=l0
f:t= *_i32(a,uint32(b)+72)
u= *_i32(a,uint32(b)+48)
if u!=0{goto g
}
if t!=0{goto h
}
*_i32(a,uint32(l2)+8)=6
ag= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(l2))=ag
I=0
i:return I
e:J=int32(*_u8(a,uint32(l0)+172))
if J==0{goto j
}
k:U= *_i32(a,uint32(l0)+168)
if U!=0{goto l
}
s=0
m:b=l0+s
goto f
j:r=l0+168
Fn9766(m,l0,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+168)
if L==0{goto b
}
e=l0+84
N=Fn9752(m,e,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{I= -1
goto i
}
P= *_i32(a,uint32(r))
Q=Fn9770(m,e,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto b
}
Fn9780(m,e,23633176)
a=m.M
S=m.ExcPending
if S==0{base.MemoryFill(m,e,int32(0),int32(84))
return-1
}
a:return 0
b:T=1
*_u8(a,uint32(l0)+172)=uint8(T)
goto k
l:s=84
goto m
g:if t==0{goto n
}
z=u
i=1
o:f=z
A=i
p:Y= *_i32(a,uint32(f)+4)
Z= *_i32(a,uint32(f))
j= *_i32(a,uint32(f)+8)
B=A+Y-Z+base.B2i32(j!=0)
if j!=0{f=j
A=B
goto p
}
k=B
C=i
q:c=Fn11462(m,(k+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(c)+16)=k
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
if C!=0{goto r
}
l=c+20
s:D= *_i32(a,uint32(b)+48)
if D==0{q=l
goto c
}
n=l
d=D
t:ac= *_i32(a,uint32(d)+4)
E= *_i32(a,uint32(d))
o=ac-E
if o!=0{goto u
}
v:p=n+o
ad= *_i32(a,uint32(d)+8)
if ad==0{q=p
goto c
}
ae=47
*_u8(a,uint32(p))=uint8(ae)
F=p+1
G= *_i32(a,uint32(d)+8)
if G!=0{n=F
d=G
goto t
}
q=F
c:H=0
*_u8(a,uint32(q))=uint8(H)
*_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=c
return H
n:if b==0{goto w
}
v=1
V= *_i32(a,uint32(b)+16)
if V!=0{g=v
goto d
}
W= *_i32(a,uint32(b)+24)
if W!=0{g=v
goto d
}
X= *_i32(a,uint32(b)+28)
g=base.B2i32(X!=0)
d:w=g
x:x=0
h=base.B2i32(w!=x)
y= *_i32(a,uint32(b)+48)
if y==x{k=h
C=h
goto q
}
z=y
i=h
goto o
w:w=0
goto x
r:ab=47
*_u8(a,uint32(c)+20)=uint8(ab)
l=c+21
goto s
u:base.MemoryCopy(m,n,E,o)
goto v
h:af= *(*int32)(unsafe.Add(a,_consts[74]))
*_i32(a,uint32(l2)+8)=6
*_i32(a,uint32(l2))=af
return 0
}
func Fn9780(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,c,r,s,t,u,v,d,b,w,e,x,y,z int32
var f,A,B,C,g,D,E,F,h,G,H,I,l,J,K,n int32
var L,N,O,i,P,Q,R,S,T,U,j,V,W,X,k,Y int32
var Z,aa,ab int32
_=S
o=m.G0
p=m.G4
if o-p<65536{goto h
}
q=m.G0
m.G0=q-32
if l0==0{goto i
}
if l1==0{goto j
}
c=0
if l1==c{d=c
goto b
}
r= *_i32(a,uint32(l1))
if r==0{d=c
goto b
}
s= *_i32(a,uint32(l1)+4)
if s==0{d=c
goto b
}
t= *_i32(a,uint32(l1)+8)
if t==0{d=c
goto b
}
u= *_i32(a,uint32(l1)+12)
if u==0{d=c
goto b
}
v= *_i32(a,uint32(l1)+16)
d=base.B2i32(v!=0)
b:if d==1{b=l1
goto d
}
c:ab=m.G0
m.G0=ab+32
return
h:base.Wasm_trap_unreachable()
for{}
i:goto c
d:w= *_i32(a,uint32(l0)+76)
if w==0{goto e
}
e= *_i32(a,uint32(l0))
if e!=0{goto k
}
l:f= *_i32(a,uint32(l0)+8)
if f!=0{goto m
}
n:g= *_i32(a,uint32(l0)+32)
if g!=0{goto o
}
p:h= *_i32(a,uint32(l0)+16)
if h==0{goto e
}
G= *_i32(a,uint32(l0)+20)
if G!=h{goto q
}
r: *_i64(a,uint32(l0)+16)=0
e:l= *_i32(a,uint32(l0)+24)
if l!=0{goto s
}
t:n= *_i32(a,uint32(l0)+28)
if n!=0{goto u
}
v:O= *_i32(a,uint32(l0)+76)
if O==0{goto f
}
i= *_i32(a,uint32(l0)+40)
if i==0{goto f
}
P= *_i32(a,uint32(l0)+44)
if P!=i{goto w
}
x: *_i64(a,uint32(l0)+40)=0
f:S=Fn9739(m,l0,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0)+76)
if U==0{goto c
}
j= *_i32(a,uint32(l0)+56)
if j!=0{goto y
}
z:k= *_i32(a,uint32(l0)+64)
if k==0{goto c
}
Y= *_i32(a,uint32(l0)+68)
if Y!=k{goto A
}
g: *_i64(a,uint32(l0)+64)=0
goto c
j:b=27826728
goto d
k:x= *_i32(a,uint32(l0)+4)
if x!=e{goto B
}
C: *_i64(a,uint32(l0))=0
goto l
B:y= *_i32(a,uint32(b)+16)
m.T0[y].(func(*base.Module,int32,int32))(m,b,e)
a=m.M
z=m.ExcPending
if z==0{goto C
}
a:return
m:A= *_i32(a,uint32(l0)+12)
if A!=f{goto D
}
E: *_i64(a,uint32(l0)+8)=0
goto n
D:B= *_i32(a,uint32(b)+16)
m.T0[B].(func(*base.Module,int32,int32))(m,b,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto E
o: *_i64(a,uint32(l0)+16)=0
D= *_i32(a,uint32(l0)+36)
if D!=g{goto F
}
G: *_i64(a,uint32(l0)+32)=0
goto p
F:E= *_i32(a,uint32(b)+16)
m.T0[E].(func(*base.Module,int32,int32))(m,b,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto G
q:H= *_i32(a,uint32(b)+16)
m.T0[H].(func(*base.Module,int32,int32))(m,b,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto r
s:J= *_i32(a,uint32(b)+16)
m.T0[J].(func(*base.Module,int32,int32))(m,b,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
goto t
u:L= *_i32(a,uint32(b)+16)
m.T0[L].(func(*base.Module,int32,int32))(m,b,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
goto v
w:Q= *_i32(a,uint32(b)+16)
m.T0[Q].(func(*base.Module,int32,int32))(m,b,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto x
y:V= *_i32(a,uint32(l0)+60)
if V!=j{goto H
}
I: *_i64(a,uint32(l0)+56)=0
goto z
H:W= *_i32(a,uint32(b)+16)
m.T0[W].(func(*base.Module,int32,int32))(m,b,j)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto I
A:Z= *_i32(a,uint32(b)+16)
m.T0[Z].(func(*base.Module,int32,int32))(m,b,k)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto g
goto g
}
func Fn10073(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var ap,r,K,aq,ar,as,at,au,av,u,aw,ax,c,L,N,n int32
var v,w,b,O,e,ay,x,P,Q,f,az,y,R,z,aA,aB int32
var S,g,aC,A,T,U,aD,V,h,aE,B,W,aF,X,aG,Y int32
var i,aH,C,Z,aI,aa,aJ,ab,j,aK,D,ac,d,E,aL,aM int32
var ad,k,aN,F,ae,aO,G,o,aP,af,l,aQ,H,ag,aR,I int32
var p,aS,q,s,aT,ah,aU,J,ai,aV,aW,aX,aY,aj,ak,al int32
var aZ,a0,t,a1,am,a2,a3 int32
var an,ao int64
ap=m.G0
r=ap-16
m.G0=r
if l2!=0{goto m
}
K=8647186
if l1<=127{goto n
}
if 2047<l1{goto o
}
if l1<=511{goto p
}
if l1==512{goto c
}
if l1!=1024{goto b
}
q:aq=Fn37993(m,8993159)
a=m.M
c=aq
a:if base.I32_popcnt(l1)!=1{goto d
}
L=base.I32_ctz(l1)
if 8<uint32(L){goto d
}
if int32(1)<<(uint(L)%32)&337==0{goto d
}
N=2
n=c
v=N
w=N
g: *(*int32)(unsafe.Add(a,_consts[75]))=v
*(*int32)(unsafe.Add(a,_consts[76]))=w
b=Fn38022(m,24)
a=m.M
an=0
*_i64(a,uint32(b)+4)=an
*_i32(a,uint32(b))=8905105
*_i64(a,uint32(b)+12)=an
*_i32(a,uint32(b)+20)=0
O=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=8565601
ay=Fn9952(m,9413470,24)
a=m.M
*_i32(a,uint32(e)+16)=O
*_i32(a,uint32(e)+12)=O
*_i32(a,uint32(e)+8)=ay
x=b+8
r:P= *_i32(a,uint32(x))
if P!=0{x=P+12
goto r
}
*_i32(a,uint32(x))=e
Q=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=12
*_i32(a,uint32(f))=8835609
az=Fn9952(m,8835622,30)
a=m.M
*_i32(a,uint32(f)+16)=Q
*_i32(a,uint32(f)+12)=Q
*_i32(a,uint32(f)+8)=az
y=b+8
s:R= *_i32(a,uint32(y))
if R!=0{y=R+12
goto s
}
*_i32(a,uint32(y))=f
z= *(*int32)(unsafe.Add(a,_consts[77]))
if z==0{goto h
}
aA= *(*int32)(unsafe.Add(a,_consts[78]))
if aA==0{goto h
}
aB=Fn37997(m,z)
a=m.M
S=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=7
*_i32(a,uint32(g))=9008392
aC=Fn9952(m,z,aB)
a=m.M
*_i32(a,uint32(g)+16)=S
*_i32(a,uint32(g)+12)=S
*_i32(a,uint32(g)+8)=aC
A=b+8
t:T= *_i32(a,uint32(A))
if T!=0{A=T+12
goto t
}
*_i32(a,uint32(A))=g
U= *(*int32)(unsafe.Add(a,_consts[78]))
aD=Fn37997(m,U)
a=m.M
V=0
h=Fn38022(m,20)
a=m.M
*_i32(a,uint32(h)+4)=14
*_i32(a,uint32(h))=9020201
aE=Fn9952(m,U,aD)
a=m.M
*_i32(a,uint32(h)+16)=V
*_i32(a,uint32(h)+12)=V
*_i32(a,uint32(h)+8)=aE
B=b+8
u:W= *_i32(a,uint32(B))
if W!=0{B=W+12
goto u
}
*_i32(a,uint32(B))=h
h:aF= *(*int32)(unsafe.Add(a,_consts[76]))
X= *_i32(a,uint32(aF<<2)+uint32(_consts[79]))
aG=Fn37997(m,X)
a=m.M
Y=0
i=Fn38022(m,20)
a=m.M
*_i32(a,uint32(i)+4)=6
*_i32(a,uint32(i))=8530283
aH=Fn9952(m,X,aG)
a=m.M
*_i32(a,uint32(i)+16)=Y
*_i32(a,uint32(i)+12)=Y
*_i32(a,uint32(i)+8)=aH
C=b+8
v:Z= *_i32(a,uint32(C))
if Z!=0{C=Z+12
goto v
}
*_i32(a,uint32(C))=i
aI= *(*int32)(unsafe.Add(a,_consts[75]))
aa= *_i32(a,uint32(aI<<2)+uint32(_consts[80]))
aJ=Fn37997(m,aa)
a=m.M
ab=0
j=Fn38022(m,20)
a=m.M
*_i32(a,uint32(j)+4)=6
*_i32(a,uint32(j))=8711517
aK=Fn9952(m,aa,aJ)
a=m.M
*_i32(a,uint32(j)+16)=ab
*_i32(a,uint32(j)+12)=ab
*_i32(a,uint32(j)+8)=aK
D=b+8
w:ac= *_i32(a,uint32(D))
if ac!=0{D=ac+12
goto w
}
*_i32(a,uint32(D))=j
d=Fn38022(m,24)
a=m.M
ao=0
*_i64(a,uint32(d)+4)=ao
*_i32(a,uint32(d))=8649546
*_i64(a,uint32(d)+12)=ao
*_i32(a,uint32(d)+20)=0
*_i32(a,uint32(r))=l1
E=Fn9949(m,8442666,r)
a=m.M
aL=m.ExcPending
if aL!=0{goto e
}
aM=Fn37997(m,E)
a=m.M
ad=0
k=Fn38022(m,20)
a=m.M
*_i32(a,uint32(k)+4)=4
*_i32(a,uint32(k))=8984818
aN=Fn9952(m,E,aM)
a=m.M
*_i32(a,uint32(k)+16)=ad
*_i32(a,uint32(k)+12)=ad
*_i32(a,uint32(k)+8)=aN
Fn38023(m,E)
a=m.M
F=d+8
x:ae= *_i32(a,uint32(F))
if ae!=0{F=ae+12
goto x
}
*_i32(a,uint32(F))=k
aO=Fn37997(m,n)
a=m.M
G=aO+1
o=Fn38022(m,G)
a=m.M
if o==0{goto i
}
if G==0{goto i
}
base.MemoryCopy(m,o,n,G)
i:aP=Fn37997(m,o)
a=m.M
af=0
l=Fn38022(m,20)
a=m.M
*_i32(a,uint32(l)+4)=9
*_i32(a,uint32(l))=8715711
aQ=Fn9952(m,o,aP)
a=m.M
*_i32(a,uint32(l)+16)=af
*_i32(a,uint32(l)+12)=af
*_i32(a,uint32(l)+8)=aQ
Fn38023(m,o)
a=m.M
H=d+8
y:ag= *_i32(a,uint32(H))
if ag!=0{H=ag+12
goto y
}
*_i32(a,uint32(H))=l
aR=Fn37997(m,l3)
a=m.M
I=aR+1
p=Fn38022(m,I)
a=m.M
if p==0{goto j
}
if I==0{goto j
}
base.MemoryCopy(m,p,l3,I)
j:aS=Fn37997(m,p)
a=m.M
q=Fn38022(m,16)
a=m.M
*_i64(a,uint32(q)+4)=1
s= *_i32(a,uint32(d)+4)
if s!=0{goto z
}
A: *_i32(a,uint32(q)+12)=aS
*_i32(a,uint32(q))=p
*_i32(a,uint32(d)+4)=q
aU=Fn38006(m,p,9357596)
a=m.M
if aU!=0{goto B
}
C:J=b+12
D:ai= *_i32(a,uint32(J))
if ai!=0{J=ai+16
goto D
}
*_i32(a,uint32(J))=d
Fn10068(m,l0,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto e
}
aW=m.G0
aX=m.G4
if aW-aX<65536{goto E
}
aY=m.G0
m.G0=aY-32
aj= *_i32(a,uint32(b)+16)
if aj!=0{goto F
}
G:ak= *_i32(a,uint32(b)+12)
if ak!=0{goto H
}
I:al= *_i32(a,uint32(b)+8)
if al!=0{goto J
}
K:aZ= *_i32(a,uint32(b)+20)
if aZ!=0{goto L
}
M:t= *_i32(a,uint32(b)+4)
if t!=0{goto N
}
O:Fn38023(m,b)
a=m.M
a2=m.G0
m.G0=a2+32
if l2==0{goto P
}
Q:Fn10071(m,l0,1)
a=m.M
a3=m.ExcPending
if a3!=0{goto e
}
m.G0=r+16
return 1
m:n=l2
v=3
w=5
goto g
b:ax=Fn37993(m,8646096)
a=m.M
c=ax
goto a
f:aw=Fn37993(m,u)
a=m.M
c=aw
goto a
R:u=8835703
goto f
S:av=Fn37993(m,8599061)
a=m.M
c=av
goto a
T:au=Fn37993(m,8648264)
a=m.M
c=au
goto a
c:at=Fn37993(m,8852598)
a=m.M
c=at
goto a
o:if l1<=8191{goto U
}
if base.B2i32(l1!=8192)&base.B2i32(l1!=16384)!=0{goto b
}
as=Fn37993(m,9045584)
a=m.M
c=as
goto a
n:switch l1{case 0:goto R
case 1,16,64:u=K
goto f
case 2,32:goto c
default:goto b
case 4:goto T
case 8:goto q
}
p:if l1==128{goto c
}
if l1==256{u=K
goto f
}
goto b
U:if l1==2048{goto S
}
if l1!=4096{goto b
}
ar=Fn37993(m,8647126)
a=m.M
c=ar
goto a
d:n=c
v=1
w=5
goto g
e:return 0
z:aT= *_i32(a,uint32(s)+4)
if aT==0{goto k
}
ah= *_i32(a,uint32(s))
if ah==0{goto k
}
Fn38023(m,ah)
a=m.M
k:Fn38023(m,s)
a=m.M
goto A
B: *_i32(a,uint32(q)+8)=1
goto C
E:base.Wasm_trap_unreachable()
for{}
F:Fn9997(m,aj)
a=m.M
goto G
H:Fn9997(m,ak)
a=m.M
goto I
J:Fn9998(m,al)
a=m.M
goto K
L:a0= *_i32(a,uint32(b))
Fn38023(m,a0)
a=m.M
goto M
N:a1= *_i32(a,uint32(t)+4)
if a1==0{goto l
}
am= *_i32(a,uint32(t))
if am==0{goto l
}
Fn38023(m,am)
a=m.M
l:Fn38023(m,t)
a=m.M
goto O
P:Fn38023(m,n)
a=m.M
goto Q
}
func Fn10465(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,h,v,w,d,x,y,z,c,A,i,B int32
var e,j,C,k,D,E,F,G,l,H,I,n,J,o,K,L int32
var N,O,f,P int32
var p,Q,R,S,q,g,T int64
_=F
r=m.G0
b=r-176
m.G0=b
*_i32(a,uint32(b)+172)=0
*_i64(a,uint32(b)+160)=0
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+160
*_i32(a,uint32(b))=b+156
t=Fn11538(m,s,8784385,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
h= *_i32(a,uint32(b)+156)
v= *_i32(a,uint32(h)+16)
if v==0{goto f
}
d= *_i32(a,uint32(l0)+16)
x=Fn10881(m,h+20)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto g
}
z= *_i32(a,uint32(b)+156)
c=Fn10879(m,z+20,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c==0{goto h
}
e=d-32
j= *_i32(a,uint32(e))
if j==0{goto c
}
C=int32(*_u8(a,uint32(j)+14))
if C!=1{goto c
}
k=0
Fn13876(m,k,9049254,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn11415(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+176
return
a:return
f:Fn11516(m,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=2
goto b
h:i=0
Fn10898(m,i,2,8400506,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
c:F=Fn10466(m,e,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
p= *_i64(a,uint32(b)+160)
if p&24!=0{g=p
goto d
}
l=b+8
base.MemoryFill(m,l,int32(0),int32(144))
H=Fn14104(m,c,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto i
}
j:R= *_i64(a,uint32(b)+160)
g=R
d:o=Fn37442(m,c,base.I32_wrap_i64(g),b+172)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if o!=0{goto k
}
e:Fn11415(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
T=int64(*_i32(a,uint32(b)+172))
*_i64(a,uint32(l1))=T
goto b
l:n=0
Fn10898(m,n,8192,9044310,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
S= *_i64(a,uint32(b)+160)
q=S|8
*_i64(a,uint32(b)+160)=q
g=q
goto d
i:Q= *_i64(a,uint32(b)+56)
if Q==0{goto l
}
goto j
m: *_i32(a,uint32(d-24))=c
O=Fn37997(m,c)
a=m.M
*_i32(a,uint32(d-20))=O
f=Fn11470(m,1,16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(e))=f
*_i32(a,uint32(f)+4)=1
*_i32(a,uint32(f))=o
*_i32(a,uint32(l1)+8)=3
goto b
k:L= *_i32(a,uint32(b)+172)
if L==0{goto m
}
goto e
goto e
}
func Fn10884(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,b,s,E,F,G,H,t,k,u,l,n,I,v,J,c int32
var o,e,K,p,q,f,w,L,g,x,h,N,y,O,P,Q int32
var R,i,d,S,z,A,T,j,U,B,V,W,X,C,Y,Z int32
var aa,r int32
D=m.G0
b=D-4128
m.G0=b
if l2!=0{goto i
}
j:if l0!=0{goto k
}
l:r=0
e:m.G0=b+4128
return r
i: *_i32(a,uint32(l2))=0
goto j
k:s=int32(*_u8(a,uint32(l0)))
if s==46{goto c
}
if l1==0{goto c
}
if s==47{goto c
}
E=int32(*_u8(a,uint32(l1)))
if E!=0{goto m
}
c:F=Fn10885(m,l0,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
r=F
goto e
m:H= *(*int32)(unsafe.Add(a,_consts[81]))
if base.B2i32(H!=0)==0{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[82]))
if t!=0{c=t
goto d
}
k=0
u= *(*int32)(unsafe.Add(a,_consts[81]))
if u==k{c=k
goto d
}
l=u
n:n= *_i32(a,uint32(l)+12)
if n!=0{goto o
}
p:v= *_i32(a,uint32(l)+32)
if v!=0{l=v
goto n
}
c=k
d:if c==0{goto b
}
o= *_i32(a,uint32(c)+16)
if o==0{q=o
f= -1
goto f
}
e=o
q:K=int32(*_u8(a,uint32(e+(c+19))))
if K==47{goto r
}
p=e-1
if p!=0{e=p
goto q
}
q=p
f= -1
f:if f==0{goto b
}
w=c+20
L=int32(*_u8(a,uint32(w)))
if L==91{goto b
}
g=Fn37997(m,l1)
a=m.M
x=g+q
h=Fn11462(m,x+1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if g!=0{goto s
}
t:y=h+g
O=58
*_u8(a,uint32(y))=uint8(O)
if f!=0{goto u
}
v:P=0
*_u8(a,uint32(x+h))=uint8(P)
i=h
w:d=i
x:if d==0{goto g
}
S=int32(*_u8(a,uint32(d)))
if S==0{goto g
}
z=58
A=Fn37989(m,d,z)
a=m.M
T=int32(*_u8(a,uint32(A)))
if T==z{goto y
}
j=0
z:if j!=0{goto A
}
B=0
B: *_i32(a,uint32(b)+20)=l0
*_i32(a,uint32(b)+16)=d
V=Fn11088(m,b+32,4096,8609615,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if 4096<=V{goto C
}
h:C=Fn10885(m,b+32,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if C==0{d=B
goto x
}
Fn11415(m,i)
a=m.M
Z=m.ExcPending
if Z==0{r=C
goto e
}
a:return 0
b:Q=Fn11471(m,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
i=Q
goto w
D:J= *_i32(a,uint32(n)+104)
c=J
goto d
o:I=int32(*_u8(a,uint32(n)))
if I!=1{goto D
}
goto p
r:q=e
f=e-1
goto f
s:base.MemoryCopy(m,h,l1,g)
goto t
u:base.MemoryCopy(m,y+1,w,f)
goto v
g:Fn11415(m,i)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto l
y:j=A
goto z
A:U=0
*_u8(a,uint32(j))=uint8(U)
B=j+1
goto B
C: *_i32(a,uint32(b)+8)=4096
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=d
Fn10898(m,0,8,9098481,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto h
goto h
}
func Fn11290(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,f,e,l,d,n,o,p,i,g,q,r,s,t,u,v int32
var w,x,h,y,z,A,B,C,D,E,b int32
var F,G,H,I,J,j,k int64
c=0
f=m.G0
e=f+ -64
m.G0=e
l=Fn37982(m,l0,c,l1)
a=m.M
if l!=0{goto e
}
if uint32(l1)<2{goto c
}
p=int32(*_u8(a,uint32(l0)))
if p!=91{goto c
}
i=l0+1
g=Fn37982(m,i,93,l1-2)
a=m.M
if g!=0{goto f
}
g:if l3==0{b=c
goto a
}
*_i32(a,uint32(e))=l0
r=Fn13852(m,0,9585560,e)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l4))=r
b=c
a:m.G0=e- -64
return b
e:d=Fn11441(m)
a=m.M
n=m.ExcPending
if n==0{*_i32(a,uint32(d)+16)=40
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
o=0
*_u8(a,uint32(d)+60)=uint8(o)
*_i32(a,uint32(l4))=d
F= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(d)+20)=F
G= *(*int64)(unsafe.Add(a,_consts[84]))
*_i64(a,uint32(d)+28)=G
H= *(*int64)(unsafe.Add(a,_consts[85]))
*_i64(a,uint32(d)+36)=H
I= *(*int64)(unsafe.Add(a,_consts[86]))
*_i64(a,uint32(d)+44)=I
J= *(*int64)(unsafe.Add(a,_consts[87]))
*_i64(a,uint32(d)+52)=J
b=c
goto a
}
b:return 0
c:if l1==0{goto d
}
h=Fn37982(m,l0,58,l1-1)
a=m.M
if h==0{goto d
}
k=Fn37979(m,h+1,0,10)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if 65536<=uint64(k){goto h
}
*_u32(a,uint32(l2))=uint32(k)
B=Fn11472(m,l0,h-l0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
b=B
goto a
i:j=Fn37979(m,g+2,0,10)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if 65536<=uint64(j){goto j
}
*_u32(a,uint32(l2))=uint32(j)
w=Fn11472(m,i,g+(l0^-1))
a=m.M
x=m.ExcPending
if x!=0{goto b
}
b=w
goto a
f:q=int32(*_u8(a,uint32(g)+1))
if q==58{goto i
}
goto g
j:if l3==0{b=c
goto a
}
*_i32(a,uint32(e)+16)=l0
u=Fn13852(m,0,9585494,f+-48)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(l4))=u
b=c
goto a
d:if l3==0{b=c
goto a
}
*_i32(a,uint32(e)+32)=l0
D=Fn13852(m,0,9585531,f+-32)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(l4))=D
b=c
goto a
h:if l3==0{b=c
goto a
}
*_i32(a,uint32(e)+48)=l0
z=Fn13852(m,0,9585494,f+-16)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(l4))=z
b=c
goto a
}
func Fn11849(m*base.Module,l0 int32){a:=m.M
var d,g,r,h,b,s,i,j,t,u,R,v,w,x,S,y int32
var k,l,z,n,T,c,U,A,f,B,C,o,D,E,F,G int32
var H,I,J,p,q,e,K,L,N,O,P,Q int32
d=0
*_u8(a,uint32(l0)+3)=uint8(d)
*_u16(a,uint32(l0)+1)=uint16(d)
g= *_i32(a,uint32(l0)+28)
if g==d{goto a
}
r=12
h= *_i32(a,uint32(l0)+20)
if uint32(r)<=uint32(h){goto c
}
b=h
d:if h==0{c=d
goto b
}
s= *_i32(a,uint32(l0))
if h!=1{goto e
}
z=s
n=d
f:T= *_i32(a,uint32(g+n*20)+8)
*_i32(a,uint32(l0))=int32(int64(int32(uint32(T)>>19)&192<<(uint(n<<1+2)%32))|int64(z))
c=b
b:U=int32(*_u8(a,uint32(l0)+5))
if U&64==0{goto a
}
A= *_i32(a,uint32(g+c*20)+8)
if A&100663296==0{goto a
}
if 11<uint32(c){goto a
}
f=int32(uint32(A)>>19)&192
B= *_i32(a,uint32(l0))
C=(0-b)&3
if C!=0{goto g
}
p=c
q=B
h:if 3<=uint32(b-9){goto i
}
Q=q
j: *_i32(a,uint32(l0))=Q
a:return
c:b=r
goto d
e:i=g+28
j=2
t=s
u=d
k:R= *_i32(a,uint32(i-20))
v=19
w=192
x=int32(int64(int32(uint32(R)>>(uint(v)%32))&w<<(uint(j)%32))|int64(t))
*_i32(a,uint32(l0))=x
S= *_i32(a,uint32(i))
y=2
k=int32(int64(int32(uint32(S)>>(uint(v)%32))&w<<(uint(j+y)%32))|int64(x))
*_i32(a,uint32(l0))=k
l=u+y
if b&14!=l{i=i+40
j=j+4
t=k
u=l
goto k
}
if b&1==0{c=b
goto b
}
z=k
n=l
goto f
g:o=c<<1+2
D=c
E=B
F=C
l:G=1
H=D+G
I=int32(int64(E)|int64(f<<(uint(o)%32)))
J=F-G
if J!=0{o=o+2
D=H
E=I
F=J
goto l
}
p=H
q=I
goto h
i:e=p<<1+8
K=q
L=p-12
m:N=4
O=int32(int64(int32(int64(int32(int64(int32(int64(K)|int64(f<<(uint(e-6)%32))))|int64(f<<(uint(e-N)%32))))|int64(f<<(uint(e-2)%32))))|int64(f<<(uint(e)%32)))
P=L+N
if P!=0{e=e+8
K=O
L=P
goto m
}
Q=O
goto j
}
func Fn12089(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,k,l,g,h,n,b,d,o,p,q,r,s,t,u,v int32
var i,w,j,x,y,z,c,A,B,C,D,E,F,G,e,H int32
var I int32
var J,K int64
_,_=s,D
f=int32(*_u8(a,uint32(l1)+8))
if l3==2{goto d
}
if l2==0{goto a
}
if f==10{goto a
}
if f==0{goto e
}
f:e=Fn11437(m)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i64(a,uint32(e))=111669149697
*_i32(a,uint32(e)+24)=l2
I= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=778
K= *_i64(a,uint32(l1))
*_i32(a,uint32(l1))=e
*_i32(a,uint32(e)+16)=I
*_i64(a,uint32(e)+8)=K
a:return
d:if 3<=uint32(f){goto g
}
g=1
h:if l2==0{goto a
}
if g==0{goto a
}
h= *_i32(a,uint32(l2)+28)
if h&33554431==0{goto a
}
if h&128!=0{goto a
}
n=m.G0
b=n-32
m.G0=b
J= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+16)=J
d=Fn11835(m,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l2)+20)
q= *_i32(a,uint32(p)+4)
r= *_i32(a,uint32(l2)+8)
s=Fn11837(m,r,b+28,b+24,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(b))=q
*_i32(a,uint32(b)+8)=d
u= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+4)=u
Fn13878(m,9203698,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
i= *_i32(a,uint32(d)+4)
if i&64!=0{goto c
}
w= *_i32(a,uint32(d))
j=w-1
*_i32(a,uint32(d))=j
if j!=0{goto c
}
if i&128!=0{goto i
}
Fn11415(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c:m.G0=b+32
if l0==0{goto a
}
*_i32(a,uint32(l0)+8)=15
return
g:if f!=10{goto a
}
k= *_i32(a,uint32(l1))
l=int32(*_u8(a,uint32(k)+16))
g=base.B2i32(uint32(l)<3)
goto h
b:return
i:Fn38023(m,d)
a=m.M
goto c
e:y=int32(*_u8(a,uint32(l2)+28))
if y&2!=0{*_i32(a,uint32(l1)+8)=1
goto f
}
z=m.G0
c=z-16
m.G0=c
A= *_i32(a,uint32(l2)+20)
B= *_i32(a,uint32(A)+4)
C= *_i32(a,uint32(l2)+8)
D=Fn11837(m,C,c+12,c+8,0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(c))=B
F= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+4)=F
Fn13876(m,0,8989820,c)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
m.G0=c+16
if l0==0{goto a
}
*_i32(a,uint32(l0)+8)=15
return
}
func Fn12425(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,g,c,r,s,t,u,v,h,i,w,b,j,x,k,l int32
var y,z,A,B,C,D,E,F,G,H,I,d,J,K,L,N int32
var n,O,o,P,Q,e int32
var f,R,p float64
var S,T int64
_,_=u,L
q= *_i32(a,uint32(l1)+4)
g=l0+q
c= *_i32(a,uint32(g)+8)
if c==3{goto g
}
if uint32(c)<=3{goto h
}
*_i32(a,uint32(l0))=l1
b=g
i:j=int32(*_u8(a,uint32(b)+8))
if j!=10{goto j
}
F= *_i32(a,uint32(b))
b=F+8
goto i
g:return l1+28
d:return e
e:P=Fn12112(m,l0,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
e=P
goto d
h:if c!=0{goto k
}
*_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
s= *(*int32)(unsafe.Add(a,_consts[64]))
if s!=0{t= *_i32(a,uint32(l0))
return t
}
k:u=27830836
v= *(*int32)(unsafe.Add(a,_consts[88]))
h=v-1
*(*int32)(unsafe.Add(a,_consts[88]))=h
i= *_i32(a,uint32(l1)+8)
if h==0{goto l
}
m:w=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if w==1{o=i
goto e
}
e=i
goto d
c:return 0
l: *(*int32)(unsafe.Add(a,_consts[88]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
f:J= *(*int32)(unsafe.Add(a,_consts[64]))
if J!=0{goto n
}
L=27830836
N= *(*int32)(unsafe.Add(a,_consts[88]))
n=N-1
*(*int32)(unsafe.Add(a,_consts[88]))=n
if n==0{goto o
}
p:O=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if O!=1{e=d
goto d
}
o=d
goto e
a:d=l1+28
goto f
b:I= *_i32(a,uint32(l1)+8)
d=I
goto f
q:T= *_i64(a,uint32(b))
if T!=0{goto a
}
goto b
r:G= *_i32(a,uint32(b))
H= *_i32(a,uint32(G)+24)
if H==0{goto b
}
goto a
j:switch j-3{case 0:goto a
case 1:goto q
case 2:goto s
case 3:goto t
case 4:case 5:goto u
case 6:goto v
default:goto b
}
goto r
v:E= *_i32(a,uint32(b))
S= *_i64(a,uint32(E)+8)
if S!=0{goto a
}
goto b
u:z= *_i32(a,uint32(b))
A= *_i32(a,uint32(z)+20)
B= *_i32(a,uint32(A)+72)
if B==3658{goto a
}
C=Fn13669(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
if C!=0{goto a
}
goto b
t:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+16)
if 1<uint32(l){goto a
}
if l==0{goto b
}
y=int32(*_u8(a,uint32(k)+20))
if y!=48{goto a
}
goto b
s:f= *_f64(a,uint32(b))
if base.F64_ne(f,f)!=0{goto w
}
p=f
x:if base.F64_ne(p,float64(0))!=0{goto a
}
goto b
w:Fn13644(m,18)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
R= *_f64(a,uint32(b))
p=R
goto x
n:K= *_i32(a,uint32(l0))
return K
o: *(*int32)(unsafe.Add(a,_consts[88]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
}
func Fn12428(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,g,c,r,s,h,i,t,u,v,w,b,j,x,k,l int32
var y,z,A,B,C,D,E,F,G,H,I,d,J,K,L,N int32
var n,O,o,P,Q,e int32
var f,R,p float64
var S,T int64
_,_=r,L
q= *_i32(a,uint32(l1)+4)
g=l0+q
c= *_i32(a,uint32(g)+8)
if c==3{goto g
}
if uint32(c)<=3{goto h
}
*_i32(a,uint32(l0))=l1
b=g
i:j=int32(*_u8(a,uint32(b)+8))
if j!=10{goto j
}
F= *_i32(a,uint32(b))
b=F+8
goto i
d:return e
e:P=Fn12112(m,l0,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
e=P
goto d
g:r=27830836
s= *(*int32)(unsafe.Add(a,_consts[88]))
h=s-1
*(*int32)(unsafe.Add(a,_consts[88]))=h
i= *_i32(a,uint32(l1)+8)
if h==0{goto k
}
l:t=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if t==1{o=i
goto e
}
e=i
goto d
k: *(*int32)(unsafe.Add(a,_consts[88]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
h:if c!=0{goto m
}
*_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
v= *(*int32)(unsafe.Add(a,_consts[64]))
if v!=0{w= *_i32(a,uint32(l0))
return w
}
m:return l1+28
c:return 0
f:J= *(*int32)(unsafe.Add(a,_consts[64]))
if J!=0{goto n
}
L=27830836
N= *(*int32)(unsafe.Add(a,_consts[88]))
n=N-1
*(*int32)(unsafe.Add(a,_consts[88]))=n
if n==0{goto o
}
p:O=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if O!=1{e=d
goto d
}
o=d
goto e
a:I= *_i32(a,uint32(l1)+8)
d=I
goto f
b:d=l1+28
goto f
q:T= *_i64(a,uint32(b))
if T!=0{goto a
}
goto b
r:G= *_i32(a,uint32(b))
H= *_i32(a,uint32(G)+24)
if H==0{goto b
}
goto a
j:switch j-3{case 0:goto a
case 1:goto q
case 2:goto s
case 3:goto t
case 4:case 5:goto u
case 6:goto v
default:goto b
}
goto r
v:E= *_i32(a,uint32(b))
S= *_i64(a,uint32(E)+8)
if S!=0{goto a
}
goto b
u:z= *_i32(a,uint32(b))
A= *_i32(a,uint32(z)+20)
B= *_i32(a,uint32(A)+72)
if B==3658{goto a
}
C=Fn13669(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
if C!=0{goto a
}
goto b
t:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+16)
if 1<uint32(l){goto a
}
if l==0{goto b
}
y=int32(*_u8(a,uint32(k)+20))
if y!=48{goto a
}
goto b
s:f= *_f64(a,uint32(b))
if base.F64_ne(f,f)!=0{goto w
}
p=f
x:if base.F64_ne(p,float64(0))!=0{goto a
}
goto b
w:Fn13644(m,18)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
R= *_f64(a,uint32(b))
p=R
goto x
n:K= *_i32(a,uint32(l0))
return K
o: *(*int32)(unsafe.Add(a,_consts[88]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
}
func Fn12610(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,b,w,x,y,f,h,z,A,o,B,d,i,c int32
var C,D,j,E,F,G,e,H,I,g,J,K,L,N,O,k int32
var p,l,P,Q,R,S,q,T,U,n,V,r,W,s,X,Y int32
var Z int32
var aa int64
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
b=v-16
m.G0=b
*_i32(a,uint32(l0))=l1
w= *_i32(a,uint32(l1)+16)
x= *_i32(a,uint32(l1)+8)
y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
f= *_i32(a,uint32(l0)+16)
h=l0+x
z=int32(*_u8(a,uint32(h)+8))
if z==6{goto g
}
o=Fn13655(m,h)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
d=o
i=o
h:c=l0+y
C= *_i32(a,uint32(f)+20)
D= *_i32(a,uint32(C)+36)
j=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,i,1,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if j==0{goto i
}
O=int32(*_u8(a,uint32(j)+8))
if O!=15{k=j
goto d
}
*_i32(a,uint32(c)+8)=15
a:if d==0{goto c
}
R=int32(*_u8(a,uint32(d)+4))
if R&64!=0{goto c
}
S= *_i32(a,uint32(d))
q=S-1
*_i32(a,uint32(d))=q
if q!=0{goto c
}
Fn11415(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
c:U= *_i32(a,uint32(l1)+8)
n=l0+U
V=int32(*_u8(a,uint32(n)+9))
if V==0{goto e
}
r= *_i32(a,uint32(n))
W= *_i32(a,uint32(r))
s=W-1
*_i32(a,uint32(r))=s
if s!=0{goto e
}
X= *_i32(a,uint32(n))
Fn13802(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
e:Z= *_i32(a,uint32(l0))
m.G0=b+16
return Z+28
f:base.Wasm_trap_unreachable()
for{}
g:A= *_i32(a,uint32(h))
d=0
i=A
goto h
b:return 0
d: *_i32(a,uint32(c)+8)=12
*_i32(a,uint32(c))=k
p=w&3
if p==0{goto a
}
l= *_i32(a,uint32(b)+8)
if l==0{goto a
}
P= *_i32(a,uint32(l)+28)
if P&33554431==0{goto a
}
Fn12089(m,c,k,l,p)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
goto a
i:F= *_i32(a,uint32(f)+20)
G= *_i32(a,uint32(F)+20)
e=m.T0[G].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,i,1,b,c)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if c==e{goto j
}
N= *(*int32)(unsafe.Add(a,_consts[64]))
if N==0{k=e
goto d
}
*_i32(a,uint32(c)+8)=15
goto a
j:I=int32(*_u8(a,uint32(e)+8))
if I!=10{goto a
}
g= *_i32(a,uint32(e))
J= *_i32(a,uint32(g))
if J!=1{goto a
}
aa= *_i64(a,uint32(g)+8)
K= *_i32(a,uint32(g)+16)
*_i32(a,uint32(e)+8)=K
*_i64(a,uint32(e))=aa
Fn11458(m,g)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
goto a
goto a
}
func Fn12813(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,c,y,e,i,j,k,z,A,B,l,g,C,D,d,E int32
var F,G,H,I,n,J,K,h,L,o,N,p,O,P,q,Q int32
var R,S,r,s,T,t,u,U,V,W,v,b,X,Y,Z,aa int32
var ab,w,f int32
var ac,ad,ae int64
x=m.G0
c=x-32
m.G0=c
y= *_i32(a,uint32(l1)+4)
e=l0+y
i=int32(*_u8(a,uint32(e)+8))
if i!=6{goto f
}
aa= *_i32(a,uint32(e))
ae=int64(*_u32(a,uint32(aa)+16))
ab= *_i32(a,uint32(l1)+12)
w=l0+ab
*_i32(a,uint32(w)+8)=4
*_i64(a,uint32(w))=ae
f=l1+28
c:m.G0=c+32
return f
f:if i!=10{g=e
goto d
}
j= *_i32(a,uint32(e))
k=j+8
z=int32(*_u8(a,uint32(j)+16))
if z!=6{g=k
goto d
}
A= *_i32(a,uint32(k))
ac=int64(*_u32(a,uint32(A)+16))
B= *_i32(a,uint32(l1)+12)
l=l0+B
*_i32(a,uint32(l)+8)=4
*_i64(a,uint32(l))=ac
f=l1+28
goto c
d: *_i32(a,uint32(l0))=l1
C=int32(*_u8(a,uint32(g)+8))
if C==0{goto g
}
d=g
h:E= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(E)+4)
if 0<=F{goto i
}
j:S= *(*int32)(unsafe.Add(a,_consts[64]))
if S==0{goto k
}
l:Y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Y)+8)=0
e:Z= *_i32(a,uint32(l0))
f=Z+28
goto c
g:Fn12084(m,l0)
a=m.M
D=m.ExcPending
if D==0{d=28089048
goto h
}
b:return 0
i:G=int32(*_u8(a,uint32(d)+8))
if G==1{goto m
}
h= *_i32(a,uint32(d))
L= *_i32(a,uint32(d)+4)
o= *_i32(a,uint32(d)+8)
*_i32(a,uint32(c)+24)=o
*_i32(a,uint32(c)+20)=L
*_i32(a,uint32(c)+16)=h
if o&65280!=0{goto n
}
o:p=Fn11521(m,c+16,1)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if p!=0{goto p
}
Fn13803(m,c+16)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
goto j
m:Fn13870(m,8192,9043864,0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(l1)+12)
n=l0+I
*_i32(a,uint32(n)+8)=4
*_i64(a,uint32(n))=0
J= *(*int32)(unsafe.Add(a,_consts[64]))
if J==0{goto e
}
K= *_i32(a,uint32(l0))
f=K
goto c
n:N= *_i32(a,uint32(h))
*_i32(a,uint32(h))=N+1
goto o
p:ad=int64(*_u32(a,uint32(p)+16))
P= *_i32(a,uint32(l1)+12)
q=l0+P
*_i32(a,uint32(q)+8)=4
*_i64(a,uint32(q))=ad
Fn13803(m,c+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
goto e
k:r=int32(*_u8(a,uint32(d)+8))
if r==10{goto q
}
t=d
u=r
r:switch u&255-2{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
case 5:goto x
case 6:goto y
case 7:goto z
case 8,9,13,15:goto A
case 10:goto B
case 11:goto C
case 12:goto D
case 14:goto E
case 16:goto F
case 17:goto G
default:v=8793884
}
H:b=v
a: *_i32(a,uint32(c))=b
Fn13878(m,8756592,c)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto l
F:v=8787396
goto H
t:b=8879606
goto a
s:b=8905609
goto a
A:base.Wasm_trap_unreachable()
for{}
G:b=8524527
goto a
E:b=9023364
goto a
D:b=9017202
goto a
x:b=8423666
goto a
C:b=8952703
goto a
B:b=8952984
goto a
z:b=8987399
goto a
w:b=8850815
goto a
v:b=8524692
goto a
u:b=8482294
goto a
y:U= *_i32(a,uint32(t))
V= *_i32(a,uint32(U)+16)
W= *_i32(a,uint32(V)+4)
b=W+20
goto a
q:s= *_i32(a,uint32(d))
T=int32(*_u8(a,uint32(s)+16))
t=s+8
u=T
goto r
}
func Fn12891(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,y,z,h,i,j,A,B,e,k,C,f,D,b,l,n int32
var E,o,F,G,H,I,J,K,p,L,d,N,O,q,P,r int32
var Q,R,s,t,S,T,U,u,v,V,w,W,X,g,c,Y int32
_,_=Q,T
x=m.G0
y=m.G4
if x-y<65536{goto f
}
z=m.G0
m.G0=z-32
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+8)
i=l0+h
j=int32(*_u8(a,uint32(i)+8))
if j==0{goto g
}
e=i
k=j
h:if k&255==6{goto i
}
f=Fn13649(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if f==0{d=1
goto j
}
b=f
l=f
k:n= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(l1)+16)
o=E&1
F= *_i32(a,uint32(n)+20)
G= *_i32(a,uint32(F)+40)
H=m.T0[G].(func(*base.Module,int32,int32,int32,int32)int32)(m,n,l,o,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if b==0{goto c
}
J=int32(*_u8(a,uint32(b)+4))
if J&64!=0{goto c
}
K= *_i32(a,uint32(b))
p=K-1
*_i32(a,uint32(b))=p
if p!=0{goto c
}
Fn11415(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c:d=base.B2i32(H==o)
j:N= *(*int32)(unsafe.Add(a,_consts[64]))
if N!=0{goto l
}
q=int32(*_u8(a,uint32(l1)+27))
if q!=18{goto m
}
if d==0{goto n
}
Q=27830836
R= *(*int32)(unsafe.Add(a,_consts[88]))
s=R-1
*(*int32)(unsafe.Add(a,_consts[88]))=s
t= *_i32(a,uint32(l1)+36)
if s==0{goto o
}
p:S=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if S==1{w=t
goto d
}
g=t
e:c=g
b:Y=m.G0
m.G0=Y+32
return c
f:base.Wasm_trap_unreachable()
for{}
g:Fn12090(m,h,l0)
a=m.M
A=m.ExcPending
if A==0{B=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
e=28089048
k=B
goto h
}
a:return 0
i:C= *_i32(a,uint32(e))
b=0
l=C
goto k
l:O= *_i32(a,uint32(l0))
c=O
goto b
d:W=Fn12112(m,l0,w)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
g=W
goto e
q:if d!=0{goto r
}
T=27830836
U= *(*int32)(unsafe.Add(a,_consts[88]))
u=U-1
*(*int32)(unsafe.Add(a,_consts[88]))=u
v= *_i32(a,uint32(l1)+36)
if u==0{goto s
}
t:V=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if V!=1{g=v
goto e
}
w=v
goto d
m:if q==34{goto q
}
P= *_i32(a,uint32(l1)+12)
if d!=0{goto u
}
r=3
v: *_i32(a,uint32(l0+P)+8)=r
c=l1+28
goto b
u:r=2
goto v
n:c=l1+56
goto b
o: *(*int32)(unsafe.Add(a,_consts[88]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
r:c=l1+56
goto b
s: *(*int32)(unsafe.Add(a,_consts[88]))=65536
m.Gophper.Yield(m)
a=m.M
goto t
}
func Fn13350(m*base.Module,l0 int32){a:=m.M
var y,z,j,T,k,g,A,p,B,C,q,c,U,D,V,W int32
var d,r,E,F,X,Y,Z,aa,G,H,h,ab,e,ac,ad,I int32
var ae,b,f,af,J,K,s,ag,L,t,N,l,n,O,ah,ai int32
var P,u,Q,v,o,w,aj,ak,al,i,am,R int32
var S,an,ao,x,ap int64
_=an
y= *_i32(a,uint32(l0)+24)
if y==0{goto b
}
z=2
j=y<<(uint(z)%32)
T=int32(*_u8(a,uint32(l0)))
if T==z{goto j
}
V=Fn11413(m,j)
a=m.M
W=m.ExcPending
if W!=0{goto e
}
d=V
f: *_i32(a,uint32(l0)+224)=d
if j!=0{goto k
}
l:r= *_i32(a,uint32(l0)+8)
if r==0{goto g
}
E= *_i32(a,uint32(r)+24)
if E==0{goto g
}
F=E<<2
if F!=0{goto m
}
n:Y= *_i32(a,uint32(l0)+24)
Z= *_i32(a,uint32(l0)+8)
aa= *_i32(a,uint32(Z)+24)
if Y==aa{goto b
}
g:G= *_i32(a,uint32(l0)+124)
if G==0{goto b
}
H= *_i32(a,uint32(l0)+120)
h=H
o:ab=int32(*_u8(a,uint32(h)+8))
if ab==0{goto c
}
e= *_i32(a,uint32(h))
ac= *_i32(a,uint32(e)+20)
if ac!=l0{goto c
}
ad=int32(*_u16(a,uint32(e)+4))
if ad&528!=0{goto c
}
I= *_i32(a,uint32(e)+32)
ae=int32(*_u8(a,uint32(I)+5))
if ae&2==0{i=I
goto a
}
b= *_i32(a,uint32(h)+24)
f=e
p:af= *_i32(a,uint32(f)+20)
J= *_i32(a,uint32(af)+8)
if J==0{i=f
goto a
}
K=J+104
S= *_i64(a,uint32(b)+8)
if S==0{goto q
}
x=S
r:s= *_i32(a,uint32(K)+16)
ag= *_i32(a,uint32(K)+12)
L= *_i32(a,uint32(s+(ag|base.I32_wrap_i64(x))<<2))
if L== -1{goto s
}
t=L+s
N= *_i32(a,uint32(t)+24)
if N==b{v=t
goto h
}
l=t
n=N
t:ap= *_i64(a,uint32(l)+16)
if ap!=x{goto d
}
if n==0{goto d
}
O= *_i32(a,uint32(n)+16)
ah= *_i32(a,uint32(b)+16)
if O!=ah{goto d
}
ai=Fn37983(m,n+20,b+20,O)
a=m.M
if ai==0{v=l
goto h
}
d:P= *_i32(a,uint32(l)+12)
if P== -1{goto u
}
u=P+s
Q= *_i32(a,uint32(u)+24)
if Q!=b{l=u
n=Q
goto t
}
v=u
h:o=v
i:if o==0{i=f
goto a
}
w= *_i32(a,uint32(o))
aj= *_i32(a,uint32(w)+32)
ak= *_i32(a,uint32(e)+32)
if aj!=ak{i=f
goto a
}
al=int32(*_u8(a,uint32(w)+5))
if al&2==0{f=w
goto p
}
i=f
a:am= *_i32(a,uint32(i))
*_i32(a,uint32(d+int32(uint32(am-32)>>2)&1073741820))=e
c:R=h+32
if R!=H+G<<5{h=R
goto o
}
b:return
j:k=(j+4)& -8
g= *(*int32)(unsafe.Add(a,_consts[91]))
A= *_i32(a,uint32(g)+4)
p= *_i32(a,uint32(g))
if uint32(k)<=uint32(A-p){goto v
}
B=k+16
C=A-g
if uint32(C)<uint32(B){goto w
}
q=C
x:c=Fn11462(m,q)
a=m.M
U=m.ExcPending
if U!=0{goto e
}
*_i32(a,uint32(c)+8)=g
*(*int32)(unsafe.Add(a,_consts[91]))=c
*_i32(a,uint32(c)+4)=c+q
D=c+16
*_i32(a,uint32(c))=D+k
d=D
goto f
v: *_i32(a,uint32(g))=p+k
d=p
goto f
w:q=B
goto x
e:return
k:base.MemoryFill(m,d,int32(0),j)
goto l
m:X= *_i32(a,uint32(r)+224)
base.MemoryCopy(m,d,X,F)
goto n
q:an=Fn13772(m,b)
a=m.M
ao= *_i64(a,uint32(b)+8)
x=ao
goto r
s:o=0
goto i
u:o=0
goto i
}
func Fn14016(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,k,l,e,f,n,u,o,b,v,i,w,p,d,x,g int32
var q,r,s,c,y,j,z,A,B,C,D,t,E int32
_,_,_=A,B,E
h=0
k=l1& -24577
l=1
switch l0-l{case 0:goto e
case 1:goto f
case 2:e=h
f=l
goto a
default:}
e=1
f= -1
a:n=k-3
if uint32(n)<=4{goto g
}
if e==0{goto b
}
h: *(*int32)(unsafe.Add(a,_consts[0]))=5
return-1
f:e=h
f=10
goto a
e:e=h
f=2
goto a
b: *(*int32)(unsafe.Add(a,_consts[0]))=66
return-1
i:b=Fn14064(m,8511363,67108864,0)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
if 0<=b{goto j
}
t= -1
k:return t
g:if e!=0{goto h
}
u= *_i32(a,uint32(n<<2)+uint32(_consts[92]))
o= *_i32(a,uint32(u)+4)
if 0<=o{goto i
}
goto b
l:E=Fn37744(m,b)
a=m.M
*(*int32)(unsafe.Add(a,_consts[0]))=48
return-1
c:return 0
j:i= *(*int32)(unsafe.Add(a,_consts[93]))
if b<i{goto m
}
if i!=0{goto n
}
p=64
o:d=p
p:if d<=b{d=d<<1
goto p
}
x= *(*int32)(unsafe.Add(a,_consts[94]))
g=Fn38025(m,x,d*12)
a=m.M
if g==0{goto l
}
q= *(*int32)(unsafe.Add(a,_consts[93]))
r=(d-q)*12
if r!=0{goto q
}
r: *(*int32)(unsafe.Add(a,_consts[93]))=d
*(*int32)(unsafe.Add(a,_consts[94]))=g
s=g
s:c=s+b*12
*_i64(a,uint32(c))=0
*_i32(a,uint32(c)+8)=0
y=1
*_u8(a,uint32(c))=uint8(y)
j=m.Gophper.Sock_open(m,b,f,o,l2)
a=m.M
if j!=0{goto t
}
*_i32(a,uint32(c)+8)=k
*_i32(a,uint32(c)+4)=l0
D=int32(uint32(l1)>>14)&1
*_u8(a,uint32(c)+1)=uint8(D)
t=b
goto k
m:w= *(*int32)(unsafe.Add(a,_consts[94]))
s=w
goto s
n:p=i
goto o
q:base.MemoryFill(m,g+q*12,int32(0),r)
goto r
t:z=0
*_u8(a,uint32(c))=uint8(z)
A=Fn37744(m,b)
a=m.M
if j==27{goto u
}
d: *(*int32)(unsafe.Add(a,_consts[0]))=j
return-1
u:B=Fn14117(m)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
goto d
goto d
}
func Fn14566(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,B,b,l,n,o,g,c,C,D,E,F,G,H,I int32
var J,p,e,K,j,L,N,q,O,P,Q,R,r,S,T,U int32
var V,s,W,X,Y,Z,aa,ab,ac,ad,t,ae,i,h,d,af int32
var ag,ah,ai,aj,ak,al,am,u,f,an,k,ao,ap,v,aq,ar int32
var as,at,w,au,av,aw,ax,x,ay,az,aA,aB,aC,aD,aE,aF int32
var y,aG,aH int32
z=m.G0
A=m.G4
if z-A<65536{goto i
}
B=m.G0
m.G0=B-32
if l1!=0{goto j
}
k:aH=m.G0
m.G0=aH+32
return
i:base.Wasm_trap_unreachable()
for{}
j:b=l1
l:l= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(b)+28)
if n==0{goto d
}
o= *_i32(a,uint32(n))
if o==29{goto m
}
i=o
n:if i==63{goto e
}
if i==121{goto e
}
if i!=83{goto d
}
e:h=84
d=27832384
o:af= *_i32(a,uint32(d-96))
if af==h{goto p
}
ag= *_i32(a,uint32(d+-64))
if ag==h{goto q
}
ah= *_i32(a,uint32(d-32))
if ah==h{goto r
}
ai= *_i32(a,uint32(d))
if ai==h{u=d
goto f
}
aj= *_i32(a,uint32(d+32))
if aj==h{goto s
}
ak= *_i32(a,uint32(d- -64))
if ak==h{goto t
}
al= *_i32(a,uint32(d+96))
if al==h{goto u
}
am= *_i32(a,uint32(d+128))
if am==h{goto v
}
if uint32(d+160)<27837152{d=d+256
goto o
}
f=0
b:an= *_i32(a,uint32(f))
k=Fn14731(m,l0,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn14607(m,l0,b,k,617,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
v= *_i32(a,uint32(l0)+uint32(_consts[95]))
aq= *_i32(a,uint32(k)+32)
ar= *_i32(a,uint32(v))
as= *_i32(a,uint32(ar)+8)
m.T0[as].(func(*base.Module,int32,int32))(m,v,aq)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
w= *_i32(a,uint32(l0)+uint32(_consts[95]))
au= *_i32(a,uint32(w))
av= *_i32(a,uint32(au)+8)
m.T0[av].(func(*base.Module,int32,int32))(m,w,k)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b)+60)=1
*_i32(a,uint32(b)+44)=5
ax= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=f
*_i32(a,uint32(b)+24)=ax
x= *_i32(a,uint32(l0)+uint32(_consts[95]))
ay= *_i32(a,uint32(b)+32)
az= *_i32(a,uint32(x))
aA= *_i32(a,uint32(az)+8)
m.T0[aA].(func(*base.Module,int32,int32))(m,x,ay)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l0)+uint32(_consts[95]))
aD= *_i32(a,uint32(f)+4)
aE=Fn14437(m,aC,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(b)+32)=aE
d:y= *_i32(a,uint32(b)+12)
if y!=0{goto w
}
g:if l!=0{b=l
goto l
}
goto k
m:g=118
c=27832384
x:C= *_i32(a,uint32(c-96))
if C==g{goto y
}
D= *_i32(a,uint32(c+-64))
if D==g{goto z
}
E= *_i32(a,uint32(c-32))
if E==g{goto A
}
F= *_i32(a,uint32(c))
if F==g{p=c
goto h
}
G= *_i32(a,uint32(c+32))
if G==g{goto B
}
H= *_i32(a,uint32(c- -64))
if H==g{goto C
}
I= *_i32(a,uint32(c+96))
if I==g{goto D
}
J= *_i32(a,uint32(c+128))
if J==g{goto E
}
if uint32(c+160)<27837152{c=c+256
goto x
}
e=0
c:K= *_i32(a,uint32(e))
j=Fn14731(m,l0,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn14607(m,l0,b,j,617,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
q= *_i32(a,uint32(l0)+uint32(_consts[95]))
O= *_i32(a,uint32(j)+32)
P= *_i32(a,uint32(q))
Q= *_i32(a,uint32(P)+8)
m.T0[Q].(func(*base.Module,int32,int32))(m,q,O)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
r= *_i32(a,uint32(l0)+uint32(_consts[95]))
S= *_i32(a,uint32(r))
T= *_i32(a,uint32(S)+8)
m.T0[T].(func(*base.Module,int32,int32))(m,r,j)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+60)=1
*_i32(a,uint32(b)+44)=5
V= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=e
*_i32(a,uint32(b)+24)=V
s= *_i32(a,uint32(l0)+uint32(_consts[95]))
W= *_i32(a,uint32(b)+32)
X= *_i32(a,uint32(s))
Y= *_i32(a,uint32(X)+8)
m.T0[Y].(func(*base.Module,int32,int32))(m,s,W)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+uint32(_consts[95]))
ab= *_i32(a,uint32(e)+4)
ac=Fn14437(m,aa,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+32)=ac
t= *_i32(a,uint32(b)+28)
if t==0{goto d
}
ae= *_i32(a,uint32(t))
i=ae
goto n
h:e=p
goto c
y:p=c-96
goto h
z:e=c+ -64
goto c
A:e=c-32
goto c
B:e=c+32
goto c
C:e=c- -64
goto c
D:e=c+96
goto c
E:e=c+128
goto c
a:return
f:f=u
goto b
p:u=d-96
goto f
q:f=d+ -64
goto b
r:f=d-32
goto b
s:f=d+32
goto b
t:f=d- -64
goto b
u:f=d+96
goto b
v:f=d+128
goto b
w:Fn14566(m,l0,y)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto g
goto g
}
func Fn15133(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var r,F,e,s,a,c,f,d,g,G,H,t,u,v,I,J int32
var K,w,x,y,j,k,L,l,N,O,P,z,h,i,A,n int32
var o,p,B,q,C,D,E int32
r= *(*int32)(unsafe.Add(b,uint32(l4)))
if r<2{o=l1
p=l3
goto d
}
F= *(*int32)(unsafe.Add(b,uint32(l2)))
e=l1+F
s=l3+r&-2
a=l1
c=l3
e:f=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
d=int32(*(*uint8)(unsafe.Add(b,uint32(c)+1)))
g=f|d<<8
if uint32(g)<=127{goto f
}
if uint32(d)<=7{goto g
}
if d&248!=216{goto h
}
w= -2
if d&220!=216{q=w
goto b
}
if s-c<4{o=a
p=c
goto d
}
x=int32(*(*uint8)(unsafe.Add(b,uint32(c)+3)))
if x&252!=220{q=w
goto b
}
if e-a<4{goto a
}
y=int32(*(*uint8)(unsafe.Add(b,uint32(c)+2)))
j=63
k=128
L=y&j|k
*(*uint8)(unsafe.Add(b,uint32(a)+3))=uint8(L)
l=y|x<<8+g<<10-56613888
N=int32(uint32(l)>>18)|240
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(N)
O=int32(uint32(l)>>6)&j|k
*(*uint8)(unsafe.Add(b,uint32(a)+2))=uint8(O)
P=int32(uint32(l)>>12)&j|k
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(P)
z=4
h=z
i=z
c:A=i+a
n=c+h
if uint32(n)<uint32(s){a=A
c=n
goto e
}
o=A
p=n
d:B=o-l1
C=B
D=p
E=B
i: *(*int32)(unsafe.Add(b,uint32(l2)))=C
*(*int32)(unsafe.Add(b,uint32(l4)))=D-l3
return E
b:C=a-l1
D=c
E=q
goto i
a:q= -3
goto b
f:if uint32(e)<=uint32(a){goto a
}
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(f)
h=2
i=1
goto c
g:if e-a<2{goto a
}
G=f&63|128
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(G)
H=int32(uint32(g)>>6)|192
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(H)
t=2
h=t
i=t
goto c
h:if e-a<3{goto a
}
u=63
v=128
I=f&u|v
*(*uint8)(unsafe.Add(b,uint32(a)+2))=uint8(I)
J=int32(uint32(d)>>4)|224
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(J)
K=int32(uint32(g)>>6)&u|v
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(K)
h=2
i=3
goto c
}
func Fn15135(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var r,F,e,s,a,c,f,d,g,G,H,t,u,v,I,J int32
var K,w,x,y,j,k,L,l,N,O,P,z,h,i,A,n int32
var o,p,B,q,C,D,E int32
r= *(*int32)(unsafe.Add(b,uint32(l4)))
if r<2{o=l1
p=l3
goto d
}
F= *(*int32)(unsafe.Add(b,uint32(l2)))
e=l1+F
s=l3+r&-2
a=l1
c=l3
e:f=int32(*(*uint8)(unsafe.Add(b,uint32(c)+1)))
d=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
g=f|d<<8
if uint32(g)<=127{goto f
}
if uint32(d)<=7{goto g
}
if d&248!=216{goto h
}
w= -2
if d&220!=216{q=w
goto b
}
if s-c<4{o=a
p=c
goto d
}
x=int32(*(*uint8)(unsafe.Add(b,uint32(c)+2)))
if x&252!=220{q=w
goto b
}
if e-a<4{goto a
}
y=int32(*(*uint8)(unsafe.Add(b,uint32(c)+3)))
j=63
k=128
L=y&j|k
*(*uint8)(unsafe.Add(b,uint32(a)+3))=uint8(L)
l=y|x<<8+g<<10-56613888
N=int32(uint32(l)>>18)|240
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(N)
O=int32(uint32(l)>>6)&j|k
*(*uint8)(unsafe.Add(b,uint32(a)+2))=uint8(O)
P=int32(uint32(l)>>12)&j|k
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(P)
z=4
h=z
i=z
c:A=i+a
n=c+h
if uint32(n)<uint32(s){a=A
c=n
goto e
}
o=A
p=n
d:B=o-l1
C=B
D=p
E=B
i: *(*int32)(unsafe.Add(b,uint32(l2)))=C
*(*int32)(unsafe.Add(b,uint32(l4)))=D-l3
return E
b:C=a-l1
D=c
E=q
goto i
a:q= -3
goto b
f:if uint32(e)<=uint32(a){goto a
}
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(f)
h=2
i=1
goto c
g:if e-a<2{goto a
}
G=f&63|128
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(G)
H=int32(uint32(g)>>6)|192
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(H)
t=2
h=t
i=t
goto c
h:if e-a<3{goto a
}
u=63
v=128
I=f&u|v
*(*uint8)(unsafe.Add(b,uint32(a)+2))=uint8(I)
J=int32(uint32(d)>>4)|224
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(J)
K=int32(uint32(g)>>6)&u|v
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(K)
h=2
i=3
goto c
}
func Fn15186(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aG,aH,aI,h,i,aJ,k,J,K,L,N,O,l,P,Q,n int32
var R,S,T,U,j,o,V,W,p,X,Y,q,Z,aa,ab,ac int32
var ad,ae,af,r,s,t,ag,ah,ai,u,aj,aK,v,ak,w,al int32
var x,am,c,an,aL,aM,aN,aO,y,aP,aQ,ao,d,z,ap,A int32
var B,b,aR,aq,aS,aT,aU,ar,aV,aW,as,aX,aY,at,aZ,a0 int32
var au,av,aw,C,ax,D,E,e,F,ay,az,G,aA,aB,aC,H int32
var f,a1,aD,I,aE,aF,a2,g int32
var a3,a4 int64
aG=m.G0
aH=m.G4
if aG-aH<65536{goto k
}
aI=m.G0
h=aI-16
m.G0=h
i= -1
if l0==0{g=i
goto a
}
if l1==0{g=i
goto a
}
aJ= *_i32(a,uint32(l0)+4)
if aJ==0{g=i
goto a
}
k=0
J= *_i32(a,uint32(l0)+16)
K=base.I32_rotl(J,int32(15))
L=J^15104
N=int32(*_u8(a,uint32(l1)))
if N==k{goto l
}
O=L
l=0
P=K
Q=N
m:n=(O+Q)*9
R=base.I32_rotl(n+P,int32(7))*5
S=int32(*_u8(a,uint32(l1+1+l)))
if S!=0{O=n
l=l+1
P=R
Q=S
goto m
}
T=n
U=R
n:j=T*9
o=base.I32_rotl(U+j,int32(7))*5
if l2==0{ad=j
ae=o
goto o
}
V=int32(*_u8(a,uint32(l2)))
if V==0{goto p
}
W=j
p=0
X=o
Y=V
q:q=(W+Y)*9
Z=base.I32_rotl(q+X,int32(7))*5
aa=int32(*_u8(a,uint32(l2+1+p)))
if aa!=0{W=q
p=p+1
X=Z
Y=aa
goto q
}
ab=q
ac=Z
r:ad=ab
ae=ac
o:af=ad*9
r=base.I32_rotl(ae+af,int32(7))*5
s=af^r+base.I32_rotl(r,int32(14))
t=s^r+base.I32_rotl(s,int32(26))
ag=t^s+base.I32_rotl(t,int32(5))
ah=ag^t+base.I32_rotl(ag,int32(24))
ai=h+12
u=0
aj= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(l0)+4)
v=aK-1
ak=v&ah
w=aj+ak*20
al= *_i32(a,uint32(w))
if al==u{goto s
}
x=0
am=al
c=w
t:if am!=ah|-2147483648{goto b
}
an= *_i32(a,uint32(c)+4)
aL= *_i32(a,uint32(l0)+12)
if aL==0{goto d
}
if l1!=an{goto d
}
aM= *_i32(a,uint32(c)+8)
if aM!=l2{goto d
}
aN= *_i32(a,uint32(c)+12)
if aN==k{goto e
}
d:aO=Fn37990(m,an,l1)
a=m.M
if aO!=0{goto b
}
y= *_i32(a,uint32(c)+8)
if l2==0{goto f
}
if y==0{goto f
}
aP=Fn37990(m,y,l2)
a=m.M
if aP==0{goto g
}
b:ao=x+(ak+1)
if ao&v!=0{goto u
}
d=aj
v:z= *_i32(a,uint32(d))
if z==0{A=d
B=u
goto h
}
ap=x+1
if uint32(ap)<=uint32((ao-z)&v){x=ap
am=z
c=d
goto t
}
A=d
B=u
h: *_i32(a,uint32(ai))=B
b=A
w:aR= *_i32(a,uint32(h)+12)
if aR==0{g=i
goto a
}
if l3==0{goto i
}
aq= *_i32(a,uint32(b)+16)
if aq==0{goto i
}
aS= *_i32(a,uint32(b)+4)
m.T0[l3].(func(*base.Module,int32,int32))(m,aq,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
i:aU= *_i32(a,uint32(l0)+12)
if aU!=0{goto j
}
ar= *_i32(a,uint32(b)+4)
if ar!=0{goto x
}
y:as= *_i32(a,uint32(b)+8)
if as!=0{goto z
}
A:at= *_i32(a,uint32(b)+12)
if at==0{goto j
}
aZ= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aZ].(func(*base.Module,int32))(m,at)
a=m.M
a0=m.ExcPending
if a0!=0{goto c
}
j:au= *_i32(a,uint32(l0)+4)
av=1
aw=au-av
C= *_i32(a,uint32(l0))
ax=base.I32_div_s(b-C,int32(20))
D=ax+av
E=ax^ -1
e=b
B:if D&aw!=0{goto C
}
F=C
D:ay= *_i32(a,uint32(F))
if ay!=0{goto E
}
F:G=b+20
if uint32(e)<uint32(b){goto G
}
aD=G
I=b
H:aE=e-I
if aE!=0{goto I
}
J:aF=0
*_i32(a,uint32(e))=aF
a2= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=a2-1
g=aF
a:m.G0=h+16
return g
k:base.Wasm_trap_unreachable()
for{}
l:T=L
U=K
goto n
p:ab=j
ac=o
goto r
s: *_i32(a,uint32(ai))=0
b=w
goto w
e:A=c
B=1
goto h
g:aQ= *_i32(a,uint32(c)+12)
if k|aQ!=0{goto b
}
goto e
f:if l2|y!=0{goto b
}
goto g
u:d=c+20
goto v
c:return 0
x:aV= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aV].(func(*base.Module,int32))(m,ar)
a=m.M
aW=m.ExcPending
if aW!=0{goto c
}
goto y
z:aX= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aX].(func(*base.Module,int32))(m,as)
a=m.M
aY=m.ExcPending
if aY!=0{goto c
}
goto A
C:F=e+20
goto D
E:az=1
if aw&(ay+E)!=0{D=D+az
E=E-az
e=F
goto B
}
goto F
G:aA=C+au*20
aB=aA-G
if aB!=0{goto K
}
L:aC=20
H=aA-aC
f= *_i32(a,uint32(l0))
a1= *_i32(a,uint32(f)+16)
*_i32(a,uint32(H)+16)=a1
a3= *_i64(a,uint32(f)+8)
*_i64(a,uint32(H)+8)=a3
a4= *_i64(a,uint32(f))
*_i64(a,uint32(H))=a4
aD=f+aC
I=f
goto H
K:base.MemoryCopy(m,b,G,aB)
goto L
I:base.MemoryCopy(m,I,aD,aE)
goto J
}
func Fn15457(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,g,j,h,d,k,r,s,E,F,b,l,t,u,v,w int32
var x,y,f,n,z,i,e,o,A,B,G,H,c,p,C,D int32
q=0
g= *_i32(a,uint32(l1))
j=int32(*_u8(a,uint32(g)))
if l0==q{goto i
}
h=1
d=int32(*_u8(a,uint32(g)))
if uint32((d-48)&255)<10{b=h
goto a
}
if uint32((d&223-65)&255)<26{b=h
goto a
}
if uint32(d-45)<2{b=h
goto a
}
if d==95{b=h
goto a
}
if d==126{b=h
goto a
}
k=base.I32_extend8_s(d)
r= *_i32(a,uint32(l0)+36)
if r&1!=0{goto j
}
if r&4==0{goto k
}
if k<33{b=1
goto a
}
if k==33{b=0
goto a
}
F=int32(*_u8(a,uint32(d)+uint32(_consts[96])))
b=F
a:if b&255!=0{goto c
}
l=j-33
if 31<uint32(l){goto d
}
if int32(1)<<(uint(l)%32)&-1778380823!=0{goto c
}
if l!=4{goto d
}
t=int32(*_u8(a,uint32(g)+1))
if uint32((t-48)&255)<10{goto g
}
switch t&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto g
default:}
d:return l3^1
c:v=l2&255
if j==v{goto d
}
w=g
x=j
l:if x==37{goto m
}
y=1
n:f=w+y
n=int32(*_u8(a,uint32(f)))
z=0
if l0==z{goto o
}
i=1
e=int32(*_u8(a,uint32(f)))
if uint32((e-48)&255)<10{c=i
goto b
}
if uint32((e&223-65)&255)<26{c=i
goto b
}
if uint32(e-45)<2{c=i
goto b
}
if e==95{c=i
goto b
}
if e==126{c=i
goto b
}
o=base.I32_extend8_s(e)
A= *_i32(a,uint32(l0)+36)
if A&1!=0{goto p
}
if A&4==0{goto q
}
if o<33{c=1
goto b
}
if o==33{c=0
goto b
}
H=int32(*_u8(a,uint32(e)+uint32(_consts[96])))
c=H
b:if c&255!=0{goto e
}
p=n-33
if 31<uint32(p){goto f
}
if int32(1)<<(uint(p)%32)&-1778380823!=0{goto e
}
if p!=4{goto f
}
C=int32(*_u8(a,uint32(f)+1))
if uint32((C-48)&255)<10{goto h
}
switch C&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto h
default:}
f: *_i32(a,uint32(l1))=f
return 0
i:b=q
goto a
j:s=(k-91)&255
if 35<=uint32(s){b=0
goto a
}
E=int32(*_u8(a,uint32(s)+uint32(_consts[97])))
b=E
goto a
k:b=0
goto a
g:u=int32(*_u8(a,uint32(g)+2))
if uint32((u-48)&255)<10{goto c
}
switch u&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto c
default:goto d
}
m:y=3
goto n
e:if v!=n{w=f
x=n
goto l
}
goto f
o:c=z
goto b
p:B=(o-91)&255
if 35<=uint32(B){c=0
goto b
}
G=int32(*_u8(a,uint32(B)+uint32(_consts[97])))
c=G
goto b
q:c=0
goto b
h:D=int32(*_u8(a,uint32(f)+2))
if uint32((D-48)&255)<10{goto e
}
switch D&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto e
default:goto f
}
}
func Fn15639(m*base.Module,l0 int32,l1 int32){a:=m.M
var aV,aW,W,r,s,X,aX,Y,b,aY,aZ,Z,aa,a0,a1,ab int32
var t,u,ac,a2,ad,c,ae,v,w,af,a3,ag,d,a4,ah,x int32
var y,ai,a5,aj,e,ak,z,A,al,a6,am,f,an,B,C,ao int32
var a7,ap,g,aq,D,E,ar,a8,as,h,at,F,G,au,a9,av int32
var i,aw,H,I,ax,ba,ay,j,bb,bc,az,aA,bd,be,aB,J int32
var K,aC,bf,aD,k,aE,L,N,aF,bg,aG,l,aH,O,P,aI int32
var bh,aJ,n,bi,bj,aK,o,aL,bk,Q,aM,R,S,aN,bl,aO int32
var p,bm,T,aP,U,V,aQ,bn,aR,q,aS,bo,bp,aT,aU,bq int32
var br int32
aV= *_i32(a,uint32(l0)+360)
if aV&67117056!=0{goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[98]))
if aW==0{goto a
}
W=8792282
if l1==W{goto t
}
if l1==0{goto u
}
r=l1
s=W
v:X=int32(*_u8(a,uint32(r)))
aX=int32(*_u8(a,uint32(s)))
if X!=aX{goto w
}
Y=1
if X!=0{r=r+Y
s=s+Y
goto v
}
b=1
d:if b!=0{goto a
}
aY= *_i32(a,uint32(l0)+188)
if 0<aY{goto e
}
Fn15642(m,l0,8792282)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
Z= *_i32(a,uint32(l0))
if Z==0{goto e
}
aa= *_i32(a,uint32(Z)+56)
if aa==0{goto e
}
a0= *_i32(a,uint32(l0)+4)
m.T0[aa].(func(*base.Module,int32,int32,int32))(m,a0,8792282,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
e:ab=8419902
if l1==ab{goto x
}
if l1==0{goto y
}
t=l1
u=ab
z:ac=int32(*_u8(a,uint32(t)))
a2=int32(*_u8(a,uint32(u)))
if ac!=a2{goto A
}
ad=1
if ac!=0{t=t+ad
u=u+ad
goto z
}
c=1
f:if c!=0{goto a
}
ae=9090332
if l1==ae{goto B
}
if l1==0{goto C
}
v=l1
w=ae
D:af=int32(*_u8(a,uint32(v)))
a3=int32(*_u8(a,uint32(w)))
if af!=a3{goto E
}
ag=1
if af!=0{v=v+ag
w=w+ag
goto D
}
d=1
g:if d!=0{goto a
}
a4= *_i32(a,uint32(l0)+188)
if 1<a4{goto s
}
ah=8475327
if l1==ah{goto F
}
if l1==0{goto G
}
x=l1
y=ah
H:ai=int32(*_u8(a,uint32(x)))
a5=int32(*_u8(a,uint32(y)))
if ai!=a5{goto I
}
aj=1
if ai!=0{x=x+aj
y=y+aj
goto H
}
e=1
h:if e!=0{goto c
}
ak=8941356
if l1==ak{goto J
}
if l1==0{goto K
}
z=l1
A=ak
L:al=int32(*_u8(a,uint32(z)))
a6=int32(*_u8(a,uint32(A)))
if al!=a6{goto M
}
am=1
if al!=0{z=z+am
A=A+am
goto L
}
f=1
i:if f!=0{goto c
}
an=9141379
if l1==an{goto N
}
if l1==0{goto O
}
B=l1
C=an
P:ao=int32(*_u8(a,uint32(B)))
a7=int32(*_u8(a,uint32(C)))
if ao!=a7{goto Q
}
ap=1
if ao!=0{B=B+ap
C=C+ap
goto P
}
g=1
j:if g!=0{goto c
}
aq=8808059
if l1==aq{goto R
}
if l1==0{goto S
}
D=l1
E=aq
T:ar=int32(*_u8(a,uint32(D)))
a8=int32(*_u8(a,uint32(E)))
if ar!=a8{goto U
}
as=1
if ar!=0{D=D+as
E=E+as
goto T
}
h=1
k:if h!=0{goto c
}
at=8941779
if l1==at{goto V
}
if l1==0{goto W
}
F=l1
G=at
X:au=int32(*_u8(a,uint32(F)))
a9=int32(*_u8(a,uint32(G)))
if au!=a9{goto Y
}
av=1
if au!=0{F=F+av
G=G+av
goto X
}
i=1
l:if i!=0{goto c
}
aw=8908005
if l1==aw{goto Z
}
if l1==0{goto aa
}
H=l1
I=aw
ab:ax=int32(*_u8(a,uint32(H)))
ba=int32(*_u8(a,uint32(I)))
if ax!=ba{goto ac
}
ay=1
if ax!=0{H=H+ay
I=I+ay
goto ab
}
j=1
m:if j==0{goto s
}
c:bb= *_i32(a,uint32(l0)+32)
if 2<bb{goto a
}
Fn15642(m,l0,9090332)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
az= *_i32(a,uint32(l0))
if az==0{goto a
}
aA= *_i32(a,uint32(az)+56)
if aA==0{goto a
}
bd= *_i32(a,uint32(l0)+4)
m.T0[aA].(func(*base.Module,int32,int32,int32))(m,bd,9090332,0)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
return
a:return
t:b=1
goto d
u:b=0
goto d
w:b=0
goto d
b:return
x:c=1
goto f
y:c=0
goto f
A:c=0
goto f
B:d=1
goto g
C:d=0
goto g
E:d=0
goto g
s:aB=8590411
if l1==aB{goto ad
}
if l1==0{goto ae
}
J=l1
K=aB
af:aC=int32(*_u8(a,uint32(J)))
bf=int32(*_u8(a,uint32(K)))
if aC!=bf{goto ag
}
aD=1
if aC!=0{J=J+aD
K=K+aD
goto af
}
k=1
n:if k!=0{goto a
}
aE=8933358
if l1==aE{goto ah
}
if l1==0{goto ai
}
L=l1
N=aE
aj:aF=int32(*_u8(a,uint32(L)))
bg=int32(*_u8(a,uint32(N)))
if aF!=bg{goto ak
}
aG=1
if aF!=0{L=L+aG
N=N+aG
goto aj
}
l=1
o:if l!=0{goto a
}
aH=8507682
if l1==aH{goto al
}
if l1==0{goto am
}
O=l1
P=aH
an:aI=int32(*_u8(a,uint32(O)))
bh=int32(*_u8(a,uint32(P)))
if aI!=bh{goto ao
}
aJ=1
if aI!=0{O=O+aJ
P=P+aJ
goto an
}
n=1
p:if n!=0{goto a
}
bi= *_i32(a,uint32(l0)+32)
if 9<bi{goto a
}
bj= *_i32(a,uint32(l0)+188)
if 0<bj{goto ap
}
aq:Fn15642(m,l0,8419902)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
aT= *_i32(a,uint32(l0))
if aT==0{goto a
}
aU= *_i32(a,uint32(aT)+56)
if aU==0{goto a
}
bq= *_i32(a,uint32(l0)+4)
m.T0[aU].(func(*base.Module,int32,int32,int32))(m,bq,8419902,0)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
goto a
F:e=1
goto h
G:e=0
goto h
I:e=0
goto h
J:f=1
goto i
K:f=0
goto i
M:f=0
goto i
N:g=1
goto j
O:g=0
goto j
Q:g=0
goto j
R:h=1
goto k
S:h=0
goto k
U:h=0
goto k
V:i=1
goto l
W:i=0
goto l
Y:i=0
goto l
Z:j=1
goto m
aa:j=0
goto m
ac:j=0
goto m
ad:k=1
goto n
ae:k=0
goto n
ag:k=0
goto n
ah:l=1
goto o
ai:l=0
goto o
ak:l=0
goto o
al:n=1
goto p
am:n=0
goto p
ao:n=0
goto p
ap:aK=0
o=aK
aL=aK
ar:bk= *_i32(a,uint32(l0)+196)
Q= *_i32(a,uint32(bk+o))
aM=8419902
if Q==aM{goto as
}
if Q==0{goto at
}
R=Q
S=aM
au:aN=int32(*_u8(a,uint32(R)))
bl=int32(*_u8(a,uint32(S)))
if aN!=bl{goto av
}
aO=1
if aN!=0{R=R+aO
S=S+aO
goto au
}
p=1
q:if p!=0{goto a
}
bm= *_i32(a,uint32(l0)+196)
T= *_i32(a,uint32(bm+o))
aP=9090332
if T==aP{goto aw
}
if T==0{goto ax
}
U=T
V=aP
ay:aQ=int32(*_u8(a,uint32(U)))
bn=int32(*_u8(a,uint32(V)))
if aQ!=bn{goto az
}
aR=1
if aQ!=0{U=U+aR
V=V+aR
goto ay
}
q=1
r:if q!=0{goto a
}
aS=aL+1
bo= *_i32(a,uint32(l0)+188)
if aS<bo{o=o+4
aL=aS
goto ar
}
goto aq
as:p=1
goto q
at:p=0
goto q
av:p=0
goto q
aw:q=1
goto r
ax:q=0
goto r
az:q=0
goto r
}
func Fn15766(m*base.Module,l0 int32){a:=m.M
var g,D,E,h,i,c,j,k,F,b,l,G,H,n,I,J int32
var K,L,N,d,o,O,p,P,Q,q,R,r,e,s,S,T int32
var U,t,V,W,u,X,Y,v,Z,aa,w,ab,ac,x,ad,ae int32
var y,af,z,f,A,ag,ah,ai,aj,B,ak,al,C,am,an,ao int32
var ap int32
if l0!=0{goto b
}
c:return
b:g= *_i32(a,uint32(l0))
if g!=0{goto d
}
e:h= *_i32(a,uint32(l0)+8)
if h!=0{goto f
}
g:q= *_i32(a,uint32(l0)+16)
if q!=0{goto h
}
i:v= *_i32(a,uint32(l0)+24)
if v!=0{goto j
}
k:w= *_i32(a,uint32(l0)+40)
if w!=0{goto l
}
m:x= *_i32(a,uint32(l0)+44)
if x!=0{goto n
}
o:y= *_i32(a,uint32(l0)+52)
if y!=0{goto p
}
q:ao= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[ao].(func(*base.Module,int32))(m,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto c
d:D= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[D].(func(*base.Module,int32))(m,g)
a=m.M
E=m.ExcPending
if E==0{goto e
}
a:return
f:i= *_i32(a,uint32(l0)+4)
if 0<i{goto r
}
p=h
s:P= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[P].(func(*base.Module,int32))(m,p)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto g
r:c=0
j=i
k=0
t:F= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(F+c))
if b!=0{goto u
}
d=j
v:o=k+1
if o<d{c=c+4
j=d
k=o
goto t
}
O= *_i32(a,uint32(l0)+8)
p=O
goto s
u:l= *_i32(a,uint32(b)+28)
if l!=0{goto w
}
x:n= *_i32(a,uint32(b)+40)
if n!=0{goto y
}
z:K= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[K].(func(*base.Module,int32))(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+4)
d=N
goto v
w:G= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[G].(func(*base.Module,int32))(m,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto x
y:I= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[I].(func(*base.Module,int32))(m,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto z
h:R= *_i32(a,uint32(l0)+12)
if 0<R{goto A
}
u=q
B:X= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[X].(func(*base.Module,int32))(m,u)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto i
A:r=0
e=r
s=r
C:S= *_i32(a,uint32(l0)+16)
T= *_i32(a,uint32(S+e))
Fn15757(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
t=s+1
V= *_i32(a,uint32(l0)+12)
if t<V{e=e+4
s=t
goto C
}
W= *_i32(a,uint32(l0)+16)
u=W
goto B
j:Z= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[Z].(func(*base.Module,int32))(m,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto k
l:ab= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[ab].(func(*base.Module,int32))(m,w)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto m
n:ad= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[ad].(func(*base.Module,int32))(m,x)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto o
p:af= *_i32(a,uint32(l0)+48)
if 0<af{goto D
}
C=y
E:am= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[am].(func(*base.Module,int32))(m,C)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto q
D:z=0
f=z
A=z
F:ag= *_i32(a,uint32(l0)+52)
ah= *_i32(a,uint32(ag+f))
ai= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[ai].(func(*base.Module,int32))(m,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
B=A+1
ak= *_i32(a,uint32(l0)+48)
if B<ak{f=f+4
A=B
goto F
}
al= *_i32(a,uint32(l0)+52)
C=al
goto E
}
func Fn15912(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,c,G,g,H,t,j,k,l,u,v,n,i,o,I int32
var w,J,K,L,f,x,N,O,P,Q,R,S,T,U,V,W int32
var y,X,z,Y,p,q,Z,A,aa,ab,ac,ad,ae,af,B,ag int32
var C,ah,r,s,ai,D,aj,ak,e,d,al,am int32
var E,F int64
_,_=T,ac
h=m.G0
b=h+ -64
m.G0=b
c=Fn15408(m,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if c==0{goto h
}
g=c
i:H=int32(*_u8(a,uint32(g)))
t=H-9
if 23<uint32(t){goto d
}
if int32(1)<<(uint(t)%32)&8388627==0{goto d
}
g=g+1
goto i
b:if d!=0{goto j
}
e:m.G0=b- -64
return e
a:return 0
f:if i==0{goto k
}
if i<=0{e=i
d=c
goto b
}
ac=Fn16054(m,23)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+60)=0
Fn15903(m,h+-4,l0,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+60)
B=Fn15592(m,af,9573572)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+60)=B
C=Fn15592(m,B,9822789)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+32)=c
*_i32(a,uint32(b)+60)=C
F=0
*_i64(a,uint32(b)+36)=F
*_i64(a,uint32(b)+44)=F
r=3037
s=0
Fn15910(m,l0,l1,r,2,s,s,s,C,h+-32)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
D= *_i32(a,uint32(b)+60)
if D==0{e=r
d=c
goto b
}
aj= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aj].(func(*base.Module,int32))(m,D)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
e=r
d=c
goto b
h:i= -1
goto f
d:j=1
k=Fn15204(m,g,-1,j)
a=m.M
if k==0{n=j
goto c
}
if g==k{n=j
goto c
}
l=k
l:u=int32(*_u8(a,uint32(l)))
v=u-9
if 23<uint32(v){goto g
}
if int32(1)<<(uint(v)%32)&8388627==0{goto g
}
l=l+1
goto l
c:i=n
goto f
g:n=base.B2i32(u&255!=0)
goto c
k:o=0
I= *_i32(a,uint32(l1)+40)
if I==2{e=o
d=c
goto b
}
w=Fn16061(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if w!=0{goto m
}
f=c
n:x=Fn15502(m,l1,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if x<0{goto o
}
if x!=0{e=o
d=f
goto b
}
T=Fn16054(m,23)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+60)=0
Fn15903(m,h+-4,l0,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+60)
y=Fn15592(m,W,9576684)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+60)=y
z=Fn15592(m,y,9822789)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b))=f
*_i32(a,uint32(b)+60)=z
E=0
*_i64(a,uint32(b)+4)=E
*_i64(a,uint32(b)+12)=E
p=3037
q=0
Fn15910(m,l0,l1,p,2,q,q,q,z,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
A= *_i32(a,uint32(b)+60)
if A==0{e=p
d=f
goto b
}
aa= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aa].(func(*base.Module,int32))(m,A)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
e=p
d=f
goto b
m:K= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[K].(func(*base.Module,int32))(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f=w
goto n
o: *_i32(a,uint32(l0)+16)=2
O= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=O+1
P= *_i32(a,uint32(l0)+24)
Q= *_i32(a,uint32(l0)+8)
R= *_i32(a,uint32(l0)+4)
Fn15147(m,P,Q,R,16,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=o
d=f
goto b
j:al= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[al].(func(*base.Module,int32))(m,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto e
goto e
}
func Fn16832(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,c,o,p,f,g,q,r,h,s,d,i,t,u,j,v int32
var b,k,w,x,y,l,z,n,A,B,C,D,E int32
var F,G,H,I,J,K,L,N int64
e= *_i32(a,uint32(l1)+8)
if 2<=uint32(e){goto d
}
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9121362,2401,8805671)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=0
Fn16899(m,l0,50,159,h,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
f:d=p<<8|o
i= *_i32(a,uint32(l0)+2256)
if uint32(i)<=uint32(d){goto g
}
b= *_i32(a,uint32(l0)+1900)
if d==0{goto h
}
if b!=0{goto b
}
Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9121362,2424,8805671)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=0
Fn16899(m,l0,80,786691,l,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
d:c= *_i32(a,uint32(l1))
o=int32(*_u8(a,uint32(c)+1))
p=int32(*_u8(a,uint32(c)))
f=2
g=e-f
*_i32(a,uint32(l1)+8)=g
*_i32(a,uint32(l1))=c+f
if g==0{goto f
}
goto e
a:return 0
g:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9121362,2406,8805671)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j=0
Fn16899(m,l0,47,114,j,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
b:n= *_i32(a,uint32(l0)+1896)
A= *_i32(a,uint32(l0)+168)
switch A-3{case 0,4:goto i
default:}
c:F= *_i64(a,uint32(b)+64)
*_i64(a,uint32(l0)+1072)=F
G= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l0)+1064)=G
H= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l0)+1056)=H
I= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l0)+1048)=I
J= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+1040)=J
K= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+1032)=K
L= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+1024)=L
N= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+1016)=N
j:Fn16556(m,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+952)=1
E= *_i32(a,uint32(l0)+1900)
*_i32(a,uint32(l0)+1900)=0
*_i32(a,uint32(l0)+1896)=E
if d!=0{goto k
}
l:return 1
h:if b!=0{goto m
}
k=0
n:if k!=0{goto b
}
*_i32(a,uint32(l0)+952)=1
Fn16556(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+1900)=0
return 1
m:k=base.B2i32(i!=2)
goto n
i:B= *_i32(a,uint32(n)+756)
if B!=0{goto c
}
C= *_i32(a,uint32(b)+756)
if C!=0{goto j
}
goto c
k: *_i32(a,uint32(l0)+2236)=0
goto l
}
func Fn17064(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,z,b,o,p,A,f,B,C,d,D,E,F,G,H,I int32
var J,K,i,L,N,q,O,P,r,s,Q,R,S,t,u,T int32
var j,k,v,U,V,w,l,W,X,e,g,Y,Z,aa,x,ab int32
var ac,n,y,ad,ae,c int32
var af int64
_,_=B,E
h=0
z=m.G0
b=z-80
m.G0=b
*_i32(a,uint32(b)+76)=l3
*_i32(a,uint32(b)+72)=h
o= *_i32(a,uint32(l2))
if l0==h{f=h
goto d
}
p=Fn18587(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if p!=0{f=p
goto d
}
c=0
b:m.G0=b+80
return c
d:B=Fn17932(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=Fn17069(m,l2,l3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn17933(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if d!=0{goto e
}
j=f
k=9115272
f: *_i32(a,uint32(l2))=o
if l1==0{goto g
}
w= *_i32(a,uint32(l1))
if w!=0{goto h
}
l=b+72
i:W=Fn17903(m,l,9234060,k,j,135,l4,l5)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l1))=w
e=l
g=W
j:if g==0{goto c
}
Y=Fn17866(m,g,l2,b+76)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17890(m,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Y==0{goto c
}
x= *_i32(a,uint32(e))
if x==0{goto c
}
ab=Fn18426(m,x,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto c
}
n= *_i32(a,uint32(e))
if l1==0{c=n
goto b
}
*_i32(a,uint32(l1))=n
c=n
goto b
a:return 0
e:G= *_i32(a,uint32(d))
H=Fn16997(m,b,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto k
}
l: *_i32(a,uint32(l2))=o
Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9123975,57,8671966)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
i=0
Fn17930(m,13,203,i,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17071(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=i
goto b
m:if f!=0{u=f
goto n
}
q=b+12
if q!=0{goto o
}
p:r=b+16
s=0
Q= *_i32(a,uint32(b)+12)
R=Fn19064(m,r,50,Q,s)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto q
}
t=s
r:u=t
n:Fn17071(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
j=u
k=8704223
goto f
k:af= *_i64(a,uint32(b))
if uint64(af)<2{goto m
}
goto l
o:O= *_i32(a,uint32(d)+4)
P= *_i32(a,uint32(O))
*_i32(a,uint32(q))=P
goto p
q:t=r
goto r
g:v=b+72
U=Fn17903(m,v,9234060,k,j,135,l4,l5)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e=v
g=U
goto j
h:l=l1
goto i
c:y=0
if e==l1{c=y
goto b
}
ad= *_i32(a,uint32(e))
Fn18570(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=y
goto b
}
func Fn17656(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,B,b,e,h,f,i,g,j,C,k,D,l,n,o,p int32
var c,q,r,s,t,u,v,w,x,y,z,A int32
_=D
d=0
B=m.G0
b=B-32
e=l2&1073741823
*_i32(a,uint32(b)+4)=e
h=2
f=l2<<(uint(h)%32)
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+20)=e^f
i=1
g=e<<(uint(i)%32)
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+24)=f^g
j=e^g
*_i32(a,uint32(b)+12)=j
*_i32(a,uint32(b)+28)=j^f
*_i32(a,uint32(b))=d
C= *_i32(a,uint32(b+l3&7<<(uint(h)%32)))
k=int32(uint32(l3)>>(uint(i)%32))
D=base.B2i32(d<=l2)
if d<=l2{l=d
}else{l=k
}
n=31
o=l2<<1>>(uint(n)%32)
p=2
c=28
q= *_i32(a,uint32(b+k&c))
r= *_i32(a,uint32(b+int32(uint32(l3)>>4)&c))
s= *_i32(a,uint32(b+int32(uint32(l3)>>7)&c))
t= *_i32(a,uint32(b+int32(uint32(l3)>>10)&c))
u= *_i32(a,uint32(b+int32(uint32(l3)>>13)&c))
v= *_i32(a,uint32(b+int32(uint32(l3)>>16)&c))
w= *_i32(a,uint32(b+int32(uint32(l3)>>19)&c))
x= *_i32(a,uint32(b+int32(uint32(l3)>>22)&c))
y= *_i32(a,uint32(b+int32(uint32(l3)>>25)&c))
z= *_i32(a,uint32(b|int32(uint32(l3)>>(uint(c)%32))&12))
*_i32(a,uint32(l0))=l^o&int32(uint32(l3)>>(uint(p)%32))^int32(uint32(q)>>29)^int32(uint32(r)>>26)^int32(uint32(s)>>23)^int32(uint32(t)>>20)^int32(uint32(u)>>17)^int32(uint32(v)>>14)^int32(uint32(w)>>11)^int32(uint32(x)>>8)^int32(uint32(y)>>5)^int32(uint32(z)>>(uint(p)%32))
if d<=l2{A=0
}else{A=l3<<(uint(n)%32)
}
*_i32(a,uint32(l1))=C^(o&(l3<<30)^A)^q<<3^r<<6^s<<9^t<<12^u<<15^v<<18^w<<21^x<<24^y<<27^z<<30
return
}
func Fn17688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,l,n,o,p,q,r,s,t,u,v,w,x,y int32
var z,A,B,C,D,E,F,G,H,I,J,K,L,N,O,P int32
var Q,R,S,d,T,U,V,W,e,X,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,f,aj,ak,al,am,an,ao,ap,aq,ar,g int32
var as,at,au,av,aw,h,ax,ay,az,aA,i,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,b,aL int32
c=0
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l1)+12)
o= *_i32(a,uint32(l1)+16)
p= *_i32(a,uint32(l2)+8)
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+128)
s=m.T0[r].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,n,o,p,l4)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{b=c
goto b
}
u= *_i32(a,uint32(l2)+8)
v= *_i32(a,uint32(l1)+8)
w= *_i32(a,uint32(l2)+16)
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x)+128)
z=m.T0[y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,u,v,w,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{b=c
goto b
}
B= *_i32(a,uint32(l2)+12)
C= *_i32(a,uint32(l1)+16)
D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(D)+132)
F=m.T0[E].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,B,C,l4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{b=c
goto b
}
H= *_i32(a,uint32(l1)+16)
I= *_i32(a,uint32(l1)+8)
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+132)
L=m.T0[K].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,H,I,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{b=c
goto b
}
O= *_i32(a,uint32(l2)+16)
P= *_i32(a,uint32(l1)+12)
Q= *_i32(a,uint32(l2)+8)
R=Fn17652(m,O,P,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{b=c
goto b
}
d= *_i32(a,uint32(l2)+16)
T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T)+132)
V=m.T0[U].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,d,d,l4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{b=c
goto b
}
e= *_i32(a,uint32(l2)+8)
X= *_i32(a,uint32(l1)+12)
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y)+128)
aa=m.T0[Z].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,X,e,l4)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{b=c
goto b
}
ac= *_i32(a,uint32(l1)+12)
ad= *_i32(a,uint32(l2)+16)
ae= *_i32(a,uint32(l3)+8)
af= *_i32(a,uint32(l0))
ag= *_i32(a,uint32(af)+128)
ah=m.T0[ag].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,ac,ad,ae,l4)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{b=c
goto b
}
f= *_i32(a,uint32(l2)+8)
aj= *_i32(a,uint32(l1)+12)
ak=Fn17652(m,f,f,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{b=c
goto b
}
am= *_i32(a,uint32(l1)+12)
an= *_i32(a,uint32(l1)+16)
ao= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(ao)+132)
aq=m.T0[ap].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,am,an,l4)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{b=c
goto b
}
g= *_i32(a,uint32(l1)+16)
as= *_i32(a,uint32(l2)+12)
at= *_i32(a,uint32(l0))
au= *_i32(a,uint32(at)+128)
av=m.T0[au].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,g,g,as,l4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{b=c
goto b
}
h= *_i32(a,uint32(l2)+12)
ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(ax)+132)
az=m.T0[ay].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,h,h,l4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{b=c
goto b
}
i= *_i32(a,uint32(l2)+12)
aB= *_i32(a,uint32(l0)+72)
aC= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(aC)+128)
aE=m.T0[aD].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,i,i,aB,l4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{b=c
goto b
}
aG= *_i32(a,uint32(l1)+8)
aH= *_i32(a,uint32(l1)+12)
aI= *_i32(a,uint32(l2)+12)
aJ=Fn17652(m,aG,aH,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b=base.B2i32(aJ!=0)
b:aL=m.G0
m.G0=aL+32
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn17722(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,t,u,g,v,w,x,b,y,h,z,A,B,d int32
var C,D,E,F,i,G,j,e,H,I,J,K,L,N,f,O int32
var P,Q,R,S,T,k,U,V,W,X,l,Y,Z,n,o,p int32
var aa,ab,ac,c,ad int32
var ae int64
q=m.G0
r=m.G4
if q-r<65536{goto g
}
s=m.G0
m.G0=s-32
if l0==0{goto h
}
w= *_i32(a,uint32(l0)+44)
x= *_i32(a,uint32(l0)+48)
b=Fn17752(m,w,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b!=0{goto i
}
j:c=0
c:ad=m.G0
m.G0=ad+32
return c
g:base.Wasm_trap_unreachable()
for{}
h:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9132419,609,8688265)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
Fn17930(m,16,786690,g,g)
a=m.M
v=m.ExcPending
if v==0{c=0
goto c
}
a:return 0
i:if l1&4==0{goto d
}
h= *_i32(a,uint32(l0)+8)
if h==0{goto d
}
z= *_i32(a,uint32(l0)+44)
A= *_i32(a,uint32(l0)+48)
B= *_i32(a,uint32(h))
d=Fn17754(m,z,A,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+8)=d
if d==0{goto b
}
D= *_i32(a,uint32(l0)+8)
E=Fn17758(m,d,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto b
}
i= *_i32(a,uint32(l0))
if i==0{goto d
}
*_i32(a,uint32(b))=i
d:if l1&2==0{goto f
}
G= *_i32(a,uint32(l0)+12)
if G==0{goto f
}
j= *_i32(a,uint32(b)+8)
if j==0{goto b
}
e=Fn17759(m,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+12)=e
if e==0{goto b
}
I= *_i32(a,uint32(l0)+12)
J=Fn17760(m,e,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto b
}
f:if l1&1==0{goto e
}
L= *_i32(a,uint32(l0)+16)
if L==0{goto e
}
N= *_i32(a,uint32(b)+8)
if N==0{goto b
}
f=Fn17308(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+16)=f
if f==0{goto b
}
P= *_i32(a,uint32(l0)+16)
Q=Fn17312(m,f,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto b
}
S= *_i32(a,uint32(b)+8)
T= *_i32(a,uint32(S))
k= *_i32(a,uint32(T)+180)
if k==0{goto e
}
U=m.T0[k].(func(*base.Module,int32,int32)int32)(m,b,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto b
}
e:if l1&128!=0{goto k
}
l:W= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=W
X= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+32)=X
l=36
Y=Fn18787(m,8,b+l,l0+l)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto b
}
n= *_i32(a,uint32(b))
if n==0{goto m
}
o= *_i32(a,uint32(n)+16)
if o==0{goto n
}
p=3
if l1&p!=p{goto b
}
aa=m.T0[o].(func(*base.Module,int32,int32)int32)(m,b,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{c=b
goto c
}
b:Fn17726(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto j
k:ae= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(b)+20)=ae
goto l
m:c=b
goto c
n:c=b
goto c
}
func Fn18481(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,s,t,u,i,v,j,w,c,b,x,y,z,k,A,B int32
var l,C,D,E,F,h,G,n,g,H,I,J,K,L,N,O int32
var P,Q,o,R,S,T,U,V,W,X,p,d,e,Y,Z,aa int32
var ab,q,ac,r int32
f=Fn17099(m,24126696)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if f==0{goto c
}
j=0
w=m.G0
c=w-16
m.G0=c
*_i32(a,uint32(c)+12)=j
b=Fn17099(m,24237788)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b==0{goto d
}
B= *_i32(a,uint32(b)+4)
if l1<=0{goto e
}
l=l1
f:C=Fn17000(m,B,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto g
}
n=0
g=Fn18826(m,8,9132235,53)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if g==0{goto h
}
I=Fn19282(m,l2,g,8,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I<=0{goto i
}
K= *_i32(a,uint32(b))
Fn17053(m,K,g,8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn17060(m,b,24237788,c+12)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto j
}
Fn17094(m,b,24237788)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn19055(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(c)+12)
W=Fn17141(m,f,T,16,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{q=1
goto k
}
p=0
l:d=p
e=0
b:Fn18829(m,e,9132235,76)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17094(m,d,24237788)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(c)+12)
Fn17052(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
q=0
k:m.G0=c+16
if q!=0{goto m
}
Fn17140(m,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
r=0
n:return r
a:return 0
c:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9132235,97,8429614)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
Fn17930(m,13,524299,i,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9132235,39,8429758)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=0
Fn17930(m,13,524301,k,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
p=j
goto l
e:l=2048
goto f
g:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9132235,45,8429758)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h=0
Fn17930(m,13,524301,h,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=b
e=h
goto b
h:d=b
e=n
goto b
i:d=b
e=g
goto b
j:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9132235,65,8429758)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
o=0
Fn17930(m,13,524301,o,o)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=b
e=n
goto b
m:r=f
goto n
}
func Fn19354(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,b,j,k,C,h,D,E,l,F,G,H,I,J,K,i int32
var L,d,N,e,O,n,o,P,Q,R,S,T,U,p,f,q int32
var V,W,X,Y,Z,aa,g,ab,r,s,t,u,v,w,ac,x int32
var ad,y,z,A,ae,c int32
var af,ag,ah,ai int64
B=m.G0
b=B-48
m.G0=b
j=b+8
k=b+4
if j!=0{goto f
}
g:if b==0{goto c
}
h= *_i32(a,uint32(l1)+4)
if h==0{goto h
}
D= *_i32(a,uint32(h))
*_i32(a,uint32(b))=D
if k==0{goto c
}
E= *_i32(a,uint32(h)+4)
*_i32(a,uint32(k))=E
c:l=1
F= *_i32(a,uint32(b)+8)
G=Fn19065(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=912{c=l
goto b
}
I= *_i32(a,uint32(b))
switch I+1{case 0:c=l
goto b
default:case 17:goto i
}
Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9132442,665,8983426)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
i=0
Fn17930(m,4,149,i,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=i
b:m.G0=b+48
return c
f:C= *_i32(a,uint32(l1))
*_i32(a,uint32(j))=C
goto g
h: *_i32(a,uint32(b))= -1
goto c
a:return 0
i:d=0
N= *_i32(a,uint32(l1)+4)
e=Fn17040(m,24342612,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if e!=0{goto j
}
Fn19337(m,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=d
goto b
k:if l0==0{goto d
}
p= *_i32(a,uint32(l0)+68)
if p==0{goto d
}
f=l0+48
if f==0{goto d
}
q=0
*_i32(a,uint32(b)+44)=q
*_i32(a,uint32(b)+40)=q
V=Fn19353(m,p,b+44,b+40,b+36,b+32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{c=d
goto b
}
X= *_i32(a,uint32(b)+44)
Y= *_i32(a,uint32(X))
Z= *_i32(a,uint32(b)+40)
aa= *_i32(a,uint32(Z))
g=b+12
if g==0{goto l
}
ab= *(*int32)(unsafe.Add(a,_consts[99]))
*_i32(a,uint32(g)+16)=ab
af= *(*int64)(unsafe.Add(a,_consts[100]))
*_i64(a,uint32(g)+8)=af
ag= *(*int64)(unsafe.Add(a,_consts[101]))
*_i64(a,uint32(g))=ag
r=1
m:if r==0{c=d
goto b
}
s=b+12
if s==0{goto n
}
*_i32(a,uint32(s))=Y
t=1
o:if t==0{c=d
goto b
}
u=b+12
if u==0{goto p
}
*_i32(a,uint32(u)+8)=aa
v=1
q:if v==0{c=d
goto b
}
w=b+12
ac= *_i32(a,uint32(b)+36)
if w==0{goto r
}
*_i32(a,uint32(w)+12)=ac
x=1
s:if x==0{c=d
goto b
}
ad= *_i32(a,uint32(b)+32)
y=0
z=b+12
if z==y{A=y
goto t
}
*_i32(a,uint32(z)+16)=ad
A=1
t:if A==0{c=d
goto b
}
ae= *_i32(a,uint32(b)+28)
*_i32(a,uint32(f)+16)=ae
ah= *_i64(a,uint32(b)+20)
*_i64(a,uint32(f)+8)=ah
ai= *_i64(a,uint32(b)+12)
*_i64(a,uint32(f))=ai
d:c=1
goto b
j:n= *_i32(a,uint32(e)+4)
if n==0{goto e
}
o=Fn17149(m,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(e)+16)=o
if o!=0{goto e
}
Fn19337(m,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn19337(m,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=d
goto b
e:S= *_i32(a,uint32(l0)+68)
Fn19337(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+68)=e
goto k
l:r=0
goto m
n:t=0
goto o
p:v=0
goto q
r:x=0
goto s
}
func Fn19861(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,y,b,h,n,z,d,A,B,C,D,o,p,E,F,G int32
var H,I,q,r,J,s,K,L,t,N,c,l,O,P,u,f int32
var i,Q,R,S,g,T,j,v,U,V,W,X,Y,w,Z,x int32
var e int32
k=0
y=m.G0
b=y-160
m.G0=b
*_i32(a,uint32(b)+4)=k
h= *_i32(a,uint32(l0))
n=Fn19855(m,l0,2,l1,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if n<0{e=k
goto c
}
d=Fn19435(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if d!=0{goto f
}
g:if n==0{e=d
goto c
}
B= *_i32(a,uint32(h)+80)
C= *_i32(a,uint32(B))
if base.B2i32(C==1)==0{goto h
}
o= *_i32(a,uint32(h)+4)
if o!=0{goto i
}
N= *_i32(a,uint32(h)+8)
c=N
j: *_i32(a,uint32(b)+152)=2
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+156)=b+8
l=Fn19447(m,c,b+152,b+4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if l<0{goto b
}
if c==0{goto k
}
P= *_i32(a,uint32(c))
u=P
l:if u<=l{goto b
}
f=l
m:i=0
if c==i{g=i
goto d
}
if f<0{g=i
goto d
}
Q= *_i32(a,uint32(c))
if Q<=f{g=i
goto d
}
R= *_i32(a,uint32(c)+4)
S= *_i32(a,uint32(R+f<<2))
g=S
d:T= *_i32(a,uint32(g))
if T!=2{goto e
}
j= *_i32(a,uint32(g)+4)
v= *_i32(a,uint32(j)+68)
*_i32(a,uint32(j)+68)=v+1
if base.B2i32(0<v)==0{goto n
}
V=Fn19448(m,d,j)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto e
}
Fn19968(m,j)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn19451(m,d,221)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e=0
c:m.G0=b+160
return e
a:return 0
f: *_i32(a,uint32(d)+24)=12222
goto g
h:Fn19439(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=0
goto c
b:e=d
goto c
i:p= *_i32(a,uint32(l1)+12)
if p!=0{goto o
}
p:F=Fn19981(m,l1,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<0{goto b
}
H= *_i32(a,uint32(h)+4)
I= *_i32(a,uint32(l1)+12)
q=H
r=I
q: *_i32(a,uint32(b)+20)=r
*_i64(a,uint32(b)+8)=34359738376
*_i32(a,uint32(b)+16)=b+20
J= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+24)=J
s=Fn18760(m,q,b+8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+152)=s
if s==0{goto b
}
L= *_i32(a,uint32(b+152))
t= *_i32(a,uint32(L))
if t!=0{c=t
goto j
}
goto b
o:E= *_i32(a,uint32(l1)+4)
if E==0{q=o
r=p
goto q
}
goto p
k:u= -1
goto l
e:w=f+1
if c==0{goto r
}
Z= *_i32(a,uint32(c))
x=Z
s:if w<x{f=w
goto m
}
goto b
n:Fn19451(m,d,221)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e=0
goto c
r:x= -1
goto s
}
func Fn20386(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,x,c,r,s,h,i,f,g,j,y,z,A,t,B,C int32
var D,k,d,e,u,v,E,F,G,H,n,I,J,K,L,o int32
var N,w,O,P,Q,R,p,S,T,U,V,q,W,b int32
l=0
x=m.G0
c=x-16
m.G0=c
if l0==l{b=l
goto b
}
r=1
if l1==0{b=r
goto b
}
s= *_i32(a,uint32(l1))
if s==0{b=r
goto b
}
h=s
i=l1
f=0
g=l
j=l
f:y=int32(*_u8(a,uint32(h)))
switch y-105{case 0:goto g
default:k=f
d=g
e=j
case 2:goto h
}
c:u=i+20
v= *_i32(a,uint32(u))
if v!=0{h=v
i=u
f=k
g=d
j=e
goto f
}
if d==0{goto d
}
E=Fn18900(m,d,c+12)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto i
}
J= *_i32(a,uint32(c)+12)
if J==32{goto d
}
Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9135708,157,8568584)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
o=0
Fn17930(m,57,105,o,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b=o
b:m.G0=c+16
return b
e:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9112814,t,8674257)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(c))=h
Fn17930(m,57,252,9040380,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=0
goto b
h:A=Fn37990(m,8762351,h+1)
a=m.M
if A!=0{k=f
d=g
e=j
goto c
}
if g==0{k=f
d=i
e=j
goto c
}
t=123
goto e
g:z=Fn37990(m,8762365,h+1)
a=m.M
if z!=0{k=f
d=g
e=j
goto c
}
if f==0{k=i
d=g
e=i
goto c
}
t=112
goto e
a:return 0
d:w=1
if e==0{b=w
goto b
}
O=Fn18900(m,e,c+12)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto j
}
T= *_i32(a,uint32(c)+12)
if T==16{b=w
goto b
}
Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9135708,168,8568584)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
q=0
Fn17930(m,57,109,q,q)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b=q
goto b
i:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9135708,153,8568584)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=0
Fn17930(m,57,103,n,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b=n
goto b
j:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9135708,164,8568584)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
p=0
Fn17930(m,57,103,p,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b=p
goto b
}
func Fn21351(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var p,q,f,r,s,t,g,u,v,h,w,b,x,y,z,A int32
var B,C,c,D,E,F,G,i,H,I,J,j,K,L,k,N int32
var d,O,P,Q,R,l,S,T,e,U,V,W,X,n,Y,Z int32
var aa,o,ab int32
_,_=D,U
if l3!=0{goto e
}
if l4&1!=0{goto f
}
if l4&2!=0{goto g
}
Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9118415,1749,8982734)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
o=0
Fn17930(m,57,524550,o,o)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return 0
e:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9118415,1749,8982734)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn17930(m,57,524550,f,f)
a=m.M
r=m.ExcPending
if r==0{return 0
}
a:return 0
f:if l2==0{goto h
}
v= *_i32(a,uint32(l2)+88)
if v&61440==0{goto i
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9118415,1259,8973020)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
Fn17930(m,57,524550,i,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
h:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
Fn17930(m,57,786690,g,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
i:h=0
w= *_i32(a,uint32(l0))
b=Fn20062(m,w,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b==0{c=h
goto b
}
if l5!=0{goto j
}
k:A= *_i32(a,uint32(l0)+12)
B=Fn19122(m,13347,l0,9171583,b,l2,A,11782,l0+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=base.B2i32(0<B)
b:D=Fn17198(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return c
j:y=Fn18940(m,l0+16,l5,l6)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{c=h
goto b
}
goto k
g:if l2==0{goto l
}
L= *_i32(a,uint32(l2)+88)
if L&61440==0{goto m
}
Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9118415,1259,8973020)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
n=0
Fn17930(m,57,524550,n,n)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return 0
l:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j=0
Fn17930(m,57,786690,j,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return 0
m:k=0
N= *_i32(a,uint32(l0))
d=Fn20062(m,N,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if d==0{e=k
goto c
}
if l5!=0{goto n
}
d:R= *_i32(a,uint32(l0)+12)
l=0
S=Fn19122(m,13348,l0,9172248,d,l2,R,l,l)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=base.B2i32(0<S)
c:U=Fn17198(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return e
n:P=Fn18940(m,l0+16,l5,l6)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{e=k
goto c
}
goto d
goto d
}
func Fn22096(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,r,b,h,s,t,u,v,w,x,y,i,z,A,j,B int32
var C,D,E,f,F,G,H,k,I,l,J,K,L,n,o,p int32
var N,O,P,Q,q,R,S,e,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,g,ae,d int32
var af,ag,ah,ai,aj int64
_=J
c=0
r=m.G0
b=r-48
m.G0=b
h= *_i32(a,uint32(l0)+4)
s=Fn22097(m,l0,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{d=c
goto b
}
if l1!=0{goto e
}
w= *_i32(a,uint32(l0)+20)
if w!=0{goto c
}
Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9119955,320,8499696)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=0
Fn17930(m,57,114,i,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=c
b:m.G0=b+48
return d
a:return 0
c:A= *_i32(a,uint32(l0)+4)
j=l0+8
B= *_i32(a,uint32(j))
C=Fn17991(m,A,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{d=c
goto b
}
E= *_i32(a,uint32(j))
f=Fn18081(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if f<=0{goto f
}
l= *_i32(a,uint32(l0)+24)
if l==0{goto g
}
n=l
h:o=0
p=l0+704
N=Fn20602(m,o,o,b,24502664,6,p,n,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto i
}
S= *_i32(a,uint32(b))
e=Fn18826(m,S,9119955,348)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if e==0{d=c
goto b
}
U= *_i32(a,uint32(b))
V= *_i32(a,uint32(l0)+24)
W=Fn20602(m,e,U,0,24502664,6,p,V,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{g=c
goto d
}
Y= *_i32(a,uint32(b))
Z=Fn17992(m,h,e,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{g=c
goto d
}
ab= *_i32(a,uint32(l0)+20)
ac=Fn17992(m,h,l0+32,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
g=base.B2i32(ac!=0)
d:Fn18829(m,e,9119955,355)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d=g
goto b
e:u=Fn22098(m,l0,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{d=c
goto b
}
goto c
f:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9119955,329,8499696)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
k=0
Fn17930(m,57,166,k,k)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=c
goto b
g:af= *(*int64)(unsafe.Add(a,_consts[102]))
*_i64(a,uint32(b)+32)=af
ag= *(*int64)(unsafe.Add(a,_consts[103]))
*_i64(a,uint32(b)+24)=ag
ah= *(*int64)(unsafe.Add(a,_consts[104]))
*_i64(a,uint32(b)+16)=ah
ai= *(*int64)(unsafe.Add(a,_consts[105]))
*_i64(a,uint32(b)+8)=ai
aj= *(*int64)(unsafe.Add(a,_consts[106]))
*_i64(a,uint32(b))=aj
J=Fn22097(m,l0,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+24)
n=L
goto h
i:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9119955,345,8499696)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
q=0
Fn17930(m,57,786691,q,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=c
goto b
}
func Fn22208(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,A,s,v,d,b,h,i,j,k,l,n,B,C,D,E int32
var w,x,F,t,G,u,H,I,J,o,p,q,e,f,g,y int32
var z,K,L,N,O,P,Q,R,r int32
c=0
A=m.G0
s=A-16
m.G0=s
if l0==c{r=c
goto b
}
if l1==0{goto d
}
v= *_i32(a,uint32(l1))
if v==0{goto d
}
d=l1
b=v
h=c
i=c
j=c
k=c
l=c
n=c
i:B=int32(*_u8(a,uint32(b)))
switch B-109{case 0:goto j
default:o=h
p=i
q=j
e=k
f=l
g=n
case 6:goto k
}
c:y=d+20
z= *_i32(a,uint32(y))
if z!=0{d=y
b=z
h=o
i=p
j=q
k=e
l=f
n=g
goto i
}
if f==0{goto g
}
K= *_i32(a,uint32(l0)+4)
L=Fn18897(m,f,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto g
}
r=0
b:m.G0=s+16
return r
d:r=1
goto b
e:o=h
p=i
q=j
e=k
f=l
g=n
goto c
f:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9112276,u,8675075)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(s))=b
Fn17930(m,57,252,9040380,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
r=0
goto b
k:D=int32(*_u8(a,uint32(b)+1))
if D!=116{goto e
}
E=int32(*_u8(a,uint32(b)+2))
switch E-97{case 0:goto l
default:o=h
p=i
q=j
e=k
f=l
g=n
goto c
case 17:goto m
}
j:C=Fn37990(m,8461462,b+1)
a=m.M
if C!=0{goto e
}
if h==0{o=d
p=i
q=j
e=d
f=l
g=n
goto c
}
u=46
goto f
m:G=Fn37990(m,8826550,b+3)
a=m.M
if G!=0{goto e
}
if i==0{o=h
p=d
q=j
e=k
f=l
g=d
goto c
}
u=76
goto f
l:w=int32(*_u8(a,uint32(b)+3))
if w!=116{goto n
}
x=int32(*_u8(a,uint32(b)+4))
if x!=101{goto o
}
F=int32(*_u8(a,uint32(b)+5))
t=F
h:if t!=0{goto e
}
if j==0{o=h
p=i
q=d
e=k
f=d
g=n
goto c
}
u=65
goto f
n:t=116-w
goto h
o:t=101-x
goto h
a:return 0
g:if g==0{goto p
}
O=Fn18902(m,g,1024)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{r=0
goto b
}
p:if e==0{goto d
}
Q=Fn18902(m,e,128)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto d
}
r=0
goto b
}
func Fn22578(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,B,q,s,d,b,h,i,j,l,n,C,D,E,F,G int32
var H,I,t,J,r,K,L,N,o,e,p,f,g,u,v,w int32
var x,y,O,P,Q,R,S,z,T,U,A,V,W,k int32
c=0
B=m.G0
q=B-16
m.G0=q
if l0==c{k=c
goto c
}
if l1==0{goto d
}
s= *_i32(a,uint32(l1))
if s==0{goto d
}
d=l1
b=s
h=c
i=c
j=c
l=c
n=c
h:C=int32(*_u8(a,uint32(b)))
switch C-97{case 0:goto i
default:o=h
e=i
p=j
f=l
g=n
case 3:goto j
}
e:u=d+20
v= *_i32(a,uint32(u))
if v!=0{d=u
b=v
h=o
i=e
j=p
l=f
n=g
goto h
}
if f!=0{goto k
}
l:if g==0{goto g
}
Q= *_i32(a,uint32(l0)+332)
R=Fn18902(m,g,Q)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R!=0{goto g
}
k=0
c:m.G0=q+16
return k
d:k=1
goto c
a:o=h
e=i
p=j
f=l
g=n
goto e
f:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
Fn17929(m,9111619,r,8674768)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(q))=b
Fn17930(m,57,252,9040380,q)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
k=0
goto c
j:E=int32(*_u8(a,uint32(b)+1))
if E!=105{goto a
}
F=int32(*_u8(a,uint32(b)+2))
if F!=103{goto a
}
G=int32(*_u8(a,uint32(b)+3))
if G!=101{goto a
}
H=int32(*_u8(a,uint32(b)+4))
if H!=115{goto a
}
I=int32(*_u8(a,uint32(b)+5))
if I!=116{goto a
}
t=int32(*_u8(a,uint32(b)+6))
if t!=0{goto m
}
if i==0{o=h
e=d
p=j
f=l
g=n
goto e
}
r=90
goto f
i:D=Fn37990(m,9021161,b+1)
a=m.M
if D!=0{goto a
}
if h==0{o=d
e=i
p=j
f=d
g=n
goto e
}
r=46
goto f
m:if t!=45{goto a
}
J=Fn37990(m,8872313,b+7)
a=m.M
if J!=0{goto a
}
if j==0{o=h
e=i
p=d
f=l
g=d
goto e
}
r=81
goto f
b:return 0
k:w=0
x= *_i32(a,uint32(l0)+320)
if x!=0{goto n
}
y=w
o:O=Fn18917(m,f,y,x)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O==0{k=w
goto c
}
goto l
n:y=l0+63
goto o
g:if e==0{goto d
}
z= *_i32(a,uint32(l0)+324)
if z!=0{goto p
}
A=l0+13
q:V=Fn18915(m,e,A)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V!=0{goto d
}
k=0
goto c
p:T=Fn18080(m,z)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
A=T
goto q
}
func Fn22691(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var dK,b,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS int32
var aT,t,u,aU,aV,aW,e,v,aX,aY,aZ,a0,a1,w,a2,a3 int32
var x,dL,a4,dM,a5,a6,y,a7,a8,z,a9,ba,bb,A,bc,bd int32
var B,be,bf,C,bg,bh,f,bi,bj,bk,D,bl,bm,E,dN,bn int32
var dO,bo,bp,F,bq,br,G,bs,bt,bu,H,bv,bw,I,bx,by int32
var J,bz,bA,g,bB,bC,bD,K,bE,bF,L,dP,bG,dQ,bH,bI int32
var N,bJ,bK,O,bL,bM,bN,P,bO,bP,Q,bQ,bR,R,bS,bT int32
var h,bU,bV,bW,S,bX,bY,T,dR,bZ,dS,b0,b1,U,b2,b3 int32
var V,b4,b5,b6,W,b7,b8,X,b9,ca,Y,cb,cc,i,cd,ce int32
var cf,Z,cg,ch,aa,dT,ci,dU,cj,ck,ab,cl,cm,ac,cn,co int32
var cp,ad,cq,cr,ae,cs,ct,af,cu,cv,j,cw,cx,cy,ag,cz int32
var cA,ah,dV,cB,dW,cC,cD,ai,cE,cF,aj,cG,cH,cI,ak,cJ int32
var cK,al,cL,cM,am,cN,cO,k,cP,cQ,cR,an,cS,cT,ao,dX int32
var cU,dY,cV,cW,ap,cX,cY,aq,cZ,c0,c1,ar,c2,c3,as,c4 int32
var c5,at,c6,c7,l,c8,c9,da,au,db,dc,av,dZ,dd,d0,de int32
var df,aw,dg,dh,ax,di,dj,dk,ay,dl,dm,az,dn,do,aA,dp int32
var dq,n,dr,ds,dt,aB,du,dv,dw,d1,d2,dx,dy,aC,dz,dA int32
var dB,dC,dD,o,dE,dF,p,q,c,d,aD,d3,d4,d5,r,aE int32
var dG,dH,d6,dI,d7,dJ,d8,d9,ea,eb,s int32
dK=m.G0
b=dK-16
m.G0=b
aF= *_i32(a,uint32(l5))
if aF<0{s= -1
}else{aG=int32(*_u8(a,uint32(l4)+7))
*_u8(a,uint32(b)+15)=uint8(aG)
aH=int32(*_u8(a,uint32(l4)+6))
*_u8(a,uint32(b)+14)=uint8(aH)
aI=int32(*_u8(a,uint32(l4)+5))
*_u8(a,uint32(b)+13)=uint8(aI)
aJ=int32(*_u8(a,uint32(l4)+4))
*_u8(a,uint32(b)+12)=uint8(aJ)
aK=int32(*_u8(a,uint32(l4)+3))
*_u8(a,uint32(b)+11)=uint8(aK)
aL=int32(*_u8(a,uint32(l4)+2))
*_u8(a,uint32(b)+10)=uint8(aL)
aM=int32(*_u8(a,uint32(l4)+1))
*_u8(a,uint32(b)+9)=uint8(aM)
aN=int32(*_u8(a,uint32(l4)))
*_u8(a,uint32(b)+8)=uint8(aN)
aO=16
aP=24
aQ=8
aR=aG|(aI<<(uint(aO)%32)|aJ<<(uint(aP)%32)|aH<<(uint(aQ)%32))
*_i32(a,uint32(b)+4)=aR
aS=aK|(aM<<(uint(aO)%32)|aN<<(uint(aP)%32)|aL<<(uint(aQ)%32))
*_i32(a,uint32(b))=aS
aT=aF&7
if l2==0{s=aT
}else{t=l0
u=l1
aU=l2
aV=aR
aW=aS
e=aT
v=0
for{if e==0{aX= *_i32(a,uint32(b)+4)
aY=16
aZ= *_i32(a,uint32(l3))
a0= *_i32(a,uint32(b))
a1=int32(uint32(a0)>>(uint(aY)%32))
w=aZ*a1
if w!=0{a2=16
a3=w&65535-int32(uint32(w)>>(uint(a2)%32))
x=a3-int32(uint32(a3)>>(uint(a2)%32))
}else{x=1-(a1+aZ)
}
dL= *_i32(a,uint32(l3)+8)
a4=dL+int32(uint32(aX)>>(uint(aY)%32))
dM= *_i32(a,uint32(l3)+4)
a5= *_i32(a,uint32(l3)+12)
a6=aX&65535
y=a5*a6
if y!=0{a7=16
a8=y&65535-int32(uint32(y)>>(uint(a7)%32))
z=a8-int32(uint32(a8)>>(uint(a7)%32))
}else{z=1-(a5+a6)
}
a9=dM+a0
ba= *_i32(a,uint32(l3)+16)
bb=(x^a4)&65535
A=ba*bb
if A!=0{bc=16
bd=A&65535-int32(uint32(A)>>(uint(bc)%32))
B=bd-int32(uint32(bd)>>(uint(bc)%32))
}else{B=1-(ba+bb)
}
be=(z^a9+B)&65535
bf= *_i32(a,uint32(l3)+20)
C=be*bf
if C!=0{bg=16
bh=C&65535-int32(uint32(C)>>(uint(bg)%32))
f=bh-int32(uint32(bh)>>(uint(bg)%32))
}else{f=1-(be+bf)
}
bi=f+B
bj=(f^x)&65535
bk= *_i32(a,uint32(l3)+24)
D=bj*bk
if D!=0{bl=16
bm=D&65535-int32(uint32(D)>>(uint(bl)%32))
E=bm-int32(uint32(bm)>>(uint(bl)%32))
}else{E=1-(bj+bk)
}
dN= *_i32(a,uint32(l3)+32)
bn=dN+(bi^a9)
dO= *_i32(a,uint32(l3)+28)
bo= *_i32(a,uint32(l3)+36)
bp=(bi^z)&65535
F=bo*bp
if F!=0{bq=16
br=F&65535-int32(uint32(F)>>(uint(bq)%32))
G=br-int32(uint32(br)>>(uint(bq)%32))
}else{G=1-(bo+bp)
}
bs=f^a4+dO
bt= *_i32(a,uint32(l3)+40)
bu=(E^bn)&65535
H=bt*bu
if H!=0{bv=16
bw=H&65535-int32(uint32(H)>>(uint(bv)%32))
I=bw-int32(uint32(bw)>>(uint(bv)%32))
}else{I=1-(bt+bu)
}
bx=(G^bs+I)&65535
by= *_i32(a,uint32(l3)+44)
J=bx*by
if J!=0{bz=16
bA=J&65535-int32(uint32(J)>>(uint(bz)%32))
g=bA-int32(uint32(bA)>>(uint(bz)%32))
}else{g=1-(bx+by)
}
bB=g+I
bC=(g^E)&65535
bD= *_i32(a,uint32(l3)+48)
K=bC*bD
if K!=0{bE=16
bF=K&65535-int32(uint32(K)>>(uint(bE)%32))
L=bF-int32(uint32(bF)>>(uint(bE)%32))
}else{L=1-(bC+bD)
}
dP= *_i32(a,uint32(l3)+56)
bG=dP+(bB^bs)
dQ= *_i32(a,uint32(l3)+52)
bH= *_i32(a,uint32(l3)+60)
bI=(bB^G)&65535
N=bH*bI
if N!=0{bJ=16
bK=N&65535-int32(uint32(N)>>(uint(bJ)%32))
O=bK-int32(uint32(bK)>>(uint(bJ)%32))
}else{O=1-(bH+bI)
}
bL=g^bn+dQ
bM= *_i32(a,uint32(l3)+64)
bN=(L^bG)&65535
P=bM*bN
if P!=0{bO=16
bP=P&65535-int32(uint32(P)>>(uint(bO)%32))
Q=bP-int32(uint32(bP)>>(uint(bO)%32))
}else{Q=1-(bM+bN)
}
bQ=(O^bL+Q)&65535
bR= *_i32(a,uint32(l3)+68)
R=bQ*bR
if R!=0{bS=16
bT=R&65535-int32(uint32(R)>>(uint(bS)%32))
h=bT-int32(uint32(bT)>>(uint(bS)%32))
}else{h=1-(bQ+bR)
}
bU=h+Q
bV=(h^L)&65535
bW= *_i32(a,uint32(l3)+72)
S=bV*bW
if S!=0{bX=16
bY=S&65535-int32(uint32(S)>>(uint(bX)%32))
T=bY-int32(uint32(bY)>>(uint(bX)%32))
}else{T=1-(bV+bW)
}
dR= *_i32(a,uint32(l3)+80)
bZ=dR+(bU^bL)
dS= *_i32(a,uint32(l3)+76)
b0= *_i32(a,uint32(l3)+84)
b1=(bU^O)&65535
U=b0*b1
if U!=0{b2=16
b3=U&65535-int32(uint32(U)>>(uint(b2)%32))
V=b3-int32(uint32(b3)>>(uint(b2)%32))
}else{V=1-(b0+b1)
}
b4=h^bG+dS
b5= *_i32(a,uint32(l3)+88)
b6=(T^bZ)&65535
W=b5*b6
if W!=0{b7=16
b8=W&65535-int32(uint32(W)>>(uint(b7)%32))
X=b8-int32(uint32(b8)>>(uint(b7)%32))
}else{X=1-(b5+b6)
}
b9=(V^b4+X)&65535
ca= *_i32(a,uint32(l3)+92)
Y=b9*ca
if Y!=0{cb=16
cc=Y&65535-int32(uint32(Y)>>(uint(cb)%32))
i=cc-int32(uint32(cc)>>(uint(cb)%32))
}else{i=1-(b9+ca)
}
cd=i+X
ce=(i^T)&65535
cf= *_i32(a,uint32(l3)+96)
Z=ce*cf
if Z!=0{cg=16
ch=Z&65535-int32(uint32(Z)>>(uint(cg)%32))
aa=ch-int32(uint32(ch)>>(uint(cg)%32))
}else{aa=1-(ce+cf)
}
dT= *_i32(a,uint32(l3)+104)
ci=dT+(cd^b4)
dU= *_i32(a,uint32(l3)+100)
cj= *_i32(a,uint32(l3)+108)
ck=(cd^V)&65535
ab=cj*ck
if ab!=0{cl=16
cm=ab&65535-int32(uint32(ab)>>(uint(cl)%32))
ac=cm-int32(uint32(cm)>>(uint(cl)%32))
}else{ac=1-(cj+ck)
}
cn=i^bZ+dU
co= *_i32(a,uint32(l3)+112)
cp=(aa^ci)&65535
ad=co*cp
if ad!=0{cq=16
cr=ad&65535-int32(uint32(ad)>>(uint(cq)%32))
ae=cr-int32(uint32(cr)>>(uint(cq)%32))
}else{ae=1-(co+cp)
}
cs=(ac^cn+ae)&65535
ct= *_i32(a,uint32(l3)+116)
af=cs*ct
if af!=0{cu=16
cv=af&65535-int32(uint32(af)>>(uint(cu)%32))
j=cv-int32(uint32(cv)>>(uint(cu)%32))
}else{j=1-(cs+ct)
}
cw=j+ae
cx=(j^aa)&65535
cy= *_i32(a,uint32(l3)+120)
ag=cx*cy
if ag!=0{cz=16
cA=ag&65535-int32(uint32(ag)>>(uint(cz)%32))
ah=cA-int32(uint32(cA)>>(uint(cz)%32))
}else{ah=1-(cx+cy)
}
dV= *_i32(a,uint32(l3)+128)
cB=dV+(cw^cn)
dW= *_i32(a,uint32(l3)+124)
cC= *_i32(a,uint32(l3)+132)
cD=(cw^ac)&65535
ai=cC*cD
if ai!=0{cE=16
cF=ai&65535-int32(uint32(ai)>>(uint(cE)%32))
aj=cF-int32(uint32(cF)>>(uint(cE)%32))
}else{aj=1-(cC+cD)
}
cG=j^ci+dW
cH= *_i32(a,uint32(l3)+136)
cI=(ah^cB)&65535
ak=cH*cI
if ak!=0{cJ=16
cK=ak&65535-int32(uint32(ak)>>(uint(cJ)%32))
al=cK-int32(uint32(cK)>>(uint(cJ)%32))
}else{al=1-(cH+cI)
}
cL=(aj^cG+al)&65535
cM= *_i32(a,uint32(l3)+140)
am=cL*cM
if am!=0{cN=16
cO=am&65535-int32(uint32(am)>>(uint(cN)%32))
k=cO-int32(uint32(cO)>>(uint(cN)%32))
}else{k=1-(cL+cM)
}
cP=k+al
cQ=(k^ah)&65535
cR= *_i32(a,uint32(l3)+144)
an=cQ*cR
if an!=0{cS=16
cT=an&65535-int32(uint32(an)>>(uint(cS)%32))
ao=cT-int32(uint32(cT)>>(uint(cS)%32))
}else{ao=1-(cQ+cR)
}
dX= *_i32(a,uint32(l3)+152)
cU=dX+(cP^cG)
dY= *_i32(a,uint32(l3)+148)
cV= *_i32(a,uint32(l3)+156)
cW=(cP^aj)&65535
ap=cV*cW
if ap!=0{cX=16
cY=ap&65535-int32(uint32(ap)>>(uint(cX)%32))
aq=cY-int32(uint32(cY)>>(uint(cX)%32))
}else{aq=1-(cV+cW)
}
cZ=k^cB+dY
c0= *_i32(a,uint32(l3)+160)
c1=(ao^cU)&65535
ar=c0*c1
if ar!=0{c2=16
c3=ar&65535-int32(uint32(ar)>>(uint(c2)%32))
as=c3-int32(uint32(c3)>>(uint(c2)%32))
}else{as=1-(c0+c1)
}
c4=(aq^cZ+as)&65535
c5= *_i32(a,uint32(l3)+164)
at=c4*c5
if at!=0{c6=16
c7=at&65535-int32(uint32(at)>>(uint(c6)%32))
l=c7-int32(uint32(c7)>>(uint(c6)%32))
}else{l=1-(c4+c5)
}
c8=l+as
c9=(l^ao)&65535
da= *_i32(a,uint32(l3)+168)
au=c9*da
if au!=0{db=16
dc=au&65535-int32(uint32(au)>>(uint(db)%32))
av=dc-int32(uint32(dc)>>(uint(db)%32))
}else{av=1-(c9+da)
}
dZ= *_i32(a,uint32(l3)+176)
dd=dZ+(c8^cZ)
d0= *_i32(a,uint32(l3)+172)
de= *_i32(a,uint32(l3)+180)
df=(c8^aq)&65535
aw=de*df
if aw!=0{dg=16
dh=aw&65535-int32(uint32(aw)>>(uint(dg)%32))
ax=dh-int32(uint32(dh)>>(uint(dg)%32))
}else{ax=1-(de+df)
}
di=l^cU+d0
dj= *_i32(a,uint32(l3)+184)
dk=(av^dd)&65535
ay=dj*dk
if ay!=0{dl=16
dm=ay&65535-int32(uint32(ay)>>(uint(dl)%32))
az=dm-int32(uint32(dm)>>(uint(dl)%32))
}else{az=1-(dj+dk)
}
dn=(ax^di+az)&65535
do= *_i32(a,uint32(l3)+188)
aA=dn*do
if aA!=0{dp=16
dq=aA&65535-int32(uint32(aA)>>(uint(dp)%32))
n=dq-int32(uint32(dq)>>(uint(dp)%32))
}else{n=1-(dn+do)
}
dr=n+az
ds=(n^av)&65535
dt= *_i32(a,uint32(l3)+192)
aB=ds*dt
if aB!=0{du=16
dv=aB&65535-int32(uint32(aB)>>(uint(du)%32))
dw=dv-int32(uint32(dv)>>(uint(du)%32))
}else{dw=1-(ds+dt)
}
d1= *_i32(a,uint32(l3)+200)
d2= *_i32(a,uint32(l3)+196)
dx= *_i32(a,uint32(l3)+204)
dy=(dr^ax)&65535
aC=dx*dy
if aC!=0{dz=16
dA=aC&65535-int32(uint32(aC)>>(uint(dz)%32))
dB=dA-int32(uint32(dA)>>(uint(dz)%32))
}else{dB=1-(dy+dx)
}
dC=65535
dD=16
*_i32(a,uint32(b)+4)=dB&dC|(d1+(n^dd))<<(uint(dD)%32)
*_i32(a,uint32(b))=(d2+(dr^di))&dC|dw<<(uint(dD)%32)
o= *_i32(a,uint32(b))
dE=16
dF= -16711936
p=8
*_i32(a,uint32(b)+8)=int32(uint32((o^base.I32_rotr(o,dE))&dF)>>(uint(p)%32))^base.I32_rotr(o,p)
q= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+12)=int32(uint32((q^base.I32_rotr(q,dE))&dF)>>(uint(p)%32))^base.I32_rotr(q,p)
c=q
d=o
aD=v+1
}else{c=aV
d=aW
aD=v
}
d3=int32(*_u8(a,uint32(b+8+e)))
d4=int32(*_u8(a,uint32(t)))
d5=d3^d4
*_u8(a,uint32(u))=uint8(d5)
r=1
aE=(e+r)&7
dG=aU-r
if dG!=0{t=t+r
u=u+r
aU=dG
aV=c
aW=d
e=aE
v=aD
continue
}
break
break
}
if aD==0{s=aE
}else{*_u8(a,uint32(l4)+7)=uint8(c)
*_u8(a,uint32(l4)+3)=uint8(d)
dH=8
d6=int32(uint32(c)>>(uint(dH)%32))
*_u8(a,uint32(l4)+6)=uint8(d6)
dI=16
d7=int32(uint32(c)>>(uint(dI)%32))
*_u8(a,uint32(l4)+5)=uint8(d7)
dJ=24
d8=int32(uint32(c)>>(uint(dJ)%32))
*_u8(a,uint32(l4)+4)=uint8(d8)
d9=int32(uint32(d)>>(uint(dH)%32))
*_u8(a,uint32(l4)+2)=uint8(d9)
ea=int32(uint32(d)>>(uint(dI)%32))
*_u8(a,uint32(l4)+1)=uint8(ea)
eb=int32(uint32(d)>>(uint(dJ)%32))
*_u8(a,uint32(l4))=uint8(eb)
s=aE
}
}
}
*_i32(a,uint32(l5))=s
m.G0=b+16
return
}
func Fn22692(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ag,bl,q,b,bm,bn,bo,g,ah,bp,bq,ai,br,aj,bs,ak int32
var bt,al,bu,am,bv,an,bw,ao,bx,ap,by,aq,bz,ar,bA,as int32
var bB,at,bC,au,bD,av,r,y,z,A,B,C,D,E,d,j int32
var k,l,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,e,c,bE int32
var aH,bF,bG,aI,bH,aJ,bI,aK,bJ,aL,bK,aM,bL,aN,bM,aO int32
var bN,aP,bO,aQ,bP,aR,bQ,aS,bR,aT,bS,aU,bT,aV,s,F int32
var G,H,I,J,K,L,f,n,o,p,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,h,i,N,a7,O,a8,t,P,Q,R,S int32
var T,a9,U,ba,V,bb,bU,u,bc,W,v,bV,bd,bW,X,be int32
var w,Y,Z,aa,ab,ac,bf,ad,bg,ae,bh,bX,x,bi,af,bY int32
var bZ,bj,b0 int32
var b1,bk,b2 int64
ag=0
bl=m.G0
q=bl-224
m.G0=q
b=l0+128
bm=int32(*_u8(a,uint32(l0)+80))
if bm&2==ag{goto c
}
d:bo=int32(*_u8(a,uint32(l1)))
g=8
ah=bo<<(uint(g)%32)
*_i32(a,uint32(b))=ah
bp=int32(*_u8(a,uint32(l1)+1))
*_i32(a,uint32(b))=ah|bp
bq=int32(*_u8(a,uint32(l1)+2))
ai=bq<<(uint(g)%32)
*_i32(a,uint32(b)+4)=ai
br=int32(*_u8(a,uint32(l1)+3))
aj=ai|br
*_i32(a,uint32(b)+4)=aj
bs=int32(*_u8(a,uint32(l1)+4))
ak=bs<<(uint(g)%32)
*_i32(a,uint32(b)+8)=ak
bt=int32(*_u8(a,uint32(l1)+5))
al=ak|bt
*_i32(a,uint32(b)+8)=al
bu=int32(*_u8(a,uint32(l1)+6))
am=bu<<(uint(g)%32)
*_i32(a,uint32(b)+12)=am
bv=int32(*_u8(a,uint32(l1)+7))
an=am|bv
*_i32(a,uint32(b)+12)=an
bw=int32(*_u8(a,uint32(l1)+8))
ao=bw<<(uint(g)%32)
*_i32(a,uint32(b)+16)=ao
bx=int32(*_u8(a,uint32(l1)+9))
ap=ao|bx
*_i32(a,uint32(b)+16)=ap
by=int32(*_u8(a,uint32(l1)+10))
aq=by<<(uint(g)%32)
*_i32(a,uint32(b)+20)=aq
bz=int32(*_u8(a,uint32(l1)+11))
ar=aq|bz
*_i32(a,uint32(b)+20)=ar
bA=int32(*_u8(a,uint32(l1)+12))
as=bA<<(uint(g)%32)
*_i32(a,uint32(b)+24)=as
bB=int32(*_u8(a,uint32(l1)+13))
at=as|bB
*_i32(a,uint32(b)+24)=at
bC=int32(*_u8(a,uint32(l1)+14))
au=bC<<(uint(g)%32)
*_i32(a,uint32(b)+28)=au
bD=int32(*_u8(a,uint32(l1)+15))
av=au|bD
*_i32(a,uint32(b)+28)=av
r= -160
y=al
z=an
A=aj
B=ap
C=ar
D=at
E=av
e:d=b+r
j=9
k=7
l=65535
aw=(D<<(uint(j)%32)|int32(uint32(E)>>(uint(k)%32)))&l
*_i32(a,uint32(d+212))=aw
ax=(C<<(uint(j)%32)|int32(uint32(D)>>(uint(k)%32)))&l
*_i32(a,uint32(d+208))=ax
ay=(B<<(uint(j)%32)|int32(uint32(C)>>(uint(k)%32)))&l
*_i32(a,uint32(d+204))=ay
az=(z<<(uint(j)%32)|int32(uint32(B)>>(uint(k)%32)))&l
*_i32(a,uint32(d+200))=az
aA=(y<<(uint(j)%32)|int32(uint32(z)>>(uint(k)%32)))&l
*_i32(a,uint32(d+196))=aA
*_i32(a,uint32(d+192))=(A<<(uint(j)%32)|int32(uint32(y)>>(uint(k)%32)))&l
if r!=0{goto f
}
g:m.G0=q+224
return 1
h:e=8
c=q+e
bE=int32(*_u8(a,uint32(l1)))
aH=bE<<(uint(e)%32)
*_i32(a,uint32(c))=aH
bF=int32(*_u8(a,uint32(l1)+1))
*_i32(a,uint32(c))=aH|bF
bG=int32(*_u8(a,uint32(l1)+2))
aI=bG<<(uint(e)%32)
*_i32(a,uint32(c)+4)=aI
bH=int32(*_u8(a,uint32(l1)+3))
aJ=aI|bH
*_i32(a,uint32(c)+4)=aJ
bI=int32(*_u8(a,uint32(l1)+4))
aK=bI<<(uint(e)%32)
*_i32(a,uint32(c)+8)=aK
bJ=int32(*_u8(a,uint32(l1)+5))
aL=aK|bJ
*_i32(a,uint32(c)+8)=aL
bK=int32(*_u8(a,uint32(l1)+6))
aM=bK<<(uint(e)%32)
*_i32(a,uint32(c)+12)=aM
bL=int32(*_u8(a,uint32(l1)+7))
aN=aM|bL
*_i32(a,uint32(c)+12)=aN
bM=int32(*_u8(a,uint32(l1)+8))
aO=bM<<(uint(e)%32)
*_i32(a,uint32(c)+16)=aO
bN=int32(*_u8(a,uint32(l1)+9))
aP=aO|bN
*_i32(a,uint32(c)+16)=aP
bO=int32(*_u8(a,uint32(l1)+10))
aQ=bO<<(uint(e)%32)
*_i32(a,uint32(c)+20)=aQ
bP=int32(*_u8(a,uint32(l1)+11))
aR=aQ|bP
*_i32(a,uint32(c)+20)=aR
bQ=int32(*_u8(a,uint32(l1)+12))
aS=bQ<<(uint(e)%32)
*_i32(a,uint32(c)+24)=aS
bR=int32(*_u8(a,uint32(l1)+13))
aT=aS|bR
*_i32(a,uint32(c)+24)=aT
bS=int32(*_u8(a,uint32(l1)+14))
aU=bS<<(uint(e)%32)
*_i32(a,uint32(c)+28)=aU
bT=int32(*_u8(a,uint32(l1)+15))
aV=aU|bT
*_i32(a,uint32(c)+28)=aV
s= -160
F=aL
G=aN
H=aJ
I=aP
J=aR
K=aT
L=aV
i:f=c+s
n=9
o=7
p=65535
aW=(K<<(uint(n)%32)|int32(uint32(L)>>(uint(o)%32)))&p
*_i32(a,uint32(f+212))=aW
aX=(J<<(uint(n)%32)|int32(uint32(K)>>(uint(o)%32)))&p
*_i32(a,uint32(f+208))=aX
aY=(I<<(uint(n)%32)|int32(uint32(J)>>(uint(o)%32)))&p
*_i32(a,uint32(f+204))=aY
aZ=(G<<(uint(n)%32)|int32(uint32(I)>>(uint(o)%32)))&p
*_i32(a,uint32(f+200))=aZ
a0=(F<<(uint(n)%32)|int32(uint32(G)>>(uint(o)%32)))&p
*_i32(a,uint32(f+196))=a0
*_i32(a,uint32(f+192))=(H<<(uint(n)%32)|int32(uint32(F)>>(uint(o)%32)))&p
if s!=0{goto j
}
h=q+200
i=b
N=ag
k:a7=0
O= *_i32(a,uint32(h))
if O==a7{W=a7
goto a
}
a8=base.I32_rem_s(int32(65537),O)
if a8==0{W=1
goto a
}
P=O
R=1
T=a8
U=0
V=65537
t=P
Q=R
S=T
a9=U
ba=V
l:bb=base.I32_rem_s(t,S)
bU=base.I32_div_s(ba,t)
u=a9-Q*bU
if bb!=0{P=S
R=u
T=bb
U=Q
V=t
t=P
Q=R
S=T
a9=U
ba=V
goto l
}
if u<0{goto m
}
bc=u
n:W=bc
a: *_i32(a,uint32(i))=W
v=0
bV= *_i32(a,uint32(h)+8)
bd=65535
*_i32(a,uint32(i)+4)=(v-bV)&bd
bW= *_i32(a,uint32(h)+4)
*_i32(a,uint32(i)+8)=(v-bW)&bd
X= *_i32(a,uint32(h)+12)
if X==v{af=v
goto b
}
be=base.I32_rem_s(int32(65537),X)
if be==0{af=1
goto b
}
Y=X
aa=1
ac=be
ad=0
ae=65537
w=Y
Z=aa
ab=ac
bf=ad
bg=ae
o:bh=base.I32_rem_s(w,ab)
bX=base.I32_div_s(bg,w)
x=bf-Z*bX
if bh!=0{Y=ab
aa=x
ac=bh
ad=Z
ae=w
w=Y
Z=aa
ab=ac
bf=ad
bg=ae
goto o
}
if x<0{goto p
}
bi=x
q:af=bi
b: *_i32(a,uint32(i)+12)=af
if N!=8{goto r
}
b1= *_i64(a,uint32(b)+4)
bk=32
*_i64(a,uint32(b)+4)=base.I64_rotl(b1,bk)
b2= *_i64(a,uint32(b)+196)
*_i64(a,uint32(b)+196)=base.I64_rotl(b2,bk)
Fn18832(m,q+8,216)
a=m.M
b0=m.ExcPending
if b0!=0{goto s
}
goto g
c:bn= *_i32(a,uint32(l0)+56)
if 1<uint32(bn-3){goto h
}
goto d
f:aB= *_i32(a,uint32(d+160))
aC=9
aD=7
aE=65535
aF=(aB<<(uint(aC)%32)|int32(uint32(A)>>(uint(aD)%32)))&aE
*_i32(a,uint32(d+220))=aF
aG=(E<<(uint(aC)%32)|int32(uint32(aB)>>(uint(aD)%32)))&aE
*_i32(a,uint32(d+216))=aG
r=r+32
y=az
z=ay
A=aA
B=ax
C=aw
D=aG
E=aF
goto e
j:a1= *_i32(a,uint32(f+160))
a2=9
a3=7
a4=65535
a5=(a1<<(uint(a2)%32)|int32(uint32(H)>>(uint(a3)%32)))&a4
*_i32(a,uint32(f+220))=a5
a6=(L<<(uint(a2)%32)|int32(uint32(a1)>>(uint(a3)%32)))&a4
*_i32(a,uint32(f+216))=a6
s=s+32
F=aZ
G=aY
H=a0
I=aX
J=aW
K=a6
L=a5
goto i
m:bc=u+65537
goto n
p:bi=x+65537
goto q
r:bY= *_i32(a,uint32(h-8))
*_i32(a,uint32(i)+16)=bY
bZ= *_i32(a,uint32(h-4))
*_i32(a,uint32(i)+20)=bZ
bj=24
h=h-bj
i=i+bj
N=N+1
goto k
s:return 0
}
func Fn22740(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var P,e,b,c,j,p,q,f,Q,g,R,h,S,T,U,r int32
var k,i,s,d,t,V,u,v,w,W,x,y,l,X,z,A int32
var B,Y,C,D,E,n,Z,F,G,H,aa,I,o,ab,J,K int32
var L,ac,N,O int32
P=0
*_u16(a,uint32(l0))=uint16(P)
e=l0+2
b=4
for{c=l0+b
j=3
p=b+j
*_u8(a,uint32(c+5))=uint8(p)
q=4
f=2
Q=b+f
*_u8(a,uint32(c+q))=uint8(Q)
g=1
R=b+g
*_u8(a,uint32(c+j))=uint8(R)
*_u8(a,uint32(c+f))=uint8(b)
h=b-q
S=h+j
*_u8(a,uint32(c+g))=uint8(S)
T=h+f
*_u8(a,uint32(c))=uint8(T)
U=h+g
*_u8(a,uint32(c-g))=uint8(U)
*_u8(a,uint32(c-f))=uint8(h)
if p!=255{b=b+8
continue
}
break
break
}
r=0
k=r
i=5
s=r
for{d=l0+i
t=d-3
V=int32(*_u8(a,uint32(l2+k)))
u=int32(*_u8(a,uint32(t)))
v=V+(s+u)
w=e+v&255
W=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(t))=uint8(W)
*_u8(a,uint32(w))=uint8(u)
x=d-2
y=k+1
if l1!=y{l=y
}else{l=0
}
X=int32(*_u8(a,uint32(l2+l)))
z=int32(*_u8(a,uint32(x)))
A=X+(v+z)
B=e+A&255
Y=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(x))=uint8(Y)
*_u8(a,uint32(B))=uint8(z)
C=1
D=d-C
E=l+C
if l1!=E{n=E
}else{n=0
}
Z=int32(*_u8(a,uint32(l2+n)))
F=int32(*_u8(a,uint32(D)))
G=Z+(A+F)
H=e+G&255
aa=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(D))=uint8(aa)
*_u8(a,uint32(H))=uint8(F)
I=n+1
if l1!=I{o=I
}else{o=0
}
ab=int32(*_u8(a,uint32(l2+o)))
J=int32(*_u8(a,uint32(d)))
K=(ab+(J+G))&255
L=e+K
ac=int32(*_u8(a,uint32(L)))
*_u8(a,uint32(d))=uint8(ac)
*_u8(a,uint32(L))=uint8(J)
N=o+1
if l1!=N{O=N
}else{O=0
}
if uint32(i-5)<252{k=O
i=i+4
s=K
continue
}
break
break
}
return
}
func Fn22854(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,c,d,b,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,e,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U int32
_,_,_,_=v,x,O,Q
f=m.G0
g=m.G4
if f-g<65536{goto g
}
h=m.G0
m.G0=h-32
if l1!=0{goto h
}
b:U=m.G0
m.G0=U+32
return
g:base.Wasm_trap_unreachable()
for{}
h:i= *_i32(a,uint32(l1))
if 0<i{goto i
}
j:C= *_i32(a,uint32(l0)+356)
if uint32(C)<=uint32(l1){goto d
}
D= *_i32(a,uint32(l0)+348)
if uint32(D)<=uint32(l1){goto k
}
F= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(F){goto d
}
G= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=G
*_i32(a,uint32(l0)+336)=l1
goto b
i:c=l1+4
d=0
l:b= *_i32(a,uint32(c))
if b==0{goto c
}
if l0==0{goto e
}
j= *_i32(a,uint32(l0)+356)
if uint32(j)<=uint32(b){goto f
}
k= *_i32(a,uint32(l0)+348)
if uint32(k)<=uint32(b){goto m
}
n= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(n){goto f
}
o= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=o
*_i32(a,uint32(l0)+336)=b
c:e=d+1
B= *_i32(a,uint32(l1))
if e<B{c=c+4
d=e
goto l
}
goto j
e:r= *(*int32)(unsafe.Add(a,_consts[107]))
if r!=0{goto n
}
o:z= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
f:p= *_i32(a,uint32(l0)+528)
if p==0{goto e
}
Fn22852(m,l0,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto c
m:l= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=l
*_i32(a,uint32(l0)+344)=b
goto c
a:return
n:s= *(*int32)(unsafe.Add(a,_consts[109]))
t=m.T0[s].(func(*base.Module,int32)int32)(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=28166848
w= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=w-t
x=28166884
y= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=y-1
goto o
d:H= *_i32(a,uint32(l0)+528)
if H!=0{goto p
}
J= *(*int32)(unsafe.Add(a,_consts[107]))
if J!=0{goto q
}
r:S= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[S].(func(*base.Module,int32))(m,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
k:E= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=E
*_i32(a,uint32(l0)+344)=l1
goto b
p:Fn22852(m,l0,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
q:K= *(*int32)(unsafe.Add(a,_consts[109]))
L=m.T0[K].(func(*base.Module,int32)int32)(m,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=28166848
P= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=P-L
Q=28166884
R= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=R-1
goto r
}
func Fn23155(m*base.Module,l0 int32)int32{a:=m.M
var l,n,o,b,p,e,c,d,h,q,i,r,f,s,t,u int32
var v,w,x,y,z,A,B,C,j,k,D,g,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z int32
_,_,_,_,_,_=x,z,I,K,T,V
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
b= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(b)+52)
if p==0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[112]))
if e<=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[113]))
d=c
h=e
e:q= *_i32(a,uint32(d))
if b!=q{goto f
}
r= *_i32(a,uint32(b)+48)
if r!=1{goto a
}
f=e-1
*(*int32)(unsafe.Add(a,_consts[112]))=f
s= *_i32(a,uint32(c+f<<2))
*_i32(a,uint32(d))=s
if f!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[107]))
if t!=0{goto g
}
h:B= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[113]))=0
a:j= *_i32(a,uint32(b)+48)
k=1
*_i32(a,uint32(b)+48)=j-k
if j<=k{goto i
}
j:Z=m.G0
m.G0=Z+32
return 0
d:base.Wasm_trap_unreachable()
for{}
f:i=h-1
if i!=0{d=d+4
h=i
goto e
}
goto a
g:u= *(*int32)(unsafe.Add(a,_consts[109]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,c)
a=m.M
w=m.ExcPending
if w==0{x=28166848
y= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=y-v
z=28166884
A= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=A-1
goto h
}
b:return 0
i:D=int32(*_u8(a,uint32(b)+36))
if D&1==0{goto c
}
g= *_i32(a,uint32(b)+24)
if g==0{goto c
}
E= *(*int32)(unsafe.Add(a,_consts[107]))
if E!=0{goto k
}
l:N= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[N].(func(*base.Module,int32))(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
c:P= *(*int32)(unsafe.Add(a,_consts[107]))
if P!=0{goto m
}
n:X= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[X].(func(*base.Module,int32))(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto j
k:F= *(*int32)(unsafe.Add(a,_consts[109]))
G=m.T0[F].(func(*base.Module,int32)int32)(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I=28166848
J= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=J-G
K=28166884
L= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=L-1
goto l
m:Q= *(*int32)(unsafe.Add(a,_consts[109]))
R=m.T0[Q].(func(*base.Module,int32)int32)(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
T=28166848
U= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=U-R
V=28166884
W= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=W-1
goto n
}
func Fn23218(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,q,r,k,s,d,b,t,e,u,i,v,w,x,y,z int32
var A,B,C,D,E,F,l,f,c,G,g,H,n,j,o,I int32
var J int32
var K,p,L,N int64
h= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(h)+52)
r= *(*int32)(unsafe.Add(a,_consts[114]))
k=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,q,l1,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if k!=0{goto g
}
h:A= *_i32(a,uint32(h)+52)
B= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l0)+24)
D= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[D].(func(*base.Module,int32,int32,int32,int32))(m,A,B,C,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+24)=l1
F=int32(*_u16(a,uint32(l0)+28))
l=10
if F&l==l{goto i
}
j:return
a:return
g:K= *_i64(a,uint32(h)+16)
p=1
*_i64(a,uint32(h)+16)=K+p
d= *_i32(a,uint32(k)+4)
L= *_i64(a,uint32(d)+32)
*_i64(a,uint32(d)+32)=L+p
b= *_i32(a,uint32(d)+12)
t=int32(*_u8(a,uint32(d)+28))
if t&2==0{goto b
}
e= *_i32(a,uint32(d)+44)
u= *_i32(a,uint32(b)+8)
if d==u{goto k
}
l:i= *_i32(a,uint32(d)+40)
if i==0{goto m
}
*_i32(a,uint32(i)+44)=e
if e!=0{goto c
}
*_i32(a,uint32(b))=i
b:N= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=N-1
w= *_i32(a,uint32(b)+52)
x= *_i32(a,uint32(d))
y= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[y].(func(*base.Module,int32,int32,int32))(m,w,x,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto h
k: *_i32(a,uint32(b)+8)=e
goto l
c: *_i32(a,uint32(e)+40)=i
goto b
n:v=2
*_u8(a,uint32(b)+41)=uint8(v)
*_i32(a,uint32(b))=0
goto b
m: *_i32(a,uint32(b)+4)=e
if e==0{goto n
}
goto c
i:f= *_i32(a,uint32(l0)+44)
c= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(c)+8)
if l0==G{goto o
}
p:g= *_i32(a,uint32(l0)+40)
if g==0{goto q
}
*_i32(a,uint32(g)+44)=f
if f!=0{goto d
}
*_i32(a,uint32(l0)+40)=g
*_i32(a,uint32(l0)+44)=0
o=g
r: *_i32(a,uint32(o)+44)=l0
e: *_i32(a,uint32(c))=l0
goto j
o: *_i32(a,uint32(c)+8)=f
goto p
f: *_i32(a,uint32(c)+4)=l0
I=int32(*_u8(a,uint32(c)+40))
if I==0{goto e
}
J=1
*_u8(a,uint32(c)+41)=uint8(J)
goto e
d: *_i32(a,uint32(f)+40)=g
n=0
*_i32(a,uint32(l0)+44)=n
j= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+40)=j
if j==n{goto f
}
o=j
goto r
q: *_i32(a,uint32(c)+4)=f
if f!=0{goto d
}
*_i32(a,uint32(l0)+44)=0
H=2
*_u8(a,uint32(c)+41)=uint8(H)
goto f
}
func Fn23277(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,s,t,u,v,i,w,x,y,d,z,A,B,C,D,e int32
var E,F,G,f,H,I,j,J,b,k,K,l,L,n,g,N int32
var o,p,q,r,c,O int64
_=F
h= *(*int32)(unsafe.Add(a,_consts[117]))
if h!=0{goto e
}
f:u= *(*int32)(unsafe.Add(a,_consts[107]))
if u!=0{goto g
}
I= *(*int32)(unsafe.Add(a,_consts[118]))
j=m.T0[I].(func(*base.Module,int32)int32)(m,64)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if j==0{goto b
}
b=j
d:c=0
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
*_i32(a,uint32(l2))=b
k= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(k)+8)
l=K+9
L= *_i32(a,uint32(k)+4)
n=base.I32_div_s(L,int32(2))
if n<l{goto h
}
g=n
i: *_i32(a,uint32(b)+16)=g
O= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l0)+72)=O+base.I64_extend_i32_s(g)
return 0
b: *_i32(a,uint32(l2))=0
Fn23233(m,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return 7
e:s=m.T0[h].(func(*base.Module,int32)int32)(m,100)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto b
}
goto f
a:return 0
g:v= *(*int32)(unsafe.Add(a,_consts[119]))
i=m.T0[v].(func(*base.Module,int32)int32)(m,64)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[120]))
if uint32(x)<=63{goto j
}
k:o= *(*int64)(unsafe.Add(a,_consts[121]))
if o<=0{goto c
}
p=base.I64_extend_i32_s(i)
q=int64(*(*uint32)(unsafe.Add(a,_consts[110])))
if o-p<=q{goto l
}
*(*int32)(unsafe.Add(a,_consts[122]))=0
c:y= *(*int32)(unsafe.Add(a,_consts[118]))
d=m.T0[y].(func(*base.Module,int32)int32)(m,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if d==0{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[109]))
B=m.T0[A].(func(*base.Module,int32)int32)(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[110]))
e=B+D
*(*int32)(unsafe.Add(a,_consts[110]))=e
E= *(*int32)(unsafe.Add(a,_consts[123]))
if uint32(E)<uint32(e){goto m
}
n:F=28166884
G= *(*int32)(unsafe.Add(a,_consts[111]))
f=G+1
*(*int32)(unsafe.Add(a,_consts[111]))=f
H= *(*int32)(unsafe.Add(a,_consts[124]))
if uint32(f)<=uint32(H){b=d
goto d
}
*(*int32)(unsafe.Add(a,_consts[124]))=f
b=d
goto d
j: *(*int32)(unsafe.Add(a,_consts[120]))=64
goto k
l: *(*int32)(unsafe.Add(a,_consts[122]))=1
r= *(*int64)(unsafe.Add(a,_consts[125]))
if r==0{goto c
}
if q<r-p{goto c
}
goto b
m: *(*int32)(unsafe.Add(a,_consts[123]))=e
goto n
h:g=l
goto i
}
func Fn23334(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aA,f,aB,aC,k,G,H,I,b,c,t,J,u,K,L,i int32
var N,l,O,v,P,Q,w,n,R,S,T,U,V,aD,W,X int32
var g,o,Y,Z,aa,d,e,x,ab,y,ac,ad,j,ae,p,af int32
var z,ag,ah,A,q,ai,aj,ak,al,am,aE,an,ao,h,aF,ap int32
var aq,ar,B,C,D,as,at,au,E,av,r,s,aG,aw,aH,aI int32
var aJ,aK,aL,aM,ax,F int32
var ay,az int64
aA=m.G0
f=aA-16
m.G0=f
aB=int32(*_u8(a,uint32(l4)))
aC=int32(*_u8(a,uint32(l2)))
k=int32(*_i8(a,uint32(l2)+1))
if 0<=k{g=k
goto c
}
G=int32(*_i8(a,uint32(l2)+2))
H=G&255
if 0<=G{goto g
}
I=int32(*_i8(a,uint32(l2)+3))
if 0<=I{goto h
}
b=l2+1
c=f+8
t=int32(*_u8(a,uint32(b)))
J=base.I32_extend8_s(t)
if 0<=J{goto i
}
u=int32(*_i8(a,uint32(b)+1))
if 0<=u{goto j
}
K=u&255
L=int32(*_i8(a,uint32(b)+2))
i=(L&127|t<<14)&2080895
if 0<=L{goto k
}
N=int32(*_i8(a,uint32(b)+3))
l=(N&127|K<<14)&2080895
if 0<=N{goto l
}
O=int32(*_u8(a,uint32(b)+4))
v=O|i<<14
P=base.I32_extend8_s(O)
if 0<=P{goto m
}
Q=int32(*_i8(a,uint32(b)+5))
w=Q&255|l<<14
n=l|i<<7
if 0<=Q{goto n
}
R=int32(*_i8(a,uint32(b)+6))
S=R&255|v<<14
if 0<=R{goto o
}
T=int32(*_i8(a,uint32(b)+7))
U=T&255|w<<14
V=S&2080895
if 0<=T{goto p
}
aD=int32(*_u8(a,uint32(b)+8))
W=15
*_i64(a,uint32(c))=base.I64_extend_i32_u(U<<8&532709120|(aD|V<<(uint(W)%32)))|base.I64_extend_i32_u(int32(uint32(P)>>3)&W|n<<4)<<32
a:ay= *_i64(a,uint32(f)+8)
if 4294967296<=uint64(ay){goto q
}
X=base.I32_wrap_i64(ay)
r:g=X
c:o=int32(*_i8(a,uint32(l4)+1))
if 0<=o{h=o
goto d
}
Y=int32(*_i8(a,uint32(l4)+2))
Z=Y&255
if 0<=Y{goto s
}
aa=int32(*_i8(a,uint32(l4)+3))
if 0<=aa{goto t
}
d=l4+1
e=f+8
x=int32(*_u8(a,uint32(d)))
ab=base.I32_extend8_s(x)
if 0<=ab{goto u
}
y=int32(*_i8(a,uint32(d)+1))
if 0<=y{goto v
}
ac=y&255
ad=int32(*_i8(a,uint32(d)+2))
j=(ad&127|x<<14)&2080895
if 0<=ad{goto w
}
ae=int32(*_i8(a,uint32(d)+3))
p=(ae&127|ac<<14)&2080895
if 0<=ae{goto x
}
af=int32(*_u8(a,uint32(d)+4))
z=af|j<<14
ag=base.I32_extend8_s(af)
if 0<=ag{goto y
}
ah=int32(*_i8(a,uint32(d)+5))
A=ah&255|p<<14
q=p|j<<7
if 0<=ah{goto z
}
ai=int32(*_i8(a,uint32(d)+6))
aj=ai&255|z<<14
if 0<=ai{goto A
}
ak=int32(*_i8(a,uint32(d)+7))
al=ak&255|A<<14
am=aj&2080895
if 0<=ak{goto B
}
aE=int32(*_u8(a,uint32(d)+8))
an=15
*_i64(a,uint32(e))=base.I64_extend_i32_u(al<<8&532709120|(aE|am<<(uint(an)%32)))|base.I64_extend_i32_u(int32(uint32(ag)>>3)&an|q<<4)<<32
b:az= *_i64(a,uint32(f)+8)
if 4294967296<=uint64(az){goto C
}
ao=base.I32_wrap_i64(az)
D:h=ao
d:aF= *_i32(a,uint32(l0)+12)
ap= *_i32(a,uint32(aF)+28)
if g<h{goto E
}
aq=h
F:ar=base.I32_div_s(aq-13,int32(2))
B=0
if ar==B{r=B
goto e
}
C=l2+aC
D=l4+aB
as=ar
G:at=int32(*_u8(a,uint32(C)))
au=int32(*_u8(a,uint32(D)))
if at==au{goto H
}
r=at-au
e:if r!=0{goto I
}
s=g-h
J:if s==0{goto K
}
aL= *_i32(a,uint32(ap)+16)
aM=int32(*_u8(a,uint32(aL)))
if aM!=0{goto L
}
ax=s
M:F=ax
f:m.G0=f+16
return F
g:g=k&127<<7|H
goto c
h:g=H<<7&16256|k&127<<14|I
goto c
i: *_i64(a,uint32(c))=base.I64_extend_i32_u(t)
goto a
j: *_i64(a,uint32(c))=base.I64_extend_i32_u(u)&255|base.I64_extend_i32_u(J)&127<<7
goto a
k: *_i64(a,uint32(c))=base.I64_extend_i32_u(i|K<<7&16256)
goto a
l: *_i64(a,uint32(c))=base.I64_extend_i32_u(l|i<<7)
goto a
m: *_i64(a,uint32(c))=base.I64_extend_i32_u(v|l<<7)|base.I64_extend_i32_u(int32(uint32(i)>>18))<<32
goto a
n: *_i64(a,uint32(c))=base.I64_extend_i32_u(w|v<<7&266354560)|base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
goto a
o: *_i64(a,uint32(c))=base.I64_extend_i32_u(S&-266354561|w<<7&266354560)|base.I64_extend_i32_u(int32(uint32(n)>>11))<<32
goto a
p: *_i64(a,uint32(c))=base.I64_extend_i32_u(U&-266354561|V<<7)|base.I64_extend_i32_u(int32(uint32(n)>>4))<<32
goto a
q:X= -1
goto r
s:h=o&127<<7|Z
goto d
t:h=Z<<7&16256|o&127<<14|aa
goto d
u: *_i64(a,uint32(e))=base.I64_extend_i32_u(x)
goto b
v: *_i64(a,uint32(e))=base.I64_extend_i32_u(y)&255|base.I64_extend_i32_u(ab)&127<<7
goto b
w: *_i64(a,uint32(e))=base.I64_extend_i32_u(j|ac<<7&16256)
goto b
x: *_i64(a,uint32(e))=base.I64_extend_i32_u(p|j<<7)
goto b
y: *_i64(a,uint32(e))=base.I64_extend_i32_u(z|p<<7)|base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
goto b
z: *_i64(a,uint32(e))=base.I64_extend_i32_u(A|z<<7&266354560)|base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
goto b
A: *_i64(a,uint32(e))=base.I64_extend_i32_u(aj&-266354561|A<<7&266354560)|base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
goto b
B: *_i64(a,uint32(e))=base.I64_extend_i32_u(al&-266354561|am<<7)|base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
goto b
C:ao= -1
goto D
E:aq=g
goto F
H:E=1
av=as-E
if av!=0{C=C+E
D=D+E
as=av
goto G
}
r=B
goto e
I:s=r
goto J
K:aG=int32(*_u16(a,uint32(ap)+6))
if uint32(aG)<2{F=0
goto f
}
aw= *_i32(a,uint32(l0)+16)
aH= *_i32(a,uint32(l1))
if aH==0{goto N
}
O:aJ=Fn23267(m,l3,l2,aw,1)
a=m.M
aK=m.ExcPending
if aK!=0{goto P
}
F=aJ
goto f
N:Fn23281(m,l5,l4,aw)
a=m.M
aI=m.ExcPending
if aI==0{*_i32(a,uint32(l1))=1
goto O
}
P:return 0
L:ax=0-s
goto M
}
func Fn23367(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var t,u,v,h,w,x,y,z,A,i,B,C,D,c,E,F int32
var G,H,I,d,J,K,L,e,N,O,P,Q,f,j,b,k int32
var R,S,l,T,g,U,n,V int32
var o,p,q,r,s int64
_,_=K,R
t=m.G0
u=m.G4
if t-u<65536{goto e
}
v=m.G0
m.G0=v-32
h=Fn23075(m,l0,9542056)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if h!=0{goto f
}
if l0!=0{goto g
}
z= *(*int32)(unsafe.Add(a,_consts[107]))
if z!=0{goto h
}
O= *(*int32)(unsafe.Add(a,_consts[118]))
P=m.T0[O].(func(*base.Module,int32)int32)(m,20)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f=P
i:if f!=0{b=f
goto b
}
d: *_i32(a,uint32(l4))=0
j=7
j:n=j
k:V=m.G0
m.G0=V+32
return n
e:base.Wasm_trap_unreachable()
for{}
b:k=0
*_i32(a,uint32(b)+16)=k
s=0
*_i64(a,uint32(b)+8)=s
*_i64(a,uint32(b))=s
*_i32(a,uint32(l4))=b
R=Fn23079(m,l0,2,k)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+12)=l0
l= *_i32(a,uint32(l3))
T=int32(*_u8(a,uint32(l)+4))
if T==98{goto l
}
g=1
m: *_u8(a,uint32(b)+16)=uint8(g)
U=int32(*_u8(a,uint32(l+g)+4))
*_u8(a,uint32(b)+17)=uint8(base.B2i32(U==116))
n=0
goto k
a:return 0
f:j=h
goto j
g:x=Fn22872(m,l0,20)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=x
goto i
h:A= *(*int32)(unsafe.Add(a,_consts[119]))
i=m.T0[A].(func(*base.Module,int32)int32)(m,20)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[120]))
if uint32(C)<=19{goto n
}
o:o= *(*int64)(unsafe.Add(a,_consts[121]))
if o<=0{goto c
}
p=base.I64_extend_i32_s(i)
q=int64(*(*uint32)(unsafe.Add(a,_consts[110])))
if o-p<=q{goto p
}
*(*int32)(unsafe.Add(a,_consts[122]))=0
c:D= *(*int32)(unsafe.Add(a,_consts[118]))
c=m.T0[D].(func(*base.Module,int32)int32)(m,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if c==0{goto d
}
F= *(*int32)(unsafe.Add(a,_consts[109]))
G=m.T0[F].(func(*base.Module,int32)int32)(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[110]))
d=G+I
*(*int32)(unsafe.Add(a,_consts[110]))=d
J= *(*int32)(unsafe.Add(a,_consts[123]))
if uint32(J)<uint32(d){goto q
}
r:K=28166884
L= *(*int32)(unsafe.Add(a,_consts[111]))
e=L+1
*(*int32)(unsafe.Add(a,_consts[111]))=e
N= *(*int32)(unsafe.Add(a,_consts[124]))
if uint32(e)<=uint32(N){b=c
goto b
}
*(*int32)(unsafe.Add(a,_consts[124]))=e
b=c
goto b
n: *(*int32)(unsafe.Add(a,_consts[120]))=20
goto o
p: *(*int32)(unsafe.Add(a,_consts[122]))=1
r= *(*int64)(unsafe.Add(a,_consts[125]))
if r==0{goto c
}
if q<r-p{goto c
}
goto d
q: *(*int32)(unsafe.Add(a,_consts[123]))=d
goto r
l:g=2
goto m
}
func Fn24474(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,e,i,K,L,r,N,c,O,j,P,Q,R,S,T,U int32
var V,W,X,Y,Z,aa,s,ab,ac,ad,f,ae,t,af,h,g int32
var ag,u,ah,ai,aj,v,b,ak,w,n,k,o,al,am,x,p int32
var an,ao,y,ap,aq,ar,z,A,l,B,as,at,C,D,E,au int32
var av,aw,ax,F,ay,az,aA,aB,G,q,aC,aD,H,I,d int32
J=m.G0
e=J-32
m.G0=e
i= *_i32(a,uint32(l0)+8)
K=int32(*_u8(a,uint32(i)+172))
L=K&247
*_u8(a,uint32(i)+172)=uint8(L)
i:r=0
N=int32(*_u8(a,uint32(i)+172))
if N&8!=0{h=r
goto h
}
c= *_i32(a,uint32(i))
O=int32(*_u8(a,uint32(c)+1624))
if O&2!=0{f=0
goto d
}
j=1
P= *_i32(a,uint32(c)+328)
if P!=0{f=j
goto d
}
Q= *_i32(a,uint32(c)+32)
if Q!=0{f=j
goto d
}
R= *_i32(a,uint32(c)+44)
if R!=0{f=j
goto d
}
S=Fn25468(m,c+72)
a=m.M
if S==0{goto c
}
T=Fn25468(m,c+104)
a=m.M
if T==0{goto c
}
U=Fn25468(m,c+136)
a=m.M
if U==0{goto c
}
V=Fn25468(m,c+168)
a=m.M
if V==0{goto c
}
W=Fn25468(m,c+200)
a=m.M
if W==0{goto c
}
X=Fn25468(m,c+232)
a=m.M
if X==0{goto c
}
Y=Fn25468(m,c+264)
a=m.M
if Y==0{goto c
}
Z=Fn25468(m,c+296)
a=m.M
if Z!=0{goto j
}
c:aa= *_i32(a,uint32(c)+1516)
if 0<aa{f=j
goto d
}
j:s=0
ab= *_i32(a,uint32(c)+56)
if ab==s{f=s
goto d
}
ac= *_i32(a,uint32(c)+1548)
ad= *_i32(a,uint32(c)+1432)
f=base.B2i32(uint32(ad)<uint32(ac))
d:if f==0{h=r
goto h
}
ae= *_i32(a,uint32(i))
t=Fn25499(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto e
}
if t==0{goto i
}
h=t
h:if h< -900{goto k
}
w=0
n= *_i32(a,uint32(l0)+8)
k=n+40
o= *_i32(a,uint32(k))
if o==w{goto l
}
al= *_i32(a,uint32(o)+8)
am= *_i32(a,uint32(o)+12)
x=base.B2i32(uint32(am)<=uint32(al))
m:if x!=0{d=w
goto b
}
p=Fn24287(m,k,16171,l0,e+28)
a=m.M
an=m.ExcPending
if an!=0{goto e
}
if p!=0{goto n
}
if l1==0{goto f
}
ax=int32(*_u8(a,uint32(l1)+1075))
if ax&64==0{goto f
}
F= *_i32(a,uint32(l1)+2064)
if F!=0{goto o
}
p:az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(az)+8)
if aA<=0{goto f
}
Fn24491(m,l1,l0,9070461,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto e
}
f:G=0
q= *_i32(a,uint32(k))
if q==G{goto q
}
aC= *_i32(a,uint32(q)+8)
aD= *_i32(a,uint32(q)+12)
H=base.B2i32(uint32(aD)<=uint32(aC))
r:if H!=0{goto s
}
I=81
t:d=I
b:m.G0=e+32
return d
e:return 0
k:g=55
if l1==0{d=g
goto b
}
ag=int32(*_u8(a,uint32(l1)+1075))
if ag&64==0{d=g
goto b
}
u= *_i32(a,uint32(l1)+2064)
if u!=0{goto u
}
if l0==0{d=g
goto b
}
v:ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai)+8)
if aj<=0{d=g
goto b
}
switch h+905{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
case 4:goto A
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto B
case 368:goto C
case 369:goto D
case 370:goto E
case 371:goto F
case 372:goto G
case 373:goto H
case 374:goto I
case 375:goto J
case 376:goto K
case 377:goto L
case 378:goto M
case 379:goto N
case 380:goto O
case 381:goto P
case 382:goto Q
case 383:goto R
case 384:goto S
case 386:goto T
case 387:goto U
case 388:goto V
case 389:goto W
case 390:goto X
case 391:goto Y
case 392:goto Z
case 393:goto aa
case 394:goto ab
case 395:goto ac
case 396:goto ad
case 397:goto ae
case 398:goto af
case 399:goto ag
case 400:goto ah
case 401:goto ai
case 402:goto aj
case 403:goto ak
case 404:goto al
default:}
if h==0{v=8546698
goto am
}
B:v=8984268
am:b=v
a: *_i32(a,uint32(e)+20)=h
*_i32(a,uint32(e)+16)=b
Fn24491(m,l1,l0,9095529,e+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto e
}
d=g
goto b
u:if l0==0{d=g
goto b
}
ah= *_i32(a,uint32(u)+4)
if 0<ah{goto v
}
d=g
goto b
w:b=8933204
goto a
C:b=8595096
goto a
x:b=9049275
goto a
y:b=8849130
goto a
z:b=9060292
goto a
A:b=8402354
goto a
D:b=8932834
goto a
E:b=8799831
goto a
F:b=8647445
goto a
G:b=9045665
goto a
H:b=8941492
goto a
I:b=9026714
goto a
J:b=8846342
goto a
K:b=8782736
goto a
L:b=8671278
goto a
M:b=9215392
goto a
N:b=8735527
goto a
O:b=8720935
goto a
P:b=8646998
goto a
Q:b=8646745
goto a
R:b=9018200
goto a
S:b=8647198
goto a
T:b=8892496
goto a
U:b=8809508
goto a
V:b=8484807
goto a
W:b=9024240
goto a
X:b=9049827
goto a
Y:b=8892233
goto a
Z:b=9018330
goto a
aa:b=8782116
goto a
ab:b=8846373
goto a
ac:b=9018546
goto a
ad:b=8954436
goto a
ae:b=9049804
goto a
af:b=9285035
goto a
ag:b=8541680
goto a
ah:b=8647063
goto a
ai:b=8809529
goto a
aj:b=8742246
goto a
ak:b=8994827
goto a
al:b=8487519
goto a
l:x=1
goto m
n:if p!=81{d=p
goto b
}
if l1==0{goto g
}
ao=int32(*_u8(a,uint32(l1)+1075))
if ao&64==0{goto g
}
y= *_i32(a,uint32(l1)+2064)
if y!=0{goto an
}
ao:aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(aq)+8)
if ar<=0{goto g
}
z=0
A= *_i32(a,uint32(k))
if A==z{goto ap
}
l=A
B=z
aq:as= *_i32(a,uint32(l)+12)
at= *_i32(a,uint32(l)+8)
C=as+B-at
D= *_i32(a,uint32(l))
if D!=0{l=D
B=C
goto aq
}
E=C
ar: *_i32(a,uint32(e))=E
Fn24491(m,l1,l0,9249788,e)
a=m.M
au=m.ExcPending
if au!=0{goto e
}
g:av=int32(*_u8(a,uint32(n)+172))
aw=av|8
*_u8(a,uint32(n)+172)=uint8(aw)
d=81
goto b
an:ap= *_i32(a,uint32(y)+4)
if ap<=0{goto g
}
goto ao
ap:E=0
goto ar
o:ay= *_i32(a,uint32(F)+4)
if ay<=0{goto f
}
goto p
q:H=1
goto r
s:I=G
goto t
}
func Fn24475(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var I,k,x,e,t,y,J,j,p,K,z,b,L,N,O,P int32
var Q,c,R,q,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var A,ae,af,ag,h,B,ah,f,ai,C,aj,ak,al,D,am,an int32
var ao,r,ap,aq,u,ar,as,at,au,av,aw,d,ax,s,ay,az int32
var aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,E,aK,aL,aM,i,v int32
var aN,g,aO,F,aP,aQ,aR,G,aS,aT,aU,l,aV,w,aW,aX int32
var n,o,aY,aZ,H int32
I=m.G0
k=I-16
m.G0=k
x=int32(*_u8(a,uint32(l0)+17))
if x&1==0{goto h
}
if x&2!=0{goto h
}
e= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(e))
if t==0{goto h
}
y=int32(*_u8(a,uint32(e)+172))
if y&1==0{goto o
}
h:J=1
*_u8(a,uint32(l2))=uint8(J)
H=0
p:m.G0=k+16
return H
o:j= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=l1
if y&4!=0{goto q
}
p=Fn25527(m,t,0)
a=m.M
K=m.ExcPending
if K!=0{goto f
}
if p!=0{goto r
}
O=int32(*_u8(a,uint32(e)+172))
P=O|4
*_u8(a,uint32(e)+172)=uint8(P)
Q= *_i32(a,uint32(e))
c=Q
s:R=int32(*_u8(a,uint32(c)+1624))
if R&2!=0{h=0
goto d
}
q=1
S= *_i32(a,uint32(c)+328)
if S!=0{h=q
goto d
}
T= *_i32(a,uint32(c)+32)
if T!=0{h=q
goto d
}
U= *_i32(a,uint32(c)+44)
if U!=0{h=q
goto d
}
V=Fn25468(m,c+72)
a=m.M
if V==0{goto b
}
W=Fn25468(m,c+104)
a=m.M
if W==0{goto b
}
X=Fn25468(m,c+136)
a=m.M
if X==0{goto b
}
Y=Fn25468(m,c+168)
a=m.M
if Y==0{goto b
}
Z=Fn25468(m,c+200)
a=m.M
if Z==0{goto b
}
aa=Fn25468(m,c+232)
a=m.M
if aa==0{goto b
}
ab=Fn25468(m,c+264)
a=m.M
if ab==0{goto b
}
ac=Fn25468(m,c+296)
a=m.M
if ac!=0{goto t
}
b:ad= *_i32(a,uint32(c)+1516)
if 0<ad{h=q
goto d
}
t:A=0
ae= *_i32(a,uint32(c)+56)
if ae==A{h=A
goto d
}
af= *_i32(a,uint32(c)+1548)
ag= *_i32(a,uint32(c)+1432)
h=base.B2i32(uint32(ag)<uint32(af))
d:if h!=0{goto u
}
v:f= *_i32(a,uint32(e))
ai=int32(*_u8(a,uint32(f)+1624))
if ai&2!=0{r=0
goto i
}
C=1
aj= *_i32(a,uint32(f)+24)
ak= *_i32(a,uint32(f)+1452)
if aj!=ak{r=C
goto i
}
al=int32(*_u8(a,uint32(f)+1623))
D=int32(*_u8(a,uint32(f)+1624))
if al|D&8!=0{goto k
}
am= *_i32(a,uint32(f)+56)
if am==0{goto k
}
an= *_i32(a,uint32(f)+1548)
ao= *_i32(a,uint32(f)+1432)
if uint32(ao)<uint32(an){r=C
goto i
}
k:r=base.B2i32(D&12==0)
i:if r==0{goto w
}
ap=Fn24473(m,l0,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto f
}
u=ap
x:ar=int32(*_u8(a,uint32(e)+172))
if ar&1!=0{goto y
}
if u==0{goto l
}
as=0
*_u8(a,uint32(l2))=uint8(as)
at= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(at)+4)=j
z:n=u
o=2
g:aY=int32(*_u8(a,uint32(l0)+17))
aZ=o|aY&253
*_u8(a,uint32(l0)+17)=uint8(aZ)
H=n
goto p
y:aW=1
*_u8(a,uint32(l2))=uint8(aW)
aX= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(aX)+4)=j
goto z
m:n=0
o=2
goto g
l:d= *_i32(a,uint32(e))
ax=int32(*_u8(a,uint32(d)+1624))
if ax&2!=0{i=0
goto e
}
s=1
ay= *_i32(a,uint32(d)+328)
if ay!=0{i=s
goto e
}
az= *_i32(a,uint32(d)+32)
if az!=0{i=s
goto e
}
aA= *_i32(a,uint32(d)+44)
if aA!=0{i=s
goto e
}
aB=Fn25468(m,d+72)
a=m.M
if aB==0{goto c
}
aC=Fn25468(m,d+104)
a=m.M
if aC==0{goto c
}
aD=Fn25468(m,d+136)
a=m.M
if aD==0{goto c
}
aE=Fn25468(m,d+168)
a=m.M
if aE==0{goto c
}
aF=Fn25468(m,d+200)
a=m.M
if aF==0{goto c
}
aG=Fn25468(m,d+232)
a=m.M
if aG==0{goto c
}
aH=Fn25468(m,d+264)
a=m.M
if aH==0{goto c
}
aI=Fn25468(m,d+296)
a=m.M
if aI!=0{goto A
}
c:aJ= *_i32(a,uint32(d)+1516)
if 0<aJ{i=s
goto e
}
A:E=0
aK= *_i32(a,uint32(d)+56)
if aK==E{i=E
goto e
}
aL= *_i32(a,uint32(d)+1548)
aM= *_i32(a,uint32(d)+1432)
i=base.B2i32(uint32(aM)<uint32(aL))
e:if i!=0{goto B
}
g= *_i32(a,uint32(e))
aO=int32(*_u8(a,uint32(g)+1624))
if aO&2!=0{l=0
goto j
}
F=1
aP= *_i32(a,uint32(g)+24)
aQ= *_i32(a,uint32(g)+1452)
if aP!=aQ{l=F
goto j
}
aR=int32(*_u8(a,uint32(g)+1623))
G=int32(*_u8(a,uint32(g)+1624))
if aR|G&8!=0{goto n
}
aS= *_i32(a,uint32(g)+56)
if aS==0{goto n
}
aT= *_i32(a,uint32(g)+1548)
aU= *_i32(a,uint32(g)+1432)
if uint32(aU)<uint32(aT){l=F
goto j
}
n:l=base.B2i32(G&12==0)
j:aV= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(aV)+4)=j
w=0
*_u8(a,uint32(l2))=uint8(base.B2i32(l==w))
if l!=0{n=w
o=w
goto g
}
goto m
w:au=int32(*_u8(a,uint32(e)+172))
if au&1==0{goto l
}
av=1
*_u8(a,uint32(l2))=uint8(av)
aw= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(aw)+4)=j
goto m
q:c=t
goto s
f:return 0
r:switch p+905{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
case 4:goto G
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto H
case 368:goto I
case 369:goto J
case 370:goto K
case 371:goto L
case 372:goto M
case 373:goto N
case 374:goto O
case 375:goto P
case 376:goto Q
case 377:goto R
case 378:goto S
case 379:goto T
case 380:goto U
case 381:goto V
case 382:goto W
case 383:goto X
case 384:goto Y
case 386:goto Z
case 387:goto aa
case 388:goto ab
case 389:goto ac
case 390:goto ad
case 391:goto ae
case 392:goto af
case 393:goto ag
case 394:goto ah
case 395:goto ai
case 396:goto aj
case 397:goto ak
case 398:goto al
case 399:goto am
case 400:goto an
case 401:goto ao
case 402:goto ap
case 403:goto aq
case 404:goto ar
default:}
if p==0{z=8546698
goto as
}
H:z=8984268
as:b=z
a: *_i32(a,uint32(k)+4)=p
*_i32(a,uint32(k))=b
Fn24486(m,l1,9534897,k)
a=m.M
L=m.ExcPending
if L!=0{goto f
}
N= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(N)+4)=j
n=55
o=2
goto g
C:b=8933204
goto a
I:b=8595096
goto a
D:b=9049275
goto a
E:b=8849130
goto a
F:b=9060292
goto a
G:b=8402354
goto a
J:b=8932834
goto a
K:b=8799831
goto a
L:b=8647445
goto a
M:b=9045665
goto a
N:b=8941492
goto a
O:b=9026714
goto a
P:b=8846342
goto a
Q:b=8782736
goto a
R:b=8671278
goto a
S:b=9215392
goto a
T:b=8735527
goto a
U:b=8720935
goto a
V:b=8646998
goto a
W:b=8646745
goto a
X:b=9018200
goto a
Y:b=8647198
goto a
Z:b=8892496
goto a
aa:b=8809508
goto a
ab:b=8484807
goto a
ac:b=9024240
goto a
ad:b=9049827
goto a
ae:b=8892233
goto a
af:b=9018330
goto a
ag:b=8782116
goto a
ah:b=8846373
goto a
ai:b=9018546
goto a
aj:b=8954436
goto a
ak:b=9049804
goto a
al:b=9285035
goto a
am:b=8541680
goto a
an:b=8647063
goto a
ao:b=8809529
goto a
ap:b=8742246
goto a
aq:b=8994827
goto a
ar:b=8487519
goto a
u:B=Fn24474(m,l0,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto f
}
if B!=0{u=B
goto x
}
goto v
B:v=0
*_u8(a,uint32(l2))=uint8(v)
aN= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(aN)+4)=j
n=v
o=v
goto g
}
func Fn24619(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,e,g,s,t,o,u,F,G,v,l,H,I,j,J,p int32
var q,w,x,k,r,K,y,L,N,O,P,Q,R,S,z,T int32
var c,U,n,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,A int32
var ah,ai,aj,f,ak,B,al,h,am,an,ao,ap,aq,i,ar,C int32
var as,at,au,D,b,av,d int32
E=m.G0
e=E-32
m.G0=e
g= *_i32(a,uint32(l0)+8)
if l1==0{goto c
}
s=g+104
t= *_i32(a,uint32(l1)+4)
o=0
u= *_i32(a,uint32(s))
if u==o{j=o
goto g
}
F= *_i32(a,uint32(s)+8)
G=base.I32_rem_u_s(t,F)
v=u+G<<2
j:l= *_i32(a,uint32(v))
if l==0{j=o
goto g
}
H= *_i32(a,uint32(l)+8)
if t!=H{v=l
goto j
}
I= *_i32(a,uint32(l)+4)
j=I
g:if j==0{goto c
}
J= *_i32(a,uint32(j)+140)
if J<=0{goto c
}
p= *_i32(a,uint32(l1)+1040)
if p!=0{goto k
}
q=16
l:w= *_i32(a,uint32(l1)+2156)
if w!=0{goto m
}
x=16
n:if q==x{goto c
}
k=e+20
r=0
*_u16(a,uint32(k)+9)=uint16(r)
*_i32(a,uint32(k)+4)=q
*_i32(a,uint32(k))=r
*_u8(a,uint32(k)+11)=uint8(r)
*_u8(a,uint32(k)+8)=uint8(int32(0))
*_i32(a,uint32(l1)+2156)=p
K=int32(*_u8(a,uint32(l1)+1075))
if K&64==0{goto c
}
y= *_i32(a,uint32(l1)+2064)
if y!=0{goto o
}
p:N= *_i32(a,uint32(l0))
O= *_i32(a,uint32(N)+8)
if O<=0{goto c
}
P= *_i32(a,uint32(j)+140)
*_i32(a,uint32(e)+16)=P
Fn24491(m,l1,l0,9167097,e+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto f
}
c:R=int32(*_u8(a,uint32(g)+144))
S=R&191
*_u8(a,uint32(g)+144)=uint8(S)
q:z=0
T=int32(*_u8(a,uint32(g)+144))
if T&64!=0{h=z
goto h
}
c= *_i32(a,uint32(g))
U=int32(*_u8(a,uint32(c)+1624))
if U&2!=0{f=0
goto e
}
n=1
V= *_i32(a,uint32(c)+328)
if V!=0{f=n
goto e
}
W= *_i32(a,uint32(c)+32)
if W!=0{f=n
goto e
}
X= *_i32(a,uint32(c)+44)
if X!=0{f=n
goto e
}
Y=Fn25468(m,c+72)
a=m.M
if Y==0{goto d
}
Z=Fn25468(m,c+104)
a=m.M
if Z==0{goto d
}
aa=Fn25468(m,c+136)
a=m.M
if aa==0{goto d
}
ab=Fn25468(m,c+168)
a=m.M
if ab==0{goto d
}
ac=Fn25468(m,c+200)
a=m.M
if ac==0{goto d
}
ad=Fn25468(m,c+232)
a=m.M
if ad==0{goto d
}
ae=Fn25468(m,c+264)
a=m.M
if ae==0{goto d
}
af=Fn25468(m,c+296)
a=m.M
if af!=0{goto r
}
d:ag= *_i32(a,uint32(c)+1516)
if 0<ag{f=n
goto e
}
r:A=0
ah= *_i32(a,uint32(c)+56)
if ah==A{f=A
goto e
}
ai= *_i32(a,uint32(c)+1548)
aj= *_i32(a,uint32(c)+1432)
f=base.B2i32(uint32(aj)<uint32(ai))
e:if f==0{h=z
goto h
}
ak= *_i32(a,uint32(g))
B=Fn25499(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto f
}
if B==0{goto q
}
h=B
h:if h< -900{goto s
}
am=int32(*_u8(a,uint32(l0)+17))
if am&1!=0{goto i
}
an= *_i32(a,uint32(l0)+12)
ao=int32(*_u8(a,uint32(an)+440))
if ao&1!=0{goto i
}
d=0
b:m.G0=e+32
return d
k:q=p
goto l
m:x=w
goto n
o:L= *_i32(a,uint32(y)+4)
if L<=0{goto c
}
goto p
f:return 0
t:i=55
ar=int32(*_u8(a,uint32(l1)+1075))
if ar&64==0{d=i
goto b
}
C= *_i32(a,uint32(l1)+2064)
if C!=0{goto u
}
if l0==0{d=i
goto b
}
v:at= *_i32(a,uint32(l0))
au= *_i32(a,uint32(at)+8)
if au<=0{d=i
goto b
}
switch h+905{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
case 4:goto A
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto B
case 368:goto C
case 369:goto D
case 370:goto E
case 371:goto F
case 372:goto G
case 373:goto H
case 374:goto I
case 375:goto J
case 376:goto K
case 377:goto L
case 378:goto M
case 379:goto N
case 380:goto O
case 381:goto P
case 382:goto Q
case 383:goto R
case 384:goto S
case 386:goto T
case 387:goto U
case 388:goto V
case 389:goto W
case 390:goto X
case 391:goto Y
case 392:goto Z
case 393:goto aa
case 394:goto ab
case 395:goto ac
case 396:goto ad
case 397:goto ae
case 398:goto af
case 399:goto ag
case 400:goto ah
case 401:goto ai
case 402:goto aj
case 403:goto ak
case 404:goto al
default:}
if h==0{D=8546698
goto am
}
B:D=8984268
am:b=D
a: *_i32(a,uint32(e)+4)=h
*_i32(a,uint32(e))=b
Fn24491(m,l1,l0,9095533,e)
a=m.M
av=m.ExcPending
if av!=0{goto f
}
d=i
goto b
s:if l1!=0{goto t
}
d=55
goto b
i:ap=Fn24643(m,l0,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto f
}
d=ap
goto b
u:if l0==0{d=i
goto b
}
as= *_i32(a,uint32(C)+4)
if 0<as{goto v
}
d=i
goto b
w:b=8933204
goto a
C:b=8595096
goto a
x:b=9049275
goto a
y:b=8849130
goto a
z:b=9060292
goto a
A:b=8402354
goto a
D:b=8932834
goto a
E:b=8799831
goto a
F:b=8647445
goto a
G:b=9045665
goto a
H:b=8941492
goto a
I:b=9026714
goto a
J:b=8846342
goto a
K:b=8782736
goto a
L:b=8671278
goto a
M:b=9215392
goto a
N:b=8735527
goto a
O:b=8720935
goto a
P:b=8646998
goto a
Q:b=8646745
goto a
R:b=9018200
goto a
S:b=8647198
goto a
T:b=8892496
goto a
U:b=8809508
goto a
V:b=8484807
goto a
W:b=9024240
goto a
X:b=9049827
goto a
Y:b=8892233
goto a
Z:b=9018330
goto a
aa:b=8782116
goto a
ab:b=8846373
goto a
ac:b=9018546
goto a
ad:b=8954436
goto a
ae:b=9049804
goto a
af:b=9285035
goto a
ag:b=8541680
goto a
ah:b=8647063
goto a
ai:b=8809529
goto a
aj:b=8742246
goto a
ak:b=8994827
goto a
al:b=8487519
goto a
}
func Fn25619(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var b,c,at,o,P,bJ,au,Q,av,R,p,aw,ax,q,ay,r int32
var S,bK,az,aA,aB,aC,aD,aE,bL,f,bM,bN,aF,s,T,bO int32
var aG,U,aH,V,t,aI,aJ,u,aK,v,W,bP,aL,aM,aN,aO int32
var aP,aQ,bQ,g,bR,bS,aR,w,X,bT,aS,Y,aT,Z,x,aU int32
var aV,y,aW,z,aa,bU,aX,aY,aZ,a0,a1,a2,bV,h,bW,bX int32
var a3,A,ab,bY,a4,ac,a5,ad,B,a6,a7,C,a8,D,ae,bZ int32
var a9,ba,bb,bc,bd,be,b0,i,b1,b2,bf,E,af,b3,bg,ag int32
var bh,ah,F,bi,bj,G,bk,H,ai,b4,bl,bm,bn,bo,bp,bq int32
var b5,j,b6,b7,br,I,aj,b8,bs,ak,bt,al,J,bu,bv,K int32
var bw,L,am,b9,bx,by,bz,bA,bB,bC,ca,k,cb,cc,bD,l int32
var an,cd,bE,ao,bF,ap,aq,bG,bH,ar,ce,as,e,cf,cg,ch int32
var ci,cj,ck,cl,cm,cn,co,N,O,cp,cq,n,bI,cr,cs,ct int32
var cu,d int32
_,_,_,_,_,_,_=bM,bR,bW,b1,b6,cb,cf
b=m.G0
c=b+ -64
m.G0=c
*_i32(a,uint32(c)+4)=0
at=b+ -4
o= -1
P= *_i32(a,uint32(l1)+8)
bJ= *_i32(a,uint32(l1))
au=P+bJ
Q= *_i32(a,uint32(l1)+4)
av=au-Q
if uint32(av)<4{f=o
goto d
}
if uint32(P)<uint32(av){f=o
goto d
}
R= *_i32(a,uint32(Q))
p=Q+4
*_i32(a,uint32(l1)+4)=p
aw=au-p
if uint32(P)<uint32(aw){f=o
goto d
}
ax=8
q=int32(uint32((R^base.I32_rotr(R,int32(16)))&-16711936)>>(uint(ax)%32))^base.I32_rotr(R,ax)
if uint32(aw)<uint32(q){f=o
goto d
}
ay=0
if q!=0{goto l
}
aC=p
m:aD=aC
aE=0
n: *_i32(a,uint32(b+-32))=aD
bL= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=bL+q
if at==0{f=ay
goto d
}
*_i32(a,uint32(at))=aE
f=ay
d:if f!=0{goto o
}
aF=b+ -8
s= -1
T= *_i32(a,uint32(l1)+8)
bO= *_i32(a,uint32(l1))
aG=T+bO
U= *_i32(a,uint32(l1)+4)
aH=aG-U
if uint32(aH)<4{g=s
goto e
}
if uint32(T)<uint32(aH){g=s
goto e
}
V= *_i32(a,uint32(U))
t=U+4
*_i32(a,uint32(l1)+4)=t
aI=aG-t
if uint32(T)<uint32(aI){g=s
goto e
}
aJ=8
u=int32(uint32((V^base.I32_rotr(V,int32(16)))&-16711936)>>(uint(aJ)%32))^base.I32_rotr(V,aJ)
if uint32(aI)<uint32(u){g=s
goto e
}
aK=0
if u!=0{goto p
}
aO=t
q:aP=aO
aQ=0
r: *_i32(a,uint32(b+-36))=aP
bQ= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=bQ+u
if aF==0{g=aK
goto e
}
*_i32(a,uint32(aF))=aQ
g=aK
e:if g!=0{goto s
}
aR=b+ -12
w= -1
X= *_i32(a,uint32(l1)+8)
bT= *_i32(a,uint32(l1))
aS=X+bT
Y= *_i32(a,uint32(l1)+4)
aT=aS-Y
if uint32(aT)<4{h=w
goto f
}
if uint32(X)<uint32(aT){h=w
goto f
}
Z= *_i32(a,uint32(Y))
x=Y+4
*_i32(a,uint32(l1)+4)=x
aU=aS-x
if uint32(X)<uint32(aU){h=w
goto f
}
aV=8
y=int32(uint32((Z^base.I32_rotr(Z,int32(16)))&-16711936)>>(uint(aV)%32))^base.I32_rotr(Z,aV)
if uint32(aU)<uint32(y){h=w
goto f
}
aW=0
if y!=0{goto t
}
a0=x
u:a1=a0
a2=0
v: *_i32(a,uint32(b+-40))=a1
bV= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=bV+y
if aR==0{h=aW
goto f
}
*_i32(a,uint32(aR))=a2
h=aW
f:if h!=0{goto w
}
a3=b+ -24
A= -1
ab= *_i32(a,uint32(l1)+8)
bY= *_i32(a,uint32(l1))
a4=ab+bY
ac= *_i32(a,uint32(l1)+4)
a5=a4-ac
if uint32(a5)<4{i=A
goto g
}
if uint32(ab)<uint32(a5){i=A
goto g
}
ad= *_i32(a,uint32(ac))
B=ac+4
*_i32(a,uint32(l1)+4)=B
a6=a4-B
if uint32(ab)<uint32(a6){i=A
goto g
}
a7=8
C=int32(uint32((ad^base.I32_rotr(ad,int32(16)))&-16711936)>>(uint(a7)%32))^base.I32_rotr(ad,a7)
if uint32(a6)<uint32(C){i=A
goto g
}
a8=0
if C!=0{goto x
}
bc=B
y:bd=bc
be=0
z: *_i32(a,uint32(b+-52))=bd
b0= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=b0+C
if a3==0{i=a8
goto g
}
*_i32(a,uint32(a3))=be
i=a8
g:if i!=0{goto A
}
bf=b+ -16
E= -1
af= *_i32(a,uint32(l1)+8)
b3= *_i32(a,uint32(l1))
bg=af+b3
ag= *_i32(a,uint32(l1)+4)
bh=bg-ag
if uint32(bh)<4{j=E
goto h
}
if uint32(af)<uint32(bh){j=E
goto h
}
ah= *_i32(a,uint32(ag))
F=ag+4
*_i32(a,uint32(l1)+4)=F
bi=bg-F
if uint32(af)<uint32(bi){j=E
goto h
}
bj=8
G=int32(uint32((ah^base.I32_rotr(ah,int32(16)))&-16711936)>>(uint(bj)%32))^base.I32_rotr(ah,bj)
if uint32(bi)<uint32(G){j=E
goto h
}
bk=0
if G!=0{goto B
}
bo=F
C:bp=bo
bq=0
D: *_i32(a,uint32(b+-44))=bp
b5= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=b5+G
if bf==0{j=bk
goto h
}
*_i32(a,uint32(bf))=bq
j=bk
h:if j!=0{goto E
}
br=b+ -20
I= -1
aj= *_i32(a,uint32(l1)+8)
b8= *_i32(a,uint32(l1))
bs=aj+b8
ak= *_i32(a,uint32(l1)+4)
bt=bs-ak
if uint32(bt)<4{k=I
goto i
}
if uint32(aj)<uint32(bt){k=I
goto i
}
al= *_i32(a,uint32(ak))
J=ak+4
*_i32(a,uint32(l1)+4)=J
bu=bs-J
if uint32(aj)<uint32(bu){k=I
goto i
}
bv=8
K=int32(uint32((al^base.I32_rotr(al,int32(16)))&-16711936)>>(uint(bv)%32))^base.I32_rotr(al,bv)
if uint32(bu)<uint32(K){k=I
goto i
}
bw=0
if K!=0{goto F
}
bA=J
G:bB=bA
bC=0
H: *_i32(a,uint32(b+-48))=bB
ca= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=ca+K
if br==0{k=bw
goto i
}
*_i32(a,uint32(br))=bC
k=bw
i:if k!=0{goto I
}
bD=b+ -28
l= -1
if l1==0{e=l
goto c
}
an= *_i32(a,uint32(l1)+8)
cd= *_i32(a,uint32(l1))
bE=an+cd
ao= *_i32(a,uint32(l1)+4)
bF=bE-ao
if uint32(bF)<4{e=l
goto c
}
if uint32(an)<uint32(bF){e=l
goto c
}
ap= *_i32(a,uint32(ao))
aq=ao+4
*_i32(a,uint32(l1)+4)=aq
bG=bE-aq
if uint32(an)<uint32(bG){e=l
goto c
}
bH=8
ar=int32(uint32((ap^base.I32_rotr(ap,int32(16)))&-16711936)>>(uint(bH)%32))^base.I32_rotr(ap,bH)
if uint32(bG)<uint32(ar){e=l
goto c
}
*_i32(a,uint32(b+-56))=aq
ce= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=ce+ar
as=0
if bD==as{e=as
goto c
}
*_i32(a,uint32(bD))=ar
e=as
c:if e!=0{goto J
}
ch= *_i32(a,uint32(c)+28)
ci= *_i32(a,uint32(c)+56)
cj= *_i32(a,uint32(c)+32)
ck= *_i32(a,uint32(c)+60)
cl= *_i32(a,uint32(c)+24)
cm= *_i32(a,uint32(c)+52)
cn=Fn25611(m,b+-60,ch,ci,cj,ck,cl,cm)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
N= *_i32(a,uint32(c)+4)
if cn==0{goto K
}
if N!=0{goto L
}
k:ct=Fn25714(m,l0,-6,9145038)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
d=ct
b:m.G0=c- -64
return d
l:r=p
S=q
M:bK=int32(*_u8(a,uint32(r)))
if bK!=0{aD=r
aE=S
goto n
}
az=1
aA=r+az
aB=S-az
if aB!=0{r=aA
S=aB
goto M
}
aC=aA
goto m
o:bM=Fn25714(m,l0,-14,8768914)
a=m.M
bN=m.ExcPending
if bN==0{d= -1
goto b
}
a:return 0
p:v=t
W=u
N:bP=int32(*_u8(a,uint32(v)))
if bP!=0{aP=v
aQ=W
goto r
}
aL=1
aM=v+aL
aN=W-aL
if aN!=0{v=aM
W=aN
goto N
}
aO=aM
goto q
s:bR=Fn25714(m,l0,-14,8996490)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
d= -1
goto b
t:z=x
aa=y
O:bU=int32(*_u8(a,uint32(z)))
if bU!=0{a1=z
a2=aa
goto v
}
aX=1
aY=z+aX
aZ=aa-aX
if aZ!=0{z=aY
aa=aZ
goto O
}
a0=aY
goto u
w:bW=Fn25714(m,l0,-14,9106481)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
d= -1
goto b
x:D=B
ae=C
P:bZ=int32(*_u8(a,uint32(D)))
if bZ!=0{bd=D
be=ae
goto z
}
a9=1
ba=D+a9
bb=ae-a9
if bb!=0{D=ba
ae=bb
goto P
}
bc=ba
goto y
A:b1=Fn25714(m,l0,-14,8867263)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
d= -1
goto b
B:H=F
ai=G
Q:b4=int32(*_u8(a,uint32(H)))
if b4!=0{bp=H
bq=ai
goto D
}
bl=1
bm=H+bl
bn=ai-bl
if bn!=0{H=bm
ai=bn
goto Q
}
bo=bm
goto C
E:b6=Fn25714(m,l0,-14,8696503)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
d= -1
goto b
F:L=J
am=K
R:b9=int32(*_u8(a,uint32(L)))
if b9!=0{bB=L
bC=am
goto H
}
bx=1
by=L+bx
bz=am-bx
if bz!=0{L=by
am=bz
goto R
}
bA=by
goto G
I:cb=Fn25714(m,l0,-14,8686636)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
d= -1
goto b
J:cf=Fn25714(m,l0,-14,8489423)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
d= -1
goto b
K:O=0
if l2==O{n=O
goto j
}
if l4==0{n=O
goto j
}
if N==0{n=O
goto j
}
cp=Fn25631(m,l0,l2,l3,l4,l5,N)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
n=cp
j:bI= *_i32(a,uint32(c)+4)
if l6!=0{goto S
}
Fn18570(m,bI)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
d=n
goto b
S: *_i32(a,uint32(l6))=bI
d=n
goto b
L:Fn18570(m,N)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto k
goto k
}
func Fn25884(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,w,c,x,y,g,h,z,i,A,B,C,j,k,D int32
var E,F,G,H,l,n,I,o,J,K,L,p,f,N,q,O int32
var r,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae,s,t,af,u,ag,ah,v,ai,aj,ak,al,am,d int32
_,_,_,_,_=E,Q,U,Y,ab
b=l2
e=0
w=m.G0
c=w-256
m.G0=c
x=int32(*_u8(a,uint32(l0)+439))
switch x{case 0:goto e
default:case 2:goto f
case 3:goto g
}
ab=Fn25846(m,l0,b,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn25816(m,l0,8799121)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=e
b:m.G0=c+256
return d
c:v=0
ai=Fn25846(m,l0,v,v)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto h
}
al=int32(*_u16(a,uint32(l0)+432))
Fn25891(m,l0,l1,c,al,l0+584)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d=3
goto b
i:Fn25836(m,l0,c,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if b==0{goto d
}
s= *_i32(a,uint32(l0)+220)
t=768
af=int32(*_u8(a,uint32(l0)+391))
if af&32!=0{goto j
}
u=base.B2i32(s&2048==0)
k:if u==0{goto d
}
ag= *_i32(a,uint32(l0)+416)
ah=Fn14991(m,ag,c,b)
a=m.M
*_i32(a,uint32(l0)+416)=ah
d: *_u16(a,uint32(l0)+432)=uint16(b)
goto c
g:T=int32(*_u8(a,uint32(l0)+216))
if T&2==0{goto l
}
if uint32(b)<=256{goto m
}
n:Y=Fn25846(m,l0,b,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn25816(m,l0,9018971)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d=e
goto b
f:if b==6{goto o
}
Q=Fn25846(m,l0,b,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn25816(m,l0,9018971)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=e
goto b
e:if b==2{goto p
}
E=Fn25846(m,l0,b,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn25816(m,l0,9018971)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=e
goto b
p:Fn25836(m,l0,c,2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g= *_i32(a,uint32(l0)+220)
h=768
z=int32(*_u8(a,uint32(l0)+391))
if z&32!=0{goto q
}
i=base.B2i32(g&2048==0)
r:if i==0{goto s
}
A= *_i32(a,uint32(l0)+416)
B=Fn14991(m,A,c,2)
a=m.M
*_i32(a,uint32(l0)+416)=B
s:C=1
*_u16(a,uint32(l0)+432)=uint16(C)
j=int32(*_u16(a,uint32(c)))
k=8
D=j<<(uint(k)%32)|int32(uint32(j)>>(uint(k)%32))
*_u16(a,uint32(l0)+592)=uint16(D)
goto c
a:return 0
q:i=base.B2i32(g&h!=h)
goto r
o:Fn25836(m,l0,c,6)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l= *_i32(a,uint32(l0)+220)
n=768
I=int32(*_u8(a,uint32(l0)+391))
if I&32!=0{goto t
}
o=base.B2i32(l&2048==0)
u:if o==0{goto v
}
J= *_i32(a,uint32(l0)+416)
K=Fn14991(m,J,c,6)
a=m.M
*_i32(a,uint32(l0)+416)=K
v:L=1
*_u16(a,uint32(l0)+432)=uint16(L)
p=int32(*_u16(a,uint32(c)))
f=8
N=p<<(uint(f)%32)|int32(uint32(p)>>(uint(f)%32))
*_u16(a,uint32(l0)+586)=uint16(N)
q=int32(*_u16(a,uint32(c)+2))
O=q<<(uint(f)%32)|int32(uint32(q)>>(uint(f)%32))
*_u16(a,uint32(l0)+588)=uint16(O)
r=int32(*_u16(a,uint32(c)+4))
P=r<<(uint(f)%32)|int32(uint32(r)>>(uint(f)%32))
*_u16(a,uint32(l0)+590)=uint16(P)
goto c
t:o=base.B2i32(l&n!=n)
goto u
l:U=Fn25846(m,l0,b,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn25816(m,l0,8995446)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=e
goto b
m:X=int32(*_u16(a,uint32(l0)+424))
if uint32(b-1)<uint32(X){goto i
}
goto n
j:u=base.B2i32(s&t!=t)
goto k
h:ak=0
*_u16(a,uint32(l0)+432)=uint16(ak)
d=e
goto b
}
func Fn26090(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Y,aU,c,Z,aV,A,B,C,D,h,aa,E,aW,F,b,ab int32
var G,d,H,i,ac,I,ad,ae,p,q,af,ag,aX,ah,ai,J int32
var e,K,j,aj,L,ak,al,r,s,am,an,aY,N,ao,ap,aZ int32
var aq,a0,a1,ar,a2,a3,t,as,O,f,P,k,at,Q,au,av int32
var u,v,aw,ax,a4,ay,az,R,g,S,l,aA,T,aB,aC,w int32
var x,aD,aE,a5,aF,aG,aH,a6,a7,y,U,aI,aJ,aK,a8,a9 int32
var n,aL,ba,o,aM,aN,bb,aO,V,W,bc,aP,aQ,bd,z,be int32
var bf,bg,aR,bh,bi,aS,aT,bj,X int32
Y=0
aU=m.G0
c=aU-16
m.G0=c
Z= *_i32(a,uint32(l0))
aV= *_i32(a,uint32(Z)+8)
if aV==Y{goto k
}
if l1!=0{goto l
}
A=9362088
m:if l1!=0{goto n
}
B=9361119
o:if l1!=0{goto p
}
C=9362106
q:if l1!=0{goto r
}
D=9362102
s:h=Z
aa=Y
E=4
t:aW= *_i32(a,uint32(h))
F=aW+E
b= *_i32(a,uint32(F-4))
ab=int32(*_u8(a,uint32(b)))
if ab==0{goto u
}
G=b+1
d=D
H=5
i=ab
v:ac=int32(*_u8(a,uint32(d)))
if i!=ac{p=d
q=i
goto a
}
if ac==0{p=d
q=i
goto a
}
if H==0{p=d
q=i
goto a
}
I=1
ad=d+I
ae=int32(*_u8(a,uint32(G)))
if ae!=0{G=G+I
d=ad
H=H-I
i=ae
goto v
}
p=ad
q=0
a:af=p
ag=q
w:aX=int32(*_u8(a,uint32(af)))
if ag-aX==0{o=h
goto b
}
ah=int32(*_u8(a,uint32(b)))
if ah==0{goto x
}
ai=1
J=b+ai
e=C
K=ai
j=ah
y:aj=int32(*_u8(a,uint32(e)))
if j!=aj{r=e
s=j
goto c
}
if aj==0{r=e
s=j
goto c
}
if K==0{r=e
s=j
goto c
}
L=1
ak=e+L
al=int32(*_u8(a,uint32(J)))
if al!=0{J=J+L
e=ak
K=K-L
j=al
goto y
}
r=ak
s=0
c:am=r
an=s
z:aY=int32(*_u8(a,uint32(am)))
if an-aY==0{o=h
goto b
}
N=8963851
ao=0
ap=1
aZ=Fn37990(m,b,N)
a=m.M
if aZ==ao{t=ap
goto d
}
if l1!=0{goto A
}
aq=9361119
B:a0=Fn38000(m,b,aq,6)
a=m.M
if a0==0{goto C
}
D:if l1!=0{goto E
}
ar=9362088
F:a2=Fn38000(m,b,ao+ar,2)
a=m.M
if a2!=0{t=0
goto d
}
a3=Fn37990(m,b+2,N)
a=m.M
t=base.B2i32(a3==0)
d:if t!=0{o=h
goto b
}
as=int32(*_u8(a,uint32(b)))
if as==0{goto G
}
O=b+1
f=B
P=5
k=as
H:at=int32(*_u8(a,uint32(f)))
if k!=at{u=f
v=k
goto e
}
if at==0{u=f
v=k
goto e
}
if P==0{u=f
v=k
goto e
}
Q=1
au=f+Q
av=int32(*_u8(a,uint32(O)))
if av!=0{O=O+Q
f=au
P=P-Q
k=av
goto H
}
u=au
v=0
e:aw=u
ax=v
I:a4=int32(*_u8(a,uint32(aw)))
if ax-a4!=0{goto J
}
aG=6
K:aH=aG+b
a6= *_i32(a,uint32(F))
a7= *_i32(a,uint32(l0)+4)
y=a7+44
if y==0{aL=8
goto L
}
U=1
aI= *_i32(a,uint32(y)+4)
if aI==0{n=U
goto f
}
aJ= *_i32(a,uint32(y)+24)
if aJ==0{n=U
goto f
}
aK= *_i32(a,uint32(aI)+72)
if aK==0{n=U
goto f
}
a8=m.T0[aK].(func(*base.Module,int32,int32,int32)int32)(m,aJ,aH,a6)
a=m.M
a9=m.ExcPending
if a9!=0{goto h
}
n=a8
f: *_i32(a,uint32(y)+8)=n
aL=n
L:if aL!=0{goto M
}
ba= *_i32(a,uint32(l0))
o=ba
b:aM=1
aN=aa+aM
bb= *_i32(a,uint32(o)+8)
if uint32(aN)<uint32(bb){h=o
aa=aN
E=E+8
goto t
}
X=aM
i:m.G0=c+16
return X
k:X=1
goto i
l:A=9362106
goto m
n:B=9362102
goto o
p:C=9362088
goto q
r:D=9361119
goto s
M:aO= *_i32(a,uint32(l0)+4)
V=aO+44
W=0
if V==W{z=W
goto j
}
bc= *_i32(a,uint32(V)+8)
if bc==0{z=W
goto j
}
aP= *_i32(a,uint32(V)+24)
if aP!=0{goto N
}
aQ=aO+56
O:bd= *_i32(a,uint32(aQ))
z=bd
j:be= *_i32(a,uint32(F))
bf= *_i32(a,uint32(l0)+8)
bg= *_i32(a,uint32(l0)+4)
aR=bg+44
if aR==0{goto P
}
bh= *_i32(a,uint32(aR)+8)
bi=Fn26091(m,bh)
a=m.M
aS=bi
Q:if z!=0{goto R
}
aT=8797191
S: *_i32(a,uint32(c)+12)=aT
*_i32(a,uint32(c)+8)=aS
*_i32(a,uint32(c)+4)=be
*_i32(a,uint32(c))=aH
Fn25952(m,bf,8623195,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto h
}
X=0
goto i
u:af=D
ag=0
goto w
x:am=C
an=0
goto z
A:aq=9362102
goto B
C:a1=Fn37990(m,b+6,N)
a=m.M
if a1==0{t=ap
goto d
}
goto D
E:ar=9362106
goto F
G:aw=B
ax=0
goto I
J:ay=int32(*_u8(a,uint32(b)))
if ay==0{goto T
}
az=1
R=b+az
g=A
S=az
l=ay
U:aA=int32(*_u8(a,uint32(g)))
if l!=aA{w=g
x=l
goto g
}
if aA==0{w=g
x=l
goto g
}
if S==0{w=g
x=l
goto g
}
T=1
aB=g+T
aC=int32(*_u8(a,uint32(R)))
if aC!=0{R=R+T
g=aB
S=S-T
l=aC
goto U
}
w=aB
x=0
g:aD=w
aE=x
V:a5=int32(*_u8(a,uint32(aD)))
if aE-a5!=0{goto W
}
aF=2
X:aG=aF
goto K
T:aD=A
aE=0
goto V
W:aF=0
goto X
h:return 0
N:aQ=aP
goto O
P:aS=8659884
goto Q
R:aT=z
goto S
}
func Fn27001(m*base.Module,l0 int32){a:=m.M
var o,z,ae,af,ag,b,ah,p,j,c,q,f,r,d,s,ai int32
var A,e,g,B,t,k,u,C,v,D,E,aj,l,w,ak,F int32
var G,al,H,I,am,J,K,an,L,N,O,x,P,Q,ao,n int32
var h,ap,R,S,aq,T,y,ar,U,V,as,W,X,at,Y,Z int32
var au,aa,ab,i,ac,ad int32
o=0
*_i32(a,uint32(l0)+20)=o
*_i64(a,uint32(l0)+28)= -1
z= *_i32(a,uint32(l0)+uint32(_consts[126]))
ae= *_i32(a,uint32(z)+40)
if ae==o{goto a
}
af=int32(*_u8(a,uint32(l0)))
if af&253==0{goto a
}
ag=int32(*_u8(a,uint32(l0)+1))
if ag==0{goto a
}
b=z+40
ah= *_i32(a,uint32(l0)+4)
p= -1
j=p
c=p
q=o
f=p
r=2147483647
d:d=q
i:if d==7{goto j
}
O=1
x=d+O
P=0
if 7<uint32((x-O)&255){n=P
goto e
}
Q= *_i32(a,uint32(l0+x<<2+216))
if Q== -1{n=P
goto e
}
ao= *_i32(a,uint32(l0+Q<<2+396))
n=ao
e:if n==0{goto b
}
h= *_i32(a,uint32(n)+4)
ap= *_i32(a,uint32(b))
if ap==0{goto k
}
R=h-ah
S=1
aq= *_i32(a,uint32(b)+4)
T=S<<(uint(aq)%32)
y=R&(T-S)-T&R
l:if y<0{goto m
}
if y==0{goto b
}
if r!=2147483647{goto n
}
o:j=d
q=x
r=h
goto d
a:return
p: *_i32(a,uint32(l0)+20)=1
if i<c{goto q
}
ac=i
r: *_i32(a,uint32(l0)+32)=ac
if c<i{goto s
}
ad=i
t: *_i32(a,uint32(l0)+28)=ad
goto a
f:goto p
j:s= -1
ai=base.B2i32(c==s)
if base.B2i32(ai==0)&base.B2i32(j!=s)!=0{i=j
goto f
}
if c==s{goto a
}
if j!= -1{goto a
}
A= -1
g=0
t=A
u=A
e=g
B=t
k=u
g:if e==7{goto u
}
C=1
v=e+C
D=0
if 7<uint32((v-C)&255){l=D
goto h
}
E= *_i32(a,uint32(l0+v<<2+216))
if E== -1{l=D
goto h
}
aj= *_i32(a,uint32(l0+E<<2+396))
l=aj
h:if l==0{goto c
}
if f== -1{goto c
}
w= *_i32(a,uint32(l)+4)
ak= *_i32(a,uint32(b))
if ak==0{goto v
}
F=w-f
G=1
al= *_i32(a,uint32(b)+4)
H=G<<(uint(al)%32)
I=F&(H-G)-H&F
w:if 0<=I{goto c
}
if k!= -1{goto x
}
y:g=v
t=e
u=w
e=g
B=t
k=u
goto g
u:if k== -1{goto a
}
i=B
goto f
c:g=e+1
e=g
goto g
v:I=0
goto w
x:am= *_i32(a,uint32(b))
if am==0{goto z
}
J=w-k
K=1
an= *_i32(a,uint32(b)+4)
L=K<<(uint(an)%32)
N=J&(L-K)-L&J
A:if N<=0{goto c
}
goto y
z:N=0
goto A
b:d=d+1
goto i
k:y=0
goto l
m:if f!= -1{goto B
}
C:c=d
q=d+1
f=h
goto d
B:ar= *_i32(a,uint32(b))
if ar==0{goto D
}
U=h-f
V=1
as= *_i32(a,uint32(b)+4)
W=V<<(uint(as)%32)
X=U&(W-V)-W&U
E:if X<=0{goto b
}
goto C
D:X=0
goto E
n:at= *_i32(a,uint32(b))
if at==0{goto F
}
Y=h-r
Z=1
au= *_i32(a,uint32(b)+4)
aa=Z<<(uint(au)%32)
ab=Y&(aa-Z)-aa&Y
G:if 0<=ab{goto b
}
goto o
F:ab=0
goto G
q:ac=c
goto r
s:ad=c
goto t
}
func Fn28547(m*base.Module,l0 int32)int32{a:=m.M
var D,r,c,i,b,E,F,G,j,k,s,t,u,l,d,e int32
var f,n,o,H,g,p,q,I,v,J,K,L,w,x,y,z int32
var A,B int32
var C,h,N,O,P,Q,R,S float64
_=F
D= *_i32(a,uint32(l0)+36)
r= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+32)
i=c*c<<3
b=Fn26111(m,8,i)
a=m.M
if b==0{goto a
}
C=base.F64_convert_i32_s(D)
if i!=0{goto b
}
c:h=base.F64_div(base.F64_add(C,C),base.F64_convert_i32_s(c))
j=0
if j<c{goto d
}
k=j
e:s=8
t=1
u=c-t
l=c<<3
d=j
e=b
f=t
n=b-s
o=b
f:if d==k{goto g
}
w=1
if d<=w{goto h
}
x=d
i:y=n+x<<3
Q= *_f64(a,uint32(y))
*_f64(a,uint32(y))=base.F64_sub(Q,h)
R= *_f64(a,uint32(e))
*_f64(a,uint32(e))=base.F64_add(base.F64_add(h,h),R)
if f<u{goto j
}
z=u
k:A=o+z<<3
S= *_f64(a,uint32(A))
*_f64(a,uint32(A))=base.F64_sub(S,h)
B=1
d=d+B
e=e+(l+s)
f=f+B
n=n+l
o=o+l
goto f
a:E= *(*int32)(unsafe.Add(a,_consts[127]))
F=Fn37951(m,9777267,29,1,E)
a=m.M
G=m.ExcPending
if G==0{return 0
}
l:return 0
b:base.MemoryCopy(m,b,r,i)
goto c
d:k=c
goto e
m:return J
g:N= *_f64(a,uint32(l0)+40)
H= *_i32(a,uint32(l0)+36)
g=b
p=0
q=k
n:if q!=0{goto o
}
*_i32(a,uint32(l0))=b
J=Fn28548(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto l
}
*_i32(a,uint32(l0))=r
if b!=0{goto p
}
q:goto m
o:O= *_f64(a,uint32(g))
*_f64(a,uint32(g))=base.F64_add(O,float64(0.0001220703125))
I= *_i32(a,uint32(l0)+4)
v=I+p
P= *_f64(a,uint32(v))
*_f64(a,uint32(v))=base.F64_add(base.F64_mul(base.F64_div(N,base.F64_convert_i32_s(H)),float64(0.0001220703125)),P)
g=g+(c<<3+8)
p=p+8
q=q-1
goto n
p:L= *_i32(a,uint32(b-4))
Fn38023(m,L)
a=m.M
goto q
h:x=w
goto i
j:z=f
goto k
}
func Fn29067(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,b,s,t,u,v,w,x,y,z,e,A,n,o,f,g int32
var h,p,B,C,D,E,F,G,H,c,I,J,K,i,q,j int32
var L,d,r,k,N,O,P,Q int32
l=l1
b= *_i32(a,uint32(l0)+uint32(_consts[128]))
s=int32(*_u8(a,uint32(l0)+uint32(_consts[129])))
if s!=1{goto a
}
t=int32(*_u8(a,uint32(b)+76))
if l!=t{goto a
}
u= *_i32(a,uint32(b)+96)
if u!=l2{goto a
}
v= *_i32(a,uint32(b)+100)
if v==l3{goto c
}
a: *_i32(a,uint32(b)+100)=l3
*_i32(a,uint32(b)+96)=l2
*_u8(a,uint32(b)+76)=uint8(l)
w= *_i32(a,uint32(l0)+uint32(_consts[130]))
Fn29673(m,l0,w)
a=m.M
x= *_i32(a,uint32(l0)+uint32(_consts[130]))
Fn29671(m,l0,x)
a=m.M
y= *_i32(a,uint32(l0)+uint32(_consts[131]))
if y==1{goto b
}
z=int32(*_u8(a,uint32(l0)+uint32(_consts[132])))
if z==1{goto b
}
e= *_i32(a,uint32(l0))
A= *_i32(a,uint32(l0)+uint32(_consts[133]))
if A<=0{goto f
}
n=1
o= *_i32(a,uint32(l0)+uint32(_consts[134]))
*_i32(a,uint32(e)+uint32(_consts[135]))=base.B2i32(n<o)
if o<2{i=n
goto d
}
f= *_i32(a,uint32(l0)+uint32(_consts[128]))
g=4
g:h=g+148
p=base.B2i32(h==448)
if h==448{i=p
goto d
}
B= *_i32(a,uint32(l0)+uint32(_consts[136]))
C= *_i32(a,uint32(l0)+uint32(_consts[137]))
D= *_i32(a,uint32(f)+96)
E= *_i32(a,uint32(f)+100)
F=int32(*_u8(a,uint32(f)+76))
G= *_i32(a,uint32(l0)+uint32(_consts[138]))
H= *_i32(a,uint32(l0)+uint32(_consts[139]))
c=0
I=int32(*_u8(a,uint32(l0)+uint32(_consts[140])))
J=Fn26183(m,g+(e+49304),B,C,D,E,F,G,H,c,c,c,I,c)
a=m.M
K=m.ExcPending
if K!=0{goto e
}
if J==0{g=h
goto g
}
i=p
d:q=i
h:if q!=0{goto b
}
return 2
c:return 0
b:j= *_i32(a,uint32(l0)+uint32(_consts[141]))
if j!=0{goto i
}
j:d=244140
k:if d!=244172{goto l
}
Fn29068(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto e
}
P=1
*_u8(a,uint32(l0)+uint32(_consts[129]))=uint8(P)
Q= *_i32(a,uint32(l0)+uint32(_consts[142]))
*_i32(a,uint32(l0)+uint32(_consts[143]))=Q
goto c
f: *_i32(a,uint32(e)+uint32(_consts[135]))=0
q=1
goto h
e:return 0
i: *_i32(a,uint32(l0)+uint32(_consts[141]))=0
L= *_i32(a,uint32(j))
*_i32(a,uint32(j))=L-1
goto j
l:r=l0+d
k= *_i32(a,uint32(r))
if k!=0{goto m
}
n:d=d+4
goto k
m: *_i32(a,uint32(r))=0
N= *_i32(a,uint32(k))
*_i32(a,uint32(k))=N-1
goto n
}
func Fn29161(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,N,O,P,Q,R,S,c,j,w,x,y,d,z,A,r float64
var B,s,e,C,k,T,b,t,l,D,E,F,f,G,H,u float64
var I,v,g,J,n,U,V,W,X,Y,Z,aa,ab,ac,ad,ae float64
var af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au float64
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ float64
var h,K,i,L int64
var o,p int32
q=float64(0)
N= *_f64(a,uint32(l1)+16)
O= *_f64(a,uint32(l0)+16)
*_f64(a,uint32(l0)+16)=base.F64_add(N,O)
P= *_f64(a,uint32(l1))
Q= *_f64(a,uint32(l0))
*_f64(a,uint32(l0))=base.F64_add(P,Q)
R= *_f64(a,uint32(l1)+8)
S= *_f64(a,uint32(l0)+8)
*_f64(a,uint32(l0)+8)=base.F64_add(R,S)
c= *_f64(a,uint32(l1)+16)
h=base.I64_reinterpret_f64(c)
if h<=4601133429810003967{goto i
}
if uint64(h)<=9218868437227405311{goto c
}
k=c
a:T= *_f64(a,uint32(l0)+224)
*_f64(a,uint32(l0)+224)=base.F64_add(k,T)
b= *_f64(a,uint32(l1)+32)
t=float64(0)
i=base.I64_reinterpret_f64(b)
if i<=4601133429810003967{goto j
}
if uint64(i)<=9218868437227405311{goto d
}
n=b
b:U= *_f64(a,uint32(l0)+232)
*_f64(a,uint32(l0)+232)=base.F64_add(n,U)
V= *_f64(a,uint32(l1)+24)
W= *_f64(a,uint32(l0)+24)
*_f64(a,uint32(l0)+24)=base.F64_add(V,W)
X= *_f64(a,uint32(l0)+32)
*_f64(a,uint32(l0)+32)=base.F64_add(b,X)
Y= *_f64(a,uint32(l1)+40)
Z= *_f64(a,uint32(l0)+40)
*_f64(a,uint32(l0)+40)=base.F64_add(Y,Z)
aa= *_f64(a,uint32(l1)+48)
ab= *_f64(a,uint32(l0)+48)
*_f64(a,uint32(l0)+48)=base.F64_add(aa,ab)
ac= *_f64(a,uint32(l1)+56)
ad= *_f64(a,uint32(l0)+56)
*_f64(a,uint32(l0)+56)=base.F64_add(ac,ad)
ae= *_f64(a,uint32(l1)+64)
af= *_f64(a,uint32(l0)+64)
*_f64(a,uint32(l0)+64)=base.F64_add(ae,af)
ag= *_f64(a,uint32(l1)+72)
ah= *_f64(a,uint32(l0)+72)
*_f64(a,uint32(l0)+72)=base.F64_add(ag,ah)
ai= *_f64(a,uint32(l1)+80)
aj= *_f64(a,uint32(l0)+80)
*_f64(a,uint32(l0)+80)=base.F64_add(ai,aj)
ak= *_f64(a,uint32(l1)+88)
al= *_f64(a,uint32(l0)+88)
*_f64(a,uint32(l0)+88)=base.F64_add(ak,al)
am= *_f64(a,uint32(l1)+96)
an= *_f64(a,uint32(l0)+96)
*_f64(a,uint32(l0)+96)=base.F64_add(am,an)
ao= *_f64(a,uint32(l1)+104)
ap= *_f64(a,uint32(l0)+104)
*_f64(a,uint32(l0)+104)=base.F64_add(ao,ap)
aq= *_f64(a,uint32(l1)+112)
ar= *_f64(a,uint32(l0)+112)
*_f64(a,uint32(l0)+112)=base.F64_add(aq,ar)
as= *_f64(a,uint32(l1)+120)
at= *_f64(a,uint32(l0)+120)
*_f64(a,uint32(l0)+120)=base.F64_add(as,at)
au= *_f64(a,uint32(l1)+128)
av= *_f64(a,uint32(l0)+128)
*_f64(a,uint32(l0)+128)=base.F64_add(au,av)
aw= *_f64(a,uint32(l1)+136)
ax= *_f64(a,uint32(l0)+136)
*_f64(a,uint32(l0)+136)=base.F64_add(aw,ax)
ay= *_f64(a,uint32(l1)+144)
az= *_f64(a,uint32(l0)+144)
*_f64(a,uint32(l0)+144)=base.F64_add(ay,az)
aA= *_f64(a,uint32(l1)+152)
aB= *_f64(a,uint32(l0)+152)
*_f64(a,uint32(l0)+152)=base.F64_add(aA,aB)
aC= *_f64(a,uint32(l1)+160)
aD= *_f64(a,uint32(l0)+160)
*_f64(a,uint32(l0)+160)=base.F64_add(aC,aD)
aE= *_f64(a,uint32(l1)+168)
aF= *_f64(a,uint32(l0)+168)
*_f64(a,uint32(l0)+168)=base.F64_add(aE,aF)
aG= *_f64(a,uint32(l1)+184)
aH= *_f64(a,uint32(l0)+184)
*_f64(a,uint32(l0)+184)=base.F64_add(aG,aH)
aI= *_f64(a,uint32(l1)+176)
aJ= *_f64(a,uint32(l0)+176)
*_f64(a,uint32(l0)+176)=base.F64_add(aI,aJ)
return
e:k=C
goto a
f:r=base.F64_div(d,base.F64_add(d,float64(2)))
B=base.F64_mul(d,base.F64_mul(d,float64(0.5)))
s=base.F64_mul(r,r)
e=base.F64_mul(s,s)
C=base.F64_add(base.F64_mul(z,float64(0.6931471803691238)),base.F64_add(d,base.F64_sub(base.F64_add(base.F64_mul(r,base.F64_add(B,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(s,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),A),B)))
goto e
c:j=base.F64_add(c,float64(1))
K=base.I64_reinterpret_f64(j)
o=base.I32_wrap_i64(int64(uint64(K)>>32))+614242
if uint32(o)<=1129316351{goto k
}
x=q
l:y=base.F64_convert_i32_s(int32(uint32(o)>>20)-1023)
d=base.F64_add(base.F64_reinterpret_i64(K&4294967295|base.I64_extend_i32_u(o&1048575+1072079006)<<32),float64(-1))
z=y
A=base.F64_add(base.F64_mul(y,float64(1.9082149292705877e-10)),x)
goto f
i:if 13830554455654793216<=uint64(h){goto m
}
if uint32(base.I32_wrap_i64(int64(uint64(h)>>31)))<2034237440{goto n
}
if 13822319959671308288<=uint64(h){goto c
}
d=c
z=q
A=q
goto f
m:if base.F64_eq(c,float64(-1))!=0{C=math.Float64frombits(uint64(0xfff0000000000000))
goto e
}
k=base.F64_div(base.F64_sub(c,c),float64(0))
goto a
n:k=c
goto a
k:if 1074790399<uint32(o){goto o
}
w=base.F64_sub(c,base.F64_add(j,float64(-1)))
p:x=base.F64_div(w,j)
goto l
o:w=base.F64_add(base.F64_sub(c,j),float64(1))
goto p
g:n=J
goto b
h:u=base.F64_div(f,base.F64_add(f,float64(2)))
I=base.F64_mul(f,base.F64_mul(f,float64(0.5)))
v=base.F64_mul(u,u)
g=base.F64_mul(v,v)
J=base.F64_add(base.F64_mul(G,float64(0.6931471803691238)),base.F64_add(f,base.F64_sub(base.F64_add(base.F64_mul(u,base.F64_add(I,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(v,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),H),I)))
goto g
d:l=base.F64_add(b,float64(1))
L=base.I64_reinterpret_f64(l)
p=base.I32_wrap_i64(int64(uint64(L)>>32))+614242
if uint32(p)<=1129316351{goto q
}
E=t
r:F=base.F64_convert_i32_s(int32(uint32(p)>>20)-1023)
f=base.F64_add(base.F64_reinterpret_i64(L&4294967295|base.I64_extend_i32_u(p&1048575+1072079006)<<32),float64(-1))
G=F
H=base.F64_add(base.F64_mul(F,float64(1.9082149292705877e-10)),E)
goto h
j:if 13830554455654793216<=uint64(i){goto s
}
if uint32(base.I32_wrap_i64(int64(uint64(i)>>31)))<2034237440{goto t
}
if 13822319959671308288<=uint64(i){goto d
}
f=b
G=t
H=t
goto h
s:if base.F64_eq(b,float64(-1))!=0{J=math.Float64frombits(uint64(0xfff0000000000000))
goto g
}
n=base.F64_div(base.F64_sub(b,b),float64(0))
goto b
t:n=b
goto b
q:if 1074790399<uint32(p){goto u
}
D=base.F64_sub(b,base.F64_add(l,float64(-1)))
v:E=base.F64_div(D,l)
goto r
u:D=base.F64_add(base.F64_sub(b,l),float64(1))
goto v
}
func Fn29234(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,t,f,H,I,u,v,b,g,J,K,L,w,x,y,N int32
var O,z,h,A,P,Q,R,e,B,i,C,D,j,k,l,S int32
var c,T,E,F,n,G,U,V,o,p,q,W,X,d,Y int32
var r int64
s=l1
t=0
*_u8(a,uint32(l2))=uint8(s)
f=(l0-4)&255
if uint32(f)<=11{H=int32(*_u8(a,uint32(f)+uint32(_consts[144])))
I=int32(*_u8(a,uint32(f)+uint32(_consts[145])))
u=I
v=H
}else{u=t
v=t
}
*_i32(a,uint32(l2)+8)=v
*_i32(a,uint32(l2)+4)=u
b=2
g=s<<(uint(b)%32)
J= *_i32(a,uint32(g)+uint32(_consts[146]))
*_i32(a,uint32(l2)+12)=J
r=0
*_i64(a,uint32(l2)+34)=r
*_i64(a,uint32(l2)+26)=r
*_i64(a,uint32(l2)+18)=r
K=int32(*_u8(a,uint32(l0)+uint32(_consts[147])))
L= *_i32(a,uint32(g)+uint32(_consts[148]))
w=L-b
x=25278320
y=int32(*_u8(a,uint32(K+(w<<(uint(b)%32)+x))))
*_u8(a,uint32(l2)+43)=uint8(y)
N=int32(*_u8(a,uint32(l0)+uint32(_consts[149])))
O= *_i32(a,uint32(g)+uint32(_consts[150]))
z=O-b
h=int32(*_u8(a,uint32(N+(z<<(uint(b)%32)+x))))
*_u8(a,uint32(l2)+42)=uint8(h)
A=w*5+z
P=int32(*_u8(a,uint32(A)+uint32(_consts[151])))
*_u8(a,uint32(l2)+17)=uint8(P)
Q=int32(*_u8(a,uint32(A)+uint32(_consts[152])))
*_u8(a,uint32(l2)+16)=uint8(Q)
R=int32(*_i8(a,uint32(y)+uint32(_consts[153])))
*_i32(a,uint32(l2)+48)=R
e=int32(*_i8(a,uint32(h)+uint32(_consts[153])))
*_i32(a,uint32(l2)+44)=e
B=0
if B<e{i=e
}else{i=B
}
if 12<=i{C=12
}else{C=i
}
D= *_i32(a,uint32(h<<2)+uint32(_consts[154]))
j=C
k=l2+18
l=D
for{if j!=0{S=int32(*_i8(a,uint32(l)))
c=1
T=int32(uint32(S+c)>>(uint(c)%32))
*_u8(a,uint32(k))=uint8(T)
j=j-c
k=k+c
l=l+c
continue
}
break
break
}
E= *_i32(a,uint32(l2)+48)
F=0
if F<E{n=E
}else{n=F
}
if 12<=n{G=12
}else{G=n
}
U=int32(*_u8(a,uint32(l2)+43))
V= *_i32(a,uint32(U<<2)+uint32(_consts[154]))
o=G
p=l2+30
q=V
for{if o!=0{W=int32(*_i8(a,uint32(e+D-1)))
X=int32(*_i8(a,uint32(q)))
d=1
Y=int32(uint32(W+X+d)>>(uint(d)%32))
*_u8(a,uint32(p))=uint8(Y)
o=o-d
p=p+d
q=q+d
continue
}
break
break
}
return
}
func Fn29248(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){g:=m.M
var h,i,a,b,v,w,x,y,z,A,B,c,d,j,k,l int32
var L,n,o,N,p,q,C,D,E,F,G,H,e,r,s,f int32
var I,J,K,t,u int32
h=0
i=1
a=l2<<(uint(i)%32)
b=l4<<(uint(i)%32)
v=l0<<(uint(i)%32)
if h<l5{w=l5
}else{w=h
}
x=0-l7
y=1
z=l1<<(uint(y)%32)
A=l7<<(uint(y)%32)
B=a-A
c=v
d=B
j=a+b
k=v+b-2
l=h
for{if l!=w{L=int32(*(*uint16)(unsafe.Add(g,uint32(c))))
n=d
o=l7
for{if o!=0{*(*uint16)(unsafe.Add(g,uint32(n)))=uint16(L)
n=n+2
o=o-1
continue
}
break
break
}
if b!=0{base.MemoryCopy(m,d+A,c,b)
}else{}
N=int32(*(*uint16)(unsafe.Add(g,uint32(k))))
p=j
q=l9
for{if q!=0{*(*uint16)(unsafe.Add(g,uint32(p)))=uint16(N)
p=p+2
q=q-1
continue
}
break
break
}
C=1
D=l3<<(uint(C)%32)
c=c+z
d=D+d
j=j+D
k=k+z
l=l+C
continue
}
break
break
}
E=1
F=0
if F<l6{G=l6
}else{G=F
}
H=1
e=(l4+l7+l9)<<(uint(H)%32)
r=a-l3*l6<<(uint(E)%32)+x<<(uint(E)%32)
s=G
for{if s==0{break
}
if e!=0{base.MemoryCopy(m,r,B,e)
}else{}
r=r+l3<<(uint(H)%32)
s=s-1
continue
break
}
f=1
I=x<<(uint(f)%32)
J=0
if J<l8{K=l8
}else{K=J
}
t=I+(a+l3*l5<<(uint(f)%32))
u=K
for{if u==0{break
}
if e!=0{base.MemoryCopy(m,t,a+(l5-f)*l3<<(uint(f)%32)+I,e)
}else{}
t=t+l3<<1
u=u-1
continue
break
}
return
}
func Fn29558(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int64{a:=m.M
var al,bL,c,am,bM,bN,bO,an,bP,z,h,A,bQ,d,b,bR int32
var ao,ap,f,B,k,g,l,n,aq,ar,as,at,au,av,aw,ax int32
var C,D,E,F,ay,o,p,az,bS,bT,aA,aB,aC,aD,bU,aE int32
var aF,aG,aH,aI,G,H,I,J,aJ,q,r,aK,bV,bW,aL,aM int32
var aN,aO,bX,aP,aQ,aR,aS,aT,aU,aV,aW,K,L,N,O,aX int32
var s,t,bY,bZ,aY,aZ,a0,a1,a2,a3,a4,a5,a6,P,Q,R int32
var S,a7,u,v,b0,b1,a8,a9,ba,bb,bc,bd,be,bf,bg,T int32
var U,V,W,X,Y,Z,aa,b2,b3,bh,bi,bj,bk,w,bl,bm int32
var ab,ac,ad,ae,bn,b4,b5,b6,bo,af,ag,bp,bq,br,bs,b7 int32
var i,b8,b9,ca,bt,cb,cc,bu,j,cd,bv,bw,bx,by,ce int32
var x,ah,e,y,ai,bz,bA,cf,cg,ch,bB,bC int64
var aj,ak,bD,bE,ci,bF,cj,bG,bH,bI,ck,bJ,bK float64
_=cd
al=0
bL=m.G0
c=bL-32800
m.G0=c
am=int32(*_u8(a,uint32(l2)+uint32(_consts[155])))
bM= *_i32(a,uint32(l1)+uint32(_consts[156]))
bN= *_i32(a,uint32(l1)+uint32(_consts[157]))
bO= *_i32(a,uint32(bN)+140)
an=bO&8
if an!=0{goto f
}
z=al
g:h=1
A=h<<(uint(am)%32)
bQ= *_i32(a,uint32(bM))
d=int32(*_u8(a,uint32(l2)+uint32(_consts[159])))
b=int32(*_u8(a,uint32(l2)+uint32(_consts[160])))
bR= *_i32(a,uint32(l1)+uint32(_consts[161]))
*_i32(a,uint32(c)+8)=bR
ao=int32(uint32(l4)>>(uint(h)%32))
ap=int32(uint32(l3)>>(uint(h)%32))
*_i32(a,uint32(c)+12)=c+16
f=0
x=9223372036854775807
B=c+8
k=al
h:if f!=2{goto i
}
*_u8(a,uint32(bQ)+74)=uint8(k)
if k&255!=1{goto c
}
by=int32(2)<<(uint(am)%32)
if by==0{goto c
}
ce= *_i32(a,uint32(l1)+uint32(_consts[161]))
base.MemoryCopy(m,ce,c+16,by)
c:m.G0=c+32800
return x
f:bP= *_i32(a,uint32(l1)+uint32(_consts[158]))
z=bP<<1-16
goto g
i:g= *_i32(a,uint32(B))
if an!=0{goto j
}
switch f{case 0:bc=f
goto d
case 1:goto k
default:}
e:bl=0
if bl<A{goto l
}
bm=bl
m:ab=l5
ac=l6
ad=g
ae=bm
ah=0
n:if ae!=0{goto o
}
e=int64(uint64(int64(uint64(ah+2048)>>12)+base.I64_extend_i32_s(h<<(uint(z)%32)>>(uint(h)%32)))>>(uint(base.I64_extend_i32_u(z))%64))
br=c+32796
bs=c+32784
b7=m.G0
i=b7-16
m.G0=i
b8= *_i32(a,uint32(l1)+uint32(_consts[157]))
b9=int32(*_u8(a,uint32(b8)+140))
if b9&8!=0{goto p
}
bt=3
q:if e==0{goto r
}
aj=base.F64_convert_i32_s(A)
ak=base.F64_div(base.F64_convert_i64_s(e),aj)
cb= *_i32(a,uint32(l1+0)+68)
cc=int32(*_i16(a,uint32(cb)+2))
bu=cc>>(uint(bt)%32)
bD=base.F64_convert_i32_u(bu)
if 1<bu{goto s
}
bE=float64(1)
t:ci=Fn37884(m,base.F64_div(ak,bE))
a=m.M
Fn29535(m,l2,ak,ci,i)
a=m.M
bF=float64(0)
cj= *_f64(a,uint32(i))
bG=base.F64_mul(cj,aj)
if base.F64_lt(bG,bF)!=0{goto u
}
bH=bG
v:j=base.I32_trunc_sat_f64_s(base.F64_add(bH,float64(0.5)))
if j==0{goto w
}
bI=float64(0)
ck= *_f64(a,uint32(i)+8)
bJ=base.F64_mul(base.F64_mul(ak,ck),aj)
if base.F64_lt(bJ,bI)!=0{goto x
}
bK=bJ
y:y=base.I64_trunc_sat_f64_s(base.F64_add(bK,float64(0.5)))
ai=int64(*_i32(a,uint32(l1)+uint32(_consts[162])))
cd=base.B2i32(y<<7+(ai*base.I64_extend_i32_s(j)+256)>>9<e<<11)
if y<<7+(ai*base.I64_extend_i32_s(j)+256)>>9<e<<11{goto z
}
bz=e<<4
A:if y<<7+(ai*base.I64_extend_i32_s(j)+256)>>9<e<<11{goto B
}
bv=0
C:bA=bz
bw=bv
D:if br!=0{goto E
}
F:if bs==0{goto b
}
*_i64(a,uint32(c)+uint32(_consts[163]))=bA
b:m.G0=i+16
cf= *_i64(a,uint32(c)+uint32(_consts[163]))
cg=int64(*_i32(a,uint32(l1)+uint32(_consts[162])))
ch=int64(*_i32(a,uint32(c)+uint32(_consts[164])))
bB=cf<<7+(cg*ch+256)>>9
if bB<x{goto G
}
bC=x
bx=k
H:f=f+1
x=bC
B=B+4
k=bx
goto h
j:l= *_i32(a,uint32(l1)+uint32(_consts[158]))
n=0
switch f{case 0:goto I
case 1:goto J
default:}
a:goto e
J:aP=1
aQ=ao<<(uint(aP)%32)
aR=ap<<(uint(aP)%32)
if l==8{goto K
}
a2=0
if a2<d{goto L
}
a3=a2
M:a4=0
if a4<b{goto N
}
a5=a4
O:a6=b<<1
P=g
Q=aQ
R=aR
S=n
P:if S==a3{goto a
}
a7=0
u=a7
v=a7
Q:if a5==u{goto R
}
b0=int32(*_u16(a,uint32(R+v)))
b1=int32(*_u16(a,uint32(Q+v)))
a8=b0-b1
a9=a8>>31
ba=26-int32(uint32(int32(uint32(a8^a9-a9)>>(uint(l-8)%32)))>>4)
if uint32(ba)<=64{goto S
}
bb=0
T: *_u8(a,uint32(P+u))=uint8(bb)
u=u+1
v=v+2
goto Q
I:aq=1
ar=ao<<(uint(aq)%32)
as=ap<<(uint(aq)%32)
if l==8{goto U
}
aE=0
if aE<d{goto V
}
aF=aE
W:aG=0
if aG<b{goto X
}
aH=aG
Y:aI=b<<1
G=g
H=ar
I=as
J=n
Z:if J==aF{goto a
}
aJ=0
q=aJ
r=aJ
aa:if aH==q{goto ab
}
aK=26
bV=int32(*_u16(a,uint32(I+r)))
bW=int32(*_u16(a,uint32(H+r)))
aL=bV-bW
aM=aL>>31
aN=int32(uint32(int32(uint32(aL^aM-aM)>>(uint(l-8)%32)))>>4)
if uint32(aK)<=uint32(aN){goto ac
}
aO=aN
ad:bX=aO+38
*_u8(a,uint32(G+q))=uint8(bX)
q=q+1
r=r+2
goto aa
U:at=0
if at<d{goto ae
}
au=at
af:av=0
if av<b{goto ag
}
aw=av
ah:ax=b<<1
C=g
D=ar
E=as
F=n
ai:if F==au{goto a
}
ay=0
o=ay
p=ay
aj:if aw==o{goto ak
}
az=26
bS=int32(*_u16(a,uint32(E+p)))
bT=int32(*_u16(a,uint32(D+p)))
aA=bS-bT
aB=aA>>31
aC=int32(uint32(aA^aB-aB)>>4)
if uint32(az)<=uint32(aC){goto al
}
aD=aC
am:bU=aD+38
*_u8(a,uint32(C+o))=uint8(bU)
o=o+1
p=p+2
goto aj
ae:au=d
goto af
ag:aw=b
goto ah
ak:C=C+b
D=D+ax
E=E+ax
F=F+1
goto ai
al:aD=az
goto am
V:aF=d
goto W
X:aH=b
goto Y
ab:G=G+b
H=H+aI
I=aI+I
J=J+1
goto Z
ac:aO=aK
goto ad
K:aS=0
if aS<d{goto an
}
aT=aS
ao:aU=0
if aU<b{goto ap
}
aV=aU
aq:aW=b<<1
K=g
L=aQ
N=aR
O=n
ar:if O==aT{goto a
}
aX=0
s=aX
t=aX
as:if aV==s{goto at
}
bY=int32(*_u16(a,uint32(N+t)))
bZ=int32(*_u16(a,uint32(L+t)))
aY=bY-bZ
aZ=aY>>31
a0=26-int32(uint32(aY^aZ-aZ)>>4)
if uint32(a0)<=64{goto au
}
a1=0
av: *_u8(a,uint32(K+s))=uint8(a1)
s=s+1
t=t+2
goto as
an:aT=d
goto ao
ap:aV=b
goto aq
at:K=K+b
L=L+aW
N=N+aW
O=O+1
goto ar
au:a1=a0
goto av
L:a3=d
goto M
N:a5=b
goto O
R:P=P+b
Q=Q+a6
R=a6+R
S=S+1
goto P
S:bb=ba
goto T
d:bd=0
if bd<d{goto aw
}
be=bd
ax:bf=0
if bf<b{goto ay
}
bg=bf
az:T=g
U=l3
V=l4
W=0
aA:if W!=be{goto aB
}
goto e
k:bc=1
goto d
aw:be=d
goto ax
ay:bg=b
goto az
aB:X=bg
Y=T
Z=V
aa=U
aC:if X==0{T=T+b
U=U+b
V=V+b
W=W+1
goto aA
}
b2=int32(*_u8(a,uint32(aa)))
b3=int32(*_u8(a,uint32(Z)))
bh=b2-b3
bi=bh>>31
bj=int32(uint32(bh^bi-bi)>>4)
if bc!=0{goto aD
}
bk=bj+38
aE: *_u8(a,uint32(Y))=uint8(bk)
w=1
X=X-w
Y=Y+w
Z=Z+w
aa=aa+w
goto aC
aD:bk=26-bj
goto aE
l:bm=A
goto m
o:bn= -32768
b4=int32(*_i16(a,uint32(ac)))
b5=int32(*_u8(a,uint32(ad)))
b6=int32(*_i16(a,uint32(ab)))
bo=b4*b5+b6<<6
if bo<=bn{goto aF
}
af=bo
aG:if 32767<=af{goto aH
}
ag=af
aI:bp=1
bq=2
ab=ab+bq
ac=ac+bq
ad=ad+bp
ae=ae-bp
ah=ah+base.I64_extend_i32_u(ag*ag)
goto n
aF:af=bn
goto aG
aH:ag=32767
goto aI
p:ca= *_i32(a,uint32(l1)+uint32(_consts[158]))
bt=ca-5
goto q
r:if br!=0{goto aJ
}
aK:if bs==0{goto b
}
*_i64(a,uint32(c)+uint32(_consts[163]))=0
goto b
aJ: *_i32(a,uint32(c)+uint32(_consts[164]))=0
goto aK
s:bE=base.F64_mul(bD,bD)
goto t
u:bH=bF
goto v
w:bA=e<<4
bw=0
goto D
x:bK=bI
goto y
z:bz=y
goto A
B:bv=j
goto C
E: *_i32(a,uint32(c)+uint32(_consts[164]))=bw
goto F
G: *_i64(a,uint32(l7))=e
bC=bB
bx=f
goto H
}
func Fn29829(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,N,O,P,d,Q,R,k,S,T,s,y,e,t,U,z int32
var l,A,B,n,V,C,D,f,o,W,X,Y,u,E,Z,F int32
var aa,G,H,ab,ac,ad,ae,I,af,v,w,J,x,K,ag,ah int32
var ai,aj,L,ak,c,g,p,q,al,am,an,h,i,b,ao,ap int32
var r,aq int32
j=0
N=m.G0
O=m.G4
if N-O<65536{goto e
}
P=m.G0
m.G0=P-32
d= *_i32(a,uint32(l0)+36)
Q= *_i32(a,uint32(d)+64)
R= *_i32(a,uint32(d)+56)
if R<=Q{r=j
goto b
}
k= *_i32(a,uint32(l0))
S= *_i32(a,uint32(k))
T= *_i32(a,uint32(k)+16)
s= *_i32(a,uint32(k)+20)
y=T+s*l1
e= *_i32(a,uint32(d)+52)
t=15
U= *_i32(a,uint32(d)+24)
if 0<U{h=t
i=s
b=j
goto a
}
if l2<=0{h=t
i=s
b=j
goto a
}
z=1
l=t
A=d
B=j
n=y+z
f:Fn29970(m,A)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
if e<=0{c=l
goto d
}
C=0
if e!=1{goto g
}
J=l
x=C
h:K=n+x<<1
ag=int32(*_u8(a,uint32(K)))
ah= *_i32(a,uint32(l0)+36)
ai= *_i32(a,uint32(ah)+68)
aj=int32(*_u8(a,uint32(ai+x)))
L=int32(uint32(aj)>>4)
ak=ag&240|L
*_u8(a,uint32(K))=uint8(ak)
c=J&L
d:g=B+1
p= *_i32(a,uint32(k)+20)
q= *_i32(a,uint32(l0)+36)
al= *_i32(a,uint32(q)+64)
am= *_i32(a,uint32(q)+56)
if am<=al{h=c
i=p
b=g
goto a
}
an= *_i32(a,uint32(q)+24)
if 0<an{h=c
i=p
b=g
goto a
}
if g<l2{l=c
A=q
B=g
n=p+n
goto f
}
h=c
i=p
b=g
a:if 3<uint32(S-7){r=b
goto b
}
if h==15{r=b
goto b
}
ao= *(*int32)(unsafe.Add(a,_consts[165]))
m.T0[ao].(func(*base.Module,int32,int32,int32,int32))(m,y,e,b,i)
a=m.M
ap=m.ExcPending
if ap!=0{goto c
}
r=b
b:aq=m.G0
m.G0=aq+32
return r
e:base.Wasm_trap_unreachable()
for{}
c:return 0
g:D=l
f=n
o=C
i:W= *_i32(a,uint32(l0)+36)
X= *_i32(a,uint32(W)+68)
Y=int32(*_u8(a,uint32(X+o)))
u=4
E=int32(uint32(Y)>>(uint(u)%32))
Z=int32(*_u8(a,uint32(f)))
F=240
aa=E|Z&F
*_u8(a,uint32(f))=uint8(aa)
G=2
H=f+G
ab=int32(*_u8(a,uint32(H)))
ac= *_i32(a,uint32(l0)+36)
ad= *_i32(a,uint32(ac)+68)
ae=int32(*_u8(a,uint32(ad+o+1)))
I=int32(uint32(ae)>>(uint(u)%32))
af=ab&F|I
*_u8(a,uint32(H))=uint8(af)
v=D&E&I
w=o+G
if e&2147483646!=w{D=v
f=f+u
o=w
goto i
}
if e&z==0{c=v
goto d
}
J=v
x=w
goto h
}
func Fn29946(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var t,u,v,w,x,y,h,z,A,B,C,i,j,k,D,E int32
var b,c,d,l,n,o,e,f,g,p,q,r,s,F,G,H int32
var I,J,K,L,N,O,P int32
switch l2{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
case 6:goto j
case 7:goto k
case 8:goto l
case 9:goto m
case 10:goto n
default:}
b:return
j:O= *(*int32)(unsafe.Add(a,_consts[168]))
m.T0[O].(func(*base.Module,int32,int32,int32))(m,l0,l1,l3)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
n:J= *(*int32)(unsafe.Add(a,_consts[169]))
m.T0[J].(func(*base.Module,int32,int32,int32))(m,l0,l1,l3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[165]))
m.T0[L].(func(*base.Module,int32,int32,int32,int32))(m,l3,l1,1,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return
i:H= *(*int32)(unsafe.Add(a,_consts[169]))
m.T0[H].(func(*base.Module,int32,int32,int32))(m,l0,l1,l3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
m:if 0<l1{goto o
}
c:s=1
F= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[F].(func(*base.Module,int32,int32,int32,int32,int32))(m,l3,s,l1,s,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
h:if l1<=0{goto b
}
b=l0
c=l3
p:d= *_i32(a,uint32(b))
l=8
*_i32(a,uint32(c))=int32(uint32((d^base.I32_rotr(d,int32(16)))&-16711936)>>(uint(l)%32))^base.I32_rotr(d,l)
n=4
o=b+n
if uint32(o)<uint32(l0+l1<<2){b=o
c=c+n
goto p
}
goto b
l:j=l1<<2
if j!=0{goto q
}
r:k=0
D= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32))(m,l3,k,l1,1,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
g:i=l1<<2
if i==0{goto b
}
base.MemoryCopy(m,l3,l0,i)
return
f:B= *(*int32)(unsafe.Add(a,_consts[171]))
m.T0[B].(func(*base.Module,int32,int32,int32))(m,l0,l1,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return
k:x= *(*int32)(unsafe.Add(a,_consts[167]))
m.T0[x].(func(*base.Module,int32,int32,int32))(m,l0,l1,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=0
z= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[z].(func(*base.Module,int32,int32,int32,int32,int32))(m,l3,h,l1,1,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
e:v= *(*int32)(unsafe.Add(a,_consts[167]))
m.T0[v].(func(*base.Module,int32,int32,int32))(m,l0,l1,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
d:t= *(*int32)(unsafe.Add(a,_consts[166]))
m.T0[t].(func(*base.Module,int32,int32,int32))(m,l0,l1,l3)
a=m.M
u=m.ExcPending
if u==0{return
}
a:return
q:base.MemoryCopy(m,l3,l0,j)
goto r
o:e=l0
f=l3
s:g= *_i32(a,uint32(e))
p=8
*_i32(a,uint32(f))=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(p)%32))^base.I32_rotr(g,p)
q=4
r=e+q
if uint32(r)<uint32(l0+l1<<2){e=r
f=f+q
goto s
}
goto c
goto c
}
func Fn30444(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,H,t,g,h,i,u,v,j,c,b,w,k,x,f,l int32
var y,n,z,o,p,A,q,B,C,r,d,D,s,I,E,F int32
var G int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
H= *_i32(a,uint32(l1))
t=e&3
g=l2
h=l3
i=l4
b:u= *_i32(a,uint32(H+g<<2))
v= *_i32(a,uint32(h))
j=0
if base.B2i32(uint32(e)<4)==j{goto c
}
B=v
C=j
d:r=u+C<<1
d=B
D=t
e:s=int32(*_u16(a,uint32(r)))
I=4095
*_u16(a,uint32(d+6))=uint16(I)
*_u16(a,uint32(d+4))=uint16(s)
E=2
*_u16(a,uint32(d+E))=uint16(s)
*_u16(a,uint32(d))=uint16(s)
F=D-1
if F!=0{r=r+E
d=d+8
D=F
goto e
}
f:G=1
if 2<=i{g=g+G
h=h+4
i=i-G
goto b
}
a:return
c:c=u
b=v
w=j
g:k=int32(*_u16(a,uint32(c)))
x=6
f=4095
*_u16(a,uint32(b+x))=uint16(f)
l=4
*_u16(a,uint32(b+l))=uint16(k)
y=2
*_u16(a,uint32(b+y))=uint16(k)
*_u16(a,uint32(b))=uint16(k)
n=int32(*_u16(a,uint32(c+y)))
*_u16(a,uint32(b+14))=uint16(f)
*_u16(a,uint32(b+12))=uint16(n)
*_u16(a,uint32(b+10))=uint16(n)
z=8
*_u16(a,uint32(b+z))=uint16(n)
o=int32(*_u16(a,uint32(c+l)))
*_u16(a,uint32(b+22))=uint16(f)
*_u16(a,uint32(b+20))=uint16(o)
*_u16(a,uint32(b+18))=uint16(o)
*_u16(a,uint32(b+16))=uint16(o)
p=int32(*_u16(a,uint32(c+x)))
*_u16(a,uint32(b+30))=uint16(f)
*_u16(a,uint32(b+28))=uint16(p)
*_u16(a,uint32(b+26))=uint16(p)
*_u16(a,uint32(b+24))=uint16(p)
A=b+32
q=w+l
if e&-4!=q{c=c+z
b=A
w=q
goto g
}
if t==0{goto f
}
B=A
C=q
goto d
}
func Fn30469(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,H,t,g,h,i,u,v,j,c,b,w,k,x,f,l int32
var y,n,z,o,p,A,q,B,C,r,d,D,s,I,E,F int32
var G int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
H= *_i32(a,uint32(l1))
t=e&3
g=l2
h=l3
i=l4
b:u= *_i32(a,uint32(H+g<<2))
v= *_i32(a,uint32(h))
j=0
if base.B2i32(uint32(e)<4)==j{goto c
}
B=v
C=j
d:r=u+C<<1
d=B
D=t
e:s=int32(*_u16(a,uint32(r)))
I=65535
*_u16(a,uint32(d+6))=uint16(I)
*_u16(a,uint32(d+4))=uint16(s)
E=2
*_u16(a,uint32(d+E))=uint16(s)
*_u16(a,uint32(d))=uint16(s)
F=D-1
if F!=0{r=r+E
d=d+8
D=F
goto e
}
f:G=1
if 2<=i{g=g+G
h=h+4
i=i-G
goto b
}
a:return
c:c=u
b=v
w=j
g:k=int32(*_u16(a,uint32(c)))
x=6
f=65535
*_u16(a,uint32(b+x))=uint16(f)
l=4
*_u16(a,uint32(b+l))=uint16(k)
y=2
*_u16(a,uint32(b+y))=uint16(k)
*_u16(a,uint32(b))=uint16(k)
n=int32(*_u16(a,uint32(c+y)))
*_u16(a,uint32(b+14))=uint16(f)
*_u16(a,uint32(b+12))=uint16(n)
*_u16(a,uint32(b+10))=uint16(n)
z=8
*_u16(a,uint32(b+z))=uint16(n)
o=int32(*_u16(a,uint32(c+l)))
*_u16(a,uint32(b+22))=uint16(f)
*_u16(a,uint32(b+20))=uint16(o)
*_u16(a,uint32(b+18))=uint16(o)
*_u16(a,uint32(b+16))=uint16(o)
p=int32(*_u16(a,uint32(c+x)))
*_u16(a,uint32(b+30))=uint16(f)
*_u16(a,uint32(b+28))=uint16(p)
*_u16(a,uint32(b+26))=uint16(p)
*_u16(a,uint32(b+24))=uint16(p)
A=b+32
q=w+l
if e&-4!=q{c=c+z
b=A
w=q
goto g
}
if t==0{goto f
}
B=A
C=q
goto d
}
func Fn30602(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,t,d,Y,e,u,v,w,f,p,x,y,z,q,g,A int32
var h,i,j,B,Z,aa,C,D,c,ab,ac,ad,ae,r,E,F int32
var G,H,I,J,K,af,ag,ah,L,N,k,l,n,O,ai,aj int32
var P,b,ak,al,am,an,s,Q,R,S,T,U,V,W,ao,ap int32
var X,aq int32
o=0
t= *_i32(a,uint32(l0)+312)
if t<=o{goto a
}
d= *_i32(a,uint32(l1)+40)
if d==0{goto a
}
Y= *_i32(a,uint32(l3))
e=1
u=d&e
v=d& -2
w=d-e
f=o
p=o
b:x=2
y=Y+p<<(uint(x)%32)
z= *_i32(a,uint32(y))
q=l2+f<<(uint(x)%32)
g= *_i32(a,uint32(q))
A= *_i32(a,uint32(q-4))
if w==0{goto c
}
h=z
i=A
j=g
B=v
d:Z=int32(*_i16(a,uint32(i)))
aa=int32(*_i16(a,uint32(j)))
C=3
D=1
c=2
ab=int32(uint32(Z+aa*C+D)>>(uint(c)%32))
*_u16(a,uint32(h))=uint16(ab)
ac=int32(*_i16(a,uint32(i+c)))
ad=int32(*_i16(a,uint32(j+c)))
ae=int32(uint32(ac+ad*C+D)>>(uint(c)%32))
*_u16(a,uint32(h+c))=uint16(ae)
r=4
E=h+r
F=i+r
G=j+r
H=B-c
if H!=0{h=E
i=F
j=G
B=H
goto d
}
if u==0{goto e
}
I=E
J=F
K=G
f:af=int32(*_i16(a,uint32(J)))
ag=int32(*_i16(a,uint32(K)))
ah=int32(uint32(af+ag*3+1)>>2)
*_u16(a,uint32(I))=uint16(ah)
e:L= *_i32(a,uint32(q+4))
N= *_i32(a,uint32(y)+4)
if w!=0{goto g
}
U=g
V=L
W=N
h:ao=int32(*_i16(a,uint32(V)))
ap=int32(*_i16(a,uint32(U)))
X=2
aq=int32(uint32(ao+ap*3+X)>>(uint(X)%32))
*_u16(a,uint32(W))=uint16(aq)
i:if f!=int32(uint32(t-e)>>(uint(e)%32)){f=f+1
p=p+2
goto b
}
a:return
c:I=z
J=A
K=g
goto f
g:k=g
l=L
n=N
O=v
j:ai=int32(*_i16(a,uint32(l)))
aj=int32(*_i16(a,uint32(k)))
P=3
b=2
ak=int32(uint32(ai+aj*P+b)>>(uint(b)%32))
*_u16(a,uint32(n))=uint16(ak)
al=int32(*_i16(a,uint32(l+b)))
am=int32(*_i16(a,uint32(k+b)))
an=int32(uint32(al+am*P+b)>>(uint(b)%32))
*_u16(a,uint32(n+b))=uint16(an)
s=4
Q=n+s
R=l+s
S=k+s
T=O-b
if T!=0{k=S
l=R
n=Q
O=T
goto j
}
if u==0{goto i
}
U=S
V=R
W=Q
goto h
}
func Fn30608(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,t,d,Y,e,u,v,w,f,p,x,y,z,q,g,A int32
var h,i,j,B,Z,aa,C,D,c,ab,ac,ad,ae,r,E,F int32
var G,H,I,J,K,af,ag,ah,L,N,k,l,n,O,ai,aj int32
var P,b,ak,al,am,an,s,Q,R,S,T,U,V,W,ao,ap int32
var X,aq int32
o=0
t= *_i32(a,uint32(l0)+312)
if t<=o{goto a
}
d= *_i32(a,uint32(l1)+40)
if d==0{goto a
}
Y= *_i32(a,uint32(l3))
e=1
u=d&e
v=d& -2
w=d-e
f=o
p=o
b:x=2
y=Y+p<<(uint(x)%32)
z= *_i32(a,uint32(y))
q=l2+f<<(uint(x)%32)
g= *_i32(a,uint32(q))
A= *_i32(a,uint32(q-4))
if w==0{goto c
}
h=z
i=A
j=g
B=v
d:Z=int32(*_u16(a,uint32(i)))
aa=int32(*_u16(a,uint32(j)))
C=3
D=1
c=2
ab=int32(uint32(Z+aa*C+D)>>(uint(c)%32))
*_u16(a,uint32(h))=uint16(ab)
ac=int32(*_u16(a,uint32(i+c)))
ad=int32(*_u16(a,uint32(j+c)))
ae=int32(uint32(ac+ad*C+D)>>(uint(c)%32))
*_u16(a,uint32(h+c))=uint16(ae)
r=4
E=h+r
F=i+r
G=j+r
H=B-c
if H!=0{h=E
i=F
j=G
B=H
goto d
}
if u==0{goto e
}
I=E
J=F
K=G
f:af=int32(*_u16(a,uint32(J)))
ag=int32(*_u16(a,uint32(K)))
ah=int32(uint32(af+ag*3+1)>>2)
*_u16(a,uint32(I))=uint16(ah)
e:L= *_i32(a,uint32(q+4))
N= *_i32(a,uint32(y)+4)
if w!=0{goto g
}
U=g
V=L
W=N
h:ao=int32(*_u16(a,uint32(V)))
ap=int32(*_u16(a,uint32(U)))
X=2
aq=int32(uint32(ao+ap*3+X)>>(uint(X)%32))
*_u16(a,uint32(W))=uint16(aq)
i:if f!=int32(uint32(t-e)>>(uint(e)%32)){f=f+1
p=p+2
goto b
}
a:return
c:I=z
J=A
K=g
goto f
g:k=g
l=L
n=N
O=v
j:ai=int32(*_u16(a,uint32(l)))
aj=int32(*_u16(a,uint32(k)))
P=3
b=2
ak=int32(uint32(ai+aj*P+b)>>(uint(b)%32))
*_u16(a,uint32(n))=uint16(ak)
al=int32(*_u16(a,uint32(l+b)))
am=int32(*_u16(a,uint32(k+b)))
an=int32(uint32(al+am*P+b)>>(uint(b)%32))
*_u16(a,uint32(n+b))=uint16(an)
s=4
Q=n+s
R=l+s
S=k+s
T=O-b
if T!=0{k=S
l=R
n=Q
O=T
goto j
}
if u==0{goto i
}
U=S
V=R
W=Q
goto h
}
func Fn30747(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,j,d,o,x,c,y,z,b,A,p,e,B,C,D,q int32
var E,F,G,r,H,I,f,J,K,s,k,t,L,u,l,v int32
var g int32
var h,w,i,N int64
_,_,_=C,F,H
n=0
*_i32(a,uint32(l2))=n
if l0==n{goto f
}
j=6
if l1==0{g=j
goto b
}
d= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l1))
switch o&7-1{case 0:goto g
case 1:goto h
default:case 3:goto i
}
j:if o&2==0{g=j
goto b
}
k= *_i32(a,uint32(l1)+16)
if k==0{g=j
goto b
}
t= *_i32(a,uint32(k)+24)
if t==0{g=j
goto b
}
m.T0[t].(func(*base.Module,int32))(m,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return 6
f:return 33
b:return g
d: *_i32(a,uint32(l2))=v
g=0
goto b
e: *_i32(a,uint32(l)+28)=d
v=l
goto d
k:i=0
*_i64(a,uint32(c)+32)=i
*_i64(a,uint32(c)+24)=i
*_i64(a,uint32(c)+16)=i
*_i64(a,uint32(c)+8)=i
*_i64(a,uint32(c))=i
u=0
*_i32(a,uint32(c)+32)=u
*_i32(a,uint32(c)+24)=u
N= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(c))=N
l=c
goto e
h:s= *_i32(a,uint32(l1)+16)
if s!=0{l=s
goto e
}
goto j
i:z= *_i32(a,uint32(d)+4)
b=m.T0[z].(func(*base.Module,int32,int32)int32)(m,d,40)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b==0{goto l
}
h=0
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+32)=h
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=h
*_i64(a,uint32(b))=h
*_i32(a,uint32(b)+28)=d
p= *_i32(a,uint32(l1)+12)
if b==0{f=40
goto c
}
*_i32(a,uint32(b)+16)=p
w=0
*_i64(a,uint32(b)+8)=w
*_i64(a,uint32(b)+20)=w
*_i32(a,uint32(b))=0
e=Fn37934(m,p,9137603)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if e==0{f=1
goto c
}
C=Fn37948(m,e,0,2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
q=Fn37949(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+4)=q
if q==0{goto m
}
r=0
H=Fn37948(m,e,r,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+24)=19624
*_i32(a,uint32(b)+20)=19625
*_i32(a,uint32(b)+12)=e
f=0
c:if f==0{v=b
goto d
}
J= *_i32(a,uint32(d)+8)
m.T0[J].(func(*base.Module,int32,int32))(m,d,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return f
g:x= *_i32(a,uint32(d)+4)
c=m.T0[x].(func(*base.Module,int32,int32)int32)(m,d,40)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if c!=0{goto k
}
return 64
a:return 0
l:return 64
m:F=Fn37923(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=81
goto c
}
func Fn30890(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,t,d,e,u,j,J,v,w,K,x,f,L,N,y,k int32
var O,P,z,A,B,C,g,D,c,l,h,E,F,G,Q,R int32
var H,n,o,S,T,U,I,V,W,X,Y,Z,b,p,aa,ab int32
var ac,ad int32
var q,r,s int64
i= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+64)=i
q= *_i64(a,uint32(l0)+140)
*_i64(a,uint32(l0)+56)=q
r= *_i64(a,uint32(l0)+132)
*_i64(a,uint32(l0)+48)=r
s= *_i64(a,uint32(l0)+124)
*_i64(a,uint32(l0)+40)=s
*_i64(a,uint32(l0)+68)=s
*_i64(a,uint32(l0)+76)=r
*_i64(a,uint32(l0)+84)=q
*_i32(a,uint32(l0)+92)=i
*_i64(a,uint32(l0)+96)=s
*_i64(a,uint32(l0)+104)=r
*_i64(a,uint32(l0)+112)=q
*_i32(a,uint32(l0)+120)=i
t=30
d= *_i32(a,uint32(l0)+336)
e=int32(*_u16(a,uint32(l0)+124))
u=(d+e)<<1
if uint32(u)<=uint32(t){goto g
}
j=u
h:J=int32(*_u16(a,uint32(l0)+152))
if uint32(j)<uint32(J){goto i
}
j:v=0
*_i32(a,uint32(l0)+532)=v
*_i32(a,uint32(l0)+524)=v
if e!=0{goto k
}
f=d*22+300
l: *_i32(a,uint32(l0)+528)=f
L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L)+16)
y=N*100
if uint32(f)<uint32(y){goto m
}
k=y
n: *_i32(a,uint32(l0)+536)=k
*_i32(a,uint32(l0)+528)=k
O=int32(*_u16(a,uint32(l0)+184))
P=int32(*_u16(a,uint32(l0)+186))
if O!=P{goto o
}
z=19681
A=19679
B=19680
C=19678
p: *_i32(a,uint32(l0)+508)=C
*_i32(a,uint32(l0)+504)=A
*_i32(a,uint32(l0)+500)=B
*_i32(a,uint32(l0)+496)=z
base.MemoryCopy(m,l0+232,l1+108,int32(76))
*_i32(a,uint32(l0)+464)=19666
g=int32(*_i16(a,uint32(l0)+252))
D=int32(*_i16(a,uint32(l0)+248))
c=int32(*_i16(a,uint32(l0)+254))
l=int32(*_i16(a,uint32(l0)+250))
h=(g*D+c*l- -8192)>>14
if h<=16381{goto q
}
F=2
*_i32(a,uint32(l0)+472)=c<<(uint(F)%32)
*_i32(a,uint32(l0)+468)=g<<(uint(F)%32)
if g==16384{goto r
}
if c!=16384{goto b
}
n=19685
o=19684
c: *_i32(a,uint32(l0)+492)=o
*_i32(a,uint32(l0)+488)=n
if D==16384{goto s
}
if l==16384{goto t
}
*_i32(a,uint32(l0)+476)=19690
d:S=int32(*_u16(a,uint32(l0)+244))
if S==16384{goto u
}
T=int32(*_u16(a,uint32(l0)+246))
if T==16384{goto v
}
*_i32(a,uint32(l0)+480)=19691
e:if c|l!=0{b=0
goto a
}
U= *_i32(a,uint32(l0)+516)
if U!=0{b=0
goto a
}
I= *_i32(a,uint32(l0))
V= *_i32(a,uint32(I)+96)
W= *_i32(a,uint32(V)+56)
if W!=40{b=0
goto a
}
X= *_i32(a,uint32(l0)+308)
if X!=3{b=0
goto a
}
Y= *_i32(a,uint32(l0)+520)
if Y==2{b=0
goto a
}
Z=int32(*_u8(a,uint32(I)+9))
b=base.B2i32(Z&32==0)
a: *_i32(a,uint32(l0)+220)=0
*_u8(a,uint32(l0)+513)=uint8(b)
p=0
*_u8(a,uint32(l0)+460)=uint8(p)
*_i32(a,uint32(l0)+392)=p
*_i32(a,uint32(l0)+20)=p
aa= *_i32(a,uint32(l0)+516)
*_i32(a,uint32(l0)+516)=aa& -4
ab= *_i32(a,uint32(l0)+12)
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto w
}
return ac
g:j=t
goto h
i: *_u16(a,uint32(l0)+152)=uint16(j)
goto j
k:if uint32(e)<5{goto x
}
w=e*10
y:K=base.I32_div_u_s(d,int32(10))
if uint32(d)<500{goto z
}
x=K
A:f=w+x
goto l
x:w=50
goto y
z:x=50
goto A
m:k=f
goto n
o:z=19677
A=19675
B=19676
C=19674
goto p
b:n=19687
o=19686
goto c
f: *_i32(a,uint32(l0)+472)=H
goto b
B:G=16
Q=base.I32_div_s(g<<(uint(G)%32),h)
*_i32(a,uint32(l0)+468)=Q
R=base.I32_div_s(c<<(uint(G)%32),h)
H=R
goto f
q:if 10920<uint32(h+5460){goto B
}
E=0
*_i32(a,uint32(l0)+468)=E
H=E
goto f
r:n=19683
o=19682
goto c
s: *_i32(a,uint32(l0)+476)=19688
goto d
t: *_i32(a,uint32(l0)+476)=19689
goto d
u: *_i32(a,uint32(l0)+480)=19688
goto e
v: *_i32(a,uint32(l0)+480)=19689
goto e
w:return 0
}
func Fn31011(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,w,c,f,k,d,x,y,l,b,n,o,z,A,B,p int32
var C,D,E,q,r,F,G,H,I,e,g,h,i,s,t,u int32
var v,J int32
j=0
w=m.G0
c=w-16
m.G0=c
f= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(c)+12)=j
k= *_i32(a,uint32(l0)+532)
if k==j{goto d
}
b=k
e:if l1!=0{goto f
}
g:if l2==0{goto a
}
h:u= *_i32(a,uint32(b)+4)
if u!=l2{goto i
}
v=0
j:if v!=0{goto c
}
*_i32(a,uint32(b)+4)=l2
a:J= *_i32(a,uint32(c)+12)
m.G0=c+16
return J
d:d=Fn30728(m,f,420,c+12)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y= *_i32(a,uint32(c)+12)
if y!=0{goto a
}
*_i64(a,uint32(d)+136)=0
l=0
*_i32(a,uint32(d)+416)=l
*_i32(a,uint32(d)+24)=l
*_i32(a,uint32(l0)+532)=d
b=d
goto e
b:return 0
c: *_i32(a,uint32(c)+12)=3
goto a
f:n= *_i32(a,uint32(b))
if n==0{goto k
}
if l1!=n{goto c
}
goto g
k:o=0
z=Fn30732(m,f,32,o,l1,o,c+12)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(b)+148)=z
B= *_i32(a,uint32(c)+12)
if B!=0{goto a
}
p=0
C=Fn30732(m,f,196,p,l1,p,c+12)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(b)+216)=C
E= *_i32(a,uint32(c)+12)
if E!=0{goto a
}
q=0
r=Fn30732(m,f,16,q,l1,q,c+12)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(b)+288)=r
G= *_i32(a,uint32(c)+12)
if G!=0{goto a
}
*_i32(a,uint32(b)+284)=l0+464
*_i32(a,uint32(b)+212)=l0+168
*_i32(a,uint32(b)+144)=l0+132
if l1!=1{goto l
}
m: *_i32(a,uint32(b))=l1
if l2!=0{goto h
}
goto a
l:H= *_i32(a,uint32(b)+148)
I= *_i32(a,uint32(b)+216)
e=b+152
g=r+16
h=H+32
i=I+196
s=2
n: *_i32(a,uint32(e))=h
*_i32(a,uint32(e+140))=g
*_i32(a,uint32(e+68))=i
t=s+1
if uint32(t)<=uint32(l1){e=e+4
g=g+16
h=h+32
i=i+196
s=t
goto n
}
goto m
i:v=u
goto j
}
func Fn31209(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,l,n,o,p,b,q,r,O,P,s,Q,R,t,c,S int32
var T,u,f,U,V,g,v,e,W,X,Y,Z,w,x,y,z int32
var h,i,j,A,aa,ab,B,C,D,E,F,G,d,H,I,k int32
var J,K,L int32
N= *_i32(a,uint32(l1))
l=N+1
if 65535<uint32(l){goto b
}
n= *_i32(a,uint32(l0)+16)
o=n+518
p=n+6
b=l
c:q=int32(uint32(b)>>8)
if q==0{goto d
}
s=p+q<<1
Q=int32(*_u8(a,uint32(s)))
R=int32(*_u8(a,uint32(s)+1))
t=Q<<8|R&248
if t==0{d=b
goto a
}
c=t+o
e:S=int32(*_u8(a,uint32(c)+1))
T=int32(*_u8(a,uint32(c)))
u=8
f=S|T<<(uint(u)%32)
U=int32(*_u8(a,uint32(c)+3))
V=int32(*_u8(a,uint32(c)+2))
g=U|V<<(uint(u)%32)
v=255
e=b&v
W=int32(*_u8(a,uint32(c)+6))
X=int32(*_u8(a,uint32(c)+7))
Y=int32(*_u8(a,uint32(c)+4))
Z=int32(*_u8(a,uint32(c)+5))
if uint32(b)<=uint32(v){goto f
}
g:w=W<<8|X
if w==0{goto h
}
if uint32(f)<uint32(e){goto i
}
x=f
j:y=b&65280+x
z=e-f
if uint32(z)<=uint32(e){goto k
}
h=0
l:if uint32(h)<uint32(g){goto m
}
G=y
n:d=G-base.B2i32(g!=0)
a:H=256
if uint32(d)<uint32(H){goto o
}
I=d&-256+H
p:k=I
q:if uint32(k)<65536{b=k
goto c
}
b:J=0
K=J
L=J
r: *_i32(a,uint32(l1))=L
return K
d:r=p+b<<1
O=int32(*_u8(a,uint32(r)+1))
P=int32(*_u8(a,uint32(r)))
if O|P==0{c=o
goto e
}
d=b
goto a
f:if uint32(f+g)<=uint32(e){k=256
goto q
}
goto g
h:if b!=256{d=b
goto a
}
goto b
i:x=e
goto j
k:h=z
goto l
m:i=c+6+w+h<<1
j=y
A=h
s:aa=int32(*_u8(a,uint32(i+1)))
ab=int32(*_u8(a,uint32(i)))
B=aa|ab<<8
if B!=0{goto t
}
u:D=1
E=j+D
F=A+D
if uint32(F)<uint32(g){i=i+2
j=E
A=F
goto s
}
G=E
goto n
t:C=(B+(Y<<8|Z))&65535
if C!=0{K=C
L=j
goto r
}
goto u
o:I=d+1
goto p
}
func Fn31440(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,b,f,d,j,k,l,B,n,C,D,e,o,p,q,r int32
var E,g,h,s,t,u,i,v,w,x,F,y,G,H,I,J int32
var z,K,L,c int32
var N,O int64
A=m.G0
b=A-16528
m.G0=b
if l0==0{goto c
}
f=20
d= *_i32(a,uint32(l1)+4)
if d==0{c=f
goto a
}
j=int32(*_u16(a,uint32(d)+2))
if j==0{goto d
}
k=int32(*_u16(a,uint32(d)))
if k==0{goto e
}
l= *_i32(a,uint32(d)+12)
if l==0{c=f
goto a
}
B= *_i32(a,uint32(d)+4)
if B==0{c=f
goto a
}
n=1
C=int32(*_u16(a,uint32(l+k<<(uint(n)%32)-2)))
if C+n!=j{c=f
goto a
}
D=int32(*_u8(a,uint32(l1)+8))
if D&3!=0{goto f
}
e= *_i32(a,uint32(l1))
if e==0{c=6
goto a
}
o= *_i32(a,uint32(e)+4)
if o==0{goto g
}
p=0
q= *_i32(a,uint32(e))
if q==p{c=p
goto a
}
r= *_i32(a,uint32(e)+12)
if r==0{c=6
goto a
}
E= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+uint32(_consts[172]))=E
N= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+uint32(_consts[173]))=N
O= *_i64(a,uint32(d))
*_i64(a,uint32(b)+uint32(_consts[174]))=O
g= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+uint32(_consts[175]))=g
h=q-1
*_i32(a,uint32(b)+uint32(_consts[176]))=h
s=0
if s<g{goto h
}
t=s
i: *_i32(a,uint32(b)+uint32(_consts[177]))=r+t
u=o-1
*_i32(a,uint32(b)+uint32(_consts[178]))=u
i=(h+u)<<3+640
if 4097<=uint32(i){goto j
}
z=b+16384
*_i32(a,uint32(b)+uint32(_consts[179]))=z
*_i32(a,uint32(b)+uint32(_consts[180]))=b
K=Fn31441(m,z)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
c=K
a:m.G0=b+16528
return c
c:c=96
goto a
d:c=0
goto a
e:c=0
goto a
f:c=19
goto a
g:c=0
goto a
h:t=h*g
goto i
j:v= *_i32(a,uint32(l0))
w=0
x=Fn30786(m,v,4,w,i,w,b)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(b)+uint32(_consts[180]))=x
y= *_i32(a,uint32(b))
if y!=0{c=y
goto a
}
*_i32(a,uint32(b)+uint32(_consts[179]))=x+i<<2
G=Fn31441(m,b+16384)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(b)+uint32(_consts[180]))
Fn30730(m,v,I)
a=m.M
J=m.ExcPending
if J==0{c=G
goto a
}
b:return 0
}
func Fn31513(m*base.Module,l0 int32,l1 int32){a:=m.M
var ax,f,w,F,o,ay,p,ad,az,G,H,I,h,b,J,x int32
var K,i,d,e,ae,aA,aB,y,aC,L,aD,af,ag,g,c,ah int32
var N,ai,aj,aE,j,z,A,k,O,ak,al,aF,aG,q,am,aH int32
var an,ao,l,n,aI,B,ap,P,Q,C,r,aJ,s,aq,aK,R int32
var S,T,U,D,t,aL,aM,ar,V,E,W,u,aN,v,as,aO int32
var X,Y,Z,aa,ab,aP,at,au,aQ,aR,aS,ac,av,aw,aT int32
ax=m.G0
f=ax-16
m.G0=f
*_i64(a,uint32(l1))=0
*_i32(a,uint32(l1)+8)=0
w= *_i32(a,uint32(l0)+8)
F= *_i32(a,uint32(l0))
if uint32(w)<=uint32(F){I=F
goto g
}
o=F
r:ay=int32(*_u8(a,uint32(o)))
switch ay{case 0,9,10,12,13,32:G=o
goto c
default:I=o
case 37:goto s
}
g: *_i32(a,uint32(l0))=I
h= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+12)=h
b= *_i32(a,uint32(l0)+8)
if uint32(h)<uint32(b){goto t
}
u:m.G0=f+16
return
v:I=H
goto g
c:H=G+1
if uint32(H)<uint32(w){o=H
goto r
}
goto v
s:p=o+1
ad=37
w:switch ad-10{case 0,3:goto x
default:}
if w!=p{goto y
}
G=w
goto c
x:G=p-1
goto c
y:az=int32(*_u8(a,uint32(p)))
p=p+1
ad=az
goto w
t:J=int32(*_u8(a,uint32(h)))
if J!=123{goto z
}
*_i32(a,uint32(l1))=h
*_i32(a,uint32(l1)+8)=3
ai=f+12
aj=0
aE=m.G0
j=aE-16
m.G0=j
z= *_i32(a,uint32(ai))
*_i32(a,uint32(j)+12)=z
if uint32(b)<=uint32(z){P=z
Q=aj
goto h
}
A=z
k=aj
A:O=0
ak=int32(*_u8(a,uint32(A)))
switch ak-37{case 0:goto B
case 1,2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22:l=O
n=k
goto b
case 3:goto C
case 23:goto D
default:}
switch ak-123{case 0:goto E
default:l=O
n=k
case 2:goto F
}
b:aI= *_i32(a,uint32(j)+12)
B=aI+1
*_i32(a,uint32(j)+12)=B
if base.B2i32(l==0)&base.B2i32(uint32(B)<uint32(b))!=0{A=B
k=n
goto A
}
if n!=0{goto G
}
ap=l
H:P=B
Q=ap
h: *_i32(a,uint32(ai))=P
m.G0=j+16
if Q==0{goto i
}
d:aR= *_i32(a,uint32(l1)+4)
av=aR
I:if av!=0{goto j
}
aw=0
*_i32(a,uint32(l1)+8)=aw
*_i32(a,uint32(l1))=aw
j:aT= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l0))=aT
goto u
k: *_i32(a,uint32(l1)+4)=ac
av=ac
goto I
i:aS= *_i32(a,uint32(f)+12)
ac=aS
goto k
J: *_i32(a,uint32(l1))=h
aP=int32(*_u8(a,uint32(h)))
if aP==47{goto K
}
at=1
L: *_i32(a,uint32(l1)+8)=at
Fn31501(m,l0)
a=m.M
au= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+12)=au
aQ= *_i32(a,uint32(l0)+12)
if aQ==0{ac=au
goto k
}
goto d
M: *_i32(a,uint32(l1))=h
*_i32(a,uint32(l1)+8)=3
C=h+1
*_i32(a,uint32(l0))=C
if uint32(b)<=uint32(C){T=C
goto l
}
r=C
N:aJ=int32(*_u8(a,uint32(r)))
switch aJ{case 0,9,10,12,13,32:R=r
goto e
default:T=r
case 37:goto O
}
l: *_i32(a,uint32(l0))=T
U= *_i32(a,uint32(l0))
if uint32(b)<=uint32(U){ab=U
goto m
}
D=U
t=1
P:aL= *_i32(a,uint32(l0)+12)
if aL!=0{ab=D
goto m
}
aM=int32(*_u8(a,uint32(D)))
switch aM-91{case 0:goto Q
default:V=t
case 2:goto R
}
n:Fn31501(m,l0)
a=m.M
E= *_i32(a,uint32(l0)+8)
W= *_i32(a,uint32(l0))
if uint32(E)<=uint32(W){Z=W
goto o
}
u=W
S:aN=int32(*_u8(a,uint32(u)))
switch aN{case 0,9,10,12,13,32:X=u
goto f
default:Z=u
case 37:goto T
}
o: *_i32(a,uint32(l0))=Z
aa= *_i32(a,uint32(l0))
if uint32(aa)<uint32(b){D=aa
t=V
goto P
}
ab=aa
m: *_i32(a,uint32(f)+12)=ab
goto d
z:if J==91{goto M
}
if J!=40{goto J
}
*_i32(a,uint32(l1))=h
*_i32(a,uint32(l1)+8)=2
x=f+12
K= *_i32(a,uint32(x))
if uint32(K)<uint32(b){goto U
}
ah=K
V: *_i32(a,uint32(x))=ah
N=3
p:if N!=0{goto d
}
goto i
U:i=K
d=0
W:e=i+1
ae=int32(*_u8(a,uint32(i)))
switch ae-40{case 0:goto X
case 1:goto Y
default:}
if ae!=92{g=d
c=e
goto a
}
if b==e{goto Z
}
aA=int32(*_u8(a,uint32(e)))
switch aA-40{case 0,1,52,58,62,70,74,76:goto aa
default:}
if uint32(b)<=uint32(e){g=d
c=e
goto a
}
aB=int32(*_u8(a,uint32(e)))
if aB&248!=48{g=d
c=e
goto a
}
y=i+2
if uint32(b)<=uint32(y){goto ab
}
aC=int32(*_u8(a,uint32(y)))
if aC&248!=48{g=d
c=y
goto a
}
L=i+3
if uint32(b)<=uint32(L){goto ac
}
aD=int32(*_u8(a,uint32(i)+3))
if aD&248==48{goto ad
}
af=L
ae:g=d
c=af
a:if uint32(c)<uint32(b){i=c
d=g
goto W
}
ah=c
goto V
aa:g=d
c=i+2
goto a
Y:ag=d-1
if ag!=0{g=ag
c=e
goto a
}
*_i32(a,uint32(x))=e
N=0
goto p
X:g=d+1
c=e
goto a
Z: *_i32(a,uint32(x))=e
N=3
goto p
ab:g=d
c=y
goto a
ac:g=d
c=L
goto a
ad:af=i+4
goto ae
q:l=0
n=ao
goto b
B:q=A+1
am=37
af:switch am&255-10{case 0,3:goto ag
default:}
if b!=q{goto ah
}
an=b
ai: *_i32(a,uint32(j)+12)=an
ao=k
goto q
D:aG=Fn31504(m,j+12,b)
a=m.M
l=aG
n=k
goto b
C:aF=Fn31503(m,j+12,b)
a=m.M
l=aF
n=k
goto b
F:al=k-1
if al!=0{l=O
n=al
goto b
}
P=A+1
Q=0
goto h
E:ao=k+1
goto q
ag:an=q-1
goto ai
ah:aH=int32(*_u8(a,uint32(q)))
q=q+1
am=aH
goto af
G:ap=3
goto H
aj:T=S
goto l
e:S=R+1
if uint32(S)<uint32(b){r=S
goto N
}
goto aj
O:s=r+1
aq=37
ak:switch aq-10{case 0,3:goto al
default:}
if b!=s{goto am
}
R=b
goto e
al:R=s-1
goto e
am:aK=int32(*_u8(a,uint32(s)))
s=s+1
aq=aK
goto ak
Q:V=t+1
goto n
R:if!(1<t){ar=D+1
*_i32(a,uint32(l1)+4)=ar
*_i32(a,uint32(f)+12)=ar
goto j
}
V=t-1
goto n
an:Z=Y
goto o
f:Y=X+1
if uint32(Y)<uint32(E){u=Y
goto S
}
goto an
T:v=u+1
as=37
ao:switch as-10{case 0,3:goto ap
default:}
if E!=v{goto aq
}
X=E
goto f
ap:X=v-1
goto f
aq:aO=int32(*_u8(a,uint32(v)))
v=v+1
as=aO
goto ao
K:at=4
goto L
}
func Fn31534(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var bz,f,D,g,d,E,h,F,G,bA,H,av,aw,I,c,J int32
var e,i,K,bB,L,ax,N,O,j,k,bC,P,Q,ay,R,az int32
var aA,S,T,bD,U,aB,aC,V,bE,W,aD,X,Y,l,n,bF int32
var Z,aa,aE,ab,aF,aG,ac,ad,bG,ae,aH,o,af,bH,ag,aI int32
var ah,ai,p,q,bI,aj,ak,aJ,al,aK,aL,am,an,bJ,ao,aM int32
var ap,aq,bK,ar,aN,b,as,at,bL,au,aO,aP int32
var aQ,aR,aS,aT,r,aU,aV,bM,aW,s,aX,aY,bN,aZ,t,a0 int64
var a1,a2,a3,bO,a4,u,a5,a6,bP,a7,v,a8,a9,bQ,ba,w int64
var bb,bc,bd,be,bR,bf,x,bg,bh,bS,bi,y,bj,bk,bT,bl int64
var z,bm,bn,bo,bp,bU,bq,A,br,bs,bV,bt,B,bu,bv,bW int64
var bw,C,bx,by,bX int64
_,_,_=bC,bF,bI
*_i32(a,uint32(l3))=0
if l0<655{goto b
}
if l4|l5==0{goto b
}
bz=base.I32_div_s(l4,int32(2))
if l5!=0{goto e
}
aP=0
f: *_i32(a,uint32(l3))=bz+aP
b:return
e:f= *_i32(a,uint32(l6)+24)
D= *_i32(a,uint32(l6))
aQ=base.I64_extend_i32_s(l2+l4)*base.I64_extend_i32_u(l0)
aR=int64(uint64(aQ+aQ>>63+32768)>>16)
g=base.I32_wrap_i64(aR)
if 15<=base.I32_clz(l1)^31-base.I32_clz(g){goto g
}
aS=base.I64_extend_i32_u(l1)*base.I64_extend32_s(aR)
d=base.I32_wrap_i64(int64(uint64(aS+aS>>63+32768)>>16))
h:E= *_i32(a,uint32(l6)+4)
h=D<<16
if d<h{goto i
}
aw= *_i32(a,uint32(l6)+28)
I= *_i32(a,uint32(l6)+20)
c= *_i32(a,uint32(l6)+16)
J= *_i32(a,uint32(l6)+12)
e= *_i32(a,uint32(l6)+8)
i=e<<16
if d<i{goto j
}
aC=c<<16
if aC<=d{goto k
}
l:V=0
a7=base.I64_extend_i32_s(l1)
bE=base.B2i32(l1<V)
if l1<V{goto m
}
v=a7
n:if v==0{goto o
}
a8=base.I64_extend_i32_s(i)
if i<0{goto p
}
a9=a8
q:bQ=base.I64_div_u_s(a9<<16+int64(uint64(v)>>1),v)
W=base.I32_wrap_i64(bQ)
r:if base.B2i32(i<0)^bE!=0{goto s
}
aD=W
t:if c==e{goto u
}
X=g-aD
Y=I-J
l=c-e
n=0
ba=base.I64_extend_i32_s(l)
bF=base.B2i32(l<n)
if l<n{goto v
}
w=ba
w:if w==0{goto x
}
bb=base.I64_extend_i32_s(Y)
if Y<0{goto y
}
bc=bb
z:bd=base.I64_extend_i32_s(X)
if X<0{goto A
}
be=bd
B:bR=base.I64_div_u_s(bc*be+int64(uint64(w)>>1),w)
Z=base.I32_wrap_i64(bR)
C:aa=0
aE=X>>31|1
if Y<aa{goto D
}
ab=aE
E:if l<n{goto F
}
aF=ab
G:if aF<0{goto H
}
aG=Z
I:ac=J<<16
ad=0
bf=base.I64_extend_i32_s(l1)
bG=base.B2i32(l1<ad)
if l1<ad{goto J
}
x=bf
K:if x==0{goto L
}
bg=base.I64_extend_i32_s(ac)
if ac<0{goto M
}
bh=bg
N:bS=base.I64_div_u_s(bh<<16+int64(uint64(x)>>1),x)
ae=base.I32_wrap_i64(bS)
O:if base.B2i32(ac<0)^bG!=0{goto P
}
aH=ae
Q:b=aG+aH
a: *_i32(a,uint32(l3))=b
as=l0<<1
at=0
bw=base.I64_extend_i32_s(as)
bL=base.B2i32(as<at)
if as<at{goto R
}
C=bw
S:if C==0{goto T
}
bx=base.I64_extend_i32_s(b)
if b<0{goto U
}
by=bx
V:bX=base.I64_div_u_s(by<<16+int64(uint64(C)>>1),C)
au=base.I32_wrap_i64(bX)
W:if base.B2i32(b<0)^bL!=0{goto X
}
aO=au
Y:aP=aO
goto f
g:d=f<<16
goto h
i:F=E<<16
G=0
aT=base.I64_extend_i32_s(l1)
bA=base.B2i32(l1<G)
if l1<G{goto Z
}
r=aT
aa:if r==0{goto ab
}
aU=base.I64_extend_i32_s(F)
if F<0{goto ac
}
aV=aU
ad:bM=base.I64_div_u_s(aV<<16+int64(uint64(r)>>1),r)
H=base.I32_wrap_i64(bM)
ae:if base.B2i32(F<0)^bA!=0{goto af
}
av=H
ag:b=av
goto a
Z:r=0-aT
goto aa
ab:H=2147483647
goto ae
ac:aV=0-aU
goto ad
af:av=G-H
goto ag
c:ap=aw<<16
aq=0
bt=base.I64_extend_i32_s(l1)
bK=base.B2i32(l1<aq)
if l1<aq{goto ah
}
B=bt
ai:if B==0{goto aj
}
bu=base.I64_extend_i32_s(ap)
if ap<0{goto ak
}
bv=bu
al:bW=base.I64_div_u_s(bv<<16+int64(uint64(B)>>1),B)
ar=base.I32_wrap_i64(bW)
am:if base.B2i32(ap<0)^bK!=0{goto an
}
aN=ar
ao:b=aN
goto a
d:af=0
bi=base.I64_extend_i32_s(l1)
bH=base.B2i32(l1<af)
if l1<af{goto ap
}
y=bi
aq:if y==0{goto ar
}
bj=base.I64_extend_i32_s(o)
if o<0{goto as
}
bk=bj
at:bT=base.I64_div_u_s(bk<<16+int64(uint64(y)>>1),y)
ag=base.I32_wrap_i64(bT)
au:if base.B2i32(o<0)^bH!=0{goto av
}
aI=ag
aw:if c==f{goto c
}
ah=g-aI
ai=aw-I
p=f-c
q=0
bl=base.I64_extend_i32_s(p)
bI=base.B2i32(p<q)
if p<q{goto ax
}
z=bl
ay:if z==0{goto az
}
bm=base.I64_extend_i32_s(ai)
if ai<0{goto aA
}
bn=bm
aB:bo=base.I64_extend_i32_s(ah)
if ah<0{goto aC
}
bp=bo
aD:bU=base.I64_div_u_s(bn*bp+int64(uint64(z)>>1),z)
aj=base.I32_wrap_i64(bU)
aE:ak=0
aJ=ah>>31|1
if ai<ak{goto aF
}
al=aJ
aG:if p<q{goto aH
}
aK=al
aI:if aK<0{goto aJ
}
aL=aj
aK:am=I<<16
an=0
bq=base.I64_extend_i32_s(l1)
bJ=base.B2i32(l1<an)
if l1<an{goto aL
}
A=bq
aM:if A==0{goto aN
}
br=base.I64_extend_i32_s(am)
if am<0{goto aO
}
bs=br
aP:bV=base.I64_div_u_s(bs<<16+int64(uint64(A)>>1),A)
ao=base.I32_wrap_i64(bV)
aQ:if base.B2i32(am<0)^bJ!=0{goto aR
}
aM=ao
aS:b=aL+aM
goto a
k:if f<<16<=d{goto c
}
o=aC
goto d
j:K=0
aW=base.I64_extend_i32_s(l1)
bB=base.B2i32(l1<K)
if l1<K{goto aT
}
s=aW
aU:if s==0{goto aV
}
aX=base.I64_extend_i32_s(h)
if h<0{goto aW
}
aY=aX
aX:bN=base.I64_div_u_s(aY<<16+int64(uint64(s)>>1),s)
L=base.I32_wrap_i64(bN)
aY:if base.B2i32(h<0)^bB!=0{goto aZ
}
ax=L
a0:if e==D{goto l
}
N=g-ax
O=J-E
j=e-D
k=0
aZ=base.I64_extend_i32_s(j)
bC=base.B2i32(j<k)
if j<k{goto a1
}
t=aZ
a2:if t==0{goto a3
}
a0=base.I64_extend_i32_s(O)
if O<0{goto a4
}
a1=a0
a5:a2=base.I64_extend_i32_s(N)
if N<0{goto a6
}
a3=a2
a7:bO=base.I64_div_u_s(a1*a3+int64(uint64(t)>>1),t)
P=base.I32_wrap_i64(bO)
a8:Q=0
ay=N>>31|1
if O<Q{goto a9
}
R=ay
ba:if j<k{goto bb
}
az=R
bc:if az<0{goto bd
}
aA=P
be:S=E<<16
T=0
a4=base.I64_extend_i32_s(l1)
bD=base.B2i32(l1<T)
if l1<T{goto bf
}
u=a4
bg:if u==0{goto bh
}
a5=base.I64_extend_i32_s(S)
if S<0{goto bi
}
a6=a5
bj:bP=base.I64_div_u_s(a6<<16+int64(uint64(u)>>1),u)
U=base.I32_wrap_i64(bP)
bk:if base.B2i32(S<0)^bD!=0{goto bl
}
aB=U
bm:b=aA+aB
goto a
aT:s=0-aW
goto aU
aV:L=2147483647
goto aY
aW:aY=0-aX
goto aX
aZ:ax=K-L
goto a0
a1:t=0-aZ
goto a2
a3:P=2147483647
goto a8
a4:a1=0-a0
goto a5
a6:a3=0-a2
goto a7
a9:R=Q-ay
goto ba
bb:az=Q-R
goto bc
bd:aA=k-P
goto be
bf:u=0-a4
goto bg
bh:U=2147483647
goto bk
bi:a6=0-a5
goto bj
bl:aB=T-U
goto bm
m:v=0-a7
goto n
o:W=2147483647
goto r
p:a9=0-a8
goto q
s:aD=V-W
goto t
u:o=c<<16
goto d
v:w=0-ba
goto w
x:Z=2147483647
goto C
y:bc=0-bb
goto z
A:be=0-bd
goto B
D:ab=aa-aE
goto E
F:aF=aa-ab
goto G
H:aG=n-Z
goto I
J:x=0-bf
goto K
L:ae=2147483647
goto O
M:bh=0-bg
goto N
P:aH=ad-ae
goto Q
ap:y=0-bi
goto aq
ar:ag=2147483647
goto au
as:bk=0-bj
goto at
av:aI=af-ag
goto aw
ax:z=0-bl
goto ay
az:aj=2147483647
goto aE
aA:bn=0-bm
goto aB
aC:bp=0-bo
goto aD
aF:al=ak-aJ
goto aG
aH:aK=ak-al
goto aI
aJ:aL=q-aj
goto aK
aL:A=0-bq
goto aM
aN:ao=2147483647
goto aQ
aO:bs=0-br
goto aP
aR:aM=an-ao
goto aS
ah:B=0-bt
goto ai
aj:ar=2147483647
goto am
ak:bv=0-bu
goto al
an:aN=aq-ar
goto ao
R:C=0-bw
goto S
T:au=2147483647
goto W
U:by=0-bx
goto V
X:aO=at-au
goto Y
}
func Fn31670(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,c,t,u,v,k,w,x,y,z,A,B,C,l,D,E int32
var b,F,G,H,I,J,K,h,L,N,O,P,Q,R,n,e int32
var S,T,o,p,U,i,V,W,d int32
var X,Y,q,Z int64
var g,r,s,j float64
_,_=z,S
f=m.G0
c=f+ -64
m.G0=c
*_i32(a,uint32(c)+12)=0
t=Fn35390(m,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l2))
if 0<v{goto c
}
k=0
*_u8(a,uint32(c)+24)=uint8(k)
*_i32(a,uint32(c)+20)=k
*_i32(a,uint32(c)+16)=25833332
w=Fn34402(m,f+-36,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn31671(m,t,f+-48,0,f+-52,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c)+16)=25833332
z=Fn34397(m,w)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l2))
if 0<B{goto c
}
C= *_i32(a,uint32(c)+12)
l= *_i32(a,uint32(C)+16)
D= *_i32(a,uint32(l))
E= *_i32(a,uint32(D)+12)
b=m.T0[E].(func(*base.Module,int32)int32)(m,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(c)+12)
Fn34825(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if b!=0{goto e
}
*_i32(a,uint32(l2))=7
c:if l0!=0{goto f
}
g:d=0
b:m.G0=c- -64
return d
a:return 0
e:if l0!=0{goto h
}
i:R=m.G0
n=16
e=R-n
m.G0=e
S=Fn37732(m,e)
a=m.M
X= *_i64(a,uint32(e))
Y= *_i64(a,uint32(e)+8)
m.G0=e+n
q=1000
Z=base.I64_div_s(Y,q)
g=base.F64_convert_i64_s(X*q+Z)
T= *_i32(a,uint32(l2))
if 0<T{d=b
goto b
}
r=float64(1.838821689216e+17)
if base.F64_gt(g,r)!=0{goto j
}
s=float64(-1.84303902528e+17)
if base.F64_lt(g,s)!=0{goto k
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(g)&9223372036854775807){goto l
}
U=int32(*_u8(a,uint32(b)+140))
i=U
j=g
d: *_f64(a,uint32(b)+128)=j
V=i&240|9
*_u8(a,uint32(b)+140)=uint8(V)
base.MemoryFill(m,b+4,int32(0),int32(120))
W=2
*_u8(a,uint32(b)+124)=uint8(W)
d=b
goto b
f:I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(I)+4)
m.T0[J].(func(*base.Module,int32))(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto g
h:h= *_i32(a,uint32(b)+136)
if h!=0{goto m
}
n: *_i32(a,uint32(b)+136)=l0
P=int32(*_u8(a,uint32(b)+140))
Q=P&253
*_u8(a,uint32(b)+140)=uint8(Q)
goto i
m:L= *_i32(a,uint32(h))
N= *_i32(a,uint32(L)+4)
m.T0[N].(func(*base.Module,int32))(m,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto n
l: *_i32(a,uint32(l2))=1
d=b
goto b
j:o=int32(*_u8(a,uint32(b)+140))
if o&16!=0{i=o
j=r
goto d
}
*_i32(a,uint32(l2))=1
d=b
goto b
k:p=int32(*_u8(a,uint32(b)+140))
if p&16!=0{i=p
j=s
goto d
}
*_i32(a,uint32(l2))=1
d=b
goto b
}
func Fn31912(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=b,d,f,h,j,l,o,q,s,u,w,y,A,C,E,G
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=I,K,N,P,R,T,V,X,Z,ab,ad,af,ah,aj,al,an
*_i32(a,uint32(l0)+1852)=25857024
*_i32(a,uint32(l0))=25857168
b=Fn35521(m,l0+2048)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+1984)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+1920)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn35521(m,l0+1856)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+1588)=25857024
j=Fn35521(m,l0+1784)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn35521(m,l0+1720)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn35521(m,l0+1656)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn35521(m,l0+1592)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+1324)=25857024
s=Fn35521(m,l0+1520)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn35521(m,l0+1456)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn35521(m,l0+1392)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn35521(m,l0+1328)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+1060)=25857024
A=Fn35521(m,l0+1256)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn35521(m,l0+1192)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn35521(m,l0+1128)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn35521(m,l0+1064)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+796)=25857024
I=Fn35521(m,l0+992)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn35521(m,l0+928)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn35521(m,l0+864)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn35521(m,l0+800)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l0)+532)=25857024
R=Fn35521(m,l0+728)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn35521(m,l0+664)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn35521(m,l0+600)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn35521(m,l0+536)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l0)+268)=25857024
Z=Fn35521(m,l0+464)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn35521(m,l0+400)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn35521(m,l0+336)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn35521(m,l0+272)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+4)=25857024
ah=Fn35521(m,l0+200)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn35521(m,l0+136)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn35521(m,l0+72)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn35521(m,l0+8)
a=m.M
ao=m.ExcPending
if ao==0{return l0
}
a:return 0
}
func Fn32331(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,c,b,t,u,f,g,v,L,w,h,x,i,y,N int32
var O,z,P,j,A,d,k,B,C,D,l,n,E,Q,F,e int32
var G,H,o,R,S,T,p,I,J,K,q int32
r=0
s= *_i32(a,uint32(l0)+188)
c=r
b=r
g:if c!=0{goto h
}
f=0
i:g=s+16+f<<4
v=f
j:L= *_i32(a,uint32(g))
w=1
h=v+w
switch L-w{case 0:goto c
default:g=g+16
v=h
goto j
case 4:goto k
}
b:return q
l:K=0
*_i32(a,uint32(l0)+216)=K
q=K
goto b
h:t= *_i32(a,uint32(s+c<<4)+12)
if c<t{goto m
}
u=c
n:f=u
goto i
m:u=t
goto n
d:goto l
o:c=h
b=b+1
goto g
c:x=0
*_i32(a,uint32(l1))=x
i= *_i32(a,uint32(l0)+212)
if i==x{goto p
}
O= *_i32(a,uint32(l0)+216)
if b<=O{A=i
goto q
}
z=Fn34279(m,i,b<<2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if z==0{goto d
}
*_i32(a,uint32(l0)+216)=b
j=z
r: *_i32(a,uint32(l0)+212)=j
A=j
q:d=0
k=A
s:B= *_i32(a,uint32(l0)+188)
if d!=0{goto t
}
l=0
u:n=B+l<<4+16
E=l
v:Q= *_i32(a,uint32(n))
F=1
e=E+F
switch Q-F{case 0:q=k
goto b
default:n=n+16
E=e
goto v
case 4:goto w
}
k:if-2<h-1{goto o
}
goto c
p: *_i32(a,uint32(l0)+216)=b
y=Fn34278(m,b<<2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if y!=0{j=y
goto r
}
goto d
a:return 0
t:C= *_i32(a,uint32(B+d<<4)+12)
if d<C{goto x
}
D=d
y:l=D
goto u
x:D=C
goto y
w:if e-1< -1{q=k
goto b
}
G=0
H= *_i32(a,uint32(l0)+244)
if H==G{p=G
goto e
}
o=Fn35250(m,H,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if o!=0{goto z
}
f:p=0
e:I= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=I+1
J= *_i32(a,uint32(l0)+212)
*_i32(a,uint32(J+I<<2))=p
d=e
k=J
goto s
z:S=Fn15043(m,o,25842296,25852404,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{p=o
goto e
}
goto f
goto f
}
func Fn34444(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
b=m.G0
c=m.G4
if b-c<65536{goto e
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l11))
if 0<e{goto b
}
if 11<l1{goto c
}
if 5<l3{goto c
}
if l5<4{goto f
}
c: *_i32(a,uint32(l11))=1
g:H=m.G0
m.G0=H+32
return
e:base.Wasm_trap_unreachable()
for{}
b:goto g
f:if 0<l1{goto h
}
i:if 0<l3{goto j
}
k:if 0<l5{goto l
}
m:if 0<l7{goto n
}
o:if l9<=0{goto b
}
E= *_i32(a,uint32(l10))
F= *_i32(a,uint32(E)+8)
m.T0[F].(func(*base.Module,int32,int32,int32))(m,l10,l8,l9)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
h:f= *_i32(a,uint32(l10))
g= *_i32(a,uint32(f)+8)
m.T0[g].(func(*base.Module,int32,int32,int32))(m,l10,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto i
}
a:return
j:i= *_i32(a,uint32(l10))
j= *_i32(a,uint32(i)+8)
m.T0[j].(func(*base.Module,int32,int32,int32))(m,l10,9155648,1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l10))
n= *_i32(a,uint32(l)+8)
m.T0[n].(func(*base.Module,int32,int32,int32))(m,l10,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto k
l:p= *_i32(a,uint32(l10))
q= *_i32(a,uint32(p)+8)
m.T0[q].(func(*base.Module,int32,int32,int32))(m,l10,9155648,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l10))
t= *_i32(a,uint32(s)+8)
m.T0[t].(func(*base.Module,int32,int32,int32))(m,l10,l4,l5)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto m
n:if l5==0{goto p
}
d:y= *_i32(a,uint32(l10))
z= *_i32(a,uint32(y)+8)
m.T0[z].(func(*base.Module,int32,int32,int32))(m,l10,9155648,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l10))
C= *_i32(a,uint32(B)+8)
m.T0[C].(func(*base.Module,int32,int32,int32))(m,l10,l6,l7)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto o
p:v= *_i32(a,uint32(l10))
w= *_i32(a,uint32(v)+8)
m.T0[w].(func(*base.Module,int32,int32,int32))(m,l10,9155648,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
goto d
}
func Fn34461(m*base.Module,l0 int32,l1 int32){a:=m.M
var aL,aM,aN,S,x,aO,T,c,aP,U,y,aQ,V,d,z,W int32
var aR,A,X,Y,Z,B,aa,e,aS,ab,ac,f,g,ad,C,aT int32
var ae,h,aU,af,D,aV,ag,i,E,ah,aW,F,ai,aj,ak,G int32
var al,j,aX,am,an,k,l,ao,n,ap,H,aq,ar,as,o,b int32
var at,p,aY,au,I,aZ,av,q,J,aw,a0,K,ax,ay,az,L int32
var aA,r,a1,aB,aC,s,N,t,u,O,a2,P,aD,a3,aE,aF int32
var a4,aG,v,w,Q,a5,R,aH,a6,aI,aJ,a7,aK int32
_=aM
if l0==0{goto g
}
aM=Fn35527(m,l1,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
S=64
x=0
aO= *_i32(a,uint32(l1)+8)
T=int32(*_i16(a,uint32(l1)+4))
if T<x{goto h
}
c=T>>5
i:aP= *_i32(a,uint32(l1)+16)
U=int32(*_u16(a,uint32(l1)+4))
if U&2!=0{goto j
}
y=aP
k:aQ= *_i32(a,uint32(l1)+8)
V=base.I32_extend16_s(U)
if V<0{goto l
}
d=V>>5
m:if x<d{goto n
}
z=d
o:W=0
aR=m.G0
A=aR-16
m.G0=A
*_u16(a,uint32(A)+14)=uint16(S)
X=d-z
if c<X{goto p
}
Y=X
q:Z=0
if Z<=c{goto r
}
B=Z
s:if B<=0{f=W
goto b
}
aa=B<<1
e=y+z<<1
t:aS=int32(*_u16(a,uint32(e)))
if S==aS{goto u
}
ab=2
ac=aa-ab
if ac!=0{aa=ac
e=e+ab
goto t
}
f=W
b:m.G0=A+16
if f!=0{goto v
}
g= -1
w:ad=46
C=0
aT= *_i32(a,uint32(l1)+8)
ae=int32(*_i16(a,uint32(l1)+4))
if ae<C{goto x
}
h=ae>>5
y:aU= *_i32(a,uint32(l1)+16)
af=int32(*_u16(a,uint32(l1)+4))
if af&2!=0{goto z
}
D=aU
A:aV= *_i32(a,uint32(l1)+8)
ag=base.I32_extend16_s(af)
if ag<0{goto B
}
i=ag>>5
C:if C<i{goto D
}
E=i
E:ah=0
aW=m.G0
F=aW-16
m.G0=F
*_u16(a,uint32(F)+14)=uint16(ad)
ai=i-E
if h<ai{goto F
}
aj=ai
G:ak=0
if ak<=h{goto H
}
G=ak
I:if G<=0{k=ah
goto c
}
al=G<<1
j=D+E<<1
J:aX=int32(*_u16(a,uint32(j)))
if ad==aX{goto K
}
am=2
an=al-am
if an!=0{al=an
j=j+am
goto J
}
k=ah
c:m.G0=F+16
if k!=0{goto L
}
l= -1
M:ao= *_i32(a,uint32(l1)+8)
n=int32(*_i16(a,uint32(l1)+4))
if l<g{goto N
}
ap=g
O:if l<0{goto P
}
H=ap
Q:if 0<=H{goto R
}
aq=n>>5
if n<0{goto S
}
ar=aq
T:as=aq
o=ar
U:b=0
at=95
if n<b{goto V
}
p=as
W:aY= *_i32(a,uint32(l1)+16)
au=int32(*_u16(a,uint32(l1)+4))
if au&2!=0{goto X
}
I=aY
Y:aZ= *_i32(a,uint32(l1)+8)
av=base.I32_extend16_s(au)
if av<0{goto Z
}
q=av>>5
aa:if b<q{goto ab
}
J=q
ac:aw=0
a0=m.G0
K=a0-16
m.G0=K
*_u16(a,uint32(K)+14)=uint16(at)
ax=q-J
if p<ax{goto ad
}
ay=ax
ae:az=0
if az<=p{goto af
}
L=az
ag:if L<=0{s=aw
goto d
}
aA=L<<1
r=I+J<<1
ah:a1=int32(*_u16(a,uint32(r)))
if at==a1{goto ai
}
aB=2
aC=aA-aB
if aC!=0{aA=aC
r=r+aB
goto ah
}
s=aw
d:m.G0=K+16
if s!=0{goto aj
}
N= -1
ak:if N<0{goto al
}
t=N
am:if 0<t{goto an
}
v=b
ao:if v<o{goto ap
}
aq:return
g:Fn35503(m,l1)
a=m.M
aL=m.ExcPending
if aL==0{return
}
a:return
h:c=aO
goto i
j:y=l1+6
goto k
l:d=aQ
goto m
n:z=x
goto o
p:Y=c
goto q
r:B=Y
goto s
u:f=e
goto b
v:g=(f-y)>>1
goto w
x:h=aT
goto y
z:D=l1+6
goto A
B:i=aV
goto C
D:E=C
goto E
F:aj=h
goto G
H:G=aj
goto I
K:k=j
goto c
L:l=(k-D)>>1
goto M
N:ap=l
goto O
P:H=g
goto Q
R:as=n>>5
o=H
goto U
S:ar=ao
goto T
V:p=ao
goto W
X:I=l1+6
goto Y
Z:q=aZ
goto aa
ab:J=b
goto ac
ad:ay=p
goto ae
af:L=ay
goto ag
ai:s=r
goto d
aj:N=(s-I)>>1
goto ak
al:t=o
goto am
an:u=b
O=0
ar:a2= *_i32(a,uint32(l1)+8)
P=int32(*_i16(a,uint32(l1)+4))
if P<0{goto as
}
aD=P>>5
at:if uint32(aD)<=uint32(u){goto e
}
a3= *_i32(a,uint32(l1)+16)
if P&2!=0{goto au
}
aE=a3
av:aF=int32(*_u16(a,uint32(aE+O)))
if 25<uint32((aF-65)&65535){goto e
}
Fn35556(m,l1,u,(aF|32)&65535)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
e:aG=u+1
if t!=aG{u=aG
O=O+2
goto ar
}
v=t
goto ao
as:aD=a2
goto at
au:aE=l1+6
goto av
ap:w=v
Q=v<<1
aw:a5= *_i32(a,uint32(l1)+8)
R=int32(*_i16(a,uint32(l1)+4))
if R<0{goto ax
}
aH=R>>5
ay:if uint32(aH)<=uint32(w){goto f
}
a6= *_i32(a,uint32(l1)+16)
if R&2!=0{goto az
}
aI=a6
aA:aJ=int32(*_u16(a,uint32(aI+Q)))
if 25<uint32((aJ-97)&65535){goto f
}
Fn35556(m,l1,w,(aJ-32)&65535)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
f:aK=w+1
if o!=aK{w=aK
Q=Q+2
goto aw
}
goto aq
ax:aH=a5
goto ay
az:aI=l1+6
goto aA
}
func Fn34563(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var F,c,d,G,k,r,H,I,s,t,e,h,J,K,l,L int32
var u,N,v,w,p,x,y,O,q,z,A,P,B,Q,C,R int32
var D,S,n,i,b,o,T,j,f,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,E,g int32
F= *_i32(a,uint32(l6))
if 0<F{goto h
}
if uint32(l2)<=uint32(l1){g=l1
goto a
}
c=l1
d:d=int32(*_u16(a,uint32(c)))
if l3!=0{goto i
}
j:k=c+2
if d&63488!=55296{goto k
}
if d&1024!=0{goto b
}
if l2==k{goto b
}
s=int32(*_u16(a,uint32(k)))
if s&64512!=56320{goto b
}
t=c+4
e=d<<10+s-56613888
h= *_i32(a,uint32(l0)+32)
J= *_i32(a,uint32(h)+16)
if J<=e{goto l
}
l= *_i32(a,uint32(h))
L=int32(*_u8(a,uint32(h)+22))
if L!=0{goto m
}
u=2040
n:N=int32(*_u16(a,uint32(l+e>>14<<1+u)))
v=int32(*_i16(a,uint32(l+int32(uint32(e)>>8)&62+N<<1)))
w=v&65535
p=int32(uint32(e)>>4)
x=p&31
if 0<=v{goto o
}
q=1
z=2
A=l+w&32767<<(uint(q)%32)+p&24<<(uint(q)%32)+int32(uint32(x)>>(uint(z)%32))&6
P=int32(*_u16(a,uint32(A)))
B=p&7<<(uint(q)%32)
Q=int32(*_u16(a,uint32(A+B)+2))
C=P<<(uint(B+z)%32)&196608|Q
p:R= *_i32(a,uint32(l0)+32)
n=R
i=e
b=t
o=C+e&15
c:T= *_i32(a,uint32(n)+4)
j=int32(*_u16(a,uint32(T+o<<1)))
if l3!=0{goto q
}
Z=Fn34562(m,l0,i,j&65535,l5,l6)
a=m.M
aa=m.ExcPending
if aa!=0{goto e
}
if Z!=0{goto f
}
return 0
h:return 0
a:return g
r:g=b
goto a
i:G=int32(*_u16(a,uint32(l0)+6))
if uint32(d)<uint32(G){g=c
goto a
}
goto j
k:r= *_i32(a,uint32(l0)+32)
H= *_i32(a,uint32(r))
I=int32(*_u16(a,uint32(H+int32(uint32(d)>>5)&2046)))
n=r
i=d
b=k
o=I+d&63
goto c
b:D= *_i32(a,uint32(l0)+32)
S= *_i32(a,uint32(D)+12)
n=D
i=d
b=k
o=S-1
goto c
l:K= *_i32(a,uint32(h)+12)
n=h
i=e
b=t
o=K-2
goto c
m:u=128
goto n
o:y=1
O=int32(*_u16(a,uint32(l+x<<(uint(y)%32)+w<<(uint(y)%32))))
C=O
goto p
f:if uint32(b)<uint32(l2){c=b
goto d
}
goto r
s:if j&1==0{goto f
}
if l4==0{goto t
}
if f==1{goto u
}
ab=int32(*_u16(a,uint32(l0)+22))
if uint32(f)<uint32(ab){goto g
}
ac=int32(*_u16(a,uint32(l0)+26))
if uint32(ac)<=uint32(f){goto g
}
E=base.B2i32(uint32(j&6)<3)
v:if E!=0{goto w
}
if uint32(b)<uint32(l2){c=b
goto d
}
g=b
goto a
q:f=j&65535
U=int32(*_u16(a,uint32(l0)+18))
if uint32(f)<uint32(U){g=c
goto a
}
V=int32(*_u16(a,uint32(l0)+22))
if uint32(V)<=uint32(f){goto x
}
y:X=Fn34562(m,l0,i,f,l5,l6)
a=m.M
Y=m.ExcPending
if Y!=0{goto e
}
if X!=0{goto s
}
return 0
x:W=int32(*_u16(a,uint32(l0)+26))
if uint32(f)<uint32(W){g=c
goto a
}
goto y
e:return 0
t:return b
u:return b
g:ad= *_i32(a,uint32(l0)+36)
ae=int32(*_u16(a,uint32(ad+j&65534)))
E=base.B2i32(uint32(ae)<512)
goto v
w:return b
}
func Fn34573(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,b,e,f,n,P,o,p,Q,q,R,S,T,r,U,s int32
var t,V,u,v,W,w,x,c,X,Y,y,z,A,h,Z,aa int32
var g,ab,B,ac,C,D,i,E,F,ad,j,G,H,ae,I,af int32
var J,K,ag,L,ah,ai,aj,ak,al,d,am,an,N,ao,O,ap int32
var aq,k int32
l=1
if l1==l2{k=l
goto c
}
b=int32(*_i8(a,uint32(l1)))
e=b&255
if 0<=b{d=e
goto b
}
f=l1+1
if f==l2{goto a
}
if 4294967264<=uint32(b){goto d
}
if uint32(b)<4294967234{goto a
}
ag=int32(*_u8(a,uint32(f)))
L=(ag^ -128)&255
if 63<uint32(L){goto a
}
ah= *_i32(a,uint32(l0)+32)
ai= *_i32(a,uint32(ah))
aj=int32(*_u16(a,uint32(ai+e&31<<1)))
d=aj+L
b:am= *_i32(a,uint32(l0)+32)
an= *_i32(a,uint32(am)+4)
N=int32(*_u16(a,uint32(an+d<<1)))
ao=int32(*_u16(a,uint32(l0)+18))
if uint32(N)<uint32(ao){k=l
goto c
}
O=N&65535
ap=int32(*_u16(a,uint32(l0)+22))
aq=int32(*_u16(a,uint32(l0)+26))
k=base.B2i32(uint32(ap)<=uint32(O))&base.B2i32(uint32(O)<uint32(aq))
c:return k
a:ak= *_i32(a,uint32(l0)+32)
al= *_i32(a,uint32(ak)+12)
d=al-1
goto b
d:if uint32(b)<=4294967279{goto e
}
if 4294967284<uint32(b){goto a
}
r=int32(*_u8(a,uint32(f)))
U=int32(*_i8(a,uint32(int32(uint32(r)>>4))+uint32(_consts[182])))
s=e-240
if int32(uint32(U)>>(uint(s)%32))&1==0{goto a
}
t=l1+2
if t==l2{goto a
}
V=int32(*_u8(a,uint32(t)))
u=V^ -128
if 63<uint32(u&255){goto a
}
v=l1+3
if v==l2{goto a
}
W=int32(*_u8(a,uint32(v)))
w=W^ -128
if 63<uint32(w&255){goto a
}
x=r&63|s<<6
c= *_i32(a,uint32(l0)+32)
X=int32(*_u16(a,uint32(c)+20))
if uint32(X)<=uint32(x){goto f
}
y=255
z=w&y
A=x<<12
h=u&y<<6|z|A
Z= *_i32(a,uint32(c)+16)
if Z<=h{goto g
}
g= *_i32(a,uint32(c))
ab=int32(*_u8(a,uint32(c)+22))
if ab!=0{goto h
}
B=2040
i:ac=int32(*_u16(a,uint32(g+A>>14<<1+B)))
C=int32(*_i16(a,uint32(g+int32(uint32(h)>>8)&62+ac<<1)))
D=C&65535
i=int32(uint32(h)>>4)
E=i&31
if 0<=C{goto j
}
j=1
G=2
H=g+D&32767<<(uint(j)%32)+i&24<<(uint(j)%32)+int32(uint32(E)>>(uint(G)%32))&6
ae=int32(*_u16(a,uint32(H)))
I=i&7<<(uint(j)%32)
af=int32(*_u16(a,uint32(H+I)+2))
J=ae<<(uint(I+G)%32)&196608|af
k:K=J+z&15
l:d=K
goto b
e:n=e&15
P=int32(*_u8(a,uint32(n)+uint32(_consts[181])))
o=int32(*_u8(a,uint32(f)))
if int32(uint32(P)>>(uint(int32(uint32(o)>>5))%32))&1==0{goto a
}
p=l1+2
if p==l2{goto a
}
Q=int32(*_u8(a,uint32(p)))
q=(Q^ -128)&255
if 63<uint32(q){goto a
}
R= *_i32(a,uint32(l0)+32)
S= *_i32(a,uint32(R))
T=int32(*_u16(a,uint32(S+n<<7+o&63<<1)))
d=T+q
goto b
f:Y= *_i32(a,uint32(c)+12)
d=Y-2
goto b
g:aa= *_i32(a,uint32(c)+12)
K=aa-2
goto l
h:B=128
goto i
j:F=1
ad=int32(*_u16(a,uint32(g+E<<(uint(F)%32)+D<<(uint(F)%32))))
J=ad
goto k
}
func Fn35069(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var K,u,L,b,c,N,O,P,l,g,Q,R,S,T,v,U int32
var V,w,n,x,W,y,X,Y,Z,o,h,p,e,i,z,A int32
var B,C,q,d,r,f,D,s,E,F,j,k,G,H,aa,I int32
var ab,J,t int32
var ac,ad,ae int64
K=l3
u=0
L=m.G0
b=L-256
m.G0=b
c=Fn34278(m,84)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i32(a,uint32(l0)+8)=c
if c!=0{goto f
}
*_i32(a,uint32(l2))=7
a:m.G0=b+256
return
b:return
f:O= *(*int32)(unsafe.Add(a,_consts[183]))
*_i32(a,uint32(b)+24)=O
ac= *(*int64)(unsafe.Add(a,_consts[184]))
*_i64(a,uint32(b)+16)=ac
ad= *(*int64)(unsafe.Add(a,_consts[185]))
*_i64(a,uint32(b)+8)=ad
ae= *(*int64)(unsafe.Add(a,_consts[186]))
*_i64(a,uint32(b))=ae
base.MemoryFill(m,c,int32(0),int32(84))
P=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(b)+8)=uint8(P)
l=u
g=u
g:Q= *_i32(a,uint32(l2))
if 0<Q{goto d
}
if int32(1)<<(uint(l)%32)&63104==0{goto h
}
i:v=l+1
if v!=20{l=v
g=g+4
goto g
}
U= *_i32(a,uint32(l2))
if 0<U{goto d
}
V=int32(*_u8(a,uint32(l1)+8))
if V==0{goto j
}
d:w= *_i32(a,uint32(l0)+8)
if w==0{goto a
}
n=0
k:x= *_i32(a,uint32(w+n))
if x!=0{goto l
}
m:y=n+4
if y!=80{n=y
goto k
}
X=int32(*_u8(a,uint32(l0)+34))
if X!=0{goto a
}
Y= *_i32(a,uint32(l0)+8)
Fn34280(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
*_i32(a,uint32(l0)+8)=0
goto a
j: *_u8(a,uint32(c)+80)=uint8(K)
o=0
h= *_i32(a,uint32(l1)+24)
if h==o{t=o
goto e
}
p=int32(*_i8(a,uint32(h)))
if p==0{t=o
goto e
}
e=8685314
i=26233604
n:z=int32(*_u8(a,uint32(e)))
if p&255==z{goto o
}
if p<base.I32_extend8_s(z){goto p
}
q:J= *_i32(a,uint32(i+4))
if J!=0{e=J
i=i+8
goto n
}
p:t=1
e: *_u8(a,uint32(c)+81)=uint8(t)
goto a
h:R= *_i32(a,uint32(g)+uint32(_consts[187]))
S=Fn35033(m,R,b+32,b,l2)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
*_i32(a,uint32(g+c))=S
goto i
l:Fn35031(m,x)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto m
o:A=Fn37997(m,e)
a=m.M
if A==0{goto r
}
B=int32(*_u8(a,uint32(e)))
if B==0{goto s
}
C=1
q=e+C
d=h
r=A-C
f=B
t:D=int32(*_u8(a,uint32(d)))
if f!=D{j=d
k=f
goto c
}
if D==0{j=d
k=f
goto c
}
if r==0{j=d
k=f
goto c
}
s=1
E=d+s
F=int32(*_u8(a,uint32(q)))
if F!=0{q=q+s
d=E
r=r-s
f=F
goto t
}
j=E
k=0
c:G=j
H=k
u:aa=int32(*_u8(a,uint32(G)))
I=H-aa
v:if I!=0{goto q
}
ab=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(c)+81)=uint8(ab)
goto a
r:I=0
goto v
s:G=h
H=0
goto u
}
func Fn35214(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,d,b,n,L,e,w,x,o,N,f,y,z,p,A,B int32
var q,g,r,h,C,i,O,j,D,E,k,F,G,s,H,t int32
var I,P,u,v,c,Q,R,J,K int32
l=0
d= *_i32(a,uint32(l0)+8)
if d!=0{goto d
}
P= *_i32(a,uint32(l0)+4)
u=P
b:return u
a: *_i32(a,uint32(l2))= -1
c= *_i32(a,uint32(n+v<<3)+4)
if c!=0{goto e
}
K=0
f:return K
d:b= *_i32(a,uint32(d))
if b==0{goto g
}
n=d+8
L= *_i32(a,uint32(n))
e=0
h:w=e+1
x=int32(*_u8(a,uint32(e+L)))
o=int32(*_u8(a,uint32(e+l1)))
if o==0{goto i
}
if o==x{e=w
goto h
}
i:if o==x{v=l
goto a
}
N= *_i32(a,uint32(d+b<<3))
f=0
j:y=f+1
z=int32(*_u8(a,uint32(f+N)))
p=int32(*_u8(a,uint32(f+l1)))
if p==0{goto k
}
if p==z{f=y
goto j
}
k:A=b-1
if p!=z{goto l
}
if 0<b{v=A
goto a
}
return 0
g:return 0
l:if b<3{u=l
goto b
}
B=1
q=B
g=y-B
r=A
h=w-1
m:if h<g{goto n
}
C=g
o:i=int32(uint32(q+r)>>1)
O= *_i32(a,uint32(n+i<<3))
j=C
p:D=j+1
E=int32(*_u8(a,uint32(j+O)))
k=int32(*_u8(a,uint32(j+l1)))
if k==0{goto q
}
if k==E&255{j=D
goto p
}
q:F=D-1
G=E&255
if uint32(k)<uint32(G){goto r
}
if G==k{goto s
}
s=i+1
H=g
t=r
I=F
t:if s<t{q=s
g=H
r=t
h=I
goto m
}
u=l
goto b
n:C=h
goto o
r:s=q
H=F
t=i
I=h
goto t
s:v=i
goto a
e:Q=int32(*_u8(a,uint32(c)+2))
if Q==218{goto u
}
c:J=c+8
v:K=J
goto f
u:R=int32(*_u8(a,uint32(c)+3))
if R==39{J=c
goto v
}
goto c
goto c
}
func Fn35375(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,y,T,z,U,V,W,b,X,h,A,c,Y,i,Z,B int32
var j,k,C,d,l,n,D,E,o,p,F,G,H,e,q,I int32
var aa,J,r,s,K,L,t,N,O,P,f,u,g,Q,v,R int32
var w,S,ab int32
if l0<64976{goto c
}
x=30
if uint32(l0)<65008{c=x
goto a
}
if 1114111<uint32(l0){goto c
}
y=65534
if l0&y==y{c=x
goto a
}
c:if uint32(l0)<=55295{goto e
}
if uint32(l0)<=65535{goto f
}
if 1114111<uint32(l0){b=4756
goto b
}
V=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[188])))
W=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+V<<1)+uint32(_consts[189])))
b=l0&31+W<<2
b:X=int32(*_u16(a,uint32(b<<1)+uint32(_consts[189])))
h=X&31
if h==18{goto g
}
if 32<uint32(h){i=8707918
goto h
}
c=h
a:Y= *_i32(a,uint32(c<<2)+uint32(_consts[190]))
i=Y
h:if l2!=0{goto i
}
j=l1
k=0
j:C=int32(*_u8(a,uint32(i)))
if C!=0{goto k
}
e=j
q=k
I=3
l:if q&65535!=0{goto m
}
r=e
s=0
n:if l0!=0{goto o
}
f=4
p:if s&65535==0{goto d
}
u=l0
g=f
Q=s
q:v=u&15
if uint32(v)<10{goto r
}
R=v+55
s: *_u8(a,uint32(g+(r-1)))=uint8(R)
w=Q-1
S=u>>4
if base.B2i32(S==0)&base.B2i32(g<2)!=0{goto t
}
if w&65535!=0{u=S
g=g-1
Q=w
goto q
}
t:if w&65535==0{goto d
}
ab=62
*_u8(a,uint32(r+f))=uint8(ab)
d:return(f+I)&65535
e:T=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[189])))
b=l0&31+T<<2
goto b
f:if uint32(l0)<56320{goto u
}
z=0
v:U=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+z)+uint32(_consts[189])))
b=l0&31+U<<2
goto b
u:z=640
goto v
g:if l0&-1024==55296{goto w
}
A=32
x:c=A
goto a
w:A=31
goto x
i:Z=60
*_u8(a,uint32(l1))=uint8(Z)
B=1
j=l1+B
k=l2-B
goto j
k:d=j
l=k
n=1
D=C
y:if l&65535!=0{goto z
}
o=d
p=0
A:F=1
G=n+F
H=int32(*_u8(a,uint32(i+G&65535-F)))
if H!=0{d=o
l=p
n=G
D=H
goto y
}
e=o
q=p
I=n+3
goto l
z: *_u8(a,uint32(d))=uint8(D)
E=1
o=d+E
p=l-E
goto A
m:aa=45
*_u8(a,uint32(e))=uint8(aa)
J=1
r=e+J
s=q-J
goto n
o:K=0
L=l0
B:t=K+1
N=L>>4
if N!=0{K=t
L=N
goto B
}
O=4
if uint32(t)<=uint32(O){goto C
}
P=t
D:f=P
goto p
C:P=O
goto D
r:R=v|48
goto s
}
func Fn36010(m*base.Module,l0 int32,l1 int32){a:=m.M
var bG,b,bH,bI,aH,aa,aI,ab,d,e,ac,bJ,bK,aJ,aK,aL int32
var A,B,bL,bM,bN,aM,ad,aN,ae,f,g,af,bO,bP,aO,aP int32
var aQ,C,D,bQ,bR,bS,aR,ag,aS,ah,h,i,ai,bT,bU,aT int32
var aU,aV,E,F,bV,bW,bX,aW,aj,aX,ak,j,k,al,bY,bZ int32
var aY,aZ,a0,G,H,b0,b1,b2,I,a1,am,a2,an,l,n,ao int32
var b3,b4,a3,a4,a5,J,K,b5,b6,b7,a6,ap,a7,aq,o,p int32
var ar,b8,b9,a8,a9,ba,L,N,ca,cb,cc,bb,as,bc,at,q int32
var r,au,cd,ce,bd,be,bf,O,P,cf,cg,ch,bg,av,bh,aw int32
var s,t,ax,ci,cj,bi,bj,bk,Q,R,ck,cl,cm,c,cn,co int32
var bl,cp,S,bm,bn,cq,bo,bp,cr,bq,cs,ct,cu,cv,T,br int32
var bs,ay,u,v,az,cw,cx,bt,bu,bv,U,V,cy,cz,cA,bw int32
var aA,bx,aB,w,x,aC,cB,cC,by,bz,bA,W,X,cD,cE,cF int32
var bB,aD,bC,aE,y,z,aF,cG,cH,bD,bE,bF,Y,Z,cI,cJ int32
var cK,aG int32
_,_,_=bH,cn,cu
bG=m.G0
b=bG-16
m.G0=b
switch l0-24576{case 0,6,26:goto B
default:case 2,3,4,5,8,9,14,16,18,25:goto C
case 7,27:goto D
case 11:goto E
}
a:m.G0=b+16
return
E:T=0
br=8926596
bs=int32(*_u8(a,uint32(l1)))
if bs==T{U=br
V=T
goto d
}
ay=l1+1
u=br
v=bs
F:az=int32(*_u8(a,uint32(u)))
if az==0{goto G
}
if v==az{goto o
}
cw=Fn37838(m,v)
a=m.M
cx=Fn37838(m,az)
a=m.M
if cw==cx{goto o
}
U=u
V=v
d:cy=Fn37838(m,V)
a=m.M
cz=int32(*_u8(a,uint32(U)))
cA=Fn37838(m,cz)
a=m.M
if cy-cA==0{aG=T
goto p
}
bw=8671439
aA=0
bx=int32(*_u8(a,uint32(l1)))
if bx==aA{W=bw
X=aA
goto e
}
aB=l1+1
w=bw
x=bx
H:aC=int32(*_u8(a,uint32(w)))
if aC==0{goto I
}
if x==aC{goto q
}
cB=Fn37838(m,x)
a=m.M
cC=Fn37838(m,aC)
a=m.M
if cB==cC{goto q
}
W=w
X=x
e:cD=Fn37838(m,X)
a=m.M
cE=int32(*_u8(a,uint32(W)))
cF=Fn37838(m,cE)
a=m.M
if cD-cF==0{aG=1
goto p
}
bB=8796765
aD=0
bC=int32(*_u8(a,uint32(l1)))
if bC==aD{Y=bB
Z=aD
goto f
}
aE=l1+1
y=bB
z=bC
J:aF=int32(*_u8(a,uint32(y)))
if aF==0{goto K
}
if z==aF{goto r
}
cG=Fn37838(m,z)
a=m.M
cH=Fn37838(m,aF)
a=m.M
if cG==cH{goto r
}
Y=y
Z=z
f:cI=Fn37838(m,Z)
a=m.M
cJ=int32(*_u8(a,uint32(Y)))
cK=Fn37838(m,cJ)
a=m.M
if cI-cK!=0{goto a
}
aG=2
p: *(*int32)(unsafe.Add(a,_consts[191]))=aG
goto a
D:bl=Fn37981(m,l1,b+8,10)
a=m.M
cp=m.ExcPending
if cp!=0{goto c
}
if 255<uint32(bl){goto a
}
S= *_i32(a,uint32(b)+8)
if S==l1{goto a
}
bm=int32(*_u8(a,uint32(S)))
if bm!=0{goto L
}
bn=0
M:if bn!=0{goto a
}
*_i32(a,uint32(b)+12)=bl<<8
cq=int32(*_u8(a,uint32(S)))
if cq==46{goto N
}
O:cu=Fn36011(m,0,l0,b+12)
a=m.M
cv=m.ExcPending
if cv!=0{goto c
}
goto a
B:aH=8655220
aa=0
aI=int32(*_u8(a,uint32(l1)))
if aI==aa{A=aH
B=aa
goto g
}
ab=l1+1
d=aH
e=aI
P:ac=int32(*_u8(a,uint32(d)))
if ac==0{goto Q
}
if e==ac{goto s
}
bJ=Fn37838(m,e)
a=m.M
bK=Fn37838(m,ac)
a=m.M
if bJ==bK{goto s
}
A=d
B=e
g:bL=Fn37838(m,B)
a=m.M
bM=int32(*_u8(a,uint32(A)))
bN=Fn37838(m,bM)
a=m.M
if bL-bN==0{c=0
goto b
}
aM=9008418
ad=0
aN=int32(*_u8(a,uint32(l1)))
if aN==ad{C=aM
D=ad
goto h
}
ae=l1+1
f=aM
g=aN
R:af=int32(*_u8(a,uint32(f)))
if af==0{goto S
}
if g==af{goto t
}
bO=Fn37838(m,g)
a=m.M
bP=Fn37838(m,af)
a=m.M
if bO==bP{goto t
}
C=f
D=g
h:bQ=Fn37838(m,D)
a=m.M
bR=int32(*_u8(a,uint32(C)))
bS=Fn37838(m,bR)
a=m.M
if bQ-bS==0{goto T
}
aR=8434958
ag=0
aS=int32(*_u8(a,uint32(l1)))
if aS==ag{E=aR
F=ag
goto i
}
ah=l1+1
h=aR
i=aS
U:ai=int32(*_u8(a,uint32(h)))
if ai==0{goto V
}
if i==ai{goto u
}
bT=Fn37838(m,i)
a=m.M
bU=Fn37838(m,ai)
a=m.M
if bT==bU{goto u
}
E=h
F=i
i:bV=Fn37838(m,F)
a=m.M
bW=int32(*_u8(a,uint32(E)))
bX=Fn37838(m,bW)
a=m.M
if bV-bX==0{goto W
}
aW=8399854
aj=0
aX=int32(*_u8(a,uint32(l1)))
if aX==aj{G=aW
H=aj
goto j
}
ak=l1+1
j=aW
k=aX
X:al=int32(*_u8(a,uint32(j)))
if al==0{goto Y
}
if k==al{goto v
}
bY=Fn37838(m,k)
a=m.M
bZ=Fn37838(m,al)
a=m.M
if bY==bZ{goto v
}
G=j
H=k
j:b0=Fn37838(m,H)
a=m.M
b1=int32(*_u8(a,uint32(G)))
b2=Fn37838(m,b1)
a=m.M
if b0-b2==0{goto Z
}
I=1
a1=8999761
am=0
a2=int32(*_u8(a,uint32(l1)))
if a2==am{J=a1
K=am
goto k
}
an=l1+1
l=a1
n=a2
aa:ao=int32(*_u8(a,uint32(l)))
if ao==0{goto ab
}
if n==ao{goto w
}
b3=Fn37838(m,n)
a=m.M
b4=Fn37838(m,ao)
a=m.M
if b3==b4{goto w
}
J=l
K=n
k:b5=Fn37838(m,K)
a=m.M
b6=int32(*_u8(a,uint32(J)))
b7=Fn37838(m,b6)
a=m.M
if b5-b7==0{c=I
goto b
}
a6=8746113
ap=0
a7=int32(*_u8(a,uint32(l1)))
if a7==ap{L=a6
N=ap
goto l
}
aq=l1+1
o=a6
p=a7
ac:ar=int32(*_u8(a,uint32(o)))
if ar==0{goto ad
}
if p==ar{goto x
}
b8=Fn37838(m,p)
a=m.M
b9=Fn37838(m,ar)
a=m.M
if b8==b9{goto x
}
L=o
N=p
l:ca=Fn37838(m,N)
a=m.M
cb=int32(*_u8(a,uint32(L)))
cc=Fn37838(m,cb)
a=m.M
if ca-cc==0{c=I
goto b
}
bb=8578816
as=0
bc=int32(*_u8(a,uint32(l1)))
if bc==as{O=bb
P=as
goto m
}
at=l1+1
q=bb
r=bc
ae:au=int32(*_u8(a,uint32(q)))
if au==0{goto af
}
if r==au{goto y
}
cd=Fn37838(m,r)
a=m.M
ce=Fn37838(m,au)
a=m.M
if cd==ce{goto y
}
O=q
P=r
m:cf=Fn37838(m,P)
a=m.M
cg=int32(*_u8(a,uint32(O)))
ch=Fn37838(m,cg)
a=m.M
if cf-ch==0{c=I
goto b
}
bg=8879606
av=0
bh=int32(*_u8(a,uint32(l1)))
if bh==av{Q=bg
R=av
goto n
}
aw=l1+1
s=bg
t=bh
ag:ax=int32(*_u8(a,uint32(s)))
if ax==0{goto ah
}
if t==ax{goto z
}
ci=Fn37838(m,t)
a=m.M
cj=Fn37838(m,ax)
a=m.M
if ci==cj{goto z
}
Q=s
R=t
n:ck=Fn37838(m,R)
a=m.M
cl=int32(*_u8(a,uint32(Q)))
cm=Fn37838(m,cl)
a=m.M
if ck-cm!=0{goto a
}
c=I
b: *_i32(a,uint32(b)+12)=c
cn=Fn36011(m,0,l0,b+12)
a=m.M
co=m.ExcPending
if co!=0{goto c
}
goto a
C:bH=Fn36011(m,0,l0,l1)
a=m.M
bI=m.ExcPending
if bI==0{goto a
}
c:return
ai:A=aK
B=aa
goto g
Q:A=d
B=e
goto g
s:aJ=1
aK=d+aJ
aL=int32(*_u8(a,uint32(ab)))
if aL!=0{ab=ab+aJ
d=aK
e=aL
goto P
}
goto ai
aj:C=aP
D=ad
goto h
S:C=f
D=g
goto h
t:aO=1
aP=f+aO
aQ=int32(*_u8(a,uint32(ae)))
if aQ!=0{ae=ae+aO
f=aP
g=aQ
goto R
}
goto aj
T:c=2
goto b
ak:E=aU
F=ag
goto i
V:E=h
F=i
goto i
u:aT=1
aU=h+aT
aV=int32(*_u8(a,uint32(ah)))
if aV!=0{ah=ah+aT
h=aU
i=aV
goto U
}
goto ak
W:c=3
goto b
al:G=aZ
H=aj
goto j
Y:G=j
H=k
goto j
v:aY=1
aZ=j+aY
a0=int32(*_u8(a,uint32(ak)))
if a0!=0{ak=ak+aY
j=aZ
k=a0
goto X
}
goto al
Z:c=4
goto b
am:J=a4
K=am
goto k
ab:J=l
K=n
goto k
w:a3=1
a4=l+a3
a5=int32(*_u8(a,uint32(an)))
if a5!=0{an=an+a3
l=a4
n=a5
goto aa
}
goto am
an:L=a9
N=ap
goto l
ad:L=o
N=p
goto l
x:a8=1
a9=o+a8
ba=int32(*_u8(a,uint32(aq)))
if ba!=0{aq=aq+a8
o=a9
p=ba
goto ac
}
goto an
ao:O=be
P=as
goto m
af:O=q
P=r
goto m
y:bd=1
be=q+bd
bf=int32(*_u8(a,uint32(at)))
if bf!=0{at=at+bd
q=be
r=bf
goto ae
}
goto ao
ap:Q=bj
R=av
goto n
ah:Q=s
R=t
goto n
z:bi=1
bj=s+bi
bk=int32(*_u8(a,uint32(aw)))
if bk!=0{aw=aw+bi
s=bj
t=bk
goto ag
}
goto ap
L:bn=base.B2i32(bm!=46)
goto M
N:bo=S+1
bp=Fn37981(m,bo,b+8,10)
a=m.M
cr=m.ExcPending
if cr!=0{goto c
}
if 255<uint32(bp){goto a
}
bq= *_i32(a,uint32(b)+8)
if bq==bo{goto a
}
cs=int32(*_u8(a,uint32(bq)))
if cs!=0{goto a
}
ct= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ct+bp
goto O
aq:U=bu
V=T
goto d
G:U=u
V=v
goto d
o:bt=1
bu=u+bt
bv=int32(*_u8(a,uint32(ay)))
if bv!=0{ay=ay+bt
u=bu
v=bv
goto F
}
goto aq
ar:W=bz
X=aA
goto e
I:W=w
X=x
goto e
q:by=1
bz=w+by
bA=int32(*_u8(a,uint32(aB)))
if bA!=0{aB=aB+by
w=bz
x=bA
goto H
}
goto ar
A:Y=bE
Z=aD
goto f
K:Y=y
Z=z
goto f
r:bD=1
bE=y+bD
bF=int32(*_u8(a,uint32(aE)))
if bF!=0{aE=aE+bD
y=bE
z=bF
goto J
}
goto A
goto A
}
func Fn36772(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{d:=m.M
var j,C,q,e,f,a,g,b,c,k,D,E,F,r,G,H int32
var l,s,t,u,v,I,w,n,x,o,y,J,K,h,L,p int32
var U,N,O,V,i,P,Q,z,A,B,R,S,T int32
j=0
if j<l1{goto f
}
T=l2
g:return T-l2
a:if l3!=0{goto h
}
i:return-1
f:C=l0+l1
q=1-l2
e=l0
f=j
a=l2
g=j
b=j
j:c=e+1
k=int32(*(*uint8)(unsafe.Add(d,uint32(e))))
if k!=61{goto k
}
E=0
if g!=0{w=f
n=g
x=b
o=c
y=E
goto b
}
switch f-2{case 0:goto l
case 1:goto m
default:goto a
}
n:if A!=0{goto a
}
T=B
goto g
d:if uint32(z)<uint32(C){e=z
f=A
a=B
g=R
b=S
goto j
}
goto n
e:if l3<a+q{goto a
}
U=int32(uint32(p)>>16)
*(*uint8)(unsafe.Add(d,uint32(a)))=uint8(U)
N=a+1
if uint32(h)<2{goto o
}
O=0
p:if O==0{goto q
}
i=N
r:if h!=0{goto s
}
if l3<i+q{goto a
}
*(*uint8)(unsafe.Add(d,uint32(i)))=uint8(p)
P=i+1
Q=0
t:z=L
A=0
B=P
R=Q
S=0
goto d
m:h=2
L=c
p=b<<6
goto e
b:J=y+x<<6
K=w+1
if K==4{h=n
L=o
p=J
goto e
}
z=o
A=K
B=a
R=n
S=J
goto d
u:w=3
n=1
x=F
o=e+2
y=E
goto b
c:if 125<uint32((l-1)&255){goto a
}
I=int32(*(*int8)(unsafe.Add(d,uint32(l)+uint32(_consts[192]))))
if I<0{goto a
}
w=s
n=t
x=u
o=v
y=I
goto b
k:D=k-9
if 23<uint32(D){l=k
s=f
t=g
u=b
v=c
goto c
}
if int32(1)<<(uint(D)%32)&8388627==0{l=k
s=f
t=g
u=b
v=c
goto c
}
goto a
l:if uint32(C)<=uint32(c){goto a
}
F=b<<6
r=int32(*(*uint8)(unsafe.Add(d,uint32(c))))
if r==61{goto u
}
G=r-9
if int32(1)<<(uint(G)%32)&8388627!=0{goto v
}
H=0
w:if H!=0{goto a
}
l=r
s=3
t=1
u=F
v=e+2
goto c
v:H=base.B2i32(uint32(G)<=23)
goto w
o:O=h
goto p
q:if l3<N+q{goto a
}
V=int32(uint32(p)>>8)
*(*uint8)(unsafe.Add(d,uint32(a)+1))=uint8(V)
i=a+2
goto r
s:P=i
Q=h
goto t
h:base.MemoryFill(m,l2,int32(0),l3)
goto i
}
func Fn36903(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,b,g,n,o,p,q,B,k,C,h,r,s,D,l,t int32
var E,e,c,F,i,G,H,I,u,J,f,d,K,j,L,N int32
var O,v,w,P int32
var Q,x,R,y,z,S,T,U,V,W,X,Y,Z,aa int64
A=m.G0
b=A+ -64
m.G0=b
if 191<uint32((l2-65)&255){Q= *_i64(a,uint32(l0+80))
if Q==0{g=l0+352
n= *_i32(a,uint32(g))
if 129<=uint32(n){o=l0- -64
x= *_i64(a,uint32(o))
*_i64(a,uint32(o))=x+128
p=l0+72
R= *_i64(a,uint32(p))
*_i64(a,uint32(p))=R+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(x)))
q=l0+96
Fn36902(m,l0,q)
a=m.M
B= *_i32(a,uint32(g))
k=B-128
*_i32(a,uint32(g))=k
if k!=0{base.MemoryCopy(m,q,l0+224,k)
}else{}
C= *_i32(a,uint32(g))
h=C
}else{h=n
}
r=l0- -64
y= *_i64(a,uint32(r))
z=y+base.I64_extend_i32_u(h)
*_i64(a,uint32(r))=z
s=l0+72
S= *_i64(a,uint32(s))
*_i64(a,uint32(s))=S+base.I64_extend_i32_u(base.B2i32(uint64(z)<uint64(y)))
D=int32(*_u8(a,uint32(l0+356)))
if D!=0{*_i64(a,uint32(l0+88))= -1
}else{}
*_i64(a,uint32(l0+80))= -1
l=l0+96
t=256-h
if t!=0{base.MemoryFill(m,h+l,int32(0),t)
}else{}
Fn36902(m,l0,l)
a=m.M
T= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=T
U= *_i64(a,uint32(l0+8))
*_i64(a,uint32(b)+8)=U
V= *_i64(a,uint32(l0+16))
*_i64(a,uint32(b)+16)=V
W= *_i64(a,uint32(l0+24))
*_i64(a,uint32(b)+24)=W
X= *_i64(a,uint32(l0+32))
*_i64(a,uint32(b)+32)=X
Y= *_i64(a,uint32(l0+40))
*_i64(a,uint32(b)+40)=Y
Z= *_i64(a,uint32(l0+48))
*_i64(a,uint32(b)+48)=Z
aa= *_i64(a,uint32(l0+56))
*_i64(a,uint32(b)+56)=aa
if l2!=0{base.MemoryCopy(m,l1,b,l2)
}else{}
E=m.G0
e=E-16
*_i32(a,uint32(e)+12)=l0
c=0
for{F= *_i32(a,uint32(e)+12)
i=0
*_u8(a,uint32(F+c))=uint8(i)
G= *_i32(a,uint32(e)+12)
*_u8(a,uint32(G+c+1))=uint8(i)
H= *_i32(a,uint32(e)+12)
*_u8(a,uint32(H+c+2))=uint8(i)
I= *_i32(a,uint32(e)+12)
*_u8(a,uint32(I+c+3))=uint8(i)
u=c+4
if 64!=u{c=u
continue
}
break
break
}
J=m.G0
f=J-16
*_i32(a,uint32(f)+12)=l
d=0
for{K= *_i32(a,uint32(f)+12)
j=0
*_u8(a,uint32(K+d))=uint8(j)
L= *_i32(a,uint32(f)+12)
*_u8(a,uint32(L+d+1))=uint8(j)
N= *_i32(a,uint32(f)+12)
*_u8(a,uint32(N+d+2))=uint8(j)
O= *_i32(a,uint32(f)+12)
*_u8(a,uint32(O+d+3))=uint8(j)
v=d+4
if 256!=v{d=v
continue
}
break
break
}
w=0
}else{w= -1
}
m.G0=b- -64
return w
}
Fn37036(m)
a=m.M
P=m.ExcPending
if P!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}
func Fn36936(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Q,aw,b,i,x,R,ax,S,ay,az,T,aA,y,aB,aC,U int32
var l,z,A,V,aD,W,aE,aF,aG,B,aH,aI,X,n,C,D int32
var Y,aJ,aK,aL,aM,E,aN,aO,Z,F,f,o,aP,aQ,aR,aS int32
var aa,G,p,aT,aU,aV,aW,ab,H,q,aX,aY,aZ,a0,ac,I int32
var a1,c,J,r,ad,ae,a2,af,K,ag,ah,s,a3,ai,aj,ak int32
var L,a4,d,N,O,t,al,am,a5,an,P,ao,ap,u,a6,aq int32
var ar,as,at,a7,j,g,a8,v,a9,ba,bb,au,bc,k,h,bd int32
var w,be,bf,bg,av,e int32
var bh,bi,bj,bk,bl,bm,bn,bo int64
Q=0
aw=m.G0
b=aw-1664
m.G0=b
i=l2
x=Q
b:R=b+128+x
ax=int32(*_u8(a,uint32(i)))
S=i+1
ay=int32(*_u8(a,uint32(S)))
az=ax|ay<<8&3840
*_u16(a,uint32(R))=uint16(az)
T=2
aA=int32(*_u8(a,uint32(i+T)))
y=4
aB=int32(*_u8(a,uint32(S)))
aC=aA<<(uint(y)%32)|int32(uint32(aB)>>(uint(y)%32))
*_u16(a,uint32(R+T))=uint16(aC)
U=x+y
if U!=512{i=i+3
x=U
goto b
}
l=b+642
z=0
c:A=l2+z
V=A+385
aD=int32(*_u8(a,uint32(V)))
W=384
aE=int32(*_u8(a,uint32(A+W)))
aF=aD<<8&3840|aE
*_u16(a,uint32(l-2))=uint16(aF)
aG=int32(*_u8(a,uint32(A+386)))
B=4
aH=int32(*_u8(a,uint32(V)))
aI=aG<<(uint(B)%32)|int32(uint32(aH)>>(uint(B)%32))
*_u16(a,uint32(l))=uint16(aI)
X=z+3
if X!=W{l=l+B
z=X
goto c
}
n=b+1154
C=0
d:D=l2+C
Y=D+769
aJ=int32(*_u8(a,uint32(Y)))
aK=int32(*_u8(a,uint32(D+768)))
aL=aJ<<8&3840|aK
*_u16(a,uint32(n-2))=uint16(aL)
aM=int32(*_u8(a,uint32(D+770)))
E=4
aN=int32(*_u8(a,uint32(Y)))
aO=aM<<(uint(E)%32)|int32(uint32(aN)>>(uint(E)%32))
*_u16(a,uint32(n))=uint16(aO)
Z=C+3
if Z!=384{n=n+E
C=Z
goto d
}
F=Q
e:f= -1
o=b+128+F
aP=int32(*_u16(a,uint32(o)))
if 3328<uint32(aP){e=f
goto a
}
aQ=int32(*_u16(a,uint32(o+2)))
if 3328<uint32(aQ){e=f
goto a
}
aR=int32(*_u16(a,uint32(o+4)))
if 3328<uint32(aR){e=f
goto a
}
aS=int32(*_u16(a,uint32(o+6)))
if 3328<uint32(aS){e=f
goto a
}
aa=F+8
if aa!=512{F=aa
goto e
}
G=0
f:p=b+128+G
aT=int32(*_u16(a,uint32(p+512)))
if 3328<uint32(aT){e=f
goto a
}
aU=int32(*_u16(a,uint32(p+514)))
if 3328<uint32(aU){e=f
goto a
}
aV=int32(*_u16(a,uint32(p+516)))
if 3328<uint32(aV){e=f
goto a
}
aW=int32(*_u16(a,uint32(p+518)))
if 3328<uint32(aW){e=f
goto a
}
ab=G+8
if ab!=512{G=ab
goto f
}
H=0
g:q=b+128+H
aX=int32(*_u16(a,uint32(q+1024)))
if 3328<uint32(aX){e=f
goto a
}
aY=int32(*_u16(a,uint32(q+1026)))
if 3328<uint32(aY){e=f
goto a
}
aZ=int32(*_u16(a,uint32(q+1028)))
if 3328<uint32(aZ){e=f
goto a
}
a0=int32(*_u16(a,uint32(q+1030)))
if 3328<uint32(a0){e=f
goto a
}
ac=H+8
if ac!=512{H=ac
goto g
}
bh= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(b)+88)=bh
bi= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(b)+80)=bi
bj= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(b)+72)=bj
bk= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+64)=bk
I=0
a1=m.G0
c=a1-256
m.G0=c
Fn2843(m,c)
a=m.M
*_u8(a,uint32(c)+236)=uint8(I)
*_i32(a,uint32(c)+232)=32
*_i64(a,uint32(c)+224)=584115552256
J=I
r=I
h:ad= *_i32(a,uint32(c)+228)
if ad==J{goto i
}
af=ad
K=J
j:ag=af-K
ah=1184-r
if uint32(ag)<uint32(ah){goto k
}
s=ah
l:Fn36923(m,c,l2+r,K,s)
a=m.M
a3= *_i32(a,uint32(c)+224)
ai=a3+s
*_i32(a,uint32(c)+224)=ai
aj=s+r
if uint32(aj)<1184{J=ai
r=aj
goto h
}
Fn36928(m,c,b+96)
a=m.M
ak=256
Fn37037(m,c,ak)
a=m.M
m.G0=c+ak
L=0
a4=m.G0
d=a4-256
m.G0=d
Fn2843(m,d)
a=m.M
*_u8(a,uint32(d)+236)=uint8(L)
*_i32(a,uint32(d)+232)=64
*_i64(a,uint32(d)+224)=309237645312
N=base.I32_wrap_i64(int64(64))
if N!=0{goto m
}
n:Fn36928(m,d,b)
a=m.M
as=256
Fn37037(m,d,as)
a=m.M
m.G0=d+as
at=b- -64
Fn36938(m,l0,at,l2,b+32)
a=m.M
bl= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l1)+24)=bl
bm= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1)+16)=bm
bn= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1)+8)=bn
bo= *_i64(a,uint32(b))
*_i64(a,uint32(l1))=bo
a7=m.G0
j=a7-16
*_i32(a,uint32(j)+12)=at
g=0
o:a8= *_i32(a,uint32(j)+12)
v=0
*_u8(a,uint32(a8+g))=uint8(v)
a9= *_i32(a,uint32(j)+12)
*_u8(a,uint32(a9+g+1))=uint8(v)
ba= *_i32(a,uint32(j)+12)
*_u8(a,uint32(ba+g+2))=uint8(v)
bb= *_i32(a,uint32(j)+12)
*_u8(a,uint32(bb+g+3))=uint8(v)
au=g+4
if 64!=au{g=au
goto o
}
bc=m.G0
k=bc-16
*_i32(a,uint32(k)+12)=b
h=0
p:bd= *_i32(a,uint32(k)+12)
w=0
*_u8(a,uint32(bd+h))=uint8(w)
be= *_i32(a,uint32(k)+12)
*_u8(a,uint32(be+h+1))=uint8(w)
bf= *_i32(a,uint32(k)+12)
*_u8(a,uint32(bf+h+2))=uint8(w)
bg= *_i32(a,uint32(k)+12)
*_u8(a,uint32(bg+h+3))=uint8(w)
av=h+4
if 64!=av{h=av
goto p
}
e=0
a:m.G0=b+1664
return e
i:Fn36922(m,c)
a=m.M
ae=0
*_i32(a,uint32(c)+224)=ae
a2= *_i32(a,uint32(c)+228)
af=a2
K=ae
goto j
k:s=ag
goto l
m:O=L
t=L
q:al= *_i32(a,uint32(d)+228)
if al==O{goto r
}
an=al
P=O
s:ao=an-P
ap=N-t
if uint32(ao)<uint32(ap){goto t
}
u=ap
u:Fn36923(m,d,b- -64+t,P,u)
a=m.M
a6= *_i32(a,uint32(d)+224)
aq=a6+u
*_i32(a,uint32(d)+224)=aq
ar=u+t
if uint32(ar)<uint32(N){O=aq
t=ar
goto q
}
goto n
r:Fn36922(m,d)
a=m.M
am=0
*_i32(a,uint32(d)+224)=am
a5= *_i32(a,uint32(d)+228)
an=a5
P=am
goto s
t:u=ao
goto u
}
func Fn37253(m*base.Module,l0 int32,l1 int32){a:=m.M
var bA,bB,bC,b,ao,bD,l,ap,e,c,d,aq,n,o,bE,p int32
var bF,ar,as,at,au,z,av,aw,ax,A,ay,az,aA,aB,q,B int32
var aC,C,aD,aE,aF,D,aG,aH,E,F,G,aI,aJ,H,I,J int32
var aK,bG,bH,bI,h,r,bJ,bK,s,K,bL,t,bM,aL,aM,aN int32
var aO,L,aP,aQ,aR,N,aS,aT,aU,aV,u,O,aW,P,aX,aY int32
var aZ,Q,a0,a1,R,S,T,a2,a3,U,V,W,a4,bN,bO,bP int32
var v,j,bQ,w,bR,a5,a6,a7,a8,X,a9,ba,bb,Y,bc,bd int32
var be,bf,bg,Z,bh,bi,aa,ab,ac,bj,bS,bT,bU,k,ad,f int32
var bk,ae,af,bl,bV,bm,x,bn,ag,ah,bo,bW,bp,y,bq,br int32
var bs,ai,bt,bu,i,aj,bv,g,bX,bw,ak,bY,bx,bZ,b0,b1 int32
var b2,al,b3,b4,b5,by,b6,am,bz,an,b7 int32
bA=m.G0
bB=m.G4
if bA-bB<65536{goto r
}
bC=m.G0
m.G0=bC-32
if l1==0{goto i
}
b=l1
j:ao= *_i32(a,uint32(b)+4)
if 13<uint32(ao){goto b
}
if int32(1)<<(uint(ao)%32)&9118==0{goto b
}
bD= *_i32(a,uint32(b)+12)
if bD==0{goto b
}
l=0
if l0==l{i=l
goto a
}
if b==0{i=l
goto a
}
ap= *_i32(a,uint32(l0))
if ap==0{i=l
goto a
}
e=ap
k:c= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(e)+20)
aq= *_i32(a,uint32(b)+36)
if aq!=0{goto s
}
j=0
bQ=m.G0
w=bQ-16
m.G0=w
if d==j{k=j
goto c
}
if c==0{k=j
goto c
}
bR= *_i32(a,uint32(d)+4)
if bR==0{k=j
goto c
}
a5= *_i32(a,uint32(d)+16)
a6=base.I32_rotl(a5,int32(15))
a7=a5^15104
a8=int32(*_u8(a,uint32(c)))
if a8!=0{goto t
}
be=a6
bf=a7
u:bg=bf*9
Z=0
bh=bg*9
bi=5
aa=base.I32_rotl(base.I32_rotl(be+bg,int32(7))*5+bh,int32(7))*bi
ab=aa^bh+base.I32_rotl(aa,int32(14))
ac=ab^aa+base.I32_rotl(ab,int32(26))
bj=ac^ab+base.I32_rotl(ac,bi)
bS=Fn15170(m,d,c,j,Z,bj^ac+base.I32_rotl(bj,int32(24)),w+12)
a=m.M
bT= *_i32(a,uint32(w)+12)
if bT==Z{k=Z
goto c
}
bU= *_i32(a,uint32(bS)+16)
k=bU
c:m.G0=w+16
ad=k
v:if ad==0{goto l
}
f=ad
w:bk=8692992
if f==bk{goto x
}
if f==0{goto y
}
ae=f
af=bk
z:bl=int32(*_u8(a,uint32(ae)))
bV=int32(*_u8(a,uint32(af)))
if bl!=bV{goto A
}
bm=1
if bl!=0{ae=ae+bm
af=af+bm
goto z
}
x=1
e:if x!=0{aj=1
goto m
}
bn=8873963
if f==bn{goto B
}
if f==0{goto C
}
ag=f
ah=bn
D:bo=int32(*_u8(a,uint32(ag)))
bW=int32(*_u8(a,uint32(ah)))
if bo!=bW{goto E
}
bp=1
if bo!=0{ag=ag+bp
ah=ah+bp
goto D
}
y=1
f:if y==0{goto l
}
aj=0
m:if aj==0{goto b
}
bv= *_i32(a,uint32(b)+12)
if bv==0{goto b
}
g=bv
F:bX= *_i32(a,uint32(g)+4)
if bX==3{goto G
}
H:bZ= *_i32(a,uint32(g)+24)
al=bZ
I:if al!=0{g=al
goto F
}
b:b3= *_i32(a,uint32(l1)+4)
if b3==5{goto J
}
K:by= *_i32(a,uint32(b)+12)
if by!=0{goto L
}
n:am=b
M:bz= *_i32(a,uint32(am)+24)
if bz!=0{b=bz
goto j
}
an= *_i32(a,uint32(am)+20)
if an==0{goto i
}
if l1!=an{am=an
goto M
}
i:b7=m.G0
m.G0=b7+32
return
r:base.Wasm_trap_unreachable()
for{}
a:aj=i
goto m
N:i=br
goto a
l:bq=0
br= *_i32(a,uint32(e)+24)
switch br+1{case 0:i=bq
goto a
default:case 2:goto N
}
bs= *_i32(a,uint32(e)+8)
if bs!=0{e=bs
goto k
}
ai=e
O:bt= *_i32(a,uint32(ai)+4)
if bt!=0{e=bt
goto k
}
bu= *_i32(a,uint32(ai))
if bu!=0{ai=bu
goto O
}
i=bq
goto a
s:n= *_i32(a,uint32(aq)+8)
o=0
bE=m.G0
p=bE-16
m.G0=p
if d==o{h=o
goto d
}
if c==0{h=o
goto d
}
bF= *_i32(a,uint32(d)+4)
if bF==0{h=o
goto d
}
ar= *_i32(a,uint32(d)+16)
as=base.I32_rotl(ar,int32(15))
at=ar^15104
au=int32(*_u8(a,uint32(c)))
if au!=0{goto P
}
aA=as
aB=at
Q:q=aB*9
B=base.I32_rotl(aA+q,int32(7))*5
if n==0{E=B
F=q
goto o
}
aC=int32(*_u8(a,uint32(n)))
if aC==0{E=B
F=q
goto o
}
C=n+1
aD=aC
aE=B
aF=q
R:D=(aF+aD&255)*9
aG=base.I32_rotl(D+aE,int32(7))*5
aH=int32(*_u8(a,uint32(C)))
if aH!=0{C=C+1
aD=aH
aE=aG
aF=D
goto R
}
E=aG
F=D
o:G=0
aI=F*9
aJ=5
H=base.I32_rotl(E+aI,int32(7))*aJ
I=H^aI+base.I32_rotl(H,int32(14))
J=I^H+base.I32_rotl(I,int32(26))
aK=J^I+base.I32_rotl(J,aJ)
bG=Fn15170(m,d,c,n,G,aK^J+base.I32_rotl(aK,int32(24)),p+12)
a=m.M
bH= *_i32(a,uint32(p)+12)
if bH==G{h=G
goto d
}
bI= *_i32(a,uint32(bG)+16)
h=bI
d:m.G0=p+16
if h!=0{f=h
goto w
}
r= *_i32(a,uint32(e)+20)
bJ=9511338
bK= *_i32(a,uint32(b)+36)
s= *_i32(a,uint32(bK)+8)
K=0
bL=m.G0
t=bL-16
m.G0=t
if r==K{v=K
goto g
}
bM= *_i32(a,uint32(r)+4)
if bM==0{v=K
goto g
}
aL= *_i32(a,uint32(r)+16)
aM=base.I32_rotl(aL,int32(15))
aN=aL^15104
aO=int32(*(*uint8)(unsafe.Add(a,_consts[193])))
if aO!=0{goto S
}
aU=aM
aV=aN
T:u=aV*9
O=base.I32_rotl(aU+u,int32(7))*5
if s==0{R=O
S=u
goto p
}
aW=int32(*_u8(a,uint32(s)))
if aW==0{R=O
S=u
goto p
}
P=s+1
aX=aW
aY=O
aZ=u
U:Q=(aZ+aX&255)*9
a0=base.I32_rotl(Q+aY,int32(7))*5
a1=int32(*_u8(a,uint32(P)))
if a1!=0{P=P+1
aX=a1
aY=a0
aZ=Q
goto U
}
R=a0
S=Q
p:T=0
a2=S*9
a3=5
U=base.I32_rotl(R+a2,int32(7))*a3
V=U^a2+base.I32_rotl(U,int32(14))
W=V^U+base.I32_rotl(V,int32(26))
a4=W^V+base.I32_rotl(W,a3)
bN=Fn15170(m,r,bJ,s,T,a4^W+base.I32_rotl(a4,int32(24)),t+12)
a=m.M
bO= *_i32(a,uint32(t)+12)
if bO==T{v=T
goto g
}
bP= *_i32(a,uint32(bN)+16)
v=bP
g:m.G0=t+16
ad=v
goto v
P:z=c+1
av=au
aw=as
ax=at
V:A=(ax+av&255)*9
ay=base.I32_rotl(A+aw,int32(7))*5
az=int32(*_u8(a,uint32(z)))
if az!=0{z=z+1
av=az
aw=ay
ax=A
goto V
}
aA=ay
aB=A
goto Q
S:L=9511339
aP=aO
aQ=aM
aR=aN
W:N=(aR+aP&255)*9
aS=base.I32_rotl(N+aQ,int32(7))*5
aT=int32(*_u8(a,uint32(L)))
if aT!=0{L=L+1
aP=aT
aQ=aS
aR=N
goto W
}
aU=aS
aV=N
goto T
t:X=c+1
a9=a8
ba=a6
bb=a7
X:Y=(bb+a9&255)*9
bc=base.I32_rotl(Y+ba,int32(7))*5
bd=int32(*_u8(a,uint32(X)))
if bd!=0{X=X+1
a9=bd
ba=bc
bb=Y
goto X
}
be=bc
bf=Y
goto u
x:x=1
goto e
y:x=0
goto e
A:x=0
goto e
B:y=1
goto f
C:y=0
goto f
E:y=0
goto f
Y:b0= *_i32(a,uint32(g)+24)
Fn15401(m,g)
a=m.M
b1=m.ExcPending
if b1!=0{goto h
}
Fn15359(m,g)
a=m.M
b2=m.ExcPending
if b2!=0{goto h
}
al=b0
goto I
G:bw= *_i32(a,uint32(g)+40)
if bw==0{goto q
}
ak=bw
Z:bY=int32(*_u8(a,uint32(ak)))
switch bY{case 0:goto q
default:case 9,10,13,32:goto aa
}
bx=0
ab:if bx!=0{goto Y
}
goto H
q:bx=1
goto ab
aa:ak=ak+1
goto Z
h:return
J:b4= *_i32(a,uint32(l1)+12)
Fn37253(m,l0,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto h
}
goto K
L:b6= *_i32(a,uint32(b)+4)
if b6!=5{b=by
goto j
}
goto n
goto n
}
func Fn37389(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,F,n,G,o,H,e,p,I,q,c,J,r,K,f,d int32
var s,L,g,t,h,u,N,v,w,O,P,Q,b,x,y,i int32
var R,z,A,B,S,T,j,C,D int32
var k,U,V,E int64
_=L
l=0
k= *_i64(a,uint32(l1))
if k&16==0{e=l
goto c
}
F=int32(*_u16(a,uint32(l1)+18))
n=int32(*_u16(a,uint32(l0)+12))
G=int32(*_u16(a,uint32(l1)+16))
o=F&(n^G)&2110
if o==0{e=l
goto c
}
H=n^o
*_u16(a,uint32(l0)+12)=uint16(H)
e=1
c:if k&2==0{c=e
goto d
}
p=int32(*_u16(a,uint32(l0)+64))
I=int32(*_u8(a,uint32(l1)+10))
q=p&65534|base.B2i32(I!=0)
if p==q{c=e
goto d
}
*_u16(a,uint32(l0)+64)=uint16(q)
c=1
d:if k&8==0{f=c
goto b
}
J= *_i32(a,uint32(l0))
if J&16!=0{f=c
goto b
}
r= *_i32(a,uint32(l1)+12)
K= *_i32(a,uint32(l0)+68)
if r==K{f=c
goto b
}
*_i32(a,uint32(l0)+68)=r
f=1
b:d= *_i32(a,uint32(l0)+16)
if d==14{goto f
}
s=int32(*_u16(a,uint32(l0)+84))
if uint32((s-257)&65535)<3{goto g
}
L=base.B2i32(d==12)
if d==12{goto h
}
g=45
i:if l2!=0{b=g
goto a
}
if d==12{b=g
goto a
}
t=45
U= *_i64(a,uint32(l0)+40)
if 4294967294<uint64(U){b=t
goto a
}
V= *_i64(a,uint32(l0)+32)
if 4294967294<uint64(V){b=t
goto a
}
h=20
if d==8{b=h
goto a
}
if s==1{b=h
goto a
}
u= *_i32(a,uint32(l0)+48)
if u!=0{goto j
}
v=0
k:w=v&65535
if w!=0{goto l
}
m:b=10
a:E= *_i64(a,uint32(l1))
if E&4!=0{goto n
}
i=b
o:R=int32(*_u16(a,uint32(l0)+10))
if i!=R{goto p
}
z=f
q:A=int32(*_u16(a,uint32(l0)+8))
B=A&65280
if E&1==0{j=B
goto e
}
S= *_i32(a,uint32(l0))
if S&16!=0{j=B
goto e
}
T=int32(*_u8(a,uint32(l1)+9))
j=T<<8
e:C=j|63
if base.I32_extend16_s(C)!=A{goto r
}
D=z
s:return D
f:b=63
goto a
g:b=51
goto a
h:g=46
goto i
j:N=int32(*_u16(a,uint32(u)+4))
v=N
goto k
l:O= *_i32(a,uint32(l0)+48)
P= *_i32(a,uint32(O))
Q=int32(*_u8(a,uint32(P+w-1)))
if Q==47{b=h
goto a
}
goto m
n:x=int32(*_u8(a,uint32(l1)+11))
if uint32(x)<uint32(b){goto t
}
y=x
u:i=y
goto o
t:y=b
goto u
p: *_u16(a,uint32(l0)+10)=uint16(i)
z=1
goto q
r: *_u16(a,uint32(l0)+8)=uint16(C)
D=1
goto s
}
func Fn37411(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var K,ai,h,w,aj,i,x,ak,y,z,al,am,an,j,L,N int32
var ao,ap,O,aq,e,b,ar,as,P,Q,R,at,A,au,S,T int32
var U,av,B,C,aw,V,ax,ay,az,aA,aB,aC,W,aD,D,aE int32
var aF,p,X,f,k,q,r,l,aG,E,n,s,o,aH,t,F int32
var Y,c,G,Z,aI,g,aJ,H,aK,aa,aL,aM,ab,aN,aO,ac int32
var ad,aP,ae,aQ,u,v,aR,aS,aT,d int32
var aU,aV,af,I,ag,aW,J,ah,aX,aY,aZ int64
K=0
ai=m.G0
h=ai-16
m.G0=h
aU= *_i64(a,uint32(l0)+48)
if uint64(aU)<=uint64(l1){goto n
}
aj= *_i32(a,uint32(l0)+64)
i=aj+base.I32_wrap_i64(l1)<<4
x= *_i32(a,uint32(i))
if x==0{d=K
goto a
}
ak=int32(*_u8(a,uint32(x)+4))
if ak!=0{d=K
goto a
}
aV= *_i64(a,uint32(x)+72)
af=aV+26
if af<0{goto o
}
z= -1
al= *_i32(a,uint32(l0))
am=Fn37499(m,al,af,0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if am<0{goto p
}
aq= *_i32(a,uint32(l0))
e=l0+8
b=Fn37363(m,aq,4,h+12,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if b==0{d=z
goto a
}
as=int32(*_u8(a,uint32(b)))
if as!=1{goto f
}
I= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(I){goto f
}
ag=I+2
aW= *_i64(a,uint32(b)+8)
if uint64(ag)<=uint64(aW){goto q
}
f:P=0
*_u8(a,uint32(b))=uint8(P)
A=P
g:au=int32(*_u8(a,uint32(b)))
if au!=1{goto h
}
J= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(J){goto h
}
ah=J+2
aX= *_i64(a,uint32(b)+8)
if uint64(ah)<=uint64(aX){goto r
}
h:S=0
*_u8(a,uint32(b))=uint8(S)
B=S
i:C=B&65535
aw=int32(*_u8(a,uint32(b)))
if aw==1{goto s
}
V=0
t:if b!=0{goto u
}
v:if V==0{goto w
}
if C==0{goto j
}
az= *_i32(a,uint32(l0))
aA=Fn37499(m,az,base.I64_extend_i32_u(A&65535),1)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if aA<0{goto x
}
W=0
aD= *_i32(a,uint32(l0))
D=Fn37435(m,W,aD,C,W,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if D==0{goto d
}
aF=Fn37407(m,D,C,256,h+8,e)
a=m.M
Fn38023(m,D)
a=m.M
if aF==0{goto d
}
p= *_i32(a,uint32(h)+8)
if p==0{goto j
}
X=0
if p==X{goto y
}
f=p
k=p
q=X
z:r= *_i32(a,uint32(f))
l=int32(*_u16(a,uint32(f)+8))
if uint32(l)<=28788{goto A
}
if l==39169{goto c
}
if l==28789{goto c
}
n=k
s=f
e:if r!=0{f=r
k=n
q=s
goto z
}
o=n
B: *_i32(a,uint32(h)+8)=o
aH= *_i32(a,uint32(i))
t= *_i32(a,uint32(aH)+52)
if t!=0{goto C
}
ad=o
D:aP= *_i32(a,uint32(i))
*_i32(a,uint32(aP)+52)=ad
j:ae= *_i32(a,uint32(i))
aQ=1
*_u8(a,uint32(ae)+4)=uint8(aQ)
u=0
v= *_i32(a,uint32(i)+4)
if v==u{d=u
goto a
}
aR=int32(*_u8(a,uint32(v)+4))
if aR!=0{d=u
goto a
}
aS=1
*_u8(a,uint32(v)+4)=uint8(aS)
aT= *_i32(a,uint32(ae)+52)
*_i32(a,uint32(v)+52)=aT
d=u
a:m.G0=h+16
return d
n:w=l0+8
if w!=0{goto E
}
F:d= -1
goto a
E: *_i32(a,uint32(w)+4)=0
*_i32(a,uint32(w))=18
goto F
o:y=l0+8
if y!=0{goto G
}
H:d= -1
goto a
G: *_i32(a,uint32(y)+4)=22
*_i32(a,uint32(y))=4
goto H
b:return 0
p:j=l0+8
L= *_i32(a,uint32(l0))
if L==0{goto I
}
N=Fn37471(m,L)
a=m.M
if j==0{goto k
}
ao= *_i32(a,uint32(N))
*_i32(a,uint32(j))=ao
ap= *_i32(a,uint32(N)+4)
O=ap
J: *_i32(a,uint32(j)+4)=O
k:d=z
goto a
I:if j==0{goto k
}
*_i32(a,uint32(j))=18
O=0
goto J
q:Q=0
R= *_i32(a,uint32(b)+4)
if R==Q{A=Q
goto g
}
*_i64(a,uint32(b)+16)=ag
at=int32(*_u16(a,uint32(R+base.I32_wrap_i64(I))))
A=at
goto g
r:T=0
U= *_i32(a,uint32(b)+4)
if U==T{B=T
goto i
}
*_i64(a,uint32(b)+16)=ah
av=int32(*_u16(a,uint32(U+base.I32_wrap_i64(J))))
B=av
goto i
s:aY= *_i64(a,uint32(b)+16)
aZ= *_i64(a,uint32(b)+8)
V=base.B2i32(aY==aZ)
goto t
u:ax=int32(*_u8(a,uint32(b)+1))
if ax==1{goto K
}
L:Fn38023(m,b)
a=m.M
goto v
K:ay= *_i32(a,uint32(b)+4)
Fn38023(m,ay)
a=m.M
goto L
w:if e!=0{goto M
}
N:d=z
goto a
M: *_i32(a,uint32(e)+4)=0
*_i32(a,uint32(e))=20
goto N
d:d= -1
goto a
x:aC= *(*int32)(unsafe.Add(a,_consts[0]))
if e!=0{goto O
}
P:goto d
O: *_i32(a,uint32(e)+4)=aC
*_i32(a,uint32(e))=4
goto P
y:o=0
goto B
c: *_i32(a,uint32(f))=0
aG= *_i32(a,uint32(f)+12)
Fn38023(m,aG)
a=m.M
Fn38023(m,f)
a=m.M
if f==k{goto Q
}
E=k
R:if q==0{goto S
}
*_i32(a,uint32(q))=r
n=E
s=q
goto e
A:if l==1{goto c
}
if l==25461{goto c
}
n=k
s=f
goto e
Q:E=r
goto R
S:n=E
s=0
goto e
C:F=t
T:Y= *_i32(a,uint32(F))
if Y!=0{F=Y
goto T
}
if o!=0{goto U
}
V:ad=t
goto D
U:c=o
G=F
W:Z= *_i32(a,uint32(c))
aI=int32(*_u16(a,uint32(c)+8))
g=t
X:aJ=int32(*_u16(a,uint32(g)+8))
if aJ!=aI{goto l
}
H=int32(*_u16(a,uint32(g)+10))
aK=int32(*_u16(a,uint32(c)+10))
if H!=aK{goto l
}
aa= *_i32(a,uint32(c)+12)
if H==0{goto m
}
aL= *_i32(a,uint32(g)+12)
aM=Fn37983(m,aL,aa,H)
a=m.M
if aM==0{goto m
}
l:ab= *_i32(a,uint32(g))
if ab!=0{g=ab
goto X
}
*_i32(a,uint32(c))=0
*_i32(a,uint32(G))=c
ac=c
Y:if Z!=0{c=Z
G=ac
goto W
}
goto V
m: *_i32(a,uint32(c))=0
aN= *_i32(a,uint32(g)+4)
aO= *_i32(a,uint32(c)+4)
*_i32(a,uint32(g)+4)=aN|aO&768
Fn38023(m,aa)
a=m.M
Fn38023(m,c)
a=m.M
ac=G
goto Y
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
