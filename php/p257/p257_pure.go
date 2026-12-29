//go:build !arm64 && !amd64

package p257
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p256"
"unsafe"
)
func Fn277(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,i,d,j,k,l,n,o,p,c,q,r,b int32
var s,t,u,v int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto d
}
d=l0+16
j= *_i32(a,uint32(d))
k= *_i32(a,uint32(j)+16)
l= *(*int32)(unsafe.Add(a,_consts[0]))
n= *_i32(a,uint32(l)+12)
o= *_i32(a,uint32(n)+12)
p= *_i32(a,uint32(o)+296)
c=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,k,d,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c!=0{goto e
}
b:v=m.G0
m.G0=v+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto b
}
a:return
e:r= *(*int32)(unsafe.Add(a,_consts[1]))
b=Fn11440(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn13598(m,b,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(c)+72)=0
*_i32(a,uint32(b)+48)=c
u=0
*_u8(a,uint32(b)+52)=uint8(u)
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=b
goto b
}
func Fn411(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j int32
c=m.G0
b=c+ -64
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+52)=8876453
*_i32(a,uint32(b)+48)=8467039
Fn9007(m,2,c+-16)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+36)=9395937
*_i32(a,uint32(b)+32)=8743495
Fn9007(m,2,c+-32)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+20)=g
*_i32(a,uint32(b)+16)=8743534
Fn9007(m,2,c+-48)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+4)=9066992
*_i32(a,uint32(b))=8570304
Fn9007(m,2,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn9008(m)
a=m.M
j=m.ExcPending
if j==0{m.G0=b- -64
return
}
a:return
}
func Fn416(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,k,b,c,l,n,e,o,d,f,p,q,r,s int32
var t,g,u,v,w int32
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0)+20)
b=k-1
*_i32(a,uint32(l0)+20)=b
if b==0{goto c
}
d:w=m.G0
m.G0=w+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:c= *_i32(a,uint32(l0)+12)
if c!=0{goto e
}
f:e= *_i32(a,uint32(l0))
if e!=0{goto g
}
h:d= *_i32(a,uint32(l0)+4)
if d!=0{goto i
}
j:Fn11415(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto d
e:l= *_i32(a,uint32(c))
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n==0{goto f
}
a:return 0
g:Fn15366(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto h
i:f= *_i32(a,uint32(d))
if f!=0{goto k
}
g=d
l:Fn11415(m,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto j
k:Fn13313(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(q))
Fn11459(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+4)
g=t
goto l
}
func Fn489(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l int32
c=m.G0
b=c+ -64
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+52)=9066992
*_i32(a,uint32(b)+48)=8466967
Fn9007(m,2,c+-16)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn18779(m,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+32)=8743131
Fn9007(m,2,c+-32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+20)=9381857
*_i32(a,uint32(b)+16)=8743269
Fn9007(m,2,c+-48)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+4)=27964832
*_i32(a,uint32(b))=8860800
Fn9007(m,2,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn9008(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11006(m,l0)
a=m.M
l=m.ExcPending
if l==0{m.G0=b- -64
return
}
a:return
}
func Fn551(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,h,i,j,k,l,c,n,o,p int32
d=0
e=m.G0
b=e-16
m.G0=b
*_u8(a,uint32(b)+15)=uint8(d)
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
g=Fn11538(m,f,9136266,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:i=int32(*_u8(a,uint32(b)+15))
j=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=j
l= *(*int32)(unsafe.Add(a,_consts[3]))
if i!=0{goto d
}
c=308
e:Fn18056(m,l,2,c,l1,11327,11328,11329)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l1))
Fn13340(m,o,309,310,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto c
d:c=307
goto e
}
func Fn620(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,C,s,g,h,t,X,Y,D,E,F,l,n,Z,aa,ab int32
var G,H,ac,c,i,ad,I,J,u,d,v,e,w,ae,af,x int32
var K,L,N,o,p,ag,ah,ai,O,P,Q,y,R,S,z,T int32
var A,j,k,B,aj,ak,U,V,W,q,r,al,am,an,ao,f int32
b=0
C=int32(*_u8(a,uint32(l0)))
if C==b{l=l1
n=b
goto b
}
s=l0+1
g=l1
h=C
h:t=int32(*_u8(a,uint32(g)))
if t==0{goto i
}
if h==t{goto e
}
X=Fn37838(m,h)
a=m.M
Y=Fn37838(m,t)
a=m.M
if X==Y{goto e
}
l=g
n=h
b:Z=Fn37838(m,n)
a=m.M
aa=int32(*_u8(a,uint32(l)))
ab=Fn37838(m,aa)
a=m.M
if Z-ab==0{goto j
}
G=42
H=Fn37989(m,l1,G)
a=m.M
ac=int32(*_u8(a,uint32(H)))
if ac==G{goto k
}
c=0
l:if c==0{f=b
goto a
}
i=c-l1
ad=Fn37982(m,l1,46,i)
a=m.M
if ad!=0{f=b
goto a
}
if l1!=c{goto m
}
n:P=c+1
Q=Fn37997(m,P)
a=m.M
y=Fn37997(m,l0)
a=m.M
R=Q+i
if uint32(y)<uint32(R){f=b
goto a
}
S=l0+y-Q
z=0
T=int32(*_u8(a,uint32(P)))
if T==z{q=S
r=z
goto c
}
A=c+2
j=S
k=T
o:B=int32(*_u8(a,uint32(j)))
if B==0{goto p
}
if k==B{goto f
}
aj=Fn37838(m,k)
a=m.M
ak=Fn37838(m,B)
a=m.M
if aj==ak{goto f
}
q=j
r=k
c:al=Fn37838(m,r)
a=m.M
am=int32(*_u8(a,uint32(q)))
an=Fn37838(m,am)
a=m.M
if al-an!=0{f=b
goto a
}
ao=Fn37982(m,l0+i,46,y-R)
a=m.M
f=base.B2i32(ao==0)
a:return f
q:l=E
n=b
goto b
i:l=g
n=h
goto b
e:D=1
E=g+D
F=int32(*_u8(a,uint32(s)))
if F!=0{s=s+D
g=E
h=F
goto h
}
goto q
j:return 1
k:c=H
goto l
m:if i==0{goto r
}
I=int32(*_u8(a,uint32(l0)))
if I!=0{goto s
}
N=l1
t:o=N
p=0
d:ag=Fn37838(m,p)
a=m.M
ah=int32(*_u8(a,uint32(o)))
ai=Fn37838(m,ah)
a=m.M
O=ag-ai
u:if O!=0{f=b
goto a
}
goto n
r:O=0
goto u
s:J=1
u=l0+J
d=l1
v=i-J
e=I
v:w=int32(*_u8(a,uint32(d)))
if w==0{o=d
p=e
goto d
}
if v==0{o=d
p=e
goto d
}
if e!=w{goto w
}
x:x=1
K=d+x
L=int32(*_u8(a,uint32(u)))
if L!=0{u=u+x
d=K
v=v-x
e=L
goto v
}
N=K
goto t
w:ae=Fn37838(m,e)
a=m.M
af=Fn37838(m,w)
a=m.M
if ae!=af{o=d
p=e
goto d
}
goto x
g:q=V
r=z
goto c
p:q=j
r=k
goto c
f:U=1
V=j+U
W=int32(*_u8(a,uint32(A)))
if W!=0{A=A+U
j=V
k=W
goto o
}
goto g
goto g
}
func Fn652(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,f,a,c,g,j,k,l,d,h,i int32
e=l0+1
if l1-e<2{goto a
}
f=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
a=l0
c=e
d:g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
switch g-91{case 0:goto e
case 1:goto f
case 2:goto a
default:}
b:if f==g{goto g
}
c:d=c
h:h=1
i=d+h
if h<l1-i{a=d
c=i
goto d
}
a:return 0
i: *(*int32)(unsafe.Add(b,uint32(l2)))=c
return 1
e:k=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if k==f{goto a
}
goto b
f:j=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if j&254!=92{goto b
}
d=a+2
goto h
g:l=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if l==93{goto i
}
goto c
goto c
}
func Fn721(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,e,i,d,b,c,j,f,k int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[4]))
if uint32(e)<=5{goto b
}
d=8646096
c:b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
if b!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
k=0
*_u8(a,uint32(b+f))=uint8(k)
return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
d:return
b:i= *_i32(a,uint32(e<<2)+uint32(_consts[5]))
d=i
goto c
e:base.MemoryCopy(m,f,d,b)
goto f
}
func Fn750(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,c,i,j,k,d,e,l,n,o,f int32
g=m.G0
b=g-16
m.G0=b
h=1
*_u8(a,uint32(b)+15)=uint8(h)
c= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
j=Fn11538(m,i,9136266,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j== -1{goto a
}
d= *_i32(a,uint32(c-68))
if d==0{goto c
}
n=int32(*_u8(a,uint32(c-72)))
if n!=1{goto d
}
o=int32(*_u8(a,uint32(b)+15))
if o!=0{goto e
}
f=255
f: *_i32(a,uint32(d)+72)=f
*_i32(a,uint32(l1)+8)=3
a:m.G0=b+16
return
b:return
c:e=0
Fn13876(m,e,9048417,e)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
d: *_i32(a,uint32(l1)+8)=2
goto a
e:f= -1
goto f
}
func Fn804(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,c,j,k,e,d,l,n,o,p,q,f,r,s,t int32
var u,g,h int32
b= *_i32(a,uint32(l0)+4)
i=int32(*_u8(a,uint32(b)+12))
if i&1!=0{goto b
}
k= *_i32(a,uint32(b)+8)
e= *_i32(a,uint32(b)+4)
if uint32(k)<uint32(e+l2){goto c
}
n= *_i32(a,uint32(b))
o=Fn23066(m,n,l1,l2,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto d
}
q= *_i32(a,uint32(b)+4)
f=q+l2
r= *_i32(a,uint32(b)+8)
if uint32(r)<=uint32(f){goto e
}
g=f
f: *_i32(a,uint32(b)+4)=g
h=l2
g:return h
b:c=0
Fn743(m,c,c,8408594,c)
a=m.M
j=m.ExcPending
if j==0{return-1
}
a:return 0
c:d=0
Fn743(m,d,d,9325654,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return-1
d:h= -1
goto g
e:s=int32(*_u16(a,uint32(l0)+80))
t=s|8
*_u16(a,uint32(l0)+80)=uint16(t)
u= *_i32(a,uint32(b)+8)
g=u
goto f
}
func Fn1030(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,c,l,n,o,d,p,q,e,f,b,g,r,s,h int32
var t,u,i int32
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l1)+16)
if j==k{goto b
}
o=Fn1031(m,l0,l1,l2,0)
a=m.M
switch o+1{case 0:goto c
case 1:goto d
case 2:goto e
default:i=0
}
f:return i
b:c=Fn1039(m,l0,l1)
a=m.M
l=m.ExcPending
if l==0{n= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c)+16)=n
return c
}
a:return 0
e:h=Fn1040(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(h)+16)=u
i=h
goto f
d:e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l1)+4)
if uint32(f)<uint32(e){goto g
}
b=f
h:if uint32(b)<uint32(l2){goto i
}
g=b
j:r=Fn1043(m,1,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return r
c:d=Fn1040(m,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d)+16)=q
return d
g:b=e
goto h
i:g=l2
goto j
}
func Fn1061(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,c,l,n,o,d,p,q,e,f,b,g,r,s,h int32
var t,u,i int32
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l1)+16)
if j!=k{goto b
}
o=Fn1031(m,l0,l1,l2,0)
a=m.M
switch o+1{case 0:goto c
case 1:goto d
case 2:goto e
default:i=0
}
f:return i
b:c=Fn1039(m,l0,l1)
a=m.M
l=m.ExcPending
if l==0{n= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c)+16)=n
return c
}
a:return 0
e:h=Fn1040(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(h)+16)=u
i=h
goto f
d:e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l1)+4)
if uint32(f)<uint32(e){goto g
}
b=f
h:if uint32(b)<uint32(l2){goto i
}
g=b
j:r=Fn1043(m,1,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return r
c:d=Fn1040(m,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d)+16)=base.B2i32(q==0)
return d
g:b=e
goto h
i:g=l2
goto j
}
func Fn1122(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e,f,g,h int32
var c int64
d=m.G0
a=d-32
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+16))=a+24
f=Fn11538(m,e,8805266,a+16)
b=m.M
g=m.ExcPending
if g!=0{goto b
}
if f== -1{goto a
}
c= *(*int64)(unsafe.Add(b,uint32(a)+24))
if uint64(c-106751993607889)<=18446637321718384314{goto c
}
*(*int32)(unsafe.Add(b,uint32(l1)+8))=4
*(*int64)(unsafe.Add(b,uint32(l1)))=c*86400-210866803200
a:m.G0=a+32
return
b:return
c: *(*int64)(unsafe.Add(b,uint32(a)))=106751993607888
Fn11511(m,1,9012416,a)
b=m.M
h=m.ExcPending
if h!=0{goto b
}
goto a
goto a
}
func Fn1260(m*base.Module,l0 int32){a:=m.M
var e,c,j,f,k,g,d,h,l,n,b,o,p,i,q,r int32
_=l
e=l0-8
c= *_i32(a,uint32(e))
if c==0{goto c
}
j= *_i32(a,uint32(c)+40)
f=j&32
if f==0{goto d
}
e:g=0
*_i32(a,uint32(e))=g
d=l0-4
h= *_i32(a,uint32(d))
if h==g{goto c
}
l=Fn13309(m,27971168,h)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b= *_i32(a,uint32(d))
o=int32(*_u8(a,uint32(b)+4))
if o&64!=0{goto b
}
p= *_i32(a,uint32(b))
i=p-1
*_i32(a,uint32(b))=i
if i!=0{goto b
}
if f!=0{goto f
}
Fn11415(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b: *_i32(a,uint32(d))=0
c:Fn13600(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
d:Fn1264(m,c)
a=m.M
k=m.ExcPending
if k==0{goto e
}
a:return
f:Fn38023(m,b)
a=m.M
goto b
}
func Fn1295(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,h,c,i,d,j,e,k,f,l,g,n,o int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+16)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+20)
if c!=0{goto f
}
g: *_i64(a,uint32(l0)+16)=0
d= *_i32(a,uint32(l0)+24)
if d!=0{goto h
}
i: *_i64(a,uint32(l0)+24)=0
e= *_i32(a,uint32(l0)+32)
if e!=0{goto j
}
k:f= *_i32(a,uint32(l0)+36)
if f!=0{goto l
}
m: *_i64(a,uint32(l0)+32)=0
g= *_i32(a,uint32(l0)+40)
if g!=0{goto n
}
o: *_i64(a,uint32(l0)+40)=0
if l1!=0{goto p
}
Fn11415(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
d:Fn11415(m,b)
a=m.M
h=m.ExcPending
if h==0{goto e
}
a:return
f:Fn11415(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto g
h:Fn11415(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto i
j:Fn11415(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto k
l:Fn11415(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto m
n:Fn11415(m,g)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto o
p:Fn38023(m,l0)
a=m.M
return
}
func Fn1491(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,c,b,d,e,f,k,l,n,g,o,h,p,i,q,r int32
var s,t int32
j=m.G0
c=16
b=j-c
m.G0=b
d= *_i32(a,uint32(l0)+16)
e=d-c
f= *_i32(a,uint32(e))
if f==0{goto c
}
g= *_i32(a,uint32(l2)+16)
if g<0{goto d
}
h= *_i32(a,uint32(f))
p= *_i32(a,uint32(h)+32)
i=Fn15386(m,p,l2+20,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn1488(m,l1,h,e,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if uint32(r-1)<4294967294{goto b
}
Fn15359(m,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+16
return
c:k= *_i32(a,uint32(d)+16)
l= *_i32(a,uint32(k)+4)
*_i32(a,uint32(b))=l
Fn13876(m,0,9202913,b)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
d:Fn11511(m,2,8841766,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn1507(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,j,b,k,l,g,c,d,n,h,i int32
e=0
if l0==e{b=e
goto a
}
f= *_i32(a,uint32(l0))
if f==0{b=e
goto a
}
j= *_i32(a,uint32(f))
b=j
a:if b==0{goto b
}
l= *_i32(a,uint32(b)+48)
if l!=3{goto c
}
g= *_i32(a,uint32(b)+56)
c=Fn37997(m,g)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
if c!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
i=0
*_u8(a,uint32(c+h))=uint8(i)
return i
b:Fn1428(m,11,1)
a=m.M
k=m.ExcPending
if k==0{return-1
}
d:return 0
c: *_i32(a,uint32(l1)+8)=1
return 0
e:base.MemoryCopy(m,h,g,c)
goto f
}
func Fn1512(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,d,i,j,e,s,f,k,t,u,l,v int32
var w,x,c,g,n,y,h,z,A int32
o=m.G0
b=o-16
m.G0=b
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
q=Fn11538(m,p,8635180,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
d= *_i32(a,uint32(b)+12)
if d==0{goto f
}
i=1
j=0
e=Fn15204(m,d,-1,j)
a=m.M
if e==j{f=i
goto c
}
if d==e{f=i
goto c
}
s=int32(*_u8(a,uint32(e)))
f=base.B2i32(s&255!=0)
c:k=f
g:if k!=0{goto h
}
u= *_i32(a,uint32(b)+12)
l=Fn15384(m,0,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l==0{goto i
}
x= *_i32(a,uint32(l0)+16)
c=x-16
g=0
if c==g{h=g
goto d
}
n= *_i32(a,uint32(c))
if n==0{h=g
goto d
}
y= *_i32(a,uint32(n))
h=y
d:if h!=0{goto j
}
e:Fn443(m,c,l,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=b+16
return
a:return
f:k= -1
goto g
h:Fn1428(m,5,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
i:Fn1428(m,11,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
j:Fn448(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto e
goto e
}
func Fn1555(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,D,k,h,b,l,t,E,F,u,G,c,v,n,i,d int32
var o,w,H,I,x,J,e,y,p,j,f,q,z,K,L,A int32
var N,g,B,C,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,r int32
s= *_i32(a,uint32(l1)+36)
if s==0{goto a
}
D= *_i32(a,uint32(s)+12)
if D==0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[6]))
h=0
b= *_i32(a,uint32(l1)+36)
if b==h{c=h
goto b
}
l= *_i32(a,uint32(b)+16)
if k==l{goto g
}
if l&1!=0{goto h
}
t=l
i:if t!=0{c=h
goto b
}
E= *_i32(a,uint32(b)+8)
F=Fn15581(m,E,k)
a=m.M
if F==0{c=h
goto b
}
u=1
G= *_i32(a,uint32(b)+16)
if G!=0{c=u
goto b
}
*_i32(a,uint32(b)+16)=k
c=u
b:v=c
j:if v!=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[7]))
i=0
d= *_i32(a,uint32(l1)+36)
if d==i{e=i
goto c
}
o= *_i32(a,uint32(d)+16)
if n==o{goto k
}
if o&1!=0{goto l
}
w=o
m:if w!=0{e=i
goto c
}
H= *_i32(a,uint32(d)+8)
I=Fn15581(m,H,n)
a=m.M
if I==0{e=i
goto c
}
x=1
J= *_i32(a,uint32(d)+16)
if J!=0{e=x
goto c
}
*_i32(a,uint32(d)+16)=n
e=x
c:y=e
n:if y!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[8]))
j=0
f= *_i32(a,uint32(l1)+36)
if f==j{g=j
goto d
}
q= *_i32(a,uint32(f)+16)
if p==q{goto o
}
if q&1!=0{goto p
}
z=q
q:if z!=0{g=j
goto d
}
K= *_i32(a,uint32(f)+8)
L=Fn15581(m,K,p)
a=m.M
if L==0{g=j
goto d
}
A=1
N= *_i32(a,uint32(f)+16)
if N!=0{g=A
goto d
}
*_i32(a,uint32(f)+16)=p
g=A
d:B=g
r:if B!=0{goto a
}
C= -1
O= *_i32(a,uint32(l0)+8)
P= *_i32(a,uint32(l1)+36)
Q= *_i32(a,uint32(P)+12)
R= *_i32(a,uint32(l0))
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,O,Q)
a=m.M
T=m.ExcPending
if T!=0{goto e
}
if S!=0{r=C
goto f
}
U= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(l0)+4)
W=m.T0[V].(func(*base.Module,int32,int32,int32)int32)(m,U,9362624,1)
a=m.M
X=m.ExcPending
if X!=0{goto e
}
if W!=0{r=C
goto f
}
a:Y= *_i32(a,uint32(l0)+8)
Z= *_i32(a,uint32(l1)+8)
aa= *_i32(a,uint32(l0))
ab=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,Y,Z)
a=m.M
ac=m.ExcPending
if ac!=0{goto e
}
r=ab
f:return r
g:v=1
goto j
h:t=0
goto i
k:y=1
goto n
l:w=0
goto m
o:B=1
goto r
p:z=0
goto q
e:return 0
}
func Fn1573(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,b,h,c,i,j,k,l,n,d,o int32
if l2==0{goto c
}
b=Fn11462(m,(l2+28)&-8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+16)=l2
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
c=b+20
if l2!=0{goto d
}
e:i=0
*_u8(a,uint32(l2+c))=uint8(i)
j=Fn1571(m,l0,b,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{goto b
}
n= *_i32(a,uint32(b))
d=n-1
*_i32(a,uint32(b))=d
if d!=0{goto b
}
Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:return j
c:e= *(*int32)(unsafe.Add(a,_consts[9]))
f=Fn1571(m,l0,e,l3)
a=m.M
g=m.ExcPending
if g==0{return f
}
a:return 0
d:base.MemoryCopy(m,c,l1,l2)
goto e
}
func Fn1877(m*base.Module,l0 int32,l1 int32){b:=m.M
var f,a,g,h,i,j,c,d,k,l,n,o,p,e int32
f=m.G0
a=f-32
m.G0=a
g= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+12))=a+24
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+16
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+28
*(*int32)(unsafe.Add(b,uint32(a)))=a+20
h=Fn11538(m,g,8549570,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *(*int32)(unsafe.Add(b,uint32(l0)+16))
c= *(*int32)(unsafe.Add(b,uint32(j-16)))
if c==0{goto c
}
l= *(*int32)(unsafe.Add(b,uint32(a)+20))
n= *(*int32)(unsafe.Add(b,uint32(a)+16))
o=Fn16171(m,c,l,n)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto d
}
e=3
e: *(*int32)(unsafe.Add(b,uint32(l1)+8))=e
b:m.G0=a+32
return
a:return
c:d=0
Fn13876(m,d,8450314,d)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
d:e=2
goto e
}
func Fn1912(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int64)int32{d:=m.M
var e,f int64
var a,g,i,j,b,k,h,c int32
if l1==l2{c=l0
goto a
}
if l3<=l1{goto b
}
if l0==0{goto b
}
e=l3-l1
a=l0+base.I32_wrap_i64(l1)<<4
c:g=a+8
i=int32(*(*uint8)(unsafe.Add(d,uint32(g))))
if i!=0{goto d
}
e:f=e-1
if f!=0{e=f
a=a+16
goto c
}
b:b=Fn11463(m,l0,base.I32_wrap_i64(l1)<<4)
d=m.M
k=m.ExcPending
if k!=0{goto f
}
if l1<=l2{c=b
goto a
}
h=base.I32_wrap_i64(l1-l2)<<4
if h==0{c=b
goto a
}
base.MemoryFill(m,b+base.I32_wrap_i64(l2)<<4,int32(0),h)
c=b
a:return c
d:Fn13803(m,a)
d=m.M
j=m.ExcPending
if j==0{*(*int32)(unsafe.Add(d,uint32(g)))=0
goto e
}
f:return 0
}
func Fn1929(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,g,h,b,i,j int64
var k,c,l,n,o,d,f,p int32
e= *_i64(a,uint32(l0)+32)
g= *_i64(a,uint32(l0)+8)
if e==g{goto a
}
b:c= *_i32(a,uint32(l1))
l= *_i32(a,uint32(l1)+4)
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l0)+24)
d=n+o<<4
f= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(d)+8)=f
*_i32(a,uint32(d)+4)=l
*_i32(a,uint32(d))=c
if f&65280!=0{goto c
}
d:h= *_i64(a,uint32(l0)+32)
b=1
*_i64(a,uint32(l0)+32)=h+b
i= *_i64(a,uint32(l0)+8)
j= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=(i-b)&(j+b)
return
a:Fn1925(m,l0,e<<1)
a=m.M
k=m.ExcPending
if k==0{goto b
}
return
c:p= *_i32(a,uint32(c))
*_i32(a,uint32(c))=p+1
goto d
}
func Fn1951(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,c int32
var k,l int64
d=m.G0
b=d-48
m.G0=b
k= *_i64(a,uint32(l1))
e= *_i32(a,uint32(l1)+8)
l= *_i64(a,uint32(l0))
f= *_i32(a,uint32(l0)+8)
*(*int32)(unsafe.Add(a,_consts[10]))=2
*(*int32)(unsafe.Add(a,_consts[11]))=b
*(*int32)(unsafe.Add(a,_consts[12]))=b+16
*_i32(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=l
*_i32(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=k
g=Fn12021(m,27975176,27975224)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto b
}
c=0
c:m.G0=b+48
return c
a:return 0
b:Fn13640(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b))
c=j
goto c
}
func Fn1953(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,c int32
var k,l int64
d=m.G0
b=d-48
m.G0=b
k= *_i64(a,uint32(l1)+16)
e= *_i32(a,uint32(l1)+24)
l= *_i64(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+24)
*(*int32)(unsafe.Add(a,_consts[10]))=2
*(*int32)(unsafe.Add(a,_consts[11]))=b
*(*int32)(unsafe.Add(a,_consts[12]))=b+16
*_i32(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=l
*_i32(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=k
g=Fn12021(m,27975176,27975224)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto b
}
c=0
c:m.G0=b+48
return c
a:return 0
b:Fn13640(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b))
c=j
goto c
}
func Fn1955(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,h,i,c,j,k,d,l,e,f,n int32
g=m.G0
b=g-16
m.G0=b
h=Fn1954(m,l0,l1,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
c= *_i32(a,uint32(b)+12)
j=int32(*_u8(a,uint32(c)+24))
if j==0{goto b
}
Fn13803(m,c+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(c)+24)=0
b:if l2==0{goto c
}
d= *_i32(a,uint32(l2))
l= *_i32(a,uint32(l2)+4)
e= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(e)+24)=f
*_i32(a,uint32(e)+20)=l
*_i32(a,uint32(e)+16)=d
if f&65280==0{goto c
}
n= *_i32(a,uint32(d))
*_i32(a,uint32(d))=n+1
c:m.G0=b+16
return
a:return
}
func Fn2053(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,b,c,k,d,l,e,f,n,g,h,i,o,p,q,r int32
var s int64
j=m.G0
b=j-16
m.G0=b
c=l0-8
Fn1922(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d= *_i32(a,uint32(c))
if l1==0{goto c
}
e=int32(*_u8(a,uint32(l1)+8))
if e==10{goto d
}
g=l1
h=e
e:i=h&255
if i!=4{goto f
}
s= *_i64(a,uint32(g))
Fn1927(m,d,s,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b+16
return
a:return
c:Fn1929(m,d,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d:f= *_i32(a,uint32(l1))
n=int32(*_u8(a,uint32(f)+16))
g=f+8
h=n
goto e
f:o= *(*int32)(unsafe.Add(a,_consts[13]))
p= *_i32(a,uint32(i<<2)+uint32(_consts[14]))
*_i32(a,uint32(b))=p
Fn1920(m,o,8754563,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn2072(m*base.Module,l0 int32){a:=m.M
var b,d,g,c,e,h,i,f,j,k,l,n,o,p,q,r int32
b= *_i32(a,uint32(l0-80))
d= *_i32(a,uint32(b)+12)
if d!=0{goto c
}
g= *_i32(a,uint32(b)+8)
if g!=0{goto d
}
e:k= *_i32(a,uint32(b))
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
f:o=int32(*_u8(a,uint32(l0-4)))
if o!=1{goto b
}
p= *_i32(a,uint32(l0-72))
if p==0{goto b
}
Fn13803(m,l0+-64)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
c: *_i32(a,uint32(b)+12)=d-1
goto f
d:c=0
e=0
g:h= *_i32(a,uint32(b))
Fn13803(m,h+c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
f=e+1
j= *_i32(a,uint32(b)+8)
if uint32(f)<uint32(j){c=c+16
e=f
goto g
}
goto e
a:return
}
func Fn2092(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,i,j,k,l,b,d,n,e,o int32
var p int64
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-8))
p= *_i64(a,uint32(c)+32)
if p==0{goto c
}
k= *_i32(a,uint32(c))
l= *_i32(a,uint32(c)+16)
b=k+l<<4
d:if b==0{goto a
}
d= *_i32(a,uint32(b))
n= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=n
*_i32(a,uint32(l1))=d
if e&65280==0{goto a
}
o= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+1
a:return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
c:i= *(*int32)(unsafe.Add(a,_consts[15]))
Fn1920(m,i,8891695,0)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
b=0
goto d
}
func Fn2165(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,e,k,l,c,n,f,b,o,p,q,r,d int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(i-8))
e= *_i32(a,uint32(j))
k= *_i32(a,uint32(e)+12)
if k!=0{goto c
}
b=0
d:if b==0{goto e
}
q=Fn2003(m,b,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=q
f:if d!=0{goto g
}
*_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
c:l= *_i32(a,uint32(e))
c=l+8
h:n=int32(*_u8(a,uint32(c)))
f=c+32
if n==0{c=f
goto h
}
b=f-40
goto d
e:o= *(*int32)(unsafe.Add(a,_consts[15]))
Fn1920(m,o,8891695,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
goto f
g: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=d
return
}
func Fn2173(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,d,b,l,n,o,e,f,g,c,p,q,h,r int32
var s int32
var t int64
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
k= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(k-8))
b=Fn1921(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(d))
t=int64(*_u32(a,uint32(n)+12))
Fn1924(m,b,t)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+8)
if f!=0{goto c
}
d:if b!=0{goto e
}
*_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
c:g= *_i32(a,uint32(e))
c=g
f:p=int32(*_u8(a,uint32(c+8)))
if p!=0{goto g
}
h:h=c+32
if uint32(h)<uint32(g+f<<5){c=h
goto f
}
goto d
g:Fn1929(m,b,c+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto h
e:r=Fn1992(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=r
return
}
func Fn2224(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,e,l,f,c,n,o,g,p,q,r,d int32
_=q
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto c
}
d:m.G0=b+16
return
a:return
c:e=2
l= *_i32(a,uint32(b)+12)
f=0
c=Fn11241(m,l,9137603,8,f,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{d=e
goto b
}
o= *_i32(a,uint32(b)+12)
g=Fn8983(m,c,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn11207(m,c,3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g==0{d=e
goto b
}
*_i64(a,uint32(l1))=base.I64_extend_i32_s(g)
d=4
b: *_i32(a,uint32(l1)+8)=d
goto d
}
func Fn2253(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,b,v,i,w,x,j,y,c,k,z,A,d,e,f,l int32
var n,o,g,p,h,q,r,s,t int32
u=m.G0
b=u-864
m.G0=b
v= *_i32(a,uint32(l0))
i=Fn2246(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l1))
j=Fn2246(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if i==j{goto b
}
if uint32(j)<uint32(i){goto c
}
s=1
d:t=s
e:m.G0=b+864
return t
a:return 0
b:c=432
k=b+c
z= *_i32(a,uint32(l0))
base.MemoryCopy(m,k,z,c)
A= *_i32(a,uint32(l1))
base.MemoryCopy(m,b,A,c)
d=0
*_i32(a,uint32(b)+452)=d
*_i32(a,uint32(b)+20)=d
e=k
f=b
l=c
f:n=int32(*_u8(a,uint32(e)))
o=int32(*_u8(a,uint32(f)))
if n==o{goto g
}
h=n-o
h:if h<=0{goto i
}
q= -1
j:if h!=0{goto k
}
r=0
l:t=r
goto e
g:g=1
p=l-g
if p!=0{e=e+g
f=f+g
l=p
goto f
}
h=d
goto h
i:q=1
goto j
k:r=q
goto l
c:s= -1
goto d
}
func Fn2327(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if b!=0{goto b
}
c:d=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
if d!=0{goto d
}
e:f=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
if f!=0{goto f
}
g:h=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
if h!=0{goto h
}
i:j=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if j!=0{goto j
}
k:return 0
b:Fn13803(m,27975920)
a=m.M
c=m.ExcPending
if c==0{*(*int32)(unsafe.Add(a,_consts[16]))=0
goto c
}
a:return 0
d:Fn13803(m,27975904)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[17]))=0
goto e
f:Fn13803(m,27975936)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[18]))=0
goto g
h:Fn13803(m,27975968)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[19]))=0
goto i
j:Fn13803(m,27975952)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[20]))=0
goto k
}
func Fn2612(m*base.Module,l0 float64,l1 float64)float64{var b,a,c float64
b=base.F64_mul(l0,l0)
a=base.F64_abs(l0)
if base.F64_lt(a,float64(1))!=0{return base.F64_add(base.F64_sub(base.F64_mul(a,base.F64_mul(b,base.F64_sub(float64(2),l1))),base.F64_mul(b,base.F64_sub(float64(3),l1))),float64(1))
}
if base.F64_lt(a,float64(2))!=0{c=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a,base.F64_mul(b,base.F64_neg(l1))),base.F64_mul(b,base.F64_mul(l1,float64(5)))),base.F64_mul(a,base.F64_mul(l1,float64(-8)))),base.F64_mul(l1,float64(4)))
}else{c=float64(0)
}
return c
}
func Fn2614(m*base.Module,l0 float64,l1 float64)float64{var b,a float64
b=float64(0)
if base.F64_lt(l0,float64(-1))!=0{a=b
goto a
}
if base.F64_lt(l0,float64(0))!=0{goto b
}
if base.F64_lt(l0,float64(1))==0{a=b
goto a
}
a=base.F64_add(base.F64_mul(l0,base.F64_mul(l0,base.F64_mul(base.F64_add(base.F64_add(l0,l0),float64(-3)),float64(0.9200000166893005)))),float64(1))
a:return a
b:return base.F64_add(base.F64_mul(l0,base.F64_mul(l0,base.F64_mul(base.F64_sub(float64(-3),base.F64_add(l0,l0)),float64(0.9200000166893005)))),float64(1))
}
func Fn2822(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,c,s,g,t,h,d,u,v,i,w,j,k,x,l,n int32
var y,z,A,o,b,B,e,f,p,C,D,E,F,q int32
r=m.G0
c=r-16
m.G0=c
s= *_i32(a,uint32(l0)+28)
if s!=1{goto d
}
d=l0+48
u=Fn2785(m,d,c+12,1,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u!=0{goto e
}
i=1
w= *(*int32)(unsafe.Add(a,_consts[21]))
if w!=0{e=d
f=i
goto c
}
j=int32(*_u8(a,uint32(d)+8))
if j==10{goto f
}
l=d
n=j
g:switch n&255-2{case 0:goto h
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
default:o=8793884
}
w:b=o
a: *_i32(a,uint32(c))=b
Fn11510(m,1,8752155,c)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
e=d
f=i
c:p=0
Fn11503(m,1,f,p,p,e)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
x:m.G0=c+16
return
e:D= *_i32(a,uint32(c)+12)
E=Fn14195(m,D)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E!=0{goto y
}
q=2
z: *_i32(a,uint32(l1)+8)=q
goto x
d:g=1
Fn11502(m,g,g)
a=m.M
t=m.ExcPending
if t==0{h=0
e=h
f=h
goto c
}
b:return
u:o=8787396
goto w
i:b=8879606
goto a
h:b=8905609
goto a
p:base.Wasm_trap_unreachable()
for{}
v:b=8524527
goto a
t:b=9023364
goto a
s:b=9017202
goto a
m:b=8423666
goto a
r:b=8952703
goto a
q:b=8952984
goto a
o:b=8987399
goto a
l:b=8850815
goto a
k:b=8524692
goto a
j:b=8482294
goto a
n:y= *_i32(a,uint32(l))
z= *_i32(a,uint32(y)+16)
A= *_i32(a,uint32(z)+4)
b=A+20
goto a
f:k= *_i32(a,uint32(d))
x=int32(*_u8(a,uint32(k)+16))
l=k+8
n=x
goto g
y:q=3
goto z
}
func Fn3020(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,y,z,A,f,B,C,g,D,E,h,i,d,c,F int32
var e,o,p,q,G,r,H,s,I,J,j,k,l,t,u,K int32
var L,v,n,w int32
x=m.G0
b=x-16
m.G0=b
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
z=Fn11538(m,y,8391203,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto b
}
f= *_i32(a,uint32(b)+12)
B=int32(*_u8(a,uint32(f)+8))
if B!=6{goto d
}
g= *_i32(a,uint32(b)+8)
D=int32(*_u8(a,uint32(g)+8))
if D!=6{goto e
}
h= *_i32(a,uint32(f))
i= *_i32(a,uint32(g))
d=0
c= *_i32(a,uint32(h)+16)
F= *_i32(a,uint32(i)+16)
if c!=F{goto f
}
if c==0{goto g
}
if c!=1{goto h
}
l=d
t=d
i:u=20
K=int32(*_u8(a,uint32(h+u+l)))
L=int32(*_u8(a,uint32(i+u+l)))
v=t|(K^L)
j:n=v
c:if n!=0{goto k
}
w=3
l: *_i32(a,uint32(l1)+8)=w
b:m.G0=b+16
return
a:return
d:Fn11508(m,1,4,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
e:Fn11508(m,2,4,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
f:n= -1
goto c
g:n=0
goto c
h:e=d
o=d
m:p=h+e
q=20
G=int32(*_u8(a,uint32(p+q)))
r=i+e
H=int32(*_u8(a,uint32(r+q)))
s=21
I=int32(*_u8(a,uint32(p+s)))
J=int32(*_u8(a,uint32(r+s)))
j=o|(G^H)|(I^J)
k=e+2
if c&-2!=k{e=k
o=j
goto m
}
if c&1==0{v=j
goto j
}
l=k
t=j
goto i
k:w=2
goto l
}
func Fn3072(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j int32
c=m.G0
b=c+ -64
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+52)=9066992
*_i32(a,uint32(b)+48)=8466143
Fn9007(m,2,c+-16)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+36)=9382473
*_i32(a,uint32(b)+32)=8741025
Fn9007(m,2,c+-32)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+20)=9436744
*_i32(a,uint32(b)+16)=9272443
Fn9007(m,2,c+-48)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+4)=8578816
*_i32(a,uint32(b))=8466542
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
if j==0{m.G0=b- -64
return
}
a:return
}
func Fn3105(m*base.Module,l0 int32){a:=m.M
var d,b,g,h,e,i,c,j,k,f,l int32
if l0==0{goto a
}
d=0
*_i32(a,uint32(l0)+4)=d
b= *_i32(a,uint32(l0))
if b==d{goto a
}
g=int32(*_u8(a,uint32(b)+4))
if g&64!=0{goto b
}
h= *_i32(a,uint32(b))
e=h-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
b: *_i32(a,uint32(l0))=0
a: *(*int32)(unsafe.Add(a,_consts[22]))=0
c= *(*int32)(unsafe.Add(a,_consts[23]))
if c!=0{goto e
}
f:return
c:return
e:j=int32(*_u8(a,uint32(c)+4))
if j&64!=0{goto d
}
k= *_i32(a,uint32(c))
f=k-1
*_i32(a,uint32(c))=f
if f!=0{goto d
}
Fn11415(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
d: *(*int32)(unsafe.Add(a,_consts[23]))=0
goto f
}
func Fn3133(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,b,h,i,j,k,d,l,n,o,p,e,q,r,f int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto b
}
d=0
c:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e=Fn3098(m,p-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1))=e
r= *_i32(a,uint32(e)+4)
if r&64!=0{goto f
}
f=262
g: *_i32(a,uint32(l1)+8)=f
goto e
f:f=6
goto g
}
func Fn3163(m*base.Module,l0 int32){a:=m.M
var f,g,h,i,j,k,l,n,c,d,o,e,b,p,q,r int32
var s,t,u,v,w,x,y int32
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
j=int32(*_u8(a,uint32(l0)+88))
if j!=0{goto d
}
e:c= *_i32(a,uint32(l0)+96)
d=c-16
Fn3096(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e= *_i32(a,uint32(l0)+48)
b=c-12
p= *_i32(a,uint32(e))
q= *_i32(a,uint32(p)+32)
m.T0[q].(func(*base.Module,int32,int32))(m,e,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b))
*(*int32)(unsafe.Add(a,_consts[22]))=s
t= *_i32(a,uint32(b))
if 0<t{goto f
}
v= *_i32(a,uint32(l0)+64)
w= *_i32(a,uint32(v)+16)
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y=m.G0
m.G0=y+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:k= *_i32(a,uint32(l0)+64)
l= *_i32(a,uint32(k)+24)
m.T0[l].(func(*base.Module,int32))(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto e
f:Fn3104(m,d,8730681)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn3169(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,p,b,e,q,f,r,c,s,g,h,t,u,i,j,k int32
var l,v,n,w,o int32
d=0
p=m.G0
b=p-16
m.G0=b
e=1
q= *_i32(a,uint32(l0)+28)
if q!=e{goto c
}
c=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==4{goto d
}
g=1
h=b+8
t=Fn11526(m,c,h,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{n=h
goto b
}
i=c
j=9
k=g
e:l=0
Fn11503(m,j,k,l,l,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f:m.G0=b+16
return
b:w= *_i32(a,uint32(n))
if w<=0{goto g
}
o=3
h: *_i32(a,uint32(l1)+8)=o
goto f
c:f=1
Fn11502(m,f,f)
a=m.M
r=m.ExcPending
if r==0{i=d
j=e
k=d
goto e
}
a:return
d:n=c
goto b
g:o=2
goto h
}
func Fn3208(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,b,h,i,j,k,d,l,n,o,p,e,q,r,f int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto b
}
d=0
c:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e=Fn3098(m,p-32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1))=e
r= *_i32(a,uint32(e)+4)
if r&64!=0{goto f
}
f=262
g: *_i32(a,uint32(l1)+8)=f
goto e
f:f=6
goto g
}
func Fn3285(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,c,h,d,e,i,j,k,l,f,n int32
g=m.G0
b=g-32
m.G0=b
c=Fn12010(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if l1!=0{goto c
}
d=9844351
d: *_i32(a,uint32(b+16))=d
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=c+20
*_i32(a,uint32(b)+8)=d
if l1!=0{goto e
}
e=9844351
f: *_i32(a,uint32(b)+12)=e
i= *(*int32)(unsafe.Add(a,_consts[26]))
Fn13876(m,i,8605780,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=int32(*_u8(a,uint32(c)+4))
if k&64!=0{goto b
}
l= *_i32(a,uint32(c))
f=l-1
*_i32(a,uint32(c))=f
if f!=0{goto b
}
Fn11415(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:m.G0=b+32
return
a:return
c:d=9599225
goto d
e:e=l1
goto f
}
func Fn3314(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,b,h,i,j,k,d,l,n,o,p,e,q,r,f int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto b
}
d=0
c:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e=Fn3098(m,p-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1))=e
r= *_i32(a,uint32(e)+4)
if r&64!=0{goto f
}
f=262
g: *_i32(a,uint32(l1)+8)=f
goto e
f:f=6
goto g
}
func Fn3371(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,b,h,i,j,k,d,l,n,o,p,e,q,r,f int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto b
}
d=0
c:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e=Fn3098(m,p-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1))=e
r= *_i32(a,uint32(e)+4)
if r&64!=0{goto f
}
f=262
g: *_i32(a,uint32(l1)+8)=f
goto e
f:f=6
goto g
}
func Fn3396(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,b,h,i,j,k,d,l,n,o,p,e,q,r,f int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto b
}
d=0
c:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e=Fn3098(m,p-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1))=e
r= *_i32(a,uint32(e)+4)
if r&64!=0{goto f
}
f=262
g: *_i32(a,uint32(l1)+8)=f
goto e
f:f=6
goto g
}
func Fn3432(m*base.Module,l0 int32){a:=m.M
var h,i,j,c,d,k,e,f,l,n,b,o,p,q,r,s int32
var g,t,u int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
c= *_i32(a,uint32(l0)+48)
d=c-40
Fn3105(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=c-32
f= *_i32(a,uint32(e))
if f==0{goto d
}
b=f
e:o= *_i32(a,uint32(l0)+64)
p= *_i32(a,uint32(o)+24)
m.T0[p].(func(*base.Module,int32))(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto b
}
r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r)+52)
g=m.T0[s].(func(*base.Module,int32)int32)(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if g== -1{goto b
}
*_i32(a,uint32(l0)+88)=4
*_i64(a,uint32(l0)+80)=base.I64_extend_i32_s(g)
b:u=m.G0
m.G0=u+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:Fn3102(m,d,27,9036502)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(e))
b=n
goto e
}
func Fn3500(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,b,h,i,j,k,d,l,n,o,p,e,q,r,f int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto b
}
d=0
c:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e=Fn3098(m,p-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1))=e
r= *_i32(a,uint32(e)+4)
if r&64!=0{goto f
}
f=262
g: *_i32(a,uint32(l1)+8)=f
goto e
f:f=6
goto g
}
func Fn3546(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,b,h,i,j,k,d,l,n,o,p,e,q,r,f int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto b
}
d=0
c:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e=Fn3098(m,p-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1))=e
r= *_i32(a,uint32(e)+4)
if r&64!=0{goto f
}
f=262
g: *_i32(a,uint32(l1)+8)=f
goto e
f:f=6
goto g
}
func Fn3772(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,k,l,n,o,p,q,c,r,b,d,s,e,t int32
var u,f,g,v int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l1))
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,l2,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(l0)+12)
q=base.I32_rem_u_s(l,p)
c= *_i32(a,uint32(o+q<<2))
if c!=0{goto e
}
b:g=0
f:v=m.G0
m.G0=v+32
return g
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:r= *_i32(a,uint32(l1)+4)
b=c
g:d= *_i32(a,uint32(b)+20)
if 17<=uint32(d){goto h
}
e=b
i:if l3!=d{goto c
}
t=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,e,l2,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto c
}
g=b
goto f
h:s= *_i32(a,uint32(b))
e=s
goto i
c:f= *_i32(a,uint32(b)+24)
if f!=0{b=f
goto g
}
goto b
goto b
}
func Fn3793(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,l,c,g,d,n,e,o,p,h,i,j,q,k,r,s int32
var f int32
b=0
if l3==b{goto b
}
c= *_i32(a,uint32(l0)+4)
if uint32(-2-l3)<uint32(c){f=b
goto a
}
g=l3+c+1
d= *_i32(a,uint32(l0))
n= *_i32(a,uint32(d-4))
if uint32(n)<uint32(g){goto c
}
h=d
i=c
d:j=i+h
if l3!=0{goto e
}
f:q= *_i32(a,uint32(l0)+4)
k=q+l3
*_i32(a,uint32(l0)+4)=k
r= *_i32(a,uint32(l0))
s=0
*_u8(a,uint32(r+k))=uint8(s)
f=j
a:return f
b:l= *_i32(a,uint32(l0))
return l
c:e=Fn3781(m,l1,d,g)
a=m.M
o=m.ExcPending
if o!=0{goto g
}
if e==0{f=b
goto a
}
*_i32(a,uint32(l0))=e
p= *_i32(a,uint32(l0)+4)
h=e
i=p
goto d
g:return 0
e:base.MemoryCopy(m,j,l2,l3)
goto f
}
func Fn3837(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,h,b,i,j,c,d,e,k,g,l,n int32
f= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(f))
b=Fn3761(m,h)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if b!=0{*_i32(a,uint32(b)+20)=f
}else{}
if b==0{j=0
*_u8(a,uint32(l0)+160)=uint8(j)
*_i32(a,uint32(l0)+164)=2
return 1
}
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(c)+4)
if d!=0{e= *_i32(a,uint32(d)+12)
if e!=0{*_i32(a,uint32(e)+16)=b
}else{}
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(d)+12)=b
k= *_i32(a,uint32(l0)+4)
g=k
}else{*_i32(a,uint32(c))=b
g=c
}
*_i32(a,uint32(c)+4)=b
l= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+8)=l
n= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(n)+4)=2712
return 0
}
func Fn3945(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,h,c,i,b,j,f,g,k,l,n,o,p,q,r,s int32
var t,d int32
var u int64
e=0
h=m.G0
c=h-16
m.G0=c
i= *_i32(a,uint32(l0)+84)
b=Fn3780(m,i,68)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b)+64)=0
*_i32(a,uint32(b)+44)=7
f= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=f
g=60
k= *_i32(a,uint32(f)+88)
l=Fn3795(m,b+g,l1+g,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
o=Fn3924(m,b,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto b
}
d=b
c:m.G0=c+16
return d
a:return 0
d:d=e
goto c
b:u= *_i64(a,uint32(b)+60)
*_i64(a,uint32(c)+8)=u
q= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(q)+88)
Fn3925(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn3790(m,c+8,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=e
goto c
}
func Fn4154(m*base.Module,l0 int32)int32{b:=m.M
var a,d,c,e,k,h,i,j,f,g,l int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+16))
d= *(*int32)(unsafe.Add(b,uint32(l0)+20))
if uint32(d)<=uint32(a){goto b
}
c=a
e=a
c:k=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
h=k-9
if 23<uint32(h){goto d
}
if int32(1)<<(uint(h)%32)&8388627==0{goto e
}
i=1
j=c+i
if j!=d{c=j
e=e+i
goto c
}
f=d
g=d
a: *(*int32)(unsafe.Add(b,uint32(l0)+16))=g
l= *(*int32)(unsafe.Add(b,uint32(l0)))
*(*int32)(unsafe.Add(b,uint32(l0)))=l+(f-a)
return 0
b:f=a
g=a
goto a
d:f=e
g=c
goto a
e:f=e
g=c
goto a
}
func Fn4207(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,f,c,d,g,b,i,e,j int32
h=int32(*_u8(a,uint32(l1)))
if h==45{goto a
}
f= *_i32(a,uint32(l0)+72)
c= *_i32(a,uint32(l0)+68)
if uint32(f)<uint32(c+1){goto b
}
e=c
c:j=33
*_u8(a,uint32(e))=uint8(j)
*_i32(a,uint32(l0))=3130
*_i32(a,uint32(l0)+68)=e+1
return l1
a: *_i32(a,uint32(l0))=3135
return l1+1
d: *_i32(a,uint32(l0)+124)=2
return l2
b:d= *_i32(a,uint32(l0)+64)
g=f-d+4097
b=Fn4328(m,d,g)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
*_i32(a,uint32(l0)+64)=b
if b==0{goto d
}
*_i32(a,uint32(l0)+72)=b+g
e=b+(c-d)
goto c
e:return 0
}
func Fn4257(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,h,i,j,k,l,n,o,p,q,d,e,r,s,c int32
var f int32
if l1!=l2{goto b
}
f=l1
c:return f
b:b=l1
d:g=int32(*_u8(a,uint32(b)))
h=int32(*_u8(a,uint32(g)+uint32(_consts[32])))
if h==255{goto e
}
d= *_i32(a,uint32(l0)+112)
if uint32(d)<=1114111{goto f
}
g:c=b+1
if c!=l2{b=c
goto d
}
f=c
goto c
e:i= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=i
j=int32(*_u8(a,uint32(b)))
if j==59{goto h
}
n= *_i32(a,uint32(l0)+44)
Fn3912(m,n,b,28)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn4259(m,l0,b,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return p
h:k=Fn4259(m,l0,b+1,l2)
a=m.M
l=m.ExcPending
if l==0{return k
}
a:return 0
f:e=d<<4
*_i32(a,uint32(l0)+112)=e
r=int32(*_u8(a,uint32(b)))
s=int32(*_u8(a,uint32(r)+uint32(_consts[32])))
*_i32(a,uint32(l0)+112)=e|s
goto g
}
func Fn4371(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,b,d,e,f,i,j,k,l,n,o,p,q,r,s int32
var t,g,u,v int32
_,_,_=k,l,n
c=0
h=m.G0
b=h-32
m.G0=b
*_u8(a,uint32(b)+11)=uint8(c)
if l1!=0{goto c
}
d=b+11
d:if l1!=0{goto e
}
e=0
f:f=1
i=Fn4355(m,28081424,l0,c,d,e,f,f)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=28081412{goto b
}
k=28081436
l=28081440
n=28081432
o= *(*int32)(unsafe.Add(a,_consts[33]))
p=Fn3784(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[33]))=p
r= *(*int32)(unsafe.Add(a,_consts[34]))
s=Fn4337(m,r,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[34]))=s
g= *(*int32)(unsafe.Add(a,_consts[35]))
if g==0{goto b
}
u=Fn4330(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[35]))=u
b:m.G0=b+32
return i
c:d=l1
goto d
e:e=l2
goto f
a:return 0
}
func Fn4375(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,j,b,k,g,h,d,l,n,o,p,q,r,s,i int32
var t,u,c int32
e=0
f=28081424
j=m.G0
b=j-32
m.G0=b
*_u8(a,uint32(b)+11)=uint8(e)
k=int32(*_u8(a,uint32(l0)+64))
if k!=0{c=e
goto b
}
*_i64(a,uint32(l0)+56)=0
if l1!=0{goto c
}
g=b+11
d:if l1!=0{goto e
}
h=0
f:d=Fn4355(m,f,l0,0,g,h,17,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f!=b+12{c=d
goto b
}
n= *(*int32)(unsafe.Add(a,_consts[33]))
o=Fn3784(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[33]))=o
q= *(*int32)(unsafe.Add(a,_consts[34]))
r=Fn4337(m,q,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[34]))=r
i= *(*int32)(unsafe.Add(a,_consts[35]))
if i==0{c=d
goto b
}
t=Fn4330(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[35]))=t
c=d
b:m.G0=b+32
return c
c:g=l1
goto d
e:h=l2
goto f
a:return 0
}
func Fn4420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int32{a:=m.M
var g,b,h,i,c,j,d,k,e,l,f,n int32
g= *_i32(a,uint32(l1)+16)
b=Fn4490(m,7,l1+20,g,l4,23248256,4,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l2)+16)
c=Fn4490(m,7,l2+20,i,l4,23248256,4,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=Fn4417(m,b,c,23248256,l3,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e= *_i32(a,uint32(b)+4)
if e&64!=0{goto b
}
if e&128!=0{goto c
}
Fn11415(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:f= *_i32(a,uint32(c)+4)
if f&64==0{goto d
}
e:return d
a:return 0
c:Fn38023(m,b)
a=m.M
goto b
d:if f&128!=0{goto f
}
Fn11415(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto e
f:Fn38023(m,c)
a=m.M
return d
}
func Fn4497(m*base.Module,l0 int32){a:=m.M
var v,h,e,w,b,i,l,j,c,d,k,x,y,n,o,p int32
var f,g,z,A,B,C,q,D,r,s,E,t,u int32
if l0==0{goto a
}
v=int32(*_u8(a,uint32(l0)))
if v==0{goto a
}
h=22570104
e=22569872
e:w=int32(*_u8(a,uint32(h)))
if w!=0{goto f
}
g:r= *_i32(a,uint32(e)+8)
if r!=0{h=r
e=e+8
goto e
}
a:return
h:s= *_i32(a,uint32(e)+4)
if s==0{goto a
}
E=Fn37997(m,l0)
a=m.M
t=Fn4760(m,l0,E)
a=m.M
if t==0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(u)+8)=t
*_i32(a,uint32(u)+4)=s
goto a
f:b=h
i:i=0
l=int32(*_u8(a,uint32(b)))
if l==i{f=l0
g=i
goto b
}
j=b+1
c=l0
d=l
j:k=int32(*_u8(a,uint32(c)))
if k==0{goto k
}
if d==k{goto c
}
x=Fn37838(m,d)
a=m.M
y=Fn37838(m,k)
a=m.M
if x==y{goto c
}
f=c
g=d
b:z=Fn37838(m,g)
a=m.M
A=int32(*_u8(a,uint32(f)))
B=Fn37838(m,A)
a=m.M
if z-B==0{goto h
}
C=Fn37997(m,b)
a=m.M
q=C+b+1
D=int32(*_u8(a,uint32(q)))
if D!=0{b=q
goto i
}
goto g
d:f=o
g=i
goto b
k:f=c
g=d
goto b
c:n=1
o=c+n
p=int32(*_u8(a,uint32(j)))
if p!=0{j=j+n
c=o
d=p
goto j
}
goto d
goto d
}
func Fn4602(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,c,j,k,l,n,o,p,q,r,s,t,u int32
var v,d,e,w,x,y,b,z int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i=int32(*_u8(a,uint32(l0)+29))
if i!=0{goto d
}
e:d=0
*_i32(a,uint32(l0)+28)=d
e= *_i32(a,uint32(l0)+20)
if e==d{b=d
goto a
}
w= *_i32(a,uint32(l0)+24)
x=m.T0[e].(func(*base.Module,int32)int32)(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
b=x
a:z=m.G0
m.G0=z+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:c= -1
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+16)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,27,j)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l<0{b=c
goto a
}
o= *_i32(a,uint32(l0)+24)
p= *_i32(a,uint32(l0)+16)
q=m.T0[p].(func(*base.Module,int32,int32)int32)(m,40,o)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q<0{b=c
goto a
}
s= *_i32(a,uint32(l0)+24)
t= *_i32(a,uint32(l0)+16)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,66,s)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u<0{b=c
goto a
}
goto e
b:return 0
}
func Fn4620(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,d,j,k,l,n,o,p,q,r,s,t,u int32
var v,c,e,w,x,y,b,z int32
_=x
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i=int32(*_u8(a,uint32(l0)+29))
if i!=0{goto d
}
e:c=0
*_i32(a,uint32(l0)+28)=c
e= *_i32(a,uint32(l0)+20)
if e==c{b=c
goto a
}
w= *_i32(a,uint32(l0)+24)
x=m.T0[e].(func(*base.Module,int32)int32)(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
b=c
a:z=m.G0
m.G0=z+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:d= -1
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+16)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,27,j)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l<0{b=d
goto a
}
o= *_i32(a,uint32(l0)+24)
p= *_i32(a,uint32(l0)+16)
q=m.T0[p].(func(*base.Module,int32,int32)int32)(m,40,o)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q<0{b=d
goto a
}
s= *_i32(a,uint32(l0)+24)
t= *_i32(a,uint32(l0)+16)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,66,s)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u<0{b=d
goto a
}
goto e
b:return 0
}
func Fn4823(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,h,i,d,j,k,e,l,f,n,c,o,p,q,r int32
_=q
g=m.G0
b=g-16
m.G0=b
h=Fn13254(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=h
if l1!=0{goto c
}
d=0
d:Fn11555(m,b,8455570,4,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if l1!=0{goto e
}
e=0
f:Fn11550(m,b,8468567,4,base.I64_extend_i32_u(e&65535))
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if l1==0{c=9242865
goto b
}
f= *_i32(a,uint32(l1)+96)
if 2<uint32(f){c=9242865
goto b
}
n= *_i32(a,uint32(f<<2)+uint32(_consts[37]))
c=n
b:Fn11555(m,b,8922776,4,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l2))
q=Fn13301(m,p,b)
a=m.M
r=m.ExcPending
if r==0{m.G0=b+16
return 0
}
a:return 0
c:d=l1+16540
goto d
e:k=int32(*_u16(a,uint32(l1)+16))
e=k
goto f
}
func Fn5116(m*base.Module,l0 int32){a:=m.M
var e,c,b,j,k,l,d,n,o,f,p,q,g,h,i,r int32
var s int32
e=l0-8
c= *_i32(a,uint32(e))
if c==0{goto b
}
b= *_i32(a,uint32(c))
if b!=0{goto d
}
i=c
e:Fn11415(m,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
d:j= *_i32(a,uint32(b))
if j!=0{goto f
}
g:d= *_i32(a,uint32(b)+4)
if d!=0{goto h
}
i:Fn11415(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=0
*_i32(a,uint32(c)+8)=g
h= *_i32(a,uint32(e))
if h==g{goto b
}
i=h
goto e
f:k= *_i32(a,uint32(c)+8)
Fn4943(m,b,0,k)
a=m.M
l=m.ExcPending
if l==0{goto g
}
a:return
h:n=int32(*_u8(a,uint32(d)+4))
if n&64!=0{goto c
}
o= *_i32(a,uint32(d))
f=o-1
*_i32(a,uint32(d))=f
if f!=0{goto c
}
Fn11415(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c: *_i32(a,uint32(b)+4)=0
goto i
}
func Fn5224(m*base.Module){a:=m.M
var c,b,i,j,k,d,e,f,g,h,l,n,o,p,q,r int32
c=m.G0
b=c+ -64
m.G0=b
*_i64(a,uint32(b)+48)=1
*_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=1
b: *_i32(a,uint32(b)+16)=c+ -32
i= *(*int32)(unsafe.Add(a,_consts[38]))
j=Fn14043(m,i,9,c+-48)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto c
}
d= *(*int32)(unsafe.Add(a,_consts[39]))
if d==27{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[40]))
if e==0{goto d
}
g=e
e:if uint32(d)<=76{goto f
}
h=0
g:l=int32(*_u16(a,uint32(h<<1)+uint32(_consts[41])))
n= *_i32(a,uint32(g)+20)
o=Fn37851(m,l+26781896,n)
a=m.M
*_i32(a,uint32(b))=o
p= *(*int32)(unsafe.Add(a,_consts[39]))
*_i32(a,uint32(b)+4)=p
Fn5136(m,1,9536865,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:r=1
*(*uint8)(unsafe.Add(a,_consts[42]))=uint8(r)
m.G0=b- -64
return
a:return
d:f=28255024
*(*int32)(unsafe.Add(a,_consts[40]))=f
g=f
goto e
f:h=d
goto g
}
func Fn5299(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,o,b,e,p,f,q,c,r,g,h,s,t,i,j,k int32
var l,u,n int32
var v int64
d=0
o=m.G0
b=o-16
m.G0=b
e=1
p= *_i32(a,uint32(l0)+28)
if p!=e{goto c
}
c=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==4{goto d
}
g=1
h=b+8
s=Fn11526(m,c,h,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{n=h
goto b
}
i=c
j=9
k=g
e:l=0
Fn11503(m,j,k,l,l,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f:m.G0=b+16
return
b:v=int64(*_u8(a,uint32(n)+1))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=v
goto f
c:f=1
Fn11502(m,f,f)
a=m.M
q=m.ExcPending
if q==0{i=d
j=e
k=d
goto e
}
a:return
d:n=c
goto b
}
func Fn5353(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,l,d,c,n,o,p,q,r,e,s,t int32
var u,f,g int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
if k!=0{goto d
}
d= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(d-8))
n= *_i32(a,uint32(c)+60)
if n==0{goto e
}
r= *_i32(a,uint32(c))
e= *_i32(a,uint32(r)+56)
if e!=0{goto f
}
u=int32(*_u8(a,uint32(c)+16))
f=int32(uint32(u&16)>>4)
g:if f!=0{goto h
}
g=2
i: *_i32(a,uint32(l1)+8)=g
a:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto a
}
b:return
e:o= *_i32(a,uint32(d)+16)
p= *_i32(a,uint32(o)+4)
*_i32(a,uint32(b))=p+20
Fn13876(m,0,9022203,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
f:s=m.T0[e].(func(*base.Module,int32)int32)(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
f=s
goto g
h:g=3
goto i
}
func Fn5374(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,d,h,b,l,n,i,o,p,c,j,q,k,r int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto c
}
d: *_i32(a,uint32(l0)+32)=l1
e:return
c:f= *_i32(a,uint32(l0)+32)
if l1==f{goto e
}
if 0<f{goto f
}
k=e
g:Fn11415(m,k)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(l0)+28)=0
goto d
f:g=e
d=f
h=0
h:b= *_i32(a,uint32(g))
if b==0{c=d
goto a
}
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{c=d
goto a
}
n= *_i32(a,uint32(b))
i=n-1
*_i32(a,uint32(b))=i
if i!=0{c=d
goto a
}
Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l0)+32)
c=p
a:j=h+1
if j<c{g=g+24
d=c
h=j
goto h
}
q= *_i32(a,uint32(l0)+28)
k=q
goto g
b:return
}
func Fn5434(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,j,c,d,k,l,n,o,p,q,e,r int32
var s,t,u int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c-8))
k= *_i32(a,uint32(d)+60)
if k==0{goto e
}
p= *_i32(a,uint32(d)+4)
q= *_i32(a,uint32(p))
e= *_i32(a,uint32(q))
r= *_i32(a,uint32(e)+864)
s= *_i32(a,uint32(r)+128)
t=m.T0[s].(func(*base.Module,int32)int32)(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(t)
a:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto a
}
b:return
e:l= *_i32(a,uint32(c)+16)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=n+20
Fn13876(m,0,9022203,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto a
goto a
}
func Fn5470(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,i,j,k,d,c,l,n,e,o,p int32
_=l
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
b=h-48
m.G0=b
Fn9005(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+20)=9066992
*_i32(a,uint32(b)+16)=9257310
Fn9007(m,2,b+16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=m.G0
d=32
c=k-d
m.G0=c
*_i32(a,uint32(c))=18
*_i32(a,uint32(c)+4)=6
l=Fn11088(m,b+d,16,9095303,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=32
m.G0=c+e
*_i32(a,uint32(b))=8743765
*_i32(a,uint32(b)+4)=b+e
Fn9007(m,2,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn9008(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
m.G0=b+48
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn5499(m*base.Module,l0 int32)int32{a:=m.M
var f,k,l,b,d,n,e,o,g,c,h,p,i,q,r,j int32
f=Fn5497(m,9269103,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if f==0{goto a
}
l= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l)+36)
if b==0{goto a
}
d= *_i32(a,uint32(b)+20)
if d==0{goto a
}
n= *_i32(a,uint32(b)+8)
e=n<<2&16
o= *_i32(a,uint32(b)+16)
g=32
c=o+((g-e)*d+e)-g
h=d
d:p=int32(*_u8(a,uint32(c+8)))
if p==0{goto c
}
i= *_i32(a,uint32(c))
q= *_i32(a,uint32(i)+16)
if q<0{goto c
}
Fn13501(m,i)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
c:j=h-1
if j!=0{c=c+(e| -32)
h=j
goto d
}
a:return f
b:return 0
}
func Fn5527(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,c,j,k,d,e,l,n,o,p,q,f,r,s,t int32
var u,g,h int32
b= *_i32(a,uint32(l0)+4)
i=int32(*_u8(a,uint32(b)+12))
if i&1!=0{goto b
}
k= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(b)+4)
if uint32(k)<uint32(d+l2){goto c
}
n= *_i32(a,uint32(b))
o=Fn23066(m,n,l1,l2,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto d
}
q= *_i32(a,uint32(b)+4)
f=q+l2
r= *_i32(a,uint32(b)+8)
if uint32(r)<=uint32(f){goto e
}
g=f
f: *_i32(a,uint32(b)+4)=g
h=l2
g:return h
b:c=0
Fn10898(m,c,2,8408594,c)
a=m.M
j=m.ExcPending
if j==0{return-1
}
a:return 0
c:e=0
Fn10898(m,e,2,9325654,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return-1
d:h= -1
goto g
e:s=int32(*_u16(a,uint32(l0)+80))
t=s|8
*_u16(a,uint32(l0)+80)=uint16(t)
u= *_i32(a,uint32(b)+8)
g=u
goto f
}
func Fn5550(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var g,b,c,h,d,i,e,f int32
var j int64
if 2<=uint64(l1-4){goto a
}
b=Fn37997(m,24559936)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d=c+20
if b!=0{goto c
}
d: *_i32(a,uint32(l2))=c
i=0
*_u8(a,uint32(b+d))=uint8(i)
e=262
e: *_i32(a,uint32(l2)+8)=e
f=1
f:return f
a:if l1!=1005{f=0
goto f
}
g= *_i32(a,uint32(l0)+4)
j=int64(*_u32(a,uint32(g)+48))
*_i64(a,uint32(l2))=j
e=4
goto e
b:return 0
c:base.MemoryCopy(m,d,int32(24559936),b)
goto d
}
func Fn5562(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var d,c,e,l,f,g,n,h,i,o,j,b int32
var k int64
d=0
k=l1-1001
if 3<uint64(k){b=d
goto a
}
c= *_i32(a,uint32(l0)+4)
switch base.I32_wrap_i64(k)-1{case 0:b=d
goto a
case 1:goto b
case 2:goto c
default:}
*_i32(a,uint32(l2)+8)=2
e= *_i32(a,uint32(c)+4)
if e==0{goto d
}
l=int32(*_u16(a,uint32(e)+152))
f=int32(uint32(l)>>6)&1
e:if f==0{b=1
goto a
}
*_i32(a,uint32(l2)+8)=3
return 1
a:return b
c:i= *_i32(a,uint32(c)+4)
if i==0{goto f
}
o=int32(*_u16(a,uint32(i)+152))
j=int32(uint32(o)>>2)&3
g: *_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=base.I64_extend_i32_s(j)
b=1
goto a
b: *_i32(a,uint32(l2)+8)=2
g= *_i32(a,uint32(c)+4)
if g==0{goto h
}
n=int32(*_u8(a,uint32(g)+151))
h=base.B2i32(n==2)
i:if h==0{b=1
goto a
}
*_i32(a,uint32(l2)+8)=3
return 1
d:f=1
goto e
h:h=0
goto i
f:j=0
goto g
}
func Fn5747(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,l,n,o,c,d int32
var e int64
f=m.G0
b=f-16
m.G0=b
*_i64(a,uint32(b)+8)=0
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
h=Fn11538(m,g,8784403,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!= -1{goto c
}
d:m.G0=b+16
return
a:return
c:Fn5844(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e= *_i64(a,uint32(b)+8)
if e!=8192{goto e
}
l=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
c=l
b:if c&1!=0{goto f
}
d=2
g: *_i32(a,uint32(l1)+8)=d
goto d
h:n=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
o=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
c=n|o
goto b
e:if e!=4096{goto h
}
k=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
c=k
goto b
f:d=3
goto g
}
func Fn5793(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,f,b,g,h,i,d,j,k,e,l,n,o,p,q,r int32
var s int32
_=o
c=0
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
h=Fn11538(m,g,9210910,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
d= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(d)+20)
k= *_i32(a,uint32(j))
e=d-k
l= *_i32(a,uint32(e))
if l==0{goto c
}
q= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(b)+8)
Fn5789(m,e,q,r,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+16
return
a:return
c:n= *(*int32)(unsafe.Add(a,_consts[45]))
o=Fn11991(m,n,0,8520894,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn6040(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,f,u,v,c,d,l,g,w,h,n,i,j,x,o int32
var y,p,b,e,z,A,k,B,C,q,r,D,E,F,G,H int32
_,_,_=v,E,G
s= *_i32(a,uint32(l0)+28)
if s!=0{goto d
}
f=0
u=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if u==f{goto e
}
f:Fn14239(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn14240(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[47]))
r= *(*int32)(unsafe.Add(a,_consts[48]))
if r!=0{goto g
}
h:G=Fn37926(m,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
d:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{return
}
a:return
e:v=Fn14238(m)
a=m.M
c=9253544
d=0
Fn37763(m)
a=m.M
l=Fn37989(m,c,61)
a=m.M
if c==l{goto i
}
g=l-c
w=int32(*_u8(a,uint32(g)+uint32(_consts[49])))
if w!=0{b=d
goto b
}
h= *(*int32)(unsafe.Add(a,_consts[50]))
if h==0{b=d
goto b
}
n= *_i32(a,uint32(h))
if n==0{b=d
goto b
}
i=n
j=h+4
j:x=Fn38000(m,c,i,g)
a=m.M
if x==0{goto k
}
l:p= *_i32(a,uint32(j))
if p!=0{i=p
j=j+4
goto j
}
b=d
b:e=b
m:if e==0{k=f
goto c
}
z=int32(*_u8(a,uint32(e)))
if z==0{k=f
goto c
}
A=Fn37990(m,e,9138310)
a=m.M
k=base.B2i32(A!=0)
c: *(*uint8)(unsafe.Add(a,_consts[51]))=uint8(k)
goto f
i:e=0
goto m
n:b=o+1
goto b
k:o=i+g
y=int32(*_u8(a,uint32(o)))
if y==61{goto n
}
goto l
g:D= *(*int32)(unsafe.Add(a,_consts[52]))
E=Fn37951(m,D,1,r,q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[48]))=0
goto h
}
func Fn6544(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,b,c,g,h,i,j,d,k,l,n,o,p,q,r,e int32
var s int64
_=o
f=m.G0
b=f-32
m.G0=b
if l4==0{goto c
}
q=Fn6497(m,b,l1,l2,l3,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=q
b:m.G0=b+32
return e
c:c=Fn6501(m,l2,b+28)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c==0{goto d
}
h= *_i32(a,uint32(b)+28)
Fn6502(m,l2,c,h,b+8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn11415(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
e:k=int32(*_u16(a,uint32(l2)+148))
if k==0{goto f
}
n= *_i32(a,uint32(l3))
o=Fn13302(m,n,b+8)
a=m.M
p=m.ExcPending
if p==0{e=d
goto b
}
a:return 0
d: *_i32(a,uint32(b)+16)=2
d= -1
goto e
f:l= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=l
s= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=s
e=d
goto b
}
func Fn6588(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,k,l,n,o,d,f,p,g,b,h,q,r,c,i,s int32
var t,u,j int32
e=0
if l0==e{goto a
}
k=int32(*_u8(a,uint32(l1)+8))
if k!=7{goto a
}
l= *_i32(a,uint32(l0)+4)
if l==0{goto c
}
d:d= *_i32(a,uint32(l1))
f= *_i32(a,uint32(d)+20)
if f!=0{goto e
}
a:return
c:n=Fn11243(m)
a=m.M
o=m.ExcPending
if o==0{*_i32(a,uint32(l0)+4)=n
goto d
}
f:return
e:p= *_i32(a,uint32(d)+16)
g=f
b=p
h=e
g:q=int32(*_u8(a,uint32(d)+8))
if q&4!=0{goto h
}
r= *_i32(a,uint32(b)+24)
c=r
i=b+32
i:s=int32(*_u8(a,uint32(b)+8))
if s==0{goto b
}
if c==0{goto b
}
t= *_i32(a,uint32(l0)+4)
Fn11245(m,t,8785150,c+20,b)
a=m.M
u=m.ExcPending
if u!=0{goto f
}
b:j=g-1
if j!=0{g=j
b=i
h=c
goto g
}
goto a
h:c=h
i=b+16
goto i
}
func Fn6995(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
var l int64
if l3==0{goto c
}
Fn6976(m,l2,l1,l2,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
c:b= *_i32(a,uint32(l2)+uint32(_consts[53]))
if b!=43{goto b
}
l= *_i64(a,uint32(l2)+uint32(_consts[54]))
if l!=2{goto b
}
c=int32(*_u8(a,uint32(l2)+uint32(_consts[55])))
if c!=79{goto b
}
d=int32(*_u8(a,uint32(l2)+uint32(_consts[56])))
if d==75{goto d
}
b:e= *_i32(a,uint32(l2))
f=int32(*_u16(a,uint32(e)+148))
if f!=1{goto e
}
Fn11567(m,l2+81960,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
d:h= *_i32(a,uint32(l2))
i=int32(*_u16(a,uint32(h)+148))
if i!=1{goto f
}
Fn11567(m,l2+81960,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
e: *_i32(a,uint32(l1)+8)=2
return
a:return
f: *_i32(a,uint32(l1)+8)=3
return
}
func Fn7068(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,d,i,j,e,k,l,b,n,o int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-16))
if c==0{goto b
}
l=int32(*_u8(a,uint32(c)))
if l==2{goto c
}
*_i32(a,uint32(l1)+8)=2
d:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
b:d= *(*int32)(unsafe.Add(a,_consts[21]))
if d!=0{goto f
}
g:e=0
Fn13876(m,e,8521472,e)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
return
f:i= *_i32(a,uint32(d)+16)
j= *(*int32)(unsafe.Add(a,_consts[57]))
if i==j{goto d
}
goto g
c:b= *_i32(a,uint32(c)+104)
*_i32(a,uint32(l1))=b
n=int32(*_u8(a,uint32(b)+4))
if n&64==0{o= *_i32(a,uint32(b))
*_i32(a,uint32(b))=o+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn7072(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,i,b,d,j,k,e,l,f,n,g,o,p,q,h,r int32
c=0
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==c{goto b
}
f= *_i32(a,uint32(b)+12)
if f!=0{goto c
}
d:g=2
e:o= *_i32(a,uint32(b)+32)
p=int32(*_u8(a,uint32(b)))
if p==2{goto f
}
h=c
g:Fn7073(m,l0,l1,o,0,f,g,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h:return
b:d= *(*int32)(unsafe.Add(a,_consts[21]))
if d!=0{goto i
}
j:e=0
Fn13876(m,e,8521472,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
i:j= *_i32(a,uint32(d)+16)
k= *(*int32)(unsafe.Add(a,_consts[57]))
if j==k{goto h
}
goto j
a:return
c:n= *_i32(a,uint32(b)+4)
if n&12582912!=4194304{g=4
goto e
}
goto d
f:q= *_i32(a,uint32(b)+104)
h=q
goto g
}
func Fn7094(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,d,i,j,e,k,l,b,n,o int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-16))
if c==0{goto b
}
l= *_i32(a,uint32(c)+8)
b= *_i32(a,uint32(l)+16)
if b!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
d:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
b:d= *(*int32)(unsafe.Add(a,_consts[21]))
if d!=0{goto f
}
g:e=0
Fn13876(m,e,8521472,e)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
return
f:i= *_i32(a,uint32(d)+16)
j= *(*int32)(unsafe.Add(a,_consts[57]))
if i==j{goto d
}
goto g
c: *_i32(a,uint32(l1))=b
n=int32(*_u8(a,uint32(b)+4))
if n&64==0{o= *_i32(a,uint32(b))
*_i32(a,uint32(b))=o+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn7100(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,c,d,k,l,e,n,f,o,p int32
var q int64
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto c
}
j= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(j-16))
if c==0{goto d
}
f= *_i32(a,uint32(c)+8)
o= *_i32(a,uint32(f)+8)
if o&33554431==0{goto e
}
q= *_i64(a,uint32(f)+4)
*_i64(a,uint32(b)+8)=q
Fn7101(m,b+8,l1,1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
a:m.G0=b+16
return
c:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto a
}
b:return
d:d= *(*int32)(unsafe.Add(a,_consts[21]))
if d!=0{goto f
}
g:e=0
Fn13876(m,e,8521472,e)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
f:k= *_i32(a,uint32(d)+16)
l= *(*int32)(unsafe.Add(a,_consts[57]))
if k==l{goto a
}
goto g
e: *_i32(a,uint32(l1)+8)=1
goto a
}
func Fn7119(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,e,l,n,f,o,c,g,p,h,d int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
k= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(k-16))
if b==0{goto c
}
c= *_i32(a,uint32(b)+4)
if c&2097152!=0{goto d
}
g=2
if c&31457279==0{d=g
goto a
}
p= *_i32(a,uint32(b))
if p!=0{d=g
goto a
}
if c&32768!=0{goto e
}
h=3
f:d=h
a: *_i32(a,uint32(l1)+8)=d
g:return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
h:return
c:e= *(*int32)(unsafe.Add(a,_consts[21]))
if e!=0{goto i
}
j:f=0
Fn13876(m,f,8521472,f)
a=m.M
o=m.ExcPending
if o!=0{goto h
}
return
i:l= *_i32(a,uint32(e)+16)
n= *(*int32)(unsafe.Add(a,_consts[57]))
if l==n{goto g
}
goto j
d: *_i32(a,uint32(l1)+8)=3
return
e:h=2
goto f
}
func Fn7181(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,d,i,j,e,k,l,b,n,o int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-16))
if c==0{goto b
}
l=int32(*_u8(a,uint32(c)))
if l==2{goto c
}
*_i32(a,uint32(l1)+8)=2
d:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
b:d= *(*int32)(unsafe.Add(a,_consts[21]))
if d!=0{goto f
}
g:e=0
Fn13876(m,e,8521472,e)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
return
f:i= *_i32(a,uint32(d)+16)
j= *(*int32)(unsafe.Add(a,_consts[57]))
if i==j{goto d
}
goto g
c:b= *_i32(a,uint32(c)+360)
*_i32(a,uint32(l1))=b
n=int32(*_u8(a,uint32(b)+4))
if n&64==0{o= *_i32(a,uint32(b))
*_i32(a,uint32(b))=o+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn7263(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,i,e,f,j,k,g,l,b,n,c,o,p,h,q int32
d=0
i= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(i-16))
if e==d{goto b
}
b= *_i32(a,uint32(e))
if b==0{goto c
}
n= *_i32(a,uint32(b)+16)
c= *_i32(a,uint32(b)+20)
o=int32(*_u8(a,uint32(c)))
if o==2{goto d
}
h=d
e:Fn7073(m,l0,l1,n,0,c,8,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f:return
b:f= *(*int32)(unsafe.Add(a,_consts[21]))
if f!=0{goto g
}
h:g=0
Fn13876(m,g,8521472,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
g:j= *_i32(a,uint32(f)+16)
k= *(*int32)(unsafe.Add(a,_consts[57]))
if j==k{goto f
}
goto h
a:return
c: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
return
d:p= *_i32(a,uint32(c)+360)
h=p
goto e
}
func Fn7367(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e,f,g,h,i int32
d=m.G0
b=d-48
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[58]))
if c!=0{goto c
}
g=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if g==1{goto d
}
*_i32(a,uint32(b)+16)=l1
Fn10898(m,0,l0,8635152,b+16)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:m.G0=b+48
return
c: *_i32(a,uint32(b)+32)=l1
*_i32(a,uint32(b)+36)=c
e= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(b)+40)=e
Fn10898(m,0,l0,9514925,b+32)
a=m.M
f=m.ExcPending
if f==0{goto a
}
b:return
d: *_i32(a,uint32(b))=l1
Fn10898(m,0,l0,9512087,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
goto a
goto a
}
func Fn7421(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,d,l,n,o,p,q,e,f,r,s,c,g,t,u,h int32
var i,v,w,b,j,x int32
if l5!=16{goto c
}
k=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if k&1==0{goto c
}
d=0
Fn13876(m,d,8767830,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
return-1
c:n= *(*int32)(unsafe.Add(a,_consts[61]))
if n==2{goto g
}
if l5==8{goto d
}
p=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if p&1==0{goto d
}
Fn7365(m,8485191)
a=m.M
q=m.ExcPending
if q==0{return-1
}
b:return 0
g:Fn7367(m,2,8875545)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
return-1
d:if l1==0{goto h
}
e= *_i32(a,uint32(l1)+16)
if e==4{goto i
}
c=e
j:if c==3{goto k
}
h=c
l:if h!=2{goto e
}
i=2
v=Fn13678(m,l1+20,i,8746113,i)
a=m.M
if v!=0{goto e
}
b=1
a: *_u8(a,uint32(l2+l3))=uint8(b)
j=0
if b==j{goto m
}
f:return j
h:b=0
goto a
i:f=4
r=Fn13678(m,l1+20,f,8879606,f)
a=m.M
if r!=0{s= *_i32(a,uint32(l1)+16)
c=s
goto j
}
b=1
goto a
e:w=Fn37968(m,l1+20)
a=m.M
b=base.B2i32(w!=0)
goto a
k:g=3
t=Fn13678(m,l1+20,g,8578816,g)
a=m.M
if t!=0{u= *_i32(a,uint32(l1)+16)
h=u
goto l
}
b=1
goto a
m:Fn10898(m,8729643,8192,9043343,0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto f
goto f
}
func Fn7423(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var j,d,k,l,n,o,p,e,f,q,r,c,g,s,t,h int32
var i,u,v,b,w int32
if l5!=16{goto c
}
j=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if j&1==0{goto c
}
d=0
Fn13876(m,d,8767830,d)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
return-1
c:l= *(*int32)(unsafe.Add(a,_consts[61]))
if l==2{goto g
}
if l5==8{goto d
}
o=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if o&1==0{goto d
}
Fn7365(m,8485191)
a=m.M
p=m.ExcPending
if p==0{return-1
}
b:return 0
g:Fn7367(m,2,8875545)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
return-1
d:if l1==0{goto h
}
e= *_i32(a,uint32(l1)+16)
if e==4{goto i
}
c=e
j:if c==3{goto k
}
h=c
l:if h!=2{goto e
}
i=2
u=Fn13678(m,l1+20,i,8746113,i)
a=m.M
if u!=0{goto e
}
b=1
a: *_u8(a,uint32(l2+l3))=uint8(b)
if b!=0{goto m
}
f:return 0
h:b=0
goto a
i:f=4
q=Fn13678(m,l1+20,f,8879606,f)
a=m.M
if q!=0{r= *_i32(a,uint32(l1)+16)
c=r
goto j
}
b=1
goto a
e:v=Fn37968(m,l1+20)
a=m.M
b=base.B2i32(v!=0)
goto a
k:g=3
s=Fn13678(m,l1+20,g,8578816,g)
a=m.M
if s!=0{t= *_i32(a,uint32(l1)+16)
h=t
goto l
}
b=1
goto a
m:Fn10898(m,8729643,8192,9043767,0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto f
goto f
}
func Fn7483(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,e,f,o,g,p,c,h,i,j,q,d,k,r,b int32
var s int32
var t int64
l= *_i32(a,uint32(l0)+28)
if l!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
f=e-32
o=int32(*_u8(a,uint32(f)))
if o==0{goto c
}
c=e-40
h= *_i32(a,uint32(f))
if h&65280==0{b=c
goto a
}
if h&255==10{goto d
}
d=c
e:k= *_i32(a,uint32(d))
r= *_i32(a,uint32(k))
*_i32(a,uint32(k))=r+1
b=d
a:t= *_i64(a,uint32(b))
s= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=s
*_i64(a,uint32(l1))=t
return
b:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{return
}
f:return
c:g=0
Fn13876(m,g,9057008,g)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
return
d:i= *_i32(a,uint32(c))
j=i+8
q=int32(*_u8(a,uint32(i)+17))
if q==0{b=j
goto a
}
d=j
goto e
}
func Fn7682(m*base.Module,l0 int32)int32{a:=m.M
var h,b,d,i,j,k,l,n,c,o,p,f,q,r,s,t int32
var g,e,u int32
_,_=j,l
if l0==0{goto d
}
if l0==0{goto b
}
h= *_i32(a,uint32(l0)+32)
if h!=0{goto e
}
b=0
*_i32(a,uint32(l0)+288)=b
*_i32(a,uint32(l0)+360)=8915200
*_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+268)=b
*_i32(a,uint32(l0)+104)=b
*_i32(a,uint32(l0)+276)=b
*_i32(a,uint32(l0)+364)=1
*_i32(a,uint32(l0)+208)=b
b:d= *_i32(a,uint32(l0))
*_i64(a,uint32(d)+84)=0
*_i32(a,uint32(d)+80)=5803
*_i32(a,uint32(d)+72)=5804
i=1
j=27964176
k=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
*(*uint8)(unsafe.Add(a,_consts[64]))=uint8(i)
l=Fn15249(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*uint8)(unsafe.Add(a,_consts[64]))=uint8(k)
c= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+12)
if o!=0{goto f
}
Fn15366(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
*_i32(a,uint32(l0)+8)=g
e=g
c:Fn15304(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return e
d:return 0
e:Fn15648(m,l0,8915200)
a=m.M
goto b
a:return 0
f:p= *_i32(a,uint32(c)+72)
if p!=0{e=c
goto c
}
f= *_i32(a,uint32(l0)+180)
if f==0{e=c
goto c
}
q=Fn15579(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c)+72)=q
Fn15304(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return c
}
func Fn7987(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,u,v,w,x,y,z,A,c,B,g,j,C,k int32
var l,d,D,h,e,n,i,o,p,f,E,q,r,F,G,H int32
var I int64
_=G
s=m.G0
b=s-32
m.G0=b
t= *_i32(a,uint32(l0)+28)
u= *(*int32)(unsafe.Add(a,_consts[65]))
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+20
v=Fn11538(m,t,8603560,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto c
}
z= *_i32(a,uint32(b)+28)
A= *_i32(a,uint32(z))
c=A-256
B= *_i32(a,uint32(b)+24)
I=int64(*_u32(a,uint32(b)+20))
g=base.I32_wrap_i64(I)
j=c+228
C=int32(*_u8(a,uint32(j)))
if C!=0{goto d
}
l=0
e:if g!=0{goto f
}
g:if l==0{goto b
}
F= *(*int32)(unsafe.Add(a,_consts[66]))
G=Fn11970(m,F,8647430,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+32
return
a:return
c:x= *(*int32)(unsafe.Add(a,_consts[21]))
Fn7880(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
d:Fn36922(m,c)
a=m.M
k=0
*_i32(a,uint32(c+224))=k
*_u8(a,uint32(j))=uint8(k)
l= -1
goto e
f:d=c+224
D= *_i32(a,uint32(d))
h=D
e=0
h:if h==168{goto i
}
i=h
j:o=168-i
p=g-e
if uint32(o)<uint32(p){goto k
}
f=p
l:Fn36923(m,c,B+e,i,f)
a=m.M
E= *_i32(a,uint32(d))
q=E+f
*_i32(a,uint32(d))=q
r=f+e
if uint32(r)<uint32(g){h=q
e=r
goto h
}
goto g
i:Fn36922(m,c)
a=m.M
n=0
*_i32(a,uint32(d))=n
i=n
goto j
k:f=o
goto l
}
func Fn7991(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,u,v,w,x,y,z,A,c,B,g,j,C,k int32
var l,d,D,h,e,n,i,o,p,f,E,q,r,F,G,H int32
var I int64
_=G
s=m.G0
b=s-32
m.G0=b
t= *_i32(a,uint32(l0)+28)
u= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+20
v=Fn11538(m,t,8603560,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto c
}
z= *_i32(a,uint32(b)+28)
A= *_i32(a,uint32(z))
c=A-256
B= *_i32(a,uint32(b)+24)
I=int64(*_u32(a,uint32(b)+20))
g=base.I32_wrap_i64(I)
j=c+228
C=int32(*_u8(a,uint32(j)))
if C!=0{goto d
}
l=0
e:if g!=0{goto f
}
g:if l==0{goto b
}
F= *(*int32)(unsafe.Add(a,_consts[66]))
G=Fn11970(m,F,8647430,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+32
return
a:return
c:x= *(*int32)(unsafe.Add(a,_consts[21]))
Fn7880(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
d:Fn36922(m,c)
a=m.M
k=0
*_i32(a,uint32(c+224))=k
*_u8(a,uint32(j))=uint8(k)
l= -1
goto e
f:d=c+224
D= *_i32(a,uint32(d))
h=D
e=0
h:if h==136{goto i
}
i=h
j:o=136-i
p=g-e
if uint32(o)<uint32(p){goto k
}
f=p
l:Fn36923(m,c,B+e,i,f)
a=m.M
E= *_i32(a,uint32(d))
q=E+f
*_i32(a,uint32(d))=q
r=f+e
if uint32(r)<uint32(g){h=q
e=r
goto h
}
goto g
i:Fn36922(m,c)
a=m.M
n=0
*_i32(a,uint32(d))=n
i=n
goto j
k:f=o
goto l
}
func Fn8031(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,c,l,d,n,e,f,o,g,h,i,j,p,q,r int32
var s,t int32
k=m.G0
b=k-16
m.G0=b
c=1
l= *_i32(a,uint32(l0)+28)
if l!=c{goto b
}
f=l0+48
o=int32(*_u8(a,uint32(l0)+56))
if o==8{goto c
}
g=18
h=f
i=9
j=1
d:Fn11503(m,i,j,0,g,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e:m.G0=b+16
return
c:q= *_i32(a,uint32(f))
r= *_i32(a,uint32(q)+8)
*_i32(a,uint32(b))=r
s=Fn13852(m,32,9432303,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=s
goto e
b:d=1
Fn11502(m,d,d)
a=m.M
n=m.ExcPending
if n==0{e=0
g=e
h=0
i=c
j=e
goto d
}
a:return
}
func Fn8045(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,c,b,e,f,d,g,h,i,k,l,n,o,p int32
j=m.G0
c=j-16
m.G0=c
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b-32))
if e&33554432!=0{goto b
}
h=b
i=e
c:if i&16777216==0{goto d
}
e:l= *_i32(a,uint32(b)+16)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(c))=n
Fn13876(m,0,9085711,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f:m.G0=c+16
return
b:f=b
g:d= *_i32(a,uint32(f-56))
g= *_i32(a,uint32(d-32))
if g&33554432!=0{f=d
goto g
}
h=d
i=g
goto c
h:Fn8044(m,1,b,0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto f
d:k=int32(*_u8(a,uint32(h-48)))
if k!=8{goto h
}
goto e
a:return
}
func Fn8059(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,c,g,h,i,j,d,k,e,l,n,o,p,q,r int32
var s int32
f=m.G0
b=f-16
m.G0=b
c= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
h=Fn11538(m,g,9332724,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j=int32(*_u8(a,uint32(c-28)))
if j!=0{goto c
}
e=c-56
l=Fn8039(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l))
p=Fn13279(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=p
r= *_i32(a,uint32(b)+12)
Fn8054(m,l0+16,e,r,0,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+16
return
a:return
c:d=0
Fn13876(m,d,9035621,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn8097(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,g,h,i,j,d,k,l,n,o,p,q,c int32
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
if l3!=0{goto d
}
e:i= *_i32(a,uint32(l0-24))
if i!=0{c=0
goto c
}
*_i32(a,uint32(b))=l1
j= *_i32(a,uint32(l1)+4)
if j&64!=0{goto f
}
d=262
g: *_i32(a,uint32(b)+8)=d
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(k)+4)
n=Fn8042(m,l0-56,l,b,l2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
c=n
c:m.G0=b+16
return c
a:p=Fn13568(m,l0,l1,l2,l3)
a=m.M
q=m.ExcPending
if q==0{c=p
goto c
}
b:return 0
d: *_i32(a,uint32(l3)+8)=0
*_i64(a,uint32(l3))=0
goto e
f:d=6
goto g
}
func Fn8119(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,d,j,e,k,f,b,c,l,g,n int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(d-4128))
if j==0{goto c
}
f=d-4100
b=Fn37997(m,f)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if b!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
n=0
*_u8(a,uint32(b+g))=uint8(n)
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
c:e=0
Fn13876(m,e,9022530,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
d:base.MemoryCopy(m,g,f,b)
goto e
}
func Fn8124(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,c,f,g,h,i,b,j,k,l int32
_=h
d= *_i32(a,uint32(l0)+28)
if d!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(c-4148))
switch f{case 0,2:goto a
case 1:goto d
default:}
b: *_i32(a,uint32(l1)+8)=6
l= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l1))=l
return
c:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
e:return
a:b= *_i32(a,uint32(c-4152))
if b==0{goto b
}
*_i32(a,uint32(l1))=b
j=int32(*_u8(a,uint32(b)+4))
if j&64!=0{goto f
}
k= *_i32(a,uint32(b))
*_i32(a,uint32(b))=k+1
*_i32(a,uint32(l1)+8)=262
return
d:g=int32(*_u8(a,uint32(c-4100)))
if g==0{goto b
}
h=Fn8125(m,c-4168)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
goto a
f: *_i32(a,uint32(l1)+8)=6
return
}
func Fn8214(m*base.Module,l0 int32){a:=m.M
var b,d,h,i,c,e,j,f,k,g,l,n,o int32
_=h
b= *_i32(a,uint32(l0)+96)
*_i64(a,uint32(b)+48)=0
d= *_i32(a,uint32(b)+40)
if d!=0{goto d
}
e:c= *_i32(a,uint32(b)+16)
if c!=0{goto f
}
g:g= *_i32(a,uint32(b)+40)
if g!=0{goto h
}
b:o=0
*_u8(a,uint32(b)+68)=uint8(o)
i:return
d:h=Fn11225(m,d,0,0)
a=m.M
i=m.ExcPending
if i==0{goto e
}
c:return
f:e= *_i32(a,uint32(c)+4)
if e&64!=0{goto a
}
j= *_i32(a,uint32(c))
f=j-1
*_i32(a,uint32(c))=f
if f!=0{goto a
}
if e&128!=0{goto j
}
Fn11415(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
a: *_i32(a,uint32(b)+16)=0
goto g
j:Fn38023(m,c)
a=m.M
goto a
h:l=Fn11240(m,g,b+68)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
if l!=0{goto i
}
goto b
goto b
}
func Fn8227(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,d,h,c,i,j,k,l,n,e int32
var o,p,f,q int64
g=m.G0
b=g-16
m.G0=b
d= *_i32(a,uint32(l0-8))
if d!=0{goto b
}
n= *_i32(a,uint32(l0-24))
q=int64(*_i32(a,uint32(n)+8))
*_i64(a,uint32(l1))=q
c:e=0
d:m.G0=b+16
return e
b:h= *_i32(a,uint32(l0)+16)
c=0
Fn12023(m,d,l0,h,b,c,c,c,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=int32(*_u8(a,uint32(b)+8))
switch j{case 0:goto e
default:case 4:goto f
}
p=Fn13641(m,b,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=p
g: *_i64(a,uint32(l1))=f
Fn13803(m,b)
a=m.M
l=m.ExcPending
if l==0{goto c
}
a:return 0
e: *_i64(a,uint32(l1))=0
e= -1
goto d
f:o= *_i64(a,uint32(b))
f=o
goto g
}
func Fn8249(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,d,b,k,e,l,n,o,c,p,q,f,g,r int32
var s,t int32
var u int64
h=28090392
i= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[69]))=i
j= *_i32(a,uint32(l0-24))
d= *_i32(a,uint32(j))
if d!=0{goto a
}
b:g= *(*int32)(unsafe.Add(a,_consts[68]))
*_i32(a,uint32(l1))=g
r= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(l2))=(r-g)>>4
s=Fn13540(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
return s
a:b=d
d:k=int32(*_u8(a,uint32(b)+17))
if k!=0{goto e
}
f:f= *_i32(a,uint32(b)+4)
if f!=0{b=f
goto d
}
goto b
e:e= *(*int32)(unsafe.Add(a,_consts[69]))
l= *(*int32)(unsafe.Add(a,_consts[70]))
if e==l{goto g
}
c=e
h:u= *_i64(a,uint32(b)+8)
p= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+8)=p
*_i64(a,uint32(c))=u
q= *(*int32)(unsafe.Add(a,_consts[69]))
*(*int32)(unsafe.Add(a,_consts[69]))=q+16
goto f
g:Fn13218(m,h)
a=m.M
n=m.ExcPending
if n==0{o= *(*int32)(unsafe.Add(a,_consts[69]))
c=o
goto h
}
c:return 0
}
func Fn8331(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,d,h,c,i,j,k,l,n,e int32
var o,p,f,q int64
g=m.G0
b=g-16
m.G0=b
d= *_i32(a,uint32(l0-4))
if d!=0{goto b
}
n= *_i32(a,uint32(l0-16))
q=int64(*_u32(a,uint32(n)+16))
*_i64(a,uint32(l1))=q
c:e=0
d:m.G0=b+16
return e
b:h= *_i32(a,uint32(l0)+16)
c=0
Fn12023(m,d,l0,h,b,c,c,c,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=int32(*_u8(a,uint32(b)+8))
switch j{case 0:goto e
default:case 4:goto f
}
p=Fn13641(m,b,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=p
g: *_i64(a,uint32(l1))=f
Fn13803(m,b)
a=m.M
l=m.ExcPending
if l==0{goto c
}
a:return 0
e: *_i64(a,uint32(l1))=0
e= -1
goto d
f:o= *_i64(a,uint32(b))
f=o
goto g
}
func Fn8333(m*base.Module,l0 int32){a:=m.M
var g,h,i,j,b,k,d,l,c,n,o,p,q,e,r,s int32
var f,t,u,v,w int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
Fn13600(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b= *_i32(a,uint32(l0-16))
if b!=0{goto c
}
d:w=m.G0
m.G0=w+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c:k= *_i32(a,uint32(b)+20)
d=k|2
*_i32(a,uint32(b)+20)=d
l= *_i32(a,uint32(b)+16)
if l!=0{goto e
}
f=d
f: *_i32(a,uint32(b)+20)=f& -3
t= *_i32(a,uint32(b))
Fn11415(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn11415(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto d
e:c=0
g:n= *_i32(a,uint32(b))
o= *_i32(a,uint32(b)+28)
p= *_i32(a,uint32(b)+8)
m.T0[p].(func(*base.Module,int32))(m,n+o*c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=c+1
r= *_i32(a,uint32(b)+16)
if uint32(e)<uint32(r){c=e
goto g
}
s= *_i32(a,uint32(b)+20)
f=s
goto f
}
func Fn8383(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,l,c,b,n,d,o,e,p,f,q,r,s int32
var g,t,u int32
var v int64
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0)+28)
if k!=0{goto d
}
c=l0+16
b= *_i32(a,uint32(c))
n= *_i32(a,uint32(b-56))
if n== -1{goto e
}
e=b-128
Fn8376(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f= *_i32(a,uint32(b-104))
q= *_i32(a,uint32(f)+64)
r= *_i32(a,uint32(q)+16)
m.T0[r].(func(*base.Module,int32))(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=b+ -64
v= *_i64(a,uint32(g))
*_i64(a,uint32(g))=v+1
Fn8382(m,c,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=m.G0
m.G0=u+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
e:d=0
Fn13876(m,d,9057933,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn8423(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,h,d,i,j,k,l,n,o,p,q int32
var r int64
_=o
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(c-56))
if h== -1{goto d
}
j=int32(*_u8(a,uint32(c-47)))
if j&1==0{goto e
}
q= *_i32(a,uint32(c-16))
r=int64(*_u32(a,uint32(q)+24))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=r
a:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto a
}
b:return
d:d=0
Fn13876(m,d,9057933,d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
e:k= *_i32(a,uint32(c)+16)
l= *_i32(a,uint32(k)+4)
*_i32(a,uint32(b))=l
n= *(*int32)(unsafe.Add(a,_consts[45]))
o=Fn11991(m,n,0,9516328,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
goto a
}
func Fn8475(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,k,d,l,e,f,n,g,h,i,j,o,p,q,b,r int32
var s,t int32
c=1
k= *_i32(a,uint32(l0)+28)
if k!=c{goto b
}
f=l0+48
n=int32(*_u8(a,uint32(l0)+56))
if n==8{goto c
}
g=1
h=9
i=f
j=18
d:Fn11503(m,h,g,0,j,i)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
c:p= *_i32(a,uint32(f))
q=m.G0
b=q-16
m.G0=b
r= *_i32(a,uint32(p)+8)
*_i32(a,uint32(b))=r
s=Fn13852(m,32,9432303,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
m.G0=b+16
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=s
return
b:d=1
Fn11502(m,d,d)
a=m.M
l=m.ExcPending
if l==0{e=0
g=e
h=c
i=0
j=e
goto d
}
a:return
}
func Fn8777(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,h,y,i,z,A,j,B,c,d,e,k,l int32
var C,D,E,n,F,f,o,p,q,r,G,g,s,H,t,I int32
var u,J,K,L int32
_=K
v=m.G0
b=v-16
m.G0=b
w= *_i32(a,uint32(l0)+28)
if w!=0{goto e
}
h= *_i32(a,uint32(l0)+16)
y=int32(*_u8(a,uint32(h)+56))
if y!=9{goto f
}
A= *(*int32)(unsafe.Add(a,_consts[71]))
j= *_i32(a,uint32(h)+48)
B= *_i32(a,uint32(j)+16)
if A!=B{goto g
}
t= *_i32(a,uint32(j)+20)
I=int32(*_u8(a,uint32(t)+100))
if I&64==0{goto h
}
K=Fn11225(m,t,0,0)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
a:m.G0=b+16
return
e:Fn11501(m)
a=m.M
x=m.ExcPending
if x==0{goto a
}
b:return
f:i=0
Fn13876(m,i,9052618,i)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto a
g:c=0
d= *(*int32)(unsafe.Add(a,_consts[0]))
if d==c{g=c
goto c
}
e= *_i32(a,uint32(d)+12)
k=int32(*_u8(a,uint32(e)))
if k==1{r=e
goto d
}
l= *_i32(a,uint32(d))
C=int32(*_u8(a,uint32(l)+24))
if C&252==204{goto i
}
f=e
o=k
j:switch o-1{case 0:r=f
goto d
case 1:goto k
default:g=c
}
c:s=g
l: *_i32(a,uint32(b))=s
Fn13878(m,9049063,b)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto a
d:G= *_i32(a,uint32(r)+8)
g=G+20
goto c
k:p= *_i32(a,uint32(f)+8)
if p!=0{goto m
}
q=8749315
n:s=q
goto l
i:D= *(*int32)(unsafe.Add(a,_consts[72]))
E= *_i32(a,uint32(l)+16)
n= *_i32(a,uint32(D+E<<2))
F=int32(*_u8(a,uint32(n)))
f=n
o=F
goto j
m:q=p+20
goto n
h:u=0
Fn13876(m,u,9052618,u)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto a
goto a
}
func Fn8865(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,0,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8866(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,1,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8867(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,2,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8868(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,3,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8869(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,4,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8870(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,5,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8871(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,6,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8872(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,7,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8873(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,8,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8874(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,9,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8875(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,10,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8876(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,11,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8877(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,12,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8878(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,13,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8879(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,14,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8880(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,15,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8881(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,16,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn8882(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,i,b,v,w,j,k int32
var l,n,o,p,x,q,y int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto e
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto f
}
i= *_i32(a,uint32(c))
if i!=0{b=i
goto b
}
q=0
g:Fn8864(m,q,17,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn11503(m,o,n,0,p,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{l=d
n=d
o=e
p=0
goto c
}
a:return
d:l=c
n=j
o=k
p=16
goto c
b:v= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if v==w{q=b
goto g
}
j=1
k=9
goto d
f:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
j=g
k=9
goto d
}
func Fn9115(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,n,e,o,f,b,p,g,q,h,i,j,k,r int32
var s,c,l float64
d=1
n= *_i32(a,uint32(l0)+28)
if n!=d{goto c
}
b=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==5{goto d
}
g=1
c=Fn11529(m,b,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if base.F64_eq(c,c)!=0{l=c
goto b
}
h=g
i=b
j=9
k=20
e:Fn11503(m,j,h,0,k,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
b: *_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=base.F64_mul(base.F64_div(l,float64(180)),float64(3.141592653589793))
return
c:e=1
Fn11502(m,e,e)
a=m.M
o=m.ExcPending
if o==0{f=0
h=f
i=0
j=d
k=f
goto e
}
a:return
d:s= *_f64(a,uint32(b))
l=s
goto b
}
func Fn9116(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,n,e,o,f,b,p,g,q,h,i,j,k,r int32
var s,c,l float64
d=1
n= *_i32(a,uint32(l0)+28)
if n!=d{goto c
}
b=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==5{goto d
}
g=1
c=Fn11529(m,b,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if base.F64_eq(c,c)!=0{l=c
goto b
}
h=g
i=b
j=9
k=20
e:Fn11503(m,j,h,0,k,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
b: *_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=base.F64_mul(base.F64_div(l,float64(3.141592653589793)),float64(180))
return
c:e=1
Fn11502(m,e,e)
a=m.M
o=m.ExcPending
if o==0{f=0
h=f
i=0
j=d
k=f
goto e
}
a:return
d:s= *_f64(a,uint32(b))
l=s
goto b
}
func Fn9529(m*base.Module,l0 int32){a:=m.M
var h,b,c,i,j,k,d,l,n,o,p,q,e,f,r,s int32
var t int32
var g int64
h=m.G0
b=h-32
m.G0=b
c=b+12
g=0
*_i64(a,uint32(c)+12)=g
*_i64(a,uint32(c)+4)=g
*_i32(a,uint32(c))=27832196
i= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(i))
Fn14757(m,j,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d= *_i32(a,uint32(b)+20)
if d!=0{goto c
}
d:Fn14434(m,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(q)+4)
f= *_i32(a,uint32(e)+8)
if f!=0{goto e
}
b:m.G0=b+32
return
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[73]))
n= *_i32(a,uint32(b)+16)
Fn11638(m,l,l0+16,8884994,5,n,d-1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
e:r= *(*int32)(unsafe.Add(a,_consts[73]))
s= *_i32(a,uint32(e)+4)
Fn11638(m,r,l0+16,8671094,11,s,f-1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn9544(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,o,p,e,q,f,r,s int32
var t,u,g int32
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-4))
q=int32(*_u8(a,uint32(e)+16))
if q==0{goto e
}
s= *_i32(a,uint32(e))
t= *_i32(a,uint32(s)+68)
u= *_i32(a,uint32(t)+28)
if u!=0{goto f
}
g=2
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:f=0
Fn13876(m,f,9022616,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
f:g=3
goto g
}
func Fn9545(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,o,p,e,q,f,r,s int32
var t,g int32
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-4))
q=int32(*_u8(a,uint32(e)+16))
if q==0{goto e
}
s= *_i32(a,uint32(e))
t= *_i32(a,uint32(s)+uint32(_consts[74]))
if t!=0{goto f
}
g=2
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:f=0
Fn13876(m,f,9022616,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
f:g=3
goto g
}
func Fn9556(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,f,b,o,p,q,g,r,s,t,u,h,v,d,i,c int32
var j,w,k,l,e,x,y int32
n=m.G0
f=16
b=n-f
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=b+12
if p==8{goto e
}
g=0
f:r=Fn11539(m,o,g,9242667,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r!=0{goto c
}
t= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(t))
h=u-4
v= *_i32(a,uint32(h))
d= *_i32(a,uint32(v))
if d!=0{goto g
}
e=0
h:if e==0{goto i
}
x= *_i32(a,uint32(h))
Fn9555(m,l1,x,e)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c:m.G0=b+16
return
e:g=l0+f
goto f
b:return
g:if d==0{goto a
}
i= *_i32(a,uint32(d)+12)
if i==0{goto a
}
c=i
j:j= *_i32(a,uint32(c)+28)
if j==0{goto d
}
w= *_i32(a,uint32(j))
if w!=48{goto d
}
l=c
k:e=l
goto h
a:l=0
goto k
d:k= *_i32(a,uint32(c)+8)
if k!=0{c=k
goto j
}
goto a
i: *_i32(a,uint32(l1)+8)=1
goto c
}
func Fn9557(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,g,b,s,t,u,h,v,w,x,y,i,z,e,j,c int32
var k,A,l,n,d,o,B,p,q,f,C,D int32
r=m.G0
g=16
b=r-g
m.G0=b
s= *_i32(a,uint32(l0)+28)
t=int32(*_u8(a,uint32(l0)+24))
u= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=b+12
if t==8{goto e
}
h=0
f:v=Fn11539(m,s,h,9242667,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v!=0{goto c
}
x= *_i32(a,uint32(b)+12)
y= *_i32(a,uint32(x))
i=y-4
z= *_i32(a,uint32(i))
e= *_i32(a,uint32(z))
if e!=0{goto g
}
f=0
h:if f==0{goto i
}
C= *_i32(a,uint32(i))
Fn9555(m,l1,C,f)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
c:m.G0=b+16
return
e:h=l0+g
goto f
b:return
g:if e==0{goto a
}
j= *_i32(a,uint32(e)+12)
if j==0{goto a
}
c=j
j:k= *_i32(a,uint32(c)+28)
if k!=0{goto k
}
l:l= *_i32(a,uint32(c)+8)
if l!=0{c=l
goto j
}
a:q=0
m:f=q
goto h
n:n= *_i32(a,uint32(c)+12)
if n==0{goto a
}
d=n
o:o= *_i32(a,uint32(d)+28)
if o==0{goto d
}
B= *_i32(a,uint32(o))
if B!=46{goto d
}
q=d
goto m
k:A= *_i32(a,uint32(k))
if A==48{goto n
}
goto l
d:p= *_i32(a,uint32(d)+8)
if p!=0{d=p
goto o
}
goto a
i: *_i32(a,uint32(l1)+8)=1
goto c
}
func Fn9558(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,j,b,B,C,D,k,E,F,G,H,l,I,g,n,d int32
var o,J,p,q,c,r,s,t,u,e,v,K,w,x,f,y int32
var L,z,h,i,N,O int32
A=m.G0
j=16
b=A-j
m.G0=b
B= *_i32(a,uint32(l0)+28)
C=int32(*_u8(a,uint32(l0)+24))
D= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(b)+4)=D
*_i32(a,uint32(b))=b+12
if C==8{goto f
}
k=0
g:E=Fn11539(m,B,k,9242667,b)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E!=0{goto c
}
G= *_i32(a,uint32(b)+12)
H= *_i32(a,uint32(G))
l=H-4
I= *_i32(a,uint32(l))
g= *_i32(a,uint32(I))
if g!=0{goto h
}
i=0
i:if i==0{goto j
}
N= *_i32(a,uint32(l))
Fn9555(m,l1,N,i)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
c:m.G0=b+16
return
f:k=l0+j
goto g
b:return
h:if g==0{goto a
}
n= *_i32(a,uint32(g)+12)
if n==0{goto a
}
d=n
k:o= *_i32(a,uint32(d)+28)
if o!=0{goto l
}
m:p= *_i32(a,uint32(d)+8)
if p!=0{d=p
goto k
}
a:h=0
d:i=h
goto i
n:q= *_i32(a,uint32(d)+12)
if q==0{goto a
}
c=q
o:r= *_i32(a,uint32(c)+28)
if r!=0{goto p
}
q:t= *_i32(a,uint32(c)+8)
if t!=0{c=t
goto o
}
goto a
l:J= *_i32(a,uint32(o))
if J==48{goto n
}
goto m
r:u= *_i32(a,uint32(c)+12)
if u==0{goto a
}
e=u
s:v= *_i32(a,uint32(e)+28)
if v!=0{goto t
}
u:w= *_i32(a,uint32(e)+8)
if w!=0{e=w
goto s
}
goto a
p:s= *_i32(a,uint32(r))
if s==16{goto v
}
if s==39{goto r
}
goto q
v:h=c
goto d
w:x= *_i32(a,uint32(e)+12)
if x==0{goto a
}
f=x
x:y= *_i32(a,uint32(f)+28)
if y==0{goto e
}
L= *_i32(a,uint32(y))
if L!=16{goto e
}
h=f
goto d
t:K= *_i32(a,uint32(v))
if K==72{goto w
}
goto u
e:z= *_i32(a,uint32(f)+8)
if z!=0{f=z
goto x
}
goto a
j: *_i32(a,uint32(l1)+8)=1
goto c
}
func Fn9642(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,q,b,r,s,f,g,t,h,i,j,k,u,l int32
var v,n,o,p,w int32
c=0
d= *_i32(a,uint32(l0)+28)
if uint32(d-3)<=4294967293{goto c
}
b=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==6{goto d
}
f=1
g=Fn11520(m,b,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if g!=0{l=g
goto b
}
h=9
i=b
j=f
k=4
e:Fn11503(m,h,j,0,k,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
b:v= *_i32(a,uint32(l0)+16)
n=1
o=0
if d!=n{goto f
}
p=o
g:Fn9590(m,l0,l1,l,v-8,n,o,p)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
c:e=1
Fn11502(m,e,2)
a=m.M
q=m.ExcPending
if q==0{h=e
i=c
j=c
k=0
goto e
}
a:return
d:s= *_i32(a,uint32(b))
l=s
goto b
f:p=l0- -64
goto g
}
func Fn9730(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,z,A,n,c,B,o,g,p,d,h,e,q,r,i,C int32
var j,D,s,t,E,u,k,v,w,l,F,f,G,x,y int32
b= *_i32(a,uint32(l0))
if b!=0{goto c
}
y=1
d: *_i32(a,uint32(l2)+8)=y
return 0
c:if l1==0{goto e
}
n= *_i32(a,uint32(b)+16)
c=Fn11462(m,(n+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto f
}
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
o=20
g=c+o
p= *_i32(a,uint32(b)+16)
if p!=0{goto g
}
l=g
h:F=0
*_u8(a,uint32(l))=uint8(F)
*_i32(a,uint32(c)+16)=l-g
f=c
b: *_i32(a,uint32(l2))=f
G=int32(*_u8(a,uint32(f)+4))
if G&64!=0{goto i
}
x=262
j:y=x
goto d
e:z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{f=b
goto b
}
A= *_i32(a,uint32(b))
*_i32(a,uint32(b))=A+1
f=b
goto b
f:return 0
g:d=b+o
h=p
e=g
k:q=int32(*_u8(a,uint32(d)))
r=h-1
if uint32(r)<2{goto a
}
if q!=37{goto a
}
i=int32(*_u8(a,uint32(d)+1))
C=Fn37837(m,i)
a=m.M
if C==0{goto a
}
j=int32(*_u8(a,uint32(d)+2))
D=Fn37837(m,j)
a=m.M
if D==0{goto a
}
s=6
t=9
E=int32(uint32(j)>>(uint(s)%32))*t+(j&15|(int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
*_u8(a,uint32(e))=uint8(E)
u=d+2
k=h-3
l:v=1
w=e+v
if k!=0{d=u+v
h=k
e=w
goto k
}
l=w
goto h
a: *_u8(a,uint32(e))=uint8(q)
u=d
k=r
goto l
i:x=6
goto j
}
func Fn9731(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,z,A,n,c,B,o,g,p,d,h,e,q,r,i,C int32
var j,D,s,t,E,u,k,v,w,l,F,f,G,x,y int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
y=1
d: *_i32(a,uint32(l2)+8)=y
return 0
c:if l1==0{goto e
}
n= *_i32(a,uint32(b)+16)
c=Fn11462(m,(n+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto f
}
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
o=20
g=c+o
p= *_i32(a,uint32(b)+16)
if p!=0{goto g
}
l=g
h:F=0
*_u8(a,uint32(l))=uint8(F)
*_i32(a,uint32(c)+16)=l-g
f=c
b: *_i32(a,uint32(l2))=f
G=int32(*_u8(a,uint32(f)+4))
if G&64!=0{goto i
}
x=262
j:y=x
goto d
e:z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{f=b
goto b
}
A= *_i32(a,uint32(b))
*_i32(a,uint32(b))=A+1
f=b
goto b
f:return 0
g:d=b+o
h=p
e=g
k:q=int32(*_u8(a,uint32(d)))
r=h-1
if uint32(r)<2{goto a
}
if q!=37{goto a
}
i=int32(*_u8(a,uint32(d)+1))
C=Fn37837(m,i)
a=m.M
if C==0{goto a
}
j=int32(*_u8(a,uint32(d)+2))
D=Fn37837(m,j)
a=m.M
if D==0{goto a
}
s=6
t=9
E=int32(uint32(j)>>(uint(s)%32))*t+(j&15|(int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
*_u8(a,uint32(e))=uint8(E)
u=d+2
k=h-3
l:v=1
w=e+v
if k!=0{d=u+v
h=k
e=w
goto k
}
l=w
goto h
a: *_u8(a,uint32(e))=uint8(q)
u=d
k=r
goto l
i:x=6
goto j
}
func Fn9732(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,z,A,n,c,B,o,g,p,d,h,e,q,r,i,C int32
var j,D,s,t,E,u,k,v,w,l,F,f,G,x,y int32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto c
}
y=1
d: *_i32(a,uint32(l2)+8)=y
return 0
c:if l1==0{goto e
}
n= *_i32(a,uint32(b)+16)
c=Fn11462(m,(n+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto f
}
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
o=20
g=c+o
p= *_i32(a,uint32(b)+16)
if p!=0{goto g
}
l=g
h:F=0
*_u8(a,uint32(l))=uint8(F)
*_i32(a,uint32(c)+16)=l-g
f=c
b: *_i32(a,uint32(l2))=f
G=int32(*_u8(a,uint32(f)+4))
if G&64!=0{goto i
}
x=262
j:y=x
goto d
e:z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{f=b
goto b
}
A= *_i32(a,uint32(b))
*_i32(a,uint32(b))=A+1
f=b
goto b
f:return 0
g:d=b+o
h=p
e=g
k:q=int32(*_u8(a,uint32(d)))
r=h-1
if uint32(r)<2{goto a
}
if q!=37{goto a
}
i=int32(*_u8(a,uint32(d)+1))
C=Fn37837(m,i)
a=m.M
if C==0{goto a
}
j=int32(*_u8(a,uint32(d)+2))
D=Fn37837(m,j)
a=m.M
if D==0{goto a
}
s=6
t=9
E=int32(uint32(j)>>(uint(s)%32))*t+(j&15|(int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
*_u8(a,uint32(e))=uint8(E)
u=d+2
k=h-3
l:v=1
w=e+v
if k!=0{d=u+v
h=k
e=w
goto k
}
l=w
goto h
a: *_u8(a,uint32(e))=uint8(q)
u=d
k=r
goto l
i:x=6
goto j
}
func Fn9733(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,z,A,n,c,B,o,g,p,d,h,e,q,r,i,C int32
var j,D,s,t,E,u,k,v,w,l,F,f,G,x,y int32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto c
}
y=1
d: *_i32(a,uint32(l2)+8)=y
return 0
c:if l1==0{goto e
}
n= *_i32(a,uint32(b)+16)
c=Fn11462(m,(n+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto f
}
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
o=20
g=c+o
p= *_i32(a,uint32(b)+16)
if p!=0{goto g
}
l=g
h:F=0
*_u8(a,uint32(l))=uint8(F)
*_i32(a,uint32(c)+16)=l-g
f=c
b: *_i32(a,uint32(l2))=f
G=int32(*_u8(a,uint32(f)+4))
if G&64!=0{goto i
}
x=262
j:y=x
goto d
e:z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{f=b
goto b
}
A= *_i32(a,uint32(b))
*_i32(a,uint32(b))=A+1
f=b
goto b
f:return 0
g:d=b+o
h=p
e=g
k:q=int32(*_u8(a,uint32(d)))
r=h-1
if uint32(r)<2{goto a
}
if q!=37{goto a
}
i=int32(*_u8(a,uint32(d)+1))
C=Fn37837(m,i)
a=m.M
if C==0{goto a
}
j=int32(*_u8(a,uint32(d)+2))
D=Fn37837(m,j)
a=m.M
if D==0{goto a
}
s=6
t=9
E=int32(uint32(j)>>(uint(s)%32))*t+(j&15|(int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
*_u8(a,uint32(e))=uint8(E)
u=d+2
k=h-3
l:v=1
w=e+v
if k!=0{d=u+v
h=k
e=w
goto k
}
l=w
goto h
a: *_u8(a,uint32(e))=uint8(q)
u=d
k=r
goto l
i:x=6
goto j
}
func Fn9735(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,z,A,n,c,B,o,g,p,d,h,e,q,r,i,C int32
var j,D,s,t,E,u,k,v,w,l,F,f,G,x,y int32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto c
}
y=1
d: *_i32(a,uint32(l2)+8)=y
return 0
c:if l1==0{goto e
}
n= *_i32(a,uint32(b)+16)
c=Fn11462(m,(n+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto f
}
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
o=20
g=c+o
p= *_i32(a,uint32(b)+16)
if p!=0{goto g
}
l=g
h:F=0
*_u8(a,uint32(l))=uint8(F)
*_i32(a,uint32(c)+16)=l-g
f=c
b: *_i32(a,uint32(l2))=f
G=int32(*_u8(a,uint32(f)+4))
if G&64!=0{goto i
}
x=262
j:y=x
goto d
e:z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{f=b
goto b
}
A= *_i32(a,uint32(b))
*_i32(a,uint32(b))=A+1
f=b
goto b
f:return 0
g:d=b+o
h=p
e=g
k:q=int32(*_u8(a,uint32(d)))
r=h-1
if uint32(r)<2{goto a
}
if q!=37{goto a
}
i=int32(*_u8(a,uint32(d)+1))
C=Fn37837(m,i)
a=m.M
if C==0{goto a
}
j=int32(*_u8(a,uint32(d)+2))
D=Fn37837(m,j)
a=m.M
if D==0{goto a
}
s=6
t=9
E=int32(uint32(j)>>(uint(s)%32))*t+(j&15|(int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
*_u8(a,uint32(e))=uint8(E)
u=d+2
k=h-3
l:v=1
w=e+v
if k!=0{d=u+v
h=k
e=w
goto k
}
l=w
goto h
a: *_u8(a,uint32(e))=uint8(q)
u=d
k=r
goto l
i:x=6
goto j
}
func Fn9736(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,z,A,n,c,B,o,g,p,d,h,e,q,r,i,C int32
var j,D,s,t,E,u,k,v,w,l,F,f,G,x,y int32
b= *_i32(a,uint32(l0)+24)
if b!=0{goto c
}
y=1
d: *_i32(a,uint32(l2)+8)=y
return 0
c:if l1==0{goto e
}
n= *_i32(a,uint32(b)+16)
c=Fn11462(m,(n+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto f
}
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
o=20
g=c+o
p= *_i32(a,uint32(b)+16)
if p!=0{goto g
}
l=g
h:F=0
*_u8(a,uint32(l))=uint8(F)
*_i32(a,uint32(c)+16)=l-g
f=c
b: *_i32(a,uint32(l2))=f
G=int32(*_u8(a,uint32(f)+4))
if G&64!=0{goto i
}
x=262
j:y=x
goto d
e:z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{f=b
goto b
}
A= *_i32(a,uint32(b))
*_i32(a,uint32(b))=A+1
f=b
goto b
f:return 0
g:d=b+o
h=p
e=g
k:q=int32(*_u8(a,uint32(d)))
r=h-1
if uint32(r)<2{goto a
}
if q!=37{goto a
}
i=int32(*_u8(a,uint32(d)+1))
C=Fn37837(m,i)
a=m.M
if C==0{goto a
}
j=int32(*_u8(a,uint32(d)+2))
D=Fn37837(m,j)
a=m.M
if D==0{goto a
}
s=6
t=9
E=int32(uint32(j)>>(uint(s)%32))*t+(j&15|(int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
*_u8(a,uint32(e))=uint8(E)
u=d+2
k=h-3
l:v=1
w=e+v
if k!=0{d=u+v
h=k
e=w
goto k
}
l=w
goto h
a: *_u8(a,uint32(e))=uint8(q)
u=d
k=r
goto l
i:x=6
goto j
}
func Fn9737(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,z,A,n,c,B,o,g,p,d,h,e,q,r,i,C int32
var j,D,s,t,E,u,k,v,w,l,F,f,G,x,y int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto c
}
y=1
d: *_i32(a,uint32(l2)+8)=y
return 0
c:if l1==0{goto e
}
n= *_i32(a,uint32(b)+16)
c=Fn11462(m,(n+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto f
}
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
o=20
g=c+o
p= *_i32(a,uint32(b)+16)
if p!=0{goto g
}
l=g
h:F=0
*_u8(a,uint32(l))=uint8(F)
*_i32(a,uint32(c)+16)=l-g
f=c
b: *_i32(a,uint32(l2))=f
G=int32(*_u8(a,uint32(f)+4))
if G&64!=0{goto i
}
x=262
j:y=x
goto d
e:z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{f=b
goto b
}
A= *_i32(a,uint32(b))
*_i32(a,uint32(b))=A+1
f=b
goto b
f:return 0
g:d=b+o
h=p
e=g
k:q=int32(*_u8(a,uint32(d)))
r=h-1
if uint32(r)<2{goto a
}
if q!=37{goto a
}
i=int32(*_u8(a,uint32(d)+1))
C=Fn37837(m,i)
a=m.M
if C==0{goto a
}
j=int32(*_u8(a,uint32(d)+2))
D=Fn37837(m,j)
a=m.M
if D==0{goto a
}
s=6
t=9
E=int32(uint32(j)>>(uint(s)%32))*t+(j&15|(int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
*_u8(a,uint32(e))=uint8(E)
u=d+2
k=h-3
l:v=1
w=e+v
if k!=0{d=u+v
h=k
e=w
goto k
}
l=w
goto h
a: *_u8(a,uint32(e))=uint8(q)
u=d
k=r
goto l
i:x=6
goto j
}
func Fn9747(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,d,j,b,k,f,g,h,l,i int32
var n int64
e= *_i32(a,uint32(l1)+48)
if e!=0{goto a
}
*_i64(a,uint32(l0)+48)=0
b:l= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(l0)+72)=l
i=1
c:return i
a:c=0
d=e
d:j= *_i32(a,uint32(l2))
b=m.T0[j].(func(*base.Module,int32,int32)int32)(m,l2,16)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
if b==0{goto f
}
n= *_i64(a,uint32(d))
*_i64(a,uint32(b))=n
if c==0{goto g
}
*_i32(a,uint32(c)+8)=b
h:h= *_i32(a,uint32(d)+8)
if h!=0{c=b
d=h
goto d
}
*_i32(a,uint32(b)+8)=0
*_i32(a,uint32(l0)+52)=b
goto b
e:return 0
f:f=0
if c==f{i=f
goto c
}
g=0
*_i32(a,uint32(c)+8)=g
return g
g: *_i32(a,uint32(l0)+48)=b
goto h
}
func Fn9775(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{d:=m.M
var a,e,b,f,c int32
a=l1
a:if uint32(l2)<=uint32(a){goto b
}
e=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
switch e-33{case 0,3,4,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,25,26,28,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:goto c
default:c=a
}
d:return c
e:c=0
goto d
b:return l2
c:b=Fn9785(m,l0,a,l2,l3)
d=m.M
f=m.ExcPending
if f!=0{goto f
}
if b!=0{a=b
goto a
}
goto e
f:return 0
}
func Fn9776(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,k,b,l,e,n,f,g,c,o,p,d,q int32
_=n
h=m.G0
i=m.G4
if h-i<65536{base.Wasm_trap_unreachable()
for{}
}else{j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l3)+4)
b=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l3,1,16)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
if b==0{d=0
}else{e= *(*int32)(unsafe.Add(a,_consts[75]))
n=base.B2i32(l1==l2)
if l1==l2{f=e
}else{f=l2
}
*_i32(a,uint32(b)+4)=f
if l1==l2{g=e
}else{g=l1
}
*_i32(a,uint32(b))=g
c= *_i32(a,uint32(l0))
o= *_i32(a,uint32(c)+48)
if o==0{*_i32(a,uint32(c)+52)=b
*_i32(a,uint32(c)+48)=b
d=1
}else{p= *_i32(a,uint32(c)+52)
*_i32(a,uint32(p)+8)=b
*_i32(a,uint32(c)+52)=b
d=1
}
}
q=m.G0
m.G0=q+32
return d
}
}
func Fn9824(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,b,i,g,j,f,k,l,n,d,e,h int32
if l1==0{goto c
}
c=0
b=l1+20
i=Fn37990(m,b,8497425)
a=m.M
if i==c{d=1
goto a
}
g=2
j=Fn37990(m,b,8578816)
a=m.M
if j==0{d=g
goto a
}
f=int32(*_u8(a,uint32(b)))
if f==0{goto d
}
if f!=110{goto e
}
l=int32(*_u8(a,uint32(b)+1))
if l!=111{e=c
goto b
}
n=int32(*_u8(a,uint32(b)+2))
if n!=0{e=c
goto b
}
d=3
a: *(*int32)(unsafe.Add(a,_consts[76]))=d
e=1
b:if e!=0{goto f
}
h= -1
g:return h
c:return-1
d:d=3
goto a
e:if f!=49{e=c
goto b
}
k=int32(*_u8(a,uint32(b)+1))
if k==0{d=g
goto a
}
e=c
goto b
f:h=0
goto g
}
func Fn9901(m*base.Module,l0 int32)int32{a:=m.M
var g,Q,c,h,x,i,R,j,y,k,l,S,z,T,A,d int32
var b,U,n,B,o,C,p,V,D,e,W,E,F,q,G,X int32
var Y,H,Z,r,I,s,J,t,aa,K,f,ab,L,N,u,O int32
var ac,ad,v,ae,P,w int32
g=0
Q=m.G0
c=Q-32
m.G0=c
h=9306943
Fn37763(m)
a=m.M
x=Fn37989(m,h,61)
a=m.M
if h==x{goto e
}
i=x-h
R=int32(*_u8(a,uint32(i)+uint32(_consts[77])))
if R!=0{d=g
goto a
}
j= *(*int32)(unsafe.Add(a,_consts[50]))
if j==0{d=g
goto a
}
y= *_i32(a,uint32(j))
if y==0{d=g
goto a
}
k=y
l=j+4
f:S=Fn38000(m,h,k,i)
a=m.M
if S==0{goto g
}
h:A= *_i32(a,uint32(l))
if A!=0{k=A
l=l+4
goto f
}
d=g
a:b=d
i:if b==0{goto b
}
U=int32(*_u8(a,uint32(b)))
if U==0{goto b
}
n=0
*(*int32)(unsafe.Add(a,_consts[78]))=n
B=Fn37988(m,b,44)
a=m.M
if B!=0{goto j
}
q=b
G=n
k:X=Fn37997(m,q)
a=m.M
Y=Fn9903(m,q,X)
a=m.M
if Y^1|G==0{goto l
}
*_i32(a,uint32(c)+16)=b
H=0
Fn9927(m,H,H,9306969,8843059,c+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
b:r=0
*(*int32)(unsafe.Add(a,_consts[78]))=r
I=Fn37988(m,l0,44)
a=m.M
if I!=0{goto m
}
u=l0
O=r
n:ac=Fn37997(m,u)
a=m.M
ad=Fn9903(m,u,ac)
a=m.M
if ad^1|O==0{w=1
goto d
}
*_i32(a,uint32(c))=l0
v=0
Fn9927(m,v,v,9307031,8842997,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
w=v
d:m.G0=c+32
return w
l:P=1
*(*int32)(unsafe.Add(a,_consts[79]))=P
w=P
goto d
e:b=0
goto i
o:d=z+1
goto a
g:z=k+i
T=int32(*_u8(a,uint32(z)))
if T==61{goto o
}
goto h
j:o=b
C=n
p=B
p:V=Fn9903(m,o,p-o)
a=m.M
D=p
q:e=D+1
W=int32(*_u8(a,uint32(e)))
if W==32{D=e
goto q
}
E=V^1+C
F=Fn37988(m,e,44)
a=m.M
if F!=0{o=e
C=E
p=F
goto p
}
q=e
G=E
goto k
c:return 0
m:s=l0
J=r
t=I
r:aa=Fn9903(m,s,t-s)
a=m.M
K=t
s:f=K+1
ab=int32(*_u8(a,uint32(f)))
if ab==32{K=f
goto s
}
L=aa^1+J
N=Fn37988(m,f,44)
a=m.M
if N!=0{s=f
J=L
t=N
goto r
}
u=f
O=L
goto n
}
func Fn9924(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,h,i,j,b,k,c,d,e,f,l,n,o,p int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
if l1==0{goto a
}
j= *_i32(a,uint32(l0)+12)
if j==0{goto a
}
b= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(l0))
if k==l1{goto c
}
c= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c)+8)=b
d=c
d:if b!=0{goto e
}
e=l0
f: *_i32(a,uint32(e)+4)=d
f= *_i32(a,uint32(l0)+8)
if f!=0{goto g
}
h:Fn38023(m,l1)
a=m.M
o= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=o-1
a:p=m.G0
m.G0=p+32
return
b:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(l0))=b
d=0
goto d
e:e=b
goto f
g:l= *_i32(a,uint32(l1))
m.T0[f].(func(*base.Module,int32,int32))(m,l2,l)
a=m.M
n=m.ExcPending
if n==0{goto h
}
return
}
func Fn9997(m*base.Module,l0 int32){a:=m.M
var s,t,u,b,v,w,x,h,i,j,y,z,e,A,k,B int32
var c,C,D,E,l,n,o,F,G,f,H,p,I,d,J,K int32
var L,q,N,O,P,Q,R,S,g,T,r,U int32
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
m.G0=u-32
b= *_i32(a,uint32(l0)+16)
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+12)
if c!=0{goto g
}
h:d= *_i32(a,uint32(l0)+8)
if d!=0{goto i
}
j:R= *_i32(a,uint32(l0)+20)
if R!=0{goto k
}
l:g= *_i32(a,uint32(l0)+4)
if g!=0{goto m
}
n:Fn38023(m,l0)
a=m.M
U=m.G0
m.G0=U+32
return
d:base.Wasm_trap_unreachable()
for{}
e:v=m.G0
w=m.G4
if v-w<65536{goto o
}
x=m.G0
m.G0=x-32
h= *_i32(a,uint32(b)+16)
if h!=0{goto p
}
q:i= *_i32(a,uint32(b)+12)
if i!=0{goto r
}
s:j= *_i32(a,uint32(b)+8)
if j!=0{goto t
}
u:y= *_i32(a,uint32(b)+20)
if y!=0{goto v
}
w:e= *_i32(a,uint32(b)+4)
if e!=0{goto x
}
y:Fn38023(m,b)
a=m.M
B=m.G0
m.G0=B+32
goto f
o:base.Wasm_trap_unreachable()
for{}
p:Fn9997(m,h)
a=m.M
goto q
r:Fn9997(m,i)
a=m.M
goto s
t:Fn9998(m,j)
a=m.M
goto u
v:z= *_i32(a,uint32(b))
Fn38023(m,z)
a=m.M
goto w
x:A= *_i32(a,uint32(e)+4)
if A==0{goto a
}
k= *_i32(a,uint32(e))
if k==0{goto a
}
Fn38023(m,k)
a=m.M
a:Fn38023(m,e)
a=m.M
goto y
g:C=m.G0
D=m.G4
if C-D<65536{goto z
}
E=m.G0
m.G0=E-32
l= *_i32(a,uint32(c)+16)
if l!=0{goto A
}
B:n= *_i32(a,uint32(c)+12)
if n!=0{goto C
}
D:o= *_i32(a,uint32(c)+8)
if o!=0{goto E
}
F:F= *_i32(a,uint32(c)+20)
if F!=0{goto G
}
H:f= *_i32(a,uint32(c)+4)
if f!=0{goto I
}
J:Fn38023(m,c)
a=m.M
I=m.G0
m.G0=I+32
goto h
z:base.Wasm_trap_unreachable()
for{}
A:Fn9997(m,l)
a=m.M
goto B
C:Fn9997(m,n)
a=m.M
goto D
E:Fn9998(m,o)
a=m.M
goto F
G:G= *_i32(a,uint32(c))
Fn38023(m,G)
a=m.M
goto H
I:H= *_i32(a,uint32(f)+4)
if H==0{goto b
}
p= *_i32(a,uint32(f))
if p==0{goto b
}
Fn38023(m,p)
a=m.M
b:Fn38023(m,f)
a=m.M
goto J
i:J=m.G0
K=m.G4
if J-K<65536{goto K
}
L=m.G0
m.G0=L-32
q= *_i32(a,uint32(d)+12)
if q!=0{goto L
}
M:N= *_i32(a,uint32(d)+16)
if N!=0{goto N
}
O:P= *_i32(a,uint32(d)+8)
Fn9957(m,P)
a=m.M
Fn38023(m,d)
a=m.M
Q=m.G0
m.G0=Q+32
goto j
K:base.Wasm_trap_unreachable()
for{}
L:Fn9998(m,q)
a=m.M
goto M
N:O= *_i32(a,uint32(d))
Fn38023(m,O)
a=m.M
goto O
k:S= *_i32(a,uint32(l0))
Fn38023(m,S)
a=m.M
goto l
m:T= *_i32(a,uint32(g)+4)
if T==0{goto c
}
r= *_i32(a,uint32(g))
if r==0{goto c
}
Fn38023(m,r)
a=m.M
c:Fn38023(m,g)
a=m.M
goto n
}
func Fn10099(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,k,e,l,n,f,o,p,g,q,h,r,s,c,i int32
var d int32
j=m.G0
b=j-16
m.G0=b
Fn9966(m,b,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=int32(*_u8(a,uint32(b)+8))
if e==0{goto b
}
l= *_i32(a,uint32(l1)+8)
n=Fn37990(m,l,8574157)
a=m.M
if base.B2i32(n==0)&base.B2i32(e==1)!=0{goto b
}
f=Fn9983(m,l1,b,0,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+9))
if p==0{goto c
}
g= *_i32(a,uint32(b))
q= *_i32(a,uint32(g))
h=q-1
*_i32(a,uint32(g))=h
if h!=0{goto c
}
r= *_i32(a,uint32(b))
Fn13802(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:if f==0{d= -1
goto d
}
c=l0+12
e:i= *_i32(a,uint32(c))
if i!=0{c=i+16
goto e
}
*_i32(a,uint32(c))=f
d=0
d:m.G0=b+16
return d
a:return 0
b:d= -1
goto d
}
func Fn10128(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,i,f,j,g,h int32
c= *_i32(a,uint32(l0)+12)
if c!=0{goto b
}
c:d= *_i32(a,uint32(l0)+16)
if d!=0{goto d
}
e:b= *_i32(a,uint32(l0)+28)
if b==0{goto a
}
e= *_i32(a,uint32(b)+4)
if e&64!=0{goto a
}
i= *_i32(a,uint32(b))
f=i-1
*_i32(a,uint32(b))=f
if f!=0{goto a
}
if e&128!=0{goto f
}
Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto g
}
a:g= *_i32(a,uint32(l0)+20)
if g!=0{goto h
}
i:h= *_i32(a,uint32(l0)+40)
if h!=0{goto j
}
k:Fn38023(m,l0)
a=m.M
return
b:Fn38023(m,c)
a=m.M
goto c
d:Fn38023(m,d)
a=m.M
goto e
f:Fn38023(m,b)
a=m.M
goto a
g:return
h:Fn38023(m,g)
a=m.M
goto i
j:Fn38023(m,h)
a=m.M
goto k
}
func Fn10246(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,g,b,h,i,c,j,k,e,l,n,o int32
var f int64
d=0
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=d
f=0
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
Fn10247(m,l0,b+28,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[21]))
if i!=0{goto b
}
c= *_i32(a,uint32(b)+28)
j=int32(*_u8(a,uint32(c)+278))
if j==1{goto c
}
Fn10245(m,c+52,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(o)+24)=7825
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:Fn11603(m,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn13876(m,e,8846123,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn10248(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,g,b,h,i,c,j,k,e,l,n,o int32
var f int64
d=0
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=d
f=0
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
Fn10247(m,l0,b+28,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[21]))
if i!=0{goto b
}
c= *_i32(a,uint32(b)+28)
j=int32(*_u8(a,uint32(c)+278))
if j==1{goto c
}
Fn10245(m,c+72,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(o)+28)=7826
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:Fn11603(m,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn13876(m,e,8846123,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn10249(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,g,b,h,i,c,j,k,e,l,n,o int32
var f int64
d=0
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=d
f=0
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
Fn10247(m,l0,b+28,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[21]))
if i!=0{goto b
}
c= *_i32(a,uint32(b)+28)
j=int32(*_u8(a,uint32(c)+278))
if j==1{goto c
}
Fn10245(m,c+92,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(o)+36)=7827
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:Fn11603(m,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn13876(m,e,8846123,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn10250(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,g,b,h,i,c,j,k,e,l,n,o int32
var f int64
d=0
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=d
f=0
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
Fn10247(m,l0,b+28,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[21]))
if i!=0{goto b
}
c= *_i32(a,uint32(b)+28)
j=int32(*_u8(a,uint32(c)+278))
if j==1{goto c
}
Fn10245(m,c+112,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(o)+40)=7828
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:Fn11603(m,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn13876(m,e,8846123,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn10251(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,g,b,h,i,c,j,k,e,l,n,o int32
var f int64
d=0
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=d
f=0
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
Fn10247(m,l0,b+28,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[21]))
if i!=0{goto b
}
c= *_i32(a,uint32(b)+28)
j=int32(*_u8(a,uint32(c)+278))
if j==1{goto c
}
Fn10245(m,c+132,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(o)+44)=7829
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:Fn11603(m,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn13876(m,e,8846123,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn10252(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,g,b,h,i,c,j,k,e,l,n,o int32
var f int64
d=0
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=d
f=0
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
Fn10247(m,l0,b+28,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[21]))
if i!=0{goto b
}
c= *_i32(a,uint32(b)+28)
j=int32(*_u8(a,uint32(c)+278))
if j==1{goto c
}
Fn10245(m,c+152,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(o)+48)=7830
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:Fn11603(m,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn13876(m,e,8846123,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn10253(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,g,b,h,i,c,j,k,e,l,n,o int32
var f int64
d=0
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=d
f=0
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
Fn10247(m,l0,b+28,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[21]))
if i!=0{goto b
}
c= *_i32(a,uint32(b)+28)
j=int32(*_u8(a,uint32(c)+278))
if j==1{goto c
}
Fn10245(m,c+172,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(o)+52)=7831
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:Fn11603(m,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn13876(m,e,8846123,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn10254(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,g,b,h,i,c,j,k,e,l,n,o int32
var f int64
d=0
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=d
f=0
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
Fn10247(m,l0,b+28,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[21]))
if i!=0{goto b
}
c= *_i32(a,uint32(b)+28)
j=int32(*_u8(a,uint32(c)+278))
if j==1{goto c
}
Fn10245(m,c+192,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(o)+56)=7832
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:Fn11603(m,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn13876(m,e,8846123,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn10288(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,c,j,k,d,l,e,n,b,f,o,p,q,r,s,t int32
var u,g,h int32
_=t
i=m.G0
c=i-16
m.G0=c
*_i32(a,uint32(l1))=1
j=Fn13540(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=Fn13279(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[80]))
if e!=0{goto d
}
b:m.G0=c+16
return d
a:return 0
d:n= *(*int32)(unsafe.Add(a,_consts[81]))
b=n
f=e<<5
e:o=int32(*_u8(a,uint32(b+8)))
if o==0{goto c
}
p= *_i32(a,uint32(b+24))
q= *_i32(a,uint32(b))
r=Fn10325(m,l0-16,q,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto c
}
t=Fn13286(m,d,p,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:g=32
h=f-g
if h!=0{b=b+g
f=h
goto e
}
goto b
goto b
}
func Fn10332(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,o,p,e,f,q,r,s int32
var g int32
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-8))
if e==0{goto e
}
r=Fn16102(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
g=3
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:f=0
Fn13876(m,f,8520852,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:g=2
goto g
}
func Fn10338(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,o,p,e,f,q,r,s int32
var g int32
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-8))
if e==0{goto e
}
r=Fn16089(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
g=3
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:f=0
Fn13876(m,f,8520852,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:g=2
goto g
}
func Fn10343(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,o,p,e,f,q,r,s int32
var g int32
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-8))
if e==0{goto e
}
r=Fn16090(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
g=3
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:f=0
Fn13876(m,f,8520852,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:g=2
goto g
}
func Fn10345(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,o,p,e,f,q,r,s int32
var g int32
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-8))
if e==0{goto e
}
r=Fn16106(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
g=3
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:f=0
Fn13876(m,f,8520852,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:g=2
goto g
}
func Fn10350(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,o,p,e,f,q,r,s int32
var g int32
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-8))
if e==0{goto e
}
r=Fn16097(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
g=3
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:f=0
Fn13876(m,f,8520852,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:g=2
goto g
}
func Fn10351(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,o,p,e,f,q,r,s int32
var g int32
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-8))
if e==0{goto e
}
r=Fn16092(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
g=3
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:f=0
Fn13876(m,f,8520852,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:g=2
goto g
}
func Fn10356(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,o,p,e,f,q,r,s int32
var g int32
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-8))
if e==0{goto e
}
r=Fn16091(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
g=3
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:f=0
Fn13876(m,f,8520852,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:g=2
goto g
}
func Fn10359(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,o,p,e,f,q,r,s int32
var g int32
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-8))
if e==0{goto e
}
r=Fn16094(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
g=3
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:f=0
Fn13876(m,f,8520852,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:g=2
goto g
}
func Fn10362(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,o,p,e,f,q,r,s int32
var g int32
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-8))
if e==0{goto e
}
r=Fn16095(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
g=3
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:f=0
Fn13876(m,f,8520852,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:g=2
goto g
}
func Fn10365(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,o,p,e,f,q,r,s int32
var g int32
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-8))
if e==0{goto e
}
r=Fn16096(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
g=3
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:f=0
Fn13876(m,f,8520852,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:g=2
goto g
}
func Fn10401(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,c,l,n,o,p,q,d,r,s int32
var e,t int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
h=Fn11538(m,g,9237720,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(b)+8)
c=Fn10399(m,j,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{goto b
}
n= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(n-52))
p=Fn13309(m,o,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto c
}
d=3
d: *_i32(a,uint32(l1)+8)=d
r=int32(*_u8(a,uint32(c)+4))
if r&64!=0{goto b
}
s= *_i32(a,uint32(c))
e=s-1
*_i32(a,uint32(c))=e
if e!=0{goto b
}
Fn11415(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+16
return
a:return
c:d=2
goto d
}
func Fn10429(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,c,g,h,i,j,d,k,b int32
if l2!=0{goto c
}
d:c=1
switch l1{case 0:b=c
goto a
case 1:goto e
default:}
if l0==0{goto b
}
f:h=Fn37990(m,9260975,l0)
a=m.M
if h==0{b=c
goto a
}
i=Fn37990(m,8794228,l0)
a=m.M
if i==0{b=c
goto a
}
j=Fn37990(m,8793884,l0)
a=m.M
if j==0{b=c
goto a
}
b:return 0
a:return b
g:d= *_i32(a,uint32(l2)+8)
if d==0{goto b
}
k=Fn37990(m,8793269,d)
a=m.M
if k!=0{goto b
}
b=1
goto a
c:e= *_i32(a,uint32(l2)+24)
if e!=0{goto b
}
f= *_i32(a,uint32(l2)+20)
if f==0{goto g
}
goto d
e:g=int32(*_u8(a,uint32(l0)))
if g!=126{goto f
}
b=c
goto a
}
func Fn10556(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,b,i,c,j,k,l,n,o,p,d,q,r,s int32
var t,u,v,e,w int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(b)+76)
c=0
j= *_i32(a,uint32(l0)+136)
k= *_i32(a,uint32(l0)+88)
l= *_i32(a,uint32(l0)+788)
n= *_i32(a,uint32(l0)+864)
o= *_i32(a,uint32(n)+180)
p= *_i32(a,uint32(b)+72)
d=m.T0[p].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b,13,c,c,c,l0+700,j,k,l,o,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=0{goto c
}
r= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(l0)+136)
t= *_i32(a,uint32(l0)+88)
u=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,r,5,0,13,1,s,t,l0+128)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=u
d:w=m.G0
m.G0=w+32
return e
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:e=d
goto d
}
func Fn10569(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var f int64
var g,b,c,h,i,j,k,l,n,o,d,p,q,r,s,t int32
var u,e int32
f=l1
g=m.G0
b=g-16
m.G0=b
c= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(c)+76)
i= *_i32(a,uint32(c)+72)
*_u32(a,uint32(b)+12)=uint32(f)
j= *_i32(a,uint32(l0)+136)
k= *_i32(a,uint32(l0)+88)
l= *_i32(a,uint32(l0)+788)
n= *_i32(a,uint32(l0)+864)
o= *_i32(a,uint32(n)+180)
d=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,c,26,b+12,4,0,l0+700,j,k,l,o,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d==0{goto b
}
e=d
c:m.G0=b+16
return e
a:return 0
b:q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+136)
s= *_i32(a,uint32(l0)+88)
t=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,q,4,0,26,1,r,s,l0+128)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=t
goto c
}
func Fn10694(m*base.Module,l0 int32){a:=m.M
var f,b,c,d,g,h,i,j,k,e,l int32
_,_=h,j
f=m.G0
b=f-32
m.G0=b
if l0!=0{goto a
}
b:j=28085976
k= *(*int32)(unsafe.Add(a,_consts[83]))
*(*int32)(unsafe.Add(a,_consts[83]))=k+1
c:m.G0=b+32
return
d: *_i32(a,uint32(b)+8)=d
e=2
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=c
Fn10898(m,0,e,9096639,b)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
goto c
a:c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0))
if d!=2{goto d
}
g=Fn37997(m,c)
a=m.M
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=l0
h=Fn13293(m,28085920,c,g,b+16)
a=m.M
i=m.ExcPending
if i==0{goto b
}
e:return
}
func Fn10729(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,c,e,d,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,b,x int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
c=1
if l0==0{b=c
goto a
}
e= *_i32(a,uint32(l0))
if e==0{b=c
goto a
}
d= *_i32(a,uint32(e))
if d==0{b=c
goto a
}
i= *_i32(a,uint32(e)+28)
if i==0{b=c
goto a
}
j= *_i32(a,uint32(d)+704)
k= *_i32(a,uint32(j))
l=m.T0[k].(func(*base.Module,int32)int32)(m,d+700)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l!=5{b=c
goto a
}
o= *_i32(a,uint32(d)+88)
p=int32(*_u8(a,uint32(o)+4))
if p&8==0{b=c
goto a
}
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(q)+164)
m.T0[r].(func(*base.Module,int32))(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t)+152)
v=m.T0[u].(func(*base.Module,int32,int32)int32)(m,l0,1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=v
a:x=m.G0
m.G0=x+32
return b
c:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn10850(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,h,i,c,j,k,d,l,n,o int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+36)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+568)
if c!=0{goto e
}
f: *_i32(a,uint32(l0)+572)=0
d= *_i32(a,uint32(l0)+576)
if d!=0{goto g
}
h: *_i32(a,uint32(l0)+580)=0
o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
c:h= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l0)+36)=0
goto d
}
a:return
e:j= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[j].(func(*base.Module,int32))(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+568)=0
goto f
g:l= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[l].(func(*base.Module,int32))(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+576)=0
goto h
}
func Fn11028(m*base.Module,l0 int32){a:=m.M
var f,c,g,h,i,b,j,k,d,l,e,n int32
f=m.G0
c=f-16
m.G0=c
g=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if g==0{goto c
}
d: *_i32(a,uint32(c)+12)=l0
b=Fn13851(m,0,8635152,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn11025(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d= *_i32(a,uint32(b)+4)
if d&64!=0{goto b
}
l= *_i32(a,uint32(b))
e=l-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
if d&128!=0{goto e
}
Fn11415(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:m.G0=c+16
return
c:h= *(*int32)(unsafe.Add(a,_consts[86]))
*(*int32)(unsafe.Add(a,_consts[87]))=0
*(*int32)(unsafe.Add(a,_consts[88]))=h
i=1
*(*uint8)(unsafe.Add(a,_consts[85]))=uint8(i)
goto d
a:return
e:Fn38023(m,b)
a=m.M
goto b
}
func Fn11121(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,i,b,j,g,k,l,c,d,h,n int32
e=int32(*_u16(a,uint32(l0)+80))
if e&1==0{goto c
}
b=Fn11413(m,28)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i64(a,uint32(b))=0
if l4!=0{c=b
goto b
}
g=Fn11413(m,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+12)=g
if l2!=0{goto d
}
e:l=1
*_u8(a,uint32(b)+20)=uint8(l)
*_i32(a,uint32(b)+16)=l2
d=b
f:h=1
*_i32(a,uint32(d)+24)=h
*_i32(a,uint32(d)+8)=0
n=e&h
*_u8(a,uint32(d)+21)=uint8(n)
return d
b: *_i32(a,uint32(c)+16)=l2
*_i32(a,uint32(c)+12)=l1
*_u8(a,uint32(c)+20)=uint8(base.B2i32(l3!=0))
d=c
goto f
c:f=Fn11437(m)
a=m.M
i=m.ExcPending
if i==0{*_i64(a,uint32(f))=0
c=f
goto b
}
a:return 0
d:base.MemoryCopy(m,g,l1,l2)
goto e
}
func Fn11272(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var f,c,g,b,h,d,i,j,k,l,n,e,o,p int32
var q,r int64
_=j
f=m.G0
c=f-16
m.G0=c
g= *_i32(a,uint32(l0)+4)
b=Fn11438(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+16)=13
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
d=0
*_u8(a,uint32(b)+33)=uint8(d)
q= *(*int64)(unsafe.Add(a,_consts[89]))
*_i64(a,uint32(b)+20)=q
r= *(*int64)(unsafe.Add(a,_consts[90]))
*_i64(a,uint32(b)+25)=r
i= *_i32(a,uint32(g)+8)
j=Fn12025(m,i,b,c,d,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{goto b
}
n= *_i32(a,uint32(b))
e=n-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:Fn13803(m,c)
a=m.M
p=m.ExcPending
if p==0{m.G0=c+16
return 0
}
a:return 0
}
func Fn11387(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,v,w,x,g,y,e,k,z,A,h,B,l,c,C int32
var D,E,F,G,H,n,d,o,p,I,i,q,J,K,b,r int32
var f,L,s,N,j int32
t=int32(*_u8(a,uint32(l2)+25))
switch t{case 0:goto f
case 1:goto g
default:}
a:j=0
d:return j
f:f= *_i32(a,uint32(l1)+12)
if f==0{goto a
}
L=int32(*_u8(a,uint32(l1)+6))
if L&16!=0{goto a
}
s= *_i32(a,uint32(f)+16)
if s&2!=0{goto a
}
N= *_i32(a,uint32(l2)+4)
switch N&15-1{case 0:j=f
goto d
default:goto a
case 2:goto h
}
g:u=int32(*_u8(a,uint32(l1)+7))
if u&2!=0{goto i
}
w= *_i32(a,uint32(l1)+124)
x= *_i32(a,uint32(l2)+4)
g=w+x<<4
j:y=int32(*_u8(a,uint32(g)+8))
if y!=6{goto a
}
e= *_i32(a,uint32(g)+16)
if l0==0{goto e
}
k=Fn13325(m,l0+216,e)
a=m.M
if k==0{goto e
}
z= *_i32(a,uint32(k))
r=z
k:return r
i:v= *_i32(a,uint32(l2)+4)
g=v
goto j
e:A= *(*int32)(unsafe.Add(a,_consts[91]))
h=Fn13325(m,A,e)
a=m.M
if h==0{goto c
}
if l1!=0{goto l
}
l=0
m:c= *_i32(a,uint32(h))
C=int32(*_u8(a,uint32(c)+17))
if C&4!=0{goto n
}
o:H=int32(*_u8(a,uint32(c)))
if H!=2{b=c
goto b
}
n= *_i32(a,uint32(c)+360)
if n==0{goto c
}
if n==l{b=c
goto b
}
c:d=0
if l1==d{b=d
goto b
}
o= *_i32(a,uint32(l1)+12)
if o==0{b=d
goto b
}
p= *_i32(a,uint32(o)+4)
I= *_i32(a,uint32(p)+16)
i= *_i32(a,uint32(e)+16)
if I!=i{b=d
goto b
}
q=20
J=Fn13678(m,p+q,i,e+q,i)
a=m.M
if J!=0{b=d
goto b
}
K= *_i32(a,uint32(l1)+12)
b=K
b:r=b
goto k
l:B= *_i32(a,uint32(l1)+104)
l=B
goto m
n:D=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if D&16!=0{goto c
}
E= *(*int32)(unsafe.Add(a,_consts[93]))
F= *(*int32)(unsafe.Add(a,_consts[94]))
G= *_i32(a,uint32(F)+16)
if uint32((h-G)>>5)<uint32(E){b=c
goto b
}
goto o
h:if s&32!=0{j=f
goto d
}
goto a
goto a
}
func Fn11456(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,e,n,o,p,c,g,f,h,i,j,k,q,r,s int32
var t,u,v,w,d int32
_=u
l=m.G0
b=l-16
m.G0=b
e= *_i32(a,uint32(l0)+4)
if e!=0{goto b
}
c=Fn38027(m,2097152,l1)
a=m.M
if c==0{goto c
}
if l1!=0{goto d
}
e:w=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if w==0{d=c
goto a
}
d=c
a:m.G0=b+16
return d
b:n= *_i32(a,uint32(e))
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,e,l1,2097152)
a=m.M
p=m.ExcPending
if p==0{d=o
goto a
}
f:return 0
c:g=0
f= *(*int32)(unsafe.Add(a,_consts[39]))
h= *(*int32)(unsafe.Add(a,_consts[40]))
if h==g{goto g
}
j=h
h:if uint32(f)<=76{goto i
}
k=0
j:q=int32(*_u16(a,uint32(k<<1)+uint32(_consts[41])))
r= *_i32(a,uint32(j)+20)
s=Fn37851(m,q+26781896,r)
a=m.M
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=f
t= *(*int32)(unsafe.Add(a,_consts[95]))
u=Fn37939(m,t,9739317,b)
a=m.M
v=m.ExcPending
if v!=0{goto f
}
d=g
goto a
g:i=28255024
*(*int32)(unsafe.Add(a,_consts[40]))=i
j=i
goto h
i:k=f
goto j
d:base.MemoryFill(m,c,int32(0),l1)
goto e
}
func Fn11612(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,i,b,j,c,k,l,n,o,d int32
var p,q int64
e=Fn12091(m,l0,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e==0{goto c
}
h=int32(*_u8(a,uint32(l0)+17))
if h!=0{goto d
}
q= *_i64(a,uint32(l1))
o= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+16)=o
*_i64(a,uint32(l0)+8)=q
b:d=0
e:return d
a:return 0
c:Fn13803(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return-1
d:i= *_i32(a,uint32(l1))
p= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l0)+12)=p
b= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=i
j= *_i32(a,uint32(b))
c=j-1
*_i32(a,uint32(b))=c
if c==0{goto f
}
l= *_i32(a,uint32(b)+4)
if l&-1008!=0{d=0
goto e
}
Fn13207(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
f:Fn13802(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn11655(m*base.Module,l0 int32)int32{a:=m.M
var j,c,g,e,h,i,f,b,k,d,l,n int32
j=l0
c= *(*int32)(unsafe.Add(a,_consts[97]))
g= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c))
if 8<=uint32(g-e){goto a
}
h=24
i=g-c
if uint32(i)<=uint32(h){goto b
}
f=i
c:b=Fn11462(m,f)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
*_i32(a,uint32(b)+8)=c
*(*int32)(unsafe.Add(a,_consts[97]))=b
*_i32(a,uint32(b)+4)=b+f
*_i32(a,uint32(b))=b+24
d=b+16
e:l=0
*_u16(a,uint32(d)+2)=uint16(l)
*_u16(a,uint32(d))=uint16(j)
n= *(*int32)(unsafe.Add(a,_consts[98]))
*_i32(a,uint32(d)+4)=n
return d
a: *_i32(a,uint32(c))=e+8
d=e
goto e
b:f=h
goto c
d:return 0
}
func Fn11687(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,o,f,b,c,g,d,p,e,q,r,h,s,i,j,k int32
var l,t,u int32
_=q
n=int32(*_u16(a,uint32(l1)))
if n!=64{goto a
}
o=int32(*_u8(a,uint32(l1)+16))
if o!=6{goto a
}
f= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(f)+16)
c= *_i32(a,uint32(l0))
if c!=0{goto c
}
e=b
d:q=Fn13743(m,l0,e,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
h= *_i32(a,uint32(l0))
s= *_i32(a,uint32(h)+16)
i=h
j=e
k=s
e:if b!=0{goto f
}
g:t= *_i32(a,uint32(l0))
*_i32(a,uint32(t)+16)=j
return
a:Fn11674(m,l0,l1,l2,l3)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
c:g= *_i32(a,uint32(c)+16)
d=g+b
p= *_i32(a,uint32(l0)+4)
if uint32(d)<uint32(p){i=c
j=d
k=g
goto e
}
e=d
goto d
b:return
f:l=20
base.MemoryCopy(m,i+k+l,f+l,b)
goto g
}
func Fn11765(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,d,l,c,e,n,b,o,p,q,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto c
}
j=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=j
d= *(*int32)(unsafe.Add(a,_consts[99]))
if d!=0{goto d
}
e:return
c:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
d:l= *(*int32)(unsafe.Add(a,_consts[100]))
c=l+24
e=d<<5
f:n=int32(*_u8(a,uint32(c-16)))
if n==0{goto b
}
b= *_i32(a,uint32(c))
if b==0{goto b
}
o=int32(*_u8(a,uint32(b)+4))
if o&64==0{goto g
}
h:Fn11570(m,l1,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:f=32
g=e-f
if g!=0{c=c+f
e=g
goto f
}
goto e
g:p= *_i32(a,uint32(b))
*_i32(a,uint32(b))=p+1
goto h
}
func Fn11830(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,b,l,n,f,o,p,g,z,q,h,r,d,e,s,A int32
var B,t,i,u,j,k,c,C,D,v,E,F,w,G,H int32
var x,I,J int64
y=m.G0
b=y-32
m.G0=b
l=1
n=l2&l
if n!=0{goto f
}
f=l
g:if n!=0{goto h
}
o=28089364
i:p= *_i32(a,uint32(o))
g= *_i32(a,uint32(p)+16)
z= *_i32(a,uint32(p)+12)
x= *_i64(a,uint32(l0)+8)
q= *_i32(a,uint32(g+(z|base.I32_wrap_i64(x))<<2))
if q== -1{goto j
}
h=q+g
r= *_i32(a,uint32(h)+24)
if r==l0{j=h
goto b
}
d=h
e=r
k:I= *_i64(a,uint32(d)+16)
if I!=x{goto a
}
if e==0{goto a
}
s= *_i32(a,uint32(e)+16)
A= *_i32(a,uint32(l0)+16)
if s!=A{goto a
}
B=Fn37983(m,e+20,l0+20,s)
a=m.M
if B==0{j=d
goto b
}
a:t= *_i32(a,uint32(d)+12)
if t== -1{goto l
}
i=t+g
u= *_i32(a,uint32(i)+24)
if u!=l0{d=i
e=u
goto k
}
j=i
b:k=j
c:c= *_i32(a,uint32(k))
C=int32(*_u8(a,uint32(c)))
if C!=2{goto d
}
D= *_i32(a,uint32(c)+64)
if D==0{goto d
}
if l1!=0{goto m
}
v=c
n:E= *_i32(a,uint32(v)+8)
J= *_i64(a,uint32(c)+104)
*_i64(a,uint32(b)+20)=J
*_i32(a,uint32(b)+16)=E
Fn13872(m,f,9534568,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto e
}
base.Wasm_trap_unreachable()
for{}
f:f=64
goto g
d:if l1!=0{goto o
}
w=c
p:G= *_i32(a,uint32(w)+8)
*_i32(a,uint32(b))=G
Fn13872(m,f,9557483,b)
a=m.M
H=m.ExcPending
if H!=0{goto e
}
base.Wasm_trap_unreachable()
for{}
h:o=28088600
goto i
j:k=0
goto c
l:k=0
goto c
m:v=l1
goto n
e:return
o:w=l1
goto p
}
func Fn11836(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,e,j,k,l,n,f,a,o,g,h,c,i int32
d=l1+l3
e=(d+30)& -8
if l4!=0{goto a
}
l=Fn11462(m,e)
b=m.M
n=m.ExcPending
if n!=0{goto b
}
f=22
a=l
c:o=0
*(*uint8)(unsafe.Add(b,uint32(a)+20))=uint8(o)
*(*int32)(unsafe.Add(b,uint32(a)+16))=d+2
*(*int64)(unsafe.Add(b,uint32(a)+8))=0
*(*int32)(unsafe.Add(b,uint32(a)+4))=f
g=1
*(*int32)(unsafe.Add(b,uint32(a)))=g
h=a+21
c=l1+g
if c!=0{goto d
}
e:i=l3+1
if i!=0{goto f
}
g:return a
a:j=Fn11413(m,e)
b=m.M
k=m.ExcPending
if k==0{f=150
a=j
goto c
}
b:return 0
d:base.MemoryCopy(m,h,l0,c)
goto e
f:base.MemoryCopy(m,c+h,l2,i)
goto g
}
func Fn11942(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,D,s,i,t,j,k,E,u,F,c,l,G,b,H,v int32
var n,I,w,o,x,e,f,y,J,K,z,p,A,q,g,L int32
var B,N,h int32
var O,P,Q,C,R,S,r,T int64
_=R
d=0
if l1!=24{h=d
goto a
}
D= *(*int32)(unsafe.Add(a,_consts[0]))
if D==0{h=d
goto a
}
O= *_i64(a,uint32(l0))
P= *_i64(a,uint32(l0+8))
Q= *_i64(a,uint32(l0+16))
if O^5497013113154920287|(P^6869199174917640773)|(Q^6872304213117257295)!=0{h=d
goto a
}
s= *(*int32)(unsafe.Add(a,_consts[101]))
if s!=0{c=s
goto b
}
i=0
t= *(*int32)(unsafe.Add(a,_consts[0]))
if t==i{c=i
goto b
}
j=t
g:k= *_i32(a,uint32(j)+12)
if k!=0{goto h
}
i:u= *_i32(a,uint32(j)+32)
if u!=0{j=u
goto g
}
c=i
b:if c!=0{goto j
}
l=9160371
k:G=Fn37997(m,l)
a=m.M
b=Fn11836(m,23689008,24,l,G,0)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
v= *(*int32)(unsafe.Add(a,_consts[102]))
C= *_i64(a,uint32(b)+8)
if C==0{goto l
}
r=C
m:n= *_i32(a,uint32(v)+16)
I= *_i32(a,uint32(v)+12)
w= *_i32(a,uint32(n+(I|base.I32_wrap_i64(r))<<2))
if w== -1{goto n
}
o=w+n
x= *_i32(a,uint32(o)+24)
if x==b{q=o
goto e
}
e=o
f=x
o:T= *_i64(a,uint32(e)+16)
if T!=r{goto c
}
if f==0{goto c
}
y= *_i32(a,uint32(f)+16)
J= *_i32(a,uint32(b)+16)
if y!=J{goto c
}
K=Fn37983(m,f+20,b+20,y)
a=m.M
if K==0{q=e
goto e
}
c:z= *_i32(a,uint32(e)+12)
if z== -1{goto p
}
p=z+n
A= *_i32(a,uint32(p)+24)
if A!=b{e=p
f=A
goto o
}
q=p
e:g=q
f:if g!=0{goto q
}
B=d
r:Fn11415(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
h=B
a:return h
s:F= *_i32(a,uint32(k)+104)
c=F
goto b
h:E=int32(*_u8(a,uint32(k)))
if E!=1{goto s
}
goto i
j:l=c+20
goto k
d:return 0
l:R=Fn13772(m,b)
a=m.M
S= *_i64(a,uint32(b)+8)
r=S
goto m
n:g=0
goto f
p:g=0
goto f
q:L= *_i32(a,uint32(g))
B=L
goto r
}
func Fn12096(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,h,f,n,o,b,g,i,j,p,q,c,d,k,l int32
e= *_i32(a,uint32(l0))
if e!=0{goto b
}
l=l1
c: *_i32(a,uint32(l0))=l
return
b:h=1
if e&h==0{goto d
}
b=e& -2
g= *_i32(a,uint32(b)+4)
i= *_i32(a,uint32(b))
if g!=i{c=b
d=i
goto a
}
*_i32(a,uint32(b)+4)=g<<1
j=Fn11463(m,b,g<<3+8)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
q= *_i32(a,uint32(j))
c=j
d=q
a:k=1
*_i32(a,uint32(c))=d+k
*_i32(a,uint32(c+d<<2)+8)=l1
l=c|k
goto c
d:f=Fn11436(m)
a=m.M
n=m.ExcPending
if n==0{*_i64(a,uint32(f))=17179869185
o= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+8)=o
c=f
d=h
goto a
}
e:return
}
func Fn12144(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,j,c,k,l,n,o,p,d,q,r int32
var e,f,g,s,t,h int64
i= *_i32(a,uint32(l1)+8)
b=l0+i
j= *_i32(a,uint32(l1)+4)
c=l0+j
k= *_i32(a,uint32(c)+8)
if k!=4{goto a
}
l= *_i32(a,uint32(b)+8)
if l!=4{goto a
}
n= *_i32(a,uint32(l1)+12)
e= *_i64(a,uint32(b))
f=1
g=e+f
if uint64(g)<=uint64(f){goto b
}
s= *_i64(a,uint32(c))
t=base.I64_rem_s(s,e)
h=t
c:d=l0+n
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=h
return l1+28
a:q=Fn12140(m,l0,l1,c,b)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
return q
b:if base.I32_wrap_i64(g)-1!=0{h=0
goto c
}
o=Fn12142(m,l0,l1)
a=m.M
p=m.ExcPending
if p==0{return o
}
d:return 0
}
func Fn12339(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,b,c,g,d,h,i,e,j,k,l,n,o,p,q,r int32
var s,t int32
var u int64
_,_=h,k
f=m.G0
b=f-16
m.G0=b
c= *_i32(a,uint32(l2)+16)
if c!=8{goto b
}
g=int32(*_u8(a,uint32(l0)+16))
if g!=6{goto b
}
d=l0+8
h=Fn13677(m,d,d,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c:m.G0=b+16
return
b:e=l0+8
j= *_i32(a,uint32(c<<2)+uint32(_consts[103]))
k=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,b,e,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l3)+12)
o= *_i32(a,uint32(n)+4)
p=Fn12091(m,l0,b,int32(uint32(o)>>31))
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
Fn13803(m,b)
a=m.M
t=m.ExcPending
if t==0{goto c
}
a:return
d:Fn13803(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+16)=s
u= *_i64(a,uint32(b))
*_i64(a,uint32(l0)+8)=u
goto c
}
func Fn12644(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,b,l,d,n,e,o,p,q,c,r,f,s int32
var g,t,u,v int32
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+4)
i= *_i32(a,uint32(l1)+8)
Fn12640(m,l0+h,l0+i,2,l1,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l1)+8)
b=l0+k
l=int32(*_u8(a,uint32(b)+9))
if l==0{goto b
}
d= *_i32(a,uint32(b))
n= *_i32(a,uint32(d))
e=n-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
o= *_i32(a,uint32(b))
Fn13802(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:q= *_i32(a,uint32(l1)+4)
c=l0+q
r=int32(*_u8(a,uint32(c)+9))
if r==0{goto c
}
f= *_i32(a,uint32(c))
s= *_i32(a,uint32(f))
g=s-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
t= *_i32(a,uint32(c))
Fn13802(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:v= *_i32(a,uint32(l0))
return v+28
a:return 0
}
func Fn12798(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,j,b,e,f,c,g,k,h,l,n,o,p,q,i,r int32
var s int64
d= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l1)+12)
b=d+j
e= *_i32(a,uint32(l1)+8)
f=e-1
c= *_i32(a,uint32(d)+12)
g= *_i32(a,uint32(c)+20)
if uint32(g)<=uint32(f){goto b
}
h=f
c:l= *_i32(a,uint32(c)+28)
n=int32(*_u8(a,uint32(l+h*20)+11))
if n&2==0{goto a
}
o=Fn12794(m,l0,l1,e,b)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
return o
a:q= *_i32(a,uint32(l1)+4)
i=l0+q
s= *_i64(a,uint32(i))
r= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+8)=r
*_i64(a,uint32(b))=s
return l1+28
b:k=int32(*_u8(a,uint32(c)+5))
if k&64==0{goto a
}
h=g
goto c
d:return 0
}
func Fn12952(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,i,c,j,k,l,d,e,n,o,p,f int32
var q int64
_=k
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l1)+4)
b=l0+g
h=int32(*_u8(a,uint32(b)+8))
if 2<=uint32(h){goto a
}
f=l1+28
b:return f
a:q= *_i64(a,uint32(b))
i= *_i32(a,uint32(l1)+12)
c=l0+i
j= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=j
*_i64(a,uint32(c))=q
k=27830836
l= *(*int32)(unsafe.Add(a,_consts[104]))
d=l-1
*(*int32)(unsafe.Add(a,_consts[104]))=d
e= *_i32(a,uint32(l1)+8)
if d==0{goto c
}
d:n=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if n!=1{f=e
goto b
}
o=Fn12112(m,l0,e)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
return o
c: *(*int32)(unsafe.Add(a,_consts[104]))=65536
m.Gophper.Yield(m)
a=m.M
goto d
e:return 0
}
func Fn13027(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,c,b,i,j,e,k,f,l,g,n,o int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l0)+12)
h=m.G0
c=h-16
m.G0=c
b=Fn12011(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(d)+12)
*_i32(a,uint32(c))=b
if j!=0{goto c
}
e=8721985
d: *_i32(a,uint32(c)+4)=e
Fn13878(m,8708863,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f= *_i32(a,uint32(b)+4)
if f&64!=0{goto b
}
l= *_i32(a,uint32(b))
g=l-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
if f&128!=0{goto e
}
Fn11415(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:m.G0=c+16
o= *_i32(a,uint32(l0))
return o
a:return 0
c:e=9001613
goto d
e:Fn38023(m,b)
a=m.M
goto b
}
func Fn13030(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,b,h,i,j,k,l,n,c,o,p,q,r int32
_=l
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l1)+12)
b=l0+g
*_i32(a,uint32(b)+8)=1
h= *(*int32)(unsafe.Add(a,_consts[106]))
i= *_i32(a,uint32(l1)+16)
j= *_i32(a,uint32(h+i<<2))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=27830836
n= *(*int32)(unsafe.Add(a,_consts[104]))
c=n-1
*(*int32)(unsafe.Add(a,_consts[104]))=c
if c==0{goto d
}
e:o=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if o==1{goto f
}
b:q= *_i32(a,uint32(l0))
r=m.G0
m.G0=r+32
return q+28
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d: *(*int32)(unsafe.Add(a,_consts[104]))=65536
m.Gophper.Yield(m)
a=m.M
goto e
f:Fn12099(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn13426(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,b,g,h,c,i,d,j,e,k int32
var l int64
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0))
l=Fn13419(m,l1,0,b+12)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
*_i32(a,uint32(b))=g
*_i32(a,uint32(b)+4)=c
Fn13870(m,2,9204944,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
d= *_i32(a,uint32(c)+4)
if d&64!=0{goto a
}
j= *_i32(a,uint32(c))
e=j-1
*_i32(a,uint32(c))=e
if e!=0{goto a
}
if d&128!=0{goto c
}
Fn11415(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
a: *_i64(a,uint32(l2+l3))=l
m.G0=b+16
return 0
b:return 0
c:Fn38023(m,c)
a=m.M
goto a
}
func Fn13577(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,b,c,d,e,f,g,l,h,n,i,j,o int32
k=m.G0
b=k-32
m.G0=b
c= *_i32(a,uint32(l0)+4)
if c&4!=0{d=8891405
}else{d=9037322
}
if c&1!=0{e=9114399
}else{e=d
}
f=9844351
g= *_i32(a,uint32(l0)+12)
if g!=0{l= *_i32(a,uint32(g)+4)
h=l+20
}else{h=f
}
if l2!=0{n= *_i32(a,uint32(l2)+4)
i=9606436
j=n+20
}else{i=8925341
j=f
}
*_i32(a,uint32(b+16))=j
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=e
Fn13876(m,0,8606651,b)
a=m.M
o=m.ExcPending
if o!=0{return
}
m.G0=b+32
return
}
func Fn13657(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,g,b,h,e,i,j,k,l,f,n,c,o,p int32
d= *_i32(a,uint32(l1))
if l0==l1{goto c
}
f=Fn13279(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=f
c=f
b:o= *_i32(a,uint32(l2))
Fn13324(m,c,o,1836,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d:return
c:g= *_i32(a,uint32(l2))
if d==g{goto d
}
b= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b))
if uint32(h)<2{goto e
}
e=Fn13279(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=e
j=int32(*_u8(a,uint32(b)+4))
if j&64!=0{c=e
goto b
}
k= *_i32(a,uint32(b))
*_i32(a,uint32(b))=k-1
l= *_i32(a,uint32(l0))
c=l
goto b
e:c=b
goto b
a:return
}
func Fn13715(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,h,p,i,q,j,f,k,g,l,n,o int32
if l0==l2{goto b
}
if uint32(l1)<uint32(l3){goto c
}
b=l3
d:if uint32(l4)<uint32(b){goto e
}
c=b
f:if c==0{goto a
}
d=l0
e=l2
h=c
g:p=int32(*_u8(a,uint32(d)))
i=int32(*_u8(a,uint32(p)+uint32(_consts[107])))
q=int32(*_u8(a,uint32(e)))
j=int32(*_u8(a,uint32(q)+uint32(_consts[107])))
if i==j{goto h
}
return i-j
b:return 0
a:if uint32(l4)<uint32(l3){goto i
}
g=l3
j:if uint32(l1)<uint32(g){goto k
}
l=1
l:if uint32(l4)<uint32(l1){goto m
}
n=l1
n:if n!=g{goto o
}
o=0
p:return o
c:b=l1
goto d
e:c=l4
goto f
h:f=1
k=h-f
if k!=0{d=d+f
e=e+f
h=k
goto g
}
goto a
i:g=l4
goto j
k:l= -1
goto l
m:n=l4
goto n
o:o=l
goto p
}
func Fn13744(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,f,d,b,h,g,i int32
c=(l1+4116)&-4096-21
e= *_i32(a,uint32(l0))
if e==0{goto b
}
g=Fn11468(m,e,1,c,21)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if g!=0{*_i32(a,uint32(l0))=g
*_i32(a,uint32(l0)+4)=c
return
}
c:return
d: *_i32(a,uint32(l0))=b
goto c
b:f=235
if uint32(l1)<=uint32(f){goto e
}
d=c
f:b=Fn11413(m,(d+28)&-256)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(l0))=b
return
e:d=f
goto f
a:return
}
func Fn13803(m*base.Module,l0 int32){a:=m.M
var h,i,j,k,b,l,d,c,n,o,p,e,q,f,g,r int32
var s int32
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
k=int32(*_u8(a,uint32(l0)+9))
if k==0{goto a
}
b= *_i32(a,uint32(l0))
l= *_i32(a,uint32(b))
d=l-1
*_i32(a,uint32(b))=d
c= *_i32(a,uint32(b)+4)
if d==0{goto c
}
if c==26{goto d
}
f=b
g=c
e:if g&-1008!=0{goto a
}
Fn13207(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto f
}
a:s=m.G0
m.G0=s+32
return
b:base.Wasm_trap_unreachable()
for{}
c:n= *_i32(a,uint32(c&15<<2)+uint32(_consts[108]))
m.T0[n].(func(*base.Module,int32))(m,b)
a=m.M
o=m.ExcPending
if o==0{goto a
}
f:return
d:p=int32(*_u8(a,uint32(b)+17))
if p&2==0{goto a
}
e= *_i32(a,uint32(b)+8)
q= *_i32(a,uint32(e)+4)
f=e
g=q
goto e
}
func Fn13849(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,b,d,l,n,e,o,f,g,p,h,q,r,c int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
b=k-16
m.G0=b
d=0
*_i32(a,uint32(b)+8)=d
*_i64(a,uint32(b))=0
if l0==d{c=0
goto a
}
l= *(*int32)(unsafe.Add(a,_consts[109]))
m.T0[l].(func(*base.Module,int32,int32,int32))(m,b,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
e= *_i32(a,uint32(b))
if e==0{goto c
}
o= *_i32(a,uint32(b)+4)
f=0
*_u8(a,uint32(e+o))=uint8(f)
g= *_i32(a,uint32(b))
if g==f{goto c
}
*_i32(a,uint32(l0))=g
p= *_i32(a,uint32(b)+4)
c=p
a:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
b:return 0
c:h=0
q=Fn11472(m,9844351,h)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(l0))=q
c=h
goto a
}
func Fn13967(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,l,n,o,p,d,b,e,v,w,x,f,g,h,q,r int32
var s,i,t,j,y,u,z,A,k int32
c=0
l=l0+8268
if l4==c{goto d
}
z=Fn37997(m,l4)
a=m.M
A=Fn13962(m,l,l3,l1,l2,l4,z)
a=m.M
k=A
b:return k
d:n=l+l3&127<<2
o= *_i32(a,uint32(n))
if o==0{k=c
goto b
}
d=n
e=o
p=d
b=e
e:v= *_i32(a,uint32(b))
if v!=l3{goto a
}
w= *_i32(a,uint32(b)+4)
if w!=l2{goto a
}
x= *_i32(a,uint32(b)+8)
f=0
if l2==f{j=f
goto c
}
g=x
h=l1
q=l2
f:r=int32(*_u8(a,uint32(g)))
s=int32(*_u8(a,uint32(h)))
if r==s{goto g
}
j=r-s
c:if j!=0{goto a
}
*_i64(a,uint32(b)+12)=0
y= *_i32(a,uint32(b)+20)
*_i32(a,uint32(p))=y
return 0
h:k=c
goto b
a:u= *_i32(a,uint32(b)+20)
if u!=0{d=b+20
e=u
p=d
b=e
goto e
}
goto h
g:i=1
t=q-i
if t!=0{g=g+i
h=h+i
q=t
goto f
}
j=f
goto c
}
func Fn14075(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,k,l,d,e,n,f,g,c,h int32
var i int64
if l1<0{goto a
}
b= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+4)
if b!=j{goto b
}
l= *_i32(a,uint32(l0)+8)
if b!=0{goto c
}
d=8
d:e=Fn38025(m,l,d*24)
a=m.M
if e==0{goto e
}
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(l0)+8)=e
n= *_i32(a,uint32(l0))
f=n
g=e
f: *_i32(a,uint32(l0))=f+1
c=g+f*24
i=0
*_i64(a,uint32(c)+8)=i
*_i32(a,uint32(c)+4)=l1
h=0
*_i32(a,uint32(c))=h
*_i64(a,uint32(c)+16)=i
return h
a:return 8
b:k= *_i32(a,uint32(l0)+8)
f=b
g=k
goto f
c:d=b<<1
goto d
e:return 48
}
func Fn14078(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,a,c,g,h,i,d int32
var e int64
f=m.G0
a=f-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+28))=0
e=0
*(*int64)(unsafe.Add(b,uint32(a)+16))=e
*(*int64)(unsafe.Add(b,uint32(a)+8))=e
*(*int64)(unsafe.Add(b,uint32(a)))=e
b:c=m.Gophper.Proc_wait(m,l0,l2&1,a+28,a)
b=m.M
if c== -27{goto c
}
if 0<=c{goto d
}
e: *(*int32)(unsafe.Add(b,_consts[39]))=0-c
d= -1
a:m.G0=a+32
return d
d:if l1==0{d=c
goto a
}
if c==0{d=c
goto a
}
i= *(*int32)(unsafe.Add(b,uint32(a)+28))
*(*int32)(unsafe.Add(b,uint32(l1)))=i
d=c
goto a
c:g=Fn14117(m)
b=m.M
h=m.ExcPending
if h!=0{goto f
}
if g!=0{goto b
}
goto e
f:return 0
}
func Fn14159(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,d,g,h,i,j,e,k,c,l,n int32
var o,p,q,r,s,t int64
f=m.G0
b=f-32
m.G0=b
d=Fn31610(m,b+16,8)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d!=0{goto c
}
Fn14154(m,0,b+16,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b)+24)
if j==1{goto d
}
b:c=b+16
q= *_i64(a,uint32(l0)+8)
r= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l0)+8)=r
s= *_i64(a,uint32(l0))
t= *_i64(a,uint32(c))
*_i64(a,uint32(l0))=t
*_i64(a,uint32(c))=s
*_i64(a,uint32(c)+8)=q
Fn31597(m,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
m.G0=b+32
return
e:Fn14149(m,9722699)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
c:if d== -2{goto e
}
Fn14151(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:o= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=o
p= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=p
*_i32(a,uint32(b)+8)=0
e=b+16
Fn14156(m,e,e,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn14330(m*base.Module,l0 int32){a:=m.M
var h,i,j,b,t,k,u,v,l,w,n,x,o,p,d,y int32
var q,f,e,r,g,z,A,B,s int32
var c,C,D int64
_=A
h= *(*int32)(unsafe.Add(a,_consts[110]))
if uint32(l0)<uint32(h){goto e
}
f:return
e:i=h
g:j=i-1
*(*int32)(unsafe.Add(a,_consts[110]))=j
b= *(*int32)(unsafe.Add(a,_consts[111]))
if b==0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[112]))
c=int64(*_u32(a,uint32(t+j<<2)))
k=0
u=int32(*_u8(a,uint32(b)+8))
if u&4!=0{goto h
}
n= *_i32(a,uint32(b)+16)
x= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n+(x|base.I32_wrap_i64(c))<<2))
if o== -1{f=k
goto b
}
p=o
i:d=p+n
D= *_i64(a,uint32(d)+16)
if D!=c{goto c
}
y= *_i32(a,uint32(d)+24)
if y!=0{goto c
}
e=d
d:if e==0{goto a
}
r= *_i32(a,uint32(e))
g= *_i32(a,uint32(r)+16)
*_i32(a,uint32(r)+16)=g-base.B2i32(g!=0)
if 1<uint32(g){goto a
}
z= *(*int32)(unsafe.Add(a,_consts[111]))
A=Fn13312(m,z,c)
a=m.M
B=m.ExcPending
if B!=0{goto j
}
a:s= *(*int32)(unsafe.Add(a,_consts[110]))
if uint32(l0)<uint32(s){i=s
goto g
}
goto f
b:e=f
goto d
h:C=int64(*_u32(a,uint32(b)+20))
if uint64(c)<uint64(C){goto k
}
l:e=0
goto d
k:v= *_i32(a,uint32(b)+16)
l=v+base.I32_wrap_i64(c)<<4
w=int32(*_u8(a,uint32(l)+8))
if w!=0{f=l
goto b
}
goto l
m:f=k
goto b
c:q= *_i32(a,uint32(d)+12)
if q!= -1{p=q
goto i
}
goto m
j:return
}
func Fn14368(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,j,d,g,e,k,l,b,n,h,f,o,p,q,i int32
c=1
j= *_i32(a,uint32(l2))
d= *_i32(a,uint32(l0))
g=(j-d)<<(uint(c)%32)
if uint32(g)<=uint32(c){e=c
}else{e=g
}
if d!=0{k=Fn38025(m,d,e)
a=m.M
b=k
}else{l=Fn38022(m,e)
a=m.M
b=l
}
if b==0{return 0
}
n= *_i32(a,uint32(l2))
h= *_i32(a,uint32(l0))
f=n-h
if f!=0{base.MemoryFill(m,b+f,int32(0),f)
}else{}
o= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=b+(o-h)
p= *_i32(a,uint32(l2))
q= *_i32(a,uint32(l0))
i=1
*_i32(a,uint32(l2))=b+(p-q)<<(uint(i)%32)
*_i32(a,uint32(l0))=b
return i
}
func Fn14374(m*base.Module,l0 int32){a:=m.M
var h,c,d,e,f,g int32
var b int64
h= *_i32(a,uint32(l0))
switch h-4{case 0:goto d
default:case 14,15,17:goto e
case 16:goto f
}
b:b=0
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
return
c:Fn38023(m,g)
a=m.M
goto b
a:f= *_i32(a,uint32(l0)+8)
if f==0{goto b
}
g=f
goto c
e:e= *_i32(a,uint32(l0)+4)
if e==0{goto b
}
g=e
goto c
f:d= *_i32(a,uint32(l0)+4)
if d==0{goto a
}
Fn38023(m,d)
a=m.M
goto a
d:c= *_i32(a,uint32(l0)+4)
if c==0{goto a
}
Fn38023(m,c)
a=m.M
goto a
}
func Fn15084(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,i,j,e,k,l,n,f,o,p,g,h,q,c int32
d=0
if l1==d{c=d
goto a
}
b=Fn37997(m,l1)
a=m.M
if l0==0{goto b
}
i=int32(*_u8(a,uint32(l0)+20))
if i&7!=0{goto c
}
if b==0{c=d
goto a
}
j= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(l0)+8)
if uint32(j-e)<uint32(b){goto d
}
f=e
e:if b!=0{goto f
}
g:p= *_i32(a,uint32(l0)+8)
g=p+b
*_i32(a,uint32(l0)+8)=g
h=0
q= *_i32(a,uint32(l0))
*_u8(a,uint32(q+g))=uint8(h)
c=h
a:return c
b:return-1
c:return-1
d:k=Fn15076(m,l0,b)
a=m.M
l=m.ExcPending
if l!=0{goto h
}
if k<0{c= -1
goto a
}
n= *_i32(a,uint32(l0)+8)
f=n
goto e
h:return 0
f:o= *_i32(a,uint32(l0))
base.MemoryCopy(m,o+f,l1,b)
goto g
}
func Fn15259(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,i,d,b,e,f,g int32
if l0==0{return
}
h= *_i32(a,uint32(l0)+32)
if h!=0{if l0==0{}else{*_i32(a,uint32(l0)+288)=1
*_i32(a,uint32(l0)+360)=l1&74000869
c=l1&256
*_i32(a,uint32(l0)+208)=base.B2i32(int32(uint32(c)>>8)==0)
if c!=0{i= *_i32(a,uint32(l0))
*_i32(a,uint32(i)+72)=10349
}else{}
if l1&524288==0{}else{d= *_i32(a,uint32(l0)+296)
if d==0{}else{Fn15099(m,d,0)
a=m.M
}
}
*_i32(a,uint32(l0)+364)=0
}
return
}
b=1
*_i32(a,uint32(l0)+288)=l1&b
*_i32(a,uint32(l0)+360)=l1&133921791
e=int32(uint32(l1)>>(uint(b)%32))
*_i32(a,uint32(l0)+16)=e&b
*_i32(a,uint32(l0)+268)=int32(uint32(l1)>>7)&b
*_i32(a,uint32(l0)+104)=int32(uint32(l1)>>4)&b
f=8
*_i32(a,uint32(l0)+276)=e&6|int32(uint32(l1)>>24)&f
g=l1^ -1
*_i32(a,uint32(l0)+364)=int32(uint32(g)>>12)&b
*_i32(a,uint32(l0)+208)=int32(uint32(g)>>(uint(f)%32))&b
return
}
func Fn15274(m*base.Module,l0 int32,l1 int32){d:=m.M
var h,b,i,f,e,g,a,c,j int32
h=m.G0
b=h-16
m.G0=b
if l0!=0{goto e
}
f:m.G0=b+16
return
e:switch l1-1524{case 0:goto g
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto b
case 19:e=2
goto c
default:}
if l1!=1500{goto b
}
g:i= *(*int32)(unsafe.Add(d,uint32(l0)+104))
if i!=0{goto h
}
f=1
i:e=f
c:switch l1-1{case 0:goto j
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto k
case 3:goto l
case 4:goto m
case 5:g=8883099
goto n
case 6:goto o
case 7:goto p
case 8:goto q
case 17:goto r
case 18:goto s
case 19:goto t
case 20:goto u
case 22:goto v
case 23:goto w
case 24:goto x
case 31:goto y
case 32:goto z
case 33:goto A
case 35,36:goto B
case 37:goto C
case 38:goto D
case 42:goto E
case 43:goto F
case 45:goto G
case 47:goto H
case 48:goto I
case 49:goto J
case 50:goto K
case 51:goto L
case 53:goto M
case 54:goto N
case 55:goto O
case 56:goto P
case 58:goto Q
case 59:goto R
case 60:goto S
case 61:goto T
case 63:goto U
case 66:goto V
case 68:goto W
case 69:goto X
case 70:goto Y
case 72:goto Z
case 73:goto aa
case 74:goto ab
case 77:goto ac
case 78:goto ad
case 79:goto ae
case 80:goto af
case 81:goto ag
case 82:goto ah
case 83:goto ai
case 84:goto aj
case 85:goto ak
case 87:goto al
case 88:goto am
case 91:goto an
case 94:goto ao
case 95:goto ap
case 109:goto aq
case 113:goto ar
case 114:goto d
case 115:goto as
case 116:goto at
case 117:goto au
default:}
switch l1-1500{case 0:goto av
case 1:goto aw
case 2:goto ax
case 3:goto ay
case 4:goto az
case 5:goto aA
case 6:goto aB
case 7:goto aC
case 8:goto aD
case 9:goto aE
case 10:goto aF
case 11:goto aG
case 12:goto aH
case 13:goto aI
case 14:goto aJ
case 15:goto d
case 16:goto aK
case 17:goto aL
case 18:goto aM
case 19:goto aN
case 20:goto aO
case 21:goto aP
case 22:goto aQ
case 23:goto aR
case 24:goto aS
case 25:goto aT
case 26:goto aU
case 27:goto aV
case 28:goto aW
case 29:goto aX
case 30:goto aY
case 31:goto aZ
case 32:goto a0
case 33:goto a1
case 34:goto a2
case 35:goto a3
case 36:goto a4
case 37:goto a5
case 38:goto a6
case 39:goto a7
case 40:goto a8
case 41:goto a9
case 42:goto ba
case 43:goto bb
case 44:goto bc
case 45:goto bd
case 46:goto be
case 47:goto bf
case 48:goto bg
case 49:goto bh
case 50:goto bi
case 51:goto bj
case 52:goto bk
case 53:goto bl
case 54:goto bm
case 55:goto bn
case 56:goto bo
case 57:goto bp
default:}
k:g=8965022
n:a=g
a:c=0
*(*int32)(unsafe.Add(d,uint32(b)+4))=c
*(*int32)(unsafe.Add(d,uint32(b)))=a
Fn15275(m,l0,8,l1,e,c,c,c,c,9742251,b)
d=m.M
j=m.ExcPending
if j!=0{goto bq
}
goto f
b:e=3
goto c
h:f=2
goto i
bp:a=8787806
goto a
bo:a=8409473
goto a
bn:a=8901728
goto a
bm:a=8901802
goto a
bl:a=8806164
goto a
bk:a=9045684
goto a
bj:a=9039155
goto a
bi:a=8512433
goto a
bh:a=8647886
goto a
bg:a=8794115
goto a
bf:a=8452425
goto a
be:a=8647964
goto a
bd:a=8647644
goto a
bc:a=8645848
goto a
bb:a=8396465
goto a
ba:a=8807967
goto a
a9:a=8453898
goto a
a8:a=8546509
goto a
a7:a=8808976
goto a
a6:a=8778283
goto a
a5:a=8959337
goto a
a4:a=8925436
goto a
a3:a=9027454
goto a
a2:a=8545182
goto a
a1:a=8730351
goto a
a0:a=9032687
goto a
aZ:a=8394202
goto a
aY:a=8400999
goto a
aX:a=9035292
goto a
aW:a=8992767
goto a
aV:a=8994910
goto a
aU:a=8954023
goto a
aT:a=8645244
goto a
aS:a=8400506
goto a
aR:a=8992791
goto a
aQ:a=8778210
goto a
aP:a=8842196
goto a
aO:a=8825046
goto a
aN:a=8572677
goto a
aM:a=8592207
goto a
aL:a=8401125
goto a
aK:a=8644837
goto a
aJ:a=8796114
goto a
aI:a=8544986
goto a
aH:a=8959873
goto a
aG:a=8545393
goto a
aF:a=8533453
goto a
aE:a=8646801
goto a
aD:a=9074315
goto a
aC:a=8586881
goto a
aB:a=9065352
goto a
aA:a=8398486
goto a
az:a=8965354
goto a
ay:a=8638062
goto a
ax:a=8953029
goto a
aw:a=9067831
goto a
av:a=8649245
goto a
q:a=8661031
goto a
y:a=8857146
goto a
at:a=8396496
goto a
as:a=8597662
goto a
d:a=8487519
goto a
ar:a=9074777
goto a
af:a=8856671
goto a
aq:a=8842295
goto a
ap:a=8741849
goto a
ak:a=8807405
goto a
aj:a=9076110
goto a
m:a=8488001
goto a
l:a=8394469
goto a
ac:a=9572346
goto a
ad:a=8938641
goto a
z:a=9599145
goto a
A:a=9581444
goto a
ab:a=9576886
goto a
aa:a=9002826
goto a
S:a=9039574
goto a
v:a=9577189
goto a
ag:a=8926623
goto a
P:a=9038780
goto a
O:a=9051539
goto a
Q:a=9048598
goto a
ao:a=9038396
goto a
R:a=8507841
goto a
au:a=8507981
goto a
ah:a=9038705
goto a
Z:a=9576873
goto a
u:a=8507920
goto a
N:a=9038859
goto a
M:a=9038897
goto a
W:a=9038742
goto a
L:a=9038819
goto a
K:a=8730860
goto a
V:a=8730820
goto a
J:a=8730778
goto a
an:a=9023870
goto a
ai:a=9051353
goto a
I:a=8731552
goto a
H:a=8913724
goto a
U:a=8939402
goto a
G:a=8937370
goto a
ae:a=9525911
goto a
Y:a=8845089
goto a
X:a=8845402
goto a
T:a=8482982
goto a
F:a=9038962
goto a
E:a=9038932
goto a
C:a=8580054
goto a
D:a=9039038
goto a
al:a=8507878
goto a
B:a=9039009
goto a
am:a=8690002
goto a
x:a=9577214
goto a
w:a=8938179
goto a
t:a=8836639
goto a
s:a=8836601
goto a
r:a=8487946
goto a
j:a=8647430
goto a
p:a=8884539
goto a
o:a=8883134
goto a
bq:return
}
func Fn15292(m*base.Module,l0 int32){a:=m.M
var g,h,i,b,j,k,c,l,n,d,e,o,f,p,q,r int32
var s int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
if l0!=0{goto e
}
f:s=m.G0
m.G0=s+32
return
d:base.Wasm_trap_unreachable()
for{}
e:b= *_i32(a,uint32(l0)+4)
if b!=0{goto g
}
h:c= *_i32(a,uint32(l0)+48)
if c!=0{goto i
}
j:d= *_i32(a,uint32(l0)+40)
if d==0{goto b
}
e= *_i32(a,uint32(l0)+12)
if e==0{goto b
}
m.T0[d].(func(*base.Module,int32))(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:f= *_i32(a,uint32(l0))
if f!=0{goto k
}
c:q= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[q].(func(*base.Module,int32))(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto f
g:j= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k==0{goto h
}
a:return
i:l= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto j
k:Fn15548(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto c
goto c
}
func Fn15393(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,g,h,e,i,b,j,k,f,d int32
c=0
if l0==c{d=c
goto a
}
if l2==0{d=c
goto a
}
g= *_i32(a,uint32(l0)+4)
switch g-1{case 0:goto c
default:d=c
case 8,10,12:e=l1
goto b
}
a:return d
b:i= *_i32(a,uint32(l0)+32)
b=Fn15378(m,i,e,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
if b==0{d=c
goto a
}
*_i32(a,uint32(b)+20)=l0
k= *_i32(a,uint32(l0)+12)
if k==0{goto e
}
f= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(f)+24)=b
*_i32(a,uint32(b)+28)=f
*_i32(a,uint32(l0)+16)=b
f:d=b
goto a
c:if l1!=0{e=l1
goto b
}
h= *_i32(a,uint32(l0)+36)
e=h
goto b
d:return 0
e: *_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+12)=b
goto f
}
func Fn15436(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,t,k,e,f,g,h,l,u,n,d,o,i,p,v,q int32
var w,r,x,s,y,j,z,b int32
c=0
if l0==c{b=c
goto a
}
if l1==0{b=c
goto a
}
t= *_i32(a,uint32(l0)+4)
if t!=1{b=c
goto a
}
k= *_i32(a,uint32(l0)+44)
if k!=0{goto e
}
f:i= *_i32(a,uint32(l0)+32)
if i==0{b=c
goto a
}
p= *_i32(a,uint32(i)+44)
if p==0{goto c
}
v= *_i32(a,uint32(l0)+8)
q=Fn15517(m,p,v,l1)
a=m.M
w=m.ExcPending
if w!=0{goto d
}
if q==0{goto g
}
j=q
h:z= *_i32(a,uint32(j)+48)
if z!=0{b=j
goto a
}
c:b=0
a:return b
e:e=k
i:f= *_i32(a,uint32(e)+8)
if f==l1{goto j
}
if f==0{goto k
}
if l1==0{goto l
}
g=f
h=l1
m:l=int32(*_u8(a,uint32(g)))
u=int32(*_u8(a,uint32(h)))
if l!=u{goto n
}
n=1
if l!=0{g=g+n
h=h+n
goto m
}
d=1
b:if d!=0{goto o
}
o= *_i32(a,uint32(e)+24)
if o!=0{e=o
goto i
}
goto f
j:d=1
goto b
k:d=0
goto b
l:d=0
goto b
n:d=0
goto b
o:return e
d:return 0
g:r= *_i32(a,uint32(i)+48)
if r==0{goto c
}
x= *_i32(a,uint32(l0)+8)
s=Fn15517(m,r,x,l1)
a=m.M
y=m.ExcPending
if y!=0{goto d
}
if s==0{goto c
}
j=s
goto h
}
func Fn15445(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,q,h,r,b,i,j,k,c,l,d,s,n,o,e,p int32
var t,f,u,v int32
if l0==0{goto a
}
g= *_i32(a,uint32(l0)+4)
if 8<uint32(g){goto a
}
if int32(1)<<(uint(g)%32)&408==0{goto a
}
if l1==0{goto g
}
q= *_i32(a,uint32(l0)+40)
h=Fn15591(m,q,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if h==0{goto a
}
b= *_i32(a,uint32(l0)+40)
if b==0{goto b
}
if b==l0+44{goto b
}
i= *_i32(a,uint32(l0)+32)
if i==0{f=b
goto d
}
j= *_i32(a,uint32(i)+80)
if j==0{f=b
goto d
}
k= -1
if b==0{e=k
goto e
}
c=j
h:if c==0{e=k
goto e
}
l= *_i32(a,uint32(c)+16)
if l!=0{goto i
}
f:o= *_i32(a,uint32(c)+20)
if o!=0{c=o
goto h
}
e=0
e:p=e
j:if p!=0{goto b
}
t= *_i32(a,uint32(l0)+40)
f=t
d:u= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[u].(func(*base.Module,int32))(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
b: *_i32(a,uint32(l0)+44)=0
*_i32(a,uint32(l0)+40)=h
a:return
g:return
c:return
i:d=l
k:if uint32(b)<uint32(d+20){goto l
}
s= *_i32(a,uint32(d)+4)
if!(uint32(s)<uint32(b)){p=1
goto j
}
l:n= *_i32(a,uint32(d))
if n!=0{d=n
goto k
}
goto f
goto f
}
func Fn15472(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,g,c,h,i,j,d int32
e= *(*int32)(unsafe.Add(a,_consts[114]))
b=m.T0[e].(func(*base.Module,int32)int32)(m,12)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto b
}
d=0
c:return d
a:return 0
b: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
g= *(*int32)(unsafe.Add(a,_consts[114]))
c=m.T0[g].(func(*base.Module,int32)int32)(m,12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b))=c
if c==0{goto d
}
*_i32(a,uint32(c)+8)=0
*_i32(a,uint32(c)+4)=c
*_i32(a,uint32(c))=c
if l0!=0{goto e
}
f:if l1!=0{goto g
}
*_i32(a,uint32(b)+8)=10354
h:d=b
goto c
d:i= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
e: *_i32(a,uint32(b)+4)=l0
goto f
g: *_i32(a,uint32(b)+8)=l1
goto h
}
func Fn15711(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var g,h,i,b,d,j,e,f,c,k,l,n,o int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
b= *_i32(a,uint32(l0)+272)
if b!=0{goto c
}
d:o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
c:d= *_i32(a,uint32(b)+40)
if d==0{goto a
}
m.T0[d].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,l4,l5,l6,l7,l8)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
e= *_i32(a,uint32(l0)+52)
if e==0{goto a
}
f= *_i32(a,uint32(l0)+36)
if f==0{goto a
}
c= *_i32(a,uint32(f)+16)
if c==0{goto a
}
k=int32(*_u8(a,uint32(c)))
if k!=47{goto a
}
l=int32(*_u8(a,uint32(c)+1))
if l!=62{goto a
}
n=1
*_u16(a,uint32(e)+58)=uint16(n)
a: *_i32(a,uint32(b)+16)=1
goto d
e:return
}
func Fn15848(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,e,f,i,g,d,j,h,c int32
if l1!=0{goto c
}
d:c=0
b:return c
c:a=l1
e:e= *(*int32)(unsafe.Add(b,uint32(a)+4))
if 20<uint32(e){c=a
goto b
}
f=int32(1)<<(uint(e)%32)
if f&1573248!=0{goto a
}
if f&24==0{c=a
goto b
}
i=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+28)))
if i&4!=0{goto a
}
g= *(*int32)(unsafe.Add(b,uint32(a)+40))
if g==0{goto a
}
d=g
f:j=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
switch j{case 0:goto a
default:c=a
goto b
case 9,10,13,32:goto g
}
h:goto d
a:h= *(*int32)(unsafe.Add(b,uint32(a)+24))
if h!=0{a=h
goto e
}
goto h
g:d=d+1
goto f
}
func Fn15913(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,h,i,b,j,c,k,l,n,o,p,q,r,s int32
var t,u,d int32
e= -1
if l1==0{d=e
goto b
}
if l2==0{d=e
goto b
}
f=Fn15408(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto c
}
b=f
d:j= *_i32(a,uint32(l0)+80)
c=Fn15102(m,j,b,-1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto e
}
f:if l3!=0{goto g
}
h:t=Fn15995(m,l0,l1,c,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=t
b:return d
a:return 0
c:h=Fn15578(m,9844351)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=h
goto d
e: *_i32(a,uint32(l0)+16)=2
o= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=o+1
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+4)
Fn15147(m,p,q,r,16,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto f
g: *_i32(a,uint32(l3))=c
goto h
}
func Fn15998(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,K,L,b,N,O,P,s,t,j,k,u,Q,v,d,w int32
var l,n,x,R,y,e,z,o,p,A,S,B,f,C,D,q int32
var r,E,T,F,g,G,c,U,V,W,H,I,X,Y,J,Z int32
var h int32
i=Fn15439(m,l1,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if i==0{goto i
}
L= *_i32(a,uint32(l0)+80)
b=Fn15102(m,L,i,-1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[O].(func(*base.Module,int32))(m,i)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if b==0{goto j
}
s=1
t=8879606
if b==t{goto k
}
if b==0{goto l
}
j=b
k=t
m:u=int32(*_u8(a,uint32(j)))
Q=int32(*_u8(a,uint32(k)))
if u!=Q{goto n
}
v=1
if u!=0{j=j+v
k=k+v
goto m
}
d=1
c:if d!=0{h=s
goto d
}
w=8905609
if b==w{goto o
}
if b==0{goto p
}
l=b
n=w
q:x=int32(*_u8(a,uint32(l)))
R=int32(*_u8(a,uint32(n)))
if x!=R{goto r
}
y=1
if x!=0{l=l+y
n=n+y
goto q
}
e=1
e:if e!=0{goto s
}
z=9426750
if b==z{goto t
}
if b==0{goto u
}
o=b
p=z
v:A=int32(*_u8(a,uint32(o)))
S=int32(*_u8(a,uint32(p)))
if A!=S{goto w
}
B=1
if A!=0{o=o+B
p=p+B
goto v
}
f=1
f:if f!=0{h=s
goto d
}
C=0
D=9436744
if b==D{goto x
}
if b==0{goto y
}
q=b
r=D
z:E=int32(*_u8(a,uint32(q)))
T=int32(*_u8(a,uint32(r)))
if E!=T{goto A
}
F=1
if E!=0{q=q+F
r=r+F
goto z
}
g=1
g:if g!=0{h=C
goto d
}
if l1==0{goto b
}
if l2==0{goto b
}
G= *_i32(a,uint32(l1)+44)
if G==0{goto b
}
c=G
B:U= *_i32(a,uint32(c)+36)
if U!=0{goto h
}
V= *_i32(a,uint32(c)+8)
W=Fn15581(m,V,l2)
a=m.M
if W==0{goto h
}
I=c
C:X=Fn16054(m,15)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
J=0
Fn15914(m,l0,1714,I,X,J,b,J)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
h=C
d:return h
a:return 0
i:return 0
j:return 0
k:d=1
goto c
l:d=0
goto c
n:d=0
goto c
o:e=1
goto e
p:e=0
goto e
r:e=0
goto e
s:return 0
t:f=1
goto f
u:f=0
goto f
w:f=0
goto f
x:g=1
goto g
y:g=0
goto g
A:g=0
goto g
b:I=0
goto C
h:H= *_i32(a,uint32(c)+24)
if H!=0{c=H
goto B
}
goto b
goto b
}
func Fn16143(m*base.Module,l0 int32)int32{a:=m.M
var d,h,b,i,c,e,f,j,k,l int32
var g int64
if l0==0{return-1
}
d= *_i32(a,uint32(l0)+200)
if d==0{goto b
}
c=d
c:e=100
*_i32(a,uint32(c)+20)=e
*_i32(a,uint32(c)+12)=e
return 0
d:f=0
*_i32(a,uint32(l0)+200)=f
j= *_i32(a,uint32(l0)+132)
k= *_i32(a,uint32(l0)+128)
Fn15147(m,j,f,k,12,l0+136)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return-1
b:h= *(*int32)(unsafe.Add(a,_consts[114]))
b=m.T0[h].(func(*base.Module,int32)int32)(m,24)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto d
}
g=0
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b)+16)=429496729600
*_i64(a,uint32(b))=g
*_i32(a,uint32(b)+12)=100
*_i32(a,uint32(l0)+200)=b
c=b
goto c
a:return 0
}
func Fn16175(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,j,b,k,d,e,l,n,o,f,p int32
var c int64
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
j= *(*int32)(unsafe.Add(a,_consts[114]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,48)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto c
}
d:f=0
e:p=m.G0
m.G0=p+32
return f
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b))=4
if l0!=0{goto f
}
d=9844351
g:e=Fn15578(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+24)=e
if e!=0{goto h
}
n= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[n].(func(*base.Module,int32))(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
f:d=l0
goto g
h:f=b
goto e
}
func Fn16361(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,j,c,e,k,l,n,f,o,g,b,p,h,q,r,i int32
if l0!=0{goto b
}
d=l1+216
c:j= *_i32(a,uint32(d))
c= *_i32(a,uint32(j))
if c==0{goto d
}
e=Fn16638(m,l0,l1,l2,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e!=1{goto e
}
g= *_i32(a,uint32(c)+8)
if g==0{goto f
}
h=g
g:q=Fn19448(m,h,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=base.B2i32(q!=0)
h:return i
b:d=l0+1784
goto c
d:return 0
a:return 0
e:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9121103,345,8470486)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
Fn17930(m,20,e,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
f:b=Fn19435(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b!=0{goto i
}
j: *_i32(a,uint32(c)+8)=b
if b==0{i=0
goto h
}
h=b
goto g
i: *_i32(a,uint32(b)+24)=10572
goto j
}
func Fn16415(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,h,a,i,j,k,l,n,o,p,q,r,s,g,d,t int32
var e int32
var f int64
c=0
h=m.G0
a=h-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+24))=c
f=0
*(*int64)(unsafe.Add(b,uint32(a)+16))=f
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
*(*int64)(unsafe.Add(b,uint32(a)))=f
if l0==c{e=c
goto c
}
if l2==0{e=c
goto c
}
if l3==0{e=c
goto c
}
i= *(*int32)(unsafe.Add(b,uint32(l3)))
j=Fn18862(m,a,l2,i)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{d=c
goto b
}
l=Fn18872(m,a,24116240,7)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{d=c
goto b
}
o=Fn18870(m,a,0,1)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{d=c
goto b
}
q=Fn18872(m,a,l0,l1)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{d=c
goto b
}
if l3==0{goto d
}
s= *(*int32)(unsafe.Add(b,uint32(a)+12))
*(*int32)(unsafe.Add(b,uint32(l3)))=s
g=1
e:d=base.B2i32(g!=0)
b:Fn18876(m,a)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
e=d
c:m.G0=a+32
return e
a:return 0
d:g=0
goto e
}
func Fn16481(m*base.Module,l0 int32)int32{d:=m.M
var b,e,c,a int32
b=0
if l0==b{a=b
goto a
}
e= *(*int32)(unsafe.Add(d,uint32(l0)))
if e!=0{a=b
goto a
}
c= *(*int32)(unsafe.Add(d,uint32(l0)+36))
switch c-768{case 0:goto b
case 1:goto c
case 2:goto d
case 3:goto e
case 4:a=9402257
goto a
default:}
switch c-65277{case 0:goto f
case 1:goto g
case 2:goto h
default:}
if c==256{goto i
}
g:a=8707918
a:return a
i:return 9364997
f:return 9412259
h:return 9413517
b:return 9396827
c:return 9413518
d:return 9425258
e:return 9412260
}
func Fn16488(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,c,g,l,n,o,h,p,q,r,i,s,j,t int32
var u,v,d,k int32
_,_,_=n,q,t
b=0
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+672)
c= *_i32(a,uint32(l0)+20)
g=Fn19854(m,c,27911152)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if g==0{k=b
goto c
}
n=Fn19845(m,g,1,0,3,e,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
h=Fn19854(m,c,27911104)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if h==0{d=b
goto b
}
q=Fn19846(m,h,2,0,3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=Fn19854(m,c,27911200)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if i==0{d=b
goto b
}
j=0
t=Fn19845(m,i,3,j,j,e,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17914(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=1
b:k=d
c:return k
a:return 0
}
func Fn16528(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,b,p,g,h,i,d,q,r,e,j,k,l,f,s int32
var n,t,u int32
c= *_i32(a,uint32(l0)+12)
if c!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
if b==0{goto a
}
p= *_i32(a,uint32(b))
if p!=0{goto f
}
g= *_i32(a,uint32(b)+1784)
h= *_i32(a,uint32(b)+4)
if h!=0{i=g
d=h
goto b
}
e=g
j=0
k=0
g:l= *_i32(a,uint32(e)+60)
if l!=0{n=l
goto c
}
f=Fn19847(m)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
*_i32(a,uint32(e)+60)=f
if f!=0{n=f
goto c
}
return 0
a:return 1
b:q= *_i32(a,uint32(d)+672)
r= *_i32(a,uint32(d))
e=i
j=q
k=r
goto g
e:o= *_i32(a,uint32(c)+216)
i=o
d=c
goto b
f:return 0
c:if l1==0{goto a
}
t=Fn19834(m,n,l1,k,j)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
if t!=0{goto a
}
return 0
d:return 0
}
func Fn16529(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,b,p,g,h,i,d,q,r,e,j,k,l,f,s int32
var n,t,u int32
c= *_i32(a,uint32(l0)+12)
if c!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
if b==0{goto a
}
p= *_i32(a,uint32(b))
if p!=0{goto f
}
g= *_i32(a,uint32(b)+1784)
h= *_i32(a,uint32(b)+4)
if h!=0{i=g
d=h
goto b
}
e=g
j=0
k=0
g:l= *_i32(a,uint32(e)+60)
if l!=0{n=l
goto c
}
f=Fn19847(m)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
*_i32(a,uint32(e)+60)=f
if f!=0{n=f
goto c
}
return 0
a:return 1
b:q= *_i32(a,uint32(d)+672)
r= *_i32(a,uint32(d))
e=i
j=q
k=r
goto g
e:o= *_i32(a,uint32(c)+216)
i=o
d=c
goto b
f:return 0
c:if l1==0{goto a
}
t=Fn19836(m,n,l1,k,j)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
if t!=0{goto a
}
return 0
d:return 0
}
func Fn16531(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,b,p,g,h,i,d,q,r,e,j,k,l,f,s int32
var n,t,u int32
c= *_i32(a,uint32(l0)+12)
if c!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
if b==0{goto a
}
p= *_i32(a,uint32(b))
if p!=0{goto f
}
g= *_i32(a,uint32(b)+1784)
h= *_i32(a,uint32(b)+4)
if h!=0{i=g
d=h
goto b
}
e=g
j=0
k=0
g:l= *_i32(a,uint32(e)+64)
if l!=0{n=l
goto c
}
f=Fn19847(m)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
*_i32(a,uint32(e)+64)=f
if f!=0{n=f
goto c
}
return 0
a:return 1
b:q= *_i32(a,uint32(d)+672)
r= *_i32(a,uint32(d))
e=i
j=q
k=r
goto g
e:o= *_i32(a,uint32(c)+216)
i=o
d=c
goto b
f:return 0
c:if l1==0{goto a
}
t=Fn19834(m,n,l1,k,j)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
if t!=0{goto a
}
return 0
d:return 0
}
func Fn16532(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,b,p,g,h,i,d,q,r,e,j,k,l,f,s int32
var n,t,u int32
c= *_i32(a,uint32(l0)+12)
if c!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
if b==0{goto a
}
p= *_i32(a,uint32(b))
if p!=0{goto f
}
g= *_i32(a,uint32(b)+1784)
h= *_i32(a,uint32(b)+4)
if h!=0{i=g
d=h
goto b
}
e=g
j=0
k=0
g:l= *_i32(a,uint32(e)+64)
if l!=0{n=l
goto c
}
f=Fn19847(m)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
*_i32(a,uint32(e)+64)=f
if f!=0{n=f
goto c
}
return 0
a:return 1
b:q= *_i32(a,uint32(d)+672)
r= *_i32(a,uint32(d))
e=i
j=q
k=r
goto g
e:o= *_i32(a,uint32(c)+216)
i=o
d=c
goto b
f:return 0
c:if l1==0{goto a
}
t=Fn19836(m,n,l1,k,j)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
if t!=0{goto a
}
return 0
d:return 0
}
func Fn16581(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,h,b,i,j,k,l,n,o,p,d,g,q,f,r,s int32
var t,u,e int32
c=0
h=m.G0
b=h-80
m.G0=b
i= *_i32(a,uint32(l0)+608)
j= *_i32(a,uint32(i)+16)
k=Fn16317(m,l0,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{e=c
goto b
}
n=Fn16497(m,l0,b,64,b+76)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{e=c
goto b
}
p= *_i32(a,uint32(b)+76)
d=0
g= *_i32(a,uint32(l0)+1896)
q= *_i32(a,uint32(g)+4)
if j&512!=0{goto c
}
f=12
d:r=Fn16580(m,l0,l1,l2,b,p,d,d,d,d,g+72,q,l3,f,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{e=c
goto b
}
t= *_i32(a,uint32(b)+76)
Fn18832(m,b,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=f
b:m.G0=b+80
return e
a:return 0
c:f=32
goto d
}
func Fn16594(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,b,c,f,g,h int32
d= *_i32(a,uint32(l0)+1784)
e=int32(*_u16(a,uint32(d)+18))
switch e&3-1{case 0: *_i32(a,uint32(l1))=24119624
*_i32(a,uint32(l2))=1
return
case 1: *_i32(a,uint32(l1))=24119626
*_i32(a,uint32(l2))=1
return
case 2: *_i32(a,uint32(l1))=24119624
*_i32(a,uint32(l2))=2
return
default:b= *_i32(a,uint32(l0)+2160)
if b==0{c= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(c)+400)
*_i32(a,uint32(l1))=f
g= *_i32(a,uint32(c)+396)
*_i32(a,uint32(l2))=g
return
}
*_i32(a,uint32(l1))=b
h= *_i32(a,uint32(l0)+2156)
*_i32(a,uint32(l2))=h
return
}
}
func Fn16638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,f,g,h,b,i,j,k,l,d,n,o,c,p,q,r int32
var s,e int32
a=Fn19828(m,l2)
f=m.ExcPending
if f!=0{goto a
}
if l3!=0{goto c
}
if a!=0{goto d
}
c= -1
e:if l0!=0{goto f
}
r=Fn16384(m,l1,393233,c,l2)
s=m.ExcPending
if s!=0{goto a
}
e=r
g:if e!=0{goto b
}
return 397
a:return 0
b:return 1
c:if a!=0{goto h
}
b= -1
i:if l0!=0{goto j
}
k=Fn16384(m,l1,393232,b,l2)
l=m.ExcPending
if l!=0{goto a
}
d=k
k:if d!=0{goto b
}
return 399
h:g=Fn18558(m,a)
h=m.ExcPending
if h!=0{goto a
}
b=g
goto i
j:i=Fn16383(m,l0,393232,b,0,l2)
j=m.ExcPending
if j!=0{goto a
}
d=i
goto k
d:n=Fn18558(m,a)
o=m.ExcPending
if o!=0{goto a
}
c=n
goto e
f:p=Fn16383(m,l0,393233,c,0,l2)
q=m.ExcPending
if q!=0{goto a
}
e=p
goto g
}
func Fn16667(m*base.Module,l0 int32)int32{c:=m.M
var h,i,d,j,k,l,e,a,n,o,f,p,q,r,g,b int32
var s,t int32
h=Fn16664(m,l0)
c=m.M
i=m.ExcPending
if i!=0{goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)))
j= *(*int32)(unsafe.Add(c,uint32(d)+12))
k= *(*int32)(unsafe.Add(c,uint32(j)+116))
l= *(*int32)(unsafe.Add(c,uint32(k)+40))
if l&8!=0{goto b
}
e=65536
c:a=0
n=Fn16668(m,d,e,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a)
c=m.M
o=m.ExcPending
if o!=0{goto a
}
f= *(*int32)(unsafe.Add(c,uint32(l0)))
p= *(*int32)(unsafe.Add(c,uint32(f)+12))
q= *(*int32)(unsafe.Add(c,uint32(p)+116))
r= *(*int32)(unsafe.Add(c,uint32(q)+40))
if r&8!=0{goto d
}
g=65536
e:b=0
s=Fn16668(m,f,g,1,b,b,b,b,b,b,b,b,b,b,b,b,b,b,b)
c=m.M
t=m.ExcPending
if t==0{return h&n&s
}
a:return 0
b:e=131071
goto c
d:g=131071
goto e
}
func Fn16725(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,c,g,h,i,j,k,l,n,o,p,q,r,b int32
var s int32
d=m.G0
e=m.G4
if d-e<65536{goto d
}
f=m.G0
m.G0=f-32
c= *_i32(a,uint32(l0)+984)
g= *_i32(a,uint32(l0)+988)
if uint32(g)<=uint32(c){goto b
}
h= *_i32(a,uint32(l0+c*28)+76)
if h==0{goto b
}
Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9125522,1847,8598811)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn16699(m,l0,80,786689)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b= -2
c:s=m.G0
m.G0=s+32
return b
d:base.Wasm_trap_unreachable()
for{}
b:l= *_i32(a,uint32(l0)+2684)
n= *_i32(a,uint32(l)+36)
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto e
}
*_i32(a,uint32(l0)+984)=0
q=Fn16726(m,l0)
a=m.M
r=m.ExcPending
if r==0{b=q
goto c
}
a:return 0
e:b= -2
goto c
}
func Fn16804(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,h,c,i,j,k,l,n,o,p,b,q,d int32
e=int32(*_u8(a,uint32(l0)+2010))
if e&8!=0{goto e
}
if l2!=128{goto b
}
f= *_i32(a,uint32(l0)+60)
if f!=0{goto b
}
g= *_i32(a,uint32(l0)+2284)
if g==0{goto b
}
h= *_i32(a,uint32(l0)+2436)
if h!=0{goto b
}
c=Fn16749(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if uint32(c)<2{d=c
goto c
}
b:j=Fn18870(m,l1,22,2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto d
}
l=Fn18870(m,l1,0,2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto d
}
return 1
e:return 2
c:return d
a:return 0
d:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9121362,663,8772018)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=b
goto c
}
func Fn16805(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,f,g,h,i,e,j,k,l,n,o,p,q,c,r,b int32
d=2
if l3!=0{b=d
goto b
}
f= *_i32(a,uint32(l0)+2580)
if f==0{b=d
goto b
}
if l2!=128{goto c
}
g= *_i32(a,uint32(l0)+60)
if g!=0{goto c
}
h= *_i32(a,uint32(l0)+2284)
if h==0{goto c
}
i= *_i32(a,uint32(l0)+2436)
if i!=0{goto c
}
e=Fn16749(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if uint32(e)<2{b=e
goto b
}
c:k=Fn18870(m,l1,18,2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto e
}
d:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9121362,687,8517589)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=0
Fn16899(m,l0,80,786691,c,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=c
b:return b
a:return 0
e:n=Fn18870(m,l1,0,2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{b=1
goto b
}
goto d
goto d
}
func Fn16806(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,h,c,i,j,k,l,n,o,p,b,q,d int32
e=int32(*_u8(a,uint32(l0)+2008))
if e&1!=0{goto e
}
if l2!=128{goto b
}
f= *_i32(a,uint32(l0)+60)
if f!=0{goto b
}
g= *_i32(a,uint32(l0)+2284)
if g==0{goto b
}
h= *_i32(a,uint32(l0)+2436)
if h!=0{goto b
}
c=Fn16749(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if uint32(c)<2{d=c
goto c
}
b:j=Fn18870(m,l1,23,2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto d
}
l=Fn18870(m,l1,0,2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto d
}
return 1
e:return 2
c:return d
a:return 0
d:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9121362,707,8567150)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=b
goto c
}
func Fn16876(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,h,i,j,k,l,n,o,c,p,q,r,s,t int32
var u,b,v,d int32
var w int64
e= *_i32(a,uint32(l0)+2604)
if e==0{goto c
}
f=Fn18870(m,l1,14,2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto b
}
h=Fn18859(m,l1,2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
j=Fn18870(m,l1,2,2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
l= *_i32(a,uint32(l0)+2604)
w=int64(*_u32(a,uint32(l)+4))
n=Fn18870(m,l1,w,2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
c=1
p=Fn18870(m,l1,0,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto b
}
r=Fn18860(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{d=c
goto d
}
b:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9123752,1867,8688801)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=b
d:return d
c:return 2
a:return 0
}
func Fn16973(m*base.Module,l0 int32)int32{a:=m.M
var b,c,h,i,d,j,k,l,e,f,g int32
b= *_i32(a,uint32(l0)+1952)
if b&1==0{goto a
}
c= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(c)+116)
i=int32(*_u8(a,uint32(h)+40))
if i&8!=0{goto b
}
if b&8==0{goto b
}
d= *_i32(a,uint32(c))
if d<772{goto b
}
if d==65536{goto b
}
j= *_i32(a,uint32(l0)+2616)
if j!=3{goto a
}
b:if b&4!=0{goto d
}
c:l= *_i32(a,uint32(l0)+608)
e= *_i32(a,uint32(l)+20)
if e&80!=0{goto a
}
f=1
if base.B2i32(e&4==0)|int32(uint32(b&2)>>(uint(f)%32))!=0{g=f
goto e
}
a:g=0
e:return g
d:k= *_i32(a,uint32(l0)+2632)
if 0<k{goto a
}
goto c
goto c
}
func Fn17031(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,c,d,b,i,j,k,l,e,n,o,p,q,r,s,t int32
var f,u,g int32
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(c)+12)=0
if l0!=0{goto b
}
d=c+12
c:b=Fn17032(m,l4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b!=0{goto d
}
r= *(*int32)(unsafe.Add(a,_consts[115]))
s=Fn17016(m,d,l1,l2,l3,r&10246)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=s
e:if f<=0{goto f
}
u= *_i32(a,uint32(d))
g=u
g:m.G0=c+16
return g
b:d=l0
goto c
a:return 0
d:j= *_i32(a,uint32(b)+12)
k= *(*int32)(unsafe.Add(a,_consts[115]))
l= *_i32(a,uint32(b)+16)
if l&2!=0{goto h
}
e=k
i:n= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(b)+8)
p=Fn17017(m,d,l1,l2,l3,j&e,n,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=p
goto e
h:e= -1
goto i
f:g=0
goto g
}
func Fn17050(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,h,i,j,c,d,k,l,n,o int32
if l0==0{goto b
}
b=Fn18827(m,16,9134288,355)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
f= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=f
g= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l0))
i=Fn17049(m,b,g,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c= *_i32(a,uint32(b)+12)
d=c&128
if i!=0{goto d
}
if c&16==0{goto e
}
c:if d!=0{goto b
}
Fn18829(m,b,9134288,369)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:return 0
a:return 0
d:k= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=k&-129|d
return b
e:l= *_i32(a,uint32(b)+8)
Fn18829(m,l,9134288,367)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto c
goto c
}
func Fn17252(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,j,k,f,l,g,c,n,o,p,h,e,q,r,s,t int32
var u,v,i,w,b int32
d=0
if l2<=d{b=d
goto b
}
if l1==0{b=d
goto b
}
j= *_i32(a,uint32(l0)+20)
if j==0{b=d
goto b
}
k= *_i32(a,uint32(l0)+40)
f=Fn37944(m,l1,1,l2,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f!=0{b=f
goto b
}
g=0
c= *_i32(a,uint32(l0)+40)
n= *_i32(a,uint32(c)+68)
if n<g{goto d
}
p=Fn37920(m,c)
a=m.M
h= *_i32(a,uint32(c))
if p==0{e=h
goto c
}
Fn37921(m,c)
a=m.M
e=h
c:if int32(uint32(e)>>5)&1==0{b=g
goto b
}
Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9131851,155,9089644)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[39]))
Fn17930(m,2,s,9556697,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9131851,157,9089644)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
Fn17930(m,32,524290,i,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b= -1
b:return b
a:return 0
d:o= *_i32(a,uint32(c))
e=o
goto c
}
func Fn17353(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,i,b,j,c,k,l,n,o,p,q,r,s,d int32
var e int32
f=Fn17348(m,l0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto b
}
if l0==l3{goto c
}
c=0
k=Fn17297(m,c,l0,l0,l3,l4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto d
}
e=c
e:return e
a:return 0
b:return 0
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9132309,22,9000425)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=0
Fn17930(m,3,524550,b,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
d:n= *_i32(a,uint32(l0)+12)
if n==0{goto f
}
o= *_i32(a,uint32(l3)+12)
if o!=0{goto g
}
r=Fn17348(m,l0,l0,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=r
h:e=d
goto e
f:return 1
g:p=Fn17351(m,l0,l0,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=p
goto h
}
func Fn17356(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,i,b,j,c,k,l,n,o,p,q,r,s,d int32
var e int32
f=Fn17351(m,l0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto b
}
if l0==l3{goto c
}
c=0
k=Fn17297(m,c,l0,l0,l3,l4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto d
}
e=c
e:return e
a:return 0
b:return 0
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9132309,22,9000425)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=0
Fn17930(m,3,524550,b,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
d:n= *_i32(a,uint32(l0)+12)
if n==0{goto f
}
o= *_i32(a,uint32(l3)+12)
if o!=0{goto g
}
r=Fn17348(m,l0,l0,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=r
h:e=d
goto e
f:return 1
g:p=Fn17351(m,l0,l0,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=p
goto h
}
func Fn17470(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var a,g,h,i,c,j,b,k,d,l,n,o,e,p,f,q int32
var r,s,t,u,v int32
_,_,_=q,s,u
a=Fn17197(m,24169900)
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
b=Fn17220(m,a,l0)
k=m.ExcPending
if k!=0{goto a
}
d=Fn17447(m,l1,b,l2,l3,l4)
l=m.ExcPending
if l!=0{goto a
}
if d==0{goto d
}
b:f=0
q=Fn17205(m,b,11,f,f)
r=m.ExcPending
if r!=0{goto a
}
s=Fn17221(m,b)
t=m.ExcPending
if t!=0{goto a
}
u=Fn17198(m,a)
v=m.ExcPending
if v==0{return d
}
a:return 0
c:Fn17928(m)
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9131723,143,9417947)
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,13,524320,c,c)
j=m.ExcPending
if j!=0{goto a
}
return 0
d:Fn17928(m)
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9131723,149,9417947)
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,13,110,e,e)
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn17564(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,h,b,g,i,j,k,l,n,o,p,c,q,r,s,f int32
var t,u,v,d int32
e=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=e
g=Fn17089(m,l2,b+12,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if g<0{d=e
goto b
}
j= *_i32(a,uint32(b)+12)
if j==0{d=e
goto b
}
k= *_i32(a,uint32(l1)+36)
if k==0{goto c
}
c=l1
d:if c!=0{goto e
}
f=0
f:t= *_i32(a,uint32(b)+12)
Fn18829(m,t,9121040,69)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==l1{d=f
goto b
}
Fn17981(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=f
b:m.G0=b+16
return d
a:return 0
c:l=Fn18080(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn18003(m,l5,l,l6)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=o
goto d
e:q= *_i32(a,uint32(b)+12)
r=Fn18001(m,q,g,l3,l4,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=r
goto f
}
func Fn17740(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,d,g,h,i,j,k,b,l,n,o,p,e,q,r,c int32
var s int32
f= *_i32(a,uint32(l0))
d= *_i32(a,uint32(f)+28)
if d==0{goto d
}
g=m.T0[d].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{return 0
}
d:i= *_i32(a,uint32(l0)+12)
Fn17756(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+8)
if l1==0{goto b
}
b=Fn17759(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto b
}
n=Fn17760(m,b,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{c=b
goto e
}
p= *_i32(a,uint32(b))
e= *_i32(a,uint32(p)+48)
if e!=0{goto f
}
c:Fn18829(m,b,9134136,780)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:c=0
e: *_i32(a,uint32(l0)+12)=c
s= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=s+1
return base.B2i32(c!=0)
a:return 0
f:m.T0[e].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto c
goto c
}
func Fn17812(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,j,k,l,n,o,p,c,q,r,s,t,e,f,g int32
var u,v,w,h,b int32
d=0
i= *_i32(a,uint32(l0)+80)
Fn17373(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+80)=0
k= *_i32(a,uint32(l0)+84)
Fn17305(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
n=Fn17827(m,l0,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{b=d
goto b
}
p= *_i32(a,uint32(l1)+80)
if p!=0{goto d
}
c:e=1
f= *_i32(a,uint32(l1)+84)
if f==0{b=e
goto b
}
g=Fn17311(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+84)=g
if g!=0{b=e
goto b
}
e:v= *_i32(a,uint32(l0)+80)
Fn17373(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=0
*_i32(a,uint32(l0)+80)=h
b=h
b:return b
a:return 0
d:c=Fn17372(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+80)=c
if c==0{b=d
goto b
}
r= *_i32(a,uint32(l1)+80)
s=Fn17375(m,c,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto e
}
goto c
goto c
}
func Fn17996(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,b,e,f,o,g,p,q,c,h,i,r,s,t int32
var d,j,u int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *_i32(a,uint32(l0)+12)
if b==0{goto a
}
e= *_i32(a,uint32(b))
if base.B2i32(e!=256)&base.B2i32(e!=128)!=0{goto a
}
f= *_i32(a,uint32(b)+24)
if f==0{goto a
}
o= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(o)+136)
if g==0{goto a
}
p=m.T0[g].(func(*base.Module,int32,int32)int32)(m,f,l1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
j=p
e:u=m.G0
m.G0=u+32
return j
d:base.Wasm_trap_unreachable()
for{}
a:c=0
h= *_i32(a,uint32(l0)+4)
if h==c{d=c
goto c
}
i= *_i32(a,uint32(h)+84)
if i==0{d=c
goto c
}
r= *_i32(a,uint32(l0)+16)
s=m.T0[i].(func(*base.Module,int32,int32)int32)(m,r,l1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
d=s
c:j=d
goto e
b:return 0
}
func Fn18005(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,b,e,f,o,g,p,q,c,h,i,r,s,t int32
var d,j,u int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *_i32(a,uint32(l0)+12)
if b==0{goto a
}
e= *_i32(a,uint32(b))
if base.B2i32(e!=256)&base.B2i32(e!=128)!=0{goto a
}
f= *_i32(a,uint32(b)+24)
if f==0{goto a
}
o= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(o)+128)
if g==0{goto a
}
p=m.T0[g].(func(*base.Module,int32,int32)int32)(m,f,l1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
j=p
e:u=m.G0
m.G0=u+32
return j
d:base.Wasm_trap_unreachable()
for{}
a:c=0
h= *_i32(a,uint32(l0)+4)
if h==c{d=c
goto c
}
i= *_i32(a,uint32(h)+88)
if i==0{d=c
goto c
}
r= *_i32(a,uint32(l0)+16)
s=m.T0[i].(func(*base.Module,int32,int32)int32)(m,r,l1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
d=s
c:j=d
goto e
b:return 0
}
func Fn18089(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,i,j,k,e,l,f,n,g,o,p,d int32
var c int64
h=m.G0
b=h-48
m.G0=b
c=0
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
if l0!=0{goto c
}
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9133708,956,8935711)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn17930(m,6,147,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d= -2
b:m.G0=b+48
return d
e:if l1==0{d= -1
goto b
}
f=0
if l1==f{g=f
goto f
}
n=Fn37997(m,l1)
a=m.M
g=n
f: *_i32(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+12)=g
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=8687675
o=Fn18629(m,l0,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=o
goto b
c:i=int32(*_u8(a,uint32(l0)))
if i&6!=0{goto e
}
goto d
a:return 0
}
func Fn18210(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,b,i,j,k,c,l,n,d,o,p,q,e,r,s int32
var t,u,v,f int32
g= *_i32(a,uint32(l1)+64)
h= *_i32(a,uint32(l1)+4)
b=Fn18146(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto c
}
n= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=n& -61441
if l2!=28{goto d
}
d=0
e:o= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=o|d
p=Fn18180(m,b,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto b
}
e=1
r=Fn18181(m,b,l0,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
t=Fn18579(m,g,l2,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{f=e
goto f
}
b:Fn18147(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=0
f:return f
a:return 0
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9128737,517,8916066)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
Fn17930(m,5,524293,c,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
d:d=4096
goto e
}
func Fn18350(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,j,b,f,g,k,l,n,o,p,q,c,r,h,s,d int32
var i,t,u,v,w int32
e=0
j=m.G0
b=j-16
m.G0=b
f=b+12
g=b+4
if f!=0{goto b
}
c:if g!=0{goto d
}
e:q= *_i32(a,uint32(b)+8)
c=Fn17106(m,0,b+12,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c==0{goto f
}
h= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+12)=h
s= *_i32(a,uint32(c))
d=s
i=h
g: *_i32(a,uint32(b)+8)=d
t= *_i32(a,uint32(b)+4)
u=Fn18349(m,t,i,d,0,1,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17052(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
m.G0=b+16
return u
b:k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(k)+8)
*_i32(a,uint32(f))=l
n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(n))
*_i32(a,uint32(b+8))=o
goto c
d:p= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(g))=p
goto e
a:return 0
f: *_i32(a,uint32(b)+12)=0
d=e
i=e
goto g
}
func Fn18383(m*base.Module,l0 int32)int32{b:=m.M
var h,a,d,i,e,c,j,k,f,l,g int32
h=m.G0
a=h-176
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+12
d=Fn19067(m,a+8,24236160,15,4,11506)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if d==0{goto b
}
e=d
c:c= *(*int32)(unsafe.Add(b,uint32(e)))
if c==0{goto b
}
j=int32(*(*uint8)(unsafe.Add(b,uint32(c)+8)))
if j&1==0{g=c
goto d
}
k= *(*int32)(unsafe.Add(b,uint32(c)+4))
*(*int32)(unsafe.Add(b,uint32(a)+12))=k
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+12
f=Fn19067(m,a+8,24236160,15,4,11506)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if f!=0{e=f
goto c
}
b:g=0
d:m.G0=a+176
return g
a:return 0
}
func Fn18423(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,c,g,b,h,i,j,k,l,n,o,d int32
e=1
if l2==0{d=e
goto b
}
f= *_i32(a,uint32(l0)+60)
if f==0{goto d
}
e:b=Fn18826(m,12,9133552,267)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+4)=l2
i= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=i+1
j= *_i32(a,uint32(l0)+60)
k=Fn19448(m,j,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{d=e
goto b
}
Fn18433(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn18829(m,b,9133552,281)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c:d=0
b:return d
d:c=Fn19435(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c!=0{goto f
}
g: *_i32(a,uint32(l0)+60)=c
if c==0{goto c
}
goto e
a:return 0
f: *_i32(a,uint32(c)+24)=11516
goto g
}
func Fn18529(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,c,r,s,t,u,v,w,x,d,y,z,h,i,j,k int32
var A,l,e,f,B,C,D,n,o,g,p,E,F,G,H,b int32
q=m.G0
c=q-48
m.G0=c
r= *_i32(a,uint32(l2)+24)
s=Fn18585(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=6{goto c
}
d:x= *_i32(a,uint32(l2)+24)
d=Fn18491(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d)+72)
h=Fn19452(m,z)
a=m.M
i=0
if i<h{goto e
}
j=i
f:if 2<=uint32(j){goto g
}
h:b=0
b:m.G0=c+48
return b
a:return 0
c:u= *_i32(a,uint32(l2)+24)
v=Fn18585(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=912{b=0
goto b
}
goto d
i:g=0
p= *_i32(a,uint32(c)+4)
if p==g{b=g
goto b
}
E= *_i32(a,uint32(l2)+32)
F= *_i32(a,uint32(E)+4)
if F!=2{b=g
goto b
}
*_i32(a,uint32(l2)+24)=p
G=Fn18495(m,l0,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=G
goto b
e:j=h
goto f
g:k=0
A= *_i32(a,uint32(d)+72)
l=Fn19452(m,A)
a=m.M
if l<=k{goto j
}
e=c
f=k
k:B= *_i32(a,uint32(d)+72)
C=Fn19453(m,B,f)
a=m.M
D= *_i32(a,uint32(C))
*_i32(a,uint32(e))=D
n=f+1
if l!=n{e=e+4
f=n
goto k
}
o=1
l:if o!=0{goto i
}
goto h
j:o=0
goto l
}
func Fn18530(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,c,r,s,t,u,v,w,x,d,y,z,h,i,j,k int32
var A,l,e,f,B,C,D,n,o,g,p,E,F,G,H,b int32
q=m.G0
c=q-48
m.G0=c
r= *_i32(a,uint32(l2)+24)
s=Fn18585(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=6{goto c
}
d:x= *_i32(a,uint32(l2)+24)
d=Fn18491(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d)+72)
h=Fn19452(m,z)
a=m.M
i=0
if i<h{goto e
}
j=i
f:if 3<=uint32(j){goto g
}
h:b=0
b:m.G0=c+48
return b
a:return 0
c:u= *_i32(a,uint32(l2)+24)
v=Fn18585(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=912{b=0
goto b
}
goto d
i:g=0
p= *_i32(a,uint32(c)+8)
if p==g{b=g
goto b
}
E= *_i32(a,uint32(l2)+32)
F= *_i32(a,uint32(E)+4)
if F!=2{b=g
goto b
}
*_i32(a,uint32(l2)+24)=p
G=Fn18495(m,l0,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=G
goto b
e:j=h
goto f
g:k=0
A= *_i32(a,uint32(d)+72)
l=Fn19452(m,A)
a=m.M
if l<=k{goto j
}
e=c
f=k
k:B= *_i32(a,uint32(d)+72)
C=Fn19453(m,B,f)
a=m.M
D= *_i32(a,uint32(C))
*_i32(a,uint32(e))=D
n=f+1
if l!=n{e=e+4
f=n
goto k
}
o=1
l:if o!=0{goto i
}
goto h
j:o=0
goto l
}
func Fn18531(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,c,r,s,t,u,v,w,x,d,y,z,h,i,j,k int32
var A,l,e,f,B,C,D,n,o,g,p,E,F,G,H,b int32
q=m.G0
c=q-48
m.G0=c
r= *_i32(a,uint32(l2)+24)
s=Fn18585(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=6{goto c
}
d:x= *_i32(a,uint32(l2)+24)
d=Fn18491(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d)+72)
h=Fn19452(m,z)
a=m.M
i=0
if i<h{goto e
}
j=i
f:if 4<=uint32(j){goto g
}
h:b=0
b:m.G0=c+48
return b
a:return 0
c:u= *_i32(a,uint32(l2)+24)
v=Fn18585(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=912{b=0
goto b
}
goto d
i:g=0
p= *_i32(a,uint32(c)+12)
if p==g{b=g
goto b
}
E= *_i32(a,uint32(l2)+32)
F= *_i32(a,uint32(E)+4)
if F!=2{b=g
goto b
}
*_i32(a,uint32(l2)+24)=p
G=Fn18495(m,l0,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=G
goto b
e:j=h
goto f
g:k=0
A= *_i32(a,uint32(d)+72)
l=Fn19452(m,A)
a=m.M
if l<=k{goto j
}
e=c
f=k
k:B= *_i32(a,uint32(d)+72)
C=Fn19453(m,B,f)
a=m.M
D= *_i32(a,uint32(C))
*_i32(a,uint32(e))=D
n=f+1
if l!=n{e=e+4
f=n
goto k
}
o=1
l:if o!=0{goto i
}
goto h
j:o=0
goto l
}
func Fn18532(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,c,r,s,t,u,v,w,x,d,y,z,h,i,j,k int32
var A,l,e,f,B,C,D,n,o,g,p,E,F,G,H,b int32
q=m.G0
c=q-48
m.G0=c
r= *_i32(a,uint32(l2)+24)
s=Fn18585(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=6{goto c
}
d:x= *_i32(a,uint32(l2)+24)
d=Fn18491(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d)+72)
h=Fn19452(m,z)
a=m.M
i=0
if i<h{goto e
}
j=i
f:if 5<=uint32(j){goto g
}
h:b=0
b:m.G0=c+48
return b
a:return 0
c:u= *_i32(a,uint32(l2)+24)
v=Fn18585(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=912{b=0
goto b
}
goto d
i:g=0
p= *_i32(a,uint32(c)+16)
if p==g{b=g
goto b
}
E= *_i32(a,uint32(l2)+32)
F= *_i32(a,uint32(E)+4)
if F!=2{b=g
goto b
}
*_i32(a,uint32(l2)+24)=p
G=Fn18495(m,l0,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=G
goto b
e:j=h
goto f
g:k=0
A= *_i32(a,uint32(d)+72)
l=Fn19452(m,A)
a=m.M
if l<=k{goto j
}
e=c
f=k
k:B= *_i32(a,uint32(d)+72)
C=Fn19453(m,B,f)
a=m.M
D= *_i32(a,uint32(C))
*_i32(a,uint32(e))=D
n=f+1
if l!=n{e=e+4
f=n
goto k
}
o=1
l:if o!=0{goto i
}
goto h
j:o=0
goto l
}
func Fn18533(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,c,r,s,t,u,v,w,x,d,y,z,h,i,j,k int32
var A,l,e,f,B,C,D,n,o,g,p,E,F,G,H,b int32
q=m.G0
c=q-48
m.G0=c
r= *_i32(a,uint32(l2)+24)
s=Fn18585(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=6{goto c
}
d:x= *_i32(a,uint32(l2)+24)
d=Fn18491(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d)+72)
h=Fn19452(m,z)
a=m.M
i=0
if i<h{goto e
}
j=i
f:if 6<=uint32(j){goto g
}
h:b=0
b:m.G0=c+48
return b
a:return 0
c:u= *_i32(a,uint32(l2)+24)
v=Fn18585(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=912{b=0
goto b
}
goto d
i:g=0
p= *_i32(a,uint32(c)+20)
if p==g{b=g
goto b
}
E= *_i32(a,uint32(l2)+32)
F= *_i32(a,uint32(E)+4)
if F!=2{b=g
goto b
}
*_i32(a,uint32(l2)+24)=p
G=Fn18495(m,l0,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=G
goto b
e:j=h
goto f
g:k=0
A= *_i32(a,uint32(d)+72)
l=Fn19452(m,A)
a=m.M
if l<=k{goto j
}
e=c
f=k
k:B= *_i32(a,uint32(d)+72)
C=Fn19453(m,B,f)
a=m.M
D= *_i32(a,uint32(C))
*_i32(a,uint32(e))=D
n=f+1
if l!=n{e=e+4
f=n
goto k
}
o=1
l:if o!=0{goto i
}
goto h
j:o=0
goto l
}
func Fn18534(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,c,r,s,t,u,v,w,x,d,y,z,h,i,j,k int32
var A,l,e,f,B,C,D,n,o,g,p,E,F,G,H,b int32
q=m.G0
c=q-48
m.G0=c
r= *_i32(a,uint32(l2)+24)
s=Fn18585(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=6{goto c
}
d:x= *_i32(a,uint32(l2)+24)
d=Fn18491(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d)+72)
h=Fn19452(m,z)
a=m.M
i=0
if i<h{goto e
}
j=i
f:if 7<=uint32(j){goto g
}
h:b=0
b:m.G0=c+48
return b
a:return 0
c:u= *_i32(a,uint32(l2)+24)
v=Fn18585(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=912{b=0
goto b
}
goto d
i:g=0
p= *_i32(a,uint32(c)+24)
if p==g{b=g
goto b
}
E= *_i32(a,uint32(l2)+32)
F= *_i32(a,uint32(E)+4)
if F!=2{b=g
goto b
}
*_i32(a,uint32(l2)+24)=p
G=Fn18495(m,l0,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=G
goto b
e:j=h
goto f
g:k=0
A= *_i32(a,uint32(d)+72)
l=Fn19452(m,A)
a=m.M
if l<=k{goto j
}
e=c
f=k
k:B= *_i32(a,uint32(d)+72)
C=Fn19453(m,B,f)
a=m.M
D= *_i32(a,uint32(C))
*_i32(a,uint32(e))=D
n=f+1
if l!=n{e=e+4
f=n
goto k
}
o=1
l:if o!=0{goto i
}
goto h
j:o=0
goto l
}
func Fn18535(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,c,r,s,t,u,v,w,x,d,y,z,h,i,j,k int32
var A,l,e,f,B,C,D,n,o,g,p,E,F,G,H,b int32
q=m.G0
c=q-48
m.G0=c
r= *_i32(a,uint32(l2)+24)
s=Fn18585(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=6{goto c
}
d:x= *_i32(a,uint32(l2)+24)
d=Fn18491(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d)+72)
h=Fn19452(m,z)
a=m.M
i=0
if i<h{goto e
}
j=i
f:if 8<=uint32(j){goto g
}
h:b=0
b:m.G0=c+48
return b
a:return 0
c:u= *_i32(a,uint32(l2)+24)
v=Fn18585(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=912{b=0
goto b
}
goto d
i:g=0
p= *_i32(a,uint32(c)+28)
if p==g{b=g
goto b
}
E= *_i32(a,uint32(l2)+32)
F= *_i32(a,uint32(E)+4)
if F!=2{b=g
goto b
}
*_i32(a,uint32(l2)+24)=p
G=Fn18495(m,l0,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=G
goto b
e:j=h
goto f
g:k=0
A= *_i32(a,uint32(d)+72)
l=Fn19452(m,A)
a=m.M
if l<=k{goto j
}
e=c
f=k
k:B= *_i32(a,uint32(d)+72)
C=Fn19453(m,B,f)
a=m.M
D= *_i32(a,uint32(C))
*_i32(a,uint32(e))=D
n=f+1
if l!=n{e=e+4
f=n
goto k
}
o=1
l:if o!=0{goto i
}
goto h
j:o=0
goto l
}
func Fn18538(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if l!=0{goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+48)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18547(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if l!=0{goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b))
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18577(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,v,j,e,k,w,l,n,b,f,g,x,y,z,A,B int32
var o,h,p,C,q,r,i,s,t,D,u,E,F,c int32
d=0
v= *_i32(a,uint32(l1)+8)
switch v-1{case 0:goto e
case 1:goto f
default:c=d
}
a:return c
f:if l0==0{goto b
}
o= *_i32(a,uint32(l0))
if o==0{goto b
}
h=l0
p=o
g:C=Fn37990(m,9137268,p)
a=m.M
if C==0{goto h
}
q=h+20
r= *_i32(a,uint32(q))
if r!=0{h=q
p=r
goto g
}
b:i=0
i:if i==0{c=d
goto a
}
s= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(l1))
if t!=0{goto j
}
u=0
k:E=Fn18914(m,i,t,u,s)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
c=E
goto a
e:if l0==0{goto d
}
j= *_i32(a,uint32(l0))
if j==0{goto d
}
e=l0
k=j
l:w=Fn37990(m,8438167,k)
a=m.M
if w==0{goto m
}
l=e+20
n= *_i32(a,uint32(l))
if n!=0{e=l
k=n
goto l
}
d:b=0
n:if b==0{c=d
goto a
}
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1))
if g==0{goto o
}
z= *_i32(a,uint32(f))
A=Fn18914(m,b,g,z,f)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
return A
m:b=e
goto n
o:x=Fn18914(m,b,g,0,f)
a=m.M
y=m.ExcPending
if y==0{return x
}
c:return 0
h:i=h
goto i
j:D= *_i32(a,uint32(s))
u=D
goto k
}
func Fn18608(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,e,j,k,l,f,n,o,p,c,q,r,g,s,t int32
var h,d int32
i=m.G0
b=i-16
m.G0=b
e= *_i32(a,uint32(l0)+16)
if e==0{goto c
}
*_i32(a,uint32(b)+12)=e
j= *_i32(a,uint32(l0)+64)
k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l0)+8)
f=Fn18564(m,j,k,b+12,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if f==0{goto d
}
r= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(r)+100)
if g!=0{goto e
}
h=1
f:d=h
b:m.G0=b+16
return d
c:d= -1
goto b
a:return 0
d:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9128128,40,8810397)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=0
Fn17930(m,6,134,c,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=c
goto b
e:s=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,f,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=s
goto f
}
func Fn18710(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,g,d,e,h,i int32
b=Fn18827(m,60,9129249,67)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b:c=Fn18721(m,16,4,9129249,69)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b))=c
if c!=0{goto d
}
Fn18829(m,0,9129249,81)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn18829(m,b,9129249,82)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto c
d: *_i32(a,uint32(b)+48)=256
*_i64(a,uint32(b)+40)=2199023255560
*_i64(a,uint32(b)+28)=68719476744
if l0!=0{goto e
}
d=11597
f: *_i32(a,uint32(b)+8)=d
if l1!=0{goto g
}
e=11598
h: *_i32(a,uint32(b)+4)=e
return b
e:d=l0
goto f
g:e=l1
goto h
}
func Fn18968(m*base.Module,l0 int32)int32{a:=m.M
var b,h,c,d,i,e,f,j,k,g,l,n int32
b=Fn18827(m,8,9131519,259)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c:c= *_i32(a,uint32(l0))
if c==0{goto b
}
d=Fn18840(m,c,9131519,264)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b))=d
if d!=0{goto b
}
g=0
e:Fn18829(m,g,9131519,275)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn18829(m,b,9131519,276)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto d
b:e= *_i32(a,uint32(l0)+4)
if e==0{goto f
}
f=Fn18840(m,e,9131519,269)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+4)=f
if f!=0{goto g
}
k= *_i32(a,uint32(b))
g=k
goto e
f:return b
g:return b
}
func Fn19017(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var b,l,e,i,j,f,c,n,d int32
var o,k,g,h int64
b=0
if l0==b{d=b
goto a
}
l= *_i32(a,uint32(l0)+16)
if l==0{d=b
goto a
}
o= *_i64(a,uint32(l0)+8)
if uint64(o)<uint64(l1){d=b
goto a
}
e= *_i32(a,uint32(l0)+20)
if e==0{c=e
goto b
}
i= *_i32(a,uint32(l0))
if i<2{c=e
goto b
}
k=base.I64_extend_i32_u(i)
j=e
g=k
h=k<<2-4
c:f= *_i32(a,uint32(j+base.I32_wrap_i64(int64(uint64(l1)>>(uint(h)%64)))&15<<2))
if f==0{c=f
goto b
}
if 2<uint64(g){j=f
g=g-1
h=h-4
goto c
}
c=f
b:if c==0{d=b
goto a
}
n= *_i32(a,uint32(c+base.I32_wrap_i64(l1)&15<<2))
d=n
a:return d
}
func Fn19195(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,o,b,p,q,c,r,j,s,t,k,l,u,d int32
var e,v,w,f,x,n int32
_=p
g=108
h=689
i=Fn17222(m,l1,520)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if i==0{d=g
e=h
goto b
}
b=i
c:p=Fn17205(m,b,120,0,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c= *_i32(a,uint32(l0))
if c==0{goto d
}
if c==0{goto e
}
r= *_i32(a,uint32(c))
j=r
f:s= *_i32(a,uint32(j))
if l2==s{n=b
goto g
}
if b==0{goto h
}
t= *_i32(a,uint32(b)+44)
k=t
i:l=Fn17222(m,k,520)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l!=0{b=l
goto c
}
d=g
e=h
b:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9122206,e,8464380)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=0
Fn17930(m,33,d,f,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
n=f
g:return n
a:return 0
d:d=786691
e=694
goto b
e:j=0
goto f
h:k=0
goto i
}
func Fn19207(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var c,a,g,h,i,d,j,k,l,e,n,o,p,q,r,s int32
var f,t,b,u int32
_=n
c=0
a=Fn19191(m,l0,c)
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
k=Fn17464(m,l1,a,l2)
l=m.ExcPending
if l!=0{goto a
}
if k==0{b=c
goto b
}
e=0
n=Fn17205(m,a,11,e,e)
o=m.ExcPending
if o!=0{goto a
}
p=Fn19194(m,l0,a)
q=m.ExcPending
if q!=0{goto a
}
if p!=0{b=1
goto b
}
Fn17928(m)
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9131698,88,8803298)
s=m.ExcPending
if s!=0{goto a
}
f=0
Fn17930(m,33,145,f,f)
t=m.ExcPending
if t!=0{goto a
}
b=0
b:Fn17223(m,a)
u=m.ExcPending
if u==0{return b
}
a:return 0
c:Fn17928(m)
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9131698,78,8803298)
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,33,524321,d,d)
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn19267(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,d,e,o,p,q,r,b,f,s,c,t,u,v int32
var g,h,i,w,x,j,y int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+56)
if e!=0{goto d
}
b=d
e:f= *_i32(a,uint32(b)+44)
if f==0{goto f
}
s= *_i32(a,uint32(l0)+4)
c=0
t=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,s,c,c,c,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0))
g=v
h=t
g:i= *_i32(a,uint32(g)+60)
if i!=0{goto h
}
b:j=h
i:y=m.G0
m.G0=y+32
return j
c:base.Wasm_trap_unreachable()
for{}
d:o= *_i32(a,uint32(l0)+4)
p=m.T0[e].(func(*base.Module,int32)int32)(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto j
}
r= *_i32(a,uint32(l0))
b=r
goto e
a:return 0
j:j=0
goto i
f:g=b
h=1
goto g
h:w= *_i32(a,uint32(l0)+4)
m.T0[i].(func(*base.Module,int32))(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn19347(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,h,i,c,d,j,e,k,q,l,n,f,r,s,t int32
var u,v,w,x,o,g int32
p=m.G0
b=p-16
m.G0=b
if l0==0{goto c
}
h=1
i= *_i32(a,uint32(l2))
if i==0{g=h
goto d
}
c=l2+4
d=i
f:if l1==0{goto a
}
if d==0{goto a
}
j= *_i32(a,uint32(l1))
if j==0{goto a
}
e=l1
k=j
g:q=Fn37990(m,d,k)
a=m.M
if q==0{goto h
}
l=e+20
n= *_i32(a,uint32(l))
if n!=0{e=l
k=n
goto g
}
a:f=0
i:if f==0{goto e
}
*_i32(a,uint32(b)+12)=0
r=Fn18909(m,f,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r==0{goto c
}
t= *_i32(a,uint32(b)+12)
u=Fn19448(m,l0,t)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u!=0{goto e
}
w= *_i32(a,uint32(b)+12)
Fn17305(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c:g=0
d:m.G0=b+16
return g
j:g=h
goto d
e:o= *_i32(a,uint32(c))
if o!=0{c=c+4
d=o
goto f
}
goto j
h:f=e
goto i
b:return 0
}
func Fn19374(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,f,g,h,i,j,k,l,n,o,p,e,q,c int32
b=0
d= *_i32(a,uint32(l0)+36)
if l1|d==b{c=b
goto a
}
f= *_i32(a,uint32(l0)+40)
if l2|f==0{c=b
goto a
}
g= *_i32(a,uint32(l0)+44)
if l3|g==0{c=b
goto a
}
if l1!=0{goto d
}
e:if l2!=0{goto f
}
g:if l3!=0{goto h
}
b:e=1
q= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=q+e
c=e
a:return c
d:Fn17305(m,d)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l0)+36)=l1
i= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=i|4
goto e
}
c:return 0
f:j= *_i32(a,uint32(l0)+40)
Fn17305(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
*_i32(a,uint32(l0)+40)=l2
l= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=l|4
goto g
h:n= *_i32(a,uint32(l0)+44)
Fn17305(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
*_i32(a,uint32(l0)+44)=l3
p= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(l3)+16)=p|4
goto b
goto b
}
func Fn19458(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,b int32
var s,t,u,v,w,x,y int32
_,_=j,q
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0==0{goto c
}
f= *_i32(a,uint32(l0)+4)
if f!=0{goto d
}
e:n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+36)
q=m.T0[p].(func(*base.Module,int32)int32)(m,n)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f:b= *_i32(a,uint32(l0)+36)
if b!=0{goto g
}
h:Fn19451(m,b,11918)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+4)
Fn19473(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+24)
Fn18829(m,v,9134088,594)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn18937(m,l0+40)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i:y=m.G0
m.G0=y+32
return
b:base.Wasm_trap_unreachable()
for{}
c:goto i
d:g= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+88)
j=m.T0[i].(func(*base.Module,int32)int32)(m,g)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+4)
if l!=0{goto f
}
goto e
a:return
g: *_i32(a,uint32(b)+24)=11917
goto h
}
func Fn19513(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,d,k,e,r,f,l,g,h,s,n,t,o,b,i,p int32
var u,v,w,x,q,y,z,A,B,C,j int32
if l1!=1{j=0
goto c
}
switch l3-1{case 0:goto d
default:case 2:goto e
}
B=Fn19509(m,l0,l2,l3,l5,l6)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=base.B2i32(B!=0)
c:return j
d:z=Fn19511(m,l0,l2,l5,l6)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return base.B2i32(z!=0)
e:c=9302017
d=0
Fn37763(m)
a=m.M
k=Fn37989(m,c,61)
a=m.M
if c==k{goto f
}
e=k-c
r=int32(*_u8(a,uint32(e)+uint32(_consts[116])))
if r!=0{b=d
goto b
}
f= *(*int32)(unsafe.Add(a,_consts[50]))
if f==0{b=d
goto b
}
l= *_i32(a,uint32(f))
if l==0{b=d
goto b
}
g=l
h=f+4
g:s=Fn38000(m,c,g,e)
a=m.M
if s==0{goto h
}
i:o= *_i32(a,uint32(h))
if o!=0{g=o
h=h+4
goto g
}
b=d
b:i=b
j:if i==0{goto k
}
p=i
l:u=Fn19511(m,l0,p,l5,l6)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{j=1
goto c
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9131829,70,8430141)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
q=0
Fn17930(m,11,104,q,q)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
f:i=0
goto j
m:b=n+1
goto b
h:n=g+e
t=int32(*_u8(a,uint32(n)))
if t==61{goto m
}
goto i
k:p=8779494
goto l
a:return 0
}
func Fn19631(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,g,b,h,i,j,k,c,l,n,o,p,f,q int32
if l0!=0{goto d
}
e:e=Fn17054(m,4)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if e!=0{b=e
goto b
}
c=0
f:if l0!=0{goto g
}
c:Fn17052(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9124696,176,8987934)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn17930(m,39,524301,f,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
b:h= *_i32(a,uint32(l1))
i=Fn17049(m,b,h,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{c=b
goto f
}
k= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=k+l2
if l0!=0{goto i
}
j:return b
d:d= *_i32(a,uint32(l0))
if d!=0{b=d
goto b
}
goto e
a:return 0
i: *_i32(a,uint32(l0))=b
goto j
g:l= *_i32(a,uint32(l0))
if l==c{goto h
}
goto c
goto c
}
func Fn19732(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,h,b,i,e,j,k,g,f int32
_=i
a= *(*int32)(unsafe.Add(c,uint32(l1)+132))
d=a&2
if l2!=0{goto c
}
if d==0{goto d
}
k= *(*int32)(unsafe.Add(c,uint32(l1)+136))
g=1
f=int32(uint32(k)>>(uint(g)%32))&g
a:return f
c:if d==0{goto e
}
h=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+136)))
if h&4==0{return 0
}
e:if a&1!=0{goto f
}
b=8256
i=base.B2i32(a&b==b)
if a&b==b{goto g
}
e=4
h:if a&b==b{f=e
goto a
}
if d!=0{f=e
goto a
}
if a&8==0{goto b
}
j=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+144)))
if j&7==0{goto b
}
return 5
f:return int32(uint32(a)>>4)&1
g:e=3
goto h
b:return 0
d:return 1
}
func Fn19879(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,h,i,c,j,k,l,d,n,e,o,p,q,r,s int32
var f int32
b=Fn17099(m,24362680)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{goto c
}
if l0==0{goto b
}
k= *_i32(a,uint32(b))
Fn17014(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=Fn19072(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b))=d
if d==0{goto b
}
if l1!=0{goto d
}
e=0
e: *_i32(a,uint32(b)+4)=e
o= *_i32(a,uint32(l2)+8)
p= *_i32(a,uint32(l2))
q=Fn17049(m,b+8,o,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
f=b
f:return f
a:return 0
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9135135,218,9269699)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,11,524301,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
b:Fn19975(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
goto f
d:e=255
goto e
}
func Fn19914(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,d,r,s,t,u,k,l,b,e,v,w,x,y,n,o int32
var c,f,g,z,p,A,B,q,C,D,h,i int32
j=0
d=Fn18389(m,l0,l2,-1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if 0<=d{goto e
}
b=j
f:e=Fn18389(m,l1,l2,-1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if 0<=e{goto g
}
c=j
h:if b|c==0{goto i
}
f=0
if b==f{i=f
goto b
}
if c==0{i=f
goto b
}
g= *_i32(a,uint32(b))
z= *_i32(a,uint32(c))
p=g-z
if p!=0{h=p
goto c
}
if g!=0{goto j
}
d:C= *_i32(a,uint32(b)+4)
D= *_i32(a,uint32(c)+4)
h=C-D
c:i=base.B2i32(h==0)
b:return i
a:return 0
e:s=Fn18389(m,l0,l2,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!= -1{goto k
}
u= *_i32(a,uint32(l0)+28)
k=Fn19877(m,u,d)
a=m.M
if k!=0{goto l
}
l=0
m:b=l
goto f
k:return 0
l:l=k+8
goto m
g:w=Fn18389(m,l1,l2,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!= -1{goto n
}
y= *_i32(a,uint32(l1)+28)
n=Fn19877(m,y,e)
a=m.M
if n!=0{goto o
}
o=0
p:c=o
goto h
n:return 0
o:o=n+8
goto p
i:return 1
j:A= *_i32(a,uint32(b)+8)
B= *_i32(a,uint32(c)+8)
q=Fn37983(m,A,B,g)
a=m.M
if q!=0{h=q
goto c
}
goto d
goto d
}
func Fn20664(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var k,e,a,c,f,g,d,h,i int32
var l,n,j int64
k=m.G0
e=k-16
a=0
for{l=int64(*(*uint32)(unsafe.Add(b,uint32(l1+a))))
n=int64(*(*uint32)(unsafe.Add(b,uint32(l0+a))))
j=l*n
c=base.I32_wrap_i64(int64(uint64(j*4236238847&4294967295*8380417+j)>>32))
f=c-8380417
g= -1
d=f&(c^g)>>31
*(*int32)(unsafe.Add(b,uint32(e)+8))=d
h=d^g
*(*int32)(unsafe.Add(b,uint32(e)+12))=h
*(*int32)(unsafe.Add(b,uint32(l2+a)))=f&h|c&d
i=a+4
if i!=1024{a=i
continue
}
break
break
}
return
}
func Fn20669(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,c,b,h,d,i,e,j,k,l,n,o int32
f=l2-1457
if uint32(f)<=2{goto d
}
c=0
e:if c==0{goto b
}
b=Fn18827(m,192,9118877,93)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+156)=3
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=l0
d=Fn18003(m,l0,9369189,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+8)=d
e=Fn18003(m,l0,9380554,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+12)=e
if d==0{goto c
}
if e==0{goto c
}
return b
b:return 0
d:g= *_i32(a,uint32(f<<2)+uint32(_consts[117]))
c=g
goto e
a:return 0
c:Fn17981(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17981(m,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn20670(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn18829(m,b,9118877,144)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn20677(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var e,f,g,c,a,h,i,j,k,l,n,o,p,q,r,d int32
e=l5
f=0
g=m.G0
c=g-16
m.G0=c
a=Fn17984(m)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if a==0{d=f
goto c
}
i=Fn17987(m,a,l0,0)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto b
}
k=Fn17992(m,a,l1,64)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto b
}
if l2==0{goto d
}
if 255<uint32(e){goto b
}
*(*uint8)(unsafe.Add(b,uint32(c)+15))=uint8(e)
*(*uint8)(unsafe.Add(b,uint32(c)+14))=uint8(base.B2i32(l3!=0))
n=Fn17992(m,a,c+14,2)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
p=Fn17992(m,a,l4,e)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto b
}
d=a
c:m.G0=c+16
return d
a:return 0
b:Fn17985(m,a)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
d=f
goto c
d:d=a
goto c
}
func Fn21010(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,b,d,h,f,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,e,z int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=c
d=Fn17069(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d==0{e=c
goto b
}
f=b+12
if f!=0{goto c
}
d:j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(j))
l=Fn19065(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l2)+260)
p= *_i32(a,uint32(o)+12)
if l!=p{goto e
}
f:w= *_i32(a,uint32(l2))
if w!=0{}
g:x=Fn18185(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=x
b:Fn17071(m,d)
a=m.M
z=m.ExcPending
if z==0{m.G0=b+16
return e
}
a:return 0
c:i= *_i32(a,uint32(d)+4)
*_i32(a,uint32(f))=i
goto d
e:q= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(q))
s=Fn19065(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=408{e=c
goto b
}
u= *_i32(a,uint32(l2)+260)
v= *_i32(a,uint32(u)+12)
if v!=1172{e=c
goto b
}
goto f
goto g
}
func Fn21014(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,b,d,h,f,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,e,z int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=c
d=Fn17069(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d==0{e=c
goto b
}
f=b+12
if f!=0{goto c
}
d:j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(j))
l=Fn19065(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l2)+260)
p= *_i32(a,uint32(o)+12)
if l!=p{goto e
}
f:w= *_i32(a,uint32(l2))
if w!=0{}
g:x=Fn18240(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=x
b:Fn17071(m,d)
a=m.M
z=m.ExcPending
if z==0{m.G0=b+16
return e
}
a:return 0
c:i= *_i32(a,uint32(d)+4)
*_i32(a,uint32(f))=i
goto d
e:q= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(q))
s=Fn19065(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=408{e=c
goto b
}
u= *_i32(a,uint32(l2)+260)
v= *_i32(a,uint32(u)+12)
if v!=1172{e=c
goto b
}
goto f
goto g
}
func Fn21032(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,b,d,h,f,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,e,z int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=c
d=Fn17069(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d==0{e=c
goto b
}
f=b+12
if f!=0{goto c
}
d:j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(j))
l=Fn19065(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l2)+260)
p= *_i32(a,uint32(o)+12)
if l!=p{goto e
}
f:w= *_i32(a,uint32(l2))
if w!=0{}
g:x=Fn19355(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=x
b:Fn17071(m,d)
a=m.M
z=m.ExcPending
if z==0{m.G0=b+16
return e
}
a:return 0
c:i= *_i32(a,uint32(d)+4)
*_i32(a,uint32(f))=i
goto d
e:q= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(q))
s=Fn19065(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=408{e=c
goto b
}
u= *_i32(a,uint32(l2)+260)
v= *_i32(a,uint32(u)+12)
if v!=1172{e=c
goto b
}
goto f
goto g
}
func Fn21090(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var g,h,i,b,c,d,j,k,l,e,n,o,p,q,r,s int32
var f int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
b=i-16
m.G0=b
c=0
*_i32(a,uint32(b)+12)=c
d=m.T0[l5].(func(*base.Module,int32,int32,int32)int32)(m,l1,b+12,l6)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d<=0{goto c
}
o= *_i32(a,uint32(b)+12)
p=Fn17210(m,l0,o,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+12)
Fn18829(m,r,9118415,396)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=base.B2i32(0<p)
d:m.G0=b+16
return f
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9118415,391,8700783)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn17930(m,57,524345,e,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=c
goto d
}
func Fn21133(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,j,k,l,b,e,n,o,p,q,r,f,g,d,s,t int32
var u,h,v,i int32
c=0
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
b=l-16
m.G0=b
*_i32(a,uint32(b)+12)=0
e= -1
*_i32(a,uint32(b)+8)=e
if l4!=0{goto c
}
f=e
g=c
d:d=Fn21388(m,l1,l2,g,f,l5,l6)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if d!=0{goto e
}
h=c
f:Fn19998(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=h
g:m.G0=b+16
return i
b:base.Wasm_trap_unreachable()
for{}
c:n= *_i32(a,uint32(l6)+4)
o=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,n,b+12,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{i=c
goto g
}
q= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(b)+8)
f=r
g=q
goto d
a:return 0
e:t=Fn17449(m,11772,l0,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=t
goto f
}
func Fn21630(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o int32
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
Fn18831(m,e,f,9130811,98)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+20)
i= *_i32(a,uint32(l0)+24)
Fn18831(m,h,i,9130811,99)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+32)
l= *_i32(a,uint32(l0)+36)
Fn18831(m,k,l,9130811,100)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
b=0
*_i64(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
Fn18829(m,l0,9130811,88)
a=m.M
o=m.ExcPending
if o==0{goto c
}
a:return
}
func Fn21740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var e,c,a,f,d,g,h,i int32
if l0==0{goto b
}
e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=e
c:if l1&7!=0{goto d
}
e:return 0
b:c=0
goto c
d:a=Fn18827(m,76,9121857,554)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if a!=0{goto f
}
g:g=Fn21742(m,a,l2)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto h
}
Fn18829(m,a,9121857,576)
b=m.M
i=m.ExcPending
if i==0{goto e
}
a:return 0
f:d=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=d
*(*int64)(unsafe.Add(b,uint32(a)+16))=962072676352
*(*int32)(unsafe.Add(b,uint32(a)))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
*(*int32)(unsafe.Add(b,uint32(a)+48))=d
*(*int32)(unsafe.Add(b,uint32(a)+32))= -1
*(*int32)(unsafe.Add(b,uint32(a)+72))=l3
*(*int64)(unsafe.Add(b,uint32(a)+40))= -4294967294
*(*int32)(unsafe.Add(b,uint32(a)+36))=base.B2i32(l3==4096)
goto g
h:return a
}
func Fn21767(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aA,aB,b,bR,j,k,l,bS,aC,bT,n,e,aD,aE,aF,o int32
var aG,aH,p,q,aI,aJ,r,s,aK,t,u,aL,v,w,aM,aN int32
var aO,aP,aQ,aR,aS,aT,bU,x,aU,aV,y,aW,z,A,aX,B int32
var C,aY,D,E,aZ,a0,F,a1,c,G,H,I,bV,a2,bW,J int32
var f,a3,a4,a5,K,a6,a7,L,N,a8,a9,O,P,ba,Q,R int32
var bb,S,T,bc,bd,be,bf,bg,bh,bi,bj,bX,U,bk,bl,V int32
var bm,W,X,bn,Y,Z,bo,aa,ab,bp,bq,ac,d,ad,ae,af int32
var bY,br,bZ,ag,g,bs,bt,bu,ah,bv,bw,ai,aj,bx,by,ak int32
var al,bz,am,an,bA,ao,ap,bB,bC,bD,bE,bF,bG,bH,bI,b0 int32
var aq,bJ,bK,ar,bL,as,at,bM,au,av,bN,aw,ax,bO,bP,ay int32
var h,i,b1,b2,az,b3,bQ int32
aA=114
aB=25
b= *_i32(a,uint32(l0)+8)
if b==0{h=aB
i=aA
goto a
}
bR= *_i32(a,uint32(l0)+12)
if bR==0{h=aB
i=aA
goto a
}
j=0
k= *_i32(a,uint32(b)+4)
l=k-1
bS=int32(*_u8(a,uint32(b)+16))
if bS&4!=0{goto f
}
if k==0{goto g
}
bU= *_i32(a,uint32(b))
x= *_i32(a,uint32(bU+l<<2))
aU=0
aV=16
y=int32(uint32(x)>>(uint(aV)%32))
if y!=0{goto h
}
aW=aU
i:if y!=0{goto j
}
z=x
k:A=int32(uint32(z)>>8)
if A!=0{goto l
}
aX=0
m:if A!=0{goto n
}
B=z
o:C=int32(uint32(B)>>4)
if C!=0{goto p
}
aY=0
q:if C!=0{goto r
}
D=B
s:E=int32(uint32(D)>>2)
if E!=0{goto t
}
aZ=0
u:if E!=0{goto v
}
a0=D
w:F=l<<5|base.B2i32(x!=aU)|aW|aX|aY|aZ+base.B2i32(1<uint32(a0))
c:if 10000<F{goto x
}
a1=1
c= *_i32(a,uint32(l0)+12)
G=0
H= *_i32(a,uint32(c)+4)
I=H-a1
bV=int32(*_u8(a,uint32(c)+16))
if bV&4!=0{goto y
}
if H==0{goto z
}
bX= *_i32(a,uint32(c))
U= *_i32(a,uint32(bX+I<<2))
bk=0
bl=16
V=int32(uint32(U)>>(uint(bl)%32))
if V!=0{goto A
}
bm=bk
B:if V!=0{goto C
}
W=U
D:X=int32(uint32(W)>>8)
if X!=0{goto E
}
bn=0
F:if X!=0{goto G
}
Y=W
H:Z=int32(uint32(Y)>>4)
if Z!=0{goto I
}
bo=0
J:if Z!=0{goto K
}
aa=Y
L:ab=int32(uint32(aa)>>2)
if ab!=0{goto M
}
bp=0
N:if ab!=0{goto O
}
bq=aa
P:ac=I<<5|base.B2i32(U!=bk)|bm|bn|bo|bp+base.B2i32(1<uint32(bq))
d:d= *_i32(a,uint32(l0)+8)
ad=0
ae= *_i32(a,uint32(d)+4)
af=ae-1
bY=int32(*_u8(a,uint32(d)+16))
if bY&4!=0{goto Q
}
if ae==0{goto R
}
b0= *_i32(a,uint32(d))
aq= *_i32(a,uint32(b0+af<<2))
bJ=0
bK=16
ar=int32(uint32(aq)>>(uint(bK)%32))
if ar!=0{goto S
}
bL=bJ
T:if ar!=0{goto U
}
as=aq
V:at=int32(uint32(as)>>8)
if at!=0{goto W
}
bM=0
X:if at!=0{goto Y
}
au=as
Z:av=int32(uint32(au)>>4)
if av!=0{goto aa
}
bN=0
ab:if av!=0{goto ac
}
aw=au
ad:ax=int32(uint32(aw)>>2)
if ax!=0{goto ae
}
bO=0
af:if ax!=0{goto ag
}
bP=aw
ah:ay=af<<5|base.B2i32(aq!=bJ)|bL|bM|bN|bO+base.B2i32(1<uint32(bP))
e:if ac<ay{bQ=a1
goto ai
}
h=37
i=102
a:Fn17928(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
Fn17929(m,9128228,h,8569697)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
az=0
Fn17930(m,10,i,az,az)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
*_i32(a,uint32(l1))=2048
bQ=az
ai:return bQ
f:aC= *_i32(a,uint32(b)+8)
if 0<aC{goto aj
}
aS=j
ak:if k!=0{goto al
}
aT=0
am:F=aT
goto c
aj:bT= *_i32(a,uint32(b))
n=bT
e=l
aD=j
aE=aC
aF=j
an:if e!=0{goto ao
}
o= -1
ap:aG=0
aH=16
p= *_i32(a,uint32(n))
q=int32(uint32(p)>>(uint(aH)%32))
if q!=0{goto aq
}
aI=aG
ar:aJ=0
if q!=0{goto as
}
r=p
at:s=int32(uint32(r)>>8)
if s!=0{goto au
}
aK=aJ
av:if s!=0{goto aw
}
t=r
ax:u=int32(uint32(t)>>4)
if u!=0{goto ay
}
aL=0
az:if u!=0{goto aA
}
v=t
aB:w=int32(uint32(v)>>2)
if w!=0{goto aC
}
aM=0
aD:if w!=0{goto aE
}
aN=v
aF:if e!=0{goto aG
}
aO=aI|base.B2i32(p!=aJ)|aK|aL|aM+base.B2i32(1<uint32(aN))
aH:aP=(o^-1)&32+aD+aO
aQ=1
aR=aE-aQ
if aR!=0{n=n+4
e=e-aQ
aD=aP
aE=aR
aF=o
goto an
}
aS=aP
goto ak
ao:o=aF
goto ap
aq:aI=aH
goto ar
as:r=q
goto at
au:aK=8
goto av
aw:t=s
goto ax
ay:aL=4
goto az
aA:v=u
goto aB
aC:aM=2
goto aD
aE:aN=w
goto aF
aG:aO=aG
goto aH
al:aT=aS
goto am
g:F=0
goto c
h:aW=aV
goto i
j:z=y
goto k
l:aX=8
goto m
n:B=A
goto o
p:aY=4
goto q
r:D=C
goto s
t:aZ=2
goto u
v:a0=E
goto w
x:h=31
i=103
goto a
y:a2= *_i32(a,uint32(c)+8)
if 0<a2{goto aI
}
bi=G
aJ:if H!=0{goto aK
}
bj=0
aL:ac=bj
goto d
aI:bW= *_i32(a,uint32(c))
J=bW
f=I
a3=G
a4=a2
a5=G
aM:if f!=0{goto aN
}
K= -1
aO:a6=0
a7=16
L= *_i32(a,uint32(J))
N=int32(uint32(L)>>(uint(a7)%32))
if N!=0{goto aP
}
a8=a6
aQ:a9=0
if N!=0{goto aR
}
O=L
aS:P=int32(uint32(O)>>8)
if P!=0{goto aT
}
ba=a9
aU:if P!=0{goto aV
}
Q=O
aW:R=int32(uint32(Q)>>4)
if R!=0{goto aX
}
bb=0
aY:if R!=0{goto aZ
}
S=Q
a0:T=int32(uint32(S)>>2)
if T!=0{goto a1
}
bc=0
a2:if T!=0{goto a3
}
bd=S
a4:if f!=0{goto a5
}
be=a8|base.B2i32(L!=a9)|ba|bb|bc+base.B2i32(1<uint32(bd))
a6:bf=(K^-1)&32+a3+be
bg=1
bh=a4-bg
if bh!=0{J=J+4
f=f-bg
a3=bf
a4=bh
a5=K
goto aM
}
bi=bf
goto aJ
aN:K=a5
goto aO
aP:a8=a7
goto aQ
aR:O=N
goto aS
aT:ba=8
goto aU
aV:Q=P
goto aW
aX:bb=4
goto aY
aZ:S=R
goto a0
a1:bc=2
goto a2
a3:bd=T
goto a4
a5:be=a6
goto a6
aK:bj=bi
goto aL
z:ac=0
goto d
A:bm=bl
goto B
C:W=V
goto D
E:bn=8
goto F
G:Y=X
goto H
I:bo=4
goto J
K:aa=Z
goto L
M:bp=2
goto N
O:bq=ab
goto P
Q:br= *_i32(a,uint32(d)+8)
if 0<br{goto a7
}
bH=ad
a8:if ae!=0{goto a9
}
bI=0
ba:ay=bI
goto e
a7:bZ= *_i32(a,uint32(d))
ag=bZ
g=af
bs=ad
bt=br
bu=ad
bb:if g!=0{goto bc
}
ah= -1
bd:bv=0
bw=16
ai= *_i32(a,uint32(ag))
aj=int32(uint32(ai)>>(uint(bw)%32))
if aj!=0{goto be
}
bx=bv
bf:by=0
if aj!=0{goto bg
}
ak=ai
bh:al=int32(uint32(ak)>>8)
if al!=0{goto bi
}
bz=by
bj:if al!=0{goto bk
}
am=ak
bl:an=int32(uint32(am)>>4)
if an!=0{goto bm
}
bA=0
bn:if an!=0{goto bo
}
ao=am
bp:ap=int32(uint32(ao)>>2)
if ap!=0{goto bq
}
bB=0
br:if ap!=0{goto bs
}
bC=ao
bt:if g!=0{goto bu
}
bD=bx|base.B2i32(ai!=by)|bz|bA|bB+base.B2i32(1<uint32(bC))
bv:bE=(ah^-1)&32+bs+bD
bF=1
bG=bt-bF
if bG!=0{ag=ag+4
g=g-bF
bs=bE
bt=bG
bu=ah
goto bb
}
bH=bE
goto a8
bc:ah=bu
goto bd
be:bx=bw
goto bf
bg:ak=aj
goto bh
bi:bz=8
goto bj
bk:am=al
goto bl
bm:bA=4
goto bn
bo:ao=an
goto bp
bq:bB=2
goto br
bs:bC=ap
goto bt
bu:bD=bv
goto bv
a9:bI=bH
goto ba
R:ay=0
goto e
S:bL=bK
goto T
U:as=ar
goto V
W:bM=8
goto X
Y:au=at
goto Z
aa:bN=4
goto ab
ac:aw=av
goto ad
ae:bO=2
goto af
ag:bP=ax
goto ah
b:return 0
}
func Fn21802(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,k,l,n,o,g,d,h,p,i,j,b,q,c,r,s int32
var t,u,v,w,x,y,z,A,e int32
if l0==0{goto f
}
f=1
if l1==0{e=f
goto b
}
k= *_i32(a,uint32(l1))
if k==0{e=f
goto b
}
l= *_i32(a,uint32(l0)+8)
n=Fn17787(m,l,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto g
}
if l1==0{goto c
}
g= *_i32(a,uint32(l1))
if g==0{goto c
}
d=l1
h=g
h:p=Fn37990(m,8414207,h)
a=m.M
if p==0{goto i
}
i=d+20
j= *_i32(a,uint32(i))
if j!=0{d=i
h=j
goto h
}
c:b=0
j:if b!=0{goto k
}
d:z=Fn17720(m,l0,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=z
b:return e
f:return 0
a:return 0
g:return 0
i:b=d
goto j
k:q= *_i32(a,uint32(l0)+44)
c=Fn17281(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c==0{goto e
}
s= *_i32(a,uint32(b)+4)
if s!=5{goto e
}
t= *_i32(a,uint32(b)+8)
u= *_i32(a,uint32(b)+12)
v=Fn17747(m,l0,t,u,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto l
}
e:Fn17285(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
l:Fn17285(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto d
goto d
}
func Fn21804(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var e,c,j,f,g,h,k,b,l,i,n,a int32
e=0
if l0==e{a=e
goto a
}
if l1&135==0{goto d
}
if l1&2!=0{goto e
}
h=1
if l1&h==0{goto f
}
g:k= *(*int32)(unsafe.Add(d,uint32(l0)+16))
b=base.B2i32(k!=0)
b:l=base.B2i32(l1&4==0)
i=l&b
if l1&4==0{a=i
goto a
}
if b!=0{goto c
}
a=i
a:return a
d:return 1
c:n= *(*int32)(unsafe.Add(d,uint32(l0)+8))
a=base.B2i32(n!=0)
goto a
f:if l1&4==0{a=h
goto a
}
goto c
e:c=0
j=base.B2i32(l1&1==c)
f= *(*int32)(unsafe.Add(d,uint32(l0)+12))
g=j&base.B2i32(f!=c)
if l1&1==c{b=g
goto b
}
if f!=0{goto g
}
b=g
goto b
}
func Fn21929(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,c,g,h,i,b,j,k,l,n,o,p,q,r,s,d int32
var e,t int32
if l0==0{goto b
}
f= *_i32(a,uint32(l0)+8)
if f&3==2{goto b
}
c= *_i32(a,uint32(l0)+80)
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l0)+12)
b=Fn21914(m,g,h,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b==0{goto b
}
k=int32(*_u8(a,uint32(l0)+8))
if k&3==0{goto d
}
if c==0{goto e
}
o=Fn20911(m,c,64,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto c
}
q=Fn20916(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn18832(m,c,64)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=q
f:e=0
*_i32(a,uint32(l0)+80)=e
if d==e{goto c
}
return b
b:return 0
a:return 0
d:return b
c:Fn20907(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
e:l=Fn20916(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=l
goto f
}
func Fn21988(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,d,h,e,i,j,k,l,n,f,o,p,c int32
var q,r,s,t int64
b=0
g=m.G0
d=g-16
m.G0=d
*_i32(a,uint32(d)+12)=b
if l1&131==b{c=b
goto a
}
if l0==0{c=b
goto a
}
h= *_i32(a,uint32(l0)+88)
if l1&128==0{goto b
}
e=l0+48
i= *_i32(a,uint32(l0)+4)
j=Fn19350(m,e,d+12,l2,i)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if j==0{c=b
goto a
}
if h&61440==4096{goto b
}
if e==0{goto d
}
l= *_i32(a,uint32(l0+64))
n= *(*int32)(unsafe.Add(a,_consts[118]))
q= *_i64(a,uint32(e))
r= *(*int64)(unsafe.Add(a,_consts[119]))
s= *_i64(a,uint32(l0+56))
t= *(*int64)(unsafe.Add(a,_consts[120]))
f=base.B2i32(base.I64_extend_i32_u(l^n)|(q^r|(s^t))==0)
e:if f==0{c=b
goto a
}
b:if l1&3==0{goto f
}
o=Fn19346(m,l0,l2,l1&1)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
c=base.B2i32(o!=0)
a:m.G0=d+16
return c
c:return 0
d:f=1
goto e
f:c=1
goto a
}
func Fn22230(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,g,h,i,j,k,l,d,n,e,o,p,q,r,b,f int32
var s int32
c=0
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
if l0==0{b=c
goto b
}
if l1==0{goto d
}
e= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l1)+80)=e+1
if base.B2i32(0<e)==0{b=c
goto b
}
o= *_i32(a,uint32(l0)+8)
Fn18226(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+8)=l1
e: *_i32(a,uint32(l0)+12)=l4
q=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,l0,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=base.B2i32(q!=0)
b:f=b
f:s=m.G0
m.G0=s+32
return f
c:base.Wasm_trap_unreachable()
for{}
d:j= *_i32(a,uint32(l0)+8)
if j!=0{goto e
}
Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9130168,297,8498742)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,57,114,d,d)
a=m.M
n=m.ExcPending
if n==0{f=0
goto f
}
a:return 0
}
func Fn22297(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,g,h,i,j,k,l,d,n,e,o,p,q,r,b,f int32
var s int32
c=0
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
if l0==0{b=c
goto b
}
if l1==0{goto d
}
e= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=e+1
if base.B2i32(0<e)==0{b=c
goto b
}
o= *_i32(a,uint32(l0)+8)
Fn17726(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+8)=l1
e: *_i32(a,uint32(l0)+12)=l4
q=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,l0,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=base.B2i32(q!=0)
b:f=b
f:s=m.G0
m.G0=s+32
return f
c:base.Wasm_trap_unreachable()
for{}
d:j= *_i32(a,uint32(l0)+8)
if j!=0{goto e
}
Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9130021,309,8498740)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,57,114,d,d)
a=m.M
n=m.ExcPending
if n==0{f=0
goto f
}
a:return 0
}
func Fn22309(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,b,j,k,c,f,l,n,o,p,q,g,r,s,e int32
var h,t,u int64
d=0
i=m.G0
b=i-80
m.G0=b
if l0==d{e=d
goto a
}
j= *_i32(a,uint32(l0)+336)
if j==0{e=d
goto a
}
k=int32(*_u8(a,uint32(l0)+16))
if k&1!=0{e=d
goto a
}
c=b+32
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8909969
f=b+12
*_i32(a,uint32(f)+16)=0
h=0
*_i64(a,uint32(f)+8)=h
*_i64(a,uint32(f))=h
l= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=l
t= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=t
u= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=u
n=Fn22302(m,l0,b+32)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{goto c
}
g=0
d:r=int32(*_u8(a,uint32(l0)+16))
s=r|2
*_u8(a,uint32(l0)+16)=uint8(s)
e=g
a:m.G0=b+80
return e
b:return 0
c:p=Fn22303(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
g=p
goto d
}
func Fn22539(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,f,c,d,g,h,i,j,k,l int32
if l0!=0{}
b=Fn18827(m,584,9130118,95)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c:if l0==0{goto e
}
f= *_i32(a,uint32(l0)+4)
c=f
f: *_i32(a,uint32(b)+312)=c
if l2!=0{goto g
}
b: *_i32(a,uint32(b)+304)=1
*_i32(a,uint32(b)+320)=l1
return b
e:c=0
goto f
h:h= *_i32(a,uint32(b)+4)
Fn20891(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,0,9130118,83)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18832(m,b+268,32)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn18829(m,b,9130118,85)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto d
g:d=Fn18840(m,l2,9130118,100)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+316)=d
if d==0{goto h
}
goto b
goto b
}
func Fn22575(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,h,c,i,j,k,l,n,o,p,q,r,e,f,g,s int32
var t,u,d int32
b=0
h=m.G0
c=h-80
m.G0=c
*_i32(a,uint32(c)+12)=b
if l0==b{d=b
goto a
}
i= *_i32(a,uint32(l0)+328)
if i==0{d=b
goto a
}
j= *_i32(a,uint32(l0)+324)
k=Fn18082(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if uint32(k-65)<4294967232{d=b
goto a
}
n=Fn22573(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n==0{d=b
goto a
}
p= *_i32(a,uint32(l0)+328)
q=Fn17994(m,p,c+16,c+12)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{d=b
goto a
}
e= *_i32(a,uint32(l0)+332)
f= *_i32(a,uint32(c)+12)
if e!=f{goto c
}
g=0
d:if g!=0{d=b
goto a
}
s= *_i32(a,uint32(l0)+8)
t=Fn22564(m,c+16,f,l1,l2,s)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
d=t
a:m.G0=c+80
return d
b:return 0
c:g=e
goto d
}
func Fn22612(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e int32
var f,g,h,i,j,k,l,n,o,p,q,r int64
d=0
for{b=l1+d
c=l0+d
f=int64(*_u8(a,uint32(c)+7))
*_u8(a,uint32(b))=uint8(f)
g=int64(*_u16(a,uint32(c)+6))
*_u8(a,uint32(b+1))=uint8(g)
h= *_i64(a,uint32(c))
i=int64(uint64(h)>>40)
*_u8(a,uint32(b+2))=uint8(i)
j=int64(*_u32(a,uint32(c)+4))
*_u8(a,uint32(b+3))=uint8(j)
k= *_i64(a,uint32(c))
l=int64(uint64(k)>>24)
*_u8(a,uint32(b+4))=uint8(l)
n= *_i64(a,uint32(c))
o=int64(uint64(n)>>16)
*_u8(a,uint32(b+5))=uint8(o)
p= *_i64(a,uint32(c))
q=int64(uint64(p)>>8)
*_u8(a,uint32(b+6))=uint8(q)
r= *_i64(a,uint32(c))
*_u8(a,uint32(b+7))=uint8(r)
e=d+8
if e!=64{d=e
continue
}
break
break
}
return
}
func Fn22628(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var g,c,d,e,a,p,h,i,j,k,l,n,f,q,o int32
g=l0+128
if 1073741824<=uint32(l3){c=l1
d=l2
e=l3
for{a=1073741824
p=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
h=1
Fn22625(m,d,c,a,g,l0+32,int32(uint32(p)>>(uint(h)%32))&h)
b=m.M
i=c+a
j=d+a
k=e-a
if e<a{c=i
d=j
e=k
continue
}
break
break
}
l=i
n=j
f=k
}else{l=l1
n=l2
f=l3
}
if f!=0{q=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
o=1
Fn22625(m,n,l,f,g,l0+32,int32(uint32(q)>>(uint(o)%32))&o)
b=m.M
}else{}
return 1
}
func Fn22643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var g,c,d,e,a,p,h,i,j,k,l,n,f,q,o int32
g=l0+128
if 1073741824<=uint32(l3){c=l1
d=l2
e=l3
for{a=1073741824
p=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
h=1
Fn22640(m,d,c,a,g,l0+32,int32(uint32(p)>>(uint(h)%32))&h)
b=m.M
i=c+a
j=d+a
k=e-a
if e<a{c=i
d=j
e=k
continue
}
break
break
}
l=i
n=j
f=k
}else{l=l1
n=l2
f=l3
}
if f!=0{q=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
o=1
Fn22640(m,n,l,f,g,l0+32,int32(uint32(q)>>(uint(o)%32))&o)
b=m.M
}else{}
return 1
}
func Fn22693(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var g,c,d,e,a,p,h,i,j,k,l,n,f,q,o int32
g=l0+128
if 1073741824<=uint32(l3){c=l1
d=l2
e=l3
for{a=1073741824
p=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
h=1
Fn22689(m,d,c,a,g,l0+32,int32(uint32(p)>>(uint(h)%32))&h)
b=m.M
i=c+a
j=d+a
k=e-a
if e<a{c=i
d=j
e=k
continue
}
break
break
}
l=i
n=j
f=k
}else{l=l1
n=l2
f=l3
}
if f!=0{q=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
o=1
Fn22689(m,n,l,f,g,l0+32,int32(uint32(q)>>(uint(o)%32))&o)
b=m.M
}else{}
return 1
}
func Fn22718(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var g,c,d,e,a,p,h,i,j,k,l,n,f,q,o int32
g=l0+128
if 1073741824<=uint32(l3){c=l1
d=l2
e=l3
for{a=1073741824
p=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
h=1
Fn22713(m,d,c,a,g,l0+32,int32(uint32(p)>>(uint(h)%32))&h)
b=m.M
i=c+a
j=d+a
k=e-a
if e<a{c=i
d=j
e=k
continue
}
break
break
}
l=i
n=j
f=k
}else{l=l1
n=l2
f=l3
}
if f!=0{q=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
o=1
Fn22713(m,n,l,f,g,l0+32,int32(uint32(q)>>(uint(o)%32))&o)
b=m.M
}else{}
return 1
}
func Fn22763(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var g,c,d,e,p,h,q,a,i,j,k,l,n,f,r,o int32
var s int32
g=l0+128
if 1073741824<=uint32(l3){goto c
}
l=l1
n=l2
f=l3
d:if f!=0{goto e
}
a:return 1
c:c=l1
d=l2
e=l3
f:p=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
h=1
Fn22756(m,d,c,1073741824,g,l0+32,int32(uint32(p)>>(uint(h)%32))&h)
b=m.M
q=m.ExcPending
if q!=0{goto b
}
a=1073741824
i=c+a
j=d+a
k=e-a
if e<a{c=i
d=j
e=k
goto f
}
l=i
n=j
f=k
goto d
b:return 0
e:r=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
o=1
Fn22756(m,n,l,f,g,l0+32,int32(uint32(r)>>(uint(o)%32))&o)
b=m.M
s=m.ExcPending
if s!=0{goto b
}
goto a
goto a
}
func Fn22808(m*base.Module,l0 int32){a:=m.M
var h,c,d,e,i,j,k,l,n,o,p,q,f,b,g,r int32
var s,t,u int32
h=m.G0
c=h-32
m.G0=c
d= *_i32(a,uint32(l0))
e=l0+20
Fn20067(m,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+12)
Fn18829(m,j,9130771,62)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l0)+8)
Fn18831(m,l,n,9130771,63)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn18832(m,l0,28)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0))=d
if d==0{goto c
}
q= *_i32(a,uint32(d)+4)
f=q
d:b=c+12
g=9420218
r=Fn37997(m,g)
a=m.M
*_i32(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+12)=r
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=8464842
s=Fn20070(m,e,c+12,0,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto e
}
b:m.G0=c+32
return
a:return
c:f=0
goto d
e:Fn20067(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn23080(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,e,k,c,l,h,n,f,o,d,p,i,q,b,r,s int32
var g int32
j=int32(*_u8(a,uint32(l1)+5))
if j&4!=0{goto e
}
f= *_i32(a,uint32(l1)+12)
o=int32(*_u8(a,uint32(f)+5))
if o&2!=0{goto f
}
d= *_i32(a,uint32(l1)+16)
if d!=0{goto g
}
c:i=Fn23081(m,l0,f)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if i!=0{g=i
goto d
}
b=d
a:r=Fn23081(m,l0,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
g=r
d:return g
e:e= *_i32(a,uint32(l1)+16)
k=int32(*_u8(a,uint32(e)+5))
if k&2!=0{goto h
}
c= *_i32(a,uint32(l1)+12)
if c!=0{goto i
}
j:h=Fn23081(m,l0,e)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if h==0{b=c
goto a
}
g=h
goto d
h:b=e
goto a
i:l=int32(*_u8(a,uint32(c)+5))
if l&2!=0{b=c
goto a
}
goto j
b:return 0
f:b=f
goto a
g:p=int32(*_u8(a,uint32(d)+5))
if p&2!=0{b=d
goto a
}
goto c
goto c
}
func Fn23182(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,g,h,c,i int32
var d,j,e,k int64
f= *_i32(a,uint32(l2)+4)
b=f
for{d=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
g= *_i32(a,uint32(l2))
*_i64(a,uint32(b)+48)=d
*_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+8)=b+48
h=1
*_u16(a,uint32(b)+28)=uint16(h)
*_i32(a,uint32(b)+24)=l1
*_i32(a,uint32(b)+4)=g
c= *_i32(a,uint32(l2)+4)
i= *_i32(a,uint32(c))
if i==0{b=c
continue
}
break
break
}
j= *_i64(a,uint32(l0)+16)
e=1
*_i64(a,uint32(l0)+16)=j+e
k= *_i64(a,uint32(c)+32)
*_i64(a,uint32(c)+32)=k+e
return c
}
func Fn23354(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,l,n,b,o,p,f,c,q,r,d,g,h int32
var s,i,j,k int64
e= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+4)=l
n= *_i32(a,uint32(e))
b= *_i32(a,uint32(n)+228)
if l1!=0{if l1<0{o= *_i32(a,uint32(b)+36)
p= *_i32(a,uint32(b)+32)
s=base.I64_div_s(0-base.I64_extend_i32_s(l1)<<10,base.I64_extend_i32_s(o+p))
f=base.I32_wrap_i64(s)
}else{f=l1
}
*_i32(a,uint32(b)+28)=f
}else{}
c= *_i32(a,uint32(b)+24)
if c<0{i=1000000000
q= *_i32(a,uint32(b)+36)
r= *_i32(a,uint32(b)+32)
j=base.I64_div_s(0-base.I64_extend_i32_s(c)<<10,base.I64_extend_i32_s(q+r))
if i<=j{k=i
}else{k=j
}
d=base.I32_wrap_i64(k)
}else{d=c
}
g= *_i32(a,uint32(b)+28)
if g<d{h=d
}else{h=g
}
return h
}
func Fn23475(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,f,g,b,c,h,i,e,j,k,l,n int32
if l1!=0{goto e
}
if l2!=0{goto f
}
b:if l3==0{goto c
}
l= *_i32(a,uint32(l0))
Fn23061(m,l,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c:return l1
e: *_i32(a,uint32(l1)+12)=l3
*_i32(a,uint32(l1)+8)=l2
if l4==0{goto c
}
d=0
f= *_i32(a,uint32(l4))
if f==d{e=d
goto d
}
g= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l4)+4)
c=Fn22872(m,g,base.I64_extend_i32_u(b)+1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{e=d
goto d
}
if b!=0{goto g
}
h:i=0
*_u8(a,uint32(c+b))=uint8(i)
e=c
d: *_i32(a,uint32(l1)+4)=e
return l1
a:return 0
g:base.MemoryCopy(m,c,f,b)
goto h
f:j= *_i32(a,uint32(l0))
Fn23061(m,j,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn23538(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,d,b,k,e,f,c,l,g,n,o,p,h,q,r,i int32
j= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l1))
b=Fn23568(m,j,d,l2+1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto b
}
if d<=0{goto b
}
e=0
f=b+20
c=l1+8
c:l= *_i32(a,uint32(c))
g=Fn23081(m,l0,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if g!=0{goto d
}
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+8)
h=p
e: *_i32(a,uint32(f))=h
q= *_i32(a,uint32(b)+16)
r=int32(*_u8(a,uint32(c+8)))
*_u8(a,uint32(q+e))=uint8(r)
i=e+1
if d!=i{e=i
f=f+4
c=c+16
goto c
}
b:return b
a:return 0
d:h=g
goto e
}
func Fn23609(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,g,h,i,j,k,l,n,o,c,d,p,q,r,s int32
var t,u,f int32
_,_=l,t
b=int32(*_u8(a,uint32(l1)+7))
if b!=0{goto c
}
e=1
d:Fn23607(m,l0,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{goto e
}
o=int32(*_u8(a,uint32(l1)+6))
c=0
d=o<<2+24566352
f:p= *_i32(a,uint32(l0))
q=int32(*_u8(a,uint32(p)+87))
if q==0{goto g
}
b:f=c+40
if b*40!=f{c=f
d=d+4
goto f
}
h:return
c:e=b
goto d
a:return
e:h= *_i32(a,uint32(l0))
i=int32(*_u8(a,uint32(h)+87))
if i!=0{goto h
}
j= *_i32(a,uint32(l0)+116)
k= *_i32(a,uint32(l1))
l=Fn22992(m,j,k,-1,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
g:r= *_i32(a,uint32(l0)+116)
s= *_i32(a,uint32(d))
t=Fn22992(m,r+c,s,-1,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn23614(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,h,e,i,j,k,c,f,d,l,n,o,p,g,q int32
b= *_i32(a,uint32(l0)+108)
h= *_i32(a,uint32(l0)+112)
if h<=b{goto a
}
*_i32(a,uint32(l0)+108)=b+1
k= *_i32(a,uint32(l0)+104)
c=k+b*20
f=0
*_i32(a,uint32(c)+16)=f
*_i32(a,uint32(c)+12)=f
*_i32(a,uint32(c)+8)=l1
*_i64(a,uint32(c))=118
d=b
b:l= *_i32(a,uint32(l0))
n=int32(*_u8(a,uint32(l)+87))
if n==0{goto c
}
d:return
a:e=0
i=Fn23055(m,l0,118,e,l1,e)
a=m.M
j=m.ExcPending
if j==0{d=i
goto b
}
e:return
c:o= *_i32(a,uint32(l0)+104)
if d<0{goto f
}
g=d
g:Fn23046(m,l0,o+g*20,l2,0)
a=m.M
q=m.ExcPending
if q!=0{goto e
}
goto d
f:p= *_i32(a,uint32(l0)+108)
g=p-1
goto g
}
func Fn23653(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,j,e,k,f,l,g,n,h,o,i,p,q,b int32
c=0
d=int32(*_u8(a,uint32(l1)))
switch d-158{case 0,15:b=c
goto a
case 1,2,3,4,5,6,7,8,9,10,11,12,13:goto c
case 14:goto d
default:}
if d==36{b=c
goto a
}
if d==114{b=c
goto a
}
c:return 1
a:return b
d:j= *_i32(a,uint32(l0))
e= *_i32(a,uint32(j))
k= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(l1)+20)
if f!=0{goto e
}
g=0
f:n=int32(*_u8(a,uint32(e)+84))
h=Fn23093(m,e,k,g,n,0)
a=m.M
o=m.ExcPending
if o!=0{goto g
}
if h!=0{goto h
}
b:q=1
*_u16(a,uint32(l0)+20)=uint16(q)
b=2
goto a
e:l= *_i32(a,uint32(f))
g=l
goto f
g:return 0
h:i=0
p=int32(*_u8(a,uint32(h)+7))
if p&1==i{b=i
goto a
}
goto b
goto b
}
func Fn23730(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,c,i,d,j,e,f,k,g int32
h=int32(*_u8(a,uint32(l1)))
switch h-168{case 0,11:b= *_i32(a,uint32(l1)+28)
c= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(c))
if i<=b{}else{d= *_i32(a,uint32(c+b<<2+4))
if d<=0{}else{*_i32(a,uint32(l1)+28)=d
}
}
default:}
j=int32(*_u8(a,uint32(l1)+4))
if j&1==0{}else{e= *_i32(a,uint32(l1)+36)
f= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(f))
if k<=e{}else{g= *_i32(a,uint32(f+e<<2+4))
if g<=0{}else{*_i32(a,uint32(l1)+36)=g
}
}
}
return 0
}
func Fn23776(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,k,l,n,o,p,c,d,q,r,e,s,t,u,f int32
var g,v,w,h,x,y,z,A,B,i,C int32
b=0
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
if l1==0{goto c
}
n= *_i32(a,uint32(l1))
o=Fn23514(m,l0,n,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c= *_i32(a,uint32(l1)+4)
if c!=0{goto d
}
e=b
e:s= *_i32(a,uint32(l1)+8)
t=Fn23514(m,l0,s,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f= *_i32(a,uint32(l1)+12)
if f!=0{goto f
}
h=b
g:x= *_i32(a,uint32(l1)+16)
y=Fn23776(m,l0,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn23450(m,l0,o,e,t,h,y)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=A
h:C=m.G0
m.G0=C+32
return i
b:base.Wasm_trap_unreachable()
for{}
c:i=0
goto h
a:return 0
d:d=0
q=Fn23499(m,l0,c,d,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=q
goto e
f:g=0
v=Fn23499(m,l0,f,g,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=v
goto g
}
func Fn23980(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v int32
_,_=p,r
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
if l0!=0{goto c
}
d:v=m.G0
m.G0=v+32
return 0
b:base.Wasm_trap_unreachable()
for{}
c:e= *_i32(a,uint32(l0)+16)
Fn23981(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+20)
Fn23982(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+12)
Fn23983(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[121]))
if k!=0{goto e
}
f:t= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u==0{goto d
}
a:return 0
e:l= *(*int32)(unsafe.Add(a,_consts[123]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=28166848
q= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=q-n
r=28166884
s= *(*int32)(unsafe.Add(a,_consts[125]))
*(*int32)(unsafe.Add(a,_consts[125]))=s-1
goto f
}
func Fn24300(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,j,c,d,e,b,f,k,l,n,o,p,q int32
var g int64
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
c=l1+l2<<4
g=0
*_i64(a,uint32(c+232))=g
*_i64(a,uint32(c+224))=g
d=l1+l2<<2+192
e= *_i32(a,uint32(d))
if e!=0{goto c
}
d:q=m.G0
m.G0=q+32
return
b:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(d))=0
b=e
e:f= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=0
k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+12)
m.T0[l].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if f!=0{b=f
goto e
}
goto d
a:return
}
func Fn24366(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,c,h,i,j,k,l,n,o,p,q int32
d=m.G0
e=m.G4
if d-e<65536{goto d
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+8)
if l1==0{goto a
}
g=int32(*_u8(a,uint32(l1)+1075))
if g&64==0{goto a
}
c= *_i32(a,uint32(l1)+2064)
if c!=0{goto e
}
f:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+8)
if j<=0{goto a
}
Fn24491(m,l1,l0,8406178,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
a:if b!=0{goto g
}
c:q=m.G0
m.G0=q+32
return
d:base.Wasm_trap_unreachable()
for{}
e:h= *_i32(a,uint32(c)+4)
if h<=0{goto a
}
goto f
b:return
g:Fn24367(m,b,l1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
Fn24367(m,b,l1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto c
goto c
}
func Fn24371(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,j,k,l,n,o,f,b,p,c,q,r,s,t,g,h int32
var u,v,w,x,d,i,y int32
e=0
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
n=int32(*_u8(a,uint32(l0)+17))
if n&1==0{goto e
}
h= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(h))
v= *_i32(a,uint32(u)+28)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,h,l1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
d=w
c:i=d
f:y=m.G0
m.G0=y+32
return i
d:base.Wasm_trap_unreachable()
for{}
e:o= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(o)+8)
if f==0{d=e
goto c
}
b=f
g:p= *_i32(a,uint32(b)+168)
if p!=0{goto a
}
c= *_i32(a,uint32(b)+160)
if c==0{goto a
}
q= *_i32(a,uint32(c))
r= *_i32(a,uint32(q)+28)
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{goto a
}
i=1
goto f
h:d=e
goto c
a:g= *_i32(a,uint32(b))
if g!=0{b=g
goto g
}
goto h
b:return 0
}
func Fn24486(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,g,c,h,d,i,j,k,l,n,o int32
e=m.G0
b=e-272
m.G0=b
f=int32(*_u8(a,uint32(l0)+1075))
if f&64==0{goto c
}
d: *_i32(a,uint32(b)+268)=l2
c=Fn24721(m,b,256,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d= *_i32(a,uint32(l0)+288)
if d==0{goto b
}
i=int32(*_u8(a,uint32(l0)+2164))
if i&16!=0{goto b
}
if uint32(c)<256{goto e
}
k=0
*_u8(a,uint32(d))=uint8(k)
f:l= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=l|16
b:n=10
*_u16(a,uint32(c+b))=uint16(n)
Fn24487(m,l0,b,c+1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g:m.G0=b+272
return
c:g= *_i32(a,uint32(l0)+288)
if g==0{goto g
}
goto d
a:return
e:if c!=0{goto h
}
i:j=0
*_u8(a,uint32(d+c))=uint8(j)
goto f
h:base.MemoryCopy(m,d,b,c)
goto i
}
func Fn24487(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,r,s,d,t,u,f,i,j,b,c,g,v,k,l,n int32
var o,w,x,y,z,p,h,e,A,B,C,D,E,F,G,H int32
var I int32
_,_,_=y,E,H
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
d=s-16
m.G0=d
t=int32(*_u8(a,uint32(l0)+1075))
if t&64==0{goto d
}
u= *_i32(a,uint32(l0)+360)
if u!=0{goto f
}
D= *_i32(a,uint32(l0)+280)
E=Fn37951(m,24595024,2,1,D)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
G= *_i32(a,uint32(l0)+280)
H=Fn37951(m,l1,l2,1,G)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
d:m.G0=d+16
return
e:base.Wasm_trap_unreachable()
for{}
f:f=d+8
i=0
j=16390
*_u16(a,uint32(f)+4)=uint16(i)
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+20)
if b==0{goto a
}
c=int32(*_u16(a,uint32(b)+84))
if c==0{goto g
}
g=c<<1
h:v=int32(*_u16(a,uint32(g+(b+84))))
if j==v{goto a
}
k=g-2
if k!=0{g=k
goto h
}
if 14<uint32(c){goto a
}
l=c
i:n=1
*_u16(a,uint32(b+l<<(uint(n)%32))+86)=uint16(j)
*_i32(a,uint32(f))=b
o=c+n
*_u16(a,uint32(b)+84)=uint16(o)
*_u16(a,uint32(f)+4)=uint16(o)
a:w= *_i32(a,uint32(l0)+284)
x= *_i32(a,uint32(l0)+360)
y=m.T0[x].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,0,l1,l2,w)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
p=d+8
h=int32(*_u16(a,uint32(p)+4))
if h==0{goto b
}
e= *_i32(a,uint32(p))
if e==0{goto b
}
A= *_i32(a,uint32(e))
if A!=764702{goto b
}
B=int32(*_u16(a,uint32(e)+84))
if uint32(B)<uint32(h){goto b
}
C=h-1
*_u16(a,uint32(e)+84)=uint16(C)
b:goto d
g:l=i
goto i
c:return
}
func Fn24492(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,f,c,g,h,i,j,d,k int32
e=m.G0
b=e-16
m.G0=b
if l0==0{goto a
}
f=int32(*_u8(a,uint32(l0)+1075))
if f&64==0{goto a
}
c= *_i32(a,uint32(l0)+2064)
if c!=0{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[127]))
if i<=0{goto a
}
c:if uint32(l1)<=11{goto d
}
d=9335114
e: *_i32(a,uint32(b)+12)=l3
Fn24490(m,l0,27921280,d,0,l2,l3)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
a:m.G0=b+16
return
b:g= *_i32(a,uint32(c)+4)
if g<=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[127]))
if 0<h{goto c
}
goto a
d:j= *_i32(a,uint32(l1<<2)+uint32(_consts[128]))
d=j
goto e
f:return
}
func Fn24529(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,d,c,e,j,k,l,n,f,h,i,g,o int32
if l0==0{goto a
}
if l1==0{goto a
}
if uint32(l3)<3{goto a
}
b=l0
d=l1-1
c=l2
e=l3-2
c:j=int32(*_u8(a,uint32(b)))
k=int32(*_u8(a,uint32(int32(uint32(j)>>4))+uint32(_consts[129])))
*_u8(a,uint32(c))=uint8(k)
l=int32(*_u8(a,uint32(b)))
n=int32(*_u8(a,uint32(l&15)+uint32(_consts[129])))
*_u8(a,uint32(c+1))=uint8(n)
f=c+2
if d==0{g=f
goto b
}
h=1
i=2
if uint32(i)<uint32(e){b=b+h
d=d-h
c=f
e=e-i
goto c
}
g=f
b:o=0
*_u8(a,uint32(g))=uint8(o)
d:return
a:if l3==0{goto d
}
g=l2
goto b
}
func Fn24671(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,c,h,i,j,k,l,n,o,p,q int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto d
}
e:q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
d:if l1==0{goto a
}
g=int32(*_u8(a,uint32(l1)+1075))
if g&64==0{goto a
}
c= *_i32(a,uint32(l1)+2064)
if c!=0{goto f
}
g:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+8)
if j<=0{goto a
}
Fn24491(m,l1,l0,8406178,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
a:Fn24796(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
Fn24796(m,b+4)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto e
f:h= *_i32(a,uint32(c)+4)
if h<=0{goto a
}
goto g
b:return
}
func Fn24762(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,d,g,h,i,j,k,l int32
_=k
e=m.G0
b=e-16
m.G0=b
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+20)
if c==0{goto b
}
f=int32(*_u8(a,uint32(l0)+1075))
if f&64==0{goto a
}
d= *_i32(a,uint32(l0)+2064)
if d!=0{goto d
}
i= *(*int32)(unsafe.Add(a,_consts[130]))
if i<=0{goto a
}
e: *_i32(a,uint32(b))=l1
Fn24494(m,l0,9093900,b)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
a:k=Fn24778(m,c,l0,l1,8926829)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
b:m.G0=b+16
return
d:g= *_i32(a,uint32(d)+4)
if g<=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[130]))
if 0<h{goto e
}
goto a
c:return
}
func Fn24952(m*base.Module,l0 int32)int32{a:=m.M
var ao,ap,aq,b,Y,n,o,p,q,Z,ar,as,at,aa,r,s int32
var c,ab,t,u,v,au,av,aw,d,ax,ac,w,x,y,z,ad int32
var ay,az,aA,ae,A,B,e,af,C,D,E,aB,aC,aD,f,aE int32
var g,ag,F,G,H,I,ah,aF,aG,aH,ai,J,K,h,aj,L int32
var N,O,aI,aJ,aK,i,aL,j,ak,P,Q,R,S,al,aM,aN int32
var aO,am,T,U,k,an,V,W,X,aP,aQ,aR,l int32
ao=int32(*_u8(a,uint32(l0)))
ap=int32(*_u8(a,uint32(ao)+uint32(_consts[131])))
switch ap-103{case 0:goto j
default:case 12:goto k
case 13:goto l
}
a:return 0
l:aL=8510848
j=l0+1
ak=5
if j==0{goto m
}
P=int32(*(*uint8)(unsafe.Add(a,_consts[132])))
if P==0{goto n
}
Q=8510849
R=j
S=ak
al=P
o:aM=int32(*_u8(a,uint32(al)+uint32(_consts[133])))
aN=int32(*_u8(a,uint32(R)))
aO=int32(*_u8(a,uint32(aN)+uint32(_consts[133])))
if aM!=aO{goto p
}
am=1
T=R+am
U=S-am
k=int32(*_u8(a,uint32(Q)))
if k==0{V=T
W=k
X=U
goto f
}
an=1
if S!=an{Q=Q+an
R=T
S=U
al=k
goto o
}
V=T
W=k
X=U
f:if X==0{goto q
}
aP=int32(*_u8(a,uint32(W)+uint32(_consts[133])))
aQ=int32(*_u8(a,uint32(V)))
aR=int32(*_u8(a,uint32(aQ)+uint32(_consts[133])))
l=base.B2i32(aP==aR)
b:if l==0{goto a
}
return 24604536
j:aE=8666925
g=l0+1
ag=5
if g==0{goto r
}
F=int32(*(*uint8)(unsafe.Add(a,_consts[134])))
if F==0{goto s
}
G=8666926
H=g
I=ag
ah=F
t:aF=int32(*_u8(a,uint32(ah)+uint32(_consts[133])))
aG=int32(*_u8(a,uint32(H)))
aH=int32(*_u8(a,uint32(aG)+uint32(_consts[133])))
if aF!=aH{goto u
}
ai=1
J=H+ai
K=I-ai
h=int32(*_u8(a,uint32(G)))
if h==0{L=J
N=h
O=K
goto g
}
aj=1
if I!=aj{G=G+aj
H=J
I=K
ah=h
goto t
}
L=J
N=h
O=K
g:if O==0{goto v
}
aI=int32(*_u8(a,uint32(N)+uint32(_consts[133])))
aJ=int32(*_u8(a,uint32(L)))
aK=int32(*_u8(a,uint32(aJ)+uint32(_consts[133])))
i=base.B2i32(aI==aK)
c:if i==0{goto a
}
return 24603768
k:aq=9389172
b=l0+1
Y=5
if b==0{goto w
}
n=int32(*(*uint8)(unsafe.Add(a,_consts[135])))
if n==0{goto x
}
o=9389173
p=b
q=Y
Z=n
y:ar=int32(*_u8(a,uint32(Z)+uint32(_consts[133])))
as=int32(*_u8(a,uint32(p)))
at=int32(*_u8(a,uint32(as)+uint32(_consts[133])))
if ar!=at{goto z
}
aa=1
r=p+aa
s=q-aa
c=int32(*_u8(a,uint32(o)))
if c==0{t=r
u=c
v=s
goto h
}
ab=1
if q!=ab{o=o+ab
p=r
q=s
Z=c
goto y
}
t=r
u=c
v=s
h:if v==0{goto A
}
au=int32(*_u8(a,uint32(u)+uint32(_consts[133])))
av=int32(*_u8(a,uint32(t)))
aw=int32(*_u8(a,uint32(av)+uint32(_consts[133])))
d=base.B2i32(au==aw)
d:if d!=0{goto B
}
ax=9384651
ac=5
if b==0{goto C
}
w=int32(*(*uint8)(unsafe.Add(a,_consts[136])))
if w==0{goto D
}
x=9384652
y=b
z=ac
ad=w
E:ay=int32(*_u8(a,uint32(ad)+uint32(_consts[133])))
az=int32(*_u8(a,uint32(y)))
aA=int32(*_u8(a,uint32(az)+uint32(_consts[133])))
if ay!=aA{goto F
}
ae=1
A=y+ae
B=z-ae
e=int32(*_u8(a,uint32(x)))
if e==0{C=A
D=e
E=B
goto i
}
af=1
if z!=af{x=x+af
y=A
z=B
ad=e
goto E
}
C=A
D=e
E=B
i:if E==0{goto G
}
aB=int32(*_u8(a,uint32(D)+uint32(_consts[133])))
aC=int32(*_u8(a,uint32(C)))
aD=int32(*_u8(a,uint32(aC)+uint32(_consts[133])))
f=base.B2i32(aB==aD)
e:if f==0{goto a
}
return 24604472
w:d=base.B2i32(aq|b==0)&1
goto d
x:t=b
u=n
v=Y
goto h
z:d=0
goto d
A:d=1
goto d
B:return 24604408
C:f=base.B2i32(ax|b==0)&1
goto e
D:C=b
D=w
E=ac
goto i
F:f=0
goto e
G:f=1
goto e
r:i=base.B2i32(aE|g==0)&1
goto c
s:L=g
N=F
O=ag
goto g
u:i=0
goto c
v:i=1
goto c
m:l=base.B2i32(aL|j==0)&1
goto b
n:V=j
W=P
X=ak
goto f
p:l=0
goto b
q:l=1
goto b
}
func Fn25034(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,n,j,b,k,o,c,d,p,e,f,l int32
var q int64
g=l0+208
h= *_i32(a,uint32(l0)+208)
if h!=0{b=h
goto b
}
q= *_i64(a,uint32(l0)+1928)
i=Fn25032(m,l0,q)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
if i!=0{l=i
goto e
}
j= *_i32(a,uint32(g))
if j!=0{b=j
goto b
}
e=0
f=g
a: *_i32(a,uint32(l1)+4)=e
*_i32(a,uint32(f))=l1
l=0
e:return l
b:k= *_i32(a,uint32(l1)+12)
o= *_i32(a,uint32(b)+12)
if uint32(k)<=uint32(o){e=b
f=g
goto a
}
c=b
f:d= *_i32(a,uint32(c)+4)
if d!=0{goto g
}
e=0
f=c+4
goto a
d:return 0
c:e=d
f=c+4
goto a
g:p= *_i32(a,uint32(d)+12)
if uint32(p)<uint32(k){c=d
goto f
}
goto c
goto c
}
func Fn25152(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,j,c,k,d,e,f,g,l,n,o,h int32
if 4294967232<=uint32(l1){goto b
}
b=int32(uint32(l1+63)>>6)
c:i= *_i32(a,uint32(l0)+4)
if b==i{goto d
}
j= *(*int32)(unsafe.Add(a,_consts[137]))
c=m.T0[j].(func(*base.Module,int32,int32)int32)(m,b,8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{goto e
}
d= *_i32(a,uint32(l0))
if d!=0{goto f
}
g:h=0
*_i32(a,uint32(l0)+8)=h
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
return h
b:b=67108863
goto c
d:return 0
a:return 0
e:return 27
f:e= *_i32(a,uint32(l0)+4)
if uint32(b)<uint32(e){goto h
}
f=e
i:g=f<<3
if g!=0{goto j
}
k:l= *_i32(a,uint32(l0))
n= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[n].(func(*base.Module,int32))(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto g
h:f=b
goto i
j:base.MemoryCopy(m,c,d,g)
goto k
}
func Fn25163(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,p,h,i,j,q,r,b,k,l,s,c,d,n,t int32
var o,e int32
f=0
g= *_i32(a,uint32(l0))
p=int32(*_u8(a,uint32(l0)+62))
h=int32(*_u8(a,uint32(p)+uint32(_consts[138])))
i=h&l1
j= *_i32(a,uint32(g+i<<2))
if j==f{goto b
}
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l0)+8)
b=i
k=j
l=f
c:s=int32(*_u8(a,uint32(b+q)))
if s==l1{e=k
goto a
}
c=0
d=(b+1)&h
n= *_i32(a,uint32(g+d<<2))
if n==c{e=c
goto a
}
t=int32(*_u8(a,uint32(d+r)))
o=l+1
if uint32(o&255)<=uint32(t){b=d
k=n
l=o
goto c
}
e=c
a:return e
b:return 0
}
func Fn25233(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,c,h,i,j,k,l,n,o,p,q int32
d=m.G0
e=m.G4
if d-e<65536{goto d
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+8)
if l1==0{goto a
}
g=int32(*_u8(a,uint32(l1)+1075))
if g&64==0{goto a
}
c= *_i32(a,uint32(l1)+2064)
if c!=0{goto e
}
f:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+8)
if j<=0{goto a
}
Fn24491(m,l1,l0,8406178,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
a:if b!=0{goto g
}
c:q=m.G0
m.G0=q+32
return
d:base.Wasm_trap_unreachable()
for{}
e:h= *_i32(a,uint32(c)+4)
if h<=0{goto a
}
goto f
b:return
g:Fn24796(m,b+4)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
Fn25249(m,l1,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto c
goto c
}
func Fn25352(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,c,f,g,d,h,i,e,o,p,q,r,j,k,l,s int32
var b int32
n=m.G0
c=n-16
m.G0=c
f= *_i32(a,uint32(l1)+40)
if f!=0{goto b
}
c:d=0
h= *_i32(a,uint32(l1)+20)
if h==d{b=d
goto a
}
i= *_i32(a,uint32(h)+188)
if i==0{b=d
goto a
}
e=i
d:o= *_i32(a,uint32(e))
if o!=922961{goto e
}
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+4)
j=10
if r&j==j{goto f
}
k=520
g:l=l1+k
if l==0{goto h
}
s=int32(*_u8(a,uint32(l)+78))
b=int32(uint32(s&16)>>4)
a:m.G0=c+16
return b
b:g= *_i32(a,uint32(f)+160)
if g!=0{e=g
goto d
}
goto c
e: *_i32(a,uint32(c))=e
Fn24486(m,l1,9067878,c)
a=m.M
p=m.ExcPending
if p==0{b=0
goto a
}
return 0
f:k=616
goto g
h:b=0
goto a
}
func Fn25357(m*base.Module,l0 int32,l1 int64){a:=m.M
var d,c,b,e,f,h,i,j,k,l,n,o,p,q,r,s int32
var t,u int32
var g int64
d= *_i32(a,uint32(l0+12))
if d!=0{goto c
}
d:return
c:c=d
e:b= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c)+12)
g= *_i64(a,uint32(b)+8)
if g<=0{goto b
}
if l1<=g{goto b
}
f=b+36
h= *_i32(a,uint32(f))
if h!=0{goto f
}
j= *_i32(a,uint32(b))
k= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[k].(func(*base.Module,int32))(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+28)
o= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[o].(func(*base.Module,int32))(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+20)
r= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[r].(func(*base.Module,int32))(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:if e!=0{c=e
goto e
}
goto d
f:Fn24677(m,f)
a=m.M
i=m.ExcPending
if i==0{goto b
}
a:return
}
func Fn25546(m*base.Module,l0 int32){a:=m.M
var f,g,h,i,j,k,l,n,d,o,b,p,q,r,c,s int32
var t,u,v,w,e,x,y,z int32
f= *_i32(a,uint32(l0)+92)
Fn25577(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+88)
Fn25577(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i64(a,uint32(l0)+88)=0
j= *_i32(a,uint32(l0)+84)
Fn25577(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+80)
Fn25577(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(l0)+12)
if o!=0{goto c
}
b:y= *_i32(a,uint32(l0))
Fn25566(m,d,y)
a=m.M
z=m.ExcPending
if z==0{return
}
a:return
c:b=0
d:p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(p+q&(b+r)<<2))
s= *_i32(a,uint32(c)+4)
Fn25577(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c))
Fn25577(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn25566(m,d,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=b+1
x= *_i32(a,uint32(l0)+12)
if uint32(e)<uint32(x){b=e
goto d
}
goto b
goto b
}
func Fn25817(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,I,J,b,K,c,i,L,N,O,u,f,o,v,j,P int32
var Q,w,R,S,g,p,x,k,T,U,y,V,W,h,z,l int32
var X,Y,A,Z,B,aa,e,q,ab,ac,d,r,C,s,D,E int32
var t,n,ad,F,ae,af,G,ag,ah,ai,aj int32
H=m.G0
I=m.G4
if H-I<65536{goto g
}
J=m.G0
b=J-224
m.G0=b
K=int32(*_u8(a,uint32(l0)+217))
if K&128!=0{goto h
}
af= *_i32(a,uint32(l0)+220)
if af&4194304!=0{goto i
}
Fn25806(m,l0,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
b:m.G0=b+224
return
j:Fn25809(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
h:c= *_i32(a,uint32(l0)+388)
i=int32(uint32(c)>>24)
if base.B2i32(4294967238<=uint32(i-123))&base.B2i32(5<uint32(i-91))==0{goto k
}
u=i
f=1
l: *_u8(a,uint32(b))=uint8(u)
o=int32(uint32(c)>>16)
v=o&255
if uint32(v-123)<4294967238{goto d
}
if uint32(v-91)<6{goto d
}
*_u8(a,uint32(b+f))=uint8(o)
g=f+1
m:p=int32(uint32(c)>>8)
x=p&255
if uint32(x-123)<4294967238{goto e
}
if uint32(x-91)<6{goto e
}
*_u8(a,uint32(b+g))=uint8(p)
h=g+1
n:z=c&255
if uint32(z-123)<4294967238{goto f
}
if uint32(z-91)<6{goto f
}
*_u8(a,uint32(b+h))=uint8(c)
e=h+1
o:q=e+b
if l1==0{goto p
}
ac=8250
*_u16(a,uint32(q))=uint16(ac)
d= -195
q:r=d+l1
C=int32(*_u8(a,uint32(r+195)))
if C==0{goto r
}
s=d+q
*_u8(a,uint32(s+197))=uint8(C)
D=int32(*_u8(a,uint32(r+196)))
if D==0{goto s
}
*_u8(a,uint32(s+198))=uint8(D)
E=int32(*_u8(a,uint32(r+197)))
if E==0{goto t
}
*_u8(a,uint32(s+199))=uint8(E)
t=d+3
if t!=0{d=t
goto q
}
n=t+e+197
c:ad=0
*_u8(a,uint32(n+b))=uint8(ad)
u:F= *_i32(a,uint32(l0)+180)
if F==0{goto j
}
m.T0[F].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
k:L=93
*_u8(a,uint32(b+3))=uint8(L)
N=int32(*_u8(a,uint32(i&15)+uint32(_consts[139])))
*_u8(a,uint32(b+2))=uint8(N)
O=int32(*_u8(a,uint32(int32(uint32(c)>>28))+uint32(_consts[139])))
*_u8(a,uint32(b+1))=uint8(O)
u=91
f=4
goto l
d:j=b+f
P=91
*_u8(a,uint32(j))=uint8(P)
Q=93
*_u8(a,uint32(j+3))=uint8(Q)
w=15
R=int32(*_u8(a,uint32(o&w)+uint32(_consts[139])))
*_u8(a,uint32(j+2))=uint8(R)
S=int32(*_u8(a,uint32(int32(uint32(c)>>20)&w)+uint32(_consts[139])))
*_u8(a,uint32(j+1))=uint8(S)
g=f+4
goto m
e:k=b+g
T=91
*_u8(a,uint32(k))=uint8(T)
U=93
*_u8(a,uint32(k+3))=uint8(U)
y=15
V=int32(*_u8(a,uint32(p&y)+uint32(_consts[139])))
*_u8(a,uint32(k+2))=uint8(V)
W=int32(*_u8(a,uint32(int32(uint32(c)>>12)&y)+uint32(_consts[139])))
*_u8(a,uint32(k+1))=uint8(W)
h=g+4
goto n
f:l=b+h
X=91
*_u8(a,uint32(l))=uint8(X)
Y=93
*_u8(a,uint32(l+3))=uint8(Y)
A=15
Z=int32(*_u8(a,uint32(c&A)+uint32(_consts[139])))
*_u8(a,uint32(l+2))=uint8(Z)
B=4
aa=int32(*_u8(a,uint32(int32(uint32(c)>>(uint(B)%32))&A)+uint32(_consts[139])))
*_u8(a,uint32(l+1))=uint8(aa)
e=h+B
goto o
p:ab=0
*_u8(a,uint32(q))=uint8(ab)
goto u
r:n=d+e+197
goto c
t:n=d+e+199
goto c
s:n=d+e+198
goto c
a:return
i:G= *_i32(a,uint32(l0)+180)
if G!=0{goto v
}
Fn25809(m,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
v:m.T0[G].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
goto b
}
func Fn25993(m*base.Module,l0 int32,l1 int32)int32{var a,d,e,f,g,b,h,i,j,k,c,l,n,o,p,q int32
switch l0-8{case 0:goto a
default:q=l1
case 2:goto b
case 4:goto c
}
d:return q
c:c=4095
l=l1*c-1046568
n=base.I32_div_s(l,int32(3504))
if c<=n{goto e
}
o=n
f:if-3503<=l{goto g
}
p=0
h:q=p
goto d
b:b=1023
h=l1*b-65034
i=base.I32_div_s(h,int32(876))
if b<=i{goto i
}
j=i
j:if-875<=h{goto k
}
k=0
l:return k
a:a=255
d=l1*a-3971
e=base.I32_div_s(d,int32(219))
if a<=e{goto m
}
f=e
n:if-218<=d{goto o
}
g=0
p:return g
m:f=a
goto n
o:g=f
goto p
i:j=b
goto j
k:k=j
goto l
e:o=c
goto f
g:p=o
goto h
}
func Fn25995(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var z,b,g,h,i,j,p,k,q,e,r,f,A,B,c,s int32
var l,t,u,C,D,E,n,F,G,d,H,v,I,w,o int32
var x,J,y int64
z=m.G0
b=z-16
m.G0=b
x=0
*_i64(a,uint32(b)+8)=x
*_i64(a,uint32(b))=x
g=12
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=g
if int64(uint64(base.I64_extend_i32_u(g)*base.I64_extend_i32_u(l1))>>32)!=0{goto d
}
i=g*l1
j=Fn25953(m,i)
a=m.M
*_i32(a,uint32(b))=j
if j==0{goto e
}
if i!=0{goto f
}
g:k=1
a:if k==0{goto h
}
if l1!=0{goto i
}
j:I=Fn25994(m,l0,b,l3,l4,l5)
a=m.M
w= *_i32(a,uint32(b))
if w!=0{goto k
}
l:y=0
*_i64(a,uint32(b)+8)=y
*_i64(a,uint32(b))=y
o=I
b:m.G0=b+16
return o
d:h=0
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b))=h
k=h
goto a
e:p=0
*_i32(a,uint32(b)+12)=p
k=p
goto a
f:base.MemoryFill(m,j,int32(0),i)
goto g
h:o=26
goto b
i:q=l1
e=l2
m:r=0
f= *_i32(a,uint32(b)+8)
A= *_i32(a,uint32(b)+12)
if f==A{goto n
}
n=f
o: *_i32(a,uint32(b)+8)=n+1
F= *_i32(a,uint32(b))
G= *_i32(a,uint32(b)+4)
d=F+G*n
c:if d==0{goto p
}
H= *_i32(a,uint32(e)+8)
*_i32(a,uint32(d)+8)=H
J= *_i64(a,uint32(e))
*_i64(a,uint32(d))=J
v=q-1
if v!=0{q=v
e=e+12
goto m
}
goto j
n:B= *_i32(a,uint32(b)+4)
c=B*f
if c|f<0{d=r
goto c
}
s= *_i32(a,uint32(b))
l=Fn25953(m,c<<1)
a=m.M
if l==0{d=r
goto c
}
*_i32(a,uint32(b))=l
t=0
u=base.B2i32(c==t)
if u==t{goto q
}
r:if u==0{goto s
}
t:D= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=D<<1
Fn38023(m,s)
a=m.M
E= *_i32(a,uint32(b)+8)
n=E
goto o
q:base.MemoryFill(m,c+l,int32(0),c)
goto r
s:C= *_i32(a,uint32(b))
base.MemoryCopy(m,C,s,c)
goto t
p:o=29
goto b
k:Fn38023(m,w)
a=m.M
goto l
}
func Fn26003(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,d,e,j,f,k,l,n,o,c,p,g,q,h int32
i=m.G0
b=i-16
m.G0=b
d=1
e= *_i32(a,uint32(l0))
j= *_i32(a,uint32(e)+4)
f= *_i32(a,uint32(l0)+4)
if uint32(j-f)<=uint32(d){goto a
}
o= *_i32(a,uint32(e))
c=int32(*_u16(a,uint32(o+f)))
*_u16(a,uint32(l1))=uint16(c)
p= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=p+2
g=8
q=(c<<(uint(g)%32)|int32(uint32(c)>>(uint(g)%32)))&65535
*_u16(a,uint32(l1))=uint16(q)
h=d
b:m.G0=b+16
return h
a:k= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)=2
*_i32(a,uint32(b))=l
Fn25952(m,k,9334741,b)
a=m.M
n=m.ExcPending
if n==0{h=0
goto b
}
return 0
}
func Fn26005(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,c,d,p,e,q,r,s,t,u,f int32
var b,g,h,i,j,k,l,n int64
o=m.G0
c=o-16
m.G0=c
d= *_i32(a,uint32(l0))
p= *_i32(a,uint32(d)+4)
e= *_i32(a,uint32(l0)+4)
if uint32(p-e)<=7{goto a
}
t= *_i32(a,uint32(d))
b= *_i64(a,uint32(t+e))
*_i64(a,uint32(l1))=b
u= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=u+8
g=56
h=65280
i=40
j=16711680
k=24
l=4278190080
n=8
*_i64(a,uint32(l1))=b<<(uint(g)%64)|b&h<<(uint(i)%64)|(b&j<<(uint(k)%64)|b&l<<(uint(n)%64))|(int64(uint64(b)>>(uint(n)%64))&l|int64(uint64(b)>>(uint(k)%64))&j|(int64(uint64(b)>>(uint(i)%64))&h|int64(uint64(b)>>(uint(g)%64))))
f=1
b:m.G0=c+16
return f
a:q= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c)+4)=8
*_i32(a,uint32(c))=r
Fn25952(m,q,9334741,c)
a=m.M
s=m.ExcPending
if s==0{f=0
goto b
}
return 0
}
func Fn26806(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var d,g,h,b,i,j,k,e,l,n,o,p,q,r,s,c int32
var f,t,u,v int32
d= *_i32(a,uint32(l0)+uint32(_consts[140]))
g=int32(*_u8(a,uint32(d)+28))
h=int32(*_u8(a,uint32(d)+61))
b=l1+l3*1336
i=int32(*_u8(a,uint32(b+132)))
j=int32(*_u8(a,uint32(b+133)))
k= *_i32(a,uint32(b+24))
e=2
l= *_i32(a,uint32(b+20))
n=int32(*_u8(a,uint32(k+(l2<<(uint(e)%32)+24791040+l<<1))))
o=int32(*_u8(a,uint32(n)+uint32(_consts[141])))
p= *_i32(a,uint32(l1)+4048)
q= *_i32(a,uint32(p))
r=int32(*_u8(a,uint32(q)+64))
s=int32(*_u8(a,uint32(r)+uint32(_consts[142])))
c=0
f=l4+l3<<(uint(e)%32)
t= *_i32(a,uint32(f))
u= *_i32(a,uint32(f+12))
Fn26774(m,l1,g,h,i,j,o,s,c,c,5,t,u,l5,l6,c,c,l3)
a=m.M
v=m.ExcPending
if v!=0{return
}
return
}
func Fn26843(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{var a,c,b,d,e,f,g,h,i,j,k,l,n,o int32
a=int32(65536)<<(uint(l8-8)%32)>>16
c=l7-l4
b=31
d=c>>(uint(b)%32)
e=l0-l3
f=e>>(uint(b)%32)
g=l6-l4
h=g>>(uint(b)%32)
i=l1-l3
j=i>>(uint(b)%32)
k=l2-l3
l=k>>(uint(b)%32)
n=l5-l4
o=n>>(uint(b)%32)
return 0-base.B2i32(c^d-d<=a)&(base.B2i32(e^f-f<=a)&(base.B2i32(g^h-h<=a)&(base.B2i32(i^j-j<=a)&(base.B2i32(k^l-l<=a)&base.B2i32(n^o-o<=a)))))
}
func Fn26884(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){l:=m.M
var a,h,i,j,b,c,d,e,f,g,n,k int32
a=0
if a<l6{h=l6
}else{h=a
}
i=0
if i<l7{j=l7
}else{j=i
}
b=l0
c=l2+l3*l5+l4
d=a
for{if d==h{break
}
e=c
f=j
g=b
for{if f!=0{n=int32(*(*uint8)(unsafe.Add(l,uint32(e))))
*(*uint16)(unsafe.Add(l,uint32(g)))=uint16(n)
k=1
e=e+k
f=f-k
g=g+2
continue
}
break
break
}
b=b+l1<<1
c=c+l5
d=d+1
continue
break
}
return
}
func Fn26907(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,o,d int64
var e,i,j,f,k,l,p,n,c int32
g=0
e= -1
if l0==0{c=e
goto a
}
if l2==0{c=e
goto a
}
*_i64(a,uint32(l2))=0
i=8
if uint32(i)<=uint32(l1){goto b
}
j=l1
c:f=0
b=g
h=g
d:if b==base.I64_extend_i32_u(j)*7{c=e
goto a
}
k=l0+f
o=int64(*_u8(a,uint32(k)))
d=o&127<<(uint(b)%64)|h
*_i64(a,uint32(l2))=d
l=f+1
p=int32(*_i8(a,uint32(k)))
if p<0{f=l
b=b+7
h=d
goto d
}
if l3!=0{goto e
}
f:if 4294967295<uint64(d){goto g
}
n=0
h:c=n
a:return c
b:j=i
goto c
e: *_i32(a,uint32(l3))=l
goto f
g:n= -1
goto h
}
func Fn26994(m*base.Module,l0 int32){a:=m.M
var e,q,f,r,g,b,h,i,j,s,c,t,d,u,k,l int32
var v,n,o,p int32
*_i64(a,uint32(l0)+uint32(_consts[143]))=0
e= *_i32(a,uint32(l0)+uint32(_consts[140]))
q= *_i32(a,uint32(e)+40)
if q==0{goto a
}
f=e+40
r= *_i32(a,uint32(l0)+216)
g= *_i32(a,uint32(r)+4)
b=16017
c:if b==16024{goto a
}
h=b-16016
i=0
if 7<uint32((h-1)&255){c=i
goto b
}
j= *_i32(a,uint32(l0+h<<2+216))
if j== -1{c=i
goto b
}
s= *_i32(a,uint32(l0+j<<2+396))
c=s
b:if c!=0{goto d
}
d=0
e:u= *_i32(a,uint32(f))
if u==0{goto f
}
k=d-g
l=1
v= *_i32(a,uint32(f)+4)
n=l<<(uint(v)%32)
o=k&(n-l)-n&k
g:if 0<o{goto h
}
if d!=g{goto i
}
p=255
j: *_u8(a,uint32(l0+b))=uint8(p)
i:b=b+1
goto c
a:return
d:t= *_i32(a,uint32(c)+4)
d=t
goto e
f:o=0
goto g
h:p=1
goto j
}
func Fn27104(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
*_i32(a,uint32(l0)+uint32(_consts[144]))=17317
*_i32(a,uint32(l0)+uint32(_consts[145]))=17318
b=17319
*_i32(a,uint32(l0)+uint32(_consts[146]))=b
*_i32(a,uint32(l0)+uint32(_consts[147]))=b
*_i32(a,uint32(l0)+uint32(_consts[148]))=b
*_i32(a,uint32(l0)+uint32(_consts[149]))=b
if l1&1!=0{*_i32(a,uint32(l0)+uint32(_consts[147]))=17320
*_i32(a,uint32(l0)+uint32(_consts[149]))=17321
}else{}
if 2<=uint32(l1){*_i32(a,uint32(l0)+uint32(_consts[144]))=17322
*_i32(a,uint32(l0)+uint32(_consts[145]))=17323
*_i32(a,uint32(l0)+uint32(_consts[146]))=17324
*_i32(a,uint32(l0)+uint32(_consts[148]))=17325
}else{}
return
}
func Fn27123(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var q,b,f,g,r,c,s,h,i,j,t,d,k,l,u,e int32
var v,n,o,p int32
q= *_i32(a,uint32(l1)+4080)
b=1-l5
f=l3<<4
g=q<<(uint(b)%32)-f+ -64
r=int32(*_u16(a,uint32(l2)+2))
c=base.I32_extend16_s(r<<(uint(b)%32))
s= *_i32(a,uint32(l1)+4084)
h=int32(int64(f)+int64(s<<(uint(b)%32)))+48
if c<h{i=c
}else{i=h
}
if c<g{j=g
}else{j=i
}
*_u16(a,uint32(l0)+2)=uint16(j)
t= *_i32(a,uint32(l1)+4088)
d=1-l6
k=l4<<4
l=t<<(uint(d)%32)-k+ -64
u=int32(*_u16(a,uint32(l2)))
e=base.I32_extend16_s(u<<(uint(d)%32))
v= *_i32(a,uint32(l1)+4092)
n=int32(int64(k)+int64(v<<(uint(d)%32)))+48
if e<n{o=e
}else{o=n
}
if e<l{p=l
}else{p=o
}
*_u16(a,uint32(l0))=uint16(p)
return
}
func Fn27250(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ai,d,aj,n,ak,o,p,c,b,A,B,C,D,E,F,G int32
var H,I,J,K,q,L,al,am,an,e,N,O,P,ao,ap,Q int32
var R,S,T,f,r,aq,ar,i,j,s,U,V,W,X,Y,as int32
var g,Z,aa,k,ab,at,au,t,u,v,av,aw,ac,ad,ax,ay int32
var h,ae,af,l,ag,az,aA,w,x,y,aB,ah,aC,aD,z int32
var aE,aF,aG,aH int64
ai=m.G0
d=ai-160
m.G0=d
aj= *_i32(a,uint32(l0)+2824)
n= *_i32(a,uint32(aj)+228)
ak=int32(*_u8(a,uint32(n)+uint32(_consts[150])))
if ak!=0{z=4
}else{o= *_i32(a,uint32(l1))
if o==0{z=8
}else{p=8
c=o+p
b=d+12
A= *_i32(a,uint32(c)+64)
*_i32(a,uint32(b)+40)=A
B= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b)+44)=B
C= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b)+48)=C
D= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+16)=D
E= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+24)=E
aE= *_i64(a,uint32(c)+48)
F= *_i32(a,uint32(c)+28)
*_i32(a,uint32(b))=F
G= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+8)=G
H= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+4)=int32(uint32(F+H)>>(uint(H)%32))
I= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+12)=int32(uint32(G+I)>>(uint(I)%32))
J= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+20)=int32(uint32(D+J)>>(uint(J)%32))
*_i64(a,uint32(b)+128)=aE
K= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+28)=int32(uint32(E+K)>>(uint(K)%32))
q= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+32)=q
L= *_i32(a,uint32(c)+80)
*_i32(a,uint32(b)+36)=L
al= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+104)=al
aF= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+108)=aF
aG= *_i64(a,uint32(c)+20)
*_i64(a,uint32(b)+120)=aG
am= *_i32(a,uint32(c)+16)
*_u8(a,uint32(b)+116)=uint8(am)
an=int32(*_u8(a,uint32(c)+1))
if an&p==0{O=q
P=0
}else{e=1
*_i32(a,uint32(b)+48)=int32(uint32(C)>>(uint(e)%32))
*_i32(a,uint32(b)+44)=int32(uint32(B)>>(uint(e)%32))
*_i32(a,uint32(b)+40)=int32(uint32(A)>>(uint(e)%32))
*_i32(a,uint32(b)+36)=L>>(uint(e)%32)
N=q>>(uint(e)%32)
*_i32(a,uint32(b)+32)=N
O=N
P=p
}
*_i32(a,uint32(b)+140)=P
aH= *_i64(a,uint32(c)+56)
*_i64(a,uint32(b)+92)=aH
ao= *_i32(a,uint32(c)+120)
*_i32(a,uint32(b)+144)=ao
ap= *_i32(a,uint32(c)+28)
Q=base.I32_div_s(O-(ap+31)&-32,int32(2))
R=0
if R<Q{S=Q
}else{S=R
}
*_i32(a,uint32(b)+84)=S
T= *_i32(a,uint32(o))
if 7<uint32(T){}else{f= *_i32(a,uint32(n+T<<2)+uint32(_consts[151]))
if f==0{}else{r=f+1228
aq= *_i32(a,uint32(n)+uint32(_consts[152]))
ar=int32(*_u8(a,uint32(aq)+77))
if ar!=0{i=1
}else{i=3
}
j=0
if j<i{s=i
}else{s=j
}
U=d+44
V=f+1260
W=f+1236
X=d+52
Y=f+1268
as=int32(*_u8(a,uint32(r)+140))
if as&8!=0{g=j
for{if g==s{break
}
Z=0
aa=2
k=base.B2i32(g!=Z)<<(uint(aa)%32)
ab=g<<(uint(aa)%32)
at= *_i32(a,uint32(X+ab))
au= *_i32(a,uint32(ab+Y))
t=at
u=au
v=Z
for{av= *_i32(a,uint32(k+W))
if av<=v{break
}
aw= *_i32(a,uint32(r+k))
ac=aw<<1
if ac!=0{ad=1
base.MemoryCopy(m,t<<(uint(ad)%32),u<<(uint(ad)%32),ac)
}else{}
ax= *_i32(a,uint32(U+k))
ay= *_i32(a,uint32(k+V))
t=t+ax
u=u+ay
v=v+1
continue
break
}
g=g+1
continue
break
}
}else{h=j
for{if h==s{break
}
ae=0
af=2
l=base.B2i32(h!=ae)<<(uint(af)%32)
ag=h<<(uint(af)%32)
az= *_i32(a,uint32(X+ag))
aA= *_i32(a,uint32(ag+Y))
w=az
x=aA
y=ae
for{aB= *_i32(a,uint32(l+W))
if aB<=y{break
}
ah= *_i32(a,uint32(r+l))
if ah!=0{base.MemoryCopy(m,w,x,ah)
}else{}
aC= *_i32(a,uint32(U+l))
aD= *_i32(a,uint32(l+V))
w=w+aC
x=x+aD
y=y+1
continue
break
}
h=h+1
continue
break
}
}
Fn26132(m,d+12,i)
a=m.M
}
}
z=0
}
}
m.G0=d+160
return z
}
func Fn27490(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,c,d,e,f,b int32
if l1==0{b=l0
goto a
}
if l2-1<=l1{goto b
}
a=l0-l1
c=a>>31
d=a^c-c
if l1<<1<l2{goto c
}
if d<l2-l1{goto d
}
b=l2+(l0^ -1)
a:return b
b:return l2+(l0^ -1)
c:if l1<d{b=l0
goto a
}
if!(0<a){return 0-a<<1
}
e=1
return a<<(uint(e)%32)-e
d:if!(0<a){return 0-a<<1
}
f=1
return a<<(uint(f)%32)-f
}
func Fn27517(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var N,j,x,y,O,z,P,k,Q,A,B,R,C,d,e,b int32
var f,l,n,o,p,D,E,F,q,S,T,r,U,G,H,V int32
var I,g,h,c,i,s,t,u,v,J,K,L,w,W,X int32
var Y int64
N= *_i32(a,uint32(l0))
j=4
c:if 0<j{goto d
}
O= *_i32(a,uint32(l0))
z=O<<4
P= *_i32(a,uint32(z)+uint32(_consts[153]))
if P!=0{goto e
}
f:r=128
U=int32(*_u16(a,uint32(l1)+8))
G=32
H=65535
V=int32(*_u16(a,uint32(l0)+8))
I=0
g=Fn27485(m,r,(U+G)&H,(V+G)&H)
a=m.M
h=I
c=I
g:if h!=0{goto h
}
i=4
i:if r<=int32(int64(c)+int64(int32(3)<<(uint(i)%32))){goto j
}
L=1
w=int32(int64(L<<(uint(i)%32))+int64(c))
W=base.B2i32(w<=g)
Fn27487(m,l2,W)
a=m.M
if w<=g{h=h+L
c=w
goto g
}
Fn27486(m,l2,g-c,i)
a=m.M
a:X= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=X
Y= *_i64(a,uint32(l0))
*_i64(a,uint32(l1))=Y
return
d:x=1
y=j-x
Fn27487(m,l2,int32(uint32(N)>>(uint(y)%32))&x)
a=m.M
j=y
goto c
e:k=128
Q=int32(*_u16(a,uint32(l1)+4))
A=96
B=65535
R=int32(*_u16(a,uint32(l0)+4))
C=0
d=Fn27485(m,k,(Q+A)&B,(R+A)&B)
a=m.M
e=C
b=C
k:if e!=0{goto l
}
f=4
m:if k<=int32(int64(b)+int64(int32(3)<<(uint(f)%32))){goto n
}
F=1
q=int32(int64(F<<(uint(f)%32))+int64(b))
S=base.B2i32(q<=d)
Fn27487(m,l2,S)
a=m.M
if q<=d{e=e+F
b=q
goto k
}
Fn27486(m,l2,d-b,f)
a=m.M
b:T= *_i32(a,uint32(z)+uint32(_consts[154]))
if T==0{goto a
}
goto f
l:f=e+3
goto m
n:l=(k-b)&65535
if uint32(l)<2{goto b
}
n=(d-b)&65535
o=base.I32_clz(l)^31
p=int32(2)<<(uint(o)%32)-l
if!(n<p){D=n-p
E=1
Fn27486(m,l2,int32(uint32(D)>>(uint(E)%32))+p,o)
a=m.M
Fn27487(m,l2,D&E)
a=m.M
goto b
}
Fn27486(m,l2,n,o)
a=m.M
goto b
h:i=h+3
goto i
j:s=(r-c)&65535
if uint32(s)<2{goto a
}
t=(g-c)&65535
u=base.I32_clz(s)^31
v=int32(2)<<(uint(u)%32)-s
if!(t<v){J=t-v
K=1
Fn27486(m,l2,int32(uint32(J)>>(uint(K)%32))+v,u)
a=m.M
Fn27487(m,l2,J&K)
a=m.M
goto a
}
Fn27486(m,l2,t,u)
a=m.M
goto a
}
func Fn27721(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,B int32
var C,D,E,g,n,o,d,p,R,S,T,U,V,F,G,H int32
var q,r,s,t,u,v,e,w,W,X,x,Y,y,Z,I,h int32
var aa int32
var J int64
K=m.G0
b=K-98560
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=256
f=l0<<(uint(i)%32)
j=b+65536
k=0
for{if 129!=k{c=0
l=128
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
P=int32(*_u16(a,uint32(c+(f+2))))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u16(a,uint32(j+c))=uint16(Q)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-A)+c
j=j+A
k=k+1
continue
}
break
break
}
B=128
C=l3<<1
D=0
E=256
g=b+65536
n=b+32768
o=D
for{if base.B2i32(B==o)==0{d=0
p=B
for{if p!=0{R=int32(*_u8(a,uint32(C)+uint32(_consts[155])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(C)+uint32(_consts[156])))
U=int32(*_u16(a,uint32(d+(g+E))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(n+d))=uint16(V)
d=d+2
p=p-1
continue
}
break
break
}
g=g+D+d
n=n+E
o=o+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=128
q=1
r=256
s=int32(uint32(b+32768)>>(uint(F)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=G<<(uint(q)%32)
v=0
for{if base.B2i32(v==H)==0{e=0
w=H
for{if w!=0{W=int32(*_u16(a,uint32(e+t)))
X=int32(*_u16(a,uint32(s+e)))
x=1
Y=int32(uint32(W+X+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(Y)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
y=128
Z=m.G0
I=16
h=Z-I
m.G0=h
Fn27713(m,G,y,l4,l5,y,y,l6,h+12)
a=m.M
J=int64(*_i32(a,uint32(h)+12))
aa= *_i32(a,uint32(l6))
m.G0=h+I
m.G0=b+98560
return aa-base.I32_wrap_i64(int64(uint64(J*J)>>14))
}
func Fn27723(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var N,b,i,z,A,f,j,k,c,l,O,P,Q,R,S,B int32
var C,D,E,g,n,o,d,p,T,U,V,W,X,F,G,H int32
var q,r,s,t,u,v,e,w,Y,Z,x,aa,y,ab,I,h int32
var J int32
var K,ac,L int64
N=m.G0
b=N-98560
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=256
f=l0<<(uint(i)%32)
j=b+65536
k=0
for{if 129!=k{c=0
l=128
for{if l!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
R=int32(*_u16(a,uint32(c+(f+2))))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u16(a,uint32(j+c))=uint16(S)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-A)+c
j=j+A
k=k+1
continue
}
break
break
}
B=128
C=l3<<1
D=0
E=256
g=b+65536
n=b+32768
o=D
for{if base.B2i32(B==o)==0{d=0
p=B
for{if p!=0{T=int32(*_u8(a,uint32(C)+uint32(_consts[155])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(C)+uint32(_consts[156])))
W=int32(*_u16(a,uint32(d+(g+E))))
X=int32(uint32(T*U+V*W- -64)>>7)
*_u16(a,uint32(n+d))=uint16(X)
d=d+2
p=p-1
continue
}
break
break
}
g=g+D+d
n=n+E
o=o+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=128
q=1
r=256
s=int32(uint32(b+32768)>>(uint(F)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=G<<(uint(q)%32)
v=0
for{if base.B2i32(v==H)==0{e=0
w=H
for{if w!=0{Y=int32(*_u16(a,uint32(e+t)))
Z=int32(*_u16(a,uint32(s+e)))
x=1
aa=int32(uint32(Y+Z+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(aa)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
y=128
ab=m.G0
I=16
h=ab-I
m.G0=h
Fn27715(m,G,y,l4,l5,y,y,l6,h+12)
a=m.M
K=int64(*_i32(a,uint32(h)+12))
ac=int64(*_u32(a,uint32(l6)))
m.G0=h+I
L=ac-int64(uint64(K*K)>>14)
if 0<=L{J=base.I32_wrap_i64(L)
}else{J=0
}
m.G0=b+98560
return J
}
func Fn27724(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var N,b,i,z,A,f,j,k,c,l,O,P,Q,R,S,B int32
var C,D,E,g,n,o,d,p,T,U,V,W,X,F,G,H int32
var q,r,s,t,u,v,e,w,Y,Z,x,aa,y,ab,I,h int32
var J int32
var K,ac,L int64
N=m.G0
b=N-98560
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=256
f=l0<<(uint(i)%32)
j=b+65536
k=0
for{if 129!=k{c=0
l=128
for{if l!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
R=int32(*_u16(a,uint32(c+(f+2))))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u16(a,uint32(j+c))=uint16(S)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-A)+c
j=j+A
k=k+1
continue
}
break
break
}
B=128
C=l3<<1
D=0
E=256
g=b+65536
n=b+32768
o=D
for{if base.B2i32(B==o)==0{d=0
p=B
for{if p!=0{T=int32(*_u8(a,uint32(C)+uint32(_consts[155])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(C)+uint32(_consts[156])))
W=int32(*_u16(a,uint32(d+(g+E))))
X=int32(uint32(T*U+V*W- -64)>>7)
*_u16(a,uint32(n+d))=uint16(X)
d=d+2
p=p-1
continue
}
break
break
}
g=g+D+d
n=n+E
o=o+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=128
q=1
r=256
s=int32(uint32(b+32768)>>(uint(F)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=G<<(uint(q)%32)
v=0
for{if base.B2i32(v==H)==0{e=0
w=H
for{if w!=0{Y=int32(*_u16(a,uint32(e+t)))
Z=int32(*_u16(a,uint32(s+e)))
x=1
aa=int32(uint32(Y+Z+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(aa)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
y=128
ab=m.G0
I=16
h=ab-I
m.G0=h
Fn27717(m,G,y,l4,l5,y,y,l6,h+12)
a=m.M
K=int64(*_i32(a,uint32(h)+12))
ac=int64(*_u32(a,uint32(l6)))
m.G0=h+I
L=ac-int64(uint64(K*K)>>14)
if 0<=L{J=base.I32_wrap_i64(L)
}else{J=0
}
m.G0=b+98560
return J
}
func Fn27731(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var I,b,i,y,z,f,j,k,c,l,J,K,L,N,O,A int32
var B,C,g,n,o,d,p,P,Q,R,S,T,D,E,q,r int32
var s,t,u,v,e,w,U,V,x,W,F,X,G,h,Y int32
var H int64
I=m.G0
b=I-49408
m.G0=b
i=1
y=l2<<(uint(i)%32)
z=256
f=l0<<(uint(i)%32)
j=b+32768
k=0
for{if 65!=k{c=0
l=128
for{if l!=0{J=int32(*_u8(a,uint32(y)+uint32(_consts[155])))
K=int32(*_u16(a,uint32(f+c)))
L=int32(*_u8(a,uint32(y)+uint32(_consts[156])))
N=int32(*_u16(a,uint32(c+(f+2))))
O=int32(uint32(J*K+L*N- -64)>>7)
*_u16(a,uint32(j+c))=uint16(O)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-z)+c
j=j+z
k=k+1
continue
}
break
break
}
A=l3<<1
B=0
C=256
g=b+32768
n=b+16384
o=B
for{if base.B2i32(64==o)==0{d=0
p=128
for{if p!=0{P=int32(*_u8(a,uint32(A)+uint32(_consts[155])))
Q=int32(*_u16(a,uint32(g+d)))
R=int32(*_u8(a,uint32(A)+uint32(_consts[156])))
S=int32(*_u16(a,uint32(d+(g+C))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(n+d))=uint16(T)
d=d+2
p=p-1
continue
}
break
break
}
g=g+B+d
n=n+C
o=o+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
q=1
r=256
s=int32(uint32(b+16384)>>(uint(D)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=E<<(uint(q)%32)
v=0
for{if base.B2i32(v==64)==0{e=0
w=128
for{if w!=0{U=int32(*_u16(a,uint32(e+t)))
V=int32(*_u16(a,uint32(s+e)))
x=1
W=int32(uint32(U+V+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(W)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
F=128
X=m.G0
G=16
h=X-G
m.G0=h
Fn27713(m,E,F,l4,l5,F,64,l6,h+12)
a=m.M
H=int64(*_i32(a,uint32(h)+12))
Y= *_i32(a,uint32(l6))
m.G0=h+G
m.G0=b+49408
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>13))
}
func Fn27732(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,y,z,f,j,k,c,l,L,N,O,P,Q,A int32
var B,C,g,n,o,d,p,R,S,T,U,V,D,E,q,r int32
var s,t,u,v,e,w,W,X,x,Y,F,Z,G,h,H int32
var I,aa,J int64
K=m.G0
b=K-49408
m.G0=b
i=1
y=l2<<(uint(i)%32)
z=256
f=l0<<(uint(i)%32)
j=b+32768
k=0
for{if 65!=k{c=0
l=128
for{if l!=0{L=int32(*_u8(a,uint32(y)+uint32(_consts[155])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[156])))
P=int32(*_u16(a,uint32(c+(f+2))))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u16(a,uint32(j+c))=uint16(Q)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-z)+c
j=j+z
k=k+1
continue
}
break
break
}
A=l3<<1
B=0
C=256
g=b+32768
n=b+16384
o=B
for{if base.B2i32(64==o)==0{d=0
p=128
for{if p!=0{R=int32(*_u8(a,uint32(A)+uint32(_consts[155])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(A)+uint32(_consts[156])))
U=int32(*_u16(a,uint32(d+(g+C))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(n+d))=uint16(V)
d=d+2
p=p-1
continue
}
break
break
}
g=g+B+d
n=n+C
o=o+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
q=1
r=256
s=int32(uint32(b+16384)>>(uint(D)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=E<<(uint(q)%32)
v=0
for{if base.B2i32(v==64)==0{e=0
w=128
for{if w!=0{W=int32(*_u16(a,uint32(e+t)))
X=int32(*_u16(a,uint32(s+e)))
x=1
Y=int32(uint32(W+X+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(Y)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
F=128
Z=m.G0
G=16
h=Z-G
m.G0=h
Fn27715(m,E,F,l4,l5,F,64,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+G
J=aa-int64(uint64(I*I)>>13)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+49408
return H
}
func Fn27733(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,y,z,f,j,k,c,l,L,N,O,P,Q,A int32
var B,C,g,n,o,d,p,R,S,T,U,V,D,E,q,r int32
var s,t,u,v,e,w,W,X,x,Y,F,Z,G,h,H int32
var I,aa,J int64
K=m.G0
b=K-49408
m.G0=b
i=1
y=l2<<(uint(i)%32)
z=256
f=l0<<(uint(i)%32)
j=b+32768
k=0
for{if 65!=k{c=0
l=128
for{if l!=0{L=int32(*_u8(a,uint32(y)+uint32(_consts[155])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[156])))
P=int32(*_u16(a,uint32(c+(f+2))))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u16(a,uint32(j+c))=uint16(Q)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-z)+c
j=j+z
k=k+1
continue
}
break
break
}
A=l3<<1
B=0
C=256
g=b+32768
n=b+16384
o=B
for{if base.B2i32(64==o)==0{d=0
p=128
for{if p!=0{R=int32(*_u8(a,uint32(A)+uint32(_consts[155])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(A)+uint32(_consts[156])))
U=int32(*_u16(a,uint32(d+(g+C))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(n+d))=uint16(V)
d=d+2
p=p-1
continue
}
break
break
}
g=g+B+d
n=n+C
o=o+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
q=1
r=256
s=int32(uint32(b+16384)>>(uint(D)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=E<<(uint(q)%32)
v=0
for{if base.B2i32(v==64)==0{e=0
w=128
for{if w!=0{W=int32(*_u16(a,uint32(e+t)))
X=int32(*_u16(a,uint32(s+e)))
x=1
Y=int32(uint32(W+X+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(Y)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
F=128
Z=m.G0
G=16
h=Z-G
m.G0=h
Fn27717(m,E,F,l4,l5,F,64,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+G
J=aa-int64(uint64(I*I)>>13)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+49408
return H
}
func Fn27740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var I,b,i,z,A,f,j,k,c,l,J,K,L,N,O,n int32
var B,C,g,o,p,d,q,P,Q,R,S,T,D,E,r,s int32
var t,u,v,w,e,x,U,V,y,W,F,X,G,h,Y int32
var H int64
I=m.G0
b=I-49280
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=128
f=l0<<(uint(i)%32)
j=b+32768
k=0
for{if 129!=k{c=0
l=64
for{if l!=0{J=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
K=int32(*_u16(a,uint32(f+c)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
N=int32(*_u16(a,uint32(c+(f+2))))
O=int32(uint32(J*K+L*N- -64)>>7)
*_u16(a,uint32(j+c))=uint16(O)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-A)+c
j=j+A
k=k+1
continue
}
break
break
}
n=128
B=l3<<1
C=0
g=b+32768
o=b+16384
p=C
for{if base.B2i32(n==p)==0{d=0
q=64
for{if q!=0{P=int32(*_u8(a,uint32(B)+uint32(_consts[155])))
Q=int32(*_u16(a,uint32(g+d)))
R=int32(*_u8(a,uint32(B)+uint32(_consts[156])))
S=int32(*_u16(a,uint32(d+(g+n))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(o+d))=uint16(T)
d=d+2
q=q-1
continue
}
break
break
}
g=g+C+d
o=o+n
p=p+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
r=1
s=128
t=int32(uint32(b+16384)>>(uint(D)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=E<<(uint(r)%32)
w=0
for{if base.B2i32(w==128)==0{e=0
x=64
for{if x!=0{U=int32(*_u16(a,uint32(e+u)))
V=int32(*_u16(a,uint32(t+e)))
y=1
W=int32(uint32(U+V+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(W)
e=e+2
x=x-y
continue
}
break
break
}
t=t+s
u=u+s
v=v+s
w=w+1
continue
}
break
break
}
F=64
X=m.G0
G=16
h=X-G
m.G0=h
Fn27713(m,E,F,l4,l5,F,128,l6,h+12)
a=m.M
H=int64(*_i32(a,uint32(h)+12))
Y= *_i32(a,uint32(l6))
m.G0=h+G
m.G0=b+49280
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>13))
}
func Fn27741(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,n int32
var B,C,g,o,p,d,q,R,S,T,U,V,D,E,r,s int32
var t,u,v,w,e,x,W,X,y,Y,F,Z,G,h,H int32
var I,aa,J int64
K=m.G0
b=K-49280
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=128
f=l0<<(uint(i)%32)
j=b+32768
k=0
for{if 129!=k{c=0
l=64
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
P=int32(*_u16(a,uint32(c+(f+2))))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u16(a,uint32(j+c))=uint16(Q)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-A)+c
j=j+A
k=k+1
continue
}
break
break
}
n=128
B=l3<<1
C=0
g=b+32768
o=b+16384
p=C
for{if base.B2i32(n==p)==0{d=0
q=64
for{if q!=0{R=int32(*_u8(a,uint32(B)+uint32(_consts[155])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(B)+uint32(_consts[156])))
U=int32(*_u16(a,uint32(d+(g+n))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(o+d))=uint16(V)
d=d+2
q=q-1
continue
}
break
break
}
g=g+C+d
o=o+n
p=p+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
r=1
s=128
t=int32(uint32(b+16384)>>(uint(D)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=E<<(uint(r)%32)
w=0
for{if base.B2i32(w==128)==0{e=0
x=64
for{if x!=0{W=int32(*_u16(a,uint32(e+u)))
X=int32(*_u16(a,uint32(t+e)))
y=1
Y=int32(uint32(W+X+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(Y)
e=e+2
x=x-y
continue
}
break
break
}
t=t+s
u=u+s
v=v+s
w=w+1
continue
}
break
break
}
F=64
Z=m.G0
G=16
h=Z-G
m.G0=h
Fn27715(m,E,F,l4,l5,F,128,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+G
J=aa-int64(uint64(I*I)>>13)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+49280
return H
}
func Fn27742(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,n int32
var B,C,g,o,p,d,q,R,S,T,U,V,D,E,r,s int32
var t,u,v,w,e,x,W,X,y,Y,F,Z,G,h,H int32
var I,aa,J int64
K=m.G0
b=K-49280
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=128
f=l0<<(uint(i)%32)
j=b+32768
k=0
for{if 129!=k{c=0
l=64
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
P=int32(*_u16(a,uint32(c+(f+2))))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u16(a,uint32(j+c))=uint16(Q)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-A)+c
j=j+A
k=k+1
continue
}
break
break
}
n=128
B=l3<<1
C=0
g=b+32768
o=b+16384
p=C
for{if base.B2i32(n==p)==0{d=0
q=64
for{if q!=0{R=int32(*_u8(a,uint32(B)+uint32(_consts[155])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(B)+uint32(_consts[156])))
U=int32(*_u16(a,uint32(d+(g+n))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(o+d))=uint16(V)
d=d+2
q=q-1
continue
}
break
break
}
g=g+C+d
o=o+n
p=p+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
r=1
s=128
t=int32(uint32(b+16384)>>(uint(D)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=E<<(uint(r)%32)
w=0
for{if base.B2i32(w==128)==0{e=0
x=64
for{if x!=0{W=int32(*_u16(a,uint32(e+u)))
X=int32(*_u16(a,uint32(t+e)))
y=1
Y=int32(uint32(W+X+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(Y)
e=e+2
x=x-y
continue
}
break
break
}
t=t+s
u=u+s
v=v+s
w=w+1
continue
}
break
break
}
F=64
Z=m.G0
G=16
h=Z-G
m.G0=h
Fn27717(m,E,F,l4,l5,F,128,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+G
J=aa-int64(uint64(I*I)>>13)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+49280
return H
}
func Fn27749(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,B int32
var C,D,E,g,n,o,d,p,R,S,T,U,V,F,G,H int32
var q,r,s,t,u,v,e,w,W,X,x,Y,y,Z,I,h int32
var aa int32
var J int64
K=m.G0
b=K-24704
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=128
f=l0<<(uint(i)%32)
j=b+16384
k=0
for{if 65!=k{c=0
l=64
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
P=int32(*_u16(a,uint32(c+(f+2))))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u16(a,uint32(j+c))=uint16(Q)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-A)+c
j=j+A
k=k+1
continue
}
break
break
}
B=64
C=l3<<1
D=0
E=128
g=b+16384
n=b- -8192
o=D
for{if base.B2i32(B==o)==0{d=0
p=B
for{if p!=0{R=int32(*_u8(a,uint32(C)+uint32(_consts[155])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(C)+uint32(_consts[156])))
U=int32(*_u16(a,uint32(d+(g+E))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(n+d))=uint16(V)
d=d+2
p=p-1
continue
}
break
break
}
g=g+D+d
n=n+E
o=o+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=64
q=1
r=128
s=int32(uint32(b- -8192)>>(uint(F)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=G<<(uint(q)%32)
v=0
for{if base.B2i32(v==H)==0{e=0
w=H
for{if w!=0{W=int32(*_u16(a,uint32(e+t)))
X=int32(*_u16(a,uint32(s+e)))
x=1
Y=int32(uint32(W+X+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(Y)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
y=64
Z=m.G0
I=16
h=Z-I
m.G0=h
Fn27713(m,G,y,l4,l5,y,y,l6,h+12)
a=m.M
J=int64(*_i32(a,uint32(h)+12))
aa= *_i32(a,uint32(l6))
m.G0=h+I
m.G0=b+24704
return aa-base.I32_wrap_i64(int64(uint64(J*J)>>12))
}
func Fn27750(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var N,b,i,z,A,f,j,k,c,l,O,P,Q,R,S,B int32
var C,D,E,g,n,o,d,p,T,U,V,W,X,F,G,H int32
var q,r,s,t,u,v,e,w,Y,Z,x,aa,y,ab,I,h int32
var J int32
var K,ac,L int64
N=m.G0
b=N-24704
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=128
f=l0<<(uint(i)%32)
j=b+16384
k=0
for{if 65!=k{c=0
l=64
for{if l!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
R=int32(*_u16(a,uint32(c+(f+2))))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u16(a,uint32(j+c))=uint16(S)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-A)+c
j=j+A
k=k+1
continue
}
break
break
}
B=64
C=l3<<1
D=0
E=128
g=b+16384
n=b- -8192
o=D
for{if base.B2i32(B==o)==0{d=0
p=B
for{if p!=0{T=int32(*_u8(a,uint32(C)+uint32(_consts[155])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(C)+uint32(_consts[156])))
W=int32(*_u16(a,uint32(d+(g+E))))
X=int32(uint32(T*U+V*W- -64)>>7)
*_u16(a,uint32(n+d))=uint16(X)
d=d+2
p=p-1
continue
}
break
break
}
g=g+D+d
n=n+E
o=o+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=64
q=1
r=128
s=int32(uint32(b- -8192)>>(uint(F)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=G<<(uint(q)%32)
v=0
for{if base.B2i32(v==H)==0{e=0
w=H
for{if w!=0{Y=int32(*_u16(a,uint32(e+t)))
Z=int32(*_u16(a,uint32(s+e)))
x=1
aa=int32(uint32(Y+Z+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(aa)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
y=64
ab=m.G0
I=16
h=ab-I
m.G0=h
Fn27715(m,G,y,l4,l5,y,y,l6,h+12)
a=m.M
K=int64(*_i32(a,uint32(h)+12))
ac=int64(*_u32(a,uint32(l6)))
m.G0=h+I
L=ac-int64(uint64(K*K)>>12)
if 0<=L{J=base.I32_wrap_i64(L)
}else{J=0
}
m.G0=b+24704
return J
}
func Fn27751(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var N,b,i,z,A,f,j,k,c,l,O,P,Q,R,S,B int32
var C,D,E,g,n,o,d,p,T,U,V,W,X,F,G,H int32
var q,r,s,t,u,v,e,w,Y,Z,x,aa,y,ab,I,h int32
var J int32
var K,ac,L int64
N=m.G0
b=N-24704
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=128
f=l0<<(uint(i)%32)
j=b+16384
k=0
for{if 65!=k{c=0
l=64
for{if l!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
R=int32(*_u16(a,uint32(c+(f+2))))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u16(a,uint32(j+c))=uint16(S)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-A)+c
j=j+A
k=k+1
continue
}
break
break
}
B=64
C=l3<<1
D=0
E=128
g=b+16384
n=b- -8192
o=D
for{if base.B2i32(B==o)==0{d=0
p=B
for{if p!=0{T=int32(*_u8(a,uint32(C)+uint32(_consts[155])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(C)+uint32(_consts[156])))
W=int32(*_u16(a,uint32(d+(g+E))))
X=int32(uint32(T*U+V*W- -64)>>7)
*_u16(a,uint32(n+d))=uint16(X)
d=d+2
p=p-1
continue
}
break
break
}
g=g+D+d
n=n+E
o=o+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=64
q=1
r=128
s=int32(uint32(b- -8192)>>(uint(F)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=G<<(uint(q)%32)
v=0
for{if base.B2i32(v==H)==0{e=0
w=H
for{if w!=0{Y=int32(*_u16(a,uint32(e+t)))
Z=int32(*_u16(a,uint32(s+e)))
x=1
aa=int32(uint32(Y+Z+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(aa)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
y=64
ab=m.G0
I=16
h=ab-I
m.G0=h
Fn27717(m,G,y,l4,l5,y,y,l6,h+12)
a=m.M
K=int64(*_i32(a,uint32(h)+12))
ac=int64(*_u32(a,uint32(l6)))
m.G0=h+I
L=ac-int64(uint64(K*K)>>12)
if 0<=L{J=base.I32_wrap_i64(L)
}else{J=0
}
m.G0=b+24704
return J
}
func Fn27942(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var I,b,v,w,x,j,k,f,g,J,K,L,y,N,O,l int32
var z,A,B,n,o,d,h,P,Q,R,S,T,e,C,D,E int32
var p,q,r,s,t,c,F,U,V,W,u,X,G,i,Y int32
var H int64
I=m.G0
b=I-65792
m.G0=b
v=l2<<1
w=256
x=l0
j=b+32768
k=0
for{if base.B2i32(k==129)==0{f=x
g=0
for{if base.B2i32(g==w)==0{J=int32(*_u8(a,uint32(v)+uint32(_consts[155])))
K=int32(*_u8(a,uint32(f)))
L=int32(*_u8(a,uint32(v)+uint32(_consts[156])))
y=f+1
N=int32(*_u8(a,uint32(y)))
O=int32(uint32(J*K+L*N- -64)>>7)
*_u16(a,uint32(j+g))=uint16(O)
f=y
g=g+2
continue
}
break
break
}
x=f+(l1-128)
j=j+w
k=k+1
continue
}
break
break
}
l=128
z=l3<<1
A=0
B=b+32768
n=b+16384
o=A
for{if base.B2i32(l==o)==0{d=B
h=0
for{if base.B2i32(h==l)==0{P=int32(*_u16(a,uint32(d)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
R=int32(*_u16(a,uint32(d+256)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u8(a,uint32(n+h))=uint8(T)
d=d+2
h=h+1
continue
}
break
break
}
B=d+A
n=n+l
o=o+1
continue
}
break
break
}
e=128
C=b+16384
if l9!=0{D=C
}else{D=l6
}
if l9!=0{E=l6
}else{E=C
}
p=b
q=E
r=l7
s=D
t=0
for{if base.B2i32(e==t)==0{c=0
for{if base.B2i32(e==c)==0{F=int32(*_u8(a,uint32(r+c)))
U=int32(*_u8(a,uint32(q+c)))
V=int32(*_u8(a,uint32(c+s)))
W=int32(uint32(F*U+V*(64-F)+32)>>6)
*_u8(a,uint32(p+c))=uint8(W)
c=c+1
continue
}
break
break
}
p=p+e
q=q+e
r=r+l8
s=s+e
t=t+1
continue
}
break
break
}
u=128
X=m.G0
G=16
i=X-G
m.G0=i
Fn27634(m,b,u,l4,l5,u,u,l10,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Y= *_i32(a,uint32(l10))
m.G0=i+G
m.G0=b+65792
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>14))
}
func Fn27983(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var N,b,l,y,z,f,n,o,c,p,O,P,Q,R,S,A int32
var B,C,g,q,r,d,s,T,U,V,W,X,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,Y,Z,aa,J,ab int32
var K,k,ac int32
var L int64
N=m.G0
b=N-12416
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=128
f=l0<<(uint(l)%32)
n=b- -8192
o=0
for{if 33!=o{c=0
p=64
for{if p!=0{O=int32(*_u8(a,uint32(y)+uint32(_consts[155])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(y)+uint32(_consts[156])))
R=int32(*_u16(a,uint32(c+(f+2))))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u16(a,uint32(n+c))=uint16(S)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-z)+c
n=n+z
o=o+1
continue
}
break
break
}
A=l3<<1
B=0
C=128
g=b- -8192
q=b+4096
r=B
for{if base.B2i32(32==r)==0{d=0
s=64
for{if s!=0{T=int32(*_u8(a,uint32(A)+uint32(_consts[155])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(A)+uint32(_consts[156])))
W=int32(*_u16(a,uint32(d+(g+C))))
X=int32(uint32(T*U+V*W- -64)>>7)
*_u16(a,uint32(q+d))=uint16(X)
d=d+2
s=s-1
continue
}
break
break
}
g=g+B+d
q=q+C
r=r+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
t=1
u=128
v=l7
h=int32(uint32(b+4096)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==32)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==64)==0{I=int32(*_u8(a,uint32(j+v)))
Y=int32(*_u16(a,uint32(G+e)))
Z=int32(*_u16(a,uint32(e+F)))
aa=int32(uint32(I*Y+Z*(64-I)+32)>>6)
*_u16(a,uint32(e+x))=uint16(aa)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
J=64
ab=m.G0
K=16
k=ab-K
m.G0=k
Fn27713(m,E,J,l4,l5,J,32,l10,k+12)
a=m.M
L=int64(*_i32(a,uint32(k)+12))
ac= *_i32(a,uint32(l10))
m.G0=k+K
m.G0=b+12416
return ac-base.I32_wrap_i64(int64(uint64(L*L)>>11))
}
func Fn27984(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,y,z,f,n,o,c,p,Q,R,S,T,U,A int32
var B,C,g,q,r,d,s,V,W,X,Y,Z,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-12416
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=128
f=l0<<(uint(l)%32)
n=b- -8192
o=0
for{if 33!=o{c=0
p=64
for{if p!=0{Q=int32(*_u8(a,uint32(y)+uint32(_consts[155])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(y)+uint32(_consts[156])))
T=int32(*_u16(a,uint32(c+(f+2))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(n+c))=uint16(U)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-z)+c
n=n+z
o=o+1
continue
}
break
break
}
A=l3<<1
B=0
C=128
g=b- -8192
q=b+4096
r=B
for{if base.B2i32(32==r)==0{d=0
s=64
for{if s!=0{V=int32(*_u8(a,uint32(A)+uint32(_consts[155])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(A)+uint32(_consts[156])))
Y=int32(*_u16(a,uint32(d+(g+C))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+B+d
q=q+C
r=r+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
t=1
u=128
v=l7
h=int32(uint32(b+4096)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==32)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==64)==0{I=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(G+e)))
ab=int32(*_u16(a,uint32(e+F)))
ac=int32(uint32(I*aa+ab*(64-I)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ac)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
J=64
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27715(m,E,J,l4,l5,J,32,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>11)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+12416
return L
}
func Fn27985(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,y,z,f,n,o,c,p,Q,R,S,T,U,A int32
var B,C,g,q,r,d,s,V,W,X,Y,Z,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-12416
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=128
f=l0<<(uint(l)%32)
n=b- -8192
o=0
for{if 33!=o{c=0
p=64
for{if p!=0{Q=int32(*_u8(a,uint32(y)+uint32(_consts[155])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(y)+uint32(_consts[156])))
T=int32(*_u16(a,uint32(c+(f+2))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(n+c))=uint16(U)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-z)+c
n=n+z
o=o+1
continue
}
break
break
}
A=l3<<1
B=0
C=128
g=b- -8192
q=b+4096
r=B
for{if base.B2i32(32==r)==0{d=0
s=64
for{if s!=0{V=int32(*_u8(a,uint32(A)+uint32(_consts[155])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(A)+uint32(_consts[156])))
Y=int32(*_u16(a,uint32(d+(g+C))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+B+d
q=q+C
r=r+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
t=1
u=128
v=l7
h=int32(uint32(b+4096)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==32)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==64)==0{I=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(G+e)))
ab=int32(*_u16(a,uint32(e+F)))
ac=int32(uint32(I*aa+ab*(64-I)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ac)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
J=64
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27717(m,E,J,l4,l5,J,32,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>11)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+12416
return L
}
func Fn28013(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var N,b,l,z,A,f,n,o,c,p,O,P,Q,R,S,B int32
var C,D,g,q,r,d,s,T,U,V,W,X,E,F,t,u int32
var v,h,i,w,x,G,H,I,e,j,J,Y,Z,aa,K,ab int32
var y,k,ac int32
var L int64
N=m.G0
b=N-6272
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=128
f=l0<<(uint(l)%32)
n=b+4096
o=0
for{if 17!=o{c=0
p=64
for{if p!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
R=int32(*_u16(a,uint32(c+(f+2))))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u16(a,uint32(n+c))=uint16(S)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-A)+c
n=n+A
o=o+1
continue
}
break
break
}
B=l3<<1
C=0
D=128
g=b+4096
q=b+2048
r=C
for{if base.B2i32(16==r)==0{d=0
s=64
for{if s!=0{T=int32(*_u8(a,uint32(B)+uint32(_consts[155])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(B)+uint32(_consts[156])))
W=int32(*_u16(a,uint32(d+(g+D))))
X=int32(uint32(T*U+V*W- -64)>>7)
*_u16(a,uint32(q+d))=uint16(X)
d=d+2
s=s-1
continue
}
break
break
}
g=g+C+d
q=q+D
r=r+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
t=1
u=128
v=l7
h=int32(uint32(b+2048)>>(uint(E)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=F<<(uint(t)%32)
for{if base.B2i32(w==16)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==64)==0{J=int32(*_u8(a,uint32(j+v)))
Y=int32(*_u16(a,uint32(H+e)))
Z=int32(*_u16(a,uint32(e+G)))
aa=int32(uint32(J*Y+Z*(64-J)+32)>>6)
*_u16(a,uint32(e+x))=uint16(aa)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
K=64
ab=m.G0
y=16
k=ab-y
m.G0=k
Fn27713(m,F,K,l4,l5,K,y,l10,k+12)
a=m.M
L=int64(*_i32(a,uint32(k)+12))
ac= *_i32(a,uint32(l10))
m.G0=k+y
m.G0=b+6272
return ac-base.I32_wrap_i64(int64(uint64(L*L)>>10))
}
func Fn28014(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,B int32
var C,D,g,q,r,d,s,V,W,X,Y,Z,E,F,t,u int32
var v,h,i,w,x,G,H,I,e,j,J,aa,ab,ac,K,ad int32
var y,k,L int32
var N,ae,O int64
P=m.G0
b=P-6272
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=128
f=l0<<(uint(l)%32)
n=b+4096
o=0
for{if 17!=o{c=0
p=64
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
T=int32(*_u16(a,uint32(c+(f+2))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(n+c))=uint16(U)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-A)+c
n=n+A
o=o+1
continue
}
break
break
}
B=l3<<1
C=0
D=128
g=b+4096
q=b+2048
r=C
for{if base.B2i32(16==r)==0{d=0
s=64
for{if s!=0{V=int32(*_u8(a,uint32(B)+uint32(_consts[155])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(B)+uint32(_consts[156])))
Y=int32(*_u16(a,uint32(d+(g+D))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+C+d
q=q+D
r=r+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
t=1
u=128
v=l7
h=int32(uint32(b+2048)>>(uint(E)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=F<<(uint(t)%32)
for{if base.B2i32(w==16)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==64)==0{J=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(H+e)))
ab=int32(*_u16(a,uint32(e+G)))
ac=int32(uint32(J*aa+ab*(64-J)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ac)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
K=64
ad=m.G0
y=16
k=ad-y
m.G0=k
Fn27715(m,F,K,l4,l5,K,y,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+y
O=ae-int64(uint64(N*N)>>10)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+6272
return L
}
func Fn28015(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,B int32
var C,D,g,q,r,d,s,V,W,X,Y,Z,E,F,t,u int32
var v,h,i,w,x,G,H,I,e,j,J,aa,ab,ac,K,ad int32
var y,k,L int32
var N,ae,O int64
P=m.G0
b=P-6272
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=128
f=l0<<(uint(l)%32)
n=b+4096
o=0
for{if 17!=o{c=0
p=64
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[155])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[156])))
T=int32(*_u16(a,uint32(c+(f+2))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(n+c))=uint16(U)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-A)+c
n=n+A
o=o+1
continue
}
break
break
}
B=l3<<1
C=0
D=128
g=b+4096
q=b+2048
r=C
for{if base.B2i32(16==r)==0{d=0
s=64
for{if s!=0{V=int32(*_u8(a,uint32(B)+uint32(_consts[155])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(B)+uint32(_consts[156])))
Y=int32(*_u16(a,uint32(d+(g+D))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+C+d
q=q+D
r=r+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
t=1
u=128
v=l7
h=int32(uint32(b+2048)>>(uint(E)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=F<<(uint(t)%32)
for{if base.B2i32(w==16)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==64)==0{J=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(H+e)))
ab=int32(*_u16(a,uint32(e+G)))
ac=int32(uint32(J*aa+ab*(64-J)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ac)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
K=64
ad=m.G0
y=16
k=ad-y
m.G0=k
Fn27717(m,F,K,l4,l5,K,y,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+y
O=ae-int64(uint64(N*N)>>10)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+6272
return L
}
func Fn28197(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{p:=m.M
var a,j,k,l,b,c,d,e,f,g,n,q,r,o int32
var h,i int64
a=0
if a<l5{j=l5
}else{j=a
}
k=0
if k<l4{l=l4
}else{l=k
}
b=l0
c=l2
d=a
h=0
for{if d!=j{e=b
f=c
g=l
i=h
for{if g!=0{n=1
q=int32(*(*uint8)(unsafe.Add(p,uint32(e))))
r=int32(*(*uint16)(unsafe.Add(p,uint32(f))))
o=q-r
e=e+n
f=f+2
g=g-n
i=i+base.I64_extend_i32_u(o*o)
continue
}
break
break
}
b=b+l1
c=c+l3<<1
d=d+1
h=i
continue
}
break
break
}
return h
}
func Fn28315(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{k:=m.M
var h,a,c,d,e,f,g,b,l,n,i,j int32
h=0
a=1
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(l5==f)==0{g=e
b=0
for{if base.B2i32(b==l4<<(uint(a)%32))==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)
d=d+l3<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e
}
func Fn28475(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{j:=m.M
var k,b,c,d,e,f,g,a,h,i,o,p,q,l,n int32
k=0
b=l4<<2
c=l0
d=l2
e=l3
f=k
g=k
for{if base.B2i32(l5==g)==0{a=0
h=f
i=c
for{if base.B2i32(a==b)==0{o= *(*int32)(unsafe.Add(j,uint32(d+a)))
p= *(*int32)(unsafe.Add(j,uint32(e+a)))
q=int32(*(*uint8)(unsafe.Add(j,uint32(i))))
l=o-p*q
n=l>>31
a=a+4
h=h+int32(uint32(l^n-n+2048)>>12)
i=i+1
continue
}
break
break
}
c=c+l1
d=d+b
e=e+b
f=h
g=g+1
continue
}
break
break
}
return f
}
func Fn29092(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,h,i,j,b,c,d,k,l,n,o,p,q int32
e= *_i32(a,uint32(l0)+uint32(_consts[157]))
f= *_i32(a,uint32(l0)+uint32(_consts[158]))
Fn29490(m,l0,1,e,f)
a=m.M
g= *_i32(a,uint32(l0)+uint32(_consts[159]))
h= *_i32(a,uint32(l0)+uint32(_consts[157]))
i= *_i32(a,uint32(l0)+uint32(_consts[158]))
j=Fn29492(m,l0,g,l3,l2,h,i)
a=m.M
b=0
c=j
for{if c<=l1{break
}
if 9<uint32(b){break
}
d=1
k= *_i32(a,uint32(l0)+uint32(_consts[157]))
l= *_i32(a,uint32(l0)+uint32(_consts[158]))
Fn29490(m,l0,d,k,l)
a=m.M
n= *_i32(a,uint32(l0)+uint32(_consts[159]))
o= *_i32(a,uint32(l0)+uint32(_consts[157]))
p= *_i32(a,uint32(l0)+uint32(_consts[158]))
q=Fn29492(m,l0,n,l3,l2,o,p)
a=m.M
b=b+d
c=q
continue
break
}
return c
}
func Fn29201(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{q:=m.M
var a,k,l,n,b,c,d,e,f,g,h,i,r,s,o,p int32
var j int32
a=0
if a<l5{k=l5
}else{k=a
}
l=0
if l<l4{n=l4
}else{n=l
}
b=l0
c=l2
d=a
e=a
for{if e!=k{f=b
g=n
h=d
i=c
for{if g!=0{r=int32(*(*uint8)(unsafe.Add(q,uint32(i))))
s=int32(*(*uint8)(unsafe.Add(q,uint32(f))))
o=r-s
p=o>>31
j=1
f=f+j
g=g-j
h=h+(o^p-p)
i=i+j
continue
}
break
break
}
b=b+l1
c=c+l3
d=h
e=e+1
continue
}
break
break
}
return d
}
func Fn29284(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,b,w,x,y,h,i,j,z,k,A,B,l,C,D,E int32
var n,e,F,c,o,G,H,p,I,f,q,r,s,J,K,g int32
var t,u,L,d int32
var N int64
v=m.G0
b=v-16
m.G0=b
w= *_i32(a,uint32(l0)+36)
x= *_i32(a,uint32(l0)+32)
y= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0)+8)
i=int32(*_i16(a,uint32(l1)))
j=3
z=i<<(uint(j)%32)
*_u16(a,uint32(b)+12)=uint16(z)
k=int32(*_i16(a,uint32(l1)+2))
A=k<<(uint(j)%32)
*_u16(a,uint32(b)+14)=uint16(A)
B= *_i32(a,uint32(h))
l= *_i32(a,uint32(h)+16)
C= *_i32(a,uint32(y)+48)
D=m.T0[C].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,k+(B+i*l),l,x,w,b+8)
a=m.M
E=m.ExcPending
if E!=0{return 0
}
n=b+12
e=l0+100
F=m.G0
c=F-16
m.G0=c
o=int32(*_u8(a,uint32(e)+8))
if o==4{d=0
}else{N=int64(*_i32(a,uint32(e)+24))
G= *_i32(a,uint32(e)+12)
H=int32(*_u16(a,uint32(n)+2))
p= *_i32(a,uint32(e))
I=int32(*_u16(a,uint32(p)+2))
f=H-I
*_u16(a,uint32(c)+14)=uint16(f)
q=15
r=base.I32_extend16_s(f)>>(uint(q)%32)
s=f^r-r
J=int32(*_u16(a,uint32(n)))
K=int32(*_u16(a,uint32(p)))
g=J-K
*_u16(a,uint32(c)+12)=uint16(g)
t=base.I32_extend16_s(g)>>(uint(q)%32)
u=g^t-t
switch o{case 0:L=Fn29264(m,c+12,G,l0+116)
a=m.M
d=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(L)*N- -8192)>>14))
case 1:d=(base.I32_extend16_s(s)+base.I32_extend16_s(u))>>2
default:d=0
case 3:d=(base.I32_extend16_s(s)+base.I32_extend16_s(u))>>3
}
}
m.G0=c+16
m.G0=b+16
return d+D
}
func Fn29300(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var g,w,b,x,k,l,y,z,n,A,B,e,o,C,D,c int32
var p,E,F,q,G,h,r,s,t,H,I,i,u,v,J,d int32
var f,K,L,N,O,j int32
var P int64
g=0
w=m.G0
b=w-16
m.G0=b
x= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+8)=x
k=b+8
l=int32(*_i16(a,uint32(k)+2))
y= *_i32(a,uint32(l4))
if l<y{e=g
goto b
}
z= *_i32(a,uint32(l4)+4)
if z<l{e=g
goto b
}
n=int32(*_i16(a,uint32(k)))
A= *_i32(a,uint32(l4)+8)
if n<A{e=g
goto b
}
B= *_i32(a,uint32(l4)+12)
e=base.B2i32(n<=B)
b:if e==0{goto d
}
o=Fn29299(m,l0,l1,l2,l5,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto e
}
D=m.G0
c=D-16
m.G0=c
p=int32(*_u8(a,uint32(l6)+8))
if p==4{d=0
goto a
}
P=int64(*_i32(a,uint32(l6)+24))
E= *_i32(a,uint32(l6)+12)
F=int32(*_u16(a,uint32(l2)+2))
q= *_i32(a,uint32(l6))
G=int32(*_u16(a,uint32(q)+2))
h=F-G
*_u16(a,uint32(c)+14)=uint16(h)
r=15
s=base.I32_extend16_s(h)>>(uint(r)%32)
t=h^s-s
H=int32(*_u16(a,uint32(l2)))
I=int32(*_u16(a,uint32(q)))
i=H-I
*_u16(a,uint32(c)+12)=uint16(i)
u=base.I32_extend16_s(i)>>(uint(r)%32)
v=i^u-u
switch p{case 0:goto f
case 1:goto g
default:d=0
case 3:goto h
}
a:m.G0=c+16
f=o+d
K= *_i32(a,uint32(l7))
if uint32(K)<=uint32(f){j=f
goto c
}
*_i32(a,uint32(l7))=f
L= *_i32(a,uint32(l2))
*_i32(a,uint32(l3))=L
*_i32(a,uint32(l9))=o
N= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l8))=N
O= *_i32(a,uint32(l10))
*_i32(a,uint32(l10))=O|1
j=f
c:m.G0=b+16
return j
d:j=2147483647
goto c
e:return 0
h:d=(base.I32_extend16_s(t)+base.I32_extend16_s(v))>>3
goto a
g:d=(base.I32_extend16_s(t)+base.I32_extend16_s(v))>>2
goto a
f:J=Fn29264(m,c+12,E,l6+16)
a=m.M
d=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(J)*P- -8192)>>14))
goto a
}
func Fn29339(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,b,c,d,h,i,j,k,e int32
f=int32(*_u8(a,uint32(l2)+uint32(_consts[160])))
g=int32(*_u8(a,uint32(l2)+uint32(_consts[161])))
if uint32(f)<uint32(g){goto d
}
b=g
e:c=int32(*_u8(a,uint32(l1)))
d= *_i32(a,uint32(l1)+4)
if uint32(d-1)<=2{goto f
}
if d!=4{goto a
}
if uint32(b)<16{goto a
}
i= *_i32(a,uint32(l0)+uint32(_consts[164]))
if 3<uint32(i){goto a
}
j= *_i32(a,uint32(l0)+uint32(_consts[165]))
if 191<j{goto a
}
b:if 8<uint32(c){e=0
goto c
}
k=int32(*_u8(a,uint32(c)+uint32(_consts[163])))
e=k
c:return e&255
d:b=f
goto e
a:e=c
goto c
f:h= *_i32(a,uint32(d<<2)+uint32(_consts[162]))
if b<h{goto a
}
goto b
goto b
}
func Fn29362(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f int32
var c,g,e,d int64
b= *_i32(a,uint32(l1))
if b==2147483647{goto a
}
c= *_i64(a,uint32(l1)+8)
if c==9223372036854775807{goto a
}
g= *_i64(a,uint32(l1)+16)
if g==9223372036854775807{goto a
}
if 0<=b{goto b
}
e=c<<7-(base.I64_extend_i32_s(l0)*base.I64_extend_i32_u(0-b)+256)>>9
c: *_i64(a,uint32(l1)+16)=e
return
a:f=0
*_u8(a,uint32(l1)+32)=uint8(f)
d=9223372036854775807
*_i64(a,uint32(l1)+24)=d
*_i64(a,uint32(l1)+16)=d
*_i64(a,uint32(l1)+8)=d
*_i64(a,uint32(l1))=2147483647
return
b:e=c<<7+(base.I64_extend_i32_s(l0)*base.I64_extend_i32_u(b)+256)>>9
goto c
}
func Fn29415(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,l,n,d,e int32
f=int32(*_u8(a,uint32(l1)+44))
b=int32(*_u8(a,uint32(f)+uint32(_consts[166])))
g=int32(*_u8(a,uint32(l0)+1))
h=int32(*_u8(a,uint32(g)+uint32(_consts[166])))
if uint32(h)<uint32(b){goto b
}
i=int32(*_u8(a,uint32(l0)))
j=int32(*_u8(a,uint32(i)+uint32(_consts[166])))
if uint32(j)<uint32(b){goto c
}
*_i64(a,uint32(l1)+280)=0
c=0
*_i32(a,uint32(l1)+288)=c
k= *_i32(a,uint32(l1)+36)
if k==c{goto a
}
l= *_i32(a,uint32(l1)+40)
if l==0{goto a
}
*_i32(a,uint32(l1)+292)=0
a:n= *_i32(a,uint32(l1)+292)
d=276
e=base.B2i32(n==0)
d: *_i32(a,uint32(l1+d))=e
c:return
b: *_i64(a,uint32(l1)+276)=0
*_i64(a,uint32(l1)+288)=4294967296
d=284
e=0
goto d
}
func Fn29603(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,i,j,k,l,o,n,c,d,e,p,q,r,b int32
f=0
g=int32(*_u8(a,uint32(l1)+2))
if base.B2i32(g!=23)&base.B2i32(g!=15)!=0{b=f
goto a
}
h=int32(*_u8(a,uint32(l1)))
i=int32(*_u8(a,uint32(h)+uint32(_consts[167])))
j=int32(*_u8(a,uint32(h)+uint32(_consts[168])))
if uint32(i)<uint32(j){goto b
}
k=j
c:if uint32(k)<2{b=f
goto a
}
l=1
o=int32(*_i8(a,uint32(l1)+17))
if 0<o{goto d
}
n=l
e:c=l1+16
d=n
f:if d==0{b=l
goto a
}
e=1
p=int32(*_i8(a,uint32(c)))
q= *_i32(a,uint32(l0)+uint32(_consts[169]))
r=int32(*_u8(a,uint32(q+p*36)+32))
if r!=e{c=c+e
d=d-e
goto f
}
b=0
a:return b
b:k=i
goto c
d:n=2
goto e
}
func Fn29624(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,b,c,d,h,i,j,k,e int32
f=int32(*_u8(a,uint32(l2)+uint32(_consts[170])))
g=int32(*_u8(a,uint32(l2)+uint32(_consts[171])))
if uint32(f)<uint32(g){goto d
}
b=g
e:c=int32(*_u8(a,uint32(l1)))
d= *_i32(a,uint32(l1)+4)
if uint32(d-1)<=2{goto f
}
if d!=4{goto a
}
if uint32(b)<16{goto a
}
i= *_i32(a,uint32(l0)+uint32(_consts[164]))
if 3<uint32(i){goto a
}
j= *_i32(a,uint32(l0)+uint32(_consts[165]))
if 191<j{goto a
}
b:if 8<uint32(c){e=0
goto c
}
k=int32(*_u8(a,uint32(c)+uint32(_consts[173])))
e=k
c:return e&255
d:b=f
goto e
a:e=c
goto c
f:h= *_i32(a,uint32(d<<2)+uint32(_consts[172]))
if b<h{goto a
}
goto b
goto b
}
func Fn29877(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
b=m.G0
c=m.G4
if b-c<65536{goto c
}
d=m.G0
m.G0=d-32
e=int32(*_u16(a,uint32(l0)))
if e!=0{goto d
}
e:h=int32(*_u16(a,uint32(l0)+32))
if h!=0{goto f
}
g:k=int32(*_u16(a,uint32(l0)+64))
if k!=0{goto h
}
i:o=int32(*_u16(a,uint32(l0)+96))
if o!=0{goto j
}
b:r=m.G0
m.G0=r+32
return
c:base.Wasm_trap_unreachable()
for{}
d:f= *(*int32)(unsafe.Add(a,_consts[174]))
m.T0[f].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
g=m.ExcPending
if g==0{goto e
}
a:return
f:i= *(*int32)(unsafe.Add(a,_consts[174]))
m.T0[i].(func(*base.Module,int32,int32))(m,l0+32,l1+4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto g
h:l= *(*int32)(unsafe.Add(a,_consts[174]))
m.T0[l].(func(*base.Module,int32,int32))(m,l0- -64,l1+128)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto i
j:p= *(*int32)(unsafe.Add(a,_consts[174]))
m.T0[p].(func(*base.Module,int32,int32))(m,l0+96,l1+132)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn29938(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,n,o,c,g,d,b,e,h,f,i,j,k int32
if 0<l2{l=int32(*_i8(a,uint32(l0)+2))
n=int32(*_i8(a,uint32(l0)+1))
o=int32(*_i8(a,uint32(l0)))
c=l1
g=l2
d=l3
for{b= *_i32(a,uint32(c))
e=16
h=b<<(uint(e)%32)>>24
f=5
i=h*o>>(uint(f)%32)+int32(uint32(b)>>(uint(e)%32))
*_i32(a,uint32(d))=i<<(uint(e)%32)&16711680|b&-16711936|(int32(uint32(n*h)>>(uint(f)%32))+b+int32(uint32(base.I32_extend8_s(i)*l)>>(uint(f)%32)))&255
j=4
k=g-1
if k!=0{c=c+j
g=k
d=d+j
continue
}
break
break
}
}else{}
return
}
func Fn29958(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,r,b,c,j,d,e,k,l,n,f,o,g,p,h,q int32
if 0<l2{i=4
r= *_i32(a,uint32(l3-i))
b=l0
c=l1-i
j=l2
d=l3
e=r
for{k= *_i32(a,uint32(c))
l=1
n=int32(uint32(k^e)>>(uint(l)%32))&2139062143+e&k
f= -16711936
o= *_i32(a,uint32(b))
g=16711935
p=(n&f+o&f)&f|(n&g+o&g)&g
*_i32(a,uint32(d))=p
h=4
q=j-l
if q!=0{b=b+h
c=c+h
j=q
d=d+h
e=p
continue
}
break
break
}
}else{}
return
}
func Fn30159(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,e,p,q,r,J,c,K,L,s,t,u,v,w,x,d int32
var y,N,b,z,f,A,g,h,i,j,O,P,B,Q,C,D int32
var R,S,T,E,k,U,F,l,G,n,V,W,H int32
var I int64
o=1
e=o<<(uint(l2-o)%32)
d:p= *_i32(a,uint32(l0))
q=p>>1
if l1&e!=0{goto e
}
c=q
f: *_i32(a,uint32(l0))=c
if 126<c{goto a
}
K=int32(*_u8(a,uint32(c)+uint32(_consts[175])))
*_i32(a,uint32(l0))=K
L= *_i32(a,uint32(l0)+4)
s=1
*_i32(a,uint32(l0)+4)=L<<(uint(s)%32)
t= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=t+s
if t<0{goto a
}
u= *_i32(a,uint32(l0)+12)
v=8
*_i32(a,uint32(l0)+12)=u-v
w= *_i32(a,uint32(l0)+4)
x=u+v
d=w>>(uint(x)%32)
*_i32(a,uint32(l0)+4)=w-d<<(uint(x)%32)
y=255
if d&y!=y{goto g
}
W= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=W+1
a:H=int32(uint32(e)>>1)
if H!=0{e=H
goto d
}
return
e:r=q+1
J= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=r+J
c=p-r
goto f
g:N= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(l0)+20)
I=base.I64_extend_i32_u(N+1)+base.I64_extend_i32_u(b)
if 4294967296<=uint64(I){goto h
}
z= *_i32(a,uint32(l0)+24)
f=base.I32_wrap_i64(I)
if uint32(z)<uint32(f){goto i
}
j:B=d&256
if B==0{goto b
}
if b==0{goto b
}
Q= *_i32(a,uint32(l0)+16)
C=1
D=Q+b-C
R=int32(*_u8(a,uint32(D)))
S=R+C
*_u8(a,uint32(D))=uint8(S)
b:T= *_i32(a,uint32(l0)+8)
if 0<T{goto k
}
n=b
l:V= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(V+n))=uint8(d)
*_i32(a,uint32(l0)+20)=n+1
goto a
h: *_i32(a,uint32(l0)+28)=1
goto a
i:A=z<<1
if uint32(f)<uint32(A){goto m
}
g=f
n:if uint32(g)<=1024{goto o
}
h=g
p:i=Fn30193(m,1,h)
a=m.M
if i==0{goto q
}
j= *_i32(a,uint32(l0)+20)
if j==0{goto c
}
if j==0{goto c
}
O= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,i,O,j)
c:P= *_i32(a,uint32(l0)+16)
Fn38023(m,P)
a=m.M
*_i32(a,uint32(l0)+24)=h
*_i32(a,uint32(l0)+16)=i
goto j
m:g=A
goto n
o:h=1024
goto p
q: *_i32(a,uint32(l0)+28)=1
goto a
k:if B!=0{goto r
}
E= -1
s:k=b
t:U= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(U+k))=uint8(E)
F= *_i32(a,uint32(l0)+8)
l=1
*_i32(a,uint32(l0)+8)=F-l
G=k+l
if l<F{k=G
goto t
}
n=G
goto l
r:E=0
goto s
}
func Fn30817(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,e,d,f,l,n,g,b,o,c,p,h,q int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
e= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+8)
if uint32(d)<uint32(e){goto c
}
h=0
d:q=m.G0
m.G0=q+32
return h
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(l0)+20)
if f!=0{goto e
}
g=e-d
if uint32(g)<uint32(l2){goto f
}
b=l2
g:if l2==0{c=b
goto a
}
if b==0{c=b
goto a
}
o= *_i32(a,uint32(l0))
base.MemoryCopy(m,l1,o+d,b)
c=b
a:p= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=p+c
h=c
goto d
e:l=m.T0[f].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,d,l1,l2)
a=m.M
n=m.ExcPending
if n==0{c=l
goto a
}
return 0
f:b=g
goto g
}
func Fn31105(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aR,aS,aT,c,N,b,aU,O,P,aV,aW,aX,aY,aZ,a0,a1 int32
var n,o,a2,a3,Q,p,q,R,S,T,d,h,r,U,a4,f int32
var s,V,a5,e,W,i,a6,X,Y,t,a7,Z,D,aa,ab,ac int32
var j,g,E,ad,ae,a8,af,u,v,ag,w,x,k,ah,ai,aj int32
var ak,al,am,y,an,ao,ap,F,z,aq,ar,a9,G,as,at,H int32
var au,ba,bb,bc,av,l,aw,ax,bd,be,bf,bg,bh,ay,bi,bj int32
var bk int32
var az,I,J,aA,bl,aB,aC,aD,bm,bn,aE,aF,aG,bo,K,aH int64
var aI,aJ,aK,aL,aM,L,bp,aN,A,B,C,bq,aO,br,aP,bs int64
var aQ int64
_,_=a6,a7
aR=m.G0
aS=m.G4
if aR-aS<65536{goto l
}
aT=m.G0
m.G0=aT-32
c= *_i32(a,uint32(l0))
N=0
b= *_i32(a,uint32(c)+88)
aU=int32(*_u8(a,uint32(c)+8))
if aU&1!=0{goto m
}
v=b+12
*_i32(a,uint32(v)+24)=0
K=0
*_i64(a,uint32(v)+16)=K
*_i64(a,uint32(v)+8)=K
*_i64(a,uint32(v))=K
ag=65536
*_i32(a,uint32(b)+16)=ag
ao=20
ap=ag
n: *_i32(a,uint32(ao+b))=ap
F=0
e:z=F
f:if z!=0{goto a
}
aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(aq)+320)
a9= *_i32(a,uint32(aq)+96)
G= *_i32(a,uint32(a9)+4)
if G==0{goto o
}
as= *_i32(a,uint32(G)+16)
if as==0{goto p
}
at=G+20
H=at
q:au= *_i32(a,uint32(H))
ba= *_i32(a,uint32(au))
bb= *_i32(a,uint32(ba)+8)
bc=Fn37990(m,bb,8657792)
a=m.M
if bc==0{goto r
}
av=H+4
if uint32(av)<uint32(at+as<<2){H=av
goto q
}
l=0
c:if l==0{goto a
}
if ar==0{goto a
}
aw= *_i32(a,uint32(ar))
if aw==0{goto a
}
ax=m.T0[aw].(func(*base.Module,int32)int32)(m,l)
a=m.M
bd=m.ExcPending
if bd!=0{goto g
}
if ax==0{goto a
}
be= *_i32(a,uint32(l0)+40)
bf= *_i32(a,uint32(be))
bg= *_i32(a,uint32(l0)+16)
bh= *_i32(a,uint32(l0)+20)
ay=0
bi= *_i32(a,uint32(ax)+4)
m.T0[bi].(func(*base.Module,int32,int32,int32,int32,int32))(m,bf,bg,bh,ay,ay)
a=m.M
bj=m.ExcPending
if bj!=0{goto g
}
a:bk=m.G0
m.G0=bk+32
return z
l:base.Wasm_trap_unreachable()
for{}
h:ak=23
al=(ah+32)>>6
if 65535<al{F=ak
goto e
}
am=(aj+32)>>6
if 65535<am{F=ak
goto e
}
*_u16(a,uint32(b)+14)=uint16(am)
*_u16(a,uint32(b)+12)=uint16(al)
L=int64(*_i32(a,uint32(b)+20))
bp=int64(*_i16(a,uint32(c)+72))
aN=L*bp
A=63
B=32768
C=16
y= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(aN+aN>>(uint(A)%64)+B)>>(uint(C)%64)))&y
bq=int64(*_i16(a,uint32(c)+70))
aO=L*bq
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(aO+aO>>(uint(A)%64)+B)>>(uint(C)%64)))+63)&y
br=int64(*_i16(a,uint32(c)+74))
aP=L*br
an=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(aP+aP>>(uint(A)%64)+B)>>(uint(C)%64)))+an)&y
bs=int64(*_i16(a,uint32(c)+76))
aQ=bs*base.I64_extend_i32_s(ai)
ao=36
ap=(base.I32_wrap_i64(int64(uint64(aQ+aQ>>(uint(A)%64)+B)>>(uint(C)%64)))+an)&y
goto n
b:aH=int64(*_u16(a,uint32(c)+68))
aI=aH*base.I64_extend_i32_s(x)
aJ=63
aK=32768
aL=16
aM=base.I64_extend_i32_s(k)*aH
ah=base.I32_wrap_i64(int64(uint64(aM+aM>>(uint(aJ)%64)+aK)>>(uint(aL)%64)))
ai=k
aj=base.I32_wrap_i64(int64(uint64(aI+aI>>(uint(aJ)%64)+aK)>>(uint(aL)%64)))
goto h
i: *_i32(a,uint32(b)+20)=w
x=w
k=w
goto b
m:O= *_i32(a,uint32(l1))
switch O{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
default:d=N
h=N
}
j:r= *_i32(a,uint32(l1)+4)
U= *_i32(a,uint32(l1)+12)
if U!=0{goto x
}
f=r
y:s= *_i32(a,uint32(l1)+8)
V= *_i32(a,uint32(l1)+16)
if V!=0{goto z
}
e=s
A:if r!=0{goto B
}
W=1
C:if W!=0{goto D
}
E:if d==0{goto F
}
t=0
aB=base.I64_extend_i32_s(f)
a7=base.B2i32(f<t)
if f<t{goto G
}
aC=aB
H:aD=base.I64_extend_i32_u(d)
bm=base.I64_div_u_s(aC<<16+int64(uint64(aD)>>1),aD)
Z=base.I32_wrap_i64(bm)
if f<t{goto I
}
D=Z
J: *_i32(a,uint32(b)+16)=D
j=f
g=D
K:if s==0{goto L
}
ae=e
M:switch O{case 0:ah=j
ai=g
aj=ae
goto h
default:case 3:goto N
}
a8= *_i32(a,uint32(b)+20)
x=a8
k=g
goto b
k: *_i32(a,uint32(b)+16)=u
x=u
k=u
goto b
d:R=31
S=q>>(uint(R)%32)
T=p>>(uint(R)%32)
d=p^T-T
h=S^q-S
goto j
t:a2=int32(*_i16(a,uint32(c)+70))
a3=int32(*_i16(a,uint32(c)+72))
Q=a2-a3
p=Q
q=Q
goto d
w:n= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+16)=n
o= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+20)=o
if n==0{u=o
goto k
}
if o!=0{x=o
k=n
goto b
}
w=n
goto i
v:aZ=int32(*_i16(a,uint32(c)+76))
a0=int32(*_i16(a,uint32(c)+70))
a1=int32(*_i16(a,uint32(c)+72))
p=aZ
q=a0-a1
goto d
u:aV= *_i32(a,uint32(c)+60)
aW= *_i32(a,uint32(c)+52)
aX= *_i32(a,uint32(c)+64)
aY= *_i32(a,uint32(c)+56)
p=aV-aW
q=aX-aY
goto d
s:P=int32(*_u16(a,uint32(c)+68))
d=P
h=P
goto j
x:a4=base.I32_div_s(r*U+36,int32(72))
f=a4
goto y
z:a5=base.I32_div_s(V*s+36,int32(72))
e=a5
goto A
O:aa= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=aa
bn=base.I64_div_u_s(I*base.I64_extend_i32_u(d)+aA,J)
ab=base.I32_wrap_i64(bn)
if e<i{goto P
}
ac=ab
Q:j=ac
g=aa
goto K
B:W=s
goto C
D:if h==0{goto R
}
i=0
az=base.I64_extend_i32_s(e)
a6=base.B2i32(e<i)
if e<i{goto S
}
I=az
T:J=base.I64_extend_i32_u(h)
aA=int64(uint64(J)>>1)
bl=base.I64_div_u_s(I<<16+aA,J)
X=base.I32_wrap_i64(bl)
if e<i{goto U
}
Y=X
V: *_i32(a,uint32(b)+20)=Y
if r==0{goto O
}
goto E
R:z=133
goto f
S:I=0-az
goto T
U:Y=i-X
goto V
F:z=133
goto f
G:aC=0-aB
goto H
I:D=t-Z
goto J
P:ac=0-ab
goto Q
L: *_i32(a,uint32(b)+20)=g
if d!=0{goto W
}
E=2147483647
X:if j<0{goto Y
}
ad=E
Z:ae=ad
goto M
W:aE=base.I64_extend_i32_s(j)
if j<0{goto aa
}
aF=aE
ab:aG=base.I64_extend_i32_u(d)
bo=base.I64_div_u_s(base.I64_extend_i32_u(h)*aF+int64(uint64(aG)>>1),aG)
E=base.I32_wrap_i64(bo)
goto X
aa:aF=0-aE
goto ab
Y:ad=0-E
goto Z
N:af= *_i32(a,uint32(b)+20)
if g<af{w=g
goto i
}
u=af
goto k
o:l=0
goto c
p:l=0
goto c
r:l=au
goto c
g:return 0
}
func Fn31322(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,o,c,p,j,d,f,q,r,g,b,h,k,l,i,s int32
var n int32
e=0
o=m.G0
c=o-16
m.G0=c
p= *_i32(a,uint32(l0)+16)
j=1
d=int32(*_u16(a,uint32(l0)+8))
f=Fn30786(m,l1,j,e,d+j,e,c+12)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *_i32(a,uint32(c)+12)
if r==0{goto c
}
n=e
d:m.G0=c+16
return n
b:return 0
c:g=0
if d==g{i=g
goto a
}
b=g
e:h=int32(*_i8(a,uint32(b+p)))
if h==0{i=b
goto a
}
if h<32{goto f
}
k=h
g: *_u8(a,uint32(b+f))=uint8(k)
l=b+1
if d!=l{b=l
goto e
}
i=d
a:s=0
*_u8(a,uint32(i+f))=uint8(s)
n=f
goto d
f:k=63
goto g
}
func Fn31445(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,d,e,i,j,k,f,c,l,h,n,o int32
g= *_i32(a,uint32(l0))
b=l3>>(uint(g)%32)
d=l2>>(uint(g)%32)
if d<0{goto c
}
e= *_i32(a,uint32(l0)+108)
if e<d{goto c
}
if b<0{f=e
c=d
goto a
}
if e<b{f=e
c=d
goto a
}
i= *_i32(a,uint32(l0)+120)
j=int32(*_u8(a,uint32(i+int32(uint32(b)>>3))))
if j<<(uint(b&7)%32)&128==0{f=e
c=d
goto a
}
b:return
a:if f<c{goto b
}
l= *_i32(a,uint32(l0)+120)
h=l+int32(uint32(c)>>3)
n=int32(*_u8(a,uint32(h)))
o=n|int32(base.Ui32(int32(128))>>(uint(c&7)%32))
*_u8(a,uint32(h))=uint8(o)
goto b
c:if b<0{goto b
}
k= *_i32(a,uint32(l0)+108)
f=k
c=b
goto a
}
func Fn31490(m*base.Module,l0 int32){a:=m.M
var b,c,g,d,e,h,i,j,k int32
var f int64
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c:return
b:c=0
*_i32(a,uint32(b)+104)=c
*_i32(a,uint32(b)+48)=c
*_i32(a,uint32(b)+64)=9
f=0
*_i64(a,uint32(b)+12)=f
g= *_i32(a,uint32(l0)+28)
*_i64(a,uint32(b)+36)=f
*_u8(a,uint32(b)+44)=uint8(c)
d= *_i32(a,uint32(b)+180)
e= *_i32(a,uint32(b)+100)
if e!=b+112{goto d
}
e:i= *_i32(a,uint32(b)+88)
Fn30730(m,d,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.MemoryFill(m,b,int32(0),int32(184))
Fn30730(m,g,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
goto c
d:Fn30730(m,d,e)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(b)+100)=0
goto e
}
a:return
}
func Fn31522(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,i,j,d,k,b,l,n,o,e,f,p,q,r,g int32
c= *_i32(a,uint32(l0)+12)
h=int32(*_u16(a,uint32(c)+22))
i=int32(*_u16(a,uint32(c)+58))
j= *_i32(a,uint32(c)+4)
if uint32(j)<uint32(h+i+1){goto a
}
b:b= *_i32(a,uint32(l0)+20)
l=int32(*_u8(a,uint32(l0)+68))
if l!=0{goto c
}
d:q=int32(*_u16(a,uint32(b)+2))
r=q+1
*_u16(a,uint32(b)+2)=uint16(r)
g=0
e:return g
a:d=Fn30733(m,c,1,0)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
if d!=0{g=d
goto e
}
goto b
f:return 0
c:n= *_i32(a,uint32(b)+8)
o= *_i32(a,uint32(b)+4)
e=int32(*_u16(a,uint32(b)+2))
f=o+e<<3
*_i32(a,uint32(f))=(l1+l1>>31+32768)& -65536>>16
*_i32(a,uint32(f)+4)=(l2+l2>>31+32768)& -65536>>16
p=1
*_u8(a,uint32(n+e))=uint8(p)
goto d
}
func Fn31609(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,c,d,n,o,e,f,p,g,q,h,i,j,k int32
l=m.G0
b=l-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
if l0!=0{goto c
}
d:k=0
e:m.G0=b+16
return k
c:c=0
d=l0
f:n=Fn31608(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto g
}
i= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=i+4
j= *_i32(a,uint32(i))
if j!=0{c=c-1
d=j
goto f
}
goto d
a:return 0
g: *_i32(a,uint32(b)+8)=l1
if c!=0{goto h
}
b:k= -2
goto e
h:e=l0
f=c
i:Fn31597(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=g+4
q= *_i32(a,uint32(g))
h=f+1
if h!=0{e=q
f=h
goto i
}
goto b
goto b
}
func Fn31909(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var c,t,u,v,w int32
_,_,_,_,_=h,j,l,o,q
Fn31911(m,l0+3392)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+3388)
if b!=0{goto c
}
d:h=Fn31912(m,l0+1268)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+1004)=25857024
j=Fn35521(m,l0+1200)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn35521(m,l0+1136)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn35521(m,l0+1072)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn35521(m,l0+1008)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn32448(m,l0+752)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c= *_i32(a,uint32(l0)+744)
if c!=0{goto e
}
b:Fn31911(m,l0+8)
a=m.M
w=m.ExcPending
if w==0{return l0
}
a:return 0
c:e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e)+4)
m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto d
e:t= *_i32(a,uint32(c))
u= *_i32(a,uint32(t)+4)
m.T0[u].(func(*base.Module,int32))(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
goto b
}
func Fn32008(m*base.Module,l0 int32){a:=m.M
var i,j,k,b,e,f,c,l,n,o,g,d,p,q,r,h int32
var s,t int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
*_i32(a,uint32(l0))=25840664
b=0
c:e=l0+b
f=e+4
c= *_i32(a,uint32(f))
if c!=0{goto d
}
e:g=e+8
d= *_i32(a,uint32(g))
if d!=0{goto f
}
g:h=b+8
if h!=208{b=h
goto c
}
Fn33742(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=m.G0
m.G0=t+32
return
b:base.Wasm_trap_unreachable()
for{}
d:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o==0{*_i32(a,uint32(f))=0
goto e
}
a:return
f:p= *_i32(a,uint32(d))
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32))(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(g))=0
goto g
}
func Fn32159(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var b,c,d int64
e=m.G0
f=m.G4
if e-f<65536{goto d
}
g=m.G0
m.G0=g-32
if base.B2i32(l1!=23)&base.B2i32(l1!=2)!=0{goto a
}
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+172)
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
b=12
c=base.I64_rem_s(base.I64_extend_i32_s(j)*b+17,int64(19))
if c<0{goto e
}
d=b
f:if d<=c{goto a
}
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l)+140)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o!=5{goto a
}
q= *_i32(a,uint32(l2))
if 0<q{goto c
}
*_i32(a,uint32(l2))=1
g:s=m.G0
m.G0=s+32
return
d:base.Wasm_trap_unreachable()
for{}
c:goto g
a:Fn31722(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r==0{goto c
}
b:return
e:d= -7
goto f
}
func Fn32249(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,c,f,q,r,g,h,d,i,j,s,k,l,t,u,e int32
var n,o,v,w,b int32
p=m.G0
c=p-16
m.G0=c
switch l1{case 0:goto c
case 1:goto d
default:}
w= *_i32(a,uint32(l1<<4+l2<<2)+uint32(_consts[178]))
b=w
a:m.G0=c+16
return b
d:g=1
if uint32(g)<uint32(l2-3){b=g
goto a
}
h=0
*_i32(a,uint32(c)+12)=h
d= *(*int32)(unsafe.Add(a,_consts[176]))
i= *(*int32)(unsafe.Add(a,_consts[177]))
j=c+12
s= *_i32(a,uint32(j))
if s<=h{goto e
}
f:o=2147483647
g:v= *(*int32)(unsafe.Add(a,_consts[179]))
b=v-o
goto a
c:if uint32(l2)<2{b=0
goto a
}
f= *(*int32)(unsafe.Add(a,_consts[176]))
q= *_i32(a,uint32(f)+8)
r= *_i32(a,uint32(f)+4)
b=q+r-1
goto a
e:k= *_i32(a,uint32(d)+8)
if i<k{goto b
}
l=i-k
t= *_i32(a,uint32(d)+4)
if t<=l{goto b
}
u= *_i32(a,uint32(d))
e= *_i32(a,uint32(u+l<<2))
if e==0{goto b
}
if e== -2147483391{goto h
}
n=e>>16
i:o=n
goto g
b: *_i32(a,uint32(j))=1
goto f
h:n= -1
goto i
}
func Fn32610(m*base.Module,l0 int32,l1 float64){a:=m.M
var g,c,b,h,e,d,i,f,j,k,l,n,o,p int32
_=j
g=m.G0
c=g-16
m.G0=c
*_i32(a,uint32(c)+12)=0
b=Fn34278(m,88)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto d
}
*_i32(a,uint32(l0)+8)=7
*_i64(a,uint32(l0))=0
b:m.G0=c+16
return
e: *_i32(a,uint32(l0)+8)=f
*_i64(a,uint32(l0))=0
l=int32(*_u8(a,uint32(b)+8))
if l!=0{goto f
}
c:Fn33742(m,b)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return
d:e=0
*_u8(a,uint32(b)+8)=uint8(e)
*_i32(a,uint32(b)+4)=34
*_i32(a,uint32(b))=b+12
d=b+60
*_u8(a,uint32(d)+24)=uint8(e)
*_i64(a,uint32(d)+16)=8927
*_i64(a,uint32(d)+8)=11884901889
*_i64(a,uint32(d))=4294967291705032713
*_i32(a,uint32(d)+12)=3
*_i32(a,uint32(b)+76)=e
Fn32753(m,b,l1,c+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
f= *_i32(a,uint32(c)+12)
if 0<f{goto e
}
j=Fn32602(m,l0,0,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
f:n= *_i32(a,uint32(b))
Fn34280(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
goto c
}
func Fn32611(m*base.Module,l0 int32,l1 float64,l2 int32){a:=m.M
var g,c,b,h,e,d,i,f,j,k,l,n,o,p int32
_=j
g=m.G0
c=g-16
m.G0=c
*_i32(a,uint32(c)+12)=0
b=Fn34278(m,88)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto d
}
*_i32(a,uint32(l0)+8)=7
*_i64(a,uint32(l0))=0
b:m.G0=c+16
return
e: *_i32(a,uint32(l0)+8)=f
*_i64(a,uint32(l0))=0
l=int32(*_u8(a,uint32(b)+8))
if l!=0{goto f
}
c:Fn33742(m,b)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return
d:e=0
*_u8(a,uint32(b)+8)=uint8(e)
*_i32(a,uint32(b)+4)=34
*_i32(a,uint32(b))=b+12
d=b+60
*_u8(a,uint32(d)+24)=uint8(e)
*_i64(a,uint32(d)+16)=8927
*_i64(a,uint32(d)+8)=11884901889
*_i64(a,uint32(d))=4294967291705032713
*_i32(a,uint32(d)+12)=3
*_i32(a,uint32(b)+76)=e
Fn32753(m,b,l1,c+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
f= *_i32(a,uint32(c)+12)
if 0<f{goto e
}
j=Fn32602(m,l0,l2,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
f:n= *_i32(a,uint32(b))
Fn34280(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
goto c
}
func Fn32727(m*base.Module,l0 int32){a:=m.M
var c,f,g,d,h,j,b,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,e,i,z,A,B int32
c=0
f= *_i32(a,uint32(l0))
if c<f{goto c
}
d:z=int32(*_u8(a,uint32(l0)+12))
if z!=0{goto e
}
b:return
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
g:k= *_i32(a,uint32(b)+24)
Fn33742(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+20)
Fn33742(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+16)
Fn33742(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+12)
Fn33742(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+8)
Fn33742(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+4)
Fn33742(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn33742(m,b)
a=m.M
x=m.ExcPending
if x==0{y= *_i32(a,uint32(l0))
e=y
goto h
}
a:return
e:A= *_i32(a,uint32(l0)+4)
Fn34280(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn32778(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,b,g,h,i,j,f,k,l,n,o,p,q,e int32
_=o
d=0
c=m.G0
b=c+ -64
m.G0=b
g= *_i32(a,uint32(l1))
if d<g{e=d
goto b
}
*_i32(a,uint32(b)+12)=0
h=Fn35390(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1))
if 0<j{e=d
goto b
}
f=0
*_u8(a,uint32(b)+24)=uint8(f)
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=25862596
k=Fn34402(m,c+-36,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn31671(m,h,c+-48,0,c+-52,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+16)=25862596
o=Fn34397(m,k)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+12)
e=q
b:m.G0=b- -64
return e
a:return 0
}
func Fn32866(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,c,d,e,f,i,g,j,k,l,n,o,p,q int32
_,_=n,p
h=m.G0
b=h+ -64
m.G0=b
c=2
*_u16(a,uint32(l0)+8)=uint16(c)
d=26254004
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(l0))=25864188
*_u16(a,uint32(b)+4)=uint16(c)
*_i32(a,uint32(b))=d
if l1&32768!=0{goto c
}
e=1
d:f=Fn34834(m,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+68)=f
g=l0+4
j=Fn35426(m,f,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto e
}
n=Fn35527(m,g,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:p=Fn35521(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0))=25864252
m.G0=b- -64
return l0
c:e=c
goto d
a:return 0
e:Fn35503(m,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn33072(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,c,h,i,j,k,g,d,l,n,o,f,p,q,r int32
var s,t,u int32
_=s
b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d: *_i32(a,uint32(l0))=l1
return
c:e= *_i32(a,uint32(b)+80)
c= *_i32(a,uint32(b)+84)
if e!=c{goto e
}
d=e
f:if d!=0{goto g
}
h: *_i32(a,uint32(b)+80)=0
f= *_i32(a,uint32(b)+92)
if f!=0{goto i
}
b: *_i32(a,uint32(b)+92)=0
s=Fn35521(m,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn33742(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto d
e:if c!=0{goto j
}
g=e
k: *_i32(a,uint32(b)+84)=0
d=g
goto f
j:h= *_i32(a,uint32(c))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,c)
a=m.M
j=m.ExcPending
if j==0{k= *_i32(a,uint32(b)+80)
g=k
goto k
}
a:return
g:l= *_i32(a,uint32(d))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32))(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto h
i:p= *_i32(a,uint32(f))
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32))(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn33113(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,b,g,h,i,j,f,k,l,n,o,p,q,e int32
_=o
d=0
c=m.G0
b=c+ -64
m.G0=b
g= *_i32(a,uint32(l1))
if d<g{e=d
goto b
}
*_i32(a,uint32(b)+12)=0
h=Fn35390(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1))
if 0<j{e=d
goto b
}
f=0
*_u8(a,uint32(b)+24)=uint8(f)
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=25874956
k=Fn34402(m,c+-36,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn31671(m,h,c+-48,0,c+-52,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+16)=25874956
o=Fn34397(m,k)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+12)
e=q
b:m.G0=b- -64
return e
a:return 0
}
func Fn33230(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,g,h,i,j,k,l,d,e int32
_=h
f= *_i32(a,uint32(l3))
if f<=0{goto c
}
e= -1
d:return e
c:c= *_i32(a,uint32(l0)+64)
if 524288<=c{goto e
}
b=Fn34278(m,88)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto f
}
j= *_i32(a,uint32(l3))
if 0<j{goto b
}
*_i32(a,uint32(l3))=7
b:Fn35879(m,l0+60,b,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l3))
if 0<l{goto g
}
d=c
h:e=d
goto d
e: *_i32(a,uint32(l3))=15
return-1
a:return 0
f:h=Fn35514(m,b+4,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i64(a,uint32(b)+80)= -1
*_i64(a,uint32(b)+72)=4294967297
*_i32(a,uint32(b)+68)=l2
goto b
g:d= -1
goto h
}
func Fn33327(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{a:=m.M
var c,e,b,f,g,h,i,j,k,l,n,o,p,q,d int32
var r float64
c=0
e=m.G0
b=e-32
m.G0=b
*_i32(a,uint32(b)+28)=c
Fn35368(m,28248220)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=int32(*_u8(a,uint32(l0)+84))
if g==0{goto d
}
b:i= *(*int32)(unsafe.Add(a,_consts[180]))
Fn37808(m,i)
a=m.M
j= *_i32(a,uint32(b)+28)
if 0<j{d=c
goto c
}
k=Fn33324(m,l0,l1,l2,b+16,b+12,b+8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{d=c
goto c
}
r= *_f64(a,uint32(b)+16)
*_f64(a,uint32(l3)+8)=r
n= *_i32(a,uint32(b)+12)
Fn33788(m,l3,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+8)
Fn33789(m,l3,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=1
c:m.G0=b+32
return d
a:return 0
d:Fn33310(m,l0,b+28)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn33328(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{a:=m.M
var c,e,b,f,g,h,i,j,k,l,n,o,p,q,d int32
var r float64
c=0
e=m.G0
b=e-32
m.G0=b
*_i32(a,uint32(b)+28)=c
Fn35368(m,28248220)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=int32(*_u8(a,uint32(l0)+84))
if g==0{goto d
}
b:i= *(*int32)(unsafe.Add(a,_consts[180]))
Fn37808(m,i)
a=m.M
j= *_i32(a,uint32(b)+28)
if 0<j{d=c
goto c
}
k=Fn33329(m,l0,l1,l2,b+16,b+12,b+8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{d=c
goto c
}
r= *_f64(a,uint32(b)+16)
*_f64(a,uint32(l3)+8)=r
n= *_i32(a,uint32(b)+12)
Fn33788(m,l3,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+8)
Fn33789(m,l3,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=1
c:m.G0=b+32
return d
a:return 0
d:Fn33310(m,l0,b+28)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn33854(m*base.Module,l0 int32){a:=m.M
var q,r,b,c,s,g,h,i,j,k,l,n float64
var d,f,e,o,p int32
q= *_f64(a,uint32(l0)+8)
r= *_f64(a,uint32(l0))
d=l0+28
f= -120
b=q
c=r
for{e= *_i32(a,uint32(d))
if e!=0{s= *_f64(a,uint32(f)+uint32(_consts[181]))
o=e>>31
g=Fn37887(m,s,base.F64_convert_i32_u(e^o-o))
a=m.M
if e<0{h=base.F64_mul(g,b)
*_f64(a,uint32(l0)+8)=h
j=h
k=c
}else{i=base.F64_mul(g,c)
*_f64(a,uint32(l0))=i
j=b
k=i
}
*_i32(a,uint32(d))=0
l=j
n=k
}else{l=b
n=c
}
p=f+8
if p!=0{d=d+4
f=p
b=l
c=n
continue
}
break
break
}
return
}
func Fn33871(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h,i,j,k,l,n,o,p,q,r int32
var s,t int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(l0)+272)=l1
c= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+12)=0
g= *_i32(a,uint32(c))
h= *_i32(a,uint32(g)+96)
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,c,5,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+276)=i
k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+96)
n=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,c,1,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=0
*_u8(a,uint32(l0)+281)=uint8(p)
*_u8(a,uint32(l0)+280)=uint8(base.B2i32(n==20))
q= *_i32(a,uint32(c))
r= *_i32(a,uint32(q)+120)
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,c,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+284)=s
m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn33925(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,b,f,g,d int32
c= *_i32(a,uint32(l0)+380)
e= *_i32(a,uint32(l0)+384)
if c==e{d= -1
goto a
}
b=int32(*_u16(a,uint32(c)))
if e!=0{goto b
}
if b!=0{goto b
}
*_i32(a,uint32(l0)+384)=c
return-1
a:return d
b:f=c+2
*_i32(a,uint32(l0)+380)=f
if b&64512!=55296{d=b
goto a
}
if e==f{d=b
goto a
}
g=int32(*_u16(a,uint32(f)))
if g&64512!=56320{d=b
goto a
}
*_i32(a,uint32(l0)+380)=c+4
d=b<<10+g-56613888
goto a
}
func Fn33928(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var f,j,c,g,a,k,e,l,d,h,i int32
if l1<=0{goto b
}
f= *(*int32)(unsafe.Add(b,uint32(l0)+376))
j= *(*int32)(unsafe.Add(b,uint32(l0)+380))
c=j
g=l1+1
c:if c==f{goto b
}
a=c-2
*(*int32)(unsafe.Add(b,uint32(l0)+380))=a
if a==f{d=a
goto a
}
k=int32(*(*uint16)(unsafe.Add(b,uint32(a))))
if k&-1024!=56320{d=a
goto a
}
e=c-4
l=int32(*(*uint16)(unsafe.Add(b,uint32(e))))
if l&64512!=55296{d=a
goto a
}
*(*int32)(unsafe.Add(b,uint32(l0)+380))=e
d=e
a:h=1
i=g-h
if uint32(h)<uint32(i){c=d
g=i
goto c
}
b:return
}
func Fn34492(m*base.Module)int32{a:=m.M
var g,h,i,b,j,k,l,e,c,d,n,o,p,q,f,r int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
b= *(*int32)(unsafe.Add(a,_consts[182]))
if b!=0{goto d
}
e:e=0
*(*int32)(unsafe.Add(a,_consts[183]))=e
*(*int32)(unsafe.Add(a,_consts[182]))=e
c= *(*int32)(unsafe.Add(a,_consts[184]))
if c!=0{goto f
}
g:f=0
*(*int32)(unsafe.Add(a,_consts[185]))=f
*(*int32)(unsafe.Add(a,_consts[184]))=f
r=m.G0
m.G0=r+32
return 1
c:base.Wasm_trap_unreachable()
for{}
d:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
l=m.ExcPending
if l==0{goto e
}
a:return 0
f:d= *_i32(a,uint32(c))
if d!=0{goto h
}
b:Fn33742(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto g
h:n= *_i32(a,uint32(d))
o= *_i32(a,uint32(n)+4)
m.T0[o].(func(*base.Module,int32))(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn34511(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,l,d,b,e,c,n,f,g,o,p,q,r,h int32
var s int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l2))
if l<=0{goto c
}
d:h=0
e:s=m.G0
m.G0=s+32
return h
b:base.Wasm_trap_unreachable()
for{}
a:n= *_i32(a,uint32(l1)+8)
if b<0{goto f
}
f=b>>5
g:g=c+f<<1
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+80)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,c,g,l2)
a=m.M
r=m.ExcPending
if r!=0{goto h
}
h=base.B2i32(q==g)
goto e
c:d=int32(*_u16(a,uint32(l1)+4))
if d&17==0{goto i
}
j: *_i32(a,uint32(l2))=1
goto d
i:b=base.I32_extend16_s(d)
if b&2!=0{goto k
}
e= *_i32(a,uint32(l1)+16)
if e!=0{c=e
goto a
}
goto j
k:c=l1+6
goto a
f:f=n
goto g
h:return 0
}
func Fn34512(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,k,d,c,e,b,l,f,n,o,p,q,g,r int32
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l2))
if k<=0{goto c
}
d:g=0
e:r=m.G0
m.G0=r+32
return g
b:base.Wasm_trap_unreachable()
for{}
a:l= *_i32(a,uint32(l1)+8)
if c<0{goto f
}
f=c>>5
g:n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+80)
p=m.T0[o].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,b+f<<1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto h
}
g=(p-b)>>1
goto e
c:d=int32(*_u16(a,uint32(l1)+4))
if d&17==0{goto i
}
j: *_i32(a,uint32(l2))=1
goto d
i:c=base.I32_extend16_s(d)
if c&2!=0{goto k
}
e= *_i32(a,uint32(l1)+16)
if e!=0{b=e
goto a
}
goto j
k:b=l1+6
goto a
f:f=l
goto g
h:return 0
}
func Fn34763(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,b,d,y int32
c=0
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l1==0{b=c
goto b
}
h= *_i32(a,uint32(l0)+76)
if h==0{b=c
goto b
}
Fn35368(m,28250416)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+76)
k=Fn35886(m,j,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto d
}
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+72)
m.T0[s].(func(*base.Module,int32))(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[186]))
Fn37808(m,u)
a=m.M
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+16)
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=1
b:d=b
e:y=m.G0
m.G0=y+32
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d: *_i32(a,uint32(l2))=1
n= *_i32(a,uint32(l1))
o= *_i32(a,uint32(n)+4)
m.T0[o].(func(*base.Module,int32))(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[186]))
Fn37808(m,q)
a=m.M
d=0
goto e
}
func Fn34768(m*base.Module,l0 int32){a:=m.M
var h,b,i,j,e,k,l,c,f,n,o,d,g,p,q int32
_=i
h= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=h+1
b= *_i32(a,uint32(l0)+88)
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+88)=0
c= *_i32(a,uint32(l0)+84)
if c!=0{goto e
}
f: *_i32(a,uint32(l0)+84)=0
d= *_i32(a,uint32(l0)+80)
if d!=0{goto g
}
h: *_i32(a,uint32(l0)+80)=0
return
c:i=Fn34397(m,b+60)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e= *_i32(a,uint32(b)+4)
if e!=0{goto i
}
j:Fn33742(m,b)
a=m.M
l=m.ExcPending
if l==0{goto d
}
a:return
i:Fn35245(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto j
e:f= *_i32(a,uint32(c))
if f!=0{goto k
}
l:Fn33742(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto f
k:Fn35245(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto l
g:g= *_i32(a,uint32(d))
if g!=0{goto m
}
b:Fn33742(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto h
m:Fn35245(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn34797(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,q,r,s int32
var c,t int32
_=j
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
b=Fn34278(m,144)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
if l1!=0{goto e
}
b:c=0
f:t=m.G0
m.G0=t+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d: *_i32(a,uint32(b)+68)=l4
h=2
*_u16(a,uint32(b)+8)=uint16(h)
*_i32(a,uint32(b)+4)=26254004
*_i32(a,uint32(b))=25987932
*_i32(a,uint32(b)+140)=l3
i=2
*_u16(a,uint32(b)+80)=uint16(i)
*_i32(a,uint32(b)+76)=26254004
*_i32(a,uint32(b)+72)=l1
*_i32(a,uint32(b))=25988460
j=Fn34463(m,l2,b+76)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l)+36)
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,l5)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=o
goto f
e:q= *_i32(a,uint32(l1))
r= *_i32(a,uint32(q)+4)
m.T0[r].(func(*base.Module,int32))(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn34955(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,c,d,n,e,f,g,o,b,h,p,i,q,j,k int32
l= *_i32(a,uint32(l0)+24)
c=int32(*_u16(a,uint32(l0)+12))
if c&2!=0{d=l0+14
}else{d=l
}
n= *_i32(a,uint32(l0)+16)
e=base.I32_extend16_s(c)
if e<0{f=n
}else{f=e>>5
}
g=1
o= *_i32(a,uint32(l0)+72)
b=o+l1<<3
h=l1-g
for{p= *_i32(a,uint32(b))
i=l2+g+p
if uint32(i)<uint32(f){q=int32(*_u16(a,uint32(d+i<<1)))
j=q
}else{j=65535
}
k=h+1
if l3==j&65535{b=b+8
h=k
continue
}
break
break
}
return k
}
func Fn34988(m*base.Module,l0 int32)int32{a:=m.M
var b,f,g,e,h,c,i,d int32
b= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+8)=b
f= *_i32(a,uint32(l0)+16)
if f<=b{d=65535
}else{g=1
e=b+g
*_i32(a,uint32(l0)+8)=e
h= *_i32(a,uint32(l0)+20)
c=int32(*_u16(a,uint32(h+b<<(uint(g)%32))))
if c&64512!=55296{d=c
}else{if f==e{d=c
}else{i=int32(*_u16(a,uint32(h+e<<1)))
if i&64512!=56320{d=c
}else{*_i32(a,uint32(l0)+8)=b+2
d=c<<10+i-56613888
}
}
}
}
return d
}
func Fn34994(m*base.Module,l0 int32)int32{a:=m.M
var d,f,g,e,h,b,i,c int32
d= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+12)
if d<=f{c=65535
}else{g=1
e=d-g
*_i32(a,uint32(l0)+8)=e
h= *_i32(a,uint32(l0)+20)
b=int32(*_u16(a,uint32(h+e<<(uint(g)%32))))
if e<=f{c=b
}else{if b&64512!=56320{c=b
}else{i=int32(*_u16(a,uint32(h+d<<1-4)))
if i&64512!=55296{c=b
}else{*_i32(a,uint32(l0)+8)=d-2
c=b+i<<10-56613888
}
}
}
}
return c
}
func Fn35031(m*base.Module,l0 int32){a:=m.M
var f,g,h,i,j,b,c,k,l,d,n,e,o,p,q,r int32
f=m.G0
g=m.G4
if f-g<65536{goto e
}
h=m.G0
m.G0=h-32
if l0==0{goto b
}
i=int32(*_u8(a,uint32(l0)+17))
if i==0{goto b
}
Fn35368(m,28251048)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto f
}
g:k=int32(*_u8(a,uint32(l0)+16))
if k!=0{goto c
}
l= *_i32(a,uint32(l0)+20)
d= *_i32(a,uint32(l)+8)
if d!=0{goto h
}
i:e= *_i32(a,uint32(l0)+8)
if e!=0{goto j
}
d:Fn34280(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c:q= *(*int32)(unsafe.Add(a,_consts[187]))
Fn37808(m,q)
a=m.M
b:r=m.G0
m.G0=r+32
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:c=b-1
*_i32(a,uint32(l0)+4)=c
if c!=0{goto c
}
goto g
h:m.T0[d].(func(*base.Module,int32))(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto i
j:Fn35230(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
goto d
}
func Fn35139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,g,b,h,i,e,j,f,k,l,n,o,p,d int32
var q,r int64
c=0
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l3))
if c<h{d=c
goto a
}
i= *_i32(a,uint32(l2))
if i==0{goto b
}
e= *_i32(a,uint32(l0)+8)
q= *_i64(a,uint32(e)+8)
*_i64(a,uint32(l1)+528)=q
r= *_i64(a,uint32(e))
*_i64(a,uint32(l1)+520)=r
*_i32(a,uint32(l1)+8)=l1+520
j=1
*_u8(a,uint32(l1)+34)=uint8(j)
f=260
*_i32(a,uint32(b)+12)=f
k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(k))
n=Fn35001(m,l,l1+f,b+12,l3)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
p= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(p))=n
d=l1
a:m.G0=b+16
return d
b: *_i32(a,uint32(l2))=536
d=c
goto a
c:return 0
}
func Fn35209(m*base.Module,l0 int32,l1 int32,l2 int32)float64{a:=m.M
var d,b float64
var c,i,j,e,f,g,h,k int32
d=float64(0)
c=Fn35207(m,l0,l2)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
j= *_i32(a,uint32(l2))
if 0<j{b=d
goto a
}
switch l1{case 0:e=4
f=c
goto b
case 1:goto d
default:}
*_i32(a,uint32(l2))=16
return float64(0)
c:return float64(0)
a:return b
b:g= *_i32(a,uint32(f))
if 10<=uint32(g){goto e
}
h= *_i32(a,uint32(c+e))
if h<2{b=d
goto a
}
k= *_i32(a,uint32(g<<2)+uint32(_consts[188]))
b=base.F64_div(base.F64_convert_i32_u(h),base.F64_convert_i32_s(k))
goto a
d:e=12
f=c+8
goto b
e: *_i32(a,uint32(l2))=3
return float64(0)
}
func Fn35528(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn35515(m,l0,l1,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn35645(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,j,k,f,g,l,b,n,c,h,i,d int32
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
if f&-268435456==268435456{goto f
}
c=0
h=e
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
c=b+4
h=n
goto g
j:l= *_i32(a,uint32(k+20)+4)
b=l+g<<2
goto k
h: *_i32(a,uint32(l1))=h
goto i
}
func Fn35664(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,e,f,g,h,i,c,j,k int32
d=m.G0
b=d-144
m.G0=b
e= *_i32(a,uint32(l3))
if 0<e{goto b
}
if l1==0{goto c
}
base.MemoryFill(m,b+32,int32(0),int32(112))
f=int32(*_u8(a,uint32(l1)))
if f!=0{goto d
}
c=l0
e: *_i32(a,uint32(b)+24)= -1
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=26272392
Fn35663(m,c,b+12,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f:Fn35641(m,b+32)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:m.G0=b+144
return
c: *_i32(a,uint32(l3))=1
goto b
d:g=Fn35660(m,l0,l1,b+32,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l3))
if 0<i{goto f
}
c=g
goto e
a:return
}
func Fn35922(m*base.Module,l0 int32)int32{a:=m.M
var d,i,b,e,c,f,j,g,h,k,l int32
if l0!=0{goto b
}
Fn37790(m,9260851,9123318,532,8570604)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9560263,9123318,533,8570604)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:d= *_i32(a,uint32(l0))
i=int32(*_u16(a,uint32(d)+48))
if i!=2{goto c
}
b= *_i32(a,uint32(d)+144)
if b==0{goto d
}
e= *_i32(a,uint32(b))
if e!=0{goto e
}
f:return 0
d:return 0
e:c=b+4
f=e
g:j=int32(*_u8(a,uint32(f)+12))
if j!=0{goto h
}
h= *_i32(a,uint32(c))
if h!=0{c=c+4
f=h
goto g
}
goto f
h:g= -12
*_i32(a,uint32(l0)+4)=g
return g
a:return 0
}
func Fn36295(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var d,a,i,j,k,e,l,f,n,b,q,o,p,g,c int32
d=0
if uint32(l0)<uint32(l1){goto b
}
c:c=1
a:return c
b:a=l0
d:i=int32(*(*uint8)(unsafe.Add(h,uint32(a))))
j=base.I32_extend8_s(i)
if j< -64{c=d
goto a
}
k=a+1
if-12<j{goto e
}
e=2
l= *(*int32)(unsafe.Add(h,uint32(i<<(uint(e)%32))+uint32(_consts[189])))
if l<=e{goto f
}
f=l
g:n=f-1
b=k
h:if l1==b{c=d
goto a
}
q=int32(*(*int8)(unsafe.Add(h,uint32(b))))
if-65<q{c=d
goto a
}
o=1
p=n-o
if p!=0{n=p
b=b+o
goto h
}
g=a+f
i:if uint32(g)<uint32(l1){a=g
goto d
}
goto c
e:g=k
goto i
f:f=e
goto g
}
func Fn36607(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,k,g,d,e,f,l,b,h,i,j int32
if l0==0{goto a
}
if l1==0{goto a
}
c=int32(*_u8(a,uint32(l0)))
if c==0{goto a
}
if c!=42{goto b
}
k=int32(*_u8(a,uint32(l0)+1))
if k!=58{goto b
}
return l0+2
a:return 0
b:g=l0
d=l1
e=c
d:f=int32(*_u8(a,uint32(d)))
l=base.B2i32(e&255==92)
b=g+l
h=int32(*_u8(a,uint32(b)))
if h!=58{goto c
}
if e&255==92{goto c
}
if f==0{return b+1
}
c:if f==0{goto a
}
if h!=f{goto a
}
i=1
j=int32(*_u8(a,uint32(b)+1))
if j!=0{g=b+i
d=d+i
e=j
goto d
}
goto a
goto a
}
func Fn36839(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,e,f,a,g,h,b int32
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
e=base.I32_extend8_s(d)
switch d-142{case 0:a=2
goto a
case 1:goto c
default:}
if 0<=e{goto d
}
f=2
e:a=f
a:if l1<a{b= -1
goto b
}
if 0<=e{goto f
}
if uint32(a)<=1{goto g
}
g=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+1)))
if uint32((g+95)&255)<94{goto h
}
i:b= -1
b:return b
c:a=3
goto a
d:f=1
goto e
f:return a
g:return a
h:if a!=3{goto j
}
h=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+2)))
if uint32((h+95)&255)<94{b=a
goto b
}
goto i
j:return a
}
func Fn36988(m*base.Module,l0 int32)int32{d:=m.M
var a,e,g,h,f,i,j,k,b,c,l,n,o,p,q int32
a=32
e=1
g=0
for{h=l0+a
f=2
i=int32(*(*uint8)(unsafe.Add(d,uint32(h-f))))
j=a+26720336
k=int32(*(*uint8)(unsafe.Add(d,uint32(j-f))))
b=8
c=1
l=int32(*(*uint8)(unsafe.Add(d,uint32(j-c))))
n=int32(*(*uint8)(unsafe.Add(d,uint32(h-c))))
o=(l^n-c)>>(uint(b)%32)&e
p=(i-k)>>(uint(b)%32)&o|((n-l)>>(uint(b)%32)&e|g)
q=a-f
if q!=0{a=q
e=(i^k-c)>>(uint(b)%32)&o
g=p
continue
}
break
break
}
return base.B2i32(p!=0)
}
func Fn37074(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var a,c,h,d,e,i,j,k,l,f,n,b int32
a=0
c=int32(*(*uint8)(unsafe.Add(g,uint32(l0))))
if uint32((c-58)&255)<246{b=a
goto a
}
h=c
d=a
e=a
b:if 429496729<uint32(d){b=a
goto a
}
i=h&255-48
j=d*10
if uint32(j^-1)<uint32(i){b=a
goto a
}
k=i+j
l=1
f=e+l
n=int32(*(*uint8)(unsafe.Add(g,uint32(l0+e+l))))
if 245<uint32((n-58)&255){h=n
d=k
e=f
goto b
}
if base.B2i32(c==48)&base.B2i32(f!=1)!=0{b=a
goto a
}
*(*int32)(unsafe.Add(g,uint32(l1)))=k
b=l0+f
a:return b
}
func Fn37110(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,E,c,b,o,h,p,q,f,r,s,i,j,F,G,t int32
var H,u,v,w,x,y,k,l,I,J,z,K,A,B,C,D int32
var L,N,g,n,O,P,Q,R,d int32
e= -1
if l0==0{d=e
goto a
}
if l1==0{d=e
goto a
}
if l2==0{d=e
goto a
}
E= *_i32(a,uint32(l1)+12)
if E==0{goto e
}
c=l2
f:b= *_i32(a,uint32(c)+108)
if b!=0{goto g
}
if c!=0{goto h
}
i:f=0
d:if f!=0{c=f
goto f
}
g=0
c:n=Fn15558(m,l0,g,0)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if n==0{d=e
goto a
}
Fn37109(m,n,l1,l2)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
Q=Fn15550(m,n)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
d=Q
a:return d
e:return 0
g:r=0
s=9370927
if b!=s{goto j
}
k:w=0
l:x=w
m:if x==0{g=r
goto c
}
y=9367206
if b!=y{goto n
}
o:C=0
p:D=C
q:if D==0{g=r
goto c
}
L=Fn15124(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
g=L
goto c
h:o= *_i32(a,uint32(c)+8)
if o!=0{f=o
goto d
}
h=c
r:p= *_i32(a,uint32(h)+4)
if p!=0{f=p
goto d
}
q= *_i32(a,uint32(h))
if q!=0{h=q
goto r
}
goto i
j:if b==0{goto s
}
i=b
j=s
t:F=int32(*_u8(a,uint32(i)))
G=int32(*_u8(a,uint32(F)+uint32(_consts[190])))
t=int32(*_u8(a,uint32(j)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[190])))
u=G-H
if u!=0{w=u
goto l
}
v=1
if t!=0{i=i+v
j=j+v
goto t
}
goto k
s:x= -1
goto m
n:if b==0{goto u
}
k=b
l=y
v:I=int32(*_u8(a,uint32(k)))
J=int32(*_u8(a,uint32(I)+uint32(_consts[190])))
z=int32(*_u8(a,uint32(l)))
K=int32(*_u8(a,uint32(z)+uint32(_consts[190])))
A=J-K
if A!=0{C=A
goto p
}
B=1
if z!=0{k=k+B
l=l+B
goto v
}
goto o
u:D= -1
goto q
b:return 0
}
func Fn37178(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,d,f,g,b,h,c,i,j,k,l int32
_=k
if l0==0{goto a
}
if l1==0{goto a
}
if l3==0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[191]))
if e==0{goto c
}
d:g= *(*int32)(unsafe.Add(a,_consts[114]))
b=m.T0[g].(func(*base.Module,int32)int32)(m,8)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if b==0{goto e
}
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l2
j= *(*int32)(unsafe.Add(a,_consts[191]))
k=Fn15176(m,j,l0,l1,b,23498)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:return
c:d=Fn15163(m,10)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[191]))=d
if d==0{goto a
}
goto d
b:return
e:c=0
Fn37099(m,c,c,c,9768187,c)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
goto a
}
func Fn37184(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,y,g,e,h,d,z,A,B,C,D,E,k,F,G,l int32
var H,I,n,J,K,L,N,o,p,q,r,O,P,s,Q,R int32
var S,b,T,t,U,ac,ad,ae,af,ag,ah,V,u,v,W,ai int32
var c,X,w,Y,Z,j,x,aa,aj,ak,al,ab,am,an,ao,i int32
f=0
if l2==f{i=f
goto b
}
if l0==0{i=f
goto b
}
if l1==0{i=f
goto b
}
if l3==0{i=f
goto b
}
y= *_i32(a,uint32(l0))
if y!=0{goto g
}
h:x=0
i:switch x+1{case 0:goto j
case 1:goto k
default:ab=x
}
l:am= *_i32(a,uint32(l2)+12)
an=Fn37183(m,l0,l1,ab,am,l3)
a=m.M
ao=m.ExcPending
if ao!=0{goto m
}
i=an
b:return i
g:g=y
n:e= *_i32(a,uint32(g)+76)
if e!=0{goto o
}
p:if g!=0{goto q
}
r:j=0
e:if j!=0{g=j
goto n
}
goto h
o:h= *_i32(a,uint32(l2)+8)
d=0
if e==d{c=d
goto a
}
if h==0{c=d
goto a
}
z= *_i32(a,uint32(e)+4)
if z==0{c=d
goto a
}
A= *_i32(a,uint32(e)+16)
B=base.I32_rotl(A,int32(15))
C=A^15104
D=int32(*_u8(a,uint32(h)))
if D!=0{goto s
}
n=C
J=B
t:K= *_i32(a,uint32(e))
L=n*81
N=7
o=5
p=base.I32_rotl(L+base.I32_rotl(J+n*9,N)*o,N)*o
q=p^L+base.I32_rotl(p,int32(14))
r=q^p+base.I32_rotl(q,int32(26))
O=r^q+base.I32_rotl(r,o)
P=O^r+base.I32_rotl(O,int32(24))
s=z-1
Q=P&s
R=K+Q*20
S= *_i32(a,uint32(R))
if S==0{c=d
goto a
}
b=R
T=S
t=0
u:if T!=P|-2147483648{goto c
}
U= *_i32(a,uint32(b)+4)
ac= *_i32(a,uint32(e)+12)
if ac==0{goto d
}
if h!=U{goto d
}
ad= *_i32(a,uint32(b)+8)
if ad!=0{goto d
}
ae= *_i32(a,uint32(b)+12)
if ae==0{goto f
}
d:af=Fn37990(m,U,h)
a=m.M
if af!=0{goto c
}
ag= *_i32(a,uint32(b)+8)
if ag!=0{goto c
}
ah= *_i32(a,uint32(b)+12)
if ah==0{goto f
}
c:V=t+(Q+1)
if V&s!=0{goto v
}
u=K
w:v= *_i32(a,uint32(u))
if v==0{c=d
goto a
}
W=t+1
if uint32(W)<=uint32((V-v)&s){b=u
T=v
t=W
goto u
}
c=d
a:if c!=0{x=c
goto i
}
goto p
s:E=D
k=h+1
F=C
G=B
x:l=(F+E&255)*9
H=base.I32_rotl(l+G,int32(7))*5
I=int32(*_u8(a,uint32(k)))
if I!=0{E=I
k=k+1
F=l
G=H
goto x
}
n=l
J=H
goto t
y:ai= *_i32(a,uint32(b)+16)
c=ai
goto a
f:goto y
v:u=b+20
goto w
q:X= *_i32(a,uint32(g)+8)
if X!=0{j=X
goto e
}
w=g
z:Y= *_i32(a,uint32(w)+4)
if Y!=0{j=Y
goto e
}
Z= *_i32(a,uint32(w))
if Z!=0{w=Z
goto z
}
goto r
k:al= *_i32(a,uint32(l2)+8)
ab=al
goto l
j:aa=0
aj=Fn37183(m,l0,l1,aa,aa,l3)
a=m.M
ak=m.ExcPending
if ak==0{return aj
}
m:return 0
}
func Fn37483(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,b,i,c,j,d,e int32
var k,f int64
g=0
h=int32(*_u8(a,uint32(l0)+40))
if h!=0{goto a
}
if l1==0{goto d
}
i= *_i32(a,uint32(l0)+36)
if i==3{goto e
}
f:k= *_i64(a,uint32(l0)+24)
if k&2097152==0{e=g
goto b
}
f=Fn37455(m,l0,l1,4,21)
a=m.M
j=m.ExcPending
if j!=0{goto g
}
if f<0{goto a
}
if 4<uint64(f){goto c
}
switch base.I32_wrap_i64(f)-1{case 0,1,2:goto c
case 3:goto h
default:e=g
}
b:return e
a:e= -1
goto b
d:b=l0+12
if b!=0{goto i
}
j:goto a
i: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=18
goto j
e:c=l0+12
if c!=0{goto k
}
l:goto f
k: *_i32(a,uint32(c)+4)=44
*_i32(a,uint32(c))=5
goto l
g:return 0
c:d=l0+12
if d!=0{goto m
}
n:goto a
h:return 1
m: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=20
goto n
}
func Fn37783(m*base.Module,l0 int32)int32{a:=m.M
var j,Z,B,e,C,f,D,E,g,F,c,r,G,s,H,I int32
var J,t,u,K,v,L,k,N,b,l,n,aa,w,O,o,x int32
var P,Q,y,d,z,h,R,A,S,T,p,q,U,V,ab,W int32
var X,ac,Y,i int32
j=0
Z= *(*int32)(unsafe.Add(a,_consts[50]))
if Z== -1{goto h
}
i:if l0&3==0{c=l0
goto b
}
B=int32(*_u8(a,uint32(l0)))
if B==0{goto j
}
if B!=61{goto k
}
l=l0
e:if l0==l{goto l
}
n=l-l0
aa=int32(*_u8(a,uint32(l0+n)))
if aa!=0{i=j
goto c
}
w= *(*int32)(unsafe.Add(a,_consts[50]))
if w==0{i=j
goto c
}
O= *_i32(a,uint32(w))
if O==0{i=j
goto c
}
o=O
x=w+4
m:if n==0{goto n
}
P=int32(*_u8(a,uint32(l0)))
if P==0{goto o
}
Q=1
y=l0+Q
d=o
z=n-Q
h=P
p:R=int32(*_u8(a,uint32(d)))
if h!=R{p=d
q=h
goto d
}
if R==0{p=d
q=h
goto d
}
if z==0{p=d
q=h
goto d
}
A=1
S=d+A
T=int32(*_u8(a,uint32(y)))
if T!=0{y=y+A
d=S
z=z-A
h=T
goto p
}
p=S
q=0
d:U=p
V=q
q:ab=int32(*_u8(a,uint32(U)))
W=V-ab
r:if W==0{goto s
}
f:Y= *_i32(a,uint32(x))
if Y!=0{o=Y
x=x+4
goto m
}
i=j
c:return i
h:Fn37764(m)
a=m.M
goto i
a:l=b
goto e
b:r= *_i32(a,uint32(c))
G= -2139062144
if(16843008-r|r)&G!=G{v=c
goto g
}
s=c
H=r
t:I=H^1027423549
J= -2139062144
if(16843008-I|I)&J!=J{v=s
goto g
}
t=s+4
u= *_i32(a,uint32(t))
K= -2139062144
if(16843008-u|u)&K==K{s=t
H=u
goto t
}
v=t
g:L=v-1
u:k=L+1
N=int32(*_u8(a,uint32(k)))
if N==0{b=k
goto a
}
if N!=61{L=k
goto u
}
b=k
goto a
k:e=l0+1
if e&3==0{goto v
}
C=int32(*_u8(a,uint32(e)))
if C==0{b=e
goto a
}
if C==61{b=e
goto a
}
f=l0+2
if f&3==0{goto w
}
D=int32(*_u8(a,uint32(f)))
if D==0{b=f
goto a
}
if D==61{b=f
goto a
}
E=3
g=l0+E
if g&E==0{goto x
}
F=int32(*_u8(a,uint32(g)))
if F==0{b=g
goto a
}
if F==61{b=g
goto a
}
c=l0+4
goto b
j:l=l0
goto e
v:c=e
goto b
w:c=f
goto b
x:c=g
goto b
l:return 0
y:i=X+1
goto c
n:W=0
goto r
o:U=o
V=0
goto q
s:X=o+n
ac=int32(*_u8(a,uint32(X)))
if ac==61{goto y
}
goto f
goto f
}
func Fn37787(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,f,A,g,B,C,h,D,d,p,E,q,F,G,H,r int32
var s,I,t,J,k,K,c,l,e,X,L,b,N,Y,O,n int32
var i,P,u,v,Q,Z,R,S,T,j,w,U,x,V,y,o int32
var W int32
if l0==0{goto d
}
if l0&3==0{d=l0
goto b
}
z=int32(*_u8(a,uint32(l0)))
if z==0{goto j
}
if z!=61{goto k
}
l=l0
e:if l==l0{goto d
}
e=l-l0
X=int32(*_u8(a,uint32(l0+e)))
if X==0{goto l
}
d: *(*int32)(unsafe.Add(a,_consts[39]))=28
return
l:L=Fn37997(m,l1)
a=m.M
b=Fn38022(m,e+L+2)
a=m.M
if b==0{goto m
}
if e!=0{goto n
}
o:N=e+b
Y=61
*_u8(a,uint32(N))=uint8(Y)
O=L+1
if O!=0{goto p
}
q:n=0
Fn37763(m)
a=m.M
i= *(*int32)(unsafe.Add(a,_consts[50]))
if i==n{j=n
goto f
}
P= *_i32(a,uint32(i))
if P==0{j=n
goto f
}
u=i
v=P
Q=n
r:Z=Fn38000(m,b,v,e+1)
a=m.M
if Z==0{goto s
}
R=Q+1
S=u+4
T= *_i32(a,uint32(S))
if T!=0{u=S
v=T
Q=R
goto r
}
j=R
f:w=j<<2
U=w+8
x= *(*int32)(unsafe.Add(a,_consts[192]))
if x==i{goto t
}
y=Fn38022(m,U)
a=m.M
if y==0{goto g
}
if j==0{goto h
}
if w==0{goto h
}
base.MemoryCopy(m,y,i,w)
h:Fn38023(m,x)
a=m.M
o=y
u: *(*int32)(unsafe.Add(a,_consts[192]))=o
*(*int32)(unsafe.Add(a,_consts[50]))=o
W=o+j<<2
*_i32(a,uint32(W))=b
*_i32(a,uint32(W+4))=0
if b!=0{goto v
}
c:return
a:l=c
goto e
b:p= *_i32(a,uint32(d))
E= -2139062144
if(16843008-p|p)&E!=E{t=d
goto i
}
q=d
F=p
w:G=F^1027423549
H= -2139062144
if(16843008-G|G)&H!=H{t=q
goto i
}
r=q+4
s= *_i32(a,uint32(r))
I= -2139062144
if(16843008-s|s)&I==I{q=r
F=s
goto w
}
t=r
i:J=t-1
x:k=J+1
K=int32(*_u8(a,uint32(k)))
if K==0{c=k
goto a
}
if K!=61{J=k
goto x
}
c=k
goto a
k:f=l0+1
if f&3==0{goto y
}
A=int32(*_u8(a,uint32(f)))
if A==0{c=f
goto a
}
if A==61{c=f
goto a
}
g=l0+2
if g&3==0{goto z
}
B=int32(*_u8(a,uint32(g)))
if B==0{c=g
goto a
}
if B==61{c=g
goto a
}
C=3
h=l0+C
if h&C==0{goto A
}
D=int32(*_u8(a,uint32(h)))
if D==0{c=h
goto a
}
if D==61{c=h
goto a
}
d=l0+4
goto b
j:l=l0
goto e
y:d=f
goto b
z:d=g
goto b
A:d=h
goto b
m:return
n:base.MemoryCopy(m,b,l0,e)
goto o
p:base.MemoryCopy(m,N+1,l1,O)
goto q
s: *_i32(a,uint32(u))=b
Fn37786(m,v,b)
a=m.M
goto c
g:Fn38023(m,b)
a=m.M
goto c
t:V=Fn38025(m,x,U)
a=m.M
if V!=0{o=V
goto u
}
goto g
v:Fn37786(m,0,b)
a=m.M
goto c
}
func Fn37845(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,ar,p,O,b,P,f,Q,d,R,q,r,S,g,s,h int32
var t,T,U,V,W,as,at,u,au,v,av,X,aw,w,x,Y int32
var Z,y,ax,aa,z,i,ab,ay,A,ac,c,ad,j,ae,e,af int32
var B,C,ag,k,D,l,E,ah,ai,aj,ak,az,aA,F,aB,G int32
var aC,al,aD,H,I,am,an,J,aE,ao,K,n,aF,ap,L,aG int32
var aq,o int32
N=26797216
ar=int32(*_u8(a,uint32(l0)))
if ar!=0{goto j
}
p=N
k:O=int32(*_u8(a,uint32(p)))
b=N
P=117
l:if O==0{U=b
goto a
}
f=O
Q=P
d=p
R=b
b:q=f|32
if 244<uint32((f-59)&255){g=d
s=q
goto c
}
if 228<uint32((q-124)&255){g=d
s=q
goto c
}
r=d+1
S=int32(*_u8(a,uint32(r)))
if S!=0{f=S
d=r
goto b
}
g=r
s=32
c:if s&255!=Q{goto d
}
h=R+1
t=int32(*_u8(a,uint32(g)+1))
if t==0{U=h
goto a
}
T=int32(*_u8(a,uint32(h)))
if T!=0{f=t
Q=T
d=g+1
R=h
goto b
}
V=t
W=h
m:as=int32(*_u8(a,uint32(W)))
if V!=as{goto d
}
at=int32(*_u8(a,uint32(b)))
if at!=0{goto n
}
X=b
o:i=X-26797215
p:if i== -1{goto e
}
ab=26797216
ay=int32(*_u8(a,uint32(l1)))
if ay!=0{goto q
}
A=ab
r:ac=int32(*_u8(a,uint32(A)))
c=ab
ad=117
s:if ac==0{ai=c
goto f
}
j=ac
ae=ad
e=A
af=c
g:B=j|32
if 244<uint32((j-59)&255){k=e
D=B
goto h
}
if 228<uint32((B-124)&255){k=e
D=B
goto h
}
C=e+1
ag=int32(*_u8(a,uint32(C)))
if ag!=0{j=ag
e=C
goto g
}
k=C
D=32
h:if D&255!=ae{goto i
}
l=af+1
E=int32(*_u8(a,uint32(k)+1))
if E==0{ai=l
goto f
}
ah=int32(*_u8(a,uint32(l)))
if ah!=0{j=E
ae=ah
e=k+1
af=l
goto g
}
aj=E
ak=l
t:az=int32(*_u8(a,uint32(ak)))
if aj!=az{goto i
}
aA=int32(*_u8(a,uint32(c)))
if aA!=0{goto u
}
al=c
v:n=al-26797215
w:if n== -1{goto e
}
aF=int32(*_u8(a,uint32(i)+uint32(_consts[193])))
if uint32(aF)<216{goto x
}
e: *(*int32)(unsafe.Add(a,_consts[39]))=28
return-1
x:ap=1
L=i<<(uint(ap)%32)|n<<16|ap
aG=int32(*_u8(a,uint32(n)+uint32(_consts[193])))
aq=aG-202
if 8<uint32(aq){goto y
}
if int32(1)<<(uint(aq)%32)&263==0{goto z
}
o=Fn38022(m,8)
a=m.M
if o==0{goto A
}
*_i32(a,uint32(o)+4)=0
*_i32(a,uint32(o))=L
return o
j:p=l0
goto k
B:i= -1
goto p
d:aw=Fn37997(m,b)
a=m.M
w=aw+b
x=w+1
Y=int32(*_u8(a,uint32(x)))
if Y==0{goto C
}
aa=x
z=Y
D:if z!=0{b=aa
P=z
goto l
}
goto B
a:V=0
W=U
goto m
n:u=b
E:au=Fn37997(m,u)
a=m.M
v=au+u+1
av=int32(*_u8(a,uint32(v)))
if av!=0{u=v
goto E
}
X=v
goto o
C:Z=int32(*_u8(a,uint32(w+2)))
if 128<uint32(Z){goto F
}
y=x+Z*-5+322
G:ax=int32(*_u8(a,uint32(y)))
aa=y
z=ax
goto D
F:y=w+3
goto G
q:A=l1
goto r
H:n= -1
goto w
i:aD=Fn37997(m,c)
a=m.M
H=aD+c
I=H+1
am=int32(*_u8(a,uint32(I)))
if am==0{goto I
}
ao=I
K=am
J:if K!=0{c=ao
ad=K
goto s
}
goto H
f:aj=0
ak=ai
goto t
u:F=c
K:aB=Fn37997(m,F)
a=m.M
G=aB+F+1
aC=int32(*_u8(a,uint32(G)))
if aC!=0{F=G
goto K
}
al=G
goto v
I:an=int32(*_u8(a,uint32(H+2)))
if 128<uint32(an){goto L
}
J=I+an*-5+322
M:aE=int32(*_u8(a,uint32(J)))
ao=J
K=aE
goto J
L:J=H+3
goto M
y:return L
z:return L
A:return-1
}
func Fn37868(m*base.Module,l0 float64)float64{c:=m.M
var a,B,l,n,C,b,p,D,e,E,F,G,h,H,I,q float64
var J,K,L,r,d,N,O,ae,af,ag,P,Q,R,ah,ai,i float64
var s,aj,ak,al,am,an,t,S,u,T,j,U,V,W,X,Y float64
var f,ao,Z,aa float64
var v,w,x,y,ap,z int64
var o,ab,A,g,k,ac,ad int32
a=base.F64_abs(l0)
v=base.I64_reinterpret_f64(a)
if uint64(v)<=4604418530035630079{goto g
}
if uint64(v)<=4649454526309335039{goto h
}
ao=Fn37872(m,base.F64_add(a,float64(-1416.0996898839683)))
c=m.M
Z=float64(2.247116418577895e+307)
aa=base.F64_mul(base.F64_mul(ao,Z),Z)
i:return aa
g:if uint64(v)<4490088828488384512{aa=float64(1)
goto i
}
w=base.I64_reinterpret_f64(a)
o=base.I32_wrap_i64(int64(uint64(w)>>32))&2147483647
if 1078159482<=uint32(o){goto j
}
if uint32(o)<1071001155{goto k
}
if 1072734897<uint32(o){goto c
}
if 0<=w{goto l
}
A= -1
l=float64(-1.9082149292705877e-10)
n=base.F64_add(a,float64(0.6931471803691238))
d:C=base.F64_sub(n,l)
b=C
g=A
p=base.F64_sub(base.F64_sub(n,C),l)
m:D=base.F64_mul(b,float64(0.5))
e=base.F64_mul(b,D)
E=base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(-2.0109921818362437e-07)),float64(4.008217827329362e-06))),float64(-7.93650757867488e-05))),float64(0.0015873015872548146))),float64(-0.03333333333333313))),float64(1))
F=base.F64_sub(float64(3),base.F64_mul(E,D))
G=base.F64_mul(e,base.F64_div(base.F64_sub(E,F),base.F64_sub(float64(6),base.F64_mul(b,F))))
if g==0{goto n
}
h=base.F64_sub(base.F64_sub(base.F64_mul(b,base.F64_sub(G,p)),p),e)
switch g+1{case 0:goto o
default:case 2:goto p
}
I=base.F64_reinterpret_i64(base.I64_extend_i32_u(g+1023)<<52)
if 57<=uint32(g){goto q
}
K=base.F64_reinterpret_i64(base.I64_extend_i32_u(g^1023)<<52)
if uint32(g)<=19{goto r
}
L=base.F64_add(base.F64_sub(b,base.F64_add(h,K)),float64(1))
s:r=base.F64_mul(L,I)
e:d=r
a:N=float64(1)
O=base.F64_add(d,N)
return base.F64_add(base.F64_div(base.F64_mul(d,d),base.F64_add(O,O)),N)
k:if uint32(o)<1016070144{r=a
goto e
}
b=a
g=0
p=float64(0)
goto m
c:ab=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a,float64(1.4426950408889634)),base.F64_copysign(float64(0.5),a)))
B=base.F64_convert_i32_s(ab)
A=ab
l=base.F64_mul(B,float64(1.9082149292705877e-10))
n=base.F64_add(a,base.F64_mul(B,float64(-0.6931471803691238)))
goto d
j:if base.F64_ne(a,a)!=0{r=a
goto e
}
if w<0{goto t
}
if base.F64_gt(a,float64(709.782712893384))==0{goto c
}
d=base.F64_mul(a,float64(8.98846567431158e+307))
goto a
t:d=float64(-1)
goto a
l:A=1
l=float64(1.9082149292705877e-10)
n=base.F64_add(a,float64(-0.6931471803691238))
goto d
n:d=base.F64_sub(b,base.F64_sub(base.F64_mul(b,G),e))
goto a
p:if base.F64_lt(b,float64(-0.25))!=0{goto u
}
H=base.F64_sub(b,h)
d=base.F64_add(base.F64_add(H,H),float64(1))
goto a
o:d=base.F64_add(base.F64_mul(base.F64_sub(b,h),float64(0.5)),float64(-0.5))
goto a
u:d=base.F64_mul(base.F64_sub(h,base.F64_add(b,float64(0.5))),float64(-2))
goto a
q:q=base.F64_add(base.F64_sub(b,h),float64(1))
if g==1024{goto v
}
J=base.F64_mul(q,I)
w:d=base.F64_add(J,float64(-1))
goto a
v:J=base.F64_mul(base.F64_add(q,q),float64(8.98846567431158e+307))
goto w
r:L=base.F64_add(base.F64_sub(float64(1),K),base.F64_sub(b,h))
goto s
h:x=base.I64_reinterpret_f64(a)
k=base.I32_wrap_i64(int64(uint64(x)>>52))&2047
if uint32(k-969)<63{goto x
}
if uint32(k)<969{goto y
}
if uint32(k)<1033{ac=0
goto f
}
if x== -4503599627370496{goto z
}
if k==2047{goto A
}
if x<0{goto B
}
af=Fn37871(m,0)
c=m.M
f=af
b:return base.F64_mul(base.F64_add(f,base.F64_div(float64(1),f)),float64(0.5))
f:ag= *(*float64)(unsafe.Add(c,_consts[194]))
P= *(*float64)(unsafe.Add(c,_consts[195]))
Q=base.F64_add(base.F64_mul(a,ag),P)
R=base.F64_sub(Q,P)
ah= *(*float64)(unsafe.Add(c,_consts[196]))
ai= *(*float64)(unsafe.Add(c,_consts[197]))
i=base.F64_add(base.F64_mul(R,ah),base.F64_add(base.F64_mul(R,ai),a))
s=base.F64_mul(i,i)
aj= *(*float64)(unsafe.Add(c,_consts[198]))
ak= *(*float64)(unsafe.Add(c,_consts[199]))
al= *(*float64)(unsafe.Add(c,_consts[200]))
am= *(*float64)(unsafe.Add(c,_consts[201]))
y=base.I64_reinterpret_f64(Q)
ad=base.I32_wrap_i64(y)<<4&2032
an= *(*float64)(unsafe.Add(c,uint32(ad)+uint32(_consts[202])))
t=base.F64_add(base.F64_mul(base.F64_mul(s,s),base.F64_add(base.F64_mul(i,aj),ak)),base.F64_add(base.F64_mul(s,base.F64_add(base.F64_mul(i,al),am)),base.F64_add(an,i)))
ap= *(*int64)(unsafe.Add(c,uint32(ad)+uint32(_consts[203])))
z=ap+y<<45
if ac==0{goto C
}
Y=base.F64_reinterpret_i64(z)
f=base.F64_add(base.F64_mul(Y,t),Y)
goto b
x:ac=k
goto f
y:f=float64(1)
goto b
z:f=float64(0)
goto b
A:f=base.F64_add(a,float64(1))
goto b
B:ae=Fn37870(m,0)
c=m.M
f=ae
goto b
C:if y&2147483648==0{goto D
}
u=base.F64_reinterpret_i64(z+4602678819172646912)
T=base.F64_mul(u,t)
j=base.F64_add(T,u)
if base.F64_lt(j,float64(1))!=0{goto E
}
W=j
F:X=base.F64_mul(W,float64(2.2250738585072014e-308))
G:f=X
goto b
D:S=base.F64_reinterpret_i64(z-4544132024016830464)
X=base.F64_mul(base.F64_add(base.F64_mul(S,t),S),float64(5.486124068793689e+303))
goto G
E:U=float64(1)
V=base.F64_add(j,U)
W=base.F64_add(base.F64_add(V,base.F64_add(base.F64_add(T,base.F64_sub(u,j)),base.F64_add(j,base.F64_sub(U,V)))),float64(-1))
goto F
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
