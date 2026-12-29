//go:build !arm64 && !amd64

package p262
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p261"
"math"
"unsafe"
)
func Fn162(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,d,b,i,e,j,f,k,l,g int32
c= *(*int32)(unsafe.Add(a,_consts[0]))
if c!=0{goto c
}
d:d=0
*(*int32)(unsafe.Add(a,_consts[0]))=d
b= *(*int32)(unsafe.Add(a,_consts[1]))
if b==d{goto a
}
i= *_i32(a,uint32(b))
e=i-1
*_i32(a,uint32(b))=e
if e==0{goto e
}
k= *_i32(a,uint32(b)+4)
if k&-1008!=0{goto a
}
Fn13207(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:g=0
*(*int32)(unsafe.Add(a,_consts[1]))=g
return g
c:Fn11415(m,c)
a=m.M
h=m.ExcPending
if h==0{goto d
}
b:return 0
e:Fn13596(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
f=0
*(*int32)(unsafe.Add(a,_consts[1]))=f
return f
}
func Fn317(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,c,h,i int32
var j,k int64
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
f=int32(*_u8(a,uint32(b-4)))
if f==0{goto b
}
j= *_i64(a,uint32(b-16))
k=int64(*_u32(a,uint32(b-8)))
Fn309(m,l1,j,k)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
d:return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:g= *_i32(a,uint32(l0)+20)
c= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=c
*_i32(a,uint32(l1)+4)=g
*_i32(a,uint32(l1))=b
if c&65280==0{goto d
}
h= *_i32(a,uint32(b))
*_i32(a,uint32(b))=h+1
return
}
func Fn350(m*base.Module,l0 int32){a:=m.M
var b,R,k,c,d,l,n,o,p,S,ay,T,az,U,q,V int32
var W,X,Y,Z,r,s,t,e,f,u,v,w,x,aa,aA,ab int32
var aB,ac,y,ad,ae,af,ag,ah,z,A,B,g,h,C,D,E int32
var F,ai,aC,aj,aD,ak,G,al,am,an,ao,ap,H,I,J,i int32
var j,K,L,N,O,aq,aE,ar,aF,as,P,at,au,av,aw,ax int32
var Q,aG int32
b= *_i32(a,uint32(l0))
R=int32(*_u8(a,uint32(b)))
if uint32(R-9)<5{goto a
}
if R==32{goto a
}
k=9008724
c=Fn37997(m,b)
a=m.M
d=Fn37997(m,k)
a=m.M
if b==k{goto k
}
if uint32(c)<uint32(d){goto l
}
l=d
m:if 2<uint32(l){goto n
}
n=l
o:if n==0{goto c
}
o=b
p=k
S=n
p:ay=int32(*_u8(a,uint32(o)))
T=int32(*_u8(a,uint32(ay)+uint32(_consts[2])))
az=int32(*_u8(a,uint32(p)))
U=int32(*_u8(a,uint32(az)+uint32(_consts[2])))
if T==U{goto q
}
r=T-U
d:if r==0{goto b
}
s= *_i32(a,uint32(l0))
t=9000166
e=Fn37997(m,s)
a=m.M
f=Fn37997(m,t)
a=m.M
if s==t{goto r
}
if uint32(e)<uint32(f){goto s
}
u=f
t:if 2<uint32(u){goto u
}
v=u
v:if v==0{goto e
}
w=s
x=t
aa=v
w:aA=int32(*_u8(a,uint32(w)))
ab=int32(*_u8(a,uint32(aA)+uint32(_consts[2])))
aB=int32(*_u8(a,uint32(x)))
ac=int32(*_u8(a,uint32(aB)+uint32(_consts[2])))
if ab==ac{goto x
}
z=ab-ac
f:if z==0{goto b
}
A= *_i32(a,uint32(l0))
B=8465723
g=Fn37997(m,A)
a=m.M
h=Fn37997(m,B)
a=m.M
if A==B{goto y
}
if uint32(g)<uint32(h){goto z
}
C=h
A:if 2<uint32(C){goto B
}
D=C
C:if D==0{goto g
}
E=A
F=B
ai=D
D:aC=int32(*_u8(a,uint32(E)))
aj=int32(*_u8(a,uint32(aC)+uint32(_consts[2])))
aD=int32(*_u8(a,uint32(F)))
ak=int32(*_u8(a,uint32(aD)+uint32(_consts[2])))
if aj==ak{goto E
}
H=aj-ak
h:if H==0{goto b
}
I= *_i32(a,uint32(l0))
J=8828291
i=Fn37997(m,I)
a=m.M
j=Fn37997(m,J)
a=m.M
if I==J{goto F
}
if uint32(i)<uint32(j){goto G
}
K=j
H:if 2<uint32(K){goto I
}
L=K
J:if L==0{goto i
}
N=I
O=J
aq=L
K:aE=int32(*_u8(a,uint32(N)))
ar=int32(*_u8(a,uint32(aE)+uint32(_consts[2])))
aF=int32(*_u8(a,uint32(O)))
as=int32(*_u8(a,uint32(aF)+uint32(_consts[2])))
if ar==as{goto L
}
Q=ar-as
j:if Q!=0{goto a
}
b:aG= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aG+2
a:return
k:r=0
goto d
c:W=2
if uint32(W)<uint32(c){goto M
}
X=c
N:Y=2
if uint32(Y)<uint32(d){goto O
}
Z=d
P:r=X-Z
goto d
l:l=c
goto m
n:n=2
goto o
q:q=1
V=S-q
if V!=0{o=o+q
p=p+q
S=V
goto p
}
goto c
M:X=W
goto N
O:Z=Y
goto P
r:z=0
goto f
e:ae=2
if uint32(ae)<uint32(e){goto Q
}
af=e
R:ag=2
if uint32(ag)<uint32(f){goto S
}
ah=f
T:z=af-ah
goto f
s:u=e
goto t
u:v=2
goto v
x:y=1
ad=aa-y
if ad!=0{w=w+y
x=x+y
aa=ad
goto w
}
goto e
Q:af=ae
goto R
S:ah=ag
goto T
y:H=0
goto h
g:am=2
if uint32(am)<uint32(g){goto U
}
an=g
V:ao=2
if uint32(ao)<uint32(h){goto W
}
ap=h
X:H=an-ap
goto h
z:C=g
goto A
B:D=2
goto C
E:G=1
al=ai-G
if al!=0{E=E+G
F=F+G
ai=al
goto D
}
goto g
U:an=am
goto V
W:ap=ao
goto X
F:Q=0
goto j
i:au=2
if uint32(au)<uint32(i){goto Y
}
av=i
Z:aw=2
if uint32(aw)<uint32(j){goto aa
}
ax=j
ab:Q=av-ax
goto j
G:K=i
goto H
I:L=2
goto J
L:P=1
at=aq-P
if at!=0{N=N+P
O=O+P
aq=at
goto K
}
goto i
Y:av=au
goto Z
aa:ax=aw
goto ab
}
func Fn386(m*base.Module,l0 int32)int64{d:=m.M
var h,b,e,i,j,a,f,g,c,k,l int64
h= *(*int64)(unsafe.Add(d,uint32(l0)+16))
b= *(*int64)(unsafe.Add(d,uint32(l0)+8))
if 2<b{e= -3
}else{e=9
}
i=base.I64_div_s((e+b)*153+2,int64(5))
j= *(*int64)(unsafe.Add(d,uint32(l0)))
a=j-base.I64_extend_i32_u(base.B2i32(b<3))
if a<0{f=a-399
}else{f=a
}
g=base.I64_div_s(f,int64(400))
c=g*-400+a
k=base.I64_div_s(c,int64(4))
l=base.I64_div_s(c,int64(-100))
return h+i+g*146097+k+c*365+l-719469
}
func Fn492(m*base.Module){a:=m.M
var d,i,e,f,j,b,g,k,c,l,n,h,o int32
d=Fn17917(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d!=0{goto b
}
c:return
a:return
b:e= *(*int32)(unsafe.Add(a,_consts[3]))
if e==0{goto d
}
b=e
e:g=d
f:k= *_i32(a,uint32(b)+64)
c=base.I32_rem_s(k+1,int32(16))
*_i32(a,uint32(b)+64)=c
l= *_i32(a,uint32(b)+68)
if l==c{goto g
}
h: *_i32(a,uint32(b+c<<2))=g
h=Fn17917(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if h!=0{g=h
goto f
}
goto c
d:f=Fn11492(m,1,72)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[3]))=f
b=f
goto e
g:n=base.I32_rem_s(base.I32_extend8_s(c+1),int32(16))
*_i32(a,uint32(b)+68)=n
goto h
}
func Fn565(m*base.Module,l0 int32){a:=m.M
var b,f,c,g,d,h,e,i,j,k,l int32
b= *_i32(a,uint32(l0)+52)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0))
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+4)
if d!=0{goto g
}
h:e= *_i32(a,uint32(l0)+8)
if e==0{goto b
}
if e==24237676{goto b
}
i= *_i32(a,uint32(l0)+8)
Fn592(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:k= *_i32(a,uint32(l0)+56)
Fn595(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
c:Fn18570(m,b)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0)+52)=0
goto d
}
a:return
e:Fn17596(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0))=0
goto f
g:Fn17596(m,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
goto h
}
func Fn604(m*base.Module,l0 int32)int32{a:=m.M
var d,h,b,i,j,e,k,f,l,n,g,o,c int32
d=0
h=m.G0
b=h-16
m.G0=b
i= *(*int32)(unsafe.Add(a,_consts[4]))
j= *(*int32)(unsafe.Add(a,_consts[5]))
e=Fn17524(m,i,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+12)=e
if e==0{c=d
goto b
}
f=0
l=Fn19127(m,11080,9212818,l0,b+12,f,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g= *_i32(a,uint32(b)+12)
if l!=0{goto c
}
Fn17520(m,g)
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
func Fn673(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
if l0!=0{goto d
}
e:r=m.G0
m.G0=r+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b= *_i32(a,uint32(l0)+24)
if b!=0{goto f
}
g:i=int32(*_u8(a,uint32(l0)+49))
if i&1!=0{goto h
}
a:o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(l0)+4)
m.T0[p].(func(*base.Module,int32,int32))(m,l0,o)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto e
f:f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+4)
m.T0[g].(func(*base.Module,int32,int32))(m,b,f)
a=m.M
h=m.ExcPending
if h==0{goto g
}
b:return
h:j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+4)
m.T0[l].(func(*base.Module,int32,int32))(m,j,k)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
goto a
}
func Fn771(m*base.Module,l0 int32,l1 int32){a:=m.M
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
if c!=0{goto g
}
f=0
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
g:n=int32(*_i16(a,uint32(c)+16))
f=n
goto h
}
func Fn1027(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,c,d,e,i,j,f,k,b,l,n int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
c= *_i32(a,uint32(l0)+16)
d=c-16
e= *_i32(a,uint32(d))
if e==0{goto b
}
b=e
c: *_i32(a,uint32(l1))=b
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{goto d
}
n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=n+1
*_i32(a,uint32(l1)+8)=262
return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
e:return
b:i= *_i32(a,uint32(c-8))
j= *_i32(a,uint32(c-12))
f=Fn1051(m,i,j)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
*_i32(a,uint32(d))=f
b=f
goto c
d: *_i32(a,uint32(l1)+8)=6
return
}
func Fn1062(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,l,n,f,g,h,o,c,d,i,j,k,b int32
e=1
l= *(*int32)(unsafe.Add(a,_consts[6]))
if l0==l{b=e
goto a
}
n= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+4)
if uint32(l1)<uint32(f){goto b
}
g=f
c:h=n+g
if h==0{b=e
goto a
}
o= *_i32(a,uint32(l0)+8)
c=o
d=h-1
d:i=int32(*_u8(a,uint32(c)))
j=base.B2i32(i==0)
if i!=0{b=j
goto a
}
k=1
if d!=0{c=c+k
d=d-k
goto d
}
b=j
a:return b
b:g=l1
goto c
}
func Fn1089(m*base.Module,l0 int32){a:=m.M
var b,e,f,c,g,h,d,i,j,k,l int32
_=e
b= *_i32(a,uint32(l0)+8)
if b!=0{goto b
}
c:return
b:e=Fn15061(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c= *_i32(a,uint32(b)+48)
g=int32(*_u8(a,uint32(b)+64))
if g==1{goto d
}
Fn11415(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
e:d= *_i32(a,uint32(b)+52)
i=int32(*_u8(a,uint32(b)+64))
if i==1{goto f
}
Fn11415(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
g:k=int32(*_u8(a,uint32(b)+64))
if k==1{goto h
}
Fn11415(m,b)
a=m.M
l=m.ExcPending
if l==0{goto c
}
a:return
d:Fn38023(m,c)
a=m.M
goto e
f:Fn38023(m,d)
a=m.M
goto g
h:Fn38023(m,b)
a=m.M
return
}
func Fn1098(m*base.Module,l0 int32,l1 int32){b:=m.M
var n,a,o,p,q,r,h,i,j,s int32
var f,e,g,c,k,l,d int64
n=m.G0
a=n-48
m.G0=a
o= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+40
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+24
*(*int32)(unsafe.Add(b,uint32(a)))=a+32
p=Fn11538(m,o,8794555,a)
b=m.M
q=m.ExcPending
if q!=0{goto c
}
if p!= -1{goto d
}
e:m.G0=a+48
return
c:return
d:f= *(*int64)(unsafe.Add(b,uint32(a)+40))
e= *(*int64)(unsafe.Add(b,uint32(a)+32))
g= *(*int64)(unsafe.Add(b,uint32(a)+24))
c=0
if f==c{d=c
goto a
}
if uint64(f-2147478848)<18446744071562068054{d=c
goto a
}
if uint64(e-13)<18446744073709551604{d=c
goto a
}
if uint64(g-32)<18446744073709551585{d=c
goto a
}
if f!= -4714{goto b
}
if uint64(e)<11{d=c
goto a
}
if e!=11{goto b
}
if uint64(g)<25{d=c
goto a
}
b:if f<0{goto f
}
k=4800
g:r=base.B2i32(uint64(e)<3)
h=base.I32_wrap_i64(k+f-base.I64_extend_i32_u(r))
i=100
j=base.I32_div_u_s(h,i)
if uint64(e)<3{goto h
}
l=65533
i:s=base.I32_div_u_s((base.I32_wrap_i64(l+e)*153+2)&65535,int32(5))
d=g+base.I64_extend_i32_u(int32(uint32((h-j*i)*1461)>>2))+int64(uint64(base.I64_extend_i32_u(j)*146097)>>2)+base.I64_extend_i32_u(s)-32045
a: *(*int32)(unsafe.Add(b,uint32(l1)+8))=4
*(*int64)(unsafe.Add(b,uint32(l1)))=d
goto e
f:k=4801
goto g
h:l=9
goto i
}
func Fn1100(m*base.Module,l0 int32,l1 int32){b:=m.M
var j,a,k,l,n,o,p int32
var e,f,g,c,h,i,d int64
j=m.G0
a=j-48
m.G0=a
k= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+40
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+24
*(*int32)(unsafe.Add(b,uint32(a)))=a+32
l=Fn11538(m,k,8794555,a)
b=m.M
n=m.ExcPending
if n!=0{goto c
}
if l!= -1{goto d
}
e:m.G0=a+48
return
c:return
d:e= *(*int64)(unsafe.Add(b,uint32(a)+40))
f= *(*int64)(unsafe.Add(b,uint32(a)+32))
g= *(*int64)(unsafe.Add(b,uint32(a)+24))
c=0
if e==c{d=c
goto a
}
if uint64(e-2147478848)<18446744071562068055{d=c
goto a
}
if uint64(f-13)<18446744073709551604{d=c
goto a
}
if uint64(g-32)<18446744073709551585{d=c
goto a
}
if e!= -4713{goto b
}
if f!=1{goto b
}
if g==1{d=c
goto a
}
b:if e<0{goto f
}
h=4800
g:o=base.B2i32(uint64(f)<3)
if uint64(f)<3{goto h
}
i=65533
i:p=base.I32_div_u_s((base.I32_wrap_i64(i+f)*153+2)&65535,int32(5))
d=g+int64(uint64((h+e-base.I64_extend_i32_u(o))*1461)>>2)+base.I64_extend_i32_u(p)-32083
a: *(*int32)(unsafe.Add(b,uint32(l1)+8))=4
*(*int64)(unsafe.Add(b,uint32(l1)))=d
goto e
f:h=4801
goto g
h:i=9
goto i
}
func Fn1105(m*base.Module,l0 int32,l1 int32){b:=m.M
var h,a,i,j,k int32
var e,f,g,d,c int64
h=m.G0
a=h-48
m.G0=a
i= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+40
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+24
*(*int32)(unsafe.Add(b,uint32(a)))=a+32
j=Fn11538(m,i,8794555,a)
b=m.M
k=m.ExcPending
if k!=0{return
}
if j!= -1{e= *(*int64)(unsafe.Add(b,uint32(a)+40))
f= *(*int64)(unsafe.Add(b,uint32(a)+32))
g= *(*int64)(unsafe.Add(b,uint32(a)+24))
d=0
if uint64(e-15)<18446744073709551602{c=d
}else{if uint64(f-14)<18446744073709551603{c=d
}else{if uint64(g-31)<18446744073709551586{c=d
}else{c=f*30+int64(uint64(e*1461)>>2)+g+2375444
}
}
}
*(*int32)(unsafe.Add(b,uint32(l1)+8))=4
*(*int64)(unsafe.Add(b,uint32(l1)))=c
}else{}
m.G0=a+48
return
}
func Fn1353(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,c,d,k,b,l,n,e,o,f,p,q,r,s int32
var g,t int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
c=0
if l0==c{b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
k= *_i32(a,uint32(d))
b=k
a:if b==0{goto e
}
n=int32(*_u8(a,uint32(l1)+8))
if n==1{goto f
}
e=l1
g:o= *_i32(a,uint32(e))
f= *_i32(a,uint32(b)+72)
if f!=0{goto h
}
b:r=Fn15578(m,o+20)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
*_i32(a,uint32(b)+72)=r
g=0
i:t=m.G0
m.G0=t+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:Fn1428(m,11,1)
a=m.M
l=m.ExcPending
if l==0{g= -1
goto i
}
c:return 0
f:e=28094516
goto g
h:p= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[p].(func(*base.Module,int32))(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
goto b
goto b
}
func Fn1581(m*base.Module,l0 int32)int32{a:=m.M
var c,k,q,d,g,e,l,h,i,j,n,r,o,f,p,s int32
var b int32
c=0
k= *_i32(a,uint32(l0)+32)
if k==c{b=c
goto a
}
q= *_i32(a,uint32(k)+4)
if q!=13{b=c
goto a
}
d= *_i32(a,uint32(l0)+36)
if d==0{b=c
goto a
}
g= *_i32(a,uint32(d)+16)
e= *(*int32)(unsafe.Add(a,_consts[8]))
if g==e{goto c
}
if g&1!=0{goto d
}
l=g
e:if l!=0{b=c
goto a
}
h= *_i32(a,uint32(d)+8)
if h==e{goto f
}
if h==0{goto g
}
if e==0{goto h
}
i=h
j=e
i:n=int32(*_u8(a,uint32(i)))
r=int32(*_u8(a,uint32(j)))
if n!=r{goto j
}
o=1
if n!=0{i=i+o
j=j+o
goto i
}
f=1
b:if f==0{b=c
goto a
}
p=1
s= *_i32(a,uint32(d)+16)
if s!=0{b=p
goto a
}
*_i32(a,uint32(d)+16)=e
b=p
a:return b
c:return 1
d:l=0
goto e
f:f=1
goto b
g:f=0
goto b
h:f=0
goto b
j:f=0
goto b
}
func Fn1582(m*base.Module,l0 int32){a:=m.M
var i,c,l,d,n,e,o,f,g,h,j,p,k,b,q,r int32
var s,t int32
i= *_i32(a,uint32(l0)+36)
if i==0{goto b
}
c= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(i)+12)
d=Fn15433(m,c,l)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
if d==0{goto c
}
e= *_i32(a,uint32(d)+8)
o= *_i32(a,uint32(l0)+36)
f= *_i32(a,uint32(o)+8)
if e==f{goto e
}
if e==0{goto f
}
if f==0{goto g
}
g=e
h=f
h:j=int32(*_u8(a,uint32(g)))
p=int32(*_u8(a,uint32(h)))
if j!=p{goto i
}
k=1
if j!=0{g=g+k
h=h+k
goto h
}
b=1
a:if b==0{goto c
}
*_i32(a,uint32(l0)+36)=d
return
b:return
c:q= *_i32(a,uint32(l0)+36)
r= *_i32(a,uint32(q)+12)
if r==0{goto b
}
s= *_i32(a,uint32(c)+32)
Fn15435(m,s,c)
a=m.M
t=m.ExcPending
if t==0{goto b
}
d:return
e:b=1
goto a
f:b=0
goto a
g:b=0
goto a
i:b=0
goto a
}
func Fn1653(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,d,h,i,j,k,l int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c-16))
if d==0{goto c
}
k= *_i32(a,uint32(d))
l=Fn15417(m,k,0)
a=m.M
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(l)
a:m.G0=b+16
return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto a
}
d:return
c:h= *_i32(a,uint32(c)+16)
i= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b))=i
Fn13876(m,0,9202913,b)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
goto a
goto a
}
func Fn1710(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,g,h,i,c,j,k,l,n,d,o int32
_=g
b=l0+48
e=int32(*_u8(a,uint32(b)+8))
if e!=0{goto b
}
f= *(*int32)(unsafe.Add(a,_consts[9]))
g=Fn11547(m,b,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b))
c=0
Fn1672(m,l0,i-16,c,c,c,10399824)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
if k!=2{goto b
}
l= *_i32(a,uint32(b))
Fn13207(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:d= *_i32(a,uint32(b))
o= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=d
return 0
a:return 0
}
func Fn1759(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,b,S,T,l,U,p,h,n,V,q,W,X,r,i int32
var s,Y,e,f,t,Z,o,u,v,aa,w,ab,x,y,z,j int32
var A,k,B,C,D,E,F,G,c,d,H,I,J,K,L,N int32
var O,P int32
var g,ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+88)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
g=0
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=g
*_i32(a,uint32(b)+32)=27974512
T=1
*_u8(a,uint32(b)+16)=uint8(T)
l=b+40
Fn13598(m,l,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
p=0
*_i32(a,uint32(l)+24)=p
h= *_i32(a,uint32(l0)+24)
if h==p{goto a
}
n=b+72
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[10]))
X= *_i32(a,uint32(W+q))
r=X
d:i= *_i32(a,uint32(r))
s=i+h<<4
Y=int32(*_u8(a,uint32(l0)))
if Y!=1{goto e
}
z=h&3
if z!=0{goto f
}
F=n
G=i
g:if uint32((h-1)&268435455)<3{goto a
}
c=F
d=G
h:ae= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=ae
af= *_i64(a,uint32(d))
*_i64(a,uint32(c))=af
H=24
ag= *_i64(a,uint32(d+H))
*_i64(a,uint32(c+H))=ag
I=16
ah= *_i64(a,uint32(d+I))
*_i64(a,uint32(c+I))=ah
J=40
ai= *_i64(a,uint32(d+J))
*_i64(a,uint32(c+J))=ai
K=32
aj= *_i64(a,uint32(d+K))
*_i64(a,uint32(c+K))=aj
L=48
ak= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=ak
N=56
al= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=al
O= -64
P=d-O
if P!=s{c=c-O
d=P
goto h
}
a:return l
b:return 0
c:r=l0+32
goto d
e:e=n
f=i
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
goto a
j:aa= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aa+1
goto k
f:j=n
A=z
k=i
l:ac= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=ac
ad= *_i64(a,uint32(k))
*_i64(a,uint32(j))=ad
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
func Fn1781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,h,i,j,e,k,f,l,g,n,b,c int32
d=0
if l3!=0{goto d
}
e:f=Fn15353(m,l0,l1,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f!=0{b=f
c=d
goto b
}
g=Fn1780(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if g!=0{b=g
c=d
goto b
}
c:b=0
c=14
b: *_i32(a,uint32(l2))=c
return b
d:h=Fn37990(m,l3,8792038)
a=m.M
if h==0{goto f
}
g:j=Fn37990(m,l3,8565601)
a=m.M
e=0
k=Fn37990(m,l1,9437078)
a=m.M
if base.B2i32(j==e)^base.B2i32(k==e)!=0{goto c
}
goto e
f:i=Fn37990(m,l1,8994066)
a=m.M
if i!=0{goto c
}
goto g
a:return 0
}
func Fn1798(m*base.Module,l0 int32){a:=m.M
var i,b,d,j,c,e,k,l,n,f,g,o,h,p,q,r int32
var s int32
Fn13313(m,l0+16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *_i32(a,uint32(l0)+72)
if b!=0{goto c
}
d:Fn11415(m,l0)
a=m.M
s=m.ExcPending
if s==0{return
}
a:return
c:d= *_i32(a,uint32(b)+20)
if d!=0{goto e
}
h=b
f:Fn13313(m,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+72)
Fn11459(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto d
e:j= *_i32(a,uint32(b)+16)
c=j
e=d<<5
g:k=int32(*_u8(a,uint32(c+8)))
if k!=0{goto h
}
b:f=32
g=e-f
if g!=0{c=c+f
e=g
goto g
}
o= *_i32(a,uint32(l0)+72)
h=o
goto f
h:l= *_i32(a,uint32(c))
Fn15359(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn1817(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,c,i,e,j,d,k,l,n,o int32
_=n
b= *_i32(a,uint32(l1))
f= *_i32(a,uint32(b)+16)
g=Fn37997(m,b+20)
a=m.M
if f!=g{goto b
}
c= *_i32(a,uint32(l0)+4)
if c==0{d=b
goto a
}
i= *_i32(a,uint32(c)+8)
e=i+1
if e==0{d=b
goto a
}
*_i32(a,uint32(c)+8)=e
j= *_i32(a,uint32(l1))
d=j
a:k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k))
n=Fn1785(m,l,0,8549002,d+20)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
return 0
b:Fn13880(m,8582133,0)
a=m.M
h=m.ExcPending
if h==0{return-1
}
c:return 0
}
func Fn1823(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,j,c,k,f,g,l,n,o,d,p,h,e,q,r,s int32
var i,t int32
_=r
b= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+27))
if j&8!=0{goto c
}
f=l0+48
if b!=0{goto d
}
g=0
e:l=Fn1821(m,g,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto f
}
g:return
c:c=0
Fn11503(m,10,b,c,c,c)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
d:g=f
goto e
f:o= *_i32(a,uint32(l0)+16)
d=o-80
Fn1813(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b!=0{goto h
}
b:Fn1822(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto g
h:h=b
e=f
i:q= *_i32(a,uint32(e))
r=Fn13309(m,d,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i=h-1
if i!=0{h=i
e=e+16
goto i
}
goto b
goto b
}
func Fn2003(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,P,Q,e,R,S,o,h,l,T,p,U,V,q,i,r int32
var W,f,g,s,X,n,t,u,Y,v,Z,w,x,y,j,z int32
var k,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,an int64
d= *(*int32)(unsafe.Add(a,_consts[11]))
P= *_i32(a,uint32(d)+24)
Q= *_i32(a,uint32(d)+16)
e=Fn11462(m,(P-int32(uint32(Q^-1)>>30)&1)<<4+48)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn13598(m,e,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
o=0
*_i32(a,uint32(e)+24)=o
h= *_i32(a,uint32(d)+24)
if h==o{goto b
}
l=e+32
T=int32(*_u8(a,uint32(d)+19))
if T&2==0{goto c
}
p= *_i32(a,uint32(d)+216)
if p==0{goto c
}
U= *(*int32)(unsafe.Add(a,_consts[10]))
V= *_i32(a,uint32(U+p))
q=V
d:i= *_i32(a,uint32(q))
r=i+h<<4
W=int32(*_u8(a,uint32(d)))
if W!=1{goto e
}
y=h&3
if y!=0{goto f
}
E=l
F=i
g:if uint32((h-1)&268435455)<3{goto b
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
b: *_i32(a,uint32(e)+20)=27974944
aa= *(*int32)(unsafe.Add(a,_consts[11]))
Fn11631(m,aa,e,8418371,3,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[11]))
Fn11631(m,ac,e,8884994,5,l1)
a=m.M
ad=m.ExcPending
if ad==0{return e
}
a:return 0
c:q=d+32
goto d
e:f=l
g=i
i:s=4
X= *_i32(a,uint32(g+s))
n= *_i32(a,uint32(g))
t=8
u= *_i32(a,uint32(g+t))
*_i32(a,uint32(f+t))=u
*_i32(a,uint32(f+s))=X
*_i32(a,uint32(f))=n
if u&65280!=0{goto j
}
k:v=12
Z= *_i32(a,uint32(g+v))
*_i32(a,uint32(f+v))=Z
w=16
x=g+w
if x!=r{f=f+w
g=x
goto i
}
goto b
j:Y= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Y+1
goto k
f:j=l
z=y
k=i
l:ae= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=ae
af= *_i64(a,uint32(k))
*_i64(a,uint32(j))=af
A=16
B=j+A
C=k+A
D=z-1
if D!=0{j=B
z=D
k=C
goto l
}
E=B
F=C
goto g
}
func Fn2019(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,b,h,i,j,c,k,e,d,l int32
if l2!=0{goto b
}
b=Fn11470(m,1,96)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn13459(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1))
c= *_i32(a,uint32(j-8))
k= *_i32(a,uint32(c)+40)
e=1
*_i32(a,uint32(c)+40)=k+e
*_i32(a,uint32(b)+64)=26961024
*_i64(a,uint32(b)+88)=0
*_i32(a,uint32(b)+84)=c
d= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+80)=d
l= *_i32(a,uint32(d))
*_i32(a,uint32(d))=l+e
return b
b:f= *(*int32)(unsafe.Add(a,_consts[12]))
Fn1920(m,f,9030014,0)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
}
func Fn2061(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,d,f,g,h,i,j,k,c int32
var l int64
e=m.G0
b=e-16
m.G0=b
d=int32(*_u8(a,uint32(l1)+8))
if d!=4{goto b
}
switch l2{case 0,3:goto c
default:c=28089048
}
a:m.G0=b+16
return c
b:f= *(*int32)(unsafe.Add(a,_consts[13]))
g= *_i32(a,uint32(d<<2)+uint32(_consts[14]))
*_i32(a,uint32(b))=g
Fn1920(m,f,8754563,b)
a=m.M
h=m.ExcPending
if h==0{c=0
goto a
}
d:return 0
c:i= *_i32(a,uint32(l0-8))
l= *_i64(a,uint32(l1))
j=Fn1965(m,i,l)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
c=j
goto a
}
func Fn2100(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l int32
var n int64
c=m.G0
b=c-32
m.G0=b
*_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+20)=0
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+20
e=Fn11538(m,d,8391719,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=b+32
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
n= *_i64(a,uint32(b)+24)
k= *_i32(a,uint32(b)+20)
Fn1927(m,j,n,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn2284(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b,f,g int32
a=l0
b:d=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
if uint32(d-9)<5{goto a
}
if d==32{goto a
}
e=Fn37997(m,a)
c=m.M
if e!=0{goto c
}
d:return a
a:a=a+1
goto b
c:b=a+e-1
e:f=int32(*(*uint8)(unsafe.Add(c,uint32(b))))
if base.B2i32(5<=uint32(f-9))&base.B2i32(f!=32)!=0{g=0
*(*uint8)(unsafe.Add(c,uint32(b+1)))=uint8(g)
goto d
}
b=b-1
goto e
}
func Fn2295(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,c,G,H,I,J,K,L,b,d,N,h,i,o,p,t int32
var q,u,v,r,e,f,g,w,x,y,j,k,z,A,s,B int32
var C,D,l,n,O,E,P int32
var Q int64
_=P
F=m.G0
c=F-16
m.G0=c
*(*int32)(unsafe.Add(a,_consts[15]))=0
Q=Fn37978(m,l2,c+12,8)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
H= *_i32(a,uint32(c)+12)
I=int32(*_u8(a,uint32(H)))
if I!=0{goto d
}
J= *(*int32)(unsafe.Add(a,_consts[15]))
if J!=0{goto d
}
*_i64(a,uint32(c))=Q
K=Fn11088(m,l0,l1,8442292,c)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
if 0<=K{goto e
}
d:b=9510960
if l1==0{goto f
}
d=l1-1
if(l0^b)&3!=0{goto g
}
if base.B2i32(d!=0)==0{l=l0
n=b
goto a
}
N=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if N==0{e=l0
f=b
g=d
goto b
}
if uint32(d)<4{e=l0
f=b
g=d
goto b
}
h=l0
i=b
o=d
h:p= *_i32(a,uint32(i))
t= -2139062144
if(16843008-p|p)&t!=t{w=h
x=i
y=o
goto i
}
*_i32(a,uint32(h))=p
q=4
u=h+q
v=i+q
r=o-q
if 3<uint32(r){h=u
i=v
o=r
goto h
}
e=u
f=v
g=r
b:if g==0{l=e
n=f
goto a
}
w=e
x=f
y=g
i:j=w
k=x
z=y
j:A=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(j))=uint8(A)
if A==0{l=j
n=k
goto a
}
s=1
B=j+s
C=k+s
D=z-s
if D!=0{j=B
k=C
z=D
goto j
}
l=B
n=C
a:O=0
*_u8(a,uint32(l))=uint8(O)
E=n
k:P=Fn37997(m,E)
a=m.M
e:m.G0=c+16
return l0
c:return 0
f:E=b
goto k
g:e=l0
f=b
g=d
goto b
}
func Fn2299(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,j,f,k,g,c,b,l,h,n,o,p,i,q,d,r int32
e=0
j=Fn37997(m,l0)
a=m.M
f=Fn13708(m,l0,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g= *_i32(a,uint32(l1))
if g==0{d=e
goto b
}
c=g
b=l1+4
d:l=Fn37997(m,c)
a=m.M
h=Fn13708(m,c,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn38006(m,f,h)
a=m.M
Fn11415(m,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto c
}
i= *_i32(a,uint32(b+4))
if i!=0{c=i
b=b+8
goto d
}
d=e
b:Fn11415(m,f)
a=m.M
r=m.ExcPending
if r==0{return d
}
a:return 0
c:q= *_i32(a,uint32(b))
d=q
goto b
goto c
}
func Fn2618(m*base.Module,l0 float64,l1 float64)float64{var b,a,c float64
b=float64(0)
if base.F64_lt(l0,b)!=0{a=base.F64_neg(l0)
}else{a=l0
}
if base.F64_le(a,float64(0.5))!=0{return base.F64_sub(float64(1),base.F64_mul(a,base.F64_add(a,a)))
}
if base.F64_le(a,float64(1.5))!=0{c=base.F64_add(base.F64_add(base.F64_mul(a,a),base.F64_mul(a,float64(-2.5))),float64(1.5))
}else{c=b
}
return c
}
func Fn2622(m*base.Module,l0 float64,l1 float64)float64{a:=m.M
var q,h,b,r,i,j,s,t,u,v,c,e,w,k,l,x float64
var y,z,A,d,n float64
var B,f,o,C,D,g,p,E int32
if base.F64_eq(l0,float64(0))!=0{n=float64(1)
}else{q=float64(0)
if base.F64_lt(l0,q)!=0{h=base.F64_neg(l0)
}else{h=l0
}
if base.F64_lt(h,l1)==0{n=q
}else{b=base.F64_mul(h,float64(3.141592653589793))
B=m.G0
f=B-16
m.G0=f
o=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(o)<=1072243195{if uint32(o)<1045430272{c=b
}else{r=Fn37865(m,b,float64(0),0)
a=m.M
c=r
}
}else{if 2146435072<=uint32(o){c=base.F64_sub(b,b)
}else{C=Fn37864(m,b,f)
a=m.M
i= *_f64(a,uint32(f)+8)
j= *_f64(a,uint32(f))
switch C&3-1{case 0:t=Fn37863(m,j,i)
a=m.M
c=t
case 1:u=Fn37865(m,j,i,1)
a=m.M
c=base.F64_neg(u)
case 2:v=Fn37863(m,j,i)
a=m.M
c=base.F64_neg(v)
default:s=Fn37865(m,j,i,1)
a=m.M
c=s
}
}
}
m.G0=f+16
e=base.F64_div(b,l1)
D=m.G0
g=D-16
m.G0=g
p=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32))&2147483647
if uint32(p)<=1072243195{if uint32(p)<1045430272{d=e
}else{w=Fn37865(m,e,float64(0),0)
a=m.M
d=w
}
}else{if 2146435072<=uint32(p){d=base.F64_sub(e,e)
}else{E=Fn37864(m,e,g)
a=m.M
k= *_f64(a,uint32(g)+8)
l= *_f64(a,uint32(g))
switch E&3-1{case 0:y=Fn37863(m,l,k)
a=m.M
d=y
case 1:z=Fn37865(m,l,k,1)
a=m.M
d=base.F64_neg(z)
case 2:A=Fn37863(m,l,k)
a=m.M
d=base.F64_neg(A)
default:x=Fn37865(m,l,k,1)
a=m.M
d=x
}
}
}
m.G0=g+16
n=base.F64_div(base.F64_mul(base.F64_mul(l1,c),d),base.F64_mul(base.F64_mul(h,b),float64(3.141592653589793)))
}
}
return n
}
func Fn2652(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,d,i,j,e,k,l,f,n,o,g,p,b int32
c=0
h= *_i32(a,uint32(l1))
d=m.T0[h].(func(*base.Module,int32)int32)(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d== -1{b=c
goto b
}
j= *_i32(a,uint32(l1))
e=m.T0[j].(func(*base.Module,int32)int32)(m,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e== -1{b=c
goto b
}
l= *_i32(a,uint32(l1))
f=m.T0[l].(func(*base.Module,int32)int32)(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if f== -1{b=c
goto b
}
o= *_i32(a,uint32(l1))
g=m.T0[o].(func(*base.Module,int32)int32)(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if g== -1{b=c
goto b
}
*_i32(a,uint32(l0))=e<<16|d<<24|f<<8|g
b=1
b:return b
a:return 0
}
func Fn2659(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j,c,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
b=f-224
m.G0=b
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+12)
m.T0[h].(func(*base.Module,int32,int32))(m,l0,b+16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b))=b+16
Fn2709(m,4,8623555,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c= *_i32(a,uint32(l0)+12)
Fn30352(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c!=0{goto c
}
Fn2709(m,3,9755846,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn37793(m,99)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:base.Wasm_trap_unreachable()
for{}
a:return
c:Fn14365(m,c,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn2684(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,j,e,f,g,k,l,n,h,o,i,p,b int32
var q,r,s int64
c=0
d=Fn37997(m,l2)
a=m.M
j=d+17
if uint32(l1)<=uint32(j){b=c
goto a
}
q= *_i64(a,uint32(l0))
r= *_i64(a,uint32(l0+8))
s=int64(*_u8(a,uint32(l0+16)))
if q^7381244140190130514|(r^7309475734889000041)|(s^32)!=0{b=c
goto a
}
e=0
if d==e{i=e
goto b
}
f=l0+17
g=l2
k=d
c:l=int32(*_u8(a,uint32(f)))
n=int32(*_u8(a,uint32(g)))
if l==n{goto d
}
i=l-n
b:if i!=0{b=c
goto a
}
p=int32(*_u8(a,uint32(l0+j)))
b=base.B2i32(p==0)
a:return b
d:h=1
o=k-h
if o!=0{f=f+h
g=g+h
k=o
goto c
}
i=e
goto b
}
func Fn2719(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b int32
if l1== -1{goto b
}
if l1< -1{goto a
}
c= *_i32(a,uint32(l0)+uint32(_consts[18]))
if c!=0{goto c
}
if 255<uint32(l1){goto a
}
b= *_i32(a,uint32(l0)+uint32(_consts[17]))
if b!= -1{goto d
}
e: *_i32(a,uint32(l0)+uint32(_consts[17]))=l1
*_i32(a,uint32(l0+l1<<2)+uint32(_consts[19]))=127
a:return
b: *_i32(a,uint32(l0)+uint32(_consts[17]))= -1
return
c: *_i32(a,uint32(l0)+uint32(_consts[17]))=l1
return
d: *_i32(a,uint32(l0+b<<2)+uint32(_consts[19]))=0
goto e
}
func Fn2724(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,i,j,d,k,l,n,o,p,b int32
c=0
e= *_i32(a,uint32(l0)+uint32(_consts[20]))
if l2<e{b=c
goto a
}
f= *_i32(a,uint32(l0)+uint32(_consts[21]))
if f<l2{b=c
goto a
}
g= *_i32(a,uint32(l0)+uint32(_consts[22]))
if l1<g{b=c
goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[23]))
if h<l1{b=c
goto a
}
i= *_i32(a,uint32(l0)+uint32(_consts[18]))
if i!=0{goto b
}
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n+l2<<2))
p=int32(*_u8(a,uint32(o+l1)))
b=p
a:return b
b:j= *_i32(a,uint32(l0)+uint32(_consts[24]))
d=2
k= *_i32(a,uint32(j+l2<<(uint(d)%32)))
l= *_i32(a,uint32(k+l1<<(uint(d)%32)))
return l
}
func Fn2910(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,f,g,j,h,i,k,e,l,c int32
d=0
if l1==d{c=d
goto a
}
b=Fn13251(m,l1,9072615,4)
a=m.M
if b==0{c=d
goto a
}
f=int32(*_u8(a,uint32(b)+8))
if f==10{goto b
}
h=b
i=f
c:if i&255==4{goto d
}
e=0
Fn10898(m,e,8192,9435162,e)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
c=e
a: *_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=c
return
b:g= *_i32(a,uint32(b))
j=int32(*_u8(a,uint32(g)+16))
h=g+8
i=j
goto c
d:k= *_i32(a,uint32(h))
c=k
goto a
e:return
}
func Fn3028(m*base.Module,l0 int32){a:=m.M
var d,e,b,i,j,k,f,l,c,g,n,h,o,p,q int32
d=l0-24
e=l0-20
b= *_i32(a,uint32(e))
if b!=0{goto b
}
c:c=l0-8
g= *_i32(a,uint32(c))
if g!=0{goto d
}
e:Fn13600(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
b:i= *_i32(a,uint32(d))
j= *_i32(a,uint32(i)+48)
if j!=0{goto f
}
f=b
g:Fn11415(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(e))=0
goto c
f:k=int32(*_u8(a,uint32(b-1)))
f=b-k
goto g
a:return
d:n= *_i32(a,uint32(d))
h= *_i32(a,uint32(n)+36)
if h!=0{goto h
}
i:o= *_i32(a,uint32(c))
Fn11415(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c))=0
goto e
h:base.MemoryFill(m,g,int32(0),h)
goto i
}
func Fn3156(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,j,k,c,l,b,d,n,o,p,q,r,e int32
var s int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
Fn3096(m,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+28)
if j!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
Fn3096(m,c-16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b= *_i32(a,uint32(c-8))
if b==0{goto e
}
o= *_i32(a,uint32(b)+64)
p= *_i32(a,uint32(o)+4)
q=m.T0[p].(func(*base.Module,int32)int32)(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto f
}
e=3
g: *_i32(a,uint32(l1)+8)=e
b:s=m.G0
m.G0=s+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:Fn11501(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
e:d=0
Fn13876(m,d,8641336,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
f:e=2
goto g
}
func Fn3442(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,i,j,b,d,k,e,l,n,o int32
Fn3096(m,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
c=Fn34278(m,124)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c!=0{goto c
}
d:Fn3422(m,l1,c,1)
a=m.M
o=m.ExcPending
if o==0{return
}
a:return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
c:j=m.G0
b=j-16
m.G0=b
d=Fn34213(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i64(a,uint32(d)+116)=4294967295
*_i32(a,uint32(d))=21352072
e=0
*_i32(a,uint32(b)+12)=e
l=Fn35804(m,e,e,0,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(d)+112)=l
m.G0=b+16
goto d
}
func Fn3474(m*base.Module,l0 int32)int32{a:=m.M
var g,h,b,i,d,j,k int32
var e,f,l,c,n int64
g= *_i32(a,uint32(l0)+112)
e=Fn35791(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
f=base.I64_extend32_s(e)
b= *_i32(a,uint32(l0)+112)
l= *_i64(a,uint32(b)+32)
c=f-l
if c<0{goto a
}
n=int64(*_i32(a,uint32(b)+28))
if n<=c{goto a
}
i= *_i32(a,uint32(b)+48)
d=base.I32_wrap_i64(c)
j=int32(*_u16(a,uint32(i+d<<1)))
if 56319<uint32(j){goto a
}
*_i32(a,uint32(b)+40)=d
c: *_i32(a,uint32(l0)+116)= -1
return base.I32_wrap_i64(e)
a:Fn35793(m,b,f)
a=m.M
k=m.ExcPending
if k==0{goto c
}
b:return 0
}
func Fn3504(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,d,h,b,c,i,e,j int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
d=Fn3107(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{goto c
}
d: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
j=0
*_u8(a,uint32(b+e))=uint8(j)
return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
c:base.MemoryCopy(m,e,d,b)
goto d
}
func Fn3675(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,c,l,d,n,o int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
g= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=b+12
h=Fn11538(m,f,9242667,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto b
}
j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(j))
c=k-24
l= *_i32(a,uint32(c))
if l==0{goto c
}
Fn3669(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+16
return
a:return
c:d=0
Fn13876(m,d,9048938,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn3944(m*base.Module,l0 int32){a:=m.M
var b,e,f,g,h,c,d int32
b= *_i32(a,uint32(l0)+28)
if b==0{}else{e= *_i32(a,uint32(b)+32)
if l0==e{f= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+32)=f
}else{}
g= *_i32(a,uint32(b)+36)
if g!=l0{}else{h= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+36)=h
}
}
c= *_i32(a,uint32(l0)+24)
d= *_i32(a,uint32(l0)+20)
if d!=0{*_i32(a,uint32(d)+24)=c
}else{}
if c!=0{*_i32(a,uint32(c)+20)=d
}else{}
*_i64(a,uint32(l0)+20)=0
*_i32(a,uint32(l0)+28)=0
return
}
func Fn4278(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,l,c,i,d,e,f,n,g,j,k int32
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h)+8)
if b==0{goto a
}
l= *_i32(a,uint32(h))
c=l+b<<2-4
i=b
c:d= *_i32(a,uint32(c))
e= *_i32(a,uint32(d)+12)
f= *_i32(a,uint32(d)+4)
if base.B2i32(l1==f)&base.B2i32(e==2)!=0{k=d
goto d
}
if 197<uint32(f){g=l2
goto b
}
if 7<uint32(e){g=l2
goto b
}
n= *_i32(a,uint32(f<<5+27810752+e<<2))
g=base.B2i32(n&l2!=0)
b:if g&1!=0{goto a
}
j=i-1
if j!=0{c=c-4
i=j
goto c
}
a:k=0
d:return k
}
func Fn4280(m*base.Module,l0 int32)int32{a:=m.M
var f,b,l,c,g,d,e,n,h,o,i,j,k int32
f= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(f)+8)
if b==0{goto a
}
l= *_i32(a,uint32(f))
c=l+b<<2-4
g=b
c:d= *_i32(a,uint32(c))
e= *_i32(a,uint32(d)+4)
if e&-2==142{goto d
}
b:h=8
if 197<uint32(e){i=h
goto e
}
o= *_i32(a,uint32(e<<5)+uint32(_consts[26]))
i=base.B2i32(o&h!=0)
e:if i&1!=0{goto a
}
j=g-1
if j!=0{c=c-4
g=j
goto c
}
a:k=0
f:return k
d:n= *_i32(a,uint32(d)+12)
if n==2{k=d
goto f
}
goto b
goto b
}
func Fn4302(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,g,h,c,i,j,k,d int32
e= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+48)=e
f= *_i32(a,uint32(l1)+40)
if f==2{b= *_i32(a,uint32(l1)+16)
g= *_i32(a,uint32(l1)+20)
if uint32(g)<=uint32(b){}else{h=int32(*_u8(a,uint32(b)))
if h!=10{}else{c=1
*_i32(a,uint32(l1)+16)=b+c
i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+c
}
}
*_i32(a,uint32(l0)+60)=0
j= *_i32(a,uint32(l1)+16)
k= *_i32(a,uint32(l1)+20)
d=base.B2i32(j==k)
}else{d=0
}
return d
}
func Fn4322(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,l,c,d,n,h,i,b,j,k,e int32
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+8)
if g!=0{goto b
}
c:b=0
if l2==b{e=b
goto a
}
j=b
k=b
d: *_i32(a,uint32(l2))=k
e=j
a:return e
b:l= *_i32(a,uint32(f))
c=l
d=0
e:n= *_i32(a,uint32(c))
if l1==n{goto f
}
i=d+1
if g!=i{c=c+4
d=i
goto e
}
goto c
f:h=1
if l2!=0{j=h
k=d
goto d
}
e=h
goto a
}
func Fn4339(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var g,a,f,i,h,j,c,b,k,l,n,d int32
g=0
if l1==g{d=g
goto a
}
a=l0
f=l0
d:i= *(*int32)(unsafe.Add(e,uint32(a)))
if i==46{goto e
}
c=f
f:b=a+4
if uint32(b)<uint32(l0+l1<<2){a=b
f=c
goto d
}
if uint32(b)<=uint32(c){goto g
}
b:l=Fn4340(m,c,b,l2)
e=m.M
n=m.ExcPending
if n!=0{goto c
}
d=l
a:return d
e:h=Fn4340(m,f,a,l2)
e=m.M
j=m.ExcPending
if j!=0{goto c
}
if h!=0{d=h
goto a
}
c=a+4
goto f
c:return 0
g:k= *(*int32)(unsafe.Add(e,uint32(b-4)))
if k!=46{d=0
goto a
}
goto b
goto b
}
func Fn4481(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,c,b,f,g,h,i,j,k,d,l int32
_=j
if l1==0{goto b
}
e=Fn13417(m,l1)
a=m.M
*_u8(a,uint32(l2+l3))=uint8(e)
c=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if c!=0{goto c
}
b=22467936
d:f=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if f==1{goto e
}
f:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(b)+4)
j=Fn13311(m,28087456,h,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g:if c!=0{goto h
}
d=22471312
i:Fn11075(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
b:return-1
c:b=22471312
goto d
e:g= *(*int32)(unsafe.Add(a,_consts[29]))
if g!=0{goto g
}
goto f
a:return 0
h:d=22467936
goto i
}
func Fn4600(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,d,j,k,l,n,b,e,o,p,q,c,r int32
_=p
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i=int32(*_u8(a,uint32(l0)+28))
if i&15!=0{goto d
}
e:b=0
*_i32(a,uint32(l0)+28)=b
e= *_i32(a,uint32(l0)+20)
if e==b{c=b
goto a
}
o= *_i32(a,uint32(l0)+24)
p=m.T0[e].(func(*base.Module,int32)int32)(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=b
a:r=m.G0
m.G0=r+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:d= -1
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+16)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,d,j)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l<0{c=d
goto a
}
goto e
b:return 0
}
func Fn4609(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,d,j,k,l,n,b,e,o,p,q,c,r int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i=int32(*_u8(a,uint32(l0)+28))
if i&15!=0{goto d
}
e:b=0
*_i32(a,uint32(l0)+28)=b
e= *_i32(a,uint32(l0)+20)
if e==b{c=b
goto a
}
o= *_i32(a,uint32(l0)+24)
p=m.T0[e].(func(*base.Module,int32)int32)(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=p
a:r=m.G0
m.G0=r+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:d= -1
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+16)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,d,j)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l<0{c=d
goto a
}
goto e
b:return 0
}
func Fn4625(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,d,j,k,l,n,b,e,o,p,q,c,r int32
_=p
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+28)
if i==17{goto d
}
e:b=0
*_i32(a,uint32(l0)+28)=b
e= *_i32(a,uint32(l0)+20)
if e==b{c=b
goto a
}
o= *_i32(a,uint32(l0)+24)
p=m.T0[e].(func(*base.Module,int32)int32)(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=b
a:r=m.G0
m.G0=r+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:d= -1
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+16)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,d,j)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l<0{c=d
goto a
}
goto e
b:return 0
}
func Fn4927(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,c,f,g,e,h,i,j,k int32
b= *_i32(a,uint32(l0)+16)
d=b-24688
c= *_i32(a,uint32(d))
if c!=0{goto c
}
d: *_i32(a,uint32(b-24684))=0
Fn13803(m,b-24680)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b-4))
Fn4899(m,b-16440,base.B2i32(j!=0))
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
c:f=int32(*_u8(a,uint32(c)+4))
if f&64!=0{goto b
}
g= *_i32(a,uint32(c))
e=g-1
*_i32(a,uint32(c))=e
if e!=0{goto b
}
Fn11415(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b: *_i32(a,uint32(d))=0
goto d
a:return
}
func Fn4973(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,h,d,i,j,c,k,l,e,n int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
b=Fn11470(m,1,20)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=Fn10649(m,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b))=d
if d==0{goto c
}
c=Fn11470(m,1,12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(c)+8)=1
*_i32(a,uint32(c))=b
l= *(*int32)(unsafe.Add(a,_consts[30]))
e=Fn5112(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=e
*_i32(a,uint32(e-8))=c
return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
c:Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
}
func Fn5059(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,c,g,e,h,f int32
d= *(*int32)(unsafe.Add(a,_consts[31]))
if d!=0{goto a
}
f=1
b: *_i32(a,uint32(l1)+8)=f
return 0
a:b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{goto d
}
e: *_i32(a,uint32(l1))=c
h=0
*_u8(a,uint32(b+e))=uint8(h)
f=262
goto b
c:return 0
d:base.MemoryCopy(m,e,d,b)
goto e
}
func Fn5103(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,d,e,f,h,i,j,c int32
var k int64
g=m.G0
b=g-16
m.G0=b
d= *_i32(a,uint32(l0))
if d!=0{goto b
}
c:f= -1
if l2!=0{c=f
goto a
}
h= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b))=i
Fn13876(m,0,9048228,b)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
c=f
a:m.G0=b+16
return c
e:k=int64(*_i32(a,uint32(e)+32))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
c=0
goto a
b:e= *_i32(a,uint32(d))
if e!=0{goto e
}
goto c
d:return 0
}
func Fn5107(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var t,u,v,e,f,w,k,g,l,b,c,n,x,y,o,h int32
var p,i,d,z,A,B,C,q,D,E,r,F int32
var s,G,H,j,I int64
_=G
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
m.G0=v-32
e= *_i32(a,uint32(l0-4))
if e==0{goto b
}
s= *_i64(a,uint32(l1)+8)
if s==0{goto g
}
j=s
h:f= *_i32(a,uint32(e)+16)
w= *_i32(a,uint32(e)+12)
k= *_i32(a,uint32(f+(w|base.I32_wrap_i64(j))<<2))
if k== -1{goto i
}
g=k+f
l= *_i32(a,uint32(g)+24)
if l==l1{i=g
goto c
}
b=g
c=l
j:I= *_i64(a,uint32(b)+16)
if I!=j{goto a
}
if c==0{goto a
}
n= *_i32(a,uint32(c)+16)
x= *_i32(a,uint32(l1)+16)
if n!=x{goto a
}
y=Fn37983(m,c+20,l1+20,n)
a=m.M
if y==0{i=b
goto c
}
a:o= *_i32(a,uint32(b)+12)
if o== -1{goto k
}
h=o+f
p= *_i32(a,uint32(h)+24)
if p!=l1{b=h
c=p
goto j
}
i=h
c:d=i
d:if d==0{goto b
}
z= *_i32(a,uint32(d))
A= *_i32(a,uint32(z))
B=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,l0-8,l4,base.B2i32(l2==3))
a=m.M
C=m.ExcPending
if C!=0{goto e
}
if B!=0{goto l
}
q=l4
m:r=q
n:F=m.G0
m.G0=F+32
return r
f:base.Wasm_trap_unreachable()
for{}
b:D=Fn13554(m,l0,l1,l2,l3,l4)
a=m.M
E=m.ExcPending
if E!=0{goto e
}
r=D
goto n
g:G=Fn13772(m,l1)
a=m.M
H= *_i64(a,uint32(l1)+8)
j=H
goto h
i:d=0
goto d
k:d=0
goto d
e:return 0
l:q=28089048
goto m
}
func Fn5157(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,w,x,y,z,c,b,d,h,i,j,A,k,l,n,o int32
var p,e,q,r,s,t,B,u,f,g,C int32
v=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if v==1{goto d
}
c=l1+20
a:b=c+1
d=int32(*_i8(a,uint32(c)))
h=d&255
if h==32{c=b
goto a
}
if 4294967290<uint32(d-14){c=b
goto a
}
i=1
switch h-43{case 0:j=i
goto b
default:case 2:goto e
}
k=b-1
l=d
n=i
f:o=0
p=l-48
if uint32(p)<=9{goto g
}
f=o
h:if n!=0{goto i
}
g=f
j:if g<=7{goto k
}
*_i64(a,uint32(l2+l3))=base.I64_extend_i32_u(g)<<20
return 0
d:w= *(*int32)(unsafe.Add(a,_consts[33]))
x=Fn37990(m,w,8817738)
a=m.M
if x==0{goto l
}
Fn5134(m,2,9802552,0)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
return-1
l:Fn5134(m,2,9777482,0)
a=m.M
y=m.ExcPending
if y==0{return-1
}
c:return 0
b:A=int32(*_i8(a,uint32(b)))
k=b
l=A
n=j
goto f
e:j=0
goto b
g:e=k+1
q=p
r=o
m:s=10
t=r*s-q
B=int32(*_i8(a,uint32(e)))
u=B-48
if uint32(u)<uint32(s){e=e+1
q=u
r=t
goto m
}
f=t
goto h
i:g=0-f
goto j
k:Fn5134(m,2,9817584,0)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
return-1
}
func Fn5163(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,f,g,b,h,i,d,j,k,l int32
if l1==0{goto c
}
Fn13619(m,l0+4)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
d:Fn13313(m,l0+160)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn13313(m,l0+216)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b= *_i32(a,uint32(l0))
if b==0{goto b
}
h=int32(*_u8(a,uint32(b)+4))
if h&64!=0{goto b
}
i= *_i32(a,uint32(b))
d=i-1
*_i32(a,uint32(b))=d
if d!=0{goto b
}
Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:Fn5164(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11415(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
c:c=0
*_i32(a,uint32(l0)+236)=c
*_i32(a,uint32(l0)+180)=c
goto d
a:return
}
func Fn5237(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g,h,i,j,k int64
c=0
f= *_i64(a,uint32(l0)+288)
if f==0{b=c
goto a
}
g= *(*int64)(unsafe.Add(a,_consts[34]))
if g!=0{goto b
}
c:d=Fn5236(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
if d== -1{b= -1
goto a
}
j= *(*int64)(unsafe.Add(a,_consts[34]))
k= *(*int64)(unsafe.Add(a,_consts[35]))
*_i64(a,uint32(l0)+352)=j+k
b=0
a:return b
b:h= *_i64(a,uint32(l0)+352)
i= *(*int64)(unsafe.Add(a,_consts[35]))
if i<=h{b=c
goto a
}
goto c
d:return 0
}
func Fn5355(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var k,c,l,e,n,o,p,f,g,q,h,i,r,s,t,j int32
var a,u,d int32
k=m.G0
c=k-16
m.G0=c
l=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+8)))
switch l-2{case 0:goto d
case 1:goto e
case 2:goto f
default:}
f=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+8)))
if f==10{goto g
}
h=l1
i=f
h:switch i&255-2{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
case 4:goto m
case 5:goto n
case 6:goto o
case 7:goto p
case 8,9,13,15:goto q
case 10:goto r
case 11:goto s
case 12:goto t
case 14:goto u
case 16:goto v
case 17:goto w
default:j=8793884
}
x:a=j
a: *(*int32)(unsafe.Add(b,uint32(c)))=a
Fn13878(m,8756936,c)
b=m.M
u=m.ExcPending
if u!=0{goto c
}
d=0
b:m.G0=c+16
return d
f:o=Fn13668(m,l1)
b=m.M
p=m.ExcPending
if p!=0{goto c
}
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(o)
d=1
goto b
d:n=0
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(n)
d=1
goto b
e:e=1
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(e)
d=e
goto b
c:return 0
v:j=8787396
goto x
j:a=8879606
goto a
i:a=8905609
goto a
q:base.Wasm_trap_unreachable()
for{}
w:a=8524527
goto a
u:a=9023364
goto a
t:a=9017202
goto a
n:a=8423666
goto a
s:a=8952703
goto a
r:a=8952984
goto a
p:a=8987399
goto a
m:a=8850815
goto a
l:a=8524692
goto a
k:a=8482294
goto a
o:r= *(*int32)(unsafe.Add(b,uint32(h)))
s= *(*int32)(unsafe.Add(b,uint32(r)+16))
t= *(*int32)(unsafe.Add(b,uint32(s)+4))
a=t+20
goto a
g:g= *(*int32)(unsafe.Add(b,uint32(l1)))
q=int32(*(*uint8)(unsafe.Add(b,uint32(g)+16)))
h=g+8
i=q
goto h
}
func Fn5393(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,c,g,h,i,j int32
var k int64
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(c-32))
if g==0{goto c
}
k= *_i64(a,uint32(c-24))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
a:m.G0=b+16
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{goto a
}
d:return
c:h= *_i32(a,uint32(c)+16)
i= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b))=i+20
Fn13876(m,0,9022203,b)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
goto a
goto a
}
func Fn5398(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,c,g,h,i,j int32
var k int64
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(c-32))
if g==0{goto c
}
k=int64(*_i32(a,uint32(c+-64)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
a:m.G0=b+16
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{goto a
}
d:return
c:h= *_i32(a,uint32(c)+16)
i= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b))=i+20
Fn13876(m,0,9022203,b)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
goto a
goto a
}
func Fn5537(m*base.Module,l0 int32)int32{a:=m.M
var k,s,l,n,g,b,h,c,i,t,u,j,o,p,q,d int32
var e,v,w,x,r,y,z,f,A,B,C,D,E,F int32
k=0
if l0==k{goto c
}
s=int32(*_u8(a,uint32(l0)))
if s==0{goto a
}
l=9361858
n=int32(*_u8(a,uint32(l0)))
if n!=0{goto e
}
q=l
f:d=q
e=0
d:v=Fn37838(m,e)
a=m.M
w=int32(*_u8(a,uint32(d)))
x=Fn37838(m,w)
a=m.M
if v-x==0{goto g
}
z=Fn37990(m,l0,9360528)
a=m.M
if z==0{goto a
}
f=Fn10879(m,l0,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if f==0{goto c
}
B=Fn10881(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B==0{goto h
}
Fn11415(m,f)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
c:return k
a:E=Fn11471(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
return E
e:g=l0+1
b=l
h=4
c=n
i:i=int32(*_u8(a,uint32(b)))
if i==0{d=b
e=c
goto d
}
if h==0{d=b
e=c
goto d
}
if c!=i{goto j
}
k:j=1
o=b+j
p=int32(*_u8(a,uint32(g)))
if p!=0{g=g+j
b=o
h=h-j
c=p
goto i
}
q=o
goto f
j:t=Fn37838(m,c)
a=m.M
u=Fn37838(m,i)
a=m.M
if t!=u{d=b
e=c
goto d
}
goto k
g:r= *(*int32)(unsafe.Add(a,_consts[36]))
if r==0{goto a
}
y=int32(*_u8(a,uint32(r)))
if y!=0{goto c
}
goto a
b:return 0
h:return f
}
func Fn5561(m*base.Module,l0 int32,l1 int64,l2 int32)int32{b:=m.M
var e,l,c,n,f,g,o,h,i,p,q,r,j,a,s,t int32
var u,v,w,x,d int32
var k int64
e=0
l=m.G0
c=l-16
m.G0=c
if l1!=1004{d=e
goto b
}
n=int32(*(*uint8)(unsafe.Add(b,uint32(l2)+8)))
if n!=4{goto d
}
k= *(*int64)(unsafe.Add(b,uint32(l2)))
if 3<=uint64(k){goto e
}
u= *(*int32)(unsafe.Add(b,uint32(l0)+4))
v= *(*int32)(unsafe.Add(b,uint32(u)+4))
w=Fn23030(m,v,base.I32_wrap_i64(k))
b=m.M
x=m.ExcPending
if x!=0{goto c
}
d=base.B2i32(w==0)
b:m.G0=c+16
return d
d:f=int32(*(*uint8)(unsafe.Add(b,uint32(l2)+8)))
if f==10{goto f
}
h=l2
i=f
g:switch i&255-2{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
case 8,9,13,15:goto p
case 10:goto q
case 11:goto r
case 12:goto s
case 14:goto t
case 16:goto u
case 17:goto v
default:j=8793884
}
w:a=j
a: *(*int32)(unsafe.Add(b,uint32(c)))=a
Fn13878(m,8753079,c)
b=m.M
s=m.ExcPending
if s!=0{goto c
}
d=e
goto b
u:j=8787396
goto w
i:a=8879606
goto a
h:a=8905609
goto a
p:base.Wasm_trap_unreachable()
for{}
v:a=8524527
goto a
t:a=9023364
goto a
s:a=9017202
goto a
m:a=8423666
goto a
r:a=8952703
goto a
q:a=8952984
goto a
o:a=8987399
goto a
l:a=8850815
goto a
k:a=8524692
goto a
j:a=8482294
goto a
n:p= *(*int32)(unsafe.Add(b,uint32(h)))
q= *(*int32)(unsafe.Add(b,uint32(p)+16))
r= *(*int32)(unsafe.Add(b,uint32(q)+4))
a=r+20
goto a
f:g= *(*int32)(unsafe.Add(b,uint32(l2)))
o=int32(*(*uint8)(unsafe.Add(b,uint32(g)+16)))
h=g+8
i=o
goto g
c:return 0
e:Fn13880(m,8539963,0)
b=m.M
t=m.ExcPending
if t!=0{goto c
}
d=e
goto b
}
func Fn5767(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,c,g,h,d,i,j,k,b,l,n int32
_=j
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
c= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(c)+20)
h= *_i32(a,uint32(g))
d= *_i32(a,uint32(c-h))
if d==0{goto b
}
b= *_i32(a,uint32(d))
*_i32(a,uint32(l1))=b
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{goto c
}
n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=n+1
*_i32(a,uint32(l1)+8)=262
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
d:return
b:i= *(*int32)(unsafe.Add(a,_consts[37]))
j=Fn11991(m,i,0,8520894,0)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
return
c: *_i32(a,uint32(l1)+8)=6
return
}
func Fn5904(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,b,g,h,i,j,k,l,e,n,o,d int32
_=n
c=0
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(l2))=c
g=Fn5897(m,l1,l2,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{d=c
goto b
}
i=Fn5888(m,l1,0,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto c
}
k= *_i32(a,uint32(l1)+48)
l= *_i32(a,uint32(l0))
e=20
*_i32(a,uint32(b)+4)=l+e
*_i32(a,uint32(b))=k+e
n=Fn13850(m,l2,4096,9587216,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=c
b:m.G0=b+16
return d
a:return 0
c:d=l1
goto b
}
func Fn5954(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,w,af,f,x,d,ag,y,g,z,b,A,B,ah,C int32
var o,D,E,h,F,G,ai,i,H,I,aj,J,K,ak,p,L int32
var j,q,e,al,N,O,P,k,am,Q,R,c,S,r,an,T int32
var l,U,V,s,W,X,ao,n,Y,Z,ap,aa,aq,ar,t,ab int32
var ac,ad,ae int32
u= *_i32(a,uint32(l1))
if 624<=uint32(u){v=0
w= *_i32(a,uint32(l1)+8)
af= *_i32(a,uint32(l1)+4)
if af!=0{j=v
q=w
for{e=l1+j
al= *_i32(a,uint32(e+1596))
N=0
O=1
P=e+12
k= *_i32(a,uint32(P))
*_i32(a,uint32(e+8))=al^(N-q&O)&-1727483681^int32(uint32(k&2147483646|q&-2147483648)>>(uint(O)%32))
if base.B2i32(j==904)==N{am= *_i32(a,uint32(e+1600))
Q=1
R= *_i32(a,uint32(e+16))
*_i32(a,uint32(P))=am^(0-k&Q)&-1727483681^int32(uint32(R&2147483646|k&-2147483648)>>(uint(Q)%32))
j=j+8
q=R
continue
}
break
break
}
c=e-896
S= -396
r=k
for{an= *_i32(a,uint32(c))
T=0
l=1
U= -1727483681
V=c+912
s= *_i32(a,uint32(V))
W=2147483646
X= -2147483648
*_i32(a,uint32(c+908))=an^(T-r&l)&U^int32(uint32(s&W|r&X)>>(uint(l)%32))
ao= *_i32(a,uint32(c+4))
n= *_i32(a,uint32(c+916))
*_i32(a,uint32(V))=ao^(T-s&l)&U^int32(uint32(n&W|s&X)>>(uint(l)%32))
Y=c+8
Z=S+2
if Z!=0{c=Y
S=Z
r=n
continue
}
break
break
}
ap= *_i32(a,uint32(Y))
aa=1
aq= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(c+916))=ap^(0-n&aa)&-1727483681^int32(uint32(aq&2147483646|n&-2147483648)>>(uint(aa)%32))
}else{f=v
x=w
for{d=l1+f
ag= *_i32(a,uint32(d+1596))
y=d+12
g= *_i32(a,uint32(y))
z=1
*_i32(a,uint32(d+8))=ag^int32(uint32(g&2147483646|x&-2147483648)>>(uint(z)%32))^(0-g&z)&-1727483681
if f==904{break
}
ak= *_i32(a,uint32(d+1600))
p= *_i32(a,uint32(d+16))
L=1
*_i32(a,uint32(y))=ak^int32(uint32(p&2147483646|g&-2147483648)>>(uint(L)%32))^(0-p&L)&-1727483681
f=f+8
x=p
continue
break
}
b=d-896
A= -396
B=g
for{ah= *_i32(a,uint32(b))
C=b+912
o= *_i32(a,uint32(C))
D=2147483646
E= -2147483648
h=1
F=0
G= -1727483681
*_i32(a,uint32(b+908))=ah^int32(uint32(o&D|B&E)>>(uint(h)%32))^(F-o&h)&G
ai= *_i32(a,uint32(b+4))
i= *_i32(a,uint32(b+916))
*_i32(a,uint32(C))=ai^int32(uint32(i&D|o&E)>>(uint(h)%32))^(F-i&h)&G
H=b+8
I=A+2
if I!=0{b=H
A=I
B=i
continue
}
break
break
}
aj= *_i32(a,uint32(H))
J= *_i32(a,uint32(l1)+8)
K=1
*_i32(a,uint32(b+916))=aj^int32(uint32(J&2147483646|i&-2147483648)>>(uint(K)%32))^(0-J&K)&-1727483681
}
*_i32(a,uint32(l1))=0
ar= *_i32(a,uint32(l1))
t=ar
}else{t=u
}
*_i64(a,uint32(l0)+8)=4
*_i32(a,uint32(l1))=t+1
ab= *_i32(a,uint32(l1+t<<2)+8)
ac=int32(uint32(ab)>>11)^ab
ad=ac<<7&-1658038656^ac
ae=ad<<15&-272236544^ad
*_i64(a,uint32(l0))=base.I64_extend_i32_u(int32(uint32(ae)>>18)^ae)
return
}
func Fn6034(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,s,j,an,ao,t,u,ap,S,aq,v,w,ar,T,x,y int32
var k,l,e,as,U,at,z,A,au,V,av,B,C,aw,W,p int32
var X,f,n,c,g,ax,Y,ay,D,E,az,Z,aA,F,G,aB int32
var aa,d,ab,aC,aD,H,I,aE,ac,J,K,aF,ad,h,aG,aH int32
var ae,L,af,ag,N,i,O,o,ah,P,ai,aj,q,r,ak,al int32
var aI,am,aJ,Q,R int32
b= *(*int32)(unsafe.Add(a,_consts[38]))
if l1==0{goto k
}
l:y=b+32
m:k=0
l= *_i32(a,uint32(b)+20)
e= *_i32(a,uint32(y))
as= *_i32(a,uint32(b)+8)
U=as&4
if U!=0{goto n
}
if uint32(l)<=uint32(e){f=k
goto a
}
av= *_i32(a,uint32(b)+16)
B=e
C=av+e<<5+8
o:aw=int32(*_u8(a,uint32(C)))
if aw!=0{p=B
goto f
}
W=B+1
if l!=W{B=W
C=C+32
goto o
}
f=k
a:n=f
p:if n==0{goto q
}
c= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(y))
ax= *_i32(a,uint32(b)+8)
Y=ax&4
if Y!=0{goto r
}
if uint32(c)<=uint32(g){goto b
}
aA= *_i32(a,uint32(b)+16)
F=g
G=aA+g<<5+8
s:aB=int32(*_u8(a,uint32(G)))
if aB!=0{d=F
goto g
}
aa=F+1
if c!=aa{F=aa
G=G+32
goto s
}
b:aG=int32(*_u8(a,uint32(n)+8))
if aG!=6{goto t
}
u:ae= *_i32(a,uint32(n))
L=ae+20
af=Fn37997(m,l0)
a=m.M
if af==0{goto v
}
ag=int32(*_u8(a,uint32(L)))
if ag==0{goto w
}
N=ae+21
i=l0
O=af-1
o=ag
x:ah=int32(*_u8(a,uint32(i)))
if o!=ah{q=i
r=o
goto d
}
if ah==0{q=i
r=o
goto d
}
if O==0{q=i
r=o
goto d
}
P=1
ai=i+P
aj=int32(*_u8(a,uint32(N)))
if aj!=0{N=N+P
i=ai
O=O-P
o=aj
goto x
}
q=ai
r=0
d:ak=q
al=r
y:aI=int32(*_u8(a,uint32(ak)))
am=al-aI
z:if am!=0{goto m
}
aJ=Fn37997(m,L)
a=m.M
Q=aJ+1
R=Fn38022(m,Q)
a=m.M
if R==0{goto h
}
if Q==0{goto h
}
base.MemoryCopy(m,R,L,Q)
h:return R
k:s=b+32
j= *_i32(a,uint32(b)+20)
an=int32(*_u8(a,uint32(b)+8))
if an&4!=0{goto A
}
if j!=0{goto B
}
*_i32(a,uint32(s))=0
i:goto l
e: *_i32(a,uint32(s))=x
goto i
j:x=j
goto e
B:aq= *_i32(a,uint32(b)+16)
v=0
w=aq+8
C:ar=int32(*_u8(a,uint32(w)))
if ar!=0{x=v
goto e
}
T=v+1
if j!=T{v=T
w=w+32
goto C
}
goto j
D:ao= *_i32(a,uint32(b)+16)
t=0
u=ao+8
E:ap=int32(*_u8(a,uint32(u)))
if ap!=0{x=t
goto e
}
S=t+1
if j!=S{t=S
u=u+16
goto E
}
goto j
A:if j!=0{goto D
}
*_i32(a,uint32(s))=0
goto i
f:if uint32(l)<=uint32(p){f=k
goto a
}
X= *_i32(a,uint32(b)+16)
if U!=0{goto F
}
f=X+p<<5
goto a
n:if uint32(l)<=uint32(e){f=k
goto a
}
at= *_i32(a,uint32(b)+16)
z=e
A=at+e<<4+8
G:au=int32(*_u8(a,uint32(A)))
if au!=0{p=z
goto f
}
V=z+1
if l!=V{z=V
A=A+16
goto G
}
f=k
goto a
F:n=X+p<<4
goto p
q:return 0
g:if uint32(c)<=uint32(d){goto b
}
ab=c-1
if Y!=0{goto H
}
if d==ab{h=c
goto c
}
aD= *_i32(a,uint32(b)+16)
J=aD+d<<5+40
K=d+1
I:aF=int32(*_u8(a,uint32(J)))
if aF==0{goto J
}
h=K
c: *_i32(a,uint32(y))=h
goto b
r:if uint32(c)<=uint32(g){goto b
}
ay= *_i32(a,uint32(b)+16)
D=g
E=ay+g<<4+8
K:az=int32(*_u8(a,uint32(E)))
if az!=0{d=D
goto g
}
Z=D+1
if c!=Z{D=Z
E=E+16
goto K
}
goto b
L:H=aC+d<<4+24
I=d+1
M:aE=int32(*_u8(a,uint32(H)))
if aE==0{goto N
}
h=I
goto c
H:if d==ab{h=c
goto c
}
aC= *_i32(a,uint32(b)+16)
goto L
N:ac=I+1
if ac!=c{H=H+16
I=ac
goto M
}
h=c
goto c
J:ad=K+1
if ad!=c{J=J+32
K=ad
goto I
}
h=c
goto c
t:Fn13646(m,n)
a=m.M
aH=m.ExcPending
if aH==0{goto u
}
return 0
v:am=0
goto z
w:ak=l0
al=0
goto y
}
func Fn6597(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,j,e,b,k,l,f,d,n,g,o,p int32
var q,h,c,r int64
i= *_i32(a,uint32(l0)+120)
if i!=2{goto b
}
j=m.G0
e=48
b=j-e
m.G0=b
k=Fn14975(m,b,l3,l4,0)
a=m.M
l= *_i32(a,uint32(b)+20)
q= *_i64(a,uint32(b))
m.G0=b+e
if l!=1{goto d
}
h=0
e:if k!=0{goto f
}
c=h
g:if 2147483647<uint64(c){goto b
}
f=base.I32_wrap_i64(c)
d=Fn11462(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=Fn14978(m,d,f,l3,l4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l2))=g
if base.B2i32(4294967176<uint32(g))==0{goto h
}
c:Fn11415(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b: *_i32(a,uint32(l2))=l4
*_i32(a,uint32(l1))=l3
return 0
i: *_i32(a,uint32(l1))=d
return 1
d:h=q
goto e
f:c= -2
goto g
a:return 0
h:r=int64(*_u32(a,uint32(l2)))
if c==r{goto i
}
goto c
goto c
}
func Fn6612(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var d,e,f,b,g,h,c,i,j int32
var k,l,n int64
d=int32(*_u8(a,uint32(l0)+8))
switch d-1{case 0:goto a
default:case 5:goto b
}
l= *_i64(a,uint32(l0))
*_u8(a,uint32(l1))=uint8(base.B2i32(l==0))
n= *_i64(a,uint32(l0))
return n
b:b= *_i32(a,uint32(l0))
g= *_i32(a,uint32(b)+16)
if g==1{goto c
}
c=0
d: *_u8(a,uint32(l1))=uint8(c)
i= *_i32(a,uint32(l0))
k=Fn37978(m,i+20,0,10)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
return k
a:Fn13640(m,l0)
a=m.M
e=m.ExcPending
if e==0{f=0
*_u8(a,uint32(l1))=uint8(f)
return 0
}
e:return 0
c:h=int32(*_u8(a,uint32(b)+20))
c=base.B2i32(h==48)
goto d
}
func Fn6698(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,f,g,h,i,j,c,k,d,l,n,o int32
b=Fn11435(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn13254(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=f
h=Fn6695(m,l0,l1,9195952,4,b,4982)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h<0{goto c
}
d:return
a:return
c:j=int32(*_u8(a,uint32(b)+9))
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
b:Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
}
func Fn6704(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,f,g,h,i,j,c,k,d,l,n,o int32
b=Fn11435(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn13254(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=f
h=Fn6702(m,l0,l1,9174068,6,b,4984)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto c
}
d:return
a:return
c:j=int32(*_u8(a,uint32(b)+9))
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
b:Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
}
func Fn7029(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,b,e,h,f,i,g,j int32
if l0!=0{goto c
}
d:return
c:if l1!=0{goto e
}
f:Fn11415(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto d
e:d=l1
c=l0
g:b= *_i32(a,uint32(c))
e= *_i32(a,uint32(b)+4)
if e&64!=0{goto a
}
h= *_i32(a,uint32(b))
f=h-1
*_i32(a,uint32(b))=f
if f!=0{goto a
}
if e&128!=0{goto h
}
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:g=d-1
if g!=0{d=g
c=c+4
goto g
}
goto f
h:Fn38023(m,b)
a=m.M
goto a
b:return
}
func Fn7078(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j,k,l int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto c
}
k= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(k+int32(uint32(l)>>14)&1)
d:return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
c:c= *(*int32)(unsafe.Add(a,_consts[39]))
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
i= *(*int32)(unsafe.Add(a,_consts[40]))
if h==i{goto d
}
goto a
goto a
}
func Fn7086(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,c,h,i,j,k,b,l,n int32
_=i
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f-32))
c= *_i32(a,uint32(g)+48)
if c==0{goto b
}
k= *_i32(a,uint32(c)+12)
b= *_i32(a,uint32(k)+104)
*_i32(a,uint32(l1))=b
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{goto c
}
n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=n+1
*_i32(a,uint32(l1)+8)=262
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
d:return
b:h= *(*int32)(unsafe.Add(a,_consts[40]))
i=Fn11970(m,h,8643020,0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
return
c: *_i32(a,uint32(l1)+8)=6
return
}
func Fn7104(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,c,l,n,d,o,e,p,f,g,h int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(k-16))
if b==0{goto b
}
e=2
p= *_i32(a,uint32(b)+8)
f= *_i32(a,uint32(p)+8)
if int32(uint32(f&e)>>1)!=0{goto c
}
g=e
d:if f&33554431!=0{goto e
}
h=3
f: *_i32(a,uint32(l1)+8)=h
g:return
a:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
h:return
b:c= *(*int32)(unsafe.Add(a,_consts[39]))
if c!=0{goto i
}
j:d=0
Fn13876(m,d,8521472,d)
a=m.M
o=m.ExcPending
if o!=0{goto h
}
return
i:l= *_i32(a,uint32(c)+16)
n= *(*int32)(unsafe.Add(a,_consts[40]))
if l==n{goto g
}
goto j
c:g=3
goto d
e:h=g
goto f
}
func Fn7251(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,c,j,k,d,l,e int32
var n,f int64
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
f=1
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
e:return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[39]))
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
k= *(*int32)(unsafe.Add(a,_consts[40]))
if j==k{goto e
}
goto h
c:n=int64(*_u32(a,uint32(e)+4))
f=n&7927
goto d
}
func Fn7266(m*base.Module,l0 int32,l1 int32){a:=m.M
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
b:c= *(*int32)(unsafe.Add(a,_consts[39]))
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
l= *(*int32)(unsafe.Add(a,_consts[40]))
if k==l{goto e
}
goto h
c:o= *_i32(a,uint32(e)+28)
if o&33554431!=0{goto i
}
f=2
j:g=f
goto d
i:f=3
goto j
}
func Fn7303(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,e,f,q,r,g,s,t,h,i,j,c,b,u int32
var k,d,l int32
n= *_i32(a,uint32(l0)+28)
if n!=0{goto b
}
p= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(p-16))
if e==0{goto c
}
t= *_i32(a,uint32(e)+4)
h= *_i32(a,uint32(t))
i=h+20
j= *_i32(a,uint32(h)+16)
c=0
if j==c{d=c
goto a
}
b=j
d:u=int32(*_u8(a,uint32(b+(i-1))))
if 92!=u{goto e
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
c:f= *(*int32)(unsafe.Add(a,_consts[39]))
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
r= *(*int32)(unsafe.Add(a,_consts[40]))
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
func Fn7310(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,d,i,j,k,l,n,o int32
_=n
e=m.G0
b=e-16
m.G0=b
Fn7170(m,l0,0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[39]))
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-16))
if c==0{goto c
}
j=int32(*_u8(a,uint32(c)+19))
if j&16!=0{goto a
}
k= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b))=k
l= *(*int32)(unsafe.Add(a,_consts[40]))
n=Fn11991(m,l,-1,8769380,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:m.G0=b+16
return
b:return
c:d=0
Fn13876(m,d,8521472,d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
goto a
}
func Fn7605(m*base.Module,l0 int32){a:=m.M
var b,c,i,d,j,e,k,f,l,g,n,h,o,p,q,r int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+12)
if c!=0{goto c
}
d:d= *_i32(a,uint32(b)+16)
if d!=0{goto e
}
f:e= *_i32(a,uint32(b))
if e!=0{goto g
}
h:f= *_i32(a,uint32(b)+4)
if f!=0{goto i
}
j:g= *_i32(a,uint32(b)+8)
if g!=0{goto k
}
l:h= *_i32(a,uint32(b)+28)
if h!=0{goto m
}
b:Fn11415(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
c:Fn11415(m,c)
a=m.M
i=m.ExcPending
if i==0{goto d
}
a:return
e:Fn11415(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto f
g:Fn11415(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto h
i:Fn11415(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto j
k:Fn11415(m,g)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto l
m:Fn13313(m,h)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+28)
Fn11415(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn7689(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,d,i,e,f,j,g,k,l,h,c int32
if l0!=0{goto c
}
d:c=0
b:return c
c:a=l0
e:if l1!=0{goto f
}
g:if l2==0{c=a
goto b
}
e= *(*int32)(unsafe.Add(b,uint32(a)+36))
if e==0{goto h
}
g=e
i:k= *(*int32)(unsafe.Add(b,uint32(g)+8))
l=Fn37990(m,k,l2)
b=m.M
if l==0{c=a
goto b
}
a:h= *(*int32)(unsafe.Add(b,uint32(a)+24))
if h!=0{a=h
goto e
}
goto d
f:d= *(*int32)(unsafe.Add(b,uint32(a)+8))
if d==0{goto a
}
i=Fn37990(m,d,l1)
b=m.M
if i!=0{goto a
}
goto g
h:f=Fn15433(m,a,0)
b=m.M
j=m.ExcPending
if j!=0{goto j
}
if f==0{goto a
}
g=f
goto i
j:return 0
}
func Fn7738(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,e,a,f,g,h,i,j,c,k int32
d=0
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=d
*(*int32)(unsafe.Add(b,uint32(a)+8))=d
f= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+8
g=Fn11538(m,f,8835352,a)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!= -1{goto c
}
b:m.G0=a+16
return
a:return
c:i= *(*int32)(unsafe.Add(b,uint32(a)+12))
j= *(*int32)(unsafe.Add(b,uint32(a)+8))
c=0
Fn7739(m,i,j,c,c,c,c,c,c,l0,l1)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn7760(m*base.Module,l0 int32)int32{a:=m.M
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
V= *(*int32)(unsafe.Add(a,_consts[10]))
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
a: *_i32(a,uint32(d)+24)=0
*_i64(a,uint32(d)+8)=4294967296
*_i64(a,uint32(d))=4294967295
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
func Fn7841(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,g,h,d,i,c int32
e=m.G0
b=e-32
m.G0=b
f=int32(*_u8(a,uint32(l0)+8))
if f!=7{goto b
}
h= *_i32(a,uint32(l0))
d= *_i32(a,uint32(h)+24)
if d==0{goto c
}
c=d<<2
a:m.G0=b+32
return c
b: *_i32(a,uint32(b)+16)=8913584
Fn7818(m,l1,8635152,b+16)
a=m.M
g=m.ExcPending
if g==0{c= -1
goto a
}
d:return 0
c: *_i32(a,uint32(b))=8422239
Fn7818(m,l1,8635152,b)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
c= -1
goto a
}
func Fn7879(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f,g,h int32
c=m.G0
a=c-48
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+36))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+32))=8466583
Fn9007(m,2,a+32)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+20))=9408452
*(*int32)(unsafe.Add(b,uint32(a)+16))=8741107
Fn9007(m,2,a+16)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9408452
*(*int32)(unsafe.Add(b,uint32(a)))=8740935
Fn9007(m,2,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn9008(m)
b=m.M
h=m.ExcPending
if h==0{m.G0=a+48
return
}
a:return
}
func Fn7919(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e,f,g,h,i,j,k,c int32
var l int64
d=m.G0
a=d-48
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+12))=a+32
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+24
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+20
*(*int32)(unsafe.Add(b,uint32(a)))=a+44
f=Fn11538(m,e,8794247,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c:m.G0=a+48
return
a:return
b:h= *(*int32)(unsafe.Add(b,uint32(a)+44))
l= *(*int64)(unsafe.Add(b,uint32(a)+24))
i= *(*int32)(unsafe.Add(b,uint32(a)+32))
j=Fn36965(m,h,l,i)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto d
}
c=2
e: *(*int32)(unsafe.Add(b,uint32(l1)+8))=c
goto c
d:c=3
goto e
}
func Fn7952(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,f,g,b,h,i int32
var j,k int64
d=m.G0
c=d-16
m.G0=c
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
Fn37028(m,c,16)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=Fn11438(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+16)=16
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
i=0
*_u8(a,uint32(b)+36)=uint8(i)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
j= *_i64(a,uint32(c))
*_i64(a,uint32(b)+20)=j
k= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+28)=k
c:m.G0=c+16
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
}
func Fn7965(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,c,s,f,d,t,u,g,b,h,i,j,k,l,e int32
var n,o,p,v int32
q= *_i32(a,uint32(l0)+28)
if q!=0{goto b
}
c=Fn11440(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+16)=32
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=m.G0
d=f+ -64
m.G0=d
Fn37028(m,d,64)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=m.G0
g=896
b=u-g
m.G0=b
h=b+848
Fn36966(m,h,d)
a=m.M
i=b+800
Fn36966(m,i,f+-32)
a=m.M
j=b+320
Fn36993(m,j,h)
a=m.M
k=b+160
Fn36993(m,k,i)
a=m.M
l=b+640
Fn36975(m,l,k)
a=m.M
e=b+480
Fn36971(m,e,j,l)
a=m.M
n=b+600
Fn36970(m,b,e,n)
a=m.M
o=b+520
p=b+560
Fn36970(m,b+40,o,p)
a=m.M
Fn36970(m,b+80,p,n)
a=m.M
Fn36970(m,b+120,e,o)
a=m.M
Fn36991(m,c+20,b)
a=m.M
m.G0=b+g
m.G0=d- -64
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
v=0
*_u8(a,uint32(c)+52)=uint8(v)
return
b:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{return
}
a:return
}
func Fn8024(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,f,g,c,h,i,d,j,k int32
_=j
e=m.G0
b=e-16
m.G0=b
if l2!=0{goto b
}
c:if l3!=0{goto d
}
e:c= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b))=c
h=int32(*_u8(a,uint32(c)+4))
if h&64!=0{goto f
}
i= *_i32(a,uint32(c))
*_i32(a,uint32(c))=i+1
d=262
g: *_i32(a,uint32(b)+8)=d
j=Fn13284(m,l0,c,b)
a=m.M
k=m.ExcPending
if k!=0{goto h
}
a:m.G0=b+16
return
b:f=int32(*_u8(a,uint32(l1)+16))
if f&1!=0{goto a
}
goto c
d:g=int32(*_u8(a,uint32(l1)+16))
if g&1==0{goto a
}
goto e
f:d=6
goto g
h:return
}
func Fn8032(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,j,c,k,d,e,l,f,g,h,i,n,o int32
var p int64
b=1
j= *_i32(a,uint32(l0)+28)
if j!=b{goto a
}
e=l0+48
l=int32(*_u8(a,uint32(l0)+56))
if l==8{goto b
}
f=18
g=e
h=9
i=1
c:Fn11503(m,h,i,0,f,g)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
return
b:o= *_i32(a,uint32(e))
p=int64(*_u32(a,uint32(o)+8))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=p
return
a:c=1
Fn11502(m,c,c)
a=m.M
k=m.ExcPending
if k==0{d=0
f=d
g=0
h=b
i=d
goto c
}
d:return
}
func Fn8083(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,z,A,B,C,d,o,p,D,E,q,F,r,b,c int32
var G,s,H,g,h,I,t,u,J,i,j,K,v,e,L,k int32
var N,O,w,f,x,y int32
_=L
l= *_i32(a,uint32(l0)+16)
n=l-56
z=Fn8039(m,n)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(l0)+28)
if B!=0{goto d
}
d= *_i32(a,uint32(z))
o=l-36
p= *_i32(a,uint32(o))
if p== -1{goto e
}
q=p
f:F= *(*int32)(unsafe.Add(a,_consts[41]))
r=4
b= *_i32(a,uint32(d)+20)
c= *_i32(a,uint32(F+q*12+r))
G= *_i32(a,uint32(d)+8)
s=G&r
if s==0{goto g
}
u=3
if uint32(b)<=uint32(c){f=u
goto a
}
J= *_i32(a,uint32(d)+16)
i=c
j=J+c<<4+8
h:K=int32(*_u8(a,uint32(j)))
if K!=0{e=i
goto c
}
v=i+1
if b!=v{i=v
j=j+16
goto h
}
f=u
a:x=f
i:if x==3{goto j
}
y=3
k: *_i32(a,uint32(l1)+8)=y
return
b:return
d:Fn11501(m)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
return
e:Fn8050(m,d,n)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E= *_i32(a,uint32(o))
q=E
goto f
c:L=base.B2i32(uint32(b)<=uint32(e))
if uint32(b)<=uint32(e){goto l
}
k=2
m:if s!=0{f=k
goto a
}
if uint32(b)<=uint32(e){f=k
goto a
}
N= *_i32(a,uint32(d)+16)
O= *_i32(a,uint32(N+e<<5)+24)
if O!=0{goto n
}
w=2
o:f=w
goto a
g:if uint32(b)<=uint32(c){e=c
goto c
}
H= *_i32(a,uint32(d)+16)
g=c
h=H+c<<5+8
p:I=int32(*_u8(a,uint32(h)))
if I!=0{e=g
goto c
}
t=g+1
if b!=t{g=t
h=h+32
goto p
}
x=3
goto i
l:k=3
goto m
n:w=1
goto o
j:y=2
goto k
}
func Fn8099(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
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
j=Fn8088(m,l0,b,l2,l4)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d=j
e:m.G0=b+16
return d
a:l=Fn13554(m,l0,l1,l2,l3,l4)
a=m.M
n=m.ExcPending
if n==0{d=l
goto e
}
b:return 0
c:c=6
goto d
}
func Fn8130(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,i,e,j,d,k,f,l,c int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(b-4128))
if i==0{goto d
}
d=2
k=int32(*_u8(a,uint32(b-4100)))
if k!=46{c=d
goto a
}
f=int32(*_u8(a,uint32(b-4099)))
if f!=0{goto e
}
b:c=3
a: *_i32(a,uint32(l1)+8)=c
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
f:return
d:e=0
Fn13876(m,e,9022530,e)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
return
e:if f!=46{c=d
goto a
}
l=int32(*_u8(a,uint32(b-4098)))
if l!=0{c=d
goto a
}
goto b
goto b
}
func Fn8167(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,c,k,d,l,e,f,n int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-4128))
if b==0{goto a
}
j= *_i32(a,uint32(b))
if j!=23672768{goto a
}
c= *_i32(a,uint32(b)+4)
if c!=0{goto c
}
e=0
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(e)
return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
e:return
a:f=0
Fn13876(m,f,9022708,f)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
return
c:k=int32(*_u8(a,uint32(c)+80))
if k!=0{goto f
}
d=0
g:l= *_i32(a,uint32(c+d))
e=l
goto d
f:d=76
goto g
}
func Fn8174(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,i,j,k,c,d,e,l,n,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
i=int32(*_u8(a,uint32(b-4144)))
if i&2!=0{goto b
}
e= *_i32(a,uint32(b-4128))
if e==0{goto c
}
l=Fn11213(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
if l!=0{goto e
}
f=3
f: *_i32(a,uint32(l1)+8)=f
return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
d:return
b:j= *_i32(a,uint32(b-4096))
if j!=0{goto g
}
k=int32(*_u8(a,uint32(b-4104)))
if k!=0{goto h
}
c=2
i:d=c
j: *_i32(a,uint32(l1)+8)=d
return
g:d=3
goto j
h:c=3
goto i
c: *_i32(a,uint32(l1)+8)=2
return
e:f=2
goto f
}
func Fn8277(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,c,d,h,e,i,f,j,k int32
g=m.G0
b=g-16
m.G0=b
c= *_i32(a,uint32(l0)+16)
d= *(*int32)(unsafe.Add(a,_consts[42]))
if c==d{goto a
}
h= *_i32(a,uint32(c)+288)
e= *_i32(a,uint32(h)+8)
i= *_i32(a,uint32(e)+12)
if i==d{goto a
}
if l1!=0{goto c
}
*_i32(a,uint32(b)+8)=1
f=b
d:Fn12024(m,e,l0,f,l2)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
e:m.G0=b+16
return
a:Fn8271(m,l0-32,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto e
c:f=l1
goto d
b:return
}
func Fn8305(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,c,b,g,h,i,j,k,d,l,n,o,p,q int32
_,_=i,n
e= *_i32(a,uint32(l0)+28)
if e!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(c-16))
g=int32(*_u8(a,uint32(b)+20))
if g&1!=0{goto d
}
k= *_i32(a,uint32(b)+16)
if k!=0{goto e
}
b:l= *(*int32)(unsafe.Add(a,_consts[43]))
n=Fn11970(m,l,8695587,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
c:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
d:h= *(*int32)(unsafe.Add(a,_consts[43]))
i=Fn11970(m,h,9477748,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
f:p= *_i32(a,uint32(c-12))
Fn8303(m,l1,d,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
e:d= *_i32(a,uint32(b))
if d!=0{goto f
}
goto b
goto b
}
func Fn8309(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l int32
var c int64
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
f=Fn11538(m,e,8391203,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:h= *(*int32)(unsafe.Add(a,_consts[39]))
if h==0{goto d
}
c=0
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=c
goto c
d:i= *_i32(a,uint32(b)+12)
j= *_i32(a,uint32(b)+8)
k=Fn13685(m,i,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=base.I64_extend_i32_s(k)
goto e
}
func Fn8312(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l int32
var c int64
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
f=Fn11538(m,e,8391203,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:h= *(*int32)(unsafe.Add(a,_consts[39]))
if h==0{goto d
}
c=0
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=c
goto c
d:i= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(b)+12)
k=Fn13685(m,i,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=base.I64_extend_i32_s(k)
goto e
}
func Fn8406(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,i,c,j,k,d,e int32
var f,l,n int64
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(b-56))
if i== -1{goto b
}
f= *_i64(a,uint32(b-40))
if f!= -1{goto c
}
d:k=int32(*_u8(a,uint32(b-88)))
if k!=0{goto e
}
d=2
f:e=d
g: *_i32(a,uint32(l1)+8)=e
return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
h:return
b:c=0
Fn13876(m,c,9057933,c)
a=m.M
j=m.ExcPending
if j!=0{goto h
}
return
c:l= *_i64(a,uint32(b+-64))
n= *_i64(a,uint32(b-48))
if f<=l-n{e=2
goto g
}
goto d
e:d=3
goto f
}
func Fn8429(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,j,b,k,c,l,d,n,o,p,q,e,r int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(b-56))
if k== -1{goto e
}
d= *_i32(a,uint32(b-104))
n= *_i32(a,uint32(d)+64)
o= *_i32(a,uint32(n)+4)
p=m.T0[o].(func(*base.Module,int32)int32)(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto f
}
e=3
g: *_i32(a,uint32(l1)+8)=e
b:r=m.G0
m.G0=r+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
e:c=0
Fn13876(m,c,9057933,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
f:e=2
goto g
}
func Fn8448(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,i,j,b,k,d,l,n,e,o,p,q,r,c int32
var s int32
_=q
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+64)
j= *_i32(a,uint32(i)+8)
b=m.T0[j].(func(*base.Module,int32)int32)(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=2
l= *(*int32)(unsafe.Add(a,_consts[39]))
if l!=0{c=d
goto b
}
if b==0{c=d
goto b
}
n=int32(*_u8(a,uint32(b)+9))
if n!=0{goto d
}
e:p= *_i32(a,uint32(l1))
q=Fn13301(m,p,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=0
b:s=m.G0
m.G0=s+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:e= *_i32(a,uint32(b))
o= *_i32(a,uint32(e))
*_i32(a,uint32(e))=o+1
goto e
}
func Fn8465(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,h,i,c,j,d,k,l int32
var n int64
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+48)
h= *_i32(a,uint32(b-88))
i= *_i32(a,uint32(b-84))
c= *_i32(a,uint32(h+i*40))
j= *_i32(a,uint32(c)+64)
d= *_i32(a,uint32(j)+12)
if d!=0{goto b
}
n= *_i64(a,uint32(l0)+72)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=n
c:l=m.G0
m.G0=l+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[d].(func(*base.Module,int32,int32))(m,c,l1)
a=m.M
k=m.ExcPending
if k==0{goto c
}
return
}
func Fn8760(m*base.Module,l0 int32){a:=m.M
var d,c,g,h,e,b,i,j,f int32
d= *_i32(a,uint32(l0))
c= *_i32(a,uint32(d))
g=int32(*_u8(a,uint32(c)+4))
if g&64!=0{}else{h= *_i32(a,uint32(c))
e=h-1
*_i32(a,uint32(c))=e
if e!=0{}else{Fn38023(m,c)
a=m.M
}
}
b= *_i32(a,uint32(d)+4)
if b==0{}else{i=int32(*_u8(a,uint32(b)+4))
if i&64!=0{}else{j= *_i32(a,uint32(b))
f=j-1
*_i32(a,uint32(b))=f
if f!=0{}else{Fn38023(m,b)
a=m.M
}
}
}
Fn38023(m,d)
a=m.M
return
}
func Fn8850(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,d,h,b,c,i,e,j int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
d=Fn11022(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{goto c
}
d: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
j=0
*_u8(a,uint32(b+e))=uint8(j)
return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
c:base.MemoryCopy(m,e,d,b)
goto d
}
func Fn8976(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,c,h int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if f!=0{goto b
}
*_i32(a,uint32(l1)+8)=1
c:return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
return
b:b= *(*int32)(unsafe.Add(a,_consts[45]))
g= *(*int32)(unsafe.Add(a,_consts[46]))
c= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(l1)+8)=c
*_i32(a,uint32(l1)+4)=g
*_i32(a,uint32(l1))=b
if c&65280==0{goto c
}
h= *_i32(a,uint32(b))
*_i32(a,uint32(b))=h+1
return
}
func Fn9118(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,n,e,o,b,p,q,f,g,r,h,i,j,k,s int32
var l,t int32
c=0
d=1
n= *_i32(a,uint32(l0)+28)
if n!=d{goto c
}
b=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==6{goto d
}
f=1
g=Fn11520(m,b,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g!=0{l=g
goto b
}
h=b
i=9
j=f
k=4
e:Fn11503(m,i,j,0,k,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
b:Fn9117(m,l,2,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
c:e=1
Fn11502(m,e,e)
a=m.M
o=m.ExcPending
if o==0{h=c
i=d
j=c
k=0
goto e
}
a:return
d:q= *_i32(a,uint32(b))
l=q
goto b
}
func Fn9119(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,n,e,o,b,p,q,f,g,r,h,i,j,k,s int32
var l,t int32
c=0
d=1
n= *_i32(a,uint32(l0)+28)
if n!=d{goto c
}
b=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==6{goto d
}
f=1
g=Fn11520(m,b,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g!=0{l=g
goto b
}
h=b
i=9
j=f
k=4
e:Fn11503(m,i,j,0,k,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
b:Fn9117(m,l,16,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
c:e=1
Fn11502(m,e,e)
a=m.M
o=m.ExcPending
if o==0{h=c
i=d
j=c
k=0
goto e
}
a:return
d:q= *_i32(a,uint32(b))
l=q
goto b
}
func Fn9120(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,n,e,o,b,p,q,f,g,r,h,i,j,k,s int32
var l,t int32
c=0
d=1
n= *_i32(a,uint32(l0)+28)
if n!=d{goto c
}
b=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==6{goto d
}
f=1
g=Fn11520(m,b,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g!=0{l=g
goto b
}
h=b
i=9
j=f
k=4
e:Fn11503(m,i,j,0,k,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
b:Fn9117(m,l,8,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
c:e=1
Fn11502(m,e,e)
a=m.M
o=m.ExcPending
if o==0{h=c
i=d
j=c
k=0
goto e
}
a:return
d:q= *_i32(a,uint32(b))
l=q
goto b
}
func Fn9392(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,g,e,l,f,n,o,h,p,i,j,k,q int32
_=n
c=l0+32
b=l2-l1
d= *_i32(a,uint32(l0)+32)
if d!=0{goto a
}
f=b
b:n=Fn13743(m,c,f,0)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
h= *_i32(a,uint32(c))
p= *_i32(a,uint32(h)+16)
i=f
j=h
k=p
d:if b!=0{goto e
}
f:q= *_i32(a,uint32(c))
*_i32(a,uint32(q)+16)=i
return
a:g= *_i32(a,uint32(d)+16)
e=g+b
l= *_i32(a,uint32(l0)+36)
if uint32(e)<uint32(l){i=e
j=d
k=g
goto d
}
f=e
goto b
c:return
e:base.MemoryCopy(m,j+k+20,l1,b)
goto f
}
func Fn9538(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,c,g,d,h int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
b=Fn37997(m,24013374)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d=c+20
if b!=0{goto c
}
d: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
h=0
*_u8(a,uint32(b+d))=uint8(h)
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
b:return
c:base.MemoryCopy(m,d,int32(24013374),b)
goto d
}
func Fn9560(m*base.Module,l0 int32,l1 int32){a:=m.M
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
l= *_i32(a,uint32(e)+8)
if l!=0{goto g
}
f=2
h: *_i32(a,uint32(l1)+8)=f
return
b:i= *_i32(a,uint32(b-8))
j= *_i32(a,uint32(c)+12)
if i==j{goto e
}
d=9047372
goto c
f: *_i32(a,uint32(l1)+8)=2
return
g:f=3
goto h
}
func Fn9718(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,j,d,k,l,f,n,g,h,i,o int32
_=k
if l0==0{goto a
}
if l1==0{goto a
}
b= *_i32(a,uint32(l2))
if b!=0{goto b
}
d=l1
c:k=Fn13743(m,l2,d,0)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
f= *_i32(a,uint32(l2))
n= *_i32(a,uint32(f)+16)
g=d
h=f
i=n
e:if l1!=0{goto f
}
g:o= *_i32(a,uint32(l2))
*_i32(a,uint32(o)+16)=g
a:return 0
b:e= *_i32(a,uint32(b)+16)
c=e+l1
j= *_i32(a,uint32(l2)+4)
if uint32(c)<uint32(j){g=c
h=b
i=e
goto e
}
d=c
goto c
d:return 0
f:base.MemoryCopy(m,h+i+20,l0,l1)
goto g
}
func Fn9726(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,c,g,e,h,f int32
d= *_i32(a,uint32(l0)+68)
if d!=0{goto a
}
f=1
b: *_i32(a,uint32(l2)+8)=f
return 0
a:b= *_i32(a,uint32(l0)+72)
c=Fn11462(m,(b+28)&-8)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{goto d
}
e: *_i32(a,uint32(l2))=c
h=0
*_u8(a,uint32(b+e))=uint8(h)
f=262
goto b
c:return 0
d:base.MemoryCopy(m,e,d,b)
goto e
}
func Fn9727(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,c,g,e,h,f int32
d= *_i32(a,uint32(l0)+76)
if d!=0{goto a
}
f=1
b: *_i32(a,uint32(l2)+8)=f
return 0
a:b= *_i32(a,uint32(l0)+80)
c=Fn11462(m,(b+28)&-8)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{goto d
}
e: *_i32(a,uint32(l2))=c
h=0
*_u8(a,uint32(b+e))=uint8(h)
f=262
goto b
c:return 0
d:base.MemoryCopy(m,e,d,b)
goto e
}
func Fn9739(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,f,e,g,h,i,j,k int32
c= *_i32(a,uint32(l0)+48)
if c!=0{goto c
}
d:return 0
c:b=c
e:d= *_i32(a,uint32(b)+8)
f= *_i32(a,uint32(l0)+76)
if f!=1{goto a
}
e= *_i32(a,uint32(b))
g= *_i32(a,uint32(b)+4)
if e==g{goto a
}
h= *_i32(a,uint32(l1)+16)
m.T0[h].(func(*base.Module,int32,int32))(m,l1,e)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
j= *_i32(a,uint32(l1)+16)
m.T0[j].(func(*base.Module,int32,int32))(m,l1,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if d!=0{b=d
goto e
}
*_i64(a,uint32(l0)+48)=0
goto d
b:return 0
}
func Fn9751(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,b,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+72)
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+16)
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+24)
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
if i!=0{goto a
}
b= *_i32(a,uint32(l0)+48)
if b==0{goto a
}
j= *_i32(a,uint32(b)+8)
if j!=0{goto a
}
k= *_i32(a,uint32(b))
l= *_i32(a,uint32(b)+4)
if k!=l{goto a
}
n= *_i32(a,uint32(l1)+16)
m.T0[n].(func(*base.Module,int32,int32))(m,l1,b)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
*_i64(a,uint32(l0)+48)=0
a:p=m.G0
m.G0=p+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn9842(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
var k int64
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if f&1==0{goto a
}
g=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if g&1==0{goto a
}
k= *(*int64)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
c:j=m.G0
m.G0=j+32
return
b:base.Wasm_trap_unreachable()
for{}
a:h= *(*int32)(unsafe.Add(a,_consts[47]))
m.T0[h].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
i=m.ExcPending
if i==0{goto c
}
return
}
func Fn9845(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,i,b,c,j,k,d,l,n,o,p int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
h= *(*int32)(unsafe.Add(a,_consts[51]))
m.T0[h].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[52]))
c= *_i32(a,uint32(b)+4)
if c!=0{goto d
}
d=0
e:l=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if l==1{goto f
}
b:Fn10177(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(b)+8)
d=j+k*(c-1)
goto e
f:Fn10176(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn9960(m*base.Module,l0 int64)int32{a:=m.M
var e,b,c,f,g,h,i,j,k int32
var d,l int64
_,_=g,i
e=m.G0
b=e-16
m.G0=b
d=base.I64_div_u_s(l0,int64(1000000000))
*_i64(a,uint32(b)+8)=d
c=Fn38022(m,30)
a=m.M
f=Fn37814(m,b+8,28255196)
a=m.M
g=Fn37822(m,c,20,9222809,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
l=l0-d*1000000000
*_u32(a,uint32(b))=uint32(l)
i=Fn37959(m,c+19,8443156,b)
a=m.M
j=m.ExcPending
if j==0{k=0
*_u8(a,uint32(c+6)+20)=uint8(k)
m.G0=b+16
return c
}
a:return 0
}
func Fn9986(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var R,k,S,c,w,d,T,o,x,y,z,U,g,h,A,e int32
var B,i,V,C,p,D,W,q,E,X,Y,F,G,r,s,t int32
var b,H,I,Z,J,aa,K,ab,ac,ad,ae,u,af,ag,f,l int32
var ah,L,ai,v,N,O,j,n,aj,P int32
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
w=0
d=Fn38022(m,20)
a=m.M
*_i32(a,uint32(d)+4)=8
*_i32(a,uint32(d))=8857443
T=Fn9952(m,9393127,6)
a=m.M
*_i32(a,uint32(d)+16)=w
*_i32(a,uint32(d)+12)=w
*_i32(a,uint32(d)+8)=T
o=c+8
for{x= *_i32(a,uint32(o))
if x!=0{o=x+12
continue
}
break
break
}
*_i32(a,uint32(o))=d
y=2
z=3
U=base.I32_div_u_s(l3+y,z)
g=Fn38022(m,U<<(uint(y)%32)+4)
a=m.M
if uint32(l3)<uint32(z){s=l2
t=l3
b=g
}else{h=l2
A=l3
e=g
for{B=int32(*_u8(a,uint32(h)))
i=2
V=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(i)%32)))+uint32(_consts[54])))
*_u8(a,uint32(e))=uint8(V)
C=1
p=4
D=int32(*_u8(a,uint32(h+C)))
W=int32(*_u8(a,uint32(B<<(uint(p)%32)&48|int32(uint32(D)>>(uint(p)%32)))+uint32(_consts[54])))
*_u8(a,uint32(e+C))=uint8(W)
q=3
E=int32(*_u8(a,uint32(h+i)))
X=int32(*_u8(a,uint32(E&63)+uint32(_consts[54])))
*_u8(a,uint32(e+q))=uint8(X)
Y=int32(*_u8(a,uint32(D<<(uint(i)%32)&60|int32(uint32(E)>>6))+uint32(_consts[54])))
*_u8(a,uint32(e+i))=uint8(Y)
F=h+q
G=e+p
r=A-q
if uint32(i)<uint32(r){h=F
A=r
e=G
continue
}
break
break
}
s=F
t=r
b=G
}
if t!=0{H=int32(*_u8(a,uint32(s)))
I=2
Z=int32(*_u8(a,uint32(int32(uint32(H)>>(uint(I)%32)))+uint32(_consts[54])))
*_u8(a,uint32(b))=uint8(Z)
J=H<<4&48
if t==I{aa=61
*_u8(a,uint32(b)+3)=uint8(aa)
K=int32(*_u8(a,uint32(s)+1))
ab=int32(*_u8(a,uint32(int32(uint32(K)>>4)|J)+uint32(_consts[54])))
*_u8(a,uint32(b)+1)=uint8(ab)
ac=int32(*_u8(a,uint32(K<<2&60)+uint32(_consts[54])))
*_u8(a,uint32(b)+2)=uint8(ac)
}else{ad=15677
*_u16(a,uint32(b)+2)=uint16(ad)
ae=int32(*_u8(a,uint32(J)+uint32(_consts[54])))
*_u8(a,uint32(b)+1)=uint8(ae)
}
u=b+4
}else{u=b
}
af=0
*_u8(a,uint32(u))=uint8(af)
*_i32(a,uint32(k+12))=u-g
ag= *_i32(a,uint32(k)+12)
f=Fn38022(m,16)
a=m.M
*_i32(a,uint32(f)+8)=0
*_i32(a,uint32(f)+4)=1
l= *_i32(a,uint32(c)+4)
if l!=0{ah= *_i32(a,uint32(l)+4)
if ah==0{}else{L= *_i32(a,uint32(l))
if L==0{}else{Fn38023(m,L)
a=m.M
}
}
Fn38023(m,l)
a=m.M
}else{}
*_i32(a,uint32(f)+12)=ag
*_i32(a,uint32(f))=g
*_i32(a,uint32(c)+4)=f
ai=Fn38006(m,g,9357596)
a=m.M
if ai==0{}else{*_i32(a,uint32(f)+8)=1
}
v=l1+12
for{N= *_i32(a,uint32(v))
if N!=0{v=N+16
continue
}
break
break
}
*_i32(a,uint32(v))=c
Fn38023(m,l2)
a=m.M
}else{O=1
j=Fn38022(m,16)
a=m.M
*_i32(a,uint32(j)+8)=O
*_i32(a,uint32(j)+4)=O
n= *_i32(a,uint32(l1)+4)
if n!=0{aj= *_i32(a,uint32(n)+4)
if aj==0{}else{P= *_i32(a,uint32(n))
if P==0{}else{Fn38023(m,P)
a=m.M
}
}
Fn38023(m,n)
a=m.M
}else{}
*_i32(a,uint32(j)+12)=l3
*_i32(a,uint32(j))=l2
*_i32(a,uint32(l1)+4)=j
}
m.G0=k+16
return
}
func Fn9995(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,d,g int32
e=Fn37997(m,l1)
a=m.M
b=Fn38022(m,16)
a=m.M
*_i64(a,uint32(b)+4)=1
c= *_i32(a,uint32(l0)+4)
if c!=0{f= *_i32(a,uint32(c)+4)
if f==0{}else{d= *_i32(a,uint32(c))
if d==0{}else{Fn38023(m,d)
a=m.M
}
}
Fn38023(m,c)
a=m.M
}else{}
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b))=l1
*_i32(a,uint32(l0)+4)=b
g=Fn38006(m,l1,9357596)
a=m.M
if g!=0{*_i32(a,uint32(b)+8)=1
}else{}
return
}
func Fn10120(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,i,e,f,j,k,g,h int32
*(*int32)(unsafe.Add(a,_consts[55]))=1
*(*int64)(unsafe.Add(a,_consts[56]))=0
b= *(*int32)(unsafe.Add(a,_consts[52]))
c= *_i32(a,uint32(b)+4)
if c==0{goto a
}
d= *_i32(a,uint32(b)+12)
if d==0{goto a
}
i= *_i32(a,uint32(b)+8)
e=1
f=d+i*(c-e)
j=int32(*_u16(a,uint32(f)+28))
*(*int32)(unsafe.Add(a,_consts[57]))=int32(uint32(j)>>(uint(e)%32))
k= *_i32(a,uint32(f)+24)
h=k
b: *(*int32)(unsafe.Add(a,_consts[58]))=h
return
a:g= -1
*(*int32)(unsafe.Add(a,_consts[57]))=g
h=g
goto b
}
func Fn10167(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,g,d,h,i,j,k,l,n,o int32
_,_,_,_=f,i,k,n
e=m.G0
b=e-16
m.G0=b
c=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if c==1{goto c
}
d:d=Fn10163(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d!=0{goto e
}
k=Fn10895(m,9780394,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f:if c!=0{goto g
}
b:m.G0=b+16
return
c:f=Fn10895(m,9790755,0)
a=m.M
g=m.ExcPending
if g==0{goto d
}
a:return
e: *_i32(a,uint32(b))=d
i=Fn10895(m,8635152,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn38023(m,d)
a=m.M
goto f
g:n=Fn10895(m,9783798,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn10225(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f,g,h int32
c=m.G0
a=c-48
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+36))=8876453
*(*int32)(unsafe.Add(b,uint32(a)+32))=8467738
Fn9007(m,2,a+32)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+20))=8876453
*(*int32)(unsafe.Add(b,uint32(a)+16))=8467542
Fn9007(m,2,a+16)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9395937
*(*int32)(unsafe.Add(b,uint32(a)))=8743749
Fn9007(m,2,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn9008(m)
b=m.M
h=m.ExcPending
if h==0{m.G0=a+48
return
}
a:return
}
func Fn10259(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
e= *(*int32)(unsafe.Add(a,_consts[60]))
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
l= *_i32(a,uint32(k)+36)
n= *_i32(a,uint32(l)+28)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(n)
}else{}
m.G0=b+16
return
}
func Fn10260(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
e= *(*int32)(unsafe.Add(a,_consts[60]))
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
l= *_i32(a,uint32(k)+36)
n= *_i32(a,uint32(l)+32)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(n)
}else{}
m.G0=b+16
return
}
func Fn10292(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,b,c,d,e,k,f,l,g,h,n int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
c=b-16
d=b-12
e= *_i32(a,uint32(d))
if e!=0{goto c
}
d:f= *_i32(a,uint32(c))
if f!=0{goto e
}
f:g=b-8
h= *_i32(a,uint32(g))
if h!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=3
return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
c:Fn15548(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(d))=0
goto d
e:Fn15716(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(c))=0
goto f
g:Fn15790(m,h)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(g))=0
goto h
}
func Fn10302(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,d,e,f,j,k,c int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==0{goto b
}
d= -1
if b==0{c=d
goto a
}
e= *_i32(a,uint32(b)+64)
if e==0{c=d
goto a
}
f=0
j= *_i32(a,uint32(e)+4)
if j!=1{c=f
goto a
}
k= *_i32(a,uint32(b)+68)
if k==0{c=f
goto a
}
*_i32(a,uint32(b)+68)=0
c=1
a:if c!=1{goto b
}
*_i32(a,uint32(l1)+8)=3
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
return
b: *_i32(a,uint32(l1)+8)=2
return
}
func Fn10441(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,b,e,f,u,l,g,n,c,d,o,v,w,p,h,q int32
var i,j,x,y,z,A,B,r int32
var s,C,D,k,E int64
_=C
t=m.G0
b=t-16
m.G0=b
e= *_i32(a,uint32(l0-28))
if e==0{goto b
}
s= *_i64(a,uint32(l1)+8)
if s==0{goto f
}
k=s
g:f= *_i32(a,uint32(e)+16)
u= *_i32(a,uint32(e)+12)
l= *_i32(a,uint32(f+(u|base.I32_wrap_i64(k))<<2))
if l== -1{goto h
}
g=l+f
n= *_i32(a,uint32(g)+24)
if n==l1{i=g
goto c
}
c=g
d=n
i:E= *_i64(a,uint32(c)+16)
if E!=k{goto a
}
if d==0{goto a
}
o= *_i32(a,uint32(d)+16)
v= *_i32(a,uint32(l1)+16)
if o!=v{goto a
}
w=Fn37983(m,d+20,l1+20,o)
a=m.M
if w==0{i=c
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
x= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(x)+4)
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=y
Fn13876(m,0,9199618,b)
a=m.M
z=m.ExcPending
if z!=0{goto e
}
r=28089064
k:m.G0=b+16
return r
b:A=Fn13558(m,l0,l1,l2,l3)
a=m.M
B=m.ExcPending
if B!=0{goto e
}
r=A
goto k
f:C=Fn13772(m,l1)
a=m.M
D= *_i64(a,uint32(l1)+8)
k=D
goto g
h:j=0
goto d
j:j=0
goto d
e:return 0
}
func Fn10565(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,i,b,j,c,k,l,n,o,p,d,q int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+704)
i= *_i32(a,uint32(h))
b=m.T0[i].(func(*base.Module,int32)int32)(m,l0+700)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if 6<uint32(b){goto b
}
if int32(1)<<(uint(b)%32)&67==0{goto b
}
c=0
Fn10898(m,c,2,9049135,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=1
d:q=m.G0
m.G0=q+32
return d
c:base.Wasm_trap_unreachable()
for{}
b:l= *_i32(a,uint32(l0)+864)
n= *_i32(a,uint32(l)+160)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l0,0)
a=m.M
p=m.ExcPending
if p==0{d=o
goto d
}
a:return 0
}
func Fn10624(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,c,j,k,l int32
_=h
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+712)
if b!=0{goto b
}
c:c= *_i32(a,uint32(l0)+128)
if c!=0{goto d
}
e: *_i32(a,uint32(l0)+136)=l0+140
l=m.G0
m.G0=l+32
return
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(b)+108)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,b,1)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l0)+712)=0
goto c
}
f:return
d:j= *(*int32)(unsafe.Add(a,_consts[61]))
m.T0[j].(func(*base.Module,int32))(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
*_i64(a,uint32(l0)+128)=0
goto e
}
func Fn10704(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,c,i,j,k,d,e,l,n,o,p,q int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(b)+20)
if c!=0{goto b
}
d=b
c:e= *_i32(a,uint32(d)+16)
if e!=0{goto d
}
e:q=m.G0
m.G0=q+32
return
a:base.Wasm_trap_unreachable()
for{}
b:i= *_i32(a,uint32(c)+28)
m.T0[i].(func(*base.Module,int32))(m,b+20)
a=m.M
j=m.ExcPending
if j==0{k= *_i32(a,uint32(l0)+8)
d=k
goto c
}
f:return
d:l=int32(*_u8(a,uint32(l0)+12))
n= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[n].(func(*base.Module,int32,int32))(m,e,l)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
p= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(p)+16)=0
goto e
}
func Fn10864(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,c,i,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+584)
if b!=0{goto b
}
c: *_i32(a,uint32(l0)+588)=0
c= *_i32(a,uint32(l0)+592)
if c!=0{goto d
}
e: *_i32(a,uint32(l0)+596)=0
k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:g= *(*int32)(unsafe.Add(a,_consts[61]))
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l0)+584)=0
goto c
}
f:return
d:i= *(*int32)(unsafe.Add(a,_consts[61]))
m.T0[i].(func(*base.Module,int32))(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
*_i32(a,uint32(l0)+592)=0
goto e
}
func Fn10980(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,r,i,c,s,j,t,d,e,f,k,l,n,g,o int32
var h,p int32
q= *(*int32)(unsafe.Add(a,_consts[63]))
if q==0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[64]))
if b==0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[65]))
if b<=0{goto a
}
i=b
c=r
d:s= *_i32(a,uint32(c))
j= *_i32(a,uint32(s))
t= *_i32(a,uint32(j)+16)
if t!=l1{goto b
}
d=0
if l1==d{h=d
goto c
}
e=j+20
f=l0
k=l1
e:l=int32(*_u8(a,uint32(e)))
n=int32(*_u8(a,uint32(f)))
if l==n{goto f
}
h=l-n
c:if h!=0{goto b
}
return 1
a:return 0
b:p=i-1
if p!=0{i=p
c=c+4
goto d
}
goto a
f:g=1
o=k-g
if o!=0{e=e+g
f=f+g
k=o
goto e
}
h=d
goto c
}
func Fn11052(m*base.Module){a:=m.M
var c,e,k,b,f,l,n,o,d,g,p,q,h,i,r,j int32
var s,t,u int32
_=q
c= *(*int32)(unsafe.Add(a,_consts[66]))
e= *_i32(a,uint32(c)+20)
if e!=0{goto b
}
j=c
c:Fn13313(m,j)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[66]))
Fn11459(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[66]))=0
return
b:k= *_i32(a,uint32(c)+16)
b=k
f=e<<5
d:l=int32(*_u8(a,uint32(b+8)))
if l!=0{goto e
}
f:h=32
i=f-h
if i!=0{b=b+h
f=i
goto d
}
r= *(*int32)(unsafe.Add(a,_consts[66]))
j=r
goto c
e:n= *_i32(a,uint32(b))
o=m.G0
d=o-16
m.G0=d
g=Fn14097(m,n+20,d+12,28254700,28254704,1)
a=m.M
if g== -1{goto g
}
p= *(*int32)(unsafe.Add(a,_consts[67]))
q=Fn37760(m,g,p)
a=m.M
h:m.G0=d+16
goto f
g: *(*int32)(unsafe.Add(a,_consts[15]))=44
goto h
a:return
}
func Fn11066(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,c,h,i,j,k,d,l,n,o int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
b= *(*int32)(unsafe.Add(a,_consts[68]))
if b==0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[69]))
if c==0{goto a
}
h= *_i32(a,uint32(b)+12)
m.T0[h].(func(*base.Module,int32,int32))(m,c,l0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[69]))
Fn11415(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d=0
*(*int32)(unsafe.Add(a,_consts[69]))=d
l= *(*int32)(unsafe.Add(a,_consts[70]))
if l==d{goto a
}
Fn11491(m)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
a:o=m.G0
m.G0=o+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
}
func Fn11127(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,e,f,g,h,a int32
var c int64
d=l2
if d!=0{goto a
}
g=Fn11441(m)
b=m.M
h=m.ExcPending
if h!=0{goto b
}
a=g
c:c=0
*(*int64)(unsafe.Add(b,uint32(a)+32))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+40))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)+56))=c
*(*int64)(unsafe.Add(b,uint32(a)+48))=c
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int32)(unsafe.Add(b,uint32(a)+36))=l4
*(*int32)(unsafe.Add(b,uint32(a)+32))=l3
*(*int32)(unsafe.Add(b,uint32(a)))=l0
*(*uint8)(unsafe.Add(b,uint32(a)+40))=uint8(d)
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
return a
a:e=Fn11413(m,64)
b=m.M
f=m.ExcPending
if f==0{a=e
goto c
}
b:return 0
}
func Fn11141(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,e,d,g,h,b,i int32
c= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(c))
e= *_i32(a,uint32(f)+16)
d= *_i32(a,uint32(c)+4)
if uint32(e)<=uint32(d){g=int32(*_u16(a,uint32(l0)+80))
h=g|8
*_u16(a,uint32(l0)+80)=uint16(h)
return 0
}
if uint32(e)<uint32(l2+d){b=e-d
}else{b=l2
}
if b==0{return 0
}
if b!=0{base.MemoryCopy(m,l1,d+f+20,b)
}else{}
i= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=i+b
return b
}
func Fn11183(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,g,f,h,i,j,k,l,n int32
if l0!=0{goto c
}
d:return
c:b=l0
e:d= *_i32(a,uint32(b)+24)
c= *_i32(a,uint32(b))
e= *_i32(a,uint32(c)+4)
if e&64!=0{goto b
}
g= *_i32(a,uint32(c))
f=g-1
*_i32(a,uint32(c))=f
if f!=0{goto b
}
if e&128!=0{goto f
}
Fn11415(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:i= *_i32(a,uint32(b)+8)
Fn11415(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b)+12)
Fn11415(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn11415(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d!=0{b=d
goto e
}
goto d
f:Fn38023(m,c)
a=m.M
goto b
a:return
}
func Fn11219(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,d,b,j,e,k,l,n,f,o,p,c,q int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
d=0
base.MemoryFill(m,l1,d,int32(144))
b= *_i32(a,uint32(l0)+56)
if b==d{goto a
}
j= *_i32(a,uint32(b))
e= *_i32(a,uint32(j)+8)
if e==0{goto a
}
k=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,b,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
c=k
b:q=m.G0
m.G0=q+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:n= *_i32(a,uint32(l0))
f= *_i32(a,uint32(n)+28)
if f==0{goto e
}
o=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
p=m.ExcPending
if p==0{c=o
goto b
}
d:return 0
e:c= -1
goto b
}
func Fn11238(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,b,e,f,c,k,l,g,n,o,p,d int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=l0
e=0
base.MemoryFill(m,l2,e,int32(144))
f= -1
c=Fn11236(m,l0,b+12,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{d=f
goto b
}
l= *_i32(a,uint32(c))
g= *_i32(a,uint32(l)+12)
if g==0{d=f
goto b
}
n= *_i32(a,uint32(b)+12)
o=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,n,l1,l2,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=o
b:m.G0=b+16
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn11251(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,i,j,k,l,d int32
_=i
e=m.G0
b=e-16
m.G0=b
f=Fn37997(m,l0)
a=m.M
g= *(*int32)(unsafe.Add(a,_consts[71]))
c=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,f,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l1
i=Fn13286(m,28087912,c,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=int32(*_u8(a,uint32(c)+4))
if k&64!=0{goto b
}
l= *_i32(a,uint32(c))
d=l-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
Fn38023(m,c)
a=m.M
b:m.G0=b+16
return
a:return
}
func Fn11381(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,c,j,d,k,e,f,g,l int32
var n,o int64
h= *_i32(a,uint32(l1)+4)
n= *_i64(a,uint32(l1)+8)
if n==0{i= *_i32(a,uint32(l1)+16)
o=Fn13773(m,l1+20,i)
a=m.M
*_i64(a,uint32(l1)+8)=o
}else{}
b= *_i32(a,uint32(l0)+116)
c=b+1
*_i32(a,uint32(l0)+116)=c
j= *_i32(a,uint32(l0)+124)
d=Fn11463(m,j,c<<4)
a=m.M
k=m.ExcPending
if k!=0{return
}
*_i32(a,uint32(l0)+124)=d
e=b<<4
f=d+e
if h&64!=0{g=6
}else{g=262
}
*_i32(a,uint32(f)+8)=g
*_i32(a,uint32(f))=l1
l= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(l+e)+12)=0
return
}
func Fn11432(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,f,c,g,h,e,i,j,k int32
d= *_i32(a,uint32(l0)+176)
if d!=0{goto c
}
d:Fn11412(m,9034478)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn11412(m,9034478)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:Fn11412(m,9034478)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:b=d
f:f= *_i32(a,uint32(b))
if l1==f{goto g
}
e= *_i32(a,uint32(b)+8)
if e!=0{b=e
goto f
}
goto d
g:c= *_i32(a,uint32(b)+4)
if c==0{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[72]))
if(g-1)&c!=0{goto b
}
h= *_i32(a,uint32(l0)+140)
if uint32(h)<uint32(c){goto e
}
return c
a:return 0
}
func Fn11712(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var g,a,b,e,c,h,i,j,f int32
g=m.G0
a=g-16
m.G0=a
b= *(*int32)(unsafe.Add(d,uint32(l2)+16))
if b&2!=0{c=9200854
goto a
}
if b&1!=0{c=9204558
goto a
}
if b&268435456!=0{c=9202675
goto a
}
e=0
if b&64==e{f=e
goto b
}
c=9201059
a:h= *(*int32)(unsafe.Add(d,uint32(l2)+4))
*(*int32)(unsafe.Add(d,uint32(a)))=h
i=Fn13852(m,0,c,a)
d=m.M
j=m.ExcPending
if j!=0{goto c
}
f=i
b:m.G0=a+16
return f
c:return 0
}
func Fn11771(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,i,c,j,k,b,l,n int32
var o int64
_=h
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if f!=0{goto b
}
c:h=28089696
i= *(*int32)(unsafe.Add(a,_consts[74]))
if i==0{goto d
}
c= *(*int32)(unsafe.Add(a,_consts[74]))
if c<=0{goto e
}
j= *(*int32)(unsafe.Add(a,_consts[75]))
k= *(*int32)(unsafe.Add(a,_consts[76]))
b=j+k*(c-1)
f:o= *_i64(a,uint32(b))
l= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[73]))=l
*(*int64)(unsafe.Add(a,_consts[77]))=o
n= *(*int32)(unsafe.Add(a,_consts[74]))
*(*int32)(unsafe.Add(a,_consts[74]))=n-1
g: *_i32(a,uint32(l1)+8)=3
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
h:return
b:Fn13803(m,28089648)
a=m.M
g=m.ExcPending
if g!=0{goto h
}
goto c
d: *(*int32)(unsafe.Add(a,_consts[73]))=0
goto g
e:b=0
goto f
}
func Fn11780(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,k,c,l,d,e,f,n,g,h,i,j,o,p int32
var q int64
b=1
k= *_i32(a,uint32(l0)+28)
if k!=b{goto a
}
e=l0+48
f=9
n=int32(*_u8(a,uint32(l0)+56))
if n==f{goto b
}
g=14
h=e
i=f
j=1
c:Fn11503(m,i,j,0,g,h)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
return
b:p= *_i32(a,uint32(e))
q= *_i64(a,uint32(p)+8)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=q
return
a:c=1
Fn11502(m,c,c)
a=m.M
l=m.ExcPending
if l==0{d=0
g=d
h=0
i=b
j=d
goto c
}
d:return
}
func Fn11938(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,c,g,h,d,i,j,k,l,n int32
e=m.G0
b=e-32
m.G0=b
f= *(*int32)(unsafe.Add(a,_consts[71]))
c=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b))=c
*_i32(a,uint32(b)+12)=l2<<8|4
h= *_i32(a,uint32(c)+4)
if h&64!=0{goto b
}
d=262
c: *_i32(a,uint32(b)+8)=d
i= *(*int32)(unsafe.Add(a,_consts[71]))
j=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,9313275,3,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+16)=j
l=Fn11933(m,b)
a=m.M
n=m.ExcPending
if n==0{m.G0=b+32
return l
}
a:return 0
b:d=6
goto c
}
func Fn11958(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,l,w,n,o,x,y,b,f,z,p,g,q,c,d,r int32
var A,B,s,h,t,i,j,e,C,D,E,F,G int32
var u,H,I,k,J int64
_,_=E,H
v=int32(*_u8(a,uint32(l0)+19))
if v&1==0{goto b
}
l= *_i32(a,uint32(l0)+216)
if l==0{goto b
}
w= *(*int32)(unsafe.Add(a,_consts[10]))
n= *_i32(a,uint32(w+l))
if n!=0{goto h
}
i:x=Fn11541(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
b=x
d:u= *_i64(a,uint32(l1)+8)
if u==0{goto j
}
k=u
k:f= *_i32(a,uint32(b)+16)
z= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(f+(z|base.I32_wrap_i64(k))<<2))
if p== -1{goto l
}
g=p+f
q= *_i32(a,uint32(g)+24)
if q==l1{i=g
goto e
}
c=g
d=q
m:J= *_i64(a,uint32(c)+16)
if J!=k{goto a
}
if d==0{goto a
}
r= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(l1)+16)
if r!=A{goto a
}
B=Fn37983(m,d+20,l1+20,r)
a=m.M
if B==0{i=c
goto e
}
a:s= *_i32(a,uint32(c)+12)
if s== -1{goto n
}
h=s+f
t= *_i32(a,uint32(h)+24)
if t!=l1{c=h
d=t
goto m
}
i=h
e:j=i
f:e= *_i32(a,uint32(j))
C=int32(*_u8(a,uint32(e)+8))
if C==11{goto o
}
g:G= *_i32(a,uint32(e))
return G
b:b=l0+160
goto d
h:o= *_i32(a,uint32(n)+4)
if o!=0{b=o
goto d
}
goto i
c:return 0
j:H=Fn13772(m,l1)
a=m.M
I= *_i64(a,uint32(l1)+8)
k=I
goto k
l:j=0
goto f
n:j=0
goto f
o:D= *_i32(a,uint32(e)+24)
E=Fn12019(m,e,D)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
goto g
goto g
}
func Fn11992(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,c,q,r,b,s,h,t,f,g,i,j,k,d,l,e int32
var n,u,o,v,w,x int32
p=m.G0
c=p-16
m.G0=c
q=Fn11971(m,l0,l1,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if l0==0{goto c
}
b= *(*int32)(unsafe.Add(a,_consts[78]))
if b!=l0{goto d
}
o=b
e: *_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=base.I64_extend_i32_s(l2)
v= *(*int32)(unsafe.Add(a,_consts[79]))
w= *_i32(a,uint32(v)+116)
Fn11630(m,o,q,w,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c:m.G0=c+16
return
b:return
d:s=int32(*_u8(a,uint32(b)+16))
if s&1!=0{goto f
}
k=l0
g:d= *_i32(a,uint32(k)+8)
l=base.B2i32(d==b)
if d==b{e=l
goto a
}
if d!=0{k=d
goto g
}
e=l
a:n=e
h:if n==0{goto c
}
u= *(*int32)(unsafe.Add(a,_consts[78]))
o=u
goto e
f:h= *_i32(a,uint32(l0)+312)
if h==0{goto i
}
t= *_i32(a,uint32(l0)+328)
f=t
g=h-1
j:i= *_i32(a,uint32(f))
j=base.B2i32(i==b)
if i==b{e=j
goto a
}
if g!=0{f=f+4
g=g-1
goto j
}
e=j
goto a
i:n=0
goto h
}
func Fn11998(m*base.Module,l0 int32){a:=m.M
var i,j,c,k,b,l,d,n,e,o,f,p,g,h,q int32
i=int32(*_u8(a,uint32(l0)+8))
if i==12{goto b
}
c=l0
c:k=int32(*_u8(a,uint32(c)+9))
if k==0{goto a
}
b= *_i32(a,uint32(c))
l= *_i32(a,uint32(b))
d=l-1
*_i32(a,uint32(b))=d
if d==0{goto d
}
e= *_i32(a,uint32(b)+4)
if e==26{goto e
}
g=b
h=e
f:if h&-1008!=0{goto a
}
Fn13207(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto g
}
a:return
b:j= *_i32(a,uint32(l0))
c=j
goto c
d:Fn13802(m,b)
a=m.M
n=m.ExcPending
if n==0{return
}
g:return
e:o=int32(*_u8(a,uint32(b)+17))
if o&2==0{goto a
}
f= *_i32(a,uint32(b)+8)
p= *_i32(a,uint32(f)+4)
g=f
h=p
goto f
}
func Fn12020(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,d,b,g,e,c,h,i,j int32
var k int64
f=m.G0
d=48
b=f-d
m.G0=b
*_i32(a,uint32(b))=d
if l0!=0{g= *_i32(a,uint32(l0))
e=g
}else{e=0
}
*_i32(a,uint32(b)+32)=e
*_i32(a,uint32(b)+36)=l3
*_i32(a,uint32(b)+24)=l2
c=0
*_i32(a,uint32(b)+44)=c
*_i32(a,uint32(b)+28)=l4
*_i32(a,uint32(b)+40)=c
h= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+16)=h
k= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+8)=k
i=Fn12021(m,b,c)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
m.G0=b+48
return i
}
func Fn12036(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var d,a,e,f,c,g,h,i,j int32
_=e
d=m.G0
a=d-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+28))=l2
*(*int32)(unsafe.Add(b,uint32(a)+24))=0
e=Fn13849(m,a+24,l1,l2)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(a)+24))
if l0&512!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(a)))=c
Fn13872(m,1,8635152,a)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
b: *(*int32)(unsafe.Add(b,uint32(a)+16))=c
Fn13876(m,0,8635152,a+16)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *(*int32)(unsafe.Add(b,uint32(a)+24))
Fn11415(m,h)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
m.G0=a+32
return
}
func Fn12072(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var b,e,f,g,h,i,d,j,k,l,n,c int32
b=0
e=int32(*_u8(a,uint32(l0)+4))
if e&64==b{goto d
}
e:Fn12073(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=int32(*_u8(a,uint32(l0)+4))
if h&64!=0{goto b
}
i= *_i32(a,uint32(l0))
d=i-1
*_i32(a,uint32(l0))=d
switch d{case 0:goto f
case 1:goto b
default:c=b
}
c:return c
d:f= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=f+1
goto e
a:return 0
b:k= *(*int32)(unsafe.Add(a,_consts[39]))
if k!=0{c=b
goto c
}
l=Fn13300(m,l0,l1,28089048)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=l
goto c
f:Fn13315(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn12147(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,g,h,i,d,j,k int32
var e,l int64
f= *_i32(a,uint32(l1)+8)
b=l0+f
c= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(c)+8)
if g!=4{goto a
}
h= *_i32(a,uint32(b)+8)
if h!=4{goto a
}
e= *_i64(a,uint32(b))
if!(63<uint64(e)){l= *_i64(a,uint32(c))
i= *_i32(a,uint32(l1)+12)
d=l0+i
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=l<<(uint(e)%64)
return l1+28
}
a:j=Fn12146(m,l0,l1,c,b)
a=m.M
k=m.ExcPending
if k==0{return j
}
return 0
}
func Fn12148(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,g,h,i,d,j,k int32
var e,l int64
b= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(l1)+4)
c=l0+f
g= *_i32(a,uint32(c)+8)
if g!=4{goto a
}
h= *_i32(a,uint32(b)+8)
if h!=4{goto a
}
e= *_i64(a,uint32(b))
if!(63<uint64(e)){l= *_i64(a,uint32(c))
i= *_i32(a,uint32(l1)+12)
d=l0+i
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=l<<(uint(e)%64)
return l1+28
}
a:j=Fn12146(m,l0,l1,c,b)
a=m.M
k=m.ExcPending
if k==0{return j
}
return 0
}
func Fn12149(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,c,h,i,j,d,k,l int32
var e,n int64
f= *_i32(a,uint32(l1)+8)
b=l0+f
g= *_i32(a,uint32(l1)+4)
c=l0+g
h= *_i32(a,uint32(c)+8)
if h!=4{goto a
}
i= *_i32(a,uint32(b)+8)
if i!=4{goto a
}
e= *_i64(a,uint32(b))
if!(63<uint64(e)){n= *_i64(a,uint32(c))
j= *_i32(a,uint32(l1)+12)
d=l0+j
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=n<<(uint(e)%64)
return l1+28
}
a:k=Fn12146(m,l0,l1,c,b)
a=m.M
l=m.ExcPending
if l==0{return k
}
return 0
}
func Fn12152(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,g,h,i,d,j,k int32
var e,l int64
f= *_i32(a,uint32(l1)+8)
b=l0+f
c= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(c)+8)
if g!=4{goto a
}
h= *_i32(a,uint32(b)+8)
if h!=4{goto a
}
e= *_i64(a,uint32(b))
if!(63<uint64(e)){l= *_i64(a,uint32(c))
i= *_i32(a,uint32(l1)+12)
d=l0+i
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=l>>(uint(e)%64)
return l1+28
}
a:j=Fn12151(m,l0,l1,c,b)
a=m.M
k=m.ExcPending
if k==0{return j
}
return 0
}
func Fn12153(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,g,h,i,d,j,k int32
var e,l int64
b= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(l1)+4)
c=l0+f
g= *_i32(a,uint32(c)+8)
if g!=4{goto a
}
h= *_i32(a,uint32(b)+8)
if h!=4{goto a
}
e= *_i64(a,uint32(b))
if!(63<uint64(e)){l= *_i64(a,uint32(c))
i= *_i32(a,uint32(l1)+12)
d=l0+i
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=l>>(uint(e)%64)
return l1+28
}
a:j=Fn12151(m,l0,l1,c,b)
a=m.M
k=m.ExcPending
if k==0{return j
}
return 0
}
func Fn12154(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,c,h,i,j,d,k,l int32
var e,n int64
f= *_i32(a,uint32(l1)+8)
b=l0+f
g= *_i32(a,uint32(l1)+4)
c=l0+g
h= *_i32(a,uint32(c)+8)
if h!=4{goto a
}
i= *_i32(a,uint32(b)+8)
if i!=4{goto a
}
e= *_i64(a,uint32(b))
if!(63<uint64(e)){n= *_i64(a,uint32(c))
j= *_i32(a,uint32(l1)+12)
d=l0+j
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=n>>(uint(e)%64)
return l1+28
}
a:k=Fn12151(m,l0,l1,c,b)
a=m.M
l=m.ExcPending
if l==0{return k
}
return 0
}
func Fn12185(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,c,h,i,j,k,l,b,n,d,o,e,p,q,r int32
_=i
*_i32(a,uint32(l0))=l1
f=int32(*_u8(a,uint32(l2)+8))
if f==0{goto c
}
c=l2
d:h= *_i32(a,uint32(l1)+12)
i=Fn13671(m,l0+h,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k=int32(*_u8(a,uint32(l1)+25))
if k&6==0{goto a
}
l= *_i32(a,uint32(l1)+4)
b=l0+l
n=int32(*_u8(a,uint32(b)+9))
if n==0{goto a
}
d= *_i32(a,uint32(b))
o= *_i32(a,uint32(d))
e=o-1
*_i32(a,uint32(d))=e
if e!=0{goto a
}
p= *_i32(a,uint32(b))
Fn13802(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
a:r= *_i32(a,uint32(l0))
return r+28
c:Fn12084(m,l0)
a=m.M
g=m.ExcPending
if g==0{c=28089048
goto d
}
b:return 0
}
func Fn12386(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,b,i,j,d,k,l,c,n,e,o,f,p,q,r int32
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(l1)+32)
b=l0+h
i=int32(*_u8(a,uint32(b)+8))
if i==12{goto c
}
d=b
d:Fn12387(m,l0+16,g,d,l1,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l1)+32)
c=l0+l
n=int32(*_u8(a,uint32(c)+9))
if n==0{goto b
}
e= *_i32(a,uint32(c))
o= *_i32(a,uint32(e))
f=o-1
*_i32(a,uint32(e))=f
if f!=0{goto b
}
p= *_i32(a,uint32(c))
Fn13802(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:r= *_i32(a,uint32(l0))
return r+56
c:j= *_i32(a,uint32(b))
d=j
goto d
a:return 0
}
func Fn12534(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,g,h,i,j,k,l,n,d,o,e,p,q,r int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
f=int32(*_u8(a,uint32(b)+9))
if f!=0{goto c
}
d:h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l0+h))
j=Fn13301(m,i,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto b
}
Fn12079(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(b)+9))
if n==0{goto b
}
d= *_i32(a,uint32(b))
o= *_i32(a,uint32(d))
e=o-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
p= *_i32(a,uint32(b))
Fn13802(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:r= *_i32(a,uint32(l0))
return r+28
c:c= *_i32(a,uint32(b))
g= *_i32(a,uint32(c))
*_i32(a,uint32(c))=g+1
goto d
a:return 0
}
func Fn12666(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,j,k,l,b,n,c,o,d,p,q,r int32
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(e)+24)
if f<0{goto c
}
*_i32(a,uint32(l0))=l1
i= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(l1)+8)
Fn12572(m,i,l0+j,2,l1,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l1)+8)
b=l0+l
n=int32(*_u8(a,uint32(b)+9))
if n==0{goto b
}
c= *_i32(a,uint32(b))
o= *_i32(a,uint32(c))
d=o-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
p= *_i32(a,uint32(b))
Fn13802(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:r= *_i32(a,uint32(l0))
return r+28
c:g=Fn12665(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
}
func Fn12879(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,J,K,L,u,v,c,j,N,w,k,x,d,e,y,O int32
var P,z,l,A,n,f,B,b,o,Q,C,p,D,g,h,E int32
var R,S,F,q,G,r,s,T,U,V,W,X int32
var H,Y,I,Z,aa,t,ab int64
_,_=V,Z
*_i32(a,uint32(l0))=l1
i= *_i32(a,uint32(l1)+4)
J=int32(*_u8(a,uint32(l1)+26))
if J==1{goto h
}
u=0
i:v= *(*int32)(unsafe.Add(a,_consts[80]))
c= *_i32(a,uint32(i)+16)
j= *_i32(a,uint32(v)+16)
N= *_i32(a,uint32(v)+12)
H= *_i64(a,uint32(c)+8)
w= *_i32(a,uint32(j+(N|base.I32_wrap_i64(H))<<2))
if w== -1{goto j
}
k=w+j
x= *_i32(a,uint32(k)+24)
if x==c{n=k
goto c
}
d=k
e=x
k:Y= *_i64(a,uint32(d)+16)
if Y!=H{goto a
}
if e==0{goto a
}
y= *_i32(a,uint32(e)+16)
O= *_i32(a,uint32(c)+16)
if y!=O{goto a
}
P=Fn37983(m,e+20,c+20,y)
a=m.M
if P==0{n=d
goto c
}
a:z= *_i32(a,uint32(d)+12)
if z== -1{goto l
}
l=z+j
A= *_i32(a,uint32(l)+24)
if A!=c{d=l
e=A
goto k
}
n=l
c:f=n
d:if f==0{goto m
}
V=Fn11831(m,f,i,u)
a=m.M
W=m.ExcPending
if W!=0{goto e
}
n:X= *_i32(a,uint32(l0))
return X+28
h:K= *_i32(a,uint32(l1)+8)
L= *_i32(a,uint32(K))
u=L
goto i
j:f=0
goto d
l:f=0
goto d
m:B= *(*int32)(unsafe.Add(a,_consts[80]))
b= *_i32(a,uint32(i))
I= *_i64(a,uint32(b)+8)
if I==0{goto o
}
t=I
p:o= *_i32(a,uint32(B)+16)
Q= *_i32(a,uint32(B)+12)
C= *_i32(a,uint32(o+(Q|base.I32_wrap_i64(t))<<2))
if C== -1{goto q
}
p=C+o
D= *_i32(a,uint32(p)+24)
if D==b{r=p
goto f
}
g=p
h=D
r:ab= *_i64(a,uint32(g)+16)
if ab!=t{goto b
}
if h==0{goto b
}
E= *_i32(a,uint32(h)+16)
R= *_i32(a,uint32(b)+16)
if E!=R{goto b
}
S=Fn37983(m,h+20,b+20,E)
a=m.M
if S==0{r=g
goto f
}
b:F= *_i32(a,uint32(g)+12)
if F== -1{goto s
}
q=F+o
G= *_i32(a,uint32(q)+24)
if G!=b{g=q
h=G
goto r
}
r=q
f:s=r
g:T= *_i32(a,uint32(s))
Fn11518(m,64,T)
a=m.M
U=m.ExcPending
if U!=0{goto e
}
goto n
o:Z=Fn13772(m,b)
a=m.M
aa= *_i64(a,uint32(b)+8)
t=aa
goto p
q:s=0
goto g
s:s=0
goto g
e:return 0
}
func Fn12937(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,f,b,e,g,h,i int32
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(c))
f= *_i32(a,uint32(c)+4)
b= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+96)=e
*_i32(a,uint32(b)+92)=f
*_i32(a,uint32(b)+88)=d
if e&65280!=0{g= *_i32(a,uint32(d))
*_i32(a,uint32(d))=g+1
}else{}
h= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[29]))=h
Fn13221(m,b,1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
return 1
}
func Fn12942(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,h,i,j,k,l,d,e,n,o,p,f int32
_=k
b=0
g= *_i32(a,uint32(l1)+12)
c=l0+g
*_i32(a,uint32(c))=b
h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(h)+68)
j=base.I32_div_s(l1-i,int32(28))
*_i32(a,uint32(c)+12)=j
k=27830836
l= *(*int32)(unsafe.Add(a,_consts[81]))
d=l-1
*(*int32)(unsafe.Add(a,_consts[81]))=d
e= *_i32(a,uint32(l1)+4)
if d==b{goto a
}
b:n=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if n==1{goto c
}
f=e
d:return f
a: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto b
c:o=Fn12112(m,l0,e)
a=m.M
p=m.ExcPending
if p==0{f=o
goto d
}
return 0
}
func Fn12982(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c,g,d,h,i,j,k int32
e=int32(*_u8(a,uint32(l0)+24))
if e==8{b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l1)+12)
c=l0+f
*_i32(a,uint32(c)+8)=776
*_i32(a,uint32(c))=b
g= *_i32(a,uint32(b))
*_i32(a,uint32(b))=g+1
return l1+28
}
*_i32(a,uint32(l0))=l1
d=0
Fn13876(m,d,8448552,d)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=int32(*_u8(a,uint32(l1)+27))
if i&6!=0{j= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+j)+8)=0
}else{}
k= *_i32(a,uint32(l0))
return k
}
func Fn13048(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c,g,h,d,i,j,k int32
var l int64
e= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l0+e))
l=int64(*_u32(a,uint32(b)+24))
f= *_i32(a,uint32(l1)+12)
c=l0+f
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=l
g=int32(*_u8(a,uint32(b)+4))
if g&64!=0{goto a
}
h= *_i32(a,uint32(b))
d=h-1
*_i32(a,uint32(b))=d
if d!=0{goto a
}
*_i32(a,uint32(l0))=l1
Fn13315(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[39]))
if j!=0{k= *_i32(a,uint32(l0))
return k
}
a:return l1+28
b:return 0
}
func Fn13115(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(l0+f))
if base.F64_lt(l,n)==0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[81]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[81]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[81]))=65536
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
func Fn13133(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(l0+f))
if base.F64_le(l,n)==0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[81]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[81]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[81]))=65536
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
func Fn13137(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,e,j,f,k,d int32
var g,h,c,l int64
i= *_i32(a,uint32(l1)+4)
b=l0+i
g= *_i64(a,uint32(b))
h=g+1
if h<g{e=5
*_i32(a,uint32(b)+8)=e
c=4890909195324358656
f=e
}else{j= *_i32(a,uint32(b)+8)
c=h
f=j
}
*_i64(a,uint32(b))=c
k= *_i32(a,uint32(l1)+12)
d=l0+k
*_i32(a,uint32(d)+8)=f
l=int64(uint64(c)>>32)
*_u32(a,uint32(d)+4)=uint32(l)
*_u32(a,uint32(d))=uint32(c)
return l1+28
}
func Fn13141(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,e,j,f,k,d int32
var g,h,c,l int64
i= *_i32(a,uint32(l1)+4)
b=l0+i
g= *_i64(a,uint32(b))
h=g-1
if g<=h{e=5
*_i32(a,uint32(b)+8)=e
c= -4332462841530417152
f=e
}else{j= *_i32(a,uint32(b)+8)
c=h
f=j
}
*_i64(a,uint32(b))=c
k= *_i32(a,uint32(l1)+12)
d=l0+k
*_i32(a,uint32(d)+8)=f
l=int64(uint64(c)>>32)
*_u32(a,uint32(d)+4)=uint32(l)
*_u32(a,uint32(d))=uint32(c)
return l1+28
}
func Fn13210(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,i,c,f,j,d,k,l,g,n,o,h int32
_,_=k,n
e= *(*int32)(unsafe.Add(a,_consts[83]))
b=e+l1<<2
i= *_i32(a,uint32(b))
if i&-4!=l0{c=b
for{f=c+2097152
j= *_i32(a,uint32(c)+uint32(_consts[84]))
if l0!=j&-4{c=f
continue
}
break
break
}
d=f
}else{d=b
}
k=28093216
l= *(*int32)(unsafe.Add(a,_consts[85]))
g=2
*(*int32)(unsafe.Add(a,_consts[85]))=(d-e)>>(uint(g)%32)
n=28093232
o= *(*int32)(unsafe.Add(a,_consts[86]))
h=1
*(*int32)(unsafe.Add(a,_consts[86]))=o-h
*_i32(a,uint32(d))=l<<(uint(g)%32)|h
return
}
func Fn13264(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,b,l,n,d int32
c= *_i32(a,uint32(l0)+28)
e=int32(*_u8(a,uint32(l0)+4))
if e&128!=0{goto c
}
if c==8{goto d
}
j=Fn11474(m,c<<4|8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
b:if b==0{goto e
}
l=20
*_u8(a,uint32(l0)+8)=uint8(l)
n= *_i32(a,uint32(l0)+12)
d=b-n<<2
*_i32(a,uint32(l0)+16)=d
*_i64(a,uint32(d-8))= -1
return 0
c:f=Fn11413(m,c<<4|8)
a=m.M
g=m.ExcPending
if g==0{b=f
goto b
}
a:return 0
d:h=Fn11474(m,136)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=h
goto b
e:return-1
}
func Fn13371(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k int32
var l int64
c=m.G0
b=c-32
m.G0=b
d= *_i32(a,uint32(l1)+24)
l= *_i64(a,uint32(l1)+28)
*_i64(a,uint32(b)+24)=l
e=Fn11832(m,b+24,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(g)+4)
i= *_i32(a,uint32(l1)+24)
j= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b+16))=e
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=h
Fn13872(m,64,9203886,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn13516(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,d,h,i,j,k,l,b,c,e,f,n int32
g= *_i32(a,uint32(l0)+12)
d=g+11
h=int32(*_u8(a,uint32(l0)+20))
if h!=0{goto a
}
k=Fn11462(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
b=k
c: *_i32(a,uint32(b))=0
c= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=c
if c!=0{goto d
}
e=l0
e: *_i32(a,uint32(e))=b
*_i32(a,uint32(l0)+4)=b
f= *_i32(a,uint32(l0)+12)
if f!=0{goto f
}
g:n= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=n+1
return
a:i=Fn11413(m,d)
a=m.M
j=m.ExcPending
if j==0{b=i
goto c
}
b:return
d:e=c
goto e
f:base.MemoryCopy(m,b+8,l1,f)
goto g
}
func Fn13559(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,j,k,h,c,l,n,o,p,q,i,b int32
var r int64
d=1
e= *(*int32)(unsafe.Add(a,_consts[29]))
if e==0{b=d
goto a
}
f= *_i32(a,uint32(e)+12)
if f==0{b=d
goto a
}
g= *_i32(a,uint32(f)+52)
if g==0{b=d
goto a
}
j= *_i32(a,uint32(l0)+32)
k= *_i32(a,uint32(g)+32)
if j!=k{b=d
goto a
}
h=0
c= *_i32(a,uint32(e)+16)
if c==l1{b=h
goto a
}
l= *_i32(a,uint32(c)+12)
if l&-1073741824==1073741824{goto b
}
c:b=1
a:return b
b:n=int32(*_u8(a,uint32(c)+15))
if n&64!=0{goto d
}
i=c
e:if i==l1{b=h
goto a
}
goto c
d:r=int64(*_u32(a,uint32(c)+8))
o=Fn13327(m,28089768,r)
a=m.M
p= *_i32(a,uint32(o))
q= *_i32(a,uint32(p))
i=q
goto e
}
func Fn13678(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,b,c,d,f,k,g,l,h,e,i int32
if l0==l2{goto b
}
j=base.B2i32(uint32(l1)<uint32(l3))
if uint32(l1)<uint32(l3){goto c
}
b=l3
d:if b==0{goto a
}
c=l0
d=l2
f=b
e:k=int32(*_u8(a,uint32(c)))
g=int32(*_u8(a,uint32(k)+uint32(_consts[87])))
l=int32(*_u8(a,uint32(d)))
h=int32(*_u8(a,uint32(l)+uint32(_consts[87])))
if g==h{goto f
}
return g-h
b:return 0
a:return base.B2i32(uint32(l3)<uint32(l1))-j
c:b=l1
goto d
f:e=1
i=f-e
if i!=0{c=c+e
d=d+e
f=i
goto e
}
goto a
goto a
}
func Fn13700(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,f,l,d,e,g,h,i,b,j,c int32
k=int32(*_u8(a,uint32(l1)+16))
if k&1!=0{goto b
}
i=l0
c:b= *_i32(a,uint32(i)+8)
j=base.B2i32(b==l1)
if b==l1{c=j
goto a
}
if b!=0{i=b
goto c
}
c=j
a:return c
b:f= *_i32(a,uint32(l0)+312)
if f==0{goto d
}
l= *_i32(a,uint32(l0)+328)
d=l
e=f-1
e:g= *_i32(a,uint32(d))
h=base.B2i32(g==l1)
if g==l1{c=h
goto a
}
if e!=0{d=d+4
e=e-1
goto e
}
c=h
goto a
d:return 0
}
func Fn13799(m*base.Module,l0 int32,l1 int32)float64{f:=m.M
var a,g,h,b,i,c float64
var d,j,k,e,l,n,o int32
a=float64(0)
d=int32(*(*uint8)(unsafe.Add(f,uint32(l0))))
if d!=0{goto b
}
if l1==0{c=a
goto a
}
o=l0
i=a
c: *(*int32)(unsafe.Add(f,uint32(l1)))=o
c=i
a:return c
b:if 248<=uint32((d-56)&255){goto d
}
n=l0
b=a
e:if l1==0{c=b
goto a
}
o=n
i=b
goto c
d:j=l0
g=a
k=d
f:h=base.F64_add(base.F64_add(base.F64_mul(g,float64(8)),base.F64_convert_i32_u(k)),float64(-48))
e=j+1
l=int32(*(*uint8)(unsafe.Add(f,uint32(e))))
if 247<uint32((l-56)&255){j=e
g=h
k=l
goto f
}
n=e
b=h
goto e
}
func Fn13839(m*base.Module,l0 int32)int32{a:=m.M
var f,g,b,h,d,i,e,j int32
var c int64
f= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(f-int32(uint32(g^-1)>>30)&1)<<4+104)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
d=b+56
Fn13598(m,d,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e=0
Fn13253(m,b,e,501,e)
a=m.M
j=m.ExcPending
if j==0{return d
}
a:return 0
}
func Fn13846(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,A,e,p,B,C,q,f,c,D,r,h,E,i,j int32
var F,s,k,G,l,n,H,t,g,u,I,v,w,d,x,J int32
var o,K,y int32
var L int64
z=m.G0
b=z-16
m.G0=b
A= *_i32(a,uint32(l0)+48)
e=A-56
p=12
B= *(*int32)(unsafe.Add(a,_consts[41]))
C= *_i32(a,uint32(l0)+80)
q=4
f= *_i32(a,uint32(e)+20)
c= *_i32(a,uint32(B+C*p+q))
D= *_i32(a,uint32(e)+8)
r=D&q
if r!=0{goto c
}
k=3
if uint32(f)<=uint32(c){d=k
goto a
}
G= *_i32(a,uint32(e)+16)
l=c
n=G+c<<5+8
d:H=int32(*_u8(a,uint32(n)))
if H!=0{g=l
u=k
goto b
}
t=l+1
if f!=t{l=t
n=n+32
goto d
}
d=k
a:x=d
e:if x!=3{goto f
}
y=1
g: *_i32(a,uint32(l1)+8)=y
m.G0=b+16
return
b:if uint32(f)<=uint32(g){d=u
goto a
}
if r!=0{goto h
}
I= *_i32(a,uint32(e)+16)
v=I+g<<5
w= *_i32(a,uint32(v)+24)
if w!=0{goto i
}
L= *_i64(a,uint32(v)+16)
*_i64(a,uint32(b))=L
j:d=2
goto a
c:h=3
if uint32(f)<=uint32(c){d=h
goto a
}
E= *_i32(a,uint32(e)+16)
i=c
j=E+c<<4+8
k:F=int32(*_u8(a,uint32(j)))
if F!=0{g=i
u=h
goto b
}
s=i+1
if f!=s{i=s
j=j+16
goto k
}
d=h
goto a
h: *_i64(a,uint32(b))=base.I64_extend_i32_u(g)
goto j
i: *_i32(a,uint32(b+p))=w
x=1
goto e
f:J= *_i32(a,uint32(b))
o=J<<3
K= *_i32(a,uint32(o))
*_i32(a,uint32(o))=K+1
*_i32(a,uint32(l1))=o
y=776
goto g
}
func Fn14034(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,p,i,j,k,q,d,b,r,s,l,t,e,u,v,w int32
var x,y,c,f,n,z,o,g int32
h= -1
if l0<0{goto f
}
p= *(*int32)(unsafe.Add(a,_consts[88]))
if p<=l0{goto g
}
i= *(*int32)(unsafe.Add(a,_consts[89]))
if i==0{goto h
}
j=i+l0*20
k= *_i32(a,uint32(j))
if 0<=k{d=k
goto c
}
q=int32(*_u8(a,uint32(j)+8))
if q!=1{d=l0
goto c
}
*(*int32)(unsafe.Add(a,_consts[15]))=8
d= -1
c:b=d
a:if b<0{g=h
goto b
}
r= *(*int32)(unsafe.Add(a,_consts[90]))
if r<=b{goto d
}
s= *(*int32)(unsafe.Add(a,_consts[91]))
l=s+b*12
t=int32(*_u8(a,uint32(l)))
if t!=1{goto d
}
e=0
u=Fn14032(m,l,b,l1,l2,e,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto e
}
return u
b:return g
f:b=l0
goto a
g:b=l0
goto a
h:b=l0
goto a
d:if l2!=0{goto i
}
j:y=m.G0
c=y-16
m.G0=c
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
f=Fn37748(m,b,c+8,1,c+4)
a=m.M
if f!=0{goto k
}
z= *_i32(a,uint32(c)+4)
o=z
l:m.G0=c+16
g=o
goto b
e:return 0
i:w=Fn14033(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto e
}
if w==0{g=h
goto b
}
goto j
k:if f==76{goto m
}
n=f
n: *(*int32)(unsafe.Add(a,_consts[15]))=n
o= -1
goto l
m:n=8
goto n
}
func Fn14104(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,f,h,i,v,w,b,j,e,x,k,y,g,l,z,n int32
var c,A,B,C,D,o,d,p,q,r,s,t,E,F,G int64
u=m.G0
f=u-16
m.G0=f
h=Fn14097(m,l0,f+12,28254700,28254704,1)
a=m.M
i= -1
if h==i{goto b
}
v= *(*int32)(unsafe.Add(a,_consts[67]))
w=m.G0
b=w+ -64
m.G0=b
j=Fn37751(m,h,1,v,b)
a=m.M
if j!=0{goto c
}
c=0
*_i64(a,uint32(l1)+24)=c
A= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l1)+16)=A
B= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1)+8)=B
C= *_i64(a,uint32(b))
*_i64(a,uint32(l1))=C
*_i64(a,uint32(l1)+32)=c
*_i64(a,uint32(l1)+40)=c
*_i64(a,uint32(l1)+56)=c
D= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l1)+48)=D
*_i64(a,uint32(l1)+64)=c
e=0
*_i32(a,uint32(l1)+100)=e
*_i32(a,uint32(l1)+84)=e
o= *_i64(a,uint32(b)+56)
d=1000000000
p=base.I64_div_u_s(o,d)
*_i64(a,uint32(l1)+104)=p
q= *_i64(a,uint32(b)+48)
r=base.I64_div_u_s(q,d)
*_i64(a,uint32(l1)+88)=r
s= *_i64(a,uint32(b)+40)
t=base.I64_div_u_s(s,d)
*_i64(a,uint32(l1)+72)=t
E=s-t*d
*_u32(a,uint32(l1)+80)=uint32(E)
F=q-r*d
*_u32(a,uint32(l1)+96)=uint32(F)
G=o-p*d
*_u32(a,uint32(l1)+112)=uint32(G)
*_i32(a,uint32(l1)+140)=e
*_i64(a,uint32(l1)+132)=c
*_i64(a,uint32(l1)+124)=c
*_i64(a,uint32(l1)+116)=c
x=int32(*_u8(a,uint32(b)+16))
k=(x-2)&255
if 5<uint32(k){g=e
goto a
}
y=int32(*_u16(a,uint32(k<<1)+uint32(_consts[92])))
*_i32(a,uint32(l1+24))=y
g=e
a:m.G0=b- -64
l=g
d:m.G0=f+16
if l!=0{goto e
}
Fn14103(m,l0,l1,1)
a=m.M
z=m.ExcPending
if z!=0{goto f
}
n=0
g:return n
b: *(*int32)(unsafe.Add(a,_consts[15]))=44
l=i
goto d
c: *(*int32)(unsafe.Add(a,_consts[15]))=j
g= -1
goto a
e:n= -1
goto g
f:return 0
}
func Fn14294(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o int32
_=d
c=m.G0
b=c-32
m.G0=b
*_i32(a,uint32(b)+28)=l2
d=Fn13849(m,b+24,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b))=l0
f= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+4)=f
g=Fn13850(m,b+20,0,8623275,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+20)
m.Gophper.Ext_problem(m,i,g)
a=m.M
j= *_i32(a,uint32(b)+24)
Fn11415(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b)+20)
Fn11415(m,l)
a=m.M
n=m.ExcPending
if n==0{o=1
*(*uint8)(unsafe.Add(a,_consts[93]))=uint8(o)
m.G0=b+32
return
}
a:return
}
func Fn14331(m*base.Module,l0 int64,l1 int32){a:=m.M
var r,b,h,s,t,i,u,j,v,k,l,d,w,n,f,e int32
var o,g,p,q,x,y,z int32
var c,A,B int64
_=y
r= *(*int32)(unsafe.Add(a,_consts[94]))
if r!=base.I32_wrap_i64(int64(uint64(l0)>>32)){goto a
}
b= *(*int32)(unsafe.Add(a,_consts[95]))
if b==0{goto a
}
c=l0&4294967295
h=0
s=int32(*_u8(a,uint32(b)+8))
if s&4!=0{goto e
}
j= *_i32(a,uint32(b)+16)
v= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(j+(v|base.I32_wrap_i64(c))<<2))
if k== -1{f=h
goto b
}
l=k
f:d=l+j
B= *_i64(a,uint32(d)+16)
if B!=c{goto c
}
w= *_i32(a,uint32(d)+24)
if w!=0{goto c
}
e=d
d:if e==0{goto a
}
o= *_i32(a,uint32(e))
g= *_i32(a,uint32(o)+16)
p=g-l1
if uint32(p)<=uint32(g){goto g
}
q=0
h: *_i32(a,uint32(o)+16)=q
if uint32(l1)<uint32(g){goto a
}
x= *(*int32)(unsafe.Add(a,_consts[95]))
y=Fn13312(m,x,c)
a=m.M
z=m.ExcPending
if z!=0{goto i
}
a:return
b:e=f
goto d
e:A=int64(*_u32(a,uint32(b)+20))
if uint64(c)<uint64(A){goto j
}
k:e=0
goto d
j:t= *_i32(a,uint32(b)+16)
i=t+base.I32_wrap_i64(c)<<4
u=int32(*_u8(a,uint32(i)+8))
if u!=0{f=i
goto b
}
goto k
l:f=h
goto b
c:n= *_i32(a,uint32(d)+12)
if n!= -1{l=n
goto f
}
goto l
g:q=p
goto h
i:return
}
func Fn14345(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,c,f,g,h,i,j,k,l,n int32
var o int64
_,_=g,k
d= *_i32(a,uint32(l0)+28)
if d!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
c=b-48
f=int32(*_u8(a,uint32(b-40)))
if f==1{goto d
}
j=int32(*_u8(a,uint32(b-39)))
if j!=1{goto e
}
f:k=Fn11970(m,0,8708624,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
c:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
b:return
e:Fn14341(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
d:o= *_i64(a,uint32(c))
if o==0{goto g
}
i=int32(*_u8(a,uint32(b-39)))
if i!=0{goto f
}
goto b
g:g=Fn11970(m,0,8642691,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
}
func Fn14439(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,i,j,d,k,b,g,h,l,e int32
c=0
if l1==c{e=c
goto a
}
if l2==0{e=c
goto a
}
f=1
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i))
d=m.T0[j].(func(*base.Module,int32,int32)int32)(m,l0,l2+f)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
b=c
c:g=int32(*_u8(a,uint32(l1+b)))
*_u8(a,uint32(b+d))=uint8(g)
h=b+1
if g==0{goto d
}
if b!=l2-f{b=h
goto c
}
d:l=0
*_u8(a,uint32(h+d))=uint8(l)
e=d
a:return e
b:return 0
}
func Fn14446(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,b,y,f,d,z,g,p,q,h,r,s,t,i,c,A int32
var j,k,e,B,l,u,v,w,C,D,x,n int32
o=0
b=int32(*_i8(a,uint32(l0)))
if 127<uint32(b){f=b
goto a
}
y= *_i32(a,uint32(b<<2)+uint32(_consts[96]))
if y&64==0{f=b
goto a
}
f=b+32
a:d=int32(*_i8(a,uint32(l1)))
if 127<uint32(d){g=d
goto b
}
z= *_i32(a,uint32(d<<2)+uint32(_consts[96]))
if z&64==0{g=d
goto b
}
g=d+32
b:if f==g{goto f
}
u=l0
v=l1
w=l2
g:if w==0{goto h
}
C=int32(*_i8(a,uint32(u)))
D=int32(*_i8(a,uint32(v)))
if D<C{goto i
}
x= -1
j:n=x
c:return n
f:p=l0
q=l1
h=l2
r=b
k:if r&255==0{n=o
goto c
}
if h==0{n=o
goto c
}
s=1
t=h-s
i=p+s
c=int32(*_i8(a,uint32(i)))
if 127<uint32(c){j=c
goto d
}
A= *_i32(a,uint32(c<<2)+uint32(_consts[96]))
if A&64==0{j=c
goto d
}
j=c+32
d:k=q+1
e=int32(*_i8(a,uint32(k)))
if 127<uint32(e){l=e
goto e
}
B= *_i32(a,uint32(e<<2)+uint32(_consts[96]))
if B&64==0{l=e
goto e
}
l=e+32
e:if j==l{p=i
q=k
h=t
r=c
goto k
}
u=i
v=k
w=t
goto g
h:return 0
i:x=1
goto j
}
func Fn14729(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,j,f,g,c,h,k,i int32
if l0==0{goto a
}
d= *_i32(a,uint32(l0)+12)
if d==0{goto a
}
b=d
c:e= *_i32(a,uint32(b)+28)
if e!=0{goto d
}
e:f= *_i32(a,uint32(b)+8)
if f!=0{b=f
goto c
}
a:return 0
f:g= *_i32(a,uint32(b)+12)
if g==0{goto a
}
c=g
g:h= *_i32(a,uint32(c)+28)
if h==0{goto b
}
k= *_i32(a,uint32(h))
if k!=46{goto b
}
return c
d:j= *_i32(a,uint32(e))
if j==48{goto f
}
goto e
b:i= *_i32(a,uint32(c)+8)
if i!=0{c=i
goto g
}
goto a
goto a
}
func Fn14742(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p int32
var c int64
d= *_i32(a,uint32(l0)+uint32(_consts[97]))
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e))
b=m.T0[f].(func(*base.Module,int32,int32)int32)(m,d,28)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+24)=0
c=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
h= *_i32(a,uint32(l0)+uint32(_consts[97]))
i=Fn14437(m,h,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+20)=i
k= *_i32(a,uint32(l0)+uint32(_consts[97]))
l=Fn14437(m,k,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+16)=34
*_i32(a,uint32(b)+24)=l
o=Fn14627(m,l0,b)
a=m.M
p=m.ExcPending
if p==0{*_i32(a,uint32(b)+4)=o
return b
}
a:return 0
}
func Fn15093(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,g,h,f int32
if l0==0{goto a
}
if l1==0{goto b
}
b= *_i32(a,uint32(l0)+4)
if uint32(b)<uint32(l1){goto a
}
c=b-l1
*_i32(a,uint32(l0)+4)=c
d= *_i32(a,uint32(l0))
e=d+l1
g= *_i32(a,uint32(l0)+12)
if g==3{goto c
}
f=c+1
if f==0{goto a
}
base.MemoryCopy(m,d,e,f)
a:return
b:return
c: *_i32(a,uint32(l0))=e
h= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=h-l1
goto a
}
func Fn15129(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,b,j,k,l,n,o,p,q,r int32
c=m.G0
d=m.G4
if c-d<65536{goto d
}
e=m.G0
m.G0=e-32
if l0==0{goto b
}
f=int32(*_u8(a,uint32(l0)+24))
if f&1!=0{goto b
}
g= *_i32(a,uint32(l0))
h= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[h].(func(*base.Module,int32))(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *_i32(a,uint32(l0)+20)
if b!=0{goto e
}
c:p= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[p].(func(*base.Module,int32))(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:r=m.G0
m.G0=r+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:j= *_i32(a,uint32(l0)+12)
m.T0[b].(func(*base.Module,int32))(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l0)+20)
m.T0[n].(func(*base.Module,int32))(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
goto c
}
func Fn15282(m*base.Module,l0 int32){a:=m.M
var b,h,q,r,g,c,e,f,s,k,t,u,d,l,n,o int32
var p,i,j,v int32
b= *_i32(a,uint32(l0)+36)
h= *_i32(a,uint32(b))
if h==0{}else{q= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(b)+12)
g=q-r
if uint32(g)<81{}else{c= *_i32(a,uint32(h)+16)
e=g-80
f=0
if c==f{d=f
}else{if e==0{d=f
}else{s= *_i32(a,uint32(c)+20)
if s&3!=0{d=f
}else{k= *_i32(a,uint32(c)+8)
if uint32(k)<uint32(e){d=f
}else{*_i32(a,uint32(c)+8)=k-e
t= *_i32(a,uint32(c))
*_i32(a,uint32(c))=t+e
u= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=u-e
d=e
}
}
}
}
if d!=0{l= *_i32(a,uint32(b)+36)
n=l+d
if uint32(n)<uint32(l){o= -1
}else{o=n
}
*_i32(a,uint32(b)+36)=o
p=g-d
}else{p=g
}
i= *_i32(a,uint32(h)+16)
if i==0{}else{if b==0{}else{j= *_i32(a,uint32(i))
*_i32(a,uint32(b)+12)=j
*_i32(a,uint32(b)+16)=p+j
v= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+20)=j+v
}
}
}
}
return
}
func Fn15348(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,e,b,f,g,i,h,j,c int32
a=0
if l0==a{c=a
goto a
}
if l1==0{c=a
goto a
}
e=int32(*(*uint8)(unsafe.Add(d,uint32(l0))))
if e==58{c=a
goto a
}
b=a
f=e
c:g=f&255
if g==0{goto b
}
if g!=58{goto d
}
h=l0+b+1
j=int32(*(*uint8)(unsafe.Add(d,uint32(h))))
if j==0{goto b
}
*(*int32)(unsafe.Add(d,uint32(l1)))=b
return h
a:return c
b:c=0
goto a
d:i=int32(*(*uint8)(unsafe.Add(d,uint32(b+(l0+1)))))
b=b+1
f=i
goto c
}
func Fn15422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,b,i,j,k,l,n,o,p,c,h,d int32
e=0
f=1
if l3==e{d=f
goto b
}
g=0
*_i32(a,uint32(l3))=g
b=Fn15396(m,l0,l1,l2,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{d=f
goto b
}
j= *_i32(a,uint32(b)+4)
switch j-2{case 0:goto d
default:c=e
case 14:goto e
}
c: *_i32(a,uint32(l3))=c
if c!=0{goto f
}
h= -1
g:d=h
b:return d
a:return 0
e:n= *_i32(a,uint32(b)+48)
o=Fn15578(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=o
goto c
d:k=Fn15408(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=k
goto c
f:h=0
goto g
}
func Fn15444(m*base.Module,l0 int32)int32{b:=m.M
var c,f,d,a,g,e int32
if l0==0{goto a
}
c=1
f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if uint32(c)<uint32(f-3){goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+40))
if d==0{e=c
goto b
}
a=d
c:g=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
switch g{case 0:goto d
default:case 9,10,13,32:goto e
}
a:e=0
b:return e
d:return 1
e:a=a+1
goto c
}
func Fn15447(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,x,j,k,y,Q,z,c,A,l,n,B,R,C,d,D int32
var o,p,E,S,F,e,q,G,r,s,H,T,I,f,J,t int32
var u,K,U,L,g,N,v,w,O,V,P,h,b int32
if l0|l1==0{b= -1
goto a
}
if l1!=0{goto h
}
i:if l0!=0{goto j
}
k:b=0
a:return b
h:i=1
x=9251038
if l1==x{goto l
}
if l1==0{goto m
}
j=l1
k=x
n:y=int32(*_u8(a,uint32(j)))
Q=int32(*_u8(a,uint32(k)))
if y!=Q{goto o
}
z=1
if y!=0{j=j+z
k=k+z
goto n
}
c=1
b:if c!=0{b=i
goto a
}
A=9251003
if l1==A{goto p
}
if l1==0{goto q
}
l=l1
n=A
r:B=int32(*_u8(a,uint32(l)))
R=int32(*_u8(a,uint32(n)))
if B!=R{goto s
}
C=1
if B!=0{l=l+C
n=n+C
goto r
}
d=1
c:if d!=0{b=i
goto a
}
D=9251148
if l1==D{goto t
}
if l1==0{goto u
}
o=l1
p=D
v:E=int32(*_u8(a,uint32(o)))
S=int32(*_u8(a,uint32(p)))
if E!=S{goto w
}
F=1
if E!=0{o=o+F
p=p+F
goto v
}
e=1
d:if e!=0{b=i
goto a
}
goto i
l:c=1
goto b
m:c=0
goto b
o:c=0
goto b
p:d=1
goto c
q:d=0
goto c
s:d=0
goto c
t:e=1
goto d
u:e=0
goto d
w:e=0
goto d
j:q=1
G=8997261
if l0==G{goto x
}
if l0==0{goto y
}
r=l0
s=G
z:H=int32(*_u8(a,uint32(r)))
T=int32(*_u8(a,uint32(s)))
if H!=T{goto A
}
I=1
if H!=0{r=r+I
s=s+I
goto z
}
f=1
e:if f!=0{b=q
goto a
}
J=8997070
if l0==J{goto B
}
if l0==0{goto C
}
t=l0
u=J
D:K=int32(*_u8(a,uint32(t)))
U=int32(*_u8(a,uint32(u)))
if K!=U{goto E
}
L=1
if K!=0{t=t+L
u=u+L
goto D
}
g=1
f:if g!=0{b=q
goto a
}
N=8997370
if l0==N{goto F
}
if l0==0{goto G
}
v=l0
w=N
H:O=int32(*_u8(a,uint32(v)))
V=int32(*_u8(a,uint32(w)))
if O!=V{goto I
}
P=1
if O!=0{v=v+P
w=w+P
goto H
}
h=1
g:if h!=0{b=q
goto a
}
goto k
x:f=1
goto e
y:f=0
goto e
A:f=0
goto e
B:g=1
goto f
C:g=0
goto f
E:g=0
goto f
F:h=1
goto g
G:h=0
goto g
I:h=0
goto g
}
func Fn15517(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,n,d,f,h,o,j,g,p,i,q,r,k,s,t,u int32
var v,e,l,w,x,c int32
b=0
n=m.G0
d=n-16
m.G0=d
*_i32(a,uint32(d)+12)=b
if l0==b{c=b
goto a
}
if l2==0{c=b
goto a
}
if l1==0{c=b
goto a
}
f= *_i32(a,uint32(l0)+44)
if f==0{c=b
goto a
}
h=Fn15349(m,l2,d+12)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
if h==0{c=b
goto a
}
j= *_i32(a,uint32(d)+12)
g=0
p=m.G0
i=p-16
m.G0=i
if f==g{e=g
goto b
}
if h==0{e=g
goto b
}
q= *_i32(a,uint32(f)+4)
if q==0{e=g
goto b
}
r= *_i32(a,uint32(f)+16)
k=0
s=Fn15169(m,r,h,j,l1,k)
a=m.M
t=Fn15170(m,f,h,j,l1,s,i+12)
a=m.M
u= *_i32(a,uint32(i)+12)
if u==k{e=g
goto b
}
v= *_i32(a,uint32(t)+16)
e=v
b:m.G0=i+16
l= *_i32(a,uint32(d)+12)
if l==0{c=e
goto a
}
w= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[w].(func(*base.Module,int32))(m,l)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
c=e
a:m.G0=d+16
return c
c:return 0
}
func Fn15566(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,h,d,e,i,j,k int32
var c int64
f= *(*int32)(unsafe.Add(a,_consts[98]))
b=m.T0[f].(func(*base.Module,int32)int32)(m,36)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b:c=0
*_i64(a,uint32(b)+24)=c
*_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+24)= -1
h=Fn37997(m,l0)
a=m.M
d=1
e=Fn15071(m,l0,h,int32(uint32(l1)>>(uint(d)%32))&d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+16)=e
if e!=0{goto d
}
j= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto c
d:return b
}
func Fn15705(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,b,h,i,j,c,k,l,n,o,d int32
if l0==0{goto c
}
e= *_i32(a,uint32(l0)+4)
if e!=0{goto d
}
b= *_i32(a,uint32(l0)+64)
if b==0{goto a
}
h= *_i32(a,uint32(b)+4)
if h!=1{goto a
}
i= *_i32(a,uint32(l0)+16)
switch i-2{case 0,2:goto a
default:}
j=int32(*_u8(a,uint32(b)+58))
if j&1!=0{goto a
}
e:c=Fn15694(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if c!=1{d=c
goto f
}
l= *_i32(a,uint32(l0)+64)
if l!=b{goto e
}
a:n=Fn15694(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
d=n
f:return d
c:return-1
d:f=Fn15706(m,l0)
a=m.M
g=m.ExcPending
if g==0{return f
}
b:return 0
}
func Fn15738(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,c,e,f,g,b,h,i,j,k,l,n int32
_=f
d=0
if l0==d{goto b
}
c=Fn15567(m,l0,l1,l2,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c==0{goto c
}
b=Fn15708(m,c,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto d
}
j= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=j|1
k=Fn15737(m,b,l3,l4,l5)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if 0<=k{goto e
}
Fn15716(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f:return d
b:return 0
a:return 0
c:if l1==0{goto f
}
f=m.T0[l1].(func(*base.Module,int32)int32)(m,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return 0
d:Fn15548(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
e:return b
}
func Fn15791(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,i,c,j,d,k,e,l,n,o,p int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+8)
if c!=0{goto f
}
g:d= *_i32(a,uint32(l0)+28)
if d!=0{goto h
}
i:e= *_i32(a,uint32(l0)+24)
if e!=0{goto j
}
b:n= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn15791(m,b)
a=m.M
i=m.ExcPending
if i==0{goto e
}
a:return
f:Fn15791(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto g
h:Fn15165(m,d,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto i
j:Fn15165(m,e,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn15846(m*base.Module,l0 int32)int32{b:=m.M
var f,a,g,c,h,i,d int32
var e int64
f= *(*int32)(unsafe.Add(b,_consts[98]))
a=m.T0[f].(func(*base.Module,int32)int32)(m,116)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto b
}
base.MemoryFill(m,a,int32(0),int32(116))
e=0
*(*int64)(unsafe.Add(b,uint32(a)+44))=e
*(*int32)(unsafe.Add(b,uint32(a)+20))=l0
*(*int64)(unsafe.Add(b,uint32(a)+52))=e
if l0!=0{goto c
}
d:d=0
*(*int32)(unsafe.Add(b,uint32(a)+80))=d
*(*int64)(unsafe.Add(b,uint32(a)+64))=0
*(*int32)(unsafe.Add(b,uint32(a)+40))=d
return a
a:return 0
b:c=0
Fn15147(m,c,c,c,19,c)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
return a
c:i= *(*int32)(unsafe.Add(b,uint32(l0)+12))
*(*int32)(unsafe.Add(b,uint32(a)+36))=i
goto d
}
func Fn15941(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,s,ac,bn,ad,l,n,g,ae,af,ag,ah,ai,aj,t int32
var ak,al,u,am,an,v,ao,ap,aq,ar,w,x,y,z,as,at int32
var A,au,av,aw,b,ax,B,ay,bo,bp,bq,br,bs,bt,az,C int32
var D,aA,bu,c,aB,bv,aC,o,k,h,aD,aE,aF,aG,aH,aI int32
var E,aJ,aK,F,aL,aM,G,aN,aO,aP,aQ,H,I,J,K,aR int32
var aS,L,aT,aU,aV,d,aW,N,aX,bw,bx,by,bz,bA,bB,aY int32
var O,P,aZ,bC,e,bD,p,i,a0,a1,a2,a3,a4,a5,Q,a6 int32
var a7,R,a8,a9,S,ba,bb,bc,bd,T,U,V,W,be,bf,X int32
var bg,bh,bi,f,bj,Y,bk,bE,bF,bG,bH,bI,bJ,bl,Z,aa int32
var bm,bK,j,ab int32
if l0==0{goto o
}
if l1==0{goto p
}
q= *_i32(a,uint32(l0)+4)
if l2==q{goto q
}
if l2==0{goto r
}
if q==0{goto s
}
r=l2
s=q
t:ac=int32(*_u8(a,uint32(r)))
bn=int32(*_u8(a,uint32(s)))
if ac!=bn{goto u
}
ad=1
if ac!=0{r=r+ad
s=s+ad
goto t
}
l=1
d:if l!=0{goto v
}
w:aB= *_i32(a,uint32(l0)+48)
if aB==0{goto x
}
bv= *_i32(a,uint32(aB)+8)
aC=bv
y:if aC<2{goto z
}
o= *_i32(a,uint32(l0)+48)
if l2!=0{goto A
}
k=9582942
B:h=0
if o==h{e=h
goto a
}
if k==0{e=h
goto a
}
aD= *_i32(a,uint32(o)+4)
if aD==0{e=h
goto a
}
aE= *_i32(a,uint32(o)+16)
aF=base.I32_rotl(aE,int32(15))
aG=aE^15104
aH=int32(*_u8(a,uint32(k)))
if aH!=0{goto C
}
G=aG
aN=aF
D:aO= *_i32(a,uint32(o))
aP=G*81
aQ=7
H=5
I=base.I32_rotl(aP+base.I32_rotl(aN+G*9,aQ)*H,aQ)*H
J=I^aP+base.I32_rotl(I,int32(14))
K=J^I+base.I32_rotl(J,int32(26))
aR=K^J+base.I32_rotl(K,H)
aS=aR^K+base.I32_rotl(aR,int32(24))
L=aD-1
aT=aS&L
aU=aO+aT*20
aV= *_i32(a,uint32(aU))
if aV==0{e=h
goto a
}
d=aU
aW=aV
N=0
E:if aW!=aS|-2147483648{goto e
}
aX= *_i32(a,uint32(d)+4)
bw= *_i32(a,uint32(o)+12)
if bw==0{goto f
}
if k!=aX{goto f
}
bx= *_i32(a,uint32(d)+8)
if bx!=0{goto f
}
by= *_i32(a,uint32(d)+12)
if by==0{goto k
}
f:bz=Fn37990(m,aX,k)
a=m.M
if bz!=0{goto e
}
bA= *_i32(a,uint32(d)+8)
if bA!=0{goto e
}
bB= *_i32(a,uint32(d)+12)
if bB==0{goto k
}
e:aY=N+(aT+1)
if aY&L!=0{goto F
}
O=aO
G:P= *_i32(a,uint32(O))
if P==0{e=h
goto a
}
aZ=N+1
if uint32(aZ)<=uint32((aY-P)&L){d=O
aW=P
N=aZ
goto E
}
e=h
a:if e==0{ab=0
goto l
}
bD= *_i32(a,uint32(e)+52)
p= *_i32(a,uint32(bD)+32)
i=0
if p==i{j=i
goto b
}
if l1==0{j=i
goto b
}
a0= *_i32(a,uint32(p)+4)
if a0==0{j=i
goto b
}
a1= *_i32(a,uint32(p)+16)
a2=base.I32_rotl(a1,int32(15))
a3=a1^15104
a4=int32(*_u8(a,uint32(l1)))
if a4!=0{goto H
}
S=a3
ba=a2
I:bb= *_i32(a,uint32(p))
bc=S*81
bd=7
T=5
U=base.I32_rotl(bc+base.I32_rotl(ba+S*9,bd)*T,bd)*T
V=U^bc+base.I32_rotl(U,int32(14))
W=V^U+base.I32_rotl(V,int32(26))
be=W^V+base.I32_rotl(W,T)
bf=be^W+base.I32_rotl(be,int32(24))
X=a0-1
bg=bf&X
bh=bb+bg*20
bi= *_i32(a,uint32(bh))
if bi==0{j=i
goto b
}
f=bh
bj=bi
Y=0
J:if bj!=bf|-2147483648{goto g
}
bk= *_i32(a,uint32(f)+4)
bE= *_i32(a,uint32(p)+12)
if bE==0{goto h
}
if l1!=bk{goto h
}
bF= *_i32(a,uint32(f)+8)
if bF!=0{goto h
}
bG= *_i32(a,uint32(f)+12)
if bG==0{goto m
}
h:bH=Fn37990(m,bk,l1)
a=m.M
if bH!=0{goto g
}
bI= *_i32(a,uint32(f)+8)
if bI!=0{goto g
}
bJ= *_i32(a,uint32(f)+12)
if bJ==0{goto m
}
g:bl=Y+(bg+1)
if bl&X!=0{goto K
}
Z=bb
L:aa= *_i32(a,uint32(Z))
if aa==0{j=i
goto b
}
bm=Y+1
if uint32(bm)<=uint32((bl-aa)&X){f=Z
bj=aa
Y=bm
goto J
}
j=i
b:ab=j
l:return ab
o:return 0
p:return 0
q:l=1
goto d
r:l=0
goto d
s:l=0
goto d
u:l=0
goto d
v:n= *_i32(a,uint32(l0)+32)
g=0
if n==g{c=g
goto c
}
if l1==0{c=g
goto c
}
ae= *_i32(a,uint32(n)+4)
if ae==0{c=g
goto c
}
af= *_i32(a,uint32(n)+16)
ag=base.I32_rotl(af,int32(15))
ah=af^15104
ai=int32(*_u8(a,uint32(l1)))
if ai!=0{goto M
}
v=ah
ao=ag
N:ap= *_i32(a,uint32(n))
aq=v*81
ar=7
w=5
x=base.I32_rotl(aq+base.I32_rotl(ao+v*9,ar)*w,ar)*w
y=x^aq+base.I32_rotl(x,int32(14))
z=y^x+base.I32_rotl(y,int32(26))
as=z^y+base.I32_rotl(z,w)
at=as^z+base.I32_rotl(as,int32(24))
A=ae-1
au=at&A
av=ap+au*20
aw= *_i32(a,uint32(av))
if aw==0{c=g
goto c
}
b=av
ax=aw
B=0
O:if ax!=at|-2147483648{goto i
}
ay= *_i32(a,uint32(b)+4)
bo= *_i32(a,uint32(n)+12)
if bo==0{goto j
}
if l1!=ay{goto j
}
bp= *_i32(a,uint32(b)+8)
if bp!=0{goto j
}
bq= *_i32(a,uint32(b)+12)
if bq==0{goto n
}
j:br=Fn37990(m,ay,l1)
a=m.M
if br!=0{goto i
}
bs= *_i32(a,uint32(b)+8)
if bs!=0{goto i
}
bt= *_i32(a,uint32(b)+12)
if bt==0{goto n
}
i:az=B+(au+1)
if az&A!=0{goto P
}
C=ap
Q:D= *_i32(a,uint32(C))
if D==0{c=g
goto c
}
aA=B+1
if uint32(aA)<=uint32((az-D)&A){b=C
ax=D
B=aA
goto O
}
c=g
c:if c!=0{ab=c
goto l
}
goto w
M:aj=ai
t=l1+1
ak=ah
al=ag
R:u=(ak+aj&255)*9
am=base.I32_rotl(u+al,int32(7))*5
an=int32(*_u8(a,uint32(t)))
if an!=0{aj=an
t=t+1
ak=u
al=am
goto R
}
v=u
ao=am
goto N
S:bu= *_i32(a,uint32(b)+16)
c=bu
goto c
n:goto S
P:C=b+20
goto Q
x:aC= -1
goto y
z:return 0
A:k=l2
goto B
C:aI=aH
E=k+1
aJ=aG
aK=aF
T:F=(aJ+aI&255)*9
aL=base.I32_rotl(F+aK,int32(7))*5
aM=int32(*_u8(a,uint32(E)))
if aM!=0{aI=aM
E=E+1
aJ=F
aK=aL
goto T
}
G=F
aN=aL
goto D
U:bC= *_i32(a,uint32(d)+16)
e=bC
goto a
k:goto U
F:O=d+20
goto G
H:a5=a4
Q=l1+1
a6=a3
a7=a2
V:R=(a6+a5&255)*9
a8=base.I32_rotl(R+a7,int32(7))*5
a9=int32(*_u8(a,uint32(Q)))
if a9!=0{a5=a9
Q=Q+1
a6=R
a7=a8
goto V
}
S=R
ba=a8
goto I
W:bK= *_i32(a,uint32(f)+16)
j=bK
goto b
m:goto W
K:Z=f+20
goto L
}
func Fn15965(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,i,j,k,b,l,h int32
c= *_i32(a,uint32(l0)+96)
if c<0{goto a
}
d= *_i32(a,uint32(l0)+176)
if base.B2i32(d!= -1)&base.B2i32(d<=c)!=0{goto a
}
e= *_i32(a,uint32(l0)+108)
f= *_i32(a,uint32(e)+32)
if f&32!=0{goto c
}
d:g=3
i=Fn15959(m,l0,g,l1,l2,g)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!= -1{goto a
}
Fn15891(m,l0,8724768,9551394)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(l0)+52)= -1
b= *_i32(a,uint32(l0)+40)
if b==0{goto a
}
*_i32(a,uint32(b)+212)=2
l= *_i32(a,uint32(b)+84)
if l!=0{goto a
}
h=111
*_i32(a,uint32(b)+388)=h
*_i32(a,uint32(b)+84)=h
*_i32(a,uint32(b)+12)=0
a:return
c: *_i32(a,uint32(e)+32)=f& -33
goto d
b:return
}
func Fn15966(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,h,i,j,b,k,g int32
c= *_i32(a,uint32(l0)+96)
if c<0{goto a
}
d= *_i32(a,uint32(l0)+176)
if base.B2i32(d!= -1)&base.B2i32(d<=c)!=0{goto a
}
e= *_i32(a,uint32(l0)+108)
f= *_i32(a,uint32(e)+32)
if f&32!=0{goto c
}
d:h=Fn15959(m,l0,4,l1,l2,3)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h!= -1{goto a
}
Fn15891(m,l0,8724768,9551394)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
*_i32(a,uint32(l0)+52)= -1
b= *_i32(a,uint32(l0)+40)
if b==0{goto a
}
*_i32(a,uint32(b)+212)=2
k= *_i32(a,uint32(b)+84)
if k!=0{goto a
}
g=111
*_i32(a,uint32(b)+388)=g
*_i32(a,uint32(b)+84)=g
*_i32(a,uint32(b)+12)=0
a:return
c: *_i32(a,uint32(e)+32)=f& -33
goto d
b:return
}
func Fn16019(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,s,ac,bn,ad,l,n,g,ae,af,ag,ah,ai,aj,t int32
var ak,al,u,am,an,v,ao,ap,aq,ar,w,x,y,z,as,at int32
var A,au,av,aw,b,ax,B,ay,bo,bp,bq,br,bs,bt,az,C int32
var D,aA,bu,c,aB,bv,aC,o,k,h,aD,aE,aF,aG,aH,aI int32
var E,aJ,aK,F,aL,aM,G,aN,aO,aP,aQ,H,I,J,K,aR int32
var aS,L,aT,aU,aV,d,aW,N,aX,bw,bx,by,bz,bA,bB,aY int32
var O,P,aZ,bC,e,bD,p,i,a0,a1,a2,a3,a4,a5,Q,a6 int32
var a7,R,a8,a9,S,ba,bb,bc,bd,T,U,V,W,be,bf,X int32
var bg,bh,bi,f,bj,Y,bk,bE,bF,bG,bH,bI,bJ,bl,Z,aa int32
var bm,bK,j,ab int32
if l0==0{goto o
}
if l1==0{goto p
}
q= *_i32(a,uint32(l0)+4)
if l2==q{goto q
}
if l2==0{goto r
}
if q==0{goto s
}
r=l2
s=q
t:ac=int32(*_u8(a,uint32(r)))
bn=int32(*_u8(a,uint32(s)))
if ac!=bn{goto u
}
ad=1
if ac!=0{r=r+ad
s=s+ad
goto t
}
l=1
d:if l!=0{goto v
}
w:aB= *_i32(a,uint32(l0)+48)
if aB==0{goto x
}
bv= *_i32(a,uint32(aB)+8)
aC=bv
y:if aC<2{goto z
}
o= *_i32(a,uint32(l0)+48)
if l2!=0{goto A
}
k=9582942
B:h=0
if o==h{e=h
goto a
}
if k==0{e=h
goto a
}
aD= *_i32(a,uint32(o)+4)
if aD==0{e=h
goto a
}
aE= *_i32(a,uint32(o)+16)
aF=base.I32_rotl(aE,int32(15))
aG=aE^15104
aH=int32(*_u8(a,uint32(k)))
if aH!=0{goto C
}
G=aG
aN=aF
D:aO= *_i32(a,uint32(o))
aP=G*81
aQ=7
H=5
I=base.I32_rotl(aP+base.I32_rotl(aN+G*9,aQ)*H,aQ)*H
J=I^aP+base.I32_rotl(I,int32(14))
K=J^I+base.I32_rotl(J,int32(26))
aR=K^J+base.I32_rotl(K,H)
aS=aR^K+base.I32_rotl(aR,int32(24))
L=aD-1
aT=aS&L
aU=aO+aT*20
aV= *_i32(a,uint32(aU))
if aV==0{e=h
goto a
}
d=aU
aW=aV
N=0
E:if aW!=aS|-2147483648{goto e
}
aX= *_i32(a,uint32(d)+4)
bw= *_i32(a,uint32(o)+12)
if bw==0{goto f
}
if k!=aX{goto f
}
bx= *_i32(a,uint32(d)+8)
if bx!=0{goto f
}
by= *_i32(a,uint32(d)+12)
if by==0{goto k
}
f:bz=Fn37990(m,aX,k)
a=m.M
if bz!=0{goto e
}
bA= *_i32(a,uint32(d)+8)
if bA!=0{goto e
}
bB= *_i32(a,uint32(d)+12)
if bB==0{goto k
}
e:aY=N+(aT+1)
if aY&L!=0{goto F
}
O=aO
G:P= *_i32(a,uint32(O))
if P==0{e=h
goto a
}
aZ=N+1
if uint32(aZ)<=uint32((aY-P)&L){d=O
aW=P
N=aZ
goto E
}
e=h
a:if e==0{ab=0
goto l
}
bD= *_i32(a,uint32(e)+52)
p= *_i32(a,uint32(bD)+40)
i=0
if p==i{j=i
goto b
}
if l1==0{j=i
goto b
}
a0= *_i32(a,uint32(p)+4)
if a0==0{j=i
goto b
}
a1= *_i32(a,uint32(p)+16)
a2=base.I32_rotl(a1,int32(15))
a3=a1^15104
a4=int32(*_u8(a,uint32(l1)))
if a4!=0{goto H
}
S=a3
ba=a2
I:bb= *_i32(a,uint32(p))
bc=S*81
bd=7
T=5
U=base.I32_rotl(bc+base.I32_rotl(ba+S*9,bd)*T,bd)*T
V=U^bc+base.I32_rotl(U,int32(14))
W=V^U+base.I32_rotl(V,int32(26))
be=W^V+base.I32_rotl(W,T)
bf=be^W+base.I32_rotl(be,int32(24))
X=a0-1
bg=bf&X
bh=bb+bg*20
bi= *_i32(a,uint32(bh))
if bi==0{j=i
goto b
}
f=bh
bj=bi
Y=0
J:if bj!=bf|-2147483648{goto g
}
bk= *_i32(a,uint32(f)+4)
bE= *_i32(a,uint32(p)+12)
if bE==0{goto h
}
if l1!=bk{goto h
}
bF= *_i32(a,uint32(f)+8)
if bF!=0{goto h
}
bG= *_i32(a,uint32(f)+12)
if bG==0{goto m
}
h:bH=Fn37990(m,bk,l1)
a=m.M
if bH!=0{goto g
}
bI= *_i32(a,uint32(f)+8)
if bI!=0{goto g
}
bJ= *_i32(a,uint32(f)+12)
if bJ==0{goto m
}
g:bl=Y+(bg+1)
if bl&X!=0{goto K
}
Z=bb
L:aa= *_i32(a,uint32(Z))
if aa==0{j=i
goto b
}
bm=Y+1
if uint32(bm)<=uint32((bl-aa)&X){f=Z
bj=aa
Y=bm
goto J
}
j=i
b:ab=j
l:return ab
o:return 0
p:return 0
q:l=1
goto d
r:l=0
goto d
s:l=0
goto d
u:l=0
goto d
v:n= *_i32(a,uint32(l0)+40)
g=0
if n==g{c=g
goto c
}
if l1==0{c=g
goto c
}
ae= *_i32(a,uint32(n)+4)
if ae==0{c=g
goto c
}
af= *_i32(a,uint32(n)+16)
ag=base.I32_rotl(af,int32(15))
ah=af^15104
ai=int32(*_u8(a,uint32(l1)))
if ai!=0{goto M
}
v=ah
ao=ag
N:ap= *_i32(a,uint32(n))
aq=v*81
ar=7
w=5
x=base.I32_rotl(aq+base.I32_rotl(ao+v*9,ar)*w,ar)*w
y=x^aq+base.I32_rotl(x,int32(14))
z=y^x+base.I32_rotl(y,int32(26))
as=z^y+base.I32_rotl(z,w)
at=as^z+base.I32_rotl(as,int32(24))
A=ae-1
au=at&A
av=ap+au*20
aw= *_i32(a,uint32(av))
if aw==0{c=g
goto c
}
b=av
ax=aw
B=0
O:if ax!=at|-2147483648{goto i
}
ay= *_i32(a,uint32(b)+4)
bo= *_i32(a,uint32(n)+12)
if bo==0{goto j
}
if l1!=ay{goto j
}
bp= *_i32(a,uint32(b)+8)
if bp!=0{goto j
}
bq= *_i32(a,uint32(b)+12)
if bq==0{goto n
}
j:br=Fn37990(m,ay,l1)
a=m.M
if br!=0{goto i
}
bs= *_i32(a,uint32(b)+8)
if bs!=0{goto i
}
bt= *_i32(a,uint32(b)+12)
if bt==0{goto n
}
i:az=B+(au+1)
if az&A!=0{goto P
}
C=ap
Q:D= *_i32(a,uint32(C))
if D==0{c=g
goto c
}
aA=B+1
if uint32(aA)<=uint32((az-D)&A){b=C
ax=D
B=aA
goto O
}
c=g
c:if c!=0{ab=c
goto l
}
goto w
M:aj=ai
t=l1+1
ak=ah
al=ag
R:u=(ak+aj&255)*9
am=base.I32_rotl(u+al,int32(7))*5
an=int32(*_u8(a,uint32(t)))
if an!=0{aj=an
t=t+1
ak=u
al=am
goto R
}
v=u
ao=am
goto N
S:bu= *_i32(a,uint32(b)+16)
c=bu
goto c
n:goto S
P:C=b+20
goto Q
x:aC= -1
goto y
z:return 0
A:k=l2
goto B
C:aI=aH
E=k+1
aJ=aG
aK=aF
T:F=(aJ+aI&255)*9
aL=base.I32_rotl(F+aK,int32(7))*5
aM=int32(*_u8(a,uint32(E)))
if aM!=0{aI=aM
E=E+1
aJ=F
aK=aL
goto T
}
G=F
aN=aL
goto D
U:bC= *_i32(a,uint32(d)+16)
e=bC
goto a
k:goto U
F:O=d+20
goto G
H:a5=a4
Q=l1+1
a6=a3
a7=a2
V:R=(a6+a5&255)*9
a8=base.I32_rotl(R+a7,int32(7))*5
a9=int32(*_u8(a,uint32(Q)))
if a9!=0{a5=a9
Q=Q+1
a6=R
a7=a8
goto V
}
S=R
ba=a8
goto I
W:bK= *_i32(a,uint32(f)+16)
j=bK
goto b
m:goto W
K:Z=f+20
goto L
}
func Fn16034(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,s,ac,bn,ad,l,n,g,ae,af,ag,ah,ai,aj,t int32
var ak,al,u,am,an,v,ao,ap,aq,ar,w,x,y,z,as,at int32
var A,au,av,aw,b,ax,B,ay,bo,bp,bq,br,bs,bt,az,C int32
var D,aA,bu,c,aB,bv,aC,o,k,h,aD,aE,aF,aG,aH,aI int32
var E,aJ,aK,F,aL,aM,G,aN,aO,aP,aQ,H,I,J,K,aR int32
var aS,L,aT,aU,aV,d,aW,N,aX,bw,bx,by,bz,bA,bB,aY int32
var O,P,aZ,bC,e,bD,p,i,a0,a1,a2,a3,a4,a5,Q,a6 int32
var a7,R,a8,a9,S,ba,bb,bc,bd,T,U,V,W,be,bf,X int32
var bg,bh,bi,f,bj,Y,bk,bE,bF,bG,bH,bI,bJ,bl,Z,aa int32
var bm,bK,j,ab int32
if l0==0{goto o
}
if l1==0{goto p
}
q= *_i32(a,uint32(l0)+4)
if l2==q{goto q
}
if l2==0{goto r
}
if q==0{goto s
}
r=l2
s=q
t:ac=int32(*_u8(a,uint32(r)))
bn=int32(*_u8(a,uint32(s)))
if ac!=bn{goto u
}
ad=1
if ac!=0{r=r+ad
s=s+ad
goto t
}
l=1
d:if l!=0{goto v
}
w:aB= *_i32(a,uint32(l0)+48)
if aB==0{goto x
}
bv= *_i32(a,uint32(aB)+8)
aC=bv
y:if aC<2{goto z
}
o= *_i32(a,uint32(l0)+48)
if l2!=0{goto A
}
k=9582942
B:h=0
if o==h{e=h
goto a
}
if k==0{e=h
goto a
}
aD= *_i32(a,uint32(o)+4)
if aD==0{e=h
goto a
}
aE= *_i32(a,uint32(o)+16)
aF=base.I32_rotl(aE,int32(15))
aG=aE^15104
aH=int32(*_u8(a,uint32(k)))
if aH!=0{goto C
}
G=aG
aN=aF
D:aO= *_i32(a,uint32(o))
aP=G*81
aQ=7
H=5
I=base.I32_rotl(aP+base.I32_rotl(aN+G*9,aQ)*H,aQ)*H
J=I^aP+base.I32_rotl(I,int32(14))
K=J^I+base.I32_rotl(J,int32(26))
aR=K^J+base.I32_rotl(K,H)
aS=aR^K+base.I32_rotl(aR,int32(24))
L=aD-1
aT=aS&L
aU=aO+aT*20
aV= *_i32(a,uint32(aU))
if aV==0{e=h
goto a
}
d=aU
aW=aV
N=0
E:if aW!=aS|-2147483648{goto e
}
aX= *_i32(a,uint32(d)+4)
bw= *_i32(a,uint32(o)+12)
if bw==0{goto f
}
if k!=aX{goto f
}
bx= *_i32(a,uint32(d)+8)
if bx!=0{goto f
}
by= *_i32(a,uint32(d)+12)
if by==0{goto k
}
f:bz=Fn37990(m,aX,k)
a=m.M
if bz!=0{goto e
}
bA= *_i32(a,uint32(d)+8)
if bA!=0{goto e
}
bB= *_i32(a,uint32(d)+12)
if bB==0{goto k
}
e:aY=N+(aT+1)
if aY&L!=0{goto F
}
O=aO
G:P= *_i32(a,uint32(O))
if P==0{e=h
goto a
}
aZ=N+1
if uint32(aZ)<=uint32((aY-P)&L){d=O
aW=P
N=aZ
goto E
}
e=h
a:if e==0{ab=0
goto l
}
bD= *_i32(a,uint32(e)+52)
p= *_i32(a,uint32(bD)+44)
i=0
if p==i{j=i
goto b
}
if l1==0{j=i
goto b
}
a0= *_i32(a,uint32(p)+4)
if a0==0{j=i
goto b
}
a1= *_i32(a,uint32(p)+16)
a2=base.I32_rotl(a1,int32(15))
a3=a1^15104
a4=int32(*_u8(a,uint32(l1)))
if a4!=0{goto H
}
S=a3
ba=a2
I:bb= *_i32(a,uint32(p))
bc=S*81
bd=7
T=5
U=base.I32_rotl(bc+base.I32_rotl(ba+S*9,bd)*T,bd)*T
V=U^bc+base.I32_rotl(U,int32(14))
W=V^U+base.I32_rotl(V,int32(26))
be=W^V+base.I32_rotl(W,T)
bf=be^W+base.I32_rotl(be,int32(24))
X=a0-1
bg=bf&X
bh=bb+bg*20
bi= *_i32(a,uint32(bh))
if bi==0{j=i
goto b
}
f=bh
bj=bi
Y=0
J:if bj!=bf|-2147483648{goto g
}
bk= *_i32(a,uint32(f)+4)
bE= *_i32(a,uint32(p)+12)
if bE==0{goto h
}
if l1!=bk{goto h
}
bF= *_i32(a,uint32(f)+8)
if bF!=0{goto h
}
bG= *_i32(a,uint32(f)+12)
if bG==0{goto m
}
h:bH=Fn37990(m,bk,l1)
a=m.M
if bH!=0{goto g
}
bI= *_i32(a,uint32(f)+8)
if bI!=0{goto g
}
bJ= *_i32(a,uint32(f)+12)
if bJ==0{goto m
}
g:bl=Y+(bg+1)
if bl&X!=0{goto K
}
Z=bb
L:aa= *_i32(a,uint32(Z))
if aa==0{j=i
goto b
}
bm=Y+1
if uint32(bm)<=uint32((bl-aa)&X){f=Z
bj=aa
Y=bm
goto J
}
j=i
b:ab=j
l:return ab
o:return 0
p:return 0
q:l=1
goto d
r:l=0
goto d
s:l=0
goto d
u:l=0
goto d
v:n= *_i32(a,uint32(l0)+44)
g=0
if n==g{c=g
goto c
}
if l1==0{c=g
goto c
}
ae= *_i32(a,uint32(n)+4)
if ae==0{c=g
goto c
}
af= *_i32(a,uint32(n)+16)
ag=base.I32_rotl(af,int32(15))
ah=af^15104
ai=int32(*_u8(a,uint32(l1)))
if ai!=0{goto M
}
v=ah
ao=ag
N:ap= *_i32(a,uint32(n))
aq=v*81
ar=7
w=5
x=base.I32_rotl(aq+base.I32_rotl(ao+v*9,ar)*w,ar)*w
y=x^aq+base.I32_rotl(x,int32(14))
z=y^x+base.I32_rotl(y,int32(26))
as=z^y+base.I32_rotl(z,w)
at=as^z+base.I32_rotl(as,int32(24))
A=ae-1
au=at&A
av=ap+au*20
aw= *_i32(a,uint32(av))
if aw==0{c=g
goto c
}
b=av
ax=aw
B=0
O:if ax!=at|-2147483648{goto i
}
ay= *_i32(a,uint32(b)+4)
bo= *_i32(a,uint32(n)+12)
if bo==0{goto j
}
if l1!=ay{goto j
}
bp= *_i32(a,uint32(b)+8)
if bp!=0{goto j
}
bq= *_i32(a,uint32(b)+12)
if bq==0{goto n
}
j:br=Fn37990(m,ay,l1)
a=m.M
if br!=0{goto i
}
bs= *_i32(a,uint32(b)+8)
if bs!=0{goto i
}
bt= *_i32(a,uint32(b)+12)
if bt==0{goto n
}
i:az=B+(au+1)
if az&A!=0{goto P
}
C=ap
Q:D= *_i32(a,uint32(C))
if D==0{c=g
goto c
}
aA=B+1
if uint32(aA)<=uint32((az-D)&A){b=C
ax=D
B=aA
goto O
}
c=g
c:if c!=0{ab=c
goto l
}
goto w
M:aj=ai
t=l1+1
ak=ah
al=ag
R:u=(ak+aj&255)*9
am=base.I32_rotl(u+al,int32(7))*5
an=int32(*_u8(a,uint32(t)))
if an!=0{aj=an
t=t+1
ak=u
al=am
goto R
}
v=u
ao=am
goto N
S:bu= *_i32(a,uint32(b)+16)
c=bu
goto c
n:goto S
P:C=b+20
goto Q
x:aC= -1
goto y
z:return 0
A:k=l2
goto B
C:aI=aH
E=k+1
aJ=aG
aK=aF
T:F=(aJ+aI&255)*9
aL=base.I32_rotl(F+aK,int32(7))*5
aM=int32(*_u8(a,uint32(E)))
if aM!=0{aI=aM
E=E+1
aJ=F
aK=aL
goto T
}
G=F
aN=aL
goto D
U:bC= *_i32(a,uint32(d)+16)
e=bC
goto a
k:goto U
F:O=d+20
goto G
H:a5=a4
Q=l1+1
a6=a3
a7=a2
V:R=(a6+a5&255)*9
a8=base.I32_rotl(R+a7,int32(7))*5
a9=int32(*_u8(a,uint32(Q)))
if a9!=0{a5=a9
Q=Q+1
a6=R
a7=a8
goto V
}
S=R
ba=a8
goto I
W:bK= *_i32(a,uint32(f)+16)
j=bK
goto b
m:goto W
K:Z=f+20
goto L
}
func Fn16163(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,d,h,i,j,e int32
var c int64
f= *(*int32)(unsafe.Add(a,_consts[98]))
b=m.T0[f].(func(*base.Module,int32)int32)(m,48)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto b
}
e=0
c:return e
a:return 0
b:c=0
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b))=1
d=Fn16156(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d!=0{goto d
}
i= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=0
goto c
d:return b
}
func Fn16280(m*base.Module,l0 int32){a:=m.M
var j,f,b,k,e,c,l,g,h,n,o,p,q,r,s,t int32
var i,d,u int32
_=p
j= *_i32(a,uint32(l0)+940)
f= *_i32(a,uint32(j)+276)
b= *_i32(a,uint32(f))
if b!=0{goto c
}
d:if b!=0{goto e
}
f:return
c:k= *_i32(a,uint32(b)+12)
*_i32(a,uint32(f))=k
goto d
e:e=b
g:c= *_i32(a,uint32(e)+8)
l= *_i32(a,uint32(c)+20)
if l==0{goto a
}
g= *_i32(a,uint32(c)+24)
if g==0{goto a
}
h= *_i32(a,uint32(c)+28)
n= *_i32(a,uint32(l0)+2732)
if h==n{goto a
}
o= *_i32(a,uint32(g)+4)
p=m.T0[o].(func(*base.Module,int32)int32)(m,h)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
a:Fn16928(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
Fn16305(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l0)+940)
i= *_i32(a,uint32(t)+276)
d= *_i32(a,uint32(i))
if d!=0{goto h
}
i:if d!=0{e=d
goto g
}
goto f
b:return
h:u= *_i32(a,uint32(d)+12)
*_i32(a,uint32(i))=u
goto i
}
func Fn16326(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,c int32
b=0
if l0==b{c=b
goto a
}
d= *_i32(a,uint32(l0))
if d!=0{c=b
goto a
}
switch l1-6{case 0:goto c
case 1,2,3,4,5,6,7,8:c=b
goto a
case 9:goto d
default:}
if l1==56{goto e
}
if l1!=79{c=b
goto a
}
*_i32(a,uint32(l0)+2704)=l2
b:c=1
a:return c
d: *_i32(a,uint32(l0)+944)=l2
goto b
e: *_i32(a,uint32(l0)+2084)=l2
goto b
c:e= *_i32(a,uint32(l0)+1784)
*_i32(a,uint32(e)+8)=l2
goto b
}
func Fn16335(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,h,i,g,j,k,l,d,n,o,e,p,f,q,r,c int32
b=0
if l0==b{c=b
goto a
}
h= *_i32(a,uint32(l0))
if h!=0{c=b
goto a
}
i= *_i32(a,uint32(l0)+320)
if i==0{c=b
goto a
}
g=l0+2708
j=Fn16669(m,g)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j!=0{c=b
goto a
}
l= *_i32(a,uint32(g)+52)
if l!=0{c=b
goto a
}
if l1==0{goto e
}
c:Fn16897(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(l0)+320)=0
f=1
q= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(l0)+328)=q+f
r= *_i32(a,uint32(l0)+324)
*_i32(a,uint32(l0)+324)=r+f
c=f
a:return c
b:return 0
e:d=0
if l0==d{e=d
goto d
}
n= *_i32(a,uint32(l0))
if n!=0{e=d
goto d
}
o= *_i32(a,uint32(l0)+128)
e=o
d:if e!=0{c=b
goto a
}
goto c
goto c
}
func Fn16509(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,g,h,i,j,k,d,l,n,o,p,q,c int32
b=0
if l0==b{c=b
goto b
}
e= *_i32(a,uint32(l0))
if e!=0{c=b
goto b
}
f=Fn18558(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn16383(m,l0,262151,f,0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto c
}
n= *_i32(a,uint32(l0)+1784)
o= *_i32(a,uint32(n)+4)
Fn18570(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+1784)
*_i32(a,uint32(q)+4)=l1
c=1
b:return c
a:return 0
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9133944,7788,8412400)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=0
Fn17930(m,20,394,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
}
func Fn16624(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,f,g,h,i,b,e,j,k,l,n,c int32
d= *_i32(a,uint32(l0))
if d!=0{goto b
}
h= *_i32(a,uint32(l0)+4)
if h==0{goto c
}
i=m.G0
b=i-16
m.G0=b
e=1
j= *_i32(a,uint32(l0)+4)
k=Fn18691(m,j,l1,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
if k<=0{goto e
}
if l2==0{c=e
goto a
}
n= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l2))=n
c=e
a:m.G0=b+16
return c
b:f=Fn18464(m,d,l1,l2,64)
a=m.M
g=m.ExcPending
if g==0{return f
}
d:return 0
c:return 0
e:c=0
goto a
}
func Fn16676(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,d,h,i,j,k,l,n,o,p,q,r,s int32
var t,b,u int32
_,_=l,s
c=0
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
d= *_i32(a,uint32(l0)+2720)
if d==0{b=c
goto a
}
h= *_i32(a,uint32(l0)+2724)
if h==0{b=c
goto a
}
i= *_i32(a,uint32(l0)+2728)
j= *_i32(a,uint32(l0)+36)
k= *_i32(a,uint32(d)+48)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,i,j)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(l0)+2732)
p= *_i32(a,uint32(l0)+36)
q= *_i32(a,uint32(l0)+2724)
r= *_i32(a,uint32(q)+48)
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,o,p)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=1
a:u=m.G0
m.G0=u+32
return b
c:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn16770(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,g,h,i,j,f,k,l,d,n,b int32
e= *_i32(a,uint32(l0)+224)
if e&4608==4096{goto c
}
c=1
g= *_i32(a,uint32(l0)+60)
if g!=0{b=c
goto a
}
h= *_i32(a,uint32(l0)+952)
if h==0{b=c
goto a
}
i= *_i32(a,uint32(l0)+1896)
j= *_i32(a,uint32(i)+784)
if(j^int32(uint32(e)>>9))&1==0{b=c
goto a
}
f=1539
d:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
Fn17929(m,9123030,f,8567199)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
d=0
Fn16899(m,l0,40,104,d,d)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
b=d
a:return b
c:f=1530
goto d
b:return 0
}
func Fn16872(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,f,g,h,i,j,k,l,b,n,c int32
d= *_i32(a,uint32(l0)+2132)
if d!=0{goto c
}
d: *_i32(a,uint32(l0)+2132)=0
return 2
e:g=Fn18870(m,l1,35,2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto f
}
b:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9123752,1748,8512858)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=b
g:return c
c:e=Fn16618(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto e
}
goto d
a:return 0
f:i=Fn18870(m,l1,0,2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{c=1
goto g
}
goto b
goto b
}
func Fn16884(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,b,o int32
var p int64
c= *_i32(a,uint32(l0)+952)
if c==0{goto c
}
d=Fn18870(m,l1,41,2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{goto b
}
f=Fn18859(m,l1,2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto b
}
p=int64(*_i32(a,uint32(l0)+2256))
h=Fn18870(m,l1,p,2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
j=Fn18860(m,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
return 1
c:return 2
b:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9123752,2282,8805648)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
o=m.ExcPending
if o==0{return 0
}
a:return 0
}
func Fn17006(m*base.Module,l0 int32)int32{c:=m.M
var e,h,b,d,i,j,k,l,f,a int32
var g int64
e=0
h=m.G0
b=h-16
m.G0=b
if l0==e{goto b
}
d= -1
i= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if i&-257!=10{a=d
goto a
}
j= *(*int32)(unsafe.Add(c,uint32(l0)))
if 4<j{a=d
goto a
}
k=Fn16998(m,b+8,l0,10)
c=m.M
l=m.ExcPending
if l!=0{goto c
}
if k==0{a=d
goto a
}
g= *(*int64)(unsafe.Add(c,uint32(b)+8))
if uint64(g-2147483648)<18446744069414584320{goto d
}
f=base.I32_wrap_i64(g)
e:a=f
a:m.G0=b+16
return a
b:a=e
goto a
c:return 0
d:f= -1
goto e
}
func Fn17038(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,r,j,k,d,s,l,t,u,v,n,o,w,x,e int32
var f,g,y,p,z,A,q,B,C,h,b int32
c= -1
if l0==0{b=c
goto a
}
if l1==0{b=c
goto a
}
i= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l1))
if i!=r{b=c
goto a
}
switch i-1{case 0:goto d
default:case 4:b=0
goto a
case 5:goto e
}
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(e))
y= *_i32(a,uint32(f))
p=g-y
if p!=0{h=p
goto b
}
if g!=0{goto f
}
c:B= *_i32(a,uint32(e)+4)
C= *_i32(a,uint32(f)+4)
h=B-C
b:b=h
a:return b
d:w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(l1)+4)
return w-x
e:j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(j)+12)
s= *_i32(a,uint32(k)+12)
l=d-s
if l!=0{goto g
}
if d==0{goto h
}
t= *_i32(a,uint32(j)+16)
u= *_i32(a,uint32(k)+16)
v=Fn37983(m,t,u,d)
a=m.M
n=v
i:o=n
j:return o
g:n=l
goto i
h:o=0
goto j
f:z= *_i32(a,uint32(e)+8)
A= *_i32(a,uint32(f)+8)
q=Fn37983(m,z,A,g)
a=m.M
if q!=0{h=q
goto b
}
goto c
goto c
}
func Fn17266(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,f,g,h,i,j int32
if l0==0{goto c
}
b= *_i32(a,uint32(l0)+40)
d= *_i32(a,uint32(l0)+24)
if d==0{goto a
}
e= *_i32(a,uint32(l0)+20)
if e==0{goto a
}
if b==0{goto a
}
c= *_i32(a,uint32(b))
f=int32(*_u8(a,uint32(l0)+29))
if f&2!=0{goto d
}
e:Fn17401(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:h= *_i32(a,uint32(b)+4)
Fn18829(m,h,9126314,153)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
Fn18829(m,b,9126314,154)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
return 1
c:return 0
d: *_i32(a,uint32(c)+4)=0
goto e
b:return 0
}
func Fn17301(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var e,b,f,g,h,d,i,j,k,a int32
e=0
b=base.I32_div_s(l1,int32(32))
if l1< -31{a=e
}else{f= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if f<=b{a=e
}else{g= *(*int32)(unsafe.Add(c,uint32(l0)))
h= *(*int32)(unsafe.Add(c,uint32(g+b<<2)))
d=l1-b<<5
if d==0{a=h
}else{i=int32(uint32(h)>>(uint(d)%32))
j=b+1
if f<=j{a=i
}else{k= *(*int32)(unsafe.Add(c,uint32(g+j<<2)))
a=int32(int64(k<<(uint(32-d)%32))|int64(i))
}
}
}
}
return a
}
func Fn17334(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d int32
if 15359<l0{a=256
goto a
}
if 7679<l0{a=192
goto a
}
if 3071<l0{a=128
goto a
}
if 2047<l0{a=112
goto a
}
if l0<1024{goto b
}
a=80
a:if l1!= -1{goto c
}
d=a
d:return d
b:return 0
c:if l1<160{goto e
}
b=int32(uint32(l1)>>1)
if uint32(b)<uint32(a){goto f
}
c=a
g:d=c
goto d
e:return 0
f:c=b
goto g
}
func Fn17367(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,x,y,z,A,c,B,C,D,E,F,G,H,d,o,I int32
var p,g,J,e,q,f,h,i,r,s,K,L,j,k,l,t int32
var N,O,n,P,Q,u,v,w int32
b=0
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(l1)+4)
z= *_i32(a,uint32(l3)+24)
if x+y<=z<<1{goto f
}
w=b
g:return w
f:Fn17286(m,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=Fn17288(m,l4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if c==0{d=b
goto b
}
if l1==l2{goto h
}
E=Fn17382(m,c,l1,l2,l4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{d=b
goto b
}
i:G=Fn17368(m,l0,c,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=G
b:if l4!=0{goto j
}
c:w=d
goto g
a:return 0
h:C=Fn17392(m,c,l1,l4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto i
}
d=b
goto b
j:o= *_i32(a,uint32(l4)+36)
if o!=0{goto k
}
I= *_i32(a,uint32(l4)+24)
p=I-1
*_i32(a,uint32(l4)+24)=p
g= *_i32(a,uint32(l4)+32)
J= *_i32(a,uint32(l4)+20)
e= *_i32(a,uint32(J+p<<2))
if uint32(g)<=uint32(e){goto d
}
q= *_i32(a,uint32(l4)+12)
f=g-e
*_i32(a,uint32(l4)+12)=q-f
h=1
i=(q-h)&15
if f&h==0{j=f
k=i
goto e
}
r=1
s=f-r
if i!=0{j=s
k=i-r
goto e
}
K= *_i32(a,uint32(l4)+4)
L= *_i32(a,uint32(K)+320)
*_i32(a,uint32(l4)+4)=L
j=s
k=15
e:if g==e+h{goto d
}
l=k
t=j
l:if l==0{goto m
}
n=l-1
n:if n!=0{goto o
}
P= *_i32(a,uint32(l4)+4)
Q= *_i32(a,uint32(P)+320)
*_i32(a,uint32(l4)+4)=Q
u=15
p:v=t-2
if v!=0{l=u
t=v
goto l
}
d: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=e
goto c
k: *_i32(a,uint32(l4)+36)=o-1
goto c
m:N= *_i32(a,uint32(l4)+4)
O= *_i32(a,uint32(N)+320)
*_i32(a,uint32(l4)+4)=O
n=15
goto n
o:u=n-1
goto p
}
func Fn17399(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,A,f,b,c,B,g,C,D,E,F,G,h,q,r,s int32
var i,H,t,u,I,j,J,k,l,v,K,L,N,w,ae,af int32
var ag,O,ah int32
var P,n,Q,ai,R,aj,o,S,ak,T,al,U,x,V,e,W int64
var am,X,y,Y,an,Z,ao,p,aa,ap,ab,aq,ac,ad,z int64
d= *_i32(a,uint32(l0)+4)
if d==0{goto a
}
if l1==0{goto c
}
f= *_i32(a,uint32(l0))
P=0
if d<=0{goto d
}
if 4<=uint32(d){goto e
}
q=f
r=f
s=d
V=P
f:e=base.I64_extend_i32_u(l1)
i=0
W=V
H=s
g:am=int64(*_u32(a,uint32(r+i)))
X=am*e+W
*_u32(a,uint32(q+i))=uint32(X)
t=i+4
y=int64(uint64(X)>>32)
u=H-1
if u!=0{i=t
W=y
H=u
goto g
}
if uint32(s)<4{z=y
goto b
}
I=0
j=I
J=I
Y=y
h:k=j+(q+t)
l=j+(r+t)
an=int64(*_u32(a,uint32(l)))
Z=an*e+Y
*_u32(a,uint32(k))=uint32(Z)
v=4
ao=int64(*_u32(a,uint32(l+v)))
p=32
aa=ao*e+int64(uint64(Z)>>(uint(p)%64))
*_u32(a,uint32(k+v))=uint32(aa)
K=8
ap=int64(*_u32(a,uint32(l+K)))
ab=ap*e+int64(uint64(aa)>>(uint(p)%64))
*_u32(a,uint32(k+K))=uint32(ab)
L=12
aq=int64(*_u32(a,uint32(l+L)))
ac=aq*e+int64(uint64(ab)>>(uint(p)%64))
*_u32(a,uint32(k+L))=uint32(ac)
ad=int64(uint64(ac)>>(uint(p)%64))
N=J+v
if u!=N{j=j+16
J=N
Y=ad
goto h
}
z=ad
b:w=base.I32_wrap_i64(z)
i:if w==0{goto a
}
ae= *_i32(a,uint32(l0)+4)
af=Fn17313(m,l0,ae+1)
a=m.M
ag=m.ExcPending
if ag!=0{goto j
}
if af==0{goto k
}
O= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=O+1
ah= *_i32(a,uint32(l0))
*_i32(a,uint32(ah+O<<2))=w
a:return 1
c:A=0
*_i32(a,uint32(l0)+4)=A
*_i32(a,uint32(l0)+12)=A
return 1
d:w=0
goto i
e:n=base.I64_extend_i32_u(l1)
b=f
c=f
B=d
Q=P
l:ai=int64(*_u32(a,uint32(c)))
R=ai*n+Q
*_u32(a,uint32(b))=uint32(R)
g=4
aj=int64(*_u32(a,uint32(c+g)))
o=32
S=aj*n+int64(uint64(R)>>(uint(o)%64))
*_u32(a,uint32(b+g))=uint32(S)
C=8
ak=int64(*_u32(a,uint32(c+C)))
T=ak*n+int64(uint64(S)>>(uint(o)%64))
*_u32(a,uint32(b+C))=uint32(T)
D=12
al=int64(*_u32(a,uint32(c+D)))
U=al*n+int64(uint64(T)>>(uint(o)%64))
*_u32(a,uint32(b+D))=uint32(U)
x=int64(uint64(U)>>(uint(o)%64))
E=16
F=b+E
G=c+E
h=B-g
if uint32(g)<=uint32(h){b=F
c=G
B=h
Q=x
goto l
}
if h==0{z=x
goto b
}
q=F
r=G
s=h
V=x
goto f
j:return 0
k:return 0
}
func Fn17457(m*base.Module,l0 int32)int32{a:=m.M
var b,f,c,g,h,d,e int32
b=Fn18827(m,64,9135497,101)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto b
}
e=0
c:return e
a:return 0
b:c=Fn18826(m,20,9135497,121)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c!=0{*_i64(a,uint32(b)+24)=17179869184
*_i32(a,uint32(b)+8)=20
*_i32(a,uint32(b))=0
*_i32(a,uint32(l0)+40)=b
d=1
*_i32(a,uint32(l0)+20)=d
e=d
goto c
}
Fn18829(m,b,9135497,106)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
}
func Fn17479(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,e,a,f,g,h,i,j,k,c int32
d=0
e=m.G0
a=e-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+16))=9212818
f=Fn17237(m,l0,9822792,a+16)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f<0{c=d
goto b
}
h=Fn17465(m,l0,l1,l2,l3,24145020)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{c=d
goto b
}
*(*int32)(unsafe.Add(b,uint32(a)))=9212818
j=Fn17237(m,l0,9822812,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=int32(uint32(j^-1)>>31)
b:m.G0=a+32
return c
a:return 0
}
func Fn17492(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,d,e,f,k,c,l,n,g,o,h int32
var i,p,q,b,r int64
_=l
j=m.G0
d=j-16
m.G0=d
if l0==0{e=8
f=d+e
k=m.G0
c=k-16
m.G0=c
*_i64(a,uint32(c)+8)=0
i=1000000000
l=Fn37745(m,0,i,c+e)
a=m.M
p= *_i64(a,uint32(c)+8)
q=base.I64_div_u_s(p,i)
if f!=0{*_i64(a,uint32(f))=q
}else{}
m.G0=c+16
b=0
*_i64(a,uint32(l1)+40)=b
*_i64(a,uint32(l1)+32)=b
*_i64(a,uint32(l1)+24)=b
*_i64(a,uint32(l1)+16)=b
*_i64(a,uint32(l1)+8)=b
*_i64(a,uint32(l1))=b
r= *_i64(a,uint32(d+8))
n=Fn17482(m,r,l1)
a=m.M
if n!=0{g=l1
}else{g=0
}
h=base.B2i32(g!=0)
}else{o=Fn17490(m,l1,l0)
a=m.M
h=o
}
m.G0=d+16
return h
}
func Fn17549(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var b,f,g,h,c,i,d,j,k,l,n,e,o,p,q int32
b=Fn17983(m,l5,0,l7,l8)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
d=0
j=Fn18449(m,b,d,l6,l5)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto c
}
e=d
d:o= *_i32(a,uint32(b)+12)
Fn18622(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17985(m,b)
a=m.M
q=m.ExcPending
if q==0{return e
}
a:return 0
b:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9125970,131,8429910)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
Fn17930(m,13,524294,c,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
c:l=Fn17550(m,l0,l1,l2,l3,l4,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=l
goto d
}
func Fn17607(m*base.Module){a:=m.M
var b,c,d,e,f,g,h int32
Fn17612(m,8722716,11114,11115)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
Fn17612(m,8722676,11120,11121)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17612(m,8722689,11326,0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17612(m,8865102,11128,11129)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17612(m,8556888,11655,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17612(m,8773743,11859,11860)
a=m.M
g=m.ExcPending
if g==0{h=1
*(*uint8)(unsafe.Add(a,_consts[99]))=uint8(h)
return
}
a:return
}
func Fn17748(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,h,i,j,b,f,k,g,l,n,d,o,c int32
e=0
h= *_i32(a,uint32(l0)+8)
i=Fn17763(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=base.I32_div_s(i+7,int32(8))
f= *_i32(a,uint32(l0)+16)
if f==0{c=e
goto b
}
if l1==0{goto c
}
if uint32(l2)<uint32(b){c=e
goto b
}
if b<0{goto d
}
k=Fn17320(m,f,l1,b,0,1)
a=m.M
g=k
e:if g!= -1{c=b
goto b
}
Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9118823,945,8517734)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=0
Fn17930(m,16,100,d,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=d
b:return c
a:return 0
c:return b
d:g= -1
goto e
}
func Fn17785(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j int32
if l0==0{goto c
}
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+4)
if e!=407{goto a
}
f= *_i32(a,uint32(l0)+44)
if f==0{goto a
}
b= *_i32(a,uint32(l0)+48)
if b==0{goto a
}
g= *_i32(a,uint32(l0)+52)
if g==0{goto d
}
a:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
Fn17929(m,9134136,1383,8573579)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
c=0
Fn17930(m,16,786689,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
return 0
c:return 0
d:if l1!=0{goto e
}
f:return 1
b:return 0
e: *_i32(a,uint32(l1))=b
goto f
}
func Fn17886(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,i,f,j,k,b,l,n,o,g,p,h,q int32
c=0
d= *_i32(a,uint32(l2))
if d<=c{goto c
}
if l0!=0{h=d
goto b
}
Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9128999,494,8679105)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
Fn17930(m,60,786690,g,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d:return c
b:q= *_i32(a,uint32(l0)+4)
return base.B2i32(q==h)
c:e= *_i32(a,uint32(l0))
if e==0{goto e
}
i= *_i32(a,uint32(e)+40)
f=i
f:j=Fn18764(m,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=Fn18763(m,j,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l2))=b
if b<=0{goto d
}
h=b
goto b
e:f=0
goto f
a:return 0
}
func Fn17935(m*base.Module)int32{a:=m.M
var f,b,n,g,h,c,i,j,k,e,l,d int32
f=0
b=Fn17915(m)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if b==0{d=f
goto a
}
g= *_i32(a,uint32(b)+580)
h= *_i32(a,uint32(b)+576)
if g==h{d=f
goto a
}
c=h
c:i=b- -64+c<<2
j= *_i32(a,uint32(i))
if j==0{goto d
}
l=1
*_i32(a,uint32(i))=j-l
d=l
a:return d
b:return 0
d:k=0
if c<=k{goto e
}
e=c-1
f:if g!=e{c=e
goto c
}
d=k
goto a
e:e=15
goto f
}
func Fn17967(m*base.Module,l0 int32)int32{a:=m.M
var b,g,d,h,i,c,e,f int32
b=Fn18827(m,8512,9133106,73)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto b
}
f=0
c:return f
a:return 0
b:d=Fn18029(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+20)=d
if d!=0{c=1
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+8)=c
e=b+320
*_i32(a,uint32(b)+28)=e
*_i32(a,uint32(b)+24)=e
*_i32(a,uint32(l0)+40)=b
*_i32(a,uint32(l0)+20)=c
f=c
goto c
}
Fn18829(m,b,9133106,78)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
}
func Fn18298(m*base.Module,l0 int32,l1 int32){a:=m.M
var aB,c,F,R,S,T,U,V,W,X,Y,Z,G,H,d,e int32
var i,aa,aC,ab,aD,j,aE,I,aF,ac,B,J,aG,k,ad,aH int32
var K,aI,aJ,l,aK,aL,ae,aM,n,af,aN,ag,aO,aP,o,aQ int32
var aR,aS,p,aT,aU,ah,aV,q,aW,aX,aY,r,aZ,ai,a0,a1 int32
var C,a2,a3,a4,a5,b,f,aj,ak,al,am,an,ao,ap,aq,ar int32
var L,N,g,h,s,as,a6,at,a7,t,a8,O,a9,au,D,P int32
var ba,u,av,bb,Q,bc,bd,v,be,bf,aw,bg,w,ax,bh,ay int32
var bi,bj,x,bk,bl,bm,y,bn,bo,az,bp,z,bq,br,bs,A int32
var bt,aA,bu,bv,E,bw,bx,by,bz,bA,bB,bC int32
aB=m.G0
c=aB-176
m.G0=c
F=c+96
Fn18304(m,F,l1+80)
a=m.M
Fn18302(m,c+48,l1,F)
a=m.M
Fn18302(m,c,l1+40,F)
a=m.M
R= *_i32(a,uint32(c)+32)
S= *_i32(a,uint32(c)+28)
T= *_i32(a,uint32(c)+24)
U= *_i32(a,uint32(c)+20)
V= *_i32(a,uint32(c)+16)
W= *_i32(a,uint32(c)+12)
X= *_i32(a,uint32(c)+8)
Y= *_i32(a,uint32(c)+4)
Z= *_i32(a,uint32(c))
G= *_i32(a,uint32(c)+36)
H=19
d=25
e=26
i=((R+(S+(T+(U+(V+(W+(X+(Y+(Z+(G*H+16777216)>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32)+G)>>(uint(d)%32)*H+Z
*_u8(a,uint32(l0))=uint8(i)
aa=16
aC=int32(uint32(i)>>(uint(aa)%32))
*_u8(a,uint32(l0)+2)=uint8(aC)
ab=8
aD=int32(uint32(i)>>(uint(ab)%32))
*_u8(a,uint32(l0)+1)=uint8(aD)
j=Y+i>>(uint(e)%32)
aE=int32(uint32(j)>>14)
*_u8(a,uint32(l0)+5)=uint8(aE)
I=6
aF=int32(uint32(j)>>(uint(I)%32))
*_u8(a,uint32(l0)+4)=uint8(aF)
ac=24
B=3
J=2
aG=int32(uint32(i)>>(uint(ac)%32))&B|j<<(uint(J)%32)
*_u8(a,uint32(l0)+3)=uint8(aG)
k=X+j>>(uint(d)%32)
ad=13
aH=int32(uint32(k)>>(uint(ad)%32))
*_u8(a,uint32(l0)+8)=uint8(aH)
K=5
aI=int32(uint32(k)>>(uint(K)%32))
*_u8(a,uint32(l0)+7)=uint8(aI)
aJ=k<<(uint(B)%32)|int32(uint32(j&29360128)>>22)
*_u8(a,uint32(l0)+6)=uint8(aJ)
l=W+k>>(uint(e)%32)
aK=int32(uint32(l)>>11)
*_u8(a,uint32(l0)+11)=uint8(aK)
aL=int32(uint32(l)>>(uint(B)%32))
*_u8(a,uint32(l0)+10)=uint8(aL)
ae=21
aM=l<<(uint(K)%32)|int32(uint32(k&65011712)>>(uint(ae)%32))
*_u8(a,uint32(l0)+9)=uint8(aM)
n=V+l>>(uint(d)%32)
af=18
aN=int32(uint32(n)>>(uint(af)%32))
*_u8(a,uint32(l0)+15)=uint8(aN)
ag=10
aO=int32(uint32(n)>>(uint(ag)%32))
*_u8(a,uint32(l0)+14)=uint8(aO)
aP=int32(uint32(n)>>(uint(J)%32))
*_u8(a,uint32(l0)+13)=uint8(aP)
o=U+n>>(uint(e)%32)
*_u8(a,uint32(l0)+16)=uint8(o)
aQ=n<<(uint(I)%32)|int32(uint32(l&33030144)>>(uint(H)%32))
*_u8(a,uint32(l0)+12)=uint8(aQ)
aR=int32(uint32(o)>>(uint(aa)%32))
*_u8(a,uint32(l0)+18)=uint8(aR)
aS=int32(uint32(o)>>(uint(ab)%32))
*_u8(a,uint32(l0)+17)=uint8(aS)
p=T+o>>(uint(d)%32)
aT=int32(uint32(p)>>15)
*_u8(a,uint32(l0)+21)=uint8(aT)
aU=int32(uint32(p)>>7)
*_u8(a,uint32(l0)+20)=uint8(aU)
ah=1
aV=int32(uint32(o)>>(uint(ac)%32))&ah|p<<(uint(ah)%32)
*_u8(a,uint32(l0)+19)=uint8(aV)
q=S+p>>(uint(e)%32)
aW=int32(uint32(q)>>(uint(ad)%32))
*_u8(a,uint32(l0)+24)=uint8(aW)
aX=int32(uint32(q)>>(uint(K)%32))
*_u8(a,uint32(l0)+23)=uint8(aX)
aY=q<<(uint(B)%32)|int32(uint32(p&58720256)>>23)
*_u8(a,uint32(l0)+22)=uint8(aY)
r=R+q>>(uint(d)%32)
aZ=int32(uint32(r)>>12)
*_u8(a,uint32(l0)+27)=uint8(aZ)
ai=4
a0=int32(uint32(r)>>(uint(ai)%32))
*_u8(a,uint32(l0)+26)=uint8(a0)
a1=r<<(uint(ai)%32)|int32(uint32(q&31457280)>>(uint(ae)%32))
*_u8(a,uint32(l0)+25)=uint8(a1)
C=G+r>>(uint(e)%32)
a2=int32(uint32(C)>>(uint(ag)%32))
*_u8(a,uint32(l0)+30)=uint8(a2)
a3=int32(uint32(C)>>(uint(J)%32))
*_u8(a,uint32(l0)+29)=uint8(a3)
a4=int32(uint32(C&33292288)>>(uint(af)%32))
*_u8(a,uint32(l0)+31)=uint8(a4)
a5=C<<(uint(I)%32)|int32(uint32(r&66060288)>>20)
*_u8(a,uint32(l0)+28)=uint8(a5)
b=c+144
f=c+48
aj= *_i32(a,uint32(f)+32)
ak= *_i32(a,uint32(f)+28)
al= *_i32(a,uint32(f)+24)
am= *_i32(a,uint32(f)+20)
an= *_i32(a,uint32(f)+16)
ao= *_i32(a,uint32(f)+12)
ap= *_i32(a,uint32(f)+8)
aq= *_i32(a,uint32(f)+4)
ar= *_i32(a,uint32(f))
L= *_i32(a,uint32(f)+36)
N=19
g=25
h=26
s=((aj+(ak+(al+(am+(an+(ao+(ap+(aq+(ar+(L*N+16777216)>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32)+L)>>(uint(g)%32)*N+ar
*_u8(a,uint32(b))=uint8(s)
as=16
a6=int32(uint32(s)>>(uint(as)%32))
*_u8(a,uint32(b)+2)=uint8(a6)
at=8
a7=int32(uint32(s)>>(uint(at)%32))
*_u8(a,uint32(b)+1)=uint8(a7)
t=aq+s>>(uint(h)%32)
a8=int32(uint32(t)>>14)
*_u8(a,uint32(b)+5)=uint8(a8)
O=6
a9=int32(uint32(t)>>(uint(O)%32))
*_u8(a,uint32(b)+4)=uint8(a9)
au=24
D=3
P=2
ba=int32(uint32(s)>>(uint(au)%32))&D|t<<(uint(P)%32)
*_u8(a,uint32(b)+3)=uint8(ba)
u=ap+t>>(uint(g)%32)
av=13
bb=int32(uint32(u)>>(uint(av)%32))
*_u8(a,uint32(b)+8)=uint8(bb)
Q=5
bc=int32(uint32(u)>>(uint(Q)%32))
*_u8(a,uint32(b)+7)=uint8(bc)
bd=u<<(uint(D)%32)|int32(uint32(t&29360128)>>22)
*_u8(a,uint32(b)+6)=uint8(bd)
v=ao+u>>(uint(h)%32)
be=int32(uint32(v)>>11)
*_u8(a,uint32(b)+11)=uint8(be)
bf=int32(uint32(v)>>(uint(D)%32))
*_u8(a,uint32(b)+10)=uint8(bf)
aw=21
bg=v<<(uint(Q)%32)|int32(uint32(u&65011712)>>(uint(aw)%32))
*_u8(a,uint32(b)+9)=uint8(bg)
w=an+v>>(uint(g)%32)
ax=18
bh=int32(uint32(w)>>(uint(ax)%32))
*_u8(a,uint32(b)+15)=uint8(bh)
ay=10
bi=int32(uint32(w)>>(uint(ay)%32))
*_u8(a,uint32(b)+14)=uint8(bi)
bj=int32(uint32(w)>>(uint(P)%32))
*_u8(a,uint32(b)+13)=uint8(bj)
x=am+w>>(uint(h)%32)
*_u8(a,uint32(b)+16)=uint8(x)
bk=w<<(uint(O)%32)|int32(uint32(v&33030144)>>(uint(N)%32))
*_u8(a,uint32(b)+12)=uint8(bk)
bl=int32(uint32(x)>>(uint(as)%32))
*_u8(a,uint32(b)+18)=uint8(bl)
bm=int32(uint32(x)>>(uint(at)%32))
*_u8(a,uint32(b)+17)=uint8(bm)
y=al+x>>(uint(g)%32)
bn=int32(uint32(y)>>15)
*_u8(a,uint32(b)+21)=uint8(bn)
bo=int32(uint32(y)>>7)
*_u8(a,uint32(b)+20)=uint8(bo)
az=1
bp=int32(uint32(x)>>(uint(au)%32))&az|y<<(uint(az)%32)
*_u8(a,uint32(b)+19)=uint8(bp)
z=ak+y>>(uint(h)%32)
bq=int32(uint32(z)>>(uint(av)%32))
*_u8(a,uint32(b)+24)=uint8(bq)
br=int32(uint32(z)>>(uint(Q)%32))
*_u8(a,uint32(b)+23)=uint8(br)
bs=z<<(uint(D)%32)|int32(uint32(y&58720256)>>23)
*_u8(a,uint32(b)+22)=uint8(bs)
A=aj+z>>(uint(g)%32)
bt=int32(uint32(A)>>12)
*_u8(a,uint32(b)+27)=uint8(bt)
aA=4
bu=int32(uint32(A)>>(uint(aA)%32))
*_u8(a,uint32(b)+26)=uint8(bu)
bv=A<<(uint(aA)%32)|int32(uint32(z&31457280)>>(uint(aw)%32))
*_u8(a,uint32(b)+25)=uint8(bv)
E=L+A>>(uint(h)%32)
bw=int32(uint32(E)>>(uint(ay)%32))
*_u8(a,uint32(b)+30)=uint8(bw)
bx=int32(uint32(E)>>(uint(P)%32))
*_u8(a,uint32(b)+29)=uint8(bx)
by=int32(uint32(E&33292288)>>(uint(ax)%32))
*_u8(a,uint32(b)+31)=uint8(by)
bz=E<<(uint(O)%32)|int32(uint32(A&66060288)>>20)
*_u8(a,uint32(b)+28)=uint8(bz)
bA=int32(*_u8(a,uint32(l0)+31))
bB=int32(*_u8(a,uint32(c)+144))
bC=bA^bB<<7
*_u8(a,uint32(l0)+31)=uint8(bC)
m.G0=c+176
return
}
func Fn18351(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,d,e,f,j,k,l,n,o,p,q,r,c,g,s int32
var t,u,v,w,h int32
_=v
i=m.G0
b=i-16
m.G0=b
d=b+12
e=b+4
if d!=0{goto b
}
c:if e!=0{goto d
}
e:n= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(b)+8)
q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(q))
c=0
g=Fn18349(m,n,o,p,r,c,c,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g==0{h=0
goto f
}
t= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(t))
v=Fn18579(m,l0,u,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=1
f:m.G0=b+16
return h
b:f= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(f)+8)
*_i32(a,uint32(d))=j
k= *_i32(a,uint32(f))
*_i32(a,uint32(b+8))=k
goto c
d:l= *_i32(a,uint32(l1))
*_i32(a,uint32(e))=l
goto e
a:return 0
}
func Fn18353(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,l,n,o,p,y,q,b,c,d,r,s,z,t int32
var A,u,B,C,e,f,g,v,D,E,w,x,h int32
i= -2
j= *_i32(a,uint32(l0)+12)
if j==0{h=i
goto b
}
k= *_i32(a,uint32(l1)+12)
if k==0{h=i
goto b
}
l=9
n=k+l
o=j+l
p=32
y= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(y))
switch q-1034{case 0:b=p
goto a
case 1:goto c
default:}
if q==1087{b=p
goto a
}
b=57
a:c=0
if b==c{goto d
}
if b!=1{goto e
}
g=c
v=c
f:D=int32(*_u8(a,uint32(o+g)))
E=int32(*_u8(a,uint32(n+g)))
w=v|(D^E)
g:x=w
h:h=base.B2i32(x==0)
b:return h
c:b=56
goto a
d:x=0
goto h
e:d=c
r=c
i:s=o+d
z=int32(*_u8(a,uint32(s)))
t=n+d
A=int32(*_u8(a,uint32(t)))
u=1
B=int32(*_u8(a,uint32(s+u)))
C=int32(*_u8(a,uint32(t+u)))
e=r|(z^A)|(B^C)
f=d+2
if b&-2!=f{d=f
r=e
goto i
}
if b&1==0{w=e
goto g
}
g=f
v=e
goto f
}
func Fn18393(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,c,i,j,d,k,l,n,b,o int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l0==0{goto d
}
h= *_i32(a,uint32(l0)+36)
if h==0{goto e
}
c= *_i32(a,uint32(l0)+96)
if c==0{goto f
}
l=m.T0[c].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=l
b:o=m.G0
m.G0=o+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:b=0
goto b
e:b= -1
goto b
f:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9123352,65,8636882)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
Fn17930(m,6,197,d,d)
a=m.M
k=m.ExcPending
if k==0{b=0
goto b
}
a:return 0
}
func Fn18394(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,c,i,j,d,k,l,n,b,o int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l0==0{goto d
}
h= *_i32(a,uint32(l0)+36)
if h==0{goto e
}
c= *_i32(a,uint32(l0)+100)
if c==0{goto f
}
l=m.T0[c].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=l
b:o=m.G0
m.G0=o+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:b=0
goto b
e:b= -1
goto b
f:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9123352,70,8636875)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
Fn17930(m,6,198,d,d)
a=m.M
k=m.ExcPending
if k==0{b=0
goto b
}
a:return 0
}
func Fn18473(m*base.Module,l0 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,c,n,o,p,q,r int32
var s,t,u,v,w int32
_=v
d= *_i32(a,uint32(l0))
b=Fn19057(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn19044(m,b,1,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto c
}
h= *_i32(a,uint32(l0))
i=Fn19058(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn19044(m,i,1,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto d
}
c= *_i32(a,uint32(l0)+4)
if c==0{goto b
}
n= *_i32(a,uint32(l0))
if n==c{goto b
}
o=Fn19057(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn19044(m,o,32769,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
s= *_i32(a,uint32(l0)+4)
t=Fn19058(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn19044(m,t,32769,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:return
a:return
c:return
d:return
}
func Fn18602(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,j,b,c,e,k,l,n,g,o,h,f int32
var i,p,q int64
d=0
j=m.G0
b=j-80
m.G0=b
if l1==d{f=d
goto a
}
c=b+32
*_i64(a,uint32(c)+12)= -4294967292
*_i32(a,uint32(c)+8)=l2
*_i32(a,uint32(c)+4)=1
*_i32(a,uint32(c))=l1
e=b+12
*_i32(a,uint32(e)+16)=0
i=0
*_i64(a,uint32(e)+8)=i
*_i64(a,uint32(e))=i
k= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=k
p= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=p
q= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=q
l=Fn18593(m,l0,b+32)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l==0{f=d
goto a
}
g=b+32
if g==0{goto c
}
o= *_i32(a,uint32(g)+16)
h=base.B2i32(o!= -1)
d:f=base.B2i32(h!=0)
a:m.G0=b+80
return f
b:return 0
c:h=0
goto d
}
func Fn18675(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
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
c: *_i32(a,uint32(l0)+24)=l3
return 1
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
func Fn18740(m*base.Module,l0 int32)int32{b:=m.M
var c,j,k,l,n,o,p,e,q,f,a,r,g,h,d,i int32
if l0==0{goto c
}
d=l0
d:if d!=0{goto e
}
i=0
f:return i
c:c=0
j=Fn19032(m,28161076,11602)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
if j==0{a=c
goto a
}
l= *(*int32)(unsafe.Add(b,_consts[101]))
if l==0{a=c
goto a
}
n=Fn19032(m,28161084,11603)
b=m.M
o=m.ExcPending
if o!=0{goto b
}
if n==0{a=c
goto a
}
p= *(*int32)(unsafe.Add(b,_consts[102]))
if p==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,_consts[103]))
if uint32(e)<=255{goto g
}
f=0
h:a=f
a:r=int32(*(*uint8)(unsafe.Add(b,_consts[100])))
if r&1!=0{goto i
}
g=a
j:if a!=0{goto k
}
h=g
l:d=h
goto d
b:return 0
g:q= *(*int32)(unsafe.Add(b,uint32(e<<3)+uint32(_consts[104])))
f=q
goto h
i:g=28160908
goto j
k:h=a
goto l
e:i=d+4
goto f
}
func Fn18862(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,d,g,h,e,i,c int32
b=0
f=m.G0
d=f-16
m.G0=d
if l1==b{c=b
goto a
}
if l2==0{c=b
goto a
}
*_i32(a,uint32(l0))=0
*_i32(a,uint32(l0)+4)=l1
g=int32(*_u8(a,uint32(l0)+24))
h=g&254
*_u8(a,uint32(l0)+24)=uint8(h)
*_i32(a,uint32(l0)+16)=l2
*_i64(a,uint32(l0)+8)=0
e=Fn18827(m,20,9122434,110)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(l0)+20)=e
if e==0{c=b
goto a
}
c=1
a:m.G0=d+16
return c
b:return 0
}
func Fn18871(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,c,d,g,h,i,j,e,b int32
f=m.G0
c=f-16
m.G0=c
d=1
if l1==0{b=d
goto a
}
g=Fn18856(m,l0,l1,c+12)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g==0{goto c
}
i= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=i+l1
j= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=j+l1
e= *_i32(a,uint32(c)+12)
if e==0{b=d
goto a
}
if l1==0{b=d
goto a
}
base.MemoryFill(m,e,int32(0),l1)
b=d
a:m.G0=c+16
return b
b:return 0
c:b=0
goto a
}
func Fn18872(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,c,d,g,h,i,j,e,b int32
f=m.G0
c=f-16
m.G0=c
d=1
if l2==0{b=d
goto a
}
g=Fn18856(m,l0,l2,c+12)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g==0{goto c
}
i= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=i+l2
j= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=j+l2
e= *_i32(a,uint32(c)+12)
if e==0{b=d
goto a
}
if l2==0{b=d
goto a
}
base.MemoryCopy(m,e,l1,l2)
b=d
a:m.G0=c+16
return b
b:return 0
c:b=0
goto a
}
func Fn18949(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,f,g,h,e,i,j,k,l,b,n,o,p,q,r,c int32
var s int32
d=0
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
e=Fn18739(m,l1,18)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if e==0{c=d
goto b
}
j= *_i32(a,uint32(e)+24)
k=m.T0[j].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=Fn18965(m,l1,k,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{c=d
goto b
}
Fn18963(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+104))
if p&1!=0{goto e
}
c:c=1
b:s=m.G0
m.G0=s+32
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:q=Fn18972(m,b,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{c=d
goto b
}
goto c
goto c
}
func Fn19041(m*base.Module,l0 int32)int32{a:=m.M
var w,x,y,e,z,p,b,f,c,A,B,C,d,D,E,F int32
var G,g,h,q,i,j,k,l,r,s,t,n,u,o,v,H int32
var I int32
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
m.G0=y-32
e= *(*int32)(unsafe.Add(a,_consts[105]))
if e==0{goto b
}
if e==0{goto e
}
z= *_i32(a,uint32(e))
p=z
f:b= *_i32(a,uint32(l0))
if p<=b{goto b
}
f= *(*int32)(unsafe.Add(a,_consts[105]))
c=0
if f==c{d=c
goto a
}
if b<0{d=c
goto a
}
A= *_i32(a,uint32(f))
if A<=b{d=c
goto a
}
B= *_i32(a,uint32(f)+4)
C= *_i32(a,uint32(B+b<<2))
d=C
a:D= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(d))
F=m.T0[E].(func(*base.Module,int32)int32)(m,D)
a=m.M
G=m.ExcPending
if G!=0{goto g
}
v=F
h:H= *_i32(a,uint32(l0))
I=m.G0
m.G0=I+32
return v^H
d:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l0)+8)
h=0
if g==h{o=h
goto c
}
q=int32(*_u8(a,uint32(g)))
if q==0{o=h
goto c
}
i=0
j=q
k=g+1
l=256
i:r=j&223
s=(int32(uint32(r)>>2)^j)&15
t=l|base.I32_extend8_s(r)
n=int32(int64(i<<(uint(s)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(i))>>(uint(base.I64_extend_i32_u(32-s))%64)))))^t*t
u=int32(*_u8(a,uint32(k)))
if u!=0{i=n
j=u
k=k+1
l=l+256
goto i
}
o=int32(uint32(n)>>16)^n
c:v=o
goto h
e:p= -1
goto f
g:return 0
}
func Fn19056(m*base.Module){a:=m.M
var d,g,e,b,h,i,j,f,c int32
d=Fn19029(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[106]))=d
e=0
if d==e{c=e
goto b
}
b=Fn18710(m,11740,11741)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto c
}
d: *(*int32)(unsafe.Add(a,_consts[108]))=b
if b!=0{c=1
goto b
}
i= *(*int32)(unsafe.Add(a,_consts[106]))
Fn19031(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f=0
*(*int32)(unsafe.Add(a,_consts[106]))=f
c=f
b: *(*int32)(unsafe.Add(a,_consts[107]))=c
return
a:return
c: *_i32(a,uint32(b)+24)=11745
*_i32(a,uint32(b)+20)=11744
*_i32(a,uint32(b)+12)=11742
*_i32(a,uint32(b)+16)=11743
goto d
}
func Fn19272(m*base.Module){a:=m.M
var c,f,b,g,d,e int32
c=Fn19029(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[109]))=c
if c!=0{goto b
}
Fn19031(m,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[109]))=0
e=0
c: *(*int32)(unsafe.Add(a,_consts[115]))=e
return
a:return
d:d=1
*(*uint8)(unsafe.Add(a,_consts[114]))=uint8(d)
e=d
goto c
b:b= -1
*(*int32)(unsafe.Add(a,_consts[110]))=b
*(*int32)(unsafe.Add(a,_consts[111]))=b
*(*int32)(unsafe.Add(a,_consts[112]))=b
*(*int32)(unsafe.Add(a,_consts[113]))=b
goto d
}
func Fn19425(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,f,g,h,b,i,j,e,k,l,n,o,p,c int32
_,_=i,o
d=0
f=Fn17312(m,l1,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto d
}
h= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=h|4
b=1
e:i=Fn18127(m,l4,0,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=Fn18131(m,l1,l3,l2,l4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if 0<e{goto b
}
if e<0{c=d
goto c
}
l=Fn17397(m,l1,2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{b=b+1
goto e
}
c=d
c:return c
a:return 0
d:return 0
b:o=Fn18127(m,l4,2,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=1
goto c
goto b
}
func Fn19488(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
if l0!=0{goto c
}
d:q=m.G0
m.G0=q+32
return
b:base.Wasm_trap_unreachable()
for{}
c:e=int32(*_u8(a,uint32(l0)+20))
if e&2!=0{goto e
}
f:j= *_i32(a,uint32(l0)+4)
Fn19451(m,j,11941)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn18789(m,11,l0,l0+12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+24)
Fn19031(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn18829(m,l0,9133983,81)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto d
e:f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+28)
m.T0[h].(func(*base.Module,int32,int32))(m,l0,f)
a=m.M
i=m.ExcPending
if i==0{goto f
}
a:return
}
func Fn19493(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,h,i,j,a,f,k,g,l,n,c int32
var d int64
e=0
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
a=j-48
m.G0=a
f=0
*(*int32)(unsafe.Add(b,uint32(a)+44))=f
d=0
*(*int64)(unsafe.Add(b,uint32(a)+36))=d
*(*int64)(unsafe.Add(b,uint32(a)+28))=d
*(*int64)(unsafe.Add(b,uint32(a)+20))=d
*(*int32)(unsafe.Add(b,uint32(a)+16))=l0
*(*int32)(unsafe.Add(b,uint32(a)+12))=5
k= *(*int32)(unsafe.Add(b,uint32(l2)))
g= *(*int32)(unsafe.Add(b,uint32(k)+8))
if g==f{c=e
goto a
}
l=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l2,a+12)
b=m.M
n=m.ExcPending
if n!=0{goto c
}
if 0<l{c=e
goto a
}
c= -1
a:m.G0=a+48
return c
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn19739(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,n,j,b,f,c,o,p,q,d,g,r,k,s,l,t int32
var h,u,e int32
i=0
if l1==i{goto d
}
n= *_i32(a,uint32(l1))
j=n
e:if 0<j{goto f
}
if l2!=0{e=l2
goto a
}
h=Fn19435(m)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
if h!=0{goto g
}
h:e=h
a:return e
d:j= -1
goto e
f:b=i
f=l2
i:c=0
if l1==c{d=c
goto b
}
if b<0{d=c
goto b
}
o= *_i32(a,uint32(l1))
if o<=b{d=c
goto b
}
p= *_i32(a,uint32(l1)+4)
q= *_i32(a,uint32(p+b<<2))
d=q
b:g=Fn19740(m,d,f)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if g!=0{goto j
}
if l2!=0{e=0
goto a
}
Fn19451(m,f,11122)
a=m.M
t=m.ExcPending
if t==0{return 0
}
c:return 0
j:k=b+1
if l1==0{goto k
}
s= *_i32(a,uint32(l1))
l=s
l:if k<l{b=k
f=g
goto i
}
e=g
goto a
k:l= -1
goto l
g: *_i32(a,uint32(h)+24)=12167
goto h
}
func Fn19785(m*base.Module,l0 int32,l1 int32)int32{var a,g,b,h,c,d,i,j,e,k,f,l int32
if l1==0{goto b
}
a=Fn17003(m,l1,0)
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
b=Fn19784(m,a)
h=m.ExcPending
if h!=0{goto a
}
if b!=0{f=b
goto d
}
c=191
d=524322
e:Fn17928(m)
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9127126,c,9232727)
j=m.ExcPending
if j!=0{goto a
}
e=0
Fn17930(m,34,d,e,e)
k=m.ExcPending
if k!=0{goto a
}
f=0
d:Fn17307(m,a)
l=m.ExcPending
if l!=0{goto a
}
return f
b:return 0
a:return 0
c:c=189
d=524301
goto e
}
func Fn19789(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c,g,h,i,j,d int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+8)
c=Fn19786(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c==0{goto b
}
*_i32(a,uint32(l1))=c
d=1
c:m.G0=b+16
return d
a:return 0
b:h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=9358681
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=9358730
Fn17926(m,4,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
goto c
}
func Fn19808(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,d,j,k,e,f,l,n,g,o,b,p,q,r,c int32
if l0==0{goto c
}
if l0==0{goto d
}
k= *_i32(a,uint32(l0))
e=k
e:f=0
if base.B2i32(l1<e)&base.B2i32(f<=l1)==f{goto f
}
b=0
if l0==b{c=b
goto b
}
if l1<0{c=b
goto b
}
p= *_i32(a,uint32(l0))
if p<=l1{c=b
goto b
}
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(q+l1<<2))
c=r
b:return c
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9120913,59,8635592)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,11,786690,d,d)
a=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
d:e= -1
goto e
f:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9120913,63,8635592)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=0
Fn17930(m,11,524550,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
}
func Fn19956(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
var j,k int64
b=Fn18072(m,l1,9420218)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
if b==0{goto a
}
d= *_i32(a,uint32(l0)+132)
if d&1048832!=256{goto a
}
if l3!=0{goto c
}
d:e= *_i32(a,uint32(l0)+196)
*_i32(a,uint32(l2)+16)=e
j= *_i64(a,uint32(l0)+188)
*_i64(a,uint32(l2)+8)=j
k= *_i64(a,uint32(l0)+180)
*_i64(a,uint32(l2))=k
return 1
a:f= *_i32(a,uint32(l0)+216)
g= *_i32(a,uint32(l0)+220)
h=Fn17564(m,24363748,l1,l0,l2,l3,f,g)
a=m.M
i=m.ExcPending
if i==0{return h
}
b:return 0
c: *_i32(a,uint32(l3))=20
goto d
}
func Fn20258(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o int32
b=l0+16
if b!=0{goto b
}
c:k= *_i32(a,uint32(l0)+76)
Fn18028(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+72)
Fn18028(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
b:c= *_i32(a,uint32(b)+32)
Fn18030(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+32)=0
e= *_i32(a,uint32(b)+40)
Fn18459(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+40)=0
g= *_i32(a,uint32(b)+36)
Fn18470(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+36)=0
Fn18832(m,b,16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18832(m,l0+32,16)
a=m.M
j=m.ExcPending
if j==0{*_i64(a,uint32(b)+44)=8589934591
goto c
}
a:return
}
func Fn20271(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d,h,i int32
if l0==0{goto b
}
a=Fn18843(m,l0,384,9124718,78)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a==0{goto b
}
c= *(*int32)(unsafe.Add(b,uint32(a)+88))
if c==0{goto c
}
f= *(*int32)(unsafe.Add(b,uint32(a)+92))
if f==0{goto d
}
g= *(*int32)(unsafe.Add(b,uint32(a)+96))
d=Fn18843(m,c,g,9124718,82)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+88))=d
if d!=0{goto e
}
Fn18829(m,a,9124718,84)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
b:return 0
a:return 0
c:return a
d:return a
e:return a
}
func Fn20385(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,g,b,h,i,j,k,l,n,o,c,d,p int32
_=k
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
b=Fn20534(m,l0,l1,l2,l3,l4,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if l3==0{goto b
}
if b==0{goto b
}
i= *_i32(a,uint32(l0)+112)
j= *_i32(a,uint32(i)+12)
k=m.T0[j].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d:n=Fn20386(m,l0,l5)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto e
}
c=0
f:d=c
g:p=m.G0
m.G0=p+32
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
b:if b==0{d=0
goto g
}
goto d
e:c=b
goto f
}
func Fn20387(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,g,b,h,i,j,k,l,n,o,c,d,p int32
_=k
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
b=Fn20537(m,l0,l1,l2,l3,l4,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if l3==0{goto b
}
if b==0{goto b
}
i= *_i32(a,uint32(l0)+112)
j= *_i32(a,uint32(i)+12)
k=m.T0[j].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d:n=Fn20386(m,l0,l5)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto e
}
c=0
f:d=c
g:p=m.G0
m.G0=p+32
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
b:if b==0{d=0
goto g
}
goto d
e:c=b
goto f
}
func Fn20390(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d,h,i int32
if l0==0{goto b
}
a=Fn18843(m,l0,248,9135708,83)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a==0{goto b
}
c= *(*int32)(unsafe.Add(b,uint32(a)+88))
if c==0{goto c
}
f= *(*int32)(unsafe.Add(b,uint32(a)+92))
if f==0{goto d
}
g= *(*int32)(unsafe.Add(b,uint32(a)+96))
d=Fn18843(m,c,g,9135708,86)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+88))=d
if d!=0{goto e
}
Fn18829(m,a,9135708,88)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
b:return 0
a:return 0
c:return a
d:return a
e:return a
}
func Fn20401(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d,h,i int32
if l0==0{goto b
}
a=Fn18843(m,l0,704,9134896,70)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a==0{goto b
}
c= *(*int32)(unsafe.Add(b,uint32(a)+88))
if c==0{goto c
}
f= *(*int32)(unsafe.Add(b,uint32(a)+92))
if f==0{goto d
}
g= *(*int32)(unsafe.Add(b,uint32(a)+96))
d=Fn18843(m,c,g,9134896,73)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+88))=d
if d!=0{goto e
}
Fn18829(m,a,9134896,75)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
b:return 0
a:return 0
c:return a
d:return a
e:return a
}
func Fn20407(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,f,g,h,i,b,j,k,l,n,c,o int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+112)
if uint32(l3)<uint32(l5){goto c
}
k= *_i32(a,uint32(g)+12)
l=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l4,l5)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=base.B2i32(l!=0)
d:o=m.G0
m.G0=o+32
return c
b:base.Wasm_trap_unreachable()
for{}
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9134896,295,8667158)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=0
Fn17930(m,57,106,b,b)
a=m.M
j=m.ExcPending
if j==0{c=0
goto d
}
a:return 0
}
func Fn20524(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,h,i,f,g,j,k,b,l,c int32
d=0
*_i32(a,uint32(l2))=d
e=1
if l5==d{c=e
goto b
}
if uint32(l3)<uint32(l5){goto c
}
h=Fn20522(m,l0,l1,l2,l3,l4,l5)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{c=e
goto b
}
f=165
g=102
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9125017,f,8895718)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=0
Fn17930(m,57,g,b,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=b
b:return c
c:f=160
g=106
goto d
a:return 0
}
func Fn20546(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,b,h,i,j,c,d int32
if uint32(l2)<=16{goto b
}
c:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9125473,680,8438039)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=0
Fn17930(m,57,109,b,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
d:i=int32(*_u8(a,uint32(l0)+80))
j=i|4
*_u8(a,uint32(l0)+80)=uint8(j)
c=0
d=base.B2i32(l2==c)
if d==c{goto e
}
f:if d==0{goto g
}
h:return 1
b:e= *_i32(a,uint32(l0)+64)
if l2==e{goto d
}
goto c
a:return 0
e:base.MemoryCopy(m,l0+32,l1,l2)
goto f
g:base.MemoryCopy(m,l0,l1,l2)
goto h
}
func Fn20547(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64,l6 int32,l7 int32){a:=m.M
var d,e,b,f,g,h,c int32
if l5&512!=0{d=int32(*_u8(a,uint32(l0)+80))
e=d|64
*_u8(a,uint32(l0)+80)=uint8(e)
}else{}
*_i32(a,uint32(l0)+112)=l6
*_i32(a,uint32(l0)+56)=l4
b=3
*_i32(a,uint32(l0)+64)=int32(uint32(l3)>>(uint(b)%32))
*_i32(a,uint32(l0)+60)=int32(uint32(l1)>>(uint(b)%32))
*_i32(a,uint32(l0)+68)=int32(uint32(l2)>>(uint(b)%32))
f=int32(*_u8(a,uint32(l0)+80))
g=f|int32(uint32(base.I32_wrap_i64(l5))>>(uint(b)%32))&32|1
*_u8(a,uint32(l0)+80)=uint8(g)
if l7!=0{if l7==0{c=0
}else{h= *_i32(a,uint32(l7)+4)
c=h
}
*_i32(a,uint32(l0)+120)=c
}else{}
return
}
func Fn20557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,g,a,d,f,h,i,e int32
b=0
g=m.G0
a=g-16
m.G0=a
*(*uint8)(unsafe.Add(c,uint32(a)+15))=uint8(b)
*(*uint8)(unsafe.Add(c,uint32(a)+14))=uint8(b)
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
if d&2==b{e=b
goto a
}
if d&4==0{goto b
}
f=9
if d&f==f{goto b
}
h=Fn20556(m,l0,a+14,l2,a+15,0)
c=m.M
i=m.ExcPending
if i!=0{goto c
}
if h==0{e=b
goto a
}
b: *(*int32)(unsafe.Add(c,uint32(l2)))=0
e=1
a:m.G0=a+16
return e
c:return 0
}
func Fn20641(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,e,d,l,h,f,i,n,j,k,c,o,p,q,r,s int32
var b int32
g=0
base.MemoryFill(m,l0+16,g,int32(76))
*_i64(a,uint32(l0)+8)=1167088121787636990
*_i64(a,uint32(l0))= -1167088121787636991
e=l0+92
base.MemoryFill(m,l0+112,int32(0),int32(76))
*_i32(a,uint32(e)+16)= -1009589776
*_i64(a,uint32(e)+8)=1167088121787636990
*_i64(a,uint32(e))= -1167088121787636991
if l0==0{b=g
goto a
}
d=1
if l1==0{b=d
goto a
}
l= *_i32(a,uint32(l1))
if l==0{b=d
goto a
}
if l1==0{goto b
}
h= *_i32(a,uint32(l1))
if h==0{goto b
}
f=l1
i=h
c:n=Fn37990(m,8570374,i)
a=m.M
if n==0{goto d
}
j=f+20
k= *_i32(a,uint32(j))
if k!=0{f=j
i=k
goto c
}
b:c=0
e:if c==0{b=d
goto a
}
o= *_i32(a,uint32(c)+4)
if o!=5{b=d
goto a
}
p= *_i32(a,uint32(c)+12)
q= *_i32(a,uint32(c)+8)
r=Fn20634(m,l0,p,q)
a=m.M
s=m.ExcPending
if s!=0{goto f
}
b=base.B2i32(r!=0)
a:return b
d:c=f
goto e
f:return 0
}
func Fn20786(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,j,k,b,l,S,n,T,U,o,g,p,c,d,q,h int32
var r,s,t,u,v,w,x,y,z,A,B,C,i,D,E,F int32
var G,H,I,e,J,K,L,N,O,P,Q,R int32
var V int64
f=l0+200
j= *_i32(a,uint32(l0)+376)
k=f+j
b= *_i32(a,uint32(l0)+368)
l=b-j
if l!=0{base.MemoryFill(m,k,int32(0),l)
}else{}
S=int32(*_u8(a,uint32(l0)+380))
*_u8(a,uint32(k))=uint8(S)
n=b+f-1
T=int32(*_u8(a,uint32(n)))
U=T|128
*_u8(a,uint32(n))=uint8(U)
if uint32(b)<=uint32(b){o=int32(uint32(b)>>3)
g=f
p=b
for{if o!=0{c=g
d=l0
q=o
for{V= *_i64(a,uint32(d))
h=4
r= *_i32(a,uint32(c+h))
s= -1431655766
t=3
u= -858993460
v=5
w= -252645136
x=r&s*t&u*v&w
y=17
z= *_i32(a,uint32(c))
A=16
B=1431655765
C=r&B
i=1
D=858993459
E=(int32(uint32(C)>>(uint(i)%32))|C)&D
F=2
G=252645135
H=(int32(uint32(E)>>(uint(F)%32))|E)&G
I=(int32(uint32(H)>>(uint(h)%32))|H)&16711935
e=8
J=z&B
K=(int32(uint32(J)>>(uint(i)%32))|J)&D
L=(int32(uint32(K)>>(uint(F)%32))|K)&G
N=int32(uint32(L)>>(uint(h)%32))|L
*_i64(a,uint32(d))=V^(base.I64_extend_i32_u(x*y&-16777216|int32(uint32(z&s*t&u*v&w*y&-16711936*257)>>(uint(A)%32))|x*4352&16711680)<<32|base.I64_extend_i32_u((int32(uint32(I)>>(uint(e)%32))|I)<<(uint(A)%32)|(N&255|int32(uint32(N)>>(uint(e)%32))&65280)))
O=c+e
P=q-i
if P!=0{c=O
d=d+e
q=P
continue
}
break
break
}
Q=O
}else{Q=g
}
Fn20777(m,l0)
a=m.M
R=p-b
if uint32(b)<=uint32(R){g=Q
p=R
continue
}
break
break
}
}else{}
Fn20779(m,l0,l1,l2,b,0)
a=m.M
return 1
}
func Fn20875(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,c,g,h,d,b,i,j,k,l,n,o,p,q,r int32
var s,t int32
_,_,_,_=i,k,n,p
e=0
f=m.G0
c=f-32
m.G0=c
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+144)
d= *_i32(a,uint32(h)+12)
b= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,b,e,int32(200))
*_i32(a,uint32(b)+396)=e
*_i32(a,uint32(b)+376)=e
i=Fn20783(m,b,l1,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn20783(m,b,l2,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn20783(m,b,l3,l4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn20784(m,b,c,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn18872(m,l5,c,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18832(m,c,32)
a=m.M
t=m.ExcPending
if t==0{m.G0=c+32
return r
}
a:return 0
}
func Fn20910(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,c,e int32
var f,g,h,i,j,k,l,n int64
d=0
if l1==d{e=d
}else{b= *_i32(a,uint32(l1)+48)
if b==0{e=d
}else{f= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+24)=f
g= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+16)=g
h= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+8)=h
i= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=i
c= *_i32(a,uint32(l1)+44)
j= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l0)+40)=j
k= *_i64(a,uint32(c)+16)
*_i64(a,uint32(l0)+48)=k
l= *_i64(a,uint32(c)+24)
*_i64(a,uint32(l0)+56)=l
n= *_i64(a,uint32(c))
*_i64(a,uint32(l0)+32)=n
e=1
}
}
return e
}
func Fn21556(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+144)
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
if l!=0{goto a
}
*_i32(a,uint32(l0)+144)=b
Fn18829(m,l0,9130928,85)
a=m.M
n=m.ExcPending
if n==0{goto c
}
a:return
}
func Fn21575(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k int32
var b int64
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0))
Fn20064(m,l0+4)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+16)
Fn18831(m,e,f,9130974,90)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+20)
i= *_i32(a,uint32(l0)+24)
Fn18831(m,h,i,9130974,91)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=0
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
Fn18829(m,l0,9130974,80)
a=m.M
k=m.ExcPending
if k==0{goto c
}
a:return
}
func Fn21584(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i int32
var b int64
if l0!=0{goto b
}
c:return
b:Fn20067(m,l0+32)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+12)
Fn18829(m,d,9135365,131)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0)+8)
Fn18831(m,f,g,9135365,133)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=0
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
Fn18829(m,l0,9135365,143)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return
}
func Fn21593(m*base.Module,l0 int32){a:=m.M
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
Fn18829(m,d,9131056,156)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(l0)+16)
Fn18831(m,f,g,9131056,157)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=0
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
Fn18829(m,l0,9131056,167)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return
}
func Fn21612(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k int32
var b int64
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0))
Fn20067(m,l0+4)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+16)
Fn18831(m,e,f,9130730,113)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+20)
i= *_i32(a,uint32(l0)+24)
Fn18831(m,h,i,9130730,114)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=0
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
Fn18829(m,l0,9130730,103)
a=m.M
k=m.ExcPending
if k==0{goto c
}
a:return
}
func Fn21683(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var k,l,e,f,n,g,h,a,o,c,i,p,j,d int32
k= *(*int32)(unsafe.Add(b,uint32(l0)))
Fn17726(m,k)
b=m.M
l=m.ExcPending
if l!=0{goto c
}
e=0
*(*int32)(unsafe.Add(b,uint32(l0)))=e
if l1==e{d=1
goto b
}
f= -2
n= *(*int32)(unsafe.Add(b,uint32(l1)+8))
g= *(*int32)(unsafe.Add(b,uint32(n)+16))
h=0
switch g-713{case 0:goto e
case 1,4,5,6,7,9,11,12,15:c=h
goto d
case 2:goto f
case 3:goto g
case 8:goto h
case 10:a=24172224
goto a
case 13:goto i
case 14:goto j
case 16:goto k
case 17:goto l
case 18:goto m
case 19:goto n
case 20:goto o
case 21:goto p
default:}
switch g-409{case 0:goto q
default:c=h
case 6:goto r
}
d:if c==0{d=f
goto b
}
i=Fn18701(m,c)
b=m.M
p=m.ExcPending
if p!=0{goto c
}
*(*int32)(unsafe.Add(b,uint32(l0)+36))=i
if i==0{d=f
goto b
}
j= *(*int32)(unsafe.Add(b,uint32(l1)+28))
*(*int32)(unsafe.Add(b,uint32(l1)+28))=j+1
if base.B2i32(0<j)==0{goto s
}
*(*int32)(unsafe.Add(b,uint32(l0)+32))=9286569
*(*int32)(unsafe.Add(b,uint32(l0)))=l1
d=1
b:return d
c:return 0
a:o= *(*int32)(unsafe.Add(b,uint32(a)))
c=o
goto d
g:a=24172336
goto a
f:a=24172328
goto a
r:a=24172320
goto a
e:a=24172312
goto a
q:a=24172304
goto a
o:a=24172296
goto a
m:a=24172288
goto a
k:a=24172280
goto a
i:a=24172272
goto a
h:a=24172264
goto a
p:a=24172256
goto a
n:a=24172248
goto a
l:a=24172240
goto a
j:a=24172232
goto a
s:return 0
}
func Fn21701(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,h,i,j,d,e,k,f,l,n,c int32
b=0
g= *_i32(a,uint32(l1)+68)
if g==b{c=b
goto b
}
h= *_i32(a,uint32(l0))
Fn18343(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0))=0
j= *_i32(a,uint32(l1)+76)
if j!=0{goto c
}
d=9364157
d:e=Fn18701(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+36)=e
if e==0{goto e
}
*_i32(a,uint32(l0)+32)=9286569
f= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l1)+80)=f+1
if base.B2i32(0<f)==0{c=b
goto b
}
*_i32(a,uint32(l0)+20)=8192
*_i32(a,uint32(l0))=l1
l=Fn21698(m,l0,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=l
b:return c
a:return 0
c:d=9368451
goto d
e:return-2
}
func Fn21737(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,k,b,l,f,n,o,g,p,h,c,q,i,r,j,s int32
var t,d int32
e=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=e
if l0==e{goto c
}
l= *_i32(a,uint32(l0)+4)
f=l
d:n=Fn21738(m,f,b+12,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n==0{d=e
goto a
}
g= *_i32(a,uint32(b)+12)
if g!=0{d=g
goto a
}
if l0==0{goto e
}
p= *_i32(a,uint32(l0)+4)
h=p
f:c=Fn18146(m,h)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(b)+12)=c
i=0
if c==i{d=i
goto a
}
r= *_i32(a,uint32(c)+76)
*_i32(a,uint32(c)+76)=r& -61441
j= *_i32(a,uint32(b)+12)
s= *_i32(a,uint32(j)+76)
*_i32(a,uint32(j)+76)=s|0
t= *_i32(a,uint32(b)+12)
d=t
a:m.G0=b+16
return d
c:f=0
goto d
b:return 0
e:h=0
goto f
}
func Fn21762(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,k,b,l,f,n,o,g,p,h,c,q,i,r,j,s int32
var t,d int32
e=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=e
if l0==e{goto c
}
l= *_i32(a,uint32(l0)+4)
f=l
d:n=Fn21738(m,f,b+12,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n==0{d=e
goto a
}
g= *_i32(a,uint32(b)+12)
if g!=0{d=g
goto a
}
if l0==0{goto e
}
p= *_i32(a,uint32(l0)+4)
h=p
f:c=Fn18146(m,h)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(b)+12)=c
i=0
if c==i{d=i
goto a
}
r= *_i32(a,uint32(c)+76)
*_i32(a,uint32(c)+76)=r& -61441
j= *_i32(a,uint32(b)+12)
s= *_i32(a,uint32(j)+76)
*_i32(a,uint32(j)+76)=s|4096
t= *_i32(a,uint32(b)+12)
d=t
a:m.G0=b+16
return d
c:f=0
goto d
b:return 0
e:h=0
goto f
}
func Fn21906(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,b,h,d,c,i,j,k,l,n,o,e,p,q int32
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+4)
b=Fn21891(m,f,g,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b:d= *_i32(a,uint32(l0)+40)
if d!=0{goto d
}
e:k=Fn20674(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto f
}
Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9121993,494,8765033)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,57,121,e,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g:Fn20671(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto c
d:c=0
i=Fn20668(m,b,c,c,l0+8,d,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto g
}
goto e
f:return b
}
func Fn21941(m*base.Module,l0 int32)int32{a:=m.M
var f,c,d,b,g,h,e,i int32
if l0!=0{goto b
}
d=0
c:b=Fn18826(m,28,9121716,95)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
Fn18829(m,0,9121716,108)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
b:if l0==0{goto e
}
f= *_i32(a,uint32(l0)+4)
c=f
f:d=c
goto c
e:c=0
goto f
a:return 0
d: *_i32(a,uint32(b))=d
h= *(*int32)(unsafe.Add(a,_consts[116]))
e=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=24496240
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+4)=e
return b
}
func Fn21950(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,g,h,b,f,i,j,k,l,n,o,p,q,c int32
d= *_i32(a,uint32(l1)+24)
e= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(l1)+12)
if g!=h{c=0
goto a
}
if l2&3==0{goto c
}
b=0
f=base.B2i32(base.B2i32(e!=b)^base.B2i32(d!=b)==b)
if e==b{c=f
goto a
}
if d==0{c=f
goto a
}
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(l1)+16)
k=Fn18571(m,i,j)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k==0{goto d
}
n= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(l1)+20)
p=Fn18571(m,n,o)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=base.B2i32(p!=0)
a:return c
c:return 1
b:return 0
d:return 0
}
func Fn21951(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,d,b,f,g,h,i,j,k int32
if l0!=0{goto c
}
d=0
d:if l1&5==0{goto b
}
b=Fn18827(m,16,9121716,658)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+12)=0
g=Fn21952(m,b,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto e
}
i= *_i32(a,uint32(b)+4)
Fn18829(m,i,9121716,734)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,b,9121716,735)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return 0
c:if l0==0{goto f
}
e= *_i32(a,uint32(l0)+4)
c=e
g:d=c
goto d
f:c=0
goto g
a:return 0
e:return b
}
func Fn21961(m*base.Module,l0 int32)int32{a:=m.M
var f,c,d,b,g,h,e,i int32
if l0!=0{goto b
}
d=0
c:b=Fn18826(m,28,9121716,95)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
Fn18829(m,0,9121716,108)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
b:if l0==0{goto e
}
f= *_i32(a,uint32(l0)+4)
c=f
f:d=c
goto c
e:c=0
goto f
a:return 0
d: *_i32(a,uint32(b))=d
h= *(*int32)(unsafe.Add(a,_consts[117]))
e=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=24496268
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+4)=e
return b
}
func Fn21962(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,d,b,f,g,h,i,j,k int32
if l0!=0{goto c
}
d=0
d:if l1&5==0{goto b
}
b=Fn18827(m,16,9121716,658)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+12)=1
g=Fn21952(m,b,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto e
}
i= *_i32(a,uint32(b)+4)
Fn18829(m,i,9121716,734)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,b,9121716,735)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return 0
c:if l0==0{goto f
}
e= *_i32(a,uint32(l0)+4)
c=e
g:d=c
goto d
f:c=0
goto g
a:return 0
e:return b
}
func Fn21963(m*base.Module,l0 int32)int32{a:=m.M
var f,c,d,b,g,h,e,i int32
if l0!=0{goto b
}
d=0
c:b=Fn18826(m,28,9121716,95)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
Fn18829(m,0,9121716,108)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
b:if l0==0{goto e
}
f= *_i32(a,uint32(l0)+4)
c=f
f:d=c
goto c
e:c=0
goto f
a:return 0
d: *_i32(a,uint32(b))=d
h= *(*int32)(unsafe.Add(a,_consts[116]))
e=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=24496296
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+4)=e
return b
}
func Fn21964(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,d,b,f,g,h,i,j,k int32
if l0!=0{goto c
}
d=0
d:if l1&5==0{goto b
}
b=Fn18827(m,16,9121716,658)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+12)=2
g=Fn21952(m,b,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto e
}
i= *_i32(a,uint32(b)+4)
Fn18829(m,i,9121716,734)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,b,9121716,735)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return 0
c:if l0==0{goto f
}
e= *_i32(a,uint32(l0)+4)
c=e
g:d=c
goto d
f:c=0
goto g
a:return 0
e:return b
}
func Fn21965(m*base.Module,l0 int32)int32{a:=m.M
var f,c,d,b,g,h,e,i int32
if l0!=0{goto b
}
d=0
c:b=Fn18826(m,28,9121716,95)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
Fn18829(m,0,9121716,108)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
b:if l0==0{goto e
}
f= *_i32(a,uint32(l0)+4)
c=f
f:d=c
goto c
e:c=0
goto f
a:return 0
d: *_i32(a,uint32(b))=d
h= *(*int32)(unsafe.Add(a,_consts[117]))
e=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=24496324
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+4)=e
return b
}
func Fn21966(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,d,b,f,g,h,i,j,k int32
if l0!=0{goto c
}
d=0
d:if l1&5==0{goto b
}
b=Fn18827(m,16,9121716,658)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+12)=3
g=Fn21952(m,b,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto e
}
i= *_i32(a,uint32(b)+4)
Fn18829(m,i,9121716,734)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,b,9121716,735)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return 0
c:if l0==0{goto f
}
e= *_i32(a,uint32(l0)+4)
c=e
g:d=c
goto d
f:c=0
goto g
a:return 0
e:return b
}
func Fn21967(m*base.Module,l0 int32)int32{a:=m.M
var f,c,d,b,g,h,e,i int32
if l0!=0{goto b
}
d=0
c:b=Fn18826(m,28,9121716,95)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
Fn18829(m,0,9121716,108)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
b:if l0==0{goto e
}
f= *_i32(a,uint32(l0)+4)
c=f
f:d=c
goto c
e:c=0
goto f
a:return 0
d: *_i32(a,uint32(b))=d
h= *(*int32)(unsafe.Add(a,_consts[116]))
e=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=24496352
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+4)=e
return b
}
func Fn21968(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,d,b,f,g,h,i,j,k int32
if l0!=0{goto c
}
d=0
d:if l1&5==0{goto b
}
b=Fn18827(m,16,9121716,658)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+12)=4
g=Fn21952(m,b,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto e
}
i= *_i32(a,uint32(b)+4)
Fn18829(m,i,9121716,734)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,b,9121716,735)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return 0
c:if l0==0{goto f
}
e= *_i32(a,uint32(l0)+4)
c=e
g:d=c
goto d
f:c=0
goto g
a:return 0
e:return b
}
func Fn21972(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,e,f,l,n,g,c,o,h,p,i,q,r,d int32
j=m.G0
b=j-16
m.G0=b
if l0==0{goto c
}
k= *_i32(a,uint32(l0)+4)
e=k
d:f=0
*_i32(a,uint32(b)+12)=f
l=Fn21973(m,e,b+12,l1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l==0{d=f
goto a
}
g= *_i32(a,uint32(b)+12)
if g!=0{d=g
goto a
}
c=Fn19368(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(b)+12)=c
h=0
if c==h{d=h
goto a
}
p= *_i32(a,uint32(c)+88)
*_i32(a,uint32(c)+88)=p& -61441
i= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(i)+88)
*_i32(a,uint32(i)+88)=q|0
r= *_i32(a,uint32(b)+12)
d=r
a:m.G0=b+16
return d
c:e=0
goto d
b:return 0
}
func Fn22094(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,f,g,h,i,j,k,l,n,d int32
b=Fn18827(m,1220,9119955,171)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto b
}
d=0
c:return d
a:return 0
b:c=Fn17984(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c!=0{*_i32(a,uint32(b))=l0
d=b
goto c
}
Fn17985(m,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn20067(m,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+20)
Fn18832(m,b+32,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b)+24)
Fn18832(m,b+704,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn18829(m,b,9119955,155)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
}
func Fn22154(m*base.Module,l0 int32)int32{a:=m.M
var c,e,b,f,g,h,i,d,j int32
c= *_i32(a,uint32(l0))
if c==0{goto b
}
e= *_i32(a,uint32(c))
if e!=1{return 0
}
b:b= *_i32(a,uint32(l0)+140)
Fn18832(m,b+28,32)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn18832(m,b+60,16)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18832(m,b+76,16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn18832(m,b+96,48)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
*_i32(a,uint32(b)+92)=d
*_i32(a,uint32(l0)+136)=d
j= *_i32(a,uint32(l0))
if j==0{}
c:return 1
a:return 0
goto c
}
func Fn22432(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,g,h,d,i,e,j,k int32
b=Fn18827(m,168,9129927,246)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto c
}
d:Fn18829(m,b,9129927,249)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
b:if l0==0{goto e
}
i= *_i32(a,uint32(l0)+4)
e=i
f: *_i32(a,uint32(b))=e
*_i64(a,uint32(b)+148)= -4
*_i32(a,uint32(b)+4)=d
j=int32(*_u8(a,uint32(b)+16))
k=j|2
*_u8(a,uint32(b)+16)=uint8(k)
return b
a:return 0
c:if l1==0{goto g
}
c=Fn18840(m,l1,9129927,248)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c!=0{d=c
goto b
}
goto d
g:d=0
goto b
e:e=0
goto f
}
func Fn22448(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,g,h,f,i,j,k,l,c int32
b=0
if l0==b{c=b
goto a
}
d=int32(*_u8(a,uint32(l0)+16))
if d&1!=0{c=b
goto a
}
e= *_i32(a,uint32(l0)+24)
if e==0{c=b
goto a
}
if d&8==0{goto c
}
j=d&222
*_u8(a,uint32(l0)+16)=uint8(j)
k=Fn17992(m,e,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
c=k
a:return c
c:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
Fn17929(m,9129927,847,8895945)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
f=0
Fn17930(m,57,240,f,f)
a=m.M
i=m.ExcPending
if i==0{return 0
}
b:return 0
}
func Fn22568(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,b,j,e,k,d,f,g,l,n,o,p,h,c int32
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+8)
e=Fn17710(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if l1!=0{goto c
}
h=e
d: *_i32(a,uint32(l2))=h
c=1
a:m.G0=b+16
return c
b:return 0
c:d=0
if uint32(l3)<uint32(e){c=d
goto a
}
f= *_i32(a,uint32(l0)+332)
if l5!=f{goto e
}
g=0
f:if g!=0{c=d
goto a
}
l= *_i32(a,uint32(l0)+8)
n=Fn22563(m,l4,l5,l1,b+12,l)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n<=0{c=d
goto a
}
p= *_i32(a,uint32(b)+12)
h=p
goto d
e:g=f
goto f
}
func Fn22594(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,b,f,g,h,i,d,j,k,l int32
_=k
c=Fn20062(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c==0{goto b
}
b=Fn18827(m,48,9131400,132)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto c
}
Fn22592(m,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9131400,161,8781526)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,57,524345,d,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn17198(m,c)
a=m.M
l=m.ExcPending
if l==0{return 0
}
a:return 0
b:return 0
c: *_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+8)=0
return b
}
func Fn22764(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var br,d,z,s,p,eE,bA,eF,eG,bs,t,A,q,bB,eH,bC int32
var eI,bt,bD,B,e,b,eJ,f,g,eK,h,eL,i,eM,bE,C int32
var eN,eO,eP,eQ,bF,D,eR,eS,eT,eU,bG,bu,bH,eV,bv,bI int32
var eW,bJ,E,eX,eY,eZ,e0,bK,F,e1,e2,e3,e4,bL,G,e5 int32
var e6,e7,e8,bM,bN,e9,bO,fa,bP,H,fb,fc,fd,fe,bQ,I int32
var ff,fg,fh,fi,bR,J,fj,fk,fl,fm,bS,bT,fn,bU,fo,bV int32
var K,fp,fq,fr,fs,bW,L,ft,fu,fv,fw,bX,N,fx,fy,fz int32
var fA,bY,bZ,fB,b0,fC,b1,O,fD,fE,fF,fG,b2,P,fH,fI int32
var fJ,fK,b3,Q,fL,fM,fN,fO,b4,b5,fP,b6,fQ,b7,R,fR int32
var fS,fT,fU,b8,S,fV,fW,fX,fY,b9,T,fZ,f0,f1,f2,ca int32
var cb,f3,cc,f4,cd,U,f5,f6,f7,f8,ce,V,f9,ga,gb,gc int32
var cf,W,gd,ge,gf,gg,cg,ch,gh,ci,gi,cj,X,gj,gk,gl int32
var gm,ck,Y,gn,gp,gq,gr,cl,Z,gs,gt,gu,gv,cm,cn,gw int32
var co,gx,cp,aa,gy,gz,gA,gB,cq,ab,gC,gD,gE,gF,cr,ac int32
var gG,gH,gI,gJ,cs,ct,gK,cu,gL,cv,ad,gM,gN,gO,gP,cw int32
var ae,gQ,gR,gS,gT,cx,af,gU,gV,gW,gX,cy,cz,gY,cA,gZ int32
var cB,ag,g0,g1,g2,g3,cC,ah,g4,g5,g6,g7,cD,ai,g8,g9 int32
var ha,hb,cE,cF,hc,cG,hd,cH,aj,he,hf,hg,hh,cI,ak,hi int32
var hj,hk,hl,cJ,al,hm,hn,ho,hp,cK,cL,hq,cM,hr,cN,am int32
var hs,ht,hu,hv,cO,an,hw,hx,hy,hz,cP,ao,hA,hB,hC,hD int32
var cQ,cR,hE,cS,hF,cT,ap,hG,hH,hI,hJ,cU,aq,hK,hL,hM int32
var hN,cV,ar,hO,hP,hQ,hR,cW,cX,hS,cY,hT,cZ,as,hU,hV int32
var hW,hX,c0,at,hY,hZ,h0,h1,c1,au,h2,h3,h4,h5,c2,v int32
var h6,h7,av,h8,w,h9,ia,ib,c3,aw,ic,id,ie,ig,c4,ax int32
var ih,ii,ij,ik,c5,ay,il,im,in,io,c6,az,ip,iq,ir,aA int32
var is,it,iu,iv,iw,bw,u,aB,r,c7,ix,c8,iy,bx,c9,aC int32
var j,c,iz,k,l,iA,n,iB,o,iC,da,aD,iD,iE,iF,iG int32
var db,aE,iH,iI,iJ,iK,dc,by,dd,iL,bz,de,iM,df,aF,iN int32
var iO,iP,iQ,dg,aG,iR,iS,iT,iU,dh,aH,iV,iW,iX,iY,di int32
var dj,iZ,dk,i0,dl,aI,i1,i2,i3,i4,dm,aJ,i5,i6,i7,i8 int32
var dn,aK,i9,ja,jb,jc,do,dp,jd,dq,je,dr,aL,jf,jg,jh int32
var ji,ds,aM,jj,jk,jl,jm,dt,aN,jn,jo,jp,jq,du,dv,jr int32
var dw,js,dx,aO,jt,ju,jv,jw,dy,aP,jx,jy,jz,jA,dz,aQ int32
var jB,jC,jD,jE,dA,dB,jF,dC,jG,dD,aR,jH,jI,jJ,jK,dE int32
var aS,jL,jM,jN,jO,dF,aT,jP,jQ,jR,jS,dG,dH,jT,dI,jU int32
var dJ,aU,jV,jW,jX,jY,dK,aV,jZ,j0,j1,j2,dL,aW,j3,j4 int32
var j5,j6,dM,dN,j7,dO,j8,dP,aX,j9,ka,kb,kc,dQ,aY,kd int32
var ke,kf,kg,dR,aZ,kh,ki,kj,kk,dS,dT,kl,dU,km,dV,a0 int32
var kn,ko,kp,kq,dW,a1,kr,ks,kt,ku,dX,a2,kv,kw,kx,ky int32
var dY,dZ,kz,d0,kA,d1,a3,kB,kC,kD,kE,d2,a4,kF,kG,kH int32
var kI,d3,a5,kJ,kK,kL,kM,d4,d5,kN,d6,kO,d7,a6,kP,kQ int32
var kR,kS,d8,a7,kT,kU,kV,kW,d9,a8,kX,kY,kZ,k0,ea,eb int32
var k1,ec,k2,ed,a9,k3,k4,k5,k6,ee,ba,k7,k8,k9,la,ef int32
var bb,lb,lc,ld,le,eg,eh,lf,ei,lg,ej,bc,lh,li,lj,lk int32
var ek,bd,ll,lm,ln,lo,el,be,lp,lq,lr,ls,em,en,lt,eo int32
var lu,ep,bf,lv,lw,lx,ly,eq,bg,lz,lA,lB,lC,er,bh,lD int32
var lE,lF,lG,es,et,lH,eu,lI,ev,bi,lJ,lK,lL,lM,ew,bj int32
var lN,lO,lP,lQ,ex,bk,lR,lS,lT,lU,ey,x,lV,lW,bl,lX int32
var y,lY,lZ,l4,ez,bm,l5,l6,l7,l8,eA,bn,l9,ma,mb,mc int32
var eB,bo,md,me,mf,mg,eC,bp,mh,mi,mj,bq,mk,ml,mm,eD int32
br= *_i32(a,uint32(l0)+68)
if uint32(br)<=uint32(l3){d=l0+128
z=0
for{s=l2+z
p=l1+z
eE=int32(*_u8(a,uint32(l0)+80))
bA=1
if int32(uint32(eE)>>(uint(bA)%32))&bA!=0{eF= *_i32(a,uint32(d)+120)
eG= *_i32(a,uint32(d)+124)
bs= *_i32(a,uint32(s)+8)
t=16
A= -16711936
q=8
bB=int32(uint32((bs^base.I32_rotr(bs,t))&A)>>(uint(q)%32))^base.I32_rotr(bs,q)
eH= *_i32(a,uint32(d))
bC=bB^eH
eI= *_i32(a,uint32(d)+4)
bt= *_i32(a,uint32(s)+12)
bD=int32(uint32((bt^base.I32_rotr(bt,t))&A)>>(uint(q)%32))^base.I32_rotr(bt,q)
B=bC^eI^bD
e=6
b=1020
eJ= *_i32(a,uint32(int32(uint32(B)>>(uint(e)%32))&b)+uint32(_consts[118]))
f=255
g=2
eK= *_i32(a,uint32(B&f<<(uint(g)%32))+uint32(_consts[119]))
h=14
eL= *_i32(a,uint32(int32(uint32(B)>>(uint(h)%32))&b)+uint32(_consts[120]))
i=22
eM= *_i32(a,uint32(int32(uint32(B)>>(uint(i)%32))&b)+uint32(_consts[121]))
bE=eJ^eK^eL^eM
C=bE+bC
eN= *_i32(a,uint32(int32(uint32(C)>>(uint(e)%32))&b)+uint32(_consts[118]))
eO= *_i32(a,uint32(C&f<<(uint(g)%32))+uint32(_consts[119]))
eP= *_i32(a,uint32(int32(uint32(C)>>(uint(h)%32))&b)+uint32(_consts[120]))
eQ= *_i32(a,uint32(int32(uint32(C)>>(uint(i)%32))&b)+uint32(_consts[121]))
bF=eN^eO^eP^eQ
D=bF+bE
eR= *_i32(a,uint32(int32(uint32(D)>>(uint(e)%32))&b)+uint32(_consts[118]))
eS= *_i32(a,uint32(D&f<<(uint(g)%32))+uint32(_consts[119]))
eT= *_i32(a,uint32(int32(uint32(D)>>(uint(h)%32))&b)+uint32(_consts[120]))
eU= *_i32(a,uint32(int32(uint32(D)>>(uint(i)%32))&b)+uint32(_consts[121]))
bG=eR^eS^eT^eU
bu= *_i32(a,uint32(s)+4)
bH=bG^(int32(uint32((bu^base.I32_rotr(bu,t))&A)>>(uint(q)%32))^base.I32_rotr(bu,q))
eV= *_i32(a,uint32(d)+12)
bv= *_i32(a,uint32(s))
bI=bG+bF^(int32(uint32((bv^base.I32_rotr(bv,t))&A)>>(uint(q)%32))^base.I32_rotr(bv,q))
eW= *_i32(a,uint32(d)+8)
bJ=bI^eW
E=bH^eV^bJ
eX= *_i32(a,uint32(int32(uint32(E)>>(uint(e)%32))&b)+uint32(_consts[118]))
eY= *_i32(a,uint32(E&f<<(uint(g)%32))+uint32(_consts[119]))
eZ= *_i32(a,uint32(int32(uint32(E)>>(uint(h)%32))&b)+uint32(_consts[120]))
e0= *_i32(a,uint32(int32(uint32(E)>>(uint(i)%32))&b)+uint32(_consts[121]))
bK=eX^eY^eZ^e0
F=bK+bJ
e1= *_i32(a,uint32(int32(uint32(F)>>(uint(e)%32))&b)+uint32(_consts[118]))
e2= *_i32(a,uint32(F&f<<(uint(g)%32))+uint32(_consts[119]))
e3= *_i32(a,uint32(int32(uint32(F)>>(uint(h)%32))&b)+uint32(_consts[120]))
e4= *_i32(a,uint32(int32(uint32(F)>>(uint(i)%32))&b)+uint32(_consts[121]))
bL=e1^e2^e3^e4
G=bL+bK
e5= *_i32(a,uint32(int32(uint32(G)>>(uint(e)%32))&b)+uint32(_consts[118]))
e6= *_i32(a,uint32(G&f<<(uint(g)%32))+uint32(_consts[119]))
e7= *_i32(a,uint32(int32(uint32(G)>>(uint(h)%32))&b)+uint32(_consts[120]))
e8= *_i32(a,uint32(int32(uint32(G)>>(uint(i)%32))&b)+uint32(_consts[121]))
bM=e5^e6^e7^e8
bN=bM^bD
e9= *_i32(a,uint32(d)+20)
bO=bM+bL^bB
fa= *_i32(a,uint32(d)+16)
bP=bO^fa
H=bN^e9^bP
fb= *_i32(a,uint32(int32(uint32(H)>>(uint(e)%32))&b)+uint32(_consts[118]))
fc= *_i32(a,uint32(H&f<<(uint(g)%32))+uint32(_consts[119]))
fd= *_i32(a,uint32(int32(uint32(H)>>(uint(h)%32))&b)+uint32(_consts[120]))
fe= *_i32(a,uint32(int32(uint32(H)>>(uint(i)%32))&b)+uint32(_consts[121]))
bQ=fb^fc^fd^fe
I=bQ+bP
ff= *_i32(a,uint32(int32(uint32(I)>>(uint(e)%32))&b)+uint32(_consts[118]))
fg= *_i32(a,uint32(I&f<<(uint(g)%32))+uint32(_consts[119]))
fh= *_i32(a,uint32(int32(uint32(I)>>(uint(h)%32))&b)+uint32(_consts[120]))
fi= *_i32(a,uint32(int32(uint32(I)>>(uint(i)%32))&b)+uint32(_consts[121]))
bR=ff^fg^fh^fi
J=bR+bQ
fj= *_i32(a,uint32(int32(uint32(J)>>(uint(e)%32))&b)+uint32(_consts[118]))
fk= *_i32(a,uint32(J&f<<(uint(g)%32))+uint32(_consts[119]))
fl= *_i32(a,uint32(int32(uint32(J)>>(uint(h)%32))&b)+uint32(_consts[120]))
fm= *_i32(a,uint32(int32(uint32(J)>>(uint(i)%32))&b)+uint32(_consts[121]))
bS=fj^fk^fl^fm
bT=bS^bH
fn= *_i32(a,uint32(d)+28)
bU=bS+bR^bI
fo= *_i32(a,uint32(d)+24)
bV=bU^fo
K=bT^fn^bV
fp= *_i32(a,uint32(int32(uint32(K)>>(uint(e)%32))&b)+uint32(_consts[118]))
fq= *_i32(a,uint32(K&f<<(uint(g)%32))+uint32(_consts[119]))
fr= *_i32(a,uint32(int32(uint32(K)>>(uint(h)%32))&b)+uint32(_consts[120]))
fs= *_i32(a,uint32(int32(uint32(K)>>(uint(i)%32))&b)+uint32(_consts[121]))
bW=fp^fq^fr^fs
L=bW+bV
ft= *_i32(a,uint32(int32(uint32(L)>>(uint(e)%32))&b)+uint32(_consts[118]))
fu= *_i32(a,uint32(L&f<<(uint(g)%32))+uint32(_consts[119]))
fv= *_i32(a,uint32(int32(uint32(L)>>(uint(h)%32))&b)+uint32(_consts[120]))
fw= *_i32(a,uint32(int32(uint32(L)>>(uint(i)%32))&b)+uint32(_consts[121]))
bX=ft^fu^fv^fw
N=bX+bW
fx= *_i32(a,uint32(int32(uint32(N)>>(uint(e)%32))&b)+uint32(_consts[118]))
fy= *_i32(a,uint32(N&f<<(uint(g)%32))+uint32(_consts[119]))
fz= *_i32(a,uint32(int32(uint32(N)>>(uint(h)%32))&b)+uint32(_consts[120]))
fA= *_i32(a,uint32(int32(uint32(N)>>(uint(i)%32))&b)+uint32(_consts[121]))
bY=fx^fy^fz^fA
bZ=bY^bN
fB= *_i32(a,uint32(d)+36)
b0=bY+bX^bO
fC= *_i32(a,uint32(d)+32)
b1=b0^fC
O=bZ^fB^b1
fD= *_i32(a,uint32(int32(uint32(O)>>(uint(e)%32))&b)+uint32(_consts[118]))
fE= *_i32(a,uint32(O&f<<(uint(g)%32))+uint32(_consts[119]))
fF= *_i32(a,uint32(int32(uint32(O)>>(uint(h)%32))&b)+uint32(_consts[120]))
fG= *_i32(a,uint32(int32(uint32(O)>>(uint(i)%32))&b)+uint32(_consts[121]))
b2=fD^fE^fF^fG
P=b2+b1
fH= *_i32(a,uint32(int32(uint32(P)>>(uint(e)%32))&b)+uint32(_consts[118]))
fI= *_i32(a,uint32(P&f<<(uint(g)%32))+uint32(_consts[119]))
fJ= *_i32(a,uint32(int32(uint32(P)>>(uint(h)%32))&b)+uint32(_consts[120]))
fK= *_i32(a,uint32(int32(uint32(P)>>(uint(i)%32))&b)+uint32(_consts[121]))
b3=fH^fI^fJ^fK
Q=b3+b2
fL= *_i32(a,uint32(int32(uint32(Q)>>(uint(e)%32))&b)+uint32(_consts[118]))
fM= *_i32(a,uint32(Q&f<<(uint(g)%32))+uint32(_consts[119]))
fN= *_i32(a,uint32(int32(uint32(Q)>>(uint(h)%32))&b)+uint32(_consts[120]))
fO= *_i32(a,uint32(int32(uint32(Q)>>(uint(i)%32))&b)+uint32(_consts[121]))
b4=fL^fM^fN^fO
b5=b4^bT
fP= *_i32(a,uint32(d)+44)
b6=b4+b3^bU
fQ= *_i32(a,uint32(d)+40)
b7=b6^fQ
R=b5^fP^b7
fR= *_i32(a,uint32(int32(uint32(R)>>(uint(e)%32))&b)+uint32(_consts[118]))
fS= *_i32(a,uint32(R&f<<(uint(g)%32))+uint32(_consts[119]))
fT= *_i32(a,uint32(int32(uint32(R)>>(uint(h)%32))&b)+uint32(_consts[120]))
fU= *_i32(a,uint32(int32(uint32(R)>>(uint(i)%32))&b)+uint32(_consts[121]))
b8=fR^fS^fT^fU
S=b8+b7
fV= *_i32(a,uint32(int32(uint32(S)>>(uint(e)%32))&b)+uint32(_consts[118]))
fW= *_i32(a,uint32(S&f<<(uint(g)%32))+uint32(_consts[119]))
fX= *_i32(a,uint32(int32(uint32(S)>>(uint(h)%32))&b)+uint32(_consts[120]))
fY= *_i32(a,uint32(int32(uint32(S)>>(uint(i)%32))&b)+uint32(_consts[121]))
b9=fV^fW^fX^fY
T=b9+b8
fZ= *_i32(a,uint32(int32(uint32(T)>>(uint(e)%32))&b)+uint32(_consts[118]))
f0= *_i32(a,uint32(T&f<<(uint(g)%32))+uint32(_consts[119]))
f1= *_i32(a,uint32(int32(uint32(T)>>(uint(h)%32))&b)+uint32(_consts[120]))
f2= *_i32(a,uint32(int32(uint32(T)>>(uint(i)%32))&b)+uint32(_consts[121]))
ca=fZ^f0^f1^f2
cb=ca^bZ
f3= *_i32(a,uint32(d)+52)
cc=ca+b9^b0
f4= *_i32(a,uint32(d)+48)
cd=cc^f4
U=cb^f3^cd
f5= *_i32(a,uint32(int32(uint32(U)>>(uint(e)%32))&b)+uint32(_consts[118]))
f6= *_i32(a,uint32(U&f<<(uint(g)%32))+uint32(_consts[119]))
f7= *_i32(a,uint32(int32(uint32(U)>>(uint(h)%32))&b)+uint32(_consts[120]))
f8= *_i32(a,uint32(int32(uint32(U)>>(uint(i)%32))&b)+uint32(_consts[121]))
ce=f5^f6^f7^f8
V=ce+cd
f9= *_i32(a,uint32(int32(uint32(V)>>(uint(e)%32))&b)+uint32(_consts[118]))
ga= *_i32(a,uint32(V&f<<(uint(g)%32))+uint32(_consts[119]))
gb= *_i32(a,uint32(int32(uint32(V)>>(uint(h)%32))&b)+uint32(_consts[120]))
gc= *_i32(a,uint32(int32(uint32(V)>>(uint(i)%32))&b)+uint32(_consts[121]))
cf=f9^ga^gb^gc
W=cf+ce
gd= *_i32(a,uint32(int32(uint32(W)>>(uint(e)%32))&b)+uint32(_consts[118]))
ge= *_i32(a,uint32(W&f<<(uint(g)%32))+uint32(_consts[119]))
gf= *_i32(a,uint32(int32(uint32(W)>>(uint(h)%32))&b)+uint32(_consts[120]))
gg= *_i32(a,uint32(int32(uint32(W)>>(uint(i)%32))&b)+uint32(_consts[121]))
cg=gd^ge^gf^gg
ch=cg^b5
gh= *_i32(a,uint32(d)+60)
ci=cg+cf^b6
gi= *_i32(a,uint32(d)+56)
cj=ci^gi
X=ch^gh^cj
gj= *_i32(a,uint32(int32(uint32(X)>>(uint(e)%32))&b)+uint32(_consts[118]))
gk= *_i32(a,uint32(X&f<<(uint(g)%32))+uint32(_consts[119]))
gl= *_i32(a,uint32(int32(uint32(X)>>(uint(h)%32))&b)+uint32(_consts[120]))
gm= *_i32(a,uint32(int32(uint32(X)>>(uint(i)%32))&b)+uint32(_consts[121]))
ck=gj^gk^gl^gm
Y=ck+cj
gn= *_i32(a,uint32(int32(uint32(Y)>>(uint(e)%32))&b)+uint32(_consts[118]))
gp= *_i32(a,uint32(Y&f<<(uint(g)%32))+uint32(_consts[119]))
gq= *_i32(a,uint32(int32(uint32(Y)>>(uint(h)%32))&b)+uint32(_consts[120]))
gr= *_i32(a,uint32(int32(uint32(Y)>>(uint(i)%32))&b)+uint32(_consts[121]))
cl=gn^gp^gq^gr
Z=cl+ck
gs= *_i32(a,uint32(int32(uint32(Z)>>(uint(e)%32))&b)+uint32(_consts[118]))
gt= *_i32(a,uint32(Z&f<<(uint(g)%32))+uint32(_consts[119]))
gu= *_i32(a,uint32(int32(uint32(Z)>>(uint(h)%32))&b)+uint32(_consts[120]))
gv= *_i32(a,uint32(int32(uint32(Z)>>(uint(i)%32))&b)+uint32(_consts[121]))
cm=gs^gt^gu^gv
cn=cm^cb
gw= *_i32(a,uint32(d)+68)
co=cm+cl^cc
gx= *_i32(a,uint32(d)+64)
cp=co^gx
aa=cn^gw^cp
gy= *_i32(a,uint32(int32(uint32(aa)>>(uint(e)%32))&b)+uint32(_consts[118]))
gz= *_i32(a,uint32(aa&f<<(uint(g)%32))+uint32(_consts[119]))
gA= *_i32(a,uint32(int32(uint32(aa)>>(uint(h)%32))&b)+uint32(_consts[120]))
gB= *_i32(a,uint32(int32(uint32(aa)>>(uint(i)%32))&b)+uint32(_consts[121]))
cq=gy^gz^gA^gB
ab=cq+cp
gC= *_i32(a,uint32(int32(uint32(ab)>>(uint(e)%32))&b)+uint32(_consts[118]))
gD= *_i32(a,uint32(ab&f<<(uint(g)%32))+uint32(_consts[119]))
gE= *_i32(a,uint32(int32(uint32(ab)>>(uint(h)%32))&b)+uint32(_consts[120]))
gF= *_i32(a,uint32(int32(uint32(ab)>>(uint(i)%32))&b)+uint32(_consts[121]))
cr=gC^gD^gE^gF
ac=cr+cq
gG= *_i32(a,uint32(int32(uint32(ac)>>(uint(e)%32))&b)+uint32(_consts[118]))
gH= *_i32(a,uint32(ac&f<<(uint(g)%32))+uint32(_consts[119]))
gI= *_i32(a,uint32(int32(uint32(ac)>>(uint(h)%32))&b)+uint32(_consts[120]))
gJ= *_i32(a,uint32(int32(uint32(ac)>>(uint(i)%32))&b)+uint32(_consts[121]))
cs=gG^gH^gI^gJ
ct=cs^ch
gK= *_i32(a,uint32(d)+76)
cu=cs+cr^ci
gL= *_i32(a,uint32(d)+72)
cv=cu^gL
ad=ct^gK^cv
gM= *_i32(a,uint32(int32(uint32(ad)>>(uint(e)%32))&b)+uint32(_consts[118]))
gN= *_i32(a,uint32(ad&f<<(uint(g)%32))+uint32(_consts[119]))
gO= *_i32(a,uint32(int32(uint32(ad)>>(uint(h)%32))&b)+uint32(_consts[120]))
gP= *_i32(a,uint32(int32(uint32(ad)>>(uint(i)%32))&b)+uint32(_consts[121]))
cw=gM^gN^gO^gP
ae=cw+cv
gQ= *_i32(a,uint32(int32(uint32(ae)>>(uint(e)%32))&b)+uint32(_consts[118]))
gR= *_i32(a,uint32(ae&f<<(uint(g)%32))+uint32(_consts[119]))
gS= *_i32(a,uint32(int32(uint32(ae)>>(uint(h)%32))&b)+uint32(_consts[120]))
gT= *_i32(a,uint32(int32(uint32(ae)>>(uint(i)%32))&b)+uint32(_consts[121]))
cx=gQ^gR^gS^gT
af=cx+cw
gU= *_i32(a,uint32(int32(uint32(af)>>(uint(e)%32))&b)+uint32(_consts[118]))
gV= *_i32(a,uint32(af&f<<(uint(g)%32))+uint32(_consts[119]))
gW= *_i32(a,uint32(int32(uint32(af)>>(uint(h)%32))&b)+uint32(_consts[120]))
gX= *_i32(a,uint32(int32(uint32(af)>>(uint(i)%32))&b)+uint32(_consts[121]))
cy=gU^gV^gW^gX
cz=cy^cn
gY= *_i32(a,uint32(d)+84)
cA=cy+cx^co
gZ= *_i32(a,uint32(d)+80)
cB=cA^gZ
ag=cz^gY^cB
g0= *_i32(a,uint32(int32(uint32(ag)>>(uint(e)%32))&b)+uint32(_consts[118]))
g1= *_i32(a,uint32(ag&f<<(uint(g)%32))+uint32(_consts[119]))
g2= *_i32(a,uint32(int32(uint32(ag)>>(uint(h)%32))&b)+uint32(_consts[120]))
g3= *_i32(a,uint32(int32(uint32(ag)>>(uint(i)%32))&b)+uint32(_consts[121]))
cC=g0^g1^g2^g3
ah=cC+cB
g4= *_i32(a,uint32(int32(uint32(ah)>>(uint(e)%32))&b)+uint32(_consts[118]))
g5= *_i32(a,uint32(ah&f<<(uint(g)%32))+uint32(_consts[119]))
g6= *_i32(a,uint32(int32(uint32(ah)>>(uint(h)%32))&b)+uint32(_consts[120]))
g7= *_i32(a,uint32(int32(uint32(ah)>>(uint(i)%32))&b)+uint32(_consts[121]))
cD=g4^g5^g6^g7
ai=cD+cC
g8= *_i32(a,uint32(int32(uint32(ai)>>(uint(e)%32))&b)+uint32(_consts[118]))
g9= *_i32(a,uint32(ai&f<<(uint(g)%32))+uint32(_consts[119]))
ha= *_i32(a,uint32(int32(uint32(ai)>>(uint(h)%32))&b)+uint32(_consts[120]))
hb= *_i32(a,uint32(int32(uint32(ai)>>(uint(i)%32))&b)+uint32(_consts[121]))
cE=g8^g9^ha^hb
cF=cE^ct
hc= *_i32(a,uint32(d)+92)
cG=cE+cD^cu
hd= *_i32(a,uint32(d)+88)
cH=cG^hd
aj=cF^hc^cH
he= *_i32(a,uint32(int32(uint32(aj)>>(uint(e)%32))&b)+uint32(_consts[118]))
hf= *_i32(a,uint32(aj&f<<(uint(g)%32))+uint32(_consts[119]))
hg= *_i32(a,uint32(int32(uint32(aj)>>(uint(h)%32))&b)+uint32(_consts[120]))
hh= *_i32(a,uint32(int32(uint32(aj)>>(uint(i)%32))&b)+uint32(_consts[121]))
cI=he^hf^hg^hh
ak=cI+cH
hi= *_i32(a,uint32(int32(uint32(ak)>>(uint(e)%32))&b)+uint32(_consts[118]))
hj= *_i32(a,uint32(ak&f<<(uint(g)%32))+uint32(_consts[119]))
hk= *_i32(a,uint32(int32(uint32(ak)>>(uint(h)%32))&b)+uint32(_consts[120]))
hl= *_i32(a,uint32(int32(uint32(ak)>>(uint(i)%32))&b)+uint32(_consts[121]))
cJ=hi^hj^hk^hl
al=cJ+cI
hm= *_i32(a,uint32(int32(uint32(al)>>(uint(e)%32))&b)+uint32(_consts[118]))
hn= *_i32(a,uint32(al&f<<(uint(g)%32))+uint32(_consts[119]))
ho= *_i32(a,uint32(int32(uint32(al)>>(uint(h)%32))&b)+uint32(_consts[120]))
hp= *_i32(a,uint32(int32(uint32(al)>>(uint(i)%32))&b)+uint32(_consts[121]))
cK=hm^hn^ho^hp
cL=cK^cz
hq= *_i32(a,uint32(d)+100)
cM=cK+cJ^cA
hr= *_i32(a,uint32(d)+96)
cN=cM^hr
am=cL^hq^cN
hs= *_i32(a,uint32(int32(uint32(am)>>(uint(e)%32))&b)+uint32(_consts[118]))
ht= *_i32(a,uint32(am&f<<(uint(g)%32))+uint32(_consts[119]))
hu= *_i32(a,uint32(int32(uint32(am)>>(uint(h)%32))&b)+uint32(_consts[120]))
hv= *_i32(a,uint32(int32(uint32(am)>>(uint(i)%32))&b)+uint32(_consts[121]))
cO=hs^ht^hu^hv
an=cO+cN
hw= *_i32(a,uint32(int32(uint32(an)>>(uint(e)%32))&b)+uint32(_consts[118]))
hx= *_i32(a,uint32(an&f<<(uint(g)%32))+uint32(_consts[119]))
hy= *_i32(a,uint32(int32(uint32(an)>>(uint(h)%32))&b)+uint32(_consts[120]))
hz= *_i32(a,uint32(int32(uint32(an)>>(uint(i)%32))&b)+uint32(_consts[121]))
cP=hw^hx^hy^hz
ao=cP+cO
hA= *_i32(a,uint32(int32(uint32(ao)>>(uint(e)%32))&b)+uint32(_consts[118]))
hB= *_i32(a,uint32(ao&f<<(uint(g)%32))+uint32(_consts[119]))
hC= *_i32(a,uint32(int32(uint32(ao)>>(uint(h)%32))&b)+uint32(_consts[120]))
hD= *_i32(a,uint32(int32(uint32(ao)>>(uint(i)%32))&b)+uint32(_consts[121]))
cQ=hA^hB^hC^hD
cR=cQ^cF
hE= *_i32(a,uint32(d)+108)
cS=cQ+cP^cG
hF= *_i32(a,uint32(d)+104)
cT=cS^hF
ap=cR^hE^cT
hG= *_i32(a,uint32(int32(uint32(ap)>>(uint(e)%32))&b)+uint32(_consts[118]))
hH= *_i32(a,uint32(ap&f<<(uint(g)%32))+uint32(_consts[119]))
hI= *_i32(a,uint32(int32(uint32(ap)>>(uint(h)%32))&b)+uint32(_consts[120]))
hJ= *_i32(a,uint32(int32(uint32(ap)>>(uint(i)%32))&b)+uint32(_consts[121]))
cU=hG^hH^hI^hJ
aq=cU+cT
hK= *_i32(a,uint32(int32(uint32(aq)>>(uint(e)%32))&b)+uint32(_consts[118]))
hL= *_i32(a,uint32(aq&f<<(uint(g)%32))+uint32(_consts[119]))
hM= *_i32(a,uint32(int32(uint32(aq)>>(uint(h)%32))&b)+uint32(_consts[120]))
hN= *_i32(a,uint32(int32(uint32(aq)>>(uint(i)%32))&b)+uint32(_consts[121]))
cV=hK^hL^hM^hN
ar=cV+cU
hO= *_i32(a,uint32(int32(uint32(ar)>>(uint(e)%32))&b)+uint32(_consts[118]))
hP= *_i32(a,uint32(ar&f<<(uint(g)%32))+uint32(_consts[119]))
hQ= *_i32(a,uint32(int32(uint32(ar)>>(uint(h)%32))&b)+uint32(_consts[120]))
hR= *_i32(a,uint32(int32(uint32(ar)>>(uint(i)%32))&b)+uint32(_consts[121]))
cW=hO^hP^hQ^hR
cX=cW^cL
hS= *_i32(a,uint32(d)+116)
cY=cW+cV^cM
hT= *_i32(a,uint32(d)+112)
cZ=cY^hT
as=cX^hS^cZ
hU= *_i32(a,uint32(int32(uint32(as)>>(uint(e)%32))&b)+uint32(_consts[118]))
hV= *_i32(a,uint32(as&f<<(uint(g)%32))+uint32(_consts[119]))
hW= *_i32(a,uint32(int32(uint32(as)>>(uint(h)%32))&b)+uint32(_consts[120]))
hX= *_i32(a,uint32(int32(uint32(as)>>(uint(i)%32))&b)+uint32(_consts[121]))
c0=hU^hV^hW^hX
at=c0+cZ
hY= *_i32(a,uint32(int32(uint32(at)>>(uint(e)%32))&b)+uint32(_consts[118]))
hZ= *_i32(a,uint32(at&f<<(uint(g)%32))+uint32(_consts[119]))
h0= *_i32(a,uint32(int32(uint32(at)>>(uint(h)%32))&b)+uint32(_consts[120]))
h1= *_i32(a,uint32(int32(uint32(at)>>(uint(i)%32))&b)+uint32(_consts[121]))
c1=hY^hZ^h0^h1
au=c1+c0
h2= *_i32(a,uint32(int32(uint32(au)>>(uint(e)%32))&b)+uint32(_consts[118]))
h3= *_i32(a,uint32(au&f<<(uint(g)%32))+uint32(_consts[119]))
h4= *_i32(a,uint32(int32(uint32(au)>>(uint(h)%32))&b)+uint32(_consts[120]))
h5= *_i32(a,uint32(int32(uint32(au)>>(uint(i)%32))&b)+uint32(_consts[121]))
c2=h2^h3^h4^h5
v=c2^cR
*_u8(a,uint32(p)+15)=uint8(v)
h6=int32(uint32(v)>>(uint(q)%32))
*_u8(a,uint32(p)+14)=uint8(h6)
h7=int32(uint32(v)>>(uint(t)%32))
*_u8(a,uint32(p)+13)=uint8(h7)
av=24
h8=int32(uint32(v)>>(uint(av)%32))
*_u8(a,uint32(p)+12)=uint8(h8)
w=c1+c2^cS
*_u8(a,uint32(p)+11)=uint8(w)
h9=int32(uint32(w)>>(uint(q)%32))
*_u8(a,uint32(p)+10)=uint8(h9)
ia=int32(uint32(w)>>(uint(t)%32))
*_u8(a,uint32(p)+9)=uint8(ia)
ib=int32(uint32(w)>>(uint(av)%32))
*_u8(a,uint32(p)+8)=uint8(ib)
c3=w^eF
aw=c3^(v^eG)
ic= *_i32(a,uint32(int32(uint32(aw)>>(uint(e)%32))&b)+uint32(_consts[118]))
id= *_i32(a,uint32(aw&f<<(uint(g)%32))+uint32(_consts[119]))
ie= *_i32(a,uint32(int32(uint32(aw)>>(uint(h)%32))&b)+uint32(_consts[120]))
ig= *_i32(a,uint32(int32(uint32(aw)>>(uint(i)%32))&b)+uint32(_consts[121]))
c4=ic^id^ie^ig
ax=c4+c3
ih= *_i32(a,uint32(int32(uint32(ax)>>(uint(e)%32))&b)+uint32(_consts[118]))
ii= *_i32(a,uint32(ax&f<<(uint(g)%32))+uint32(_consts[119]))
ij= *_i32(a,uint32(int32(uint32(ax)>>(uint(h)%32))&b)+uint32(_consts[120]))
ik= *_i32(a,uint32(int32(uint32(ax)>>(uint(i)%32))&b)+uint32(_consts[121]))
c5=ih^ii^ij^ik
ay=c5+c4
il= *_i32(a,uint32(int32(uint32(ay)>>(uint(e)%32))&b)+uint32(_consts[118]))
im= *_i32(a,uint32(ay&f<<(uint(g)%32))+uint32(_consts[119]))
in= *_i32(a,uint32(int32(uint32(ay)>>(uint(h)%32))&b)+uint32(_consts[120]))
io= *_i32(a,uint32(int32(uint32(ay)>>(uint(i)%32))&b)+uint32(_consts[121]))
c6=il^im^in^io
az=c6^cX
*_u8(a,uint32(p)+7)=uint8(az)
ip=int32(uint32(az)>>(uint(q)%32))
*_u8(a,uint32(p)+6)=uint8(ip)
iq=int32(uint32(az)>>(uint(t)%32))
*_u8(a,uint32(p)+5)=uint8(iq)
ir=int32(uint32(az)>>(uint(av)%32))
*_u8(a,uint32(p)+4)=uint8(ir)
aA=c5+c6^cY
*_u8(a,uint32(p)+3)=uint8(aA)
is=int32(uint32(aA)>>(uint(q)%32))
*_u8(a,uint32(p)+2)=uint8(is)
it=int32(uint32(aA)>>(uint(t)%32))
*_u8(a,uint32(p)+1)=uint8(it)
iu=int32(uint32(aA)>>(uint(av)%32))
*_u8(a,uint32(p))=uint8(iu)
}else{iv= *_i32(a,uint32(d))
iw= *_i32(a,uint32(d)+4)
bw= *_i32(a,uint32(s)+8)
u=16
aB= -16711936
r=8
c7=int32(uint32((bw^base.I32_rotr(bw,u))&aB)>>(uint(r)%32))^base.I32_rotr(bw,r)
ix= *_i32(a,uint32(d)+120)
c8=c7^ix
iy= *_i32(a,uint32(d)+124)
bx= *_i32(a,uint32(s)+12)
c9=int32(uint32((bx^base.I32_rotr(bx,u))&aB)>>(uint(r)%32))^base.I32_rotr(bx,r)
aC=c8^iy^c9
j=6
c=1020
iz= *_i32(a,uint32(int32(uint32(aC)>>(uint(j)%32))&c)+uint32(_consts[118]))
k=255
l=2
iA= *_i32(a,uint32(aC&k<<(uint(l)%32))+uint32(_consts[119]))
n=14
iB= *_i32(a,uint32(int32(uint32(aC)>>(uint(n)%32))&c)+uint32(_consts[120]))
o=22
iC= *_i32(a,uint32(int32(uint32(aC)>>(uint(o)%32))&c)+uint32(_consts[121]))
da=iz^iA^iB^iC
aD=da+c8
iD= *_i32(a,uint32(int32(uint32(aD)>>(uint(j)%32))&c)+uint32(_consts[118]))
iE= *_i32(a,uint32(aD&k<<(uint(l)%32))+uint32(_consts[119]))
iF= *_i32(a,uint32(int32(uint32(aD)>>(uint(n)%32))&c)+uint32(_consts[120]))
iG= *_i32(a,uint32(int32(uint32(aD)>>(uint(o)%32))&c)+uint32(_consts[121]))
db=iD^iE^iF^iG
aE=db+da
iH= *_i32(a,uint32(int32(uint32(aE)>>(uint(j)%32))&c)+uint32(_consts[118]))
iI= *_i32(a,uint32(aE&k<<(uint(l)%32))+uint32(_consts[119]))
iJ= *_i32(a,uint32(int32(uint32(aE)>>(uint(n)%32))&c)+uint32(_consts[120]))
iK= *_i32(a,uint32(int32(uint32(aE)>>(uint(o)%32))&c)+uint32(_consts[121]))
dc=iH^iI^iJ^iK
by= *_i32(a,uint32(s)+4)
dd=dc^(int32(uint32((by^base.I32_rotr(by,u))&aB)>>(uint(r)%32))^base.I32_rotr(by,r))
iL= *_i32(a,uint32(d)+116)
bz= *_i32(a,uint32(s))
de=dc+db^(int32(uint32((bz^base.I32_rotr(bz,u))&aB)>>(uint(r)%32))^base.I32_rotr(bz,r))
iM= *_i32(a,uint32(d)+112)
df=de^iM
aF=dd^iL^df
iN= *_i32(a,uint32(int32(uint32(aF)>>(uint(j)%32))&c)+uint32(_consts[118]))
iO= *_i32(a,uint32(aF&k<<(uint(l)%32))+uint32(_consts[119]))
iP= *_i32(a,uint32(int32(uint32(aF)>>(uint(n)%32))&c)+uint32(_consts[120]))
iQ= *_i32(a,uint32(int32(uint32(aF)>>(uint(o)%32))&c)+uint32(_consts[121]))
dg=iN^iO^iP^iQ
aG=dg+df
iR= *_i32(a,uint32(int32(uint32(aG)>>(uint(j)%32))&c)+uint32(_consts[118]))
iS= *_i32(a,uint32(aG&k<<(uint(l)%32))+uint32(_consts[119]))
iT= *_i32(a,uint32(int32(uint32(aG)>>(uint(n)%32))&c)+uint32(_consts[120]))
iU= *_i32(a,uint32(int32(uint32(aG)>>(uint(o)%32))&c)+uint32(_consts[121]))
dh=iR^iS^iT^iU
aH=dh+dg
iV= *_i32(a,uint32(int32(uint32(aH)>>(uint(j)%32))&c)+uint32(_consts[118]))
iW= *_i32(a,uint32(aH&k<<(uint(l)%32))+uint32(_consts[119]))
iX= *_i32(a,uint32(int32(uint32(aH)>>(uint(n)%32))&c)+uint32(_consts[120]))
iY= *_i32(a,uint32(int32(uint32(aH)>>(uint(o)%32))&c)+uint32(_consts[121]))
di=iV^iW^iX^iY
dj=di^c9
iZ= *_i32(a,uint32(d)+108)
dk=di+dh^c7
i0= *_i32(a,uint32(d)+104)
dl=dk^i0
aI=dj^iZ^dl
i1= *_i32(a,uint32(int32(uint32(aI)>>(uint(j)%32))&c)+uint32(_consts[118]))
i2= *_i32(a,uint32(aI&k<<(uint(l)%32))+uint32(_consts[119]))
i3= *_i32(a,uint32(int32(uint32(aI)>>(uint(n)%32))&c)+uint32(_consts[120]))
i4= *_i32(a,uint32(int32(uint32(aI)>>(uint(o)%32))&c)+uint32(_consts[121]))
dm=i1^i2^i3^i4
aJ=dm+dl
i5= *_i32(a,uint32(int32(uint32(aJ)>>(uint(j)%32))&c)+uint32(_consts[118]))
i6= *_i32(a,uint32(aJ&k<<(uint(l)%32))+uint32(_consts[119]))
i7= *_i32(a,uint32(int32(uint32(aJ)>>(uint(n)%32))&c)+uint32(_consts[120]))
i8= *_i32(a,uint32(int32(uint32(aJ)>>(uint(o)%32))&c)+uint32(_consts[121]))
dn=i5^i6^i7^i8
aK=dn+dm
i9= *_i32(a,uint32(int32(uint32(aK)>>(uint(j)%32))&c)+uint32(_consts[118]))
ja= *_i32(a,uint32(aK&k<<(uint(l)%32))+uint32(_consts[119]))
jb= *_i32(a,uint32(int32(uint32(aK)>>(uint(n)%32))&c)+uint32(_consts[120]))
jc= *_i32(a,uint32(int32(uint32(aK)>>(uint(o)%32))&c)+uint32(_consts[121]))
do=i9^ja^jb^jc
dp=do^dd
jd= *_i32(a,uint32(d)+100)
dq=do+dn^de
je= *_i32(a,uint32(d)+96)
dr=dq^je
aL=dp^jd^dr
jf= *_i32(a,uint32(int32(uint32(aL)>>(uint(j)%32))&c)+uint32(_consts[118]))
jg= *_i32(a,uint32(aL&k<<(uint(l)%32))+uint32(_consts[119]))
jh= *_i32(a,uint32(int32(uint32(aL)>>(uint(n)%32))&c)+uint32(_consts[120]))
ji= *_i32(a,uint32(int32(uint32(aL)>>(uint(o)%32))&c)+uint32(_consts[121]))
ds=jf^jg^jh^ji
aM=ds+dr
jj= *_i32(a,uint32(int32(uint32(aM)>>(uint(j)%32))&c)+uint32(_consts[118]))
jk= *_i32(a,uint32(aM&k<<(uint(l)%32))+uint32(_consts[119]))
jl= *_i32(a,uint32(int32(uint32(aM)>>(uint(n)%32))&c)+uint32(_consts[120]))
jm= *_i32(a,uint32(int32(uint32(aM)>>(uint(o)%32))&c)+uint32(_consts[121]))
dt=jj^jk^jl^jm
aN=dt+ds
jn= *_i32(a,uint32(int32(uint32(aN)>>(uint(j)%32))&c)+uint32(_consts[118]))
jo= *_i32(a,uint32(aN&k<<(uint(l)%32))+uint32(_consts[119]))
jp= *_i32(a,uint32(int32(uint32(aN)>>(uint(n)%32))&c)+uint32(_consts[120]))
jq= *_i32(a,uint32(int32(uint32(aN)>>(uint(o)%32))&c)+uint32(_consts[121]))
du=jn^jo^jp^jq
dv=du^dj
jr= *_i32(a,uint32(d)+92)
dw=du+dt^dk
js= *_i32(a,uint32(d)+88)
dx=dw^js
aO=dv^jr^dx
jt= *_i32(a,uint32(int32(uint32(aO)>>(uint(j)%32))&c)+uint32(_consts[118]))
ju= *_i32(a,uint32(aO&k<<(uint(l)%32))+uint32(_consts[119]))
jv= *_i32(a,uint32(int32(uint32(aO)>>(uint(n)%32))&c)+uint32(_consts[120]))
jw= *_i32(a,uint32(int32(uint32(aO)>>(uint(o)%32))&c)+uint32(_consts[121]))
dy=jt^ju^jv^jw
aP=dy+dx
jx= *_i32(a,uint32(int32(uint32(aP)>>(uint(j)%32))&c)+uint32(_consts[118]))
jy= *_i32(a,uint32(aP&k<<(uint(l)%32))+uint32(_consts[119]))
jz= *_i32(a,uint32(int32(uint32(aP)>>(uint(n)%32))&c)+uint32(_consts[120]))
jA= *_i32(a,uint32(int32(uint32(aP)>>(uint(o)%32))&c)+uint32(_consts[121]))
dz=jx^jy^jz^jA
aQ=dz+dy
jB= *_i32(a,uint32(int32(uint32(aQ)>>(uint(j)%32))&c)+uint32(_consts[118]))
jC= *_i32(a,uint32(aQ&k<<(uint(l)%32))+uint32(_consts[119]))
jD= *_i32(a,uint32(int32(uint32(aQ)>>(uint(n)%32))&c)+uint32(_consts[120]))
jE= *_i32(a,uint32(int32(uint32(aQ)>>(uint(o)%32))&c)+uint32(_consts[121]))
dA=jB^jC^jD^jE
dB=dA^dp
jF= *_i32(a,uint32(d)+84)
dC=dA+dz^dq
jG= *_i32(a,uint32(d)+80)
dD=dC^jG
aR=dB^jF^dD
jH= *_i32(a,uint32(int32(uint32(aR)>>(uint(j)%32))&c)+uint32(_consts[118]))
jI= *_i32(a,uint32(aR&k<<(uint(l)%32))+uint32(_consts[119]))
jJ= *_i32(a,uint32(int32(uint32(aR)>>(uint(n)%32))&c)+uint32(_consts[120]))
jK= *_i32(a,uint32(int32(uint32(aR)>>(uint(o)%32))&c)+uint32(_consts[121]))
dE=jH^jI^jJ^jK
aS=dE+dD
jL= *_i32(a,uint32(int32(uint32(aS)>>(uint(j)%32))&c)+uint32(_consts[118]))
jM= *_i32(a,uint32(aS&k<<(uint(l)%32))+uint32(_consts[119]))
jN= *_i32(a,uint32(int32(uint32(aS)>>(uint(n)%32))&c)+uint32(_consts[120]))
jO= *_i32(a,uint32(int32(uint32(aS)>>(uint(o)%32))&c)+uint32(_consts[121]))
dF=jL^jM^jN^jO
aT=dF+dE
jP= *_i32(a,uint32(int32(uint32(aT)>>(uint(j)%32))&c)+uint32(_consts[118]))
jQ= *_i32(a,uint32(aT&k<<(uint(l)%32))+uint32(_consts[119]))
jR= *_i32(a,uint32(int32(uint32(aT)>>(uint(n)%32))&c)+uint32(_consts[120]))
jS= *_i32(a,uint32(int32(uint32(aT)>>(uint(o)%32))&c)+uint32(_consts[121]))
dG=jP^jQ^jR^jS
dH=dG^dv
jT= *_i32(a,uint32(d)+76)
dI=dG+dF^dw
jU= *_i32(a,uint32(d)+72)
dJ=dI^jU
aU=dH^jT^dJ
jV= *_i32(a,uint32(int32(uint32(aU)>>(uint(j)%32))&c)+uint32(_consts[118]))
jW= *_i32(a,uint32(aU&k<<(uint(l)%32))+uint32(_consts[119]))
jX= *_i32(a,uint32(int32(uint32(aU)>>(uint(n)%32))&c)+uint32(_consts[120]))
jY= *_i32(a,uint32(int32(uint32(aU)>>(uint(o)%32))&c)+uint32(_consts[121]))
dK=jV^jW^jX^jY
aV=dK+dJ
jZ= *_i32(a,uint32(int32(uint32(aV)>>(uint(j)%32))&c)+uint32(_consts[118]))
j0= *_i32(a,uint32(aV&k<<(uint(l)%32))+uint32(_consts[119]))
j1= *_i32(a,uint32(int32(uint32(aV)>>(uint(n)%32))&c)+uint32(_consts[120]))
j2= *_i32(a,uint32(int32(uint32(aV)>>(uint(o)%32))&c)+uint32(_consts[121]))
dL=jZ^j0^j1^j2
aW=dL+dK
j3= *_i32(a,uint32(int32(uint32(aW)>>(uint(j)%32))&c)+uint32(_consts[118]))
j4= *_i32(a,uint32(aW&k<<(uint(l)%32))+uint32(_consts[119]))
j5= *_i32(a,uint32(int32(uint32(aW)>>(uint(n)%32))&c)+uint32(_consts[120]))
j6= *_i32(a,uint32(int32(uint32(aW)>>(uint(o)%32))&c)+uint32(_consts[121]))
dM=j3^j4^j5^j6
dN=dM^dB
j7= *_i32(a,uint32(d)+68)
dO=dM+dL^dC
j8= *_i32(a,uint32(d)+64)
dP=dO^j8
aX=dN^j7^dP
j9= *_i32(a,uint32(int32(uint32(aX)>>(uint(j)%32))&c)+uint32(_consts[118]))
ka= *_i32(a,uint32(aX&k<<(uint(l)%32))+uint32(_consts[119]))
kb= *_i32(a,uint32(int32(uint32(aX)>>(uint(n)%32))&c)+uint32(_consts[120]))
kc= *_i32(a,uint32(int32(uint32(aX)>>(uint(o)%32))&c)+uint32(_consts[121]))
dQ=j9^ka^kb^kc
aY=dQ+dP
kd= *_i32(a,uint32(int32(uint32(aY)>>(uint(j)%32))&c)+uint32(_consts[118]))
ke= *_i32(a,uint32(aY&k<<(uint(l)%32))+uint32(_consts[119]))
kf= *_i32(a,uint32(int32(uint32(aY)>>(uint(n)%32))&c)+uint32(_consts[120]))
kg= *_i32(a,uint32(int32(uint32(aY)>>(uint(o)%32))&c)+uint32(_consts[121]))
dR=kd^ke^kf^kg
aZ=dR+dQ
kh= *_i32(a,uint32(int32(uint32(aZ)>>(uint(j)%32))&c)+uint32(_consts[118]))
ki= *_i32(a,uint32(aZ&k<<(uint(l)%32))+uint32(_consts[119]))
kj= *_i32(a,uint32(int32(uint32(aZ)>>(uint(n)%32))&c)+uint32(_consts[120]))
kk= *_i32(a,uint32(int32(uint32(aZ)>>(uint(o)%32))&c)+uint32(_consts[121]))
dS=kh^ki^kj^kk
dT=dS^dH
kl= *_i32(a,uint32(d)+60)
dU=dS+dR^dI
km= *_i32(a,uint32(d)+56)
dV=dU^km
a0=dT^kl^dV
kn= *_i32(a,uint32(int32(uint32(a0)>>(uint(j)%32))&c)+uint32(_consts[118]))
ko= *_i32(a,uint32(a0&k<<(uint(l)%32))+uint32(_consts[119]))
kp= *_i32(a,uint32(int32(uint32(a0)>>(uint(n)%32))&c)+uint32(_consts[120]))
kq= *_i32(a,uint32(int32(uint32(a0)>>(uint(o)%32))&c)+uint32(_consts[121]))
dW=kn^ko^kp^kq
a1=dW+dV
kr= *_i32(a,uint32(int32(uint32(a1)>>(uint(j)%32))&c)+uint32(_consts[118]))
ks= *_i32(a,uint32(a1&k<<(uint(l)%32))+uint32(_consts[119]))
kt= *_i32(a,uint32(int32(uint32(a1)>>(uint(n)%32))&c)+uint32(_consts[120]))
ku= *_i32(a,uint32(int32(uint32(a1)>>(uint(o)%32))&c)+uint32(_consts[121]))
dX=kr^ks^kt^ku
a2=dX+dW
kv= *_i32(a,uint32(int32(uint32(a2)>>(uint(j)%32))&c)+uint32(_consts[118]))
kw= *_i32(a,uint32(a2&k<<(uint(l)%32))+uint32(_consts[119]))
kx= *_i32(a,uint32(int32(uint32(a2)>>(uint(n)%32))&c)+uint32(_consts[120]))
ky= *_i32(a,uint32(int32(uint32(a2)>>(uint(o)%32))&c)+uint32(_consts[121]))
dY=kv^kw^kx^ky
dZ=dY^dN
kz= *_i32(a,uint32(d)+52)
d0=dY+dX^dO
kA= *_i32(a,uint32(d)+48)
d1=d0^kA
a3=dZ^kz^d1
kB= *_i32(a,uint32(int32(uint32(a3)>>(uint(j)%32))&c)+uint32(_consts[118]))
kC= *_i32(a,uint32(a3&k<<(uint(l)%32))+uint32(_consts[119]))
kD= *_i32(a,uint32(int32(uint32(a3)>>(uint(n)%32))&c)+uint32(_consts[120]))
kE= *_i32(a,uint32(int32(uint32(a3)>>(uint(o)%32))&c)+uint32(_consts[121]))
d2=kB^kC^kD^kE
a4=d2+d1
kF= *_i32(a,uint32(int32(uint32(a4)>>(uint(j)%32))&c)+uint32(_consts[118]))
kG= *_i32(a,uint32(a4&k<<(uint(l)%32))+uint32(_consts[119]))
kH= *_i32(a,uint32(int32(uint32(a4)>>(uint(n)%32))&c)+uint32(_consts[120]))
kI= *_i32(a,uint32(int32(uint32(a4)>>(uint(o)%32))&c)+uint32(_consts[121]))
d3=kF^kG^kH^kI
a5=d3+d2
kJ= *_i32(a,uint32(int32(uint32(a5)>>(uint(j)%32))&c)+uint32(_consts[118]))
kK= *_i32(a,uint32(a5&k<<(uint(l)%32))+uint32(_consts[119]))
kL= *_i32(a,uint32(int32(uint32(a5)>>(uint(n)%32))&c)+uint32(_consts[120]))
kM= *_i32(a,uint32(int32(uint32(a5)>>(uint(o)%32))&c)+uint32(_consts[121]))
d4=kJ^kK^kL^kM
d5=d4^dT
kN= *_i32(a,uint32(d)+44)
d6=d4+d3^dU
kO= *_i32(a,uint32(d)+40)
d7=d6^kO
a6=d5^kN^d7
kP= *_i32(a,uint32(int32(uint32(a6)>>(uint(j)%32))&c)+uint32(_consts[118]))
kQ= *_i32(a,uint32(a6&k<<(uint(l)%32))+uint32(_consts[119]))
kR= *_i32(a,uint32(int32(uint32(a6)>>(uint(n)%32))&c)+uint32(_consts[120]))
kS= *_i32(a,uint32(int32(uint32(a6)>>(uint(o)%32))&c)+uint32(_consts[121]))
d8=kP^kQ^kR^kS
a7=d8+d7
kT= *_i32(a,uint32(int32(uint32(a7)>>(uint(j)%32))&c)+uint32(_consts[118]))
kU= *_i32(a,uint32(a7&k<<(uint(l)%32))+uint32(_consts[119]))
kV= *_i32(a,uint32(int32(uint32(a7)>>(uint(n)%32))&c)+uint32(_consts[120]))
kW= *_i32(a,uint32(int32(uint32(a7)>>(uint(o)%32))&c)+uint32(_consts[121]))
d9=kT^kU^kV^kW
a8=d9+d8
kX= *_i32(a,uint32(int32(uint32(a8)>>(uint(j)%32))&c)+uint32(_consts[118]))
kY= *_i32(a,uint32(a8&k<<(uint(l)%32))+uint32(_consts[119]))
kZ= *_i32(a,uint32(int32(uint32(a8)>>(uint(n)%32))&c)+uint32(_consts[120]))
k0= *_i32(a,uint32(int32(uint32(a8)>>(uint(o)%32))&c)+uint32(_consts[121]))
ea=kX^kY^kZ^k0
eb=ea^dZ
k1= *_i32(a,uint32(d)+36)
ec=ea+d9^d0
k2= *_i32(a,uint32(d)+32)
ed=ec^k2
a9=eb^k1^ed
k3= *_i32(a,uint32(int32(uint32(a9)>>(uint(j)%32))&c)+uint32(_consts[118]))
k4= *_i32(a,uint32(a9&k<<(uint(l)%32))+uint32(_consts[119]))
k5= *_i32(a,uint32(int32(uint32(a9)>>(uint(n)%32))&c)+uint32(_consts[120]))
k6= *_i32(a,uint32(int32(uint32(a9)>>(uint(o)%32))&c)+uint32(_consts[121]))
ee=k3^k4^k5^k6
ba=ee+ed
k7= *_i32(a,uint32(int32(uint32(ba)>>(uint(j)%32))&c)+uint32(_consts[118]))
k8= *_i32(a,uint32(ba&k<<(uint(l)%32))+uint32(_consts[119]))
k9= *_i32(a,uint32(int32(uint32(ba)>>(uint(n)%32))&c)+uint32(_consts[120]))
la= *_i32(a,uint32(int32(uint32(ba)>>(uint(o)%32))&c)+uint32(_consts[121]))
ef=k7^k8^k9^la
bb=ef+ee
lb= *_i32(a,uint32(int32(uint32(bb)>>(uint(j)%32))&c)+uint32(_consts[118]))
lc= *_i32(a,uint32(bb&k<<(uint(l)%32))+uint32(_consts[119]))
ld= *_i32(a,uint32(int32(uint32(bb)>>(uint(n)%32))&c)+uint32(_consts[120]))
le= *_i32(a,uint32(int32(uint32(bb)>>(uint(o)%32))&c)+uint32(_consts[121]))
eg=lb^lc^ld^le
eh=eg^d5
lf= *_i32(a,uint32(d)+28)
ei=eg+ef^d6
lg= *_i32(a,uint32(d)+24)
ej=ei^lg
bc=eh^lf^ej
lh= *_i32(a,uint32(int32(uint32(bc)>>(uint(j)%32))&c)+uint32(_consts[118]))
li= *_i32(a,uint32(bc&k<<(uint(l)%32))+uint32(_consts[119]))
lj= *_i32(a,uint32(int32(uint32(bc)>>(uint(n)%32))&c)+uint32(_consts[120]))
lk= *_i32(a,uint32(int32(uint32(bc)>>(uint(o)%32))&c)+uint32(_consts[121]))
ek=lh^li^lj^lk
bd=ek+ej
ll= *_i32(a,uint32(int32(uint32(bd)>>(uint(j)%32))&c)+uint32(_consts[118]))
lm= *_i32(a,uint32(bd&k<<(uint(l)%32))+uint32(_consts[119]))
ln= *_i32(a,uint32(int32(uint32(bd)>>(uint(n)%32))&c)+uint32(_consts[120]))
lo= *_i32(a,uint32(int32(uint32(bd)>>(uint(o)%32))&c)+uint32(_consts[121]))
el=ll^lm^ln^lo
be=el+ek
lp= *_i32(a,uint32(int32(uint32(be)>>(uint(j)%32))&c)+uint32(_consts[118]))
lq= *_i32(a,uint32(be&k<<(uint(l)%32))+uint32(_consts[119]))
lr= *_i32(a,uint32(int32(uint32(be)>>(uint(n)%32))&c)+uint32(_consts[120]))
ls= *_i32(a,uint32(int32(uint32(be)>>(uint(o)%32))&c)+uint32(_consts[121]))
em=lp^lq^lr^ls
en=em^eb
lt= *_i32(a,uint32(d)+20)
eo=em+el^ec
lu= *_i32(a,uint32(d)+16)
ep=eo^lu
bf=en^lt^ep
lv= *_i32(a,uint32(int32(uint32(bf)>>(uint(j)%32))&c)+uint32(_consts[118]))
lw= *_i32(a,uint32(bf&k<<(uint(l)%32))+uint32(_consts[119]))
lx= *_i32(a,uint32(int32(uint32(bf)>>(uint(n)%32))&c)+uint32(_consts[120]))
ly= *_i32(a,uint32(int32(uint32(bf)>>(uint(o)%32))&c)+uint32(_consts[121]))
eq=lv^lw^lx^ly
bg=eq+ep
lz= *_i32(a,uint32(int32(uint32(bg)>>(uint(j)%32))&c)+uint32(_consts[118]))
lA= *_i32(a,uint32(bg&k<<(uint(l)%32))+uint32(_consts[119]))
lB= *_i32(a,uint32(int32(uint32(bg)>>(uint(n)%32))&c)+uint32(_consts[120]))
lC= *_i32(a,uint32(int32(uint32(bg)>>(uint(o)%32))&c)+uint32(_consts[121]))
er=lz^lA^lB^lC
bh=er+eq
lD= *_i32(a,uint32(int32(uint32(bh)>>(uint(j)%32))&c)+uint32(_consts[118]))
lE= *_i32(a,uint32(bh&k<<(uint(l)%32))+uint32(_consts[119]))
lF= *_i32(a,uint32(int32(uint32(bh)>>(uint(n)%32))&c)+uint32(_consts[120]))
lG= *_i32(a,uint32(int32(uint32(bh)>>(uint(o)%32))&c)+uint32(_consts[121]))
es=lD^lE^lF^lG
et=es^eh
lH= *_i32(a,uint32(d)+12)
eu=es+er^ei
lI= *_i32(a,uint32(d)+8)
ev=eu^lI
bi=et^lH^ev
lJ= *_i32(a,uint32(int32(uint32(bi)>>(uint(j)%32))&c)+uint32(_consts[118]))
lK= *_i32(a,uint32(bi&k<<(uint(l)%32))+uint32(_consts[119]))
lL= *_i32(a,uint32(int32(uint32(bi)>>(uint(n)%32))&c)+uint32(_consts[120]))
lM= *_i32(a,uint32(int32(uint32(bi)>>(uint(o)%32))&c)+uint32(_consts[121]))
ew=lJ^lK^lL^lM
bj=ew+ev
lN= *_i32(a,uint32(int32(uint32(bj)>>(uint(j)%32))&c)+uint32(_consts[118]))
lO= *_i32(a,uint32(bj&k<<(uint(l)%32))+uint32(_consts[119]))
lP= *_i32(a,uint32(int32(uint32(bj)>>(uint(n)%32))&c)+uint32(_consts[120]))
lQ= *_i32(a,uint32(int32(uint32(bj)>>(uint(o)%32))&c)+uint32(_consts[121]))
ex=lN^lO^lP^lQ
bk=ex+ew
lR= *_i32(a,uint32(int32(uint32(bk)>>(uint(j)%32))&c)+uint32(_consts[118]))
lS= *_i32(a,uint32(bk&k<<(uint(l)%32))+uint32(_consts[119]))
lT= *_i32(a,uint32(int32(uint32(bk)>>(uint(n)%32))&c)+uint32(_consts[120]))
lU= *_i32(a,uint32(int32(uint32(bk)>>(uint(o)%32))&c)+uint32(_consts[121]))
ey=lR^lS^lT^lU
x=ey^en
*_u8(a,uint32(p)+15)=uint8(x)
lV=int32(uint32(x)>>(uint(r)%32))
*_u8(a,uint32(p)+14)=uint8(lV)
lW=int32(uint32(x)>>(uint(u)%32))
*_u8(a,uint32(p)+13)=uint8(lW)
bl=24
lX=int32(uint32(x)>>(uint(bl)%32))
*_u8(a,uint32(p)+12)=uint8(lX)
y=ex+ey^eo
*_u8(a,uint32(p)+11)=uint8(y)
lY=int32(uint32(y)>>(uint(r)%32))
*_u8(a,uint32(p)+10)=uint8(lY)
lZ=int32(uint32(y)>>(uint(u)%32))
*_u8(a,uint32(p)+9)=uint8(lZ)
l4=int32(uint32(y)>>(uint(bl)%32))
*_u8(a,uint32(p)+8)=uint8(l4)
ez=y^iv
bm=ez^(x^iw)
l5= *_i32(a,uint32(int32(uint32(bm)>>(uint(j)%32))&c)+uint32(_consts[118]))
l6= *_i32(a,uint32(bm&k<<(uint(l)%32))+uint32(_consts[119]))
l7= *_i32(a,uint32(int32(uint32(bm)>>(uint(n)%32))&c)+uint32(_consts[120]))
l8= *_i32(a,uint32(int32(uint32(bm)>>(uint(o)%32))&c)+uint32(_consts[121]))
eA=l5^l6^l7^l8
bn=eA+ez
l9= *_i32(a,uint32(int32(uint32(bn)>>(uint(j)%32))&c)+uint32(_consts[118]))
ma= *_i32(a,uint32(bn&k<<(uint(l)%32))+uint32(_consts[119]))
mb= *_i32(a,uint32(int32(uint32(bn)>>(uint(n)%32))&c)+uint32(_consts[120]))
mc= *_i32(a,uint32(int32(uint32(bn)>>(uint(o)%32))&c)+uint32(_consts[121]))
eB=l9^ma^mb^mc
bo=eB+eA
md= *_i32(a,uint32(int32(uint32(bo)>>(uint(j)%32))&c)+uint32(_consts[118]))
me= *_i32(a,uint32(bo&k<<(uint(l)%32))+uint32(_consts[119]))
mf= *_i32(a,uint32(int32(uint32(bo)>>(uint(n)%32))&c)+uint32(_consts[120]))
mg= *_i32(a,uint32(int32(uint32(bo)>>(uint(o)%32))&c)+uint32(_consts[121]))
eC=md^me^mf^mg
bp=eC^et
*_u8(a,uint32(p)+7)=uint8(bp)
mh=int32(uint32(bp)>>(uint(r)%32))
*_u8(a,uint32(p)+6)=uint8(mh)
mi=int32(uint32(bp)>>(uint(u)%32))
*_u8(a,uint32(p)+5)=uint8(mi)
mj=int32(uint32(bp)>>(uint(bl)%32))
*_u8(a,uint32(p)+4)=uint8(mj)
bq=eB+eC^eu
*_u8(a,uint32(p)+3)=uint8(bq)
mk=int32(uint32(bq)>>(uint(r)%32))
*_u8(a,uint32(p)+2)=uint8(mk)
ml=int32(uint32(bq)>>(uint(u)%32))
*_u8(a,uint32(p)+1)=uint8(ml)
mm=int32(uint32(bq)>>(uint(bl)%32))
*_u8(a,uint32(p))=uint8(mm)
}
eD=z+br
if uint32(eD)<=uint32(l3-br){z=eD
continue
}
break
break
}
}else{}
return 1
}
func Fn22805(m*base.Module,l0 int32)int32{a:=m.M
var i,c,d,j,k,e,b,f,l,g,n,o,p,h int32
i=m.G0
c=i-32
m.G0=c
d=Fn18827(m,28,9130771,51)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d!=0{goto c
}
h=0
d:m.G0=c+32
return h
a:return 0
c: *_i32(a,uint32(d))=l0
if l0==0{goto e
}
k= *_i32(a,uint32(l0)+4)
e=k
f:b=c+12
f=9420218
l=Fn37997(m,f)
a=m.M
*_i32(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=8464842
g=d+20
n=Fn20070(m,g,c+12,0,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto g
}
b:h=d
goto d
e:e=0
goto f
g:Fn20067(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn22824(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,e,f,d,g,h,i,j int32
b= *_i32(a,uint32(l4))
if b!=0{goto b
}
c:return 1
b:c= *_i32(a,uint32(l1))
if uint32(l2)<uint32(c+b){goto d
}
if b!=0{goto e
}
f:i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(l4))
*_i32(a,uint32(l1))=i+j
*_i32(a,uint32(l4))=0
goto c
d:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9128040,70,9141870)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
d=0
Fn17930(m,57,786691,d,d)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
e:h= *_i32(a,uint32(l3))
base.MemoryCopy(m,l0+c,h,b)
goto f
}
func Fn22825(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,e,d,g,h,i,j,f int32
c=l3
a=l0+56
e=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
d=14-e&7
if uint32(d)<=uint32(l2){*(*int64)(unsafe.Add(b,uint32(a)+8))=0
*(*uint8)(unsafe.Add(b,uint32(a)+15))=uint8(c)
g=int32(uint32(c)>>8)
*(*uint8)(unsafe.Add(b,uint32(a)+14))=uint8(g)
h=int32(uint32(c)>>16)
*(*uint8)(unsafe.Add(b,uint32(a)+13))=uint8(h)
i=int32(uint32(c)>>24)
*(*uint8)(unsafe.Add(b,uint32(a)+12))=uint8(i)
j=e&191
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(j)
if d!=0{base.MemoryCopy(m,l0+57,l1,d)
}else{}
f=0
}else{f= -1
}
return base.B2i32(f==0)
}
func Fn22834(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,e,f,c,g,h,i,j,k,l,n,o,p,q,r,s int32
var b,t int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
c=0
g= *_i32(a,uint32(l0)+204)
h= *_i32(a,uint32(g)+8)
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{b=c
goto b
}
k= *_i32(a,uint32(l0)+204)
l= *_i32(a,uint32(k)+12)
n=m.T0[l].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l3,l4,l5)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{b=c
goto b
}
*_i32(a,uint32(l0)+12)=16
p= *_i32(a,uint32(l0)+204)
q= *_i32(a,uint32(p)+16)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,l0,l6)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=base.B2i32(r!=0)
b:t=m.G0
m.G0=t+32
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn22985(m*base.Module,l0 int32)int32{a:=m.M
var f,h,i,c int64
var d,j,k,g,b,l,n,o,p int32
var e float64
_=p
f=0
d=int32(*_u16(a,uint32(l0)+16))
if d&36!=0{h= *_i64(a,uint32(l0))
return base.I32_wrap_i64(h)
}
if d&8!=0{e= *_f64(a,uint32(l0))
if base.F64_lt(e,float64(-9.223372036854775e+18))!=0{return 0
}
if base.F64_gt(e,float64(9.223372036854775e+18))!=0{return-1
}
return base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
}
if d&18==0{c=f
}else{j= *_i32(a,uint32(l0)+8)
if j==0{c=f
}else{k=m.G0
g=16
b=k-g
m.G0=b
*_i64(a,uint32(b)+8)=0
l= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+12)
o=int32(*_u8(a,uint32(l0)+18))
p=Fn23037(m,l,b+8,n,o)
a=m.M
i= *_i64(a,uint32(b)+8)
m.G0=b+g
c=i
}
}
return base.I32_wrap_i64(c)
}
func Fn23056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,c,e,f,g,h,b,i,j int32
d=l1
c= *_i32(a,uint32(l0)+108)
e= *_i32(a,uint32(l0)+112)
if e<=c{f=Fn23044(m,l0,d,l2,l3,l4,l5)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return f
}
*_i32(a,uint32(l0)+108)=c+1
h= *_i32(a,uint32(l0)+104)
b=h+c*20
*_i32(a,uint32(b)+16)=l5
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l2
i=0
*_u16(a,uint32(b)+2)=uint16(i)
*_u8(a,uint32(b))=uint8(d)
j=253
*_u8(a,uint32(b)+1)=uint8(j)
return c
}
func Fn23170(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,b,c,d,l,e,n,o,f,g,h,p int32
i=m.G0
j=m.G4
if i-j<65536{goto a
}
k=m.G0
m.G0=k-32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+448)
if c==0{goto b
}
d= *_i32(a,uint32(b)+456)
if 0<=d{goto c
}
g=0
d:h=g
e:p=m.G0
m.G0=p+32
return h
a:base.Wasm_trap_unreachable()
for{}
b:h=0
goto e
c:l= *_i32(a,uint32(b)+452)
e=m.T0[c].(func(*base.Module,int32,int32)int32)(m,l,d)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
if e!=0{goto g
}
f= -1
h: *_i32(a,uint32(b)+456)=f
g=e
goto d
f:return 0
g:o= *_i32(a,uint32(b)+456)
f=o+1
goto h
}
func Fn23231(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p int32
_,_,_=d,j,l
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:f= *(*int32)(unsafe.Add(a,_consts[122]))
if f!=0{goto d
}
e:o= *(*int32)(unsafe.Add(a,_consts[124]))
m.T0[o].(func(*base.Module,int32))(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
b:c= *_i32(a,uint32(b)+4)
d=m.T0[c].(func(*base.Module,int32)int32)(m,l0)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0))=0
goto c
}
a:return
d:g= *(*int32)(unsafe.Add(a,_consts[123]))
h=m.T0[g].(func(*base.Module,int32)int32)(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=28166848
k= *(*int32)(unsafe.Add(a,_consts[125]))
*(*int32)(unsafe.Add(a,_consts[125]))=k-h
l=28166884
n= *(*int32)(unsafe.Add(a,_consts[126]))
*(*int32)(unsafe.Add(a,_consts[126]))=n-1
goto e
}
func Fn23316(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,r,s,d,b,f,g,h,l,t,u,v,e,c,i,j int32
var k,n,w,o,x,p int32
q=m.G0
r=m.G4
if q-r<65536{goto a
}
s=m.G0
d=s-16
m.G0=d
f=l0
h=l1
b=f
g=h
b:l= *_i32(a,uint32(b)+12)
if l!=0{goto c
}
*_i32(a,uint32(g))=b
d:p= *_i32(a,uint32(b)+8)
if p!=0{f=p
h=b+8
b=f
g=h
goto b
}
*_i32(a,uint32(l2))=b
m.G0=d+16
return
a:base.Wasm_trap_unreachable()
for{}
c:t=m.G0
u=m.G4
if t-u<65536{goto e
}
v=m.G0
e=v-16
m.G0=e
i=l
k=g
c=i
j=k
f:n= *_i32(a,uint32(c)+12)
if n!=0{goto g
}
*_i32(a,uint32(j))=c
h:o= *_i32(a,uint32(c)+8)
if o!=0{i=o
k=c+8
c=i
j=k
goto f
}
*_i32(a,uint32(d+12))=c
m.G0=e+16
x= *_i32(a,uint32(d)+12)
*_i32(a,uint32(x)+8)=b
goto d
e:base.Wasm_trap_unreachable()
for{}
g:Fn23316(m,n,j,e+12)
a=m.M
w= *_i32(a,uint32(e)+12)
*_i32(a,uint32(w)+8)=c
goto h
}
func Fn23396(m*base.Module,l0 int32)int32{d:=m.M
var f,a,b,c,e,g,h,i int32
f=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+1)))
a=1
b=7
c=9
e=15
g=int32(*(*uint8)(unsafe.Add(d,uint32(l0))))
h=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+2)))
i=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+3)))
return(int32(uint32(base.I32_extend8_s(f<<(uint(a)%32)))>>(uint(b)%32))&c+f)&e<<8|(int32(uint32(base.I32_extend8_s(g<<(uint(a)%32)))>>(uint(b)%32))&c+g)&e<<12|(int32(uint32(base.I32_extend8_s(h<<(uint(a)%32)))>>(uint(b)%32))&c+h)<<4&240|(int32(uint32(base.I32_extend8_s(i<<(uint(a)%32)))>>(uint(b)%32))&c+i)&e
}
func Fn23493(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,d,h,i,j,b,e,f int32
_=h
c= *_i32(a,uint32(l0)+108)
g= *_i32(a,uint32(l0)+112)
if g<=c{goto a
}
*_i32(a,uint32(l0)+108)=c+1
j= *_i32(a,uint32(l0)+104)
b=j+c*20
*_i32(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=70
b:e= *_i32(a,uint32(l0)+12)
f=0
*_i32(a,uint32(e)+32)=f
*_u8(a,uint32(e)+19)=uint8(f)
return
a:d=0
h=Fn23055(m,l0,70,l1,d,d)
a=m.M
i=m.ExcPending
if i==0{goto b
}
return
}
func Fn23501(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,d,b,i,e,j,c,k,f,g int32
h= *_i32(a,uint32(l0))
d= *_i32(a,uint32(h)+280)
if d==0{goto a
}
b=d
b:i= *_i32(a,uint32(b))
if l1==i{goto c
}
e= *_i32(a,uint32(b)+12)
if e!=0{b=e
goto b
}
d:j=int32(*_u8(a,uint32(l1)+7))
if j&3!=0{goto a
}
c=d
e:k= *_i32(a,uint32(c))
if l1+44==k{goto f
}
g= *_i32(a,uint32(c)+12)
if g!=0{c=g
goto e
}
a:return 0
c: *_i32(a,uint32(b))=0
goto d
f:f=0
*_i32(a,uint32(c))=f
return f
}
func Fn23573(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,i,d,j int32
e=m.G0
b=e-16
m.G0=b
f=int32(*_u8(a,uint32(l1)+5))
if f&2!=0{goto a
}
h=int32(*_u8(a,uint32(l1)))
c=(h+120)&255
if uint32(c)<=2{goto b
}
d=9248590
c: *_i32(a,uint32(b))=d
Fn22913(m,l0,8565386,b)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
e:m.G0=b+16
return
a:Fn22913(m,l0,8566552,0)
a=m.M
g=m.ExcPending
if g==0{goto e
}
d:return
b:i= *_i32(a,uint32(c<<2)+uint32(_consts[127]))
d=i
goto c
}
func Fn23702(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,i,p,q,r,s,t,u,b,v,d,w,j,e,k int32
var f,x,y,z,A,B,C,D,E,F,G,H,I,J,K,L int32
var N,l,O,g,P,Q,h,R,S,T,U,V,W,n int32
_,_=q,S
c= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(c)+16)
if o==0{goto b
}
i=int32(*_u8(a,uint32(l1)))
if base.B2i32(5<=uint32(i-54))&base.B2i32(i!=45)!=0{goto b
}
p= *_i32(a,uint32(l1)+12)
q=Fn23734(m,c,p,0)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
s= *_i32(a,uint32(c)+4)
t=int32(*_u8(a,uint32(s)))
if t!=0{n=1
goto j
}
u= *_i32(a,uint32(l1)+12)
b=u
a:v=int32(*_u8(a,uint32(b)))
d=v
k:switch d-139{case 0:goto l
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto d
case 29:goto m
case 31:goto n
case 33:goto o
case 38:goto e
case 39:goto p
default:}
if d==36{goto q
}
d:L=int32(*_u16(a,uint32(b)+5))
if L&1056!=0{goto r
}
if d==176{goto s
}
f:O=int32(*_u8(a,uint32(b)+1))
g=O
g:h=base.I32_extend8_s(g)
h:if h==66{goto b
}
R= *_i32(a,uint32(l1)+16)
S=Fn23734(m,c,R,0)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
b:U= *_i32(a,uint32(c)+16)
V=Fn23734(m,c,l1,U)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
n=V
j:return n
c:return 0
q:P= *_i32(a,uint32(b)+8)
Q=Fn23415(m,P,0)
a=m.M
h=base.I32_extend8_s(Q)
goto h
e:J= *_i32(a,uint32(b)+20)
K= *_i32(a,uint32(J+8))
b=K
goto a
o:I=int32(*_u8(a,uint32(b)+1))
if I!=88{goto d
}
goto e
p:D= *_i32(a,uint32(b)+12)
E= *_i32(a,uint32(D)+20)
F= *_i32(a,uint32(E)+20)
G=int32(*_i16(a,uint32(b)+32))
H= *_i32(a,uint32(F+G<<4+8))
b=H
goto a
l:A= *_i32(a,uint32(b)+20)
B= *_i32(a,uint32(A)+20)
C= *_i32(a,uint32(B+8))
b=C
goto a
i:k=68
f=int32(*_i16(a,uint32(b)+32))
if f<0{g=k
goto g
}
x=int32(*_i16(a,uint32(e)+34))
if x<=f{g=k
goto g
}
y= *_i32(a,uint32(e)+4)
z=int32(*_u8(a,uint32(y+f*12)+5))
h=base.I32_extend8_s(z)
goto h
n:j= *_i32(a,uint32(b)+44)
if j==0{goto d
}
e=j
goto i
m:w= *_i32(a,uint32(b)+44)
e=w
goto i
r:N= *_i32(a,uint32(b+12))
b=N
goto a
s:l=int32(*_u8(a,uint32(b)+2))
if l!=176{d=l
goto k
}
goto f
goto f
}
func Fn23750(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,j,k,e,l,f,g,n,o,d,h,p,i,q,b int32
c=0
j=int32(*_u8(a,uint32(l1)))
if j!=168{b=c
goto a
}
k= *_i32(a,uint32(l1)+28)
e= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(e)+4)
if k!=l{b=c
goto a
}
f= *_i32(a,uint32(e))
g=int32(*_u16(a,uint32(f)+52))
if g!=0{goto c
}
b:q=1
*_u16(a,uint32(l0)+20)=uint16(q)
b=2
a:return b
c:n= *_i32(a,uint32(f)+4)
o=int32(*_u16(a,uint32(l1)+32))
d=n
h=g
d:p=int32(*_u16(a,uint32(d)))
if o==p{b=c
goto a
}
i=h-1
if i!=0{d=d+2
h=i
goto d
}
goto b
goto b
}
func Fn23951(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,d,b,e,f,c,g,h,j,k,l int32
i= *_i32(a,uint32(l0)+20)
if i!=0{goto a
}
b:return
a:d= *_i32(a,uint32(l0)+28)
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b)+4)
f=d-e+2147418112
if uint32(l1)<uint32(f){goto c
}
c=f
d: *_i32(a,uint32(l0)+28)=c
g=e+(c-d)
*_i32(a,uint32(b)+4)=g
h=10
j=base.I32_div_u_s(c*9,h)
*_i32(a,uint32(l0)+32)=j
k= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+12)=g-k+h
Fn23952(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
goto b
c:c=l1
goto d
e:return
}
func Fn24155(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,c,f,h,i,d,g,j,k,l,n,o,p,b int32
e=25
if l1<0{b=e
goto a
}
c= *_i32(a,uint32(l0))
f= *_i32(a,uint32(c)+12)
h= *_i32(a,uint32(f)+16)
if h<=l1{b=e
goto a
}
i= *_i32(a,uint32(f)+36)
if i==1{goto c
}
g=Fn24007(m,l0,0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if g!=0{b=g
goto a
}
k= *_i32(a,uint32(c)+12)
l= *_i32(a,uint32(l0)+48)
n=Fn24008(m,k,l,l1,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(c)+12)
*_i64(a,uint32(p)+100)=0
b=n
a:return b
c:d=0
*_i32(a,uint32(l3))=d
*_i32(a,uint32(l2))=d
return d
b:return 0
}
func Fn24248(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,b,i,j,k,d,l,e,f,n,g,c int32
var o int64
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(l0)+32)
k= *_i32(a,uint32(l0)+36)
d=Fn24210(m,i,j,k,l4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d!=0{c=d
goto b
}
e= *_i32(a,uint32(l4))
if e==0{goto c
}
o= *_i64(a,uint32(l0)+32)
*_i32(a,uint32(b)+8)=e
*_i64(a,uint32(b))=o
f=Fn22877(m,8391970,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l4))=f
if f!=0{goto d
}
g=7
e:c=g
b:m.G0=b+16
return c
a:return 0
c:c=0
goto b
d:g=0
goto e
}
func Fn24286(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,e,f,h,d,i,g,k,j int32
if l1==0{goto a
}
c=l1
c:b= *_i32(a,uint32(l0))
if b==0{goto a
}
e= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(b)+8)
if e==f{g=0
goto b
}
h=e-f
if uint32(h)<uint32(c){goto d
}
d=c
e:i=d+f
*_i32(a,uint32(b)+8)=i
if i!=e{g=d
goto b
}
*_i64(a,uint32(b)+8)=0
g=d
b:Fn24284(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
j=c-g
if j!=0{c=j
goto c
}
a:return
d:d=h
goto e
f:return
}
func Fn24306(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var e,a,d,f,g,h,i,c int32
e=m.G0
a=e-16
m.G0=a
if l1!=0{goto c
}
d=0
d:if d==0{goto e
}
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
if l3==0{goto a
}
if l4==0{goto a
}
f=Fn24288(m,l2,l3,l4,16106,a+8,l5)
b=m.M
g=m.ExcPending
if g!=0{goto f
}
c=f
b:m.G0=a+16
return c
c:d=l0
goto d
e: *(*int32)(unsafe.Add(b,uint32(l5)))=0
c=43
goto b
a:h=Fn24287(m,l2,16106,a+8,l5)
b=m.M
i=m.ExcPending
if i==0{c=h
goto b
}
f:return 0
}
func Fn24329(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,h,i,j,e,b,k,f,l,n,o,p,c,q int32
d=0
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
if 1<uint32(l1){c=d
goto a
}
j= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(j+l1<<2)+192)
if e==0{c=d
goto a
}
b=e
c:k=int32(*_u8(a,uint32(b)+17))
if k&1==0{goto d
}
l= *_i32(a,uint32(b))
n= *_i32(a,uint32(l)+28)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,b,l0)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
c=o
a:q=m.G0
m.G0=q+32
return c
b:base.Wasm_trap_unreachable()
for{}
d:f= *_i32(a,uint32(b)+4)
if f!=0{b=f
goto c
}
c=d
goto a
e:return 0
}
func Fn24340(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,b,c,i,j,d,e,k int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
if uint32(l1)<=1{goto c
}
d=43
d:e=d
e:k=m.G0
m.G0=k+32
return e
b:base.Wasm_trap_unreachable()
for{}
c:if l0==0{goto a
}
b= *_i32(a,uint32(l0)+16)
if b==0{goto a
}
c= *_i32(a,uint32(b+l1<<2)+200)
if c==0{goto a
}
i=m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
e=i
goto e
a: *_i32(a,uint32(l4))=0
d=2
goto d
f:return 0
}
func Fn24506(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,b,s,c,t,u,B,v,C,d,e,k,l,n,w,D int32
var E,F,x,o,p,f,y,g,h,i,G,H,I,z,j,J int32
var q,A,K,L int32
r=0
b=Fn37997(m,l1)
a=m.M
s= *_i32(a,uint32(l0)+4)
if s!=0{goto d
}
e:return 0
f:K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(K+c))
return L
d:c=r
t=s
u=r
g:B= *_i32(a,uint32(l0))
v= *_i32(a,uint32(B+c))
C= *_i32(a,uint32(v)+8)
if b==C{goto h
}
q=t
i:A=u+1
if uint32(A)<uint32(q){c=c+4
t=q
u=A
goto g
}
goto e
h:d= *_i32(a,uint32(v))
if d==0{goto c
}
if l1==0{goto c
}
e=int32(*_u8(a,uint32(d)))
if b==0{goto j
}
if e==0{goto k
}
k=d+1
l=l1
n=b
w=e
l:D=int32(*_u8(a,uint32(w)+uint32(_consts[128])))
E=int32(*_u8(a,uint32(l)))
F=int32(*_u8(a,uint32(E)+uint32(_consts[128])))
if D!=F{goto m
}
x=1
o=l+x
p=n-x
f=int32(*_u8(a,uint32(k)))
if f==0{g=o
h=f
i=p
goto a
}
y=1
if n!=y{k=k+y
l=o
n=p
w=f
goto l
}
g=o
h=f
i=p
a:if i==0{goto n
}
G=int32(*_u8(a,uint32(h)+uint32(_consts[128])))
H=int32(*_u8(a,uint32(g)))
I=int32(*_u8(a,uint32(H)+uint32(_consts[128])))
j=base.B2i32(G==I)
b:if j!=0{goto f
}
J= *_i32(a,uint32(l0)+4)
q=J
goto i
c:z=0
j=base.B2i32(d|l1==z)&base.B2i32(b!=z)
goto b
j:g=l1
h=e
i=b
goto a
k:g=l1
h=e
i=b
goto a
m:j=0
goto b
n:j=1
goto b
}
func Fn24571(m*base.Module,l0 int32)int32{a:=m.M
var h,J,b,i,j,K,d,p,q,r,s,L,t,u,v,w int32
var N,x,k,l,O,e,y,z,A,B,P,c,C,Q,f,n int32
var D,E,F,G,R,g,H,I,S,T,U,V,o int32
h=0
J=m.G0
b=J-16
m.G0=b
*_i32(a,uint32(b)+12)=l0
i=b+12
j=b+4
K= *_i32(a,uint32(i))
*_i64(a,uint32(j))=0
d=h
e:p=d+K
q=int32(*_u8(a,uint32(p)))
if q==0{goto b
}
if q==58{goto b
}
r=1
s=d+r
if uint32(s)<=307200{d=s
goto e
}
t=r
f:u=t
g:if u!=0{o=h
goto c
}
v=b+12
w= *_i32(a,uint32(v))
N=int32(*_u8(a,uint32(w)))
if N==58{goto h
}
x=5
i:if x!=0{o=h
goto c
}
k=b+12
l=b+4
O= *_i32(a,uint32(k))
*_i64(a,uint32(l))=0
e=0
j:y=e+O
z=int32(*_u8(a,uint32(y)))
if int32(1)<<(uint(z)%32)&9217!=0{goto k
}
A=0
l:if A==0{goto m
}
if e==0{goto d
}
P= *_i32(a,uint32(k))
*_i32(a,uint32(l))=P
*_i32(a,uint32(l)+4)=e
*_i32(a,uint32(k))=y
d:c=b+4
C= *_i32(a,uint32(c)+4)
if C==0{goto a
}
Q= *_i32(a,uint32(c))
f=C-1
n=Q
n:D=int32(*_u8(a,uint32(n)))
if base.B2i32(D!=32)&base.B2i32(D!=9)==0{goto o
}
R= *_i32(a,uint32(c))
g=f
p:H=int32(*_u8(a,uint32(g+R)))
if base.B2i32(H!=32)&base.B2i32(H!=9)!=0{goto a
}
*_i32(a,uint32(c)+4)=g
I=g-1
if I!= -1{g=I
goto p
}
a:S= *_i32(a,uint32(b)+4)
T= *_i32(a,uint32(b)+8)
U=Fn25405(m,S,T)
a=m.M
V=m.ExcPending
if V!=0{goto q
}
o=U
c:m.G0=b+16
return o
r:if d==0{goto s
}
L= *_i32(a,uint32(i))
*_i32(a,uint32(j))=L
*_i32(a,uint32(j)+4)=d
*_i32(a,uint32(i))=p
t=0
goto f
b:goto r
s:u=2
goto g
h: *_i32(a,uint32(v))=w+1
x=0
goto i
k:A=base.B2i32(uint32(z)<=13)
goto l
m:B=e+1
if uint32(B)<=307200{e=B
goto j
}
goto d
o: *_i32(a,uint32(c)+4)=f
E=1
F=n+E
*_i32(a,uint32(c))=F
G=f-E
if G!= -1{f=G
n=F
goto n
}
goto a
q:return 0
}
func Fn24580(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,j,k,f,l,g,n,o,h,b,p,i,d,q,r,s int32
var t,u,c int32
e= *_i32(a,uint32(l0)+16)
j=int32(*_u8(a,uint32(l0)+199))
if j&1!=0{goto d
}
e:g=0
n=Fn24974(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{c=g
goto b
}
h= *_i32(a,uint32(l0)+208)
if h!=0{goto f
}
g:d=0
h:if d!=0{goto i
}
c:s= *_i32(a,uint32(e)+216)
t=Fn24996(m,l0,l1,s,2,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=t
b:return c
d:k= *_i32(a,uint32(e)+216)
f=Fn24996(m,l0,l1,k,1,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f!=0{c=f
goto b
}
goto e
a:return 0
f:b=h
j:p= *_i32(a,uint32(b))
if p==24600860{goto k
}
i= *_i32(a,uint32(b)+4)
if i!=0{b=i
goto j
}
goto g
k:d=b
goto h
i:q= *_i32(a,uint32(d)+8)
r= *_i32(a,uint32(q)+32)
if r==1{c=g
goto b
}
goto c
goto c
}
func Fn24594(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var i,b,f,j,d,g,e,h,k,l,a int32
i=m.G0
b=i-16
m.G0=b
f=Fn24592(m,l0,l1,l2,b+12)
c=m.M
j=m.ExcPending
if j!=0{goto b
}
if f!=0{a=f
goto a
}
d=0
g=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+277)))
if g&2!=0{a=d
goto a
}
if g&1!=0{a=d
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(b)+12))
if l3|base.B2i32(l2!=e)==0{a=d
goto a
}
if l3!=0{goto c
}
h=1
d:k=Fn25019(m,l0,h,l1+e,l2-e)
c=m.M
l=m.ExcPending
if l!=0{goto b
}
a=k
a:m.G0=b+16
return a
b:return 0
c:h=129
goto d
}
func Fn24666(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l0))
if b==l1{goto a
}
if b==0{goto b
}
*_i32(a,uint32(l0))=0
c= *_i32(a,uint32(b)+20)
if c!=0{goto d
}
e:e= *_i32(a,uint32(b)+28)
Fn25406(m,b,e+36)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
b: *_i32(a,uint32(l0))=l1
if l1==0{goto a
}
i= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=i+1
a:return
d:d=c-1
*_i32(a,uint32(b)+20)=d
if d!=0{goto b
}
goto e
c:return
}
func Fn24667(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,I,f,g,J,K,L,h,N,i,j,k,O,l int32
var n,P,Q,R,o,S,p,q,r,T,s,t,U,V,W,u int32
var X,v,w,x,Y,y,z,Z,aa,ab,A,ac,B,C,D,ad int32
var E,F,ae,af,ag,G,ah,H,b int32
c=0
if l0==l1{goto l
}
if l0==0{b=c
goto a
}
if l1==0{b=c
goto a
}
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1))
I=0
if d==I{goto b
}
if e==0{goto b
}
f=d
g=e
J=I
m:K=int32(*_u8(a,uint32(g)))
L=int32(*_u8(a,uint32(f)))
h=J|base.I32_extend8_s(K^L)
if L==0{i=h
goto c
}
N=1
if K!=0{f=f+N
g=g+N
J=h
goto m
}
i=h
c:if i!=0{b=c
goto a
}
j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l1)+4)
O=0
if j==O{goto d
}
if k==0{goto d
}
l=j
n=k
P=O
n:Q=int32(*_u8(a,uint32(n)))
R=int32(*_u8(a,uint32(l)))
o=P|base.I32_extend8_s(Q^R)
if R==0{p=o
goto e
}
S=1
if Q!=0{l=l+S
n=n+S
P=o
goto n
}
p=o
e:if p!=0{b=c
goto a
}
q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l1)+8)
T=0
if q==T{goto f
}
if r==0{goto f
}
s=q
t=r
U=T
o:V=int32(*_u8(a,uint32(t)))
W=int32(*_u8(a,uint32(s)))
u=U|base.I32_extend8_s(V^W)
if W==0{v=u
goto g
}
X=1
if V!=0{s=s+X
t=t+X
U=u
goto o
}
v=u
g:if v!=0{b=c
goto a
}
w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l1)+12)
Y=0
if w==Y{goto h
}
if x==0{goto h
}
y=w
z=x
Z=Y
p:aa=int32(*_u8(a,uint32(z)))
ab=int32(*_u8(a,uint32(y)))
A=Z|base.I32_extend8_s(aa^ab)
if ab==0{B=A
goto i
}
ac=1
if aa!=0{y=y+ac
z=z+ac
Z=A
goto p
}
B=A
i:if B!=0{b=c
goto a
}
C= *_i32(a,uint32(l0)+16)
D= *_i32(a,uint32(l1)+16)
ad=0
if C==ad{goto j
}
if D==0{goto j
}
E=C
F=D
ae=ad
q:af=int32(*_u8(a,uint32(F)))
ag=int32(*_u8(a,uint32(E)))
G=ae|base.I32_extend8_s(af^ag)
if ag==0{H=G
goto k
}
ah=1
if af!=0{E=E+ah
F=F+ah
ae=G
goto q
}
H=G
k:b=base.B2i32(H==0)
a:return b
l:return 1
b:i=base.B2i32(d|e!=0)
goto c
d:p=base.B2i32(j|k!=0)
goto e
f:v=base.B2i32(q|r!=0)
goto g
h:B=base.B2i32(w|x!=0)
goto i
j:H=base.B2i32(C|D!=0)
goto k
}
func Fn24719(m*base.Module,l0 int32){a:=m.M
var j,k,l,n,o,d,e,b,p,q,r,s,t,f,g,c int32
var h,u,i,v int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
if l0==0{goto a
}
n= *_i32(a,uint32(l0)+360)
if n==268435457{goto d
}
e:o= *_i32(a,uint32(l0)+8)
if o!=4{goto a
}
d= *_i32(a,uint32(l0)+32)
if d==0{goto a
}
e= *_i32(a,uint32(d)+4)
if e==0{goto a
}
b=e
f:p=m.G0
q=m.G4
if p-q<65536{goto g
}
r=m.G0
m.G0=r-32
if b==0{goto b
}
s= *_i32(a,uint32(b)+360)
if s==268435457{goto h
}
i:t= *_i32(a,uint32(b)+8)
if t!=4{goto b
}
f= *_i32(a,uint32(b)+32)
if f==0{goto b
}
g= *_i32(a,uint32(f)+4)
if g==0{goto b
}
c=g
j:Fn24719(m,c)
a=m.M
h= *_i32(a,uint32(c)+4)
if h!=0{c=h
goto j
}
b:u=m.G0
m.G0=u+32
i= *_i32(a,uint32(b)+4)
if i!=0{b=i
goto f
}
a:v=m.G0
m.G0=v+32
return
c:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l0)+360)=1
goto e
g:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(b)+360)=1
goto i
}
func Fn24752(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,i,j,f,k,l,n,d,g,e,c,o,p,q,r int32
h=m.G0
b=h-16
m.G0=b
i=Fn24345(m,b+8,l0,11,b+4)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if l0==0{goto c
}
if i==0{goto c
}
f=2
if l1==0{d=f
goto d
}
k= *_i32(a,uint32(l1))
if k!= -1059136595{d=f
goto d
}
l=Fn24747(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
d=l
d: *_i32(a,uint32(b)+4)=d
c:g=b+8
e=int32(*_u16(a,uint32(g)+4))
if e==0{goto a
}
c= *_i32(a,uint32(g))
if c==0{goto a
}
o= *_i32(a,uint32(c))
if o!=764702{goto a
}
p=int32(*_u16(a,uint32(c)+84))
if uint32(p)<uint32(e){goto a
}
q=e-1
*_u16(a,uint32(c)+84)=uint16(q)
a:r= *_i32(a,uint32(b)+4)
m.G0=b+16
return r
b:return 0
}
func Fn24828(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,c,l,n int32
_=l
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
b=Fn24524(m,l0,8398663)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{goto b
}
h= *_i32(a,uint32(b)+4)
i= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[i].(func(*base.Module,int32))(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=0
*_u8(a,uint32(b)+12)=uint8(k)
*_i64(a,uint32(b))=0
c= *_i32(a,uint32(b)+8)
if c== -1{goto b
}
l=Fn14042(m,c)
a=m.M
*_i32(a,uint32(b)+8)= -1
b:n=m.G0
m.G0=n+32
return 0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn24902(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,k,l,c,n,g,h,i,o,j,d,p,q,b int32
e=2
f=Fn24524(m,l0,8398622)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f==0{b=e
goto b
}
l= *_i32(a,uint32(l0)+16)
c=Fn25192(m,l,8746239)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=0
*_u8(a,uint32(l1))=uint8(g)
if c==g{b=e
goto b
}
h=0
i=Fn24830(m,l0,c,h,h)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
j= *_i32(a,uint32(c)+128)
*_u8(a,uint32(l1))=uint8(base.B2i32(j==0))
if j|i!=0{b=i
goto b
}
d=0
p= *_i32(a,uint32(f))
if p==d{b=d
goto b
}
Fn25138(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=d
b:return b
a:return 0
}
func Fn24927(m*base.Module)int32{a:=m.M
var d,b,e,f,g,c,h,i,j,k,l,n,o,p,q,r int32
d= *(*int32)(unsafe.Add(a,_consts[130]))
b=m.T0[d].(func(*base.Module,int32)int32)(m,8)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b:f= *(*int32)(unsafe.Add(a,_consts[131]))
g= *(*int32)(unsafe.Add(a,_consts[130]))
c=m.T0[g].(func(*base.Module,int32)int32)(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c!=0{goto d
}
e:q= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[q].(func(*base.Module,int32))(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
d:i=24603368
*_i32(a,uint32(b))=i
j= *(*int32)(unsafe.Add(a,_consts[132]))
k=m.T0[j].(func(*base.Module,int32)int32)(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto f
}
n= *_i32(a,uint32(b)+4)
o= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[o].(func(*base.Module,int32))(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto e
f:return b
}
func Fn24956(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,b,d,c,e,f,p,g,q,r,h,i,j,k,l,n int32
o=m.G0
b=o-16
m.G0=b
d=l2-1
if d!=0{goto b
}
k=l1
c:l=0
*_u8(a,uint32(k))=uint8(l)
n=l
d:m.G0=b+16
return n
b:c=l1
e=d
a:f=Fn25310(m,l0,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
if f!=0{n=f
goto d
}
g= *_i32(a,uint32(b)+12)
if 4294967291<uint32(g){goto a
}
q=base.I32_rem_u_s(g,int32(62))
r=int32(*_u8(a,uint32(q)+uint32(_consts[133])))
*_u8(a,uint32(c))=uint8(r)
h=1
i=c+h
j=e-h
if j!=0{c=i
e=j
goto a
}
k=i
goto c
e:return 0
}
func Fn24998(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,i,b,c,j,k,f,l,d,n,o,p,g,h int32
e= *_i32(a,uint32(l0)+8)
if e!=0{goto a
}
b:h=0
*_u8(a,uint32(l3))=uint8(h)
*_u8(a,uint32(l2))=uint8(h)
return
a:i= *_i32(a,uint32(l0))
b=i
c=0
c:j= *_i32(a,uint32(b))
if l1==j{goto d
}
g=c+1
if e!=g{b=b+4
c=g
goto c
}
goto b
d:k= *_i32(a,uint32(l0)+4)
f=k+c
l=int32(*_u8(a,uint32(f)))
d=1
n=l&d
*_u8(a,uint32(l2))=uint8(n)
o=int32(*_u8(a,uint32(f)))
p=int32(uint32(o)>>(uint(d)%32))&d
*_u8(a,uint32(l3))=uint8(p)
return
}
func Fn25002(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,h,d,e,f,i,g,j,b int32
c= *_i32(a,uint32(l1)+8)
if l2&1==0{goto e
}
f:if l4!=0{goto g
}
d=2
h:if int32(uint32(l2&256)>>8)!=0{goto i
}
e=1
j:f=Fn25003(m,c,l0,e,l3,l4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if f!=0{b=f
goto b
}
c:if l2&6!=0{goto k
}
d:b=0
b:return b
e:if l2&4==0{goto c
}
h=int32(*_u8(a,uint32(l0)+1075))
if h&4==0{goto c
}
goto f
g:d=1
goto h
i:e=d
goto j
a:return 0
k:g=Fn25003(m,c,l0,3,l3,l4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if g!=0{b=g
goto b
}
goto d
goto d
}
func Fn25042(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,f,g,h,i,b,j,k,l,n,c,o int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
if l2&1==0{goto a
}
g=int32(*_u8(a,uint32(l0)+1075))
if g&64==0{goto a
}
h=int32(*_u8(a,uint32(l0)+278))
if h&4!=0{goto a
}
Fn24485(m,l0,3,l3,l4)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:b= *_i32(a,uint32(l1)+4)
if b==0{goto d
}
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+16)
l=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b,l2,l3,l4)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
c=l
e:o=m.G0
m.G0=o+32
return c
c:base.Wasm_trap_unreachable()
for{}
b:return 0
d:c=23
goto e
}
func Fn25231(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,d,i,j,e,f,c,k,l,n,g int32
h=m.G0
b=h-16
m.G0=b
if l0==0{goto b
}
i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0))
e=i
f=j
c: *_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=f
c=Fn24729(m,9844285,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c!=0{goto d
}
g=27
e:m.G0=b+16
return g
b:d=9844351
e=d
f=d
goto c
a:return 0
d:l=Fn37997(m,c)
a=m.M
Fn24513(m,l1,c,l,16188)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=0
goto e
}
func Fn25241(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,k,e,v,f,d,c,w,x,l,n,o,p,q,r,y int32
var z,s,A,B,C,D,b,h,E,i,F,t,u,j int32
g=2
k= *_i32(a,uint32(l0+l1<<(uint(g)%32)+192))
if k==0{j=g
goto b
}
e=k
e:v= *_i32(a,uint32(e))
if v!=27921624{goto c
}
f= *_i32(a,uint32(e)+8)
d= *_i32(a,uint32(f)+4)
c=0
if d==l2{goto f
}
if d==0{b=c
goto a
}
if l2==0{b=c
goto a
}
w=int32(*_u16(a,uint32(d)+20))
x=int32(*_u16(a,uint32(l2)+20))
if w!=x{b=c
goto a
}
l=int32(*_u8(a,uint32(d)+22))
n=1
o=l&n
p=int32(*_u8(a,uint32(l2)+22))
if o!=p&n{b=c
goto a
}
if(l^p)&6!=0{b=c
goto a
}
q= *_i32(a,uint32(l2)+4)
r= *_i32(a,uint32(d)+4)
if o==0{goto g
}
z=Fn37990(m,r,q)
a=m.M
if z!=0{b=c
goto a
}
h:s= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(l2)+16)
if s!=A{b=c
goto a
}
if s!=0{goto i
}
B= *_i32(a,uint32(d)+8)
C= *_i32(a,uint32(l2)+8)
D=Fn25109(m,B,C)
a=m.M
b=base.B2i32(D!=0)
a:h=b
d:if h==0{goto c
}
E=int32(*_u8(a,uint32(f)+28))
if E&3==0{goto c
}
i= *_i32(a,uint32(f)+8)
F= *_i32(a,uint32(f))
if F!=0{j=i
goto b
}
if i!=0{goto j
}
t=81
k:return t
b:return j
l:j=g
goto b
c:u= *_i32(a,uint32(e)+4)
if u!=0{e=u
goto e
}
goto l
f:h=1
goto d
g:y=Fn25109(m,r,q)
a=m.M
if y!=0{goto h
}
b=c
goto a
i:h=1
goto d
j:t=i
goto k
}
func Fn25283(m*base.Module)int32{a:=m.M
var p,q,r,d,e,k,g,s,h,l,i,j,t,n,u,o int32
var c,f,b,v,w,x int32
_=p
p=Fn16409(m,64)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
r= *(*int32)(unsafe.Add(a,_consts[134]))
if r!=0{goto b
}
d=9302945
e=0
Fn37763(m)
a=m.M
k=Fn37989(m,d,61)
a=m.M
if d==k{goto e
}
g=k-d
s=int32(*_u8(a,uint32(g)+uint32(_consts[135])))
if s!=0{c=e
goto a
}
h= *(*int32)(unsafe.Add(a,_consts[136]))
if h==0{c=e
goto a
}
l= *_i32(a,uint32(h))
if l==0{c=e
goto a
}
i=l
j=h+4
f:t=Fn38000(m,d,i,g)
a=m.M
if t==0{goto g
}
d:o= *_i32(a,uint32(j))
if o!=0{i=o
j=j+4
goto f
}
c=e
a:f=c
h: *(*int32)(unsafe.Add(a,_consts[137]))=f
if f==0{goto b
}
b=Fn37934(m,f,9154951)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
*(*int32)(unsafe.Add(a,_consts[134]))=b
if b==0{goto b
}
*_i32(a,uint32(b)+72)= -1
w= *_i32(a,uint32(b)+44)
if w==0{goto i
}
*_i32(a,uint32(b)+72)=10
i:x= *_i32(a,uint32(b))
*_i32(a,uint32(b))=x|64
b:return 1
c:return 0
e:f=0
goto h
j:c=n+1
goto a
g:n=i+g
u=int32(*_u8(a,uint32(n)))
if u==61{goto j
}
goto d
goto d
}
func Fn25288(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,b,h,i,j,k,l,n,o,d int32
if l0!=0{goto c
}
k=Fn19277(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{return 2
}
b:n=Fn19284(m,l1,l2&2147483647)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=1{goto d
}
d=0
e:return d
c:c= *_i32(a,uint32(l0)+20)
if c!=0{goto f
}
g:f=Fn19277(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto h
}
Fn24486(m,l0,8546084,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 2
f:e=int32(*_u8(a,uint32(c)+488))
if e&8!=0{goto b
}
goto g
a:return 0
h:b= *_i32(a,uint32(l0)+20)
if b==0{goto b
}
h=int32(*_u16(a,uint32(b)+488))
i=h|8
*_u16(a,uint32(b)+488)=uint16(i)
goto b
d:d=2
goto e
}
func Fn25298(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,h,b,d,i,e,j,k,l,f,n int32
c= *_i32(a,uint32(l0)+8)
g=int32(*_u8(a,uint32(c)+124))
h=g&251
*_u8(a,uint32(c)+124)=uint8(h)
b= *_i32(a,uint32(c)+32)
d= *_i32(a,uint32(b)+4)
if d!=0{goto b
}
c:e= *_i32(a,uint32(b))
if e!=0{goto d
}
e:f= *_i32(a,uint32(b)+8)
if f!=0{goto f
}
g:return
b:Fn16430(m,d)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(b)+4)=0
goto c
}
a:return
d:Fn16427(m,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b))=0
k=int32(*_u8(a,uint32(b)+20))
l=k&254
*_u8(a,uint32(b)+20)=uint8(l)
goto e
f:Fn17227(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto g
}
func Fn25308(m*base.Module,l0 int32){a:=m.M
var d,e,b,f,g,j,k,c,h,l,i,n,o int32
d= *_i32(a,uint32(l0)+2276)
if d!=0{goto b
}
c:return
b:e= *_i32(a,uint32(l0)+2280)
if 0<d{goto d
}
i=e
e:n= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[n].(func(*base.Module,int32))(m,i)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i64(a,uint32(l0)+2276)=0
goto c
d:b=0
f=e
g=0
f:j= *_i32(a,uint32(b+f))
Fn25070(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c= *_i32(a,uint32(l0)+2280)
*_i32(a,uint32(c+b))=0
h=g+1
l= *_i32(a,uint32(l0)+2276)
if h<l{b=b+4
f=c
g=h
goto f
}
i=c
goto e
a:return
}
func Fn25393(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,c,d,h,e int32
b= *_i32(a,uint32(l0)+4)
if uint32(b)<uint32(l1){return 43
}
if l1==b{return 0
}
if l1==0{if b!=0{f= *_i32(a,uint32(l0))
g=0
*_u8(a,uint32(f))=uint8(g)
}else{}
c=0
*_i32(a,uint32(l0)+4)=c
return c
}
if l1!=0{d= *_i32(a,uint32(l0))
base.MemoryCopy(m,d,d+(b-l1),l1)
}else{}
*_i32(a,uint32(l0)+4)=l1
h= *_i32(a,uint32(l0))
e=0
*_u8(a,uint32(h+l1))=uint8(e)
return e
}
func Fn25501(m*base.Module,l0 int32)int32{a:=m.M
var g,y,b,z,c,A,B,e,k,C,D,l,n,E,F,G int32
var d int32
var o,p,H,I,q,f,h,i,j,r,J,K,s,t,L,u int64
var v,w,x int64
g=0
y=int32(*_u8(a,uint32(l0)+1624))
if y&1!=0{d=g
goto a
}
b=l0+1392
z=m.G0
c=z-16
m.G0=c
A=Fn37733(m,26781864,c)
a=m.M
if A== -1{goto c
}
H=int64(*_i32(a,uint32(c)+8))
I= *_i64(a,uint32(c))
q=H+I*1000000000
d:m.G0=c+16
f=base.I64_div_u_s(q,int64(1000000000))
B=m.G0
e=B-16
m.G0=e
h= *_i64(a,uint32(b)+24)
if f==h{goto b
}
*_i64(a,uint32(b)+24)=f
if uint64(f)<=uint64(h){goto e
}
i=f-h
f:j=0
r= *_i64(a,uint32(b)+8)
Fn38032(m,e,i,j,r,j)
a=m.M
J= *_i64(a,uint32(e)+8)
if J!=j{goto g
}
s= *_i64(a,uint32(b)+16)
t=i*r
if uint64(t^-1)<uint64(s){goto h
}
u=t+s
v= *_i64(a,uint32(b))
if uint64(u)<uint64(v){goto i
}
w=v
j: *_i64(a,uint32(b)+16)=w
b:m.G0=e+16
x= *_i64(a,uint32(b)+16)
if x!=0{goto k
}
k= -1
l:if k==0{d=g
goto a
}
C=int32(*_u8(a,uint32(l0)+1624))
if C&1!=0{d=g
goto a
}
*_i32(a,uint32(l0)+492)=15
D= *_i32(a,uint32(l0)+1500)
l=0
n=Fn25474(m,l0,D,11,l,l,1)
a=m.M
E=m.ExcPending
if E!=0{goto m
}
if n!=0{d=n
goto a
}
F=int32(*_u8(a,uint32(l0)+1624))
G=F|1
*_u8(a,uint32(l0)+1624)=uint8(G)
d=0
a:return d
c:o=Fn37737(m,0)
a=m.M
if o!= -1{goto n
}
p=0
o:q=p
goto d
n:p=o*1000000000
goto o
e:i=1
goto f
g:K= *_i64(a,uint32(b))
*_i64(a,uint32(b)+16)=K
goto b
h:L= *_i64(a,uint32(b))
*_i64(a,uint32(b)+16)=L
goto b
i:w=u
goto j
k: *_i64(a,uint32(b)+16)=x-1
k=0
goto l
m:return 0
}
func Fn25594(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,n,h,d,i,e,j,c,o,k,l,f int32
g= *_i32(a,uint32(l0+332)+4)
if g!=0{goto b
}
c:d=0
i= *_i32(a,uint32(l0+344)+4)
if i==d{f=d
goto a
}
e=i
d:j= *_i32(a,uint32(e+24)+4)
if j!=0{goto e
}
f:l= *_i32(a,uint32(e))
if l!=0{e=l
goto d
}
f=d
a:return f
b:b=g
g:n= *_i32(a,uint32(b)+28)
if n==l1{f=b
goto a
}
h= *_i32(a,uint32(b))
if h!=0{b=h
goto g
}
goto c
e:c=j
h:o= *_i32(a,uint32(c)+28)
if l1==o{goto i
}
k= *_i32(a,uint32(c))
if k!=0{c=k
goto h
}
goto f
i:return c
}
func Fn25602(m*base.Module,l0 int32)int32{a:=m.M
var i,d,b,e,f,g,j,k,c,h,l int32
if l0==0{goto c
}
i= *_i32(a,uint32(l0)+76)
d= *_i32(a,uint32(i+324)+4)
if d!=0{goto d
}
b:l=int32(*_i8(a,uint32(l0)+65))
return l
c:return-39
d:b=d
e:e= *_i32(a,uint32(b))
f= *_i32(a,uint32(b)+16)
if f==0{goto a
}
if uint32(f)<5{goto a
}
g= *_i32(a,uint32(b)+12)
j=int32(*_u8(a,uint32(g)))
if j&-2!=94{goto a
}
k= *_i32(a,uint32(l0)+28)
c= *_i32(a,uint32(g+1))
h=8
if k==int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(h)%32))^base.I32_rotr(c,h){return 0
}
a:if e!=0{b=e
goto e
}
goto b
goto b
}
func Fn25663(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var bK,bL,e,T,bM,b,U,V,bN,bO,W,X,bP,l,Y,Z int32
var bQ,bR,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,n,v int32
var f,o,p,w,am,an,q,r,s,bS,ao,bT,ap,bU,aq,bV int32
var x,ar,t,as,bW,at,au,d,c,y,av,z,A,B,C,aw int32
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,g,aJ,aK,h int32
var aL,aM,i,aN,aO,j,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,D,E,F int32
var bc,bd,be,bf,bg,bh,bi,bj,G,H,I,bk,bl,bm,bn,bo int32
var bp,bq,J,K,L,br,bs,bt,bu,bv,bw,N,O,P,bx,by int32
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc int32
var Q,bz,u,cd,bA,R,S,bB,bC int32
var k,bD,bE,bF,bG,bH,bI,bJ int64
bK= *_i32(a,uint32(l5))
bL=m.G0
e=bL-16
m.G0=e
if 4<=uint32(l3){goto b
}
bC= -1
c:m.G0=e+16
return bC
b:T=e+4
*_i32(a,uint32(e))=T
k=base.I64_extend_i32_u(l1)
bD=56
bE=65280
bF=40
bG=16711680
bH=24
bI=4278190080
bJ=8
*_i64(a,uint32(T))=k<<(uint(bD)%64)|k&bE<<(uint(bF)%64)|(k&bG<<(uint(bH)%64)|k&bI<<(uint(bJ)%64))|(int64(uint64(k)>>(uint(bJ)%64))&bI|int64(uint64(k)>>(uint(bH)%64))&bG|(int64(uint64(k)>>(uint(bF)%64))&bE|int64(uint64(k)>>(uint(bD)%64))))
bM= *_i32(a,uint32(e))
*_i32(a,uint32(e))=bM+8
b=bK+12- -64
U=e+4
V=0
*_i32(a,uint32(b)+48)=V
*_i32(a,uint32(b)+52)=V
bN= *_i32(a,uint32(U))
*_i32(a,uint32(b)+56)=bN
bO= *_i32(a,uint32(U)+4)
*_i32(a,uint32(b)+60)=bO
W=4
X=0
bP=m.G0
l=bP+ -64
Y= *_i32(a,uint32(b)+60)
Z= *_i32(a,uint32(b)+56)
bQ= *_i32(a,uint32(b)+52)
bR= *_i32(a,uint32(b)+48)
aa= *_i32(a,uint32(b)+44)
ab= *_i32(a,uint32(b)+40)
ac= *_i32(a,uint32(b)+36)
ad= *_i32(a,uint32(b)+32)
ae= *_i32(a,uint32(b)+28)
af= *_i32(a,uint32(b)+24)
ag= *_i32(a,uint32(b)+20)
ah= *_i32(a,uint32(b)+16)
ai= *_i32(a,uint32(b)+12)
aj= *_i32(a,uint32(b)+8)
ak= *_i32(a,uint32(b)+4)
al= *_i32(a,uint32(b))
n=l2
v=e+12
f=W
o=bQ
p=bR
w=X
am=X
d:if 63<uint32(f){goto e
}
an=0
if uint32(w<<6-W)<=4294967292{goto f
}
ar=an
g:t=ar
as=0
h:bW=int32(*_u8(a,uint32(n+t)))
*_u8(a,uint32(t+l))=uint8(bW)
at=1
au=as-at
if au!=0{t=t+at
as=au
goto h
}
i:d=l
c=l
y=v
j:av=al
z=ah
A=ag
B=af
C=ae
aw=ak
ax=aj
ay=ad
az=ab
aA=Y
aB=o
aC=p
aD=aa
aE=ai
aF=ac
aG=Z
aH= -20
k:aI=av+z
g=16
aJ=base.I32_rotl(aI^aC,g)
aK=aJ+ay
h=12
aL=base.I32_rotl(aK^z,h)
aM=aL+aI
i=8
aN=base.I32_rotl(aM^aJ,i)
aO=aN+aK
j=7
aP=base.I32_rotl(aO^aL,j)
aQ=C+aE
aR=base.I32_rotl(aQ^aA,g)
aS=aR+aD
aT=base.I32_rotl(aS^C,h)
aU=aT+aQ
aV=aP+aU
aW=B+ax
aX=base.I32_rotl(aW^aG,g)
aY=aX+az
aZ=base.I32_rotl(aY^B,h)
a0=aZ+aW
a1=base.I32_rotl(a0^aX,i)
a2=base.I32_rotl(aV^a1,g)
a3=A+aw
a4=base.I32_rotl(a3^aB,g)
a5=a4+aF
a6=base.I32_rotl(a5^A,h)
a7=a6+a3
a8=base.I32_rotl(a7^a4,i)
a9=a8+a5
ba=a2+a9
bb=base.I32_rotl(ba^aP,h)
D=bb+aV
E=base.I32_rotl(D^a2,i)
F=E+ba
bc=base.I32_rotl(F^bb,j)
bd=base.I32_rotl(aR^aU,i)
be=bd+aS
bf=base.I32_rotl(be^aT,j)
bg=bf+a0
bh=base.I32_rotl(bg^a8,g)
bi=bh+aO
bj=base.I32_rotl(bi^bf,h)
G=bj+bg
H=base.I32_rotl(G^bh,i)
I=H+bi
bk=base.I32_rotl(I^bj,j)
bl=aY+a1
bm=base.I32_rotl(bl^aZ,j)
bn=bm+a7
bo=base.I32_rotl(bn^aN,g)
bp=bo+be
bq=base.I32_rotl(bp^bm,h)
J=bq+bn
K=base.I32_rotl(J^bo,i)
L=K+bp
br=base.I32_rotl(L^bq,j)
bs=base.I32_rotl(a6^a9,j)
bt=bs+aM
bu=base.I32_rotl(bt^bd,g)
bv=bu+bl
bw=base.I32_rotl(bv^bs,h)
N=bw+bt
O=base.I32_rotl(N^bu,i)
P=O+bv
bx=base.I32_rotl(P^bw,j)
by=aH+2
if by!=0{av=N
z=bc
A=bx
B=br
C=bk
aw=J
ax=G
ay=I
az=P
aA=O
aB=H
aC=K
aD=L
aE=D
aF=F
aG=E
aH=by
goto k
}
bX= *_i32(a,uint32(d))
bY= *_i32(a,uint32(d)+4)
bZ= *_i32(a,uint32(d)+8)
b0= *_i32(a,uint32(d)+12)
b1= *_i32(a,uint32(d)+16)
b2= *_i32(a,uint32(d)+20)
b3= *_i32(a,uint32(d)+24)
b4= *_i32(a,uint32(d)+28)
b5= *_i32(a,uint32(d)+32)
b6= *_i32(a,uint32(d)+36)
b7= *_i32(a,uint32(d)+40)
b8= *_i32(a,uint32(d)+44)
b9= *_i32(a,uint32(d)+48)
ca= *_i32(a,uint32(d)+52)
cb= *_i32(a,uint32(d)+56)
cc= *_i32(a,uint32(d)+60)
*_i32(a,uint32(c)+60)=cc^(O+Y)
*_i32(a,uint32(c)+56)=cb^(E+Z)
*_i32(a,uint32(c)+52)=ca^(H+o)
*_i32(a,uint32(c)+48)=b9^(K+p)
*_i32(a,uint32(c)+44)=b8^(L+aa)
*_i32(a,uint32(c)+40)=b7^(P+ab)
*_i32(a,uint32(c)+36)=b6^(F+ac)
*_i32(a,uint32(c)+32)=b5^(I+ad)
*_i32(a,uint32(c)+28)=b4^(bk+ae)
*_i32(a,uint32(c)+24)=b3^(br+af)
*_i32(a,uint32(c)+20)=b2^(bx+ag)
*_i32(a,uint32(c)+16)=b1^(bc+ah)
*_i32(a,uint32(c)+12)=b0^(D+ai)
*_i32(a,uint32(c)+8)=bZ^(G+aj)
*_i32(a,uint32(c)+4)=bY^(J+ak)
*_i32(a,uint32(c))=bX^(N+al)
Q=p+1
bz=o+base.B2i32(Q==0)
if uint32(f)<=64{goto l
}
R= -64
n=d-R
v=c-R
f=f+R
o=bz
p=Q
w=w+1
am=y
goto d
m:S= *_i32(a,uint32(e+12))
bB=8
*_i32(a,uint32(l4))=int32(uint32((S^base.I32_rotr(S,int32(16)))&-16711936)>>(uint(bB)%32))^base.I32_rotr(S,bB)
bC=0
goto c
e:d=n
c=v
y=am
goto j
f:q=an
n:r=q+l
s=n+q
bS=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(r))=uint8(bS)
ao=1
bT=int32(*_u8(a,uint32(s+ao)))
*_u8(a,uint32(r+ao))=uint8(bT)
ap=2
bU=int32(*_u8(a,uint32(s+ap)))
*_u8(a,uint32(r+ap))=uint8(bU)
aq=3
bV=int32(*_u8(a,uint32(s+aq)))
*_u8(a,uint32(r+aq))=uint8(bV)
x=q+4
if f&60!=x{q=x
goto n
}
if f&3==0{goto i
}
ar=x
goto g
l:if f!=64{goto o
}
a: *_i32(a,uint32(b)+52)=bz
*_i32(a,uint32(b)+48)=Q
goto m
o:u=0
p:cd=int32(*_u8(a,uint32(u+c)))
*_u8(a,uint32(u+y))=uint8(cd)
bA=u+1
if uint32(bA)<uint32(f){u=bA
goto p
}
goto a
goto a
}
func Fn25807(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var g,h,d,e,i,b,j,a,k,f int32
if l0==0{f=l2
goto b
}
if uint32(l1)<=uint32(l2){f=l2
goto b
}
if l3==0{a=l2
goto a
}
g=int32(*(*uint8)(unsafe.Add(c,uint32(l3))))
if g==0{a=l2
goto a
}
h=l1-1
if uint32(h)<=uint32(l2){a=l2
goto a
}
d=l3+1
e=l2
i=g
c: *(*uint8)(unsafe.Add(c,uint32(l0+e)))=uint8(i)
b=e+1
j=int32(*(*uint8)(unsafe.Add(c,uint32(d))))
if j==0{a=b
goto a
}
if uint32(b)<uint32(h){d=d+1
e=b
i=j
goto c
}
a=b
a:k=0
*(*uint8)(unsafe.Add(c,uint32(l0+a)))=uint8(k)
f=a
b:return f
}
func Fn25825(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,f,g,c,h,i,j,a,k,d,l int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
if l0==0{goto c
}
c= *(*int32)(unsafe.Add(b,uint32(l0)+756))
if c!=0{goto d
}
j=Fn38022(m,l1)
b=m.M
a=j
e:if a!=0{goto f
}
Fn25806(m,l0,8402354)
b=m.M
k=m.ExcPending
if k!=0{goto g
}
base.Wasm_trap_unreachable()
for{}
b:base.Wasm_trap_unreachable()
for{}
a:l=m.G0
m.G0=l+32
return d
c:d=0
goto a
d:h=m.T0[c].(func(*base.Module,int32,int32)int32)(m,l0,l1)
b=m.M
i=m.ExcPending
if i==0{a=h
goto e
}
g:return 0
f:if l1!=0{goto h
}
i:d=a
goto a
h:base.MemoryFill(m,a,int32(0),l1)
goto i
}
func Fn25898(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,c,b,g,h,f int32
d=int32(*_u8(a,uint32(l0)+9))
if 7<uint32(d){goto a
}
e= *_i32(a,uint32(l0)+4)
switch d-1{case 0:c=24778896
goto b
case 1:goto c
default:case 3:goto d
}
a:return
b:if e==0{goto a
}
b=l1
e:g=int32(*_u8(a,uint32(b)))
h=int32(*_u8(a,uint32(c+g)))
*_u8(a,uint32(b))=uint8(h)
f=b+1
if uint32(f)<uint32(l1+e){b=f
goto e
}
goto a
d:c=24779408
goto b
c:c=24779152
goto b
}
func Fn25954(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,b,e,f,i,c,d,j int32
g= *_i32(a,uint32(l0)+4)
if l1!=g{goto b
}
c:return 0
b:if l1==0{goto d
}
if l1==0{goto e
}
h=Fn38022(m,l1)
a=m.M
b=h
f:if b==0{goto g
}
e= *_i32(a,uint32(l0)+4)
if e==0{c=l1
d=b
goto a
}
if uint32(e)<uint32(l1){goto h
}
f=l1
i:if f==0{c=l1
d=b
goto a
}
i= *_i32(a,uint32(l0))
base.MemoryCopy(m,b,i,f)
c=l1
d=b
a:j= *_i32(a,uint32(l0))
Fn38023(m,j)
a=m.M
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0))=d
goto c
d:c=0
d=0
goto a
e:b=0
goto f
g:return 26
h:f=e
goto i
}
func Fn26028(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,e,c,h,d,g int32
*_i32(a,uint32(l0)+12)=l2
*_i32(a,uint32(l0)+8)=0
f=1
if uint32(l1)<=uint32(f){b=f
}else{b=l1
}
*_i32(a,uint32(l0)+4)=b
if int64(uint64(base.I64_extend_i32_u(b)*base.I64_extend_i32_u(l2))>>32)!=0{e=0
*_i32(a,uint32(l0)+12)=e
*_i32(a,uint32(l0))=e
return e
}
c=b*l2
if c==0{d=0
}else{h=Fn38022(m,c)
a=m.M
d=h
}
*_i32(a,uint32(l0))=d
if d==0{g=0
*_i32(a,uint32(l0)+12)=g
return g
}
if c!=0{base.MemoryFill(m,d,int32(0),c)
}else{}
return 1
}
func Fn26088(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,t,J,k,u,l,b,n,d,v,o,w,x,f,g,y int32
var z,K,L,A,B,C,D,p,c,q,e,E,r,F,G,h int32
var i,H,I,N,O,j int32
s=0
t=1
J=Fn37990(m,l0,l1)
a=m.M
if J==s{j=t
goto a
}
if l2!=0{goto d
}
k=9361119
e:u=int32(*_u8(a,uint32(l0)))
if u==0{goto f
}
l=l0+1
b=k
n=5
d=u
g:v=int32(*_u8(a,uint32(b)))
if d!=v{f=b
g=d
goto b
}
if v==0{f=b
g=d
goto b
}
if n==0{f=b
g=d
goto b
}
o=1
w=b+o
x=int32(*_u8(a,uint32(l)))
if x!=0{l=l+o
b=w
n=n-o
d=x
goto g
}
f=w
g=0
b:y=f
z=g
h:K=int32(*_u8(a,uint32(y)))
if z-K==0{goto i
}
j:if l2!=0{goto k
}
A=9362088
l:B=s+A
C=int32(*_u8(a,uint32(l0)))
if C==0{goto m
}
D=1
p=l0+D
c=B
q=D
e=C
n:E=int32(*_u8(a,uint32(c)))
if e!=E{h=c
i=e
goto c
}
if E==0{h=c
i=e
goto c
}
if q==0{h=c
i=e
goto c
}
r=1
F=c+r
G=int32(*_u8(a,uint32(p)))
if G!=0{p=p+r
c=F
q=q-r
e=G
goto n
}
h=F
i=0
c:H=h
I=i
o:N=int32(*_u8(a,uint32(H)))
if I-N!=0{j=0
goto a
}
O=Fn37990(m,l0+2,l1)
a=m.M
j=base.B2i32(O==0)
a:return j
d:k=9362102
goto e
f:y=k
z=0
goto h
i:L=Fn37990(m,l0+6,l1)
a=m.M
if L==0{j=t
goto a
}
goto j
k:A=9362106
goto l
m:H=B
I=0
goto o
}
func Fn26094(m*base.Module,l0 int32){a:=m.M
var g,h,i,c,d,e,j,k,l,f,b,n int32
_=k
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
if l0==0{goto c
}
c=1
d= *_i32(a,uint32(l0)+4)
if d==0{b=c
goto a
}
e= *_i32(a,uint32(l0)+24)
if e==0{b=c
goto a
}
j= *_i32(a,uint32(d)+16)
k=m.T0[j].(func(*base.Module,int32)int32)(m,e)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
f=0
*_i32(a,uint32(l0)+24)=f
*_i64(a,uint32(l0))=0
b=f
a: *_i32(a,uint32(l0)+8)=b
e:n=m.G0
m.G0=n+32
return
b:base.Wasm_trap_unreachable()
for{}
c:goto e
d:return
}
func Fn26338(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){g:=m.M
var c,d,e,a,b,f,h,i,j int32
c=l0
d=l2
e=0
for{if l4!=e{a=0
b=c
for{if uint32(l3)<=uint32(a){break
}
f=2
h=int32(*(*uint16)(unsafe.Add(g,uint32(b+f))))
i=int32(*(*uint16)(unsafe.Add(g,uint32(b))))
j=(h+i)<<(uint(f)%32)
*(*uint16)(unsafe.Add(g,uint32(a+d)))=uint16(j)
a=a+f
b=b+4
continue
break
}
c=c+l1<<1
d=d- -64
e=e+1
continue
}
break
break
}
return
}
func Fn26796(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,d,e,f,g,c,j,k,l int32
h=0
i= *_i32(a,uint32(l1)+4048)
b= *_i32(a,uint32(i))
*_u8(a,uint32(b)+26)=uint8(h)
d=int32(*_u8(a,uint32(b)))
e=int32(*_u8(a,uint32(d)+uint32(_consts[138])))
f=int32(*_u8(a,uint32(d)+uint32(_consts[139])))
if uint32(e)<uint32(f){goto c
}
g=f
d:if uint32(g)<8{goto a
}
c=b+26
Fn26798(m,l0,l1,2147483647,17228,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k=int32(*_u8(a,uint32(c)))
if k!=0{goto a
}
Fn26799(m,l0,l1,2147483647,17228,c)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:return
c:g=e
goto d
b:return
}
func Fn26814(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,f,t,as,g,u,h,v,i,j,w,x,y,c,z,A int32
var B,C,D,E,F,G,k,d,H,l,I,J,K,L,N,O int32
var n,P,Q,R,S,T,U,V,W,X,Y,Z,o,aa,e,ab int32
var ac,ad,p,ae,at,af,ag,ah,ai,q,aj,au,ak,al,am,an int32
var r,ao,av,ap,aq,s,ar,aw int32
b=l0+1
f=4
for{if f!=0{t=int32(*_u8(a,uint32(l3)))
as=int32(*_u8(a,uint32(l2)))
g=b-3
u=int32(*_u8(a,uint32(g)))
h=b-2
v=int32(*_u8(a,uint32(h)))
i=1
j=b-i
w=int32(*_u8(a,uint32(j)))
x=int32(*_u8(a,uint32(b)))
y=u-v
c=31
z=y>>(uint(c)%32)
A=x-w
B=A>>(uint(c)%32)
C=v-w
D=C>>(uint(c)%32)
E=u-x
F=E>>(uint(c)%32)
G=int32(*_u8(a,uint32(l4)))
k= -128
d=127
H=int32(*_u8(a,uint32(j)))
l=128
I=base.I32_extend8_s(H^l)
J=int32(*_u8(a,uint32(g)))
K=base.I32_extend8_s(J^l)
L=int32(*_u8(a,uint32(b)))
N=base.I32_extend8_s(L^l)
O=K-N
if d<=O{n=d
}else{n=O
}
if n<= -128{P=k
}else{P=n
}
Q=int32(*_u8(a,uint32(h)))
R=J-Q
S=31
T=R>>(uint(S)%32)
U=L-H
V=U>>(uint(S)%32)
W=base.B2i32(uint32(R^T-T)<=uint32(G))&base.B2i32(uint32(U^V-V)<=uint32(G))
if W!=0{X=0
}else{X=P
}
Y=base.I32_extend8_s(Q^128)
Z=X+(I-Y)*3
if Z<= -128{o=k
}else{o=Z
}
if 127<=o{aa=d
}else{aa=o
}
e=(0-base.B2i32(uint32(y^z-z)<=uint32(t))&base.B2i32(uint32(A^B-B)<=uint32(t))&base.B2i32(uint32((C^D-D)<<(uint(i)%32)+int32(uint32(E^F-F)>>(uint(i)%32)))<=uint32(as)))&aa
if 123<=e{ab=123
}else{ab=e
}
ac=base.I32_extend8_s(ab+4)>>3
ad=I-ac
if 127<=ad{p=d
}else{p=ad
}
if p<= -128{ae=k
}else{ae=p
}
at=ae^128
*_u8(a,uint32(j))=uint8(at)
af=124
if af<=e{ag=af
}else{ag=e
}
ah=3
ai=Y+base.I32_extend8_s(ag+ah)>>(uint(ah)%32)
if 127<=ai{q=127
}else{q=ai
}
if q<= -128{aj= -128
}else{aj=q
}
au=aj^128
*_u8(a,uint32(h))=uint8(au)
ak=1
if W!=0{al=int32(uint32(ac+ak)>>(uint(ak)%32))
}else{al=0
}
am=base.I32_extend8_s(al)
an=N-am
if 127<=an{r=127
}else{r=an
}
if r<= -128{ao= -128
}else{ao=r
}
av=ao^128
*_u8(a,uint32(b))=uint8(av)
ap=127
aq=am+K
if ap<=aq{s=ap
}else{s=aq
}
if s<= -128{ar= -128
}else{ar=s
}
aw=ar^128
*_u8(a,uint32(g))=uint8(aw)
b=b+l1
f=f-1
continue
}
break
break
}
return
}
func Fn26835(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var b,c,a,d,e,f,g,h,i,j,k,l int32
b=l6-8
c=l2-l5
a=31
d=c>>(uint(a)%32)
e=1
f=l3-l4
g=f>>(uint(a)%32)
h=l2-l3
i=h>>(uint(a)%32)
j=base.I32_extend16_s(l0<<(uint(b)%32))
k=l5-l4
l=k>>(uint(a)%32)
return 0-base.B2i32(int32(uint32(c^d-d)>>(uint(e)%32))+(f^g-g)<<(uint(e)%32)<=base.I32_extend16_s(l1<<(uint(b)%32)))&(base.B2i32(h^i-i<=j)&base.B2i32(k^l-l<=j))
}
func Fn26959(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,f,i,d,g,h,b int32
var j int64
e= *_i32(a,uint32(l1))
if e==0{return 8
}
c=1
f= *_i32(a,uint32(l0)+uint32(_consts[140]))
if f==0{b=c
}else{i= *_i32(a,uint32(f)+16)
d= *_i32(a,uint32(i))
g= *_i32(a,uint32(d)+uint32(_consts[141]))
if 63<uint32(g){b=c
}else{h= *_i32(a,uint32(d)+uint32(_consts[142]))
if 63<uint32(h){b=c
}else{j= *_i64(a,uint32(d+g<<9+h<<3)+uint32(_consts[143]))
*_i64(a,uint32(e))=base.I64_rotl(j,int64(32))
b=0
}
}
}
return b
}
func Fn27059(m*base.Module,l0 int32,l1 int32,l2 int32){o:=m.M
var e,f,a,b,g,h int32
var c,i,j,k,d,l,n int64
e=0
if e<l1{f=l1
}else{f=e
}
c=1
i=c<<(uint(base.I64_extend_i32_u(l2)-c)%64)
j=0-i
k=i-c
a=l0
b=f
for{if b!=0{g= *(*int32)(unsafe.Add(o,uint32(a)))
d=base.I64_extend_i32_s(g)
if d<k{l=d
}else{l=k
}
if d<j{n=j
}else{n=l
}
if l2<=0{h=g
}else{h=base.I32_wrap_i64(n)
}
*(*int32)(unsafe.Add(o,uint32(a)))=h
a=a+4
b=b-1
continue
}
break
break
}
return
}
func Fn27102(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,e,c,d,h,f,i,j,k,l,n int32
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=0
e=28
c=l1
d=l1*e-e
a:if c<=0{goto b
}
f=b+12
i= *_i32(a,uint32(l0)+uint32(_consts[144]))
j= *(*int32)(unsafe.Add(a,_consts[145]))
k=m.T0[j].(func(*base.Module,int32)int32)(m,i+d)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
n= *_i32(a,uint32(f))
*_i32(a,uint32(f))=n|base.B2i32(k==0)
c=c-1
d=d-28
goto a
b:h= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+uint32(_consts[146]))=h
m.G0=b+16
return
c:return
}
func Fn27124(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var b,a,d,c int32
b=255
if l1==b{c=b
goto b
}
switch l0{case 0:a=l0
goto a
case 1,2,4,5,7,8:c=b
goto b
case 3:goto c
case 6:goto d
case 9:goto e
default:}
switch l0-12{case 0:goto f
default:c=b
case 3:goto g
}
b:return c
a:d=int32(*(*uint8)(unsafe.Add(e,uint32(l1*6+a)+uint32(_consts[147]))))
c=d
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
func Fn27130(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var d,a,c,e,k,f,g,h,l,i,j int32
d=2
a=l0+133
c=l3
for{if c!=0{e=4
k= *(*int32)(unsafe.Add(b,uint32(a-109)))
f=int32(uint32(l2<<(uint(d)%32))>>(uint(k)%32))&255
if uint32(f)<=uint32(e){g=e
}else{g=f
}
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(g)
h=4
l= *(*int32)(unsafe.Add(b,uint32(a-113)))
i=int32(uint32(l1<<(uint(d)%32))>>(uint(l)%32))&255
if uint32(i)<=uint32(h){j=h
}else{j=i
}
*(*uint8)(unsafe.Add(b,uint32(a-1)))=uint8(j)
a=a+1336
c=c-1
continue
}
break
break
}
return
}
func Fn27160(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,u,f,g,v,h,w,x,i,j,b,k,l,y,n,o int32
var p,c,e,d,q,r,z,A,s int32
t=int32(*_u8(a,uint32(l0)+uint32(_consts[148])))
if t!=0{goto a
}
b:f= *_i32(a,uint32(l1)+4056)
g= *_i32(a,uint32(l1)+4060)
if g!=0{goto c
}
h=0
d:w= *_i32(a,uint32(l1)+uint32(_consts[150]))
if f!=0{goto e
}
i=0
f:j=6
b=w+i*j+h*j
k=b+11870
l=Fn27039(m,l3+8,k,2)
a=m.M
y=int32(*_u8(a,uint32(l3)+32))
if y!=0{goto g
}
h:s=l
i:return s
a:u=int32(*_u8(a,uint32(l0+l2<<2)+uint32(_consts[149])))
if u&64!=0{s=1
goto i
}
goto b
c:v=int32(*_u8(a,uint32(g)+132))
h=v
goto d
e:x=int32(*_u8(a,uint32(f)+132))
i=x
goto f
g:n=4
o=int32(*_u16(a,uint32(b)+uint32(_consts[151])))
p=int32(uint32(o)>>(uint(n)%32))+n
c=k
e=0
j:d=int32(*_u16(a,uint32(c)))
if e<base.I32_extend8_s(l){goto k
}
q=d-int32(uint32(d)>>(uint(p)%32))
l: *_u16(a,uint32(c))=uint16(q)
r=e+1
if 1!=r{c=c+2
e=r
goto j
}
z=int32(*_u16(a,uint32(b)+uint32(_consts[151])))
A=z+base.B2i32(uint32(o)<32)
*_u16(a,uint32(b)+uint32(_consts[151]))=uint16(A)
goto h
k:q=d+(32768-d)>>(uint(p)%32)
goto l
}
func Fn27163(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var B,j,ah,k,C,D,d,l,e,E,F,ai,aj,n,f,ak int32
var b,G,H,g,o,p,q,r,s,I,al,am,J,t,K,L int32
var an,N,ao,O,P,Q,R,S,T,u,h,ap,c,U,V,i int32
var v,w,x,y,z,W,aq,ar,X,A,Y,Z,as,aa,at,ab int32
var ac,ad,ae,af,ag,au,av,aw,ax int32
B=0
j=Fn27039(m,l0+8,l3,4)
a=m.M
ah=int32(*_u8(a,uint32(l0)+32))
if ah!=0{k=l3+8
C=int32(*_u16(a,uint32(k)))
D=int32(uint32(C)>>4)+5
d=l3
l=0
for{e=int32(*_u16(a,uint32(d)))
if l<base.I32_extend8_s(j){E=e+(32768-e)>>(uint(D)%32)
}else{E=e-int32(uint32(e)>>(uint(D)%32))
}
*_u16(a,uint32(d))=uint16(E)
F=l+1
if 3!=F{d=d+2
l=F
continue
}
break
break
}
ai=int32(*_u16(a,uint32(k)))
aj=ai+base.B2i32(uint32(C)<32)
*_u16(a,uint32(k))=uint16(aj)
}else{}
if j&254==2{n=l3+10
f=0
ak=Fn27158(m,l0,l3+64,2)
a=m.M
b=Fn27158(m,l0,n,11)
a=m.M
if b!=0{G=0
if G<b{H=b
}else{H=G
}
o=f
q=l3+88
s=f
g=o
p=q
r=s
for{if g==H{break
}
al=Fn27158(m,l0,p,2)
a=m.M
o=g+1
q=p+6
s=int32(int64(al<<(uint(g)%32))|int64(r))
g=o
p=q
r=s
continue
break
}
I=2
J=int32(int64(I<<(uint(b+I)%32))|int64(int32(1)))
t=r
}else{am=Fn27158(m,l0,l3+82,2)
a=m.M
J=1
t=am
}
K=0
if base.B2i32(f<=l4)==K{P=1
Q=6
}else{if b!=0{L=l3+54
}else{L=n+t*10+24
}
an=Fn27158(m,l0,L,4)
a=m.M
if f<l4{if b!=0{N=66
}else{N=60
}
ao=Fn27158(m,l0,n+N,2)
a=m.M
O=ao
}else{O=1
}
P=O
Q=an<<1
}
R=J+(Q|(P|t<<3))
if ak!=0{S=K-R
}else{S=R
}
T=S
}else{T=B
}
if j&253==1{u=l3+148
h=0
ap=Fn27158(m,l0,l3+202,2)
a=m.M
c=Fn27158(m,l0,u,11)
a=m.M
if c!=0{U=0
if U<c{V=c
}else{V=U
}
v=h
x=l3+226
z=h
i=v
w=x
y=z
for{if i==V{break
}
aq=Fn27158(m,l0,w,2)
a=m.M
v=i+1
x=w+6
z=int32(int64(aq<<(uint(i)%32))|int64(y))
i=v
w=x
y=z
continue
break
}
W=2
X=int32(int64(W<<(uint(c+W)%32))|int64(int32(1)))
A=y
}else{ar=Fn27158(m,l0,l3+220,2)
a=m.M
X=1
A=ar
}
Y=0
if base.B2i32(h<=l4)==Y{ac=1
ad=6
}else{if c!=0{Z=l3+192
}else{Z=u+A*10+24
}
as=Fn27158(m,l0,Z,4)
a=m.M
if h<l4{if c!=0{aa=66
}else{aa=60
}
at=Fn27158(m,l0,u+aa,2)
a=m.M
ab=at
}else{ab=1
}
ac=ab
ad=as<<1
}
ae=X+(ad|(ac|A<<3))
if ap!=0{af=Y-ae
}else{af=ae
}
ag=af
}else{ag=B
}
au=int32(*_u16(a,uint32(l2)))
av=au+T
*_u16(a,uint32(l1))=uint16(av)
aw=int32(*_u16(a,uint32(l2)+2))
ax=aw+ag
*_u16(a,uint32(l1)+2)=uint16(ax)
return
}
func Fn27183(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var j,d,a,e,b,f,g,h,i int32
j= *(*int32)(unsafe.Add(c,uint32(l0)+12))
d= *(*int32)(unsafe.Add(c,uint32(l0)+16))
a=8
e=base.B2i32(l2<j)
for{if e&1!=0{b=a
f=base.B2i32(l3<d)
for{if f&1!=0{g=b&255
h=int32(*(*uint8)(unsafe.Add(c,uint32(l1+d*l2+l3))))
if uint32(g)<uint32(h){i=g
}else{i=h
}
b=i
f=0
continue
}
break
break
}
a=b
e=0
continue
}
break
break
}
return a&255
}
func Fn27366(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,c,h,i,n,j,d,o,p,f,g,e,q,r,k int32
l=m.G0
b=l-592
m.G0=b
base.MemoryCopy(m,b+4,l0+1076,int32(588))
c= *_i32(a,uint32(l1))
if c==0{goto c
}
h=0
i=b+264
n= *_i32(a,uint32(l0)+2824)
j=n+51776
if c==h{goto d
}
d= *_i32(a,uint32(i))
if d!=0{goto e
}
f:if h!=d{goto g
}
h:p=Fn37997(m,c)
a=m.M
f=p+1
g=Fn26112(m,f)
a=m.M
if g!=0{goto i
}
base.MemoryCopy(m,j,int32(9449089),int32(50))
e=2
a:if e!=0{k=e
goto j
}
k:q=Fn27249(m,l0,b+4)
a=m.M
r=m.ExcPending
if r!=0{goto l
}
k=q
j:m.G0=b+592
return k
c: *_i32(a,uint32(b)+264)=0
goto k
d:base.MemoryCopy(m,j,int32(9454732),int32(42))
e=8
goto a
b:e=0
goto a
e:o=Fn37990(m,c,d)
a=m.M
if o==0{goto b
}
goto f
g:Fn26114(m,d)
a=m.M
goto h
i:if f!=0{goto m
}
n: *_i32(a,uint32(i))=g
goto b
m:base.MemoryCopy(m,g,c,f)
goto n
l:return 0
}
func Fn27392(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,d,g,h,i,j,k,e int32
f=m.G0
b=f-592
m.G0=b
c= *_i32(a,uint32(l1))
if uint32(c)<=63{goto a
}
e=8
b:m.G0=b+592
return e
a:d=b+4
base.MemoryCopy(m,d,l0+1076,int32(588))
*_i32(a,uint32(l0)+312)=c
*_i32(a,uint32(l0)+316)=c
g= *_i32(a,uint32(l0)+2824)
h= *_i32(a,uint32(g)+228)
*_i32(a,uint32(h)+uint32(_consts[152]))=1
i=0
*_u8(a,uint32(b)+196)=uint8(i)
j=Fn27249(m,l0,d)
a=m.M
k=m.ExcPending
if k==0{e=j
goto b
}
return 0
}
func Fn27415(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,d,b,c,f,g,h int32
e= *_i32(a,uint32(l1))
if e==0{return 8
}
d= *_i32(a,uint32(l0)+2824)
b=0
c=e
for{f= *_i32(a,uint32(d)+uint32(_consts[153]))
if b<=f{*_i32(a,uint32(c))=31
g= *_i32(a,uint32(d)+uint32(_consts[154]))
if int32(uint32(g)>>(uint(b)%32))&1!=0{h=int32(*_u8(a,uint32(b+(d+24036))))
*_i32(a,uint32(c))=h
}else{}
b=b+1
c=c+4
continue
}
break
break
}
return 0
}
func Fn27466(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,a,c,d int32
if l0<41{a=10
}else{if uint32(l0)<61{a=9
}else{if uint32(l0)<91{a=8
}else{if uint32(l0)<121{a=7
}else{if uint32(l0)<131{a=6
}else{if uint32(l0)<141{a=5
}else{if uint32(l0)<161{a=4
}else{if uint32(l0)<201{b=3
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
func Fn27475(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,h,d,e,i,j,f,k,l,g,n,o int32
b= *_i32(a,uint32(l0)+4)
c=base.I32_div_s(b,int32(8))
h= *_i32(a,uint32(l0))
d=c+h
e=b-c<<3
if e==0{i=l1<<7
*_u8(a,uint32(d))=uint8(i)
}else{j=int32(*_u8(a,uint32(d)))
f=7-e
k=j&base.I32_rotl(int32(-2),f)
*_u8(a,uint32(d))=uint8(k)
l= *_i32(a,uint32(l0))
g=l+c
n=int32(*_u8(a,uint32(g)))
o=int32(int64(n)|int64(l1<<(uint(f)%32)))
*_u8(a,uint32(g))=uint8(o)
}
*_i32(a,uint32(l0)+4)=b+1
return
}
func Fn27477(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,f,c,d,k,g,l,h,n,o,i,p,e,j,q int32
b=l2
for{f=0
if base.B2i32(b<=f)==f{c= *_i32(a,uint32(l0)+4)
d=base.I32_div_s(c,int32(8))
k= *_i32(a,uint32(l0))
g=d+k
l=int32(*_u8(a,uint32(g)))
h=d<<3-c+7
n=l&base.I32_rotl(int32(-2),h)
*_u8(a,uint32(g))=uint8(n)
o= *_i32(a,uint32(l0))
i=o+d
p=int32(*_u8(a,uint32(i)))
e=1
j=b-e
q=int32(int64(p)|int64(int32(uint32(l1)>>(uint(j)%32))&e<<(uint(h)%32)))
*_u8(a,uint32(i))=uint8(q)
*_i32(a,uint32(l0)+4)=c+e
b=j
continue
}
break
break
}
return
}
func Fn27515(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var b,a,d,c int32
b=255
if l1==b{c=b
goto b
}
switch l0{case 0:a=l0
goto a
case 1,2,4,5,7,8:c=b
goto b
case 3:goto c
case 6:goto d
case 9:goto e
default:}
switch l0-12{case 0:goto f
default:c=b
case 3:goto g
}
b:return c
a:d=int32(*(*uint8)(unsafe.Add(e,uint32(l1*6+a)+uint32(_consts[155]))))
c=d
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
func Fn27542(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,e,f,g,d,h int32
b=160
base.MemoryCopy(m,l0,l1,b)
base.MemoryCopy(m,l0+b,l1+b,int32(84))
c= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+316)=c
e= *_i32(a,uint32(l1)+320)
*_i32(a,uint32(l0)+320)=e
if c!=0{f= *_i32(a,uint32(l0)+312)
g= *_i32(a,uint32(l1)+312)
base.MemoryCopy(m,f,g,c)
}else{}
d=328
base.MemoryCopy(m,l0+d,l1+d,int32(40))
h= *_i32(a,uint32(l1)+368)
*_i32(a,uint32(l0)+368)=h
return
}
func Fn27631(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var G,i,H,b,I,j,c,g,J,k,l,d,K,L,n,o int32
var N,O,p,q,r,P,s,t,u,Q,v,e,h,R,w,x int32
var f,S,T,y,z,U,V,A,B,C,W,D,E,F,X int32
G=l2
i=0
H=m.G0
b=H-16
m.G0=b
I=255
*_u8(a,uint32(b)+15)=uint8(I)
*_u8(a,uint32(b)+14)=uint8(G)
j=b+14
c=int32(*_i8(a,uint32(j)))
g=int32(*_i8(a,uint32(j)+1))
if g<=i{goto i
}
l=5
if base.B2i32(c<l)&base.B2i32(uint32(l)<=uint32(g))!=0{goto a
}
d=0
j:if d==9{goto a
}
K=int32(*_u8(a,uint32(d)+uint32(_consts[156])))
if K==c&255{goto k
}
l:d=d+1
goto j
m:O= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l3))=O
if l0!=0{goto b
}
p=int32(*_u16(a,uint32(l3)))
if p&1!=0{goto n
}
o:s=int32(*_u16(a,uint32(l3)+2))
if s&1==0{goto b
}
t=base.I32_extend16_s(s)
if t<=0{goto p
}
u= -1
q:Q=u+t
*_u16(a,uint32(l3)+2)=uint16(Q)
b:v=b+14
e=int32(*_i8(a,uint32(v)))
h=int32(*_i8(a,uint32(v)+1))
if h<=0{goto r
}
x=5
if base.B2i32(e<x)&base.B2i32(uint32(x)<=uint32(h))!=0{goto c
}
f=0
s:if f==9{goto c
}
S=int32(*_u8(a,uint32(f)+uint32(_consts[156])))
if S==e&255{goto t
}
u:f=f+1
goto s
d:N= *_i32(a,uint32(o))
*_i32(a,uint32(b+8))=N
goto m
i:J=int32(*_u8(a,uint32(l1+c+1160)))
if i<J{goto v
}
k=l1+c<<2+1192
w:o=k
goto d
v:k=l1+c<<5+0
goto w
e:o=l1+base.I32_extend8_s(n)<<5+0
goto d
a:n=g<<2+c-13
goto e
x:n=d+20
goto e
k:L=int32(*_u8(a,uint32(d)+uint32(_consts[157])))
if L==g&255{goto x
}
goto l
n:q=base.I32_extend16_s(p)
if q<=0{goto y
}
r= -1
z:P=r+q
*_u16(a,uint32(l3))=uint16(P)
goto o
y:r=1
goto z
p:u=1
goto q
A:V= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l4))=V
if l0!=0{goto f
}
A=int32(*_u16(a,uint32(l4)))
if A&1!=0{goto B
}
C:D=int32(*_u16(a,uint32(l4)+2))
if D&1==0{goto f
}
E=base.I32_extend16_s(D)
if E<=0{goto D
}
F= -1
E:X=F+E
*_u16(a,uint32(l4)+2)=uint16(X)
f:m.G0=b+16
return
g:U= *_i32(a,uint32(z))
*_i32(a,uint32(b+4))=U
goto A
r:R=int32(*_u8(a,uint32(l1+e+1160)))
if 1<R{goto F
}
w=l1+e<<2+1192
G:z=w
goto g
F:w=l1+e<<5+8
goto G
h:z=l1+base.I32_extend8_s(y)<<5+8
goto g
c:y=h<<2+e-13
goto h
H:y=f+20
goto h
t:T=int32(*_u8(a,uint32(f)+uint32(_consts[157])))
if T==h&255{goto H
}
goto u
B:B=base.I32_extend16_s(A)
if B<=0{goto I
}
C= -1
J:W=C+B
*_u16(a,uint32(l4))=uint16(W)
goto C
I:C=1
goto J
D:F=1
goto E
}
func Fn27636(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,o,p,q,h,i,d,e,y,z,A,r,B,C,j int32
var s,t,u,k,l,c,f,D,E,F,G,H,n,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-49408
m.G0=b
o=l2<<1
p=256
q=l0
h=b+16384
i=0
for{if base.B2i32(i==129)==0{d=q
e=0
for{if base.B2i32(e==p)==0{y=int32(*_u8(a,uint32(o)+uint32(_consts[158])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(o)+uint32(_consts[159])))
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
q=d+(l1-128)
h=h+p
i=i+1
continue
}
break
break
}
j=128
s=l3<<1
t=0
u=b+16384
k=b
l=t
for{if base.B2i32(j==l)==0{c=u
f=0
for{if base.B2i32(f==j)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
F=int32(*_u16(a,uint32(c+256)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[159])))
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
n=128
I=m.G0
v=16
g=I-v
m.G0=g
Fn27634(m,b,n,l4,l5,n,n,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+49408
return J-base.I32_wrap_i64(int64(uint64(w*w)>>14))
}
func Fn27642(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,l,n,o,h,i,d,e,y,z,A,p,B,C,q int32
var r,s,t,j,k,c,f,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-24832
m.G0=b
l=l2<<1
n=256
o=l0
h=b- -8192
i=0
for{if base.B2i32(i==65)==0{d=o
e=0
for{if base.B2i32(e==n)==0{y=int32(*_u8(a,uint32(l)+uint32(_consts[158])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(l)+uint32(_consts[159])))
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
o=d+(l1-128)
h=h+n
i=i+1
continue
}
break
break
}
q=128
r=l3<<1
s=0
t=b- -8192
j=b
k=s
for{if base.B2i32(64==k)==0{c=t
f=0
for{if base.B2i32(f==q)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
F=int32(*_u16(a,uint32(c+256)))
G=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=128
I=m.G0
v=16
g=I-v
m.G0=g
Fn27634(m,b,u,l4,l5,u,64,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+24832
return J-base.I32_wrap_i64(int64(uint64(w*w)>>13))
}
func Fn27645(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,l,n,o,h,i,d,e,z,A,B,p,C,D,q int32
var r,s,t,u,j,k,c,f,E,F,G,H,I,v,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-24704
m.G0=b
l=l2<<1
n=128
o=l0
h=b- -8192
i=0
for{if base.B2i32(i==129)==0{d=o
e=0
for{if base.B2i32(e==n)==0{z=int32(*_u8(a,uint32(l)+uint32(_consts[158])))
A=int32(*_u8(a,uint32(d)))
B=int32(*_u8(a,uint32(l)+uint32(_consts[159])))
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
o=d+(l1-64)
h=h+n
i=i+1
continue
}
break
break
}
q=64
r=128
s=l3<<1
t=0
u=b- -8192
j=b
k=t
for{if base.B2i32(r==k)==0{c=u
f=0
for{if base.B2i32(f==q)==0{E=int32(*_u16(a,uint32(c)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(c+r)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[159])))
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
v=64
J=m.G0
w=16
g=J-w
m.G0=g
Fn27634(m,b,v,l4,l5,v,128,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+24704
return K-base.I32_wrap_i64(int64(uint64(x*x)>>13))
}
func Fn27648(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,o,p,q,h,i,d,e,y,z,A,r,B,C,j int32
var s,t,u,k,l,c,f,D,E,F,G,H,n,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-12416
m.G0=b
o=l2<<1
p=128
q=l0
h=b+4096
i=0
for{if base.B2i32(i==65)==0{d=q
e=0
for{if base.B2i32(e==p)==0{y=int32(*_u8(a,uint32(o)+uint32(_consts[158])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(o)+uint32(_consts[159])))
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
q=d+(l1-64)
h=h+p
i=i+1
continue
}
break
break
}
j=64
s=l3<<1
t=0
u=b+4096
k=b
l=t
for{if base.B2i32(j==l)==0{c=u
f=0
for{if base.B2i32(f==j)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
F=int32(*_u16(a,uint32(c+128)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[159])))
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
n=64
I=m.G0
v=16
g=I-v
m.G0=g
Fn27634(m,b,n,l4,l5,n,n,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+12416
return J-base.I32_wrap_i64(int64(uint64(w*w)>>12))
}
func Fn27718(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,h,q,r,e,i,j,c,k,z,A,B,C,D,s int32
var t,u,v,f,l,n,d,o,E,F,G,H,I,p,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-65792
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=256
e=l0<<(uint(h)%32)
i=b+32768
j=0
for{if 129!=j{c=0
k=128
for{if k!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
s=128
t=l3<<1
u=0
v=256
f=b+32768
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[158])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[159])))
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
p=128
J=m.G0
w=16
g=J-w
m.G0=g
Fn27713(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+65792
return K-base.I32_wrap_i64(int64(uint64(x*x)>>14))
}
func Fn27719(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-65792
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=256
e=l0<<(uint(h)%32)
i=b+32768
j=0
for{if 129!=j{c=0
k=128
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
s=128
t=l3<<1
u=0
v=256
f=b+32768
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[158])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[159])))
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
p=128
L=m.G0
w=16
g=L-w
m.G0=g
Fn27715(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>14)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+65792
return x
}
func Fn27720(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-65792
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=256
e=l0<<(uint(h)%32)
i=b+32768
j=0
for{if 129!=j{c=0
k=128
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
s=128
t=l3<<1
u=0
v=256
f=b+32768
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[158])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[159])))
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
p=128
L=m.G0
w=16
g=L-w
m.G0=g
Fn27717(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>14)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+65792
return x
}
func Fn27728(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,p,q,e,i,j,c,k,y,z,A,B,C,r int32
var s,t,f,l,n,d,o,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-33024
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=256
e=l0<<(uint(h)%32)
i=b+16384
j=0
for{if 65!=j{c=0
k=128
for{if k!=0{y=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(p)+uint32(_consts[159])))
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
t=256
f=b+16384
l=b
n=s
for{if base.B2i32(64==n)==0{d=0
o=128
for{if o!=0{D=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=128
I=m.G0
v=16
g=I-v
m.G0=g
Fn27713(m,int32(uint32(b)>>1),u,l4,l5,u,64,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+33024
return J-base.I32_wrap_i64(int64(uint64(w*w)>>13))
}
func Fn27729(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-33024
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=256
e=l0<<(uint(h)%32)
i=b+16384
j=0
for{if 65!=j{c=0
k=128
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[159])))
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
t=256
f=b+16384
l=b
n=s
for{if base.B2i32(64==n)==0{d=0
o=128
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=128
K=m.G0
v=16
g=K-v
m.G0=g
Fn27715(m,int32(uint32(b)>>1),u,l4,l5,u,64,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>13)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+33024
return w
}
func Fn27730(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-33024
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=256
e=l0<<(uint(h)%32)
i=b+16384
j=0
for{if 65!=j{c=0
k=128
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[159])))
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
t=256
f=b+16384
l=b
n=s
for{if base.B2i32(64==n)==0{d=0
o=128
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=128
K=m.G0
v=16
g=K-v
m.G0=g
Fn27717(m,int32(uint32(b)>>1),u,l4,l5,u,64,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>13)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+33024
return w
}
func Fn27737(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,q,r,e,i,j,c,k,y,z,A,B,C,l int32
var s,t,f,n,o,d,p,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-32896
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b+16384
j=0
for{if 129!=j{c=0
k=64
for{if k!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
l=128
s=l3<<1
t=0
f=b+16384
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=64
for{if p!=0{D=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[159])))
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
u=64
I=m.G0
v=16
g=I-v
m.G0=g
Fn27713(m,int32(uint32(b)>>1),u,l4,l5,u,128,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+32896
return J-base.I32_wrap_i64(int64(uint64(w*w)>>13))
}
func Fn27738(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,l int32
var s,t,f,n,o,d,p,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-32896
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b+16384
j=0
for{if 129!=j{c=0
k=64
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
l=128
s=l3<<1
t=0
f=b+16384
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=64
for{if p!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[159])))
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
u=64
K=m.G0
v=16
g=K-v
m.G0=g
Fn27715(m,int32(uint32(b)>>1),u,l4,l5,u,128,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>13)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+32896
return w
}
func Fn27739(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,l int32
var s,t,f,n,o,d,p,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-32896
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b+16384
j=0
for{if 129!=j{c=0
k=64
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
l=128
s=l3<<1
t=0
f=b+16384
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=64
for{if p!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[159])))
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
u=64
K=m.G0
v=16
g=K-v
m.G0=g
Fn27717(m,int32(uint32(b)>>1),u,l4,l5,u,128,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>13)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+32896
return w
}
func Fn27746(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,h,q,r,e,i,j,c,k,z,A,B,C,D,s int32
var t,u,v,f,l,n,d,o,E,F,G,H,I,p,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-16512
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b- -8192
j=0
for{if 65!=j{c=0
k=64
for{if k!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
s=64
t=l3<<1
u=0
v=128
f=b- -8192
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[158])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[159])))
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
p=64
J=m.G0
w=16
g=J-w
m.G0=g
Fn27713(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+16512
return K-base.I32_wrap_i64(int64(uint64(x*x)>>12))
}
func Fn27747(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-16512
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b- -8192
j=0
for{if 65!=j{c=0
k=64
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
s=64
t=l3<<1
u=0
v=128
f=b- -8192
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[158])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[159])))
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
p=64
L=m.G0
w=16
g=L-w
m.G0=g
Fn27715(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>12)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+16512
return x
}
func Fn27748(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-16512
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b- -8192
j=0
for{if 65!=j{c=0
k=64
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
s=64
t=l3<<1
u=0
v=128
f=b- -8192
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[158])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[159])))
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
p=64
L=m.G0
w=16
g=L-w
m.G0=g
Fn27717(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>12)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+16512
return x
}
func Fn27755(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,p,q,e,i,j,c,k,y,z,A,B,C,r int32
var s,t,f,l,n,d,o,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-8320
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=128
e=l0<<(uint(h)%32)
i=b+4096
j=0
for{if 33!=j{c=0
k=64
for{if k!=0{y=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(p)+uint32(_consts[159])))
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
t=128
f=b+4096
l=b
n=s
for{if base.B2i32(32==n)==0{d=0
o=64
for{if o!=0{D=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=64
I=m.G0
v=16
g=I-v
m.G0=g
Fn27713(m,int32(uint32(b)>>1),u,l4,l5,u,32,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+8320
return J-base.I32_wrap_i64(int64(uint64(w*w)>>11))
}
func Fn27756(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-8320
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=128
e=l0<<(uint(h)%32)
i=b+4096
j=0
for{if 33!=j{c=0
k=64
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[159])))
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
t=128
f=b+4096
l=b
n=s
for{if base.B2i32(32==n)==0{d=0
o=64
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=64
K=m.G0
v=16
g=K-v
m.G0=g
Fn27715(m,int32(uint32(b)>>1),u,l4,l5,u,32,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>11)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+8320
return w
}
func Fn27757(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-8320
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=128
e=l0<<(uint(h)%32)
i=b+4096
j=0
for{if 33!=j{c=0
k=64
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[159])))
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
t=128
f=b+4096
l=b
n=s
for{if base.B2i32(32==n)==0{d=0
o=64
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=64
K=m.G0
v=16
g=K-v
m.G0=g
Fn27717(m,int32(uint32(b)>>1),u,l4,l5,u,32,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>11)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+8320
return w
}
func Fn28042(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,o,p,q,h,i,d,e,y,z,A,r,B,C,j int32
var s,t,u,k,l,c,f,D,E,F,G,H,n,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-12416
m.G0=b
o=l2<<1
p=128
q=l0
h=b+4096
i=0
for{if base.B2i32(i==65)==0{d=q
e=0
for{if base.B2i32(e==p)==0{y=int32(*_u8(a,uint32(o)+uint32(_consts[158])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(o)+uint32(_consts[159])))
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
q=d+(l1-64)
h=h+p
i=i+1
continue
}
break
break
}
j=64
s=l3<<1
t=0
u=b+4096
k=b
l=t
for{if base.B2i32(j==l)==0{c=u
f=0
for{if base.B2i32(f==j)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
F=int32(*_u16(a,uint32(c+128)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[159])))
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
n=64
I=m.G0
v=16
g=I-v
m.G0=g
Fn28017(m,b,n,l4,l5,n,n,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+12416
return J-base.I32_wrap_i64(int64(uint64(w*w)>>12))
}
func Fn28044(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,l,n,o,h,i,d,e,z,A,B,p,C,D,q int32
var r,s,t,u,j,k,c,f,E,F,G,H,I,v,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-24704
m.G0=b
l=l2<<1
n=128
o=l0
h=b- -8192
i=0
for{if base.B2i32(i==129)==0{d=o
e=0
for{if base.B2i32(e==n)==0{z=int32(*_u8(a,uint32(l)+uint32(_consts[158])))
A=int32(*_u8(a,uint32(d)))
B=int32(*_u8(a,uint32(l)+uint32(_consts[159])))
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
o=d+(l1-64)
h=h+n
i=i+1
continue
}
break
break
}
q=64
r=128
s=l3<<1
t=0
u=b- -8192
j=b
k=t
for{if base.B2i32(r==k)==0{c=u
f=0
for{if base.B2i32(f==q)==0{E=int32(*_u16(a,uint32(c)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(c+r)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[159])))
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
v=64
J=m.G0
w=16
g=J-w
m.G0=g
Fn28017(m,b,v,l4,l5,v,128,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+24704
return K-base.I32_wrap_i64(int64(uint64(x*x)>>13))
}
func Fn28046(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,l,n,o,h,i,d,e,y,z,A,p,B,C,q int32
var r,s,t,j,k,c,f,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-24832
m.G0=b
l=l2<<1
n=256
o=l0
h=b- -8192
i=0
for{if base.B2i32(i==65)==0{d=o
e=0
for{if base.B2i32(e==n)==0{y=int32(*_u8(a,uint32(l)+uint32(_consts[158])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(l)+uint32(_consts[159])))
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
o=d+(l1-128)
h=h+n
i=i+1
continue
}
break
break
}
q=128
r=l3<<1
s=0
t=b- -8192
j=b
k=s
for{if base.B2i32(64==k)==0{c=t
f=0
for{if base.B2i32(f==q)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
F=int32(*_u16(a,uint32(c+256)))
G=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=128
I=m.G0
v=16
g=I-v
m.G0=g
Fn28017(m,b,u,l4,l5,u,64,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+24832
return J-base.I32_wrap_i64(int64(uint64(w*w)>>13))
}
func Fn28048(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,o,p,q,h,i,d,e,y,z,A,r,B,C,j int32
var s,t,u,k,l,c,f,D,E,F,G,H,n,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-49408
m.G0=b
o=l2<<1
p=256
q=l0
h=b+16384
i=0
for{if base.B2i32(i==129)==0{d=q
e=0
for{if base.B2i32(e==p)==0{y=int32(*_u8(a,uint32(o)+uint32(_consts[158])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(o)+uint32(_consts[159])))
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
q=d+(l1-128)
h=h+p
i=i+1
continue
}
break
break
}
j=128
s=l3<<1
t=0
u=b+16384
k=b
l=t
for{if base.B2i32(j==l)==0{c=u
f=0
for{if base.B2i32(f==j)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
F=int32(*_u16(a,uint32(c+256)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[159])))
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
n=128
I=m.G0
v=16
g=I-v
m.G0=g
Fn28017(m,b,n,l4,l5,n,n,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+49408
return J-base.I32_wrap_i64(int64(uint64(w*w)>>14))
}
func Fn28134(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,p,q,e,i,j,c,k,y,z,A,B,C,r int32
var s,t,f,l,n,d,o,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-8320
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=128
e=l0<<(uint(h)%32)
i=b+4096
j=0
for{if 33!=j{c=0
k=64
for{if k!=0{y=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(p)+uint32(_consts[159])))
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
t=128
f=b+4096
l=b
n=s
for{if base.B2i32(32==n)==0{d=0
o=64
for{if o!=0{D=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=64
I=m.G0
v=16
g=I-v
m.G0=g
Fn28062(m,int32(uint32(b)>>1),u,l4,l5,u,32,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+8320
return J-base.I32_wrap_i64(int64(uint64(w*w)>>11))
}
func Fn28135(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-8320
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=128
e=l0<<(uint(h)%32)
i=b+4096
j=0
for{if 33!=j{c=0
k=64
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[159])))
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
t=128
f=b+4096
l=b
n=s
for{if base.B2i32(32==n)==0{d=0
o=64
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=64
K=m.G0
v=16
g=K-v
m.G0=g
Fn28065(m,int32(uint32(b)>>1),u,l4,l5,u,32,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>11)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+8320
return w
}
func Fn28136(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-8320
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=128
e=l0<<(uint(h)%32)
i=b+4096
j=0
for{if 33!=j{c=0
k=64
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[159])))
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
t=128
f=b+4096
l=b
n=s
for{if base.B2i32(32==n)==0{d=0
o=64
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=64
K=m.G0
v=16
g=K-v
m.G0=g
Fn28067(m,int32(uint32(b)>>1),u,l4,l5,u,32,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>11)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+8320
return w
}
func Fn28140(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,h,q,r,e,i,j,c,k,z,A,B,C,D,s int32
var t,u,v,f,l,n,d,o,E,F,G,H,I,p,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-16512
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b- -8192
j=0
for{if 65!=j{c=0
k=64
for{if k!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
s=64
t=l3<<1
u=0
v=128
f=b- -8192
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[158])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[159])))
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
p=64
J=m.G0
w=16
g=J-w
m.G0=g
Fn28062(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+16512
return K-base.I32_wrap_i64(int64(uint64(x*x)>>12))
}
func Fn28141(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-16512
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b- -8192
j=0
for{if 65!=j{c=0
k=64
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
s=64
t=l3<<1
u=0
v=128
f=b- -8192
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[158])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[159])))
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
p=64
L=m.G0
w=16
g=L-w
m.G0=g
Fn28065(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>12)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+16512
return x
}
func Fn28142(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-16512
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b- -8192
j=0
for{if 65!=j{c=0
k=64
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
s=64
t=l3<<1
u=0
v=128
f=b- -8192
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[158])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[159])))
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
p=64
L=m.G0
w=16
g=L-w
m.G0=g
Fn28067(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>12)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+16512
return x
}
func Fn28146(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,q,r,e,i,j,c,k,y,z,A,B,C,l int32
var s,t,f,n,o,d,p,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-32896
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b+16384
j=0
for{if 129!=j{c=0
k=64
for{if k!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
l=128
s=l3<<1
t=0
f=b+16384
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=64
for{if p!=0{D=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[159])))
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
u=64
I=m.G0
v=16
g=I-v
m.G0=g
Fn28062(m,int32(uint32(b)>>1),u,l4,l5,u,128,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+32896
return J-base.I32_wrap_i64(int64(uint64(w*w)>>13))
}
func Fn28147(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,l int32
var s,t,f,n,o,d,p,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-32896
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b+16384
j=0
for{if 129!=j{c=0
k=64
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
l=128
s=l3<<1
t=0
f=b+16384
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=64
for{if p!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[159])))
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
u=64
K=m.G0
v=16
g=K-v
m.G0=g
Fn28065(m,int32(uint32(b)>>1),u,l4,l5,u,128,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>13)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+32896
return w
}
func Fn28148(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,l int32
var s,t,f,n,o,d,p,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-32896
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b+16384
j=0
for{if 129!=j{c=0
k=64
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
l=128
s=l3<<1
t=0
f=b+16384
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=64
for{if p!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[159])))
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
u=64
K=m.G0
v=16
g=K-v
m.G0=g
Fn28067(m,int32(uint32(b)>>1),u,l4,l5,u,128,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>13)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+32896
return w
}
func Fn28152(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,p,q,e,i,j,c,k,y,z,A,B,C,r int32
var s,t,f,l,n,d,o,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-33024
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=256
e=l0<<(uint(h)%32)
i=b+16384
j=0
for{if 65!=j{c=0
k=128
for{if k!=0{y=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(p)+uint32(_consts[159])))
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
t=256
f=b+16384
l=b
n=s
for{if base.B2i32(64==n)==0{d=0
o=128
for{if o!=0{D=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=128
I=m.G0
v=16
g=I-v
m.G0=g
Fn28062(m,int32(uint32(b)>>1),u,l4,l5,u,64,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+33024
return J-base.I32_wrap_i64(int64(uint64(w*w)>>13))
}
func Fn28153(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-33024
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=256
e=l0<<(uint(h)%32)
i=b+16384
j=0
for{if 65!=j{c=0
k=128
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[159])))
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
t=256
f=b+16384
l=b
n=s
for{if base.B2i32(64==n)==0{d=0
o=128
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=128
K=m.G0
v=16
g=K-v
m.G0=g
Fn28065(m,int32(uint32(b)>>1),u,l4,l5,u,64,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>13)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+33024
return w
}
func Fn28154(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-33024
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=256
e=l0<<(uint(h)%32)
i=b+16384
j=0
for{if 65!=j{c=0
k=128
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[159])))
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
t=256
f=b+16384
l=b
n=s
for{if base.B2i32(64==n)==0{d=0
o=128
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[158])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[159])))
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
u=128
K=m.G0
v=16
g=K-v
m.G0=g
Fn28067(m,int32(uint32(b)>>1),u,l4,l5,u,64,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>13)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+33024
return w
}
func Fn28158(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,h,q,r,e,i,j,c,k,z,A,B,C,D,s int32
var t,u,v,f,l,n,d,o,E,F,G,H,I,p,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-65792
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=256
e=l0<<(uint(h)%32)
i=b+32768
j=0
for{if 129!=j{c=0
k=128
for{if k!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
s=128
t=l3<<1
u=0
v=256
f=b+32768
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[158])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[159])))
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
p=128
J=m.G0
w=16
g=J-w
m.G0=g
Fn28062(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+65792
return K-base.I32_wrap_i64(int64(uint64(x*x)>>14))
}
func Fn28159(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-65792
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=256
e=l0<<(uint(h)%32)
i=b+32768
j=0
for{if 129!=j{c=0
k=128
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
s=128
t=l3<<1
u=0
v=256
f=b+32768
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[158])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[159])))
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
p=128
L=m.G0
w=16
g=L-w
m.G0=g
Fn28065(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>14)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+65792
return x
}
func Fn28160(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-65792
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=256
e=l0<<(uint(h)%32)
i=b+32768
j=0
for{if 129!=j{c=0
k=128
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[158])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[159])))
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
s=128
t=l3<<1
u=0
v=256
f=b+32768
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[158])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[159])))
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
p=128
L=m.G0
w=16
g=L-w
m.G0=g
Fn28067(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>14)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+65792
return x
}
func Fn28563(m*base.Module,l0 int32){a:=m.M
var b,c,h,i,d,e,j,f,k,l int32
var g,n float64
b= *_i32(a,uint32(l0)+12)
c=b<<3
if c!=0{h= *_i32(a,uint32(l0)+8)
base.MemoryFill(m,h,int32(0),c)
}else{}
i= *_i32(a,uint32(l0))
d=1
e=b-d
j= *_i32(a,uint32(l0)+12)
g= *_f64(a,uint32(i+e*(j+d)<<3))
if base.F64_gt(base.F64_abs(g),float64(1e-06))!=0{f=e<<3
k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+4)
n= *_f64(a,uint32(l+f))
*_f64(a,uint32(f+k))=base.F64_div(n,g)
}else{}
return
}
func Fn29151(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,g,h,i,f,j,k,c int32
d=0
b=l0+l2
e=int32(*_i8(a,uint32(b)+uint32(_consts[160])))
g= *_i32(a,uint32(l0+l2<<2)+uint32(_consts[161]))
if g<=e{c=d
}else{h=int32(*_u8(a,uint32(b)+uint32(_consts[162])))
if h!=0{c=d
}else{i=int32(*_i8(a,uint32(l0+l2*56+e<<3)+uint32(_consts[163])))
*_i32(a,uint32(l1))=i
f=1
j=int32(*_u8(a,uint32(b)+uint32(_consts[160])))
k=j+f
*_u8(a,uint32(b)+uint32(_consts[160]))=uint8(k)
c=f
}
}
return c
}
func Fn29219(m*base.Module,l0 int32,l1 int32,l2 int32){f:=m.M
var e,b,c,d,a,g int32
e=0
b=l0
c=e
d=e
for{if d!=2{a=0
for{if a==4{break
}
g=int32(*(*uint16)(unsafe.Add(f,uint32(b+a))))
*(*uint16)(unsafe.Add(f,uint32(a+(l2+c<<1))))=uint16(g)
a=a+2
continue
break
}
b=b+l1<<1
c=c+2
d=d+1
continue
}
break
break
}
return
}
func Fn29307(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var B,b,h,g,i,C,D,E,F,G,H,j,I,c,J,K int32
var L,N,O,e,P,Q,f,R,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,d,A int32
B=m.G0
b=B-16
m.G0=b
h= *_i32(a,uint32(l5))
if uint32(h)<=uint32(l0){}else{g=3
i=l2+l3<<(uint(g)%32)
C=int32(*_u16(a,uint32(i)))
D=int32(*_u16(a,uint32(l1)))
E=C+D
*_u16(a,uint32(b)+12)=uint16(E)
F=int32(*_u16(a,uint32(i)+2))
G=int32(*_u16(a,uint32(l1)+2))
H=F+G
*_u16(a,uint32(b)+14)=uint16(H)
j=b+12
I=m.G0
c=I-16
m.G0=c
J= *_i32(a,uint32(l4)+28)
K= *_i32(a,uint32(l4)+12)
L=int32(*_u8(a,uint32(l4)+8))
N=int32(*_u16(a,uint32(j)))
O=int32(*_u16(a,uint32(l4)+4))
e=(N-O)<<(uint(g)%32)
*_u16(a,uint32(c)+12)=uint16(e)
P=int32(*_u16(a,uint32(j)+2))
Q=int32(*_u16(a,uint32(l4)+6))
f=(P-Q)<<(uint(g)%32)
*_u16(a,uint32(c)+14)=uint16(f)
switch L{case 0:R=Fn29264(m,c+12,K,l4+16)
a=m.M
d=int32(uint32(R*J+256)>>9)
case 1:k=base.I32_extend16_s(f)
l=31
n=k>>(uint(l)%32)
o=base.I32_extend16_s(e)
p=o>>(uint(l)%32)
d=(k^n-n+(o^p-p))<<2
case 2:q=base.I32_extend16_s(f)
r=31
s=q>>(uint(r)%32)
t=base.I32_extend16_s(e)
u=t>>(uint(r)%32)
d=int32(uint32((q^s-s+(t^u-u))*15)>>3)
case 3:v=base.I32_extend16_s(f)
w=31
x=v>>(uint(w)%32)
y=base.I32_extend16_s(e)
z=y>>(uint(w)%32)
d=v^x-x+(y^z-z)
default:d=0
}
m.G0=c+16
A=d+l0
if uint32(h)<=uint32(A){}else{*_i32(a,uint32(l5))=A
*_i32(a,uint32(l6))=l3
}
}
m.G0=b+16
return
}
func Fn29409(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var b,a,d,c int32
b=255
if l1==b{c=b
goto b
}
switch l0{case 0:a=l0
goto a
case 1,2,4,5,7,8:c=b
goto b
case 3:goto c
case 6:goto d
case 9:goto e
default:}
switch l0-12{case 0:goto f
default:c=b
case 3:goto g
}
b:return c
a:d=int32(*(*uint8)(unsafe.Add(e,uint32(l1*6+a)+uint32(_consts[164]))))
c=d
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
func Fn29428(m*base.Module,l0 int32,l1 int32,l2 int64)int32{var a,c,d,l,n,e,f,g,h,i,b int32
var j,k,o int64
a=0
if l1==a{b=a
goto a
}
if l2<=0{b=a
goto a
}
if l0<=0{goto b
}
c=l0*100+l1
if 1024<=l1{goto c
}
e=c
f=l1
d:o=base.I64_div_s(l2*base.I64_extend_i32_s(f),base.I64_extend_i32_s(e))
g=base.I32_wrap_i64(o)
h=0
if h<g{goto e
}
i=h
f:b=i
a:return b
b:j=2147483647
if uint64(j)<=uint64(l2){goto g
}
k=l2
h:return base.I32_wrap_i64(k)
g:k=j
goto h
c:d=int32(uint32(l1)>>10)
l=base.I32_div_u_s(c,d)
n=base.I32_div_u_s(l1,d)
e=l
f=n
goto d
e:i=g
goto f
}
func Fn29441(m*base.Module,l0 int32,l1 int32,l2 int32)int32{g:=m.M
var e,b,c,h,i,f float64
var a,d int32
e=float64(0)
a=l0
b=e
d=0
c=e
for{if uint32(l1)<=uint32(a){break
}
if l2<=d{break
}
h= *(*float64)(unsafe.Add(g,uint32(a+32)))
i= *(*float64)(unsafe.Add(g,uint32(a+16)))
a=a+240
b=base.F64_add(b,h)
d=d+1
c=base.F64_add(c,i)
continue
break
}
if base.F64_lt(b,float64(0))!=0{f=float64(-1e-06)
}else{f=float64(1e-06)
}
return base.I32_trunc_sat_f64_s(base.F64_div(c,base.F64_add(b,f)))
}
func Fn29488(m*base.Module,l0 int32,l1 int32,l2 float64)int32{var c,d,b,a,e,f,g int32
var h float64
c=4
d=base.I32_trunc_sat_f64_s(base.F64_mul(l2,float64(0.125)))
if d<=c{b=c
}else{b=d
}
if 32<=b{a=32
}else{a=b
}
h=base.F64_mul(l2,base.F64_mul(base.F64_convert_i32_s(l0),base.F64_convert_i32_s(l1)))
if base.F64_le(h,float64(1.65888e+08))!=0{g=a
}else{e=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_div(base.F64_mul(h,float64(4)),float64(1.65888e+08)),float64(0.5)))
if e<a{f=a
}else{f=e
}
g=f
}
return g
}
func Fn29523(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{g:=m.M
var h,c,i,j,k,l,n,o,p,q,r int32
var s,t,f,u float64
var v,d,b,w,x,e,C,y,z,D,a,A,B int64
h=0
c=Fn27028(m,l0,h,l1)
g=m.M
i=c*c
if l2==h{f=base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_s(c),float64(0.0015)),float64(3.3)),base.F64_convert_i32_u(i))
goto c
}
s=base.F64_convert_i32_u(i)
t=base.F64_convert_i32_s(c)
if l2&254==2{f=base.F64_mul(base.F64_add(base.F64_mul(t,float64(0.0015)),float64(3.25)),s)
goto c
}
f=base.F64_mul(base.F64_add(base.F64_mul(t,float64(0.0015)),float64(3.2)),s)
c:v=base.I64_trunc_sat_f64_s(f)
if l8&-2==10{goto d
}
d=v
e:switch l1-8{case 0:b=d
goto a
default:p= -1
case 2:goto f
case 4:goto g
}
h:e=base.I64_extend_i32_s(p)
if l5==0{a=e
goto b
}
if l6!=0{a=e
goto b
}
if l7==0{a=e
goto b
}
q=2
C=int64(*(*int32)(unsafe.Add(g,uint32(l3<<(uint(q)%32))+uint32(_consts[165]))))
y=7
z=C*e>>(uint(y)%64)
D=int64(*(*int32)(unsafe.Add(g,uint32(l4<<(uint(q)%32))+uint32(_consts[166]))))
a=z*D>>(uint(y)%64)+z
b:A=2147483647
if A<=a{goto i
}
B=a
j:if a<=0{goto k
}
r=base.I32_wrap_i64(B)
l:return r
d:if l9!=1{goto m
}
u=float64(32)
n:d=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_mul(u,base.F64_convert_i64_s(v)),float64(0.0078125)))
goto e
m:j=72
k=base.I32_div_s((255-l0)*3,int32(4))
if uint32(j)<=uint32(k){goto o
}
l=k
p:if 256<l0{goto q
}
n=l|128
r:u=base.F64_convert_i32_u(n)
goto n
o:l=j
goto p
q:n=128
goto r
a:w=2147483647
if w<=b{goto s
}
x=b
t:if b<=0{goto u
}
o=base.I32_wrap_i64(x)
v:p=o
goto h
g:b=(d+128)>>8
goto a
f:b=(d+8)>>4
goto a
s:x=w
goto t
u:o=1
goto v
i:B=A
goto j
k:r=1
goto l
}
func Fn29534(m*base.Module,l0 int32,l1 float64)float64{b:=m.M
var c,d,e,a float64
c= *(*float64)(unsafe.Add(b,uint32(l0)+8))
d= *(*float64)(unsafe.Add(b,uint32(l0)+16))
e= *(*float64)(unsafe.Add(b,uint32(l0)+24))
a= *(*float64)(unsafe.Add(b,uint32(l0)))
return base.F64_add(base.F64_mul(base.F64_mul(l1,float64(0.5)),base.F64_add(base.F64_mul(l1,base.F64_add(base.F64_mul(l1,base.F64_sub(base.F64_add(base.F64_mul(base.F64_sub(c,d),float64(3)),e),a)),base.F64_sub(base.F64_add(base.F64_mul(d,float64(4)),base.F64_add(base.F64_add(a,a),base.F64_mul(c,float64(-5)))),e))),base.F64_sub(d,a))),c)
}
func Fn29540(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,r,s,b,c,l,f,n,t,g,o,u,v,w,d,p int32
var x,y,z,A,e,h,i,q,B,C,j int32
k=0
if l2!=4{j=k
goto a
}
r= *_i32(a,uint32(l1)+4048)
s= *_i32(a,uint32(r))
b=0
c=k
d:if b==2{j=c
goto a
}
if b!=0{goto e
}
l=1
f:if l==0{j=c
goto a
}
f= *_i32(a,uint32(l1)+4048)
n= *_i32(a,uint32(f))
t=int32(*_i8(a,uint32(n)+17))
g=3
o=int32(*_i8(a,uint32(n)+16))
u=int32(*_u8(a,uint32(l1)+4053))
if u==1{goto g
}
d=g
h:if 0<t{goto i
}
p=0
j:x=int32(*_u8(a,uint32(l1)+4052))
if x==1{goto k
}
e=g
l:h=p|b<<(uint(g)%32)&8
if d==e{goto b
}
if d==3{goto m
}
if e==3{goto b
}
i=h|3
c:if b!=0{goto n
}
q=20
o:B=int32(*_u8(a,uint32(s+q)))
C= *_i32(a,uint32(l0+31608+i*12+B<<2))
b=b+1
c=C+c
goto d
a:return j
e:l=l3
goto f
g:v= *_i32(a,uint32(f-4))
w=Fn27145(m,v,b,o)
a=m.M
d=w
goto h
i:p=4
goto j
k:y= *_i32(a,uint32(l1)+8)
z= *_i32(a,uint32(f-y<<2))
A=Fn27145(m,z,b,o)
a=m.M
e=A
goto l
b:i=h+d
goto c
m:i=h+e
goto c
n:q=22
goto o
}
func Fn29607(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,k,a,s,t,f,l,e,n,g,o,h,i,p,j int32
var q,r int32
c=int32(*(*int8)(unsafe.Add(b,uint32(l1))))
d=int32(*(*int8)(unsafe.Add(b,uint32(l1)+1)))
if d<=0{f=c
goto a
}
k=5
if base.B2i32(c<k)&base.B2i32(uint32(k)<=uint32(d))!=0{goto b
}
a=0
d:if a==9{goto b
}
s=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[167]))))
if s==c&255{goto e
}
f:a=a+1
goto d
g:l=1
switch l2-18{case 0,3:e=l
goto c
case 1,2:goto h
default:}
if l2==14{e=l
goto c
}
h:e=base.B2i32(l2==22)
c:n=3
g=int32(*(*uint8)(unsafe.Add(b,uint32(l0+base.I32_extend8_s(f))+uint32(_consts[168]))))
o=g-e
if n<=o{goto i
}
h=o
j:i=1
if uint32(g)<=uint32(i){goto k
}
p=h
l:if l2&247!=16{goto m
}
j=p
n:if 2<uint32(g){goto o
}
q=j
p:if e!=0{goto q
}
r=j
r:return r
a:goto g
b:f=d<<2+c-13
goto a
s:f=a+20
goto a
e:t=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[169]))))
if t==d&255{goto s
}
goto f
i:h=n
goto j
k:p=i
goto l
m:j=i
goto n
o:q=h
goto p
q:r=q
goto r
}
func Fn29641(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b int32
var j int64
c= *_i32(a,uint32(l0)+uint32(_consts[170]))
if c!=1{goto a
}
d= *_i32(a,uint32(l0)+uint32(_consts[171]))
if d<11{goto a
}
e= *_i32(a,uint32(l0)+uint32(_consts[172]))
if e==0{goto a
}
f= *_i32(a,uint32(l0)+uint32(_consts[173]))
if 2<f{b=1
goto b
}
g= *_i32(a,uint32(l0)+uint32(_consts[174]))
if g==0{goto a
}
j= *_i64(a,uint32(l0)+uint32(_consts[175]))
if 1199<uint64(j){goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[176]))
if 4<h{b=0
goto b
}
i= *_i32(a,uint32(l0)+uint32(_consts[177]))
b=base.B2i32(uint32(l1)<4000)&base.B2i32(98<i)
b:return b
a:return 0
}
func Fn29808(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,g,h,i,j,b,k,l,n,c,o,d,p,e int32
f=l3
g= *_i32(a,uint32(l0)+uint32(_consts[178]))
if g<=l2{}else{h= *_i32(a,uint32(l0)+uint32(_consts[179]))
if h<=l1{}else{i= *_i32(a,uint32(l0)+uint32(_consts[180]))
j= *_i32(a,uint32(l0)+uint32(_consts[181]))
b=2
k= *_i32(a,uint32(l0)+uint32(_consts[182]))
l= *_i32(a,uint32(l0)+uint32(_consts[183]))
n=int32(*_u8(a,uint32(l0)+uint32(_consts[184])))
c=int32(*_u8(a,uint32(n)+uint32(_consts[185])))
o=base.I32_div_s(l1,c)
d=160
p=base.I32_div_s(l2,c)
e=k+l*o*d+p*d
*_i32(a,uint32(i+j*l1<<(uint(b)%32)+l2<<(uint(b)%32)))=e
*_u8(a,uint32(e))=uint8(f)
}
}
return
}
func Fn29857(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,d,f,b,i,j,g,k,l,e,h int32
if 0<l2{a=l0
d=l1
f=l2
for{b=int32(*(*uint8)(unsafe.Add(c,uint32(d))))
if b==255{}else{if b==0{i=0
*(*uint8)(unsafe.Add(c,uint32(a)))=uint8(i)
}else{if l3!=0{j=base.I32_div_u_s(int32(-16777216),b)
g=j
}else{g=b*65793
}
k=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
l=int32(uint32(g*k+8388608)>>24)
*(*uint8)(unsafe.Add(c,uint32(a)))=uint8(l)
}
}
e=1
h=f-e
if h!=0{a=a+e
d=d+e
f=h
continue
}
break
break
}
}else{}
return
}
func Fn29960(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){g:=m.M
var a,b,h,c,i,d,j,e,f,k int32
if 0<l2{a=l0
b=l1-4
h=l2
c=l3
for{i= *(*int32)(unsafe.Add(g,uint32(a)))
d= -16711936
j= *(*int32)(unsafe.Add(g,uint32(b)))
e=16711935
*(*int32)(unsafe.Add(g,uint32(c)))=(i&d+j&d)&d|(i&e+j&e)&e
f=4
k=h-1
if k!=0{a=a+f
b=b+f
h=k
c=c+f
continue
}
break
break
}
}else{}
return
}
func Fn29961(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){g:=m.M
var a,b,h,c,i,d,j,e,f,k int32
if 0<l2{a=l0
b=l1+4
h=l2
c=l3
for{i= *(*int32)(unsafe.Add(g,uint32(a)))
d= -16711936
j= *(*int32)(unsafe.Add(g,uint32(b)))
e=16711935
*(*int32)(unsafe.Add(g,uint32(c)))=(i&d+j&d)&d|(i&e+j&e)&e
f=4
k=h-1
if k!=0{a=a+f
b=b+f
h=k
c=c+f
continue
}
break
break
}
}else{}
return
}
func Fn29962(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){g:=m.M
var a,b,h,c,i,d,j,e,f,k int32
if 0<l2{a=l0
b=l1
h=l2
c=l3
for{i= *(*int32)(unsafe.Add(g,uint32(a)))
d= -16711936
j= *(*int32)(unsafe.Add(g,uint32(b)))
e=16711935
*(*int32)(unsafe.Add(g,uint32(c)))=(i&d+j&d)&d|(i&e+j&e)&e
f=4
k=h-1
if k!=0{a=a+f
b=b+f
h=k
c=c+f
continue
}
break
break
}
}else{}
return
}
func Fn30094(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){d:=m.M
var e,a,f,b,c,g,h,i,j,k,l int32
if 0<l2{e=l0-4
a=l1
f=l2
b=l3
for{c=4
g=e+c
h= *(*int32)(unsafe.Add(d,uint32(g)))
i= *(*int32)(unsafe.Add(d,uint32(a)+4))
j= -16711936
k=16711935
*(*int32)(unsafe.Add(d,uint32(b)))=(h|16711680-i&j)&j|(h|65280-i&k)&k
l=f-1
if l!=0{e=g
a=a+c
f=l
b=b+c
continue
}
break
break
}
}else{}
return
}
func Fn30095(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){d:=m.M
var e,a,f,b,c,g,h,i,j,k,l int32
if 0<l2{e=l0-4
a=l1
f=l2
b=l3
for{c=4
g=e+c
h= *(*int32)(unsafe.Add(d,uint32(g)))
i= *(*int32)(unsafe.Add(d,uint32(a)))
j= -16711936
k=16711935
*(*int32)(unsafe.Add(d,uint32(b)))=(h|16711680-i&j)&j|(h|65280-i&k)&k
l=f-1
if l!=0{e=g
a=a+c
f=l
b=b+c
continue
}
break
break
}
}else{}
return
}
func Fn30100(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b,d,e int32
a=base.I32_div_s(l1,l0)
b=l1-a*l0
if 7<a{goto a
}
if!(8<b){d=int32(*(*uint8)(unsafe.Add(c,uint32(a<<4|8-b)+uint32(_consts[186]))))
return d+1
}
a:if 6<a{goto b
}
if!(b<=l0-8){e=int32(*(*uint8)(unsafe.Add(c,uint32(l0-b+a<<4)+uint32(_consts[187]))))
return e+1
}
b:return l1+120
}
func Fn30150(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
var g,h,i int64
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l0)+20)
if uint32(b)<uint32(c){*_i32(a,uint32(l0)+16)=b+1
d= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=d+8
g=int64(*_u8(a,uint32(b)))
h= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=g|h<<8
return
}
e= *_i32(a,uint32(l0)+28)
if e==0{*_i32(a,uint32(l0)+28)=1
i= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=i<<8
f= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=f+8
return
}
*_i32(a,uint32(l0)+12)=0
return
}
func Fn30177(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var w,x,y,g,h,i,j,c,b,z,A,B,k,l,n,o int32
var p,d,C,e,q,r,s,D,E,F,f,t,u,v,G,H int32
w=m.G0
x=m.G4
if w-x<65536{goto a
}
y=m.G0
m.G0=y-32
g= *_i32(a,uint32(l0)+8)
if 0<=g{goto b
}
u=l0
v=l3
c:G= *_i32(a,uint32(u)+4)
*_u8(a,uint32(l2+G))=uint8(v)
H=m.G0
m.G0=H+32
return
a:base.Wasm_trap_unreachable()
for{}
b:h=l0
i=l3
j=g
d:c=l1+j<<4
b=i+1
z=m.G0
A=m.G4
if z-A<65536{goto e
}
B=m.G0
m.G0=B-32
k= *_i32(a,uint32(c)+8)
if 0<=k{goto f
}
r=c
s=b
g:D= *_i32(a,uint32(r)+4)
*_u8(a,uint32(l2+D))=uint8(s)
E=m.G0
m.G0=E+32
F= *_i32(a,uint32(h)+12)
f=l1+F<<4
t= *_i32(a,uint32(f)+8)
if 0<=t{h=f
i=b
j=t
goto d
}
u=f
v=b
goto c
e:base.Wasm_trap_unreachable()
for{}
f:l=c
n=b
o=k
h:p=4
d=n+1
Fn30177(m,l1+o<<(uint(p)%32),l1,l2,d)
a=m.M
C= *_i32(a,uint32(l)+12)
e=l1+C<<(uint(p)%32)
q= *_i32(a,uint32(e)+8)
if 0<=q{l=e
n=d
o=q
goto h
}
r=e
s=d
goto g
}
func Fn30330(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,b,c,h,i,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+176)
if g==0{goto b
}
c:j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+336)
if l1!=0{goto d
}
e: *_i32(a,uint32(b)+28)=l1
*_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+4)=19194
goto c
d:c= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+20)=4
h= *_i32(a,uint32(c))
m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
i=m.ExcPending
if i==0{goto e
}
return
}
func Fn30332(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,b,c,h,i,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+176)
if g==0{goto b
}
c:j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+336)
if l1!=0{goto d
}
e: *_i32(a,uint32(b)+28)=l1
*_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+8)=19196
goto c
d:c= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+20)=4
h= *_i32(a,uint32(c))
m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
i=m.ExcPending
if i==0{goto e
}
return
}
func Fn30334(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,b,c,h,i,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+176)
if g==0{goto b
}
c:j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+336)
if l1!=0{goto d
}
e: *_i32(a,uint32(b)+28)=l1
*_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=19198
goto c
d:c= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+20)=4
h= *_i32(a,uint32(c))
m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
i=m.ExcPending
if i==0{goto e
}
return
}
func Fn30726(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,b,c,g,h,i,j,k int32
if l0==0{goto c
}
if l2==0{goto d
}
d= *_i32(a,uint32(l0)+16)
if uint32(d)<=uint32(l1){goto e
}
e= *_i32(a,uint32(l0)+96)
f= *_i32(a,uint32(e)+12)
b= *_i32(a,uint32(f)+84)
if b!=0{goto f
}
g:h= *_i32(a,uint32(l0)+84)
i=Fn30727(m,l0,l1,2307)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=0{goto a
}
k= *_i32(a,uint32(h- -64))
*_i32(a,uint32(l2))=k
a:return
c:return
d:return
e:return
f:c=m.T0[b].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,1,2051,l2)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if c==0{goto a
}
if c&255!=7{goto a
}
goto g
b:return
}
func Fn30728(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,d,h,b,i,c,j int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
if l1<=0{goto c
}
h= *_i32(a,uint32(l0)+4)
b=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
if b==0{goto e
}
if l1!=0{goto f
}
g: *_i32(a,uint32(l2))=0
c=b
a:j=m.G0
m.G0=j+32
return c
b:base.Wasm_trap_unreachable()
for{}
c:if l1!=0{goto h
}
d=0
i: *_i32(a,uint32(l2))=d
c=0
goto a
h:d=6
goto i
d:return 0
e: *_i32(a,uint32(l2))=64
c=0
goto a
f:base.MemoryFill(m,b,int32(0),l1)
goto g
}
func Fn30804(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,c,j,d,e,f,k,l,n,b,o int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
c=85
if l1<0{b=c
goto a
}
j= *_i32(a,uint32(l0)+8)
d=j+l1
e= *_i32(a,uint32(l0)+20)
if e!=0{goto c
}
n= *_i32(a,uint32(l0)+4)
if uint32(n)<uint32(d){b=c
goto a
}
d: *_i32(a,uint32(l0)+8)=d
b=0
a:o=m.G0
m.G0=o+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:f=0
k=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,d,f,f)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
if k==0{goto d
}
b=c
goto a
e:return 0
}
func Fn31148(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,h,i,b,e,f,j,k,l,n,o,p,g int32
c=0
d= *_i32(a,uint32(l0)+420)
if c<d{goto b
}
c:return 0
b:h= *_i32(a,uint32(l0)+424)
i=int32(*_u8(a,uint32(l1)))
b=c
e=d
d:f= *_i32(a,uint32(b+h))
j=int32(*_u8(a,uint32(f)))
if i!=j{goto a
}
k=Fn37990(m,l1,f)
a=m.M
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+428)
n= *_i32(a,uint32(l+b))
o=Fn37981(m,n,0,10)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
return o
a:g=e-1
if g!=0{b=b+4
e=g
goto d
}
goto c
e:return 0
}
func Fn31228(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,g,h,i,d,j,k,l,n,e int32
f=0
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b)+12)
g=8
h=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(g)%32))^base.I32_rotr(c,g)
if uint32(l1)<uint32(h){e=f
}else{i=l1-h
d= *_i32(a,uint32(b)+16)
j=8
if uint32(int32(uint32((d^base.I32_rotr(d,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(d,j))<=uint32(i){e=f
}else{k=b+20+i<<1
l=int32(*_u8(a,uint32(k)))
n=int32(*_u8(a,uint32(k)+1))
e=l<<8|n
}
}
return e
}
func Fn31266(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,b,k,c,d,l,n,e,o,p,f,g,q int32
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
b= *_i32(a,uint32(l0)+28)
k= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(k)+24)
if c!=0{goto c
}
d:n= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(n)+24)
if e==0{goto e
}
o=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=o
f:g=f
g:q=m.G0
m.G0=q+32
return g
b:base.Wasm_trap_unreachable()
for{}
c:d=m.T0[c].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d!= -1{f=d
goto f
}
goto d
a:return 0
e:g= -1
goto g
}
func Fn31269(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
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
d= *_i32(a,uint32(l)+32)
if d!=0{goto c
}
e=b
d:f= *_i32(a,uint32(k)+32)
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
c:n=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,c,l1,l2)
a=m.M
o=m.ExcPending
if o==0{e=n
goto d
}
a:return 0
e:p=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=p
goto f
}
func Fn31270(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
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
d= *_i32(a,uint32(l)+36)
if d!=0{goto c
}
e=b
d:f= *_i32(a,uint32(k)+36)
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
c:n=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,c,l1,l2)
a=m.M
o=m.ExcPending
if o==0{e=n
goto d
}
a:return 0
e:p=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=p
goto f
}
func Fn31272(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,b,i,g,h,j,k,l,c int32
d=142
e=int32(*_u16(a,uint32(l0)+152))
if e==0{c=d
goto a
}
f= *_i32(a,uint32(l0)+156)
b=f
b:i= *_i32(a,uint32(b))
if l1==i{goto c
}
d:h=b+16
if uint32(h)<uint32(f+e<<4){b=h
goto b
}
c=d
a:return c
e:if l3!=0{goto f
}
g:j= *_i32(a,uint32(b+8))
k=Fn30803(m,l2,j)
a=m.M
l=m.ExcPending
if l!=0{goto h
}
c=k
goto a
c:g= *_i32(a,uint32(b+12))
if g!=0{goto e
}
goto d
f: *_i32(a,uint32(l3))=g
goto g
h:return 0
}
func Fn31320(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,c,f,g,h,d,i,j,b int32
e=l3
c=0
f= *_i32(a,uint32(l0)+36)
if uint32(l1)<uint32(f){b=c
}else{g= *_i32(a,uint32(l0)+80)
h= *_i32(a,uint32(l0)+84)
if uint32(g+h-3)<uint32(l1){b=c
}else{d=int32(*_u8(a,uint32(l1)))
if 2<uint32(d){b=c
}else{*_i32(a,uint32(l2))=d
i=int32(*_u8(a,uint32(l1)+2))
j=int32(*_u8(a,uint32(l1)+1))
*_i32(a,uint32(l2)+12)=l1+3
*_u8(a,uint32(l2)+16)=uint8(e)
*_i32(a,uint32(l2)+8)=0
*_i32(a,uint32(l2)+4)=i|j<<8
b=1
}
}
}
return b
}
func Fn31350(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var g,a,d,h,e,i,f,j,k,l,n,c int32
g=m.G0
a=g-16
m.G0=a
d=Fn31351(m,l0,9167335,a)
b=m.M
h=m.ExcPending
if h!=0{goto b
}
if d!=0{c=d
goto a
}
e=Fn31351(m,l0,9282012,a+8)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
if e!=0{c=e
goto a
}
f=6
j= *(*int32)(unsafe.Add(b,uint32(a)))
if j!=1{c=f
goto a
}
k= *(*int32)(unsafe.Add(b,uint32(a)+8))
if k!=1{c=f
goto a
}
l= *(*int32)(unsafe.Add(b,uint32(a)+12))
*(*int32)(unsafe.Add(b,uint32(l1)))=l
n= *(*int32)(unsafe.Add(b,uint32(a)+4))
*(*int32)(unsafe.Add(b,uint32(l2)))=n
c=0
a:m.G0=a+16
return c
b:return 0
}
func Fn31486(m*base.Module,l0 int32){a:=m.M
var d,b,f,g,e,h,i,j,k int32
var c int64
_=f
d= *_i32(a,uint32(l0)+28)
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c:i= *_i32(a,uint32(l0)+20)
if i==0{goto d
}
e:return
b:f=Fn15010(m,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
e=0
*_i32(a,uint32(b)+52)=e
c=0
*_i64(a,uint32(b)+44)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+16)=e
Fn30730(m,d,b)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l0)+12)=0
goto c
}
a:return
d:j= *_i32(a,uint32(l0))
Fn30730(m,d,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0))=0
goto e
}
func Fn31557(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,f,c,b,o,g,p,d,e,h,i,j,k,l int32
n= *_i32(a,uint32(l1))
f=n+1
c= *_i32(a,uint32(l0)+16)
if uint32(c)<uint32(f){goto b
}
b=c
c:o= *_i32(a,uint32(l0)+20)
g=o+c
if uint32(b)<uint32(g){goto d
}
a:j=0
k=j
l=j
e: *_i32(a,uint32(l1))=k
return l
b:b=f
goto c
d:p= *_i32(a,uint32(l0)+24)
d=p+b<<1
e=b
f:h=int32(*_u16(a,uint32(d)))
if h!=0{k=e
l=h
goto e
}
i=e+1
if g!=i{d=d+2
e=i
goto f
}
goto a
goto a
}
func Fn31616(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,h,d,i,e,j,k,l,n,o,p,c,q,f int32
var r,s,t,u int64
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l1))
d=Fn31610(m,b,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d==0{goto d
}
f=d
e:m.G0=b+16
return f
a:return 0
d:e=Fn31615(m,l0,l1,0,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if e!=0{c=e
goto b
}
k= *_i32(a,uint32(b))
if k!=0{goto f
}
c:r= *_i64(a,uint32(b)+8)
s= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=s
t= *_i64(a,uint32(b))
u= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=u
*_i64(a,uint32(l2))=t
*_i64(a,uint32(l2)+8)=r
c=0
b:Fn31597(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=c
goto e
g:o=Fn31595(m,l1,b,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=o
goto b
f:l= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(l1)+8)
if l!=n{goto g
}
goto c
goto c
}
func Fn31779(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
if base.B2i32(l1!=23)&base.B2i32(l1!=2)==0{goto c
}
Fn31703(m,l0,l1,l2,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return
c:if l2==0{goto b
}
b=Fn31686(m,l0,5,l3)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l3))
if 0<d{goto b
}
e=Fn31686(m,l0,20,l3)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l3))
if 0<g{goto b
}
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+228)
m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,e-b-2440587,b,l2,l3)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
}
func Fn31918(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,i,b,c,e,f,j,k,g,h,l int32
d=l1
i=m.G0
b=i-16
m.G0=b
c= *_i32(a,uint32(l0)+112)
if c==0{goto a
}
e=0
f=base.B2i32(d==e)
j=int32(*_u8(a,uint32(c)+448))
if j==e{goto b
}
c: *_u8(a,uint32(l0)+97)=uint8(d)
g= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(g)+452)=f
h=0
*_u8(a,uint32(g)+448)=uint8(h)
*_i32(a,uint32(b)+12)=h
Fn31908(m,l0,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
a:m.G0=b+16
return
b:k= *_i32(a,uint32(c)+452)
if k==f{goto a
}
goto c
d:return
}
func Fn31977(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
_=q
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e+ -64
m.G0=b
f= *_i32(a,uint32(l2))
if 0<f{goto b
}
g= *_i32(a,uint32(l0)+112)
if g==0{goto d
}
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+156)
j=m.T0[i].(func(*base.Module,int32)int32)(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn32682(m,b,l1,j,0,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+284)
m.T0[o].(func(*base.Module,int32,int32,int32))(m,l0,b,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn35521(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l2))=7
goto b
a:return
}
func Fn31980(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,b,h,e,d,f,i int32
g=m.G0
c=g-16
m.G0=c
b= *_i32(a,uint32(l0)+112)
if b==0{goto a
}
h= *_i32(a,uint32(b)+76)
if l1==h{goto a
}
e=999
if e<=l1{goto c
}
d=l1
d:f= *_i32(a,uint32(b)+92)
if f<0{goto b
}
if f<=d{goto b
}
*_i32(a,uint32(b)+92)=d
b: *_i32(a,uint32(b)+76)=d
*_i32(a,uint32(c)+12)=0
Fn31908(m,l0,c+12)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
a:m.G0=c+16
return
c:d=e
goto d
e:return
}
func Fn32012(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,c,l,n,o,p,q,r int32
_,_=j,p
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25840732
b= *_i32(a,uint32(l0)+140)
if b!=0{goto d
}
e:j=Fn35521(m,l0+72)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c= *_i32(a,uint32(l0)+68)
if c!=0{goto f
}
b:p=Fn35521(m,l0+4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=m.G0
m.G0=r+32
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
a:return 0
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
func Fn32218(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{a:=m.M
var h,i,j,k,b,l,n,o,p,q,c int32
var d,e,f,g int64
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+228)
d=m.T0[i].(func(*base.Module,int32,int32,int32)int64)(m,l0,l1,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l3))
if 0<k{goto b
}
if 0<l2{goto c
}
g=d
d:return g
a:return 0
b:return 0
c:e=d
b=0
e:l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l)+164)
o=m.T0[n].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,b,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l3))
if 0<q{goto f
}
f=e+base.I64_extend_i32_s(o)
c=b+1
if l2!=c{e=f
b=c
goto e
}
g=f
goto d
f:return 0
}
func Fn32265(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,c,g,h,i,j,k,l,n,o,p int32
_,_=j,l
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25849140
b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
d:p=m.G0
m.G0=p+32
return l0
b:base.Wasm_trap_unreachable()
for{}
c:c= *_i32(a,uint32(b)+140)
if c!=0{goto e
}
f:j=Fn34827(m,b+72)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn34827(m,b+4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn33742(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
e:g= *_i32(a,uint32(c))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,c)
a=m.M
i=m.ExcPending
if i==0{goto f
}
a:return 0
}
func Fn32500(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,d,b,e,c,f,l,g,h,i,j int32
k=int32(*_u8(a,uint32(l1)+60))
if k!=1{d=65535
g=65534
h=d
i=d
j=0
}else{b=int32(*_i16(a,uint32(l1)+56))
e=int32(*_u16(a,uint32(l1)+728))
if base.I32_extend16_s(e)<=0{c=b
}else{c=e
}
if 0<b{f=b
}else{f=c
}
l= *_i32(a,uint32(l1)+88)
g=l
h=f
i=c
j=5
}
*_i32(a,uint32(l0)+8)=j
*_u16(a,uint32(l0)+4)=uint16(g)
*_u16(a,uint32(l0)+2)=uint16(i)
*_u16(a,uint32(l0))=uint16(h)
return
}
func Fn32504(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,f,g,c,d,h,e,i int32
var j int64
b=l2
f=int32(*_u8(a,uint32(l1)+8))
if f==1{goto b
}
c=int32(*_i16(a,uint32(l1)))
if 999<uint32(b){goto a
}
if b<c{goto a
}
d=0
*_u8(a,uint32(l0)+4)=uint8(d)
*_u16(a,uint32(l0)+2)=uint16(b)
*_u16(a,uint32(l0))=uint16(c)
*_u8(a,uint32(l0)+8)=uint8(d)
return
b:g= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=g
j= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=j
return
a:if b!= -1{i=1
*_u8(a,uint32(l0)+8)=uint8(i)
*_i32(a,uint32(l0))=65810
return
}
h= -1
e=0
*_u8(a,uint32(l0)+4)=uint8(e)
*_u16(a,uint32(l0)+2)=uint16(h)
*_u16(a,uint32(l0))=uint16(c)
*_u8(a,uint32(l0)+8)=uint8(e)
return
}
func Fn32505(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,b,c,g,h,i,j,d,k,l,n int32
e= *_i32(a,uint32(l2))
if e<=0{goto b
}
c:return
b:f=int32(*_u8(a,uint32(l0)+8))
if f==1{goto d
}
b=int32(*_i16(a,uint32(l0)+2))
if b== -1{goto e
}
h=int32(*_u8(a,uint32(l0)+4))
if h!=1{goto a
}
i= *_i32(a,uint32(l1)+8)
j= *_i32(a,uint32(l1)+12)
if i+j-1<=b{goto a
}
*_i32(a,uint32(l2))=1
a:d=int32(*_i16(a,uint32(l0)))
k= *_i32(a,uint32(l1)+36)
if k<d{goto f
}
g:l=int32(*_i16(a,uint32(l0)+2))
Fn32401(m,l1,l)
a=m.M
n=m.ExcPending
if n!=0{goto h
}
goto c
d: *_i32(a,uint32(l2))=1
return
e:c=int32(*_i16(a,uint32(l0)))
g= *_i32(a,uint32(l1)+36)
if g<c{goto i
}
j:return
i: *_i32(a,uint32(l1)+36)=c
goto j
f: *_i32(a,uint32(l1)+36)=d
goto g
h:return
}
func Fn32604(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,c,g,h,i,j int32
d=m.G0
b=d-16
m.G0=b
if l0!=l1{goto c
}
d:m.G0=b+16
return
c:e= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=e
f= *_i32(a,uint32(l1)+4)
if f!=0{goto e
}
*_i32(a,uint32(l0)+4)=0
f:j= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=j
goto d
e: *_i32(a,uint32(b)+12)=0
c=Fn34278(m,88)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c!=0{goto g
}
b: *_i32(a,uint32(l0)+4)=c
goto f
a:return
g:h= *_i32(a,uint32(l1)+4)
Fn32750(m,c,h,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn32710(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,e,f,c,g,h int32
b=int32(*_i16(a,uint32(l0)+4))
if l1!=0{goto a
}
if b&1==0{goto a
}
d=int32(*_u8(a,uint32(l0)+4))
if d&1!=0{goto b
}
c:return
a:f= *_i32(a,uint32(l0)+8)
if b<0{goto d
}
c=b>>5
e:if uint32(l1)<uint32(c){goto f
}
g:return
b:e=2
*_u16(a,uint32(l0)+4)=uint16(e)
goto c
d:c=f
goto e
f:if l1<=1023{goto h
}
*_i32(a,uint32(l0)+8)=l1
h=b|65504
*_u16(a,uint32(l0)+4)=uint16(h)
i:goto g
h:g=b&31|l1<<5
*_u16(a,uint32(l0)+4)=uint16(g)
goto i
}
func Fn32801(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,c,b,h,i,j,k,l,d,n,o,p,q,r int32
var s,t,u,v int32
_,_=q,u
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
c=g-48
m.G0=c
b=Fn15043(m,l1,25987672,25987892,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+40)
k=m.T0[j].(func(*base.Module,int32)int32)(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=Fn34399(m,c+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b))
p= *_i32(a,uint32(o)+48)
q=m.T0[p].(func(*base.Module,int32,int32)int32)(m,b,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn32783(m,d,k,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn34397(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
m.G0=c+48
return s
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn32870(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,b,g,c,d,h,i,j,k,l int32
_=k
e=l2
f=2
*_u16(a,uint32(l0)+8)=uint16(f)
*_i32(a,uint32(l0)+4)=26254004
*_i32(a,uint32(l0))=25864188
b=Fn34834(m,11)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+68)=b
c=l0+4
d=l1+388
h=Fn35426(m,b,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto c
}
k=Fn35527(m,c,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b: *_u8(a,uint32(l0)+72)=uint8(e)
*_i32(a,uint32(l0))=25864368
return l0
a:return 0
c:Fn35503(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn32881(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,b,g,c,d,h,i,j,k,l int32
_=k
e=l2
f=2
*_u16(a,uint32(l0)+8)=uint16(f)
*_i32(a,uint32(l0)+4)=26254004
*_i32(a,uint32(l0))=25864188
b=Fn34834(m,12)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+68)=b
c=l0+4
d=l1+452
h=Fn35426(m,b,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto c
}
k=Fn35527(m,c,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b: *_u8(a,uint32(l0)+72)=uint8(e)
*_i32(a,uint32(l0))=25864588
return l0
a:return 0
c:Fn35503(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn32883(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,b,g,c,d,h,i,j,k,l int32
_=k
e=l2
f=2
*_u16(a,uint32(l0)+8)=uint16(f)
*_i32(a,uint32(l0)+4)=26254004
*_i32(a,uint32(l0))=25864188
b=Fn34834(m,16)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+68)=b
c=l0+4
d=l1+1796
h=Fn35426(m,b,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto c
}
k=Fn35527(m,c,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b: *_u8(a,uint32(l0)+72)=uint8(e)
*_i32(a,uint32(l0))=25864632
return l0
a:return 0
c:Fn35503(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn32927(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,q,r,s,t,h,u,v,w,x,y,c,z,i,A,B int32
var C,D,E,j,F,k,G,l,d,H,e,n,I,o,J,b int32
var K,L,N,O,f,p,P int32
g=0
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
m.G0=s-32
if l0==l1{goto d
}
t= *_i32(a,uint32(l0))
h=4
u= *_i32(a,uint32(t-h))
v= *_i32(a,uint32(u)+4)
w= *_i32(a,uint32(l1))
x= *_i32(a,uint32(w-h))
y= *_i32(a,uint32(x)+4)
if v!=y{f=g
goto b
}
c=0
z= *_i32(a,uint32(l0))
i=4
A= *_i32(a,uint32(z-i))
B= *_i32(a,uint32(A)+4)
C= *_i32(a,uint32(l1))
D= *_i32(a,uint32(C-i))
E= *_i32(a,uint32(D)+4)
if B!=E{b=c
goto a
}
j=int32(*_u16(a,uint32(l0)+8))
if j&1!=0{goto e
}
k=int32(*_u16(a,uint32(l1)+8))
if k&1!=0{b=c
goto a
}
G= *_i32(a,uint32(l0)+12)
l=base.I32_extend16_s(j)
if l<0{goto f
}
d=l>>5
g:H= *_i32(a,uint32(l1)+12)
e=base.I32_extend16_s(k)
if e<0{goto h
}
n=e>>5
i:if d!=n{b=c
goto a
}
I= *_i32(a,uint32(l1)+20)
if e&2!=0{goto j
}
o=I
k:J=Fn35533(m,l0+4,o,d)
a=m.M
b=base.B2i32(J!=0)
a:if b&1==0{f=g
goto b
}
K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(K)+44)
N=m.T0[L].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
O=m.ExcPending
if O!=0{goto l
}
f=base.B2i32(N!=0)
b:p=f
m:P=m.G0
m.G0=P+32
return p
c:base.Wasm_trap_unreachable()
for{}
d:p=1
goto m
e:F=int32(*_u16(a,uint32(l1)+8))
b=F
goto a
f:d=G
goto g
h:n=H
goto i
j:o=l1+10
goto k
l:return 0
}
func Fn32929(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var c,f,g,h,d,b,i,j,k,l,n,e int32
if 12<=uint32(l3){goto b
}
if l2&3!=0{b=0
goto a
}
g=base.I32_rem_s(l2,int32(100))
if g!=0{b=12
goto a
}
h=base.I32_rem_s(l2,int32(400))
if h!=0{goto c
}
d=12
d:b=d
a:i=int32(*_i8(a,uint32(b+(l3+25843488))))
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+20)
l=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4,l5,l6,i,l7)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
e=l
f:return e
b:c=0
f= *_i32(a,uint32(l7))
if c<f{e=c
goto f
}
*_i32(a,uint32(l7))=1
return 0
c:d=0
goto d
e:return 0
}
func Fn32932(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var Z,aa,ab,ac,h,ad,ae,af,ag,ah,ai,i,u,v,j,w int32
var aj,ak,x,y,al,z,k,d,f,am,A,l,B,an,ao,C int32
var n,ap,aq,ar,D,E,o,F,G,as,at,p,g,H,I,au int32
var J,K,av,L,N,O,P,Q,aw,e,b,R,S,ax,T,ay int32
var U,az,aA,aB,V,W,X,Y,aC,q,aD,aE int32
var aF,r float64
var aG,aH,aI,aJ,aK,s,aL,aM,aN,aO,aP,c,t int64
Z=m.G0
aa=m.G4
if Z-aa<65536{goto h
}
ab=m.G0
m.G0=ab-32
ac= *_i32(a,uint32(l5))
if ac<=0{goto i
}
b:aE=m.G0
m.G0=aE+32
return
h:base.Wasm_trap_unreachable()
for{}
i:h= *_i32(a,uint32(l0)+100)
if h==0{goto c
}
aF= *_f64(a,uint32(l0)+104)
if base.F64_ge(l1,aF)==0{goto c
}
ad= *_i32(a,uint32(h))
ae= *_i32(a,uint32(ad)+24)
m.T0[ae].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,h,l1,l2,l3,l4,l5)
a=m.M
af=m.ExcPending
if af!=0{goto j
}
goto b
c:ag=int32(*_u16(a,uint32(l0)+72))
ah=int32(*_u16(a,uint32(l0)+70))
ai=int32(*_u16(a,uint32(l0)+68))
i=base.I32_extend16_s(ag+(ah+ai))
if 0<i{goto k
}
Y= *_i32(a,uint32(l0)+92)
aC= *_i32(a,uint32(Y))
*_i32(a,uint32(l3))=aC*1000
q=Y+4
d:aD= *_i32(a,uint32(q))
*_i32(a,uint32(l4))=aD*1000
goto b
j:return
k:r=base.F64_floor(base.F64_div(l1,float64(1000)))
if l2!=0{goto l
}
u=int32(*_i16(a,uint32(l0)+68))
if 0<u{goto m
}
j=base.I32_extend16_s(0-u)
w=int32(*_i16(a,uint32(l0)+70))
if j<w{goto n
}
ak= *_i32(a,uint32(l0)+84)
x=ak+base.I32_extend16_s(j-w)<<3
aJ=int64(*_u32(a,uint32(x)))
aK=int64(*_u32(a,uint32(x+4)))
s=aJ<<32|aK
e:if base.F64_lt(r,base.F64_convert_i64_s(s))!=0{y= *_i32(a,uint32(l0)+92)
al= *_i32(a,uint32(y))
*_i32(a,uint32(l3))=al*1000
q=y+4
goto d
}
l:z=int32(*_i16(a,uint32(l0)+68))
k=i
d=i&65535-1
o:f=k-1
if base.I32_extend16_s(k)<=z{goto p
}
l=base.I32_extend16_s(f-z)
B=int32(*_i16(a,uint32(l0)+70))
if l<B{goto q
}
ao= *_i32(a,uint32(l0)+84)
C=ao+base.I32_extend16_s(l-B)<<3
aO=int64(*_u32(a,uint32(C)))
aP=int64(*_u32(a,uint32(C+4)))
c=aO<<32|aP
f:if l2==0{t=c
goto g
}
if base.F64_ge(r,base.F64_convert_i64_s(c-86400))==0{t=c
goto g
}
if d==0{goto r
}
D= *_i32(a,uint32(l0)+92)
E= *_i32(a,uint32(l0)+96)
o=1
F=int32(*_u8(a,uint32(E+(d-o)&65535)))
G=D+F<<3
as= *_i32(a,uint32(G)+4)
at= *_i32(a,uint32(G))
p=D
g=as+at
H=E
I=F<<(uint(o)%32)|o
s:au= *_i32(a,uint32(I<<2+p))
J=0
K=base.B2i32(au==J)
av=int32(*_u8(a,uint32(H+f&65535)))
L=p+av<<3
N= *_i32(a,uint32(L)+4)
O=base.B2i32(N!=J)
P=K&O
Q=O|K^1
aw= *_i32(a,uint32(L))
e=N+aw
if g<=e{goto t
}
if Q&0!=0{goto u
}
if P&0!=0{goto v
}
b=e
a:t=c+base.I64_extend_i32_s(b)
g:if base.F64_ge(r,base.F64_convert_i64_s(t))!=0{goto w
}
R=base.I32_extend16_s(d)
if 0<R{k=R
d=d-1
goto o
}
S= *_i32(a,uint32(l0)+92)
ax= *_i32(a,uint32(S))
*_i32(a,uint32(l3))=ax*1000
W=S
X=1
x:q=X<<2+W
goto d
m:v= *_i32(a,uint32(l0)+76)
aG=int64(*_u32(a,uint32(v)))
aH=int64(*_u32(a,uint32(v+4)))
s=aG<<32|aH
goto e
n:aj= *_i32(a,uint32(l0)+80)
aI=int64(*_i32(a,uint32(aj+j<<2)))
s=aI
goto e
w:T= *_i32(a,uint32(l0)+92)
ay= *_i32(a,uint32(l0)+96)
U=ay+f&65535
az=int32(*_u8(a,uint32(U)))
aA= *_i32(a,uint32(T+az<<3))
*_i32(a,uint32(l3))=aA*1000
aB=int32(*_u8(a,uint32(U)))
V=1
W=T
X=aB<<(uint(V)%32)|V
goto x
p:am= *_i32(a,uint32(l0)+76)
A=am+f&65535<<3
aL=int64(*_u32(a,uint32(A)))
aM=int64(*_u32(a,uint32(A+4)))
c=aL<<32|aM
goto f
q:an= *_i32(a,uint32(l0)+80)
aN=int64(*_i32(a,uint32(an+l<<2)))
c=aN
goto f
r:n= *_i32(a,uint32(l0)+92)
ap= *_i32(a,uint32(n)+4)
aq= *_i32(a,uint32(n))
ar= *_i32(a,uint32(l0)+96)
p=n
g=ap+aq
H=ar
I=1
goto s
t:if 0&Q!=0{b=g
goto a
}
if 0&P!=0{b=g
goto a
}
b=e
goto a
u:b=e
goto a
v:b=e
goto a
}
func Fn32933(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var ag,ah,ai,aj,l,ak,al,am,an,ao,ap,n,y,g,h,z int32
var o,p,e,i,aq,A,q,B,ar,as,C,r,at,au,av,D int32
var E,s,F,G,aw,ax,t,b,H,I,ay,J,K,az,L,N int32
var O,j,k,aA,c,aB,aC,u,P,v,Q,R,aD,aE,w,S int32
var x,T,U,d,V,W,aF,X,aG,Y,aH,aI,aJ,Z,aa,ab int32
var ac,aK,ad,aL,aM int32
var aN,ae float64
var aO,aP,aQ,aR,aS,f,af int64
ag=m.G0
ah=m.G4
if ag-ah<65536{goto e
}
ai=m.G0
m.G0=ai-32
aj= *_i32(a,uint32(l6))
if aj<=0{goto f
}
b:aM=m.G0
m.G0=aM+32
return
e:base.Wasm_trap_unreachable()
for{}
f:l= *_i32(a,uint32(l0)+100)
if l==0{goto c
}
aN= *_f64(a,uint32(l0)+104)
if base.F64_ge(l1,aN)==0{goto c
}
ak= *_i32(a,uint32(l))
al= *_i32(a,uint32(ak)+80)
m.T0[al].(func(*base.Module,int32,float64,int32,int32,int32,int32,int32))(m,l,l1,l2,l3,l4,l5,l6)
a=m.M
am=m.ExcPending
if am!=0{goto g
}
goto b
c:an=int32(*_u16(a,uint32(l0)+72))
ao=int32(*_u16(a,uint32(l0)+70))
ap=int32(*_u16(a,uint32(l0)+68))
n=base.I32_extend16_s(an+(ao+ap))
if 0<n{goto h
}
ac= *_i32(a,uint32(l0)+92)
aK= *_i32(a,uint32(ac))
*_i32(a,uint32(l4))=aK*1000
ad=ac+4
i:aL= *_i32(a,uint32(ad))
*_i32(a,uint32(l5))=aL*1000
goto b
g:return
h:ae=base.F64_floor(base.F64_div(l1,float64(1000)))
y=3
g=l3&y
h=l2&y
z=int32(*_i16(a,uint32(l0)+68))
o=12
p=n
e=n&65535-1
j:i=p-1
if base.I32_extend16_s(p)<=z{goto k
}
q=base.I32_extend16_s(i-z)
B=int32(*_i16(a,uint32(l0)+70))
if q<B{goto l
}
as= *_i32(a,uint32(l0)+84)
C=as+base.I32_extend16_s(q-B)<<3
aR=int64(*_u32(a,uint32(C)))
aS=int64(*_u32(a,uint32(C+4)))
f=aR<<32|aS
d:if base.F64_ge(ae,base.F64_convert_i64_s(f-86400))==0{af=f
goto m
}
if e==0{goto n
}
D= *_i32(a,uint32(l0)+92)
E= *_i32(a,uint32(l0)+96)
s=1
F=int32(*_u8(a,uint32(E+(e-s)&65535)))
G=D+F<<3
aw= *_i32(a,uint32(G)+4)
ax= *_i32(a,uint32(G))
t=D
b=aw+ax
H=E
I=F<<(uint(s)%32)|s
o:ay= *_i32(a,uint32(I<<2+t))
J=0
K=base.B2i32(ay==J)
az=int32(*_u8(a,uint32(H+i&65535)))
L=t+az<<3
N= *_i32(a,uint32(L)+4)
O=base.B2i32(N!=J)
j=K&O
k=O|K^1
aA= *_i32(a,uint32(L))
c=N+aA
if b<=c{goto p
}
aD=base.B2i32(g==1)
if k&aD!=0{goto q
}
aE=base.B2i32(g==3)
if j&aE!=0{goto r
}
if l3&o==4{goto s
}
w=c
t:if k!=0{goto u
}
S=w
v:if g==3{goto w
}
x=w
x:if j!=0{goto y
}
T=x
z:if g==1{goto A
}
U=x
B:d=U
a:af=f+base.I64_extend_i32_s(d)
m:if base.F64_ge(ae,base.F64_convert_i64_s(af))!=0{goto C
}
V=base.I32_extend16_s(e)
if 0<V{p=V
e=e-1
goto j
}
W= *_i32(a,uint32(l0)+92)
aF= *_i32(a,uint32(W))
*_i32(a,uint32(l4))=aF*1000
aa=W
ab=1
D:ad=ab<<2+aa
goto i
C:X= *_i32(a,uint32(l0)+92)
aG= *_i32(a,uint32(l0)+96)
Y=aG+i&65535
aH=int32(*_u8(a,uint32(Y)))
aI= *_i32(a,uint32(X+aH<<3))
*_i32(a,uint32(l4))=aI*1000
aJ=int32(*_u8(a,uint32(Y)))
Z=1
aa=X
ab=aJ<<(uint(Z)%32)|Z
goto D
k:aq= *_i32(a,uint32(l0)+76)
A=aq+i&65535<<3
aO=int64(*_u32(a,uint32(A)))
aP=int64(*_u32(a,uint32(A+4)))
f=aO<<32|aP
goto d
l:ar= *_i32(a,uint32(l0)+80)
aQ=int64(*_i32(a,uint32(ar+q<<2)))
f=aQ
goto d
n:r= *_i32(a,uint32(l0)+92)
at= *_i32(a,uint32(r)+4)
au= *_i32(a,uint32(r))
av= *_i32(a,uint32(l0)+96)
t=r
b=at+au
H=av
I=1
goto o
p:aB=base.B2i32(h==1)
if aB&k!=0{d=b
goto a
}
aC=base.B2i32(h==3)
if aC&j!=0{d=b
goto a
}
if l2&o!=o{goto E
}
u=b
F:if k!=0{goto G
}
P=u
H:if h==3{goto I
}
v=u
J:if j!=0{goto K
}
Q=v
L:if h==1{goto M
}
R=v
N:d=R
goto a
E:u=c
goto F
G:P=c
goto H
I:v=P
goto J
K:Q=c
goto L
M:R=Q
goto N
q:d=c
goto a
r:d=c
goto a
s:w=b
goto t
u:S=b
goto v
w:x=S
goto x
y:T=b
goto z
A:U=T
goto B
}
func Fn33046(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,h,i,e,f,g,j,k,c int32
b=0
if l1<b{c=b
goto a
}
d= *_i32(a,uint32(l0)+60)
if l1<d{goto b
}
if l1&2147483640!=4096{c=b
goto a
}
i= *_i32(a,uint32(l0)+64)
e=1
f=i+d<<(uint(e)%32)+l1<<(uint(e)%32)+ -8192
c:g=int32(*_u16(a,uint32(f)))
if g==0{c=b
goto a
}
j= *_i32(a,uint32(l0)+68)
k=int32(*_u16(a,uint32(j+g<<1)))
c=k<<16
a:return c
b:h= *_i32(a,uint32(l0)+64)
f=h+l1<<1
goto c
}
func Fn33047(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,i,j,e,f,g,k,h,l,c int32
b=0
if l1<b{c=b
goto a
}
d= *_i32(a,uint32(l0)+60)
if l1<d{goto b
}
if l1&2147483640!=4096{c=b
goto a
}
j= *_i32(a,uint32(l0)+64)
e=1
f=j+d<<(uint(e)%32)+l1<<(uint(e)%32)+ -8192
c:g=int32(*_u16(a,uint32(f)))
if g==0{c=b
goto a
}
k= *_i32(a,uint32(l0)+68)
h=1
l=int32(*_u16(a,uint32(k+g<<(uint(h)%32))+2))
c=l<<16-h
a:return c
b:i= *_i32(a,uint32(l0)+64)
f=i+l1<<1
goto c
}
func Fn33060(m*base.Module,l0 int32)int32{a:=m.M
var b,i,c,f,j,k,l,g,d,n,o,h,p,q,r,s int32
var e int32
b=0
i=int32(*_i8(a,uint32(l0)+16))
if b<=i{goto a
}
c= *_i32(a,uint32(l0)+20)
if c==0{goto a
}
f= *_i32(a,uint32(c)+4)
if f==0{goto a
}
j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(j)+16)
l= *_i32(a,uint32(l0)+12)
g=0
d=k+base.B2i32(l!=g)
if d<g{e=b
goto b
}
if f<=d{e=b
goto b
}
n= *_i32(a,uint32(c)+16)
o= *_i32(a,uint32(n+d<<2))
return o
b:return e
a:h= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(h))
q= *_i32(a,uint32(p)+20)
r=m.T0[q].(func(*base.Module,int32)int32)(m,h)
a=m.M
s=m.ExcPending
if s==0{e=r
goto b
}
return 0
}
func Fn33073(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,h,d,i,e,j,k,b,f,g int32
c= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0)+8)
if c==h{goto a
}
k= *_i32(a,uint32(l0))
b=k
b:if b!=0{goto c
}
g=0
*_i32(a,uint32(l0)+8)=g
*_i32(a,uint32(l0)+4)=g
return
a:d=c+10
*_i32(a,uint32(l0)+8)=d
i= *_i32(a,uint32(l0))
e=Fn34279(m,i,d<<2)
a=m.M
j=m.ExcPending
if j==0{*_i32(a,uint32(l0))=e
b=e
goto b
}
return
c:f= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b+f<<2))=l1
*_i32(a,uint32(l0)+4)=f+1
return
}
func Fn33151(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l4))
if c<=0{goto a
}
b:return
a:switch l2+1{case 0:goto c
default:case 17:goto d
case 18:goto e
}
*_i32(a,uint32(l4))=1
goto b
c:b= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=(l3^b)&l1^b
return
d:e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=e&(l1^ -1)
return
e:d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=d|l1
return
}
func Fn33181(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,o,p,b,q,c,f,g,r,d,j,h,i,s,e,k int32
var t,u,v,w,l int32
var x,y,z,A,B,C,D,E,F,G,H,I,J,K,L,N int64
var O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad int64
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
b=p-128
m.G0=b
q= *_i32(a,uint32(l3))
if q<=0{goto f
}
l=0
g:m.G0=b+128
return l
e:base.Wasm_trap_unreachable()
for{}
f:c=b- -64
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(l1)+4)
if c!=0{goto h
}
a:h= *_i32(a,uint32(l2))
i= *_i32(a,uint32(l2)+4)
if b!=0{goto i
}
b:t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+48)
v=m.T0[u].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b- -64,b,l3)
a=m.M
w=m.ExcPending
if w!=0{goto j
}
l=v
goto g
h:if f==0{goto c
}
if g< -1{goto c
}
x= *(*int64)(unsafe.Add(a,_consts[196]))
*_i64(a,uint32(c))=x
y= *(*int64)(unsafe.Add(a,_consts[197]))
*_i64(a,uint32(c)+56)=y
z= *(*int64)(unsafe.Add(a,_consts[198]))
*_i64(a,uint32(c)+48)=z
A= *(*int64)(unsafe.Add(a,_consts[199]))
*_i64(a,uint32(c)+40)=A
B= *(*int64)(unsafe.Add(a,_consts[200]))
*_i64(a,uint32(c)+32)=B
C= *(*int64)(unsafe.Add(a,_consts[201]))
*_i64(a,uint32(c)+24)=C
D= *(*int64)(unsafe.Add(a,_consts[202]))
*_i64(a,uint32(c)+16)=D
E= *(*int64)(unsafe.Add(a,_consts[203]))
*_i64(a,uint32(c)+8)=E
*_i32(a,uint32(c))=f
if g<0{goto k
}
d=g
l: *_i32(a,uint32(c)+16)=d
if 2<=d{goto m
}
j=d
n: *_i32(a,uint32(c)+4)=j
goto a
c:F= *(*int64)(unsafe.Add(a,_consts[188]))
*_i64(a,uint32(c)+56)=F
G= *(*int64)(unsafe.Add(a,_consts[189]))
*_i64(a,uint32(c)+48)=G
H= *(*int64)(unsafe.Add(a,_consts[190]))
*_i64(a,uint32(c)+40)=H
I= *(*int64)(unsafe.Add(a,_consts[191]))
*_i64(a,uint32(c)+32)=I
J= *(*int64)(unsafe.Add(a,_consts[192]))
*_i64(a,uint32(c)+24)=J
K= *(*int64)(unsafe.Add(a,_consts[193]))
*_i64(a,uint32(c)+16)=K
L= *(*int64)(unsafe.Add(a,_consts[194]))
*_i64(a,uint32(c)+8)=L
N= *(*int64)(unsafe.Add(a,_consts[195]))
*_i64(a,uint32(c))=N
goto a
k:r=Fn37997(m,f)
a=m.M
d=r
goto l
m:j= -1
goto n
i:if h==0{goto d
}
if i< -1{goto d
}
O= *(*int64)(unsafe.Add(a,_consts[196]))
*_i64(a,uint32(b))=O
P= *(*int64)(unsafe.Add(a,_consts[197]))
*_i64(a,uint32(b)+56)=P
Q= *(*int64)(unsafe.Add(a,_consts[198]))
*_i64(a,uint32(b)+48)=Q
R= *(*int64)(unsafe.Add(a,_consts[199]))
*_i64(a,uint32(b)+40)=R
S= *(*int64)(unsafe.Add(a,_consts[200]))
*_i64(a,uint32(b)+32)=S
T= *(*int64)(unsafe.Add(a,_consts[201]))
*_i64(a,uint32(b)+24)=T
U= *(*int64)(unsafe.Add(a,_consts[202]))
*_i64(a,uint32(b)+16)=U
V= *(*int64)(unsafe.Add(a,_consts[203]))
*_i64(a,uint32(b)+8)=V
*_i32(a,uint32(b))=h
if i<0{goto o
}
e=i
p: *_i32(a,uint32(b)+16)=e
if 2<=e{goto q
}
k=e
r: *_i32(a,uint32(b)+4)=k
goto b
d:W= *(*int64)(unsafe.Add(a,_consts[188]))
*_i64(a,uint32(b)+56)=W
X= *(*int64)(unsafe.Add(a,_consts[189]))
*_i64(a,uint32(b)+48)=X
Y= *(*int64)(unsafe.Add(a,_consts[190]))
*_i64(a,uint32(b)+40)=Y
Z= *(*int64)(unsafe.Add(a,_consts[191]))
*_i64(a,uint32(b)+32)=Z
aa= *(*int64)(unsafe.Add(a,_consts[192]))
*_i64(a,uint32(b)+24)=aa
ab= *(*int64)(unsafe.Add(a,_consts[193]))
*_i64(a,uint32(b)+16)=ab
ac= *(*int64)(unsafe.Add(a,_consts[194]))
*_i64(a,uint32(b)+8)=ac
ad= *(*int64)(unsafe.Add(a,_consts[195]))
*_i64(a,uint32(b))=ad
goto b
o:s=Fn37997(m,h)
a=m.M
e=s
goto p
q:k= -1
goto r
j:return 0
}
func Fn33317(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var c,f,g,h,d,b,i,j,k,l,n,e int32
c=0
f= *_i32(a,uint32(l7))
if f<=c{goto b
}
e=c
c:return e
b:if 12<=uint32(l3){goto d
}
if l2&3!=0{b=0
goto a
}
g=base.I32_rem_s(l2,int32(100))
if g!=0{b=12
goto a
}
h=base.I32_rem_s(l2,int32(400))
if h!=0{goto e
}
d=12
f:b=d
a:i=int32(*_i8(a,uint32(b+(l3+25843488))))
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+20)
l=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4,l5,l6,i,l7)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
e=l
goto c
d: *_i32(a,uint32(l7))=1
return 0
e:d=0
goto f
g:return 0
}
func Fn33318(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{c:=m.M
var s,b,g,t,a,h,u,v,d,w,i,x,y,z,j,e int32
var k,A,B,C,l,D,n,o int32
var f,p,q,r,E int64
s=m.G0
b=s-16
m.G0=b
g=0
t= *(*int32)(unsafe.Add(c,uint32(l8)))
if t<=g{goto b
}
o=g
c:m.G0=b+16
return o
b:if l1!=0{goto d
}
a=1-l2
e:f=base.I64_extend_i32_s(a)-1
p=f*365
if 0<a{goto f
}
d=0-a
w=base.I32_div_u_s(d,int32(400))
i= -1
x=base.I32_div_u_s(d,int32(100))
q=base.I64_extend_i32_s(1721422-int32(uint32(d)>>2))+base.I64_extend_i32_s(w^i)+p
r=base.I64_extend_i32_s(x^i)
g:if a&3!=0{e=0
goto a
}
y=base.I32_rem_s(a,int32(100))
if y!=0{e=12
goto a
}
z=base.I32_rem_s(a,int32(400))
if z!=0{goto h
}
j=12
i:e=j
a:E=int64(*(*int16)(unsafe.Add(c,uint32(l3<<1+e<<1)+uint32(_consts[204]))))
k=1
Fn33319(m,l0,base.F64_add(base.F64_mul(base.F64_convert_i64_s(E+(base.I64_extend_i32_s(l4)+q-r)-2440586),float64(8.64e+07)),base.F64_convert_i32_s(l6)),k,3,k,b+12,b+8,l8)
c=m.M
A=m.ExcPending
if A!=0{goto j
}
B= *(*int32)(unsafe.Add(c,uint32(b)+8))
C= *(*int32)(unsafe.Add(c,uint32(b)+12))
l=0
D= *(*int32)(unsafe.Add(c,uint32(l8)))
if D<=l{goto k
}
n=l
l:o=n
goto c
d:a=l2
goto e
f:h=base.I32_wrap_i64(f)
u=base.I32_div_u_s(h,int32(400))
v=base.I32_div_u_s(h,int32(100))
q=base.I64_extend_i32_u(u)+(p+int64(uint64(f)>>2)&1073741823)+1721423
r=base.I64_extend_i32_u(v)
goto g
h:j=0
goto i
j:return 0
k:n=B+C
goto l
}
func Fn33368(m*base.Module,l0 int32)int32{a:=m.M
var b,f,c,g,h,i,j,d,k,e,l int32
var n,o int64
_=g
b=Fn34278(m,64)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto c
}
b:return b
a:return 0
c: *_i32(a,uint32(b))=25877792
*_i32(a,uint32(b))=25880872
n= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(b)+4)=n
o= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(b)+12)=o
c=20
g=Fn34402(m,b+c,l0+c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+56)=i
j=int32(*_u8(a,uint32(l0)+60))
*_u8(a,uint32(b)+60)=uint8(j)
d= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=k+1
e= *_i32(a,uint32(b)+16)
l= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=l+1
goto b
goto b
}
func Fn33384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,g,e,a,f,h,c int32
d=0
g= *(*int32)(unsafe.Add(b,uint32(l3)))
if d<g{c=d
goto a
}
if 0<=l2{goto c
}
d: *(*int32)(unsafe.Add(b,uint32(l3)))=1
return 0
a:return c
b:e= *(*int32)(unsafe.Add(b,uint32(l0)+8))
a= *(*int32)(unsafe.Add(b,uint32(e)+44))
if a==0{goto e
}
if l2<a{goto f
}
f=a<<2
if f==0{c=a
goto a
}
h= *(*int32)(unsafe.Add(b,uint32(e)+40))
base.MemoryCopy(m,l1,h,f)
c=a
goto a
c:if l1!=0{goto b
}
if l2==0{goto b
}
goto d
e:return 0
f: *(*int32)(unsafe.Add(b,uint32(l3)))=15
return a
}
func Fn33391(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,k,g,d,h,l,e,i,n,b,c,o,p,j int32
f=0
k= *_i32(a,uint32(l5))
if k<=f{goto c
}
j=f
d:return j
c:if l2!=0{goto e
}
g=1
f:if g!=0{goto g
}
h: *_i32(a,uint32(l5))=1
return 0
b:if 0<=l2{goto i
}
if l4<0{b=l2
c=l4
goto a
}
e=0
j:i=e+2
n=int32(*_u16(a,uint32(l1+e)))
if n!=0{e=i
goto j
}
b=(i-2)>>1
c=l4
a:o=Fn33387(m,l0,l1,b,l3,c,l5)
a=m.M
p=m.ExcPending
if p!=0{goto k
}
j=o
goto d
e:g=l1
goto f
g:if l3!=0{goto b
}
if l4==0{goto b
}
goto h
i:if 0<=l4{b=l2
c=l4
goto a
}
d=0
l:h=d+2
l=int32(*_u16(a,uint32(l3+d)))
if l!=0{d=h
goto l
}
b=l2
c=(h-2)>>1
goto a
k:return 0
}
func Fn33394(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,g,e,h,i,b,c,j,k,f int32
d=0
g= *_i32(a,uint32(l5))
if g<=d{goto c
}
f=d
d:return f
c:if l2!=0{goto e
}
e=1
f:if e!=0{goto g
}
h: *_i32(a,uint32(l5))=1
return 0
b:if 0<=l2{goto i
}
if l4<0{b=l2
c=l4
goto a
}
i=Fn37997(m,l1)
a=m.M
b=i
c=l4
a:j=Fn33393(m,l0,l1,b,l3,c,l5)
a=m.M
k=m.ExcPending
if k!=0{goto j
}
f=j
goto d
e:e=l1
goto f
g:if l3!=0{goto b
}
if l4==0{goto b
}
goto h
i:if 0<=l4{b=l2
c=l4
goto a
}
h=Fn37997(m,l3)
a=m.M
b=l2
c=h
goto a
j:return 0
}
func Fn33420(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,e,d int32
var c int64
a=Fn32917(m,l0,l2)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
c=0
*(*int64)(unsafe.Add(b,uint32(a)+88))=c
d=0
*(*uint8)(unsafe.Add(b,uint32(a)+70))=uint8(d)
*(*uint16)(unsafe.Add(b,uint32(a)+68))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(a)))=25881952
*(*int64)(unsafe.Add(b,uint32(a)+72))=c
*(*int64)(unsafe.Add(b,uint32(a)+79))=c
*(*int64)(unsafe.Add(b,uint32(a)+120))=c
*(*uint8)(unsafe.Add(b,uint32(a)+116))=uint8(d)
*(*int32)(unsafe.Add(b,uint32(a)+112))=3600000
*(*int64)(unsafe.Add(b,uint32(a)+104))=4294967297
*(*uint8)(unsafe.Add(b,uint32(a)+100))=uint8(d)
*(*int32)(unsafe.Add(b,uint32(a)+96))=l1
*(*int64)(unsafe.Add(b,uint32(a)+128))=c
return a
}
func Fn33644(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,j,b,k,l,n,c,d,o,p,q,e,r,f,g int32
var s,t int32
_=s
h=int32(*_u16(a,uint32(l1)+4))
if uint32(h)<=31{goto b
}
Fn35368(m,28248980)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=Fn33642(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[205]))
Fn37808(m,l)
a=m.M
if b==0{goto c
}
c=0
d:d=c+2
o=int32(*_u16(a,uint32(b+c)))
if o!=0{c=d
goto d
}
p=int32(*_u8(a,uint32(l2)+4))
if p&1!=0{goto e
}
f:e=0
r= *_i32(a,uint32(l2)+8)
f=int32(*_i16(a,uint32(l2)+4))
if f<e{goto g
}
g=f>>5
h:s=Fn35518(m,l2,e,g,b,0,(d-2)>>1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
b:Fn35503(m,l2)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
c:Fn35503(m,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
e:q=2
*_u16(a,uint32(l2)+4)=uint16(q)
goto f
g:g=r
goto h
}
func Fn33693(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,f,b,n,g,o,p,q,h,d,r,s,i,t,j int32
var k,u,v,e int32
_=u
c=0
l= *_i32(a,uint32(l1))
if c<l{e=c
goto a
}
f= *_i32(a,uint32(l0)+116)
if f==0{e=c
goto a
}
b= *_i32(a,uint32(l0)+112)
n= *_i32(a,uint32(l0)+108)
if n<=b{e=c
goto a
}
*_i32(a,uint32(l0)+112)=b+1
g=0
if b<g{h=g
goto b
}
o= *_i32(a,uint32(f)+4)
if o<=b{h=g
goto b
}
p= *_i32(a,uint32(f)+12)
q= *_i32(a,uint32(p+b<<2))
h=q
b:d=l0+4
r=int32(*_u8(a,uint32(d)+4))
if r&1!=0{goto c
}
d:i=0
t= *_i32(a,uint32(l0)+12)
j=int32(*_i16(a,uint32(l0)+8))
if j<i{goto e
}
k=j>>5
f:u=Fn35518(m,d,i,k,h,0,-1)
a=m.M
v=m.ExcPending
if v!=0{goto g
}
e=d
a:return e
c:s=2
*_u16(a,uint32(d)+4)=uint16(s)
goto d
e:k=t
goto f
g:return 0
}
func Fn33709(m*base.Module,l0 int32)int32{a:=m.M
var i,d,b,j,f,g,k,l,c,h,n int32
var e int64
_=k
i=m.G0
d=i-16
m.G0=d
*_i32(a,uint32(d)+12)=0
b=Fn34278(m,88)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto c
}
b:m.G0=d+16
return b
a:return 0
c: *_i32(a,uint32(b))=25886648
f=4
g=l0+f
k=Fn34402(m,b+f,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
*_i64(a,uint32(b)+46)=e
*_i64(a,uint32(b)+40)=e
c=b+56
*_i64(a,uint32(c)+8)=e
h=1
*_u8(a,uint32(c)+4)=uint8(h)
*_i64(a,uint32(c)+16)=e
*_i32(a,uint32(c)+28)=21814
*_u8(a,uint32(c)+24)=uint8(h)
*_i32(a,uint32(c))=25886556
Fn33701(m,b,g,d+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn33825(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,c,j,b,k,d,l,n,e,o,p,f,q int32
g=m.G0
h=m.G4
if g-h<65536{base.Wasm_trap_unreachable()
for{}
}else{i=m.G0
m.G0=i-32
c= *_i32(a,uint32(l0)+376)
j= *_i32(a,uint32(c)+44)
b=m.T0[j].(func(*base.Module,int32)int32)(m,c)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
*_i32(a,uint32(l1))=b
if b<0{f=192
}else{d= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(d)+8)
n= *_i32(a,uint32(d))
e=4
o=int32(*_u16(a,uint32(n+int32(uint32(b)>>(uint(e)%32))&268435454)))
p= *_i32(a,uint32(l+o<<(uint(e)%32)+b&31<<2))
f=p
}
q=m.G0
m.G0=q+32
return f
}
}
func Fn33834(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,c,d,j,k,l,e,n,o,f,b,p int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
c= *_i32(a,uint32(l0)+380)
if c<=1{goto c
}
e= *_i32(a,uint32(l0)+388)
if c!=2{goto d
}
f=e
e:b=f
a:p=m.G0
m.G0=p+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:d= *_i32(a,uint32(l0)+376)
j= *_i32(a,uint32(d)+24)
k=m.T0[j].(func(*base.Module,int32,int32)int32)(m,d,1)
a=m.M
l=m.ExcPending
if l==0{b=k
goto a
}
return 0
d:if e!=0{o= *_i32(a,uint32(l0)+392)
f=o
goto e
}
n= *_i32(a,uint32(l0)+384)
b=n
goto a
}
func Fn33878(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,c,j,b,g,k,e,l,n,o,p,q,d,f,h,r int32
var s,t,u int32
_=t
i=m.G0
c=i-80
m.G0=c
j= *_i32(a,uint32(l3))
if 0<j{goto b
}
if l1!=0{goto c
}
if l2==0{goto c
}
*_i32(a,uint32(l3))=1
b:m.G0=c+80
return
c: *_i32(a,uint32(c)+12)=l1
b=c+16
g=int32(uint32(l2)>>31)
k=8
*_u16(a,uint32(b)+4)=uint16(k)
*_i32(a,uint32(b))=26254004
e= *_i32(a,uint32(c+12))
if e==0{goto h
}
if l2< -1{goto a
}
if base.B2i32(g==0)&base.B2i32(l2== -1)!=0{goto a
}
if g==0{goto d
}
if l2== -1{goto d
}
n=int32(*_u16(a,uint32(e+l2<<1)))
if n!=0{goto a
}
d=l2
f=8
e:if d<=1023{goto i
}
*_i32(a,uint32(b)+8)=d
h=f| -32
j: *_i32(a,uint32(b)+16)=e
*_u16(a,uint32(b)+4)=uint16(h)
*_i32(a,uint32(b)+12)=d+base.B2i32(g!=0)
f:r= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=r
Fn33063(m,l0,b,l3)
a=m.M
s=m.ExcPending
if s!=0{goto g
}
t=Fn35521(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
goto b
h:l=2
*_u16(a,uint32(b)+4)=uint16(l)
goto f
d:if l2!= -1{d=l2
f=8
goto e
}
p=Fn35766(m,e)
a=m.M
q=int32(*_u16(a,uint32(b)+4))
d=p
f=q
goto e
a:o=1
*_u16(a,uint32(b)+4)=uint16(o)
*_i64(a,uint32(b)+12)=0
goto f
i:h=f&31|d<<5
goto j
g:return
}
func Fn33889(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,e,a,f,g,b int32
d= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if d<=l1{b= -1
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)))
a=int32(*(*uint16)(unsafe.Add(c,uint32(e+l1<<1))))
if a&64512!=55296{b=a
}else{f=l1+1
if f==d{b=a
}else{g=int32(*(*uint16)(unsafe.Add(c,uint32(e+f<<1))))
if g&64512!=56320{b=a
}else{b=a<<10+g-56613888
}
}
}
}
return b
}
func Fn33908(m*base.Module)int32{a:=m.M
var b,c,d,g,h,i,e,j,k,f int32
b= *(*int32)(unsafe.Add(a,_consts[206]))
if b!=0{goto c
}
d:return 1
c:c= *_i32(a,uint32(b)+16)
d=1
*_i32(a,uint32(b)+16)=c-d
if c==d{goto e
}
f:f=0
*(*int32)(unsafe.Add(a,_consts[207]))=f
*(*int32)(unsafe.Add(a,_consts[206]))=f
goto d
e:g=int32(*_u8(a,uint32(b)+4))
if g!=0{goto g
}
h: *_i32(a,uint32(b))=0
e= *_i32(a,uint32(b)+8)
if e!=0{goto i
}
a:Fn33742(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto f
g:h= *_i32(a,uint32(b))
Fn34280(m,h)
a=m.M
i=m.ExcPending
if i==0{goto h
}
b:return 0
i:Fn35230(m,e)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
goto a
}
func Fn33956(m*base.Module,l0 int32)int32{a:=m.M
var g,b,h,c,d,i,e,f int32
g= *_i32(a,uint32(l0)+388)
if g!=3{return 0
}
b= *_i32(a,uint32(l0)+380)
h= *_i32(a,uint32(l0)+412)
c=int32(*_i16(a,uint32(l0)+408))
if c<0{d=h
}else{d=c>>5
}
if uint32(d)<=uint32(b){return 65535
}
i= *_i32(a,uint32(l0)+420)
if c&2!=0{e=l0+410
}else{e=i
}
f=int32(*_u16(a,uint32(b<<1+e)))
if f&64512==56320{*_i32(a,uint32(l0)+380)=b+1
}else{}
return f
}
func Fn34030(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,d,g,h,i,c,e,j,k,l,n,o,p int32
_=l
f=m.G0
b=f-16
m.G0=b
d=int32(*_u16(a,uint32(l1)+4))
if d&1!=0{goto c
}
i= *_i32(a,uint32(l1)+8)
c=base.I32_extend16_s(d)
if c<0{goto d
}
e=c>>5
e:if e==0{goto a
}
j=c&30
*_u16(a,uint32(l1)+4)=uint16(j)
a:k=36
*_u16(a,uint32(b)+14)=uint16(k)
l=Fn35502(m,l1,b+14,0,1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(l0)+80)
Fn35833(m,l1,o,10,1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
m.G0=b+16
return l1
c:g=int32(*_u8(a,uint32(l1)+4))
if g&1!=0{goto f
}
g:goto a
f:h=2
*_u16(a,uint32(l1)+4)=uint16(h)
goto g
d:e=i
goto e
b:return 0
}
func Fn34031(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,d,g,h,i,c,e,j,k,l,n,o,p int32
_=l
f=m.G0
b=f-16
m.G0=b
d=int32(*_u16(a,uint32(l1)+4))
if d&1!=0{goto c
}
i= *_i32(a,uint32(l1)+8)
c=base.I32_extend16_s(d)
if c<0{goto d
}
e=c>>5
e:if e==0{goto a
}
j=c&30
*_u16(a,uint32(l1)+4)=uint16(j)
a:k=36
*_u16(a,uint32(b)+14)=uint16(k)
l=Fn35502(m,l1,b+14,0,1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(l0)+72)
Fn35833(m,l1,o,10,1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
m.G0=b+16
return l1
c:g=int32(*_u8(a,uint32(l1)+4))
if g&1!=0{goto f
}
g:goto a
f:h=2
*_u16(a,uint32(l1)+4)=uint16(h)
goto g
d:e=i
goto e
b:return 0
}
func Fn34050(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,d,b,h,i,j,c,k,l,n,o int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
*_i32(a,uint32(l0))=25890900
d=l0-4
*_i32(a,uint32(d))=25890852
b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+8)
if c!=0{goto e
}
a:o=m.G0
m.G0=o+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j==0{goto d
}
f:return 0
e:k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
goto a
goto a
}
func Fn34052(m*base.Module,l0 int32){a:=m.M
var e,f,g,d,b,h,i,j,c,k,l,n,o,p int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
*_i32(a,uint32(l0))=25890900
d=l0-4
*_i32(a,uint32(d))=25890852
b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+8)
if c!=0{goto f
}
a:Fn33742(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j==0{goto e
}
b:return
f:k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
goto a
}
func Fn34053(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,b,h,c,i,j,k,l,d,n,o,p,q,r int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
b=Fn34278(m,16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto c
}
d:r=m.G0
m.G0=r+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c: *_i32(a,uint32(b)+4)=25890900
*_i32(a,uint32(b))=25890852
c= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(c))
j= *_i32(a,uint32(i)+12)
k=m.T0[j].(func(*base.Module,int32)int32)(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+8)=k
d= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(d))
o= *_i32(a,uint32(n)+12)
p=m.T0[o].(func(*base.Module,int32)int32)(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+12)=p
goto d
}
func Fn34124(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,b,i,j,k,c,l,n,o,p,q,r int32
var s int32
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
Fn33742(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=m.G0
m.G0=s+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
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
func Fn34132(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,c,o,p,q int32
_=p
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
b=f+ -64
m.G0=b
g=2
*_u16(a,uint32(b)+4)=uint16(g)
*_i32(a,uint32(b))=26254004
h= *_i32(a,uint32(l2)+8)
i= *_i32(a,uint32(l2)+12)
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(j)+16)
m.T0[k].(func(*base.Module,int32,int32,int32,int32))(m,l1,h,i,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l2)+12)
c= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+12)=c
o= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=o+(c-n)
p=Fn35521(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
m.G0=b- -64
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn34348(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,r,s,t,e,f,g,h,u,b,i,d,j,k,v,l int32
var n,w,o,x,c,p,y int32
q= *_i32(a,uint32(l3))
if 0<q{goto b
}
r=int32(*_u8(a,uint32(l2)+4))
if r==0{goto b
}
s=int32(*_u8(a,uint32(l2)+4))
switch s{case 0:g=9844351
goto c
case 1:goto e
case 2:goto f
default:}
base.Wasm_trap_unreachable()
for{}
g:Fn34454(m,l0,l1,l2,0,l3)
a=m.M
y=m.ExcPending
if y!=0{goto h
}
return
b:b=0
*_i32(a,uint32(l0)+12)=b
i=9844351
*_i32(a,uint32(l0)+8)=i
*_i32(a,uint32(l0)+4)=i
*_i32(a,uint32(l0))=9005765
d=int32(*(*int8)(unsafe.Add(a,_consts[208])))
if uint32((d-48)&255)<=9{goto i
}
n=d-65
if 25<uint32(n){c=b
goto a
}
w=int32(*(*int8)(unsafe.Add(a,_consts[209])))
o=w-65
if 25<uint32(o){c=b
goto a
}
x=int32(*(*uint8)(unsafe.Add(a,_consts[210])))
if x!=0{c=b
goto a
}
c=n*26+o+1001
a:p=c
j: *_i64(a,uint32(l0)+20)=7
*_i32(a,uint32(l0)+16)=p
return
d:u=int32(*_u8(a,uint32(h)))
if u!=0{goto g
}
goto b
c:h=g
goto d
e:g=l2+19
goto c
f:t= *_i32(a,uint32(l2)+28)
e= *_i32(a,uint32(t)+4)
if e!=0{goto k
}
f=9844351
l:h=f
goto d
k:f=e
goto l
i:j=int32(*(*int8)(unsafe.Add(a,_consts[209])))
if uint32((j-58)&255)<246{c=b
goto a
}
k=int32(*(*int8)(unsafe.Add(a,_consts[210])))
if uint32((k-58)&255)<246{c=b
goto a
}
v=int32(*(*uint8)(unsafe.Add(a,_consts[211])))
if v!=0{c=b
goto a
}
l=10
p=(d*l+j)*l+k-5327
goto j
h:return
}
func Fn34356(m*base.Module)int32{a:=m.M
var b,d,e,f,c,h,i,j,g int32
b= *(*int32)(unsafe.Add(a,_consts[212]))
if b!=0{goto b
}
c:g=0
*(*int32)(unsafe.Add(a,_consts[213]))=g
*(*int32)(unsafe.Add(a,_consts[214]))=g
return 1
b:d=b-4
e= *_i32(a,uint32(d))
if e!=0{goto d
}
e:Fn33742(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[212]))=0
goto c
d:f=36
c=e*f+b-f
f:h=Fn34397(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b!=h{c=c-36
goto f
}
goto e
a:return 0
}
func Fn34402(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,d,b,c,f,g int32
var h,i,j,k int64
e=0
*_i32(a,uint32(l0))=25897020
d=4
b=l0+d
*_u8(a,uint32(b))=uint8(e)
c=l1+d
f=int32(*_u8(a,uint32(c)))
switch f{case 0:goto a
case 1:goto b
case 2:goto c
default:}
base.Wasm_trap_unreachable()
for{}
a:return l0
b:h= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=h
i= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=i
j= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=j
k= *_i64(a,uint32(c))
*_i64(a,uint32(b))=k
goto a
c:Fn34388(m,b,c)
a=m.M
g=m.ExcPending
if g==0{goto a
}
return 0
}
func Fn34434(m*base.Module)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s int32
*(*int32)(unsafe.Add(a,_consts[215]))=0
b= *(*int32)(unsafe.Add(a,_consts[216]))
if b!=0{goto b
}
c:return 1
b:c= *_i32(a,uint32(b)+24)
if c!=0{goto d
}
e:h= *_i32(a,uint32(b)+20)
Fn35245(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b)+16)
Fn35245(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b)+12)
Fn35245(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+8)
Fn35245(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+4)
Fn35245(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn33742(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
d:d=int32(*_u8(a,uint32(c)+8))
if d!=0{goto f
}
g:Fn33742(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto e
f:e= *_i32(a,uint32(c))
Fn34280(m,e)
a=m.M
f=m.ExcPending
if f==0{goto g
}
a:return 0
}
func Fn34450(m*base.Module)int32{a:=m.M
var e,f,g,c,h,i,j,b,k,l,n,d,o int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
c= *(*int32)(unsafe.Add(a,_consts[217]))
if c!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[217]))=0
b= *(*int32)(unsafe.Add(a,_consts[218]))
if b!=0{goto f
}
a:d=0
*(*int32)(unsafe.Add(a,_consts[219]))=d
*(*int32)(unsafe.Add(a,_consts[218]))=d
o=m.G0
m.G0=o+32
return 1
c:base.Wasm_trap_unreachable()
for{}
d:h=Fn34449(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
Fn33742(m,h)
a=m.M
j=m.ExcPending
if j==0{goto e
}
b:return 0
f:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
goto a
}
func Fn34469(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,c,d,e int32
var i,j int64
b= *_i32(a,uint32(l0)+12)
if b!=0{goto a
}
b:i= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=i
g= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=g
h= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=h
c= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=c
j= *_i64(a,uint32(l1)+20)
*_i64(a,uint32(l0)+20)=j
if c!=0{goto c
}
d:return l0
a:Fn34280(m,b)
a=m.M
f=m.ExcPending
if f==0{goto b
}
return 0
c:d=0
*_i32(a,uint32(l1)+24)=d
*_i32(a,uint32(l1)+12)=d
e=9844351
*_i32(a,uint32(l1))=e
*_i32(a,uint32(l1)+4)=e
goto d
}
func Fn34513(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var d,e,f,g,h,b,i,j,k,l,n,o,p int32
var c int64
_=j
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l5))
if g<=0{goto b
}
c:p=m.G0
m.G0=p+32
return
a:base.Wasm_trap_unreachable()
for{}
b:if l1&8192!=0{goto d
}
if l4!=0{c=0
*_i64(a,uint32(l4)+16)=c
*_i64(a,uint32(l4)+8)=c
}
d:h= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l2))
i= *_i32(a,uint32(l2)+4)
j=Fn34564(m,h,l1,b,b+i,l3,l4,l5)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
l= *_i32(a,uint32(l3))
n= *_i32(a,uint32(l)+16)
m.T0[n].(func(*base.Module,int32))(m,l3)
a=m.M
o=m.ExcPending
if o==0{goto c
}
e:return
}
func Fn34543(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,e,c,f,g,h,d,i int32
*_i32(a,uint32(l0)+4)=l2
*_i32(a,uint32(l0))=l1
b=Fn35525(m,l2,8)
a=m.M
e=m.ExcPending
if e!=0{return
}
*_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+8)=b
c= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(c)+12)
g=int32(*_u16(a,uint32(c)+4))
h=0
*_u8(a,uint32(l0)+24)=uint8(h)
if g&2!=0{d=29
}else{d=f
}
*_i32(a,uint32(l0)+20)=d
if b!=0{}else{i= *_i32(a,uint32(l3))
if 0<i{}else{*_i32(a,uint32(l3))=7
}
}
return
}
func Fn34627(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,c,l,n,o,p,q,r int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25984512
b= *_i32(a,uint32(l0)+156)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+160)
if c!=0{goto f
}
b:p=Fn34601(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=m.G0
m.G0=r+32
return p
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(b))
Fn35245(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+144)
Fn35641(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn33742(m,b)
a=m.M
k=m.ExcPending
if k==0{goto e
}
a:return 0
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
func Fn34628(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,c,l,n,o,p,q,r int32
var s int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25984512
b= *_i32(a,uint32(l0)+156)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+160)
if c!=0{goto f
}
b:p=Fn34601(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn33742(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=m.G0
m.G0=s+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(b))
Fn35245(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+144)
Fn35641(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn33742(m,b)
a=m.M
k=m.ExcPending
if k==0{goto e
}
a:return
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
func Fn34685(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c= *_i32(a,uint32(l0)+224)
if c!=0{goto c
}
d= *(*int32)(unsafe.Add(a,_consts[220]))
if d==2{goto b
}
e=Fn35370(m,28250368)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e==0{goto b
}
b=Fn34278(m,64)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[221]))=b
Fn34999(m,3,22504)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn35371(m,28250368)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:k= *(*int32)(unsafe.Add(a,_consts[221]))
return k
c:return c+36
a:return 0
d:h=2
*_u16(a,uint32(b)+4)=uint16(h)
*_i32(a,uint32(b))=26254004
goto e
}
func Fn34802(m*base.Module,l0 int32)int32{a:=m.M
var b,n,o,c,g,p,q,h,i,d,r,s,j,k,e,t int32
var u,v,w,f,l,x,y,z int32
_=v
b=Fn34393(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn35368(m,28250452)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=l0+92
g=9844351
p=int32(*_u8(a,uint32(c)+4))
switch p{case 0:d=g
goto b
case 1:goto e
case 2:goto f
default:}
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:if base.B2i32(t==0)==0{goto i
}
j:z= *(*int32)(unsafe.Add(a,_consts[222]))
Fn37808(m,z)
a=m.M
return l0+128
c:t=Fn37990(m,d,e)
a=m.M
goto h
k:e=b+19
goto c
b:r=int32(*_u8(a,uint32(b)+4))
switch r{case 0:e=g
goto c
case 1:goto k
case 2:goto l
default:goto g
}
e:d=l0+111
goto b
f:q= *_i32(a,uint32(c)+28)
h= *_i32(a,uint32(q)+4)
if h!=0{goto m
}
i=9844351
n:d=i
goto b
m:i=h
goto n
l:s= *_i32(a,uint32(b)+28)
j= *_i32(a,uint32(s)+4)
if j!=0{goto o
}
k=9844351
p:e=k
goto c
o:k=j
goto p
i:Fn34404(m,c,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn34463(m,b,l0+128)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f= *_i32(a,uint32(l0)+80)
if f!=0{goto q
}
r: *_i32(a,uint32(l0)+80)=0
goto j
q:l= *_i32(a,uint32(f))
if l!=0{goto s
}
d:Fn33742(m,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto r
s:Fn35245(m,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
goto d
}
func Fn34836(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,k,d,e,l,f,g,n,h,i,o,p,q int32
var c int64
_=p
b=Fn34278(m,152)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto b
}
c:return b
a:return 0
b:c=0
*_i64(a,uint32(b)+24)=c
k=0
*_u8(a,uint32(b)+20)=uint8(k)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=b+52
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
d= *_i32(a,uint32(l0<<2)+uint32(_consts[223]))
if d!=0{goto d
}
e=28250520
e:Fn35434(m,b,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f= *_i32(a,uint32(l1<<2)+uint32(_consts[223]))
if f!=0{goto f
}
g=28250520
g:Fn35434(m,b,g)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[224]))
if h!=0{goto h
}
i=28250520
i:Fn35434(m,b,i)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35455(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto c
d:e=d
goto e
f:g=f
goto g
h:i=h
goto i
}
func Fn34856(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,g,h,i,j,k,l,n,e,o,p,q,r,s int32
var b int32
c=0
if l0==l1{goto c
}
f= *_i32(a,uint32(l0))
d=4
g= *_i32(a,uint32(f-d))
h= *_i32(a,uint32(g)+4)
i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(i-d))
k= *_i32(a,uint32(j)+4)
if h!=k{b=c
goto a
}
l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l1)+4)
if l!=n{b=c
goto a
}
e=int32(*_u8(a,uint32(l0)+12))
o=int32(*_u8(a,uint32(l1)+12))
if e!=o{b=c
goto a
}
if e!=0{goto d
}
b:r= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(l1)+20)
b=base.B2i32(r==s)
a:return b
c:return 1
d:p= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(l1)+16)
if p!=q{b=c
goto a
}
goto b
goto b
}
func Fn34945(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,h,b,i,d,j,k,e,f int32
c=0
Fn34946(m,l0,c,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l1))
if h<=0{goto b
}
f=c
c:return f
a:return 0
b:b=Fn34278(m,16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b!=0{*_i32(a,uint32(b)+12)= -1
d= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(b))=d
j= *_i32(a,uint32(l0)+88)
*_i64(a,uint32(l0)+84)=0
k= *_i32(a,uint32(l0)+92)
e=d+(j-k)<<1
*_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b)+4)=e
f=b
goto c
}
*_i32(a,uint32(l1))=7
return 0
}
func Fn34974(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,b int32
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
}else{k= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l1)+20)
if k!=l{b=c
}else{n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l1)+4)
if n!=o{b=c
}else{p= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l1)+8)
if p!=q{b=c
}else{r= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(l1)+12)
if r!=s{b=c
}else{t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(l1)+16)
b=base.B2i32(t==u)
}
}
}
}
}
return b
}
func Fn34995(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,k,b,c,e,f,d,g int32
switch l2{case 0:goto b
case 1:goto c
case 2:goto d
default:}
h= *_i32(a,uint32(l0)+8)
c=h
e:e= *_i32(a,uint32(l0)+12)
if e<=c{goto f
}
d=e
g: *_i32(a,uint32(l0)+8)=d
g=d
h:return g
a: *_i32(a,uint32(l0)+8)=b
c=b
goto e
d:k= *_i32(a,uint32(l0)+16)
b=k+l1
goto a
c:j= *_i32(a,uint32(l0)+8)
b=j+l1
goto a
b:i= *_i32(a,uint32(l0)+12)
b=i+l1
goto a
f:f= *_i32(a,uint32(l0)+16)
if c<=f{g=c
goto h
}
d=f
goto g
}
func Fn35175(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,b,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f=int32(*_u8(a,uint32(l0)+29))
if f&128!=0{goto c
}
b= *_i32(a,uint32(l0)+24)
n=int32(*_u8(a,uint32(b)+200))
Fn35158(m,b,l1,l2,base.B2i32(n==219),l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d:p=m.G0
m.G0=p+32
return
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(l1))
h= *_i32(a,uint32(l1)+8)
m.T0[h].(func(*base.Module,int32,int32,int32))(m,g,0,55295)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(l1)+8)
m.T0[k].(func(*base.Module,int32,int32,int32))(m,j,57344,1114111)
a=m.M
l=m.ExcPending
if l==0{goto d
}
a:return
}
func Fn35354(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,c,l,n int32
if 1114112<=uint32(l1){d= *_i32(a,uint32(l0+36))
return d
}
e= *_i32(a,uint32(l0)+40)
if e<=l1{f= *_i32(a,uint32(l0+44))
return f
}
b=int32(uint32(l1)>>4)
g=int32(*_u8(a,uint32(l0+b)+52))
if g==0{h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h+b<<2))
return i
}
j= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l0))
c=2
l= *_i32(a,uint32(k+b<<(uint(c)%32)))
n= *_i32(a,uint32(j+l<<(uint(c)%32)+l1&15<<(uint(c)%32)))
return n
}
func Fn35507(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,c,d int32
e=2
*_u16(a,uint32(l0)+4)=uint16(e)
*_i32(a,uint32(l0))=26254004
if uint32(l1)<=65535{goto a
}
if 1114111<uint32(l1){goto b
}
f=int32(uint32(l1)>>10)-10304
*_u16(a,uint32(l0)+6)=uint16(f)
b=l1&1023| -9216
c=8
d=66
c: *_u16(a,uint32(l0+c))=uint16(b)
*_u16(a,uint32(l0)+4)=uint16(d)
b:return l0
a:b=l1
c=6
d=34
goto c
}
func Fn35519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,o,c,g,p,b,h,i,d,j,k,l,n,q,r int32
_=q
e=0
f=2
*_u16(a,uint32(l0)+4)=uint16(f)
*_i32(a,uint32(l0))=26254004
o= *_i32(a,uint32(l1)+16)
c=int32(*_i16(a,uint32(l1)+4))
if c&f!=0{g=l1+6
}else{g=o
}
p= *_i32(a,uint32(l1)+8)
if c<0{b=p
}else{b=c>>5
}
if l2<b{h=l2
}else{h=b
}
i=0
if i<=l2{d=h
}else{d=i
}
j=b-d
if l3<j{k=l3
}else{k=j
}
l=0
if l<=l3{n=k
}else{n=l
}
q=Fn35518(m,l0,e,e,g,d,n)
a=m.M
r=m.ExcPending
if r!=0{return 0
}
return l0
}
func Fn35539(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,b,d,i,e,f,j,k,g int32
c=0
h= *_i32(a,uint32(l0)+8)
b=int32(*_i16(a,uint32(l0)+4))
if b<c{goto a
}
d=b>>5
b:if uint32(l1)<uint32(d){goto c
}
g=c
d:return g
a:d=h
goto b
c:if l1<=0{goto e
}
i= *_i32(a,uint32(l0)+16)
if b&2!=0{goto f
}
e=i
g:f=l1<<1+e
j=int32(*_u16(a,uint32(f)))
if j&-1024!=56320{goto h
}
k=int32(*_u16(a,uint32(f-2)))
g=l1-base.B2i32(k&64512==55296)
goto d
e:return l1
f:e=l0+6
goto g
h:return l1
}
func Fn35556(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,c,d,l,e,n,o,b,f,g,h,i,p,q,j int32
k=l2
c=0
d=int32(*_i16(a,uint32(l0)+4))
l= *_i32(a,uint32(l0)+8)
e= -1
n=Fn35509(m,l0,e,e,1,c,c)
a=m.M
o=m.ExcPending
if o!=0{return
}
if n==0{}else{if d<0{b=l
}else{b=d>>5
}
if b<=0{}else{f=b-1
if uint32(l1)<uint32(f){g=l1
}else{g=f
}
h=0
if h<=l1{i=g
}else{i=h
}
p= *_i32(a,uint32(l0)+16)
q=int32(*_u16(a,uint32(l0)+4))
if q&2!=0{j=l0+6
}else{j=p
}
*_u16(a,uint32(i<<1+j))=uint16(k)
}
}
return
}
func Fn35692(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,c,e,f,g,h,i,j,k,l,n,b int32
d= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(l0))=d
c=0
e=int32(*_u16(a,uint32(l3)))
if uint32(e)<20{b=c
}else{f=int32(*_u8(a,uint32(l3)+4))
if f!=0{b=c
}else{g=int32(*_u8(a,uint32(l3)+5))
if g!=0{b=c
}else{h=int32(*_u8(a,uint32(l3)+6))
if h!=2{b=c
}else{i=int32(*_u8(a,uint32(l3)+8))
if i!=82{b=c
}else{j=int32(*_u8(a,uint32(l3)+9))
if j!=101{b=c
}else{k=int32(*_u8(a,uint32(l3)+10))
if k!=115{b=c
}else{l=int32(*_u8(a,uint32(l3)+11))
if l!=66{b=c
}else{n=int32(*_u8(a,uint32(l3)+12))
b=base.B2i32(uint32((n-1)&255)<3)
}
}
}
}
}
}
}
}
return b
}
func Fn35716(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,j,e,c,f,g,k,h,l,n,i,d int32
b=0
if l1<b{d=b
}else{j= *_i32(a,uint32(l0)+8)
if j<=l1{d=b
}else{e= *_i32(a,uint32(l0))
if e!=0{c=int32(*_u16(a,uint32(e+l1<<1)))
f= *_i32(a,uint32(l2)+4)
g= *_i32(a,uint32(f)+32)
if g<=c{k= *_i32(a,uint32(f)+28)
h=k+(c-g)
}else{h=c
}
i=h|1610612736
}else{l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l+l1<<2))
i=n
}
*_i32(a,uint32(l2)+12)=i
d=1
}
}
return d
}
func Fn35799(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,i,j,b,k,l,n,c,d,o int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l2))
if 0<h{c=l0
goto a
}
i= *_i32(a,uint32(l1)+52)
j= *_i32(a,uint32(i)+16)
b=m.T0[j].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
l= *_i32(a,uint32(l2))
if 0<l{c=b
goto a
}
if b==0{goto d
}
n= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=n& -9
c=b
a:d=c
e:o=m.G0
m.G0=o+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:return 0
d: *_i32(a,uint32(l2))=7
d=0
goto e
}
func Fn35806(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,g,h,i,c,d,j,k,l int32
var n int64
b=Fn35807(m,l0,l1,l3)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if l2==0{goto b
}
f= *_i32(a,uint32(l3))
if 0<f{goto b
}
g= *_i32(a,uint32(l1)+52)
h= *_i32(a,uint32(g)+20)
n=m.T0[h].(func(*base.Module,int32)int64)(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=base.I32_wrap_i64(n)+1
d=Fn34278(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d==0{goto c
}
if c!=0{goto d
}
e: *_i32(a,uint32(b)+60)=d
l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=l|32
b:return b
a:return 0
c: *_i32(a,uint32(l3))=7
return b
d:k= *_i32(a,uint32(l1)+60)
base.MemoryCopy(m,d,k,c)
goto e
}
func Fn35841(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,l,c,f,g,d,h,n,i,o,p,j,q,e,k int32
b=0
l= *_i32(a,uint32(l1)+8)
c=int32(*_i16(a,uint32(l1)+4))
if c<b{goto a
}
f=c>>5
b:if 0<f{goto c
}
d:return
a:f=l
goto b
c:g=c
d=b
h=b
e:n= *_i32(a,uint32(l1)+16)
if g&2!=0{goto f
}
i=n
g:o=int32(*_u16(a,uint32(i+d)))
Fn35840(m,l0,o,1,l2,l3)
a=m.M
p=m.ExcPending
if p!=0{goto h
}
j=h+1
q= *_i32(a,uint32(l1)+8)
e=int32(*_i16(a,uint32(l1)+4))
if e<0{goto i
}
k=e>>5
j:if j<k{g=e
d=d+2
h=j
goto e
}
goto d
f:i=l1+6
goto g
h:return
i:k=q
goto j
}
func Fn35871(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,e,b,d,f int32
*_i32(a,uint32(l0)+20)=l2
*_i32(a,uint32(l0)+16)=l1
c=0
*_i32(a,uint32(l0)+12)=c
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=26276404
e= *_i32(a,uint32(l4))
if e<=c{goto a
}
b:return l0
a:if uint32(l3-536870912)<3758096385{goto c
}
b=l3
d:d=Fn34278(m,b<<2)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
*_i32(a,uint32(l0)+12)=d
if d==0{goto f
}
*_i32(a,uint32(l0)+8)=b
goto b
c:b=8
goto d
e:return 0
f: *_i32(a,uint32(l4))=7
return l0
}
func Fn35990(m*base.Module,l0 int32)int32{a:=m.M
var d,e,b,f,c,n,g,h,k,o,i,l,j int32
d=0
if l0==d{goto c
}
e=l0
b=d
f=d
d:c=Fn35989(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto e
}
if f!=0{goto f
}
i=c
g:l= *_i32(a,uint32(e))
if l!=0{e=l
b=i
f=c
goto d
}
j=i
b:return j
c:return 0
a:return 0
e:g=0
if b==g{j=g
goto b
}
h=b
h:k= *_i32(a,uint32(h))
Fn35987(m,h)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if k!=0{h=k
goto h
}
j=g
goto b
f: *_i32(a,uint32(f))=c
i=b
goto g
}
func Fn35997(m*base.Module,l0 int32){a:=m.M
var e,b,f,c,g,d,h,i int32
e=0
*(*uint16)(unsafe.Add(a,_consts[225]))=uint16(e)
b= *(*int32)(unsafe.Add(a,_consts[226]))
if b!=0{goto b
}
c:c= *(*int32)(unsafe.Add(a,_consts[227]))
if c!=0{goto d
}
e:d= *(*int32)(unsafe.Add(a,_consts[228]))
if d!=0{goto f
}
g:Fn36007(m,27933216)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
b:Fn35991(m,b)
a=m.M
f=m.ExcPending
if f==0{*(*int32)(unsafe.Add(a,_consts[226]))=0
goto c
}
a:return
d:Fn36083(m,c,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[227]))=0
goto e
f:Fn36083(m,d,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[228]))=0
goto g
}
func Fn36043(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,d,n,g,e,o,h,b,i,p,f,q,r,s,j int32
var t,k int32
_=r
c=0
l=m.G0
d=l-16
m.G0=d
if l0==c{b=c
goto a
}
n= *_i32(a,uint32(l0))
if n!=0{b=c
goto a
}
g= *_i32(a,uint32(l0)+1896)
if g==0{b=c
goto a
}
e= *_i32(a,uint32(g)+672)
if e==0{b=c
goto a
}
o=Fn16428(m,e)
a=m.M
if o!=0{goto c
}
h=0
d:b=h
a:if b==0{goto e
}
i=Fn20023(m,b,0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(l1))=i
f=Fn36085(m,i,0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(l1)+4)=f
if f==0{goto f
}
*_i32(a,uint32(d)+12)=f
r=Fn20023(m,b,d+12)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
j=c
g:Fn20024(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
k=j
h:m.G0=d+16
return k
c:h=e
goto d
e:k= -1
goto h
b:return 0
f:j= -1
goto g
}
func Fn36079(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,a,d,e,f,g,h,i int32
_=e
c=m.G0
a=c-1040
m.G0=a
if l2!=0{goto b
}
Fn37790(m,9260377,9121416,128,8863927)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:if l0&l1!=0{goto c
}
d:m.G0=a+1040
return
c: *(*int32)(unsafe.Add(b,uint32(a)+12))=l3
d=0
*(*uint8)(unsafe.Add(b,uint32(a)+1039))=uint8(d)
e=Fn37964(m,a+16,1023,l2,l3)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(b,_consts[229]))
m.T0[g].(func(*base.Module,int32))(m,a+16)
b=m.M
h=m.ExcPending
if h==0{goto d
}
a:return
}
func Fn36083(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
if l0!=0{goto d
}
a:i=m.G0
m.G0=i+32
return
c:base.Wasm_trap_unreachable()
for{}
e:Fn37790(m,9436563,9118406,157,8431971)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:if l1!=0{goto f
}
g:Fn38023(m,l0)
a=m.M
goto a
h:c= *_i32(a,uint32(b)+12)
if c==0{goto e
}
m.T0[c].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
goto a
f:b= *(*int32)(unsafe.Add(a,_consts[230]))
if b!=0{goto h
}
goto g
b:return
}
func Fn36202(m*base.Module,l0 int32,l1 int32)int32{i:=m.M
var b,j,c,d,e,k,l,n,f,p,a,g,h,q,o int32
_=p
b=0
j=l0+4
c= *(*int32)(unsafe.Add(i,uint32(l0)))
if c!=0{d=c
e=b
for{k=d+e
l=1
n=int32(uint32(k)>>(uint(l)%32))
f= *(*int32)(unsafe.Add(i,uint32(j+(k<<2|4))))
p=base.B2i32(uint32(f)<uint32(l1))
if uint32(f)<uint32(l1){a=n+l
}else{a=e
}
if uint32(f)<uint32(l1){g=d
}else{g=n
}
if uint32(a)<uint32(g){d=g
e=a
continue
}
break
break
}
h=a
}else{h=b
}
if uint32(h)<uint32(c){q= *(*int32)(unsafe.Add(i,uint32(j+h<<3)))
o=base.B2i32(uint32(q)<=uint32(l1))
}else{o=b
}
return o
}
func Fn36235(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,l,C,D,b,E,F,G,H,I,n,J,p,e,q,r int32
var K,s,L,o,t,u,N,d,f,O,g,h,P,v,Q,w int32
var R,x,i,S,T,j,k int32
var c,y,U,z,A int64
B= *_i32(a,uint32(l0)+40)
l= *_i32(a,uint32(B)+40)
C= *_i32(a,uint32(l)+28)
D= *_i32(a,uint32(l0)+8)
b=C+D<<6+ -64
E= *_i32(a,uint32(b))
F= *_i32(a,uint32(l)+24)
if E!=F{goto d
}
e:H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(l0)+8)
n=Fn36132(m,H,I)
a=m.M
if n==0{goto f
}
J= *_i32(a,uint32(n)+4)
if J!=1{goto g
}
p= -232
e= *_i32(a,uint32(n)+60)
q=e-60
if 28<uint32(q){j=p
goto a
}
if int32(1)<<(uint(q)%32)&268435461==0{j=p
goto a
}
r= *_i32(a,uint32(l0)+8)
if r<=0{goto h
}
K= *_i32(a,uint32(l0)+40)
s= *_i32(a,uint32(K)+40)
L= *_i32(a,uint32(s)+28)
o=L+r<<6
t=o-56
y= *_i64(a,uint32(t))
u=o-60
N= *_i32(a,uint32(u))
if N!=0{goto i
}
d=0
j:f=2
O= *_i32(a,uint32(l0))
if O==f{goto k
}
g=d+base.B2i32(e!=60)
h=1
b: *_i64(a,uint32(t))=y&-4294967296|base.I64_extend_i32_u(g)
*_i32(a,uint32(u))=1
P= *_i32(a,uint32(s)+24)
*_i32(a,uint32(o+-64))=P
v= *_i32(a,uint32(l0)+8)
if v<=0{j= -30
goto a
}
Q= *_i32(a,uint32(l0)+40)
w= *_i32(a,uint32(Q)+40)
R= *_i32(a,uint32(w)+28)
x=R+v<<6
i=x+h*12-60
U= *_i64(a,uint32(i)+4)
z=1
S= *_i32(a,uint32(i))
if S!=0{goto l
}
A=z
m: *_u32(a,uint32(i)+4)=uint32(A)
*_i32(a,uint32(i))=1
T= *_i32(a,uint32(w)+24)
*_i32(a,uint32(x+-64))=T
j=0
a:k=j
c:return k
d:c=0
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
G= *_i32(a,uint32(l)+24)
*_i32(a,uint32(b))=G
goto e
f:k= -30
goto c
g:k= -30
goto c
h:k= -30
goto c
i:d=base.I32_wrap_i64(y)
goto j
k:if e==88{g=d-1
h=f
goto b
}
if e!=60{g=d
h=f
goto b
}
g=d+1
h=f
goto b
l:A=U+z
goto m
}
func Fn36256(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var i,e,j,b,c,g,h,k,f,a int32
i= *(*int32)(unsafe.Add(d,uint32(l0)))
e=m.T0[i].(func(*base.Module,int32)int32)(m,l1)
d=m.M
j=m.ExcPending
if j!=0{goto b
}
b=int32(*(*uint8)(unsafe.Add(d,uint32(l1))))
if e==1{a=b
goto a
}
if e<2{a=b
goto a
}
if uint32(l2)<=uint32(l1+1){a=b
goto a
}
c=0
g=b
c:h=c+l1
k=int32(*(*uint8)(unsafe.Add(d,uint32(h+1))))
f=k|g<<8
if e<=c+2{a=f
goto a
}
if uint32(h+2)<uint32(l2){c=c+1
g=f
goto c
}
a=f
a:return a
b:return 0
}
func Fn36278(m*base.Module,l0 int32)int32{h:=m.M
var b,c,i,d,e,l,a,f,j,k,n,o,g int32
_=l
b=0
c=1085
for{i=1
d=int32(uint32(b+c)>>(uint(i)%32))
e= *(*int32)(unsafe.Add(h,uint32(d*12)+uint32(_consts[231])))
l=base.B2i32(uint32(e)<uint32(l0))
if uint32(e)<uint32(l0){a=d+i
}else{a=b
}
if uint32(e)<uint32(l0){f=c
}else{f=d
}
if uint32(a)<uint32(f){b=a
c=f
continue
}
break
break
}
j=0
if 1084<uint32(a){g=j
}else{k=a*12
n= *(*int32)(unsafe.Add(h,uint32(k)+uint32(_consts[232])))
if uint32(l0)<uint32(n){g=j
}else{o= *(*int32)(unsafe.Add(h,uint32(k)+uint32(_consts[233])))
g=o
}
}
return g
}
func Fn36280(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,H,t,I,u,d,v,e,f,g,w,x,y,h,J,b int32
var i,j,K,z,A,k,B,l,n,o,C,D,E,p,L,c int32
var q,r,N,F,G int32
_,_=J,L
if 255<uint32(l0){goto a
}
if!(14<uint32(l1)){s=1
H=int32(*_u16(a,uint32(l0<<(uint(s)%32))+uint32(_consts[237])))
return int32(uint32(H)>>(uint(l1)%32))&s
}
a:if 629<=uint32(l1){goto b
}
A= *_i32(a,uint32(l1<<2)+uint32(_consts[236]))
k=0
B=A+4
l= *_i32(a,uint32(A))
if l!=0{goto c
}
r=k
d:if uint32(r)<uint32(l){goto e
}
F=k
f:G=F
g:return G
b:t=l1-629
I= *(*int32)(unsafe.Add(a,_consts[234]))
if I<=t{G= -6
goto g
}
u= *_i32(a,uint32(t<<3)+uint32(_consts[235]))
d=0
v=u+4
e= *_i32(a,uint32(u))
if e!=0{goto h
}
j=d
i:if uint32(j)<uint32(e){goto j
}
z=d
k:return z
h:f=e
g=d
l:w=f+g
x=1
y=int32(uint32(w)>>(uint(x)%32))
h= *_i32(a,uint32(v+(w<<2|4)))
J=base.B2i32(uint32(h)<uint32(l0))
if uint32(h)<uint32(l0){goto m
}
b=g
n:if uint32(h)<uint32(l0){goto o
}
i=y
p:if uint32(b)<uint32(i){f=i
g=b
goto l
}
j=b
goto i
m:b=y+x
goto n
o:i=f
goto p
j:K= *_i32(a,uint32(v+j<<3))
z=base.B2i32(uint32(K)<=uint32(l0))
goto k
c:n=l
o=k
q:C=n+o
D=1
E=int32(uint32(C)>>(uint(D)%32))
p= *_i32(a,uint32(B+(C<<2|4)))
L=base.B2i32(uint32(p)<uint32(l0))
if uint32(p)<uint32(l0){goto r
}
c=o
s:if uint32(p)<uint32(l0){goto t
}
q=E
u:if uint32(c)<uint32(q){n=q
o=c
goto q
}
r=c
goto d
r:c=E+D
goto s
t:q=n
goto u
e:N= *_i32(a,uint32(B+r<<3))
F=base.B2i32(uint32(N)<=uint32(l0))
goto f
}
func Fn36305(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,h,e,f,i,b,g int32
if uint32(l0)<uint32(l1){goto c
}
g=l0
d:return base.B2i32(g==l1)
c:a=l0
e:d=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
h= *(*int32)(unsafe.Add(c,uint32(d<<2)+uint32(_consts[238])))
e=d&252
if e==216{goto f
}
if e!=220{goto a
}
b:return 0
g:g=b
goto d
a:b=a+h
if uint32(b)<uint32(l1){a=b
goto e
}
goto g
f:f=a+2
if uint32(l1)<=uint32(f){goto b
}
i=int32(*(*uint8)(unsafe.Add(c,uint32(f))))
if i&252!=220{goto b
}
goto a
goto a
}
func Fn36326(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,f,g,h,d,i,j,e,k,l int32
b= *_i32(a,uint32(l1))
c=int32(*_i8(a,uint32(b)))
if c<0{goto a
}
f=int32(*_u8(a,uint32(b)+1))
if f!=0{goto a
}
g=int32(*_u8(a,uint32(b)+2))
if g!=0{goto a
}
h=int32(*_u8(a,uint32(b)+3))
if h==0{d=0
*_u8(a,uint32(l3)+3)=uint8(d)
*_u16(a,uint32(l3)+1)=uint16(d)
i=int32(*_u8(a,uint32(c&255)+uint32(_consts[239])))
*_u8(a,uint32(l3))=uint8(i)
j= *_i32(a,uint32(l1))
e=4
*_i32(a,uint32(l1))=j+e
return e
}
a:k=Fn36274(m,27953112,l0,l1,l2,l3)
a=m.M
l=m.ExcPending
if l==0{return k
}
return 0
}
func Fn36476(m*base.Module,l0 int32)int32{a:=m.M
var c,o,g,d,e,p,b,q,r,h,s,i,t,u,j,f int32
var k,v,l,n int32
c=0
if l0==c{goto b
}
if l0==0{goto c
}
o= *_i32(a,uint32(l0)+36)
g=o
d:if g==0{goto e
}
d=c
e=c
f:if l0==0{goto g
}
p= *_i32(a,uint32(l0)+40)
b=p+e*16800
h:q= *_i32(a,uint32(b)+108)
if q!=0{goto i
}
f=d
j:k=e+1
if l0==0{goto k
}
v= *_i32(a,uint32(l0)+36)
l=v
l:if uint32(k)<uint32(l){d=f
e=k
goto f
}
n=f
m:return n
b:return 38
c:g=0
goto d
e:return 0
g:b=0
goto h
i:r= *_i32(a,uint32(b)+20)
if r== -1{goto n
}
i=d
o:t=Fn36499(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto p
}
j=19
q:f=j
goto j
n:h=Fn36452(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if h!=0{n=h
goto m
}
i=0
goto o
a:return 0
p:j=i
goto q
k:l=0
goto l
}
func Fn36561(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,h,i,d,j,c int32
b=0
if l0==b{c=b
goto a
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+4)
if e==f{c=b
goto a
}
g=Fn36556(m,l0,1)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
switch g{case 0,15,21,22,23,24,25,32,42:goto c
default:c=b
}
a:return c
c:i= *_i32(a,uint32(l0))
d=0
*_u8(a,uint32(i))=uint8(d)
*_i32(a,uint32(l0)+8)=d
j= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0))=0
c=j
goto a
b:return 0
}
func Fn36644(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,f,b,g,h,i,j,e,k,l,c int32
d=0
f=m.G0
b=f-16
m.G0=b
g=Fn36637(m,l0,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{c=d
goto b
}
if l1==0{goto c
}
if 65536<=uint32(l2){goto d
}
e=0
k=Fn36641(m,l0,e,l1,l2,e,l3,l4,l5)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=k
b:m.G0=b+16
return c
a:return 0
c:Fn36713(m,l0,8657391,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=d
goto b
d: *_i32(a,uint32(b))=65535
Fn36713(m,l0,9101901,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=d
goto b
}
func Fn36666(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,b,e,f,i,g,j,d int32
c=0
h=m.G0
b=h-16
m.G0=b
if l0==c{d=c
goto a
}
e= *_i32(a,uint32(l0)+4)
f=0
if base.B2i32(l1<e)&base.B2i32(f<=l1)==f{goto b
}
g= *_i32(a,uint32(l0)+8)
if g==0{d=c
goto a
}
j= *_i32(a,uint32(g+l1*28))
d=j
a:m.G0=b+16
return d
b: *_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+4)=e-1
Fn36630(m,l0+100,9095395,b)
a=m.M
i=m.ExcPending
if i==0{d=c
goto a
}
return 0
}
func Fn36668(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,b,e,f,i,g,j,d int32
c=0
h=m.G0
b=h-16
m.G0=b
if l0==c{d=c
goto a
}
e= *_i32(a,uint32(l0)+4)
f=0
if base.B2i32(l1<e)&base.B2i32(f<=l1)==f{goto b
}
g= *_i32(a,uint32(l0)+8)
if g==0{d=c
goto a
}
j= *_i32(a,uint32(g+l1*28)+4)
d=j
a:m.G0=b+16
return d
b: *_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+4)=e-1
Fn36630(m,l0+100,9095395,b)
a=m.M
i=m.ExcPending
if i==0{d=c
goto a
}
return 0
}
func Fn36669(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,b,e,f,i,g,j,d int32
c=0
h=m.G0
b=h-16
m.G0=b
if l0==c{d=c
goto a
}
e= *_i32(a,uint32(l0)+4)
f=0
if base.B2i32(l1<e)&base.B2i32(f<=l1)==f{goto b
}
g= *_i32(a,uint32(l0)+8)
if g==0{d=c
goto a
}
j= *_i32(a,uint32(g+l1*28)+16)
d=j
a:m.G0=b+16
return d
b: *_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+4)=e-1
Fn36630(m,l0+100,9095395,b)
a=m.M
i=m.ExcPending
if i==0{d=c
goto a
}
return 0
}
func Fn36670(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,b,e,f,i,g,j,d int32
c=0
h=m.G0
b=h-16
m.G0=b
if l0==c{d=c
goto a
}
e= *_i32(a,uint32(l0)+4)
f=0
if base.B2i32(l1<e)&base.B2i32(f<=l1)==f{goto b
}
g= *_i32(a,uint32(l0)+8)
if g==0{d=c
goto a
}
j= *_i32(a,uint32(g+l1*28)+20)
d=j
a:m.G0=b+16
return d
b: *_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+4)=e-1
Fn36630(m,l0+100,9095395,b)
a=m.M
i=m.ExcPending
if i==0{d=c
goto a
}
return 0
}
func Fn36689(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,i,j,k,c,l,n,d,o,p,e,f int32
g=m.G0
b=g-32
m.G0=b
h=Fn36688(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h<0{goto b
}
*_i32(a,uint32(b)+28)=l1
*_i64(a,uint32(b)+20)=4294967300
j= *_i32(a,uint32(l0)+768)
k= *_i32(a,uint32(j)+4)
c=Fn36661(m,l0,k,b+16,b+12,b+20,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{goto c
}
n= *_i32(a,uint32(c)+28)
d=n
d:Fn36628(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+16)
if d!=1{goto e
}
e=p
f:f=e
g:m.G0=b+32
return f
a:return 0
b:f= -1
goto g
c:d=7
goto d
e:e= -1
goto f
}
func Fn36695(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,i,j,k,c,l,n,d,o,p,e,f int32
g=m.G0
b=g-32
m.G0=b
h=Fn36688(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h<0{goto b
}
*_i32(a,uint32(b)+28)=l1
*_i64(a,uint32(b)+20)=4294967300
j= *_i32(a,uint32(l0)+768)
k= *_i32(a,uint32(j)+16)
c=Fn36661(m,l0,k,b+12,b+16,b+20,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{goto c
}
n= *_i32(a,uint32(c)+28)
d=n
d:Fn36628(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
if d!=1{goto e
}
e=p
f:f=e
g:m.G0=b+32
return f
a:return 0
b:f= -1
goto g
c:d=7
goto d
e:e= -1
goto f
}
func Fn36787(m*base.Module,l0 int32,l1 int64)int64{b:=m.M
var h,i,a,d,c,e,f,g int64
if l1==0{return 0
}
h= *(*int64)(unsafe.Add(b,uint32(l0)+8))
i= *(*int64)(unsafe.Add(b,uint32(l0)))
a=i
d=h
for{c=a^d
e=base.I64_rotl(c,int64(37))
f=c^(c<<16^base.I64_rotl(a,int64(24)))
g=int64(uint64(base.I64_rotl(a*5,int64(7))*9)>>(uint(base.I64_clz(l1))%64))
if uint64(l1)<uint64(g){a=f
d=e
continue
}
break
break
}
*(*int64)(unsafe.Add(b,uint32(l0)+8))=e
*(*int64)(unsafe.Add(b,uint32(l0)))=f
return g
}
func Fn36793(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,i,j,k,l,n,o,p,c,d,e,f,g,h,q,r int32
b=Fn36851(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto c
}
j=Fn36852(m,b,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j<0{goto b
}
l=Fn36853(m,b,8419151,10)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<0{goto b
}
o=Fn36854(m,b,l3,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if 0<=o{goto d
}
b:if b==0{goto e
}
c= *_i32(a,uint32(b)+12)
if c!=0{goto f
}
d= *_i32(a,uint32(b)+8)
if d==1{goto g
}
e=8546690
h:if d==2{goto i
}
f=e
j:g=f
k:h=g
l: *_i32(a,uint32(l4))=h
Fn36855(m,b)
a=m.M
q=m.ExcPending
if q==0{return-1
}
a:return 0
c: *_i32(a,uint32(l4))=8402340
return-1
d:Fn36855(m,b)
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
func Fn36794(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,i,j,k,l,n,o,p,c,d,e,f,g,h,q,r int32
b=Fn36851(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto c
}
j=Fn36852(m,b,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j<0{goto b
}
l=Fn36853(m,b,8419162,10)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<0{goto b
}
o=Fn36854(m,b,l3,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if 0<=o{goto d
}
b:if b==0{goto e
}
c= *_i32(a,uint32(b)+12)
if c!=0{goto f
}
d= *_i32(a,uint32(b)+8)
if d==1{goto g
}
e=8546690
h:if d==2{goto i
}
f=e
j:g=f
k:h=g
l: *_i32(a,uint32(l4))=h
Fn36855(m,b)
a=m.M
q=m.ExcPending
if q==0{return-1
}
a:return 0
c: *_i32(a,uint32(l4))=8402340
return-1
d:Fn36855(m,b)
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
func Fn36814(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var c,a,d,i,e,f,g,b int32
if l1<=0{b=l0
goto a
}
c=l1
a=l0
b:d=int32(*(*int8)(unsafe.Add(h,uint32(a))))
if 0<=d{goto c
}
if c==1{b=a
goto a
}
if 93<uint32((d+95)&255){b=a
goto a
}
i=int32(*(*uint8)(unsafe.Add(h,uint32(a)+1)))
if 93<uint32((i+95)&255){b=a
goto a
}
e=2
d:f=e+a
g=c-e
if 0<g{c=g
a=f
goto b
}
b=f
a:return b-l0
c:if d==0{b=a
goto a
}
e=1
goto d
}
func Fn36842(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,e,f,c,g,h,i,j,a,k int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
c=2147483647
if l2==0{a=c
goto a
}
if l0==39{goto d
}
if 41<uint32(l0){a=1
goto a
}
b:h= *(*int32)(unsafe.Add(b,uint32(l0*28)+uint32(_consts[240])))
i=m.T0[h].(func(*base.Module,int32)int32)(m,l1)
b=m.M
j=m.ExcPending
if j!=0{goto e
}
a=i
a:k=m.G0
m.G0=k+32
return a
c:base.Wasm_trap_unreachable()
for{}
d:if l2!=1{goto b
}
g=int32(*(*int8)(unsafe.Add(b,uint32(l1))))
if 0<=g{goto b
}
a=c
goto a
e:return 0
}
func Fn36869(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,a,g,c,h,i,j,k,d int32
var e int64
f=m.G0
a=f-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=l2
e=0
*(*int64)(unsafe.Add(b,uint32(a)+16))=e
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=l0
*(*int64)(unsafe.Add(b,uint32(a)+21))=e
Fn36863(m,a+8,l1,l2)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
c= *(*int32)(unsafe.Add(b,uint32(a)+8))
h=0
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(h)
i= *(*int32)(unsafe.Add(b,uint32(a)+12))
j= *(*int32)(unsafe.Add(b,uint32(a)+24))
k=int32(*(*uint8)(unsafe.Add(b,uint32(a)+28)))
m.G0=a+32
if k!=0{d= -1
}else{d=j+(c-i)
}
return d
}
func Fn37113(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
if 13<uint32(b){goto a
}
c=int32(1)<<(uint(b)%32)
if c&410==0{goto b
}
e=int32(*_u16(a,uint32(l0)+58))
f=e& -61441
*_u16(a,uint32(l0)+58)=uint16(f)
a:return
c:g= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+92)=g& -2013265921
goto a
b:if c&8704!=0{goto c
}
if b!=2{goto a
}
d= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=d& -2013265921
goto a
}
func Fn37141(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,c int32
if l0==0{goto a
}
if l1==0{goto a
}
*_i32(a,uint32(l1)+36)=1
d=0
*_i32(a,uint32(l1)+28)=d
b= *_i32(a,uint32(l0)+240)
if b==d{goto b
}
e=int32(*_u8(a,uint32(b)+44))
if e&2==0{goto b
}
f= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l1)+24)=f
*_i32(a,uint32(b)+32)=l1
a:return
b:c= *_i32(a,uint32(l0)+244)
*_i32(a,uint32(l1)+24)=c
if c!=0{goto c
}
d: *_i32(a,uint32(l0)+244)=l1
goto a
c: *_i32(a,uint32(c)+28)=l1
goto d
}
func Fn37179(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,e,f,aA,g,aB,L,N,O,P,o,Q,R,S,p,T int32
var U,V,W,h,q,X,r,Y,Z,aa,s,ab,ac,t,u,v int32
var ad,ae,w,x,y,af,aC,aD,aE,b,z,aF,i,j,aG,k int32
var aH,ag,ah,ai,aj,A,ak,al,am,B,an,ao,ap,aq,l,C int32
var ar,D,as,at,au,E,av,aw,F,G,H,ax,ay,I,J,K int32
var az,aI,aJ,aK,c,aL,d int32
n=0
if l1==n{d=n
goto a
}
if l2==0{d=n
goto a
}
if l0==0{goto d
}
e= *_i32(a,uint32(l0)+48)
if e==0{goto d
}
f=0
aA=m.G0
g=aA-16
m.G0=g
if e==f{b=f
goto b
}
if l1==0{b=f
goto b
}
aB= *_i32(a,uint32(e)+4)
if aB==0{b=f
goto b
}
L= *_i32(a,uint32(e)+16)
N=base.I32_rotl(L,int32(15))
O=L^15104
P=int32(*_u8(a,uint32(l1)))
if P!=0{goto g
}
V=N
W=O
h:h=W*9
q=base.I32_rotl(V+h,int32(7))*5
if l2==0{t=q
u=h
goto e
}
X=int32(*_u8(a,uint32(l2)))
if X==0{t=q
u=h
goto e
}
r=l2+1
Y=X
Z=q
aa=h
i:s=(aa+Y&255)*9
ab=base.I32_rotl(s+Z,int32(7))*5
ac=int32(*_u8(a,uint32(r)))
if ac!=0{r=r+1
Y=ac
Z=ab
aa=s
goto i
}
t=ab
u=s
e:v=0
ad=u*9
ae=5
w=base.I32_rotl(t+ad,int32(7))*ae
x=w^ad+base.I32_rotl(w,int32(14))
y=x^w+base.I32_rotl(x,int32(26))
af=y^x+base.I32_rotl(y,ae)
aC=Fn15170(m,e,l1,l2,v,af^y+base.I32_rotl(af,int32(24)),g+12)
a=m.M
aD= *_i32(a,uint32(g)+12)
if aD==v{b=v
goto b
}
aE= *_i32(a,uint32(aC)+16)
b=aE
b:m.G0=g+16
if b!=0{d=b
goto a
}
d:z=0
aF= *(*int32)(unsafe.Add(a,_consts[241]))
if aF==z{d=z
goto a
}
i= *(*int32)(unsafe.Add(a,_consts[241]))
j=0
aG=m.G0
k=aG-16
m.G0=k
if i==j{c=j
goto c
}
if l1==0{c=j
goto c
}
aH= *_i32(a,uint32(i)+4)
if aH==0{c=j
goto c
}
ag= *_i32(a,uint32(i)+16)
ah=base.I32_rotl(ag,int32(15))
ai=ag^15104
aj=int32(*_u8(a,uint32(l1)))
if aj!=0{goto j
}
ap=ah
aq=ai
k:l=aq*9
C=base.I32_rotl(ap+l,int32(7))*5
if l2==0{F=C
G=l
goto f
}
ar=int32(*_u8(a,uint32(l2)))
if ar==0{F=C
G=l
goto f
}
D=l2+1
as=ar
at=C
au=l
l:E=(au+as&255)*9
av=base.I32_rotl(E+at,int32(7))*5
aw=int32(*_u8(a,uint32(D)))
if aw!=0{D=D+1
as=aw
at=av
au=E
goto l
}
F=av
G=E
f:H=0
ax=G*9
ay=5
I=base.I32_rotl(F+ax,int32(7))*ay
J=I^ax+base.I32_rotl(I,int32(14))
K=J^I+base.I32_rotl(J,int32(26))
az=K^J+base.I32_rotl(K,ay)
aI=Fn15170(m,i,l1,l2,H,az^K+base.I32_rotl(az,int32(24)),k+12)
a=m.M
aJ= *_i32(a,uint32(k)+12)
if aJ==H{c=H
goto c
}
aK= *_i32(a,uint32(aI)+16)
c=aK
c:m.G0=k+16
if c==0{d=z
goto a
}
aL= *_i32(a,uint32(c)+4)
d=aL
a:return d
g:o=l1+1
Q=P
R=N
S=O
m:p=(S+Q&255)*9
T=base.I32_rotl(p+R,int32(7))*5
U=int32(*_u8(a,uint32(o)))
if U!=0{o=o+1
Q=U
R=T
S=p
goto m
}
V=T
W=p
goto h
j:A=l1+1
ak=aj
al=ah
am=ai
n:B=(am+ak&255)*9
an=base.I32_rotl(B+al,int32(7))*5
ao=int32(*_u8(a,uint32(A)))
if ao!=0{A=A+1
ak=ao
al=an
am=B
goto n
}
ap=an
aq=B
goto k
}
func Fn37182(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,i,k,c,d,l,e,n,f,j,o,g,h,p int32
if l1!=1{goto d
}
e= *_i32(a,uint32(l0)+16)
if e==0{goto e
}
n= *_i32(a,uint32(e))
switch n-1{case 0:goto a
default:case 8:goto f
}
e:f=0
if l0==f{g=f
goto b
}
j= *_i32(a,uint32(l0)+12)
if j==0{g=f
goto b
}
o= *_i32(a,uint32(j)+100)
g=o
b:h=0
Fn37099(m,g,h,h,9762305,h)
a=m.M
p=m.ExcPending
if p!=0{goto g
}
*_i32(a,uint32(l0)+8)=11
return
d:b=0
if l0==b{c=b
goto c
}
i= *_i32(a,uint32(l0)+12)
if i==0{c=b
goto c
}
k= *_i32(a,uint32(i)+100)
c=k
c:d=0
Fn37099(m,c,d,d,9755643,d)
a=m.M
l=m.ExcPending
if l==0{*_i32(a,uint32(l0)+8)=12
return
}
g:return
a:return
f: *_i32(a,uint32(e))=1
goto a
}
func Fn37267(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,j,k,l,n int32
var b,c,e,o,d float64
if l1!=2{goto d
}
b=Fn16147(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+8)
if h!=0{goto b
}
c=Fn16147(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+8)
if j!=0{goto b
}
e=math.Float64frombits(uint64(0x7ff8000000000000))
if base.F64_ne(c,c)!=0{d=e
goto c
}
if base.F64_ne(b,b)!=0{d=e
goto c
}
o=Fn37887(m,c,b)
a=m.M
d=o
c:k=Fn16173(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn16145(m,l0,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:return
d:Fn16139(m,l0,12)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
return
a:return
}
func Fn37275(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,u,v,i,n,o,g,e,h,w,x,y int32
var d,b,p,z,A,B,f,C,j,c,k float64
var q,l int64
if l1!=2{goto f
}
d=Fn16147(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l0)+8)
if t!=0{goto c
}
b=Fn16147(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v= *_i32(a,uint32(l0)+8)
if v!=0{goto c
}
p=math.Float64frombits(uint64(0x7ff8000000000000))
if base.F64_ne(b,b)!=0{k=p
goto e
}
if base.F64_ne(d,d)!=0{k=p
goto e
}
if base.F64_eq(d,d)&base.F64_eq(b,b)==0{goto g
}
q=base.I64_reinterpret_f64(d)
i=base.I32_wrap_i64(int64(uint64(q)>>32))
n=base.I32_wrap_i64(q)
if i-1072693248|n==0{goto h
}
o=int32(uint32(i)>>30)&2
l=base.I64_reinterpret_f64(b)
g=o|base.I32_wrap_i64(int64(uint64(l)>>63))
e=base.I32_wrap_i64(int64(uint64(l)>>32))&2147483647
if e|base.I32_wrap_i64(l)==0{goto i
}
h=i&2147483647
if h|n==0{goto j
}
if h!=2146435072{goto k
}
if e!=2146435072{goto l
}
A= *_f64(a,uint32(g<<3)+uint32(_consts[242]))
c=A
a:k=c
e:w=Fn16173(m,k)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
Fn16145(m,l0,w)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c:return
f:Fn16139(m,l0,12)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=12
return
b:return
g:c=base.F64_add(b,d)
goto a
h:z=Fn37860(m,b)
a=m.M
c=z
goto a
d:c=j
goto a
l:C= *_f64(a,uint32(g<<3)+uint32(_consts[243]))
j=C
goto d
k:if base.B2i32(e!=2146435072)&base.B2i32(uint32(e)<=uint32(h+67108864))==0{goto m
}
if o!=0{goto n
}
o:B=Fn37860(m,base.F64_abs(base.F64_div(b,d)))
a=m.M
f=B
p:switch g-1{case 0:goto q
case 1:goto r
case 2:goto s
default:j=f
goto d
}
t:c=float64(-3.141592653589793)
goto a
u:c=float64(3.141592653589793)
goto a
i:switch g-2{case 0:goto u
case 1:goto t
default:j=b
goto d
}
j:c=base.F64_copysign(float64(1.5707963267948966),b)
goto a
m:c=base.F64_copysign(float64(1.5707963267948966),b)
goto a
n:if uint32(e+67108864)<uint32(h){f=float64(0)
goto p
}
goto o
s:c=base.F64_add(base.F64_add(f,float64(-1.2246467991473532e-16)),float64(-3.141592653589793))
goto a
r:c=base.F64_sub(float64(3.141592653589793),base.F64_add(f,float64(-1.2246467991473532e-16)))
goto a
q:c=base.F64_neg(f)
goto a
}
func Fn37447(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int64,l4 int32)int32{a:=m.M
var c,b,e int64
var f,d int32
if l3!=0{goto a
}
b:return 1
a:c= *_i64(a,uint32(l1))
b=c+l3
if uint64(c)<=uint64(b){goto c
}
d:if l4!=0{goto e
}
f:return 0
g:f= *_i32(a,uint32(l0))
d=Fn38025(m,f,base.I32_wrap_i64(l2*b))
a=m.M
if d==0{goto h
}
*_i64(a,uint32(l1))=b
*_i32(a,uint32(l0))=d
goto b
c:e=base.I64_div_u_s(int64(4294967295),l2)
if uint64(b)<=uint64(e){goto g
}
goto d
e: *_i32(a,uint32(l4)+4)=0
*_i32(a,uint32(l4))=14
goto f
h:if l4!=0{goto i
}
j:return 0
i: *_i32(a,uint32(l4)+4)=0
*_i32(a,uint32(l4))=14
goto j
}
func Fn37469(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int32
if l0==0{if l2!=0{*_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=18
}else{}
return 0
}
b=Fn38022(m,56)
a=m.M
if b==0{if l2!=0{*_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=14
}else{}
return 0
}
c=b+8
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
*_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=l1
*_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+48)=0
d=Fn37487(m,l0,23637,b,l2)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn37499(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var g,b,d,h,i,e,j,f,c int32
var k int64
g=m.G0
b=g-16
m.G0=b
d= -1
h=int32(*_u8(a,uint32(l0)+40))
if h!=0{c=d
goto a
}
if uint32(l2)<=2{goto b
}
c:e=l0+12
if e!=0{goto d
}
e:c=d
a:m.G0=b+16
return c
f: *_i32(a,uint32(b)+8)=l2
*_i64(a,uint32(b))=l1
k=Fn37455(m,l0,b,16,6)
a=m.M
j=m.ExcPending
if j!=0{goto g
}
if k<0{c=d
goto a
}
f=0
*_u8(a,uint32(l0)+52)=uint8(f)
c=f
goto a
b:i= *_i32(a,uint32(l0)+32)
if i!=0{goto f
}
goto c
d: *_i32(a,uint32(e)+4)=0
*_i32(a,uint32(e))=18
goto e
g:return 0
}
func Fn37501(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var f,b,g,c,h,d,i,e int32
var j int64
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0))
if g!=0{goto b
}
h= *_i32(a,uint32(l0)+36)
if h!=1{goto c
}
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=l1
j=Fn37455(m,l0,b,16,12)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
e=base.I32_wrap_i64(j>>63)
a:m.G0=b+16
return e
b:c=l0+12
if c!=0{goto e
}
f:e= -1
goto a
e: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c))=28
goto f
c:d=l0+12
if d!=0{goto g
}
h:e= -1
goto a
g: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=18
goto h
d:return 0
}
func Fn37662(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,i,b,c,j,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
Fn37545(m,l0+48,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0))
Fn37542(m,h,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(l0)+40)
if c!=0{goto d
}
Fn37542(m,b,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn37542(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:o=m.G0
m.G0=o+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:m.T0[c].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn37542(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn38007(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,d,P,e,i,Q,j,k,B,R,C,D,E,l,n int32
var S,o,F,p,q,G,T,r,b,U,H,V,c,s,W,X int32
var t,u,I,Y,J,K,L,v,w,Z,x,N,f,y,aa,ab int32
var O int32
var g,h int64
z=0
if l0==z{goto d
}
d=l0
e:P=m.G0
e=P-32
g=0
*_i64(a,uint32(e)+24)=g
*_i64(a,uint32(e)+16)=g
*_i64(a,uint32(e)+8)=g
*_i64(a,uint32(e))=g
i=int32(*_u8(a,uint32(l1)))
if i==0{goto f
}
Q=int32(*_u8(a,uint32(l1)+1))
if Q!=0{goto g
}
q=0
h:G=q+1
T=int32(*_u8(a,uint32(d+q)))
if T==i{q=G
goto h
}
r=G-1
b:b=r+d
U=int32(*_u8(a,uint32(b)))
if U==0{goto i
}
V=m.G0
c=V-32
m.G0=c
s=int32(*_u8(a,uint32(l1)))
if s!=0{goto j
}
k:X=Fn37989(m,b,base.I32_extend8_s(s))
a=m.M
f=X
a:m.G0=c+32
y=f-b+b
aa=int32(*_u8(a,uint32(y)))
if aa!=0{goto l
}
*(*int32)(unsafe.Add(a,_consts[244]))=0
O=b
m:return O
d:A= *(*int32)(unsafe.Add(a,_consts[244]))
if A==0{O=z
goto m
}
d=A
goto e
f:r=0
goto b
g:j=l1+1
k=i
n:B=e+int32(uint32(k)>>3)&28
R= *_i32(a,uint32(B))
C=1
*_i32(a,uint32(B))=int32(int64(R)|int64(C<<(uint(k)%32)))
D=int32(*_u8(a,uint32(j)))
if D!=0{j=j+C
k=D
goto n
}
E=int32(*_u8(a,uint32(d)))
if E==0{p=d
goto c
}
l=d
n=E
o:S= *_i32(a,uint32(e+int32(uint32(n)>>3)&28))
if int32(uint32(S)>>(uint(n)%32))&1==0{p=l
goto c
}
o=l+1
F=int32(*_u8(a,uint32(o)))
if F!=0{l=o
n=F
goto o
}
p=o
c:r=p-d
goto b
i:H=0
*(*int32)(unsafe.Add(a,_consts[244]))=H
return H
p:h=0
*_i64(a,uint32(c)+24)=h
*_i64(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=h
*_i64(a,uint32(c))=h
t=l1+1
u=s
q:I=c+int32(uint32(u)>>3)&28
Y= *_i32(a,uint32(I))
J=1
*_i32(a,uint32(I))=int32(int64(Y)|int64(J<<(uint(u)%32)))
K=int32(*_u8(a,uint32(t)))
if K!=0{t=t+J
u=K
goto q
}
L=int32(*_u8(a,uint32(b)))
if L==0{f=b
goto a
}
v=b
w=L
r:Z= *_i32(a,uint32(c+int32(uint32(w)>>3)&28))
if int32(uint32(Z)>>(uint(w)%32))&1!=0{f=v
goto a
}
x=v+1
N=int32(*_u8(a,uint32(x)))
if N!=0{v=x
w=N
goto r
}
f=x
goto a
j:W=int32(*_u8(a,uint32(l1)+1))
if W!=0{goto p
}
goto k
l: *(*int32)(unsafe.Add(a,_consts[244]))=y+1
ab=0
*_u8(a,uint32(y))=uint8(ab)
return b
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
