//go:build !arm64 && !amd64

package p193
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p192"
"math"
"unsafe"
)
func Fn969(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,K,b,e,L,n,t,u,N,O,o,v,p,w,x,y int32
var P,Q,z,A,R,B,C,D,E,f,S,q,F,G,T,H int32
var U,V,g,h,i,j,W,X,r,c,s,Y,I,Z,d,k int32
var aa,ab,J,ac,ad,ae,af int64
l=0
K=m.G0
b=K-32
m.G0=b
e= *_i32(a,uint32(l0)+28)
if e==l{goto d
}
if 5<=uint32(e){goto i
}
n=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=4{goto j
}
aa= *_i64(a,uint32(n))
*_i64(a,uint32(b)+24)=aa
o=0
g:v=1
if e==v{goto k
}
p=l0- -64
w=int32(*_u8(a,uint32(l0)+72))
if w!=4{goto l
}
ab= *_i64(a,uint32(p))
z=0
J=ab
m: *_i64(a,uint32(b)+16)=J
A=z
n:if uint32(e)<=2{goto o
}
B=l0+80
C=7
D=9
E=int32(*_u8(a,uint32(l0)+88))
if E==C{goto p
}
if E!=1{goto q
}
f=0
r:if e!=4{goto s
}
q=l0+96
F=int32(*_u8(a,uint32(l0)+104))
if F==4{goto t
}
G=1
if F==G{goto u
}
H=4
U=Fn11526(m,q,b+8,H)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto h
}
g=q
h=H
i=G
j=D
b:Fn11503(m,j,h,0,i,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d:m.G0=b+32
return
e:if o!=0{goto d
}
*_i32(a,uint32(k)+40)=4
af= *_i64(a,uint32(b)+24)
*_i64(a,uint32(k)+32)=af
goto d
c:if A!=0{k=d
goto e
}
*_i32(a,uint32(d)+56)=4
ae= *_i64(a,uint32(b)+16)
*_i64(a,uint32(d)+48)=ae
k=d
goto e
f:if f==0{d=c
goto c
}
s= *_i32(a,uint32(f))
Y= *_i32(a,uint32(f)+4)
I= *_i32(a,uint32(f)+8)
*_i32(a,uint32(c)+88)=I
*_i32(a,uint32(c)+84)=Y
*_i32(a,uint32(c)+80)=s
if I&65280==0{d=c
goto c
}
Z= *_i32(a,uint32(s))
*_i32(a,uint32(s))=Z+1
d=c
goto c
h:r= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(r)+72)=4
ad= *_i64(a,uint32(b)+8)
*_i64(a,uint32(r)+64)=ad
c=r
goto f
t:ac= *_i64(a,uint32(q))
*_i64(a,uint32(b)+8)=ac
goto h
k:X= *_i32(a,uint32(l0)+16)
k=X
goto e
i:Fn11502(m,0,4)
a=m.M
L=m.ExcPending
if L==0{g=0
h=l
i=l
j=1
goto b
}
a:return
v:N=Fn11526(m,n,b+24,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto w
}
o=0
goto g
j:u=1
if t!=u{goto v
}
*_i64(a,uint32(b)+24)=0
o=1
goto g
w:g=n
h=u
i=1
j=9
goto b
x:A=0
goto n
l:x=1
if w==x{z=v
J=0
goto m
}
y=2
P=Fn11526(m,p,b+16,y)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto x
}
g=p
h=y
i=x
j=9
goto b
o:R= *_i32(a,uint32(l0)+16)
d=R
goto c
p:f=B
goto r
q:g=B
h=3
i=C
j=D
goto b
s:S= *_i32(a,uint32(l0)+16)
c=S
goto f
u:T= *_i32(a,uint32(l0)+16)
c=T
goto f
}
func Fn997(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,I,b,l,J,d,K,L,n,o,N,e,f,O,P,p int32
var q,Q,g,h,r,s,R,t,S,T,U,i,j,V,u,W int32
var v,X,Y,Z,w,aa,x,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,al,am,an,ao,ap,aq,y,z,A,B,C,D,E,F,G int32
var ar int32
var H,as,k int64
_=aj
c=0
I=m.G0
b=I-304
m.G0=b
*_i32(a,uint32(b)+292)=c
*_i32(a,uint32(b)+288)=c
l= *_i32(a,uint32(l0)+28)
if l&-2!=2{goto h
}
d=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto i
}
n=1
o=Fn11520(m,d,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if o==0{y=d
z=n
goto c
}
e=o
j:f=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==6{goto k
}
p=2
q=Fn11520(m,f,p)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if q==0{y=f
z=p
goto c
}
g=q
l:if l!=2{goto m
}
n:R= *(*int32)(unsafe.Add(a,_consts[0]))
i=R
o: *(*int32)(unsafe.Add(a,_consts[1]))=b+16
j= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b+284))=j
V= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+12)=V+1
u=e+20
W= *_i32(a,uint32(e)+16)
v=0
X=Fn1060(m,b+292,u,u+W,v,v,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto p
}
w=g+20
aa= *_i32(a,uint32(g)+16)
x=0
ab=Fn1060(m,b+288,w,w+aa,x,x,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto q
}
ae= *_i32(a,uint32(b)+292)
af= *_i32(a,uint32(b)+288)
ag=Fn1036(m,ae,af,b+284,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto r
}
al= *_i32(a,uint32(b)+284)
am=Fn1051(m,al,i)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=am
b:Fn1045(m,b+292)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn1045(m,b+288)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn1045(m,b+284)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[1]))=0
d:m.G0=b+304
return
e:Fn11503(m,G,F,0,E,D)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto d
h:Fn11502(m,2,3)
a=m.M
J=m.ExcPending
if J==0{D=c
E=0
F=c
G=1
goto e
}
a:return
f:D=A
E=B
F=C
G=9
goto e
c:A=y
B=4
C=z
goto f
i:L= *_i32(a,uint32(d))
e=L
goto j
k:P= *_i32(a,uint32(f))
g=P
goto l
g:if 2147483648<=uint64(k){goto s
}
i=base.I32_wrap_i64(k)
goto o
t:as= *_i64(a,uint32(b)+296)
k=as
goto g
u:H= *_i64(a,uint32(h))
*_i64(a,uint32(b)+296)=H
k=H
goto g
v:t=3
S=Fn11526(m,h,b+296,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto t
}
A=h
B=s
C=t
goto f
m:h=l0+80
r=int32(*_u8(a,uint32(l0)+88))
if r==4{goto u
}
s=1
if r!=s{goto v
}
*_i64(a,uint32(b)+296)=0
goto n
s: *_i32(a,uint32(b))=2147483647
Fn11511(m,3,9102204,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto d
p:Fn11511(m,1,9057686,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
q:Fn11511(m,2,9057686,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
r:ai= *(*int32)(unsafe.Add(a,_consts[3]))
aj=Fn11991(m,ai,0,8698491,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
goto b
}
func Fn998(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,I,b,l,J,d,K,L,n,o,N,e,f,O,P,p int32
var q,Q,g,h,r,s,R,t,S,T,U,i,j,V,u,W int32
var v,X,Y,Z,w,aa,x,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,al,am,an,ao,ap,aq,y,z,A,B,C,D,E,F,G int32
var ar int32
var H,as,k int64
_=aj
c=0
I=m.G0
b=I-304
m.G0=b
*_i32(a,uint32(b)+292)=c
*_i32(a,uint32(b)+288)=c
l= *_i32(a,uint32(l0)+28)
if l&-2!=2{goto h
}
d=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto i
}
n=1
o=Fn11520(m,d,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if o==0{y=d
z=n
goto c
}
e=o
j:f=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==6{goto k
}
p=2
q=Fn11520(m,f,p)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if q==0{y=f
z=p
goto c
}
g=q
l:if l!=2{goto m
}
n:R= *(*int32)(unsafe.Add(a,_consts[0]))
i=R
o: *(*int32)(unsafe.Add(a,_consts[1]))=b+16
j= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b+284))=j
V= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+12)=V+1
u=e+20
W= *_i32(a,uint32(e)+16)
v=0
X=Fn1060(m,b+292,u,u+W,v,v,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto p
}
w=g+20
aa= *_i32(a,uint32(g)+16)
x=0
ab=Fn1060(m,b+288,w,w+aa,x,x,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto q
}
ae= *_i32(a,uint32(b)+292)
af= *_i32(a,uint32(b)+288)
ag=Fn1038(m,ae,af,b+284,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto r
}
al= *_i32(a,uint32(b)+284)
am=Fn1051(m,al,i)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=am
b:Fn1045(m,b+292)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn1045(m,b+288)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn1045(m,b+284)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[1]))=0
d:m.G0=b+304
return
e:Fn11503(m,G,F,0,E,D)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto d
h:Fn11502(m,2,3)
a=m.M
J=m.ExcPending
if J==0{D=c
E=0
F=c
G=1
goto e
}
a:return
f:D=A
E=B
F=C
G=9
goto e
c:A=y
B=4
C=z
goto f
i:L= *_i32(a,uint32(d))
e=L
goto j
k:P= *_i32(a,uint32(f))
g=P
goto l
g:if 2147483648<=uint64(k){goto s
}
i=base.I32_wrap_i64(k)
goto o
t:as= *_i64(a,uint32(b)+296)
k=as
goto g
u:H= *_i64(a,uint32(h))
*_i64(a,uint32(b)+296)=H
k=H
goto g
v:t=3
S=Fn11526(m,h,b+296,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto t
}
A=h
B=s
C=t
goto f
m:h=l0+80
r=int32(*_u8(a,uint32(l0)+88))
if r==4{goto u
}
s=1
if r!=s{goto v
}
*_i64(a,uint32(b)+296)=0
goto n
s: *_i32(a,uint32(b))=2147483647
Fn11511(m,3,9102204,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto d
p:Fn11511(m,1,9057686,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
q:Fn11511(m,2,9057686,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
r:ai= *(*int32)(unsafe.Add(a,_consts[3]))
aj=Fn11991(m,ai,0,8698476,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
goto b
}
func Fn1206(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var I,b,u,v,k,l,e,J,K,n,w,o,x,p,L,y int32
var N,O,P,Q,f,R,S,z,T,U,g,c,A,V,q,W int32
var X,Y,d,Z,B,aa,h,ab,ac,r,ad,ae,s,af,ag,C int32
var ah,ai,D,aj,E,ak,al,F,am,i,an,ao,ap,aq,j int32
var t,G,ar,as,at,au,av,aw,ax,ay,H int64
_=O
I=m.G0
b=I-96
m.G0=b
u=l4+4
if b!=0{goto f
}
v=l4+28
g:k= *_i32(a,uint32(u))
*_i32(a,uint32(v))=k
if k!=0{goto h
}
l=0
i:if l!=0{goto j
}
k:j=1
c:m.G0=b+96
return j
l:L= *_i32(a,uint32(e))
y=b+80
N= *(*int32)(unsafe.Add(a,_consts[4]))
O=Fn11547(m,y,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(y))
f=Q-504
Fn1148(m,f)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(f))=l1
Fn1149(m,f,L-504)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
z=Fn13257(m,l2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+72)=775
*_i32(a,uint32(b)+64)=z
Fn13263(m,z)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if l2!=0{goto m
}
n:ar= *_i64(a,uint32(e))
as= *_i64(a,uint32(e)+8)
at= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+40)=at
au= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+32)=au
*_i64(a,uint32(b)+8)=as
*_i64(a,uint32(b))=ar
av= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+16)=av
aw= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+24)=aw
B= *_i32(a,uint32(l4)+32)
aa=int32(*_u8(a,uint32(B)+6))
if aa&4==0{s=B
goto d
}
h=Fn11446(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l4)+32)
base.MemoryCopy(m,h,ac,int32(156))
r= *_i32(a,uint32(h)+8)
ad=int32(*_u8(a,uint32(r)+4))
if ad&64!=0{s=h
goto d
}
ae= *_i32(a,uint32(r))
*_i32(a,uint32(r))=ae+1
s=h
d:af= *_i32(a,uint32(l4)+44)
ag= *_i32(a,uint32(l4)+40)
C=0
Fn12023(m,s,af,ag,b+48,3,b,C,C)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*_u8(a,uint32(b)+73))
if ai==0{goto e
}
D= *_i32(a,uint32(b)+64)
aj= *_i32(a,uint32(D))
E=aj-1
*_i32(a,uint32(D))=E
if E!=0{goto e
}
ak= *_i32(a,uint32(b)+64)
Fn13802(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e:F=1
am=int32(*_u8(a,uint32(b)+56))
if am==0{j=F
goto c
}
i=b+48
an=int32(*_u8(a,uint32(i)+8))
if an==4{goto o
}
ay=Fn13641(m,i,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn13803(m,i)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
H=ay
p:if H!=1{goto q
}
*_i32(a,uint32(f))=0
j=F
goto c
f:v=b
goto g
h:l=k+8
goto i
j:e=l
r:J= *_i32(a,uint32(e))
K= *_i32(a,uint32(J-504))
if K==l0{goto l
}
if b!=0{goto s
}
n=l4+28
t:w= *_i32(a,uint32(n))
if w==0{goto u
}
o= *_i32(a,uint32(w))
*_i32(a,uint32(n))=o
if o!=0{goto v
}
x=0
w:p=x
x:if p!=0{e=p
goto r
}
goto k
s:n=b
goto t
u:p=0
goto x
v:x=o+8
goto w
a:return 0
m:g=0
t=0
y:c=0
if l3==c{d=c
goto b
}
A= *_i32(a,uint32(l3))
if A==0{d=c
goto b
}
V= *_i32(a,uint32(A))
if V!= -1059136595{d=c
goto b
}
q= *_i32(a,uint32(l3)+4)
if q==0{d=c
goto b
}
W= *_i32(a,uint32(q)+116)
if uint32(W)<=uint32(g){d=c
goto b
}
X= *_i32(a,uint32(q)+112)
Y= *_i32(a,uint32(X+g<<2))
d=Y
b:Fn11563(m,b- -64,t,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
G=t+1
if base.I64_extend_i32_u(l2)!=G{g=g+1
t=G
goto y
}
goto n
o:ax= *_i64(a,uint32(i))
H=ax
goto p
q:Fn13516(m,u,b+80)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
j=0
goto c
}
func Fn2391(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,y,z,A,B,d,C,D,E,F,h,G,i int32
var j,k,H,I,l,n,o,J,c,K,L,N,O,P,p,q int32
var r,Q,R,S,e,T,U,V,W,X,Y,Z,aa,g,s,ab int32
var ac,ad,ae int32
var f,t,af,u,ag,ah int64
_,_,_,_,_=D,K,N,X,ac
v=m.G0
b=v-112
m.G0=b
*_i64(a,uint32(b)+80)=2
*_i64(a,uint32(b)+72)=0
w= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+60))=b+72
*_i32(a,uint32(b+56))=b+80
*_i32(a,uint32(b+52))=b+92
*_i32(a,uint32(b+48))=b+100
x= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(b)+36)=x
*_i32(a,uint32(b)+44)=b+96
*_i32(a,uint32(b)+40)=b+104
*_i32(a,uint32(b)+32)=b+108
y=Fn11538(m,w,8792692,b+32)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
A= *_i32(a,uint32(b)+108)
B= *_i32(a,uint32(A))
d= *_i32(a,uint32(B-8))
if d==0{goto g
}
f= *_i64(a,uint32(b)+80)
if uint64(f-3)<=18446744073709551613{goto h
}
t= *_i64(a,uint32(b)+72)
h= *_i32(a,uint32(d)+uint32(_consts[7]))
if h!=0{goto d
}
if t!= -1{goto d
}
*_i64(a,uint32(b)+72)=0
e:P= *_i32(a,uint32(b)+104)
if f==1{goto i
}
p=9136329
j:q=0
r=Fn11241(m,P,p,8,q,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if r!=0{e=r
goto c
}
k:R= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b))=R
Fn10898(m,0,2,8617021,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+112
return
a:return
g:C= *(*int32)(unsafe.Add(a,_consts[6]))
D=Fn11970(m,C,9048492,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
h:Fn11511(m,4,9168283,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
c:T= *_i32(a,uint32(b)+100)
U= *_i32(a,uint32(b)+92)
ah= *_i64(a,uint32(b)+72)
V=Fn2423(m,d,e,T,U,base.I32_wrap_i64(f),ah)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn11207(m,e,3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if V==0{goto l
}
*_i32(a,uint32(l1)+8)=3
goto b
d:if h==0{goto e
}
if t==0{goto e
}
G= *_i32(a,uint32(b)+104)
if f==1{goto m
}
i=9510936
n:j=0
k=Fn11241(m,G,i,8,j,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if k==0{goto o
}
c=k
p:u= *_i64(a,uint32(b)+72)
if u== -1{goto q
}
N=Fn11225(m,c,u,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e=c
goto c
m:i=9510920
goto n
o:I= *_i32(a,uint32(b)+104)
af= *_i64(a,uint32(b)+80)
if af==1{goto r
}
l=9136329
s:n=0
o=Fn11241(m,I,l,8,n,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if o==0{goto k
}
c=o
goto p
r:l=8451849
goto s
q:K=Fn11225(m,c,0,2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
ag= *_i64(a,uint32(c)+120)
*_i64(a,uint32(b)+72)=ag
e=c
goto c
i:p=8451849
goto j
l:Z= *_i32(a,uint32(b)+104)
aa=m.G0
g=aa-16
m.G0=g
s=Fn14097(m,Z,g+12,28254700,28254704,1)
a=m.M
if s== -1{goto t
}
ab= *(*int32)(unsafe.Add(a,_consts[8]))
ac=Fn37760(m,s,ab)
a=m.M
u:m.G0=g+16
ad=int32(*_u8(a,uint32(d)+148))
if ad!=0{goto v
}
f: *_i32(a,uint32(l1)+8)=2
goto b
t: *(*int32)(unsafe.Add(a,_consts[9]))=44
goto u
v: *_i32(a,uint32(b)+16)=d+148
Fn10898(m,0,2,8635152,b+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto f
goto f
}
func Fn2442(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,c,U,z,V,h,W,i,d,X,Y,j,Z,A,aa,q int32
var r,B,C,D,k,E,l,F,ab,s,ac,ad,ae,t,af,ag int32
var ah,G,ai,aj,n,u,e,ak,v,H,al,am,f,o,I,J int32
var an,ao,g,ap,aq,ar,K,L,as,N,O,at,au,av,P,b int32
var aw,ax,ay,w,Q,p,az,aA,R,aB,x,y,aC,aD int32
var S int64
T=m.G0
c=T-32
m.G0=c
U= *_i32(a,uint32(l0)+28)
if U!=2{goto g
}
i=l0+48
d= *(*int32)(unsafe.Add(a,_consts[10]))
X=int32(*_u8(a,uint32(l0)+56))
if X==8{goto h
}
s=d
i:if s==0{goto j
}
ad= *_i32(a,uint32(s)+4)
Fn11503(m,3,1,ad+20,0,i)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c:m.G0=c+32
return
g:z=2
Fn11502(m,z,z)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
h=0
Fn11503(m,1,h,h,h,h)
a=m.M
W=m.ExcPending
if W==0{goto c
}
a:return
d:t=l0- -64
af=int32(*_u8(a,uint32(l0)+72))
if af!=7{goto k
}
ah= *_i32(a,uint32(t))
G= *_i32(a,uint32(ah)+24)
if G==0{goto l
}
aj= *_i32(a,uint32(i))
n= *_i32(a,uint32(aj-8))
u=0
e=Fn11465(m,G,4,u)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
v= *_i32(a,uint32(t))
H= *_i32(a,uint32(v)+20)
if H!=0{goto m
}
p=u
n:az=Fn2686(m,4,p)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto f
}
R= *_i32(a,uint32(n)+uint32(_consts[11]))
if R!=0{goto o
}
p:x=p<<2
y=Fn11474(m,x)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(n)+uint32(_consts[11]))=y
if y==0{goto f
}
if x!=0{goto q
}
r: *_i32(a,uint32(n)+uint32(_consts[12]))=0
*_i32(a,uint32(n)+uint32(_consts[13]))=p
f:Fn11415(m,e)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto c
h:if d==0{goto d
}
Y= *_i32(a,uint32(i))
j= *_i32(a,uint32(Y)+16)
if j==d{goto d
}
Z=int32(*_u8(a,uint32(d)+16))
if Z&1!=0{goto s
}
D=j
t:k= *_i32(a,uint32(D)+8)
E=base.B2i32(k==d)
if k==d{l=E
goto e
}
if k!=0{D=k
goto t
}
l=E
e:F=l
u:if F!=0{goto d
}
ab= *(*int32)(unsafe.Add(a,_consts[10]))
s=ab
goto i
s:A= *_i32(a,uint32(j)+312)
if A==0{goto v
}
aa= *_i32(a,uint32(j)+328)
q=aa
r=A-1
w:B= *_i32(a,uint32(q))
C=base.B2i32(B==d)
if B==d{l=C
goto e
}
if r!=0{q=q+4
r=r-1
goto w
}
l=C
goto e
v:F=0
goto u
j:Fn11503(m,9,1,0,18,i)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
k:Fn11503(m,9,2,0,6,t)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto c
l:Fn11516(m,2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
m:al= *_i32(a,uint32(v)+8)
am= *_i32(a,uint32(v)+16)
f=am
o=u
I=H
x:J=int32(*_u8(a,uint32(f+8)))
if J!=0{goto y
}
w=o
z:Q=I-1
if Q!=0{f=f+(32-al<<2&16)
o=w
I=Q
goto x
}
p=w
goto n
y:an=0
*_u8(a,uint32(c)+31)=uint8(an)
if J==10{goto A
}
g=f
B:S=Fn13638(m,g,c+31)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=int32(*_u8(a,uint32(c)+31))
if aq==1{goto C
}
if uint64(S-2147483648)<=18446744069414584319{goto D
}
*_u32(a,uint32(e+o<<2))=uint32(S)
w=o+1
goto z
A:ao= *_i32(a,uint32(f))
g=ao+8
goto B
C:Fn11415(m,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
K=int32(*_u8(a,uint32(g)+8))
if K==10{goto E
}
N=g
O=K
F:switch O&255-2{case 0,1,16:goto G
case 2:goto H
case 3:goto I
case 4:goto J
case 5:goto K
case 6:goto L
case 7:goto M
case 8,9,13,15:goto N
case 10:goto O
case 11:goto P
case 12:goto Q
case 14:goto R
case 17:goto S
default:P=8793884
}
T:b=P
b: *_i32(a,uint32(c))=b
Fn11510(m,2,8752403,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto c
G:P=8787396
goto T
N:base.Wasm_trap_unreachable()
for{}
S:b=8524527
goto b
R:b=9023364
goto b
Q:b=9017202
goto b
K:b=8423666
goto b
P:b=8952703
goto b
O:b=8952984
goto b
M:b=8987399
goto b
J:b=8850815
goto b
I:b=8524692
goto b
H:b=8482294
goto b
L:at= *_i32(a,uint32(N))
au= *_i32(a,uint32(at)+16)
av= *_i32(a,uint32(au)+4)
b=av+20
goto b
E:L= *_i32(a,uint32(g))
as=int32(*_u8(a,uint32(L)+16))
N=L+8
O=as
goto F
D:Fn11415(m,e)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i64(a,uint32(c)+16)=9223372034707292160
Fn11511(m,2,9101396,c+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto c
o:Fn11415(m,R)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto p
q:base.MemoryCopy(m,y,e,x)
goto r
}
func Fn3049(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,E,F,G,s,l,H,n,I,o,J,p,q,K,t int32
var L,u,v,N,O,w,P,Q,R,e,r,S,c,d,T,U int32
var V,i,W,X,j,Y,x,y,z,A,Z,aa,ab,g,ac,B int32
var k,ad,ae,C,af,h int32
var D int64
f=m.G0
b=f+ -64
m.G0=b
*_i32(a,uint32(b)+56)=0
D=0
*_i64(a,uint32(b)+40)=D
*_i64(a,uint32(b)+32)=D
E= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=f+ -4
*_i32(a,uint32(b)+20)=f+ -24
*_i32(a,uint32(b)+24)=f+ -8
*_i32(a,uint32(b)+28)=f+ -12
F=Fn11538(m,E,9600102,f+-48)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!= -1{goto g
}
h:m.G0=b- -64
return
a:return
g:s= *_i32(a,uint32(b)+56)
if s==0{goto i
}
K= *_i32(a,uint32(b)+52)
if uint32(K)<64{u=s
goto d
}
*_i32(a,uint32(b))=64
t=2
Fn10898(m,0,t,8553942,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h=t
b: *_i32(a,uint32(l1)+8)=h
goto h
d:v= *_i32(a,uint32(b)+60)
N= *_i32(a,uint32(v)+16)
O= *_i32(a,uint32(b)+40)
w=Fn3050(m,f+-32,v+20,N,u,0,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+56)
Fn3040(m,w,Q,9335120)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e= *_i32(a,uint32(b)+32)
if w==0{goto j
}
k=2
if e==0{h=k
goto b
}
ad=int32(*_u8(a,uint32(e)+4))
if ad&64!=0{h=k
goto b
}
ae= *_i32(a,uint32(e))
C=ae-1
*_i32(a,uint32(e))=C
if C!=0{h=k
goto b
}
Fn11415(m,e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
h=k
goto b
i:l= *(*int32)(unsafe.Add(a,_consts[14]))
if l!=0{goto k
}
l:n= *(*int32)(unsafe.Add(a,_consts[15]))
if n!=0{goto m
}
n:o= *(*int32)(unsafe.Add(a,_consts[16]))
if o!=0{goto o
}
p:p=9370927
e:q=p
q: *_i32(a,uint32(b)+56)=q
u=q
goto d
k:H=int32(*_u8(a,uint32(l)))
if H!=0{q=l
goto q
}
goto l
m:I=int32(*_u8(a,uint32(n)))
if I!=0{p=n
goto e
}
goto n
o:J=int32(*_u8(a,uint32(o)))
if J!=0{p=o
goto e
}
goto p
j:if e!=0{goto r
}
ab= *(*int32)(unsafe.Add(a,_consts[17]))
g=ab
c: *_i32(a,uint32(l1))=g
ac=int32(*_u8(a,uint32(g)+4))
if ac&64!=0{goto s
}
B=262
t:h=B
goto b
r:r=0
S= *_i32(a,uint32(e)+16)
*_u8(a,uint32(e+S)+20)=uint8(r)
c= *_i32(a,uint32(b)+32)
if c==r{g=r
goto c
}
d= *_i32(a,uint32(c)+16)
T= *_i32(a,uint32(b)+36)
if uint32(T)<=uint32(d){goto u
}
U=int32(*_u8(a,uint32(c)+4))
if U&64!=0{goto f
}
V= *_i32(a,uint32(c))
if V!=1{goto f
}
i=Fn11467(m,c,1,d,24)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+16)=d
X= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=X& -513
*_i32(a,uint32(b)+36)=d
g=i
goto c
u:g=c
goto c
f:j=Fn11462(m,(d+28)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(j)+16)=d
*_i64(a,uint32(j))=94489280513
*_i64(a,uint32(j)+8)=0
x= *_i32(a,uint32(c)+16)
if uint32(d)<uint32(x){goto v
}
y=x
w:z=y+1
if z!=0{goto x
}
y:Z=int32(*_u8(a,uint32(c)+4))
if Z&64==0{goto z
}
A: *_i32(a,uint32(b)+36)=d
g=j
goto c
v:y=d
goto w
x:A=20
base.MemoryCopy(m,j+A,c+A,z)
goto y
z:aa= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aa-1
goto A
s:B=6
goto t
}
func Fn3485(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,I,b,l,J,d,n,K,e,L,N,o,p,O,f,q int32
var g,P,r,Q,R,h,S,s,T,U,t,u,v,w,x,y int32
var z,A,B,V,C,W,D,X,Y,Z,c,i,E,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,j,F,aj,ak,al,am,an,ao,ap,G int32
var aq,ar,as,at,au int32
var H,av,aw,ax,ay int64
_,_,_=ae,ao,as
k=0
I=m.G0
b=I-80
m.G0=b
l= *_i32(a,uint32(l0)+16)
H=0
*_i64(a,uint32(b)+72)=H
*_i64(a,uint32(b)+64)=H
Fn3105(m,l-16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if uint32(d-4)<=4294967292{goto e
}
e=l0+48
L=int32(*_u8(a,uint32(l0)+56))
if L==6{goto f
}
o=1
p=Fn11520(m,e,o)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if p!=0{f=p
goto d
}
v=e
w=o
x=4
g:y=9
z=v
A=x
B=w
h:Fn11503(m,y,B,0,A,z)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=b+80
return
a:return
c:C=l-8
W= *_i32(a,uint32(C))
if W!=0{goto i
}
if q==0{goto j
}
if 157<=uint32(q){goto k
}
c=f+20
l:i=0
E=Fn34401(m,b+28,c,i,i,i)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn34414(m,E)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=int32(*_u8(a,uint32(ab)))
ae=Fn34397(m,E)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ad==0{goto m
}
*_i32(a,uint32(b)+24)=0
ax= *_i64(a,uint32(b)+72)
if 3<=uint64(ax){goto n
}
ay= *_i64(a,uint32(b)+64)
if 3<=uint64(ay){goto o
}
j=0
F=Fn34401(m,b+28,c,j,j,j)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+72)
al= *_i32(a,uint32(b)+64)
am=Fn32264(m,F,ak,al,b+24)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(C))=am
ao=Fn34397(m,F)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
G= *_i32(a,uint32(b)+24)
if G<=0{goto b
}
Fn3101(m,G,9059657)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *(*int32)(unsafe.Add(a,_consts[18]))
as=Fn11970(m,ar,9059657,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
e:n=1
Fn11502(m,n,3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
y=n
z=k
A=0
B=k
goto h
d:q= *_i32(a,uint32(f)+16)
if d==1{goto c
}
g=l0- -64
P=int32(*_u8(a,uint32(l0)+72))
if P==4{goto p
}
r=2
Q=Fn11526(m,g,b+72,r)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{t=g
u=r
goto q
}
r:if d!=3{goto c
}
h=l0+80
S=int32(*_u8(a,uint32(l0)+88))
if S==4{goto s
}
s=3
T=Fn11526(m,h,b- -64,s)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto c
}
t=h
u=s
q:v=t
w=u
x=0
goto g
f:N= *_i32(a,uint32(e))
f=N
goto d
p:av= *_i64(a,uint32(g))
*_i64(a,uint32(b)+72)=av
goto r
s:aw= *_i64(a,uint32(h))
*_i64(a,uint32(b)+64)=aw
goto c
i:D=0
Fn13876(m,D,9036861,D)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
k: *_i32(a,uint32(b)+16)=156
Fn11511(m,1,8553715,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
j:Y=Fn3107(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=Y
goto l
m: *_i32(a,uint32(b))=c
Fn11511(m,1,9018444,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
n:Fn11511(m,2,9206843,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
o:Fn11511(m,3,9177000,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
goto b
}
func Fn4035(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,b,c,z,A,p,B,d,q,C,D,E,e,F,G int32
var H,f,g,h,r,I,i,s,J,K,L,N,j,t,O,u int32
var v,w,P,x,Q,y,k,R,S,T,l int32
n= *_i32(a,uint32(l1))
if uint32(n)<uint32(l2){goto d
}
e:return 0
d:o=n
f:b= *_i32(a,uint32(o))
if uint32(b)<=127{goto g
}
if b!=8364{goto h
}
e= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(l0)+8)
if e==F{goto i
}
*_i32(a,uint32(l0)+12)=e+1
G= *_i32(a,uint32(l0)+4)
H=128
*_u8(a,uint32(G+e))=uint8(H)
a:T= *_i32(a,uint32(l1))
l=T+4
*_i32(a,uint32(l1))=l
if uint32(l)<uint32(l2){o=l
goto f
}
goto e
g:c= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(l0)+8)
if c!=z{*_i32(a,uint32(l0)+12)=c+1
A= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(A+c))=uint8(b)
goto a
}
return 15
j:if 65510<uint32(b){goto b
}
if uint32(b)<=40891{goto k
}
if uint32(b)<57344{goto b
}
if b==65510{goto b
}
f=27737152
g= -114688
c:h=int32(*_u16(a,uint32(g+(f+b<<1))))
if h!=65535{goto l
}
b:r= *_i32(a,uint32(l0)+16)
if r==0{goto m
}
I= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(l0)+12)
if uint32(I)<uint32(i+s){goto n
}
if i!=0{goto o
}
p:K= *_i32(a,uint32(l0)+12)
L= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=K+L
goto a
h:if b!=58853{goto j
}
p= *_i32(a,uint32(l0)+16)
if p==0{goto q
}
B= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+20)
q= *_i32(a,uint32(l0)+12)
if uint32(B)<uint32(d+q){goto r
}
if d!=0{goto s
}
t:D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=D+E
goto a
q:return 1
r:return 15
s:C= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,C+q,p,d)
goto t
i:return 15
l:N= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+12)
if uint32(N)<uint32(j+2){goto u
}
t=1
*_i32(a,uint32(l0)+12)=j+t
O= *_i32(a,uint32(l0)+4)
u=65535
v=190
w=base.I32_div_u_s(h&u,v)
P=w-127
*_u8(a,uint32(O+j))=uint8(P)
x= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=x+t
Q= *_i32(a,uint32(l0)+4)
y=x+Q
k=h-w*v
if uint32(k&u)<=62{goto v
}
S=k+65
*_u8(a,uint32(y))=uint8(S)
goto a
k:if uint32(b-164)<942{goto w
}
if uint32(b)<=7742{goto b
}
f=27670848
g= -15486
goto c
w:f=27668960
g= -328
goto c
m:return 1
n:return 15
o:J= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,J+s,r,i)
goto p
u:return 15
v:R=k|64
*_u8(a,uint32(y))=uint8(R)
goto a
}
func Fn4145(m*base.Module,l0 int32)int32{a:=m.M
var b,N,n,O,o,P,p,Q,q,R,r,S,s,T,t,U int32
var u,V,h,W,f,g,i,v,X,c,Y,j,w,Z,x,aa int32
var y,ab,z,ac,A,ad,B,ae,C,af,D,ag,E,ah,F,G int32
var ai,d,H,aj,ak,I,e,k,l int32
var J,K,L int64
if l0==0{goto g
}
b=Fn4329(m,1,148)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0))=b
if b==0{i=3
goto d
}
n=Fn3747(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+28)=n
o=Fn3776(m,n,1024)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if o!=0{g=o
goto c
}
*_i32(a,uint32(b)+32)=0
p=Fn3740(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+36)=p
q=Fn3758(m,p,4096,48)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if q!=0{g=q
goto c
}
r=Fn3740(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+40)=r
s=Fn3758(m,r,4096,40)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if s!=0{g=s
goto c
}
t=Fn3740(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+44)=t
u=Fn3741(m,t,16,8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if u!=0{g=u
goto c
}
h=Fn4327(m,16384)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+64)=h
if h==0{i=2
goto d
}
*_i32(a,uint32(b)+68)=h
f=0
*_i32(a,uint32(b)+48)=f
J=0
*_i64(a,uint32(b)+20)=J
*_u8(a,uint32(b)+128)=uint8(f)
*_i64(a,uint32(b)+12)=J
*_i32(a,uint32(b)+8)=3086
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=3087
*_i64(a,uint32(b)+140)=4294967296
*_i32(a,uint32(b)+124)=f
*_i32(a,uint32(b)+72)=h+16384
g=f
c:i=g
d:if i!=0{l=i
goto e
}
v= *_i32(a,uint32(l0))
X= *_i32(a,uint32(v)+120)
*_i32(a,uint32(v)+120)=X|16
c=Fn4329(m,1,68)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l0)+4)=c
j= *_i32(a,uint32(l0))
if c==0{k=3
goto f
}
if j==0{k=9
goto f
}
w=Fn3747(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(c)+16)=w
x=Fn3748(m,w,128)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if x!=0{e=x
goto b
}
y=Fn3747(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(c)+20)=y
z=Fn3748(m,y,128)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if z!=0{e=z
goto b
}
A=Fn3740(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(c)+24)=A
B=Fn3741(m,A,64,4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if B!=0{e=B
goto b
}
C=Fn3740(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(c)+28)=C
D=Fn3741(m,C,16,8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if D!=0{e=D
goto b
}
E=Fn3740(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(c)+36)=E
F=16
G=Fn3741(m,E,F,F)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if G!=0{e=G
goto b
}
d=j
h:if d==0{goto i
}
H= *_i32(a,uint32(d)+140)
if H!=0{d=H
goto h
}
aj= *_i32(a,uint32(d)+144)
*_i32(a,uint32(d)+144)=aj+1
i: *_i32(a,uint32(c)+64)=1
K=0
*_i64(a,uint32(c)+56)=K
*_i32(a,uint32(c)+48)=3181
ak=256
*_u16(a,uint32(c)+40)=uint16(ak)
I=0
*_i32(a,uint32(c)+12)=I
*_i64(a,uint32(c)+4)=K
*_i32(a,uint32(c))=d
*_i32(a,uint32(j)+12)=c
*_i32(a,uint32(j)+8)=3182
e=I
b:k=e
f:if k!=0{l=k
goto e
}
L=0
*_i64(a,uint32(l0)+16)=L
*_i64(a,uint32(l0)+8)=L
*_i32(a,uint32(l0)+28)=1
l=0
e:return l
g:return 3
a:return 0
}
func Fn4187(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,t,u,h,v,w,x,y,z,i,A,B,C,j,D int32
var E,c,F,G,H,I,J,K,L,g,N,k,O,P,l,Q int32
var n,o,R,S,p,T,U,d,V,W,X,q,Y,Z,aa,b int32
var ab int32
var e,f int64
r=m.G0
s=m.G4
if r-s<65536{goto c
}
t=m.G0
m.G0=t-32
u=int32(*_u8(a,uint32(l1)))
switch u{case 0:goto d
default:case 9,10,12,13,32:goto e
case 34:goto f
case 39:goto g
case 62:goto h
}
i: *_i32(a,uint32(l0))=3109
q= *_i32(a,uint32(l0)+32)
Y= *_i32(a,uint32(q)+44)
*_i32(a,uint32(q)+44)=Y|4
Z= *_i32(a,uint32(l0)+44)
Fn3912(m,Z,l1,27)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b=l1
b:ab=m.G0
m.G0=ab+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:I=int32(*_u8(a,uint32(l0)+128))
if I!=1{goto i
}
J= *_i32(a,uint32(l0)+44)
K= *_i32(a,uint32(l0)+80)
Fn3912(m,J,K,14)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g= *_i32(a,uint32(l0)+32)
N= *_i32(a,uint32(g)+44)
k=N|4
*_i32(a,uint32(g)+44)=k
O=int32(*_u8(a,uint32(l0)+120))
if O&16!=0{goto j
}
Fn4163(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
l= *_i32(a,uint32(l0)+32)
Q= *_i32(a,uint32(l)+44)
n=l
o=Q
k:if o&1!=0{goto l
}
p=n
m:T= *_i32(a,uint32(l0)+12)
U= *_i32(a,uint32(l0)+8)
d=m.T0[U].(func(*base.Module,int32,int32,int32)int32)(m,l0,p,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto n
}
f=0
*_i64(a,uint32(d)+40)=f
*_i64(a,uint32(d)+32)=f
*_i64(a,uint32(d)+24)=f
*_i64(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=f
*_i64(a,uint32(d))=f
X= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=X
b=l2
goto b
h: *_i32(a,uint32(l0))=3087
h= *_i32(a,uint32(l0)+32)
v= *_i32(a,uint32(h)+44)
*_i32(a,uint32(h)+44)=v|4
w= *_i32(a,uint32(l0)+44)
Fn3912(m,w,l1,24)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=int32(*_u8(a,uint32(l0)+120))
if y&16==0{goto o
}
p:i= *_i32(a,uint32(l0)+32)
A=int32(*_u8(a,uint32(i)+44))
if A&1!=0{goto q
}
j=i
r:D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(l0)+8)
c=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,l0,j,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto s
}
e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
H= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=H
b=l1+1
goto b
g: *_i32(a,uint32(l0))=3115
b=l1+1
goto b
f: *_i32(a,uint32(l0))=3114
b=l1+1
goto b
e:b=l1+1
goto b
a:return 0
o:Fn4163(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto p
q:Fn4164(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+32)
j=C
goto r
s:G= *_i32(a,uint32(l0)+124)
if G==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
j:n=g
o=k
goto k
l:Fn4164(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0)+32)
p=S
goto m
n:W= *_i32(a,uint32(l0)+124)
if W==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
}
func Fn4621(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,b,g,h,i,w,x,j,y,z,c,k,l,n int32
var o,A,B,C,D,p,E,F,G,H,q,I,J,K,L,r int32
var N,O,P,Q,s,R,S,T,U,d,e,f,V int32
t=m.G0
u=m.G4
if t-u<65536{goto j
}
v=m.G0
m.G0=v-32
b= *_i32(a,uint32(l1)+28)
switch b&15-1{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
default:}
switch l0-14{case 0:goto o
case 1:d=0
goto c
default:case 13:goto p
}
g=b&16
if 93<uint32(l0-33){goto f
}
if g==0{goto f
}
*_i32(a,uint32(l1)+32)=l0
d=17
c: *_i32(a,uint32(l1)+28)=d
a:e=0
d:f=e
g:V=m.G0
m.G0=V+32
return f
j:base.Wasm_trap_unreachable()
for{}
p:d=b+2
goto c
n: *_i32(a,uint32(l1)+28)=0
if l0==67{goto a
}
s= -1
R= *_i32(a,uint32(l1)+24)
S= *_i32(a,uint32(l1)+16)
T=m.T0[S].(func(*base.Module,int32,int32)int32)(m,s,R)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if 0<=T{goto a
}
e=s
goto d
m:if l0==41{goto q
}
*_i32(a,uint32(l1)+28)=b& -16
r= -1
N= *_i32(a,uint32(l1)+24)
O= *_i32(a,uint32(l1)+16)
P=m.T0[O].(func(*base.Module,int32,int32)int32)(m,r,N)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if 0<=P{goto a
}
e=r
goto d
l:if l0==36{goto r
}
*_i32(a,uint32(l1)+28)=b& -16
q= -1
I= *_i32(a,uint32(l1)+24)
J= *_i32(a,uint32(l1)+16)
K=m.T0[J].(func(*base.Module,int32,int32)int32)(m,q,I)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if 0<=K{goto a
}
e=q
goto d
k: *_i32(a,uint32(l1)+28)=16
c= *_i32(a,uint32(l1)+32)
if uint32(c-33)<=37{goto s
}
if 93<uint32(l0-33){goto e
}
if c==73{goto e
}
if 56<=uint32(c-71){goto e
}
k=l0+c*94-6674
if 5202<uint32(k){goto h
}
l=k<<1+22832238
t:n=int32(*_u16(a,uint32(l)))
if n!=0{o=n
goto u
}
h:o= -1
u:A= *_i32(a,uint32(l1)+24)
B= *_i32(a,uint32(l1)+16)
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,o,A)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if 0<=C{goto a
}
f= -1
goto g
o:d=16
goto c
f:h= *_i32(a,uint32(l1)+24)
i= *_i32(a,uint32(l1)+16)
if 127<uint32(l0){goto i
}
if g!=0{goto i
}
w=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,h)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if 0<=w{goto a
}
f= -1
goto g
i:j= -1
y=m.T0[i].(func(*base.Module,int32,int32)int32)(m,j,h)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if 0<=y{goto a
}
e=j
goto d
b:return 0
e:p= -1
E= *_i32(a,uint32(l1)+24)
F= *_i32(a,uint32(l1)+16)
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,p,E)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if 0<=G{goto a
}
e=p
goto d
s:if 94<=uint32(l0-33){goto e
}
if base.B2i32(c==34)&base.B2i32(102<=uint32(l0))!=0{goto h
}
l=(c*190+l0)<<1+22805442
goto t
r:d=b+1
goto c
q:d=b+1
goto c
}
func Fn4745(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,s,t,u,v,g,h,i,j,w,k,x,y,z,c,l int32
var f,A,B,C,D,n,o,E,F,G,H,I,J,K,L,p int32
var q,r,d,b,N int32
e=0
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
m.G0=u-32
v= *_i32(a,uint32(l1)+28)
switch v{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
case 7:goto n
case 8:goto o
default:d=e
}
b:b=d
a:N=m.G0
m.G0=N+32
return b
f:base.Wasm_trap_unreachable()
for{}
o: *_i32(a,uint32(l1)+28)=3
d=e
goto b
n:c= *_i32(a,uint32(l1)+32)
l=int32(uint32(c)>>8)&255
f=int32(uint32(c)>>24)
if f==0{goto d
}
A= *_i32(a,uint32(l1)+24)
B= *_i32(a,uint32(l1)+16)
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,int32(uint32(c)>>14)&1020|int32(uint32(l)>>4),A)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
if 0<=C{goto d
}
b= -1
goto a
m: *_i32(a,uint32(l1)+28)=7
z= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=z|(l0&63^32)
b=0
goto a
l: *_i32(a,uint32(l1)+28)=6
y= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=y|(l0<<8&16128^8192)
b=0
goto a
k: *_i32(a,uint32(l1)+28)=5
x= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=x|(l0<<16&4128768^2097152)
b=0
goto a
j: *_i32(a,uint32(l1)+28)=4
*_i32(a,uint32(l1)+32)=l0<<24&1056964608^536870912
b=0
goto a
i:if l0!=10{d=e
goto b
}
*_i32(a,uint32(l1)+28)=3
b=0
goto a
h:i= *_i32(a,uint32(l1)+32)
j=i+1
*_i32(a,uint32(l1)+32)=j
w=int32(*_i8(a,uint32(i)+uint32(_consts[19])))
if w!=l0{goto p
}
if j!=5{d=e
goto b
}
*_i64(a,uint32(l1)+28)=2
b=0
goto a
g:g= *_i32(a,uint32(l1)+32)
if l0!=98{goto q
}
if g==0{*_i64(a,uint32(l1)+28)=4294967297
b=0
goto a
}
q:if l0!=10{*_i32(a,uint32(l1)+32)=g+1
b=0
goto a
}
h=0
*_i32(a,uint32(l1)+32)=h
b=h
goto a
p:k=0
*_i32(a,uint32(l1)+28)=k
b=k
goto a
d:if uint32(c)<33554432{goto e
}
n= -1
o=c&255
E= *_i32(a,uint32(l1)+24)
F= *_i32(a,uint32(l1)+16)
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,l<<4|int32(uint32(o)>>2),E)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
if G<0{d=n
goto b
}
if uint32(c)<50331648{goto e
}
I= *_i32(a,uint32(l1)+24)
J= *_i32(a,uint32(l1)+16)
K=m.T0[J].(func(*base.Module,int32,int32)int32)(m,l0&63|o<<6^32,I)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
if K<0{d=n
goto b
}
e:if uint32(c)<67108864{goto r
}
p=4
s: *_i32(a,uint32(l1)+28)=p
q=f-3
if uint32(q)<=uint32(f){goto t
}
r=0
u: *_i32(a,uint32(l1)+32)=r<<24
b=0
goto a
c:return 0
r:p=8
goto s
t:r=q
goto u
}
func Fn5288(m*base.Module){a:=m.M
var f,E,b,F,n,G,H,I,J,K,L,N,O,o,g,p int32
var P,q,Q,r,s,t,c,R,u,S,T,v,U,w,V,x int32
var y,h,W,z,j,d,X,Y,Z,aa,ab,ac,ad,ae,af,A int32
var ag,ah,ai,aj,ak,al,k,e,B,C,am,l,D,an,ao,ap int32
var aq,ar,as,at,au int32
var i,av,aw,ax int64
_,_,_,_,_,_,_,_,_=G,K,O,R,ac,ag,ak,ar,at
f=0
E=m.G0
b=E-304
m.G0=b
F=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if F==1{goto j
}
k:m.G0=b+304
return
j:n=128
base.MemoryFill(m,b+n,int32(255),n)
G=Fn14127(m,0,b+128,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[21]))
if I==0{goto c
}
J=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if J&1!=0{goto c
}
K=28093068
L= *(*int32)(unsafe.Add(a,_consts[23]))
*(*int32)(unsafe.Add(a,_consts[23]))=L+1
N=1
*(*uint8)(unsafe.Add(a,_consts[22]))=uint8(N)
O=27990500
o= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int64)(unsafe.Add(a,_consts[21]))=0
g= *(*int32)(unsafe.Add(a,_consts[24]))
if g!=0{goto l
}
r=f
s=f
m:if o==0{e=f
goto d
}
t=b+288
c=o
n:R=27990432
i= *_i64(a,uint32(c)+8)
u=0
S=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if S&4!=0{goto o
}
w= *(*int32)(unsafe.Add(a,_consts[26]))
V= *(*int32)(unsafe.Add(a,_consts[27]))
x= *_i32(a,uint32(w+(V|base.I32_wrap_i64(i))<<2))
if x== -1{j=u
goto b
}
y=x
p:h=y+w
aw= *_i64(a,uint32(h)+16)
if aw!=i{goto e
}
W= *_i32(a,uint32(h)+24)
if W!=0{goto e
}
d=h
f:if d==0{goto g
}
X=int32(*_u8(a,uint32(d)+8))
if X==4{goto g
}
ax= *_i64(a,uint32(c)+8)
*_i32(a,uint32(b)+280)=4
*_i64(a,uint32(b)+272)=ax
Y=Fn13254(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(b)+296)=775
*_i32(a,uint32(b)+288)=Y
aa= *_i32(a,uint32(c)+8)
Fn5293(m,aa,c+16,t)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn12020(m,0,d,b+256,2,b+272)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn13803(m,b+256)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn13803(m,t)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
A= *_i32(a,uint32(c))
ag=27990508
ah= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(c))=ah
*(*int32)(unsafe.Add(a,_consts[28]))=c
ai= *(*int32)(unsafe.Add(a,_consts[24]))
if ai!=0{e=A
goto d
}
k=A
q:if k!=0{c=k
goto n
}
e=0
d:if g==0{goto h
}
B= *(*int32)(unsafe.Add(a,_consts[29]))
if B!=0{goto r
}
s: *(*int32)(unsafe.Add(a,_consts[30]))=s
C= *(*int32)(unsafe.Add(a,_consts[24]))
if C!=0{goto t
}
*(*int32)(unsafe.Add(a,_consts[24]))=g
h:if e!=0{goto u
}
ap=0
*(*uint8)(unsafe.Add(a,_consts[20]))=uint8(ap)
i:aq=0
*(*uint8)(unsafe.Add(a,_consts[22]))=uint8(aq)
ar=28093068
as= *(*int32)(unsafe.Add(a,_consts[23]))
*(*int32)(unsafe.Add(a,_consts[23]))=as-1
c:at=Fn14127(m,2,b,0)
a=m.M
au=m.ExcPending
if au==0{goto k
}
a:return
l:p= *(*int32)(unsafe.Add(a,_consts[29]))
if p!=0{goto v
}
q=f
w: *(*int32)(unsafe.Add(a,_consts[24]))=0
Q= *(*int32)(unsafe.Add(a,_consts[30]))
r=q
s=Q
goto m
v:P= *_i32(a,uint32(p))
q=P
goto w
g:aj= *_i32(a,uint32(c))
ak=27990508
al= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(c))=al
*(*int32)(unsafe.Add(a,_consts[28]))=c
k=aj
goto q
b:d=j
goto f
o:av=int64(*(*uint32)(unsafe.Add(a,_consts[31])))
if uint64(i)<uint64(av){goto x
}
y:d=0
goto f
x:T= *(*int32)(unsafe.Add(a,_consts[26]))
v=T+base.I32_wrap_i64(i)<<4
U=int32(*_u8(a,uint32(v)+8))
if U!=0{j=v
goto b
}
goto y
z:j=u
goto b
e:z= *_i32(a,uint32(h)+12)
if z!= -1{y=z
goto p
}
goto z
r: *_i32(a,uint32(B))=r
goto s
t:Fn11962(m,C,g)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto h
u:l=e
A:D= *_i32(a,uint32(l))
if D!=0{l=D
goto A
}
*(*int32)(unsafe.Add(a,_consts[32]))=l
*(*int32)(unsafe.Add(a,_consts[21]))=e
an=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if an!=1{goto i
}
ao=1
*(*uint8)(unsafe.Add(a,_consts[34]))=uint8(ao)
goto i
}
func Fn5463(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,C,D,h,c,j,E,F,G,d,H,k,n,I,J,K int32
var L,N,O,o,p,P,e,q,Q,R,r,S,s,T,U,V int32
var l,W,t,X,i,u,Y,f,v,w,Z,aa,ab,ac,ad,x int32
var ae,af,ag,ah,ai,y,aj,ak,al,am,an,z,ao,ap,aq,ar int32
var as,b,at,au,g,av int32
var A,aw int64
_,_,_,_,_=N,ac,ah,am,ar
B=m.G0
C=m.G4
if B-C<65536{goto f
}
D=m.G0
m.G0=D-32
h=1
c= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(c)+28)
if j==0{b=h
goto b
}
E= *_i32(a,uint32(l1)+68)
if E==0{b=h
goto b
}
switch l2{case 0:goto g
default:b=h
case 2:goto h
}
b:g=b
c:av=m.G0
m.G0=av+32
return g
f:base.Wasm_trap_unreachable()
for{}
i:at= *_i32(a,uint32(l0)+64)
Fn5342(m,at,l0,9388305,8987261)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
g=0
goto c
h:d=int32(*_u8(a,uint32(l1)+8))
if d==10{goto j
}
k=l1
k:n=int32(*_u16(a,uint32(l1)+64))
if n!=0{goto l
}
m:J= *_i32(a,uint32(l1)+32)
K= *_i32(a,uint32(j)+4)
L= *_i32(a,uint32(K)+60)
N=m.T0[L].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,J,k,6)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
g=1
goto c
g:A= *_i64(a,uint32(l1)+32)
if 0<=A{goto n
}
o:F=int32(*(*uint16)(unsafe.Add(a,_consts[35])))
*_u16(a,uint32(l0)+12)=uint16(F)
G= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(l0)+8)=G
g=0
goto c
n:aw=int64(*_i32(a,uint32(c)+32))
if A<aw{b=h
goto b
}
goto o
j:H= *_i32(a,uint32(l1))
k=H+8
goto k
p:o=0
switch n-3{case 0:goto q
case 1:b=o
goto b
default:i=d
}
e:if i&255==10{goto r
}
f=l1
v=i
s:switch v&255-2{case 0,1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
default:b=o
goto b
}
l:I=int32(*_u8(a,uint32(k)+8))
if I!=1{goto p
}
goto m
a:return 0
q:if d==10{goto x
}
e=l1
q=d
y:if q&255!=9{i=d
goto e
}
Q= *(*int32)(unsafe.Add(a,_consts[37]))
R= *(*int32)(unsafe.Add(a,_consts[38]))
r=Fn13506(m,e,8783558,Q,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if r==0{goto i
}
s=Fn11229(m,r,-1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn13803(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *(*int32)(unsafe.Add(a,_consts[17]))
if s!=0{goto z
}
l=V
A: *_i32(a,uint32(e))=l
W= *_i32(a,uint32(l)+4)
if W&64!=0{goto B
}
t=262
C: *_i32(a,uint32(e)+8)=t
X=int32(*_u8(a,uint32(l1)+8))
i=X
goto e
x:p= *_i32(a,uint32(l1))
P=int32(*_u8(a,uint32(p)+16))
e=p+8
q=P
goto y
z:l=s
goto A
B:t=6
goto C
d:b=1
goto b
v:z= *_i32(a,uint32(c)+28)
ao= *_i32(a,uint32(l1)+32)
ap= *_i32(a,uint32(z)+4)
aq= *_i32(a,uint32(ap)+60)
ar=m.T0[aq].(func(*base.Module,int32,int32,int32,int32)int32)(m,z,ao,f,5)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto d
t:y= *_i32(a,uint32(c)+28)
aj= *_i32(a,uint32(l1)+32)
ak= *_i32(a,uint32(y)+4)
al= *_i32(a,uint32(ak)+60)
am=m.T0[al].(func(*base.Module,int32,int32,int32,int32)int32)(m,y,aj,f,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
g=1
goto c
u:x= *_i32(a,uint32(c)+28)
ae= *_i32(a,uint32(l1)+32)
af= *_i32(a,uint32(x)+4)
ag= *_i32(a,uint32(af)+60)
ah=m.T0[ag].(func(*base.Module,int32,int32,int32,int32)int32)(m,x,ae,f,8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto d
w:w= *_i32(a,uint32(c)+28)
Z= *_i32(a,uint32(l1)+32)
aa= *_i32(a,uint32(w)+4)
ab= *_i32(a,uint32(aa)+60)
ac=m.T0[ab].(func(*base.Module,int32,int32,int32,int32)int32)(m,w,Z,f,253)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto d
r:u= *_i32(a,uint32(l1))
Y=int32(*_u8(a,uint32(u)+16))
f=u+8
v=Y
goto s
}
func Fn6061(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var F,G,H,c,I,J,b,K,L,N,O,P,Q,R,S,d int32
var h,T,s,U,t,V,W,X,l,u,Y,Z,aa,ab,v,ac int32
var ad,ae,i,af,w,x,n,e,o,g,y,p,z,A,j,k int32
var B,C,ag,ah,ai,q,aj,ak,f,al,am,D,an,r,ao,E int32
var ap int32
_,_=L,ad
F=m.G0
G=m.G4
if F-G<65536{goto f
}
H=m.G0
c=H-16
m.G0=c
*_i32(a,uint32(c)+8)=0
I=int32(*_u8(a,uint32(l0)+24))
if I==8{goto g
}
h:K= *(*int32)(unsafe.Add(a,_consts[39]))
L=Fn11970(m,K,8421528,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
f:base.Wasm_trap_unreachable()
for{}
j:R=m.T0[l3].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,b,l2,c,c+4,0,c+8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R== -1{goto k
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
T=int32(*_u8(a,uint32(b)+148))
if T&2!=0{goto l
}
Y=Fn6489(m,b,h,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if 0<=Y{goto d
}
Fn11415(m,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:O=Fn6590(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if 0<=O{goto j
}
Fn6055(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto i
g:J= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(J-8))
if b!=0{goto m
}
goto h
a:return
k: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto n
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if i!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=2
goto b
l:s= *_i32(a,uint32(b)+164)
if s!=0{goto q
}
r:Fn13748(m,b+164,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+164)
X= *_i32(a,uint32(b)+168)
l=X
u=W
s:if d!=0{goto t
}
u: *_i32(a,uint32(b)+168)=d+l
goto d
q:U= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(U-t){l=t
u=s
goto s
}
goto r
t:base.MemoryCopy(m,l+u,h,d)
goto u
n:ac= *_i32(a,uint32(c)+8)
ad=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,b,0,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
e:ai= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(q)+8)=ai
*_i32(a,uint32(q))=l4
ak=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ak)
f= *_i32(a,uint32(l0)+16)
al=int32(*_u8(a,uint32(l0)+24))
if al!=10{goto v
}
r= *_i32(a,uint32(f)+8)
ao= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=ao
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
ap= *_i32(a,uint32(r))
*_i32(a,uint32(r))=ap+1
goto b
o:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto w
}
n=i+1
e=w
o=6
g=x
x:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto x
}
j=z
k=0
c:B=j
C=k
y:ag=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if C-ag==0{goto e
}
goto p
w:B=w
C=0
goto y
v:am= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
an= *_i32(a,uint32(f))
*_i32(a,uint32(f))=an+1
goto b
}
func Fn6596(m*base.Module,l0 int32){a:=m.M
var b,h,z,i,A,j,B,c,k,C,l,D,d,n,E,o int32
var F,e,p,G,q,H,r,I,J,K,s,L,N,O,t,P int32
var Q,R,S,u,T,f,v,U,w,V,g,x,W,y,X,Y int32
b= *_i32(a,uint32(l0)+136)
if b==0{goto b
}
h= *_i32(a,uint32(b)+4)
if h&64!=0{goto b
}
z= *_i32(a,uint32(b))
i=z-1
*_i32(a,uint32(b))=i
if i!=0{goto b
}
if h&128!=0{goto h
}
Fn11415(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:j= *_i32(a,uint32(l0)+164)
if j!=0{goto i
}
j: *_i64(a,uint32(l0)+168)=0
c= *_i32(a,uint32(l0)+176)
if c==0{goto c
}
k= *_i32(a,uint32(c)+4)
if k&64!=0{goto c
}
C= *_i32(a,uint32(c))
l=C-1
*_i32(a,uint32(c))=l
if l!=0{goto c
}
if k&128!=0{goto k
}
Fn11415(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:d= *_i32(a,uint32(l0)+96)
if d==0{goto d
}
n= *_i32(a,uint32(d)+4)
if n&64!=0{goto d
}
E= *_i32(a,uint32(d))
o=E-1
*_i32(a,uint32(d))=o
if o!=0{goto d
}
if n&128!=0{goto l
}
Fn11415(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d:e= *_i32(a,uint32(l0)+8)
if e==0{goto e
}
p= *_i32(a,uint32(e)+4)
if p&64!=0{goto e
}
G= *_i32(a,uint32(e))
q=G-1
*_i32(a,uint32(e))=q
if q!=0{goto e
}
if p&128!=0{goto m
}
Fn11415(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e:r= *_i32(a,uint32(l0)+100)
if r!=0{goto n
}
o:s= *_i32(a,uint32(l0)+104)
if s!=0{goto p
}
q:t= *_i32(a,uint32(l0)+108)
if t!=0{goto r
}
s:Fn6480(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
u= *_i32(a,uint32(l0)+152)
if u!=0{goto t
}
u:f= *_i32(a,uint32(l0)+140)
if f!=0{goto v
}
w:g= *_i32(a,uint32(l0)+144)
if g!=0{goto x
}
y:Fn11415(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return
h:Fn38023(m,b)
a=m.M
goto b
a:return
i:Fn11415(m,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+164)=0
goto j
k:Fn38023(m,c)
a=m.M
goto c
l:Fn38023(m,d)
a=m.M
goto d
m:Fn38023(m,e)
a=m.M
goto e
n:Fn13313(m,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+100)
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+100)=0
goto o
p:Fn13313(m,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+104)
Fn11415(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l0)+104)=0
goto q
r:Fn13313(m,t)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+108)
Fn11415(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0)+108)=0
goto s
t:Fn11415(m,u)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+160)=0
*_i64(a,uint32(l0)+152)=0
goto u
v:v= *_i32(a,uint32(f)+4)
if v&64!=0{goto f
}
U= *_i32(a,uint32(f))
w=U-1
*_i32(a,uint32(f))=w
if w!=0{goto f
}
if v&128!=0{goto z
}
Fn11415(m,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f: *_i32(a,uint32(l0)+140)=0
goto w
z:Fn38023(m,f)
a=m.M
goto f
x:x= *_i32(a,uint32(g)+4)
if x&64!=0{goto g
}
W= *_i32(a,uint32(g))
y=W-1
*_i32(a,uint32(g))=y
if y!=0{goto g
}
if x&128!=0{goto A
}
Fn11415(m,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
g: *_i32(a,uint32(l0)+144)=0
goto y
A:Fn38023(m,g)
a=m.M
goto g
}
func Fn6655(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,y,j,k,z,A,l,B,C,d,c,D,E int32
var F,G,e,f,H,n,I,J,K,L,g,h,i,o,N,O int32
var P,Q,p,R,S,q,T,U,r,V,s,W,X,Y,t,Z int32
var u,aa,ab int32
var ac,ad int64
_=O
v=m.G0
b=v-128
m.G0=b
w= *_i32(a,uint32(l0)+28)
x=int32(*_u8(a,uint32(l0)+24))
y= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(b)+4)=y
j=16
*_i32(a,uint32(b+j))=b+32
*_i32(a,uint32(b))=b+108
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+12)=b+36
if x==8{goto e
}
k=0
f:z=Fn11539(m,w,k,8572096,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto g
}
l= *_i32(a,uint32(b)+108)
B=int32(*_u8(a,uint32(l)+8))
if B==8{goto h
}
i: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+128
return
e:k=l0+j
goto f
a:return
g: *_i32(a,uint32(l1)+8)=2
goto b
j:c=Fn11437(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c)+16)=9
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
E=0
*_u8(a,uint32(c)+29)=uint8(E)
ac= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(c)+20)=ac
F=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
*_u8(a,uint32(c)+28)=uint8(F)
*_i32(a,uint32(b)+96)=262
*_i32(a,uint32(b)+88)=c
*_i32(a,uint32(b)+56)=4
ad= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+48)=ad
G= *_i32(a,uint32(b)+36)
e= *_i32(a,uint32(b)+32)
f=Fn11462(m,(e+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
n=f+20
if e!=0{goto k
}
l:I=0
*_u8(a,uint32(e+n))=uint8(I)
*_i32(a,uint32(b)+72)=262
*_i32(a,uint32(b)+64)=f
J=Fn13254(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=J
L= *_i32(a,uint32(d))
if 0<L{goto m
}
c:r= *_i32(a,uint32(b)+64)
V= *_i32(a,uint32(r))
s=V-1
*_i32(a,uint32(r))=s
if s!=0{goto d
}
W= *_i32(a,uint32(b)+64)
Fn13802(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d:Y=int32(*_u8(a,uint32(b)+97))
if Y==0{goto b
}
t= *_i32(a,uint32(b)+88)
Z= *_i32(a,uint32(t))
u=Z-1
*_i32(a,uint32(t))=u
if u!=0{goto b
}
aa= *_i32(a,uint32(b)+88)
Fn13802(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
h:C= *_i32(a,uint32(l))
d= *_i32(a,uint32(C-8))
if d!=0{goto j
}
goto i
k:base.MemoryCopy(m,n,G,e)
goto l
m:g=0
h=g
i=g
o=g
n:N= *_i32(a,uint32(d)+8)
O=Fn12020(m,N+h,b+88,b+112,2,b+48)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(d)+4)
p= *_i32(a,uint32(Q+i))
R= *_i32(a,uint32(p)+16)
Fn11557(m,l1,p+20,R,b+112)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
q=o+1
T= *_i32(a,uint32(d))
if q<T{h=h+16
i=i+4
o=q
goto n
}
U=int32(*_u8(a,uint32(b)+73))
if U==0{goto d
}
goto c
goto c
}
func Fn6712(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,g,y,z,A,d,B,C,D,E,F,G,H,I,J int32
var h,l,K,L,e,n,N,f,O,P,Q,R,o,S,T,U int32
var V,p,W,q,X,Y,Z,aa,c,ab,i,ac,j,ad,ae,af int32
var ag,ah,r,ai,aj,ak,s,al,am int32
var t,u,v,an,k,w int64
x=m.G0
b=x-80
m.G0=b
g= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+52)=b+76
*_i32(a,uint32(b)+48)=b+72
z=Fn11538(m,y,8635180,b+48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto e
}
d=g-83320
B= *_i32(a,uint32(d))
C= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+32)=C
D= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+36)=D
E=Fn6514(m,B,0,b+68,9205104,8813435,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn13254(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=G
I= *_i32(a,uint32(d))
J=int32(*_u16(a,uint32(I)+148))
*_u16(a,uint32(g-83304))=uint16(base.B2i32(J!=1))
h= *_i32(a,uint32(g-17760))
l= *_i32(a,uint32(h)+20)
if l!=0{goto f
}
g:al= *_i32(a,uint32(b)+68)
Fn11415(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c:m.G0=b+80
return
a:return
e: *_i32(a,uint32(l1)+8)=2
goto c
f:K= *_i32(a,uint32(h)+8)
L= *_i32(a,uint32(h)+16)
e=L
n=l
h:N=int32(*_u8(a,uint32(e)+8))
if N==0{goto b
}
f= *_i32(a,uint32(e))
if f==0{goto b
}
O=int32(*_i16(a,uint32(f)+4))
P= *_i32(a,uint32(b)+68)
Q=Fn6956(m,d,O,P,E,42)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<0{goto i
}
c=Fn6953(m,d,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if c!=0{goto j
}
r= *_i32(a,uint32(f))
ai= *_i32(a,uint32(r)+8)
aj= *_i32(a,uint32(r)+12)
*_i32(a,uint32(b)+20)=aj
*_i32(a,uint32(b)+16)=ai+20
Fn10898(m,0,2,9094923,b+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:s=n-1
if s!=0{e=e+(32-K<<2&16)
n=s
goto h
}
goto g
i:o= *_i32(a,uint32(f))
S= *_i32(a,uint32(o)+8)
T= *_i32(a,uint32(o)+12)
*_i32(a,uint32(b)+4)=T
*_i32(a,uint32(b))=S+20
Fn10898(m,0,1,9094761,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=int32(*_u8(a,uint32(l1)+9))
if V==0{goto d
}
p= *_i32(a,uint32(l1))
W= *_i32(a,uint32(p))
q=W-1
*_i32(a,uint32(p))=q
if q!=0{goto d
}
X= *_i32(a,uint32(l1))
Fn13802(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d:Z= *_i32(a,uint32(b)+68)
Fn11415(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
j:t= *_i64(a,uint32(c)+24)
if 0<t{goto k
}
l:Fn6952(m,c,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
k:i=0
u=t
v=0
m:ac= *_i32(a,uint32(c)+32)
j= *_i32(a,uint32(ac+i))
ad= *_i32(a,uint32(j))
if ad==36{goto n
}
k=u
o:w=v+1
if w<k{i=i+4
u=k
v=w
goto m
}
goto l
n:ae= *_i32(a,uint32(j)+16)
af= *_i32(a,uint32(j)+8)
Fn11572(m,l1,ae,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
an= *_i64(a,uint32(c)+24)
k=an
goto o
}
func Fn7371(m*base.Module)int32{a:=m.M
var C,c,s,D,E,F,G,H,I,J,b,K,j,L,e,k int32
var l,N,t,n,o,p,u,v,w,q,x,r,O,P,Q,R int32
var y,S,T,U,V,f,g,W,X,z,Y,h,i,Z,aa,ab int32
var ac,ad,ae,d,af,ag,ah,ai,aj,A,ak,al,am,an,B,ao int32
var ap,aq int32
var ar,as int64
_=ap
C=m.G0
c=C-32
m.G0=c
s= *(*int32)(unsafe.Add(a,_consts[43]))
if s==2{goto h
}
i:m.G0=c+32
return base.B2i32(s==2)
h:D=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if D!=10{goto b
}
E= *(*int32)(unsafe.Add(a,_consts[45]))
F=int32(*_u8(a,uint32(E)+16))
if F!=7{goto b
}
G= *(*int32)(unsafe.Add(a,_consts[46]))
if G!=0{goto e
}
H=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if H&1!=0{goto e
}
h= -1
i=27997096
d:if h!= -1{goto b
}
Z= *(*int32)(unsafe.Add(a,_consts[24]))
if Z!=0{goto b
}
aa=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if aa==0{goto j
}
d=Fn11604(m,i,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(c)+4)=d
ag= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(c))=ag
Fn10898(m,0,2,9540304,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*_u8(a,uint32(d)+4))
if ai&64!=0{goto b
}
aj= *_i32(a,uint32(d))
A=aj-1
*_i32(a,uint32(d))=A
if A!=0{goto b
}
Fn11415(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:al= *(*int32)(unsafe.Add(a,_consts[46]))
if al==0{goto k
}
f:an= *(*int32)(unsafe.Add(a,_consts[49]))
B=an
l:ao= *_i32(a,uint32(B)+8)
ap=m.T0[ao].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
m: *(*int32)(unsafe.Add(a,_consts[43]))=1
goto i
e:I= *(*int32)(unsafe.Add(a,_consts[50]))
J= *_i32(a,uint32(I)+4)
b=m.T0[J].(func(*base.Module)int32)(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[49]))
if b==0{B=j
goto l
}
L=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if L!=1{goto c
}
e= *(*int32)(unsafe.Add(a,_consts[52]))
if e==0{goto c
}
k= *_i32(a,uint32(j)+36)
if k==0{goto c
}
if k==5591{goto c
}
if b!=e{goto n
}
o:O= *(*int32)(unsafe.Add(a,_consts[53]))
ar= *(*int64)(unsafe.Add(a,_consts[54]))
P=m.T0[k].(func(*base.Module,int32,int32,int32,int64)int32)(m,27996956,O,b,ar)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if R!=0{goto p
}
y=27997096
q:f=P
g=y
r:W=int32(*_u8(a,uint32(b)+4))
if W&64!=0{h=f
i=g
goto d
}
X= *_i32(a,uint32(b))
z=X-1
*_i32(a,uint32(b))=z
if z!=0{h=f
i=g
goto d
}
Fn11415(m,b)
a=m.M
Y=m.ExcPending
if Y==0{h=f
i=g
goto d
}
a:return 0
c:S= *(*int32)(unsafe.Add(a,_consts[53]))
as= *(*int64)(unsafe.Add(a,_consts[54]))
T= *_i32(a,uint32(j)+16)
U=m.T0[T].(func(*base.Module,int32,int32,int32,int64)int32)(m,27996956,S,b,as)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f=U
g=27997096
goto r
n:l= *_i32(a,uint32(b)+16)
N= *_i32(a,uint32(e)+16)
if l!=N{goto c
}
t=20
n=0
if l==n{r=n
goto g
}
o=b+t
p=e+t
u=l
s:v=int32(*_u8(a,uint32(o)))
w=int32(*_u8(a,uint32(p)))
if v==w{goto t
}
r=v-w
g:if r!=0{goto c
}
goto o
t:q=1
x=u-q
if x!=0{o=o+q
p=p+q
u=x
goto s
}
r=n
goto g
p:y=27997176
goto q
j:ab= *(*int32)(unsafe.Add(a,_consts[49]))
ac= *_i32(a,uint32(ab))
*_i32(a,uint32(c)+16)=ac
ad= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(c)+20)=ad
Fn10898(m,0,2,9539903,c+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
k:am=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if am&1==0{goto m
}
goto f
goto f
}
func Fn7568(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,T,b,h,u,c,v,U,i,V,W,w,j,d,X,Y int32
var e,f,Z,aa,x,k,l,n,o,g,y,ab,p,q,z,A int32
var B,C,D,E,ac,F,ad,r,ae,G,H,I,af,ag,J,ah int32
var K,ai,s,aj,L,N,O,ak,al,P,Q,R,S,am,an int32
t=0
T=m.G0
b=T-48
m.G0=b
*_i32(a,uint32(l0)+8)=1
if l2==t{goto a
}
h= *_i32(a,uint32(l2)+44)
if h==0{goto d
}
u=8991167
if h!=0{goto h
}
i:j=0
e:if j==0{goto d
}
*_i32(a,uint32(l0)+8)=1
a:m.G0=b+48
return l0
d:d= *_i32(a,uint32(l2)+12)
if d!=0{goto j
}
*_i32(a,uint32(l0)+8)=6
an= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(l0))=an
goto a
h:c=h
k:v= *_i32(a,uint32(c)+8)
if v==0{goto c
}
U=Fn37990(m,v,8796988)
a=m.M
if U!=0{goto c
}
i= *_i32(a,uint32(c)+36)
if i==0{goto l
}
V= *_i32(a,uint32(i)+8)
W=Fn37990(m,V,u)
a=m.M
if W==0{j=c
goto e
}
c:w= *_i32(a,uint32(c)+24)
if w!=0{c=w
goto k
}
goto i
l:if u|i!=0{goto c
}
j=c
goto e
j:X= *_i32(a,uint32(d)+4)
switch X-3{case 0:goto m
case 1:goto n
default:}
f:if l1!=0{goto o
}
S=8707918
p: *_i32(a,uint32(b))=S
Fn13870(m,1,8968961,b)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
goto a
n:ah= *_i32(a,uint32(d)+24)
if ah!=0{goto f
}
K= *_i32(a,uint32(d)+40)
ai=Fn37997(m,K)
a=m.M
s=Fn8686(m,K,ai,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if s==0{goto q
}
r: *_i32(a,uint32(l0))=s
al= *_i32(a,uint32(s)+4)
if al&64!=0{goto s
}
P=262
t: *_i32(a,uint32(l0)+8)=P
goto a
m:Y= *_i32(a,uint32(d)+24)
if Y!=0{goto f
}
e= *_i32(a,uint32(d)+40)
f=e
u:Z=int32(*_u8(a,uint32(f)))
switch Z{case 0:goto v
default:case 9,10,13:goto w
}
x:f=f+1
goto u
v:x=e-1
y:k=x+1
l=int32(*_u8(a,uint32(k)))
if l==32{x=k
goto y
}
if l!=0{goto z
}
C=e
D=0
A:E=0
*_u8(a,uint32(D+C))=uint8(E)
ac= *_i32(a,uint32(l2)+12)
F= *_i32(a,uint32(ac)+40)
ad=Fn37997(m,F)
a=m.M
r=Fn8686(m,F,ad,E)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if r==0{goto B
}
C: *_i32(a,uint32(l0))=r
ag= *_i32(a,uint32(r)+4)
if ag&64!=0{goto D
}
J=262
E: *_i32(a,uint32(l0)+8)=J
goto a
w:aa=32
*_u8(a,uint32(f))=uint8(aa)
goto x
z:n=k
o=l
g=e
y=t
F:if o&255!=32{goto g
}
if y!=32{goto g
}
p=g
q=32
G:z=n+1
A=int32(*_u8(a,uint32(z)))
if A!=0{n=z
o=A
g=p
y=q
goto F
}
if q==32{goto H
}
B=0
I:C=p
D=B
goto A
g: *_u8(a,uint32(g))=uint8(o)
ab=int32(*_u8(a,uint32(n)))
p=g+1
q=ab
goto G
H:B= -1
goto I
b:return 0
B:if l1!=0{goto J
}
I=8707918
K: *_i32(a,uint32(b)+16)=I
Fn13870(m,1,9568395,b+16)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto C
J:G= *_i32(a,uint32(l1)+4)
if G!=0{goto L
}
H=8707918
M:I=H
goto K
L:H=G
goto M
D:J=6
goto E
q:if l1!=0{goto N
}
O=8707918
O: *_i32(a,uint32(b)+32)=O
Fn13870(m,1,9568395,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto r
N:L= *_i32(a,uint32(l1)+4)
if L!=0{goto P
}
N=8707918
Q:O=N
goto O
P:N=L
goto Q
s:P=6
goto t
o:Q= *_i32(a,uint32(l1)+4)
if Q!=0{goto R
}
R=8707918
S:S=R
goto p
R:R=Q
goto S
}
func Fn7613(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var T,b,U,v,V,w,W,g,X,Y,x,Z,y,f,aa,ab int32
var ac,ad,z,ae,A,p,k,af,ag,ah,B,ai,C,D,E,aj int32
var F,d,q,ak,G,r,H,l,n,I,al,am,J,s,K,t int32
var h,e,L,an,N,ao,i,ap,aq,O,ar,as,at,c,au,av int32
var P,aw,Q,ax,ay,az,aA,aB,aC,j,aD,aE,R,aF int32
var S,aG,aH,u,aI,o int64
_,_,_,_,_=X,ab,ag,aB,aG
T=m.G0
b=T-32
m.G0=b
*_i64(a,uint32(b)+8)=0
U= *_i32(a,uint32(l0)+64)
if U==0{goto h
}
i:g=Fn37997(m,l2)
a=m.M
X=Fn13743(m,b+8,g,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if g!=0{goto j
}
k:y= *_i32(a,uint32(b)+8)
*_i32(a,uint32(y)+16)=g
f=g+1
aa= *_i32(a,uint32(b)+12)
if uint32(aa)<=uint32(f){goto l
}
z=y
m:ae=58
*_u8(a,uint32(f+z+19))=uint8(ae)
A= *_i32(a,uint32(b)+8)
*_i32(a,uint32(A)+16)=f
p=Fn37997(m,l3)
a=m.M
k=p+f
af= *_i32(a,uint32(b)+12)
if uint32(af)<=uint32(k){goto n
}
C=f
D=A
o:if p!=0{goto p
}
q:E= *_i32(a,uint32(b)+8)
aj=0
*_u8(a,uint32(E+k)+20)=uint8(aj)
*_i32(a,uint32(E)+16)=k
F= *_i32(a,uint32(l0)+64)
d= *_i32(a,uint32(b)+8)
S= *_i64(a,uint32(d)+8)
if S==0{goto r
}
u=S
s:q= *_i32(a,uint32(F)+16)
ak= *_i32(a,uint32(F)+12)
G= *_i32(a,uint32(q+(ak|base.I32_wrap_i64(u))<<2))
if G== -1{goto t
}
r=G+q
H= *_i32(a,uint32(r)+24)
if H==d{t=r
goto e
}
l=r
n=H
u:aI= *_i64(a,uint32(l)+16)
if aI!=u{goto c
}
if n==0{goto c
}
I= *_i32(a,uint32(n)+16)
al= *_i32(a,uint32(d)+16)
if I!=al{goto c
}
am=Fn37983(m,n+20,d+20,I)
a=m.M
if am==0{t=l
goto e
}
c:J= *_i32(a,uint32(l)+12)
if J== -1{goto v
}
s=J+q
K= *_i32(a,uint32(s)+24)
if K!=d{l=s
n=K
goto u
}
t=s
e:h=t
f:if h!=0{goto w
}
as=Fn11437(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=as
b:o=0
*_i64(a,uint32(c)+24)=o
*_i64(a,uint32(c)+16)=o
*_i64(a,uint32(c)+8)=o
*_i64(a,uint32(c))=o
au=Fn11471(m,l2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(c)+8)=au
P=Fn11471(m,l3)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(c)+16)=l1
*_i32(a,uint32(c)+4)=P
Q= *_i32(a,uint32(c)+8)
if Q!=0{goto x
}
y: *_i32(a,uint32(c)+24)=5739
*_i32(a,uint32(c)+28)=5780
if h==0{goto z
}
g:j= *_i32(a,uint32(b)+8)
if j==0{goto d
}
aD=int32(*_u8(a,uint32(j)+4))
if aD&64!=0{goto d
}
aE= *_i32(a,uint32(j))
R=aE-1
*_i32(a,uint32(j))=R
if R!=0{goto d
}
Fn11415(m,j)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
d:m.G0=b+32
return c
h:v=Fn11440(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l0)+64)=v
w=0
Fn13253(m,v,w,5779,w)
a=m.M
W=m.ExcPending
if W==0{goto i
}
a:return 0
j:x= *_i32(a,uint32(b)+8)
Z= *_i32(a,uint32(x)+16)
base.MemoryCopy(m,x+Z+20,l2,g)
goto k
l:ab=Fn13743(m,b+8,f,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(b)+8)
z=ad
goto m
n:ag=Fn13743(m,b+8,k,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
B= *_i32(a,uint32(b)+8)
ai= *_i32(a,uint32(B)+16)
C=ai
D=B
goto o
p:base.MemoryCopy(m,C+D+20,l3,p)
goto q
r:aG=Fn13772(m,d)
a=m.M
aH= *_i64(a,uint32(d)+8)
u=aH
goto s
t:h=0
goto f
v:h=0
goto f
w:e= *_i32(a,uint32(h))
L= *_i32(a,uint32(e)+8)
if L!=0{goto A
}
B:N= *_i32(a,uint32(e)+4)
if N!=0{goto C
}
D:i= *_i32(a,uint32(e)+12)
if i==0{c=e
goto b
}
ap=int32(*_u8(a,uint32(i)+4))
if ap&64!=0{c=e
goto b
}
aq= *_i32(a,uint32(i))
O=aq-1
*_i32(a,uint32(i))=O
if O!=0{c=e
goto b
}
Fn11415(m,i)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c=e
goto b
A:Fn11415(m,L)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto B
C:Fn11415(m,N)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto D
x: *_i32(a,uint32(b)+4)=P
*_i32(a,uint32(b))=Q
ax=Fn13852(m,0,8605336,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(c)+12)=ax
goto y
z:az= *_i32(a,uint32(l0)+64)
aA= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=c
aB=Fn13286(m,az,aA,b+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto g
goto g
}
func Fn7779(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,P,v,j,k,w int64
var Q,b,x,R,e,S,f,c,T,U,g,V,y,W,l,n int32
var z,A,B,h,C,i,D,X,o,Y,p,Z,aa,E,ab,ac int32
var ad,ae,q,F,r,G,H,af,ag,ah,s,I,J,K,ai,aj int32
var L,N,ak,d,al,am,t,O,an int32
u=0
Q=m.G0
b=Q-32
m.G0=b
*_i64(a,uint32(b)+24)=u
x= *_i32(a,uint32(l0)+28)
if x&-2!=2{goto h
}
f=l0+48
c= *(*int32)(unsafe.Add(a,_consts[56]))
T=int32(*_u8(a,uint32(l0)+56))
if T==8{goto i
}
o=c
j:if o!=0{goto k
}
Fn11503(m,9,1,0,18,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:m.G0=b+32
return
h:Fn11502(m,2,3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
S=m.ExcPending
if S==0{goto b
}
a:return
e:F= *_i32(a,uint32(q)+16)
if x==2{goto l
}
r=l0+80
G=int32(*_u8(a,uint32(l0)+88))
if G!=4{goto m
}
P= *_i64(a,uint32(r))
v=P
H=0
n: *_i64(a,uint32(b)+24)=v
s=H
f:I= *_i32(a,uint32(f))
J= *_i32(a,uint32(I-32))
if J<0{goto o
}
j= *_i64(a,uint32(b)+24)
if j<0{goto p
}
k=base.I64_extend_i32_u(F)
if s==0{goto q
}
*_i64(a,uint32(b)+24)=k
L=F
r:N=Fn14037(m,J,q+20,L)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if N<0{goto s
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(N)
goto b
k:ad= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,ad+20,0,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
c:p=l0- -64
Z=int32(*_u8(a,uint32(l0)+72))
if Z==6{goto t
}
E=Fn11520(m,p,2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if E!=0{q=E
goto e
}
Fn11503(m,9,2,0,4,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
i:if c==0{goto c
}
U= *_i32(a,uint32(f))
g= *_i32(a,uint32(U)+16)
if g==c{goto c
}
V=int32(*_u8(a,uint32(c)+16))
if V&1!=0{goto u
}
B=g
v:h= *_i32(a,uint32(B)+8)
C=base.B2i32(h==c)
if h==c{i=C
goto d
}
if h!=0{B=h
goto v
}
i=C
d:D=i
w:if D!=0{goto c
}
X= *(*int32)(unsafe.Add(a,_consts[56]))
o=X
goto j
u:y= *_i32(a,uint32(g)+312)
if y==0{goto x
}
W= *_i32(a,uint32(g)+328)
l=W
n=y-1
y:z= *_i32(a,uint32(l))
A=base.B2i32(z==c)
if z==c{i=A
goto d
}
if n!=0{l=l+4
n=n-1
goto y
}
i=A
goto d
x:D=0
goto w
t:aa= *_i32(a,uint32(p))
q=aa
goto e
l:s=1
goto f
z:af=Fn11526(m,r,b+24,3)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{s=0
goto f
}
Fn11503(m,9,3,0,1,r)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
m:if G!=1{goto z
}
v=u
H=1
goto n
o:K=0
Fn11514(m,K,1,9049039,K)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
p:Fn11511(m,3,9434711,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
q:if uint64(j)<uint64(k){goto A
}
w=k
B:L=base.I32_wrap_i64(w)
goto r
A:w=j
goto B
s:d= *(*int32)(unsafe.Add(a,_consts[9]))
*(*int32)(unsafe.Add(a,_consts[57]))=d
*_i32(a,uint32(I-24))=d
if d==6{goto g
}
if d==26{goto g
}
if d<= -10001{goto C
}
am=Fn37789(m,d)
a=m.M
t=am
D:if t!=0{goto E
}
O=9844351
F: *_i32(a,uint32(b)+8)=O
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=8511665
Fn10898(m,0,2,8631619,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
g: *_i32(a,uint32(l1)+8)=2
goto b
C:al=Fn14059(m,-10000-d)
a=m.M
t=al
goto D
E:O=t
goto F
}
func Fn7788(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,b,P,t,Q,e,R,f,c,S,T,g,U,u,V,j int32
var k,v,w,x,h,y,i,z,W,l,X,Y,Z,n,aa,ab int32
var A,ac,ad,o,p,B,ae,af,ag,C,ah,q,ai,aj,ak,D int32
var al,E,F,G,am,an,H,I,ao,J,ap,d,aq,ar,r,K int32
var as int32
var at,au,s,L,N int64
O=m.G0
b=O-32
m.G0=b
P= *_i32(a,uint32(l0)+28)
if P!=4{goto i
}
f=l0+48
c= *(*int32)(unsafe.Add(a,_consts[56]))
S=int32(*_u8(a,uint32(l0)+56))
if S==8{goto j
}
l=c
k:if l==0{goto l
}
Y= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,Y+20,0,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
b:m.G0=b+32
return
i:t=4
Fn11502(m,t,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
R=m.ExcPending
if R==0{goto b
}
a:return
c:n=l0- -64
aa=int32(*_u8(a,uint32(l0)+72))
if aa==6{goto m
}
A=Fn11520(m,n,2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if A!=0{o=A
goto e
}
Fn11503(m,9,2,0,4,n)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
j:if c==0{goto c
}
T= *_i32(a,uint32(f))
g= *_i32(a,uint32(T)+16)
if g==c{goto c
}
U=int32(*_u8(a,uint32(c)+16))
if U&1!=0{goto n
}
x=g
o:h= *_i32(a,uint32(x)+8)
y=base.B2i32(h==c)
if h==c{i=y
goto d
}
if h!=0{x=h
goto o
}
i=y
d:z=i
p:if z!=0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[56]))
l=W
goto k
n:u= *_i32(a,uint32(g)+312)
if u==0{goto q
}
V= *_i32(a,uint32(g)+328)
j=V
k=u-1
r:v= *_i32(a,uint32(j))
w=base.B2i32(v==c)
if v==c{i=w
goto d
}
if k!=0{j=j+4
k=k-1
goto r
}
i=w
goto d
q:z=0
goto p
l:Fn11503(m,9,1,0,18,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
e:p=l0+80
B= *_i32(a,uint32(o)+16)
ae=int32(*_u8(a,uint32(l0)+88))
if ae==4{goto s
}
af=Fn11526(m,p,b+24,3)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto f
}
C=0
Fn11503(m,9,3,C,C,p)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
m:ab= *_i32(a,uint32(n))
o=ab
goto e
f:q=l0+96
ai=int32(*_u8(a,uint32(l0)+104))
if ai==4{goto t
}
aj=Fn11526(m,q,b+16,4)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto g
}
D=0
Fn11503(m,9,4,D,D,q)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
s:at= *_i64(a,uint32(p))
*_i64(a,uint32(b)+24)=at
goto f
g:E= *_i32(a,uint32(f))
F= *_i32(a,uint32(E-32))
if F<0{goto u
}
s= *_i64(a,uint32(b)+24)
if s<0{goto v
}
L=4026531840
if uint64(L)<=uint64(s){goto w
}
N=s
x:H=base.I32_wrap_i64(N)
if uint32(B)<uint32(H){goto y
}
I=H
z:ao= *_i32(a,uint32(b)+16)
J=Fn14035(m,F,o+20,I,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if J== -1{goto A
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(J)
goto b
t:au= *_i64(a,uint32(q))
*_i64(a,uint32(b)+16)=au
goto g
u:G=0
Fn11514(m,G,1,9049039,G)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
v:Fn11511(m,3,9434711,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
w:N=L
goto x
y:I=B
goto z
A:d= *(*int32)(unsafe.Add(a,_consts[9]))
*(*int32)(unsafe.Add(a,_consts[57]))=d
*_i32(a,uint32(E-24))=d
if d==6{goto h
}
if d==26{goto h
}
if d<= -10001{goto B
}
ar=Fn37789(m,d)
a=m.M
r=ar
C:if r!=0{goto D
}
K=9844351
E: *_i32(a,uint32(b)+8)=K
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=8511691
Fn10898(m,0,2,8631619,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
goto b
B:aq=Fn14059(m,-10000-d)
a=m.M
r=aq
goto C
D:K=r
goto E
}
func Fn7891(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,F,G,H,I,J,p,r,s,t,K,d,u,L,N int32
var l,O,P,h,i,Q,v,R,S,w,T,U,V,q,W,X int32
var Y,Z,aa,ab,ac,x,e,ad,y,z,A,B,ae,af,ag,ah int32
var j,f,ai,n,aj,ak,al,C,am,an,ao,ap,aq,k,g,ar int32
var o,as,at,au,D,av,aw,ax,ay int32
var E int64
_,_,_=Y,ab,ao
c=m.G0
b=(c-448)& -64
m.G0=b
*_i64(a,uint32(b)+48)=32
F= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+60
*_i32(a,uint32(b)+36)=b+48
G=Fn11538(m,F,8784295,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto b
}
p= *_i32(a,uint32(b)+60)
r=int32(*_u8(a,uint32(p)+8))
if r==10{goto c
}
d=p
u=r
d:if u&255!=6{goto e
}
l= *_i32(a,uint32(d))
O=int32(*_u8(a,uint32(d)+9))
if O!=0{goto f
}
g:h= *_i32(a,uint32(l)+16)
i=Fn11462(m,(h+28)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
v=i+20
if h!=0{goto h
}
i:R=0
*_u8(a,uint32(h+v))=uint8(R)
S=int32(*_u8(a,uint32(d)+9))
if S!=0{goto j
}
k: *_i32(a,uint32(d))=i
*_i32(a,uint32(d)+8)=262
U= *_i32(a,uint32(b)+60)
V= *_i32(a,uint32(U))
q=V
l:W= *_i32(a,uint32(q)+16)
if W!=384{goto m
}
E= *_i64(a,uint32(b)+48)
if uint64(E-65)<=18446744073709551566{goto n
}
x=base.I32_wrap_i64(E)
e=Fn11462(m,(x+28)&248)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(e)+16)=x
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
y=b- -64
z=20
A=q+z
base.MemoryCopy(m,y,A,int32(384))
B=e+z
ae= *_i32(a,uint32(b)+48)
af=Fn36907(m,y,B,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=m.G0
j=ah-16
*_i32(a,uint32(j)+12)=b- -64
f=0
o:ai= *_i32(a,uint32(j)+12)
n=0
*_u8(a,uint32(ai+f))=uint8(n)
aj= *_i32(a,uint32(j)+12)
*_u8(a,uint32(aj+f+1))=uint8(n)
ak= *_i32(a,uint32(j)+12)
*_u8(a,uint32(ak+f+2))=uint8(n)
al= *_i32(a,uint32(j)+12)
*_u8(a,uint32(al+f+3))=uint8(n)
C=f+4
if 384!=C{f=C
goto o
}
if af!=0{goto p
}
aq=m.G0
k=aq-16
*_i32(a,uint32(k)+12)=A
g=0
q:ar= *_i32(a,uint32(k)+12)
o=0
*_u8(a,uint32(ar+g))=uint8(o)
as= *_i32(a,uint32(k)+12)
*_u8(a,uint32(as+g+1))=uint8(o)
at= *_i32(a,uint32(k)+12)
*_u8(a,uint32(at+g+2))=uint8(o)
au= *_i32(a,uint32(k)+12)
*_u8(a,uint32(au+g+3))=uint8(o)
D=g+4
if 384!=D{g=D
goto q
}
av= *_i32(a,uint32(b)+60)
Fn13643(m,av)
a=m.M
aw=m.ExcPending
if aw==0{*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
ax= *_i32(a,uint32(b)+48)
ay=0
*_u8(a,uint32(B+ax))=uint8(ay)
m.G0=c
return
}
a:return
b:I= *(*int32)(unsafe.Add(a,_consts[24]))
Fn7880(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
m.G0=c
return
c:s= *_i32(a,uint32(p))
t=s+8
*_i32(a,uint32(b)+60)=t
K=int32(*_u8(a,uint32(s)+16))
d=t
u=K
goto d
e:L= *(*int32)(unsafe.Add(a,_consts[58]))
Fn11514(m,L,1,8892568,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
m.G0=c
return
f:P= *_i32(a,uint32(l))
if uint32(P)<2{q=l
goto l
}
goto g
h:base.MemoryCopy(m,v,l+20,h)
goto i
j:w= *_i32(a,uint32(d))
T= *_i32(a,uint32(w))
*_i32(a,uint32(w))=T-1
goto k
m:X= *(*int32)(unsafe.Add(a,_consts[58]))
Y=Fn11970(m,X,8825828,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
m.G0=c
return
n:aa= *(*int32)(unsafe.Add(a,_consts[58]))
ab=Fn11970(m,aa,8824403,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
m.G0=c
return
p:Fn11415(m,e)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *(*int32)(unsafe.Add(a,_consts[58]))
ao=Fn11970(m,an,8647430,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
m.G0=c
return
}
func Fn7924(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,q,r,s,t,u,v,w,x,y,z,A,d,B,C int32
var D,c,E,h,e,i,F,G,H,I,j,J,k,K,L,N int32
var O,P,Q,R,S,T,U,l,V int32
var n,f,o,g int64
_,_,_=C,P,T
p=m.G0
b=p-80
m.G0=b
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+28))=b+40
*_i32(a,uint32(b+24))=b- -64
*_i32(a,uint32(b+20))=b+44
*_i32(a,uint32(b+16))=b+68
*_i32(a,uint32(b)+12)=b+52
*_i32(a,uint32(b)+8)=b+76
*_i32(a,uint32(b)+4)=b+48
*_i32(a,uint32(b))=b+72
r=Fn11538(m,q,8543680,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto d
}
v= *_i32(a,uint32(b)+44)
if v!=16{goto e
}
y= *_i32(a,uint32(b)+40)
if y!=16{goto f
}
d= *_i32(a,uint32(b)+48)
if uint32(d+57)<=32{goto g
}
c=Fn11462(m,(d+60)&-8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
h=d+32
*_i32(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
i=b+56
F= *_i32(a,uint32(b)+72)
G= *_i32(a,uint32(b)+76)
n=int64(*_u32(a,uint32(b)+52))
H= *_i32(a,uint32(b)+68)
I= *_i32(a,uint32(b)+64)
f=int64(*_u32(a,uint32(b)+48))
if 4294967264<=uint64(f){goto c
}
if 4294967264<=uint64(n){goto c
}
j=base.I32_wrap_i64(f)
J= *(*int32)(unsafe.Add(a,_consts[59]))
k=m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,e,e+j,32,F,j,G,base.I32_wrap_i64(n),H,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if i!=0{goto h
}
i:if k!=0{goto j
}
g= *_i64(a,uint32(b)+56)
if base.B2i32(uint64(g)<=uint64(base.I64_extend_i32_u(h)))&base.B2i32(18446744069414584345<uint64(g-4294967271))==0{goto k
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
l=base.I32_wrap_i64(g)
*_i32(a,uint32(c)+16)=l
V=0
*_u8(a,uint32(l+e))=uint8(V)
b:m.G0=b+80
return
a:return
d:t= *(*int32)(unsafe.Add(a,_consts[24]))
Fn7880(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
e:w= *(*int32)(unsafe.Add(a,_consts[58]))
Fn11514(m,w,3,8840529,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
f:z= *(*int32)(unsafe.Add(a,_consts[58]))
Fn11514(m,z,4,8837995,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
g:B= *(*int32)(unsafe.Add(a,_consts[58]))
C=Fn11970(m,B,8435638,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
c:Fn37036(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:if k!=0{goto l
}
o=f+32
m: *_i64(a,uint32(i))=o
goto i
l:o=0
goto m
j:Fn11415(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[58]))
P=Fn11970(m,O,8647430,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
k:Fn11415(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[58]))
T=Fn11970(m,S,8435638,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
goto b
}
func Fn7926(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,q,r,s,t,u,v,w,x,y,z,A,d,B,C int32
var D,c,E,h,e,i,F,G,H,I,j,J,k,K,L,N int32
var O,P,Q,R,S,T,U,l,V int32
var n,f,o,g int64
_,_,_=C,P,T
p=m.G0
b=p-80
m.G0=b
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+28))=b+40
*_i32(a,uint32(b+24))=b- -64
*_i32(a,uint32(b+20))=b+44
*_i32(a,uint32(b+16))=b+68
*_i32(a,uint32(b)+12)=b+52
*_i32(a,uint32(b)+8)=b+76
*_i32(a,uint32(b)+4)=b+48
*_i32(a,uint32(b))=b+72
r=Fn11538(m,q,8543680,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto d
}
v= *_i32(a,uint32(b)+44)
if v!=32{goto e
}
y= *_i32(a,uint32(b)+40)
if y!=32{goto f
}
d= *_i32(a,uint32(b)+48)
if uint32(d+57)<=32{goto g
}
c=Fn11462(m,(d+60)&-8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
h=d+32
*_i32(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
i=b+56
F= *_i32(a,uint32(b)+72)
G= *_i32(a,uint32(b)+76)
n=int64(*_u32(a,uint32(b)+52))
H= *_i32(a,uint32(b)+68)
I= *_i32(a,uint32(b)+64)
f=int64(*_u32(a,uint32(b)+48))
if 4294967264<=uint64(f){goto c
}
if 4294967264<=uint64(n){goto c
}
j=base.I32_wrap_i64(f)
J= *(*int32)(unsafe.Add(a,_consts[60]))
k=m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,e,e+j,32,F,j,G,base.I32_wrap_i64(n),H,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if i!=0{goto h
}
i:if k!=0{goto j
}
g= *_i64(a,uint32(b)+56)
if base.B2i32(uint64(g)<=uint64(base.I64_extend_i32_u(h)))&base.B2i32(18446744069414584345<uint64(g-4294967271))==0{goto k
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
l=base.I32_wrap_i64(g)
*_i32(a,uint32(c)+16)=l
V=0
*_u8(a,uint32(l+e))=uint8(V)
b:m.G0=b+80
return
a:return
d:t= *(*int32)(unsafe.Add(a,_consts[24]))
Fn7880(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
e:w= *(*int32)(unsafe.Add(a,_consts[58]))
Fn11514(m,w,3,8840728,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
f:z= *(*int32)(unsafe.Add(a,_consts[58]))
Fn11514(m,z,4,8838389,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
g:B= *(*int32)(unsafe.Add(a,_consts[58]))
C=Fn11970(m,B,8435638,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
c:Fn37036(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:if k!=0{goto l
}
o=f+32
m: *_i64(a,uint32(i))=o
goto i
l:o=0
goto m
j:Fn11415(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[58]))
P=Fn11970(m,O,8647430,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
k:Fn11415(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[58]))
T=Fn11970(m,S,8435638,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
goto b
}
func Fn8934(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,ag,c,L,ah,ai,N,aj,q,ak,al,h,am,k,r,s int32
var t,O,P,an,ao,ap,Q,aq,u,R,S,T,U,ar,v,V int32
var as,at,e,au,av,f,aw,l,n,w,ax,W,x,y,z,X int32
var Y,Z,A,aa,B,o,p,C,ay,ab,D,E,F,ac,ad,ae int32
var G,af,H,az,aA,i,g,aB,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,aN,d,aO,aP,I,aQ,aR,aS,aT,aU,aV,aW,j int32
var J,K int64
_,_=aQ,aU
b=0
ag=m.G0
c=ag-608
m.G0=c
L=8688881
if l4==b{h=b
goto c
}
ah= *_i32(a,uint32(l4)+8)
ai=Fn37997(m,L)
a=m.M
N=Fn13251(m,ah,L,ai)
a=m.M
if N==0{h=b
goto c
}
aj= *_i32(a,uint32(N))
q=Fn13251(m,aj,8547686,16)
a=m.M
if q==0{h=b
goto c
}
ak=int32(*_u8(a,uint32(q)+8))
switch ak-1{case 0:h=b
goto c
default:k=b
case 5:goto k
}
l:if k==0{goto m
}
at=Fn37997(m,l1)
a=m.M
e=Fn9588(m,k,l1,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if e==0{j=b
goto d
}
av=Fn37997(m,l2)
a=m.M
f=Fn9588(m,k,l2,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if f!=0{goto n
}
Fn9589(m,e)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
o:j=0
d:m.G0=c+608
return j
c:am=Fn9587(m,h)
a=m.M
k=am
goto l
k:al= *_i32(a,uint32(q))
h=al
goto c
m:r=0
s= *(*int32)(unsafe.Add(a,_consts[29]))
if s==r{v=r
goto e
}
t= *_i32(a,uint32(s)+12)
O=int32(*_u8(a,uint32(t)))
if O==1{U=t
goto f
}
P= *_i32(a,uint32(s))
an=int32(*_u8(a,uint32(P)+24))
if an&252==204{goto p
}
u=t
R=O
q:switch R-1{case 0:U=u
goto f
case 1:goto r
default:v=r
}
e:V=v
s: *_i32(a,uint32(c))=V
Fn13880(m,8714730,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto o
f:ar= *_i32(a,uint32(U)+8)
v=ar+20
goto e
r:S= *_i32(a,uint32(u)+8)
if S!=0{goto t
}
T=8749315
u:V=T
goto s
p:ao= *(*int32)(unsafe.Add(a,_consts[61]))
ap= *_i32(a,uint32(P)+16)
Q= *_i32(a,uint32(ao+ap<<2))
aq=int32(*_u8(a,uint32(Q)))
u=Q
R=aq
goto q
t:T=S+20
goto u
a:return 0
n:l= *_i32(a,uint32(e))
if l==0{d=b
goto b
}
n= *_i32(a,uint32(f))
if n==0{d=b
goto b
}
if n!=l{goto v
}
w:o= *_i32(a,uint32(e)+12)
if o==0{d=b
goto b
}
p= *_i32(a,uint32(f)+12)
if p==0{d=b
goto b
}
if p!=o{goto x
}
y:J= *_i64(a,uint32(e)+16)
K= *_i64(a,uint32(f)+16)
if J==K{goto g
}
if J*K==0{goto g
}
if J+K!=21{d=b
goto b
}
g:az= *_i32(a,uint32(e)+24)
if az==0{d=b
goto b
}
aA= *_i32(a,uint32(f)+24)
if aA==0{d=b
goto b
}
i=0
g=Fn8927(m,l0,l1,i,l4,i,i,i,i)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if g==0{goto z
}
aE= *_i32(a,uint32(e)+24)
*_i32(a,uint32(c)+80)=aE
Fn11224(m,g,9835679,c+80)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=Fn8929(m,g,c+96)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if uint32(aG-400)<=4294967195{goto A
}
aJ= *_i32(a,uint32(f)+24)
*_i32(a,uint32(c)+64)=aJ
Fn11224(m,g,9835701,c- -64)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn8929(m,g,c+96)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if 4294967195<uint32(aL-300){goto B
}
*_i32(a,uint32(c)+48)=c+96
Fn11192(m,l0,l4,l3,2,1,25,8627508,c+48)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
h:d=g
b:Fn9589(m,e)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn9589(m,f)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
I=0
if d==I{j=I
goto d
}
aQ=Fn11207(m,d,3)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
j=I
goto d
B:Fn9589(m,e)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn9589(m,f)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn11207(m,g,3)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
j=1
goto d
v:w= *_i32(a,uint32(l)+16)
ax= *_i32(a,uint32(n)+16)
if w!=ax{d=b
goto b
}
W=20
x=0
if w==x{B=x
goto i
}
y=l+W
z=n+W
X=w
C:Y=int32(*_u8(a,uint32(y)))
Z=int32(*_u8(a,uint32(z)))
if Y==Z{goto D
}
B=Y-Z
i:if B!=0{d=b
goto b
}
goto w
D:A=1
aa=X-A
if aa!=0{y=y+A
z=z+A
X=aa
goto C
}
B=x
goto i
x:C= *_i32(a,uint32(o)+16)
ay= *_i32(a,uint32(p)+16)
if C!=ay{d=b
goto b
}
ab=20
D=0
if C==D{H=D
goto j
}
E=o+ab
F=p+ab
ac=C
E:ad=int32(*_u8(a,uint32(E)))
ae=int32(*_u8(a,uint32(F)))
if ad==ae{goto F
}
H=ad-ae
j:if H!=0{d=b
goto b
}
goto y
F:G=1
af=ac-G
if af!=0{E=E+G
F=F+G
ac=af
goto E
}
H=D
goto j
z:aC= *_i32(a,uint32(e)+12)
*_i32(a,uint32(c)+16)=aC
Fn11192(m,l0,l4,l3,2,1,66,9202057,c+16)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
d=b
goto b
A: *_i32(a,uint32(c)+32)=c+96
Fn11192(m,l0,l4,l3,2,1,25,8627508,c+32)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto h
goto h
}
func Fn9146(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,b,E,F,G,H,e,j,k,l,n,I,J,K,L,N int32
var O,o,c,P,p,Q,q,R,S,T,r,U,V,W,d,X int32
var s,Y,Z,aa,ab,ac,t,ad,f,u,g,ae,v,af,w,ag int32
var ah,ai,aj,x,ak,al,y,am,an,z,ao,ap,A,aq,ar,as int32
var at,au,av,aw,ax,ay,B,az,h,i,C int32
var aA int64
_=at
D=m.G0
b=D-32
m.G0=b
*_i32(a,uint32(b)+12)=0
E= *_i32(a,uint32(l0)+28)
if E!=0{goto d
}
G=Fn14051(m,b+12)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto e
}
N=Fn13254(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=N
o= *_i32(a,uint32(b)+12)
if o!=0{goto f
}
h=0
g:if h!=0{goto h
}
b:m.G0=b+32
return
d:Fn11501(m)
a=m.M
F=m.ExcPending
if F==0{goto b
}
a:return
e:e= *(*int32)(unsafe.Add(a,_consts[9]))
j= *(*int32)(unsafe.Add(a,_consts[62]))
if j==0{goto i
}
l=j
j:if uint32(e)<=76{goto k
}
n=0
l:I=int32(*_u16(a,uint32(n<<1)+uint32(_consts[63])))
J= *_i32(a,uint32(l)+20)
K=Fn37851(m,I+26781896,J)
a=m.M
*_i32(a,uint32(b)+4)=K
*_i32(a,uint32(b))=e
Fn13870(m,2,8631329,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:k=28255024
*(*int32)(unsafe.Add(a,_consts[62]))=k
l=k
goto j
k:n=e
goto l
f:c=o
m:P= *_i32(a,uint32(l1))
p= *_i32(a,uint32(c)+4)
Q=Fn37997(m,p)
a=m.M
q=Fn13251(m,P,p,Q)
a=m.M
if q==0{goto n
}
d=q
o:X= *_i32(a,uint32(d))
s=Fn13251(m,X,8465665,7)
a=m.M
if s==0{goto p
}
t=s
q:ad= *_i32(a,uint32(c)+16)
f= *_i32(a,uint32(c)+12)
u=0
g= *_i32(a,uint32(c)+8)
if g&2!=0{goto r
}
v=u
s:if g&16!=0{goto t
}
w=u
u:ag=Fn13254(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=ag
Fn11550(m,b+16,8577833,5,base.I64_extend_i32_u(g))
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if f==0{goto c
}
aA=int64(*_u16(a,uint32(f)))
Fn11550(m,b+16,8409561,6,aA)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
x=Fn9145(m,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if x==0{goto c
}
Fn11554(m,b+16,8545613,7,x)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c:y=Fn9145(m,ad)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if y!=0{goto v
}
w:z=Fn9145(m,v)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if z!=0{goto x
}
y:A=Fn9145(m,w)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if A!=0{goto z
}
A:as= *_i32(a,uint32(t))
at=Fn13301(m,as,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(d))
aw=Fn13251(m,av,8688639,2)
a=m.M
if aw==0{goto B
}
C:B= *_i32(a,uint32(c))
if B!=0{c=B
goto m
}
az= *_i32(a,uint32(b)+12)
h=az
goto g
n:R=Fn13254(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=R
T= *_i32(a,uint32(l1))
r= *_i32(a,uint32(c)+4)
U=Fn37997(m,r)
a=m.M
V=Fn13291(m,T,r,U,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=V
goto o
p:Y=Fn13254(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=Y
aa= *_i32(a,uint32(d))
ab=Fn13291(m,aa,8465665,7,b+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
t=ab
goto q
r:ae= *_i32(a,uint32(c)+20)
v=ae
goto s
t:af= *_i32(a,uint32(c)+20)
w=af
goto u
v:Fn11554(m,b+16,8805841,7,y)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto w
x:Fn11554(m,b+16,8465676,9,z)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto y
z:Fn11554(m,b+16,8688853,3,A)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto A
B:ax= *_i32(a,uint32(c)+8)
Fn11552(m,d,8688639,2,ax&1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto C
h:i=h
D:C= *_i32(a,uint32(i))
Fn38023(m,i)
a=m.M
if C!=0{i=C
goto D
}
goto b
goto b
}
func Fn9253(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,j,F,n,G,H,I,w,J,x,K,L,k,c,o int32
var f,l,g,y,p,z,A,d,q,h,r,B,s,t,N,O int32
var P,u,e,Q,v,R,i,S,C,D,T int32
E=m.G0
b=E-16
m.G0=b
j= *_i32(a,uint32(l1))
F=int32(*_u8(a,uint32(l1)+8))
if F==6{k=l1
c=j
goto b
}
*_i32(a,uint32(b))=j
n= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=n
G= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=G
if n&65280!=0{goto h
}
w=n
i:if w&255==6{goto j
}
x=Fn11532(m,b,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if x!=0{k=b
c=x
goto b
}
Fn11508(m,1,4,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
D=b
k:Fn13803(m,D)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
l:m.G0=b+16
return
b:o=c+20
f= *_i32(a,uint32(c)+16)
l=o+f
if f==0{d=o
goto e
}
g=o
y=f
m:p=int32(*_u8(a,uint32(g)))
if 32<uint32(p){d=g
goto e
}
if p&59==9{goto f
}
switch p{case 0,10,11,12,32:goto f
default:d=g
}
e:if d==l{s=d
t=l
goto c
}
q=c+f
h=0
n:r=int32(*_u8(a,uint32(h+q+19)))
if 32<uint32(r){goto o
}
if r&59==9{goto g
}
switch r{case 0,10,11,12,32:goto g
default:}
o:if d-c-20!=h{goto p
}
q:O=int32(*_u8(a,uint32(c)+4))
if O&64!=0{i=c
goto d
}
P= *_i32(a,uint32(c))
*_i32(a,uint32(c))=P+1
i=c
d: *_i32(a,uint32(l0))=i
S= *_i32(a,uint32(i)+4)
if S&64!=0{goto r
}
C=262
s: *_i32(a,uint32(l0)+8)=C
if k!=b{goto l
}
D=k
goto k
h:H= *_i32(a,uint32(j))
*_i32(a,uint32(j))=H+1
I=int32(*_u8(a,uint32(b)+8))
w=I
goto i
j:J= *_i32(a,uint32(b))
k=b
c=J
goto b
a:return
p:u=q-d+h
e=Fn11462(m,(u+48)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
v=u+20
*_i32(a,uint32(e)+16)=v
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
if v!=0{goto t
}
u:R=0
*_u8(a,uint32(e+u+40))=uint8(R)
i=e
goto d
c:if f==t-s{goto q
}
N= *(*int32)(unsafe.Add(a,_consts[17]))
i=N
goto d
v:s=l
t=l
goto c
f:z=1
A=y-z
if A!=0{g=g+z
y=A
goto m
}
goto v
w:s=d
t=d
goto c
g:B=h-1
if q+B+20!=d{h=B
goto n
}
goto w
t:base.MemoryCopy(m,e+20,d,v)
goto u
r:C=6
goto s
}
func Fn9273(m*base.Module,l0 int32,l1 int32){a:=m.M
var P,d,o,Q,p,R,q,h,S,T,r,s,U,t,u,v int32
var w,V,c,W,X,x,y,i,z,A,B,C,D,j,E,Y int32
var e,Z,aa,b,ab,F,ac,ad,k,G,H,g,I,J,K,ae int32
var af,ag,ah,L,l,f,ai,N,O,aj,n,ak,al int32
P=m.G0
d=P-32
m.G0=d
o=1
Q= *_i32(a,uint32(l0)+28)
if Q!=o{goto i
}
h=l0+48
S=int32(*_u8(a,uint32(l0)+56))
if S==6{goto j
}
r=1
s=Fn11520(m,h,r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if s!=0{c=s
goto c
}
t=r
u=h
v=9
w=4
k:Fn11503(m,v,t,0,w,u)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=d+32
return
c:W= *_i32(a,uint32(c)+16)
if W==0{goto l
}
x= *_i32(a,uint32(c)+16)
if x==0{goto m
}
y=c+20
i=y
n:z=0
A=int32(*_u8(a,uint32(i)))
if uint32((A-123)&255)<181{j=z
goto d
}
B=A-58
if uint32(B&255)<=38{goto o
}
p:C=1
D=i+C
if uint32(D)<uint32(y+x){i=D
goto n
}
j=C
d:E=j
q:if E==0{goto r
}
e= *_i32(a,uint32(c)+16)
if e==0{goto e
}
Z=int32(*_u8(a,uint32(c)+20))
if Z!=48{goto e
}
*_i32(a,uint32(d)+16)=c
Fn11511(m,1,8960396,d+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
i:p=1
Fn11502(m,p,p)
a=m.M
R=m.ExcPending
if R==0{q=0
t=q
u=0
v=o
w=q
goto k
}
a:return
j:T= *_i32(a,uint32(h))
c=T
goto c
l:Fn11516(m,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
m:E=1
goto q
o:if base.I32_wrap_i64(int64(base.Ui64(int64(541165879423))>>(uint(base.I64_extend_i32_u(B))%64)))&1!=0{j=z
goto d
}
goto p
r:Fn11511(m,1,8554169,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
e:b=Fn11462(m,(e+28)&-8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
F=b+20
if e!=0{goto s
}
t:ac=0
*_u8(a,uint32(e+F))=uint8(ac)
ad= *_i32(a,uint32(c)+16)
k=ad
u:G=b+k
H=G+19
g=int32(*_u8(a,uint32(H)))
switch g-48{case 0:I=57
goto v
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16:goto f
case 17:goto w
default:}
if g!=97{goto f
}
w:I=g+25
v: *_u8(a,uint32(H))=uint8(I)
J=k-1
if J!=0{k=J
goto u
}
K= *_i32(a,uint32(b)+16)
if K!=1{l=K
goto g
}
Fn11415(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(d))=c
Fn11511(m,1,8960396,d)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
s:base.MemoryCopy(m,F,c+20,e)
goto t
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
goto b
g:f=Fn11462(m,(l+27)&-8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
N=1
*_i32(a,uint32(f)+16)=l-N
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
O=f+20
aj= *_i32(a,uint32(b)+16)
n=aj-N
if n!=0{goto x
}
y:ak=0
*_u8(a,uint32(O+n))=uint8(ak)
Fn11415(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
goto b
f:ag=g-1
*_u8(a,uint32(G+19))=uint8(ag)
ah=int32(*_u8(a,uint32(b)+20))
if ah!=48{goto h
}
L= *_i32(a,uint32(b)+16)
if uint32(L)<=1{goto h
}
l=L
goto g
x:base.MemoryCopy(m,O,b+21,n)
goto y
}
func Fn9317(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var K,b,f,L,o,N,O,P,t,Q,u,v,R,S,g,h int32
var i,T,p,U,V,W,w,X,x,y,Y,Z,c,j,k,aa int32
var q,ab,ac,ad,z,ae,A,af,ag,l,n,ah,ai,B,C,D int32
var E,F,aj,ak,G,d,e,H,I,J,al,r,s,am,an int32
K=m.G0
b=K-48
m.G0=b
f= *_i32(a,uint32(l1))
L=int32(*_u8(a,uint32(l1)+8))
if L==6{g=l1
h=f
goto b
}
*_i32(a,uint32(b)+32)=f
o= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+40)=o
N= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+36)=N
if o&65280!=0{goto g
}
t=o
h:if t&255==6{goto i
}
u=b+32
v=Fn11532(m,u,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if v!=0{g=u
h=v
goto b
}
Fn11508(m,1,4,b+32)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
H=b+32
I=l2
J=l3
j:Fn13803(m,H)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
r=I
s=J
k:if b+16==r{goto l
}
m:if s==b{goto n
}
f:m.G0=b+48
return
b:i= *_i32(a,uint32(l2))
T=int32(*_u8(a,uint32(l2)+8))
if T==6{c=l2
j=i
goto c
}
*_i32(a,uint32(b)+16)=i
p= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+24)=p
U= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+20)=U
if p&65280!=0{goto o
}
w=p
p:if w&255==6{goto q
}
x=b+16
y=Fn11532(m,x,2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if y!=0{c=x
j=y
goto c
}
Fn11508(m,2,4,b+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=b+16
e=l3
d:if g!=b+32{r=d
s=e
goto k
}
H=g
I=d
J=e
goto j
g:O= *_i32(a,uint32(f))
*_i32(a,uint32(f))=O+1
P=int32(*_u8(a,uint32(b)+40))
t=P
goto h
i:Q= *_i32(a,uint32(b)+32)
g=b+32
h=Q
goto b
a:return
c:k= *_i32(a,uint32(l3))
aa=int32(*_u8(a,uint32(l3)+8))
if aa==6{l=l3
n=k
goto e
}
*_i32(a,uint32(b))=k
q= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+8)=q
ab= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(b)+4)=ab
if q&65280!=0{goto r
}
z=q
s:if z&255==6{goto t
}
A=Fn11532(m,b,3)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if A!=0{l=b
n=A
goto e
}
Fn11508(m,3,4,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=c
e=b
goto d
o:V= *_i32(a,uint32(i))
*_i32(a,uint32(i))=V+1
W=int32(*_u8(a,uint32(b)+24))
w=W
goto p
q:X= *_i32(a,uint32(b)+16)
c=b+16
j=X
goto c
e:ah= *_i32(a,uint32(h)+16)
if ah==0{goto u
}
B=20
C= *_i32(a,uint32(j)+16)
D= *_i32(a,uint32(n)+16)
if uint32(C)<uint32(D){goto v
}
E=D
w:F=Fn9312(m,h,j+B,n+B,E)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l0))=F
ak= *_i32(a,uint32(F)+4)
if ak&64!=0{goto x
}
G=262
y: *_i32(a,uint32(l0)+8)=G
d=c
e=l
goto d
r:ac= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ac+1
ad=int32(*_u8(a,uint32(b)+8))
z=ad
goto s
t:ae= *_i32(a,uint32(b))
l=b
n=ae
goto e
u: *_i32(a,uint32(l0)+8)=6
ai= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(l0))=ai
d=c
e=l
goto d
v:E=C
goto w
x:G=6
goto y
l:Fn13803(m,r)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto m
n:Fn13803(m,s)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto f
goto f
}
func Fn9367(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,b,w,x,N,o,O,p,P,y,Q,R,z,A,B,C int32
var S,q,r,T,f,s,g,h,t,D,E,u,i,j,d,c int32
var k,v,l,U,V,F,W,e,X,Y,G,H,I,Z,aa,ab int32
var J,ac,n,ad,ae,K,af,ag,ah int64
L=m.G0
b=L-16
m.G0=b
*_i64(a,uint32(b)+8)=10
w= *_i32(a,uint32(l0)+28)
if uint32(w-3)<=4294967293{goto g
}
o=l0+48
if w==1{goto h
}
p=l0- -64
P=int32(*_u8(a,uint32(l0)+72))
if P==4{goto i
}
y=2
Q=Fn11526(m,p,b+8,y)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto j
}
z=9
A=p
B=y
k:C=0
Fn11503(m,z,B,C,C,A)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:m.G0=b+16
return
l:f= *_i32(a,uint32(o))
if n&-3!=0{goto c
}
s=f+20
g= *_i32(a,uint32(f)+16)
h=int32(*_u8(a,uint32(f)+20))
if base.B2i32(h!=32)&base.B2i32(4<uint32((h-9)&255))!=0{goto m
}
if g==0{goto n
}
t=g
D=s
o:E=1
u=t-E
i=D+E
j=int32(*_u8(a,uint32(i)))
if base.B2i32(j!=32)&base.B2i32(4<uint32((j-9)&255))!=0{d=j
c=u
k=i
goto d
}
if t!=1{t=u
D=i
goto o
}
d=j
c=u
k=i
d:if uint32(c)<3{goto c
}
v=base.B2i32((d-43)&253==0)
l=k+v
U=int32(*_u8(a,uint32(l)))
if U!=48{goto c
}
V=int32(*_u8(a,uint32(l)+1))
if V|32!=98{goto c
}
if d!=45{goto p
}
e=Fn11462(m,c-1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=45
*_u8(a,uint32(e))=uint8(Y)
G=c-2
H=G-v
if H!=0{goto q
}
r:I=0
*_u8(a,uint32(e+G))=uint8(I)
ag=Fn37979(m,e,I,2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ag
Fn11415(m,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
e:if r&255==4{goto s
}
ae=Fn13641(m,o,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
K=ae
t: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=K
goto b
f:q=int32(*_u8(a,uint32(l0)+56))
if q!=6{r=q
goto e
}
if n!=10{goto l
}
r=q
goto e
j:ac= *_i64(a,uint32(b)+8)
n=ac
goto f
g:x=1
Fn11502(m,x,2)
a=m.M
N=m.ExcPending
if N==0{z=x
A=0
B=0
goto k
}
a:return
h:O=int32(*_u8(a,uint32(l0)+56))
r=O
goto e
i:J= *_i64(a,uint32(p))
*_i64(a,uint32(b)+8)=J
n=J
goto f
s:ad= *_i64(a,uint32(o))
K=ad
goto t
c:ah=Fn37979(m,f+20,0,base.I32_wrap_i64(n))
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ah
goto b
m:d=h
c=g
k=s
goto d
n:d=h
c=g
k=s
goto d
p:F=2
af=Fn37979(m,l+F,0,F)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=af
goto b
q:base.MemoryCopy(m,e+v,l+2,H)
goto r
}
func Fn9470(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,O,d,P,Q,k,l,R,n,e,S,T,o,p,U int32
var q,r,f,g,h,s,t,u,V,v,w,W,X,Y,x,Z int32
var aa,b,c,ab,ac,ad,y,ae,af,z,ag,A,ah,ai,B,aj int32
var ak,C,al,am,an,D,ao,E,F,G,H,I,J,K,L,N int32
var ap int32
i=0
j= *_i32(a,uint32(l0)+28)
if j&-2!=2{goto l
}
d=l0+48
P=int32(*_u8(a,uint32(l0)+56))
if P==6{goto m
}
k=1
l=Fn11520(m,d,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if l==0{E=d
F=k
goto c
}
n=l
n:e=l0- -64
S=int32(*_u8(a,uint32(l0)+72))
if S==6{goto o
}
o=2
p=Fn11520(m,e,o)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if p==0{E=e
F=o
goto c
}
q=p
p:r=20
f=n+r
g=q+r
if j==2{goto d
}
h=l0+80
s=int32(*_u8(a,uint32(l0)+88))
if s!=6{goto q
}
v= *_i32(a,uint32(h))
w=Fn9468(m,f,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if v==0{x=w
goto e
}
b=v
c=w
r:ab= *_i32(a,uint32(b)+16)
switch ab-1{case 0:goto s
case 1:goto t
default:}
f:Fn11511(m,3,8642258,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
return
g:Fn11503(m,N,L,0,J,K)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
return
l:Fn11502(m,2,3)
a=m.M
O=m.ExcPending
if O==0{J=0
K=i
L=i
N=1
goto g
}
a:return
h:J=I
K=G
L=H
N=9
goto g
c:G=E
H=F
I=4
goto h
m:Q= *_i32(a,uint32(d))
n=Q
goto n
o:T= *_i32(a,uint32(e))
q=T
goto p
u:Z=Fn9468(m,f,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b=u
c=Z
goto r
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(x)
return
d:X=Fn9468(m,f,g)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
x=X
goto e
q:if s==1{goto d
}
t=3
u=Fn11520(m,h,t)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if u!=0{goto u
}
G=h
H=t
I=5
goto h
v:al=int32(*_u16(a,uint32(b)+20))
if al==15649{goto i
}
am=int32(*_u16(a,uint32(b)+20))
if am==15932{goto i
}
an=int32(*_u16(a,uint32(b)+20))
if an!=25966{goto f
}
i:if c!=0{goto w
}
D=2
x: *_i32(a,uint32(l1)+8)=D
return
b:if c!=0{goto y
}
C=3
z: *_i32(a,uint32(l1)+8)=C
return
A:ah=int32(*_u16(a,uint32(b)+20))
if ah!=15678{goto B
}
C:if c== -1{goto D
}
B=3
E: *_i32(a,uint32(l1)+8)=B
return
j:if c==1{goto F
}
A=2
G: *_i32(a,uint32(l1)+8)=A
return
H:ae=int32(*_u16(a,uint32(b)+20))
if ae!=15676{goto I
}
J:if c==1{goto K
}
z=3
L: *_i32(a,uint32(l1)+8)=z
return
k:if c== -1{goto M
}
y=2
N: *_i32(a,uint32(l1)+8)=y
return
t:ad=int32(*_u16(a,uint32(b)+20))
if ad!=29804{goto H
}
goto k
s:ac=int32(*_u8(a,uint32(b)+20))
switch ac-60{case 0:goto k
case 1:goto b
case 2:goto j
default:goto f
}
M:y=3
goto N
O:ag=int32(*_u16(a,uint32(b)+20))
if ag!=29799{goto A
}
goto j
I:af=int32(*_u16(a,uint32(b)+20))
if af!=25964{goto O
}
goto J
K:z=2
goto L
F:A=3
goto G
P:aj=int32(*_u16(a,uint32(b)+20))
if aj==15677{goto b
}
ak=int32(*_u16(a,uint32(b)+20))
if ak!=29029{goto v
}
goto b
B:ai=int32(*_u16(a,uint32(b)+20))
if ai!=25959{goto P
}
goto C
D:B=2
goto E
y:C=2
goto z
w:D=3
goto x
}
func Fn10339(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,W,r,e,X,Y,Z,s,aa,ab,ac,ad,b,t,ae,u int32
var d,v,af,ag,f,ah,g,ai,w,aj,ak,h,al,i,am,x int32
var an,y,ao,z,A,ap,aq,B,ar,C,as,D,at,n,o,au int32
var E,F,G,H,I,J,j,K,L,av,aw,ax,ay,N,k,p int32
var q,O,P,az,Q,aA,aB,aC,R,aD,aE,S,aF,T,aG,aH int32
var aI,aJ,U,aK,aL,c,V int32
l=0
W=m.G0
r=16
e=W-r
m.G0=e
X= *_i32(a,uint32(l0)+28)
Y=int32(*_u8(a,uint32(l0)+24))
Z= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(e)+4)=Z
*_i32(a,uint32(e))=e+12
if Y==8{goto i
}
s=l
j:aa=Fn11539(m,X,s,9242667,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa== -1{goto e
}
ac= *_i32(a,uint32(e)+12)
ad= *_i32(a,uint32(ac))
b= *_i32(a,uint32(ad-8))
if b==0{goto k
}
u=0
d= -1
if b==u{c=d
goto a
}
v= *_i32(a,uint32(b)+4)
if v==0{goto l
}
af= *_i32(a,uint32(v))
ag= *_i32(a,uint32(af))
f=ag
m:if f==0{c=d
goto a
}
if f==0{goto n
}
ah= *_i32(a,uint32(f)+8)
g=ah
o:if g==0{c=d
goto a
}
ai= *_i32(a,uint32(g)+4)
switch ai-1{case 0:z=u
goto f
case 1:goto p
case 2:goto q
default:c=d
}
a:if c== -1{goto r
}
V=3
s: *_i32(a,uint32(l1)+8)=V
e:m.G0=e+16
return
i:s=l0+r
goto j
b:return
k:t=0
Fn13876(m,t,8520852,t)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto e
l:f=0
goto m
n:g=0
goto o
g:az= *_i32(a,uint32(b))
Q=Fn15573(m,az,9437774)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
if Q<0{c=d
goto a
}
aB= *_i32(a,uint32(b))
aC= *_i32(a,uint32(g))
R=Fn15573(m,aB,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if R<0{c=d
goto a
}
aE= *_i32(a,uint32(b))
S=Fn15573(m,aE,9358281)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if S<0{c=d
goto a
}
T=Q+O+R+S
aG= *_i32(a,uint32(P))
if aG!=0{goto t
}
U=T
u:aK= *_i32(a,uint32(b)+4)
Fn15479(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
c=U
goto a
c: *_i32(a,uint32(b)+20)=1
O=p
P=q
goto g
h:au= *_i32(a,uint32(b)+20)
if au==0{p=n
q=o
goto c
}
E= *_i32(a,uint32(b)+4)
if E==0{goto v
}
F= *_i32(a,uint32(E))
G=F
H= -1
w:I=H+1
J= *_i32(a,uint32(G))
if J!=F{G=J
H=I
goto w
}
j=I
x:if j<=0{goto y
}
if j==1{goto z
}
K=j-1
L=K
A:av= *_i32(a,uint32(b))
aw= *_i32(a,uint32(b)+24)
ax=Fn15573(m,av,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if ax== -1{k= -1
goto d
}
N=L-1
if N!=0{L=N
goto A
}
k=K
d: *_i32(a,uint32(b)+20)=1
O=k+n
P=o
goto g
q:D=b+16
at= *_i32(a,uint32(b)+16)
if at==0{p=l
q=D
goto c
}
n=l
o=D
goto h
f:A=Fn16093(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
if A<0{c=d
goto a
}
aq= *_i32(a,uint32(b))
B=Fn15573(m,aq,9358281)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if B<0{c=d
goto a
}
C=A+z+B
as= *_i32(a,uint32(b)+16)
if as==0{goto B
}
*_i32(a,uint32(b)+20)=0
n=C
o=b+16
goto h
p:w= *_i32(a,uint32(b)+4)
if w==0{goto C
}
aj= *_i32(a,uint32(w))
ak= *_i32(a,uint32(aj))
h=ak
D:if h==0{c=d
goto a
}
if h==0{goto E
}
al= *_i32(a,uint32(h)+8)
i=al
F:if i==0{c=d
goto a
}
am= *_i32(a,uint32(i)+4)
if am!=2{c=d
goto a
}
x=1
*_i32(a,uint32(i)+4)=x
an= *_i32(a,uint32(b))
y=Fn15539(m,an,x,b+28)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if y<0{c=d
goto a
}
z=y
goto f
C:h=0
goto D
E:i=0
goto F
B:p=C
q=b+16
goto c
v:j= -1
goto x
y:k= -1
goto d
z:k=0
goto d
t:aH= *_i32(a,uint32(b))
aI=Fn15573(m,aH,9843598)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
U=aI+T
goto u
r:V=2
goto s
}
func Fn10868(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,I,h,s,j,J,K,L,b,N,O,P,d,t,e int32
var k,Q,R,u,l,S,T,v,U,V,n,w,o,x,f,g int32
var y,z,p,A,W,X,Y,Z,B,q,i,aa,C,ab,D,ac int32
var ad,E,r,ae,F,af,c int32
G=m.G0
H=m.G4
if G-H<65536{goto e
}
I=m.G0
h=I-16
m.G0=h
s=1
j= *_i32(a,uint32(l0))
J= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(l0)+788)
L= *_i32(a,uint32(l0)+136)
b= *_i32(a,uint32(j))
N= *_i32(a,uint32(j)+4)
O=Fn10846(m,l1,j,J,K,L,l0+700,b,N,15)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O!=0{c=s
goto a
}
d= *_i32(a,uint32(l1))
if d==0{goto f
}
t=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l1)+12)=uint8(t)
if d==1{goto g
}
e=b+1
switch t-254{case 0:goto h
case 1:goto i
default:}
ac=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(l1)+12)=uint8(ac)
if 3<=uint32(d){goto j
}
E=0
*_u8(a,uint32(l1)+13)=uint8(E)
c=E
a:m.G0=h+16
return c
e:base.Wasm_trap_unreachable()
for{}
b:return 0
d: *_i32(a,uint32(h))=r
Fn10898(m,0,2,9514357,h)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
F=0
Fn10898(m,F,2,9038190,F)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
c=s
goto a
f:r=2199
goto d
g:r=2203
goto d
h:z=0
p=Fn37982(m,e,z,d-1)
a=m.M
if p==z{goto k
}
A=p-e
*_i32(a,uint32(l1)+28)=A
W= *(*int32)(unsafe.Add(a,_consts[65]))
X=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,e,A,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(l1)+24)=X
Z= *_i32(a,uint32(l1))
B=p+1
q=Z+(b-B)
*_i32(a,uint32(l1)+36)=q
i=0
if q==i{c=i
goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[66]))
C=m.T0[aa].(func(*base.Module,int32)int32)(m,q)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
*_i32(a,uint32(l1)+32)=C
D= *_i32(a,uint32(l1)+36)
if D==0{c=i
goto a
}
base.MemoryCopy(m,C,B,D)
c=i
goto a
i: *_i32(a,uint32(l1)+560)=2000
k=0
Q= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(l1)+553)=Q
R=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
*_u8(a,uint32(l1)+557)=uint8(R)
u=l1+40
l=d-1
if uint32(l)<3{g=k
goto c
}
S=int32(*_u16(a,uint32(b)+1))
*_i32(a,uint32(l1)+560)=S
T=int32(*_u8(a,uint32(b)+3))
if T!=35{goto l
}
if uint32(l)<8{g=k
goto c
}
v=l1+553
U=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(v)+4)=uint8(U)
V= *_i32(a,uint32(b)+4)
*_i32(a,uint32(v))=V
n=b+9
m:w=0
o=e-n+l
if o==w{g=w
goto c
}
x=512
if x<=o{goto n
}
f=o
o:if f==0{g=f
goto c
}
base.MemoryCopy(m,u,n,f)
g=f
c:y=0
*_u8(a,uint32(l1)+558)=uint8(y)
*_u8(a,uint32(g+u))=uint8(y)
c=k
goto a
l:n=b+3
goto m
n:f=x
goto o
k:r=2218
goto d
j:ad=int32(*_u8(a,uint32(b)+2))
*_u8(a,uint32(l1)+13)=uint8(ad)
c=0
goto a
}
func Fn10967(m*base.Module,l0 int32)int32{a:=m.M
var h,E,F,i,b,c,j,G,k,H,I,s,J,t,u,v int32
var w,K,L,N,l,O,n,o,x,y,d,P,Q,R,z,S int32
var T,p,U,A,q,r,B,V,W,X,Y,Z,aa,f,ab,C int32
var ac,ad,D,ae,e int32
var g int64
_,_,_,_=K,P,R,X
h=0
E=m.G0
F=m.G4
if E-F<65536{goto h
}
i=m.G0
b=i+ -64
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[69]))
if c==0{goto i
}
k= *_i32(a,uint32(c)+4)
if l0&1|k&64==0{goto j
}
g=0
*_i64(a,uint32(b)+56)=g
*_i64(a,uint32(b)+48)=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i32(a,uint32(b)+28)=8
if k&8192!=0{goto e
}
t=k&4096
if uint32(l0)<16{goto k
}
u=0
l:if u==0{goto m
}
n:K=Fn10965(m,c,i+-36)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[69]))
if N!=0{goto e
}
d=h
c:P=28086616
Q= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[70]))=Q-1
R=28086616
z= *(*int32)(unsafe.Add(a,_consts[70]))
if z<=0{goto o
}
S= *(*int32)(unsafe.Add(a,_consts[71]))
T= *(*int32)(unsafe.Add(a,_consts[72]))
p=S+T*(z-1)
p:if p!=0{goto q
}
A=0
r: *(*int32)(unsafe.Add(a,_consts[69]))=A
q= *_i32(a,uint32(b)+48)
if q==0{goto b
}
r= *_i32(a,uint32(b)+56)
if r==0{goto b
}
if 15<uint32(l0){goto b
}
B= *(*int32)(unsafe.Add(a,_consts[73]))
if B&1048576!=0{goto s
}
if B&2!=0{goto b
}
W= *(*int32)(unsafe.Add(a,_consts[74]))
X=m.T0[W].(func(*base.Module,int32,int32)int32)(m,q,r)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:if d!=0{goto t
}
f:f=1
ab=int32(*_u8(a,uint32(b)+44))
if ab&f==0{goto g
}
C= *_i32(a,uint32(b)+32)
if C==0{goto g
}
Fn11415(m,C)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+32)=0
g:ad=int32(*_u8(a,uint32(b)+60))
if ad&1==0{e=f
goto d
}
D= *_i32(a,uint32(b)+48)
if D==0{e=f
goto d
}
Fn11415(m,D)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=f
d:m.G0=b- -64
return e
h:base.Wasm_trap_unreachable()
for{}
i:if uint32(l0)<16{goto u
}
j=8999870
v: *_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=j
Fn10898(m,8786758,8,8614308,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=0
goto d
u:j=9006516
goto v
a:return 0
j:H= *_i32(a,uint32(c))
I= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+24)=I
*_i32(a,uint32(b)+20)=H+20
if uint32(l0)<16{goto w
}
s=8999870
x: *_i32(a,uint32(b)+16)=s
Fn10898(m,8786758,8,9535651,i+-48)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=0
goto d
w:s=9006516
goto x
e:l= *(*int32)(unsafe.Add(a,_consts[70]))
if l==0{d=h
goto c
}
O= *(*int32)(unsafe.Add(a,_consts[71]))
if l<=0{d=h
goto c
}
n=O
o=l-1
y:x= *_i32(a,uint32(n))
y=base.B2i32(x==c)
if x==c{d=y
goto c
}
if o!=0{n=n+4
o=o-1
goto y
}
d=y
goto c
k:u=t
goto l
m:if t!=0{goto z
}
v=11
A:if uint32(l0)<=15{goto B
}
w=v
C: *_i32(a,uint32(b)+28)=w
goto n
z:v=10
goto A
B:w=9
goto C
o:p=0
goto p
q:U= *_i32(a,uint32(p))
A=U
goto r
s:Fn10963(m,q,r)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
t:Fn10958(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn11415(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto f
goto f
}
func Fn11016(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var N,b,j,r,s,t,k,u,v,w,f,l,d,x,y,z int32
var A,g,h,B,C,n,o,D,E,i,F,G,H,p,q,I int32
var J,K,L,c,O,P,Q,R,S,e int32
N=m.G0
b=N-8208
m.G0=b
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
if l1&1!=0{goto c
}
*_i64(a,uint32(l2)+16)=0
*_i32(a,uint32(l2))=0
if l1&2!=0{goto c
}
*_i32(a,uint32(l2)+8)=0
c:j=0
*_i32(a,uint32(l2)+24)=j
*_i32(a,uint32(l2)+4)=j
*_i32(a,uint32(l2)+12)=l1& -257
r=4096
s=Fn37982(m,l0,j,r)
a=m.M
if s!=0{goto d
}
t=r
e:if t==4096{e= -3
goto b
}
k= -1
u= *_i32(a,uint32(l2)+8)
if 2147483646<uint32(u){e=k
goto b
}
v= *_i32(a,uint32(l2))
if 2147483646<uint32(v){e=k
goto b
}
if uint32(2147483646-u)<=uint32(v){e=k
goto b
}
w=b+8206
if l1&4096!=0{goto f
}
g=l0
h=0
g:B=g+1
C=b+16+h
n=int32(*_u8(a,uint32(g)))
if n!=92{goto h
}
o=int32(*_u8(a,uint32(g)+1))
if o!=0{goto i
}
D=B
j:if o!=0{goto k
}
E=92
l:i=D
F=E|16384
m: *_u16(a,uint32(C))=uint16(F)
if 8187<uint32(h){goto n
}
G=i+1
H=b+16+h
p=int32(*_u8(a,uint32(i)))
if p!=92{goto o
}
q=int32(*_u8(a,uint32(i)+1))
if q!=0{goto p
}
I=G
q:if q!=0{goto r
}
J=92
s:K=I
L=J|16384
t: *_u16(a,uint32(H+2))=uint16(L)
g=K
h=h+4
goto g
b:m.G0=b+8208
return e
d:t=s-l0
goto e
a:O=0
*_u16(a,uint32(c))=uint16(O)
if l1&128!=0{goto u
}
R=Fn11018(m,b+16,l2,b)
a=m.M
S=m.ExcPending
if S!=0{goto v
}
e=R
goto b
w:c=d+6
goto a
x:c=d+8
goto a
y:c=d+10
goto a
f:f=l0
l= -6
z:d=b+16+l
x=int32(*_u8(a,uint32(f)))
if x==0{goto w
}
*_u16(a,uint32(d+6))=uint16(x)
y=int32(*_u8(a,uint32(f+1)))
if y==0{goto x
}
*_u16(a,uint32(d+8))=uint16(y)
z=int32(*_u8(a,uint32(f+2)))
if z==0{goto y
}
*_u16(a,uint32(d+10))=uint16(z)
A=l+6
if uint32(A)<8184{f=f+3
l=A
goto z
}
c=w
goto a
h:if n==0{c=C
goto a
}
i=B
F=n
goto m
i:D=g+2
goto j
k:E=o
goto l
n:c=w
goto a
o:if p!=0{K=G
L=p
goto t
}
c=H+2
goto a
p:I=i+2
goto q
r:J=q
goto s
u:P=Fn11017(m,b+16,l2,b)
a=m.M
Q=m.ExcPending
if Q==0{e=P
goto b
}
v:return 0
}
func Fn11017(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,Q,R,S,f,T,U,V,g,B,C,W,X,l,Y,n int32
var c,h,q,Z,aa,D,r,s,E,d,b,e,t,F,u,v int32
var G,w,x,ab,H,I,J,K,y,z,L,N,O,ac,i,j int32
var k,P,A,o int32
p=0
Q=m.G0
R=m.G4
if Q-R<65536{goto h
}
S=m.G0
f=S+ -8192
m.G0=f
T=int32(*_u16(a,uint32(l0)))
if T!=123{goto f
}
U=int32(*_u16(a,uint32(l0)+2))
if U!=125{goto f
}
V=int32(*_u16(a,uint32(l0)+4))
if V==0{goto i
}
f:g=p
j:B=l0+g
C=int32(*_u16(a,uint32(B)))
if C==123{goto k
}
if C!=0{g=g+2
goto j
}
i:W=Fn11018(m,l0,l1,l2)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
o=W
c:m.G0=f- -8192
return o
h:base.Wasm_trap_unreachable()
for{}
k:if g!=0{goto l
}
l=f
m:Y=0
*_u16(a,uint32(l))=uint16(Y)
n=B+2
c=n
h=p
d:q=int32(*_u16(a,uint32(c)))
switch q-123{case 0:goto n
case 1:A=h
goto e
case 2:goto o
default:}
if q!=91{goto p
}
D=c
q:r=D+2
s=int32(*_u16(a,uint32(r)))
if s!=93{goto r
}
s:if s!=0{goto t
}
E=c
u:c=E+2
goto d
b:return 0
l:if g!=0{goto v
}
w:l=g+f
goto m
v:base.MemoryCopy(m,f,l0,g)
goto w
e:c=c+2
h=A
goto d
o:if h==0{goto x
}
A=h-1
goto e
n:c=c+2
h=h+1
goto d
p:if q!=0{A=h
goto e
}
Z=Fn11018(m,f,l1,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
o=Z
goto c
r:if s!=0{D=r
goto q
}
goto s
t:E=r
goto u
x:if uint32(n)<=uint32(c){goto y
}
z:o=0
goto c
y:d=n
b=n
e=p
A:t=int32(*_u16(a,uint32(b)))
switch t-123{case 0:goto B
case 1:i=d
j=b
k=e
goto a
case 2:goto C
default:}
if t==44{goto D
}
if t!=91{i=d
j=b
k=e
goto a
}
F=b
E:u=F+2
v=int32(*_u16(a,uint32(u)))
if v!=93{goto F
}
G:if v!=0{goto H
}
G=b
I:i=d
j=G
k=e
a:P=j+2
if uint32(P)<=uint32(c){d=i
b=P
e=k
goto A
}
goto z
g:if uint32(d)<uint32(b){goto J
}
K=l
K:y=K
z=c+2
L:L=int32(*_u16(a,uint32(z)))
*_u16(a,uint32(y))=uint16(L)
N=2
if L!=0{y=y+N
z=z+N
goto L
}
O=Fn11017(m,f,l1,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
switch O+3{case 0,3:goto M
default:o=O
goto c
}
D:if e!=0{i=d
j=b
k=e
goto a
}
goto g
C:if e==0{goto g
}
i=d
j=b
k=e-1
goto a
B:i=d
j=b
k=e+1
goto a
F:if v!=0{F=u
goto E
}
goto G
H:G=u
goto I
J:w=l
x=d
N:ab=int32(*_u16(a,uint32(x)))
*_u16(a,uint32(w))=uint16(ab)
H=2
I=w+H
J=x+H
if uint32(J)<uint32(b){w=I
x=J
goto N
}
K=I
goto K
M:i=b+2
j=b
k=0
goto a
}
func Fn11388(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,aq,Q,R,ar,as,at,S,au,av,aw,ax,ay,l,az,n int32
var T,aA,aB,w,aC,U,e,aD,aE,aF,aG,aH,aI,V,h,W int32
var X,aJ,x,Y,aK,aL,b,Z,aa,c,y,aM,ab,z,ac,o int32
var p,ad,aN,aO,ae,A,af,B,f,aP,C,aQ,aR,aS,aT,aU int32
var aV,ag,q,aW,i,r,aX,aY,j,aZ,D,E,F,ah,a0,a1 int32
var a2,a3,ai,d,G,a4,aj,H,ak,s,t,al,a5,a6,am,I int32
var an,J,u,v,K,a7,a8,L,a9,ba,N,k int32
var ao,bb,bc,O,bd,ap,be,bf,P,bg int64
_,_=bb,be
g=0
if l1==g{goto q
}
if l2==0{goto r
}
aq=int32(*_u8(a,uint32(l2)+26))
if aq!=1{goto s
}
Q= *_i32(a,uint32(l1)+4)
R=Q&33554432
if R!=0{goto t
}
as= *_i32(a,uint32(l1)+124)
at= *_i32(a,uint32(l2)+8)
S=as+at<<4
u:au=int32(*_u8(a,uint32(S)+8))
if au!=6{goto v
}
av=int32(*_u8(a,uint32(l2)+25))
switch av{case 0:goto w
case 1:goto x
default:k=g
}
b:return k
q:return 0
r:return 0
s:return 0
t:ar= *_i32(a,uint32(l2)+8)
S=ar
goto u
v:return 0
c:if F&2!=0{goto y
}
ah=D+160
a0=int32(*_u8(a,uint32(l1)+7))
if a0&2!=0{goto z
}
a2= *_i32(a,uint32(l1)+124)
a3= *_i32(a,uint32(l2)+8)
ai=a2+a3<<4
A:d= *_i32(a,uint32(ai))
ap= *_i64(a,uint32(d)+8)
if ap==0{goto B
}
P=ap
C:G= *_i32(a,uint32(ah)+16)
a4= *_i32(a,uint32(ah)+12)
aj= *_i32(a,uint32(G+(a4|base.I32_wrap_i64(P))<<2))
if aj== -1{goto D
}
H=aj+G
ak= *_i32(a,uint32(H)+24)
if ak==d{J=H
goto i
}
s=H
t=ak
E:bg= *_i64(a,uint32(s)+16)
if bg!=P{goto d
}
if t==0{goto d
}
al= *_i32(a,uint32(t)+16)
a5= *_i32(a,uint32(d)+16)
if al!=a5{goto d
}
a6=Fn37983(m,t+20,d+20,al)
a=m.M
if a6==0{J=s
goto i
}
d:am= *_i32(a,uint32(s)+12)
if am== -1{goto F
}
I=am+G
an= *_i32(a,uint32(I)+24)
if an!=d{s=I
t=an
goto E
}
J=I
i:u=J
j:if u==0{goto G
}
v= *_i32(a,uint32(u))
K= *_i32(a,uint32(v)+12)
if K&2048!=0{goto H
}
if K&7!=1{goto I
}
k:L=0
if E==L{N=L
goto l
}
a9= *_i32(a,uint32(v)+24)
ba=int32(*_u8(a,uint32(a9)+16))
if ba&32!=0{N=L
goto l
}
N=base.B2i32(K&32==0)
l: *_u8(a,uint32(l3))=uint8(N)
k=v
goto b
e:if j==0{goto J
}
aZ= *_i32(a,uint32(j)+16)
D=j
E=0
F=aZ
goto c
w:i= *_i32(a,uint32(l1)+12)
if i==0{goto K
}
r= *_i32(a,uint32(i)+16)
if r&2|Q&1048576!=0{goto L
}
aX= *_i32(a,uint32(l2)+4)
switch aX&15-1{case 0:D=i
E=g
F=r
goto c
case 1:goto M
case 2:goto N
default:k=g
goto b
}
x:if R!=0{goto O
}
ax= *_i32(a,uint32(l1)+124)
ay= *_i32(a,uint32(l2)+4)
l=ax+ay<<4
P:az=int32(*_u8(a,uint32(l)+8))
if az!=6{goto Q
}
if l0!=0{goto R
}
aa= *(*int32)(unsafe.Add(a,_consts[75]))
c= *_i32(a,uint32(l)+16)
ao= *_i64(a,uint32(c)+8)
if ao==0{goto S
}
O=ao
T:y= *_i32(a,uint32(aa)+16)
aM= *_i32(a,uint32(aa)+12)
ab= *_i32(a,uint32(y+(aM|base.I32_wrap_i64(O))<<2))
if ab== -1{goto U
}
z=ab+y
ac= *_i32(a,uint32(z)+24)
if ac==c{B=z
goto m
}
o=z
p=ac
V:bd= *_i64(a,uint32(o)+16)
if bd!=O{goto f
}
if p==0{goto f
}
ad= *_i32(a,uint32(p)+16)
aN= *_i32(a,uint32(c)+16)
if ad!=aN{goto f
}
aO=Fn37983(m,p+20,c+20,ad)
a=m.M
if aO==0{B=o
goto m
}
f:ae= *_i32(a,uint32(o)+12)
if ae== -1{goto W
}
A=ae+y
af= *_i32(a,uint32(A)+24)
if af!=c{o=A
p=af
goto V
}
B=A
m:f=B
n:if f==0{goto X
}
aP= *_i32(a,uint32(l1)+104)
C= *_i32(a,uint32(f))
aQ=int32(*_u8(a,uint32(C)+17))
if aQ&4==0{goto o
}
aR=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if aR&16!=0{q=1
goto g
}
aS= *(*int32)(unsafe.Add(a,_consts[77]))
aT= *(*int32)(unsafe.Add(a,_consts[75]))
aU= *_i32(a,uint32(aT)+16)
if uint32(aS)<=uint32((f-aU)>>5){goto o
}
q=0
g:if q!=0{goto Y
}
aW= *_i32(a,uint32(f))
j=aW
goto e
O:aw= *_i32(a,uint32(l2)+4)
l=aw
goto P
Q:return 0
R:n= *_i32(a,uint32(l)+16)
if l0==0{goto p
}
T=Fn13325(m,l0+216,n)
a=m.M
if T==0{goto p
}
aA= *_i32(a,uint32(T))
Z=aA
Z:j=Z
goto e
p:aB= *(*int32)(unsafe.Add(a,_consts[78]))
w=Fn13325(m,aB,n)
a=m.M
if w==0{goto h
}
if l1!=0{goto aa
}
U=0
ab:e= *_i32(a,uint32(w))
aD=int32(*_u8(a,uint32(e)+17))
if aD&4!=0{goto ac
}
ad:aI=int32(*_u8(a,uint32(e)))
if aI!=2{b=e
goto a
}
V= *_i32(a,uint32(e)+360)
if V==0{goto h
}
if V==U{b=e
goto a
}
h:h=0
if l1==h{b=h
goto a
}
W= *_i32(a,uint32(l1)+12)
if W==0{b=h
goto a
}
X= *_i32(a,uint32(W)+4)
aJ= *_i32(a,uint32(X)+16)
x= *_i32(a,uint32(n)+16)
if aJ!=x{b=h
goto a
}
Y=20
aK=Fn13678(m,X+Y,x,n+Y,x)
a=m.M
if aK!=0{b=h
goto a
}
aL= *_i32(a,uint32(l1)+12)
b=aL
a:Z=b
goto Z
aa:aC= *_i32(a,uint32(l1)+104)
U=aC
goto ab
ac:aE=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if aE&16!=0{goto h
}
aF= *(*int32)(unsafe.Add(a,_consts[77]))
aG= *(*int32)(unsafe.Add(a,_consts[75]))
aH= *_i32(a,uint32(aG)+16)
if uint32((w-aH)>>5)<uint32(aF){b=e
goto a
}
goto ad
S:bb=Fn13772(m,c)
a=m.M
bc= *_i64(a,uint32(c)+8)
O=bc
goto T
U:f=0
goto n
W:f=0
goto n
X:return 0
o:aV=int32(*_u8(a,uint32(C)))
if aV!=2{q=0
goto g
}
ag= *_i32(a,uint32(C)+360)
q=base.B2i32(ag==0)|base.B2i32(ag!=aP)
goto g
Y:return 0
K:return 0
L:return 0
M:if r&8==0{k=g
goto b
}
aY= *_i32(a,uint32(i)+8)
j=aY
goto e
N:D=i
E=1
F=r
goto c
J:return 0
y:return 0
z:a1= *_i32(a,uint32(l2)+8)
ai=a1
goto A
B:be=Fn13772(m,d)
a=m.M
bf= *_i64(a,uint32(d)+8)
P=bf
goto C
D:u=0
goto j
F:u=0
goto j
G:return 0
H:return 0
I:a7= *_i32(a,uint32(v)+24)
a8= *_i32(a,uint32(l1)+12)
if a7!=a8{k=0
goto b
}
goto k
goto k
}
func Fn11865(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Y,d,x,y,z,o,A,Z,aa,ab,f,p,B,ac,C,ad int32
var ae,af,h,D,E,ag,F,ah,G,i,ai,aj,ak,al,q,H int32
var am,an,ao,ap,aq,ar,as,I,c,at,j,J,au,K,L,N int32
var r,O,av,aw,ax,g,s,P,ay,Q,az,aA,aB,k,R,S int32
var aC,T,aD,U,l,aE,aF,aG,t,n,aH,V,u,v,aI,aJ int32
var W,aK,aL,aM,e,aN,aO,aP,w,X,aQ,aR,aS,aT,aU,aV int32
var b int32
Y=m.G0
d=Y-48
m.G0=d
x= *_i32(a,uint32(l0)+16)
y= *(*int32)(unsafe.Add(a,_consts[79]))
z= *_i32(a,uint32(y)+260)
o= *_i32(a,uint32(z)+16)
if x==o{goto f
}
f=x
p=y
g:B= *_i32(a,uint32(p)+264)
ac= *_i32(a,uint32(B)+16)
if ac==f{goto h
}
h=f
D=p
i:E= *_i32(a,uint32(D)+84)
ag= *_i32(a,uint32(E)+16)
if ag!=h{goto j
}
F=20
ah=Fn13678(m,l0+F,h,E+F,h)
a=m.M
if ah!=0{goto k
}
G=3
l:i=G
c:if i!=0{goto m
}
switch l1{case 0:goto n
default:case 2:goto o
}
t= *(*int32)(unsafe.Add(a,_consts[80]))
if t==0{goto d
}
n=l0+20
aH= *_i32(a,uint32(l0)+16)
V=Fn37982(m,n,92,aH)
a=m.M
if V!=0{goto p
}
e=Fn13252(m,t,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if e==0{goto d
}
aO=int32(*_u8(a,uint32(e)+4))
if aO&64!=0{goto q
}
aP= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aP+1
b=e
a:m.G0=d+48
return b
f:A=20
Z=Fn13678(m,l0+A,o,z+A,o)
a=m.M
if Z!=0{aa= *(*int32)(unsafe.Add(a,_consts[79]))
ab= *_i32(a,uint32(l0)+16)
f=ab
p=aa
goto g
}
i=1
goto c
h:C=20
ad=Fn13678(m,l0+C,f,B+C,f)
a=m.M
if ad!=0{ae= *(*int32)(unsafe.Add(a,_consts[79]))
af= *_i32(a,uint32(l0)+16)
h=af
D=ae
goto i
}
i=2
goto c
j:i=0
goto c
k:G=0
goto l
m:switch l1{case 0:goto r
default:case 2:goto s
}
ak=int32(*_u8(a,uint32(l0)+4))
if ak&64!=0{b=l0
goto a
}
al= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=al+1
b=l0
goto a
s: *_i32(a,uint32(d)+32)=l0
Fn13872(m,64,8937497,d+32)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
r: *_i32(a,uint32(d)+16)=l0
Fn13872(m,64,8937538,d+16)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
b:return 0
n:as=int32(*_u8(a,uint32(l0)+20))
if as==92{goto t
}
aF=int32(*_u8(a,uint32(l0)+4))
if aF&64!=0{b=l0
goto a
}
aG= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aG+1
b=l0
goto a
o:q= *(*int32)(unsafe.Add(a,_consts[81]))
if q!=0{goto u
}
aq=int32(*_u8(a,uint32(l0)+4))
if aq&64!=0{b=l0
goto a
}
ar= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ar+1
b=l0
goto a
u:H=20
am= *_i32(a,uint32(q)+16)
an= *_i32(a,uint32(l0)+16)
ao=Fn13786(m,q+H,am,9165863,1,l0+H,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
b=ao
goto a
t:I= *_i32(a,uint32(l0)+16)
c=Fn11462(m,(I+27)&-8)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
j=I-1
*_i32(a,uint32(c)+16)=j
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
J=c+20
if j!=0{goto v
}
w:au=0
*_u8(a,uint32(j+J))=uint8(au)
K= *_i32(a,uint32(c)+16)
L= *(*int32)(unsafe.Add(a,_consts[79]))
N= *_i32(a,uint32(L)+260)
r= *_i32(a,uint32(N)+16)
if K==r{goto x
}
g=K
s=L
y:P= *_i32(a,uint32(s)+264)
ay= *_i32(a,uint32(P)+16)
if ay==g{goto z
}
k=g
R=s
A:S= *_i32(a,uint32(R)+84)
aC= *_i32(a,uint32(S)+16)
if aC!=k{goto B
}
T=20
aD=Fn13678(m,c+T,k,S+T,k)
a=m.M
if aD!=0{goto C
}
U=3
D:l=U
e:if l==0{goto E
}
*_i32(a,uint32(d))=c
Fn13872(m,64,8937538,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
v:base.MemoryCopy(m,J,l0+21,j)
goto w
x:O=20
av=Fn13678(m,c+O,r,N+O,r)
a=m.M
if av!=0{aw= *(*int32)(unsafe.Add(a,_consts[79]))
ax= *_i32(a,uint32(c)+16)
g=ax
s=aw
goto y
}
l=1
goto e
z:Q=20
az=Fn13678(m,c+Q,g,P+Q,g)
a=m.M
if az!=0{aA= *(*int32)(unsafe.Add(a,_consts[79]))
aB= *_i32(a,uint32(c)+16)
k=aB
R=aA
goto A
}
l=2
goto e
B:l=0
goto e
C:U=0
goto D
E:b=c
goto a
d:w= *(*int32)(unsafe.Add(a,_consts[81]))
if w!=0{goto F
}
aU=int32(*_u8(a,uint32(l0)+4))
if aU&64!=0{b=l0
goto a
}
aV= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aV+1
b=l0
goto a
p:u=V-n
v=Fn13250(m,t,n,u)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
if v==0{goto d
}
aJ= *_i32(a,uint32(v)+16)
W=1
aK= *_i32(a,uint32(l0)+16)
aL=Fn13786(m,v+20,aJ,9165863,W,n+u+W,aK+(u^-1))
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
b=aL
goto a
q:b=e
goto a
F:X=20
aQ= *_i32(a,uint32(w)+16)
aR= *_i32(a,uint32(l0)+16)
aS=Fn13786(m,w+X,aQ,9165863,1,l0+X,aR)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
b=aS
goto a
}
func Fn12316(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,O,P,Q,g,R,S,c,l,n,T,U,e,o,p,V int32
var q,r,s,t,u,W,X,h,v,Y,w,x,Z,aa,y,ab int32
var ac,i,ad,ae,af,b,z,ag,ah,A,ai,aj,B,ak,al,am int32
var C,an,ao,d,D,E,F,ap,j,G,aq,f,ar,H,I,J int32
var as,k,at,K,au,L,av,aw,ax,ay int32
var az int64
N=m.G0
O=m.G4
if N-O<65536{goto g
}
P=m.G0
m.G0=P-32
*_i32(a,uint32(l0))=l1
Q= *_i32(a,uint32(l1)+4)
g=l0+Q
R=int32(*_u8(a,uint32(g)+8))
if R==12{goto h
}
c=g
i:l= *_i32(a,uint32(l1)+32)
n=l0+l
T=int32(*_u8(a,uint32(n)+8))
if T==0{goto j
}
e=n
k:o=int32(*_u8(a,uint32(c)+8))
if o!=8{goto l
}
q=c
m:r= *_i32(a,uint32(q))
s= *_i32(a,uint32(l1)+8)
t=l0+s
u=int32(*_u8(a,uint32(t)+8))
if u==0{goto n
}
h=t
v=u
o:if v&255!=6{goto p
}
Y= *_i32(a,uint32(h))
b=0
z=Y
q:ag=int32(*_u8(a,uint32(e)+8))
if ag==10{goto r
}
A=e
s:ai= *_i32(a,uint32(r)+20)
aj= *_i32(a,uint32(ai)+24)
B=m.T0[aj].(func(*base.Module,int32,int32,int32,int32)int32)(m,r,z,A,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if b==0{goto c
}
al=int32(*_u8(a,uint32(b)+4))
if al&64!=0{goto c
}
am= *_i32(a,uint32(b))
C=am-1
*_i32(a,uint32(b))=C
if C!=0{goto c
}
Fn11415(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c:ao=int32(*_u8(a,uint32(l1)+27))
if ao==0{goto b
}
if B==0{goto b
}
d=B
t:D= *_i32(a,uint32(d)+8)
if D&65280==0{f=d
goto d
}
if D&255==10{goto u
}
j=d
v:G= *_i32(a,uint32(j))
aq= *_i32(a,uint32(G))
*_i32(a,uint32(G))=aq+1
f=j
d:ar= *_i32(a,uint32(f)+8)
H= *_i32(a,uint32(l1)+12)
az= *_i64(a,uint32(f))
*_i64(a,uint32(l0+H))=az
I=H
J=ar
w: *_i32(a,uint32(l0+I)+8)=J
b:as= *_i32(a,uint32(l1)+4)
k=l0+as
at=int32(*_u8(a,uint32(k)+9))
if at==0{goto e
}
K= *_i32(a,uint32(k))
au= *_i32(a,uint32(K))
L=au-1
*_i32(a,uint32(K))=L
if L!=0{goto e
}
av= *_i32(a,uint32(k))
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e:ax= *_i32(a,uint32(l0))
ay=m.G0
m.G0=ay+32
return ax+56
g:base.Wasm_trap_unreachable()
for{}
h:S= *_i32(a,uint32(g))
c=S
goto i
j:Fn12090(m,l,l0)
a=m.M
U=m.ExcPending
if U==0{e=28089048
goto k
}
a:return 0
p:i=Fn13649(m,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{b=i
z=i
goto q
}
ae=int32(*_u8(a,uint32(l1)+27))
if ae&6==0{goto b
}
af= *_i32(a,uint32(l1)+12)
I=af
J=0
goto w
f:w= *_i32(a,uint32(l1)+8)
x=l0+w
Z=int32(*_u8(a,uint32(x)+8))
if Z!=0{goto x
}
Fn12090(m,w,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
y=28089048
y:Fn12307(m,c,y,l1,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=int32(*_u8(a,uint32(l1)+27))
if ac==0{goto b
}
d=28089048
goto t
l:if o!=10{goto f
}
p= *_i32(a,uint32(c))
V=int32(*_u8(a,uint32(p)+16))
if V!=8{goto f
}
q=p+8
goto m
n:Fn12090(m,s,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
h=28089048
v=X
goto o
x:y=x
goto y
r:ah= *_i32(a,uint32(e))
A=ah+8
goto s
u:E= *_i32(a,uint32(d))
F=E+8
ap=int32(*_u8(a,uint32(E)+17))
if ap==0{f=F
goto d
}
j=F
goto v
}
func Fn12337(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,b,o,F,G,H,p,I,q,r,s,t,J,K,L,N int32
var c,u,v,w,x,O,P,e,Q,R,S,T,U,i,V,y int32
var W,X,Y,Z,z,aa,j,ab,d,ac,ad,h,k,ae,A,af int32
var f,ag,l,ah,ai,n,B,aj,g,ak,C,al,am,an,ao,D int32
E=m.G0
b=E-16
m.G0=b
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(b)+8)=0
o= *_i32(a,uint32(l1)+16)
F=int32(*_u8(a,uint32(l1)+25))
if F!=1{goto c
}
G=int32(*_u8(a,uint32(l1)+26))
switch G{case 0:goto i
case 1:goto e
default:}
c:s=b+12
t=Fn12088(m,s,o,1,l1,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if t!=0{c=t
u=s
goto f
}
K=int32(*_u8(a,uint32(l1)+27))
if K&6!=0{goto j
}
k:N= *_i32(a,uint32(l0))
D=N
l:m.G0=b+16
return D
f:v= *_i32(a,uint32(u))
w= *_i32(a,uint32(l1)+32)
x=l0+w
O=int32(*_u8(a,uint32(x)+8))
if O==0{goto m
}
e=x
n:Q= *_i32(a,uint32(v)+28)
if Q&33554431!=0{goto o
}
T=int32(*_u8(a,uint32(c)+9))
if T==0{d=c
goto g
}
U=int32(*_u8(a,uint32(c)+8))
if U==10{goto p
}
j=c
q:ab= *_i32(a,uint32(j))
*_i32(a,uint32(b)+8)=ab
d=j
g:ac=int32(*_u8(a,uint32(e)+8))
if ac==10{goto r
}
h=e
s:k= *_i32(a,uint32(h))
ae= *_i32(a,uint32(h)+4)
A= *_i32(a,uint32(h)+8)
*_i32(a,uint32(d)+8)=A
*_i32(a,uint32(d)+4)=ae
*_i32(a,uint32(d))=k
if A&65280==0{f=d
goto d
}
af= *_i32(a,uint32(k))
*_i32(a,uint32(k))=af+1
f=d
d:ag=int32(*_u8(a,uint32(l1)+27))
if ag==0{goto h
}
l= *_i32(a,uint32(f))
ah= *_i32(a,uint32(f)+4)
ai= *_i32(a,uint32(l1)+12)
n=l0+ai
B= *_i32(a,uint32(f)+8)
*_i32(a,uint32(n)+8)=B
*_i32(a,uint32(n)+4)=ah
*_i32(a,uint32(n))=l
if B&65280==0{goto h
}
aj= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aj+1
h:g= *_i32(a,uint32(b)+8)
if g==0{goto b
}
ak= *_i32(a,uint32(g))
C=ak-1
*_i32(a,uint32(g))=C
if C==0{goto t
}
am= *_i32(a,uint32(g)+4)
if am&-1008!=0{goto b
}
Fn13207(m,g)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b:ao= *_i32(a,uint32(l0))
D=ao+56
goto l
e:I= *_i32(a,uint32(l0)+40)
q=I+o
r= *_i32(a,uint32(q+4))
if r==0{goto c
}
c=r
u=q+8
goto f
i:H= *_i32(a,uint32(l1)+8)
p=1
if uint32(p)<uint32(H&15-p){goto c
}
goto e
a:return 0
j:L= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+L)+8)=0
goto k
m:Fn12090(m,w,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=28089048
goto n
o:R=Fn12308(m,v,c,e,b+8,1,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=R
goto d
p:i= *_i32(a,uint32(c))
V= *_i32(a,uint32(i)+24)
if V!=0{goto u
}
z=i+8
aa=int32(*_u8(a,uint32(i)+17))
if aa==0{d=z
goto g
}
j=z
goto q
u:y=8
W= *_i32(a,uint32(l0)+12)
X= *_i32(a,uint32(W)+4)
Y=Fn12092(m,c,e,y,int32(uint32(X)>>31),b+y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f=Y
goto d
r:ad= *_i32(a,uint32(e))
h=ad+8
goto s
t:Fn13802(m,g)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
goto b
}
func Fn12580(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var as,c,at,J,au,k,K,L,N,av,O,d,g,P,e,t int32
var l,aw,u,v,j,Q,w,R,S,T,x,ax,U,V,W,ay int32
var h,az,aA,aB,aC,X,aD,b,y,aE,Y,z,Z,n,o,aa int32
var aF,aG,ab,A,ac,B,p,aH,aI,aJ,ad,aK,ae,aL,af,ag int32
var q,aM,ah,C,aN,f,ai,aj,ak,aO,D,al,aP,r,aQ,am int32
var aR,aS,E,aT,an,aU,ao,aV,aW,aX int32
var aY,ap,F,aq,G,s,aZ,ar,a0,a1,H,a2,i,a3,a4,a5 int64
var I,a6 int64
_=a0
as=m.G0
c=as-16
m.G0=c
*_i32(a,uint32(l0))=l1
at= *_i32(a,uint32(l1)+8)
J=l0+at
au= *_i32(a,uint32(l1)+4)
k=l0+au
K=int32(*_u8(a,uint32(k)+8))
if K!=7{goto n
}
O=k
o:d= *_i32(a,uint32(O))
g=J
p:P=int32(*_u8(a,uint32(g)+8))
if P!=4{goto q
}
aY= *_i64(a,uint32(g))
*_i64(a,uint32(c)+8)=aY
f:i= *_i64(a,uint32(c)+8)
aI=int32(*_u8(a,uint32(d)+8))
if aI&4!=0{goto r
}
ae= *_i32(a,uint32(d)+16)
aL= *_i32(a,uint32(d)+12)
af= *_i32(a,uint32(ae+(aL|base.I32_wrap_i64(i))<<2))
if af!= -1{goto s
}
t:C=0
u:if C!=0{f=C
goto d
}
a5= *_i64(a,uint32(c)+8)
I=a5
g:Fn12073(m,I)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
f=28089048
d:ai= *_i32(a,uint32(f)+8)
if ai&65280==0{r=f
goto h
}
if ai&255==10{goto v
}
D=f
w:al= *_i32(a,uint32(D))
aP= *_i32(a,uint32(al))
*_i32(a,uint32(al))=aP+1
r=D
h:a6= *_i64(a,uint32(r))
aQ= *_i32(a,uint32(l1)+12)
am=l0+aQ
aR= *_i32(a,uint32(r)+8)
*_i32(a,uint32(am)+8)=aR
*_i64(a,uint32(am))=a6
x:aS= *_i32(a,uint32(l1)+8)
E=l0+aS
aT=int32(*_u8(a,uint32(E)+9))
if aT==0{goto i
}
an= *_i32(a,uint32(E))
aU= *_i32(a,uint32(an))
ao=aU-1
*_i32(a,uint32(an))=ao
if ao!=0{goto i
}
aV= *_i32(a,uint32(E))
Fn13802(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
i:aX= *_i32(a,uint32(l0))
m.G0=c+16
return aX+28
j:f=28089048
goto d
b:ar= *_i64(a,uint32(b)+8)
if ar==0{goto y
}
H=ar
z:y= *_i32(a,uint32(d)+16)
aE= *_i32(a,uint32(d)+12)
Y= *_i32(a,uint32(y+(aE|base.I32_wrap_i64(H))<<2))
if Y== -1{goto A
}
z=Y+y
Z= *_i32(a,uint32(z)+24)
if Z==b{B=z
goto k
}
n=z
o=Z
B:a2= *_i64(a,uint32(n)+16)
if a2!=H{goto e
}
if o==0{goto e
}
aa= *_i32(a,uint32(o)+16)
aF= *_i32(a,uint32(b)+16)
if aa!=aF{goto e
}
aG=Fn37983(m,o+20,b+20,aa)
a=m.M
if aG==0{B=n
goto k
}
e:ab= *_i32(a,uint32(n)+12)
if ab== -1{goto C
}
A=ab+y
ac= *_i32(a,uint32(A)+24)
if ac!=b{n=A
o=ac
goto B
}
B=A
k:p=B
l:if p!=0{f=p
goto d
}
Fn12075(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto j
m:Fn12576(m,X,J,l1,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto x
n:if K!=10{X=k
goto m
}
L= *_i32(a,uint32(k))
N=L+8
av=int32(*_u8(a,uint32(L)+16))
if av!=7{X=N
goto m
}
O=N
goto o
D:aA=Fn12082(m,d,g,c,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
switch aA-4{case 0:goto E
default:goto j
case 2:goto F
}
G:goto D
H:az= *_i32(a,uint32(g))
g=az+8
goto p
I:e= *_i32(a,uint32(g))
t=int32(*_i8(a,uint32(e)+20))
if 57<t{b=e
goto b
}
l= *_i32(a,uint32(e)+16)
if t<=47{goto J
}
K:u=e+20
v=c+8
j=0
Q=int32(*_u8(a,uint32(u)))
w=base.B2i32(Q==45)
R=u+w
ap=int64(*_i8(a,uint32(R)))
if base.B2i32(1<uint32(l))&base.B2i32(ap==48)!=0{h=j
goto c
}
if 19<l-w{h=j
goto c
}
F=ap-48
*_i64(a,uint32(v))=F
if Q==45{goto L
}
S=1
M:if l!=S{goto N
}
s=F
O:ay=int32(*_u8(a,uint32(u)))
if ay==45{goto P
}
if s<0{h=j
goto c
}
Q:h=1
c:if h!=0{goto f
}
b=e
goto b
q:switch P-6{case 0:goto I
default:goto G
case 4:goto H
}
J:if t!=45{b=e
goto b
}
aw=int32(*_u8(a,uint32(e)+21))
if uint32((aw-58)&255)<246{b=e
goto b
}
goto K
L:S=2
goto M
N:T=w^ -1+l
aq=F
x=R+1
R:ax=int32(*_u8(a,uint32(x)))
U=ax-48
if 9<uint32(U&255){h=j
goto c
}
G=aq*10+base.I64_extend_i32_u(U)&255
*_i64(a,uint32(v))=G
V=1
W=T-V
if W!=0{T=W
aq=G
x=x+V
goto R
}
s=G
goto O
P:if s-1<0{h=j
goto c
}
*_i64(a,uint32(v))=0-s
goto Q
E:aZ= *_i64(a,uint32(c))
*_i64(a,uint32(c)+8)=aZ
goto f
F:aC= *_i32(a,uint32(c))
b=aC
goto b
a:return 0
y:a0=Fn13772(m,b)
a=m.M
a1= *_i64(a,uint32(b)+8)
H=a1
goto z
A:p=0
goto l
C:p=0
goto l
r:a3=int64(*_u32(a,uint32(d)+20))
if uint64(a3)<=uint64(i){I=i
goto g
}
aJ= *_i32(a,uint32(d)+16)
ad=aJ+base.I32_wrap_i64(i)<<4
aK=int32(*_u8(a,uint32(ad)+8))
if aK==0{I=i
goto g
}
f=ad
goto d
s:ag=af
S:q=ag+ae
a4= *_i64(a,uint32(q)+16)
if a4!=i{goto T
}
aM= *_i32(a,uint32(q)+24)
if aM==0{C=q
goto u
}
T:ah= *_i32(a,uint32(q)+12)
if ah!= -1{ag=ah
goto S
}
goto t
v:aj= *_i32(a,uint32(f))
ak=aj+8
aO=int32(*_u8(a,uint32(aj)+17))
if aO==0{r=ak
goto h
}
D=ak
goto w
}
func Fn12629(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,D,E,c,F,k,G,H,f,r,s,I,J,g,K,b int32
var t,u,L,v,i,N,O,w,P,d,l,Q,R,n,S,T int32
var U,e,V,W,j,X,Y,Z,aa,ab,x,ac,ad,y,ae,af int32
var ag,z,ah,o,ai,A,aj,h,ak,p,q,al,B,am,an,ao int32
var ap int64
C=m.G0
D=m.G4
if C-D<65536{goto h
}
E=m.G0
c=E-16
m.G0=c
*_i32(a,uint32(l0))=l1
F= *_i32(a,uint32(l1)+4)
k=l0+F
G=int32(*_u8(a,uint32(k)+8))
if G==12{goto i
}
f=k
j:r= *_i32(a,uint32(l1)+8)
s=l0+r
I=int32(*_u8(a,uint32(s)+8))
if I==0{goto k
}
g=s
l:K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
b=l0+K
t=int32(*_u8(a,uint32(f)+8))
if t!=8{goto m
}
v=f
n:i= *_i32(a,uint32(v))
N=int32(*_u8(a,uint32(g)+8))
if N==6{goto o
}
w=Fn13655(m,g)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=w
l=w
p:Q= *_i32(a,uint32(i)+20)
R= *_i32(a,uint32(Q)+36)
n=m.T0[R].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,l,2,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if n==0{goto q
}
ab=int32(*_u8(a,uint32(n)+8))
if ab!=15{x=n
goto d
}
*_i32(a,uint32(b)+8)=15
b:if d==0{goto c
}
ac=int32(*_u8(a,uint32(d)+4))
if ac&64!=0{goto c
}
ad= *_i32(a,uint32(d))
y=ad-1
*_i32(a,uint32(d))=y
if y!=0{goto c
}
Fn11415(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c:ag= *_i32(a,uint32(l1)+4)
z=l0+ag
ah=int32(*_u8(a,uint32(z)+9))
if ah==0{goto e
}
o= *_i32(a,uint32(z))
ai= *_i32(a,uint32(o))
A=ai-1
*_i32(a,uint32(o))=A
if A!=0{goto e
}
aj= *_i32(a,uint32(l1)+12)
h=l0+aj
ak=int32(*_u8(a,uint32(h)+8))
if ak!=12{goto f
}
p= *_i32(a,uint32(h))
q= *_i32(a,uint32(p))
al= *_i32(a,uint32(p)+4)
B= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h)+8)=B
*_i32(a,uint32(h)+4)=al
*_i32(a,uint32(h))=q
if B&65280==0{goto f
}
am= *_i32(a,uint32(q))
*_i32(a,uint32(q))=am+1
f:Fn13802(m,o)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
e:ao= *_i32(a,uint32(l0))
m.G0=c+16
return ao+28
h:base.Wasm_trap_unreachable()
for{}
i:H= *_i32(a,uint32(k))
f=H
goto j
k:Fn12090(m,r,l0)
a=m.M
J=m.ExcPending
if J==0{g=28089048
goto l
}
a:return 0
g:Fn12307(m,f,g,l1,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+8)=15
goto c
d: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=x
goto b
m:if t!=10{goto g
}
u= *_i32(a,uint32(f))
L=int32(*_u8(a,uint32(u)+16))
if L!=8{goto g
}
v=u+8
goto n
o:O= *_i32(a,uint32(g))
d=0
l=O
goto p
q:T= *_i32(a,uint32(i)+20)
U= *_i32(a,uint32(T)+20)
e=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,i,l,2,c,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if b==e{goto r
}
aa= *(*int32)(unsafe.Add(a,_consts[24]))
if aa==0{x=e
goto d
}
*_i32(a,uint32(b)+8)=15
goto b
r:W=int32(*_u8(a,uint32(e)+8))
if W!=10{goto b
}
j= *_i32(a,uint32(e))
X= *_i32(a,uint32(j))
if X!=1{goto b
}
ap= *_i64(a,uint32(j)+8)
Y= *_i32(a,uint32(j)+16)
*_i32(a,uint32(e)+8)=Y
*_i64(a,uint32(e))=ap
Fn11458(m,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
goto b
}
func Fn12630(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,O,P,Q,b,y,c,R,S,T,e,U,o,f,V,d int32
var z,A,W,p,X,Y,Z,aa,ab,q,ac,r,ad,B,ae,af int32
var ag,ah,g,C,ai,D,aj,s,i,t,ak,E,u,F,j,k int32
var G,al,am,H,v,I,w,l,J,an,ao,x,ap,aq,ar,h int32
var as,at,n,au,av,aw,ax,ay,K,az,aA int32
var L,aB,aC int64
N=m.G0
O=m.G4
if N-O<65536{goto i
}
P=m.G0
m.G0=P-32
*_i32(a,uint32(l0))=l1
Q= *_i32(a,uint32(l1)+12)
b=l0+Q
y= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(c)+16)
S= *_i32(a,uint32(l0)+40)
T= *_i32(a,uint32(l1)+16)
e=S+T
U= *_i32(a,uint32(e))
if R==U{goto j
}
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
c:J= *_i32(a,uint32(y))
an= *_i32(a,uint32(c)+20)
ao= *_i32(a,uint32(an)+36)
x=m.T0[ao].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,J,2,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
if x==0{goto k
}
ay=int32(*_u8(a,uint32(x)+8))
if ay!=15{K=x
goto e
}
*_i32(a,uint32(b)+8)=15
a:az= *_i32(a,uint32(l0))
aA=m.G0
m.G0=aA+32
return az+28
i:base.Wasm_trap_unreachable()
for{}
j:o= *_i32(a,uint32(e)+4)
if 16<=o{goto l
}
if 0<o{goto c
}
g= *_i32(a,uint32(c)+24)
if g==0{goto c
}
C= *_i32(a,uint32(g))
if 2<=uint32(C){goto m
}
s=g
n:i= *_i32(a,uint32(y))
t= *_i32(a,uint32(s)+16)
ak= *_i32(a,uint32(s)+12)
L= *_i64(a,uint32(i)+8)
E= *_i32(a,uint32(t+(ak|base.I32_wrap_i64(L))<<2))
if E== -1{goto o
}
u=E+t
F= *_i32(a,uint32(u)+24)
if F==i{w=u
goto f
}
j=u
k=F
p:aB= *_i64(a,uint32(j)+16)
if aB!=L{goto d
}
if k==0{goto d
}
G= *_i32(a,uint32(k)+16)
al= *_i32(a,uint32(i)+16)
if G!=al{goto d
}
am=Fn37983(m,k+20,i+20,G)
a=m.M
if am==0{w=j
goto f
}
d:H= *_i32(a,uint32(j)+12)
if H== -1{goto q
}
v=H+t
I= *_i32(a,uint32(v)+24)
if I!=i{j=v
k=I
goto p
}
w=v
f:l=w
g:if l==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=l
goto a
l:f=o+c
V=int32(*_u8(a,uint32(f)+8))
if V==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=f
d= *_i32(a,uint32(e)+8)
if d==0{goto a
}
z= *_i32(a,uint32(d)+4)
if z&7296==0{goto a
}
if z&128==0{goto r
}
s:ac=int32(*_u8(a,uint32(f)+8))
if ac==8{goto t
}
af=int32(*_u8(a,uint32(d)+4))
if af&128!=0{goto u
}
Fn12056(m,d,8411317)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
v: *_i32(a,uint32(b)+8)=15
goto a
r:A= *(*int32)(unsafe.Add(a,_consts[83]))
if A==0{goto w
}
p=A
x:X= *_i32(a,uint32(d)+20)
if p==X{goto y
}
Y=int32(*_u8(a,uint32(d)+5))
if Y&8==0{goto z
}
Z= *_i32(a,uint32(d)+32)
aa= *_i32(a,uint32(Z)+20)
ab=Fn13547(m,aa,p)
a=m.M
q=ab
h:if q!=0{goto a
}
goto s
w:W=Fn12017(m)
a=m.M
p=W
goto x
y:q=1
goto h
z:q=0
goto h
t:r= *_i32(a,uint32(f))
ad= *_i32(a,uint32(f)+4)
B= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=B
*_i32(a,uint32(b)+4)=ad
*_i32(a,uint32(b))=r
if B&65280==0{goto a
}
ae= *_i32(a,uint32(r))
*_i32(a,uint32(r))=ae+1
goto a
u:Fn12054(m,d)
a=m.M
ag=m.ExcPending
if ag==0{goto v
}
b:return 0
m:ai=int32(*_u8(a,uint32(g)+4))
if ai&64==0{goto A
}
B:D=Fn13279(m,g)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
*_i32(a,uint32(c)+24)=D
s=D
goto n
A: *_i32(a,uint32(g))=C-1
goto B
o:l=0
goto g
q:l=0
goto g
e: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=K
goto a
k:aq= *_i32(a,uint32(c)+20)
ar= *_i32(a,uint32(aq)+20)
h=m.T0[ar].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,J,2,e,b)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if b==h{goto C
}
ax= *(*int32)(unsafe.Add(a,_consts[24]))
if ax==0{K=h
goto e
}
*_i32(a,uint32(b)+8)=15
goto a
C:at=int32(*_u8(a,uint32(h)+8))
if at!=10{goto a
}
n= *_i32(a,uint32(h))
au= *_i32(a,uint32(n))
if au!=1{goto a
}
aC= *_i64(a,uint32(n)+8)
av= *_i32(a,uint32(n)+16)
*_i32(a,uint32(h)+8)=av
*_i64(a,uint32(h))=aC
Fn11458(m,n)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
goto a
goto a
}
func Fn12761(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,G,H,d,I,g,J,q,K,L,h,N,r,O,s,P int32
var Q,R,e,t,S,T,U,b,V,W,X,Y,Z,aa,i,ab int32
var u,ac,v,ad,ae,af,ag,j,ah,ai,w,aj,ak,k,al,x int32
var am,y,an,ao,ap,aq,z,l,f,ar,A,as,at,B,C,D int32
var n,au,o,av,aw,c,E,ax,p int32
F=m.G0
G=m.G4
if F-G<65536{goto g
}
H=m.G0
d=H-16
m.G0=d
*_i32(a,uint32(l0))=l1
I= *_i32(a,uint32(l1)+8)
g=l0+I
J=int32(*_u8(a,uint32(g)+8))
if J!=6{goto h
}
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(d)+12)=e
t= *_i32(a,uint32(e)+16)
S= *_i32(a,uint32(g))
T= *_i32(a,uint32(e)+20)
U= *_i32(a,uint32(T)+60)
b=m.T0[U].(func(*base.Module,int32,int32,int32)int32)(m,d+12,S,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if b==0{goto i
}
ag=int32(*_u8(a,uint32(b)))
if ag!=2{goto b
}
j= *_i32(a,uint32(b)+36)
if j&1!=0{goto j
}
w=j
k:if w!=0{goto b
}
Fn12102(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
b:ak= *_i32(a,uint32(l1)+8)
k=l0+ak
al=int32(*_u8(a,uint32(k)+9))
if al==0{goto c
}
x= *_i32(a,uint32(k))
am= *_i32(a,uint32(x))
y=am-1
*_i32(a,uint32(x))=y
if y!=0{goto c
}
an= *_i32(a,uint32(k))
Fn13802(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c:ap=int32(*_u8(a,uint32(b)+4))
if ap&16==0{goto l
}
*_i32(a,uint32(d)+12)=t
z=t
l=0
m:f= *_i32(a,uint32(l1)+16)
ar= *_i32(a,uint32(b)+44)
A=f+ar+3
as=int32(*_u8(a,uint32(b)))
if as!=1{goto n
}
D=A
o:n=D<<4
au= *(*int32)(unsafe.Add(a,_consts[84]))
o= *(*int32)(unsafe.Add(a,_consts[85]))
if uint32(au-o)<uint32(n){goto p
}
*(*int32)(unsafe.Add(a,_consts[85]))=o+n
c=o
E=l
q: *_i32(a,uint32(c)+28)=f
*_i32(a,uint32(c)+24)=E
*_i32(a,uint32(c)+16)=z
*_i32(a,uint32(c)+12)=b
ax= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(c)+32)=ax
p=l1+28
d:m.G0=d+16
return p
g:base.Wasm_trap_unreachable()
for{}
h:q=0
Fn13876(m,q,8850268,q)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l1)+8)
h=l0+L
N=int32(*_u8(a,uint32(h)+9))
if N==0{goto e
}
r= *_i32(a,uint32(h))
O= *_i32(a,uint32(r))
s=O-1
*_i32(a,uint32(r))=s
if s!=0{goto e
}
P= *_i32(a,uint32(h))
Fn13802(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e:R= *_i32(a,uint32(l0))
p=R
goto d
a:return 0
i:W= *(*int32)(unsafe.Add(a,_consts[24]))
if W==0{goto r
}
s:aa= *_i32(a,uint32(l1)+8)
i=l0+aa
ab=int32(*_u8(a,uint32(i)+9))
if ab==0{goto f
}
u= *_i32(a,uint32(i))
ac= *_i32(a,uint32(u))
v=ac-1
*_i32(a,uint32(u))=v
if v!=0{goto f
}
ad= *_i32(a,uint32(i))
Fn13802(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f:af= *_i32(a,uint32(l0))
p=af
goto d
r:X= *_i32(a,uint32(e)+16)
Y= *_i32(a,uint32(g))
Fn12076(m,X,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto s
j:ah= *(*int32)(unsafe.Add(a,_consts[86]))
ai= *_i32(a,uint32(ah+j))
w=ai
goto k
l:aq= *_i32(a,uint32(d)+12)
z=aq
l=776
goto m
n:at= *_i32(a,uint32(b)+60)
B= *_i32(a,uint32(b)+20)
if uint32(B)<uint32(f){goto t
}
C=f
u:D=at+A-C
goto o
t:C=B
goto u
p:av=Fn12045(m,n)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c=av
E=l|262144
goto q
}
func Fn12774(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,P,Q,R,S,b,T,U,V,W,u,X,Y,o,v,w int32
var Z,aa,ab,ac,c,ad,ae,af,ag,ah,ai,aj,ak,al,x,am int32
var p,an,ao,y,ap,d,aq,ar,z,A,h,as,B,at,q,r int32
var C,D,E,i,F,j,G,au,av,aw,ax,H,I,ay,az,g int32
var f,k,aA,J,aB,aC,K,L,N,s,aD,t,aE,aF,e,O int32
var aG,l,aH int32
n=0
P=m.G0
Q=m.G4
if P-Q<65536{goto g
}
R=m.G0
m.G0=R-32
*_i32(a,uint32(l0))=l1
S= *_i32(a,uint32(l1)+4)
b=Fn12035(m,0,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if b==0{goto h
}
V= *_i32(a,uint32(l0)+40)
W= *_i32(a,uint32(l1)+12)
u=V+W
X= *_i32(a,uint32(u))
if b==X{goto i
}
o= *_i32(a,uint32(l1)+8)
v= *_i32(a,uint32(o))
w= *_i32(a,uint32(b)+300)
if w!=0{goto j
}
ab=Fn13580(m,b,v,o+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c=ab
k:if c==0{goto l
}
ah=int32(*_u8(a,uint32(c)+6))
if ah&12!=0{goto f
}
ai= *_i32(a,uint32(c)+12)
aj=int32(*_u8(a,uint32(ai)+16))
if aj&2!=0{goto f
}
ak= *_i32(a,uint32(l0)+40)
al= *_i32(a,uint32(l1)+12)
x=ak+al
*_i32(a,uint32(x)+4)=c
*_i32(a,uint32(x))=b
f:am=int32(*_u8(a,uint32(c)))
if am!=2{d=c
goto c
}
p= *_i32(a,uint32(c)+36)
if p&1!=0{goto m
}
y=p
n:if y!=0{d=c
goto c
}
Fn12102(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d=c
c:aq=int32(*_u8(a,uint32(d)+4))
if aq&16==0{goto o
}
ax= *_i32(a,uint32(l1)+4)
H=1
if uint32(H)<uint32(ax&15-H){g=b
f=n
goto b
}
I= *_i32(a,uint32(l0)+16)
ay=int32(*_u8(a,uint32(l0)+24))
if ay!=8{g=I
f=n
goto b
}
az= *_i32(a,uint32(I)+16)
g=az
f=n
b:k= *_i32(a,uint32(l1)+16)
aA= *_i32(a,uint32(d)+44)
J=k+aA+3
aB=int32(*_u8(a,uint32(d)))
if aB!=1{goto p
}
N=J
q:s=N<<4
aD= *(*int32)(unsafe.Add(a,_consts[84]))
t= *(*int32)(unsafe.Add(a,_consts[85]))
if uint32(aD-t)<uint32(s){goto r
}
*(*int32)(unsafe.Add(a,_consts[85]))=t+s
e=t
O=f
s: *_i32(a,uint32(e)+28)=k
*_i32(a,uint32(e)+24)=O
*_i32(a,uint32(e)+16)=g
*_i32(a,uint32(e)+12)=d
aG= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(e)+32)=aG
l=l1+28
d:aH=m.G0
m.G0=aH+32
return l
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:U= *_i32(a,uint32(l0))
l=U
goto d
i:Y= *_i32(a,uint32(u+4))
d=Y
goto c
j:Z=m.T0[w].(func(*base.Module,int32,int32)int32)(m,b,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=Z
goto k
l:ad= *(*int32)(unsafe.Add(a,_consts[24]))
if ad==0{goto t
}
u:ag= *_i32(a,uint32(l0))
l=ag
goto d
t:ae= *_i32(a,uint32(o))
Fn12076(m,b,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto u
m:an= *(*int32)(unsafe.Add(a,_consts[86]))
ao= *_i32(a,uint32(an+p))
y=ao
goto n
o:ar=int32(*_u8(a,uint32(l0)+24))
if ar!=8{goto v
}
z=776
A= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(A)+16)
if b==h{goto w
}
as=int32(*_u8(a,uint32(b)+16))
if as&1!=0{goto x
}
E=h
y:i= *_i32(a,uint32(E)+8)
F=base.B2i32(i==b)
if i==b{j=F
goto e
}
if i!=0{E=i
goto y
}
j=F
e:G=j
z:if G!=0{au= *_i32(a,uint32(l0)+16)
g=au
f=z
goto b
}
v:Fn12077(m,d)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l0))
l=aw
goto d
w:g=A
f=z
goto b
x:B= *_i32(a,uint32(h)+312)
if B==0{goto A
}
at= *_i32(a,uint32(h)+328)
q=at
r=B-1
B:C= *_i32(a,uint32(q))
D=base.B2i32(C==b)
if C==b{j=D
goto e
}
if r!=0{q=q+4
r=r-1
goto B
}
j=D
goto e
A:G=0
goto z
p:aC= *_i32(a,uint32(d)+60)
K= *_i32(a,uint32(d)+20)
if uint32(K)<uint32(k){goto C
}
L=k
D:N=aC+J-L
goto q
C:L=K
goto D
r:aE=Fn12045(m,s)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
e=aE
O=f|262144
goto s
}
func Fn12836(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,b,y,z,A,g,B,C,D,E,h,F,G,i int32
var d,j,H,k,I,l,J,K,n,e,L,N,O,c,o,P int32
var p,q,Q,R,S,r,T,U,V,W,X,f,Y,s,t,u int32
var Z int32
var aa int64
_,_,_,_=D,O,Q,U
v=m.G0
w=m.G4
if v-w<65536{goto e
}
x=m.G0
m.G0=x-32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+4)
*(*int32)(unsafe.Add(a,_consts[29]))=b
y= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(l0)+4)=y
z= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(l1)+12)
g=l0+A
*_i32(a,uint32(g)+8)=1
B= *_i32(a,uint32(z)+56)
m.T0[B].(func(*base.Module,int32,int32))(m,b,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=27830836
E= *(*int32)(unsafe.Add(a,_consts[87]))
h=E-1
*(*int32)(unsafe.Add(a,_consts[87]))=h
if h==0{goto f
}
g:F=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if F==1{goto h
}
i: *(*int32)(unsafe.Add(a,_consts[29]))=l0
i= *_i32(a,uint32(b)+28)
if i!=0{goto j
}
k:e= *_i32(a,uint32(b)+24)
if e&134479872!=0{goto l
}
*(*int32)(unsafe.Add(a,_consts[85]))=b
b:X= *(*int32)(unsafe.Add(a,_consts[24]))
if X!=0{goto m
}
t=l1+28
n:u=t
o:Z=m.G0
m.G0=Z+32
return u
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f: *(*int32)(unsafe.Add(a,_consts[87]))=65536
m.Gophper.Yield(m)
a=m.M
goto g
h:Fn12099(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto i
j:d=b+48
j=i
p:H=int32(*_u8(a,uint32(d+9)))
if H==0{goto c
}
k= *_i32(a,uint32(d))
I= *_i32(a,uint32(k))
l=I-1
*_i32(a,uint32(k))=l
if l!=0{goto c
}
J= *_i32(a,uint32(d))
Fn13802(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c:n=j-1
if n!=0{d=d+16
j=n
goto p
}
goto k
l:if e&134217728!=0{goto q
}
r:if e&262144!=0{goto s
}
*(*int32)(unsafe.Add(a,_consts[85]))=b
goto b
q:L= *_i32(a,uint32(b)+44)
Fn12107(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto r
s:O=28089384
c= *(*int32)(unsafe.Add(a,_consts[88]))
o= *_i32(a,uint32(c)+8)
*(*int32)(unsafe.Add(a,_consts[88]))=o
aa= *_i64(a,uint32(o))
*(*int64)(unsafe.Add(a,_consts[85]))=aa
P= *_i32(a,uint32(c)+4)
p=P-c
if p==16384{goto t
}
r= *(*int32)(unsafe.Add(a,_consts[89]))
if 31<uint32(r){goto d
}
T= *(*int32)(unsafe.Add(a,_consts[90]))
if p!=T{goto d
}
U=28090640
V= *(*int32)(unsafe.Add(a,_consts[91]))
*_i32(a,uint32(c)+8)=V
*(*int32)(unsafe.Add(a,_consts[89]))=r+1
*(*int32)(unsafe.Add(a,_consts[91]))=c
goto b
t:q= *(*int32)(unsafe.Add(a,_consts[92]))
if uint32(q)<=31{goto u
}
Fn11415(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
u:Q=28090648
R= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(c)+8)=R
*(*int32)(unsafe.Add(a,_consts[92]))=q+1
*(*int32)(unsafe.Add(a,_consts[93]))=c
goto b
d:Fn11415(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
m:f= *_i32(a,uint32(l0))
Y=int32(*_u8(a,uint32(f)+24))
if Y==149{t=f
goto n
}
*(*int32)(unsafe.Add(a,_consts[30]))=f
s=28089832
*_i32(a,uint32(l0))=s
u=s
goto o
}
func Fn13254(m*base.Module)int32{b:=m.M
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
*(*int64)(unsafe.Add(b,uint32(a)+28))=8
return a
}
func Fn13270(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bW,b,bX,bY,au,bZ,S,b0,b1,b2,av,b3,v,aw,ax,b4 int32
var b5,b6,ay,az,b7,b8,b9,aA,ca,cb,cc,aB,aC,cd,k,aD int32
var ce,cf,cg,ch,ci,aE,aF,cj,aG,aH,ck,cl,T,cm,cn,aI int32
var co,aJ,aK,cp,aL,cq,aM,U,V,aN,aO,cr,aP,J,aQ,cs int32
var aR,aS,aT,aU,d,ct,cu,cv,cw,aV,cx,aW,aX,cy,w,x int32
var cz,aY,K,aZ,a0,cA,cB,a1,cC,cD,cE,a2,cF,cG,L,a3 int32
var W,cH,cI,a4,cJ,cK,cL,X,Y,a5,cM,c,e,y,cN,a6 int32
var l,Z,a7,n,i,a8,cO,cP,a9,cQ,cR,cS,ba,cT,aa,ab int32
var bb,bc,bd,z,ac,be,bf,cU,cV,ad,bg,bh,bi,bj,ae,o int32
var A,cW,af,bk,bl,B,cX,ag,bm,bn,ah,bo,ai,bp,j,C int32
var bq,D,f,p,br,cY,cZ,bs,c0,c1,c2,bt,c3,g,N,E int32
var aj,bu,bv,ak,c4,bw,F,c5,c6,c7,O,q,c8,bx,c9,da int32
var by,db,bz,h,al,dc,am,bA,bB,an,P,G,r,dd,ao,bC int32
var bD,H,de,ap,bE,bF,aq,bG,bH,Q,s,bI,bJ,bK,ar,bL int32
var as,bM,I,R,df,bN,t,at,bO,bP,dg,dh,di,bQ,u,dj int32
var bR,dk,dl,bS,dm,bT int32
var dn,bU,do,bV int64
_=b0
bW=m.G0
b=bW-48
m.G0=b
if l1==0{goto a
}
bX=int32(*_u8(a,uint32(l0)+8))
if bX&8!=0{goto s
}
if l2!=0{goto t
}
cb= *_i32(a,uint32(l0)+28)
if uint32(l1)<=uint32(cb){goto a
}
cc= *_i32(a,uint32(l0)+12)
aB= *_i32(a,uint32(l0)+16)
if uint32(l1)<9{k=8
goto f
}
if 33554433<=uint32(l1){goto u
}
k=int32(2)<<(uint(base.I32_clz(l1-1)^31)%32)
f:aD=k*40
ce=int32(*_u8(a,uint32(l0)+4))
if ce&128!=0{goto v
}
ch=Fn11462(m,aD)
a=m.M
ci=m.ExcPending
if ci!=0{goto b
}
aE=ch
w: *_i32(a,uint32(l0)+28)=k
aF=aE+k<<3
*_i32(a,uint32(l0)+16)=aF
*_i32(a,uint32(l0)+12)=0-k<<1
cj= *_i32(a,uint32(l0)+20)
aG=cj<<5
if aG!=0{goto x
}
y:aH=aB+cc<<2
ck=int32(*_u8(a,uint32(l0)+4))
if ck&128!=0{goto z
}
Fn11415(m,aH)
a=m.M
cl=m.ExcPending
if cl!=0{goto b
}
A:T=0
cm= *_i32(a,uint32(l0)+24)
if cm==T{goto B
}
cx= *_i32(a,uint32(l0)+12)
aW=cx<<2
aX=0-aW
if aX!=0{goto C
}
D:w= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(l0)+20)
cz= *_i32(a,uint32(l0)+24)
if x==cz{goto E
}
cG=int32(*_u8(a,uint32(w)+8))
if cG==0{goto F
}
L=0
a3=T
G:W=L+w
cH= *_i32(a,uint32(l0)+12)
cI= *_i32(a,uint32(W+16))
a4=(cH|cI)<<2
cJ= *_i32(a,uint32(l0)+16)
cK= *_i32(a,uint32(a4+cJ))
*_i32(a,uint32(W+12))=cK
cL= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cL+a4))=L
X=a3+1
Y= *_i32(a,uint32(l0)+20)
if uint32(Y)<=uint32(X){goto H
}
a5=L+32
cM=int32(*_u8(a,uint32(W+40)))
if cM!=0{L=a5
a3=X
goto G
}
c=Y
e=X
y=a5+w
I:cN=int32(*_u8(a,uint32(l0)+10))
if cN==0{goto J
}
bd= *(*int32)(unsafe.Add(a,_consts[94]))
if bd==0{ai=c
goto g
}
z= *(*int32)(unsafe.Add(a,_consts[95]))
ac=12
be=bd*ac
bf=be-ac
cU=base.I32_div_u_s(bf,ac)
if cU&1==0{goto K
}
bj=z
ae=c
L:if uint32(bf)<12{ai=ae
goto g
}
o=bj
A=ae
M:cW= *_i32(a,uint32(o))
if l0==cW{goto N
}
B=A
O:cX= *_i32(a,uint32(o+12))
if l0==cX{goto P
}
ah=B
Q:bo=o+24
if bo!=z+be{o=bo
A=ah
goto M
}
ai=ah
g:bp=e+1
if uint32(c)<=uint32(bp){I=e
goto c
}
j=y
C=bp
bq=c
D=ai
f=e
p=y
R:br= *_i32(a,uint32(p)+40)
if br!=0{goto S
}
bK=j
ar=bq
bL=D
as=f
T:bM=C+1
if uint32(bM)<uint32(ar){j=bK
C=bM
bq=ar
D=bL
f=as
p=p+32
goto R
}
I=as
c: *_i32(a,uint32(l0)+20)=I
R=I
U:df=int32(*_u8(a,uint32(l0)+10))
if df==0{goto a
}
bN= *(*int32)(unsafe.Add(a,_consts[94]))
if bN==0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[95]))
at=12
bO=bN*at
bP=bO-at
dg=base.I32_div_u_s(bP,at)
if dg&1==0{goto V
}
bQ=t
W:if uint32(bP)<12{goto a
}
u=bQ
X:dj= *_i32(a,uint32(u))
if dj!=l0{goto h
}
bR=u+4
dk= *_i32(a,uint32(bR))
if dk!=x{goto h
}
*_i32(a,uint32(bR))=R
h:dl= *_i32(a,uint32(u+12))
if dl!=l0{goto i
}
bS=u+16
dm= *_i32(a,uint32(bS))
if dm!=x{goto i
}
*_i32(a,uint32(bS))=R
i:bT=u+24
if bT!=t+bO{u=bT
goto X
}
a:m.G0=b+48
return
s:bY= *_i32(a,uint32(l0)+28)
if uint32(bY)<uint32(l1){goto Y
}
Z:b0=Fn13262(m,l0,l2,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
goto a
Y:if uint32(l1)<9{S=8
goto j
}
if 33554433<=uint32(l1){goto aa
}
S=int32(2)<<(uint(base.I32_clz(l1-1)^31)%32)
j: *_i32(a,uint32(l0)+28)=S
goto Z
aa: *_i64(a,uint32(b)+36)=137438953504
*_i32(a,uint32(b)+32)=l1
au=0
Fn11410(m,au,9514060,b+32)
a=m.M
bZ=m.ExcPending
if bZ==0{S=au
goto j
}
b:return
t:b2= *_i32(a,uint32(l0)+28)
if uint32(l1)<=uint32(b2){goto a
}
if uint32(l1)<9{v=8
goto k
}
if 33554433<=uint32(l1){goto ab
}
v=int32(2)<<(uint(base.I32_clz(l1-1)^31)%32)
k:aw= *_i32(a,uint32(l0)+12)
ax= *_i32(a,uint32(l0)+16)
b4=int32(*_u8(a,uint32(l0)+4))
if b4&128!=0{goto ac
}
ay=aw<<2
az=4
b7= *_i32(a,uint32(l0)+20)
b8=Fn11464(m,ax+ay,v<<(uint(az)%32)|8,b7<<(uint(az)%32)-ay)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
aA=b8
ad: *_i32(a,uint32(l0)+28)=v
ca= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+16)=aA-ca<<2
goto a
ab: *_i64(a,uint32(b)+4)=137438953504
*_i32(a,uint32(b))=l1
av=0
Fn11410(m,av,9514060,b)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
v=av
goto k
ac:b5=Fn11469(m,ax+aw<<2,v<<4|8)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
aA=b5
goto ad
u: *_i64(a,uint32(b)+20)=137438953504
*_i32(a,uint32(b)+16)=l1
aC=0
Fn11410(m,aC,9514060,b+16)
a=m.M
cd=m.ExcPending
if cd!=0{goto b
}
k=aC
goto f
v:cf=Fn11413(m,aD)
a=m.M
cg=m.ExcPending
if cg!=0{goto b
}
aE=cf
goto w
x:base.MemoryCopy(m,aF,aB,aG)
goto y
z:Fn38023(m,aH)
a=m.M
goto A
B:cn=int32(*_u8(a,uint32(l0)+8))
if cn&8!=0{goto a
}
aI=0
*_i32(a,uint32(l0)+20)=aI
co= *_i32(a,uint32(l0)+12)
aJ=co<<2
aK=aI-aJ
if aK!=0{goto ae
}
af:aL=0
*_i32(a,uint32(l0)+32)=aL
cq=int32(*_u8(a,uint32(l0)+10))
if cq==aL{goto a
}
aM= *(*int32)(unsafe.Add(a,_consts[94]))
if aM==0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[95]))
V=12
aN=aM*V
aO=aN-V
cr=base.I32_div_u_s(aO,V)
aP=(cr+1)&3
if aP!=0{goto ag
}
aU=U
ah:if uint32(aO)<36{goto a
}
d=aU
ai:ct= *_i32(a,uint32(d))
if l0==ct{goto aj
}
ak:cu= *_i32(a,uint32(d+12))
if l0==cu{goto al
}
am:cv= *_i32(a,uint32(d+24))
if l0==cv{goto an
}
ao:cw= *_i32(a,uint32(d+36))
if l0==cw{goto ap
}
aq:aV=d+48
if aV!=aN+U{d=aV
goto ai
}
goto a
ae:cp= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,cp+aJ,int32(255),aK)
goto af
ag:J=U
aQ=aP*12
ar:cs= *_i32(a,uint32(J))
if l0==cs{goto as
}
at:aR=12
aS=J+aR
aT=aQ-aR
if aT!=0{J=aS
aQ=aT
goto ar
}
aU=aS
goto ah
as: *_i32(a,uint32(J+4))=0
goto at
aj: *_i32(a,uint32(d+4))=0
goto ak
al: *_i32(a,uint32(d+16))=0
goto am
an: *_i32(a,uint32(d+28))=0
goto ao
ap: *_i32(a,uint32(d+40))=0
goto aq
C:cy= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,cy+aW,int32(255),aX)
goto D
E:aY=0
K=aY
aZ=aY
au:a0=K+w
cA= *_i32(a,uint32(l0)+12)
cB= *_i32(a,uint32(a0+16))
a1=(cA|cB)<<2
cC= *_i32(a,uint32(l0)+16)
cD= *_i32(a,uint32(a1+cC))
*_i32(a,uint32(a0+12))=cD
cE= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cE+a1))=K
a2=aZ+1
cF= *_i32(a,uint32(l0)+20)
if uint32(a2)<uint32(cF){K=K+32
aZ=a2
goto au
}
goto a
H:R=Y
goto U
F:c=x
e=T
y=w
goto I
J:a6=e+1
if uint32(c)<=uint32(a6){I=e
goto c
}
l=y+32
Z=a6
a7=c
n=e
i=y
av:a8= *_i32(a,uint32(l+8))
if a8!=0{goto aw
}
aa=a7
ab=n
bb=i
ax:bc=Z+1
if uint32(bc)<uint32(aa){l=l+32
Z=bc
a7=aa
n=ab
i=bb
goto av
}
I=ab
goto c
aw:dn= *_i64(a,uint32(l))
*_i32(a,uint32(i)+8)=a8
*_i64(a,uint32(i))=dn
bU= *_i64(a,uint32(l+16))
*_i64(a,uint32(i)+16)=bU
cO= *_i32(a,uint32(l+24))
*_i32(a,uint32(i)+24)=cO
cP= *_i32(a,uint32(l0)+12)
a9=(cP|base.I32_wrap_i64(bU))<<2
cQ= *_i32(a,uint32(l0)+16)
cR= *_i32(a,uint32(a9+cQ))
*_i32(a,uint32(i)+12)=cR
cS= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cS+a9))=n<<5
ba= *_i32(a,uint32(l0)+32)
if uint32(ba)<=uint32(n){goto l
}
if uint32(Z)<uint32(ba){goto l
}
*_i32(a,uint32(l0)+32)=n
l:cT= *_i32(a,uint32(l0)+20)
aa=cT
ab=n+1
bb=i+32
goto ax
K:cV= *_i32(a,uint32(z))
if l0==cV{goto ay
}
bi=c
az:bj=z+12
ae=bi
goto L
ay:ad= *_i32(a,uint32(z)+4)
if uint32(ad)<uint32(c){goto aA
}
bg=c
aB:if uint32(e)<uint32(ad){goto aC
}
bh=c
aD:bi=bh
goto az
aA:bg=ad
goto aB
aC:bh=bg
goto aD
N:af= *_i32(a,uint32(o+4))
if uint32(af)<uint32(A){goto aE
}
bk=A
aF:if uint32(e)<uint32(af){goto aG
}
bl=A
aH:B=bl
goto O
aE:bk=af
goto aF
aG:bl=bk
goto aH
P:ag= *_i32(a,uint32(o+16))
if uint32(ag)<uint32(B){goto aI
}
bm=B
aJ:if uint32(e)<uint32(ag){goto aK
}
bn=B
aL:ah=bn
goto Q
aI:bm=ag
goto aJ
aK:bn=bm
goto aL
S:do= *_i64(a,uint32(p)+32)
*_i32(a,uint32(j)+8)=br
*_i64(a,uint32(j))=do
bV= *_i64(a,uint32(p)+48)
*_i64(a,uint32(j)+16)=bV
cY= *_i32(a,uint32(p)+56)
*_i32(a,uint32(j)+24)=cY
cZ= *_i32(a,uint32(l0)+12)
bs=(cZ|base.I32_wrap_i64(bV))<<2
c0= *_i32(a,uint32(l0)+16)
c1= *_i32(a,uint32(bs+c0))
*_i32(a,uint32(j)+12)=c1
c2= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c2+bs))=f<<5
bt= *_i32(a,uint32(l0)+32)
if uint32(bt)<=uint32(f){goto m
}
if uint32(C)<uint32(bt){goto m
}
*_i32(a,uint32(l0)+32)=f
m:if uint32(C)<uint32(D){goto aM
}
g= *(*int32)(unsafe.Add(a,_consts[95]))
N=12
E=g+N
aj= *(*int32)(unsafe.Add(a,_consts[94]))
bu=aj*N
bv=g+bu
ak=bu-N
c4=base.I32_div_u_s(ak,N)
bw=c4&1
F=D
aN:c5=int32(*_u8(a,uint32(l0)+10))
if c5==0{goto n
}
if aj==0{goto aO
}
if bw!=0{O=g
goto d
}
c6= *_i32(a,uint32(g))
if c6!=l0{O=E
goto d
}
c7= *_i32(a,uint32(g)+4)
if c7!=F{O=E
goto d
}
*_i32(a,uint32(g)+4)=f
O=E
d:if uint32(ak)<12{goto n
}
q=O
aP:c8= *_i32(a,uint32(q))
if c8!=l0{goto o
}
bx=q+4
c9= *_i32(a,uint32(bx))
if c9!=F{goto o
}
*_i32(a,uint32(bx))=f
o:da= *_i32(a,uint32(q+12))
if da!=l0{goto p
}
by=q+16
db= *_i32(a,uint32(by))
if db!=F{goto p
}
*_i32(a,uint32(by))=f
p:bz=q+24
if bz!=bv{q=bz
goto aP
}
n:h= *_i32(a,uint32(l0)+20)
if aj==0{goto aQ
}
al=F+1
if bw!=0{an=g
P=h
goto q
}
dc= *_i32(a,uint32(g))
if dc!=l0{an=E
P=h
goto q
}
am= *_i32(a,uint32(g)+4)
if uint32(am)<uint32(h){goto aR
}
bA=h
aS:if uint32(am)<uint32(al){goto aT
}
bB=bA
aU:an=E
P=bB
q:if uint32(ak)<12{Q=h
s=P
goto e
}
G=P
r=an
aV:dd= *_i32(a,uint32(r))
if l0==dd{goto aW
}
H=G
aX:de= *_i32(a,uint32(r+12))
if l0==de{goto aY
}
aq=H
aZ:bG=r+24
if bG!=bv{G=aq
r=bG
goto aV
}
Q=h
s=aq
e:if uint32(s)<=uint32(C){F=s
goto aN
}
bI=Q
bJ=s
a0:bK=j+32
ar=bI
bL=bJ
as=f+1
goto T
aM:c3= *_i32(a,uint32(l0)+20)
bI=c3
bJ=D
goto a0
aO:bH= *_i32(a,uint32(l0)+20)
Q=bH
s=bH
goto e
aQ:Q=h
s=h
goto e
aR:bA=am
goto aS
aT:bB=h
goto aU
aW:ao= *_i32(a,uint32(r+4))
if uint32(ao)<uint32(G){goto a1
}
bC=G
a2:if uint32(ao)<uint32(al){goto a3
}
bD=bC
a4:H=bD
goto aX
a1:bC=ao
goto a2
a3:bD=G
goto a4
aY:ap= *_i32(a,uint32(r+16))
if uint32(ap)<uint32(H){goto a5
}
bE=H
a6:if uint32(ap)<uint32(al){goto a7
}
bF=bE
a8:aq=bF
goto aZ
a5:bE=ap
goto a6
a7:bF=H
goto a8
V:dh= *_i32(a,uint32(t))
if dh!=l0{goto r
}
di= *_i32(a,uint32(t)+4)
if di!=x{goto r
}
*_i32(a,uint32(t)+4)=R
r:bQ=t+12
goto W
}
func Fn13793(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,u,v,d,w,x,y,z,l,S,n,i,T,e,U,b int32
var f,A,o,V,j,c,B,p,q,r,W,s,C,g,h,D int32
var E,F,k,G,H,I,t,J,K,X,Y int32
var L,Z,aa,N,O,P,ab,Q int64
_=U
R= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(l1)+16)
v=R-u
if v!=0{e=v
goto a
}
d=u<<2+16
d:w= *_i32(a,uint32(l0+d))
x= *_i32(a,uint32(l1+d))
if w!=x{goto e
}
z=4
if 24<d+z{d=d-z
goto d
}
l= *(*int32)(unsafe.Add(a,_consts[96]))
if l!=0{goto f
}
n=Fn38022(m,24)
a=m.M
if n==0{goto g
}
*_i64(a,uint32(n)+4)=4294967296
i=n
h: *_i32(a,uint32(i)+20)=0
*_i64(a,uint32(i)+12)=4294967296
return i
a:U=base.B2i32(e<0)
if e<0{goto i
}
b=l0
j:f= *_i32(a,uint32(b)+4)
if 7<f{goto b
}
A=f<<2
o= *_i32(a,uint32(A)+uint32(_consts[96]))
if o==0{goto b
}
V= *_i32(a,uint32(o))
*_i32(a,uint32(A)+uint32(_consts[96]))=V
c=o
k:B=0
*_i32(a,uint32(c)+16)=B
*_i32(a,uint32(c)+12)=int32(uint32(e)>>31)
if e<0{goto l
}
p=l1
m:q=20
r=p+q
W= *_i32(a,uint32(p)+16)
s=c+q
C= *_i32(a,uint32(b)+16)
g=B
L=0
n:Z=int64(*_u32(a,uint32(g+b+20)))
aa=int64(*_u32(a,uint32(g+r)))
N=Z-(L+aa)
*_u32(a,uint32(s+g))=uint32(N)
O=int64(uint64(N)>>32)&1
h=g+4
if uint32(r+h)<uint32(r+W<<2){g=h
L=O
goto n
}
D=b+q+C<<2
E=h+b
if uint32(D)<=uint32(E+20){goto o
}
F=s+h
k=0
P=O
p:G=k+E
ab=int64(*_u32(a,uint32(G+20)))
Q=ab-P
*_u32(a,uint32(F+k))=uint32(Q)
H=k+4
if uint32(G+24)<uint32(D){k=H
P=int64(uint64(Q)>>32)&1
goto p
}
I=F+H
q:t=I-4
J=C+1
r:K=J-1
X= *_i32(a,uint32(t))
if X==0{t=t-4
J=K
goto r
}
*_i32(a,uint32(c)+16)=K
return c
e:if uint32(w)<uint32(x){goto s
}
y=1
t:e=y
goto a
s:y= -1
goto t
g:Fn13872(m,1,8402509,0)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
f:S= *_i32(a,uint32(l))
*(*int32)(unsafe.Add(a,_consts[96]))=S
i=l
goto h
c:return 0
u:Fn13872(m,1,8402509,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
b:j=Fn38022(m,int32(int64(int32(4)<<(uint(f)%32))+int64(int32(20))))
a=m.M
if j==0{goto u
}
*_i32(a,uint32(j)+4)=f
*_i32(a,uint32(j)+8)=int32(1)<<(uint(f)%32)
c=j
goto k
i:b=l1
goto j
l:p=l0
goto m
o:I=s+h
goto q
}
func Fn13920(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var af,b,E,F,o,p,q,ag,G,H,I,r,c,s,d,t int32
var ah,ai,u,J,K,L,j,k,aj,ak,al,N,v,O,w,P int32
var x,Q,y,am,f,an,ao,e,ap,R,aq,z,ar,g,as,at int32
var au,l,S,av,T,aw,ax,ay,A,h,az,aA,aB,aC,U,aD int32
var V,aE,n,aF,aG,aH,aI,W,aJ,X,aK,aL,aM,aN,aO,Y int32
var aP,Z,aQ,B,aR,i,aS,aT,aU,C,aa,aV,D,aW,aX int32
var ab,ac,ad,ae,aY,aZ,a0 int64
_,_,_,_,_=an,at,aB,aH,aT
af=m.G0
b=af-32
m.G0=b
ab=0
*_i64(a,uint32(b)+24)=ab
*_i64(a,uint32(b)+16)=ab
if l2==0{goto d
}
E=b+12
if E!=0{goto i
}
F=l2+24
j:o= *_i32(a,uint32(l2))
*_i32(a,uint32(F))=o
if o!=0{goto k
}
p=0
l:if p==0{goto d
}
q=p
m:ag= *_i32(a,uint32(q)+4)
if 6<=uint32(ag){goto n
}
o:N=b+12
if N!=0{goto p
}
v=l2+24
q:O= *_i32(a,uint32(v))
if O==0{goto r
}
w= *_i32(a,uint32(O))
*_i32(a,uint32(v))=w
if w!=0{goto s
}
P=0
t:x=P
u:if x!=0{q=x
goto m
}
d:Q=16
y=b+Q
am=m.G0
f=am-Q
m.G0=f
if y!=0{goto v
}
w:m.G0=f+16
aY= *_i64(a,uint32(b)+16)
e=Fn170(m,8604031,14,aY,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
R= *_i32(a,uint32(l0))
if R==0{goto x
}
aq= *_i32(a,uint32(R)+16)
z=aq+6
ar= *_i32(a,uint32(l0)+4)
if uint32(z)<uint32(ar){l=z
goto e
}
g=z
y:if l1!=0{goto z
}
at=Fn13743(m,l0,g,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
l=g
e:S= *_i32(a,uint32(l0))
av= *_i32(a,uint32(S)+16)
T=S+av
aw= *(*int32)(unsafe.Add(a,_consts[97]))
*_i32(a,uint32(T)+20)=aw
ax=int32(*(*uint16)(unsafe.Add(a,_consts[98])))
*_u16(a,uint32(T)+24)=uint16(ax)
ay= *_i32(a,uint32(l0))
*_i32(a,uint32(ay)+16)=l
A= *_i32(a,uint32(e)+16)
h=A+l
az= *_i32(a,uint32(l0)+4)
if uint32(h)<uint32(az){goto f
}
if l1!=0{goto A
}
aB=Fn13743(m,l0,h,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
f:if A!=0{goto B
}
C:aE= *_i32(a,uint32(l0))
*_i32(a,uint32(aE)+16)=h
n=h+6
aF= *_i32(a,uint32(l0)+4)
if uint32(n)<uint32(aF){goto g
}
if l1!=0{goto D
}
aH=Fn13743(m,l0,n,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
g:W= *_i32(a,uint32(l0))
aJ= *_i32(a,uint32(W)+16)
X=W+aJ
aK= *(*int32)(unsafe.Add(a,_consts[99]))
*_i32(a,uint32(X)+20)=aK
aL=int32(*(*uint16)(unsafe.Add(a,_consts[100])))
*_u16(a,uint32(X)+24)=uint16(aL)
aM= *_i32(a,uint32(l0))
*_i32(a,uint32(aM)+16)=n
aN=int32(*_u8(a,uint32(e)+4))
if aN&64!=0{goto b
}
aO= *_i32(a,uint32(e))
Y=aO-1
*_i32(a,uint32(e))=Y
if Y!=0{goto b
}
Fn11415(m,e)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
b:Z= *_i32(a,uint32(l0))
if Z==0{goto E
}
aQ= *_i32(a,uint32(Z)+16)
B=aQ+19
aR= *_i32(a,uint32(l0)+4)
if uint32(B)<uint32(aR){C=B
goto h
}
i=B
F:if l1!=0{goto G
}
aT=Fn13743(m,l0,i,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
C=i
h:aa= *_i32(a,uint32(l0))
aV= *_i32(a,uint32(aa)+16)
D=aa+aV
aZ= *(*int64)(unsafe.Add(a,_consts[101]))
*_i64(a,uint32(D)+20)=aZ
a0= *(*int64)(unsafe.Add(a,_consts[102]))
*_i64(a,uint32(D)+28)=a0
aW= *(*int32)(unsafe.Add(a,_consts[103]))
*_i32(a,uint32(D)+35)=aW
aX= *_i32(a,uint32(l0))
*_i32(a,uint32(aX)+16)=C
m.G0=b+32
return
i:F=E
goto j
k:p=o+8
goto l
n:G= *_i32(a,uint32(q))
H=9361705
I=int32(*_u8(a,uint32(G)))
if I!=0{goto H
}
L=H
I:j=L
k=0
c:aj=Fn37838(m,k)
a=m.M
ak=int32(*_u8(a,uint32(j)))
al=Fn37838(m,ak)
a=m.M
if aj-al==0{goto b
}
goto o
H:r=G+1
c=H
s=4
d=I
J:t=int32(*_u8(a,uint32(c)))
if t==0{j=c
k=d
goto c
}
if s==0{j=c
k=d
goto c
}
if d!=t{goto K
}
L:u=1
J=c+u
K=int32(*_u8(a,uint32(r)))
if K!=0{r=r+u
c=J
s=s-u
d=K
goto J
}
L=J
goto I
K:ah=Fn37838(m,d)
a=m.M
ai=Fn37838(m,t)
a=m.M
if ah!=ai{j=c
k=d
goto c
}
goto L
p:v=N
goto q
r:x=0
goto u
s:P=w+8
goto t
v: *_i64(a,uint32(f)+8)=0
an=Fn37745(m,0,1000,f+8)
a=m.M
ac= *_i64(a,uint32(f)+8)
ad=1000000000
ae=base.I64_div_u_s(ac,ad)
*_i64(a,uint32(y))=ae
ao=base.I32_div_u_s(base.I32_wrap_i64(ac-ae*ad),int32(1000))
*_i64(a,uint32(y)+8)=base.I64_extend_i32_u(ao)
goto w
a:return
x:g=6
goto y
z:Fn13744(m,l0,g)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
l=g
goto e
A:Fn13744(m,l0,h)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto f
B:U= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(U)+16)
V=20
base.MemoryCopy(m,U+aD+V,e+V,A)
goto C
D:Fn13744(m,l0,n)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto g
E:i=19
goto F
G:Fn13744(m,l0,i)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
C=i
goto h
}
func Fn13941(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,L,c,af,z,r,f,N,O,A,ag,B,ah,P,Q,ai int32
var R,C,S,T,D,aj,E,h,ak,U,i,s,al,F,j,V int32
var k,t,b,e,u,W,G,d,am,an,X,H,I,ao,ap,l int32
var v,aq,Y,n,Z,ar,w,as,aa,o,ab,x,at,ac,p,J int32
var ad,g,q,K,au,ae int32
y= *_i32(a,uint32(l0)+20)
L= *_i32(a,uint32(y)+76)
if L==0{goto j
}
k:return base.B2i32(L!=0)
j:c=Fn11473(m,l1,l2)
a=m.M
af=m.ExcPending
if af!=0{goto l
}
if c!=0{goto m
}
ae=0
n: *_i32(a,uint32(y)+80)=ae
*_i32(a,uint32(y)+76)=c
goto k
l:return 0
m:if l2!=0{goto o
}
D=c
p:aj=0
*_u8(a,uint32(D))=uint8(aj)
E=D-c
h=c+E
if E==0{goto q
}
ak=int32(*_u8(a,uint32(c)))
if ak!=47{goto r
}
U=1
i=c+U
if E==U{j=i
goto d
}
s=i
s:al=int32(*_u8(a,uint32(s)))
if al!=47{j=s
goto d
}
F=s+1
if uint32(F)<uint32(h){s=F
goto s
}
j=F
d:V=h-j
if V!=0{goto t
}
u:k=h+(i-j)
t=i
e:if uint32(t)<uint32(k){goto v
}
K=k
w:au=0
*_u8(a,uint32(K))=uint8(au)
ae=K-c
goto n
o:z=l2
r=c
f=c
x:N=int32(*_u8(a,uint32(f)))
O=z-1
if uint32(O)<2{goto a
}
if N!=37{goto a
}
A=int32(*_u8(a,uint32(f)+1))
ag=Fn37837(m,A)
a=m.M
if ag==0{goto a
}
B=int32(*_u8(a,uint32(f)+2))
ah=Fn37837(m,B)
a=m.M
if ah==0{goto a
}
P=6
Q=9
ai=int32(uint32(B)>>(uint(P)%32))*Q+(B&15|(int32(uint32(A)>>(uint(P)%32))*Q+A)<<4)
*_u8(a,uint32(r))=uint8(ai)
R=f+2
C=z-3
y:S=1
T=r+S
if C!=0{z=C
r=T
f=R+S
goto x
}
D=T
goto p
a: *_u8(a,uint32(r))=uint8(N)
R=f
C=O
goto y
q:k=h
t=c
goto e
r:k=h
t=c
goto e
t:base.MemoryCopy(m,i,j,V)
goto u
v:b=k
e=t
z:u=e
A:W=int32(*_u8(a,uint32(u)))
if W!=47{goto B
}
d=u
C:switch e^ -1+d{case 0:goto D
case 1:goto E
default:}
b:if W!=47{goto F
}
if uint32(b)<=uint32(d){p=d
goto f
}
x=d
G:at=int32(*_u8(a,uint32(x)))
if at!=47{p=x
goto f
}
ac=x+1
if ac!=b{x=ac
goto G
}
p=b
f:J=d+1
ad=b-p
if ad!=0{goto H
}
I:g=b+(J-p)
q=J
c:if uint32(q)<uint32(g){b=g
e=q
goto z
}
K=g
goto w
B:G=u+1
if uint32(G)<uint32(b){u=G
goto A
}
d=G
goto C
D:ar=int32(*_u8(a,uint32(e)))
if ar!=46{goto b
}
if uint32(b)<=uint32(d){o=d
goto g
}
w=d
J:as=int32(*_u8(a,uint32(w)))
if as!=47{o=w
goto g
}
aa=w+1
if aa!=b{w=aa
goto J
}
o=b
g:ab=b-o
if ab!=0{goto K
}
L:g=b+(e-o)
q=e
goto c
E:am=int32(*_u8(a,uint32(e)))
if am!=46{goto b
}
an=int32(*_u8(a,uint32(e)+1))
if an!=46{goto b
}
if uint32(e)<=uint32(c){l=e
goto h
}
X=e-1
if c!=X{goto M
}
N:ap=int32(*_u8(a,uint32(c)))
l=c+base.B2i32(ap==47)
h:if uint32(b)<=uint32(d){n=d
goto i
}
v=d
O:aq=int32(*_u8(a,uint32(v)))
if aq!=47{n=v
goto i
}
Y=v+1
if Y!=b{v=Y
goto O
}
n=b
i:Z=b-n
if Z!=0{goto P
}
Q:g=b+(l-n)
q=l
goto c
M:H=X
R:I=H-1
ao=int32(*_u8(a,uint32(I)))
if ao==47{l=H
goto h
}
if c!=I{H=I
goto R
}
goto N
P:base.MemoryCopy(m,l,n,Z)
goto Q
K:base.MemoryCopy(m,e,o,ab)
goto L
F:g=b
q=d
goto c
H:base.MemoryCopy(m,J,p,ad)
goto I
}
func Fn14199(m*base.Module,l0 int32,l1 int32){a:=m.M
var Y,Z,aa,e,z,A,B,ab,C,D,E,F,ac,f,ad,ae int32
var g,h,af,G,H,b,j,k,l,c,n,o,p,q,r,s int32
var t,u,I,J,K,L,v,d,N,O,w,ag,ah,P,Q,ai int32
var x,R,S,i,T,y,aj,U,V,ak,W,X,al,am int32
Y=m.G0
Z=m.G4
if Y-Z<65536{goto b
}
aa=m.G0
e=aa-16
m.G0=e
z= *_i32(a,uint32(l1))
if z==0{goto c
}
A=z-1
B=A*28
ab= *_i32(a,uint32(l1)+12)
C= *_i32(a,uint32(ab+A<<2))
if C!=0{goto d
}
D=B
e:E=D
f:F=int32(uint32(E)>>3)&536870908+8
ac= *(*int32)(unsafe.Add(a,_consts[104]))
f=m.T0[ac].(func(*base.Module,int32)int32)(m,F)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn14175(m,f,e+12,-1,4,0,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
g=1
h= *_i32(a,uint32(e)+12)
af= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(f+h<<2))=h<<(uint(g)%32)|base.B2i32(af==g)
G=19650218
*_i32(a,uint32(l0))=G
H=h+g
j=4
l=G
n=l0+16
p=g
b=j
k=l
c=n
o=p
g:q=30
r=1812433253
s=b+(int32(uint32(k)>>(uint(q)%32))^k)*r-3
*_i32(a,uint32(c-12))=s
t=b+(int32(uint32(s)>>(uint(q)%32))^s)*r-2
*_i32(a,uint32(c-8))=t
u=b+(int32(uint32(t)>>(uint(q)%32))^t)*r-1
*_i32(a,uint32(c-4))=u
if base.B2i32(b==624)==0{goto h
}
K=624
if uint32(H)<=uint32(K){goto i
}
L=H
j:v=1
d=0
N=L
k:O=2
w=l0+v<<(uint(O)%32)
ag= *_i32(a,uint32(f+d<<(uint(O)%32)))
ah= *_i32(a,uint32(w))
P= *_i32(a,uint32(w-4))
*_i32(a,uint32(w))=ag+d+(ah^(int32(uint32(P)>>30)^P)*1664525)
Q=v+1
if Q==624{goto l
}
x=Q
m:if d!=h{goto n
}
R=0
o:S=N-1
if S!=0{v=x
d=R
N=S
goto k
}
i=x
T= -623
p:y=l0+i<<2
aj= *_i32(a,uint32(y))
U= *_i32(a,uint32(y-4))
*_i32(a,uint32(y))=aj^(int32(uint32(U)>>30)^U)*1566083941-i
V=i+1
if V==624{goto q
}
W=V
r:X=T+1
if X!=0{i=W
T=X
goto p
}
*_i32(a,uint32(l0)+2496)=624
*_i32(a,uint32(l0))= -2147483648
al= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[al].(func(*base.Module,int32,int32))(m,f,F)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
m.G0=e+16
return
b:base.Wasm_trap_unreachable()
for{}
c:E=0
goto f
d:D=B-base.I32_clz(C)+32
goto e
a:return
h:I=(int32(uint32(u)>>30)^u)*1812433253
*_i32(a,uint32(c))=b+I
J=4
j=b+J
l=I+(o+3)
n=c+16
p=o+J
b=j
k=l
c=n
o=p
goto g
i:L=K
goto j
l:ai= *_i32(a,uint32(l0)+2492)
*_i32(a,uint32(l0))=ai
x=1
goto m
n:R=d+1
goto o
q:ak= *_i32(a,uint32(l0)+2492)
*_i32(a,uint32(l0))=ak
W=1
goto r
}
func Fn14241(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,aD,e,R,c,k,z,A,S,T,U,q,aE,l,aF,aG int32
var f,B,aH,C,D,V,aI,W,X,Y,E,F,aJ,G,Z,H int32
var I,aa,aK,r,ab,aL,J,aM,aN,aO,ac,ad,aP,aQ,aR,ae int32
var aS,af,K,s,ag,g,ah,ai,n,t,aj,ak,al,am,an,d int32
var L,aT,ao,aU,ap,o,u,aq,aV,ar,h,aW,v,N,as,O int32
var w,at,i,au,av,p,x,aw,ax,ay,az,aA,b,aX,P,aY int32
var aB,aZ,aC,a0 int32
var Q,y,a1,a2 int64
_,_=aF,aX
j=0
aD=m.G0
e=aD-16
m.G0=e
Q=0
*(*int64)(unsafe.Add(a,_consts[106]))=Q
*(*int64)(unsafe.Add(a,_consts[107]))=Q
*(*int64)(unsafe.Add(a,_consts[108]))=Q
*(*int32)(unsafe.Add(a,_consts[109]))=j
*(*int32)(unsafe.Add(a,_consts[110]))=j
*(*int32)(unsafe.Add(a,_consts[111]))=j
R=Fn37997(m,l0)
a=m.M
if R!=0{goto p
}
ar=j
q: *(*int32)(unsafe.Add(a,_consts[112]))= -1
*(*int32)(unsafe.Add(a,_consts[113]))=ar
if 0<l2{goto r
}
s:a2= *(*int64)(unsafe.Add(a,_consts[114]))
*(*int64)(unsafe.Add(a,_consts[112]))=a2
t:m.G0=e+16
return
p:c=l0
k=R
z=j
u:A=int32(*_u8(a,uint32(c)))
S=1
T=(A-S)&255
if uint32(T)<=uint32(S){goto v
}
if z==0{goto w
}
J=1
x:Fn14261(m,c,J)
a=m.M
aM=m.ExcPending
if aM!=0{goto c
}
aN=1
*(*uint8)(unsafe.Add(a,_consts[107]))=uint8(aN)
o=J
u=z
e:aq=k-o
if aq!=0{c=c+o
k=aq
z=u
goto u
}
aV= *(*int32)(unsafe.Add(a,_consts[110]))
ar=aV
goto q
v:U=1
o=U
u=base.B2i32(A&255==U)
goto e
h:o=ap
u=0
goto e
i:af=e+12
if k==0{goto y
}
K=int32(*_u8(a,uint32(c)))
s=base.I32_extend8_s(K)
if 0<=s{goto z
}
ag=s+62
if uint32(ag&255)<30{g=2
goto j
}
if s&-16== -32{g=3
goto j
}
if uint32((s+11)&255)<251{goto A
}
g=4
j:if k==1{goto B
}
ah=int32(*_u8(a,uint32(c)+1))
if ah&192!=128{goto C
}
ai=int32(base.Ui32(int32(127))>>(uint(g)%32))&K
n=ah&63|ai<<6
switch g-3{case 0:goto D
case 1:goto E
default:}
f:if 30<=uint32(ag&255){goto F
}
an=n
G: *_i32(a,uint32(af))=an
d=g
a:if d<=1{goto H
}
L=d
I:aT= *_i32(a,uint32(e)+12)
if d<=0{goto J
}
ao=aT
K:Fn14263(m,c,L,ao)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
ap=L
goto h
d:ae=1
Fn14261(m,c,ae)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
ap=ae
goto h
L:if q!=9{goto k
}
aO=int32(*(*uint8)(unsafe.Add(a,_consts[115])))
if aO&1!=0{goto k
}
ac=1
ad=8
aP= *(*int32)(unsafe.Add(a,_consts[108]))
aQ=base.I32_rem_s(aP,ad)
Fn14255(m,28158348,ad-aQ,c,ac)
a=m.M
aR=m.ExcPending
if aR!=0{goto c
}
o=ac
u=0
goto e
w:q=A&255
if q!=27{goto L
}
aE=int32(*_u8(a,uint32(c)+1))
if aE!=91{goto d
}
l=c+2
aF=9335459
aG=m.G0
f=aG-32
y=0
*_i64(a,uint32(f)+24)=y
*_i64(a,uint32(f)+16)=y
*_i64(a,uint32(f)+8)=y
*_i64(a,uint32(f))=y
B=int32(*(*uint8)(unsafe.Add(a,_consts[116])))
if B==0{goto M
}
aH=int32(*(*uint8)(unsafe.Add(a,_consts[117])))
if aH!=0{goto N
}
I=0
O:aa=I+1
aK=int32(*_u8(a,uint32(l+I)))
if aK==B{I=aa
goto O
}
r=aa-1
l:ab=r+3
if ab==0{goto d
}
aL=int32(*_u8(a,uint32(c+r+2)))
if uint32((aL-127)&255)<193{goto d
}
J=ab
goto x
M:r=0
goto l
N:C=9335460
D=B
P:V=f+int32(uint32(D)>>3)&28
aI= *_i32(a,uint32(V))
W=1
*_i32(a,uint32(V))=int32(int64(aI)|int64(W<<(uint(D)%32)))
X=int32(*_u8(a,uint32(C)))
if X!=0{C=C+W
D=X
goto P
}
Y=int32(*_u8(a,uint32(l)))
if Y==0{H=l
goto m
}
E=l
F=Y
Q:aJ= *_i32(a,uint32(f+int32(uint32(F)>>3)&28))
if int32(uint32(aJ)>>(uint(F)%32))&1==0{H=E
goto m
}
G=E+1
Z=int32(*_u8(a,uint32(G)))
if Z!=0{E=G
F=Z
goto Q
}
H=G
m:r=H-l
goto l
c:return
k:if q==9{goto i
}
if q==127{goto d
}
if 30<uint32(T){goto i
}
goto d
y:d=0
goto a
z: *_i32(a,uint32(af))=K
d=1
goto a
A:d=0
goto a
B:d= -1
goto a
C:d=0
goto a
D:if uint32(n)<32{goto R
}
if 13<uint32(ai){goto f
}
if uint32(n)<=863{goto f
}
d=0
goto a
E:if 4294967040<=uint32(n-272){goto f
}
d=0
goto a
R:d=0
goto a
F:t=2
aj=n
S:if k==t{goto T
}
ak=int32(*_u8(a,uint32(c+t)))
if ak&192!=128{goto U
}
al=ak&63|aj<<6
am=t+1
if g!=am{t=am
aj=al
goto S
}
an=al
goto G
T:d= -1
goto a
U:d=0
goto a
H:L=1
goto I
J:ao= -1
goto K
r:h=0
V:if h<l3{goto n
}
aW= *(*int32)(unsafe.Add(a,_consts[112]))
if 0<=aW{goto n
}
a1= *(*int64)(unsafe.Add(a,_consts[114]))
*(*int64)(unsafe.Add(a,_consts[112]))=a1
n:v=h+l1
N=l2-h
as=e+8
if N==0{goto W
}
O=int32(*_u8(a,uint32(v)))
w=base.I32_extend8_s(O)
if 0<=w{goto X
}
at=w+62
if uint32(at&255)<30{i=2
goto o
}
if w&-16== -32{i=3
goto o
}
if uint32((w+11)&255)<251{goto Y
}
i=4
o:if N==1{goto Z
}
au=int32(*_u8(a,uint32(v)+1))
if au&192!=128{goto aa
}
av=int32(base.Ui32(int32(127))>>(uint(i)%32))&O
p=au&63|av<<6
switch i-3{case 0:goto ab
case 1:goto ac
default:}
g:if 30<=uint32(at&255){goto ad
}
aA=p
ae: *_i32(a,uint32(as))=aA
b=i
b:aX=base.B2i32(b<=0)
if b<=0{goto af
}
P=b
ag:aY= *_i32(a,uint32(e)+8)
if b<=0{goto ah
}
aB=aY
ai:Fn14263(m,v,P,aB)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto c
}
aC=h+P
if aC<l2{h=aC
goto V
}
a0= *(*int32)(unsafe.Add(a,_consts[112]))
if 0<=a0{goto t
}
goto s
W:b=0
goto b
X: *_i32(a,uint32(as))=O
b=1
goto b
Y:b=0
goto b
Z:b= -1
goto b
aa:b=0
goto b
ab:if uint32(p)<32{goto aj
}
if 13<uint32(av){goto g
}
if uint32(p)<=863{goto g
}
b=0
goto b
ac:if 4294967040<=uint32(p-272){goto g
}
b=0
goto b
aj:b=0
goto b
ad:x=2
aw=p
ak:if N==x{goto al
}
ax=int32(*_u8(a,uint32(v+x)))
if ax&192!=128{goto am
}
ay=ax&63|aw<<6
az=x+1
if i!=az{x=az
aw=ay
goto ak
}
aA=ay
goto ae
al:b= -1
goto b
am:b=0
goto b
af:P=base.B2i32(h!=l2)
goto ag
ah:aB= -1
goto ai
}
func Fn14281(m*base.Module,l0 int32){a:=m.M
var T,s,U,d,j,V,k,t,u,l,W,f,g,X,n,v int32
var w,o,b,p,e,x,q,y,z,h,i,A,B,Y,C,Z int32
var aa,ab,D,ac,ad,ae,af,E,F,G,ag,r,ah,H,ai,I int32
var c,J,aj,K,ak,L,N,O,al,P,Q,R,am,an,ao,ap int32
var aq,S,ar,as,at,au int32
var av,aw int64
_,_,_,_=an,ap,ar,at
T= *(*int32)(unsafe.Add(a,_consts[118]))
if T!=5{goto f
}
U= *(*int32)(unsafe.Add(a,_consts[119]))
d=U
g: *(*int32)(unsafe.Add(a,_consts[120]))=5
j= *(*int32)(unsafe.Add(a,_consts[121]))
if d==0{goto h
}
k=l0+j
if k<0{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[122]))
if t<=k{goto b
}
u=2
l= *(*int32)(unsafe.Add(a,_consts[123]))
W= *(*int32)(unsafe.Add(a,_consts[124]))
f=j
g=k<<(uint(u)%32)
i:X= *_i32(a,uint32(g+W))
n= *_i32(a,uint32(X))
if d==0{goto j
}
v=int32(*_u8(a,uint32(n)))
if v==0{goto k
}
w=1
o=n+w
b=l
p=d-w
e=v
l:x=int32(*_u8(a,uint32(b)))
if e!=x{h=b
i=e
goto c
}
if x==0{h=b
i=e
goto c
}
if p==0{h=b
i=e
goto c
}
q=1
y=b+q
z=int32(*_u8(a,uint32(o)))
if z!=0{o=o+q
b=y
p=p-q
e=z
goto l
}
h=y
i=0
c:A=h
B=i
m:Y=int32(*_u8(a,uint32(A)))
C=B-Y
n:if C!=0{goto e
}
Z=Fn37990(m,n,l)
a=m.M
if Z==0{goto e
}
Fn14252(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn14253(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
D=l0+f
*(*int32)(unsafe.Add(a,_consts[121]))=D
ac= *(*int32)(unsafe.Add(a,_consts[122]))
if D<ac{goto o
}
E= *(*int32)(unsafe.Add(a,_consts[125]))
if E!=0{goto p
}
F=9844351
q:G=F
r:Fn14251(m,G,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[126]))
if r<=0{goto d
}
ah= *(*int32)(unsafe.Add(a,_consts[124]))
H= *(*int32)(unsafe.Add(a,_consts[121]))
ai= *(*int32)(unsafe.Add(a,_consts[122]))
I= *(*int32)(unsafe.Add(a,_consts[127]))
c=I
J=r
s:if ai<=H{goto t
}
aj= *_i32(a,uint32(ah+H<<2))
K=aj
u:ak= *_i32(a,uint32(c))
if K!=ak{goto v
}
N=r-1
*(*int32)(unsafe.Add(a,_consts[126]))=N
av= *_i64(a,uint32(c+4))
*(*int64)(unsafe.Add(a,_consts[128]))=av
O=I+N*12
aw= *_i64(a,uint32(O))
*_i64(a,uint32(c))=aw
al= *_i32(a,uint32(O)+8)
*_i32(a,uint32(c+8))=al
return
f:s= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[119]))=s
d=s
goto g
h:Fn14273(m,l0+j)
a=m.M
V=m.ExcPending
if V==0{return
}
a:return
d:return
b:Q= *(*int32)(unsafe.Add(a,_consts[130]))
R= *(*int32)(unsafe.Add(a,_consts[131]))
if R!=0{goto w
}
x:ap=Fn37926(m,Q)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[132]))
ar=Fn37942(m,7,S)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn37926(m,S)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto d
e:P=f+l0<<1
if P<0{goto b
}
if P<t{f=l0+f
g=g+l0<<(uint(u)%32)
goto i
}
goto b
j:C=0
goto n
k:A=l
B=0
goto m
o:ad= *(*int32)(unsafe.Add(a,_consts[124]))
ae= *_i32(a,uint32(ad+g))
af= *_i32(a,uint32(ae))
G=af
goto r
p:F=E
goto q
t:K=0
goto u
v:L=J-1
if L==0{goto d
}
c=c+12
J=L
goto s
w:am= *(*int32)(unsafe.Add(a,_consts[133]))
an=Fn37951(m,am,1,R,Q)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[131]))=0
goto x
}
func Fn14397(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,ah,f,j,k,K,ai,l,L,n,N,o,aj,ak,b,al int32
var am,O,an,ao,p,ap,q,r,P,aq,Q,ar,as,R,S,at int32
var au,T,av,aw,ax,c,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,aO,g,U,aP,h,s,t,V,aQ,u int32
var W,v,X,w,aR,aS,d,aT,aU,Y,aV,aW,x,aX,y,Z int32
var aa,aY,aZ,z,ab,a0,a1,ac,a2,i,A,B,ad,a3,C,ae int32
var D,af,E,a4,a5,e,a6,a7,ag,a8,a9,F,ba,G,H,bb int32
var bc,I int32
if l2!=0{goto h
}
i:ar= *_i32(a,uint32(l1))
if ar==10{goto j
}
aw=Fn14392(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if aw==0{I=0
goto d
}
c= *_i32(a,uint32(l0)+108)
ay= *_i32(a,uint32(c))
switch ay-5{case 0:goto k
case 1:goto l
case 2:goto m
default:case 4:goto n
}
a:z=0
ab=1
a0=Fn14393(m,l0,9335841,ab,z,ab)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if a0==0{I=z
goto d
}
ac= *_i32(a,uint32(l0)+92)
a2= *_i32(a,uint32(l0)+88)
if ac==a2{goto o
}
G=ac
p: *_i32(a,uint32(G))=16
*_i32(a,uint32(l0)+92)=G+4
H=0
bb=Fn14391(m,l0,l1,H,H,1,H)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
return bb
q: *_i32(a,uint32(l0))=1
return 0
h:J= *_i32(a,uint32(l0)+124)
ah= *_i32(a,uint32(l0)+120)
if J==ah{goto r
}
q=J
s: *_i32(a,uint32(l0)+124)=q+4
r= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(q))=r
P=0
if P<=r{goto t
}
Q=P
u: *_i32(a,uint32(l0)+140)=Q
goto i
r:f=l0+116
j=l0+124
k=l0+120
K=0
ai= *_i32(a,uint32(k))
l= *_i32(a,uint32(f))
L=ai-l
if 1073741822<L{p=K
goto e
}
n=1
N=L<<(uint(n)%32)
if uint32(N)<=uint32(n){goto v
}
o=N
w:if l!=0{goto x
}
ak=Fn38022(m,o)
a=m.M
b=ak
y:if b==0{p=K
goto e
}
al= *_i32(a,uint32(j))
am= *_i32(a,uint32(f))
*_i32(a,uint32(j))=b+(al-am)
O=1
an= *_i32(a,uint32(k))
ao= *_i32(a,uint32(f))
*_i32(a,uint32(k))=b+(an-ao)<<(uint(O)%32)
*_i32(a,uint32(f))=b
p=O
e:if p==0{goto q
}
ap= *_i32(a,uint32(j))
q=ap
goto s
v:o=n
goto w
x:aj=Fn38025(m,l,o)
a=m.M
b=aj
goto y
t:aq= *_i32(a,uint32(l0)+68)
Q=aq+r
goto u
j:as= *_i32(a,uint32(l0)+124)
R=4
S=as-R
at= *_i32(a,uint32(S))
*_i32(a,uint32(l0)+140)=at
*_i32(a,uint32(l0)+124)=S
au= *_i32(a,uint32(l0)+92)
T=au-R
*_i32(a,uint32(l0)+92)=T
av= *_i32(a,uint32(T))
*_i32(a,uint32(l0)+96)=av
return 1
d:return I
b:return 0
c:if 128<uint32(g){goto a
}
U= *_i32(a,uint32(l0)+92)
aP= *_i32(a,uint32(l0)+88)
if U==aP{goto z
}
y=U
A: *_i32(a,uint32(y))=15
*_i32(a,uint32(l0)+92)=y+4
Z=0
aa=1
aY=Fn14391(m,l0,l1,Z,Z,aa,aa)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
return aY
n:aK= *_i32(a,uint32(l0)+112)
if aK-c<112{goto a
}
aL= *_i32(a,uint32(c)+56)
if aL!=10{goto a
}
aM= *_i32(a,uint32(l0)+208)
aN= *_i32(a,uint32(l0)+200)
aO= *_i32(a,uint32(l0)+188)
g=aM+(aN+aO)
goto c
m:aF= *_i32(a,uint32(l0)+112)
if aF-c<112{goto a
}
aG= *_i32(a,uint32(c)+56)
if aG!=8{goto a
}
aH= *_i32(a,uint32(l0)+208)
aI= *_i32(a,uint32(l0)+200)
aJ= *_i32(a,uint32(l0)+188)
g=aH+(aI+aJ)
goto c
l:aA= *_i32(a,uint32(l0)+220)
if aA!=0{goto a
}
aB= *_i32(a,uint32(l0)+216)
aC= *_i32(a,uint32(l0)+208)
aD= *_i32(a,uint32(l0)+200)
aE= *_i32(a,uint32(l0)+188)
g=aB+(aC+(aD+aE))
goto c
k:az= *_i32(a,uint32(l0)+188)
g=az
goto c
B: *_i32(a,uint32(l0))=1
return 0
z:h=l0+84
s=l0+92
t=l0+88
V=0
aQ= *_i32(a,uint32(t))
u= *_i32(a,uint32(h))
W=aQ-u
if 1073741822<W{x=V
goto f
}
v=1
X=W<<(uint(v)%32)
if uint32(X)<=uint32(v){goto C
}
w=X
D:if u!=0{goto E
}
aS=Fn38022(m,w)
a=m.M
d=aS
F:if d==0{x=V
goto f
}
aT= *_i32(a,uint32(s))
aU= *_i32(a,uint32(h))
*_i32(a,uint32(s))=d+(aT-aU)
Y=1
aV= *_i32(a,uint32(t))
aW= *_i32(a,uint32(h))
*_i32(a,uint32(t))=d+(aV-aW)<<(uint(Y)%32)
*_i32(a,uint32(h))=d
x=Y
f:if x==0{goto B
}
aX= *_i32(a,uint32(s))
y=aX
goto A
C:w=v
goto D
E:aR=Fn38025(m,u,w)
a=m.M
d=aR
goto F
G: *_i32(a,uint32(l0))=1
I=z
goto d
o:i=l0+84
A=l0+92
B=l0+88
ad=0
a3= *_i32(a,uint32(B))
C= *_i32(a,uint32(i))
ae=a3-C
if 1073741822<ae{F=ad
goto g
}
D=1
af=ae<<(uint(D)%32)
if uint32(af)<=uint32(D){goto H
}
E=af
I:if C!=0{goto J
}
a5=Fn38022(m,E)
a=m.M
e=a5
K:if e==0{F=ad
goto g
}
a6= *_i32(a,uint32(A))
a7= *_i32(a,uint32(i))
*_i32(a,uint32(A))=e+(a6-a7)
ag=1
a8= *_i32(a,uint32(B))
a9= *_i32(a,uint32(i))
*_i32(a,uint32(B))=e+(a8-a9)<<(uint(ag)%32)
*_i32(a,uint32(i))=e
F=ag
g:if F==0{goto G
}
ba= *_i32(a,uint32(A))
G=ba
goto p
H:E=D
goto I
J:a4=Fn38025(m,C,E)
a=m.M
e=a4
goto K
}
func Fn14814(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32){a:=m.M
var j,x,n,y,o,z,A,b,c,g,p,q,k,B,r,C int32
var h,d,D,E,ac,F,G,e,s,i,ad,ae,t,H,I,J int32
var K,L,u,N,O,P,v,w,Q,R,S,T,U int32
var V,W,l,X,Y,f,Z,aa,ab int64
if l4!=1{goto f
}
j=0
g:x=0
if base.B2i32(j==x)&base.B2i32(l2== -1)==x{goto h
}
l= -1
i:n=644
y=0
if y<l1{goto j
}
o=y
k:if 22<=o{goto l
}
z=o
m:if l1!=0{goto n
}
A=3
o:b=base.B2i32(uint64(l)<262145)*n+24030032+base.B2i32(uint64(l)<131073)*n+base.B2i32(uint64(l)<16385)*n+A*28
switch l4-1{case 0:goto p
case 1:goto q
default:f=l2
c=l3
}
b:g= *_i32(a,uint32(b)+24)
p= *_i32(a,uint32(b)+8)
q= *_i32(a,uint32(b)+4)
k= *_i32(a,uint32(b))
if 536870912<uint32(c){goto c
}
if 536870912<uint64(f){goto c
}
B=c+base.I32_wrap_i64(f)
if uint32(B)<64{goto r
}
r=32-base.I32_clz(B-1)
s:if uint32(k)<uint32(r){goto t
}
C=r
u:h=C
v:if c==0{d=h
goto a
}
Z=int64(1)<<(uint(base.I64_extend_i32_u(h))%64)
aa=base.I64_extend_i32_u(c)
if uint64(f+aa)<=uint64(Z){d=h
goto a
}
ab=Z+aa
if 1073741823<uint64(ab){d=30
goto a
}
d=32-base.I32_clz(base.I32_wrap_i64(ab)-1)
a:D=d+1
if uint32(p)<uint32(D){goto w
}
E=D
x:ac=base.B2i32(5<uint32(g))
if 5<uint32(g){goto y
}
F=0
z:if uint32(d)<uint32(q-ac){goto A
}
G=q
B:e=E
s=h
i=G
C:ad= *_i32(a,uint32(b)+20)
ae= *_i32(a,uint32(b)+16)
t= *_i32(a,uint32(b)+12)
if l4!=2{goto d
}
if uint32(g-3)<4294967294{goto d
}
H=24
if uint32(H)<=uint32(i){goto D
}
I=i
E:J=24
if uint32(J)<=uint32(e){goto F
}
K=e
G:v=K
w=I
e: *_i32(a,uint32(l0)+24)=g
*_i32(a,uint32(l0)+16)=ae
*_i32(a,uint32(l0)+12)=t
*_i32(a,uint32(l0)+8)=v
*_i32(a,uint32(l0)+4)=w
Q=10
if uint32(s)<=uint32(Q){goto H
}
R=s
I: *_i32(a,uint32(l0))=R
S= -131072
if uint32(l1)<=uint32(S){goto J
}
T=l1
K:if l1<0{goto L
}
U=ad
M: *_i32(a,uint32(l0)+20)=U
return
f:j=l3
goto g
h:if j!=0{goto N
}
V=0
O:if l2== -1{goto P
}
W=0
Q:l=l2+base.I64_extend_i32_u(j)+W
goto i
N:V=500
goto O
P:W=V
goto Q
j:o=l1
goto k
l:z=22
goto m
n:A=z
goto o
p:f=l2
c=0
goto b
q:if l3!=0{goto R
}
X=l2
S:if l2== -1{goto T
}
Y=l2
U:f=Y
c=l3
goto b
R:X=513
goto S
T:Y=X
goto U
c:if f== -1{e=p
s=k
i=q
goto C
}
h=k
goto v
r:r=6
goto s
t:C=k
goto u
w:E=p
goto x
y:F= -1
goto z
A:G=d-F
goto B
d:if uint32(g-6)<4294967293{v=e
w=i
goto e
}
L=4
if uint32(t)<=uint32(L){goto V
}
u=t
W:if 6<=uint32(u){goto X
}
N=u
Y:O=N|24
if uint32(e)<uint32(O){goto Z
}
P=O
aa:v=P
w=i
goto e
D:I=H
goto E
F:K=J
goto G
V:u=L
goto W
X:N=6
goto Y
Z:P=e
goto aa
H:R=Q
goto I
J:T=S
goto K
L:U=0-T
goto M
}
func Fn16137(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var dh,bj,ad,az,v,bk,u,w,ae,di,bl,aA,G,bm,bn,bo int32
var x,U,bp,V,dj,bq,f,d,s,y,dk,dl,aB,aC,dm,dn int32
var br,W,do,bs,bt,aD,dp,aE,bu,dq,dr,bv,bw,af,ag,ah int32
var h,ai,H,aj,ak,ds,bx,X,dt,by,bz,aF,du,aG,bA,dv int32
var Y,z,P,aH,bB,bC,al,dw,bD,bE,aI,bF,aJ,o,dx,dy int32
var aK,aL,dz,dA,j,k,dB,dC,am,bG,an,bH,bI,bJ,p,bK int32
var bL,ao,bM,bN,bO,bP,I,bQ,bR,bS,bT,bU,bV,bW,bX,bY int32
var aM,bZ,b0,dD,dE,dF,dG,dH,dI,dJ,b1,b2,aN,Q,b3,b4 int32
var b5,b6,b7,b8,b9,ca,cb,aO,cc,cd,dK,dL,dM,dN,dO,dP int32
var dQ,ce,cf,aP,A,B,aQ,aR,dR,dS,dT,dU,aS,aT,dV,dW int32
var cg,aU,J,b,ch,dX,ci,cj,ck,aV,cl,aW,K,Z,R,cm int32
var cn,co,g,e,t,C,dY,dZ,aX,aY,d0,d1,cp,aa,d2,cq int32
var cr,aZ,d3,a0,cs,d4,d5,ct,cu,ap,aq,ar,i,as,L,at int32
var au,d6,cv,ab,d7,cw,cx,a1,d8,a2,cy,d9,ac,D,S,a3 int32
var cz,cA,av,ea,cB,cC,a4,cD,a5,q,eb,ec,a6,a7,ed,ee int32
var l,n,ef,eg,aw,cE,ax,cF,cG,cH,r,cI,cJ,ay,cK,cL int32
var cM,cN,N,cO,cP,cQ,cR,cS,cT,cU,cV,cW,a8,cX,cY,eh int32
var ei,ej,ek,el,em,en,cZ,c0,a9,T,c1,c2,c3,c4,c5,c6 int32
var c7,c8,c9,ba,da,db,eo,ep,eq,er,es,et,eu,dc,dd,bb int32
var E,F,bc,bd,ev,ew,ex,ey,be,bf,ez,eA,de,bg,O,c int32
var df,eB,bh,bi,dg,eC,eD,eE,eF int32
_,_=dj,eD
dh=m.G0
bj=16
ad=dh-bj
m.G0=ad
az=l1+l2<<3
v= *_i32(a,uint32(az-bj))
bk= *_i32(a,uint32(l3)+4)
u= *_i32(a,uint32(az-12))
w= *_i32(a,uint32(az-4))
if uint32(u)<uint32(w){goto J
}
ae=w
K:di= *_i32(a,uint32(l3))
if uint32(di)<uint32(ae){goto L
}
G=bk
M:if uint32(u)<uint32(w){goto N
}
aV=u+v
cl=w<<2
if cl!=0{goto O
}
P:aW=w+aV
if uint32(aW)<=uint32(v){goto i
}
K=w
Z=aW<<2+l0-4
R=aV
cm=aW
Q:if K==0{goto v
}
if uint32(R)<=uint32(v){goto v
}
cn=2
co=4
g= *_i32(a,uint32(l0+R<<(uint(cn)%32)-co))
e= *_i32(a,uint32(G+K<<(uint(cn)%32)-co))
t=0
if g==t{goto R
}
if e==0{goto S
}
if g==e{goto T
}
C=1
dY= *_i32(a,uint32(g)+4)
switch dY-C{case 0:goto U
case 1:goto V
case 2,3,6,7:goto W
default:i=g
as=t
L=t
at=C
case 17:O=C
goto c
}
p:au= *_i32(a,uint32(e)+4)
if 18<uint32(au){ac=t
goto j
}
if int32(1)<<(uint(au)%32)&408==0{goto X
}
cv= *_i32(a,uint32(e)+28)
if cv!=0{goto Y
}
cx=e
Z:a1= *_i32(a,uint32(cx)+20)
if a1==0{ac=e
goto j
}
d8= *_i32(a,uint32(a1)+4)
if d8!=1{ac=e
goto j
}
a2=a1
cy=2
aa:d9= *_i32(a,uint32(a2)+40)
if 0<=d9{ac=e
goto j
}
D=a2
S=cy
a3=e
w:if D==i{goto ab
}
if L<2{goto q
}
if S!=3{goto q
}
cC=i
ac:a4= *_i32(a,uint32(cC)+20)
if a4==0{goto q
}
if a4!=D{cC=a4
goto ac
}
c=1
a:if c== -2{goto x
}
if 0<=c{goto x
}
*_i32(a,uint32(Z))=g
bh=K
bi=R-1
y:dg=cm-1
if uint32(v)<uint32(dg){K=bh
Z=Z-4
R=bi
cm=dg
goto Q
}
i:m.G0=ad+16
return
ad: *_i32(a,uint32(ad))=bl
eC= *(*int32)(unsafe.Add(a,_consts[132]))
eD=Fn37939(m,eC,8581778,ad)
a=m.M
eE=m.ExcPending
if eE!=0{goto z
}
Fn37793(m,1)
a=m.M
eF=m.ExcPending
if eF!=0{goto z
}
base.Wasm_trap_unreachable()
for{}
J:ae=u
goto K
L:bl=ae<<2
aA=Fn38025(m,bk,bl)
a=m.M
if aA==0{goto ad
}
*_i32(a,uint32(l3))=ae
*_i32(a,uint32(l3)+4)=aA
G=aA
goto M
N:bm=u<<2
if bm!=0{goto ae
}
af:bn=u+v
bo=bn+w
if uint32(bo)<=uint32(v){goto i
}
x=0
U=l0+v<<2
bp=w+u
V=bn
ag:dj=base.B2i32(uint32(u)<=uint32(x))
if uint32(u)<=uint32(x){goto A
}
if uint32(bo)<=uint32(V){goto A
}
bq=2
f= *_i32(a,uint32(G+x<<(uint(bq)%32)))
d= *_i32(a,uint32(l0+V<<(uint(bq)%32)))
s=0
if f==s{goto ah
}
if d==0{goto ai
}
if f==d{goto aj
}
y=1
dk= *_i32(a,uint32(f)+4)
switch dk-y{case 0:goto ak
case 1:goto al
case 2,3,6,7:goto am
default:h=f
ai=s
H=s
aj=y
case 17:J=y
goto d
}
r:ak= *_i32(a,uint32(d)+4)
if 18<uint32(ak){Y=s
goto k
}
if int32(1)<<(uint(ak)%32)&408==0{goto an
}
bx= *_i32(a,uint32(d)+28)
if bx!=0{goto ao
}
bz=d
ap:aF= *_i32(a,uint32(bz)+20)
if aF==0{Y=d
goto k
}
du= *_i32(a,uint32(aF)+4)
if du!=1{Y=d
goto k
}
aG=aF
bA=2
aq:dv= *_i32(a,uint32(aG)+40)
if 0<=dv{Y=d
goto k
}
z=aG
P=bA
aH=d
B:if z==h{goto ar
}
if H<2{goto s
}
if P!=3{goto s
}
bE=h
as:aI= *_i32(a,uint32(bE)+20)
if aI==0{goto s
}
if aI!=z{bE=aI
goto as
}
b=1
b:ch=0
if base.B2i32(b!= -2)&base.B2i32(b<ch)==ch{goto at
}
*_i32(a,uint32(U))=d
ci=x
cj=V+1
au:ck=bp-1
if ck!=0{x=ci
U=U+4
bp=ck
V=cj
goto ag
}
goto i
ae:base.MemoryCopy(m,G,l0+v<<2,bm)
goto af
C:ci=x+1
cj=V
goto au
A:if uint32(u)<=uint32(x){goto i
}
dX= *_i32(a,uint32(G+x<<2))
*_i32(a,uint32(U))=dX
goto C
ah:b= -2
goto b
ai:b= -2
goto b
aj:b=0
goto b
d:b=J
goto b
e:dB= *_i32(a,uint32(j)+28)
if dB==k{goto av
}
dC= *_i32(a,uint32(j)+24)
if dC==k{goto aw
}
am=0
bG= *_i32(a,uint32(j)+20)
if bG!=0{goto ax
}
p=am
bK=j
ay:bL= *_i32(a,uint32(k)+20)
if bL!=0{goto az
}
bP=k
I=am
aA:if bP!=bK{goto aB
}
if I<=p{aN=k
Q=I
goto D
}
bQ=(I-p)&7
if bQ==0{goto aC
}
bR=I
bS=k
bT=bQ
aD:bU=1
bV=bR-bU
bW= *_i32(a,uint32(bS)+20)
bX=bT-bU
if bX!=0{bR=bV
bS=bW
bT=bX
goto aD
}
bY=bV
aM=bW
aE:if 4294967288<uint32(p-I){aN=aM
Q=p
goto D
}
bZ=bY
b0=aM
aF:dD= *_i32(a,uint32(b0)+20)
dE= *_i32(a,uint32(dD)+20)
dF= *_i32(a,uint32(dE)+20)
dG= *_i32(a,uint32(dF)+20)
dH= *_i32(a,uint32(dG)+20)
dI= *_i32(a,uint32(dH)+20)
dJ= *_i32(a,uint32(dI)+20)
b1= *_i32(a,uint32(dJ)+20)
b2=bZ-8
if p<b2{bZ=b2
b0=b1
goto aF
}
aN=b1
Q=p
D:if p<=Q{aP=j
goto E
}
b3=(p-Q)&7
if b3==0{goto aG
}
b4=p
b5=j
b6=b3
aH:b7=1
b8=b4-b7
b9= *_i32(a,uint32(b5)+20)
ca=b6-b7
if ca!=0{b4=b8
b5=b9
b6=ca
goto aH
}
cb=b8
aO=b9
aI:if 4294967288<uint32(Q-p){aP=aO
goto E
}
cc=cb
cd=aO
aJ:dK= *_i32(a,uint32(cd)+20)
dL= *_i32(a,uint32(dK)+20)
dM= *_i32(a,uint32(dL)+20)
dN= *_i32(a,uint32(dM)+20)
dO= *_i32(a,uint32(dN)+20)
dP= *_i32(a,uint32(dO)+20)
dQ= *_i32(a,uint32(dP)+20)
ce= *_i32(a,uint32(dQ)+20)
cf=cc-8
if Q<cf{cc=cf
cd=ce
goto aJ
}
aP=ce
E:A=aP
B=aN
aK:aQ= *_i32(a,uint32(B)+20)
aR= *_i32(a,uint32(A)+20)
if aQ==aR{goto aL
}
if aQ==0{goto aM
}
if aR!=0{A=aR
B=aQ
goto aK
}
b= -2
goto b
t:j=d
k=f
goto e
l:h=af
ai=f
H=ag
aj=ah
goto r
F:af=bv
ag=bw
ah=0
goto l
al:dr= *_i32(a,uint32(f)+20)
bv=dr
bw=1
goto F
am:br= *_i32(a,uint32(f)+28)
if br!=0{goto aN
}
bt=f
aO:aD= *_i32(a,uint32(bt)+20)
if aD==0{goto aP
}
dp= *_i32(a,uint32(aD)+4)
if dp!=1{goto aQ
}
aE=aD
bu=2
aR:dq= *_i32(a,uint32(aE)+40)
if dq<0{bv=aE
bw=bu
goto F
}
af=f
ag=0
ah=y
goto l
ak:dl= *_i32(a,uint32(d)+4)
if dl!=1{goto aS
}
aB= *_i32(a,uint32(f)+40)
if 0<=aB{goto t
}
aC= *_i32(a,uint32(d)+40)
if 0<=aC{goto t
}
dm= *_i32(a,uint32(f)+32)
dn= *_i32(a,uint32(d)+32)
if dm!=dn{goto t
}
if aC<aB{goto aT
}
if aC<=aB{goto aU
}
b= -1
goto b
aS:h=f
ai=s
H=s
aj=y
goto r
aT:b=1
goto b
aU:h=f
ai=s
H=s
aj=y
goto r
aN:W=br
aV:do= *_i32(a,uint32(W)+4)
if do==1{aE=W
bu=3
goto aR
}
bs= *_i32(a,uint32(W)+28)
if bs!=0{W=bs
goto aV
}
bt=W
goto aO
aP:af=f
ag=s
ah=y
goto l
aQ:af=f
ag=s
ah=y
goto l
m:dx= *_i32(a,uint32(h)+4)
if dx!=1{j=o
k=h
goto e
}
dy= *_i32(a,uint32(o)+4)
if dy!=1{j=o
k=h
goto e
}
aK= *_i32(a,uint32(h)+40)
if 0<=aK{j=o
k=h
goto e
}
aL= *_i32(a,uint32(o)+40)
if 0<=aL{j=o
k=h
goto e
}
dz= *_i32(a,uint32(h)+32)
dA= *_i32(a,uint32(o)+32)
if dz!=dA{j=o
k=h
goto e
}
if aL<aK{goto aW
}
if aL<=aK{j=o
k=h
goto e
}
b= -1
goto b
k:if aj!=0{o=d
goto m
}
z=d
P=0
aH=Y
goto B
an:if ak==2{ds= *_i32(a,uint32(d)+20)
z=ds
P=1
aH=d
goto B
}
if ak!=18{Y=s
goto k
}
b=1
goto b
ao:X=bx
aX:dt= *_i32(a,uint32(X)+4)
if dt==1{aG=X
bA=3
goto aq
}
by= *_i32(a,uint32(X)+28)
if by!=0{X=by
goto aX
}
bz=X
goto ap
ar:if P==H{goto aY
}
if H<P{goto aZ
}
bD= -1
a0:b=bD
goto b
aY:bB=aH
a1:bC= -1
al= *_i32(a,uint32(bB)+28)
if al==0{J=bC
goto d
}
if al==ai{goto a2
}
dw= *_i32(a,uint32(al)+4)
if dw!=1{bB=al
goto a1
}
J=bC
goto d
a2:b=1
goto b
aZ:bD=1
goto a0
s:if H!=3{o=z
goto m
}
if P<2{o=z
goto m
}
bF=z
a3:aJ= *_i32(a,uint32(bF)+20)
if aJ==0{o=z
goto m
}
if aJ!=h{bF=aJ
goto a3
}
J= -1
goto d
aW:b=1
goto b
av:b=1
goto b
aw:b= -1
goto b
ax:an=bG
bH=am
a4:if an==k{J=1
goto d
}
bI=bH+1
bJ= *_i32(a,uint32(an)+20)
if bJ!=0{an=bJ
bH=bI
goto a4
}
p=bI
bK=an
goto ay
az:ao=bL
bM=am
a5:if j==ao{goto a6
}
bN=bM+1
bO= *_i32(a,uint32(ao)+20)
if bO!=0{ao=bO
bM=bN
goto a5
}
bP=ao
I=bN
goto aA
a6:b= -1
goto b
aB:b= -2
goto b
aC:bY=I
aM=k
goto aE
aG:cb=p
aO=j
goto aI
aL:dR= *_i32(a,uint32(A)+28)
if B==dR{J=1
goto d
}
dS= *_i32(a,uint32(A)+24)
if dS==B{goto a7
}
dT= *_i32(a,uint32(B)+4)
if dT!=1{goto g
}
dU= *_i32(a,uint32(A)+4)
if dU!=1{goto g
}
aS= *_i32(a,uint32(B)+40)
if 0<=aS{goto g
}
aT= *_i32(a,uint32(A)+40)
if 0<=aT{goto g
}
dV= *_i32(a,uint32(B)+32)
dW= *_i32(a,uint32(A)+32)
if dV!=dW{goto g
}
if aT<aS{goto a8
}
if aT<=aS{goto g
}
b= -1
goto b
aM:b= -2
goto b
a7:b= -1
goto b
g:cg=B
a9:aU= *_i32(a,uint32(cg)+24)
if aU==0{goto ba
}
if A!=aU{cg=aU
goto a9
}
J=1
goto d
a8:b=1
goto b
ba:b= -1
goto b
at: *_i32(a,uint32(U))=f
goto C
O:base.MemoryCopy(m,G,l0+aV<<2,cl)
goto P
v:if K==0{goto i
}
df=K-1
eB= *_i32(a,uint32(G+df<<2))
*_i32(a,uint32(Z))=eB
bh=df
bi=R
goto y
x: *_i32(a,uint32(Z))=e
bh=K-1
bi=R
goto y
R:c= -2
goto a
S:c= -2
goto a
T:c=0
goto a
c:c=O
goto a
f:ef= *_i32(a,uint32(l)+28)
if ef==n{goto bb
}
eg= *_i32(a,uint32(l)+24)
if eg==n{goto bc
}
aw=0
cE= *_i32(a,uint32(l)+20)
if cE!=0{goto bd
}
r=aw
cI=l
be:cJ= *_i32(a,uint32(n)+20)
if cJ!=0{goto bf
}
cN=n
N=aw
bg:if cN!=cI{goto bh
}
if N<=r{a9=n
T=N
goto G
}
cO=(N-r)&7
if cO==0{goto bi
}
cP=N
cQ=n
cR=cO
bj:cS=1
cT=cP-cS
cU= *_i32(a,uint32(cQ)+20)
cV=cR-cS
if cV!=0{cP=cT
cQ=cU
cR=cV
goto bj
}
cW=cT
a8=cU
bk:if 4294967288<uint32(r-N){a9=a8
T=r
goto G
}
cX=cW
cY=a8
bl:eh= *_i32(a,uint32(cY)+20)
ei= *_i32(a,uint32(eh)+20)
ej= *_i32(a,uint32(ei)+20)
ek= *_i32(a,uint32(ej)+20)
el= *_i32(a,uint32(ek)+20)
em= *_i32(a,uint32(el)+20)
en= *_i32(a,uint32(em)+20)
cZ= *_i32(a,uint32(en)+20)
c0=cX-8
if r<c0{cX=c0
cY=cZ
goto bl
}
a9=cZ
T=r
G:if r<=T{bb=l
goto H
}
c1=(r-T)&7
if c1==0{goto bm
}
c2=r
c3=l
c4=c1
bn:c5=1
c6=c2-c5
c7= *_i32(a,uint32(c3)+20)
c8=c4-c5
if c8!=0{c2=c6
c3=c7
c4=c8
goto bn
}
c9=c6
ba=c7
bo:if 4294967288<uint32(T-r){bb=ba
goto H
}
da=c9
db=ba
bp:eo= *_i32(a,uint32(db)+20)
ep= *_i32(a,uint32(eo)+20)
eq= *_i32(a,uint32(ep)+20)
er= *_i32(a,uint32(eq)+20)
es= *_i32(a,uint32(er)+20)
et= *_i32(a,uint32(es)+20)
eu= *_i32(a,uint32(et)+20)
dc= *_i32(a,uint32(eu)+20)
dd=da-8
if T<dd{da=dd
db=dc
goto bp
}
bb=dc
H:E=bb
F=a9
bq:bc= *_i32(a,uint32(F)+20)
bd= *_i32(a,uint32(E)+20)
if bc==bd{goto br
}
if bc==0{goto bs
}
if bd!=0{E=bd
F=bc
goto bq
}
c= -2
goto a
u:l=e
n=g
goto f
n:i=ap
as=g
L=aq
at=ar
goto p
I:ap=ct
aq=cu
ar=0
goto n
V:d5= *_i32(a,uint32(g)+20)
ct=d5
cu=1
goto I
W:cp= *_i32(a,uint32(g)+28)
if cp!=0{goto bt
}
cr=g
bu:aZ= *_i32(a,uint32(cr)+20)
if aZ==0{goto bv
}
d3= *_i32(a,uint32(aZ)+4)
if d3!=1{goto bw
}
a0=aZ
cs=2
bx:d4= *_i32(a,uint32(a0)+40)
if d4<0{ct=a0
cu=cs
goto I
}
ap=g
aq=0
ar=C
goto n
U:dZ= *_i32(a,uint32(e)+4)
if dZ!=1{goto by
}
aX= *_i32(a,uint32(g)+40)
if 0<=aX{goto u
}
aY= *_i32(a,uint32(e)+40)
if 0<=aY{goto u
}
d0= *_i32(a,uint32(g)+32)
d1= *_i32(a,uint32(e)+32)
if d0!=d1{goto u
}
if aY<aX{goto bz
}
if aY<=aX{goto bA
}
c= -1
goto a
by:i=g
as=t
L=t
at=C
goto p
bz:c=1
goto a
bA:i=g
as=t
L=t
at=C
goto p
bt:aa=cp
bB:d2= *_i32(a,uint32(aa)+4)
if d2==1{a0=aa
cs=3
goto bx
}
cq= *_i32(a,uint32(aa)+28)
if cq!=0{aa=cq
goto bB
}
cr=aa
goto bu
bv:ap=g
aq=t
ar=C
goto n
bw:ap=g
aq=t
ar=C
goto n
o:eb= *_i32(a,uint32(i)+4)
if eb!=1{l=q
n=i
goto f
}
ec= *_i32(a,uint32(q)+4)
if ec!=1{l=q
n=i
goto f
}
a6= *_i32(a,uint32(i)+40)
if 0<=a6{l=q
n=i
goto f
}
a7= *_i32(a,uint32(q)+40)
if 0<=a7{l=q
n=i
goto f
}
ed= *_i32(a,uint32(i)+32)
ee= *_i32(a,uint32(q)+32)
if ed!=ee{l=q
n=i
goto f
}
if a7<a6{goto bC
}
if a7<=a6{l=q
n=i
goto f
}
c= -1
goto a
j:if at!=0{q=e
goto o
}
D=e
S=0
a3=ac
goto w
X:if au==2{d6= *_i32(a,uint32(e)+20)
D=d6
S=1
a3=e
goto w
}
if au!=18{ac=t
goto j
}
c=1
goto a
Y:ab=cv
bD:d7= *_i32(a,uint32(ab)+4)
if d7==1{a2=ab
cy=3
goto aa
}
cw= *_i32(a,uint32(ab)+28)
if cw!=0{ab=cw
goto bD
}
cx=ab
goto Z
ab:if S==L{goto bE
}
if L<S{goto bF
}
cB= -1
bG:c=cB
goto a
bE:cz=a3
bH:cA= -1
av= *_i32(a,uint32(cz)+28)
if av==0{O=cA
goto c
}
if av==as{goto bI
}
ea= *_i32(a,uint32(av)+4)
if ea!=1{cz=av
goto bH
}
O=cA
goto c
bI:c=1
goto a
bF:cB=1
goto bG
q:if L!=3{q=D
goto o
}
if S<2{q=D
goto o
}
cD=D
bJ:a5= *_i32(a,uint32(cD)+20)
if a5==0{q=D
goto o
}
if a5!=i{cD=a5
goto bJ
}
O= -1
goto c
bC:c=1
goto a
bb:c=1
goto a
bc:c= -1
goto a
bd:ax=cE
cF=aw
bK:if ax==n{O=1
goto c
}
cG=cF+1
cH= *_i32(a,uint32(ax)+20)
if cH!=0{ax=cH
cF=cG
goto bK
}
r=cG
cI=ax
goto be
bf:ay=cJ
cK=aw
bL:if l==ay{goto bM
}
cL=cK+1
cM= *_i32(a,uint32(ay)+20)
if cM!=0{ay=cM
cK=cL
goto bL
}
cN=ay
N=cL
goto bg
bM:c= -1
goto a
bh:c= -2
goto a
bi:cW=N
a8=n
goto bk
bm:c9=r
ba=l
goto bo
br:ev= *_i32(a,uint32(E)+28)
if F==ev{O=1
goto c
}
ew= *_i32(a,uint32(E)+24)
if ew==F{goto bN
}
ex= *_i32(a,uint32(F)+4)
if ex!=1{goto h
}
ey= *_i32(a,uint32(E)+4)
if ey!=1{goto h
}
be= *_i32(a,uint32(F)+40)
if 0<=be{goto h
}
bf= *_i32(a,uint32(E)+40)
if 0<=bf{goto h
}
ez= *_i32(a,uint32(F)+32)
eA= *_i32(a,uint32(E)+32)
if ez!=eA{goto h
}
if bf<be{goto bO
}
if bf<=be{goto h
}
c= -1
goto a
bs:c= -2
goto a
bN:c= -1
goto a
h:de=F
bP:bg= *_i32(a,uint32(de)+24)
if bg==0{goto bQ
}
if E!=bg{de=bg
goto bP
}
O=1
goto c
bO:c=1
goto a
bQ:c= -1
goto a
z:return
}
func Fn16600(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,D,E,t,F,l,G,e,H,f,I,n,o,p,j,u int32
var b,g,q,J,K,L,N,O,v,w,c,k,x,y,P,r int32
var z,A,B,C,Q,R,S,T,U,V,s,W,h,i,X,Y int32
var Z int32
_=P
d=0
if l7==d{goto d
}
l=Fn18720(m,l7,2,9134275,1125)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if l==0{h=d
i=d
goto b
}
e=Fn18720(m,1,2,9134275,1127)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if e==0{h=d
i=d
goto b
}
f=Fn18720(m,1,4,9134275,1129)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if f==0{goto e
}
n=d
o=d
p=d
f:j= *_i32(a,uint32(l6+n<<2))
u=0
b=u
g=u
q=4
g:J= *_i32(a,uint32(b)+uint32(_consts[134]))
if J==j{c=g
k=b+24119712
goto c
}
K= *_i32(a,uint32(b)+uint32(_consts[135]))
if K==j{goto h
}
L= *_i32(a,uint32(b)+uint32(_consts[136]))
if L==j{goto i
}
N= *_i32(a,uint32(b)+uint32(_consts[137]))
if N==j{goto j
}
O= *_i32(a,uint32(b)+uint32(_consts[138]))
if O==j{goto k
}
v=5
w=b+40
if w!=360{b=w
g=g+v
q=q+v
goto g
}
h=e
i=f
b:Fn18829(m,l,9134275,1163)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn18829(m,h,9134275,1164)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn18829(m,i,9134275,1165)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9134275,1122,8558450)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
t=0
Fn17930(m,20,271,t,t)
a=m.M
F=m.ExcPending
if F==0{return 0
}
a:return 0
e:h=e
i=0
goto b
l:Q= *_i32(a,uint32(l0))
Fn18829(m,Q,9134275,1144)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l2))
Fn18829(m,S,9134275,1145)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l4))
Fn18829(m,U,9134275,1146)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l1))=l7
*_i32(a,uint32(l0))=l
s=1
*_i32(a,uint32(l3))=s
W=0
*_u16(a,uint32(e))=uint16(W)
*_i32(a,uint32(f))=l7
*_i32(a,uint32(l4))=f
*_i32(a,uint32(l2))=e
*_i32(a,uint32(l5))=s
return s
c:if uint32(c-31)<9{goto m
}
x=int32(*_u16(a,uint32(k)+4))
y=int32(1)<<(uint(x)%32)
P=base.B2i32(uint32(c)<40)
if uint32(c)<40{goto n
}
r=o
o:if y&r!=0{goto p
}
*_u16(a,uint32(l+n<<1))=uint16(x)
z=int32(int64(r)|int64(y))
if uint32(c)<40{goto q
}
A=z
r:if uint32(c)<40{goto s
}
B=p
t:C=n+1
if C!=l7{n=C
o=A
p=B
goto f
}
goto l
k:c=q
k=b+24119744
goto c
j:c=g+3
k=b+24119736
goto c
i:c=g+2
k=b+24119728
goto c
h:c=g+1
k=b+24119720
goto c
m:h=e
i=f
goto b
n:r=p
goto o
p:h=e
i=f
goto b
q:A=o
goto r
s:B=z
goto t
}
func Fn16602(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,D,l,E,F,G,d,n,o,H,p,e,I,J,K,L int32
var q,r,s,f,N,O,P,t,g,u,b,Q,R,S,T,U int32
var V,h,v,w,W,x,i,X,Y,Z,aa,y,z,A,j,ab int32
var ac,ad,B,k,c int32
if l1<=0{goto d
}
if l0==0{goto d
}
if l2!=0{goto f
}
d:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9134275,1701,9140122)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
l=0
Fn17930(m,20,414,l,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 0
f:F= *_i32(a,uint32(l2)+44)
if F==0{goto b
}
G= *_i32(a,uint32(l2)+48)
if G!=0{goto b
}
d= *_i32(a,uint32(l2)+24)
n= *_i32(a,uint32(l2)+20)
o= *_i32(a,uint32(d+n<<2))
if o!=0{goto g
}
*_i32(a,uint32(l2)+40)=0
b:u=0
*_i32(a,uint32(l2)+48)=u
b=Fn18826(m,l1+1,9134275,1710)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b==0{c=u
goto c
}
if l1!=0{goto h
}
i:R=0
*_u8(a,uint32(l1+b))=uint8(R)
S=Fn17613(m,b,58,1,10658,l2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn18829(m,b,9134275,1720)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l2)+44)
if V!=0{goto e
}
h= *_i32(a,uint32(l2)+24)
v= *_i32(a,uint32(l2)+20)
w= *_i32(a,uint32(h+v<<2))
if w!=0{goto j
}
*_i32(a,uint32(l2)+40)=0
e:c=S
c:return c
a:return 0
g:H= *_i32(a,uint32(l2)+40)
if 0<H{goto k
}
l:q=0
*_i32(a,uint32(l2)+40)=q
r=n+1
s= *_i32(a,uint32(l2)+16)
if uint32(s)<=uint32(r){goto m
}
t=d
g=r
n: *_i32(a,uint32(l2)+20)=g
*_i32(a,uint32(t+g<<2))=0
goto b
k:p= *_i32(a,uint32(l2)+32)
e=1
*_i32(a,uint32(l2)+32)=p+e
I= *_i32(a,uint32(l2)+36)
J= *_i32(a,uint32(l2)+12)
K= *_i32(a,uint32(l2)+8)
L=int32(*_u16(a,uint32(J+(K-o)<<(uint(e)%32))))
*_u16(a,uint32(I+p<<(uint(e)%32)))=uint16(L)
goto l
m:f=Fn18723(m,d,s+32,4,9134275,1647)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if f==0{c=q
goto c
}
*_i32(a,uint32(l2)+24)=f
O= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=O+32
P= *_i32(a,uint32(l2)+20)
t=f
g=P+1
goto n
h:base.MemoryCopy(m,b,l0,l1)
goto i
j:W= *_i32(a,uint32(l2)+40)
if 0<W{goto o
}
p:y=0
*_i32(a,uint32(l2)+40)=y
z=v+1
A= *_i32(a,uint32(l2)+16)
if uint32(A)<=uint32(z){goto q
}
B=h
k=z
r: *_i32(a,uint32(l2)+20)=k
*_i32(a,uint32(B+k<<2))=0
goto e
o:x= *_i32(a,uint32(l2)+32)
i=1
*_i32(a,uint32(l2)+32)=x+i
X= *_i32(a,uint32(l2)+36)
Y= *_i32(a,uint32(l2)+12)
Z= *_i32(a,uint32(l2)+8)
aa=int32(*_u16(a,uint32(Y+(Z-w)<<(uint(i)%32))))
*_u16(a,uint32(X+x<<(uint(i)%32)))=uint16(aa)
goto p
q:j=Fn18723(m,h,A+32,4,9134275,1647)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if j==0{c=y
goto c
}
*_i32(a,uint32(l2)+24)=j
ac= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=ac+32
ad= *_i32(a,uint32(l2)+20)
B=j
k=ad+1
goto r
}
func Fn16604(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,G,f,H,n,o,I,g,p,q,J,r,s,t,u,i int32
var j,k,v,K,w,x,L,h,y,N,z,A,O,P,b,Q int32
var R,S,T,U,B,e,V,C,W,X,Y,D,Z,l,E,aa int32
var F,d int32
c=0
G=m.G0
f=G-16
m.G0=f
if l1==c{d=c
goto a
}
H= *_i32(a,uint32(l0)+1784)
n= *_i32(a,uint32(H)+16)
if n&196608==0{goto c
}
o= *_i32(a,uint32(l0)+608)
if o==0{goto c
}
I= *_i32(a,uint32(o)+12)
switch I-50380843{case 0:goto h
case 1:goto i
default:d=c
}
a:m.G0=f+16
return d
c:g= *_i32(a,uint32(l0)+4)
if l2==0{goto f
}
p=24119624
switch int32(uint32(n)>>16)&3-1{case 0:u=p
goto g
case 1:goto j
case 2:i=p
j=2
goto d
default:}
q= *_i32(a,uint32(l0)+2160)
if q==0{goto k
}
r=q
s=l0+2156
l:t= *_i32(a,uint32(s))
if t!=0{i=r
j=t
goto d
}
d=c
goto a
i:if l1!=24{d=c
goto a
}
goto c
h:if l1==23{goto c
}
d=c
goto a
f:x= *_i32(a,uint32(g)+980)
if x==0{d=c
goto a
}
L= *_i32(a,uint32(g)+976)
h=L+12
y=x
m:N=int32(*_u16(a,uint32(h+4)))
if l1!=N{goto n
}
A=8
O=l1<<(uint(A)%32)|int32(uint32(l1)>>(uint(A)%32))
*_u16(a,uint32(f)+14)=uint16(O)
P= *_i32(a,uint32(h))
b=0
o:Q=int32(*_u16(a,uint32(b)+uint32(_consts[139])))
if Q==l1{goto p
}
R=int32(*_u16(a,uint32(b)+uint32(_consts[140])))
if R==l1{goto q
}
S=int32(*_u16(a,uint32(b)+uint32(_consts[141])))
if S==l1{goto r
}
T=int32(*_u16(a,uint32(b)+uint32(_consts[142])))
if T==l1{goto s
}
U=int32(*_u16(a,uint32(b)+uint32(_consts[143])))
if U==l1{goto t
}
B=b+40
if B!=360{b=B
goto o
}
C=0
u:W=Fn16383(m,l0,131078,P,C,f+14)
a=m.M
X=m.ExcPending
if X!=0{goto v
}
if W==0{d=c
goto a
}
Y= *_i32(a,uint32(l0)+60)
if Y==0{goto e
}
D= *_i32(a,uint32(l0)+2164)
if D==0{goto e
}
Z= *_i32(a,uint32(l0)+2168)
l=Z
E=D
w:aa=int32(*_u16(a,uint32(l)))
if aa==l1{goto e
}
F=E-1
if F!=0{l=l+2
E=F
goto w
}
d=c
goto a
d:k=i
v=j
x:K=int32(*_u16(a,uint32(k)))
if K==l1{goto f
}
w=v-1
if w!=0{k=k+2
v=w
goto x
}
d=c
goto a
g:i=u
j=1
goto d
j:u=24119626
goto g
k:J= *_i32(a,uint32(g)+400)
r=J
s=g+396
goto l
n:z=y-1
if z!=0{h=h+40
y=z
goto m
}
d=c
goto a
b:V= *_i32(a,uint32(e))
C=V
goto u
p:e=b+24119712
goto b
q:e=b+24119720
goto b
r:e=b+24119728
goto b
s:e=b+24119736
goto b
t:e=b+24119744
goto b
v:return 0
e:d=1
goto a
}
func Fn16800(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,c,p,B,C,D,E,q,F,G,H,I,J,K,L,N int32
var O,r,P,s,d,g,f,Q,R,S,e,h,T,U,V,W int32
var X,Y,Z,i,aa,t,u,ab,v,ac,ad,ae,af,ag,ah,j int32
var ai,w,x,k,aj,y,ak,al,am,an,ao,l,ap,aq,z,ar int32
var as,at,au,av,aw,ax,n,ay,az,aA,o,aB,b int32
A=m.G0
c=A-16
m.G0=c
p=2
if l3!=0{b=p
goto b
}
B= *_i32(a,uint32(l0)+2096)
if B!=1{b=p
goto b
}
if l2!=128{goto c
}
C= *_i32(a,uint32(l0)+60)
if C!=0{goto c
}
D= *_i32(a,uint32(l0)+2284)
if D==0{goto c
}
E= *_i32(a,uint32(l0)+2436)
if E!=0{goto c
}
q=Fn16749(m,l0,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if uint32(q)<2{b=q
goto b
}
c:G=Fn18870(m,l1,5,2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto d
}
I=Fn18859(m,l1,2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto d
}
K=Fn18870(m,l1,1,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto d
}
N=Fn18859(m,l1,2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto d
}
r= *_i32(a,uint32(l0)+2112)
if r==0{goto j
}
P= *_i32(a,uint32(r))
s=P
k:if 0<s{goto l
}
m:ac=Fn18860(m,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto n
}
o:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9121362,506,8461488)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
j=0
Fn16899(m,l0,80,786691,j,j)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b=j
b:m.G0=c+16
return b
a:return 0
d:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9121362,488,8461488)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
o=0
Fn16899(m,l0,80,786691,o,o)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b=o
goto b
j:s= -1
goto k
l:d=0
p:g= *_i32(a,uint32(l0)+2112)
f=0
if g==f{e=f
goto e
}
if d<0{e=f
goto e
}
Q= *_i32(a,uint32(g))
if Q<=d{e=f
goto e
}
R= *_i32(a,uint32(g)+4)
S= *_i32(a,uint32(R+d<<2))
e=S
e:h=Fn19090(m,e,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if h<=0{goto f
}
U=Fn18857(m,l1,h,c+12,2)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto f
}
W=Fn19090(m,e,c+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==h{goto q
}
f:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9121362,500,8461488)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
i=0
Fn16899(m,l0,80,786691,i,i)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b=i
goto b
q:t=d+1
u= *_i32(a,uint32(l0)+2112)
if u==0{goto r
}
ab= *_i32(a,uint32(u))
v=ab
s:if t<v{d=t
goto p
}
goto m
r:v= -1
goto s
t:w= *_i32(a,uint32(l0)+2116)
if w==0{goto g
}
x=0
k=Fn19976(m,w,x)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if k<0{goto u
}
y=520
ak=Fn18855(m,l1,k,c+8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{l=y
goto h
}
am= *_i32(a,uint32(l0)+2116)
an=Fn19976(m,am,c+8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==k{goto g
}
l=y
h:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9121362,l,8461488)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
z=0
Fn16899(m,l0,80,786691,z,z)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b=x
goto b
n:ae=Fn18859(m,l1,2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto t
}
goto o
g:as=Fn18860(m,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto v
}
i:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9121362,525,8461488)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
n=0
Fn16899(m,l0,80,786691,n,n)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b=n
goto b
u:l=514
goto h
v:au=Fn18860(m,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{b=1
goto b
}
goto i
goto i
}
func Fn16923(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,B,C,D,h,E,F,G,H,I,i,J,j,k,l int32
var c,K,L,N,O,n,P,d,Q,R,o,p,q,S,T,U int32
var V,r,W,e,s,X,Y,Z,aa,t,ab,u,ac,f,ad,v int32
var ae,af,w,ag,ah,x,ai,y,aj,ak,z,al,am,an,A,ao int32
g= *_i32(a,uint32(l0)+4)
b=Fn16404(m,l0,l1,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if b==0{goto g
}
F=Fn16617(m,l0,b,65539,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto h
}
if l0==0{goto e
}
j= *_i32(a,uint32(l0)+1004)
if j!=0{c=j
goto f
}
k= *_i32(a,uint32(l0)+4)
if k==0{goto e
}
l= *_i32(a,uint32(k)+12)
if l!=0{c=l
goto f
}
e:c=0
f:K=Fn19446(m,c,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<0{goto i
}
d= *_i32(a,uint32(l0)+12)
Q= *_i32(a,uint32(d)+116)
R= *_i32(a,uint32(Q)+40)
o=R&8
if o!=0{goto b
}
p= *_i32(a,uint32(d))
if p<772{goto b
}
if p==65536{goto b
}
q= *_i32(a,uint32(l0)+608)
if q==0{goto b
}
S= *_i32(a,uint32(q)+12)
T= *_i32(a,uint32(b)+12)
if S==T{goto b
}
Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9121391,1672,8889444)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
r=0
Fn16899(m,l0,47,261,r,r)
a=m.M
W=m.ExcPending
if W==0{return 0
}
a:return 0
g:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9121391,1649,8889444)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h=0
Fn16899(m,l0,47,248,h,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 0
h:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9121391,1657,8889444)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
i=0
Fn16899(m,l0,47,261,i,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return 0
i:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9121391,1665,8889444)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
n=0
Fn16899(m,l0,47,261,n,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return 0
b:e= *_i32(a,uint32(l0)+1896)
s= *_i32(a,uint32(e)+716)
if s!=0{goto j
}
k:Y= *_i32(a,uint32(l0)+952)
if Y==0{goto c
}
Z= *_i32(a,uint32(e)+720)
aa= *_i32(a,uint32(b)+12)
if Z==aa{goto c
}
if o!=0{goto d
}
t= *_i32(a,uint32(d))
if t<772{goto d
}
if t==65536{goto d
}
ab= *_i32(a,uint32(b)+52)
u=ab&255
if uint32(u)<=14{goto l
}
f=0
m:ad= *_i32(a,uint32(l0)+1896)
v= *_i32(a,uint32(ad)+716)
if v==0{goto n
}
if f!=0{goto o
}
p:Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9121391,1698,8889444)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
z=0
Fn16899(m,l0,47,218,z,z)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
return 0
j:X= *_i32(a,uint32(s)+12)
*_i32(a,uint32(e)+720)=X
goto k
c: *_i32(a,uint32(l0)+608)=b
return 1
d:Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9121391,1707,8889444)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
A=0
Fn16899(m,l0,47,197,A,A)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
return 0
l:ac= *_i32(a,uint32(g+u<<2)+840)
f=ac
goto m
n:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9121391,1688,8889444)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
w=0
Fn16899(m,l0,80,786691,w,w)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return 0
o:ah= *_i32(a,uint32(v)+52)
x=ah&255
if uint32(x)<=14{goto q
}
y=0
r:if y==f{goto c
}
goto p
q:ai= *_i32(a,uint32(g+x<<2)+840)
y=ai
goto r
}
func Fn17083(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var p,b,d,q,r,g,s,t,u,v,w,x,y,z,A,e int32
var B,C,h,D,E,F,i,G,H,j,I,c,J,K,k,L int32
var N,O,P,l,Q,R,S,T,U,V,W,X,n,Y,o,f int32
p=m.G0
b=p-16
m.G0=b
d= *_i32(a,uint32(l5))
*_i32(a,uint32(b))=d
if l6<=0{goto f
}
if l10==0{goto g
}
v=int32(*_u8(a,uint32(l10)))
if v!=0{goto h
}
e=Fn17043(m,b,b+4,b+12,b+8,l6)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l10)+4)=e
C=1
*_u8(a,uint32(l10))=uint8(C)
h= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l10)+8)=h
D= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l10)+16)=D
E= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l10)+12)=E
F= *_i32(a,uint32(b))
i=F-d
*_i32(a,uint32(l10)+20)=i
if e&129!=0{c=e
goto b
}
if h+i<=l6{c=e
goto b
}
Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9133343,1219,8762687)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j=0
Fn17930(m,13,155,j,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
i:o=0
*_u8(a,uint32(l10))=uint8(o)
f=o
c:m.G0=b+16
return f
d:if l10!=0{goto i
}
f=0
goto c
f:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9133343,1196,8762687)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
Fn17930(m,13,224,g,g)
a=m.M
s=m.ExcPending
if s==0{goto d
}
a:return 0
b:if c&128!=0{goto j
}
if l7<0{goto e
}
N= *_i32(a,uint32(b)+12)
if N==l7{goto k
}
l:if l9==0{goto m
}
f= -1
goto c
g:t=Fn17043(m,b,b+4,b+12,b+8,l6)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=t
goto b
h:w= *_i32(a,uint32(l10)+8)
*_i32(a,uint32(b)+4)=w
x= *_i32(a,uint32(l10)+16)
*_i32(a,uint32(b)+8)=x
y= *_i32(a,uint32(l10)+12)
*_i32(a,uint32(b)+12)=y
z= *_i32(a,uint32(l10)+20)
*_i32(a,uint32(b))=d+z
A= *_i32(a,uint32(l10)+4)
c=A
goto b
j:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9133343,1226,8762687)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
k=0
Fn17930(m,13,102,k,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
m:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9133343,1236,8762687)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
n=0
Fn17930(m,13,168,n,n)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto d
e:l=c&1
if l!=0{goto n
}
o:if l3!=0{goto p
}
q:if l4!=0{goto r
}
s:if l0!=0{goto t
}
u:if l2!=0{goto v
}
w:if l1!=0{goto x
}
y:V= *_i32(a,uint32(b))
*_i32(a,uint32(l5))=V
f=1
goto c
z:if l10==0{goto e
}
P=0
*_u8(a,uint32(l10))=uint8(P)
goto e
k:O= *_i32(a,uint32(b)+8)
if l8==O{goto z
}
goto l
n:Q= *_i32(a,uint32(b))
*_i32(a,uint32(b)+4)=l6+d-Q
goto o
p: *_u8(a,uint32(l3))=uint8(l)
goto q
r:R=c&32
*_u8(a,uint32(l4))=uint8(R)
goto s
t:S= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0))=S
goto u
v:T= *_i32(a,uint32(b)+8)
*_u8(a,uint32(l2))=uint8(T)
goto w
x:U= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1))=U
goto y
}
func Fn18137(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,dI,dJ,dK,j,C,D,E,dL,br,dM,F,q,bs,bt,bu int32
var G,bv,bw,H,I,bx,by,J,K,bz,L,N,bA,O,P,bB int32
var bC,bD,bE,bF,bG,bH,bI,dN,Q,bJ,bK,R,bL,S,T,bM int32
var U,V,bN,W,X,bO,bP,Y,dO,dP,bQ,dQ,h,Z,aa,ab int32
var dR,bR,dS,ac,r,bS,bT,bU,ad,bV,bW,ae,af,bX,bY,ag int32
var ah,bZ,ai,aj,b0,ak,al,b1,b2,b3,b4,b5,b6,b7,b8,dT int32
var am,b9,ca,an,cb,ao,ap,cc,aq,ar,cd,as,at,ce,cf,au int32
var dU,dV,av,dW,k,aw,ax,ay,dX,cg,dY,az,s,ch,ci,cj int32
var aA,ck,cl,aB,aC,cm,cn,aD,aE,co,aF,aG,cp,aH,aI,cq int32
var cr,cs,ct,cu,cv,cw,cx,dZ,aJ,cy,cz,aK,cA,aL,aM,cB int32
var aN,aO,cC,aP,aQ,cD,cE,aR,d0,d1,cF,d2,i,d3,d,d4 int32
var d5,g,d6,c,d7,cG,d8,d9,cH,ea,eb,ec,ed,cI,ee,cJ int32
var ef,eg,cK,cL,eh,ei,ej,ek,el,em,en,cM,eo,ep,eq,er int32
var es,et,eu,cN,aS,t,ev,l,cO,cP,cQ,ew,ex,aT,aU,cR int32
var cS,cT,cU,cV,u,v,cW,cX,aV,w,ey,n,cY,cZ,c0,ez int32
var eA,aW,aX,c1,c2,c3,c4,c5,x,y,eB,eC,c6,eD,o,aY int32
var aZ,a0,eE,c7,eF,a1,z,c8,c9,da,a2,db,dc,a3,a4,dd int32
var de,a5,a6,df,a7,a8,dg,a9,ba,dh,di,dj,dk,dl,dm,dn int32
var do,eG,bb,dp,dq,bc,dr,bd,be,ds,bf,bg,dt,bh,bi,du int32
var dv,bj,dw,eH,dx,dy,b,e,f,eI,dz,eJ,dA,bk,eK,A int32
var dB,B,bl,bm,dC,dD,eL,eM,bn,bo,bp,dE,eN,eO,bq,eP int32
var eQ,dF,dG,eR,dH,eS int32
_=eu
p=0
dI=m.G0
dJ=m.G4
if dI-dJ<65536{goto r
}
dK=m.G0
m.G0=dK-32
j= *_i32(a,uint32(l2)+8)
C=0
D= *_i32(a,uint32(j)+4)
E=D-1
dL=int32(*_u8(a,uint32(j)+16))
if dL&4!=0{goto s
}
if D==0{goto t
}
dN= *_i32(a,uint32(j))
Q= *_i32(a,uint32(dN+E<<2))
bJ=0
bK=16
R=int32(uint32(Q)>>(uint(bK)%32))
if R!=0{goto u
}
bL=bJ
v:if R!=0{goto w
}
S=Q
x:T=int32(uint32(S)>>8)
if T!=0{goto y
}
bM=0
z:if T!=0{goto A
}
U=S
B:V=int32(uint32(U)>>4)
if V!=0{goto C
}
bN=0
D:if V!=0{goto E
}
W=U
F:X=int32(uint32(W)>>2)
if X!=0{goto G
}
bO=0
H:if X!=0{goto I
}
bP=W
J:Y=E<<5|base.B2i32(Q!=bJ)|bL|bM|bN|bO+base.B2i32(1<uint32(bP))
h:if 10001<=Y{goto K
}
h= *_i32(a,uint32(l2)+12)
if h==0{goto i
}
Z=0
aa= *_i32(a,uint32(h)+4)
ab=aa-1
dR=int32(*_u8(a,uint32(h)+16))
if dR&4!=0{goto L
}
if aa==0{goto M
}
dT= *_i32(a,uint32(h))
am= *_i32(a,uint32(dT+ab<<2))
b9=0
ca=16
an=int32(uint32(am)>>(uint(ca)%32))
if an!=0{goto N
}
cb=b9
O:if an!=0{goto P
}
ao=am
Q:ap=int32(uint32(ao)>>8)
if ap!=0{goto R
}
cc=0
S:if ap!=0{goto T
}
aq=ao
U:ar=int32(uint32(aq)>>4)
if ar!=0{goto V
}
cd=0
W:if ar!=0{goto X
}
as=aq
Y:at=int32(uint32(as)>>2)
if at!=0{goto Z
}
ce=0
aa:if at!=0{goto ab
}
cf=as
ac:au=ab<<5|base.B2i32(am!=b9)|cb|cc|cd|ce+base.B2i32(1<uint32(cf))
j:if au<10001{goto i
}
Fn17928(m)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
Fn17929(m,9118804,54,8413568)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
av=0
Fn17930(m,5,130,av,av)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
dy=av
ad:b=dy
e=p
f= -1
b:Fn17314(m,e)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
if b!=0{goto ae
}
k:Fn17285(m,b)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
dH=f
af:eS=m.G0
m.G0=eS+32
return dH
r:base.Wasm_trap_unreachable()
for{}
s:br= *_i32(a,uint32(j)+8)
if 0<br{goto ag
}
bH=C
ah:if D!=0{goto ai
}
bI=0
aj:Y=bI
goto h
ag:dM= *_i32(a,uint32(j))
F=dM
q=E
bs=C
bt=br
bu=C
ak:if q!=0{goto al
}
G= -1
am:bv=0
bw=16
H= *_i32(a,uint32(F))
I=int32(uint32(H)>>(uint(bw)%32))
if I!=0{goto an
}
bx=bv
ao:by=0
if I!=0{goto ap
}
J=H
aq:K=int32(uint32(J)>>8)
if K!=0{goto ar
}
bz=by
as:if K!=0{goto at
}
L=J
au:N=int32(uint32(L)>>4)
if N!=0{goto av
}
bA=0
aw:if N!=0{goto ax
}
O=L
ay:P=int32(uint32(O)>>2)
if P!=0{goto az
}
bB=0
aA:if P!=0{goto aB
}
bC=O
aC:if q!=0{goto aD
}
bD=bx|base.B2i32(H!=by)|bz|bA|bB+base.B2i32(1<uint32(bC))
aE:bE=(G^-1)&32+bs+bD
bF=1
bG=bt-bF
if bG!=0{F=F+4
q=q-bF
bs=bE
bt=bG
bu=G
goto ak
}
bH=bE
goto ah
al:G=bu
goto am
an:bx=bw
goto ao
ap:J=I
goto aq
ar:bz=8
goto as
at:L=K
goto au
av:bA=4
goto aw
ax:O=N
goto ay
az:bB=2
goto aA
aB:bC=P
goto aC
aD:bD=bv
goto aE
ai:bI=bH
goto aj
t:Y=0
goto h
u:bL=bK
goto v
w:S=R
goto x
y:bM=8
goto z
A:U=T
goto B
C:bN=4
goto D
E:W=V
goto F
G:bO=2
goto H
I:bP=X
goto J
K:Fn17928(m)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
Fn17929(m,9118804,48,8413568)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
bQ=0
Fn17930(m,5,103,bQ,bQ)
a=m.M
dQ=m.ExcPending
if dQ==0{dy=p
goto ad
}
a:return 0
i:k= *_i32(a,uint32(l2)+8)
aw=0
ax= *_i32(a,uint32(k)+4)
ay=ax-1
dX=int32(*_u8(a,uint32(k)+16))
if dX&4!=0{goto aF
}
if ax==0{goto aG
}
dZ= *_i32(a,uint32(k))
aJ= *_i32(a,uint32(dZ+ay<<2))
cy=0
cz=16
aK=int32(uint32(aJ)>>(uint(cz)%32))
if aK!=0{goto aH
}
cA=cy
aI:if aK!=0{goto aJ
}
aL=aJ
aK:aM=int32(uint32(aL)>>8)
if aM!=0{goto aL
}
cB=0
aM:if aM!=0{goto aN
}
aN=aL
aO:aO=int32(uint32(aN)>>4)
if aO!=0{goto aP
}
cC=0
aQ:if aO!=0{goto aR
}
aP=aN
aS:aQ=int32(uint32(aP)>>2)
if aQ!=0{goto aT
}
cD=0
aU:if aQ!=0{goto aV
}
cE=aP
aW:aR=ay<<5|base.B2i32(aJ!=cy)|cA|cB|cC|cD+base.B2i32(1<uint32(cE))
l:if aR<=511{goto aX
}
i= -1
d3= *_i32(a,uint32(l2)+96)
d=Fn17281(m,d3)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if d==0{goto aY
}
Fn17286(m,d)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
g=Fn17288(m,d)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
c=Fn17288(m,d)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if c==0{goto aZ
}
cG= *_i32(a,uint32(l2)+72)
if cG==0{goto a0
}
eb=int32(*_u8(a,uint32(l2)+76))
if eb&1!=0{goto a1
}
cK=p
cL=cG
a2:eh= *_i32(a,uint32(l2)+8)
ei= *_i32(a,uint32(l2)+100)
ej= *_i32(a,uint32(ei)+12)
ek=m.T0[ej].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l2,c,l1,cL,eh,d,cK)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
if ek==0{goto a3
}
ep= *_i32(a,uint32(l2)+8)
eq=Fn17312(m,g,ep)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if eq==0{goto e
}
es=Fn17398(m,g,1)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if es==0{goto e
}
eu=24142280
if c==0{goto a4
}
aS= *_i32(a,uint32(c)+12)
if aS!=0{goto a5
}
t=1
a6:ev= *(*int32)(unsafe.Add(a,_consts[144]))
if aS!=ev{u=t
goto c
}
l= *_i32(a,uint32(c)+4)
cO= *(*int32)(unsafe.Add(a,_consts[145]))
if cO<l{u=t
goto c
}
if aS!=0{goto a7
}
cP= -1
a8:if l<cO{goto m
}
if l<=0{goto a9
}
cQ=l<<2-4
ew= *_i32(a,uint32(c))
ex= *(*int32)(unsafe.Add(a,_consts[146]))
aT=cQ+ew
aU=ex+cQ
cR=l+1
ba:cS= *_i32(a,uint32(aT))
cT= *_i32(a,uint32(aU))
if uint32(cT)<uint32(cS){u=t
goto c
}
if uint32(cS)<uint32(cT){goto m
}
cU=4
cV=cR-1
if 2<=cV{aT=aT-cU
aU=aU-cU
cR=cV
goto ba
}
v=0
f:if v<=0{goto e
}
if g!=0{goto bb
}
cW=0
bc:if cW==0{goto bd
}
aV= *_i32(a,uint32(c)+12)
if aV!=0{goto be
}
w=1
bf:ey= *_i32(a,uint32(g)+12)
if aV!=ey{x=w
goto d
}
n= *_i32(a,uint32(c)+4)
cY= *_i32(a,uint32(g)+4)
if cY<n{x=w
goto d
}
if aV!=0{goto bg
}
cZ= -1
bh:if n<cY{goto n
}
if n<=0{goto bi
}
c0=n<<2-4
ez= *_i32(a,uint32(c))
eA= *_i32(a,uint32(g))
aW=c0+ez
aX=eA+c0
c1=n+1
bj:c2= *_i32(a,uint32(aW))
c3= *_i32(a,uint32(aX))
if uint32(c3)<uint32(c2){x=w
goto d
}
if uint32(c2)<uint32(c3){goto n
}
c4=4
c5=c1-1
if 2<=c5{aW=aW-c4
aX=aX-c4
c1=c5
goto bj
}
y=0
g:if y!=0{goto bk
}
e:Fn17928(m)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
Fn17929(m,9118804,97,8413568)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
c6=0
Fn17930(m,5,128,c6,c6)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
b=d
e=c
f=i
goto b
L:bR= *_i32(a,uint32(h)+8)
if 0<bR{goto bl
}
b7=Z
bm:if aa!=0{goto bn
}
b8=0
bo:au=b8
goto j
bl:dS= *_i32(a,uint32(h))
ac=dS
r=ab
bS=Z
bT=bR
bU=Z
bp:if r!=0{goto bq
}
ad= -1
br:bV=0
bW=16
ae= *_i32(a,uint32(ac))
af=int32(uint32(ae)>>(uint(bW)%32))
if af!=0{goto bs
}
bX=bV
bt:bY=0
if af!=0{goto bu
}
ag=ae
bv:ah=int32(uint32(ag)>>8)
if ah!=0{goto bw
}
bZ=bY
bx:if ah!=0{goto by
}
ai=ag
bz:aj=int32(uint32(ai)>>4)
if aj!=0{goto bA
}
b0=0
bB:if aj!=0{goto bC
}
ak=ai
bD:al=int32(uint32(ak)>>2)
if al!=0{goto bE
}
b1=0
bF:if al!=0{goto bG
}
b2=ak
bH:if r!=0{goto bI
}
b3=bX|base.B2i32(ae!=bY)|bZ|b0|b1+base.B2i32(1<uint32(b2))
bJ:b4=(ad^-1)&32+bS+b3
b5=1
b6=bT-b5
if b6!=0{ac=ac+4
r=r-b5
bS=b4
bT=b6
bU=ad
goto bp
}
b7=b4
goto bm
bq:ad=bU
goto br
bs:bX=bW
goto bt
bu:ag=af
goto bv
bw:bZ=8
goto bx
by:ai=ah
goto bz
bA:b0=4
goto bB
bC:ak=aj
goto bD
bE:b1=2
goto bF
bG:b2=al
goto bH
bI:b3=bV
goto bJ
bn:b8=b7
goto bo
M:au=0
goto j
N:cb=ca
goto O
P:ao=an
goto Q
R:cc=8
goto S
T:aq=ap
goto U
V:cd=4
goto W
X:as=ar
goto Y
Z:ce=2
goto aa
ab:cf=at
goto ac
aF:cg= *_i32(a,uint32(k)+8)
if 0<cg{goto bK
}
cw=aw
bL:if ax!=0{goto bM
}
cx=0
bN:aR=cx
goto l
bK:dY= *_i32(a,uint32(k))
az=dY
s=ay
ch=aw
ci=cg
cj=aw
bO:if s!=0{goto bP
}
aA= -1
bQ:ck=0
cl=16
aB= *_i32(a,uint32(az))
aC=int32(uint32(aB)>>(uint(cl)%32))
if aC!=0{goto bR
}
cm=ck
bS:cn=0
if aC!=0{goto bT
}
aD=aB
bU:aE=int32(uint32(aD)>>8)
if aE!=0{goto bV
}
co=cn
bW:if aE!=0{goto bX
}
aF=aD
bY:aG=int32(uint32(aF)>>4)
if aG!=0{goto bZ
}
cp=0
b0:if aG!=0{goto b1
}
aH=aF
b2:aI=int32(uint32(aH)>>2)
if aI!=0{goto b3
}
cq=0
b4:if aI!=0{goto b5
}
cr=aH
b6:if s!=0{goto b7
}
cs=cm|base.B2i32(aB!=cn)|co|cp|cq+base.B2i32(1<uint32(cr))
b8:ct=(aA^-1)&32+ch+cs
cu=1
cv=ci-cu
if cv!=0{az=az+4
s=s-cu
ch=ct
ci=cv
cj=aA
goto bO
}
cw=ct
goto bL
bP:aA=cj
goto bQ
bR:cm=cl
goto bS
bT:aD=aC
goto bU
bV:co=8
goto bW
bX:aF=aE
goto bY
bZ:cp=4
goto b0
b1:aH=aG
goto b2
b3:cq=2
goto b4
b5:cr=aI
goto b6
b7:cs=ck
goto b8
bM:cx=cw
goto bN
aG:aR=0
goto l
aH:cA=cz
goto aI
aJ:aL=aK
goto aK
aL:cB=8
goto aM
aN:aN=aM
goto aO
aP:cC=4
goto aQ
aR:aP=aO
goto aS
aT:cD=2
goto aU
aV:cE=aQ
goto aW
aX:Fn17928(m)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
Fn17929(m,9118804,59,8413568)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
cF=0
Fn17930(m,5,126,cF,cF)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
dH=0
goto af
aY:b=0
e=p
f=i
goto b
aZ:b=d
e=0
f=i
goto b
a0:Fn17928(m)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
Fn17929(m,9118804,73,8413568)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
cH=0
Fn17930(m,5,100,cH,cH)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
b=d
e=c
f=i
goto b
a1:ec= *_i32(a,uint32(l2)+104)
ed= *_i32(a,uint32(l2)+8)
cI=Fn17376(m,l2+80,ec,ed,d)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
cJ= *_i32(a,uint32(l2)+72)
ef= *_i32(a,uint32(cJ)+16)
*_i32(a,uint32(cJ)+16)=ef|4
if cI==0{b=d
e=c
f=i
goto b
}
eg= *_i32(a,uint32(l2)+72)
cK=cI
cL=eg
goto a2
a3:Fn17928(m)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
Fn17929(m,9118804,88,8413568)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
cM=0
Fn17930(m,5,524291,cM,cM)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
b=d
e=c
f=i
goto b
bk:o= *_i32(a,uint32(l2)+8)
aY=0
aZ= *_i32(a,uint32(o)+4)
a0=aZ-1
eE=int32(*_u8(a,uint32(o)+16))
if eE&4!=0{goto b9
}
if aZ==0{goto ca
}
eG= *_i32(a,uint32(o))
bb= *_i32(a,uint32(eG+a0<<2))
dp=0
dq=16
bc=int32(uint32(bb)>>(uint(dq)%32))
if bc!=0{goto cb
}
dr=dp
cc:if bc!=0{goto cd
}
bd=bb
ce:be=int32(uint32(bd)>>8)
if be!=0{goto cf
}
ds=0
cg:if be!=0{goto ch
}
bf=bd
ci:bg=int32(uint32(bf)>>4)
if bg!=0{goto cj
}
dt=0
ck:if bg!=0{goto cl
}
bh=bf
cm:bi=int32(uint32(bh)>>2)
if bi!=0{goto cn
}
du=0
co:if bi!=0{goto cp
}
dv=bh
cq:bj=a0<<5|base.B2i32(bb!=dp)|dr|ds|dt|du+base.B2i32(1<uint32(dv))
o:dw=base.I32_div_s(bj+7,int32(8))
if dw<0{goto cr
}
eH=Fn17320(m,c,l0,dw,0,1)
a=m.M
dx=eH
cs:b=d
e=c
f=dx
goto b
a4:if c!=0{goto ct
}
cN=1
cu:v=cN
goto f
ct:cN= -1
goto cu
a5:t= -1
goto a6
c:v=u
goto f
a7:cP=1
goto a8
m:u=cP
goto c
a9:v=0
goto f
bb:cW=c
goto bc
bd:if c!=0{goto cv
}
cX=base.B2i32(g!=0)
cw:y=cX
goto g
cv:cX= -1
goto cw
be:w= -1
goto bf
d:y=x
goto g
bg:cZ=1
goto bh
n:x=cZ
goto d
bi:y=0
goto g
b9:c7= *_i32(a,uint32(o)+8)
if 0<c7{goto cx
}
dn=aY
cy:if aZ!=0{goto cz
}
do=0
cA:bj=do
goto o
cx:eF= *_i32(a,uint32(o))
a1=eF
z=a0
c8=aY
c9=c7
da=aY
cB:if z!=0{goto cC
}
a2= -1
cD:db=0
dc=16
a3= *_i32(a,uint32(a1))
a4=int32(uint32(a3)>>(uint(dc)%32))
if a4!=0{goto cE
}
dd=db
cF:de=0
if a4!=0{goto cG
}
a5=a3
cH:a6=int32(uint32(a5)>>8)
if a6!=0{goto cI
}
df=de
cJ:if a6!=0{goto cK
}
a7=a5
cL:a8=int32(uint32(a7)>>4)
if a8!=0{goto cM
}
dg=0
cN:if a8!=0{goto cO
}
a9=a7
cP:ba=int32(uint32(a9)>>2)
if ba!=0{goto cQ
}
dh=0
cR:if ba!=0{goto cS
}
di=a9
cT:if z!=0{goto cU
}
dj=dd|base.B2i32(a3!=de)|df|dg|dh+base.B2i32(1<uint32(di))
cV:dk=(a2^-1)&32+c8+dj
dl=1
dm=c9-dl
if dm!=0{a1=a1+4
z=z-dl
c8=dk
c9=dm
da=a2
goto cB
}
dn=dk
goto cy
cC:a2=da
goto cD
cE:dd=dc
goto cF
cG:a5=a4
goto cH
cI:df=8
goto cJ
cK:a7=a6
goto cL
cM:dg=4
goto cN
cO:a9=a8
goto cP
cQ:dh=2
goto cR
cS:di=ba
goto cT
cU:dj=db
goto cV
cz:do=dn
goto cA
ca:bj=0
goto o
cb:dr=dq
goto cc
cd:bd=bc
goto ce
cf:ds=8
goto cg
ch:bf=be
goto ci
cj:dt=4
goto ck
cl:bh=bg
goto cm
cn:du=2
goto co
cp:dv=bi
goto cq
cr:dx= -1
goto cs
ae:dz= *_i32(a,uint32(b)+36)
if dz!=0{goto cW
}
eJ= *_i32(a,uint32(b)+24)
dA=eJ-1
*_i32(a,uint32(b)+24)=dA
bk= *_i32(a,uint32(b)+32)
eK= *_i32(a,uint32(b)+20)
A= *_i32(a,uint32(eK+dA<<2))
if uint32(bk)<=uint32(A){goto p
}
dB= *_i32(a,uint32(b)+12)
B=bk-A
*_i32(a,uint32(b)+12)=dB-B
bl=1
bm=(dB-bl)&15
if B&bl==0{bn=B
bo=bm
goto q
}
dC=1
dD=B-dC
if bm!=0{bn=dD
bo=bm-dC
goto q
}
eL= *_i32(a,uint32(b)+4)
eM= *_i32(a,uint32(eL)+320)
*_i32(a,uint32(b)+4)=eM
bn=dD
bo=15
q:if bk==A+bl{goto p
}
bp=bo
dE=bn
cX:if bp==0{goto cY
}
bq=bp-1
cZ:if bq!=0{goto c0
}
eP= *_i32(a,uint32(b)+4)
eQ= *_i32(a,uint32(eP)+320)
*_i32(a,uint32(b)+4)=eQ
dF=15
c1:dG=dE-2
if dG!=0{bp=dF
dE=dG
goto cX
}
p: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=A
goto k
cW: *_i32(a,uint32(b)+36)=dz-1
goto k
cY:eN= *_i32(a,uint32(b)+4)
eO= *_i32(a,uint32(eN)+320)
*_i32(a,uint32(b)+4)=eO
bq=15
goto cZ
c0:dF=bq-1
goto c1
}
func Fn18895(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,q,r,e,s,b,t,u,f,v,w,x,y,z,A,g int32
var B,C,D,E,h,F,G,i,H,I,J,j,K,L,N,O int32
var P,Q,k,R,S,T,l,U,V,W,n,X int32
var o,p int64
var c float64
if l1!=0{goto c
}
d=0
d:if d==0{goto e
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto f
}
w= *_i32(a,uint32(l0)+4)
switch w-1{case 0:goto g
case 1:goto h
case 2:goto i
default:}
Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9123201,469,9407402)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
n=0
Fn17930(m,15,129,n,n)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
return 0
c:d=l0
goto d
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9123201,396,9407402)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=0
Fn17930(m,15,786690,e,e)
a=m.M
s=m.ExcPending
if s==0{return 0
}
a:return 0
f:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9123201,401,9407402)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
Fn17930(m,15,786690,f,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
i:O= *_i32(a,uint32(l0)+12)
if O==8{goto j
}
Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9123201,465,9407402)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
l=0
Fn17930(m,15,130,l,l)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return 0
h:E= *_i32(a,uint32(l0)+12)
switch E-4{case 0:goto k
default:case 4:goto l
}
L=Fn18896(m,l0,l1,4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return L
g:x= *_i32(a,uint32(l0)+12)
switch x-4{case 0:goto m
default:case 4:goto n
}
C=Fn18896(m,l0,l1,4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return C
n:o= *_i64(a,uint32(b))
if uint64(o+2147483648)<=4294967295{goto o
}
Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9123201,419,9407402)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=0
Fn17930(m,15,126,g,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
m:y= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=y
return 1
o: *_u32(a,uint32(l1))=uint32(o)
return 1
l:p= *_i64(a,uint32(b))
if uint64(p)<=2147483647{goto p
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9123201,445,9407402)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j=0
Fn17930(m,15,126,j,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return 0
k:h= *_i32(a,uint32(b))
if 0<=h{goto q
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9123201,437,9407402)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
Fn17930(m,15,126,i,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
q: *_i32(a,uint32(l1))=h
return 1
p: *_u32(a,uint32(l1))=uint32(p)
return 1
j:c= *_f64(a,uint32(b))
if base.F64_ge(c,float64(-2.147483648e+09))==0{goto b
}
if base.F64_le(c,float64(2.147483647e+09))==0{goto b
}
if base.F64_ne(c,base.F64_trunc(c))==0{*_i32(a,uint32(l1))=base.I32_trunc_sat_f64_s(c)
return 1
}
b:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9123201,462,9407402)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
k=0
Fn17930(m,15,126,k,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return 0
}
func Fn19156(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,p,e,z,f,c,A,B,C,q,D,E,F,r,G,H int32
var I,s,t,J,K,u,L,N,i,v,b,O,P,Q,w,R int32
var S,T,U,V,W,X,d,Y,Z,aa,ab,ac,ad,ae,g,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,x,ap,aq,ar,j,k,l int32
var as,at,y,au,av,aw,ax,n,h,ay,az,aA,aB,aC,aD int32
_,_=U,Z
o=0
p= *_i32(a,uint32(l0))
if p==o{goto g
}
h:if l2!=0{goto i
}
f=149
j:if f== -1{goto k
}
v=0
b=Fn19174(m,v,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if b==0{goto l
}
S=Fn19199(m,b,26)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto m
}
U=Fn17932(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn19057(m,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d=Fn18049(m,0,W,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn17933(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if d!=0{goto n
}
ad=Fn18481(m,f,l3,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
g=ad
o:if g==0{goto p
}
af= *_i32(a,uint32(b)+20)
ag= *_i32(a,uint32(af)+4)
ah= *_i32(a,uint32(ag)+4)
Fn17140(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+20)
ak= *_i32(a,uint32(aj)+4)
*_i32(a,uint32(ak)+4)=g
al= *_i32(a,uint32(b)+20)
am= *_i32(a,uint32(al)+4)
an= *_i32(a,uint32(am)+8)
Fn17052(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
x=Fn19159(m,g,24338684,l4,-1,l1,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+20)
ar= *_i32(a,uint32(aq)+4)
*_i32(a,uint32(ar)+8)=x
if x!=0{goto q
}
j=131
k=d
l=103
b:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9132852,j,8430575)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
y=0
Fn17930(m,35,l,y,y)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn19175(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn18028(m,k)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
n=0
c:h=n
r:if h==0{goto d
}
ay= *_i32(a,uint32(l0))
az=Fn19448(m,ay,h)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{goto d
}
return 1
e:return 0
g:e=Fn19435(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e!=0{goto s
}
t: *_i32(a,uint32(l0))=e
if e==0{goto e
}
goto h
a:return 0
s: *_i32(a,uint32(e)+24)=11797
goto t
d:if p==0{goto u
}
v:Fn19175(m,h)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto e
i:f=l2
goto j
k:c=Fn17099(m,24339304)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c==0{goto w
}
E=Fn19055(m,21)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(c)+16)=E
r=Fn17054(m,4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(c)+20)=r
if r==0{goto x
}
H=Fn17060(m,l1,24338684,c+20)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{i=c
goto f
}
s=64
t=100
y:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9132852,s,9143983)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
u=0
Fn17930(m,35,t,u,u)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn19175(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i=0
f:h=i
goto r
w:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9132852,54,9143983)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
q=0
Fn17930(m,35,524301,q,q)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=0
goto f
x:s=59
t=524301
goto y
l:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9132852,104,8430575)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
w=0
Fn17930(m,35,524301,w,w)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
n=0
goto c
q:Fn18028(m,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
n=b
goto c
m:j=108
k=o
l=120
goto b
n:ab=Fn17542(m,d,l3,-1,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
g=ab
goto o
p:j=123
k=d
l=524301
goto b
u:aB= *_i32(a,uint32(l0))
Fn19439(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(l0))=0
goto v
}
func Fn19615(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var N,b,h,O,i,c,P,Q,R,l,w,S,T,n,x,U int32
var o,f,V,W,y,z,X,Y,A,B,Z,j,d,aa,ab,ac int32
var p,C,ad,ae,q,D,af,r,g,ag,ah,E,F,ai,aj,G int32
var H,s,t,u,I,J,K,v,L,k,e int32
N=m.G0
b=N-32
m.G0=b
h= -1
O= *_i32(a,uint32(l0))
switch O{case 0:goto i
case 1:goto j
default:e=h
}
a:m.G0=b+32
return e
b:Z= *_i32(a,uint32(l1))
switch Z{case 0:goto k
case 1:goto l
default:e=h
goto a
}
j:U= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(U))
f= *_i32(a,uint32(o))
if uint32(l2)<uint32(f){e=h
goto a
}
if f==0{goto c
}
if f!=0{goto m
}
n:W= *_i32(a,uint32(o)+12)
y=W&7
if y==0{goto c
}
z=f+b+15
X=int32(*_u8(a,uint32(z)))
Y=X&(int32(-1)<<(uint(y)%32))
*_u8(a,uint32(z))=uint8(Y)
c:A=l2-f
if A!=0{goto o
}
p:B=l2<<3
goto b
i:i= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(i))
if uint32(l2)<uint32(c){e=h
goto a
}
if c==0{goto q
}
if c!=0{goto r
}
s:R= *_i32(a,uint32(i)+12)
l=R&7
if l==0{goto t
}
w=c+b+15
S=int32(*_u8(a,uint32(w)))
T=S&(int32(-1)<<(uint(l)%32))
*_u8(a,uint32(w))=uint8(T)
n=l
d:x=l2-c
if x!=0{goto u
}
v:B=c<<3-n
goto b
q:P= *_i32(a,uint32(i)+12)
n=P&7
goto d
r:Q= *_i32(a,uint32(i)+8)
base.MemoryCopy(m,b+16,Q,c)
goto s
t:n=0
goto d
u:base.MemoryFill(m,b+16+c,int32(0),x)
goto v
m:V= *_i32(a,uint32(o)+8)
base.MemoryCopy(m,b+16,V,f)
goto n
o:base.MemoryFill(m,b+16+f,int32(0),A)
goto p
e:s=0
if l2==s{k=s
goto f
}
t=b+16
u=b
I=l2
w:J=int32(*_u8(a,uint32(t)))
K=int32(*_u8(a,uint32(u)))
if J==K{goto x
}
k=J-K
f:if k!=0{e=k
goto a
}
e=B-H
goto a
l:af= *_i32(a,uint32(l1)+4)
r= *_i32(a,uint32(af))
g= *_i32(a,uint32(r))
if uint32(l2)<uint32(g){e=h
goto a
}
if g==0{goto g
}
if g!=0{goto y
}
z:ah= *_i32(a,uint32(r)+12)
E=ah&7
if E==0{goto g
}
F=g+b-1
ai=int32(*_u8(a,uint32(F)))
aj=ai&(int32(-1)<<(uint(E)%32))
*_u8(a,uint32(F))=uint8(aj)
g:G=l2-g
if G!=0{goto A
}
B:H=l2<<3
goto e
k:j= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(j))
if uint32(l2)<uint32(d){e=h
goto a
}
if d==0{goto C
}
if d!=0{goto D
}
E:ac= *_i32(a,uint32(j)+12)
p=ac&7
if p==0{goto F
}
C=d+b-1
ad=int32(*_u8(a,uint32(C)))
ae=ad&(int32(-1)<<(uint(p)%32))
*_u8(a,uint32(C))=uint8(ae)
q=p
h:D=l2-d
if D!=0{goto G
}
H:H=d<<3-q
goto e
C:aa= *_i32(a,uint32(j)+12)
q=aa&7
goto h
D:ab= *_i32(a,uint32(j)+8)
base.MemoryCopy(m,b,ab,d)
goto E
F:q=0
goto h
G:base.MemoryFill(m,d+b,int32(0),D)
goto H
y:ag= *_i32(a,uint32(r)+8)
base.MemoryCopy(m,b,ag,g)
goto z
A:base.MemoryFill(m,g+b,int32(0),G)
goto B
x:v=1
L=I-v
if L!=0{t=t+v
u=u+v
I=L
goto w
}
k=s
goto f
}
func Fn19673(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,E,b,F,p,q,r,h,G,H,j,I,J,K,e,s int32
var L,t,d,i,N,O,l,k,P,Q,R,f,S,T,U,V int32
var W,X,Y,Z,g,u,aa,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,v,n,al,am,an,ao,ap,aq,w,ar,as,x,y,z,at int32
var A,au,av,aw,ax,ay,az,aA,B,C,aB,D,c int32
o=0
E=m.G0
b=E-80
m.G0=b
if l1==o{goto f
}
F= *_i32(a,uint32(l1))
p=F
g:if p<=0{c=1
goto b
}
q=l3+8
r=l3+4
h=o
h: *_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=l3
G=Fn17237(m,l2,9791958,b- -64)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G<=0{goto i
}
j=0
if l1==j{e=j
goto c
}
if h<0{e=j
goto c
}
I= *_i32(a,uint32(l1))
if I<=h{e=j
goto c
}
J= *_i32(a,uint32(l1)+4)
K= *_i32(a,uint32(J+h<<2))
e=K
c:s= *_i32(a,uint32(e))
if s==0{goto j
}
L= *_i32(a,uint32(s))
t=L
k:if 0<t{goto l
}
m: *_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=r
au=Fn17237(m,l2,9613330,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au<=0{goto n
}
aw= *_i32(a,uint32(e)+4)
ax=Fn19745(m,l2,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax<=0{goto o
}
az=Fn17213(m,l2,9843598)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az<=0{c=0
goto b
}
B=1
C=h+B
if l1==0{goto p
}
aB= *_i32(a,uint32(l1))
D=aB
q:if C<D{h=C
goto h
}
c=B
b:m.G0=b+80
return c
f:p= -1
goto g
a:return 0
i:c=0
goto b
j:t= -1
goto k
l:d=0
i=d
r: *_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=r
N=Fn17237(m,l2,9791904,b+48)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N<=0{c=d
goto b
}
l= *_i32(a,uint32(e))
k=0
if l==k{f=k
goto d
}
if i<0{f=k
goto d
}
P= *_i32(a,uint32(l))
if P<=i{f=k
goto d
}
Q= *_i32(a,uint32(l)+4)
R= *_i32(a,uint32(Q+i<<2))
f=R
d:S= *_i32(a,uint32(f))
switch S{case 0:goto s
case 1:goto t
default:c=d
goto b
}
u:goto m
e:y=i+1
z= *_i32(a,uint32(e))
if z==0{goto v
}
at= *_i32(a,uint32(z))
A=at
w:if y<A{i=y
goto r
}
goto u
t:g= *_i32(a,uint32(f)+4)
u=Fn19815(m,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn19065(m,u)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=q
ad=Fn17237(m,l2,9612543,b+32)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad<=0{c=d
goto b
}
af=Fn17011(m,l2,u)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af<=0{c=d
goto b
}
ah=Fn17213(m,l2,9843598)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah<=0{c=d
goto b
}
if g==0{goto x
}
aj= *_i32(a,uint32(g)+4)
ak=Fn19452(m,aj)
a=m.M
v=ak
y:if v<=0{goto e
}
n=0
z:al=Fn19816(m,g,n)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn19962(m,l2,ab,al,l3+12)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an<=0{c=d
goto b
}
ap=Fn17213(m,l2,9843598)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if 0<ap{goto A
}
c=d
goto b
s: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=q
T=Fn17237(m,l2,9613921,b+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T<=0{c=d
goto b
}
V= *_i32(a,uint32(f)+4)
W=Fn17011(m,l2,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W<=0{c=d
goto b
}
Y=Fn17213(m,l2,9843598)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<=0{c=d
goto b
}
goto e
x:v=0
goto y
A:w=n+1
if g==0{goto B
}
ar= *_i32(a,uint32(g)+4)
as=Fn19452(m,ar)
a=m.M
x=as
C:if x<=w{goto e
}
n=w
goto z
B:x=0
goto C
v:A= -1
goto w
n:c=0
goto b
o:c=0
goto b
p:D= -1
goto q
}
func Fn20190(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,H,s,y,z,e,i,b,l,j,k,n,o,I,J,K int32
var L,A,B,C,N,t,u,O,P,Q,p,c,q,r,g,h int32
var D,E,R,S,F,T,U,V,W,X,v,Y,Z,aa,ab,ac int32
var w,ad,G,ae,af,ag,ah,ai,x,aj,d int32
f=0
H=m.G0
s=H-16
m.G0=s
if l0==f{d=f
goto b
}
y=1
if l1==0{d=y
goto b
}
z= *_i32(a,uint32(l1))
if z==0{d=y
goto b
}
e=l1
i=0
b=z
l=f
j=f
k=f
n=f
o=f
j:I=int32(*_u8(a,uint32(b)))
switch I-107{case 0:goto k
default:p=i
c=l
q=j
r=k
g=n
h=o
case 9:goto l
}
d:D=e+20
E= *_i32(a,uint32(D))
if E!=0{e=D
i=p
b=E
l=c
j=q
k=r
n=g
o=h
goto j
}
if c==0{goto e
}
R= *_i32(a,uint32(c)+4)
if R!=5{goto e
}
S=int32(*_u8(a,uint32(l0)+408))
F=5
if S&F!=F{goto g
}
T= *_i32(a,uint32(c)+12)
if T!=16{goto g
}
U=Fn18917(m,c,l0+108,16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto e
}
g:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9120663,189,8568631)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
v=0
Fn17930(m,57,104,v,v)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=v
b:m.G0=s+16
return d
c:p=i
c=l
q=j
r=k
g=n
h=o
goto d
f:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9109529,u,8674320)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(s))=b
Fn17930(m,57,252,9040380,s)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d=0
goto b
l:K=int32(*_u8(a,uint32(b)+1))
if K!=97{goto c
}
L=int32(*_u8(a,uint32(b)+2))
if L!=103{goto c
}
A=int32(*_u8(a,uint32(b)+3))
if A!=0{goto m
}
if j==0{p=i
c=e
q=e
r=k
g=n
h=o
goto d
}
u=78
goto f
k:J=Fn37990(m,8762351,b+1)
a=m.M
if J!=0{goto c
}
if i==0{p=e
c=l
q=j
r=k
g=e
h=o
goto d
}
u=46
goto f
m:if A!=108{goto c
}
B=int32(*_u8(a,uint32(b)+4))
if B!=101{goto n
}
C=int32(*_u8(a,uint32(b)+5))
if C!=110{goto o
}
N=int32(*_u8(a,uint32(b)+6))
t=N
h:if t!=0{goto c
}
if k==0{p=i
c=l
q=j
r=e
g=n
h=e
goto d
}
u=69
goto f
n:t=101-B
goto h
o:t=110-C
goto h
a:return 0
e:if h==0{goto i
}
Z=Fn18902(m,h,16)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto i
}
Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9120663,195,8568631)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
w=0
Fn17930(m,57,104,w,w)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=w
goto b
i:G=1
if g==0{d=G
goto b
}
ae= *_i32(a,uint32(l0)+24)
af=Fn18902(m,g,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{d=G
goto b
}
Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9120663,200,8568631)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
x=0
Fn17930(m,57,104,x,x)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d=x
goto b
}
func Fn20246(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,H,s,y,z,e,i,b,l,j,k,n,o,I,J,K int32
var L,A,B,C,N,t,u,O,P,Q,p,c,q,r,g,h int32
var D,E,R,S,F,T,U,V,W,X,v,Y,Z,aa,ab,ac int32
var ad,w,ae,G,af,ag,ah,ai,aj,x,ak,d int32
f=0
H=m.G0
s=H-16
m.G0=s
if l0==f{d=f
goto b
}
y=1
if l1==0{d=y
goto b
}
z= *_i32(a,uint32(l1))
if z==0{d=y
goto b
}
e=l1
i=0
b=z
l=f
j=f
k=f
n=f
o=f
j:I=int32(*_u8(a,uint32(b)))
switch I-107{case 0:goto k
default:p=i
c=l
q=j
r=k
g=n
h=o
case 9:goto l
}
d:D=e+20
E= *_i32(a,uint32(D))
if E!=0{e=D
i=p
b=E
l=c
j=q
k=r
n=g
o=h
goto j
}
if c==0{goto g
}
R=int32(*_u8(a,uint32(l0)+4))
if R&1==0{goto e
}
S= *_i32(a,uint32(c)+4)
if S!=5{goto e
}
F= *_i32(a,uint32(c)+12)
T= *_i32(a,uint32(l0)+12)
if F!=T{goto e
}
U=Fn18917(m,c,l0+32,F)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto g
}
e:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9120612,168,8568608)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
v=0
Fn17930(m,57,104,v,v)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=v
b:m.G0=s+16
return d
c:p=i
c=l
q=j
r=k
g=n
h=o
goto d
f:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9109476,u,8674289)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(s))=b
Fn17930(m,57,252,9040380,s)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d=0
goto b
l:K=int32(*_u8(a,uint32(b)+1))
if K!=97{goto c
}
L=int32(*_u8(a,uint32(b)+2))
if L!=103{goto c
}
A=int32(*_u8(a,uint32(b)+3))
if A!=0{goto m
}
if j==0{p=i
c=e
q=e
r=k
g=n
h=o
goto d
}
u=78
goto f
k:J=Fn37990(m,8762351,b+1)
a=m.M
if J!=0{goto c
}
if i==0{p=e
c=l
q=j
r=k
g=e
h=o
goto d
}
u=46
goto f
m:if A!=108{goto c
}
B=int32(*_u8(a,uint32(b)+4))
if B!=101{goto n
}
C=int32(*_u8(a,uint32(b)+5))
if C!=110{goto o
}
N=int32(*_u8(a,uint32(b)+6))
t=N
h:if t!=0{goto c
}
if k==0{p=i
c=l
q=j
r=e
g=n
h=e
goto d
}
u=69
goto f
n:t=101-B
goto h
o:t=110-C
goto h
a:return 0
g:if h==0{goto i
}
Z= *_i32(a,uint32(l0)+12)
aa=Fn18902(m,h,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto i
}
Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9120612,174,8568608)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
w=0
Fn17930(m,57,104,w,w)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d=w
goto b
i:G=1
if g==0{d=G
goto b
}
af= *_i32(a,uint32(l0)+8)
ag=Fn18902(m,g,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{d=G
goto b
}
Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9120612,179,8568608)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
x=0
Fn17930(m,57,104,x,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d=x
goto b
}
func Fn20895(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,t,u,v,w,x,y,z,A,B,C,D,E,i,c,b int32
var F,G,g,H,d,j,e,k,l,I,n,J,o,K,p,q int32
var r,s,f,L,N,O,P,Q,R,S,T,U int32
h=0
if l2==h{c=h
goto a
}
t=Fn37990(m,8604120,l2)
a=m.M
if t==0{c=24444320
goto a
}
u=Fn37990(m,8604074,l2)
a=m.M
if u==0{c=24444376
goto a
}
v=Fn37990(m,8868735,l2)
a=m.M
if v==0{c=24444432
goto a
}
w=Fn37990(m,8868689,l2)
a=m.M
if w==0{c=24444488
goto a
}
x=Fn37990(m,8604363,l2)
a=m.M
if x==0{c=24444544
goto a
}
y=Fn37990(m,8604317,l2)
a=m.M
if y==0{c=24444600
goto a
}
z=Fn37990(m,8869052,l2)
a=m.M
if z==0{c=24444656
goto a
}
A=Fn37990(m,8869006,l2)
a=m.M
if A==0{c=24444712
goto a
}
B=Fn37990(m,8604227,l2)
a=m.M
if B==0{c=24444768
goto a
}
C=Fn37990(m,8604181,l2)
a=m.M
if C==0{c=24444824
goto a
}
D=Fn37990(m,8868865,l2)
a=m.M
if D==0{c=24444880
goto a
}
E=Fn37990(m,8868819,l2)
a=m.M
if E!=0{goto f
}
i=24444936
g:c=i
a:if c==0{goto d
}
b=Fn18827(m,168,9118904,102)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if b==0{goto d
}
*_i32(a,uint32(b)+144)=c
*_i32(a,uint32(b)+132)=l0
if l1==0{goto h
}
g=Fn18840(m,l1,9118904,107)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i32(a,uint32(b)+136)=g
if g!=0{d=g
goto e
}
f=0
c:Fn18829(m,f,9118904,25)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
N= *_i32(a,uint32(b)+160)
Fn17981(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *_i32(a,uint32(b)+156)
Fn17981(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
R= *_i32(a,uint32(b)+164)
Fn18470(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
*_i64(a,uint32(b)+156)=0
Fn18832(m,b,64)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
Fn18829(m,b,9118904,130)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
d:return 0
f:i=0
goto g
b:return 0
e:j= *_i32(a,uint32(c)+40)
e= *_i32(a,uint32(c)+8)
if e!=0{goto i
}
k=9380767
j:l=Fn18003(m,l0,k,d)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
*_i32(a,uint32(b)+156)=l
if l==0{f=d
goto c
}
if e==0{goto k
}
l:p=0
*_i32(a,uint32(b)+148)=base.B2i32(e==p)*44+24445056
q=1
if j==q{goto m
}
r=2
n:if e!=0{goto o
}
s=r
p: *_i32(a,uint32(b)+152)=s*36+24445152
return b
h:G= *_i32(a,uint32(b)+136)
d=G
goto e
i:k=9380554
goto j
k:if j!=1{goto q
}
r:o=Fn18468(m,l0,9324027,d)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(b)+164)=o
if o==0{f=d
goto c
}
goto l
q:n=Fn18003(m,l0,9409957,d)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
*_i32(a,uint32(b)+160)=n
if n==0{f=d
goto c
}
goto r
m:r=q
goto n
o:s=p
goto p
}
func Fn22040(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,o,p,q,r,f,s,g,h,t,u,v,i,w,x,j int32
var d,k,b,y,l,e,z int32
var A,B,C,D,E,F,G,H,n,I,J,K,L,N,O,P int64
c=l2
o=Fn22041(m,l0,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto d
}
e:return 0
b:x=m.G0
j=128
d=x-j
m.G0=d
k=0
base.MemoryFill(m,l0- -64,k,int32(168))
A= *(*int64)(unsafe.Add(a,_consts[147]))
*_i64(a,uint32(l0)+56)=A
B= *(*int64)(unsafe.Add(a,_consts[148]))
*_i64(a,uint32(l0)+48)=B
C= *(*int64)(unsafe.Add(a,_consts[149]))
*_i64(a,uint32(l0)+40)=C
D= *(*int64)(unsafe.Add(a,_consts[150]))
*_i64(a,uint32(l0)+32)=D
E= *(*int64)(unsafe.Add(a,_consts[151]))
*_i64(a,uint32(l0)+24)=E
F= *(*int64)(unsafe.Add(a,_consts[152]))
*_i64(a,uint32(l0)+16)=F
G= *(*int64)(unsafe.Add(a,_consts[153]))
*_i64(a,uint32(l0)+8)=G
H= *(*int64)(unsafe.Add(a,_consts[154]))
*_i64(a,uint32(l0))=H
b=l0+232
y=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(l0)+228)=y
n= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=n^7640891576956012808
I= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+8)=I^ -4942790177534073029
J= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+16)=J^4354685564936845355
K= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+24)=K^ -6534734903238641935
L= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+32)=L^5840696475078001361
N= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l0)+40)=N^ -7276294671716946913
O= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l0)+48)=O^2270897969802886507
P= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l0)+56)=P^6620516959819538809
base.MemoryFill(m,d,k,j)
l=int32(uint32(base.I32_wrap_i64(n))>>8)&255
if l!=0{goto f
}
g:e=128
base.MemoryCopy(m,l0+96,d,e)
*_i32(a,uint32(l0)+224)=e
Fn18832(m,d,e)
a=m.M
z=m.ExcPending
if z==0{m.G0=d+128
return 1
}
a:return 0
d:if l1!=0{goto h
}
t=int32(*_u8(a,uint32(l0)+233))
if t!=0{goto b
}
Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9127607,119,8499726)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
Fn17930(m,57,114,i,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
h:if uint32(c-65)<=4294967231{goto i
}
g=l0+296
if c!=0{goto j
}
k:if 63<uint32(c){goto c
}
h=64-c
if h==0{goto c
}
base.MemoryFill(m,c+g,int32(0),h)
c: *_u8(a,uint32(l0+232)+1)=uint8(c)
goto b
i:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9127607,96,8411928)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,57,105,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
j:base.MemoryCopy(m,g,l1,c)
goto k
f:base.MemoryCopy(m,d,l0+296,l)
goto g
}
func Fn22788(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aI,Y,ab,aJ,aK,cM,cN,cO,aL,aM,aN,aO,cP,b,aP,j int32
var aQ,as,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3 int32
var c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj int32
var dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx,dy,dz int32
var dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,l,f,p,ac,d,g int32
var ad,q,ae,r,af,s,dK,dL,dM,dN,dO,dP,dQ,dR,ag,ah int32
var ai,aj,aR,Z,aS,at,aT,dS,aU,dT,aV,dU,dV,au,aW,dW int32
var dX,dY,dZ,aX,aY,av,aZ,aw,t,u,o,ax,ay,az,aA,aB int32
var aC,aD,a0,a1,d0,c,a2,k,a3,aE,d1,d2,d3,d4,d5,d6 int32
var d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,em int32
var en,eo,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez,eA,eB,eC int32
var eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS int32
var eT,eU,n,h,v,ak,e,i,al,w,am,x,an,y,eV,eW int32
var eX,eY,eZ,e0,e1,e2,ao,ap,aq,ar,a4,aa,a5,aF,a6,e3 int32
var a7,e4,a8,e5,e6,aG,a9,e7,e8,e9,fa,ba,bb,bc,fb,bd int32
var aH int32
var be,bf,bg,bh,bi,bj,bk,bl,fc,bm,bn,bo,bp,bq,br,bs int64
var bt,fd,bu,fe,bv,ff,bw,fg,bx,fh,by,fi,bz,fj,bA,fk int64
var bB,bC,bD,bE,bF,bG,bH,bI,bJ,H,I,J,K,L,N,O int64
var P,z,fl,A,fm,B,fn,C,fo,fp,fq,fr,fs,bK,ft,fu int64
var fv,fw,fx,fy,fz,fA,bL,fB,fC,fD,fE,fF,fG,fH,fI,fJ int64
var fK,fL,fM,fN,fO,fP,fQ,bM,bN,fR,fS,fT,fU,fV,fW,fX int64
var fY,fZ,f0,f1,f2,f3,f4,f5,f6,bO,bP,f7,f8,f9,ga,gb int64
var gc,gd,ge,gf,gg,gh,gi,gj,gk,gl,gm,bQ,bR,gn,gp,gq int64
var gr,gs,gt,gu,gv,bS,gw,gx,gy,gz,gA,gB,gC,gD,bT,gE int64
var gF,gG,gH,gI,gJ,gK,gL,bU,gM,gN,gO,gP,gQ,gR,gS,gT int64
var bV,gU,gV,gW,gX,gY,gZ,g0,g1,bW,g2,g3,g4,g5,g6,g7 int64
var g8,g9,bX,ha,hb,hc,hd,he,hf,hg,hh,hi,bY,hj,hk,hl int64
var hm,hn,ho,hp,hq,bZ,hr,hs,ht,hu,hv,hw,hx,hy,hz,hA int64
var hB,hC,hD,hE,hF,hG,b0,b1,b2,b3,b4,b5,b6,b7,hH,b8 int64
var b9,ca,cb,cc,cd,ce,cf,hI,cg,hJ,ch,hK,ci,hL,cj,hM int64
var ck,hN,cl,hO,cm,hP,cn,co,cp,cq,cr,cs,ct,cu,cv,Q int64
var R,S,T,U,V,W,X,D,hQ,E,hR,F,hS,G,hT,hU int64
var hV,hW,hX,cw,hY,hZ,h0,h1,h2,h3,h4,h5,cx,h6,h7,h8 int64
var h9,ia,ib,ic,id,ie,ig,ih,ii,ij,ik,il,im,cy,cz,in int64
var io,ip,iq,ir,is,it,iu,iv,iw,ix,iy,iz,iA,iB,iC,cA int64
var cB,iD,iE,iF,iG,iH,iI,iJ,iK,iL,iM,iN,iO,iP,iQ,iR int64
var iS,cC,cD,iT,iU,iV,iW,iX,iY,iZ,i0,cE,i1,i2,i3,i4 int64
var i5,i6,i7,i8,cF,i9,ja,jb,jc,jd,je,jf,jg,cG,jh,ji int64
var jj,jk,jl,jm,jn,jo,cH,jp,jq,jr,js,jt,ju,jv,jw,cI int64
var jx,jy,jz,jA,jB,jC,jD,jE,cJ,jF,jG,jH,jI,jJ,jK,jL int64
var jM,jN,cK,jO,jP,jQ,jR,jS,jT,jU,jV,cL,jW,jX,jY,jZ int64
var j0,j1,j2,j3,j4,j5,j6,j7,j8,j9,ka,kb,kc,kd,ke,kf int64
var kg,kh,ki,kj int64
aI=0
if uint32(l3)<64{aH=aI
goto a
}
Y= *_i32(a,uint32(l0)+128)
ab=int32(uint32(Y)>>3)
aJ=Y&7
if aJ!=0{goto d
}
cO=128
*_u8(a,uint32(l0+ab)+64)=uint8(cO)
e:aL=ab+1
if 256<=uint32(Y){goto f
}
if 247<uint32(Y){goto b
}
av=aL
g:aZ=32-av
if aZ==0{goto b
}
base.MemoryFill(m,l0+av- -64,int32(0),aZ)
b:aw= *_i32(a,uint32(l0)+132)
t=16
u= -16711936
o=8
*_i32(a,uint32(l0)+124)=int32(uint32((aw^base.I32_rotr(aw,t))&u)>>(uint(o)%32))^base.I32_rotr(aw,o)
ax= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(l0)+120)=int32(uint32((ax^base.I32_rotr(ax,t))&u)>>(uint(o)%32))^base.I32_rotr(ax,o)
ay= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(l0)+116)=int32(uint32((ay^base.I32_rotr(ay,t))&u)>>(uint(o)%32))^base.I32_rotr(ay,o)
az= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+112)=int32(uint32((az^base.I32_rotr(az,t))&u)>>(uint(o)%32))^base.I32_rotr(az,o)
aA= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+108)=int32(uint32((aA^base.I32_rotr(aA,t))&u)>>(uint(o)%32))^base.I32_rotr(aA,o)
aB= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+104)=int32(uint32((aB^base.I32_rotr(aB,t))&u)>>(uint(o)%32))^base.I32_rotr(aB,o)
aC= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(l0)+100)=int32(uint32((aC^base.I32_rotr(aC,t))&u)>>(uint(o)%32))^base.I32_rotr(aC,o)
aD= *_i32(a,uint32(l0)+160)
*_i32(a,uint32(l0)+96)=int32(uint32((aD^base.I32_rotr(aD,t))&u)>>(uint(o)%32))^base.I32_rotr(aD,o)
a0= -64
a1=l0-a0
d0=m.G0
c=d0+a0
a2=a1&7
k=a1
a3=1
h:if a2!=0{goto i
}
cf= *_i64(a,uint32(l0))
hI= *_i64(a,uint32(k))
*_i64(a,uint32(c))=cf^hI
cg= *_i64(a,uint32(l0)+8)
hJ= *_i64(a,uint32(k)+8)
*_i64(a,uint32(c)+8)=cg^hJ
ch= *_i64(a,uint32(l0)+16)
hK= *_i64(a,uint32(k)+16)
*_i64(a,uint32(c)+16)=ch^hK
ci= *_i64(a,uint32(l0)+24)
hL= *_i64(a,uint32(k)+24)
*_i64(a,uint32(c)+24)=ci^hL
cj= *_i64(a,uint32(l0)+32)
hM= *_i64(a,uint32(k)+32)
*_i64(a,uint32(c)+32)=cj^hM
ck= *_i64(a,uint32(l0)+40)
hN= *_i64(a,uint32(k)+40)
*_i64(a,uint32(c)+40)=ck^hN
cl= *_i64(a,uint32(l0)+48)
hO= *_i64(a,uint32(k)+48)
*_i64(a,uint32(c)+48)=cl^hO
cm= *_i64(a,uint32(l0)+56)
hP= *_i64(a,uint32(k)+56)
cn=cf
co=cg
cp=ch
cq=ci
cr=cj
cs=ck
ct=cl
cu=cm
cv=cm^hP
j: *_i64(a,uint32(c)+56)=cv
Q=cn
R=co
S=cp
T=cq
U=cr
V=cs
W=ct
X=cu
aE=16384
k:d1=int32(*_u8(a,uint32(c)+57))
d2=int32(*_u8(a,uint32(c)+50))
d3=int32(*_u8(a,uint32(c)+43))
d4=int32(*_u8(a,uint32(c)+36))
d5=int32(*_u8(a,uint32(c)+29))
d6=int32(*_u8(a,uint32(c)+22))
d7=int32(*_u8(a,uint32(c)))
d8=int32(*_u8(a,uint32(c)+15))
d9=int32(*_u8(a,uint32(c)+61))
ea=int32(*_u8(a,uint32(c)+54))
eb=int32(*_u8(a,uint32(c)+47))
ec=int32(*_u8(a,uint32(c)+32))
ed=int32(*_u8(a,uint32(c)+25))
ee=int32(*_u8(a,uint32(c)+18))
ef=int32(*_u8(a,uint32(c)+4))
eg=int32(*_u8(a,uint32(c)+11))
eh=int32(*_u8(a,uint32(c)+62))
ei=int32(*_u8(a,uint32(c)+55))
ej=int32(*_u8(a,uint32(c)+40))
ek=int32(*_u8(a,uint32(c)+33))
el=int32(*_u8(a,uint32(c)+26))
em=int32(*_u8(a,uint32(c)+19))
en=int32(*_u8(a,uint32(c)+5))
eo=int32(*_u8(a,uint32(c)+12))
ep=int32(*_u8(a,uint32(c)+63))
eq=int32(*_u8(a,uint32(c)+48))
er=int32(*_u8(a,uint32(c)+41))
es=int32(*_u8(a,uint32(c)+34))
et=int32(*_u8(a,uint32(c)+27))
eu=int32(*_u8(a,uint32(c)+20))
ev=int32(*_u8(a,uint32(c)+6))
ew=int32(*_u8(a,uint32(c)+13))
ex=int32(*_u8(a,uint32(c)+56))
ey=int32(*_u8(a,uint32(c)+49))
ez=int32(*_u8(a,uint32(c)+42))
eA=int32(*_u8(a,uint32(c)+35))
eB=int32(*_u8(a,uint32(c)+28))
eC=int32(*_u8(a,uint32(c)+21))
eD=int32(*_u8(a,uint32(c)+7))
eE=int32(*_u8(a,uint32(c)+14))
eF=int32(*_u8(a,uint32(c)+58))
eG=int32(*_u8(a,uint32(c)+51))
eH=int32(*_u8(a,uint32(c)+44))
eI=int32(*_u8(a,uint32(c)+37))
eJ=int32(*_u8(a,uint32(c)+30))
eK=int32(*_u8(a,uint32(c)+23))
eL=int32(*_u8(a,uint32(c)+1))
eM=int32(*_u8(a,uint32(c)+8))
eN=int32(*_u8(a,uint32(c)+59))
eO=int32(*_u8(a,uint32(c)+52))
eP=int32(*_u8(a,uint32(c)+45))
eQ=int32(*_u8(a,uint32(c)+38))
eR=int32(*_u8(a,uint32(c)+31))
eS=int32(*_u8(a,uint32(c)+16))
eT=int32(*_u8(a,uint32(c)+2))
eU=int32(*_u8(a,uint32(c)+9))
D=29
n=2040
h=3
hQ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[155]))
E=37
hR= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[156]))
F=45
hS= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[157]))
G=53
v=56
hT= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[158]))
ak=base.I32_wrap_i64(T)
e=6
i=16320
hU= *_i64(a,uint32(ak<<(uint(e)%32)&i)+uint32(_consts[158]))
al=base.I32_wrap_i64(S)
w=2
hV= *_i64(a,uint32(int32(uint32(al)>>(uint(w)%32))&i)+uint32(_consts[159]))
am=base.I32_wrap_i64(R)
x=10
hW= *_i64(a,uint32(int32(uint32(am)>>(uint(x)%32))&i)+uint32(_consts[160]))
an=base.I32_wrap_i64(Q)
y=18
hX= *_i64(a,uint32(int32(uint32(an)>>(uint(y)%32))&i)+uint32(_consts[161]))
cw=hQ^(hR^(hS^(hT^(hU^(hV^(hW^hX))))))
eV=int32(*_u8(a,uint32(c)+60))
hY= *_i64(a,uint32(eV<<(uint(e)%32))+uint32(_consts[155]))
eW=int32(*_u8(a,uint32(c)+53))
hZ= *_i64(a,uint32(eW<<(uint(e)%32))+uint32(_consts[156]))
eX=int32(*_u8(a,uint32(c)+46))
h0= *_i64(a,uint32(eX<<(uint(e)%32))+uint32(_consts[157]))
eY=int32(*_u8(a,uint32(c)+39))
h1= *_i64(a,uint32(eY<<(uint(e)%32))+uint32(_consts[162]))
eZ=int32(*_u8(a,uint32(c)+24))
h2= *_i64(a,uint32(eZ<<(uint(e)%32))+uint32(_consts[158]))
e0=int32(*_u8(a,uint32(c)+17))
h3= *_i64(a,uint32(e0<<(uint(e)%32))+uint32(_consts[159]))
e1=int32(*_u8(a,uint32(c)+3))
h4= *_i64(a,uint32(e1<<(uint(e)%32))+uint32(_consts[161]))
e2=int32(*_u8(a,uint32(c)+10))
h5= *_i64(a,uint32(e2<<(uint(e)%32))+uint32(_consts[160]))
cx=cw^(hY^(hZ^(h0^(h1^(h2^(h3^(h4^h5)))))))
*_i64(a,uint32(c)+24)=cx
h6= *_i64(a,uint32(eN<<(uint(e)%32))+uint32(_consts[161]))
h7= *_i64(a,uint32(eO<<(uint(e)%32))+uint32(_consts[155]))
h8= *_i64(a,uint32(eP<<(uint(e)%32))+uint32(_consts[156]))
h9= *_i64(a,uint32(eQ<<(uint(e)%32))+uint32(_consts[157]))
ia= *_i64(a,uint32(eR<<(uint(e)%32))+uint32(_consts[162]))
ib= *_i64(a,uint32(eS<<(uint(e)%32))+uint32(_consts[158]))
ic= *_i64(a,uint32(eT<<(uint(e)%32))+uint32(_consts[160]))
id= *_i64(a,uint32(eU<<(uint(e)%32))+uint32(_consts[159]))
ao=base.I32_wrap_i64(X)
ie= *_i64(a,uint32(int32(uint32(ao)>>(uint(y)%32))&i)+uint32(_consts[161]))
ig= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[155]))
ih= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[156]))
ii= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[157]))
ij= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[158]))
ik= *_i64(a,uint32(al<<(uint(e)%32)&i)+uint32(_consts[158]))
il= *_i64(a,uint32(int32(uint32(am)>>(uint(w)%32))&i)+uint32(_consts[159]))
im= *_i64(a,uint32(int32(uint32(an)>>(uint(x)%32))&i)+uint32(_consts[160]))
cy=ie^(ig^(ih^(ii^(ij^(ik^(il^im))))))
cz=h6^(h7^(h8^(h9^(ia^(ib^(ic^id))))))^cy
*_i64(a,uint32(c)+16)=cz
in= *_i64(a,uint32(eF<<(uint(e)%32))+uint32(_consts[160]))
io= *_i64(a,uint32(eG<<(uint(e)%32))+uint32(_consts[161]))
ip= *_i64(a,uint32(eH<<(uint(e)%32))+uint32(_consts[155]))
iq= *_i64(a,uint32(eI<<(uint(e)%32))+uint32(_consts[156]))
ir= *_i64(a,uint32(eJ<<(uint(e)%32))+uint32(_consts[157]))
is= *_i64(a,uint32(eK<<(uint(e)%32))+uint32(_consts[162]))
it= *_i64(a,uint32(eL<<(uint(e)%32))+uint32(_consts[159]))
iu= *_i64(a,uint32(eM<<(uint(e)%32))+uint32(_consts[158]))
iv= *_i64(a,uint32(int32(uint32(ao)>>(uint(x)%32))&i)+uint32(_consts[160]))
ap=base.I32_wrap_i64(W)
iw= *_i64(a,uint32(int32(uint32(ap)>>(uint(y)%32))&i)+uint32(_consts[161]))
ix= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[155]))
iy= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[156]))
iz= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[157]))
iA= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[158]))
iB= *_i64(a,uint32(am<<(uint(e)%32)&i)+uint32(_consts[158]))
iC= *_i64(a,uint32(int32(uint32(an)>>(uint(w)%32))&i)+uint32(_consts[159]))
cA=iv^(iw^(ix^(iy^(iz^(iA^(iB^iC))))))
cB=in^(io^(ip^(iq^(ir^(is^(it^iu))))))^cA
*_i64(a,uint32(c)+8)=cB
iD= *_i64(a,uint32(ex<<(uint(e)%32))+uint32(_consts[158]))
iE= *_i64(a,uint32(ey<<(uint(e)%32))+uint32(_consts[159]))
iF= *_i64(a,uint32(ez<<(uint(e)%32))+uint32(_consts[160]))
iG= *_i64(a,uint32(eA<<(uint(e)%32))+uint32(_consts[161]))
iH= *_i64(a,uint32(eB<<(uint(e)%32))+uint32(_consts[155]))
iI= *_i64(a,uint32(eC<<(uint(e)%32))+uint32(_consts[156]))
iJ= *_i64(a,uint32(eD<<(uint(e)%32))+uint32(_consts[162]))
iK= *_i64(a,uint32(eE<<(uint(e)%32))+uint32(_consts[157]))
iL= *_i64(a,uint32(ao<<(uint(e)%32)&i)+uint32(_consts[158]))
iM= *_i64(a,uint32(int32(uint32(ap)>>(uint(w)%32))&i)+uint32(_consts[159]))
aq=base.I32_wrap_i64(V)
iN= *_i64(a,uint32(int32(uint32(aq)>>(uint(x)%32))&i)+uint32(_consts[160]))
ar=base.I32_wrap_i64(U)
iO= *_i64(a,uint32(int32(uint32(ar)>>(uint(y)%32))&i)+uint32(_consts[161]))
iP= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[155]))
iQ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[156]))
iR= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[157]))
iS= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[158]))
cC=iL^(iM^(iN^(iO^(iP^(iQ^(iR^iS))))))
cD=iD^(iE^(iF^(iG^(iH^(iI^(iJ^iK))))))^cC
*_i64(a,uint32(c)+56)=cD
iT= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[158]))
iU= *_i64(a,uint32(ap<<(uint(e)%32)&i)+uint32(_consts[158]))
iV= *_i64(a,uint32(int32(uint32(aq)>>(uint(w)%32))&i)+uint32(_consts[159]))
iW= *_i64(a,uint32(int32(uint32(ar)>>(uint(x)%32))&i)+uint32(_consts[160]))
iX= *_i64(a,uint32(int32(uint32(ak)>>(uint(y)%32))&i)+uint32(_consts[161]))
iY= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[155]))
iZ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[156]))
i0= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[157]))
cE=iT^(iU^(iV^(iW^(iX^(iY^(iZ^i0))))))
i1= *_i64(a,uint32(ep<<(uint(e)%32))+uint32(_consts[162]))
i2= *_i64(a,uint32(eq<<(uint(e)%32))+uint32(_consts[158]))
i3= *_i64(a,uint32(er<<(uint(e)%32))+uint32(_consts[159]))
i4= *_i64(a,uint32(es<<(uint(e)%32))+uint32(_consts[160]))
i5= *_i64(a,uint32(et<<(uint(e)%32))+uint32(_consts[161]))
i6= *_i64(a,uint32(eu<<(uint(e)%32))+uint32(_consts[155]))
i7= *_i64(a,uint32(ev<<(uint(e)%32))+uint32(_consts[157]))
i8= *_i64(a,uint32(ew<<(uint(e)%32))+uint32(_consts[156]))
cF=cE^(i1^(i2^(i3^(i4^(i5^(i6^(i7^i8)))))))
*_i64(a,uint32(c)+48)=cF
i9= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[157]))
ja= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[158]))
jb= *_i64(a,uint32(aq<<(uint(e)%32)&i)+uint32(_consts[158]))
jc= *_i64(a,uint32(int32(uint32(ar)>>(uint(w)%32))&i)+uint32(_consts[159]))
jd= *_i64(a,uint32(int32(uint32(ak)>>(uint(x)%32))&i)+uint32(_consts[160]))
je= *_i64(a,uint32(int32(uint32(al)>>(uint(y)%32))&i)+uint32(_consts[161]))
jf= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[155]))
jg= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[156]))
cG=i9^(ja^(jb^(jc^(jd^(je^(jf^jg))))))
jh= *_i64(a,uint32(eh<<(uint(e)%32))+uint32(_consts[157]))
ji= *_i64(a,uint32(ei<<(uint(e)%32))+uint32(_consts[162]))
jj= *_i64(a,uint32(ej<<(uint(e)%32))+uint32(_consts[158]))
jk= *_i64(a,uint32(ek<<(uint(e)%32))+uint32(_consts[159]))
jl= *_i64(a,uint32(el<<(uint(e)%32))+uint32(_consts[160]))
jm= *_i64(a,uint32(em<<(uint(e)%32))+uint32(_consts[161]))
jn= *_i64(a,uint32(en<<(uint(e)%32))+uint32(_consts[156]))
jo= *_i64(a,uint32(eo<<(uint(e)%32))+uint32(_consts[155]))
cH=cG^(jh^(ji^(jj^(jk^(jl^(jm^(jn^jo)))))))
*_i64(a,uint32(c)+40)=cH
jp= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[156]))
jq= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[157]))
jr= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[158]))
js= *_i64(a,uint32(ar<<(uint(e)%32)&i)+uint32(_consts[158]))
jt= *_i64(a,uint32(int32(uint32(ak)>>(uint(w)%32))&i)+uint32(_consts[159]))
ju= *_i64(a,uint32(int32(uint32(al)>>(uint(x)%32))&i)+uint32(_consts[160]))
jv= *_i64(a,uint32(int32(uint32(am)>>(uint(y)%32))&i)+uint32(_consts[161]))
jw= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[155]))
cI=jp^(jq^(jr^(js^(jt^(ju^(jv^jw))))))
jx= *_i64(a,uint32(d9<<(uint(e)%32))+uint32(_consts[156]))
jy= *_i64(a,uint32(ea<<(uint(e)%32))+uint32(_consts[157]))
jz= *_i64(a,uint32(eb<<(uint(e)%32))+uint32(_consts[162]))
jA= *_i64(a,uint32(ec<<(uint(e)%32))+uint32(_consts[158]))
jB= *_i64(a,uint32(ed<<(uint(e)%32))+uint32(_consts[159]))
jC= *_i64(a,uint32(ee<<(uint(e)%32))+uint32(_consts[160]))
jD= *_i64(a,uint32(ef<<(uint(e)%32))+uint32(_consts[155]))
jE= *_i64(a,uint32(eg<<(uint(e)%32))+uint32(_consts[161]))
cJ=cI^(jx^(jy^(jz^(jA^(jB^(jC^(jD^jE)))))))
*_i64(a,uint32(c)+32)=cJ
jF= *_i64(a,uint32(int32(uint32(ao)>>(uint(w)%32))&i)+uint32(_consts[159]))
jG= *_i64(a,uint32(int32(uint32(ap)>>(uint(x)%32))&i)+uint32(_consts[160]))
jH= *_i64(a,uint32(int32(uint32(aq)>>(uint(y)%32))&i)+uint32(_consts[161]))
jI= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[155]))
jJ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[156]))
jK= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[157]))
jL= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[158]))
jM= *_i64(a,uint32(aE)+uint32(_consts[158]))
jN= *_i64(a,uint32(an<<(uint(e)%32)&i)+uint32(_consts[158]))
cK=jF^(jG^(jH^(jI^(jJ^(jK^(jL^(jM^jN)))))))
jO= *_i64(a,uint32(d1<<(uint(e)%32))+uint32(_consts[159]))
jP= *_i64(a,uint32(d2<<(uint(e)%32))+uint32(_consts[160]))
jQ= *_i64(a,uint32(d3<<(uint(e)%32))+uint32(_consts[161]))
jR= *_i64(a,uint32(d4<<(uint(e)%32))+uint32(_consts[155]))
jS= *_i64(a,uint32(d5<<(uint(e)%32))+uint32(_consts[156]))
jT= *_i64(a,uint32(d6<<(uint(e)%32))+uint32(_consts[157]))
jU= *_i64(a,uint32(d7<<(uint(e)%32))+uint32(_consts[158]))
jV= *_i64(a,uint32(d8<<(uint(e)%32))+uint32(_consts[162]))
cL=cK^(jO^(jP^(jQ^(jR^(jS^(jT^(jU^jV)))))))
*_i64(a,uint32(c))=cL
a4=aE+8
if a4!=16464{Q=cK
R=cA
S=cy
T=cw
U=cI
V=cG
W=cE
X=cC
aE=a4
goto k
}
if a2!=0{goto l
}
jW= *_i64(a,uint32(k))
jX= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=jW^jX^cL
jY= *_i64(a,uint32(k)+8)
jZ= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=jY^jZ^cB
j0= *_i64(a,uint32(k)+16)
j1= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=j0^j1^cz
j2= *_i64(a,uint32(k)+24)
j3= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=j2^j3^cx
j4= *_i64(a,uint32(k)+32)
j5= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=j4^j5^cJ
j6= *_i64(a,uint32(k)+40)
j7= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=j6^j7^cH
j8= *_i64(a,uint32(k)+48)
j9= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=j8^j9^cF
ka= *_i64(a,uint32(k)+56)
kb= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=ka^kb^cD
m:bb=a3-1
if bb!=0{k=k- -64
a3=bb
goto h
}
bc=0
if l1==bc{bd=bc
goto n
}
kc= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l1)+56)=kc
kd= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l1)+48)=kd
ke= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l1)+40)=ke
kf= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l1)+32)=kf
kg= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l1)+24)=kg
kh= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l1)+16)=kh
ki= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l1)+8)=ki
kj= *_i64(a,uint32(l0))
*_i64(a,uint32(l1))=kj
Fn18832(m,l0,168)
a=m.M
fb=m.ExcPending
if fb!=0{goto o
}
bd=1
n:if bd==0{aH=aI
goto a
}
*_i32(a,uint32(l2))=64
aH=1
a:return aH
d:aK=l0+ab
cM=int32(*_u8(a,uint32(aK)+64))
cN=cM|int32(base.Ui32(int32(128))>>(uint(aJ)%32))
*_u8(a,uint32(aK)+64)=uint8(cN)
goto e
f:if 503<uint32(Y){goto c
}
aM=ab^63
if aM==0{goto c
}
base.MemoryFill(m,l0+aL- -64,int32(0),aM)
c:aN= -64
aO=l0-aN
cP=m.G0
b=cP+aN
aP=aO&7
j=aO
aQ=1
p:if aP!=0{goto q
}
bt= *_i64(a,uint32(l0))
fd= *_i64(a,uint32(j))
*_i64(a,uint32(b))=bt^fd
bu= *_i64(a,uint32(l0)+8)
fe= *_i64(a,uint32(j)+8)
*_i64(a,uint32(b)+8)=bu^fe
bv= *_i64(a,uint32(l0)+16)
ff= *_i64(a,uint32(j)+16)
*_i64(a,uint32(b)+16)=bv^ff
bw= *_i64(a,uint32(l0)+24)
fg= *_i64(a,uint32(j)+24)
*_i64(a,uint32(b)+24)=bw^fg
bx= *_i64(a,uint32(l0)+32)
fh= *_i64(a,uint32(j)+32)
*_i64(a,uint32(b)+32)=bx^fh
by= *_i64(a,uint32(l0)+40)
fi= *_i64(a,uint32(j)+40)
*_i64(a,uint32(b)+40)=by^fi
bz= *_i64(a,uint32(l0)+48)
fj= *_i64(a,uint32(j)+48)
*_i64(a,uint32(b)+48)=bz^fj
bA= *_i64(a,uint32(l0)+56)
fk= *_i64(a,uint32(j)+56)
bB=bt
bC=bu
bD=bv
bE=bw
bF=bx
bG=by
bH=bz
bI=bA
bJ=bA^fk
r: *_i64(a,uint32(b)+56)=bJ
H=bB
I=bC
J=bD
K=bE
L=bF
N=bG
O=bH
P=bI
as=16384
s:cQ=int32(*_u8(a,uint32(b)+57))
cR=int32(*_u8(a,uint32(b)+50))
cS=int32(*_u8(a,uint32(b)+43))
cT=int32(*_u8(a,uint32(b)+36))
cU=int32(*_u8(a,uint32(b)+29))
cV=int32(*_u8(a,uint32(b)+22))
cW=int32(*_u8(a,uint32(b)))
cX=int32(*_u8(a,uint32(b)+15))
cY=int32(*_u8(a,uint32(b)+61))
cZ=int32(*_u8(a,uint32(b)+54))
c0=int32(*_u8(a,uint32(b)+47))
c1=int32(*_u8(a,uint32(b)+32))
c2=int32(*_u8(a,uint32(b)+25))
c3=int32(*_u8(a,uint32(b)+18))
c4=int32(*_u8(a,uint32(b)+4))
c5=int32(*_u8(a,uint32(b)+11))
c6=int32(*_u8(a,uint32(b)+62))
c7=int32(*_u8(a,uint32(b)+55))
c8=int32(*_u8(a,uint32(b)+40))
c9=int32(*_u8(a,uint32(b)+33))
da=int32(*_u8(a,uint32(b)+26))
db=int32(*_u8(a,uint32(b)+19))
dc=int32(*_u8(a,uint32(b)+5))
dd=int32(*_u8(a,uint32(b)+12))
de=int32(*_u8(a,uint32(b)+63))
df=int32(*_u8(a,uint32(b)+48))
dg=int32(*_u8(a,uint32(b)+41))
dh=int32(*_u8(a,uint32(b)+34))
di=int32(*_u8(a,uint32(b)+27))
dj=int32(*_u8(a,uint32(b)+20))
dk=int32(*_u8(a,uint32(b)+6))
dl=int32(*_u8(a,uint32(b)+13))
dm=int32(*_u8(a,uint32(b)+56))
dn=int32(*_u8(a,uint32(b)+49))
do=int32(*_u8(a,uint32(b)+42))
dp=int32(*_u8(a,uint32(b)+35))
dq=int32(*_u8(a,uint32(b)+28))
dr=int32(*_u8(a,uint32(b)+21))
ds=int32(*_u8(a,uint32(b)+7))
dt=int32(*_u8(a,uint32(b)+14))
du=int32(*_u8(a,uint32(b)+58))
dv=int32(*_u8(a,uint32(b)+51))
dw=int32(*_u8(a,uint32(b)+44))
dx=int32(*_u8(a,uint32(b)+37))
dy=int32(*_u8(a,uint32(b)+30))
dz=int32(*_u8(a,uint32(b)+23))
dA=int32(*_u8(a,uint32(b)+1))
dB=int32(*_u8(a,uint32(b)+8))
dC=int32(*_u8(a,uint32(b)+59))
dD=int32(*_u8(a,uint32(b)+52))
dE=int32(*_u8(a,uint32(b)+45))
dF=int32(*_u8(a,uint32(b)+38))
dG=int32(*_u8(a,uint32(b)+31))
dH=int32(*_u8(a,uint32(b)+16))
dI=int32(*_u8(a,uint32(b)+2))
dJ=int32(*_u8(a,uint32(b)+9))
z=29
l=2040
f=3
fl= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[155]))
A=37
fm= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[156]))
B=45
fn= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[157]))
C=53
p=56
fo= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[158]))
ac=base.I32_wrap_i64(K)
d=6
g=16320
fp= *_i64(a,uint32(ac<<(uint(d)%32)&g)+uint32(_consts[158]))
ad=base.I32_wrap_i64(J)
q=2
fq= *_i64(a,uint32(int32(uint32(ad)>>(uint(q)%32))&g)+uint32(_consts[159]))
ae=base.I32_wrap_i64(I)
r=10
fr= *_i64(a,uint32(int32(uint32(ae)>>(uint(r)%32))&g)+uint32(_consts[160]))
af=base.I32_wrap_i64(H)
s=18
fs= *_i64(a,uint32(int32(uint32(af)>>(uint(s)%32))&g)+uint32(_consts[161]))
bK=fl^(fm^(fn^(fo^(fp^(fq^(fr^fs))))))
dK=int32(*_u8(a,uint32(b)+60))
ft= *_i64(a,uint32(dK<<(uint(d)%32))+uint32(_consts[155]))
dL=int32(*_u8(a,uint32(b)+53))
fu= *_i64(a,uint32(dL<<(uint(d)%32))+uint32(_consts[156]))
dM=int32(*_u8(a,uint32(b)+46))
fv= *_i64(a,uint32(dM<<(uint(d)%32))+uint32(_consts[157]))
dN=int32(*_u8(a,uint32(b)+39))
fw= *_i64(a,uint32(dN<<(uint(d)%32))+uint32(_consts[162]))
dO=int32(*_u8(a,uint32(b)+24))
fx= *_i64(a,uint32(dO<<(uint(d)%32))+uint32(_consts[158]))
dP=int32(*_u8(a,uint32(b)+17))
fy= *_i64(a,uint32(dP<<(uint(d)%32))+uint32(_consts[159]))
dQ=int32(*_u8(a,uint32(b)+3))
fz= *_i64(a,uint32(dQ<<(uint(d)%32))+uint32(_consts[161]))
dR=int32(*_u8(a,uint32(b)+10))
fA= *_i64(a,uint32(dR<<(uint(d)%32))+uint32(_consts[160]))
bL=bK^(ft^(fu^(fv^(fw^(fx^(fy^(fz^fA)))))))
*_i64(a,uint32(b)+24)=bL
fB= *_i64(a,uint32(dC<<(uint(d)%32))+uint32(_consts[161]))
fC= *_i64(a,uint32(dD<<(uint(d)%32))+uint32(_consts[155]))
fD= *_i64(a,uint32(dE<<(uint(d)%32))+uint32(_consts[156]))
fE= *_i64(a,uint32(dF<<(uint(d)%32))+uint32(_consts[157]))
fF= *_i64(a,uint32(dG<<(uint(d)%32))+uint32(_consts[162]))
fG= *_i64(a,uint32(dH<<(uint(d)%32))+uint32(_consts[158]))
fH= *_i64(a,uint32(dI<<(uint(d)%32))+uint32(_consts[160]))
fI= *_i64(a,uint32(dJ<<(uint(d)%32))+uint32(_consts[159]))
ag=base.I32_wrap_i64(P)
fJ= *_i64(a,uint32(int32(uint32(ag)>>(uint(s)%32))&g)+uint32(_consts[161]))
fK= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[155]))
fL= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[156]))
fM= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[157]))
fN= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[158]))
fO= *_i64(a,uint32(ad<<(uint(d)%32)&g)+uint32(_consts[158]))
fP= *_i64(a,uint32(int32(uint32(ae)>>(uint(q)%32))&g)+uint32(_consts[159]))
fQ= *_i64(a,uint32(int32(uint32(af)>>(uint(r)%32))&g)+uint32(_consts[160]))
bM=fJ^(fK^(fL^(fM^(fN^(fO^(fP^fQ))))))
bN=fB^(fC^(fD^(fE^(fF^(fG^(fH^fI))))))^bM
*_i64(a,uint32(b)+16)=bN
fR= *_i64(a,uint32(du<<(uint(d)%32))+uint32(_consts[160]))
fS= *_i64(a,uint32(dv<<(uint(d)%32))+uint32(_consts[161]))
fT= *_i64(a,uint32(dw<<(uint(d)%32))+uint32(_consts[155]))
fU= *_i64(a,uint32(dx<<(uint(d)%32))+uint32(_consts[156]))
fV= *_i64(a,uint32(dy<<(uint(d)%32))+uint32(_consts[157]))
fW= *_i64(a,uint32(dz<<(uint(d)%32))+uint32(_consts[162]))
fX= *_i64(a,uint32(dA<<(uint(d)%32))+uint32(_consts[159]))
fY= *_i64(a,uint32(dB<<(uint(d)%32))+uint32(_consts[158]))
fZ= *_i64(a,uint32(int32(uint32(ag)>>(uint(r)%32))&g)+uint32(_consts[160]))
ah=base.I32_wrap_i64(O)
f0= *_i64(a,uint32(int32(uint32(ah)>>(uint(s)%32))&g)+uint32(_consts[161]))
f1= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[155]))
f2= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[156]))
f3= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[157]))
f4= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[158]))
f5= *_i64(a,uint32(ae<<(uint(d)%32)&g)+uint32(_consts[158]))
f6= *_i64(a,uint32(int32(uint32(af)>>(uint(q)%32))&g)+uint32(_consts[159]))
bO=fZ^(f0^(f1^(f2^(f3^(f4^(f5^f6))))))
bP=fR^(fS^(fT^(fU^(fV^(fW^(fX^fY))))))^bO
*_i64(a,uint32(b)+8)=bP
f7= *_i64(a,uint32(dm<<(uint(d)%32))+uint32(_consts[158]))
f8= *_i64(a,uint32(dn<<(uint(d)%32))+uint32(_consts[159]))
f9= *_i64(a,uint32(do<<(uint(d)%32))+uint32(_consts[160]))
ga= *_i64(a,uint32(dp<<(uint(d)%32))+uint32(_consts[161]))
gb= *_i64(a,uint32(dq<<(uint(d)%32))+uint32(_consts[155]))
gc= *_i64(a,uint32(dr<<(uint(d)%32))+uint32(_consts[156]))
gd= *_i64(a,uint32(ds<<(uint(d)%32))+uint32(_consts[162]))
ge= *_i64(a,uint32(dt<<(uint(d)%32))+uint32(_consts[157]))
gf= *_i64(a,uint32(ag<<(uint(d)%32)&g)+uint32(_consts[158]))
gg= *_i64(a,uint32(int32(uint32(ah)>>(uint(q)%32))&g)+uint32(_consts[159]))
ai=base.I32_wrap_i64(N)
gh= *_i64(a,uint32(int32(uint32(ai)>>(uint(r)%32))&g)+uint32(_consts[160]))
aj=base.I32_wrap_i64(L)
gi= *_i64(a,uint32(int32(uint32(aj)>>(uint(s)%32))&g)+uint32(_consts[161]))
gj= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[155]))
gk= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[156]))
gl= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[157]))
gm= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(H)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[158]))
bQ=gf^(gg^(gh^(gi^(gj^(gk^(gl^gm))))))
bR=f7^(f8^(f9^(ga^(gb^(gc^(gd^ge))))))^bQ
*_i64(a,uint32(b)+56)=bR
gn= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[158]))
gp= *_i64(a,uint32(ah<<(uint(d)%32)&g)+uint32(_consts[158]))
gq= *_i64(a,uint32(int32(uint32(ai)>>(uint(q)%32))&g)+uint32(_consts[159]))
gr= *_i64(a,uint32(int32(uint32(aj)>>(uint(r)%32))&g)+uint32(_consts[160]))
gs= *_i64(a,uint32(int32(uint32(ac)>>(uint(s)%32))&g)+uint32(_consts[161]))
gt= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[155]))
gu= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[156]))
gv= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(H)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[157]))
bS=gn^(gp^(gq^(gr^(gs^(gt^(gu^gv))))))
gw= *_i64(a,uint32(de<<(uint(d)%32))+uint32(_consts[162]))
gx= *_i64(a,uint32(df<<(uint(d)%32))+uint32(_consts[158]))
gy= *_i64(a,uint32(dg<<(uint(d)%32))+uint32(_consts[159]))
gz= *_i64(a,uint32(dh<<(uint(d)%32))+uint32(_consts[160]))
gA= *_i64(a,uint32(di<<(uint(d)%32))+uint32(_consts[161]))
gB= *_i64(a,uint32(dj<<(uint(d)%32))+uint32(_consts[155]))
gC= *_i64(a,uint32(dk<<(uint(d)%32))+uint32(_consts[157]))
gD= *_i64(a,uint32(dl<<(uint(d)%32))+uint32(_consts[156]))
bT=bS^(gw^(gx^(gy^(gz^(gA^(gB^(gC^gD)))))))
*_i64(a,uint32(b)+48)=bT
gE= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[157]))
gF= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[158]))
gG= *_i64(a,uint32(ai<<(uint(d)%32)&g)+uint32(_consts[158]))
gH= *_i64(a,uint32(int32(uint32(aj)>>(uint(q)%32))&g)+uint32(_consts[159]))
gI= *_i64(a,uint32(int32(uint32(ac)>>(uint(r)%32))&g)+uint32(_consts[160]))
gJ= *_i64(a,uint32(int32(uint32(ad)>>(uint(s)%32))&g)+uint32(_consts[161]))
gK= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[155]))
gL= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(H)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[156]))
bU=gE^(gF^(gG^(gH^(gI^(gJ^(gK^gL))))))
gM= *_i64(a,uint32(c6<<(uint(d)%32))+uint32(_consts[157]))
gN= *_i64(a,uint32(c7<<(uint(d)%32))+uint32(_consts[162]))
gO= *_i64(a,uint32(c8<<(uint(d)%32))+uint32(_consts[158]))
gP= *_i64(a,uint32(c9<<(uint(d)%32))+uint32(_consts[159]))
gQ= *_i64(a,uint32(da<<(uint(d)%32))+uint32(_consts[160]))
gR= *_i64(a,uint32(db<<(uint(d)%32))+uint32(_consts[161]))
gS= *_i64(a,uint32(dc<<(uint(d)%32))+uint32(_consts[156]))
gT= *_i64(a,uint32(dd<<(uint(d)%32))+uint32(_consts[155]))
bV=bU^(gM^(gN^(gO^(gP^(gQ^(gR^(gS^gT)))))))
*_i64(a,uint32(b)+40)=bV
gU= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[156]))
gV= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[157]))
gW= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[158]))
gX= *_i64(a,uint32(aj<<(uint(d)%32)&g)+uint32(_consts[158]))
gY= *_i64(a,uint32(int32(uint32(ac)>>(uint(q)%32))&g)+uint32(_consts[159]))
gZ= *_i64(a,uint32(int32(uint32(ad)>>(uint(r)%32))&g)+uint32(_consts[160]))
g0= *_i64(a,uint32(int32(uint32(ae)>>(uint(s)%32))&g)+uint32(_consts[161]))
g1= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(H)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[155]))
bW=gU^(gV^(gW^(gX^(gY^(gZ^(g0^g1))))))
g2= *_i64(a,uint32(cY<<(uint(d)%32))+uint32(_consts[156]))
g3= *_i64(a,uint32(cZ<<(uint(d)%32))+uint32(_consts[157]))
g4= *_i64(a,uint32(c0<<(uint(d)%32))+uint32(_consts[162]))
g5= *_i64(a,uint32(c1<<(uint(d)%32))+uint32(_consts[158]))
g6= *_i64(a,uint32(c2<<(uint(d)%32))+uint32(_consts[159]))
g7= *_i64(a,uint32(c3<<(uint(d)%32))+uint32(_consts[160]))
g8= *_i64(a,uint32(c4<<(uint(d)%32))+uint32(_consts[155]))
g9= *_i64(a,uint32(c5<<(uint(d)%32))+uint32(_consts[161]))
bX=bW^(g2^(g3^(g4^(g5^(g6^(g7^(g8^g9)))))))
*_i64(a,uint32(b)+32)=bX
ha= *_i64(a,uint32(int32(uint32(ag)>>(uint(q)%32))&g)+uint32(_consts[159]))
hb= *_i64(a,uint32(int32(uint32(ah)>>(uint(r)%32))&g)+uint32(_consts[160]))
hc= *_i64(a,uint32(int32(uint32(ai)>>(uint(s)%32))&g)+uint32(_consts[161]))
hd= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[155]))
he= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[156]))
hf= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[157]))
hg= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[158]))
hh= *_i64(a,uint32(as)+uint32(_consts[158]))
hi= *_i64(a,uint32(af<<(uint(d)%32)&g)+uint32(_consts[158]))
bY=ha^(hb^(hc^(hd^(he^(hf^(hg^(hh^hi)))))))
hj= *_i64(a,uint32(cQ<<(uint(d)%32))+uint32(_consts[159]))
hk= *_i64(a,uint32(cR<<(uint(d)%32))+uint32(_consts[160]))
hl= *_i64(a,uint32(cS<<(uint(d)%32))+uint32(_consts[161]))
hm= *_i64(a,uint32(cT<<(uint(d)%32))+uint32(_consts[155]))
hn= *_i64(a,uint32(cU<<(uint(d)%32))+uint32(_consts[156]))
ho= *_i64(a,uint32(cV<<(uint(d)%32))+uint32(_consts[157]))
hp= *_i64(a,uint32(cW<<(uint(d)%32))+uint32(_consts[158]))
hq= *_i64(a,uint32(cX<<(uint(d)%32))+uint32(_consts[162]))
bZ=bY^(hj^(hk^(hl^(hm^(hn^(ho^(hp^hq)))))))
*_i64(a,uint32(b))=bZ
aR=as+8
if aR!=16464{H=bY
I=bO
J=bM
K=bK
L=bW
N=bU
O=bS
P=bQ
as=aR
goto s
}
if aP!=0{goto t
}
hr= *_i64(a,uint32(j))
hs= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=hr^hs^bZ
ht= *_i64(a,uint32(j)+8)
hu= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=ht^hu^bP
hv= *_i64(a,uint32(j)+16)
hw= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=hv^hw^bN
hx= *_i64(a,uint32(j)+24)
hy= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=hx^hy^bL
hz= *_i64(a,uint32(j)+32)
hA= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=hz^hA^bX
hB= *_i64(a,uint32(j)+40)
hC= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=hB^hC^bV
hD= *_i64(a,uint32(j)+48)
hE= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=hD^hE^bT
hF= *_i64(a,uint32(j)+56)
hG= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=hF^hG^bR
u:aY=aQ-1
if aY!=0{j=j- -64
aQ=aY
goto p
}
av=0
goto g
q:be= *_i64(a,uint32(j)+56)
*_i64(a,uint32(b)+56)=be
bf= *_i64(a,uint32(j)+48)
*_i64(a,uint32(b)+48)=bf
bg= *_i64(a,uint32(j)+40)
*_i64(a,uint32(b)+40)=bg
bh= *_i64(a,uint32(j)+32)
*_i64(a,uint32(b)+32)=bh
bi= *_i64(a,uint32(j)+24)
*_i64(a,uint32(b)+24)=bi
bj= *_i64(a,uint32(j)+16)
*_i64(a,uint32(b)+16)=bj
bk= *_i64(a,uint32(j)+8)
*_i64(a,uint32(b)+8)=bk
bl= *_i64(a,uint32(l0))
fc= *_i64(a,uint32(j))
*_i64(a,uint32(b))=bl^fc
bm= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=bm^bk
bn= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=bn^bj
bo= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=bo^bi
bp= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=bp^bh
bq= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=bq^bg
br= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b)+48)=br^bf
bs= *_i64(a,uint32(l0)+56)
bB=bl
bC=bm
bD=bn
bE=bo
bF=bp
bG=bq
bH=br
bI=bs
bJ=bs^be
goto r
t:Z= -64
v:aS=l0+Z
at= -64
aT=aS-at
dS=int32(*_u8(a,uint32(aT)))
aU=j+Z
dT=int32(*_u8(a,uint32(aU-at)))
aV=b+Z
dU=int32(*_u8(a,uint32(aV-at)))
dV=dS^(dT^dU)
*_u8(a,uint32(aT))=uint8(dV)
au=65
aW=aS+au
dW=int32(*_u8(a,uint32(aW)))
dX=int32(*_u8(a,uint32(aU+au)))
dY=int32(*_u8(a,uint32(aV+au)))
dZ=dW^(dX^dY)
*_u8(a,uint32(aW))=uint8(dZ)
aX=Z+2
if aX!=0{Z=aX
goto v
}
goto u
i:b0= *_i64(a,uint32(k)+56)
*_i64(a,uint32(c)+56)=b0
b1= *_i64(a,uint32(k)+48)
*_i64(a,uint32(c)+48)=b1
b2= *_i64(a,uint32(k)+40)
*_i64(a,uint32(c)+40)=b2
b3= *_i64(a,uint32(k)+32)
*_i64(a,uint32(c)+32)=b3
b4= *_i64(a,uint32(k)+24)
*_i64(a,uint32(c)+24)=b4
b5= *_i64(a,uint32(k)+16)
*_i64(a,uint32(c)+16)=b5
b6= *_i64(a,uint32(k)+8)
*_i64(a,uint32(c)+8)=b6
b7= *_i64(a,uint32(l0))
hH= *_i64(a,uint32(k))
*_i64(a,uint32(c))=b7^hH
b8= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(c)+8)=b8^b6
b9= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(c)+16)=b9^b5
ca= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(c)+24)=ca^b4
cb= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(c)+32)=cb^b3
cc= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(c)+40)=cc^b2
cd= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(c)+48)=cd^b1
ce= *_i64(a,uint32(l0)+56)
cn=b7
co=b8
cp=b9
cq=ca
cr=cb
cs=cc
ct=cd
cu=ce
cv=ce^b0
goto j
l:aa= -64
w:a5=l0+aa
aF= -64
a6=a5-aF
e3=int32(*_u8(a,uint32(a6)))
a7=k+aa
e4=int32(*_u8(a,uint32(a7-aF)))
a8=c+aa
e5=int32(*_u8(a,uint32(a8-aF)))
e6=e3^(e4^e5)
*_u8(a,uint32(a6))=uint8(e6)
aG=65
a9=a5+aG
e7=int32(*_u8(a,uint32(a9)))
e8=int32(*_u8(a,uint32(a7+aG)))
e9=int32(*_u8(a,uint32(a8+aG)))
fa=e7^(e8^e9)
*_u8(a,uint32(a9))=uint8(fa)
ba=aa+2
if ba!=0{aa=ba
goto w
}
goto m
o:return 0
}
func Fn22938(m*base.Module,l0 int32)int32{a:=m.M
var v,b,c,e,g,w,x,y,z,A,B,q,C,D,E,F int32
var G,H,k,o,I,J,K,L,N,O,P,Q,R,l,h,f int32
var S,T,r,i,d,U,V,s,W,X,j,Y,p,t,Z,aa int32
var u,ab,ac,ad,ae,af,ag,n int32
var ah,ai int64
v= *_i32(a,uint32(l0)+48)
if v!=0{n=0
goto a
}
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(b)+56)
e= *_i32(a,uint32(b)+72)
g= *_i32(a,uint32(e)+20)
w=int32(*_u8(a,uint32(e)+28))
if w&4==0{goto b
}
x= *_i32(a,uint32(g)+28)
y= *_i32(a,uint32(e)+24)
if uint32(x)<uint32(y){goto b
}
z= *_i32(a,uint32(g)+104)
if z==0{goto f
}
A=Fn22942(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
k=A
d:if k!=0{n=k
goto a
}
f:o=0
ah= *(*int64)(unsafe.Add(a,_consts[163]))
*_i64(a,uint32(c)+8)=ah
ai= *(*int64)(unsafe.Add(a,_consts[164]))
*_i64(a,uint32(c))=ai
I= *_i32(a,uint32(l0)+36)
J=int32(uint32(I)>>8)
*_u8(a,uint32(c)+16)=uint8(J)
K=int32(*_u16(a,uint32(l0)+38))
*_u8(a,uint32(c)+17)=uint8(K)
L=257
*_u16(a,uint32(c)+18)=uint16(L)
N= *_i32(a,uint32(l0)+40)
O= *_i32(a,uint32(l0)+36)
P=8256
*_u16(a,uint32(c)+21)=uint16(P)
Q=32
*_u8(a,uint32(c)+23)=uint8(Q)
R=O-N
*_u8(a,uint32(c)+20)=uint8(R)
base.MemoryFill(m,c+24,o,int32(76))
l=int32(*_u8(a,uint32(b)+9))
h= *_i32(a,uint32(b)+56)
f= *_i32(a,uint32(b)+52)
S=int32(*_u8(a,uint32(f)+24))
if S&12==o{goto e
}
T= *_i32(a,uint32(f)+40)
r=T-l
if r==0{goto e
}
base.MemoryFill(m,h+l,int32(0),r)
e:i=h+l
d=0
*_u8(a,uint32(i)+7)=uint8(d)
*_i32(a,uint32(i)+1)=d
U=13
*_u8(a,uint32(i))=uint8(U)
V= *_i32(a,uint32(f)+40)
s=8
W=int32(uint32(V)>>(uint(s)%32))
*_u8(a,uint32(i)+5)=uint8(W)
X= *_i32(a,uint32(f)+40)
*_u8(a,uint32(i)+6)=uint8(X)
*_u8(a,uint32(b)+10)=uint8(d)
j=1
*_u8(a,uint32(b)+8)=uint8(j)
*_i32(a,uint32(b)+80)=15571
*_i32(a,uint32(b)+76)=15572
Y=257
*_u16(a,uint32(b)+1)=uint16(Y)
p=l+s
*_u16(a,uint32(b)+18)=uint16(p)
*_i32(a,uint32(b)+68)=h
*_i32(a,uint32(b)+64)=h+p
t= *_i32(a,uint32(b)+52)
Z=int32(*_u8(a,uint32(t)+21))
*_u8(a,uint32(b)+11)=uint8(Z)
aa= *_i32(a,uint32(t)+30)
*_i32(a,uint32(b)+14)=aa
u= *_i32(a,uint32(f)+36)
*_i32(a,uint32(b)+60)=h+u
ab=u-j
*_u16(a,uint32(b)+26)=uint16(ab)
*_u8(a,uint32(b)+12)=uint8(d)
*_u16(a,uint32(b)+24)=uint16(d)
ac= *_i32(a,uint32(f)+40)
*_i32(a,uint32(b)+20)=(ac-p)&65535
*_u8(a,uint32(b))=uint8(j)
ad=int32(*_u16(a,uint32(l0)+24))
ae=ad|2
*_u16(a,uint32(l0)+24)=uint16(ae)
af=int32(*_u8(a,uint32(l0)+17))
*_u8(a,uint32(c)+55)=uint8(af)
*_u8(a,uint32(c)+54)=uint8(d)
*_u16(a,uint32(c)+52)=uint16(d)
ag=int32(*_u8(a,uint32(l0)+18))
*_u8(a,uint32(c)+67)=uint8(ag)
*_u8(a,uint32(c)+66)=uint8(d)
*_u16(a,uint32(c)+64)=uint16(d)
*_i32(a,uint32(l0)+48)=j
*_u8(a,uint32(c)+31)=uint8(j)
n=o
a:return n
b:q= *_i32(a,uint32(g)+44)
if q!=0{n=q
goto a
}
C= *_i32(a,uint32(g)+156)
D= *_i32(a,uint32(g)+168)
if uint32(D)<uint32(C){goto g
}
G=Fn22944(m,e)
a=m.M
H=m.ExcPending
if H==0{k=G
goto d
}
c:return 0
g:E=Fn22943(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
k=E
goto d
}
func Fn23370(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,b,u,v,w,x,f,y,z,g,A,B,C,D int32
var E,F,G,j,H,I,J,d,K,L,N,O,P,h,Q,R int32
var S,i,T,U,V,W,X,Y,e,c,k,Z,aa,ab,ac,l int32
var ad int32
var n,o,p,q int64
_=R
r=m.G0
s=m.G4
if r-s<65536{goto g
}
t=m.G0
m.G0=t-32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto h
}
F= *(*int32)(unsafe.Add(a,_consts[165]))
if F!=0{goto i
}
U= *(*int32)(unsafe.Add(a,_consts[166]))
V=m.T0[U].(func(*base.Module,int32)int32)(m,224)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e=V
e:if e!=0{c=e
goto b
}
c:l=7
j:ad=m.G0
m.G0=ad+32
return l
g:base.Wasm_trap_unreachable()
for{}
b:k=0
base.MemoryFill(m,c,k,int32(224))
Z=1
*_u8(a,uint32(c)+64)=uint8(Z)
*_i64(a,uint32(c)+56)=0
*_i64(a,uint32(c)+48)=100
*_i32(a,uint32(c)+44)=c+66
*_i32(a,uint32(l1))=c
aa= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(c)+36)=aa
ab=int32(*_u8(a,uint32(l0)+16))
*_u8(a,uint32(c)+22)=uint8(ab)
ac=int32(*_u8(a,uint32(l0)+17))
*_u8(a,uint32(c)+21)=uint8(ac)
l=k
goto j
f:X=Fn23054(m,b,224)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e=X
goto e
h:u=int32(*_u16(a,uint32(b)+308))
if uint32(u)<=223{goto k
}
f= *_i32(a,uint32(b)+336)
if f!=0{goto l
}
g= *_i32(a,uint32(b)+332)
if g!=0{goto m
}
C= *_i32(a,uint32(b)+328)
*_i32(a,uint32(b)+328)=C+1
D=Fn23054(m,b,224)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=D
goto e
k:v= *_i32(a,uint32(b)+304)
if v==0{goto n
}
x=int32(*_u8(a,uint32(b)+87))
if x==0{goto f
}
goto c
n:w= *_i32(a,uint32(b)+324)
*_i32(a,uint32(b)+324)=w+1
goto f
l:y= *_i32(a,uint32(f))
*_i32(a,uint32(b)+336)=y
z= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+320)=z+1
c=f
goto b
m:A= *_i32(a,uint32(g))
*_i32(a,uint32(b)+332)=A
B= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+320)=B+1
c=g
goto b
a:return 0
i:G= *(*int32)(unsafe.Add(a,_consts[167]))
j=m.T0[G].(func(*base.Module,int32)int32)(m,224)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[168]))
if uint32(I)<=223{goto o
}
p:n= *(*int64)(unsafe.Add(a,_consts[169]))
if n<=0{goto d
}
o=base.I64_extend_i32_s(j)
p=int64(*(*uint32)(unsafe.Add(a,_consts[170])))
if n-o<=p{goto q
}
*(*int32)(unsafe.Add(a,_consts[171]))=0
d:J= *(*int32)(unsafe.Add(a,_consts[166]))
d=m.T0[J].(func(*base.Module,int32)int32)(m,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if d==0{goto c
}
L= *(*int32)(unsafe.Add(a,_consts[172]))
N=m.T0[L].(func(*base.Module,int32)int32)(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[170]))
h=N+P
*(*int32)(unsafe.Add(a,_consts[170]))=h
Q= *(*int32)(unsafe.Add(a,_consts[173]))
if uint32(Q)<uint32(h){goto r
}
s:R=28166884
S= *(*int32)(unsafe.Add(a,_consts[174]))
i=S+1
*(*int32)(unsafe.Add(a,_consts[174]))=i
T= *(*int32)(unsafe.Add(a,_consts[175]))
if uint32(i)<=uint32(T){c=d
goto b
}
*(*int32)(unsafe.Add(a,_consts[175]))=i
c=d
goto b
o: *(*int32)(unsafe.Add(a,_consts[168]))=224
goto p
q: *(*int32)(unsafe.Add(a,_consts[171]))=1
q= *(*int64)(unsafe.Add(a,_consts[176]))
if q==0{goto d
}
if p<q-o{goto d
}
goto c
r: *(*int32)(unsafe.Add(a,_consts[173]))=h
goto s
}
func Fn23416(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,z,d,b,A,n,h,B,e,f,g,o,p,C,q,r int32
var s,D,t,E,F,G,H,I,u,J,v,i,w,K,L,N int32
var O,P,j,Q,x,y,R,c,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,k,aj,ak int32
_,_,_=ad,af,aj
if l2==0{goto b
}
l= *_i32(a,uint32(l2))
if l==0{goto b
}
z= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l2)+4)
b=Fn22872(m,z,base.I64_extend_i32_u(d)+1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b==0{goto b
}
if d!=0{goto h
}
i:n=0
*_u8(a,uint32(d+b))=uint8(n)
h=int32(*_u8(a,uint32(b)))
B=int32(*_i8(a,uint32(h)+uint32(_consts[177])))
if B<n{goto j
}
k:t= *_i32(a,uint32(l0)+8)
if t==0{goto l
}
v=t
m:i= *_i32(a,uint32(l0))
w= *_i32(a,uint32(i)+364)
if w==0{goto c
}
K=int32(*_u8(a,uint32(i)+181))
if K!=0{goto c
}
L=int32(*_u8(a,uint32(l0)+220))
if L!=0{goto c
}
N= *_i32(a,uint32(i)+368)
O= *_i32(a,uint32(l1<<2)+uint32(_consts[178]))
P= *_i32(a,uint32(l0)+260)
j=m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,N,32,O,b,0,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if j==1{goto n
}
if j&-3==0{goto o
}
x=1
y=8720278
p:Fn22913(m,l0,y,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0)+12)=x
d:c= *_i32(a,uint32(l0))
if c==0{goto e
}
S= *_i32(a,uint32(c)+356)
if uint32(S)<=uint32(b){goto f
}
T= *_i32(a,uint32(c)+348)
if uint32(T)<=uint32(b){goto q
}
V= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(V){goto f
}
W= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=W
*_i32(a,uint32(c)+336)=b
return
b:return
a:return
h:base.MemoryCopy(m,b,l,d)
goto i
j:if h==91{goto r
}
e=h
s:f=1
g=b
t:o=int32(*_u8(a,uint32(f+b)))
if e==o{goto u
}
q=f
r=o
v: *_u8(a,uint32(g))=uint8(r)
s=1
f=q+s
g=g+s
goto t
r:e=93
goto s
w:D=0
*_u8(a,uint32(g))=uint8(D)
goto k
u:p=f+1
C=int32(*_u8(a,uint32(b+p)))
if C!=e{goto w
}
q=p
r=e
goto v
c:k=0
aj=Fn23478(m,v,k,l1,k,k,b,-7)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
l:E= *_i32(a,uint32(l0)+120)
if E!=0{goto g
}
F= *_i32(a,uint32(l0))
G=int32(*_u8(a,uint32(F)+80))
if G&8!=0{goto g
}
H=int32(*_u16(a,uint32(l0)+27))
I=H|128
*_u16(a,uint32(l0)+27)=uint16(I)
g:u=Fn23043(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if u==0{goto d
}
v=u
goto m
o:if j==0{goto c
}
goto d
n:x=23
y=9021922
goto p
e:Z= *(*int32)(unsafe.Add(a,_consts[165]))
if Z!=0{goto x
}
y:ah= *(*int32)(unsafe.Add(a,_consts[179]))
m.T0[ah].(func(*base.Module,int32))(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return
f:X= *_i32(a,uint32(c)+528)
if X==0{goto e
}
Fn22852(m,c,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return
q:U= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=U
*_i32(a,uint32(c)+344)=b
return
x:aa= *(*int32)(unsafe.Add(a,_consts[172]))
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=28166848
ae= *(*int32)(unsafe.Add(a,_consts[170]))
*(*int32)(unsafe.Add(a,_consts[170]))=ae-ab
af=28166884
ag= *(*int32)(unsafe.Add(a,_consts[174]))
*(*int32)(unsafe.Add(a,_consts[174]))=ag-1
goto y
}
func Fn23861(m*base.Module,l0 int32){a:=m.M
var k,l,n,b,e,o,p,q,r,f,s,t,h,u,g,v int32
var w,x,y,d,z,A,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,i,c,j,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj int32
_,_,_,_,_=p,K,N,ac,ae
k=m.G0
l=m.G4
if k-l<65536{goto i
}
n=m.G0
m.G0=n-32
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+8)
if e!=0{goto j
}
k:f= *_i32(a,uint32(l0)+248)
if f==0{goto c
}
s= *_i32(a,uint32(b)+528)
if s==0{goto l
}
m:Fn22849(m,b,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:g= *_i32(a,uint32(l0)+252)
if g!=0{goto n
}
x= *_i32(a,uint32(l0)+256)
Fn22848(m,b,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
if d==0{goto b
}
if b==0{goto e
}
z= *_i32(a,uint32(b)+356)
if uint32(z)<=uint32(d){goto f
}
A= *_i32(a,uint32(b)+348)
if uint32(A)<=uint32(d){goto o
}
C= *_i32(a,uint32(b)+352)
if uint32(d)<uint32(C){goto f
}
D= *_i32(a,uint32(b)+336)
*_i32(a,uint32(d))=D
*_i32(a,uint32(b)+336)=d
b:i= *_i32(a,uint32(l0)+280)
if i!=0{goto p
}
q:Fn22932(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=m.G0
m.G0=aj+32
return
i:base.Wasm_trap_unreachable()
for{}
j:o=int32(*_u8(a,uint32(e)+151))
if o!=0{goto r
}
s:Fn22850(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto k
r:p=Fn22911(m,e)
a=m.M
q=m.ExcPending
if q==0{goto s
}
a:return
l:t= *_i32(a,uint32(f)+24)
h=t-1
*_i32(a,uint32(f)+24)=h
if h!=0{goto c
}
goto m
n:v= *_i32(a,uint32(g)+20)
*_i32(a,uint32(l0)+252)=v
Fn23261(m,b,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
e:G= *(*int32)(unsafe.Add(a,_consts[165]))
if G!=0{goto t
}
u:P= *(*int32)(unsafe.Add(a,_consts[179]))
m.T0[P].(func(*base.Module,int32))(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
f:E= *_i32(a,uint32(b)+528)
if E==0{goto e
}
Fn22852(m,b,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
o:B= *_i32(a,uint32(b)+344)
*_i32(a,uint32(d))=B
*_i32(a,uint32(b)+344)=d
goto b
t:H= *(*int32)(unsafe.Add(a,_consts[172]))
I=m.T0[H].(func(*base.Module,int32)int32)(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=28166848
L= *(*int32)(unsafe.Add(a,_consts[170]))
*(*int32)(unsafe.Add(a,_consts[170]))=L-I
N=28166884
O= *(*int32)(unsafe.Add(a,_consts[174]))
*(*int32)(unsafe.Add(a,_consts[174]))=O-1
goto u
p:c=i
v:j= *_i32(a,uint32(c)+12)
if b==0{goto g
}
R= *_i32(a,uint32(b)+356)
if uint32(R)<=uint32(c){goto h
}
S= *_i32(a,uint32(b)+348)
if uint32(S)<=uint32(c){goto w
}
U= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(U){goto h
}
V= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=V
*_i32(a,uint32(b)+336)=c
d:if j!=0{c=j
goto v
}
goto q
g:Y= *(*int32)(unsafe.Add(a,_consts[165]))
if Y!=0{goto x
}
y:ag= *(*int32)(unsafe.Add(a,_consts[179]))
m.T0[ag].(func(*base.Module,int32))(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto d
h:W= *_i32(a,uint32(b)+528)
if W==0{goto g
}
Fn22852(m,b,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto d
w:T= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=T
*_i32(a,uint32(b)+344)=c
goto d
x:Z= *(*int32)(unsafe.Add(a,_consts[172]))
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=28166848
ad= *(*int32)(unsafe.Add(a,_consts[170]))
*(*int32)(unsafe.Add(a,_consts[170]))=ad-aa
ae=28166884
af= *(*int32)(unsafe.Add(a,_consts[174]))
*(*int32)(unsafe.Add(a,_consts[174]))=af-1
goto y
}
func Fn23922(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,s,y,z,i int64
var f,c,W,X,Y,Z,aa,ab,ac,k,A,B,ad,ae,af,ag int32
var g,j,o,ah,ai,C,aj,ak,al,am,l,h,D,an,ao,t int32
var E,u,F,ap,v,b,d,G,aq,ar,p,H,I,as,at,au int32
var av,aw,ax,J,K,L,ay,az,aA,aB,n,w,q,aC,N,O int32
var P,Q,aD,aE,aF,aG,R,aH,aI,aJ,x,S,T,U,V,aK int32
var r,aL,aM,aN int32
e=0
f=m.G0
c=f+ -64
m.G0=c
*_i64(a,uint32(c)+56)=e
*_i64(a,uint32(c)+48)=e
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
W= *_i32(a,uint32(l0))
X= *_i32(a,uint32(W)+20)
*_i32(a,uint32(c)+24)=X
Y= *_i32(a,uint32(l2))
Z=Fn23374(m,Y,f+-56)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z!=0{goto l
}
k= *_i32(a,uint32(l2))
if k==0{goto d
}
A=int32(*_u16(a,uint32(k)+16))
B=514
if A&B!=B{goto i
}
ad=int32(*_u8(a,uint32(k)+18))
if ad!=1{goto i
}
ae= *_i32(a,uint32(k)+8)
g=ae
m: *_i32(a,uint32(c)+20)=g
if g==0{goto d
}
j= *_i32(a,uint32(l2))
o=int32(*_u16(a,uint32(j)+16))
if o&2==0{goto j
}
ah=int32(*_u8(a,uint32(j)+18))
if ah!=1{goto j
}
ai= *_i32(a,uint32(j)+12)
l=ai
h=g
f: *_i32(a,uint32(c)+28)=l
D=Fn23375(m,f+-56,0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
ao=int32(*_u8(a,uint32(c)+43))
if ao!=0{goto g
}
if D<=0{goto g
}
t=D-1
n:E=1
u=t+E
F=int32(*_u8(a,uint32(t+h+E)))
ap=int32(*_u8(a,uint32(F)+uint32(_consts[180])))
if ap!=0{t=u
goto n
}
if F==0{i=e
goto e
}
v=h+u
b=0
c:d=v+b
G=int32(*_u8(a,uint32(d)))
switch G-9{case 0,1,2,3,4,23:goto o
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto a
case 38:goto p
default:}
switch G-194{case 0:goto q
default:case 31:goto r
case 32:goto s
case 33:goto t
case 45:goto u
}
a:Q=b+u
aD=int32(*_u8(a,uint32(Q+h)))
if aD!=0{goto g
}
aE=1
*_u8(a,uint32(c)+45)=uint8(aE)
if 0<Q{i=e
goto e
}
g:Fn23377(m,f+-56)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
aG=int32(*_u8(a,uint32(c)+43))
if aG==0{goto v
}
Fn23377(m,f+-56)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
Fn22993(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
d:m.G0=c- -64
return
e:Fn23377(m,f+-56)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
r= *_i32(a,uint32(l0))
aL=int32(*_u8(a,uint32(r)+17))
if aL&144!=0{goto w
}
aN=4
*_u16(a,uint32(r)+16)=uint16(aN)
*_i64(a,uint32(r))=i
goto d
b:return
l:ab= *_i32(a,uint32(c)+12)
ac=Fn23386(m,f+-56,0,ab,1)
a=m.M
i=base.I64_extend_i32_u(ac)
goto e
i:if A&1!=0{goto d
}
af=Fn22866(m,k,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
g=af
goto m
j:if o&16!=0{goto x
}
if o&1!=0{l=0
h=g
goto f
}
ak=Fn22983(m,j,1)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
am= *_i32(a,uint32(c)+20)
l=ak
h=am
goto f
x:C= *_i32(a,uint32(j)+12)
if o&1024==0{l=C
h=g
goto f
}
aj= *_i32(a,uint32(j))
l=aj+C
h=g
goto f
y:n=b+2
z:w=v+n
q=int32(*_u8(a,uint32(w)))
if q!=226{goto A
}
aC=int32(*_u8(a,uint32(w+1)))
if aC!=128{goto h
}
N=int32(*_u8(a,uint32(w+2)))
if N&254==168{goto B
}
h:n=n+1
goto z
q:aB=int32(*_u8(a,uint32(d+1)))
if aB!=160{goto a
}
b=b+2
goto c
r:az=int32(*_u8(a,uint32(d+1)))
if az!=154{goto a
}
aA=int32(*_u8(a,uint32(d+2)))
if aA!=128{goto a
}
b=b+3
goto c
s:ax=int32(*_u8(a,uint32(d+1)))
switch ax-128{case 0:goto C
case 1:goto D
default:goto a
}
t:av=int32(*_u8(a,uint32(d+1)))
if av!=128{goto a
}
aw=int32(*_u8(a,uint32(d+2)))
if aw!=128{goto a
}
b=b+3
goto c
u:at=int32(*_u8(a,uint32(d+1)))
if at!=187{goto a
}
au=int32(*_u8(a,uint32(d+2)))
if au!=191{goto a
}
b=b+3
goto c
p:aq=int32(*_u8(a,uint32(d+1)))
switch aq-42{case 0:goto E
default:goto a
case 5:goto y
}
o:b=b+1
goto c
E:ar=int32(*_u8(a,uint32(d+2)))
if ar==0{goto a
}
p=b+4
F:H=v+p
I=int32(*_u8(a,uint32(H-1)))
if I!=47{goto G
}
as=int32(*_u8(a,uint32(H-2)))
if as==42{b=p
goto c
}
H:p=p+1
goto F
G:if I==0{goto a
}
goto H
D:ay=int32(*_u8(a,uint32(d+2)))
if ay!=159{goto a
}
b=b+3
goto c
C:J=int32(*_u8(a,uint32(d+2)))
if 0<=base.I32_extend8_s(J){goto a
}
K=J&255
if 139<=uint32(K){goto I
}
J:b=b+3
goto c
I:L=K-168
if 7<uint32(L){goto a
}
if int32(1)<<(uint(L)%32)&131==0{goto a
}
goto J
k:b=O+base.B2i32(P!=0)
goto c
B:O=n+2
P=N
goto k
A:if 13<uint32(q){goto h
}
if int32(1)<<(uint(q)%32)&9217==0{goto h
}
O=n
P=q
goto k
K:aJ= *_i32(a,uint32(c)+20)
x=aJ
S=R
s=e
L:T=int32(*_i8(a,uint32(x)))
if T!=0{goto M
}
z=s
N:i=z+1
goto e
v:R= *_i32(a,uint32(c)+36)
if R!=0{goto K
}
i=1
goto e
M:U=1
y=s+base.I64_extend_i32_u(base.B2i32(-65<T))
V=S-U
if V!=0{x=x+U
S=V
s=y
goto L
}
z=y
goto N
w:Fn22916(m,r,i)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
goto d
goto d
}
func Fn24165(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var af,f,ag,ah,ai,s,l,aj,n,ak,t,al,B,am,an,h int32
var C,ao,ap,aq,D,E,F,ar,u,G,as,at,au,i,o,v int32
var H,j,av,g,I,J,aw,K,w,L,N,O,b,c,x,P int32
var Q,R,y,S,k,T,p,U,z,V,W,A,q,X,Y,Z int32
var aa,ab,ac,ax,ad,d,ay,r,e int32
var ae,az int64
af=m.G0
f=af-16
m.G0=f
ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(ag)+12)
ai= *_i32(a,uint32(ah)+68)
if ai==2{goto g
}
j=Fn24163(m,l0,l1,l2,f+4)
a=m.M
av=m.ExcPending
if av!=0{goto f
}
if j!=0{e=j
goto a
}
g= *_i32(a,uint32(l2))
I= *_i32(a,uint32(f)+4)
if g!=0{goto h
}
J=0
i: *_i32(a,uint32(l2)+4)=J
if I<=0{goto j
}
aw=int32(*_u8(a,uint32(g)))
if aw==1{goto k
}
*_i32(a,uint32(l3))=0
e=j
a:m.G0=f+16
return e
g:s=25
if l1<0{e=s
goto a
}
l= *_i32(a,uint32(l0)+52)
if l==0{e=s
goto a
}
aj= *_i32(a,uint32(l)+16)
if aj<=l1{e=s
goto a
}
n= *_i32(a,uint32(l0)+56)
if n!=0{goto l
}
an= *_i32(a,uint32(l)+20)
h= *_i32(a,uint32(an+l1<<2))
C= *_i32(a,uint32(h))
ao= *_i32(a,uint32(C)+4)
if ao!=0{goto c
}
ae= *_i64(a,uint32(C)+24)
ap= *_i32(a,uint32(l)+8)
az= *_i64(a,uint32(ap)+24)
if ae!=az{goto c
}
aq= *_i32(a,uint32(h)+8)
if aq<=0{goto c
}
D= *_i32(a,uint32(h)+40)
if D!=0{goto m
}
E= *_i32(a,uint32(h)+36)
F= *_i32(a,uint32(E)+8)
*_i32(a,uint32(l2))=F
ar= *_i32(a,uint32(E)+12)
i=F
o=ar
d:v=0
*_i32(a,uint32(l3))=v
if i!=0{goto n
}
H=v
o: *_i32(a,uint32(l2)+4)=H
Fn24166(m,l0,l2,l3)
a=m.M
e=v
goto a
l:if l1!=0{goto p
}
t=0
q:al= *_i32(a,uint32(n)+16)
B=t+al
*_i32(a,uint32(l2))=B
am= *_i32(a,uint32(n+l1<<2)+24)
i=B
o=am-t
goto d
p:ak= *_i32(a,uint32(n+l1<<2+20))
t=ak
goto q
m:G=Fn24006(m,h+20,ae,D+24,l2,f+8)
a=m.M
as=m.ExcPending
if as!=0{goto f
}
if G!=0{e=G
goto a
}
at= *_i32(a,uint32(l2))
au= *_i32(a,uint32(f)+8)
i=at
o=au
goto d
c:u=0
*_i32(a,uint32(l2))=u
i=u
o=u
goto d
f:return 0
n:H=o+i
goto o
h:J=g+I
goto i
j: *_i32(a,uint32(l3))= -1
e=j
goto a
k:K=int32(*_i8(a,uint32(g)+1))
w=K&255
if 0<=K{goto r
}
L=int32(*_i8(a,uint32(g)+2))
N=L&255
if 0<=L{goto s
}
O=int32(*_i8(a,uint32(g)+3))
if 0<=O{goto t
}
b=g+1
c=f+8
x=int32(*_i8(a,uint32(b)))
if 0<=x{goto u
}
P=255
Q=x&P
R=int32(*_i8(a,uint32(b)+1))
y=R&P
if 0<=R{goto v
}
S=int32(*_i8(a,uint32(b)+2))
k=(S&127|Q<<14)&2080895
if 0<=S{goto w
}
T=int32(*_i8(a,uint32(b)+3))
p=(y<<14|T&127)&2080895
if 0<=T{goto x
}
U=int32(*_u8(a,uint32(b)+4))
z=U|k<<14
V=base.I32_extend8_s(U)
if 0<=V{goto y
}
W=int32(*_i8(a,uint32(b)+5))
A=W&255|p<<14
q=p|k<<7
if 0<=W{goto z
}
X=int32(*_i8(a,uint32(b)+6))
Y=X&255|z<<14
if 0<=X{goto A
}
aa=int32(*_i8(a,uint32(b)+7))
ab=aa&255|A<<14
ac=Y&2080895
if 0<=aa{goto B
}
ax=int32(*_u8(a,uint32(b)+8))
ad=15
*_i64(a,uint32(c))=base.I64_extend_i32_u(ab<<8&532709120|(ax|ac<<(uint(ad)%32)))|base.I64_extend_i32_u(int32(uint32(V)>>3)&ad|q<<4)<<32
d=9
b:ay= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l3))=ay&2147483647
r=d
e: *_i32(a,uint32(l2))=g+r+1
e=j
goto a
r: *_i32(a,uint32(l3))=w
r=1
goto e
s: *_i32(a,uint32(l3))=w<<7&16256|N
r=2
goto e
t: *_i32(a,uint32(l3))=N<<7&16256|w<<14&2080768|O
r=3
goto e
u: *_i64(a,uint32(c))=base.I64_extend_i32_u(x)&255
d=1
goto b
v: *_i64(a,uint32(c))=base.I64_extend_i32_u(Q<<7&16256|y)
d=2
goto b
w: *_i64(a,uint32(c))=base.I64_extend_i32_u(k|y<<7&16256)
d=3
goto b
x: *_i64(a,uint32(c))=base.I64_extend_i32_u(p|k<<7)
d=4
goto b
y: *_i64(a,uint32(c))=base.I64_extend_i32_u(z|p<<7)|base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
d=5
goto b
z: *_i64(a,uint32(c))=base.I64_extend_i32_u(A|z<<7&266354560)|base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
d=6
goto b
A:Z=7
*_i64(a,uint32(c))=base.I64_extend_i32_u(Y&-266354561|A<<(uint(Z)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
d=Z
goto b
B: *_i64(a,uint32(c))=base.I64_extend_i32_u(ab&-266354561|ac<<7)|base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
d=8
goto b
}
func Fn24840(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aB,aC,aD,g,f,aE,h,aF,aG,aH,aI,d,aJ,aK,aL,b int32
var D,E,F,aM,G,H,I,aN,aO,i,J,K,aP,j,k,L int32
var aQ,N,l,O,aR,P,Q,R,aS,S,T,U,aT,aU,n,V int32
var W,aV,o,p,X,aW,Y,q,Z,aa,aX,aY,ab,ac,ad,aZ int32
var ae,af,ag,a0,a1,r,ah,ai,a2,s,t,aj,a3,ak,u,al int32
var a4,am,an,ao,a5,ap,aq,ar,a6,a7,v,as,at,a8,w,x int32
var au,a9,av,y,aw,ax,ba,bb,bc,bd,be,bf,z,ay,az,A int32
var bg,bh,bi,B,bj,bk,C,e,bl,bm,bn,aA,bo,bp,bq,br int32
var bs,bt,c int32
aB=m.G0
aC=m.G4
if aB-aC<65536{goto k
}
aD=m.G0
g=aD-16
m.G0=g
f=27
aE= *(*int32)(unsafe.Add(a,_consts[181]))
h=m.T0[aE].(func(*base.Module,int32,int32)int32)(m,1,24)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if h==0{c=f
goto b
}
aG=Fn24522(m,l0,8398581,h,16304)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{c=f
goto b
}
aI= *(*int32)(unsafe.Add(a,_consts[181]))
d=m.T0[aI].(func(*base.Module,int32,int32)int32)(m,1,160)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if d==0{c=f
goto b
}
aK=Fn25190(m,l1,8746198,d,16305)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{c=f
goto b
}
b=l0+804
D=34
E=0
F= *_i32(a,uint32(b))
aM=int32(*_u8(a,uint32(b)+62))
G=int32(*_u8(a,uint32(aM)+uint32(_consts[182])))
H=G&D
I= *_i32(a,uint32(F+H<<2))
if I==E{goto l
}
aN= *_i32(a,uint32(b)+4)
aO= *_i32(a,uint32(b)+8)
i=H
J=I
K=E
m:aP=int32(*_u8(a,uint32(i+aN)))
if aP==D{l=J
goto c
}
j=0
k=(i+1)&G
L= *_i32(a,uint32(F+k<<2))
if L==j{l=j
goto c
}
aQ=int32(*_u8(a,uint32(k+aO)))
N=K+1
if uint32(N&255)<=uint32(aQ){i=k
J=L
K=N
goto m
}
l=j
c:O=l
n:if O==0{goto d
}
aR= *(*int32)(unsafe.Add(a,_consts[183]))
P=34
Q=0
R= *_i32(a,uint32(b))
aS=int32(*_u8(a,uint32(b)+62))
S=int32(*_u8(a,uint32(aS)+uint32(_consts[182])))
T=S&P
U= *_i32(a,uint32(R+T<<2))
if U==Q{goto o
}
aT= *_i32(a,uint32(b)+4)
aU= *_i32(a,uint32(b)+8)
n=T
V=U
W=Q
p:aV=int32(*_u8(a,uint32(n+aT)))
if aV==P{q=V
goto e
}
o=0
p=(n+1)&S
X= *_i32(a,uint32(R+p<<2))
if X==o{q=o
goto e
}
aW=int32(*_u8(a,uint32(p+aU)))
Y=W+1
if uint32(Y&255)<=uint32(aW){n=p
V=X
W=Y
goto p
}
q=o
e:Z=q
q:aa=m.T0[aR].(func(*base.Module,int32)int32)(m,Z)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(d)+88)=aa
if aa!=0{goto d
}
Fn25191(m,l1,8746198)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
c=f
b:m.G0=g+16
return c
k:base.Wasm_trap_unreachable()
for{}
a:return 0
d:ab=35
ac=0
ad= *_i32(a,uint32(b))
aZ=int32(*_u8(a,uint32(b)+62))
ae=int32(*_u8(a,uint32(aZ)+uint32(_consts[182])))
af=ae&ab
ag= *_i32(a,uint32(ad+af<<2))
if ag==ac{goto r
}
a0= *_i32(a,uint32(b)+4)
a1= *_i32(a,uint32(b)+8)
r=af
ah=ag
ai=ac
s:a2=int32(*_u8(a,uint32(r+a0)))
if a2==ab{u=ah
goto f
}
s=0
t=(r+1)&ae
aj= *_i32(a,uint32(ad+t<<2))
if aj==s{u=s
goto f
}
a3=int32(*_u8(a,uint32(t+a1)))
ak=ai+1
if uint32(ak&255)<=uint32(a3){r=t
ah=aj
ai=ak
goto s
}
u=s
f:al=u
t:if al==0{goto g
}
a4= *(*int32)(unsafe.Add(a,_consts[183]))
am=35
an=0
ao= *_i32(a,uint32(b))
a5=int32(*_u8(a,uint32(b)+62))
ap=int32(*_u8(a,uint32(a5)+uint32(_consts[182])))
aq=ap&am
ar= *_i32(a,uint32(ao+aq<<2))
if ar==an{goto u
}
a6= *_i32(a,uint32(b)+4)
a7= *_i32(a,uint32(b)+8)
v=aq
as=ar
at=an
v:a8=int32(*_u8(a,uint32(v+a6)))
if a8==am{y=as
goto h
}
w=0
x=(v+1)&ap
au= *_i32(a,uint32(ao+x<<2))
if au==w{y=w
goto h
}
a9=int32(*_u8(a,uint32(x+a7)))
av=at+1
if uint32(av&255)<=uint32(a9){v=x
as=au
at=av
goto v
}
y=w
h:aw=y
w:ax=m.T0[a4].(func(*base.Module,int32)int32)(m,aw)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(d)+92)=ax
if ax!=0{goto g
}
bb= *_i32(a,uint32(d)+88)
bc= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[bc].(func(*base.Module,int32))(m,bb)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(d)+88)=0
Fn25191(m,l1,8746198)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
c=f
goto b
l:O=0
goto n
o:Z=0
goto q
g:bf= *_i32(a,uint32(l0)+1952)
z=bf+1
*_i32(a,uint32(h))=z
ay=Fn37997(m,z)
a=m.M
if uint32(ay)<7{goto i
}
az=ay+z
A=az-7
bg= *_i32(a,uint32(A))
bh=int32(*_u16(a,uint32(A+4)))
if bg^1887007803|(bh^15717)!=0{goto i
}
bi=0
*_u8(a,uint32(A))=uint8(bi)
B= *_i32(a,uint32(l0)+2164)
bj=int32(*_u8(a,uint32(az-1)))
bk=int32(*_u8(a,uint32(bj)+uint32(_consts[185])))
switch bk-65{case 0:goto x
default:case 3:goto y
}
C=B& -8193
j: *_i32(a,uint32(l0)+2164)=C
i: *_i64(a,uint32(h)+16)=0
e=0
*_i32(a,uint32(h)+8)=e
*_i64(a,uint32(d)+128)= -1
bl=int32(*_u8(a,uint32(l0)+1065))
*_u8(a,uint32(d)+153)=uint8(bl)
bm=int32(*_u8(a,uint32(l0)+1063))
*_u8(a,uint32(d)+154)=uint8(bm)
bn=int32(*_u8(a,uint32(l0)+1075))
if bn&64==e{c=e
goto b
}
aA= *_i32(a,uint32(l0)+2064)
if aA!=0{goto z
}
bq= *(*int32)(unsafe.Add(a,_consts[186]))
if bq<=0{c=e
goto b
}
A:br=int32(*_u8(a,uint32(d)+152))
*_i32(a,uint32(g)+4)=0
bs= *_i32(a,uint32(br<<2)+uint32(_consts[187]))
*_i32(a,uint32(g))=bs
Fn24498(m,l0,9103087,g)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
c=e
goto b
r:al=0
goto t
u:aw=0
goto w
y:C=B|16384
goto j
x:C=B|8192
goto j
z:bo= *_i32(a,uint32(aA)+4)
if bo<=0{c=e
goto b
}
bp= *(*int32)(unsafe.Add(a,_consts[186]))
if 0<bp{goto A
}
c=e
goto b
}
func Fn25200(m*base.Module,l0 int32)int32{a:=m.M
var y,b,z,c,A,d,B,e,C,f,D,g,E,h,F,i int32
var G,j,H,k,I,l,J,n,K,o,L,p,N,q,O,r int32
var P,s,Q,t,R,u,S,T,U,V,v,W,w,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,x int32
y= *(*int32)(unsafe.Add(a,_consts[181]))
b=m.T0[y].(func(*base.Module,int32,int32)int32)(m,1,40)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b!=0{goto d
}
x=0
e:return x
a:return 0
d:c= *_i32(a,uint32(l0))
if c!=0{goto f
}
g:e= *_i32(a,uint32(l0)+4)
if e!=0{goto h
}
i:g= *_i32(a,uint32(l0)+8)
if g!=0{goto j
}
k:i= *_i32(a,uint32(l0)+12)
if i!=0{goto l
}
m:k= *_i32(a,uint32(l0)+16)
if k!=0{goto n
}
o:n= *_i32(a,uint32(l0)+24)
if n!=0{goto p
}
q:p= *_i32(a,uint32(l0)+28)
if p!=0{goto r
}
s:r= *_i32(a,uint32(l0)+32)
if r!=0{goto t
}
u:t= *_i32(a,uint32(l0)+20)
if t!=0{goto v
}
c:T=int32(*_u16(a,uint32(l0)+36))
*_u16(a,uint32(b)+36)=uint16(T)
U=int32(*_u8(a,uint32(b)+38))
V=int32(*_u8(a,uint32(l0)+38))
v=U&-2|V&1
*_u8(a,uint32(b)+38)=uint8(v)
W=int32(*_u8(a,uint32(l0)+38))
w=v&-5|W&4
*_u8(a,uint32(b)+38)=uint8(w)
X=int32(*_u8(a,uint32(l0)+38))
Y=w&253|X&2
*_u8(a,uint32(b)+38)=uint8(Y)
return b
b:Z= *_i32(a,uint32(b))
aa= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[aa].(func(*base.Module,int32))(m,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+4)
ad= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[ad].(func(*base.Module,int32))(m,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+8)
Fn25407(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b)+8)
ai= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[ai].(func(*base.Module,int32))(m,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+12)
al= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[al].(func(*base.Module,int32))(m,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+16)
ao= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[ao].(func(*base.Module,int32))(m,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+20)
ar= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[ar].(func(*base.Module,int32))(m,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(b)+24)
au= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[au].(func(*base.Module,int32))(m,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b)+28)
ax= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[ax].(func(*base.Module,int32))(m,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(b)+32)
aA= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[aA].(func(*base.Module,int32))(m,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[aC].(func(*base.Module,int32))(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
x=0
goto e
f:A= *(*int32)(unsafe.Add(a,_consts[183]))
d=m.T0[A].(func(*base.Module,int32)int32)(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b))=d
if d==0{goto b
}
goto g
h:C= *(*int32)(unsafe.Add(a,_consts[183]))
f=m.T0[C].(func(*base.Module,int32)int32)(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+4)=f
if f==0{goto b
}
goto i
j:E= *(*int32)(unsafe.Add(a,_consts[183]))
h=m.T0[E].(func(*base.Module,int32)int32)(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+8)=h
if h==0{goto b
}
goto k
l:G= *(*int32)(unsafe.Add(a,_consts[183]))
j=m.T0[G].(func(*base.Module,int32)int32)(m,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+12)=j
if j==0{goto b
}
goto m
n:I= *(*int32)(unsafe.Add(a,_consts[183]))
l=m.T0[I].(func(*base.Module,int32)int32)(m,k)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+16)=l
if l==0{goto b
}
goto o
p:K= *(*int32)(unsafe.Add(a,_consts[183]))
o=m.T0[K].(func(*base.Module,int32)int32)(m,n)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+24)=o
if o==0{goto b
}
goto q
r:N= *(*int32)(unsafe.Add(a,_consts[183]))
q=m.T0[N].(func(*base.Module,int32)int32)(m,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+28)=q
if q==0{goto b
}
goto s
t:P= *(*int32)(unsafe.Add(a,_consts[183]))
s=m.T0[P].(func(*base.Module,int32)int32)(m,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+32)=s
if s==0{goto b
}
goto u
v:R= *(*int32)(unsafe.Add(a,_consts[183]))
u=m.T0[R].(func(*base.Module,int32)int32)(m,t)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+20)=u
if u==0{goto b
}
goto c
goto c
}
func Fn25913(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,U,b,e,V,t,W,u,X,v,Y,Z,aa,ab,w,x int32
var l,n,y,f,z,o,ac,ad,ae,A,B,C,D,af,ag,ah int32
var ai,aj,ak,al,am,d,g,h,i,j,E,F,G,H,I,J int32
var K,L,k,p,an,ao,ap,aq,ar,as,at,au,av,N,q,O int32
var P,aw,ax,Q,r,ay,R,az,S,s int32
var T int64
c=l1
U=m.G0
b=U+ -64
m.G0=b
e= *_i32(a,uint32(l0)+228)
if e!=0{goto i
}
j:if c==1229209940{goto k
}
ai= *_i32(a,uint32(l0)+328)
aj= *_i32(a,uint32(l0)+324)
ak= *_i32(a,uint32(l0)+320)
al= *_i32(a,uint32(l0)+316)
am= *_i32(a,uint32(l0)+332)
d=aj
g=ai
h=ak
i=al
j=am
c:if 16384<uint32(l2){k=d
goto d
}
E=l2+262
F=1
G=F<<(uint(d-F)%32)
if uint32(G)<uint32(E){k=d
goto d
}
H=G
I=d
l:J=1
K=I-J
L=int32(uint32(H)>>(uint(J)%32))
if uint32(E)<=uint32(L){H=L
I=K
goto l
}
k=K
d:p= *_i32(a,uint32(l0)+220)
if p&2==0{q=p
goto e
}
an= *_i32(a,uint32(l0)+336)
if an!=i{goto a
}
ao= *_i32(a,uint32(l0)+340)
if ao!=h{goto a
}
ap= *_i32(a,uint32(l0)+344)
if ap!=k{goto a
}
aq= *_i32(a,uint32(l0)+348)
if aq!=g{goto a
}
ar= *_i32(a,uint32(l0)+352)
if ar==j{q=p
goto e
}
a:as=Fn14995(m,l0+232)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if as!=0{goto m
}
n:av= *_i32(a,uint32(l0)+220)
N=av& -3
*_i32(a,uint32(l0)+220)=N
q=N
e:T=0
*_i64(a,uint32(l0)+244)=T
*_i64(a,uint32(l0)+232)=T
O=l0+232
if q&2==0{goto o
}
Q=Fn14996(m,O)
a=m.M
if Q!=0{r=Q
goto f
}
p: *_i32(a,uint32(l0)+228)=c
s=0
g:m.G0=b- -64
return s
q: *_i32(a,uint32(l0)+256)=9197995
s= -2
goto g
i:V=8250
*_u16(a,uint32(b)+4)=uint16(V)
*_u8(a,uint32(b)+9)=uint8(e)
t=8
W=int32(uint32(e)>>(uint(t)%32))
*_u8(a,uint32(b)+8)=uint8(W)
u=16
X=int32(uint32(e)>>(uint(u)%32))
*_u8(a,uint32(b)+7)=uint8(X)
v=24
Y=int32(uint32(e)>>(uint(v)%32))
*_u8(a,uint32(b)+6)=uint8(Y)
*_u8(a,uint32(b)+3)=uint8(c)
Z=int32(uint32(c)>>(uint(t)%32))
*_u8(a,uint32(b)+2)=uint8(Z)
aa=int32(uint32(c)>>(uint(u)%32))
*_u8(a,uint32(b)+1)=uint8(aa)
ab=int32(uint32(c)>>(uint(v)%32))
*_u8(a,uint32(b))=uint8(ab)
w=10
if b==0{goto r
}
x=int32(*(*uint8)(unsafe.Add(a,_consts[188])))
if x==0{o=w
goto h
}
l=8781302
n=w
y=x
s: *_u8(a,uint32(b+n))=uint8(y)
f=n+1
z=int32(*_u8(a,uint32(l)))
if z==0{o=f
goto h
}
if uint32(f)<63{l=l+1
n=f
y=z
goto s
}
o=f
h:ac=0
*_u8(a,uint32(b+o))=uint8(ac)
r:Fn25808(m,l0,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
ae= *_i32(a,uint32(l0)+228)
if ae==1229209940{goto q
}
*_i32(a,uint32(l0)+228)=0
goto j
b:return 0
k:A= *_i32(a,uint32(l0)+308)
B= *_i32(a,uint32(l0)+304)
C= *_i32(a,uint32(l0)+300)
D= *_i32(a,uint32(l0)+296)
af=int32(*_u8(a,uint32(l0)+220))
if af&1==0{ah=int32(*_u8(a,uint32(l0)+438))
d=B
g=A
h=C
i=D
j=base.B2i32(ah!=8)
goto c
}
ag= *_i32(a,uint32(l0)+312)
d=B
g=A
h=C
i=D
j=ag
goto c
m:Fn25808(m,l0,9533537)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
goto n
f:ay= *_i32(a,uint32(l0)+256)
if ay==0{goto t
}
u:s=r
goto g
o:P=Fn14994(m,O,i,h,k,g,j)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if P!=0{r=P
goto f
}
ax= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(l0)+220)=ax|2
goto p
t:R=r+7
if uint32(R)<=9{goto v
}
S=8984415
w: *_i32(a,uint32(l0)+256)=S
goto u
v:az= *_i32(a,uint32(R<<2)+uint32(_consts[189]))
S=az
goto w
}
func Fn26163(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var u,v,Q,R,S,T,U,o,h,V,W,d,w,x,y,z int32
var A,B,X,aF,aG,b,c,i,e,C,Y,aH,j,Z,D,E int32
var aa,p,k,F,G,aI,H,aJ,aK,ab,ac,aL,ad,aM,ae,I int32
var aN,af,q,ag,aO,ah,J,aP,ai,r,aj,ak,s,K,al,am int32
var an,ao,ap,aq,ar,as,t,aQ,L,f,aR,at,l,aS,au,N int32
var av,aw,ax,ay,aT,aU,O,g,aV,az,n,aW,aA,P,aB,aC int32
var aD,aE,aX,aY int32
u=0
if u<l4{v=l4
}else{v=u
}
if 3<=v{Q=3
}else{Q=v
}
R=32
S=40
T=24
U=16
o= *_i32(a,uint32(l2<<3)+uint32(_consts[190]))
h=u
for{if h!=Q{V=0
W=2
d=base.B2i32(h!=V)<<(uint(W)%32)
w= *_i32(a,uint32(l0+U+d))
x= *_i32(a,uint32(d+(l1+R)))
y=4
z=w<<(uint(y)%32)
A= *_i32(a,uint32(d+(l0+T)))
B=A<<(uint(y)%32)
X=h<<(uint(W)%32)
aF= *_i32(a,uint32(l1+S+X))
aG= *_i32(a,uint32(X+(l0+S)))
b= *_i32(a,uint32(d+(l1+T)))
c= *_i32(a,uint32(d+(l1+U)))
i= *_i32(a,uint32(d+(l0+R)))
e=V
C=aF
for{if b<=e{break
}
Y=0
if b!=A{aH=base.I32_div_s(e*B,b)
j=(aH+l3)&15
}else{j=Y
}
Z=16
D=b-e
if Z<=D{E=Z
}else{E=D
}
aa=0
p=aa
k=c
F=Y
G=aa
for{if c<=p{break
}
if c!=w{aI=base.I32_div_s(F,c)
H=(aI+l3)&15
}else{H=0
}
aJ=base.I32_div_s(e*A,b)
aK=base.I32_div_s(G,c)
ab=aG+aJ*i+aK
ac=p+C
aL=base.B2i32(k<16)
ad=0
if base.B2i32(15<D)&base.B2i32(aL==ad)==ad{aM=base.I32_div_s(z,c)
ae=base.I32_div_s(B,b)
if k<16{I=k
}else{I=16
}
aN=m.G0
af=8640
q=aN-af
m.G0=q
ag=64
Fn26120(m,ab+i*-3,i,q,ag,o,H,aM,I,((E-1)*ae+j)>>4+8)
a=m.M
Fn26122(m,q+192,ag,ac,x,o,j,ae,I,E)
a=m.M
m.G0=q+af
}else{aO=base.I32_div_s(z,c)
ah=base.I32_div_s(B,b)
J=16
aP=m.G0
ai=8640
r=aP-ai
m.G0=r
aj=64
Fn26120(m,ab+i*-3,i,r,aj,o,H,aO,J,(15*ah+j)>>4+8)
a=m.M
Fn26122(m,r+192,aj,ac,x,o,j,ah,J,J)
a=m.M
m.G0=r+ai
}
ak=16
p=p+ak
k=k-ak
F=F+w<<8
G=z+G
continue
break
}
e=e+16
C=C+x<<(uint(y)%32)
continue
break
}
h=h+1
continue
}
break
break
}
s=0
if s<l4{K=l4
}else{K=s
}
al=l1+32
am=l1+40
an=l1+16
ao=l1+24
ap=8
aq=l1+ap
ar= *_i32(a,uint32(l1)+96)
as= *_i32(a,uint32(l1)+92)
t= *_i32(a,uint32(l1)+84)
aQ=int32(*_u8(a,uint32(l1)+140))
if aQ&ap!=0{L=am
f=s
for{if f==K{break
}
aR= *_i32(a,uint32(L))
at=0
l=base.B2i32(f!=at)<<2
aS= *_i32(a,uint32(al+l))
au= *_i32(a,uint32(l+an))
N= *_i32(a,uint32(l+ao))
if f!=0{av=ar
}else{av=at
}
aw=t>>(uint(av)%32)
if f!=0{ax=as
}else{ax=0
}
ay=t>>(uint(ax)%32)
aT= *_i32(a,uint32(l+aq))
aU= *_i32(a,uint32(l1+l))
Fn26130(m,aR,aS,au,N,aw,ay,aw+aT-N,ay+aU-au,0,N)
a=m.M
L=L+4
f=f+1
continue
break
}
}else{O=am
g=s
for{if g==K{break
}
aV= *_i32(a,uint32(O))
az=0
n=base.B2i32(g!=az)<<2
aW= *_i32(a,uint32(al+n))
aA= *_i32(a,uint32(n+an))
P= *_i32(a,uint32(n+ao))
if g!=0{aB=ar
}else{aB=az
}
aC=t>>(uint(aB)%32)
if g!=0{aD=as
}else{aD=0
}
aE=t>>(uint(aD)%32)
aX= *_i32(a,uint32(n+aq))
aY= *_i32(a,uint32(l1+n))
Fn26131(m,aV,aW,aA,P,aC,aE,aC+aX-P,aE+aY-aA,0,P)
a=m.M
O=O+4
g=g+1
continue
break
}
}
return
}
func Fn26900(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,O,c,B,P,g,Q,k,C,l,D,d,h,n,o,R int32
var E,p,S,T,U,V,W,X,Y,Z,q,e,r,s,t,f int32
var u,v,w,aa,F,x,G,i,j,H,ab,ac,I,ad,y,J int32
var z,A,ae,af,K,L,ag,ah,ai,aj,ak int32
var N int64
b=0
O=m.G0
c=O-384
m.G0=c
B= *_i32(a,uint32(l0)+uint32(_consts[191]))
P=int32(*_u8(a,uint32(B)+28))
g= *_i32(a,uint32(l0)+216)
Q=int32(*_u8(a,uint32(B)+77))
if Q!=0{goto c
}
k=3
d:C=3
if C<=k{goto e
}
l=k
f:if l<b{goto g
}
D=l
h:d=l1+24
h=b
n=g+1268
i:if h==D{goto j
}
o=4
R= *_i32(a,uint32(n))
E=0
p=base.B2i32(E<h)<<2
S= *_i32(a,uint32(g+1244+p))
T= *_i32(a,uint32(p+(g+1252)))
U= *_i32(a,uint32(p+(g+1260)))
V= *_i32(a,uint32(d-o))
W= *_i32(a,uint32(d))
Fn26793(m,d+o,P,R,S,T,U,b,b,E,V,W)
a=m.M
d=d+1336
h=h+1
n=n+o
goto i
c:k=1
goto d
j:N=0
*_i64(a,uint32(l4)+9)=N
*_i64(a,uint32(l4)+4)=N
X= *_i32(a,uint32(l0)+uint32(_consts[192]))
*_i32(a,uint32(l2)+20)=X
Y= *_i32(a,uint32(l0)+uint32(_consts[191]))
Z=int32(*_u8(a,uint32(Y)+77))
if Z!=0{goto k
}
q=3
l:e=b
m:if e==q<<2{goto n
}
ak= *_i32(a,uint32(l0+e)+uint32(_consts[193]))
*_i32(a,uint32(e+(l2+8)))=ak
e=e+4
goto m
e:l=C
goto f
g:D=b
goto h
k:q=1
goto l
n:r=l5*420+l2-396
s=l5
o:if 0<s{goto p
}
G=28
i=l5
j=l5*G+l3-G
q:if 0<i{goto r
}
I= *_i32(a,uint32(l3)+24)
if I!=0{goto s
}
t:y=l5
J=base.B2i32(I==0)
u:z=y
A=l3+20+y*28
v:if z<=1{goto w
}
K=z-1
L=A-28
ag= *(*int32)(unsafe.Add(a,_consts[194]))
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,A-48)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{z=K
A=L
goto v
}
aj= *_i32(a,uint32(L))
base.MemoryCopy(m,c+8,aj+44,int32(376))
y=K
J=0
goto u
p:t=s-1
f=l2+t*420
*_i32(a,uint32(f)+40)=l6
*_i32(a,uint32(f)+36)=17314
*_i32(a,uint32(f)+4)=l1
*_i32(a,uint32(f))=l0
u=q
v=r
w=l0+14156
x:if u==0{x=l3+t*28
*_i32(a,uint32(x)+20)=f
*_i32(a,uint32(x)+16)=l4
*_i32(a,uint32(x)+12)=17241
r=r-420
s=t
goto o
}
aa= *_i32(a,uint32(w))
*_i32(a,uint32(v))=aa
F=4
u=u-1
v=v+F
w=w+F
goto x
r: *_i32(a,uint32(j+24))=0
if i==1{goto y
}
H=27922980
z:ab= *_i32(a,uint32(H))
m.T0[ab].(func(*base.Module,int32))(m,j)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
i=i-1
j=j-28
goto q
y:H=27922984
goto z
a:return
s:ad= *_i32(a,uint32(l3)+20)
base.MemoryCopy(m,c+8,ad+44,int32(376))
goto t
w:if J&1==0{goto A
}
b:m.G0=c+384
return
A:ae= *_i32(a,uint32(l0)+44)
Fn26099(m,ae,c+8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
goto b
}
func Fn27531(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var ax,ay,az,E,b,F,G,aA,H,I,J,aB,K,aC,L,aD int32
var N,O,aE,aF,P,aG,aH,k,l,Q,n,o,R,S,aI,aJ int32
var aK,aL,T,U,V,p,q,aM,W,X,r,s,aN,aO,aP,aQ int32
var Y,c,Z,aR,aa,ab,ac,d,t,e,ad,ae,aS,aT,aU,aV int32
var af,aW,aX,ag,aY,aZ,u,v,ah,w,x,ai,aj,f,ak,a0 int32
var al,am,an,g,y,h,ao,ap,a1,a2,z,aq,ar,a3,a4,as int32
var a5,i,a6,j,a7,a8,at,a9,ba,au,bb,bc,A,B,av,C int32
var D,aw,bd int32
ax=m.G0
ay=m.G4
if ax-ay<65536{goto c
}
az=m.G0
m.G0=az-32
E= *_i32(a,uint32(l0)+uint32(_consts[195]))
b=int32(*_u8(a,uint32(l1)))
F=int32(*_u8(a,uint32(b)+uint32(_consts[196])))
G= *_i32(a,uint32(l0)+4092)
if G<0{goto d
}
H=F
e:I=int32(*_u8(a,uint32(b)+uint32(_consts[197])))
J= *_i32(a,uint32(l0)+4084)
if J<0{goto f
}
K=I
g:if H>>2<=l4{goto a
}
if K>>2<=l5{goto a
}
aC= *_i32(a,uint32(l0)+uint32(_consts[198]))
L=aC+l4
aD= *_i32(a,uint32(l0)+uint32(_consts[199]))
N=aD+l5
if l3==2{goto h
}
if l2!=0{goto i
}
s=0
j:aN=int32(*_u8(a,uint32(b)+uint32(_consts[200])))
aO=int32(*_u8(a,uint32(b)+uint32(_consts[201])))
aP=int32(*_u8(a,uint32(b)+uint32(_consts[202])))
aQ=int32(*_u8(a,uint32(int32(int64(l4>>(uint(aN)%32)<<(uint(aO)%32))+int64(l5>>(uint(aP)%32)))+l1+134)))
if aQ==l2{goto k
}
aj=1
f=E+s*6
ak=f+11654
Fn27472(m,l6+16,aj,ak,2)
a=m.M
a0=int32(*_u8(a,uint32(l6)+48))
if a0!=0{goto l
}
m:z=int32(*_u8(a,uint32(l2)+uint32(_consts[203])))
if int32(1)<<(uint(l2)%32)&99==0{goto n
}
a7= *_i32(a,uint32(l0)+uint32(_consts[199]))
a8= *_i32(a,uint32(l0)+uint32(_consts[198]))
at=z<<2
a9= *_i32(a,uint32(at)+uint32(_consts[204]))
ba= *_i32(a,uint32(at)+uint32(_consts[205]))
au=int32(*_u8(a,uint32(l2)+uint32(_consts[206])))
bb=int32(*_u8(a,uint32(au)+uint32(_consts[207])))
bc=int32(*_u8(a,uint32(au)+uint32(_consts[208])))
A=a8+l4
B=bc
o:if B!=0{goto p
}
C=a7+l5
D=bb
q:if D!=0{goto r
}
a:bd=m.G0
m.G0=bd+32
return
c:base.Wasm_trap_unreachable()
for{}
d:aA= *_i32(a,uint32(l0+24))
H=G>>(uint(aA+3)%32)+F
goto e
f:aB= *_i32(a,uint32(l0+20))
K=J>>(uint(aB+3)%32)+I
goto g
h:O=l2<<2
aE= *_i32(a,uint32(O)+uint32(_consts[204]))
aF= *_i32(a,uint32(O)+uint32(_consts[205]))
P=int32(*_u8(a,uint32(l2)+uint32(_consts[206])))
aG=int32(*_u8(a,uint32(P)+uint32(_consts[207])))
aH=int32(*_u8(a,uint32(P)+uint32(_consts[208])))
k=L
l=aH
s:if l!=0{goto t
}
n=N
o=aG
u:if o!=0{goto v
}
goto a
t: *_u8(a,uint32(k))=uint8(aE)
Q=1
k=k+Q
l=l-Q
goto s
v: *_u8(a,uint32(n))=uint8(aF)
R=1
n=n+R
o=o-R
goto u
i:S=l2<<2
aI=int32(*_u8(a,uint32(S)+uint32(_consts[204])))
aJ=int32(*_u8(a,uint32(L)))
aK=int32(*_u8(a,uint32(S)+uint32(_consts[205])))
aL=int32(*_u8(a,uint32(N)))
T=63
U=int32(*_u8(a,uint32(b)+uint32(_consts[197])))
V=int32(*_u8(a,uint32(b)+uint32(_consts[196])))
if uint32(V)<uint32(U){goto w
}
p=V
x:if base.I32_popcnt(p)!=1{r=T
goto b
}
q=base.I32_ctz(p)-3
if 4<uint32(q){r=T
goto b
}
aM=int32(*_u8(a,uint32(l2)+uint32(_consts[209])))
W=3
X=base.I32_wrap_i64(int64(base.Ui64(int64(17247175169))>>(uint(base.I64_extend_i32_u(q<<(uint(W)%32)))%64)))
r=((base.B2i32(q!=0)&base.B2i32(aM!=X&7)-X<<1)*W+24)&255
b:s=base.B2i32(uint32(aL)<uint32(aK))+base.B2i32(uint32(aJ)<uint32(aI))+r
goto j
w:p=U
goto x
k:Y=0
c=E+s*6
Z=c+11654
Fn27472(m,l6+16,Y,Z,2)
a=m.M
aR=int32(*_u8(a,uint32(l6)+48))
if aR!=0{goto y
}
z:aU= *_i32(a,uint32(l0)+uint32(_consts[199]))
aV= *_i32(a,uint32(l0)+uint32(_consts[198]))
af=l2<<2
aW= *_i32(a,uint32(af)+uint32(_consts[204]))
aX= *_i32(a,uint32(af)+uint32(_consts[205]))
ag=int32(*_u8(a,uint32(l2)+uint32(_consts[206])))
aY=int32(*_u8(a,uint32(ag)+uint32(_consts[207])))
aZ=int32(*_u8(a,uint32(ag)+uint32(_consts[208])))
u=aV+l4
v=aZ
A:if v!=0{goto B
}
w=aU+l5
x=aY
C:if x!=0{goto D
}
goto a
y:aa=4
ab=int32(*_u16(a,uint32(c)+uint32(_consts[210])))
ac=int32(uint32(ab)>>(uint(aa)%32))+aa
d=Z
t=0
E:e=int32(*_u16(a,uint32(d)))
if t<base.I32_extend8_s(Y){goto F
}
ad=e-int32(uint32(e)>>(uint(ac)%32))
G: *_u16(a,uint32(d))=uint16(ad)
ae=t+1
if 1!=ae{d=d+2
t=ae
goto E
}
aS=int32(*_u16(a,uint32(c)+uint32(_consts[210])))
aT=aS+base.B2i32(uint32(ab)<32)
*_u16(a,uint32(c)+uint32(_consts[210]))=uint16(aT)
goto z
F:ad=e+(32768-e)>>(uint(ac)%32)
goto G
B: *_u8(a,uint32(u))=uint8(aW)
ah=1
u=u+ah
v=v-ah
goto A
D: *_u8(a,uint32(w))=uint8(aX)
ai=1
w=w+ai
x=x-ai
goto C
l:al=4
am=int32(*_u16(a,uint32(f)+uint32(_consts[210])))
an=int32(uint32(am)>>(uint(al)%32))+al
g=ak
y=0
H:h=int32(*_u16(a,uint32(g)))
if y<base.I32_extend8_s(aj){goto I
}
ao=h-int32(uint32(h)>>(uint(an)%32))
J: *_u16(a,uint32(g))=uint16(ao)
ap=y+1
if 1!=ap{g=g+2
y=ap
goto H
}
a1=int32(*_u16(a,uint32(f)+uint32(_consts[210])))
a2=a1+base.B2i32(uint32(am)<32)
*_u16(a,uint32(f)+uint32(_consts[210]))=uint16(a2)
goto m
I:ao=h+(32768-h)>>(uint(an)%32)
goto J
n:aq=2
ar=z<<(uint(aq)%32)
a3= *_i32(a,uint32(ar)+uint32(_consts[211]))
a4= *_i32(a,uint32(ar)+uint32(_consts[212]))
as=l2<<(uint(aq)%32)
a5= *_i32(a,uint32(as)+uint32(_consts[211]))
i=0
K:if a5<=i{goto a
}
a6= *_i32(a,uint32(as)+uint32(_consts[212]))
j=0
L:if!(a6<=j){Fn27531(m,l0,l1,z,l3+1,l4+i,j+l5,l6)
a=m.M
j=j+a4
goto L
}
i=i+a3
goto K
p: *_u8(a,uint32(A))=uint8(a9)
av=1
A=A+av
B=B-av
goto o
r: *_u8(a,uint32(C))=uint8(ba)
aw=1
C=C+aw
D=D-aw
goto q
}
func Fn27570(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ak,al,D,b,am,h,o,p,q,an,E,ao,c,F,ap,G int32
var d,H,r,aq,ar,I,as,J,at,au,K,i,s,av,aw,ax int32
var ay,az,L,N,aA,aB,aC,aD,O,aE,P,e,aF,aG,Q,aH int32
var aI,aJ,aK,aL,f,R,j,g,t,u,k,aM,l,v,aN,S int32
var T,U,w,V,W,x,X,Y,y,Z,aa,z,ab,ac,A,ad int32
var ae,B,af,ag,C,ah,ai,aj,aO,n,aP,aQ,aR,aS int32
var aT,aU int64
ak= *_i32(a,uint32(l0)+uint32(_consts[213]))
al= *_i32(a,uint32(l0)+uint32(_consts[214]))
D=23792
b=ak+al*l2*D+l3*D
am= *_i32(a,uint32(l0)+uint32(_consts[215]))
if am==0{goto d
}
e:q= *_i32(a,uint32(l0)+uint32(_consts[216]))
an=int32(*_u8(a,uint32(q)+77))
E= *_i32(a,uint32(q)+96)
ao= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(b)+8)
F= -1
ap= *_i32(a,uint32(q)+36)
G=F<<(uint(ap)%32)
d=(ao-c+int32(int64(G)^int64(F)))&G
H=0
r=base.B2i32(d==H)
if r==H{goto f
}
g:if an!=0{goto a
}
I=l2<<2
as= *_i32(a,uint32(l0)+uint32(_consts[217]))
J= *_i32(a,uint32(I+as))
if J==0{goto b
}
at= *_i32(a,uint32(l0)+uint32(_consts[218]))
au= *_i32(a,uint32(at+I))
if au==0{goto b
}
K=c>>(uint(E)%32)
i=d>>(uint(E)%32)
s=0
av=base.B2i32(i==s)
if av==s{goto h
}
i:if i==s{goto a
}
aw= *_i32(a,uint32(l0)+uint32(_consts[218]))
ax= *_i32(a,uint32(aw+l2<<2))
base.MemoryFill(m,ax+K,int32(0),i)
a:L=l2<<2
N=0
if r==N{goto j
}
k:if r==0{goto l
}
m:O= *_i32(a,uint32(l0)+uint32(_consts[216]))
aE=int32(*_u8(a,uint32(O)+77))
if aE!=0{goto n
}
P=12
o:e=N
p:if base.B2i32(e==P)==0{goto q
}
Q=l2<<2
aH= *_i32(a,uint32(l0)+uint32(_consts[219]))
aI= *_i32(a,uint32(Q+aH))
*_i32(a,uint32(l1)+uint32(_consts[220]))=aI
aJ= *_i32(a,uint32(l0)+uint32(_consts[221]))
aK= *_i32(a,uint32(aJ+Q))
*_i32(a,uint32(l1)+uint32(_consts[222]))=aK
aL=int32(*_u8(a,uint32(l0)+uint32(_consts[223])))
if aL==1{goto r
}
s:R= *_i32(a,uint32(l1)+uint32(_consts[224]))
if R!=0{goto t
}
u:aO= *_i32(a,uint32(b))
n=aO
v:aP= *_i32(a,uint32(b)+4)
if aP<=n{goto w
}
Fn27564(m,l0,l1,l2,l3,n)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
aR= *_i32(a,uint32(l0)+uint32(_consts[216]))
aS= *_i32(a,uint32(aR)+32)
n=aS+n
goto v
d:h=0
x:if h==2464{goto e
}
o=b+h
p=0
*_i32(a,uint32(o)+uint32(_consts[225]))=p
*_i32(a,uint32(o)+uint32(_consts[226]))=p
base.MemoryFill(m,o+21368,p,int32(40))
h=h+112
goto x
f:aq= *_i32(a,uint32(l0)+uint32(_consts[227]))
ar= *_i32(a,uint32(aq+l2<<2))
base.MemoryFill(m,ar+c,int32(0),d)
goto g
b:ay= *_i32(a,uint32(l1)+uint32(_consts[228]))
Fn26098(m,ay,7,8589662,0)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
goto a
h:base.MemoryFill(m,K+J,int32(0),i)
goto i
c:return
j:aA= *_i32(a,uint32(l0)+uint32(_consts[219]))
aB= *_i32(a,uint32(aA+L))
base.MemoryFill(m,aB+c,int32(0),d)
goto k
l:aC= *_i32(a,uint32(l0)+uint32(_consts[221]))
aD= *_i32(a,uint32(aC+L))
base.MemoryFill(m,aD+c,int32(64),d)
goto m
n:P=4
goto o
q:aF= *_i32(a,uint32(l0+e)+uint32(_consts[227]))
aG= *_i32(a,uint32(aF+l2<<2))
*_i32(a,uint32(l1+e)+uint32(_consts[229]))=aG
e=e+4
goto p
r:f=0
base.MemoryFill(m,l1+7100,f,int32(4096))
*_i32(a,uint32(l1)+uint32(_consts[230]))=f
*_i32(a,uint32(l1)+uint32(_consts[231]))=f
*_u8(a,uint32(l1)+uint32(_consts[232]))=uint8(f)
*_u16(a,uint32(l1)+uint32(_consts[233]))=uint16(f)
aT= *_i64(a,uint32(O)+96)
*_i64(a,uint32(l1)+uint32(_consts[234]))=aT
goto s
t:j=R+16968
g=0
t=j
y:if g==256{goto z
}
T=1
U=int32(uint32(g)>>(uint(T)%32))
if g&T!=0{goto A
}
w=U
B:V=1
W=int32(uint32(w)>>(uint(V)%32))
if w&V!=0{goto C
}
x=W
D:X=1
Y=int32(uint32(x)>>(uint(X)%32))
if x&X!=0{goto E
}
y=Y
F:Z=1
aa=int32(uint32(y)>>(uint(Z)%32))
if y&Z!=0{goto G
}
z=aa
H:ab=1
ac=int32(uint32(z)>>(uint(ab)%32))
if z&ab!=0{goto I
}
A=ac
J:ad=1
ae=int32(uint32(A)>>(uint(ad)%32))
if A&ad!=0{goto K
}
B=ae
L:af=1
ag=int32(uint32(B)>>(uint(af)%32))
if B&af!=0{goto M
}
C=ag
N:ah=1
ai=int32(uint32(C)>>(uint(ah)%32))
if C&ah!=0{goto O
}
aj=ai
P: *_i32(a,uint32(t))=aj
g=g+1
t=t+4
goto y
z:u=j
k=0
Q:if k==256{goto u
}
aM= *_i32(a,uint32(j+k<<2))
l=1024
v=aM
R:if l!=8192{aN= *_i32(a,uint32(j+v&255<<2))
S=aN^int32(uint32(v)>>8)
*_i32(a,uint32(u+l))=S
l=l+1024
v=S
goto R
}
u=u+4
k=k+1
goto Q
A:w=U^ -2097792136
goto B
C:x=W^ -2097792136
goto D
E:y=Y^ -2097792136
goto F
G:z=aa^ -2097792136
goto H
I:A=ac^ -2097792136
goto J
K:B=ae^ -2097792136
goto L
M:C=ag^ -2097792136
goto N
O:aj=ai^ -2097792136
goto P
w:aU= *_i64(a,uint32(l1)+uint32(_consts[235]))
*_i64(a,uint32(b)+uint32(_consts[236]))=aU
return
}
func Fn29456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var h,b,l,i,n,C,D,E,o,p,q,F,G,H,I,r int32
var s,J,c,K,d,t,L,N,u,O,e,j,k,P,Q,v int32
var f int64
var R,S,T,U,V,W,X,Y,Z,aa,w,ab,ac,ad,ae,af float64
var ag,ah,ai,aj,x,ak,al,y,am,z,A,B,an,g,ao,ap float64
var aq,ar float64
h=0
b= *_i32(a,uint32(l0))
base.MemoryFill(m,l6,h,int32(40))
f=4607182418800017408
*_i64(a,uint32(l6)+64)=f
*_i64(a,uint32(l6)+56)=f
*_i64(a,uint32(l6)+48)=f
*_i64(a,uint32(l6)+40)=f
base.MemoryFill(m,l6+72,h,int32(68))
base.MemoryFill(m,l4,h,int32(240))
l=b+36564
i=l1
e:n= *_i32(a,uint32(b)+uint32(_consts[237]))
C= *_i32(a,uint32(b)+uint32(_consts[238]))
D= *_i32(a,uint32(l+C<<2))
if D<=i{goto f
}
o= *_i32(a,uint32(l0)+uint32(_consts[239]))
p= *_i32(a,uint32(n)+4)
if uint32(p)<=uint32(o){r=p
goto a
}
q=240
base.MemoryCopy(m,l4,o,q)
F= *_i32(a,uint32(l0)+uint32(_consts[239]))
*_i32(a,uint32(l0)+uint32(_consts[239]))=F+q
G= *_i32(a,uint32(b)+uint32(_consts[237]))
H= *_i32(a,uint32(G)+12)
I= *_i32(a,uint32(l0)+uint32(_consts[240]))
R= *_f64(a,uint32(b)+uint32(_consts[241]))
S= *_f64(a,uint32(b)+uint32(_consts[242]))
T=Fn29439(m,l0+442808,H,l4,I,R,S)
a=m.M
U= *_f64(a,uint32(l6))
*_f64(a,uint32(l6))=base.F64_add(T,U)
V= *_f64(a,uint32(l4)+32)
W= *_f64(a,uint32(l6)+8)
*_f64(a,uint32(l6)+8)=base.F64_add(V,W)
X= *_f64(a,uint32(l4)+88)
Y= *_f64(a,uint32(l6)+16)
*_f64(a,uint32(l6)+16)=base.F64_add(X,Y)
Z= *_f64(a,uint32(l4)+96)
aa= *_f64(a,uint32(l6)+24)
*_f64(a,uint32(l6)+24)=base.F64_add(Z,aa)
i=i+1
goto e
g: *_i32(a,uint32(l0)+uint32(_consts[239]))=l5
if uint32(l5)<uint32(r){goto h
}
i:c=l1
j:K= *_i32(a,uint32(b)+uint32(_consts[238]))
d= *_i32(a,uint32(l+K<<2))
if d<=c{goto b
}
t= *_i32(a,uint32(l0)+uint32(_consts[239]))
L= *_i32(a,uint32(b)+uint32(_consts[237]))
N= *_i32(a,uint32(L)+4)
if uint32(N)<=uint32(t){goto b
}
u=240
base.MemoryCopy(m,l4,t,u)
O= *_i32(a,uint32(l0)+uint32(_consts[239]))
*_i32(a,uint32(l0)+uint32(_consts[239]))=O+u
e=0
j=Fn29420(m,b+24208,l0+590544,e)
a=m.M
if j==e{k=e
goto c
}
w= *_f64(a,uint32(j)+72)
ab= *_f64(a,uint32(j)+56)
if base.F64_gt(w,ab)==0{k=e
goto c
}
k=base.F64_ge(w,float64(0.5))
c:P= *_i32(a,uint32(l0)+uint32(_consts[243]))
Fn29421(m,l4,l6,base.F64_convert_i32_s(l2),base.F64_convert_i32_s(l3))
a=m.M
ac= *_f64(a,uint32(l4)+40)
ad= *_f64(a,uint32(l6)+96)
*_f64(a,uint32(l6)+96)=base.F64_add(ac,ad)
ae= *_f64(a,uint32(l4)+72)
af= *_f64(a,uint32(l6)+104)
*_f64(a,uint32(l6)+104)=base.F64_add(ae,af)
ag= *_f64(a,uint32(l4)+168)
ah= *_f64(a,uint32(l6)+112)
*_f64(a,uint32(l6)+112)=base.F64_add(ag,ah)
ai= *_f64(a,uint32(l4)+24)
aj= *_f64(a,uint32(l6)+120)
*_f64(a,uint32(l6)+120)=base.F64_add(ai,aj)
x= *_f64(a,uint32(l4)+192)
if base.F64_gt(base.F64_abs(x),float64(1e-06))!=0{goto k
}
l:if k!=0{goto d
}
al= *_f64(a,uint32(l6)+56)
*_f64(a,uint32(l6)+64)=al
y=Fn29423(m,l4)
a=m.M
*_f64(a,uint32(l6)+56)=y
am= *_f64(a,uint32(l6)+40)
*_f64(a,uint32(l6)+40)=base.F64_mul(y,am)
if P+c<3{goto d
}
z= *_f64(a,uint32(l6)+48)
A=Fn29457(m,l4)
a=m.M
if base.F64_lt(z,A)!=0{goto m
}
B=A
n: *_f64(a,uint32(l6)+48)=B
d:c=c+1
goto j
a:goto g
f:E= *_i32(a,uint32(n)+4)
r=E
goto a
h:s=240
base.MemoryCopy(m,l4,l5,s)
J= *_i32(a,uint32(l0)+uint32(_consts[239]))
*_i32(a,uint32(l0)+uint32(_consts[239]))=J+s
goto i
o:if d!=0{goto p
}
q:v= *_i32(a,uint32(l6)+136)
if v!=0{goto r
}
s: *_i32(a,uint32(l7))=d
return
b:goto o
k:Q= *_i32(a,uint32(l6)+136)
*_i32(a,uint32(l6)+136)=Q+1
ak= *_f64(a,uint32(l6)+128)
*_f64(a,uint32(l6)+128)=base.F64_add(x,ak)
goto l
m:B=z
goto n
p:an= *_f64(a,uint32(l6)+96)
g=base.F64_convert_i32_s(d)
*_f64(a,uint32(l6)+96)=base.F64_div(an,g)
ao= *_f64(a,uint32(l6)+104)
*_f64(a,uint32(l6)+104)=base.F64_div(ao,g)
ap= *_f64(a,uint32(l6)+112)
*_f64(a,uint32(l6)+112)=base.F64_div(ap,g)
aq= *_f64(a,uint32(l6)+120)
*_f64(a,uint32(l6)+120)=base.F64_div(aq,g)
goto q
r:ar= *_f64(a,uint32(l6)+128)
*_f64(a,uint32(l6)+128)=base.F64_div(ar,base.F64_convert_i32_s(v))
goto s
}
func Fn30097(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32){a:=m.M
var v,H,h,j,k,l,I,J,w,x,K,L,N,n,o,p int32
var y,z,A,B,d,b,c,q,f,e,r,O,P,C,Q,R int32
var S,s,g,D,i,t,E,T int32
var U,F,V,W,u,G int64
v=0
if l3<=9{goto f
}
K= *_i32(a,uint32(l0)+12)
if K==0{goto a
}
L= *_i32(a,uint32(l0)+8)
N= *_i32(a,uint32(l0))
n=N
o=v
g:p=L+o<<4
y= *_i32(a,uint32(p)+8)
if l3<=y{goto a
}
z=l2+y
W= *_i64(a,uint32(p))
u=W+l1
A= *_i32(a,uint32(p)+12)
if A<l3{goto h
}
B=l3
i:d=B+l2
if n!=0{goto j
}
D=z
k:i=0
t=D
c:Fn30099(m,l0,i,u,l2,t,d)
a=m.M
E=o+1
T= *_i32(a,uint32(l0)+12)
if uint32(E)<uint32(T){n=i
o=E
goto g
}
a:return
f:if l3<=0{goto a
}
H= *_i32(a,uint32(l0)+uint32(_consts[244]))
h=H+l2<<3
j=v
k=l0+16
l=l2<<1
l:U= *_i64(a,uint32(k))
F=U+l1
V= *_i64(a,uint32(h))
if F<V{goto m
}
n:w=8
x=j+1
if l2+x<l2+l3{h=h+w
j=x
k=k+w
l=l+2
goto l
}
goto a
m: *_i64(a,uint32(h))=F
I= *_i32(a,uint32(l0)+uint32(_consts[245]))
J=j+1
*_u16(a,uint32(I+l))=uint16(J)
goto n
h:B=A
goto i
j:b=n
c=z
o:q= *_i32(a,uint32(b)+8)
if d<=q{s=b
goto d
}
f= *_i32(a,uint32(b)+24)
e= *_i32(a,uint32(b)+12)
if e<=c{g=c
goto b
}
G= *_i64(a,uint32(b))
if G<=u{goto p
}
if c<=q{goto q
}
*_i32(a,uint32(b)+12)=c
if e<=d{g=c
goto b
}
R= *_i32(a,uint32(b)+16)
Fn30099(m,l0,b,G,R,d,e)
a=m.M
S= *_i32(a,uint32(b)+24)
s=S
d:i=s
t=c
goto c
r:D=g
goto k
b:if f!=0{b=f
c=g
goto o
}
goto r
p:Fn30099(m,l0,b,u,l2,c,q)
a=m.M
if d<=e{i=b
t=e
goto c
}
g=e
goto b
q:if!(e<=d){*_i32(a,uint32(b)+8)=d
s=b
goto d
}
r= *_i32(a,uint32(b)+20)
if r!=0{goto s
}
*_i32(a,uint32(l0))=f
t:if f!=0{goto u
}
v:if uint32(b)<uint32(l0+32784){goto e
}
if uint32(l0+33072)<uint32(b){goto e
}
O= *_i32(a,uint32(l0)+uint32(_consts[246]))
*_i32(a,uint32(l0)+uint32(_consts[246]))=b
C=O
w: *_i32(a,uint32(b)+24)=C
Q= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=Q-1
g=c
goto b
s: *_i32(a,uint32(r)+24)=f
goto t
u: *_i32(a,uint32(f)+20)=r
goto v
e:P= *_i32(a,uint32(l0)+uint32(_consts[247]))
*_i32(a,uint32(l0)+uint32(_consts[247]))=b
C=P
goto w
}
func Fn30338(m*base.Module,l0 int32){a:=m.M
var y,z,A,b,f,g,B,C,h,D,E,F,i,G,H,c int32
var j,k,I,J,l,K,L,N,n,O,P,Q,R,S,T,U int32
var V,W,X,Y,Z,aa,ab,ac,ad,o,ae,af,ag,ah,ai,aj int32
var p,ak,al,am,an,ao,ap,aq,ar,as,d,q,r,at,au,s int32
var av,aw,ax,t,ay,az,e,u,v,aA,aB,w,aC,aD,aE,x int32
var aF,aG,aH int32
_,_,_,_=R,U,X,aa
y=m.G0
z=m.G4
if y-z<65536{goto h
}
A=m.G0
m.G0=A-32
b= *_i32(a,uint32(l0)+24)
f= *_i32(a,uint32(b))
g=1
*_i32(a,uint32(b))=f+g
B=255
*_u8(a,uint32(f))=uint8(B)
C= *_i32(a,uint32(b)+4)
h=C-g
*_i32(a,uint32(b)+4)=h
if h!=0{goto b
}
D= *_i32(a,uint32(b)+12)
E=m.T0[D].(func(*base.Module,int32)int32)(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto b
}
i= *_i32(a,uint32(l0))
*_i32(a,uint32(i)+20)=24
G= *_i32(a,uint32(i))
m.T0[G].(func(*base.Module,int32))(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:c= *_i32(a,uint32(l0)+24)
j= *_i32(a,uint32(c))
k=1
*_i32(a,uint32(c))=j+k
I=216
*_u8(a,uint32(j))=uint8(I)
J= *_i32(a,uint32(c)+4)
l=J-k
*_i32(a,uint32(c)+4)=l
if l!=0{goto c
}
K= *_i32(a,uint32(c)+12)
L=m.T0[K].(func(*base.Module,int32)int32)(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto c
}
n= *_i32(a,uint32(l0))
*_i32(a,uint32(n)+20)=24
O= *_i32(a,uint32(n))
m.T0[O].(func(*base.Module,int32))(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c:Q= *_i32(a,uint32(l0)+72)
if Q!=0{goto i
}
j:T= *_i32(a,uint32(l0)+76)
if T!=0{goto k
}
l:W= *_i32(a,uint32(l0)+80)
if W!=0{goto m
}
n:Z= *_i32(a,uint32(l0)+84)
if Z!=0{goto o
}
p:ac= *_i32(a,uint32(l0)+180)
if ac!=0{goto d
}
ad= *_i32(a,uint32(l0)+88)
if ad!=0{goto q
}
r:af= *_i32(a,uint32(l0)+104)
if af!=0{goto s
}
t:ah= *_i32(a,uint32(l0)+92)
if ah!=0{goto u
}
v:aj= *_i32(a,uint32(l0)+108)
if aj!=0{goto w
}
x:al= *_i32(a,uint32(l0)+96)
if al!=0{goto y
}
z:an= *_i32(a,uint32(l0)+112)
if an!=0{goto A
}
B:ap= *_i32(a,uint32(l0)+100)
if ap!=0{goto C
}
e:ar= *_i32(a,uint32(l0)+116)
if ar==0{goto d
}
Fn30345(m,l0,3,1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d:d= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(d))
r=1
*_i32(a,uint32(d))=q+r
at=255
*_u8(a,uint32(q))=uint8(at)
au= *_i32(a,uint32(d)+4)
s=au-r
*_i32(a,uint32(d)+4)=s
if s!=0{goto f
}
av= *_i32(a,uint32(d)+12)
aw=m.T0[av].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto f
}
t= *_i32(a,uint32(l0))
*_i32(a,uint32(t)+20)=24
ay= *_i32(a,uint32(t))
m.T0[ay].(func(*base.Module,int32))(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
f:e= *_i32(a,uint32(l0)+24)
u= *_i32(a,uint32(e))
v=1
*_i32(a,uint32(e))=u+v
aA=217
*_u8(a,uint32(u))=uint8(aA)
aB= *_i32(a,uint32(e)+4)
w=aB-v
*_i32(a,uint32(e)+4)=w
if w!=0{goto g
}
aC= *_i32(a,uint32(e)+12)
aD=m.T0[aC].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto g
}
x= *_i32(a,uint32(l0))
*_i32(a,uint32(x)+20)=24
aF= *_i32(a,uint32(x))
m.T0[aF].(func(*base.Module,int32))(m,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
g:aH=m.G0
m.G0=aH+32
return
h:base.Wasm_trap_unreachable()
for{}
a:return
i:R=Fn30343(m,l0,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto j
k:U=Fn30343(m,l0,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto l
m:X=Fn30343(m,l0,2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto n
o:aa=Fn30343(m,l0,3)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto p
q:o=0
Fn30345(m,l0,o,o)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto r
s:Fn30345(m,l0,0,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto t
u:Fn30345(m,l0,1,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto v
w:p=1
Fn30345(m,l0,p,p)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto x
y:Fn30345(m,l0,2,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto z
A:Fn30345(m,l0,2,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto B
C:Fn30345(m,l0,3,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto e
goto e
}
func Fn30372(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var w,ae,af,b,e,f,ag,x,ah,y,z,c,ai,aj,ak,al int32
var am,g,A,h,B,C,i,j,D,E,F,k,G,l,H,n int32
var an,ao,I,J,K,ap,o,L,aq,N,ar,as,at,au,av,aw int32
var ax,O,P,Q,ay,R,p,d,q,S,r,az,T,U,s,V int32
var W,t,X,u,aA,aB,Y,Z,aa,ab,aC,v,ac,ad int32
w= *_i32(a,uint32(l2))
if uint32(l3)<=uint32(w){goto a
}
ae= *_i32(a,uint32(l0)+332)
af= *_i32(a,uint32(ae)+20)
b= *_i32(a,uint32(l0)+340)
e=b+16
f=w
e:ag= *_i32(a,uint32(l5))
if uint32(l6)<=uint32(ag){goto a
}
x= *_i32(a,uint32(b)+60)
ah= *_i32(a,uint32(l0)+236)
y=ah-x
z=l3-f
if uint32(y)<uint32(z){goto f
}
c=z
g:ai= *_i32(a,uint32(l0)+352)
aj= *_i32(a,uint32(ai)+4)
m.T0[aj].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1+f<<2,e,x,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
al= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=al+c
am= *_i32(a,uint32(b)+60)
g=am+c
*_i32(a,uint32(b)+60)=g
A= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=A-c
h= *_i32(a,uint32(l0)+236)
if c!=A{goto c
}
if h<=g{goto c
}
B= *_i32(a,uint32(l0)+60)
if 0<B{goto h
}
N=h
i: *_i32(a,uint32(b)+60)=N
j:ar= *_i32(a,uint32(l5))
as= *_i32(a,uint32(l0)+356)
at= *_i32(a,uint32(as)+4)
m.T0[at].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,e,0,l4,ar)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
*_i32(a,uint32(b)+60)=0
av= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=av+1
k:aw= *_i32(a,uint32(b)+56)
if aw!=0{goto d
}
ax= *_i32(a,uint32(l5))
if uint32(l6)<=uint32(ax){goto d
}
O= *_i32(a,uint32(l0)+60)
if 0<O{goto l
}
m: *_i32(a,uint32(l5))=l6
return
a:return
f:c=y
goto g
b:return
c:if g!=h{goto k
}
goto j
h:C=B
i=0
n:j= *_i32(a,uint32(b)+60)
D= *_i32(a,uint32(l0)+236)
if j<D{goto o
}
o=C
p:L=i+1
if L<o{C=o
i=L
goto n
}
aq= *_i32(a,uint32(l0)+236)
N=aq
goto i
o:E= *_i32(a,uint32(e+i<<2))
F= *_i32(a,uint32(l0)+28)
k=j
q:G=2
l=E+(j-1)<<(uint(G)%32)
H=1
n=E+k<<(uint(G)%32)
r:if F!=0{goto s
}
t:I=4
J=H-1
if J!=0{l=l+I
H=J
n=n+I
goto r
}
K=k+1
if D!=K{k=K
goto q
}
ap= *_i32(a,uint32(l0)+60)
o=ap
goto p
s:an= *_i32(a,uint32(n))
ao= *_i32(a,uint32(l))
base.MemoryCopy(m,an,ao,F)
goto t
d:ad= *_i32(a,uint32(l2))
if uint32(ad)<uint32(l3){f=ad
goto e
}
goto a
l:P=0
if af!=0{goto u
}
Q=3
v:ay= *_i32(a,uint32(l0)+68)
R=O
p=P
d=ay
w:q= *_i32(a,uint32(d)+12)
S= *_i32(a,uint32(l5))
r=q*S
if r<l6*q{goto x
}
v=R
y:ac=p+1
if ac<v{R=v
p=ac
d=d+84
goto w
}
goto m
u:Q=P
goto v
x:az= *_i32(a,uint32(d)+28)
T=az<<(uint(Q)%32)
U= *_i32(a,uint32(l4+p<<2))
s=r
V=q*(l6-S)
z:W=2
t=U+(r-1)<<(uint(W)%32)
X=1
u=U+s<<(uint(W)%32)
A:if T!=0{goto B
}
C:Y=4
Z=X-1
if Z!=0{t=t+Y
X=Z
u=u+Y
goto A
}
aa=1
ab=V-aa
if ab!=0{s=s+aa
V=ab
goto z
}
aC= *_i32(a,uint32(l0)+60)
v=aC
goto y
B:aA= *_i32(a,uint32(u))
aB= *_i32(a,uint32(t))
base.MemoryCopy(m,aA,aB,T)
goto C
}
func Fn30382(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,W,X,Y,u,h,i,d,b,v,e,w,x,j,Z,y int32
var aa,ab,z,ac,ad,A,ae,af,B,ag,o,C,p,D,ah,E int32
var ai,F,aj,G,q,r,H,I,J,K,L,f,g,k,N,l int32
var ak,al,am,an,c,ao,O,ap,aq,ar,as,at,P,Q,R,S int32
var T,s,t,U,au,av,aw,ax,ay,V,az int32
n=0
W= *_i32(a,uint32(l1)+28)
X= *_i32(a,uint32(l0)+332)
Y= *_i32(a,uint32(X)+20)
if Y!=0{goto c
}
u=3
d:h=W<<(uint(u)%32)
i= *_i32(a,uint32(l0)+236)
if i<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
b=h<<1-d
if b<=0{goto a
}
v=i&3
if 4<=uint32(i){goto e
}
C=n
f:p=l2+C<<2
D=v
g:if b!=0{goto h
}
i:F=D-1
if F!=0{p=p+4
D=F
goto g
}
a:aj= *_i32(a,uint32(l1)+12)
if aj<=0{goto b
}
if h==0{goto b
}
G=0
q=G
r=G
j:H=2
I=l2+q<<(uint(H)%32)
J= *_i32(a,uint32(I)+4)
K= *_i32(a,uint32(I))
L= *_i32(a,uint32(l3+r<<(uint(H)%32)))
if h!=1{goto k
}
s=J
t=K
U=L
l:au=int32(*_u8(a,uint32(s)+1))
av=int32(*_u8(a,uint32(s)))
aw=int32(*_u8(a,uint32(t)))
ax=int32(*_u8(a,uint32(t)+1))
ay=int32(uint32(au+(av+(aw+ax))+1)>>2)
*_u8(a,uint32(U))=uint8(ay)
m:V=r+1
az= *_i32(a,uint32(l1)+12)
if V<az{q=q+2
r=V
goto j
}
b:return
c:u=n
goto d
e:e=l2
w=n
n:x=0
j=base.B2i32(b==x)
if j==x{goto o
}
p:if j==0{goto q
}
r:if j==0{goto s
}
t:if j==0{goto u
}
v:o=w+4
if i&2147483644!=o{e=e+16
w=o
goto n
}
if v==0{goto a
}
C=o
goto f
o:Z= *_i32(a,uint32(e))
y=Z+d
aa=int32(*_u8(a,uint32(y-1)))
base.MemoryFill(m,y,aa,b)
goto p
q:ab= *_i32(a,uint32(e+4))
z=ab+d
ac=int32(*_u8(a,uint32(z-1)))
base.MemoryFill(m,z,ac,b)
goto r
s:ad= *_i32(a,uint32(e+8))
A=ad+d
ae=int32(*_u8(a,uint32(A-1)))
base.MemoryFill(m,A,ae,b)
goto t
u:af= *_i32(a,uint32(e+12))
B=af+d
ag=int32(*_u8(a,uint32(B-1)))
base.MemoryFill(m,B,ag,b)
goto v
h:ah= *_i32(a,uint32(p))
E=ah+d
ai=int32(*_u8(a,uint32(E-1)))
base.MemoryFill(m,E,ai,b)
goto i
k:f=J
g=K
k=L
N=h& -2
w:l=1
ak=int32(*_u8(a,uint32(f+l)))
al=int32(*_u8(a,uint32(f)))
am=int32(*_u8(a,uint32(g)))
an=int32(*_u8(a,uint32(g+l)))
c=2
ao=int32(uint32(ak+(al+(am+an))+l)>>(uint(c)%32))
*_u8(a,uint32(k))=uint8(ao)
O=3
ap=int32(*_u8(a,uint32(f+O)))
aq=int32(*_u8(a,uint32(f+c)))
ar=int32(*_u8(a,uint32(g+c)))
as=int32(*_u8(a,uint32(g+O)))
at=int32(uint32(ap+(aq+(ar+as))+c)>>(uint(c)%32))
*_u8(a,uint32(k+l))=uint8(at)
P=k+c
Q=4
R=f+Q
S=g+Q
T=N-c
if T!=0{f=R
g=S
k=P
N=T
goto w
}
if h&1==0{goto m
}
s=R
t=S
U=P
goto l
}
func Fn30388(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var u,ad,ae,af,v,g,w,x,i,j,y,z,k,A,ag,l int32
var c,n,B,C,D,E,F,G,H,I,b,J,o,K,L,N int32
var O,p,q,P,Q,R,S,T,e,f,h,U,d,ah,ai,aj int32
var ak,al,V,am,r,an,ao,ap,aq,W,X,Y,Z,aa,s,t int32
var ab,ar,as,at,au,av,ac int32
u=0
ad= *_i32(a,uint32(l1)+28)
ae= *_i32(a,uint32(l0)+332)
af= *_i32(a,uint32(ae)+20)
if af!=0{goto c
}
v=3
d:g=ad<<(uint(v)%32)
w= *_i32(a,uint32(l0)+236)
if w<=0{goto a
}
x=g<<1
i= *_i32(a,uint32(l0)+28)
j=x-i
if j<=0{goto a
}
y=j&7
z=i-x
k=u
e:A=2
ag= *_i32(a,uint32(l2+k<<(uint(A)%32)))
l=ag+i<<1
c=int32(*_u16(a,uint32(l-A)))
if y!=0{goto f
}
H=l
I=j
g:if base.B2i32(4294967288<uint32(z))==0{goto h
}
i:L=k+1
if L!=w{k=L
goto e
}
a:N= *_i32(a,uint32(l1)+12)
if N<=0{goto b
}
if g==0{goto b
}
O=0
p=O
q=O
j:P=2
Q=l2+p<<(uint(P)%32)
R= *_i32(a,uint32(Q)+4)
S= *_i32(a,uint32(Q))
T= *_i32(a,uint32(l3+q<<(uint(P)%32)))
if g!=1{goto k
}
s=R
t=S
ab=T
l:ar=int32(*_i16(a,uint32(s)+2))
as=int32(*_i16(a,uint32(s)))
at=int32(*_i16(a,uint32(t)))
au=int32(*_i16(a,uint32(t)+2))
av=int32(uint32(ar+(as+(at+au))+1)>>2)
*_u16(a,uint32(ab))=uint16(av)
m:ac=q+1
if ac!=N{p=p+2
q=ac
goto j
}
b:return
c:v=u
goto d
f:n=l
B=z
C=y
n: *_u16(a,uint32(n))=uint16(c)
D=1
E=B+D
F=n+2
G=C-D
if G!=0{n=F
B=E
C=G
goto n
}
H=F
I=0-E
goto g
h:b=H
J=I+8
o: *_u16(a,uint32(b))=uint16(c)
*_u16(a,uint32(b+14))=uint16(c)
*_u16(a,uint32(b+12))=uint16(c)
*_u16(a,uint32(b+10))=uint16(c)
o=8
*_u16(a,uint32(b+o))=uint16(c)
*_u16(a,uint32(b+6))=uint16(c)
*_u16(a,uint32(b+4))=uint16(c)
*_u16(a,uint32(b+2))=uint16(c)
K=J-o
if o<K{b=b+16
J=K
goto o
}
goto i
k:e=R
f=S
h=T
U=g& -2
p:d=2
ah=int32(*_i16(a,uint32(e+d)))
ai=int32(*_i16(a,uint32(e)))
aj=int32(*_i16(a,uint32(f)))
ak=int32(*_i16(a,uint32(f+d)))
al=int32(uint32(ah+(ai+(aj+ak))+1)>>(uint(d)%32))
*_u16(a,uint32(h))=uint16(al)
V=6
am=int32(*_i16(a,uint32(e+V)))
r=4
an=int32(*_i16(a,uint32(e+r)))
ao=int32(*_i16(a,uint32(f+r)))
ap=int32(*_i16(a,uint32(f+V)))
aq=int32(uint32(am+(an+(ao+ap))+d)>>(uint(d)%32))
*_u16(a,uint32(h+d))=uint16(aq)
W=h+r
X=8
Y=e+X
Z=f+X
aa=U-d
if aa!=0{e=Y
f=Z
h=W
U=aa
goto p
}
if g&1==0{goto m
}
s=Y
t=Z
ab=W
goto l
}
func Fn30393(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var u,ad,ae,af,v,g,w,x,i,j,y,z,k,A,ag,l int32
var c,n,B,C,D,E,F,G,H,I,b,J,o,K,L,N int32
var O,p,q,P,Q,R,S,T,e,f,h,U,d,ah,ai,aj int32
var ak,al,V,am,r,an,ao,ap,aq,W,X,Y,Z,aa,s,t int32
var ab,ar,as,at,au,av,ac int32
u=0
ad= *_i32(a,uint32(l1)+28)
ae= *_i32(a,uint32(l0)+332)
af= *_i32(a,uint32(ae)+20)
if af!=0{goto c
}
v=3
d:g=ad<<(uint(v)%32)
w= *_i32(a,uint32(l0)+236)
if w<=0{goto a
}
x=g<<1
i= *_i32(a,uint32(l0)+28)
j=x-i
if j<=0{goto a
}
y=j&7
z=i-x
k=u
e:A=2
ag= *_i32(a,uint32(l2+k<<(uint(A)%32)))
l=ag+i<<1
c=int32(*_u16(a,uint32(l-A)))
if y!=0{goto f
}
H=l
I=j
g:if base.B2i32(4294967288<uint32(z))==0{goto h
}
i:L=k+1
if L!=w{k=L
goto e
}
a:N= *_i32(a,uint32(l1)+12)
if N<=0{goto b
}
if g==0{goto b
}
O=0
p=O
q=O
j:P=2
Q=l2+p<<(uint(P)%32)
R= *_i32(a,uint32(Q)+4)
S= *_i32(a,uint32(Q))
T= *_i32(a,uint32(l3+q<<(uint(P)%32)))
if g!=1{goto k
}
s=R
t=S
ab=T
l:ar=int32(*_u16(a,uint32(s)+2))
as=int32(*_u16(a,uint32(s)))
at=int32(*_u16(a,uint32(t)))
au=int32(*_u16(a,uint32(t)+2))
av=int32(uint32(ar+(as+(at+au))+1)>>2)
*_u16(a,uint32(ab))=uint16(av)
m:ac=q+1
if ac!=N{p=p+2
q=ac
goto j
}
b:return
c:v=u
goto d
f:n=l
B=z
C=y
n: *_u16(a,uint32(n))=uint16(c)
D=1
E=B+D
F=n+2
G=C-D
if G!=0{n=F
B=E
C=G
goto n
}
H=F
I=0-E
goto g
h:b=H
J=I+8
o: *_u16(a,uint32(b))=uint16(c)
*_u16(a,uint32(b+14))=uint16(c)
*_u16(a,uint32(b+12))=uint16(c)
*_u16(a,uint32(b+10))=uint16(c)
o=8
*_u16(a,uint32(b+o))=uint16(c)
*_u16(a,uint32(b+6))=uint16(c)
*_u16(a,uint32(b+4))=uint16(c)
*_u16(a,uint32(b+2))=uint16(c)
K=J-o
if o<K{b=b+16
J=K
goto o
}
goto i
k:e=R
f=S
h=T
U=g& -2
p:d=2
ah=int32(*_u16(a,uint32(e+d)))
ai=int32(*_u16(a,uint32(e)))
aj=int32(*_u16(a,uint32(f)))
ak=int32(*_u16(a,uint32(f+d)))
al=int32(uint32(ah+(ai+(aj+ak))+1)>>(uint(d)%32))
*_u16(a,uint32(h))=uint16(al)
V=6
am=int32(*_u16(a,uint32(e+V)))
r=4
an=int32(*_u16(a,uint32(e+r)))
ao=int32(*_u16(a,uint32(f+r)))
ap=int32(*_u16(a,uint32(f+V)))
aq=int32(uint32(am+(an+(ao+ap))+d)>>(uint(d)%32))
*_u16(a,uint32(h+d))=uint16(aq)
W=h+r
X=8
Y=e+X
Z=f+X
aa=U-d
if aa!=0{e=Y
f=Z
h=W
U=aa
goto p
}
if g&1==0{goto m
}
s=Y
t=Z
ab=W
goto l
}
func Fn30681(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,l,f,w,x,y,b,c,z,A,i,Y,Z,aa,ab,n int32
var B,o,C,ac,D,ad,E,F,p,G,ae,af,j,q,H,g int32
var d,e,I,J,ag,ah,k,ai,K,aj,r,ak,al,am,an,ao int32
var ap,aq,ar,s,L,t,N,O,P,u,v,Q,R,as,at,S int32
var au,T,U,V,W,X int32
h=0
if l3<=h{goto a
}
l= *_i32(a,uint32(l0)+112)
if l==0{goto a
}
f= *_i32(a,uint32(l0)+120)
if f<=0{goto b
}
ad= *_i32(a,uint32(l0)+460)
E= *_i32(a,uint32(ad)+28)
F=f&3
p=h
c:G=p<<2
ae= *_i32(a,uint32(l2+G))
af= *_i32(a,uint32(G+l1))
j=af
q=ae
H=l
d:g=0
if base.B2i32(uint32(f)<4)==g{goto e
}
N=j
O=g
P=g
f:u=N
v=E+O<<2
Q=F
R=P
g:as= *_i32(a,uint32(v))
at=int32(*_i16(a,uint32(u)))
S=1
au=int32(*_u16(a,uint32(as+at<<(uint(S)%32))))
T=R+au
U=Q-S
if U!=0{u=u+2
v=v+4
Q=U
R=T
goto g
}
V=T
h: *_u16(a,uint32(q))=uint16(V)
W=H-1
if W!=0{j=j+f<<1
q=q+2
H=W
goto d
}
X=p+1
if X!=l3{p=X
goto c
}
a:return
b:w=3
x=l3&w
y=1
b=l<<(uint(y)%32)
if uint32(w)<=uint32(l3-y){goto i
}
B=h
j:o=l2+B<<2
C=x
k:if b!=0{goto l
}
m:D=C-1
if D!=0{o=o+4
C=D
goto k
}
goto a
i:c=l2
z=h
n:A=0
i=base.B2i32(b==A)
if i==A{goto o
}
p:if i==0{goto q
}
r:if i==0{goto s
}
t:if i==0{goto u
}
v:n=z+4
if l3&2147483644!=n{c=c+16
z=n
goto n
}
if x==0{goto a
}
B=n
goto j
o:Y= *_i32(a,uint32(c))
base.MemoryFill(m,Y,int32(0),b)
goto p
q:Z= *_i32(a,uint32(c+4))
base.MemoryFill(m,Z,int32(0),b)
goto r
s:aa= *_i32(a,uint32(c+8))
base.MemoryFill(m,aa,int32(0),b)
goto t
u:ab= *_i32(a,uint32(c+12))
base.MemoryFill(m,ab,int32(0),b)
goto v
l:ac= *_i32(a,uint32(o))
base.MemoryFill(m,ac,int32(0),b)
goto m
e:d=j
e=E
I=g
J=g
w:ag= *_i32(a,uint32(e+12))
ah=int32(*_i16(a,uint32(d+6)))
k=1
ai=int32(*_u16(a,uint32(ag+ah<<(uint(k)%32))))
K=8
aj= *_i32(a,uint32(e+K))
r=4
ak=int32(*_i16(a,uint32(d+r)))
al=int32(*_u16(a,uint32(aj+ak<<(uint(k)%32))))
am= *_i32(a,uint32(e+r))
an=int32(*_i16(a,uint32(d+2)))
ao=int32(*_u16(a,uint32(am+an<<(uint(k)%32))))
ap= *_i32(a,uint32(e))
aq=int32(*_i16(a,uint32(d)))
ar=int32(*_u16(a,uint32(ap+aq<<(uint(k)%32))))
s=ai+(al+(ao+(J+ar)))
L=d+K
t=I+r
if f&2147483644!=t{d=L
e=e+16
I=t
J=s
goto w
}
if F==0{V=s
goto h
}
N=L
O=t
P=s
goto f
}
func Fn30683(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var t,d,c,b,h,l,u,V,W,v,w,n,x,X,Y,y int32
var z,A,o,B,C,Z,D,aa,E,F,i,p,G,ab,q,r int32
var e,j,k,H,ac,f,ad,g,ae,af,ag,I,ah,J,ai,aj int32
var ak,al,K,L,N,O,s,P,Q,am,an,R,ao,ap,aq,S int32
var T,U int32
t=0
if l3<=t{goto a
}
d= *_i32(a,uint32(l0)+112)
c=d<<1
b= *_i32(a,uint32(l0)+460)
h= *_i32(a,uint32(l0)+120)
if h<=0{goto b
}
if d==0{goto c
}
A=1
o=t
d:B=o<<2
C=l2+B
Z= *_i32(a,uint32(C))
if c!=0{goto e
}
f:D= *_i32(a,uint32(C))
aa= *_i32(a,uint32(b)+28)
E= *_i32(a,uint32(b)+52)
F= *_i32(a,uint32(B+l1))
i=0
p=F
g:G=i<<2
ab= *_i32(a,uint32(b+56+G))
q=ab+E<<6
r= *_i32(a,uint32(G+aa))
if d==1{goto h
}
e=D
j=p
k=0
H=d& -2
i:ac=int32(*_u16(a,uint32(e)))
f=2
ad= *_i32(a,uint32(q+k<<(uint(f)%32)))
g=1
ae=int32(*_i16(a,uint32(j)))
af=int32(*_u16(a,uint32(r+ad<<(uint(g)%32)+ae<<(uint(g)%32))))
ag=ac+af
*_u16(a,uint32(e))=uint16(ag)
I=e+f
ah=int32(*_u16(a,uint32(I)))
J=15
ai= *_i32(a,uint32(q+(k+g)&J<<(uint(f)%32)))
aj=int32(*_i16(a,uint32(j+h<<(uint(A)%32))))
ak=int32(*_u16(a,uint32(r+ai<<(uint(g)%32)+aj<<(uint(g)%32))))
al=ah+ak
*_u16(a,uint32(I))=uint16(al)
K=e+4
L=j+h<<2
N=(k+f)&J
O=H-f
if O!=0{e=K
j=L
k=N
H=O
goto i
}
if d&A==0{goto j
}
s=K
P=L
Q=N
k:am=int32(*_u16(a,uint32(s)))
an= *_i32(a,uint32(q+Q<<2))
R=1
ao=int32(*_i16(a,uint32(P)))
ap=int32(*_u16(a,uint32(r+an<<(uint(R)%32)+ao<<(uint(R)%32))))
aq=am+ap
*_u16(a,uint32(s))=uint16(aq)
j:S=i+1
if S!=h{i=S
p=p+2
goto g
}
T=1
*_i32(a,uint32(b)+52)=(E+T)&15
U=o+T
if U!=l3{o=U
goto d
}
a:return
b:l=l2
u=l3
l:V= *_i32(a,uint32(l))
if c!=0{goto m
}
n:W= *_i32(a,uint32(b)+52)
v=1
*_i32(a,uint32(b)+52)=(W+v)&15
w=u-v
if w!=0{l=l+4
u=w
goto l
}
goto a
m:base.MemoryFill(m,V,int32(0),c)
goto n
c:n=l2
x=l3
o:X= *_i32(a,uint32(n))
if c!=0{goto p
}
q:Y= *_i32(a,uint32(b)+52)
y=1
*_i32(a,uint32(b)+52)=(Y+y)&15
z=x-y
if z!=0{n=n+4
x=z
goto o
}
goto a
p:base.MemoryFill(m,X,int32(0),c)
goto q
e:base.MemoryFill(m,Z,int32(0),c)
goto f
h:s=D
P=F+i<<1
Q=0
goto k
}
func Fn30709(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,S,r,T,U,V,W,s,X,h,i,t,Y,j,Z,k int32
var u,aa,c,ab,e,ac,ad,ae,v,w,af,f,ag,ah,x,y int32
var z,A,B,ai,C,l,n,aj,ak,D,E,F,o,G,al,p int32
var H,I,J,d,g,K,am,L,an,N,ao,ap,O,P,q,aq int32
var Q,R,ar int32
b= *_i32(a,uint32(l0)+364)
S= *_i32(a,uint32(l0)+200)
if S!=0{goto d
}
e:X= *_i32(a,uint32(l0)+272)
if 0<X{goto f
}
g:return 1
d:r= *_i32(a,uint32(b)+76)
if r!=0{goto h
}
T= *_i32(a,uint32(b)+80)
Fn30714(m,l0,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=(V+1)&7
W= *_i32(a,uint32(l0)+200)
s=W
i: *_i32(a,uint32(b)+76)=s-1
goto e
h:s=r
goto i
a:return 0
f:h=0
j:i=2
t=h<<(uint(i)%32)
Y= *_i32(a,uint32(l0+276+t))
j=Y<<(uint(i)%32)
Z= *_i32(a,uint32(l0+248+j))
k= *_i32(a,uint32(Z)+20)
u=b+84+k<<(uint(i)%32)
aa= *_i32(a,uint32(u))
c=j+(b+60)
ab= *_i32(a,uint32(c))
e=aa+ab
ac= *_i32(a,uint32(l1+t))
ad=int32(*_i16(a,uint32(ac)))
ae= *_i32(a,uint32(l0)+328)
v=ad>>(uint(ae)%32)
w=j+(b+44)
af= *_i32(a,uint32(w))
f=v-af
if f==0{goto k
}
*_i32(a,uint32(w))=v
Fn30715(m,l0,e,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
x=0
if x<f{goto l
}
y=0-f
z=3
A=1
B=8
m:Fn30715(m,l0,e+1,A)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(c))=B
C=e+z
l=y-1
if l==0{d=x
g=C
goto b
}
n=1
Fn30715(m,l0,C,n)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(u))
D=ak+20
E=int32(uint32(l)>>1)
if E==0{d=n
g=D
goto b
}
F=n
o=D
G=E
n:Fn30715(m,l0,o,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
p=1
H=o+p
I=F<<(uint(p)%32)
J=int32(uint32(G)>>(uint(p)%32))
if J!=0{F=I
o=H
G=J
goto n
}
d=I
g=H
b:K=0
Fn30715(m,l0,g,K)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
L=1
an=int32(*_u8(a,uint32(k+(l0+120))))
if L<<(uint(an)%32)>>(uint(L)%32)<=d{goto o
}
O=K
p: *_i32(a,uint32(c))=O
q:P=d>>1
if P==0{goto c
}
q=P
r:Fn30715(m,l0,g+14,base.B2i32(q&l!=0))
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Q=q>>1
if Q!=0{q=Q
goto r
}
c:R=h+1
ar= *_i32(a,uint32(l0)+272)
if R<ar{h=R
goto j
}
goto g
k:Fn30715(m,l0,e,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(c))=0
goto c
l:y=f
z=2
A=0
B=4
goto m
o:N=1
ao=int32(*_u8(a,uint32(k+(l0+136))))
if d<=N<<(uint(ao)%32)>>(uint(N)%32){goto q
}
ap= *_i32(a,uint32(c))
O=ap+8
goto p
}
func Fn30722(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,s,L,N,l,n,t,O,d,P,Q,R,S,u,T,U int32
var V,v,w,x,e,W,X,Y,Z,y,aa,ab,ac,z,A,o int32
var p,ad,i,B,C,D,ae,q,f,af,r,E,F,c,j,k int32
var g,G,H,I,J,ag,ah,K,ai,aj,h int32
b= *_i32(a,uint32(l0)+444)
s= *_i32(a,uint32(b)+24)
if 32768<=s{goto g
}
N= *_i32(a,uint32(b)+28)
l=N
h:n=l-1
*_i32(a,uint32(b)+28)=n
if 0<l{goto i
}
t=0
O= *_i32(a,uint32(l0)+416)
if O==t{goto j
}
i=n
B=t
k:C=8
D=i+C
*_i32(a,uint32(b)+28)=D
ae= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=ae<<(uint(C)%32)|B
if-9<i{f=D
goto c
}
q=i+9
*_i32(a,uint32(b)+28)=q
if q!=0{f=q
goto c
}
*_i32(a,uint32(b)+24)=32768
f=0
c:af= *_i32(a,uint32(b)+24)
r=af<<1
*_i32(a,uint32(b)+24)=r
if r<32768{l=f
goto h
}
E=f
F=r
l:c=int32(*_u8(a,uint32(l1)))
j= *_i32(a,uint32(c&127<<2)+uint32(_consts[248]))
k=j>>16
g=F-k
*_i32(a,uint32(b)+24)=g
G=int32(uint32(j)>>8)
H= *_i32(a,uint32(b)+20)
I=g<<(uint(E)%32)
if I<=H{goto m
}
if 32767<uint32(g){h=c
goto a
}
K=c&128
if g<k{goto n
}
aj=K^G
*_u8(a,uint32(l1))=uint8(aj)
h=c
a:return int32(uint32(h)>>7)
g:L= *_i32(a,uint32(b)+28)
E=L
F=s
goto l
i:f=n
goto c
j:d= *_i32(a,uint32(l0)+24)
P= *_i32(a,uint32(d)+4)
if P!=0{goto d
}
Q= *_i32(a,uint32(d)+12)
R=m.T0[Q].(func(*base.Module,int32)int32)(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R!=0{goto d
}
u= *_i32(a,uint32(l0))
*_i32(a,uint32(u)+20)=24
T= *_i32(a,uint32(u))
m.T0[T].(func(*base.Module,int32))(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
d:V= *_i32(a,uint32(d)+4)
v=1
*_i32(a,uint32(d)+4)=V-v
w= *_i32(a,uint32(d))
*_i32(a,uint32(d))=w+v
x=int32(*_u8(a,uint32(w)))
if x!=255{p=x
goto e
}
o:e= *_i32(a,uint32(l0)+24)
W= *_i32(a,uint32(e)+4)
if W!=0{goto f
}
X= *_i32(a,uint32(e)+12)
Y=m.T0[X].(func(*base.Module,int32)int32)(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if Y!=0{goto f
}
y= *_i32(a,uint32(l0))
*_i32(a,uint32(y)+20)=24
aa= *_i32(a,uint32(y))
m.T0[aa].(func(*base.Module,int32))(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
f:ac= *_i32(a,uint32(e)+4)
z=1
*_i32(a,uint32(e)+4)=ac-z
A= *_i32(a,uint32(e))
*_i32(a,uint32(e))=A+z
o=int32(*_u8(a,uint32(A)))
if o==255{goto o
}
if o!=0{goto p
}
p=255
e:ad= *_i32(a,uint32(b)+28)
i=ad
B=p
goto k
b:return 0
p: *_i32(a,uint32(l0)+416)=o
p=0
goto e
m: *_i32(a,uint32(b)+24)=k
*_i32(a,uint32(b)+20)=H-I
J=c&128
if!(g<k){ah=J^j
*_u8(a,uint32(l1))=uint8(ah)
h=c^128
goto a
}
ag=J^G
*_u8(a,uint32(l1))=uint8(ag)
h=c
goto a
n:ai=K^j
*_u8(a,uint32(l1))=uint8(ai)
h=c^128
goto a
}
func Fn30878(m*base.Module,l0 int32){a:=m.M
var b,k,c,z,A,B,C,D,E,F,G,H,I,h,i,d int32
var l,n,J,K,L,j,o,p,N,q,r,O,s,e,P,Q int32
var R,S,T,U,t,V,u,f,W,X,Y,Z,aa,ab,v,ac int32
var w,g,ad,ae,af,ag,ah,ai,x,aj,ak,al,am,y,an,ao int32
var ap,aq,ar,as,at,au int32
b= *_i32(a,uint32(l0)+784)
if b!=0{goto b
}
c:return
b:k= *_i32(a,uint32(b))
c= *_i32(a,uint32(l0)+100)
z= *_i32(a,uint32(b)+4)
Fn30730(m,c,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+4)=0
B= *_i32(a,uint32(b)+8)
Fn30730(m,c,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+8)=0
D= *_i32(a,uint32(b)+20)
Fn30730(m,c,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+20)=0
F= *_i32(a,uint32(b)+12)
Fn30730(m,c,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+12)=0
H= *_i32(a,uint32(b)+88)
Fn30730(m,c,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+88)=0
h= *_i32(a,uint32(b)+28)
if h!=0{goto d
}
e:t= *_i32(a,uint32(b)+40)
if t!=0{goto f
}
g:v= *_i32(a,uint32(b)+52)
if v!=0{goto h
}
i:x= *_i32(a,uint32(b)+56)
if x!=0{goto j
}
k:ao= *_i32(a,uint32(b)+68)
Fn30730(m,c,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+68)=0
aq= *_i32(a,uint32(b)+64)
Fn30730(m,c,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b)+64)=0
as= *_i32(a,uint32(b)+80)
Fn30730(m,c,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+80)=0
Fn30730(m,c,b)
a=m.M
au=m.ExcPending
if au==0{*_i32(a,uint32(l0)+784)=0
goto c
}
a:return
d:i= *_i32(a,uint32(h))
if i!=0{goto l
}
r=h
m:Fn30921(m,l0,r+4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s= *_i32(a,uint32(l0)+100)
e= *_i32(a,uint32(b)+28)
P= *_i32(a,uint32(e)+40)
Fn30730(m,s,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(e)+40)=0
R= *_i32(a,uint32(e)+36)
Fn30730(m,s,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(e)+36)=0
T= *_i32(a,uint32(b)+28)
Fn30730(m,c,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+28)=0
goto e
l:if k!=0{goto n
}
p=i
o:Fn30730(m,c,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
q= *_i32(a,uint32(b)+28)
*_i32(a,uint32(q))=0
r=q
goto m
n:d=4
l=k
n=i
p:J= *_i32(a,uint32(d+n))
Fn30730(m,c,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+28)
j= *_i32(a,uint32(L))
*_i32(a,uint32(j+d))=0
o=l-1
if o!=0{d=d+8
l=o
n=j
goto p
}
p=j
goto o
f:Fn30921(m,l0,t)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
u= *_i32(a,uint32(l0)+100)
f= *_i32(a,uint32(b)+40)
W= *_i32(a,uint32(f)+36)
Fn30730(m,u,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(f)+36)=0
Y= *_i32(a,uint32(f)+32)
Fn30730(m,u,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(f)+32)=0
aa= *_i32(a,uint32(b)+40)
Fn30730(m,c,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+40)=0
goto g
h:Fn30921(m,l0,v)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
w= *_i32(a,uint32(l0)+100)
g= *_i32(a,uint32(b)+52)
ad= *_i32(a,uint32(g)+36)
Fn30730(m,w,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(g)+36)=0
af= *_i32(a,uint32(g)+32)
Fn30730(m,w,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(g)+32)=0
ah= *_i32(a,uint32(b)+52)
Fn30730(m,c,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(b)+52)=0
goto i
j:Fn30921(m,l0,x+4)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+56)
al= *_i32(a,uint32(ak)+32)
Fn30730(m,c,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
y= *_i32(a,uint32(b)+56)
*_i32(a,uint32(y)+32)=0
Fn30730(m,c,y)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+56)=0
goto k
}
func Fn31112(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,d,av,aw,ax,ay,y,z,az,A,aA,g,c,B,j,C int32
var D,E,F,k,G,H,I,J,l,K,L,aB,N,O,P,Q int32
var n,h,R,b,o,S,T,U,p,V,q,W,X,Y,Z,r int32
var aa,ab,aC,ac,ad,ae,s,af,ag,ah,ai,t,aj,u,ak,al int32
var am,an,v,ao,ap,aD,aq,ar,as,e,i,at,aE,aF,au,w int32
var aG,x int32
f=0
d= *_i32(a,uint32(l0)+328)
av= *_i32(a,uint32(l0)+284)
aw= *_i32(a,uint32(l0)+308)
ax= *_i32(a,uint32(l0)+292)
ay= *_i32(a,uint32(l0)+288)
y=ax+ay
z=Fn30803(m,d,av+aw+y*l1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if z!=0{x=z
goto b
}
A=Fn30819(m,d,y<<1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if A!=0{x=A
goto b
}
g= *_i32(a,uint32(d)+32)
c= *_i32(a,uint32(l0)+288)
if c==0{goto e
}
B=c&3
if 4<=uint32(c){goto f
}
I=g
J=f
g:l=I
K=B
L=J
h:aB=int32(*_u8(a,uint32(l)))
N=aB|L<<8
O=1
P=K-O
if P!=0{l=l+O
K=P
L=N
goto h
}
Q=N
i:n=Q
h=g+c
j:R=0
b= *_i32(a,uint32(l0)+292)
if b==R{e=R
i=f
goto c
}
o=b&3
if 4<=uint32(b){goto k
}
Y=h
Z=f
l:r=Y
aa=o
ab=Z
m:aC=int32(*_u8(a,uint32(r)))
ac=aC|ab<<8
ad=1
ae=aa-ad
if ae!=0{r=r+ad
aa=ae
ab=ac
goto m
}
s=ac
n:af=h+b+c
if 4<=uint32(b){goto o
}
am=af
an=0
p:v=am
ao=an
ap=o
q:aD=int32(*_u8(a,uint32(v)))
aq=aD|ao<<8
ar=1
as=ap-ar
if as!=0{v=v+ar
ao=aq
ap=as
goto q
}
e=aq
i=s
c:if l2!=0{goto r
}
s:if l3!=0{goto t
}
u:if l4!=0{goto v
}
w:at=9
aE= *_i32(a,uint32(l0)+300)
if uint32(aE)<=uint32(n){w=at
goto d
}
aF= *_i32(a,uint32(d)+4)
if uint32(aF)<uint32(e){w=at
goto d
}
if uint32(e)<uint32(i){goto x
}
au=0
y:w=au
d:Fn30821(m,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
x=w
b:return x
a:return 0
e:n=f
h=g
goto j
f:j=g-4
C=c& -4
z:D=4
E=j+D
F=C-D
if F!=0{j=E
C=F
goto z
}
k= *_i32(a,uint32(E))
G=8
H=int32(uint32((k^base.I32_rotr(k,int32(16)))&-16711936)>>(uint(G)%32))^base.I32_rotr(k,G)
if B==0{Q=H
goto i
}
I=j+8
J=H
goto g
k:S=h
T=b& -4
A:U=4
p=S+U
V=T-U
if V!=0{S=p
T=V
goto A
}
q= *_i32(a,uint32(p-4))
W=8
X=int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(W)%32))^base.I32_rotr(q,W)
if o==0{s=X
goto n
}
Y=p
Z=X
goto l
o:ag=af
ah=b& -4
B:ai=4
t=ag+ai
aj=ah-ai
if aj!=0{ag=t
ah=aj
goto B
}
u= *_i32(a,uint32(t-4))
ak=8
al=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(ak)%32))^base.I32_rotr(u,ak)
if b&3==0{e=al
i=s
goto c
}
am=t
an=al
goto p
r: *_i32(a,uint32(l2))=n
goto s
t: *_i32(a,uint32(l3))=i
goto u
v: *_i32(a,uint32(l4))=e
goto w
x:au=9
goto y
}
func Fn31214(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,h,T,U,B,p,i,V,W,C,X,q,j,k,r,f int32
var Y,Z,aa,ab,g,D,E,s,F,G,l,b,H,t,ac,ad int32
var u,I,e,n,v,J,ae,af,K,L,ag,N,w,x,ah,O int32
var P,d,c,Q,y,o,R,S,z int32
A=0
h= *_i32(a,uint32(l0)+16)
T=int32(*_u8(a,uint32(h)+6))
U=int32(*_u8(a,uint32(h)+7))
B=T<<8|U
p=int32(uint32(B)>>1)
if p==A{goto h
}
i= *_i32(a,uint32(l0))
V= *_i32(a,uint32(i)+524)
W= *_i32(a,uint32(i)+528)
C=V+W
X= *_i32(a,uint32(l1))
q=B&65534
j=X+l2
k=h+14
r=A
f=h+q+16
i:Y=int32(*_u8(a,uint32(k)))
Z=int32(*_u8(a,uint32(k)+1))
aa=int32(*_u8(a,uint32(f)))
ab=int32(*_u8(a,uint32(f)+1))
g=aa<<8|ab
if uint32(g)<=uint32(j){goto e
}
if l2!=0{goto e
}
return 0
h:return 0
c:return z
f: *_i32(a,uint32(l1))=R
z=S
goto c
d:if l2==0{z=o
goto c
}
R=y
S=o
goto f
j:y=b
o=0
goto d
e:D=2
E=65535
s=Y<<8|Z
if uint32(g)<uint32(j){goto k
}
F=g
l:G=f+q
l=G+q
b=F
m:if uint32(s)<uint32(b){goto a
}
H=int32(*_u16(a,uint32(G)))
t=8
ac=int32(*_u8(a,uint32(l)+1))
ad=int32(*_u8(a,uint32(l)))
u=ac|ad<<(uint(t)%32)
I=base.B2i32(g==E)&base.B2i32(s==E)&base.B2i32(uint32(p-1)<=uint32(r))&base.B2i32(u!=0)&base.B2i32(uint32(C)<uint32(u+l+2))
if I!=0{goto n
}
e=base.I32_extend16_s(H<<(uint(t)%32)|int32(uint32(H)>>(uint(t)%32)))
o:if I!=0{goto p
}
n=u
q:if n!=0{goto r
}
w=b+e
x=w&65535
if l2==0{z=x
goto c
}
ah= *_i32(a,uint32(i)+16)
if uint32(x)<uint32(ah){d=x
c=b
goto b
}
O=e+s
if 0<=w{goto g
}
if O<0{goto g
}
P=0
d=P
c=P-e
b:if l2==0{y=c
o=d
goto d
}
if d!=0{y=c
o=d
goto d
}
if uint32(c)<=65534{b=c+1
goto m
}
R=c
S=0
goto f
k:F=j
goto l
a:Q=r+1
if Q!=p{j=b
k=k+D
r=Q
f=f+D
goto i
}
goto j
n:e=1
goto o
p:n=0
goto q
r:if n==65535{goto a
}
v=n+l+(b-g)<<1
if uint32(C)<uint32(v){goto s
}
J=0
t:if J!=0{goto a
}
ae=int32(*_u8(a,uint32(v)+1))
af=int32(*_u8(a,uint32(v)))
K=ae|af<<8
if K==0{goto u
}
L=(K+e)&65535
ag= *_i32(a,uint32(i)+16)
if uint32(L)<uint32(ag){goto v
}
N=0
w:d=N
c=b
goto b
s:J=l2
goto t
u:d=0
c=b
goto b
v:N=L
goto w
g:if 65535<w{goto a
}
if O<65536{goto a
}
d=0
c=65536-e
goto b
}
func Fn31541(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a8,a9,ba,c,b,p,g,bb,bc,V,au,av,W,X,bd,q int32
var be,z,aw,ax,ay,r,Y,bf,Z,aa,az,bg,ab,aA,ac,aB int32
var ad,ae,bh,s,t,bi,aC,e,aD,j,bj,bk,aE,bl,bm,bn int32
var bo,bp,aF,d,A,B,C,aG,af,bq,D,aH,E,k,h,u int32
var ag,ah,aI,F,G,aJ,H,I,J,aK,aL,ai,aM,f,aN,l int32
var br,aO,aP,v,K,aQ,aj,bs,L,aR,N,n,i,w,ak,al int32
var aS,O,P,aT,Q,R,S,aU,aV,am,aW,x,aX,an,ao,ap int32
var aY,aZ,aq,o,ar,y,a0,as,a1,a2,T,U,a3,a4,bt,a5 int32
var a6,bu,bv,bw,a7,at int32
a8=m.G0
a9=m.G4
if a8-a9<65536{goto r
}
ba=m.G0
c=ba-16
m.G0=c
b= *_i32(a,uint32(l0)+4)
p=0
s:g=l1+p<<3
bb= *_i32(a,uint32(g))
if bb==0{goto t
}
az=0
Fn31539(m,b)
a=m.M
bg= *_i32(a,uint32(b)+12)
if az<bg{t=az
goto i
}
ab= *_i32(a,uint32(b))
aA=ab-1
ac=3
aB= *_i32(a,uint32(b)+8)
if uint32(aB)<=uint32(ab){s=ac
goto c
}
ad=ab
u:ae=ad+1
*_i32(a,uint32(b))=ae
bh=int32(*_u8(a,uint32(ad)))
switch bh-9{case 0,23:t=aA
goto i
case 1,4:goto v
default:case 17:s=ac
goto c
case 50:goto w
}
if uint32(ae)<uint32(aB){ad=ae
goto u
}
s=ac
c: *_i32(a,uint32(b)+12)=s
t=aA
i: *_i32(a,uint32(c)+8)=t
if t==0{at=p
goto j
}
bi= *_i32(a,uint32(b))
aC=bi
e=t
x:aD=aC-e
j=aD-1
bj= *_i32(a,uint32(g))
switch bj{case 0,1:goto y
case 2:goto z
case 3:goto A
case 4:goto B
case 5:goto C
default:}
a:a7=p+1
if a7!=l2{p=a7
goto s
}
at=l2
j:m.G0=c+16
return at
r:base.Wasm_trap_unreachable()
for{}
t:bc= *_i32(a,uint32(b)+12)
if 0<bc{goto k
}
V=3
au= *_i32(a,uint32(b))
av= *_i32(a,uint32(b)+8)
if uint32(av)<=uint32(au){q=V
goto b
}
W=au
D:X=W+1
*_i32(a,uint32(b))=X
bd=int32(*_u8(a,uint32(W)))
switch bd-9{case 0,23:goto E
case 1,4:goto F
default:case 17:q=V
goto b
case 50:goto G
}
k:be= *_i32(a,uint32(b)+12)
if 1<be{at=p
goto j
}
z= *_i32(a,uint32(b))
aw=z-1
ax=3
ay= *_i32(a,uint32(b)+8)
if uint32(ay)<=uint32(z){Z=z
aa=ax
goto l
}
r=z
H:Y=r+1
*_i32(a,uint32(b))=Y
bf=int32(*_u8(a,uint32(r)))
switch bf-10{case 0,3:goto I
default:case 16:goto J
}
if uint32(Y)<uint32(ay){r=Y
goto H
}
J:Z=r+1
aa=ax
l: *_i32(a,uint32(b)+12)=aa
*_i32(a,uint32(c)+8)=aw
aC=Z
e=aw
goto x
b: *_i32(a,uint32(b)+12)=q
goto k
G:q=1
goto b
F:q=2
goto b
E:if X!=av{W=X
goto D
}
q=V
goto b
I:Z=r+1
aa=2
goto l
w:s=1
goto c
v:s=2
goto c
C:a6= *_i32(a,uint32(l0)+12)
if a6!=0{goto K
}
*_i32(a,uint32(g)+4)=0
goto a
B:if j==4{goto L
}
a5=0
M: *_u8(a,uint32(g)+4)=uint8(a5)
goto a
A: *_i32(a,uint32(c)+12)=e
aF=c+12
d=j+e
A=10
B=0
C= *_i32(a,uint32(aF))
if uint32(d)<=uint32(C){f=B
goto e
}
aG=int32(*_u8(a,uint32(C)))
switch aG-43{case 0,2:goto N
default:D=C
aH=1
}
O:E=base.I32_div_u_s(int32(2147483647),A)
if uint32(d)<=uint32(D){goto P
}
k=D
h=B
u=0
Q:ag=int32(*_u8(a,uint32(k)))
switch ag{case 0,9,10,12,13,32:H=k
I=h
J=u
goto f
default:}
if base.I32_extend8_s(ag)<0{H=k
I=h
J=u
goto f
}
ah=int32(*_i8(a,uint32(ag)+uint32(_consts[249])))
if uint32(A)<=uint32(ah){H=k
I=h
J=u
goto f
}
aI=1
if E<h{F=aI
G=h
goto m
}
if h==E{goto R
}
S:F=u
G=A*h+ah
m:aJ=k+1
if aJ!=d{k=aJ
h=G
u=F
goto Q
}
H=d
I=G
J=F
f:if J&255!=0{goto T
}
aK=I
U:aL=H
ai=aK
V: *_i32(a,uint32(aF))=aL
if aH!=0{goto W
}
aM=0-ai
X:f=aM
e:aN=0
l= *_i32(a,uint32(c)+12)
if l==e{ap=aN
goto n
}
if uint32(d)<=uint32(l){an=l
ao=f
goto o
}
br=int32(*_u8(a,uint32(l)))
if br!=35{an=l
ao=f
goto o
}
aO=l+1
*_i32(a,uint32(c)+12)=aO
aP=c+12
v=0
if uint32(f-37)<4294967261{x=v
goto d
}
K= *_i32(a,uint32(aP))
if uint32(d)<=uint32(K){x=v
goto d
}
aQ=int32(*_u8(a,uint32(K)))
switch aQ-43{case 0,2:goto Y
default:L=K
aR=1
}
Z:N=base.I32_div_u_s(int32(2147483647),f)
if uint32(d)<=uint32(L){goto aa
}
n=L
i=v
w=0
ab:ak=int32(*_u8(a,uint32(n)))
switch ak{case 0,9,10,12,13,32:Q=n
R=i
S=w
goto g
default:}
if base.I32_extend8_s(ak)<0{Q=n
R=i
S=w
goto g
}
al=int32(*_i8(a,uint32(ak)+uint32(_consts[249])))
if uint32(f)<=uint32(al){Q=n
R=i
S=w
goto g
}
aS=1
if N<i{O=aS
P=i
goto p
}
if i==N{goto ac
}
ad:O=w
P=f*i+al
p:aT=n+1
if aT!=d{n=aT
i=P
w=O
goto ab
}
Q=d
R=P
S=O
g:if S&255!=0{goto ae
}
aU=R
af:aV=Q
am=aU
ag: *_i32(a,uint32(aP))=aV
if aR!=0{goto ah
}
aW=0-am
ai:x=aW
d:aX= *_i32(a,uint32(c)+12)
if aO==aX{ap=aN
goto n
}
an=aX
ao=x
o: *_i32(a,uint32(c)+8)=an
ap=ao
n: *_i32(a,uint32(g)+4)=ap
goto a
z:bp=Fn31508(m,c+8,j+e,0)
a=m.M
*_i32(a,uint32(g)+4)=bp
goto a
y:bk= *_i32(a,uint32(l0))
aE=Fn30775(m,bk,aD,c+4)
a=m.M
bl=m.ExcPending
if bl!=0{goto q
}
*_i32(a,uint32(g)+4)=aE
bm= *_i32(a,uint32(c)+4)
if bm!=0{goto a
}
if j!=0{goto aj
}
ak:bn= *_i32(a,uint32(g)+4)
bo=0
*_u8(a,uint32(bn+j))=uint8(bo)
goto a
q:return 0
aj:base.MemoryCopy(m,aE,e,j)
goto ak
N:af=C+1
if af==d{f=B
goto e
}
bq=int32(*_u8(a,uint32(af)))
switch bq-43{case 0,2:f=B
goto e
default:D=af
aH=base.B2i32(aG!=45)
goto O
}
P:aL=D
ai=0
goto V
R:if A*E^2147483647<ah{F=aI
G=E
goto m
}
goto S
T:aK=2147483647
goto U
W:aM=ai
goto X
Y:aj=K+1
if aj==d{x=v
goto d
}
bs=int32(*_u8(a,uint32(aj)))
switch bs-43{case 0,2:x=v
goto d
default:L=aj
aR=base.B2i32(aQ!=45)
goto Z
}
aa:aV=L
am=0
goto ag
ac:if f*N^2147483647<al{O=aS
P=N
goto p
}
goto ad
ae:aU=2147483647
goto af
ah:aW=am
goto ai
L:aY=8879606
aZ=int32(*_u8(a,uint32(e)))
if aZ==0{goto al
}
aq=e+1
o=aY
ar=3
y=aZ
am:a0=int32(*_u8(a,uint32(o)))
if y!=a0{T=o
U=y
goto h
}
if a0==0{T=o
U=y
goto h
}
if ar==0{T=o
U=y
goto h
}
as=1
a1=o+as
a2=int32(*_u8(a,uint32(aq)))
if a2!=0{aq=aq+as
o=a1
ar=ar-as
y=a2
goto am
}
T=a1
U=0
h:a3=T
a4=U
an:bt=int32(*_u8(a,uint32(a3)))
a5=base.B2i32(a4-bt==0)
goto M
al:a3=aY
a4=0
goto an
K:bu= *_i32(a,uint32(l0)+16)
bv=m.T0[a6].(func(*base.Module,int32,int32,int32)int32)(m,e,j,bu)
a=m.M
bw=m.ExcPending
if bw!=0{goto q
}
*_i32(a,uint32(g)+4)=bv
goto a
}
func Fn32270(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ar,as,at,e,au,av,aw,ax,ay,az,aA,aB,aC,b,h,aD int32
var t,aE,aF,aG,aH,aI,k,u,P,aJ,Q,aK,R,v,S,T int32
var w,aL,U,x,H,V,aM,W,X,Y,aN,aO,aP,aQ,aR,aS int32
var aT,aU,g,o,I,aV,Z,p,aa,J,aW,aX,y,aY,K,aZ int32
var a0,q,z,ab,L,ac,a1,ad,a2,a3,ae,N,r,a4,a5,a6 int32
var a7,a8,s,a9,d,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,c int32
var i,bk,A,bl,bm,bn,bo,bp,l,B,af,bq,ag,br,ah,C int32
var ai,aj,D,bs,ak,E,O,al,bt,am,an,ao,bu,bv,bw,bx int32
var by,bz,bA,bB,ap,f,j,F,bC,bD,bE,bF,bG,n,G,aq int32
var bH,bI,bJ,bK,bL,bM int32
_,_,_,_,_,_=aN,aP,bu,bw,bI,bK
ar=m.G0
as=m.G4
if ar-as<65536{goto p
}
at=m.G0
e=at-112
m.G0=e
au=0
*_u8(a,uint32(l0)+260)=uint8(au)
*_i32(a,uint32(e)+104)=l1
av= *_i32(a,uint32(l2))
aw= *_i32(a,uint32(av)+12)
ax=m.T0[aw].(func(*base.Module,int32)int32)(m,l2)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==3{goto q
}
aR= *_i32(a,uint32(l2))
aS= *_i32(a,uint32(aR)+44)
m.T0[aS].(func(*base.Module,int32,int32,int32))(m,e+16,l2,l4)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l4))
if 0<aU{goto b
}
g=0
r:o=e+16
I=0
if g<I{N=I
goto i
}
aV= *_i32(a,uint32(o)+16)
if aV<=g{N=I
goto i
}
Z= *_i32(a,uint32(o))
if Z!=0{goto s
}
y= *_i32(a,uint32(l2)+4)
aY= *_i32(a,uint32(o)+4)
K= *_i32(a,uint32(aY+g<<2))
if 0<=K{goto t
}
a0= *_i32(a,uint32(y)+12)
q=y
z=a0+K&2147483647
c: *_i32(a,uint32(e+104))=z
ab= *_i32(a,uint32(o)+8)
if ab!=0{goto u
}
a2= *_i32(a,uint32(o)+12)
a3= *_i32(a,uint32(a2+g<<2))
ae=a3
v: *_i32(a,uint32(l2)+12)=ae
N=1
i:if N==0{goto b
}
r= *_i32(a,uint32(e)+104)
a4=int32(*_u8(a,uint32(r)))
if a4==50{goto w
}
x:a6=Fn37990(m,r,9007401)
a=m.M
if a6==0{s=l0+196
goto d
}
a7=Fn37990(m,r,8949370)
a=m.M
if a7==0{s=l0+132
goto d
}
a8=Fn37990(m,r,8471742)
a=m.M
if a8!=0{goto y
}
s=l0+68
d:a9=m.G0
d=a9-144
m.G0=d
ba=int32(*_u16(a,uint32(s)+4))
if 31<uint32(ba){goto e
}
bb= *_i32(a,uint32(l2))
bc= *_i32(a,uint32(bb)+12)
bd=m.T0[bc].(func(*base.Module,int32)int32)(m,l2)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==3{goto z
}
*_i32(a,uint32(d)+140)=0
by= *_i32(a,uint32(l2))
bz= *_i32(a,uint32(by)+16)
bA=m.T0[bz].(func(*base.Module,int32,int32,int32)int32)(m,l2,d+140,l4)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(d)+136)=bA
ap=8
f=d+ap
j= *_i32(a,uint32(d)+140)
*_u16(a,uint32(f)+4)=uint16(ap)
*_i32(a,uint32(f))=26254004
F= *_i32(a,uint32(d+136))
if F==0{goto A
}
if j< -1{goto f
}
if 0&base.B2i32(j== -1)!=0{goto f
}
if j== -1{goto B
}
bD=int32(*_u16(a,uint32(F+j<<1)))
if bD!=0{goto f
}
n=j
G=8
j:if n<=1023{goto C
}
*_i32(a,uint32(f)+8)=n
aq=G| -32
D: *_i32(a,uint32(f)+16)=F
*_u16(a,uint32(f)+4)=uint16(aq)
*_i32(a,uint32(f)+12)=n+1
k:bH= *_i32(a,uint32(d)+136)
*_i32(a,uint32(d)+4)=bH
bI=Fn35529(m,s,f)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=Fn35521(m,f)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
e:m.G0=d+144
y:bM= *_i32(a,uint32(l4))
if bM<=0{g=g+1
goto r
}
b:m.G0=e+112
return
p:base.Wasm_trap_unreachable()
for{}
a:return
q: *_i32(a,uint32(e)+16)=0
az= *_i32(a,uint32(l2))
aA= *_i32(a,uint32(az)+20)
aB=m.T0[aA].(func(*base.Module,int32,int32,int32)int32)(m,l2,e+16,l4)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(e)+108)=aB
b=e+40
h= *_i32(a,uint32(e)+16)
aD=8
*_u16(a,uint32(b)+4)=uint16(aD)
*_i32(a,uint32(b))=26254004
t= *_i32(a,uint32(e+108))
if t==0{goto E
}
if h< -1{goto g
}
if 0&base.B2i32(h== -1)!=0{goto g
}
if h== -1{goto F
}
aF=int32(*_u16(a,uint32(t+h<<1)))
if aF!=0{goto g
}
k=h
u=8
l:if k<=1023{goto G
}
*_i32(a,uint32(b)+8)=k
P=u| -32
H: *_i32(a,uint32(b)+16)=t
*_u16(a,uint32(b)+4)=uint16(P)
*_i32(a,uint32(b)+12)=k+1
m:aJ= *_i32(a,uint32(e)+108)
*_i32(a,uint32(e)+12)=aJ
Q=0
aK= *_i32(a,uint32(b)+8)
R=int32(*_i16(a,uint32(b)+4))
if R<Q{goto I
}
v=R>>5
J:S=v&(v>>31)
T=Fn35549(m,b,25849712,Q,12,S,v-S)
a=m.M
if 0<=T{goto K
}
L:aP=Fn35521(m,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
E:aE=2
*_u16(a,uint32(b)+4)=uint16(aE)
goto m
F:if h!= -1{k=h
u=8
goto l
}
aH=Fn35766(m,t)
a=m.M
aI=int32(*_u16(a,uint32(b)+4))
k=aH
u=aI
goto l
g:aG=1
*_u16(a,uint32(b)+4)=uint16(aG)
*_i64(a,uint32(b)+12)=0
goto m
G:P=u&31|k<<5
goto H
I:v=aK
goto J
K:w=T+12
aL= *_i32(a,uint32(b)+8)
U=int32(*_i16(a,uint32(b)+4))
if U<0{goto M
}
x=U>>5
N:if w<x{goto O
}
H=x
P:V=Fn35550(m,b,47,H,x-H)
a=m.M
if V<0{goto Q
}
Y=V
R:aN=Fn35544(m,b,w,Y-w,l0+260,25)
a=m.M
aO=0
*_u8(a,uint32(l0)+284)=uint8(aO)
goto L
M:x=aL
goto N
O:H=w
goto P
Q:aM= *_i32(a,uint32(b)+8)
W=int32(*_i16(a,uint32(b)+4))
if W<0{goto S
}
X=W>>5
T:Y=X
goto R
S:X=aM
goto T
s:p= *_i32(a,uint32(l2)+4)
aa= *_i32(a,uint32(p)+20)
J=int32(*_u16(a,uint32(Z+g<<1)))
if!(J<aa){aX= *_i32(a,uint32(p)+12)
q=p
z=aX+J-aa
goto c
}
aW= *_i32(a,uint32(p)+4)
q=p
z=aW+J
goto c
t:aZ= *_i32(a,uint32(y)+4)
q=y
z=aZ+K
goto c
u:L=int32(*_u16(a,uint32(ab+g<<1)))
ac= *_i32(a,uint32(q)+32)
if ac<=L{goto U
}
ad=L
V:ae=ad|1610612736
goto v
U:a1= *_i32(a,uint32(q)+28)
ad=a1+(L-ac)
goto V
w:a5=int32(*_u8(a,uint32(r)+1))
if a5==0{s=l0+4
goto d
}
goto x
z:bf=int32(*_u8(a,uint32(l0)+260))
if bf!=0{goto e
}
*_i32(a,uint32(d)+8)=0
bg= *_i32(a,uint32(l2))
bh= *_i32(a,uint32(bg)+20)
bi=m.T0[bh].(func(*base.Module,int32,int32,int32)int32)(m,l2,d+8,l4)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(d)+140)=bi
c=d+72
i= *_i32(a,uint32(d)+8)
bk=8
*_u16(a,uint32(c)+4)=uint16(bk)
*_i32(a,uint32(c))=26254004
A= *_i32(a,uint32(d+140))
if A==0{goto W
}
if i< -1{goto h
}
if 0&base.B2i32(i== -1)!=0{goto h
}
if i== -1{goto X
}
bm=int32(*_u16(a,uint32(A+i<<1)))
if bm!=0{goto h
}
l=i
B=8
n:if l<=1023{goto Y
}
*_i32(a,uint32(c)+8)=l
af=B| -32
Z: *_i32(a,uint32(c)+16)=A
*_u16(a,uint32(c)+4)=uint16(af)
*_i32(a,uint32(c)+12)=l+1
o:bq= *_i32(a,uint32(d)+140)
*_i32(a,uint32(d))=bq
ag=0
br= *_i32(a,uint32(c)+8)
ah=int32(*_i16(a,uint32(c)+4))
if ah<ag{goto aa
}
C=ah>>5
ab:ai=C&(C>>31)
aj=Fn35549(m,c,25849712,ag,12,ai,C-ai)
a=m.M
if 0<=aj{goto ac
}
ad:bw=Fn35521(m,c)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto e
W:bl=2
*_u16(a,uint32(c)+4)=uint16(bl)
goto o
X:if i!= -1{l=i
B=8
goto n
}
bo=Fn35766(m,A)
a=m.M
bp=int32(*_u16(a,uint32(c)+4))
l=bo
B=bp
goto n
h:bn=1
*_u16(a,uint32(c)+4)=uint16(bn)
*_i64(a,uint32(c)+12)=0
goto o
Y:af=B&31|l<<5
goto Z
aa:C=br
goto ab
ac:D=aj+12
bs= *_i32(a,uint32(c)+8)
ak=int32(*_i16(a,uint32(c)+4))
if ak<0{goto ae
}
E=ak>>5
af:if D<E{goto ag
}
O=E
ah:al=Fn35550(m,c,47,O,E-O)
a=m.M
if al<0{goto ai
}
ao=al
aj:bu=Fn35544(m,c,D,ao-D,l0+260,25)
a=m.M
bv=0
*_u8(a,uint32(l0)+284)=uint8(bv)
goto ad
ae:E=bs
goto af
ag:O=D
goto ah
ai:bt= *_i32(a,uint32(c)+8)
am=int32(*_i16(a,uint32(c)+4))
if am<0{goto ak
}
an=am>>5
al:ao=an
goto aj
ak:an=bt
goto al
A:bC=2
*_u16(a,uint32(f)+4)=uint16(bC)
goto k
B:if j!= -1{n=j
G=8
goto j
}
bF=Fn35766(m,F)
a=m.M
bG=int32(*_u16(a,uint32(f)+4))
n=bF
G=bG
goto j
f:bE=1
*_u16(a,uint32(f)+4)=uint16(bE)
*_i64(a,uint32(f)+12)=0
goto k
C:aq=G&31|n<<5
goto D
}
func Fn33164(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var D,g,E,j,d,c,i,k,s,t,h,n,F,u,G,H int32
var v,l,e,f,I,w,x,o,y,z,p,q,r,J,A,B int32
var C,K,b int32
if uint32(l2-3072)<4294965248{b=l2
goto a
}
if 2048<=uint32(l2){goto h
}
g= *_i32(a,uint32(l6))
if l1!=0{goto d
}
if 0<=g{goto d
}
E= *_i32(a,uint32(l5))
*_i32(a,uint32(l6))=E-1
return 2
a:return b
h:D= *_i32(a,uint32(l0+l2&1023<<1+896))
return D
d:j=l2&1023+448
d= *_i32(a,uint32(l5))
if d==g{p=j
goto e
}
c=d+1
if l3!=0{goto i
}
k=int32(*_u8(a,uint32(l4+d)))
s=base.I32_extend8_s(k)
if 0<=s{l=k
goto f
}
if uint32((s+58)&255)<252{goto c
}
if c==g{goto c
}
t=int32(*_i8(a,uint32(l4+c)))
if-65<t{goto c
}
e=t&255+k<<6-12416
f=d+2
b:I=int32(*_u16(a,uint32(l0+j<<1)))
w=j
x=I
j:o=int32(uint32(x)>>9)+w
y=int32(*_u16(a,uint32(l0+o<<1)))
z=y&511
if z<e{w=o
x=y
goto j
}
if e!=z{p=j
goto e
}
*_i32(a,uint32(l5))=f
p=o
e:q=1
r=l0+p<<(uint(q)%32)
J=int32(*_u16(a,uint32(r)))
A=int32(uint32(J)>>9)
if A==q{b=q
goto a
}
B=2
C=int32(*_u16(a,uint32(r+B)))
if A==B{b=C
goto a
}
K=int32(*_u16(a,uint32(r+4)))
b=K<<16|C
goto a
f:if l!=0{goto k
}
if 0<=g{goto l
}
*_i32(a,uint32(l6))=d
e= -1
f=c
goto b
i:i=int32(*_u16(a,uint32(l3+d<<1)))
if uint32(i)<384{l=i
goto f
}
if i&65472==8192{goto m
}
if 65533<uint32(i){e= -1
f=c
goto b
}
b=1
goto a
m:e=i-7808
f=c
goto b
c:h=1
n=d+2
if base.B2i32(g<=n)&base.B2i32(0<=g)!=0{b=h
goto a
}
switch k-226{case 0:goto n
default:b=h
goto a
case 13:goto o
}
g:e=v
f=d+3
goto b
o:G=int32(*_u8(a,uint32(l4+c)))
if G!=191{b=h
goto a
}
H=int32(*_u8(a,uint32(l4+n)))
if H&254!=190{b=h
goto a
}
v= -1
goto g
n:F=int32(*_u8(a,uint32(l4+c)))
if F!=128{b=h
goto a
}
u=int32(*_i8(a,uint32(l4+n)))
if-65<u{b=h
goto a
}
v=u&255|256
goto g
k:e=l
f=c
goto b
l:e=l
f=c
goto b
}
func Fn34220(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var o,P,Q,R,S,v,T,d,U,w,g,p,h,x,y,V int32
var W,e,X,z,i,b,A,j,c,Y,B,k,C,D,q,Z int32
var E,aa,ab,F,r,G,H,s,I,J,K,ac,l,f,ad,t int32
var u,ae,af,ag,L,N,ah,n,O,ai int32
o=0
P=m.G0
Q=m.G4
if P-Q<65536{goto d
}
R=m.G0
m.G0=R-32
S= *_i32(a,uint32(l6))
if S<=0{goto e
}
O=0
f:ai=m.G0
m.G0=ai+32
return O
d:base.Wasm_trap_unreachable()
for{}
e:v=0
T=m.G0
d=T-224
m.G0=d
U= *_i32(a,uint32(l6))
if v<U{n=o
goto a
}
w=1
if 0<l3{goto g
}
N=o
h:if l5==0{n=w
goto a
}
Fn34293(m,l5,l1-l0,N)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
n=w
a:m.G0=d+224
O=n
goto f
i: *_i32(a,uint32(l6))=8
n=0
goto a
g:g=v
p=o
j:h=l3-g
if 1073741823<=h{goto k
}
x=h<<1
l:if h<715827882{goto m
}
y=x
n:V= *_i32(a,uint32(l4))
W= *_i32(a,uint32(V)+12)
e=m.T0[W].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l4,4,y,d+16,200,d+12)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
z= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=z-3
if z<4{goto o
}
i=g
b=0
p:A=1
j=i+A
c=int32(*_u16(a,uint32(l2+i<<(uint(A)%32))))
if c&64512!=55296{goto q
}
Y=int32(*_u16(a,uint32(l2+j<<1)))
B=Y+c<<10
k=B-56613888
C=i+2
if 56679423<uint32(B){goto r
}
D=C
q=k
s:Z=int32(uint32(q)>>12)|224
*_u8(a,uint32(b+e))=uint8(Z)
F=D
r=q
G=b+1
t:H=F
s=G
I=r
J=int32(uint32(r)>>6)&63| -128
u:K=s+e
*_u8(a,uint32(K))=uint8(J)
ac=I&63|128
*_u8(a,uint32(K+1))=uint8(ac)
l=H
f=s+2
v:if l<l3{goto w
}
c:if p^2147483647<f{goto i
}
t=l
u=f
x:ae= *_i32(a,uint32(l4))
af= *_i32(a,uint32(ae)+8)
m.T0[af].(func(*base.Module,int32,int32,int32))(m,l4,e,u)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
L=u+p
if t<l3{g=t
p=L
goto j
}
N=L
goto h
k:x=2147483647
goto l
m:y=h*3
goto n
b:return 0
o:t=g
u=0
goto x
r:E=b+e
aa=int32(uint32(k)>>18)|240
*_u8(a,uint32(E))=uint8(aa)
ab=int32(uint32(k)>>12)&63|128
*_u8(a,uint32(E+1))=uint8(ab)
F=C
r=k
G=b+2
goto t
q:if uint32(c)<=127{goto y
}
if 2047<uint32(c){goto z
}
H=j
s=b
I=c
J=int32(uint32(c)>>6)| -64
goto u
y: *_u8(a,uint32(b+e))=uint8(c)
l=j
f=b+1
goto v
z:D=j
q=c
goto s
w:ad= *_i32(a,uint32(d)+12)
if f<ad{i=l
b=f
goto p
}
goto c
goto c
}
func Fn34566(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,ab,c,ac,ad,ae,af,ag,h,ah,w,ai,x,y,o,z int32
var A,aj,p,B,C,ak,D,al,E,am,i,an,d,F,ao,ap int32
var aq,ar,b,G,as,at,au,av,aw,e,q,ax,ay,j,az,H int32
var aA,I,J,r,K,L,aB,s,N,O,aC,P,aD,Q,aE,k int32
var l,aF,t,f,u,R,S,T,aG,v,aH,aI,U,V,aJ,aK int32
var W,aL,X,aM,aN,Y,Z,aa,aO,n int32
g=0
ab=int32(*_u16(a,uint32(l0)+4))
if l1<ab{n=g
goto a
}
if l1&-1024!=55296{goto e
}
d=1
f:F=d&65535
ao=int32(*_u16(a,uint32(l0)+30))
if uint32(ao)<=uint32(F){n=g
goto a
}
ap=int32(*_u16(a,uint32(l0)+22))
if uint32(F)<uint32(ap){t=l1
f=d
u=g
goto d
}
aq=int32(*_u16(a,uint32(l0)+26))
if uint32(aq)<=uint32(d&65535){t=l1
f=d
u=g
goto d
}
ar=int32(*_u16(a,uint32(l0)+24))
b=l1+int32(uint32(d&65528)>>3)-ar
if uint32(b)<=65535{goto g
}
*_i32(a,uint32(l3))=2
av=int32(uint32(b)>>10)-10304
*_u16(a,uint32(l2))=uint16(av)
aw=b&1023|56320
*_u16(a,uint32(l2)+2)=uint16(aw)
e= *_i32(a,uint32(l0)+32)
q= *_i32(a,uint32(e)+4)
if uint32(b)<=1114111{goto h
}
aE= *_i32(a,uint32(e)+12)
k=q
l=aE-1
b:aF=int32(*_u16(a,uint32(k+l<<1)))
t=b
f=aF
u=l2
d:R=f&65535
S=int32(*_u16(a,uint32(l0)+10))
if uint32(R)<uint32(S){n=u
goto a
}
if R!=S{goto i
}
j:v=t-44032
aH=base.I32_div_s(v,int32(588))
aI=aH+4352
*_u16(a,uint32(l2))=uint16(aI)
U=28
V=base.I32_div_s(v,U)
aJ=base.I32_rem_s(V,int32(21))
aK=aJ+4449
*_u16(a,uint32(l2)+2)=uint16(aK)
W=v-V*U
if W!=0{goto k
}
X=2
l: *_i32(a,uint32(l3))=X
return l2
a:return n
e:c= *_i32(a,uint32(l0)+32)
ac= *_i32(a,uint32(c)+4)
if uint32(l1)<=65535{goto m
}
if uint32(l1)<=1114111{goto n
}
am= *_i32(a,uint32(c)+12)
i=am-1
c:an=int32(*_u16(a,uint32(ac+i<<1)))
d=an
goto f
m:ad= *_i32(a,uint32(c))
ae=int32(*_u16(a,uint32(ad+int32(uint32(l1)>>5)&134217726)))
i=ae+l1&63
goto c
n:af= *_i32(a,uint32(c)+16)
if af<=l1{goto o
}
h= *_i32(a,uint32(c))
ah=int32(*_u8(a,uint32(c)+22))
if ah!=0{goto p
}
w=2040
q:ai=int32(*_u16(a,uint32(h+l1>>14<<1+w)))
x=int32(*_i16(a,uint32(h+int32(uint32(l1)>>8)&62+ai<<1)))
y=x&65535
o=int32(uint32(l1)>>4)
z=o&31
if 0<=x{goto r
}
p=1
B=2
C=h+y&32767<<(uint(p)%32)+o&24<<(uint(p)%32)+int32(uint32(z)>>(uint(B)%32))&6
ak=int32(*_u16(a,uint32(C)))
D=o&7<<(uint(p)%32)
al=int32(*_u16(a,uint32(C+D)+2))
E=ak<<(uint(D+B)%32)&196608|al
s:i=E+l1&15
goto c
o:ag= *_i32(a,uint32(c)+12)
i=ag-2
goto c
p:w=128
goto q
r:A=1
aj=int32(*_u16(a,uint32(h+z<<(uint(A)%32)+y<<(uint(A)%32))))
E=aj
goto s
g: *_u16(a,uint32(l2))=uint16(b)
*_i32(a,uint32(l3))=1
G= *_i32(a,uint32(l0)+32)
as= *_i32(a,uint32(G))
at=int32(*_u16(a,uint32(as+int32(uint32(b)>>5)&134217726)))
au= *_i32(a,uint32(G)+4)
k=au
l=at+b&63
goto b
h:ax= *_i32(a,uint32(e)+16)
if ax<=b{goto t
}
j= *_i32(a,uint32(e))
az=int32(*_u8(a,uint32(e)+22))
if az!=0{goto u
}
H=2040
v:aA=int32(*_u16(a,uint32(j+b>>14<<1+H)))
I=int32(*_i16(a,uint32(j+int32(uint32(b)>>8)&62+aA<<1)))
J=I&65535
r=int32(uint32(b)>>4)
K=r&31
if 0<=I{goto w
}
s=1
N=2
O=j+J&32767<<(uint(s)%32)+r&24<<(uint(s)%32)+int32(uint32(K)>>(uint(N)%32))&6
aC=int32(*_u16(a,uint32(O)))
P=r&7<<(uint(s)%32)
aD=int32(*_u16(a,uint32(O+P)+2))
Q=aC<<(uint(P+N)%32)&196608|aD
x:k=q
l=Q+b&15
goto b
t:ay= *_i32(a,uint32(e)+12)
k=q
l=ay-2
goto b
u:H=128
goto v
w:L=1
aB=int32(*_u16(a,uint32(j+K<<(uint(L)%32)+J<<(uint(L)%32))))
Q=aB
goto x
y:aM= *_i32(a,uint32(l0)+36)
aN=int32(*_u16(a,uint32(l0)+22))
Y=int32(*_u16(a,uint32(l0)+26))
if uint32(T)<uint32(Y){goto z
}
Z=aN+(f-Y)
A:aa=aM+Z&65534
aO=int32(*_u16(a,uint32(aa)))
*_i32(a,uint32(l3))=aO&31
n=aa+2
goto a
i:T=f&65535
aG=int32(*_u16(a,uint32(l0)+12))
if T!=aG|1{goto y
}
goto j
k:aL=W+4519
*_u16(a,uint32(l2)+4)=uint16(aL)
X=3
goto l
z:Z=f
goto A
}
func Fn35284(m*base.Module,l0 int32)int32{a:=m.M
var p,q,r,s,i,e,c,g,f,j,t,H,u,v,I,w int32
var h,J,x,y,z,A,n,k,B,K,C,D,b,d,o,E int32
var L,F,G,l int32
p= *_i32(a,uint32(l0)+20)
if p!=0{goto e
}
i= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+16)
if e<=i{l= -1
goto c
}
c=i+1
*_i32(a,uint32(l0)+8)=c
g= *_i32(a,uint32(l0))
f=int32(*_i8(a,uint32(g+i)))
j=f&255
if 0<=f{b=j
d=c
goto a
}
if c==e{goto d
}
if 4294967264<=uint32(f){goto f
}
if uint32(f)<4294967234{goto g
}
k=c
B=j&31
h:K=int32(*_u8(a,uint32(k+g)))
C=(K^ -128)&255
if 63<uint32(C){goto i
}
D=k+1
*_i32(a,uint32(l0)+8)=D
b=B<<6|C
d=D
a:o= *_i32(a,uint32(l0)+12)
if 0<=o{goto j
}
if d!=e{goto b
}
G= *_i32(a,uint32(l0)+4)
if G<0{goto b
}
*_i32(a,uint32(l0)+12)=G-base.B2i32(65535<uint32(b))
b:if uint32(b)<65536{l=b
goto c
}
*_i32(a,uint32(l0)+20)=b
l=int32(uint32(b)>>10)+55232
c:return l
e:q=0
*_i32(a,uint32(l0)+20)=q
r=p&1023|56320
s= *_i32(a,uint32(l0)+12)
if s<q{l=r
goto c
}
*_i32(a,uint32(l0)+12)=s+1
return r
d:b=65533
d=e
goto a
f:if uint32(f)<=4294967279{goto k
}
if 4294967284<uint32(f){goto l
}
v=int32(*_u8(a,uint32(c+g)))
I=int32(*_i8(a,uint32(int32(uint32(v)>>4))+uint32(_consts[251])))
w=j-240
if int32(uint32(I)>>(uint(w)%32))&1==0{goto m
}
h=i+2
*_i32(a,uint32(l0)+8)=h
if h==e{goto d
}
J=int32(*_u8(a,uint32(h+g)))
x=J^ -128
if 63<uint32(x&255){goto n
}
y=x
z=v&63|w<<6
A=h
o:n=A+1
*_i32(a,uint32(l0)+8)=n
if n==e{goto d
}
k=n
B=y&255|z<<6
goto h
k:t=j&15
H=int32(*_u8(a,uint32(t)+uint32(_consts[250])))
u=int32(*_u8(a,uint32(c+g)))
if int32(uint32(H)>>(uint(int32(uint32(u)>>5))%32))&1!=0{y=u&63
z=t
A=c
goto o
}
b=65533
d=c
goto a
l:b=65533
d=c
goto a
m:b=65533
d=c
goto a
n:b=65533
d=h
goto a
g:b=65533
d=c
goto a
i:b=65533
d=k
goto a
j:E=o+1
*_i32(a,uint32(l0)+12)=E
L= *_i32(a,uint32(l0)+4)
if 0<=L{goto b
}
if d!=e{goto b
}
if uint32(b)<65536{goto p
}
F=o+2
q: *_i32(a,uint32(l0)+4)=F
goto b
p:F=E
goto q
}
func Fn35850(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,d,I,r,b,s,t,f,u,e,J,K,g,v,L,h int32
var w,i,x,j,k,N,y,O,z,P,c,A,B,l,n,C int32
var D,Q,E,F,G,o,R,H,S,p int32
if l1&-1024==55296{goto e
}
f:q=l0+l1>>11<<2
d= *_i32(a,uint32(q))
I= *_i32(a,uint32(l0)+uint32(_consts[258]))
if d==I{goto g
}
if 0<=d{f=d
goto a
}
return-1
b:return p
a:u=l0+f<<2+int32(uint32(l1)>>3)&252
e= *_i32(a,uint32(u)+2176)
J= *_i32(a,uint32(l0)+uint32(_consts[252]))
if e==J{goto c
}
K= *_i32(a,uint32(l0+e>>5<<2)+uint32(_consts[254]))
if K!=1{goto c
}
return e
e:if l2!=0{f=2048
goto a
}
goto f
g:r= -1
b= *_i32(a,uint32(l0)+uint32(_consts[259]))
if 35424<b{p=r
goto b
}
*_i32(a,uint32(l0)+uint32(_consts[259]))=b- -64
s=l0+2176
t=2
base.MemoryCopy(m,s+b<<(uint(t)%32),s+d<<(uint(t)%32),int32(256))
if b<0{p=r
goto b
}
*_i32(a,uint32(q))=b
f=b
goto a
c:g= *_i32(a,uint32(l0)+uint32(_consts[253]))
if g!=0{goto h
}
h= *_i32(a,uint32(l0)+uint32(_consts[256]))
w=h+32
i= *_i32(a,uint32(l0)+uint32(_consts[257]))
if i<w{goto i
}
j: *_i32(a,uint32(l0)+uint32(_consts[256]))=w
c=h
A=h>>5
k:B= *_i32(a,uint32(l0)+uint32(_consts[255]))
l=2
base.MemoryCopy(m,B+c<<(uint(l)%32),B+e<<(uint(l)%32),int32(128))
n=l0+144172
C=0
*_i32(a,uint32(n+A<<(uint(l)%32)))=C
if c<C{goto l
}
D=n+int32(uint32(c)>>3)&536870908
Q= *_i32(a,uint32(D))
E=1
*_i32(a,uint32(D))=Q+E
F=u+2176
G= *_i32(a,uint32(F))
o=n+G>>5<<2
R= *_i32(a,uint32(o))
H=R-E
*_i32(a,uint32(o))=H
if H==0{goto m
}
n: *_i32(a,uint32(F))=c
p=c
goto b
h:v=g>>5
L= *_i32(a,uint32(l0+v<<2)+uint32(_consts[254]))
*_i32(a,uint32(l0)+uint32(_consts[253]))=0-L
c=g
A=v
goto k
i:x=131072
if i<x{j=x
goto d
}
if uint32(i)<=1115263{j=1115264
goto d
}
return-1
d:k=Fn34278(m,j<<2)
a=m.M
N=m.ExcPending
if N!=0{goto o
}
if k==0{goto p
}
y= *_i32(a,uint32(l0)+uint32(_consts[255]))
O= *_i32(a,uint32(l0)+uint32(_consts[256]))
z=O<<2
if z!=0{goto q
}
r:Fn34280(m,y)
a=m.M
P=m.ExcPending
if P==0{*_i32(a,uint32(l0)+uint32(_consts[257]))=j
*_i32(a,uint32(l0)+uint32(_consts[255]))=k
goto j
}
o:return 0
p:return-1
q:base.MemoryCopy(m,k,y,z)
goto r
l:return-1
m:S= *_i32(a,uint32(l0)+uint32(_consts[253]))
*_i32(a,uint32(o))=0-S
*_i32(a,uint32(l0)+uint32(_consts[253]))=G
goto n
}
func Fn37314(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,w,j,k,x,y,z,f,A,B,C,b,D,E int32
var F,G,q,g,H,I,J,K,L,N,O,P,l,n,h,Q int32
var c,R,S,T,U,V,W,X,Y,d,Z,aa,ab,ac,ad,ae int32
var af,ag,ah int32
var r,ai,s,o,aj,e,i float64
var p int64
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
m.G0=v-32
if 2<=uint32(l1){goto g
}
j=1
if l1==j{goto h
}
i:f=Fn37335(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if f==0{goto j
}
r=math.Float64frombits(uint64(0x7ff8000000000000))
B= *_i32(a,uint32(f))
if uint32(B)<8{o=r
goto d
}
C= *(*int32)(unsafe.Add(a,_consts[260]))
b=m.T0[C].(func(*base.Module,int32)int32)(m,32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b==0{goto k
}
p=0
*_i64(a,uint32(b)+24)=p
*_i64(a,uint32(b)+8)=p
*_i64(a,uint32(b)+16)=p
*_i64(a,uint32(b))=8461085573135
q=1
*_u16(a,uint32(b)+24)=uint16(q)
*_i32(a,uint32(b)+8)=17
g=Fn37337(m,b,f,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if g!=0{goto l
}
s=math.Float64frombits(uint64(0x7ff8000000000000))
m:L= *(*int32)(unsafe.Add(a,_consts[261]))
m.T0[L].(func(*base.Module,int32))(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
o=s
d:O= *(*int32)(unsafe.Add(a,_consts[261]))
m.T0[O].(func(*base.Module,int32))(m,f)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
l=0
e=o
n=j
e:h=0
if base.F64_ne(e,e)!=0{d=h
goto c
}
i=base.F64_floor(base.F64_div(e,float64(86400)))
if base.F64_le(i,float64(-2.147483648e+09))!=0{d=h
goto c
}
if base.F64_ge(i,float64(2.147483647e+09))!=0{d=h
goto c
}
Q= *(*int32)(unsafe.Add(a,_consts[260]))
c=m.T0[Q].(func(*base.Module,int32)int32)(m,16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if c==0{goto n
}
*_i64(a,uint32(c))=0
*_i32(a,uint32(c)+4)=base.I32_trunc_sat_f64_s(i)
*_f64(a,uint32(c)+8)=base.F64_add(e,base.F64_mul(i,float64(-86400)))
V=Fn37334(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[261]))
m.T0[X].(func(*base.Module,int32))(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=V
c:if n==0{goto o
}
p:if d==0{goto q
}
ae=Fn16176(m,d)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn16145(m,l0,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:ah=m.G0
m.G0=ah+32
return
f:base.Wasm_trap_unreachable()
for{}
g:Fn16139(m,l0,12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
r:aj=Fn16149(m,k)
a=m.M
l=k
e=aj
n=0
goto e
h:k=Fn16150(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+8)
if y!=0{goto s
}
if k!=0{goto r
}
goto i
s:Fn16139(m,l0,11)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
j:l=0
e=math.Float64frombits(uint64(0x7ff8000000000000))
n=j
goto e
k:E= *(*int32)(unsafe.Add(a,_consts[262]))
F= *(*int32)(unsafe.Add(a,_consts[263]))
m.T0[F].(func(*base.Module,int32,int32,int32))(m,E,9722535,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
o=r
goto d
l:ai= *_f64(a,uint32(g)+8)
I= *_i32(a,uint32(g)+4)
J= *(*int32)(unsafe.Add(a,_consts[261]))
m.T0[J].(func(*base.Module,int32))(m,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
s=base.F64_add(ai,base.F64_mul(base.F64_convert_i32_s(I),float64(86400)))
goto m
n:S= *(*int32)(unsafe.Add(a,_consts[262]))
T= *(*int32)(unsafe.Add(a,_consts[263]))
m.T0[T].(func(*base.Module,int32,int32,int32))(m,S,9722426,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=h
goto c
o:Z= *(*int32)(unsafe.Add(a,_consts[261]))
m.T0[Z].(func(*base.Module,int32))(m,l)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto p
q:ab=Fn16175(m,9844351)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn16145(m,l0,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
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
