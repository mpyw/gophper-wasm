//go:build !arm64 && !amd64

package p199
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p198"
"math"
"unsafe"
)
func Fn468(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,j,k,w,h,x,l,y,z,n,o,p,q,A,B int32
var i,r,C,D,E,g,F,G,H,I,c,J,s,K,L,N int32
var O,d,P,Q,R,S,T,U,V,W,X,Y,Z,aa,e,ab int32
var ac,f,ad,t,ae,af,ag,ah int32
var ai,u int64
_,_,_,_,_,_,_=D,H,L,R,W,Z,af
v=m.G0
b=v-16
m.G0=b
*_i64(a,uint32(b)+8)=2
j= *_i32(a,uint32(l0)+28)
if 2<=uint32(j){goto e
}
if j==0{goto c
}
h=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==4{goto f
}
l=1
y=Fn11526(m,h,b+8,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto c
}
n=9
o=h
p=l
g:q=0
Fn11503(m,n,p,q,q,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=b+16
return
c:B= *_i32(a,uint32(l0)+16)
i=B-8
r= *_i32(a,uint32(i))
if r==0{goto h
}
u= *_i64(a,uint32(b)+8)
if 2<uint64(u){goto d
}
switch base.I32_wrap_i64(u)-1{case 0:goto d
case 1:goto i
default:}
g=Fn16350(m,r,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if g<=0{goto j
}
c=Fn11462(m,(g+28)&-8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
s=c+20
*_i32(a,uint32(b)+4)=s
K= *_i32(a,uint32(i))
L=Fn16350(m,K,b+4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
O=0
*_u8(a,uint32(g+s))=uint8(O)
goto b
e:k=1
Fn11502(m,0,k)
a=m.M
w=m.ExcPending
if w==0{n=k
o=0
p=0
goto g
}
a:return
f:ai= *_i64(a,uint32(h))
*_i64(a,uint32(b)+8)=ai
goto c
h:C= *(*int32)(unsafe.Add(a,_consts[0]))
D=Fn11970(m,C,9019099,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
d:Fn11511(m,1,9254441,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
i:d=Fn17197(m,24127388)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if d==0{goto k
}
T= *_i32(a,uint32(i))
U=Fn16577(m,d,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto l
}
e=Fn17205(m,d,3,0,b+4)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+4)
f=Fn11462(m,(e+28)&-8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
t=f+20
if e!=0{goto m
}
n:ae=0
*_u8(a,uint32(e+t))=uint8(ae)
af=Fn17198(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
goto b
j:G= *(*int32)(unsafe.Add(a,_consts[0]))
H=Fn11970(m,G,8736811,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
k:Q= *(*int32)(unsafe.Add(a,_consts[0]))
R=Fn11970(m,Q,9241516,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
l:W=Fn17198(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[0]))
Z=Fn11970(m,Y,9254494,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
m:base.MemoryCopy(m,t,ac,e)
goto n
}
func Fn811(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,t,u,v,j,w,x,k,y,z,l,A,B,C,D int32
var n,g,E,o,F,G,H,I,d,J,K,p,L,N,i,q int32
var O,P,e,f,Q,r,s,R,S,T int32
var h,U int64
_,_,_,_=y,A,C,L
c=m.G0
b=c+ -64
m.G0=b
h=0
*_i64(a,uint32(b)+48)=h
*_i32(a,uint32(b)+44)=0
*_i64(a,uint32(b)+36)=h
*_i64(a,uint32(b)+28)=h
*_i64(a,uint32(b)+20)=h
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=c+ -4
*_i32(a,uint32(b)+4)=c+ -8
*_i32(a,uint32(b)+8)=c+ -16
u=Fn11538(m,t,8785246,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto b
}
j=Fn812(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if j==0{goto e
}
x=int32(*_u8(a,uint32(b)+48))
if x&1!=0{goto f
}
g:n= *(*int32)(unsafe.Add(a,_consts[1]))
if n==0{goto h
}
o=n
i:U= *_i64(a,uint32(b)+48)
*_u32(a,uint32(b)+12)=uint32(U)
F= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+16)=F
G= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+24)=G
H=Fn815(m,o,c+-52)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d= *_i32(a,uint32(b)+32)
if H!=0{goto j
}
if d!=0{goto k
}
*_i32(a,uint32(l1)+8)=6
T= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(l1))=T
b:m.G0=b- -64
return
a:return
e: *_i32(a,uint32(l1)+8)=2
goto b
f:switch j-15{case 0:goto l
default:case 16:goto m
}
c:C=Fn11072(m,8857699,21,1,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto g
l:l=1
A=Fn11072(m,8894549,25,l,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
m:k=1
y=Fn11072(m,8692050,22,k,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
h:g=Fn11470(m,1,136)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(g)+36)=435
*_i32(a,uint32(g)+32)=436
*(*int32)(unsafe.Add(a,_consts[1]))=g
o=g
goto i
j:if d==0{goto d
}
J=int32(*_u8(a,uint32(b)+44))
if J&1==0{goto d
}
Fn11415(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d:p= *(*int32)(unsafe.Add(a,_consts[1]))
if p!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
n:L=Fn14995(m,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[1]))
if i!=0{goto p
}
q: *(*int32)(unsafe.Add(a,_consts[1]))=0
goto o
p:q= *_i32(a,uint32(i)+68)
if q!=0{goto r
}
s:Fn11415(m,i)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto q
r:Fn11415(m,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto s
k:e= *_i32(a,uint32(b)+40)
f=Fn11462(m,(e+28)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
r=f+20
if e!=0{goto t
}
u: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
s=0
*_u8(a,uint32(e+r))=uint8(s)
R=int32(*_u8(a,uint32(b)+44))
if R&1==s{goto b
}
Fn11415(m,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
t:base.MemoryCopy(m,r,d,e)
goto u
}
func Fn867(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,Y,l,b,y,z,A,B,t,C,f,Z,D,n,o,p int32
var aa,ab,E,F,g,ac,ad,u,ae,af,G,ag,H,ah,ai,aj int32
var ak,al,I,am,an,J,K,L,ao,N,ap,aq,c,ar,q,O int32
var v,w,r,h,as,P,Q,i,R,S,at,au,T,av,aw,U int32
var V,ax,W,ay,az,d,aA,s,X,x,aB,j,k int32
var aC,aD int64
_=aj
e=0
Y=m.G0
l=Y-16
m.G0=l
if l1==e{k=e
goto b
}
b= *_i32(a,uint32(l1)+8)
if b==0{k=e
goto b
}
y= *_i32(a,uint32(l2))
if y==0{goto g
}
z=2
A=l5&z
B=y
t=1
C=e
h:f=Fn11122(m,B)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
D= *_i32(a,uint32(f)+16)
if D==0{goto i
}
n=0
o=D
p=t
j:aa=int32(*_u8(a,uint32(b)+77))
if aa!=0{r=o
h=p
goto c
}
ab= *(*int32)(unsafe.Add(a,_consts[3]))
if ab!=0{r=o
h=p
goto c
}
E=o-n
F= *_i32(a,uint32(b)+60)
if uint32(E)<uint32(F){goto k
}
g=F
l:if g!=0{goto m
}
n: *_i32(a,uint32(b)+4)=g
u=Fn15008(m,b,A+z)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
switch u+5{case 0,5:I=p
goto e
default:case 6:goto o
}
Fn11124(m,f)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
G=0
*_i32(a,uint32(b)+4)=G
ag= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b))=ag
if uint32(u-3)<4294967287{goto p
}
H=2-u
q:ah= *_i32(a,uint32(H<<2)+uint32(_consts[4]))
*_i32(a,uint32(l))=ah
Fn10898(m,0,8,8631393,l)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
k=G
b:m.G0=l+16
return k
f:if S==0{j=i
goto d
}
at=int32(*_u8(a,uint32(b)+77))
if at&1!=0{j=i
goto d
}
au= *(*int32)(unsafe.Add(a,_consts[3]))
if au!=0{j=i
goto d
}
T=i
r:av=Fn15008(m,b,4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
U= *_i32(a,uint32(b)+68)
V= *_i32(a,uint32(b)+16)
if uint32(V)<uint32(U){goto s
}
x=T
t:aB= *(*int32)(unsafe.Add(a,_consts[3]))
if av|aB==0{T=x
goto r
}
j=x
d:if l4==0{k=j
goto b
}
*_i32(a,uint32(l4))=R
k=j
goto b
g:i=1
R=e
S=l5&2
goto f
u:i=h
R=P
S=A
goto f
c:Fn11124(m,f)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
P=r+C
Q= *_i32(a,uint32(l2))
if Q!=0{B=Q
t=h
C=P
goto h
}
goto u
a:return 0
i:r=0
h=t
goto c
v:r=w
h=v
goto c
k:g=E
goto l
m:ac= *_i32(a,uint32(b))
ad= *_i32(a,uint32(f)+12)
base.MemoryCopy(m,ac,ad+n,g)
goto n
e:am= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=0
an= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b))=an
J=n+g-am
K= *_i32(a,uint32(b)+68)
L= *_i32(a,uint32(b)+16)
if uint32(L)<uint32(K){goto w
}
v=I
x:w= *_i32(a,uint32(f)+16)
if uint32(J)<uint32(w){n=J
o=w
p=v
goto j
}
goto v
o:aj=Fn15010(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=1
*_u8(a,uint32(b)+77)=uint8(al)
I=2
goto e
p:H=9
goto q
w:ao= *_i32(a,uint32(b)+64)
N=K-L
ap=Fn11472(m,ao,N)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=Fn11121(m,l0,ap,N,1,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
q= *_i32(a,uint32(l3)+4)
if c!=q{goto y
}
z:aC= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+12)=aC
v=2
goto x
y: *_i32(a,uint32(c))=0
*_i32(a,uint32(c)+4)=q
if q!=0{goto A
}
O=l3
B: *_i32(a,uint32(O))=c
*_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(l3)+4)=c
goto z
A:O=q
goto B
s:ax= *_i32(a,uint32(b)+64)
W=U-V
ay=Fn11472(m,ax,W)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
d=Fn11121(m,l0,ay,W,1,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
s= *_i32(a,uint32(l3)+4)
if d!=s{goto C
}
D:aD= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+12)=aD
x=2
goto t
C: *_i32(a,uint32(d))=0
*_i32(a,uint32(d)+4)=s
if s!=0{goto E
}
X=l3
F: *_i32(a,uint32(X))=d
*_i32(a,uint32(d)+8)=l3
*_i32(a,uint32(l3)+4)=d
goto D
E:X=s
goto F
}
func Fn977(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,t,u,e,v,w,x int32
var y,c,z,f,A,B,C,D,E,F,g,h int32
var i,j int64
_,_=x,C
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-448
m.G0=b
Fn13406(m,10389872,l1,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[5]))
base.MemoryFill(m,b+72,int32(0),int32(376))
q= *(*int32)(unsafe.Add(a,_consts[6]))
r=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,8680685,13,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+432)=10389952
*_i32(a,uint32(b)+352)=23768808
*_i32(a,uint32(b)+76)=r
d=Fn11597(m,b+72,0,73760)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+16)=p
Fn11598(m,d,1,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=274877906944
*_i64(a,uint32(b)+48)=i
e=0
*_i32(a,uint32(b)+64)=e
v= *(*int32)(unsafe.Add(a,_consts[7]))
w= *_i32(a,uint32(v)+92)
*_i64(a,uint32(b)+8)=i
x=Fn11611(m,d,w,b+56,641,e,b+8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+40)=0
c=Fn11413(m,32)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+16)=5
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=644245094401
f=0
*_u8(a,uint32(c)+25)=uint8(f)
A=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
*_u8(a,uint32(c)+24)=uint8(A)
B= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(c)+20)=B
j=68719476736
*_i64(a,uint32(b)+24)=j
*_i64(a,uint32(b))=j
C=Fn11611(m,d,c,b+32,641,f,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=int32(*_u8(a,uint32(c)+4))
if E&64!=0{goto b
}
F= *_i32(a,uint32(c))
g=F-1
*_i32(a,uint32(c))=g
if g!=0{goto b
}
Fn38023(m,c)
a=m.M
b: *(*int32)(unsafe.Add(a,_consts[10]))=d
*_i32(a,uint32(d)+292)=559
h=27970556
*_i32(a,uint32(d)+280)=h
base.MemoryCopy(m,h,int32(23768808),int32(92))
*(*int32)(unsafe.Add(a,_consts[11]))=560
*(*int32)(unsafe.Add(a,_consts[12]))=561
*(*int32)(unsafe.Add(a,_consts[13]))=562
*(*int32)(unsafe.Add(a,_consts[14]))=563
*(*int32)(unsafe.Add(a,_consts[15]))=16
*(*int32)(unsafe.Add(a,_consts[16]))=564
*(*int32)(unsafe.Add(a,_consts[17]))=565
*(*int32)(unsafe.Add(a,_consts[18]))=566
*(*int32)(unsafe.Add(a,_consts[19]))=567
*(*int32)(unsafe.Add(a,_consts[20]))=568
*(*int32)(unsafe.Add(a,_consts[21]))=569
*(*int32)(unsafe.Add(a,_consts[22]))=570
m.G0=b+448
return 0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn1540(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,C,k,l,n,D,E,F,h,o,p,q int32
var G,H,I,r,J,K,s,L,N,i,j,O,c,d,P,Q int32
var R,f,S,T,g,U,t,u,v,w,V,W,X,e,Y,x int32
_=L
y=m.G0
b=y-96
m.G0=b
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+92)=0
A= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(b)+36)=A
*_i32(a,uint32(b)+32)=b+92
B=Fn11538(m,z,9602952,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto b
}
k= *_i32(a,uint32(l0)+16)
l=k-16
n= *_i32(a,uint32(l))
if n==0{goto f
}
h= *_i32(a,uint32(n))
o= *_i32(a,uint32(b)+92)
if o==0{s=h
goto d
}
p= *_i32(a,uint32(o))
q= *_i32(a,uint32(p-16))
if q==0{goto g
}
r= *_i32(a,uint32(q))
J= *_i32(a,uint32(r)+32)
if J==h{s=r
goto d
}
Fn1428(m,4,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=b+96
return
a:return
f:D= *_i32(a,uint32(k)+16)
E= *_i32(a,uint32(D)+4)
*_i32(a,uint32(b))=E
Fn13876(m,0,9202913,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
d: *_i64(a,uint32(b)+80)=0
*_i32(a,uint32(b)+76)=840
*_i32(a,uint32(b)+72)=b+80
L=Fn1535(m,b+48,l,h,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i= *_i32(a,uint32(b)+80)
if i!=0{goto h
}
X= *(*int32)(unsafe.Add(a,_consts[2]))
e=X
c: *_i32(a,uint32(l1))=e
Y= *_i32(a,uint32(e)+4)
if Y&64!=0{goto i
}
x=262
j: *_i32(a,uint32(l1)+8)=x
goto b
g:G= *_i32(a,uint32(p)+16)
H= *_i32(a,uint32(G)+4)
*_i32(a,uint32(b)+16)=H
Fn13876(m,0,9202913,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
h:j=0
O= *_i32(a,uint32(i)+16)
*_u8(a,uint32(i+O)+20)=uint8(j)
c= *_i32(a,uint32(b)+80)
if c==j{e=j
goto c
}
d= *_i32(a,uint32(c)+16)
P= *_i32(a,uint32(b)+84)
if uint32(P)<=uint32(d){goto k
}
Q=int32(*_u8(a,uint32(c)+4))
if Q&64!=0{goto e
}
R= *_i32(a,uint32(c))
if R!=1{goto e
}
f=Fn11467(m,c,1,d,24)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f)+16)=d
T= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=T& -513
*_i32(a,uint32(b)+84)=d
e=f
goto c
k:e=c
goto c
e:g=Fn11462(m,(d+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(g)+16)=d
*_i64(a,uint32(g))=94489280513
*_i64(a,uint32(g)+8)=0
t= *_i32(a,uint32(c)+16)
if uint32(d)<uint32(t){goto l
}
u=t
m:v=u+1
if v!=0{goto n
}
o:V=int32(*_u8(a,uint32(c)+4))
if V&64==0{goto p
}
q: *_i32(a,uint32(b)+84)=d
e=g
goto c
l:u=d
goto m
n:w=20
base.MemoryCopy(m,g+w,c+w,v)
goto o
p:W= *_i32(a,uint32(c))
*_i32(a,uint32(c))=W-1
goto q
i:x=6
goto j
}
func Fn1584(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,Q,b,R,S,T,e,U,o,p,V,W,X,y,f,c int32
var Y,q,g,z,r,s,t,A,Z,B,h,aa,C,u,i,ab int32
var ac,ad,ae,af,ag,ah,D,E,F,v,j,ai,G,H,I,J int32
var K,d,k,L,aj,ak,l,al,am,w,N,O,x,P,an,ao int32
var ap int32
_,_=W,ag
n=0
Q=m.G0
b=Q-80
m.G0=b
R=1
*_u8(a,uint32(l0)+8)=uint8(R)
Fn13253(m,b+8,n,n,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn13265(m,b+8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=l2
h:U= *_i32(a,uint32(e)+4)
if U!=1{goto f
}
if l3!=0{goto d
}
o= *_i32(a,uint32(e)+36)
if o==0{goto d
}
p= *_i32(a,uint32(o)+12)
if p==0{goto d
}
V=Fn37997(m,p)
a=m.M
*_i32(a,uint32(b)+72)=13
*_i32(a,uint32(b)+64)=o
W=Fn13291(m,b+8,p,V,b- -64)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d:y= *_i32(a,uint32(e)+44)
if y==0{goto f
}
f=y
i:c= *_i32(a,uint32(f)+36)
if c==0{goto b
}
Y= *_i32(a,uint32(c)+12)
if Y==0{goto b
}
q= *_i32(a,uint32(c)+16)
g= *(*int32)(unsafe.Add(a,_consts[24]))
if q==g{goto g
}
if q&1!=0{goto j
}
z=q
k:if z!=0{goto b
}
r= *_i32(a,uint32(c)+8)
if r==g{goto l
}
if r==0{goto m
}
if g==0{goto n
}
s=r
t=g
o:A=int32(*_u8(a,uint32(s)))
Z=int32(*_u8(a,uint32(t)))
if A!=Z{goto p
}
B=1
if A!=0{s=s+B
t=t+B
goto o
}
h=1
c:if h==0{goto b
}
aa= *_i32(a,uint32(c)+16)
if aa!=0{goto g
}
*_i32(a,uint32(c)+16)=g
g:C= *_i32(a,uint32(f)+12)
if C==0{goto b
}
u= *_i32(a,uint32(C)+40)
if u==0{goto b
}
i= *_i32(a,uint32(f)+8)
ab=Fn37997(m,i)
a=m.M
ac=Fn37997(m,u)
a=m.M
ad=Fn1575(m,l1,i,ab,u,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn37997(m,i)
a=m.M
*_i32(a,uint32(b)+72)=13
*_i32(a,uint32(b)+64)=ad
ag=Fn13291(m,b+8,i,af,b- -64)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b:D= *_i32(a,uint32(f)+24)
if D!=0{f=D
goto i
}
f:E= *_i32(a,uint32(e)+20)
if E!=0{e=E
goto h
}
F= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=F
v=0
j=Fn11465(m,F,4,v)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l0))=j
G= *_i32(a,uint32(b)+28)
if G==0{goto e
}
H= *_i32(a,uint32(b)+24)
I=134217727
J=G+I
K=J&I
if K!=0{goto q
}
x=H
P=v
r:an=int32(*_u8(a,uint32(x)+8))
if an==0{goto e
}
ao= *_i32(a,uint32(x))
*_i32(a,uint32(j+P<<2))=ao
e:Fn13313(m,b+8)
a=m.M
ap=m.ExcPending
if ap==0{m.G0=b+80
return
}
a:return
j:z=0
goto k
l:h=1
goto c
m:h=0
goto c
n:h=0
goto c
p:h=0
goto c
q:d=H
k=v
L=(K+1)&268435454
s:aj=int32(*_u8(a,uint32(d+8)))
if aj!=0{goto t
}
l=k
u:al=int32(*_u8(a,uint32(d+40)))
if al!=0{goto v
}
w=l
w:N=d- -64
O=L-2
if O!=0{d=N
k=w
L=O
goto s
}
if J&1!=0{goto e
}
x=N
P=w
goto r
t:ak= *_i32(a,uint32(d))
*_i32(a,uint32(j+k<<2))=ak
l=k+1
goto u
v:am= *_i32(a,uint32(d+32))
*_i32(a,uint32(j+l<<2))=am
w=l+1
goto w
}
func Fn1715(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,E,f,h,F,o,i,p,G,j,H,q,I,J,b,K int32
var k,r,l,L,s,n,t,N,c,O,P,Q,R,S,T,u int32
var d,v,U,V,w,W,x,X,e,Y,Z,y,g,z,aa,ab int32
var ac,ad,ae,af,A,B,C,ag int32
D= *_i32(a,uint32(l1)+4)
switch D-9{case 0,4:f=l1
goto f
default:}
E= *_i32(a,uint32(l1)+32)
f=E
f:if l3==1{goto g
}
b=Fn15381(m,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if b==0{goto h
}
if l3!=0{goto i
}
j:C=b
k:return C
h:Fn1427(m,13,8597106,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return 0
g:h= *_i32(a,uint32(l2))
F=int32(*_u8(a,uint32(l2)+8))
if F==8{goto l
}
H= *_i32(a,uint32(h)+16)
q=Fn15386(m,f,h+20,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if q!=0{C=q
goto k
}
Fn1427(m,13,8597106,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return 0
l:o=h-16
i=0
if o==i{j=i
goto c
}
p= *_i32(a,uint32(o))
if p==0{j=i
goto c
}
G= *_i32(a,uint32(p))
j=G
c:return j
a:return 0
i:k=0
m:r=l2+k<<4
l= *_i32(a,uint32(r))
L=int32(*_u8(a,uint32(r)+8))
if L==8{goto n
}
X= *_i32(a,uint32(l)+16)
e=Fn15386(m,f,l+20,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if e!=0{goto o
}
Fn1427(m,13,8597106,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d:y= *_i32(a,uint32(b)+12)
if y!=0{goto p
}
q:ad= *(*int32)(unsafe.Add(a,_consts[25]))
m.T0[ad].(func(*base.Module,int32))(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
return 0
b:B=k+1
if B!=l3{k=B
goto m
}
goto j
o:af= *_i32(a,uint32(b)+12)
if af==0{goto r
}
A= *_i32(a,uint32(b)+16)
*_i32(a,uint32(A)+24)=e
*_i32(a,uint32(e)+28)=A
s: *_i32(a,uint32(e)+20)=b
*_i32(a,uint32(b)+16)=e
goto b
n:s=l-16
n=0
if s==n{c=n
goto e
}
t= *_i32(a,uint32(s))
if t==0{c=n
goto e
}
N= *_i32(a,uint32(t))
c=N
e:if c==0{goto t
}
P=Fn1716(m,l0,b,c,0,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto d
}
R= *_i32(a,uint32(c)+20)
if R!=0{goto u
}
v:T= *_i32(a,uint32(c)+4)
if T==11{goto w
}
W= *_i32(a,uint32(b)+12)
if W==0{goto x
}
x= *_i32(a,uint32(b)+16)
*_i32(a,uint32(x)+24)=c
*_i32(a,uint32(c)+28)=x
y: *_i32(a,uint32(c)+20)=b
*_i32(a,uint32(b)+16)=c
goto b
t:Fn1428(m,11,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
u:Fn15401(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto v
w:u= *_i32(a,uint32(c)+12)
if u==0{goto b
}
d=u
z:v= *_i32(a,uint32(d)+24)
Fn15401(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+12)
if V==0{goto A
}
w= *_i32(a,uint32(b)+16)
*_i32(a,uint32(w)+24)=d
*_i32(a,uint32(d)+28)=w
B: *_i32(a,uint32(d)+20)=b
*_i32(a,uint32(b)+16)=d
if v!=0{d=v
goto z
}
goto b
A: *_i32(a,uint32(b)+12)=d
goto B
x: *_i32(a,uint32(b)+12)=c
goto y
p:g=y
C:z= *_i32(a,uint32(g)+24)
Fn15401(m,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(g))
if ab==0{goto D
}
E:if z!=0{g=z
goto C
}
goto q
D:Fn15359(m,g)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto E
r: *_i32(a,uint32(b)+12)=e
goto s
}
func Fn1917(m*base.Module,l0 int32,l1 int32){a:=m.M
var X,b,Y,x,d,i,y,j,Z,k,aa,ab,z,ac,A,B int32
var C,D,ad,E,ae,l,af,n,ag,ah,F,o,ai,p,e,q int32
var G,r,aj,s,ak,al,H,am,I,J,K,an,c,ao,f,t int32
var L,u,ap,v,aq,ar,N,as,O,P,Q,R,at,au,av,S int32
var aw int32
var w,g,T,U,h,V,W int64
_,_,_=aa,ak,aq
X=m.G0
b=X-32
m.G0=b
Y=int32(*_u8(a,uint32(l1)+8))
switch Y-4{case 0:goto c
default:case 2:goto d
}
c=Fn13655(m,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
f= *_i32(a,uint32(c)+16)
t= *_i32(a,uint32(l0))
if t!=0{goto e
}
v=f
f:aq=Fn13743(m,l0,v,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
N= *_i32(a,uint32(l0))
as= *_i32(a,uint32(N)+16)
O=v
P=N
Q=as
g:if f!=0{goto h
}
i:at= *_i32(a,uint32(l0))
*_i32(a,uint32(at)+16)=O
au=int32(*_u8(a,uint32(c)+4))
if au&64!=0{goto b
}
av= *_i32(a,uint32(c))
S=av-1
*_i32(a,uint32(c))=S
if S!=0{goto b
}
Fn11415(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b:m.G0=b+32
return
c:E=b+31
w= *_i64(a,uint32(l1))
if w<0{goto j
}
ah=0
*_u8(a,uint32(b)+31)=uint8(ah)
F=E
h=w
k:o=F-1
V=10
W=base.I64_div_u_s(h,V)
ai=base.I32_wrap_i64(h-W*V)|48
*_u8(a,uint32(o))=uint8(ai)
if 9<uint64(h){F=o
h=W
goto k
}
p=o
l:e=E-p
q= *_i32(a,uint32(l0))
if q!=0{goto m
}
s=e
n:ak=Fn13743(m,l0,s,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
H= *_i32(a,uint32(l0))
am= *_i32(a,uint32(H)+16)
I=s
J=H
K=am
o:if e!=0{goto p
}
q:an= *_i32(a,uint32(l0))
*_i32(a,uint32(an)+16)=I
goto b
d:x= *_i32(a,uint32(l1))
d= *_i32(a,uint32(x)+16)
i= *_i32(a,uint32(l0))
if i!=0{goto r
}
k=d
s:aa=Fn13743(m,l0,k,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
z= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(z)+16)
A=k
B=z
C=ac
t:if d!=0{goto u
}
v:ad= *_i32(a,uint32(l0))
*_i32(a,uint32(ad)+16)=A
goto b
r:y= *_i32(a,uint32(i)+16)
j=y+d
Z= *_i32(a,uint32(l0)+4)
if uint32(j)<uint32(Z){A=j
B=i
C=y
goto t
}
k=j
goto s
a:return
u:D=20
base.MemoryCopy(m,B+C+D,x+D,d)
goto v
j:ae=0
*_u8(a,uint32(b)+31)=uint8(ae)
l=b+30
g=0-w
w:T=10
U=base.I64_div_u_s(g,T)
af=base.I32_wrap_i64(g-U*T)|48
*_u8(a,uint32(l))=uint8(af)
n=l-1
if 9<uint64(g){l=n
g=U
goto w
}
ag=45
*_u8(a,uint32(n))=uint8(ag)
p=n
goto l
m:G= *_i32(a,uint32(q)+16)
r=G+e
aj= *_i32(a,uint32(l0)+4)
if uint32(r)<uint32(aj){I=r
J=q
K=G
goto o
}
s=r
goto n
p:base.MemoryCopy(m,J+K+20,p,e)
goto q
e:L= *_i32(a,uint32(t)+16)
u=L+f
ap= *_i32(a,uint32(l0)+4)
if uint32(u)<uint32(ap){O=u
P=t
Q=L
goto g
}
v=u
goto f
h:R=20
base.MemoryCopy(m,P+Q+R,c+R,f)
goto i
}
func Fn2241(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,d,F,G,H,e,I,k,r,J,K,L,N,O,s,P int32
var l,g,b,Q,t,R,S,T,U,V,n,W,X,o,Y,Z int32
var u,v,aa,w,ab,ac,ad,ae,x,af,ag,ah,p,ai,aj,q int32
var ak,al,am,j,h,i,an,y,ao,z,ap,A,B,aq,C,D int32
var ar,as,at,E,c,au int32
var av int64
_,_=ad,al
f=m.G0
d=f+ -64
m.G0=d
F= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d)+48)=f+ -4
G=Fn11538(m,F,8391991,f+-16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto c
}
e= *_i32(a,uint32(d)+60)
I=int32(*_u8(a,uint32(e)+8))
switch I-6{case 0:goto i
default:case 3:goto j
}
A=int32(*_u8(a,uint32(e)+8))
if A==10{goto k
}
C=e
D=A
l:switch D&255-2{case 0:goto m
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
default:E=8793884
}
B:c=E
b: *_i32(a,uint32(d))=c
Fn11510(m,1,8756275,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c:m.G0=d- -64
return
a:return
d:b=Fn2244(m,16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b==0{goto C
}
S=Fn2288(m,b,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto D
}
if l!=0{goto E
}
av= *_i64(a,uint32(g)+120)
ad=Fn11225(m,g,0,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
x=Fn2289(m,b,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if x==0{goto F
}
G:al=Fn11225(m,g,av,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
j=x
H:if j!=0{goto I
}
z=2
J: *_i32(a,uint32(l1)+8)=z
Fn2287(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto c
j:N= *(*int32)(unsafe.Add(a,_consts[26]))
O= *(*int32)(unsafe.Add(a,_consts[27]))
s=Fn13506(m,e,8783558,N,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if s==0{goto c
}
l=0
g=s
goto d
i:k= *_i32(a,uint32(e))
r= *_i32(a,uint32(k)+16)
if r==0{goto K
}
K=Fn37997(m,k+20)
a=m.M
if K==r{goto L
}
Fn11510(m,1,8582139,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
K:Fn11516(m,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
L:l=k
g=0
goto d
C:t=0
Fn10898(m,t,2,8907624,t)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
D:if b==0{goto M
}
U=int32(*_u8(a,uint32(b)+44))
if U&1==0{goto N
}
V= *_i32(a,uint32(b)+36)
n=V
e:if b==0{goto O
}
W=int32(*_u8(a,uint32(b)+44))
if W&1==0{goto P
}
X= *_i32(a,uint32(b)+16)
o=X
f: *_i32(a,uint32(d)+20)=o
*_i32(a,uint32(d)+16)=n
Fn10898(m,0,2,8609405,f+-48)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn2287(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
M:n=28
goto e
N:n=0
goto e
O:o=8761856
goto f
P:o=0
goto f
E:u= *(*int32)(unsafe.Add(a,_consts[28]))
if u==0{goto Q
}
w=u
R:ab=Fn2239(m,b,l,w)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
j=ab
goto H
Q:v=Fn11243(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[28]))=v
w=v
goto R
F:if b==0{goto S
}
ag=int32(*_u8(a,uint32(b)+44))
if ag&1==0{goto T
}
ah= *_i32(a,uint32(b)+36)
p=ah
g:if b==0{goto U
}
ai=int32(*_u8(a,uint32(b)+44))
if ai&1==0{goto V
}
aj= *_i32(a,uint32(b)+16)
q=aj
h: *_i32(a,uint32(d)+36)=q
*_i32(a,uint32(d)+32)=p
Fn10898(m,0,2,8609405,f+-32)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto G
S:p=28
goto g
T:p=0
goto g
U:q=8761856
goto h
V:q=0
goto h
I:h=Fn37997(m,j)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
y=i+20
if h!=0{goto W
}
X: *_i32(a,uint32(l1))=i
ao=0
*_u8(a,uint32(h+y))=uint8(ao)
z=262
goto J
W:base.MemoryCopy(m,y,j,h)
goto X
z:E=8787396
goto B
n:c=8879606
goto b
m:c=8905609
goto b
u:base.Wasm_trap_unreachable()
for{}
A:c=8524527
goto b
y:c=9023364
goto b
x:c=9017202
goto b
r:c=8423666
goto b
w:c=8952703
goto b
v:c=8952984
goto b
t:c=8987399
goto b
q:c=8850815
goto b
p:c=8524692
goto b
o:c=8482294
goto b
s:ar= *_i32(a,uint32(C))
as= *_i32(a,uint32(ar)+16)
at= *_i32(a,uint32(as)+4)
c=at+20
goto b
k:B= *_i32(a,uint32(e))
aq=int32(*_u8(a,uint32(B)+16))
C=B+8
D=aq
goto l
}
func Fn2765(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,H,c,I,o,J,h,K,L,p,q,N,i,j,O,P int32
var r,s,Q,b,k,R,t,S,T,u,v,w,x,U,V,W int32
var X,Y,y,Z,f,aa,ab,l,g,d,e,ac,z,ad,ae,af int32
var A,B,C,D,E,F,ag int32
var ah,G int64
n=0
H=m.G0
c=H-16
m.G0=c
I= *_i32(a,uint32(l0)+28)
if I!=3{goto e
}
h=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto f
}
p=1
q=Fn11520(m,h,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if q==0{A=h
B=p
goto c
}
i=q
g:j=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==6{goto h
}
r=2
s=Fn11520(m,j,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if s==0{A=j
B=r
goto c
}
b=s
i:k=l0+80
R=int32(*_u8(a,uint32(l0)+88))
if R==4{goto j
}
t=3
S=Fn11526(m,k,c+8,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto d
}
u=k
v=t
w=9
k:C=w
D=u
E=v
F=0
l:Fn11503(m,C,E,0,F,D)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:m.G0=c+16
return
c:C=9
D=A
E=B
F=4
goto l
d:x= *_i32(a,uint32(i)+16)
if 1025<=uint32(x){goto m
}
if x==0{goto n
}
W= *_i32(a,uint32(b)+16)
if 4097<=uint32(W){goto o
}
G= *_i64(a,uint32(c)+8)
if G==6{goto p
}
y=20
Z= *(*int32)(unsafe.Add(a,_consts[29]))
f=b+y
if f!=0{goto q
}
l=0
r: *(*int32)(unsafe.Add(a,_consts[29]))=Z
if l!=0{goto s
}
g=f
t:if f!=g{goto u
}
*_i32(a,uint32(l1))=b
ae=int32(*_u8(a,uint32(b)+4))
if ae&64!=0{goto v
}
af= *_i32(a,uint32(b))
*_i32(a,uint32(b))=af+1
*_i32(a,uint32(l1)+8)=262
goto b
e:o=3
Fn11502(m,o,o)
a=m.M
J=m.ExcPending
if J==0{u=n
v=n
w=1
goto k
}
a:return
f:L= *_i32(a,uint32(h))
i=L
goto g
h:P= *_i32(a,uint32(j))
b=P
goto i
j:ah= *_i64(a,uint32(k))
*_i64(a,uint32(c)+8)=ah
goto d
m:Fn11511(m,1,8841766,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
n:Fn11516(m,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
o:Fn11511(m,2,8841766,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
p:Fn11511(m,3,9262184,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
q:aa=Fn14224(m,i+y,f,0,0,base.I32_wrap_i64(G))
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
l=aa
goto r
s:g=l
goto t
u:d=Fn37997(m,g)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
z=e+20
if d!=0{goto w
}
x: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
ad=0
*_u8(a,uint32(d+z))=uint8(ad)
goto b
w:base.MemoryCopy(m,z,g,d)
goto x
v: *_i32(a,uint32(l1)+8)=6
goto b
}
func Fn2768(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,N,b,O,t,P,f,Q,R,u,v,S,g,h,T,U int32
var w,x,V,i,j,W,X,y,z,Y,k,l,A,Z,aa,ab int32
var B,ac,ad,ae,af,ag,ah,n,ai,o,aj,ak,p,C,q,c int32
var d,al,D,am,r,s,E,F,G,H,I,J,K,an int32
var ao,L int64
e=0
N=m.G0
b=N-16
m.G0=b
O= *_i32(a,uint32(l0)+28)
if O!=4{goto e
}
f=l0+48
Q=int32(*_u8(a,uint32(l0)+56))
if Q==6{goto f
}
u=1
v=Fn11520(m,f,u)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if v==0{r=f
s=u
goto c
}
g=v
g:h=l0- -64
T=int32(*_u8(a,uint32(l0)+72))
if T==6{goto h
}
w=2
x=Fn11520(m,h,w)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if x==0{r=h
s=w
goto c
}
i=x
i:j=l0+80
W=int32(*_u8(a,uint32(l0)+88))
if W==6{goto j
}
y=3
z=Fn11520(m,j,y)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if z==0{r=j
s=y
goto c
}
k=z
k:l=l0+96
A=4
Z=int32(*_u8(a,uint32(l0)+104))
if Z==A{goto l
}
aa=Fn11526(m,l,b+8,4)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto d
}
E=l
F=A
G=0
m:H=E
I=G
J=F
K=9
n:Fn11503(m,K,J,0,I,H)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b:m.G0=b+16
return
e:t=4
Fn11502(m,t,t)
a=m.M
P=m.ExcPending
if P==0{H=e
I=e
J=e
K=1
goto n
}
a:return
c:E=r
F=s
G=4
goto m
f:R= *_i32(a,uint32(f))
g=R
goto g
h:U= *_i32(a,uint32(h))
i=U
goto i
j:X= *_i32(a,uint32(j))
k=X
goto k
d:B= *_i32(a,uint32(g)+16)
if 1025<=uint32(B){goto o
}
if B==0{goto p
}
ae= *_i32(a,uint32(i)+16)
if 4097<=uint32(ae){goto q
}
ag= *_i32(a,uint32(k)+16)
if 4097<=uint32(ag){goto r
}
n=20
L= *_i64(a,uint32(b)+8)
ai= *(*int32)(unsafe.Add(a,_consts[29]))
o=i+n
if o!=0{goto s
}
p=0
t: *(*int32)(unsafe.Add(a,_consts[29]))=ai
if L==1{goto u
}
C=k+n
v:if p!=0{goto w
}
q=C
x:c=Fn37997(m,q)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
D=d+20
if c!=0{goto y
}
z: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
am=0
*_u8(a,uint32(c+D))=uint8(am)
goto b
l:ao= *_i64(a,uint32(l))
*_i64(a,uint32(b)+8)=ao
goto d
o:Fn11511(m,1,8841766,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
p:Fn11516(m,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
q:Fn11511(m,2,8841766,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
r:Fn11511(m,3,8841766,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
s:aj=Fn14224(m,g+n,o,1,L,5)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
p=aj
goto t
u:C=o
goto v
w:q=p
goto x
y:base.MemoryCopy(m,D,q,c)
goto z
}
func Fn2920(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,n,s,t,u,v,w,o,x,y,z,A,p,B,e,C int64
var D,E,F,G,H,I,b,f,g,h,i,j,k,l,c int64
var N,J,d,O,K,q,L int32
r=0
N=m.G0
J=16
d=N-J
m.G0=d
*_i64(a,uint32(d)+8)=r
*_i64(a,uint32(d))=r
O= *_i32(a,uint32(l1)+32)
n= *_i64(a,uint32(l1)+8)
s= *_i64(a,uint32(l1))
K=l1+J
t= *_i64(a,uint32(K)+8)
q=base.I32_wrap_i64(t)&15
if q!=0{L=q<<3
u= *_i64(a,uint32(K))
if 9<=uint32(q){v=int64(uint64(t)>>(uint(base.I64_extend_i32_u(128-L))%64))
w=(int64(uint64(v*5545529020109919103)>>31)|v*5659660229084708864)*-8663945395140668459^n
o=u
}else{w=n
o=int64(uint64(u)>>(uint(base.I64_extend_i32_u(64-L))%64))
}
x=w
y=(o*-8601547726154366976|int64(uint64(o*-8663945395140668459)>>33))*5545529020109919103^s
}else{x=n
y=s
}
z=base.I64_extend_i32_u(O)
A=x^z
p=y^z+A
B=p+A
e=33
C= -49064778989728563
D=(int64(uint64(B)>>(uint(e)%64))^B)*C
E= -4265267296055464877
F=(int64(uint64(D)>>(uint(e)%64))^D)*E
G=int64(uint64(F)>>(uint(e)%64))^F
H=(int64(uint64(p)>>(uint(e)%64))^p)*C
I=(int64(uint64(H)>>(uint(e)%64))^H)*E
b=G+(int64(uint64(I)>>(uint(e)%64))^I)
*_i64(a,uint32(d))=b
*_i64(a,uint32(d)+8)=G+b
f=56
g=65280
h=40
i=16711680
j=24
k=4278190080
l=8
*_i64(a,uint32(l0))=b<<(uint(f)%64)|b&g<<(uint(h)%64)|(b&i<<(uint(j)%64)|b&k<<(uint(l)%64))|(int64(uint64(b)>>(uint(l)%64))&k|int64(uint64(b)>>(uint(j)%64))&i|(int64(uint64(b)>>(uint(h)%64))&g|int64(uint64(b)>>(uint(f)%64))))
c= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l0)+8)=c<<(uint(f)%64)|c&g<<(uint(h)%64)|(c&i<<(uint(j)%64)|c&k<<(uint(l)%64))|(int64(uint64(c)>>(uint(l)%64))&k|int64(uint64(c)>>(uint(j)%64))&i|(int64(uint64(c)>>(uint(h)%64))&g|int64(uint64(c)>>(uint(f)%64))))
m.G0=d+16
return
}
func Fn3005(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var F,G,H,e,b,I,J,K,L,N,q,O,g,r,h,s int32
var P,t,u,v,Q,R,c,S,T,k,U,w,V,W,l,X int32
var x,Y,Z,aa,ab,y,ac,ad,ae,z,d,af,n,ag,ah,ai int32
var aj,A,ak,o,al,f,am,B,C,i,j,D,an,ao,p,ap int32
var aq,E,ar,as,at int32
_=Y
F=m.G0
G=m.G4
if F-G<65536{goto e
}
H=m.G0
e=H-1024
m.G0=e
b=Fn13252(m,27981064,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if b==0{goto f
}
if l5==0{g=0
goto c
}
K=Fn37997(m,l2)
a=m.M
if K!=l3{goto g
}
N= *(*int32)(unsafe.Add(a,_consts[28]))
q=Fn11241(m,l2,9137603,8,0,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if q!=0{g=q
goto c
}
*_i32(a,uint32(l0)+8)=2
b:m.G0=e+1024
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:Fn11511(m,1,8776583,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
c:r= *_i32(a,uint32(b)+40)
h= *_i32(a,uint32(b)+48)
if h!=0{goto h
}
Q=Fn11470(m,1,r)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=Q
i:S= *_i32(a,uint32(b)+4)
m.T0[S].(func(*base.Module,int32,int32))(m,c,l6)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if l5!=0{goto j
}
ad= *_i32(a,uint32(b)+8)
m.T0[ad].(func(*base.Module,int32,int32,int32))(m,c,l2,l3)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
k:z= *_i32(a,uint32(b)+32)
d=Fn11462(m,(z+28)&-8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i64(a,uint32(d))=94489280513
*_i32(a,uint32(d)+16)=z
*_i64(a,uint32(d)+8)=0
n=d+20
ag= *_i32(a,uint32(b)+12)
m.T0[ag].(func(*base.Module,int32,int32))(m,n,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+48)
if ai!=0{goto l
}
A=c
m:Fn11415(m,A)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
o= *_i32(a,uint32(b)+32)
if l4!=0{goto n
}
f=Fn11465(m,o,2,24)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i64(a,uint32(f))=94489280513
*_i32(a,uint32(f)+16)=o<<1
*_i64(a,uint32(f)+8)=0
B=f+20
C= *_i32(a,uint32(b)+32)
if C!=0{goto o
}
d:ar= *_i32(a,uint32(b)+32)
as=0
*_u8(a,uint32(B+ar<<1))=uint8(as)
Fn11415(m,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=f
goto b
g:Fn11511(m,2,8582139,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
h:s=Fn11470(m,1,h+r)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
t=1
u=h-s&(h-t)
v=s+u
*_u8(a,uint32(v-t))=uint8(u)
c=v
goto i
j:k=Fn11211(m,g,e,1024)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if 0<k{goto p
}
x=k
q:Y=Fn11207(m,g,3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if 0<=x{goto k
}
aa= *_i32(a,uint32(b)+48)
if aa!=0{goto r
}
y=c
s:Fn11415(m,y)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l0)+8)=2
goto b
p:w=k
t:V= *_i32(a,uint32(b)+8)
m.T0[V].(func(*base.Module,int32,int32,int32))(m,c,e,w)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
l=Fn11211(m,g,e,1024)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<l{w=l
goto t
}
x=l
goto q
r:ab=int32(*_u8(a,uint32(c-1)))
y=c-ab
goto s
l:aj=int32(*_u8(a,uint32(c-1)))
A=c-aj
goto m
n: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=d
al=0
*_u8(a,uint32(n+o))=uint8(al)
goto b
o:i=B
j=n
D=C
u:an=int32(*_u8(a,uint32(j)))
ao=int32(*_u8(a,uint32(int32(uint32(an)>>4))+uint32(_consts[30])))
*_u8(a,uint32(i))=uint8(ao)
p=1
ap=int32(*_u8(a,uint32(j)))
aq=int32(*_u8(a,uint32(ap&15)+uint32(_consts[30])))
*_u8(a,uint32(i+p))=uint8(aq)
E=D-p
if E!=0{i=i+2
j=j+p
D=E
goto u
}
goto d
goto d
}
func Fn3166(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var L,b,N,c,s,f,O,P,n,Q,R,S,t,T,U,V int32
var W,X,Y,Z,g,d,aa,u,ab,o,p,v,w,x,h,y int32
var i,z,ac,ad,ae,A,j,e,af,B,ag,q,r,C,D,E int32
var k,F,l,G,ah,H,I,ai,aj,J,ak,al,am,an int32
var ao,ap,aq,ar,K float64
var as,at int64
_,_=T,ad
L=m.G0
b=L-32
m.G0=b
*_i64(a,uint32(b)+24)=9221120237041090560
if l1!=0{goto f
}
g:c=l0
h:s=int32(*_u8(a,uint32(c)+8))
if s!=10{goto i
}
am= *_i32(a,uint32(c))
c=am+8
goto h
e:m.G0=b+32
return K
f:N= *_i32(a,uint32(l1)+4)
if 0<N{K=math.Float64frombits(uint64(0x7ff8000000000000))
goto e
}
goto g
a:ar= *_f64(a,uint32(b)+24)
K=ar
goto e
j:Fn3102(m,l1,1,8897005)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
goto a
i:switch s-4{case 0:goto k
case 1:goto l
case 2:goto m
default:case 4:goto n
}
goto j
n:Z= *_i32(a,uint32(c))
g= *_i32(a,uint32(Z)+16)
d= *(*int32)(unsafe.Add(a,_consts[31]))
if g!=d{goto o
}
p:ac= *_i32(a,uint32(c))
ad=Fn3165(m,ac,b+24,0,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto a
l:ap= *_f64(a,uint32(c))
*_f64(a,uint32(b)+24)=base.F64_mul(ap,float64(1000))
goto a
k:at= *_i64(a,uint32(c))
*_f64(a,uint32(b)+24)=base.F64_mul(base.F64_convert_i64_s(at),float64(1000))
goto a
m:f= *_i32(a,uint32(c))
O=int32(*_i8(a,uint32(f)+20))
if O<=57{goto q
}
t=f
r: *_i32(a,uint32(b))=t+20
T=Fn13850(m,b+12,0,8897103,b)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
V= *_i32(a,uint32(b)+12)
Fn3102(m,l1,1,V)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(b)+12)
Fn11415(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto a
q:P= *_i32(a,uint32(f)+16)
n=0
Q=Fn13637(m,f+20,P,b+16,b+24,n,n,n)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
switch Q-4{case 0:goto s
case 1:goto t
default:}
S= *_i32(a,uint32(c))
t=S
goto r
s:as= *_i64(a,uint32(b)+16)
*_f64(a,uint32(b)+24)=base.F64_mul(base.F64_convert_i64_s(as),float64(1000))
goto a
t:ao= *_f64(a,uint32(b)+24)
*_f64(a,uint32(b)+24)=base.F64_mul(ao,float64(1000))
goto a
b:return float64(0)
u:A= *_i32(a,uint32(c))
j= *_i32(a,uint32(A)+16)
e= *(*int32)(unsafe.Add(a,_consts[32]))
if j!=e{goto v
}
H=A
w:I= *_i32(a,uint32(H-8))
if I==0{goto x
}
*_i32(a,uint32(b)+16)=0
aq=Fn31681(m,I,b+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
*_f64(a,uint32(b)+24)=aq
J= *_i32(a,uint32(b)+16)
if J<=0{goto a
}
Fn3102(m,l1,J,9059240)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto a
o:aa=int32(*_u8(a,uint32(d)+16))
if aa&1!=0{goto y
}
x=g
z:h= *_i32(a,uint32(x)+8)
y=base.B2i32(h==d)
if h==d{i=y
goto c
}
if h!=0{x=h
goto z
}
i=y
c:z=i
A:if z==0{goto u
}
goto p
y:u= *_i32(a,uint32(g)+312)
if u==0{goto B
}
ab= *_i32(a,uint32(g)+328)
o=ab
p=u-1
C:v= *_i32(a,uint32(o))
w=base.B2i32(v==d)
if v==d{i=w
goto c
}
if p!=0{o=o+4
p=p-1
goto C
}
i=w
goto c
B:z=0
goto A
D:Fn3102(m,l1,1,9532789)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
goto a
v:af=int32(*_u8(a,uint32(e)+16))
if af&1!=0{goto E
}
E=j
F:k= *_i32(a,uint32(E)+8)
F=base.B2i32(k==e)
if k==e{l=F
goto d
}
if k!=0{E=k
goto F
}
l=F
d:G=l
G:if G==0{goto D
}
ah= *_i32(a,uint32(c))
H=ah
goto w
E:B= *_i32(a,uint32(j)+312)
if B==0{goto H
}
ag= *_i32(a,uint32(j)+328)
q=ag
r=B-1
I:C= *_i32(a,uint32(q))
D=base.B2i32(C==e)
if C==e{l=D
goto d
}
if r!=0{q=q+4
r=r-1
goto I
}
l=D
goto d
H:G=0
goto G
x:Fn3102(m,l1,1,9036454)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
goto a
goto a
}
func Fn3203(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var y,b,h,z,d,e,A,l,B,C,n,o,f,D,p,E int32
var F,q,r,i,c,G,s,t,u,H,g,I,J,j,K,L int32
var k,N,O,v,P,Q,R,S,T,w,U,V,W,X,Y int32
var Z,aa,x int64
y=m.G0
b=y-80
m.G0=b
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=base.I64_extend_i32_u(l4)
h= *_i32(a,uint32(l1)+8)
if h!=0{goto e
}
C= *(*int32)(unsafe.Add(a,_consts[2]))
n=C
o=6
f: *_i32(a,uint32(b)+24)=o
*_i32(a,uint32(b)+16)=n
if l2!=0{goto g
}
F= *(*int32)(unsafe.Add(a,_consts[2]))
q=F
r=6
h: *_i32(a,uint32(b)+40)=r
*_i32(a,uint32(b)+32)=q
i= *_i32(a,uint32(l5))
*_i64(a,uint32(b)+48)=base.I64_extend_i32_s(i)
c=Fn11437(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
s=0
*_i32(a,uint32(c)+24)=s
t=4
*_i32(a,uint32(c)+16)=t
*_i32(a,uint32(c)+12)=i>>31
*_i32(a,uint32(c)+8)=i
*_i64(a,uint32(c))=111669149697
*_i32(a,uint32(b)+56)=778
*_i32(a,uint32(b)+48)=c
u= *_i32(a,uint32(l0)+8)
H=int32(*_u8(a,uint32(u)+6))
if H&t==s{k=u
goto b
}
g=Fn11446(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,g,J,int32(156))
j= *_i32(a,uint32(g)+8)
K=int32(*_u8(a,uint32(j)+4))
if K&64!=0{k=g
goto b
}
L= *_i32(a,uint32(j))
*_i32(a,uint32(j))=L+1
k=g
b:N= *_i32(a,uint32(l0)+20)
O= *_i32(a,uint32(l0)+16)
v=0
Fn12023(m,k,N,O,b- -64,4,b,v,v)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*_u8(a,uint32(b)+72))
if Q!=0{goto i
}
j:T=int32(*_u8(a,uint32(b)+56))
switch T-4{case 0:goto k
default:case 6:goto l
}
c:Fn13803(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn13803(m,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn13803(m,b+32)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn13803(m,b+48)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
m.G0=b+80
return
e:z= *_i32(a,uint32(l1)+12)
d=z-h
e=Fn11462(m,(d+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
l=e+20
if d!=0{goto m
}
n:B=0
*_u8(a,uint32(d+l))=uint8(B)
n=e
o=262
goto f
a:return
m:base.MemoryCopy(m,l,h,d)
goto n
g:f=Fn11462(m,(l3+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(f)+16)=l3
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
p=f+20
if l3!=0{goto o
}
p:E=0
*_u8(a,uint32(l3+p))=uint8(E)
q=f
r=262
goto h
o:base.MemoryCopy(m,p,l2,l3)
goto p
i:Fn3205(m,b- -64,l1,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn13803(m,b- -64)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto j
d: *_u32(a,uint32(l5))=uint32(x)
goto c
l:w= *_i32(a,uint32(b)+48)
U=int32(*_u8(a,uint32(w)+16))
if U!=4{goto c
}
aa= *_i64(a,uint32(w)+8)
x=aa
goto d
k:Z= *_i64(a,uint32(b)+48)
x=Z
goto d
}
func Fn3540(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,t,b,u,e,v,w,x,l,y,n,z,o,A,B,C int32
var D,E,p,F,q,G,H,I,h,i,r,J,s,K,L,N int32
var O,P,Q,R,S,j,k,f,T,U,V,W,X,d,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,c int32
_,_,_,_=K,N,Y,aa
g=0
t=m.G0
b=t-96
m.G0=b
Fn3096(m,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=l0-16
Fn3096(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l1!=0{goto f
}
if uint64(l2-2147483648)<=18446744069414584319{goto g
}
p=l0-4
F= *_i32(a,uint32(l0-8))
q=base.I32_wrap_i64(l2)
G= *_i32(a,uint32(p))
H=Fn35653(m,F,q,G,l0-12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(p))=H
h=g
i=q
h:r=l0-12
J= *_i32(a,uint32(r))
*(*int32)(unsafe.Add(a,_consts[33]))=J
s= *_i32(a,uint32(r))
if 0<s{goto i
}
if l4!=0{goto d
}
if s&-2!= -128{goto d
}
j=0
*_i32(a,uint32(b)+88)=j
k= *_i32(a,uint32(l0-8))
f=b+88
if f==j{goto j
}
T= *_i32(a,uint32(f))
if T<=0{goto k
}
l:d=0
c:if l1==0{goto m
}
*_i32(a,uint32(b)+52)=d
*_i32(a,uint32(b)+48)=h
aa=Fn13850(m,b+92,0,8614636,b+48)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
e:ac= *_i32(a,uint32(b)+92)
Fn3104(m,e,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(b)+92)
Fn11415(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l3)+8)=1
c=l3
b:m.G0=b+96
return c
a:return 0
f:w= *_i32(a,uint32(l1)+16)
if w==0{goto n
}
n=l0-4
z= *_i32(a,uint32(l0-8))
o=l1+20
A= *_i32(a,uint32(n))
B=Fn35666(m,z,o,A,l0-12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(n))=B
h=o
i=g
goto h
n:if l5!=0{goto o
}
l=0
Fn13880(m,8395148,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=l
goto b
o:Fn11516(m,l5)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
goto b
g:if l5!=0{goto p
}
*_i64(a,uint32(b))=9223372034707292160
Fn13880(m,9101364,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=0
goto b
p: *_i64(a,uint32(b)+16)=9223372034707292160
Fn11511(m,l5,9101332,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=0
goto b
i:if l1==0{goto q
}
*_i32(a,uint32(b)+80)=h
N=Fn13850(m,b+92,0,9564490,b+80)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
r:P= *_i32(a,uint32(b)+92)
Fn3104(m,e,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+92)
Fn11415(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l3)+8)=1
c=l3
goto b
q: *_i32(a,uint32(b)+64)=i
K=Fn13850(m,b+92,0,9096808,b- -64)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto r
d:Fn3558(m,l3,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=l3
goto b
j:d=0
goto c
k:if k==0{goto s
}
switch j{case 0:goto t
case 1:goto u
default:}
*_i32(a,uint32(f))=1
goto l
s: *_i32(a,uint32(f))=1
d=0
goto c
u:W= *_i32(a,uint32(k)+12)
X= *_i32(a,uint32(W))
d=X
goto c
t:U= *_i32(a,uint32(k)+4)
V= *_i32(a,uint32(U))
d=V
goto c
m: *_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=i
Y=Fn13850(m,b+92,0,8614590,b+32)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto e
goto e
}
func Fn3629(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,I,b,J,o,K,p,L,g,q,r,s,N,O,t,u int32
var v,w,P,x,Q,k,R,S,c,T,y,U,V,W,h,X int32
var z,i,A,B,Y,d,Z,aa,C,ab,D,E,F,ac,l,ad int32
var e,ae,f,af,G,ag int32
var H,ah,n int64
j=0
I=m.G0
b=I-32
m.G0=b
Fn3096(m,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i64(a,uint32(b)+16)= -1
o=1
K= *_i32(a,uint32(l0)+28)
if K!=o{goto f
}
g=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q==6{goto g
}
if q==4{goto h
}
s=1
N=Fn11533(m,g,b+24,b+16,s)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto i
}
t=g
u=s
v=9
w=28
j:Fn11503(m,v,u,0,w,t)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:m.G0=b+32
return
a:return
c:R=Fn3575(m,b+28,k,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R== -1{goto k
}
c= *_i32(a,uint32(b)+28)
if uint32(c)<=55295{goto l
}
if uint32(c)<=65535{goto m
}
if 1114111<uint32(c){h=3796
goto d
}
V=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[34])))
W=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+V<<1)+uint32(_consts[35])))
h=c&31+W<<2
d:X=int32(*_i16(a,uint32(h<<1)+uint32(_consts[35])))
z=X>>13
if z== -4{goto n
}
d=c+z
e:Z= *_i32(a,uint32(b)+24)
if Z!=0{goto o
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
goto b
i:ah= *_i64(a,uint32(b)+16)
Q= *_i32(a,uint32(b)+24)
k=Q
n=ah
goto c
g:x= *_i32(a,uint32(g))
*_i32(a,uint32(b)+24)=x
k=x
n= -1
goto c
f:p=1
Fn11502(m,p,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
t=j
u=j
v=o
w=0
goto j
h:r=0
*_i32(a,uint32(b)+24)=r
H= *_i64(a,uint32(g))
*_i64(a,uint32(b)+16)=H
k=r
n=H
goto c
k: *_i32(a,uint32(l1)+8)=1
goto b
l:T=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[35])))
h=c&31+T<<2
goto d
m:if uint32(c)<56320{goto p
}
y=0
q:U=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+y)+uint32(_consts[35])))
h=c&31+U<<2
goto d
p:y=640
goto q
n:i= -156
r:A= *_i32(a,uint32(i)+uint32(_consts[36]))
B=A&2097151
if B==c{goto s
}
if B<=c{goto t
}
u:d=c
goto e
s:Y= *_i32(a,uint32(int32(uint32(A)>>19)&8188)+uint32(_consts[37]))
d=Y&2097151
goto e
t:if i!=0{i=i+4
goto r
}
goto u
o:if uint32(d)<=127{goto v
}
if uint32(d)<=2047{goto w
}
if uint32(d)<=65535{goto x
}
ab=int32(uint32(d)>>12)&63|128
*_u8(a,uint32(b)+12)=uint8(ab)
D=b+13
E=int32(uint32(d)>>18)| -16
F=3
y:ac=int32(uint32(d)>>6)&63|128
*_u8(a,uint32(D))=uint8(ac)
*_u8(a,uint32(b)+11)=uint8(E)
l=F
z:ad=d&63|128
*_u8(a,uint32(b+11+l))=uint8(ad)
e=l+1
A:ae=0
*_u8(a,uint32(e+(b+11)))=uint8(ae)
f=Fn11462(m,(e+28)&56)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
G=f+20
if e!=0{goto B
}
C: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
ag=0
*_u8(a,uint32(e+G))=uint8(ag)
goto b
v: *_u8(a,uint32(b)+11)=uint8(d)
e=1
goto A
w:aa=int32(uint32(d)>>6)|192
*_u8(a,uint32(b)+11)=uint8(aa)
l=1
goto z
x:C=12
D=b+C
E=int32(uint32(d)>>(uint(C)%32))| -32
F=2
goto y
B:base.MemoryCopy(m,G,b+11,e)
goto C
}
func Fn3630(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,O,b,P,s,Q,t,R,k,u,v,w,S,T,x,y int32
var z,A,U,B,V,n,W,X,c,Y,C,Z,aa,ab,g,h int32
var i,D,f,E,ac,ad,ae,af,F,ag,ah,o,G,p,d,ai int32
var aj,H,ak,I,J,K,al,q,am,e,an,j,ao,L,ap int32
var N,aq,r int64
l=0
O=m.G0
b=O-32
m.G0=b
Fn3096(m,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i64(a,uint32(b)+16)= -1
s=1
Q= *_i32(a,uint32(l0)+28)
if Q!=s{goto h
}
k=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==6{goto i
}
if u==4{goto j
}
w=1
S=Fn11533(m,k,b+24,b+16,w)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto k
}
x=k
y=w
z=9
A=28
l:Fn11503(m,z,y,0,A,x)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c:m.G0=b+32
return
a:return
d:W=Fn3575(m,b+28,n,r)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W== -1{goto m
}
c= *_i32(a,uint32(b)+28)
if uint32(c)<=55295{goto n
}
if uint32(c)<=65535{goto o
}
if 1114111<uint32(c){g=3596
goto b
}
if 919551<uint32(c){g=13540
goto b
}
aa=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[38])))
ab=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+aa<<1)+uint32(_consts[39])))
g=c&31+ab<<2
b:h=int32(*_u16(a,uint32(g<<1)+uint32(_consts[39])))
if h&8==0{goto p
}
i=int32(uint32(h)>>3)&8190
D=i+26021906
f=int32(*_u16(a,uint32(i)+uint32(_consts[40])))
if h&2==0{goto f
}
if f&16==0{goto f
}
E=int32(*_u8(a,uint32(f&15)+uint32(_consts[41])))
if f&256!=0{goto q
}
ac=int32(*_u16(a,uint32(D+E<<1)))
o=ac
r:if f&1024!=0{goto s
}
G=o
t:p=G+c
g:d=p
e:ai= *_i32(a,uint32(b)+24)
if ai!=0{goto u
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
goto c
k:aq= *_i64(a,uint32(b)+16)
V= *_i32(a,uint32(b)+24)
n=V
r=aq
goto d
i:B= *_i32(a,uint32(k))
*_i32(a,uint32(b)+24)=B
n=B
r= -1
goto d
h:t=1
Fn11502(m,t,t)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
x=l
y=l
z=s
A=0
goto l
j:v=0
*_i32(a,uint32(b)+24)=v
N= *_i64(a,uint32(k))
*_i64(a,uint32(b)+16)=N
n=v
r=N
goto d
m: *_i32(a,uint32(l1)+8)=1
goto c
n:Y=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[39])))
g=c&31+Y<<2
goto b
o:if uint32(c)<56320{goto v
}
C=0
w:Z=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+C)+uint32(_consts[39])))
g=c&31+Z<<2
goto b
v:C=640
goto w
p:if h&2==0{p=c
goto g
}
d=c+base.I32_extend16_s(h)>>7
goto e
q:F=D+E<<2
ag=int32(*_u16(a,uint32(F)))
ah=int32(*_u16(a,uint32(F)+2))
o=ag<<16|ah
goto r
f:if f&1==0{p=c
goto g
}
if f&256!=0{ae=int32(*_u16(a,uint32(i)+uint32(_consts[42])))
af=int32(*_u16(a,uint32(i)+uint32(_consts[43])))
d=ae<<16|af
goto e
}
ad=int32(*_u16(a,uint32(i)+uint32(_consts[42])))
d=ad
goto e
s:G=0-o
goto t
u:if uint32(d)<=127{goto x
}
if uint32(d)<=2047{goto y
}
if uint32(d)<=65535{goto z
}
ak=int32(uint32(d)>>12)&63|128
*_u8(a,uint32(b)+12)=uint8(ak)
I=b+13
J=int32(uint32(d)>>18)| -16
K=3
A:al=int32(uint32(d)>>6)&63|128
*_u8(a,uint32(I))=uint8(al)
*_u8(a,uint32(b)+11)=uint8(J)
q=K
B:am=d&63|128
*_u8(a,uint32(b+11+q))=uint8(am)
e=q+1
C:an=0
*_u8(a,uint32(e+(b+11)))=uint8(an)
j=Fn11462(m,(e+28)&56)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(j)+16)=e
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
L=j+20
if e!=0{goto D
}
E: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=j
ap=0
*_u8(a,uint32(e+L))=uint8(ap)
goto c
x: *_u8(a,uint32(b)+11)=uint8(d)
e=1
goto C
y:aj=int32(uint32(d)>>6)|192
*_u8(a,uint32(b)+11)=uint8(aj)
q=1
goto B
z:H=12
I=b+H
J=int32(uint32(d)>>(uint(H)%32))| -32
K=2
goto A
D:base.MemoryCopy(m,L,b+11,e)
goto E
}
func Fn3633(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,J,b,K,o,L,p,N,g,q,r,s,O,P,t,u int32
var v,w,Q,x,R,k,S,T,c,U,y,V,W,X,h,z int32
var A,i,B,C,Y,d,Z,aa,D,ab,E,F,G,ac,l,ad int32
var e,ae,f,af,H,ag int32
var I,ah,n int64
j=0
J=m.G0
b=J-32
m.G0=b
Fn3096(m,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i64(a,uint32(b)+16)= -1
o=1
L= *_i32(a,uint32(l0)+28)
if L!=o{goto g
}
g=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q==6{goto h
}
if q==4{goto i
}
s=1
O=Fn11533(m,g,b+24,b+16,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto j
}
t=g
u=s
v=9
w=28
k:Fn11503(m,v,u,0,w,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=b+32
return
a:return
c:S=Fn3575(m,b+28,k,n)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto l
}
c= *_i32(a,uint32(b)+28)
if uint32(c)<=55295{goto m
}
if uint32(c)<=65535{goto n
}
if 1114111<uint32(c){h=3796
goto d
}
W=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[34])))
X=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+W<<1)+uint32(_consts[35])))
h=c&31+X<<2
d:z=int32(*_u16(a,uint32(h<<1)+uint32(_consts[35])))
if z&768==0{goto e
}
A=base.I32_extend16_s(z)>>13
if A!= -4{goto o
}
i= -156
p:B= *_i32(a,uint32(i)+uint32(_consts[36]))
C=B&2097151
if C==c{goto q
}
if c<C{goto e
}
if i!=0{i=i+4
goto p
}
e:d=c
f:Z= *_i32(a,uint32(b)+24)
if Z!=0{goto r
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
goto b
j:ah= *_i64(a,uint32(b)+16)
R= *_i32(a,uint32(b)+24)
k=R
n=ah
goto c
h:x= *_i32(a,uint32(g))
*_i32(a,uint32(b)+24)=x
k=x
n= -1
goto c
g:p=1
Fn11502(m,p,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
t=j
u=j
v=o
w=0
goto k
i:r=0
*_i32(a,uint32(b)+24)=r
I= *_i64(a,uint32(g))
*_i64(a,uint32(b)+16)=I
k=r
n=I
goto c
l: *_i32(a,uint32(l1)+8)=1
goto b
o:d=c+A
goto f
m:U=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[35])))
h=c&31+U<<2
goto d
n:if uint32(c)<56320{goto s
}
y=0
t:V=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+y)+uint32(_consts[35])))
h=c&31+V<<2
goto d
s:y=640
goto t
q:Y= *_i32(a,uint32(int32(uint32(B)>>19)&8188)+uint32(_consts[37]))
d=Y&2097151
goto f
r:if uint32(d)<=127{goto u
}
if uint32(d)<=2047{goto v
}
if uint32(d)<=65535{goto w
}
ab=int32(uint32(d)>>12)&63|128
*_u8(a,uint32(b)+12)=uint8(ab)
E=b+13
F=int32(uint32(d)>>18)| -16
G=3
x:ac=int32(uint32(d)>>6)&63|128
*_u8(a,uint32(E))=uint8(ac)
*_u8(a,uint32(b)+11)=uint8(F)
l=G
y:ad=d&63|128
*_u8(a,uint32(b+11+l))=uint8(ad)
e=l+1
z:ae=0
*_u8(a,uint32(e+(b+11)))=uint8(ae)
f=Fn11462(m,(e+28)&56)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
H=f+20
if e!=0{goto A
}
B: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
ag=0
*_u8(a,uint32(e+H))=uint8(ag)
goto b
u: *_u8(a,uint32(b)+11)=uint8(d)
e=1
goto z
v:aa=int32(uint32(d)>>6)|192
*_u8(a,uint32(b)+11)=uint8(aa)
l=1
goto y
w:D=12
E=b+D
F=int32(uint32(d)>>(uint(D)%32))| -32
G=2
goto x
A:base.MemoryCopy(m,H,b+11,e)
goto B
}
func Fn3754(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,i,u,v,w,x,b,j,d,e,y,z,A,B,C,D int32
var E,F,G,f,k,l,c,n,H,I,J,g,o,K,L,N int32
var O,P,h,p,q,r,s,Q,R int32
var S,T,U,V,W,X int64
t= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=t-1
i= *_i32(a,uint32(l1)+12)
if i!=0{goto f
}
b= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(l1))
d= *_i32(a,uint32(l1)+8)
if d==0{goto g
}
if b!=0{goto h
}
o= *_i32(a,uint32(l1)+16)
if o==0{goto i
}
*_i32(a,uint32(d)+16)=o
V= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l1)+8)=V
W= *_i64(a,uint32(d))
*_i64(a,uint32(l1))=W
X= *_i64(a,uint32(d)+16)
*_i64(a,uint32(l1)+16)=X
O= *_i32(a,uint32(l0))
Fn3762(m,O,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
h=l1
j:p= *_i32(a,uint32(h)+4)
if p!=0{goto k
}
l:q= *_i32(a,uint32(h)+8)
if q==0{goto b
}
*_i32(a,uint32(q)+16)=h
return j
f:u= *_i32(a,uint32(i)+12)
*_i32(a,uint32(l1)+12)=u
v= *_i32(a,uint32(i))
w= *_i32(a,uint32(l0))
Fn3762(m,w,i)
a=m.M
x=m.ExcPending
if x==0{return v
}
a:return 0
b:return j
g:e= *_i32(a,uint32(l1)+16)
if b==0{goto m
}
if e==0{goto n
}
*_i32(a,uint32(b)+16)=e
S= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1)+8)=S
T= *_i64(a,uint32(b))
*_i64(a,uint32(l1))=T
U= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1)+16)=U
F= *_i32(a,uint32(l0))
Fn3762(m,F,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=l1
o:k= *_i32(a,uint32(f)+4)
if k!=0{goto p
}
q:l= *_i32(a,uint32(f)+8)
if l==0{goto b
}
*_i32(a,uint32(l)+16)=f
return j
m:if e!=0{goto r
}
*_i32(a,uint32(l2))=0
d:A= *_i32(a,uint32(l0))
Fn3762(m,A,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return j
r:y= *_i32(a,uint32(e)+8)
if l1==y{goto s
}
t:z= *_i32(a,uint32(e)+4)
if z!=l1{goto d
}
*_i32(a,uint32(e)+4)=0
goto d
s: *_i32(a,uint32(e)+8)=0
goto t
n: *_i32(a,uint32(b)+16)=0
*_i32(a,uint32(l2))=b
C= *_i32(a,uint32(l0))
Fn3762(m,C,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l2))
f=E
goto o
p: *_i32(a,uint32(k)+16)=f
goto q
c:Q= *_i32(a,uint32(l0))
Fn3762(m,Q,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
e: *_i32(a,uint32(g)+16)=s
goto c
u:r= *_i32(a,uint32(c)+16)
*_i32(a,uint32(r)+8)=g
if g==0{goto c
}
s=r
goto e
h:c=b
v:n= *_i32(a,uint32(c)+8)
if n!=0{c=n
goto v
}
H= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l1)+20)=H
I= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l1)+12)=I
J= *_i32(a,uint32(c))
*_i32(a,uint32(l1))=J
g= *_i32(a,uint32(c)+4)
if c!=b{goto u
}
*_i32(a,uint32(l1)+4)=g
if g!=0{s=l1
goto e
}
goto c
i: *_i32(a,uint32(d)+16)=0
*_i32(a,uint32(l2))=d
K= *_i32(a,uint32(l0))
Fn3762(m,K,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l2))
h=N
goto j
k: *_i32(a,uint32(p)+16)=h
goto l
}
func Fn4880(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,O,P,b,n,v,w,Q,R,x,S,T,U,o,y,V int32
var z,W,X,Y,Z,g,A,aa,B,C,d,ab,ac,c,D,ad int32
var ae,af,ag,h,ah,e,ai,f,aj,E,ak,al,am,an,i,p int32
var ao,F,q,G,j,k,H,ap,aq,I,r,J,s,t,ar,as int32
var at,K,au,av int32
var l,L,aw,ax,u,ay int64
_,_,_=ae,as,aw
N=m.G0
O=m.G4
if N-O<65536{goto i
}
P=m.G0
b=P-24672
m.G0=b
n=0
*_i32(a,uint32(b)+uint32(_consts[44]))=n
l=0
*_i64(a,uint32(b)+uint32(_consts[45]))=l
*_i64(a,uint32(b)+32)=l
*_i32(a,uint32(b)+24)=n
*_i32(a,uint32(b)+12)=n
v=b+8232
*_i64(a,uint32(b)+uint32(_consts[46]))=l
*_i64(a,uint32(b)+uint32(_consts[47]))=l
w=0
*_i32(a,uint32(b)+uint32(_consts[48]))=w
*_i32(a,uint32(b)+uint32(_consts[49]))=w
*_i32(a,uint32(b)+20)=l0+l1
*_i32(a,uint32(b)+16)=b+24656
Q=Fn4884(m,b+16,l0,l1,b+12)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
x= *_i32(a,uint32(b)+16)
S=int32(*_u8(a,uint32(x)+8))
if S==10{goto j
}
k:if Q==1{goto l
}
Fn4899(m,v,1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
m:m.G0=b+24672
return 0
i:base.Wasm_trap_unreachable()
for{}
a:return 0
j:T= *_i32(a,uint32(x))
*_i32(a,uint32(b)+16)=T+8
goto k
l:Fn4899(m,v,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
o= *_i32(a,uint32(b)+16)
y=int32(*_u8(a,uint32(o)+8))
if 1<uint32((y-7)&255){goto d
}
if y&255==7{goto n
}
z= *_i32(a,uint32(o))
W= *_i32(a,uint32(z)+20)
X= *_i32(a,uint32(W)+56)
Y=m.T0[X].(func(*base.Module,int32)int32)(m,z)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
g=Y
o:A= *_i32(a,uint32(g)+20)
if A==0{goto d
}
aa= *_i32(a,uint32(g)+16)
B=0
C=A
d=aa
p:ab=int32(*_u8(a,uint32(g)+8))
if ab&4!=0{goto q
}
ac= *_i32(a,uint32(d)+24)
c=ac
D=d+32
r:ad=int32(*_u8(a,uint32(d)+8))
if ad==0{goto e
}
if c==0{goto e
}
ae=Fn7352(m,c,d)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=m.G0
h=ag-16
m.G0=h
ah=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
if ah!=10{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[51]))
ai=int32(*_u8(a,uint32(e)+16))
if ai!=7{goto b
}
f= *_i32(a,uint32(e)+8)
aj= *_i32(a,uint32(f))
if uint32(aj)<2{goto s
}
E=Fn13279(m,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(e)+16)=775
*_i32(a,uint32(e)+8)=E
al=int32(*_u8(a,uint32(f)+4))
if al&64!=0{i=E
goto f
}
am= *_i32(a,uint32(f))
*_i32(a,uint32(f))=am-1
an= *_i32(a,uint32(e)+8)
i=an
f:L= *_i64(a,uint32(c)+8)
if L==0{goto t
}
u=L
u:p= *_i32(a,uint32(i)+16)
ao= *_i32(a,uint32(i)+12)
F= *_i32(a,uint32(p+(ao|base.I32_wrap_i64(u))<<2))
if F== -1{goto v
}
q=F+p
G= *_i32(a,uint32(q)+24)
if G==c{s=q
goto g
}
j=q
k=G
w:ay= *_i64(a,uint32(j)+16)
if ay!=u{goto c
}
if k==0{goto c
}
H= *_i32(a,uint32(k)+16)
ap= *_i32(a,uint32(c)+16)
if H!=ap{goto c
}
aq=Fn37983(m,k+20,c+20,H)
a=m.M
if aq==0{s=j
goto g
}
c:I= *_i32(a,uint32(j)+12)
if I== -1{goto x
}
r=I+p
J= *_i32(a,uint32(r)+24)
if J!=c{j=r
k=J
goto w
}
s=r
g:t=s
h:if t!=0{goto b
}
*_i32(a,uint32(h)+8)=1
ar= *_i32(a,uint32(e)+8)
as=Fn13286(m,ar,c,h)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:m.G0=h+16
*_i32(a,uint32(d)+8)=0
e:K=C-1
if K!=0{B=c
C=K
d=D
goto p
}
d:Fn13803(m,b+24656)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto m
n:V= *_i32(a,uint32(o))
g=V
goto o
q:c=B
D=d+16
goto r
s:i=f
goto f
t:aw=Fn13772(m,c)
a=m.M
ax= *_i64(a,uint32(c)+8)
u=ax
goto u
v:t=0
goto h
x:t=0
goto h
}
func Fn4986(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,b,g,v,w,x,h,y,z,A,d,e,B,C int32
var D,E,F,G,H,c,f,I,J,K,L,i,N,O,P,Q int32
var R,j,k,S,T,U,V,W,X,Y,Z,l,aa,ab,ac,ad int32
var ae,n,af,ag,ah,ai,aj,o,ak,al,am,an,ao,p,ap,aq int32
var ar,as,at,au,q,av,aw,ax,ay,az,aA,aB,r,aC,aD,aE int32
var aF,aG int32
_=P
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
b=u-80
m.G0=b
g=0
*_i32(a,uint32(b)+72)=g
v= *_i32(a,uint32(l0)+28)
w=int32(*_u8(a,uint32(l0)+24))
x= *(*int32)(unsafe.Add(a,_consts[52]))
*_i32(a,uint32(b)+52)=x
*_i32(a,uint32(b)+48)=b+76
*_i32(a,uint32(b)+56)=b+72
*_i32(a,uint32(b)+60)=b+68
if w==8{goto f
}
h=g
g:y=Fn11539(m,v,h,8603560,b+48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
A= *_i32(a,uint32(b)+76)
d= *_i32(a,uint32(A))
e= *_i32(a,uint32(d-8))
if e==0{goto h
}
E= *_i32(a,uint32(e)+8)
if uint32(E)<=1{goto i
}
c= *_i32(a,uint32(e))
f= *_i32(a,uint32(c))
if f==0{goto j
}
L= *_i32(a,uint32(c)+8)
if L!=0{goto k
}
j=f
l:k= *_i32(a,uint32(j))
S= *_i32(a,uint32(b)+72)
T= *_i32(a,uint32(b)+68)
U= *_i32(a,uint32(k)+864)
V= *_i32(a,uint32(U)+12)
W=m.T0[V].(func(*base.Module,int32,int32,int32)int32)(m,k,S,T)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto m
}
au= *_i32(a,uint32(c))
q= *_i32(a,uint32(au))
av= *_i32(a,uint32(q)+864)
aw= *_i32(a,uint32(av)+132)
ax=m.T0[aw].(func(*base.Module,int32)int32)(m,q)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto c
}
az=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if az&4==0{goto c
}
aA= *_i32(a,uint32(b)+72)
aB= *_i32(a,uint32(c))
r= *_i32(a,uint32(aB))
aC= *_i32(a,uint32(r)+864)
aD= *_i32(a,uint32(aC)+136)
aE=m.T0[aD].(func(*base.Module,int32)int32)(m,r)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn5090(m,aA,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+80
return
e:base.Wasm_trap_unreachable()
for{}
f:h=l0+16
goto g
a:return
h:B= *_i32(a,uint32(d)+16)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(b))=C
Fn13876(m,0,9048228,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
i:F= *_i32(a,uint32(d)+16)
G= *_i32(a,uint32(F)+4)
*_i32(a,uint32(b)+16)=G
Fn13876(m,0,9022407,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
j:I= *_i32(a,uint32(d)+16)
J= *_i32(a,uint32(I)+4)
*_i32(a,uint32(b)+32)=J
Fn13876(m,0,9022407,b+32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
k:i= *_i32(a,uint32(f))
N= *_i32(a,uint32(i)+864)
O= *_i32(a,uint32(N)+140)
P=m.T0[O].(func(*base.Module,int32,int32)int32)(m,i,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(c)+8)=0
R= *_i32(a,uint32(c))
j=R
goto l
m:Y=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if Y&1==0{goto d
}
Z= *_i32(a,uint32(c))
l= *_i32(a,uint32(Z))
aa= *_i32(a,uint32(l)+864)
ab= *_i32(a,uint32(aa)+68)
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,l)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto d
}
ae= *_i32(a,uint32(c))
n= *_i32(a,uint32(ae))
af= *_i32(a,uint32(n)+864)
ag= *_i32(a,uint32(af)+76)
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,n)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(c))
o= *_i32(a,uint32(aj))
ak= *_i32(a,uint32(o)+864)
al= *_i32(a,uint32(ak)+68)
am=m.T0[al].(func(*base.Module,int32)int32)(m,o)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(c))
p= *_i32(a,uint32(ao))
ap= *_i32(a,uint32(p)+864)
aq= *_i32(a,uint32(ap)+72)
ar=m.T0[aq].(func(*base.Module,int32)int32)(m,p)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn5089(m,ah,am,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5002(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,b,s,t,c,h,d,f,i,u,j,v,w,x int32
var e,g,y,z,A,B,C,D,E,F,k,G,H,I,J,K int32
var L,l,n,o,N,O,P,Q,R,S,T,U,V,W,X int32
_=T
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
b=r-160
m.G0=b
s= *_i32(a,uint32(l0)+28)
t=int32(*_u8(a,uint32(l0)+24))
c=b+128
h=4
*_i32(a,uint32(b- -64))=c|h
d=b+96
*_i32(a,uint32(b+68))=d|h
f=8
*_i32(a,uint32(b+72))=c|f
*_i32(a,uint32(b+76))=d|f
i=12
*_i32(a,uint32(b+80))=c|i
*_i32(a,uint32(b+84))=d|i
*_i32(a,uint32(b+88))=b+144
*_i32(a,uint32(b+92))=b+112
u= *(*int32)(unsafe.Add(a,_consts[52]))
*_i32(a,uint32(b)+52)=u
*_i32(a,uint32(b)+48)=b+156
*_i32(a,uint32(b)+56)=c
*_i32(a,uint32(b)+60)=d
if t==f{goto d
}
j=0
e:v=Fn11539(m,s,j,9600373,b+48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
x= *_i32(a,uint32(b)+156)
e= *_i32(a,uint32(x))
g= *_i32(a,uint32(e-8))
if g==0{goto f
}
B= *_i32(a,uint32(g)+8)
if B==0{goto g
}
F= *_i32(a,uint32(g))
k= *_i32(a,uint32(F))
if k!=0{goto h
}
V= *_i32(a,uint32(e)+16)
W= *_i32(a,uint32(V)+4)
*_i32(a,uint32(b)+32)=W
Fn13876(m,0,9022407,b+32)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:m.G0=b+160
return
c:base.Wasm_trap_unreachable()
for{}
d:j=l0+16
goto e
a:return
f:y= *_i32(a,uint32(e)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b))=z
Fn13876(m,0,9048228,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
g:C= *_i32(a,uint32(e)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b)+16)=D
Fn13876(m,0,9022407,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
h:G= *_i32(a,uint32(b)+96)
if G==0{goto i
}
j:H= *_i32(a,uint32(b)+100)
if H==0{goto k
}
l:I= *_i32(a,uint32(b)+104)
if I==0{goto m
}
n:J= *_i32(a,uint32(b)+108)
if J==0{goto o
}
p:K= *_i32(a,uint32(b)+112)
if K!=0{goto q
}
l=0
*_i32(a,uint32(b)+144)=l
n=l
r:o= *_i32(a,uint32(k))
N= *_i32(a,uint32(b)+128)
O= *_i32(a,uint32(b)+132)
P= *_i32(a,uint32(b)+136)
Q= *_i32(a,uint32(b)+140)
R= *_i32(a,uint32(o)+864)
S= *_i32(a,uint32(R)+184)
T=m.T0[S].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,o,N,O,P,Q,n)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
i: *_i32(a,uint32(b)+128)=0
goto j
k: *_i32(a,uint32(b)+132)=0
goto l
m: *_i32(a,uint32(b)+136)=0
goto n
o: *_i32(a,uint32(b)+140)=0
goto p
q:L= *_i32(a,uint32(b)+144)
n=L
goto r
}
func Fn5179(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var z,A,B,n,C,D,o,E,b,p,F,q,G,H,r,d int32
var g,h,I,J,s,e,K,c,i,L,f,N,t,O,P,l int32
var j,Q,u,k,v,R,w,S,x,T,U,y,V,W,X,Y int32
z=m.G0
A=m.G4
if z-A<65536{goto d
}
B=m.G0
m.G0=B-32
*_i32(a,uint32(l0)+48)=l4
n= *_i32(a,uint32(l0)+8)
if n&8!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(l1)+316)
if uint32(p)<=uint32(b){goto f
}
g:q= *(*int32)(unsafe.Add(a,_consts[54]))
G= *_i32(a,uint32(q)+152)
if uint32(G)<=uint32(b){goto h
}
i:if b!=0{goto j
}
d=0
k:g= *_i32(a,uint32(l0)+20)
if n&4!=0{goto l
}
if g==0{goto a
}
e=d
m:K=int32(*_u8(a,uint32(e+8)))
if K!=0{goto n
}
o:y=e+32
if uint32(y)<uint32(d+g<<5){e=y
goto m
}
a:Y=m.G0
m.G0=Y+32
return
d:base.Wasm_trap_unreachable()
for{}
e:C= *(*int32)(unsafe.Add(a,_consts[54]))
D=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if D!=0{goto p
}
o=C+124
q:E= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+16)=o-E<<2
goto a
p:o=23276044
goto q
r:Fn5231(m,0)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
W= *(*int32)(unsafe.Add(a,_consts[56]))
Fn14365(m,W,-1)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
f:F= *_i32(a,uint32(l1)+320)
if uint32(b)<=uint32(p+F){goto a
}
goto g
h:H= *_i32(a,uint32(q)+156)
if uint32(b)<uint32(H){goto a
}
goto i
j:r=l2+b
*_i32(a,uint32(l0)+16)=r
d=r
goto k
l:if g==0{goto a
}
h=d
s:I=int32(*_u8(a,uint32(h+8)))
if I!=0{goto t
}
u:s=h+16
if uint32(s)<uint32(d+g<<4){h=s
goto s
}
goto a
t:m.T0[l3].(func(*base.Module,int32,int32,int32))(m,h,l1,l2)
a=m.M
J=m.ExcPending
if J==0{goto u
}
b:return
n:c=e+24
i= *_i32(a,uint32(c))
if i==0{goto c
}
if i&1!=0{goto v
}
k=i+l2
*_i32(a,uint32(c))=k
v= *_i32(a,uint32(k)+4)
R=int32(*_u8(a,uint32(l1)+296))
if R==0{goto w
}
*_i32(a,uint32(k)+4)=v|64
w= *_i32(a,uint32(c))
S= *_i32(a,uint32(w)+4)
*_i32(a,uint32(w)+4)=S& -257
x:x= *_i32(a,uint32(c))
T= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=T& -33
c:m.T0[l3].(func(*base.Module,int32,int32,int32))(m,e,l1,l2)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
goto o
v:L= *(*int32)(unsafe.Add(a,_consts[57]))
f=L+i&-2
N=int32(*_u8(a,uint32(l1)+296))
if N!=0{goto y
}
t=Fn5233(m,f)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if f==t{goto z
}
u=t
A: *_i32(a,uint32(c))=u
goto c
y: *_i32(a,uint32(c))=f
goto c
z:P= *_i32(a,uint32(f)+16)
l=P+21
j=Fn5217(m,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if j==0{goto r
}
if l!=0{goto B
}
C: *_i64(a,uint32(j))=2018634629121
u=j
goto A
B:base.MemoryCopy(m,j,f,l)
goto C
w: *_i32(a,uint32(k)+4)=v|320
goto x
}
func Fn5189(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,y,z,d,k,A,l,B,C,b,e,n,D,o,E,F int32
var G,g,H,f,I,p,J,K,j,h,L,q,i,r,N,s int32
var O,t,P,c,u,Q,v,R,S,w,T,U,V,W,X,Y int32
x=m.G0
y=m.G4
if x-y<65536{goto f
}
z=m.G0
m.G0=z-32
d= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l1)+316)
if uint32(k)<=uint32(d){goto g
}
h:l= *(*int32)(unsafe.Add(a,_consts[54]))
B= *_i32(a,uint32(l)+152)
if uint32(B)<=uint32(d){goto i
}
j:b=l2+d
*_i32(a,uint32(l0))=b
e= *_i32(a,uint32(b)+24)
n= *_i32(a,uint32(l1)+316)
if uint32(n)<=uint32(e){goto k
}
l:o= *(*int32)(unsafe.Add(a,_consts[54]))
E= *_i32(a,uint32(o)+152)
if uint32(E)<=uint32(e){goto m
}
n: *_i32(a,uint32(b)+24)=e+l2
Fn5188(m,b,l1,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g= *_i32(a,uint32(b)+16)
if g==0{goto c
}
if g&1!=0{goto o
}
i=g+l2
*_i32(a,uint32(b)+16)=i
r= *_i32(a,uint32(i)+4)
N=int32(*_u8(a,uint32(l1)+296))
if N==0{goto p
}
*_i32(a,uint32(i)+4)=r|64
s= *_i32(a,uint32(b)+16)
O= *_i32(a,uint32(s)+4)
*_i32(a,uint32(s)+4)=O& -257
q:t= *_i32(a,uint32(b)+16)
P= *_i32(a,uint32(t)+4)
*_i32(a,uint32(t)+4)=P& -33
c:c= *_i32(a,uint32(b)+20)
if c==0{goto d
}
u= *_i32(a,uint32(l1)+316)
if uint32(u)<=uint32(c){goto r
}
s:v= *(*int32)(unsafe.Add(a,_consts[54]))
R= *_i32(a,uint32(v)+152)
if uint32(R)<=uint32(c){goto t
}
e:w=c+l2
*_i32(a,uint32(b)+20)=w
Fn5179(m,w,l1,l2,3893,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d:Fn5192(m,b+28,l1,l2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:Y=m.G0
m.G0=Y+32
return
f:base.Wasm_trap_unreachable()
for{}
u:Fn5231(m,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[56]))
Fn14365(m,W,-1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:A= *_i32(a,uint32(l1)+320)
if uint32(d)<=uint32(k+A){goto b
}
goto h
i:C= *_i32(a,uint32(l)+156)
if uint32(d)<uint32(C){goto b
}
goto j
k:D= *_i32(a,uint32(l1)+320)
if uint32(e)<=uint32(n+D){goto b
}
goto l
m:F= *_i32(a,uint32(o)+156)
if uint32(e)<uint32(F){goto b
}
goto n
a:return
o:H= *(*int32)(unsafe.Add(a,_consts[57]))
f=H+g&-2
I=int32(*_u8(a,uint32(l1)+296))
if I!=0{goto v
}
p=Fn5233(m,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if f==p{goto w
}
q=p
x: *_i32(a,uint32(b)+16)=q
goto c
v: *_i32(a,uint32(b)+16)=f
goto c
w:K= *_i32(a,uint32(f)+16)
j=K+21
h=Fn5217(m,j)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if h==0{goto u
}
if j!=0{goto y
}
z: *_i64(a,uint32(h))=2018634629121
q=h
goto x
y:base.MemoryCopy(m,h,f,j)
goto z
p: *_i32(a,uint32(i)+4)=r|320
goto q
r:Q= *_i32(a,uint32(l1)+320)
if uint32(c)<=uint32(u+Q){goto d
}
goto s
t:S= *_i32(a,uint32(v)+156)
if uint32(c)<uint32(S){goto d
}
goto e
goto e
}
func Fn6458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,am,b,E,an,f,ao,ap,F,G,aq,g,h,ar,H,as int32
var at,i,I,J,K,au,j,k,l,L,N,O,P,av,Q,c int32
var aw,d,R,n,o,S,ax,T,ay,U,p,V,q,az,W,r int32
var s,X,aA,Y,aB,Z,t,aa,u,aC,ab,v,w,ac,aD,ad int32
var aE,ae,x,af,y,aF,ag,z,A,ah,aG,ai,aH,aj,B,ak int32
var C,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,D int32
var al,aU,aV,aW int64
e=0
am=m.G0
b=am-32
m.G0=b
*_i32(a,uint32(b)+24)=e
al=0
*_i64(a,uint32(b)+16)=al
*_i64(a,uint32(b)+8)=al
E= *_i32(a,uint32(l0)+28)
if E&-2!=2{goto p
}
f=l0+48
ao=int32(*_u8(a,uint32(l0)+56))
if ao==6{goto q
}
F=1
G=Fn11520(m,f,F)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if G!=0{g=G
goto e
}
j=f
k=F
l=4
f:L=j
N=l
O=k
P=9
r:Fn11503(m,P,O,0,N,L)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
D= -1
g:m.G0=b+32
return D
h:aS= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=aS
aT= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=aT
D=0
goto g
d:aO=Fn37997(m,l2)
a=m.M
Fn6483(m,b+16,2,l2,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn6526(m,b+16,g,l1,l5)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aW= *_i64(a,uint32(b)+8)
Fn6521(m,b+16,aW)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto h
i:aw= *_i32(a,uint32(c)+16)
if aw!=2{goto b
}
d=c+20
R=9174092
if d==R{goto s
}
n=d
o=R
S=2
t:ax=int32(*_u8(a,uint32(n)))
T=int32(*_u8(a,uint32(ax)+uint32(_consts[58])))
ay=int32(*_u8(a,uint32(o)))
U=int32(*_u8(a,uint32(ay)+uint32(_consts[58])))
if T==U{goto u
}
q=T-U
j:if q==0{goto c
}
az= *_i32(a,uint32(c)+16)
if az!=2{goto b
}
W=9173865
if d==W{goto v
}
r=d
s=W
X=2
w:aA=int32(*_u8(a,uint32(r)))
Y=int32(*_u8(a,uint32(aA)+uint32(_consts[58])))
aB=int32(*_u8(a,uint32(s)))
Z=int32(*_u8(a,uint32(aB)+uint32(_consts[58])))
if Y==Z{goto x
}
u=Y-Z
k:if u==0{goto c
}
aC= *_i32(a,uint32(c)+16)
if aC!=2{goto b
}
ab=9191862
if d==ab{goto y
}
v=d
w=ab
ac=2
z:aD=int32(*_u8(a,uint32(v)))
ad=int32(*_u8(a,uint32(aD)+uint32(_consts[58])))
aE=int32(*_u8(a,uint32(w)))
ae=int32(*_u8(a,uint32(aE)+uint32(_consts[58])))
if ad==ae{goto A
}
y=ad-ae
l:if y==0{goto c
}
aF= *_i32(a,uint32(c)+16)
if aF!=2{goto b
}
ag=9194005
if d==ag{goto B
}
z=d
A=ag
ah=2
C:aG=int32(*_u8(a,uint32(z)))
ai=int32(*_u8(a,uint32(aG)+uint32(_consts[58])))
aH=int32(*_u8(a,uint32(A)))
aj=int32(*_u8(a,uint32(aH)+uint32(_consts[58])))
if ai==aj{goto D
}
C=ai-aj
m:if C==0{goto c
}
b: *_i32(a,uint32(b))=c+20
Fn10898(m,0,2,9565292,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
D= -1
goto g
E:Q= *_i32(a,uint32(i))
if Q==0{goto d
}
c=Q
goto i
p:Fn11502(m,2,3)
a=m.M
an=m.ExcPending
if an==0{L=e
N=e
O=e
P=1
goto r
}
a:return 0
e:h=l0- -64
ar=int32(*_u8(a,uint32(l0)+72))
if ar==4{goto F
}
H=2
as=Fn11526(m,h,b+8,H)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto n
}
j=h
k=H
l=0
goto f
q:ap= *_i32(a,uint32(f))
g=ap
goto e
n:if E==2{goto d
}
i=l0+80
I=int32(*_u8(a,uint32(l0)+88))
if I==6{goto E
}
if I==1{goto d
}
J=3
K=Fn11520(m,i,J)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if K!=0{c=K
goto i
}
j=i
k=J
l=5
goto f
F:aU= *_i64(a,uint32(h))
*_i64(a,uint32(b)+8)=aU
goto n
c:aJ=Fn37997(m,l2)
a=m.M
Fn6483(m,b+16,3,l2,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn6526(m,b+16,g,l1,l5)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aV= *_i64(a,uint32(b)+8)
Fn6521(m,b+16,aV)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn6524(m,b+16,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto h
s:q=0
goto j
G:q=0
goto j
u:p=1
V=S-p
if V!=0{n=n+p
o=o+p
S=V
goto t
}
goto G
v:u=0
goto k
H:u=0
goto k
x:t=1
aa=X-t
if aa!=0{r=r+t
s=s+t
X=aa
goto w
}
goto H
y:y=0
goto l
I:y=0
goto l
A:x=1
af=ac-x
if af!=0{v=v+x
w=w+x
ac=af
goto z
}
goto I
B:C=0
goto m
o:C=0
goto m
D:B=1
ak=ah-B
if ak!=0{z=z+B
A=A+B
ah=ak
goto C
}
goto o
goto o
}
func Fn6653(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,v,w,x,j,y,z,k,A,B,c,d,C,D,E int32
var e,f,F,l,G,H,I,J,g,h,i,n,K,L,N,O int32
var o,P,Q,p,R,S,q,T,r,U,V,W,s,X,t,Y int32
var Z int32
_=L
u=m.G0
b=u-96
m.G0=b
v= *_i32(a,uint32(l0)+28)
w=int32(*_u8(a,uint32(l0)+24))
x= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(b)+4)=x
*_i32(a,uint32(b))=b+76
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+12)=b+24
if w==8{goto e
}
j=0
f:y=Fn11539(m,v,j,8603560,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto g
}
k= *_i32(a,uint32(b)+76)
A=int32(*_u8(a,uint32(k)+8))
if A==8{goto h
}
i: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+96
return
e:j=l0+16
goto f
a:return
g: *_i32(a,uint32(l1)+8)=2
goto b
j:d=Fn11437(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=0
*_u8(a,uint32(d)+24)=uint8(D)
*_i64(a,uint32(d)+16)=6005907766500130820
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
*_i32(a,uint32(b)+64)=262
*_i32(a,uint32(b)+56)=d
E= *_i32(a,uint32(b)+28)
e= *_i32(a,uint32(b)+24)
f=Fn11462(m,(e+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
l=f+20
if e!=0{goto k
}
l:G=0
*_u8(a,uint32(e+l))=uint8(G)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=f
H=Fn13254(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=H
J= *_i32(a,uint32(c))
if 0<J{goto m
}
c:q= *_i32(a,uint32(b)+32)
T= *_i32(a,uint32(q))
r=T-1
*_i32(a,uint32(q))=r
if r!=0{goto d
}
U= *_i32(a,uint32(b)+32)
Fn13802(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d:W=int32(*_u8(a,uint32(b)+65))
if W==0{goto b
}
s= *_i32(a,uint32(b)+56)
X= *_i32(a,uint32(s))
t=X-1
*_i32(a,uint32(s))=t
if t!=0{goto b
}
Y= *_i32(a,uint32(b)+56)
Fn13802(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
h:B= *_i32(a,uint32(k))
c= *_i32(a,uint32(B-8))
if c!=0{goto j
}
goto i
k:base.MemoryCopy(m,l,E,e)
goto l
m:g=0
h=g
i=g
n=g
n:K= *_i32(a,uint32(c)+8)
L=Fn12020(m,K+h,b+56,b+80,1,b+32)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(c)+4)
o= *_i32(a,uint32(O+i))
P= *_i32(a,uint32(o)+16)
Fn11557(m,l1,o+20,P,b+80)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
p=n+1
R= *_i32(a,uint32(c))
if p<R{h=h+16
i=i+4
n=p
goto n
}
S=int32(*_u8(a,uint32(b)+41))
if S==0{goto d
}
goto c
goto c
}
func Fn7255(m*base.Module,l0 int32,l1 int32){a:=m.M
var ae,af,ag,y,h,z,i,A,ah,ai,B,aj,ak,C,al,D int32
var E,am,an,j,F,c,ao,G,ap,q,r,H,I,J,k,K int32
var l,L,d,aq,ar,N,as,O,at,au,e,b,P,Q,f,R int32
var av,S,s,aw,T,t,U,n,o,V,ax,ay,W,u,X,v int32
var p,az,g,aA,aB,aC,aD,Y,aE,aF,aG,aH,aI,aJ,aK,aL int32
var aM,aN,w,aO,Z,aa,ab,ac,aP int32
var ad,aQ,aR,x,aS int64
_,_,_,_=aC,aF,aJ,aQ
ae=m.G0
af=m.G4
if ae-af<65536{goto l
}
ag=m.G0
y=16
h=ag-y
m.G0=h
z= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(z-y))
if i==0{goto m
}
ak= *_i32(a,uint32(l0)+28)
if ak!=2{goto n
}
E=l0+48
am=int32(*_u8(a,uint32(l0)+56))
if am!=8{goto o
}
an= *_i32(a,uint32(l0)+48)
j= *_i32(a,uint32(an)+16)
F=z-12
c= *_i32(a,uint32(F))
if j==c{goto g
}
ao=int32(*_u8(a,uint32(c)+16))
if ao&1!=0{goto p
}
J=j
q:k= *_i32(a,uint32(J)+8)
K=base.B2i32(k==c)
if k==c{l=K
goto c
}
if k!=0{J=k
goto q
}
l=K
c:L=l
r:if L!=0{goto g
}
d=Fn12010(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(h))=d
Fn13870(m,8192,9043021,h)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
N= *_i32(a,uint32(d)+4)
if N&64!=0{goto d
}
as= *_i32(a,uint32(d))
O=as-1
*_i32(a,uint32(d))=O
if O!=0{goto d
}
if N&128!=0{goto s
}
Fn11415(m,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d:au= *(*int32)(unsafe.Add(a,_consts[60]))
if au!=0{goto b
}
g:e= *_i32(a,uint32(i))
b= *_i32(a,uint32(i)+4)
P=l0- -64
Q= *_i32(a,uint32(F))
f= *_i32(a,uint32(E))
R= *_i32(a,uint32(f)+16)
if Q!=R{goto t
}
if e==0{goto e
}
g=e
h:aA=int32(*_u8(a,uint32(g)+4))
if aA&16!=0{goto u
}
Y= *_i32(a,uint32(g)+36)
if Y==0{goto e
}
aE= *_i32(a,uint32(Y)+4)
if aE!=0{goto v
}
e:aF=28089396
aG= *(*int32)(unsafe.Add(a,_consts[61]))
*(*int32)(unsafe.Add(a,_consts[61]))=Q
aH= *_i32(a,uint32(f)+20)
aI= *_i32(a,uint32(aH)+24)
aJ=m.T0[aI].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,b,P,i+8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[61]))=aG
b:m.G0=h+16
return
l:base.Wasm_trap_unreachable()
for{}
m:A= *(*int32)(unsafe.Add(a,_consts[60]))
if A!=0{goto w
}
x:B=0
Fn13876(m,B,8521472,B)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
w:ah= *_i32(a,uint32(A)+16)
ai= *(*int32)(unsafe.Add(a,_consts[62]))
if ah==ai{goto b
}
goto x
a:return
i:Fn11503(m,Z,aa,0,ab,ac)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
n:C=2
Fn11502(m,C,C)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
D=0
Z=1
aa=D
ab=D
ac=0
goto i
o:Z=9
aa=1
ab=18
ac=E
goto i
p:G= *_i32(a,uint32(j)+312)
if G==0{goto y
}
ap= *_i32(a,uint32(j)+328)
q=ap
r=G-1
z:H= *_i32(a,uint32(q))
I=base.B2i32(H==c)
if H==c{l=I
goto c
}
if r!=0{q=q+4
r=r-1
goto z
}
l=I
goto c
y:L=0
goto r
s:Fn38023(m,d)
a=m.M
goto d
v:aL=Fn13574(m,g,1,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(f)+16)
w=0
Fn12023(m,aL,f,aN,w,1,P,w,w)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
t:if e!=0{goto A
}
B:S=R+104
ad= *_i64(a,uint32(b)+8)
if ad==0{goto C
}
x=ad
D:s= *_i32(a,uint32(S)+16)
aw= *_i32(a,uint32(S)+12)
T= *_i32(a,uint32(s+(aw|base.I32_wrap_i64(x))<<2))
if T== -1{goto E
}
t=T+s
U= *_i32(a,uint32(t)+24)
if U==b{v=t
goto j
}
n=t
o=U
F:aS= *_i64(a,uint32(n)+16)
if aS!=x{goto f
}
if o==0{goto f
}
V= *_i32(a,uint32(o)+16)
ax= *_i32(a,uint32(b)+16)
if V!=ax{goto f
}
ay=Fn37983(m,o+20,b+20,V)
a=m.M
if ay==0{v=n
goto j
}
f:W= *_i32(a,uint32(n)+12)
if W== -1{goto G
}
u=W+s
X= *_i32(a,uint32(u)+24)
if X!=b{n=u
o=X
goto F
}
v=u
j:p=v
k:if p==0{goto e
}
az= *_i32(a,uint32(p))
g=az
goto h
A:av=int32(*_u8(a,uint32(e)+4))
if av&4!=0{g=e
goto h
}
goto B
C:aQ=Fn13772(m,b)
a=m.M
aR= *_i64(a,uint32(b)+8)
x=aR
goto D
E:p=0
goto k
G:p=0
goto k
u:aB= *(*int32)(unsafe.Add(a,_consts[62]))
aC=Fn11970(m,aB,8594141,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
goto b
}
func Fn7409(m*base.Module,l0 int32,l1 int32){a:=m.M
var an,b,ao,ap,f,aq,ar,as,at,au,av,aw,ax,ay,g,az int32
var h,aA,aB,aC,aD,aE,aF,d,c,t,j,aG,u,i,H,v int32
var I,J,K,w,aH,L,N,O,aI,e,P,aJ,aK,Q,aL,R int32
var aM,S,T,k,aN,U,x,y,z,aO,V,A,W,l,n,X int32
var aP,aQ,Y,B,Z,C,D,o,p,aR,aS,aa,aT,q,aU,aV int32
var ab,aW,ac,aX,aY,aZ,a0,a1,a2,a3,a4 int32
var ad,a5,ae,af,ag,ah,a6,a7,a8,ai,a9,aj,E,ak,F,r int64
var s,ba,bb,al,bc,bd,G,be int64
var bf,am,bg,bh float64
_,_,_,_=aq,a0,a2,bc
an=m.G0
b=an-16
m.G0=b
if l1==0{goto n
}
o:at=1
*(*uint8)(unsafe.Add(a,_consts[63]))=uint8(at)
au=Fn7368(m)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
if au!= -1{goto p
}
q:ax=0
*(*uint8)(unsafe.Add(a,_consts[63]))=uint8(ax)
d:m.G0=b+16
return
n:ao= *_i32(a,uint32(l0)+88)
ad= *_i64(a,uint32(ao))
a5= *_i64(a,uint32(l0)+32)
if ad<a5{goto d
}
bf= *(*float64)(unsafe.Add(a,_consts[64]))
if base.F64_gt(bf,float64(0))!=0{goto r
}
ai=ad
s:a9= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+32)=ai+a9
goto o
r:ae=0
*_i64(a,uint32(b)+8)=ae
*_i64(a,uint32(b))=ae
ap=m.G0
f=ap-16
m.G0=f
if b!=0{goto t
}
u:m.G0=f+16
a6= *_i64(a,uint32(b)+8)
a7= *_i64(a,uint32(b))
am=base.F64_add(base.F64_div(base.F64_convert_i64_s(a6),float64(1e+06)),base.F64_convert_i64_s(a7))
bg= *_f64(a,uint32(l0)+40)
if base.F64_lt(am,bg)!=0{goto d
}
bh= *(*float64)(unsafe.Add(a,_consts[64]))
*_f64(a,uint32(l0)+40)=base.F64_add(am,bh)
as= *_i32(a,uint32(l0)+88)
a8= *_i64(a,uint32(as))
ai=a8
goto s
t: *_i64(a,uint32(f)+8)=0
aq=Fn37745(m,0,1000,f+8)
a=m.M
af= *_i64(a,uint32(f)+8)
ag=1000000000
ah=base.I64_div_u_s(af,ag)
*_i64(a,uint32(b))=ah
ar=base.I32_div_u_s(base.I32_wrap_i64(af-ah*ag),int32(1000))
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(ar)
goto u
v:ay=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
if ay!=10{goto h
}
g= *(*int32)(unsafe.Add(a,_consts[51]))
az=int32(*_u8(a,uint32(g)+16))
if az!=7{goto h
}
h= *_i32(a,uint32(g)+8)
aA= *_i32(a,uint32(h))
if uint32(aA)<2{goto i
}
aB=Fn13279(m,h)
a=m.M
aC=m.ExcPending
if aC!=0{goto c
}
*_i32(a,uint32(g)+16)=775
*_i32(a,uint32(g)+8)=aB
aD=int32(*_u8(a,uint32(h)+4))
if aD&64!=0{goto i
}
aE= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aE-1
i:aF= *(*int32)(unsafe.Add(a,_consts[51]))
d= *_i32(a,uint32(aF)+8)
c= *_i32(a,uint32(l0)+16)
t=int32(*_i8(a,uint32(c)+20))
if 57<t{goto b
}
j= *_i32(a,uint32(c)+16)
if t<=47{goto w
}
x:u=c+20
i=0
H=int32(*_u8(a,uint32(u)))
v=base.B2i32(H==45)
I=u+v
aj=int64(*_i8(a,uint32(I)))
if base.B2i32(1<uint32(j))&base.B2i32(aj==48)!=0{e=i
goto a
}
if 19<j-v{e=i
goto a
}
E=aj-48
*_i64(a,uint32(b))=E
if H==45{goto y
}
J=1
z:if j!=J{goto A
}
r=E
B:aI=int32(*_u8(a,uint32(u)))
if aI==45{goto C
}
if r<0{e=i
goto a
}
D:e=1
a:if e==0{goto b
}
s= *_i64(a,uint32(b))
P=0
aJ=int32(*_u8(a,uint32(d)+8))
if aJ&4!=0{goto E
}
R= *_i32(a,uint32(d)+16)
aM= *_i32(a,uint32(d)+12)
S= *_i32(a,uint32(R+(aM|base.I32_wrap_i64(s))<<2))
if S== -1{x=P
goto e
}
T=S
F:k=T+R
bb= *_i64(a,uint32(k)+16)
if bb!=s{goto j
}
aN= *_i32(a,uint32(k)+24)
if aN!=0{goto j
}
y=k
k:o=y
G:p=0
if o==p{q=p
goto f
}
aR=int32(*_u8(a,uint32(o)+8))
if aR!=7{q=p
goto f
}
aS= *_i32(a,uint32(o))
aa=Fn13251(m,aS,9077439,13)
a=m.M
if aa==0{q=p
goto f
}
aT=int32(*_u8(a,uint32(aa)+8))
q=base.B2i32(aT==3)
f:aU=int32(*_u8(a,uint32(l0)+48))
aV=aU|q
*_u8(a,uint32(l0)+48)=uint8(aV)
ab=l0+56
aW=int32(*_u8(a,uint32(l0)+65))
if aW!=0{goto H
}
I:aY= *_i32(a,uint32(g)+8)
aZ= *_i32(a,uint32(l0)+16)
a0=Fn13286(m,aY,aZ,ab)
a=m.M
a1=m.ExcPending
if a1!=0{goto c
}
h:a2=Fn7371(m)
a=m.M
a3=m.ExcPending
if a3==0{a4=0
*(*uint8)(unsafe.Add(a,_consts[63]))=uint8(a4)
goto d
}
c:return
p:aw= *(*int32)(unsafe.Add(a,_consts[65]))
if aw==2{goto v
}
goto q
b:al= *_i64(a,uint32(c)+8)
if al==0{goto J
}
G=al
K:z= *_i32(a,uint32(d)+16)
aO= *_i32(a,uint32(d)+12)
V= *_i32(a,uint32(z+(aO|base.I32_wrap_i64(G))<<2))
if V== -1{goto L
}
A=V+z
W= *_i32(a,uint32(A)+24)
if W==c{C=A
goto l
}
l=A
n=W
M:be= *_i64(a,uint32(l)+16)
if be!=G{goto g
}
if n==0{goto g
}
X= *_i32(a,uint32(n)+16)
aP= *_i32(a,uint32(c)+16)
if X!=aP{goto g
}
aQ=Fn37983(m,n+20,c+20,X)
a=m.M
if aQ==0{C=l
goto l
}
g:Y= *_i32(a,uint32(l)+12)
if Y== -1{goto N
}
B=Y+z
Z= *_i32(a,uint32(B)+24)
if Z!=c{l=B
n=Z
goto M
}
C=B
l:D=C
m:o=D
goto G
w:if t!=45{goto b
}
aG=int32(*_u8(a,uint32(c)+21))
if uint32((aG-58)&255)<246{goto b
}
goto x
y:J=2
goto z
A:K=v^ -1+j
ak=E
w=I+1
O:aH=int32(*_u8(a,uint32(w)))
L=aH-48
if 9<uint32(L&255){e=i
goto a
}
F=ak*10+base.I64_extend_i32_u(L)&255
*_i64(a,uint32(b))=F
N=1
O=K-N
if O!=0{K=O
ak=F
w=w+N
goto O
}
r=F
goto B
C:if r-1<0{e=i
goto a
}
*_i64(a,uint32(b))=0-r
goto D
e:y=x
goto k
E:ba=int64(*_u32(a,uint32(d)+20))
if uint64(s)<uint64(ba){goto P
}
Q:y=0
goto k
P:aK= *_i32(a,uint32(d)+16)
Q=aK+base.I32_wrap_i64(s)<<4
aL=int32(*_u8(a,uint32(Q)+8))
if aL!=0{x=Q
goto e
}
goto Q
R:x=P
goto e
j:U= *_i32(a,uint32(k)+12)
if U!= -1{T=U
goto F
}
goto R
J:bc=Fn13772(m,c)
a=m.M
bd= *_i64(a,uint32(c)+8)
G=bd
goto K
L:D=0
goto m
N:D=0
goto m
H:ac= *_i32(a,uint32(ab))
aX= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=aX+1
goto I
}
func Fn8207(m*base.Module,l0 int32){a:=m.M
var x,y,z,h,i,A,B,b,j,C,k,D,c,l,E,n int32
var F,G,d,o,H,p,I,e,q,J,r,K,f,s,L,t int32
var N,u,g,O,P,v,Q,w,R,S,T int32
x=m.G0
y=m.G4
if x-y<65536{goto i
}
z=m.G0
m.G0=z-32
h= *_i32(a,uint32(l0-4164))
if h==0{goto g
}
i= *_i32(a,uint32(h))
if i==0{goto g
}
m.T0[i].(func(*base.Module,int32))(m,l0-4168)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g:Fn13600(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b= *_i32(a,uint32(l0-4160))
if b==0{goto c
}
j= *_i32(a,uint32(b)+4)
if j&64!=0{goto c
}
C= *_i32(a,uint32(b))
k=C-1
*_i32(a,uint32(b))=k
if k!=0{goto c
}
if j&128!=0{goto j
}
Fn11415(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:c= *_i32(a,uint32(l0-4152))
if c==0{goto d
}
l= *_i32(a,uint32(c)+4)
if l&64!=0{goto d
}
E= *_i32(a,uint32(c))
n=E-1
*_i32(a,uint32(c))=n
if n!=0{goto d
}
if l&128!=0{goto k
}
Fn11415(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d:G= *_i32(a,uint32(l0-4148))
switch G-1{case 0:goto l
case 1:goto m
default:}
b:T=m.G0
m.G0=T+32
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j:Fn38023(m,b)
a=m.M
goto c
k:Fn38023(m,c)
a=m.M
goto d
m:e= *_i32(a,uint32(l0-4116))
if e==0{goto e
}
q= *_i32(a,uint32(e)+4)
if q&64!=0{goto e
}
J= *_i32(a,uint32(e))
r=J-1
*_i32(a,uint32(e))=r
if r!=0{goto e
}
if q&128!=0{goto n
}
Fn11415(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e:f= *_i32(a,uint32(l0-4156))
if f==0{goto f
}
s= *_i32(a,uint32(f)+4)
if s&64!=0{goto f
}
L= *_i32(a,uint32(f))
t=L-1
*_i32(a,uint32(f))=t
if t!=0{goto f
}
if s&128!=0{goto o
}
Fn11415(m,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f:u=l0-4096
g= *_i32(a,uint32(u))
if g!=0{goto p
}
q:w=l0-4104
R=int32(*_u8(a,uint32(w)))
if R==0{goto b
}
Fn13803(m,l0-4112)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(w))=0
goto b
l:d= *_i32(a,uint32(l0-4124))
if d==0{goto b
}
o= *_i32(a,uint32(d)+4)
if o&64!=0{goto b
}
H= *_i32(a,uint32(d))
p=H-1
*_i32(a,uint32(d))=p
if p!=0{goto b
}
if o&128!=0{goto r
}
Fn11415(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
r:Fn38023(m,d)
a=m.M
goto b
n:Fn38023(m,e)
a=m.M
goto e
o:Fn38023(m,f)
a=m.M
goto f
p:O=int32(*_u8(a,uint32(g)+4))
if O&64!=0{goto h
}
P= *_i32(a,uint32(g))
v=P-1
*_i32(a,uint32(g))=v
if v!=0{goto h
}
Fn11415(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
h: *_i32(a,uint32(u))=0
goto q
}
func Fn8673(m*base.Module,l0 int32,l1 int32){a:=m.M
var bu,i,ai,bv,aj,bw,ak,bx,al,am,an,ao,by,b,bz,bA int32
var bB,bC,ap,bD,bE,aq,bF,ar,bG,as,at,j,bH,au,B,C int32
var av,aw,bI,bJ,ax,bK,ay,bL,az,aA,k,bM,aB,D,E,aC int32
var aD,bN,bO,aE,bP,aF,bQ,aG,aH,l,bR,aI,F,G,aJ,bS int32
var bT,bU,aK,bV,bW,aL,bX,aM,bY,aN,aO,n,bZ,aP,H,I int32
var aQ,b0,e,J,b1,aR,K,aS,o,p,aT,b2,b3,aU,L,aV int32
var N,O,aW,aX,b4,b5,aY,b6,aZ,b7,a0,a1,q,b8,a2,P int32
var Q,a3,d,R,r,b9,S,T,h,a4,U,a5,a6,a7,V,ca int32
var a8,a9,ba,cb,g,bb,cc,cd,bc,ce,bd,cf,be,bf,s,cg int32
var bg,W,X,Y,ch,bh,Z,bi,t,u,bj,ci,cj,bk,aa,bl int32
var ab,ac,bm,bn int32
var v,ck,cl,w,cm,cn,x,co,cp,f,cq,cr,bo,cs,ct,ad int64
var cu,y,cv,cw,bp,ae,bq,af,z,A,cx,cy,br,cz,cA,ag int64
var cB int64
var c,bs,ah,bt float64
_,_=cs,cz
bu=m.G0
i=bu-16
m.G0=i
ai=2
bv= *_i32(a,uint32(l0)+28)
if bv!=ai{goto E
}
bx=int32(*_u8(a,uint32(l0)+72))
if bx==7{goto F
}
al=6
am=ai
an=l0- -64
ao=9
G:Fn11503(m,ao,am,0,al,an)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
a:m.G0=i+16
return
F:b= *_i32(a,uint32(l0)+64)
bz=int32(*_u8(a,uint32(l0)+56))
switch bz-1{case 0:goto H
case 1:goto I
case 2:goto J
case 3:goto K
case 4:goto L
case 5:goto M
default:case 8:goto N
}
Fn11510(m,1,8918588,0)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
goto a
E:aj=2
Fn11502(m,aj,aj)
a=m.M
bw=m.ExcPending
if bw==0{ak=0
al=ak
am=ak
an=0
ao=1
goto G
}
b:return
M:d= *_i32(a,uint32(l0)+48)
R=int32(*_i8(a,uint32(d)+20))
if 57<R{goto d
}
r= *_i32(a,uint32(d)+16)
if R<=47{goto O
}
P:S=d+20
T=i+8
h=0
a4=int32(*_u8(a,uint32(S)))
U=base.B2i32(a4==45)
a5=S+U
bp=int64(*_i8(a,uint32(a5)))
if base.B2i32(1<uint32(r))&base.B2i32(bp==48)!=0{g=h
goto c
}
if 19<r-U{g=h
goto c
}
ae=bp-48
*_i64(a,uint32(T))=ae
if a4==45{goto Q
}
a6=1
R:if r!=a6{goto S
}
z=ae
T:cb=int32(*_u8(a,uint32(S)))
if cb==45{goto U
}
if z<0{g=h
goto c
}
V:g=1
c:if g==0{goto d
}
A= *_i64(a,uint32(i)+8)
bb=0
cc=int32(*_u8(a,uint32(b)+8))
if cc&4!=0{goto W
}
bd= *_i32(a,uint32(b)+16)
cf= *_i32(a,uint32(b)+12)
be= *_i32(a,uint32(bd+(cf|base.I32_wrap_i64(A))<<2))
if be== -1{W=bb
goto e
}
bf=be
X:s=bf+bd
cy= *_i64(a,uint32(s)+16)
if cy!=A{goto n
}
cg= *_i32(a,uint32(s)+24)
if cg!=0{goto n
}
X=s
o:bm=X
Y:if bm!=0{goto Z
}
bn=2
aa: *_i32(a,uint32(l1)+8)=bn
goto a
K:y= *_i64(a,uint32(l0)+48)
aX=0
b4=int32(*_u8(a,uint32(b)+8))
if b4&4!=0{goto ab
}
aZ= *_i32(a,uint32(b)+16)
b7= *_i32(a,uint32(b)+12)
a0= *_i32(a,uint32(aZ+(b7|base.I32_wrap_i64(y))<<2))
if a0== -1{P=aX
goto f
}
a1=a0
ac:q=a1+aZ
cw= *_i64(a,uint32(q)+16)
if cw!=y{goto p
}
b8= *_i32(a,uint32(q)+24)
if b8!=0{goto p
}
Q=q
q:if Q!=0{goto ad
}
a3=2
ae: *_i32(a,uint32(l1)+8)=a3
goto a
H:Fn13870(m,8192,9081325,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[2]))
bo= *_i64(a,uint32(e)+8)
if bo==0{goto af
}
ad=bo
ag:J= *_i32(a,uint32(b)+16)
b1= *_i32(a,uint32(b)+12)
aR= *_i32(a,uint32(J+(b1|base.I32_wrap_i64(ad))<<2))
if aR== -1{goto ah
}
K=aR+J
aS= *_i32(a,uint32(K)+24)
if aS==e{N=K
goto r
}
o=K
p=aS
ai:cu= *_i64(a,uint32(o)+16)
if cu!=ad{goto g
}
if p==0{goto g
}
aT= *_i32(a,uint32(p)+16)
b2= *_i32(a,uint32(e)+16)
if aT!=b2{goto g
}
b3=Fn37983(m,p+20,e+20,aT)
a=m.M
if b3==0{N=o
goto r
}
g:aU= *_i32(a,uint32(o)+12)
if aU== -1{goto aj
}
L=aU+J
aV= *_i32(a,uint32(L)+24)
if aV!=e{o=L
p=aV
goto ai
}
N=L
r:O=N
s:if O!=0{goto ak
}
aW=2
al: *_i32(a,uint32(l1)+8)=aW
goto a
L:c= *_f64(a,uint32(l0)+48)
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto am
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto an
}
f=base.I64_trunc_sat_f64_s(c)
t:if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{goto h
}
if base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto h
}
if base.F64_eq(c,base.F64_convert_i64_s(f))!=0{goto h
}
Fn13652(m,c)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
h:aK=0
bV=int32(*_u8(a,uint32(b)+8))
if bV&4!=0{goto ao
}
aM= *_i32(a,uint32(b)+16)
bY= *_i32(a,uint32(b)+12)
aN= *_i32(a,uint32(aM+(bY|base.I32_wrap_i64(f))<<2))
if aN== -1{H=aK
goto i
}
aO=aN
ap:n=aO+aM
cr= *_i64(a,uint32(n)+16)
if cr!=f{goto u
}
bZ= *_i32(a,uint32(n)+24)
if bZ!=0{goto u
}
I=n
v:if I!=0{goto aq
}
aQ=2
ar: *_i32(a,uint32(l1)+8)=aQ
goto a
I:x=0
aD=0
bN=int32(*_u8(a,uint32(b)+8))
if bN&4!=0{goto as
}
aF= *_i32(a,uint32(b)+16)
bQ= *_i32(a,uint32(b)+12)
aG= *_i32(a,uint32(aF+(bQ|base.I32_wrap_i64(x))<<2))
if aG== -1{F=aD
goto j
}
aH=aG
at:l=aH+aF
cp= *_i64(a,uint32(l)+16)
if cp!=x{goto w
}
bR= *_i32(a,uint32(l)+24)
if bR!=0{goto w
}
G=l
x:if G!=0{goto au
}
aJ=2
av: *_i32(a,uint32(l1)+8)=aJ
goto a
J:w=1
aw=0
bI=int32(*_u8(a,uint32(b)+8))
if bI&4!=0{goto aw
}
ay= *_i32(a,uint32(b)+16)
bL= *_i32(a,uint32(b)+12)
az= *_i32(a,uint32(ay+(bL|base.I32_wrap_i64(w))<<2))
if az== -1{D=aw
goto k
}
aA=az
ax:k=aA+ay
cn= *_i64(a,uint32(k)+16)
if cn!=w{goto y
}
bM= *_i32(a,uint32(k)+24)
if bM!=0{goto y
}
E=k
z:if E!=0{goto ay
}
aC=2
az: *_i32(a,uint32(l1)+8)=aC
goto a
N:Fn12080(m,l0+48)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
bC= *_i32(a,uint32(l0)+48)
v= *_i64(a,uint32(bC)+8)
ap=0
bD=int32(*_u8(a,uint32(b)+8))
if bD&4!=0{goto aA
}
ar= *_i32(a,uint32(b)+16)
bG= *_i32(a,uint32(b)+12)
as= *_i32(a,uint32(ar+(bG|base.I32_wrap_i64(v))<<2))
if as== -1{B=ap
goto l
}
at=as
aB:j=at+ar
cl= *_i64(a,uint32(j)+16)
if cl!=v{goto A
}
bH= *_i32(a,uint32(j)+24)
if bH!=0{goto A
}
C=j
B:if C!=0{goto aC
}
av=2
aD: *_i32(a,uint32(l1)+8)=av
goto a
l:C=B
goto B
aA:ck=int64(*_u32(a,uint32(b)+20))
if uint64(v)<uint64(ck){goto aE
}
aF:C=0
goto B
aE:bE= *_i32(a,uint32(b)+16)
aq=bE+base.I32_wrap_i64(v)<<4
bF=int32(*_u8(a,uint32(aq)+8))
if bF!=0{B=aq
goto l
}
goto aF
aG:B=ap
goto l
A:au= *_i32(a,uint32(j)+12)
if au!= -1{at=au
goto aB
}
goto aG
aC:av=3
goto aD
k:E=D
goto z
aw:cm=int64(*_u32(a,uint32(b)+20))
if uint64(w)<uint64(cm){goto aH
}
aI:E=0
goto z
aH:bJ= *_i32(a,uint32(b)+16)
ax=bJ+base.I32_wrap_i64(w)<<4
bK=int32(*_u8(a,uint32(ax)+8))
if bK!=0{D=ax
goto k
}
goto aI
aJ:D=aw
goto k
y:aB= *_i32(a,uint32(k)+12)
if aB!= -1{aA=aB
goto ax
}
goto aJ
ay:aC=3
goto az
j:G=F
goto x
as:co=int64(*_u32(a,uint32(b)+20))
if uint64(x)<uint64(co){goto aK
}
aL:G=0
goto x
aK:bO= *_i32(a,uint32(b)+16)
aE=bO+base.I32_wrap_i64(x)<<4
bP=int32(*_u8(a,uint32(aE)+8))
if bP!=0{F=aE
goto j
}
goto aL
aM:F=aD
goto j
w:aI= *_i32(a,uint32(l)+12)
if aI!= -1{aH=aI
goto at
}
goto aM
au:aJ=3
goto av
am:Fn13653(m,c)
a=m.M
bS=m.ExcPending
if bS!=0{goto b
}
f=0
goto t
an:Fn13653(m,c)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
bs=float64(1.8446744073709552e+19)
ah=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),bs)),c)
if base.F64_lt(ah,float64(0))!=0{goto aN
}
bt=ah
aO:f=base.I64_trunc_sat_f64_u(bt)
goto t
aN:bt=base.F64_add(ah,bs)
goto aO
i:I=H
goto v
ao:cq=int64(*_u32(a,uint32(b)+20))
if uint64(f)<uint64(cq){goto aP
}
aQ:I=0
goto v
aP:bW= *_i32(a,uint32(b)+16)
aL=bW+base.I32_wrap_i64(f)<<4
bX=int32(*_u8(a,uint32(aL)+8))
if bX!=0{H=aL
goto i
}
goto aQ
aR:H=aK
goto i
u:aP= *_i32(a,uint32(n)+12)
if aP!= -1{aO=aP
goto ap
}
goto aR
aq:aQ=3
goto ar
af:cs=Fn13772(m,e)
a=m.M
ct= *_i64(a,uint32(e)+8)
ad=ct
goto ag
ah:O=0
goto s
aj:O=0
goto s
ak:aW=3
goto al
f:Q=P
goto q
ab:cv=int64(*_u32(a,uint32(b)+20))
if uint64(y)<uint64(cv){goto aS
}
aT:Q=0
goto q
aS:b5= *_i32(a,uint32(b)+16)
aY=b5+base.I32_wrap_i64(y)<<4
b6=int32(*_u8(a,uint32(aY)+8))
if b6!=0{P=aY
goto f
}
goto aT
aU:P=aX
goto f
p:a2= *_i32(a,uint32(q)+12)
if a2!= -1{a1=a2
goto ac
}
goto aU
ad:a3=3
goto ae
d:br= *_i64(a,uint32(d)+8)
if br==0{goto aV
}
ag=br
aW:Y= *_i32(a,uint32(b)+16)
ch= *_i32(a,uint32(b)+12)
bh= *_i32(a,uint32(Y+(ch|base.I32_wrap_i64(ag))<<2))
if bh== -1{goto aX
}
Z=bh+Y
bi= *_i32(a,uint32(Z)+24)
if bi==d{ab=Z
goto C
}
t=Z
u=bi
aY:cB= *_i64(a,uint32(t)+16)
if cB!=ag{goto m
}
if u==0{goto m
}
bj= *_i32(a,uint32(u)+16)
ci= *_i32(a,uint32(d)+16)
if bj!=ci{goto m
}
cj=Fn37983(m,u+20,d+20,bj)
a=m.M
if cj==0{ab=t
goto C
}
m:bk= *_i32(a,uint32(t)+12)
if bk== -1{goto aZ
}
aa=bk+Y
bl= *_i32(a,uint32(aa)+24)
if bl!=d{t=aa
u=bl
goto aY
}
ab=aa
C:ac=ab
D:bm=ac
goto Y
O:if R!=45{goto d
}
b9=int32(*_u8(a,uint32(d)+21))
if uint32((b9-58)&255)<246{goto d
}
goto P
Q:a6=2
goto R
S:a7=U^ -1+r
bq=ae
V=a5+1
a0:ca=int32(*_u8(a,uint32(V)))
a8=ca-48
if 9<uint32(a8&255){g=h
goto c
}
af=bq*10+base.I64_extend_i32_u(a8)&255
*_i64(a,uint32(T))=af
a9=1
ba=a7-a9
if ba!=0{a7=ba
bq=af
V=V+a9
goto a0
}
z=af
goto T
U:if z-1<0{g=h
goto c
}
*_i64(a,uint32(T))=0-z
goto V
e:X=W
goto o
W:cx=int64(*_u32(a,uint32(b)+20))
if uint64(A)<uint64(cx){goto a1
}
a2:X=0
goto o
a1:cd= *_i32(a,uint32(b)+16)
bc=cd+base.I32_wrap_i64(A)<<4
ce=int32(*_u8(a,uint32(bc)+8))
if ce!=0{W=bc
goto e
}
goto a2
a3:W=bb
goto e
n:bg= *_i32(a,uint32(s)+12)
if bg!= -1{bf=bg
goto X
}
goto a3
aV:cz=Fn13772(m,d)
a=m.M
cA= *_i64(a,uint32(d)+8)
ag=cA
goto aW
aX:ac=0
goto D
aZ:ac=0
goto D
Z:bn=3
goto aa
}
func Fn9066(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,P,e,r,Q,s,R,t,k,S,T,u,v,U,w,x int32
var y,z,V,g,b,h,A,W,X,B,l,C,i,c,D,d int32
var Y,Z,aa,E,F,ab,ac,ad,G,H,n,I,ae,o,p,J int32
var af,ag,ah,K,ai,L,N,aj,j,ak,al,am,an,ao,O,f int32
_=af
q=0
P=m.G0
e=P-32
m.G0=e
r=1
Q= *_i32(a,uint32(l0)+28)
if Q!=r{goto g
}
k=l0+48
S=int32(*_u8(a,uint32(l0)+56))
if S==6{goto h
}
u=1
v=Fn11520(m,k,u)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if v!=0{g=v
goto c
}
w=u
x=9
y=k
z=4
i:Fn11503(m,x,w,0,z,y)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d:m.G0=e+32
return
c:b= *_i32(a,uint32(g)+16)
if b==0{goto j
}
h=0
k:A=h+g
W=int32(*_u8(a,uint32(A+20)))
if W==28{goto l
}
m:B=h+1
if b!=B{h=B
goto k
}
e: *_i32(a,uint32(l1)+8)=2
goto d
g:s=1
Fn11502(m,s,s)
a=m.M
R=m.ExcPending
if R==0{t=0
w=t
x=r
y=q
z=t
goto i
}
a:return
h:T= *_i32(a,uint32(k))
g=T
goto c
f:if uint32(b)<=uint32(l){goto e
}
C=g+20
i=l
c=q
n:D=i+5
if uint32(b)<=uint32(D){f=c
goto b
}
d=i+C
Y=int32(*_u8(a,uint32(d)))
if Y!=28{f=c
goto b
}
Z=int32(*_u8(a,uint32(d+2)))
aa=int32(*_u8(a,uint32(d+1)))
E=int32(*_i8(a,uint32(d+3)))
if E<0{goto o
}
H=E<<8
n=D
I=4
p:ae=int32(*_u8(a,uint32(I+d)))
o=ae|H
if uint32(b)<uint32(o){f=c
goto b
}
p=o+n
if uint32(b)<uint32(p){f=c
goto b
}
*_i32(a,uint32(e)+4)=Z
*_i32(a,uint32(e))=aa
J=16
af=Fn11088(m,e+J,J,9090974,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if c!=0{goto q
}
K=Fn13254(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=K
L=K
r:N=e+16
aj=Fn37997(m,N)
a=m.M
j=Fn13295(m,L,N,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=int32(*_u8(a,uint32(j)+8))
if al==1{goto s
}
t:Fn11572(m,j,n+C,o)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
O=c+1
if uint32(p)<uint32(b){i=p
c=O
goto n
}
f=O
b:if f!=0{goto d
}
goto e
j:l=0
goto f
l:X=int32(*_u8(a,uint32(A+21)))
if uint32((X-1)&255)<2{l=h
goto f
}
goto m
o:F=i+9
if uint32(b)<=uint32(F){f=c
goto b
}
ab=int32(*_u8(a,uint32(d+6)))
ac=int32(*_u8(a,uint32(d+5)))
ad=int32(*_u8(a,uint32(d+7)))
G=8
H=ab<<16|ac<<24|ad<<(uint(G)%32)
n=F
I=G
goto p
q:ah= *_i32(a,uint32(l1))
L=ah
goto r
s:am=Fn13254(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(j)+8)=775
*_i32(a,uint32(j))=am
goto t
}
func Fn9300(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,b,g,B,k,C,D,E,p,F,q,r,G,H,h,c int32
var I,J,K,L,s,t,N,l,O,P,n,u,d,f,Q,v int32
var R,S,T,U,i,V,w,j,x,W int32
var y,X,e,z,o int64
A=m.G0
b=A-32
m.G0=b
g= *_i32(a,uint32(l1))
B=int32(*_u8(a,uint32(l1)+8))
if B==6{h=l1
c=g
goto b
}
*_i32(a,uint32(b)+16)=g
k= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=k
C= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=C
if k&65280!=0{goto g
}
p=k
h:if p&255==6{goto i
}
q=b+16
r=Fn11532(m,q,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if r!=0{h=q
c=r
goto b
}
Fn11508(m,1,4,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
x=b+16
j:Fn13803(m,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
k:m.G0=b+32
return
b:I=int32(*_u8(a,uint32(l2)+8))
if I==4{goto l
}
J=Fn11527(m,l2,b+8,2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto m
}
X= *_i64(a,uint32(b)+8)
e=X
n:if e<0{goto o
}
t= *_i32(a,uint32(c)+16)
if uint64(e)<=uint64(base.I64_extend_i32_u(t)){l=t
o=e
goto d
}
N= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(l0))=N
j=6
c: *_i32(a,uint32(l0)+8)=j
p:if h!=b+16{goto k
}
x=h
goto j
g:D= *_i32(a,uint32(g))
*_i32(a,uint32(g))=D+1
E=int32(*_u8(a,uint32(b)+24))
p=E
goto h
i:F= *_i32(a,uint32(b)+16)
h=b+16
c=F
goto b
a:return
l:y= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+8)=y
e=y
goto n
m:Fn11508(m,2,0,l2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto p
q:n=base.I32_wrap_i64(o)
u=c+n+20
d=l-n
if 2<=uint32(d){goto r
}
if l==n{goto s
}
T=int32(*_u8(a,uint32(u)))
U= *_i32(a,uint32(T<<2)+uint32(_consts[66]))
i=U
e: *_i32(a,uint32(l0))=i
V=int32(*_u8(a,uint32(i)+4))
if V&64!=0{goto t
}
w=262
u:j=w
goto c
f: *_i32(a,uint32(l0))=c
O=int32(*_u8(a,uint32(c)+4))
if O&64!=0{j=6
goto c
}
P= *_i32(a,uint32(c))
*_i32(a,uint32(c))=P+1
j=262
goto c
d:if o!=0{goto q
}
goto f
o:s= *_i32(a,uint32(c)+16)
z=base.I64_extend_i32_u(s)
if uint64(z)<uint64(0-e){goto f
}
l=s
o=e+z
goto d
r:f=Fn11465(m,d,1,24)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
v=f+20
if d!=0{goto v
}
w:R=0
*_u8(a,uint32(v+d))=uint8(R)
i=f
goto e
v:base.MemoryCopy(m,v,u,d)
goto w
s:S= *(*int32)(unsafe.Add(a,_consts[2]))
i=S
goto e
t:w=6
goto u
}
func Fn9322(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var u,i,c,v,q,w,j,l,b,e,x,y,n,z,A,B int32
var C,D,E,F,r,o,G,H,I,d,s,p,J,f,K,L int32
var h,N,O,g,P,t,Q,R,k int32
u=m.G0
i=u-256
m.G0=i
c=Fn11465(m,4,l1,24)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
q=l1<<2
*_i32(a,uint32(c)+16)=q
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
Fn9251(m,l2,l3,i)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
j=c+20
if l1!=0{goto e
}
p=j
f:J=0
*_u8(a,uint32(p))=uint8(J)
f=p-j
if uint32(q)<=uint32(f){goto g
}
K=int32(*_u8(a,uint32(c)+4))
if K&64!=0{goto d
}
L= *_i32(a,uint32(c))
if L!=1{goto d
}
h=Fn11467(m,c,1,f,24)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+16)=f
O= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=O& -513
k=h
c:m.G0=i+256
return k
b:return 0
e:l=l0
b=j
h:e=int32(*_u8(a,uint32(l)))
x=int32(*_u8(a,uint32(i+e)))
if x!=0{goto i
}
n=b
j: *_u8(a,uint32(n))=uint8(e)
d=n+1
a:s=l+1
if uint32(s)<uint32(l0+l1){l=s
b=d
goto h
}
p=d
goto f
k:switch e-7{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
default:}
r=7
o=48
G=e&r|o
*_u8(a,uint32(b)+3)=uint8(G)
H=int32(uint32(e)>>6)|o
*_u8(a,uint32(b)+1)=uint8(H)
I=int32(uint32(e)>>3)&r|o
*_u8(a,uint32(b)+2)=uint8(I)
d=b+4
goto a
i:y=92
*_u8(a,uint32(b))=uint8(y)
if uint32((e-127)&255)<=160{goto k
}
n=b+1
goto j
q:F=102
*_u8(a,uint32(b)+1)=uint8(F)
d=b+2
goto a
m:E=98
*_u8(a,uint32(b)+1)=uint8(E)
d=b+2
goto a
p:D=118
*_u8(a,uint32(b)+1)=uint8(D)
d=b+2
goto a
l:C=97
*_u8(a,uint32(b)+1)=uint8(C)
d=b+2
goto a
r:B=114
*_u8(a,uint32(b)+1)=uint8(B)
d=b+2
goto a
n:A=116
*_u8(a,uint32(b)+1)=uint8(A)
d=b+2
goto a
o:z=110
*_u8(a,uint32(b)+1)=uint8(z)
d=b+2
goto a
g:k=c
goto c
d:g=Fn11462(m,(f+28)&-8)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
t=f+1
if t!=0{goto s
}
t:Q=int32(*_u8(a,uint32(c)+4))
if Q&64!=0{k=g
goto c
}
R= *_i32(a,uint32(c))
*_i32(a,uint32(c))=R-1
k=g
goto c
s:base.MemoryCopy(m,g+20,j,t)
goto t
}
func Fn9339(m*base.Module,l0 int64,l1 int32)int32{a:=m.M
var u,N,v,w,O,b,x,y,i,z,d,P,c,Q,R,f int32
var S,T,A,U,V,W,X,j,k,l,B,C,D,n,E,o int32
var Y,Z,aa,ab,e,ac,F,ad,ae,p,q,r,G,H,I,s int32
var J,t,af,ag,g,h,ah,K,ai,L int32
u= *_i32(a,uint32(l1)+16)
if u==1{goto j
}
if uint32(u)<255{b=l1
goto d
}
w=0
Fn10898(m,w,2,8841526,w)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return 0
d:x=0
y=base.I32_wrap_i64(l0)
i=b+20
if b!=0{goto k
}
z=x
l:d=Fn14212(m,y,z)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if d!=0{goto m
}
L=x
n:return L
j:N=int32(*_u8(a,uint32(l1)+20))
if N!=48{goto o
}
v=0
p:b=v
goto d
o:v=l1
goto p
a:return 0
k:z=i
goto l
m:if b==0{goto b
}
c=Fn37997(m,d)
a=m.M
Q=1
*(*uint8)(unsafe.Add(a,_consts[67]))=uint8(Q)
if 6<uint64(l0){goto e
}
switch y-1{case 0,1,2,3,4:goto e
default:}
Fn13705(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[68]))
if f==0{goto c
}
S=int32(*_u8(a,uint32(f)+4))
if S&64!=0{goto c
}
T= *_i32(a,uint32(f))
A=T-1
*_i32(a,uint32(f))=A
if A!=0{goto c
}
Fn11415(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c:if c!=1{goto f
}
V=int32(*_u8(a,uint32(d)))
if V!=67{goto f
}
*(*int32)(unsafe.Add(a,_consts[68]))=0
W= *(*int32)(unsafe.Add(a,_consts[69]))
return W
b:g=Fn37997(m,d)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
K=h+20
if g!=0{goto q
}
r:ai=0
*_u8(a,uint32(g+K))=uint8(ai)
L=h
goto n
e:ae= *_i32(a,uint32(b)+16)
if ae!=c{goto b
}
p=0
if c==p{t=p
goto g
}
q=i
r=d
G=c
s:H=int32(*_u8(a,uint32(q)))
I=int32(*_u8(a,uint32(r)))
if H==I{goto t
}
t=H-I
g:if t!=0{goto b
}
af=int32(*_u8(a,uint32(b)+4))
if af&64!=0{goto u
}
ag= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ag+1
return b
f:X= *_i32(a,uint32(b)+16)
if X!=c{goto h
}
j=0
if c==j{o=j
goto i
}
k=i
l=d
B=c
v:C=int32(*_u8(a,uint32(k)))
D=int32(*_u8(a,uint32(l)))
if C==D{goto w
}
o=C-D
i:if o!=0{goto h
}
Y=int32(*_u8(a,uint32(b)+4))
if Y&64==0{goto x
}
y: *(*int32)(unsafe.Add(a,_consts[68]))=b
aa=int32(*_u8(a,uint32(b)+4))
if aa&64!=0{goto z
}
ab= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ab+1
return b
h:e=Fn11462(m,(c+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(e)+16)=c
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+4)=22
F=e+20
if c!=0{goto A
}
B: *(*int32)(unsafe.Add(a,_consts[68]))=e
ad=0
*_u8(a,uint32(c+F))=uint8(ad)
*_i32(a,uint32(e))=2
return e
w:n=1
E=B-n
if E!=0{k=k+n
l=l+n
B=E
goto v
}
o=j
goto i
x:Z= *_i32(a,uint32(b))
*_i32(a,uint32(b))=Z+1
goto y
z:return b
A:base.MemoryCopy(m,F,d,c)
goto B
t:s=1
J=G-s
if J!=0{q=q+s
r=r+s
G=J
goto s
}
t=p
goto g
u:return b
q:base.MemoryCopy(m,K,d,g)
goto r
}
func Fn9685(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,b,k,l,t,u,v,w,x,y,n,z,A,B,C,D int32
var E,F,G,H,I,J,K,L,N,O,P,Q,c,o,e,f int32
var g,R,h,p,i,d,q,S,T,U,V,j,W,X,Y,Z int32
var aa,ab,r int32
var ac int64
_,_,_,_,_,_=x,D,G,P,U,Z
s=m.G0
b=s-176
m.G0=b
k=b+92
base.MemoryFill(m,k,int32(0),int32(84))
l=Fn9781(m,k,l0,l0+l1,23633176)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if l!=0{goto e
}
if l2!=0{goto f
}
g:J=Fn9771(m,b+92,23633176)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto h
}
c= *_i32(a,uint32(b)+132)
if c==0{goto c
}
o= *_i32(a,uint32(b)+136)
if o==0{goto c
}
e=o-c
switch e{case 0:goto c
case 1:i=c
d=e
goto d
default:}
f=c
g=e
i:R=int32(*_u8(a,uint32(f)))
if R!=48{goto j
}
h=1
p=g-h
if uint32(h)<uint32(p){f=f+h
g=p
goto i
}
i=c+e-1
d=1
d:if d!=0{goto k
}
l:q=0
*_u8(a,uint32(d+b))=uint8(q)
ac=Fn37978(m,b,q,10)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if 0<=ac{goto c
}
m:if l4!=0{goto b
}
T= *(*int32)(unsafe.Add(a,_consts[70]))
U=Fn11970(m,T,8961108,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:Fn9780(m,b+92,23633176)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
r=0
n:m.G0=b+176
return r
o:Y= *(*int32)(unsafe.Add(a,_consts[71]))
Z=Fn11970(m,Y,9271142,0)
a=m.M
aa=m.ExcPending
if aa==0{goto b
}
a:return 0
e:u= *(*int32)(unsafe.Add(a,_consts[3]))
if u!=0{goto p
}
if l4!=0{goto b
}
if l!=1{goto o
}
w= *(*int32)(unsafe.Add(a,_consts[70]))
x=Fn11970(m,w,9057375,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
p:Fn11491(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
f:base.MemoryFill(m,b,int32(0),int32(84))
n=Fn9791(m,b,b+92,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if n!=0{goto q
}
Fn9780(m,b+92,23633176)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
base.MemoryCopy(m,b+92,b,int32(84))
goto g
q:A= *(*int32)(unsafe.Add(a,_consts[3]))
if A!=0{goto r
}
if l4!=0{goto b
}
if n==5{goto s
}
F= *(*int32)(unsafe.Add(a,_consts[71]))
G=Fn11970(m,F,9270893,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
r:Fn11491(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
s:C= *(*int32)(unsafe.Add(a,_consts[70]))
D=Fn11970(m,C,8886338,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
h:L= *(*int32)(unsafe.Add(a,_consts[3]))
if L!=0{goto t
}
if l4!=0{goto b
}
O= *(*int32)(unsafe.Add(a,_consts[71]))
P=Fn11970(m,O,9271142,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
t:Fn11491(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
c:j=Fn11470(m,1,176)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=0
*_u8(a,uint32(j)+172)=uint8(X)
base.MemoryCopy(m,j,b+92,int32(84))
r=j
goto n
j:if 20<uint32(g){goto m
}
i=f
d=g
goto d
k:base.MemoryCopy(m,b,i,d)
goto l
}
func Fn10354(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,r,e,K,L,N,s,O,P,Q,R,b,t,S,u,T int32
var h,v,U,V,l,c,W,X,n,d,Y,o,Z,w,aa,x int32
var ab,i,y,ac,ad,j,ae,p,af,ag,z,ah,ai,aj,A,ak int32
var B,al,f,C,am,an,q,k,ao,ap,D,aq,E,F,G,ar int32
var H,g,I int32
_=W
J=m.G0
r=16
e=J-r
m.G0=e
K= *_i32(a,uint32(l0)+28)
L=int32(*_u8(a,uint32(l0)+24))
N= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(e)+4)=N
*_i32(a,uint32(e))=e+12
if L==8{goto h
}
s=0
i:O=Fn11539(m,K,s,9242667,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O== -1{goto f
}
Q= *_i32(a,uint32(e)+12)
R= *_i32(a,uint32(Q))
b= *_i32(a,uint32(R-8))
if b==0{goto j
}
u=0
T=m.G0
h=T-16
m.G0=h
if b!=0{goto k
}
*_i32(a,uint32(h))=9831303
c=0
W=Fn15158(m,c,c,c,c,c,25,1,3,c,c,c,c,c,8635152,h)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:g= -1
c:m.G0=h+16
if g== -1{goto l
}
I=3
m: *_i32(a,uint32(l1)+8)=I
f:m.G0=e+16
return
h:s=l0+r
goto i
a:return
j:t=0
Fn13876(m,t,8520852,t)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto f
g:g=H+E
goto c
e:ao= *_i32(a,uint32(b)+16)
if ao==0{goto n
}
E=k
o:F= *_i32(a,uint32(b))
if F==0{goto p
}
G=Fn15551(m,F)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<=G{H=G
goto g
}
goto b
q:n=l
d=u
r:if n==0{goto s
}
Y= *_i32(a,uint32(n)+8)
o=Y
t:if o==0{k=d
goto e
}
Z= *_i32(a,uint32(o)+4)
switch Z-1{case 0,1,2:goto u
case 3,4:goto v
case 5:goto w
case 6,7,8,9,10,11,12,13,14:goto x
case 15:goto y
default:f=d
}
d:C= *_i32(a,uint32(b)+4)
if C==0{goto z
}
am= *_i32(a,uint32(C))
an= *_i32(a,uint32(am))
q=an
A:if q!=0{n=q
d=f
goto r
}
k=f
goto e
k:v= *_i32(a,uint32(b)+4)
if v==0{goto B
}
U= *_i32(a,uint32(v))
V= *_i32(a,uint32(U))
l=V
C:if l!=0{goto q
}
k=u
goto e
B:l=0
goto C
s:o=0
goto t
y:B=Fn16092(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if B<0{goto b
}
f=B+d
goto d
x:A=Fn16091(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if A<0{goto b
}
f=A+d
goto d
w:i= -1
y= *_i32(a,uint32(b)+4)
if y==0{goto D
}
ac= *_i32(a,uint32(y))
ad= *_i32(a,uint32(ac))
j=ad
E:if j==0{g=i
goto c
}
if j==0{goto F
}
ae= *_i32(a,uint32(j)+8)
p=ae
G:if p==0{g=i
goto c
}
af= *_i32(a,uint32(p)+4)
if af!=6{g=i
goto c
}
ag= *_i32(a,uint32(b))
z=Fn15573(m,ag,9357596)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if z<0{g=i
goto c
}
ai= *_i32(a,uint32(b)+4)
Fn15479(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
f=d+z
goto d
v:x=Fn16090(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if x<0{goto b
}
f=x+d
goto d
u:w=Fn16089(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if w<0{goto b
}
f=w+d
goto d
D:j=0
goto E
F:p=0
goto G
z:q=0
goto A
n:ap= *_i32(a,uint32(b))
D=Fn15573(m,ap,9843598)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if D<0{goto b
}
E=D+k
goto o
p:H=0
goto g
l:I=2
goto m
}
func Fn10739(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,N,O,f,c,p,h,q,P,Q,R,S,T,r,U,V int32
var W,s,e,t,u,v,i,w,x,X,y,Y,Z,aa,j,z int32
var ab,A,ac,ad,ae,k,B,l,C,af,ag,ah,g,D,d,E int32
var ai,F,aj,ak,al,G,am,an,n,H,I,o,ao,J,ap,aq int32
var b,K,ar int32
L=m.G0
N=m.G4
if L-N<65536{goto e
}
O=m.G0
m.G0=O-32
f=1
if l0==0{b=f
goto a
}
c= *_i32(a,uint32(l0))
if c==0{b=f
goto a
}
p= *_i32(a,uint32(c))
if p==0{b=f
goto a
}
h= *_i32(a,uint32(c)+88)
q= *_i32(a,uint32(h)+556)
P= *_i32(a,uint32(c)+24)
if P==0{goto f
}
S= *_i32(a,uint32(q))
m.T0[S].(func(*base.Module,int32))(m,h)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
r= *_i32(a,uint32(p)+136)
U= *_i32(a,uint32(r)+556)
V= *_i32(a,uint32(U))
m.T0[V].(func(*base.Module,int32))(m,r)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
s= *_i32(a,uint32(c)+32)
if s!=0{goto g
}
l=0
if l1==l{b=l
goto a
}
C=l
h:af= *_i32(a,uint32(l0)+4)
ag= *_i32(a,uint32(af)+140)
m.T0[ag].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
b=C
a:K=b
i:ar=m.G0
m.G0=ar+32
return K
e:base.Wasm_trap_unreachable()
for{}
c:D=0
if g!=1{goto j
}
I=D
k:o=l1+I*24
ao=int32(*_u8(a,uint32(o)+9))
if ao!=0{goto l
}
m:aq=1
*_u8(a,uint32(o)+16)=uint8(aq)
K=0
goto i
d: *_i32(a,uint32(c)+48)=l1
g=s
goto c
f:Q= *_i32(a,uint32(q)+4)
m.T0[Q].(func(*base.Module,int32,int32,int32,int32))(m,h,2030,9431854,9052991)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if l1!=0{C=f
goto h
}
b=f
goto a
b:return 0
g:if l1==0{b=f
goto a
}
e= *_i32(a,uint32(l0))
if e==0{goto d
}
t= *_i32(a,uint32(e)+48)
if t==0{goto d
}
u= *_i32(a,uint32(e)+32)
if u!=0{goto n
}
A=t
o:ac= *_i32(a,uint32(l0)+4)
ad= *_i32(a,uint32(ac)+140)
m.T0[ad].(func(*base.Module,int32,int32))(m,l0,A)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
k=0
*_i32(a,uint32(e)+48)=k
*_i32(a,uint32(c)+48)=l1
B= *_i32(a,uint32(c)+32)
if B==k{b=k
goto a
}
g=B
goto c
n:v=0
i=v
w=v
x=u
p:X= *_i32(a,uint32(e)+48)
y=X+i
Y=int32(*_u8(a,uint32(y+16)))
if Y==1{goto q
}
j=x
r:z=w+1
if uint32(z)<uint32(j){i=i+24
w=z
x=j
goto p
}
ab= *_i32(a,uint32(e)+48)
A=ab
goto o
q:Fn13803(m,y)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *_i32(a,uint32(e)+32)
j=aa
goto r
j:d=l1
E=D
s:ai=int32(*_u8(a,uint32(d+9)))
if ai!=0{goto t
}
u:ak=1
*_u8(a,uint32(d+16))=uint8(ak)
al=int32(*_u8(a,uint32(d+33)))
if al!=0{goto v
}
w:an=1
*_u8(a,uint32(d+40))=uint8(an)
n=E+2
if g&-2!=n{d=d+48
E=n
goto s
}
H=0
if g&1==H{b=H
goto a
}
I=n
goto k
t:F= *_i32(a,uint32(d))
aj= *_i32(a,uint32(F))
*_i32(a,uint32(F))=aj+1
goto u
v:G= *_i32(a,uint32(d+24))
am= *_i32(a,uint32(G))
*_i32(a,uint32(G))=am+1
goto w
l:J= *_i32(a,uint32(o))
ap= *_i32(a,uint32(J))
*_i32(a,uint32(J))=ap+1
goto m
}
func Fn11326(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,x,f,y,g,z,A,d,B,h,C,D,i,E,j int32
var F,G,k,H,I,J,l,K,n,L,N,o,p,O,P,q int32
var Q,R,S,T,U,r,V,s,W,X,e,Y,t,Z,u,aa int32
var ab,ac,ad,ae,af,ag,v,ah,w,ai,aj int32
b=int32(*_u8(a,uint32(l0)+8))
if b==254{goto b
}
c=int32(*_u8(a,uint32(l1)+8))
if c==255{goto b
}
if b==255{goto k
}
if c==254{goto l
}
k=253
if base.B2i32(b!=k)&base.B2i32(c!=k)==0{goto m
}
o=252
if base.B2i32(b!=o)&base.B2i32(c!=o)==0{goto n
}
ac=Fn11329(m,l0,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto b
}
ae=Fn11328(m,l0,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!= -1{goto b
}
ag=int32(*_u8(a,uint32(l0)+9))
if ag==0{goto c
}
v= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(v))
w=ah-1
*_i32(a,uint32(v))=w
if w!=0{goto c
}
ai= *_i32(a,uint32(l0))
Fn13802(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c: *_i32(a,uint32(l0)+8)=254
b:return
k:x=int32(*_u8(a,uint32(l0)+9))
if x==0{goto d
}
f= *_i32(a,uint32(l0))
y= *_i32(a,uint32(f))
g=y-1
*_i32(a,uint32(f))=g
if g!=0{goto d
}
z= *_i32(a,uint32(l0))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d:d= *_i32(a,uint32(l1))
B= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=h
*_i32(a,uint32(l0)+4)=B
*_i32(a,uint32(l0))=d
if h&65280==0{goto b
}
C= *_i32(a,uint32(d))
*_i32(a,uint32(d))=C+1
return
a:return
l:D=int32(*_u8(a,uint32(l0)+9))
if D==0{goto e
}
i= *_i32(a,uint32(l0))
E= *_i32(a,uint32(i))
j=E-1
*_i32(a,uint32(i))=j
if j!=0{goto e
}
F= *_i32(a,uint32(l0))
Fn13802(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e: *_i32(a,uint32(l0)+8)=254
return
m:H=Fn11328(m,l0,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!= -1{goto b
}
J=int32(*_u8(a,uint32(l0)+9))
if J==0{goto f
}
l= *_i32(a,uint32(l0))
K= *_i32(a,uint32(l))
n=K-1
*_i32(a,uint32(l))=n
if n!=0{goto f
}
L= *_i32(a,uint32(l0))
Fn13802(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f: *_i32(a,uint32(l0)+8)=254
return
n:if l2==0{goto o
}
g:Y=int32(*_u8(a,uint32(l0)+9))
if Y==0{goto h
}
t= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(t))
u=Z-1
*_i32(a,uint32(t))=u
if u!=0{goto h
}
aa= *_i32(a,uint32(l0))
Fn13802(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
h: *_i32(a,uint32(l0)+8)=254
return
o:p= -1
O=int32(*_u8(a,uint32(l0)+8))
if O!=252{e=p
goto i
}
P=int32(*_u8(a,uint32(l1)+8))
if P!=252{e=p
goto i
}
q=Fn13254(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(l1))
Fn11330(m,q,R,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=int32(*_u8(a,uint32(l0)+9))
if U==0{goto j
}
r= *_i32(a,uint32(l0))
V= *_i32(a,uint32(r))
s=V-1
*_i32(a,uint32(r))=s
if s!=0{goto j
}
W= *_i32(a,uint32(l0))
Fn13802(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
j: *_i32(a,uint32(l0)+8)=508
*_i32(a,uint32(l0))=q
e=0
i:if e!= -1{goto b
}
goto g
goto g
}
func Fn11383(m*base.Module,l0 int32)int32{a:=m.M
var F,e,G,f,H,I,J,g,h,i,j,d int32
var K,L,N,O,P,Q,R,S,k,b,l,n,o,p,q,r int64
var s,t,u,c,v,w,x,y,z,A,B,C,D,E int64
F= *_i32(a,uint32(l0)+16)
switch F-7{case 0:goto c
default:d=0
case 4:goto d
case 5:goto e
case 6:goto f
case 9:goto g
}
a:return d
b:return 0
h:k=7382928537225225588
b= *_i64(a,uint32(l0)+20)
l=56
n=65280
o=40
p=16711680
q=24
r=4278190080
s=8
t=b<<(uint(l)%64)|b&n<<(uint(o)%64)|(b&p<<(uint(q)%64)|b&r<<(uint(s)%64))|(int64(uint64(b)>>(uint(s)%64))&r|int64(uint64(b)>>(uint(q)%64))&p|(int64(uint64(b)>>(uint(o)%64))&n|int64(uint64(b)>>(uint(l)%64))))
if t==k{goto i
}
D=t
E=k
j:if uint64(D)<uint64(E){goto k
}
h=1
l:i=h
m:if i!=0{goto n
}
j=4
o:d=j
goto a
e:R= *_i64(a,uint32(l0)+20)
S=int64(*_u32(a,uint32(l0+28)))
if R^8387223540435154278|(S^1735549279)==0{goto p
}
g=0
q:return g
f:P= *_i64(a,uint32(l0)+20)
Q= *_i64(a,uint32(l0+25))
if P^7887331678378423654|(Q^8315740999501313390)!=0{goto h
}
return 4
d:N= *_i64(a,uint32(l0)+20)
O= *_i64(a,uint32(l0+23))
return base.B2i32(N^7162263159186809444|(O^7310597164893758815)==0)
g:K= *_i64(a,uint32(l0)+20)
L= *_i64(a,uint32(l0+28))
if K^7594869303379518823|(L^8318818622741177710)!=0{goto b
}
return 1
c:e=1
G= *_i32(a,uint32(l0)+20)
f=l0+23
H= *_i32(a,uint32(f))
if G^1920235621|(H^1952670066)==0{d=e
goto a
}
I= *_i32(a,uint32(l0)+20)
J= *_i32(a,uint32(f))
if I^1886220131|(J^1952670064)==0{d=e
goto a
}
goto b
p:g=4
goto q
i:u=7450489111559956339
c= *_i64(a,uint32(l0+25))
v=56
w=65280
x=40
y=16711680
z=24
A=4278190080
B=8
C=c<<(uint(v)%64)|c&w<<(uint(x)%64)|(c&y<<(uint(z)%64)|c&A<<(uint(B)%64))|(int64(uint64(c)>>(uint(B)%64))&A|int64(uint64(c)>>(uint(z)%64))&y|(int64(uint64(c)>>(uint(x)%64))&w|int64(uint64(c)>>(uint(v)%64))))
if C==u{i=0
goto m
}
D=C
E=u
goto j
k:h= -1
goto l
n:j=0
goto o
}
func Fn11851(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,w,x,g,f,l,y,n,h,z,A,d,B,C,D,i int32
var o,j,E,F,e,G,H,p,q,I,J,K,L,N,O,k int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,b int32
var ab,ac,r,ad,ae,s,af,ag,t float64
var ah,ai,u,aj,ak,v int64
c=0
if base.B2i32(l0!=53)&base.B2i32(l0!=8)==c{goto g
}
if 12<uint32(l0){b=c
goto a
}
if int32(1)<<(uint(l0)%32)&7934==0{b=c
goto a
}
g=int32(*_u8(a,uint32(l1)+8))
if g!=7{goto h
}
if l0!=1{goto c
}
y=int32(*_u8(a,uint32(l2)+8))
if y!=7{goto c
}
b=c
a:return b
d:return 0
c:b=1
goto a
g:w=int32(*_u8(a,uint32(l1)+8))
if w==7{goto c
}
x=int32(*_u8(a,uint32(l2)+8))
return base.B2i32(x==7)
e:if i==6{goto i
}
j:p=l0&14
if base.B2i32(p!=6)&base.B2i32(2<uint32(l))==0{goto k
}
l:switch l0-4{case 0:goto m
case 1:goto n
default:case 8:goto o
}
if p!=6{goto d
}
Z=int32(*_u8(a,uint32(l2)+8))
if Z==4{goto p
}
ak=Fn13641(m,l2,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
v=ak
q:if 0<=v{goto d
}
goto c
f:n=1
h= *_i32(a,uint32(l1))
z=int32(*_i8(a,uint32(h)+20))
if 57<z{b=n
goto a
}
A= *_i32(a,uint32(h)+16)
d=0
B=Fn13637(m,h+20,A,d,d,d,d,d)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B==0{b=n
goto a
}
D=int32(*_u8(a,uint32(l2)+8))
i=D
goto e
r:if g!=6{i=f
goto e
}
goto f
h:f=int32(*_u8(a,uint32(l2)+8))
if f==7{goto c
}
l=l0-9
if 2<uint32(l){goto r
}
if g!=6{i=f
goto e
}
if f!=6{goto f
}
b=c
goto a
b:return 0
i:o=1
j= *_i32(a,uint32(l2))
E=int32(*_i8(a,uint32(j)+20))
if 57<E{b=o
goto a
}
F= *_i32(a,uint32(j)+16)
e=0
G=Fn13637(m,j+20,F,e,e,e,e,e)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G==0{b=o
goto a
}
goto j
k:q=1
I=Fn11850(m,l1)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if I==0{b=q
goto a
}
K=Fn11850(m,l2)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if K==0{b=q
goto a
}
goto l
o:V=int32(*_u8(a,uint32(l1)+8))
if V==5{goto s
}
ae=Fn13654(m,l1)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
s=ae
t:if base.F64_ne(s,float64(0))!=0{goto d
}
X=int32(*_u8(a,uint32(l2)+8))
if X==5{goto u
}
ag=Fn13654(m,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
t=ag
v:if base.F64_lt(t,float64(0))==0{goto d
}
goto c
n:k=1
P=Fn11850(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P==0{b=k
goto a
}
R=Fn11850(m,l2)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R==0{b=k
goto a
}
T=int32(*_u8(a,uint32(l2)+8))
if T==4{goto w
}
ai=Fn13641(m,l2,0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
u=ai
x:if u==0{b=k
goto a
}
goto d
m:N=int32(*_u8(a,uint32(l2)+8))
if N==5{goto y
}
ac=Fn13654(m,l2)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
r=ac
z:if base.F64_ne(r,float64(0))!=0{goto d
}
goto c
y:ab= *_f64(a,uint32(l2))
r=ab
goto z
w:ah= *_i64(a,uint32(l2))
u=ah
goto x
s:ad= *_f64(a,uint32(l1))
s=ad
goto t
u:af= *_f64(a,uint32(l2))
t=af
goto v
p:aj= *_i64(a,uint32(l2))
v=aj
goto q
}
func Fn12314(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,N,O,P,Q,f,k,l,R,d,n,o,p,S,q,r int32
var s,t,u,T,U,g,v,V,w,x,W,X,y,Y,Z,h int32
var aa,ab,ac,b,z,ad,ae,A,af,ag,ah,B,ai,aj,c,C int32
var D,E,ak,i,F,al,e,am,G,H,I,an,j,ao,J,ap int32
var K,aq,ar,as,at int32
var au int64
L=m.G0
N=m.G4
if L-N<65536{goto g
}
O=m.G0
m.G0=O-32
*_i32(a,uint32(l0))=l1
P= *_i32(a,uint32(l1)+32)
Q= *_i32(a,uint32(l1)+4)
f=l0+Q
k=int32(*_u8(a,uint32(f)+8))
if k==12{goto h
}
d=f
n=k
i:o=n&255
if o!=8{goto j
}
q=d
k:r= *_i32(a,uint32(q))
s= *_i32(a,uint32(l1)+8)
t=l0+s
u=int32(*_u8(a,uint32(t)+8))
if u==0{goto l
}
g=t
v=u
m:if v&255!=6{goto n
}
V= *_i32(a,uint32(g))
b=0
z=V
o:ad= *_i32(a,uint32(r)+20)
ae= *_i32(a,uint32(ad)+24)
A=m.T0[ae].(func(*base.Module,int32,int32,int32,int32)int32)(m,r,z,P,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if b==0{goto c
}
ag=int32(*_u8(a,uint32(b)+4))
if ag&64!=0{goto c
}
ah= *_i32(a,uint32(b))
B=ah-1
*_i32(a,uint32(b))=B
if B!=0{goto c
}
Fn11415(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c:aj=int32(*_u8(a,uint32(l1)+27))
if aj==0{goto b
}
if A==0{goto b
}
c=A
p:C= *_i32(a,uint32(c)+8)
if C&65280==0{e=c
goto d
}
if C&255==10{goto q
}
i=c
r:F= *_i32(a,uint32(i))
al= *_i32(a,uint32(F))
*_i32(a,uint32(F))=al+1
e=i
d:am= *_i32(a,uint32(e)+8)
G= *_i32(a,uint32(l1)+12)
au= *_i64(a,uint32(e))
*_i64(a,uint32(l0+G))=au
H=am
I=G
s: *_i32(a,uint32(l0+I)+8)=H
b:an= *_i32(a,uint32(l1)+4)
j=l0+an
ao=int32(*_u8(a,uint32(j)+9))
if ao==0{goto e
}
J= *_i32(a,uint32(j))
ap= *_i32(a,uint32(J))
K=ap-1
*_i32(a,uint32(J))=K
if K!=0{goto e
}
aq= *_i32(a,uint32(j))
Fn13802(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
e:as= *_i32(a,uint32(l0))
at=m.G0
m.G0=at+32
return as+56
g:base.Wasm_trap_unreachable()
for{}
n:h=Fn13649(m,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if h!=0{b=h
z=h
goto o
}
ab=int32(*_u8(a,uint32(l1)+27))
if ab&6==0{goto b
}
ac= *_i32(a,uint32(l1)+12)
H=0
I=ac
goto s
f:w= *_i32(a,uint32(l1)+8)
x=l0+w
W=int32(*_u8(a,uint32(x)+8))
if W!=0{goto t
}
Fn12090(m,w,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
y=28089048
u:Fn12307(m,d,y,l1,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=int32(*_u8(a,uint32(l1)+27))
if Z==0{goto b
}
c=28089048
goto p
h:l= *_i32(a,uint32(f))
R=int32(*_u8(a,uint32(l)+8))
d=l
n=R
goto i
j:if o!=10{goto f
}
p= *_i32(a,uint32(d))
S=int32(*_u8(a,uint32(p)+16))
if S!=8{goto f
}
q=p+8
goto k
l:Fn12090(m,s,l0)
a=m.M
T=m.ExcPending
if T==0{U=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
g=28089048
v=U
goto m
}
a:return 0
t:y=x
goto u
q:D= *_i32(a,uint32(c))
E=D+8
ak=int32(*_u8(a,uint32(D)+17))
if ak==0{e=E
goto d
}
i=E
goto r
}
func Fn12401(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var C,D,E,F,G,g,t,b,h,H,i,j,I,o,p,c int32
var J,K,L,N,O,d,P,Q,R,u,S,k,v,T,U,l int32
var q,w,r,V,W,e,s,x,y,X,Y,f,n,z,A,B int32
var Z int64
C= *_i32(a,uint32(l4)+12)
D= *_i32(a,uint32(C)+4)
E=Fn12094(m,l0,l2,int32(uint32(D)>>31),0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto e
}
B=28089048
f:return B
a:return 0
e:G=int32(*_u8(a,uint32(l1)+8))
if G!=10{goto b
}
g= *_i32(a,uint32(l1))
t= *_i32(a,uint32(g)+24)
if t&1==0{goto g
}
b=t& -2
h= *_i32(a,uint32(b))
if h==1{goto h
}
i=b+8
if h==0{p=i
goto c
}
j=i
i:I= *_i32(a,uint32(j))
if I==l0{p=j
goto c
}
o=j+4
if uint32(o)<uint32(i+h<<2){j=o
goto i
}
p=o
c:c=h-1
*_i32(a,uint32(b))=c
J= *_i32(a,uint32(i+c<<2))
*_i32(a,uint32(p))=J
if uint32(c)<4{goto b
}
K= *_i32(a,uint32(b)+4)
if K!=c<<2{goto b
}
*_i32(a,uint32(b)+4)=c<<1
L=Fn11463(m,b,c<<3+8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(g)+24)=L|1
b:O=int32(*_u8(a,uint32(l2)+8))
if O!=10{goto j
}
if l1==l2{goto k
}
u= *_i32(a,uint32(l2))
S= *_i32(a,uint32(u))
k=u
v=S+1
l: *_i32(a,uint32(k))=v
T=int32(*_u8(a,uint32(l1)+9))
if T!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=778
*_i32(a,uint32(l1))=k
l=k
o:q= *_i32(a,uint32(l)+24)
if q!=0{goto p
}
A=l0
q: *_i32(a,uint32(l)+24)=A
B=l1
goto f
g: *_i32(a,uint32(g)+24)=0
goto b
h:Fn11415(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(g)+24)=0
goto b
j:d=Fn11437(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i64(a,uint32(d))=111669149697
*_i32(a,uint32(d)+24)=0
Q= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=778
Z= *_i64(a,uint32(l2))
*_i32(a,uint32(l2))=d
*_i32(a,uint32(d)+16)=Q
*_i64(a,uint32(d)+8)=Z
k=d
v=2
goto l
k:R= *_i32(a,uint32(l1))
l=R
goto o
m:U= *_i32(a,uint32(l1))
*_i32(a,uint32(l3))=U
goto n
p:w=1
if q&w==0{goto r
}
e=q& -2
s= *_i32(a,uint32(e)+4)
x= *_i32(a,uint32(e))
if s!=x{f=e
n=x
goto d
}
*_i32(a,uint32(e)+4)=s<<1
y=Fn11463(m,e,s<<3+8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(y))
f=y
n=Y
d:z=1
*_i32(a,uint32(f))=n+z
*_i32(a,uint32(f+n<<2)+8)=l0
A=f|z
goto q
r:r=Fn11436(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l)+24)
*_i32(a,uint32(r)+8)=W
*_i64(a,uint32(r))=17179869185
f=r
n=w
goto d
}
func Fn12430(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,i,j,x,y,z,A,k,l,B,b,n,C,o,p,d int32
var D,E,F,G,H,I,J,K,L,c,N,e,O,q,P,r int32
var Q,R,S,s,T,f,U,V,W,X,t,Y,Z,u,aa,ab int32
var g int32
var ac,ad int64
var h,ae,v float64
_,_=z,W
w= *_i32(a,uint32(l1)+4)
i=l0+w
j= *_i32(a,uint32(i)+8)
if j==3{goto g
}
if uint32(j)<=3{goto h
}
*_i32(a,uint32(l0))=l1
b=i
i:n=int32(*_u8(a,uint32(b)+8))
if n!=10{goto j
}
Z= *_i32(a,uint32(b))
b=Z+8
goto i
g:x= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+x)+8)=3
return l1+28
c:return g
e:aa=Fn12112(m,l0,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto d
}
g=aa
goto c
h:y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+y)+8)=2
z=27830836
A= *(*int32)(unsafe.Add(a,_consts[74]))
k=A-1
*(*int32)(unsafe.Add(a,_consts[74]))=k
l= *_i32(a,uint32(l1)+8)
if k==0{goto k
}
l:B=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if B==1{u=l
goto e
}
g=l
goto c
k: *(*int32)(unsafe.Add(a,_consts[74]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
m:u=f
goto e
j:switch n-3{case 0:goto b
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
default:}
t:c=0
a:N= *_i32(a,uint32(l1)+4)
e=l0+N
O=int32(*_u8(a,uint32(e)+9))
if O==0{goto f
}
q= *_i32(a,uint32(e))
P= *_i32(a,uint32(q))
r=P-1
*_i32(a,uint32(q))=r
if r!=0{goto f
}
Q= *_i32(a,uint32(e))
Fn13802(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
f:S= *_i32(a,uint32(l1)+12)
s=l0+S
if c!=0{goto u
}
*_i32(a,uint32(s)+8)=2
T= *_i32(a,uint32(l1)+8)
f=T
v:U= *(*int32)(unsafe.Add(a,_consts[60]))
if U!=0{goto w
}
W=27830836
X= *(*int32)(unsafe.Add(a,_consts[74]))
t=X-1
*(*int32)(unsafe.Add(a,_consts[74]))=t
if t==0{goto x
}
y:Y=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if Y!=1{g=f
goto c
}
goto m
s:L= *_i32(a,uint32(b))
ad= *_i64(a,uint32(L)+8)
c=base.B2i32(ad!=0)
goto a
r:G= *_i32(a,uint32(b))
H= *_i32(a,uint32(G)+20)
I= *_i32(a,uint32(H)+72)
if I==3658{goto z
}
J=Fn13669(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
c=J
goto a
q:E= *_i32(a,uint32(b))
F= *_i32(a,uint32(E)+24)
c=base.B2i32(F!=0)
goto a
b:c=1
goto a
p:o= *_i32(a,uint32(b))
p= *_i32(a,uint32(o)+16)
if 1<uint32(p){goto b
}
d=0
if p==d{c=d
goto a
}
D=int32(*_u8(a,uint32(o)+20))
if D==48{c=d
goto a
}
goto b
o:h= *_f64(a,uint32(b))
if base.F64_ne(h,h)!=0{goto A
}
v=h
B:if base.F64_ne(v,float64(0))!=0{goto b
}
goto t
n:ac= *_i64(a,uint32(b))
c=base.B2i32(ac!=0)
goto a
A:Fn13644(m,18)
a=m.M
C=m.ExcPending
if C==0{ae= *_f64(a,uint32(b))
v=ae
goto B
}
d:return 0
z:c=1
goto a
u: *_i32(a,uint32(s)+8)=3
f=l1+28
goto v
w:V= *_i32(a,uint32(l0))
return V
x: *(*int32)(unsafe.Add(a,_consts[74]))=65536
m.Gophper.Yield(m)
a=m.M
goto y
}
func Fn12433(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,i,j,x,y,z,k,l,A,B,b,n,C,o,p,d int32
var D,E,F,G,H,I,J,K,L,c,N,e,O,q,P,r int32
var Q,R,S,s,T,f,U,V,W,X,t,Y,Z,u,aa,ab int32
var g int32
var ac,ad int64
var h,ae,v float64
_,_=y,W
w= *_i32(a,uint32(l1)+4)
i=l0+w
j= *_i32(a,uint32(i)+8)
if j==3{goto g
}
if uint32(j)<=3{goto h
}
*_i32(a,uint32(l0))=l1
b=i
i:n=int32(*_u8(a,uint32(b)+8))
if n!=10{goto j
}
Z= *_i32(a,uint32(b))
b=Z+8
goto i
c:return g
e:aa=Fn12112(m,l0,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto d
}
g=aa
goto c
g:x= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+x)+8)=3
y=27830836
z= *(*int32)(unsafe.Add(a,_consts[74]))
k=z-1
*(*int32)(unsafe.Add(a,_consts[74]))=k
l= *_i32(a,uint32(l1)+8)
if k==0{goto k
}
l:A=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if A==1{u=l
goto e
}
g=l
goto c
k: *(*int32)(unsafe.Add(a,_consts[74]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
h:B= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+B)+8)=2
return l1+28
m:u=f
goto e
j:switch n-3{case 0:goto b
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
default:}
t:c=0
a:N= *_i32(a,uint32(l1)+4)
e=l0+N
O=int32(*_u8(a,uint32(e)+9))
if O==0{goto f
}
q= *_i32(a,uint32(e))
P= *_i32(a,uint32(q))
r=P-1
*_i32(a,uint32(q))=r
if r!=0{goto f
}
Q= *_i32(a,uint32(e))
Fn13802(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
f:S= *_i32(a,uint32(l1)+12)
s=l0+S
if c!=0{goto u
}
*_i32(a,uint32(s)+8)=2
f=l1+28
v:U= *(*int32)(unsafe.Add(a,_consts[60]))
if U!=0{goto w
}
W=27830836
X= *(*int32)(unsafe.Add(a,_consts[74]))
t=X-1
*(*int32)(unsafe.Add(a,_consts[74]))=t
if t==0{goto x
}
y:Y=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if Y!=1{g=f
goto c
}
goto m
s:L= *_i32(a,uint32(b))
ad= *_i64(a,uint32(L)+8)
c=base.B2i32(ad!=0)
goto a
r:G= *_i32(a,uint32(b))
H= *_i32(a,uint32(G)+20)
I= *_i32(a,uint32(H)+72)
if I==3658{goto z
}
J=Fn13669(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
c=J
goto a
q:E= *_i32(a,uint32(b))
F= *_i32(a,uint32(E)+24)
c=base.B2i32(F!=0)
goto a
b:c=1
goto a
p:o= *_i32(a,uint32(b))
p= *_i32(a,uint32(o)+16)
if 1<uint32(p){goto b
}
d=0
if p==d{c=d
goto a
}
D=int32(*_u8(a,uint32(o)+20))
if D==48{c=d
goto a
}
goto b
o:h= *_f64(a,uint32(b))
if base.F64_ne(h,h)!=0{goto A
}
v=h
B:if base.F64_ne(v,float64(0))!=0{goto b
}
goto t
n:ac= *_i64(a,uint32(b))
c=base.B2i32(ac!=0)
goto a
A:Fn13644(m,18)
a=m.M
C=m.ExcPending
if C==0{ae= *_f64(a,uint32(b))
v=ae
goto B
}
d:return 0
z:c=1
goto a
u: *_i32(a,uint32(s)+8)=3
T= *_i32(a,uint32(l1)+8)
f=T
goto v
w:V= *_i32(a,uint32(l0))
return V
x: *(*int32)(unsafe.Add(a,_consts[74]))=65536
m.Gophper.Yield(m)
a=m.M
goto y
}
func Fn12578(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var an,c,ao,J,ap,s,aq,d,g,K,e,t,k,ar,u,v int32
var j,L,w,N,O,P,x,as,Q,R,S,at,h,au,av,aw int32
var ax,ay,b,y,az,T,z,U,l,n,V,aA,aB,W,A,X int32
var B,o,aC,aD,aE,Y,aF,Z,aG,aa,ab,p,aH,ac,C,aI int32
var f,ad,ae,af,aJ,D,ag,aK,q,aL,ah,aM,aN,E,aO,ai int32
var aP,aj,aQ,aR,aS int32
var aT,ak,F,al,G,r,aU,am,aV,aW,H,aX,i,aY,aZ,a0 int64
var I,a1 int64
_=aV
an=m.G0
c=an-16
m.G0=c
*_i32(a,uint32(l0))=l1
ao= *_i32(a,uint32(l1)+8)
J=l0+ao
ap= *_i32(a,uint32(l1)+4)
s=l0+ap
aq=int32(*_u8(a,uint32(s)+8))
if aq==7{goto m
}
Fn12576(m,s,J,l1,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
n:aN= *_i32(a,uint32(l1)+4)
E=l0+aN
aO=int32(*_u8(a,uint32(E)+9))
if aO==0{goto g
}
ai= *_i32(a,uint32(E))
aP= *_i32(a,uint32(ai))
aj=aP-1
*_i32(a,uint32(ai))=aj
if aj!=0{goto g
}
aQ= *_i32(a,uint32(E))
Fn13802(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
g:aS= *_i32(a,uint32(l0))
m.G0=c+16
return aS+28
b:ad= *_i32(a,uint32(f)+8)
if ad&65280==0{q=f
goto h
}
if ad&255==10{goto o
}
D=f
p:ag= *_i32(a,uint32(D))
aK= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=aK+1
q=D
h:a1= *_i64(a,uint32(q))
aL= *_i32(a,uint32(l1)+12)
ah=l0+aL
aM= *_i32(a,uint32(q)+8)
*_i32(a,uint32(ah)+8)=aM
*_i64(a,uint32(ah))=a1
goto n
e:i= *_i64(a,uint32(c)+8)
aD=int32(*_u8(a,uint32(d)+8))
if aD&4!=0{goto q
}
Z= *_i32(a,uint32(d)+16)
aG= *_i32(a,uint32(d)+12)
aa= *_i32(a,uint32(Z+(aG|base.I32_wrap_i64(i))<<2))
if aa!= -1{goto r
}
s:C=0
t:if C!=0{f=C
goto b
}
a0= *_i64(a,uint32(c)+8)
I=a0
i:Fn12073(m,I)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
f=28089048
goto b
j:f=28089048
goto b
c:am= *_i64(a,uint32(b)+8)
if am==0{goto u
}
H=am
v:y= *_i32(a,uint32(d)+16)
az= *_i32(a,uint32(d)+12)
T= *_i32(a,uint32(y+(az|base.I32_wrap_i64(H))<<2))
if T== -1{goto w
}
z=T+y
U= *_i32(a,uint32(z)+24)
if U==b{B=z
goto k
}
l=z
n=U
x:aX= *_i64(a,uint32(l)+16)
if aX!=H{goto f
}
if n==0{goto f
}
V= *_i32(a,uint32(n)+16)
aA= *_i32(a,uint32(b)+16)
if V!=aA{goto f
}
aB=Fn37983(m,n+20,b+20,V)
a=m.M
if aB==0{B=l
goto k
}
f:W= *_i32(a,uint32(l)+12)
if W== -1{goto y
}
A=W+y
X= *_i32(a,uint32(A)+24)
if X!=b{l=A
n=X
goto x
}
B=A
k:o=B
l:if o!=0{f=o
goto b
}
Fn12075(m,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto j
m:d= *_i32(a,uint32(s))
g=J
z:K=int32(*_u8(a,uint32(g)+8))
if K!=4{goto A
}
aT= *_i64(a,uint32(g))
*_i64(a,uint32(c)+8)=aT
goto e
B:av=Fn12082(m,d,g,c,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
switch av-4{case 0:goto C
default:goto j
case 2:goto D
}
E:goto B
F:au= *_i32(a,uint32(g))
g=au+8
goto z
G:e= *_i32(a,uint32(g))
t=int32(*_i8(a,uint32(e)+20))
if 57<t{b=e
goto c
}
k= *_i32(a,uint32(e)+16)
if t<=47{goto H
}
I:u=e+20
v=c+8
j=0
L=int32(*_u8(a,uint32(u)))
w=base.B2i32(L==45)
N=u+w
ak=int64(*_i8(a,uint32(N)))
if base.B2i32(1<uint32(k))&base.B2i32(ak==48)!=0{h=j
goto d
}
if 19<k-w{h=j
goto d
}
F=ak-48
*_i64(a,uint32(v))=F
if L==45{goto J
}
O=1
K:if k!=O{goto L
}
r=F
M:at=int32(*_u8(a,uint32(u)))
if at==45{goto N
}
if r<0{h=j
goto d
}
O:h=1
d:if h!=0{goto e
}
b=e
goto c
A:switch K-6{case 0:goto G
default:goto E
case 4:goto F
}
H:if t!=45{b=e
goto c
}
ar=int32(*_u8(a,uint32(e)+21))
if uint32((ar-58)&255)<246{b=e
goto c
}
goto I
J:O=2
goto K
L:P=w^ -1+k
al=F
x=N+1
P:as=int32(*_u8(a,uint32(x)))
Q=as-48
if 9<uint32(Q&255){h=j
goto d
}
G=al*10+base.I64_extend_i32_u(Q)&255
*_i64(a,uint32(v))=G
R=1
S=P-R
if S!=0{P=S
al=G
x=x+R
goto P
}
r=G
goto M
N:if r-1<0{h=j
goto d
}
*_i64(a,uint32(v))=0-r
goto O
C:aU= *_i64(a,uint32(c))
*_i64(a,uint32(c)+8)=aU
goto e
D:ax= *_i32(a,uint32(c))
b=ax
goto c
a:return 0
u:aV=Fn13772(m,b)
a=m.M
aW= *_i64(a,uint32(b)+8)
H=aW
goto v
w:o=0
goto l
y:o=0
goto l
q:aY=int64(*_u32(a,uint32(d)+20))
if uint64(aY)<=uint64(i){I=i
goto i
}
aE= *_i32(a,uint32(d)+16)
Y=aE+base.I32_wrap_i64(i)<<4
aF=int32(*_u8(a,uint32(Y)+8))
if aF==0{I=i
goto i
}
f=Y
goto b
r:ab=aa
Q:p=ab+Z
aZ= *_i64(a,uint32(p)+16)
if aZ!=i{goto R
}
aH= *_i32(a,uint32(p)+24)
if aH==0{C=p
goto t
}
R:ac= *_i32(a,uint32(p)+12)
if ac!= -1{ab=ac
goto Q
}
goto s
o:ae= *_i32(a,uint32(f))
af=ae+8
aJ=int32(*_u8(a,uint32(ae)+17))
if aJ==0{q=af
goto h
}
D=af
goto p
}
func Fn12773(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,O,P,Q,c,R,k,t,u,S,l,v,w,T,U,V int32
var W,X,x,Y,Z,aa,ab,b,ac,ad,ae,af,ag,n,ah,ai int32
var y,aj,ak,al,z,A,f,am,B,an,o,p,C,D,E,g int32
var F,h,G,ao,q,i,j,ap,H,aq,ar,I,J,K,r,as int32
var s,at,au,d,L,av,aw,ax,e,ay int32
N=m.G0
O=m.G4
if N-O<65536{goto h
}
P=m.G0
m.G0=P-32
*_i32(a,uint32(l0))=l1
Q= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l0+Q))
R= *_i32(a,uint32(l1)+8)
k=l0+R
t=int32(*_u8(a,uint32(k)+8))
if t!=6{goto i
}
l=k
j:v= *_i32(a,uint32(l))
w= *_i32(a,uint32(c)+300)
if w==0{goto k
}
T=m.T0[w].(func(*base.Module,int32,int32)int32)(m,c,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b=T
l:if b==0{goto m
}
ag=int32(*_u8(a,uint32(b)))
if ag!=2{goto e
}
n= *_i32(a,uint32(b)+36)
if n&1!=0{goto n
}
y=n
o:if y!=0{goto e
}
Fn12102(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e:ak=int32(*_u8(a,uint32(b)+4))
if ak&16!=0{q=c
i=0
goto f
}
al=int32(*_u8(a,uint32(l0)+24))
if al!=8{goto g
}
z=776
A= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(A)+16)
if c==f{goto p
}
am=int32(*_u8(a,uint32(c)+16))
if am&1!=0{goto q
}
E=f
r:g= *_i32(a,uint32(E)+8)
F=base.B2i32(g==c)
if g==c{h=F
goto c
}
if g!=0{E=g
goto r
}
h=F
c:G=h
s:if G==0{goto g
}
ao= *_i32(a,uint32(l0)+16)
q=ao
i=z
f:j= *_i32(a,uint32(l1)+16)
ap= *_i32(a,uint32(b)+44)
H=j+ap+3
aq=int32(*_u8(a,uint32(b)))
if aq!=1{goto t
}
K=H
u:r=K<<4
as= *(*int32)(unsafe.Add(a,_consts[76]))
s= *(*int32)(unsafe.Add(a,_consts[77]))
if uint32(as-s)<uint32(r){goto v
}
*(*int32)(unsafe.Add(a,_consts[77]))=s+r
d=s
L=i
w: *_i32(a,uint32(d)+28)=j
*_i32(a,uint32(d)+24)=L
*_i32(a,uint32(d)+16)=q
*_i32(a,uint32(d)+12)=b
av= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(d)+32)=av
e=l1+28
b:ay=m.G0
m.G0=ay+32
return e
h:base.Wasm_trap_unreachable()
for{}
k:aa=Fn13580(m,c,v,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b=aa
goto l
d:x=0
Fn13876(m,x,8850268,x)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l0))
e=Z
goto b
x:Fn12086(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[60]))
if W==0{goto d
}
X= *_i32(a,uint32(l0))
e=X
goto b
i:switch t{case 0:goto x
default:goto d
case 10:}
u= *_i32(a,uint32(k))
S=int32(*_u8(a,uint32(u)+16))
if S!=6{goto d
}
l=u+8
goto j
a:return 0
m:ac= *(*int32)(unsafe.Add(a,_consts[60]))
if ac==0{goto y
}
z:af= *_i32(a,uint32(l0))
e=af
goto b
y:ad= *_i32(a,uint32(l))
Fn12076(m,c,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto z
n:ah= *(*int32)(unsafe.Add(a,_consts[78]))
ai= *_i32(a,uint32(ah+n))
y=ai
goto o
g:Fn12077(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l0))
e=ax
goto b
p:q=A
i=z
goto f
q:B= *_i32(a,uint32(f)+312)
if B==0{goto A
}
an= *_i32(a,uint32(f)+328)
o=an
p=B-1
B:C= *_i32(a,uint32(o))
D=base.B2i32(C==c)
if C==c{h=D
goto c
}
if p!=0{o=o+4
p=p-1
goto B
}
h=D
goto c
A:G=0
goto s
t:ar= *_i32(a,uint32(b)+60)
I= *_i32(a,uint32(b)+20)
if uint32(I)<uint32(j){goto C
}
J=j
D:K=ar+H-J
goto u
C:J=I
goto D
v:at=Fn12045(m,r)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=at
L=i|262144
goto w
}
func Fn12893(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,C,D,E,F,f,k,l,G,n,g,H,I,J,K,h int32
var L,c,o,p,N,q,O,P,Q,R,e,S,T,r,U,b int32
var V,i,W,s,X,t,Y,Z,aa,ab,u,ac,v,ad,ae,w int32
var x,af,ag,ah,y,z,ai,A,aj,ak,j,d,al int32
_,_=ad,ag
B=m.G0
C=m.G4
if B-C<65536{goto g
}
D=m.G0
m.G0=D-32
*_i32(a,uint32(l0))=l1
E= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(l1)+4)
f=l0+F
k=int32(*_u8(a,uint32(f)+8))
if k!=8{goto h
}
n=f
i:g=l0+E
H=int32(*_u8(a,uint32(g)+8))
if H!=6{goto j
}
I= *_i32(a,uint32(g))
c=0
o=I
k:p= *_i32(a,uint32(n))
N= *_i32(a,uint32(l1)+16)
q=N&1
O= *_i32(a,uint32(p)+20)
P= *_i32(a,uint32(O)+40)
Q=m.T0[P].(func(*base.Module,int32,int32,int32,int32)int32)(m,p,o,q,0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
e=Q^q
if c==0{b=e
goto a
}
S=int32(*_u8(a,uint32(c)+4))
if S&64!=0{b=e
goto a
}
T= *_i32(a,uint32(c))
r=T-1
*_i32(a,uint32(c))=r
if r!=0{b=e
goto a
}
Fn11415(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
b=e
a:V= *_i32(a,uint32(l1)+8)
i=l0+V
W=int32(*_u8(a,uint32(i)+9))
if W==0{goto d
}
s= *_i32(a,uint32(i))
X= *_i32(a,uint32(s))
t=X-1
*_i32(a,uint32(s))=t
if t!=0{goto d
}
Y= *_i32(a,uint32(i))
Fn13802(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
d:aa= *(*int32)(unsafe.Add(a,_consts[60]))
if aa!=0{goto l
}
u=int32(*_u8(a,uint32(l1)+27))
if u!=18{goto m
}
if b!=0{goto n
}
ad=27830836
ae= *(*int32)(unsafe.Add(a,_consts[74]))
w=ae-1
*(*int32)(unsafe.Add(a,_consts[74]))=w
x= *_i32(a,uint32(l1)+36)
if w==0{goto o
}
p:af=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if af==1{A=x
goto e
}
j=x
f:d=j
c:al=m.G0
m.G0=al+32
return d
g:base.Wasm_trap_unreachable()
for{}
j:h=Fn13649(m,g)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if h==0{b=0
goto a
}
c=h
o=h
goto k
q:K= *_i32(a,uint32(l1)+16)
b=K&1
goto a
r:J= *_i32(a,uint32(l1)+16)
b=J&1
goto a
h:if k!=10{goto q
}
l= *_i32(a,uint32(f))
G=int32(*_u8(a,uint32(l)+16))
if G!=8{goto r
}
n=l+8
goto i
b:return 0
l:ab= *_i32(a,uint32(l0))
d=ab
goto c
e:aj=Fn12112(m,l0,A)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
j=aj
goto f
s:if b==0{goto t
}
ag=27830836
ah= *(*int32)(unsafe.Add(a,_consts[74]))
y=ah-1
*(*int32)(unsafe.Add(a,_consts[74]))=y
z= *_i32(a,uint32(l1)+36)
if y==0{goto u
}
v:ai=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if ai!=1{j=z
goto f
}
A=z
goto e
m:if u==34{goto s
}
ac= *_i32(a,uint32(l1)+12)
if b!=0{goto w
}
v=2
x: *_i32(a,uint32(l0+ac)+8)=v
d=l1+28
goto c
w:v=3
goto x
n:d=l1+56
goto c
o: *(*int32)(unsafe.Add(a,_consts[74]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
t:d=l1+56
goto c
u: *(*int32)(unsafe.Add(a,_consts[74]))=65536
m.Gophper.Yield(m)
a=m.M
goto v
}
func Fn13605(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,E,F,G,H,b,I,J,i,K,o,d,p,q,L,N int32
var O,j,r,P,Q,s,R,t,c,f,u,k,S,T,v,g int32
var w,U,x,V,l,e,W,X,Y,Z,aa,ab,ac,y,ad,ae int32
var af,ag,ah,ai,z,aj,n,ak,al,h,A,am,B,an,ao int32
var ap,C int64
_,_,_=P,Z,ag
D=m.G0
E=m.G4
if D-E<65536{goto f
}
F=m.G0
m.G0=F-32
G= *_i32(a,uint32(l0)+20)
H= *_i32(a,uint32(G)+12)
b=m.T0[H].(func(*base.Module,int32)int32)(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[60]))
if J!=0{goto b
}
i= *_i32(a,uint32(b)+16)
K=int32(*_u8(a,uint32(i)+18))
if K&32==0{goto e
}
o= *_i32(a,uint32(i)+24)
if o==0{goto e
}
d=b+44
p=o
q=0
g:L=int32(*_u8(a,uint32(d-4)))
if L!=0{goto h
}
j=p
i:r=q+1
if uint32(r)<uint32(j){d=d+16
p=j
q=r
goto g
}
e:P=28089396
Q= *(*int32)(unsafe.Add(a,_consts[61]))
*(*int32)(unsafe.Add(a,_consts[61]))=l1
s= *_i32(a,uint32(l2)+20)
if s==0{goto c
}
R= *_i32(a,uint32(l2)+16)
t=0
c=R
f=t
u=t
k=s-1
j:S=int32(*_u8(a,uint32(l2)+8))
if S&4!=0{goto k
}
T= *_i32(a,uint32(c)+24)
ap= *_i64(a,uint32(c)+16)
v=f
g=T
C=ap
w=c+32
l:U=int32(*_u8(a,uint32(c)+8))
switch U{case 0:goto m
default:l=c
case 10:goto n
}
o:if g==0{goto p
}
ae= *_i32(a,uint32(b)+20)
af= *_i32(a,uint32(ae)+24)
ag=m.T0[af].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,g,l,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d:ai= *(*int32)(unsafe.Add(a,_consts[60]))
if ai!=0{goto c
}
m:if k==0{goto c
}
c=w
f=v
u=g
k=k-1
goto j
f:base.Wasm_trap_unreachable()
for{}
q:ao=m.G0
m.G0=ao+32
return b
a:return 0
b:goto q
h:N= *_i32(a,uint32(d))
*_i32(a,uint32(d))=N|2
O= *_i32(a,uint32(i)+24)
j=O
goto i
c: *(*int32)(unsafe.Add(a,_consts[61]))=Q
n= *_i32(a,uint32(b)+16)
ak=int32(*_u8(a,uint32(n)+18))
if ak&32==0{goto b
}
al= *_i32(a,uint32(n)+24)
if al==0{goto b
}
h=b+44
A=0
r:am= *_i32(a,uint32(h))
*_i32(a,uint32(h))=am& -3
B=A+1
an= *_i32(a,uint32(n)+24)
if uint32(B)<uint32(an){h=h+16
A=B
goto r
}
goto b
s:z=0
Fn13876(m,z,8593973,z)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto c
k:v=f+1
g=u
C=base.I64_extend_i32_u(f)
w=c+16
goto l
n:x= *_i32(a,uint32(c))
V= *_i32(a,uint32(x))
if V!=1{goto s
}
l=x+8
goto o
p:e=Fn13647(m,C)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+20)
Y= *_i32(a,uint32(X)+24)
Z=m.T0[Y].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,e,l,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=int32(*_u8(a,uint32(e)+4))
if ab&64!=0{goto d
}
ac= *_i32(a,uint32(e))
y=ac-1
*_i32(a,uint32(e))=y
if y!=0{goto d
}
Fn11415(m,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto d
goto d
}
func Fn13779(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var X,g,w,b,x,y,z,h,A,c,i,j,k,l,n,B int32
var C,Y,D,E,o,p,Z,q,r,s,F,G,H,t,I,u int32
var J,f,aa,K,ab,ac,ad,L int32
var N,O,ae,af,ag,ah,ai,aj,ak,al,e,P,d,am,Q,an int64
var R,ao,S,ap,T,aq,U,ar,V,as,v,W,at int64
_=ac
X=m.G0
g=X-16
m.G0=g
N=5381
if 8<=uint32(l1){goto j
}
A=l1
c=l0
d=N
k:switch A-1{case 0:B=c
V=d
goto a
case 1:n=c
U=d
goto b
case 2:l=c
T=d
goto c
case 3:k=c
S=d
goto d
case 4:j=c
R=d
goto e
case 5:i=c
Q=d
goto f
case 6:goto l
default:v=d
}
m:W=v|int64(-9223372036854775807-1)
C= *(*int32)(unsafe.Add(a,_consts[79]))
Y= *(*int32)(unsafe.Add(a,_consts[80]))
D= *_i32(a,uint32(C+(Y|base.I32_wrap_i64(v))<<2))
if D!= -1{goto n
}
o:f=Fn11413(m,(l1+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto g
}
*_i32(a,uint32(f)+16)=l1
K=f+20
if l1!=0{goto p
}
q: *_i64(a,uint32(f)+8)=W
ab=0
*_u8(a,uint32(l1+K))=uint8(ab)
*_i64(a,uint32(f))=2018634629121
*_i32(a,uint32(g)+8)=6
*_i32(a,uint32(g))=f
ac=Fn13285(m,28094528,f,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto g
}
L=f
r:m.G0=g+16
return L
j:w=l1
b=l0
O=N
s:x=7
ae=int64(*_i8(a,uint32(b+x)))
af=int64(*_i8(a,uint32(b+6)))
ag=int64(*_i8(a,uint32(b+5)))
ah=int64(*_i8(a,uint32(b+4)))
ai=int64(*_i8(a,uint32(b+3)))
aj=int64(*_i8(a,uint32(b+2)))
ak=int64(*_i8(a,uint32(b+1)))
al=int64(*_i8(a,uint32(b)))
e=33
P=ae+(af+(ag+(ah+(ai+(aj+(ak+(al+O*e)*e)*e)*e)*e)*e)*e)*e
y=8
z=b+y
h=w-y
if uint32(x)<uint32(h){w=h
b=z
O=P
goto s
}
A=h
c=z
d=P
goto k
a:as=int64(*_i8(a,uint32(B)))
v=as+V*33
goto m
b:ar=int64(*_i8(a,uint32(n)))
B=n+1
V=ar+U*33
goto a
c:aq=int64(*_i8(a,uint32(l)))
n=l+1
U=aq+T*33
goto b
d:ap=int64(*_i8(a,uint32(k)))
l=k+1
T=ap+S*33
goto c
e:ao=int64(*_i8(a,uint32(j)))
k=j+1
S=ao+R*33
goto d
f:an=int64(*_i8(a,uint32(i)))
j=i+1
R=an+Q*33
goto e
l:am=int64(*_i8(a,uint32(c)))
i=c+1
Q=am+d*33
goto f
n:E=D
t:o=E+C
at= *_i64(a,uint32(o)+16)
if at!=W{goto h
}
p= *_i32(a,uint32(o)+24)
Z= *_i32(a,uint32(p)+16)
if Z!=l1{goto h
}
q=0
if l1==q{u=q
goto i
}
r=p+20
s=l0
F=l1
u:G=int32(*_u8(a,uint32(r)))
H=int32(*_u8(a,uint32(s)))
if G==H{goto v
}
u=G-H
i:if u==0{L=p
goto r
}
h:J= *_i32(a,uint32(o)+12)
if J!= -1{E=J
goto t
}
goto o
v:t=1
I=F-t
if I!=0{r=r+t
s=s+t
F=I
goto u
}
u=q
goto i
g:return 0
p:base.MemoryCopy(m,K,l0,l1)
goto q
}
func Fn14127(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var E,h,q,e,r,s,t,u,n,F,G,i,v,b,j,k int64
var c,d,o,p,w,H int64
var f,x,y,I,J,z,A,B,K,L,g,C,D,l,N,O int32
var P,Q,R int32
_=P
if l2==0{goto b
}
E= *(*int64)(unsafe.Add(a,_consts[81]))
base.MemoryFill(m,l2,int32(0),int32(128))
h=1
f=8
e:q=int64(uint64(E)>>(uint(h)%64))
if base.I32_wrap_i64(q&1)!=0{goto f
}
g:if h==63{goto b
}
if q&2!=0{goto h
}
i:h=h+2
f=f+2
goto e
b:if l1==0{goto j
}
e=1
g=9
r=0
k:C=int32(*_u8(a,uint32(l1+int32(uint32(g-8)>>3))))
D=1
if int32(uint32(C)>>(uint((g-D)&7)%32))&D!=0{goto l
}
s=0
m:t=s|r
if base.B2i32(e==63)==0{goto n
}
n=t& -524801
switch l0{case 0:goto o
case 1:goto p
case 2:i=n
goto a
default:}
*(*int32)(unsafe.Add(a,_consts[29]))=28
return-1
f:x=7
y=l2+int32(uint32(f-x)>>3)
I=int32(*_u8(a,uint32(y)))
J=int32(int64(I)|int64(int32(1)<<(uint(f&x)%32)))
*_u8(a,uint32(y))=uint8(J)
goto g
h:z=7
A=f-z
B=l2+int32(uint32(A)>>3)
K=int32(*_u8(a,uint32(B)))
L=int32(int64(K)|int64(int32(1)<<(uint(A&z)%32)))
*_u8(a,uint32(B))=uint8(L)
goto i
j:return 0
l:s=int64(1)<<(uint(e)%64)
goto m
n:if int32(uint32(C)>>(uint(g&7)%32))&1!=0{goto q
}
u=0
r:e=e+2
g=g+2
r=u|t
goto k
q:u=int64(2)<<(uint(e)%64)
goto r
a: *(*int64)(unsafe.Add(a,_consts[81]))=i
v=0
b=1
l=28142752
j=v
k=v
s:N= *_i32(a,uint32(l-136))
switch N{case 0:c=j
d=k
goto c
case 1:goto t
default:}
c=j
d=int64(1)<<(uint(b)%64)|k
c:if b!=63{goto u
}
m.Gophper.Sig_watch(m,i&(c^-1)|d,c)
a=m.M
w=m.Gophper.Sig_take(m)
a=m.M
if w!=0{goto v
}
w:Fn14118(m)
a=m.M
R=m.ExcPending
if R!=0{goto x
}
return 0
p:G= *(*int64)(unsafe.Add(a,_consts[81]))
i=G&(n^ -1)
goto a
o:F= *(*int64)(unsafe.Add(a,_consts[81]))
i=F|n
goto a
t:c=j|int64(1)<<(uint(b)%64)
d=k
goto c
u:O= *_i32(a,uint32(l))
switch O{case 0:o=c
p=d
goto d
case 1:goto y
default:}
o=c
p=int64(2)<<(uint(b)%64)|d
d:b=b+2
l=l+272
j=o
k=p
goto s
y:o=c|int64(2)<<(uint(b)%64)
p=d
goto d
v:P=28151192
H= *(*int64)(unsafe.Add(a,_consts[82]))
*(*int64)(unsafe.Add(a,_consts[82]))=H|w
Fn14118(m)
a=m.M
Q=m.ExcPending
if Q==0{goto w
}
x:return 0
}
func Fn14263(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var G,b,f,H,g,h,i,j,I,k,J,K,L,l,n,d int32
var o,p,N,O,P,q,Q,R,c,r,S,s,T,t,U,V int32
var W,X,e,u,Y,v,Z,aa,w,ab,x,ac,y,ad,z,ae int32
var A,B,C,af,ag,ah,ai,aj,D,ak,E,F,al int32
_,_=O,Z
G=m.G0
b=G-16
m.G0=b
f= -1
if l2==f{goto h
}
if uint32(l2)<=254{goto i
}
if uint32(l2&-65538)<=65533{goto j
}
n=65534
if l2&n==n{goto k
}
if l2&-131072==131072{goto l
}
d=base.B2i32(uint32(l2-917631)<4294967201)&base.B2i32(uint32(l2-917999)<4294967057)&base.B2i32(l2!=917505)
c:o=int32(*(*uint8)(unsafe.Add(a,_consts[83])))
if l2!=10{goto e
}
if o&1==0{goto e
}
p=0
Fn14255(m,28158348,p,9844351,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=28158384
P= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=P+1
*(*int32)(unsafe.Add(a,_consts[85]))=0
b:m.G0=b+16
return
f:if base.B2i32(l2!=127)&base.B2i32(32<=uint32(l2))==0{goto m
}
V=base.B2i32(0<=c)
if 0<=c{goto g
}
W=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if W&1!=0{goto g
}
Fn14255(m,28158348,1,l0,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
h:H=int32(*(*uint8)(unsafe.Add(a,_consts[83])))
c=f
r=H
goto f
i:if l2!=0{goto n
}
g=0
o:if 32<uint32((l2+1)&127){goto p
}
h=g
q:d=h
goto c
n:g= -1
goto o
p:h=1
goto q
j:i=int32(1)<<(uint(l2&7)%32)
j=l2>>8
I=int32(*_u8(a,uint32(j)+uint32(_consts[87])))
k=int32(uint32(l2)>>3)&31
J=int32(*_u8(a,uint32(I<<5|k)+uint32(_consts[87])))
if i&J!=0{goto r
}
K=int32(*_u8(a,uint32(j)+uint32(_consts[88])))
L=int32(*_u8(a,uint32(K<<5|k)+uint32(_consts[88])))
if i&L!=0{goto s
}
l=1
t:d=l
goto c
r:d=0
goto c
s:l=2
goto t
k:d= -1
goto c
l:d=2
goto c
e:if l2!=9{c=d
r=o
goto f
}
u:q=1
Fn14255(m,28158348,q,9718121,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if R&7!=0{goto u
}
goto b
a:return
m:S=l2^64
*_u8(a,uint32(b)+8)=uint8(S)
s=1
Fn14255(m,28158348,s,9155650,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
t=1
Fn14255(m,28158348,t,b+8,t)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
g:if V==0{goto v
}
if c==0{goto w
}
if base.B2i32(c==2)&r==0{goto d
}
ai= *(*int32)(unsafe.Add(a,_consts[85]))
aj= *(*int32)(unsafe.Add(a,_consts[89]))
if ai!=aj-1{goto d
}
D=1
Fn14255(m,28158348,D,9718121,D)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d:E=1
if uint32(c)<=uint32(E){goto x
}
F=c
y:Fn14255(m,28158348,F,l0,l1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
v:if l1==0{goto b
}
e=l0
u=l1
z:Y=int32(*_u8(a,uint32(e)))
*_i32(a,uint32(b))=Y
v=8
Z=Fn37958(m,b+v,v,8707448,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
w=1
Fn14255(m,28158348,w,b+8,w)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
x=1
Fn14255(m,28158348,x,b+9,x)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
y=1
Fn14255(m,28158348,y,b+10,y)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
z=1
Fn14255(m,28158348,z,b+11,z)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
A=1
B=u-A
if B!=0{e=e+A
u=B
goto z
}
goto b
w:C= *(*int32)(unsafe.Add(a,_consts[90]))
if C==0{goto d
}
af= *(*int32)(unsafe.Add(a,_consts[91]))
ag= *_i32(a,uint32(af+C*20-12))
if ag<=0{goto d
}
Fn14261(m,l0,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
x:F=E
goto y
}
func Fn14351(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,w,b,x,y,z,A,B,j,k,C,D,E,F,l,G int32
var H,I,e,n,J,K,h,i,L,o,N,O,P,Q,R,S int32
var d,T,p,q,U,r,s,V,W,X,t,c,Y,u,Z,v int32
var aa int32
var f,ab,ac,ad int64
_=E
g=0
w=m.G0
b=w-112
m.G0=b
*_i32(a,uint32(b)+88)=g
x=Fn11537(m,l0,g,g,g,b+92,b+88)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x==0{goto f
}
f=0
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+72)=f
*_i64(a,uint32(b)+64)=f
*_i64(a,uint32(b)+56)=f
*_i64(a,uint32(b)+80)=f
*_i32(a,uint32(b)+40)=48
*_i32(a,uint32(b)+76)=l1
*_i32(a,uint32(b)+68)=l2
*_i32(a,uint32(b)+64)=l4
D= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+56)=D
ab= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+48)=ab
E=Fn12021(m,b+40,b+92)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
e:l= *_i32(a,uint32(b)+88)
if l!=0{goto g
}
h:H= *(*int32)(unsafe.Add(a,_consts[60]))
if H!=0{goto c
}
I=int32(*_u8(a,uint32(l4)+8))
if I!=10{goto d
}
e= *_i32(a,uint32(l4))
n= *_i32(a,uint32(e))
if n==1{goto i
}
*_i32(a,uint32(e))=n-1
h= *_i32(a,uint32(l4))
i= *_i32(a,uint32(h)+8)
L= *_i32(a,uint32(h)+12)
o= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l4)+8)=o
*_i32(a,uint32(l4)+4)=L
*_i32(a,uint32(l4))=i
if o&65280==0{goto d
}
N= *_i32(a,uint32(i))
*_i32(a,uint32(i))=N+1
d:O=int32(*_u8(a,uint32(l3)))
if O==0{goto c
}
Fn14290(m,b+40,l3)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
Q=Fn12060(m,b+40,l4,1,0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if Q!=0{goto c
}
S= *(*int32)(unsafe.Add(a,_consts[60]))
if S!=0{goto c
}
ad= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+8)=ad
d=Fn11835(m,b+8)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=int32(*_u8(a,uint32(l4)+8))
if p==10{goto j
}
r=l4
s=p
k:switch s&255-2{case 0:goto l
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
default:t=8793884
}
A:c=t
a: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=d+20
Fn13878(m,9054604,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
u= *_i32(a,uint32(d)+4)
if u&64!=0{goto c
}
Z= *_i32(a,uint32(d))
v=Z-1
*_i32(a,uint32(d))=v
if v!=0{goto c
}
if u&128!=0{goto B
}
Fn11415(m,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
c:m.G0=b+112
return
b:return
f:z=int32(*_u8(a,uint32(l0)+8))
if z==6{goto C
}
j= *_i32(a,uint32(b)+88)
if j!=0{goto D
}
k=9844351
E: *_i32(a,uint32(b)+32)=k
Fn13876(m,0,8627875,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto e
C:A= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=A+20
Fn13876(m,0,9553174,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto e
D:k=j
goto E
g:Fn11415(m,l)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto h
i:ac= *_i64(a,uint32(e)+8)
J= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l4)+8)=J
*_i64(a,uint32(l4))=ac
Fn11458(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
goto d
y:t=8787396
goto A
m:c=8879606
goto a
l:c=8905609
goto a
t:base.Wasm_trap_unreachable()
for{}
z:c=8524527
goto a
x:c=9023364
goto a
w:c=9017202
goto a
q:c=8423666
goto a
v:c=8952703
goto a
u:c=8952984
goto a
s:c=8987399
goto a
p:c=8850815
goto a
o:c=8524692
goto a
n:c=8482294
goto a
r:V= *_i32(a,uint32(r))
W= *_i32(a,uint32(V)+16)
X= *_i32(a,uint32(W)+4)
c=X+20
goto a
j:q= *_i32(a,uint32(l4))
U=int32(*_u8(a,uint32(q)+16))
r=q+8
s=U
goto k
B:Fn38023(m,d)
a=m.M
goto c
}
func Fn14468(m*base.Module,l0 int32)int32{a:=m.M
var t,d,f,u,v,w,x,y,z,c,A,g,h,B,i,C int32
var D,j,E,F,G,k,H,l,n,I,e,J,o,p,q,r int32
var K,L,N,O,P,s,Q,b int32
var R int64
t=m.G0
d=t-16
m.G0=d
f= -1
u= *_i32(a,uint32(l0)+304)
v= *_i32(a,uint32(l0)+316)
w=m.T0[v].(func(*base.Module,int32)int32)(m,u)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w!=0{b=f
goto a
}
y= *_i32(a,uint32(l0)+304)
z= *_i32(a,uint32(l0)+308)
c=m.T0[z].(func(*base.Module,int32)int32)(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if c== -1{b=f
goto a
}
g= *_i32(a,uint32(l0)+296)
switch g-4{case 0:goto d
case 1:goto e
default:b=c
case 5:goto f
case 6,7:goto g
case 8,9:goto h
}
a:m.G0=d+16
return b
b:return 0
h:if uint32(c)<128{goto i
}
if 62<uint32(c-161){goto c
}
if g!=13{goto c
}
b=c
goto a
d:l=0
*_i32(a,uint32(d)+8)=l
n=Fn14451(m,d+12,c,l,l0+304,d+8)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if n==0{goto j
}
r= *_i32(a,uint32(l0)+320)
K= *_i32(a,uint32(r)+68)
R= *_i64(a,uint32(l0)+288)
*_i64(a,uint32(K))=base.I64_rotl(R,int64(32))
L= *_i32(a,uint32(d)+12)
Fn14613(m,r,587,L,0)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
b=65533
goto a
g:F= *_i32(a,uint32(l0)+304)
G= *_i32(a,uint32(l0)+308)
k=m.T0[G].(func(*base.Module,int32)int32)(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if k== -1{b= -1
goto a
}
b=k+c<<8
goto a
f:C= *_i32(a,uint32(l0)+304)
D= *_i32(a,uint32(l0)+308)
j=m.T0[D].(func(*base.Module,int32)int32)(m,C)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if j== -1{b= -1
goto a
}
b=j<<8+c
goto a
e:h=27
if c==h{goto k
}
B= *_i32(a,uint32(l0))
switch B-1{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
default:b=c
goto a
}
k: *_i32(a,uint32(l0))=1
b=h
goto a
p:b=c|128
goto a
o: *_i32(a,uint32(l0))=0
b=c
goto a
n: *_i32(a,uint32(l0))=5
b=c
goto a
m:i=40
if c==i{goto q
}
*_i32(a,uint32(l0))=5
b=c
goto a
l:switch c-36{case 0:goto r
default:case 4:goto s
}
*_i32(a,uint32(l0))=0
b=c
goto a
s: *_i32(a,uint32(l0))=4
b=40
goto a
r: *_i32(a,uint32(l0))=2
b=36
goto a
q: *_i32(a,uint32(l0))=3
b=i
goto a
j:e= *_i32(a,uint32(d)+12)
J= *_i32(a,uint32(d)+8)
if J==1{goto t
}
o=e
u:if e== -1{goto v
}
p=e
w:if n!=0{goto x
}
q=p
y:b=q
goto a
t:o= -1
goto u
v:p=o
goto w
x:q=e
goto y
i:b=c
goto a
c:O= *_i32(a,uint32(l0)+304)
P= *_i32(a,uint32(l0)+308)
s=m.T0[P].(func(*base.Module,int32)int32)(m,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if s== -1{b= -1
goto a
}
b=s+c<<8
goto a
}
func Fn15055(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,T,U,V,p,q,W,X,Y,r,Z,s,e,f,b,t int32
var g,aa,u,v,ab,ac,ad,w,ae,x,h,y,z,c,A,B int32
var i,af,C,D,ag,ah,ai,E,aj,F,j,G,H,I,d,J int32
var K,k,ak,L,N,al,am,an,O,ao,P,l,Q,R,S,n int32
o= *_i32(a,uint32(l0)+604)
if o<=7{T= *_i32(a,uint32(l0)+600)
b=o+8
t=T
}else{U= *_i32(a,uint32(l0)+76)
V= *_i32(a,uint32(l0)+600)
p=V
q=U
for{W= *_i32(a,uint32(l0)+44)
X=int32(uint32(p)>>24)
*_u8(a,uint32(W+q))=uint8(X)
Y= *_i32(a,uint32(l0)+76)
r=Y+1
*_i32(a,uint32(l0)+76)=r
Z= *_i32(a,uint32(l0)+600)
s=8
e=Z<<(uint(s)%32)
*_i32(a,uint32(l0)+600)=e
f= *_i32(a,uint32(l0)+604)
*_i32(a,uint32(l0)+604)=f-s
if 15<f{p=e
q=r
continue
}
break
break
}
b=f
t=e
}
*_i32(a,uint32(l0)+604)=b
g=int32(int64(int32(uint32(l1)>>24)<<(uint(32-b)%32))|int64(t))
*_i32(a,uint32(l0)+600)=g
if 8<=b{aa= *_i32(a,uint32(l0)+76)
u=g
v=aa
for{ab= *_i32(a,uint32(l0)+44)
ac=int32(uint32(u)>>24)
*_u8(a,uint32(ab+v))=uint8(ac)
ad= *_i32(a,uint32(l0)+76)
w=ad+1
*_i32(a,uint32(l0)+76)=w
ae= *_i32(a,uint32(l0)+600)
x=8
h=ae<<(uint(x)%32)
*_i32(a,uint32(l0)+600)=h
y= *_i32(a,uint32(l0)+604)
z=y-x
*_i32(a,uint32(l0)+604)=z
if 15<y{u=h
v=w
continue
}
break
break
}
c=z
A=h
}else{c=b
A=g
}
B=c+8
*_i32(a,uint32(l0)+604)=B
i=int32(int64(int32(uint32(l1)>>16)&255<<(uint(24-c)%32))|int64(A))
*_i32(a,uint32(l0)+600)=i
if 0<=c{af= *_i32(a,uint32(l0)+76)
C=af
D=i
for{ag= *_i32(a,uint32(l0)+44)
ah=int32(uint32(D)>>24)
*_u8(a,uint32(ag+C))=uint8(ah)
ai= *_i32(a,uint32(l0)+76)
E=ai+1
*_i32(a,uint32(l0)+76)=E
aj= *_i32(a,uint32(l0)+600)
F=8
j=aj<<(uint(F)%32)
*_i32(a,uint32(l0)+600)=j
G= *_i32(a,uint32(l0)+604)
H=G-F
*_i32(a,uint32(l0)+604)=H
if 15<G{C=E
D=j
continue
}
break
break
}
I=j
d=H
}else{I=i
d=B
}
J=8
K=d+J
*_i32(a,uint32(l0)+604)=K
k=int32(int64(int32(uint32(l1)>>(uint(J)%32))&255<<(uint(24-d)%32))|int64(I))
*_i32(a,uint32(l0)+600)=k
if 0<=d{ak= *_i32(a,uint32(l0)+76)
L=k
N=ak
for{al= *_i32(a,uint32(l0)+44)
am=int32(uint32(L)>>24)
*_u8(a,uint32(al+N))=uint8(am)
an= *_i32(a,uint32(l0)+76)
O=an+1
*_i32(a,uint32(l0)+76)=O
ao= *_i32(a,uint32(l0)+600)
P=8
l=ao<<(uint(P)%32)
*_i32(a,uint32(l0)+600)=l
Q= *_i32(a,uint32(l0)+604)
R=Q-P
*_i32(a,uint32(l0)+604)=R
if 15<Q{L=l
N=O
continue
}
break
break
}
S=l
n=R
}else{S=k
n=K
}
*_i32(a,uint32(l0)+604)=n+8
*_i32(a,uint32(l0)+600)=int32(int64(l1&255<<(uint(24-n)%32))|int64(S))
return
}
func Fn15060(m*base.Module,l0 int32){a:=m.M
var b,c,e,l,f,n,o,g,C,p,h,D,i,q,j,E int32
var r,s,F,G,H,I,J,K,t,u,L,N,O,P,Q,k int32
var v,R,S,w,T,U,x,d,V,W,X,y,Y,Z,z,aa int32
var ab,A,ac,ad,B,ae,af,ag,ah int32
b= *_i32(a,uint32(l0)+52)
c= *_i32(a,uint32(l0)+56)
if c<=0{goto a
}
e=b&255
l= *_i32(a,uint32(l0)+608)
if c!=1{goto b
}
j=l
c:E= *_i32(a,uint32((int32(uint32(j)>>24)^e)<<2)+uint32(_consts[92]))
*_i32(a,uint32(l0)+608)=E^j<<8
a:r=l0+88
s=1
*_u8(a,uint32(r+b))=uint8(s)
switch c-s{case 0:goto d
case 1:goto e
case 2:goto f
default:}
x=4
d=1
*_u8(a,uint32(r+c-x))=uint8(d)
V= *_i32(a,uint32(l0)+36)
W= *_i32(a,uint32(l0)+68)
*_u8(a,uint32(V+W))=uint8(b)
X= *_i32(a,uint32(l0)+68)
y=X+d
*_i32(a,uint32(l0)+68)=y
Y= *_i32(a,uint32(l0)+36)
*_u8(a,uint32(Y+y))=uint8(b)
Z= *_i32(a,uint32(l0)+68)
z=Z+d
*_i32(a,uint32(l0)+68)=z
aa= *_i32(a,uint32(l0)+36)
*_u8(a,uint32(aa+z))=uint8(b)
ab= *_i32(a,uint32(l0)+68)
A=ab+d
*_i32(a,uint32(l0)+68)=A
ac= *_i32(a,uint32(l0)+36)
*_u8(a,uint32(ac+A))=uint8(b)
ad= *_i32(a,uint32(l0)+68)
B=ad+d
*_i32(a,uint32(l0)+68)=B
ae= *_i32(a,uint32(l0)+36)
af=int32(*_u8(a,uint32(l0)+56))
ag=af-x
*_u8(a,uint32(ae+B))=uint8(ag)
ah= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+68)=ah+d
return
b:f=l
n=c&2147483646
g:o=24
g=2
C= *_i32(a,uint32((int32(uint32(f)>>(uint(o)%32))^e)<<(uint(g)%32))+uint32(_consts[92]))
p=8
h=C^f<<(uint(p)%32)
*_i32(a,uint32(l0)+608)=h
D= *_i32(a,uint32((int32(uint32(h)>>(uint(o)%32))^e)<<(uint(g)%32))+uint32(_consts[92]))
i=D^h<<(uint(p)%32)
*_i32(a,uint32(l0)+608)=i
q=n-g
if q!=0{f=i
n=q
goto g
}
if c&1==0{goto a
}
j=i
goto c
f:O= *_i32(a,uint32(l0)+36)
P= *_i32(a,uint32(l0)+68)
*_u8(a,uint32(O+P))=uint8(b)
Q= *_i32(a,uint32(l0)+68)
k=1
v=Q+k
*_i32(a,uint32(l0)+68)=v
R= *_i32(a,uint32(l0)+36)
*_u8(a,uint32(R+v))=uint8(b)
S= *_i32(a,uint32(l0)+68)
w=S+k
*_i32(a,uint32(l0)+68)=w
T= *_i32(a,uint32(l0)+36)
*_u8(a,uint32(T+w))=uint8(b)
U= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+68)=U+k
return
e:I= *_i32(a,uint32(l0)+36)
J= *_i32(a,uint32(l0)+68)
*_u8(a,uint32(I+J))=uint8(b)
K= *_i32(a,uint32(l0)+68)
t=1
u=K+t
*_i32(a,uint32(l0)+68)=u
L= *_i32(a,uint32(l0)+36)
*_u8(a,uint32(L+u))=uint8(b)
N= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+68)=N+t
return
d:F= *_i32(a,uint32(l0)+36)
G= *_i32(a,uint32(l0)+68)
*_u8(a,uint32(F+G))=uint8(b)
H= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+68)=H+1
return
}
func Fn15466(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,T,U,V,W,X,Y,v,w,x,n,y,Z,o,aa,z int32
var j,A,g,d,c,B,C,D,E,p,ab,F,ac,ad,ae,af int32
var b,h,G,i,H,q,I,J,K,L,ag,e,ah,ai,r,aj int32
var s,N,O,P,t,Q,R,u,S,ak,k,l,al int32
f=0
T=m.G0
U=m.G4
if T-U<65536{goto f
}
V=m.G0
m.G0=V-32
if l0==0{k=f
goto c
}
W=int32(*_u8(a,uint32(l0)))
if W==0{goto g
}
if l0==0{goto h
}
v=Fn37997(m,l0)
a=m.M
w=0
if w<v{goto i
}
x=w
j:n=x
k:if n==0{k=f
goto c
}
y=n+20
Z= *(*int32)(unsafe.Add(a,_consts[93]))
o=m.T0[Z].(func(*base.Module,int32)int32)(m,y)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if o==0{k=f
goto c
}
z=int32(*_u8(a,uint32(l0)))
if z==0{goto l
}
j=l0
A=z
g=o
d=f
c=y
m:if c-d<=3{goto n
}
b=A
h=g
G=c
o:if uint32((b-48)&255)<10{e=b
goto a
}
if uint32((b+-64)&255)<27{e=b
goto a
}
if uint32((b-97)&255)<26{e=b
goto a
}
i=b&255
switch i-33{case 0,6,7,8,9,12,13,62:e=b
goto a
case 1,2,3,4,5,10,11,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61:goto p
default:}
if i==126{e=b
goto a
}
p:if l1==0{goto e
}
H=int32(*_u8(a,uint32(l1)))
if H==0{goto e
}
q=l1
I=H
q:if i==I{goto r
}
J=q+1
K=int32(*_u8(a,uint32(J)))
if K!=0{q=J
I=K
goto q
}
e:L=0
s:if L==0{goto t
}
ag=int32(*_u8(a,uint32(j)))
e=ag
a: *_u8(a,uint32(h+d))=uint8(e)
t=d+1
u:Q=j+1
R=int32(*_u8(a,uint32(Q)))
if R!=0{j=Q
A=R
g=h
d=t
c=G
goto m
}
u=h
S=t
v:ak=0
*_u8(a,uint32(u+S))=uint8(ak)
k=u
c:l=k
d:al=m.G0
m.G0=al+32
return l
f:base.Wasm_trap_unreachable()
for{}
g:X=Fn15578(m,l0)
a=m.M
Y=m.ExcPending
if Y==0{l=X
goto d
}
b:return 0
h:n=0
goto k
i:x=v
goto j
l:u=o
S=f
goto v
t:r=h+d
aj=37
*_u8(a,uint32(r))=uint8(aj)
s=b&15
if uint32(s)<10{goto w
}
N=s+55
x: *_u8(a,uint32(r+2))=uint8(N)
O=int32(uint32(i)>>4)
if uint32(i)<160{goto y
}
P=O+55
z: *_u8(a,uint32(r+1))=uint8(P)
t=d+3
goto u
A:ah= *(*int32)(unsafe.Add(a,_consts[25]))
m.T0[ah].(func(*base.Module,int32))(m,g)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
l=0
goto d
n:if 0<c{goto B
}
p=1
C:ab= *(*int32)(unsafe.Add(a,_consts[94]))
F=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,g,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if F==0{goto D
}
af=int32(*_u8(a,uint32(j)))
b=af
h=F
G=p
goto o
B:if 999999999<uint32(c){goto A
}
B=1000000000
C=1
D=int32(uint32(c+C)>>(uint(C)%32))
if uint32(B-D)<uint32(c){goto E
}
E=D+c
F:p=E
goto C
E:E=B
goto F
D:ad= *(*int32)(unsafe.Add(a,_consts[25]))
m.T0[ad].(func(*base.Module,int32))(m,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
l=0
goto d
r:L=q
goto s
w:N=s|48
goto x
y:P=O|48
goto z
}
func Fn15700(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,O,e,t,P,Q,R,l,S,T,U,V,W,X,u,v int32
var n,w,Y,c,x,y,o,z,h,A,i,Z,B,C,p,D int32
var aa,E,ab,ac,ad,ae,b,F,af,ag,d,f,G,j,H,k int32
var ah,I,J,q,K,ai,L,aj,ak,al,r,g,N,am,an,ao int32
s= *_i32(a,uint32(l0)+20)
if s!=0{goto l
}
e=0
m:t= *_i32(a,uint32(l1)+4)
switch t-2{case 0:goto n
default:case 12:goto o
case 16:goto p
}
if t==5{goto d
}
l= *_i32(a,uint32(l1)+12)
if l==0{goto d
}
S= *_i32(a,uint32(l)+20)
if l1==S{goto q
}
r: *_i32(a,uint32(l1)+12)=0
d:U= *(*int32)(unsafe.Add(a,_consts[95]))
if U==0{goto e
}
V= *(*int32)(unsafe.Add(a,_consts[96]))
if V==0{goto e
}
W= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[W].(func(*base.Module,int32))(m,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e:u= *_i32(a,uint32(l1)+4)
if 20<uint32(u){goto b
}
if int32(1)<<(uint(u)%32)&1572866==0{goto b
}
v= *_i32(a,uint32(l1)+44)
if v==0{goto b
}
n=v
s:w= *_i32(a,uint32(n)+24)
Fn15703(m,l0,n)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if w!=0{n=w
goto s
}
b:c= *_i32(a,uint32(l1)+40)
if c==l1+44{goto f
}
x= *_i32(a,uint32(l1)+4)
y=1
o=x-y
if base.B2i32(uint32(o)<=19)&(int32(base.Ui32(int32(786449))>>(uint(o)%32))&y)!=0{goto t
}
if c==0{b=x
goto g
}
if e!=0{goto u
}
E=c
v:ab= *(*int32)(unsafe.Add(a,_consts[25]))
m.T0[ab].(func(*base.Module,int32))(m,E)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f:ad= *_i32(a,uint32(l1)+4)
b=ad
g:if 20<uint32(b){d=b
goto c
}
if int32(1)<<(uint(b)%32)&1572866==0{d=b
goto c
}
F= *_i32(a,uint32(l1)+48)
if F==0{d=b
goto c
}
Fn15356(m,F)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l1)+4)
d=ag
c:switch d-3{case 0,5:r=d
goto h
default:}
f= *_i32(a,uint32(l1)+8)
if f==0{r=d
goto h
}
if e!=0{goto w
}
L=f
x:aj= *(*int32)(unsafe.Add(a,_consts[25]))
m.T0[aj].(func(*base.Module,int32))(m,L)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
y:al= *_i32(a,uint32(l1)+4)
r=al
h:switch r-1{case 0,2:goto z
default:}
i:an= *(*int32)(unsafe.Add(a,_consts[25]))
m.T0[an].(func(*base.Module,int32))(m,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
return
l:O= *_i32(a,uint32(s)+296)
e=O
goto m
n:Fn15703(m,l0,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
p:Fn15354(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
o:Fn15358(m,l1)
a=m.M
P=m.ExcPending
if P==0{return
}
a:return
q:Fn15704(m,l0,l)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto r
t:ae=int32(*_u8(a,uint32(o)+uint32(_consts[97])))
b=ae
goto g
u:z= -1
if c==0{p=z
goto j
}
h=e
A:if h==0{p=z
goto j
}
A= *_i32(a,uint32(h)+16)
if A!=0{goto B
}
C:C= *_i32(a,uint32(h)+20)
if C!=0{h=C
goto A
}
p=0
j:D=p
D:if D!=0{goto f
}
aa= *_i32(a,uint32(l1)+40)
E=aa
goto v
B:i=A
E:if uint32(c)<uint32(i+20){goto F
}
Z= *_i32(a,uint32(i)+4)
if!(uint32(Z)<uint32(c)){D=1
goto D
}
F:B= *_i32(a,uint32(i))
if B!=0{i=B
goto E
}
goto C
w:G= -1
if f==0{q=G
goto k
}
j=e
G:if j==0{q=G
goto k
}
H= *_i32(a,uint32(j)+16)
if H!=0{goto H
}
I:J= *_i32(a,uint32(j)+20)
if J!=0{j=J
goto G
}
q=0
k:K=q
J:if K!=0{goto y
}
ai= *_i32(a,uint32(l1)+8)
L=ai
goto x
H:k=H
K:if uint32(f)<uint32(k+20){goto L
}
ah= *_i32(a,uint32(k)+4)
if!(uint32(ah)<uint32(f)){K=1
goto J
}
L:I= *_i32(a,uint32(k))
if I!=0{k=I
goto K
}
goto I
z:g= *_i32(a,uint32(l0)+20)
if g==0{goto i
}
N= *_i32(a,uint32(g)+368)
if 99<N{goto i
}
am= *_i32(a,uint32(g)+372)
*_i32(a,uint32(l1)+24)=am
*_i32(a,uint32(g)+372)=l1
*_i32(a,uint32(g)+368)=N+1
return
}
func Fn15743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var u,k,b,v,g,c,l,h,w,n,S,o,T,d,x,e int32
var i,U,V,p,y,j,W,q,z,A,B,C,X,D,r,E int32
var F,G,Y,H,I,J,Z,K,aa,ab,ac,ad,s,t,L,ae int32
var N,O,af,ag,P,ah,ai,Q,f,R,aj int32
_=V
u=0
k= -1
if l1==u{f=k
goto b
}
b= *_i32(a,uint32(l1)+40)
if b==0{f=k
goto b
}
v= *_i32(a,uint32(l1)+52)
if v==0{f=k
goto b
}
g= *_i32(a,uint32(l0)+56)
c= *_i32(a,uint32(l1)+48)
if l2==0{goto f
}
if c<=0{goto c
}
l=c+1
h=u
g:w=h<<2
n= *_i32(a,uint32(b+l*g<<2+w+4))
if n<=0{goto a
}
S= *_i32(a,uint32(l1)+36)
if S<n{goto a
}
o= *_i32(a,uint32(w+v))
if l2!=o{goto h
}
i:H=n-1
*_i32(a,uint32(l0)+56)=H
I= *_i32(a,uint32(l0)+12)
if I==0{s=b
t=l
goto e
}
J= *_i32(a,uint32(l1)+44)
if J==0{s=b
t=l
goto e
}
Z= *_i32(a,uint32(l0)+16)
K=2
aa= *_i32(a,uint32(J+c*g<<(uint(K)%32)+h<<(uint(K)%32)))
m.T0[I].(func(*base.Module,int32,int32,int32,int32))(m,Z,l2,aa,l3)
a=m.M
ab=m.ExcPending
if ab!=0{goto d
}
ac= *_i32(a,uint32(l1)+48)
ad= *_i32(a,uint32(l1)+40)
s=ad
t=ac+1
e:L=2
ae= *_i32(a,uint32(s+H*t<<(uint(L)%32)))
switch ae-L{case 0:f=1
goto b
default:case 2:goto c
}
return 0
f:R=2
aj= *_i32(a,uint32(b+(c+1)*g<<(uint(R)%32)))
return base.B2i32(aj==R)
b:return f
c: *_i32(a,uint32(l0))= -1
*_i32(a,uint32(l0)+72)=g
O= *_i32(a,uint32(l0)+80)
if O!=0{goto j
}
k:P=Fn15578(m,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto d
}
*_i32(a,uint32(l0)+80)=P
if P!=0{goto l
}
Q= -5
*_i32(a,uint32(l0))=Q
f=Q
goto b
a:N=h+1
if N!=c{h=N
goto g
}
goto c
h:if o==0{goto a
}
T=int32(*_u8(a,uint32(l2)))
d=o
x=T
e=l2
m:i=x&255
U=int32(*_u8(a,uint32(d)))
if i!=U{goto n
}
X=int32(*_u8(a,uint32(e)+1))
D=d
r=X
E=e+1
o:F=D+1
if r&255!=0{d=F
x=r
e=E
goto m
}
G=F
p:Y=int32(*_u8(a,uint32(G)))
if Y!=0{goto a
}
goto i
n:V=base.B2i32(i==42)
if i==42{goto q
}
p=e
r:y=int32(*_u8(a,uint32(p)))
if y==0{goto a
}
if i==42{goto s
}
j=d
t:W=int32(*_u8(a,uint32(j)))
if W!=42{goto a
}
q=p
z=y
u:A=124
if z&255==A{D=j
r=A
E=q
goto o
}
B=q+1
C=int32(*_u8(a,uint32(B)))
if C!=0{q=B
z=C
goto u
}
G=j+1
goto p
q:p=d
goto r
s:j=e
goto t
d:return 0
j:af= *(*int32)(unsafe.Add(a,_consts[25]))
m.T0[af].(func(*base.Module,int32))(m,O)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
goto k
l:ai= *_i32(a,uint32(l0))
return ai
}
func Fn15788(m*base.Module,l0 int32)int32{a:=m.M
var A,h,b,s,i,l,t,n,d,o,u,p,e,q,v,r int32
var f,j,w,x,y,z,c,B,C,k,D,g int32
A=m.G0
h=A-16
m.G0=h
b= *_i32(a,uint32(l0)+4)
s=b+1
*_i32(a,uint32(l0)+4)=s
i=int32(*_u8(a,uint32(b)+1))
if uint32((i-48)&255)<10{l= -48
goto c
}
if uint32((i-65)&255)<6{l= -55
goto c
}
if 6<=uint32((i-97)&255){goto g
}
l= -87
c:t=b+2
*_i32(a,uint32(l0)+4)=t
n=(i+l)<<4
d=int32(*_u8(a,uint32(b)+2))
if 10<=uint32((d-48)&255){goto h
}
o=d+n-48
d:u=b+3
*_i32(a,uint32(l0)+4)=u
p=o<<4
e=int32(*_u8(a,uint32(b)+3))
if 10<=uint32((e-48)&255){goto i
}
q=e+p-48
e:v=4
*_i32(a,uint32(l0)+4)=b+v
r=q<<(uint(v)%32)
f=int32(*_u8(a,uint32(b)+4))
if 10<=uint32((f-48)&255){goto j
}
g=r+f-48
a:m.G0=h+16
return g
b:w=1450
*_i32(a,uint32(l0)+12)=w
x= *_i32(a,uint32(l0))
y=8501426
*_i32(a,uint32(h))=y
z= -1
c=0
B=Fn15158(m,c,c,c,c,c,14,w,3,c,y,x,c,j-x+1,9740734,h)
a=m.M
C=m.ExcPending
if C!=0{goto f
}
if 0<=B{g=z
goto a
}
*_i32(a,uint32(l0)+12)=2
k=0
Fn15147(m,k,k,k,14,k)
a=m.M
D=m.ExcPending
if D!=0{goto f
}
g=z
goto a
g:j=b
goto b
h:if!(6<=uint32((d-65)&255)){o=d+n-55
goto d
}
if 5<uint32((d-97)&255){j=s
goto b
}
o=d+n-87
goto d
i:if!(6<=uint32((e-65)&255)){q=e+p-55
goto e
}
if 5<uint32((e-97)&255){j=t
goto b
}
q=e+p-87
goto e
j:if!(6<=uint32((f-65)&255)){g=r+f-55
goto a
}
if 5<uint32((f-97)&255){j=u
goto b
}
g=r+f-87
goto a
f:return 0
}
func Fn15955(m*base.Module,l0 int32)int32{a:=m.M
var n int64
var o,p,q,c,D,E,F,G,H,k,I,J,r,d,K,L int32
var N,s,t,u,e,f,v,w,x,h,g,y,b,O,i,P int32
var Q,R,S,T,U,z,j,V,W,l,X,A,B,Y,Z,C int32
n=0
*_i64(a,uint32(l0)+184)=n
o= -1
*_i32(a,uint32(l0)+176)=o
*_i32(a,uint32(l0)+96)=o
*_i64(a,uint32(l0)+52)=n
p= *_i32(a,uint32(l0)+20)
if p==0{goto d
}
B=p
e:Y= *_i32(a,uint32(B)+48)
Fn15180(m,Y,10422,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
C=0
f:return C
d: *_i32(a,uint32(l0)+92)=1
q= *_i32(a,uint32(l0)+88)
if q!=0{b=q
goto b
}
c=Fn15884(m,9511338)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+88)=c
if c==0{goto g
}
s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+8)
e=c
h: *_i32(a,uint32(e)+12)=t
*_i32(a,uint32(e)+8)=u
*_i32(a,uint32(e)+4)=s
f= *_i32(a,uint32(e)+92)
if f==0{goto i
}
*_i32(a,uint32(f)+12)=t
*_i32(a,uint32(f)+8)=u
*_i32(a,uint32(f)+4)=s
v= *_i32(a,uint32(f)+88)
if v!=0{e=v
goto h
}
i:w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(l0)+16)
h=c
j: *_i32(a,uint32(h)+4)=w
*_i32(a,uint32(h)+24)=x
g= *_i32(a,uint32(h)+92)
if g==0{b=c
goto b
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=x
*_i32(a,uint32(g)+4)=w
y= *_i32(a,uint32(g)+88)
if y!=0{h=y
goto j
}
b=c
b: *_i32(a,uint32(b)+104)=1
O= *(*int32)(unsafe.Add(a,_consts[93]))
i=m.T0[O].(func(*base.Module,int32)int32)(m,84)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if i==0{goto k
}
z=0
base.MemoryFill(m,i,z,int32(84))
j= *_i32(a,uint32(b)+80)
*_i32(a,uint32(i)+60)=j
if j==z{goto l
}
V= *_i32(a,uint32(j))
*_i32(a,uint32(j))=V+1
l: *_i32(a,uint32(l0)+20)=i
W= *_i32(a,uint32(b)+80)
l=Fn15905(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+28)=l
if l==0{goto m
}
*_i32(a,uint32(b)+32)=1
A= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l))=A
B=A
goto e
a:return 0
g:E=Fn15578(m,9716496)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn15592(m,E,8448872)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
k=Fn15592(m,G,9822789)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0))
switch J-1{case 0:goto n
case 1:r=1818
goto c
default:}
o:if k==0{C= -1
goto f
}
L= *(*int32)(unsafe.Add(a,_consts[25]))
m.T0[L].(func(*base.Module,int32))(m,k)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return-1
c:d=0
Fn15894(m,l0,2,r,d,d,k,8447838,d,d,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto o
n:r=3069
goto c
k: *_i32(a,uint32(b)+16)=2
Q= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=Q+1
R= *_i32(a,uint32(b)+24)
S= *_i32(a,uint32(b)+8)
T= *_i32(a,uint32(b)+4)
Fn15147(m,R,S,T,16,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
return-1
m:return-1
}
func Fn16218(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,F,c,G,l,H,I,g,n,o,p,J,q,r,b,s int32
var K,i,L,N,t,u,O,P,h,v,w,x,y,Q,z,A int32
var d,B,R,j,S,T,U,V,W,X,Y,C,Z,e,D,aa int32
var ab,ac,ad,k,ae,af,E,ag int32
f=0
F=m.G0
c=F-32
m.G0=c
if l0==f{goto b
}
if l1<=1{goto h
}
l= *_i32(a,uint32(l0)+16)
if l==0{goto c
}
H= *_i32(a,uint32(l))
if H==4{goto c
}
Fn16215(m,l0,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c:g= *_i32(a,uint32(l0)+20)
if g<=0{goto i
}
n=1
o=g-n
*_i32(a,uint32(l0)+20)=o
p= *_i32(a,uint32(l0)+28)
if g!=n{goto j
}
q=f
k: *_i32(a,uint32(l0)+16)=q
r=p+o<<2
b= *_i32(a,uint32(r))
s=0
*_i32(a,uint32(r))=s
if b==s{i=f
goto d
}
K= *_i32(a,uint32(b))
if K==4{goto l
}
i=b
d:L= *_i32(a,uint32(l0)+12)
Fn16146(m,L,i)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=c+32
return
h: *_i32(a,uint32(c))=8536904
Fn16140(m,l0,12,9742251,c)
a=m.M
G=m.ExcPending
if G==0{goto b
}
a:return
l:t=l1+1
m:u= *_i32(a,uint32(l0)+16)
if u==0{goto e
}
O= *_i32(a,uint32(u))
if O==4{goto e
}
Fn16215(m,l0,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e:h= *_i32(a,uint32(l0)+20)
if h<=0{goto n
}
v=1
w=h-v
*_i32(a,uint32(l0)+20)=w
x= *_i32(a,uint32(l0)+28)
y=0
if h!=v{goto o
}
z=y
p: *_i32(a,uint32(l0)+16)=z
A=x+w<<2
d= *_i32(a,uint32(A))
B=0
*_i32(a,uint32(A))=B
if d==B{j=y
goto f
}
R= *_i32(a,uint32(d))
if R==4{goto q
}
j=d
f:S= *_i32(a,uint32(l0)+12)
Fn16146(m,S,j)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0)+12)
Fn16146(m,U,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(c)+16)=8922361
Fn16140(m,l0,11,9742251,c+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
i:i=f
goto d
j:J= *_i32(a,uint32(p+g<<2-8))
q=J
goto k
r:Fn16145(m,l0,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
q:X= *_i32(a,uint32(d)+24)
Y= *_i32(a,uint32(b)+24)
C=Fn15592(m,X,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e= *_i32(a,uint32(l0)+12)
if C!=0{k=e
goto g
}
*_i32(a,uint32(l0)+8)=15
D=0
if e==D{k=D
goto g
}
aa= *_i32(a,uint32(e)+132)
ab= *_i32(a,uint32(e)+128)
Fn15147(m,aa,0,ab,12,e+136)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+12)
k=ad
g:ae= *_i32(a,uint32(b)+24)
*_i32(a,uint32(d)+24)=ae
*_i32(a,uint32(b)+24)=C
Fn16146(m,k,d)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
E=t-1
if 2<uint32(E){t=E
goto m
}
goto r
n:j=0
goto f
o:Q= *_i32(a,uint32(x+h<<2-8))
z=Q
goto p
}
func Fn16943(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,d,f,p,q,g,b,r,s,t,h,u,i,j,v,w int32
var k,x,y,l,z,A,B,n,C,e int32
var c,D,E,F,G,H,I,J,K int64
o=m.G0
d=o-16
m.G0=d
f= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(f)+116)
q=int32(*_u8(a,uint32(p)+40))
if q&8!=0{goto b
}
g= *_i32(a,uint32(f))
if g<772{goto b
}
if g==65536{goto b
}
c=2314885530818453536
*_i64(a,uint32(l1)+56)=c
*_i64(a,uint32(l1)+48)=c
*_i64(a,uint32(l1)+40)=c
*_i64(a,uint32(l1)+32)=c
*_i64(a,uint32(l1)+24)=c
*_i64(a,uint32(l1)+16)=c
*_i64(a,uint32(l1)+8)=c
*_i64(a,uint32(l1))=c
b=l1- -64
r= *_i32(a,uint32(l0)+116)
if uint32(r-43)<=1{goto e
}
t=int32(*(*uint16)(unsafe.Add(a,_consts[98])))
*_u16(a,uint32(b)+32)=uint16(t)
H= *(*int64)(unsafe.Add(a,_consts[99]))
*_i64(a,uint32(b)+24)=H
I= *(*int64)(unsafe.Add(a,_consts[100]))
*_i64(a,uint32(b)+16)=I
J= *(*int64)(unsafe.Add(a,_consts[101]))
*_i64(a,uint32(b)+8)=J
K= *(*int64)(unsafe.Add(a,_consts[102]))
*_i64(a,uint32(b))=K
f:h=l1+98
u= *_i32(a,uint32(l0)+116)
switch u-33{case 0,10:goto g
default:}
j=d+12
v=Fn16497(m,l0,h,64,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto c
}
k=j
h: *_i32(a,uint32(l2))=l1
x= *_i32(a,uint32(k))
*_i32(a,uint32(l3))=x+98
e=1
d:m.G0=d+16
return e
c:e=0
goto d
b:y= *_i32(a,uint32(l0)+292)
l=Fn17205(m,y,3,0,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if 0<l{goto i
}
Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9133899,305,9143291)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
n=0
Fn16899(m,l0,80,786691,n,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
e:s=int32(*(*uint16)(unsafe.Add(a,_consts[103])))
*_u16(a,uint32(b)+32)=uint16(s)
D= *(*int64)(unsafe.Add(a,_consts[104]))
*_i64(a,uint32(b)+24)=D
E= *(*int64)(unsafe.Add(a,_consts[105]))
*_i64(a,uint32(b)+16)=E
F= *(*int64)(unsafe.Add(a,_consts[106]))
*_i64(a,uint32(b)+8)=F
G= *(*int64)(unsafe.Add(a,_consts[107]))
*_i64(a,uint32(b))=G
goto f
g:i= *_i32(a,uint32(l0)+1852)
if i!=0{goto j
}
k:k=l0+1852
goto h
j:base.MemoryCopy(m,h,l0+1788,i)
goto k
a:return 0
i: *_i32(a,uint32(l3))=l
e=1
goto d
}
func Fn16994(m*base.Module,l0 int32)int32{a:=m.M
var e,F,b,o,p,q,G,H,I,J,K,L,N,O,P,r int32
var Q,s,R,S,t,T,d,u,v,U,V,f,g,h,w,x int32
var y,i,z,j,k,W,A,X,Y,B,Z,C,aa,ab,l,ac int32
var ad,ae,af,n,ag,D,ah,ai,aj,ak,E,al,c int32
e=0
F=m.G0
b=F-16
m.G0=b
*_i32(a,uint32(b)+12)=e
*_u8(a,uint32(b)+11)=uint8(e)
o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(o)+420)
if p==e{goto c
}
q= *_i32(a,uint32(l0)+916)
if q==0{goto c
}
G= *_i32(a,uint32(l0)+32)
H= *_i32(a,uint32(l0)+920)
I= *_i32(a,uint32(o)+424)
J=m.T0[p].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,G,b+12,b+11,q,H,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
switch J{case 0:goto e
default:case 3:goto c
}
Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9123781,2452,8710173)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
n=0
Fn16899(m,l0,120,235,n,n)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=n
b:m.G0=b+16
return c
f:Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9123781,2435,8710173)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
E=0
Fn16899(m,l0,80,786691,E,E)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c=k
goto b
c:D=1
ah= *_i32(a,uint32(l0)+1896)
ai= *_i32(a,uint32(ah)+760)
if ai==0{c=D
goto b
}
*_i32(a,uint32(l0)+2236)=0
c=D
goto b
e:L= *_i32(a,uint32(l0)+908)
Fn18829(m,L,9123781,2405)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+12)
P=int32(*_u8(a,uint32(b)+11))
r=Fn18843(m,O,P,9123781,2406)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l0)+908)=r
if r==0{goto g
}
d=int32(*_u8(a,uint32(b)+11))
*_i32(a,uint32(l0)+912)=d
*_i32(a,uint32(l0)+904)=0
u= *_i32(a,uint32(l0)+1896)
v= *_i32(a,uint32(u)+760)
if v!=0{goto h
}
*_i32(a,uint32(l0)+2236)=0
A=1
X= *_i32(a,uint32(l0)+952)
if X!=0{c=A
goto b
}
Y= *_i32(a,uint32(b)+12)
B=Fn18843(m,Y,d,9123781,2439)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
C= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(C)+760)=B
if B==0{goto i
}
ad=int32(*_u8(a,uint32(b)+11))
*_i32(a,uint32(C)+764)=ad
c=A
goto b
a:return 0
g:s=0
*_i32(a,uint32(l0)+912)=s
Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9123781,2409,8710173)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
t=0
Fn16899(m,l0,80,786691,t,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=s
goto b
h:U= *_i32(a,uint32(u)+764)
if U!=d{goto j
}
V= *_i32(a,uint32(b)+12)
f=0
if d==f{j=f
goto d
}
g=V
h=v
w=d
k:x=int32(*_u8(a,uint32(g)))
y=int32(*_u8(a,uint32(h)))
if x==y{goto l
}
j=x-y
d:if j==0{c=1
goto b
}
j:k=0
*_i32(a,uint32(l0)+2236)=k
W= *_i32(a,uint32(l0)+952)
if W==k{goto f
}
c=1
goto b
l:i=1
z=w-i
if z!=0{g=g+i
h=h+i
w=z
goto k
}
j=f
goto d
i:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9123781,2442,8710173)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
l=0
Fn16899(m,l0,80,786691,l,l)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c=l
goto b
}
func Fn17647(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var x,d,y,g,o,h,p,c,b,z,A,B,C,D,q,r int32
var e,s,E,F,k,G,H,I,t,u,J,K,i,L,N,O int32
var P,Q,j,R,v,w,S,T,U,V,f,W,X,Y,l,Z int32
var n int32
x=m.G0
d=x-16
m.G0=d
if l5==0{goto h
}
y= *_i32(a,uint32(l5)+48)
g=y
i:if l2==0{goto j
}
if l2<0{goto c
}
if base.B2i32(l2==1)&base.B2i32(0<l3)!=0{goto c
}
h=0
p=l2+7
c=int32(uint32(p)>>3)
b=Fn18826(m,c,9132514,45)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b==0{f=h
goto b
}
if l0!=0{goto k
}
J=Fn19282(m,g,b,c,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<=0{f=h
goto b
}
d:i=p&7
if l3<0{goto l
}
if l3!=0{goto m
}
Q=int32(*_u8(a,uint32(b)))
j=int32(int64(Q)|int64(int32(1)<<(uint(i)%32)))
e:R=int32(int64(int32(510)<<(uint(i)%32))^int64(int32(-1)))&j
*_u8(a,uint32(b))=uint8(R)
if l4!=0{goto n
}
o:U=Fn17317(m,b,c,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f=base.B2i32(U!=0)
b:Fn18831(m,b,c,9132514,93)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
n=f
g:m.G0=d+16
return n
h:g=0
goto i
c:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9132514,98,9007497)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
l=0
Fn17930(m,3,118,l,l)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
n=l
goto g
j:if l3!= -1{goto c
}
if l4!=0{goto c
}
o=0
*_i32(a,uint32(l1)+4)=o
*_i32(a,uint32(l1)+12)=o
n=1
goto g
a:return 0
k:A=Fn19278(m,g,b,c,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<=0{f=h
goto b
}
if l0!=1{goto d
}
C=Fn19282(m,g,d+15,1,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C<=0{f=h
goto b
}
q=int32(*_u8(a,uint32(d)+15))
if uint32(q)<42{goto p
}
if 83<uint32(q){goto q
}
r=255
r: *_u8(a,uint32(b))=uint8(r)
q:if c==1{goto d
}
e=b
s=c-1
s:E=Fn19282(m,g,d+15,1,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E<=0{f=h
goto b
}
k=int32(*_i8(a,uint32(d)+15))
if k<0{goto t
}
if uint32(k)<=41{goto u
}
if 83<uint32(k){goto f
}
I=255
*_u8(a,uint32(e+1))=uint8(I)
f:t=1
u=s-t
if u!=0{e=e+t
s=u
goto s
}
goto d
p:r=0
goto r
t:G=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(e+1))=uint8(G)
goto f
u:H=0
*_u8(a,uint32(e+1))=uint8(H)
goto f
l:L=int32(*_u8(a,uint32(b)))
j=L
goto e
m:if i!=0{P=int32(*_u8(a,uint32(b)))
j=int32(int64(P)|int64(int32(3)<<(uint(i-1)%32)))
goto e
}
N=int32(*_u8(a,uint32(b)+1))
O=N|128
*_u8(a,uint32(b)+1)=uint8(O)
j=1
goto e
n:v=1
w=b+c-v
S=int32(*_u8(a,uint32(w)))
T=S|v
*_u8(a,uint32(w))=uint8(T)
goto o
}
func Fn18787(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,V,f,H,W,u,X,Y,Z,I,aa,J,ab,K,L,ac int32
var v,N,ad,w,b,O,ae,g,x,h,y,j,af,ag,ah,k int32
var P,l,n,z,ai,Q,A,o,aj,ak,al,p,B,am,an,d int32
var C,D,E,ao,R,F,q,ap,aq,ar,r,i,s,S,as,at int32
var au,av,aw,G,ax,ay,T,U,t,az,c int32
_=ax
e=0
V=m.G0
f=V-48
m.G0=f
H= *_i32(a,uint32(l2))
*_i32(a,uint32(l1))=H
W= *_i32(a,uint32(l2)+4)
if W==e{goto j
}
u=Fn18740(m,H)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if u==0{c=e
goto b
}
if 18<=uint32(l0){goto k
}
J= *_i32(a,uint32(u))
if J==0{c=e
goto b
}
ab= *_i32(a,uint32(J))
if base.B2i32(ab==1)==0{c=e
goto b
}
K=u+l0<<2
L= *_i32(a,uint32(K)+4)
if L==0{goto l
}
ac= *_i32(a,uint32(L))
v=ac
m:N= *_i32(a,uint32(l2)+4)
if N==0{goto n
}
ad= *_i32(a,uint32(N))
w=ad
o:if w<v{goto p
}
b=v
q:if 0<b{goto r
}
c=base.B2i32(b==0)
b:m.G0=f+48
return c
j:c=1
goto b
a:return 0
k:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9134398,37,8809639)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
I=0
Fn17930(m,15,524550,I,I)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=e
goto b
l:v= -1
goto m
n:w= -1
goto o
p:b=w
goto q
r:if 10<=uint32(b){goto s
}
g=f
t:x=g
h=e
u:y= *_i32(a,uint32(K+4))
j=0
if y==j{k=j
goto c
}
if h<0{k=j
goto c
}
af= *_i32(a,uint32(y))
if af<=h{k=j
goto c
}
ag= *_i32(a,uint32(y)+4)
ah= *_i32(a,uint32(ag+h<<2))
k=ah
c: *_i32(a,uint32(x))=k
P=h+1
if b!=P{x=x+4
h=P
goto u
}
l=b-1
n=0
z= *_i32(a,uint32(l1)+4)
if z==n{B=n
goto f
}
if z==0{goto v
}
ai= *_i32(a,uint32(z))
Q=ai
w:if Q<b{B=n
goto f
}
A= *_i32(a,uint32(l1)+4)
o=0
if A==o{p=o
goto d
}
if l<0{p=o
goto d
}
aj= *_i32(a,uint32(A))
if aj<=l{p=o
goto d
}
ak= *_i32(a,uint32(A)+4)
al= *_i32(a,uint32(ak+l<<2))
p=al
d:B=p
f:am=Fn18788(m,l1,l,B)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{t=n
goto g
}
d=0
C=g
x:D=0
E= *_i32(a,uint32(l2)+4)
if E==D{i=D
goto h
}
if E==0{goto y
}
ao= *_i32(a,uint32(E))
R=ao
z:if R<=d{i=D
goto h
}
F= *_i32(a,uint32(l2)+4)
q=0
if F==q{r=q
goto e
}
if d<0{r=q
goto e
}
ap= *_i32(a,uint32(F))
if ap<=d{r=q
goto e
}
aq= *_i32(a,uint32(F)+4)
ar= *_i32(a,uint32(aq+d<<2))
r=ar
e:i=r
h: *_i32(a,uint32(f)+44)=i
s= *_i32(a,uint32(C))
if s==0{G=i
goto i
}
S= *_i32(a,uint32(s)+20)
if S==0{G=i
goto i
}
as= *_i32(a,uint32(s))
at= *_i32(a,uint32(s)+4)
au=m.T0[S].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l1,l2,f+44,d,as,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto A
}
aw= *_i32(a,uint32(f)+44)
G=aw
i:ax=Fn18788(m,l1,d,G)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
T=1
U=d+T
if b!=U{d=U
C=C+4
goto x
}
t=T
g:if f==g{c=t
goto b
}
Fn18829(m,g,9134398,336)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c=t
goto b
B:c=e
goto b
s:O=Fn18720(m,b,4,9134398,304)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if O==0{goto B
}
g=O
goto t
v:Q= -1
goto w
y:R= -1
goto z
A:t=0
goto g
}
func Fn19233(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var s,A,B,C,b,t,d,D,E,F,i,G,H,I,J,K int32
var L,N,O,P,f,g,Q,j,u,v,k,h,R,e,S,l int32
var T,U,V,W,X,Y,w,c,Z,aa,ab,x,ac,ad,n,ae int32
var af,ag,ah,ai,aj,ak,al,y,am,an,ao,o,ap int32
var p,aq,z,q,r int64
_=N
s=0
A=m.G0
B=m.G4
if A-B<65536{goto g
}
C=m.G0
b=C-32
m.G0=b
if l1==0{goto a
}
if l0==0{goto a
}
if l2<=0{goto a
}
if l3==0{goto a
}
t= *_i32(a,uint32(l0)+4)
if t==0{goto a
}
d=t+l2&3<<4
D= *_i32(a,uint32(d)+4)
E= *_i32(a,uint32(D))
if base.B2i32(E==1)==0{goto a
}
F= *_i32(a,uint32(d)+12)
if F==0{goto e
}
i=0
*_u8(a,uint32(b)+20)=uint8(i)
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+16)=i
G=1
*_u8(a,uint32(b)+20)=uint8(G)
H= *(*int32)(unsafe.Add(a,_consts[108]))
*_i32(a,uint32(b)+16)=H
*_i32(a,uint32(d)+12)=i
I= *_i32(a,uint32(d))
Fn19016(m,I,11838,b+8)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d)+8)=K
L=int32(*_u8(a,uint32(b)+20))
if L==0{goto e
}
N=27910804
O= *(*int32)(unsafe.Add(a,_consts[108]))
P= *_i32(a,uint32(b)+16)
*(*int32)(unsafe.Add(a,_consts[108]))=O+P
e:f= *_i32(a,uint32(d))
p=base.I64_extend_i32_u(l2)
g=0
if f==g{e=g
goto c
}
Q= *_i32(a,uint32(f)+16)
if Q==0{e=g
goto c
}
aq= *_i64(a,uint32(f)+8)
if uint64(aq)<uint64(p){e=g
goto c
}
j= *_i32(a,uint32(f)+20)
if j==0{h=j
goto d
}
u= *_i32(a,uint32(f))
if u<2{h=j
goto d
}
z=base.I64_extend_i32_u(u)
v=j
q=z
r=z<<2-4
h:k= *_i32(a,uint32(v+base.I32_wrap_i64(int64(uint64(p)>>(uint(r)%64)))&15<<2))
if k==0{h=k
goto d
}
if 2<uint64(q){v=k
q=q-1
r=r-4
goto h
}
h=k
d:if h==0{e=g
goto c
}
R= *_i32(a,uint32(h+base.I32_wrap_i64(p)&15<<2))
e=R
c:if e==0{o=s
goto f
}
if l4==0{goto i
}
w=Fn37997(m,l3)
a=m.M
c=Fn18826(m,w+24,9118368,1009)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if c==0{o=s
goto f
}
*_i32(a,uint32(c)+16)=l6
*_i32(a,uint32(c)+12)=l5
*_i32(a,uint32(c)+8)=l4
*_i32(a,uint32(c))=l1
*_i32(a,uint32(c)+4)=c+20
aa=m.T0[l5].(func(*base.Module,int32)int32)(m,l4)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa!=0{goto j
}
k:o=c
f:Fn18829(m,o,9118368,1032)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
a:m.G0=b+32
return
g:base.Wasm_trap_unreachable()
for{}
b:return
i: *_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+12)=l3
S= *_i32(a,uint32(e)+8)
l=Fn18715(m,S,b+8)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if l==0{goto a
}
U= *_i32(a,uint32(l)+8)
V= *_i32(a,uint32(l)+16)
m.T0[V].(func(*base.Module,int32))(m,U)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
Fn18829(m,l,9118368,232)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
Y= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=Y-1
goto a
j:x=w+1
if x!=0{goto l
}
m:ad= *_i32(a,uint32(e)+8)
n=Fn18714(m,ad,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if n!=0{goto n
}
aj= *_i32(a,uint32(e)+8)
ak= *_i32(a,uint32(aj)+56)
if ak==0{goto o
}
am= *_i32(a,uint32(c)+8)
an= *_i32(a,uint32(c)+16)
m.T0[an].(func(*base.Module,int32))(m,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
goto k
l:ac= *_i32(a,uint32(c)+4)
base.MemoryCopy(m,ac,l3,x)
goto m
n:af= *_i32(a,uint32(n)+8)
ag= *_i32(a,uint32(n)+16)
m.T0[ag].(func(*base.Module,int32))(m,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
Fn18829(m,n,9118368,232)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
goto a
o:al= *_i32(a,uint32(d)+8)
y=al+1
*_i32(a,uint32(d)+8)=y
if uint32(y)<128{goto a
}
*_i32(a,uint32(d)+12)=1
goto a
}
func Fn19236(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,B,b,d,C,o,h,p,D,q,E,r,F,k,c,G int32
var H,I,J,s,K,L,N,O,t,P,u,l,v,Q,w,R int32
var S,T,U,V,W,X,i,Y,x,j,y,Z,z,A,aa,ab int32
var ac,ad,ae,af,ag,f,g,ah,ai,n int32
e=0
B=m.G0
b=B-48
m.G0=b
if l1==e{n=e
goto c
}
d=Fn19438(m,11841)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if d!=0{goto f
}
g:if d!=0{goto h
}
i:if d==0{n=e
goto c
}
o=l1-1
j:h=o+1
p=int32(*_i8(a,uint32(h)))
if uint32(p)<=127{goto k
}
q=0
l:if q!=0{o=h
goto j
}
*_i32(a,uint32(b)+44)=h
E=int32(*_u8(a,uint32(h)))
if E==0{goto d
}
r=Fn18826(m,24,9131281,361)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if r==0{goto e
}
k=h
c=r
m: *_i64(a,uint32(c)+16)=0
G=int32(*_u8(a,uint32(c)+12))
H=G&254
*_u8(a,uint32(c)+12)=uint8(H)
I=Fn19238(m,l0,b+44,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{f=c
g=e
goto b
}
s=0
*_i32(a,uint32(c)+8)=s
K= *_i32(a,uint32(c))
if K==s{goto n
}
t= *_i32(a,uint32(b)+44)
P=int32(*_u8(a,uint32(t)))
if P==61{goto o
}
*_i32(a,uint32(c)+16)=1
*_i32(a,uint32(c)+4)=0
p:W=Fn19448(m,d,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{f=c
g=e
goto b
}
i= *_i32(a,uint32(b)+44)
Y=int32(*_u8(a,uint32(i)))
if Y==44{goto q
}
ab=int32(*_u8(a,uint32(i)))
if ab==0{goto d
}
Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9131281,392,8392689)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+32)=i
Fn17930(m,55,110,8607280,b+32)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e:f=0
g=e
b:Fn18829(m,f,9131281,399)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if d!=0{goto r
}
s:Fn19451(m,d,11844)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
n=g
c:m.G0=b+48
return n
a:return 0
f: *_i32(a,uint32(d)+20)=11842
goto g
h: *_i32(a,uint32(d)+24)=11843
goto i
k:D=int32(*_u16(a,uint32(p<<1)+uint32(_consts[109])))
q=base.B2i32(8&D!=0)
goto l
d:af=Fn19240(m,l0,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
f=0
g=af
goto b
n:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9131281,370,8392689)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b))=k
Fn17930(m,55,108,8607267,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
f=c
g=e
goto b
o:u=t
t:l=u+1
v=int32(*_i8(a,uint32(l)))
if uint32(v)<=127{goto u
}
w=0
v:if w!=0{u=l
goto t
}
*_i32(a,uint32(b)+44)=l
R=Fn19239(m,l0,b+44,c,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto p
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9131281,376,8392689)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+16)=k
Fn17930(m,55,107,8607280,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f=c
g=e
goto b
u:Q=int32(*_u16(a,uint32(v<<1)+uint32(_consts[109])))
w=base.B2i32(8&Q!=0)
goto v
q:x=i
w:j=x+1
y=int32(*_i8(a,uint32(j)))
if uint32(y)<=127{goto x
}
z=0
y:if z!=0{x=j
goto w
}
*_i32(a,uint32(b)+44)=j
A=Fn18826(m,24,9131281,361)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if A==0{goto e
}
k=j
c=A
goto m
x:Z=int32(*_u16(a,uint32(y<<1)+uint32(_consts[109])))
z=base.B2i32(8&Z!=0)
goto y
r: *_i32(a,uint32(d)+24)=11843
goto s
}
func Fn19303(m*base.Module,l0 int32)int32{a:=m.M
var z,c,b,A,B,C,D,E,F,G,l,g,n,H,I,J int32
var K,L,N,O,P,Q,o,R,p,f,q,r,i,d,S,T int32
var U,V,s,j,W,X,Y,Z,aa,t,u,ab,v,ac,ad,w int32
var ae,x,af,ag,ah,e,y,h,ai,aj,ak,al,am,an,ao,ap int32
var k int32
_,_,_,_=N,ac,ag,aj
z=m.G0
c=z-1472
m.G0=c
b=Fn18839(m,l0,9137603)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b==0{goto k
}
E= *_i32(a,uint32(b)+68)
if E<0{goto l
}
G=Fn37920(m,b)
a=m.M
l= *_i32(a,uint32(b)+56)
if G==0{g=l
goto d
}
Fn37921(m,b)
a=m.M
g=l
d:if g<0{goto m
}
n=g
n:H=Fn14066(m,n,c+48)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H<0{goto o
}
P= *_i32(a,uint32(c)+72)
if P&61440!=32768{goto p
}
Q= *_i32(a,uint32(c)+96)
o=Q
q: *_i32(a,uint32(b)+72)= -1
*_i32(a,uint32(b)+44)=0
R= *_i32(a,uint32(b))
*_i32(a,uint32(b))=R|64
p=0
f=o
r:if 1281<=f{goto s
}
q=f
t:if f<=0{goto u
}
r=q
v:i=p
e:d=Fn37944(m,c+192,1,r,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+68)
if T<0{goto w
}
V=Fn37920(m,b)
a=m.M
s= *_i32(a,uint32(b))
if V==0{j=s
goto f
}
Fn37921(m,b)
a=m.M
j=s
f:if int32(uint32(j)>>5)&1==0{goto g
}
W= *(*int32)(unsafe.Add(a,_consts[29]))
if W!=27{goto g
}
X= *_i32(a,uint32(b)+68)
if 0<=X{goto x
}
aa= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aa& -49
h:if d==0{goto e
}
y:t=c+192
u=Fn19274(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if u==0{goto i
}
v= *_i32(a,uint32(u)+12)
if v==0{goto i
}
ac=m.T0[v].(func(*base.Module,int32,int32,float64)int32)(m,t,d,base.F64_convert_i32_s(d))
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
z:e=d+i
if 0<f{goto A
}
if e<2147482368{i=e
goto e
}
h=e
b:Fn18832(m,c+192,1280)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn37923(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn19277(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{k=h
goto j
}
Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9131806,178,8943787)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(c)+32)=l0
Fn17930(m,36,118,8607864,c+32)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
B:k= -1
j:m.G0=c+1472
return k
a:return 0
k:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9131806,106,8943787)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(c))=l0
Fn17930(m,36,121,8607864,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto B
l:F= *_i32(a,uint32(b)+56)
g=F
goto d
m: *(*int32)(unsafe.Add(a,_consts[29]))=8
n= -1
goto n
o:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9131806,113,8943787)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(c)+16)=l0
Fn17930(m,36,113,8607864,c+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn37923(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
k= -1
goto j
p:o=256
goto q
s:q=1024
goto t
u:r=1280
goto v
g:if d==0{h=i
goto b
}
goto y
w:U= *_i32(a,uint32(b))
j=U
goto f
x:Y=Fn37920(m,b)
a=m.M
Z= *_i32(a,uint32(b))
*_i32(a,uint32(b))=Z& -49
if Y==0{goto h
}
Fn37921(m,b)
a=m.M
goto h
i:w=Fn18739(m,0,5)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if w==0{goto c
}
x=Fn19275(m,0,w)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if d<=0{goto c
}
if x==0{goto c
}
ag=Fn19267(m,x,t,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:goto z
A:y=f-d
if y<=0{h=e
goto b
}
if e<=2147482367{p=e
f=y
goto r
}
h=e
goto b
}
func Fn19383(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,aw,e,k,ax,ay,az,f,A,aA,aB,aC,g,L,aD,aE int32
var aF,aG,aH,aI,aJ,l,n,N,O,P,Q,R,aK,o,p,S int32
var T,U,V,W,aL,aM,X,aN,Y,q,aO,aP,aQ,B,C,aR int32
var aS,aT,D,r,aU,aV,aW,E,aX,aY,s,t,Z,aa,ab,ac int32
var ad,aZ,u,v,ae,af,ag,ah,ai,a0,w,x,aj,ak,al,am int32
var an,a1,j,b,a2,ao,F,G,ap,a3,a4,a5,i,H,I,aq int32
var a6,a7,a8,y,J,K,ar,a9,ba,bb,z,h,bc,bd,as,be int32
var at,bf,bg,bh,au,bi,bj,bk,bl,av,bm,d int32
_=bg
c=0
if l1==c{d=c
goto a
}
if l2==0{d=c
goto a
}
if l3==0{d=c
goto a
}
if l1==0{goto r
}
aw= *_i32(a,uint32(l1))
e=aw
s:if e<2{d=c
goto a
}
k=0
if l1==k{f=k
goto e
}
ax= *_i32(a,uint32(l1))
if ax<=k{f=k
goto e
}
ay= *_i32(a,uint32(l1)+4)
az= *_i32(a,uint32(ay+0))
f=az
e:A=0
if l1==A{g=A
goto f
}
aA= *_i32(a,uint32(l1))
if aA<=1{g=A
goto f
}
aB= *_i32(a,uint32(l1)+4)
aC= *_i32(a,uint32(aB+4))
g=aC
f:L= *_i32(a,uint32(l0)+28)
if f|L==0{d=c
goto a
}
aD= *_i32(a,uint32(l0)+32)
if g|aD==0{d=c
goto a
}
if f!=0{goto t
}
u:if g!=0{goto v
}
w:aJ= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=aJ+1
l=0
if l1==l{goto g
}
n= *_i32(a,uint32(l1))
if n<=l{goto g
}
N= *_i32(a,uint32(l1)+4)
if n-1!=l{goto x
}
Q=n
R=l
y: *_i32(a,uint32(l1))=R
aK= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=base.B2i32(aK!=0)|base.B2i32(Q<3)
g:o=0
if l1==o{goto h
}
p= *_i32(a,uint32(l1))
if p<=o{goto h
}
S= *_i32(a,uint32(l1)+4)
if p-1!=o{goto z
}
V=p
W=o
A: *_i32(a,uint32(l1))=W
aL= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=base.B2i32(aL!=0)|base.B2i32(V<3)
h:if l2==0{goto B
}
aM= *_i32(a,uint32(l2))
X=aM
C:if X!=e{goto c
}
if l3==0{goto D
}
aN= *_i32(a,uint32(l3))
Y=aN
E:if e!=Y+1{goto c
}
q=0
if l2==q{B=q
goto i
}
aO= *_i32(a,uint32(l2))
if aO<=q{B=q
goto i
}
aP= *_i32(a,uint32(l2)+4)
aQ= *_i32(a,uint32(aP+0))
B=aQ
i:C=0
if l2==C{D=C
goto j
}
aR= *_i32(a,uint32(l2))
if aR<=1{D=C
goto j
}
aS= *_i32(a,uint32(l2)+4)
aT= *_i32(a,uint32(aS+4))
D=aT
j:r=0
if l3==r{E=r
goto k
}
aU= *_i32(a,uint32(l3))
if aU<=r{E=r
goto k
}
aV= *_i32(a,uint32(l3)+4)
aW= *_i32(a,uint32(aV+0))
E=aW
k:aX=Fn19374(m,l0,B,D,E)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if aX==0{d=c
goto a
}
s=0
if l2==s{goto l
}
t= *_i32(a,uint32(l2))
if t<=s{goto l
}
Z= *_i32(a,uint32(l2)+4)
if t-1!=s{goto F
}
ac=t
ad=s
G: *_i32(a,uint32(l2))=ad
aZ= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=base.B2i32(aZ!=0)|base.B2i32(ac<3)
l:u=0
if l2==u{goto m
}
v= *_i32(a,uint32(l2))
if v<=u{goto m
}
ae= *_i32(a,uint32(l2)+4)
if v-1!=u{goto H
}
ah=v
ai=u
I: *_i32(a,uint32(l2))=ai
a0= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=base.B2i32(a0!=0)|base.B2i32(ah<3)
m:w=0
if l3==w{goto c
}
x= *_i32(a,uint32(l3))
if x<=w{goto c
}
aj= *_i32(a,uint32(l3)+4)
if x-1!=w{goto J
}
am=x
an=w
K: *_i32(a,uint32(l3))=an
a1= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l3)+8)=base.B2i32(a1!=0)|base.B2i32(am<3)
c:j= *_i32(a,uint32(l0)+72)
if e==2{goto n
}
b=Fn19436(m,e)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if b!=0{goto L
}
M:if b!=0{goto N
}
O:if b==0{d=c
goto a
}
ao=e-2
P:F=0
if l1==F{i=F
goto o
}
G= *_i32(a,uint32(l1))
if G==0{i=F
goto o
}
ap=G-1
*_i32(a,uint32(l1))=ap
a3= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=base.B2i32(a3!=0)|base.B2i32(G<3)
a4= *_i32(a,uint32(l1)+4)
a5= *_i32(a,uint32(a4+ap<<2))
i=a5
o:H=0
if l2==H{y=H
goto p
}
I= *_i32(a,uint32(l2))
if I==0{y=H
goto p
}
aq=I-1
*_i32(a,uint32(l2))=aq
a6= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=base.B2i32(a6!=0)|base.B2i32(I<3)
a7= *_i32(a,uint32(l2)+4)
a8= *_i32(a,uint32(a7+aq<<2))
y=a8
p:J=0
if l3==J{z=J
goto q
}
K= *_i32(a,uint32(l3))
if K==0{z=J
goto q
}
ar=K-1
*_i32(a,uint32(l3))=ar
a9= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l3)+8)=base.B2i32(a9!=0)|base.B2i32(K<3)
ba= *_i32(a,uint32(l3)+4)
bb= *_i32(a,uint32(ba+ar<<2))
z=bb
q:if i==0{goto d
}
if y==0{goto d
}
if z==0{goto d
}
h=Fn18827(m,20,9134176,795)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
if h==0{goto d
}
*_i32(a,uint32(h)+8)=z
*_i32(a,uint32(h)+4)=y
*_i32(a,uint32(h))=i
bd= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i)+16)=bd|4
as= *_i32(a,uint32(h)+4)
be= *_i32(a,uint32(as)+16)
*_i32(a,uint32(as)+16)=be|4
at= *_i32(a,uint32(h)+8)
bf= *_i32(a,uint32(at)+16)
*_i32(a,uint32(at)+16)=bf|4
bg=Fn19448(m,b,h)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
au=ao-1
if au!=0{ao=au
goto P
}
*_i32(a,uint32(l0)+72)=b
bi=Fn19394(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
if bi!=0{goto n
}
*_i32(a,uint32(l0)+72)=j
d:if b!=0{goto Q
}
R:Fn19451(m,b,11906)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
return 0
a:return d
r:e= -1
goto s
t:Fn17305(m,L)
a=m.M
aE=m.ExcPending
if aE==0{*_i32(a,uint32(l0)+28)=f
aF= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=aF|4
goto u
}
b:return 0
v:aG= *_i32(a,uint32(l0)+32)
Fn17305(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
*_i32(a,uint32(l0)+32)=g
aI= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=aI|4
goto w
x:O=(n+ -1)<<2
if O!=0{goto S
}
T:P= *_i32(a,uint32(l1))
Q=P
R=P-1
goto y
S:base.MemoryCopy(m,N+0,N+4,O)
goto T
z:T=(p+ -1)<<2
if T!=0{goto U
}
V:U= *_i32(a,uint32(l1))
V=U
W=U-1
goto A
U:base.MemoryCopy(m,S+0,S+4,T)
goto V
B:X= -1
goto C
D:Y= -1
goto E
F:aa=(t+ -1)<<2
if aa!=0{goto W
}
X:ab= *_i32(a,uint32(l2))
ac=ab
ad=ab-1
goto G
W:base.MemoryCopy(m,Z+0,Z+4,aa)
goto X
H:af=(v+ -1)<<2
if af!=0{goto Y
}
Z:ag= *_i32(a,uint32(l2))
ah=ag
ai=ag-1
goto I
Y:base.MemoryCopy(m,ae+0,ae+4,af)
goto Z
J:ak=(x+ -1)<<2
if ak!=0{goto aa
}
ab:al= *_i32(a,uint32(l3))
am=al
an=al-1
goto K
aa:base.MemoryCopy(m,aj+0,aj+4,ak)
goto ab
n:if j!=0{goto ac
}
ad: *_i32(a,uint32(l0)+8)=base.B2i32(e!=2)
av=1
bm= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=bm+av
d=av
goto a
L: *_i32(a,uint32(b)+20)=11905
goto M
N: *_i32(a,uint32(b)+24)=11904
goto O
Q: *_i32(a,uint32(b)+24)=11904
goto R
ac:if j!=0{goto ae
}
af:Fn19451(m,j,11901)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
goto ad
ae: *_i32(a,uint32(j)+24)=11904
goto af
}
func Fn19492(m*base.Module,l0 int32)int32{a:=m.M
var T,U,V,h,W,r,X,Y,s,Z,aa,t,ab,u,f,ac int32
var v,n,i,ad,ae,af,j,ag,ah,w,x,y,ai,z,aj,A int32
var B,ak,al,C,am,D,g,an,E,F,o,k,ao,ap,aq,l int32
var ar,as,G,H,I,at,J,K,L,N,au,O,b,c,d,e int32
var av,P,Q,aw,p,ax,R,S,ay,az,aA,q int32
T=m.G0
U=m.G4
if T-U<65536{goto h
}
V=m.G0
h=V-16
m.G0=h
W= *_i32(a,uint32(l0))
r= *_i32(a,uint32(W)+4)
if r==0{goto f
}
X=m.T0[r].(func(*base.Module,int32)int32)(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if 0<X{goto f
}
s=8737006
b= -1
c=s
d=1
e=s
b:av= *_i32(a,uint32(l0))
P= *_i32(a,uint32(av)+20)
if P!=0{goto i
}
if d==0{q=b
goto g
}
S=c
j:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9133983,553,8546318)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(h))=S
Fn17930(m,40,107,8617950,h)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
q= -1
g:m.G0=h+16
return q
h:base.Wasm_trap_unreachable()
for{}
f:Z=int32(*_u8(a,uint32(l0)+21))
if Z&1!=0{goto k
}
l:t= *_i32(a,uint32(l0)+4)
if t==0{goto m
}
ab= *_i32(a,uint32(t))
u=ab
n:if 0<u{goto o
}
p:aj= *_i32(a,uint32(l0))
A= *_i32(a,uint32(aj)+12)
if A==0{goto q
}
B=8855033
ak=m.T0[A].(func(*base.Module,int32)int32)(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
switch ak+1{case 0:goto c
case 1:b= -1
c=B
d=1
e=B
goto b
default:}
q:C= *_i32(a,uint32(l0)+4)
if C==0{goto r
}
am= *_i32(a,uint32(C))
D=am
s:if D<=0{goto t
}
g=0
u:an= *_i32(a,uint32(l0))
E= *_i32(a,uint32(an)+16)
if E==0{goto c
}
F=8576231
o= *_i32(a,uint32(l0)+4)
k=0
if o==k{l=k
goto d
}
if g<0{l=k
goto d
}
ao= *_i32(a,uint32(o))
if ao<=g{l=k
goto d
}
ap= *_i32(a,uint32(o)+4)
aq= *_i32(a,uint32(ap+g<<2))
l=aq
d:ar=m.T0[E].(func(*base.Module,int32,int32)int32)(m,l0,l)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
switch ar+1{case 0:goto c
case 1:b= -1
c=F
d=1
e=F
goto b
default:}
G=0
H=g+1
I= *_i32(a,uint32(l0)+4)
if I==G{goto v
}
at= *_i32(a,uint32(I))
J=at
w:if H<J{g=H
goto u
}
K=G
x:L=0
b=L
c=L
d=K
e=8736990
goto b
a:return 0
k:Fn19483(m,11943,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto l
m:u= -1
goto n
o:f=0
y:ac= *_i32(a,uint32(l0))
v= *_i32(a,uint32(ac)+8)
if v==0{goto z
}
n= *_i32(a,uint32(l0)+4)
i=0
if n==i{j=i
goto e
}
if f<0{j=i
goto e
}
ad= *_i32(a,uint32(n))
if ad<=f{j=i
goto e
}
ae= *_i32(a,uint32(n)+4)
af= *_i32(a,uint32(ae+f<<2))
j=af
e:ag=m.T0[v].(func(*base.Module,int32,int32)int32)(m,l0,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if!(0<ag){w=8576215
b= -1
c=w
d=1
e=w
goto b
}
z:x=f+1
y= *_i32(a,uint32(l0)+4)
if y==0{goto A
}
ai= *_i32(a,uint32(y))
z=ai
B:if x<z{f=x
goto y
}
goto p
A:z= -1
goto B
c:N= -2
au= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=au&N
O=8845912
b=N
c=O
d=0
e=O
goto b
r:D= -1
goto s
t:K=0
goto x
v:J= -1
goto w
i:Q=m.T0[P].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
p=0
ax=base.B2i32(Q<=p)
if d|ax==p{q=b
goto g
}
if Q<=p{goto C
}
R=c
D:S=R
goto j
C:R=e
goto D
}
func Fn19606(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,s,t,D,E,F,u,G,v,g,h,ad,ae,H,d,i int32
var c,af,ag,I,k,l,J,K,n,w,L,ah,e,x,ai,aj int32
var b,ak,o,al,am,N,an,ao,ap,O,aq,P,ar,as,p,Q int32
var R,S,y,q,at,au,av,aw,z,ax,T,ay,az,A,U,aA int32
var V,aB,j,W,X,Y,B,r,aC,aD,aE,aF,aG,Z,aH,aI int32
var C,aa,ab,aJ,ac,aK,aL int32
f=0
if l3==f{v=f
goto f
}
s=l1
t=l2
D=l3
j:E=int32(*_u8(a,uint32(s)))
F=int32(*_u8(a,uint32(t)))
if E==F{goto k
}
v=E-F
f:if 0<v{goto d
}
g=0
if l3==g{d=g
goto g
}
h=g
l:ad=int32(*_u8(a,uint32(l1+h)))
ae=int32(*_u8(a,uint32(l2+h)))
if ad!=ae{d=h
goto g
}
H=h+1
if l3!=H{h=H
goto l
}
d=l3
g:i= -1
if l3==0{goto m
}
c=l3-1
n:af=int32(*_u8(a,uint32(l1+c)))
if af!=0{goto o
}
ag=int32(*_u8(a,uint32(l2+c)))
if ag!=255{goto p
}
I=1
if 2<=c+I{c=c-I
goto n
}
k= -1
l=g
e:if d<k{e=i
goto b
}
if l<=d{goto q
}
J=int32(*_u8(a,uint32(l2+d)))
K=int32(*_u8(a,uint32(l1+d)))
n=J^K
w=base.I32_rotl(n-1,int32(31))
if 63<uint32(w){e=i
goto b
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-9223372034707259253))>>(uint(base.I64_extend_i32_u(w))%64)))&1==0{e=i
goto b
}
if K&n&255!=0{e=i
goto b
}
L=255
if n&J&L!=n&L{e=i
goto b
}
ah=int32(*_u8(a,uint32(w)+uint32(_consts[110])))
e=ah|d<<3
b:x=e
r:if 0<=x{goto s
}
b=Fn17099(m,24352008)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b))=1
o=Fn17099(m,24351928)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+4)=o
if o==0{goto c
}
am= *_i32(a,uint32(o))
if am!=0{goto t
}
N=Fn17054(m,3)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+4)
*_i32(a,uint32(ao))=N
if N==0{goto c
}
ap= *_i32(a,uint32(b)+4)
O=ap
u:aq= *_i32(a,uint32(O)+4)
if aq==0{goto v
}
w:if l3==0{goto x
}
p=l3
y:Q=int32(*_u8(a,uint32(p+(l1-1))))
R=base.B2i32(Q==0)
if Q!=0{goto z
}
S=p-1
if S!=0{p=S
goto y
}
y=R
q=f
h:at= *_i32(a,uint32(b)+4)
au= *_i32(a,uint32(at))
av=Fn17049(m,au,l1,q)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{goto c
}
z=0
ax= *_i32(a,uint32(b)+4)
T= *_i32(a,uint32(ax))
ay= *_i32(a,uint32(T)+12)
*_i32(a,uint32(T)+12)=z|ay&-16|8
if y==0{goto A
}
B:if l3==0{goto C
}
j=l3
D:W=int32(*_u8(a,uint32(j+(l2-1))))
X=base.B2i32(W!=255)
if W!=255{goto E
}
Y=1
if Y<j{j=j-Y
goto D
}
B=X
r=z
i:aC= *_i32(a,uint32(b)+4)
aD= *_i32(a,uint32(aC)+4)
aE=Fn17049(m,aD,l2,r)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{goto c
}
aG= *_i32(a,uint32(b)+4)
Z= *_i32(a,uint32(aG)+4)
aH= *_i32(a,uint32(Z)+12)
*_i32(a,uint32(Z)+12)=0|aH&-16|8
if B!=0{goto F
}
G: *_i32(a,uint32(l0))=b
return 1
d:return 0
k:u=1
G=D-u
if G!=0{s=s+u
t=t+u
D=G
goto j
}
v=f
goto f
m:k= -1
l=g
goto e
o:k=c
l=c+1
goto e
p:k=c
l=c+1
goto e
q:x=d<<3
goto r
s:ai=Fn19603(m,l0,l1,x,l3)
a=m.M
aj=m.ExcPending
if aj==0{return ai
}
a:return 0
c:Fn17094(m,b,24352008)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto d
t:O=o
goto u
v:P=Fn17054(m,3)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+4)
*_i32(a,uint32(as)+4)=P
if P==0{goto c
}
goto w
x:y=1
q=f
goto h
z:y=R
q=p
goto h
A:az=int32(*_u8(a,uint32(l1+q-1)))
A= -8
H:U=A+1
if az<<(uint(A+9)%32)&255!=0{A=U
goto H
}
aA= *_i32(a,uint32(b)+4)
V= *_i32(a,uint32(aA))
aB= *_i32(a,uint32(V)+12)
*_i32(a,uint32(V)+12)=aB|(0-U)
goto B
C:B=0
r=z
goto i
E:B=X
r=j
goto i
F:aI=int32(*_u8(a,uint32(l2+r-1)))
C= -8
I:aa=C+1
ab=int32(base.Ui32(int32(255))>>(uint(C+9)%32))
if ab&aI!=ab{C=aa
goto I
}
aJ= *_i32(a,uint32(b)+4)
ac= *_i32(a,uint32(aJ)+4)
aK= *_i32(a,uint32(ac)+12)
*_i32(a,uint32(ac)+12)=aK|(0-aa)
goto G
}
func Fn19688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var E,b,F,u,G,H,I,v,d,J,K,L,k,w,N,O int32
var l,P,Q,R,n,S,x,e,y,f,o,T,U,p,V,W int32
var X,Y,Z,aa,z,c,ab,ac,g,ad,ae,af,h,ag,ah,q int32
var ai,r,aj,A,i,B,j,s,ak,al,t,am,an,ao,ap,aq int32
var ar,as,C,at,D int32
_,_,_,_,_,_,_,_=G,N,Q,W,ab,ag,an,ar
E=m.G0
b=E-80
m.G0=b
if l0==0{goto g
}
F= *_i32(a,uint32(l0))
u=F
h:if 0<u{goto i
}
j:if l0==0{goto k
}
I= *_i32(a,uint32(l0))
v=I
l:if v<=0{goto c
}
d=0
if l0==d{k=d
goto d
}
J= *_i32(a,uint32(l0))
if J<=d{k=d
goto d
}
K= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(K+0))
k=L
d: *_i32(a,uint32(b)+52)=9844351
w=l2+2
*_i32(a,uint32(b)+48)=w
N=Fn17237(m,l1,8605332,b+48)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
l= *_i32(a,uint32(k))
P= *_i32(a,uint32(l))
if P!=7{goto m
}
n= *_i32(a,uint32(l)+4)
S= *_i32(a,uint32(n)+8)
x=4
e= *_i32(a,uint32(n))
if x<=e{goto n
}
y=e
o:if 16<=e{goto p
}
f=y
q:o=Fn19801(m,S,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(n)+8)
p=Fn19801(m,U+f,e-f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if o==0{goto e
}
if p==0{goto e
}
*_i32(a,uint32(b)+36)=p
*_i32(a,uint32(b)+32)=o
W=Fn17237(m,l1,8609599,b+32)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e:Fn18829(m,o,9123103,247)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn18829(m,p,9123103,248)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
r:if l0==0{goto s
}
aa= *_i32(a,uint32(l0))
z=aa
t:if z<2{goto c
}
c=1
u:ab=Fn17213(m,l1,9843598)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
g=0
if l0==g{h=g
goto b
}
if c<0{h=g
goto b
}
ad= *_i32(a,uint32(l0))
if ad<=c{h=g
goto b
}
ae= *_i32(a,uint32(l0)+4)
af= *_i32(a,uint32(ae+c<<2))
h=af
b: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=w
ag=Fn17237(m,l1,8605332,b+16)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
q= *_i32(a,uint32(h))
ai= *_i32(a,uint32(q))
if ai==7{goto v
}
ar=Fn19745(m,l1,q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
w:C=c+1
if l0==0{goto x
}
at= *_i32(a,uint32(l0))
D=at
y:if C<D{c=C
goto u
}
c:m.G0=b+80
return
g:u= -1
goto h
i: *_i32(a,uint32(b)+72)=l3
*_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=l2
G=Fn17237(m,l1,9792191,b- -64)
a=m.M
H=m.ExcPending
if H==0{goto j
}
a:return
k:v= -1
goto l
m:Q=Fn19745(m,l1,l)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto r
n:y=x
goto o
p:f=16
goto q
s:z= -1
goto t
v:r= *_i32(a,uint32(q)+4)
aj= *_i32(a,uint32(r)+8)
A=4
i= *_i32(a,uint32(r))
if A<=i{goto z
}
B=i
A:if 16<=i{goto B
}
j=B
C:s=Fn19801(m,aj,j)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(r)+8)
t=Fn19801(m,al+j,i-j)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if s==0{goto f
}
if t==0{goto f
}
*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b))=s
an=Fn17237(m,l1,8609599,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
f:Fn18829(m,s,9123103,247)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn18829(m,t,9123103,248)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto w
z:B=A
goto A
B:j=16
goto C
x:D= -1
goto y
}
func Fn19934(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var j,an,d,E,ao,ap,F,h,r,i,s,t,w,aq,ar,as int32
var k,at,x,au,G,H,I,av,b,J,aw,ax,K,ay,az,A int32
var aA,l,L,aB,aC,N,y,u,aD,aE,aF,aG,c,e,n,o int32
var O,aH,P,Q,R,aI,aJ,aK,aL,S,aM,aN,aO,aP,aQ,aR int32
var T,v,z,aS,aT,aU,f,aV,aW,aX,aY,aZ,a0,a1,a2,a3 int32
var a4,U,V,a5,W,B,a6,X,Y,Z,aa,C,ab,a7,ac,D int32
var a8,ad,ae,af,ag,ah,a9,ba,bb,ai,bc,aj,g,ak int32
var bd,p,be,q,bf,bg,al,am,bh int64
_,_=bd,be
j=0
an=m.G0
d=an-16
m.G0=d
E= *_i32(a,uint32(l4))
ao= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(d)+8)=j
if l6==j{goto l
}
ap= *_i32(a,uint32(l6))
F=ap
m:if F<=0{g=E
goto b
}
h=j
r=j
i=E
s=j
t=j
n:w=0
if l6==w{k=w
goto f
}
if r<0{k=w
goto f
}
aq= *_i32(a,uint32(l6))
if aq<=r{k=w
goto f
}
ar= *_i32(a,uint32(l6)+4)
as= *_i32(a,uint32(ar+r<<2))
k=as
f:at= *_i32(a,uint32(l5))
*_i32(a,uint32(d)+12)=at
x=Fn19933(m,l0,d+8,d+12,k,ao)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
if x<i{c=h
e=i
n=s
o=t
goto d
}
if x==0{c=h
e=i
n=s
o=t
goto d
}
if i!=x{goto g
}
if h==0{goto g
}
G=d+4
H= *_i32(a,uint32(h)+16)
I= *_i32(a,uint32(k)+16)
av=m.G0
b=av-112
m.G0=b
if H==0{goto o
}
ax=Fn17490(m,b+56,H)
a=m.M
if ax!=0{goto j
}
u=0
e:m.G0=b+112
if u==0{c=h
e=i
n=s
o=t
goto d
}
aD= *_i32(a,uint32(d)+4)
if 0<aD{goto g
}
aE= *_i32(a,uint32(d))
if aE<=0{c=h
e=i
n=s
o=t
goto d
}
g:aF= *_i32(a,uint32(d)+12)
aG= *_i32(a,uint32(d)+8)
c=k
e=x
n=aF
o=aG
d:O=r+1
if l6==0{goto p
}
aH= *_i32(a,uint32(l6))
P=aH
q:if O<P{h=c
r=O
i=e
s=n
t=o
goto n
}
if c==0{g=e
goto b
}
Q=0
R= *_i32(a,uint32(c)+68)
*_i32(a,uint32(c)+68)=R+1
if base.B2i32(Q<R)==0{ak=Q
goto r
}
aI= *_i32(a,uint32(l1))
Fn19968(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
*_i32(a,uint32(l4))=e
*_i32(a,uint32(l1))=c
*_i32(a,uint32(l3))=o
*_i32(a,uint32(l5))=n
aK= *_i32(a,uint32(l2))
Fn19968(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto c
}
S=0
*_i32(a,uint32(l2))=S
aM= *_i32(a,uint32(l0)+20)
aN=int32(*_u8(a,uint32(aM)+21))
if aN&32==S{g=e
goto b
}
aO= *_i32(a,uint32(c)+72)
aP= *_i32(a,uint32(l0)+104)
aQ= *_i32(a,uint32(aP)+132)
if(aO|aQ)&4096==0{g=e
goto b
}
if l6==0{goto s
}
aR= *_i32(a,uint32(l6))
T=aR
t:if 0<T{goto u
}
v: *_i32(a,uint32(l2))=0
g=e
b:ak=base.B2i32(447<g)
r:m.G0=d+16
return ak
l:F= -1
goto m
c:return 0
j:if I==0{goto w
}
az=Fn17490(m,b+8,I)
a=m.M
if az!=0{goto k
}
u=0
goto e
o:J=b+8
bd=Fn37737(m,J)
a=m.M
p=0
*_i64(a,uint32(b)+96)=p
*_i64(a,uint32(b)+88)=p
*_i64(a,uint32(b)+80)=p
*_i64(a,uint32(b)+72)=p
*_i64(a,uint32(b)+64)=p
*_i64(a,uint32(b)+56)=p
aw=Fn17483(m,J,b+56)
a=m.M
if aw!=0{goto j
}
u=0
goto e
k:A=0
aA=m.G0
l=aA-16
m.G0=l
L=8
aB=Fn17481(m,b+L,l+L)
a=m.M
if aB==A{y=A
goto h
}
aC=Fn17481(m,b+56,l)
a=m.M
if aC==0{y=A
goto h
}
bf= *_i64(a,uint32(l)+8)
bg= *_i64(a,uint32(l))
al=bf-bg
am=base.I64_div_s(al,int64(86400))
if d!=0{goto x
}
y:N=1
if G==0{y=N
goto h
}
*_u32(a,uint32(G))=uint32(am)
y=N
h:m.G0=l+16
u=y
goto e
w:K=b+104
be=Fn37737(m,K)
a=m.M
q=0
*_i64(a,uint32(b)+48)=q
*_i64(a,uint32(b)+40)=q
*_i64(a,uint32(b)+32)=q
*_i64(a,uint32(b)+24)=q
*_i64(a,uint32(b)+16)=q
*_i64(a,uint32(b)+8)=q
ay=Fn17483(m,K,b+8)
a=m.M
if ay!=0{goto k
}
u=0
goto e
x:bh=al-am*86400
*_u32(a,uint32(d))=uint32(bh)
goto y
p:P= -1
goto q
s:T= -1
goto t
u:v=0
z:z=0
if l6==z{f=z
goto i
}
if v<0{f=z
goto i
}
aS= *_i32(a,uint32(l6))
if aS<=v{f=z
goto i
}
aT= *_i32(a,uint32(l6)+4)
aU= *_i32(a,uint32(aT+v<<2))
f=aU
i:aV= *_i32(a,uint32(f)+96)
if aV==0{goto a
}
aW= *_i32(a,uint32(c)+92)
if aW==0{goto a
}
aX= *_i32(a,uint32(c)+12)
aY= *_i32(a,uint32(f)+12)
aZ=Fn19817(m,aX,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto c
}
if aZ!=0{goto a
}
a1=Fn19914(m,f,c,90)
a=m.M
a2=m.ExcPending
if a2!=0{goto c
}
if a1==0{goto a
}
a3=Fn19914(m,f,c,770)
a=m.M
a4=m.ExcPending
if a4!=0{goto c
}
if a3==0{goto a
}
U= *_i32(a,uint32(f)+96)
V= *_i32(a,uint32(c)+92)
a5= *_i32(a,uint32(U)+4)
W=256
B=a5&W
a6= *_i32(a,uint32(V)+4)
if B!=a6&W{goto A
}
Y=Fn17056(m,U,V)
a=m.M
if B!=0{goto B
}
Z=Y
C:aa=Z
D:if 0<aa{goto a
}
C= *_i32(a,uint32(f)+92)
if C==0{goto a
}
ab= *_i32(a,uint32(c)+92)
a7= *_i32(a,uint32(C)+4)
ac=256
D=a7&ac
a8= *_i32(a,uint32(ab)+4)
if D!=a8&ac{goto E
}
ae=Fn17056(m,C,ab)
a=m.M
if D!=0{goto F
}
af=ae
G:ag=af
H:if ag<=0{goto a
}
ah= *_i32(a,uint32(f)+68)
*_i32(a,uint32(f)+68)=ah+1
if base.B2i32(0<ah)==0{goto I
}
*_i32(a,uint32(l2))=f
a9=Fn19910(m,l0,f,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto c
}
if a9==0{g=e
goto b
}
bb= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=bb|2
g=e
goto b
a:ai=v+1
if l6==0{goto J
}
bc= *_i32(a,uint32(l6))
aj=bc
K:if ai<aj{v=ai
goto z
}
goto v
A:if B!=0{goto L
}
X=1
M:aa=X
goto D
L:X= -1
goto M
B:Z=0-Y
goto C
E:if D!=0{goto N
}
ad=1
O:ag=ad
goto H
N:ad= -1
goto O
F:af=0-ae
goto G
I: *_i32(a,uint32(l2))=0
g=e
goto b
J:aj= -1
goto K
}
func Fn21700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var j,A,b,q,k,c,B,C,D,r,l,E,F,G,n,H int32
var I,J,o,K,d,s,t,p,u,v,L,N,O,P,i,Q int32
var w,e,x,y,R,z,S,T,U,V,W,X,f,g,h,Y int32
var Z int32
j=0
A=m.G0
b=A-368
m.G0=b
q= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l0)+36)
c= *_i32(a,uint32(k)+24)
*_i32(a,uint32(b))=j
B= *_i32(a,uint32(l2)+72)
C=Fn18345(m,l3,l2,B,b+176,b,112)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto e
}
l=0
if q!=0{goto f
}
d=c
s=j
g:t=d+c
if uint32(t)<=168{goto h
}
w=l
i:f=w
g=d
h=0
b:Fn18832(m,b+176,g)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn18402(m,h)
a=m.M
Z=m.ExcPending
if Z==0{m.G0=b+368
return f
}
a:return 0
e:r=0
f=r
g=r
h=j
goto b
f: *_i32(a,uint32(b))=0
E= *_i32(a,uint32(l4)+72)
F=Fn18345(m,l5,l4,E,b+176+c,b,112-c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto j
}
n= *_i32(a,uint32(l0)+4)
if n!=0{goto k
}
l:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9126375,153,8413069)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
o=0
Fn17930(m,57,220,o,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f=l
g=c
h=o
goto b
j:f=l
g=c
h=j
goto b
m:d=c<<1
s=n+9
goto g
k:H=int32(*_u8(a,uint32(n)+8))
if H&1!=0{goto m
}
goto l
n:e= *_i32(a,uint32(k)+16)
if 64<uint32(e){goto c
}
x=int32(*_u16(a,uint32(k)))
y=8
R=x<<(uint(y)%32)|int32(uint32(x&65280)>>(uint(y)%32))
*_u16(a,uint32(b)+366)=uint16(R)
z=0
S=Fn18706(m,i,b+288,e,z,z,24482764,b+366,2,8806156,b+176,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto o
}
V=Fn18707(m,i,l1,e,b+288,e,24482764,b+366,2,8510583,b,t)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn18832(m,b+288,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if V==0{goto c
}
f=1
g=d
h=i
goto b
h:p=0
u=base.B2i32(c==p)
if u==p{goto p
}
q:if u==0{goto r
}
s:if q==0{goto d
}
if c==p{goto d
}
base.MemoryCopy(m,b+c<<1,s,c)
d:v=0
L= *_i32(a,uint32(l0)+32)
N= *_i32(a,uint32(k)+12)
O= *_i32(a,uint32(l0)+8)
P= *_i32(a,uint32(l0)+12)
i=Fn18708(m,L,N,O,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if i!=0{goto n
}
w=v
goto i
p:base.MemoryCopy(m,b,l6,c)
goto q
r:base.MemoryCopy(m,c+b,l7,c)
goto s
c:f=v
g=d
h=i
goto b
o:Fn18832(m,b+288,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
goto c
}
func Fn21889(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,F,s,z,e,d,k,h,i,j,l,n,G,H,I,J int32
var A,K,B,L,v,N,O,P,b,o,p,q,f,g,C,D int32
var Q,R,S,w,T,U,x,V,E,W,X,t,u,Y,Z,aa int32
var ab,ac,y,ad,r int32
c=0
F=m.G0
s=F-16
m.G0=s
if l0==c{goto g
}
if l1==0{t=c
u=c
goto e
}
z= *_i32(a,uint32(l1))
if z==0{t=c
u=c
goto e
}
e=l1
d=z
k=c
h=c
i=c
j=c
l=c
n=c
h:G=int32(*_u8(a,uint32(d)))
switch G-99{case 0:goto i
default:b=k
o=h
p=i
q=j
f=l
g=n
case 13:goto j
}
b:C=e+20
D= *_i32(a,uint32(C))
if D!=0{e=C
d=D
k=b
h=o
i=p
j=q
l=f
n=g
goto h
}
if b==0{t=f
u=g
goto e
}
Q= *_i32(a,uint32(b)+4)
if Q!=5{goto k
}
U= *_i32(a,uint32(b)+12)
x=Fn18826(m,U,9121663,429)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l0)+8)=x
if x==0{goto l
}
E= *_i32(a,uint32(b)+12)
if E!=0{goto m
}
n:X= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+12)=X
t=f
u=g
e:Y= *_i32(a,uint32(l0))
Z=Fn20066(m,l0+16,t,u,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto o
}
Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9121663,463,8569271)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
y=0
Fn17930(m,57,524550,y,y)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
r=y
c:m.G0=s+16
return r
g:r=0
goto c
d:b=k
o=h
p=i
q=j
f=l
g=n
goto b
f:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9109628,v,8675850)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(s))=d
Fn17930(m,57,252,9040380,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
r=0
goto c
j:I=int32(*_u8(a,uint32(d)+1))
if I!=114{goto d
}
J=int32(*_u8(a,uint32(d)+2))
switch J-105{case 0:goto p
default:b=k
o=h
p=i
q=j
f=l
g=n
goto b
case 6:goto q
}
i:H=Fn37990(m,8667469,d+1)
a=m.M
if H!=0{goto d
}
if h==0{b=k
o=e
p=i
q=j
f=e
g=n
goto b
}
v=355
goto f
q:L=Fn37990(m,8594316,d+3)
a=m.M
if L!=0{goto d
}
if i==0{b=k
o=h
p=e
q=j
f=l
g=e
goto b
}
v=385
goto f
p:A=int32(*_u8(a,uint32(d)+3))
if A!=118{goto r
}
K=int32(*_u8(a,uint32(d)+4))
B=K
s:if B!=0{goto d
}
if j==0{b=e
o=h
p=i
q=e
f=l
g=n
goto b
}
v=374
goto f
r:B=118-A
goto s
a:return 0
k:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9121663,426,8711828)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
w=0
Fn17930(m,57,524550,w,w)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
r=w
goto c
l:r=0
goto c
m:W= *_i32(a,uint32(b)+8)
base.MemoryCopy(m,x,W,E)
goto n
o:r=1
goto c
}
func Fn22142(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,q,r,c,d,h,s,t,i,u,e,v,w,j,x,y int32
var z,A,B,C,D,E,k,F,G,H,I,J,K,l,L,N int32
var O,n,P,Q,R,o,S,b int32
var T,U,V,p int64
var f float64
g= *_i32(a,uint32(l1)+24)
if g==0{goto e
}
q=Fn18900(m,g,l0+100)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{return 0
}
e:c= *_i32(a,uint32(l1)+28)
if c==0{goto c
}
d=l0+112
if d!=0{goto f
}
h=0
g:if h==0{goto h
}
e= *_i32(a,uint32(c)+8)
if e==0{goto i
}
y= *_i32(a,uint32(c)+4)
switch y-1{case 0:goto j
case 1:goto k
case 2:goto l
default:}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9123201,773,9392950)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
o=0
Fn17930(m,15,129,o,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b=0
b:if b!=0{goto c
}
return 0
a:return 0
c:return 1
f:h=c
goto g
h:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9123201,708,9392950)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=0
Fn17930(m,15,786690,i,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=0
goto b
i:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9123201,713,9392950)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=0
Fn17930(m,15,786690,j,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=0
goto b
l:I= *_i32(a,uint32(c)+12)
if I==8{goto m
}
Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9123201,769,9392950)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
n=0
Fn17930(m,15,130,n,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b=0
goto b
k:C= *_i32(a,uint32(c)+12)
switch C-4{case 0:goto n
default:case 4:goto o
}
G=Fn18896(m,c,d,8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=G
goto b
j:z= *_i32(a,uint32(c)+12)
switch z-4{case 0:goto p
default:case 4:goto q
}
A=Fn18896(m,c,d,8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=A
goto b
q:U= *_i64(a,uint32(e))
*_i64(a,uint32(d))=U
b=1
goto b
p:T=int64(*_i32(a,uint32(e)))
*_i64(a,uint32(d))=T
b=1
goto b
o:p= *_i64(a,uint32(e))
if 0<=p{goto r
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9123201,743,9392950)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=0
Fn17930(m,15,126,k,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b=0
goto b
n:V=int64(*_u32(a,uint32(e)))
*_i64(a,uint32(d))=V
b=1
goto b
r: *_i64(a,uint32(d))=p
b=1
goto b
m:f= *_f64(a,uint32(e))
if base.F64_ge(f,float64(-9.223372036854776e+18))==0{goto d
}
if base.F64_lt(f,float64(9.223372036854776e+18))==0{goto d
}
if base.F64_ne(f,base.F64_trunc(f))==0{*_i64(a,uint32(d))=base.I64_trunc_sat_f64_s(f)
b=1
goto b
}
d:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9123201,766,9392950)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l=0
Fn17930(m,15,123,l,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b=0
goto b
}
func Fn22223(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,E,w,z,d,b,i,j,k,l,n,o,p,q,F,G int32
var H,I,J,A,B,K,y,L,x,N,O,P,r,s,t,u int32
var e,f,g,h,C,D,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,v int32
c=0
E=m.G0
w=E-16
m.G0=w
if l0==c{v=c
goto b
}
if l1==0{goto e
}
z= *_i32(a,uint32(l1))
if z==0{goto e
}
d=l1
b=z
i=c
j=c
k=c
l=c
n=c
o=c
p=c
q=c
i:F=int32(*_u8(a,uint32(b)))
switch F-103{case 0:goto j
default:r=i
s=j
t=k
u=l
e=n
f=o
g=p
h=q
case 6:goto k
case 12:goto l
}
c:C=d+20
D= *_i32(a,uint32(C))
if D!=0{d=C
b=D
i=r
j=s
k=t
l=u
n=e
o=f
p=g
q=h
goto i
}
if g==0{goto g
}
Q= *_i32(a,uint32(l0)+8)
R=Fn18897(m,g,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto g
}
v=0
b:m.G0=w+16
return v
e:v=1
goto b
d:r=i
s=j
t=k
u=l
e=n
f=o
g=p
h=q
goto c
f:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9111275,x,8674736)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(w))=b
Fn17930(m,57,252,9040380,w)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
v=0
goto b
l:I=int32(*_u8(a,uint32(b)+1))
if I!=116{goto d
}
J=int32(*_u8(a,uint32(b)+2))
switch J-97{case 0:goto m
default:r=i
s=j
t=k
u=l
e=n
f=o
g=p
h=q
goto c
case 17:goto n
}
k:H=Fn37990(m,8461462,b+1)
a=m.M
if H!=0{goto d
}
if j==0{r=i
s=d
t=k
u=l
e=n
f=d
g=p
h=q
goto c
}
x=78
goto f
j:G=Fn37990(m,8892940,b+1)
a=m.M
if G!=0{goto d
}
if k==0{r=i
s=j
t=d
u=l
e=d
f=o
g=p
h=q
goto c
}
x=67
goto f
n:L=Fn37990(m,8826550,b+3)
a=m.M
if L!=0{goto d
}
if l==0{r=i
s=j
t=k
u=d
e=n
f=o
g=p
h=d
goto c
}
x=108
goto f
m:A=int32(*_u8(a,uint32(b)+3))
if A!=116{goto o
}
B=int32(*_u8(a,uint32(b)+4))
if B!=101{goto p
}
K=int32(*_u8(a,uint32(b)+5))
y=K
h:if y!=0{goto d
}
if i==0{r=d
s=j
t=k
u=l
e=n
f=o
g=d
h=q
goto c
}
x=97
goto f
o:y=116-A
goto h
p:y=101-B
goto h
a:return 0
g:if h==0{goto q
}
T= *_i32(a,uint32(l0)+12)
U=Fn18902(m,h,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{v=0
goto b
}
q:if f==0{goto r
}
W= *_i32(a,uint32(l0)+16)
X=Fn18902(m,f,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{v=0
goto b
}
r:if e==0{goto e
}
Z= *_i32(a,uint32(l0)+4)
aa=Fn18902(m,e,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto e
}
v=0
goto b
}
func Fn22953(m*base.Module,l0 int32)int32{a:=m.M
var an,b,l,n,o,i,N,O,p,q,r,P,f,s,Q,t int32
var R,u,ao,v,w,c,x,ap,S,T,U,V,W,X,aq,g int32
var y,Y,z,Z,A,ar,B,C,d,D,as,aa,ab,ac,ad,at int32
var au,ae,af,j,E,F,h,G,ag,H,ah,I,av,J,K,e int32
var L,aw,ai,aj,ak,al,ax,k,am int32
an=m.G0
b=an-176
m.G0=b
l= *_i32(a,uint32(l0))
if l!=0{goto b
}
ae=0
base.MemoryFill(m,b,ae,int32(128))
af=ae
c:j=af
E=1
d:F= *_i32(a,uint32(b+E<<2))
if F==0{k=j
goto a
}
if j==0{goto e
}
G=j
H=b+128
I=F
h=G
ag=H
ah=I
f:av= *_i32(a,uint32(h)+24)
K=ag
L=ah
J=K
e=L
g:aw= *_i32(a,uint32(e)+24)
if uint32(av)<uint32(aw){goto h
}
*_i32(a,uint32(J)+16)=e
aj= *_i32(a,uint32(e)+16)
if aj!=0{K=e
L=aj
J=K
e=L
goto g
}
ak=h
al=e
i: *_i32(a,uint32(al)+16)=ak
ax= *_i32(a,uint32(b)+144)
k=ax
a:am=E+1
if am!=32{j=k
E=am
goto d
}
m.G0=b+176
return k
b:n=l
j:o= *_i32(a,uint32(n)+40)
*_i32(a,uint32(n)+16)=o
if o!=0{n=o
goto j
}
base.MemoryFill(m,b,int32(0),int32(128))
i=l
k:N= *_i32(a,uint32(i)+16)
O=0
*_i32(a,uint32(i)+16)=O
p=i
q=O
l:r=b+q<<2
P= *_i32(a,uint32(r))
if P==0{goto m
}
s=P
t=b+128
u=p
f=s
Q=t
R=u
n:ao= *_i32(a,uint32(f)+24)
w=Q
x=R
v=w
c=x
o:ap= *_i32(a,uint32(c)+24)
if uint32(ao)<uint32(ap){goto p
}
*_i32(a,uint32(v)+16)=c
T= *_i32(a,uint32(c)+16)
if T!=0{w=c
x=T
v=w
c=x
goto o
}
U=f
V=c
q: *_i32(a,uint32(V)+16)=U
W= *_i32(a,uint32(b)+144)
*_i32(a,uint32(r))=0
X=q+1
if X!=31{p=W
q=X
goto l
}
aq= *_i32(a,uint32(b)+124)
y=aq
z=b+128
A=W
g=y
Y=z
Z=A
r:ar= *_i32(a,uint32(g)+24)
C=Y
D=Z
B=C
d=D
s:as= *_i32(a,uint32(d)+24)
if uint32(ar)<uint32(as){goto t
}
*_i32(a,uint32(B)+16)=d
ab= *_i32(a,uint32(d)+16)
if ab!=0{C=d
D=ab
B=C
d=D
goto s
}
ac=g
ad=d
u: *_i32(a,uint32(ad)+16)=ac
at= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+124)=at
v:if N!=0{i=N
goto k
}
au= *_i32(a,uint32(b))
af=au
goto c
m: *_i32(a,uint32(r))=p
goto v
p: *_i32(a,uint32(v)+16)=f
S= *_i32(a,uint32(f)+16)
if S!=0{s=S
t=f
u=c
f=s
Q=t
R=u
goto n
}
U=c
V=f
goto q
t: *_i32(a,uint32(B)+16)=g
aa= *_i32(a,uint32(g)+16)
if aa!=0{y=aa
z=g
A=d
g=y
Y=z
Z=A
goto r
}
ac=d
ad=g
goto u
e:k=F
goto a
h: *_i32(a,uint32(J)+16)=h
ai= *_i32(a,uint32(h)+16)
if ai!=0{G=ai
H=h
I=e
h=G
ag=H
ah=I
goto f
}
ak=e
al=h
goto i
}
func Fn23091(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var c,w,x,y,e,j,k,l,z,n,A,h,o,p,B,q int32
var C,f,r,i,D,E,F,G,s,H,t,g,I,J,u,b int32
var K,L,N,v,O,d int32
c=l2
w=m.G0
x=m.G4
if w-x<65536{goto g
}
y=m.G0
e=y-16
m.G0=e
if l1==0{goto c
}
if l7!=0{goto h
}
j=0
i:if j!=0{goto c
}
k=0
if base.B2i32(l7==k)==base.B2i32(l6!=k){goto c
}
if uint32(c-1001)<4294966294{goto c
}
l=0
if base.B2i32(l8==l)^base.B2i32(l9==l)!=0{goto c
}
z=Fn37997(m,l1)
a=m.M
if z&1073741568==0{goto j
}
c: *_i32(a,uint32(e)+8)=9116851
*_i32(a,uint32(e)+4)=189341
*_i32(a,uint32(e))=8900726
n=21
Fn22847(m,n,9158234,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=n
b:m.G0=e+16
return d
g:base.Wasm_trap_unreachable()
for{}
j:h=l3&54003712
o=l3&7
switch o-1{case 0,1,2:f=o
goto d
case 3:goto k
case 4:goto l
default:}
f=1
d:r=0
i=Fn23093(m,l0,l1,c,f,r)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if i==0{goto e
}
E= *_i32(a,uint32(i)+4)
if E&3!=f{goto e
}
F=int32(*_i16(a,uint32(i)))
if c!=F{goto e
}
G= *_i32(a,uint32(l0)+188)
if G!=0{goto m
}
t= *_i32(a,uint32(l0)+4)
if t==0{goto f
}
g=t
n:I=int32(*_u16(a,uint32(g)+152))
J=I&65532|1
*_u16(a,uint32(g)+152)=uint16(J)
u= *_i32(a,uint32(g)+8)
if u!=0{g=u
goto n
}
f:b=Fn23093(m,l0,l1,c,f,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if b==0{goto o
}
Fn22974(m,l0,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if l10!=0{goto p
}
q: *_i32(a,uint32(b)+36)=l10
*_i32(a,uint32(b)+28)=l9
*_i32(a,uint32(b)+24)=l8
*_i32(a,uint32(b)+20)=l7
*_i32(a,uint32(b)+8)=l4
*_u16(a,uint32(b))=uint16(c)
if l5!=0{goto r
}
v=l6
s: *_i32(a,uint32(b)+16)=v
O= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=O&3|h^2097152
d=0
goto b
h:j=l5
goto i
a:return 0
l:p=Fn23091(m,l0,l1,c,h|1,l4,l5,l6,l7,l8,l9,l10)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if p!=0{d=p
goto b
}
q=Fn23091(m,l0,l1,c,h|2,l4,l5,l6,l7,l8,l9,l10)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if q!=0{d=q
goto b
}
f=3
goto d
k:f=2
goto d
e:if l5|l7==0{d=r
goto b
}
goto f
m:s=5
Fn22926(m,l0,s,8537718,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=s
goto b
o:d=7
goto b
p:N= *_i32(a,uint32(l10))
*_i32(a,uint32(l10))=N+1
goto q
r:v=l5
goto s
}
func Fn23433(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var C,g,h,D,E,q,F,d,G,H,b,I,r,J,s,K int32
var e,l,t,c,L,u,n,N,i,j,k,v,w,O,x,y int32
var z,P,o,Q,R,S,T,U,V,W,X,Y,Z,A,aa,B int32
var ab,p,ac,f int32
C=m.G0
g=C-16
m.G0=g
h= *_i32(a,uint32(l0))
if l1!=0{goto d
}
if l6==0{goto d
}
D= *_i32(a,uint32(l6))
if D!=0{goto h
}
E= *_i32(a,uint32(l6)+4)
if E==0{goto d
}
q=9279026
i: *_i32(a,uint32(g))=q
Fn22913(m,l0,8617460,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
j:A= *_i32(a,uint32(l6))
if A!=0{goto k
}
B= *_i32(a,uint32(l6)+4)
if B==0{goto b
}
Fn22854(m,h,B)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:p=0
if l5==p{f=p
goto c
}
Fn23322(m,h,l5,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f=p
c:m.G0=g+16
return f
d:d=Fn23439(m,l0,l1,l2,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if d!=0{goto l
}
if l6==0{goto b
}
goto j
h:q=9248627
goto i
a:return 0
l:H= *_i32(a,uint32(d))
b=d+H*48-40
I=int32(*_u8(a,uint32(l0)+220))
if uint32(I)<2{goto f
}
r= *_i32(a,uint32(b))
if r==0{goto f
}
if l3!=0{goto m
}
n:s=l2
o:Fn23440(m,l0,r,s)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f:e= *_i32(a,uint32(l4)+4)
if e!=0{goto p
}
q:if l5==0{goto e
}
Q=Fn23527(m,l0,b,l5,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto e
}
S=int32(*_u8(a,uint32(l5)+5))
if S&8==0{goto e
}
T=int32(*_u16(a,uint32(b)+13))
U=T|16384
*_u16(a,uint32(b)+13)=uint16(U)
e:if l6==0{goto r
}
V= *_i32(a,uint32(l6)+4)
if V!=0{goto s
}
Z= *_i32(a,uint32(l6))
*_i32(a,uint32(b)+40)=Z
f=d
goto c
m:J= *_i32(a,uint32(l3))
if J!=0{s=l3
goto o
}
goto n
p:l=0
t= *_i32(a,uint32(l4))
if t==l{o=l
goto g
}
c=Fn22872(m,h,base.I64_extend_i32_u(e)+1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if c==0{o=l
goto g
}
if e!=0{goto t
}
u:u=0
*_u8(a,uint32(e+c))=uint8(u)
n=int32(*_u8(a,uint32(c)))
N=int32(*_i8(a,uint32(n)+uint32(_consts[111])))
if N<u{goto v
}
w:o=c
g: *_i32(a,uint32(b)+4)=o
goto q
t:base.MemoryCopy(m,c,t,e)
goto u
v:if n==91{goto x
}
i=n
y:j=1
k=c
z:v=int32(*_u8(a,uint32(j+c)))
if i==v{goto A
}
x=j
y=v
B: *_u8(a,uint32(k))=uint8(y)
z=1
j=x+z
k=k+z
goto z
x:i=93
goto y
C:P=0
*_u8(a,uint32(k))=uint8(P)
goto w
A:w=j+1
O=int32(*_u8(a,uint32(c+w)))
if i!=O{goto C
}
x=w
y=i
goto B
r: *_i32(a,uint32(b)+40)=0
f=d
goto c
s:W=int32(*_u16(a,uint32(b)+13))
X=W|2048
*_u16(a,uint32(b)+13)=uint16(X)
Y= *_i32(a,uint32(l6)+4)
*_i32(a,uint32(b)+40)=Y
f=d
goto c
k:Fn22853(m,h,A)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
goto b
}
func Fn23593(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var b,l,E,F,e,n,o,f,G,g,H,h,i,j,p,I int32
var J,q,r,s,K,t,u,L,N,O,P,Q,R,S,k,d int32
var v,w,c,T,U,x,y,V,W,z,X,Y,Z,A,aa,B int32
var ab,ac,ad,C,ae,af,ag,D int32
_=ac
if l1!=0{goto e
}
f:return
e:b=l1
g:l=int32(*_u8(a,uint32(b)+8))
if l!=l2{goto h
}
i:F=int32(*_u8(a,uint32(b)+9))
if l4!=F{goto a
}
if l3==0{goto b
}
e= *_i32(a,uint32(b)+16)
if e==0{goto b
}
n= *_i32(a,uint32(l3))
if n<=0{goto a
}
o= *_i32(a,uint32(e))
if o<=0{goto a
}
f=0
j:G= *_i32(a,uint32(l3+f<<4)+12)
g=0
k:H= *_i32(a,uint32(e+4+g<<2))
h=H
i=G
l:j=int32(*_u8(a,uint32(h)))
p=int32(*_u8(a,uint32(i)))
if j==p{goto m
}
I=int32(*_u8(a,uint32(j)+uint32(_consts[112])))
J=int32(*_u8(a,uint32(p)+uint32(_consts[112])))
if I!=J{goto n
}
o:q=1
h=h+q
i=i+q
goto l
a:D= *_i32(a,uint32(b)+32)
if D!=0{b=D
goto g
}
goto f
h:E=int32(*_u8(a,uint32(b)+10))
if E==0{goto a
}
if l2!=130{goto a
}
if l!=128{goto a
}
goto i
b:K=int32(*_u8(a,uint32(b)+10))
if K==0{goto p
}
af= *_i32(a,uint32(l0)+120)
if af!=0{goto a
}
Fn23772(m,l0,b,l5,l6)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
goto a
q:s=f+1
if s!=n{f=s
goto j
}
goto a
n:r=g+1
if r!=o{g=r
goto k
}
goto q
m:if j!=0{goto o
}
goto b
p:t= *_i32(a,uint32(l0)+120)
u= *_i32(a,uint32(l0)+8)
if u==0{goto r
}
k=t
d=u
s:if k!=0{goto t
}
v=l0
u:w= *_i32(a,uint32(v)+128)
if w!=0{goto v
}
w:y=Fn23770(m,l0,b,l5,l7)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
W= *_i32(a,uint32(l0))
*_i32(a,uint32(W)+68)= -1
if y==0{goto a
}
z=y
x:X= *_i32(a,uint32(b))
if X!=0{goto y
}
A=0
z:aa= *_i32(a,uint32(l0)+48)
B=aa+1
*_i32(a,uint32(l0)+48)=B
ab= *_i32(a,uint32(z)+8)
ac=Fn23478(m,d,50,l6,l8,B,ab,-4)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
C= *_i32(a,uint32(d)+108)
if C<=0{goto a
}
ae= *_i32(a,uint32(d)+104)
*_u16(a,uint32(ae+C*20-18))=uint16(A)
goto a
r:if t!=0{goto d
}
L= *_i32(a,uint32(l0))
N=int32(*_u8(a,uint32(L)+80))
if N&8!=0{goto d
}
O=int32(*_u16(a,uint32(l0)+27))
P=O|128
*_u16(a,uint32(l0)+27)=uint16(P)
d:Q=Fn23043(m,l0)
a=m.M
R=m.ExcPending
if R==0{S= *_i32(a,uint32(l0)+120)
k=S
d=Q
goto s
}
c:return
t:v=k
goto u
v:c=w
A:T= *_i32(a,uint32(c))
if b==T{goto B
}
C:x= *_i32(a,uint32(c)+4)
if x!=0{c=x
goto A
}
goto w
B:U= *_i32(a,uint32(c)+12)
if U==l7{z=c
goto x
}
goto C
y:Y= *_i32(a,uint32(l0))
Z=int32(*_u8(a,uint32(Y)+33))
A=base.B2i32(Z&32==0)
goto z
}
func Fn23628(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,Z,d,aa,c,t,u,e,i,v,w,x,ab,y,f,z int32
var ac,ad,A,B,C,D,j,E,ae,af,k,F,G,H,l,I int32
var J,n,K,ag,ah,L,N,O,P,Q,R,S,g,ai,aj,o int32
var p,q,T,ak,al,U,V,r,h,W,X,am,Y,an,ao,b int32
s=0
Z=int32(*_u8(a,uint32(l1)+43))
if Z!=1{goto e
}
d= *_i32(a,uint32(l1))
if d==0{goto f
}
aa=Fn37997(m,d)
a=m.M
c=aa&1073741823
if l2!=0{goto g
}
t=c
h:if d!=0{goto i
}
u=0
j:C=t
D=u
k:if D==0{j=C
goto b
}
return 0
e:return 0
a:return b
b:E=l2+j
ae=int32(*_u8(a,uint32(E)))
if ae!=95{b=0
goto a
}
af= *_i32(a,uint32(l1)+48)
k= *_i32(a,uint32(af))
F=int32(*_u8(a,uint32(k)))
if F==0{goto l
}
G=0
H=F
l=k+1
m:I=(G+H&223)* -1640531535
J=int32(*_u8(a,uint32(l)))
if J!=0{G=I
H=J
l=l+1
goto m
}
n=I
n:K= *_i32(a,uint32(l0)+400)
if K!=0{goto o
}
N=l0+392
O=l0+396
p:P=28167332
Q= *_i32(a,uint32(N))
if Q==0{r=P
goto c
}
R=O
S=Q
q:g= *_i32(a,uint32(R))
ai= *_i32(a,uint32(g)+16)
if n!=ai{goto d
}
aj= *_i32(a,uint32(g)+12)
o=aj
p=k
r:q=int32(*_u8(a,uint32(o)))
T=int32(*_u8(a,uint32(p)))
if q==T{goto s
}
ak=int32(*_u8(a,uint32(q)+uint32(_consts[112])))
al=int32(*_u8(a,uint32(T)+uint32(_consts[112])))
if ak!=al{goto d
}
t:U=1
o=o+U
p=p+U
goto r
g:if c==0{goto u
}
e=d
i=l2
v=c+1
v:w=int32(*_u8(a,uint32(i)))
if w!=0{goto w
}
ac=int32(*_u8(a,uint32(e)))
ad=int32(*_u8(a,uint32(ac)+uint32(_consts[112])))
A=0
B=ad
x:C=c
D=A-B&255
goto k
f:if l2==0{t=s
goto h
}
b=s
goto a
i:u= -1
goto j
u:j=0
goto b
w:x=int32(*_u8(a,uint32(w)+uint32(_consts[112])))
ab=int32(*_u8(a,uint32(e)))
y=int32(*_u8(a,uint32(ab)+uint32(_consts[112])))
if x!=y{A=x
B=y
goto x
}
f=1
z=v-f
if uint32(f)<uint32(z){e=e+f
i=i+f
v=z
goto v
}
j=c
goto b
l:n=0
goto n
o:ag= *_i32(a,uint32(l0)+388)
ah=base.I32_rem_u_s(n,ag)
L=K+ah<<3
N=L
O=L+4
goto p
c:h=0
W= *_i32(a,uint32(r)+8)
if W==h{b=h
goto a
}
X= *_i32(a,uint32(W))
am= *_i32(a,uint32(X))
if am<3{b=h
goto a
}
Y= *_i32(a,uint32(X)+92)
if Y==0{b=h
goto a
}
an=m.T0[Y].(func(*base.Module,int32)int32)(m,E+1)
a=m.M
ao=m.ExcPending
if ao!=0{goto y
}
b=an
goto a
z:r=P
goto c
d:V=S-1
if V!=0{R=g
S=V
goto q
}
goto z
s:if q!=0{goto t
}
r=g
goto c
y:return 0
}
func Fn23699(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,c,e,b,H,I,J,s,K,h,L,N,O,d,P int32
var i,o,p,t,u,Q,R,v,S,T,U,V,j,w,x,y int32
var k,q,z,W,X,A,r,B,Y,C,Z,l,aa,D,E,F int32
var ab,ac,ad int32
var n,G int64
_=U
f=0
g=m.G0
c=g+ -64
m.G0=c
e= *_i32(a,uint32(l1)+56)
if e==f{goto b
}
b= *_i32(a,uint32(l0))
H= *_i32(a,uint32(e)+20)
I=int32(*_u8(a,uint32(H)+4))
if I&64!=0{d=f
goto d
}
J= *_i32(a,uint32(b))
s=Fn23669(m,J,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if s==0{d=f
goto d
}
h=Fn23516(m,b,15645,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if h==0{d=f
goto d
}
N= *_i32(a,uint32(b)+40)
if N==0{goto g
}
h:d=h
d:P= *_i32(a,uint32(e))
if 0<P{goto i
}
j:if d==0{goto b
}
ac= *_i32(a,uint32(b)+276)
if ac!=d{goto b
}
ad= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+276)=ad
b:m.G0=c- -64
return
a:return
g:O= *_i32(a,uint32(b)+276)
*_i32(a,uint32(h)+8)=O
*_i32(a,uint32(b)+276)=h
goto h
i:i=g+ -60
o=g+ -20
p=f
k:t=e+12+p*24
u= *_i32(a,uint32(t)+8)
n=0
*_i64(a,uint32(i)+24)=n
*_i64(a,uint32(i)+16)=n
*_i64(a,uint32(i)+8)=n
*_i64(a,uint32(i))=n
*_i32(a,uint32(c))=b
if d!=0{goto l
}
v=b
m:S= *_i32(a,uint32(v))
T=int32(*_u8(a,uint32(S)+87))
if T!=0{goto b
}
U=Fn23505(m,l0,u)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
j= *_i32(a,uint32(t)+4)
if j==0{goto c
}
w=0
*_i32(a,uint32(o)+16)=w
G=0
*_i64(a,uint32(o)+8)=G
*_i64(a,uint32(o))=G
*_i32(a,uint32(c)+40)=15621
*_i32(a,uint32(c)+36)=b
x= *_i32(a,uint32(j))
if x<=w{goto c
}
y=j+8
k=x
q=y
n:z= *_i32(a,uint32(q))
if z!=0{goto o
}
if k<2{goto e
}
p:k=k-1
q=q+16
goto n
l:Fn23517(m,b,u,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(c))
v=R
goto m
c:F=p+1
ab= *_i32(a,uint32(e))
if F<ab{p=F
goto k
}
goto j
q:A= *_i32(a,uint32(j))
if A<=0{goto c
}
r=0
r:B=y+r<<4
Y=int32(*_u8(a,uint32(B)+9))
if Y&3!=0{goto f
}
C= *_i32(a,uint32(b)+280)
if C==0{goto f
}
Z= *_i32(a,uint32(B)+4)
l=C
s:aa= *_i32(a,uint32(l))
if Z==aa{goto t
}
D= *_i32(a,uint32(l)+12)
if D!=0{l=D
goto s
}
f:E=r+1
if E!=A{r=E
goto r
}
goto c
e:goto q
o:W=Fn23462(m,g+-28,z)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto e
}
if 1<k{goto p
}
goto e
t: *_i32(a,uint32(l))=0
goto f
}
func Fn23751(m*base.Module,l0 int32){a:=m.M
var n,o,p,g,q,r,c,s,d,h,i,f,j,t,u,e int32
var b,v,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,k,l,af int32
_,_,_,_=H,J,Z,ab
n=m.G0
o=m.G4
if n-o<65536{goto h
}
p=m.G0
m.G0=p-32
g= *_i32(a,uint32(l0)+12)
if 0<g{goto i
}
j:af=m.G0
m.G0=af+32
return
h:base.Wasm_trap_unreachable()
for{}
i:q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q))
c= *_i32(a,uint32(r))
s= *_i32(a,uint32(l0)+24)
d=s
h=g*48
k:i=d+10
f=int32(*_u16(a,uint32(i)))
if f&1==0{e=f
goto c
}
j= *_i32(a,uint32(d))
if j==0{e=f
goto c
}
Fn22853(m,c,j)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u=int32(*_u16(a,uint32(i)))
e=u
c:if e&48==0{goto a
}
b= *_i32(a,uint32(d+24))
Fn23751(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if e&16!=0{goto l
}
if b==0{goto a
}
if c==0{goto d
}
O= *_i32(a,uint32(c)+356)
if uint32(O)<=uint32(b){goto e
}
P= *_i32(a,uint32(c)+348)
if uint32(P)<=uint32(b){goto m
}
R= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(R){goto e
}
S= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=S
*_i32(a,uint32(c)+336)=b
a:k=48
l=h-k
if l!=0{d=d+k
h=l
goto k
}
goto j
b:return
l:if b==0{goto a
}
if c==0{goto f
}
w= *_i32(a,uint32(c)+356)
if uint32(w)<=uint32(b){goto g
}
x= *_i32(a,uint32(c)+348)
if uint32(x)<=uint32(b){goto n
}
z= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(z){goto g
}
A= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=A
*_i32(a,uint32(c)+336)=b
goto a
f:D= *(*int32)(unsafe.Add(a,_consts[113]))
if D!=0{goto o
}
p:L= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[L].(func(*base.Module,int32))(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto a
g:B= *_i32(a,uint32(c)+528)
if B==0{goto f
}
Fn22852(m,c,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto a
n:y= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=y
*_i32(a,uint32(c)+344)=b
goto a
o:E= *(*int32)(unsafe.Add(a,_consts[115]))
F=m.T0[E].(func(*base.Module,int32)int32)(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H=28166848
I= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=I-F
J=28166884
K= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=K-1
goto p
d:V= *(*int32)(unsafe.Add(a,_consts[113]))
if V!=0{goto q
}
r:ad= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[ad].(func(*base.Module,int32))(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto a
e:T= *_i32(a,uint32(c)+528)
if T==0{goto d
}
Fn22852(m,c,b)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
goto a
m:Q= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=Q
*_i32(a,uint32(c)+344)=b
goto a
q:W= *(*int32)(unsafe.Add(a,_consts[115]))
X=m.T0[W].(func(*base.Module,int32)int32)(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
Z=28166848
aa= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=aa-X
ab=28166884
ac= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=ac-1
goto r
}
func Fn23950(m*base.Module,l0 int32){a:=m.M
var s,t,u,c,v,d,j,e,w,k,l,f,x,n,b,y int32
var z,g,o,p,A,B,C,D,E,F,q,G,H,r,I,h int32
var J,K,L,N,O,P,Q,R,S,T,i,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
_,_,_,_,_,_,_=w,O,Q,Y,aa,ai,ak
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
m.G0=u-32
c= *_i32(a,uint32(l0))
v= *_i32(a,uint32(l0)+48)
if v==0{goto b
}
d= *_i32(a,uint32(l0)+52)
j=int32(uint32(d)>>1)
e= *_i32(a,uint32(l0)+36)
w=base.B2i32(uint32(e)<uint32(d))
if uint32(e)<uint32(d){goto d
}
k=j
e:if uint32(e)<uint32(d){goto f
}
l=j-1
g:f=k
h:x= *_i32(a,uint32(l0)+56)
n=x+f<<2
i:b= *_i32(a,uint32(n))
if b!=0{goto j
}
if f==l{goto b
}
C= *_i32(a,uint32(l0)+52)
D=base.I32_rem_u_s(f+1,C)
f=D
goto h
c:base.Wasm_trap_unreachable()
for{}
k:ao=m.G0
m.G0=ao+32
return
b:E= *_i32(a,uint32(c)+4)
F= *_i32(a,uint32(l0)+28)
q=E-F
*_i32(a,uint32(c)+4)=q
G= *_i32(a,uint32(c)+8)
H= *_i32(a,uint32(l0)+24)
r=G-H
*_i32(a,uint32(c)+8)=r
*_i32(a,uint32(c)+12)=q-r+10
Fn23952(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
h= *_i32(a,uint32(l0)+64)
if h!=0{goto l
}
m:i= *_i32(a,uint32(l0)+56)
if i!=0{goto n
}
o:ae= *(*int32)(unsafe.Add(a,_consts[113]))
if ae!=0{goto p
}
q:am= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[am].(func(*base.Module,int32))(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto k
d:k=0
goto e
f:l=e
goto g
j:y= *_i32(a,uint32(b)+16)
*_i32(a,uint32(n))=y
z= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=z-1
g= *_i32(a,uint32(b)+24)
if g!=0{goto r
}
s:Fn23955(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto i
r:o= *_i32(a,uint32(b)+28)
*_i32(a,uint32(o)+24)=g
*_i32(a,uint32(g)+28)=o
*_i32(a,uint32(b)+24)=0
p= *_i32(a,uint32(b)+20)
A= *_i32(a,uint32(p)+44)
*_i32(a,uint32(p)+44)=A-1
goto s
a:return
l:J= *(*int32)(unsafe.Add(a,_consts[113]))
if J!=0{goto t
}
u:S= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[S].(func(*base.Module,int32))(m,h)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto m
t:K= *(*int32)(unsafe.Add(a,_consts[115]))
L=m.T0[K].(func(*base.Module,int32)int32)(m,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=28166848
P= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=P-L
Q=28166884
R= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=R-1
goto u
n:U= *(*int32)(unsafe.Add(a,_consts[113]))
if U!=0{goto v
}
w:ac= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[ac].(func(*base.Module,int32))(m,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto o
v:V= *(*int32)(unsafe.Add(a,_consts[115]))
W=m.T0[V].(func(*base.Module,int32)int32)(m,i)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=28166848
Z= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=Z-W
aa=28166884
ab= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=ab-1
goto w
p:af= *(*int32)(unsafe.Add(a,_consts[115]))
ag=m.T0[af].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=28166848
aj= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=aj-ag
ak=28166884
al= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=al-1
goto q
}
func Fn24026(m*base.Module,l0 int32)int32{a:=m.M
var C,aT,aU,aV,aW,ai,aX,aY,b,aZ,aj,a0,a1,ak,a2,l int32
var n,D,t,a3,E,F,a4,a5,al,am,i,G,u,an,a6,ao int32
var ap,a7,a8,a9,aq,v,ar,as,H,I,at,ba,J,au,K,f int32
var bb,bc,bd,be,bf,bg,bh,bi,av,L,N,O,P,Q,R,aw int32
var S,j,o,ax,h,bj,ay,az,bk,bl,aA,bm,T,aB,c,aC int32
var bn,bo,bp,p,q,U,w,bq,V,W,br,bs,aD,aE,k,X int32
var x,aF,bt,aG,aH,bu,bv,bw,aI,y,aJ,aK,Y,Z,aL,bx int32
var aa,aM,ab,g,by,bz,bA,bB,bC,bD,bE,bF,aN,ac,z,A int32
var B,ad,aO,aP,r,ae,af,bG,bH,aQ,bI,bJ,bK,bL,bM,bN int32
var bO,bP,bQ,bR,bS int32
var d,ag,aR,e,s,ah,aS int64
_,_=bM,bO
C=0
aT=m.G0
aU=m.G4
if aT-aU<65536{goto e
}
aV=m.G0
m.G0=aV-32
d= *_i64(a,uint32(l0)+16)
aW= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(aW)+16)
aX=Fn22857(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{goto f
}
g:P=C
Q=C
R=7
aw=C
h:if 0<ai{goto i
}
aP=P
r=Q
ae=R
j:if ae==0{goto k
}
aQ=ae
l:if r!=0{goto m
}
n:bS=m.G0
m.G0=bS+32
return aQ
e:base.Wasm_trap_unreachable()
for{}
o:if uint64(d)<=127{goto p
}
if uint64(d)<=16383{goto q
}
ak=0
if uint64(d)<=72057594037927935{goto r
}
*_u8(a,uint32(b)+8)=uint8(d)
K=base.I32_wrap_i64(d)
f=128
bb=int32(uint32(K)>>8)|f
*_u8(a,uint32(b)+7)=uint8(bb)
bc=int32(uint32(K)>>15)|f
*_u8(a,uint32(b)+6)=uint8(bc)
bd=int32(uint32(K)>>22)|f
*_u8(a,uint32(b)+5)=uint8(bd)
be=base.I32_wrap_i64(int64(uint64(d)>>29))|f
*_u8(a,uint32(b)+4)=uint8(be)
bf=base.I32_wrap_i64(int64(uint64(d)>>36))|f
*_u8(a,uint32(b)+3)=uint8(bf)
bg=base.I32_wrap_i64(int64(uint64(d)>>43))|f
*_u8(a,uint32(b)+2)=uint8(bg)
bh=base.I32_wrap_i64(int64(uint64(d)>>50))|f
*_u8(a,uint32(b)+1)=uint8(bh)
bi=base.I32_wrap_i64(int64(uint64(d)>>57))|f
*_u8(a,uint32(b))=uint8(bi)
av=9
s:L=ak
N=64
O=av
b:P=O
Q=b
R=L
aw=N
goto h
a:return 0
f:b=Fn22861(m,0,64)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if b!=0{goto o
}
goto g
p: *_u8(a,uint32(b))=uint8(d)
L=0
N=64
O=1
goto b
q:aj=base.I32_wrap_i64(d)
a0=aj&127
*_u8(a,uint32(b)+1)=uint8(a0)
a1=int32(uint32(aj)>>7)|128
*_u8(a,uint32(b))=uint8(a1)
L=0
N=64
O=2
goto b
r:a2=m.G0
l=a2-16
ag=d
n=1
D=l+3
t=ak
t:a3=base.I32_wrap_i64(ag)|128
*_u8(a,uint32(t+(l+6)))=uint8(a3)
E=1
F=t+E
aR=int64(uint64(ag)>>7)
if aR!=0{ag=aR
n=n+E
D=D+E
t=F
goto t
}
a4=int32(*_u8(a,uint32(l)+6))
a5=a4&127
*_u8(a,uint32(l)+6)=uint8(a5)
al=n&3
am=0
if 4<=uint32(n){goto u
}
ar=t
as=am
v:H=b+as
I=l+6+ar
at=al
w:ba=int32(*_u8(a,uint32(I)))
*_u8(a,uint32(H))=uint8(ba)
J=1
au=at-J
if au!=0{H=H+J
I=I-J
at=au
goto w
}
x:av=F
goto s
u:i=D
G=am
y:u=b+G
an=3
a6=int32(*_u8(a,uint32(i+an)))
*_u8(a,uint32(u))=uint8(a6)
ao=1
ap=2
a7=int32(*_u8(a,uint32(i+ap)))
*_u8(a,uint32(u+ao))=uint8(a7)
a8=int32(*_u8(a,uint32(i+ao)))
*_u8(a,uint32(u+ap))=uint8(a8)
a9=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(u+an))=uint8(a9)
aq=4
v=G+aq
if n&-4!=v{i=i-aq
G=v
goto y
}
if al==0{goto x
}
ar=v^ -1+F
as=v
goto v
i:S=0
j=P
o=Q
ax=R
h=aw
z:bj= *_i32(a,uint32(l0)+24)
e= *_i64(a,uint32(bj+S<<3))
ay=j+9
if uint32(h)<uint32(ay){goto A
}
T=o
aB=h
B:c=j+T
if uint64(e)<=127{goto C
}
if uint64(e)<=16383{goto D
}
if uint64(e)<=72057594037927935{goto E
}
*_u8(a,uint32(c)+8)=uint8(e)
ab=base.I32_wrap_i64(e)
g=128
by=int32(uint32(ab)>>8)|g
*_u8(a,uint32(c)+7)=uint8(by)
bz=int32(uint32(ab)>>15)|g
*_u8(a,uint32(c)+6)=uint8(bz)
bA=int32(uint32(ab)>>22)|g
*_u8(a,uint32(c)+5)=uint8(bA)
bB=base.I32_wrap_i64(int64(uint64(e)>>29))|g
*_u8(a,uint32(c)+4)=uint8(bB)
bC=base.I32_wrap_i64(int64(uint64(e)>>36))|g
*_u8(a,uint32(c)+3)=uint8(bC)
bD=base.I32_wrap_i64(int64(uint64(e)>>43))|g
*_u8(a,uint32(c)+2)=uint8(bD)
bE=base.I32_wrap_i64(int64(uint64(e)>>50))|g
*_u8(a,uint32(c)+1)=uint8(bE)
bF=base.I32_wrap_i64(int64(uint64(e)>>57))|g
*_u8(a,uint32(c))=uint8(bF)
aN=9
F:ac=aN
c:z=j+ac
A=T
B=ax
ad=aB
d:aO=S+1
if aO!=ai{S=aO
j=z
o=A
ax=B
h=ad
goto z
}
aP=z
r=A
ae=B
goto j
A:if h!=0{goto G
}
az=64
H:s=base.I64_extend_i32_s(az)
I:if uint64(s)<uint64(base.I64_extend_i32_u(ay)){s=s<<1
goto I
}
bk=Fn22857(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!=0{goto J
}
aA=Fn22861(m,o,s)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if aA==0{goto K
}
T=aA
aB=base.I32_wrap_i64(s)
goto B
G:az=h
goto H
J:z=j
A=o
B=7
ad=h
goto d
K:z=j
A=o
B=7
ad=h
goto d
C: *_u8(a,uint32(c))=uint8(e)
ac=1
goto c
D:aC=base.I32_wrap_i64(e)
bn=aC&127
*_u8(a,uint32(c)+1)=uint8(bn)
bo=int32(uint32(aC)>>7)|128
*_u8(a,uint32(c))=uint8(bo)
ac=2
goto c
E:bp=m.G0
p=bp-16
ah=e
q=1
U=p+3
w=0
L:bq=base.I32_wrap_i64(ah)|128
*_u8(a,uint32(w+(p+6)))=uint8(bq)
V=1
W=w+V
aS=int64(uint64(ah)>>7)
if aS!=0{ah=aS
q=q+V
U=U+V
w=W
goto L
}
br=int32(*_u8(a,uint32(p)+6))
bs=br&127
*_u8(a,uint32(p)+6)=uint8(bs)
aD=q&3
aE=0
if 4<=uint32(q){goto M
}
aJ=w
aK=aE
N:Y=c+aK
Z=p+6+aJ
aL=aD
O:bx=int32(*_u8(a,uint32(Z)))
*_u8(a,uint32(Y))=uint8(bx)
aa=1
aM=aL-aa
if aM!=0{Y=Y+aa
Z=Z-aa
aL=aM
goto O
}
P:aN=W
goto F
M:k=U
X=aE
Q:x=c+X
aF=3
bt=int32(*_u8(a,uint32(k+aF)))
*_u8(a,uint32(x))=uint8(bt)
aG=1
aH=2
bu=int32(*_u8(a,uint32(k+aH)))
*_u8(a,uint32(x+aG))=uint8(bu)
bv=int32(*_u8(a,uint32(k+aG)))
*_u8(a,uint32(x+aH))=uint8(bv)
bw=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(x+aF))=uint8(bw)
aI=4
y=X+aI
if q&-4!=y{k=k-aI
X=y
goto Q
}
if aD==0{goto P
}
aJ=y^ -1+W
aK=y
goto N
k:af= *_i32(a,uint32(l0)+4)
Fn24056(m,af,1,r,aP)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(af)+44)
*_i32(a,uint32(af)+44)=0
aQ=bH
goto l
m:bI= *(*int32)(unsafe.Add(a,_consts[113]))
if bI!=0{goto R
}
S:bQ= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[bQ].(func(*base.Module,int32))(m,r)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto n
R:bJ= *(*int32)(unsafe.Add(a,_consts[115]))
bK=m.T0[bJ].(func(*base.Module,int32)int32)(m,r)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM=28166848
bN= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=bN-bK
bO=28166884
bP= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=bP-1
goto S
}
func Fn24204(m*base.Module,l0 int32){a:=m.M
var u,v,w,x,y,z,c,e,A,B,C,k,D,E,b,l int32
var n,o,f,p,q,g,F,G,H,I,J,K,L,N,O,P int32
var Q,h,r,R,S,T,U,V,W,X,Y,Z,aa,i,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,d,j,s,al,am,an int32
var t int64
_,_,_,_,_,_,_=D,J,L,V,X,af,ah
u=m.G0
v=m.G4
if u-v<65536{goto c
}
w=m.G0
m.G0=w-32
*_i64(a,uint32(l0)+48)=0
x= *_i32(a,uint32(l0)+8)
y= *_i32(a,uint32(x)+12)
z= *_i32(a,uint32(y)+16)
c= *_i32(a,uint32(l0)+16)
if c!=0{goto d
}
e:b= *_i32(a,uint32(l0)+20)
if b==0{goto b
}
l= *_i32(a,uint32(b))
n=1
*_i32(a,uint32(b))=l-n
if n<l{goto b
}
o= *_i32(a,uint32(b)+28)
if 0<o{goto f
}
g:R= *(*int32)(unsafe.Add(a,_consts[113]))
if R!=0{goto h
}
i:Z= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[Z].(func(*base.Module,int32))(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b: *_i64(a,uint32(l0)+16)=0
i= *_i32(a,uint32(l0)+28)
if i!=0{goto j
}
k:d=0
*_i32(a,uint32(l0)+80)=d
t=0
*_i64(a,uint32(l0)+72)=t
*_i32(a,uint32(l0)+12)=d
*_i64(a,uint32(l0)+24)=4294967295
*_i64(a,uint32(l0)+32)=t
j=z<<3
s=base.B2i32(j==d)
if s==d{goto l
}
m:if s==0{goto n
}
o:an=m.G0
m.G0=an+32
return
c:base.Wasm_trap_unreachable()
for{}
d:e= *_i32(a,uint32(c)+28)
A= *_i32(a,uint32(c)+24)
Fn24060(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn24061(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k= *_i32(a,uint32(e)+52)
if k!=0{goto p
}
q: *_i32(a,uint32(e)+44)=0
goto e
a:return
p: *_i32(a,uint32(e)+52)=0
D=Fn23062(m,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto q
f:f=b+40
p=0
q=o
r:g= *_i32(a,uint32(f))
if g!=0{goto s
}
h=q
t:r=p+1
if r<h{f=f+12
p=r
q=h
goto r
}
goto g
s:F= *(*int32)(unsafe.Add(a,_consts[113]))
if F!=0{goto u
}
v:O= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[O].(func(*base.Module,int32))(m,g)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+28)
h=Q
goto t
u:G= *(*int32)(unsafe.Add(a,_consts[115]))
H=m.T0[G].(func(*base.Module,int32)int32)(m,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=28166848
K= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=K-H
L=28166884
N= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=N-1
goto v
h:S= *(*int32)(unsafe.Add(a,_consts[115]))
T=m.T0[S].(func(*base.Module,int32)int32)(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=28166848
W= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=W-T
X=28166884
Y= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=Y-1
goto i
j:ab= *(*int32)(unsafe.Add(a,_consts[113]))
if ab!=0{goto w
}
x:aj= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[aj].(func(*base.Module,int32))(m,i)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto k
w:ac= *(*int32)(unsafe.Add(a,_consts[115]))
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,i)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=28166848
ag= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=ag-ad
ah=28166884
ai= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=ai-1
goto x
l:al= *_i32(a,uint32(l0)+40)
base.MemoryFill(m,al,int32(0),j)
goto m
n:am= *_i32(a,uint32(l0)+44)
base.MemoryFill(m,am,int32(0),j)
goto o
}
func Fn24444(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var I,b,n,J,d,K,L,h,f,o,p,N,O,P,q,r int32
var s,t,i,u,j,k,v,e,w,l,x,y,Q,z,R,S int32
var A,T,U,g,V,W,X,B,C,D,Y,Z,aa,E,ab,ac int32
var F,ad,G,ae,H,af,ag,ah,ai,c int32
_=K
I=m.G0
b=I-16
m.G0=b
n=3
if l0==0{c=n
goto a
}
J= *_i32(a,uint32(l0))
if J!=2115074590{c=n
goto a
}
d=l0+12
K=Fn37806(m,d)
a=m.M
L= *_i32(a,uint32(l0)+8)
h=0
f= *_i32(a,uint32(d))
o=f&128
p=f&15
if p==h{j=h
k=h
goto f
}
N=28255056
O= *(*int32)(unsafe.Add(a,_consts[118]))
if O!=N{goto j
}
k:P= *(*int32)(unsafe.Add(a,_consts[119]))
q= *_i32(a,uint32(d)+4)
if P!=q&1073741823{goto g
}
if f&3!=1{goto h
}
r= *_i32(a,uint32(d)+20)
if r==0{goto h
}
*_i32(a,uint32(d)+20)=r-1
l:if 1<uint32(L){c=2
goto a
}
*_i32(a,uint32(b)+12)=l2
l=1
switch l1-l{case 0:goto m
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
default:c=l
}
a:m.G0=b+16
return c
g:goto l
f:v=l0+16
r:e= *_i32(a,uint32(v))
if e==e{goto s
}
w=e
t: *_i32(a,uint32(v))=w
if e!=e{goto r
}
if p==0{goto i
}
if o==0{goto i
}
*_i32(a,uint32(k)+80)=0
i:goto g
j:Fn37797(m)
a=m.M
goto k
h:if o!=0{goto u
}
v:s=q<<1&(f<<29)>>31&2147483647
t= *_i32(a,uint32(d)+12)
i= *_i32(a,uint32(d)+16)
*_i32(a,uint32(t))=i
u=28255056
if i==28255128{j=s
k=u
goto f
}
*_i32(a,uint32(i-4))=t
j=s
k=u
goto f
u: *(*int32)(unsafe.Add(a,_consts[120]))=l0+28
goto v
s:w=j
goto t
e:c=0
goto a
b:ai= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=int32(int64(ai)|int64(int32(1)<<(uint(y)%32)))
goto e
w:ag=Fn25350(m,25,l0+160)
a=m.M
ah=m.ExcPending
if ah!=0{goto d
}
if ag==0{goto b
}
c=4
goto a
q:H= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=H+4
af= *_i32(a,uint32(H))
*_i32(a,uint32(l0)+48)=af
goto e
p:G= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=G+4
ae= *_i32(a,uint32(G))
*_i32(a,uint32(l0)+44)=ae
goto e
o:F= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=F+4
ad= *_i32(a,uint32(F))
*_i32(a,uint32(l0)+40)=ad
goto e
n:B= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=B+4
C= *_i32(a,uint32(B))
switch C-2{case 0:goto x
case 1,3:goto c
case 2:goto y
default:c=l
goto a
case 5:goto z
}
m:x= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=x+4
y= *_i32(a,uint32(x))
switch y-2{case 0:goto A
case 1:goto b
case 2:goto B
case 3:goto C
case 4:c=5
goto a
case 5:goto D
default:}
c=1
goto a
B:X= *_i32(a,uint32(l0)+160)
if X==0{goto w
}
goto b
C:U=int32(*_u8(a,uint32(l0)+124))
if U&2!=0{goto b
}
g=l0+56
Fn24531(m,g,103,16148,16149,16150)
a=m.M
*_i32(a,uint32(g)+64)=l0
V=int32(*_u8(a,uint32(g)+68))
W=V|2
*_u8(a,uint32(g)+68)=uint8(W)
goto b
D:S= *_i32(a,uint32(l0)+156)
if S!=0{goto b
}
A=Fn24542(m)
a=m.M
T=m.ExcPending
if T!=0{goto d
}
*_i32(a,uint32(l0)+156)=A
if A!=0{goto b
}
c=4
goto a
A:Q= *_i32(a,uint32(l0)+152)
if Q!=0{goto b
}
z=Fn24435(m)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
*_i32(a,uint32(l0)+152)=z
if z!=0{goto b
}
c=4
goto a
d:return 0
c:ac= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ac&base.I32_rotl(int32(-2),C)
goto e
y:E= *_i32(a,uint32(l0)+160)
if E==0{goto c
}
Fn25351(m,E)
a=m.M
ab=m.ExcPending
if ab!=0{goto d
}
*_i32(a,uint32(l0)+160)=0
goto c
z:Z= *_i32(a,uint32(l0)+156)
if Z==0{goto c
}
Fn24543(m,l0+156)
a=m.M
aa=m.ExcPending
if aa!=0{goto d
}
goto c
x:D= *_i32(a,uint32(l0)+152)
if D==0{goto c
}
Fn24439(m,D)
a=m.M
Y=m.ExcPending
if Y!=0{goto d
}
*_i32(a,uint32(l0)+152)=0
goto c
}
func Fn25077(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,r,s,t,c,u,g,v,d,h,w,x,y,z,i,k int32
var A,B,C,D,E,F,G,H,I,J,l,K,n,o,L,N int32
var O,P,Q,j,R,S,b,p,T,q,U,V,W,X,e int32
f=0
r=m.G0
s=m.G4
if r-s<65536{goto g
}
t=m.G0
c=t-32
m.G0=c
u= *_i32(a,uint32(l0)+16)
g=Fn25192(m,u,8746156)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
h=Fn24524(m,l0,8398560)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if g==0{goto h
}
if h==0{goto i
}
x= *_i32(a,uint32(h)+4)
y= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[y].(func(*base.Module,int32))(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(h)+4)=0
i= *_i32(a,uint32(l0)+1072)
if l1!=0{goto j
}
if i&1!=0{b=f
goto b
}
I= *_i32(a,uint32(l0)+1020)
if I==0{b=f
goto b
}
J=int32(*_u8(a,uint32(l0)+2166))
if J&1==0{goto k
}
l:if i&1073741824==0{goto d
}
n= *_i32(a,uint32(g)+108)
if n==11{goto d
}
o= *_i32(a,uint32(l0)+2064)
if o!=0{goto m
}
O= *(*int32)(unsafe.Add(a,_consts[122]))
if O<=0{goto d
}
n: *_i32(a,uint32(c)+20)=9328239
P= *_i32(a,uint32(n<<2)+uint32(_consts[123]))
*_i32(a,uint32(c)+16)=P
Fn24499(m,l0,8614281,c+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d: *_i32(a,uint32(g)+108)=11
o:j=Fn24830(m,l0,g,1,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(g)+108)
if S==0{b=j
goto b
}
if j==0{goto o
}
b=j
b:p=0
*_i32(a,uint32(h))=p
T=int32(*_u8(a,uint32(l0)+1075))
if T&64==p{e=b
goto c
}
q= *_i32(a,uint32(l0)+2064)
if q!=0{goto p
}
W= *(*int32)(unsafe.Add(a,_consts[122]))
if W<=0{e=b
goto c
}
q: *_i32(a,uint32(c)+8)=b
*_i32(a,uint32(c)+4)=l2
*_i32(a,uint32(c))=l1
Fn24499(m,l0,9104108,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=b
c:m.G0=c+32
return e
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:e=2
goto c
i:e=f
goto c
j:if i&1073741824==0{goto f
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto r
}
C= *(*int32)(unsafe.Add(a,_consts[124]))
if C<=0{goto f
}
s:Fn24494(m,l0,8530168,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f:if d==0{goto e
}
switch int32(1){case 0:goto t
case 1:goto u
case 2:goto v
default:}
e:b=l1
goto b
r:A= *_i32(a,uint32(k)+4)
if A<=0{goto f
}
B= *(*int32)(unsafe.Add(a,_consts[124]))
if 0<B{goto s
}
goto f
v:G=Fn24323(m,d)
a=m.M
if G!=0{goto e
}
H= *_i32(a,uint32(d)+440)
*_i32(a,uint32(d)+440)=H|4
goto e
u:F= *_i32(a,uint32(d)+440)
*_i32(a,uint32(d)+440)=F|4
goto e
t:E= *_i32(a,uint32(d)+440)
*_i32(a,uint32(d)+440)=E& -5
goto e
k:l= *_i32(a,uint32(l0)+496)
if l==0{b=f
goto b
}
K= *_i32(a,uint32(l)+8)
if K==0{b=f
goto b
}
goto l
m:L= *_i32(a,uint32(o)+4)
if L<=0{goto d
}
N= *(*int32)(unsafe.Add(a,_consts[122]))
if 0<N{goto n
}
goto d
p:U= *_i32(a,uint32(q)+4)
if U<=0{e=b
goto c
}
V= *(*int32)(unsafe.Add(a,_consts[122]))
if 0<V{goto q
}
e=b
goto c
}
func Fn25597(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,c,b,B,C,D,n,o,p,E,f,F,G,H,I,g int32
var h,J,q,K,e,L,r,N,s,O,t,u,i,P,v,Q int32
var R,S,j,T,w,U,V,W,X,Y,Z,aa,ab,ac,ad,k int32
var x,y,l,ae,af,ag,ah,z,ai,aj,ak,al,am,d int32
_=U
A=m.G0
c=A-16
m.G0=c
b= *_i32(a,uint32(l0)+76)
B= *_i32(a,uint32(l0)+456)
switch B{case 0:goto f
default:case 2:goto c
case 3:goto d
case 17:goto g
}
h:al=Fn25714(m,b,-22,8686919)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d=al
b:m.G0=c+16
return d
d:y=4
l=Fn25735(m,b,24637593,c+8,c+y,1,l0+468,y,l0+472)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if l== -37{d= -37
goto b
}
if l==0{goto i
}
e: *_i32(a,uint32(l0)+456)=17
ag=Fn25714(m,b,l,8546610)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d=ag
goto b
c:R= *_i32(a,uint32(l0)+460)
S= *_i32(a,uint32(l0)+464)
j=Fn25764(m,b,R,S,l3,l4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if j!=0{goto j
}
ab= *_i32(a,uint32(l0)+460)
ac= *_i32(a,uint32(b)+12)
m.T0[ac].(func(*base.Module,int32,int32))(m,ab,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+460)=0
k= *_i32(a,uint32(l0)+28)
x=8
*_i32(a,uint32(l0+468))=int32(uint32((k^base.I32_rotr(k,int32(16)))&-16711936)>>(uint(x)%32))^base.I32_rotr(k,x)
*_i32(a,uint32(l0)+456)=3
goto d
f: *_i64(a,uint32(l0)+472)=0
n=l2+10
*_i32(a,uint32(l0)+464)=n
if l3!=0{goto k
}
p=n
l:E= *_i32(a,uint32(b)+4)
f=m.T0[E].(func(*base.Module,int32,int32)int32)(m,p,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+460)=f
if f==0{goto m
}
*_i32(a,uint32(c)+12)=f+1
I=98
*_u8(a,uint32(f))=uint8(I)
g=c+12
h= *_i32(a,uint32(l0)+48)
J= *_i32(a,uint32(g))
q=8
*_i32(a,uint32(J))=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(h,q)
K= *_i32(a,uint32(g))
*_i32(a,uint32(g))=K+4
e=c+12
L= *_i32(a,uint32(e))
r=8
*_i32(a,uint32(L))=int32(uint32((l2^base.I32_rotr(l2,int32(16)))&-16711936)>>(uint(r)%32))^base.I32_rotr(l2,r)
N= *_i32(a,uint32(e))
s=N+4
*_i32(a,uint32(e))=s
if l2!=0{goto n
}
o:t= *_i32(a,uint32(c)+12)
u=1
*_i32(a,uint32(c)+12)=t+u
*_u8(a,uint32(t))=uint8(u)
if l3!=0{goto p
}
q: *_i32(a,uint32(l0)+456)=2
goto c
g:C=Fn25714(m,b,-39,9045736)
a=m.M
D=m.ExcPending
if D==0{d=C
goto b
}
a:return 0
k:o=l2+14
*_i32(a,uint32(l0)+464)=o
p=o
goto l
m:G=Fn25714(m,b,-6,8462186)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=G
goto b
n:if l2!=0{goto r
}
s:O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+l2
goto o
r:base.MemoryCopy(m,s,l1,l2)
goto s
p:i=c+12
P= *_i32(a,uint32(i))
v=8
*_i32(a,uint32(P))=int32(uint32((l4^base.I32_rotr(l4,int32(16)))&-16711936)>>(uint(v)%32))^base.I32_rotr(l4,v)
Q= *_i32(a,uint32(i))
*_i32(a,uint32(i))=Q+4
goto q
j:w= -37
if j==w{goto t
}
W= *_i32(a,uint32(l0)+460)
X= *_i32(a,uint32(b)+12)
m.T0[X].(func(*base.Module,int32,int32))(m,W,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i64(a,uint32(l0)+456)=17
Z=Fn25714(m,b,j,8462840)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d=Z
goto b
t:U=Fn25714(m,b,-37,8462804)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=w
goto b
u:z= *_i32(a,uint32(c)+8)
ai=int32(*_u8(a,uint32(z)))
aj= *_i32(a,uint32(b)+12)
m.T0[aj].(func(*base.Module,int32,int32))(m,z,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l0)+456)=17
if ai==99{d=0
goto b
}
goto h
i:af= *_i32(a,uint32(c)+4)
if af!=0{goto u
}
goto e
goto e
}
func Fn26002(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var z,b,e,j,A,B,k,C,D,E,l,F,f,G,n,o int32
var H,I,J,p,K,g,L,h,q,N,O,P,r,Q,i,R int32
var S,T,U,V,W,X,d int32
var Y,c,s,t,u,v,w,x,y int64
z=m.G0
b=z-80
m.G0=b
if 8<uint64(l2){goto d
}
switch base.I32_wrap_i64(l2)-1{case 0:goto e
case 1:goto f
case 2,4,5,6:goto d
case 3:goto g
case 7:goto h
default:}
*_i64(a,uint32(l1))=0
d=1
a:m.G0=b+80
return d
b:d=0
goto a
d:V= *_i32(a,uint32(l0)+12)
W= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b)+8)=l2
*_i32(a,uint32(b))=W
Fn25952(m,V,9156077,b)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
goto b
h:r= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(r)+4)
i= *_i32(a,uint32(l0)+4)
if 8<=uint32(Q-i){goto i
}
S= *_i32(a,uint32(l0)+12)
T= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+68)=8
*_i32(a,uint32(b)+64)=T
Fn25952(m,S,9334741,b- -64)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
goto b
g:p= *_i32(a,uint32(l0))
K= *_i32(a,uint32(p)+4)
g= *_i32(a,uint32(l0)+4)
if 4<=uint32(K-g){goto j
}
N= *_i32(a,uint32(l0)+12)
O= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+52)=4
*_i32(a,uint32(b)+48)=O
Fn25952(m,N,9334741,b+48)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
goto b
f:l= *_i32(a,uint32(l0))
F= *_i32(a,uint32(l)+4)
f= *_i32(a,uint32(l0)+4)
if 2<=uint32(F-f){goto k
}
H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+36)=2
*_i32(a,uint32(b)+32)=I
Fn25952(m,H,9334741,b+32)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
goto b
e:e= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l0))
A= *_i32(a,uint32(j)+4)
if e!=A{goto l
}
C= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+20)=1
*_i32(a,uint32(b)+16)=D
Fn25952(m,C,9334741,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
goto b
l:B= *_i32(a,uint32(j))
Y=int64(*_u8(a,uint32(B+e)))
k=1
*_i32(a,uint32(l0)+4)=e+k
*_i64(a,uint32(l1))=Y
d=k
goto a
c:return 0
k:G= *_i32(a,uint32(l))
n=int32(*_u16(a,uint32(G+f)))
*_i32(a,uint32(l0)+4)=f+2
o=8
*_i64(a,uint32(l1))=base.I64_extend_i32_u((n<<(uint(o)%32)|int32(uint32(n)>>(uint(o)%32)))&65535)
d=1
goto a
j:L= *_i32(a,uint32(p))
h= *_i32(a,uint32(L+g))
*_i32(a,uint32(l0)+4)=g+4
q=8
*_i64(a,uint32(l1))=base.I64_extend_i32_u(int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(h,q))
d=1
goto a
i:R= *_i32(a,uint32(r))
c= *_i64(a,uint32(R+i))
*_i32(a,uint32(l0)+4)=i+8
s=56
t=65280
u=40
v=16711680
w=24
x=4278190080
y=8
*_i64(a,uint32(l1))=c<<(uint(s)%64)|c&t<<(uint(u)%64)|(c&v<<(uint(w)%64)|c&x<<(uint(y)%64))|(int64(uint64(c)>>(uint(y)%64))&x|int64(uint64(c)>>(uint(w)%64))&v|(int64(uint64(c)>>(uint(u)%64))&t|int64(uint64(c)>>(uint(s)%64))))
d=1
goto a
}
func Fn27083(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var B,c,C,D,E,F,f,G,H,I,J,K,L,N,O,P int32
var Q,b,g,R,S,T,U,V,u,v,e,h,w,W,i,j int32
var k,X,Y,x,Z,aa,ab,l,y,ac,n,o,p,ad,ae,af int32
var z,ag,d,q,ah,ai,A,aj,r,s,t,ak,al,am int32
var an int64
B=m.G0
c=B-16
m.G0=c
if l3==0{goto b
}
if uint64(base.I64_extend_i32_s(l2)*base.I64_extend_i32_s(l1))<=uint64(base.I64_extend_i32_u(l3)){goto b
}
C= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(c)+4)=l2
*_i32(a,uint32(c))=l1
Fn26098(m,C,7,9442287,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:E= *_i32(a,uint32(l0)+48)
if l1==E{goto j
}
k:f=l0+468
G= *_i32(a,uint32(l0)+484)
if(l1+3)>>2<=G{goto l
}
m:I=Fn26220(m,l0,l1,l2,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto c
}
*_i64(a,uint32(l0)+48)=0
K= *_i32(a,uint32(l0)+44)
Fn26098(m,K,2,8556429,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c:P= *_i32(a,uint32(f)+56)
m.T0[P].(func(*base.Module,int32))(m,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l0)+52)=l2
*_i32(a,uint32(l0)+48)=l1
n:b= *_i32(a,uint32(l0)+216)
g= *_i32(a,uint32(b)+76)
if g==0{goto d
}
R= *_i32(a,uint32(b)+256)
S= *_i32(a,uint32(l0)+480)
if R!=S{goto d
}
T= *_i32(a,uint32(b)+260)
U= *_i32(a,uint32(l0)+484)
if T==U{goto e
}
d:if g!=0{goto o
}
p:u= *_i32(a,uint32(l0)+480)
*_i32(a,uint32(b)+256)=u
v= *_i32(a,uint32(l0)+484)
*_i32(a,uint32(b)+260)=v
e=1
h=(v+e)>>(uint(e)%32)*((u+e)>>(uint(e)%32))
w=8
if h!=0{goto q
}
r:i=h*w
j=Fn26112(m,i)
a=m.M
if j==0{goto f
}
if i!=0{goto s
}
t:k=j
u: *_i32(a,uint32(b)+76)=k
if k==0{goto v
}
w:x= *_i32(a,uint32(b)+80)
if x!=0{goto x
}
y:aa= *_i32(a,uint32(l0)+484)
ab= *_i32(a,uint32(l0)+480)
l=aa*ab
y=1
if l!=0{goto z
}
A:n=l*y
o=Fn26112(m,n)
a=m.M
if o==0{goto g
}
if n!=0{goto B
}
C:p=o
D: *_i32(a,uint32(b)+80)=p
if p!=0{goto e
}
ad= *_i32(a,uint32(l0)+44)
Fn26098(m,ad,2,8695073,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e:af= *_i32(a,uint32(l0)+480)
z=1
ag= *_i32(a,uint32(l0)+512)
d=(af>>(uint(z)%32)+16)*(ag>>(uint(z)%32))
q= *_i32(a,uint32(l0)+uint32(_consts[125]))
if q!=0{goto E
}
F:if q!=0{goto G
}
H:A=8
if d!=0{goto I
}
J:r=d*A
s=Fn26112(m,r)
a=m.M
if s==0{goto h
}
if r!=0{goto K
}
L:t=s
M: *_i32(a,uint32(l0)+uint32(_consts[125]))=t
if t==0{goto N
}
i: *_i32(a,uint32(l0)+uint32(_consts[126]))=d
O:am= *_i32(a,uint32(l0)+216)
an= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(am)+264)=an
m.G0=c+16
return
a:return
j:F= *_i32(a,uint32(l0)+52)
if F==l2{goto n
}
goto k
P:N= *_i32(a,uint32(l0)+528)
m.T0[N].(func(*base.Module,int32,int32,int32,int32))(m,f,l1,l2,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
l:H= *_i32(a,uint32(l0)+480)
if(l2+3)>>2<=H{goto P
}
goto m
o:V= *_i32(a,uint32(g-4))
Fn38023(m,V)
a=m.M
goto p
f:k=0
goto u
q:W=base.I32_div_u_s(int32(2147418101),h)
if uint32(W)<uint32(w){goto f
}
goto r
s:base.MemoryFill(m,j,int32(0),i)
goto t
v:X= *_i32(a,uint32(l0)+44)
Fn26098(m,X,2,8529575,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto w
x:Z= *_i32(a,uint32(x-4))
Fn38023(m,Z)
a=m.M
goto y
g:p=0
goto D
z:ac=base.I32_div_u_s(int32(2147418101),l)
if uint32(ac)<uint32(y){goto g
}
goto A
B:base.MemoryFill(m,o,int32(0),n)
goto C
E:ah= *_i32(a,uint32(l0)+uint32(_consts[126]))
if d<=ah{goto O
}
goto F
G:ai= *_i32(a,uint32(q-4))
Fn38023(m,ai)
a=m.M
goto H
h:t=0
goto M
I:aj=base.I32_div_u_s(int32(2147418101),d)
if uint32(aj)<uint32(A){goto h
}
goto J
K:base.MemoryFill(m,s,int32(0),r)
goto L
N:ak= *_i32(a,uint32(l0)+44)
Fn26098(m,ak,2,8529544,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto i
goto i
}
func Fn27455(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var cb,b,F,cc,fl,cd,fm,fn,fo,aK,aL,n,aM,fp,ce,fq int32
var fr,aN,cf,Z,aO,aP,cg,aQ,aa,ch,ab,ci,G,aR,H,fs int32
var cj,ft,ck,cl,cm,cn,co,aS,cp,I,aT,c,g,J,aU,cq int32
var o,cr,fu,aV,cs,ct,ac,fv,cu,aW,cv,aX,fw,cw,fx,cx int32
var aY,aZ,cy,h,cz,fy,fz,cA,fA,cB,fB,cC,cD,cE,cF,p int32
var fC,fD,fE,cG,fF,fG,fH,a0,a1,i,fI,cH,fJ,fK,a2,cI int32
var ad,a3,K,ae,cJ,af,cK,L,a4,ag,fL,cL,cM,cN,cO,cP int32
var a5,cQ,N,a6,d,j,a7,a8,cR,q,cS,cT,cU,ah,fM,cV int32
var a9,cW,ba,fN,cX,bb,bc,cY,r,cZ,fO,fP,c0,fQ,c1,c2 int32
var c3,c4,s,fR,fS,c5,fT,fU,fV,bd,be,bf,ai,fW,c6,fX int32
var fY,bg,c7,aj,bh,ak,c8,al,c9,am,da,O,bi,an,fZ,db int32
var dc,dd,de,df,bj,dg,P,bk,e,k,bl,bm,dh,t,di,dj int32
var dk,ao,f0,dl,bn,dm,bo,f1,dn,bp,bq,do,u,dp,f2,f3 int32
var dq,f4,dr,ds,dt,du,v,f5,f6,dv,f7,f8,f9,br,bs,bt int32
var Q,ga,dw,gb,gc,bu,dx,ap,bv,aq,dy,ar,dz,as,dA,R int32
var bw,at,gd,dB,dC,dD,dE,dF,bx,dG,S,by,f,l,bz,bA int32
var dH,w,dI,dJ,dK,au,ge,dL,bB,dM,bC,gf,dN,bD,bE,dO int32
var x,dP,gg,gh,dQ,gi,dR,dS,dT,dU,y,gj,gk,dV,gl,gm int32
var gn,gp,dW,z,dX,gq,gr,bF,dY,bG,bH,dZ,d0,T,bI,bJ int32
var gs,d1,gt,d2,d3,d4,d5,d6,av,bK,aw,U,bL,d7,A,d8 int32
var gu,bM,d9,ea,ax,gv,eb,bN,ec,bO,gw,ed,gx,ee,ef,gy int32
var gz,eg,gA,gB,gC,gD,eh,B,gE,gF,bP,ei,bQ,ej,ek,V int32
var bR,el,gG,em,en,eo,ep,eq,ay,bS,az,bT,bU,er,C,es int32
var et,eu,aA,gH,ev,bV,ew,bW,gI,ex,ey,gJ,ez,gK,gL,gM int32
var gN,eA,eB,aB,gO,gP,bX,eC,aC,eD,eE,W,bY,eF,gQ,eG int32
var eH,eI,eJ,eK,aD,bZ,aE,b0,b1,eL,D,eM,eN,eO,aF,gR int32
var eP,b2,eQ,b3,gS,eR,eS,gT,eT,gU,gV,gW,gX,eU,eV,X int32
var gY,gZ,b4,eW,aG,eX,eY,Y,b5,eZ,g0,e0,e1,e2,e3,e4 int32
var aH,b6,aI,b7,b8,e5,E,e6,e7,e8,aJ,g1,e9,b9,fa,ca int32
var g2,fb,fc,g3 int32
var fd,g4,g5,fe,g6,g7,ff,g8,g9,fg,ha,hb,fh,hc,hd,fi int64
var he,hf,fj,hg,hh,fk,hi,hj int64
cb=0
b= *_i32(a,uint32(l7)+8)
F= *_i32(a,uint32(l7)+12)
cc=base.B2i32(b!=cb)&base.B2i32(F!=cb)
fl= *_i32(a,uint32(l7)+16)
if fl!=0{goto r
}
if cc!=0{goto s
}
gz= *_i32(a,uint32(l7))
switch gz{case 0:goto t
case 1:goto u
case 2:goto v
default:}
e:return
r:if cc!=0{goto w
}
fE= *_i32(a,uint32(l7))
switch fE{case 0:goto x
case 1:goto y
case 2:goto z
default:goto e
}
w:cd= *_i32(a,uint32(l2)+64)
fm= *_i32(a,uint32(l2)+56)
fn= *_i32(a,uint32(l2)+52)
fo= *_i32(a,uint32(l2)+60)
aK= *_i32(a,uint32(l2)+68)
aL= *_i32(a,uint32(l6))
n= *_i32(a,uint32(l7))
aM=0
fp=m.G0
ce=fp-16
fq=int32(*_i16(a,uint32(cd)+2))
fr=int32(*_i16(a,uint32(cd)))
aN=l1<<2
cf=base.B2i32(aN==aM)
if cf==aM{goto A
}
B:if cf==0{goto C
}
D:Z=aM
aO=ce+8
E:if Z==4{goto F
}
fD=int32(*_i16(a,uint32(Z+aK)))
*_i32(a,uint32(aO))=(fD*325- -64)>>7
Z=Z+2
aO=aO+4
goto E
G:return
A:base.MemoryFill(m,l3,int32(0),aN)
goto B
C:base.MemoryFill(m,l4,int32(0),aN)
goto D
F:aP=1
cg=0
aQ=aP<<(uint(n)%32)>>(uint(aP)%32)
aa=(aQ+fq)>>(uint(n)%32)
ch=cg-aa
ab=(fr+aQ)>>(uint(n)%32)
ci=cg-ab
G=l1
aR=l1<<(uint(aP)%32)+aL-2
H:if G<=0{goto I
}
H=int32(*_i16(a,uint32(aR)))
if b!=0{goto J
}
cj=32
K:ft= *_i32(a,uint32(l0+H<<2))
ck=cj*ft
if H!=0{goto L
}
cl=0
M:cm= *_i32(a,uint32(ce+8+cl))
if H!=0{goto N
}
cn=ab
O:if cm+cn<<5<=ck{aS=G
goto f
}
if H!=0{goto P
}
co=ci
Q:if co<<5-cm<ck{G=G-1
aR=aR-2
goto H
}
aS=G
f:cp= -1
I=0
aT=aL
c=cp
g=cp
R:if I!=aS{goto S
}
if g<0{p=g
goto a
}
if c!=g{p=g
goto a
}
cy=1
h=int32(*_i16(a,uint32(aL+c<<(uint(cy)%32))))
cz=l3+h<<2
fy= *_i32(a,uint32(cz))
switch fy+cy{case 0,2:goto T
default:p=c
}
a:fC=p+1
*_u16(a,uint32(l5))=uint16(fC)
goto G
I:aS=0
goto f
J:fs=int32(*_u8(a,uint32(H+b)))
cj=fs
goto K
L:cl=4
goto M
N:cn=aa
goto O
P:co=ch
goto Q
S:J=int32(*_i16(a,uint32(aT)))
aU=J<<2
cq= *_i32(a,uint32(l0+aU))
o=cq>>31
cr=cq^o-o
if b!=0{goto U
}
aV=32
V:if J!=0{goto W
}
cs=ab
X:if cr*(aV&255)<cs<<5{aY=c
aZ=g
goto g
}
ct= -32768
ac=base.B2i32(J!=0)<<1
fv=int32(*_i16(a,uint32(fm+ac)))
cu=(aQ+fv)>>(uint(n)%32)+cr
if cu<=ct{goto Y
}
aW=cu
Z:if 32767<=aW{goto aa
}
cv=aW
ab:fd=base.I64_extend_i32_s(cv)*(base.I64_extend_i32_u(aV)&255)
g4=int64(*_i16(a,uint32(fn+ac)))
g5=int64(*_i16(a,uint32(fo+ac)))
aX=base.I32_wrap_i64((fd*g4>>16+fd)*g5>>(uint(base.I64_extend_i32_u(21-n))%64))
*_i32(a,uint32(l3+aU))=o^aX-o
if F!=0{goto ac
}
cw=32
ad:fx=int32(*_i16(a,uint32(aK+ac)))
*_i32(a,uint32(l4+aU))=(cw*fx+16)>>5*aX>>(uint(n)%32)^o-o
if aX==0{aY=c
aZ=g
goto g
}
if c== -1{goto ae
}
cx=c
af:aY=cx
aZ=I
g:I=I+1
aT=aT+2
c=aY
g=aZ
goto R
U:fu=int32(*_u8(a,uint32(J+b)))
aV=fu
goto V
W:cs=aa
goto X
Y:aW=ct
goto Z
aa:cv=32767
goto ab
ac:fw=int32(*_u8(a,uint32(J+F)))
cw=fw
goto ad
ae:cx=I
goto af
T:if b!=0{goto ag
}
cA=32
ah:fA= *_i32(a,uint32(l0+h<<2))
cB=cA*fA
fB=int32(*_i16(a,uint32(aK+base.B2i32(h!=0)<<1)))
cC=(fB*525- -64)>>7
if h!=0{goto ai
}
cD=ab
aj:if cC+cD<<5<=cB{p=c
goto a
}
if h!=0{goto ak
}
cE=ci
al:if cB<=cE<<5-cC{p=c
goto a
}
cF=0
*_i32(a,uint32(cz))=cF
*_i32(a,uint32(l4+h<<2))=cF
p= -1
goto a
ag:fz=int32(*_u8(a,uint32(h+b)))
cA=fz
goto ah
ai:cD=aa
goto aj
ak:cE=ch
goto al
z:dv= *_i32(a,uint32(l2)+64)
f7= *_i32(a,uint32(l2)+56)
f8= *_i32(a,uint32(l2)+52)
f9= *_i32(a,uint32(l2)+60)
br= *_i32(a,uint32(l2)+68)
bs= *_i32(a,uint32(l6))
bt=0
Q=2
ga=m.G0
dw=ga-16
gb=int32(*_i16(a,uint32(dv)+2))
gc=int32(*_i16(a,uint32(dv)))
bu=l1<<(uint(Q)%32)
dx=base.B2i32(bu==bt)
if dx==bt{goto am
}
an:if dx==0{goto ao
}
ap:ap=bt
bv=dw+8
aq:if ap==4{goto ar
}
gk=int32(*_i16(a,uint32(ap+br)))
*_i32(a,uint32(bv))=(gk*325- -64)>>7
ap=ap+2
bv=bv+4
goto aq
y:c5= *_i32(a,uint32(l2)+64)
fT= *_i32(a,uint32(l2)+56)
fU= *_i32(a,uint32(l2)+52)
fV= *_i32(a,uint32(l2)+60)
bd= *_i32(a,uint32(l2)+68)
be= *_i32(a,uint32(l6))
bf=0
ai=1
fW=m.G0
c6=fW-16
fX=int32(*_i16(a,uint32(c5)+2))
fY=int32(*_i16(a,uint32(c5)))
bg=l1<<2
c7=base.B2i32(bg==bf)
if c7==bf{goto as
}
at:if c7==0{goto au
}
av:aj=bf
bh=c6+8
aw:if aj==4{goto ax
}
f6=int32(*_i16(a,uint32(aj+bd)))
*_i32(a,uint32(bh))=(f6*325- -64)>>7
aj=aj+2
bh=bh+4
goto aw
x:cG= *_i32(a,uint32(l2)+64)
fF= *_i32(a,uint32(l2)+56)
fG= *_i32(a,uint32(l2)+52)
fH= *_i32(a,uint32(l2)+60)
a0= *_i32(a,uint32(l2)+68)
a1= *_i32(a,uint32(l6))
i=0
fI=m.G0
cH=fI-16
fJ=int32(*_i16(a,uint32(cG)+2))
fK=int32(*_i16(a,uint32(cG)))
a2=l1<<2
cI=base.B2i32(a2==i)
if cI==i{goto ay
}
az:if cI==0{goto aA
}
aB:ad=i
a3=cH+8
aC:if ad==4{goto aD
}
fS=int32(*_i16(a,uint32(ad+a0)))
*_i32(a,uint32(a3))=(fS*325- -64)>>7
ad=ad+2
a3=a3+4
goto aC
aE:return
ay:base.MemoryFill(m,l3,int32(0),a2)
goto az
aA:base.MemoryFill(m,l4,int32(0),a2)
goto aB
aD:K=0
ae=(K+fJ)>>(uint(i)%32)
cJ=K-ae
af=(fK+K)>>(uint(i)%32)
cK=K-af
L=l1
a4=l1<<1+a1-2
aF:if L<=0{goto aG
}
ag=int32(*_i16(a,uint32(a4)))
fL= *_i32(a,uint32(l0+ag<<2))
cL=32*fL
if ag!=0{goto aH
}
cM=0
aI:cN= *_i32(a,uint32(cH+8+cM))
if ag!=0{goto aJ
}
cO=af
aK:if cN+cO<<5<=cL{a5=L
goto h
}
if ag!=0{goto aL
}
cP=cK
aM:if cP<<5-cN<cL{L=L-1
a4=a4-2
goto aF
}
a5=L
h:cQ= -1
N=0
a6=a1
d=cQ
j=cQ
aN:if N!=a5{goto aO
}
if j<0{s=j
goto b
}
if d!=j{s=j
goto b
}
cY=1
r=int32(*_i16(a,uint32(a1+d<<(uint(cY)%32))))
cZ=l3+r<<2
fO= *_i32(a,uint32(cZ))
switch fO+cY{case 0,2:goto aP
default:s=d
}
b:fR=s+1
*_u16(a,uint32(l5))=uint16(fR)
goto aE
aG:a5=0
goto h
aH:cM=4
goto aI
aJ:cO=ae
goto aK
aL:cP=cJ
goto aM
aO:a7=int32(*_i16(a,uint32(a6)))
a8=a7<<2
cR= *_i32(a,uint32(l0+a8))
q=cR>>31
cS=cR^q-q
if a7!=0{goto aQ
}
cT=af
aR:if cS*32<cT<<5{bb=d
bc=j
goto i
}
cU= -32768
ah=base.B2i32(a7!=0)<<1
fM=int32(*_i16(a,uint32(fF+ah)))
cV=(K+fM)>>(uint(i)%32)+cS
if cV<=cU{goto aS
}
a9=cV
aT:if 32767<=a9{goto aU
}
cW=a9
aV:fe=base.I64_extend_i32_s(cW)*(base.I64_extend_i32_u(int32(32))&255)
g6=int64(*_i16(a,uint32(fG+ah)))
g7=int64(*_i16(a,uint32(fH+ah)))
ba=base.I32_wrap_i64((fe*g6>>16+fe)*g7>>(uint(base.I64_extend_i32_u(int32(21)))%64))
*_i32(a,uint32(l3+a8))=q^ba-q
fN=int32(*_i16(a,uint32(a0+ah)))
*_i32(a,uint32(l4+a8))=(32*fN+16)>>5*ba>>(uint(i)%32)^q-q
if ba==0{bb=d
bc=j
goto i
}
if d== -1{goto aW
}
cX=d
aX:bb=cX
bc=N
i:N=N+1
a6=a6+2
d=bb
j=bc
goto aN
aQ:cT=ae
goto aR
aS:a9=cU
goto aT
aU:cW=32767
goto aV
aW:cX=N
goto aX
aP:fP= *_i32(a,uint32(l0+r<<2))
c0=32*fP
fQ=int32(*_i16(a,uint32(a0+base.B2i32(r!=0)<<1)))
c1=(fQ*525- -64)>>7
if r!=0{goto aY
}
c2=af
aZ:if c1+c2<<5<=c0{s=d
goto b
}
if r!=0{goto a0
}
c3=cK
a1:if c0<=c3<<5-c1{s=d
goto b
}
c4=0
*_i32(a,uint32(cZ))=c4
*_i32(a,uint32(l4+r<<2))=c4
s= -1
goto b
aY:c2=ae
goto aZ
a0:c3=cJ
goto a1
a2:return
as:base.MemoryFill(m,l3,int32(0),bg)
goto at
au:base.MemoryFill(m,l4,int32(0),bg)
goto av
ax:ak=1
c8=0
al=(ak+fX)>>(uint(ai)%32)
c9=c8-al
am=(fY+ak)>>(uint(ai)%32)
da=c8-am
O=l1
bi=l1<<(uint(ak)%32)+be-2
a3:if O<=0{goto a4
}
an=int32(*_i16(a,uint32(bi)))
fZ= *_i32(a,uint32(l0+an<<2))
db=32*fZ
if an!=0{goto a5
}
dc=0
a6:dd= *_i32(a,uint32(c6+8+dc))
if an!=0{goto a7
}
de=am
a8:if dd+de<<5<=db{bj=O
goto j
}
if an!=0{goto a9
}
df=da
ba:if df<<5-dd<db{O=O-1
bi=bi-2
goto a3
}
bj=O
j:dg= -1
P=0
bk=be
e=dg
k=dg
bb:if P!=bj{goto bc
}
if k<0{v=k
goto c
}
if e!=k{v=k
goto c
}
do=1
u=int32(*_i16(a,uint32(be+e<<(uint(do)%32))))
dp=l3+u<<2
f2= *_i32(a,uint32(dp))
switch f2+do{case 0,2:goto bd
default:v=e
}
c:f5=v+1
*_u16(a,uint32(l5))=uint16(f5)
goto a2
a4:bj=0
goto j
a5:dc=4
goto a6
a7:de=al
goto a8
a9:df=c9
goto ba
bc:bl=int32(*_i16(a,uint32(bk)))
bm=bl<<2
dh= *_i32(a,uint32(l0+bm))
t=dh>>31
di=dh^t-t
if bl!=0{goto be
}
dj=am
bf:if di*32<dj<<5{bp=e
bq=k
goto k
}
dk= -32768
ao=base.B2i32(bl!=0)<<1
f0=int32(*_i16(a,uint32(fT+ao)))
dl=(ak+f0)>>(uint(ai)%32)+di
if dl<=dk{goto bg
}
bn=dl
bh:if 32767<=bn{goto bi
}
dm=bn
bj:ff=base.I64_extend_i32_s(dm)*(base.I64_extend_i32_u(int32(32))&255)
g8=int64(*_i16(a,uint32(fU+ao)))
g9=int64(*_i16(a,uint32(fV+ao)))
bo=base.I32_wrap_i64((ff*g8>>16+ff)*g9>>(uint(base.I64_extend_i32_u(int32(20)))%64))
*_i32(a,uint32(l3+bm))=t^bo-t
f1=int32(*_i16(a,uint32(bd+ao)))
*_i32(a,uint32(l4+bm))=(32*f1+16)>>5*bo>>(uint(ai)%32)^t-t
if bo==0{bp=e
bq=k
goto k
}
if e== -1{goto bk
}
dn=e
bl:bp=dn
bq=P
k:P=P+1
bk=bk+2
e=bp
k=bq
goto bb
be:dj=al
goto bf
bg:bn=dk
goto bh
bi:dm=32767
goto bj
bk:dn=P
goto bl
bd:f3= *_i32(a,uint32(l0+u<<2))
dq=32*f3
f4=int32(*_i16(a,uint32(bd+base.B2i32(u!=0)<<1)))
dr=(f4*525- -64)>>7
if u!=0{goto bm
}
ds=am
bn:if dr+ds<<5<=dq{v=e
goto c
}
if u!=0{goto bo
}
dt=da
bp:if dq<=dt<<5-dr{v=e
goto c
}
du=0
*_i32(a,uint32(dp))=du
*_i32(a,uint32(l4+u<<2))=du
v= -1
goto c
bm:ds=al
goto bn
bo:dt=c9
goto bp
bq:return
am:base.MemoryFill(m,l3,int32(0),bu)
goto an
ao:base.MemoryFill(m,l4,int32(0),bu)
goto ap
ar:aq=2
dy=0
ar=(aq+gb)>>(uint(Q)%32)
dz=dy-ar
as=(gc+aq)>>(uint(Q)%32)
dA=dy-as
R=l1
bw=l1<<1+bs-aq
br:if R<=0{goto bs
}
at=int32(*_i16(a,uint32(bw)))
gd= *_i32(a,uint32(l0+at<<2))
dB=32*gd
if at!=0{goto bt
}
dC=0
bu:dD= *_i32(a,uint32(dw+8+dC))
if at!=0{goto bv
}
dE=as
bw:if dD+dE<<5<=dB{bx=R
goto l
}
if at!=0{goto bx
}
dF=dA
by:if dF<<5-dD<dB{R=R-1
bw=bw-2
goto br
}
bx=R
l:dG= -1
S=0
by=bs
f=dG
l=dG
bz:if S!=bx{goto bA
}
if l<0{y=l
goto d
}
if f!=l{y=l
goto d
}
dO=1
x=int32(*_i16(a,uint32(bs+f<<(uint(dO)%32))))
dP=l3+x<<2
gg= *_i32(a,uint32(dP))
switch gg+dO{case 0,2:goto bB
default:y=f
}
d:gj=y+1
*_u16(a,uint32(l5))=uint16(gj)
goto bq
bs:bx=0
goto l
bt:dC=4
goto bu
bv:dE=ar
goto bw
bx:dF=dz
goto by
bA:bz=int32(*_i16(a,uint32(by)))
bA=bz<<2
dH= *_i32(a,uint32(l0+bA))
w=dH>>31
dI=dH^w-w
if bz!=0{goto bC
}
dJ=as
bD:if dI*32<dJ<<5{bD=f
bE=l
goto m
}
dK= -32768
au=base.B2i32(bz!=0)<<1
ge=int32(*_i16(a,uint32(f7+au)))
dL=(aq+ge)>>(uint(Q)%32)+dI
if dL<=dK{goto bE
}
bB=dL
bF:if 32767<=bB{goto bG
}
dM=bB
bH:fg=base.I64_extend_i32_s(dM)*(base.I64_extend_i32_u(int32(32))&255)
ha=int64(*_i16(a,uint32(f8+au)))
hb=int64(*_i16(a,uint32(f9+au)))
bC=base.I32_wrap_i64((fg*ha>>16+fg)*hb>>(uint(base.I64_extend_i32_u(int32(19)))%64))
*_i32(a,uint32(l3+bA))=w^bC-w
gf=int32(*_i16(a,uint32(br+au)))
*_i32(a,uint32(l4+bA))=(32*gf+16)>>5*bC>>(uint(Q)%32)^w-w
if bC==0{bD=f
bE=l
goto m
}
if f== -1{goto bI
}
dN=f
bJ:bD=dN
bE=S
m:S=S+1
by=by+2
f=bD
l=bE
goto bz
bC:dJ=ar
goto bD
bE:bB=dK
goto bF
bG:dM=32767
goto bH
bI:dN=S
goto bJ
bB:gh= *_i32(a,uint32(l0+x<<2))
dQ=32*gh
gi=int32(*_i16(a,uint32(br+base.B2i32(x!=0)<<1)))
dR=(gi*525- -64)>>7
if x!=0{goto bK
}
dS=as
bL:if dR+dS<<5<=dQ{y=f
goto d
}
if x!=0{goto bM
}
dT=dA
bN:if dQ<=dT<<5-dR{y=f
goto d
}
dU=0
*_i32(a,uint32(dP))=dU
*_i32(a,uint32(l4+x<<2))=dU
y= -1
goto d
bK:dS=ar
goto bL
bM:dT=dz
goto bN
s:dV= *_i32(a,uint32(l2)+64)
gl= *_i32(a,uint32(l2)+56)
gm= *_i32(a,uint32(l2)+52)
gn= *_i32(a,uint32(l2)+60)
gp= *_i32(a,uint32(l2)+68)
dW= *_i32(a,uint32(l6))
z= *_i32(a,uint32(l7))
dX=0
gq=int32(*_i16(a,uint32(dV)))
gr=int32(*_i16(a,uint32(dV)+2))
bF=l1<<2
dY=base.B2i32(bF==dX)
if dY==dX{goto bO
}
bP:if dY==0{goto bQ
}
bR:bG=1
bH=bG<<(uint(z)%32)>>(uint(bG)%32)
dZ=(bH+gr)>>(uint(z)%32)
d0=(gq+bH)>>(uint(z)%32)
T=l1
bI=l1<<(uint(bG)%32)+dW-2
bS:if T<=0{goto n
}
bJ=int32(*_i16(a,uint32(bI)))
if b!=0{goto bT
}
d1=32
bU:gt= *_i32(a,uint32(l0+bJ<<2))
d2=d1*gt
if bJ!=0{goto bV
}
d3=d0
bW:d4=d3<<5
if d4<=d2{goto n
}
if 0-d4<d2{T=T-1
bI=bI-2
goto bS
}
n:d5=0
if d5<T{goto bX
}
d6=d5
bY:av=0
bK=dW
aw= -1
bZ:if av!=d6{goto b0
}
gy=aw+1
*_u16(a,uint32(l5))=uint16(gy)
return
bO:base.MemoryFill(m,l3,int32(0),bF)
goto bP
bQ:base.MemoryFill(m,l4,int32(0),bF)
goto bR
bT:gs=int32(*_u8(a,uint32(bJ+b)))
d1=gs
goto bU
bV:d3=dZ
goto bW
bX:d6=T
goto bY
b0:U=int32(*_i16(a,uint32(bK)))
bL=U<<2
d7= *_i32(a,uint32(l0+bL))
A=d7>>31
d8=d7^A-A
if b!=0{goto b1
}
bM=32
b2:if U!=0{goto b3
}
d9=d0
b4:if d9<<5<=d8*(bM&255){goto b5
}
ef=aw
b6:av=av+1
bK=bK+2
aw=ef
goto bZ
b1:gu=int32(*_u8(a,uint32(b+U)))
bM=gu
goto b2
b3:d9=dZ
goto b4
b5:ea= -32768
ax=base.B2i32(U!=0)<<1
gv=int32(*_i16(a,uint32(gl+ax)))
eb=(bH+gv)>>(uint(z)%32)+d8
if eb<=ea{goto b7
}
bN=eb
b8:if 32767<=bN{goto b9
}
ec=bN
ca:fh=base.I64_extend_i32_s(ec)*(base.I64_extend_i32_u(bM)&255)
hc=int64(*_i16(a,uint32(gm+ax)))
hd=int64(*_i16(a,uint32(gn+ax)))
bO=base.I32_wrap_i64((fh*hc>>16+fh)*hd>>(uint(base.I64_extend_i32_u(21-z))%64))
*_i32(a,uint32(l3+bL))=A^bO-A
if F!=0{goto cb
}
ed=32
cc:gx=int32(*_i16(a,uint32(gp+ax)))
*_i32(a,uint32(l4+bL))=(ed*gx+16)>>5*bO>>(uint(z)%32)^A-A
if bO!=0{goto cd
}
ee=aw
ce:ef=ee
goto b6
b7:bN=ea
goto b8
b9:ec=32767
goto ca
cb:gw=int32(*_u8(a,uint32(F+U)))
ed=gw
goto cc
cd:ee=av
goto ce
v:eT= *_i32(a,uint32(l2)+64)
gU= *_i32(a,uint32(l2)+56)
gV= *_i32(a,uint32(l2)+52)
gW= *_i32(a,uint32(l2)+60)
gX= *_i32(a,uint32(l2)+68)
eU= *_i32(a,uint32(l6))
eV=0
X=2
gY=int32(*_i16(a,uint32(eT)))
gZ=int32(*_i16(a,uint32(eT)+2))
b4=l1<<(uint(X)%32)
eW=base.B2i32(b4==eV)
if eW==eV{goto cf
}
cg:if eW==0{goto ch
}
ci:aG=2
eX=(aG+gZ)>>(uint(X)%32)
eY=(gY+aG)>>(uint(X)%32)
Y=l1
b5=l1<<1+eU-aG
cj:if Y<=0{goto o
}
eZ=int32(*_i16(a,uint32(b5)))
g0= *_i32(a,uint32(l0+eZ<<2))
e0=32*g0
if eZ!=0{goto ck
}
e1=eY
cl:e2=e1<<5
if e2<=e0{goto o
}
if 0-e2<e0{Y=Y-1
b5=b5-2
goto cj
}
o:e3=0
if e3<Y{goto cm
}
e4=e3
cn:aH=0
b6=eU
aI= -1
co:if aH!=e4{goto cp
}
g3=aI+1
*_u16(a,uint32(l5))=uint16(g3)
goto e
u:ez= *_i32(a,uint32(l2)+64)
gK= *_i32(a,uint32(l2)+56)
gL= *_i32(a,uint32(l2)+52)
gM= *_i32(a,uint32(l2)+60)
gN= *_i32(a,uint32(l2)+68)
eA= *_i32(a,uint32(l6))
eB=0
aB=1
gO=int32(*_i16(a,uint32(ez)))
gP=int32(*_i16(a,uint32(ez)+2))
bX=l1<<2
eC=base.B2i32(bX==eB)
if eC==eB{goto cq
}
cr:if eC==0{goto cs
}
ct:aC=1
eD=(aC+gP)>>(uint(aB)%32)
eE=(gO+aC)>>(uint(aB)%32)
W=l1
bY=l1<<(uint(aC)%32)+eA-2
cu:if W<=0{goto p
}
eF=int32(*_i16(a,uint32(bY)))
gQ= *_i32(a,uint32(l0+eF<<2))
eG=32*gQ
if eF!=0{goto cv
}
eH=eE
cw:eI=eH<<5
if eI<=eG{goto p
}
if 0-eI<eG{W=W-1
bY=bY-2
goto cu
}
p:eJ=0
if eJ<W{goto cx
}
eK=eJ
cy:aD=0
bZ=eA
aE= -1
cz:if aD!=eK{goto cA
}
gT=aE+1
*_u16(a,uint32(l5))=uint16(gT)
return
t:eg= *_i32(a,uint32(l2)+64)
gA= *_i32(a,uint32(l2)+56)
gB= *_i32(a,uint32(l2)+52)
gC= *_i32(a,uint32(l2)+60)
gD= *_i32(a,uint32(l2)+68)
eh= *_i32(a,uint32(l6))
B=0
gE=int32(*_i16(a,uint32(eg)))
gF=int32(*_i16(a,uint32(eg)+2))
bP=l1<<2
ei=base.B2i32(bP==B)
if ei==B{goto cB
}
cC:if ei==0{goto cD
}
cE:bQ=0
ej=(bQ+gF)>>(uint(B)%32)
ek=(gE+bQ)>>(uint(B)%32)
V=l1
bR=l1<<1+eh-2
cF:if V<=0{goto q
}
el=int32(*_i16(a,uint32(bR)))
gG= *_i32(a,uint32(l0+el<<2))
em=32*gG
if el!=0{goto cG
}
en=ek
cH:eo=en<<5
if eo<=em{goto q
}
if 0-eo<em{V=V-1
bR=bR-2
goto cF
}
q:ep=0
if ep<V{goto cI
}
eq=ep
cJ:ay=0
bS=eh
az= -1
cK:if ay!=eq{goto cL
}
gJ=az+1
*_u16(a,uint32(l5))=uint16(gJ)
return
cB:base.MemoryFill(m,l3,int32(0),bP)
goto cC
cD:base.MemoryFill(m,l4,int32(0),bP)
goto cE
cG:en=ej
goto cH
cI:eq=V
goto cJ
cL:bT=int32(*_i16(a,uint32(bS)))
bU=bT<<2
er= *_i32(a,uint32(l0+bU))
C=er>>31
es=er^C-C
if bT!=0{goto cM
}
et=ek
cN:if et<<5<=es*32{goto cO
}
ey=az
cP:ay=ay+1
bS=bS+2
az=ey
goto cK
cM:et=ej
goto cN
cO:eu= -32768
aA=base.B2i32(bT!=0)<<1
gH=int32(*_i16(a,uint32(gA+aA)))
ev=(bQ+gH)>>(uint(B)%32)+es
if ev<=eu{goto cQ
}
bV=ev
cR:if 32767<=bV{goto cS
}
ew=bV
cT:fi=base.I64_extend_i32_s(ew)*(base.I64_extend_i32_u(int32(32))&255)
he=int64(*_i16(a,uint32(gB+aA)))
hf=int64(*_i16(a,uint32(gC+aA)))
bW=base.I32_wrap_i64((fi*he>>16+fi)*hf>>(uint(base.I64_extend_i32_u(int32(21)))%64))
*_i32(a,uint32(l3+bU))=C^bW-C
gI=int32(*_i16(a,uint32(gD+aA)))
*_i32(a,uint32(l4+bU))=(32*gI+16)>>5*bW>>(uint(B)%32)^C-C
if bW!=0{goto cU
}
ex=az
cV:ey=ex
goto cP
cQ:bV=eu
goto cR
cS:ew=32767
goto cT
cU:ex=ay
goto cV
cq:base.MemoryFill(m,l3,int32(0),bX)
goto cr
cs:base.MemoryFill(m,l4,int32(0),bX)
goto ct
cv:eH=eD
goto cw
cx:eK=W
goto cy
cA:b0=int32(*_i16(a,uint32(bZ)))
b1=b0<<2
eL= *_i32(a,uint32(l0+b1))
D=eL>>31
eM=eL^D-D
if b0!=0{goto cW
}
eN=eE
cX:if eN<<5<=eM*32{goto cY
}
eS=aE
cZ:aD=aD+1
bZ=bZ+2
aE=eS
goto cz
cW:eN=eD
goto cX
cY:eO= -32768
aF=base.B2i32(b0!=0)<<1
gR=int32(*_i16(a,uint32(gK+aF)))
eP=(aC+gR)>>(uint(aB)%32)+eM
if eP<=eO{goto c0
}
b2=eP
c1:if 32767<=b2{goto c2
}
eQ=b2
c3:fj=base.I64_extend_i32_s(eQ)*(base.I64_extend_i32_u(int32(32))&255)
hg=int64(*_i16(a,uint32(gL+aF)))
hh=int64(*_i16(a,uint32(gM+aF)))
b3=base.I32_wrap_i64((fj*hg>>16+fj)*hh>>(uint(base.I64_extend_i32_u(int32(20)))%64))
*_i32(a,uint32(l3+b1))=D^b3-D
gS=int32(*_i16(a,uint32(gN+aF)))
*_i32(a,uint32(l4+b1))=(32*gS+16)>>5*b3>>(uint(aB)%32)^D-D
if b3!=0{goto c4
}
eR=aE
c5:eS=eR
goto cZ
c0:b2=eO
goto c1
c2:eQ=32767
goto c3
c4:eR=aD
goto c5
cf:base.MemoryFill(m,l3,int32(0),b4)
goto cg
ch:base.MemoryFill(m,l4,int32(0),b4)
goto ci
ck:e1=eX
goto cl
cm:e4=Y
goto cn
cp:b7=int32(*_i16(a,uint32(b6)))
b8=b7<<2
e5= *_i32(a,uint32(l0+b8))
E=e5>>31
e6=e5^E-E
if b7!=0{goto c6
}
e7=eY
c7:if e7<<5<=e6*32{goto c8
}
fc=aI
c9:aH=aH+1
b6=b6+2
aI=fc
goto co
c6:e7=eX
goto c7
c8:e8= -32768
aJ=base.B2i32(b7!=0)<<1
g1=int32(*_i16(a,uint32(gU+aJ)))
e9=(aG+g1)>>(uint(X)%32)+e6
if e9<=e8{goto da
}
b9=e9
db:if 32767<=b9{goto dc
}
fa=b9
dd:fk=base.I64_extend_i32_s(fa)*(base.I64_extend_i32_u(int32(32))&255)
hi=int64(*_i16(a,uint32(gV+aJ)))
hj=int64(*_i16(a,uint32(gW+aJ)))
ca=base.I32_wrap_i64((fk*hi>>16+fk)*hj>>(uint(base.I64_extend_i32_u(int32(19)))%64))
*_i32(a,uint32(l3+b8))=E^ca-E
g2=int32(*_i16(a,uint32(gX+aJ)))
*_i32(a,uint32(l4+b8))=(32*g2+16)>>5*ca>>(uint(X)%32)^E-E
if ca!=0{goto de
}
fb=aI
df:fc=fb
goto c9
da:b9=e8
goto db
dc:fa=32767
goto dd
de:fb=aH
goto df
}
func Fn27459(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var ca,b,E,cb,e1,cc,e2,e3,e4,aH,aI,n,aJ,e5,cd,e6 int32
var e7,aK,ce,X,aL,aM,cf,aN,Y,cg,Z,ch,F,aO,G,e8 int32
var ci,e9,cj,ck,cl,cm,cn,aP,co,H,aQ,c,g,I,aR,cp int32
var o,cq,fa,aS,cr,aa,fb,aT,fc,cs,fd,ct,aU,aV,cu,h int32
var cv,fe,ff,cw,fg,cx,fh,cy,cz,cA,cB,p,fi,fj,fk,cC int32
var fl,fm,fn,aW,aX,i,fo,cD,fp,fq,aY,cE,ab,aZ,J,ac int32
var cF,ad,cG,K,a0,ae,fr,cH,cI,cJ,cK,cL,a1,cM,L,a2 int32
var d,j,a3,a4,cN,q,cO,cP,af,fs,a5,ft,cQ,a6,a7,cR int32
var r,cS,fu,fv,cT,fw,cU,cV,cW,cX,s,fx,fy,cY,fz,fA int32
var fB,a8,a9,ba,ag,fC,cZ,fD,fE,bb,c0,ah,bc,ai,c1,aj int32
var c2,ak,c3,N,bd,al,fF,c4,c5,c6,c7,c8,be,c9,O,bf int32
var e,k,bg,bh,da,t,db,dc,am,fG,bi,fH,dd,bj,bk,de int32
var u,df,fI,fJ,dg,fK,dh,di,dj,dk,v,fL,fM,dl,fN,fO int32
var fP,bl,bm,bn,P,fQ,dm,fR,fS,bo,dn,an,bp,ao,do,ap int32
var dp,aq,dq,Q,bq,ar,fT,dr,ds,dt,du,dv,br,dw,R,bs int32
var f,l,bt,bu,dx,w,dy,dz,as,fU,bv,fV,dA,bw,bx,dB int32
var x,dC,fW,fX,dD,fY,dE,dF,dG,dH,y,fZ,f0,dI,f1,f2 int32
var f3,f4,dJ,S,by,f5,at,f6,f7,bz,dK,dL,dM,dN,dO,au int32
var bA,z,dP,dQ,bB,bC,bD,dR,av,bE,bF,dS,T,f8,dT,aw int32
var f9,bG,ga,dU,gb,bH,gc,dV,gd,dW,dX,dY,dZ,d0,ge,d1 int32
var gf,gg,gh,gi,d2,A,gj,ax,gk,gl,bI,d3,d4,d5,bJ,ay int32
var bK,B,d6,d7,bL,bM,bN,d8,d9,bO,bP,ea,U,az,gm,bQ int32
var gn,eb,gp,ec,gq,ed,ee,ef,eg,eh,ei,gr,gs,gt,gu,ej int32
var bR,bS,gv,aA,gw,gx,bT,ek,el,em,en,aB,bU,C,eo,ep int32
var bV,bW,bX,eq,er,bY,bZ,es,V,aC,gy,b0,gz,et,gA,eu int32
var gB,ev,ew,ex,ey,ez,eA,gC,gD,gE,gF,eB,b1,aD,gG,aE int32
var gH,gI,b2,eC,eD,eE,eF,aF,b3,D,eG,eH,b4,b5,b6,eI int32
var eJ,b7,b8,eK,W,aG,gJ,b9,gK,eL,gL,eM,gM,eN,eO,eP int32
var eQ,eR int32
var eS,gN,gO,eT,gP,gQ,eU,gR,gS,eV,gT,gU,gV,eW,eX,gW int64
var gX,eY,gY,gZ,eZ,g0,g1,e0,g2,g3 int64
ca=0
b= *_i32(a,uint32(l7)+8)
E= *_i32(a,uint32(l7)+12)
cb=base.B2i32(b!=ca)&base.B2i32(E!=ca)
e1= *_i32(a,uint32(l7)+16)
if e1!=0{goto n
}
if cb!=0{goto o
}
ge= *_i32(a,uint32(l7))
switch ge{case 0:goto p
case 1:goto q
case 2:goto r
default:}
e:return
n:if cb!=0{goto s
}
fk= *_i32(a,uint32(l7))
switch fk{case 0:goto t
case 1:goto u
case 2:goto v
default:goto e
}
s:cc= *_i32(a,uint32(l2)+64)
e2= *_i32(a,uint32(l2)+56)
e3= *_i32(a,uint32(l2)+52)
e4= *_i32(a,uint32(l2)+60)
aH= *_i32(a,uint32(l2)+68)
aI= *_i32(a,uint32(l6))
n= *_i32(a,uint32(l7))
aJ=0
e5=m.G0
cd=e5-16
e6=int32(*_i16(a,uint32(cc)+2))
e7=int32(*_i16(a,uint32(cc)))
aK=l1<<2
ce=base.B2i32(aK==aJ)
if ce==aJ{goto w
}
x:if ce==0{goto y
}
z:X=aJ
aL=cd+8
A:if X==4{goto B
}
fj=int32(*_i16(a,uint32(X+aH)))
*_i32(a,uint32(aL))=(fj*325- -64)>>7
X=X+2
aL=aL+4
goto A
C:return
w:base.MemoryFill(m,l3,int32(0),aK)
goto x
y:base.MemoryFill(m,l4,int32(0),aK)
goto z
B:aM=1
cf=0
aN=aM<<(uint(n)%32)>>(uint(aM)%32)
Y=(aN+e6)>>(uint(n)%32)
cg=cf-Y
Z=(e7+aN)>>(uint(n)%32)
ch=cf-Z
F=l1
aO=l1<<(uint(aM)%32)+aI-2
D:if F<=0{goto E
}
G=int32(*_i16(a,uint32(aO)))
if b!=0{goto F
}
ci=32
G:e9= *_i32(a,uint32(l0+G<<2))
cj=ci*e9
if G!=0{goto H
}
ck=0
I:cl= *_i32(a,uint32(cd+8+ck))
if G!=0{goto J
}
cm=Z
K:if cl+cm<<5<=cj{aP=F
goto f
}
if G!=0{goto L
}
cn=ch
M:if cn<<5-cl<cj{F=F-1
aO=aO-2
goto D
}
aP=F
f:co= -1
H=0
aQ=aI
c=co
g=co
N:if H!=aP{goto O
}
if g<0{p=g
goto a
}
if c!=g{p=g
goto a
}
cu=1
h=int32(*_i16(a,uint32(aI+c<<(uint(cu)%32))))
cv=l3+h<<2
fe= *_i32(a,uint32(cv))
switch fe+cu{case 0,2:goto P
default:p=c
}
a:fi=p+1
*_u16(a,uint32(l5))=uint16(fi)
goto C
E:aP=0
goto f
F:e8=int32(*_u8(a,uint32(G+b)))
ci=e8
goto G
H:ck=4
goto I
J:cm=Y
goto K
L:cn=cg
goto M
O:I=int32(*_i16(a,uint32(aQ)))
aR=I<<2
cp= *_i32(a,uint32(l0+aR))
o=cp>>31
cq=o^cp-o
if b!=0{goto Q
}
aS=32
R:if I!=0{goto S
}
cr=Z
T:if cq*(aS&255)<cr<<5{aU=c
aV=g
goto g
}
aa=base.B2i32(I!=0)<<1
fb=int32(*_i16(a,uint32(e2+aa)))
eS=base.I64_extend_i32_s(cq+(aN+fb)>>(uint(n)%32))*(base.I64_extend_i32_u(aS)&255)
gN=int64(*_i16(a,uint32(e3+aa)))
gO=int64(*_i16(a,uint32(e4+aa)))
aT=base.I32_wrap_i64((eS*gN>>16+eS)*gO>>(uint(base.I64_extend_i32_u(21-n))%64))
*_i32(a,uint32(l3+aR))=o^aT-o
if E!=0{goto U
}
cs=32
V:fd=int32(*_i16(a,uint32(aH+aa)))
*_i32(a,uint32(l4+aR))=(cs*fd+16)>>5*aT>>(uint(n)%32)^o-o
if aT==0{aU=c
aV=g
goto g
}
if c== -1{goto W
}
ct=c
X:aU=ct
aV=H
g:H=H+1
aQ=aQ+2
c=aU
g=aV
goto N
Q:fa=int32(*_u8(a,uint32(I+b)))
aS=fa
goto R
S:cr=Y
goto T
U:fc=int32(*_u8(a,uint32(I+E)))
cs=fc
goto V
W:ct=H
goto X
P:if b!=0{goto Y
}
cw=32
Z:fg= *_i32(a,uint32(l0+h<<2))
cx=cw*fg
fh=int32(*_i16(a,uint32(aH+base.B2i32(h!=0)<<1)))
cy=(fh*525- -64)>>7
if h!=0{goto aa
}
cz=Z
ab:if cy+cz<<5<=cx{p=c
goto a
}
if h!=0{goto ac
}
cA=ch
ad:if cx<=cA<<5-cy{p=c
goto a
}
cB=0
*_i32(a,uint32(cv))=cB
*_i32(a,uint32(l4+h<<2))=cB
p= -1
goto a
Y:ff=int32(*_u8(a,uint32(h+b)))
cw=ff
goto Z
aa:cz=Y
goto ab
ac:cA=cg
goto ad
v:dl= *_i32(a,uint32(l2)+64)
fN= *_i32(a,uint32(l2)+56)
fO= *_i32(a,uint32(l2)+52)
fP= *_i32(a,uint32(l2)+60)
bl= *_i32(a,uint32(l2)+68)
bm= *_i32(a,uint32(l6))
bn=0
P=2
fQ=m.G0
dm=fQ-16
fR=int32(*_i16(a,uint32(dl)+2))
fS=int32(*_i16(a,uint32(dl)))
bo=l1<<(uint(P)%32)
dn=base.B2i32(bo==bn)
if dn==bn{goto ae
}
af:if dn==0{goto ag
}
ah:an=bn
bp=dm+8
ai:if an==4{goto aj
}
f0=int32(*_i16(a,uint32(an+bl)))
*_i32(a,uint32(bp))=(f0*325- -64)>>7
an=an+2
bp=bp+4
goto ai
u:cY= *_i32(a,uint32(l2)+64)
fz= *_i32(a,uint32(l2)+56)
fA= *_i32(a,uint32(l2)+52)
fB= *_i32(a,uint32(l2)+60)
a8= *_i32(a,uint32(l2)+68)
a9= *_i32(a,uint32(l6))
ba=0
ag=1
fC=m.G0
cZ=fC-16
fD=int32(*_i16(a,uint32(cY)+2))
fE=int32(*_i16(a,uint32(cY)))
bb=l1<<2
c0=base.B2i32(bb==ba)
if c0==ba{goto ak
}
al:if c0==0{goto am
}
an:ah=ba
bc=cZ+8
ao:if ah==4{goto ap
}
fM=int32(*_i16(a,uint32(ah+a8)))
*_i32(a,uint32(bc))=(fM*325- -64)>>7
ah=ah+2
bc=bc+4
goto ao
t:cC= *_i32(a,uint32(l2)+64)
fl= *_i32(a,uint32(l2)+56)
fm= *_i32(a,uint32(l2)+52)
fn= *_i32(a,uint32(l2)+60)
aW= *_i32(a,uint32(l2)+68)
aX= *_i32(a,uint32(l6))
i=0
fo=m.G0
cD=fo-16
fp=int32(*_i16(a,uint32(cC)+2))
fq=int32(*_i16(a,uint32(cC)))
aY=l1<<2
cE=base.B2i32(aY==i)
if cE==i{goto aq
}
ar:if cE==0{goto as
}
at:ab=i
aZ=cD+8
au:if ab==4{goto av
}
fy=int32(*_i16(a,uint32(ab+aW)))
*_i32(a,uint32(aZ))=(fy*325- -64)>>7
ab=ab+2
aZ=aZ+4
goto au
aw:return
aq:base.MemoryFill(m,l3,int32(0),aY)
goto ar
as:base.MemoryFill(m,l4,int32(0),aY)
goto at
av:J=0
ac=(J+fp)>>(uint(i)%32)
cF=J-ac
ad=(fq+J)>>(uint(i)%32)
cG=J-ad
K=l1
a0=l1<<1+aX-2
ax:if K<=0{goto ay
}
ae=int32(*_i16(a,uint32(a0)))
fr= *_i32(a,uint32(l0+ae<<2))
cH=32*fr
if ae!=0{goto az
}
cI=0
aA:cJ= *_i32(a,uint32(cD+8+cI))
if ae!=0{goto aB
}
cK=ad
aC:if cJ+cK<<5<=cH{a1=K
goto h
}
if ae!=0{goto aD
}
cL=cG
aE:if cL<<5-cJ<cH{K=K-1
a0=a0-2
goto ax
}
a1=K
h:cM= -1
L=0
a2=aX
d=cM
j=cM
aF:if L!=a1{goto aG
}
if j<0{s=j
goto b
}
if d!=j{s=j
goto b
}
cR=1
r=int32(*_i16(a,uint32(aX+d<<(uint(cR)%32))))
cS=l3+r<<2
fu= *_i32(a,uint32(cS))
switch fu+cR{case 0,2:goto aH
default:s=d
}
b:fx=s+1
*_u16(a,uint32(l5))=uint16(fx)
goto aw
ay:a1=0
goto h
az:cI=4
goto aA
aB:cK=ac
goto aC
aD:cL=cF
goto aE
aG:a3=int32(*_i16(a,uint32(a2)))
a4=a3<<2
cN= *_i32(a,uint32(l0+a4))
q=cN>>31
cO=q^cN-q
if a3!=0{goto aI
}
cP=ad
aJ:if cO*32<cP<<5{a6=d
a7=j
goto i
}
af=base.B2i32(a3!=0)<<1
fs=int32(*_i16(a,uint32(fl+af)))
eT=base.I64_extend_i32_s(cO+(J+fs)>>(uint(i)%32))*(base.I64_extend_i32_u(int32(32))&255)
gP=int64(*_i16(a,uint32(fm+af)))
gQ=int64(*_i16(a,uint32(fn+af)))
a5=base.I32_wrap_i64((eT*gP>>16+eT)*gQ>>(uint(base.I64_extend_i32_u(int32(21)))%64))
*_i32(a,uint32(l3+a4))=q^a5-q
ft=int32(*_i16(a,uint32(aW+af)))
*_i32(a,uint32(l4+a4))=(32*ft+16)>>5*a5>>(uint(i)%32)^q-q
if a5==0{a6=d
a7=j
goto i
}
if d== -1{goto aK
}
cQ=d
aL:a6=cQ
a7=L
i:L=L+1
a2=a2+2
d=a6
j=a7
goto aF
aI:cP=ac
goto aJ
aK:cQ=L
goto aL
aH:fv= *_i32(a,uint32(l0+r<<2))
cT=32*fv
fw=int32(*_i16(a,uint32(aW+base.B2i32(r!=0)<<1)))
cU=(fw*525- -64)>>7
if r!=0{goto aM
}
cV=ad
aN:if cU+cV<<5<=cT{s=d
goto b
}
if r!=0{goto aO
}
cW=cG
aP:if cT<=cW<<5-cU{s=d
goto b
}
cX=0
*_i32(a,uint32(cS))=cX
*_i32(a,uint32(l4+r<<2))=cX
s= -1
goto b
aM:cV=ac
goto aN
aO:cW=cF
goto aP
aQ:return
ak:base.MemoryFill(m,l3,int32(0),bb)
goto al
am:base.MemoryFill(m,l4,int32(0),bb)
goto an
ap:ai=1
c1=0
aj=(ai+fD)>>(uint(ag)%32)
c2=c1-aj
ak=(fE+ai)>>(uint(ag)%32)
c3=c1-ak
N=l1
bd=l1<<(uint(ai)%32)+a9-2
aR:if N<=0{goto aS
}
al=int32(*_i16(a,uint32(bd)))
fF= *_i32(a,uint32(l0+al<<2))
c4=32*fF
if al!=0{goto aT
}
c5=0
aU:c6= *_i32(a,uint32(cZ+8+c5))
if al!=0{goto aV
}
c7=ak
aW:if c6+c7<<5<=c4{be=N
goto j
}
if al!=0{goto aX
}
c8=c3
aY:if c8<<5-c6<c4{N=N-1
bd=bd-2
goto aR
}
be=N
j:c9= -1
O=0
bf=a9
e=c9
k=c9
aZ:if O!=be{goto a0
}
if k<0{v=k
goto c
}
if e!=k{v=k
goto c
}
de=1
u=int32(*_i16(a,uint32(a9+e<<(uint(de)%32))))
df=l3+u<<2
fI= *_i32(a,uint32(df))
switch fI+de{case 0,2:goto a1
default:v=e
}
c:fL=v+1
*_u16(a,uint32(l5))=uint16(fL)
goto aQ
aS:be=0
goto j
aT:c5=4
goto aU
aV:c7=aj
goto aW
aX:c8=c2
goto aY
a0:bg=int32(*_i16(a,uint32(bf)))
bh=bg<<2
da= *_i32(a,uint32(l0+bh))
t=da>>31
db=t^da-t
if bg!=0{goto a2
}
dc=ak
a3:if db*32<dc<<5{bj=e
bk=k
goto k
}
am=base.B2i32(bg!=0)<<1
fG=int32(*_i16(a,uint32(fz+am)))
eU=base.I64_extend_i32_s(db+(ai+fG)>>(uint(ag)%32))*(base.I64_extend_i32_u(int32(32))&255)
gR=int64(*_i16(a,uint32(fA+am)))
gS=int64(*_i16(a,uint32(fB+am)))
bi=base.I32_wrap_i64((eU*gR>>16+eU)*gS>>(uint(base.I64_extend_i32_u(int32(20)))%64))
*_i32(a,uint32(l3+bh))=t^bi-t
fH=int32(*_i16(a,uint32(a8+am)))
*_i32(a,uint32(l4+bh))=(32*fH+16)>>5*bi>>(uint(ag)%32)^t-t
if bi==0{bj=e
bk=k
goto k
}
if e== -1{goto a4
}
dd=e
a5:bj=dd
bk=O
k:O=O+1
bf=bf+2
e=bj
k=bk
goto aZ
a2:dc=aj
goto a3
a4:dd=O
goto a5
a1:fJ= *_i32(a,uint32(l0+u<<2))
dg=32*fJ
fK=int32(*_i16(a,uint32(a8+base.B2i32(u!=0)<<1)))
dh=(fK*525- -64)>>7
if u!=0{goto a6
}
di=ak
a7:if dh+di<<5<=dg{v=e
goto c
}
if u!=0{goto a8
}
dj=c3
a9:if dg<=dj<<5-dh{v=e
goto c
}
dk=0
*_i32(a,uint32(df))=dk
*_i32(a,uint32(l4+u<<2))=dk
v= -1
goto c
a6:di=aj
goto a7
a8:dj=c2
goto a9
ba:return
ae:base.MemoryFill(m,l3,int32(0),bo)
goto af
ag:base.MemoryFill(m,l4,int32(0),bo)
goto ah
aj:ao=2
do=0
ap=(ao+fR)>>(uint(P)%32)
dp=do-ap
aq=(fS+ao)>>(uint(P)%32)
dq=do-aq
Q=l1
bq=l1<<1+bm-ao
bb:if Q<=0{goto bc
}
ar=int32(*_i16(a,uint32(bq)))
fT= *_i32(a,uint32(l0+ar<<2))
dr=32*fT
if ar!=0{goto bd
}
ds=0
be:dt= *_i32(a,uint32(dm+8+ds))
if ar!=0{goto bf
}
du=aq
bg:if dt+du<<5<=dr{br=Q
goto l
}
if ar!=0{goto bh
}
dv=dq
bi:if dv<<5-dt<dr{Q=Q-1
bq=bq-2
goto bb
}
br=Q
l:dw= -1
R=0
bs=bm
f=dw
l=dw
bj:if R!=br{goto bk
}
if l<0{y=l
goto d
}
if f!=l{y=l
goto d
}
dB=1
x=int32(*_i16(a,uint32(bm+f<<(uint(dB)%32))))
dC=l3+x<<2
fW= *_i32(a,uint32(dC))
switch fW+dB{case 0,2:goto bl
default:y=f
}
d:fZ=y+1
*_u16(a,uint32(l5))=uint16(fZ)
goto ba
bc:br=0
goto l
bd:ds=4
goto be
bf:du=ap
goto bg
bh:dv=dp
goto bi
bk:bt=int32(*_i16(a,uint32(bs)))
bu=bt<<2
dx= *_i32(a,uint32(l0+bu))
w=dx>>31
dy=w^dx-w
if bt!=0{goto bm
}
dz=aq
bn:if dy*32<dz<<5{bw=f
bx=l
goto m
}
as=base.B2i32(bt!=0)<<1
fU=int32(*_i16(a,uint32(fN+as)))
eV=base.I64_extend_i32_s(dy+(ao+fU)>>(uint(P)%32))*(base.I64_extend_i32_u(int32(32))&255)
gT=int64(*_i16(a,uint32(fO+as)))
gU=int64(*_i16(a,uint32(fP+as)))
bv=base.I32_wrap_i64((eV*gT>>16+eV)*gU>>(uint(base.I64_extend_i32_u(int32(19)))%64))
*_i32(a,uint32(l3+bu))=w^bv-w
fV=int32(*_i16(a,uint32(bl+as)))
*_i32(a,uint32(l4+bu))=(32*fV+16)>>5*bv>>(uint(P)%32)^w-w
if bv==0{bw=f
bx=l
goto m
}
if f== -1{goto bo
}
dA=f
bp:bw=dA
bx=R
m:R=R+1
bs=bs+2
f=bw
l=bx
goto bj
bm:dz=ap
goto bn
bo:dA=R
goto bp
bl:fX= *_i32(a,uint32(l0+x<<2))
dD=32*fX
fY=int32(*_i16(a,uint32(bl+base.B2i32(x!=0)<<1)))
dE=(fY*525- -64)>>7
if x!=0{goto bq
}
dF=aq
br:if dE+dF<<5<=dD{y=f
goto d
}
if x!=0{goto bs
}
dG=dq
bt:if dD<=dG<<5-dE{y=f
goto d
}
dH=0
*_i32(a,uint32(dC))=dH
*_i32(a,uint32(l4+x<<2))=dH
y= -1
goto d
bq:dF=ap
goto br
bs:dG=dp
goto bt
o:dI= *_i32(a,uint32(l2)+64)
f1= *_i32(a,uint32(l2)+56)
f2= *_i32(a,uint32(l2)+52)
f3= *_i32(a,uint32(l2)+60)
f4= *_i32(a,uint32(l2)+68)
dJ= *_i32(a,uint32(l6))
S= *_i32(a,uint32(l7))
by=0
f5=m.G0
at=f5-16384
m.G0=at
f6=int32(*_u16(a,uint32(dI)+2))
f7=int32(*_u16(a,uint32(dI)))
bz=l1<<2
dK=base.B2i32(bz==by)
if dK==by{goto bu
}
bv:if dK==0{goto bw
}
bx:dL=0
if dL<l1{goto by
}
dM=dL
bz:dN=1
dO=dN<<(uint(S)%32)>>(uint(dN)%32)
au=0
bA=dJ
z=by
bA:if au==dM{goto bB
}
bH=int32(*_i16(a,uint32(bA)))
if b!=0{goto bC
}
dV=32
bD:gd= *_i32(a,uint32(l0+bH<<2))
dW=dV*gd
if bH!=0{goto bE
}
dX=f7
bF:dY=(dO+base.I32_extend16_s(dX))>>(uint(S)%32)<<5
dZ=0
if base.B2i32(dW<dY)&base.B2i32(dZ-dY<dW)==dZ{goto bG
}
d0=z
bH:au=au+1
bA=bA+2
z=d0
goto bA
bI:return
bu:base.MemoryFill(m,l3,int32(0),bz)
goto bv
bw:base.MemoryFill(m,l4,int32(0),bz)
goto bx
by:dM=l1
goto bz
bB:dP=0
if dP<z{goto bJ
}
dQ=dP
bK:bB=at
bC= -1
bD=dQ
bL:if bD!=0{goto bM
}
gb=bC+1
*_u16(a,uint32(l5))=uint16(gb)
m.G0=at+16384
goto bI
bJ:dQ=z
goto bK
bM:dR= *_i32(a,uint32(bB))
av=int32(*_i16(a,uint32(dJ+dR<<1)))
bE=av<<2
bF= *_i32(a,uint32(l0+bE))
if b!=0{goto bN
}
eW=32
bO:dS=31
T=bF>>(uint(dS)%32)
if E!=0{goto bP
}
dT=32
bQ:aw=base.B2i32(av!=0)<<1
f9=int32(*_i16(a,uint32(f1+aw)))
eX=eW*base.I64_extend_i32_s(T^bF+int32(uint32(bF)>>(uint(dS)%32))+(dO+f9)>>(uint(S)%32))
gW=int64(*_i16(a,uint32(aw+f2)))
gX=int64(*_i16(a,uint32(aw+f3)))
bG=base.I32_wrap_i64((eX*gW>>16+eX)*gX>>(uint(base.I64_extend_i32_u(21-S))%64))
*_i32(a,uint32(l3+bE))=T^bG-T
ga=int32(*_i16(a,uint32(aw+f4)))
*_i32(a,uint32(l4+bE))=(dT*ga+16)>>5*bG>>(uint(S)%32)^T-T
if bG!=0{goto bR
}
dU=bC
bS:bB=bB+4
bC=dU
bD=bD-1
goto bL
bN:gV=int64(*_u8(a,uint32(b+av)))
eW=gV
goto bO
bP:f8=int32(*_u8(a,uint32(E+av)))
dT=f8
goto bQ
bR:dU=dR
goto bS
bC:gc=int32(*_u8(a,uint32(bH+b)))
dV=gc
goto bD
bE:dX=f6
goto bF
bG: *_i32(a,uint32(at+z<<2))=au
d0=z+1
goto bH
r:eA= *_i32(a,uint32(l2)+64)
gC= *_i32(a,uint32(l2)+56)
gD= *_i32(a,uint32(l2)+52)
gE= *_i32(a,uint32(l2)+60)
gF= *_i32(a,uint32(l2)+68)
eB= *_i32(a,uint32(l6))
b1=0
aD=2
gG=m.G0
aE=gG-16384
m.G0=aE
gH=int32(*_u16(a,uint32(eA)+2))
gI=int32(*_u16(a,uint32(eA)))
b2=l1<<(uint(aD)%32)
eC=base.B2i32(b2==b1)
if eC==b1{goto bT
}
bU:if eC==0{goto bV
}
bW:eD=0
if eD<l1{goto bX
}
eE=eD
bY:eF=2
aF=0
b3=eB
D=b1
bZ:if aF==eE{goto b0
}
eM=int32(*_i16(a,uint32(b3)))
gM= *_i32(a,uint32(l0+eM<<2))
eN=32*gM
if eM!=0{goto b1
}
eO=gI
b2:eP=(eF+base.I32_extend16_s(eO))>>(uint(aD)%32)<<5
eQ=0
if base.B2i32(eN<eP)&base.B2i32(eQ-eP<eN)==eQ{goto b3
}
eR=D
b4:aF=aF+1
b3=b3+2
D=eR
goto bZ
q:ei= *_i32(a,uint32(l2)+64)
gr= *_i32(a,uint32(l2)+56)
gs= *_i32(a,uint32(l2)+52)
gt= *_i32(a,uint32(l2)+60)
gu= *_i32(a,uint32(l2)+68)
ej= *_i32(a,uint32(l6))
bR=0
bS=1
gv=m.G0
aA=gv-16384
m.G0=aA
gw=int32(*_u16(a,uint32(ei)+2))
gx=int32(*_u16(a,uint32(ei)))
bT=l1<<2
ek=base.B2i32(bT==bR)
if ek==bR{goto b5
}
b6:if ek==0{goto b7
}
b8:el=0
if el<l1{goto b9
}
em=el
ca:en=1
aB=0
bU=ej
C=bR
cb:if aB==em{goto cc
}
eu=int32(*_i16(a,uint32(bU)))
gB= *_i32(a,uint32(l0+eu<<2))
ev=32*gB
if eu!=0{goto cd
}
ew=gx
ce:ex=(en+base.I32_extend16_s(ew))>>(uint(bS)%32)<<5
ey=0
if base.B2i32(ev<ex)&base.B2i32(ey-ex<ev)==ey{goto cf
}
ez=C
cg:aB=aB+1
bU=bU+2
C=ez
goto cb
p:d1= *_i32(a,uint32(l2)+64)
gf= *_i32(a,uint32(l2)+56)
gg= *_i32(a,uint32(l2)+52)
gh= *_i32(a,uint32(l2)+60)
gi= *_i32(a,uint32(l2)+68)
d2= *_i32(a,uint32(l6))
A=0
gj=m.G0
ax=gj-16384
m.G0=ax
gk=int32(*_u16(a,uint32(d1)+2))
gl=int32(*_u16(a,uint32(d1)))
bI=l1<<2
d3=base.B2i32(bI==A)
if d3==A{goto ch
}
ci:if d3==0{goto cj
}
ck:d4=0
if d4<l1{goto cl
}
d5=d4
cm:bJ=0
ay=bJ
bK=d2
B=A
cn:if ay==d5{goto co
}
ec=int32(*_i16(a,uint32(bK)))
gq= *_i32(a,uint32(l0+ec<<2))
ed=32*gq
if ec!=0{goto cp
}
ee=gl
cq:ef=(bJ+base.I32_extend16_s(ee))>>(uint(A)%32)<<5
eg=0
if base.B2i32(ed<ef)&base.B2i32(eg-ef<ed)==eg{goto cr
}
eh=B
cs:ay=ay+1
bK=bK+2
B=eh
goto cn
ct:return
ch:base.MemoryFill(m,l3,int32(0),bI)
goto ci
cj:base.MemoryFill(m,l4,int32(0),bI)
goto ck
cl:d5=l1
goto cm
co:d6=0
if d6<B{goto cu
}
d7=d6
cv:bL=ax
bM= -1
bN=d7
cw:if bN!=0{goto cx
}
gp=bM+1
*_u16(a,uint32(l5))=uint16(gp)
m.G0=ax+16384
goto ct
cu:d7=B
goto cv
cx:d8= *_i32(a,uint32(bL))
d9=int32(*_i16(a,uint32(d2+d8<<1)))
bO=d9<<2
bP= *_i32(a,uint32(l0+bO))
ea=31
U=bP>>(uint(ea)%32)
az=base.B2i32(d9!=0)<<1
gm=int32(*_i16(a,uint32(gf+az)))
eY=32*base.I64_extend_i32_s(U^bP+int32(uint32(bP)>>(uint(ea)%32))+(bJ+gm)>>(uint(A)%32))
gY=int64(*_i16(a,uint32(az+gg)))
gZ=int64(*_i16(a,uint32(az+gh)))
bQ=base.I32_wrap_i64((eY*gY>>16+eY)*gZ>>(uint(base.I64_extend_i32_u(int32(21)))%64))
*_i32(a,uint32(l3+bO))=U^bQ-U
gn=int32(*_i16(a,uint32(az+gi)))
*_i32(a,uint32(l4+bO))=(32*gn+16)>>5*bQ>>(uint(A)%32)^U-U
if bQ!=0{goto cy
}
eb=bM
cz:bL=bL+4
bM=eb
bN=bN-1
goto cw
cy:eb=d8
goto cz
cp:ee=gk
goto cq
cr: *_i32(a,uint32(ax+B<<2))=ay
eh=B+1
goto cs
cA:return
b5:base.MemoryFill(m,l3,int32(0),bT)
goto b6
b7:base.MemoryFill(m,l4,int32(0),bT)
goto b8
b9:em=l1
goto ca
cc:eo=0
if eo<C{goto cB
}
ep=eo
cC:bV=aA
bW= -1
bX=ep
cD:if bX!=0{goto cE
}
gA=bW+1
*_u16(a,uint32(l5))=uint16(gA)
m.G0=aA+16384
goto cA
cB:ep=C
goto cC
cE:eq= *_i32(a,uint32(bV))
er=int32(*_i16(a,uint32(ej+eq<<1)))
bY=er<<2
bZ= *_i32(a,uint32(l0+bY))
es=31
V=bZ>>(uint(es)%32)
aC=base.B2i32(er!=0)<<1
gy=int32(*_i16(a,uint32(gr+aC)))
eZ=32*base.I64_extend_i32_s(V^bZ+int32(uint32(bZ)>>(uint(es)%32))+(en+gy)>>(uint(bS)%32))
g0=int64(*_i16(a,uint32(aC+gs)))
g1=int64(*_i16(a,uint32(aC+gt)))
b0=base.I32_wrap_i64((eZ*g0>>16+eZ)*g1>>(uint(base.I64_extend_i32_u(int32(20)))%64))
*_i32(a,uint32(l3+bY))=V^b0-V
gz=int32(*_i16(a,uint32(aC+gu)))
*_i32(a,uint32(l4+bY))=(32*gz+16)>>5*b0>>(uint(bS)%32)^V-V
if b0!=0{goto cF
}
et=bW
cG:bV=bV+4
bW=et
bX=bX-1
goto cD
cF:et=eq
goto cG
cd:ew=gw
goto ce
cf: *_i32(a,uint32(aA+C<<2))=aB
ez=C+1
goto cg
bT:base.MemoryFill(m,l3,int32(0),b2)
goto bU
bV:base.MemoryFill(m,l4,int32(0),b2)
goto bW
bX:eE=l1
goto bY
b0:eG=0
if eG<D{goto cH
}
eH=eG
cI:b4=aE
b5= -1
b6=eH
cJ:if b6!=0{goto cK
}
gL=b5+1
*_u16(a,uint32(l5))=uint16(gL)
m.G0=aE+16384
goto e
cH:eH=D
goto cI
cK:eI= *_i32(a,uint32(b4))
eJ=int32(*_i16(a,uint32(eB+eI<<1)))
b7=eJ<<2
b8= *_i32(a,uint32(l0+b7))
eK=31
W=b8>>(uint(eK)%32)
aG=base.B2i32(eJ!=0)<<1
gJ=int32(*_i16(a,uint32(gC+aG)))
e0=32*base.I64_extend_i32_s(W^b8+int32(uint32(b8)>>(uint(eK)%32))+(eF+gJ)>>(uint(aD)%32))
g2=int64(*_i16(a,uint32(aG+gD)))
g3=int64(*_i16(a,uint32(aG+gE)))
b9=base.I32_wrap_i64((e0*g2>>16+e0)*g3>>(uint(base.I64_extend_i32_u(int32(19)))%64))
*_i32(a,uint32(l3+b7))=W^b9-W
gK=int32(*_i16(a,uint32(aG+gF)))
*_i32(a,uint32(l4+b7))=(32*gK+16)>>5*b9>>(uint(aD)%32)^W-W
if b9!=0{goto cL
}
eL=b5
cM:b4=b4+4
b5=eL
b6=b6-1
goto cJ
cL:eL=eI
goto cM
b1:eO=gH
goto b2
b3: *_i32(a,uint32(aE+D<<2))=aF
eR=D+1
goto b4
}
func Fn29465(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{a:=m.M
var c,V,D,d,h,n,E,F,G,H,e,o,p,q,r,I int32
var W,X,J,Y,Z,K,i,s,j,t,u,aa,ab,L,v,w int32
var x,y,k,z,l,A,B,ac,N,O,P int32
var f,ad,ae,Q,R,af,ag,ah,S,T,C,b,g,U int64
_=ac
c=0
V=m.G0
D=32768
d=V-D
m.G0=d
base.MemoryFill(m,d,c,D)
h= *_i32(a,uint32(l5<<2)+uint32(_consts[127]))
if c<h{n=h
}else{n=c
}
E=0
if E<l4{F=l4
}else{F=E
}
G=0
if G<l2{H=l2
}else{H=G
}
e=c
o=c
for{if e!=F{p=H
q=l1
f=int64(-9223372036854775807-1)
r=l0
for{if p!=0{I=e<<9
W= *_i32(a,uint32(l3)+4)
X= *_i32(a,uint32(q))
J=3
ad= *_i64(a,uint32(I+W+X<<(uint(J)%32)))
Y= *_i32(a,uint32(l3))
Z= *_i32(a,uint32(r))
ae= *_i64(a,uint32(Y+I+Z<<(uint(J)%32)))
Q=ad+ae
if uint64(Q)<uint64(f){R=Q
}else{R=f
}
K=4
p=p-1
q=q+K
f=R
r=r+K
continue
}
break
break
}
i=0
s=d
for{if base.B2i32(i==n)==0{j=s
t=h
u=o
for{if t!=0{af= *_i64(a,uint32(j))
aa= *_i32(a,uint32(l3)+4)
ag= *_i64(a,uint32(aa+u))
ab= *_i32(a,uint32(l3))
ah= *_i64(a,uint32(ab+e<<9+i<<3))
S=ag+ah
if uint64(S)<uint64(f){T=S
}else{T=f
}
*_i64(a,uint32(j))=af+T
L=8
j=j+L
t=t-1
u=u+L
continue
}
break
break
}
i=i+1
s=s+512
continue
}
break
break
}
e=e+1
o=o+512
continue
}
break
break
}
v=0
w=v
C=int64(-9223372036854775807-1)
x=d
y=v
k=v
for{if base.B2i32(k==n)==0{z=w
l=0
A=x
b=C
B=y
for{if base.B2i32(l==h)==0{g= *_i64(a,uint32(A))
ac=base.B2i32(uint64(g)<uint64(b))
if uint64(g)<uint64(b){N=l
}else{N=B
}
if uint64(g)<uint64(b){O=k
}else{O=z
}
if uint64(g)<uint64(b){U=g
}else{U=b
}
z=O
l=l+1
A=A+8
b=U
B=N
continue
}
break
break
}
w=z
C=b
x=x+512
y=B
k=k+1
continue
}
break
break
}
P=l2<<2
*_i32(a,uint32(l0+P))=w
*_i32(a,uint32(l1+P))=y
m.G0=d+32768
return C
}
func Fn29482(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var ag,z,g,c,A,ah,b,e,B,h,d,f,o,p,C,D int32
var ai,E,F,aj,ak,G,al,H,i,am,an,ao,I,ap,aq,J int32
var ar,K,L,as,at,N,au,O,j,av,aw,ax,P,ay,az,Q int32
var aA,R,aB,S,aC,T,U,aD,aE,q,aF,aG,V,W,aH,aI int32
var X,aJ,aK,aL,Y,aM,r,aN,aO,aP,s,aQ,t,Z,aa,aR int32
var k,l,u,v,ab,ac float64
var n,aS,aT,aU,aV,w,aW,x,y,aX,ad,ae,af,aY,aZ,a0 int64
var a1,a2 int64
ag= *_i32(a,uint32(l2)+16)
if ag!=0{goto d
}
z=7
e:g=l2+240
c=l2+208
A= *_i32(a,uint32(l2)+12)
ah= *_i32(a,uint32(l2)+28)
b=ah+l1<<6
e=b+32
B=0
h=l2+56
d=B
f=B
o=A+43240
k=float64(0)
n=0
p=h
f:if d==3{goto g
}
if d==0{goto h
}
w= *_i64(a,uint32(p))
aW= *_i64(a,uint32(h))
if aW<w{aa=f
ac=k
af=n
goto i
}
if d!=2{goto j
}
Q=4
aA= *_i32(a,uint32(e))
R=aA<<(uint(Q)%32)
aB= *_i32(a,uint32(R)+uint32(_consts[130]))
if 0<aB{goto k
}
q=Q
l:aF= *_i32(a,uint32(R)+uint32(_consts[131]))
if 0<aF{goto m
}
X=q
n:x=w
y=base.I64_extend_i32_s(X)
b:aJ= *_i32(a,uint32(l2)+8)
aK= *_i32(a,uint32(aJ)+uint32(_consts[128]))
aL= *_i32(a,uint32(aK)+72)
Y=1
aM= *_i32(a,uint32(A)+uint32(_consts[129]))
aX=int64(*_i32(a,uint32(o)))
ad=aX+y<<9
l=base.F64_add(base.F64_mul(base.F64_convert_i64_s(x>>(uint(base.I64_extend_i32_u(aL<<(uint(Y)%32)-16))%64)),float64(128)),base.F64_mul(base.F64_mul(base.F64_convert_i32_s(aM),base.F64_convert_i64_s(ad>>4)),float64(0.001953125)))
switch d-Y{case 0:goto o
case 1:goto p
default:v=l
}
q:t=base.B2i32(d==0)|base.F64_lt(v,k)
if t!=0{goto r
}
ab=k
s:if t!=0{goto t
}
ae=n
u:if t!=0{goto v
}
Z=f
w:aa=Z
ac=ab
af=ae
i:d=d+1
f=aa
o=o+4
k=ac
n=af
p=p+8
goto f
d:z=5
goto e
c:return
x:aR= *_i32(a,uint32(e)+8)
*_i32(a,uint32(g)+8)=aR
a2= *_i64(a,uint32(e))
*_i64(a,uint32(g))=a2
goto c
y:aY= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+24)=aY
aZ= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+16)=aZ
a0= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+8)=a0
a1= *_i64(a,uint32(b))
*_i64(a,uint32(c))=a1
return
g: *_i32(a,uint32(b)+52)=f
aS= *_i64(a,uint32(h+f<<3))
aT= *_i64(a,uint32(l2)+144)
*_i64(a,uint32(l2)+144)=aT+n
aU= *_i64(a,uint32(l2)+112)
*_i64(a,uint32(l2)+112)=aS+aU
switch f-1{case 0:goto y
case 1:goto x
default:goto c
}
h:aV= *_i64(a,uint32(h))
x=aV
y=0
goto b
j:C=0
D=base.B2i32(z!=7)
if D==C{goto z
}
G=C
A:al=int32(*_u16(a,uint32(c)+2))
H=23
i=65535
am=int32(*_u16(a,uint32(b)+2))
an=Fn27488(m,32,2,(al+H)&i,(am+H)&i)
a=m.M
ao=int32(*_u16(a,uint32(c)+4))
I=17
ap=int32(*_u16(a,uint32(b)+4))
aq=Fn27488(m,64,3,(ao+I)&i,(ap+I)&i)
a=m.M
J=an+G+aq
if D==0{goto B
}
N=J
C:au=int32(*_u16(a,uint32(c)+18))
O=23
j=65535
av=int32(*_u16(a,uint32(b)+18))
aw=Fn27488(m,32,2,(au+O)&j,(av+O)&j)
a=m.M
ax=int32(*_u16(a,uint32(c)+20))
P=17
ay=int32(*_u16(a,uint32(b)+20))
az=Fn27488(m,64,3,(ax+P)&j,(ay+P)&j)
a=m.M
x=w
y=base.I64_extend_i32_s(aw+N+az)
goto b
z:ai=int32(*_u16(a,uint32(c)))
E=5
F=65535
aj=int32(*_u16(a,uint32(b)))
ak=Fn27488(m,16,1,(ai+E)&F,(aj+E)&F)
a=m.M
G=ak
goto A
B:ar=int32(*_u16(a,uint32(c)+16))
K=5
L=65535
as=int32(*_u16(a,uint32(b)+16))
at=Fn27488(m,16,1,(ar+K)&L,(as+K)&L)
a=m.M
N=at+J
goto C
k:S=4
aC=int32(*_u16(a,uint32(g)+4))
T=96
U=65535
aD=int32(*_u16(a,uint32(e)+4))
aE=Fn27488(m,128,S,(aC+T)&U,(aD+T)&U)
a=m.M
q=aE+S
goto l
m:aG=int32(*_u16(a,uint32(g)+8))
V=32
W=65535
aH=int32(*_u16(a,uint32(e)+8))
aI=Fn27488(m,128,4,(aG+V)&W,(aH+V)&W)
a=m.M
X=aI+q
goto n
a:aQ= *_i32(a,uint32(s)+32)
v=base.F64_mul(u,base.F64_add(base.F64_mul(base.F64_convert_i32_s(aQ),float64(0.005)),float64(1)))
goto q
o:aP= *_i32(a,uint32(l2)+32)
s=aP
u=l
goto a
p:r= *_i32(a,uint32(l2)+32)
aN= *_i32(a,uint32(e))
if 9<aN{s=r
u=l
goto a
}
aO= *_i32(a,uint32(r)+28)
s=r
u=base.F64_mul(l,base.F64_add(base.F64_mul(base.F64_convert_i32_s(aO),float64(0.01)),float64(1)))
goto a
r:ab=v
goto s
t:ae=ad
goto u
v:Z=d
goto w
}
func Fn29821(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,O,P,n,q,Q,r,c,h,i,s,t,d,o,u,b int32
var e,R,f,g,k,v,w,S,p,x,T,y,z,A,U,V int32
var W,B,X,Y,Z,C,D,E,j,F,G,aa,ab,ac,l,ad int32
var ae,af,H,I,J,K,L,ag int32
N=m.G0
O=m.G4
if N-O<65536{goto c
}
P=m.G0
m.G0=P-32
n= *_i32(a,uint32(l0)+108)
q=l1-n
if 0<q{goto d
}
e: *_i32(a,uint32(l0)+108)=l1
*_i32(a,uint32(l0)+116)=l1
ag=m.G0
m.G0=ag+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Q= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(l0)+100)
c=n
h=q
i=Q+r*n<<2
s=r
f:t=16
if uint32(t)<=uint32(h){goto g
}
d=h
h:o=d+c
u= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(u))
e= *_i32(a,uint32(u)+40)
R= *_i32(a,uint32(e)+136)
f=R+c*b
g= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+192)
if 0<k{goto i
}
if g==i{goto b
}
A=d*s<<2
if A==0{goto b
}
base.MemoryCopy(m,g,i,A)
b:U= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[U].(func(*base.Module,int32,int32,int32))(m,g,f,b*d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(e)+12)
if W!=0{goto j
}
k:K= *_i32(a,uint32(l0)+100)
L=h-d
if 0<L{c=o
h=L
i=i+K*d<<2
s=K
goto f
}
goto e
g:d=t
goto h
i:v=20
w=k*v
Fn29940(m,w+(l0+196)-v,c,o,i,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if k==1{goto b
}
p=w+(l0+156)
x=k
l:Fn29940(m,p,c,o,g,g)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
y=1
z=x-y
if uint32(y)<uint32(z){p=p-20
x=z
goto l
}
goto b
a:return
j:B= *_i32(a,uint32(e)+140)
if d&1==0{goto m
}
X= *_i32(a,uint32(e)+12)
Y= *_i32(a,uint32(X<<2)+uint32(_consts[133]))
m.T0[Y].(func(*base.Module,int32,int32,int32,int32))(m,B,f,f,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
C=b+f
D=f
E=c+1
n:if h!=1{goto o
}
J=f
p: *_i32(a,uint32(e)+140)=J
goto k
m:C=f
D=B
E=c
goto n
o:j=C
F=D
G=c+d-E
q:aa= *_i32(a,uint32(e)+12)
ab= *_i32(a,uint32(aa<<2)+uint32(_consts[133]))
m.T0[ab].(func(*base.Module,int32,int32,int32,int32))(m,F,j,j,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
l=j+b
ad= *_i32(a,uint32(e)+12)
ae= *_i32(a,uint32(ad<<2)+uint32(_consts[133]))
m.T0[ae].(func(*base.Module,int32,int32,int32,int32))(m,j,l,l,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
H=l+b
I=G-2
if I!=0{j=H
F=l
G=I
goto q
}
J=H-b
goto p
}
func Fn29871(m*base.Module){a:=m.M
var b,c,d int32
b= *(*int32)(unsafe.Add(a,_consts[134]))
c= *(*int32)(unsafe.Add(a,_consts[135]))
if b!=c{*(*int32)(unsafe.Add(a,_consts[136]))=18840
*(*int32)(unsafe.Add(a,_consts[137]))=18841
*(*int32)(unsafe.Add(a,_consts[138]))=18842
*(*int32)(unsafe.Add(a,_consts[139]))=18843
*(*int32)(unsafe.Add(a,_consts[140]))=18844
*(*int32)(unsafe.Add(a,_consts[141]))=18845
*(*int32)(unsafe.Add(a,_consts[142]))=18846
*(*int32)(unsafe.Add(a,_consts[143]))=18847
*(*int32)(unsafe.Add(a,_consts[144]))=18848
*(*int32)(unsafe.Add(a,_consts[145]))=18849
*(*int32)(unsafe.Add(a,_consts[146]))=18850
*(*int32)(unsafe.Add(a,_consts[147]))=18851
*(*int32)(unsafe.Add(a,_consts[148]))=18852
*(*int32)(unsafe.Add(a,_consts[149]))=18853
*(*int32)(unsafe.Add(a,_consts[150]))=18854
*(*int32)(unsafe.Add(a,_consts[151]))=18855
*(*int32)(unsafe.Add(a,_consts[152]))=18856
*(*int32)(unsafe.Add(a,_consts[153]))=18857
*(*int32)(unsafe.Add(a,_consts[154]))=18858
*(*int32)(unsafe.Add(a,_consts[155]))=18859
*(*int32)(unsafe.Add(a,_consts[156]))=18860
*(*int32)(unsafe.Add(a,_consts[157]))=18861
*(*int32)(unsafe.Add(a,_consts[158]))=18862
*(*int32)(unsafe.Add(a,_consts[159]))=18863
*(*int32)(unsafe.Add(a,_consts[160]))=18864
*(*int32)(unsafe.Add(a,_consts[161]))=18865
*(*int32)(unsafe.Add(a,_consts[162]))=18866
*(*int32)(unsafe.Add(a,_consts[163]))=18867
*(*int32)(unsafe.Add(a,_consts[164]))=18868
*(*int32)(unsafe.Add(a,_consts[165]))=18869
*(*int32)(unsafe.Add(a,_consts[166]))=18870
*(*int32)(unsafe.Add(a,_consts[167]))=18871
*(*int32)(unsafe.Add(a,_consts[168]))=18872
*(*int32)(unsafe.Add(a,_consts[169]))=18873
*(*int32)(unsafe.Add(a,_consts[170]))=18874
*(*int32)(unsafe.Add(a,_consts[171]))=18875
*(*int32)(unsafe.Add(a,_consts[172]))=18876
*(*int32)(unsafe.Add(a,_consts[173]))=18877
*(*int32)(unsafe.Add(a,_consts[174]))=18878
*(*int32)(unsafe.Add(a,_consts[175]))=18879
*(*int32)(unsafe.Add(a,_consts[176]))=18880
*(*int32)(unsafe.Add(a,_consts[177]))=18881
*(*int32)(unsafe.Add(a,_consts[178]))=18882
d= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[135]))=d
}else{}
return
}
func Fn30297(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,b,p,q,r,f,i,j,s,t,c,u,d,J,K,L int32
var N,O,P,Q,R,S,T,k,l,e,n,U,V,W,X,Y int32
var v,w,g,x,Z,y,z,aa,o,A,B,C,D,E,F,ab int32
var G,H,I int32
h=0
b= *_i32(a,uint32(l0)+364)
p= *_i32(a,uint32(l0)+200)
if p!=0{goto d
}
e:f= *_i32(a,uint32(b)+188)
if f<=0{goto a
}
if f!=1{goto f
}
l=h
g:e=2
n=b+192+l*12
U= *_i32(a,uint32(n))
V= *_i32(a,uint32(l1+U<<(uint(e)%32)))
W= *_i32(a,uint32(n)+4)
X= *_i32(a,uint32(V+l2<<(uint(e)%32)+W<<(uint(e)%32)))
Y= *_i32(a,uint32(n)+8)
*_i32(a,uint32(b+148+l<<(uint(e)%32)))=X+Y*l3<<(uint(e)%32)
a:if l4==0{goto b
}
v= *_i32(a,uint32(l0)+272)
if v<=0{goto b
}
w=0
h:g=b+312
x=0
i:Z= *_i32(a,uint32(g))
y=b+148+Z<<2
z= *_i32(a,uint32(y))
*_i32(a,uint32(y))=z+4
aa= *_i32(a,uint32(g-204))
o= *_i32(a,uint32(z))
if o&32768!=0{goto j
}
C=o&32767
if C!=0{D=C
goto c
}
E=0
k:F=aa+E<<2
ab= *_i32(a,uint32(F))
G=1
*_i32(a,uint32(F))=ab+G
H=x+G
if H<v{g=g+4
x=H
goto i
}
I=w+1
if I!=l4{w=I
goto h
}
b:return l4
d:q= *_i32(a,uint32(b)+28)
if q!=0{goto l
}
r=p
m: *_i32(a,uint32(b)+28)=r-1
goto e
l:r=q
goto m
f:i=h
j=0
s=h
n:t=b+j
c=2
u=l2<<(uint(c)%32)
d=i+b
J= *_i32(a,uint32(d+192))
K= *_i32(a,uint32(l1+J<<(uint(c)%32)))
L= *_i32(a,uint32(d+196))
N= *_i32(a,uint32(u+K+L<<(uint(c)%32)))
O= *_i32(a,uint32(d+200))
*_i32(a,uint32(t+148))=N+O*l3<<(uint(c)%32)
P= *_i32(a,uint32(d+204))
Q= *_i32(a,uint32(l1+P<<(uint(c)%32)))
R= *_i32(a,uint32(d+208))
S= *_i32(a,uint32(Q+u+R<<(uint(c)%32)))
T= *_i32(a,uint32(d+212))
*_i32(a,uint32(t+152))=S+T*l3<<(uint(c)%32)
k=s+c
if f&2147483646!=k{i=i+24
j=j+8
s=k
goto n
}
if f&1==0{goto a
}
l=k
goto g
c:E=32-base.I32_clz(D)
goto k
j:A=(0-o)&32767
if A!=0{goto o
}
B=32768
p:D=B
goto c
o:B=A
goto p
}
func Fn30894(m*base.Module,l0 int32)int32{a:=m.M
var L,N,an,ao,b,e,f,ap,aq,k,l,ar,n,o,p,as int32
var q,O,at,r,s,t,au,u,P,c,d,av,v,aw,w,Q int32
var ax,x,ay,y,R,S,z,T,U,az,A,B,C,V,W,D int32
var E,F,G int32
var aA,aB,aC,H,aD,X,I,J,K,aE,Y,aF,Z,aa,g,ab int64
var ac,aG,ad,h,ae,af,aH,aI,aJ,ag,ah,i,ai,aj,aK,ak int64
var j,al,am,aL int64
L=0
*_u16(a,uint32(l0)+92)=uint16(L)
N=151
an=int32(*_u16(a,uint32(l0)+12))
if an==L{G=N
goto a
}
ao=int32(*_u16(a,uint32(l0)+14))
if ao==0{G=N
goto a
}
b= *_i32(a,uint32(l0))
e=l0+48
f=l0+12
ap= *_i32(a,uint32(f)+24)
*_i32(a,uint32(e)+24)=ap
aA= *_i64(a,uint32(f)+16)
*_i64(a,uint32(e)+16)=aA
aB= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=aB
aC= *_i64(a,uint32(f))
*_i64(a,uint32(e))=aC
aq=int32(*_u8(a,uint32(b)+176))
if aq&8!=0{goto c
}
d:c=int32(*_u16(a,uint32(l0)+48))
d=int32(*_u16(a,uint32(l0)+50))
if uint32(d)<=uint32(c){goto e
}
*_u16(a,uint32(l0)+92)=uint16(d)
ax= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+88)=ax
x=0
ak=base.I64_extend_i32_s(d)
ay=base.B2i32(d<x)
if d<x{goto f
}
j=ak
g:if j==0{goto h
}
al=base.I64_extend_i32_s(c)
if c<0{goto i
}
am=al
j:aL=base.I64_div_u_s(am<<16+int64(uint64(j)>>1),j)
y=base.I32_wrap_i64(aL)
k:if base.B2i32(c<0)^ay!=0{goto l
}
R=y
m: *_i32(a,uint32(l0)+76)=R
S=65536
n: *_i32(a,uint32(l0)+80)=S
z=0
T= *_i32(a,uint32(b)+832)
if T==z{F=z
goto b
}
U=int32(*_u16(a,uint32(l0)+48))
az= *_i32(a,uint32(b)+840)
A=0
B=T
o:C=int32(uint32(A+B)>>1)
V= *_i32(a,uint32(az+C<<2))
W=int32(*_u8(a,uint32(V)))
if uint32(U)<uint32(W){goto p
}
if uint32(U)<=uint32(W){goto q
}
D=C+1
E=B
r:if uint32(D)<uint32(E){A=D
B=E
goto o
}
F=0
b: *_i32(a,uint32(l0)+220)= -1
*_i32(a,uint32(l0)+44)=e
*_i32(a,uint32(l0)+96)=F
G=z
a:return G
c:H=int64(*_i32(a,uint32(l0)+56))
aD=int64(*_i16(a,uint32(b)+70))
X=H*aD
I=63
J=32768
K=16
k=32
l= -64
*_i32(a,uint32(l0)+60)=(base.I32_wrap_i64(int64(uint64(X+X>>(uint(I)%64)+J)>>(uint(K)%64)))+k)&l
aE=int64(*_i16(a,uint32(b)+72))
Y=H*aE
*_i32(a,uint32(l0)+64)=(base.I32_wrap_i64(int64(uint64(Y+Y>>(uint(I)%64)+J)>>(uint(K)%64)))+k)&l
aF=int64(*_i16(a,uint32(b)+74))
Z=H*aF
*_i32(a,uint32(l0)+68)=(base.I32_wrap_i64(int64(uint64(Z+Z>>(uint(I)%64)+J)>>(uint(K)%64)))+k)&l
ar=int32(*_u16(a,uint32(l0)+48))
n=ar<<6
o=int32(*_u16(a,uint32(b)+68))
p=0
aa=base.I64_extend_i32_s(o)
as=base.B2i32(o<p)
if o<p{goto s
}
g=aa
t:if g==0{goto u
}
ab=base.I64_extend_i32_s(n)
if n<0{goto v
}
ac=ab
w:aG=base.I64_div_u_s(ac<<16+int64(uint64(g)>>1),g)
q=base.I32_wrap_i64(aG)
x:if base.B2i32(n<0)^as!=0{goto y
}
O=q
z: *_i32(a,uint32(l0)+52)=O
at=int32(*_u16(a,uint32(l0)+50))
r=at<<6
s=int32(*_u16(a,uint32(b)+68))
t=0
ad=base.I64_extend_i32_s(s)
au=base.B2i32(s<t)
if s<t{goto A
}
h=ad
B:if h==0{goto C
}
ae=base.I64_extend_i32_s(r)
if r<0{goto D
}
af=ae
E:aH=base.I64_div_u_s(af<<16+int64(uint64(h)>>1),h)
u=base.I32_wrap_i64(aH)
F:if base.B2i32(r<0)^au!=0{goto G
}
P=u
H: *_i32(a,uint32(l0)+56)=P
aI=int64(*_i32(a,uint32(l0)+52))
aJ=int64(*_i16(a,uint32(b)+76))
ag=aI*aJ
*_i32(a,uint32(l0)+72)=(base.I32_wrap_i64(int64(uint64(ag+ag>>63+32768)>>16))+32)& -64
goto d
s:g=0-aa
goto t
u:q=2147483647
goto x
v:ac=0-ab
goto w
y:O=p-q
goto z
A:h=0-ad
goto B
C:u=2147483647
goto F
D:af=0-ae
goto E
G:P=t-u
goto H
e: *_u16(a,uint32(l0)+92)=uint16(c)
*_i32(a,uint32(l0)+76)=65536
av= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+88)=av
v=0
ah=base.I64_extend_i32_s(c)
aw=base.B2i32(c<v)
if c<v{goto I
}
i=ah
J:if i==0{goto K
}
ai=base.I64_extend_i32_s(d)
if d<0{goto L
}
aj=ai
M:aK=base.I64_div_u_s(aj<<16+int64(uint64(i)>>1),i)
w=base.I32_wrap_i64(aK)
N:if base.B2i32(d<0)^aw!=0{goto O
}
Q=w
P:S=Q
goto n
I:i=0-ah
goto J
K:w=2147483647
goto N
L:aj=0-ai
goto M
O:Q=v-w
goto P
f:j=0-ak
goto g
h:y=2147483647
goto k
i:am=0-al
goto j
l:R=x-y
goto m
q:F=V+2
goto b
p:D=A
E=C
goto r
}
func Fn31210(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,D,E,F,k,l,G,H,h,c,n,I,o,p,J,K int32
var q,i,r,s,t,L,N,u,v,b,j,w,d,O,P,f int32
var Q,R,x,S,T,y,U,V,W,z,X,Y,e,Z,aa,A int32
var ab,ac,B,g int32
C= *_i32(a,uint32(l1)+168)
if uint32(C)<uint32(l0+4){goto g
}
h:E=int32(*_u8(a,uint32(l0)+3))
F=int32(*_u8(a,uint32(l0)+2))
k=E|F<<8
l=l0+k
G= *_i32(a,uint32(l1)+168)
if base.B2i32(uint32(l)<=uint32(G))&base.B2i32(517<uint32(k))==0{goto i
}
j:h=0
c=0
k:n=h+(l0+6)
I=int32(*_u8(a,uint32(n)))
o=int32(*_u8(a,uint32(n+1)))
p=I<<8|o
J= *_i32(a,uint32(l1)+172)
if uint32(J)<2{goto c
}
if o&7==0{goto c
}
Fn30746(m,l1,8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c:q=int32(uint32(p)>>3)
if uint32(c)<uint32(q){goto l
}
i=c
m:r=h+2
if r!=512{h=r
c=i
goto k
}
s=l0+518
t=s+i<<3+8
L= *_i32(a,uint32(l1)+168)
if uint32(L)<uint32(t){goto n
}
o:u=int32(uint32(p)>>3)
if uint32(u)<uint32(c){goto p
}
v=u
q:b=s
j=0
r:w=8
d=b+w
O=int32(*_u8(a,uint32(b)+3))
P=int32(*_u8(a,uint32(b)+2))
f=O|P<<(uint(w)%32)
if f==0{g=d
goto b
}
Q=int32(*_u8(a,uint32(b)+7))
R=int32(*_u8(a,uint32(b)+6))
x=Q|R<<8
S=int32(*_u8(a,uint32(b)+4))
T=int32(*_u8(a,uint32(b)+5))
y=int32(*_u8(a,uint32(b)))
U=int32(*_u8(a,uint32(b)+1))
V= *_i32(a,uint32(l1)+172)
if uint32(V)<2{goto d
}
if y==0{goto s
}
t:Fn30746(m,l1,8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d:if x==0{g=d
goto b
}
z=b+6+x
if base.B2i32(uint32(t)<=uint32(z))&base.B2i32(uint32(z+f<<1)<=uint32(l))==0{goto u
}
e:Y= *_i32(a,uint32(l1)+172)
if Y==0{g=d
goto b
}
e=d
v:Z=int32(*_u8(a,uint32(e)))
aa=int32(*_u8(a,uint32(e+1)))
A=Z<<8|aa
if A==0{goto f
}
ab= *_i32(a,uint32(l1)+180)
if uint32((A+(S<<8|T))&65535)<uint32(ab){goto f
}
Fn30746(m,l1,16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f:B=e+2
if uint32(B)<uint32(d+f<<1){e=B
goto v
}
g=e+2
b:if j!=v{b=g
j=j+1
goto r
}
return 0
g:Fn30746(m,l1,8)
a=m.M
D=m.ExcPending
if D==0{goto h
}
a:return 0
i:Fn30746(m,l1,8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto j
l:i=q
goto m
n:Fn30746(m,l1,8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto o
p:v=c
goto q
s:if uint32(f)<=uint32(256-(y<<8|U)){goto d
}
goto t
u:Fn30746(m,l1,9)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto e
goto e
}
func Fn31400(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,X,e,u,v,h,w,x,Y,y,z,A,B,b,C int32
var i,D,Z,j,E,aa,F,ab,G,ac,H,I,l,n,J,c int32
var K,k,ad,o,p,L,ae,q,N,af,d,O,P,Q,r,f int32
var R,ag,g,S,T,ah,U,V,W int32
s=0
t= *_i32(a,uint32(l1))
X= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(l0))
if e==s{goto b
}
u= *_i32(a,uint32(l0)+8)
v=e&3
if v==0{goto d
}
h=u
w=v
e: *_i32(a,uint32(h+24))= -1
x=h+16
Y= *_i32(a,uint32(x))
*_i32(a,uint32(x))=Y& -5
y=h+28
z=w-1
if z!=0{h=y
w=z
goto e
}
A=y
B=e& -4
f:if uint32(e)<4{goto b
}
b=A
C=B
g:i= -1
*_i32(a,uint32(b+24))=i
*_i32(a,uint32(b+52))=i
*_i32(a,uint32(b+80))=i
*_i32(a,uint32(b+108))=i
D=b+16
Z= *_i32(a,uint32(D))
j= -5
*_i32(a,uint32(D))=Z&j
E=b+44
aa= *_i32(a,uint32(E))
*_i32(a,uint32(E))=aa&j
F=b+72
ab= *_i32(a,uint32(F))
*_i32(a,uint32(F))=ab&j
G=b+100
ac= *_i32(a,uint32(G))
*_i32(a,uint32(G))=ac&j
H=C-4
if H!=0{b=b+112
C=H
goto g
}
b:if t==0{goto h
}
I=0
l=I
n=16
J=I
c=s
K=t
k=X
i:if l==0{goto j
}
o=l
p=J
L=k
k:if o&p==0{d=c
goto a
}
ae= *_i32(a,uint32(l0)+8)
q=ae+n
N= *_i32(a,uint32(q))
if N&4!=0{d=c
goto a
}
*_i32(a,uint32(q))=N|4
if uint32(e)<=uint32(c){d=c
goto a
}
af= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(af+c<<2))=q-16
d=c+1
a:O=1
P=K-O
if P!=0{l=int32(uint32(o)>>(uint(O)%32))
n=n+28
J=p
c=d
K=P
k=L
goto i
}
*_i32(a,uint32(l0)+4)=d
if 2<=uint32(d){goto l
}
m:return
d:A=u
B=e
goto f
h: *_i32(a,uint32(l0)+4)=0
return
j:ad=int32(*_u8(a,uint32(k)))
o=128
p=ad
L=k+1
goto k
l:Q= *_i32(a,uint32(l0)+12)
r=Q
f=1
n:R= *_i32(a,uint32(Q+f<<2))
ag= *_i32(a,uint32(R))
g=r
S=f-1
o:T= *_i32(a,uint32(g))
ah= *_i32(a,uint32(T))
if ag<=ah{goto p
}
c:W=f+1
if W!=d{r=r+4
f=W
goto n
}
goto m
p: *_i32(a,uint32(g))=R
U=4
*_i32(a,uint32(g+U))=T
V=S-1
if uint32(V)<uint32(f){g=g-U
S=V
goto o
}
goto c
goto c
}
func Fn31564(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,f,g,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,e,y,z,A,B,C,D,E int32
var b,F,G,H,I,J,K int64
c=l2
d=0
base.MemoryFill(m,l0,d,int32(656))
*_i32(a,uint32(l0)+56)=d
b=0
*_i64(a,uint32(l0)+48)=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
f= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=f
g= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=g
h= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=i
*_i32(a,uint32(l0)+8)=h
j= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=j
*_i32(a,uint32(l0)+40)=l1+48
*_i32(a,uint32(l0)+36)=l1+40
*_i32(a,uint32(l0)+32)=l1+32
*_i32(a,uint32(l0)+28)=l1+28
*_i32(a,uint32(l0)+24)=l1+24
k= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+20)=k
if c!=0{l=int32(*_u16(a,uint32(l1)+68))
n=int32(*_u8(a,uint32(l1)+70))
F= *(*int64)(unsafe.Add(a,_consts[179]))
*_i64(a,uint32(l0)+52)=F
*_u8(a,uint32(l0)+48)=uint8(c)
*_u8(a,uint32(l0)+47)=uint8(n)
*_u16(a,uint32(l0)+45)=uint16(l)
*_i32(a,uint32(l0)+540)=l1+1508
o= *_i32(a,uint32(l1)+1348)
*_i32(a,uint32(l0)+604)=o
p= *_i32(a,uint32(l1)+1352)
*_i32(a,uint32(l0)+584)=p
q= *_i32(a,uint32(l1)+1356)
*_i32(a,uint32(l0)+580)=q
r= *_i32(a,uint32(l1)+1472)
*_i32(a,uint32(l0)+588)=r
s= *_i32(a,uint32(l1)+1468)
*_i32(a,uint32(l0)+644)=s
t= *_i32(a,uint32(l1)+1364)
*_i32(a,uint32(l0)+556)=t
u= *_i32(a,uint32(l1)+1368)
G= *_i64(a,uint32(l1)+1372)
*_i64(a,uint32(l0)+612)=G
*_i32(a,uint32(l0)+572)=u
H= *_i64(a,uint32(l1)+1496)
*_i64(a,uint32(l0)+648)=H
v= *_i32(a,uint32(l1)+1360)
*_i32(a,uint32(l0)+608)=v
return
}
w= *_i32(a,uint32(l1)+64)
I= *(*int64)(unsafe.Add(a,_consts[179]))
*_i64(a,uint32(l0)+52)=I
x=0
*_u8(a,uint32(l0)+48)=uint8(x)
*_i32(a,uint32(l0)+44)=w
e= *_i32(a,uint32(l1)+108)
*_i32(a,uint32(l0)+532)=e
y= *_i32(a,uint32(l1)+768)
*_i32(a,uint32(l0)+536)=y
z= *_i32(a,uint32(l1)+748)
*_i32(a,uint32(l0)+576)=z
A= *_i32(a,uint32(l1)+740)
*_i32(a,uint32(l0)+568)=A
J= *_i64(a,uint32(l1)+728)
*_i64(a,uint32(l0)+556)=J
B= *_i32(a,uint32(l1)+744)
*_i32(a,uint32(l0)+572)=B
C= *_i32(a,uint32(l1)+736)
*_i32(a,uint32(l0)+564)=C
*_i32(a,uint32(l0)+544)=l1+584
*_i32(a,uint32(l0)+540)=e+3100
D=int32(*_u8(a,uint32(l1)+593))
*_u8(a,uint32(l0)+548)=uint8(D)
E= *_i32(a,uint32(l1)+760)
*_i32(a,uint32(l0)+588)=E
K= *_i64(a,uint32(l1)+772)
*_i64(a,uint32(l0)+596)=K
return
}
func Fn32330(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aK,aL,aM,aN,r,T,s,aO,o,U,aP,t,u,b,aQ,aR int32
var aS,v,V,w,aT,x,j,aU,y,z,W,X,Y,Z,aa,A int32
var B,e,ab,ac,aV,C,D,ad,ae,f,p,E,c,af,ag,ah int32
var F,g,ai,aj,d,ak,aW,aX,aY,al,aZ,G,H,a0,I,J int32
var a1,k,am,K,an,a2,L,q,ao,ap,N,aq,ar,as,h,a3 int32
var at,O,a4,l,a5,P,Q,au,av,R,aw,S,ax,ay,az,aA int32
var aB,n,aC,a6,a7,a8,i,a9,ba,bb,bc,bd,aD,aE,be,bf int32
var bg,bh,bi,bj,aF,bk,aG,aH,bl,aI,bm,aJ,bn int32
_=aV
aK=m.G0
aL=m.G4
if aK-aL<65536{goto n
}
aM=m.G0
m.G0=aM-32
aN= *_i32(a,uint32(l3))
if 0<aN{goto b
}
r=0
T=int32(*_u16(a,uint32(l1)+4))
s=base.I32_extend16_s(T)
if T&17!=0{o=r
goto f
}
if s&2!=0{o=l1+6
goto f
}
aO= *_i32(a,uint32(l1)+16)
o=aO
f:U= -2
aP= *_i32(a,uint32(l1)+8)
if s<0{goto o
}
t=s>>5
p:if t<=0{w=r
goto g
}
u=o
q:b=int32(*_u16(a,uint32(u)))
if uint32(b)<=255{goto r
}
if uint32(b)<8206{goto h
}
if uint32(b)<=12336{goto s
}
if 264<uint32((b+706)&65535){goto h
}
v=base.B2i32(uint32((b+443)&65535)<65275)
i:if v!=0{w=r
goto g
}
h:V=u+2
if uint32(V)<uint32(o+t<<1){u=V
goto q
}
w=1
g:if w==0{f=U
goto c
}
aT= *_i32(a,uint32(l1)+8)
x=int32(*_i16(a,uint32(l1)+4))
if x<0{goto t
}
j=x>>5
u:if j<=0{f=U
goto c
}
aU= *_i32(a,uint32(l1)+16)
if x&2!=0{goto v
}
y=aU
w:z=int32(*_u16(a,uint32(y)))
if z==48{goto x
}
if 8<uint32((z-49)&65535){f= -1
goto c
}
Y=z-48
if j==1{f=Y
goto c
}
Z=Y
aa=0
y:A=j-1
B=y+2
e=Z
ab=aa
z:if A==0{goto A
}
ac=int32(*_u16(a,uint32(B)))
if 9<uint32((ac-48)&65535){goto B
}
aV=base.B2i32(214748363<e)
if 214748363<e{goto C
}
C=e*10+ac-48
D:if 214748363<e{goto E
}
D=ab
F:ad=A-1
if ad!=0{A=ad
B=B+2
e=C
ab=D
goto z
}
if D&255!=0{goto G
}
ae=C
H:f=ae
c:p=f
j:if p< -1{goto I
}
E=l0+120
c=0
d:af= *_i32(a,uint32(l0)+188)
if c!=0{goto J
}
F=0
K:g=af+F<<4
ai=F
L:aj=1
d=ai+aj
ak=g+16
aW= *_i32(a,uint32(ak))
switch aW-aj{case 0:goto b
default:g=ak
ai=d
goto L
case 4:goto M
}
n:base.Wasm_trap_unreachable()
for{}
N:bn=m.G0
m.G0=bn+32
return
b:goto N
k: *_i32(a,uint32(l3))=aJ
goto b
o:t=aP
goto p
r:aQ=int32(*_u8(a,uint32(b)+uint32(_consts[180])))
v=aQ&1
goto i
s:aR=int32(*_u8(a,uint32(int32(uint32(b+-8192)>>5))+uint32(_consts[181])))
aS= *_i32(a,uint32(aR<<2)+uint32(_consts[182]))
v=int32(uint32(aS)>>(uint(b)%32))&1
goto i
t:j=aT
goto u
v:y=l1+6
goto w
x:W=1
X=0
if j!=W{Z=X
aa=W
goto y
}
f=X
goto c
A:p= -1
goto j
B:p= -1
goto j
C:C=e
goto D
E:D=1
goto F
G:ae= -2
goto H
I:aJ=1
goto k
J:ag= *_i32(a,uint32(af+c<<4)+12)
if c<ag{goto O
}
ah=c
P:F=ah
goto K
O:ah=ag
goto P
M:if d-1< -1{goto b
}
aX= *_i32(a,uint32(l3))
if 0<aX{goto b
}
aY= *_i32(a,uint32(g+32))
if aY==8{goto Q
}
a6=int32(*_i16(a,uint32(g+42)))
if p!=a6{c=d
goto d
}
l:a7= *_i32(a,uint32(l2))
a8= *_i32(a,uint32(a7)+16)
i=m.T0[a8].(func(*base.Module,int32)int32)(m,l2)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if i==0{goto R
}
ba= *_i32(a,uint32(l3))
if 0<ba{goto S
}
aD= *_i32(a,uint32(l0)+244)
if aD!=0{goto T
}
aE=Fn35240(m,20423,20424,20874,l3)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(l0)+244)=aE
bf= *_i32(a,uint32(l3))
if 0<bf{goto U
}
*_i32(a,uint32(aE)+20)=20621
bj= *_i32(a,uint32(l0)+244)
aF=bj
V:Fn35255(m,aF,d,i,l3)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
m:aG= *_i32(a,uint32(l0)+248)
if aG==0{goto W
}
aI=aG
X:Fn35257(m,aI,d,1,l3)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
c=d
goto d
Q:al=int32(*_u16(a,uint32(l1)+4))
if al&1!=0{goto Y
}
G= *_i32(a,uint32(g+36))
H=int32(*_u16(a,uint32(g+40)))
a0= *_i32(a,uint32(l1)+16)
I=base.I32_extend16_s(al)
if I&2!=0{goto Z
}
J=a0
aa:a1= *_i32(a,uint32(l1)+8)
if I<0{goto ab
}
k=I>>5
ac:am=0
if am<k{goto ad
}
K=am
ae:an=int32(*_u16(a,uint32(E)+4))
if an&1!=0{n=255
goto e
}
a2= *_i32(a,uint32(E)+8)
L=base.I32_extend16_s(an)
if L<0{goto af
}
q=L>>5
ag:if G<q{goto ah
}
ao=q
ai:ap=0
if ap<=G{goto aj
}
N=ap
ak:aq=q-N
if H<aq{goto al
}
ar=aq
am:as=0
if as<=H{goto an
}
h=as
ao:if J==0{goto ap
}
a3= *_i32(a,uint32(E)+16)
at=k&(k>>31)<<1
O=J+at
if K<0{goto aq
}
l=K
ar:a5=base.B2i32(h<l)
P=base.B2i32(l<h)-a5
if h<l{goto as
}
Q=l
at:if Q<=0{n=P
goto e
}
if L&2!=0{goto au
}
au=a3
av:av=N<<1+au
if av==O{n=P
goto e
}
R=av
aw=Q+1
S=O
aw:ax=int32(*_u16(a,uint32(R)))
ay=int32(*_u16(a,uint32(S)))
if ax==ay{goto ax
}
n=int32(uint32(ax-ay)>>15)|1
e:aC=base.I32_extend8_s(n)
ay:if aC!=0{c=d
goto d
}
goto l
Y:aZ=int32(*_u8(a,uint32(l0)+124))
if(aZ^-1)&1!=0{c=d
goto d
}
goto l
Z:J=l1+6
goto aa
ab:k=a1
goto ac
ad:K=k
goto ae
af:q=a2
goto ag
ah:ao=G
goto ai
aj:N=ao
goto ak
al:ar=H
goto am
an:h=ar
goto ao
ap:aC=base.I32_extend8_s(base.B2i32(h!=0))
goto ay
aq:a4=Fn35766(m,O+at)
a=m.M
l=a4
goto ar
as:Q=h
goto at
au:au=l0+126
goto av
ax:az=2
aA=1
aB=aw-aA
if aA<aB{R=R+az
aw=aB
S=S+az
goto aw
}
n=P
goto e
a:return
R:aJ=7
goto k
S:bb= *_i32(a,uint32(i))
bc= *_i32(a,uint32(bb)+4)
m.T0[bc].(func(*base.Module,int32))(m,i)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto m
T:aF=aD
goto V
U:bg= *_i32(a,uint32(i))
bh= *_i32(a,uint32(bg)+4)
m.T0[bh].(func(*base.Module,int32))(m,i)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto m
W:aH=Fn35240(m,20423,20424,0,l3)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(l0)+248)=aH
aI=aH
goto X
}
func Fn32745(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,I,l,J,v,w,x,b,i,y,c,K,L,k,z,N int32
var A,n,o,O,B,C,d,P,D,p,q,Q,E,F,r,j int32
var e,R,s,t,G,S,T,U,H,f,V,u,g,W,X int32
h=int32(*_u8(a,uint32(l1)+8))
if h&16!=0{goto d
}
if l2==0{b=l1
i=h
goto c
}
l=int32(*_u8(a,uint32(l2)+8))
if l&16!=0{goto e
}
v=h&32
if v!=0{goto f
}
w=l
g:if v!=0{goto h
}
x=l2
i:b=x
i=w
c:y= *_i32(a,uint32(b))
c= *_i32(a,uint32(l3))
if y<=c{goto j
}
*_u8(a,uint32(l0)+8)=uint8(i)
d=l0+9
if c<=49{goto k
}
D=c
l:p=d
q=b+9
m:Q=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(p))=uint8(Q)
E=1
F=p+E
if uint32(F)<uint32(d+D){p=F
q=q+E
goto m
}
r= *_i32(a,uint32(l3))
if 49<r{g=r
goto a
}
j=r
n:e=int32(*_u8(a,uint32(j)+uint32(_consts[183])))
*_i32(a,uint32(l0))=e
if e<=j{goto b
}
if j<=0{goto o
}
s=1
t=e+d-s
G=j-e+s
if G!=s{goto p
}
q:if uint32(t)<uint32(d){goto r
}
H=l0+8
f=e
s:V=int32(*_u8(a,uint32(f+H)))
if V!=0{g=f
goto a
}
if f==1{g=f
goto a
}
u=f-1
if uint32(d)<=uint32(H+u){f=u
goto s
}
g=u
a: *_i32(a,uint32(l0))=g
b: *_i32(a,uint32(l0)+4)=0
W=int32(*_u8(a,uint32(l0)+8))
X=W&207|32
*_u8(a,uint32(l0)+8)=uint8(X)
return
d:I= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=I|1073741952
b=l1
i=h
goto c
e:J= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=J|1073741952
b=l2
i=l
goto c
f:w=h
goto g
h:x=l1
goto i
j:if l0==b{goto b
}
*_u8(a,uint32(l0)+8)=uint8(i)
*_i32(a,uint32(l0))=y
K= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0)+4)=K
L=int32(*_u8(a,uint32(b)+9))
*_u8(a,uint32(l0)+9)=uint8(L)
k= *_i32(a,uint32(b))
if k<2{goto b
}
z=10
if uint32(k)<=49{goto t
}
A=k
u:n=b+z
o=l0+z
v:O=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(o))=uint8(O)
B=1
C=n+B
if uint32(C)<uint32(A+(b+9)){n=C
o=o+B
goto v
}
goto b
t:N=int32(*_u8(a,uint32(k)+uint32(_consts[183])))
A=N
goto u
k:if c==0{j=c
goto n
}
P=int32(*_u8(a,uint32(c)+uint32(_consts[183])))
D=P
goto l
o:R=0
*_u8(a,uint32(d))=uint8(R)
g=1
goto a
p:S=int32(*_u8(a,uint32(t)))
T= *_i32(a,uint32(G<<2)+uint32(_consts[184]))
U=base.I32_rem_u_s(S,T)
*_u8(a,uint32(t))=uint8(U)
goto q
r:g=e
goto a
}
func Fn33063(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,z,A,B,k,C,d,D,E,l,f,n,c,F,G,o int32
var g,p,H,q,I,r,b,J,K,s,e,t,L,h,N,u int32
var v,w,O,P,x,i,Q,R,S,y int32
_=A
j=0
z= *_i32(a,uint32(l2))
if z<=j{goto e
}
f:return
b: *_i32(a,uint32(l2))=7
return
e:A=Fn35527(m,l0+24,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k=int32(*_u16(a,uint32(l0)+28))
if k&17!=0{d=j
goto c
}
if k&2!=0{goto g
}
C= *_i32(a,uint32(l0)+40)
d=C
c:D= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(D)+8)
l= *_i32(a,uint32(E)+16)
f=1
n=int32(uint32(l)>>(uint(f)%32))&f
if l&f==0{goto h
}
b=Fn34278(m,480)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if b==0{goto b
}
K= *_i32(a,uint32(l0)+32)
s=int32(*_i16(a,uint32(l0)+28))
*_i32(a,uint32(b)+380)=d
*_i32(a,uint32(b)+376)=d
*_u8(a,uint32(b)+372)=uint8(n)
*_i32(a,uint32(b)+368)= -1
*_i64(a,uint32(b)+360)=0
e=0
*_u8(a,uint32(b)+32)=uint8(e)
t=40
*_i32(a,uint32(b)+28)=t
*_i32(a,uint32(b)+24)=b+t
*_i32(a,uint32(b)+16)=e
*_i32(a,uint32(b)+396)=e
*_i32(a,uint32(b)+392)=d
*_i32(a,uint32(b)+388)=d
*_i32(a,uint32(b))=25889552
L= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(L)+4)
*_i32(a,uint32(b)+8)=h
N= *_i32(a,uint32(h))
*_i32(a,uint32(b)+4)=N
if s<e{goto i
}
u=s>>5
j:v=1
w=d+u<<(uint(v)%32)
*_i32(a,uint32(b)+384)=w
*_i32(a,uint32(b)+400)=w
*_i32(a,uint32(b)+408)=26254004
*_u8(a,uint32(b)+472)=uint8(v)
O= *_i32(a,uint32(h)+24)
P=2
*_u16(a,uint32(b)+412)=uint16(P)
*_i32(a,uint32(b)+404)=O
x=b
k:i= *_i32(a,uint32(l0)+4)
if i!=0{goto l
}
d:y=0
*_u8(a,uint32(l0)+16)=uint8(y)
*_i32(a,uint32(l0)+12)=y
*_i32(a,uint32(l0)+4)=x
goto f
a:return
g:d=l0+30
goto c
h:c=Fn34278(m,392)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if c==0{goto b
}
G= *_i32(a,uint32(l0)+32)
o=int32(*_i16(a,uint32(l0)+28))
*_u8(a,uint32(c)+372)=uint8(n)
*_i32(a,uint32(c)+368)= -1
*_i64(a,uint32(c)+360)=0
g=0
*_u8(a,uint32(c)+32)=uint8(g)
p=40
*_i32(a,uint32(c)+28)=p
*_i32(a,uint32(c)+24)=c+p
*_i32(a,uint32(c)+16)=g
*_i32(a,uint32(c)+380)=d
*_i32(a,uint32(c)+376)=d
*_i32(a,uint32(c))=25889480
H= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(H)+4)
*_i32(a,uint32(c)+8)=q
I= *_i32(a,uint32(q))
*_i32(a,uint32(c)+4)=I
if o<g{goto m
}
r=o>>5
n: *_i32(a,uint32(c)+384)=d+r<<1
x=c
goto k
m:r=G
goto n
i:u=K
goto j
l:Q= *_i32(a,uint32(i))
R= *_i32(a,uint32(Q)+4)
m.T0[R].(func(*base.Module,int32))(m,i)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto d
goto d
}
func Fn33197(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,S,r,s,T,u,v,w,x,t,G,H,U,I,V,j int32
var y,W,z,J,l,A,X,B,C,k,c,Y,D,b,K,d int32
var Z,g,aa,L,ab,n,N,ac,o,E,ad,O,P,e,f,ae int32
var F,af,Q,R,h,i,p int32
_,_=ad,af
q= -1
S= *_i32(a,uint32(l1))
if 0<S{p=q
goto c
}
r= *_i32(a,uint32(l0)+36)
s= *_i32(a,uint32(l0)+8)
T= *_i32(a,uint32(s)+8)
u=int32(*_i16(a,uint32(s)+4))
if u<0{goto f
}
v=u>>5
g:if v<=r{k=s
c=r
goto d
}
w=s
x=r<<1
t=r
G=v
H=u
h:if uint32(t)<uint32(G){goto i
}
j=65535
j:y=0
if j<y{z=y
goto e
}
if uint32(j)<=255{goto k
}
if 27<uint32(j-8206){z=y
goto e
}
z=base.B2i32(uint32(j-8232)<4294967272)
e:J=z
l:l= *_i32(a,uint32(l0)+8)
if J==0{k=l
c=t
goto d
}
A=t+1
X= *_i32(a,uint32(l)+8)
B=int32(*_i16(a,uint32(l)+4))
if B<0{goto m
}
C=B>>5
n:if A<C{w=l
x=x+2
t=A
G=C
H=B
goto h
}
k=l
c=A
d: *_i32(a,uint32(l0)+36)=c
Y= *_i32(a,uint32(k)+8)
D=int32(*_i16(a,uint32(k)+4))
if D<0{goto o
}
b=D>>5
p:if b<=c{p=q
goto c
}
if uint32(b)<=uint32(c){p=q
goto c
}
K=1
d=c+K
Z= *_i32(a,uint32(k)+16)
if D&2!=0{goto q
}
g=Z
r:aa=int32(*_u16(a,uint32(g+c<<1)))
switch aa-44{case 0:goto s
default:p=q
case 15:h=d
i=K
goto a
case 16:goto t
case 17:goto u
}
c:return p
f:v=T
goto g
i:U= *_i32(a,uint32(w)+16)
if H&2!=0{goto v
}
I=U
w:V=int32(*_u16(a,uint32(I+x)))
j=V
goto j
v:I=w+6
goto w
k:W=int32(*_u8(a,uint32(j)+uint32(_consts[180])))
J=int32(uint32(W)>>2)&1
goto l
m:C=X
goto n
o:b=Y
goto p
a:p=(h-c)<<8|i
goto c
u:if base.B2i32(b<=d)|base.B2i32(uint32(b)<=uint32(d))!=0{h=d
i=15
goto a
}
F=int32(*_u16(a,uint32(g+d<<1)))
af=base.B2i32(F==42)
if F==42{goto x
}
Q=d
y:if F==42{goto z
}
R=15
A:h=Q
i=R
goto a
s:h=d
i=2
goto a
t:L=0
if base.B2i32(b<=d)|base.B2i32(uint32(b)<=uint32(d))!=0{e=d
f=L
goto b
}
ab=int32(*_u16(a,uint32(g+d<<1)))
if ab!=60{e=d
f=L
goto b
}
n=c+2
if base.B2i32(b<=n)|base.B2i32(uint32(b)<=uint32(n))!=0{goto B
}
N=1
ac=int32(*_u16(a,uint32(g+n<<(uint(N)%32))))
if ac!=60{e=n
f=N
goto b
}
o=c+3
if base.B2i32(b<=o)|base.B2i32(uint32(b)<=uint32(o))!=0{e=o
f=2
goto b
}
E=int32(*_u16(a,uint32(g+o<<1)))
ad=base.B2i32(E==60)
if E==60{goto C
}
O=o
D:if E==60{goto E
}
P=2
F:e=O
f=P
b:if base.B2i32(b<=e)|base.B2i32(uint32(b)<=uint32(e))!=0{h=e
i=f
goto a
}
ae=int32(*_u16(a,uint32(g+e<<1)))
if ae!=42{h=e
i=f
goto a
}
h=e+1
i=f|16
goto a
q:g=k+6
goto r
B:e=n
f=1
goto b
C:O=c+4
goto D
E:P=3
goto F
x:Q=c+2
goto y
z:R=31
goto A
}
func Fn33884(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,g,l,x,y,j,z,b,A,e,c,B,C,D,E,F int32
var G,H,n,I,o,p,J,K,h,q,f,r,L,N,k,i int32
var O,P,Q,s,t,R,S,T,U,V,W,X,Y,u,Z,v int32
var aa,ab,d int32
w=m.G0
g=w-16
m.G0=g
l= -1
if l0==0{d=l
goto b
}
x= *_i32(a,uint32(l1))
if 0<x{d=l
goto b
}
y= *_i32(a,uint32(l0)+3120)
j=Fn33060(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b= *_i32(a,uint32(l0))
A=0
*_u8(a,uint32(b)+29)=uint8(A)
e= *_i32(a,uint32(b)+4)
if e<j{goto h
}
c=j|j>>31
i:B=int32(*_u8(a,uint32(b)+28))
if B!=0{goto j
}
I=1
*_u8(a,uint32(b)+28)=uint8(I)
o= *_i32(a,uint32(b)+20)
if o!= -1{d=o
goto b
}
c:p= -1
J= *_i32(a,uint32(l1))
if 0<J{d=p
goto b
}
K= *_i32(a,uint32(l0)+16)
if K==0{goto k
}
s= *_i32(a,uint32(b)+24)
if 0<s{goto l
}
*_i32(a,uint32(b)+20)=c-1
f:U=int32(*_u8(a,uint32(b)+9))
if U!=0{goto m
}
Fn33885(m,l0,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d:X= *_i32(a,uint32(l1))
if 0<X{d=p
goto b
}
Y= *_i32(a,uint32(l0)+3120)
u= *_i32(a,uint32(b)+20)
if u== -1{goto n
}
v=u
o:Fn33879(m,Y,v,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+20)
d=ab
b:m.G0=g+16
return d
a:return 0
h:c= -1
goto i
j:if c!=e{goto p
}
q: *_i64(a,uint32(b)+20)=4294967295
*_i32(a,uint32(g)+12)=0
F= *_i32(a,uint32(l0)+3120)
Fn33879(m,F,e,g+12)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l1))
if 0<H{goto g
}
n= *_i32(a,uint32(g)+12)
if n<=0{goto g
}
*_i32(a,uint32(l1))=n
g:d= -1
goto b
p:C=int32(*_u8(a,uint32(b)+8))
if C!=0{goto c
}
D= *_i32(a,uint32(b)+20)
if D== -1{goto c
}
E= *_i32(a,uint32(b)+24)
if E+c<=e{goto c
}
goto q
k:h= *_i32(a,uint32(b)+20)
if h!= -1{goto r
}
k=c
s: *_i32(a,uint32(b)+20)=k
i=k
e: *_i32(a,uint32(b)+24)=0
O= *_i32(a,uint32(l0)+3120)
Fn33879(m,O,i,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+20)
if Q!=e{goto d
}
*_i32(a,uint32(b)+20)= -1
goto d
r:q=1
f=h+q
*_i32(a,uint32(b)+20)=f
r= *_i32(a,uint32(b))
L=int32(*_u16(a,uint32(r+h<<(uint(q)%32))))
if L&64512!=55296{i=f
goto e
}
if f==e{i=f
goto e
}
N=int32(*_u16(a,uint32(r+f<<1)))
if N&64512!=56320{i=f
goto e
}
k=h+2
goto s
l:t= *_i32(a,uint32(l0)+3120)
R=int32(*_u8(a,uint32(b)+8))
if R!=0{goto t
}
Fn33879(m,t,c+s,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto f
t:Fn33879(m,t,c+1,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto f
m:Fn33885(m,l0,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto d
n:Z= *_i32(a,uint32(b)+4)
v=Z
goto o
}
func Fn34084(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,j,t,c,f,g,d,u,v,w,x,k,y,h,z int32
var l,A,B,C,i,D,E,F,G,H,I,J,K,n,o,L int32
var p,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var q,r,ac,ad,ae,af,ag int32
var e int64
_,_,_,_,_,_,_,_=v,O,Q,U,X,Z,ac,af
s=m.G0
b=s-144
m.G0=b
j=Fn35514(m,l0+4,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=0
*_i32(a,uint32(l0)+264)=c
f=2
*_u16(a,uint32(l0)+200)=uint16(f)
g=26254004
*_i32(a,uint32(l0)+196)=g
*_u16(a,uint32(l0)+136)=uint16(f)
*_i32(a,uint32(l0)+132)=g
*_u16(a,uint32(l0)+72)=uint16(f)
*_i32(a,uint32(l0)+68)=g
*_i32(a,uint32(b)+140)=c
d=Fn34401(m,b+104,9844351,c,c,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn34462(m,l1,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*_u8(a,uint32(d)+4))
if x==0{goto b
}
k=Fn34278(m,12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if k==0{goto e
}
h=Fn34736(m,k,8501191,d,b+140)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+264)=h
l= *_i32(a,uint32(b)+140)
if base.B2i32(l<=0)&base.B2i32(l!= -127)!=0{goto b
}
A= *_i32(a,uint32(h))
B= *_i32(a,uint32(A)+4)
m.T0[B].(func(*base.Module,int32))(m,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+264)=0
b:i=0
*_i32(a,uint32(b)+140)=i
e=0
*_i64(a,uint32(b)+64)=e
*_i64(a,uint32(b)+96)=e
*_i64(a,uint32(b)+88)=e
*_i64(a,uint32(b)+80)=e
*_i64(a,uint32(b)+72)=e
*_i32(a,uint32(b)+64)= -1
*_i32(a,uint32(b)+52)=i
*_i32(a,uint32(b)+4)=40
*_i32(a,uint32(b))=b+9
*_u16(a,uint32(b)+8)=uint16(i)
D=Fn34276(m,b,l1,b+140)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(D))
G=Fn35718(m,F,b- -64,10,b+140)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(b)+8))
if I!=0{goto f
}
g:n=l0+196
if G<=0{goto c
}
o= *_i32(a,uint32(b)+64)
if o== -1{goto c
}
L=Fn34585(m,4106,o,1)
a=m.M
p=Fn35512(m,b,L,-1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn35529(m,n,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn35521(m,p)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c:S= *_i32(a,uint32(l0)+264)
if S!=0{goto h
}
ab= *_i32(a,uint32(l0)+204)
q=int32(*_i16(a,uint32(l0)+200))
if q<0{goto i
}
r=q>>5
j:if r==0{goto d
}
ac=Fn35527(m,j,n)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d:Fn34085(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
k:af=Fn34397(m,d)
a=m.M
ag=m.ExcPending
if ag==0{m.G0=b+144
return l0
}
a:return 0
e: *_i32(a,uint32(l0)+264)=0
goto k
f:J= *_i32(a,uint32(b))
Fn34280(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto g
h:T=2
*_u16(a,uint32(b)+4)=uint16(T)
*_i32(a,uint32(b))=26254004
U=Fn34463(m,d,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=int32(*_u8(a,uint32(b)+4))
if W&1==0{goto l
}
m:Z=Fn35521(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto d
l:X=Fn35527(m,j,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto m
i:r=ab
goto j
}
func Fn34575(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,f,u,O,P,v,Q,h,w,x,g,R,S,j,T int32
var y,U,z,A,o,B,C,V,p,D,E,W,F,X,G,Y int32
var q,Z,k,l,c,n,aa,ab,b,ac,H,I,ad,J,ae,af int32
var ag,ah,ai,aj,K,r,ak,L,N,s,al,t,e int32
if uint32(l2)<=uint32(l1){e=l1
goto a
}
d=l1
c:i=d+2
f=int32(*_u16(a,uint32(d)))
if f&63488!=55296{goto g
}
v=0
if base.B2i32(f&1024==v)&base.B2i32(l2!=i)==v{goto h
}
h= *_i32(a,uint32(l0)+32)
w=int32(*_u16(a,uint32(i)))
if w&64512!=56320{q=h
goto d
}
x=d+4
g=f<<10+w-56613888
R= *_i32(a,uint32(h)+16)
if R<=g{goto i
}
j= *_i32(a,uint32(h))
T=int32(*_u8(a,uint32(h)+22))
if T!=0{goto j
}
y=2040
k:U=int32(*_u16(a,uint32(j+g>>14<<1+y)))
z=int32(*_i16(a,uint32(j+int32(uint32(g)>>8)&62+U<<1)))
A=z&65535
o=int32(uint32(g)>>4)
B=o&31
if 0<=z{goto l
}
p=1
D=2
E=j+A&32767<<(uint(p)%32)+o&24<<(uint(p)%32)+int32(uint32(B)>>(uint(D)%32))&6
W=int32(*_u16(a,uint32(E)))
F=o&7<<(uint(p)%32)
X=int32(*_u16(a,uint32(E+F)+2))
G=W<<(uint(F+D)%32)&196608|X
m:Y= *_i32(a,uint32(l0)+32)
k=g
l=Y
c=x
n=G+g&15
b:aa=int32(*_u16(a,uint32(l0)+8))
if uint32(k)<uint32(aa){e=d
goto a
}
ab= *_i32(a,uint32(l)+4)
b=int32(*_u16(a,uint32(ab+n<<1)))
ac=int32(*_u16(a,uint32(l0)+18))
if uint32(b)<uint32(ac){e=d
goto a
}
H=int32(*_u16(a,uint32(l0)+22))
I=base.B2i32(uint32(H)<=uint32(b))
if I==0{goto n
}
if uint32(b)<64513{e=d
goto a
}
if b==65024{e=d
goto a
}
o:ag=int32(*_u16(a,uint32(l0)+10))
if uint32(b)<=uint32(ag){goto p
}
ah=int32(*_u16(a,uint32(l0)+12))
if ah|1==b{goto q
}
if I==0{goto r
}
aj=int32(*_u16(a,uint32(l0)+30))
if uint32(aj)<=uint32(b){t=base.B2i32(b==65024)|base.B2i32(uint32(b)<64513)
goto e
}
K=int32(*_u16(a,uint32(l0)+26))
if uint32(K)<=uint32(b){r=K
goto f
}
t=base.B2i32(uint32(b&6)<3)
e:if t!=0{goto s
}
if uint32(c)<uint32(l2){d=c
goto c
}
e=c
a:return e
t:e=c
goto a
g:u= *_i32(a,uint32(l0)+32)
O= *_i32(a,uint32(u))
P=int32(*_u16(a,uint32(O+int32(uint32(f)>>5)&2046)))
k=f
l=u
c=i
n=P+f&63
goto b
d:Z= *_i32(a,uint32(q)+12)
k=f
l=q
c=i
n=Z-1
goto b
h:Q= *_i32(a,uint32(l0)+32)
q=Q
goto d
i:S= *_i32(a,uint32(h)+12)
k=g
l=h
c=x
n=S-2
goto b
j:y=128
goto k
l:C=1
V=int32(*_u16(a,uint32(j+B<<(uint(C)%32)+A<<(uint(C)%32))))
G=V
goto m
n:ad= *_i32(a,uint32(l0)+36)
J=ad+b&65534
ae=int32(*_u8(a,uint32(J)))
if ae&128==0{e=d
goto a
}
af=int32(*_u16(a,uint32(J-2)))
if 256<=uint32(af){goto o
}
e=d
goto a
p:return c
q:return c
u:if uint32(c)<uint32(l2){d=c
goto c
}
goto t
f:ak= *_i32(a,uint32(l0)+36)
if uint32(b)<uint32(r&65535){goto v
}
L=b+H-r
w:N=ak+L&65534
s=int32(*_u16(a,uint32(N)))
if 511<uint32(s){goto u
}
if uint32(s)<256{goto x
}
if s&128==0{goto y
}
al=int32(*_u16(a,uint32(N-2)))
t=base.B2i32(uint32(al)<256)
goto e
r:ai=int32(*_u16(a,uint32(l0)+26))
r=ai
goto f
v:L=b
goto w
x:return c
y:return c
s:return c
}
func Fn35189(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,t,d,i,e,f,j,u,c,k,v,w,x,b,y,o int32
var p,z,l,q,g,h,A,B,C,n,r int32
s= *_i32(a,uint32(l4))
if s<=0{goto e
}
r=0
f:return r
e:if l3<=0{goto a
}
if uint32(l1-3)<4294967292{goto a
}
if uint32(l0-2)<4294967293{goto a
}
if l2&3==0{goto g
}
a: *_i32(a,uint32(l4))=1
return 0
g:if uint32(l3)<=15{goto h
}
t= *_i32(a,uint32(l2))
if t!=1416784179{goto i
}
d=int32(*_u16(a,uint32(l2)+4))
if d&56!=0{goto b
}
i=int32(uint32(d)>>6)&3
if 1<uint32(i){goto b
}
e=d&7
if uint32(e)<3{goto j
}
b: *_i32(a,uint32(l4))=3
return 0
h: *_i32(a,uint32(l4))=3
return 0
i: *_i32(a,uint32(l4))=3
return 0
j:f=0
if base.B2i32(base.B2i32(l1!=e)&base.B2i32(f<=l1)==f)&(base.B2i32(l0==i)|base.B2i32(l0<f))==f{goto k
}
j=int32(*_u16(a,uint32(l2)+6))
u=int32(*_u16(a,uint32(l2)+8))
c=u|d<<4&983040
switch e{case 0:goto l
case 1:goto m
default:k=c
}
c:if uint32(l3)<uint32(k+(j<<1+16)){goto n
}
v=int32(*_u16(a,uint32(l2)+14))
w=int32(*_u16(a,uint32(l2)+12))
x=int32(*_u16(a,uint32(l2)+10))
b=Fn34278(m,40)
a=m.M
y=m.ExcPending
if y!=0{goto o
}
if b==0{goto p
}
*_i64(a,uint32(b))=0
o=0
*_i32(a,uint32(b)+24)=o
*_u8(a,uint32(b)+23)=uint8(e)
*_u8(a,uint32(b)+22)=uint8(i)
p=v<<9
z=int32(uint32(p+3584)>>12)
*_u16(a,uint32(b)+20)=uint16(z)
*_i32(a,uint32(b)+16)=p
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=j
*_u16(a,uint32(b)+28)=uint16(o)
l=d<<8&983040|w
*_i32(a,uint32(b)+32)=l
*_u16(a,uint32(b)+30)=uint16(x)
q=l2+16
*_i32(a,uint32(b))=q
g=q+j<<1
*_i32(a,uint32(b)+4)=g
if uint32(l)<uint32(c){goto q
}
h=c-2
r:switch e-1{case 0:goto s
case 1:goto t
default:}
A=int32(*_u16(a,uint32(g+h<<1)))
n=A
d: *_i32(a,uint32(b)+36)=n
r=b
goto f
k: *_i32(a,uint32(l4))=3
return 0
m:k=c<<2
goto c
l:k=c<<1
goto c
n: *_i32(a,uint32(l4))=3
return 0
o:return 0
p: *_i32(a,uint32(l4))=7
return 0
q:h=l
goto r
t:C=int32(*_u8(a,uint32(h+g)))
n=C
goto d
s:B= *_i32(a,uint32(g+h<<2))
n=B
goto d
}
func Fn35646(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,j,k,f,g,l,b,n,h,c,i,d int32
e=0
if l2!=0{goto b
}
c:d=0
a:return d
b:j= *_i32(a,uint32(l2))
if 0<j{d=e
goto a
}
if l0!=0{goto d
}
i=1
e: *_i32(a,uint32(l2))=i
goto c
d:k= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+88)
if f&-268435456== -536870912{goto f
}
h=0
c=e
g:if l1!=0{goto h
}
i:if c!=0{d=c
goto a
}
i=17
goto e
f:g=f&268435455
if g!=0{goto j
}
b=26272376
k:n= *_i32(a,uint32(b))
h=n
c=b+4
goto g
j:l= *_i32(a,uint32(k+20)+4)
b=l+g<<2
goto k
h: *_i32(a,uint32(l1))=h
goto i
}
func Fn36507(m*base.Module,l0 int32)int32{a:=m.M
var s,e,t,u,v,k,w,b,p,h,x,y,i,z,A,l int32
var f,B,C,d,n,q,D,E,r,F,g,o,G,H,I,J int32
var K,j int32
var c,L,N,O,P int64
s=m.G0
e=s-32
m.G0=e
if l0!=0{goto d
}
k=Fn38022(m,568)
a=m.M
if k==0{j=0
goto a
}
w=255
*_u8(a,uint32(k)+564)=uint8(w)
b=k
p=0
e: *_u8(a,uint32(b))=uint8(p)
h=0
*_i32(a,uint32(b)+488)=h
*_i32(a,uint32(b)+4)=h
x=int32(*_u16(a,uint32(b)+1))
y=x&32768|32
*_u16(a,uint32(b)+1)=uint16(y)
i=b+8
if i!=0{goto f
}
l=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(24)))
f=Fn38022(m,l)
a=m.M
if f==0{goto b
}
B=int32(*_u8(a,uint32(f-4)))
if B&3==0{goto b
}
if l==0{goto b
}
base.MemoryFill(m,f,int32(0),l)
b:if f==0{r=0
goto g
}
C=1
*_u8(a,uint32(f)+17)=uint8(C)
d=f
h:n=0
*_i32(a,uint32(d)+12)=n
q=23360
*_i32(a,uint32(d)+8)=q
*_i32(a,uint32(d)+4)=n
*_i32(a,uint32(d))=q
*_i32(a,uint32(d)+20)=n
D=int32(*_u8(a,uint32(d)+16))
E=D|1
*_u8(a,uint32(d)+16)=uint8(E)
r=d
g:if r==0{goto i
}
c=0
*_i64(a,uint32(b)+472)=c
*_i64(a,uint32(b)+460)=c
g=0
*_i32(a,uint32(b)+480)=g
*_u8(a,uint32(b)+456)=uint8(g)
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+112)=1
*_i64(a,uint32(b)+56)=5
*_i64(a,uint32(b)+64)=285873023222260
*_i32(a,uint32(b)+120)=g
*_i32(a,uint32(b)+104)=g
*_i64(a,uint32(b)+96)= -1
*_i64(a,uint32(b)+88)=2
*_i64(a,uint32(b)+80)=17179869189000
*_i64(a,uint32(b)+72)=c
o=e+12
G= *(*int32)(unsafe.Add(a,_consts[185]))
*_i32(a,uint32(o)+16)=G
L= *(*int64)(unsafe.Add(a,_consts[186]))
*_i64(a,uint32(o)+8)=L
N= *(*int64)(unsafe.Add(a,_consts[187]))
*_i64(a,uint32(o))=N
H= *_i32(a,uint32(e)+28)
*_i32(a,uint32(b)+508)=H
O= *_i64(a,uint32(e)+20)
*_i64(a,uint32(b)+500)=O
P= *_i64(a,uint32(e)+12)
*_i64(a,uint32(b)+492)=P
*_i64(a,uint32(b)+512)=c
*_i64(a,uint32(b)+540)=c
*_i64(a,uint32(b)+520)=c
*_i64(a,uint32(b)+528)=c
*_u8(a,uint32(b)+536)=uint8(g)
*_i64(a,uint32(b)+556)=4294967295
*_i64(a,uint32(b)+548)=4294967297
I=Fn36536(m,b,b+128)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
if I!=0{goto j
}
Fn36508(m,b,1)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
j=h
a:m.G0=e+32
return j
d:t=int32(*_u8(a,uint32(l0)+564))
u=t&254
*_u8(a,uint32(l0)+564)=uint8(u)
v=int32(*_u8(a,uint32(l0)))
b=l0
p=v& -16
goto e
f:z=int32(*_u8(a,uint32(i)+17))
A=z&254
*_u8(a,uint32(i)+17)=uint8(A)
d=i
goto h
i:Fn36508(m,b,1)
a=m.M
F=m.ExcPending
if F==0{j=h
goto a
}
c:return 0
j:j=b
goto a
}
func Fn36589(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,cD,c,cE,aj,be,bf,bg,bh,bi,cF,i,j,ak,al,bj int32
var am,bk,bl,an,k,l,n,ao,ap,aq,o,p,bm,bn,ar,bo int32
var bp,bq,as,at,cG,cH,cI,au,br,bs,bt,cJ,bu,bv,bw,bx int32
var cK,q,r,av,aw,by,ax,bz,bA,ay,s,t,u,v,w,x int32
var y,z,bB,bC,az,bD,bE,bF,aA,aB,cL,cM,cN,b,cO,A int32
var aC,cP,B,C,aD,aE,bG,aF,bH,bI,aG,D,E,F,bJ,bK int32
var bL,G,H,bM,bN,aH,bO,bP,bQ,aI,aJ,cQ,cR,cS,cT,cU int32
var cV,I,aK,cW,J,K,aL,aM,bR,aN,bS,bT,aO,L,N,O int32
var bU,bV,bW,P,Q,bX,bY,aP,bZ,b0,b1,aQ,aR,cX,cY,b2 int32
var cZ,c0,c1,c2,R,aS,c3,S,T,aT,aU,b3,aV,b4,b5,aW int32
var U,V,W,b6,b7,b8,X,Y,b9,ca,aX,cb,cc,cd,aY,aZ int32
var c4,c5,a0,ce,cf,c6,c7,c8,c9,da,db,dc,a1,cg,ch,ci int32
var dd,cj,ck,de,cl,cm,cn,co,df,Z,aa,a2,a3,cp,a4,cq int32
var cr,a5,ab,ac,ad,e,f,g,ae,af,cs,ct,a6,cu,cv,cw int32
var a7,a8,dg,dh,di,a9,dj,dk,ag,ba,cx,dl,dm,ah,dn,do int32
var dp,dq,cy,bb,cz,ai,cA,bc,cB,cC,bd,dr,ds,dt,du,h int32
_,_,_,_,_,_,_,_=cH,cM,cR,cY,c5,db,dh,du
d=0
cD=m.G0
c=cD-32
m.G0=c
cE= *(*int32)(unsafe.Add(a,_consts[29]))
if l0==d{goto v
}
cI= *_i32(a,uint32(l0)+168)
if cI==0{goto w
}
cN=int32(*_u16(a,uint32(l0)))
b=Fn14016(m,cN,6,0)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if b== -1{goto x
}
cS=int32(*_u16(a,uint32(l0)))
if cS==3{goto d
}
cT= *_i32(a,uint32(l0)+152)
if cT==0{goto d
}
*_i32(a,uint32(c))=1
cU=Fn14030(m,b,2147483647,9,c,4)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if 0<=cU{goto d
}
I=9614200
aK=255
if(l1^I)&3!=0{goto y
}
cW=int32(*(*uint8)(unsafe.Add(a,_consts[188])))
if cW==0{L=l1
N=I
O=aK
goto g
}
J=l1
K=I
aL=aK
z:aM= *_i32(a,uint32(K))
bR= -2139062144
if(16843008-aM|aM)&bR!=bR{bU=J
bV=K
bW=aL
goto A
}
*_i32(a,uint32(J))=aM
aN=4
bS=J+aN
bT=K+aN
aO=aL-aN
if 3<uint32(aO){J=bS
K=bT
aL=aO
goto z
}
L=bS
N=bT
O=aO
g:if O==0{aQ=L
aR=N
goto h
}
bU=L
bV=N
bW=O
A:P=bU
Q=bV
bX=bW
B:bY=int32(*_u8(a,uint32(Q)))
*_u8(a,uint32(P))=uint8(bY)
if bY==0{aQ=P
aR=Q
goto h
}
aP=1
bZ=P+aP
b0=Q+aP
b1=bX-aP
if b1!=0{P=bZ
Q=b0
bX=b1
goto B
}
aQ=bZ
aR=b0
h:cX=0
*_u8(a,uint32(aQ))=uint8(cX)
cY=Fn37997(m,aR)
a=m.M
e:di=Fn37997(m,l1)
a=m.M
a9=254-di
if 0<=a9{goto C
}
D:if b== -1{h=d
goto b
}
du=Fn14042(m,b)
a=m.M
h=d
b: *(*int32)(unsafe.Add(a,_consts[29]))=cE
m.G0=c+32
return h
v:aj=9068047
be=255
if(l1^aj)&3!=0{goto E
}
bf=int32(*(*uint8)(unsafe.Add(a,_consts[189])))
*_u8(a,uint32(l1))=uint8(bf)
if bf==0{goto F
}
bg=l1+1
bh=254
bi=9068048
cF=int32(*(*uint8)(unsafe.Add(a,_consts[190])))
if cF==0{k=bg
l=bi
n=bh
goto i
}
i=bg
j=bi
ak=bh
G:al= *_i32(a,uint32(j))
bj= -2139062144
if(16843008-al|al)&bj!=bj{ao=i
ap=j
aq=ak
goto j
}
*_i32(a,uint32(i))=al
am=4
bk=i+am
bl=j+am
an=ak-am
if 3<uint32(an){i=bk
j=bl
ak=an
goto G
}
k=bk
l=bl
n=an
i:if n==0{as=k
at=l
goto k
}
ao=k
ap=l
aq=n
j:o=ao
p=ap
bm=aq
H:bn=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(o))=uint8(bn)
if bn==0{as=o
at=p
goto k
}
ar=1
bo=o+ar
bp=p+ar
bq=bm-ar
if bq!=0{o=bo
p=bp
bm=bq
goto H
}
as=bo
at=bp
k:cG=0
*_u8(a,uint32(as))=uint8(cG)
cH=Fn37997(m,at)
a=m.M
h=d
goto b
E:k=l1
l=aj
n=be
goto i
F:ao=l1
ap=aj
aq=be
goto j
w:au=9026498
br=255
if(l1^au)&3!=0{goto I
}
bs=int32(*(*uint8)(unsafe.Add(a,_consts[191])))
*_u8(a,uint32(l1))=uint8(bs)
if bs==0{goto J
}
bt=l1+1
cJ=9026499
bu=int32(*(*uint8)(unsafe.Add(a,_consts[192])))
*_u8(a,uint32(bt))=uint8(bu)
if bu==0{v=bt
w=cJ
x=254
goto f
}
bv=l1+2
bw=253
bx=9026500
cK=int32(*(*uint8)(unsafe.Add(a,_consts[193])))
if cK==0{s=bv
t=bx
u=bw
goto l
}
q=bv
r=bx
av=bw
K:aw= *_i32(a,uint32(r))
by= -2139062144
if(16843008-aw|aw)&by!=by{v=q
w=r
x=av
goto f
}
*_i32(a,uint32(q))=aw
ax=4
bz=q+ax
bA=r+ax
ay=av-ax
if 3<uint32(ay){q=bz
r=bA
av=ay
goto K
}
s=bz
t=bA
u=ay
l:if u==0{aA=s
aB=t
goto m
}
v=s
w=t
x=u
f:y=v
z=w
bB=x
L:bC=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(y))=uint8(bC)
if bC==0{aA=y
aB=z
goto m
}
az=1
bD=y+az
bE=z+az
bF=bB-az
if bF!=0{y=bD
z=bE
bB=bF
goto L
}
aA=bD
aB=bE
m:cL=0
*_u8(a,uint32(aA))=uint8(cL)
cM=Fn37997(m,aB)
a=m.M
h=d
goto b
I:s=l1
t=au
u=br
goto l
J:v=l1
w=au
x=br
goto f
a:return 0
x:A=9614248
aC=255
if(l1^A)&3!=0{goto M
}
cP=int32(*(*uint8)(unsafe.Add(a,_consts[194])))
if cP==0{D=l1
E=A
F=aC
goto n
}
B=l1
C=A
aD=aC
N:aE= *_i32(a,uint32(C))
bG= -2139062144
if(16843008-aE|aE)&bG!=bG{bJ=B
bK=C
bL=aD
goto O
}
*_i32(a,uint32(B))=aE
aF=4
bH=B+aF
bI=C+aF
aG=aD-aF
if 3<uint32(aG){B=bH
C=bI
aD=aG
goto N
}
D=bH
E=bI
F=aG
n:if F==0{aI=D
aJ=E
goto o
}
bJ=D
bK=E
bL=F
O:G=bJ
H=bK
bM=bL
P:bN=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(G))=uint8(bN)
if bN==0{aI=G
aJ=H
goto o
}
aH=1
bO=G+aH
bP=H+aH
bQ=bM-aH
if bQ!=0{G=bO
H=bP
bM=bQ
goto P
}
aI=bO
aJ=bP
o:cQ=0
*_u8(a,uint32(aI))=uint8(cQ)
cR=Fn37997(m,aJ)
a=m.M
goto e
M:D=l1
E=A
F=aC
goto n
d:b2=l0+168
Q:cZ= *_i32(a,uint32(l0)+128)
c0=Fn14018(m,b,l0,cZ)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if 0<=c0{goto R
}
c2= *(*int32)(unsafe.Add(a,_consts[29]))
if c2==27{goto Q
}
R=9614280
aS=255
if(l1^R)&3!=0{goto S
}
c3=int32(*(*uint8)(unsafe.Add(a,_consts[195])))
if c3==0{U=l1
V=R
W=aS
goto p
}
S=l1
T=R
aT=aS
T:aU= *_i32(a,uint32(T))
b3= -2139062144
if(16843008-aU|aU)&b3!=b3{b6=S
b7=T
b8=aT
goto U
}
*_i32(a,uint32(S))=aU
aV=4
b4=S+aV
b5=T+aV
aW=aT-aV
if 3<uint32(aW){S=b4
T=b5
aT=aW
goto T
}
U=b4
V=b5
W=aW
p:if W==0{aY=U
aZ=V
goto q
}
b6=U
b7=V
b8=W
U:X=b6
Y=b7
b9=b8
V:ca=int32(*_u8(a,uint32(Y)))
*_u8(a,uint32(X))=uint8(ca)
if ca==0{aY=X
aZ=Y
goto q
}
aX=1
cb=X+aX
cc=Y+aX
cd=b9-aX
if cd!=0{X=cb
Y=cc
b9=cd
goto V
}
aY=cb
aZ=cc
q:c4=0
*_u8(a,uint32(aY))=uint8(c4)
c5=Fn37997(m,aZ)
a=m.M
goto e
y:L=l1
N=I
O=aK
goto g
R:a0= *_i32(a,uint32(b2))
ce=8
cf=int32(uint32((a0^base.I32_rotr(a0,int32(16)))&-16711936)>>(uint(ce)%32))^base.I32_rotr(a0,ce)
W:c6=Fn14035(m,b,b2,cf,0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if c6==cf{goto r
}
dc= *(*int32)(unsafe.Add(a,_consts[29]))
if dc==27{goto W
}
a1=9614313
cg=255
if(l1^a1)&3!=0{goto X
}
ch=int32(*(*uint8)(unsafe.Add(a,_consts[196])))
*_u8(a,uint32(l1))=uint8(ch)
if ch==0{goto Y
}
ci=l1+1
dd=9614314
cj=int32(*(*uint8)(unsafe.Add(a,_consts[197])))
*_u8(a,uint32(ci))=uint8(cj)
if cj==0{e=ci
f=dd
g=254
goto c
}
ck=l1+2
de=9614315
cl=int32(*(*uint8)(unsafe.Add(a,_consts[198])))
*_u8(a,uint32(ck))=uint8(cl)
if cl==0{e=ck
f=de
g=253
goto c
}
cm=l1+3
cn=252
co=9614316
df=int32(*(*uint8)(unsafe.Add(a,_consts[199])))
if df==0{ab=cm
ac=co
ad=cn
goto s
}
Z=cm
aa=co
a2=cn
Z:a3= *_i32(a,uint32(aa))
cp= -2139062144
if(16843008-a3|a3)&cp!=cp{e=Z
f=aa
g=a2
goto c
}
*_i32(a,uint32(Z))=a3
a4=4
cq=Z+a4
cr=aa+a4
a5=a2-a4
if 3<uint32(a5){Z=cq
aa=cr
a2=a5
goto Z
}
ab=cq
ac=cr
ad=a5
s:if ad==0{a7=ab
a8=ac
goto t
}
e=ab
f=ac
g=ad
c:ae=e
af=f
cs=g
aa:ct=int32(*_u8(a,uint32(af)))
*_u8(a,uint32(ae))=uint8(ct)
if ct==0{a7=ae
a8=af
goto t
}
a6=1
cu=ae+a6
cv=af+a6
cw=cs-a6
if cw!=0{ae=cu
af=cv
cs=cw
goto aa
}
a7=cu
a8=cv
t:dg=0
*_u8(a,uint32(a7))=uint8(dg)
dh=Fn37997(m,a8)
a=m.M
goto e
S:U=l1
V=R
W=aS
goto p
r:c8=Fn14031(m,b,c,1,0)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if c8<0{goto ab
}
ac:db=Fn14042(m,b)
a=m.M
h=1
goto b
ab:da= *(*int32)(unsafe.Add(a,_consts[29]))
if da==27{goto r
}
goto ac
X:ab=l1
ac=a1
ad=cg
goto s
Y:e=l1
f=a1
g=cg
goto c
C:dj= *(*int32)(unsafe.Add(a,_consts[29]))
dk=0
*_u8(a,uint32(c)+31)=uint8(dk)
ag=dj
ba=c+25
ad:cx=10
dl=base.I32_rem_s(ag,cx)
dm=dl+48
*_u8(a,uint32(ba+5))=uint8(dm)
ah=ba-1
dn=base.I32_div_u_s(ag,cx)
if 9<ag{ag=dn
ba=ah
goto ad
}
do=int32(*(*uint16)(unsafe.Add(a,_consts[200])))
*_u16(a,uint32(ah)+4)=uint16(do)
dp= *(*int32)(unsafe.Add(a,_consts[201]))
*_i32(a,uint32(ah))=dp
dq=Fn37997(m,l1)
a=m.M
cy=dq+l1
if a9==0{bd=cy
goto u
}
bb=ah
cz=a9
ai=cy
ae:cA=int32(*_u8(a,uint32(bb)))
if cA==0{bd=ai
goto u
}
*_u8(a,uint32(ai))=uint8(cA)
bc=1
cB=ai+bc
cC=cz-bc
if cC!=0{bb=bb+bc
cz=cC
ai=cB
goto ae
}
bd=cB
u:dr=0
*_u8(a,uint32(bd))=uint8(dr)
ds=Fn37997(m,l1)
a=m.M
dt=10
*_u16(a,uint32(ds+l1))=uint16(dt)
goto D
}
func Fn36680(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var Z,aa,ab,y,o,e,b,f,h,i,z,p,q,g,ac,ad int32
var ae,af,ag,A,B,c,d,C,ah,D,ai,E,aj,F,ak,G int32
var al,H,am,I,an,J,ao,r,s,t,K,L,N,u,v,O int32
var ap,w,P,Q,R,S,T,U,V,aq,W,ar,X,Y,l,j int32
var k,n,x,as,at int32
_=ad
Z=m.G0
aa=m.G4
if Z-aa<65536{goto d
}
ab=m.G0
m.G0=ab-32
y=Fn37982(m,l2,0,l3)
a=m.M
if y!=0{goto e
}
o=l3
f:if l4!=0{goto g
}
h:if o!=0{goto i
}
x=l1
j:as=0
*_u8(a,uint32(x))=uint8(as)
at=m.G0
m.G0=at+32
return x-l1
d:base.Wasm_trap_unreachable()
for{}
e:o=y-l2
goto f
g: *_i32(a,uint32(l4))=0
goto h
i:e=l2
b=l1
f=o
h=0
k:i=int32(*_i8(a,uint32(e)))
if 0<=i{goto l
}
g=Fn36842(m,l5,e,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=base.B2i32(uint32(f)<uint32(g))
if uint32(f)<uint32(g){goto c
}
if uint32(l5)<=41{goto m
}
A=1
n:if A== -1{goto c
}
if g<=0{l=e
j=b
k=f
n=h
goto b
}
B=g&7
if 8<=uint32(g){goto o
}
L=e
N=b
p:u=L
v=N
O=B
q:ap=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(v))=uint8(ap)
w=1
P=v+w
Q=u+w
R=O-w
if R!=0{u=Q
v=P
O=R
goto q
}
S=Q
T=P
r:l=S
j=T
k=f-g
n=h
b:if k!=0{e=l
b=j
f=k
h=n
goto k
}
x=j
goto j
l:if l6|base.B2i32(i!=92)!=0{goto s
}
z=0
t:if z==0{goto u
}
p=b
v: *_u8(a,uint32(p))=uint8(i)
q=1
l=e+q
j=p+q
k=f-q
n=h
goto b
s:z=base.B2i32(i!=39)
goto t
u: *_u8(a,uint32(b))=uint8(i)
p=b+1
goto v
c:if l4!=0{goto w
}
x:U=0
if h|base.B2i32(l0==U)==U{goto y
}
W=h
z:ar=32
*_u8(a,uint32(b)+1)=uint8(ar)
if l5==6{goto A
}
X= -115
B: *_u8(a,uint32(b))=uint8(X)
Y=1
l=e+Y
j=b+2
k=f-Y
n=W
goto b
a:return 0
m:ae= *_i32(a,uint32(l5*28)+uint32(_consts[202]))
af=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,e,g)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
A=af
goto n
o:c=e
d=b
C=g&2147483640
C:ah=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(d))=uint8(ah)
D=1
ai=int32(*_u8(a,uint32(c+D)))
*_u8(a,uint32(d+D))=uint8(ai)
E=2
aj=int32(*_u8(a,uint32(c+E)))
*_u8(a,uint32(d+E))=uint8(aj)
F=3
ak=int32(*_u8(a,uint32(c+F)))
*_u8(a,uint32(d+F))=uint8(ak)
G=4
al=int32(*_u8(a,uint32(c+G)))
*_u8(a,uint32(d+G))=uint8(al)
H=5
am=int32(*_u8(a,uint32(c+H)))
*_u8(a,uint32(d+H))=uint8(am)
I=6
an=int32(*_u8(a,uint32(c+I)))
*_u8(a,uint32(d+I))=uint8(an)
J=7
ao=int32(*_u8(a,uint32(c+J)))
*_u8(a,uint32(d+J))=uint8(ao)
r=8
s=c+r
t=d+r
K=C-r
if K!=0{c=s
d=t
C=K
goto C
}
if B==0{S=s
T=t
goto r
}
L=s
N=t
goto p
w: *_i32(a,uint32(l4))=1
goto x
y:if uint32(f)<uint32(g){goto D
}
V=8660761
E:Fn36713(m,l0,V,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
W=1
goto z
D:V=8660730
goto E
A:X= -64
goto B
}
func Fn36791(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var P,c,o,b,Q,R,S,T,U,V,W,X,Y,p,q,r int32
var s,t,u,v,w,x,y,Z,aa,ab,ac,ad,ae,h,e,d int32
var af,f,ag,ah,z,A,ai,aj,ak,B,C,al,am,an,D,E int32
var ao,ap,aq,i,j,g,F,k,ar,as,at,l,G,H,au,I int32
var J,K,L,N,O,av,n int32
P=m.G0
c=P-80
m.G0=c
o=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(c)+76)=16777216
b=Fn36851(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b==0{goto f
}
R=Fn36852(m,b,l0,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R<0{goto b
}
T=Fn36853(m,b,l3,l4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T<0{goto b
}
V=Fn36853(m,b,c+76,4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V<0{goto b
}
X=Fn36854(m,b,c,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if 0<=X{goto g
}
b:if b==0{goto h
}
p= *_i32(a,uint32(b)+12)
if p!=0{goto i
}
q= *_i32(a,uint32(b)+8)
if q==1{goto j
}
r=8546690
k:if q==2{goto l
}
s=r
m:t=s
n:u=t
o: *_i32(a,uint32(l7))=u
p:Fn36855(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
n= -1
d:m.G0=c+80
return n
a:return 0
f: *_i32(a,uint32(l7))=8402340
n= -1
goto d
g:v=0
w=base.B2i32(l2==v)
if w==v{goto q
}
r:if 2<=l5{goto s
}
t:Fn36855(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
n=0
goto d
h:u=8402340
goto o
i:t=p
goto n
j:r=8795351
goto k
l:s=8911985
goto m
q:base.MemoryCopy(m,l6,c,l2)
goto r
c:if b==0{goto u
}
I= *_i32(a,uint32(b)+12)
if I!=0{goto v
}
J= *_i32(a,uint32(b)+8)
if J==1{goto w
}
K=8546690
x:if J==2{goto y
}
L=K
z:N=L
A:O=N
B: *_i32(a,uint32(l7))=O
goto p
s:x=l2&3
y=1
C:Z=Fn36852(m,b,l0,o)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z<0{goto c
}
ab=Fn36853(m,b,c,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab<0{goto c
}
ad=Fn36854(m,b,c+32,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad<0{goto c
}
if l2<=0{goto e
}
h=0
if base.B2i32(uint32(l2)<4)==h{goto D
}
j=h
E:g=j+l6
F=x
k=c+32+j
F:ar=int32(*_u8(a,uint32(g)))
as=int32(*_u8(a,uint32(k)))
at=ar^as
*_u8(a,uint32(g))=uint8(at)
l=1
G=F-l
if G!=0{g=g+l
F=G
k=k+l
goto F
}
e:if w==0{goto G
}
H:H=y+1
if H!=l5{y=H
goto C
}
goto t
D:e=h
I:d=e+l6
af=int32(*_u8(a,uint32(d)))
f=c+32+e
ag=int32(*_u8(a,uint32(f)))
ah=af^ag
*_u8(a,uint32(d))=uint8(ah)
z=1
A=d+z
ai=int32(*_u8(a,uint32(A)))
aj=int32(*_u8(a,uint32(f+z)))
ak=ai^aj
*_u8(a,uint32(A))=uint8(ak)
B=2
C=d+B
al=int32(*_u8(a,uint32(C)))
am=int32(*_u8(a,uint32(f+B)))
an=al^am
*_u8(a,uint32(C))=uint8(an)
D=3
E=d+D
ao=int32(*_u8(a,uint32(E)))
ap=int32(*_u8(a,uint32(f+D)))
aq=ao^ap
*_u8(a,uint32(E))=uint8(aq)
i=e+4
if l2&2147483644!=i{e=i
goto I
}
if x==0{goto e
}
j=i
goto E
G:base.MemoryCopy(m,c,c+32,l2)
goto H
u:O=8402340
goto B
v:N=I
goto A
w:K=8795351
goto x
y:L=8911985
goto z
}
func Fn37569(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var F,G,H,b,n,I,J,K,f,L,N,O,P,Q,R,c int32
var o,p,S,T,U,V,q,r,s,W,t,X,g,u,h,v int32
var d,w,x,Y,Z,aa,ab,ac,ad,ae,i,y,af,ag,j,z int32
var A,B,C,k,l,D,ah,ai,aj,ak,al,E,am,e int32
F=m.G0
G=m.G4
if F-G<65536{goto h
}
H=m.G0
b=H-16
m.G0=b
n=l0+20
i:I= *_i32(a,uint32(l6))
if uint32(l7)<=uint32(I){goto j
}
if l8!=0{goto c
}
J= *_i32(a,uint32(l3))
if uint32(J)<uint32(l4){goto c
}
e=0
a:m.G0=b+16
return e
h:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(l0)+100)=0
e=E
goto a
j:e=0
goto a
c:K= *_i32(a,uint32(l0)+100)
if K!=0{goto d
}
f= *_i32(a,uint32(l0)+40)
L= *_i32(a,uint32(l0)+48)
if uint32(f)<uint32(L){goto d
}
N= *_i32(a,uint32(l0)+24)
O= *_i32(a,uint32(l0)+32)
if uint32(f)<uint32(N-O){goto l
}
Q= *_i32(a,uint32(l0)+52)
R= *_i32(a,uint32(l0)+28)
c=(f-R)& -16
o=Q-c
if o!=0{goto m
}
n:S= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=S+c
T= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=T-c
U= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=U-c
V= *_i32(a,uint32(l0)+52)
q=V-c
*_i32(a,uint32(l0)+52)=q
r=q
o: *_i32(a,uint32(b)+12)=r
s= *_i32(a,uint32(l0)+132)
if s==0{goto p
}
aa= *_i32(a,uint32(l0)+112)
ab= *_i32(a,uint32(l0)+20)
ac= *_i32(a,uint32(l0)+24)
ad=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,aa,l1,l2,l3,l4,ab,b+12,ac,l8)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
i=ad
q:y= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+52)=y
af= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(y+af))=0
if i!=1{j=i
goto e
}
*_i32(a,uint32(l0)+100)=l8
ag= *_i32(a,uint32(l0)+52)
B=0
C=ag
r: *_i32(a,uint32(l0)+48)=C
k=B
s:l= *_i32(a,uint32(l0)+56)
if l==0{goto f
}
D= *_i32(a,uint32(l0)+40)
ah= *_i32(a,uint32(l0)+48)
if uint32(ah)<=uint32(D){goto f
}
*_i32(a,uint32(l0)+56)=0
*_i32(a,uint32(l0)+40)=D-l
ai= *_i32(a,uint32(l0)+64)
m.T0[ai].(func(*base.Module,int32,int32))(m,n,l)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
f:if k!=0{e=k
goto a
}
d:ak= *_i32(a,uint32(l0))
al= *_i32(a,uint32(l0)+4)
E=m.T0[al].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ak,n,l5,l6,l7)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if E==0{goto i
}
goto k
l:P= *_i32(a,uint32(l0)+52)
r=P
goto o
m:p= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,p,c+p,o)
goto n
e:z= *_i32(a,uint32(l0)+52)
A= *_i32(a,uint32(l0)+32)
if uint32(z)<=uint32(A){k=j
goto s
}
B=j
C=z-A
goto r
p:W= *_i32(a,uint32(l0)+20)
t=b+12
X= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l3))
u=l4-g
h= *_i32(a,uint32(t))
v=X-h
if uint32(u)<uint32(v){goto t
}
d=v
u:if d==0{goto g
}
if d==0{goto g
}
base.MemoryCopy(m,h+W,l2+g,d)
g: *_i32(a,uint32(t))=h+d
*_i32(a,uint32(l3))=d+g
if l8==0{goto v
}
Z= *_i32(a,uint32(l3))
i=base.B2i32(Z==l4)
goto q
t:d=u
goto u
v:w= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+52)=w
x=0
Y= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(w+Y))=x
j=x
goto e
b:return 0
}
func Fn37897(m*base.Module,l0 float32)float32{var h,c,n,i,b,o int32
var p,f,g,q,a,j,r,e,s,t,u,d,v,w,k,x float32
var y,z,l float32
h=base.I32_reinterpret_f32(l0)
c=h&2147483647
if 1100331076<=uint32(c){goto d
}
if uint32(c)<1051816473{goto e
}
if 1065686417<uint32(c){goto a
}
if 0<=h{goto f
}
i= -1
f=float32(-9.058001e-06)
g=base.F32_add(l0,float32(0.6931381))
b:q=base.F32_sub(g,f)
a=q
b=i
j=base.F32_sub(base.F32_sub(g,q),f)
g:r=base.F32_mul(a,float32(0.5))
e=base.F32_mul(a,r)
s=base.F32_add(base.F32_mul(e,base.F32_add(base.F32_mul(e,float32(0.001580717)),float32(-0.033333212))),float32(1))
t=base.F32_sub(float32(3),base.F32_mul(s,r))
u=base.F32_mul(e,base.F32_div(base.F32_sub(s,t),base.F32_sub(float32(6),base.F32_mul(a,t))))
if b==0{goto h
}
d=base.F32_sub(base.F32_sub(base.F32_mul(a,base.F32_sub(u,j)),j),e)
switch b+1{case 0:goto i
default:case 2:goto j
}
o=b<<23
w=base.F32_reinterpret_i32(o+1065353216)
if 57<=uint32(b){goto k
}
y=base.F32_reinterpret_i32(1065353216-o)
if uint32(b)<=22{goto l
}
z=base.F32_add(base.F32_sub(a,base.F32_add(d,y)),float32(1))
m:l=base.F32_mul(z,w)
c:return l
e:if uint32(c)<855638016{l=l0
goto c
}
a=l0
b=0
j=float32(0)
goto g
a:n=base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(l0,float32(1.442695)),base.F32_copysign(float32(0.5),l0)))
p=base.F32_convert_i32_s(n)
i=n
f=base.F32_mul(p,float32(9.058001e-06))
g=base.F32_add(l0,base.F32_mul(p,float32(-0.6931381)))
goto b
d:if 2139095040<uint32(c){l=l0
goto c
}
if h<0{goto n
}
if uint32(c)<1118925336{goto a
}
return base.F32_mul(l0,float32(1.7014118e+38))
n:return float32(-1)
f:i=1
f=float32(9.058001e-06)
g=base.F32_add(l0,float32(-0.6931381))
goto b
h:return base.F32_sub(a,base.F32_sub(base.F32_mul(a,u),e))
j:if base.F32_lt(a,float32(-0.25))!=0{goto o
}
v=base.F32_sub(a,d)
return base.F32_add(base.F32_add(v,v),float32(1))
i:return base.F32_add(base.F32_mul(base.F32_sub(a,d),float32(0.5)),float32(-0.5))
o:return base.F32_mul(base.F32_sub(d,base.F32_add(a,float32(0.5))),float32(-2))
k:k=base.F32_add(base.F32_sub(a,d),float32(1))
if b==128{goto p
}
x=base.F32_mul(k,w)
q:return base.F32_add(x,float32(-1))
p:x=base.F32_mul(base.F32_add(k,k),float32(1.7014118e+38))
goto q
l:z=base.F32_add(base.F32_sub(float32(1),y),base.F32_sub(a,d))
goto m
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
