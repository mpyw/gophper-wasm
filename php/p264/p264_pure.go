//go:build !arm64 && !amd64

package p264
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p263"
"math"
"unsafe"
)
func Fn151(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,f,g,c,h,i int32
if l2!=0{goto b
}
b=Fn11444(m)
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
*_i32(a,uint32(b)+64)=9853072
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=c
*_i32(a,uint32(b)+88)=0
i= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+96)=i-32
return b
b:d=0
Fn13876(m,d,8989971,d)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn275(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,c,g,h,i,j,k,l,d,n,o,p,q int32
_=k
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
c=b-16
g= *_i32(a,uint32(c))
if g==0{goto c
}
j= *(*int32)(unsafe.Add(a,_consts[0]))
k=Fn11547(m,l1,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d= *_i32(a,uint32(l1))
n= *_i32(a,uint32(c))
o=Fn374(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=1
*_u8(a,uint32(d-8))=uint8(q)
*_i32(a,uint32(d-16))=o
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
c:h= *_i32(a,uint32(b)+16)
Fn195(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
}
func Fn360(m*base.Module,l0 int64,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,x,f,c,p,d,y,z,A,B,i,j,k,l,C,n int32
var e,q,D,E,F,G,H,I,J,K,L,r,b,N,O,s int32
var g int32
var t,P,u,v,o,Q,w,R int64
_=C
h=0
x=m.G0
f=x-16
m.G0=f
if l1==h{g=h
goto b
}
c=f+8
p=0
t= *_i64(a,uint32(l1)+56)
if t!=0{goto d
}
e:y= *_i32(a,uint32(l1)+140)
if y!=0{goto f
}
P= *_i64(a,uint32(l1)+64)
if P!=1{r=0
goto c
}
*_i64(a,uint32(c))=int64(-9223372036854775807-1)
A= *_i32(a,uint32(l1)+88)
b=A
a:if b==0{g=h
goto b
}
if l2!=0{goto g
}
h:if l4!=0{goto i
}
j:s=1
if l3==0{g=s
goto b
}
R= *_i64(a,uint32(f)+8)
*_i64(a,uint32(l3))=R
g=s
b:m.G0=f+16
return g
c:b=r
goto a
k:u= *_i64(a,uint32(d))
if l0<u{goto l
}
i=base.I32_wrap_i64(t)-1
v= *_i64(a,uint32(d+i<<3))
if l0<v{goto m
}
G= *_i32(a,uint32(l1)+140)
if G!=0{goto n
}
*_i64(a,uint32(c))=v
I= *_i32(a,uint32(l1)+88)
J= *_i32(a,uint32(l1)+84)
K= *_i32(a,uint32(l1)+56)
L=int32(*_u8(a,uint32(J+K-1)))
r=I+L*20
goto c
d:d= *_i32(a,uint32(l1)+80)
if d!=0{goto k
}
goto e
f: *_i64(a,uint32(c))=int64(-9223372036854775807-1)
z=Fn366(m,l1,l0,0)
a=m.M
b=z
goto a
l: *_i64(a,uint32(c))=int64(-9223372036854775807-1)
B= *_i32(a,uint32(l1)+88)
b=B
goto a
m:if 2<=uint32(i){goto o
}
q=p
w=u
p: *_i64(a,uint32(c))=w
D= *_i32(a,uint32(l1)+88)
E= *_i32(a,uint32(l1)+84)
F=int32(*_u8(a,uint32(E+q)))
b=D+F*20
goto a
o:j=p
k=i
q:l=int32(uint32(j+k)>>1)
o= *_i64(a,uint32(d+l<<3))
C=base.B2i32(l0<o)
if l0<o{goto r
}
n=k
s:if l0<o{goto t
}
e=l
u:if 1<uint32(n-e){j=e
k=n
goto q
}
Q= *_i64(a,uint32(d+e<<3))
q=e
w=Q
goto p
r:n=l
goto s
t:e=j
goto u
n:H=Fn366(m,l1,l0,c)
a=m.M
b=H
goto a
g:N= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=N
goto h
i:O= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l4))=O
goto j
}
func Fn380(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var a,b,c float64
a=base.F64_div(base.F64_convert_i32_s(l3),float64(3.6e+09))
b=base.F64_div(base.F64_convert_i32_s(l2),float64(3600))
c=base.F64_div(base.F64_convert_i32_s(l1),float64(60))
if 0<=l0{*(*float64)(unsafe.Add(d,uint32(l4)))=base.F64_add(base.F64_add(base.F64_add(c,base.F64_convert_i32_u(l0)),b),a)
return
}
*(*float64)(unsafe.Add(d,uint32(l4)))=base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(l0),c),b),a)
return
}
func Fn427(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
if l1!=0{b= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(l1)+8)=b
c= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(l1)+4)=c
d= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(l1))=d
}else{}
if l0!=0{e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0)+8)
*(*int32)(unsafe.Add(a,_consts[1]))=g
*(*int32)(unsafe.Add(a,_consts[2]))=f
*(*int32)(unsafe.Add(a,_consts[3]))=e
}else{}
return
}
func Fn453(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,j,d,k,l,f,n,g,h,i,o int32
_=k
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
d=l2
b:k=Fn13743(m,l0,d,0)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
f= *_i32(a,uint32(l0))
n= *_i32(a,uint32(f)+16)
g=d
h=f
i=n
d:if l2!=0{goto e
}
f:o= *_i32(a,uint32(l0))
*_i32(a,uint32(o)+16)=g
return l2
a:e= *_i32(a,uint32(b)+16)
c=e+l2
j= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(j){g=c
h=b
i=e
goto d
}
d=c
goto b
c:return 0
e:base.MemoryCopy(m,h+i+20,l1,l2)
goto f
}
func Fn476(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h,i,j,k,l int32
_=h
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
b=f-8
c= *_i32(a,uint32(b))
if c==0{goto b
}
j= *_i32(a,uint32(c)+744)
if base.B2i32(j!=0)==0{goto c
}
k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+748)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(l)
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
d:return
b:g= *(*int32)(unsafe.Add(a,_consts[4]))
h=Fn11970(m,g,9019099,0)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
return
c: *_i32(a,uint32(l1)+8)=1
return
}
func Fn581(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,at,H,au,h,d,I,J,K,i,L,N,j,k int32
var O,P,l,n,Q,o,p,R,q,r,S,T,U,V,W,X int32
var Y,Z,av,s,aa,ab,t,ac,u,v,ad,w,x,ae,y,z int32
var af,ag,A,B,b,aw,C,ah,D,E,ai,aj,ak,ax,al,F int32
var c,G,am,an,ay,az,ao,ap,aq,ar,as,aA,aB,aC int32
if l1!=0{goto d
}
e:return
d:e=0
f= *_i32(a,uint32(l1)+4)
g=f-1
at=int32(*_u8(a,uint32(l1)+16))
if at&4!=0{goto f
}
if f==0{goto g
}
av= *_i32(a,uint32(l1))
s= *_i32(a,uint32(av+g<<2))
aa=0
ab=16
t=int32(uint32(s)>>(uint(ab)%32))
if t!=0{goto h
}
ac=aa
i:if t!=0{goto j
}
u=s
k:v=int32(uint32(u)>>8)
if v!=0{goto l
}
ad=0
m:if v!=0{goto n
}
w=u
o:x=int32(uint32(w)>>4)
if x!=0{goto p
}
ae=0
q:if x!=0{goto r
}
y=w
s:z=int32(uint32(y)>>2)
if z!=0{goto t
}
af=0
u:if z!=0{goto v
}
ag=y
w:A=g<<5|base.B2i32(s!=aa)|ac|ad|ae|af+base.B2i32(1<uint32(ag))
b:B=base.I32_div_s(A+7,int32(8))
b=Fn11462(m,(B+28)&-8)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
*_i32(a,uint32(b)+16)=B
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
C=b+20
ah=0
D=Fn17304(m,l1)
a=m.M
E=base.I32_div_s(D+7,int32(8))
ai= *_i32(a,uint32(l1)+8)
if ai==ah{goto x
}
if uint32(D+14)<15{goto a
}
aj=1
ak=0
ax= *_i32(a,uint32(l1)+4)
al=2
F=ak-ax<<(uint(al)%32)
c=ak
G=E
am=ah
y:an=31
ay= *_i32(a,uint32(l1))
az= *_i32(a,uint32(ay+c&-4))
ao=255
ap=F>>(uint(an)%32)&int32(uint32(az)>>(uint(c<<3)%32))&ao
aq=ap+am
*_u8(a,uint32(G+(C-aj)))=uint8(aq)
ar=1
as=G-ar
if as!=0{F=F+ar
c=int32(uint32(c+(aj-ai<<(uint(al)%32)))>>(uint(an)%32))+c
G=as
am=base.B2i32(uint32(aq&ao)<uint32(ap))
goto y
}
a:aA=0
*_u8(a,uint32(C+B))=uint8(aA)
aB=Fn37997(m,l2)
a=m.M
Fn11554(m,l0,l2,aB,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto c
}
goto e
f:H= *_i32(a,uint32(l1)+8)
if 0<H{goto z
}
Y=e
A:if f!=0{goto B
}
Z=0
C:A=Z
goto b
z:au= *_i32(a,uint32(l1))
h=au
d=g
I=e
J=H
K=e
D:if d!=0{goto E
}
i= -1
F:L=0
N=16
j= *_i32(a,uint32(h))
k=int32(uint32(j)>>(uint(N)%32))
if k!=0{goto G
}
O=L
H:P=0
if k!=0{goto I
}
l=j
J:n=int32(uint32(l)>>8)
if n!=0{goto K
}
Q=P
L:if n!=0{goto M
}
o=l
N:p=int32(uint32(o)>>4)
if p!=0{goto O
}
R=0
P:if p!=0{goto Q
}
q=o
R:r=int32(uint32(q)>>2)
if r!=0{goto S
}
S=0
T:if r!=0{goto U
}
T=q
V:if d!=0{goto W
}
U=O|base.B2i32(j!=P)|Q|R|S+base.B2i32(1<uint32(T))
X:V=(i^-1)&32+I+U
W=1
X=J-W
if X!=0{h=h+4
d=d-W
I=V
J=X
K=i
goto D
}
Y=V
goto A
E:i=K
goto F
G:O=N
goto H
I:l=k
goto J
K:Q=8
goto L
M:o=n
goto N
O:R=4
goto P
Q:q=p
goto R
S:S=2
goto T
U:T=r
goto V
W:U=L
goto X
B:Z=Y
goto C
g:A=0
goto b
h:ac=ab
goto i
j:u=t
goto k
l:ad=8
goto m
n:w=v
goto o
p:ae=4
goto q
r:y=x
goto s
t:af=2
goto u
v:ag=z
goto w
c:return
x:if uint32(D+14)<15{goto a
}
if E==0{goto a
}
base.MemoryFill(m,C,int32(0),E)
goto a
goto a
}
func Fn834(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
var j int64
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
e= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=b+12
f=Fn11538(m,d,9242667,b)
a=m.M
g=m.ExcPending
if g!=0{return
}
if f==0{h= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(h))
j=int64(*_i32(a,uint32(i-28)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=j
}else{}
m.G0=b+16
return
}
func Fn835(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
var j int64
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
e= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=b+12
f=Fn11538(m,d,9242667,b)
a=m.M
g=m.ExcPending
if g!=0{return
}
if f==0{h= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(h))
j=int64(*_u32(a,uint32(i-80)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=j
}else{}
m.G0=b+16
return
}
func Fn856(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var j,e,a,f,k,g,b,c,l,n,h,i int32
j= *(*int32)(unsafe.Add(d,uint32(l0)+4))
e=l1
a=l2
f=0
b:k= *(*int32)(unsafe.Add(d,uint32(j)))
g=2147483647
if uint32(g)<=uint32(a){goto c
}
b=a
d:c=Fn15033(m,k,e,b)
d=m.M
l=m.ExcPending
if l!=0{goto a
}
if c<0{goto e
}
h=f+c
i=a-b
if i!=0{e=e+c
a=i
f=h
goto b
}
return h
c:b=g
goto d
a:return 0
e:Fn857(m,l0,b,8889987)
d=m.M
n=m.ExcPending
if n!=0{goto a
}
return c
}
func Fn944(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,h,c,i,j,k,d,l,e int32
var n int64
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
h=int32(*_u16(a,uint32(b-96)))
if h==0{goto b
}
j= *_i32(a,uint32(b-68))
k= *_i32(a,uint32(j)+8)
if k!=0{goto c
}
d:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
b:c=0
Fn13876(m,c,8641966,c)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
return
c:d=b-60
l= *_i32(a,uint32(d))
*_i32(a,uint32(d))=l+1
e=b-40
n= *_i64(a,uint32(e))
*_i64(a,uint32(e))=n+1
goto d
}
func Fn1069(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,c,h,i,d,j,e,k,l,n,o,p int32
_=k
b= *_i32(a,uint32(l0)+4)
if l1!=0{goto c
}
d:c= *_i32(a,uint32(b)+4)
if c==0{goto b
}
h= *(*int32)(unsafe.Add(a,_consts[6]))
i= *(*int32)(unsafe.Add(a,_consts[7]))
d=Fn13503(m,c,0,h,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d!=0{goto e
}
n= *_i32(a,uint32(b)+4)
Fn13499(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:Fn11415(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return-1
c:f= *_i32(a,uint32(b))
Fn15069(m,f)
a=m.M
g=m.ExcPending
if g==0{goto d
}
a:return 0
e:if l1!=0{goto f
}
e=7
g:k=Fn11207(m,d,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
f:e=3
goto g
}
func Fn1161(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,c,e,f,g,h,i,j,k int32
_=g
d=m.G0
b=d-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[8]))
if c==0{goto a
}
e=int32(*_u8(a,uint32(c)))
if e==0{goto a
}
f= *_i32(a,uint32(l0))
*_i32(a,uint32(b))= -1025
g=Fn25061(m,f,181,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
a:i= *_i32(a,uint32(l1)+16)
j=Fn1157(m,l0,10002,l1+20,i)
a=m.M
k=m.ExcPending
if k==0{m.G0=b+16
return j
}
b:return 0
}
func Fn1243(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,f,g,h,c,i,d int32
var j int64
e=m.G0
a=e-32
m.G0=a
f= *(*int32)(unsafe.Add(b,uint32(l0)))
*(*int32)(unsafe.Add(b,uint32(a)+24))=l1+20
g= *(*int32)(unsafe.Add(b,uint32(l1)+16))
*(*int32)(unsafe.Add(b,uint32(a)+28))=g
j= *(*int64)(unsafe.Add(b,uint32(a)+24))
*(*int64)(unsafe.Add(b,uint32(a)+8))=j
Fn1292(m,a+16,f,a+8)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(a)+16))
if c!=0{goto b
}
d= -1
c:m.G0=a+32
return d
a:return 0
b:Fn11415(m,c)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
goto c
}
func Fn1530(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,f,g,h,e,i,c,j,k,l,n int32
_=k
d= *_i32(a,uint32(l0)+12)
if d==0{goto b
}
b=d
d:f= *_i32(a,uint32(b)+4)
if f==1{goto e
}
f:e= *_i32(a,uint32(b)+24)
if e!=0{b=e
goto d
}
b:return
g:Fn15401(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c:c= *_i32(a,uint32(b)+12)
if c!=0{goto h
}
Fn15359(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
e:g= *_i32(a,uint32(b)+8)
h=Fn37990(m,g,l1)
a=m.M
if h==0{goto g
}
goto f
a:return
h:Fn15401(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn15399(m,l0,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto c
goto c
}
func Fn1541(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,j,d,k,l,f,n,g,h,i,o int32
_=k
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
d=l2
b:k=Fn13743(m,l0,d,0)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
f= *_i32(a,uint32(l0))
n= *_i32(a,uint32(f)+16)
g=d
h=f
i=n
d:if l2!=0{goto e
}
f:o= *_i32(a,uint32(l0))
*_i32(a,uint32(o)+16)=g
return 0
a:e= *_i32(a,uint32(b)+16)
c=e+l2
j= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(j){g=c
h=b
i=e
goto d
}
d=c
goto b
c:return 0
e:base.MemoryCopy(m,h+i+20,l1,l2)
goto f
}
func Fn1586(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,e,b,j,k,f,c,g,d,h,l int32
Fn1587(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e= *_i32(a,uint32(l1)+12)
if e==0{goto b
}
b=e
c:Fn1587(m,l0,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b)+4)
if k==1{goto e
}
d:c=b
f:g= *_i32(a,uint32(c)+24)
if g!=0{b=g
goto c
}
d= *_i32(a,uint32(c)+20)
if d==l1{goto b
}
if d!=0{c=d
goto f
}
h=0
Fn13876(m,h,9479599,h)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:return
a:return
e:f= *_i32(a,uint32(b)+12)
if f!=0{b=f
goto c
}
goto d
goto d
}
func Fn1691(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var g,c,o,p,h,q,i,r,j,k,d,s,l,e,b,f int32
var t,n,u int32
var v,w int64
g=0
c= *_i32(a,uint32(l0)+16)
o=int32(*_u8(a,uint32(c)+8))
if o&4!=0{goto d
}
i= *_i32(a,uint32(c)+16)
r= *_i32(a,uint32(c)+12)
j= *_i32(a,uint32(i+(r|base.I32_wrap_i64(l1))<<2))
if j== -1{e=g
goto a
}
k=j
e:d=k+i
w= *_i64(a,uint32(d)+16)
if w!=l1{goto b
}
s= *_i32(a,uint32(d)+24)
if s!=0{goto b
}
b=d
c:if b!=0{goto f
}
*_i32(a,uint32(l2)+8)=1
g:return
a:b=e
goto c
d:v=int64(*_u32(a,uint32(c)+20))
if uint64(l1)<uint64(v){goto h
}
i:b=0
goto c
h:p= *_i32(a,uint32(c)+16)
h=p+base.I32_wrap_i64(l1)<<4
q=int32(*_u8(a,uint32(h)+8))
if q!=0{e=h
goto a
}
goto i
j:e=g
goto a
b:l= *_i32(a,uint32(d)+12)
if l!= -1{k=l
goto e
}
goto j
f:f= *_i32(a,uint32(b))
t= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l2)+8)=n
*_i32(a,uint32(l2)+4)=t
*_i32(a,uint32(l2))=f
if n&65280==0{goto g
}
u= *_i32(a,uint32(f))
*_i32(a,uint32(f))=u+1
return
}
func Fn1739(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,b,e,f,t,l,g,n,c,d,o,u,v,p,h,q int32
var i,j,w,x,y,z int32
var r,A,B,k,C int64
_=A
s=m.G0
b=s-16
m.G0=b
e= *_i32(a,uint32(l0-8))
if e==0{goto b
}
r= *_i64(a,uint32(l1)+8)
if r==0{goto f
}
k=r
g:f= *_i32(a,uint32(e)+16)
t= *_i32(a,uint32(e)+12)
l= *_i32(a,uint32(f+(t|base.I32_wrap_i64(k))<<2))
if l== -1{goto h
}
g=l+f
n= *_i32(a,uint32(g)+24)
if n==l1{i=g
goto c
}
c=g
d=n
i:C= *_i64(a,uint32(c)+16)
if C!=k{goto a
}
if d==0{goto a
}
o= *_i32(a,uint32(d)+16)
u= *_i32(a,uint32(l1)+16)
if o!=u{goto a
}
v=Fn37983(m,d+20,l1+20,o)
a=m.M
if v==0{i=c
goto c
}
a:p= *_i32(a,uint32(c)+12)
if p== -1{goto j
}
h=p+f
q= *_i32(a,uint32(h)+24)
if q!=l1{c=h
d=q
goto i
}
i=h
c:j=i
d:if j==0{goto b
}
w= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=x
Fn13876(m,0,9200381,b)
a=m.M
y=m.ExcPending
if y!=0{goto e
}
k:m.G0=b+16
return
b:Fn13569(m,l0,l1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto e
}
goto k
f:A=Fn13772(m,l1)
a=m.M
B= *_i64(a,uint32(l1)+8)
k=B
goto g
h:j=0
goto d
j:j=0
goto d
e:return
}
func Fn1779(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,q,r,s,h,t,b,c,u,i,j,f,k,v,d,l int32
var n,w,o,p,e int32
if l4==0{e=14
goto b
}
g=Fn15347(m,l0,l2)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
*_i32(a,uint32(l1))=g
if g!=0{goto d
}
r=Fn15578(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
*_i32(a,uint32(l1))=r
if l3!=0{goto d
}
h=0
t= *_i32(a,uint32(l2))
if t==h{e=h
goto b
}
d:if l0==0{goto e
}
b=1
c=Fn15204(m,l0,-1,b)
a=m.M
if c==0{d=b
goto a
}
if l0==c{d=b
goto a
}
u=int32(*_u8(a,uint32(c)))
if u==58{goto f
}
k=c
g:v=int32(*_u8(a,uint32(k)))
d=base.B2i32(v&255!=0)
a:l=d
h:if l!=0{e=14
goto b
}
n=0
w= *_i32(a,uint32(l2))
if w!=0{goto i
}
o=n
j:if l3!=0{goto k
}
p=o
l:e=p
b:return e
c:return 0
e:l= -1
goto h
f:i=1
j=c+i
f=Fn15204(m,j,-1,i)
a=m.M
if f==0{d=b
goto a
}
if j==f{d=b
goto a
}
k=f
goto g
i:o=14
goto j
k:p=n
goto l
}
func Fn1965(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var r,b,c,d,j,i,e,s,k,l,f,g,t,n,o,h int32
var u,v,p,w int32
var q int64
r=m.G0
b=r-16
m.G0=b
c= *_i32(a,uint32(l0))
d=base.I32_wrap_i64(l1)
j= *_i32(a,uint32(c)+12)
if uint32(j)<=uint32(d){goto a
}
i= *_i32(a,uint32(c)+8)
if i!=j{goto c
}
d:s= *_i32(a,uint32(c))
h=s+d<<5
b:if h==0{goto e
}
f:m.G0=b+16
return h
a:h=0
goto b
g:if uint32(i)<=uint32(e){goto a
}
k= *_i32(a,uint32(c))
l=5
f=k+e<<(uint(l)%32)
g=e
h:t=int32(*_u8(a,uint32(f+8)))
if t!=0{goto i
}
n=g
j:o=f+32
if uint32(o)<uint32(k+i<<(uint(l)%32)){f=o
g=n
goto h
}
goto a
c:e= *_i32(a,uint32(c)+20)
if uint32(e)<=uint32(d){goto g
}
goto d
i:if d!=g{n=g+1
goto j
}
h=f
goto b
e:u= *_i32(a,uint32(l0))
q=int64(*_u32(a,uint32(u)+12))
*_i64(a,uint32(b))=l1
*_i64(a,uint32(b)+8)=q-1
v= *(*int32)(unsafe.Add(a,_consts[9]))
if q==0{goto k
}
p=9012659
l:Fn1920(m,v,p,b)
a=m.M
w=m.ExcPending
if w!=0{goto m
}
goto f
k:p=9012897
goto l
m:return 0
}
func Fn1979(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,h,d,i,e,f,b,j,k,l,g int32
_=k
c= *_i32(a,uint32(l0))
h= *_i32(a,uint32(c)+12)
d=Fn13257(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
e= *_i32(a,uint32(c)+8)
if e!=0{goto c
}
d:return
a:return
c:f= *_i32(a,uint32(c))
b=f
e:j=int32(*_u8(a,uint32(b+8)))
if j!=0{goto f
}
b:g=b+32
if uint32(g)<uint32(f+e<<5){b=g
goto e
}
goto d
f:k=Fn11573(m,d,b,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn1994(m*base.Module,l0 int32)int32{a:=m.M
var f,c,d,g,h,b,i,e,j,k int32
f= *_i32(a,uint32(l0)+40)
c=1
*_i32(a,uint32(l0)+40)=f+c
d= *(*int32)(unsafe.Add(a,_consts[10]))
g= *_i32(a,uint32(d)+24)
h= *_i32(a,uint32(d)+16)
b=Fn11462(m,(g-int32(uint32(h^-1)>>30)&c)<<4+56)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i64(a,uint32(b))=0
e=b+8
j= *(*int32)(unsafe.Add(a,_consts[10]))
Fn13598(m,e,j)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+28)=27974632
return e
}
a:return 0
}
func Fn2033(m*base.Module,l0 int32){a:=m.M
var f,e,b,l,g,h,i,c,n,j,k,d int32
f=0
*_i32(a,uint32(l0)+80)=f
e= *_i32(a,uint32(l0)+88)
b= *_i32(a,uint32(e))
l= *_i32(a,uint32(e)+12)
if l==f{d=b
goto a
}
g= *_i32(a,uint32(e)+16)
if g==0{d=b
goto a
}
h=g<<5
i=h
c=b
b:n=int32(*_u8(a,uint32(c+8)))
if n!=0{d=c
goto a
}
j=32
k=i-j
if k!=0{i=k
c=c+j
goto b
}
d=b+h
a: *_i32(a,uint32(l0)+84)=d
return
}
func Fn2102(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k int32
var l int64
c=m.G0
b=c-16
m.G0=b
*_i64(a,uint32(b)+8)=0
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
e=Fn11538(m,d,8805266,b)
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
Fn1922(m,g-8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(i-8))
l= *_i64(a,uint32(b)+8)
Fn1928(m,j,l,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn2111(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,c int32
var l int64
d=m.G0
b=d-16
m.G0=b
*_i64(a,uint32(b)+8)=0
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
f=Fn11538(m,e,8805266,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h-8))
l= *_i64(a,uint32(b)+8)
j=Fn1932(m,i,l,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto d
}
c=2
e: *_i32(a,uint32(l1)+8)=c
goto c
d:c=3
goto e
}
func Fn2142(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n int32
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+12)=0
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
e=Fn11538(m,d,8391991,b)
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
h= *_i32(a,uint32(g-8))
Fn1973(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j-8))
l= *_i32(a,uint32(b)+12)
Fn1963(m,k,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn2147(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n int32
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+12)=0
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
e=Fn11538(m,d,8391991,b)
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
h= *_i32(a,uint32(g-8))
Fn1973(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j-8))
l= *_i32(a,uint32(b)+12)
Fn1980(m,k,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn2177(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,c int32
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(b)+12)=0
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
f=Fn11538(m,e,8391991,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h-8))
j= *_i32(a,uint32(i))
k= *_i32(a,uint32(b)+12)
l=Fn1945(m,j,k,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto d
}
c=2
e: *_i32(a,uint32(l1)+8)=c
goto c
d:c=3
goto e
}
func Fn2179(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n int32
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+12)=0
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
e=Fn11538(m,d,8391991,b)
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
h= *_i32(a,uint32(g-8))
Fn1973(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j-8))
l= *_i32(a,uint32(b)+12)
Fn1978(m,k,l,0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn2196(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,j,b,k int32
c= *_i32(a,uint32(l0)+28)
if uint32(c)<=1{goto c
}
Fn11502(m,0,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
c:d=Fn1921(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c==0{goto b
}
f=int32(*_u8(a,uint32(l0)+56))
if f==1{goto b
}
Fn1933(m,d,l0+48)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b:h=Fn1992(m,d)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=h
return
}
a:return
}
func Fn2197(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,j,b,k int32
c= *_i32(a,uint32(l0)+28)
if uint32(c)<=1{goto c
}
Fn11502(m,0,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
c:d=Fn1958(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c==0{goto b
}
f=int32(*_u8(a,uint32(l0)+56))
if f==1{goto b
}
Fn1980(m,d,l0+48)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b:h=Fn1997(m,d)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=h
return
}
a:return
}
func Fn2198(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,j,b,k int32
c= *_i32(a,uint32(l0)+28)
if uint32(c)<=1{goto c
}
Fn11502(m,0,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
c:d=Fn1958(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c==0{goto b
}
f=int32(*_u8(a,uint32(l0)+56))
if f==1{goto b
}
Fn1963(m,d,l0+48)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b:h=Fn2014(m,d)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=h
return
}
a:return
}
func Fn2213(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,b,c,d,f,g int32
e=m.G0
b=e-16
m.G0=b
if l1==0{goto a
}
c= *_i32(a,uint32(l1)+364)
d=c+1
*_i32(a,uint32(l1)+364)=d
if c<10{goto a
}
if d!=11{goto b
}
Fn10898(m,l0,l2,9046336,0)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
b:m.G0=b+16
return
a: *_i32(a,uint32(b)+12)=l4
Fn10896(m,l0,l2,l3,l4)
a=m.M
g=m.ExcPending
if g==0{goto b
}
c:return
}
func Fn2226(m*base.Module,l0 int32)int32{a:=m.M
var g,b,c,d,h,e,i,f int32
g=m.G0
b=g-16
m.G0=b
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l0)+164)
if uint32(d)<=uint32(c){goto a
}
b: *_i32(a,uint32(b))=9071508
e=0
Fn2213(m,e,l0,2,8635152,b)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
f=e
d:m.G0=b+16
return f
a:h= *_i32(a,uint32(l0)+168)
if uint32(h)<=uint32(c-d){f=1
goto d
}
goto b
c:return 0
}
func Fn2259(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,d int32
var b int64
*_i32(a,uint32(l0))=l1
if l2!=0{goto b
}
if l1!= -1{goto c
}
d:base.MemoryFill(m,l0+8,int32(0),int32(144))
a:b=0
*_i64(a,uint32(l0)+160)=b
*_i32(a,uint32(l0)+156)=l4
*_i32(a,uint32(l0)+152)=l3
*_i64(a,uint32(l0)+168)=b
return
b:base.MemoryCopy(m,l0+8,l2,int32(144))
goto a
c:c=Fn14066(m,l1,l0+8)
a=m.M
d=m.ExcPending
if d!=0{goto e
}
if c!= -1{goto a
}
goto d
e:return
}
func Fn2297(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e,f,c,g,h int32
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
e=Fn37963(m,a+12,l0,l1)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e<0{goto b
}
c= *(*int32)(unsafe.Add(b,uint32(a)+12))
if c==0{goto b
}
*(*int32)(unsafe.Add(b,uint32(a)))=c
Fn10898(m,0,2,8635152,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn38023(m,h)
b=m.M
b:m.G0=a+16
return
a:return
}
func Fn2316(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int64
var d int32
var e,f,g,h,c float32
b= *_i64(a,uint32(l1)+24)
if b==0{goto b
}
d=int32(*_u8(a,uint32(l1)+9))
switch d&7-3{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
default:}
b:return 0
a: *_f32(a,uint32(l0))=c
goto b
f:h= *_f32(a,uint32(l0))
c=base.F32_div(h,base.F32_convert_i64_u(b))
goto a
e:g= *_f32(a,uint32(l0))
c=base.F32_mul(g,base.F32_convert_i64_u(b))
goto a
d:f= *_f32(a,uint32(l0))
c=base.F32_sub(f,base.F32_convert_i64_u(b))
goto a
c:e= *_f32(a,uint32(l0))
c=base.F32_add(e,base.F32_convert_i64_u(b))
goto a
}
func Fn2317(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int64
var d int32
var e,f,g,h,c float64
b= *_i64(a,uint32(l1)+24)
if b==0{goto b
}
d=int32(*_u8(a,uint32(l1)+9))
switch d&7-3{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
default:}
b:return 0
a: *_f64(a,uint32(l0))=c
goto b
f:h= *_f64(a,uint32(l0))
c=base.F64_div(h,base.F64_convert_i64_u(b))
goto a
e:g= *_f64(a,uint32(l0))
c=base.F64_mul(g,base.F64_convert_i64_u(b))
goto a
d:f= *_f64(a,uint32(l0))
c=base.F64_sub(f,base.F64_convert_i64_u(b))
goto a
c:e= *_f64(a,uint32(l0))
c=base.F64_add(e,base.F64_convert_i64_u(b))
goto a
}
func Fn2358(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,g,l,n,s,o,h,p,t,u,c,i,j,q int32
var r,v,w,x,y,z,k,b,A,B,C int32
_=t
d= *_i32(a,uint32(l0))
e=d+20
f= *_i32(a,uint32(d)+16)
g=e+f
if f!=0{goto f
}
h=g
g:p=int32(*_u8(a,uint32(e)))
if p==46{goto h
}
t=base.B2i32(l1&1048576==0)
if l1&1048576==0{goto d
}
u=Fn37826(m,p)
a=m.M
if u!=0{goto d
}
b=0
a:if b!=0{goto e
}
A= *(*int32)(unsafe.Add(a,_consts[11]))
if A!=0{goto e
}
if l1&268435456!=0{goto i
}
Fn13803(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto j
}
if l1&134217728!=0{goto k
}
*_i32(a,uint32(l0)+8)=2
e:return 0
f:l=g-1
n=int32(*_u8(a,uint32(l)))
s=base.B2i32(n==46)
if 253<uint32(f-s){goto l
}
if n==46{goto m
}
o=g
n:h=o
goto g
l:b=0
goto a
m:o=l
goto n
h:b=0
goto a
d:if uint32(h)<=uint32(e){goto o
}
c=d+21
i=1
p:j=int32(*_u8(a,uint32(c-1)))
if j==46{goto q
}
if 63<uint32(i&255){goto r
}
if l1&1048576==0{goto b
}
if j==45{goto s
}
t:z=Fn37826(m,j)
a=m.M
if z!=0{goto b
}
b=0
goto a
o:b=1
goto a
u:b=1
goto a
c:if c!=h{c=c+1
i=k
goto p
}
goto u
q:q=int32(*_u8(a,uint32(c)))
if q==46{goto v
}
r=1
if l1&1048576==0{k=r
goto c
}
v=int32(*_u8(a,uint32(c-2)))
w=Fn37826(m,v)
a=m.M
if w==0{goto w
}
x=Fn37826(m,q)
a=m.M
if x!=0{k=r
goto c
}
b=0
goto a
v:b=0
goto a
w:b=0
goto a
r:b=0
goto a
b:k=i+1
goto c
s:y=int32(*_u8(a,uint32(c)))
if y!=0{goto b
}
goto t
i:Fn13803(m,l0)
a=m.M
B=m.ExcPending
if B==0{*_i32(a,uint32(l0)+8)=1
return-1
}
j:return 0
k: *_i32(a,uint32(l0)+8)=1
return 0
}
func Fn2674(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,e,d,h,i,f,j,k,b int32
c=0
if l2!=0{goto b
}
c:if l0==0{b=c
goto a
}
if l1==0{b=c
goto a
}
g=int32(*_u8(a,uint32(l1)))
if g==0{b=c
goto a
}
e= *_i32(a,uint32(l0))
if e==0{b=c
goto a
}
d=e
d:h= *_i32(a,uint32(d))
i=Fn37990(m,h,l1)
a=m.M
if i!=0{goto e
}
if l2!=0{goto f
}
g:k= *_i32(a,uint32(d)+4)
b=k
a:return b
b: *_i32(a,uint32(l2))=0
goto c
e:f= *_i32(a,uint32(d)+12)
if f!=0{d=f
goto d
}
b=c
goto a
f:j= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l2))=j
goto g
}
func Fn3081(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,b,f,j,B,C,k,l,g,D,E,n,F,c,o,G int32
var H,p,q,I,d,J,K,r,s,t,L,e,u,N,v,O int32
var w,x,y,h,i,P,z int32
var Q int64
A=int32(*_u8(a,uint32(l0)+15))
if A&64!=0{goto e
}
J= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(J)+224)
r= *_i32(a,uint32(K+(l1-l0-32)>>2))
if r!=0{i=r
goto f
}
s= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(s)+124)
if t!=0{goto g
}
h:y=0
i:h=y
j:if h==0{goto k
}
i=h
f:P= *_i32(a,uint32(i)+28)
if P&33554431!=0{z=i
goto l
}
k:z=0
l:return z
e:b=l0
m:f=(l1-b-32)>>4
if f<0{goto b
}
j= *_i32(a,uint32(b)+16)
B= *_i32(a,uint32(j)+24)
if B<=f{goto b
}
C= *_i32(a,uint32(j)+224)
k= *_i32(a,uint32(C+f<<2))
if k==0{q=b
goto c
}
d=k
a:h=d
goto j
c:I=Fn13597(m,q,l1)
a=m.M
d=I
goto a
n:G= *_i32(a,uint32(c)+16)
H= *_i32(a,uint32(G)+224)
p= *_i32(a,uint32(H+(l1-c-32)>>2))
if p!=0{d=p
goto a
}
q=c
goto c
b:l=0
g= *_i32(a,uint32(b)+12)
if g<l{d=l
goto a
}
if 1073741824<=uint32(g){goto o
}
c=b
o=g
p:if o&1073741824!=0{b=c
goto m
}
goto n
o:Q=int64(*_u32(a,uint32(b)+8))
D=Fn13327(m,28089768,Q)
a=m.M
E= *_i32(a,uint32(D))
n= *_i32(a,uint32(E))
F= *_i32(a,uint32(n)+12)
c=n
o=F
goto p
g:L= *_i32(a,uint32(s)+120)
e=L
u=t<<5
q:N=int32(*_u8(a,uint32(e+8)))
if N!=0{goto r
}
d:w=32
x=u-w
if x!=0{e=e+w
u=x
goto q
}
goto h
r:v= *_i32(a,uint32(e))
O= *_i32(a,uint32(v))
if O==l1-l0{y=v
goto i
}
goto d
goto d
}
func Fn3264(m*base.Module,l0 int32,l1 int32)int32{var h,i,c,d,e,a,j,k,f,b,g int32
_,_=h,k
if l1==0{goto a
}
if l1<0{goto b
}
c=2381
d= -1
c:e=l1
d:a=m.T0[c].(func(*base.Module,int32)int32)(m,l0)
j=m.ExcPending
if j!=0{goto e
}
k=base.B2i32(a== -1)
if a== -1{goto f
}
f=d
g:b=f+e
if a== -1{goto h
}
if b!=0{e=b
goto d
}
h:if b!=0{goto i
}
g=a
j:return g
a:return 0
b:h=Fn34899(m,l0)
i=m.ExcPending
if i==0{c=2380
d=1
goto c
}
e:return 0
f:f=0
goto g
i:g= -1
goto j
}
func Fn3290(m*base.Module,l0 int32){a:=m.M
var d,e,f,c,b,g,h,i,j,k,l,n int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
c=l0-8
b= *_i32(a,uint32(c))
if b==0{goto b
}
g=int32(*_u8(a,uint32(l0-4)))
if g!=1{goto b
}
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(c))=0
b:Fn3096(m,l0-16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn13600(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=m.G0
m.G0=n+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn3436(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,b,k,l,n,o,p,q,r int32
var s int32
_=n
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+124)
g=int32(*_u8(a,uint32(l0)+88))
if g!=0{goto c
}
d:b= *_i32(a,uint32(f)+8)
k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+40)
n=m.T0[l].(func(*base.Module,int32)int32)(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+64)
q= *_i32(a,uint32(p)+16)
m.T0[q].(func(*base.Module,int32))(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=m.G0
m.G0=s+32
return
b:base.Wasm_trap_unreachable()
for{}
c:h= *_i32(a,uint32(l0)+64)
i= *_i32(a,uint32(h)+24)
m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
j=m.ExcPending
if j==0{goto d
}
a:return
}
func Fn3464(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,c,g,b,h,i,j,k,l,n int32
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
a: *_i64(a,uint32(l0)+116)=4294967295
k=Fn34215(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n=m.G0
m.G0=n+32
return k
c:base.Wasm_trap_unreachable()
for{}
d:Fn35801(m,c)
a=m.M
g=m.ExcPending
if g==0{goto e
}
b:return 0
f:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
goto a
}
func Fn3470(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,i,c,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=0
g= *_i32(a,uint32(l0)+112)
h=Fn35803(m,g,l1,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+112)=h
c= *_i32(a,uint32(l0)+120)
if c!=0{goto d
}
b: *_i64(a,uint32(l0)+116)=4294967295
m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn3471(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,i,b,j,k,l,n int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l2))
if f<=0{goto d
}
e:n=m.G0
m.G0=n+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(l0)+112)
h=Fn35799(m,g,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+112)=h
b= *_i32(a,uint32(l0)+120)
if b!=0{goto f
}
b: *_i64(a,uint32(l0)+116)=4294967295
goto e
a:return
f:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn3472(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h,i,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=0
c= *_i32(a,uint32(l0)+120)
if c!=0{goto b
}
c: *_i32(a,uint32(l0)+120)=l1
*_i32(a,uint32(l0)+116)= -1
j= *_i32(a,uint32(l0)+112)
k=Fn35805(m,j,l1,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
*_i32(a,uint32(l0)+112)=k
m.G0=b+16
return
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(c))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,c)
a=m.M
i=m.ExcPending
if i==0{goto c
}
d:return
}
func Fn3473(m*base.Module,l0 int32)int32{a:=m.M
var b,f,c,g,h int32
var d,e,i int64
b= *_i32(a,uint32(l0)+112)
d= *_i64(a,uint32(b)+32)
if 0<d{goto a
}
e=0-d
i=int64(*_i32(a,uint32(b)+28))
if i<=e{goto a
}
f= *_i32(a,uint32(b)+48)
c=base.I32_wrap_i64(e)
g=int32(*_u16(a,uint32(f+c<<1)))
if 56319<uint32(g){goto a
}
*_i32(a,uint32(b)+40)=c
b: *_i32(a,uint32(l0)+116)= -1
return 0
a:Fn35793(m,b,0)
a=m.M
h=m.ExcPending
if h==0{goto b
}
return 0
}
func Fn3559(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,b,c,i,d,j,k,l,n int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
Fn13600(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto c
}
d:d=l0-4
j= *_i32(a,uint32(d))
Fn3094(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(d))=0
Fn3096(m,l0-16)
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
c:Fn33899(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b))=0
goto d
}
func Fn3758(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,g,h,e,i,f,j,k,l,b int32
if l0==0{goto c
}
c=9
if l1==0{b=c
goto b
}
if l2==0{b=c
goto b
}
*_i32(a,uint32(l0)+12)=l2
*_i32(a,uint32(l0)+8)=0
d=Fn3740(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0))=d
h= *_i32(a,uint32(l0)+12)
e=Fn3773(m,d,(h*l1+3)&-4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if e!=0{b=e
goto b
}
f=Fn3747(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+4)=f
k=Fn3748(m,f,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
b:return b
c:return 3
a:return 0
}
func Fn3797(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,e,f,i,j,k,d,g,h int32
if l2!=0{goto a
}
b:h=l0+l2
c:return h
a:c=l1
a=l0
e=l2
d:f=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if f==0{h=a
goto c
}
i=int32(*(*uint8)(unsafe.Add(b,uint32(f)+uint32(_consts[12]))))
j=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
k=int32(*(*uint8)(unsafe.Add(b,uint32(j)+uint32(_consts[12]))))
if i!=k{goto e
}
d=1
g=e-d
if g!=0{c=c+d
a=a+d
e=g
goto d
}
goto b
e:return 0
}
func Fn3798(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,h,f,i,g,e int32
if l2==0{goto a
}
b=l0
c=l1
d=l2-1
b:h=int32(*_u8(a,uint32(b)))
f=int32(*_u8(a,uint32(h)+uint32(_consts[12])))
i=int32(*_u8(a,uint32(c)))
g=int32(*_u8(a,uint32(i)+uint32(_consts[12])))
if f!=g{goto c
}
e=1
if d!=0{b=b+e
c=c+e
d=d-e
goto b
}
c:return base.B2i32(f==g)
a:return 1
}
func Fn3896(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,c,f,g,d int32
e=int32(*_u8(a,uint32(l2)))
if e!=92{goto a
}
b=l2+1
if uint32(l3)<=uint32(b){goto b
}
c=int32(*_u8(a,uint32(b)))
if 13<uint32(c){goto b
}
if int32(1)<<(uint(c)%32)&13312!=0{goto a
}
b:f=Fn3897(m,l0,l1,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return f
a: *_i32(a,uint32(l1)+12)=92
*_i32(a,uint32(l1)+56)=12
d=1
*_i32(a,uint32(l1)+4)=d
return l2+d
c:return 0
}
func Fn3933(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_,_,_,_,_,_,_,_=d,g,j,n,q,t,w,y
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+16)
if l0!=b{goto c
}
f= *_i32(a,uint32(l0)+88)
g=Fn3778(m,f,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+84)
j=Fn3778(m,i,1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+92)
n=Fn3770(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+104)
q=Fn3770(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+96)
t=Fn3770(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+100)
w=Fn3770(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn4330(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
b:return
c:c= *_i32(a,uint32(b)+84)
d=Fn3782(m,c,l0)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn4077(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(344))
b=g*12+21425660
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21425648
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4079(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(343))
b=g*12+21429804
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21429792
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4080(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(345))
b=g*12+21433932
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21433920
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4081(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(407))
b=g*12+21438092
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21438080
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4082(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(344))
b=g*12+21442988
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21442976
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4083(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(413))
b=g*12+21447132
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21447120
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4084(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(368))
b=g*12+21452108
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21452096
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4085(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(343))
b=g*12+21456540
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21456528
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4086(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(343))
b=g*12+21460668
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21460656
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4087(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(343))
b=g*12+21464796
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21464784
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4088(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(343))
b=g*12+21468924
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21468912
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4089(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(344))
b=g*12+21473052
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21473040
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4090(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(347))
b=g*12+21477196
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21477184
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4091(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(486))
b=g*12+21481372
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21481360
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4092(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(380))
b=g*12+21487228
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21487216
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4097(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(343))
b=g*12+21491804
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21491792
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4099(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(432))
b=g*12+21496028
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21496016
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4100(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(362))
b=g*12+21501228
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21501216
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4101(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(373))
b=g*12+21505596
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21505584
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4102(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(354))
b=g*12+21510092
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21510080
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4103(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(354))
b=g*12+21514364
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21514352
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4104(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(467))
b=g*12+21518636
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21518624
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4105(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(343))
b=g*12+21524252
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21524240
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4106(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(355))
b=g*12+21528540
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21528528
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4107(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(405))
b=g*12+21532812
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21532800
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4108(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(359))
b=g*12+21537692
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21537680
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4109(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,c,i,d,e,f int32
if 128<=uint32(l3){goto a
}
d=l3
b:e= *_i32(a,uint32(l1))
f=1
*_i32(a,uint32(l1))=e+f
*_u8(a,uint32(e))=uint8(d)
return f
a:g=base.I32_rem_u_s(l3,int32(373))
b=g*12+21542012
c:h= *_i32(a,uint32(b))
if h==l3{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{b=c*12+21542000
goto c
}
return-1
d:i= *_i32(a,uint32(b)+4)
d=i
goto b
}
func Fn4137(m*base.Module,l0 int32)int32{a:=m.M
var e,b,c,d,f,g,h,i,j,k,l,n,o int32
_=l
if l0!=0{goto c
}
d:return 0
c:e= *_i32(a,uint32(l0)+16)
if l0==e{goto e
}
f:Fn3933(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
e:b= *_i32(a,uint32(l0)+108)
if b==0{goto b
}
c= *_i32(a,uint32(b)+28)
if c==0{goto b
}
d=c-1
*_i32(a,uint32(b)+28)=d
if d!=0{goto b
}
f= *_i32(a,uint32(b))
g=Fn4157(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b))=g
i= *_i32(a,uint32(b)+4)
j=Fn4261(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+4)=j
l=Fn4330(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:goto f
a:return 0
}
func Fn4321(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d,h,e,c,i,f,g int32
b= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(b)+8)
if d!=0{goto a
}
b:return
a:h= *_i32(a,uint32(b))
e=h+d<<2-4
c=d
c:i= *_i32(a,uint32(e))
if l1!=i{goto d
}
if l2!=0{goto e
}
g=c
f: *_i32(a,uint32(b)+8)=g
return
g: *_i32(a,uint32(b)+8)=f
goto b
d:f=c-1
if f!=0{e=e-4
c=f
goto c
}
goto g
e:g=c-1
goto f
}
func Fn4361(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,j,e,k,f,g,b,l,h,i int32
c= *_i32(a,uint32(l0)+8)
if c!=0{g=c
goto b
}
d=Fn4329(m,1,16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+8)=d
e=Fn3783(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e!=0{i=e
goto c
}
f= *_i32(a,uint32(l0)+8)
if f!=0{g=f
goto b
}
return 2
c:return i
b:b=Fn3744(m,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b)+8)=l2
h=0
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=l1
i=h
goto c
a:return 0
d:return 2
}
func Fn4531(m*base.Module,l0 int32,l1 int32,l2 int32)int32{j:=m.M
var f,a,b,g,c,h,d,e,i int32
f=0
if f<l2{goto a
}
b:i= -1
c:return i
a:a=l2-1
b=f
d:g=a+b
c=int32(uint32(g)>>1)
h=int32(*(*uint16)(unsafe.Add(j,uint32(l1+g&-2))))
if l0<h{goto e
}
if uint32(l0)<=uint32(h){i=c
goto c
}
d=a
e=c+1
f:if e<=d{a=d
b=e
goto d
}
goto b
e:d=c-1
e=b
goto f
}
func Fn4640(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,i,j,b,k,l,n,c,o int32
_=l
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+8)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h<0{goto d
}
*_i32(a,uint32(l0)+32)=0
j=int32(*_u16(a,uint32(l0)+30))
*_i32(a,uint32(l0)+28)=j<<16
b= *_i32(a,uint32(l0)+20)
if b!=0{goto e
}
b:c=0
f:o=m.G0
m.G0=o+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:c= -1
goto f
e:k= *_i32(a,uint32(l0)+24)
l=m.T0[b].(func(*base.Module,int32)int32)(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn4858(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,d,g,h,e,i,b,f int32
c=3
if l1==0{b=c
goto a
}
d=l1+20
g=Fn37990(m,d,9152049)
a=m.M
if g==0{b=c
goto a
}
h=Fn37990(m,d,9036019)
a=m.M
if h==0{b=16
goto a
}
e=0
Fn10898(m,e,2,9035965,e)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
return-1
a: *(*int32)(unsafe.Add(a,_consts[13]))=b
if l1!=0{goto c
}
f=0
d: *_i32(a,uint32(l2+l3))=f
return 0
b:return 0
c:f=l1+20
goto d
}
func Fn4879(m*base.Module)int32{b:=m.M
var e,a,f,g,h,i,c,j,k,l,d int32
e=m.G0
a=e-16
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+8))=0
Fn4889(m,a+4)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(b,uint32(a)+4))
Fn4891(m,a+8,27997200,g)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn4890(m,a+4)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(a)+8))
if c!=0{goto b
}
d=0
c:m.G0=a+16
return d
a:return 0
b:j= *(*int32)(unsafe.Add(b,uint32(c)+16))
k=0
*(*uint8)(unsafe.Add(b,uint32(c+j)+20))=uint8(k)
l= *(*int32)(unsafe.Add(b,uint32(a)+8))
d=l
goto c
}
func Fn4913(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e int32
var g,b,f int64
c= *_i32(a,uint32(l0)+12)
if c==0{goto a
}
g= *_i64(a,uint32(c))
d=c
b=g
b:if b!=1024{goto c
}
e= *_i32(a,uint32(d)+8)
if e==0{goto a
}
f= *_i64(a,uint32(e))
if f!=0{d=e
b=f
goto b
}
d: *_i64(a,uint32(d))=b-1
*_i32(a,uint32(l1)+8)=0
a:return
c:if b!=0{goto d
}
goto a
goto a
}
func Fn4936(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,c int32
d=m.G0
b=d-16
m.G0=b
e=int32(*_u8(a,uint32(l1)+8))
switch e-6{case 0,2:goto c
case 1:goto d
default:}
*_i32(a,uint32(b))=8893476
Fn13870(m,1,9028478,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c= -1
b:m.G0=b+16
return c
c:h=Fn4934(m,l0,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=h
goto b
d:f=Fn4933(m,l0,l1,l2)
a=m.M
g=m.ExcPending
if g==0{c=f
goto b
}
a:return 0
}
func Fn5117(m*base.Module,l0 int32){a:=m.M
var g,h,i,d,b,c,j,k,l,e,f,n,o,p int32
_=k
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
d=l0-8
b= *_i32(a,uint32(d))
if b==0{goto b
}
c= *_i32(a,uint32(b))
if c!=0{goto d
}
f=b
e:Fn11415(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:j= *_i32(a,uint32(c)+108)
k=m.T0[j].(func(*base.Module,int32,int32)int32)(m,c,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e= *_i32(a,uint32(d))
if e==0{goto b
}
f=e
goto e
a:return
}
func Fn5127(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var d,e,f,b,g,h,c,i,j,k,l,n,o,p,q,r int32
var s int32
d= *_i32(a,uint32(l1)+48)
m.T0[d].(func(*base.Module,int32,int32,int32))(m,l1,base.I32_wrap_i64(l2)&3,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
if f&1==0{goto b
}
b= *_i32(a,uint32(l1))
if b==0{goto b
}
g= *_i32(a,uint32(b)+864)
h= *_i32(a,uint32(g)+68)
c=m.T0[h].(func(*base.Module,int32)int32)(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c==0{goto b
}
j= *_i32(a,uint32(b)+864)
k= *_i32(a,uint32(j)+76)
l=m.T0[k].(func(*base.Module,int32)int32)(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+864)
p= *_i32(a,uint32(o)+72)
q=m.T0[p].(func(*base.Module,int32)int32)(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn5089(m,l,c,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:return
a:return
}
func Fn5221(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,e,c,f,g int32
_,_=e,f
d=m.G0
a=d-16
m.G0=a
e=27990356
c= *(*int32)(unsafe.Add(b,_consts[15]))
*(*int32)(unsafe.Add(b,_consts[15]))=c+(l1+7)&-8
if l1!=0{base.MemoryCopy(m,c,l0,l1)
}else{}
*(*int32)(unsafe.Add(b,uint32(a)+8))=13
*(*int32)(unsafe.Add(b,uint32(a)))=c
f=Fn13300(m,27990280,base.I64_rotl(base.I64_extend_i32_u(l0),int64(61)),a)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+16
return c
}
func Fn5575(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c,e,f,g,h,i,j int32
b= *(*int32)(unsafe.Add(a,_consts[16]))
if b!=0{goto c
}
d:Fn13313(m,27991832)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn13313(m,27991888)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn13318(m,28089568,4191)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
c:d= *_i32(a,uint32(b))
c=d-1
*_i32(a,uint32(b))=c
if c==0{goto e
}
f= *_i32(a,uint32(b)+4)
if f&-1008!=0{goto b
}
Fn13207(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[16]))=0
goto d
e:Fn13596(m,b)
a=m.M
e=m.ExcPending
if e==0{goto b
}
a:return 0
}
func Fn5795(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,i,j,c,k,l,n,d,o,p,e,f int32
_=l
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(b)+20)
j= *_i32(a,uint32(i))
c= *_i32(a,uint32(b-j))
if c==0{goto b
}
d=c+240
o=int32(*_u8(a,uint32(d)+8))
if o!=0{goto c
}
p= *_i32(a,uint32(d)+16)
e=base.B2i32(p!=0)
d:if e!=0{goto e
}
f=2
f: *_i32(a,uint32(l1)+8)=f
return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
g:return
b:k= *(*int32)(unsafe.Add(a,_consts[17]))
l=Fn11991(m,k,0,8520894,0)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
return
c:e=1
goto d
e:f=3
goto f
}
func Fn5811(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,i,j,c,k,l,n,d,o,p,e,f int32
_=l
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(b)+20)
j= *_i32(a,uint32(i))
c= *_i32(a,uint32(b-j))
if c==0{goto b
}
d=c+24
o=int32(*_u8(a,uint32(d)+8))
if o!=0{goto c
}
p= *_i32(a,uint32(d)+16)
e=base.B2i32(p!=0)
d:if e!=0{goto e
}
f=2
f: *_i32(a,uint32(l1)+8)=f
return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
g:return
b:k= *(*int32)(unsafe.Add(a,_consts[17]))
l=Fn11991(m,k,0,8521345,0)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
return
c:e=1
goto d
e:f=3
goto f
}
func Fn5889(m*base.Module,l0 int32)int64{a:=m.M
var c,d,e,f,g,h,b,i int32
var j,k,l,n int64
c=int32(*_u8(a,uint32(l0)+123))
if c&1==0{j= *_i64(a,uint32(l0- -64))
return j
}
d= *(*int32)(unsafe.Add(a,_consts[18]))
e= *_i32(a,uint32(l0)+104)
f= *_i32(a,uint32(e)+264)
g= *_i32(a,uint32(d+f*12)+8)
h= *_i32(a,uint32(l0)+116)
b=g+h<<4
i= *_i32(a,uint32(b))
if i!=0{}else{k= *_i64(a,uint32(b)+8)
if k!=0{}else{l= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(b)+8)=l
}
}
n= *_i64(a,uint32(b+8))
return n
}
func Fn6019(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p int32
_=o
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
if d!=0{goto b
}
f= *_i32(a,uint32(l0)+16)
g=Fn13254(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=g
i=Fn13540(m,f)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn13279(m,i)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=k
n= *_i32(a,uint32(l1))
o=Fn13301(m,n,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c:m.G0=b+16
return
b:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{goto c
}
a:return
}
func Fn6030(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,b,d,e,c,k,l,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
i=Fn13254(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=i
b= *(*int32)(unsafe.Add(a,_consts[19]))
if b==0{goto b
}
d= *_i32(a,uint32(b))
if d==0{goto b
}
e=d
c=b+4
d:k= *_i32(a,uint32(e))
Fn11571(m,l1,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f= *_i32(a,uint32(c))
if f!=0{e=f
c=c+4
goto d
}
b:return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
}
func Fn6294(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h,i,j,k int32
var l,n int64
_=f
c=int32(*_u8(a,uint32(l0)+24))
if c==8{goto b
}
c:e= *(*int32)(unsafe.Add(a,_consts[20]))
f=Fn11970(m,e,8421528,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
d:h=Fn13254(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=h
l=int64(*_u32(a,uint32(b)+192))
Fn11565(m,l1,l)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
n=int64(*_u32(a,uint32(b)+196))
Fn11565(m,l1,n)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
b:d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
if b!=0{goto d
}
goto c
a:return
}
func Fn6531(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,c,d,g,h,i,b,j,e,k int32
f=m.G0
c=f-16
m.G0=c
d=Fn6501(m,l2,c+12)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d!=0{goto b
}
b=0
c:j=int32(*_u16(a,uint32(l2)+148))
if j==0{goto d
}
Fn11567(m,l3,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e:m.G0=c+16
return b-1
a:return 0
b:h=int32(*_u8(a,uint32(d)))
Fn11415(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=base.B2i32(h==43)
goto c
d:if b!=0{goto f
}
e=2
g: *_i32(a,uint32(l1)+8)=e
goto e
f:e=3
goto g
}
func Fn6584(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,c,d,g,h,i,b,j,e,k int32
f=m.G0
c=f-16
m.G0=c
d=Fn6501(m,l2,c+12)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d!=0{goto b
}
b=0
c:j=int32(*_u16(a,uint32(l2)+148))
if j==0{goto d
}
Fn11567(m,l3,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e:m.G0=c+16
return b-1
a:return 0
b:h=int32(*_u8(a,uint32(d)+1))
Fn11415(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=base.B2i32(h==49)
goto c
d:if b!=0{goto f
}
e=2
g: *_i32(a,uint32(l1)+8)=e
goto e
f:e=3
goto g
}
func Fn6864(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,b,d,g,e,h int32
f= *_i32(a,uint32(l0)+16)
c=f-1328
b= *_i32(a,uint32(c))
if b!=0{goto b
}
c: *_i32(a,uint32(l1)+8)=3
return
b:d= *_i32(a,uint32(b)+4)
if d&64!=0{goto a
}
g= *_i32(a,uint32(b))
e=g-1
*_i32(a,uint32(b))=e
if e!=0{goto a
}
if d&128!=0{goto d
}
Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
a: *_i32(a,uint32(c))=0
goto c
d:Fn38023(m,b)
a=m.M
goto a
e:return
}
func Fn6996(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h int32
var i int64
b= *_i32(a,uint32(l2)+uint32(_consts[21]))
if b==58{goto b
}
c:c= *_i32(a,uint32(l2))
d=int32(*_u16(a,uint32(c)+148))
if d!=1{goto d
}
Fn11567(m,l2+81960,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return
e:f= *_i32(a,uint32(l2))
g=int32(*_u16(a,uint32(f)+148))
if g!=1{goto f
}
Fn11567(m,l2+81960,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:i= *_i64(a,uint32(l2)+uint32(_consts[22]))
if i!=0{goto e
}
goto c
d: *_i32(a,uint32(l1)+8)=2
return
a:return
f: *_i32(a,uint32(l1)+8)=3
return
}
func Fn7058(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+4)
if l&4194304!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7077(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+4)
if l&4096!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7079(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j int32
var k int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto c
}
k=int64(*_u32(a,uint32(b)+24))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
d:return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
c:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
i= *(*int32)(unsafe.Add(a,_consts[23]))
if h==i{goto d
}
goto a
goto a
}
func Fn7099(m*base.Module,l0 int32,l1 int32){a:=m.M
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
if n&33554431!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7105(m*base.Module,l0 int32,l1 int32){a:=m.M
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
if n&100663296!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7108(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j int32
var k int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto c
}
k=int64(*_u32(a,uint32(b)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
d:return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
c:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
i= *(*int32)(unsafe.Add(a,_consts[23]))
if h==i{goto d
}
goto a
goto a
}
func Fn7114(m*base.Module,l0 int32,l1 int32){a:=m.M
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
if n&134217728!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7115(m*base.Module,l0 int32,l1 int32){a:=m.M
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
if n&268435456!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7131(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+4)
if l&64!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7134(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+4)
if l&2048!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7135(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+4)
if l&16777216!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7136(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+4)
if l&16384!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7157(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+32)
if l&33554431!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7167(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+12)
if l&64!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7168(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+12)
if l&2048!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7203(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+16)
if l&268435456!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7205(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+16)
if l&65536!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7206(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+16)
if l&80!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
j= *(*int32)(unsafe.Add(a,_consts[23]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7306(m*base.Module,l0 int32,l1 int32){a:=m.M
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
*_i64(a,uint32(l1))=k
d:return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
c:c= *(*int32)(unsafe.Add(a,_consts[11]))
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
i= *(*int32)(unsafe.Add(a,_consts[23]))
if h==i{goto d
}
goto a
goto a
}
func Fn7307(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,w,c,i,x,y,j,z,k,d,l,A,b,n,B int32
var e,C,D,o,f,g,p,E,q,F,r,s,h,t int32
u= *_i32(a,uint32(l0)+28)
if u!=0{goto c
}
w= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(w-16))
if c==0{goto d
}
k= *_i32(a,uint32(c))
d= *_i32(a,uint32(c)+4)
l= *_i32(a,uint32(k)+20)
if l!=0{goto e
}
f:h=0
b:if h!=0{goto g
}
t=2
h: *_i32(a,uint32(l1)+8)=t
i:return
c:Fn11501(m)
a=m.M
v=m.ExcPending
if v==0{return
}
j:return
d:i= *(*int32)(unsafe.Add(a,_consts[11]))
if i!=0{goto k
}
l:j=0
Fn13876(m,j,8521472,j)
a=m.M
z=m.ExcPending
if z!=0{goto j
}
return
k:x= *_i32(a,uint32(i)+16)
y= *(*int32)(unsafe.Add(a,_consts[23]))
if x==y{goto i
}
goto l
e:A= *_i32(a,uint32(k)+16)
b=A
n=l<<4
m:B=int32(*_u8(a,uint32(b+8)))
if B==0{goto a
}
e= *_i32(a,uint32(b))
if e==d{goto a
}
C= *_i32(a,uint32(e)+20)
D= *_i32(a,uint32(d)+20)
if C!=D{goto a
}
o=1
f= *_i32(a,uint32(e)+4)
g= *_i32(a,uint32(d)+4)
if f==g{h=o
goto b
}
p= *_i32(a,uint32(f)+16)
E= *_i32(a,uint32(g)+16)
if p!=E{goto a
}
q=20
F=Fn37983(m,f+q,g+q,p)
a=m.M
if F==0{h=o
goto b
}
a:r=16
s=n-r
if s!=0{b=b+r
n=s
goto m
}
goto f
g:t=3
goto h
}
func Fn7406(m*base.Module){a:=m.M
var f,b,c,g,h,i,j,d,k,e,l,n,o int32
var p int64
_,_,_=g,i,l
f=m.G0
b=f-544
m.G0=b
c=1
g=Fn11072(m,9190769,38,c,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
p= *(*int64)(unsafe.Add(a,_consts[24]))
*_i64(a,uint32(b))=p*60
i=Fn11088(m,b+16,513,9010685,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=b+16
k=Fn37997(m,d)
a=m.M
e=1
l=Fn11072(m,d,k,e,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn7405(m)
a=m.M
o=m.ExcPending
if o==0{m.G0=b+544
return
}
a:return
}
func Fn7456(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
var j int64
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
e= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=b+12
f=Fn11538(m,d,9242667,b)
a=m.M
g=m.ExcPending
if g!=0{return
}
if f!= -1{h= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(h))
j= *_i64(a,uint32(i-8))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=j
}else{}
m.G0=b+16
return
}
func Fn7588(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,g,h,f int32
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+8)
if d!=0{Fn38023(m,d)
a=m.M
}else{}
e= *_i32(a,uint32(c)+4)
if e!=0{Fn38023(m,e)
a=m.M
}else{}
b= *_i32(a,uint32(c)+12)
if b==0{}else{g=int32(*_u8(a,uint32(b)+4))
if g&64!=0{}else{h= *_i32(a,uint32(b))
f=h-1
*_i32(a,uint32(b))=f
if f!=0{}else{Fn38023(m,b)
a=m.M
}
}
}
Fn38023(m,c)
a=m.M
return
}
func Fn7702(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
*(*int32)(unsafe.Add(a,_consts[26]))=776
*(*int64)(unsafe.Add(a,_consts[27]))=0
*(*int64)(unsafe.Add(a,_consts[28]))=1
b=0
*(*uint8)(unsafe.Add(a,_consts[29]))=uint8(b)
*(*int32)(unsafe.Add(a,_consts[30]))=b
*(*int32)(unsafe.Add(a,_consts[31]))=b
*(*int32)(unsafe.Add(a,_consts[32]))=b
*(*int32)(unsafe.Add(a,_consts[33]))=b
*(*int32)(unsafe.Add(a,_consts[34]))=b
return b
}
func Fn7807(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{b:=m.M
var d,c,a,e,f,g int32
d=m.G0
c=272
a=d-c
m.G0=a
base.MemoryFill(m,a,int32(0),c)
if l3!=0{base.MemoryCopy(m,a+16,l2,l3)
}else{}
if l5!=0{base.MemoryCopy(m,a+144,l4,l5)
}else{}
*(*int32)(unsafe.Add(b,uint32(a)))=l6
e= *(*int32)(unsafe.Add(b,uint32(l0)))
f=Fn14030(m,e,l1,43,a,272)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+272
return f
}
func Fn7811(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{b:=m.M
var d,c,a,e,f,g int32
d=m.G0
c=272
a=d-c
m.G0=a
base.MemoryFill(m,a,int32(0),c)
if l3!=0{base.MemoryCopy(m,a+16,l2,l3)
}else{}
if l5!=0{base.MemoryCopy(m,a+144,l4,l5)
}else{}
*(*int32)(unsafe.Add(b,uint32(a)))=l6
e= *(*int32)(unsafe.Add(b,uint32(l0)))
f=Fn14030(m,e,l1,44,a,272)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+272
return f
}
func Fn7812(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{b:=m.M
var d,c,a,e,f,g int32
d=m.G0
c=272
a=d-c
m.G0=a
base.MemoryFill(m,a,int32(0),c)
if l3!=0{base.MemoryCopy(m,a+16,l2,l3)
}else{}
if l5!=0{base.MemoryCopy(m,a+144,l4,l5)
}else{}
*(*int32)(unsafe.Add(b,uint32(a)))=l6
e= *(*int32)(unsafe.Add(b,uint32(l0)))
f=Fn14030(m,e,l1,46,a,272)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+272
return f
}
func Fn7813(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{b:=m.M
var d,c,a,e,f,g int32
d=m.G0
c=272
a=d-c
m.G0=a
base.MemoryFill(m,a,int32(0),c)
if l3!=0{base.MemoryCopy(m,a+16,l2,l3)
}else{}
if l5!=0{base.MemoryCopy(m,a+144,l4,l5)
}else{}
*(*int32)(unsafe.Add(b,uint32(a)))=l6
e= *(*int32)(unsafe.Add(b,uint32(l0)))
f=Fn14030(m,e,l1,47,a,272)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+272
return f
}
func Fn7874(m*base.Module,l0 int32)int32{a:=m.M
var d,S,T,g,U,p,h,V,q,i,n,W,r,X,Y,s int32
var j,t,Z,e,f,u,aa,o,v,w,ab,x,ac,y,z,A int32
var k,B,l,C,D,E,F,G,H,b,c,I,J,K,L,N int32
var O,P,Q,ad,R int32
var ae,af,ag,ah,ai,aj,ak,al,am,an int64
d= *_i32(a,uint32(l0)+16)
S= *_i32(a,uint32(d)+24)
T= *_i32(a,uint32(d)+16)
g=Fn11462(m,(S-int32(uint32(T^-1)>>30)&1)<<4+304)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
p=256
base.MemoryFill(m,g,int32(0),p)
h=g+p
Fn13598(m,h,d)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
q=0
*_i32(a,uint32(h)+24)=q
i= *_i32(a,uint32(d)+24)
if i==q{goto a
}
n=g+288
W=int32(*_u8(a,uint32(d)+19))
if W&2==0{goto c
}
r= *_i32(a,uint32(d)+216)
if r==0{goto c
}
X= *(*int32)(unsafe.Add(a,_consts[35]))
Y= *_i32(a,uint32(X+r))
s=Y
d:j= *_i32(a,uint32(s))
t=j+i<<4
Z=int32(*_u8(a,uint32(d)))
if Z!=1{goto e
}
A=i&3
if A!=0{goto f
}
G=n
H=j
g:if uint32((i-1)&268435455)<3{goto a
}
b=G
c=H
h:ag= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ag
ah= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ah
I=24
ai= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ai
J=16
aj= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=aj
K=40
ak= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ak
L=32
al= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=al
N=48
am= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=am
O=56
an= *_i64(a,uint32(c+O))
*_i64(a,uint32(b+O))=an
P= -64
Q=c-P
if Q!=t{b=b-P
c=Q
goto h
}
a:Fn13604(m,h,l0)
a=m.M
ad=m.ExcPending
if ad==0{R=256
base.MemoryCopy(m,g,l0-R,R)
return h
}
b:return 0
c:s=d+32
goto d
e:e=n
f=j
i:u=4
aa= *_i32(a,uint32(f+u))
o= *_i32(a,uint32(f))
v=8
w= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=w
*_i32(a,uint32(e+u))=aa
*_i32(a,uint32(e))=o
if w&65280!=0{goto j
}
k:x=12
ac= *_i32(a,uint32(f+x))
*_i32(a,uint32(e+x))=ac
y=16
z=f+y
if z!=t{e=e+y
f=z
goto i
}
goto a
j:ab= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ab+1
goto k
f:k=n
B=A
l=j
l:ae= *_i64(a,uint32(l)+8)
*_i64(a,uint32(k)+8)=ae
af= *_i64(a,uint32(l))
*_i64(a,uint32(k))=af
C=16
D=k+C
E=l+C
F=B-1
if F!=0{k=D
B=F
l=E
goto l
}
G=D
H=E
goto g
}
func Fn8081(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,z,l,n,A,B,b,o,p,C,D,q,E,r,d,c int32
var F,s,G,g,h,H,t,u,I,i,j,J,v,w,f,K int32
var x,e,L,N,k int32
var O int64
y= *_i32(a,uint32(l0)+28)
if y!=0{goto e
}
l= *_i32(a,uint32(l0)+16)
n=l-56
A=Fn8039(m,n)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
b= *_i32(a,uint32(A))
o=l-36
p= *_i32(a,uint32(o))
if p== -1{goto f
}
q=p
g:E= *(*int32)(unsafe.Add(a,_consts[36]))
r=4
d= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(E+q*12+r))
F= *_i32(a,uint32(b)+8)
s=F&r
if s!=0{goto h
}
if uint32(c)<uint32(d){goto i
}
*_i32(a,uint32(l1)+8)=1
a:return
e:Fn11501(m)
a=m.M
z=m.ExcPending
if z==0{return
}
c:return
f:Fn8050(m,b,n)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
D= *_i32(a,uint32(o))
q=D
goto g
b: *_i32(a,uint32(l1)+8)=k
goto a
d:if uint32(d)<=uint32(f){goto j
}
if s!=0{goto k
}
K= *_i32(a,uint32(b)+16)
x=K+f<<5
e= *_i32(a,uint32(x)+24)
if e!=0{goto l
}
O= *_i64(a,uint32(x)+16)
*_i64(a,uint32(l1))=O
m:k=4
goto b
i:I= *_i32(a,uint32(b)+16)
i=c
j=I+c<<5+8
n:J=int32(*_u8(a,uint32(j)))
if J!=0{f=i
goto d
}
v=1
w=i+v
if d!=w{i=w
j=j+32
goto n
}
k=v
goto b
o:G= *_i32(a,uint32(b)+16)
g=c
h=G+c<<4+8
p:H=int32(*_u8(a,uint32(h)))
if H!=0{f=g
goto d
}
t=1
u=g+t
if d!=u{g=u
h=h+16
goto p
}
k=t
goto b
h:if uint32(c)<uint32(d){goto o
}
*_i32(a,uint32(l1)+8)=1
goto a
j: *_i32(a,uint32(l1)+8)=1
goto a
k: *_i64(a,uint32(l1))=base.I64_extend_i32_u(f)
goto m
l: *_i32(a,uint32(l1))=e
L=int32(*_u8(a,uint32(e)+4))
if L&64==0{N= *_i32(a,uint32(e))
*_i32(a,uint32(e))=N+1
*_i32(a,uint32(l1)+8)=262
goto a
}
*_i32(a,uint32(l1)+8)=6
goto a
}
func Fn8090(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,c,g,h,i,j,k,l,n,o,p,b,q int32
d=int32(*_u8(a,uint32(l0-32)))
if d&1!=0{goto b
}
c=l0-56
switch l1-1{case 0:goto c
default:case 2,3:goto d
}
g=Fn13591(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:e=Fn13591(m,l0,l1)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
d:o=Fn8039(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b= *_i32(a,uint32(o))
q= *_i32(a,uint32(b))
*_i32(a,uint32(b))=q+1
return b
c:i=Fn8039(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(i))
l=Fn13279(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return l
}
func Fn8095(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g,h,c,i,j int32
d=m.G0
b=d-16
m.G0=b
e=int32(*_u8(a,uint32(l0-32)))
if e&2==0{goto a
}
f=Fn13588(m,l0,l1,2,0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if f!=0{goto a
}
*_i32(a,uint32(b))=l1
h= *_i32(a,uint32(l1)+4)
if h&64!=0{goto c
}
c=262
d: *_i32(a,uint32(b)+8)=c
Fn8049(m,1,l0,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
e:m.G0=b+16
return
a:Fn13569(m,l0,l1,l2)
a=m.M
j=m.ExcPending
if j==0{goto e
}
b:return
c:c=6
goto d
}
func Fn8133(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8134(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,1,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8135(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,2,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8136(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,3,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8137(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,4,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8138(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,5,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8139(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,6,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8140(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,7,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8141(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,8,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8142(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,9,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8143(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,10,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8144(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,11,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8145(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,12,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8146(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,13,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8147(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
d=b+8
if d!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[38]))=j
*(*int32)(unsafe.Add(a,_consts[39]))=1
k= *_i32(a,uint32(c-4152))
Fn8864(m,k,14,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
o= *_i64(a,uint32(b+8))
*(*int64)(unsafe.Add(a,_consts[38]))=base.I64_rotl(o,int64(32))
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
d:n= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(d))=base.I64_rotl(n,int64(32))
goto e
}
func Fn8153(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e,f,g,h,i,j,k int32
d=m.G0
b=d-16
m.G0=b
c= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(c-4132))
*_i32(a,uint32(b)+12)=e
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
g=Fn11538(m,f,9603047,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!= -1{goto c
}
b:m.G0=b+16
return
a:return
c:i= *_i32(a,uint32(l0)+28)
j= *_i32(a,uint32(b)+12)
Fn8128(m,i,c-4168,0,j,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn8163(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(e-4124))
if b!=0{*_i32(a,uint32(l1))=b
f=int32(*_u8(a,uint32(b)+4))
if f&64!=0{*_i32(a,uint32(l1)+8)=6
return
}
g= *_i32(a,uint32(b))
*_i32(a,uint32(b))=g+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
h= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(l1))=h
return
}
func Fn8209(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,g,h,c,i int32
if l2!=0{goto b
}
f= *_i32(a,uint32(l1))
b=Fn11470(m,1,104)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+96)=f-4168
Fn13459(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c= *_i32(a,uint32(l1))
i= *_i32(a,uint32(c))
*_i32(a,uint32(c))=i+1
*_i32(a,uint32(b)+64)=23402544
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
func Fn8284(m*base.Module,l0 int32){a:=m.M
var d,b,e,f,c,h,g,i,j int32
d=l0-24
b= *_i32(a,uint32(d))
if b!=0{goto b
}
c:Fn13600(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
b: *_i32(a,uint32(d))=0
e=l0-32
f= *_i32(a,uint32(e))
*_i64(a,uint32(e))=0
if f!=0{goto d
}
e:Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto c
d:c=f<<4
f:Fn13803(m,c+(b-16))
a=m.M
h=m.ExcPending
if h!=0{goto a
}
g=c-16
if g!=0{c=g
goto f
}
goto e
a:return
}
func Fn8315(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,c,i,d,e,f,j,k,l,n,o int32
_,_=k,n
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
b=16
c=l0+b
i= *_i32(a,uint32(c))
d= *_i32(a,uint32(i-b))
e= *_i32(a,uint32(d)+20)
if e&1!=0{goto c
}
if e&2==0{goto d
}
f=9478948
e:j= *(*int32)(unsafe.Add(a,_consts[37]))
k=Fn11970(m,j,f,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
d:n=Fn8297(m,d,0,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
c:f=9477748
goto e
}
func Fn8432(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,i,b,j,c,k,d,l,n,o,p int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(b-56))
if j== -1{goto e
}
d= *_i32(a,uint32(b-104))
l= *_i32(a,uint32(d)+64)
n= *_i32(a,uint32(l)+16)
m.T0[n].(func(*base.Module,int32))(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto a
}
b:return
e:c=0
Fn13876(m,c,9057933,c)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
goto a
}
func Fn8485(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,o,d,e,f,b,v,p,w,h,i,x,q,y,j int32
var k,z,r,g,s,c,l,A,B,C,D,n,E int32
_=B
t= *_i32(a,uint32(l0)+28)
if t!=0{goto c
}
o= *_i32(a,uint32(l0)+16)
d=o-88
e=0
f= *_i32(a,uint32(d)+20)
b= *_i32(a,uint32(o-24))
v= *_i32(a,uint32(d)+8)
p=v&4
if p!=0{goto d
}
if uint32(f)<=uint32(b){c=e
goto a
}
y= *_i32(a,uint32(d)+16)
j=b
k=y+b<<5+8
e:z=int32(*_u8(a,uint32(k)))
if z!=0{g=j
goto b
}
r=j+1
if f!=r{j=r
k=k+32
goto e
}
c=e
a:l=c
f:if l==0{goto g
}
D= *_i32(a,uint32(l))
n= *_i32(a,uint32(D))
E= *_i32(a,uint32(n))
*_i32(a,uint32(n))=E+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=n
return
c:Fn11501(m)
a=m.M
u=m.ExcPending
if u==0{return
}
h:return
b:if uint32(f)<=uint32(g){c=e
goto a
}
s= *_i32(a,uint32(d)+16)
if p!=0{goto i
}
c=s+g<<5
goto a
d:if uint32(f)<=uint32(b){c=e
goto a
}
w= *_i32(a,uint32(d)+16)
h=b
i=w+b<<4+8
j:x=int32(*_u8(a,uint32(i)))
if x!=0{g=h
goto b
}
q=h+1
if f!=q{h=q
i=i+16
goto j
}
c=e
goto a
i:l=s+g<<4
goto f
g:A= *(*int32)(unsafe.Add(a,_consts[37]))
B=Fn11970(m,A,8640664,0)
a=m.M
C=m.ExcPending
if C!=0{goto h
}
return
}
func Fn9002(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,d,h,i,j,k,l,n int32
_=l
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b))=l1
f=int32(*_u8(a,uint32(l1)+4))
if f&64!=0{goto b
}
g= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=g+1
c=262
c: *_i32(a,uint32(b)+8)=c
d= *_i32(a,uint32(l0))
h= *_i32(a,uint32(d)+20)
i= *_i32(a,uint32(h)+56)
j=m.T0[i].(func(*base.Module,int32)int32)(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn13293(m,j,8940735,27,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
m.G0=b+16
return
b:c=6
goto c
a:return
}
func Fn9040(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,c,g,d,h int32
e= *_i32(a,uint32(l0)+28)
if e!=0{Fn11501(m)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-40))
g= *_i32(a,uint32(b-36))
d= *_i32(a,uint32(b-32))
*_i32(a,uint32(l1)+8)=d
*_i32(a,uint32(l1)+4)=g
*_i32(a,uint32(l1))=c
if d&65280!=0{h= *_i32(a,uint32(c))
*_i32(a,uint32(c))=h+1
}else{}
return
}
func Fn9415(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-32
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+12))=a+19
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+20
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+24
*(*int32)(unsafe.Add(b,uint32(a)))=a+28
e=Fn11538(m,d,9136273,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
if e!= -1{*(*int32)(unsafe.Add(b,uint32(l1)+8))=4
*(*int64)(unsafe.Add(b,uint32(l1)))=0
}else{}
m.G0=a+32
return
}
func Fn9447(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,i,j,c,f,k,g,h,d,l int32
b= *_i32(a,uint32(l0)+28)
if b==0{goto d
}
j=int32(*_u8(a,uint32(l0)+27))
if j&8!=0{goto e
}
if 0<b{goto f
}
a:return
b:d=0
Fn11503(m,h,b,d,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
return
d:e=1
Fn11502(m,e,-1)
a=m.M
i=m.ExcPending
if i==0{h=e
goto b
}
c:return
e:h=10
goto b
f:c=l0+48
f=b
g:Fn9446(m,c,1)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
g=f-1
if g!=0{c=c+16
f=g
goto g
}
goto a
goto a
}
func Fn9449(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,i,j,c,f,k,g,h,d,l int32
b= *_i32(a,uint32(l0)+28)
if b==0{goto d
}
j=int32(*_u8(a,uint32(l0)+27))
if j&8!=0{goto e
}
if 0<b{goto f
}
a:return
b:d=0
Fn11503(m,h,b,d,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
return
d:e=1
Fn11502(m,e,-1)
a=m.M
i=m.ExcPending
if i==0{h=e
goto b
}
c:return
e:h=10
goto b
f:c=l0+48
f=b
g:Fn9448(m,c,1)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
g=f-1
if g!=0{c=c+16
f=g
goto g
}
goto a
goto a
}
func Fn9488(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,c,n,d int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
g= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=b+12
h=Fn11538(m,f,9242667,b)
a=m.M
i=m.ExcPending
if i!=0{return
}
if h!= -1{j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(j))
l= *_i32(a,uint32(k-8))
c=0
n=Fn14146(m,l,c,c)
a=m.M
if n!=0{d=2
}else{d=3
}
*_i32(a,uint32(l1)+8)=d
}else{}
m.G0=b+16
return
}
func Fn9561(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,c,j,k,d,l,e,n,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-4))
if c!=0{goto b
}
d=9022647
c:Fn13876(m,0,d,0)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
d:return
e:e= *_i32(a,uint32(b-16))
if e==0{goto f
}
n= *_i32(a,uint32(e)+44)
f=n
g:if f==2{goto h
}
g=2
i: *_i32(a,uint32(l1)+8)=g
return
b:j= *_i32(a,uint32(b-8))
k= *_i32(a,uint32(c)+12)
if j==k{goto e
}
d=9047372
goto c
f:f=0
goto g
h:g=3
goto i
}
func Fn9563(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,c,j,k,d,l,e,n,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-4))
if c!=0{goto b
}
d=9022647
c:Fn13876(m,0,d,0)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
d:return
e:e= *_i32(a,uint32(b-16))
if e==0{goto f
}
n= *_i32(a,uint32(e)+44)
f=n
g:if f==4{goto h
}
g=2
i: *_i32(a,uint32(l1)+8)=g
return
b:j= *_i32(a,uint32(b-8))
k= *_i32(a,uint32(c)+12)
if j==k{goto e
}
d=9047372
goto c
f:f=0
goto g
h:g=3
goto i
}
func Fn9564(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,c,j,k,d,l,e,n,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-4))
if c!=0{goto b
}
d=9022647
c:Fn13876(m,0,d,0)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
d:return
e:e= *_i32(a,uint32(b-16))
if e==0{goto f
}
n= *_i32(a,uint32(e)+44)
f=n
g:if f==11{goto h
}
g=2
i: *_i32(a,uint32(l1)+8)=g
return
b:j= *_i32(a,uint32(b-8))
k= *_i32(a,uint32(c)+12)
if j==k{goto e
}
d=9047372
goto c
f:f=0
goto g
h:g=3
goto i
}
func Fn9565(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,c,j,k,d,l,e,n,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-4))
if c!=0{goto b
}
d=9022647
c:Fn13876(m,0,d,0)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
d:return
e:e= *_i32(a,uint32(b-16))
if e==0{goto f
}
n= *_i32(a,uint32(e)+44)
f=n
g:if f==10{goto h
}
g=2
i: *_i32(a,uint32(l1)+8)=g
return
b:j= *_i32(a,uint32(b-8))
k= *_i32(a,uint32(c)+12)
if j==k{goto e
}
d=9047372
goto c
f:f=0
goto g
h:g=3
goto i
}
func Fn9566(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,c,j,k,d,l,e,n,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-4))
if c!=0{goto b
}
d=9022647
c:Fn13876(m,0,d,0)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
d:return
e:e= *_i32(a,uint32(b-16))
if e==0{goto f
}
n= *_i32(a,uint32(e)+44)
f=n
g:if f==12{goto h
}
g=2
i: *_i32(a,uint32(l1)+8)=g
return
b:j= *_i32(a,uint32(b-8))
k= *_i32(a,uint32(c)+12)
if j==k{goto e
}
d=9047372
goto c
f:f=0
goto g
h:g=3
goto i
}
func Fn9591(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,g,h,i,j,k,c,d int32
var l int64
e=int32(*_u8(a,uint32(l1)+8))
if e!=0{goto b
}
d=0
c:return d
b:if l0==0{goto d
}
b= *_i32(a,uint32(l0))
g= *_i32(a,uint32(b)+24)
if g!=0{goto e
}
Fn13804(m,b+8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
l= *_i64(a,uint32(l1))
j= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+16)=j
*_i64(a,uint32(b)+8)=l
f:k= *(*int32)(unsafe.Add(a,_consts[11]))
if k!=0{goto g
}
c=0
h:d=c
goto c
d:Fn13803(m,l1)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
e:Fn11613(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto f
g:c= -1
goto h
}
func Fn9882(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l int32
_,_=f,i
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0))
switch d-1{case 0:goto c
case 1:goto d
default:}
k= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b))=k
Fn9927(m,7,0,9296876,9567204,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:m.G0=b+16
return
d:h= *_i32(a,uint32(l0)+8)
i=Fn15038(m,h,3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
c:e= *_i32(a,uint32(l0)+4)
f=Fn37926(m,e)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
}
func Fn9953(m*base.Module,l0 int32)int32{a:=m.M
var g,c,b,e,f,d,h int32
g=0
c=Fn37997(m,l0)
a=m.M
b=Fn38022(m,20)
a=m.M
*_u8(a,uint32(b)+16)=uint8(g)
e=1
*_i32(a,uint32(b)+12)=e
f=c+e
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=c
d=Fn38022(m,f)
a=m.M
*_i32(a,uint32(b)+8)=d
if c!=0{base.MemoryCopy(m,d,l0,c)
}else{}
h=0
*_u8(a,uint32(c+d))=uint8(h)
return b
}
func Fn9954(m*base.Module,l0 int32)int32{a:=m.M
var g,b,e,c,f,d,h,i int32
g=0
b=Fn38022(m,20)
a=m.M
*_u8(a,uint32(b)+16)=uint8(g)
e=1
*_i32(a,uint32(b)+12)=e
c= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=c
f=c+e
*_i32(a,uint32(b)+4)=f
d=Fn38022(m,f)
a=m.M
*_i32(a,uint32(b)+8)=d
if c!=0{h= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,d,h,c)
}else{}
i=0
*_u8(a,uint32(c+d))=uint8(i)
return b
}
func Fn9978(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,d,c,i,j,b,g,h,e,k,l,n,o,p,f int32
var q,t,u,v,w int32
r=0
s=m.G0
d=s-16
m.G0=d
*_i32(a,uint32(d)+12)=l0
c=Fn38022(m,20)
a=m.M
*_u8(a,uint32(c)+16)=uint8(r)
*_i64(a,uint32(c)+8)=4294967296
*_i64(a,uint32(c))=0
if l2==0{goto c
}
Fn9977(m,d+12,c,1,l1,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:m.G0=d+16
return c
c:i=1
j=0
b=Fn38022(m,36)
a=m.M
*_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+12)=j
*_i64(a,uint32(b)+16)=0
g= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(b))=g
h= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(b)+4)=h
e= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(b)+8)=e
if g== -1{goto e
}
if 0<g{goto f
}
k=j
g: *_i32(a,uint32(b))=k
f:if h== -1{goto h
}
l=0
if l<h{goto i
}
n=l
j: *_i32(a,uint32(b)+4)=n
i:o=1023
if e== -1{f=o
goto b
}
if 1023<e{f=o
goto b
}
p=0
if p<e{q=e
goto k
}
f=p
b: *_i32(a,uint32(b)+8)=f
q=f
k:t=Fn38024(m,q+1,16)
a=m.M
*_i32(a,uint32(b)+32)=0
*_i32(a,uint32(b)+28)=t
Fn9977(m,d+12,c,i,l1,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+28)
Fn38023(m,v)
a=m.M
Fn38023(m,b)
a=m.M
goto d
e:k=2147483647
goto g
h:n=2147483647
goto j
a:return 0
}
func Fn9991(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,f,b,c,g,h,d,l,i,e,j int32
k=0
f=20
b=Fn38022(m,f)
a=m.M
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
c=Fn38022(m,f)
a=m.M
*_u8(a,uint32(c)+16)=uint8(k)
g=1
*_i32(a,uint32(c)+12)=g
h=l4+g
*_i32(a,uint32(c)+4)=h
*_i32(a,uint32(c))=l4
d=Fn38022(m,h)
a=m.M
*_i32(a,uint32(c)+8)=d
if l4!=0{base.MemoryCopy(m,d,l3,l4)
}else{}
l=0
*_u8(a,uint32(l4+d))=uint8(l)
i=0
*_i32(a,uint32(b)+16)=i
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=c
if l5!=0{Fn38023(m,l3)
a=m.M
}else{}
e=l0+8
for{j= *_i32(a,uint32(e))
if j!=0{e=j+12
continue
}
break
break
}
*_i32(a,uint32(e))=b
return
}
func Fn10131(m*base.Module,l0 int32){a:=m.M
var f,c,b,d,g,e,h int32
f= *_i32(a,uint32(l0)+4)
c=f-1
*_i32(a,uint32(l0)+4)=c
if c==0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(b)+4)
if d&64!=0{goto a
}
g= *_i32(a,uint32(b))
e=g-1
*_i32(a,uint32(b))=e
if e!=0{goto a
}
if d&128!=0{goto d
}
Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
a:Fn38023(m,l0)
a=m.M
goto c
d:Fn38023(m,b)
a=m.M
goto a
e:return
}
func Fn10141(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h int32
c=m.G0
b=c-16
m.G0=b
d=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if d&1==0{goto b
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if f==1{goto c
}
a:h=1
*(*uint8)(unsafe.Add(a,_consts[46]))=uint8(h)
d:m.G0=b+16
return
b: *_i32(a,uint32(b))=8690115
Fn13870(m,2,9565637,b)
a=m.M
e=m.ExcPending
if e==0{goto d
}
e:return
c:Fn13870(m,8,9033635,0)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
goto a
goto a
}
func Fn10199(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
Fn9881(m,e,9790829,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0))
Fn9881(m,g,9339130,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0))
Fn9881(m,i,9339117,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0))
Fn9881(m,k,9778584,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
Fn9882(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=m.G0
m.G0=p+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn10283(m*base.Module,l0 int32){a:=m.M
var h,b,c,d,i,e,j,f,g,k int32
Fn13600(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=l0-16
c=l0-12
d= *_i32(a,uint32(c))
if d!=0{goto b
}
c:e= *_i32(a,uint32(b))
if e!=0{goto d
}
e:f=l0-8
g= *_i32(a,uint32(f))
if g!=0{goto f
}
g:return
a:return
b:Fn15548(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(c))=0
goto c
d:Fn15716(m,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b))=0
goto e
f:Fn15790(m,g)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(f))=0
goto g
}
func Fn10405(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,c int32
var i,j int64
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
f=Fn11538(m,e,8805266,b)
a=m.M
g=m.ExcPending
if g!=0{return
}
if f!= -1{h= *_i32(a,uint32(l0)+16)
c=h-32
i= *_i64(a,uint32(c))
j= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c))=j
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=i
}else{}
m.G0=b+16
return
}
func Fn10469(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,b,i,j,k,d,l,n,o,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
h= *_i32(a,uint32(l0)+16)
c=h-32
b= *_i32(a,uint32(c))
if b!=0{goto c
}
d:Fn13880(m,8521288,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
e:k=int32(*_u8(a,uint32(b)+14))
if k==1{goto f
}
n=Fn10466(m,c,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto g
}
e=2
h: *_i32(a,uint32(l1)+8)=e
return
c:i= *_i32(a,uint32(b))
if i!=0{goto e
}
goto d
f:d=0
Fn13876(m,d,9049254,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
g:e=3
goto h
}
func Fn10511(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,b,i,j,d,k,l,n,e,o int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-32))
if c!=0{goto c
}
d:Fn13880(m,8521288,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
e:j=int32(*_u8(a,uint32(c)+14))
if j==1{goto f
}
l=int32(*_u8(a,uint32(b)+40))
if l==1{goto g
}
h:o= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+24)=o
*_i32(a,uint32(l1)+8)=3
return
c:b= *_i32(a,uint32(c))
if b!=0{goto e
}
goto d
f:d=0
Fn13876(m,d,9049254,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
g:n= *_i32(a,uint32(b)+36)
Fn37516(m,n)
a=m.M
e=0
*_u8(a,uint32(b)+40)=uint8(e)
*_i32(a,uint32(b)+36)=e
goto h
}
func Fn10571(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var d int64
var e,b,c,f,g,h,i,j,k,l,n int32
d=l1
e=m.G0
b=e-16
m.G0=b
c= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(c)+72)
*_u32(a,uint32(b)+12)=uint32(d)
g= *_i32(a,uint32(l0)+136)
h= *_i32(a,uint32(l0)+88)
i= *_i32(a,uint32(l0)+788)
j= *_i32(a,uint32(l0)+864)
k= *_i32(a,uint32(j)+180)
l=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,c,25,b+12,4,0,l0+700,g,h,i,k,l0)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
m.G0=b+16
return l
}
func Fn10639(m*base.Module,l0 int32)int32{a:=m.M
var c,g,b,h,i,d,j,e,k,f,l,n int32
_=h
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+12)=c
h=Fn13850(m,b+12,c,8607061,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= *_i32(a,uint32(b)+12)
j=Fn37997(m,d)
a=m.M
e=Fn13251(m,28085920,d,j)
a=m.M
if e!=0{goto b
}
f=0
c:l= *_i32(a,uint32(b)+12)
Fn11415(m,l)
a=m.M
n=m.ExcPending
if n==0{m.G0=b+16
return f
}
a:return 0
b:k= *_i32(a,uint32(e))
f=k
goto c
}
func Fn10761(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e,f,g int32
c= *(*int32)(unsafe.Add(a,_consts[47]))
b=m.T0[c].(func(*base.Module,int32)int32)(m,32)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+28)=8335
*_i32(a,uint32(b)+24)=8336
*_i32(a,uint32(b)+20)=8337
*_i32(a,uint32(b)+16)=8338
e= *(*int32)(unsafe.Add(a,_consts[47]))
f=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b))=f
*_i32(a,uint32(b)+8)=l0
*_i32(a,uint32(b)+4)=0
return b
}
a:return 0
}
func Fn10804(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n int32
var o,p int64
_,_=h,l
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
b=e-16
m.G0=b
o= *(*int64)(unsafe.Add(a,_consts[48]))
*_u32(a,uint32(b)+12)=uint32(o)
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+96)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,203,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
p= *(*int64)(unsafe.Add(a,_consts[49]))
*_u32(a,uint32(b)+12)=uint32(p)
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+96)
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l0,11,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn10949(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var S,b,j,y,z,T,A,B,C,U,V,k,D,l,W,E int32
var F,G,c,X,n,d,e,o,H,p,I,J,q,f,g,r int32
var K,L,N,s,h,t,O,u,P,Q,v,i,w,R,x int32
S=m.G0
b=S-1024
m.G0=b
if l1==0{goto e
}
k=Fn37789(m,l0)
a=m.M
D=Fn37997(m,k)
a=m.M
if uint32(l2)<=uint32(D){goto f
}
E=D+1
if E!=0{goto g
}
h:F=0
i:G=F
j:if G==0{x=l1
goto a
}
c=8646096
if(l1^c)&3!=0{goto k
}
if base.B2i32(l2!=0)==0{v=l1
goto b
}
X=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
if X==0{goto l
}
if uint32(l2)<4{f=l2
g=l1
r=c
goto c
}
n=l2
d=l1
e=c
m:o= *_i32(a,uint32(e))
H= -2139062144
if(16843008-o|o)&H!=H{K=n
L=d
N=e
goto n
}
*_i32(a,uint32(d))=o
p=4
I=d+p
J=e+p
q=n-p
if 3<uint32(q){n=q
d=I
e=J
goto m
}
f=q
g=I
r=J
c:if f==0{v=g
goto b
}
K=f
L=g
N=r
n:s=K
h=L
t=N
o:O=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(h))=uint8(O)
if O==0{goto p
}
u=1
P=h+u
Q=s-u
if Q!=0{s=Q
h=P
t=t+u
goto o
}
v=P
b:i=0
w=v
d:if i!=0{goto q
}
r:R=0
*_u8(a,uint32(l1+(l2-base.B2i32(l2!=R))))=uint8(R)
x=l1
a:m.G0=b+1024
return x
e:j=Fn37789(m,l0)
a=m.M
y=Fn37997(m,j)
a=m.M
if 1024<=uint32(y){goto s
}
A=y+1
if A!=0{goto t
}
u:B=0
v:if B!=0{goto w
}
C=b
x:U=Fn11471(m,C)
a=m.M
V=m.ExcPending
if V!=0{goto y
}
x=U
goto a
s:z=1023
base.MemoryCopy(m,b,j,z)
T=0
*_u8(a,uint32(b+z))=uint8(T)
B=68
goto v
t:base.MemoryCopy(m,b,j,A)
goto u
w:C=8646096
goto x
y:return 0
f:if l2==0{F=68
goto i
}
l=l2-1
if l!=0{goto z
}
A:W=0
*_u8(a,uint32(l1+l))=uint8(W)
G=68
goto j
z:base.MemoryCopy(m,l1,k,l)
goto A
g:base.MemoryCopy(m,l1,k,E)
goto h
k:f=l2
g=l1
r=c
goto c
l:i=l2
w=l1
goto d
p:i=s
w=h
goto d
q:base.MemoryFill(m,w,int32(0),i)
goto r
}
func Fn10950(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,c,g,h,i int32
var d,j int64
b=Fn11437(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
d=0
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
f=1
*_u8(a,uint32(b)+4)=uint8(f)
j= *(*int64)(unsafe.Add(a,_consts[51]))
*_i64(a,uint32(b)+8)=j
*_i32(a,uint32(b))=l0
c=Fn11205(m,23673620,b,0,9510924)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c==0{goto b
}
i= *_i32(a,uint32(c)+100)
*_i32(a,uint32(c)+100)=i|16
return c
a:return 0
b:Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return c
}
func Fn11085(m*base.Module,l0 int64,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var d,e,f,a,g,i int32
var b,h int64
if l2==88{d=23672576
}else{d=23672544
}
e= -1
b=l0
f=0
for{a=f-1
g=a+l3
i=int32(*(*uint8)(unsafe.Add(c,uint32(d+base.I32_wrap_i64(b)&int32(int64(e<<(uint(l1)%32))^int64(e))))))
*(*uint8)(unsafe.Add(c,uint32(g)))=uint8(i)
h=int64(uint64(b)>>(uint(base.I64_extend_i32_u(l1))%64))
if h!=0{b=h
f=a
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(l4)))=0-a
return g
}
func Fn11123(m*base.Module,l0 int32){a:=m.M
var c,e,d,f,b,g,h int32
c= *_i32(a,uint32(l0)+4)
if c!=0{goto b
}
d= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+8)
if f==0{b=d
goto a
}
*_i32(a,uint32(f))=d
b=d
a:if b==0{goto c
}
h=b
d: *_i32(a,uint32(h)+4)=c
e: *_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
return
b:e= *_i32(a,uint32(l0))
*_i32(a,uint32(c))=e
b=e
goto a
c:g= *_i32(a,uint32(l0)+8)
if g==0{goto e
}
h=g
goto d
}
func Fn11144(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,c int32
var d,g int64
b= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,l1,int32(0),int32(144))
*_i64(a,uint32(l1)+72)=0
d= -1
*_i64(a,uint32(l1)+40)=d
*_i64(a,uint32(l1)+16)=1
*_i64(a,uint32(l1)+64)=d
*_i32(a,uint32(l1)+56)= -1
*_i64(a,uint32(l1))=12
e= *_i32(a,uint32(b))
g=int64(*_u32(a,uint32(e)+16))
*_i64(a,uint32(l1)+48)=g
f= *_i32(a,uint32(b)+8)
if f&1!=0{c=33060
}else{c=33206
}
*_i32(a,uint32(l1)+24)=c
return 0
}
func Fn11180(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,h,b,e,f,g,i,c int32
d= -1
if l2!=4097{c=d
goto a
}
h= *_i32(a,uint32(l0)+4)
b=Fn37726(m,h)
a=m.M
if b==0{goto b
}
e=b+9
f=Fn37997(m,e)
a=m.M
if 4095<uint32(f){c=d
goto a
}
g=f+1
if g!=0{goto c
}
d:i=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(l1)+uint32(_consts[52]))=uint8(i)
c=4097
a:return c
b:return 0
c:base.MemoryCopy(m,l1,e,g)
goto d
}
func Fn11193(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var c,h,b,i,j,d,k,l,e,f,n,g,o int32
c=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=l6
i=Fn13851(m,c,l5,l6)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d= *_i32(a,uint32(l0)+56)
if d!=0{goto b
}
e=8783558
c:f= *_i32(a,uint32(l0)+116)
if f!=0{goto d
}
g=c
e:Fn11190(m,e,g,l1,l2,l3,l4,i)
a=m.M
o=m.ExcPending
if o==0{m.G0=b+16
return
}
a:return
b:k= *_i32(a,uint32(d))
l= *_i32(a,uint32(k)+20)
e=l
goto c
d:n= *_i32(a,uint32(f)+20)
g=n
goto e
}
func Fn11196(m*base.Module,l0 int32){a:=m.M
var c,b,d,f,e,g,h,i,j,k,l int32
c= *_i32(a,uint32(l0))
b= *_i32(a,uint32(c))
d= *_i32(a,uint32(b)+4)
if d&64!=0{goto b
}
f= *_i32(a,uint32(b))
e=f-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
if d&128!=0{goto c
}
Fn11415(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b:h= *_i32(a,uint32(c)+8)
Fn11415(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(c)+12)
Fn11415(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11415(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
c:Fn38023(m,b)
a=m.M
goto b
a:return
}
func Fn11360(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var b,c,d,i,j,k,l,n,o,g,p,q,r,s,e,a int32
var t,u,h,f,v,w int32
if l0&7!=0{b=l0&1073741688|1073741952
}else{b=l0&1073741823
}
if b&192!=0{c=b|1073741824
}else{c=b
}
if c&768!=0{d=c| -1073741824
}else{d=c
}
if d&128!=0{i=0
if l2&1023==i{h=l2
f=i
}else{j=l2<<1&2|l2
if l0&538968071!=0{k=6291456
}else{k=4194304
}
if l0&12582912!=0{l=k
}else{l=6291456
}
if l3==0{h=j
f=l
}else{if l1&572!=0{if l0&538968071!=0{n=6291456
}else{n=4194304
}
if l0&12582912!=0{o=n
}else{o=6291456
}
g=o
}else{g=0
}
if l1&64==0{e=g
}else{p=g|8388608
if l3==1{e=p
}else{if l0&7!=0{q=10485760
}else{q=p
}
if l0&538968064!=0{r=6291456
}else{r=4194304
}
if l0&12582912!=0{s=r
}else{s=6291456
}
e=q|s
}
}
if l1&3!=0{a=e|8388608
}else{a=e
}
if a&8388608!=0{t=a|4194304
}else{t=a
}
if l0&2097152!=0{u=t
}else{u=a
}
h=j
f=u
}
}
if f&14680064!=0{v=h<<10&1046528
}else{v=0
}
w=f|v|d
}else{w=d
}
return w
}
func Fn11378(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,g,d,h,e,f,i,j int32
var k int64
b= *_i32(a,uint32(l0)+116)
c=b+1
*_i32(a,uint32(l0)+116)=c
g= *_i32(a,uint32(l0)+124)
d=Fn11463(m,g,c<<4)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
*_i32(a,uint32(l0)+124)=d
k= *_i64(a,uint32(l1))
e=b<<4
f=d+e
i= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(f)+8)=i
*_i64(a,uint32(f))=k
j= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(j+e)+12)=0
return b
}
func Fn11391(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,f,g,h,i,j,b,d,k,l,n,e,o,p int32
c=0
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
m.T0[l1].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+120)
if j!=0{goto d
}
b:p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:b=c
d=c
e:k= *_i32(a,uint32(l0)+128)
l= *_i32(a,uint32(k+b))
Fn11391(m,l,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=d+1
o= *_i32(a,uint32(l0)+120)
if uint32(e)<uint32(o){b=b+4
d=e
goto e
}
goto b
goto b
}
func Fn11419(m*base.Module,l0 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
Fn11411(m,9517845,l0)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn11533(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,c,d,i,j,k,e,l,f,g int32
h= *(*int32)(unsafe.Add(a,_consts[53]))
b= *_i32(a,uint32(h)+32)
if b==0{goto a
}
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
d=0
i= *_i32(a,uint32(c)+4)
if i<d{g=d
goto c
}
a:j=Fn11525(m,l0,l2,l3)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j==0{goto d
}
f=0
e: *_i32(a,uint32(l1))=f
g=1
c:return g
b:return 0
d:e=Fn11521(m,l0,l3)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if e!=0{*_i64(a,uint32(l2))=0
f=e
goto e
}
return 0
}
func Fn11598(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,b,f,g,h,c,i,o,d,e,j,p,k,q,l int32
n=m.G0
b=n-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
if l1!=0{goto a
}
b:m.G0=b+16
return
a:f=l1
c:g= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=g+4
h= *_i32(a,uint32(g))
c= *(*int32)(unsafe.Add(a,_consts[54]))
if h==c{goto d
}
e:Fn13369(m,l0,h)
a=m.M
q=m.ExcPending
if q!=0{goto f
}
g:l=f-1
if l!=0{f=l
goto c
}
goto b
d:i= *_i32(a,uint32(l0)+312)
if i==0{goto h
}
o= *_i32(a,uint32(l0)+328)
d=o
e=i-1
i:j= *_i32(a,uint32(d))
p=base.B2i32(j==c)
if j==c{goto j
}
if e!=0{d=d+4
e=e-1
goto i
}
j:k=p
k:if k!=0{goto g
}
goto e
h:k=0
goto k
f:return
}
func Fn11603(m*base.Module,l0 int32){a:=m.M
var b,f,c,g,h,e,i,j,d,k int32
b= *_i32(a,uint32(l0))
if b==0{goto b
}
f=int32(*_u8(a,uint32(b)+6))
if f&4==0{goto b
}
c= *_i32(a,uint32(b)+8)
if c==0{d=b
goto a
}
g=int32(*_u8(a,uint32(c)+4))
if g&64!=0{d=b
goto a
}
h= *_i32(a,uint32(c))
e=h-1
*_i32(a,uint32(c))=e
if e!=0{d=b
goto a
}
Fn11415(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
j= *_i32(a,uint32(l0))
d=j
a:Fn13573(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
*_i32(a,uint32(l0))=0
b:return
c:return
}
func Fn11607(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,e,b,f,h,g,d,i,j,k,l int32
c=0
e= *(*int32)(unsafe.Add(a,_consts[53]))
if e==c{d=c
goto a
}
b=e
d:f= *_i32(a,uint32(b)+12)
if f==0{goto b
}
h=int32(*_u8(a,uint32(f)))
if h==1{goto b
}
d=b
a:i=Fn11537(m,l0,l1,d,l2,l4,l5)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
if l3!=0{goto e
}
f:return i
g:d=c
goto a
b:g= *_i32(a,uint32(b)+32)
if g!=0{b=g
goto d
}
goto g
c:return 0
e:k=Fn11604(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
*_i32(a,uint32(l3))=k
goto f
}
func Fn11714(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,h,b,g,d,c,i,j,k,e int32
f=0
h=m.G0
b=h-16
m.G0=b
if l1!=1{e=f
goto b
}
g= *_i32(a,uint32(l2)+16)
if g&2==0{goto c
}
*_i32(a,uint32(l2)+16)=g|2048
e=f
b:m.G0=b+16
return e
c:d= *_i32(a,uint32(l2)+16)
if d&2!=0{goto d
}
if d&1!=0{goto e
}
if d&268435456!=0{goto f
}
c=8549002
a:i= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=c
j=Fn13852(m,0,9201657,b)
a=m.M
k=m.ExcPending
if k!=0{goto g
}
e=j
goto b
d:c=8502413
goto a
e:c=8995714
goto a
f:c=8769402
goto a
g:return 0
}
func Fn11787(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i int32
c=m.G0
a=c-32
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+24))=1
*(*int64)(unsafe.Add(b,uint32(a)+16))=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+24
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+16
e=Fn11538(m,d,8792742,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=a+32
return
a:return
c:g= *(*int32)(unsafe.Add(b,uint32(a)+24))
h= *(*int32)(unsafe.Add(b,uint32(a)+16))
Fn11786(m,l1,1,g,h)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn11821(m*base.Module,l0 int32){a:=m.M
var b,c,e,d,f int32
b= *(*int32)(unsafe.Add(a,_consts[55]))
if b==0{goto a
}
c= *_i32(a,uint32(b)+4)
if c&64!=0{goto a
}
e= *_i32(a,uint32(b))
d=e-1
*_i32(a,uint32(b))=d
if d!=0{goto a
}
if c&128!=0{goto b
}
Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
a: *(*int32)(unsafe.Add(a,_consts[55]))=l0
return
b:Fn38023(m,b)
a=m.M
*(*int32)(unsafe.Add(a,_consts[55]))=l0
return
c:return
}
func Fn11936(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32)int32{b:=m.M
var c,d,e,a,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
a=e-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=4
*(*int64)(unsafe.Add(b,uint32(a)))=l2
*(*int32)(unsafe.Add(b,uint32(a)+12))=l3&255|l4<<8
f= *(*int32)(unsafe.Add(b,_consts[56]))
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l3&1)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=g
i=Fn11933(m,a)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
m.G0=a+32
return i
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn12014(m*base.Module)int32{a:=m.M
var f,c,g,d,e,j,h,k,b,i int32
f= *(*int32)(unsafe.Add(a,_consts[57]))
if f!=0{b=f
goto a
}
c=0
g= *(*int32)(unsafe.Add(a,_consts[53]))
if g==c{b=c
goto a
}
d=g
b:e= *_i32(a,uint32(d)+12)
if e!=0{goto c
}
d:h= *_i32(a,uint32(d)+32)
if h!=0{d=h
goto b
}
b=c
a:if b!=0{goto e
}
i=9160371
f:return i
g:k= *_i32(a,uint32(e)+104)
b=k
goto a
c:j=int32(*_u8(a,uint32(e)))
if j!=1{goto g
}
goto d
e:i=b+20
goto f
}
func Fn12093(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,c,f,g,b,h,d,i,j,k int32
_=f
e=m.G0
c=e-16
m.G0=c
*_i32(a,uint32(c)+12)=0
f=Fn12092(m,l0,l1,l2,l3,c+12)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
b= *_i32(a,uint32(c)+12)
if b==0{goto a
}
h= *_i32(a,uint32(b))
d=h-1
*_i32(a,uint32(b))=d
if d==0{goto c
}
j= *_i32(a,uint32(b)+4)
if j&-1008!=0{goto a
}
Fn13207(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
a:m.G0=c+16
return
b:return
c:Fn13802(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
goto a
}
func Fn12131(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,j,b,k,c,l,d,n,o,p int32
_=h
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+8)
h=Fn13664(m,l0+e,f,l0+g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1)+8)
b=l0+j
k=int32(*_u8(a,uint32(b)+9))
if k==0{goto b
}
c= *_i32(a,uint32(b))
l= *_i32(a,uint32(c))
d=l-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
n= *_i32(a,uint32(b))
Fn13802(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:p= *_i32(a,uint32(l0))
return p+28
a:return 0
}
func Fn12133(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,j,b,k,c,l,d,n,o,p int32
_=h
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+8)
h=Fn13664(m,l0+e,l0+f,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1)+4)
b=l0+j
k=int32(*_u8(a,uint32(b)+9))
if k==0{goto b
}
c= *_i32(a,uint32(b))
l= *_i32(a,uint32(c))
d=l-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
n= *_i32(a,uint32(b))
Fn13802(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:p= *_i32(a,uint32(l0))
return p+28
a:return 0
}
func Fn12176(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,j,b,k,c,l,d,n,o,p int32
_=h
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+8)
h=Fn13662(m,l0+e,f,l0+g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1)+8)
b=l0+j
k=int32(*_u8(a,uint32(b)+9))
if k==0{goto b
}
c= *_i32(a,uint32(b))
l= *_i32(a,uint32(c))
d=l-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
n= *_i32(a,uint32(b))
Fn13802(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:p= *_i32(a,uint32(l0))
return p+28
a:return 0
}
func Fn12178(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,j,b,k,c,l,d,n,o,p int32
_=h
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+8)
h=Fn13662(m,l0+e,l0+f,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1)+4)
b=l0+j
k=int32(*_u8(a,uint32(b)+9))
if k==0{goto b
}
c= *_i32(a,uint32(b))
l= *_i32(a,uint32(c))
d=l-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
n= *_i32(a,uint32(b))
Fn13802(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:p= *_i32(a,uint32(l0))
return p+28
a:return 0
}
func Fn12191(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,j,b,k,c,l,d,n,o,p int32
_=h
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+8)
h=Fn13667(m,l0+e,l0+f,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1)+4)
b=l0+j
k=int32(*_u8(a,uint32(b)+9))
if k==0{goto b
}
c= *_i32(a,uint32(b))
l= *_i32(a,uint32(c))
d=l-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
n= *_i32(a,uint32(b))
Fn13802(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:p= *_i32(a,uint32(l0))
return p+28
a:return 0
}
func Fn12475(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,f,e,g,h,i int32
b= *_i32(a,uint32(l0)+8)
if b==0{}else{c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(c))
f= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=d
if e&65280==0{}else{g= *_i32(a,uint32(d))
*_i32(a,uint32(d))=g+1
}
}
h=Fn12476(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
return h
}
func Fn12583(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,b,j,c,k,d,l,n,o int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+8)
Fn11496(m,e,l0+f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+h)+8)=1
i= *_i32(a,uint32(l1)+8)
b=l0+i
j=int32(*_u8(a,uint32(b)+9))
if j==0{goto b
}
c= *_i32(a,uint32(b))
k= *_i32(a,uint32(c))
d=k-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
l= *_i32(a,uint32(b))
Fn13802(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:o= *_i32(a,uint32(l0))
return o+28
a:return 0
}
func Fn12603(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,c,j,d,k,l,n int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+8)
Fn12598(m,l0+e,l0+f,2,l1,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l1)+8)
b=l0+h
i=int32(*_u8(a,uint32(b)+9))
if i==0{goto b
}
c= *_i32(a,uint32(b))
j= *_i32(a,uint32(c))
d=j-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
k= *_i32(a,uint32(b))
Fn13802(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:n= *_i32(a,uint32(l0))
return n+28
a:return 0
}
func Fn12624(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,c,j,d,k,l,n int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+8)
Fn12619(m,l0+e,l0+f,2,l1,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l1)+8)
b=l0+h
i=int32(*_u8(a,uint32(b)+9))
if i==0{goto b
}
c= *_i32(a,uint32(b))
j= *_i32(a,uint32(c))
d=j-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
k= *_i32(a,uint32(b))
Fn13802(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:n= *_i32(a,uint32(l0))
return n+28
a:return 0
}
func Fn12645(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,c,j,d,k,l,n int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+8)
Fn12640(m,l0+e,l0+f,8,l1,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l1)+4)
b=l0+h
i=int32(*_u8(a,uint32(b)+9))
if i==0{goto b
}
c= *_i32(a,uint32(b))
j= *_i32(a,uint32(c))
d=j-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
k= *_i32(a,uint32(b))
Fn13802(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:n= *_i32(a,uint32(l0))
return n+28
a:return 0
}
func Fn12647(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,c,j,d,k,l,n int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+8)
Fn12640(m,l0+e,l0+f,2,l1,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l1)+8)
b=l0+h
i=int32(*_u8(a,uint32(b)+9))
if i==0{goto b
}
c= *_i32(a,uint32(b))
j= *_i32(a,uint32(c))
d=j-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
k= *_i32(a,uint32(b))
Fn13802(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:n= *_i32(a,uint32(l0))
return n+28
a:return 0
}
func Fn12704(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,c,j,d,k,l,n int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+8)
Fn12700(m,l0+e,l0+f,2,l1,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l1)+8)
b=l0+h
i=int32(*_u8(a,uint32(b)+9))
if i==0{goto b
}
c= *_i32(a,uint32(b))
j= *_i32(a,uint32(c))
d=j-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
k= *_i32(a,uint32(b))
Fn13802(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:n= *_i32(a,uint32(l0))
return n+28
a:return 0
}
func Fn12720(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,c,j,d,k,l,n int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+8)
Fn12716(m,l0+e,l0+f,2,l1,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l1)+8)
b=l0+h
i=int32(*_u8(a,uint32(b)+9))
if i==0{goto b
}
c= *_i32(a,uint32(b))
j= *_i32(a,uint32(c))
d=j-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
k= *_i32(a,uint32(b))
Fn13802(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:n= *_i32(a,uint32(l0))
return n+28
a:return 0
}
func Fn12799(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,b,h,i,d,e,j,k,l,f,n int32
var o int64
c= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l1)+12)
b=c+g
h= *_i32(a,uint32(c)+12)
i= *_i32(a,uint32(h))
d= *_i32(a,uint32(l1)+8)
e=1
if int32(uint32(i)>>(uint(d<<(uint(e)%32)+6)%32))&e!=0{j=Fn12794(m,l0,l1,d,b)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
return j
}
l= *_i32(a,uint32(l1)+4)
f=l0+l
o= *_i64(a,uint32(f))
n= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=n
*_i64(a,uint32(b))=o
return l1+28
}
func Fn12955(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,j,b,k,c,l,d,n,o,p int32
_=h
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+8)
h=Fn13684(m,l0+e,f,l0+g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1)+8)
b=l0+j
k=int32(*_u8(a,uint32(b)+9))
if k==0{goto b
}
c= *_i32(a,uint32(b))
l= *_i32(a,uint32(c))
d=l-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
n= *_i32(a,uint32(b))
Fn13802(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:p= *_i32(a,uint32(l0))
return p+28
a:return 0
}
func Fn12957(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,j,b,k,c,l,d,n,o,p int32
_=h
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+8)
h=Fn13684(m,l0+e,l0+f,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1)+4)
b=l0+j
k=int32(*_u8(a,uint32(b)+9))
if k==0{goto b
}
c= *_i32(a,uint32(b))
l= *_i32(a,uint32(c))
d=l-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
n= *_i32(a,uint32(b))
Fn13802(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:p= *_i32(a,uint32(l0))
return p+28
a:return 0
}
func Fn13038(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,e,l,w,b,f,x,n,g,o,c,d,p,y int32
var z,q,h,r,i,j,A,B,k,C int32
var s,D int64
t= *_i32(a,uint32(l0)+40)
u= *_i32(a,uint32(l1)+16)
v= *_i32(a,uint32(t+u))
e=v
d:if e==2{C= *_i32(a,uint32(l1)+8)
return C
}
if e==1{goto e
}
l= *(*int32)(unsafe.Add(a,_consts[58]))
w= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(w))
f= *_i32(a,uint32(l)+16)
x= *_i32(a,uint32(l)+12)
s= *_i64(a,uint32(b)+8)
n= *_i32(a,uint32(f+(x|base.I32_wrap_i64(s))<<2))
if n== -1{goto f
}
g=n+f
o= *_i32(a,uint32(g)+24)
if o==b{i=g
goto b
}
c=g
d=o
g:D= *_i64(a,uint32(c)+16)
if D!=s{goto a
}
if d==0{goto a
}
p= *_i32(a,uint32(d)+16)
y= *_i32(a,uint32(b)+16)
if p!=y{goto a
}
z=Fn37983(m,d+20,b+20,p)
a=m.M
if z==0{i=c
goto b
}
a:q= *_i32(a,uint32(c)+12)
if q== -1{goto h
}
h=q+f
r= *_i32(a,uint32(h)+24)
if r!=b{c=h
d=r
goto g
}
i=h
b:j=i
c:A= *_i32(a,uint32(l0)+40)
B= *_i32(a,uint32(l1)+16)
if j!=0{goto i
}
k=2
j: *_i32(a,uint32(A+B))=k
e=k
goto d
e:return l1+28
f:j=0
goto c
h:j=0
goto c
i:k=1
goto j
}
func Fn13053(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,d,e int32
var b,c,f,g int64
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1)+8)
b= *_i64(a,uint32(i))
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
func Fn13060(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,d,e int32
var b,c,f,g int64
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1)+4)
b= *_i64(a,uint32(i))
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
func Fn13061(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,d,e int32
var b,c,f,g int64
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1)+4)
b= *_i64(a,uint32(l0+i))
j= *_i32(a,uint32(l1)+8)
c= *_i64(a,uint32(j))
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
func Fn13156(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,g,h,i,d,e,j int32
f= *_i32(a,uint32(l1)+4)
b=l0+f
c= *_i32(a,uint32(b))
g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l1)+12)
d=h+i
e= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+8)=e
*_i32(a,uint32(d)+4)=g
*_i32(a,uint32(d))=c
if e&65280!=0{j= *_i32(a,uint32(c))
*_i32(a,uint32(c))=j+1
}else{}
return l1+28
}
func Fn13160(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,b,h,i,d,e,j,k,f,l int32
var n int64
c= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l1)+12)
b=c+g
h= *_i32(a,uint32(c)+12)
i= *_i32(a,uint32(h))
d= *_i32(a,uint32(l1)+8)
e=1
if int32(uint32(i)>>(uint(d<<(uint(e)%32)+6)%32))&e!=0{j=Fn12794(m,l0,l1,d,b)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
return j
}
f= *_i32(a,uint32(l1)+4)
n= *_i64(a,uint32(f))
l= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=l
*_i64(a,uint32(b))=n
return l1+28
}
func Fn13263(m*base.Module,l0 int32){a:=m.M
var b,e,f,g,h,i,j,k,c,l,n,d int32
b= *_i32(a,uint32(l0)+28)
e=int32(*_u8(a,uint32(l0)+4))
if e&128!=0{goto c
}
if b==8{goto d
}
j=Fn11462(m,b<<4|8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=j
b:l=20
*_u8(a,uint32(l0)+8)=uint8(l)
n= *_i32(a,uint32(l0)+12)
d=c-n<<2
*_i32(a,uint32(l0)+16)=d
*_i64(a,uint32(d-8))= -1
return
c:f=Fn11413(m,b<<4|8)
a=m.M
g=m.ExcPending
if g==0{c=f
goto b
}
a:return
d:h=Fn11446(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=h
goto b
}
func Fn13405(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,l,n,o,c,p,d,w,f,g,h,q,x,r,y int32
var s,i,t,j,k int32
var u,v int64
b= *_i32(a,uint32(l1)+24)
e= *_i32(a,uint32(l0)+24)
if e==0{goto d
}
if b==0{goto e
}
n=20
o=e+n
c= *_i32(a,uint32(e)+16)
p=b+n
d= *_i32(a,uint32(b)+16)
if o==p{goto f
}
w=base.B2i32(uint32(c)<uint32(d))
if uint32(c)<uint32(d){goto g
}
f=d
h:if f==0{goto a
}
g=o
h=p
q=f
i:x=int32(*_u8(a,uint32(g)))
r=int32(*_u8(a,uint32(x)+uint32(_consts[59])))
y=int32(*_u8(a,uint32(h)))
s=int32(*_u8(a,uint32(y)+uint32(_consts[59])))
if r==s{goto j
}
j=r-s
b:k=j
c:return k
d:l= -1
if b!=0{k=l
goto c
}
u= *_i64(a,uint32(l0)+16)
v= *_i64(a,uint32(l1)+16)
if uint64(v)<uint64(u){k=l
goto c
}
return base.B2i32(uint64(u)<uint64(v))
e:return 1
f:j=0
goto b
a:j=base.B2i32(uint32(d)<uint32(c))-w
goto b
g:f=c
goto h
j:i=1
t=q-i
if t!=0{g=g+i
h=h+i
q=t
goto i
}
goto a
goto a
}
func Fn13457(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,f,g,c,h,i,j int32
if l2!=0{goto b
}
b=Fn11444(m)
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
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=c
*_i32(a,uint32(b)+64)=23710272
i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(i)+16)
*_i32(a,uint32(b)+96)=0
*_i32(a,uint32(b)+80)=j
return b
b:d=0
Fn13876(m,d,8989971,d)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn13541(m*base.Module,l0 int32)int32{a:=m.M
var j,d,b,k,l,n,o,p,c,q,e,f,g,r,s,h int32
var t,u,v,i int32
var w int64
_=t
j= *_i32(a,uint32(l0)+20)
d= *_i32(a,uint32(j)+56)
if d==2583{goto b
}
f=l0
g=d
c:r=m.T0[g].(func(*base.Module,int32)int32)(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return r
d:h= *_i32(a,uint32(b)+24)
if h!=0{goto e
}
t=Fn13538(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+24)
i=v
f:return i
b:b=l0
g:k= *_i32(a,uint32(b)+12)
if k&-1073741824!=1073741824{goto d
}
l=int32(*_u8(a,uint32(b)+15))
if l&64!=0{goto h
}
c=b
i:q= *_i32(a,uint32(c)+20)
e= *_i32(a,uint32(q)+56)
if e==2583{b=c
goto g
}
f=c
g=e
goto c
h:w=int64(*_u32(a,uint32(b)+8))
n=Fn13327(m,28089768,w)
a=m.M
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o))
c=p
goto i
a:return 0
e:i=h
goto f
}
func Fn13546(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,o,d,p,h,w,q,i,r,e,f,s,x,y,t,j int32
var u,k,g,l,z,A,b int32
var v,B,C,n,D int64
_=B
c=0
if l0==c{b=c
goto a
}
if l0==l1{b=c
goto a
}
o=l1
f:d= *_i32(a,uint32(o)+8)
if d!=0{goto g
}
h:if d==0{b=c
goto a
}
p=l0+104
v= *_i64(a,uint32(l2)+8)
if v==0{goto i
}
n=v
j:h= *_i32(a,uint32(p)+16)
w= *_i32(a,uint32(p)+12)
q= *_i32(a,uint32(h+(w|base.I32_wrap_i64(n))<<2))
if q== -1{goto k
}
i=q+h
r= *_i32(a,uint32(i)+24)
if r==l2{k=i
goto c
}
e=i
f=r
l:D= *_i64(a,uint32(e)+16)
if D!=n{goto b
}
if f==0{goto b
}
s= *_i32(a,uint32(f)+16)
x= *_i32(a,uint32(l2)+16)
if s!=x{goto b
}
y=Fn37983(m,f+20,l2+20,s)
a=m.M
if y==0{k=e
goto c
}
b:t= *_i32(a,uint32(e)+12)
if t== -1{goto m
}
j=t+h
u= *_i32(a,uint32(j)+24)
if u!=l2{e=j
f=u
goto l
}
k=j
c:g=k
d:if g==0{goto e
}
l= *_i32(a,uint32(g))
z=int32(*_u8(a,uint32(l)+4))
if z&4==0{goto e
}
A= *_i32(a,uint32(l)+20)
if A==l0{b=l
goto a
}
e:b=0
a:return b
g:if l0!=d{o=d
goto f
}
goto h
i:B=Fn13772(m,l2)
a=m.M
C= *_i64(a,uint32(l2)+8)
n=C
goto j
k:g=0
goto d
m:g=0
goto d
}
func Fn13628(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,c,h,d,i,j,e,b,f,k int32
g= *_i32(a,uint32(l0)+88)
c=g+1
*_i32(a,uint32(l0)+88)=c
h= *_i32(a,uint32(l0)+96)
d=Fn11463(m,h,c*12)
a=m.M
i=m.ExcPending
if i!=0{return
}
*_i32(a,uint32(l0)+96)=d
j= *_i32(a,uint32(l0)+88)
e=12
b=d+j*e
f=4
*_i32(a,uint32(b-f))=l4
*_i32(a,uint32(b-8))=l3
k= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(b-e))=(k+l1)<<(uint(f)%32)+l2+48
return
}
func Fn13692(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,b,c,d,j,e,f,g,k,l,n int32
h=int32(*_u8(a,uint32(l0)+8))
if h==10{i= *_i32(a,uint32(l0))
b=i+8
}else{b=l0
}
c=int32(*_u8(a,uint32(l1)+8))
if c==10{d= *_i32(a,uint32(l1))
j=int32(*_u8(a,uint32(d)+16))
e=d+8
f=j
}else{e=l1
f=c
}
g=f&255
k=int32(*_u8(a,uint32(b)+8))
if g!=k{return 1
}
if uint32(g)<4{return 0
}
l=Fn13691(m,b,e)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
return l^1
}
func Fn13763(m*base.Module,l0 int32)int32{a:=m.M
var f,b,d,g,h,i,j,e,k,l,c int32
f=m.G0
b=f-16
m.G0=b
d= *(*int32)(unsafe.Add(a,_consts[60]))
if d!=0{goto b
}
i= *_i32(a,uint32(l0)+20)
j= *(*int32)(unsafe.Add(a,_consts[61]))
e=m.T0[j].(func(*base.Module,int32,int32)int32)(m,i,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
*_i32(a,uint32(l0))=e
if e==0{c= -1
goto a
}
l=1
*_u8(a,uint32(l0)+28)=uint8(l)
c=0
a:m.G0=b+16
return c
b:g=m.T0[d].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h==0{c=g
goto a
}
c:return 0
}
func Fn13796(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var j,c,d,a,e,f,g,h,i int32
j= *(*int32)(unsafe.Add(b,uint32(l0)+16))
c= *(*int32)(unsafe.Add(b,uint32(l1)+16))
d=j-c
if d!=0{goto a
}
a=c<<2+16
b:e= *(*int32)(unsafe.Add(b,uint32(l0+a)))
f= *(*int32)(unsafe.Add(b,uint32(l1+a)))
if e!=f{goto c
}
h=4
if 24<a+h{a=a-h
goto b
}
i=0
d:return i
a:i=d
goto d
c:if uint32(e)<uint32(f){goto e
}
g=1
f:return g
e:g= -1
goto f
}
func Fn13977(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var i,b,a,e,f,c,j,k,g,h int32
if l1!=0{goto b
}
h=0
c:return h
b:i= *(*int32)(unsafe.Add(d,_consts[62]))
b=l0
a=l1
d:e=2147483647
if uint32(e)<=uint32(a){goto e
}
f=a
f:c=Fn13964(m,i,6,b,f)
d=m.M
j=m.ExcPending
if j!=0{goto a
}
if c<=0{goto g
}
g=a-c
if g!=0{b=b+c
a=g
goto d
}
h=l1
goto c
e:f=e
goto f
a:return 0
g:Fn10920(m)
d=m.M
k=m.ExcPending
if k!=0{goto a
}
return l1-a
}
func Fn14081(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,f,h,c,d,i,j,b int32
e=1
g=Fn14000(m)
a=m.M
if g==l0{c=e
goto b
}
f=m.Gophper.Proc_kill(m,l0,l1)
a=m.M
if f!=0{goto c
}
if l0==0{c=e
goto b
}
if-2<l0{b=0
goto a
}
h=Fn14003(m)
a=m.M
c=base.B2i32(h==0-l0)
b:d=0
if l1==d{b=d
goto a
}
if c==0{b=d
goto a
}
i=Fn14120(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
b=i
a:return b
c: *(*int32)(unsafe.Add(a,_consts[63]))=f
return-1
d:return 0
}
func Fn14114(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var a,b,c,d int32
if uint32(l1)<=uint32(l0){goto a
}
a=l0
b:b=int32(*(*uint8)(unsafe.Add(e,uint32(a))))
if b==0{goto c
}
if 192<=uint32(b){goto d
}
if l1-a<=b{goto a
}
d=a+b+1
if uint32(d)<uint32(l1){a=d
goto b
}
a:return-1
c:return a-l0+1
d:if uint32(l1)<=uint32(a+1){goto e
}
c=a-l0+2
f:return c
e:c= -1
goto f
}
func Fn14336(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,d,S,l,T,p,h,n,U,q,V,W,r,i,s int32
var X,e,f,t,Y,o,u,v,Z,w,aa,x,y,z,j,A int32
var k,B,C,D,E,F,G,b,c,H,I,J,K,L,N,O int32
var P int32
var g,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+96)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
g=0
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
l=d+48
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
n=d+80
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[35]))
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
e:e=n
f=i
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
func Fn14353(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,f,e,g int32
b= *_i32(a,uint32(l0))
if b!= -1{if b&1==0{Fn38023(m,b)
a=m.M
}else{}
}else{}
c= *_i32(a,uint32(l0)+4)
if c!= -1{if c&1==0{Fn38023(m,c)
a=m.M
}else{}
}else{}
d= *_i32(a,uint32(l0)+8)
if d!= -1{if d&1==0{Fn38023(m,d)
a=m.M
}else{}
}else{}
f= *_i32(a,uint32(l0)+20)
Fn38023(m,f)
a=m.M
e= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+20)
if e!=g{Fn38023(m,e)
a=m.M
}else{}
Fn38023(m,l0)
a=m.M
return 0
}
func Fn14443(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,c,d,h,i,e,j,k,l,n int32
b=int32(*_u8(a,uint32(l0)))
f=int32(*_u8(a,uint32(l1)))
if b==f{goto a
}
k=b
l=f
b:if base.I32_extend8_s(l)<base.I32_extend8_s(k){goto c
}
n= -1
d:return n
a:g=1
c=l0+g
d=l1+g
h=b
e:if h==0{goto f
}
i=int32(*_u8(a,uint32(d)))
e=int32(*_u8(a,uint32(c)))
j=1
if e==i{c=c+j
d=d+j
h=e
goto e
}
k=e
l=i
goto b
f:return 0
c:n=1
goto d
}
func Fn14464(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,b,j,k,l,n int32
_=h
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l1==27832224{goto a
}
if l1==0{goto a
}
if l1==27832200{goto a
}
f= *_i32(a,uint32(l1)+12)
if f==0{goto c
}
d:b= *_i32(a,uint32(l0)+uint32(_consts[64]))
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+8)
m.T0[k].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
a:n=m.G0
m.G0=n+32
return
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(l1)+16)
h=Fn37923(m,g)
a=m.M
i=m.ExcPending
if i==0{goto d
}
e:return
}
func Fn14622(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var h,a,c,d,e,i,j,f,k,l,g int32
h=m.G0
a=h-272
m.G0=a
c=0
d=a+16
e=256
base.MemoryFill(m,d,c,e)
Fn14620(m,l2,d,e)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if l3==565{goto b
}
g=c
c:m.G0=a+272
return g
a:return 0
b:j= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[65])))
*(*int32)(unsafe.Add(b,uint32(a)))=a+16
if j!=0{goto d
}
f=351
e:k=Fn14780(m,l0,l2,565,f,a)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
g=k
goto c
d:f=354
goto e
}
func Fn14625(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,f,e,g,d,h,i,j,b int32
a=0
if l0==a{b=a
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(l0)+28))
if f==0{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(f)+12))
if e==0{b=a
goto a
}
g= *(*int32)(unsafe.Add(c,uint32(e)))
if g==0{b=a
goto a
}
d=e+4
h=g
b:if l1!=h{goto c
}
j= *(*int32)(unsafe.Add(c,uint32(d)))
b=j
a:return b
c:i= *(*int32)(unsafe.Add(c,uint32(d+4)))
if i!=0{d=d+8
h=i
goto b
}
b=a
goto a
}
func Fn14675(m*base.Module,l0 int32){a:=m.M
var c,g,d,h,e,b,f int32
c= *_i32(a,uint32(l0)+4)
if c!=0{*_i32(a,uint32(c)+8)=l0
}else{g= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+12)=l0
}
d= *_i32(a,uint32(l0)+8)
if d!=0{*_i32(a,uint32(d)+4)=l0
}else{h= *_i32(a,uint32(l0))
*_i32(a,uint32(h)+16)=l0
}
e= *_i32(a,uint32(l0)+12)
if e!=0{b=e
for{*_i32(a,uint32(b))=l0
f= *_i32(a,uint32(b)+8)
if f!=0{b=f
continue
}
break
break
}
}else{}
return
}
func Fn14693(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,f,k,d,e,c,l,n,o,p,g,q,r int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
if l1!=0{goto e
}
f:r=m.G0
m.G0=r+32
return
d:base.Wasm_trap_unreachable()
for{}
e:b=l1
g:f= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(b)+44)
if k==2{goto h
}
g= *_i32(a,uint32(b)+12)
if g==0{goto a
}
Fn14693(m,l0,g)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
a:if f!=0{b=f
goto g
}
goto f
h:d= *_i32(a,uint32(b)+8)
e= *_i32(a,uint32(b)+4)
if e!=0{goto i
}
j:if d!=0{goto k
}
l:c= *_i32(a,uint32(b))
if c==0{goto c
}
l= *_i32(a,uint32(c)+12)
if b==l{goto m
}
n:n= *_i32(a,uint32(c)+16)
if n!=b{goto c
}
o= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+16)=o
c: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
Fn14716(m,l0,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
i: *_i32(a,uint32(e)+8)=d
goto j
k: *_i32(a,uint32(d)+4)=e
goto l
m: *_i32(a,uint32(c)+12)=d
goto n
b:return
}
func Fn14768(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,c,b,d,j,k,e,f int32
g= *(*int32)(unsafe.Add(a,_consts[66]))
h=m.T0[g].(func(*base.Module,int32)int32)(m,1)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
c= *(*int32)(unsafe.Add(a,_consts[67]))
if c!=0{goto c
}
d:f=0
e:return f
b:return 0
c:b=27887684
d=c
f:j= *_i32(a,uint32(b-20))
if l0==j{goto g
}
a:e= *_i32(a,uint32(b))
if e!=0{b=b+12
d=e
goto f
}
goto d
g:k= *_i32(a,uint32(b-16))
if k==h{f=d
goto e
}
goto a
goto a
}
func Fn15038(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,f,g,d,h,i,j,k,l,n,b int32
var o int64
_=k
c= -2
if l0==0{b=c
goto a
}
e= *_i32(a,uint32(l0)+16)
if e!=31153{b=c
goto a
}
f= *_i32(a,uint32(l0)+104)
if f!=0{goto d
}
e:d=0
Fn15027(m,l0,d,d)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if 4<uint32(l1){b=c
goto a
}
o= *_i64(a,uint32(l0)+96)
if o!=0{goto f
}
c:k=Fn15037(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
g:n= *_i32(a,uint32(l0)+104)
b=n
a:return b
d:g= *_i32(a,uint32(l0)+56)
if g==0{b=c
goto a
}
goto e
b:return 0
f:i=Fn15036(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i== -1{goto g
}
goto c
goto c
}
func Fn15112(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,j,f,L,N,O,P,Q,R,n,S,T,o,U,V,p int32
var W,X,Y,Z,q,r,s,t,aa,ab,u,ac,ad,ae,b,af int32
var v,ag,aH,aI,aJ,aK,aL,aM,ah,w,x,ai,aN,c,aO,aj int32
var k,g,ak,al,am,an,ao,ap,y,aq,ar,z,as,at,A,au int32
var av,aw,ax,B,C,D,E,ay,az,F,aA,aB,aC,d,aD,G int32
var aE,aP,aQ,aR,aS,aT,aU,aF,H,I,aG,aV,e,h,aW,aX int32
var aY,aZ,a0,a1,i,l,J int32
if l0==0{goto d
}
K= *_i32(a,uint32(l0)+44)
if K==0{goto j
}
j= *_i32(a,uint32(K)+48)
if j==0{goto j
}
f=0
if j==f{c=f
goto a
}
if l1==0{c=f
goto a
}
L= *_i32(a,uint32(j)+4)
if L==0{c=f
goto a
}
N= *_i32(a,uint32(j)+16)
O=base.I32_rotl(N,int32(15))
P=N^15104
Q=int32(*_u8(a,uint32(l1)))
if Q!=0{goto n
}
p=P
W=O
o:X= *_i32(a,uint32(j))
Y=p*81
Z=7
q=5
r=base.I32_rotl(Y+base.I32_rotl(W+p*9,Z)*q,Z)*q
s=r^Y+base.I32_rotl(r,int32(14))
t=s^r+base.I32_rotl(s,int32(26))
aa=t^s+base.I32_rotl(t,q)
ab=aa^t+base.I32_rotl(aa,int32(24))
u=L-1
ac=ab&u
ad=X+ac*20
ae= *_i32(a,uint32(ad))
if ae==0{c=f
goto a
}
b=ad
af=ae
v=0
p:if af!=ab|-2147483648{goto f
}
ag= *_i32(a,uint32(b)+4)
aH= *_i32(a,uint32(j)+12)
if aH==0{goto g
}
if l1!=ag{goto g
}
aI= *_i32(a,uint32(b)+8)
if aI!=0{goto g
}
aJ= *_i32(a,uint32(b)+12)
if aJ==0{goto k
}
g:aK=Fn37990(m,ag,l1)
a=m.M
if aK!=0{goto f
}
aL= *_i32(a,uint32(b)+8)
if aL!=0{goto f
}
aM= *_i32(a,uint32(b)+12)
if aM==0{goto k
}
f:ah=v+(ac+1)
if ah&u!=0{goto q
}
w=X
r:x= *_i32(a,uint32(w))
if x==0{c=f
goto a
}
ai=v+1
if uint32(ai)<=uint32((ah-x)&u){b=w
af=x
v=ai
goto p
}
c=f
a:if c!=0{J=c
goto l
}
j:aO= *_i32(a,uint32(l0)+40)
if aO==1{goto d
}
aj= *_i32(a,uint32(l0)+48)
if aj==0{goto d
}
k= *_i32(a,uint32(aj)+48)
if k==0{goto d
}
g=0
if k==g{e=g
goto b
}
if l1==0{e=g
goto b
}
ak= *_i32(a,uint32(k)+4)
if ak==0{e=g
goto b
}
al= *_i32(a,uint32(k)+16)
am=base.I32_rotl(al,int32(15))
an=al^15104
ao=int32(*_u8(a,uint32(l1)))
if ao!=0{goto s
}
A=an
au=am
t:av= *_i32(a,uint32(k))
aw=A*81
ax=7
B=5
C=base.I32_rotl(aw+base.I32_rotl(au+A*9,ax)*B,ax)*B
D=C^aw+base.I32_rotl(C,int32(14))
E=D^C+base.I32_rotl(D,int32(26))
ay=E^D+base.I32_rotl(E,B)
az=ay^E+base.I32_rotl(ay,int32(24))
F=ak-1
aA=az&F
aB=av+aA*20
aC= *_i32(a,uint32(aB))
if aC==0{e=g
goto b
}
d=aB
aD=aC
G=0
u:if aD!=az|-2147483648{goto h
}
aE= *_i32(a,uint32(d)+4)
aP= *_i32(a,uint32(k)+12)
if aP==0{goto i
}
if l1!=aE{goto i
}
aQ= *_i32(a,uint32(d)+8)
if aQ!=0{goto i
}
aR= *_i32(a,uint32(d)+12)
if aR==0{goto m
}
i:aS=Fn37990(m,aE,l1)
a=m.M
if aS!=0{goto h
}
aT= *_i32(a,uint32(d)+8)
if aT!=0{goto h
}
aU= *_i32(a,uint32(d)+12)
if aU==0{goto m
}
h:aF=G+(aA+1)
if aF&F!=0{goto v
}
H=av
w:I= *_i32(a,uint32(H))
if I==0{e=g
goto b
}
aG=G+1
if uint32(aG)<=uint32((aF-I)&F){d=H
aD=I
G=aG
goto u
}
e=g
b:if e!=0{J=e
goto l
}
d:h=0
if l1==h{i=h
goto c
}
aW=int32(*_u8(a,uint32(l1)))
switch aW-97{case 0:goto x
default:i=h
case 6:goto y
case 11:goto z
case 16:goto A
}
c:l=i
e:J=l
l:return J
n:R=Q
n=l1+1
S=P
T=O
B:o=(S+R&255)*9
U=base.I32_rotl(o+T,int32(7))*5
V=int32(*_u8(a,uint32(n)))
if V!=0{R=V
n=n+1
S=o
T=U
goto B
}
p=o
W=U
goto o
C:aN= *_i32(a,uint32(b)+16)
c=aN
goto a
k:goto C
q:w=b+20
goto r
s:ap=ao
y=l1+1
aq=an
ar=am
D:z=(aq+ap&255)*9
as=base.I32_rotl(z+ar,int32(7))*5
at=int32(*_u8(a,uint32(y)))
if at!=0{ap=at
y=y+1
aq=z
ar=as
goto D
}
A=z
au=as
goto t
E:aV= *_i32(a,uint32(d)+16)
e=aV
goto b
m:goto E
v:H=d+20
goto w
A:a1=Fn15581(m,l1,8475647)
a=m.M
if a1==0{i=h
goto c
}
i=27898944
goto c
x:aZ=Fn15581(m,l1,8691746)
a=m.M
if aZ!=0{goto F
}
a0=Fn15581(m,l1,8560205)
a=m.M
if a0==0{i=h
goto c
}
l=27898864
goto e
y:aY=Fn15581(m,l1,8504964)
a=m.M
if aY==0{i=h
goto c
}
l=27898704
goto e
z:aX=Fn15581(m,l1,8498095)
a=m.M
if aX==0{i=h
goto c
}
l=27898624
goto e
F:l=27898784
goto e
}
func Fn15195(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,g,f int32
if l0==0{}else{b= *_i32(a,uint32(l0)+56)
if b<=0{}else{c=1
d=b-c
*_i32(a,uint32(l0)+56)=d
e= *_i32(a,uint32(l0)+64)
if b!=c{g= *_i32(a,uint32(e+b<<2-8))
f=g
}else{f=0
}
*_i32(a,uint32(l0)+52)=f
*_i32(a,uint32(e+d<<2))=0
}
}
return
}
func Fn15305(m*base.Module)int32{b:=m.M
var e,f,g,h,i,a,j,c,k,l,n,d,o int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
Fn15344(m)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(b,_consts[68]))
a=m.T0[i].(func(*base.Module,int32)int32)(m,520)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if a!=0{goto c
}
d:d=0
e:o=m.G0
m.G0=o+32
return d
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
base.MemoryFill(m,a,c,int32(520))
k=Fn15303(m,a,c,c)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if 0<=k{goto f
}
Fn15304(m,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
goto d
f:d=a
goto e
}
func Fn15461(m*base.Module,l0 int32)int32{b:=m.M
var d,e,a,f,g,h,i int32
var c int64
d=0
if l0==d{goto b
}
e= *(*int32)(unsafe.Add(b,_consts[68]))
a=m.T0[e].(func(*base.Module,int32)int32)(m,44)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if a!=0{goto c
}
d:return d
b:return 0
a:return 0
c: *(*int32)(unsafe.Add(b,uint32(a)+40))=0
c=0
*(*int64)(unsafe.Add(b,uint32(a)+32))=c
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
g=Fn15449(m,a,l0)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto e
}
Fn15450(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto d
e:return a
}
func Fn15474(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,e,b,g,h,i,j,k,l,n,o,p,q,r,d int32
c=0
if l0==c{goto c
}
f= *_i32(a,uint32(l0))
e=f
d:b= *_i32(a,uint32(e))
g= *_i32(a,uint32(l0))
if b==g{d=c
goto a
}
h= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(l0)+8)
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,h,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j<0{e=b
goto d
}
l= *_i32(a,uint32(l0))
if b==l{d=c
goto a
}
n= *_i32(a,uint32(b)+8)
o= *_i32(a,uint32(l0)+8)
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,n,l1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{d=c
goto a
}
r= *_i32(a,uint32(b)+8)
d=r
a:return d
c:return 0
b:return 0
}
func Fn15490(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,b,i,j,c,k,l,d,n,o,p int32
if l0!=0{goto c
}
d:return
c:Fn15401(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+32)
g= *_i32(a,uint32(l0)+40)
Fn15488(m,f,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+48)
if c!=0{goto g
}
h:d= *_i32(a,uint32(l0)+52)
if d!=0{goto i
}
b:o= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[o].(func(*base.Module,int32))(m,l0)
a=m.M
p=m.ExcPending
if p==0{goto d
}
a:return
e:i= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto f
g:k= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto h
i:Fn15766(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn15546(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var g,l,d,e,a,b,n,o,h,p,i,j,k,f int32
g=0
if l2<=g{goto b
}
l= *(*int32)(unsafe.Add(c,uint32(l0)))
d=l1
e=l2
a=g
c:b=Fn14034(m,l,d,e)
c=m.M
n=m.ExcPending
if n!=0{goto d
}
if b<0{goto e
}
if b==0{f=a
goto a
}
j=b+a
k=e-b
if 0<k{d=b+d
e=k
a=j
goto c
}
f=j
a:return f
b:return 0
d:return 0
e:if 0<a{f=a
goto a
}
o= *(*int32)(unsafe.Add(c,_consts[63]))
h=o-2
if uint32(h)<=73{goto f
}
i=1500
g:return 0-i
f:p=int32(*(*uint16)(unsafe.Add(c,uint32(h<<1)+uint32(_consts[70]))))
i=p
goto g
}
func Fn15722(m*base.Module,l0 int32)int32{b:=m.M
var e,c,d,g,h,i,j,f,k,l,n,a int32
e= -1
if l0==0{a=e
}else{c= *(*int32)(unsafe.Add(b,uint32(l0)+64))
if c==0{a=e
}else{d=0
g= *(*int32)(unsafe.Add(b,uint32(c)+4))
if g!=1{a=d
}else{h= *(*int32)(unsafe.Add(b,uint32(l0)+68))
if h!=0{a=d
}else{i= *(*int32)(unsafe.Add(b,uint32(c)+12))
if i!=0{a=d
}else{j= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if j==2{a=d
}else{f=1
k= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if k!=0{a=f
}else{l= *(*int32)(unsafe.Add(b,uint32(l0)+164))
if 0<l{a=f
}else{n=int32(*(*uint16)(unsafe.Add(b,uint32(c)+58)))
a=n&1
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
func Fn15889(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h,i,j,k,l,n int32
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
c:b= *_i32(a,uint32(l0)+4)
if b!=0{goto e
}
f:k= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[k].(func(*base.Module,int32))(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto d
e:c= *_i32(a,uint32(b))
if c!=0{goto g
}
h:i= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto f
g:g= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[g].(func(*base.Module,int32))(m,c)
a=m.M
h=m.ExcPending
if h==0{goto h
}
a:return
}
func Fn16018(m*base.Module,l0 int32)int32{a:=m.M
var c,g,b,h,i,j,k,l,d,e,f,n int32
c=0
g= *(*int32)(unsafe.Add(a,_consts[68]))
b=m.T0[g].(func(*base.Module,int32)int32)(m,8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto b
}
*_i64(a,uint32(b))=0
return b
a:return 0
b:if l0!=0{goto c
}
d=c
e=c
f=c
d:Fn15147(m,e,d,f,16,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return b
c: *_i32(a,uint32(l0)+16)=2
i= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=i+1
j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(l0)+8)
d=l
e=k
f=j
goto d
}
func Fn16126(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,a,d,f int32
var c int64
e=m.G0
a=e-144
m.G0=a
if l0!=0{goto a
}
b:m.G0=a+144
return
a:d=0
*(*int32)(unsafe.Add(b,uint32(a)+132))=d
c=0
*(*int64)(unsafe.Add(b,uint32(a)+124))=c
*(*int64)(unsafe.Add(b,uint32(a)+136))=c
*(*int64)(unsafe.Add(b,uint32(a)+116))=c
base.MemoryFill(m,a+8,int32(32),int32(100))
*(*int32)(unsafe.Add(b,uint32(a)+112))=2
*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
*(*uint8)(unsafe.Add(b,uint32(a)+108))=uint8(d)
Fn16123(m,a+4,l1)
b=m.M
f=m.ExcPending
if f==0{goto b
}
return
}
func Fn16154(m*base.Module,l0 int32){b:=m.M
var f,g,a,c,l,h,i,j,d,k,e int32
f=0
if l0==f{goto a
}
g= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if g==0{goto c
}
a=g
c=f
b:l= *(*int32)(unsafe.Add(b,uint32(a)+4))
if l==1{goto d
}
j=c
e:d=a
f:k= *(*int32)(unsafe.Add(b,uint32(d)+24))
if k!=0{a=k
c=j
goto b
}
e= *(*int32)(unsafe.Add(b,uint32(d)+20))
if e==0{goto a
}
if l0!=e{d=e
goto f
}
a:return
c:return
d: *(*int32)(unsafe.Add(b,uint32(a)+40))=c^ -1
h=c+1
i= *(*int32)(unsafe.Add(b,uint32(a)+12))
if i!=0{a=i
c=h
goto b
}
j=h
goto e
}
func Fn16176(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f,g int32
var c int64
d= *(*int32)(unsafe.Add(a,_consts[68]))
b=m.T0[d].(func(*base.Module,int32)int32)(m,48)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
c=0
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+24)=l0
*_i32(a,uint32(b))=4
return b
a:return 0
b:f= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return b
}
func Fn16201(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,f,g,h,e,i,j,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if d==0{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(d)+4))
g= *(*int32)(unsafe.Add(c,uint32(f)+4))
switch g-2{case 0,16:b=a
default:h= *(*int32)(unsafe.Add(c,uint32(d)))
if l1==h{b=a
}else{if l1!=0{e=l1
}else{e=f
}
i= *(*int32)(unsafe.Add(c,uint32(e)+4))
if i==9{b=a
}else{j= *(*int32)(unsafe.Add(c,uint32(e)+24))
b=j
}
}
}
}
}
return b
}
func Fn16330(m*base.Module,l0 int32)int32{b:=m.M
var f,a,g,h,d,i,e,j,k,l,c int32
f=m.G0
a=f+ -64
m.G0=a
g=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
h=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
*(*int32)(unsafe.Add(b,uint32(a)+12))=g|h<<8|50331648
d=Fn16502(m,a,27899088,9)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if d!=0{c=d
goto b
}
e=Fn16502(m,a,27899664,167)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if e!=0{c=e
goto b
}
k=Fn16502(m,a,27910352,2)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
c=k
b:m.G0=a- -64
return c
a:return 0
}
func Fn16437(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,b,h,i,j,k,l,n,o,p,q,r int32
_,_=l,p
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+48)
if f!=0{goto c
}
d:r=m.G0
m.G0=r+32
return 1
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(l0)+44)
b=Fn17221(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+44)=b
i= *_i32(a,uint32(l0)+2732)
j= *_i32(a,uint32(l0)+2724)
k= *_i32(a,uint32(j)+44)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,i,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+48)
p=Fn17198(m,o)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(l0)+48)=0
goto d
}
a:return 0
}
func Fn16505(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,g,h,b,i,j int32
c=l0+260
d= *_i32(a,uint32(l0)+60)
if d!=0{b=c
goto a
}
e= *_i32(a,uint32(l0)+2400)
if e!=1{b=c
goto a
}
f= *_i32(a,uint32(l0)+2424)
if f==1{goto b
}
g=Fn37990(m,l1,9195007)
a=m.M
if g==0{goto b
}
h=Fn37990(m,l1,9194985)
a=m.M
if h!=0{b=c
goto a
}
b:b=l0+2540
a:i=Fn16504(m,l1,l0,b,32,l2,l3)
a=m.M
j=m.ExcPending
if j==0{return i
}
return 0
}
func Fn16605(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,e,f,c,g,h,d int32
b= *_i32(a,uint32(l0)+2144)
if b!=0{*_i32(a,uint32(l1))=b
e= *_i32(a,uint32(l0)+2140)
*_i32(a,uint32(l2))=e
return
}
f=int32(*_u8(a,uint32(l0)+2012))
if f&16!=0{*_i32(a,uint32(l1))=24119628
c=3
g= *_i32(a,uint32(l0)+1784)
h=int32(*_u8(a,uint32(g)+18))
if h&c!=0{d=2
}else{d=c
}
*_i32(a,uint32(l2))=d
return
}
*_i32(a,uint32(l1))=24119631
*_i32(a,uint32(l2))=1
return
}
func Fn16641(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,e,f,d,g,h,i,j,k,l,a int32
c=0
e=Fn18588(m,l0,9276512)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto d
}
h=Fn18588(m,l0,9323131)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto c
}
if uint32(l2)<3{a=c
goto b
}
j=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
if j!=4{a=c
goto b
}
c:k=Fn18595(m,l0,l1,l2)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
a=k
b:return a
a:return 0
d:d=Fn18557(m,l0)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if d<=0{a=c
goto b
}
if l2==int32(uint32(d)>>3){goto c
}
a=c
goto b
}
func Fn16716(m*base.Module,l0 int32)int32{b:=m.M
var f,g,c,a,d,h,k,l,i,j,e int32
f=0
g= *(*int32)(unsafe.Add(b,uint32(l0)+2428))
c= *(*int32)(unsafe.Add(b,uint32(l0)+2432))
if uint32(g)<=uint32(c){e=f
goto a
}
a=c*44+l0+1028
d=f
h=g-c
b:k= *(*int32)(unsafe.Add(b,uint32(a-4)))
if k!=23{e=d
goto a
}
l= *(*int32)(unsafe.Add(b,uint32(a)))
i=l+d
j=h-1
if j!=0{a=a+44
d=i
h=j
goto b
}
e=i
a:return e
}
func Fn16733(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var e,d,a,b int32
e= *(*int32)(unsafe.Add(c,uint32(l0)+2440))
switch e-240{case 0:a=8678625
b=9275081
case 1:a=8419853
b=9325250
default:d=8707918
a=d
b=d
}
if l1!=0{*(*int32)(unsafe.Add(c,uint32(l1)))=b
}else{}
if l2!=0{*(*int32)(unsafe.Add(c,uint32(l2)))=a
}else{}
return
}
func Fn16737(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,d,h,i,j,k,l,n,o,b int32
c=1
e= *_i32(a,uint32(l0)+20)
if e==c{goto c
}
j= *_i32(a,uint32(l0)+2432)
k= *_i32(a,uint32(l0)+2428)
if uint32(j)<uint32(k){b=c
goto a
}
l= *_i32(a,uint32(l0)+1008)
if l!=0{b=c
goto a
}
n=Fn16701(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
b=n
a:return b
c:f= *_i32(a,uint32(l0)+984)
g= *_i32(a,uint32(l0)+988)
if uint32(f)<uint32(g){b=c
goto a
}
d=0
h=Fn16700(m,l0,1,d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{b=d
goto a
}
*_i32(a,uint32(l0)+76)=0
return 1
b:return 0
}
func Fn16766(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,g,h,c,e,i,j,f,k,l,b int32
d= *_i32(a,uint32(l0)+60)
if d|l2!=0{goto b
}
g= *_i32(a,uint32(l0)+1896)
h= *_i32(a,uint32(g)+760)
if h==0{goto b
}
*_i32(a,uint32(l0)+2236)=0
b:c=1
if d==0{b=c
goto a
}
e= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(e)+116)
j=int32(*_u8(a,uint32(i)+40))
if j&8!=0{b=c
goto a
}
f= *_i32(a,uint32(e))
if f<772{b=c
goto a
}
if f==65536{b=c
goto a
}
k=Fn16994(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
b=k
a:return b
c:return 0
}
func Fn16937(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,c,j,k,b,f,g,l,n,e,h,d int32
i=m.G0
c=i-16
m.G0=c
if l2==257{goto b
}
j=Fn18860(m,l1)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
if j!=0{goto b
}
d=0
a:m.G0=c+16
return d
b:b=0
f=c+12
if f==b{e=b
goto c
}
g= *_i32(a,uint32(l1)+20)
if g==0{e=b
goto c
}
l= *_i32(a,uint32(l1)+12)
n= *_i32(a,uint32(g)+12)
*_i32(a,uint32(f))=l-n
e=1
c:if e==0{d=b
goto a
}
h= *_i32(a,uint32(c)+12)
if h<0{d=b
goto a
}
*_i32(a,uint32(l0)+184)=0
*_i32(a,uint32(l0)+180)=h
d=1
goto a
d:return 0
}
func Fn16964(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{e:=m.M
var a,c,d,g,h,i,f,b int32
a=0
if l2==a{b=a
goto a
}
if l3==0{b=a
goto a
}
c=l2
d=a
c:g=int32(*(*uint16)(unsafe.Add(e,uint32(c))))
if l1!=g{goto b
}
if l4!=0{goto d
}
e:if l5==0{b=1
goto a
}
*(*int32)(unsafe.Add(e,uint32(l5)))=d
return 1
a:return b
f:b=a
goto a
b:f=d+1
if l3!=f{c=c+2
d=f
goto c
}
goto f
d:h=Fn16596(m,l0,l1,131078)
e=m.M
i=m.ExcPending
if i!=0{goto g
}
if h==0{goto b
}
goto e
g:return 0
}
func Fn16990(m*base.Module,l0 int32)int32{b:=m.M
var c,d,a int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+116))
switch c-22{case 0:goto a
default:a=0
case 8,9:goto b
case 10:goto c
case 11:goto d
case 12:goto e
case 13,26:goto f
case 14:goto g
}
h:return a
g:a=64
goto h
f:return 1
e:return 514
d:return 65539
c:return 2048
b:d= *(*int32)(unsafe.Add(b,uint32(l0)+2028))
return d
a:return 131396
}
func Fn17074(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,i,j,d,e,k,f,l,n,c int32
switch l0-2{case 0:goto c
default:case 3:goto d
}
a:c=1
b:return c
d:d=0
e= *_i32(a,uint32(l1))
k= *_i32(a,uint32(e))
f=Fn17001(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
if 1<uint32(f){c=d
goto b
}
if f!=0{goto a
}
n= *_i32(a,uint32(e)+16)
if n!=0{c=d
goto b
}
goto a
c:g= *_i32(a,uint32(l1))
b= *_i32(a,uint32(g)+8)
if b==0{goto a
}
h= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(b))
Fn18832(m,h,i)
a=m.M
j=m.ExcPending
if j==0{goto a
}
e:return 0
}
func Fn17328(m*base.Module,l0 int32){a:=m.M
var b,h,c,d,i,f,e,g int32
b= *_i32(a,uint32(l0)+4)
if 0<b{goto a
}
g=b
b:if g==0{goto c
}
d:return
a:h= *_i32(a,uint32(l0))
c=b
d=h+b<<2-4
e:i= *_i32(a,uint32(d))
if i!=0{e=c
goto f
}
f=1
if f<c{c=c-f
d=d-4
goto e
}
e=0
f: *_i32(a,uint32(l0)+4)=e
g=e
goto b
c: *_i32(a,uint32(l0)+12)=0
goto d
}
func Fn17375(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,g,d,h,i,e,j,k,l,n,o,b int32
c=0
if l0!=l1{goto c
}
d:b=l0
a:return b
c:f=Fn17312(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if f==0{b=c
goto a
}
d=20
h=Fn17312(m,l0+d,l1+d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{b=c
goto a
}
e=40
j=Fn17312(m,l0+e,l1+e)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j==0{b=c
goto a
}
l= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(l0)+68)=l
n= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(l0)+60)=n
o= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l0)+64)=o
goto d
b:return 0
}
func Fn17480(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,g,h,i,j,k,b,l,n,d,o,e,p,q int32
f= *_i32(a,uint32(l1))
c=Fn19065(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn17529(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn19065(m,h)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if l1!=0{goto b
}
b=0
c:if c==22{goto d
}
d=0
e:if b==0{goto f
}
o= *_i32(a,uint32(b))
e=o
g:if b!=0{}
h:p=Fn17466(m,l0,l1,l2,l3,c,j,d,24145020,e)
a=m.M
q=m.ExcPending
if q==0{return p
}
a:return 0
b:b=l1+8
goto c
d:l= *_i32(a,uint32(l1)+4)
n= *_i32(a,uint32(l)+4)
d=n
goto e
f:e=0
goto g
goto h
}
func Fn17526(m*base.Module,l0 int32){a:=m.M
var b,g,e,c,h,d,i,j,k,f,l int32
b=Fn17525(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e==0{goto c
}
d=e
d:i= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=i|32
return
a:return
b:return
e:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9133598,401,9071230)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=0
Fn17930(m,46,524301,f,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
c:c=Fn17054(m,4)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b))=c
if c==0{goto e
}
d=c
goto d
}
func Fn17554(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,b,i int32
switch l2{case 0:goto c
case 1:goto d
default:}
Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9132289,188,8665801)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=0
Fn17930(m,46,150,b,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
b: *_i32(a,uint32(l0))=l2
return 1
d:e=Fn17539(m,l0+4,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto b
}
return 0
c:c=Fn17538(m,l0+4,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
return 0
a:return 0
}
func Fn17681(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,i,d,e,b,j,k,l,n,o,f,c,p int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
d=1
if l1==0{c=d
goto a
}
e=l1
b=l2
c:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k)+108)
n=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,l0,j,l3)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
if n!=0{goto e
}
c=0
a:p=m.G0
m.G0=p+32
return c
b:base.Wasm_trap_unreachable()
for{}
d:return 0
e:f=e-1
if f!=0{e=f
b=b+4
goto c
}
c=d
goto a
}
func Fn17770(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,b,i,j,c,k,l,n,d,o int32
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
l=m.T0[b].(func(*base.Module,int32)int32)(m,l0)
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
Fn17929(m,9134136,636,8967573)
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
func Fn17807(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,h,b,i,j,k,l,c,n,d,o int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l4))
b= *_i32(a,uint32(h)+48)
if b!=0{goto c
}
Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9125897,31,8429893)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=0
Fn17930(m,16,152,c,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=0
d:o=m.G0
m.G0=o+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:i=m.T0[b].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
j=m.ExcPending
if j==0{d=i
goto d
}
a:return 0
}
func Fn17825(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,b,h,c,i,j,k,l,n,o int32
d=Fn17308(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0)+40)=d
f=Fn17308(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+68)=f
b=Fn17308(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+72)=b
c= *_i32(a,uint32(l0)+40)
if c==0{goto b
}
i= *_i32(a,uint32(l0)+68)
if i==0{goto b
}
if b!=0{goto c
}
b:Fn17307(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+68)
Fn17307(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+72)
Fn17307(m,n)
a=m.M
o=m.ExcPending
if o==0{return 0
}
a:return 0
c: *_i32(a,uint32(l0)+76)=0
return 1
}
func Fn17832(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,b,j,c,d,k,l,n,o,p,q,e int32
f=Fn17308(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+8)=f
h=Fn17308(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+12)=h
b=Fn17308(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=0
*_i32(a,uint32(l0)+20)=c
*_i32(a,uint32(l0)+16)=b
d= *_i32(a,uint32(l0)+8)
if d==c{goto b
}
k= *_i32(a,uint32(l0)+12)
if k==0{goto b
}
if b!=0{e=1
goto c
}
b:Fn17307(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+12)
Fn17307(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+16)
Fn17307(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
c:return e
a:return 0
}
func Fn17850(m*base.Module,l0 int32)int32{a:=m.M
var b,g,c,d,h,i,e,f int32
b=Fn18827(m,32,9130532,55)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto b
}
f=0
c:return f
a:return 0
b:c=4096
*_i32(a,uint32(b))=c
d=Fn18827(m,c,9130532,60)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+8)=d
if d!=0{*_i32(a,uint32(l0)+40)=b
e=1
*_i32(a,uint32(l0)+20)=e
*_i32(a,uint32(l0)+28)=0
f=e
goto c
}
Fn18829(m,b,9130532,62)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
}
func Fn17854(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,c,d,g,h,i,j int32
_=h
b=Fn18826(m,8,9125165,25)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
c=1
*_i32(a,uint32(b))=c
d= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=d+c
if base.B2i32(0<d)==0{goto c
}
*_i32(a,uint32(b)+4)=l0
return b
a:return 0
b:Fn18829(m,0,9125165,28)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return 0
c: *_i32(a,uint32(b))=0
g= *_i32(a,uint32(b)+4)
h=Fn17198(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,b,9125165,50)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn17867(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,h,i,c,j int32
if l0==0{goto b
}
g= *_i32(a,uint32(l0)+56)
if g!=0{goto c
}
*_i32(a,uint32(l0))=l1
return 1
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9133673,192,8915531)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,60,786690,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133673,197,8915531)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,60,786689,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn17868(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,h,i,c,j int32
if l0==0{goto b
}
g= *_i32(a,uint32(l0)+56)
if g!=0{goto c
}
*_i32(a,uint32(l0)+4)=l1
return 1
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9133673,213,8908535)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,60,786690,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133673,218,8908535)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,60,786689,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn17876(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,h,i,c,j int32
if l0==0{goto b
}
g= *_i32(a,uint32(l0)+56)
if g!=0{goto c
}
*_i32(a,uint32(l0)+16)=l1
return 1
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9133673,718,8517414)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,60,786690,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133673,723,8517414)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,60,786689,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn17877(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,h,i,c,j int32
if l0==0{goto b
}
g= *_i32(a,uint32(l0)+56)
if g!=0{goto c
}
*_i32(a,uint32(l0)+24)=l1
return 1
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9133673,735,9143242)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,60,786690,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133673,740,9143242)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,60,786689,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn17878(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,h,i,c,j int32
if l0==0{goto b
}
g= *_i32(a,uint32(l0)+56)
if g!=0{goto c
}
*_i32(a,uint32(l0)+20)=l1
return 1
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9133673,752,8687953)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,60,786690,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133673,757,8687953)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,60,786689,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn17901(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
Fn18829(m,b,9118660,695)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9118660,696)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+8)
Fn18829(m,f,9118660,697)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
Fn18829(m,h,9118660,698)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+20)
Fn17890(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn18829(m,l0,9118660,700)
a=m.M
l=m.ExcPending
if l==0{goto c
}
a:return
}
func Fn17902(m*base.Module,l0 int32){a:=m.M
var b,d,e,f,g,h,c,i,j,k,l,n int32
b=Fn18739(m,l0,20)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e))
if base.B2i32(f==1)==0{goto c
}
j= *_i32(a,uint32(b)+4)
Fn18717(m,j,11275)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b)+4)
Fn18713(m,l)
a=m.M
n=m.ExcPending
if n==0{return
}
a:return
b:return
c:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9118660,819,8828603)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
Fn17930(m,60,524348,c,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
}
func Fn17927(m*base.Module,l0 int32){a:=m.M
var h,b,c,i,j,d,e,f,g,k int32
h=m.G0
b=h-16
m.G0=b
c=Fn17915(m)
a=m.M
i=m.ExcPending
if i!=0{return
}
if c!=0{j= *_i32(a,uint32(c)+576)
if l0!=0{d=0
}else{d= -1
}
*_i32(a,uint32(b)+8)=d
e=d^ -1
*_i32(a,uint32(b)+12)=e
f=2
g=c+j<<(uint(f)%32)
k= *_i32(a,uint32(g))
*_i32(a,uint32(g))=k|e&f
}else{}
m.G0=b+16
return
}
func Fn17962(m*base.Module,l0 int32)int32{a:=m.M
var b,f,c,g,h,d,e int32
b=Fn18827(m,2576,9135073,75)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto b
}
e=0
c:return e
a:return 0
b: *_i64(a,uint32(b)+2560)=0
*_i64(a,uint32(b)+20)=4294967297
c=Fn18018(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+28)=c
if c!=0{*_i32(a,uint32(l0)+40)=b
d=1
*_i32(a,uint32(l0)+20)=d
e=d
goto c
}
Fn18829(m,b,9135073,84)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
}
func Fn17998(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e,f,g,h,i,j,k int32
a=Fn18827(m,24,9121063,107)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a==0{goto b
}
d=Fn17999(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if d!=0{goto c
}
f= *(*int32)(unsafe.Add(b,uint32(a)+8))
if f&1024==0{goto d
}
e:Fn17980(m,a,0)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18832(m,a,24)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,a,9121063,116)
b=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
b:return 0
c:return a
d:g= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn18622(m,g)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
goto e
}
func Fn18015(m*base.Module,l0 int32)int32{b:=m.M
var c,a,e,f,d,g,h int32
c=0
if l0<=c{goto a
}
a=c
b:e= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[71])))
if e==l0{goto c
}
f= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[72])))
if f==l0{goto d
}
d=a+16
if d!=656{a=d
goto b
}
return 0
a:return 0
d:h= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[73])))
return h
c:g= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[74])))
return g
}
func Fn18054(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,c,f,g,h,d,i,a,j,k,l,e int32
b=0
if l1==b{goto c
}
c=Fn19243(m,l0,l1,1)
f=m.ExcPending
if f!=0{goto a
}
if c!=0{a=c
goto b
}
Fn17928(m)
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9129559,517,8481274)
h=m.ExcPending
if h!=0{goto a
}
d=0
Fn17930(m,6,210,d,d)
i=m.ExcPending
if i!=0{goto a
}
e=b
d:return e
b:j=Fn18055(m,l0,a,l2)
k=m.ExcPending
if k!=0{goto a
}
if j!=0{e=1
goto d
}
Fn19245(m,a)
l=m.ExcPending
if l!=0{goto a
}
return 0
c:a=0
goto b
a:return 0
}
func Fn18064(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,i,c,j,k,l,d,n,o,e,p,q,r,b int32
var s int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
if l1==0{goto d
}
i= *_i32(a,uint32(l1)+40)
c=i
e:j=Fn18764(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0))
d=Fn18772(m,j,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d==0{b=0
goto b
}
o= *_i32(a,uint32(l2)+28)
e=m.T0[o].(func(*base.Module,int32,int32,int32)int32)(m,d,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e!=0{b=e
goto b
}
q=int32(*_u8(a,uint32(l2)+24))
r=q|1
*_u8(a,uint32(l2)+24)=uint8(r)
b=0
b:s=m.G0
m.G0=s+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:c=0
goto e
a:return 0
}
func Fn18102(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,h,i,c,j int32
if l0==0{goto b
}
g= *_i32(a,uint32(l0)+52)
if g!=0{goto c
}
*_i32(a,uint32(l0)+24)=l1
return 1
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9133638,404,9143206)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,59,786690,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133638,409,9143206)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,59,786689,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn18180(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,u,d,v,w,e,k,l,n,o,b,f,x,y,z,A int32
var B,C,p,c,D,E,F,G,H,q,g,r,I,s,t,h int32
var J,K,L,N,i int32
j=0
u=m.G0
d=u-16
m.G0=d
v=Fn18659(m,l0+8,l1)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
if v==0{i=j
goto d
}
e=0
if l0==e{goto a
}
k=0
*_i32(a,uint32(l0)+36)=k
l= *_i32(a,uint32(l0)+8)
if l==k{goto a
}
n= *_i32(a,uint32(l0)+16)
if n==0{goto a
}
o= *_i32(a,uint32(l0)+12)
b=e
f=e
h:x= *_i32(a,uint32(b)+uint32(_consts[75]))
y=Fn17326(m,l,x)
a=m.M
if y!=0{goto b
}
z= *_i32(a,uint32(b)+uint32(_consts[76]))
A=Fn17326(m,n,z)
a=m.M
if A!=0{goto b
}
if o==0{goto i
}
B= *_i32(a,uint32(b)+uint32(_consts[77]))
C=Fn17326(m,o,B)
a=m.M
if C!=0{goto b
}
c=f*28+24243360
e:if c==0{goto a
}
D= *_i32(a,uint32(l0)+12)
if D==0{goto j
}
k:F=Fn2675(m,c)
a=m.M
*_i32(a,uint32(l0)+36)=F
G=Fn18076(m,c)
a=m.M
*_i32(a,uint32(l0)+60)=G
H= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=H+1
a:if l1==0{goto f
}
q= *_i32(a,uint32(l1))
if q==0{goto f
}
g=l1
r=q
l:I=Fn37990(m,8763000,r)
a=m.M
if I==0{goto m
}
s=g+20
t= *_i32(a,uint32(s))
if t!=0{g=s
r=t
goto l
}
f:h=0
n:if h!=0{goto o
}
g:i=1
d:m.G0=d+16
return i
c:return 0
i:c=b+24243360
goto e
p:c=0
goto e
b:p=b+28
if p!=392{b=p
f=f+1
goto h
}
goto p
j:E=Fn14765(m,c)
a=m.M
*_i32(a,uint32(l0)+12)=E
goto k
m:h=g
goto n
o:J=Fn18895(m,h,d+12)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
if J==0{i=j
goto d
}
L= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l0)+64)=L
N= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=N+1
goto g
goto g
}
func Fn18182(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,l,n,o,p,h,c,i,q,j,k,d,r,s,e int32
var f int32
g=0
b= *_i32(a,uint32(l0)+64)
l=Fn18679(m,l0+8,l1,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{f=g
goto b
}
if 0<b{goto e
}
f:f=1
b:return f
a:return 0
e:if l1!=0{goto g
}
if l2==0{goto c
}
h= *_i32(a,uint32(l2))
if h==0{goto c
}
c=l2
i=h
h:q=Fn37990(m,8763000,i)
a=m.M
if q==0{goto i
}
j=c+20
k= *_i32(a,uint32(j))
if k!=0{c=j
i=k
goto h
}
c:d=0
j:if d==0{e=1
goto d
}
r=Fn18897(m,d,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=r
d:if e==0{f=g
goto b
}
goto f
g:o=Fn18881(m,l1,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=o
goto d
i:d=c
goto j
}
func Fn18204(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,f,g,d,h,i,j,e,k,l,n,b int32
switch l1-9{case 0:goto c
case 1:goto d
default:b= -2
}
a:return b
d:e=Fn18583(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if e==0{goto e
}
l=Fn18141(m,e,l3,0,1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
b=l
goto a
c:c=0
f= *_i32(a,uint32(l0))
if f==c{b=c
goto a
}
g= *_i32(a,uint32(l0)+48)
if g!=0{b=c
goto a
}
d=Fn18583(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if d==0{b=c
goto a
}
i=Fn18140(m,d,l3,l2)
a=m.M
j=m.ExcPending
if j==0{return i
}
b:return 0
e:return 0
}
func Fn18521(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,e,g,h,i,j,k,l,n,o,p,d,q,r,s int32
var t,b int32
c=0
f= *_i32(a,uint32(l2)+24)
e=Fn18585(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if e!=116{goto c
}
l= *_i32(a,uint32(l2)+24)
n=Fn18581(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(n)+16)
d=p
d:if d==0{b=c
goto b
}
q= *_i32(a,uint32(l2)+32)
r= *_i32(a,uint32(q)+4)
if r!=2{b=c
goto b
}
*_i32(a,uint32(l2)+24)=d
s=Fn18495(m,l0,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=s
b:return b
a:return 0
c:if e!=28{b=c
goto b
}
h= *_i32(a,uint32(l2)+24)
i=Fn18583(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(i)+16)
d=k
goto d
}
func Fn18522(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,e,g,h,i,j,k,l,n,o,p,d,q,r,s int32
var t,b int32
c=0
f= *_i32(a,uint32(l2)+24)
e=Fn18585(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if e!=116{goto c
}
l= *_i32(a,uint32(l2)+24)
n=Fn18581(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(n)+12)
d=p
d:if d==0{b=c
goto b
}
q= *_i32(a,uint32(l2)+32)
r= *_i32(a,uint32(q)+4)
if r!=2{b=c
goto b
}
*_i32(a,uint32(l2)+24)=d
s=Fn18495(m,l0,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=s
b:return b
a:return 0
c:if e!=28{b=c
goto b
}
h= *_i32(a,uint32(l2)+24)
i=Fn18583(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(i)+12)
d=k
goto d
}
func Fn18593(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,k,c,l int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+48)
if b!=0{goto c
}
g= *_i32(a,uint32(l0))
if g==0{goto b
}
h=Fn18498(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return base.B2i32(0<h)
b:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9133819,2389,8569588)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
Fn17930(m,6,163,c,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
c:d= *_i32(a,uint32(l0)+52)
e=Fn18442(m,b,d,l1)
a=m.M
f=m.ExcPending
if f==0{return base.B2i32(0<e)
}
a:return 0
}
func Fn18607(m*base.Module,l0 int32)int32{a:=m.M
var h,b,i,c,d,e,j,k,f,l,g int32
h= *_i32(a,uint32(l0)+64)
if h==0{goto b
}
b=Fn18608(m,l0,2,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b!= -1{g=b
goto c
}
c=150
d=62
e= -2
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9128128,d,9056494)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=0
Fn17930(m,6,c,f,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
g=e
c:return g
b:c=154
d=53
e=0
goto d
a:return 0
}
func Fn18699(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,c,p int32
d=int32(*_u16(a,uint32(l0)+4))
e=int32(*_u16(a,uint32(l0)+2))
f=int32(*_u16(a,uint32(l0)))
b=Fn18702(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{goto b
}
h=Fn18703(m,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
j=Fn18704(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{l= *_i32(a,uint32(b)+20)
return l
}
b:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9131902,407,8745097)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=0
Fn17930(m,15,524550,c,c)
a=m.M
p=m.ExcPending
if p==0{return 0
}
a:return 0
}
func Fn18879(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,d,g,h,c,i,j,k,e int32
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
if l1!=0{goto b
}
d=0
c:if d==0{goto d
}
j=Fn18880(m,l0,l1,b+12,1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=j
e:m.G0=b+16
return e
b:d=l0
goto c
d:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9132556,125,8481444)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
Fn17930(m,15,786690,c,c)
a=m.M
i=m.ExcPending
if i==0{e=c
goto e
}
a:return 0
}
func Fn18881(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,g,c,h,i,j,d int32
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
if l0==0{goto b
}
i=Fn18880(m,l0,8763000,b+12,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=i
c:m.G0=b+16
return d
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9132556,148,8837252)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,15,786690,c,c)
a=m.M
h=m.ExcPending
if h==0{d=c
goto c
}
a:return 0
}
func Fn18935(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
if l0!=0{goto a
}
b:return
a:b=l0-16
c:c=b+20
d= *_i32(a,uint32(b+16))
if d!=0{b=c
goto c
}
e= *_i32(a,uint32(c))
if e==127{goto d
}
e:Fn18829(m,l0,9124641,242)
a=m.M
i=m.ExcPending
if i!=0{goto f
}
goto b
d:f= *_i32(a,uint32(b+24))
g= *_i32(a,uint32(b+28))
Fn18836(m,f,g,9124641,241)
a=m.M
h=m.ExcPending
if h==0{goto e
}
f:return
}
func Fn19009(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,j,g,k,c,l,h,n,d,i,o,p,q,r,e int32
f=0
b=Fn19066(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
g=Fn19066(m,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
if l2==c{d=c
goto b
}
l=int32(*_u8(a,uint32(l2)))
if l==0{d=c
goto b
}
h=Fn19066(m,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if h!=0{d=h
goto b
}
return 0
a:return 0
b:if b==0{e=f
goto c
}
i=0
o=Fn19074(m,b,i,i)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto d
}
if g==0{e=f
goto c
}
q=Fn19079(m,b,d,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=q
c:return e
d:return 1
}
func Fn19025(m*base.Module,l0 int32){a:=m.M
var e,f,g,c,b,d,h,i,j,k,l int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
c= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=0
if c!=0{goto c
}
d:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b=c
e:d= *_i32(a,uint32(b)+8)
h= *_i32(a,uint32(b)+4)
i= *_i32(a,uint32(b))
m.T0[i].(func(*base.Module,int32))(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,b,9131575,70)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d!=0{b=d
goto e
}
goto d
a:return
}
func Fn19265(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,g,h,i,j,e,k,b,l,n,o,p,f,q,r int32
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+56)
if d!=0{goto c
}
e=c
d:k= *_i32(a,uint32(l0)+4)
b=0
l= *_i32(a,uint32(e)+32)
n=m.T0[l].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,k,b,b,b,b,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0))
f= *_i32(a,uint32(p)+60)
if f!=0{goto e
}
b:return n
c:g= *_i32(a,uint32(l0)+4)
h=m.T0[d].(func(*base.Module,int32)int32)(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto f
}
j= *_i32(a,uint32(l0))
e=j
goto d
a:return 0
f:return 0
e:q= *_i32(a,uint32(l0)+4)
m.T0[f].(func(*base.Module,int32))(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn19270(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,g,c,h,i,j,k,l,d,n,o int32
b=Fn19292(m,l1,1,l2,l3)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
i=Fn22225(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto c
}
l= *_i32(a,uint32(b)+4)
d=0
*_i32(a,uint32(b)+28)=d
n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=d
*_i32(a,uint32(l0))=n
Fn19293(m,b)
a=m.M
o=m.ExcPending
if o==0{return l
}
a:return 0
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9132750,28,8405846)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,36,524324,c,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
c:Fn19293(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
}
func Fn19280(m*base.Module,l0 int32){var a,b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
_,_=h,n
a=m.G0
b=m.G4
if a-b<65536{goto c
}
c=m.G0
m.G0=c-32
d=Fn18739(m,l0,5)
e=m.ExcPending
if e!=0{goto a
}
if d!=0{goto d
}
b:q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:f=Fn19019(m,2,l0)
g=m.ExcPending
if g!=0{goto a
}
h=Fn19022(m,2,l0,0)
i=m.ExcPending
if i!=0{goto a
}
Fn19264(m,f)
j=m.ExcPending
if j!=0{goto a
}
k=Fn19019(m,1,l0)
l=m.ExcPending
if l!=0{goto a
}
n=Fn19022(m,1,l0,0)
o=m.ExcPending
if o!=0{goto a
}
Fn19264(m,k)
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn19343(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,h,e,i,j,f,k,l,n,g,b int32
c=1
switch l0{case 0:goto c
default:b=c
case 2:goto d
case 5:goto e
}
b:return b
e:f= *_i32(a,uint32(l1))
k= *_i32(a,uint32(f)+8)
if k!=1{b=c
goto b
}
l=Fn19394(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==1{goto f
}
g=0
g:b=g
goto b
d:i= *_i32(a,uint32(l1))
Fn19369(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l1))=0
return 2
c:d=Fn19368(m,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l1))=d
if d!=0{goto h
}
e=0
i:return e
a:return 0
h:e=2
goto i
f:g=2
goto g
}
func Fn19436(m*base.Module,l0 int32)int32{b:=m.M
var a,d,c,e,f,g,h,i int32
a=Fn18827(m,28,9128290,213)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto b
}
c:return 0
a:return 0
b: *(*int32)(unsafe.Add(b,uint32(a)+8))=1
c=0
*(*int32)(unsafe.Add(b,uint32(a)+16))=c
if l0<=c{goto d
}
e=Fn19437(m,a,l0,1)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto e
}
g= *(*int32)(unsafe.Add(b,uint32(a)+4))
Fn18829(m,g,9128290,478)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn18829(m,a,9128290,479)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto c
d:return a
e:return a
}
func Fn19643(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,j,f,d,e,k,l,n,c,o,g,p,h int32
b=Fn17619(m,l0,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if b==0{return 0
}
if b==0{f= -1
}else{j= *_i32(a,uint32(b))
f=j
}
if f<=0{}else{d=0
for{e=0
if b==e{c=e
}else{if d<0{c=e
}else{k= *_i32(a,uint32(b))
if k<=d{c=e
}else{l= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(l+d<<2))
c=n
}
}
}
*_i32(a,uint32(c)+60)=0
*_i32(a,uint32(c)+56)=2
o=int32(*(*uint8)(unsafe.Add(a,_consts[78])))
*_i32(a,uint32(c)+52)=o
g=d+1
if b==0{h= -1
}else{p= *_i32(a,uint32(b))
h=p
}
if g<h{d=g
continue
}
break
break
}
}
return b
}
func Fn19646(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,j,f,d,e,k,l,n,c,o,g,p,h int32
b=Fn17619(m,l0,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if b==0{return 0
}
if b==0{f= -1
}else{j= *_i32(a,uint32(b))
f=j
}
if f<=0{}else{d=0
for{e=0
if b==e{c=e
}else{if d<0{c=e
}else{k= *_i32(a,uint32(b))
if k<=d{c=e
}else{l= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(l+d<<2))
c=n
}
}
}
*_i32(a,uint32(c)+60)=0
*_i32(a,uint32(c)+56)=3
o=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
*_i32(a,uint32(c)+52)=o
g=d+1
if b==0{h= -1
}else{p= *_i32(a,uint32(b))
h=p
}
if g<h{d=g
continue
}
break
break
}
}
return b
}
func Fn19807(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,q,g,j,r,h,b,c,s,t,u,d,k,i,v,l int32
var w,x,y,n,o,p,e int32
f=Fn19055(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
if f==0{goto d
}
g= -1
if l0==0{e=g
goto a
}
j=l2|l2>>31+1
if l0==0{goto e
}
r= *_i32(a,uint32(l0))
h=r
f:if h<=j{e=g
goto a
}
b=j
g:c=0
if l0==c{d=c
goto b
}
if b<0{d=c
goto b
}
s= *_i32(a,uint32(l0))
if s<=b{d=c
goto b
}
t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t+b<<2))
d=u
b:k= *_i32(a,uint32(d))
i= *_i32(a,uint32(k)+12)
v= *_i32(a,uint32(f)+12)
l=i-v
if l!=0{goto h
}
if i==0{goto i
}
w= *_i32(a,uint32(k)+16)
x= *_i32(a,uint32(f)+16)
y=Fn37983(m,w,x,i)
a=m.M
n=y
j:o=n
k:if o!=0{goto l
}
e=b
a:return e
c:return 0
d:return-2
e:h= -1
goto f
h:n=l
goto j
i:o=0
goto k
l:p=b+1
if p<h{b=p
goto g
}
e=g
goto a
}
func Fn19812(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var a,d,e,f,c,g,b,h,i,j,k,l int32
a=Fn19055(m,l1)
d=m.ExcPending
if d!=0{goto a
}
if a==0{goto b
}
b=Fn19811(m,a,l2,l3,l4)
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto c
}
j=Fn19809(m,l0,b)
k=m.ExcPending
if k!=0{goto a
}
Fn19961(m,b)
l=m.ExcPending
if l==0{return j
}
a:return 0
b:Fn17928(m)
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9120913,279,9313507)
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,11,109,c,c)
g=m.ExcPending
if g!=0{goto a
}
return 0
c:Fn17014(m,a)
i=m.ExcPending
if i!=0{goto a
}
return 0
}
func Fn19870(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,d,b,j,e,k,l,f,c int32
if l0==0{goto d
}
g= *_i32(a,uint32(l0))
h=Fn17001(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==2{c=1
goto b
}
d= *_i32(a,uint32(l0))
if d!=0{e=d
goto c
}
b=Fn17054(m,2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0))=b
if b!=0{e=b
goto c
}
return 0
d:return 0
b:return c
a:return 0
c:k=Fn17000(m,e,2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{c=0
goto b
}
f=1
*_i32(a,uint32(l0)+68)=f
c=f
goto b
}
func Fn19930(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,c,f,g,h,i,j,k,l,d int32
e=m.G0
b=e-16
m.G0=b
c=Fn19944(m,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if c==0{goto b
}
j= *_i32(a,uint32(l0)+20)
k=Fn19938(m,j,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=k
c:m.G0=b+16
return d
a:return 0
b:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9118514,3284,8496711)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b))=l1
Fn17930(m,11,121,8607885,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
goto c
}
func Fn20001(m*base.Module,l0 int32)int32{a:=m.M
var f,g,c,h,d,i,j,b,k,e int32
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+8)
if d==0{goto c
}
e=d
d:return e
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9118740,448,9426752)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,11,786690,c,c)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9118740,454,9426752)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=0
Fn17930(m,6,114,b,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=b
goto d
}
func Fn20066(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,c,f,g,h,i,b,j int32
if l2!=0{goto b
}
c=0
c:if l1==0{goto d
}
f= *_i32(a,uint32(l1)+4)
if f!=4{goto e
}
g= *_i32(a,uint32(l0)+4)
Fn18028(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l1)+8)
b=Fn18049(m,l3,i,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+4)=b
return base.B2i32(b!=0)
b:d= *_i32(a,uint32(l2)+4)
if d==4{e= *_i32(a,uint32(l2)+8)
c=e
goto c
}
return 0
d:return 1
e:return 0
a:return 0
}
func Fn20070(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,c,f,g,h,i,b,j int32
if l2!=0{goto b
}
c=0
c:if l1==0{goto d
}
f= *_i32(a,uint32(l1)+4)
if f!=4{goto e
}
g= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(l0)+4)
Fn17981(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=Fn18003(m,l3,g,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+4)=b
return base.B2i32(b!=0)
b:d= *_i32(a,uint32(l2)+4)
if d==4{e= *_i32(a,uint32(l2)+8)
c=e
goto c
}
return 0
d:return 1
e:return 0
a:return 0
}
func Fn20138(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,h,l,i,j,b,n,d,o,p,q,e,r,f,s int32
var t,u,v,k,w int32
if l1==0{goto b
}
g= *_i32(a,uint32(l1))
if g==0{goto b
}
c=l1
h=g
e:l=Fn37990(m,8969189,h)
a=m.M
if l==0{goto f
}
i=c+20
j= *_i32(a,uint32(i))
if j!=0{c=i
h=j
goto e
}
b:b=0
g:if b!=0{goto h
}
i:s=Fn20536(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return s
c:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9110134,88,8567710)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=0
Fn17930(m,57,104,k,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
f:b=c
goto g
h:n= *_i32(a,uint32(b)+4)
if n!=4{goto c
}
d= *_i32(a,uint32(b)+8)
o=Fn18852(m,d,9419552)
a=m.M
if o==0{e=24424400
goto d
}
p=Fn18852(m,d,9405134)
a=m.M
if p==0{e=24424408
goto d
}
q=Fn18852(m,d,9399443)
a=m.M
if q!=0{f= -1
goto j
}
e=24424416
d:r= *_i32(a,uint32(e))
f=r
j:if f<0{goto c
}
*_i32(a,uint32(l0)+76)=f
goto i
a:return 0
}
func Fn20162(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,W,u,n,o,e,p,v,w,x,y,z,A,B,X int32
var C,f,aB,k,D,aC,aD,Y,aE,aF,E,aG,Z,aH,aa,ab int32
var F,ac,ad,q,G,ae,r,h,af,ag,ah,ai,H,g,aI,I int32
var aJ,aK,aL,aM,J,K,L,N,aN,aj,ak,O,al,am,s,P int32
var an,ao,t,i,ap,aq,ar,as,Q,c,aO,R,aP,aQ,aR,aS int32
var S,T,U,j,aT,aU,V,aV,aW,aX,at,aY,au,aZ,av,aw int32
var l,ax,ay,a0,a1,az,a2,aA int32
b=l0+128
*_i32(a,uint32(l0)+116)=b
d=l2<<3
W= -1
if l1==0{l=W
goto a
}
if b==0{l=W
goto a
}
if d==128{goto b
}
if d==256{goto b
}
if d==192{goto b
}
ax= -2
f:ay=0
*_i32(a,uint32(l0)+52)=ay
*_i32(a,uint32(l0)+48)=12432
if ax<ay{goto g
}
aA=1
h:return aA
a:ax=l
goto f
b:if d==128{goto i
}
if d==192{goto j
}
*_i32(a,uint32(b)+240)=14
c:u= *_i32(a,uint32(l1))
n=16
o= -16711936
e=8
p=int32(uint32((u^base.I32_rotr(u,n))&o)>>(uint(e)%32))^base.I32_rotr(u,e)
*_i32(a,uint32(b))=p
v= *_i32(a,uint32(l1)+4)
w=int32(uint32((v^base.I32_rotr(v,n))&o)>>(uint(e)%32))^base.I32_rotr(v,e)
*_i32(a,uint32(b)+4)=w
x= *_i32(a,uint32(l1)+8)
y=int32(uint32((x^base.I32_rotr(x,n))&o)>>(uint(e)%32))^base.I32_rotr(x,e)
*_i32(a,uint32(b)+8)=y
z= *_i32(a,uint32(l1)+12)
A=int32(uint32((z^base.I32_rotr(z,n))&o)>>(uint(e)%32))^base.I32_rotr(z,e)
*_i32(a,uint32(b)+12)=A
if d==128{goto k
}
F= *_i32(a,uint32(l1)+16)
ac=16
ad= -16711936
q=8
*_i32(a,uint32(b)+16)=int32(uint32((F^base.I32_rotr(F,ac))&ad)>>(uint(q)%32))^base.I32_rotr(F,q)
G= *_i32(a,uint32(l1)+20)
ae=int32(uint32((G^base.I32_rotr(G,ac))&ad)>>(uint(q)%32))^base.I32_rotr(G,q)
*_i32(a,uint32(b)+20)=ae
if d==192{goto l
}
O= *_i32(a,uint32(l1)+24)
al=16
am= -16711936
s=8
*_i32(a,uint32(b)+24)=int32(uint32((O^base.I32_rotr(O,al))&am)>>(uint(s)%32))^base.I32_rotr(O,s)
P= *_i32(a,uint32(l1)+28)
an=int32(uint32((P^base.I32_rotr(P,al))&am)>>(uint(s)%32))^base.I32_rotr(P,s)
*_i32(a,uint32(b)+28)=an
ao=0
if d!=256{l=ao
goto a
}
t= -192
i=an
ap=A
aq=p
ar=w
as=y
Q=24399120
m:c=t+b
aO= *_i32(a,uint32(Q))
R=1020
aP=int32(*_u8(a,uint32(int32(uint32(i)>>22)&R)+uint32(_consts[80])))
aQ=int32(*_u8(a,uint32(int32(uint32(i)>>14)&R)+uint32(_consts[81])))
aR=int32(*_u8(a,uint32(int32(uint32(i)>>6)&R)+uint32(_consts[82])))
aS=int32(*_u8(a,uint32(i&255<<2)+uint32(_consts[83])))
S=aO^(aP^(aQ<<24^aq^aR<<16^aS<<8))
*_i32(a,uint32(c+224))=S
T=S^ar
*_i32(a,uint32(c+228))=T
U=T^as
*_i32(a,uint32(c+232))=U
j=ap^U
*_i32(a,uint32(c+236))=j
if t==0{l=ao
goto a
}
aT=int32(*_u8(a,uint32(j&255<<2)+uint32(_consts[80])))
aU= *_i32(a,uint32(c+208))
V=1020
aV=int32(*_u8(a,uint32(int32(uint32(j)>>22)&V)+uint32(_consts[81])))
aW=int32(*_u8(a,uint32(int32(uint32(j)>>14)&V)+uint32(_consts[82])))
aX=int32(*_u8(a,uint32(int32(uint32(j)>>6)&V)+uint32(_consts[83])))
at=aT^(aU^aV<<24^aW<<16^aX<<8)
*_i32(a,uint32(c+240))=at
aY= *_i32(a,uint32(c+212))
au=aY^at
*_i32(a,uint32(c+244))=au
aZ= *_i32(a,uint32(c+216))
av=aZ^au
*_i32(a,uint32(c+248))=av
aw=i^av
*_i32(a,uint32(c+252))=aw
t=t+32
i=aw
ap=j
aq=S
ar=T
as=U
Q=Q+4
goto m
i: *_i32(a,uint32(b)+240)=10
goto c
j: *_i32(a,uint32(b)+240)=12
goto c
d:l=0
goto a
k:B= -160
X=p
C=24399120
n:f=b+B
aB= *_i32(a,uint32(C))
k= *_i32(a,uint32(f+172))
D=1020
aC=int32(*_u8(a,uint32(int32(uint32(k)>>14)&D)+uint32(_consts[81])))
aD=int32(*_u8(a,uint32(int32(uint32(k)>>6)&D)+uint32(_consts[82])))
Y=16
aE=int32(*_u8(a,uint32(k&255<<2)+uint32(_consts[83])))
aF=int32(*_u8(a,uint32(int32(uint32(k)>>22)&D)+uint32(_consts[80])))
E=aB^(aC<<24^X^aD<<(uint(Y)%32)^aE<<8^aF)
*_i32(a,uint32(f+176))=E
aG= *_i32(a,uint32(f+164))
Z=aG^E
*_i32(a,uint32(f+180))=Z
aH= *_i32(a,uint32(f+168))
aa=aH^Z
*_i32(a,uint32(f+184))=aa
*_i32(a,uint32(f+188))=k^aa
ab=B+Y
if ab!=0{B=ab
X=E
C=C+4
goto n
}
goto d
l:r= -168
h=ae
af=A
ag=p
ah=w
ai=y
H=24399120
o:g=r+b
aI= *_i32(a,uint32(H))
I=1020
aJ=int32(*_u8(a,uint32(int32(uint32(h)>>22)&I)+uint32(_consts[80])))
aK=int32(*_u8(a,uint32(int32(uint32(h)>>14)&I)+uint32(_consts[81])))
aL=int32(*_u8(a,uint32(int32(uint32(h)>>6)&I)+uint32(_consts[82])))
aM=int32(*_u8(a,uint32(h&255<<2)+uint32(_consts[83])))
J=aI^(aJ^(aK<<24^ag^aL<<16^aM<<8))
*_i32(a,uint32(g+192))=J
K=J^ah
*_i32(a,uint32(g+196))=K
L=K^ai
*_i32(a,uint32(g+200))=L
N=af^L
*_i32(a,uint32(g+204))=N
if r==0{goto d
}
aN= *_i32(a,uint32(g+184))
aj=aN^N
*_i32(a,uint32(g+208))=aj
ak=h^aj
*_i32(a,uint32(g+212))=ak
r=r+24
h=ak
af=N
ag=J
ah=K
ai=L
H=H+4
goto o
g:Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto e
}
Fn17929(m,9119489,56,8411816)
a=m.M
a1=m.ExcPending
if a1!=0{goto e
}
az=0
Fn17930(m,57,101,az,az)
a=m.M
a2=m.ExcPending
if a2==0{aA=0
goto h
}
e:return 0
}
func Fn20302(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var e,f,b,c,g,h,a,i,d int32
if uint32(l3)<uint32(l5){goto b
}
e=Fn20303(m,l0,l1,l2,l5,l4,l5)
f=m.ExcPending
if f!=0{goto a
}
if e!=0{d=1
goto c
}
b=102
c=227
d:Fn17928(m)
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9122595,c,8895745)
h=m.ExcPending
if h!=0{goto a
}
a=0
Fn17930(m,57,b,a,a)
i=m.ExcPending
if i!=0{goto a
}
d=a
c:return d
b:b=106
c=222
goto d
a:return 0
}
func Fn20376(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,h,l,i,j,b,n,d,o,p,q,e,r,f,s int32
var t,u,v,k,w int32
if l1==0{goto b
}
g= *_i32(a,uint32(l1))
if g==0{goto b
}
c=l1
h=g
e:l=Fn37990(m,8969189,h)
a=m.M
if l==0{goto f
}
i=c+20
j= *_i32(a,uint32(i))
if j!=0{c=i
h=j
goto e
}
b:b=0
g:if b!=0{goto h
}
i:s=Fn20536(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return s
c:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9110187,85,8567737)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=0
Fn17930(m,57,104,k,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
f:b=c
goto g
h:n= *_i32(a,uint32(b)+4)
if n!=4{goto c
}
d= *_i32(a,uint32(b)+8)
o=Fn18852(m,d,9419552)
a=m.M
if o==0{e=24424400
goto d
}
p=Fn18852(m,d,9405134)
a=m.M
if p==0{e=24424408
goto d
}
q=Fn18852(m,d,9399443)
a=m.M
if q!=0{f= -1
goto j
}
e=24424416
d:r= *_i32(a,uint32(e))
f=r
j:if f<0{goto c
}
*_i32(a,uint32(l0)+76)=f
goto i
a:return 0
}
func Fn20416(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d int64
var f,g,e,h,b,i,j,c,k,l int32
d=0
*_i64(a,uint32(l0)+672)=d
*_i64(a,uint32(l0)+664)=d
*_i32(a,uint32(l0)+688)= -1
f=int32(*_u8(a,uint32(l0)+680))
g=f&252
*_u8(a,uint32(l0)+680)=uint8(g)
e=l0+128
h=int32(*_u8(a,uint32(l0)+80))
if h&2!=0{goto a
}
c=0
k=Fn20387(m,e,l1,l2,c,c,c)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
return k
a:b=0
i=Fn20385(m,e,l1,l2,b,b,b)
a=m.M
j=m.ExcPending
if j==0{return i
}
b:return 0
}
func Fn20458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var e,f,b,c,g,h,a,i,d int32
if uint32(l3)<uint32(l5){goto b
}
e=Fn20459(m,l0,l1,l2,l5,l4,l5)
f=m.ExcPending
if f!=0{goto a
}
if e!=0{d=1
goto c
}
b=102
c=176
d:Fn17928(m)
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9122646,c,8895767)
h=m.ExcPending
if h!=0{goto a
}
a=0
Fn17930(m,57,b,a,a)
i=m.ExcPending
if i!=0{goto a
}
d=a
c:return d
b:b=106
c=171
goto d
a:return 0
}
func Fn20608(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,c,g,h,i,j,k,l,d,e int32
f=m.G0
b=f-16
m.G0=b
c= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+12)=c
if l3==0{goto c
}
g=Fn20607(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto d
}
i= *_i32(a,uint32(l0)+8)
j=Fn17994(m,i,l1,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b)+12)
d=base.B2i32(j!=0)
e=l
b: *_i32(a,uint32(l2))=e
m.G0=b+16
return d
c:d=1
e=c
goto b
a:return 0
d:d=0
e=c
goto b
}
func Fn20873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var c,f,e,g,d,b,h,i,j,k,l,n,o,p,q,r int32
_,_,_,_,_=h,j,l,o,q
c=0
f= *_i32(a,uint32(l0))
e= *_i32(a,uint32(f)+144)
g= *_i32(a,uint32(e)+36)
d= *_i32(a,uint32(e)+12)
b= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,b,c,int32(200))
*_i32(a,uint32(b)+396)=c
*_i32(a,uint32(b)+376)=c
h=Fn20783(m,b,l1,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn20783(m,b,l2,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn20783(m,b,l3,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn20783(m,b,l4,l5)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn20784(m,b,l6,g)
a=m.M
r=m.ExcPending
if r==0{return 1
}
a:return 0
}
func Fn20891(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+12)
Fn18831(m,b,c,9119302,101)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+12)
Fn18831(m,e,f,9119302,102)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(l0)+20)
Fn18831(m,h,i,9119302,103)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+24)
Fn18459(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn18829(m,l0,9119302,105)
a=m.M
n=m.ExcPending
if n==0{goto c
}
a:return
}
func Fn20934(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,i,j,k,l,n,b,f,o,c,p,g,h,q,r,d int32
var s int32
e=0
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+260)
n= *_i32(a,uint32(l)+4)
b=n
c:f= *_i32(a,uint32(b))
if f!=0{goto d
}
c=0
e:if l2!=4{d=e
goto a
}
if c==0{d=e
goto a
}
p= *_i32(a,uint32(l1))
g= *_i32(a,uint32(l0)+264)
if g!=0{goto f
}
h=135
g:q=m.T0[c].(func(*base.Module,int32,int32,int32,int32)int32)(m,p,h,l3,l4)
a=m.M
r=m.ExcPending
if r!=0{goto h
}
d=q
a:s=m.G0
m.G0=s+32
return d
b:base.Wasm_trap_unreachable()
for{}
d:if f!=42{b=b+8
goto c
}
o= *_i32(a,uint32(b+4))
c=o
goto e
f:h=g
goto g
h:return 0
}
func Fn21035(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,b,h,d,i,f,j,k,l,e int32
c=0
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+12)=h
d=Fn20003(m,b+12,l1,c,c,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d==0{e=c
goto b
}
f=Fn18492(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18570(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f==0{e=c
goto b
}
l= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0))=l
e=f
b:m.G0=b+16
return e
a:return 0
}
func Fn21048(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,h,a,c,i,e,j,k,l,f,g int32
d=0
h=m.G0
a=h-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=d
c=Fn21049(m,a+12,l1,d)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if c<0{goto b
}
e= *(*int32)(unsafe.Add(b,uint32(a)+12))
j=Fn17210(m,l0,e,c)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn18829(m,e,9122138,630)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if j!=c{goto c
}
f=c
d:g=f
e:m.G0=a+16
return g
a:return 0
b:g= -1
goto e
c:f= -1
goto d
}
func Fn21050(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var g,a,c,h,d,i,j,k,e,f int32
g=m.G0
a=g-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
c=Fn21049(m,a+12,l1,1)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if c<0{goto b
}
d= *(*int32)(unsafe.Add(b,uint32(a)+12))
i=Fn17210(m,l0,d,c)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,d,9122138,630)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if i!=c{goto c
}
e=c
d:f=e
e:m.G0=a+16
return f
a:return 0
b:f= -1
goto e
c:e= -1
goto d
}
func Fn21060(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,i,j,k,l,n,b,f,o,c,p,g,h,q,r,d int32
var s int32
e=0
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l)+8)
b=n
c:f= *_i32(a,uint32(b))
if f!=0{goto d
}
c=0
e:if l2!=4{d=e
goto a
}
if c==0{d=e
goto a
}
p= *_i32(a,uint32(l1))
g= *_i32(a,uint32(l0)+8)
if g!=0{goto f
}
h=135
g:q=m.T0[c].(func(*base.Module,int32,int32,int32,int32)int32)(m,p,h,l3,l4)
a=m.M
r=m.ExcPending
if r!=0{goto h
}
d=q
a:s=m.G0
m.G0=s+32
return d
b:base.Wasm_trap_unreachable()
for{}
d:if f!=42{b=b+8
goto c
}
o= *_i32(a,uint32(b+4))
c=o
goto e
f:h=g
goto g
h:return 0
}
func Fn21065(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var g,h,i,a,d,e,j,k,l,n,f,c int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
a=i-16
m.G0=a
d= -1
if l3==0{c=d
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(l3)))
if e==0{c=d
goto a
}
j= *(*int32)(unsafe.Add(b,uint32(l3)+4))
k=m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,a+12,0,j)
b=m.M
l=m.ExcPending
if l!=0{goto c
}
n= *(*int32)(unsafe.Add(b,uint32(a)+12))
if k!=0{goto d
}
f= -1
e:c=f
a:m.G0=a+16
return c
b:base.Wasm_trap_unreachable()
for{}
c:return 0
d:f=n
goto e
}
func Fn21072(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,i,j,k,l,n,b,f,o,c,p,g,h,q,r,d int32
var s int32
e=0
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+260)
n= *_i32(a,uint32(l)+8)
b=n
c:f= *_i32(a,uint32(b))
if f!=0{goto d
}
c=0
e:if l2!=4{d=e
goto a
}
if c==0{d=e
goto a
}
p= *_i32(a,uint32(l1))
g= *_i32(a,uint32(l0)+264)
if g!=0{goto f
}
h=135
g:q=m.T0[c].(func(*base.Module,int32,int32,int32,int32)int32)(m,p,h,l3,l4)
a=m.M
r=m.ExcPending
if r!=0{goto h
}
d=q
a:s=m.G0
m.G0=s+32
return d
b:base.Wasm_trap_unreachable()
for{}
d:if f!=42{b=b+8
goto c
}
o= *_i32(a,uint32(b+4))
c=o
goto e
f:h=g
goto g
h:return 0
}
func Fn21495(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,b,g,h,c,i,j,k,d int32
if l0==0{goto a
}
if l1==0{goto a
}
e= *_i32(a,uint32(l1)+72)
f= *_i32(a,uint32(l0))
if e!=f{goto a
}
b= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l1)+80)=b+1
if 0<b{goto c
}
a:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
Fn17929(m,9129375,87,8498784)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
c=0
Fn17930(m,57,786691,c,c)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
d=0
d:return d
c:j= *_i32(a,uint32(l0)+4)
Fn18343(m,j)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(l0)+4)=l1
d=1
goto d
}
b:return 0
}
func Fn21497(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,c,h,i,j int32
if l0==0{goto a
}
if l1==0{goto a
}
d= *_i32(a,uint32(l1)+72)
e= *_i32(a,uint32(l0))
if d!=e{goto a
}
b= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l1)+80)=b+1
if 0<b{goto c
}
a:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
Fn17929(m,9129375,125,8671234)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
c=0
Fn17930(m,57,786691,c,c)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
return 0
c:i= *_i32(a,uint32(l0)+8)
Fn18343(m,i)
a=m.M
j=m.ExcPending
if j==0{*_i32(a,uint32(l0)+8)=l1
return 1
}
b:return 0
}
func Fn21558(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b= *_i32(a,uint32(l0)+144)
c= *_i32(a,uint32(l0))
Fn18459(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn20067(m,l0+4)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+148)
g= *_i32(a,uint32(l0)+156)
Fn18831(m,f,g,9130928,73)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+152)
j= *_i32(a,uint32(l0)+160)
Fn18831(m,i,j,9130928,74)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn18832(m,l0,168)
a=m.M
l=m.ExcPending
if l==0{*_i32(a,uint32(l0)+144)=b
return
}
a:return
}
func Fn21656(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n int32
var b int64
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+4)
Fn18459(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+8)
Fn18459(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+16)
Fn18831(m,h,i,9130394,156)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
Fn18831(m,k,l,9130394,157)
a=m.M
n=m.ExcPending
if n==0{b=0
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
return
}
a:return
}
func Fn21697(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,b,c,i,d,j,k,e int32
f= *_i32(a,uint32(l0))
Fn18343(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0))=0
h= *_i32(a,uint32(l1)+76)
if h!=0{goto b
}
b=9364157
c:c=Fn18701(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+36)=c
if c==0{goto d
}
*_i32(a,uint32(l0)+32)=9286569
d= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l1)+80)=d+1
if 0<d{goto e
}
e=0
f:return e
a:return 0
b:b=9368451
goto c
d:return-2
e: *_i32(a,uint32(l0)+20)=4096
*_i32(a,uint32(l0))=l1
j=Fn21698(m,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=j
goto f
}
func Fn21710(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,g,c,h,i,j int32
d= *_i32(a,uint32(l1)+32)
if d==0{goto b
}
*_i64(a,uint32(l0)+40)=4096
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l0)+36)
if c!=0{goto c
}
d:i=Fn21711(m,l0,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9126436,121,8499470)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b=0
Fn17930(m,57,128,b,b)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
c:Fn18832(m,c,32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
goto d
}
func Fn21713(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,g,c,h,i,j int32
d= *_i32(a,uint32(l1)+40)
if d==0{goto b
}
*_i64(a,uint32(l0)+40)=8192
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l0)+36)
if c!=0{goto c
}
d:i=Fn21711(m,l0,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9126436,133,8499519)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b=0
Fn17930(m,57,128,b,b)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
c:Fn18832(m,c,32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
goto d
}
func Fn21738(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,d,g,n,h,i,e,o,p,j,q,r,s,t,u int32
var k,l,b int32
c=1
if l2==0{b=c
goto a
}
if l2==0{goto c
}
f= *_i32(a,uint32(l2))
if f==0{goto c
}
d=l2
g=f
d:n=Fn37990(m,8520368,g)
a=m.M
if n==0{goto e
}
h=d+20
i= *_i32(a,uint32(h))
if i!=0{d=h
g=i
goto d
}
c:e=0
f:if e==0{b=c
goto a
}
o=Fn18922(m,e,l1,0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{b=c
goto a
}
j= *_i32(a,uint32(l1))
if j==0{b=c
goto a
}
q= *_i32(a,uint32(j)+96)
r=Fn18732(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t=Fn18732(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if r!=t{goto g
}
k= *_i32(a,uint32(l1))
l= *_i32(a,uint32(k)+84)
*_i32(a,uint32(k)+84)=l+1
if 0<l{b=c
goto a
}
b=0
a:return b
e:e=d
goto f
b:return 0
g: *_i32(a,uint32(l1))=0
return 1
}
func Fn21792(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,g,h,i,f,j,k,l,c int32
b=0
if l1==b{c=b
goto b
}
if l0==0{c=b
goto b
}
d= *_i32(a,uint32(l1)+8)
if d==0{c=b
goto b
}
e=Fn17761(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if e==0{goto c
}
k= *_i32(a,uint32(l0)+68)
Fn17755(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+68)=e
c=1
b:return c
a:return 0
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9121902,1035,8687380)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
f=0
Fn17930(m,57,176,f,f)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn21866(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+4)
c=1
*_i32(a,uint32(l0)+4)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+12)
Fn18836(m,d,e,9121663,93)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+24)
Fn18829(m,g,9121663,94)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn20064(m,l0+16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,l0,9121663,97)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return
a:return
}
func Fn21973(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,d,g,n,h,i,e,o,p,j,q,r,s,t,u int32
var k,l,b int32
c=1
if l2==0{b=c
goto a
}
if l2==0{goto c
}
f= *_i32(a,uint32(l2))
if f==0{goto c
}
d=l2
g=f
d:n=Fn37990(m,8520368,g)
a=m.M
if n==0{goto e
}
h=d+20
i= *_i32(a,uint32(h))
if i!=0{d=h
g=i
goto d
}
c:e=0
f:if e==0{b=c
goto a
}
o=Fn18922(m,e,l1,0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{b=c
goto a
}
j= *_i32(a,uint32(l1))
if j==0{b=c
goto a
}
q= *_i32(a,uint32(j)+4)
r=Fn18732(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t=Fn18732(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if r!=t{goto g
}
k= *_i32(a,uint32(l1))
l= *_i32(a,uint32(k)+84)
*_i32(a,uint32(k)+84)=l+1
if 0<l{b=c
goto a
}
b=0
a:return b
e:e=d
goto f
b:return 0
g: *_i32(a,uint32(l1))=0
return 1
}
func Fn22108(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,k,d,l,b,e,n,o,p,q,r,s,c,t int32
var u,v,f int32
var g int64
h=Fn22109(m,l0,l3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto b
}
f=0
c:return f
a:return 0
b:if l1==0{v= *_i32(a,uint32(l0)+4)
f=base.B2i32(v==0)
goto c
}
if l2==32{b=l0+16
e=0
n= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+192)=n
o= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(b)+196)=o
p= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+200)=p
q= *_i32(a,uint32(l1)+28)
g=0
*_i64(a,uint32(b))=g
*_i32(a,uint32(b)+204)=q
*_i64(a,uint32(b)+8)=g
*_i32(a,uint32(b)+16)=e
r= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+20)=r&268435455
s= *_i32(a,uint32(l1)+4)
c=268435452
*_i32(a,uint32(b)+24)=s&c
t= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+28)=t&c
u= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+224)=e
*_i32(a,uint32(b)+32)=u&c
*_i64(a,uint32(l0)+4)=4294967296
return 1
}
Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9120172,90,8411912)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=0
Fn17930(m,57,105,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
}
func Fn22174(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e,f,g,h int32
c= *_i32(a,uint32(l0))
if c==0{goto b
}
d= *_i32(a,uint32(c))
if d!=1{return 0
}
b:b= *_i32(a,uint32(l0)+140)
Fn18832(m,b+16,111)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18832(m,b+127,111)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn18832(m,b+238,111)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+136)=0
h= *_i32(a,uint32(l0))
if h==0{}
c:return 1
a:return 0
goto c
}
func Fn22227(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,e,f,c,g,h,d,i,j int32
a=Fn18827(m,352,9130168,142)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a!=0{goto b
}
c:return 0
a:return 0
b:if l0==0{goto d
}
f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
e: *(*int32)(unsafe.Add(b,uint32(a)))=c
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+16)))
h=g|2
*(*uint8)(unsafe.Add(b,uint32(a)+16))=uint8(h)
if l1==0{goto f
}
d=Fn18840(m,l1,9130168,149)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=d
if d!=0{goto g
}
Fn18829(m,a,9130168,150)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
goto c
d:c=0
goto e
f:return a
g:return a
}
func Fn22294(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,e,f,g,h,c,d,i,j int32
a=Fn18827(m,364,9130021,176)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a!=0{goto b
}
c:return 0
a:return 0
b:f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+16)))
g=f|2
*(*uint8)(unsafe.Add(b,uint32(a)+16))=uint8(g)
if l0==0{goto d
}
h= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=h
e: *(*int32)(unsafe.Add(b,uint32(a)))=c
if l1==0{goto f
}
d=Fn18840(m,l1,9130021,186)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=d
if d!=0{goto g
}
Fn18829(m,a,9130021,187)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
goto c
d:c=0
goto e
f:return a
g:return a
}
func Fn22310(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
b= *_i32(a,uint32(l0)+336)
Fn17985(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+332)
Fn17981(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+4)
Fn18829(m,f,9130021,647)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+344)
Fn18829(m,h,9130021,648)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+8)
Fn17726(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+352)
Fn17305(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+356)
Fn17305(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn18829(m,l0,9130021,652)
a=m.M
q=m.ExcPending
if q==0{return
}
a:return
}
func Fn22417(m*base.Module,l0 int32)int32{a:=m.M
var g,b,d,h,i,j,c,k,l,n,o,e,p,f int32
g=m.G0
b=g+ -64
m.G0=b
d= *_i32(a,uint32(l0)+584)
if d!=0{goto b
}
f=0
c:m.G0=b- -64
return f
b:h=Fn20678(m,d,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto d
}
e=0
e:Fn18832(m,b,64)
a=m.M
p=m.ExcPending
if p==0{f=e
goto c
}
a:return 0
d:j= *_i32(a,uint32(l0))
c=0
k= *_i32(a,uint32(l0)+588)
l= *_i32(a,uint32(l0)+592)
n=Fn20680(m,j,1,b,64,c,c,c,k,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=n
goto e
}
func Fn22419(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
if l1==0{goto b
}
b=int32(*_u8(a,uint32(l1)))
if b==0{goto b
}
Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9130069,215,8498550)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17930(m,57,122,8563647,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return 0
b: *_i32(a,uint32(l0)+576)=0
if l2!=0{goto c
}
f= *_i32(a,uint32(l0))
if f==0{goto c
}
g=Fn22420(m,l0,l3)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
c:i=Fn22412(m,l0,l2,l3,16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
}
func Fn22467(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,g,h,f,i,j,k,l,c int32
b=0
if l0==b{c=b
goto b
}
d= *_i32(a,uint32(l0)+24)
if d==0{c=b
goto b
}
e=int32(*_u8(a,uint32(l0)+16))
if e&8==0{goto c
}
j=e&223
*_u8(a,uint32(l0)+16)=uint8(j)
k=Fn17992(m,d,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=k
b:return c
c:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9129927,847,8895945)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
f=0
Fn17930(m,57,240,f,f)
a=m.M
i=m.ExcPending
if i==0{return 0
}
a:return 0
}
func Fn22566(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,g,h,d,i,e,j,k,l,n,c int32
b=0
if l0==b{c=b
goto b
}
if l1==0{goto c
}
e= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=e+1
if base.B2i32(0<e)==0{c=b
goto b
}
j= *_i32(a,uint32(l0)+8)
Fn17726(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+8)=l1
d:l=Fn22567(m,l0,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=l
b:return c
c:f= *_i32(a,uint32(l0)+8)
if f!=0{goto d
}
Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9130214,149,8499593)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
Fn17930(m,57,114,d,d)
a=m.M
i=m.ExcPending
if i==0{return 0
}
a:return 0
}
func Fn22797(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i int32
var b int64
c= *_i32(a,uint32(l0))
Fn20067(m,l0+4)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+20)
Fn18829(m,e,9135620,120)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(l0)+16)
Fn18831(m,g,h,9135620,121)
a=m.M
i=m.ExcPending
if i==0{b=0
*_i64(a,uint32(l0))=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i32(a,uint32(l0))=c
return
}
a:return
}
func Fn22878(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-32
m.G0=a
if 0<l0{goto a
}
b:m.G0=a+32
return l1
a: *(*int64)(unsafe.Add(b,uint32(a)+20))=0
*(*int32)(unsafe.Add(b,uint32(a)+16))=l0
c=0
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
*(*uint16)(unsafe.Add(b,uint32(a)+28))=uint16(c)
*(*int32)(unsafe.Add(b,uint32(a)+4))=l3
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
Fn22862(m,a+8,l2,l3)
b=m.M
e=m.ExcPending
if e==0{f= *(*int32)(unsafe.Add(b,uint32(a)+24))
g=0
*(*uint8)(unsafe.Add(b,uint32(l1+f)))=uint8(g)
goto b
}
return 0
}
func Fn22918(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j,c,k,l,n,o,p int32
_=h
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b=int32(*_i16(a,uint32(l0)+16))
if b<0{goto c
}
c=b
d:if c&4096!=0{goto e
}
a:o=1
*_u16(a,uint32(l0)+16)=uint16(o)
p=m.G0
m.G0=p+32
return
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(l0))
h=Fn23238(m,l0,g)
a=m.M
i=m.ExcPending
if i==0{j=int32(*_u16(a,uint32(l0)+16))
c=j
goto d
}
f:return
e:k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+36)
m.T0[l].(func(*base.Module,int32))(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
goto a
goto a
}
func Fn22952(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,h,i,j,c,k,l,n,o,p,q,d int32
b= *_i32(a,uint32(l0)+20)
e=int32(*_u8(a,uint32(l0)+28))
if e&4==0{goto b
}
f= *_i32(a,uint32(b)+28)
g= *_i32(a,uint32(l0)+24)
if uint32(f)<uint32(g){goto b
}
h= *_i32(a,uint32(b)+104)
if h==0{goto c
}
i=Fn22942(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
b:c= *_i32(a,uint32(b)+44)
if c!=0{goto d
}
k= *_i32(a,uint32(b)+156)
l= *_i32(a,uint32(b)+168)
if uint32(l)<uint32(k){goto e
}
p=Fn22944(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=p
f:return d
c:return 0
a:return 0
d:d=c
goto f
e:n=Fn22943(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return n
}
func Fn23161(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0)+8)
if l1<c{b= *_i32(a,uint32(l0)+4)
if l1==1{d= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=d-1
}else{if 2<=c{e= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=e-1
}else{}
f= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=f-1
}
*_i32(a,uint32(l0)+8)=l1
}else{}
return 0
}
func Fn23487(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,g,f,h,i,j,b,d int32
e=l1
c= *_i32(a,uint32(l0)+108)
g= *_i32(a,uint32(l0)+112)
if g<=c{f=0
h=Fn23055(m,l0,e,l2,f,f)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
return h
}
*_i32(a,uint32(l0)+108)=c+1
j= *_i32(a,uint32(l0)+104)
b=j+c*20
d=0
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=l2
*_u16(a,uint32(b)+2)=uint16(d)
*_u8(a,uint32(b))=uint8(e)
*_u8(a,uint32(b)+1)=uint8(d)
return c
}
func Fn23642(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,f,g,c,h,d,i,j int32
var k float64
var l int64
_,_=f,i
e=m.G0
b=e-16
m.G0=b
if l1!=0{goto b
}
c:m.G0=b+16
return
b:f=Fn23116(m,l1,b+8)
a=m.M
if l2!=0{goto d
}
e:g= *_i32(a,uint32(l0))
c=Fn22872(m,g,8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c!=0{goto f
}
g:d=0
i=Fn23478(m,l0,154,d,l3,d,c,-13)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto c
d:k= *_f64(a,uint32(b)+8)
*_f64(a,uint32(b)+8)=base.F64_neg(k)
goto e
a:return
f:l= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c))=l
goto g
}
func Fn23777(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,g,b,e,h,f,i,j int32
c= *_i32(a,uint32(l1)+24)
d= *_i32(a,uint32(c))
if d<=0{goto a
}
g= *_i32(a,uint32(l0)+24)
b=c+16
e=d
b:h= *_i32(a,uint32(b))
if g!=h{goto c
}
i=1
*_u16(a,uint32(l0)+20)=uint16(i)
j= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=j|536870912
a:return 0
c:f=e-1
if f!=0{b=b+48
e=f
goto b
}
goto a
goto a
}
func Fn23837(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,i,c,b,j,k,l int32
var n,d int64
e= *_i32(a,uint32(l0)+8)
f=int32(*_i16(a,uint32(e)+16))
if 0<=f{goto a
}
i= *_i32(a,uint32(e)+8)
c=i
b:if c!=0{goto c
}
d=0
d:b= *_i32(a,uint32(l0))
j=int32(*_u8(a,uint32(b)+17))
if j&144!=0{goto e
}
l=4
*_u16(a,uint32(b)+16)=uint16(l)
*_i64(a,uint32(b))=d
return
a:g=Fn23012(m,l0,0)
a=m.M
h=m.ExcPending
if h==0{c=g
goto b
}
f:return
c:n= *_i64(a,uint32(c))
d=n
goto d
e:Fn22916(m,b,d)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
return
}
func Fn23877(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,i,c,b,j,k,l int32
var n,d int64
e= *_i32(a,uint32(l0)+8)
f=int32(*_i16(a,uint32(e)+16))
if 0<=f{goto a
}
i= *_i32(a,uint32(e)+8)
c=i
b:if c!=0{goto c
}
d=0
d:b= *_i32(a,uint32(l0))
j=int32(*_u8(a,uint32(b)+17))
if j&144!=0{goto e
}
l=4
*_u16(a,uint32(b)+16)=uint16(l)
*_i64(a,uint32(b))=d
return
a:g=Fn23012(m,l0,8)
a=m.M
h=m.ExcPending
if h==0{c=g
goto b
}
f:return
c:n= *_i64(a,uint32(c))
d=n
goto d
e:Fn22916(m,b,d)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
return
}
func Fn23897(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var u,b,v,w,x,y,f,g,z,A,h,i,d,j,B,C int32
var D,k,l,E,n,o,F,p,G,H,I,J,K,q,r,L int32
var e,N,O,P int32
var c,s,t,Q int64
var R float64
u=m.G0
b=u-48
m.G0=b
v=Fn23898(m,l0,l1,l2,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{goto d
}
e:m.G0=b+48
return
b:return
d:x=int32(*_u8(a,uint32(b)+40))
if x!=0{goto a
}
y=int32(*_u8(a,uint32(b)+41))
if y==0{goto f
}
g= *_i32(a,uint32(b)+8)
if uint32(g-10000)<4294952583{goto g
}
z= *_i32(a,uint32(b)+16)
A= *_i32(a,uint32(b)+12)
h=g
i=z
d=A
h:j=int32(*_u8(a,uint32(b)+44))
if j&1==0{goto i
}
g:c=0
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
B=2
*_u8(a,uint32(b)+44)=uint8(B)
j:Q= *_i64(a,uint32(b))
e= *_i32(a,uint32(l0))
N=int32(*_u8(a,uint32(e)+17))
if N&144!=0{goto k
}
c:P=8
*_u16(a,uint32(e)+16)=uint16(P)
*_f64(a,uint32(e))=base.F64_div(base.F64_convert_i64_s(Q),float64(8.64e+07))
goto e
a:goto j
i:C=1
*_u8(a,uint32(b)+40)=uint8(C)
D=base.B2i32(d<3)
if d<3{goto l
}
k=d
m:l=306001
E=base.I32_div_s(k*l+l,int32(10000))
n=h-D
o=100
F=base.I32_div_u_s(n*36525+172251900,o)
p=(n+4800)&65535
G=base.I32_div_u_s(p,o)
H=base.I32_div_u_s(p,int32(400))
s=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(i+E+F-G+H+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(b))=s
I=int32(*_u8(a,uint32(b)+42))
if I==0{goto a
}
J= *_i32(a,uint32(b)+24)
K= *_i32(a,uint32(b)+20)
R= *_f64(a,uint32(b)+32)
t=base.I64_extend_i32_s(J*60000+K*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(R,float64(1000)),float64(0.5)))+s)
*_i64(a,uint32(b))=t
q= *_i32(a,uint32(b)+28)
if q==0{goto a
}
r=0
*_u16(a,uint32(b)+41)=uint16(r)
*_i32(a,uint32(b)+28)=r
L=j&230|8
*_u8(a,uint32(b)+44)=uint8(L)
*_i64(a,uint32(b))=t-base.I64_extend_i32_s(q*60000)
goto a
f:f=1
h=2000
i=f
d=f
goto h
l:k=d+12
goto m
k:Fn22918(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto c
goto c
}
func Fn24044(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,c,b,g,h,i,d,j,k,l,n,o,e int32
f= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(f)+52)
if c!=0{goto b
}
c:j= *_i32(a,uint32(l0)+32)
if l1<j{goto d
}
e=0
e:return e
b:b=c
f:g= *_i32(a,uint32(b)+24)
if g!=1{goto a
}
h= *_i32(a,uint32(b))
if h!=l0{goto a
}
i= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=i|32
a:d= *_i32(a,uint32(b)+4)
if d!=0{b=d
goto f
}
goto c
d:k= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(k)+120)=0
l= *_i32(a,uint32(l0)+20)
n=Fn24038(m,l)
a=m.M
o=m.ExcPending
if o==0{e=n
goto e
}
return 0
}
func Fn24097(m*base.Module,l0 int32){a:=m.M
var i,j,k,l,c,e,b,n,o,p,q,d,f,r,g,s int32
var t,h,u,v int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
*_i64(a,uint32(l0)+4)=1
l= *_i32(a,uint32(l0)+36)
if 0<l{goto c
}
d:v=m.G0
m.G0=v+32
return
b:base.Wasm_trap_unreachable()
for{}
c:c=l0+40
e=0
e:b= *_i32(a,uint32(c))
n=m.G0
o=m.G4
if n-o<65536{goto f
}
p=m.G0
m.G0=p-32
*_i64(a,uint32(b)+4)=1
q= *_i32(a,uint32(b)+36)
if 0<q{goto g
}
a:t=m.G0
m.G0=t+32
h=e+1
u= *_i32(a,uint32(l0)+36)
if h<u{c=c+4
e=h
goto e
}
goto d
f:base.Wasm_trap_unreachable()
for{}
g:d=b+40
f=0
h:r= *_i32(a,uint32(d))
Fn24097(m,r)
a=m.M
g=f+1
s= *_i32(a,uint32(b)+36)
if g<s{d=d+4
f=g
goto h
}
goto a
goto a
}
func Fn24153(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,d,g,e,h,i,c,j,k,l,b int32
f=int32(*_u8(a,uint32(l0)+60))
if f&8!=0{goto b
}
c:e=25
if l1<0{b=e
goto a
}
h= *_i32(a,uint32(l0)+112)
if h<=l1{b=e
goto a
}
i= *_i32(a,uint32(l0)+116)
c=i+l1*12
j= *_i32(a,uint32(c))
*_i32(a,uint32(l2))=j
k= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l3))=k
l= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l4))=l
b=0
a:return b
b:d=Fn24152(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
if d!=0{b=d
goto a
}
goto c
d:return 0
}
func Fn24167(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,g,h,e,i,f,j,k,b int32
c=25
if l1<0{b=c
}else{d= *_i32(a,uint32(l0)+52)
g= *_i32(a,uint32(d)+16)
if g<=l1{b=c
}else{if l2<0{b=c
}else{h= *_i32(a,uint32(d)+20)
e= *_i32(a,uint32(h+l1<<2))
i= *_i32(a,uint32(e)+16)
if i<=l2{b=c
}else{f=e+l2*24
j= *_i32(a,uint32(f)+24)
*_i32(a,uint32(l3))=j
k= *_i32(a,uint32(f)+32)
*_i32(a,uint32(l4))=k
b=0
}
}
}
}
return b
}
func Fn24330(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,b,h,e,f,i,j,k,l,n,c int32
d=0
g=m.G0
b=g-16
m.G0=b
if 1<uint32(l1){c=d
goto a
}
h= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(h+l1<<2)+192)
f=0
*_i32(a,uint32(b)+12)=f
if e==f{c=d
goto a
}
i= *_i32(a,uint32(e))
j= *_i32(a,uint32(i)+52)
k=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,e,l0,7,b+12,0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k!=0{c=d
goto a
}
n= *_i32(a,uint32(b)+12)
c=base.B2i32(n!=0)
a:m.G0=b+16
return c
b:return 0
}
func Fn24335(m*base.Module,l0 int32)int32{a:=m.M
var c,i,b,f,d,g,j,k,l,n,o,h,e int32
c=0
i=m.G0
b=i-16
m.G0=b
f= *_i32(a,uint32(l0)+16)
if f==c{e=c
goto a
}
d= *_i32(a,uint32(f)+192)
if d==0{e=c
goto a
}
g=0
*_i32(a,uint32(b)+12)=g
j= *_i32(a,uint32(d))
k= *_i32(a,uint32(j)+52)
l=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,l0,10,g,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(b)+12)
if l!=0{goto c
}
h=o
d:e=h
a:m.G0=b+16
return e
b:return 0
c:h=0
goto d
}
func Fn24338(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,e,c,k,l,n,o,p,d,f,g,h,i int32
j=m.G0
b=j-16
m.G0=b
e= -1
*_i32(a,uint32(b)+12)=e
c= *_i32(a,uint32(l1)+192)
if c!=0{goto a
}
d=e
f=1
b:m.G0=b+16
g=1
if d<0{goto c
}
h=d
d:if f!=0{goto e
}
i=h
f:return i
a:k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+52)
n=m.T0[l].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,l0,1,b+12,0)
a=m.M
o=m.ExcPending
if o==0{p= *_i32(a,uint32(b)+12)
d=p
f=base.B2i32(n!=0)
goto b
}
return 0
c:h=g
goto d
e:i=g
goto f
}
func Fn24394(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
var e int64
switch l1-2{case 0:goto b
default:case 6:goto c
}
a:return 0
c:e= *_i64(a,uint32(l0))
if e!=3543824036607063144{goto a
}
return 8
b:b=int32(*_u16(a,uint32(l0)))
if b==12648{goto d
}
c=int32(*_u16(a,uint32(l0)))
if c==12904{goto e
}
d=int32(*_u16(a,uint32(l0)))
if d!=13160{goto a
}
return 32
d:return 8
e:return 16
}
func Fn24421(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,f,g,c,h,d,e,i int32
b= *_i32(a,uint32(l0)+40)
if b==0{goto a
}
f=int32(*_u8(a,uint32(b)+4))
if f&32==0{goto a
}
Fn24422(m,b+56,l0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return
a:c= *_i32(a,uint32(l0)+44)
if c!=0{goto c
}
d= *_i32(a,uint32(l0)+20)
if d!=0{goto d
}
e=0
e:Fn24422(m,e,l0,l1,l2)
a=m.M
i=m.ExcPending
if i==0{return
}
b:return
c:Fn24422(m,c+368,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
return
d:e=d+368
goto e
}
func Fn24517(m*base.Module,l0 int32){a:=m.M
var b,d,c,f,e,g,h,i,j,k,l,n int32
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:return
b:d= *_i32(a,uint32(b+4))
if d!=0{goto d
}
e:i= *_i32(a,uint32(b))
j= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[j].(func(*base.Module,int32))(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0))=0
goto c
d:c=d
f:f= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c)+12)
g= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if e!=0{c=e
goto f
}
goto e
a:return
}
func Fn24543(m*base.Module,l0 int32){a:=m.M
var b,d,c,f,e,g,h,i,j,k,l,n int32
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:return
b:d= *_i32(a,uint32(b))
if d!=0{goto d
}
e:i= *_i32(a,uint32(b)+16)
j= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[j].(func(*base.Module,int32))(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0))=0
goto c
d:c=d
f:f= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c)+12)
g= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if e!=0{c=e
goto f
}
goto e
a:return
}
func Fn24559(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,c,h,i int32
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l1)+16)
if e!=0{goto c
}
d:m.G0=b+16
return
c:f=Fn15010(m,l1+16408)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto b
}
c= *_i32(a,uint32(l1)+uint32(_consts[85]))
if c!=0{goto e
}
Fn24486(m,l0,9472877,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b: *_i32(a,uint32(l1)+16)=0
goto d
a:return
e: *_i32(a,uint32(b))=c
Fn24486(m,l0,8626078,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn24568(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,d,b,h,i,j,k,l,c,n int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l2&1!=0{goto d
}
d=0
e:if d==0{goto f
}
Fn24486(m,l0,8920145,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=61
b:n=m.G0
m.G0=n+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:d=l4
goto e
f:b= *_i32(a,uint32(l1)+4)
if b==0{goto g
}
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+16)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b,l2,l3,l4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=j
goto b
g:c=23
goto b
a:return 0
}
func Fn24767(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,i,l,n,d,j,o,p,q,r,s int32
var k,t,u,v,w int32
var x int64
_=o
if 11<uint32(l1){goto a
}
e=l0+1908
b=int32(*_u8(a,uint32(l0)+1908))
if 11<uint32(b){goto c
}
f=l0+1896
if l1!=b{goto d
}
i=e
e:l=int32(*_u8(a,uint32(l1+f)))
*_u8(a,uint32(i))=uint8(l)
c:n=Fn25100(m,l0)
a=m.M
if n==0{goto a
}
d= *_i32(a,uint32(l0)+20)
if d==0{goto a
}
j=int32(*_u8(a,uint32(e)))
if base.B2i32(uint32(j)<=11)&base.B2i32(j==b)==0{goto f
}
g:q=Fn25100(m,l0)
a=m.M
if q!=0{goto a
}
r=int32(*_u8(a,uint32(l0)+1908))
x= *_i64(a,uint32(l0+r<<3)+1800)
Fn25103(m,d+208,l0,x)
a=m.M
a:if l0==0{goto b
}
s=int32(*_u8(a,uint32(l0)+1075))
if s&64==0{goto b
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto h
}
v= *(*int32)(unsafe.Add(a,_consts[86]))
if v<=0{goto b
}
i:Fn24492(m,l0,l1,9053242,0)
a=m.M
w=m.ExcPending
if w!=0{goto j
}
b:return
d:g=b
k:h=g+f
c=int32(*_u8(a,uint32(h)))
if 12<=uint32(c){goto c
}
if l1!=c{g=c
goto k
}
i=h
goto e
f:o=Fn25104(m,d+208,l0)
a=m.M
p=int32(*_u8(a,uint32(l0)+1908))
if 11<uint32(p){goto a
}
goto g
h:t= *_i32(a,uint32(k)+4)
if t<=0{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[86]))
if 0<u{goto i
}
goto b
j:return
}
func Fn24797(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0))
if b==l1{goto a
}
if b==0{goto b
}
*_i32(a,uint32(l0))=0
c= *_i32(a,uint32(b)+12)
if c!=0{goto c
}
d:e= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[e].(func(*base.Module,int32))(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
b: *_i32(a,uint32(l0))=l1
if l1==0{goto a
}
g= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=g+1
a:return
c:d=c-1
*_i32(a,uint32(b)+12)=d
if d!=0{goto b
}
goto d
e:return
}
func Fn24826(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,i,b,j,k,l,n int32
_=j
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l2)+4)
g= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=0
*_u8(a,uint32(l2)+12)=uint8(i)
*_i64(a,uint32(l2))=0
b= *_i32(a,uint32(l2)+8)
if b!= -1{goto c
}
d:k= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[k].(func(*base.Module,int32))(m,l2)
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
c:j=Fn14042(m,b)
a=m.M
*_i32(a,uint32(l2)+8)= -1
goto d
}
func Fn25006(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,d,e,b,c,i,j,k,l int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
d= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(d)+16)
if e!=0{goto c
}
d:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b=e
e:c= *_i32(a,uint32(b))
Fn25153(m,b+4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(d)+16)=c
if c!=0{b=c
goto e
}
goto d
a:return
}
func Fn25013(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,d,e,b,c,i,j,k,l int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
d= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(d)+16)
if e!=0{goto c
}
d:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b=e
e:c= *_i32(a,uint32(b))
Fn24276(m,b+4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(d)+16)=c
if c!=0{b=c
goto e
}
goto d
a:return
}
func Fn25109(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,c,e,j,k,l,f,g,h,i,n int32
if l0==0{goto a
}
if l1==0{goto a
}
d=int32(*_u8(a,uint32(l0)))
if d!=0{goto b
}
i=l1
c:n=int32(*_u8(a,uint32(i)))
return base.B2i32(n==0)
a:return base.B2i32(l0|l1==0)
b:b=l0+1
c=l1
e=d
d:j=int32(*_u8(a,uint32(e)+uint32(_consts[87])))
k=int32(*_u8(a,uint32(c)))
l=int32(*_u8(a,uint32(k)+uint32(_consts[87])))
if j!=l{goto e
}
f=1
g=c+f
h=int32(*_u8(a,uint32(b)))
if h!=0{b=b+f
c=g
e=h
goto d
}
i=g
goto c
e:return 0
}
func Fn25127(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l2)+256)
f= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l2)+256)=0
h= *_i32(a,uint32(l2)+260)
i= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[i].(func(*base.Module,int32))(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l2)+260)=0
k= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[k].(func(*base.Module,int32))(m,l2)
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
func Fn25130(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,b,f,g,h,c,d,j,k,l,e int32
i= *_i32(a,uint32(l0)+260)
b=Fn37997(m,l3)
a=m.M
f=71
g= *_i32(a,uint32(l0)+324)
if uint32(g)<=uint32(l2){e=f
}else{h=b+1
c=g-l2
if uint32(c)<uint32(h){e=f
}else{d=l2+i
if uint32(b)<uint32(c){if b!=0{base.MemoryCopy(m,d,l3,b)
}else{}
j=0
*_u8(a,uint32(d+b))=uint8(j)
}else{if c!=0{k=0
*_u8(a,uint32(d))=uint8(k)
}else{}
}
l= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=l+h
e=0
}
}
return e
}
func Fn25584(m*base.Module)int64{a:=m.M
var q,e,b,r,d,s,f,g,h,t,c,u int32
var i,j,k,v,l,w,n,o,x,y,p,z int64
_=u
q=m.G0
e=16
b=q-e
m.G0=b
r=m.G0
d=r-e
m.G0=d
s= *(*int32)(unsafe.Add(a,_consts[88]))
f=Fn37745(m,s,1,d+8)
a=m.M
if f!=0{*(*int32)(unsafe.Add(a,_consts[63]))=f
h= -1
}else{g=0
*_i32(a,uint32(b)+12)=g
i= *_i64(a,uint32(d)+8)
j=1000000000
k=base.I64_div_u_s(i,j)
*_i64(a,uint32(b))=k
v=i-k*j
*_u32(a,uint32(b)+8)=uint32(v)
h=g
}
m.G0=d+16
if h== -1{t=m.G0
c=t-16
m.G0=c
*_i64(a,uint32(c)+8)=0
l=1000000000
u=Fn37745(m,0,l,c+8)
a=m.M
w= *_i64(a,uint32(c)+8)
n=base.I64_div_u_s(w,l)
m.G0=c+16
if n!= -1{o=n*1000000000
}else{o=0
}
p=o
}else{x=int64(*_i32(a,uint32(b)+8))
y= *_i64(a,uint32(b))
p=x+y*1000000000
}
m.G0=b+16
z=base.I64_div_u_s(p,int64(1000000000))
return z
}
func Fn25614(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,e,c,f,g,h,d,i,j,k,l int32
_=g
b=Fn18029(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0))=b
c=m.T0[l1].(func(*base.Module)int32)(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if c!=0{goto c
}
d:d=Fn18031(m,b,c,l3,l2,l4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if l1==16571{goto b
}
if l1==16572{goto b
}
return base.B2i32(d==0)
a:return 0
c:g=Fn18027(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto d
b:j= *_i32(a,uint32(l0))
k=Fn18045(m,j,18,-1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return base.B2i32(d==0)|base.B2i32(k==0)
}
func Fn25646(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,b,i,c,j,k,l,n,d,e,o,f,g int32
if l2==83{goto b
}
g= -1
c:return g
b:h= *_i32(a,uint32(l5))
b=Fn17984(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{f= -1
goto d
}
c=0
j=Fn18451(m,b,c,c,h)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==1{goto e
}
e= -1
f:Fn17985(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=e
d:g=f
goto c
a:return 0
e:l=Fn18457(m,b,l1+19,64,l3,l4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=1{goto g
}
d=0
h:e=d
goto f
g:d= -1
goto h
}
func Fn25693(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var b,c,d,e,f,g,h,i,j,a int32
b=0
if l0<=383{goto c
}
if l0!=384{goto d
}
g=Fn25624(m,l1,l2,l3)
h=m.ExcPending
if h!=0{goto a
}
return g
b:return a
e:i=Fn25624(m,l1,l2,l3)
j=m.ExcPending
if j!=0{goto a
}
a=i
goto b
c:if l0==1{goto e
}
if l0!=256{a=b
goto b
}
c=Fn25624(m,l1,l2,l3)
d=m.ExcPending
if d==0{return c
}
a:return 0
d:if l0!=512{a=b
goto b
}
e=Fn25624(m,l1,l2,l3)
f=m.ExcPending
if f!=0{goto a
}
return e
}
func Fn25748(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,g,b,c,h,i,d,j,k,l,n,o int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l3))
c= *_i32(a,uint32(b)+60)
if c!=0{goto d
}
e:d= *_i32(a,uint32(b)+128)
if d!=0{goto f
}
a:l= *_i32(a,uint32(l0)+12)
m.T0[l].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o=m.G0
m.G0=o+32
return
c:base.Wasm_trap_unreachable()
for{}
d:h= *_i32(a,uint32(l0)+12)
m.T0[h].(func(*base.Module,int32,int32))(m,c,l0)
a=m.M
i=m.ExcPending
if i==0{goto e
}
b:return
f:j= *_i32(a,uint32(l0)+12)
m.T0[j].(func(*base.Module,int32,int32))(m,d,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
goto a
}
func Fn25816(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,H,I,b,J,c,i,K,L,N,u,f,o,v,j,O int32
var P,w,Q,R,g,p,x,k,S,T,y,U,V,h,z,l int32
var W,X,A,Y,B,Z,e,q,aa,ab,d,r,C,s,D,E int32
var t,n,ac,F,ad,ae,af int32
G=m.G0
H=m.G4
if G-H<65536{goto f
}
I=m.G0
b=I-224
m.G0=b
J=int32(*_u8(a,uint32(l0)+222))
if J&16!=0{goto g
}
Fn25812(m,l0,l1)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
f:base.Wasm_trap_unreachable()
for{}
g:c= *_i32(a,uint32(l0)+388)
i=int32(uint32(c)>>24)
if base.B2i32(4294967238<=uint32(i-123))&base.B2i32(5<uint32(i-91))==0{goto h
}
u=i
f=1
i: *_u8(a,uint32(b))=uint8(u)
o=int32(uint32(c)>>16)
v=o&255
if uint32(v-123)<4294967238{goto c
}
if uint32(v-91)<6{goto c
}
*_u8(a,uint32(b+f))=uint8(o)
g=f+1
j:p=int32(uint32(c)>>8)
x=p&255
if uint32(x-123)<4294967238{goto d
}
if uint32(x-91)<6{goto d
}
*_u8(a,uint32(b+g))=uint8(p)
h=g+1
k:z=c&255
if uint32(z-123)<4294967238{goto e
}
if uint32(z-91)<6{goto e
}
*_u8(a,uint32(b+h))=uint8(c)
e=h+1
l:q=e+b
if l1==0{goto m
}
ab=8250
*_u16(a,uint32(q))=uint16(ab)
d= -195
n:r=d+l1
C=int32(*_u8(a,uint32(r+195)))
if C==0{goto o
}
s=d+q
*_u8(a,uint32(s+197))=uint8(C)
D=int32(*_u8(a,uint32(r+196)))
if D==0{goto p
}
*_u8(a,uint32(s+198))=uint8(D)
E=int32(*_u8(a,uint32(r+197)))
if E==0{goto q
}
*_u8(a,uint32(s+199))=uint8(E)
t=d+3
if t!=0{d=t
goto n
}
n=t+e+197
a:ac=0
*_u8(a,uint32(n+b))=uint8(ac)
r:F= *_i32(a,uint32(l0)+180)
if F!=0{goto s
}
Fn25809(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
t:m.G0=b+224
return
h:K=93
*_u8(a,uint32(b+3))=uint8(K)
L=int32(*_u8(a,uint32(i&15)+uint32(_consts[89])))
*_u8(a,uint32(b+2))=uint8(L)
N=int32(*_u8(a,uint32(int32(uint32(c)>>28))+uint32(_consts[89])))
*_u8(a,uint32(b+1))=uint8(N)
u=91
f=4
goto i
c:j=b+f
O=91
*_u8(a,uint32(j))=uint8(O)
P=93
*_u8(a,uint32(j+3))=uint8(P)
w=15
Q=int32(*_u8(a,uint32(o&w)+uint32(_consts[89])))
*_u8(a,uint32(j+2))=uint8(Q)
R=int32(*_u8(a,uint32(int32(uint32(c)>>20)&w)+uint32(_consts[89])))
*_u8(a,uint32(j+1))=uint8(R)
g=f+4
goto j
d:k=b+g
S=91
*_u8(a,uint32(k))=uint8(S)
T=93
*_u8(a,uint32(k+3))=uint8(T)
y=15
U=int32(*_u8(a,uint32(p&y)+uint32(_consts[89])))
*_u8(a,uint32(k+2))=uint8(U)
V=int32(*_u8(a,uint32(int32(uint32(c)>>12)&y)+uint32(_consts[89])))
*_u8(a,uint32(k+1))=uint8(V)
h=g+4
goto k
e:l=b+h
W=91
*_u8(a,uint32(l))=uint8(W)
X=93
*_u8(a,uint32(l+3))=uint8(X)
A=15
Y=int32(*_u8(a,uint32(c&A)+uint32(_consts[89])))
*_u8(a,uint32(l+2))=uint8(Y)
B=4
Z=int32(*_u8(a,uint32(int32(uint32(c)>>(uint(B)%32))&A)+uint32(_consts[89])))
*_u8(a,uint32(l+1))=uint8(Z)
e=h+B
goto l
m:aa=0
*_u8(a,uint32(q))=uint8(aa)
goto r
o:n=d+e+197
goto a
q:n=d+e+199
goto a
p:n=d+e+198
goto a
s:m.T0[F].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
ad=m.ExcPending
if ad==0{goto t
}
b:return
}
func Fn25826(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,c,h,i,j,b,k,d,l int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
if l0==0{goto c
}
c= *_i32(a,uint32(l0)+756)
if c!=0{goto d
}
j=Fn38022(m,l1)
a=m.M
b=j
e:if b!=0{d=b
goto a
}
Fn25806(m,l0,8402354)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
base.Wasm_trap_unreachable()
for{}
b:base.Wasm_trap_unreachable()
for{}
g:l=m.G0
m.G0=l+32
return d
a:goto g
c:d=0
goto a
d:h=m.T0[c].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i==0{b=h
goto e
}
f:return 0
}
func Fn25829(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,d,h,i,j,b,k,c,l int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
if l0==0{c=0
goto a
}
d= *_i32(a,uint32(l0)+756)
if d!=0{goto c
}
j=Fn38022(m,l1)
a=m.M
b=j
d:if b!=0{c=b
goto a
}
Fn25808(m,l0,8402354)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
c=0
a:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
c:h=m.T0[d].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i==0{b=h
goto d
}
e:return 0
}
func Fn26011(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,h,i,j,k,l,n,o,c int32
d=0
e=m.G0
b=e-16
m.G0=b
f=Fn26010(m,l0,l1,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{c=d
goto b
}
h= *_i32(a,uint32(l1)+4)
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+4)
k= *_i32(a,uint32(l0)+4)
if uint32(h)<=uint32(j-k){c=1
goto b
}
l= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b))=n
Fn25952(m,l,9146889,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=0
b:m.G0=b+16
return c
a:return 0
}
func Fn26061(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,c,d,h,e,f,k,l,i,b,n,o,p,q,j int32
g=l2>>1
if 0<g{c=l0
d=l1
h=g
for{e=1
f=c+e
k=int32(*_u8(a,uint32(f)))
l=int32(*_u8(a,uint32(c)))
i=3
b=2
n=int32(uint32(k+l*i+b)>>(uint(b)%32))
*_u8(a,uint32(d))=uint8(n)
o=int32(*_u8(a,uint32(c)))
p=int32(*_u8(a,uint32(f)))
q=int32(uint32(o+p*i+b)>>(uint(b)%32))
*_u8(a,uint32(d+e))=uint8(q)
j=h-e
if j!=0{c=f
d=d+b
h=j
continue
}
break
break
}
}else{}
return
}
func Fn26063(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var f,c,d,g,a,e,j,k,h,l,n,o,p,i int32
f=l2>>1
if 0<f{c=l0
d=l1
g=f
for{a=2
e=c+a
j=int32(*(*uint16)(unsafe.Add(b,uint32(e))))
k=int32(*(*uint16)(unsafe.Add(b,uint32(c))))
h=3
l=int32(uint32(j+k*h+a)>>(uint(a)%32))
*(*uint16)(unsafe.Add(b,uint32(d)))=uint16(l)
n=int32(*(*uint16)(unsafe.Add(b,uint32(c))))
o=int32(*(*uint16)(unsafe.Add(b,uint32(e))))
p=int32(uint32(n+o*h+a)>>(uint(a)%32))
*(*uint16)(unsafe.Add(b,uint32(d+a)))=uint16(p)
i=g-1
if i!=0{c=e
d=d+4
g=i
continue
}
break
break
}
}else{}
return
}
func Fn26078(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,e,g,c,d,h,b,f,n,o,i,p,q,r,s,j int32
var k,t,u int32
l=int32(*_u16(a,uint32(l0)))
*_u16(a,uint32(l1))=uint16(l)
e=l2-1
if 3<=l2{g=e& -2>>1
if 0<g{c=l0
d=l1+2
h=g
for{b=2
f=c+b
n=int32(*_u16(a,uint32(f)))
o=int32(*_u16(a,uint32(c)))
i=3
p=int32(uint32(n+o*i+b)>>(uint(b)%32))
*_u16(a,uint32(d))=uint16(p)
q=int32(*_u16(a,uint32(c)))
r=int32(*_u16(a,uint32(f)))
s=int32(uint32(q+r*i+b)>>(uint(b)%32))
*_u16(a,uint32(d+b))=uint16(s)
j=h-1
if j!=0{c=f
d=d+4
h=j
continue
}
break
break
}
}else{}
}else{}
k=1
t=base.I32_div_s(e,int32(2))
u=int32(*_u16(a,uint32(l0+t<<(uint(k)%32))))
*_u16(a,uint32(l1+e<<(uint(k)%32)))=uint16(u)
return
}
func Fn26108(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a,c int32
if l1==0{goto a
}
if l2==0{goto a
}
a=Fn38022(m,16)
b=m.M
if a==0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=l0
c=Fn38022(m,l2)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+4))=c
if c==0{goto b
}
if l2!=0{goto c
}
d: *(*int32)(unsafe.Add(b,uint32(a)+12))=l3
*(*int32)(unsafe.Add(b,uint32(a)+8))=l2
return a
a:return 0
b:Fn38023(m,a)
b=m.M
goto a
c:base.MemoryCopy(m,c,l1,l2)
goto d
}
func Fn26123(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var g,S,b,A,B,C,D,h,i,j,c,k,l,E,n,d int32
var o,T,U,F,G,p,H,I,q,J,K,L,r,s,t,e int32
var u,v,w,N,O,x,f,y,V,W,P,Q,z,R int32
g=0
S=m.G0
b=S-8640
m.G0=b
A=((l10-1)*l8+l7)>>4+8
if g<A{B=A
}else{B=g
}
C=0
if C<l9{D=l9
}else{D=C
}
h=l0+l1*-3
i=b
j=g
for{if j!=B{c=0
k=l5
l=l5
for{if c==D{break
}
E=4
n=l4+k&15<<(uint(E)%32)
d= -3
o=0
for{if base.B2i32(d==5)==0{T=int32(*_i16(a,uint32(n)))
U=int32(*_u8(a,uint32(d+(h+l>>(uint(E)%32)))))
n=n+2
d=d+1
o=T*U+o
continue
}
break
break
}
F=(o- -64)>>7
G=0
if G<F{p=F
}else{p=G
}
if 255<=p{H=255
}else{H=p
}
*_u8(a,uint32(i+c))=uint8(H)
c=c+1
k=l6+k
l=l6+l
continue
break
}
h=h+l1
i=i+64
j=j+1
continue
}
break
break
}
I=64
q=0
if q<l9{J=l9
}else{J=q
}
K=0
if K<l10{L=l10
}else{L=K
}
r=l2
s=b+0
t=q
for{if t!=J{e=0
u=l7
v=l7
for{if e==L{break
}
N=4
O=0
x=O
f=O
y=s+v>>(uint(N)%32)*I
for{if base.B2i32(f==16)==0{V=int32(*_i16(a,uint32(f+(l4+u&15<<(uint(N)%32)))))
W=int32(*_u8(a,uint32(y)))
x=V*W+x
f=f+2
y=I+y
continue
}
break
break
}
P=(x- -64)>>7
Q=0
if Q<P{z=P
}else{z=Q
}
if 255<=z{R=255
}else{R=z
}
*_u8(a,uint32(r+l3*e))=uint8(R)
e=e+1
u=l8+u
v=l8+v
continue
break
}
w=1
r=r+w
s=s+w
t=t+w
continue
}
break
break
}
m.G0=b+8640
return
}
func Fn26293(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){e:=m.M
var b,c,d,a,f,h,i,g,j int32
b=l0
c=l2
d=0
for{if l4!=d{a=0
for{if uint32(l3)<=uint32(a){break
}
f=b+a
h=int32(*(*uint8)(unsafe.Add(e,uint32(f+1))))
i=int32(*(*uint8)(unsafe.Add(e,uint32(f))))
g=2
j=(h+i)<<(uint(g)%32)
*(*uint16)(unsafe.Add(e,uint32(c+a)))=uint16(j)
a=a+g
continue
break
}
b=b+l1
c=c- -64
d=d+1
continue
}
break
break
}
return
}
func Fn26308(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){f:=m.M
var b,c,d,a,e,g,h int32
b=l0
c=l2
d=0
for{if l4!=d{a=0
e=c
for{if l3==a{break
}
g=int32(*(*uint8)(unsafe.Add(f,uint32(b+a))))
h=g<<3
*(*uint16)(unsafe.Add(f,uint32(e)))=uint16(h)
a=a+1
e=e+2
continue
break
}
b=b+l1
c=c- -64
d=d+1
continue
}
break
break
}
return
}
func Fn26445(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){e:=m.M
var d,c,a,f,b int32
d=1
c=l0
a=0
for{if base.B2i32(l3==a)==0{f=int32(*(*uint16)(unsafe.Add(e,uint32(l4+a<<1))))
b=0
for{if base.B2i32(b==l2<<(uint(d)%32))==0{*(*uint16)(unsafe.Add(e,uint32(c+b)))=uint16(f)
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(d)%32)
a=a+1
continue
}
break
break
}
return
}
func Fn26600(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,c,d,e,f,g,h,i,b,j,k,l,n,o int32
a=l0+l1-l2
c=a-l1
d=31
e=c>>(uint(d)%32)
f=c^e-e
g=a-l2
h=g>>(uint(d)%32)
i=g^h-h
if uint32(i)<uint32(f){b=l2
}else{b=l1
}
j=a-l0
k=j>>31
l=j^k-k
if uint32(i)<uint32(l){n=b
}else{n=l0
}
if uint32(f)<uint32(l){o=b
}else{o=n
}
return o
}
func Fn26656(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,d int32
var b int64
a=l0
d=64
for{if d!=0{b= -9187201950435737472
*(*int64)(unsafe.Add(c,uint32(a)+24))=b
*(*int64)(unsafe.Add(c,uint32(a)+16))=b
*(*int64)(unsafe.Add(c,uint32(a)+8))=b
*(*int64)(unsafe.Add(c,uint32(a)))=b
a=a+l1
d=d-1
continue
}
break
break
}
return
}
func Fn26679(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){i:=m.M
var a,b,c,f,g,h,d,e int32
a=l4
b=l3
c=0
for{if b!=0{f=1
g=int32(*(*uint8)(unsafe.Add(i,uint32(a))))
a=a+f
b=b-f
c=c+g
continue
}
break
break
}
h=base.I32_div_u_s(c+int32(uint32(l3)>>1),l3)
d=l0
e=l3
for{if e!=0{if l2!=0{base.MemoryFill(m,d,h,l2)
}else{}
d=d+l1
e=e-1
continue
}
break
break
}
return
}
func Fn26810(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var b,a,c,d,e,f,g,h,i,j int32
b=l2-l3
a=31
c=b>>(uint(a)%32)
d=l5-l4
e=d>>(uint(a)%32)
f=l3-l4
g=f>>(uint(a)%32)
h=1
i=l2-l5
j=i>>(uint(a)%32)
return 0-base.B2i32(uint32(b^c-c)<=uint32(l0))&base.B2i32(uint32(d^e-e)<=uint32(l0))&base.B2i32(uint32((f^g-g)<<(uint(h)%32)+int32(uint32(i^j-j)>>(uint(h)%32)))<=uint32(l1))
}
func Fn26837(m*base.Module,l0 int32,l1 int32)int32{var d,a,e,f,b,g,h,c,i int32
switch l1-10{case 0:d= -512
if l0<=d{a=d
}else{a=l0
}
if 511<=a{e=511
}else{e=a
}
return e
default:h= -128
if l0<=h{c=h
}else{c=l0
}
if 127<=c{i=127
}else{i=c
}
return i
case 2:f= -2048
if l0<=f{b=f
}else{b=l0
}
if 2047<=b{g=2047
}else{g=b
}
return g
}
}
func Fn26860(m*base.Module,l0 int32){a:=m.M
var g,c,l,t,n,b,d,h,i,o,j,k,e,f int32
var p,q,r,s int64
g=0
c= *_i32(a,uint32(l0)+uint32(_consts[90]))
l=4
t=base.B2i32(g<c)
n=9-c
b=l0+9968
d=g
h=l
for{if base.B2i32(d==64)==0{i=int32(uint32(d)>>(uint(t+base.B2i32(l<c))%32))
if i<n{o=i
}else{o=n
}
if g<c{j=o
}else{j=i
}
if j<=1{k=1
}else{k=j
}
p=72340172838076673
q=base.I64_extend_i32_u(k)*p
*_i64(a,uint32(b+24))=q
*_i64(a,uint32(b+16))=q
r=base.I64_extend_i32_u(k+h)*p
*_i64(a,uint32(b))=r
*_i64(a,uint32(b)+8)=r
b=b+48
d=d+1
h=h+2
continue
}
break
break
}
e=0
f=l0+10000
for{if base.B2i32(e==64)==0{s=base.I64_extend_i32_u(int32(uint32(e)>>4))*72340172838076673
*_i64(a,uint32(f)+8)=s
*_i64(a,uint32(f))=s
e=e+1
f=f+48
continue
}
break
break
}
return
}
func Fn26926(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,j,d,k,l,n,o,p,e,f,q,g,b,r int32
c=0
h=m.G0
i=m.G4
if h-i<65536{base.Wasm_trap_unreachable()
for{}
}else{j=m.G0
m.G0=j-32
d= *_i32(a,uint32(l0))
k= *_i32(a,uint32(d))
l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(d)+4)
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,k,l1,l)
a=m.M
p=m.ExcPending
if p!=0{return 0
}
if o<0{b=c
}else{e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(e))
if f==0{b=c
}else{q= *_i32(a,uint32(e)+4)
if uint32(l1)<=uint32(q){g=f
}else{g=0
}
b=g
}
}
r=m.G0
m.G0=r+32
return b
}
}
func Fn26946(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,i,g,j,k,c,h,l,b int32
d= *_i32(a,uint32(l1))
if d==0{goto c
}
e=1
f= *_i32(a,uint32(l0)+uint32(_consts[91]))
if f==0{b=e
goto a
}
i= *_i32(a,uint32(f)+16)
g= *_i32(a,uint32(i))
j= *_i32(a,uint32(g)+uint32(_consts[92]))
if j!=0{goto d
}
b:c=0
h= *_i32(a,uint32(l0)+372)
if h==c{b=c
goto a
}
l= *_i32(a,uint32(h)+1364)
*_i32(a,uint32(d))=l
b=c
a:return b
c:return 8
d:k= *_i32(a,uint32(g)+uint32(_consts[93]))
if k==0{b=e
goto a
}
goto b
goto b
}
func Fn26955(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,e,b,k,l,w,n,o,x,p,h,c,q,r,y,i int32
var j,f,s,z,A,B,C,D,E,F,G,H,I,J,K,t int32
var L,N,O,d,P,Q,R,S,T,u,U,V,g int32
var W,X int64
v=m.G0
e=v-160
m.G0=e
b= *_i32(a,uint32(l1))
if b==0{g=8
}else{k=1
l= *_i32(a,uint32(l0)+uint32(_consts[91]))
if l==0{g=k
}else{w= *_i32(a,uint32(l)+16)
n= *_i32(a,uint32(w))
o= *_i32(a,uint32(n)+uint32(_consts[93]))
if o==0{p= -1
}else{x= *_i32(a,uint32(n+o<<2)+uint32(_consts[94]))
base.MemoryCopy(m,e+12,x+1228,int32(148))
p=0
}
if p!=0{g=k
}else{h=0
c=e+12
q= *_i32(a,uint32(c)+96)
if q==h{r= *_i32(a,uint32(c)+92)
if r==0{*_i32(a,uint32(b))=262
i=0
j=2310
f=24
}else{*_i32(a,uint32(b))=261
i=r
j=2309
f=16
}
}else{*_i32(a,uint32(b))=258
y= *_i32(a,uint32(c)+92)
i=y
j=2306
f=12
}
s=8
*_i32(a,uint32(b)+36)=s
z= *_i32(a,uint32(c)+104)
*_i32(a,uint32(b)+4)=z
W= *_i64(a,uint32(c)+108)
*_i64(a,uint32(b)+8)=W
A=int32(*_u8(a,uint32(c)+116))
*_i32(a,uint32(b)+16)=A
X= *_i64(a,uint32(c)+120)
*_i64(a,uint32(b)+20)=X
B= *_i32(a,uint32(c))
*_i32(a,uint32(b)+28)=B
C= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+32)=C
D= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+40)=D
E= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+44)=E
F= *_i32(a,uint32(c)+128)
*_i32(a,uint32(b)+48)=F
*_i32(a,uint32(b)+60)=q
*_i32(a,uint32(b)+56)=i
G= *_i32(a,uint32(c)+132)
*_i32(a,uint32(b)+52)=G
H= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+64)=H
I= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+68)=I
J= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+72)=J
K= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+76)=K
t= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+84)=t
*_i32(a,uint32(b)+80)=t
L=int32(*_u8(a,uint32(c)+140))
if L&s!=0{*_i32(a,uint32(b))=j
N= *_i32(a,uint32(c)+100)
*_i32(a,uint32(b)+36)=N
O= *_i32(a,uint32(c)+40)
d=1
*_i32(a,uint32(b)+64)=O<<(uint(d)%32)
P= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+68)=P<<(uint(d)%32)
Q= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+72)=Q<<(uint(d)%32)
R= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+76)=R<<(uint(d)%32)
S= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+80)=S<<(uint(d)%32)
T= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+84)=T<<(uint(d)%32)
u=f<<(uint(d)%32)
}else{u=f
}
*_i32(a,uint32(b)+104)=h
*_i32(a,uint32(b)+92)=u
*_i64(a,uint32(b)+112)=0
*_i32(a,uint32(b)+120)=0
U= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+108)=U
V= *_i32(a,uint32(c)+88)
*_i32(a,uint32(b)+88)=V
g=h
}
}
}
m.G0=e+160
return g
}
func Fn26957(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,l,n,u,v,o,i,b,c,p,q,w,j,k,e int32
var r,x,y,z,A,B,C,D,E,F,G,H,I,s,J,K int32
var L,d,N,O,P,Q,R,t,S,T,f int32
var U,V int64
g= *_i32(a,uint32(l1))
if g==0{return 8
}
h=1
l= *_i32(a,uint32(l0)+uint32(_consts[91]))
if l==0{f=h
}else{n= *_i32(a,uint32(g))
if 7<uint32(n){f=h
}else{u= *_i32(a,uint32(l)+16)
v= *_i32(a,uint32(u))
o= *_i32(a,uint32(v+n<<2)+uint32(_consts[95]))
if o==0{f=h
}else{i=0
b=g+8
c=o+1228
p= *_i32(a,uint32(c)+96)
if p==i{q= *_i32(a,uint32(c)+92)
if q==0{*_i32(a,uint32(b))=262
j=0
k=2310
e=24
}else{*_i32(a,uint32(b))=261
j=q
k=2309
e=16
}
}else{*_i32(a,uint32(b))=258
w= *_i32(a,uint32(c)+92)
j=w
k=2306
e=12
}
r=8
*_i32(a,uint32(b)+36)=r
x= *_i32(a,uint32(c)+104)
*_i32(a,uint32(b)+4)=x
U= *_i64(a,uint32(c)+108)
*_i64(a,uint32(b)+8)=U
y=int32(*_u8(a,uint32(c)+116))
*_i32(a,uint32(b)+16)=y
V= *_i64(a,uint32(c)+120)
*_i64(a,uint32(b)+20)=V
z= *_i32(a,uint32(c))
*_i32(a,uint32(b)+28)=z
A= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+32)=A
B= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+40)=B
C= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+44)=C
D= *_i32(a,uint32(c)+128)
*_i32(a,uint32(b)+48)=D
*_i32(a,uint32(b)+60)=p
*_i32(a,uint32(b)+56)=j
E= *_i32(a,uint32(c)+132)
*_i32(a,uint32(b)+52)=E
F= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+64)=F
G= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+68)=G
H= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+72)=H
I= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+76)=I
s= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+84)=s
*_i32(a,uint32(b)+80)=s
J=int32(*_u8(a,uint32(c)+140))
if J&r!=0{*_i32(a,uint32(b))=k
K= *_i32(a,uint32(c)+100)
*_i32(a,uint32(b)+36)=K
L= *_i32(a,uint32(c)+40)
d=1
*_i32(a,uint32(b)+64)=L<<(uint(d)%32)
N= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+68)=N<<(uint(d)%32)
O= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+72)=O<<(uint(d)%32)
P= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+76)=P<<(uint(d)%32)
Q= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+80)=Q<<(uint(d)%32)
R= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+84)=R<<(uint(d)%32)
t=e<<(uint(d)%32)
}else{t=e
}
*_i32(a,uint32(b)+104)=i
*_i32(a,uint32(b)+92)=t
*_i64(a,uint32(b)+112)=0
*_i32(a,uint32(b)+120)=0
S= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+108)=S
T= *_i32(a,uint32(c)+88)
*_i32(a,uint32(b)+88)=T
f=i
}
}
}
return f
}
func Fn27028(m*base.Module,l0 int32,l1 int32,l2 int32)int32{h:=m.M
var a,c,d,b,e,g,f int32
switch l2-8{case 0:a=25073424
goto a
default:f=65535
case 2:goto b
case 4:goto c
}
d:return base.I32_extend16_s(f)
a:c=l0+l1
d=0
if d<c{goto e
}
b=d
f:if 255<=b{goto g
}
e=b
h:g=int32(*(*uint16)(unsafe.Add(h,uint32(a+e<<1))))
f=g
goto d
c:a=25074448
goto a
b:a=25073936
goto a
e:b=c
goto f
g:e=255
goto h
}
func Fn27029(m*base.Module,l0 int32,l1 int32,l2 int32)int32{h:=m.M
var a,c,d,b,e,g,f int32
switch l2-8{case 0:a=25074960
goto a
default:f=65535
case 2:goto b
case 4:goto c
}
d:return base.I32_extend16_s(f)
a:c=l0+l1
d=0
if d<c{goto e
}
b=d
f:if 255<=b{goto g
}
e=b
h:g=int32(*(*uint16)(unsafe.Add(h,uint32(a+e<<1))))
f=g
goto d
c:a=25075984
goto a
b:a=25075472
goto a
e:b=c
goto f
g:e=255
goto h
}
func Fn27101(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,f,d,g,e,h,i int32
b=l2
c=l2*28-12
a:if b<=0{goto b
}
f= *_i32(a,uint32(l0)+uint32(_consts[96]))
d=f+c
g= *_i32(a,uint32(d))
*_i32(a,uint32(g)+4)=l1
*_i32(a,uint32(d+8))=0
if b==1{goto c
}
e=27922980
d:h= *_i32(a,uint32(e))
m.T0[h].(func(*base.Module,int32))(m,d-16)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
b=b-1
c=c-28
goto a
b:return
c:e=27922984
goto d
e:return
}
func Fn27167(m*base.Module,l0 int32)int32{a:=m.M
var d,c,b,e,f,g,h,i int32
d= *_i32(a,uint32(l0)+4048)
c= *_i32(a,uint32(d))
b=int32(*_u8(a,uint32(c)))
e=int32(*_u16(a,uint32(c)+155))
f= *_i32(a,uint32(l0+e&7<<2)+uint32(_consts[97]))
if f!=0{g= *_i32(a,uint32(l0)+1360)
h= *_i32(a,uint32(l0)+1356)
i=int32(*_u8(a,uint32(g+(b<<2+24791040+h<<1))))
return base.B2i32(i==0)
}
return int32(base.Ui32(int32(3083263))>>(uint(b)%32))&base.B2i32(int32(1)<<(uint(b)%32)&2033663!=0)
}
func Fn27405(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,f,g,h,b,c,i,e int32
d= *_i32(a,uint32(l1))
if d==0{goto b
}
f= *_i32(a,uint32(l0)+2824)
g= *_i32(a,uint32(f)+228)
h= *_i32(a,uint32(g)+uint32(_consts[98]))
b=0
c=25352496
c:if b==64{goto d
}
i= *_i32(a,uint32(c))
if h<=i{e=b
goto a
}
b=b+1
c=c+4
goto c
b:return 8
e: *_i32(a,uint32(d))=e
return 0
a:goto e
d:e=63
goto a
}
func Fn27407(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,j,v,f,k,l,n,b,c,o,p,w,g,h,e,q int32
var x,y,z,A,B,C,D,E,F,G,H,I,r,J,K,L int32
var d,N,O,P,Q,R,s,t,S,T,i int32
var U,V int64
u= *_i32(a,uint32(l0)+2824)
j= *_i32(a,uint32(u)+228)
v=int32(*_u8(a,uint32(j)+uint32(_consts[99])))
if v!=0{return 4
}
f= *_i32(a,uint32(l1))
if f==0{return 8
}
k=1
l= *_i32(a,uint32(f))
if 7<uint32(l){i=k
}else{n= *_i32(a,uint32(j+l<<2)+uint32(_consts[100]))
if n==0{i=k
}else{b=f+8
c=n+1228
o= *_i32(a,uint32(c)+96)
if o==0{p= *_i32(a,uint32(c)+92)
if p==0{*_i32(a,uint32(b))=262
g=0
h=2310
e=24
}else{*_i32(a,uint32(b))=261
g=p
h=2309
e=16
}
}else{*_i32(a,uint32(b))=258
w= *_i32(a,uint32(c)+92)
g=w
h=2306
e=12
}
q=8
*_i32(a,uint32(b)+36)=q
x= *_i32(a,uint32(c)+104)
*_i32(a,uint32(b)+4)=x
U= *_i64(a,uint32(c)+108)
*_i64(a,uint32(b)+8)=U
y=int32(*_u8(a,uint32(c)+116))
*_i32(a,uint32(b)+16)=y
V= *_i64(a,uint32(c)+120)
*_i64(a,uint32(b)+20)=V
z= *_i32(a,uint32(c))
*_i32(a,uint32(b)+28)=z
A= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+32)=A
B= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+40)=B
C= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+44)=C
D= *_i32(a,uint32(c)+128)
*_i32(a,uint32(b)+48)=D
*_i32(a,uint32(b)+60)=o
*_i32(a,uint32(b)+56)=g
E= *_i32(a,uint32(c)+132)
*_i32(a,uint32(b)+52)=E
F= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+64)=F
G= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+68)=G
H= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+72)=H
I= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+76)=I
r= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+84)=r
*_i32(a,uint32(b)+80)=r
J=int32(*_u8(a,uint32(c)+140))
if J&q!=0{*_i32(a,uint32(b))=h
K= *_i32(a,uint32(c)+100)
*_i32(a,uint32(b)+36)=K
L= *_i32(a,uint32(c)+40)
d=1
*_i32(a,uint32(b)+64)=L<<(uint(d)%32)
N= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+68)=N<<(uint(d)%32)
O= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+72)=O<<(uint(d)%32)
P= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+76)=P<<(uint(d)%32)
Q= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+80)=Q<<(uint(d)%32)
R= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+84)=R<<(uint(d)%32)
s=e<<(uint(d)%32)
}else{s=e
}
t=0
*_i32(a,uint32(b)+104)=t
*_i32(a,uint32(b)+92)=s
*_i64(a,uint32(b)+112)=0
*_i32(a,uint32(b)+120)=t
S= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+108)=S
T= *_i32(a,uint32(c)+88)
*_i32(a,uint32(b)+88)=T
i=0
}
}
return i
}
func Fn27423(m*base.Module,l0 int32,l1 int32)int32{i:=m.M
var f,g,b,c,d,e,a,h int32
f=0
g=1
b=f
c=l0<<(uint(g)%32)
d=f
for{if base.B2i32(d==8)==0{e=b
a=0
for{if base.B2i32(a==16)==0{h=int32(*(*uint16)(unsafe.Add(i,uint32(a+c))))
e=e+h
a=a+2
continue
}
break
break
}
b=e
c=c+l1<<(uint(g)%32)
d=d+1
continue
}
break
break
}
return(b+32)>>6
}
func Fn27435(m*base.Module,l0 int32,l1 int32,l2 int32)int32{k:=m.M
var a,h,i,c,d,e,b,f,l,n,g,j int32
a=0
h=int32(4)<<(uint(l2)%32)
if a<h{i=h
}else{i=a
}
c=l0
d=l1
e=i
b=a
f=a
for{if e!=0{l=int32(*(*int16)(unsafe.Add(k,uint32(c))))
n=int32(*(*int16)(unsafe.Add(k,uint32(d))))
g=l-n
j=2
c=c+j
d=d+j
e=e-1
b=g+b
f=g*g+f
continue
}
break
break
}
return f-int32(uint32(b*b)>>(uint(l2+2)%32))
}
func Fn27446(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,i,j,k,b,l,c,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto c
}
g= *_i32(a,uint32(l0))
if g!=0{goto d
}
e:base.MemoryFill(m,l0,int32(0),int32(132))
a:o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
c:goto a
d:h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+52)
j=m.T0[i].(func(*base.Module,int32)int32)(m,h)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
if j==1{goto a
}
b= *_i32(a,uint32(l0)+120)
if b!=0{goto g
}
h:c= *_i32(a,uint32(l0)+128)
if c!=0{goto i
}
j:goto e
f:return
g:l= *_i32(a,uint32(b-4))
Fn38023(m,l)
a=m.M
goto h
i:n= *_i32(a,uint32(c-4))
Fn38023(m,n)
a=m.M
goto j
}
func Fn27481(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e int32
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=l1
c=0
*_i32(a,uint32(l0))=c
b=l0+16
*_i64(a,uint32(b)+24)=4294410240
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+8)=c
d=62025
e=Fn38022(m,d)
a=m.M
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=e
if e==c{*_i32(a,uint32(b)+28)= -1
*_i32(a,uint32(b)+4)=0
}else{}
return
}
func Fn27544(m*base.Module,l0 int32){a:=m.M
var b,c,e,j,f,g,k,h,i,l,d int32
b=0
for{if b==12{break
}
c=l0+b
e= *_i32(a,uint32(c))
if e!=0{j= *_i32(a,uint32(e-4))
Fn38023(m,j)
a=m.M
}else{}
f=c+12
g= *_i32(a,uint32(f))
if g!=0{k= *_i32(a,uint32(g-4))
Fn38023(m,k)
a=m.M
}else{}
h=c+24
i= *_i32(a,uint32(h))
if i!=0{l= *_i32(a,uint32(i-4))
Fn38023(m,l)
a=m.M
}else{}
d=0
*_i32(a,uint32(h))=d
*_i32(a,uint32(f))=d
*_i32(a,uint32(c))=d
b=b+4
continue
break
}
return
}
func Fn27547(m*base.Module,l0 int32){a:=m.M
var c,d,e int32
var b int64
c= *_i32(a,uint32(l0)+316)
if c!=0{d= *_i32(a,uint32(l0)+312)
base.MemoryFill(m,d,int32(0),c)
}else{}
e=0
*_u8(a,uint32(l0)+360)=uint8(e)
b=9223372036854775807
*_i64(a,uint32(l0)+352)=b
*_i64(a,uint32(l0)+344)=b
*_i64(a,uint32(l0)+336)=b
*_i64(a,uint32(l0)+328)=2147483647
return
}
func Fn27574(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=int32(*_u8(a,uint32(l0)+uint32(_consts[101])))
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+uint32(_consts[102]))
if uint32(c)<2{goto a
}
d=int32(*_u8(a,uint32(l0)+uint32(_consts[103])))
if d!=1{goto a
}
e=int32(*_u8(a,uint32(l0)+uint32(_consts[104])))
if e!=1{goto a
}
f=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
if f!=0{goto a
}
g=int32(*_u8(a,uint32(l0)+uint32(_consts[106])))
if g!=0{goto a
}
h=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+uint32(_consts[108]))
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+uint32(_consts[109]))
if j==0{return 1
}
a:return 0
}
func Fn27582(m*base.Module,l0 int32)int32{e:=m.M
var c,a,d,b int32
c=255
switch l0{case 0:a=l0
goto a
case 1,2,4,5,7,8:b=c
goto b
case 3:goto c
case 6:goto d
case 9:goto e
default:}
switch l0-12{case 0:goto f
default:b=c
case 3:goto g
}
b:return b
a:d=int32(*(*uint8)(unsafe.Add(e,uint32(a)+uint32(_consts[110]))))
b=d
goto b
g:a=5
goto a
f:a=4
goto a
e:a=3
goto a
d:a=2
goto a
c:a=1
goto a
}
func Fn27600(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,f,d,c,g,h,i,e,j,k int32
b=0
f=int32(*_u8(a,uint32(l1)+uint32(_consts[111])))
d=int32(*_u8(a,uint32(l1)+uint32(_consts[112])))
c=l0+l2*72
g= *_i32(a,uint32(c))
h= *_i32(a,uint32(c)+24)
i= *_i32(a,uint32(c)+40)
e=l0+l2*1336
j= *_i32(a,uint32(e+252))
k= *_i32(a,uint32(e+268))
Fn27598(m,l0,f,d,g,d,h,i,j,k,l2,l1,b,b,b,l3)
a=m.M
return
}
func Fn27654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,l,n,o,h,i,d,e,z,A,B,p,C,D,q int32
var r,s,t,u,j,k,c,f,E,F,G,H,I,v,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-6208
m.G0=b
l=l2<<1
n=64
o=l0
h=b+2048
i=0
for{if base.B2i32(i==65)==0{d=o
e=0
for{if base.B2i32(e==n)==0{z=int32(*_u8(a,uint32(l)+uint32(_consts[113])))
A=int32(*_u8(a,uint32(d)))
B=int32(*_u8(a,uint32(l)+uint32(_consts[114])))
p=d+1
C=int32(*_u8(a,uint32(p)))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(h+e))=uint16(D)
d=p
e=e+2
continue
}
break
break
}
o=d+(l1-32)
h=h+n
i=i+1
continue
}
break
break
}
q=32
r=64
s=l3<<1
t=0
u=b+2048
j=b
k=t
for{if base.B2i32(r==k)==0{c=u
f=0
for{if base.B2i32(f==q)==0{E=int32(*_u16(a,uint32(c)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(c+r)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u8(a,uint32(j+f))=uint8(I)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
j=j+q
k=k+1
continue
}
break
break
}
v=32
J=m.G0
w=16
g=J-w
m.G0=g
Fn27634(m,b,v,l4,l5,v,64,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+6208
return K-base.I32_wrap_i64(int64(uint64(x*x)>>11))
}
func Fn27657(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,o,p,q,h,i,d,e,y,z,A,r,B,C,j int32
var s,t,u,k,l,c,f,D,E,F,G,H,n,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-3136
m.G0=b
o=l2<<1
p=64
q=l0
h=b+1024
i=0
for{if base.B2i32(i==33)==0{d=q
e=0
for{if base.B2i32(e==p)==0{y=int32(*_u8(a,uint32(o)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(o)+uint32(_consts[114])))
r=d+1
B=int32(*_u8(a,uint32(r)))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(h+e))=uint16(C)
d=r
e=e+2
continue
}
break
break
}
q=d+(l1-32)
h=h+p
i=i+1
continue
}
break
break
}
j=32
s=l3<<1
t=0
u=b+1024
k=b
l=t
for{if base.B2i32(j==l)==0{c=u
f=0
for{if base.B2i32(f==j)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+64)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u8(a,uint32(k+f))=uint8(H)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
k=k+j
l=l+1
continue
}
break
break
}
n=32
I=m.G0
v=16
g=I-v
m.G0=g
Fn27634(m,b,n,l4,l5,n,n,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+3136
return J-base.I32_wrap_i64(int64(uint64(w*w)>>10))
}
func Fn27660(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,n,o,p,h,i,d,e,y,z,A,q,B,C,r int32
var s,t,u,j,k,c,f,D,E,F,G,H,v,I,l,g int32
var J int32
var w int64
x=m.G0
b=x-1600
m.G0=b
n=l2<<1
o=64
p=l0
h=b+512
i=0
for{if base.B2i32(i==17)==0{d=p
e=0
for{if base.B2i32(e==o)==0{y=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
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
p=d+(l1-32)
h=h+o
i=i+1
continue
}
break
break
}
r=32
s=l3<<1
t=0
u=b+512
j=b
k=t
for{if base.B2i32(16==k)==0{c=u
f=0
for{if base.B2i32(f==r)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+64)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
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
v=32
I=m.G0
l=16
g=I-l
m.G0=g
Fn27634(m,b,v,l4,l5,v,l,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+l
m.G0=b+1600
return J-base.I32_wrap_i64(int64(uint64(w*w)>>9))
}
func Fn27663(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,n,o,p,i,j,d,e,y,z,A,q,B,C,r int32
var s,t,u,v,k,l,c,f,D,E,F,G,H,g,I,h int32
var J int32
var w int64
x=m.G0
b=x-1568
m.G0=b
n=l2<<1
o=32
p=l0
i=b+512
j=0
for{if base.B2i32(j==33)==0{d=p
e=0
for{if base.B2i32(e==o)==0{y=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
q=d+1
B=int32(*_u8(a,uint32(q)))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+e))=uint16(C)
d=q
e=e+2
continue
}
break
break
}
p=d+(l1-16)
i=i+o
j=j+1
continue
}
break
break
}
r=16
s=32
t=l3<<1
u=0
v=b+512
k=b
l=u
for{if base.B2i32(s==l)==0{c=v
f=0
for{if base.B2i32(f==r)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+s)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[114])))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u8(a,uint32(k+f))=uint8(H)
c=c+2
f=f+1
continue
}
break
break
}
v=c+u
k=k+r
l=l+1
continue
}
break
break
}
g=16
I=m.G0
h=I-g
m.G0=h
Fn27634(m,b,g,l4,l5,g,32,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
J= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+1568
return J-base.I32_wrap_i64(int64(uint64(w*w)>>9))
}
func Fn27666(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,o,p,q,i,j,e,f,x,y,z,r,A,B,k int32
var s,t,u,l,n,c,g,C,D,E,F,G,d,H,h,I int32
var v int64
w=m.G0
b=w-800
m.G0=b
o=l2<<1
p=32
q=l0
i=b+256
j=0
for{if base.B2i32(j==17)==0{e=q
f=0
for{if base.B2i32(f==p)==0{x=int32(*_u8(a,uint32(o)+uint32(_consts[113])))
y=int32(*_u8(a,uint32(e)))
z=int32(*_u8(a,uint32(o)+uint32(_consts[114])))
r=e+1
A=int32(*_u8(a,uint32(r)))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(i+f))=uint16(B)
e=r
f=f+2
continue
}
break
break
}
q=e+(l1-16)
i=i+p
j=j+1
continue
}
break
break
}
k=16
s=l3<<1
t=0
u=b+256
l=b
n=t
for{if base.B2i32(k==n)==0{c=u
g=0
for{if base.B2i32(g==k)==0{C=int32(*_u16(a,uint32(c)))
D=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
E=int32(*_u16(a,uint32(c+32)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u8(a,uint32(l+g))=uint8(G)
c=c+2
g=g+1
continue
}
break
break
}
u=c+t
l=l+k
n=n+1
continue
}
break
break
}
d=16
H=m.G0
h=H-d
m.G0=h
Fn27634(m,b,d,l4,l5,d,d,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+d
m.G0=b+800
return I-base.I32_wrap_i64(int64(uint64(v*v)>>8))
}
func Fn27669(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,n,o,p,i,j,d,e,x,y,z,q,A,B,r int32
var s,t,u,k,l,c,f,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-416
m.G0=b
n=l2<<1
o=32
p=l0
i=b+128
j=0
for{if base.B2i32(j==9)==0{d=p
e=0
for{if base.B2i32(e==o)==0{x=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
y=int32(*_u8(a,uint32(d)))
z=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
q=d+1
A=int32(*_u8(a,uint32(q)))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(i+e))=uint16(B)
d=q
e=e+2
continue
}
break
break
}
p=d+(l1-16)
i=i+o
j=j+1
continue
}
break
break
}
r=16
s=l3<<1
t=0
u=b+128
k=b
l=t
for{if base.B2i32(8==l)==0{c=u
f=0
for{if base.B2i32(f==r)==0{C=int32(*_u16(a,uint32(c)))
D=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
E=int32(*_u16(a,uint32(c+32)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u8(a,uint32(k+f))=uint8(G)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
k=k+r
l=l+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn27634(m,b,g,l4,l5,g,8,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+416
return I-base.I32_wrap_i64(int64(uint64(v*v)>>7))
}
func Fn27672(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,n,o,p,h,i,d,e,z,A,B,q,C,D,r int32
var s,t,u,v,j,k,c,f,E,F,G,H,I,w,J,l int32
var g,K int32
var x int64
y=m.G0
b=y-400
m.G0=b
n=l2<<1
o=16
p=l0
h=b+128
i=0
for{if base.B2i32(i==17)==0{d=p
e=0
for{if base.B2i32(e==o)==0{z=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
A=int32(*_u8(a,uint32(d)))
B=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
q=d+1
C=int32(*_u8(a,uint32(q)))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(h+e))=uint16(D)
d=q
e=e+2
continue
}
break
break
}
p=d+(l1-8)
h=h+o
i=i+1
continue
}
break
break
}
r=8
s=16
t=l3<<1
u=0
v=b+128
j=b
k=u
for{if base.B2i32(s==k)==0{c=v
f=0
for{if base.B2i32(f==r)==0{E=int32(*_u16(a,uint32(c)))
F=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(c+s)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[114])))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u8(a,uint32(j+f))=uint8(I)
c=c+2
f=f+1
continue
}
break
break
}
v=c+u
j=j+r
k=k+1
continue
}
break
break
}
w=8
J=m.G0
l=16
g=J-l
m.G0=g
Fn27634(m,b,w,l4,l5,w,l,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+l
m.G0=b+400
return K-base.I32_wrap_i64(int64(uint64(x*x)>>7))
}
func Fn27675(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,o,p,q,h,i,d,e,y,z,A,r,B,C,j int32
var s,t,u,k,l,c,f,D,E,F,G,H,n,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-208
m.G0=b
o=l2<<1
p=16
q=l0
h=b- -64
i=0
for{if base.B2i32(i==9)==0{d=q
e=0
for{if base.B2i32(e==p)==0{y=int32(*_u8(a,uint32(o)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(o)+uint32(_consts[114])))
r=d+1
B=int32(*_u8(a,uint32(r)))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(h+e))=uint16(C)
d=r
e=e+2
continue
}
break
break
}
q=d+(l1-8)
h=h+p
i=i+1
continue
}
break
break
}
j=8
s=l3<<1
t=0
u=b- -64
k=b
l=t
for{if base.B2i32(j==l)==0{c=u
f=0
for{if base.B2i32(f==j)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+16)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u8(a,uint32(k+f))=uint8(H)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
k=k+j
l=l+1
continue
}
break
break
}
n=8
I=m.G0
v=16
g=I-v
m.G0=g
Fn27634(m,b,n,l4,l5,n,n,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+208
return J-base.I32_wrap_i64(int64(uint64(w*w)>>6))
}
func Fn27678(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,l,n,o,h,i,d,e,y,z,A,p,B,C,q int32
var r,s,t,j,k,c,f,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-112
m.G0=b
l=l2<<1
n=16
o=l0
h=b+32
i=0
for{if base.B2i32(i==5)==0{d=o
e=0
for{if base.B2i32(e==n)==0{y=int32(*_u8(a,uint32(l)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(l)+uint32(_consts[114])))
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
o=d+(l1-8)
h=h+n
i=i+1
continue
}
break
break
}
q=8
r=l3<<1
s=0
t=b+32
j=b
k=s
for{if base.B2i32(4==k)==0{c=t
f=0
for{if base.B2i32(f==q)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+16)))
G=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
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
u=8
I=m.G0
v=16
g=I-v
m.G0=g
Fn27634(m,b,u,l4,l5,u,4,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+112
return J-base.I32_wrap_i64(int64(uint64(w*w)>>5))
}
func Fn27681(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,l,n,o,h,i,d,e,z,A,B,p,C,D,q int32
var r,s,t,u,j,k,c,f,E,F,G,H,I,v,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-112
m.G0=b
l=l2<<1
n=8
o=l0
h=b+32
i=0
for{if base.B2i32(i==9)==0{d=o
e=0
for{if base.B2i32(e==n)==0{z=int32(*_u8(a,uint32(l)+uint32(_consts[113])))
A=int32(*_u8(a,uint32(d)))
B=int32(*_u8(a,uint32(l)+uint32(_consts[114])))
p=d+1
C=int32(*_u8(a,uint32(p)))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(h+e))=uint16(D)
d=p
e=e+2
continue
}
break
break
}
o=d+(l1-4)
h=h+n
i=i+1
continue
}
break
break
}
q=4
r=8
s=l3<<1
t=0
u=b+32
j=b
k=t
for{if base.B2i32(r==k)==0{c=u
f=0
for{if base.B2i32(f==q)==0{E=int32(*_u16(a,uint32(c)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(c+r)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u8(a,uint32(j+f))=uint8(I)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
j=j+q
k=k+1
continue
}
break
break
}
v=4
J=m.G0
w=16
g=J-w
m.G0=g
Fn27634(m,b,v,l4,l5,v,8,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+112
return K-base.I32_wrap_i64(int64(uint64(x*x)>>5))
}
func Fn27684(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var h,c,p,q,r,i,j,d,e,y,z,A,s,B,C,k int32
var t,u,v,l,n,b,f,D,E,F,G,H,o,I,w,g int32
var J int32
var x int64
h=m.G0
c=h+ -64
m.G0=c
p=l2<<1
q=8
r=l0
i=h+ -48
j=0
for{if base.B2i32(j==5)==0{d=r
e=0
for{if base.B2i32(e==q)==0{y=int32(*_u8(a,uint32(p)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(p)+uint32(_consts[114])))
s=d+1
B=int32(*_u8(a,uint32(s)))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+e))=uint16(C)
d=s
e=e+2
continue
}
break
break
}
r=d+(l1-4)
i=i+q
j=j+1
continue
}
break
break
}
k=4
t=l3<<1
u=0
v=h+ -48
l=c
n=u
for{if base.B2i32(k==n)==0{b=v
f=0
for{if base.B2i32(f==k)==0{D=int32(*_u16(a,uint32(b)))
E=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(b+8)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[114])))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u8(a,uint32(l+f))=uint8(H)
b=b+2
f=f+1
continue
}
break
break
}
v=b+u
l=l+k
n=n+1
continue
}
break
break
}
o=4
I=m.G0
w=16
g=I-w
m.G0=g
Fn27634(m,c,o,l4,l5,o,o,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=c- -64
return J-base.I32_wrap_i64(int64(uint64(x*x)>>4))
}
func Fn27687(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,n,o,p,h,i,d,e,y,z,A,q,B,C,r int32
var s,t,u,j,k,c,f,D,E,F,G,H,v,I,l,g int32
var J int32
var w int64
x=m.G0
b=x-208
m.G0=b
n=l2<<1
o=8
p=l0
h=b- -64
i=0
for{if base.B2i32(i==17)==0{d=p
e=0
for{if base.B2i32(e==o)==0{y=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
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
p=d+(l1-4)
h=h+o
i=i+1
continue
}
break
break
}
r=4
s=l3<<1
t=0
u=b- -64
j=b
k=t
for{if base.B2i32(16==k)==0{c=u
f=0
for{if base.B2i32(f==r)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+8)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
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
v=4
I=m.G0
l=16
g=I-l
m.G0=g
Fn27634(m,b,v,l4,l5,v,l,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+l
m.G0=b+208
return J-base.I32_wrap_i64(int64(uint64(w*w)>>6))
}
func Fn27690(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,n,o,p,i,j,d,e,x,y,z,q,A,B,r int32
var s,t,u,k,l,c,f,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-224
m.G0=b
n=l2<<1
o=32
p=l0
i=b- -64
j=0
for{if base.B2i32(j==5)==0{d=p
e=0
for{if base.B2i32(e==o)==0{x=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
y=int32(*_u8(a,uint32(d)))
z=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
q=d+1
A=int32(*_u8(a,uint32(q)))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(i+e))=uint16(B)
d=q
e=e+2
continue
}
break
break
}
p=d+(l1-16)
i=i+o
j=j+1
continue
}
break
break
}
r=16
s=l3<<1
t=0
u=b- -64
k=b
l=t
for{if base.B2i32(4==l)==0{c=u
f=0
for{if base.B2i32(f==r)==0{C=int32(*_u16(a,uint32(c)))
D=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
E=int32(*_u16(a,uint32(c+32)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u8(a,uint32(k+f))=uint8(G)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
k=k+r
l=l+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn27634(m,b,g,l4,l5,g,4,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+224
return I-base.I32_wrap_i64(int64(uint64(v*v)>>6))
}
func Fn27693(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,l,n,o,h,i,d,e,y,z,A,p,B,C,q int32
var r,s,t,j,k,c,f,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-784
m.G0=b
l=l2<<1
n=16
o=l0
h=b+256
i=0
for{if base.B2i32(i==33)==0{d=o
e=0
for{if base.B2i32(e==n)==0{y=int32(*_u8(a,uint32(l)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(l)+uint32(_consts[114])))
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
o=d+(l1-8)
h=h+n
i=i+1
continue
}
break
break
}
q=8
r=l3<<1
s=0
t=b+256
j=b
k=s
for{if base.B2i32(32==k)==0{c=t
f=0
for{if base.B2i32(f==q)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+16)))
G=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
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
u=8
I=m.G0
v=16
g=I-v
m.G0=g
Fn27634(m,b,u,l4,l5,u,32,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+784
return J-base.I32_wrap_i64(int64(uint64(w*w)>>8))
}
func Fn27696(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,l,n,o,h,i,d,e,y,z,A,p,B,C,q int32
var r,s,t,j,k,c,f,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-832
m.G0=b
l=l2<<1
n=64
o=l0
h=b+256
i=0
for{if base.B2i32(i==9)==0{d=o
e=0
for{if base.B2i32(e==n)==0{y=int32(*_u8(a,uint32(l)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(l)+uint32(_consts[114])))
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
o=d+(l1-32)
h=h+n
i=i+1
continue
}
break
break
}
q=32
r=l3<<1
s=0
t=b+256
j=b
k=s
for{if base.B2i32(8==k)==0{c=t
f=0
for{if base.B2i32(f==q)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+64)))
G=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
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
u=32
I=m.G0
v=16
g=I-v
m.G0=g
Fn27634(m,b,u,l4,l5,u,8,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+832
return J-base.I32_wrap_i64(int64(uint64(w*w)>>8))
}
func Fn27699(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,n,o,p,i,j,d,e,x,y,z,q,A,B,r int32
var s,t,u,k,l,c,f,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-3104
m.G0=b
n=l2<<1
o=32
p=l0
i=b+1024
j=0
for{if base.B2i32(j==65)==0{d=p
e=0
for{if base.B2i32(e==o)==0{x=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
y=int32(*_u8(a,uint32(d)))
z=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
q=d+1
A=int32(*_u8(a,uint32(q)))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(i+e))=uint16(B)
d=q
e=e+2
continue
}
break
break
}
p=d+(l1-16)
i=i+o
j=j+1
continue
}
break
break
}
r=16
s=l3<<1
t=0
u=b+1024
k=b
l=t
for{if base.B2i32(64==l)==0{c=u
f=0
for{if base.B2i32(f==r)==0{C=int32(*_u16(a,uint32(c)))
D=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
E=int32(*_u16(a,uint32(c+32)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u8(a,uint32(k+f))=uint8(G)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
k=k+r
l=l+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn27634(m,b,g,l4,l5,g,64,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+3104
return I-base.I32_wrap_i64(int64(uint64(v*v)>>10))
}
func Fn27836(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,p,q,e,i,j,c,k,y,z,A,B,C,r int32
var s,t,f,l,n,d,o,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-144
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=16
e=l0<<(uint(h)%32)
i=b- -64
j=0
for{if 5!=j{c=0
k=8
for{if k!=0{y=int32(*_u8(a,uint32(p)+uint32(_consts[113])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(p)+uint32(_consts[114])))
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
f=b- -64
l=b
n=s
for{if base.B2i32(4==n)==0{d=0
o=8
for{if o!=0{D=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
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
Fn27713(m,int32(uint32(b)>>1),u,l4,l5,u,4,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+144
return J-base.I32_wrap_i64(int64(uint64(w*w)>>5))
}
func Fn27837(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-144
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=16
e=l0<<(uint(h)%32)
i=b- -64
j=0
for{if 5!=j{c=0
k=8
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[113])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[114])))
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
f=b- -64
l=b
n=s
for{if base.B2i32(4==n)==0{d=0
o=8
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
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
Fn27715(m,int32(uint32(b)>>1),u,l4,l5,u,4,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>5)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+144
return w
}
func Fn27838(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-144
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=16
e=l0<<(uint(h)%32)
i=b- -64
j=0
for{if 5!=j{c=0
k=8
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[113])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[114])))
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
f=b- -64
l=b
n=s
for{if base.B2i32(4==n)==0{d=0
o=8
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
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
Fn27717(m,int32(uint32(b)>>1),u,l4,l5,u,4,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>5)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+144
return w
}
func Fn27845(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,q,r,e,i,j,c,k,y,z,A,B,C,l int32
var s,t,f,n,o,d,p,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-144
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b- -64
j=0
for{if 9!=j{c=0
k=4
for{if k!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[113])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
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
l=8
s=l3<<1
t=0
f=b- -64
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=4
for{if p!=0{D=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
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
u=4
I=m.G0
v=16
g=I-v
m.G0=g
Fn27713(m,int32(uint32(b)>>1),u,l4,l5,u,8,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+144
return J-base.I32_wrap_i64(int64(uint64(w*w)>>5))
}
func Fn27846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,l int32
var s,t,f,n,o,d,p,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-144
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b- -64
j=0
for{if 9!=j{c=0
k=4
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[113])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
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
l=8
s=l3<<1
t=0
f=b- -64
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=4
for{if p!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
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
u=4
K=m.G0
v=16
g=K-v
m.G0=g
Fn27715(m,int32(uint32(b)>>1),u,l4,l5,u,8,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>5)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+144
return w
}
func Fn27847(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,l int32
var s,t,f,n,o,d,p,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-144
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b- -64
j=0
for{if 9!=j{c=0
k=4
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[113])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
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
l=8
s=l3<<1
t=0
f=b- -64
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=4
for{if p!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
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
u=4
K=m.G0
v=16
g=K-v
m.G0=g
Fn27717(m,int32(uint32(b)>>1),u,l4,l5,u,8,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>5)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+144
return w
}
func Fn27854(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,h,q,r,e,i,j,c,k,z,A,B,C,D,s int32
var t,u,v,f,l,n,d,o,E,F,G,H,I,p,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-80
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b+32
j=0
for{if 5!=j{c=0
k=4
for{if k!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[113])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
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
s=4
t=l3<<1
u=0
v=8
f=b+32
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[114])))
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
p=4
J=m.G0
w=16
g=J-w
m.G0=g
Fn27713(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+80
return K-base.I32_wrap_i64(int64(uint64(x*x)>>4))
}
func Fn27855(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-80
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b+32
j=0
for{if 5!=j{c=0
k=4
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[113])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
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
s=4
t=l3<<1
u=0
v=8
f=b+32
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[114])))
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
p=4
L=m.G0
w=16
g=L-w
m.G0=g
Fn27715(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>4)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+80
return x
}
func Fn27856(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-80
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b+32
j=0
for{if 5!=j{c=0
k=4
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[113])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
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
s=4
t=l3<<1
u=0
v=8
f=b+32
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[114])))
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
p=4
L=m.G0
w=16
g=L-w
m.G0=g
Fn27717(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>4)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+80
return x
}
func Fn28018(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var h,c,p,q,r,i,j,d,e,y,z,A,s,B,C,k int32
var t,u,v,l,n,b,f,D,E,F,G,H,o,I,w,g int32
var J int32
var x int64
h=m.G0
c=h+ -64
m.G0=c
p=l2<<1
q=8
r=l0
i=h+ -48
j=0
for{if base.B2i32(j==5)==0{d=r
e=0
for{if base.B2i32(e==q)==0{y=int32(*_u8(a,uint32(p)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(p)+uint32(_consts[114])))
s=d+1
B=int32(*_u8(a,uint32(s)))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+e))=uint16(C)
d=s
e=e+2
continue
}
break
break
}
r=d+(l1-4)
i=i+q
j=j+1
continue
}
break
break
}
k=4
t=l3<<1
u=0
v=h+ -48
l=c
n=u
for{if base.B2i32(k==n)==0{b=v
f=0
for{if base.B2i32(f==k)==0{D=int32(*_u16(a,uint32(b)))
E=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(b+8)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[114])))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u8(a,uint32(l+f))=uint8(H)
b=b+2
f=f+1
continue
}
break
break
}
v=b+u
l=l+k
n=n+1
continue
}
break
break
}
o=4
I=m.G0
w=16
g=I-w
m.G0=g
Fn28017(m,c,o,l4,l5,o,o,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=c- -64
return J-base.I32_wrap_i64(int64(uint64(x*x)>>4))
}
func Fn28020(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,l,n,o,h,i,d,e,z,A,B,p,C,D,q int32
var r,s,t,u,j,k,c,f,E,F,G,H,I,v,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-112
m.G0=b
l=l2<<1
n=8
o=l0
h=b+32
i=0
for{if base.B2i32(i==9)==0{d=o
e=0
for{if base.B2i32(e==n)==0{z=int32(*_u8(a,uint32(l)+uint32(_consts[113])))
A=int32(*_u8(a,uint32(d)))
B=int32(*_u8(a,uint32(l)+uint32(_consts[114])))
p=d+1
C=int32(*_u8(a,uint32(p)))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(h+e))=uint16(D)
d=p
e=e+2
continue
}
break
break
}
o=d+(l1-4)
h=h+n
i=i+1
continue
}
break
break
}
q=4
r=8
s=l3<<1
t=0
u=b+32
j=b
k=t
for{if base.B2i32(r==k)==0{c=u
f=0
for{if base.B2i32(f==q)==0{E=int32(*_u16(a,uint32(c)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(c+r)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u8(a,uint32(j+f))=uint8(I)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
j=j+q
k=k+1
continue
}
break
break
}
v=4
J=m.G0
w=16
g=J-w
m.G0=g
Fn28017(m,b,v,l4,l5,v,8,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+112
return K-base.I32_wrap_i64(int64(uint64(x*x)>>5))
}
func Fn28022(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,l,n,o,h,i,d,e,y,z,A,p,B,C,q int32
var r,s,t,j,k,c,f,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-112
m.G0=b
l=l2<<1
n=16
o=l0
h=b+32
i=0
for{if base.B2i32(i==5)==0{d=o
e=0
for{if base.B2i32(e==n)==0{y=int32(*_u8(a,uint32(l)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(l)+uint32(_consts[114])))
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
o=d+(l1-8)
h=h+n
i=i+1
continue
}
break
break
}
q=8
r=l3<<1
s=0
t=b+32
j=b
k=s
for{if base.B2i32(4==k)==0{c=t
f=0
for{if base.B2i32(f==q)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+16)))
G=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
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
u=8
I=m.G0
v=16
g=I-v
m.G0=g
Fn28017(m,b,u,l4,l5,u,4,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+112
return J-base.I32_wrap_i64(int64(uint64(w*w)>>5))
}
func Fn28024(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,o,p,q,h,i,d,e,y,z,A,r,B,C,j int32
var s,t,u,k,l,c,f,D,E,F,G,H,n,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-208
m.G0=b
o=l2<<1
p=16
q=l0
h=b- -64
i=0
for{if base.B2i32(i==9)==0{d=q
e=0
for{if base.B2i32(e==p)==0{y=int32(*_u8(a,uint32(o)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(o)+uint32(_consts[114])))
r=d+1
B=int32(*_u8(a,uint32(r)))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(h+e))=uint16(C)
d=r
e=e+2
continue
}
break
break
}
q=d+(l1-8)
h=h+p
i=i+1
continue
}
break
break
}
j=8
s=l3<<1
t=0
u=b- -64
k=b
l=t
for{if base.B2i32(j==l)==0{c=u
f=0
for{if base.B2i32(f==j)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+16)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u8(a,uint32(k+f))=uint8(H)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
k=k+j
l=l+1
continue
}
break
break
}
n=8
I=m.G0
v=16
g=I-v
m.G0=g
Fn28017(m,b,n,l4,l5,n,n,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+208
return J-base.I32_wrap_i64(int64(uint64(w*w)>>6))
}
func Fn28026(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,n,o,p,h,i,d,e,z,A,B,q,C,D,r int32
var s,t,u,v,j,k,c,f,E,F,G,H,I,w,J,l int32
var g,K int32
var x int64
y=m.G0
b=y-400
m.G0=b
n=l2<<1
o=16
p=l0
h=b+128
i=0
for{if base.B2i32(i==17)==0{d=p
e=0
for{if base.B2i32(e==o)==0{z=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
A=int32(*_u8(a,uint32(d)))
B=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
q=d+1
C=int32(*_u8(a,uint32(q)))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(h+e))=uint16(D)
d=q
e=e+2
continue
}
break
break
}
p=d+(l1-8)
h=h+o
i=i+1
continue
}
break
break
}
r=8
s=16
t=l3<<1
u=0
v=b+128
j=b
k=u
for{if base.B2i32(s==k)==0{c=v
f=0
for{if base.B2i32(f==r)==0{E=int32(*_u16(a,uint32(c)))
F=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(c+s)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[114])))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u8(a,uint32(j+f))=uint8(I)
c=c+2
f=f+1
continue
}
break
break
}
v=c+u
j=j+r
k=k+1
continue
}
break
break
}
w=8
J=m.G0
l=16
g=J-l
m.G0=g
Fn28017(m,b,w,l4,l5,w,l,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+l
m.G0=b+400
return K-base.I32_wrap_i64(int64(uint64(x*x)>>7))
}
func Fn28028(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,n,o,p,i,j,d,e,x,y,z,q,A,B,r int32
var s,t,u,k,l,c,f,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-416
m.G0=b
n=l2<<1
o=32
p=l0
i=b+128
j=0
for{if base.B2i32(j==9)==0{d=p
e=0
for{if base.B2i32(e==o)==0{x=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
y=int32(*_u8(a,uint32(d)))
z=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
q=d+1
A=int32(*_u8(a,uint32(q)))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(i+e))=uint16(B)
d=q
e=e+2
continue
}
break
break
}
p=d+(l1-16)
i=i+o
j=j+1
continue
}
break
break
}
r=16
s=l3<<1
t=0
u=b+128
k=b
l=t
for{if base.B2i32(8==l)==0{c=u
f=0
for{if base.B2i32(f==r)==0{C=int32(*_u16(a,uint32(c)))
D=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
E=int32(*_u16(a,uint32(c+32)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u8(a,uint32(k+f))=uint8(G)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
k=k+r
l=l+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn28017(m,b,g,l4,l5,g,8,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+416
return I-base.I32_wrap_i64(int64(uint64(v*v)>>7))
}
func Fn28030(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,o,p,q,i,j,e,f,x,y,z,r,A,B,k int32
var s,t,u,l,n,c,g,C,D,E,F,G,d,H,h,I int32
var v int64
w=m.G0
b=w-800
m.G0=b
o=l2<<1
p=32
q=l0
i=b+256
j=0
for{if base.B2i32(j==17)==0{e=q
f=0
for{if base.B2i32(f==p)==0{x=int32(*_u8(a,uint32(o)+uint32(_consts[113])))
y=int32(*_u8(a,uint32(e)))
z=int32(*_u8(a,uint32(o)+uint32(_consts[114])))
r=e+1
A=int32(*_u8(a,uint32(r)))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(i+f))=uint16(B)
e=r
f=f+2
continue
}
break
break
}
q=e+(l1-16)
i=i+p
j=j+1
continue
}
break
break
}
k=16
s=l3<<1
t=0
u=b+256
l=b
n=t
for{if base.B2i32(k==n)==0{c=u
g=0
for{if base.B2i32(g==k)==0{C=int32(*_u16(a,uint32(c)))
D=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
E=int32(*_u16(a,uint32(c+32)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u8(a,uint32(l+g))=uint8(G)
c=c+2
g=g+1
continue
}
break
break
}
u=c+t
l=l+k
n=n+1
continue
}
break
break
}
d=16
H=m.G0
h=H-d
m.G0=h
Fn28017(m,b,d,l4,l5,d,d,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+d
m.G0=b+800
return I-base.I32_wrap_i64(int64(uint64(v*v)>>8))
}
func Fn28032(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,n,o,p,i,j,d,e,y,z,A,q,B,C,r int32
var s,t,u,v,k,l,c,f,D,E,F,G,H,g,I,h int32
var J int32
var w int64
x=m.G0
b=x-1568
m.G0=b
n=l2<<1
o=32
p=l0
i=b+512
j=0
for{if base.B2i32(j==33)==0{d=p
e=0
for{if base.B2i32(e==o)==0{y=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
q=d+1
B=int32(*_u8(a,uint32(q)))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+e))=uint16(C)
d=q
e=e+2
continue
}
break
break
}
p=d+(l1-16)
i=i+o
j=j+1
continue
}
break
break
}
r=16
s=32
t=l3<<1
u=0
v=b+512
k=b
l=u
for{if base.B2i32(s==l)==0{c=v
f=0
for{if base.B2i32(f==r)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+s)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[114])))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u8(a,uint32(k+f))=uint8(H)
c=c+2
f=f+1
continue
}
break
break
}
v=c+u
k=k+r
l=l+1
continue
}
break
break
}
g=16
I=m.G0
h=I-g
m.G0=h
Fn28017(m,b,g,l4,l5,g,32,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
J= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+1568
return J-base.I32_wrap_i64(int64(uint64(w*w)>>9))
}
func Fn28034(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,n,o,p,h,i,d,e,y,z,A,q,B,C,r int32
var s,t,u,j,k,c,f,D,E,F,G,H,v,I,l,g int32
var J int32
var w int64
x=m.G0
b=x-1600
m.G0=b
n=l2<<1
o=64
p=l0
h=b+512
i=0
for{if base.B2i32(i==17)==0{d=p
e=0
for{if base.B2i32(e==o)==0{y=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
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
p=d+(l1-32)
h=h+o
i=i+1
continue
}
break
break
}
r=32
s=l3<<1
t=0
u=b+512
j=b
k=t
for{if base.B2i32(16==k)==0{c=u
f=0
for{if base.B2i32(f==r)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+64)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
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
v=32
I=m.G0
l=16
g=I-l
m.G0=g
Fn28017(m,b,v,l4,l5,v,l,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+l
m.G0=b+1600
return J-base.I32_wrap_i64(int64(uint64(w*w)>>9))
}
func Fn28036(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,o,p,q,h,i,d,e,y,z,A,r,B,C,j int32
var s,t,u,k,l,c,f,D,E,F,G,H,n,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-3136
m.G0=b
o=l2<<1
p=64
q=l0
h=b+1024
i=0
for{if base.B2i32(i==33)==0{d=q
e=0
for{if base.B2i32(e==p)==0{y=int32(*_u8(a,uint32(o)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(o)+uint32(_consts[114])))
r=d+1
B=int32(*_u8(a,uint32(r)))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(h+e))=uint16(C)
d=r
e=e+2
continue
}
break
break
}
q=d+(l1-32)
h=h+p
i=i+1
continue
}
break
break
}
j=32
s=l3<<1
t=0
u=b+1024
k=b
l=t
for{if base.B2i32(j==l)==0{c=u
f=0
for{if base.B2i32(f==j)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+64)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u8(a,uint32(k+f))=uint8(H)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
k=k+j
l=l+1
continue
}
break
break
}
n=32
I=m.G0
v=16
g=I-v
m.G0=g
Fn28017(m,b,n,l4,l5,n,n,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+3136
return J-base.I32_wrap_i64(int64(uint64(w*w)>>10))
}
func Fn28038(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,l,n,o,h,i,d,e,z,A,B,p,C,D,q int32
var r,s,t,u,j,k,c,f,E,F,G,H,I,v,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-6208
m.G0=b
l=l2<<1
n=64
o=l0
h=b+2048
i=0
for{if base.B2i32(i==65)==0{d=o
e=0
for{if base.B2i32(e==n)==0{z=int32(*_u8(a,uint32(l)+uint32(_consts[113])))
A=int32(*_u8(a,uint32(d)))
B=int32(*_u8(a,uint32(l)+uint32(_consts[114])))
p=d+1
C=int32(*_u8(a,uint32(p)))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(h+e))=uint16(D)
d=p
e=e+2
continue
}
break
break
}
o=d+(l1-32)
h=h+n
i=i+1
continue
}
break
break
}
q=32
r=64
s=l3<<1
t=0
u=b+2048
j=b
k=t
for{if base.B2i32(r==k)==0{c=u
f=0
for{if base.B2i32(f==q)==0{E=int32(*_u16(a,uint32(c)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(c+r)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u8(a,uint32(j+f))=uint8(I)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
j=j+q
k=k+1
continue
}
break
break
}
v=32
J=m.G0
w=16
g=J-w
m.G0=g
Fn28017(m,b,v,l4,l5,v,64,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+6208
return K-base.I32_wrap_i64(int64(uint64(x*x)>>11))
}
func Fn28050(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,n,o,p,h,i,d,e,y,z,A,q,B,C,r int32
var s,t,u,j,k,c,f,D,E,F,G,H,v,I,l,g int32
var J int32
var w int64
x=m.G0
b=x-208
m.G0=b
n=l2<<1
o=8
p=l0
h=b- -64
i=0
for{if base.B2i32(i==17)==0{d=p
e=0
for{if base.B2i32(e==o)==0{y=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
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
p=d+(l1-4)
h=h+o
i=i+1
continue
}
break
break
}
r=4
s=l3<<1
t=0
u=b- -64
j=b
k=t
for{if base.B2i32(16==k)==0{c=u
f=0
for{if base.B2i32(f==r)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+8)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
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
v=4
I=m.G0
l=16
g=I-l
m.G0=g
Fn28017(m,b,v,l4,l5,v,l,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+l
m.G0=b+208
return J-base.I32_wrap_i64(int64(uint64(w*w)>>6))
}
func Fn28052(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,n,o,p,i,j,d,e,x,y,z,q,A,B,r int32
var s,t,u,k,l,c,f,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-224
m.G0=b
n=l2<<1
o=32
p=l0
i=b- -64
j=0
for{if base.B2i32(j==5)==0{d=p
e=0
for{if base.B2i32(e==o)==0{x=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
y=int32(*_u8(a,uint32(d)))
z=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
q=d+1
A=int32(*_u8(a,uint32(q)))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(i+e))=uint16(B)
d=q
e=e+2
continue
}
break
break
}
p=d+(l1-16)
i=i+o
j=j+1
continue
}
break
break
}
r=16
s=l3<<1
t=0
u=b- -64
k=b
l=t
for{if base.B2i32(4==l)==0{c=u
f=0
for{if base.B2i32(f==r)==0{C=int32(*_u16(a,uint32(c)))
D=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
E=int32(*_u16(a,uint32(c+32)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u8(a,uint32(k+f))=uint8(G)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
k=k+r
l=l+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn28017(m,b,g,l4,l5,g,4,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+224
return I-base.I32_wrap_i64(int64(uint64(v*v)>>6))
}
func Fn28054(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,l,n,o,h,i,d,e,y,z,A,p,B,C,q int32
var r,s,t,j,k,c,f,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-784
m.G0=b
l=l2<<1
n=16
o=l0
h=b+256
i=0
for{if base.B2i32(i==33)==0{d=o
e=0
for{if base.B2i32(e==n)==0{y=int32(*_u8(a,uint32(l)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(l)+uint32(_consts[114])))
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
o=d+(l1-8)
h=h+n
i=i+1
continue
}
break
break
}
q=8
r=l3<<1
s=0
t=b+256
j=b
k=s
for{if base.B2i32(32==k)==0{c=t
f=0
for{if base.B2i32(f==q)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+16)))
G=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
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
u=8
I=m.G0
v=16
g=I-v
m.G0=g
Fn28017(m,b,u,l4,l5,u,32,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+784
return J-base.I32_wrap_i64(int64(uint64(w*w)>>8))
}
func Fn28056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,l,n,o,h,i,d,e,y,z,A,p,B,C,q int32
var r,s,t,j,k,c,f,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-832
m.G0=b
l=l2<<1
n=64
o=l0
h=b+256
i=0
for{if base.B2i32(i==9)==0{d=o
e=0
for{if base.B2i32(e==n)==0{y=int32(*_u8(a,uint32(l)+uint32(_consts[113])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(l)+uint32(_consts[114])))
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
o=d+(l1-32)
h=h+n
i=i+1
continue
}
break
break
}
q=32
r=l3<<1
s=0
t=b+256
j=b
k=s
for{if base.B2i32(8==k)==0{c=t
f=0
for{if base.B2i32(f==q)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(c+64)))
G=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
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
u=32
I=m.G0
v=16
g=I-v
m.G0=g
Fn28017(m,b,u,l4,l5,u,8,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+832
return J-base.I32_wrap_i64(int64(uint64(w*w)>>8))
}
func Fn28058(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,n,o,p,i,j,d,e,x,y,z,q,A,B,r int32
var s,t,u,k,l,c,f,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-3104
m.G0=b
n=l2<<1
o=32
p=l0
i=b+1024
j=0
for{if base.B2i32(j==65)==0{d=p
e=0
for{if base.B2i32(e==o)==0{x=int32(*_u8(a,uint32(n)+uint32(_consts[113])))
y=int32(*_u8(a,uint32(d)))
z=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
q=d+1
A=int32(*_u8(a,uint32(q)))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(i+e))=uint16(B)
d=q
e=e+2
continue
}
break
break
}
p=d+(l1-16)
i=i+o
j=j+1
continue
}
break
break
}
r=16
s=l3<<1
t=0
u=b+1024
k=b
l=t
for{if base.B2i32(64==l)==0{c=u
f=0
for{if base.B2i32(f==r)==0{C=int32(*_u16(a,uint32(c)))
D=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
E=int32(*_u16(a,uint32(c+32)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u8(a,uint32(k+f))=uint8(G)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
k=k+r
l=l+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn28017(m,b,g,l4,l5,g,64,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+3104
return I-base.I32_wrap_i64(int64(uint64(v*v)>>10))
}
func Fn28068(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,h,q,r,e,i,j,c,k,z,A,B,C,D,s int32
var t,u,v,f,l,n,d,o,E,F,G,H,I,p,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-80
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b+32
j=0
for{if 5!=j{c=0
k=4
for{if k!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[113])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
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
s=4
t=l3<<1
u=0
v=8
f=b+32
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[114])))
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
p=4
J=m.G0
w=16
g=J-w
m.G0=g
Fn28062(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+80
return K-base.I32_wrap_i64(int64(uint64(x*x)>>4))
}
func Fn28069(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-80
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b+32
j=0
for{if 5!=j{c=0
k=4
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[113])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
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
s=4
t=l3<<1
u=0
v=8
f=b+32
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[114])))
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
p=4
L=m.G0
w=16
g=L-w
m.G0=g
Fn28065(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>4)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+80
return x
}
func Fn28070(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-80
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b+32
j=0
for{if 5!=j{c=0
k=4
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[113])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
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
s=4
t=l3<<1
u=0
v=8
f=b+32
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[114])))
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
p=4
L=m.G0
w=16
g=L-w
m.G0=g
Fn28067(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>4)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+80
return x
}
func Fn28074(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,q,r,e,i,j,c,k,y,z,A,B,C,l int32
var s,t,f,n,o,d,p,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-144
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b- -64
j=0
for{if 9!=j{c=0
k=4
for{if k!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[113])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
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
l=8
s=l3<<1
t=0
f=b- -64
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=4
for{if p!=0{D=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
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
u=4
I=m.G0
v=16
g=I-v
m.G0=g
Fn28062(m,int32(uint32(b)>>1),u,l4,l5,u,8,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+144
return J-base.I32_wrap_i64(int64(uint64(w*w)>>5))
}
func Fn28075(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,l int32
var s,t,f,n,o,d,p,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-144
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b- -64
j=0
for{if 9!=j{c=0
k=4
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[113])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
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
l=8
s=l3<<1
t=0
f=b- -64
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=4
for{if p!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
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
u=4
K=m.G0
v=16
g=K-v
m.G0=g
Fn28065(m,int32(uint32(b)>>1),u,l4,l5,u,8,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>5)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+144
return w
}
func Fn28076(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,l int32
var s,t,f,n,o,d,p,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-144
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b- -64
j=0
for{if 9!=j{c=0
k=4
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[113])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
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
l=8
s=l3<<1
t=0
f=b- -64
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=4
for{if p!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[114])))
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
u=4
K=m.G0
v=16
g=K-v
m.G0=g
Fn28067(m,int32(uint32(b)>>1),u,l4,l5,u,8,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>5)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+144
return w
}
func Fn28080(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,p,q,e,i,j,c,k,y,z,A,B,C,r int32
var s,t,f,l,n,d,o,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-144
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=16
e=l0<<(uint(h)%32)
i=b- -64
j=0
for{if 5!=j{c=0
k=8
for{if k!=0{y=int32(*_u8(a,uint32(p)+uint32(_consts[113])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(p)+uint32(_consts[114])))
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
f=b- -64
l=b
n=s
for{if base.B2i32(4==n)==0{d=0
o=8
for{if o!=0{D=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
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
Fn28062(m,int32(uint32(b)>>1),u,l4,l5,u,4,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+144
return J-base.I32_wrap_i64(int64(uint64(w*w)>>5))
}
func Fn28081(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-144
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=16
e=l0<<(uint(h)%32)
i=b- -64
j=0
for{if 5!=j{c=0
k=8
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[113])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[114])))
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
f=b- -64
l=b
n=s
for{if base.B2i32(4==n)==0{d=0
o=8
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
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
Fn28065(m,int32(uint32(b)>>1),u,l4,l5,u,4,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>5)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+144
return w
}
func Fn28082(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-144
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=16
e=l0<<(uint(h)%32)
i=b- -64
j=0
for{if 5!=j{c=0
k=8
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[113])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[114])))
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
f=b- -64
l=b
n=s
for{if base.B2i32(4==n)==0{d=0
o=8
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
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
Fn28067(m,int32(uint32(b)>>1),u,l4,l5,u,4,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>5)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+144
return w
}
func Fn28561(m*base.Module,l0 int32){a:=m.M
var h,n,f,g,b,o,p,q,c,r,s,t,d,u,v,w int32
var e,x,y,z int32
var i,j,k,l int64
if l0!=0{h= *_i32(a,uint32(l0)+496)
if h!=0{n= *_i32(a,uint32(h-4))
Fn38023(m,n)
a=m.M
}else{}
f= -240
for{if f!=0{g=l0+f
b=g+496
o= *_i32(a,uint32(b))
Fn26114(m,o)
a=m.M
p= *_i32(a,uint32(b)+4)
Fn26114(m,p)
a=m.M
q= *_i32(a,uint32(b)+8)
Fn26114(m,q)
a=m.M
i=0
*_i64(a,uint32(b)+8)=i
*_i64(a,uint32(b))=i
c=g+256
r= *_i32(a,uint32(c))
Fn26114(m,r)
a=m.M
s= *_i32(a,uint32(c)+4)
Fn26114(m,s)
a=m.M
t= *_i32(a,uint32(c)+8)
Fn26114(m,t)
a=m.M
j=0
*_i64(a,uint32(c)+8)=j
*_i64(a,uint32(c))=j
d=g+512
u= *_i32(a,uint32(d))
Fn26114(m,u)
a=m.M
v= *_i32(a,uint32(d)+4)
Fn26114(m,v)
a=m.M
w= *_i32(a,uint32(d)+8)
Fn26114(m,w)
a=m.M
k=0
*_i64(a,uint32(d)+8)=k
*_i64(a,uint32(d))=k
e=g+272
x= *_i32(a,uint32(e))
Fn26114(m,x)
a=m.M
y= *_i32(a,uint32(e)+4)
Fn26114(m,y)
a=m.M
z= *_i32(a,uint32(e)+8)
Fn26114(m,z)
a=m.M
l=0
*_i64(a,uint32(e)+8)=l
*_i64(a,uint32(e))=l
f=f+80
continue
}
break
break
}
base.MemoryFill(m,l0,int32(0),int32(512))
}else{}
return
}
func Fn29062(m*base.Module,l0 int32){a:=m.M
var e,f,g,c,h,b,d,i,j int32
e= *_i32(a,uint32(l0)+44)
f= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(l0)+24)
c=g*160
if c!=0{h= *_i32(a,uint32(l0)+20)
base.MemoryFill(m,h,int32(0),c)
}else{}
b=(f+31)& -32*e
d=b<<2
if d!=0{i= *_i32(a,uint32(l0)+36)
base.MemoryFill(m,i,int32(0),d)
}else{}
if b!=0{j= *_i32(a,uint32(l0)+48)
base.MemoryFill(m,j,int32(0),b)
}else{}
return
}
func Fn29119(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,a,e,f,c int32
if 12<uint32(l2){goto a
}
if int32(1)<<(uint(l2)%32)&6160==0{goto a
}
a=1024
b:e=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if e!=0{goto d
}
c:c=a
e:return c
a:if uint32((l2-17)&255)<2{a=512
goto b
}
d= *(*int32)(unsafe.Add(b,uint32(l2<<2)+uint32(_consts[115])))
a=d
goto b
d:f= *(*int32)(unsafe.Add(b,uint32(l0+l1<<2)+132))
if f&64!=0{c=0
goto e
}
goto c
goto c
}
func Fn29200(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c= *_i32(a,uint32(l0)+20)
if c!=65536{goto a
}
d= *_i32(a,uint32(l0)+16)
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+8)
if e!=65536{goto a
}
f= *_i32(a,uint32(l0)+12)
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+4)
if g!=0{b=1
goto b
}
h= *_i32(a,uint32(l0))
return base.B2i32(h!=0)
b:return b
a:i= *_i32(a,uint32(l0)+8)
if c==i{goto d
}
c:b=3
goto b
d:j= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l0)+16)
if j==0-k{b=2
goto b
}
goto c
goto c
}
func Fn29375(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,f,g,h,b,i,j,k int32
c=int32(*_u16(a,uint32(l0)+uint32(_consts[116])))
d=int32(*_u8(a,uint32(l1)+uint32(_consts[117])))
e=int32(*_u8(a,uint32(l1)+uint32(_consts[118])))
f=c+d*e
*_u16(a,uint32(l0)+uint32(_consts[116]))=uint16(f)
g=int32(*_u8(a,uint32(l0)+236))
if g==1{h=int32(*_u16(a,uint32(l0)+uint32(_consts[119])))
b=int32(*_u8(a,uint32(l1<<2+24791040+l2<<1+l3)))
i=int32(*_u8(a,uint32(b)+uint32(_consts[117])))
j=int32(*_u8(a,uint32(b)+uint32(_consts[118])))
k=h+i*j
*_u16(a,uint32(l0)+uint32(_consts[119]))=uint16(k)
}else{}
return
}
func Fn29470(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,b,q,j,k,r,l,s,c,d,e,t,u,f,n,g int32
var v,h,o,i int32
p=m.G0
b=p-16
m.G0=b
q= *_i32(a,uint32(l0)+64)
if l2==0{j=0
c=j
d=j
}else{k= *_i32(a,uint32(l0)+uint32(_consts[120]))
r= *_i32(a,uint32(k)+100)
l=0
s= *_i32(a,uint32(k)+96)
c=base.B2i32(r!=l)
d=base.B2i32(s!=l)
}
e=1
*_i32(a,uint32(b+12))=(q+int32(uint32(int32(1)<<(uint(d)%32))>>(uint(e)%32)))>>(uint(d)%32)
t= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(b+8))=(t+int32(uint32(e<<(uint(c)%32))>>(uint(e)%32)))>>(uint(c)%32)
u= *_i32(a,uint32(b)+12)
f=1
n=base.I32_div_s(u+l3>>(uint(f)%32),l3)
if n<=f{g=f
}else{g=n
}
v= *_i32(a,uint32(b)+8)
h=1
o=base.I32_div_s(v+l3>>(uint(h)%32),l3)
if o<=h{i=h
}else{i=o
}
*_i32(a,uint32(l1)+16)=g
*_i32(a,uint32(l1)+4)=l3
*_i32(a,uint32(l1)+12)=i
*_i32(a,uint32(l1)+8)=i*g
m.G0=b+16
return
}
func Fn29485(m*base.Module,l0 int32,l1 int32)float64{j:=m.M
var a,d float64
var b,e,f,c,g,i,h int32
switch l1-8{case 0:a=float64(0.25)
goto a
default:d=float64(-1)
case 2:goto c
case 4:goto d
}
e:return d
a:switch l1-8{case 0:b=25074960
goto b
default:h=65535
case 2:goto f
case 4:goto g
}
h:d=base.F64_mul(a,base.F64_convert_i32_s(base.I32_extend16_s(h)))
goto e
d:a=float64(0.015625)
goto a
c:a=float64(0.0625)
goto a
b:e=l0+0
f=0
if f<e{goto i
}
c=f
j:if 255<=c{goto k
}
g=c
l:i=int32(*(*uint16)(unsafe.Add(j,uint32(b+g<<1))))
h=i
goto h
g:b=25075984
goto b
f:b=25075472
goto b
i:c=e
goto j
k:g=255
goto l
}
func Fn29569(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{g:=m.M
var h,i,a,b,c,d,n,j,k int32
var l,e,f int64
h=0
l=0
if h<l2{i=l2
}else{i=h
}
a=l0
b=l1
c=i
e=l
f=l
for{if c!=0{d= *(*int32)(unsafe.Add(g,uint32(a)))
n= *(*int32)(unsafe.Add(g,uint32(b)))
j=d-n
k=4
a=a+k
b=b+k
c=c-1
e=e+base.I64_extend_i32_u(j*j)
f=f+base.I64_extend_i32_u(d*d)
continue
}
break
break
}
*(*int64)(unsafe.Add(g,uint32(l3)))=f
return e
}
func Fn29576(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l1)+48)
if b!=0{*_i32(a,uint32(l1)+24)=0
*_i32(a,uint32(l1)+32)=1
return
}
if l2==0{c= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+32)=c
d= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l1)+24)=d
return
}
if l3!=0{e= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1)+32)=e
f= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l1)+24)=f
return
}
g= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+32)=g
h= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+24)=h
return
}
func Fn29581(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var a,b,d,f,g,c int32
a=8
b=25567552
c:if a==29{goto d
}
if int32(uint32(l1)>>(uint(a)%32))&1==0{goto e
}
b:a=a+1
b=b+2
goto c
f:return c
a:goto f
d:c=0
goto a
e:d=1
f=int32(*(*int8)(unsafe.Add(e,uint32(b))))
if l0==f{c=d
goto a
}
g=int32(*(*int8)(unsafe.Add(e,uint32(b+1))))
if l0==g{c=d
goto a
}
goto b
goto b
}
func Fn29589(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,e,c,f,a int32
if uint32(l0)<=12{d=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[121]))))
a=d
}else{if uint32(l0)<=16{e=int32(*(*uint8)(unsafe.Add(b,uint32(l0<<3+l1)+uint32(_consts[122]))))
a=e
}else{c=255
if 24<uint32(l0){a=c
}else{if l2== -1{a=c
}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(l0<<6+l1<<3+l2)+uint32(_consts[123]))))
a=f
}
}
}
}
return a
}
func Fn29678(m*base.Module,l0 int32){a:=m.M
var e,g,b,c,h,i,f,d,j int32
e=0
g= *_i32(a,uint32(l0)+uint32(_consts[124]))
if g==e{}else{b=13540
c=e
for{h= *_i32(a,uint32(l0)+uint32(_consts[125]))
if h<=c{break
}
i= *_i32(a,uint32(l0)+uint32(_consts[124]))
f=i+b
d= *_i32(a,uint32(f))
if d!=0{if d!=0{j= *_i32(a,uint32(d-4))
Fn38023(m,j)
a=m.M
}else{}
*_i32(a,uint32(f))=0
}else{}
b=b+13568
c=c+1
continue
break
}
}
return
}
func Fn29703(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var k,b,l,n,g,c,h,d,e,f,i,j int32
var o,p int64
k=m.G0
b=k-16
m.G0=b
o= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+8)=o
l= *_i32(a,uint32(b+8)+4)
if l!=0{Fn27597(m,l9,l8,l1,l2,l3,l4,l5,l6)
a=m.M
}else{Fn27596(m,l9,l8,l1,l2,l3,l4,l5,l6)
a=m.M
}
p= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=p
Fn29239(m,0,l10,b,l1,l8,l7)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
g=l8*l9
c=0
if c<g{h=g
}else{h=c
}
d=l7
e=h
f=c
for{if e!=0{i= *_i32(a,uint32(d))
j=i>>31
d=d+4
e=e-1
f=f+(i^j-j)
continue
}
break
break
}
m.G0=b+16
return f
}
func Fn29710(m*base.Module,l0 int32){a:=m.M
var e,h,b,c,d,i,j,f,g,k int32
e=0
if l0==e{}else{h= *_i32(a,uint32(l0)+4)
if h==0{}else{b=12
c=e
for{d= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l0))
if i<=c{break
}
f=d+b
g= *_i32(a,uint32(f))
if g!=0{k= *_i32(a,uint32(g-4))
Fn38023(m,k)
a=m.M
}else{}
*_i32(a,uint32(f))=0
b=b+16
c=c+1
continue
break
}
if d!=0{j= *_i32(a,uint32(d-4))
Fn38023(m,j)
a=m.M
}else{}
*_i64(a,uint32(l0))=0
}
}
return
}
func Fn29774(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,d,e,f,i,b,j,g,c int32
if l0<=12{h=int32(*_u8(a,uint32(l0)+uint32(_consts[126])))
*_u8(a,uint32(l1)+2)=uint8(h)
c=0
}else{d=l0-13
e=6
f=base.I32_div_u_s(d,e)
i=f+1
*_u8(a,uint32(l1)+2)=uint8(i)
b=d-f*e
if l2!=0{j=int32(*_u8(a,uint32(b)+uint32(_consts[127])))
c=j
}else{if uint32(b)<3{g=253
}else{g=254
}
c=g+b
}
}
*_u8(a,uint32(l1)+76)=uint8(c)
return
}
func Fn29942(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var d,a,c,g,h,i,e,f int32
if 0<l1{d=l0
a=l2
for{c= *(*int32)(unsafe.Add(b,uint32(d)))
*(*uint8)(unsafe.Add(b,uint32(a+2)))=uint8(c)
g=int32(uint32(c)>>24)
*(*uint8)(unsafe.Add(b,uint32(a+3)))=uint8(g)
h=int32(uint32(c)>>8)
*(*uint8)(unsafe.Add(b,uint32(a+1)))=uint8(h)
i=int32(uint32(c)>>16)
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(i)
e=4
f=d+e
if uint32(f)<uint32(l0+l1<<2){d=f
a=a+e
continue
}
break
break
}
}else{}
return
}
func Fn29944(m*base.Module,l0 int32,l1 int32,l2 int32){d:=m.M
var c,a,b,f,g,e int32
if 0<l1{c=l0
a=l2
for{b= *(*int32)(unsafe.Add(d,uint32(c)))
f=int32(uint32(b)>>5)&224|int32(uint32(b)>>3)&31
*(*uint8)(unsafe.Add(d,uint32(a+1)))=uint8(f)
g=int32(uint32(b)>>16)&248|int32(uint32(b)>>13)&7
*(*uint8)(unsafe.Add(d,uint32(a)))=uint8(g)
e=c+4
if uint32(e)<uint32(l0+l1<<2){c=e
a=a+2
continue
}
break
break
}
}else{}
return
}
func Fn29995(m*base.Module){a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[128]))
c= *(*int32)(unsafe.Add(a,_consts[129]))
if b!=c{*(*int32)(unsafe.Add(a,_consts[130]))=18952
*(*int32)(unsafe.Add(a,_consts[131]))=18953
*(*int32)(unsafe.Add(a,_consts[132]))=18954
*(*int32)(unsafe.Add(a,_consts[133]))=18955
*(*int32)(unsafe.Add(a,_consts[134]))=18956
*(*int32)(unsafe.Add(a,_consts[129]))=b
}else{}
return
}
func Fn29996(m*base.Module,l0 int32,l1 int32,l2 int32){i:=m.M
var a,b,e,c,d,f,j,g,h int32
if 0<l2{a=l0
b=l1
e=l2
for{c= *(*int32)(unsafe.Add(i,uint32(a)))
d=255
f=16
j=int32(uint32(c&d*6420+int32(uint32(c)>>(uint(f)%32))&d*16839+int32(uint32(c)>>8)&d*33059+1081344)>>(uint(f)%32))
*(*uint8)(unsafe.Add(i,uint32(b)))=uint8(j)
g=1
h=e-g
if h!=0{a=a+4
b=b+g
e=h
continue
}
break
break
}
}else{}
return
}
func Fn30010(m*base.Module,l0 int32)int32{a:=m.M
var K,L,n,N,o,p,c,q,r,s,O,P,d,t,Q,u int32
var e,R,v,w,x,f,y,z,g,S,h,T,U,A,i,V int32
var j int32
var b,k,B,C,D,l,E,F,G,H,I,J int64
if l0==0{goto f
}
K= *_i32(a,uint32(l0)+156)
Fn38023(m,K)
a=m.M
L= *_i32(a,uint32(l0)+160)
Fn38023(m,L)
a=m.M
b=0
*_i64(a,uint32(l0)+52)=b
*_i64(a,uint32(l0)+156)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+32)=b
n=0
*_i32(a,uint32(l0)+40)=n
N= *_i32(a,uint32(l0))
if N==n{goto g
}
y= *_i32(a,uint32(l0)+12)
z=5
g= *_i32(a,uint32(l0)+8)
if g<=0{h=z
goto b
}
if y<=0{h=z
goto b
}
S= *_i32(a,uint32(l0)+4)
switch S{case 0,4:goto c
default:h=4
}
b:T=Fn30144(m,l0,h)
a=m.M
if T!=0{goto c
}
j=0
d:return j
f:return 1
g:o=0
p= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0)+12)
r=base.B2i32(c<=o)|base.B2i32(q<=o)
if r!=0{goto h
}
switch p{case 0,4:goto e
default:s=4
}
i:O=Fn30144(m,l0,s)
a=m.M
if O!=0{goto e
}
f=0
a:return f
e:P= *_i32(a,uint32(l0)+156)
Fn38023(m,P)
a=m.M
k=0
*_i64(a,uint32(l0)+16)=k
d=0
*_i32(a,uint32(l0)+156)=d
*_i64(a,uint32(l0)+24)=k
*_i64(a,uint32(l0)+32)=k
*_i32(a,uint32(l0)+40)=d
B=base.I64_extend_i32_s(c)
C=1
D=int64(uint64(B+C)>>(uint(C)%64))
t=base.I32_wrap_i64(D)
if r|base.B2i32(t<=d)==d{goto j
}
k:Q=Fn30144(m,l0,5)
a=m.M
f=Q
goto a
h:s=5
goto i
l:u=p<<29>>31&c
G=base.I64_extend_i32_s(u)*l
H=l*B
I=1
J=base.I64_extend32_s(D)*(F>>(uint(I)%64))
e=Fn30193(m,G+H+J<<(uint(I)%64),1)
a=m.M
if e==0{goto m
}
*_i32(a,uint32(l0)+40)=u
*_i32(a,uint32(l0)+32)=t
*_i32(a,uint32(l0)+28)=c
*_i32(a,uint32(l0)+156)=e
*_i32(a,uint32(l0)+16)=e
v=e+base.I32_wrap_i64(H)
*_i32(a,uint32(l0)+20)=v
w=base.I32_wrap_i64(J)
x=v+w
*_i32(a,uint32(l0)+24)=x
if G!=0{goto n
}
o:f=1
goto a
j:l=base.I64_extend_i32_s(q)
E=1
F=l+E
if 0<base.I32_wrap_i64(int64(uint64(F)>>(uint(E)%64))){goto l
}
goto k
m:R=Fn30144(m,l0,1)
a=m.M
f=R
goto a
n: *_i32(a,uint32(l0)+36)=w+x
goto o
c:U= *_i32(a,uint32(l0)+160)
Fn38023(m,U)
a=m.M
*_i64(a,uint32(l0)+52)=0
A=0
*_i32(a,uint32(l0)+160)=A
i=Fn30193(m,base.I64_extend_i32_s(y)*base.I64_extend_i32_s(g)+31,4)
a=m.M
if i!=A{*_i32(a,uint32(l0)+56)=g
*_i32(a,uint32(l0)+160)=i
*_i32(a,uint32(l0)+52)=(i+31)& -32
j=1
goto d
}
V=Fn30144(m,l0,1)
a=m.M
j=V
goto d
}
func Fn30053(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,h,b,i,j,k,l,g,n,o,c int32
d=1
if l1==0{c=d
goto a
}
e= *_i32(a,uint32(l0)+24)
f= *_i32(a,uint32(e)+4)
h= *_i32(a,uint32(f)+96)
if h==0{c=d
goto a
}
b= *_i32(a,uint32(l0)+292)
if b<=0{goto b
}
j= *_i32(a,uint32(l0)+296)
k= *_i32(a,uint32(l0)+288)
l=base.I32_div_s((b-k)*l1,b)
g=j+l
c:n=Fn30145(m,f,g,e+368)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
c=n
a:return c
b:i= *_i32(a,uint32(l0)+296)
g=i
goto c
d:return 0
}
func Fn30061(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f,g,h,c,i,j,k,d,l,n,o,p,e,q,r int32
b= *_i32(a,uint32(l0)+36)
f= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=f
g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(g)+48)
c=b+h
i= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c))=i
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(j)+48)
d=c+k
l= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(d))=l
n= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(n)+48)
p= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(d+o))=p
e= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(e)))
r=q&252
*_u8(a,uint32(e))=uint8(r)
return
}
func Fn30101(m*base.Module,l0 int32){a:=m.M
var e,g,f,b,c,d int32
e= *_i32(a,uint32(l0)+12)
if e!=0{g= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(e))=g
}else{}
f=0
*_i32(a,uint32(l0)+20)=f
b= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+12)=l0+8
*_i32(a,uint32(l0)+8)=f
if b!=0{c=b
for{d= *_i32(a,uint32(c))
Fn38023(m,c)
a=m.M
*_i32(a,uint32(l0)+16)=d
if d!=0{c=d
continue
}
break
break
}
}else{}
return
}
func Fn30112(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,t,b,f,c,j,u,k,l,n,o,v,w,g,x,d int32
var p,y,e,q,z,r,s,A,h int32
i=0
t=m.G0
b=t-16
m.G0=b
f=b+4
c= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(f)+4)=c
if c==i{goto a
}
j= *_i32(a,uint32(c)+4)
u= *_i32(a,uint32(c)+8)
k=j
l=j+u<<3
b: *_i32(a,uint32(f)+8)=l
*_i32(a,uint32(f))=k
n= *_i32(a,uint32(b)+4)
if n!=0{goto c
}
d:m.G0=b+16
return
a:k=i
l=0
goto b
c:o=n
e:Fn30111(m,l3,o,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto f
}
w= *_i32(a,uint32(b)+4)
g=w+8
*_i32(a,uint32(b)+4)=g
x= *_i32(a,uint32(b)+12)
if x==g{goto g
}
h=g
h:if h!=0{o=h
goto e
}
goto d
f:return
g:d=b+4
p=0
y= *_i32(a,uint32(d)+4)
e= *_i32(a,uint32(y))
if e==p{goto i
}
q= *_i32(a,uint32(e)+4)
z= *_i32(a,uint32(e)+8)
r=q
s=q+z<<3
j: *_i32(a,uint32(d)+8)=s
*_i32(a,uint32(d))=r
*_i32(a,uint32(d)+4)=e
A= *_i32(a,uint32(b)+4)
h=A
goto h
i:r=p
s=0
goto j
}
func Fn30137(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h int32
if l0!=0{c= *_i32(a,uint32(l0))
if c!=0{b=c
for{d= *_i32(a,uint32(b))
Fn38023(m,b)
a=m.M
if d!=0{b=d
continue
}
break
break
}
}else{}
e=0
*_i32(a,uint32(l0)+20)=e
*_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0))=e
f=8192
g= *_i32(a,uint32(l0)+16)
if g<=f{h=f
}else{h=g
}
*_i32(a,uint32(l0)+16)=h
*_i32(a,uint32(l0)+4)=l0
}else{}
return
}
func Fn30148(m*base.Module,l0 int32)int32{a:=m.M
var l,d,n,o,p,q,r,e,s,b,f,c,g,h,i,j int32
var k int32
l= *_i32(a,uint32(l0)+uint32(_consts[135]))
if 0<l{goto a
}
e=1
b:s= *_i32(a,uint32(l0)+376)
Fn38023(m,s)
a=m.M
*_i32(a,uint32(l0)+380)=0
*_i64(a,uint32(l0)+372)=0
b=l0+344
if b!=0{goto c
}
d:Fn38023(m,l0)
a=m.M
return e
a:d=l0+384
n= *(*int32)(unsafe.Add(a,_consts[136]))
o=m.T0[n].(func(*base.Module,int32)int32)(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
q= *(*int32)(unsafe.Add(a,_consts[137]))
m.T0[q].(func(*base.Module,int32))(m,d)
a=m.M
r=m.ExcPending
if r==0{e=o
goto b
}
e:return 0
c:f= *_i32(a,uint32(b))
if f!=0{goto f
}
g:h=0
*_i32(a,uint32(b)+20)=h
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b))=h
i=8192
j= *_i32(a,uint32(b)+16)
if j<=i{goto h
}
k=j
i: *_i32(a,uint32(b)+16)=k
*_i32(a,uint32(b)+4)=b
goto d
f:c=f
j:g= *_i32(a,uint32(c))
Fn38023(m,c)
a=m.M
if g!=0{c=g
goto j
}
goto g
h:k=i
goto i
}
func Fn30370(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h,i,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+340)
if l1!=0{goto b
}
c: *_i64(a,uint32(b)+60)=0
i= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+56)=i
j= *_i32(a,uint32(l0)+236)
*_i32(a,uint32(b)+68)=j<<1
k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:c= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+20)=4
g= *_i32(a,uint32(c))
m.T0[g].(func(*base.Module,int32))(m,l0)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return
}
func Fn30398(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+436)
*_i32(a,uint32(b)+24)=1
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b))=19254
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+16)
m.T0[g].(func(*base.Module,int32))(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+440)
j= *_i32(a,uint32(i))
m.T0[j].(func(*base.Module,int32))(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+160)=0
l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn30515(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f,g int32
*_i32(a,uint32(l0)+148)=0
b= *_i32(a,uint32(l0)+428)
d= *_i32(a,uint32(l0)+328)
if 2<=d{*_i32(a,uint32(b)+48)=1
}else{c= *_i32(a,uint32(l0)+332)
e= *_i32(a,uint32(l0)+320)
if e!=1{f= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+48)=f
}else{g= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b)+48)=g
}
}
*_i64(a,uint32(b)+40)=0
return
}
func Fn30588(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,c,i,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+432)
if l1==0{goto b
}
c= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+20)=4
i= *_i32(a,uint32(c))
m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
d: *_i64(a,uint32(b)+28)=0
k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l0)+452)
h= *_i32(a,uint32(g)+12)
*_i32(a,uint32(b)+12)=h
goto d
c:return
}
func Fn30655(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,b,f,g,h,i,j,k,c,d,l,n int32
e= *_i32(a,uint32(l0)+324)
b=1
f= *_i32(a,uint32(l3))
g= *_i32(a,uint32(l1)+80)
h= *_i32(a,uint32(g))
i= *_i32(a,uint32(l0)+420)
j= *_i32(a,uint32(i)+124)
if j==8{k= *_i32(a,uint32(l0)+212)
if k==12{c=16
}else{c=1
}
d=c
}else{d=b
}
l=int32(*_i16(a,uint32(l2)))
n=int32(*_u16(a,uint32(e+int32(uint32(h*(d*l)+4)>>2)&32766)+uint32(_consts[52])))
*_u16(a,uint32(f+l4<<(uint(b)%32)))=uint16(n)
return
}
func Fn30752(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,e,g,h,i,f int32
if l0==0{goto a
}
if l1==0{goto b
}
c= *_i32(a,uint32(l0)+16)
if c==0{goto c
}
d=l0+20
b=d
d:e= *_i32(a,uint32(b))
g= *_i32(a,uint32(e))
h= *_i32(a,uint32(g)+8)
i=Fn37990(m,h,l1)
a=m.M
if i==0{goto e
}
f=b+4
if uint32(f)<uint32(d+c<<2){b=f
goto d
}
return 0
a:return 0
b:return 0
c:return 0
e:return e
}
func Fn30842(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,d,e,f,a,g,h,i,j int32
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
f= *(*int32)(unsafe.Add(b,uint32(l0)))
a=f
c:if a==0{goto d
}
g= *(*int32)(unsafe.Add(b,uint32(a)+4))
h=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,a,l2)
b=m.M
i=m.ExcPending
if i!=0{goto e
}
if h==0{a=g
goto c
}
a:j=m.G0
m.G0=j+32
return
b:base.Wasm_trap_unreachable()
for{}
d:goto a
e:return
}
func Fn30972(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,d,h,i,j,c,k,l,n,o int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
b=g-16
m.G0=b
d=Fn30973(m,l0,l1,b+8,b+7)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d!=0{goto b
}
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(i)+128)
c= *_i32(a,uint32(j)+52)
if c==0{goto b
}
k= *_i32(a,uint32(c)+4)
l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32,int32))(m,k,b+8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=b+16
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn30977(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,n,e,c,f,g,d,h,o,p,q,i,b,r int32
var s,t,u,v int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(n)+552)
if e==0{goto b
}
c= *_i32(a,uint32(l0))
if c==0{goto d
}
f= *_i32(a,uint32(c)+16)
if f==0{goto e
}
g=c+20
d=g
f:h= *_i32(a,uint32(d))
o= *_i32(a,uint32(h))
p= *_i32(a,uint32(o)+8)
q=Fn37990(m,p,8657792)
a=m.M
if q==0{goto g
}
i=d+4
if uint32(i)<uint32(g+f<<2){d=i
goto f
}
b=0
a:if b==0{goto b
}
r= *_i32(a,uint32(e)+4)
s=m.T0[r].(func(*base.Module,int32)int32)(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto h
}
u= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(u)+36)=s
b:v=m.G0
m.G0=v+32
return 0
c:base.Wasm_trap_unreachable()
for{}
d:b=0
goto a
e:b=0
goto a
g:b=h
goto a
h:return 0
}
func Fn31035(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,n,o,e,c,f,g,d,h,p,q,r,i,b int32
var s,t,u,v,w int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(n)+760)
e= *_i32(a,uint32(o)+3076)
if e==0{goto b
}
c= *_i32(a,uint32(l0))
if c==0{goto d
}
f= *_i32(a,uint32(c)+16)
if f==0{goto e
}
g=c+20
d=g
f:h= *_i32(a,uint32(d))
p= *_i32(a,uint32(h))
q= *_i32(a,uint32(p)+8)
r=Fn37990(m,q,8657792)
a=m.M
if r==0{goto g
}
i=d+4
if uint32(i)<uint32(g+f<<2){d=i
goto f
}
b=0
a:if b==0{goto b
}
s= *_i32(a,uint32(e)+8)
t=m.T0[s].(func(*base.Module,int32)int32)(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto h
}
v= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(v)+36)=t
b:w=m.G0
m.G0=w+32
return 0
c:base.Wasm_trap_unreachable()
for{}
d:b=0
goto a
e:b=0
goto a
g:b=h
goto a
h:return 0
}
func Fn31088(m*base.Module,l0 int32)int32{a:=m.M
var G,n,q,r,d,f,H,s,I,J,K,t,L,u,j,h int32
var v,w,o,x,y,N,O,b,e,g,P,z,Q,R,S,A int32
var T,B,k,i,C,D,p,E,F,U,V,c,l int32
G= *_i32(a,uint32(l0)+20)
n= *_i32(a,uint32(l0)+16)
if uint32(G)<uint32(n+8){l=161
goto c
}
q= *_i32(a,uint32(l0)+32)
r=3
d= *_i32(a,uint32(n))
f=int32(*_u8(a,uint32(d)))
if f!=255{goto f
}
J=int32(*_u8(a,uint32(d)+3))
K=int32(*_u8(a,uint32(d)+2))
t=8
L=int32(*_u8(a,uint32(d)+1))
u=16
b=((J|(K<<(uint(t)%32)|L<<(uint(u)%32)))<<(uint(t)%32)+32768)>>(uint(u)%32)
a:if b<0{l=r
goto c
}
*_i32(a,uint32(q)+116)=b
e= *_i32(a,uint32(n+4))
g=int32(*_u8(a,uint32(e)))
if g!=255{goto g
}
R=int32(*_u8(a,uint32(e)+3))
S=int32(*_u8(a,uint32(e)+2))
A=8
T=int32(*_u8(a,uint32(e)+1))
B=16
c=((R|(S<<(uint(A)%32)|T<<(uint(B)%32)))<<(uint(A)%32)+32768)>>(uint(B)%32)
b:if c<0{l=r
goto c
}
*_i32(a,uint32(q)+112)=c
l=0
c:return l
h:j=d+1
h= *_i32(a,uint32(l0)+8)
switch f-28{case 0:goto i
case 1:goto j
default:}
if uint32(f)<=246{goto k
}
y=base.B2i32(uint32(h)<uint32(j))|base.B2i32(uint32(d+2)<=uint32(h))
if uint32(f)<=250{goto l
}
if y==0{goto m
}
O=int32(*_u8(a,uint32(j)))
b=64148-(O|f<<8)
goto a
f:if f!=30{goto h
}
H= *_i32(a,uint32(l0)+8)
s=0
I=Fn31085(m,d,H,s,s)
a=m.M
b=I>>16
goto a
j:if uint32(d+5)<=uint32(h){goto d
}
if uint32(h)<uint32(j){goto d
}
b=0
goto a
i:if uint32(d+3)<=uint32(h){goto n
}
if!(uint32(h)<uint32(j)){b=0
goto a
}
n:v=int32(*_u16(a,uint32(d)+1))
w=8
b=base.I32_extend16_s(v<<(uint(w)%32)|int32(uint32(v)>>(uint(w)%32)))
goto a
d:o= *_i32(a,uint32(d)+1)
x=8
b=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(x)%32))^base.I32_rotr(o,x)
goto a
k:b=f-139
goto a
l:if y!=0{N=int32(*_u8(a,uint32(j)))
b=N|f<<8-63124
goto a
}
b=0
goto a
m:b=0
goto a
o:k=e+1
i= *_i32(a,uint32(l0)+8)
switch g-28{case 0:goto p
case 1:goto q
default:}
if uint32(g)<=246{goto r
}
F=base.B2i32(uint32(i)<uint32(k))|base.B2i32(uint32(e+2)<=uint32(i))
if uint32(g)<=250{goto s
}
if F==0{goto t
}
V=int32(*_u8(a,uint32(k)))
c=64148-(V|g<<8)
goto b
g:if g!=30{goto o
}
P= *_i32(a,uint32(l0)+8)
z=0
Q=Fn31085(m,e,P,z,z)
a=m.M
c=Q>>16
goto b
q:if uint32(e+5)<=uint32(i){goto e
}
if uint32(i)<uint32(k){goto e
}
c=0
goto b
p:if uint32(e+3)<=uint32(i){goto u
}
if!(uint32(i)<uint32(k)){c=0
goto b
}
u:C=int32(*_u16(a,uint32(e)+1))
D=8
c=base.I32_extend16_s(C<<(uint(D)%32)|int32(uint32(C)>>(uint(D)%32)))
goto b
e:p= *_i32(a,uint32(e)+1)
E=8
c=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(E)%32))^base.I32_rotr(p,E)
goto b
r:c=g-139
goto b
s:if F!=0{U=int32(*_u8(a,uint32(k)))
c=U|g<<8-63124
goto b
}
c=0
goto b
t:c=0
goto b
}
func Fn31102(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,n,e,c,f,g,d,h,o,p,q,i,b,r int32
var s,t,u,v int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(n)+320)
if e==0{goto b
}
c= *_i32(a,uint32(l0))
if c==0{goto d
}
f= *_i32(a,uint32(c)+16)
if f==0{goto e
}
g=c+20
d=g
f:h= *_i32(a,uint32(d))
o= *_i32(a,uint32(h))
p= *_i32(a,uint32(o)+8)
q=Fn37990(m,p,8657792)
a=m.M
if q==0{goto g
}
i=d+4
if uint32(i)<uint32(g+f<<2){d=i
goto f
}
b=0
a:if b==0{goto b
}
r= *_i32(a,uint32(e)+4)
s=m.T0[r].(func(*base.Module,int32)int32)(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto h
}
u= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(u)+36)=s
b:v=m.G0
m.G0=v+32
return 0
c:base.Wasm_trap_unreachable()
for{}
d:b=0
goto a
e:b=0
goto a
g:b=h
goto a
h:return 0
}
func Fn31129(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var I,J,c,b,d,e,K,k,l,s,n,t,u,f,o,g int32
var h,L,p,q,v,r,w,x int32
var y,i,z,A,B,C,N,D,j,E,F,G,H,O int64
_,_,_=I,K,L
I=Fn31130(m,l0,l1,l2,l3)
a=m.M
J=m.ExcPending
if J!=0{return 0
}
c= *_i32(a,uint32(l0)+300)
b= *_i32(a,uint32(l0)+304)
if c==b{}else{d= *_i32(a,uint32(l3))
if d!=0{e=0
y=base.I64_extend_i32_s(b)
K=base.B2i32(b<e)
if b<e{i=0-y
}else{i=y
}
if i==0{k=2147483647
}else{z=base.I64_extend_i32_s(c)
if c<0{A=0-z
}else{A=z
}
B=base.I64_extend_i32_s(d)
if d<0{C=0-B
}else{C=B
}
N=base.I64_div_u_s(A*C+int64(uint64(i)>>1),i)
k=base.I32_wrap_i64(N)
}
l=0
s=d>>31|1
if c<l{n=l-s
}else{n=s
}
if b<e{t=l-n
}else{t=n
}
if t<0{u=e-k
}else{u=k
}
*_i32(a,uint32(l3))=u
}else{}
f= *_i32(a,uint32(l3)+4)
if f==0{}else{o= *_i32(a,uint32(l0)+300)
g= *_i32(a,uint32(l0)+304)
h=0
D=base.I64_extend_i32_s(g)
L=base.B2i32(g<h)
if g<h{j=0-D
}else{j=D
}
if j==0{p=2147483647
}else{E=base.I64_extend_i32_s(o)
if o<0{F=0-E
}else{F=E
}
G=base.I64_extend_i32_s(f)
if f<0{H=0-G
}else{H=G
}
O=base.I64_div_u_s(F*H+int64(uint64(j)>>1),j)
p=base.I32_wrap_i64(O)
}
q=0
v=f>>31|1
if o<q{r=q-v
}else{r=v
}
if g<h{w=q-r
}else{w=r
}
if w<0{x=h-p
}else{x=p
}
*_i32(a,uint32(l3)+4)=x
}
}
return 0
}
func Fn31205(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,h,b,e,f,g int32
c= *_i32(a,uint32(l1))
if 255<uint32(c+1){goto a
}
h= *_i32(a,uint32(l0)+16)
b=c
b:e=int32(*_u8(a,uint32(h+7+b)))
if e!=0{goto c
}
f=b+1
if uint32(f)<=254{b=f
goto b
}
g=0
*_i32(a,uint32(l1))=g
return g
a:d=0
*_i32(a,uint32(l1))=d
return d
c: *_i32(a,uint32(l1))=b+1
return e
}
func Fn31216(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var P,Q,ay,R,S,k,az,aA,T,t,l,aB,aC,U,aD,u int32
var v,n,w,i,aE,aF,aG,aH,o,V,W,x,X,Y,p,b int32
var Z,y,aI,aJ,z,aa,f,q,A,aK,aL,ab,ac,aM,ad,B int32
var ae,aN,af,ag,g,c,ah,ai,aj,ak,al,am,aO,aP,an,C int32
var ao,D,aQ,aR,d,ap,r,j,aq,ar,aS,h,E,F,G,H int32
var as,I,s,aT,aU,at,au,J,e,av,aV,aW,K,L,N,aw int32
var ax,aX,aY,O int32
P=0
Q= *_i32(a,uint32(l1))
if 65534<uint32(Q){O=P
goto d
}
ay=int32(*_u8(a,uint32(l0)+20))
if ay&1!=0{goto i
}
aO= *_i32(a,uint32(l0)+32)
if aO==Q{goto j
}
aY=Fn31215(m,l0,l1,1)
a=m.M
O=aY
d:return O
i:R=1
S=0
k= *_i32(a,uint32(l0)+16)
az=int32(*_u8(a,uint32(k)+6))
aA=int32(*_u8(a,uint32(k)+7))
T=az<<8|aA
t=int32(uint32(T)>>(uint(R)%32))
if t==S{goto k
}
l= *_i32(a,uint32(l0))
aB= *_i32(a,uint32(l)+524)
aC= *_i32(a,uint32(l)+528)
U=aB+aC
aD= *_i32(a,uint32(l1))
u=T&65534
v=aD+R
n=k+14
w=S
i=k+u+16
l:aE=int32(*_u8(a,uint32(n)))
aF=int32(*_u8(a,uint32(n)+1))
aG=int32(*_u8(a,uint32(i)))
aH=int32(*_u8(a,uint32(i)+1))
o=aG<<8|aH
V=2
W=65535
x=aE<<8|aF
if uint32(o)<uint32(v){goto m
}
X=o
n:Y=i+u
p=Y+u
b=X
o:if uint32(x)<uint32(b){goto a
}
Z=int32(*_u16(a,uint32(Y)))
y=8
aI=int32(*_u8(a,uint32(p)+1))
aJ=int32(*_u8(a,uint32(p)))
z=aI|aJ<<(uint(y)%32)
aa=base.B2i32(o==W)&base.B2i32(x==W)&base.B2i32(uint32(t-1)<=uint32(w))&base.B2i32(z!=0)&base.B2i32(uint32(U)<uint32(z+p+2))
if aa!=0{goto p
}
f=base.I32_extend16_s(Z<<(uint(y)%32)|int32(uint32(Z)>>(uint(y)%32)))
q:if aa!=0{goto r
}
q=z
s:if q!=0{goto t
}
B=b+f
ae=B&65535
aN= *_i32(a,uint32(l)+16)
if uint32(ae)<uint32(aN){g=ae
c=b
goto c
}
af=f+x
if 0<=B{goto e
}
if af<0{goto e
}
ag=0
g=ag
c=ag-f
c:if g!=0{ai=c
aj=g
goto f
}
if uint32(c)<=65534{b=c+1
goto o
}
ak=c
al=0
u: *_i32(a,uint32(l1))=ak
am=al
v:return am
k:am=0
goto v
f:ak=ai
al=aj
goto u
w:ai=b
aj=0
goto f
m:X=v
goto n
a:ah=w+1
if ah!=t{v=b
n=n+V
w=ah
i=i+V
goto l
}
goto w
p:f=1
goto q
r:q=0
goto s
t:if q==65535{goto a
}
A=q+p+(b-o)<<1
if uint32(U)<uint32(A){goto a
}
aK=int32(*_u8(a,uint32(A)+1))
aL=int32(*_u8(a,uint32(A)))
ab=aK|aL<<8
if ab==0{goto x
}
ac=(ab+f)&65535
aM= *_i32(a,uint32(l)+16)
if uint32(ac)<uint32(aM){goto y
}
ad=0
z:g=ad
c=b
goto c
x:g=0
c=b
goto c
y:ad=ac
goto z
e:if 65535<B{goto a
}
if af<65536{goto a
}
g=0
c=65536-f
goto c
j:aP= *_i32(a,uint32(l0)+32)
an=aP+1
C= *_i32(a,uint32(l0)+48)
if uint32(C)<uint32(an){goto A
}
ao=C
B:D= *_i32(a,uint32(l0))
aQ= *_i32(a,uint32(D)+524)
aR= *_i32(a,uint32(D)+528)
d=ao
ap=C
C:r= *_i32(a,uint32(l0)+52)
if uint32(r)<uint32(d){e=d
goto b
}
j= *_i32(a,uint32(l0)+56)
aq= *_i32(a,uint32(l0)+60)
if aq==0{goto D
}
as=aq+(d-ap)<<1
if uint32(aQ+aR)<uint32(as){e=d
goto b
}
I=d
s=as
E:aT=int32(*_u8(a,uint32(s+1)))
aU=int32(*_u8(a,uint32(s)))
at=aT|aU<<8
if at!=0{goto F
}
G:J=I+1
if uint32(J)<=uint32(r){I=J
s=s+2
goto E
}
e=J
b:av=0
aV= *_i32(a,uint32(l0)+44)
aW=Fn31353(m,l0,aV+1)
a=m.M
if av<=aW{goto H
}
K= -1
L=av
g: *_i32(a,uint32(l0)+36)=L
*_i32(a,uint32(l0)+32)=K
ax= *_i32(a,uint32(l0)+36)
if ax==0{O=P
goto d
}
aX= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1))=aX
return ax
A:ao=an
goto B
H:N= *_i32(a,uint32(l0)+48)
if uint32(N)<uint32(e){goto I
}
aw=N
J:d=aw
ap=N
goto C
D:ar=j+r
aS= *_i32(a,uint32(D)+16)
h=d
K:E=h+j
F=E&65535
if uint32(aS)<=uint32(F){goto L
}
if F!=0{K=h
L=F
goto g
}
G=h
h:H=G+1
if uint32(H)<=uint32(r){h=H
goto K
}
e=H
goto b
L:if E<0{goto M
}
N:if 65535<E{e=h
goto b
}
if 65535<ar{G=65536-j
goto h
}
e=h
goto b
M:if 0<=ar{G=0-j
goto h
}
goto N
F:au=(at+j)&65535
if au!=0{K=I
L=au
goto g
}
goto G
I:aw=e
goto J
}
func Fn31342(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,g,c,h,i,j,f,b int32
d=6
if l3==0{b=d
goto a
}
if l4==0{b=d
goto a
}
e=int32(*_u16(a,uint32(l0)+152))
if l2!=0{goto b
}
f=e
c: *_i32(a,uint32(l4))=f
b=0
a:return b
b:if uint32(e)<=uint32(l1){b=142
goto a
}
g= *_i32(a,uint32(l0)+156)
c=g+l1<<4
h= *_i32(a,uint32(c))
*_i32(a,uint32(l2))=h
i= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l3))=i
j= *_i32(a,uint32(c)+12)
f=j
goto c
}
func Fn31411(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,c,b,d,e,f,j,g,k,h int32
i= *_i32(a,uint32(l0)+4)
if i!=0{goto a
}
c= *_i32(a,uint32(l0)+52)
b= *_i32(a,uint32(l0)+16)
if l1!=c+b{goto a
}
d=0
e= *_i32(a,uint32(l0))
f=Fn31423(m,l0+16,l2,d,b,d,e)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if f==0{goto c
}
h=f
d: *_i32(a,uint32(l0)+4)=h
a:return
b:return
c:g=Fn31423(m,l0+52,l2,b,c,0,e)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if g==0{goto a
}
h=g
goto d
}
func Fn31412(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,c,d,e,i,f,j,g int32
h= *_i32(a,uint32(l0)+4)
if h!=0{goto a
}
b= *_i32(a,uint32(l0)+52)
c= *_i32(a,uint32(l0)+16)
if l2!=b+c{goto a
}
d= *_i32(a,uint32(l0))
e=Fn31423(m,l0+16,l3,b,c,l1,d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if e==0{goto c
}
g=e
d: *_i32(a,uint32(l0)+4)=g
a:return
b:return
c:f=Fn31423(m,l0+52,l3,0,b,l1,d)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if f==0{goto a
}
g=f
goto d
}
func Fn31464(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,b,p int32
_=j
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
f=int32(*_u8(a,uint32(l0)+65))
if f==0{goto b
}
g= *_i32(a,uint32(l0)+80)
h=int32(*_u8(a,uint32(l0)+64))
if h==0{goto c
}
d:n=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,l0+84)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
b=n
f:p=m.G0
m.G0=p+32
return b
a:base.Wasm_trap_unreachable()
for{}
b:b=158
goto f
c:i= *_i32(a,uint32(l0)+68)
j=m.T0[i].(func(*base.Module,int32)int32)(m,l0+84)
a=m.M
k=m.ExcPending
if k==0{l=1
*_u8(a,uint32(l0)+64)=uint8(l)
goto d
}
e:return 0
}
func Fn31465(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,c,e,f,g,h,i,b int32
var j,k int64
d=Fn37990(m,l1,8572267)
a=m.M
if d!=0{b=12
}else{c=6
if l3==1{b=c
}else{e= *_i32(a,uint32(l2))
if e==0{b=c
}else{f= *_i32(a,uint32(l2)+4)
if f==0{b=c
}else{g= *_i32(a,uint32(l2)+8)
if g==0{b=c
}else{h= *_i32(a,uint32(l2)+12)
if h==0{b=c
}else{j= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(l0)+76)=j
k= *_i64(a,uint32(l2))
*_i64(a,uint32(l0)+68)=k
i=1
*_u8(a,uint32(l0)+65)=uint8(i)
b=0
}
}
}
}
}
}
return b
}
func Fn31521(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,f,g,h,c,d,e,i,j int32
b= *_i32(a,uint32(l0)+20)
f=int32(*_u8(a,uint32(l0)+68))
if f!=0{g= *_i32(a,uint32(b)+8)
h= *_i32(a,uint32(b)+4)
c=int32(*_u16(a,uint32(b)+2))
d=h+c<<3
*_i32(a,uint32(d))=(l1+l1>>31+32768)& -65536>>16
*_i32(a,uint32(d)+4)=(l2+l2>>31+32768)& -65536>>16
if l3!=0{e=1
}else{e=2
}
*_u8(a,uint32(g+c))=uint8(e)
}else{}
i=int32(*_u16(a,uint32(b)+2))
j=i+1
*_u16(a,uint32(b)+2)=uint16(j)
return
}
func Fn31536(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,d,c,b,g,e int32
f=m.G0
d=16
c=f-d
m.G0=c
b=Fn30728(m,l1,d,c+12)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
e= *_i32(a,uint32(c)+12)
if e==0{*_i32(a,uint32(b)+12)=2
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+4)=l2
*_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=l1
}else{}
m.G0=c+16
return e
}
func Fn31596(m*base.Module,l0 int32){a:=m.M
var b,g,c,d,h,e,f int32
b= *_i32(a,uint32(l0))
if 0<b{goto c
}
if b!=0{goto a
}
b: *_i32(a,uint32(l0)+8)=0
a:return
c:g= *_i32(a,uint32(l0)+12)
c=g+b<<2-4
d=b+1
d:h= *_i32(a,uint32(c))
if h!=0{goto a
}
*_i32(a,uint32(l0))=d-2
e=1
f=d-e
if e<f{c=c-4
d=f
goto d
}
goto b
goto b
}
func Fn31750(m*base.Module,l0 int32,l1 float64)int32{a:=m.M
var c int64
var d int32
var b float64
c=0
*_i64(a,uint32(l0)+40)=c
*_f64(a,uint32(l0))=l1
*_i64(a,uint32(l0)+48)=c
d=0
*_u8(a,uint32(l0)+56)=uint8(d)
*_u8(a,uint32(l0)+56)=uint8(d)
b=math.Float64frombits(uint64(0x7ff8000000000000))
*_f64(a,uint32(l0)+32)=b
*_f64(a,uint32(l0)+24)=b
*_f64(a,uint32(l0)+16)=b
*_f64(a,uint32(l0)+8)=b
return l0
}
func Fn31760(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var d int32
var q,r,s,t,e,f,g,h,i,j,c,b,u,v,k,l float64
var n,w,o,p,x float64
d=l1+16
q= *_f64(a,uint32(l1)+16)
if 9218868437227405312<uint64(base.I64_reinterpret_f64(q)&9223372036854775807){r= *_f64(a,uint32(l1)+8)
if base.B2i32(9218868437227405312<uint64(base.I64_reinterpret_f64(r)&9223372036854775807))==0{s= *_f64(a,uint32(l1)+8)
f=s
}else{t= *_f64(a,uint32(l1))
e=base.F64_div(base.F64_add(t,float64(2.1086676e+14)),float64(8.64e+07))
*_f64(a,uint32(l1)+8)=e
f=e
}
g=base.F64_mul(base.F64_add(f,float64(-2.4478915e+06)),float64(0.017202791632524146))
h=float64(6.283185307179586)
i=float64(-6.283185307179586)
j=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(g,h)),i),g),float64(4.87650757829735)),float64(-4.935239984568769))
c=base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(j,h)),i),j)
*_f64(a,uint32(l1+24))=c
b=c
for{u=Fn37866(m,b)
a=m.M
v=Fn37892(m,b)
a=m.M
k=float64(-0.016713)
l=base.F64_sub(base.F64_add(base.F64_mul(v,k),b),c)
n=base.F64_sub(b,base.F64_div(l,base.F64_add(base.F64_mul(u,k),float64(1))))
if base.F64_gt(base.F64_abs(l),float64(1e-05))!=0{b=n
continue
}
break
break
}
w=Fn37895(m,base.F64_mul(n,float64(0.5)))
a=m.M
o=Fn37860(m,base.F64_mul(w,float64(1.016855026112798)))
a=m.M
p=base.F64_add(base.F64_add(o,o),float64(4.935239984568769))
*_f64(a,uint32(d))=base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(p,float64(6.283185307179586))),float64(-6.283185307179586)),p)
}else{}
x= *_f64(a,uint32(d))
return x
}
func Fn31848(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n,o,p int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25837568
b= *_i32(a,uint32(l0)+76)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+80)
if c!=0{goto f
}
a:n=Fn32061(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p=m.G0
m.G0=p+32
return n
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
func Fn31863(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+80)
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+80)=l1
i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(i)+92)
m.T0[j].(func(*base.Module,int32,int32))(m,l1,1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l)+104)
m.T0[n].(func(*base.Module,int32,int32))(m,l1,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=m.G0
m.G0=p+32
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
func Fn31958(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,d,i,j,e,k,c,f,g,l,n,o int32
_=n
h=m.G0
b=h-16
m.G0=b
d= *_i32(a,uint32(l1)+112)
if d!=0{goto a
}
b: *_i32(a,uint32(b)+12)=25839030
j=8
*_u16(a,uint32(l0)+4)=uint16(j)
*_i32(a,uint32(l0))=26254004
e= *_i32(a,uint32(b+12))
if e==0{goto c
}
c=Fn35766(m,e)
a=m.M
f=int32(*_u16(a,uint32(l0)+4))
if c<=1023{goto d
}
*_i32(a,uint32(l0)+8)=c
g=f| -32
e: *_i32(a,uint32(l0)+16)=e
*_u16(a,uint32(l0)+4)=uint16(g)
*_i32(a,uint32(l0)+12)=c+1
f:l= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=l
g:m.G0=b+16
return
h:n=Fn35514(m,l0,d+380)
a=m.M
o=m.ExcPending
if o!=0{goto i
}
goto g
a:i=int32(*_u8(a,uint32(d)+384))
if i&1==0{goto h
}
goto b
c:k=2
*_u16(a,uint32(l0)+4)=uint16(k)
goto f
d:g=f&31|c<<5
goto e
i:return
}
func Fn31978(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,b,f,d,g int32
e=m.G0
c=e-16
m.G0=c
b= *_i32(a,uint32(l0)+112)
if b==0{goto a
}
f= *_i32(a,uint32(b)+80)
if l1==f{goto a
}
d= *_i32(a,uint32(b)+100)
if d<0{goto b
}
if d<=l1{goto b
}
*_i32(a,uint32(b)+100)=l1
b: *_i32(a,uint32(b)+80)=l1
*_i32(a,uint32(c)+12)=0
Fn31908(m,l0,c+12)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a:m.G0=c+16
return
c:return
}
func Fn31979(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,b,f,d,g int32
e=m.G0
c=e-16
m.G0=c
b= *_i32(a,uint32(l0)+112)
if b==0{goto a
}
f= *_i32(a,uint32(b)+100)
if l1==f{goto a
}
d= *_i32(a,uint32(b)+80)
if d<0{goto b
}
if l1<=d{goto b
}
*_i32(a,uint32(b)+80)=l1
b: *_i32(a,uint32(b)+100)=l1
*_i32(a,uint32(c)+12)=0
Fn31908(m,l0,c+12)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a:m.G0=c+16
return
c:return
}
func Fn31981(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,b,f,d,g int32
e=m.G0
c=e-16
m.G0=c
b= *_i32(a,uint32(l0)+112)
if b==0{goto a
}
f= *_i32(a,uint32(b)+92)
if l1==f{goto a
}
d= *_i32(a,uint32(b)+76)
if d<0{goto b
}
if l1<=d{goto b
}
*_i32(a,uint32(b)+76)=l1
b: *_i32(a,uint32(b)+92)=l1
*_i32(a,uint32(c)+12)=0
Fn31908(m,l0,c+12)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a:m.G0=c+16
return
c:return
}
func Fn32057(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
var k float64
var l int64
_=c
b= *_i32(a,uint32(l0)+20)
if b!=0{goto b
}
e= *_i32(a,uint32(l0)+24)
switch e-1{case 0:goto c
case 1:goto d
default:case 4:goto e
}
*_i32(a,uint32(l2))=27
return
b:c=Fn32396(m,l1,b)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
e:l= *_i64(a,uint32(l0)+8)
Fn32409(m,l1,l)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
d:h= *_i32(a,uint32(l0)+8)
Fn32427(m,l1,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
c:k= *_f64(a,uint32(l0)+8)
Fn32429(m,l1,k)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn32434(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
}
func Fn32064(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,c int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l3))
if g<=0{goto b
}
c=l2
c:m.G0=b+16
return c
a:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b)+4)=4294967295
*_i32(a,uint32(b))=25842244
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+20)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,b,l3)
a=m.M
k=m.ExcPending
if k==0{c=j
goto c
}
return 0
}
func Fn32077(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,c,b,g,d,h,i,j,k,l,e int32
f= *_i32(a,uint32(l2)+8)
c=int32(*_i16(a,uint32(l2)+4))
if c<0{goto b
}
b=c>>5
c:switch b{case 0:e=b
goto d
case 1:goto e
default:}
k=Fn32078(m,l0,l1,l2,0,b,l3,l4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=k
d:return e
e:g= *_i32(a,uint32(l2)+16)
if c&2!=0{goto f
}
d=g
g:h=int32(*_u16(a,uint32(d)))
i=Fn32075(m,l0,l1,h,l3,l4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
b:b=f
goto c
f:d=l2+6
goto g
a:return 0
}
func Fn32095(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,q,r int32
var c int64
d=m.G0
e=m.G4
if d-e<65536{goto d
}
f=m.G0
b=f-32
m.G0=b
g=0
*_u8(a,uint32(b)+24)=uint8(g)
c=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
h=Fn32093(m,l0,b,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto b
}
c:m.G0=b+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
b:j= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(b)+16)
n= *_i32(a,uint32(l1))
o= *_i32(a,uint32(n)+8)
m.T0[o].(func(*base.Module,int32,int32,int32,int32))(m,l1,j,k,l)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn32093(m,l0,b,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto b
}
goto c
goto c
}
func Fn32104(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,c,e,f,g int32
_=f
b=0
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+8)=l1
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0))=25842512
d= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+16)=d
if l1==b{goto a
}
if 0<d{goto a
}
c=Fn34278(m,20)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
if c!=0{goto d
}
c: *_i32(a,uint32(l0)+12)=c
a:return l0
b:return 0
d:f=Fn35894(m,c,l0+16)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
goto c
goto c
}
func Fn32124(m*base.Module,l0 int32,l1 int32,l2 int32)int32{f:=m.M
var b,g,c,d,h,i,e,a int32
b=0
g= *(*int32)(unsafe.Add(f,uint32(l2)))
if b<g{a=b
goto a
}
c=l1&3
d= *(*int32)(unsafe.Add(f,uint32(l0)+244))
if l1<d{goto c
}
if c!=0{goto c
}
h=base.I32_rem_s(l1,int32(400))
i=base.I32_rem_s(l1,int32(100))
if i!=0{goto b
}
if h==0{goto b
}
a=365
a:return a
b:a=366
goto a
c:e=365
if c!=0{a=e
goto a
}
if d<=l1{a=e
goto a
}
goto b
goto b
}
func Fn32126(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var b,c,f,g,d,a,h int32
b=l2&3
c= *(*int32)(unsafe.Add(e,uint32(l0)+244))
if l2<c{goto c
}
if b!=0{goto c
}
f=base.I32_rem_s(l2,int32(400))
g=base.I32_rem_s(l2,int32(100))
if g!=0{goto a
}
if f==0{goto a
}
a=25842996
b:h=int32(*(*int8)(unsafe.Add(e,uint32(a+l1))))
return h
a:a=25842984
goto b
c:d=25842996
if b!=0{a=d
goto b
}
if c<=l2{a=d
goto b
}
goto a
goto a
}
func Fn32148(m*base.Module,l0 int32,l1 int32,l2 int32)int32{j:=m.M
var f,g,b,a,h,c,d,i,e int32
if uint32(l2-22)<=6{if l0&3!=0{a=0
}else{f=base.I32_rem_s(l0,int32(100))
if f!=0{a=12
}else{g=base.I32_rem_s(l0,int32(400))
if g!=0{b=0
}else{b=12
}
a=b
}
}
h=int32(*(*int8)(unsafe.Add(j,uint32(a+l1)+uint32(_consts[138]))))
if h<l2+7{c= -1
}else{c=4
}
return c
}
d=7
i=base.I32_div_s(l2+6,d)
if uint32(l2-29)<uint32(d){e= -1
}else{e=i
}
return e
}
func Fn32217(m*base.Module,l0 int32,l1 int32,l2 int32)int64{i:=m.M
var b,a,c,f,d,g,e,h int64
if uint32(l1-1601)<=4294966994{b=base.I64_extend_i32_s(l1)
a=b*11+3
c=30
if 0<=a{f=base.I64_div_s(a,c)
e=f
}else{d=1
g=base.I64_div_s(a+d,c)
e=g-d
}
return b*354+e-354
}
h=int64(*(*int8)(unsafe.Add(i,uint32(l1)+uint32(_consts[139]))))
return h+base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(l1-1300),float64(354.3672)),float64(460322.05)),float64(0.5)))
}
func Fn32237(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,c,d,g,h,b,e int32
f= *_i32(a,uint32(l2))
if f<=0{goto b
}
c:return 2147483647
b:c= *_i32(a,uint32(l0)+8)
if l1<c{goto a
}
d=l1-c
g= *_i32(a,uint32(l0)+4)
if g<=d{goto a
}
h= *_i32(a,uint32(l0))
b= *_i32(a,uint32(h+d<<2))
if b==0{goto a
}
if b== -2147483391{goto d
}
e=b>>16
e:return e
a: *_i32(a,uint32(l2))=1
goto c
d:e= -1
goto e
}
func Fn32340(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,b,g,h,c,i,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=0
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+92)
c=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l3,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c!=0{goto c
}
d:m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c:j= *_i32(a,uint32(b)+12)
Fn32040(m,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l2)+12)=j
*_i32(a,uint32(l2)+8)=c
*_i32(a,uint32(l2)+24)=4
goto d
}
func Fn32452(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
_,_,_=e,g,j
*_i32(a,uint32(l0))=25855404
b=int32(*_u8(a,uint32(l0)+360))
if b!=0{goto b
}
c:e=Fn32298(m,l0+336)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+240)=25857368
g=Fn35521(m,l0+244)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+220)=25857888
Fn32607(m,l0+224)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn35521(m,l0+28)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return l0
b:c= *_i32(a,uint32(l0)+352)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto c
}
a:return 0
}
func Fn32453(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
_,_,_=e,g,j
*_i32(a,uint32(l0))=25855404
b=int32(*_u8(a,uint32(l0)+360))
if b!=0{goto b
}
c:e=Fn32298(m,l0+336)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+240)=25857368
g=Fn35521(m,l0+244)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+220)=25857888
Fn32607(m,l0+224)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn35521(m,l0+28)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn38023(m,l0)
a=m.M
return
b:c= *_i32(a,uint32(l0)+352)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto c
}
a:return
}
func Fn32471(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var d,a,e,f,g,h,i,j,k int32
var c int64
_=j
d=m.G0
a=d-112
m.G0=a
c= *(*int64)(unsafe.Add(b,uint32(l1)))
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
Fn32465(m,a+24,a+8,l2)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn32466(m,l0,a+24,l2)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+60)))
if g!=0{goto c
}
b:j=Fn32234(m,a+36)
b=m.M
k=m.ExcPending
if k==0{m.G0=a+112
return
}
a:return
c:h= *(*int32)(unsafe.Add(b,uint32(a)+52))
Fn34280(m,h)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn32591(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,W,x,d,e,k,X,y,Y,z,A,B,Z,C,D int32
var aa,E,ab,F,l,n,G,o,p,ac,ad,ae,af,i,H,I int32
var q,J,f,g,r,ag,K,ah,L,N,O,ai,P,Q,aj,R int32
var ak,S,s,t,T,u,v,al,am,an,ao,j,U,V,w,ap int32
var aq,ar,as,h int32
c=0
b=Fn15043(m,l1,25857320,25857476,c)
a=m.M
W=m.ExcPending
if W!=0{goto f
}
if b==0{h=c
goto a
}
x=4
d=l0+x
e=b+x
k= *_i32(a,uint32(d)+128)
X= *_i32(a,uint32(e)+128)
if k!=X{goto b
}
if k<=0{q=1
goto d
}
y= *_i32(a,uint32(e)+124)
Y= *_i32(a,uint32(e)+4)
z=int32(*_u8(a,uint32(e)))
if z!=0{goto g
}
A=b+8
h:B= *_i32(a,uint32(d)+124)
Z= *_i32(a,uint32(d)+4)
C=int32(*_u8(a,uint32(d)))
if C!=0{goto i
}
D=l0+8
j:aa= *_i32(a,uint32(e)+84)
if z!=0{goto k
}
E=b+88
l:ab= *_i32(a,uint32(d)+84)
if C!=0{goto m
}
F=l0+88
n:l=F+B
n=E+y
G=k
o=y<<1+A
p=B<<1+D
o:ac=int32(*_u16(a,uint32(p)))
ad=int32(*_u16(a,uint32(o)))
if ac!=ad{goto b
}
ae=int32(*_u8(a,uint32(l)))
af=int32(*_u8(a,uint32(n)))
if ae!=af{goto b
}
i=1
H=2
I=G-i
if I!=0{l=l+i
n=n+i
G=I
o=o+H
p=p+H
goto o
}
q=i
d:if q==0{h=c
goto a
}
J=136
f=l0+J
g=b+J
r= *_i32(a,uint32(f)+128)
ag= *_i32(a,uint32(g)+128)
if r!=ag{goto c
}
if r<=0{w=1
goto e
}
K= *_i32(a,uint32(g)+124)
ah= *_i32(a,uint32(g)+4)
L=int32(*_u8(a,uint32(g)))
if L!=0{goto p
}
N=b+140
q:O= *_i32(a,uint32(f)+124)
ai= *_i32(a,uint32(f)+4)
P=int32(*_u8(a,uint32(f)))
if P!=0{goto r
}
Q=l0+140
s:aj= *_i32(a,uint32(g)+84)
if L!=0{goto t
}
R=b+220
u:ak= *_i32(a,uint32(f)+84)
if P!=0{goto v
}
S=l0+220
w:s=S+O
t=R+K
T=r
u=K<<1+N
v=O<<1+Q
x:al=int32(*_u16(a,uint32(v)))
am=int32(*_u16(a,uint32(u)))
if al!=am{goto c
}
an=int32(*_u8(a,uint32(s)))
ao=int32(*_u8(a,uint32(t)))
if an!=ao{goto c
}
j=1
U=2
V=T-j
if V!=0{s=s+j
t=t+j
T=V
u=u+U
v=v+U
goto x
}
w=j
e:if w==0{h=c
goto a
}
ap=int32(*_u8(a,uint32(l0)+268))
aq=int32(*_u8(a,uint32(b)+268))
if ap!=aq{h=c
goto a
}
ar=int32(*_u8(a,uint32(l0)+269))
as=int32(*_u8(a,uint32(b)+269))
h=base.B2i32(ar==as)
a:return h
f:return 0
b:q=0
goto d
g:A=Y
goto h
i:D=Z
goto j
k:E=aa
goto l
m:F=ab
goto n
c:w=0
goto e
p:N=ah
goto q
r:Q=ai
goto s
t:R=aj
goto u
v:S=ak
goto w
}
func Fn32603(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,c,h,i,j int32
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(l0)+4)=0
e= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=e
f= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=f
g= *_i32(a,uint32(l1)+4)
if g!=0{goto c
}
d:m.G0=b+16
return l0
c: *_i32(a,uint32(b)+12)=0
c=Fn34278(m,88)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c!=0{goto e
}
b: *_i32(a,uint32(l0)+4)=c
goto d
a:return 0
e:i= *_i32(a,uint32(l1)+4)
Fn32750(m,c,i,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn32612(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,i,b,d,j,k,l,e,n,c,o,p,q,r,s int32
var t,u,v,f,w int32
_=v
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
b=i-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(d))
k= *_i32(a,uint32(j)+8)
m.T0[k].(func(*base.Module,int32,int32,int32,int32))(m,d,l1,l2,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e= *_i32(a,uint32(l0)+4)
n=m.G0
c=n-16
m.G0=c
o= *_i32(a,uint32(l1)+12)
if o==0{goto b
}
p= *_i32(a,uint32(l1)+8)
q=Fn34595(m,p,e,l1+8)
a=m.M
r= *_i32(a,uint32(l1)+32)
s=Fn34595(m,r,e,l1+32)
a=m.M
if(q|s)&255!=0{goto b
}
t= *_i32(a,uint32(l1)+8)
u= *_i32(a,uint32(l1)+12)
v=Fn34595(m,t,u,c+12)
a=m.M
b:m.G0=c+16
f= *_i32(a,uint32(l0)+8)
if f!=0{goto e
}
c:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e: *_i32(a,uint32(b)+12)=0
Fn32408(m,l1,f,b+12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
goto c
}
func Fn32638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+8)
m.T0[g].(func(*base.Module,int32,int32,int32,int32))(m,b,l1,l2,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn32696(m,l2+96,l1,l3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l2)+184)
if j==0{goto d
}
b:l=m.G0
m.G0=l+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:Fn32639(m,l0,l2,l1,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn32643(m*base.Module,l0 int32)int32{a:=m.M
var e,h,c,i,j,b,d,k,f,l,n,o,g,p,q,r int32
e=0
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(c)+12)=e
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(l0)+24)
b= *_i32(a,uint32(l0)+252)
switch j{case 0,3:goto e
case 1,4:goto f
case 2:f=e
goto c
case 5,6:goto g
case 7,8:goto h
default:}
a:base.Wasm_trap_unreachable()
for{}
i:l=int32(*_u8(a,uint32(l0)+29))
n= *_i32(a,uint32(l0)+256)
o=int32(*_u8(a,uint32(l0)+28))
g=l0+264
Fn32683(m,i,1,f,l,n,o,0,g)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
q=Fn32358(m,g,l0+8,c+12)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
m.G0=c+16
return q
c:goto i
b:k=int32(*_u8(a,uint32(d+b)))
f=k
goto c
h:if 4<=uint32(b){goto a
}
d=25859088
goto b
g:if 4<=uint32(b){goto a
}
d=25859084
goto b
f:if 4<=uint32(b){goto a
}
d=25859080
goto b
e:if 4<=uint32(b){goto a
}
d=25859076
goto b
d:return 0
}
func Fn32644(m*base.Module,l0 int32)int32{a:=m.M
var e,h,c,i,j,b,d,k,f,l,n,o,g,p,q,r int32
e=0
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(c)+12)=e
i= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(l0)+248)
switch j{case 0,3:goto e
case 1,4:goto f
case 2:f=e
goto c
case 5,6:goto g
case 7,8:goto h
default:}
a:base.Wasm_trap_unreachable()
for{}
i:l=int32(*_u8(a,uint32(l0)+25))
n= *_i32(a,uint32(l0)+252)
o=int32(*_u8(a,uint32(l0)+24))
g=l0+260
Fn32683(m,i,1,f,l,n,o,0,g)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
q=Fn32358(m,g,l0+4,c+12)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
m.G0=c+16
return q
c:goto i
b:k=int32(*_u8(a,uint32(d+b)))
f=k
goto c
h:if 4<=uint32(b){goto a
}
d=25859088
goto b
g:if 4<=uint32(b){goto a
}
d=25859084
goto b
f:if 4<=uint32(b){goto a
}
d=25859080
goto b
e:if 4<=uint32(b){goto a
}
d=25859076
goto b
d:return 0
}
func Fn32660(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
_,_,_,_,_,_,_,_=b,d,f,h,j,l,o,q
*_i32(a,uint32(l0))=25858780
b=Fn32574(m,l0+144)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn32574(m,l0+124)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn32574(m,l0+104)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn32574(m,l0+84)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn32574(m,l0- -64)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn32574(m,l0+44)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn32574(m,l0+24)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn32574(m,l0+4)
a=m.M
r=m.ExcPending
if r==0{return l0
}
a:return 0
}
func Fn32661(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s int32
_,_,_,_,_,_,_,_=b,d,f,h,j,l,o,q
*_i32(a,uint32(l0))=25858780
b=Fn32574(m,l0+144)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn32574(m,l0+124)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn32574(m,l0+104)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn32574(m,l0+84)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn32574(m,l0- -64)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn32574(m,l0+44)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn32574(m,l0+24)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn32574(m,l0+4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn33742(m,l0)
a=m.M
s=m.ExcPending
if s==0{return
}
a:return
}
func Fn32716(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,d,i int32
if l0==l1{goto a
}
e= *_i32(a,uint32(l0))
switch e-1{case 0,1:goto c
default:}
b:c= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=c
d=1
if uint32(d)<uint32(c-d){goto a
}
i= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=i
*_i32(a,uint32(l1)+4)=0
a:return
c:b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto b
}
return
}
func Fn32829(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,i,j,k,c,l,n,o,p,d,q int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+16)
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
if j==0{goto a
}
d=1
b:q=m.G0
m.G0=q+32
return d
c:base.Wasm_trap_unreachable()
for{}
a:c= *_i32(a,uint32(l0)+8)
if c==0{goto e
}
l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+16)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
p=m.ExcPending
if p==0{d=o
goto b
}
d:return 0
e:d=0
goto b
}
func Fn32875(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c,d,g,h,i,j,k int32
_=j
e=2
*_u16(a,uint32(l0)+8)=uint16(e)
*_i32(a,uint32(l0)+4)=26254004
*_i32(a,uint32(l0))=25864188
b=Fn34834(m,13)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+68)=b
c=l0+4
d=l1+196
g=Fn35426(m,b,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto c
}
j=Fn35527(m,c,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b: *_i32(a,uint32(l0))=25864500
return l0
a:return 0
c:Fn35503(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn32878(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c,d,g,h,i,j,k int32
_=j
e=2
*_u16(a,uint32(l0)+8)=uint16(e)
*_i32(a,uint32(l0)+4)=26254004
*_i32(a,uint32(l0))=25864188
b=Fn34834(m,14)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+68)=b
c=l0+4
d=l1+772
g=Fn35426(m,b,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto c
}
j=Fn35527(m,c,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b: *_i32(a,uint32(l0))=25864544
return l0
a:return 0
c:Fn35503(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn32900(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
_,_,_,_=f,h,j,l
b= *_i32(a,uint32(l0)+520)
*_i32(a,uint32(l0)+520)=0
if b!=0{goto b
}
c:p=Fn3277(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return p
b:c=int32(*_u8(a,uint32(b)+1488))
if c!=0{goto d
}
e:f=Fn32446(m,b+1016)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn34827(m,b+948)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn32446(m,b+472)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn32446(m,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn33742(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
d:d= *_i32(a,uint32(b)+1480)
Fn34280(m,d)
a=m.M
e=m.ExcPending
if e==0{goto e
}
a:return 0
}
func Fn33123(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25874328
b= *_i32(a,uint32(l0)+16)
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+16)=0
c= *_i32(a,uint32(l0)+28)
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
func Fn33126(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25874344
b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+4)=0
c= *_i32(a,uint32(l0)+8)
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
func Fn33150(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,b int32
c= *_i32(a,uint32(l3))
if c<=0{goto a
}
b:return
a:d= *_i32(a,uint32(l0)+16)
b=d& -61441
switch l1+1{case 0:goto c
case 1,2,3,4,16:goto d
default:}
*_i32(a,uint32(l3))=1
goto b
c: *_i32(a,uint32(l0)+16)=b|l2&61440
return
d: *_i32(a,uint32(l0)+16)=b|l1<<12
return
}
func Fn33175(m*base.Module,l0 int32)int32{a:=m.M
var B,C,l,n,b,g,D,E,F,G,H,I,J,K,L,N int32
var o,O,P,p,q,c,h,Q,R,S,T,U,V,W,X,Y int32
var Z,r,aa,ab,s,t,d,i,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,al,u,am,an,v,w,e,j,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,x,ay,az,y,z,f,k,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,A,aK int32
if l0==0{goto f
}
B=int32(*(*uint8)(unsafe.Add(a,_consts[140])))
C=int32(*_u8(a,uint32(l0)))
if C!=0{goto g
}
K=B
h:if K&255!=0{goto i
}
L=0
j:N=L
k:o=N
a:if o==0{goto l
}
if l0==0{goto m
}
O=int32(*(*uint8)(unsafe.Add(a,_consts[141])))
P=int32(*_u8(a,uint32(l0)))
if P!=0{goto n
}
X=O
o:if X&255!=0{goto p
}
Y=0
q:Z=Y
r:r=Z
b:if r==0{goto s
}
if l0==0{goto t
}
aa=int32(*(*uint8)(unsafe.Add(a,_consts[142])))
ab=int32(*_u8(a,uint32(l0)))
if ab!=0{goto u
}
aj=aa
v:if aj&255!=0{goto w
}
ak=0
x:al=ak
y:u=al
c:if u==0{goto z
}
if l0==0{goto A
}
am=int32(*(*uint8)(unsafe.Add(a,_consts[143])))
an=int32(*_u8(a,uint32(l0)))
if an!=0{goto B
}
av=am
C:if av&255!=0{goto D
}
aw=0
E:ax=aw
F:x=ax
d:if x==0{goto G
}
if l0==0{goto H
}
ay=int32(*(*uint8)(unsafe.Add(a,_consts[144])))
az=int32(*_u8(a,uint32(l0)))
if az!=0{goto I
}
aH=ay
J:if aH&255!=0{goto K
}
aI=0
L:aJ=aI
M:A=aJ
e:if A!=0{goto N
}
aK=4100
O:return aK
f:o= -1
goto a
g:l=l0+1
n=8995087
b=B
g=C
P:if b&255==0{goto Q
}
if uint32((g-65)&255)<26{goto R
}
D=g
S:E=255
if uint32((b-65)&E)<26{goto T
}
F=b
U:G=D&E-F&255
if G!=0{N=G
goto k
}
H=int32(*_u8(a,uint32(n)))
I=int32(*_u8(a,uint32(l)))
J=1
if I!=0{l=l+J
n=n+J
b=H
g=I
goto P
}
K=H
goto h
Q:o=1
goto a
R:D=g|32
goto S
T:F=b|32
goto U
i:L= -1
goto j
l:return 4096
m:r= -1
goto b
n:p=l0+1
q=8517871
c=O
h=P
V:if c&255==0{goto W
}
if uint32((h-65)&255)<26{goto X
}
Q=h
Y:R=255
if uint32((c-65)&R)<26{goto Z
}
S=c
aa:T=Q&R-S&255
if T!=0{Z=T
goto r
}
U=int32(*_u8(a,uint32(q)))
V=int32(*_u8(a,uint32(p)))
W=1
if V!=0{p=p+W
q=q+W
c=U
h=V
goto V
}
X=U
goto o
W:r=1
goto b
X:Q=h|32
goto Y
Z:S=c|32
goto aa
p:Y= -1
goto q
s:return 4097
t:u= -1
goto c
u:s=l0+1
t=8788360
d=aa
i=ab
ab:if d&255==0{goto ac
}
if uint32((i-65)&255)<26{goto ad
}
ac=i
ae:ad=255
if uint32((d-65)&ad)<26{goto af
}
ae=d
ag:af=ac&ad-ae&255
if af!=0{al=af
goto y
}
ag=int32(*_u8(a,uint32(t)))
ah=int32(*_u8(a,uint32(s)))
ai=1
if ah!=0{s=s+ai
t=t+ai
d=ag
i=ah
goto ab
}
aj=ag
goto v
ac:u=1
goto c
ad:ac=i|32
goto ae
af:ae=d|32
goto ag
w:ak= -1
goto x
z:return 4098
A:x= -1
goto d
B:v=l0+1
w=8420286
e=am
j=an
ah:if e&255==0{goto ai
}
if uint32((j-65)&255)<26{goto aj
}
ao=j
ak:ap=255
if uint32((e-65)&ap)<26{goto al
}
aq=e
am:ar=ao&ap-aq&255
if ar!=0{ax=ar
goto F
}
as=int32(*_u8(a,uint32(w)))
at=int32(*_u8(a,uint32(v)))
au=1
if at!=0{v=v+au
w=w+au
e=as
j=at
goto ah
}
av=as
goto C
ai:x=1
goto d
aj:ao=j|32
goto ak
al:aq=e|32
goto am
D:aw= -1
goto E
G:return 4099
H:A= -1
goto e
I:y=l0+1
z=8501533
f=ay
k=az
an:if f&255==0{goto ao
}
if uint32((k-65)&255)<26{goto ap
}
aA=k
aq:aB=255
if uint32((f-65)&aB)<26{goto ar
}
aC=f
as:aD=aA&aB-aC&255
if aD!=0{aJ=aD
goto M
}
aE=int32(*_u8(a,uint32(z)))
aF=int32(*_u8(a,uint32(y)))
aG=1
if aF!=0{y=y+aG
z=z+aG
f=aE
k=aF
goto an
}
aH=aE
goto J
ao:A=1
goto e
ap:aA=k|32
goto aq
ar:aC=f|32
goto as
K:aI= -1
goto L
N:aK= -1
goto O
}
func Fn33252(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
_,_,_=i,k,n
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25879396
b= *_i32(a,uint32(l0)+36)
if b!=0{goto c
}
d:i=Fn35905(m,l0+472)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35896(m,l0+452)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35414(m,l0+44)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=m.G0
m.G0=p+32
return l0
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
func Fn33359(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,b,f,g,h,i,j,k,d,l,n int32
e=l1
c= *_i32(a,uint32(l0)+16)
if 0<c{goto a
}
b= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+8)
if f<=b{goto b
}
d=b
c:l= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(d+l))=uint8(e)
d:n= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=n+1
return
a: *_i32(a,uint32(l0)+16)=c-1
return
b:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+24)
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,b)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
if i==0{goto d
}
k= *_i32(a,uint32(l0)+12)
d=k
goto c
e:return
}
func Fn33365(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,c,d,h,e,i int32
var j int64
_=f
*_i32(a,uint32(l0))=25877792
*_i32(a,uint32(l0))=25880872
*_i32(a,uint32(l0)+16)=l1
b= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l0)+12)=b
j= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+4)=j
f=Fn34402(m,l0+20,l1+16)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
c=0
*_u8(a,uint32(l0)+60)=uint8(c)
*_i32(a,uint32(l0)+56)=c
d= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=h+1
e= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=i+1
return l0
}
func Fn33457(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b int32
c=0
switch l2{case 0:goto c
case 1:goto d
default:b=c
}
a:return b
b:f=int32(*_u8(a,uint32(e+l3)))
g= *_i32(a,uint32(l0+f))
*_i32(a,uint32(l1))=g
h=int32(*_u8(a,uint32(l3+d)))
i= *_i32(a,uint32(l0+h))
b=i
goto a
d:if 3<uint32(l3){b=c
goto a
}
d=25883556
e=25883552
goto b
c:if 4<=uint32(l3){b=c
goto a
}
d=25883548
e=25883544
goto b
}
func Fn33458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b int32
c=0
switch l2{case 0:goto c
case 1:goto d
default:b=c
}
a:return b
b:f=int32(*_u8(a,uint32(e+l3)))
g= *_i32(a,uint32(l0+f))
*_i32(a,uint32(l1))=g
h=int32(*_u8(a,uint32(l3+d)))
i= *_i32(a,uint32(l0+h))
b=i
goto a
d:if 3<uint32(l3){b=c
goto a
}
d=25883572
e=25883568
goto b
c:if 4<=uint32(l3){b=c
goto a
}
d=25883564
e=25883560
goto b
}
func Fn33587(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,b,w int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+32)
h=m.T0[g].(func(*base.Module,int32)int32)(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(j)+32)
l=m.T0[k].(func(*base.Module,int32)int32)(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if h==l{goto c
}
b=0
d:w=m.G0
m.G0=w+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+36)
q=m.T0[p].(func(*base.Module,int32)int32)(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1))
t= *_i32(a,uint32(s)+36)
u=m.T0[t].(func(*base.Module,int32)int32)(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=base.B2i32(q==u)
goto d
}
func Fn33619(m*base.Module,l0 int32)int32{a:=m.M
var i,c,b,j,e,k,d,f,g,l,n,o,p,q,r,s int32
var h int32
_=o
i=m.G0
c=i-80
m.G0=c
if l0==0{goto b
}
r=Fn34204(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=r
c:m.G0=c+80
return h
b: *_i32(a,uint32(c)+12)=25885872
b=c+16
j=8
*_u16(a,uint32(b)+4)=uint16(j)
*_i32(a,uint32(b))=26254004
e= *_i32(a,uint32(c+12))
if e==0{goto d
}
d=Fn35766(m,e)
a=m.M
f=int32(*_u16(a,uint32(b)+4))
if d<=1023{goto e
}
*_i32(a,uint32(b)+8)=d
g=f| -32
f: *_i32(a,uint32(b)+16)=e
*_u16(a,uint32(b)+4)=uint16(g)
*_i32(a,uint32(b)+12)=d+1
g:l=Fn33567(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn35521(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=q
h=l
goto c
d:k=2
*_u16(a,uint32(b)+4)=uint16(k)
goto g
e:g=f&31|d<<5
goto f
a:return 0
}
func Fn33621(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,g,h,c,d,i,j,k,l,e,n,o,p,q,r int32
var s int32
_,_=p,r
f=m.G0
b=f-128
m.G0=b
g=Fn33682(m,l1,l2,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto c
}
d:m.G0=b+128
return l3
a:return 0
c:c=b- -64
d=0
*_u16(a,uint32(b)+4)=uint16(d)
*_i32(a,uint32(b))=26254004
if c==d{goto e
}
j=0
*_i32(a,uint32(b)+16)=c
*_u16(a,uint32(b)+4)=uint16(j)
*_i32(a,uint32(b)+12)=32
f:k=Fn33683(m,l1,l2,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto g
}
b:r=Fn35521(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto d
e:i=2
*_u16(a,uint32(b)+4)=uint16(i)
goto f
g:e= *_i32(a,uint32(l0)+116)
n= *_i32(a,uint32(e))
o= *_i32(a,uint32(n)+32)
p=m.T0[o].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,b,l0+112,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn33637(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,e,f,g,c,h,i,j,k int32
b= *_i32(a,uint32(l1)+4)
if b==0{goto b
}
f= *_i32(a,uint32(l0))
Fn33742(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=Fn34278(m,b+1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0))=c
if c!=0{goto c
}
d:return
b:d= *_i32(a,uint32(l0))
Fn33742(m,d)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0))=0
return
}
a:return
c:if b!=0{goto e
}
f:j= *_i32(a,uint32(l0))
k=0
*_u8(a,uint32(j+b))=uint8(k)
goto d
e:i= *_i32(a,uint32(l1))
base.MemoryCopy(m,c,i,b)
goto f
}
func Fn33727(m*base.Module,l0 int32)int32{a:=m.M
var d,h,b,i,c,e,j,k,f,l,n,g,o int32
*_i32(a,uint32(l0))=25886808
d= *_i32(a,uint32(l0)+4)
if d!=0{goto b
}
c:b= *_i32(a,uint32(l0)+8)
if b!=0{goto d
}
e:return l0
b:Fn34280(m,d)
a=m.M
h=m.ExcPending
if h==0{goto c
}
a:return 0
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
func Fn33826(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,c,h,b,i,d,j,k,l,n int32
_=k
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
c= *_i32(a,uint32(l0)+376)
h= *_i32(a,uint32(c)+44)
b=m.T0[h].(func(*base.Module,int32)int32)(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b<0{goto b
}
if b&-1024==56320{goto b
}
d= *_i32(a,uint32(l0)+376)
j= *_i32(a,uint32(d)+48)
k=m.T0[j].(func(*base.Module,int32)int32)(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:n=m.G0
m.G0=n+32
return b&65535
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn33883(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,c,e,f,g,h,b,i int32
if l0==0{goto a
}
d= *_i32(a,uint32(l2))
if 0<d{goto a
}
c= *_i32(a,uint32(l0))
if 0<=l1{goto b
}
c: *_i32(a,uint32(l2))=8
b=c
d:i=0
*_u8(a,uint32(b)+29)=uint8(i)
*_i64(a,uint32(b)+20)=4294967295
a:return
e:f= *_i32(a,uint32(l0)+3120)
Fn33879(m,f,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto f
}
h= *_i32(a,uint32(l0))
b=h
goto d
b:e= *_i32(a,uint32(c)+4)
if l1<=e{goto e
}
goto c
f:return
}
func Fn33890(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var g,d,e,a,f,b int32
if l1<=0{return-1
}
g= *(*int32)(unsafe.Add(c,uint32(l0)))
d=1
e=g+l1<<(uint(d)%32)
a=int32(*(*uint16)(unsafe.Add(c,uint32(e-2))))
if l1==d{b=a
}else{if a&64512!=56320{b=a
}else{f=int32(*(*uint16)(unsafe.Add(c,uint32(e-4))))
if f&64512!=55296{b=a
}else{b=a+f<<10-56613888
}
}
}
return b
}
func Fn33922(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,c,d,e,h,i,f,j,k int32
b= *_i32(a,uint32(l0)+380)
g= *_i32(a,uint32(l0)+384)
if b==g{*_i32(a,uint32(l1))= -1
return 192
}
c=int32(*_u16(a,uint32(b)))
*_i32(a,uint32(l1))=c
d=2
*_i32(a,uint32(l0)+380)=b+d
e= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(e)+8)
i= *_i32(a,uint32(e))
f=4
j=int32(*_u16(a,uint32(i+int32(uint32(c)>>(uint(f)%32))&4094)))
k= *_i32(a,uint32(h+j<<(uint(f)%32)+c&31<<(uint(d)%32)))
return k
}
func Fn33948(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var w,i,l,a,f,x,j,g,d,n,o,y,k,e,p,q int32
var z,r,s,A,h,b,t,u,v int32
if l1<=0{goto c
}
w= *(*int32)(unsafe.Add(c,uint32(l0)+380))
i=w
l=l1+1
e:if i<=0{goto c
}
a=i-1
*(*int32)(unsafe.Add(c,uint32(l0)+380))=a
f= *(*int32)(unsafe.Add(c,uint32(l0)+376))
x=int32(*(*int8)(unsafe.Add(c,uint32(f+a))))
if x<= -65{goto f
}
t=a
g:u=1
v=l-u
if u<v{i=t
l=v
goto e
}
c:return
f:if a<=0{b=a
goto a
}
j=int32(*(*int8)(unsafe.Add(c,uint32(f+a))))
if-65<j{b=a
goto a
}
g=a-1
d=int32(*(*uint8)(unsafe.Add(c,uint32(f+g))))
if uint32((d+62)&255)<=50{goto h
}
if g<=0{b=a
goto a
}
if-65<base.I32_extend8_s(d){b=a
goto a
}
k=a-2
e=int32(*(*uint8)(unsafe.Add(c,uint32(f+k))))
if uint32((e+32)&255)<=20{goto i
}
if k<=0{b=a
goto a
}
if-65<base.I32_extend8_s(e){b=a
goto a
}
p=a-3
q=int32(*(*uint8)(unsafe.Add(c,uint32(f+p))))
if 4<uint32((q+16)&255){b=a
goto a
}
z=int32(*(*uint8)(unsafe.Add(c,uint32(int32(uint32(e)>>4))+uint32(_consts[145]))))
if int32(uint32(z)>>(uint(q&7)%32))&1!=0{h=p
goto b
}
b=a
a: *(*int32)(unsafe.Add(c,uint32(l0)+380))=b
t=b
goto g
b:b=h
goto a
h:if uint32(d)<224{h=g
goto b
}
if uint32(d)<=239{goto j
}
n=int32(uint32(j&240)>>4)+26275337
o=d&7
k:y=int32(*(*uint8)(unsafe.Add(c,uint32(n))))
if int32(uint32(y)>>(uint(o)%32))&1!=0{h=g
goto b
}
b=a
goto a
j:n=d&15+9432376
o=int32(uint32(j&224)>>5)
goto k
d:A=int32(*(*uint8)(unsafe.Add(c,uint32(r))))
if int32(uint32(A)>>(uint(s)%32))&1==0{b=a
goto a
}
h=k
goto b
l:r=int32(uint32(d)>>4)+26275337
s=e&7
goto d
i:if 239<uint32(e){goto l
}
r=e&15+9432376
s=int32(uint32(d)>>5)
goto d
}
func Fn34003(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,f,g,h,i,j int32
_=f
b=Fn34278(m,84)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
c:return b
a:return 0
b:e=2
*_u16(a,uint32(b)+12)=uint16(e)
*_i32(a,uint32(b)+4)=25890396
*_i32(a,uint32(b))=25890348
*_i32(a,uint32(b)+8)=26254004
c=8
f=Fn35527(m,b+c,l0+c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+72)=h
i= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(b)+80)=i
j=int32(*_u16(a,uint32(l0)+76))
*_u16(a,uint32(b)+76)=uint16(j)
goto c
}
func Fn34141(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
_,_=i,k
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25893180
b= *_i32(a,uint32(l0)+216)
if b!=0{goto c
}
d:i=Fn35521(m,l0+140)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35521(m,l0+76)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn34167(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=m.G0
m.G0=p+32
return n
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
func Fn34142(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q int32
_,_=i,k
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25893180
b= *_i32(a,uint32(l0)+216)
if b!=0{goto c
}
d:i=Fn35521(m,l0+140)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35521(m,l0+76)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn34167(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn33742(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=m.G0
m.G0=q+32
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
func Fn34149(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,b,g,h int32
var i,j int64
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
b=Fn34278(m,20)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e: *_i32(a,uint32(d)+76)=b
goto c
d:h= *(*int32)(unsafe.Add(a,_consts[146]))
*_i32(a,uint32(b)+16)=h
i= *(*int64)(unsafe.Add(a,_consts[147]))
*_i64(a,uint32(b)+8)=i
j= *(*int64)(unsafe.Add(a,_consts[148]))
*_i64(a,uint32(b))=j
goto e
}
func Fn34150(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,b,g,h int32
var i,j int64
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
b=Fn34278(m,18)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e: *_i32(a,uint32(d)+76)=b
goto c
d:h=int32(*(*uint16)(unsafe.Add(a,_consts[149])))
*_u16(a,uint32(b)+16)=uint16(h)
i= *(*int64)(unsafe.Add(a,_consts[150]))
*_i64(a,uint32(b)+8)=i
j= *(*int64)(unsafe.Add(a,_consts[151]))
*_i64(a,uint32(b))=j
goto e
}
func Fn34151(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,b,g,h int32
var i,j int64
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
b=Fn34278(m,20)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e: *_i32(a,uint32(d)+76)=b
goto c
d:h= *(*int32)(unsafe.Add(a,_consts[152]))
*_i32(a,uint32(b)+16)=h
i= *(*int64)(unsafe.Add(a,_consts[153]))
*_i64(a,uint32(b)+8)=i
j= *(*int64)(unsafe.Add(a,_consts[154]))
*_i64(a,uint32(b))=j
goto e
}
func Fn34183(m*base.Module)int32{a:=m.M
var b,c,e,f,d,g,h,i int32
b= *(*int32)(unsafe.Add(a,_consts[155]))
if b!=0{goto b
}
c: *(*int32)(unsafe.Add(a,_consts[156]))=0
d= *(*int32)(unsafe.Add(a,_consts[157]))
if d!=0{goto d
}
e:return 1
b:c= *_i32(a,uint32(b))
if c!=0{goto f
}
g:Fn33742(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[155]))=0
goto c
f:Fn35245(m,c)
a=m.M
e=m.ExcPending
if e==0{goto g
}
a:return 0
d:g=Fn34088(m,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn33742(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[157]))=0
goto e
}
func Fn34189(m*base.Module)int32{a:=m.M
var f,b,g,c,h,i,j,d,k,l,e,n int32
f=m.G0
b=f-16
m.G0=b
Fn35368(m,28249588)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+12)=0
c= *(*int32)(unsafe.Add(a,_consts[157]))
if c!=0{goto b
}
h=Fn34182(m,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{e=0
goto c
}
j= *(*int32)(unsafe.Add(a,_consts[157]))
d=j
d:k= *_i32(a,uint32(d)+140)
l= *_i32(a,uint32(k)+24)
e=l
c:n= *(*int32)(unsafe.Add(a,_consts[158]))
Fn37808(m,n)
a=m.M
m.G0=b+16
return e
a:return 0
b:d=c
goto d
}
func Fn34219(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k,l,n,o,p,q,r int32
var s,t int32
_,_=o,s
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
b=f-48
m.G0=b
g= *_i32(a,uint32(l1))
h= *_i32(a,uint32(g)+40)
i=m.T0[h].(func(*base.Module,int32)int32)(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=Fn34399(m,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l)+48)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l1,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn34210(m,c,i,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn34397(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
m.G0=b+48
return q
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34246(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,b,c,d,e,f,g,k int32
h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(i))
b=h+l1<<3
c=l1-1
for{d= *_i32(a,uint32(b))
e=1
f=c+e
g=d>>31
k=int32(*_i8(a,uint32(j+(d^g-g)+l2+e)))
if base.I32_extend8_s(l3)==k{b=b+8
c=f
continue
}
break
break
}
return f
}
func Fn34271(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,f,a,g,d,e int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+52))
if c<=0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l0)))
a=c-1
b:g=int32(*(*uint8)(unsafe.Add(b,uint32(a+f))))
if l1&255!=g{goto c
}
e=a
d:return e
a:return-1
c:d=1
if 2<=a+d{a=a-d
goto b
}
e= -1
goto d
}
func Fn34343(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25896328
b= *_i32(a,uint32(l0)+28)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+32)
if c!=0{goto f
}
a:n=m.G0
m.G0=n+32
return l0
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(b))
Fn33742(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
Fn33742(m,b)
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
func Fn34439(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k int32
c= *_i32(a,uint32(l2))
if c<=0{goto d
}
if l1==0{goto b
}
h=int32(*_u8(a,uint32(l1)+8))
if h!=0{goto e
}
c:Fn33742(m,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return
d:b= *_i32(a,uint32(l0))
if b!=0{goto f
}
g: *_i32(a,uint32(l0))=l1
if l1!=0{goto b
}
*_i32(a,uint32(l2))=7
return
f:d=int32(*_u8(a,uint32(b)+8))
if d!=0{goto h
}
i:Fn33742(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto g
h:e= *_i32(a,uint32(b))
Fn34280(m,e)
a=m.M
f=m.ExcPending
if f==0{goto i
}
a:return
e:i= *_i32(a,uint32(l1))
Fn34280(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto c
goto c
}
func Fn34463(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,n,o,p,d,e,f,g,b,q,h,r,i,j int32
var s,t,u,v int32
_,_=s,u
k=m.G0
c=k+ -64
m.G0=c
l=int32(*_u8(a,uint32(l0)+4))
if l==0{goto e
}
o=int32(*_u8(a,uint32(l0)+4))
switch o{case 0:f=9844351
goto b
case 1:goto f
case 2:goto g
default:}
base.Wasm_trap_unreachable()
for{}
c:m.G0=c- -64
return l1
e:Fn35503(m,l1)
a=m.M
n=m.ExcPending
if n==0{goto c
}
a:return 0
d:b=Fn35512(m,c,g,-1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h=0
r= *_i32(a,uint32(b)+8)
i=int32(*_i16(a,uint32(b)+4))
if i<h{goto h
}
j=i>>5
i:s=Fn35560(m,l1,b,h,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn35521(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
b:g=f
goto d
f:f=l0+19
goto b
g:p= *_i32(a,uint32(l0)+28)
d= *_i32(a,uint32(p)+4)
if d!=0{goto j
}
e=9844351
k:g=e
goto d
j:e=d
goto k
h:j=r
goto i
}
func Fn34558(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,c,k int32
d= *_i32(a,uint32(l1))
if 0<d{goto a
}
b=l0+44
e= *_i32(a,uint32(b))
if e==2{goto c
}
f=Fn35370(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if f==0{goto c
}
Fn34556(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+48)=i
Fn35371(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
a:k= *_i32(a,uint32(l1))
return base.B2i32(k<=0)
c:c= *_i32(a,uint32(l0)+48)
if c<=0{goto a
}
*_i32(a,uint32(l1))=c
goto a
b:return 0
}
func Fn34683(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,i,b,j,k,l,n,c,o,d,e,f,p int32
g=m.G0
h=m.G4
if g-h<65536{goto a
}
i=m.G0
m.G0=i-32
b=0
j= *_i32(a,uint32(l3))
if j<=b{goto b
}
e=b
c:f=e
d:p=m.G0
m.G0=p+32
return f
a:base.Wasm_trap_unreachable()
for{}
b:k= *_i32(a,uint32(l2))
if k==0{goto e
}
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l)+16)
c=m.T0[n].(func(*base.Module,int32)int32)(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
if c!=0{goto g
}
d=7
h: *_i32(a,uint32(l3))=d
e=c
goto c
e: *_i32(a,uint32(l2))=1
f=0
goto d
f:return 0
g:d= -126
goto h
}
func Fn34698(m*base.Module,l0 int32){a:=m.M
var b,c,e,f,d,g,h,i,j,k,l,n int32
_=k
b= *_i32(a,uint32(l0)+28)
c=1
*_i32(a,uint32(l0)+28)=b-c
if b==c{goto c
}
d:return
c:e= *_i32(a,uint32(l0)+24)
Fn34280(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
d= *_i32(a,uint32(l0)+32)
if d!=0{goto e
}
h=int32(*_u8(a,uint32(l0)+100))
if h!=0{goto b
}
i= *_i32(a,uint32(l0))
Fn34280(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:k=Fn35521(m,l0+36)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn33742(m,l0)
a=m.M
n=m.ExcPending
if n==0{goto d
}
a:return
e:Fn35230(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn34705(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,g,b,h,i,j,c,k,d,l int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
b=l0
c:h= *_i32(a,uint32(l3))
if h<=0{goto d
}
e:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
d:i= *_i32(a,uint32(b))
if l2==i{goto f
}
g:c= *_i32(a,uint32(b)+8)
if c!=0{goto h
}
a:d= *_i32(a,uint32(b)+12)
if d!=0{b=d
goto c
}
goto e
f:Fn35878(m,l1,b,l3)
a=m.M
j=m.ExcPending
if j==0{goto g
}
i:return
h:Fn34705(m,c,l1,l2,l3)
a=m.M
k=m.ExcPending
if k!=0{goto i
}
goto a
goto a
}
func Fn34739(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,c,b,f,g,h,i,j,d,k,l int32
_=g
e=m.G0
c=112
b=e-c
m.G0=b
base.MemoryFill(m,b,int32(0),c)
f= *_i32(a,uint32(l1)+4)
g=Fn35666(m,f,l2,b,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
*_i32(a,uint32(l0))=25987336
if b!=0{goto c
}
d=0
d: *_i32(a,uint32(l0)+4)=d
k= *_i32(a,uint32(l3))
if k<=0{goto e
}
b:m.G0=b+112
return
a:return
c:i=Fn35642(m,0,b,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=i
goto d
e:Fn35641(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn34747(m*base.Module,l0 int32){a:=m.M
var g,n,B,o,b,C,p,h,D,q,c,i,r,E,j,s int32
var t,u,k,v,d,F,w,x,e,l,y,z,A,f,G,H int32
_=G
g=0
n=47
B= *_i32(a,uint32(l0)+8)
o=int32(*_i16(a,uint32(l0)+4))
if o<g{goto b
}
b=o>>5
c:C= *_i32(a,uint32(l0)+16)
p=int32(*_u16(a,uint32(l0)+4))
if p&2!=0{goto d
}
h=C
e:D= *_i32(a,uint32(l0)+8)
q=base.I32_extend16_s(p)
if q<0{goto f
}
c=q>>5
g:if g<c{goto h
}
i=c
i:r=0
E=m.G0
j=E-16
m.G0=j
*_u16(a,uint32(j)+14)=uint16(n)
s=c-i
if b<s{goto j
}
t=s
k:u=0
if u<=b{goto l
}
k=u
m:if k<=0{e=r
goto a
}
v=k<<1
d=h+i<<1
n:F=int32(*_u16(a,uint32(d)))
if n==F{goto o
}
w=2
x=v-w
if x!=0{v=x
d=d+w
goto n
}
e=r
a:m.G0=j+16
if e!=0{goto p
}
l= -1
q:if 0<=l{goto r
}
s:return
b:b=B
goto c
d:h=l0+6
goto e
f:c=D
goto g
h:i=g
goto i
j:t=b
goto k
l:k=t
goto m
o:e=d
goto a
p:l=(e-h)>>1
goto q
r:y=l+1
if y==2147483647{goto t
}
f=0
G=Fn35518(m,l0,f,y,f,f,f)
a=m.M
H=m.ExcPending
if H!=0{goto u
}
goto s
t:z=int32(*_u16(a,uint32(l0)+4))
if z&1!=0{goto v
}
A=z&30
w: *_u16(a,uint32(l0)+4)=uint16(A)
return
v:A=2
goto w
u:return
}
func Fn34758(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,c,b,h,i,j,k,l,n,o int32
_=k
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0))
c=g-1
*_i32(a,uint32(l0))=c
if c==0{goto c
}
d:o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(l0)+68)
if b!=0{goto e
}
f:k=Fn35521(m,l0+4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn33742(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto d
e:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j==0{goto f
}
a:return
}
func Fn34809(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25988256
Fn35368(m,28250484)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
b: *_i32(a,uint32(l0)+4)=0
j= *(*int32)(unsafe.Add(a,_consts[159]))
Fn37808(m,j)
a=m.M
k=m.G0
m.G0=k+32
return l0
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
func Fn34948(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,e,f,g,h,c,i,j int32
d=m.G0
b=d-16
m.G0=b
Fn34946(m,l0,l1,l3)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l3))
if f<=0{goto b
}
c:m.G0=b+16
return l2
a:return 0
b:g= *_i32(a,uint32(l0)+84)
h= *_i32(a,uint32(l0)+88)
c= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(b)+12)=g+(h-c)<<1
Fn35513(m,l2,0,b+12,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=j
goto c
}
func Fn35008(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,j,c,k,d,e,l,n,f,o,b,p int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l1))
if 0<j{b=0
goto a
}
c= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(c)+20)
d= *_i32(a,uint32(k)+48)
if d!=0{goto c
}
f=c
d:o= *_i32(a,uint32(f)+12)
b=o+4
a:p=m.G0
m.G0=p+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:e=m.T0[d].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
if e!=0{b=e
goto a
}
n= *_i32(a,uint32(l0)+24)
f=n
goto d
e:return 0
}
func Fn35011(m*base.Module,l0 int32)int32{a:=m.M
var i,j,f,b,k,l,c,g,n,o,d,e,h int32
i= *_i32(a,uint32(l0)+24)
j= *_i32(a,uint32(i)+12)
f=int32(*_i8(a,uint32(j)+69))
if f==2{b= *_i32(a,uint32(l0)+24)
k=int32(*_u8(a,uint32(b)+28))
if k==1{e=0
}else{l=int32(*_u8(a,uint32(b)+200))
if l==12{e=9
}else{c=2
g= *_i32(a,uint32(b)+12)
n=int32(*_u8(a,uint32(g)+70))
if n!=c{d=c
}else{o=int32(*_u8(a,uint32(g)+71))
if o!=2{d=c
}else{d=1
}
}
e=d
}
}
h=e
}else{h=f
}
return h
}
func Fn35029(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,e,f,g,h,i,j,k,l,a int32
c=0
d=int32(*(*uint16)(unsafe.Add(b,uint32(l3))))
if uint32(d)<20{a=c
}else{e=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+4)))
if e!=0{a=c
}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+5)))
if f!=0{a=c
}else{g=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+6)))
if g!=2{a=c
}else{h=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+8)))
if h!=99{a=c
}else{i=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+9)))
if i!=110{a=c
}else{j=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+10)))
if j!=118{a=c
}else{k=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+11)))
if k!=116{a=c
}else{l=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+12)))
a=base.B2i32(l==6)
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
func Fn35135(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,d,b,e int32
if 2<=l1{goto b
}
*_i64(a,uint32(l0)+44)=0
c= *_i32(a,uint32(l0)+8)
if c!=0{goto c
}
d:if l1==1{goto a
}
b=c
e: *_i64(a,uint32(l0)+52)=0
if b==0{goto a
}
*_i64(a,uint32(b)+4)=0
e=0
*_u8(a,uint32(b)+14)=uint8(e)
*_u8(a,uint32(b)+12)=uint8(e)
a:return
b:f= *_i32(a,uint32(l0)+8)
b=f
goto e
c:d=0
*_u8(a,uint32(c)+15)=uint8(d)
*_u8(a,uint32(c)+13)=uint8(d)
goto d
}
func Fn35155(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,g,e int32
b= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+12)
if uint32(b)<uint32(f){goto a
}
*_i32(a,uint32(l1))=8
b:e=65535
c:return e
a:c=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l0)+8)=b+1
if 0<=c{e=c
goto c
}
d= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(d)+37)=uint8(c)
g=1
*_u8(a,uint32(d)+36)=uint8(g)
*_i32(a,uint32(l1))=12
goto b
}
func Fn35246(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,i,g,b,c,j,h int32
d= *_i32(a,uint32(l1))
e=d+1
f= *_i32(a,uint32(l0)+28)
if f<=e{goto a
}
i= *_i32(a,uint32(l0))
g=12
b=i+d*g+g
c=e
b:j= *_i32(a,uint32(b))
if 0<=j{goto c
}
h=c+1
if h<f{b=b+12
c=h
goto b
}
return 0
a:return 0
c: *_i32(a,uint32(l1))=c
return b
}
func Fn35308(m*base.Module,l0 int32)int32{a:=m.M
var c,e,d,f,g,h,b int32
c=0
e= *_i32(a,uint32(l0)+4)
if uint32(e)<3{b=c
}else{d= *_i32(a,uint32(l0))
f=int32(*_u8(a,uint32(d)))
if f!=45{b=c
}else{g=int32(*_u8(a,uint32(d)+1))
switch g-84{case 0,1,4,32,33,36:h=int32(*_u8(a,uint32(d)+2))
b=base.B2i32(h==45)
default:b=c
}
}
}
return b
}
func Fn35367(m*base.Module)int32{a:=m.M
var e,q,r,d,b,g,h,c,i,j,k,l,n,f,o,p int32
e= *(*int32)(unsafe.Add(a,_consts[160]))
q= *_i32(a,uint32(e))
if q==0{}else{r= *_i32(a,uint32(e)+12)
if r==0{}else{d=e+12
for{b= *_i32(a,uint32(d))
if b==b{g=b| -2147483648
}else{g=b
}
*_i32(a,uint32(d))=g
if b!=b{continue
}
break
break
}
h=e+8
for{c= *_i32(a,uint32(h))
if c==c{i=c+1
}else{i=c
}
*_i32(a,uint32(h))=i
if c!=c{continue
}
break
break
}
j= *_i32(a,uint32(d))
if j&2147483647==0{}else{k=j
for{Fn37801(m,d,k)
a=m.M
l= *_i32(a,uint32(d))
if l&2147483647!=0{k=l
continue
}
break
break
}
}
}
}
n= *(*int32)(unsafe.Add(a,_consts[161]))
if n!=0{f=n
for{o= *_i32(a,uint32(f)+28)
*_i64(a,uint32(f)+24)=0
if o!=0{f=o
continue
}
break
break
}
}else{}
p=0
*(*int32)(unsafe.Add(a,_consts[162]))=p
*(*int32)(unsafe.Add(a,_consts[161]))=p
return 1
}
func Fn35403(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b int64
var c,d,e int32
b=0
*_i64(a,uint32(l0)+24)=b
c=0
*_u8(a,uint32(l0)+20)=uint8(c)
*_i64(a,uint32(l0)+12)=4294967321
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+48)=4785074604081152
*_i32(a,uint32(l0)+8)=l0+52
*_i32(a,uint32(l0)+4)=26253776
*_i32(a,uint32(l0))=26253720
d=Fn35404(m,l0,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn35441(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,i,j,d,u,e,f,v,g,k,b,l,n,o,c,h int32
var w,x,p,q,y,r,s int32
_=w
t= *_i32(a,uint32(l1)+8)
i=int32(*_i16(a,uint32(l1)+4))
if i<0{goto b
}
j=i>>5
c:if 0<j{goto d
}
e:return
b:j=t
goto c
d:d=0
f:u= *_i32(a,uint32(l1)+8)
e=int32(*_i16(a,uint32(l1)+4))
if e<0{goto g
}
f=e>>5
h:if uint32(f)<=uint32(d){c=65535
goto a
}
v= *_i32(a,uint32(l1)+16)
if e&2!=0{goto i
}
g=v
j:k=g+d<<1
b=int32(*_u16(a,uint32(k)))
if b&63488!=55296{c=b
goto a
}
if b&1024==0{goto k
}
if d<=0{c=b
goto a
}
o=int32(*_u16(a,uint32(k-2)))
if o&64512!=55296{c=b
goto a
}
c=b+o<<10-56613888
a:h=c
l:w=Fn35407(m,l0,h)
a=m.M
x=m.ExcPending
if x!=0{goto m
}
if uint32(h)<65536{goto n
}
p=2
o:q=p+d
y= *_i32(a,uint32(l1)+8)
r=int32(*_i16(a,uint32(l1)+4))
if r<0{goto p
}
s=r>>5
q:if q<s{d=q
goto f
}
goto e
g:f=u
goto h
i:g=l1+6
goto j
k:l=d+1
if l==f{c=b
goto a
}
n=int32(*_u16(a,uint32(g+l<<1)))
if n&64512!=56320{c=b
goto a
}
h=b<<10+n-56613888
goto l
m:return
n:p=1
goto o
p:s=y
goto q
}
func Fn35540(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var G,l,n,H,o,e,p,q,i,f,r,s,t,d,b,u int32
var g,v,w,x,y,I,z,j,A,h,k,B,J,K,C,D int32
var E,F,c int32
G= *_i32(a,uint32(l0)+16)
l=int32(*_u16(a,uint32(l0)+4))
if l&2!=0{goto c
}
n=G
d:H= *_i32(a,uint32(l0)+8)
o=base.I32_extend16_s(l)
if o<0{goto e
}
e=o>>5
f:if l1<e{goto g
}
p=e
h:q=0
if q<=l1{goto i
}
i=q
j:f=n+i<<1
r=e-i
if l2<r{goto k
}
s=r
l:t=0
if t<=l2{goto m
}
d=t
n:b=0
if f==b{c=b
goto a
}
if d< -1{c=b
goto a
}
if d<0{goto o
}
if d==0{c=b
goto a
}
h=f
k=d
B=b
p:if k==1{goto b
}
J=int32(*_u16(a,uint32(h)))
if J&-1024!=55296{goto b
}
K=int32(*_u16(a,uint32(h)+2))
if K&64512!=56320{goto b
}
C=4
D= -2
q:E=B+1
F=k+D
if F!=0{h=h+C
k=F
B=E
goto p
}
c=E
a:return c
c:n=l0+6
goto d
e:e=H
goto f
g:p=l1
goto h
i:i=p
goto j
k:s=l2
goto l
m:d=s
goto n
o:u=int32(*_u16(a,uint32(f)))
if u==0{c=b
goto a
}
g=f
v=u
w=b
r:x=g+2
y=w+1
if v&64512!=55296{goto s
}
I=int32(*_u16(a,uint32(g)+2))
if I&64512==56320{goto t
}
z=x
u:j=z
v:A=int32(*_u16(a,uint32(j)))
if A!=0{g=j
v=A
w=y
goto r
}
c=y
goto a
s:j=x
goto v
t:z=g+4
goto u
b:C=2
D= -1
goto q
}
func Fn35558(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var n,d,e,o,f,a,g,h,c,i,j,k,l,p,q int32
n= *(*int32)(unsafe.Add(b,uint32(l3)+16))
d=int32(*(*uint16)(unsafe.Add(b,uint32(l3)+4)))
if d&2!=0{e=l3+6
}else{e=n
}
o= *(*int32)(unsafe.Add(b,uint32(l3)+8))
f=base.I32_extend16_s(d)
if f<0{a=o
}else{a=f>>5
}
if l4<a{g=l4
}else{g=a
}
h=0
if h<=l4{c=g
}else{c=h
}
i=a-c
if l5<i{j=l5
}else{j=i
}
k=0
if k<=l5{l=j
}else{l=k
}
p=Fn35518(m,l0,l1,l2,e,c,l)
b=m.M
q=m.ExcPending
if q!=0{return 0
}
return p
}
func Fn35560(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var o,d,e,p,f,a,g,h,c,i,j,k,l,q,r,n int32
if l3!=0{goto a
}
n=l0
b:return n
a:o= *(*int32)(unsafe.Add(b,uint32(l1)+16))
d=int32(*(*uint16)(unsafe.Add(b,uint32(l1)+4)))
if d&2!=0{goto c
}
e=o
d:p= *(*int32)(unsafe.Add(b,uint32(l1)+8))
f=base.I32_extend16_s(d)
if f<0{goto e
}
a=f>>5
f:if l2<a{goto g
}
g=a
h:h=0
if h<=l2{goto i
}
c=h
j:i=a-c
if l3<i{goto k
}
j=i
l:k=0
if k<=l3{goto m
}
l=k
n:q=Fn35502(m,l0,e,c,l)
b=m.M
r=m.ExcPending
if r!=0{goto o
}
n=q
goto b
c:e=l1+6
goto d
e:a=p
goto f
g:g=l2
goto h
i:c=g
goto j
k:j=l3
goto l
m:l=j
goto n
o:return 0
}
func Fn35892(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,f,g,a,c,d,h,i,j int32
e=m.G0
f=m.G4
if e-f<65536{base.Wasm_trap_unreachable()
for{}
}else{g=m.G0
a=g-16
m.G0=a
c= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
d= *(*int32)(unsafe.Add(b,uint32(l2)))
*(*int32)(unsafe.Add(b,uint32(a)+8))=d
h= *(*int32)(unsafe.Add(b,uint32(l0)))
*(*int32)(unsafe.Add(b,uint32(a)+4))=c
*(*int32)(unsafe.Add(b,uint32(a)))=d
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,a+4,a)
b=m.M
j=m.ExcPending
if j!=0{return 0
}
m.G0=a+16
return i
}
}
func Fn35895(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d int64
var b,c,e,f int32
d=0
*_i64(a,uint32(l0)+4)=d
*_i64(a,uint32(l0)+12)=d
*_i32(a,uint32(l0))=26276456
if l1<=0{b=8
}else{b=l1
}
if 536870912<=uint32(b){c=0
}else{c=b
}
e=Fn34278(m,c<<2)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
*_i32(a,uint32(l0)+16)=e
if e==0{*_i32(a,uint32(l2))=7
return l0
}
*_i32(a,uint32(l0)+8)=c
return l0
}
func Fn36035(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,b,i,f,j,k,c,l,e,n,o,g int32
d=0
h=m.G0
b=h-16
m.G0=b
if l0==d{c=d
goto a
}
i= *_i32(a,uint32(l0))
if i!=0{c=d
goto a
}
f= *_i32(a,uint32(l0)+1784)
if f==0{c=d
goto a
}
j= *_i32(a,uint32(f))
k= *_i32(a,uint32(j))
c=k
a:if c==0{goto b
}
l= *_i32(a,uint32(c)+40)
e=0
*_i32(a,uint32(l1)+4)=e
*_i32(a,uint32(b)+12)=e
Fn19985(m,l,l1+4,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
o= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1))=o
g=e
d:m.G0=b+16
return g
b:g=49
goto d
c:return 0
}
func Fn36046(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,c,d,g,h int32
if l0!=0{goto b
}
Fn37790(m,9260818,9125277,1570,8874170)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9260281,9125277,1571,8874170)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+12)
if b==0{goto c
}
e= *_i32(a,uint32(b))
Fn16430(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c= *_i32(a,uint32(l0)+12)
if c!=0{goto d
}
e:d=0
*_i32(a,uint32(l0)+12)=d
return d
a:return 0
d:Fn38023(m,c)
a=m.M
goto e
}
func Fn36058(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,d,g,c,h,i,e,j int32
f=m.G0
b=f-16
m.G0=b
d=Fn36056(m,l0,b+8)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
if d!= -1{c= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=c
h= *_i32(a,uint32(l0)+28)
if uint32(c)<uint32(h){i=int32(*_u8(a,uint32(c)))
e=i
}else{e= -1
}
*_i32(a,uint32(l0)+8)=e
}else{}
j= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1))=j
m.G0=b+16
return d
}
func Fn36126(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,b,d,g,h,e,i,j,k int32
c= *_i32(a,uint32(l1)+8)
if 2<=c{f= *_i32(a,uint32(l1)+20)
b=f
d=0
for{g= *_i32(a,uint32(b))
h= *_i32(a,uint32(l2+g<<2))
*_i32(a,uint32(b))=h
e=d+1
i= *_i32(a,uint32(l1)+8)
if e<i{b=b+4
d=e
continue
}
break
break
}
}else{if c!=1{}else{j= *_i32(a,uint32(l1)+16)
k= *_i32(a,uint32(l2+j<<2))
*_i32(a,uint32(l1)+16)=k
}
}
return 0
}
func Fn36223(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,f,g,b,h,r,s,t,i,c,j,k,u,l,v,d int32
var n,e,o,p,w int32
if l0==0{goto a
}
q= *_i32(a,uint32(l0))
if 0<q{goto c
}
d:b= *_i32(a,uint32(l0)+16)
if b!=0{goto e
}
f:if l1==0{goto a
}
Fn38023(m,l0)
a=m.M
a:return
c:f= *_i32(a,uint32(l0)+8)
if f!=0{goto g
}
h:g= *_i32(a,uint32(l0)+12)
if g!=0{goto i
}
j: *_i32(a,uint32(l0))=0
goto d
g:Fn38023(m,f)
a=m.M
goto h
i:Fn38023(m,g)
a=m.M
goto j
e:h=0
r=m.G0
s=m.G4
if r-s<65536{goto k
}
t=m.G0
m.G0=t-32
i= *_i32(a,uint32(b)+16)
if 0<i{goto l
}
m:e= *_i32(a,uint32(b)+20)
o= *_i32(a,uint32(b)+12)
if o<=0{goto b
}
p=o<<2
if p==0{goto b
}
base.MemoryFill(m,e,int32(0),p)
b: *_i32(a,uint32(b)+8)= -1
*_i32(a,uint32(b)+16)=0
*_i64(a,uint32(b))= -1
if e!=0{goto n
}
o:Fn38023(m,b)
a=m.M
w=m.G0
m.G0=w+32
*_i32(a,uint32(l0)+16)=0
goto f
k:base.Wasm_trap_unreachable()
for{}
l:c=h
j=h
k=i
p:u= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(u+c))
if l!=0{goto q
}
d=k
r:n=j+1
if n<d{c=c+4
j=n
k=d
goto p
}
goto m
q:Fn36221(m,l)
a=m.M
v= *_i32(a,uint32(b)+16)
d=v
goto r
n:Fn38023(m,e)
a=m.M
goto o
}
func Fn36270(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,k,h,c,i,l,d,j,n int32
e=0
f= *_i32(a,uint32(l0)+4)
if e<f{g=f
b=e
for{k= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(k+b<<2))
if h!=0{c=h
for{i= *_i32(a,uint32(c)+12)
Fn38023(m,c)
a=m.M
if i!=0{c=i
continue
}
break
break
}
l= *_i32(a,uint32(l0)+4)
d=l
}else{d=g
}
j=b+1
if j<d{g=d
b=j
continue
}
break
break
}
}else{}
n= *_i32(a,uint32(l0)+12)
Fn38023(m,n)
a=m.M
Fn38023(m,l0)
a=m.M
return
}
func Fn36404(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
if 16777216<=uint32(l0){goto b
}
if 65535<uint32(l0){goto a
}
if 256<=uint32(l0){goto c
}
a=1
c= *(*int32)(unsafe.Add(d,uint32(l0<<2)+uint32(_consts[163])))
if c==a{b=a
goto d
}
a:b= -400
d:return b
b:if l0&-16777216!= -1912602624{goto a
}
return 4
c:if 94<=uint32(int32(uint32(l0)>>8)-161){goto a
}
return 2
}
func Fn36462(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,a,f,c,g,h,d int32
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
if 49<=uint32(l1){goto a
}
if base.I32_wrap_i64(int64(base.Ui64(int64(286014822275585))>>(uint(base.I64_extend_i32_u(l1))%64)))&1==0{goto a
}
f=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+uint32(_consts[164]))))
d=f
b:m.G0=a+16
return d
a:c=0
Fn36457(m,l0,c,a+12,l2,c)
b=m.M
g=m.ExcPending
if g==0{h= *(*int32)(unsafe.Add(b,uint32(a)+12))
d=h
goto b
}
return 0
}
func Fn36491(m*base.Module,l0 int32){a:=m.M
var f,d,b,e,g,h,i,c,j,k,l,n int32
if l0!=0{goto b
}
c:return
b:Fn36530(m,l0,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
d= *_i32(a,uint32(l0)+112)
if d!=0{goto d
}
e:Fn36467(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=int32(*_u8(a,uint32(l0)))
if i==1{goto f
}
n=0
*_u8(a,uint32(l0)+1)=uint8(n)
goto c
a:return
d:if d!=0{goto g
}
h: *_i64(a,uint32(l0)+112)=0
goto e
g:b=d
i:e= *_i32(a,uint32(b)+28)
g= *_i32(a,uint32(b)+24)
Fn38023(m,g)
a=m.M
Fn38023(m,b)
a=m.M
if e!=0{b=e
goto i
}
goto h
f:c= *_i32(a,uint32(l0)+128)
if c==0{Fn38023(m,l0)
a=m.M
return
}
j= *_i32(a,uint32(c)+508)
k= *_i32(a,uint32(c)+496)
m.T0[k].(func(*base.Module,int32,int32,int32))(m,c,l0,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
}
func Fn36538(m*base.Module,l0 int32){a:=m.M
var d,c,b,e,f,g,h int32
if l0!=0{goto b
}
c:return
b:Fn36560(m,l0+36)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i64(a,uint32(l0)+56)= -1
c=int32(*_u8(a,uint32(l0)+323))
if c&1!=0{goto d
}
*_i64(a,uint32(l0)+64)=0
h=c&252
*_u8(a,uint32(l0)+323)=uint8(h)
goto c
a:return
d:b= *_i32(a,uint32(l0)+32)
if b==0{Fn38023(m,l0)
a=m.M
return
}
e= *_i32(a,uint32(b)+508)
f= *_i32(a,uint32(b)+496)
m.T0[f].(func(*base.Module,int32,int32,int32))(m,b,l0,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
}
func Fn36649(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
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
j=Fn36636(m,l0,l1,1)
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
func Fn36656(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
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
j=Fn36655(m,l0,83,l1)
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
func Fn36657(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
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
j=Fn36655(m,l0,80,l1)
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
func Fn36756(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,f,g,d,e,h,i int32
c= *_i32(a,uint32(l0)+40)
b=Fn36729(m,c,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=g& -16
d=0
*_u8(a,uint32(c)+871)=uint8(base.B2i32(b==d))
if b<d{goto c
}
if b==0{goto a
}
i=1
*_u8(a,uint32(c)+868)=uint8(i)
a:return b
b:return 0
c:e= *(*int32)(unsafe.Add(a,_consts[63]))
if base.B2i32(e!=27)&base.B2i32(e!=6)!=0{goto a
}
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=h|9
return b
}
func Fn36801(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,c,b,g,h,d,i,j int32
e=0
if l2<=e{goto a
}
c=l0
b=e
b:g=l1+b
h= *_i32(a,uint32(c))
if h==0{goto c
}
*_u8(a,uint32(g))=uint8(h)
d=b+1
if l2!=d{c=c+4
b=d
goto b
}
i=0
*_u8(a,uint32(l1+d))=uint8(i)
return l2
a:f=0
*_u8(a,uint32(l1))=uint8(f)
return f
c:j=0
*_u8(a,uint32(g))=uint8(j)
return b
}
func Fn37185(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,i,j,k,c,b,l,d,n int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l1)+40)
Fn15180(m,h,23503,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+176)
k= *_i32(a,uint32(l1)+176)
*_i32(a,uint32(l0)+176)=j+k
c= *_i32(a,uint32(l1)+8)
if c!=0{goto d
}
b:n=m.G0
m.G0=n+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:b=c
e:Fn37185(m,l0,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d= *_i32(a,uint32(b)+4)
if d!=0{b=d
goto e
}
goto b
goto b
}
func Fn37356(m*base.Module,l0 int32)int32{a:=m.M
var h,d,e,f,i,b int32
var c,g,j int64
h=int32(*_u8(a,uint32(l0)))
if h!=1{goto a
}
c= *_i64(a,uint32(l0)+16)
if 18446744073709551613<uint64(c){goto a
}
g=c+2
j= *_i64(a,uint32(l0)+8)
if uint64(g)<=uint64(j){goto c
}
a:d=0
*_u8(a,uint32(l0))=uint8(d)
b=d
b:return b&65535
c:e=0
f= *_i32(a,uint32(l0)+4)
if f==e{b=e
goto b
}
*_i64(a,uint32(l0)+16)=g
i=int32(*_u16(a,uint32(f+base.I32_wrap_i64(c))))
b=i
goto b
}
func Fn37359(m*base.Module,l0 int32)int32{a:=m.M
var h,d,e,f,i,b int32
var g,c,j int64
h=int32(*_u8(a,uint32(l0)))
if h!=1{goto a
}
g= *_i64(a,uint32(l0)+16)
c=g+1
if c==0{goto a
}
j= *_i64(a,uint32(l0)+8)
if uint64(c)<=uint64(j){goto c
}
a:d=0
*_u8(a,uint32(l0))=uint8(d)
b=d
b:return b&255
c:e=0
f= *_i32(a,uint32(l0)+4)
if f==e{b=e
goto b
}
*_i64(a,uint32(l0)+16)=c
i=int32(*_u8(a,uint32(f+base.I32_wrap_i64(g))))
b=i
goto b
}
func Fn37365(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,d int32
var b,c,g int64
e=int32(*_u8(a,uint32(l0)))
if e!=1{goto a
}
b= *_i64(a,uint32(l0)+16)
c=b+base.I64_extend_i32_u(l2)
if uint64(c)<uint64(b){goto a
}
g= *_i64(a,uint32(l0)+8)
if uint64(c)<=uint64(g){goto b
}
a:f=0
*_u8(a,uint32(l0))=uint8(f)
return
b:d= *_i32(a,uint32(l0)+4)
if d==0{goto c
}
*_i64(a,uint32(l0)+16)=c
if l2!=0{goto d
}
e:return
c:return
d:base.MemoryCopy(m,d+base.I32_wrap_i64(b),l1,l2)
goto e
}
func Fn37366(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,h,d,e,i int32
var b,f,j int64
c=l1
g=int32(*_u8(a,uint32(l0)))
if g!=1{goto a
}
b= *_i64(a,uint32(l0)+16)
if 18446744073709551613<uint64(b){goto a
}
f=b+2
j= *_i64(a,uint32(l0)+8)
if uint64(f)<=uint64(j){goto b
}
a:h=0
*_u8(a,uint32(l0))=uint8(h)
return
b:d= *_i32(a,uint32(l0)+4)
if d!=0{*_i64(a,uint32(l0)+16)=f
e=d+base.I32_wrap_i64(b)
i=int32(uint32(c)>>8)
*_u8(a,uint32(e)+1)=uint8(i)
*_u8(a,uint32(e))=uint8(c)
return
}
return
}
func Fn37427(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,c,g,d,e,h int32
f=m.G0
b=f-16
m.G0=b
if l2&8==0{goto c
}
a:g= *_i32(a,uint32(l0)+32)
d=g
d:e=Fn37517(m,d,b+12,l2,l0+8)
a=m.M
if l1==0{goto b
}
if e==0{goto b
}
h= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1))=h
b:m.G0=b+16
return e
c:c= *_i32(a,uint32(l0)+36)
if c!=0{d=c
goto d
}
goto a
goto a
}
func Fn37500(m*base.Module,l0 int64,l1 int64,l2 int32,l3 int64,l4 int32)int64{a:=m.M
var d int32
var e,f,g,b,c int64
if uint64(l3)<16{goto a
}
if l2==0{goto c
}
d= *_i32(a,uint32(l2)+8)
switch d{case 0:goto d
case 1:goto e
case 2:goto f
default:}
a:if l4!=0{goto g
}
c:c= -1
h:return c
b:if b<0{goto a
}
if uint64(b)<=uint64(l1){c=b
goto h
}
goto a
d:g= *_i64(a,uint32(l2))
b=g
goto b
f:f= *_i64(a,uint32(l2))
b=f+l1
goto b
e:e= *_i64(a,uint32(l2))
b=e+l0
goto b
g: *_i32(a,uint32(l4)+4)=0
*_i32(a,uint32(l4))=18
goto c
}
func Fn37504(m*base.Module,l0 int32)int64{a:=m.M
var f,g,b,h,c,i int32
var e,j,d int64
f=int32(*_u8(a,uint32(l0)+40))
if f!=0{d= -1
goto a
}
g= *_i32(a,uint32(l0)+32)
if g==0{goto b
}
h=int32(*_u8(a,uint32(l0)+24))
if h&192==0{goto c
}
j=Fn37455(m,l0,0,0,7)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
d=j
a:return d
b:b=l0+12
if b!=0{goto e
}
f:return-1
e: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=18
goto f
c:e= *_i64(a,uint32(l0)+56)
if 0<=e{d=e
goto a
}
c=l0+12
if c!=0{goto g
}
h:return-1
g: *_i32(a,uint32(c)+4)=61
*_i32(a,uint32(c))=30
goto h
d:return 0
}
func Fn37524(m*base.Module,l0 int32){a:=m.M
var c,f,b,d,g,e,h int32
c= *_i32(a,uint32(l0)+8)
if c!=0{goto b
}
c:b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
d= *_i32(a,uint32(b))
if d&1==0{goto a
}
g= *_i32(a,uint32(b)+16)
if g!= -2{goto a
}
e=d& -2
*_i32(a,uint32(b))=e
if e!=0{goto a
}
if b!=0{goto d
}
e: *_i32(a,uint32(l0)+4)=0
a:h=0
*_u8(a,uint32(l0)+12)=uint8(h)
return
b:Fn37479(m,c)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0)+8)=0
goto c
}
return
d:Fn37382(m,b)
a=m.M
Fn38023(m,b)
a=m.M
goto e
}
func Fn37732(m*base.Module,l0 int32)int32{b:=m.M
var f,a,g,h int32
var c,d,e int64
_=g
f=m.G0
a=f-16
m.G0=a
if l0!=0{*(*int64)(unsafe.Add(b,uint32(a)+8))=0
g=Fn37745(m,0,1000,a+8)
b=m.M
c= *(*int64)(unsafe.Add(b,uint32(a)+8))
d=1000000000
e=base.I64_div_u_s(c,d)
*(*int64)(unsafe.Add(b,uint32(l0)))=e
h=base.I32_div_u_s(base.I32_wrap_i64(c-e*d),int32(1000))
*(*int64)(unsafe.Add(b,uint32(l0)+8))=base.I64_extend_i32_u(h)
}else{}
m.G0=a+16
return 0
}
func Fn37817(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,ad,v,w,x,y,j,k,z,l,c,A,B,C,D int64
var E,F,G,H,I,J,ae,d,K,af,e,n,L,ag,f,o int32
var N,ah,g,b,p,q,O,r,P,Q,R,s,S,h,T,ai int32
var U,V,W,X,Y,i,aj,Z,aa,ak,ab,t,ac int32
_=ae
u= *_i64(a,uint32(l0))
if 18310926899920143615<=uint64(u-67908586878892801){goto c
}
d: *(*int32)(unsafe.Add(a,_consts[63]))=61
ac=0
e:return ac
c:E=l1+32
F=l1+36
G=l1+40
if E!=0{goto f
}
g:if F!=0{goto h
}
i:if G!=0{goto j
}
k:ad=int64(*_i32(a,uint32(l1)+36))
v=u+ad
H= -1
if uint64(v-67908586878892801)<18310926899920143615{t=H
goto a
}
I=3
w=v-951868800
x=86400
y=base.I64_div_s(w,x)
j=w-y*x
k=j>>63+y
z=146097
l=base.I64_div_s(k,z)
c=k-l*z
J=base.I32_wrap_i64(c)
ae=base.B2i32(c<0)
if c<0{goto l
}
d=J
m:K=36524
af=base.I32_div_u_s(d,K)
if uint32(d-146096)<uint32(K){goto n
}
e=af
o:n=e*-36524+d
L=1461
ag=base.I32_div_s(n,L)
if uint32(n-36525)<uint32(L){goto p
}
f=ag
q:o=f*-1461+n
N=365
ah=base.I32_div_s(o,N)
if uint32(o-1460)<uint32(N){goto r
}
g=ah
s:b=g*-365+o
A=base.I64_rem_s(k+3,int64(7))
B=32
if c<0{goto t
}
C=l
u:p=0
if g!=0{q=p
goto b
}
if f!=0{q=1
goto b
}
q=base.B2i32(e==0)
b:O=31
if O<=b{goto v
}
h=p
T=b
w:ai=base.B2i32(9<uint32(h))
D=base.I64_extend_i32_s(e*100+f<<2+g)+C*400+base.I64_extend_i32_u(ai)
if uint64(D-2147483548)<18446744069414584320{t=H
goto a
}
U=306
if b<U{goto x
}
V=b-U
y: *_i32(a,uint32(l1)+28)=V
W=base.I32_wrap_i64(A)
if A<0{goto z
}
X=W
A: *_i32(a,uint32(l1)+24)=X
*_i32(a,uint32(l1)+12)=T+1
Y=base.I32_wrap_i64(j)
if j<0{goto B
}
i=Y
C:aj=base.I32_div_u_s(i,int32(3600))
*_i32(a,uint32(l1)+8)=aj
*_i32(a,uint32(l1)+20)=base.I32_wrap_i64(D)+100
Z=60
aa=base.I32_div_u_s(i,Z)
ak=base.I32_rem_u_s(aa,Z)
*_i32(a,uint32(l1)+4)=ak
if 9<uint32(h){goto D
}
ab=2
E: *_i32(a,uint32(l1)+16)=ab+h
*_i32(a,uint32(l1))=i-aa*60
t=0
a:if 0<=t{ac=l1
goto e
}
goto d
f: *_i32(a,uint32(E))=0
goto g
h: *_i32(a,uint32(F))=0
goto i
j: *_i32(a,uint32(G))=26783640
goto k
l:d=J+146097
goto m
n:e=I
goto o
p:f=24
goto q
r:g=I
goto s
t:C=(l<<(uint(B)%64)-4294967296)>>(uint(B)%64)
goto u
v:r=p
P=b
Q=O
F:R=r+1
s=P-Q
S=int32(*_i8(a,uint32(r)+uint32(_consts[165])))
if S<=s{r=R
P=s
Q=S
goto F
}
h=R
T=s
goto w
x:V=b+q+59
goto y
z:X=W+7
goto A
B:i=Y+86400
goto C
D:ab= -10
goto E
}
func Fn37908(m*base.Module,l0 int32)int32{var b,c,a int32
if uint32(l0)<=254{return base.B2i32(32<uint32((l0+1)&127))
}
b=1
if uint32(l0-57344)<8185{a=b
}else{if uint32(l0)<8232{a=b
}else{if uint32(l0-8234)<47062{a=b
}else{c=65534
a=base.B2i32(l0&c!=c)&base.B2i32(uint32(l0-65532)<1048580)
}
}
}
return a
}
func Fn37933(m*base.Module,l0 int32)int32{b:=m.M
var a,o,f,g,h,p,i,c,j,k,q,l,d,e,n int32
_=o
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
o=base.B2i32(a==114)
if a==114{f=67108864
}else{f=268435456
}
g=43
h=Fn37989(m,l0,g)
b=m.M
p=int32(*(*uint8)(unsafe.Add(b,uint32(h))))
if p==g{i=h
}else{i=0
}
if i!=0{c=335544320
}else{c=f
}
j=120
k=Fn37989(m,l0,j)
b=m.M
q=int32(*(*uint8)(unsafe.Add(b,uint32(k))))
if q==j{l=k
}else{l=0
}
if l!=0{d=c|16384
}else{d=c
}
if a==114{e=d
}else{e=d|4096
}
if a==119{n=e|32768
}else{n=e
}
return n|base.B2i32(a==97)
}
func Fn37978(m*base.Module,l0 int32,l1 int32,l2 int32)int64{b:=m.M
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
i=Fn37977(m,a,l2,1,-1)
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
func Fn38008(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,d,N,e,i,O,j,k,A,P,B,C,D,l,n,Q int32
var o,E,p,q,F,R,r,b,S,G,T,c,s,U,V,t int32
var u,H,W,I,J,K,v,w,X,x,L,f,y,Y,Z int32
var g,h int64
if l0!=0{d=l0
goto b
}
z= *_i32(a,uint32(l2))
if z!=0{d=z
goto b
}
return 0
b:N=m.G0
e=N-32
g=0
*_i64(a,uint32(e)+24)=g
*_i64(a,uint32(e)+16)=g
*_i64(a,uint32(e)+8)=g
*_i64(a,uint32(e))=g
i=int32(*_u8(a,uint32(l1)))
if i==0{goto e
}
O=int32(*_u8(a,uint32(l1)+1))
if O!=0{goto f
}
q=0
g:F=q+1
R=int32(*_u8(a,uint32(d+q)))
if R==i{q=F
goto g
}
r=F-1
c:b=r+d
S=int32(*_u8(a,uint32(b)))
if S==0{goto h
}
T=m.G0
c=T-32
m.G0=c
s=int32(*_u8(a,uint32(l1)))
if s!=0{goto i
}
j:V=Fn37989(m,b,base.I32_extend8_s(s))
a=m.M
f=V
a:m.G0=c+32
y=f-b+b
Y=int32(*_u8(a,uint32(y)))
if Y!=0{goto k
}
*_i32(a,uint32(l2))=0
return b
e:r=0
goto c
f:j=l1+1
k=i
l:A=e+int32(uint32(k)>>3)&28
P= *_i32(a,uint32(A))
B=1
*_i32(a,uint32(A))=int32(int64(P)|int64(B<<(uint(k)%32)))
C=int32(*_u8(a,uint32(j)))
if C!=0{j=j+B
k=C
goto l
}
D=int32(*_u8(a,uint32(d)))
if D==0{p=d
goto d
}
l=d
n=D
m:Q= *_i32(a,uint32(e+int32(uint32(n)>>3)&28))
if int32(uint32(Q)>>(uint(n)%32))&1==0{p=l
goto d
}
o=l+1
E=int32(*_u8(a,uint32(o)))
if E!=0{l=o
n=E
goto m
}
p=o
d:r=p-d
goto c
h:G=0
*_i32(a,uint32(l2))=G
return G
n:h=0
*_i64(a,uint32(c)+24)=h
*_i64(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=h
*_i64(a,uint32(c))=h
t=l1+1
u=s
o:H=c+int32(uint32(u)>>3)&28
W= *_i32(a,uint32(H))
I=1
*_i32(a,uint32(H))=int32(int64(W)|int64(I<<(uint(u)%32)))
J=int32(*_u8(a,uint32(t)))
if J!=0{t=t+I
u=J
goto o
}
K=int32(*_u8(a,uint32(b)))
if K==0{f=b
goto a
}
v=b
w=K
p:X= *_i32(a,uint32(c+int32(uint32(w)>>3)&28))
if int32(uint32(X)>>(uint(w)%32))&1!=0{f=v
goto a
}
x=v+1
L=int32(*_u8(a,uint32(x)))
if L!=0{v=x
w=L
goto p
}
f=x
goto a
i:U=int32(*_u8(a,uint32(l1)+1))
if U!=0{goto n
}
goto j
k:Z=0
*_u8(a,uint32(y))=uint8(Z)
*_i32(a,uint32(l2))=y+1
return b
}
func Fn38019(m*base.Module,l0 int32,l1 int32)float64{b:=m.M
var e,a,c,d,f,g,h,i int32
var j float64
e=m.G0
a=e-128
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+40))=l0
*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
c= -1
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)+96))=0
*(*int64)(unsafe.Add(b,uint32(a)+104))=base.I64_extend_i32_s(l0-l0)
*(*int32)(unsafe.Add(b,uint32(a)+92))=c
d=1
j=Fn38016(m,a,d,d)
b=m.M
f=m.ExcPending
if f!=0{return float64(0)
}
if l1!=0{g= *(*int32)(unsafe.Add(b,uint32(a)+104))
h= *(*int32)(unsafe.Add(b,uint32(a)+4))
i= *(*int32)(unsafe.Add(b,uint32(a)+40))
*(*int32)(unsafe.Add(b,uint32(l1)))=g+(l0+(h-i))
}else{}
m.G0=a+128
return j
}
func Fn38024(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var c,d,e,a,b,h int32
var f int64
c=0
if l0==c{a=c
}else{f=base.I64_extend_i32_u(l0)*base.I64_extend_i32_u(l1)
d=base.I32_wrap_i64(f)
if uint32(l0|l1)<65536{a=d
}else{if base.I32_wrap_i64(int64(uint64(f)>>32))!=0{e= -1
}else{e=d
}
a=e
}
}
b=Fn38022(m,a)
g=m.M
if b==0{}else{h=int32(*(*uint8)(unsafe.Add(g,uint32(b-4))))
if h&3==0{}else{if a==0{}else{base.MemoryFill(m,b,int32(0),a)
}
}
}
return b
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
