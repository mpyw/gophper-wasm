//go:build !arm64 && !amd64

package p259
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p258"
"math"
"unsafe"
)
func Fn154(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,i,f,j,k,l,n,o,p,q,b,c,r,s,t,g int32
var u,v,w,x,h,y,e int32
var z,A,B,C,D,E,F,G int64
d=0
i=m.G0
f=i-16
m.G0=f
j= *_i32(a,uint32(l1)+16)
switch j-3{case 0:goto e
default:b=d
case 2:goto f
case 4:goto g
case 5:goto h
case 8:goto i
case 13:goto j
case 15:goto k
}
a:c=b
b:if c==0{goto l
}
t=int32(*_u8(a,uint32(l0-8)))
if t==0{goto m
}
if l2==2{e=1
goto c
}
g=Fn158(m,l0,l1,3,l3,f)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
if l2==1{goto n
}
x=int32(*_u8(a,uint32(g)+8))
h=base.B2i32(x!=1)
o:Fn13803(m,g)
a=m.M
y=m.ExcPending
if y!=0{goto d
}
e=h
c:m.G0=f+16
return e
j:F= *_i64(a,uint32(l1)+20)
G= *_i64(a,uint32(l1+28))
b=base.B2i32(F^6874010861743337065|(G^7310575178854198885)==0)
goto a
k:C= *_i64(a,uint32(l1)+20)
D= *_i64(a,uint32(l1+28))
E=int64(*_u16(a,uint32(l1+36)))
c=base.B2i32(C^6874010861743337065|(D^7017839073089909875)|(E^25972)==0)
goto b
i:A= *_i64(a,uint32(l1)+20)
B= *_i64(a,uint32(l1+23))
if A^7954890152741135730|(B^8315161612809040501)!=0{b=d
goto a
}
c=1
goto b
h:z= *_i64(a,uint32(l1)+20)
if z!=7809653462537629289{b=d
goto a
}
c=1
goto b
e:p=int32(*_u16(a,uint32(l1)+20))
q=int32(*_u8(a,uint32(l1+22)))
if p^28261|(q^100)!=0{b=d
goto a
}
c=1
goto b
g:n= *_i32(a,uint32(l1)+20)
o= *_i32(a,uint32(l1+23))
if n^1920103779|(o^1953391986)!=0{b=d
goto a
}
c=1
goto b
f:k= *_i32(a,uint32(l1)+20)
l=int32(*_u8(a,uint32(l1+24)))
if k^1918989427|(l^116)!=0{b=d
goto a
}
c=1
goto b
l:r=Fn13588(m,l0,l1,l2,l3)
a=m.M
s=m.ExcPending
if s==0{e=r
goto c
}
d:return 0
m:e=base.B2i32(l2==2)
goto c
n:v=Fn13668(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto d
}
h=v
goto o
}
func Fn156(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,d,g,h,b,i,j,k,l,n,o,e,p,q,r,c int32
f=m.G0
d=f-16
m.G0=d
if l1!=0{goto c
}
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(g)+268)
if h==0{goto c
}
*_i32(a,uint32(d)+12)=0
b=Fn13543(m,l0,d+12)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if b==0{c=b
goto a
}
j= *_i32(a,uint32(d)+12)
if j!=0{c=b
goto a
}
k=int32(*_u8(a,uint32(b)+4))
if k&64!=0{c=b
goto a
}
l= *_i32(a,uint32(b))
*_i32(a,uint32(b))=l+1
c=b
a:m.G0=d+16
return c
c:n=Fn13540(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
e=Fn13279(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q=int32(*_u8(a,uint32(l0-8)))
if q!=1{c=e
goto a
}
Fn290(m,l0-32,e)
a=m.M
r=m.ExcPending
if r==0{c=e
goto a
}
b:return 0
}
func Fn254(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,b,h,i,j,d,k,l,n,e,f,o,p,q,r int32
g=m.G0
c=16
b=g-c
m.G0=b
h= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+24))
j= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=b+12
if i==8{goto c
}
d=0
d:k=Fn11539(m,h,d,9242667,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(n))
f=e-24
o=int32(*_u8(a,uint32(f)))
if o==0{goto e
}
Fn252(m,f,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e:p= *_i32(a,uint32(e)+16)
Fn195(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn279(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,d,e,f,b,c,j,g,k int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[1]))
if d!=0{goto b
}
e=10236884
c:f= *_i32(a,uint32(e))
b=Fn37997(m,f)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if b!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
k=0
*_u8(a,uint32(b+g))=uint8(k)
return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
d:return
b:e=d
goto c
e:base.MemoryCopy(m,g,f,b)
goto f
}
func Fn287(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,k,c,l,d,e,n,f,g,h,i,o,p,q,r,s int32
var t,u,v,j,w int32
_=r
b=1
k= *_i32(a,uint32(l0)+28)
if k!=b{goto c
}
e=l0+48
n=int32(*_u8(a,uint32(l0)+56))
if n==7{goto d
}
f=6
g=e
h=9
i=1
e:Fn11503(m,h,i,0,f,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
d:p= *_i32(a,uint32(e))
q= *(*int32)(unsafe.Add(a,_consts[2]))
r=Fn11547(m,l1,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1))
u=Fn288(m,t-32,p)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto f
}
b:return
c:c=1
Fn11502(m,c,c)
a=m.M
l=m.ExcPending
if l==0{d=0
f=d
g=0
h=b
i=d
goto e
}
a:return
f:j=0
Fn13876(m,j,8522407,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn348(m*base.Module,l0 int32){b:=m.M
var g,a,c,e,h,i,j,d,f int32
g= *(*int32)(unsafe.Add(b,uint32(l0)))
a=g
c:c=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if uint32(c)<=193{goto d
}
if c!=194{goto e
}
j=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if j!=160{goto a
}
d=2
b:f=a+d
*(*int32)(unsafe.Add(b,uint32(l0)))=f
a=f
goto c
f:return
a:goto f
d:e=1
if c==9{d=e
goto b
}
if c==32{d=e
goto b
}
goto a
e:if c!=226{goto a
}
h=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if h!=128{goto a
}
i=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if i!=175{goto a
}
d=3
goto b
}
func Fn552(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,d,q,b,c,r,s,t,u,v,w,x,y,h,e int32
var f,i,z,A,j,B,C,g,k,D,l,E,F,n,G int32
o= *_i32(a,uint32(l0)+28)
if o!=0{goto c
}
d=Fn11462(m,656)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d==0{goto d
}
b=0
c=d
e:r= *_i32(a,uint32(b)+uint32(_consts[3]))
*_i32(a,uint32(c+28))=r
s= *_i32(a,uint32(b)+uint32(_consts[4]))
*_i32(a,uint32(c+24))=s
t= *_i32(a,uint32(b)+uint32(_consts[5]))
*_i32(a,uint32(c+20))=t
u= *_i32(a,uint32(b)+uint32(_consts[6]))
*_i32(a,uint32(c+16))=u
v= *_i32(a,uint32(b)+uint32(_consts[7]))
*_i32(a,uint32(c+12))=v
w= *_i32(a,uint32(b)+uint32(_consts[8]))
*_i32(a,uint32(c+8))=w
x= *_i32(a,uint32(b)+uint32(_consts[9]))
*_i32(a,uint32(c+4))=x
y= *_i32(a,uint32(b)+uint32(_consts[10]))
*_i32(a,uint32(c))=y
h=b- -64
if 1280!=h{b=h
c=c+32
goto e
}
e=24149824
f=d+640
i=2
f:z= *_i32(a,uint32(e))
*_i32(a,uint32(f))=z
A= *_i32(a,uint32(e+12))
*_i32(a,uint32(f+4))=A
j=i-1
if j!=0{e=e+16
f=f+8
i=j
goto f
}
d:B=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=B
g=d
k=82
g:D= *_i32(a,uint32(g))
l=Fn19057(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l!=0{goto h
}
b:n=k-1
if n!=0{g=g+8
k=n
goto g
}
Fn11415(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
c:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{return
}
a:return
h:Fn11571(m,l1,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
goto b
}
func Fn664(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,i,c,j,k,d,l int32
var n int64
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
if l1==0{goto c
}
h= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(l1))
c=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,h)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
if c!=0{goto e
}
d=0
a:l=m.G0
m.G0=l+32
return d
b:base.Wasm_trap_unreachable()
for{}
e:k= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(c)+8)=k
n= *_i64(a,uint32(l1))
*_i64(a,uint32(c))=n
d=c
goto a
f: *_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=332
*_i32(a,uint32(b))=333
d=b
goto a
c:b=Fn38022(m,l0)
a=m.M
if b!=0{goto f
}
d=0
goto a
d:return 0
}
func Fn768(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,h,i,j,k,c,l,d,n,o,p,e int32
f=0
g=m.G0
b=g-16
m.G0=b
*_u8(a,uint32(b)+15)=uint8(f)
h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
j=Fn11538(m,i,9136266,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:c=h-71
l=int32(*_u8(a,uint32(c)))
if l!=0{goto d
}
d=2
e: *_i32(a,uint32(l1)+8)=d
n=int32(*_u8(a,uint32(b)+15))
if n!=0{goto f
}
Fn10898(m,9399073,8192,9045124,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+15))
e=p
g: *_u8(a,uint32(c))=uint8(e)
goto c
d:d=3
goto e
f:e=1
goto g
}
func Fn868(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var j,b,p,q,r,s,k,t,e,u,v,c,w,x,f,l int32
var g,d,n,y,h,z,i int32
var o,A int64
j= -1
if l1==0{i=j
goto b
}
b= *_i32(a,uint32(l1)+8)
if b==0{i=j
goto b
}
p=int32(*_u8(a,uint32(b)+77))
if p==1{goto e
}
e= -2
if b==0{d=e
goto a
}
u= *_i32(a,uint32(b)+32)
if u==0{d=e
goto a
}
v= *_i32(a,uint32(b)+36)
if v==0{d=e
goto a
}
c= *_i32(a,uint32(b)+28)
if c==0{d=e
goto a
}
w= *_i32(a,uint32(c))
if w!=b{d=e
goto a
}
x= *_i32(a,uint32(c)+4)
if 31<uint32(x-16180){d=e
goto a
}
f=0
*_i32(a,uint32(c)+52)=f
o=0
*_i64(a,uint32(c)+44)=o
*_i32(a,uint32(c)+32)=f
*_i32(a,uint32(b)+44)=f
*_i64(a,uint32(b)+20)=o
*_i32(a,uint32(b)+8)=f
l= *_i32(a,uint32(c)+12)
if l!=0{goto f
}
g: *_i64(a,uint32(c)+60)=0
*_i32(a,uint32(c)+36)=0
*_i32(a,uint32(c)+24)=32768
*_i64(a,uint32(c)+16)= -4294967296
*_i64(a,uint32(c)+4)=16180
*_i64(a,uint32(c)+uint32(_consts[11]))= -4294967295
g=c+1332
*_i32(a,uint32(c)+112)=g
*_i32(a,uint32(c)+84)=g
*_i32(a,uint32(c)+80)=g
d=f
a:if d==0{goto c
}
n=0
Fn10898(m,n,2,8891942,n)
a=m.M
y=m.ExcPending
if y!=0{goto d
}
return-1
b:return i
c:h=0
*_i32(a,uint32(b)+4)=h
*_u8(a,uint32(b)+77)=uint8(h)
z= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b))=z
A= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+12)=A
i=h
goto b
e:q= *_i32(a,uint32(b)+72)
r=Fn15006(m,b,q)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
if r==0{goto c
}
k=0
Fn10898(m,k,2,8891988,k)
a=m.M
t=m.ExcPending
if t==0{return-1
}
d:return 0
f: *_i32(a,uint32(b)+48)=l&1
goto g
}
func Fn897(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,b,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t int32
*(*int64)(unsafe.Add(a,_consts[12]))=0
d=int32(*(*uint8)(unsafe.Add(a,_consts[13])))
if d==1{goto d
}
e:return 0
d:c= *(*int32)(unsafe.Add(a,_consts[14]))
if c!=0{goto f
}
g:g= *(*int32)(unsafe.Add(a,_consts[16]))
if g!=0{goto b
}
h=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
if h&1==0{goto b
}
Fn932(m,11)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn932(m,6)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn932(m,8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn932(m,4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn932(m,7)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn932(m,6)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn932(m,3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn932(m,31)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn932(m,5)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn932(m,24)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn932(m,25)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:goto e
f:b= *(*int32)(unsafe.Add(a,_consts[15]))
if b==0{goto c
}
e= *_i32(a,uint32(b)+12)
if e!=0{goto c
}
f=Fn874(m,c)
a=m.M
*_i32(a,uint32(b)+12)=f
c:goto g
a:return 0
}
func Fn984(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,c,b,q,i,d,e,f,j,k,l,g,n,h,r,s int32
var t,u,o,v,w,x int32
p= *(*int32)(unsafe.Add(a,_consts[18]))
c= *_i32(a,uint32(p)+92)
if l1==c{goto a
}
b= *_i32(a,uint32(l1)+16)
q= *_i32(a,uint32(c)+16)
if b==q{goto e
}
f:if b!=5{goto b
}
r= *_i32(a,uint32(l1)+20)
s=int32(*_u8(a,uint32(l1+24)))
if r^1818321779|(s^101)!=0{goto b
}
a:t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(t)+4)
o=20
Fn12053(m,u+o,l1+o)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
return 28089064
b:w=Fn13558(m,l0,l1,l2,l3)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
return w
e:i=20
d=0
if b==d{h=d
goto d
}
e=l1+i
f=c+i
j=b
g:k=int32(*_u8(a,uint32(e)))
l=int32(*_u8(a,uint32(f)))
if k==l{goto h
}
h=k-l
d:if h==0{goto a
}
goto f
h:g=1
n=j-g
if n!=0{e=e+g
f=f+g
j=n
goto g
}
h=d
goto d
c:return 0
}
func Fn1024(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var R,S,T,U,V,W,d,X,Y,e,Z,l,aa,p,h,n int32
var ab,q,ac,ad,r,i,s,ae,f,g,t,af,o,u,v,ag int32
var w,ah,x,y,z,j,A,k,B,C,D,E,F,G,b,c int32
var H,I,J,K,L,N,O,P int32
var Q,ai,aj,ak,al,am,an,ao,ap,aq,ar int64
R= *_i32(a,uint32(l0)+28)
if R!=0{goto d
}
T= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(T-8))
V=Fn1041(m,U,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[19]))
X= *_i32(a,uint32(d)+24)
Y= *_i32(a,uint32(d)+16)
e=Fn11462(m,(X-int32(uint32(Y^-1)>>30)&1)<<4- -64)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Q=0
*_i64(a,uint32(e)+8)=Q
*_i64(a,uint32(e))=Q
l=e+16
Fn13598(m,l,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
p=0
*_i32(a,uint32(l)+24)=p
h= *_i32(a,uint32(d)+24)
if h==p{goto b
}
n=e+48
ab=int32(*_u8(a,uint32(d)+19))
if ab&2==0{goto c
}
q= *_i32(a,uint32(d)+216)
if q==0{goto c
}
ac= *(*int32)(unsafe.Add(a,_consts[20]))
ad= *_i32(a,uint32(ac+q))
r=ad
e:i= *_i32(a,uint32(r))
s=i+h<<4
ae=int32(*_u8(a,uint32(d)))
if ae!=1{goto f
}
z=h&3
if z!=0{goto g
}
F=n
G=i
h:if uint32((h-1)&268435455)<3{goto b
}
b=F
c=G
i:ak= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ak
al= *_i64(a,uint32(c))
*_i64(a,uint32(b))=al
H=24
am= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=am
I=16
an= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=an
J=40
ao= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ao
K=32
ap= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ap
L=48
aq= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aq
N=56
ar= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ar
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto i
}
b: *_i32(a,uint32(e)+4)=0
*_i32(a,uint32(e)+8)=V
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=l
return
d:Fn11501(m)
a=m.M
S=m.ExcPending
if S==0{return
}
a:return
c:r=d+32
goto e
f:f=n
g=i
j:t=4
af= *_i32(a,uint32(g+t))
o= *_i32(a,uint32(g))
u=8
v= *_i32(a,uint32(g+u))
*_i32(a,uint32(f+u))=v
*_i32(a,uint32(f+t))=af
*_i32(a,uint32(f))=o
if v&65280!=0{goto k
}
l:w=12
ah= *_i32(a,uint32(g+w))
*_i32(a,uint32(f+w))=ah
x=16
y=g+x
if y!=s{f=f+x
g=y
goto j
}
goto b
k:ag= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ag+1
goto l
g:j=n
A=z
k=i
m:ai= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=ai
aj= *_i64(a,uint32(k))
*_i64(a,uint32(j))=aj
B=16
C=j+B
D=k+B
E=A-1
if E!=0{j=C
A=E
k=D
goto m
}
F=C
G=D
goto h
}
func Fn1086(m*base.Module,l0 int32){a:=m.M
var b,e,f,g,c,h,i,d,j,k,l,n int32
_=f
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto b
}
e=int32(*_u8(a,uint32(b)+66))
if e==1{goto c
}
d:c= *_i32(a,uint32(b)+48)
h=int32(*_u8(a,uint32(b)+64))
if h==1{goto e
}
Fn11415(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
f:d= *_i32(a,uint32(b)+52)
j=int32(*_u8(a,uint32(b)+64))
if j==1{goto g
}
Fn11415(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
h:l=int32(*_u8(a,uint32(b)+64))
if l==1{goto i
}
Fn11415(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:return
c:f=Fn15065(m,b)
a=m.M
g=m.ExcPending
if g==0{goto d
}
a:return
e:Fn38023(m,c)
a=m.M
goto f
g:Fn38023(m,d)
a=m.M
goto h
i:Fn38023(m,b)
a=m.M
return
}
func Fn1253(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,i,a,j,d,k,l,e,n,o,p,f,q,g,h int32
c=0
i=m.G0
a=i-16
m.G0=a
j= *(*int32)(unsafe.Add(b,uint32(l0)))
*(*uint8)(unsafe.Add(b,uint32(a)+15))=uint8(c)
if l1==c{goto b
}
Fn1296(m,a+4,l1+20)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
n=Fn1301(m,j,a+4,e,e,a+15)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn1293(m,a+4)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
f= -1
q=int32(*(*uint8)(unsafe.Add(b,uint32(a)+15)))
if n==f{goto c
}
g=0-(q^1)
d:h=g
e:m.G0=a+16
return h
b:d=0
Fn10898(m,d,2,9068725,d)
b=m.M
k=m.ExcPending
if k==0{h=c
goto e
}
a:return 0
c:g=f
goto d
}
func Fn1255(m*base.Module,l0 int32)int32{a:=m.M
var d,g,h,i,j,e,k,b,c,l,f,n,o int32
d= *_i32(a,uint32(l0))
g= *_i32(a,uint32(d)+16)
if g!=0{goto b
}
h= *_i32(a,uint32(d)+20)
if h==0{return 0
}
b:i=Fn1300(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto c
}
e=Fn1297(m,d+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=Fn37997(m,e)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
if b!=0{goto d
}
e:n=0
*_u8(a,uint32(b+f))=uint8(n)
Fn11415(m,e)
a=m.M
o=m.ExcPending
if o==0{return c
}
a:return 0
c:return 0
d:base.MemoryCopy(m,f,e,b)
goto e
}
func Fn1292(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,b,C,D,i,E,j,F,G,d,c,e,k,l,n,H int32
var o,p,q,r,s,f,t,u,v,w,I,x,g,h,y,z int32
var J,K,L,N,A int32
var O int64
B=m.G0
b=B-32
m.G0=b
*_i64(a,uint32(l0))=0
O= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+8)=O
C=Fn1290(m,l1,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto d
}
e:m.G0=b+32
return
a:return
d:i=0
E= *_i32(a,uint32(l1)+8)
j=16
F=Fn11221(m,E,b+j,j,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto f
}
*_i32(a,uint32(l0))=0
A=i
g: *_i32(a,uint32(l0)+4)=A
goto e
f:d=b+16
b:c=d+1
e=int32(*_i8(a,uint32(d)))
k=e&255
if k==32{d=c
goto b
}
if 4294967290<uint32(e-14){d=c
goto b
}
l=1
switch k-43{case 0:n=l
goto c
default:case 2:goto h
}
o=c-1
p=e
q=l
i:r=0
s=p-48
if uint32(s)<=9{goto j
}
g=r
k:if q!=0{goto l
}
h=g
m:y=1
z=Fn11465(m,h,y,y)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0))=z
K= *_i32(a,uint32(l1)+8)
L=Fn11211(m,K,z,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
A=L
goto g
c:H=int32(*_i8(a,uint32(c)))
o=c
p=H
q=n
goto i
h:n=0
goto c
j:f=o+1
t=s
u=r
n:v=10
w=u*v-t
I=int32(*_i8(a,uint32(f)))
x=I-48
if uint32(x)<uint32(v){f=f+1
t=x
u=w
goto n
}
g=w
goto k
l:h=0-g
goto m
}
func Fn1312(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,n,f,o,p,q,c,d,g,r,e int32
var s,t int32
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=0
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8635180,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
f=Fn15388(m,0,l,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if f==0{goto e
}
q= *_i32(a,uint32(l0)+16)
c=q-16
d=0
if c==d{e=d
goto c
}
g= *_i32(a,uint32(c))
if g==0{e=d
goto c
}
r= *_i32(a,uint32(g))
e=r
c:if e!=0{goto f
}
d:Fn443(m,c,f,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+16
return
a:return
e:Fn1428(m,11,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
f:Fn448(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto d
goto d
}
func Fn1317(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,d,i,j,k,l,n,o,p int32
e=m.G0
b=e-32
m.G0=b
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+24
*_i32(a,uint32(b)+16)=b+28
g=Fn11538(m,f,8635180,b+16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c-16))
if d==0{goto c
}
l= *_i32(a,uint32(d))
n= *_i32(a,uint32(b)+28)
o= *_i32(a,uint32(b)+24)
Fn15445(m,l,n,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+32
return
a:return
c:i= *_i32(a,uint32(c)+16)
j= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b))=j
Fn13876(m,0,9202913,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn1419(m*base.Module,l0 int32,l1 int64)int32{b:=m.M
var d int64
var e,h,a,i,j,f,g,k,l,c int32
d=l1
e=0
h=m.G0
a=h-16
m.G0=a
if d<0{c=e
goto a
}
if 2147483648<=uint64(d){goto b
}
if l0==0{goto c
}
j= *(*int32)(unsafe.Add(b,uint32(l0)+8))
f=j
d:if f<=0{c=e
goto a
}
if uint64(base.I64_extend_i32_u(f))<=uint64(d){c=e
goto a
}
g=0
*(*int32)(unsafe.Add(b,uint32(a)+12))=g
*(*uint32)(unsafe.Add(b,uint32(a)+8))=uint32(d)
*(*int32)(unsafe.Add(b,uint32(a)+4))=g
Fn15180(m,l0,827,a+4)
b=m.M
k=m.ExcPending
if k!=0{goto e
}
l= *(*int32)(unsafe.Add(b,uint32(a)+12))
c=l
a:m.G0=a+16
return c
b: *(*int32)(unsafe.Add(b,uint32(a)))=2147483647
Fn13880(m,9102204,a)
b=m.M
i=m.ExcPending
if i==0{c=e
goto a
}
e:return 0
c:f= -1
goto d
}
func Fn1502(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,d,c,e,j,k,l,n,o,p,f,q,r int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto c
}
d= *_i32(a,uint32(l0)+16)
c=d-16
e= *_i32(a,uint32(c))
if e==0{goto d
}
n= *_i32(a,uint32(e))
o= *_i32(a,uint32(c)+4)
p= *_i32(a,uint32(o)+12)
f=Fn13254(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
Fn1503(m,p+8,f,n,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto b
}
a:return
d:j= *_i32(a,uint32(d)+16)
k= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b))=k
Fn13876(m,0,9202913,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn1747(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,b,j,k,c,l,n,e,o,p,q,r,s,t int32
var d int32
var f,u int64
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-16
m.G0=b
j=int32(*_u8(a,uint32(l1)+8))
if j==10{goto d
}
c=l1
e:l=Fn1766(m,c,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto f
}
f= *_i64(a,uint32(b)+8)
if f<0{d=0
goto b
}
u=Fn1564(m,l0-16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=base.B2i32(f<u)
b:m.G0=b+16
return d
c:base.Wasm_trap_unreachable()
for{}
d:k= *_i32(a,uint32(l1))
c=k+8
goto e
a:return 0
f:e= *_i32(a,uint32(l0-16))
o= *_i32(a,uint32(c))
p= *_i32(a,uint32(e)+52)
q= *_i32(a,uint32(p)+12)
r=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,e,o,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=r
goto b
}
func Fn1889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,i,v,e,j,w,b,k,x,y,z,A,B,l,n,C int32
var f,o,D,E,c,p,F,q,r,g,h,G,s,t,u,H int32
d= *_i32(a,uint32(l0)+32)
i= *_i32(a,uint32(l2)+4)
if i!=0{goto d
}
e:e= *_i32(a,uint32(l2-16))
if e==0{goto b
}
j= *_i32(a,uint32(e)+20)
if j==0{goto b
}
w= *_i32(a,uint32(e)+16)
b=w
k=j<<4
f:x=int32(*_u8(a,uint32(b+8)))
if x!=0{goto g
}
h:s=16
t=k-s
if t!=0{b=b+s
k=t
goto f
}
b:u=l2
i:Fn1735(m,l0,l1,u)
a=m.M
H=m.ExcPending
if H!=0{goto j
}
return
d:v= *_i32(a,uint32(i))
if v==d{goto b
}
goto e
g:y=m.G0
z=m.G4
if y-z<65536{goto k
}
A=m.G0
m.G0=A-32
B=int32(*_u8(a,uint32(b)+8))
switch B-7{case 0:goto l
case 1:goto m
default:g=0
}
c:h=g
n:G=m.G0
m.G0=G+32
if h!=0{u=h
goto i
}
goto h
k:base.Wasm_trap_unreachable()
for{}
a:g=0
goto c
l:f= *_i32(a,uint32(b))
o= *_i32(a,uint32(f)+20)
if o==0{goto a
}
D= *_i32(a,uint32(f)+8)
E= *_i32(a,uint32(f)+16)
c=E
p=o
o:F=int32(*_u8(a,uint32(c+8)))
if F!=0{goto p
}
q:r=p-1
if r!=0{c=c+(32-D<<2&16)
p=r
goto o
}
goto a
m:l= *_i32(a,uint32(b))
n= *_i32(a,uint32(l-12))
if n==0{goto a
}
C= *_i32(a,uint32(n))
if C!=d{goto a
}
h=l-16
goto n
p:q=Fn1880(m,c,d)
a=m.M
if q!=0{g=q
goto c
}
goto q
j:return
}
func Fn1975(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,c,d,e,b,l,n,o,p,q,f,r,g int32
_=o
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+12)
j=Fn13257(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=j
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+8)
if d!=0{goto d
}
b:return
a:return
d:e= *_i32(a,uint32(c))
b=e
e:l=int32(*_u8(a,uint32(b+8)))
if l==0{goto c
}
n= *_i32(a,uint32(l1))
o=Fn13301(m,n,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=int32(*_u8(a,uint32(b+9)))
if q==0{goto c
}
f= *_i32(a,uint32(b))
r= *_i32(a,uint32(f))
*_i32(a,uint32(f))=r+1
c:g=b+32
if uint32(g)<uint32(e+d<<5){b=g
goto e
}
goto b
goto b
}
func Fn2121(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,c,l,n,o,p,d,q,r,s int32
var e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=0
h= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=b+12
i=Fn11538(m,g,9242667,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:k= *_i32(a,uint32(l0)+16)
c=8
l= *_i32(a,uint32(k-c))
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-c))
d=Fn1968(m,l,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=0{goto d
}
e=1
e: *_i32(a,uint32(l1)+8)=e
goto c
d:r=Fn2014(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1))=r
e=776
goto e
}
func Fn2122(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,c,l,n,o,p,d,q,r,s int32
var e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=0
h= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=b+12
i=Fn11538(m,g,9242667,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:k= *_i32(a,uint32(l0)+16)
c=8
l= *_i32(a,uint32(k-c))
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-c))
d=Fn1969(m,l,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=0{goto d
}
e=1
e: *_i32(a,uint32(l1)+8)=e
goto c
d:r=Fn2014(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1))=r
e=776
goto e
}
func Fn2123(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,c,l,n,o,p,d,q,r,s int32
var e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=0
h= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=b+12
i=Fn11538(m,g,9242667,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:k= *_i32(a,uint32(l0)+16)
c=8
l= *_i32(a,uint32(k-c))
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-c))
d=Fn1970(m,l,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=0{goto d
}
e=1
e: *_i32(a,uint32(l1)+8)=e
goto c
d:r=Fn2014(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1))=r
e=776
goto e
}
func Fn2124(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,s,t,c,g,j,h,d,u,k,l,e,f,v,n int32
var o,b,w,x,i,y,p,z int32
q= *_i32(a,uint32(l0)+28)
if q!=0{goto e
}
s= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(s-8))
c= *_i32(a,uint32(t))
g=0
j= *_i32(a,uint32(c)+12)
if uint32(j)<=uint32(g){goto a
}
h= *_i32(a,uint32(c)+8)
if h!=j{goto f
}
g:u= *_i32(a,uint32(c))
b=u+0
b:if b==0{goto h
}
c:if b==0{goto d
}
i= *_i32(a,uint32(b))
y= *_i32(a,uint32(b)+4)
p= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=p
*_i32(a,uint32(l1)+4)=y
*_i32(a,uint32(l1))=i
if p&65280==0{goto d
}
z= *_i32(a,uint32(i))
*_i32(a,uint32(i))=z+1
d:return
e:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{return
}
i:return
a:b=0
goto b
j:if uint32(h)<=uint32(d){goto a
}
k= *_i32(a,uint32(c))
l=5
e=k+d<<(uint(l)%32)
f=d
k:v=int32(*_u8(a,uint32(e+8)))
if v!=0{goto l
}
n=f
m:o=e+32
if uint32(o)<uint32(k+h<<(uint(l)%32)){e=o
f=n
goto k
}
goto a
f:d= *_i32(a,uint32(c)+20)
if uint32(d)<=uint32(g){goto j
}
goto g
l:if g!=f{n=f+1
goto m
}
b=e
goto b
h:w= *(*int32)(unsafe.Add(a,_consts[22]))
Fn1920(m,w,8891695,0)
a=m.M
x=m.ExcPending
if x!=0{goto i
}
goto c
goto c
}
func Fn2128(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,c,l,n,o,p,d,q,r,s int32
var e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=0
h= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=b+12
i=Fn11538(m,g,9242667,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:k= *_i32(a,uint32(l0)+16)
c=8
l= *_i32(a,uint32(k-c))
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-c))
d=Fn1971(m,l,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=0{goto d
}
e=1
e: *_i32(a,uint32(l1)+8)=e
goto c
d:r=Fn2014(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1))=r
e=776
goto e
}
func Fn2149(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,c,l,n,o,p,d,q,r,s int32
var e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=0
h= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=b+12
i=Fn11538(m,g,9242667,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:k= *_i32(a,uint32(l0)+16)
c=8
l= *_i32(a,uint32(k-c))
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-c))
d=Fn1969(m,l,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=0{goto d
}
e=1
e: *_i32(a,uint32(l1)+8)=e
goto c
d:r=Fn1997(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1))=r
e=776
goto e
}
func Fn2153(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,c,l,n,o,p,d,q,r,s int32
var e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=0
h= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=b+12
i=Fn11538(m,g,9242667,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:k= *_i32(a,uint32(l0)+16)
c=8
l= *_i32(a,uint32(k-c))
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-c))
d=Fn1968(m,l,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=0{goto d
}
e=1
e: *_i32(a,uint32(l1)+8)=e
goto c
d:r=Fn1997(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1))=r
e=776
goto e
}
func Fn2172(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,c,l,n,o,p,d,q,r,s int32
var e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=0
h= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=b+12
i=Fn11538(m,g,9242667,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:k= *_i32(a,uint32(l0)+16)
c=8
l= *_i32(a,uint32(k-c))
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-c))
d=Fn1971(m,l,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=0{goto d
}
e=1
e: *_i32(a,uint32(l1)+8)=e
goto c
d:r=Fn1997(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1))=r
e=776
goto e
}
func Fn2174(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,c,l,n,o,p,d,q,r,s int32
var e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=0
h= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=b+12
i=Fn11538(m,g,9242667,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:k= *_i32(a,uint32(l0)+16)
c=8
l= *_i32(a,uint32(k-c))
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-c))
d=Fn1970(m,l,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=0{goto d
}
e=1
e: *_i32(a,uint32(l1)+8)=e
goto c
d:r=Fn1997(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1))=r
e=776
goto e
}
func Fn2182(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,c,j,k,d,l,n,e,o,p int32
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=0
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
h=Fn11538(m,g,8391991,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(j))
d=Fn13251(m,k,8418371,3)
a=m.M
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
e=Fn13251(m,n,8884994,5)
a=m.M
if d!=0{goto d
}
c:if e==0{goto b
}
Fn2005(m,c,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
a:return
d:Fn2004(m,c,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
goto c
}
func Fn2194(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,h,i,j,b,e,k,l,n,d,o,p,q,f,r int32
var s,t,u,v,w,x int32
var y,z,A,B,C,D,E,F int64
_=u
g=m.G0
c=g-16
m.G0=c
h= *_i32(a,uint32(l0)+28)
if h!=0{goto d
}
j= *_i32(a,uint32(l0)+16)
b=j-80
e= *_i32(a,uint32(b))
k= *_i32(a,uint32(e)+8)
l=Fn13257(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=l
d=Fn1983(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+76))
if p==1{goto e
}
f=1262
f:r= *_i32(a,uint32(d)+8)
if r!=0{goto b
}
c:Fn1985(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g:m.G0=c+16
return
d:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto g
}
a:return
e:y= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[24]))=y
z= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[25]))=z
A= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[26]))=A
B= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[27]))=B
C= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[28]))=C
D= *_i64(a,uint32(b)+8)
*(*int64)(unsafe.Add(a,_consts[29]))=D
E= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[30]))=E
F= *_i64(a,uint32(b)+64)
*(*int64)(unsafe.Add(a,_consts[31]))=F
q= *_i32(a,uint32(b)+72)
*(*int32)(unsafe.Add(a,_consts[32]))=q
f=1263
goto f
b:Fn1988(m,d,c,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1))
u=Fn13301(m,t,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(d)+8)
if w!=0{goto b
}
goto c
goto c
}
func Fn2204(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var g,a,c,d,h,i,j,k,e,l,f int32
g=m.G0
a=g-16
m.G0=a
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(l1)+16))
if c==0{goto a
}
d=l1+20
h=Fn13534(m,d,c,a+12,a+8)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
if h== -1{goto c
}
j= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn11415(m,j)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
a:if l1!=0{goto d
}
e=0
e: *(*int32)(unsafe.Add(b,uint32(l2+l3)))=e
f=0
f:m.G0=a+16
return f
c: *(*int32)(unsafe.Add(b,uint32(a)))=d
Fn10898(m,0,2,9571327,a)
b=m.M
l=m.ExcPending
if l==0{f= -1
goto f
}
b:return 0
d:e=l1+20
goto e
}
func Fn2234(m*base.Module,l0 int32){a:=m.M
var d,e,c,b,f,g,h,i,j,k int32
_=f
d=m.G0
e=m.G4
if d-e<65536{goto b
}
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+32)=5
*_i32(a,uint32(b)+36)=48
f=Fn11088(m,c+-15,15,9095303,c+-32)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn9005(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+20)=9066992
*_i32(a,uint32(b)+16)=8466483
Fn9007(m,2,c+-48)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b))=9114501
*_i32(a,uint32(b)+4)=c+ -15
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
m.G0=b- -64
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn2281(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a,e,f,i,o,g,j,k,h int32
var l,n int64
c=0
d=c
l=0
c:a=int32(*(*uint8)(unsafe.Add(b,uint32(l1+d))))
if uint32((a-65)&255)<=25{goto d
}
if a!=0{f=a
goto b
}
return 0
a:return h
e: *(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(n)
h=1
goto a
b:i=Fn37989(m,26961536,f)
b=m.M
o=int32(*(*uint8)(unsafe.Add(b,uint32(i))))
if o==f&255{goto f
}
g=0
g:if g==0{h=c
goto a
}
j=g-26961536
if j== -1{h=c
goto a
}
n=base.I64_extend_i32_u(j)|l<<4
k=d+1
if k!=2{d=k
l=n
goto c
}
goto e
d:if uint32(a-65)<26{goto h
}
e=a
i:if e&255!=0{f=e
goto b
}
return 0
h:e=a|32
goto i
f:g=i
goto g
}
func Fn2411(m*base.Module,l0 int32){a:=m.M
var b,c,g,h,i,j,e,k,d,l,n,o,p,f,q,r int32
_,_=k,q
b= *_i32(a,uint32(l0)+uint32(_consts[33]))
if b!=0{goto b
}
c:return
b:c= *_i32(a,uint32(b))
if c!= -1{goto d
}
e:d= *_i32(a,uint32(b)+4)
if d!= -1{goto f
}
g: *_i32(a,uint32(l0)+uint32(_consts[33]))=0
Fn11415(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
d:g= *_i32(a,uint32(b)+uint32(_consts[34]))
if g!=0{goto h
}
e=c
i:k=Fn14042(m,e)
a=m.M
goto e
h:h= *_i32(a,uint32(b)+uint32(_consts[35]))
Fn2412(m,c,h)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(b)+uint32(_consts[34]))=0
j= *_i32(a,uint32(b))
e=j
goto i
}
a:return
f:l= *_i32(a,uint32(b)+uint32(_consts[34]))
if l!=0{goto j
}
f=d
k:q=Fn14042(m,f)
a=m.M
goto g
j:n= *_i32(a,uint32(b)+uint32(_consts[35]))
Fn2412(m,d,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[34]))=0
p= *_i32(a,uint32(b)+4)
f=p
goto k
}
func Fn2586(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,i,j,k,l,c,b,n,o,p,q,r,s int32
var t,u,d int32
e=int32(*_u8(a,uint32(l0)+uint32(_consts[36])))
Fn2645(m,e,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+uint32(_consts[36]))
if g==0{goto c
}
d:j= *_i32(a,uint32(l0)+uint32(_consts[34]))
Fn2647(m,j,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+uint32(_consts[36]))
if l==0{goto e
}
b:return
a:return
c:h= *_i32(a,uint32(l0)+12)
Fn2646(m,h,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto d
e:c=0
f:b=l0+c
n=int32(*_u8(a,uint32(b+16)))
Fn2645(m,n,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b+1040)))
Fn2645(m,p,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(b+2064)))
Fn2645(m,r,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(b)+uint32(_consts[37])))
Fn2645(m,t,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=c+4
if d!=1024{c=d
goto f
}
goto b
goto b
}
func Fn2626(m*base.Module,l0 float64,l1 float64)float64{var b,a,c,e,d float64
b=float64(0)
if base.F64_lt(l0,b)!=0{a=base.F64_neg(l0)
}else{a=l0
}
if base.F64_lt(a,float64(1))!=0{c=base.F64_mul(a,a)
return base.F64_add(base.F64_sub(base.F64_mul(a,base.F64_mul(c,float64(0.5))),c),float64(0.6666666666666666))
}
if base.F64_lt(a,float64(2))!=0{e=Fn37887(m,base.F64_sub(float64(2),a),float64(3))
d=base.F64_div(e,float64(6))
}else{d=b
}
return d
}
func Fn2636(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,c,g,j,h,i,d,k,l,f int32
e=0
b= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(b)+16)
if c<e{f=e
goto a
}
g= *_i32(a,uint32(b)+8)
if g<=c{f=e
goto a
}
j= *_i32(a,uint32(b)+4)
h=j-c
if h<l2{goto b
}
i=l2
c:if g<c+i{goto d
}
d=i
e:if d<0{f=e
goto a
}
if d!=0{goto f
}
g:l= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=l+d
f=d
a:return f
b:if h<=0{f=e
goto a
}
i=h
goto c
d:d=g-c
goto e
f:k= *_i32(a,uint32(b))
base.MemoryCopy(m,l1,k+c,d)
goto g
}
func Fn2780(m*base.Module,l0 int32)int32{a:=m.M
var d,S,T,e,U,h,V,p,i,n,W,q,X,Y,r,j int32
var s,Z,f,g,t,aa,o,u,v,ab,w,ac,x,y,z,k int32
var A,l,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P,ad,ae,Q,af,ag,ah int32
var R,ai,aj,ak,al,am,an,ao,ap,aq,ar int64
d= *_i32(a,uint32(l0)+16)
S= *_i32(a,uint32(d)+24)
T= *_i32(a,uint32(d)+16)
e=Fn11462(m,(S-int32(uint32(T^-1)>>30)&1)<<4- -64)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
R=0
*_i64(a,uint32(e)+8)=R
*_i64(a,uint32(e))=R
h=e+16
Fn13598(m,h,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
p=0
*_i32(a,uint32(h)+24)=p
i= *_i32(a,uint32(d)+24)
if i==p{goto b
}
n=e+48
W=int32(*_u8(a,uint32(d)+19))
if W&2==0{goto c
}
q= *_i32(a,uint32(d)+216)
if q==0{goto c
}
X= *(*int32)(unsafe.Add(a,_consts[20]))
Y= *_i32(a,uint32(X+q))
r=Y
d:j= *_i32(a,uint32(r))
s=j+i<<4
Z=int32(*_u8(a,uint32(d)))
if Z!=1{goto e
}
z=i&3
if z!=0{goto f
}
F=n
G=j
g:if uint32((i-1)&268435455)<3{goto b
}
b=F
c=G
h:ak= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ak
al= *_i64(a,uint32(c))
*_i64(a,uint32(b))=al
H=24
am= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=am
I=16
an= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=an
J=40
ao= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ao
K=32
ap= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ap
L=48
aq= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aq
N=56
ar= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ar
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
b:Fn14160(m,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn13604(m,h,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Q=Fn31601(m,l0-16,e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if Q!=0{goto i
}
return h
a:return 0
c:r=d+32
goto d
e:f=n
g=j
j:t=4
aa= *_i32(a,uint32(g+t))
o= *_i32(a,uint32(g))
u=8
v= *_i32(a,uint32(g+u))
*_i32(a,uint32(f+u))=v
*_i32(a,uint32(f+t))=aa
*_i32(a,uint32(f))=o
if v&65280!=0{goto k
}
l:w=12
ac= *_i32(a,uint32(g+w))
*_i32(a,uint32(f+w))=ac
x=16
y=g+x
if y!=s{f=f+x
g=y
goto j
}
goto b
k:ab= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ab+1
goto l
f:k=n
A=z
l=j
m:ai= *_i64(a,uint32(l)+8)
*_i64(a,uint32(k)+8)=ai
aj= *_i64(a,uint32(l))
*_i64(a,uint32(k))=aj
B=16
C=k+B
D=l+B
E=A-1
if E!=0{k=C
A=E
l=D
goto m
}
F=C
G=D
goto g
n:Fn14149(m,9722699)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:if Q== -2{goto n
}
Fn14151(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn2954(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var S,g,A,B,d,T,U,b,h,i,o,p,q,C,D,r int32
var E,e,V,F,G,H,s,j,I,J,W,t,X,K,u,Y int32
var Z,c,k,l,v,w,x,L,N,y,O,f,aa,P,Q,R int32
var z,n,ab int32
S=m.G0
g=S-16
m.G0=g
A=3
B=l2<<(uint(A)%32)
d=int32(uint32(B)>>(uint(A)%32))
T= *_i32(a,uint32(l0)+208)
if T!=0{goto f
}
if d!=0{goto g
}
h:I=0
i:J=B&7
if J==0{goto a
}
if I!=0{goto a
}
W=int32(*_u8(a,uint32(l0)+216))
t=W<<(uint(J)%32)
X=int32(*_u8(a,uint32(l1+d)))
K=int32(int64(t)|int64(X))
if uint32(t)<=255{goto j
}
*_u8(a,uint32(g)+15)=uint8(K)
u=1
Y= *_i32(a,uint32(l0)+208)
if Y!=0{goto k
}
Z= *_i32(a,uint32(l0)+200)
c=int32(uint32(Z)>>3)
k=g+15
l=0
l:v=u-l
w= *_i32(a,uint32(l0)+204)
if w!=0{goto b
}
if uint32(v)<uint32(c){goto b
}
x=k
L=0-l
m:Fn2845(m,l0,x,0,c)
a=m.M
Fn2847(m,l0)
a=m.M
N=x+c
y=L-c
if uint32(c)<=uint32(u+y){x=N
L=y
goto m
}
z=N
n=0-y
c:if uint32(n)<uint32(u){k=z
l=n
goto l
}
k:ab=int32(uint32(t)>>8)
*_u8(a,uint32(l0)+216)=uint8(ab)
a:m.G0=g+16
return
f:I=1
goto i
g:U= *_i32(a,uint32(l0)+200)
b=int32(uint32(U)>>3)
h=l1
i=0
n:o=d-i
p= *_i32(a,uint32(l0)+204)
if p!=0{goto d
}
if uint32(o)<uint32(b){goto d
}
q=h
C=0-i
o:Fn2845(m,l0,q,0,b)
a=m.M
Fn2847(m,l0)
a=m.M
D=q+b
r=C-b
if uint32(b)<=uint32(d+r){q=D
C=r
goto o
}
s=D
j=0-r
e:if uint32(j)<uint32(d){h=s
i=j
goto n
}
goto h
d:E=b-p
if uint32(o)<uint32(E){goto p
}
e=E
q:Fn2845(m,l0,h,p,e)
a=m.M
V= *_i32(a,uint32(l0)+204)
F=V+e
*_i32(a,uint32(l0)+204)=F
G=h+e
H=i+e
if b!=F{s=G
j=H
goto e
}
Fn2847(m,l0)
a=m.M
*_i32(a,uint32(l0)+204)=0
s=G
j=H
goto e
p:e=o
goto q
j: *_u8(a,uint32(l0)+216)=uint8(K)
goto a
b:O=c-w
if uint32(v)<uint32(O){goto r
}
f=O
s:Fn2845(m,l0,k,w,f)
a=m.M
aa= *_i32(a,uint32(l0)+204)
P=aa+f
*_i32(a,uint32(l0)+204)=P
Q=k+f
R=l+f
if c!=P{z=Q
n=R
goto c
}
Fn2847(m,l0)
a=m.M
*_i32(a,uint32(l0)+204)=0
z=Q
n=R
goto c
r:f=v
goto s
}
func Fn3083(m*base.Module,l0 int32){a:=m.M
var d,i,j,c,e,b,f,k,g,l,h,n int32
d= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+4)
if i!=0{goto c
}
d:Fn11415(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
return
c:j= *_i32(a,uint32(l0))
c=d
e=0
e:b= *_i32(a,uint32(c))
if b==0{goto a
}
f= *_i32(a,uint32(b)+4)
if f&64!=0{goto a
}
k= *_i32(a,uint32(b))
g=k-1
*_i32(a,uint32(b))=g
if g!=0{goto a
}
if f&128!=0{goto f
}
Fn11415(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:h=e+1
if uint32(h)<=uint32(j){c=c+12
e=h
goto e
}
goto d
f:Fn38023(m,b)
a=m.M
goto a
b:return
}
func Fn3132(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,b,f,g,h,i,d,j,k,l,n int32
var o int64
c=0
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+28)
h=int32(*_u8(a,uint32(l0)+24))
i= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+12
if h==8{goto b
}
d=0
c:j=Fn11539(m,g,d,9242667,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
o=int64(*_i32(a,uint32(n-12)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=o
goto e
}
func Fn3150(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,b,e,j,k,l,n,c,d,o,p int32
_=g
f= *(*int32)(unsafe.Add(a,_consts[39]))
g=Fn11547(m,l1,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l1))
b=i-8
e=Fn11445(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b))=e
Fn13459(m,e)
a=m.M
k=m.ExcPending
if k==0{l= *_i32(a,uint32(b))
*_i32(a,uint32(l)+48)=l0
n= *_i32(a,uint32(b))
*_i32(a,uint32(n)+56)=13
c= *_i32(a,uint32(b))
*_i32(a,uint32(c)+112)=2320
*_i64(a,uint32(c)+72)=0
*_i32(a,uint32(c)+64)=21339216
d= *_i32(a,uint32(l1))
o= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+1
*_i32(a,uint32(c)+104)=776
*_i32(a,uint32(c)+96)=d
p= *_i32(a,uint32(b))
*_i32(a,uint32(p)+88)=0
return
}
a:return
}
func Fn3155(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,l,c,d,n,b,e,o,p,f,q,r int32
var s int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
Fn3096(m,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+28)
if k!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
d=c-16
Fn3096(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b= *_i32(a,uint32(c-8))
if b==0{goto e
}
p= *_i32(a,uint32(b)+64)
f= *_i32(a,uint32(p)+20)
if f!=0{goto f
}
Fn3102(m,d,16,9032104)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s=m.G0
m.G0=s+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:Fn11501(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
e:e=0
Fn13876(m,e,8641336,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
f:m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn3207(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,b,f,g,h,i,d,j,k,l,n int32
var o int64
c=0
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+28)
h=int32(*_u8(a,uint32(l0)+24))
i= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+12
if h==8{goto b
}
d=0
c:j=Fn11539(m,g,d,9242667,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
o=int64(*_i32(a,uint32(n-28)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=o
goto e
}
func Fn3313(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,b,f,g,h,i,d,j,k,l,n int32
var o int64
c=0
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+28)
h=int32(*_u8(a,uint32(l0)+24))
i= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+12
if h==8{goto b
}
d=0
c:j=Fn11539(m,g,d,9242667,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
o=int64(*_i32(a,uint32(n-12)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=o
goto e
}
func Fn3370(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,b,f,g,h,i,d,j,k,l,n int32
var o int64
c=0
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+28)
h=int32(*_u8(a,uint32(l0)+24))
i= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+12
if h==8{goto b
}
d=0
c:j=Fn11539(m,g,d,9242667,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
o=int64(*_i32(a,uint32(n-12)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=o
goto e
}
func Fn3395(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,b,f,g,h,i,d,j,k,l,n int32
var o int64
c=0
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+28)
h=int32(*_u8(a,uint32(l0)+24))
i= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+12
if h==8{goto b
}
d=0
c:j=Fn11539(m,g,d,9242667,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
o=int64(*_i32(a,uint32(n-12)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=o
goto e
}
func Fn3416(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,f,d,b,g,h,i,e,j,k,l,n int32
var o int64
c=0
f=m.G0
d=16
b=f-d
m.G0=b
g= *_i32(a,uint32(l0)+28)
h=int32(*_u8(a,uint32(l0)+24))
*_i32(a,uint32(b)+12)=c
i= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+12
if h==8{e=l0+d
}else{e=c
}
j=Fn11539(m,g,e,9242667,b)
a=m.M
k=m.ExcPending
if k!=0{return
}
if j!= -1{l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
o=int64(*_i32(a,uint32(n-28)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=o
}else{}
m.G0=b+16
return
}
func Fn3428(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,i,j,b,k,l,c,n,d int32
_,_=e,i
if l2!=0{goto b
}
g= *_i32(a,uint32(l1))
h= *_i32(a,uint32(g-32))
if h==0{goto c
}
b=Fn11445(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn13459(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c= *_i32(a,uint32(l1))
n= *_i32(a,uint32(c))
*_i32(a,uint32(c))=n+1
*_i32(a,uint32(b)+112)=2451
*_i64(a,uint32(b)+72)=0
*_i32(a,uint32(b)+64)=21351872
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=c
d=0
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+88)=d
return b
b:e=Fn11970(m,0,9029974,0)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:i=Fn11970(m,0,9036625,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn3499(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,b,f,g,h,i,d,j,k,l,n int32
var o int64
c=0
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+28)
h=int32(*_u8(a,uint32(l0)+24))
i= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+12
if h==8{goto b
}
d=0
c:j=Fn11539(m,g,d,9242667,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
o=int64(*_i32(a,uint32(n-12)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=o
goto e
}
func Fn3539(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,h,d,e,i,b,f,g,j,k,l,n,o,p,q,r int32
var s int64
if l1==0{goto b
}
d=int32(*_u8(a,uint32(l1)+8))
if d==10{goto c
}
b=l1
f=d
d:switch f&255-4{case 0:goto e
default:case 2:goto f
}
p= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(p)+4)
Fn13877(m,q,b,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
b:c=0
Fn13876(m,c,8522079,c)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
f:l= *_i32(a,uint32(b))
n=Fn3540(m,l0,l,0,l3,1,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return n
e:g=0
s= *_i64(a,uint32(b))
j=Fn3540(m,l0,g,s,l3,1,g)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return j
c:e= *_i32(a,uint32(l1))
i=int32(*_u8(a,uint32(e)+16))
b=e+8
f=i
goto d
}
func Fn3545(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,b,f,g,h,i,d,j,k,l,n int32
var o int64
c=0
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+28)
h=int32(*_u8(a,uint32(l0)+24))
i= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+12
if h==8{goto b
}
d=0
c:j=Fn11539(m,g,d,9242667,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto d
}
e:m.G0=b+16
return
a:return
b:d=l0+16
goto c
d:l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
o=int64(*_i32(a,uint32(n-12)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=o
goto e
}
func Fn3588(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,n,d,o,e,p,c,q,r,f,g,s,h,i,j,k int32
var t,l,u,v int32
b=0
Fn3096(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=1
o= *_i32(a,uint32(l0)+28)
if o!=d{goto c
}
c=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q==6{goto d
}
f=1
g=Fn11520(m,c,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g!=0{l=g
goto b
}
h=c
i=f
j=9
k=4
e:Fn11503(m,j,i,0,k,h)
a=m.M
t=m.ExcPending
if t==0{return
}
a:return
b:u=Fn34587(m,l+20)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(u)
return
c:e=1
Fn11502(m,e,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=b
i=b
j=d
k=0
goto e
d:r= *_i32(a,uint32(c))
l=r
goto b
}
func Fn3787(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,t,g,u,v,h,i,b,j,k,c,d,e,l,w int32
var n,f,o,x,p,q int32
r=int32(*_u8(a,uint32(l1+l2-1)))
s=int32(*_u8(a,uint32(r)+uint32(_consts[47])))
t=int32(*_u8(a,uint32(l1)))
g=int32(*_u8(a,uint32(t)+uint32(_consts[47])))
u= *_i32(a,uint32(l0)+8)
v=base.I32_rem_u_s(s*(g*g)+l2,u)
h=l0+v<<4+16
i= *_i32(a,uint32(h))
if i==0{goto a
}
b=h
j=i
b:k= *_i32(a,uint32(b)+8)
if l2==k{goto c
}
if uint32(l2)<uint32(k){goto a
}
d:x= *_i32(a,uint32(b)+12)
p=l0+x<<4
q= *_i32(a,uint32(p))
if q!=0{b=p
j=q
goto b
}
a:return 0
c:if l2==0{goto e
}
c=j
d=l1
e=l2-1
f:l=int32(*_u8(a,uint32(c)))
w=int32(*_u8(a,uint32(d)))
n=int32(*_u8(a,uint32(w)+uint32(_consts[47])))
if l!=n{goto g
}
f=1
if e!=0{c=c+f
d=d+f
e=e-f
goto f
}
g:o=base.B2i32(l==n)
h:if o==0{goto d
}
return b
e:o=1
goto h
}
func Fn3800(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,p,g,h,i,c,d,j,k,q,l,n,o,b int32
e=int32(*_u8(a,uint32(l0)))
f=int32(*_u8(a,uint32(e)+uint32(_consts[47])))
p=int32(*_u8(a,uint32(l1)))
g=int32(*_u8(a,uint32(p)+uint32(_consts[47])))
h=base.B2i32(f==g)
if e==0{b=h
goto a
}
if f!=g{b=h
goto a
}
i=1
c=l0+i
d=l1+i
b:j=int32(*_u8(a,uint32(c)))
k=int32(*_u8(a,uint32(j)+uint32(_consts[47])))
q=int32(*_u8(a,uint32(d)))
l=int32(*_u8(a,uint32(q)+uint32(_consts[47])))
n=base.B2i32(k==l)
if j==0{b=n
goto a
}
o=1
if k==l{c=c+o
d=d+o
goto b
}
b=n
a:return b
}
func Fn3809(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,j,k,b,l,c,d int32
e= *_i32(a,uint32(l0)+44)
f= *_i32(a,uint32(l0)+40)
if uint32(f)<=uint32(e){goto b
}
c=e
c: *_i32(a,uint32(c))=l1
*_i32(a,uint32(l0)+44)=c+4
d=0
a:return d
b:g= *_i32(a,uint32(l0)+36)
h=f-g
i=h>>2
if 4294966271<uint32(i){d=13
goto a
}
j=2
k=i+1024
b=Fn4328(m,g,k<<(uint(j)%32))
a=m.M
l=m.ExcPending
if l!=0{goto d
}
if b==0{d=j
goto a
}
*_i32(a,uint32(l0)+36)=b
*_i32(a,uint32(l0)+40)=b+k<<2
c=b+h
goto c
d:return 0
}
func Fn3875(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,d,f,b,j,g,h,k,i int32
e= *_i32(a,uint32(l0)+40)
c= *_i32(a,uint32(l0)+36)
if uint32(e-c)<=uint32(l2){goto a
}
h=c
b:if l2!=0{goto c
}
d:k= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=k+l2
return 0
e:i=2
*_i32(a,uint32(l0)+52)=i
return i
a:d= *_i32(a,uint32(l0)+32)
f=l2+(e-d)+1024
b=Fn4328(m,d,f)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
if b==0{goto e
}
*_i32(a,uint32(l0)+32)=b
*_i32(a,uint32(l0)+40)=b+f
g=b+(c-d)
*_i32(a,uint32(l0)+36)=g
h=g
goto b
f:return 0
c:base.MemoryCopy(m,h,l1,l2)
goto d
}
func Fn4126(m*base.Module,l0 int32)int32{a:=m.M
var g,b,h,f,d,i,c,j,k,l,n,o,e int32
_=l
g= *_i32(a,uint32(l0)+84)
b=Fn3780(m,g,96)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{e=0
goto b
}
*_i32(a,uint32(b)+44)=1
f= *_i32(a,uint32(l0)+16)
if l0==f{goto c
}
d=f
d: *_i32(a,uint32(b)+16)=d
i= *_i32(a,uint32(d)+84)
c=Fn3780(m,i,56)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c!=0{goto e
}
f: *_i32(a,uint32(b)+92)=c
if c==0{goto g
}
*_i32(a,uint32(c)+52)=b
*_i32(a,uint32(c)+12)=2
e=b
b:return e
a:return 0
c:d=l0
goto d
e: *_i32(a,uint32(c)+44)=11
k= *_i32(a,uint32(d)+16)
*_i32(a,uint32(c)+16)=k
goto f
g:l=Fn3928(m,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn3941(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
goto b
}
func Fn4258(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,d,h,i,j,k,l,n,o,p,e,c,f int32
if l1!=l2{goto b
}
f=l1
c:return f
b:b=l1
d:g=int32(*_u8(a,uint32(b)))
d=int32(*_u8(a,uint32(g)+uint32(_consts[48])))
if d==255{goto e
}
e= *_i32(a,uint32(l0)+112)
if uint32(e)<=1114111{goto f
}
g:c=b+1
if c!=l2{b=c
goto d
}
f=c
goto c
e:h= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=h
i=int32(*_u8(a,uint32(b)))
if i==59{goto h
}
l= *_i32(a,uint32(l0)+44)
Fn3912(m,l,b,28)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn4259(m,l0,b,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return o
h:j=Fn4259(m,l0,b+1,l2)
a=m.M
k=m.ExcPending
if k==0{return j
}
a:return 0
f: *_i32(a,uint32(l0)+112)=e*10+d
goto g
}
func Fn4261(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x int32
_=w
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+64)
if b==0{goto b
}
c=b-1
*_i32(a,uint32(l0)+64)=c
if c!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
e=Fn3743(m,d,1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+16)=e
g= *_i32(a,uint32(l0)+20)
h=Fn3743(m,g,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+20)=h
j= *_i32(a,uint32(l0)+24)
k=Fn3743(m,j,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+24)=k
n= *_i32(a,uint32(l0)+28)
o=Fn3743(m,n,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+28)=o
q= *_i32(a,uint32(l0)+36)
r=Fn3743(m,q,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+36)=r
t= *_i32(a,uint32(l0))
u=Fn4157(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0))=u
w=Fn4330(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:return 0
a:return 0
}
func Fn4279(m*base.Module,l0 int32)int32{a:=m.M
var f,b,n,c,g,d,e,h,o,i,p,j,k,l int32
f= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(f)+8)
if b==0{goto a
}
n= *_i32(a,uint32(f))
c=n+b<<2-4
g=b
c:d= *_i32(a,uint32(c))
e= *_i32(a,uint32(d)+4)
h=e-179
if 7<uint32(h){goto b
}
if int32(1)<<(uint(h)%32)&161==0{goto b
}
o= *_i32(a,uint32(d)+12)
if o==2{l=d
goto d
}
b:i=64
if 197<uint32(e){j=i
goto e
}
p= *_i32(a,uint32(e<<5)+uint32(_consts[49]))
j=base.B2i32(p&i!=0)
e:if j&1!=0{goto a
}
k=g-1
if k!=0{c=c-4
g=k
goto c
}
a:l=0
d:return l
}
func Fn4335(m*base.Module,l0 int32)int32{a:=m.M
var c,g,h,i,b,j,d,e,f int32
if l0==0{goto a
}
if l0!=0{goto b
}
f=3
c:return f
a:return 3
b:c=0
*_u8(a,uint32(l0)+32)=uint8(c)
*_i32(a,uint32(l0)+8)=c
g=3
*_u8(a,uint32(l0)+34)=uint8(g)
h= *(*int32)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(l0)+4)=h
i= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(l0))=i
b=Fn4327(m,32768)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
*_i32(a,uint32(l0)+12)=b
if b!=0{goto e
}
e=2
f:f=e
goto c
d:return 0
e: *_i32(a,uint32(l0)+36)=1024
d=0
*_u8(a,uint32(l0)+33)=uint8(d)
*_i32(a,uint32(l0)+24)=b
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+16)=b+32768
e=d
goto f
}
func Fn4623(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,c,i,j,k,l,n,d,o,p,q,r,e,s int32
var t,u,b,v int32
_=k
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
c= *_i32(a,uint32(l0)+28)
if c&15!=0{goto e
}
d=c
f:if d&16==0{goto a
}
o= *_i32(a,uint32(l0)+24)
p= *_i32(a,uint32(l0)+16)
q=m.T0[p].(func(*base.Module,int32,int32)int32)(m,15,o)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if 0<=q{goto a
}
b= -1
c:v=m.G0
m.G0=v+32
return b
d:base.Wasm_trap_unreachable()
for{}
a: *_i64(a,uint32(l0)+28)=0
e= *_i32(a,uint32(l0)+20)
if e==0{goto g
}
s= *_i32(a,uint32(l0)+24)
t=m.T0[e].(func(*base.Module,int32)int32)(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=t
goto c
e:i= *_i32(a,uint32(l0)+24)
j= *_i32(a,uint32(l0)+16)
k=m.T0[j].(func(*base.Module,int32,int32)int32)(m,-1,i)
a=m.M
l=m.ExcPending
if l==0{n= *_i32(a,uint32(l0)+28)
d=n
goto f
}
b:return 0
g:b=0
goto c
}
func Fn4766(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,g,b,l,c,h,n,i,d,o,p,e,j,f int32
k=l0
g= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(l1)+4)
if uint32(g)<uint32(b){goto b
}
c= -1
h= *_i32(a,uint32(l1)+12)
if uint32(h^c)<uint32(b){f=c
goto a
}
n= *_i32(a,uint32(l1))
i=b+h
d=Fn11479(m,n,1,i,0)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
if d==0{f=c
goto a
}
*_i32(a,uint32(l1)+4)=i
*_i32(a,uint32(l1))=d
p= *_i32(a,uint32(l1)+8)
e=p
j=d
d: *_i32(a,uint32(l1)+8)=e+1
*_u8(a,uint32(e+j))=uint8(k)
f=0
a:return f
b:l= *_i32(a,uint32(l1))
e=g
j=l
goto d
c:return 0
}
func Fn4772(m*base.Module,l0 int32){a:=m.M
var d,i,c,e,j,b,f,k,g,l,h,n,o,p,q,r int32
var s,t int32
d=0
i= *_i32(a,uint32(l0))
if i!=0{goto c
}
d:return
c:c=d
e=d
e:j= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(j+c))
f= *_i32(a,uint32(b)+4)
if f&64!=0{goto b
}
k= *_i32(a,uint32(b))
g=k-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
if f&128!=0{goto f
}
Fn11415(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:h=e+1
n= *_i32(a,uint32(l0))
if uint32(h)<uint32(n){c=c+4
e=h
goto e
}
o= *_i32(a,uint32(l0)+12)
Fn11415(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+4)
Fn11415(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+8)
Fn11415(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto d
f:Fn38023(m,b)
a=m.M
goto b
a:return
}
func Fn4831(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,c,d,e,l,f,n,b,o,p,g,q,r,h int32
var s int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
k= *_i32(a,uint32(l0)+16)
c=k-16
d= *_i32(a,uint32(c))
if d==0{goto c
}
if d!=0{}
f= *_i32(a,uint32(c))
if f==0{goto d
}
n= *_i32(a,uint32(f)+44)
b=n
e:if b==0{goto f
}
o=Fn13254(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=o
if b!=0{goto g
}
g=0
h:Fn11555(m,l1,8455570,4,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b!=0{goto i
}
h=0
j:Fn11550(m,l1,8468567,4,base.I64_extend_i32_u(h&65535))
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
c:e=0
Fn13876(m,e,9058008,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
d:b=0
goto e
f: *_i32(a,uint32(l1)+8)=2
return
g:g=b+16540
goto h
i:r=int32(*_u16(a,uint32(b)+16))
h=r
goto j
}
func Fn5031(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,d,b,c,h,e,i int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[52]))
if d!=0{goto b
}
*_i32(a,uint32(l1)+8)=1
return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
c:return
b:b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
i=0
*_u8(a,uint32(b+e))=uint8(i)
return
d:base.MemoryCopy(m,e,d,b)
goto e
}
func Fn5367(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,d,S,g,T,o,h,l,U,p,V,W,q,i,r int32
var X,e,f,s,Y,n,t,u,Z,v,aa,w,x,y,j,z int32
var k,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,ab,ac,ad,ae,af,ag,P,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,as int64
_,_=ac,af
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+56)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i64(a,uint32(d))=0
g=d+8
Fn13598(m,g,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
o=0
*_i32(a,uint32(g)+24)=o
h= *_i32(a,uint32(l0)+24)
if h==o{goto b
}
l=d+40
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto d
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto d
}
V= *(*int32)(unsafe.Add(a,_consts[20]))
W= *_i32(a,uint32(V+p))
q=W
e:i= *_i32(a,uint32(q))
r=i+h<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto f
}
y=h&3
if y!=0{goto g
}
E=l
F=i
h:if uint32((h-1)&268435455)<3{goto b
}
b=E
c=F
i:al= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=al
am= *_i64(a,uint32(c))
*_i64(a,uint32(b))=am
G=24
an= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=an
H=16
ao= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ao
I=40
ap= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ap
J=32
aq= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=aq
K=48
ar= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ar
L=56
as= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=as
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto i
}
b:ab= *_i32(a,uint32(d)+20)
if 1073741824<=uint32(ab){goto j
}
ae= *_i32(a,uint32(d)+32)
if ae!=0{goto c
}
af=Fn13538(m,g)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c:P=Fn11470(m,1,96)
a=m.M
ah=m.ExcPending
if ah==0{*_i32(a,uint32(d))=P
ai= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(P)+64)=ai
return g
}
a:return 0
d:q=l0+32
goto e
f:e=l
f=i
k:s=4
Y= *_i32(a,uint32(f+s))
n= *_i32(a,uint32(f))
t=8
u= *_i32(a,uint32(f+t))
*_i32(a,uint32(e+t))=u
*_i32(a,uint32(e+s))=Y
*_i32(a,uint32(e))=n
if u&65280!=0{goto l
}
m:v=12
aa= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=aa
w=16
x=f+w
if x!=r{e=e+w
f=x
goto k
}
goto b
l:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto m
g:j=l
z=y
k=i
n:aj= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=aj
ak= *_i64(a,uint32(k))
*_i64(a,uint32(j))=ak
A=16
B=j+A
C=k+A
D=z-1
if D!=0{j=B
z=D
k=C
goto n
}
E=B
F=C
goto h
j:ac=Fn13497(m,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto c
goto c
}
func Fn5446(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,c,j int32
var k,l,n int64
b=Fn11438(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+16)=17
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
e=0
*_u8(a,uint32(b)+37)=uint8(e)
k= *(*int64)(unsafe.Add(a,_consts[54]))
*_i64(a,uint32(b)+20)=k
l= *(*int64)(unsafe.Add(a,_consts[55]))
*_i64(a,uint32(b)+28)=l
f=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
*_u8(a,uint32(b)+36)=uint8(f)
n=Fn5444(m,l0,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=int32(*_u8(a,uint32(b)+4))
if h&64!=0{goto b
}
i= *_i32(a,uint32(b))
c=i-1
*_i32(a,uint32(b))=c
if c!=0{goto b
}
Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return base.B2i32(0<=n)
a:return 0
}
func Fn5758(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,i,j,d,k,l,n int32
var o int64
_=l
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
g=Fn11538(m,f,8784403,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g== -1{goto a
}
c= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(c)+20)
j= *_i32(a,uint32(i))
d= *_i32(a,uint32(c-j))
if d==0{goto c
}
o=int64(*_u32(a,uint32(d)+64))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=o
a:m.G0=b+16
return
b:return
c:k= *(*int32)(unsafe.Add(a,_consts[57]))
l=Fn11991(m,k,0,8520894,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
goto a
}
func Fn5876(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,j,b,d,k,l,n,c,o,p,q,g,r,h,s,t int32
var u,e,v,w int32
var i,x,y int64
_=o
f=0
j=m.G0
b=j-16
m.G0=b
d= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(d)+24)
l=int32(*_u8(a,uint32(k)+122))
if l&2==f{e=f
goto b
}
n=m.G0
c=n-16
m.G0=c
*_i64(a,uint32(c)+8)=0
i=1000000000
o=Fn37745(m,0,i,c+8)
a=m.M
x= *_i64(a,uint32(c)+8)
y=base.I64_div_u_s(x,i)
m.G0=c+16
p= *_i32(a,uint32(d)+24)
*_u32(a,uint32(p)+4)=uint32(y)
q= *_i32(a,uint32(d))
g=Fn5833(m,q,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h= *_i32(a,uint32(b)+12)
if h==0{e=g
goto b
}
*_i32(a,uint32(b))=h
Fn11193(m,l0,0,2,1,7,8635152,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+12)
Fn11415(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=g
b:v= *_i32(a,uint32(l0)+4)
Fn5831(m,v)
a=m.M
w=m.ExcPending
if w==0{m.G0=b+16
return e
}
a:return 0
}
func Fn6552(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,b,f,g,h,i,j,c,k,l,n,o,p int32
var d,q int64
_=o
e=m.G0
b=e-32
m.G0=b
d=0
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
f=Fn6499(m,l2,b+28)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c: *_i32(a,uint32(b)+16)=2
c= -1
d:k=int32(*_u16(a,uint32(l2)+148))
if k==0{goto e
}
n= *_i32(a,uint32(l3))
o=Fn13302(m,n,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f:m.G0=b+32
return c
a:return 0
b:h= *_i32(a,uint32(b)+28)
i=Fn6550(m,l2,b+8,h,l4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{c=0
goto d
}
goto c
e:l= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=l
q= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=q
goto f
}
func Fn6557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,l,n int32
var c,o,p int64
_,_=g,l
d=m.G0
b=d-32
m.G0=b
c=0
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
e=Fn6499(m,l2,b+12)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if 0<=e{goto b
}
*_i32(a,uint32(b)+24)=2
c:i=int32(*_u16(a,uint32(l2)+148))
if i==0{goto d
}
k= *_i32(a,uint32(l3))
l=Fn13302(m,k,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e:m.G0=b+32
return 0
a:return 0
b:o=int64(*_i32(a,uint32(b)+12))
g=Fn6553(m,b+16,l2,o,base.B2i32(l4!=0))
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
d:j= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+8)=j
p= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1))=p
goto e
}
func Fn6978(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p int32
var c float64
d= *_i32(a,uint32(l2)+uint32(_consts[58]))
if d==36{goto b
}
c:h= *_i32(a,uint32(l2))
i=int32(*_u16(a,uint32(h)+148))
if i!=1{goto d
}
Fn11567(m,l2+81960,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
e:c=Fn37967(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11415(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l2))
o=int32(*_u16(a,uint32(n)+148))
if o!=1{goto f
}
Fn11569(m,l2+81960,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
b:e= *_i32(a,uint32(l2)+uint32(_consts[59]))
f= *_i32(a,uint32(l2)+uint32(_consts[60]))
b=Fn6495(m,e,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto e
}
goto c
a:return
d: *_i32(a,uint32(l1)+8)=2
return
f: *_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=c
return
}
func Fn6992(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,d,e,f,g int32
var h,i int64
if l3==0{goto b
}
Fn6978(m,l2,l1,l2,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
b:c= *_i32(a,uint32(l2))
b=int32(*_u16(a,uint32(c)+148))
d= *_i32(a,uint32(l2)+uint32(_consts[58]))
if d!=58{goto c
}
if b&65535!=1{goto d
}
i= *_i64(a,uint32(l2)+uint32(_consts[60]))
Fn11565(m,l2+81960,i)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
c:if b&65535!=1{goto e
}
Fn11567(m,l2+81960,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return
e: *_i32(a,uint32(l1)+8)=2
return
a:return
d:h= *_i64(a,uint32(l2)+uint32(_consts[60]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=h
return
}
func Fn7059(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,c,h,d,i,j,e,k,l,n,b,o int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(c-16))
if h==0{goto d
}
l=int32(*_u8(a,uint32(c-24)))
if l==0{goto a
}
n= *_i32(a,uint32(c-32))
b= *_i32(a,uint32(n)+204)
if b==0{goto a
}
o= *_i32(a,uint32(b))
*_i32(a,uint32(b))=o+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=b
a:return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
d:d= *(*int32)(unsafe.Add(a,_consts[61]))
if d!=0{goto f
}
b:e=0
Fn13876(m,e,8521472,e)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
return
f:i= *_i32(a,uint32(d)+16)
j= *(*int32)(unsafe.Add(a,_consts[62]))
if i==j{goto a
}
goto b
goto b
}
func Fn7089(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,n,o,p,q,r,f,s,c,g,h,i,e int32
var t,u,v,d,w int32
_=p
j= *_i32(a,uint32(l0)+28)
if j!=0{goto c
}
l= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l-32))
n= *_i32(a,uint32(b)+48)
if n==0{goto d
}
r= *_i32(a,uint32(b)+136)
if r==0{goto e
}
f= *_i32(a,uint32(b)+148)
if f==0{goto f
}
e=f
g:t= *_i32(a,uint32(e)+48)
if t!=0{d=e
goto a
}
u=Fn13227(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
d=u
a:w= *_i32(a,uint32(d))
*_i32(a,uint32(d))=w+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=d
return
c:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
b:return
d:o= *(*int32)(unsafe.Add(a,_consts[62]))
p=Fn11970(m,o,8643020,0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
return
e:d=b
goto a
f:s= *_i32(a,uint32(b)+136)
c=s
h:g= *_i32(a,uint32(c)+136)
if g!=0{c=g
goto h
}
h= *_i32(a,uint32(c)+148)
if h!=0{goto i
}
j: *_i32(a,uint32(c)+148)=b
*_i32(a,uint32(b)+148)=c
e=c
goto g
i:i=0
*_i32(a,uint32(h)+148)=i
*_i32(a,uint32(c)+148)=i
goto j
}
func Fn7095(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,d,i,j,e,k,l,b,n,o int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-16))
if c==0{goto b
}
l= *_i32(a,uint32(c)+8)
b= *_i32(a,uint32(l))
*_i32(a,uint32(l1))=b
n=int32(*_u8(a,uint32(b)+4))
if n&64!=0{goto c
}
o= *_i32(a,uint32(b))
*_i32(a,uint32(b))=o+1
*_i32(a,uint32(l1)+8)=262
d:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
b:d= *(*int32)(unsafe.Add(a,_consts[61]))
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
j= *(*int32)(unsafe.Add(a,_consts[62]))
if i==j{goto d
}
goto g
c: *_i32(a,uint32(l1)+8)=6
return
}
func Fn7107(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,h,c,e,i,j,f,k,l,b,n,o,p,q,g,r int32
d=0
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-16))
if c==d{goto b
}
l= *_i32(a,uint32(c))
b= *_i32(a,uint32(c)+12)
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(b)+32)
p=int32(*_u8(a,uint32(b)))
if p==2{goto c
}
g=d
d:Fn7073(m,l0,l1,o,l+1,n,32,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e:return
b:e= *(*int32)(unsafe.Add(a,_consts[61]))
if e!=0{goto f
}
g:f=0
Fn13876(m,f,8521472,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
f:i= *_i32(a,uint32(e)+16)
j= *(*int32)(unsafe.Add(a,_consts[62]))
if i==j{goto e
}
goto g
a:return
c:q= *_i32(a,uint32(b)+104)
g=q
goto d
}
func Fn7138(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,c,f,q,r,g,s,t,h,i,j,d,b,u int32
var k,e,l int32
n= *_i32(a,uint32(l0)+28)
if n!=0{goto b
}
p= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(p-16))
if c==0{goto c
}
t= *_i32(a,uint32(c)+4)
if t&12582912==4194304{goto d
}
h= *_i32(a,uint32(c)+8)
i=h+20
j= *_i32(a,uint32(h)+16)
d=0
if j==d{e=d
goto a
}
b=j
e:u=int32(*_u8(a,uint32(b+(i-1))))
if 92!=u{goto f
}
e=i+b-1
a:if e!=0{goto g
}
l=2
h: *_i32(a,uint32(l1)+8)=l
i:return
b:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
j:return
c:f= *(*int32)(unsafe.Add(a,_consts[61]))
if f!=0{goto k
}
l:g=0
Fn13876(m,g,8521472,g)
a=m.M
s=m.ExcPending
if s!=0{goto j
}
return
k:q= *_i32(a,uint32(f)+16)
r= *(*int32)(unsafe.Add(a,_consts[62]))
if q==r{goto i
}
goto l
d: *_i32(a,uint32(l1)+8)=2
return
f:k=b-1
if k!=0{b=k
goto e
}
e=d
goto a
g:l=3
goto h
}
func Fn7199(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e,n int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+16)
if l&268435539!=0{goto c
}
e= *_i32(a,uint32(b)+228)
if e==0{goto d
}
n= *_i32(a,uint32(e)+4)
*_i32(a,uint32(l1)+8)=n&1|2
e:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[61]))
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
j= *(*int32)(unsafe.Add(a,_consts[62]))
if i==j{goto e
}
goto h
c: *_i32(a,uint32(l1)+8)=2
return
d: *_i32(a,uint32(l1)+8)=3
return
}
func Fn7302(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,d,i,j,e,k,l,b,n,o int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-16))
if c==0{goto b
}
l= *_i32(a,uint32(c)+4)
b= *_i32(a,uint32(l))
*_i32(a,uint32(l1))=b
n=int32(*_u8(a,uint32(b)+4))
if n&64!=0{goto c
}
o= *_i32(a,uint32(b))
*_i32(a,uint32(b))=o+1
*_i32(a,uint32(l1)+8)=262
d:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
b:d= *(*int32)(unsafe.Add(a,_consts[61]))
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
j= *(*int32)(unsafe.Add(a,_consts[62]))
if i==j{goto d
}
goto g
c: *_i32(a,uint32(l1)+8)=6
return
}
func Fn7316(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,d,c,e,i,j,k,l,n,o,p,q int32
_=p
f=m.G0
b=f-16
m.G0=b
Fn7152(m,l0,l0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
h= *(*int32)(unsafe.Add(a,_consts[61]))
if h!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(d-16))
if c==0{goto c
}
j=int32(*_u8(a,uint32(c)+12))
if j&64!=0{goto a
}
k= *_i32(a,uint32(d)+32)
l= *_i32(a,uint32(c)+24)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=n
*_i32(a,uint32(b)+4)=k
o= *(*int32)(unsafe.Add(a,_consts[62]))
p=Fn11991(m,o,0,8907171,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
a:m.G0=b+16
return
b:return
c:e=0
Fn13876(m,e,8521472,e)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
goto a
}
func Fn7352(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,h,c,i,b,j,g,k,l,n,o,d,p,q,e int32
f=0
h=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if h!=10{e=f
goto a
}
c= *(*int32)(unsafe.Add(a,_consts[64]))
i=int32(*_u8(a,uint32(c)+16))
if i!=7{e=f
goto a
}
b= *_i32(a,uint32(c)+8)
j= *_i32(a,uint32(b))
if uint32(j)<2{goto d
}
g=Fn13279(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(c)+16)=775
*_i32(a,uint32(c)+8)=g
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{d=g
goto c
}
n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=n-1
o= *_i32(a,uint32(c)+8)
d=o
c:p=Fn13286(m,d,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
e=p
a:return e
d:d=b
goto c
b:return 0
}
func Fn7362(m*base.Module,l0 int32){b:=m.M
var a,e,f,g,h,d,c int32
a= -128
b:e= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[65])))
if e==0{goto c
}
f= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[66])))
if f==0{goto d
}
g= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[67])))
if g==0{goto e
}
h= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[68])))
if h==0{goto f
}
d=a+16
if d!=0{a=d
goto b
}
return
a: *(*int32)(unsafe.Add(b,uint32(c)))=l0
return
c:c=a+27823104
goto a
d:c=a+27823108
goto a
e:c=a+27823112
goto a
f:c=a+27823116
goto a
}
func Fn7391(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,b,i,j,k,l,n,o,p,c,q int32
_=o
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
b=2
i= *(*int32)(unsafe.Add(a,_consts[69]))
if i==b{goto d
}
c=b
e: *_i32(a,uint32(l1)+8)=c
f:q=m.G0
m.G0=q+32
return
b:base.Wasm_trap_unreachable()
for{}
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{goto f
}
g:return
d:j= *(*int32)(unsafe.Add(a,_consts[70]))
if j==0{goto h
}
a:l= *(*int32)(unsafe.Add(a,_consts[72]))
n= *_i32(a,uint32(l)+8)
o=m.T0[n].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
p=m.ExcPending
if p!=0{goto g
}
i: *(*int32)(unsafe.Add(a,_consts[69]))=1
c=3
goto e
h:k=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if k&1==0{goto i
}
goto a
goto a
}
func Fn7481(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,b,d,e,l,n,f,c,g,o,h,p,q,i,r int32
var s int32
_=r
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
d=b-72
e=b-32
l=int32(*_u8(a,uint32(e)))
if l!=0{goto c
}
d:f= *_i32(a,uint32(d))
if f!=0{goto e
}
f:g=0
Fn13876(m,g,9022258,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
c:Fn13803(m,b-40)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(e))=0
goto d
g:h= *_i32(a,uint32(b-44))
if uint32(h)<=3{goto h
}
i=c
i:r=Fn7461(m,d,i,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
e:c= *_i32(a,uint32(f))
if c!=0{goto g
}
goto f
h:p=int32(*_u8(a,uint32(h)+uint32(_consts[73])))
q= *_i32(a,uint32(c+p))
i=q
goto i
}
func Fn7488(m*base.Module,l0 int32)int32{a:=m.M
var ai,x,aj,d,o,ak,y,p,z,g,h,A,al,am,B,q int32
var C,r,s,D,an,ao,E,ap,aq,i,ar,F,t,as,G,j int32
var u,at,H,au,av,I,k,J,aw,e,f,K,ax,v,L,N int32
var ay,O,az,P,Q,R,l,S,n,T,U,V,W,X,Y,b int32
var c,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,aA,aB,w,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int64
_=aA
ai=int32(*_u8(a,uint32(l0)))
if ai==2{goto g
}
h:E=0
i:ap= *_i32(a,uint32(l0)+24)
aq= *_i32(a,uint32(l0)+16)
i=Fn11462(m,(ap-int32(uint32(aq^-1)>>30)&1)<<4+120)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
F=72
base.MemoryFill(m,i,int32(0),F)
*_i32(a,uint32(i)+64)=E
t=i+F
Fn13598(m,t,l0)
a=m.M
as=m.ExcPending
if as!=0{goto c
}
G=0
*_i32(a,uint32(t)+24)=G
j= *_i32(a,uint32(l0)+24)
if j==G{goto a
}
u=i+104
at=int32(*_u8(a,uint32(l0)+19))
if at&2==0{goto d
}
H= *_i32(a,uint32(l0)+216)
if H==0{goto d
}
au= *(*int32)(unsafe.Add(a,_consts[20]))
av= *_i32(a,uint32(au+H))
I=av
j:k= *_i32(a,uint32(I))
J=k+j<<4
aw=int32(*_u8(a,uint32(l0)))
if aw!=1{goto k
}
R=j&3
if R!=0{goto l
}
X=u
Y=k
m:if uint32((j-1)&268435455)<3{goto a
}
b=X
c=Y
n:aF= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=aF
aG= *_i64(a,uint32(c))
*_i64(a,uint32(b))=aG
Z=24
aH= *_i64(a,uint32(c+Z))
*_i64(a,uint32(b+Z))=aH
aa=16
aI= *_i64(a,uint32(c+aa))
*_i64(a,uint32(b+aa))=aI
ab=40
aJ= *_i64(a,uint32(c+ab))
*_i64(a,uint32(b+ab))=aJ
ac=32
aK= *_i64(a,uint32(c+ac))
*_i64(a,uint32(b+ac))=aK
ad=48
aL= *_i64(a,uint32(c+ad))
*_i64(a,uint32(b+ad))=aL
ae=56
aM= *_i64(a,uint32(c+ae))
*_i64(a,uint32(b+ae))=aM
af= -64
ag=c-af
if ag!=J{b=b-af
c=ag
goto n
}
a:return t
g:x=l0+48
aj= *(*int32)(unsafe.Add(a,_consts[18]))
d= *_i32(a,uint32(aj)+304)
ah= *_i64(a,uint32(d)+8)
if ah==0{goto o
}
w=ah
p:o= *_i32(a,uint32(x)+16)
ak= *_i32(a,uint32(x)+12)
y= *_i32(a,uint32(o+(ak|base.I32_wrap_i64(w))<<2))
if y== -1{goto q
}
p=y+o
z= *_i32(a,uint32(p)+24)
if z==d{r=p
goto e
}
g=p
h=z
r:aC= *_i64(a,uint32(g)+16)
if aC!=w{goto b
}
if h==0{goto b
}
A= *_i32(a,uint32(h)+16)
al= *_i32(a,uint32(d)+16)
if A!=al{goto b
}
am=Fn37983(m,h+20,d+20,A)
a=m.M
if am==0{r=g
goto e
}
b:B= *_i32(a,uint32(g)+12)
if B== -1{goto s
}
q=B+o
C= *_i32(a,uint32(q)+24)
if C!=d{g=q
h=C
goto r
}
r=q
e:s=r
f:D= *_i32(a,uint32(s))
an= *_i32(a,uint32(D)+12)
ao= *(*int32)(unsafe.Add(a,_consts[74]))
if an!=ao{E=D
goto i
}
goto h
o:aA=Fn13772(m,d)
a=m.M
aB= *_i64(a,uint32(d)+8)
w=aB
goto p
q:s=0
goto f
s:s=0
goto f
c:return 0
d:I=l0+32
goto j
k:e=u
f=k
t:K=4
ax= *_i32(a,uint32(f+K))
v= *_i32(a,uint32(f))
L=8
N= *_i32(a,uint32(f+L))
*_i32(a,uint32(e+L))=N
*_i32(a,uint32(e+K))=ax
*_i32(a,uint32(e))=v
if N&65280!=0{goto u
}
v:O=12
az= *_i32(a,uint32(f+O))
*_i32(a,uint32(e+O))=az
P=16
Q=f+P
if Q!=J{e=e+P
f=Q
goto t
}
goto a
u:ay= *_i32(a,uint32(v))
*_i32(a,uint32(v))=ay+1
goto v
l:l=u
S=R
n=k
w:aD= *_i64(a,uint32(n)+8)
*_i64(a,uint32(l)+8)=aD
aE= *_i64(a,uint32(n))
*_i64(a,uint32(l))=aE
T=16
U=l+T
V=n+T
W=S-1
if W!=0{l=U
S=W
n=V
goto w
}
X=U
Y=V
goto m
}
func Fn7858(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,d,f,h,b,c,i,g,j int32
e=0
d=l0+2
f=Fn37982(m,d,e,108)
a=m.M
if f==e{goto a
}
b=f-d
c=Fn11462(m,(b+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if b!=0{goto c
}
d: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
j=0
*_u8(a,uint32(b+g))=uint8(j)
return
a:Fn7834(m,l2,8827746,0)
a=m.M
h=m.ExcPending
if h==0{return
}
b:return
c:base.MemoryCopy(m,g,d,b)
goto d
}
func Fn7942(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,c,h,i,j,k,l,n,o,p,q,d int32
_=n
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
b=Fn11443(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+16)=64
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
c=b+20
Fn37028(m,c,32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn36997(m,b+52,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{goto c
}
*_i32(a,uint32(l1))=b
p=0
*_u8(a,uint32(b)+84)=uint8(p)
q= *_i32(a,uint32(b)+4)
if q&64!=0{goto d
}
d=262
e: *_i32(a,uint32(l1)+8)=d
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
c:Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[75]))
n=Fn11970(m,l,8647430,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
d:d=6
goto e
}
func Fn7953(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,f,g,b,h,i int32
var j,k,l,n int64
d=m.G0
c=d-32
m.G0=c
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
Fn37028(m,c,32)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=Fn11440(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+16)=32
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
i=0
*_u8(a,uint32(b)+52)=uint8(i)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
j= *_i64(a,uint32(c))
*_i64(a,uint32(b)+20)=j
k= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+28)=k
l= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+36)=l
n= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+44)=n
c:m.G0=c+32
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
}
func Fn8007(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,j,k,d,l,n,o,e,c,p,f,q,r,s int32
var g,t int32
_=n
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
b=Fn11454(m,3608)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+16)=3584
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
k=m.G0
d=k+ -64
m.G0=d
Fn37028(m,d,64)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn36931(m,b+2420,b+20,d)
a=m.M
o=m.G0
e=o-16
*_i32(a,uint32(e)+12)=d
c=0
c:p= *_i32(a,uint32(e)+12)
f=0
*_u8(a,uint32(p+c))=uint8(f)
q= *_i32(a,uint32(e)+12)
*_u8(a,uint32(q+c+1))=uint8(f)
r= *_i32(a,uint32(e)+12)
*_u8(a,uint32(r+c+2))=uint8(f)
s= *_i32(a,uint32(e)+12)
*_u8(a,uint32(s+c+3))=uint8(f)
g=c+4
if 64!=g{c=g
goto c
}
m.G0=d- -64
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
t=0
*_u8(a,uint32(b)+3604)=uint8(t)
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
}
func Fn8027(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,l,n,o,d,p,e,q int32
_=n
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
h=Fn11538(m,g,9223099,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *_i32(a,uint32(b)+12)
c=Fn13712(m,j,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b)+12)
n=Fn11716(m,l,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d= *_i32(a,uint32(c)+4)
if d&64!=0{goto b
}
p= *_i32(a,uint32(c))
e=p-1
*_i32(a,uint32(c))=e
if e!=0{goto b
}
if d&128!=0{goto c
}
Fn11415(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+16
return
a:return
c:Fn38023(m,c)
a=m.M
goto b
}
func Fn8055(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,c,l,d,n,e,o,p,f,g,h,q,r int32
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+16)
k= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(b)+12)=k
c=1
l= *_i32(a,uint32(l0)+28)
if l!=c{goto b
}
e=l0+48
o=Fn11519(m,e,b+12,1,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto c
}
f=e
g=c
d:h=0
Fn11503(m,1,g,h,h,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e:m.G0=b+16
return
c:r= *_i32(a,uint32(b)+12)
*_i32(a,uint32(j-4))=r
goto e
b:d=1
Fn11502(m,d,d)
a=m.M
n=m.ExcPending
if n==0{f=0
g=0
goto d
}
a:return
}
func Fn8094(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,b,j,k,c,l,n,o,p,d,q,r,e,f,s int32
var t,u,v,w,g int32
h=int32(*_u8(a,uint32(l0)+8))
if h!=8{goto a
}
i=int32(*_u8(a,uint32(l1)+8))
if i!=8{goto a
}
b= *_i32(a,uint32(l0))
j= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(j)+96)
c= *_i32(a,uint32(l1))
l= *_i32(a,uint32(c)+20)
n= *_i32(a,uint32(l)+96)
if k!=n{goto a
}
o=Fn8039(m,b-56)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
d= *_i32(a,uint32(o))
q=Fn8039(m,c-56)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
e= *_i32(a,uint32(q))
f=Fn13686(m,d,e)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if f!=0{g=f
goto c
}
t= *_i32(a,uint32(b)+24)
if d!=t{goto a
}
u= *_i32(a,uint32(c)+24)
if e!=u{goto a
}
return 0
c:return g
a:v=Fn13586(m,l0,l1)
a=m.M
w=m.ExcPending
if w==0{g=v
goto c
}
b:return 0
}
func Fn8258(m*base.Module,l0 int32){a:=m.M
var h,c,i,d,j,e,k,l,n,f,g,b,o int32
h= *_i32(a,uint32(l0)+48)
c= *_i32(a,uint32(h-24))
i= *_i32(a,uint32(l0)+88)
d= *_i32(a,uint32(l0)+80)
if d==0{goto a
}
j= *_i32(a,uint32(d)+20)
e=j-1
*_i32(a,uint32(d)+20)=e
if e!=0{goto a
}
k= *_i32(a,uint32(l0)+80)
Fn11415(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:if i&2!=0{goto c
}
f=0
g=c
d: *_i32(a,uint32(l0)+84)=f
b= *_i32(a,uint32(g))
*_i32(a,uint32(l0)+80)=b
if b!=0{goto e
}
f:return
b:return
c:n= *_i32(a,uint32(c)+8)
f=n-1
g=c+4
goto d
e:o= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=o+1
goto f
}
func Fn8281(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,d,g,c,h,i,j,k int32
var l,n,e,o int64
f=m.G0
b=f-16
m.G0=b
d= *_i32(a,uint32(l0-8))
if d!=0{goto c
}
o= *_i64(a,uint32(l0-32))
*_i64(a,uint32(l1))=o
a:m.G0=b+16
return 0
c:g= *_i32(a,uint32(l0)+16)
c=0
Fn12023(m,d,l0,g,b,c,c,c,c)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i=int32(*_u8(a,uint32(b)+8))
switch i{case 0:goto d
default:case 4:goto e
}
n=Fn13641(m,b,0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
e=n
f: *_i64(a,uint32(l1))=e
Fn13803(m,b)
a=m.M
k=m.ExcPending
if k==0{goto a
}
b:return 0
d: *_i64(a,uint32(l1))=0
goto a
e:l= *_i64(a,uint32(b))
e=l
goto f
}
func Fn8306(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k int32
var l,c int64
_=i
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
f=Fn11538(m,e,8805266,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if f== -1{goto a
}
l= *_i64(a,uint32(b)+8)
c=l&3
*_i64(a,uint32(b)+8)=c
if c==0{goto c
}
k= *_i32(a,uint32(l0)+16)
*_u32(a,uint32(k-12))=uint32(c)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=c
a:m.G0=b+16
return
b:return
c:h= *(*int32)(unsafe.Add(a,_consts[77]))
i=Fn11970(m,h,8862393,0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
goto a
}
func Fn8352(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,b,c,d,l,n,e,o,f,p,q int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-88))
if c==0{goto e
}
n= *_i32(a,uint32(b-84))
e= *_i32(a,uint32(c+n*40))
o= *_i32(a,uint32(e)+64)
f= *_i32(a,uint32(o)+12)
if f!=0{goto f
}
*_i32(a,uint32(l1)+8)=1
a:q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto a
}
b:return
e:d=0
Fn13876(m,d,9057933,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
f:m.T0[f].(func(*base.Module,int32,int32))(m,e,l1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
goto a
}
func Fn8359(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,d,e,f,i,j,b,k,l,n,c,o,p,q int32
_=o
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-88))
if e==0{goto c
}
j= *_i32(a,uint32(d-84))
b=e+j*40
k=int32(*_u8(a,uint32(b)+16))
if k==0{goto d
}
l= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(b)+24)
c=0
o=Fn13433(m,l,n,b+36,8761118,11,l1,c,c,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=int32(*_u8(a,uint32(l1)+8))
if q==0{goto e
}
f:return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
c:f=0
Fn13876(m,f,9057933,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
d: *_i32(a,uint32(l1)+8)=1
return
e: *_i32(a,uint32(l1)+8)=1
goto f
}
func Fn8402(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,h,d,i,j,k,l,e,n,c,o,p int32
_=o
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(b-56))
if h== -1{goto c
}
j=int32(*_u8(a,uint32(b-88)))
switch j{case 0:goto d
default:case 7:goto e
}
n= *(*int32)(unsafe.Add(a,_consts[78]))
c=0
o=Fn13433(m,b,n,c,8475589,6,l1,c,c,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
c:d=0
Fn13876(m,d,9057933,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
e:k= *_i32(a,uint32(b-96))
l= *_i32(a,uint32(k)+24)
if l!=0{goto f
}
e=2
g: *_i32(a,uint32(l1)+8)=e
return
d: *_i32(a,uint32(l1)+8)=2
return
f:e=3
goto g
}
func Fn8408(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,i,d,j,k int32
var l,n int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
g=Fn11538(m,f,8805266,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(c-56))
if i== -1{goto c
}
l= *_i64(a,uint32(b)+8)
Fn8405(m,c-128,l)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
n= *_i64(a,uint32(c+-64))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=n
b:m.G0=b+16
return
a:return
c:d=0
Fn13876(m,d,9057933,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn8444(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,B,l,C,n,D,o,p,E,F,b,q,r,G,H,s int32
var I,t,d,c,J,u,K,g,h,L,v,w,N,i,j,O int32
var x,y,f,P,z,e,Q,R,k int32
var S int64
A= *_i32(a,uint32(l0)+28)
if A!=0{goto e
}
l= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(l-56))
if C== -1{goto f
}
o= *_i32(a,uint32(l-48))
p=o-56
E=Fn8039(m,p)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
b= *_i32(a,uint32(E))
q=o-36
r= *_i32(a,uint32(q))
if r== -1{goto g
}
s=r
h:I= *(*int32)(unsafe.Add(a,_consts[79]))
t=4
d= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(I+s*12+t))
J= *_i32(a,uint32(b)+8)
u=J&t
if u!=0{goto i
}
if uint32(c)<uint32(d){goto j
}
*_i32(a,uint32(l1)+8)=1
a:return
e:Fn11501(m)
a=m.M
B=m.ExcPending
if B==0{return
}
b:return
f:n=0
Fn13876(m,n,9057933,n)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
return
g:Fn8050(m,b,p)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H= *_i32(a,uint32(q))
s=H
goto h
c: *_i32(a,uint32(l1)+8)=k
goto a
d:if uint32(d)<=uint32(f){goto k
}
if u!=0{goto l
}
P= *_i32(a,uint32(b)+16)
z=P+f<<5
e= *_i32(a,uint32(z)+24)
if e!=0{goto m
}
S= *_i64(a,uint32(z)+16)
*_i64(a,uint32(l1))=S
n:k=4
goto c
j:N= *_i32(a,uint32(b)+16)
i=c
j=N+c<<5+8
o:O=int32(*_u8(a,uint32(j)))
if O!=0{f=i
goto d
}
x=1
y=i+x
if d!=y{i=y
j=j+32
goto o
}
k=x
goto c
p:K= *_i32(a,uint32(b)+16)
g=c
h=K+c<<4+8
q:L=int32(*_u8(a,uint32(h)))
if L!=0{f=g
goto d
}
v=1
w=g+v
if d!=w{g=w
h=h+16
goto q
}
k=v
goto c
i:if uint32(c)<uint32(d){goto p
}
*_i32(a,uint32(l1)+8)=1
goto a
k: *_i32(a,uint32(l1)+8)=1
goto a
l: *_i64(a,uint32(l1))=base.I64_extend_i32_u(f)
goto n
m: *_i32(a,uint32(l1))=e
Q=int32(*_u8(a,uint32(e)+4))
if Q&64==0{R= *_i32(a,uint32(e))
*_i32(a,uint32(e))=R+1
*_i32(a,uint32(l1)+8)=262
goto a
}
*_i32(a,uint32(l1)+8)=6
goto a
}
func Fn8473(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,v,n,w,o,x,p,q,r,s,y,d,b,z,A int32
var B,C,e,c,D,E,f,g,F,t,G,h,i,H,u,j int32
_=A
k=0
l=1
v= *_i32(a,uint32(l0)+28)
if v!=l{goto e
}
o=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==8{goto f
}
p=9
q=o
r=1
s=18
g:Fn11503(m,p,r,0,s,q)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
return
f:d= *_i32(a,uint32(l0)+16)
b=d-88
z= *_i32(a,uint32(o))
A=Fn8474(m,b,z)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C= *(*int32)(unsafe.Add(a,_consts[61]))
if C==0{goto h
}
i:return
e:n=1
Fn11502(m,n,n)
a=m.M
w=m.ExcPending
if w==0{p=l
q=k
r=k
s=0
goto g
}
b:return
h:e=d-24
c= *_i32(a,uint32(b)+20)
D=int32(*_u8(a,uint32(b)+8))
if D&4!=0{goto j
}
if c!=0{goto k
}
*_i32(a,uint32(e))=0
c: *_i64(a,uint32(d-32))=0
goto i
a: *_i32(a,uint32(e))=j
goto c
d:j=c
goto a
k:G= *_i32(a,uint32(b)+16)
h=0
i=G+8
l:H=int32(*_u8(a,uint32(i)))
if H!=0{j=h
goto a
}
u=h+1
if c!=u{h=u
i=i+32
goto l
}
goto d
m:E= *_i32(a,uint32(b)+16)
f=0
g=E+8
n:F=int32(*_u8(a,uint32(g)))
if F!=0{j=f
goto a
}
t=f+1
if c!=t{f=t
g=g+16
goto n
}
goto d
j:if c!=0{goto m
}
*_i32(a,uint32(e))=0
goto c
}
func Fn8477(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,g,h,i,d,j,k,l,n int32
var o int64
e=m.G0
b=e-16
m.G0=b
c= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+28)
g= *(*int32)(unsafe.Add(a,_consts[80]))
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=b+12
h=Fn11538(m,f,9242667,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
d=88
j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(j))
l=Fn8478(m,c-d,k-d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o=int64(*_u32(a,uint32(c+-64)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=o
b:m.G0=b+16
return
a:return
}
func Fn8482(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,c,g,h,i,j int32
var k,d,l,e int64
f=m.G0
b=f-16
m.G0=b
c= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b)+8)=0
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
h=Fn11538(m,g,8784403,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h== -1{goto a
}
k= *_i64(a,uint32(b)+8)
if k==1{goto c
}
l=int64(*_u32(a,uint32(c+-64)))
e=l
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
a:m.G0=b+16
return
b:return
c:d=Fn8521(m,c-88)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if 0<=d{e=d
goto d
}
goto a
goto a
}
func Fn8555(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,p,g,h,q,i,j,k int32
var l,r,s int64
var n,o,t,b,c float64
d= *_i32(a,uint32(l0)+24)
if d==0{goto b
}
n=Fn13787(m,d+20,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g= *_i32(a,uint32(l1)+24)
if g==0{goto c
}
h=g
o=n
d:t=Fn13787(m,h+20,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=o
c=t
e:if base.F64_ne(b,c)!=0{goto f
}
j= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l1)+12)
return base.B2i32(uint32(k)<uint32(j))-base.B2i32(uint32(j)<uint32(k))
c:s= *_i64(a,uint32(l1)+16)
b=n
c=base.F64_convert_i64_s(s)
goto e
b:l= *_i64(a,uint32(l0)+16)
e= *_i32(a,uint32(l1)+24)
if e!=0{h=e
o=base.F64_convert_i64_s(l)
goto d
}
r= *_i64(a,uint32(l1)+16)
if r<l{goto g
}
f= -1
h:return f
g:f=1
goto h
a:return 0
f:if base.F64_lt(b,c)!=0{goto i
}
i=1
j:return i
i:i= -1
goto j
}
func Fn8610(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,f,n,C,o,D,p,q,E,r,s,t,u,F,c,d int32
var b,G,v,H,h,i,I,w,x,J,j,k,K,y,z,g int32
var L,A,e,N,O,l int32
var P int64
B=m.G0
f=B-16
m.G0=f
n=1
C= *_i32(a,uint32(l0)+28)
if C!=n{goto d
}
q=l0+48
E=int32(*_u8(a,uint32(l0)+56))
if E==7{goto e
}
r=1
s=q
t=9
u=6
f:Fn11503(m,t,r,0,u,s)
a=m.M
F=m.ExcPending
if F!=0{goto g
}
h:m.G0=f+16
return
e:c= *_i32(a,uint32(q))
*_i32(a,uint32(f)+12)=0
d= *_i32(a,uint32(c)+20)
b= *_i32(a,uint32(f+12))
G= *_i32(a,uint32(c)+8)
v=G&4
if v!=0{goto i
}
if uint32(b)<uint32(d){goto j
}
*_i32(a,uint32(l1)+8)=1
a:goto h
d:o=1
Fn11502(m,o,o)
a=m.M
D=m.ExcPending
if D==0{p=0
r=p
s=0
t=n
u=p
goto f
}
g:return
b: *_i32(a,uint32(l1)+8)=l
goto a
c:if uint32(d)<=uint32(g){goto k
}
if v!=0{goto l
}
L= *_i32(a,uint32(c)+16)
A=L+g<<5
e= *_i32(a,uint32(A)+24)
if e!=0{goto m
}
P= *_i64(a,uint32(A)+16)
*_i64(a,uint32(l1))=P
n:l=4
goto b
j:J= *_i32(a,uint32(c)+16)
j=b
k=J+b<<5+8
o:K=int32(*_u8(a,uint32(k)))
if K!=0{g=j
goto c
}
y=1
z=j+y
if d!=z{j=z
k=k+32
goto o
}
l=y
goto b
p:H= *_i32(a,uint32(c)+16)
h=b
i=H+b<<4+8
q:I=int32(*_u8(a,uint32(i)))
if I!=0{g=h
goto c
}
w=1
x=h+w
if d!=x{h=x
i=i+16
goto q
}
l=w
goto b
i:if uint32(b)<uint32(d){goto p
}
*_i32(a,uint32(l1)+8)=1
goto a
k: *_i32(a,uint32(l1)+8)=1
goto a
l: *_i64(a,uint32(l1))=base.I64_extend_i32_u(g)
goto n
m: *_i32(a,uint32(l1))=e
N=int32(*_u8(a,uint32(e)+4))
if N&64==0{O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
*_i32(a,uint32(l1)+8)=262
goto a
}
*_i32(a,uint32(l1)+8)=6
goto a
}
func Fn8611(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,h,t,O,u,P,v,w,Q,x,y,z,A,R,c,B int32
var b,S,T,U,j,k,V,C,D,l,n,W,E,F,e,f int32
var d,X,G,Y,o,p,Z,H,I,aa,q,r,ab,J,K,i int32
var ac,L,g,ad,ae,s int32
var af int64
N=m.G0
h=N-16
m.G0=h
t=1
O= *_i32(a,uint32(l0)+28)
if O!=t{goto e
}
w=l0+48
Q=int32(*_u8(a,uint32(l0)+56))
if Q==7{goto f
}
x=1
y=w
z=9
A=6
g:Fn11503(m,z,x,0,A,y)
a=m.M
R=m.ExcPending
if R!=0{goto h
}
i:m.G0=h+16
return
f:c= *_i32(a,uint32(w))
B=h+12
b= *_i32(a,uint32(c)+20)
S=int32(*_u8(a,uint32(c)+8))
if S&4!=0{goto j
}
if b==0{e=b
goto b
}
U= *_i32(a,uint32(c)+16)
l=U+b<<5-24
n=1-b
k:W=int32(*_u8(a,uint32(l)))
if W==0{goto l
}
e=0-n
b: *_i32(a,uint32(B))=e
m:f= *_i32(a,uint32(c)+20)
d= *_i32(a,uint32(h+12))
X= *_i32(a,uint32(c)+8)
G=X&4
if G!=0{goto n
}
if uint32(d)<uint32(f){goto o
}
*_i32(a,uint32(l1)+8)=1
a:goto i
e:u=1
Fn11502(m,u,u)
a=m.M
P=m.ExcPending
if P==0{v=0
x=v
y=0
z=t
A=v
goto g
}
h:return
p:j=T+b<<4-8
k=1-b
q:V=int32(*_u8(a,uint32(j)))
if V==0{goto r
}
*_i32(a,uint32(B))=0-k
goto m
j:if b==0{e=b
goto b
}
T= *_i32(a,uint32(c)+16)
goto p
r:C=1
D=k+C
if D!=C{j=j-16
k=D
goto q
}
e=b
goto b
l:E=1
F=n+E
if F!=E{l=l-32
n=F
goto k
}
e=b
goto b
c: *_i32(a,uint32(l1)+8)=s
goto a
d:if uint32(f)<=uint32(i){goto s
}
if G!=0{goto t
}
ac= *_i32(a,uint32(c)+16)
L=ac+i<<5
g= *_i32(a,uint32(L)+24)
if g!=0{goto u
}
af= *_i64(a,uint32(L)+16)
*_i64(a,uint32(l1))=af
v:s=4
goto c
o:aa= *_i32(a,uint32(c)+16)
q=d
r=aa+d<<5+8
w:ab=int32(*_u8(a,uint32(r)))
if ab!=0{i=q
goto d
}
J=1
K=q+J
if f!=K{q=K
r=r+32
goto w
}
s=J
goto c
x:Y= *_i32(a,uint32(c)+16)
o=d
p=Y+d<<4+8
y:Z=int32(*_u8(a,uint32(p)))
if Z!=0{i=o
goto d
}
H=1
I=o+H
if f!=I{o=I
p=p+16
goto y
}
s=H
goto c
n:if uint32(d)<uint32(f){goto x
}
*_i32(a,uint32(l1)+8)=1
goto a
s: *_i32(a,uint32(l1)+8)=1
goto a
t: *_i64(a,uint32(l1))=base.I64_extend_i32_u(i)
goto v
u: *_i32(a,uint32(l1))=g
ad=int32(*_u8(a,uint32(g)+4))
if ad&64==0{ae= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ae+1
*_i32(a,uint32(l1)+8)=262
goto a
}
*_i32(a,uint32(l1)+8)=6
goto a
}
func Fn8747(m*base.Module,l0 int32){a:=m.M
var g,h,i,j,f,k,b,l,n,c,o,p,d,q,r,e int32
var s,t int32
g=int32(*_u8(a,uint32(l0)+28))
if g==0{goto b
}
c:return
b:h=1
*_u8(a,uint32(l0)+28)=uint8(h)
i= *_i32(a,uint32(l0)+20)
j= *_i32(a,uint32(l0)+24)
f= *_i32(a,uint32(l0))
k=int32(*_u8(a,uint32(f)+6))
if k&4==0{d=f
goto a
}
b=Fn11446(m)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
n= *_i32(a,uint32(l0))
base.MemoryCopy(m,b,n,int32(156))
c= *_i32(a,uint32(b)+8)
o=int32(*_u8(a,uint32(c)+4))
if o&64!=0{d=b
goto a
}
p= *_i32(a,uint32(c))
*_i32(a,uint32(c))=p+1
d=b
a:q= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l0)+8)
e=0
Fn12023(m,d,q,r,e,j,i,e,e)
a=m.M
s=m.ExcPending
if s==0{t=0
*_u8(a,uint32(l0)+28)=uint8(t)
goto c
}
d:return
}
func Fn8906(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,c,j,b,k,f,l,g,n,d,o,p,t,e,q,r int32
var s,h,u,v,w int32
var x,y,z,A int64
_=u
i=0
c= *_i32(a,uint32(l1)+8)
x= *_i64(a,uint32(c)+8)
if x== -1{goto b
}
c:j= *_i32(a,uint32(l2))
if j!=0{goto d
}
h=i
e:if l4!=0{goto f
}
g:if l5&2!=0{goto h
}
i:w= *_i32(a,uint32(c))
*_i32(a,uint32(c))=w+h
return 2
b:y= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(c)+8)=y
goto c
d:b=j
k=i
j:f= *_i32(a,uint32(b)+4)
if f!=0{goto k
}
g= *_i32(a,uint32(b))
n= *_i32(a,uint32(b)+8)
if n==0{d=g
goto a
}
*_i32(a,uint32(n))=g
d=g
a:if d==0{goto l
}
p=d
m: *_i32(a,uint32(p)+4)=f
n: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
t= *_i32(a,uint32(b)+16)
e= *_i32(a,uint32(l3)+4)
if b!=e{goto o
}
p:r=k+t
s= *_i32(a,uint32(l2))
if s!=0{b=s
k=r
goto j
}
h=r
goto e
k:l= *_i32(a,uint32(b))
*_i32(a,uint32(f))=l
d=l
goto a
l:o= *_i32(a,uint32(b)+8)
if o==0{goto n
}
p=o
goto m
o: *_i32(a,uint32(b))=0
*_i32(a,uint32(b)+4)=e
if e!=0{goto q
}
q=l3
r: *_i32(a,uint32(q))=b
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(l3)+4)=b
goto p
q:q=e
goto r
f: *_i32(a,uint32(l4))=h
goto g
h:z= *_i64(a,uint32(c)+8)
A=int64(*_u32(a,uint32(c)))
u=Fn11225(m,l0,z+A,0)
a=m.M
v=m.ExcPending
if v==0{goto i
}
return 0
}
func Fn9019(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,a,f,g,h,c,d,i int32
e=m.G0
a=e-48
m.G0=a
f= *(*int32)(unsafe.Add(b,_consts[81]))
if f==0{goto a
}
h=Fn37997(m,l1)
b=m.M
c=9718121
*(*int32)(unsafe.Add(b,uint32(a+32)))=c
*(*int32)(unsafe.Add(b,uint32(a)+24))=l1
*(*int32)(unsafe.Add(b,uint32(a)+20))=c
d=base.I32_div_s(74-h,int32(2))
*(*int32)(unsafe.Add(b,uint32(a)+28))=d
*(*int32)(unsafe.Add(b,uint32(a)+16))=d
Fn9004(m,9732440,a+16)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
c:m.G0=a+48
return
a: *(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=l0
Fn9004(m,9778349,a)
b=m.M
g=m.ExcPending
if g==0{goto c
}
b:return
}
func Fn9023(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,d,b,c,h,e,i int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[82]))
if d!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
c:return
b:b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
i=0
*_u8(a,uint32(b+e))=uint8(i)
return
d:base.MemoryCopy(m,e,d,b)
goto e
}
func Fn9025(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,d,b,c,h,e,i int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[83]))
if d!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
c:return
b:b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
i=0
*_u8(a,uint32(b+e))=uint8(i)
return
d:base.MemoryCopy(m,e,d,b)
goto e
}
func Fn9026(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,d,b,c,h,e,i int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[84]))
if d!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
c:return
b:b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
i=0
*_u8(a,uint32(b+e))=uint8(i)
return
d:base.MemoryCopy(m,e,d,b)
goto e
}
func Fn9104(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,o,e,p,f,b,q,g,r,h,i,j,k,s,l int32
var t,c,n float64
d=1
o= *_i32(a,uint32(l0)+28)
if o!=d{goto c
}
b=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q==5{goto d
}
g=1
c=Fn11529(m,b,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if base.F64_eq(c,c)!=0{n=c
goto b
}
h=g
i=b
j=9
k=20
e:Fn11503(m,j,h,0,k,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
b:if uint64(base.I64_reinterpret_f64(n)<<1)<18437736874454810624{goto f
}
l=2
g: *_i32(a,uint32(l1)+8)=l
return
c:e=1
Fn11502(m,e,e)
a=m.M
p=m.ExcPending
if p==0{f=0
h=f
i=0
j=d
k=f
goto e
}
a:return
d:t= *_f64(a,uint32(b))
n=t
goto b
f:l=3
goto g
}
func Fn9105(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,o,e,p,f,b,q,g,r,h,i,j,k,s,l int32
var t,c,n float64
d=1
o= *_i32(a,uint32(l0)+28)
if o!=d{goto c
}
b=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q==5{goto d
}
g=1
c=Fn11529(m,b,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if base.F64_eq(c,c)!=0{n=c
goto b
}
h=g
i=b
j=9
k=20
e:Fn11503(m,j,h,0,k,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
b:if base.F64_eq(base.F64_abs(n),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto f
}
l=2
g: *_i32(a,uint32(l1)+8)=l
return
c:e=1
Fn11502(m,e,e)
a=m.M
p=m.ExcPending
if p==0{f=0
h=f
i=0
j=d
k=f
goto e
}
a:return
d:t= *_f64(a,uint32(b))
n=t
goto b
f:l=3
goto g
}
func Fn9161(m*base.Module,l0 int32)int32{c:=m.M
var b,g,h,i,j,k,d,l,e,n,a int32
var f int64
b=0
g= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if g!=60{a=b
}else{h=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+20)))
if h!=36{a=b
}else{i=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+21)))
if i!=50{a=b
}else{j=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+22)))
if j!=121{a=b
}else{k=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+23)))
if k!=36{a=b
}else{d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+24)))
if 9<uint32((d-48)&255){a=b
}else{l=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+25)))
e=l-48
if 9<uint32(e&255){a=b
}else{n=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+26)))
if n!=36{a=b
}else{f=28
a=base.B2i32(uint64(base.I64_extend8_s(base.I64_extend_i32_u(d*10))+base.I64_extend_i32_u(e)&255+f)<uint64(f))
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
func Fn9268(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,p,e,q,b,r,s,f,g,t,h,i,j,k,u int32
var l,n,v,w,o int32
c=0
d=1
p= *_i32(a,uint32(l0)+28)
if p!=d{goto c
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
h=b
i=9
j=f
k=4
e:Fn11503(m,i,j,0,k,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
b:n=Fn13713(m,l)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1))=n
w= *_i32(a,uint32(n)+4)
if w&64!=0{goto f
}
o=262
g: *_i32(a,uint32(l1)+8)=o
return
c:e=1
Fn11502(m,e,e)
a=m.M
q=m.ExcPending
if q==0{h=c
i=d
j=c
k=0
goto e
}
a:return
d:s= *_i32(a,uint32(b))
l=s
goto b
f:o=6
goto g
}
func Fn9380(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,e,g,c,h,i,d,j,k,b,l,n int32
f= *_i32(a,uint32(l0)+28)
if f!=1{goto c
}
i=int32(*_u8(a,uint32(l0)+56))
switch i-4{case 0,1:goto d
case 2:goto e
default:}
*_i32(a,uint32(l1)+8)=2
return
c:e=1
Fn11502(m,e,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
e:d= *_i32(a,uint32(l0)+48)
j=int32(*_i8(a,uint32(d)+20))
if 57<j{goto b
}
k= *_i32(a,uint32(d)+16)
b=0
l=Fn13637(m,d+20,k,b,b,b,b,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
*_i32(a,uint32(l1)+8)=3
return
d: *_i32(a,uint32(l1)+8)=3
return
b: *_i32(a,uint32(l1)+8)=2
return
}
func Fn9405(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,n,f,o,b,p,q,g,h,r,i,j,k,l,s int32
var c,t,u,v int32
d=0
e=1
n= *_i32(a,uint32(l0)+28)
if n!=e{goto c
}
b=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==6{goto d
}
g=1
h=Fn11520(m,b,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if h!=0{c=h
goto b
}
i=b
j=9
k=g
l=4
e:Fn11503(m,j,k,0,l,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
b:t= *_i32(a,uint32(c)+16)
u=Fn9404(m,c+20,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=u
return
c:f=1
Fn11502(m,f,f)
a=m.M
o=m.ExcPending
if o==0{i=d
j=e
k=d
l=0
goto e
}
a:return
d:q= *_i32(a,uint32(b))
c=q
goto b
}
func Fn9410(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,n,f,o,b,p,q,g,h,r,i,j,k,l,s int32
var c,t,u,v int32
d=0
e=1
n= *_i32(a,uint32(l0)+28)
if n!=e{goto c
}
b=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==6{goto d
}
g=1
h=Fn11520(m,b,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if h!=0{c=h
goto b
}
i=b
j=9
k=g
l=4
e:Fn11503(m,j,k,0,l,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
b:t= *_i32(a,uint32(c)+16)
u=Fn9408(m,c+20,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=u
return
c:f=1
Fn11502(m,f,f)
a=m.M
o=m.ExcPending
if o==0{i=d
j=e
k=d
l=0
goto e
}
a:return
d:q= *_i32(a,uint32(b))
c=q
goto b
}
func Fn9442(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var n,g,b,c,e,h,o int32
var d,i,j,k,p,f,l int64
n= *_i32(a,uint32(l0))
g=n+48
if uint64(l1)<1018{goto c
}
b=g
d=l1
d:i= *_i64(a,uint32(b))
if i!=1018{goto e
}
j=d-1018
c= *_i32(a,uint32(b)+8)
if 2036<=d{goto f
}
g:if c!=0{e=c
k=j
goto a
}
return 0
b:if l<=f{goto h
}
o= *_i32(a,uint32(h+base.I32_wrap_i64(f)<<2+12))
return o
a:p= *_i64(a,uint32(e))
h=e
f=k
l=p
goto b
c:e=g
k=l1
goto a
e:h=b
f=d
l=i
goto b
f:if c!=0{b=c
d=j
goto d
}
goto g
h:return 0
}
func Fn9486(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,c,d,l,e int32
var f int64
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
i=Fn11538(m,h,8805266,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i== -1{goto a
}
f= *_i64(a,uint32(b)+8)
if 4294967296<=uint64(f+2147483648){goto c
}
c=base.I32_wrap_i64(f)
if c==0{goto d
}
d=0
l=Fn14145(m,c,d)
a=m.M
if d<=l{goto e
}
e=2
f: *_i32(a,uint32(l1)+8)=e
a:m.G0=b+16
return
b:return
c:Fn11511(m,1,8961243,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
d: *_i32(a,uint32(l1)+8)=2
goto a
e:e=3
goto f
}
func Fn9533(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,b,h,i,j,d,k,l,n,e,o,p,q,r,s int32
var f int32
g=m.G0
c=16
b=g-c
m.G0=b
h= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+24))
j= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=b+12
if i==8{goto b
}
d=0
c:k=Fn11539(m,h,d,9242667,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto d
}
e:m.G0=b+16
return
b:d=l0+c
goto c
a:return
d:n= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(n))
o= *_i32(a,uint32(e-4))
p= *_i32(a,uint32(o))
q=Fn14758(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto f
}
Fn9529(m,e-16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=3
g: *_i32(a,uint32(l1)+8)=f
goto e
f:f=2
goto g
}
func Fn9554(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,b,h,i,j,d,k,l,n,o,e,p,f,q,r int32
g=m.G0
c=16
b=g-c
m.G0=b
h= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+24))
j= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=b+12
if i==8{goto c
}
d=0
d:k=Fn11539(m,h,d,9242667,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto b
}
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
e=o-4
p= *_i32(a,uint32(e))
f= *_i32(a,uint32(p))
if f==0{goto e
}
q= *_i32(a,uint32(e))
Fn9555(m,l1,q,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b+16
return
c:d=l0+c
goto d
a:return
e: *_i32(a,uint32(l1)+8)=1
goto b
}
func Fn9582(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,c,d,i,e,j,k,f,b,l,n int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
c= *_i32(a,uint32(l0)+16)
d=c+48
i=int32(*_u8(a,uint32(c)+56))
switch i{case 0:goto b
default:f=d
case 10:goto c
}
d:b= *_i32(a,uint32(f))
if b!=0{goto e
}
f:return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
g:return
c:k= *_i32(a,uint32(d))
f=k+8
goto d
b:e=0
Fn13876(m,e,8726258,e)
a=m.M
j=m.ExcPending
if j!=0{goto g
}
return
e: *_i32(a,uint32(l1))=b
l=int32(*_u8(a,uint32(b)+4))
if l&64==0{n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=n+1
*_i32(a,uint32(l1)+8)=262
goto f
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn9679(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,c,h,i,d,e,j,k,l,b,n,o,p,q,r,s int32
var t,u,f int32
_,_=o,t
g=int32(*_u8(a,uint32(l1)+8))
if g==1{goto c
}
d= *_i32(a,uint32(l1))
e=d+20
j= *_i32(a,uint32(d)+16)
k=Fn9806(m,l0,e,e+j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
d:switch b{case 0:f=b
goto e
case 1:goto f
default:}
q= *(*int32)(unsafe.Add(a,_consts[87]))
if q!=0{goto g
}
s= *(*int32)(unsafe.Add(a,_consts[88]))
t=Fn11970(m,s,8932308,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:f= -1
e:return f
f:n= *(*int32)(unsafe.Add(a,_consts[86]))
o=Fn11970(m,n,9057308,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
c:c=0
h=Fn9806(m,l0,c,c)
a=m.M
i=m.ExcPending
if i==0{b=h
goto d
}
a:return 0
g:Fn11491(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn9682(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,h,i,f,j,k,b,l,n,o,p,q,r,s int32
var t,g int32
_,_=n,s
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+16)
if d==0{goto c
}
f=c+20
j=Fn9802(m,l0,f,f+d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
d:switch b{case 0:g=b
goto e
case 1:goto f
default:}
p= *(*int32)(unsafe.Add(a,_consts[87]))
if p!=0{goto g
}
r= *(*int32)(unsafe.Add(a,_consts[88]))
s=Fn11970(m,r,8827779,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:g= -1
e:return g
f:l= *(*int32)(unsafe.Add(a,_consts[86]))
n=Fn11970(m,l,9057276,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
c:e=0
h=Fn9802(m,l0,e,e)
a=m.M
i=m.ExcPending
if i==0{b=h
goto d
}
a:return 0
g:Fn11491(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn9683(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,c,h,i,d,e,j,k,l,b,n,o,p,q,r,s int32
var t,u,f int32
_,_=o,t
g=int32(*_u8(a,uint32(l1)+8))
if g==1{goto c
}
d= *_i32(a,uint32(l1))
e=d+20
j= *_i32(a,uint32(d)+16)
k=Fn9804(m,l0,e,e+j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
d:switch b{case 0:f=b
goto e
case 1:goto f
default:}
q= *(*int32)(unsafe.Add(a,_consts[87]))
if q!=0{goto g
}
s= *(*int32)(unsafe.Add(a,_consts[88]))
t=Fn11970(m,s,8404536,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:f= -1
e:return f
f:n= *(*int32)(unsafe.Add(a,_consts[86]))
o=Fn11970(m,n,9057077,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
c:c=0
h=Fn9804(m,l0,c,c)
a=m.M
i=m.ExcPending
if i==0{b=h
goto d
}
a:return 0
g:Fn11491(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn9684(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,c,h,i,d,e,j,k,l,b,n,o,p,q,r,s int32
var t,u,f int32
_,_=o,t
g=int32(*_u8(a,uint32(l1)+8))
if g==1{goto c
}
d= *_i32(a,uint32(l1))
e=d+20
j= *_i32(a,uint32(d)+16)
k=Fn9793(m,l0,e,e+j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
d:switch b{case 0:f=b
goto e
case 1:goto f
default:}
q= *(*int32)(unsafe.Add(a,_consts[87]))
if q!=0{goto g
}
s= *(*int32)(unsafe.Add(a,_consts[88]))
t=Fn11970(m,s,8490018,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:f= -1
e:return f
f:n= *(*int32)(unsafe.Add(a,_consts[86]))
o=Fn11970(m,n,9057174,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
c:c=0
h=Fn9793(m,l0,c,c)
a=m.M
i=m.ExcPending
if i==0{b=h
goto d
}
a:return 0
g:Fn11491(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn9771(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,h,d,b,i,j,k,l,n,c,g,o,p,q,r,s int32
var e int32
f=0
h=m.G0
d=h-16
m.G0=d
*_i32(a,uint32(d)+12)=f
if l1==f{goto e
}
b=0
if l1==b{c=b
goto a
}
i= *_i32(a,uint32(l1))
if i==0{c=b
goto a
}
j= *_i32(a,uint32(l1)+4)
if j==0{c=b
goto a
}
k= *_i32(a,uint32(l1)+8)
if k==0{c=b
goto a
}
l= *_i32(a,uint32(l1)+12)
if l==0{c=b
goto a
}
n= *_i32(a,uint32(l1)+16)
c=base.B2i32(n!=0)
a:if c==1{g=l1
goto c
}
e=10
b:m.G0=d+16
return e
c:if l0==0{goto f
}
o= *_i32(a,uint32(l0)+76)
if o==1{e=f
goto b
}
p=Fn9769(m,l0,d+12,g)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
if p==0{goto g
}
*_i32(a,uint32(l0)+76)=1
e=f
goto b
e:g=27826728
goto c
f:e=2
goto b
d:return 0
g:r= *_i32(a,uint32(d)+12)
Fn9764(m,l0,r,g)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
e=3
goto b
}
func Fn9788(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,g,h,i,j,k,l,n,c,o,p,q,b int32
switch l1-1{case 0:goto b
case 1:goto c
case 2:goto d
case 3:goto e
default:}
f:return
a: *_u8(a,uint32(l2)+1)=uint8(b)
goto f
e:l=int32(*_u8(a,uint32(l0)+1))
n=int32(*_u8(a,uint32(l0)))
c=4
o=l+n<<(uint(c)%32)
*_u8(a,uint32(l2))=uint8(o)
p=int32(*_u8(a,uint32(l0)+3))
q=int32(*_u8(a,uint32(l0)+2))
b=p+q<<(uint(c)%32)
goto a
d:i=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(l2))=uint8(i)
j=int32(*_u8(a,uint32(l0)+2))
k=int32(*_u8(a,uint32(l0)+1))
b=j+k<<4
goto a
c:f=0
*_u8(a,uint32(l2))=uint8(f)
g=int32(*_u8(a,uint32(l0)+1))
h=int32(*_u8(a,uint32(l0)))
b=g+h<<4
goto a
b:d=0
*_u8(a,uint32(l2))=uint8(d)
e=int32(*_u8(a,uint32(l0)))
b=e
goto a
}
func Fn9869(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var O,b,P,y,f,z,g,A,k,Q,B,c,l,n,R,S int32
var C,h,T,D,E,o,p,U,V,W,X,d,q,r,Y,Z int32
var F,i,aa,G,H,s,t,ab,ac,ad,ae,I,af,J,e,u int32
var v,ag,ah,K,j,ai,L,N,w,x,aj,ak,al,am int32
O=0
b=Fn38022(m,20)
a=m.M
*_u8(a,uint32(b)+16)=uint8(O)
*_i64(a,uint32(b)+8)=4294967296
*_i64(a,uint32(b))=0
P= *_i32(a,uint32(l1))
y=P-1
if l3<y{goto g
}
f=y
h:z=0
if z<l2{goto i
}
g=z
j:if g<f{goto k
}
l:af= *_i32(a,uint32(l1)+4)
J= *_i32(a,uint32(af+f<<2))
e=Fn37997(m,J)
a=m.M
u= *_i32(a,uint32(b)+4)
if u==0{goto a
}
v= *_i32(a,uint32(b))
if v==0{goto a
}
if uint32(u-1)<uint32(e+v){goto a
}
ag= *_i32(a,uint32(b)+8)
w=ag
x=v
d:if e!=0{goto m
}
n:aj= *_i32(a,uint32(b)+8)
ak= *_i32(a,uint32(b))
al=0
*_u8(a,uint32(aj+ak+e))=uint8(al)
am= *_i32(a,uint32(b))
*_i32(a,uint32(b))=am+e
return b
g:f=l3
goto h
i:g=l2
goto j
k:A=f-g
k=g<<2
o:Q= *_i32(a,uint32(l1)+4)
B= *_i32(a,uint32(Q+k))
c=Fn37997(m,B)
a=m.M
l= *_i32(a,uint32(b)+4)
if l==0{goto b
}
n= *_i32(a,uint32(b))
if n==0{goto b
}
if uint32(l-1)<uint32(c+n){goto b
}
R= *_i32(a,uint32(b)+8)
o=R
p=n
e:if c!=0{goto p
}
q:U= *_i32(a,uint32(b)+8)
V= *_i32(a,uint32(b))
W=0
*_u8(a,uint32(U+V+c))=uint8(W)
X= *_i32(a,uint32(b))
*_i32(a,uint32(b))=X+c
d=Fn37997(m,l0)
a=m.M
q= *_i32(a,uint32(b)+4)
if q==0{goto c
}
r= *_i32(a,uint32(b))
if r==0{goto c
}
if uint32(q-1)<uint32(d+r){goto c
}
Y= *_i32(a,uint32(b)+8)
s=Y
t=r
f:if d!=0{goto r
}
s:ab= *_i32(a,uint32(b)+8)
ac= *_i32(a,uint32(b))
ad=0
*_u8(a,uint32(ab+ac+d))=uint8(ad)
ae= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ae+d
I=A-1
if I!=0{A=I
k=k+4
goto o
}
goto l
b:S= *_i32(a,uint32(b)+8)
C=c+1024
h=Fn38025(m,S,l+C)
a=m.M
*_i32(a,uint32(b)+8)=h
T= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=T+C
D= *_i32(a,uint32(b))
if D!=0{o=h
p=D
goto e
}
E=0
*_u8(a,uint32(h))=uint8(E)
o=h
p=E
goto e
p:base.MemoryCopy(m,o+p,B,c)
goto q
c:Z= *_i32(a,uint32(b)+8)
F=d+1024
i=Fn38025(m,Z,q+F)
a=m.M
*_i32(a,uint32(b)+8)=i
aa= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aa+F
G= *_i32(a,uint32(b))
if G!=0{s=i
t=G
goto f
}
H=0
*_u8(a,uint32(i))=uint8(H)
s=i
t=H
goto f
r:base.MemoryCopy(m,s+t,l0,d)
goto s
a:ah= *_i32(a,uint32(b)+8)
K=e+1024
j=Fn38025(m,ah,u+K)
a=m.M
*_i32(a,uint32(b)+8)=j
ai= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=ai+K
L= *_i32(a,uint32(b))
if L!=0{w=j
x=L
goto d
}
N=0
*_u8(a,uint32(j))=uint8(N)
w=j
x=N
goto d
m:base.MemoryCopy(m,w+x,J,e)
goto n
}
func Fn9940(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,n,f,g,h,i,d,b,o,e,j,k,p,q int32
var l int64
c= *_i32(a,uint32(l0))
if uint32(l1)<uint32(c){goto d
}
f=1
g=l1+f
l=base.I64_extend_i32_u(f)*base.I64_extend_i32_u(g)
h=base.I32_wrap_i64(l)
if uint32(f|g)<65536{d=h
goto e
}
if base.I32_wrap_i64(int64(uint64(l)>>32))!=0{goto f
}
i=h
g:d=i
e:b=Fn38022(m,d)
a=m.M
if b==0{goto a
}
o=int32(*_u8(a,uint32(b-4)))
if o&3==0{goto a
}
if d==0{goto a
}
base.MemoryFill(m,b,int32(0),d)
a:e= *_i32(a,uint32(l0)+4)
if c!=0{goto h
}
if e==0{goto b
}
c:Fn38023(m,e)
a=m.M
b: *_i32(a,uint32(l0))=g
*_i32(a,uint32(l0)+4)=b
j=b
i:k=l1+j
p=int32(*_u8(a,uint32(k)))
q=int32(int64(p)|int64(int32(1)<<(uint(l2)%32)))
*_u8(a,uint32(k))=uint8(q)
return
d:n= *_i32(a,uint32(l0)+4)
j=n
goto i
f:i= -1
goto g
h:if e==0{goto b
}
if c==0{goto c
}
base.MemoryCopy(m,b,e,c)
goto c
}
func Fn10127(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,h,ah,ai,aj,H,b,ak,o,p,I,al,am,J,i,an int32
var K,L,q,r,ao,ap,N,aq,ar,O,d,s,t,as,at,P int32
var j,au,Q,R,u,v,av,aw,ax,ay,S,e,az,w,T,U int32
var k,aA,aB,aC,V,c,aD,x,y,W,aE,aF,X,l,aG,Y int32
var Z,z,A,aH,aI,aa,aJ,aK,ab,f,B,C,aL,aM,ac,n int32
var aN,ad,ae,D,E,aO,aP,aQ,aR,af,g,aS,F,ag int32
switch l1{case 0:goto i
case 1:goto j
default:}
k:return
i:U= *_i32(a,uint32(l0)+8)
if U!=0{goto l
}
m:c=0
n:if c!=0{goto o
}
af=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=12
*_i32(a,uint32(g))=8515948
aS=Fn9952(m,9053814,6)
a=m.M
*_i32(a,uint32(g)+16)=af
*_i32(a,uint32(g)+12)=af
*_i32(a,uint32(g)+8)=aS
F=l0+8
p:ag= *_i32(a,uint32(F))
if ag!=0{F=ag+12
goto p
}
*_i32(a,uint32(F))=g
goto k
j:G= *_i32(a,uint32(l0)+8)
if G!=0{goto q
}
r:b=0
s:if b!=0{goto t
}
S=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=12
*_i32(a,uint32(e))=8515948
az=Fn9952(m,9053691,7)
a=m.M
*_i32(a,uint32(e)+16)=S
*_i32(a,uint32(e)+12)=S
*_i32(a,uint32(e)+8)=az
w=l0+8
u:T= *_i32(a,uint32(w))
if T!=0{w=T+12
goto u
}
*_i32(a,uint32(w))=e
return
q:h=G
v:ah= *_i32(a,uint32(h))
ai=Fn37990(m,ah,8515948)
a=m.M
if ai==0{goto w
}
H= *_i32(a,uint32(h)+12)
if H!=0{h=H
goto v
}
goto r
w:aj= *_i32(a,uint32(h)+8)
b=aj
goto s
t:ak=32
o= *_i32(a,uint32(b)+4)
if o==0{goto a
}
p= *_i32(a,uint32(b))
if p==0{goto a
}
I=1
if uint32(o-I)<uint32(p+I){goto a
}
al= *_i32(a,uint32(b)+8)
q=al
r=p
e: *_u8(a,uint32(q+r))=uint8(ak)
ao= *_i32(a,uint32(b)+8)
ap= *_i32(a,uint32(b))
N=1
aq=0
*_u8(a,uint32(ao+ap+N))=uint8(aq)
ar= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ar+N
O=9053691
d=Fn37997(m,O)
a=m.M
s= *_i32(a,uint32(b)+4)
if s==0{goto b
}
t= *_i32(a,uint32(b))
if t==0{goto b
}
if uint32(s-1)<uint32(d+t){goto b
}
as= *_i32(a,uint32(b)+8)
u=as
v=t
f:if d!=0{goto x
}
y:av= *_i32(a,uint32(b)+8)
aw= *_i32(a,uint32(b))
ax=0
*_u8(a,uint32(av+aw+d))=uint8(ax)
ay= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ay+d
return
a:am= *_i32(a,uint32(b)+8)
J=1025
i=Fn38025(m,am,o+J)
a=m.M
*_i32(a,uint32(b)+8)=i
an= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=an+J
K= *_i32(a,uint32(b))
if K!=0{q=i
r=K
goto e
}
L=0
*_u8(a,uint32(i))=uint8(L)
q=i
r=L
goto e
b:at= *_i32(a,uint32(b)+8)
P=d+1024
j=Fn38025(m,at,s+P)
a=m.M
*_i32(a,uint32(b)+8)=j
au= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=au+P
Q= *_i32(a,uint32(b))
if Q!=0{u=j
v=Q
goto f
}
R=0
*_u8(a,uint32(j))=uint8(R)
u=j
v=R
goto f
x:base.MemoryCopy(m,u+v,O,d)
goto y
l:k=U
z:aA= *_i32(a,uint32(k))
aB=Fn37990(m,aA,8515948)
a=m.M
if aB==0{goto A
}
V= *_i32(a,uint32(k)+12)
if V!=0{k=V
goto z
}
goto m
A:aC= *_i32(a,uint32(k)+8)
c=aC
goto n
o:aD=32
x= *_i32(a,uint32(c)+4)
if x==0{goto c
}
y= *_i32(a,uint32(c))
if y==0{goto c
}
W=1
if uint32(x-W)<uint32(y+W){goto c
}
aE= *_i32(a,uint32(c)+8)
z=aE
A=y
g: *_u8(a,uint32(z+A))=uint8(aD)
aH= *_i32(a,uint32(c)+8)
aI= *_i32(a,uint32(c))
aa=1
aJ=0
*_u8(a,uint32(aH+aI+aa))=uint8(aJ)
aK= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aK+aa
ab=9053814
f=Fn37997(m,ab)
a=m.M
B= *_i32(a,uint32(c)+4)
if B==0{goto d
}
C= *_i32(a,uint32(c))
if C==0{goto d
}
if uint32(B-1)<uint32(f+C){goto d
}
aL= *_i32(a,uint32(c)+8)
D=aL
E=C
h:if f!=0{goto B
}
C:aO= *_i32(a,uint32(c)+8)
aP= *_i32(a,uint32(c))
aQ=0
*_u8(a,uint32(aO+aP+f))=uint8(aQ)
aR= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aR+f
return
c:aF= *_i32(a,uint32(c)+8)
X=1025
l=Fn38025(m,aF,x+X)
a=m.M
*_i32(a,uint32(c)+8)=l
aG= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=aG+X
Y= *_i32(a,uint32(c))
if Y!=0{z=l
A=Y
goto g
}
Z=0
*_u8(a,uint32(l))=uint8(Z)
z=l
A=Z
goto g
d:aM= *_i32(a,uint32(c)+8)
ac=f+1024
n=Fn38025(m,aM,B+ac)
a=m.M
*_i32(a,uint32(c)+8)=n
aN= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=aN+ac
ad= *_i32(a,uint32(c))
if ad!=0{D=n
E=ad
goto h
}
ae=0
*_u8(a,uint32(n))=uint8(ae)
D=n
E=ae
goto h
B:base.MemoryCopy(m,D+E,ab,f)
goto C
}
func Fn10183(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,h,d,b,c,i,g,j,e int32
f=2
h=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if h!=1{e=f
goto a
}
d= *(*int32)(unsafe.Add(a,_consts[90]))
if d==0{e=f
goto a
}
b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if b!=0{goto c
}
d: *_i32(a,uint32(l1))=c
j=0
*_u8(a,uint32(b+g))=uint8(j)
e=262
a: *_i32(a,uint32(l1)+8)=e
return
b:return
c:base.MemoryCopy(m,g,d,b)
goto d
}
func Fn10186(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,c,l,n,o,p,q int32
var r int64
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
b=f-32
m.G0=b
g= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=8438485
Fn9881(m,g,9740579,b+16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0))
Fn9881(m,i,9793217,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
r=Fn9959(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=Fn9960(m,r)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=c
Fn9881(m,n,9774181,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn38023(m,c)
a=m.M
p= *_i32(a,uint32(l0))
Fn9882(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
m.G0=b+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn10273(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,j,k,d,l,n,o,p,q,r int32
var s int32
_=i
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
b=g-16
m.G0=b
c= *_i32(a,uint32(l0)+20)
if c==0{goto d
}
r= *_i32(a,uint32(l0)+8)
m.T0[c].(func(*base.Module,int32,int32))(m,r,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:h= *_i32(a,uint32(l0)+36)
if h==0{goto b
}
*_i32(a,uint32(b))=l1
i=Fn13850(m,b+12,0,9337663,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(b)+12)
l=Fn37997(m,d)
a=m.M
n= *_i32(a,uint32(l0)+36)
m.T0[n].(func(*base.Module,int32,int32,int32))(m,k,d,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
Fn11415(m,p)
a=m.M
q=m.ExcPending
if q==0{goto b
}
a:return
}
func Fn10473(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,j,b,d,k,e,l,n,f,g,h,i,o,p,q,r int32
var s,t int32
_=s
c=0
j=m.G0
b=j-16
m.G0=b
d=1
k= *_i32(a,uint32(l0)+28)
if k!=d{goto b
}
n=int32(*_u8(a,uint32(l0)+56))
if n==7{goto c
}
f=9
g=l0+48
h=6
i=1
d:Fn11503(m,f,i,0,h,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e:m.G0=b+16
return
c:p= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(p)+16)
r= *_i32(a,uint32(q)+4)
*_i32(a,uint32(b))=r
s=Fn11991(m,0,0,8503161,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto e
b:e=1
Fn11502(m,e,e)
a=m.M
l=m.ExcPending
if l==0{f=d
g=c
h=c
i=0
goto d
}
a:return
}
func Fn10547(m*base.Module,l0 int32)int32{a:=m.M
var g,e,b,j,h,c,k,i,f,d int32
g=16
if uint32(l0)<=uint32(g){goto b
}
e=l0
c:b=Fn11462(m,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=b+e
h=b+16
*_i32(a,uint32(b))=h
if 32<=uint32(l0){goto d
}
c=Fn11437(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(c)+8)=b
i=c+32
*_i32(a,uint32(c)+4)=i
*_i32(a,uint32(c))=i
f=c
d=c+16
e: *_i32(a,uint32(d)+8)=8129
*_i32(a,uint32(d)+4)=0
*_i32(a,uint32(f)+16)=f
return d
b:e=g
goto c
a:return 0
d: *_i32(a,uint32(b))=b+32
f=b
d=h
goto e
}
func Fn10604(m*base.Module,l0 int32)int64{b:=m.M
var g,a,c,h,i,d,j,k,e,l int32
var n,o,p,f int64
g=m.G0
a=g-16
m.G0=a
c= *(*int32)(unsafe.Add(b,uint32(l0)+32))
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
if c!=0{goto b
}
f=0
c:m.G0=a+16
return f
b:n=Fn37979(m,c,a+12,10)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(b,uint32(a)+12))
d=i+1
*(*int32)(unsafe.Add(b,uint32(a)+12))=d
o=Fn37979(m,d,a+12,10)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(b,uint32(a)+12))
e=k+1
*(*int32)(unsafe.Add(b,uint32(a)+12))=e
p=Fn37979(m,e,a+12,10)
b=m.M
l=m.ExcPending
if l==0{f=p+(o*100+n*10000)
goto c
}
a:return 0
}
func Fn10821(m*base.Module,l0 int32,l1 int64)int32{b:=m.M
var a,c,d,e int64
var f,g,h int32
a=l1
if uint64(a)<=250{*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(a)
return l0+1
}
if uint64(a)<=65535{*(*uint8)(unsafe.Add(b,uint32(l0)+1))=uint8(a)
f=252
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(f)
c=int64(uint64(a)>>8)
*(*uint8)(unsafe.Add(b,uint32(l0)+2))=uint8(c)
return l0+3
}
if uint64(a)<=16777215{*(*uint8)(unsafe.Add(b,uint32(l0)+1))=uint8(a)
g=253
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(g)
d=int64(uint64(a)>>16)
*(*uint8)(unsafe.Add(b,uint32(l0)+3))=uint8(d)
e=int64(uint64(a)>>8)
*(*uint8)(unsafe.Add(b,uint32(l0)+2))=uint8(e)
return l0+4
}
*(*int64)(unsafe.Add(b,uint32(l0)+1))=a
h=254
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(h)
return l0+9
}
func Fn10982(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,g,c,h,i,j,k,l,d,n int32
_=i
e=m.G0
b=e-16
m.G0=b
f= *(*int32)(unsafe.Add(a,_consts[91]))
if f!=0{goto c
}
Fn13872(m,1,9192424,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:g= *(*int32)(unsafe.Add(a,_consts[92]))
c=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l2
i=Fn13286(m,28086712,c,b)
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
func Fn10983(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,g,c,h,i,j,k,l,d,n int32
_=i
e=m.G0
b=e-16
m.G0=b
f= *(*int32)(unsafe.Add(a,_consts[91]))
if f!=0{goto c
}
Fn13872(m,1,9192484,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:g= *(*int32)(unsafe.Add(a,_consts[92]))
c=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l2
i=Fn13286(m,28086656,c,b)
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
func Fn11119(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,j,c,k,l,n,o,p,d,e int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
b=h-16
m.G0=b
i=Fn37997(m,l0)
a=m.M
j= *(*int32)(unsafe.Add(a,_consts[92]))
c=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l1
l=Fn13284(m,28087776,c,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*_u8(a,uint32(c)+4))
if o&64!=0{goto b
}
p= *_i32(a,uint32(c))
d=p-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
Fn38023(m,c)
a=m.M
b:m.G0=b+16
if l!=0{goto d
}
e= -1
e:return e
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:e=0
goto e
}
func Fn11178(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,A,d,o,p,h,b,i,c,j,B,C,k,q,r,s int32
var e,f,D,E,F,t,u,G,H,I,l,v,w,J,K,x int32
var L,N,O,P,y,z,Q,n int32
g=0
A=m.G0
d=A-272
m.G0=d
o=9439286
p=int32(*_u8(a,uint32(l1)))
if p!=0{goto d
}
s=o
e:e=s
f=0
b:D=Fn37838(m,f)
a=m.M
E=int32(*_u8(a,uint32(e)))
F=Fn37838(m,E)
a=m.M
if D-F!=0{goto f
}
t=7
g:u=l1+t
G=Fn10881(m,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{n=g
goto c
}
I=m.G0
l=I-16
m.G0=l
v=Fn14097(m,u,l+12,28254700,28254704,1)
a=m.M
w= -1
if v==w{goto h
}
J= *(*int32)(unsafe.Add(a,_consts[93]))
K=Fn37761(m,v,J)
a=m.M
x=K
i:m.G0=l+16
if x<0{goto j
}
y=1
z=0
Fn8856(m,y,z,z)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
n=y
c:m.G0=d+272
return n
d:h=l1+1
b=o
i=6
c=p
k:j=int32(*_u8(a,uint32(b)))
if j==0{e=b
f=c
goto b
}
if i==0{e=b
f=c
goto b
}
if c!=j{goto l
}
m:k=1
q=b+k
r=int32(*_u8(a,uint32(h)))
if r!=0{h=h+k
b=q
i=i-k
c=r
goto k
}
s=q
goto e
l:B=Fn37838(m,c)
a=m.M
C=Fn37838(m,j)
a=m.M
if B!=C{e=b
f=c
goto b
}
goto m
f:t=g
goto g
a:return 0
h: *(*int32)(unsafe.Add(a,_consts[94]))=44
x=w
goto i
j:L= *(*int32)(unsafe.Add(a,_consts[94]))
N=Fn10949(m,L,d+16,256)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(d))=N
Fn11192(m,l0,l3,l2,2,1,27,8635152,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
n=g
goto c
}
func Fn11213(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,c,l,d,e,n,o,f,g,b,h,p int32
var q,r int64
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
q= *_i64(a,uint32(l0)+144)
r= *_i64(a,uint32(l0)+136)
if q<=r{goto c
}
h=0
d:p=m.G0
m.G0=p+32
return h
b:base.Wasm_trap_unreachable()
for{}
c:c=int32(*_u16(a,uint32(l0)+80))
if c&8!=0{b=c
goto a
}
l= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l)+32)
if d==0{b=c
goto a
}
e=0
n=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,12,e,e)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
f=int32(*_u16(a,uint32(l0)+80))
if n!= -1{b=f
goto a
}
g=f|8
*_u16(a,uint32(l0)+80)=uint16(g)
b=g
a:h=int32(uint32(b&8)>>3)
goto d
e:return 0
}
func Fn11328(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,i,j,k,l,n,g,o,h,p,q,b int32
c= -1
d=int32(*_u8(a,uint32(l0)+8))
if base.B2i32(d!=253)&base.B2i32(d!=7)!=0{b=c
goto b
}
e=int32(*_u8(a,uint32(l1)+8))
if base.B2i32(e!=253)&base.B2i32(e!=7)!=0{b=c
goto b
}
f=Fn13254(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l1))
Fn11330(m,f,j,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(l0)+9))
if n==0{goto c
}
g= *_i32(a,uint32(l0))
o= *_i32(a,uint32(g))
h=o-1
*_i32(a,uint32(g))=h
if h!=0{goto c
}
p= *_i32(a,uint32(l0))
Fn13802(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c: *_i32(a,uint32(l0)+8)=509
*_i32(a,uint32(l0))=f
b=0
b:return b
a:return 0
}
func Fn11454(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,b,n,o,p,q,d,e,r,s,c,f,g,h int32
var i,t int32
j=m.G0
k=m.G4
if j-k<65536{goto a
}
l=m.G0
m.G0=l-32
b= *(*int32)(unsafe.Add(a,_consts[95]))
n= *_i32(a,uint32(b))
if n!=0{goto b
}
d=l0+4095
e=Fn11455(m,b,int32(uint32(d)>>12))
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if e!=0{goto d
}
h=0
e:i=h
f:t=m.G0
m.G0=t+32
return i
a:base.Wasm_trap_unreachable()
for{}
b:o= *_i32(a,uint32(b)+216)
p=m.T0[o].(func(*base.Module,int32)int32)(m,l0)
a=m.M
q=m.ExcPending
if q==0{i=p
goto f
}
c:return 0
d:s= *_i32(a,uint32(b)+8)
c=s+d&-4096
*_i32(a,uint32(b)+8)=c
f= *_i32(a,uint32(b)+12)
if uint32(c)<uint32(f){goto g
}
g=c
h: *_i32(a,uint32(b)+12)=g
h=e
goto e
g:g=f
goto h
}
func Fn11476(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,c,g,h,i,j,k,d,l int32
var e int64
f=m.G0
b=f-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[95]))
g=int32(*_u8(a,uint32(c)+172))
h=1
*_u8(a,uint32(c)+172)=uint8(h)
e=base.I64_extend_i32_u(l2)+base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l0)
if 4294967296<=uint64(e){goto a
}
j=Fn11462(m,base.I32_wrap_i64(e))
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d=j
c:l= *(*int32)(unsafe.Add(a,_consts[95]))
*_u8(a,uint32(l)+172)=uint8(g)
m.G0=b+16
return d
a: *_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
Fn11410(m,1,9513995,b)
a=m.M
i=m.ExcPending
if i==0{d=0
goto c
}
b:return 0
}
func Fn11496(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,d,o,p,e,q,c,f,g,h,r,i,j,s,t,u int32
var k,b,v,w,x,l,y int32
n=m.G0
d=n-16
m.G0=d
o=int32(*_u8(a,uint32(l1)+8))
if o==6{goto d
}
e=Fn13655(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=e
f=e
e:g=int32(*_u8(a,uint32(l0)+8))
if g==10{goto f
}
i=l0
j=g
g:switch j&255-2{case 0:goto h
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
default:k=8793884
}
w:b=k
a: *_i32(a,uint32(d)+4)=b
*_i32(a,uint32(d))=f
Fn13870(m,2,8615814,d)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if c==0{goto c
}
w=int32(*_u8(a,uint32(c)+4))
if w&64!=0{goto c
}
x= *_i32(a,uint32(c))
l=x-1
*_i32(a,uint32(c))=l
if l!=0{goto c
}
Fn11415(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c:m.G0=d+16
return
d:p= *_i32(a,uint32(l1))
c=0
f=p
goto e
b:return
u:k=8787396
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
n:s= *_i32(a,uint32(i))
t= *_i32(a,uint32(s)+16)
u= *_i32(a,uint32(t)+4)
b=u+20
goto a
f:h= *_i32(a,uint32(l0))
r=int32(*_u8(a,uint32(h)+16))
i=h+8
j=r
goto g
}
func Fn11551(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var w,b,l,f,x,g,d,n,h,o,p,q,i,y,r,s int32
var t,z,c,A,B,C,D int32
var u,j,v,k,e,E int64
_,_=A,C
w=m.G0
b=w-32
m.G0=b
*_i32(a,uint32(b)+16)=1
l= *_i32(a,uint32(l0))
f=int32(*_i8(a,uint32(l1)))
if 57<f{goto b
}
if f<=47{goto d
}
e:g=b+24
d=0
n=int32(*_u8(a,uint32(l1)))
h=base.B2i32(n==45)
o=l1+h
u=int64(*_i8(a,uint32(o)))
if base.B2i32(1<uint32(l2))&base.B2i32(u==48)!=0{c=d
goto a
}
if 19<l2-h{c=d
goto a
}
j=u-48
*_i64(a,uint32(g))=j
if n==45{goto f
}
p=1
g:if l2!=p{goto h
}
e=j
i:z=int32(*_u8(a,uint32(l1)))
if z==45{goto j
}
if e<0{c=d
goto a
}
k:c=1
a:if c==0{goto b
}
E= *_i64(a,uint32(b)+24)
A=Fn13303(m,l,E,b+8)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
l:m.G0=b+32
return
b:C=Fn13293(m,l,l1,l2,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
goto l
d:if f!=45{goto b
}
x=int32(*_u8(a,uint32(l1)+1))
if uint32((x-58)&255)<246{goto b
}
goto e
f:p=2
goto g
h:q=h^ -1+l2
v=j
i=o+1
m:y=int32(*_u8(a,uint32(i)))
r=y-48
if 9<uint32(r&255){c=d
goto a
}
k=v*10+base.I64_extend_i32_u(r)&255
*_i64(a,uint32(g))=k
s=1
t=q-s
if t!=0{q=t
v=k
i=i+s
goto m
}
e=k
goto i
j:if e-1<0{c=d
goto a
}
*_i64(a,uint32(g))=0-e
goto k
c:return
}
func Fn11666(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b,j,k int32
var l,n int64
_,_=e,h
if l2==0{goto a
}
e=28090436
f= *(*int32)(unsafe.Add(a,_consts[96]))
g= *_i32(a,uint32(l2)+360)
*(*int32)(unsafe.Add(a,_consts[96]))=g
h=28090440
l= *(*int64)(unsafe.Add(a,_consts[97]))
i=int32(*_u16(a,uint32(l1)))
if i&65534==64{goto b
}
b=4
c:n=int64(*_u32(a,uint32(l1+b)))
*(*int64)(unsafe.Add(a,_consts[97]))=n
j=Fn11667(m,l0,l1,l2,l3,l4)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
*(*int64)(unsafe.Add(a,_consts[97]))=l
*(*int32)(unsafe.Add(a,_consts[96]))=f
return j
a:c=Fn11667(m,l0,l1,0,l3,l4)
a=m.M
d=m.ExcPending
if d==0{return c
}
d:return 0
b:b=20
goto c
}
func Fn11704(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,t,b,j,u,c,v,k,w,d,e,f,l,n,o,g int32
var p,h,q,r,s int32
if l0==0{goto b
}
i= *_i32(a,uint32(l0)+20)
if i==0{goto b
}
t= *_i32(a,uint32(l0)+16)
b=t
j=i<<4
d:u=int32(*_u8(a,uint32(b+8)))
if u==0{goto a
}
c= *_i32(a,uint32(b))
v= *_i32(a,uint32(c)+20)
if v!=l3+1{goto a
}
k= *_i32(a,uint32(c)+4)
w= *_i32(a,uint32(k)+16)
if w!=l2{goto a
}
d=0
if l2==d{h=d
goto c
}
e=k+20
f=l1
l=l2
e:n=int32(*_u8(a,uint32(e)))
o=int32(*_u8(a,uint32(f)))
if n==o{goto f
}
h=n-o
c:if h==0{s=c
goto g
}
a:q=16
r=j-q
if r!=0{b=b+q
j=r
goto d
}
b:s=0
g:return s
f:g=1
p=l-g
if p!=0{e=e+g
f=f+g
l=p
goto e
}
h=d
goto c
}
func Fn11713(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,c,a,d,g,h,i,e int32
f=m.G0
c=f-16
m.G0=c
a= *(*int32)(unsafe.Add(b,uint32(l2)+16))
if a&2!=0{d=9200801
goto a
}
if a&1!=0{d=9204501
goto a
}
if a&65536!=0{d=9200997
goto a
}
if a&268435456==0{goto b
}
d=9202623
a:g= *(*int32)(unsafe.Add(b,uint32(l2)+4))
*(*int32)(unsafe.Add(b,uint32(c)))=g
h=Fn13852(m,0,d,c)
b=m.M
i=m.ExcPending
if i!=0{goto c
}
e=h
d:m.G0=c+16
return e
b: *(*int32)(unsafe.Add(b,uint32(l2)+16))=a|32768
e=0
goto d
c:return 0
}
func Fn11876(m*base.Module,l0 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l,n,o int32
e=m.G0
b=e-32
m.G0=b
f= *(*int32)(unsafe.Add(a,_consts[98]))
if uint32(f)<uint32(b){goto c
}
Fn11863(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:g= *(*int32)(unsafe.Add(a,_consts[99]))
c= *_i32(a,uint32(l0)+8)
Fn11891(m,b+8,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn11892(m,g,b+8,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=int32(*_u8(a,uint32(b)+8))
switch j-1{case 0:goto d
case 1,3:goto e
default:}
b:m.G0=b+32
return
a:return
d:Fn11878(m,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
e:d=0
k=Fn11847(m,d,70,b+8,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(k)+16)=4
goto b
}
func Fn11922(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,h,i,j,c,k,l,d,n,o,e,f,p int32
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l1)+8)
if h==1{goto b
}
f= -1
c:m.G0=b+32
return f
d:Fn11863(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:i= *(*int32)(unsafe.Add(a,_consts[98]))
if uint32(b)<=uint32(i){goto d
}
j= *(*int32)(unsafe.Add(a,_consts[99]))
c= *_i32(a,uint32(l1)+12)
Fn11891(m,b+8,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11892(m,j,b+8,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
n=Fn11887(m,l0,123,b+8,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if l2==18{goto e
}
e=int32(1)<<(uint(l2)%32)
f: *_i32(a,uint32(n)+16)=e
f=d
goto c
a:return 0
e:e=12
goto f
}
func Fn11939(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,b,i,c,j,d,k,l,e,n,o,p,q,r int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
b=h-32
m.G0=b
i=Fn37997(m,l2)
a=m.M
c=l3&1
j= *(*int32)(unsafe.Add(a,_consts[92]))
d=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,l2,i,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+12)=l3&255|l4<<8
l= *_i32(a,uint32(d)+4)
if l&64!=0{goto c
}
e=262
d: *_i32(a,uint32(b)+8)=e
n= *(*int32)(unsafe.Add(a,_consts[92]))
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+16)=o
q=Fn11933(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
m.G0=b+32
return q
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:e=6
goto d
}
func Fn11974(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,a,e,f,g,h,i,j,k,l int32
var n int64
_=k
c=0
d=m.G0
a=d-48
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+44))=c
*(*int64)(unsafe.Add(b,uint32(a)+32))=0
*(*int32)(unsafe.Add(b,uint32(a)+28))=c
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
f= *(*int32)(unsafe.Add(b,_consts[100]))
*(*int32)(unsafe.Add(b,uint32(a)+12))=f
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+28
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+32
*(*int32)(unsafe.Add(b,uint32(a)))=a+44
g=Fn11538(m,e,9602963,a)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!= -1{goto c
}
b:m.G0=a+48
return
a:return
c:i= *(*int32)(unsafe.Add(b,uint32(a)+44))
n= *(*int64)(unsafe.Add(b,uint32(a)+32))
j= *(*int32)(unsafe.Add(b,uint32(a)+28))
k=Fn11972(m,l0,i,n,j)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn12008(m*base.Module)int32{a:=m.M
var b,c,d,g,h,o,p,q,i,r,e,j,k,l,n,s int32
var f int32
b=0
c= *(*int32)(unsafe.Add(a,_consts[101]))
if c==b{f=b
goto a
}
d= *_i32(a,uint32(c)+12)
g=int32(*_u8(a,uint32(d)))
if g==1{n=d
goto b
}
h= *_i32(a,uint32(c))
o=int32(*_u8(a,uint32(h)+24))
if o&252==204{goto c
}
e=d
j=g
d:switch j-1{case 0:n=e
goto b
case 1:goto e
default:f=b
}
a:return f
b:s= *_i32(a,uint32(n)+8)
f=s+20
goto a
e:k= *_i32(a,uint32(e)+8)
if k!=0{goto f
}
l=8749315
g:return l
c:p= *(*int32)(unsafe.Add(a,_consts[102]))
q= *_i32(a,uint32(h)+16)
i= *_i32(a,uint32(p+q<<2))
r=int32(*_u8(a,uint32(i)))
e=i
j=r
goto d
f:l=k+20
goto g
}
func Fn12135(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,c,d,i,j,e,k,l,n,o,b,p,f,q,g,r int32
var s,t int32
_=l
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
d=l0+c
i=int32(*_u8(a,uint32(d)+8))
if i==0{goto c
}
e=d
d:k= *_i32(a,uint32(l1)+12)
l=Fn13664(m,l0+k,l0+h,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l1)+4)
b=l0+o
p=int32(*_u8(a,uint32(b)+9))
if p==0{goto b
}
f= *_i32(a,uint32(b))
q= *_i32(a,uint32(f))
g=q-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
r= *_i32(a,uint32(b))
Fn13802(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:t= *_i32(a,uint32(l0))
return t+28
c:Fn12090(m,c,l0)
a=m.M
j=m.ExcPending
if j==0{e=28089048
goto d
}
a:return 0
}
func Fn12180(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,c,d,i,j,e,k,l,n,o,b,p,f,q,g,r int32
var s,t int32
_=l
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
d=l0+c
i=int32(*_u8(a,uint32(d)+8))
if i==0{goto c
}
e=d
d:k= *_i32(a,uint32(l1)+12)
l=Fn13662(m,l0+k,l0+h,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l1)+4)
b=l0+o
p=int32(*_u8(a,uint32(b)+9))
if p==0{goto b
}
f= *_i32(a,uint32(b))
q= *_i32(a,uint32(f))
g=q-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
r= *_i32(a,uint32(b))
Fn13802(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:t= *_i32(a,uint32(l0))
return t+28
c:Fn12090(m,c,l0)
a=m.M
j=m.ExcPending
if j==0{e=28089048
goto d
}
a:return 0
}
func Fn12278(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,f,g,h,i,j,k,b,l,n,c,d,o,p int32
e=m.G0
f=m.G4
if e-f<65536{base.Wasm_trap_unreachable()
for{}
}else{g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+20)
i= *_i32(a,uint32(h)+32)
m.T0[i].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{return
}
k=int32(*_u8(a,uint32(l3)+27))
if k==0{}else{b= *_i32(a,uint32(l2))
l= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l3)+12)
c=l4+n
d= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(c)+8)=d
*_i32(a,uint32(c)+4)=l
*_i32(a,uint32(c))=b
if d&65280==0{}else{o= *_i32(a,uint32(b))
*_i32(a,uint32(b))=o+1
}
}
p=m.G0
m.G0=p+32
return
}
}
func Fn12358(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,b,c,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s int64
_,_=f,i
d=m.G0
b=d-16
m.G0=b
c= *_i32(a,uint32(l3)+16)
if c!=8{goto b
}
e=int32(*_u8(a,uint32(l1)+8))
if e!=6{goto b
}
f=Fn13677(m,l1,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c:m.G0=b+16
return
b:h= *_i32(a,uint32(c<<2)+uint32(_consts[103]))
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l4)+12)
l= *_i32(a,uint32(k)+4)
n=Fn12057(m,l0,b,int32(uint32(l)>>31))
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto d
}
Fn13803(m,b)
a=m.M
r=m.ExcPending
if r==0{goto c
}
a:return
d:Fn13803(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=q
s= *_i64(a,uint32(b))
*_i64(a,uint32(l1))=s
goto c
}
func Fn12397(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,j,k,c,l,d,n,e,o,p,q int32
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(l1)+32)
b=l0+h
i=int32(*_u8(a,uint32(b)+8))
if i==0{goto c
}
d:Fn12382(m,l0+g,l0+f,b,l1,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l1)+8)
c=l0+k
l=int32(*_u8(a,uint32(c)+9))
if l==0{goto b
}
d= *_i32(a,uint32(c))
n= *_i32(a,uint32(d))
e=n-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
o= *_i32(a,uint32(c))
Fn13802(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:q= *_i32(a,uint32(l0))
return q+56
c: *_i32(a,uint32(b)+8)=1
goto d
a:return 0
}
func Fn12407(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,j,e,k,f,l,d,n,o int32
var g,h,c,p int64
i= *_i32(a,uint32(l1)+4)
b=l0+i
j=int32(*_u8(a,uint32(b)+8))
if j==4{g= *_i64(a,uint32(b))
h=g+1
if h<g{e=5
*_i32(a,uint32(b)+8)=e
c=4890909195324358656
f=e
}else{k= *_i32(a,uint32(b)+8)
c=h
f=k
}
*_i64(a,uint32(b))=c
l= *_i32(a,uint32(l1)+12)
d=l0+l
*_i32(a,uint32(d)+8)=f
p=int64(uint64(c)>>32)
*_u32(a,uint32(d)+4)=uint32(p)
*_u32(a,uint32(d))=uint32(c)
return l1+28
}
n=Fn12406(m,l0,l1)
a=m.M
o=m.ExcPending
if o!=0{return 0
}
return n
}
func Fn12413(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,j,e,k,f,l,d,n,o int32
var g,h,c,p int64
i= *_i32(a,uint32(l1)+4)
b=l0+i
j=int32(*_u8(a,uint32(b)+8))
if j==4{g= *_i64(a,uint32(b))
h=g-1
if g<=h{e=5
*_i32(a,uint32(b)+8)=e
c= -4332462841530417152
f=e
}else{k= *_i32(a,uint32(b)+8)
c=h
f=k
}
*_i64(a,uint32(b))=c
l= *_i32(a,uint32(l1)+12)
d=l0+l
*_i32(a,uint32(d)+8)=f
p=int64(uint64(c)>>32)
*_u32(a,uint32(d)+4)=uint32(p)
*_u32(a,uint32(d))=uint32(c)
return l1+28
}
n=Fn12412(m,l0,l1)
a=m.M
o=m.ExcPending
if o!=0{return 0
}
return n
}
func Fn12459(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,d,i,b,j,k,l,n,o,c,p,e,q,f,r,s int32
var t,g int32
h= *_i32(a,uint32(l1)+12)
d=l0+h
i= *_i32(a,uint32(l1)+8)
b=l0+i
j=int32(*_u8(a,uint32(b)+8))
if j==6{goto c
}
*_i32(a,uint32(l0))=l1
l=Fn13655(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(d))=l
o= *_i32(a,uint32(l1)+8)
c=l0+o
p=int32(*_u8(a,uint32(c)+9))
if p==0{goto b
}
e= *_i32(a,uint32(c))
q= *_i32(a,uint32(e))
f=q-1
*_i32(a,uint32(e))=f
if f!=0{goto b
}
r= *_i32(a,uint32(c))
Fn13802(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:t= *_i32(a,uint32(l0))
g=t
d:return g+28
c:k= *_i32(a,uint32(b))
*_i32(a,uint32(d))=k
g=l1
goto d
a:return 0
}
func Fn12732(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,c,j,d,k,l,n,o,p,q,r,s int32
var t,b,u int32
_,_,_=h,l,r
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h=28089408
i= *(*int32)(unsafe.Add(a,_consts[104]))
c=i+1
*(*int32)(unsafe.Add(a,_consts[104]))=c
j= *_i32(a,uint32(l1)+16)
if uint32(c)<uint32(j){b=l1
goto a
}
d=0
*(*int32)(unsafe.Add(a,_consts[104]))=d
k= *(*int32)(unsafe.Add(a,_consts[105]))
if k==d{b=l1
goto a
}
*_i32(a,uint32(l0))=l1
l=28093068
n= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=n+1
o= *_i32(a,uint32(l1)+16)
p= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[p].(func(*base.Module,int32))(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
r=28093068
s= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=s-1
t= *_i32(a,uint32(l0))
b=t
a:u=m.G0
m.G0=u+32
return b+28
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn12796(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,i,b,j,k,f,g,l,n,c,d,o,h,p int32
e= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l1)+12)
b=e+i
j= *_i32(a,uint32(e)+12)
k= *_i32(a,uint32(j))
f= *_i32(a,uint32(l1)+8)
g=1
if int32(uint32(k)>>(uint(f<<(uint(g)%32)+6)%32))&g!=0{l=Fn12794(m,l0,l1,f,b)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
return l
}
c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(c))
o= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=d
if h&65280!=0{p= *_i32(a,uint32(d))
*_i32(a,uint32(d))=p+1
}else{}
return l1+28
}
func Fn12829(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,d,c,n,g,h,o,i,j,p,q,r,k,b,s,t int32
var u,v,e,w,x,y,z,f int32
l=m.G0
d=l-16
m.G0=d
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+8)
n=int32(*_u8(a,uint32(c)+8))
if n!=7{goto d
}
u= *_i32(a,uint32(c))
v= *_i32(a,uint32(l1)+16)
e=Fn12830(m,u,v)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if e==0{goto e
}
y= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(e)+32)=y
*_i32(a,uint32(l0)+4)=e
z= *_i32(a,uint32(l0))
f=z+28
c:m.G0=d+16
return f
d:g=int32(*_u8(a,uint32(c)+8))
if g==10{goto f
}
i=c
j=g
g:switch j&255-2{case 0,1,16:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
case 7:goto n
case 8,9,13,15:goto o
case 10:goto p
case 11:goto q
case 12:goto r
case 14:goto s
case 17:goto t
default:k=8793884
}
u:b=k
a: *_i32(a,uint32(d))=b
Fn13876(m,0,8952886,d)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l0))
f=t
goto c
h:k=8787396
goto u
o:base.Wasm_trap_unreachable()
for{}
t:b=8524527
goto a
s:b=9023364
goto a
r:b=9017202
goto a
l:b=8423666
goto a
q:b=8952703
goto a
p:b=8952984
goto a
n:b=8987399
goto a
k:b=8850815
goto a
j:b=8524692
goto a
i:b=8482294
goto a
m:p= *_i32(a,uint32(i))
q= *_i32(a,uint32(p)+16)
r= *_i32(a,uint32(q)+4)
b=r+20
goto a
f:h= *_i32(a,uint32(c))
o=int32(*_u8(a,uint32(h)+16))
i=h+8
j=o
goto g
b:return 0
e:x= *_i32(a,uint32(l0))
f=x
goto c
}
func Fn12959(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,c,d,i,j,e,k,l,n,o,b,p,f,q,g,r int32
var s,t int32
_=l
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
d=l0+c
i=int32(*_u8(a,uint32(d)+8))
if i==0{goto c
}
e=d
d:k= *_i32(a,uint32(l1)+12)
l=Fn13684(m,l0+k,l0+h,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l1)+4)
b=l0+o
p=int32(*_u8(a,uint32(b)+9))
if p==0{goto b
}
f= *_i32(a,uint32(b))
q= *_i32(a,uint32(f))
g=q-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
r= *_i32(a,uint32(b))
Fn13802(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:t= *_i32(a,uint32(l0))
return t+28
c:Fn12090(m,c,l0)
a=m.M
j=m.ExcPending
if j==0{e=28089048
goto d
}
a:return 0
}
func Fn13001(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,j,k,l,n,o,p,q,r,s,t,u,v,w,x,y int32
var z,A,e,B,C,f,b,D,c,E,F,G,g,h,i,H int32
var I int64
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+4)
j=int32(*_u8(a,uint32(d)+8))
switch j-1{case 0:goto b
case 1,2:goto c
case 3:goto d
case 4:goto e
case 5:goto f
case 6:goto g
case 7:goto h
case 8:goto i
default:f=0
}
j:b=f
a:D= *_i32(a,uint32(l1)+12)
if b==0{goto k
}
g=6
h=b
l:i=l0+D
*_i32(a,uint32(i)+8)=g
*_i32(a,uint32(i))=h
H= *_i32(a,uint32(l0))
return H+28
i:z= *_i32(a,uint32(d))
A=Fn13513(m,z)
a=m.M
e= *(*int32)(unsafe.Add(a,_consts[18]))
if A!=0{goto m
}
C= *_i32(a,uint32(e)+192)
f=C
goto j
h:x= *(*int32)(unsafe.Add(a,_consts[18]))
y= *_i32(a,uint32(x)+16)
b=y
goto a
g:v= *(*int32)(unsafe.Add(a,_consts[18]))
w= *_i32(a,uint32(v)+184)
b=w
goto a
f:t= *(*int32)(unsafe.Add(a,_consts[18]))
u= *_i32(a,uint32(t)+120)
b=u
goto a
e:r= *(*int32)(unsafe.Add(a,_consts[18]))
s= *_i32(a,uint32(r)+180)
b=s
goto a
d:p= *(*int32)(unsafe.Add(a,_consts[18]))
q= *_i32(a,uint32(p)+176)
b=q
goto a
c:n= *(*int32)(unsafe.Add(a,_consts[18]))
o= *_i32(a,uint32(n)+172)
b=o
goto a
b:k= *(*int32)(unsafe.Add(a,_consts[18]))
l= *_i32(a,uint32(k)+168)
b=l
goto a
m:B= *_i32(a,uint32(e)+188)
b=B
goto a
k:c=Fn11438(m)
a=m.M
E=m.ExcPending
if E==0{*_i32(a,uint32(c)+16)=12
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
F=0
*_u8(a,uint32(c)+32)=uint8(F)
I= *(*int64)(unsafe.Add(a,_consts[107]))
*_i64(a,uint32(c)+20)=I
G= *(*int32)(unsafe.Add(a,_consts[108]))
*_i32(a,uint32(c)+28)=G
g=262
h=c
goto l
}
return 0
}
func Fn13163(m*base.Module,l0 int32){a:=m.M
var h,p,i,q,j,k,r,b,s,t,e,u,v,d,w,f int32
var x,l,n,y,z,A,B,o,g,C,D,c,E int32
var F int64
h=int32(*_u8(a,uint32(l0)+24))
p=int32(*_u8(a,uint32(h)+uint32(_consts[109])))
i= *(*int32)(unsafe.Add(a,_consts[110]))
q=int32(*_u8(a,uint32(i+h<<2)+2))
if q&128==0{}else{j=int32(*_u8(a,uint32(l0)+25))
k=int32(*_u8(a,uint32(l0)+26))
if uint32(k)<=uint32(j){}else{*_u8(a,uint32(l0)+25)=uint8(k)
*_u8(a,uint32(l0)+26)=uint8(j)
F= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(l0)+4)=base.I64_rotl(F,int64(32))
}
}
r= *(*int32)(unsafe.Add(a,_consts[111]))
b= *_i32(a,uint32(i+p<<2))
if b&65536!=0{s=int32(*_u8(a,uint32(l0)+25))
t= *_i32(a,uint32(s<<2)+uint32(_consts[112]))
e=t
}else{e=0
}
if b&131072!=0{u=int32(*_u8(a,uint32(l0)+26))
v= *_i32(a,uint32(u<<2)+uint32(_consts[112]))
d=v+e*5
}else{d=e
}
if uint32(b)<262144{c=d
}else{if b&524288!=0{w=int32(*_u8(a,uint32(l0)+27))
f=d<<1|base.B2i32(w!=0)
x= *(*int32)(unsafe.Add(a,_consts[113]))
if x!= -1{l=f+2
}else{l=f
}
if int32(uint32(b&33554432)>>25)!=0{n=l
}else{n=f
}
c=n
}else{if b&1048576!=0{y= *_i32(a,uint32(l0)+8)
c=d<<1|base.B2i32(uint32(y)<13)
}else{if b&262144!=0{z=int32(*_u8(a,uint32(l0)+53))
A= *_i32(a,uint32(z<<2)+uint32(_consts[112]))
c=A+d*5
}else{if b&16777216!=0{B= *_i32(a,uint32(l0)+16)
o=1
c=B&o|d<<(uint(o)%32)
}else{if b&2097152!=0{g=d*3
C=int32(*_u8(a,uint32(l0)+27))
switch C-18{case 0:c=g+1
default:c=g
case 16:c=g+2
}
}else{if b&33554432==0{c=d
}else{D= *(*int32)(unsafe.Add(a,_consts[113]))
c=d<<1|base.B2i32(D!= -1)
}
}
}
}
}
}
}
E= *_i32(a,uint32(r+(c+b&65535)<<2))
*_i32(a,uint32(l0))=E
return
}
func Fn13410(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f,c,g,h,i,j,d,k,e,l int32
_=i
b=Fn11462(m,24)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=1
*_i32(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=22
*_i32(a,uint32(b))=c
g=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(b+20))=uint8(g)
h=0
*_u8(a,uint32(b+21))=uint8(h)
i=Fn13409(m,l0,b,c,16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d= *_i32(a,uint32(b)+4)
if d&64!=0{goto b
}
k= *_i32(a,uint32(b))
e=k-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
if d&128!=0{goto c
}
Fn11415(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:return
a:return
c:Fn38023(m,b)
a=m.M
return
}
func Fn13420(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var f,b,g,c,h,d,i,e,j int32
var k int64
f=m.G0
b=f-16
m.G0=b
k=Fn13419(m,l0,0,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+4)=c
Fn13870(m,2,9204944,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
d= *_i32(a,uint32(c)+4)
if d&64!=0{goto a
}
i= *_i32(a,uint32(c))
e=i-1
*_i32(a,uint32(c))=e
if e!=0{goto a
}
if d&128!=0{goto c
}
Fn11415(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
a:m.G0=b+16
return k
b:return 0
c:Fn38023(m,c)
a=m.M
goto a
}
func Fn13421(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var f,b,g,c,h,d,i,e,j int32
var k int64
f=m.G0
b=f-16
m.G0=b
k=Fn13419(m,l0,1,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+4)=c
Fn13870(m,2,9204944,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
d= *_i32(a,uint32(c)+4)
if d&64!=0{goto a
}
i= *_i32(a,uint32(c))
e=i-1
*_i32(a,uint32(c))=e
if e!=0{goto a
}
if d&128!=0{goto c
}
Fn11415(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
a:m.G0=b+16
return k
b:return 0
c:Fn38023(m,c)
a=m.M
goto a
}
func Fn13608(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,i,j,f,k,l,g,h,n,o int32
c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(c)+4)
if d&16777216!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[113]))
if e== -1{goto a
}
if d&262144!=0{goto a
}
b= *_i32(a,uint32(c)+36)
if b==0{goto a
}
if b&1!=0{goto b
}
f=b
c:k= *(*int32)(unsafe.Add(a,_consts[114]))
l=int32(*_u8(a,uint32(c)))
if l==1{goto d
}
g=e
e:h=f+g<<2
n= *_i32(a,uint32(h))
if n==3{goto a
}
Fn13607(m,l0,h)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
a:return
b:i= *(*int32)(unsafe.Add(a,_consts[20]))
j= *_i32(a,uint32(i+b))
f=j
goto c
d:g=k
goto e
f:return
}
func Fn13738(m*base.Module,l0 int32){a:=m.M
var q,j,r,k,s,l,t,u,b,d,c,v,w,e,f,x int32
var n,y,g,h,z,o,i,p,A,B,C,D int32
Fn13803(m,l0+136)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
j=0
*_i32(a,uint32(l0)+144)=j
r=int32(*_u8(a,uint32(l0)+129))
if r==j{goto c
}
k= *_i32(a,uint32(l0)+120)
s= *_i32(a,uint32(k))
l=s-1
*_i32(a,uint32(k))=l
if l!=0{goto c
}
t= *_i32(a,uint32(l0)+120)
Fn13802(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
c: *_i32(a,uint32(l0)+128)=0
b= *_i32(a,uint32(l0)+88)
d=b+32
c= *_i32(a,uint32(b)+20)
v=int32(*_u8(a,uint32(b)+8))
if v&4!=0{goto f
}
if c!=0{goto g
}
*_i32(a,uint32(d))=0
d:p=0
*_u8(a,uint32(l0)+104)=uint8(p)
A= *_i32(a,uint32(b)+24)
*_u8(a,uint32(l0)+81)=uint8(base.B2i32(A==p))
B= *(*int32)(unsafe.Add(a,_consts[79]))
C= *_i32(a,uint32(l0)+112)
D= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(B+C*12)+4)=D
return
b:return
a: *_i32(a,uint32(d))=i
goto d
e:i=c
goto a
g:y= *_i32(a,uint32(b)+16)
g=0
h=y+8
h:z=int32(*_u8(a,uint32(h)))
if z!=0{i=g
goto a
}
o=g+1
if c!=o{g=o
h=h+32
goto h
}
goto e
i:w= *_i32(a,uint32(b)+16)
e=0
f=w+8
j:x=int32(*_u8(a,uint32(f)))
if x!=0{i=e
goto a
}
n=e+1
if c!=n{e=n
f=f+16
goto j
}
goto e
f:if c!=0{goto i
}
*_i32(a,uint32(d))=0
goto d
}
func Fn13806(m*base.Module,l0 int32){a:=m.M
var h,b,c,i,d,j,g,k,e,f int32
h=int32(*_u8(a,uint32(l0)+9))
if h==0{goto a
}
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b))
i=int32(*_u8(a,uint32(l0)+8))
if i!=10{goto c
}
if c!=1{goto d
}
d= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+8)=g
*_i32(a,uint32(l0)+4)=j
*_i32(a,uint32(l0))=d
if g&65280==0{goto a
}
k= *_i32(a,uint32(d))
e=k
f=d
b: *_i32(a,uint32(f))=e+1
a:return
c:e=c
f=b
goto b
d:e=c
f=b
goto b
}
func Fn13883(m*base.Module,l0 int32)int32{a:=m.M
var x,b,y,z,A,B,o,g,p,h,i,C,q,D,c,r int32
var s,t,d,j,E,u,e,F,G,H,I,J,v,K,L,k int32
var f,l,n,N,O,P int32
var w int64
_=N
x=m.G0
b=x-16
m.G0=b
y=int32(*(*uint8)(unsafe.Add(a,_consts[115])))
if y!=0{goto f
}
B= *(*int32)(unsafe.Add(a,_consts[101]))
if base.B2i32(B!=0)==0{goto g
}
o= *(*int32)(unsafe.Add(a,_consts[96]))
if o!=0{c=o
goto b
}
g=0
p= *(*int32)(unsafe.Add(a,_consts[101]))
if p==g{c=g
goto b
}
h=p
h:i= *_i32(a,uint32(h)+12)
if i!=0{goto i
}
j:q= *_i32(a,uint32(h)+32)
if q!=0{h=q
goto h
}
c=g
b:if c!=0{goto k
}
r=9160371
l:s=0
w= *(*int64)(unsafe.Add(a,_consts[97]))
if w== -1{goto m
}
f=base.I32_wrap_i64(w)
c:l=r
n=f
d: *_i32(a,uint32(b)+8)=l0
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=l
N=Fn13850(m,b+12,0,8633298,b)
a=m.M
O=m.ExcPending
if O!=0{goto n
}
P= *_i32(a,uint32(b)+12)
m.G0=b+16
return P
f:z= *(*int32)(unsafe.Add(a,_consts[116]))
A= *(*int32)(unsafe.Add(a,_consts[117]))
l=z+20
n=A
goto d
g:l=8707961
n=0
goto d
o:D= *_i32(a,uint32(i)+104)
c=D
goto b
i:C=int32(*_u8(a,uint32(i)))
if C!=1{goto o
}
goto j
k:r=c+20
goto l
m:t= *(*int32)(unsafe.Add(a,_consts[101]))
if t==0{k=s
goto e
}
d=t
p:j= *_i32(a,uint32(d)+12)
if j!=0{goto q
}
r:u= *_i32(a,uint32(d)+32)
if u!=0{d=u
goto p
}
k=s
e:f=k
goto c
s:e= *_i32(a,uint32(d))
if e==0{goto t
}
H= *(*int32)(unsafe.Add(a,_consts[61]))
if H==0{goto a
}
I=int32(*_u8(a,uint32(e)+24))
if I!=149{goto a
}
J= *_i32(a,uint32(e)+20)
if J!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[118]))
if v==0{goto a
}
K= *_i32(a,uint32(v)+20)
f=K
goto c
q:E=int32(*_u8(a,uint32(j)))
if E!=1{goto s
}
goto r
t:F= *_i32(a,uint32(j)+68)
G= *_i32(a,uint32(F)+20)
f=G
goto c
a:L= *_i32(a,uint32(e)+20)
k=L
goto e
n:return 0
}
func Fn14176(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e,f,g,h,i,j int32
d=m.G0
b=d-32
m.G0=b
c=Fn31601(m,l1,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c!=0{goto b
}
g= *_i32(a,uint32(l0))
if g!=0{goto c
}
d: *_i32(a,uint32(b)+28)=0
*_i64(a,uint32(b)+20)=1
*_i32(a,uint32(b)+12)=1
*_i64(a,uint32(b)+4)=12884901889
*_i32(a,uint32(b)+16)=b+20
Fn14156(m,l0,l0,b+4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
m.G0=b+32
return
e:Fn14149(m,9722699)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
b:if c== -2{goto e
}
Fn14151(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:h= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=base.B2i32(h!=1)
goto d
}
func Fn14315(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,b,d,e,l,f,c,g,h,i int32
j=int32(*_u8(a,uint32(l0)+8))
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0))
if uint32(k-b)<4{goto a
}
d= *_i32(a,uint32(b))
e=b+4
*_i32(a,uint32(l0))=e
l= *_i32(a,uint32(l0)+4)
if uint32(d)<uint32(l-e){c=d
g=0
goto b
}
a:f=1
*_u8(a,uint32(l0)+8)=uint8(f)
c=0
g=f
b:if l1!=0{goto c
}
d:if g==0{goto e
}
i=9844351
f:return i
c: *_i32(a,uint32(l1))=c
goto d
e:h= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=h+c+1
i=h
goto f
}
func Fn14350(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,g,h,i,d,j,k,l,n,o,c int32
var p int64
var q float64
e=m.G0
b=e-32
m.G0=b
*_i64(a,uint32(b)+24)=0
f= *_i32(a,uint32(l0)+4)
p= *_i64(a,uint32(f))
Fn14317(m,b+24,p)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn14317(m,b+24,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn14316(m,b+24,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= -1
j=Fn14347(m,l0,-5,b+24,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{c=d
goto b
}
l=int32(*_u8(a,uint32(b)+16))
if l!=5{c=d
goto b
}
q= *_f64(a,uint32(b)+8)
*_i64(a,uint32(l3))=base.I64_trunc_sat_f64_s(q)
n=int32(*_u16(a,uint32(l0)+80))
o=n&65527
*_u16(a,uint32(l0)+80)=uint16(o)
c=0
b:m.G0=b+32
return c
a:return 0
}
func Fn14370(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,k,c,h,d,i,e,l,n,b,o,p,j,q,r,f int32
g=0
k= *_i32(a,uint32(l2))
c= *_i32(a,uint32(l0))
h=k-c
if 1073741822<h{f=g
}else{d=1
i=h<<(uint(d)%32)
if uint32(i)<=uint32(d){e=d
}else{e=i
}
if c!=0{l=Fn38025(m,c,e)
a=m.M
b=l
}else{n=Fn38022(m,e)
a=m.M
b=n
}
if b==0{f=g
}else{o= *_i32(a,uint32(l1))
p= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=b+(o-p)
j=1
q= *_i32(a,uint32(l2))
r= *_i32(a,uint32(l0))
*_i32(a,uint32(l2))=b+(q-r)<<(uint(j)%32)
*_i32(a,uint32(l0))=b
f=j
}
}
return f
}
func Fn14425(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,d,i,j,k,c,e,l,n,o,p,q int32
_=o
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
b=h-16
m.G0=b
d= *(*int32)(unsafe.Add(a,_consts[119]))
if d!=0{goto d
}
k=Fn38022(m,l1)
a=m.M
c=k
e:if c==0{goto f
}
b:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(b))=9599258
n= *(*int32)(unsafe.Add(a,_consts[121]))
o=Fn37939(m,n,9740230,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn37793(m,2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:i=m.T0[d].(func(*base.Module,int32)int32)(m,l1)
a=m.M
j=m.ExcPending
if j==0{c=i
goto e
}
a:return 0
f:e= *(*int32)(unsafe.Add(a,_consts[120]))
if e==0{goto g
}
m.T0[e].(func(*base.Module,int32))(m,9599258)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn14545(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,j,w,b,x,d,k,e,f,l,n,g,h,o,p,i int32
var q,r,s,t,u,v,y int32
c=0
if l1==c{b=c
goto b
}
j= *_i32(a,uint32(l1)+28)
if j==0{b=c
goto b
}
w= *_i32(a,uint32(j))
b=w
b:x= *_i32(a,uint32(l2)+8)
if b!=x{goto a
}
if b==0{goto d
}
e: *_i32(a,uint32(l2))=l1
return 5
a:v= *_i32(a,uint32(l2)+4)
if v==0{goto c
}
y= *_i32(a,uint32(l2)+16)
if l1!=y{goto c
}
*_i32(a,uint32(v))=1
c:return 4
d:d= *_i32(a,uint32(l1)+32)
if d==0{goto a
}
k= *_i32(a,uint32(l2)+12)
if k==0{goto a
}
e= *_i32(a,uint32(k)+32)
if e==0{goto a
}
f=int32(*_u8(a,uint32(e)))
l=int32(*_u8(a,uint32(d)))
if f==l{goto f
}
r=f
s=l
g:if base.I32_extend8_s(s)<base.I32_extend8_s(r){goto h
}
t= -1
i:u=t
j:if u!=0{goto a
}
goto e
f:n=1
g=e+n
h=d+n
o=f
k:if o==0{goto l
}
p=int32(*_u8(a,uint32(h)))
i=int32(*_u8(a,uint32(g)))
q=1
if i==p{g=g+q
h=h+q
o=i
goto k
}
r=i
s=p
goto g
l:u=0
goto j
h:t=1
goto i
}
func Fn14587(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,u,h,i,j,c,k,v,l,n,o,d,p,w int32
var q,r,s,e,t,x,y,z,A,B int32
f= *_i32(a,uint32(l1)+20)
if f!=0{goto d
}
e:i=0
f:j= *_i32(a,uint32(l1)+20)
if j!=0{goto g
}
h:n=0
i:o= *_i32(a,uint32(l1)+20)
if o!=0{goto j
}
k:r=0
l:s= *_i32(a,uint32(l1)+20)
if s!=0{goto m
}
n:if i!=0{goto b
}
y= *_i32(a,uint32(l0)+76)
if y!=0{goto b
}
z= *_i32(a,uint32(l0)+uint32(_consts[122]))
*_i32(a,uint32(l0)+uint32(_consts[122]))=z|2
Fn14615(m,l0,l1,8498094)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:if n|r==0{goto o
}
c:return
d:b=f
p:g= *_i32(a,uint32(b)+4)
if g==0{goto q
}
u= *_i32(a,uint32(g))
if u==10{i=b
goto f
}
q:h= *_i32(a,uint32(b))
if h!=0{b=h
goto p
}
goto e
g:c=j
r:k= *_i32(a,uint32(c)+4)
if k==0{goto s
}
v= *_i32(a,uint32(k))
if v==60{n=c
goto i
}
s:l= *_i32(a,uint32(c))
if l!=0{c=l
goto r
}
goto h
j:d=o
t:p= *_i32(a,uint32(d)+4)
if p==0{goto u
}
w= *_i32(a,uint32(p))
if w==88{r=d
goto l
}
u:q= *_i32(a,uint32(d))
if q!=0{d=q
goto t
}
goto k
m:e=s
v:t= *_i32(a,uint32(e))
Fn14639(m,l0,l1,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if t!=0{e=t
goto v
}
goto n
a:return
o:Fn14615(m,l0,l1,8867711)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
goto c
}
func Fn14637(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,B,l,C,h,i,D,n,E,j,o,F,G,b,H int32
var I,k,p,q,c,r,J,s,t,d,u,K,v,w,x,e int32
var y,z,A,L,N,O int32
f=0
g= *_i32(a,uint32(l1)+24)
if g==f{h=f
goto a
}
B=int32(*_u8(a,uint32(g)))
if B==0{h=f
goto a
}
l=1
C=Fn37997(m,g+l)
a=m.M
h=C+l
a:i=0
if l2==i{j=i
goto b
}
D=int32(*_u8(a,uint32(l2)))
if D==0{j=i
goto b
}
n=1
E=Fn37997(m,l2+n)
a=m.M
j=E+n
b:o= *_i32(a,uint32(l0)+uint32(_consts[123]))
F= *_i32(a,uint32(o))
G= *_i32(a,uint32(F))
b=m.T0[G].(func(*base.Module,int32,int32)int32)(m,o,h+j+2)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
I=0
*_u8(a,uint32(b))=uint8(I)
k= *_i32(a,uint32(l1)+24)
if k!=0{goto e
}
f:K=Fn37997(m,b)
a=m.M
v=K+b
w=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(v))=uint8(w)
if w==0{goto g
}
x=1
e=0
h:y=int32(*_u8(a,uint32(e+(l2+x))))
*_u8(a,uint32(e+(v+x)))=uint8(y)
if y!=0{e=e+1
goto h
}
g:z= *_i32(a,uint32(l1)+24)
if z!=0{goto i
}
d: *_i32(a,uint32(l1)+24)=b
return
c:return
e:p=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(b))=uint8(p)
if p==0{goto j
}
q=1
c=0
k:r=int32(*_u8(a,uint32(c+(k+q))))
*_u8(a,uint32(c+(b+q)))=uint8(r)
if r!=0{c=c+1
goto k
}
j:J=Fn37997(m,b)
a=m.M
s=J+b
t=int32(*(*uint8)(unsafe.Add(a,_consts[124])))
*_u8(a,uint32(s))=uint8(t)
if t==0{goto l
}
d=0
m:u=int32(*_u8(a,uint32(d)+uint32(_consts[125])))
*_u8(a,uint32(d+(s+1)))=uint8(u)
if u!=0{d=d+1
goto m
}
l:goto f
i:A= *_i32(a,uint32(l0)+uint32(_consts[123]))
L= *_i32(a,uint32(A))
N= *_i32(a,uint32(L)+8)
m.T0[N].(func(*base.Module,int32,int32))(m,A,z)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
goto d
goto d
}
func Fn14640(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,f,c,g,h,q,i,j,k,r,s,t,u,d,l,e int32
var n,v,o,p int32
if l2==0{goto a
}
b= *_i32(a,uint32(l2)+24)
if b==0{goto a
}
f=int32(*_u8(a,uint32(b)))
if f==0{goto a
}
c=b+1
g=f
c:h=base.I32_extend8_s(g)
if uint32(h)<=127{goto d
}
i=0
e:if i==0{goto f
}
k= *_i32(a,uint32(l0)+68)
r= *_i32(a,uint32(k)+28)
if r!=0{goto g
}
h:u= *_i32(a,uint32(l0)+256)
if u==0{goto a
}
i:d= *_i32(a,uint32(l2)+24)
l=int32(*_u8(a,uint32(d)))
if l!=0{goto j
}
b: *_i32(a,uint32(l2)+24)=d
a:return
d:q= *_i32(a,uint32(h<<2)+uint32(_consts[126]))
i=int32(uint32(q)>>6)&1
goto e
f:j=int32(*_u8(a,uint32(c)))
if j!=0{c=c+1
g=j
goto c
}
goto a
g:Fn14611(m,l0,l1,l2,550)
a=m.M
s=m.ExcPending
if s!=0{goto k
}
t= *_i32(a,uint32(k)+28)
if t!=0{goto i
}
goto h
k:return
j:e=d
n=l
l:v=Fn14713(m,base.I32_extend8_s(n))
a=m.M
*_u8(a,uint32(e))=uint8(v)
o=e+1
p=int32(*_u8(a,uint32(o)))
if p!=0{e=o
n=p
goto l
}
goto b
goto b
}
func Fn14966(m*base.Module,l0 int32){a:=m.M
var e,f,g,c,b,d,h,i,j,k int32
e=m.G0
f=m.G4
if e-f<65536{goto d
}
g=m.G0
m.G0=g-32
if l0!=0{goto e
}
a:k=m.G0
m.G0=k+32
return
d:base.Wasm_trap_unreachable()
for{}
e:c= *_i32(a,uint32(l0)+uint32(_consts[127]))
b= *_i32(a,uint32(l0)+uint32(_consts[128]))
d= *_i32(a,uint32(l0))
if d!=0{goto f
}
if b==0{goto b
}
m.T0[b].(func(*base.Module,int32,int32))(m,c,l0)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
goto a
b:Fn38023(m,l0)
a=m.M
goto a
g:Fn38023(m,d)
a=m.M
goto b
f:if b==0{goto g
}
m.T0[b].(func(*base.Module,int32,int32))(m,c,d)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
m.T0[b].(func(*base.Module,int32,int32))(m,c,l0)
a=m.M
i=m.ExcPending
if i==0{goto a
}
c:return
}
func Fn15044(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,c int32
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(e)+4)
if d!=f{goto a
}
b= *_i32(a,uint32(l1)+36)
if b==0{goto c
}
h= *_i32(a,uint32(l1)+20)
i= *_i32(a,uint32(l1)+56)
if h!=i{goto b
}
j= *_i32(a,uint32(l1)+16)
if j!=l2{goto b
}
k= *_i32(a,uint32(l1)+24)
if k==2{*_i32(a,uint32(l1)+24)=l3
return
}
a:return
c: *_i32(a,uint32(l1)+24)=l3
*_i32(a,uint32(l1)+16)=l2
*_i32(a,uint32(l1)+36)=1
g= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l1)+20)=g
return
b:c=1
*_u8(a,uint32(l1)+54)=uint8(c)
*_i32(a,uint32(l1)+24)=2
*_i32(a,uint32(l1)+36)=b+c
goto a
}
func Fn15083(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,i,d,j,k,l,e,n,o,f,g,p,b int32
c= -1
if l0==0{b=c
goto a
}
h=int32(*_u8(a,uint32(l0)+20))
if h&7!=0{b=c
goto a
}
if l2==0{goto b
}
if l1==0{b=c
goto a
}
i= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l0)+8)
if uint32(i-d)<uint32(l2){goto c
}
e=d
d:if l2!=0{goto e
}
f:o= *_i32(a,uint32(l0)+8)
f=o+l2
*_i32(a,uint32(l0)+8)=f
g=0
p= *_i32(a,uint32(l0))
*_u8(a,uint32(p+f))=uint8(g)
b=g
a:return b
b:return 0
c:j=Fn15076(m,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto g
}
if j<0{b=c
goto a
}
l= *_i32(a,uint32(l0)+8)
e=l
goto d
g:return 0
e:n= *_i32(a,uint32(l0))
base.MemoryCopy(m,n+e,l1,l2)
goto f
}
func Fn15087(m*base.Module)int32{a:=m.M
var f,g,h,i,b,j,k,c,l,n,o,p,d,e,q int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
i= *(*int32)(unsafe.Add(a,_consts[129]))
b=m.T0[i].(func(*base.Module,int32)int32)(m,20)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto c
}
d=0
d:e=d
e:q=m.G0
m.G0=q+32
return e
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c: *_i32(a,uint32(b)+12)=3
*_i64(a,uint32(b)+4)=1099511627776
k= *(*int32)(unsafe.Add(a,_consts[129]))
c=m.T0[k].(func(*base.Module,int32)int32)(m,256)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+16)=c
if c!=0{*_i32(a,uint32(b))=c
p=0
*_u8(a,uint32(c))=uint8(p)
d=b
goto d
}
n= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[n].(func(*base.Module,int32))(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
goto e
}
func Fn15349(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,b,f,g,j,h,k,i,l,d int32
c=0
if l0==c{d=c
goto a
}
if l1==0{d=c
goto a
}
*_i32(a,uint32(l1))=0
e=int32(*_u8(a,uint32(l0)))
if e==58{goto b
}
b=1
f=e
c:g=f&255
if g==0{goto b
}
if g!=58{goto d
}
h=l0+b
k=int32(*_u8(a,uint32(h)))
if k==0{goto b
}
i=Fn15577(m,l0,b-1)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
if i==0{goto f
}
*_i32(a,uint32(l1))=i
return h
a:return d
b:d=l0
goto a
d:j=int32(*_u8(a,uint32(l0+b)))
b=b+1
f=j
goto c
e:return 0
f:return 0
}
func Fn15491(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,i,j,k,b,l,n,c,o,p,d,q,r int32
var s,t int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l0!=0{goto d
}
e:t=m.G0
m.G0=t+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn15401(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(l0)+40)
Fn15488(m,i,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b!=0{goto f
}
g:c= *_i32(a,uint32(l0)+48)
if c!=0{goto h
}
i:d= *_i32(a,uint32(l0)+52)
if d!=0{goto j
}
b:r= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[r].(func(*base.Module,int32))(m,l0)
a=m.M
s=m.ExcPending
if s==0{goto e
}
a:return
f:l= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto g
h:o= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[o].(func(*base.Module,int32))(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto i
j:Fn15766(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn15548(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,i,c,j,d,k,l,n,e,o,p,q,r int32
_=l
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
if l0!=0{goto c
}
d:r=m.G0
m.G0=r+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(l0)+20)
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+12)
if c!=0{goto g
}
h:d= *_i32(a,uint32(l0)+8)
if d!=0{goto i
}
j:e= *_i32(a,uint32(l0)+16)
if e!=0{goto k
}
l:p= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[p].(func(*base.Module,int32))(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto d
e:Fn15073(m,b)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l0)+20)=0
goto f
}
a:return
g:Fn15129(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto h
i:k= *_i32(a,uint32(l0))
l=m.T0[d].(func(*base.Module,int32)int32)(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto j
k:Fn15073(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
goto l
}
func Fn15679(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,b int32
var s,t,u,v int32
_,_,_,_,_,_=c,f,i,o,q,u
c=Fn15539(m,l1,11,9608194)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0))
f=Fn15573(m,l1,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+4)
if h!=0{goto b
}
q=Fn15539(m,l1,8,9608263)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=l0+8
c:s= *_i32(a,uint32(b))
Fn15574(m,l1,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d:u=Fn15539(m,l1,3,9791109)
a=m.M
v=m.ExcPending
if v==0{return
}
a:return
b:i=Fn15539(m,l1,8,9609296)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+4)
Fn15574(m,l1,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+8)
if n==0{goto d
}
o=Fn15539(m,l1,1,9718121)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=l0+8
goto c
}
func Fn15709(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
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
c:d= *_i32(a,uint32(b)+32)
if d==0{goto a
}
m.T0[d].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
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
func Fn15761(m*base.Module)int32{b:=m.M
var g,h,i,j,a,k,c,l,n,d,e,f,o int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
j= *(*int32)(unsafe.Add(b,_consts[129]))
a=m.T0[j].(func(*base.Module,int32)int32)(m,88)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if a!=0{goto c
}
e=0
d:f=e
e:o=m.G0
m.G0=o+32
return f
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:base.MemoryFill(m,a,int32(0),int32(88))
*(*int32)(unsafe.Add(b,uint32(a)+72))= -1
c=Fn15747(m,a)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+28))=c
if c!=0{d=0
*(*int32)(unsafe.Add(b,uint32(a)+24))=d
*(*int32)(unsafe.Add(b,uint32(a)+20))=c
*(*int32)(unsafe.Add(b,uint32(c)))=1
*(*int32)(unsafe.Add(b,uint32(a)+80))=d
e=a
goto d
}
Fn15751(m,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
goto e
}
func Fn15810(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,d,h,e,i,j,k,l,f,n,o,p,q int32
b=Fn15305(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c= *_i32(a,uint32(l0)+12)
if b==0{goto b
}
if c!=0{goto c
}
d:f= *_i32(a,uint32(l0)+152)
if f!=0{goto e
}
f:o=Fn15268(m,b,l1,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn15304(m,b)
a=m.M
q=m.ExcPending
if q==0{return o
}
a:return 0
b:d=0
if c==d{goto g
}
e=d
h:i= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=i+1
j= *_i32(a,uint32(l0))
Fn15147(m,c,e,j,18,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
g:h= *_i32(a,uint32(l0)+4)
e=h
goto h
c:l= *_i32(a,uint32(l0))
if b!=0{goto i
}
j:goto d
i: *_i32(a,uint32(b)+500)=l
*_i32(a,uint32(b)+496)=c
goto j
e:n= *_i32(a,uint32(l0)+156)
if b!=0{goto k
}
l:goto f
k: *_i32(a,uint32(b)+508)=n
*_i32(a,uint32(b)+504)=f
goto l
}
func Fn15901(m*base.Module,l0 int32)int32{e:=m.M
var c,d,a,f,b int32
c=0
d= *(*int32)(unsafe.Add(e,uint32(l0)))
switch d-2{case 0,19,20,21,22:goto c
case 1,7,8,9,10,11,16,17,18:b=c
goto b
case 2,3,12:a=36
goto a
case 4,5,6:goto d
case 13:goto e
case 14:goto f
case 15,23:goto g
case 24:goto h
default:}
if d!=2000{b=c
goto b
}
h:a=20
a:f= *(*int32)(unsafe.Add(e,uint32(l0+a)))
b=f
b:return b
f:a=32
goto a
d:a=16
goto a
g:a=24
goto a
c:a=12
goto a
e:a=52
goto a
}
func Fn16090(m*base.Module,l0 int32)int32{a:=m.M
var d,g,j,k,b,l,e,n,o,f,p,q,r,h,s,i int32
var t,u,c int32
d=0
if l0==d{goto c
}
g= *_i32(a,uint32(l0)+4)
if g==0{goto d
}
j= *_i32(a,uint32(g))
k= *_i32(a,uint32(j))
b=k
e:if b==0{c=d
goto a
}
if b==0{goto f
}
l= *_i32(a,uint32(b)+8)
e=l
g:if e==0{c=d
goto a
}
n= *_i32(a,uint32(e)+4)
if n&-2!=4{goto h
}
o= *_i32(a,uint32(l0))
f=Fn15573(m,o,9357749)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if f<0{goto i
}
q= *_i32(a,uint32(l0)+16)
if q!=0{goto j
}
i=f
k:t= *_i32(a,uint32(l0)+4)
Fn15479(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
c=i
a:return c
c:return-1
d:b=0
goto e
f:e=0
goto g
h:return-1
b:return 0
i:return-1
j:r= *_i32(a,uint32(l0))
h=Fn15573(m,r,9843598)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if h<0{c= -1
goto a
}
i=f+h
goto k
}
func Fn16412(m*base.Module,l0 int32)int32{a:=m.M
var b,e,d,f,g,h int32
var c int64
b=Fn18827(m,8,9131380,67)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
c= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+4)=0
if c&4294901760==0{goto c
}
d=Fn18843(m,base.I32_wrap_i64(int64(uint64(c)>>32)),int32(uint32(base.I32_wrap_i64(c))>>16),9131380,74)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d!=0{goto d
}
Fn18829(m,0,9131380,60)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,b,9131380,61)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
b:return 0
c:return b
d:return b
}
func Fn16418(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,h,i,c,j,k,l,n,o,g,d,p,q,r,b int32
_,_=k,q
e= *_i32(a,uint32(l0)+292)
if e!=0{goto c
}
c=Fn17197(m,24127388)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+292)=c
if c==0{goto d
}
k=Fn17205(m,c,9,1,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e:n= *_i32(a,uint32(l0)+296)
Fn17985(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
*_i32(a,uint32(l0)+296)=g
d=1
if l1==g{b=d
goto b
}
if l2==0{b=d
goto b
}
p= *_i32(a,uint32(l0)+292)
q=Fn17210(m,p,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=d
b:return b
c:f=0
h=Fn17205(m,e,1,f,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if 0<=h{goto e
}
b=0
goto b
a:return 0
d:return 0
}
func Fn16430(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,c,d,h,i,j,k,l,n,o,p,q int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+16)
c=1
*_i32(a,uint32(l0)+16)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+12)
if d!=0{goto d
}
e:Fn18789(m,0,l0,l0+24)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+4)
Fn16427(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+20)
Fn19031(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn18829(m,l0,9133944,1489)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
d:h= *_i32(a,uint32(d)+20)
m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
i=m.ExcPending
if i==0{goto e
}
a:return
}
func Fn16441(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,c,h,b,i,j,k,d,l,n,o,p int32
_=n
e= *_i32(a,uint32(l0))
if e==129{goto b
}
b=Fn17197(m,24127568)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto c
}
n=Fn17218(m,b,104,0,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn16438(m,l0,b,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 1
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9133944,1773,9021743)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,20,356,c,c)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9133944,1780,9021743)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=0
Fn17930(m,20,524295,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
}
func Fn16615(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,i,c,j,k,l,b int32
*_i64(a,uint32(l0)+748)=0
Fn16616(m,l0+752,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn16940(m,l0,l0+756,l0+760)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{b=0
goto b
}
g= *_i32(a,uint32(l0)+1972)
if g==0{goto c
}
d:c=1
j=int32(*_u8(a,uint32(l0)+2700))
if j&32!=0{b=c
goto b
}
k= *_i32(a,uint32(l0)+752)
*_i32(a,uint32(l0)+752)=k|64
l= *_i32(a,uint32(l0)+748)
*_i32(a,uint32(l0)+748)=l|32
b=c
b:return b
a:return 0
c:h= *_i32(a,uint32(l0)+752)
*_i32(a,uint32(l0)+752)=h|16
i= *_i32(a,uint32(l0)+748)
*_i32(a,uint32(l0)+748)=i|456
goto d
}
func Fn16659(m*base.Module,l0 int32){a:=m.M
var b,g,c,i,d,f,j,k,l,n,o,p,q,r,s,t int32
var h,e,u,v int32
b= *_i32(a,uint32(l0)+68)
g= *_i32(a,uint32(b)+4)
c= *_i32(a,uint32(g))
if c!=0{goto b
}
c:if c!=0{goto d
}
e:v= *_i32(a,uint32(b)+4)
*_i64(a,uint32(b))=0
*_i32(a,uint32(b)+4)=v
return
b:i= *_i32(a,uint32(c)+12)
*_i32(a,uint32(g))=i
goto c
d:d=c
f:f= *_i32(a,uint32(d)+8)
j= *_i32(a,uint32(l0))
k=int32(*_u8(a,uint32(j)+2008))
if k&2!=0{goto g
}
h:p= *_i32(a,uint32(f)+16)
Fn18829(m,p,9135660,65)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(d)+8)
Fn18829(m,r,9135660,66)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn16305(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(h))
if e!=0{goto i
}
j:if e!=0{d=e
goto f
}
goto e
g:l= *_i32(a,uint32(f)+16)
n= *_i32(a,uint32(f)+20)
Fn18832(m,l,n)
a=m.M
o=m.ExcPending
if o==0{goto h
}
a:return
i:u= *_i32(a,uint32(e)+12)
*_i32(a,uint32(h))=u
goto j
}
func Fn16748(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,d,g,h,i,j,k,l,n,o,p,q,r,s int32
var c int32
b=0
if l0==b{c=b
goto a
}
e= *_i32(a,uint32(l0)+2572)
if e==0{c=b
goto a
}
f= *_i32(a,uint32(e)+620)
if f==0{c=b
goto a
}
d=f+l2*28
g= *_i32(a,uint32(d))
if g==0{goto c
}
h= *_i32(a,uint32(d)+8)
if h==0{goto c
}
i=Fn18870(m,l3,base.I64_extend_i32_u(l1),2)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i==0{c=b
goto a
}
k= *_i32(a,uint32(d))
l= *_i32(a,uint32(d)+8)
n=Fn18873(m,l3,k,l,2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{goto d
}
c=b
a:return c
d:c=1
goto a
c:p=Fn18870(m,l3,base.I64_extend_i32_u(l1),2)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{c=b
goto a
}
r=Fn18870(m,l3,0,2)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r==0{c=b
goto a
}
goto d
b:return 0
}
func Fn16869(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,h,i,j,d,k,l,n,o,p,q,r,b,s int32
var c int32
var t int64
e= *_i32(a,uint32(l0)+1896)
f=int32(*_u8(a,uint32(e)+768))
if 3<uint32((f-1)&255){c=2
goto c
}
g=Fn18870(m,l1,1,2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto b
}
i=Fn18859(m,l1,2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto b
}
d=1
k= *_i32(a,uint32(l0)+1896)
t=int64(*_u8(a,uint32(k)+768))
l=Fn18870(m,l1,t,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
o=Fn18860(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{c=d
goto c
}
b:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9123752,1644,8762540)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=b
c:return c
a:return 0
}
func Fn16875(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,b,u int32
c= *_i32(a,uint32(l0)+908)
if c==0{goto c
}
d=Fn18870(m,l1,16,2)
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
h=Fn18859(m,l1,2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
j= *_i32(a,uint32(l0)+908)
k= *_i32(a,uint32(l0)+912)
l=Fn18873(m,l1,j,k,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
o=Fn18860(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q=Fn18860(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
return 1
c:return 2
b:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9123752,1846,8710189)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
u=m.ExcPending
if u==0{return 0
}
a:return 0
}
func Fn16898(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,b,c,i,j,k,l,n int32
d=m.G0
e=m.G4
if d-e<65536{goto d
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+128)
if g!=0{goto e
}
f: *_i32(a,uint32(l0)+128)=1
b= *_i32(a,uint32(l0)+2720)
if b==0{goto b
}
c= *_i32(a,uint32(b)+64)
if c==0{goto b
}
i= *_i32(a,uint32(l0)+2728)
m.T0[c].(func(*base.Module,int32,int32))(m,i,1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
b: *_i32(a,uint32(l0)+96)=1
if l1== -1{goto a
}
k= *_i32(a,uint32(l0)+2724)
if k==0{goto a
}
Fn16348(m,l0,2,l1)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
a:n=m.G0
m.G0=n+32
return
d:base.Wasm_trap_unreachable()
for{}
e:h= *_i32(a,uint32(l0)+96)
if h==1{goto a
}
goto f
c:return
}
func Fn16968(m*base.Module,l0 int32)int32{a:=m.M
var e,k,l,n,o,g,p,q,c,b,r,h,f,s,i,t int32
var u,d,j int32
e=0
k= *_i32(a,uint32(l0)+60)
if k==e{goto c
}
if l0==0{c=e
goto a
}
l= *_i32(a,uint32(l0))
if l!=0{c=e
goto a
}
n= *_i32(a,uint32(l0)+60)
if n==0{goto d
}
g= *_i32(a,uint32(l0)+2000)
if g!=0{c=g
goto a
}
p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(p)+184)
c=q
a:b=c
e:if b==0{goto c
}
if b==0{goto f
}
r= *_i32(a,uint32(b))
h=r
g:if h!=0{j=b
goto h
}
c:f=0
if l0==f{d=f
goto b
}
s= *_i32(a,uint32(l0))
if s!=0{d=f
goto b
}
i= *_i32(a,uint32(l0)+1996)
if i!=0{d=i
goto b
}
t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t)+180)
d=u
b:j=d
h:return j
d:o= *_i32(a,uint32(l0)+656)
b=o
goto e
f:h= -1
goto g
}
func Fn17004(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,c,i,j,k,b,l,n,o,d,p,q,r,e int32
f= *_i32(a,uint32(l0)+4)
if l2!=f&-257{goto c
}
j= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0))
b=Fn17317(m,j,k,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto d
}
q=int32(*_u8(a,uint32(l0)+5))
if q&1!=0{goto e
}
b:return b
c:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9121468,524,8765807)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
Fn17930(m,13,225,c,c)
a=m.M
i=m.ExcPending
if i==0{return 0
}
a:return 0
d:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9121468,530,8765807)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
Fn17930(m,13,105,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
e:r= *_i32(a,uint32(b)+4)
if r!=0{e=1
goto f
}
e=0
f: *_i32(a,uint32(b)+12)=e
goto b
goto b
}
func Fn17014(m*base.Module,l0 int32){a:=m.M
var c,e,f,g,h,i,b,j,k,l,d,n int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+20)
if c&4!=0{goto c
}
b=c
d:if b&8!=0{goto e
}
d=b
f:if d&1==0{goto b
}
Fn18829(m,l0,9122547,380)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:return
c:e= *_i32(a,uint32(l0))
Fn18829(m,e,9122547,369)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+4)
Fn18829(m,g,9122547,370)
a=m.M
h=m.ExcPending
if h==0{*_i64(a,uint32(l0))=0
i= *_i32(a,uint32(l0)+20)
b=i
goto d
}
a:return
e:j= *_i32(a,uint32(l0)+16)
Fn18829(m,j,9122547,375)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i64(a,uint32(l0)+12)=0
l= *_i32(a,uint32(l0)+20)
d=l
goto f
}
func Fn17152(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b,g,h,i,j,k,l,n,o,p,q,r int32
var s,t int32
if l0!=0{goto c
}
d:return
c:c= *_i32(a,uint32(l0))
Fn20024(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+4)
Fn19968(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b!=0{goto e
}
f:r= *_i32(a,uint32(l0)+36)
Fn18829(m,r,9125212,35)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18829(m,l0,9125212,36)
a=m.M
t=m.ExcPending
if t==0{goto d
}
a:return
e:g= *_i32(a,uint32(b)+4)
Fn17140(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+8)
Fn17052(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b)+12)
Fn18570(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+24)
if n!=0{goto g
}
b:Fn18829(m,b,9118582,45)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto f
g:o= *_i32(a,uint32(b)+20)
Fn18829(m,o,9118582,44)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn17484(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,aq,f,x,y,n,z,A,B,C,ar,as,D,E,at,au int32
var F,av,aw,c,G,H,I,J,K,L,N,O,g,P,ax,ay int32
var az,o,aA,aB,Q,R,S,T,U,p,aC,V,h int32
var q,i,W,X,Y,Z,aa,r,ab,ac,ad,ae,af,j,ag,ah int64
var ai,aD,e,aj,s,t,u,d,k,v,ak,l,al,w,am,an int64
var ao,ap int64
b=0
aq=m.G0
f=aq-16
m.G0=f
x= *_i32(a,uint32(l0)+20)
q=base.I64_extend_i32_s(x)+1900
if 9999<uint64(q){c=b
goto a
}
y= *_i32(a,uint32(l0)+12)
if y<=0{c=b
goto a
}
n= *_i32(a,uint32(l0)+16)
i=base.I64_extend_i32_s(n)+1
if 12<uint64(i){c=b
goto a
}
z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(l0)+8)
W=int64(1)<<(uint(i)%64)
if W&5546!=0{r=31
goto c
}
if W&2640==0{goto e
}
r=30
c:ab=base.I64_extend_i32_s(y)
if uint64(r)<uint64(ab){c=b
goto a
}
if 59<z{c=b
goto a
}
if 59<A{c=b
goto a
}
if 23<B{c=b
goto a
}
ac=base.I64_extend_i32_s(z)
ad=base.I64_extend_i32_s(A)
ae=base.I64_extend_i32_s(B)
if ac|(ad|ae)<0{c=b
goto a
}
D=1
if D<n{goto f
}
af=9
g:E=2
at=base.I32_div_u_s((base.I32_wrap_i64(af+i)*153+E)&65535,int32(5))
j=q-base.I64_extend_i32_u(base.B2i32(n<E))
if j<0{goto h
}
ag=j
i:au=base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(ag)),int32(400))
ah=base.I64_extend16_s(base.I64_extend_i32_u(au))
ai=ah*-400+j
F=base.I32_extend16_s(base.I32_wrap_i64(ai))
av=base.I32_div_s(F,int32(4))
aw=base.I32_div_s(F,int32(-100))
*_i64(a,uint32(f+8))=ae*3600+ad*60+ac+(ab+base.I64_extend_i32_u(at)+ah*146097+ai*365+base.I64_extend16_s(base.I64_extend_i32_u(av))+base.I64_extend16_s(base.I64_extend_i32_u(aw)))*86400-62162121600
c=D
a:if c==0{h=b
goto b
}
aD= *_i64(a,uint32(f)+8)
e=aD+base.I64_extend_i32_s(l1)*86400
if 0<e{goto j
}
s=base.I64_extend_i32_s(l2)
if e==0{t=s
goto d
}
if s<int64(-9223372036854775807-1)-e{h=b
goto b
}
t=s
d:u=e+t
d=0
*_i64(a,uint32(l0)+40)=d
*_i64(a,uint32(l0)+32)=d
*_i64(a,uint32(l0)+24)=d
*_i64(a,uint32(l0)+16)=d
*_i64(a,uint32(l0)+8)=d
*_i64(a,uint32(l0))=d
if 18446743758140031616<=uint64(u-253402300800){goto k
}
V=0
l:h=V
b:m.G0=f+16
return h
e:if i!=2{c=b
goto a
}
X=28
C=base.I32_wrap_i64(q)&65535
ar=base.I32_rem_u_s(C,int32(100))
if ar!=0{goto m
}
Y=X
n:if x&3!=0{goto o
}
Z=Y
p:as=base.I32_rem_u_s(C,int32(400))
if as!=0{goto q
}
aa=29
r:r=aa
goto c
m:Y=29
goto n
o:Z=X
goto p
q:aa=Z
goto r
f:af=65533
goto g
h:ag=j+65137
goto i
j:aj=base.I64_extend_i32_s(l2)
if aj<=e^9223372036854775807{t=aj
goto d
}
h=b
goto b
k:k=0
*_i64(a,uint32(l0)+24)=k
*_i64(a,uint32(l0)+32)=k
*_i64(a,uint32(l0)+40)=k
v=86400
ak=base.I64_div_s(u,v)
l=u-ak*v
if l<k{goto s
}
al=l
t:G=base.I32_wrap_i64(al)
H=3600
I=base.I32_div_u_s(G,H)
*_i32(a,uint32(l0)+8)=I
J=G-I*H
K=65535
L=60
N=base.I32_div_u_s(J&K,L)
*_i32(a,uint32(l0)+4)=N
*_i32(a,uint32(l0))=(J-N*L)&K
w=l>>63+ak
am=w+719468
if-719468<w{goto u
}
an=w+573372
v:O=base.I32_div_s(base.I32_wrap_i64(an),int32(146097))
ao=base.I64_extend_i32_s(O)*-146097+am
g=base.I32_wrap_i64(ao)
P= -1460
ax=base.I32_div_s(g,P)
ay=base.I32_div_s(g,int32(36524))
az=base.I32_div_s(g,int32(-146096))
o=ax+g+ay+az
aA=base.I32_div_s(o,P)
aB=base.I32_div_s(o,int32(36500))
Q=base.I32_div_s(o,int32(365))
ap=ao+base.I64_extend_i32_s(aA)+base.I64_extend_i32_s(aB)+base.I64_extend_i32_s(Q)*-365
R=base.I32_wrap_i64(ap)
S=base.I32_div_s(R*5+2,int32(153))
if ap<306{goto w
}
T= -9
x:U=S+T
p=1
*_i32(a,uint32(l0)+16)=U-p
*_i32(a,uint32(l0)+20)=O*400+Q+base.B2i32(U<3)-1900
aC=base.I32_div_s(S*153+2,int32(-5))
*_i32(a,uint32(l0)+12)=R+aC+p
V=p
goto l
s:al=l+v
goto t
u:an=am
goto v
w:T=3
goto x
}
func Fn17500(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,d,n,o,b,p,q,e,f,r,g,h,s,i int32
var c,t,u,v,w int32
j= *_i32(a,uint32(l0)+8)
if j!=5{goto c
}
o= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(o)+4)
p= *_i32(a,uint32(b)+36)
Fn18622(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
*_i32(a,uint32(b)+36)=e
if l1==e{goto d
}
f= *_i32(a,uint32(b)+44)
if f==0{goto e
}
r= *_i32(a,uint32(f))
g=r
f:h= *_i32(a,uint32(b)+44)
if h==0{goto g
}
s= *_i32(a,uint32(h)+4)
i=s
h:c=Fn18623(m,g,l1,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c==0{goto b
}
u=Fn18415(m,c,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<=0{goto b
}
*_i32(a,uint32(b)+36)=c
return
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9128453,55,8412449)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,46,197,d,d)
a=m.M
n=m.ExcPending
if n==0{return
}
a:return
d:return
b:Fn18622(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
e:g=0
goto f
g:i=0
goto h
}
func Fn17559(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,l,n,o,d,h,e,p,i,c,q,j,r,s,t int32
var f,u,k int32
g=0
if g<l2{goto c
}
d=g
d:if d!=0{goto e
}
h= -1
f:e=Fn17142(m,l1,h,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{f=d
goto b
}
i= *_i32(a,uint32(l0))
if i==0{goto g
}
j=i
h:r=Fn19448(m,j,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{k=1
goto i
}
j:Fn17140(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
k:k=0
i:return k
b:Fn17052(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto k
c:b=Fn17054(m,2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{f=b
goto b
}
n=Fn17000(m,b,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{f=b
goto b
}
d=b
goto d
a:return 0
e:h=2
goto f
g:c=Fn19435(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c!=0{goto l
}
m: *_i32(a,uint32(l0))=c
if c==0{goto j
}
j=c
goto h
l: *_i32(a,uint32(c)+24)=11089
goto m
}
func Fn17584(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,f,i,b,g,h,j,k int32
d= *_i32(a,uint32(l0)+4)
c=l1-1
c:e=c+1
f=int32(*_i8(a,uint32(e)))
if f<0{goto a
}
i=int32(*_u8(a,uint32(d+f<<1)))
if i&8==0{goto a
}
b=c
d:if uint32(b)<uint32(l1){goto b
}
g=int32(*_i8(a,uint32(b)))
if g<0{goto b
}
h=1
j=int32(*_u8(a,uint32(d+g<<(uint(h)%32))))
if j&16!=0{b=b-h
goto d
}
b:k=0
*_u8(a,uint32(b+1))=uint8(k)
return
a:c=e
goto c
}
func Fn17666(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,j,D,E,F,t,G,u,c,e,H,k,I,J,K,L int32
var N,b,f,g,v,O,w,l,P,h,x,i,n,o,y,z int32
var Q,R,p,q,r,A,S,T,s,U,V,B,C,W int32
d=0
if l1!=0{c=l1
e=d
goto c
}
j=Fn17282(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if j!=0{c=j
e=j
goto c
}
Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9127586,189,8494992)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
t=0
Fn17930(m,16,524291,t,t)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
u=0
b=u
f=d
g=u
b:if b!=0{goto g
}
d:Fn17285(m,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return f
c:Fn17286(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
k=Fn17288(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if k==0{b=c
f=d
g=e
goto b
}
J= *_i32(a,uint32(l0)+72)
K=Fn17653(m,k,J,l0+44)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{b=c
f=d
g=e
goto b
}
N= *_i32(a,uint32(k)+4)
b=c
f=base.B2i32(base.B2i32(N==0)==0)
g=e
goto b
a:return 0
g:v= *_i32(a,uint32(b)+36)
if v!=0{goto h
}
O= *_i32(a,uint32(b)+24)
w=O-1
*_i32(a,uint32(b)+24)=w
l= *_i32(a,uint32(b)+32)
P= *_i32(a,uint32(b)+20)
h= *_i32(a,uint32(P+w<<2))
if uint32(l)<=uint32(h){goto e
}
x= *_i32(a,uint32(b)+12)
i=l-h
*_i32(a,uint32(b)+12)=x-i
n=1
o=(x-n)&15
if i&n==0{p=i
q=o
goto f
}
y=1
z=i-y
if o!=0{p=z
q=o-y
goto f
}
Q= *_i32(a,uint32(b)+4)
R= *_i32(a,uint32(Q)+320)
*_i32(a,uint32(b)+4)=R
p=z
q=15
f:if l==h+n{goto e
}
r=q
A=p
i:if r==0{goto j
}
s=r-1
k:if s!=0{goto l
}
U= *_i32(a,uint32(b)+4)
V= *_i32(a,uint32(U)+320)
*_i32(a,uint32(b)+4)=V
B=15
m:C=A-2
if C!=0{r=B
A=C
goto i
}
e: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=h
goto d
h: *_i32(a,uint32(b)+36)=v-1
goto d
j:S= *_i32(a,uint32(b)+4)
T= *_i32(a,uint32(S)+320)
*_i32(a,uint32(b)+4)=T
s=15
goto k
l:B=s-1
goto m
}
func Fn17737(m*base.Module,l0 int32)int32{a:=m.M
var p,q,U,b,x,y,V,z,r,i,W,c,A,B,C,X int32
var Y,s,t,D,E,F,G,H,j,k,d,Z,e,I,J,u int32
var l,aa,f,K,L,N,ab,ac,v,w,O,P,Q,R,S,n int32
var o,g,h,ad,ae,T,af int32
_=V
p=786690
q=533
if l0==0{g=p
h=q
goto a
}
U= *_i32(a,uint32(l0)+8)
if U==0{g=p
h=q
goto a
}
b= *_i32(a,uint32(l0)+16)
if b==0{g=p
h=q
goto a
}
x=123
y=538
V=24142280
if b==0{goto i
}
r= *_i32(a,uint32(b)+12)
if r!=0{goto j
}
i=1
k:W= *(*int32)(unsafe.Add(a,_consts[131]))
if r!=W{j=i
goto b
}
c= *_i32(a,uint32(b)+4)
A= *(*int32)(unsafe.Add(a,_consts[132]))
if A<c{j=i
goto b
}
if r!=0{goto l
}
B= -1
m:if c<A{goto g
}
if c<=0{goto n
}
C=c<<2-4
X= *_i32(a,uint32(b))
Y= *(*int32)(unsafe.Add(a,_consts[133]))
s=C+X
t=Y+C
D=c+1
o:E= *_i32(a,uint32(s))
F= *_i32(a,uint32(t))
if uint32(F)<uint32(E){j=i
goto b
}
if uint32(E)<uint32(F){goto g
}
G=4
H=D-1
if 2<=H{s=s-G
t=t-G
D=H
goto o
}
k=0
d:if k<0{g=x
h=y
goto a
}
d= *_i32(a,uint32(l0)+16)
Z= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(Z)+8)
if e!=0{goto p
}
I=0
q:if I==0{goto r
}
u= *_i32(a,uint32(d)+12)
if u!=0{goto s
}
l=1
t:aa= *_i32(a,uint32(e)+12)
if u!=aa{n=l
goto c
}
f= *_i32(a,uint32(d)+4)
K= *_i32(a,uint32(e)+4)
if K<f{n=l
goto c
}
if u!=0{goto u
}
L= -1
v:if f<K{goto h
}
if f<=0{goto w
}
N=f<<2-4
ab= *_i32(a,uint32(d))
ac= *_i32(a,uint32(e))
v=N+ab
w=ac+N
O=f+1
x:P= *_i32(a,uint32(v))
Q= *_i32(a,uint32(w))
if uint32(Q)<uint32(P){n=l
goto c
}
if uint32(P)<uint32(Q){goto h
}
R=4
S=O-1
if 2<=S{v=v-R
w=w-R
O=S
goto x
}
o=0
e:if 0<=o{g=x
h=y
goto a
}
return 1
a:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto f
}
Fn17929(m,9118823,h,8810293)
a=m.M
ae=m.ExcPending
if ae!=0{goto f
}
T=0
Fn17930(m,16,g,T,T)
a=m.M
af=m.ExcPending
if af!=0{goto f
}
return 0
i:if b!=0{goto y
}
z=1
z:k=z
goto d
y:z= -1
goto z
j:i= -1
goto k
b:k=j
goto d
l:B=1
goto m
g:j=B
goto b
n:k=0
goto d
p:I=d
goto q
r:if d!=0{goto A
}
J=base.B2i32(e!=0)
B:o=J
goto e
A:J= -1
goto B
s:l= -1
goto t
c:o=n
goto e
u:L=1
goto v
h:n=L
goto c
w:o=0
goto e
f:return 0
}
func Fn18183(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,i,b,e,f,j,k,g,l,n,h,o,p,d int32
c=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
if l0==c{d=c
goto a
}
e=b+8
f=b+12
if e!=0{goto e
}
f:if f!=0{goto g
}
h:if l4==0{goto b
}
g= *_i32(a,uint32(b)+12)
if g==0{goto b
}
l=Fn18891(m,l1,l3,8438167,g)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
if l==0{d=c
goto a
}
b:h= *_i32(a,uint32(b)+8)
if h!=0{goto i
}
d:d=1
a:m.G0=b+16
return d
e:j= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(e))=j
goto f
g:k= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(f))=k
goto h
c:return 0
i:o=Fn18891(m,l1,l2,9137268,h)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
if o==0{d=c
goto a
}
goto d
goto d
}
func Fn18322(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var j,b,W,X,Y,Z,aa int32
var aW,aX,h,l,aY,aZ,n,a0,a1,o,a2,a3,p,a4,a5,ab int64
var a6,a7,q,a8,a9,r,ba,bb,e,f,ac,ad,ae,af,ag,ah int64
var ai,aj,ak,al,am,an,ao,d,ap,aq,c,ar,s,as,i,at int64
var g,au,av,t,u,aw,ax,ay,v,w,az,aA,aB,x,y,aC int64
var aD,bc,aE,z,aF,A,aG,aH,aI,B,C,aJ,aK,aL,D,E int64
var aM,aN,F,G,H,k,I,aO,J,K,aP,L,N,aQ,O,P int64
var aR,Q,R,aS,S,T,aT,U,V,bd,be,bf,bg,bh,bi,bj int64
var bk,aU,aV int64
j=m.G0
b=j+ -64
m.G0=b
aW= *_i64(a,uint32(l0))
aX= *_i64(a,uint32(l1))
h=144115188075855870
l=aW-aX+h
*_i64(a,uint32(b))=l
aY= *_i64(a,uint32(l0)+8)
aZ= *_i64(a,uint32(l1)+8)
n=aY-aZ+h
*_i64(a,uint32(b)+8)=n
a0= *_i64(a,uint32(l0)+16)
a1= *_i64(a,uint32(l1)+16)
o=a0-a1+h
*_i64(a,uint32(b)+16)=o
a2= *_i64(a,uint32(l0)+24)
a3= *_i64(a,uint32(l1)+24)
p=a2-a3+h
*_i64(a,uint32(b)+24)=p
a4= *_i64(a,uint32(l0)+32)
a5= *_i64(a,uint32(l1)+32)
ab=a4-a5+144115188075855868
*_i64(a,uint32(b)+32)=ab
a6= *_i64(a,uint32(l0)+40)
a7= *_i64(a,uint32(l1)+40)
q=a6-a7+h
*_i64(a,uint32(b)+40)=q
a8= *_i64(a,uint32(l0)+48)
a9= *_i64(a,uint32(l1)+48)
r=a8-a9+h
*_i64(a,uint32(b)+48)=r
ba= *_i64(a,uint32(l1)+56)
bb= *_i64(a,uint32(l0)+56)
e=72057594037927935
f=56
ac=o&e+int64(uint64(n)>>(uint(f)%64))
ad=p&e+int64(uint64(o)>>(uint(f)%64))
*_i64(a,uint32(b)+24)=int64(uint64(ac)>>(uint(f)%64))+ad&e
ae=n&e+int64(uint64(l)>>(uint(f)%64))
*_i64(a,uint32(b)+16)=ac&e+int64(uint64(ae)>>(uint(f)%64))
af=r&e+int64(uint64(q)>>(uint(f)%64))
ag=bb-ba+h
ah=int64(uint64(r)>>(uint(f)%64))+ag&e
*_i64(a,uint32(b)+56)=int64(uint64(af)>>(uint(f)%64))+ah&e
ai=int64(uint64(ag)>>(uint(f)%64))
aj=l&e+ai
*_i64(a,uint32(b)+8)=ae&e+int64(uint64(aj)>>(uint(f)%64))
ak=int64(uint64(ah)>>(uint(f)%64))
*_i64(a,uint32(b))=ak+aj&e
al=ai+ab
am=q&e+int64(uint64(al)>>(uint(f)%64))
*_i64(a,uint32(b)+48)=af&e+int64(uint64(am)>>(uint(f)%64))
an=al&e+int64(uint64(p)>>(uint(f)%64))+ak
*_i64(a,uint32(b)+40)=am&e+int64(uint64(an)>>(uint(f)%64))
*_i64(a,uint32(b)+32)=an&e+int64(uint64(ad)>>(uint(f)%64))
ao= *_i64(a,uint32(b)+56)
d=56
ap=int64(uint64(ao)>>(uint(d)%64))
aq= *_i64(a,uint32(b))
c=72057594037927935
ar=ap+aq&c
s=ar-c
as=s&c
i=1
at=base.I64_extend_i32_u(base.B2i32(uint64(s)<uint64(ar)))-i
g=8
au=at<<(uint(g)%64)|int64(uint64(s)>>(uint(d)%64))
W=j+ -56
av= *_i64(a,uint32(W))
t=au+(av&c+int64(uint64(aq)>>(uint(d)%64)))
u=t-c
aw=at+base.I64_extend_i32_u(base.B2i32(uint64(t)<uint64(au)))+base.I64_extend_i32_u(base.B2i32(uint64(u)<uint64(t)))-i
ax=aw<<(uint(g)%64)|int64(uint64(u)>>(uint(d)%64))
X=j+ -48
ay= *_i64(a,uint32(X))
v=ax+(int64(uint64(av)>>(uint(d)%64))+ay&c)
w=v-c
az=aw>>(uint(d)%64)+base.I64_extend_i32_u(base.B2i32(uint64(v)<uint64(ax)))+base.I64_extend_i32_u(base.B2i32(uint64(w)<uint64(v)))-i
aA=az<<(uint(g)%64)|int64(uint64(w)>>(uint(d)%64))
Y=j+ -40
aB= *_i64(a,uint32(Y))
x=aA+(aB&c+int64(uint64(ay)>>(uint(d)%64)))
y=x-c
aC=az>>(uint(d)%64)+base.I64_extend_i32_u(base.B2i32(uint64(x)<uint64(aA)))+base.I64_extend_i32_u(base.B2i32(uint64(y)<uint64(x)))-i
aD=aC<<(uint(g)%64)|int64(uint64(y)>>(uint(d)%64))
bc= *_i64(a,uint32(b)+32)
aE=bc+ap
z=aD+(int64(uint64(aB)>>(uint(d)%64))+aE&c)
aF=72057594037927934
A=z-aF
aG=aC>>(uint(d)%64)+base.I64_extend_i32_u(base.B2i32(uint64(z)<uint64(aD)))+base.I64_extend_i32_u(base.B2i32(uint64(A)<uint64(z)))-i
aH=aG<<(uint(g)%64)|int64(uint64(A)>>(uint(d)%64))
Z=j+ -24
aI= *_i64(a,uint32(Z))
B=aH+(int64(uint64(aE)>>(uint(d)%64))+aI&c)
C=B-c
aJ=aG>>(uint(d)%64)+base.I64_extend_i32_u(base.B2i32(uint64(B)<uint64(aH)))+base.I64_extend_i32_u(base.B2i32(uint64(C)<uint64(B)))-i
aK=aJ<<(uint(g)%64)|int64(uint64(C)>>(uint(d)%64))
aa=j+ -16
aL= *_i64(a,uint32(aa))
D=aK+(aL&c+int64(uint64(aI)>>(uint(d)%64)))
E=D-c
aM=aJ>>(uint(d)%64)+base.I64_extend_i32_u(base.B2i32(uint64(D)<uint64(aK)))+base.I64_extend_i32_u(base.B2i32(uint64(E)<uint64(D)))-i
aN=aM<<(uint(g)%64)|int64(uint64(E)>>(uint(d)%64))
F=aN+(ao&c+int64(uint64(aL)>>(uint(d)%64)))
G=F-c
H=(aM>>(uint(d)%64)+base.I64_extend_i32_u(base.B2i32(uint64(F)<uint64(aN)))+base.I64_extend_i32_u(base.B2i32(uint64(G)<uint64(F))))<<(uint(g)%64)|int64(uint64(G)>>(uint(d)%64))-256
k=H&c
I=as+k
*_i64(a,uint32(b))=I&c
aO=base.I64_extend_i32_u(base.B2i32(uint64(I)<uint64(as)))<<(uint(g)%64)|int64(uint64(I)>>(uint(d)%64))
J=aO+u&c
K=J+k
*_i64(a,uint32(W))=K&c
aP=(base.I64_extend_i32_u(base.B2i32(uint64(J)<uint64(aO)))+base.I64_extend_i32_u(base.B2i32(uint64(K)<uint64(J))))<<(uint(g)%64)|int64(uint64(K)>>(uint(d)%64))
L=aP+w&c
N=L+k
*_i64(a,uint32(X))=N&c
aQ=(base.I64_extend_i32_u(base.B2i32(uint64(L)<uint64(aP)))+base.I64_extend_i32_u(base.B2i32(uint64(N)<uint64(L))))<<(uint(g)%64)|int64(uint64(N)>>(uint(d)%64))
O=aQ+y&c
P=O+k
*_i64(a,uint32(Y))=P&c
aR=(base.I64_extend_i32_u(base.B2i32(uint64(O)<uint64(aQ)))+base.I64_extend_i32_u(base.B2i32(uint64(P)<uint64(O))))<<(uint(g)%64)|int64(uint64(P)>>(uint(d)%64))
Q=aR+A&c
R=Q+H&aF
*_i64(a,uint32(b)+32)=R&c
aS=(base.I64_extend_i32_u(base.B2i32(uint64(Q)<uint64(aR)))+base.I64_extend_i32_u(base.B2i32(uint64(R)<uint64(Q))))<<(uint(g)%64)|int64(uint64(R)>>(uint(d)%64))
S=aS+C&c
T=S+k
*_i64(a,uint32(Z))=T&c
aT=(base.I64_extend_i32_u(base.B2i32(uint64(S)<uint64(aS)))+base.I64_extend_i32_u(base.B2i32(uint64(T)<uint64(S))))<<(uint(g)%64)|int64(uint64(T)>>(uint(d)%64))
U=aT+E&c
V=U+k
*_i64(a,uint32(aa))=V&c
*_i64(a,uint32(b)+56)=((base.I64_extend_i32_u(base.B2i32(uint64(U)<uint64(aT)))+base.I64_extend_i32_u(base.B2i32(uint64(V)<uint64(U))))<<(uint(g)%64)|int64(uint64(V)>>(uint(d)%64))+G+H)&c
bd= *_i64(a,uint32(b))
be= *_i64(a,uint32(b)+8)
bf= *_i64(a,uint32(b)+16)
bg= *_i64(a,uint32(b)+24)
bh= *_i64(a,uint32(b)+32)
bi= *_i64(a,uint32(b)+40)
bj= *_i64(a,uint32(b)+48)
bk= *_i64(a,uint32(b)+56)
m.G0=b- -64
aU=0
if bk|(bj|(bi|(bh|(bg|(bf|(bd|be))))))==aU{aV= -1
}else{aV=aU
}
return aV
}
func Fn18375(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var j,b,e,c,k,f,l,n,o,p,q,r,s,g,t,d int32
var u,v,h,i int32
j=m.G0
b=j-16
m.G0=b
e=b+12
c=b+8
if e!=0{goto c
}
d:if c==0{goto b
}
f= *_i32(a,uint32(l3)+4)
if f==0{goto e
}
l= *_i32(a,uint32(f))
*_i32(a,uint32(c))=l
b:n= *_i32(a,uint32(b)+12)
o=Fn19065(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if 4294967294<=uint32(o-1089){goto f
}
g:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9128858,554,8410685)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,16,102,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=0
h:m.G0=b+16
return i
c:k= *_i32(a,uint32(l3))
*_i32(a,uint32(e))=k
goto d
e: *_i32(a,uint32(c))= -1
goto b
i:d=0
u=Fn18451(m,l0,d,d,l5)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto j
}
h=d
k:i=h
goto h
a:return 0
f:q= *_i32(a,uint32(b)+8)
if q== -1{goto i
}
goto g
j:h=2
goto k
}
func Fn18517(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,h,c,i,j,k,l,n,o,d,p,q,r,s,e int32
var t,u,f int32
b= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=0
g= *_i32(a,uint32(l2)+32)
h= *_i32(a,uint32(g)+4)
if h==2{goto b
}
f=0
c:return f
b:c=Fn18585(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c!=408{goto d
}
q=Fn18493(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(q)+16)
e=s
e: *_i32(a,uint32(l2)+24)=e
t=Fn18495(m,l0,l1,l2)
a=m.M
u=m.ExcPending
if u==0{f=t
goto c
}
a:return 0
d:if c==28{goto f
}
Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9131175,1588,8413816)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
Fn17930(m,6,224,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
f:j=Fn18583(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(j)+72)
e=l
goto e
}
func Fn18557(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,d,e,f,k,l,b,n,o,c,p,g,q int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
if l0!=0{goto d
}
e:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9133819,70,8541299)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=0
Fn17930(m,6,166,c,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=c
f:q=m.G0
m.G0=q+32
return g
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(l0)+68)
e= *_i32(a,uint32(l0)+8)
if e==0{b=d
goto b
}
f= *_i32(a,uint32(e)+52)
if f==0{b=d
goto b
}
k=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
b:if 0<b{g=b
goto f
}
goto e
a:return 0
}
func Fn18558(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,d,e,f,k,l,b,n,o,c,p,g,q int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
if l0!=0{goto d
}
e:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9133819,86,8541242)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=0
Fn17930(m,6,168,c,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=c
f:q=m.G0
m.G0=q+32
return g
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(l0)+72)
e= *_i32(a,uint32(l0)+8)
if e==0{b=d
goto b
}
f= *_i32(a,uint32(e)+56)
if f==0{b=d
goto b
}
k=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
b:if 0<b{g=b
goto f
}
goto e
a:return 0
}
func Fn18600(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,d,e,f,k,l,b,n,o,c,p,g,q int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
if l0!=0{goto d
}
e:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9133819,1784,8869843)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=0
Fn17930(m,6,167,c,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=c
f:q=m.G0
m.G0=q+32
return g
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(l0)+80)
e= *_i32(a,uint32(l0)+8)
if e==0{b=d
goto b
}
f= *_i32(a,uint32(e)+48)
if f==0{b=d
goto b
}
k=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
b:if 0<b{g=b
goto f
}
goto e
a:return 0
}
func Fn18713(m*base.Module,l0 int32){a:=m.M
var g,n,b,c,h,i,j,d,k,o,p,q,e,f,l int32
if l0!=0{goto a
}
b:return
a:g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
d: *_i32(a,uint32(l0)+52)=0
goto b
c:n= *_i32(a,uint32(l0))
b=n
c=0
h=g
e:i=c<<2
j= *_i32(a,uint32(b+i))
if j!=0{goto f
}
e=b
f=h
g: *_i32(a,uint32(e+i))=0
l=c+1
if uint32(l)<uint32(f){b=e
c=l
h=f
goto e
}
goto d
f:d=j
h:k= *_i32(a,uint32(d)+4)
Fn18829(m,d,9129249,108)
a=m.M
o=m.ExcPending
if o!=0{goto i
}
if k!=0{d=k
goto h
}
p= *_i32(a,uint32(l0)+28)
q= *_i32(a,uint32(l0))
e=q
f=p
goto g
i:return
}
func Fn18717(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,d,k,b,l,e,c,f,n,o,p int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
if l0==0{goto a
}
j= *_i32(a,uint32(l0)+28)
d=j-1
if d<0{goto a
}
k= *_i32(a,uint32(l0)+20)
b=d
c:l= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l+b<<2))
if e!=0{goto d
}
e:if 0<b{b=b-1
goto c
}
a:p=m.G0
m.G0=p+32
return
b:base.Wasm_trap_unreachable()
for{}
d:c=e
f:f= *_i32(a,uint32(c)+4)
n= *_i32(a,uint32(c))
m.T0[k].(func(*base.Module,int32,int32))(m,n,l1)
a=m.M
o=m.ExcPending
if o!=0{goto g
}
if f!=0{c=f
goto f
}
goto e
g:return
}
func Fn18718(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,i,j,d,b,k,e,c,f,l,n,o int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
if l0==0{goto a
}
j= *_i32(a,uint32(l0)+28)
d=j-1
if d<0{goto a
}
b=d
c:k= *_i32(a,uint32(l0))
e= *_i32(a,uint32(k+b<<2))
if e!=0{goto d
}
e:if 0<b{b=b-1
goto c
}
a:o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
d:c=e
f:f= *_i32(a,uint32(c)+4)
l= *_i32(a,uint32(c))
m.T0[l1].(func(*base.Module,int32,int32,int32))(m,l,l3,l2)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
if f!=0{c=f
goto f
}
goto e
g:return
}
func Fn18719(m*base.Module,l0 int32)int32{n:=m.M
var a,h,b,c,d,e,i,j,k,f,l,g int32
a=0
if l0==a{g=a
}else{h=int32(*(*uint8)(unsafe.Add(n,uint32(l0))))
if h==0{g=a
}else{b=0
c=h
d=l0+1
e=256
for{i=c&223
j=(int32(uint32(i)>>2)^c)&15
k=e|base.I32_extend8_s(i)
f=int32(int64(b<<(uint(j)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b))>>(uint(base.I64_extend_i32_u(32-j))%64)))))^k*k
l=int32(*(*uint8)(unsafe.Add(n,uint32(d))))
if l!=0{b=f
c=l
d=d+1
e=e+256
continue
}
break
break
}
g=int32(uint32(f)>>16)^f
}
}
return g
}
func Fn18729(m*base.Module,l0 int32)int32{a:=m.M
var c,k,l,n,o,p,q,f,r,g,b,s,h,i,d,e int32
var t,u,j int32
c=0
if l0!=0{e=l0
goto b
}
k=Fn19032(m,28161076,11602)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
if k==0{b=c
goto a
}
n= *(*int32)(unsafe.Add(a,_consts[135]))
if n==0{b=c
goto a
}
o=Fn19032(m,28161084,11603)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
if o==0{b=c
goto a
}
q= *(*int32)(unsafe.Add(a,_consts[136]))
if q==0{b=c
goto a
}
f= *(*int32)(unsafe.Add(a,_consts[137]))
if uint32(f)<=255{goto d
}
g=0
e:b=g
a:s=int32(*(*uint8)(unsafe.Add(a,_consts[134])))
h=s&1
if h!=0{goto f
}
i=b
g:if b!=0{goto h
}
d=i
i:if b!=0{e=d
goto b
}
if h==0{j=c
goto j
}
e=d
b:t= *_i32(a,uint32(e))
u= *_i32(a,uint32(t))
j=base.B2i32(u==1)
j:return j
c:return 0
d:r= *_i32(a,uint32(f<<3)+uint32(_consts[138]))
g=r
goto e
f:i=28160908
goto g
h:d=b
goto i
}
func Fn18737(m*base.Module,l0 int32)int32{a:=m.M
var c,j,k,l,n,o,p,e,q,f,b,r,g,d,h,i int32
c=0
j=Fn19032(m,28161076,11602)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if j==0{b=c
goto a
}
l= *(*int32)(unsafe.Add(a,_consts[135]))
if l==0{b=c
goto a
}
n=Fn19032(m,28161084,11603)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
if n==0{b=c
goto a
}
p= *(*int32)(unsafe.Add(a,_consts[136]))
if p==0{b=c
goto a
}
e= *(*int32)(unsafe.Add(a,_consts[137]))
if uint32(e)<=255{goto d
}
f=0
e:b=f
a:r=int32(*(*uint8)(unsafe.Add(a,_consts[134])))
if r&1!=0{goto f
}
g=b
g:if b!=0{goto h
}
d=g
i:if l0==0{goto b
}
if d==0{goto b
}
if l0!=28160908{goto j
}
h=0
k:i= *(*int32)(unsafe.Add(a,_consts[137]))
if uint32(i)<=255{goto l
}
b:return d
c:return 0
d:q= *_i32(a,uint32(e<<3)+uint32(_consts[138]))
f=q
goto e
f:g=28160908
goto g
h:d=b
goto i
j:h=l0
goto k
l: *_i32(a,uint32(i<<3)+uint32(_consts[138]))=h
goto b
}
func Fn18742(m*base.Module,l0 int32)int32{b:=m.M
var c,k,l,n,o,p,q,f,r,g,a,s,h,i,d,e int32
var t,j int32
c=0
if l0!=0{e=l0
goto b
}
k=Fn19032(m,28161076,11602)
b=m.M
l=m.ExcPending
if l!=0{goto c
}
if k==0{a=c
goto a
}
n= *(*int32)(unsafe.Add(b,_consts[135]))
if n==0{a=c
goto a
}
o=Fn19032(m,28161084,11603)
b=m.M
p=m.ExcPending
if p!=0{goto c
}
if o==0{a=c
goto a
}
q= *(*int32)(unsafe.Add(b,_consts[136]))
if q==0{a=c
goto a
}
f= *(*int32)(unsafe.Add(b,_consts[137]))
if uint32(f)<=255{goto d
}
g=0
e:a=g
a:s=int32(*(*uint8)(unsafe.Add(b,_consts[134])))
h=s&1
if h!=0{goto f
}
i=a
g:if a!=0{goto h
}
d=i
i:if a!=0{e=d
goto b
}
if h==0{j=c
goto j
}
e=d
b:t= *(*int32)(unsafe.Add(b,uint32(e)+160))
j=t
j:return j
c:return 0
d:r= *(*int32)(unsafe.Add(b,uint32(f<<3)+uint32(_consts[138])))
g=r
goto e
f:i=28160908
goto g
h:d=a
goto i
}
func Fn18773(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,g,h,n,i,o,j,p,q,d,e,f,k,r,s int32
var l int32
b=0
if l2==b{goto a
}
if l2!=1{goto b
}
f=b
k=b
c:r=int32(*_u8(a,uint32(l0+f)))
s=int32(*_u8(a,uint32(l1+f)))
l=k|(r^s)
d:return l
a:return 0
b:c=b
g=b
e:h=l0+c
n=int32(*_u8(a,uint32(h)))
i=l1+c
o=int32(*_u8(a,uint32(i)))
j=1
p=int32(*_u8(a,uint32(h+j)))
q=int32(*_u8(a,uint32(i+j)))
d=g|(n^o)|(p^q)
e=c+2
if l2&-2!=e{c=e
g=d
goto e
}
if l2&1==0{l=d
goto d
}
f=e
k=d
goto c
}
func Fn18844(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var g,h,a,i,j,k,b,d,e,f,o,l,n,p int32
g=0
if 2<=uint32(l2){goto b
}
if l2==0{l=l1
n=g
goto c
}
d=l0
e=l1
f=g
a:o=0
*(*uint8)(unsafe.Add(c,uint32(d)))=uint8(o)
l=e
n=f
c:p=Fn37997(m,l)
c=m.M
return p+n
b:h=l2-1
a=0
d:i=l0+a
j=l1+a
k=int32(*(*uint8)(unsafe.Add(c,uint32(j))))
if k==0{goto e
}
*(*uint8)(unsafe.Add(c,uint32(i)))=uint8(k)
b=a+1
if h!=b{a=b
goto d
}
d=l0+b
e=l1+b
f=h
goto a
e:d=i
e=j
f=a
goto a
}
func Fn18943(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,e,f,g,c int32
var h,i,j,k,l int64
d=m.G0
b=d-48
m.G0=b
*_i32(a,uint32(b)+44)=0
h= *(*int64)(unsafe.Add(a,_consts[139]))
*_i64(a,uint32(b)+8)=h
i= *(*int64)(unsafe.Add(a,_consts[140]))
*_i64(a,uint32(b)+32)=i
j= *(*int64)(unsafe.Add(a,_consts[141]))
*_i64(a,uint32(b)+24)=j
k= *(*int64)(unsafe.Add(a,_consts[142]))
*_i64(a,uint32(b)+16)=k
l= *(*int64)(unsafe.Add(a,_consts[143]))
*_i64(a,uint32(b))=l
*_i32(a,uint32(b)+8)=9254522
e=Fn18942(m,l0,l1,b+44,b,l2,l3)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *_i32(a,uint32(b)+44)
m.G0=b+48
if e!=0{c=g
}else{c= -1
}
return c
}
func Fn18944(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,e,f,g,c int32
var h,i,j,k,l int64
d=m.G0
b=d-48
m.G0=b
*_i32(a,uint32(b)+44)=0
h= *(*int64)(unsafe.Add(a,_consts[139]))
*_i64(a,uint32(b)+8)=h
i= *(*int64)(unsafe.Add(a,_consts[140]))
*_i64(a,uint32(b)+32)=i
j= *(*int64)(unsafe.Add(a,_consts[141]))
*_i64(a,uint32(b)+24)=j
k= *(*int64)(unsafe.Add(a,_consts[142]))
*_i64(a,uint32(b)+16)=k
l= *(*int64)(unsafe.Add(a,_consts[143]))
*_i64(a,uint32(b))=l
*_i32(a,uint32(b)+8)=9266115
e=Fn18942(m,l0,l1,b+44,b,l2,l3)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *_i32(a,uint32(b)+44)
m.G0=b+48
if e!=0{c=g
}else{c= -1
}
return c
}
func Fn19039(m*base.Module)int64{b:=m.M
var n,d,a,o,c,p,q int32
var e,f,g,h,i,j,k,r,l int64
_=p
n=m.G0
d=16
a=n-d
m.G0=a
o=m.G0
c=o-d
m.G0=c
if a!=0{*(*int64)(unsafe.Add(b,uint32(c)+8))=0
p=Fn37745(m,0,1000,c+8)
b=m.M
e= *(*int64)(unsafe.Add(b,uint32(c)+8))
f=1000000000
g=base.I64_div_u_s(e,f)
*(*int64)(unsafe.Add(b,uint32(a)))=g
q=base.I32_div_u_s(base.I32_wrap_i64(e-g*f),int32(1000))
*(*int64)(unsafe.Add(b,uint32(a)+8))=base.I64_extend_i32_u(q)
}else{}
m.G0=c+16
h= *(*int64)(unsafe.Add(b,uint32(a)))
if h<=0{i= *(*int64)(unsafe.Add(b,uint32(a)+8))
j=0
if j<i{k=i
}else{k=j
}
l=k
}else{r= *(*int64)(unsafe.Add(b,uint32(a)+8))
l=r+h*1000000
}
m.G0=a+16
return l*1000
}
func Fn19042(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,u,v,j,f,w,k,b,g,c,x,y,z,d int32
var A,B,C,D,E,F,G,e,h,H,i,I,l,n,J,o int32
var p,q,K int32
r=m.G0
s=m.G4
if r-s<65536{goto c
}
t=m.G0
m.G0=t-32
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(l1))
j=u-v
if j!=0{goto d
}
f= *(*int32)(unsafe.Add(a,_consts[144]))
if f==0{goto b
}
if f==0{goto e
}
w= *_i32(a,uint32(f))
k=w
f:b= *_i32(a,uint32(l0))
if k<=b{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[144]))
c=0
if g==c{d=c
goto a
}
if b<0{d=c
goto a
}
x= *_i32(a,uint32(g))
if x<=b{d=c
goto a
}
y= *_i32(a,uint32(g)+4)
z= *_i32(a,uint32(y+b<<2))
d=z
a:A= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(l1)+8)
C= *_i32(a,uint32(d)+4)
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,A,B)
a=m.M
E=m.ExcPending
if E!=0{goto g
}
q=D
h:K=m.G0
m.G0=K+32
return q
c:base.Wasm_trap_unreachable()
for{}
d:p=j
i:q=p
goto h
b:F= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(l1)+8)
e=F
h=G
j:H=int32(*_i8(a,uint32(e)))
i=Fn18778(m,H)
a=m.M
I=int32(*_i8(a,uint32(h)))
l=Fn18778(m,I)
a=m.M
if i!=l{o=l
goto k
}
n=1
J=int32(*_u8(a,uint32(e)))
if J!=0{e=e+n
h=h+n
goto j
}
o=i
k:p=i-o
goto i
e:k= -1
goto f
g:return 0
}
func Fn19251(m*base.Module,l0 int32){a:=m.M
var e,f,b,g,h,c,i,j,k,l,n,o,p int32
var d int64
if l0!=0{goto b
}
c:return
b:e= *_i32(a,uint32(l0))
Fn19031(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+8)
if c!=0{goto f
}
g:k= *_i32(a,uint32(l0)+20)
Fn19439(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+24)
Fn19439(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
*_i64(a,uint32(l0)+20)=d
*_i64(a,uint32(l0)+12)=d
Fn18829(m,l0,9129808,93)
a=m.M
p=m.ExcPending
if p==0{goto c
}
a:return
d:Fn18717(m,b,11846)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18712(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
goto e
f:Fn18717(m,c,11846)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18712(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
goto g
}
func Fn19379(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,p,e,b,f,g,h,d,q,r,s,c,t,u,k int32
var l,n,o int32
i=0
j= *_i32(a,uint32(l0)+72)
if j==i{e= -1
}else{p= *_i32(a,uint32(j))
e=p
}
if e<=0{return 0
}
if l1|l2!=0{b=i
f=l1
g=l2
for{h= *_i32(a,uint32(l0)+72)
d=0
if h==d{c=d
}else{if b<0{c=d
}else{q= *_i32(a,uint32(h))
if q<=b{c=d
}else{r= *_i32(a,uint32(h)+4)
s= *_i32(a,uint32(r+b<<2))
c=s
}
}
}
if l1!=0{t= *_i32(a,uint32(c)+4)
*_i32(a,uint32(f))=t
}else{}
if l2!=0{u= *_i32(a,uint32(c)+8)
*_i32(a,uint32(g))=u
}else{}
k=4
l=1
n=b+l
if e!=n{b=n
f=f+k
g=g+k
continue
}
break
break
}
o=l
}else{o=1
}
return o
}
func Fn19445(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,j,e,k,f,g,h,i,l,d int32
b=0
if l0==b{d=b
}else{if l1<0{d=b
}else{c= *_i32(a,uint32(l0))
if c<=l1{d=b
}else{j= *_i32(a,uint32(l0)+4)
e=j+l1<<2
k= *_i32(a,uint32(e))
if c-1!=l1{f=(c+(l1^ -1))<<2
if f!=0{base.MemoryCopy(m,e,e+4,f)
}else{}
g= *_i32(a,uint32(l0))
h=g
i=g-1
}else{h=c
i=l1
}
*_i32(a,uint32(l0))=i
l= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=base.B2i32(l!=0)|base.B2i32(h<3)
d=k
}
}
}
return d
}
func Fn19709(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,b,l,f,c,g,e,n,o,p,d,q,r,s,t,u int32
var v,w,x,h,y,i,z,j int32
_,_,_=r,u,w
k=m.G0
b=k-176
m.G0=b
*_i32(a,uint32(b)+172)=l2
if l1==0{goto c
}
l= *_i32(a,uint32(l1))
f=l
d:if 0<f{goto e
}
j=l2
f:m.G0=b+176
return j
c:f= -1
goto d
e:c=0
g:g=80
e=0
if l1==e{d=e
goto a
}
if c<0{d=e
goto a
}
n= *_i32(a,uint32(l1))
if n<=c{d=e
goto a
}
o= *_i32(a,uint32(l1)+4)
p= *_i32(a,uint32(o+c<<2))
d=p
a:q= *_i32(a,uint32(d))
r=Fn17010(m,b+g,g,q)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(d)+4)
u=Fn17010(m,b,80,t)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w=Fn19780(m,b+80,b,b+172)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
h=c+1
if l1==0{goto h
}
y= *_i32(a,uint32(l1))
i=y
i:if h<i{c=h
goto g
}
z= *_i32(a,uint32(b)+172)
j=z
goto f
b:return 0
h:i= -1
goto i
}
func Fn20054(m*base.Module)int32{b:=m.M
var a,e,c,f,d int32
a=Fn17226(m,1049,8658159)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a==0{goto b
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=12316
c=0
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
*(*int32)(unsafe.Add(b,uint32(a)+16))=12317
*(*int32)(unsafe.Add(b,uint32(a)+20))=c
*(*int32)(unsafe.Add(b,uint32(a)+24))=12318
*(*int32)(unsafe.Add(b,uint32(a)+28))=12319
*(*int32)(unsafe.Add(b,uint32(a)+32))=12320
*(*int32)(unsafe.Add(b,uint32(a)+36))=12321
*(*int32)(unsafe.Add(b,uint32(a)+40))=12322
d=a
c:return d
b:Fn17227(m,a)
b=m.M
f=m.ExcPending
if f==0{d=0
goto c
}
a:return 0
}
func Fn20243(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,g,h,i,b,j,k,l,n,o,c,d,p int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l1==0{goto b
}
if uint32(l5)<=uint32(l3){goto b
}
Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9120612,123,8666963)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=0
Fn17930(m,57,106,b,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
d:p=m.G0
m.G0=p+32
return d
c:base.Wasm_trap_unreachable()
for{}
b:k= *_i32(a,uint32(l0)+80)
l= *_i32(a,uint32(k)+4)
n=m.T0[l].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,l5)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if 0<n{goto e
}
c=0
f:d=c
goto d
a:return 0
e:if l2!=0{goto g
}
h:c=1
goto f
g: *_i32(a,uint32(l2))=l5
goto h
}
func Fn20470(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
b=int32(*_u8(a,uint32(l0)))
c=int32(*_u8(a,uint32(b)+uint32(_consts[145])))
*_u8(a,uint32(l0))=uint8(c)
d=int32(*_u8(a,uint32(l0)+1))
e=int32(*_u8(a,uint32(d)+uint32(_consts[145])))
*_u8(a,uint32(l0)+1)=uint8(e)
f=int32(*_u8(a,uint32(l0)+2))
g=int32(*_u8(a,uint32(f)+uint32(_consts[145])))
*_u8(a,uint32(l0)+2)=uint8(g)
h=int32(*_u8(a,uint32(l0)+3))
i=int32(*_u8(a,uint32(h)+uint32(_consts[145])))
*_u8(a,uint32(l0)+3)=uint8(i)
j=int32(*_u8(a,uint32(l0)+4))
k=int32(*_u8(a,uint32(j)+uint32(_consts[145])))
*_u8(a,uint32(l0)+4)=uint8(k)
l=int32(*_u8(a,uint32(l0)+5))
n=int32(*_u8(a,uint32(l)+uint32(_consts[145])))
*_u8(a,uint32(l0)+5)=uint8(n)
o=int32(*_u8(a,uint32(l0)+6))
p=int32(*_u8(a,uint32(o)+uint32(_consts[145])))
*_u8(a,uint32(l0)+6)=uint8(p)
q=int32(*_u8(a,uint32(l0)+7))
r=int32(*_u8(a,uint32(q)+uint32(_consts[145])))
*_u8(a,uint32(l0)+7)=uint8(r)
return
}
func Fn20879(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,c,g,h,d,i,j,e int32
_,_=i,j
b=Fn18827(m,112,9129270,484)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto b
}
e=0
c:return e
a:return 0
b:c=Fn18826(m,216,9129270,490)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+16)=c
if c!=0{*_i32(a,uint32(l0)+20)=216
d=32
base.MemoryFill(m,b+d,int32(0),int32(76))
*_i32(a,uint32(b)+108)=d
*_i64(a,uint32(b)+24)=6620516960021240235
*_i64(a,uint32(b)+16)= -7276294671082564993
*_i64(a,uint32(b)+8)= -6534734903820487822
*_i64(a,uint32(b))= -4942790177982912921
i=Fn20708(m,b,l1,l2)
a=m.M
j=Fn20708(m,b,24445264,64-l2)
a=m.M
*_i32(a,uint32(l0)+12)=112
*_i32(a,uint32(l0)+8)=b
e=1
goto c
}
Fn18829(m,b,9129270,491)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
}
func Fn21518(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,c,h,i,d int32
b=Fn18827(m,104,9135325,954)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
if l0==0{goto c
}
i= *_i32(a,uint32(l0)+4)
d=i
d:base.MemoryFill(m,b,int32(0),int32(104))
*_i32(a,uint32(b)+64)=1
*_i32(a,uint32(b)+56)=19
*_i64(a,uint32(b)+48)=4294967297
*_i64(a,uint32(b)+40)=34359738371
*_i32(a,uint32(b)+4)=64
*_i32(a,uint32(b)+88)=d
return b
a:return 0
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9135325,956,8436282)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,57,786688,c,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
c:d=0
goto d
}
func Fn21528(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,c,h,i,d int32
b=Fn18827(m,104,9135325,973)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
if l0==0{goto c
}
i= *_i32(a,uint32(l0)+4)
d=i
d:base.MemoryFill(m,b,int32(0),int32(104))
*_i32(a,uint32(b)+64)=2
*_i32(a,uint32(b)+56)=19
*_i64(a,uint32(b)+48)=4294967297
*_i64(a,uint32(b)+40)=34359738371
*_i32(a,uint32(b)+4)=64
*_i32(a,uint32(b)+88)=d
return b
a:return 0
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9135325,975,8436422)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,57,786688,c,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
c:d=0
goto d
}
func Fn21602(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9121190,86)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+56)
Fn17981(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
Fn18829(m,f,9121190,97)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
h= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+12)
Fn18831(m,h,i,9121190,99)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i64(a,uint32(l0)+48)=1074790400
*_i64(a,uint32(l0)+40)=1
*_i64(a,uint32(l0)+32)=8
*_i64(a,uint32(l0)+24)=1048576
*_i32(a,uint32(l0)+8)=0
Fn18829(m,l0,9121190,89)
a=m.M
k=m.ExcPending
if k==0{goto c
}
a:return
}
func Fn21622(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n int32
var b int64
c= *_i32(a,uint32(l0))
Fn20064(m,l0+4)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+16)
Fn18831(m,e,f,9130689,134)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+28)
i= *_i32(a,uint32(l0)+32)
Fn18831(m,h,i,9130689,135)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
Fn18831(m,k,l,9130689,136)
a=m.M
n=m.ExcPending
if n==0{*_i32(a,uint32(l0)+44)=0
b=0
*_i64(a,uint32(l0)+36)=b
*_i64(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
return
}
a:return
}
func Fn21922(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,c,f,g,h,i,j,k int32
var l,n,o,p,q,r,s,t int64
if l2&3==0{goto b
}
d= *_i32(a,uint32(l1)+32)
e= *_i32(a,uint32(l0)+32)
if e==0{goto a
}
if d==0{goto a
}
b= *_i32(a,uint32(l0)+28)
l= *_i64(a,uint32(b))
c= *_i32(a,uint32(l1)+28)
n= *_i64(a,uint32(c))
f=8
o= *_i64(a,uint32(b+f))
p= *_i64(a,uint32(c+f))
g=16
q= *_i64(a,uint32(b+g))
r= *_i64(a,uint32(c+g))
h=24
s= *_i64(a,uint32(b+h))
t= *_i64(a,uint32(c+h))
k=base.B2i32(l^n|(o^p)|(q^r|(s^t))==0)
c:return k
b:return 1
a:i=0
j=base.B2i32(e!=i)
k=j^(j|base.B2i32(d==i))
goto c
}
func Fn21975(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,d,b,f,c,g,h,i,j,k,l,n,o int32
if l0==0{goto d
}
e= *_i32(a,uint32(l0)+4)
d=e
e:if l1&3!=0{goto f
}
g:return 0
d:d=0
goto e
f:b=Fn18827(m,64,9121947,523)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto h
}
b:Fn18829(m,b,9121947,543)
a=m.M
o=m.ExcPending
if o==0{goto g
}
a:return 0
h: *_i32(a,uint32(b))=d
c=Fn17308(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+16)=c
if c==0{goto c
}
h=Fn17316(m,c,65537)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto c
}
*_i32(a,uint32(b)+20)=2
*_i32(a,uint32(b)+12)=2048
*_i32(a,uint32(b)+8)=l2
j=Fn21976(m,b,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{return b
}
c:l= *_i32(a,uint32(b)+16)
Fn17307(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn22240(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,i,b,j,f,g,k,l,n,h,o,p,d,q,r,e int32
c=0
i=m.G0
b=i-80
m.G0=b
if l0==c{e=c
goto a
}
j=int32(*_u8(a,uint32(l0)+16))
if j&1!=0{e=c
goto a
}
f=0
*_i32(a,uint32(b)+12)=f
g= *_i32(a,uint32(l0)+340)
if g==f{d=c
goto b
}
if l1!=0{goto d
}
h=0
e:o=Fn22232(m,l0,l1,l2,l3,b+16,h)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
d=o
b:q=int32(*_u8(a,uint32(l0)+16))
r=q|2
*_u8(a,uint32(l0)+16)=uint8(r)
e=d
a:m.G0=b+80
return e
d:k=Fn17994(m,g,b+16,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
if k==0{d=c
goto b
}
n= *_i32(a,uint32(b)+12)
h=n
goto e
c:return 0
}
func Fn22254(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,j,k,l,n,e,o,p,f,c,q,g,r,s,t,u int32
var h,v,i,b int32
d=0
j=Fn22230(m,l0,l1,15018,l2,l4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{b=d
goto b
}
l=Fn22247(m,l0,l3,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{b=d
goto b
}
e=1
o=int32(*_u8(a,uint32(l0)+16))
p=o&252|e
*_u8(a,uint32(l0)+16)=uint8(p)
f= *_i32(a,uint32(l0)+340)
if f!=0{g=f
goto c
}
c=Fn17984(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+340)=c
if c!=0{g=c
goto c
}
h=0
d:Fn17985(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
*_i32(a,uint32(l0)+340)=i
b=i
b:return b
a:return 0
c:r= *_i32(a,uint32(l0)+336)
s=Fn17987(m,g,r,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{b=e
goto b
}
u= *_i32(a,uint32(l0)+340)
h=u
goto d
}
func Fn22307(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,i,b,j,f,g,k,l,n,h,o,p,d,q,r,e int32
c=0
i=m.G0
b=i-80
m.G0=b
if l0==c{e=c
goto a
}
j=int32(*_u8(a,uint32(l0)+16))
if j&1!=0{e=c
goto a
}
f=0
*_i32(a,uint32(b)+12)=f
g= *_i32(a,uint32(l0)+336)
if g==f{d=c
goto b
}
if l1!=0{goto d
}
h=0
e:o=Fn22299(m,l0,l1,l2,l3,b+16,h)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
d=o
b:q=int32(*_u8(a,uint32(l0)+16))
r=q|2
*_u8(a,uint32(l0)+16)=uint8(r)
e=d
a:m.G0=b+80
return e
d:k=Fn17994(m,g,b+16,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
if k==0{d=c
goto b
}
n= *_i32(a,uint32(b)+12)
h=n
goto e
c:return 0
}
func Fn22321(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,j,k,l,n,e,o,p,f,c,q,g,r,s,t,u int32
var h,v,i,b int32
d=0
j=Fn22297(m,l0,l1,15080,l2,l4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{b=d
goto b
}
l=Fn22314(m,l0,l3,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{b=d
goto b
}
e=1
o=int32(*_u8(a,uint32(l0)+16))
p=o&252|e
*_u8(a,uint32(l0)+16)=uint8(p)
f= *_i32(a,uint32(l0)+336)
if f!=0{g=f
goto c
}
c=Fn17984(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+336)=c
if c!=0{g=c
goto c
}
h=0
d:Fn17985(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
*_i32(a,uint32(l0)+336)=i
b=i
b:return b
a:return 0
c:r= *_i32(a,uint32(l0)+332)
s=Fn17987(m,g,r,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{b=e
goto b
}
u= *_i32(a,uint32(l0)+336)
h=u
goto d
}
func Fn22590(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,h,i,j,b,c,k,l,d,n,o,p,e int32
var g,q,r int64
f=0
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
b=j-80
m.G0=b
if l1&2==0{e=f
goto a
}
if l0==0{e=f
goto a
}
c=b+32
k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l
*_i32(a,uint32(c)+8)=k
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8581150
d=b+12
*_i32(a,uint32(d)+16)=0
g=0
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
n= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=n
q= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=q
r= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=r
o=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,b+32,l3)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
e=o
a:m.G0=b+80
return e
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn22602(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var h,b,i,c,j,e,k,l,n,o,p,q,f,r,s,t int32
var d,u,v,w,g int32
_,_,_=k,p,s
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0))
c=Fn20062(m,i,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=0
*_i32(a,uint32(b)+12)=e
if c!=0{goto c
}
g=e
d:m.G0=b+16
return g
a:return 0
c:k=Fn17932(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn17446(m,c,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn17933(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if 0<=n{goto b
}
f= *_i32(a,uint32(b)+12)
if f==0{goto b
}
Fn17401(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+12)=0
b:s=Fn17198(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=0
u= *_i32(a,uint32(b)+12)
v=Fn22603(m,l0,d,d,d,u,l3,l4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
goto d
}
func Fn22667(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,c,h,e,i,f,b,g int32
var j,k int64
d= *_i32(a,uint32(l0)+68)
if uint32(d)<=uint32(l3){c=0
for{h=int32(*_u8(a,uint32(l0)+80))
e=1
i=m.G0
f=16
b=i-f
m.G0=b
j= *_i64(a,uint32(l2+c))
*_i64(a,uint32(b)+8)=j
Fn20497(m,b+8,l0+128,int32(uint32(h)>>(uint(e)%32))&e)
a=m.M
k= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1+c))=k
m.G0=b+f
g=c+d
if uint32(g)<=uint32(l3-d){c=g
continue
}
break
break
}
}else{}
return 1
}
func Fn22776(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,h,i,x,f,j,k,y,b,l,n,z,A,g,o,p int32
var q,d,e,r,B,C,s,D,E,t,F,G,u,v,w int32
var H,I int64
if 16<=uint32(l3){c= *_i32(a,uint32(l0))
h=0
i= *_i32(a,uint32(l0)+28)
if base.B2i32(c==h)&base.B2i32(i!=2)==h{if i==2{x=128
*_u8(a,uint32(l0+c)+4)=uint8(x)
f=c+1
}else{f=c
}
j=l0+4
k=8-f
if k!=0{base.MemoryFill(m,f+j,int32(0),k)
}else{}
y=m.G0
b=y-144
m.G0=b
l=l0+20
n=l0+12
z=int32(*_u8(a,uint32(l0)+20))
A=int32(*_u8(a,uint32(l0)+12))
g=0
o=z
p=A
for{q=j+g
d= *_i32(a,uint32(q+4))
e= *_i32(a,uint32(q))
r=159
B=p&r|64
*_u8(a,uint32(l0)+12)=uint8(B)
C=o&r|32
*_u8(a,uint32(l0)+20)=uint8(C)
*_i32(a,uint32(b)+128)=e
*_i32(a,uint32(b)+136)=e
*_i32(a,uint32(b)+132)=d
*_i32(a,uint32(b)+140)=d
Fn20470(m,n)
a=m.M
Fn20471(m,n,b)
a=m.M
s=1
Fn20497(m,b+136,b,s)
a=m.M
Fn20470(m,l)
a=m.M
Fn20471(m,l,b)
a=m.M
Fn20497(m,b+128,b,s)
a=m.M
D= *_i32(a,uint32(b)+140)
*_i32(a,uint32(l0)+24)=d^D
E= *_i32(a,uint32(b)+128)
t=e^E
*_i32(a,uint32(l0)+20)=t
F= *_i32(a,uint32(b)+132)
*_i32(a,uint32(l0)+16)=d^F
G= *_i32(a,uint32(b)+136)
u=e^G
*_i32(a,uint32(l0)+12)=u
v=g+8
if uint32(v)<8{g=v
o=t
p=u
continue
}
break
break
}
m.G0=b+144
}else{}
H= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(l1))=H
I= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(l1)+8)=I
*_i32(a,uint32(l2))=16
w=1
}else{w=0
}
return w
}
func Fn22881(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,d,b,f,g,h,k,l,c,i,j,n,o int32
if l0==0{goto b
}
if l1==0{goto c
}
if 0<l2{goto d
}
e:return 0
b:if l1!=0{goto f
}
e=0
g:return e
f:e= -1
goto g
c:return 1
a:n=int32(*_u8(a,uint32(b)))
o=int32(*_u8(a,uint32(n)+uint32(_consts[146])))
return j-o
d:d=l0
b=l1
f=l2+1
h:g=int32(*_u8(a,uint32(d)))
if g==0{goto i
}
h=int32(*_u8(a,uint32(g)+uint32(_consts[146])))
k=int32(*_u8(a,uint32(b)))
l=int32(*_u8(a,uint32(k)+uint32(_consts[146])))
if h!=l{j=h
goto a
}
c=1
i=f-c
if uint32(c)<uint32(i){d=d+c
b=b+c
f=i
goto h
}
goto e
i:j=0
goto a
}
func Fn22921(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,l,c,d,e,n,o,f,p int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
b= *_i32(a,uint32(l0)+292)
if b==0{goto a
}
j=int32(*_u8(a,uint32(b)+17))
if j&144!=0{goto d
}
l=1
*_u16(a,uint32(b)+16)=uint16(l)
a:if l1==3082{goto b
}
if l1&251!=10{goto b
}
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+68)
if d!=0{goto e
}
f=0
f: *_i32(a,uint32(l0)+76)=f
b:p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn22918(m,b)
a=m.M
k=m.ExcPending
if k==0{goto a
}
g:return
e:e=0
n=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,c,e,e)
a=m.M
o=m.ExcPending
if o!=0{goto g
}
f=n
goto f
}
func Fn23016(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,k,l,c,d,n,e,o,p,f,g,h,q,r,s int32
var i int32
if l0!=0{goto e
}
k=Fn22979(m,24564760)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return k
b:o=Fn22979(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+36)
if g==0{goto f
}
c:r=Fn22912(m,f,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i=r
g: *_i32(a,uint32(l0)+36)=i
return o
d:c= *_i32(a,uint32(l0))
d=25
*_i32(a,uint32(c)+64)=d
Fn22921(m,c,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=24564760
goto b
e:b= *_i32(a,uint32(l0)+120)
if b==0{goto d
}
j=int32(*_u16(a,uint32(l0)+144))
if uint32(j)<=uint32(l1){goto d
}
e=b+l1*40
goto b
a:return 0
f:h=0
q=int32(*_u8(a,uint32(f)+87))
if q==h{i=h
goto g
}
goto c
goto c
}
func Fn23020(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,c,i,g,j,h,b,k,d,l,n,o,p,q,r,e int32
f=l1-1
c=Fn23021(m,l0,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c==0{goto c
}
if 4294967293<uint32(l4-1){e=c
goto b
}
m.T0[l4].(func(*base.Module,int32))(m,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=c
b:return e
a:return 0
c:if l2==0{goto d
}
g=0
j= *_i32(a,uint32(l0)+100)
h=j+f*40
b=Fn22917(m,h,l2,base.I64_extend_i32_s(l3),g,l4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d= *_i32(a,uint32(l0))
l=int32(*_u8(a,uint32(d)+84))
*_u8(a,uint32(h)+18)=uint8(l)
if b==0{e=g
goto b
}
*_i32(a,uint32(d)+64)=b
Fn22921(m,d,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0))
p=Fn22912(m,o,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return p
d:return 0
}
func Fn23027(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,g,h,x,i,d,n,o,j,b,k,c,p,l,q,r int32
var e,f,s,t,y,u,z,A,B,v int32
if l1==0{goto a
}
w=Fn37997(m,l1)
a=m.M
if l0==0{goto a
}
g= *_i32(a,uint32(l0)+128)
if g==0{goto a
}
h=w&1073741823
x= *_i32(a,uint32(g)+4)
i=2
d:d=g+i<<2
n=d+8
if h==0{goto e
}
o=int32(*_u8(a,uint32(n)))
if o==0{goto f
}
j=d+9
b=l1
k=h-1
c=o
g:p=int32(*_u8(a,uint32(b)))
if c!=p{e=b
f=c
goto b
}
if p==0{e=b
f=c
goto b
}
if k==0{e=b
f=c
goto b
}
l=1
q=b+l
r=int32(*_u8(a,uint32(j)))
if r!=0{j=j+l
b=q
k=k-l
c=r
goto g
}
e=q
f=0
b:s=e
t=f
h:y=int32(*_u8(a,uint32(s)))
u=t-y
i:if u!=0{goto c
}
z=int32(*_u8(a,uint32(h+n)))
if z!=0{goto c
}
A= *_i32(a,uint32(d))
return A
a:return 0
c:B= *_i32(a,uint32(d+4))
v=B+i
if v<x{i=v
goto d
}
goto a
e:u=0
goto i
f:s=l1
t=0
goto h
}
func Fn23175(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,c,e,i,f,j,d,b,k,l,g int32
h=m.G0
c=h-16
m.G0=c
e= *_i32(a,uint32(l0))
i= *_i32(a,uint32(e)+220)
f=m.T0[i].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,l1,c+12,0)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
if f==0{d= *_i32(a,uint32(c)+12)
b= *_i32(a,uint32(d)+8)
k= *_i32(a,uint32(b)+4)
if k!=l1{*_i32(a,uint32(b)+72)=d
*_i32(a,uint32(b)+52)=l0
*_i32(a,uint32(b)+4)=l1
l= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+56)=l
if l1==1{g=100
}else{g=0
}
*_u8(a,uint32(b)+9)=uint8(g)
}else{}
*_i32(a,uint32(l2))=b
}else{}
m.G0=c+16
return f
}
func Fn23241(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,g,h,i,j,k,c,l,n,o,d,e,p,q,r int32
_=p
f= *_i32(a,uint32(l0)+24)
if 32<=f{goto c
}
i=Fn22914(m,l0,32,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{goto d
}
k= *_i32(a,uint32(l0)+8)
c=k
e:Fn23240(m,c,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=1
*_u8(a,uint32(l0)+18)=uint8(n)
o=int32(*_u16(a,uint32(l0)+16))
d=o|514
if l2!=0{goto f
}
e=d
g: *_u16(a,uint32(l0)+16)=uint16(e)
if l1!=1{goto h
}
b:return 0
d:r=0
*_u8(a,uint32(l0)+18)=uint8(r)
return 7
c:b= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+8)=b
g=int32(*_u16(a,uint32(l0)+16))
h=g&45
*_u16(a,uint32(l0)+16)=uint16(h)
c=b
goto e
a:return 0
f:e=d&65491
goto g
h:p=Fn22994(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn23393(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,c,j,k,l,d,n,g,e,f,o,p,h,b int32
i=int32(*_u8(a,uint32(l0)+35))
if i!=0{b=0
goto a
}
c=1
j= *_i32(a,uint32(l0)+8)
if j!=0{b=c
goto a
}
k= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=0
l= *_i32(a,uint32(l0)+16)
d=100
n= *_i32(a,uint32(l0)+4)
g=n+l1
if uint32(g)<=uint32(d){goto b
}
e=g+d
c:f=Fn22872(m,l,base.I64_extend_i32_u(e))
a=m.M
o=m.ExcPending
if o!=0{goto d
}
if f==0{goto e
}
*_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0))=f
h= *_i32(a,uint32(l0)+4)
if h==0{b=c
goto a
}
base.MemoryCopy(m,f,k,h)
b=c
a:return b
b:e=d
goto c
d:return 0
e:p=1
*_u8(a,uint32(l0)+35)=uint8(p)
return 0
}
func Fn23506(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,f,i,j,k,l,e,n,g,h,o,b int32
c=0
d= *_i32(a,uint32(l0))
f= *_i32(a,uint32(d)+364)
if f==c{b=c
goto a
}
i=int32(*_u8(a,uint32(d)+181))
if i!=0{b=c
goto a
}
j=int32(*_u8(a,uint32(l0)+220))
if j!=0{b=c
goto a
}
k= *_i32(a,uint32(d)+368)
l= *_i32(a,uint32(l0)+260)
e=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,k,l1,l2,l3,l4,l)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if e==1{goto c
}
if e&-3==0{b=e
goto a
}
g=1
h=8720278
d:Fn22913(m,l0,h,0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(l0)+12)=g
b=1
a:return b
b:return 0
c:g=23
h=9021922
goto d
}
func Fn23549(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,h,c,d,i,e,f,g int32
if l1==1{b=int32(*_u8(a,uint32(l0)+19))
if b==0{h= *_i32(a,uint32(l0)+48)
c=h+1
*_i32(a,uint32(l0)+48)=c
return c
}
d=b-1
*_u8(a,uint32(l0)+19)=uint8(d)
i= *_i32(a,uint32(l0+d&255<<2)+136)
return i
}
e= *_i32(a,uint32(l0)+32)
if l1<=e{*_i32(a,uint32(l0)+32)=e-l1
f= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=f+l1
return f
}
g= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=g+l1
return g+1
}
func Fn23552(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,c,h,e,f,g,i,d,j int32
if l0==0{goto a
}
a=l0
b:c= *(*int32)(unsafe.Add(b,uint32(a)+4))
if c&532480!=0{goto c
}
i=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
d=i
d:if d==176{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+28))=l1
j=176
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(j)
*(*uint8)(unsafe.Add(b,uint32(a)+2))=uint8(d)
*(*int32)(unsafe.Add(b,uint32(a)+4))=c& -8193
a:return
c:if c&524288!=0{goto e
}
e=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if e!=114{d=e
goto d
}
f=a+12
f:g= *(*int32)(unsafe.Add(b,uint32(f)))
if g!=0{a=g
goto b
}
goto a
e:h= *(*int32)(unsafe.Add(b,uint32(a)+20))
f=h+8
goto f
}
func Fn24194(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
var s int32
_,_=l,o
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0!=0{goto c
}
d:s=m.G0
m.G0=s+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(l0)+16)
if b!=0{goto e
}
f:h= *(*int32)(unsafe.Add(a,_consts[147]))
if h!=0{goto g
}
h:q= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[q].(func(*base.Module,int32))(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto d
e:f= *_i32(a,uint32(l0)+8)
m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
g=m.ExcPending
if g==0{goto f
}
a:return
g:i= *(*int32)(unsafe.Add(a,_consts[148]))
j=m.T0[i].(func(*base.Module,int32)int32)(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=28166848
n= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=n-j
o=28166884
p= *(*int32)(unsafe.Add(a,_consts[151]))
*(*int32)(unsafe.Add(a,_consts[151]))=p-1
goto h
}
func Fn24263(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t int32
_,_,_=g,n,p
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
Fn24264(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+4)
g=Fn22907(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[147]))
if i!=0{goto c
}
d:r= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[r].(func(*base.Module,int32))(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=m.G0
m.G0=t+32
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:j= *(*int32)(unsafe.Add(a,_consts[148]))
k=m.T0[j].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=28166848
o= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=o-k
p=28166884
q= *(*int32)(unsafe.Add(a,_consts[151]))
*(*int32)(unsafe.Add(a,_consts[151]))=q-1
goto d
}
func Fn24384(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,c,k,b,l,f,n,o,p,g,q,r,s,d,h int32
var e int32
i=l1
j=m.G0
c=j-16
m.G0=c
*_i32(a,uint32(c)+12)=0
k= *(*int32)(unsafe.Add(a,_consts[152]))
b=m.T0[k].(func(*base.Module,int32,int32)int32)(m,1,12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto c
}
*_u8(a,uint32(b)+8)=uint8(i)
*_i32(a,uint32(b)+4)=1
*_i32(a,uint32(b))=0
f=Fn24308(m,c+12,27920952,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if f!=0{goto d
}
g= *_i32(a,uint32(c)+12)
q= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=g
r=int32(*_u8(a,uint32(l0)+16))
s= *_i32(a,uint32(l0)+12)
d=g
e: *_u8(a,uint32(d)+16)=uint8(r)
*_i32(a,uint32(d)+12)=s
h= *_i32(a,uint32(d)+4)
if h!=0{d=h
goto e
}
*_i32(a,uint32(d)+4)=q
e=0
b:m.G0=c+16
return e
a:return 0
c:e=27
goto b
d:o= *(*int32)(unsafe.Add(a,_consts[153]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=f
goto b
}
func Fn24419(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i,j,k,l,n,o int32
c=l1+68
d= *_i32(a,uint32(c))
if d==0{goto b
}
e= *_i32(a,uint32(l1)+100)
f=Fn37997(m,e)
a=m.M
b=Fn24535(m,l0,e,f+1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d!=b{goto b
}
Fn24677(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l1)+440)
*_i32(a,uint32(l1)+440)=i& -8388609
j= *_i32(a,uint32(b)+12)
if j==0{goto d
}
c:n= *_i32(a,uint32(l1)+440)
*_i32(a,uint32(l1)+440)=n& -8388609
o= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=o-1
b:return
a:return
d:k= *_i32(a,uint32(b)+16)
Fn24534(m,l0,b+20,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto c
goto c
}
func Fn24442(m*base.Module)int32{a:=m.M
var h,b,i,j,e,k,f,d,l,n,o,g int32
var c int64
h= *(*int32)(unsafe.Add(a,_consts[152]))
b=m.T0[h].(func(*base.Module,int32,int32)int32)(m,1,168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b!=0{goto b
}
g=0
c:return g
a:return 0
b: *_i32(a,uint32(b))=2115074590
j= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=j|2
e=b+12
k=m.G0
f=k-32
c=0
*_i64(a,uint32(f)+8)=c
*_i64(a,uint32(e))=c
*_i64(a,uint32(f)+16)=c
*_i64(a,uint32(e)+8)=c
*_i64(a,uint32(f)+24)=c
*_i64(a,uint32(e)+16)=c
*_i32(a,uint32(b)+8)=1
Fn24531(m,b+128,23,16148,16149,16479)
a=m.M
d=Fn24520(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+52)=d
if d!=0{*_i32(a,uint32(d)+4)=0
o= *_i32(a,uint32(d)+2164)
*_i32(a,uint32(d)+2164)=o|131072
g=b
goto c
}
Fn24443(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
}
func Fn24588(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,h,e,f,i,d,j,c int32
b=0
g=Fn37982(m,l1,b,l2)
a=m.M
if g!=0{d=8678093
goto b
}
if uint32(l2)<3{goto c
}
h=Fn37982(m,l1,13,l2-2)
a=m.M
if h==0{goto c
}
d=8678112
b:Fn24486(m,l0,d,0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
c=8
a:return c
c:e= *_i32(a,uint32(l0)+188)
if e<2{c=b
goto a
}
f=int32(*_u8(a,uint32(l1)))
if base.B2i32(base.B2i32(f!=32)&base.B2i32(f!=9)==0)&base.B2i32(e!=2)!=0{c=b
goto a
}
i=Fn37982(m,l1,58,l2)
a=m.M
if i!=0{c=b
goto a
}
d=8712013
goto b
d:return 0
}
func Fn24649(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,e,f,g,h,i,c,j,k,d,l,n,o,p,q,r int32
var s,t,u,v,w,x int32
b=Fn24648(m,24605240,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
f= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32,int32,int32))(m,f,l2,l3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c= *_i32(a,uint32(b))
if l4==0{goto c
}
d=l4
d:l= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(c)+8)
m.T0[n].(func(*base.Module,int32,int32))(m,d,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+8)
q= *_i32(a,uint32(c)+20)
r= *_i32(a,uint32(c)+4)
m.T0[r].(func(*base.Module,int32,int32,int32))(m,p,d,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+8)
u= *_i32(a,uint32(c)+8)
m.T0[u].(func(*base.Module,int32,int32))(m,d,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[153]))
m.T0[w].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x==0{return 0
}
a:return 0
b:return 27
c:j= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(c)+12)
d=j+k
goto d
}
func Fn24673(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,i,d,j,k,e,c,l,n,o,p,b,q int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
switch l2-11{case 0:goto c
default:case 4:goto d
}
c= *_i32(a,uint32(l0)+4)
if c==0{goto e
}
l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+52)
o=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,l1,l2,l3,l4)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
b=o
a:q=m.G0
m.G0=q+32
return b
b:base.Wasm_trap_unreachable()
for{}
d:e=0
*_i32(a,uint32(l4))=e
b=e
goto a
c:i= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(i)+4)
j=int32(*_u16(a,uint32(d)+20))
*_i32(a,uint32(l3))=j
k= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l4))=k
b=0
goto a
e:b=48
goto a
f:return 0
}
func Fn24694(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,h,i,j,k,d int32
var c,e int64
f= *(*int32)(unsafe.Add(a,_consts[154]))
b=m.T0[f].(func(*base.Module,int32)int32)(m,80)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto b
}
d=0
c:return d
a:return 0
b:c=3255307777713450285
*_i64(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+28)=c
h=Fn24956(m,l0,b+36,23)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{e=0
*_i64(a,uint32(b)+72)=e
*_i64(a,uint32(b)+64)=e
d=b
goto c
}
j= *(*int32)(unsafe.Add(a,_consts[153]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
}
func Fn24728(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,b,c,h,i,j,f,k,l,n,o,p,q,r,s int32
var d int32
_=i
e=0
g=m.G0
b=g-32
m.G0=b
c=b+8
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(c)+12)=8000000
*_i32(a,uint32(c)+8)=e
*_i64(a,uint32(c))=0
h=0
*_u8(a,uint32(b)+28)=uint8(h)
i=Fn24723(m,b+24,16282,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f= *_i32(a,uint32(b)+24)
k=int32(*_u8(a,uint32(b)+28))
if k!=0{goto c
}
n= *_i32(a,uint32(f)+4)
if n!=0{goto d
}
q= *(*int32)(unsafe.Add(a,_consts[155]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,9844351)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=r
b:m.G0=b+32
return d
a:return 0
c:Fn25153(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=e
goto b
d:o= *_i32(a,uint32(b)+24)
p= *_i32(a,uint32(o))
d=p
goto b
}
func Fn24855(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,b,d,v,w,x,y,h,i,j,k,l,n,e,o,p int32
var f,q,c int32
var r,g,s,z,t,A int64
u=m.G0
b=u-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
d=0
if uint32(l3)<4{c=d
goto a
}
v=int32(*_u8(a,uint32(l2)))
if 9<uint32((v-48)&255){c=d
goto a
}
w=int32(*_u8(a,uint32(l2)+1))
if 9<uint32((w-48)&255){c=d
goto a
}
x=int32(*_u8(a,uint32(l2)+2))
if 9<uint32((x-48)&255){c=d
goto a
}
y=int32(*_u8(a,uint32(l2)+3))
if y!=32{c=d
goto a
}
h=b+12
r=0
*_i64(a,uint32(b))=r
i=8
j= *_i32(a,uint32(h))
k=int32(*_u8(a,uint32(j)))
if uint32((k-58)&255)<246{f=i
goto b
}
l=int32(*_u8(a,uint32(k)+uint32(_consts[156])))
if l==0{f=i
goto b
}
n=l
e=j+1
g=r
c:s=base.I64_extend_i32_u(n)&15
z=base.I64_div_s(999-s,int64(10))
if z<g{goto d
}
t=g*10+s
o=int32(*_u8(a,uint32(e)))
if uint32((o-58)&255)<246{goto e
}
p=int32(*_u8(a,uint32(o)+uint32(_consts[156])))
if p!=0{n=p
e=e+1
g=t
goto c
}
e: *_i32(a,uint32(h))=e
*_i64(a,uint32(b))=t
f=0
b:q=f
f:if q!=0{c=d
goto a
}
A= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(A)
c=1
a:m.G0=b+16
return c
d:q=7
goto f
}
func Fn24888(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,f,l,g,n,o,h,p,d,q,e,r,s int32
var t,u,c int32
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+16)
f=m.T0[k].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f!=0{c=f
goto b
}
g=0
n= *_i32(a,uint32(l0))
o=int32(*_u8(a,uint32(n)+34))
if o&1==g{c=g
goto b
}
h= *_i32(a,uint32(l2)+4)
p=int32(*_u8(a,uint32(h)))
if p==0{goto c
}
e=Fn25388(m,h,b+12,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if e!=0{c=e
goto b
}
s= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(b)+8)
Fn24513(m,l2,s,t,16188)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=e
b:m.G0=b+16
return c
a:return 0
c:d=0
Fn24513(m,l2,d,d,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=d
goto b
}
func Fn24930(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,c,j,d,k,l,n,o,e,p,q,r,f,b int32
var s int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
c=27
j= *(*int32)(unsafe.Add(a,_consts[152]))
d=m.T0[j].(func(*base.Module,int32,int32)int32)(m,1,12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d==0{b=c
goto b
}
l=Fn24522(m,l0,8398684,d,16351)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{b=c
goto b
}
o= *(*int32)(unsafe.Add(a,_consts[152]))
e=m.T0[o].(func(*base.Module,int32,int32)int32)(m,1,128)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{b=c
goto b
}
q=Fn25190(m,l1,8746280,e,16352)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto d
}
f=0
e:b=f
b:s=m.G0
m.G0=s+32
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:f=27
goto e
}
func Fn25261(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,d,i,j,k,c,e,l,f int32
g=m.G0
b=g-32
m.G0=b
h=int32(*_u8(a,uint32(l1)+72))
d=h&4
i=int32(*_u8(a,uint32(l1)+68))
if i&3!=0{goto a
}
b:m.G0=b+32
if d!=0{goto c
}
f=6
d:return f
a:j= *_i32(a,uint32(l1)+4)
k= *_i32(a,uint32(j)+4)
c=9844351
*_i32(a,uint32(b+16))=c
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=k
if d!=0{goto e
}
e=8455570
f: *_i32(a,uint32(b))=e
Fn24486(m,l0,8605749,b)
a=m.M
l=m.ExcPending
if l!=0{goto g
}
goto b
e:e=8392374
goto f
g:return 0
c:f=5
goto d
}
func Fn25276(m*base.Module,l0 int32,l1 int32){c:=m.M
var f,b,d,a,g,h,e,i,j,k int32
_=j
f=m.G0
b=f-256
m.G0=b
if l1==0{goto a
}
d= *(*int32)(unsafe.Add(c,_consts[157]))
if d==0{goto a
}
a=Fn37997(m,l1)
c=m.M
if uint32(a-255)<4294967042{goto a
}
if a!=0{goto b
}
c:g=int32(*(*uint8)(unsafe.Add(c,uint32(a+l1-1))))
if g!=10{goto d
}
e=a
e:i=0
*(*uint8)(unsafe.Add(c,uint32(e+b)))=uint8(i)
j=Fn37943(m,b,d)
c=m.M
k=m.ExcPending
if k!=0{goto f
}
a:m.G0=b+256
return
b:base.MemoryCopy(m,b,l1,a)
goto c
d:h=10
*(*uint8)(unsafe.Add(c,uint32(a+b)))=uint8(h)
e=a+1
goto e
f:return
}
func Fn25434(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,i,j,b,c,k,l,n,o,d,p,e,q int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+24)
if i!=0{goto b
}
c:e=0
d:q=m.G0
m.G0=q+32
return e
a:base.Wasm_trap_unreachable()
for{}
b:j= *_i32(a,uint32(l0)+28)
b=0
c=1
e:k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(k+b))
if l!=0{goto f
}
g:if int32(uint32(c)>>(uint(j)%32))==0{b=b+4
c=c+1
goto e
}
goto c
f:n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(n+b))
d=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,o,l2)
a=m.M
p=m.ExcPending
if p!=0{goto h
}
if d!=0{e=d
goto d
}
goto g
h:return 0
}
func Fn25505(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,c int64
var d,j,k,l,e,n,o,p,f,q,b int32
g=int64(*_i32(a,uint32(l0)+60))
h=int64(*_i32(a,uint32(l1)+4))
i=int64(*_i32(a,uint32(l1)+8))
c=g+(h-i)
if 18446744069414584320<=uint64(c-2147483648){goto d
}
d= -1
e:if d!=0{b= -524
goto b
}
j= *_i32(a,uint32(l0)+60)
if j<=0{goto a
}
k= *_i32(a,uint32(l0)+48)
if k==0{goto f
}
l=int32(*_u8(a,uint32(l0)+92))
e=int32(uint32(l)>>2)&1
g:if e==0{goto a
}
n= *_i32(a,uint32(l1))
Fn25471(m,l0,4)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
p=int32(*_u8(a,uint32(l0)+92))
if p&12!=0{goto a
}
f=Fn25483(m,n,l0)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
if f< -900{b=f
goto b
}
a:b=0
b:return b
d: *_u32(a,uint32(l0)+60)=uint32(c)
d=0
goto e
f:e=0
goto g
c:return 0
}
func Fn25658(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i,j int32
c= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+16)=c
d= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+20)=d
e= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+24)=e
f= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+28)=f
b=l1+16
g= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+32)=g
h= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0)+36)=h
i= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+40)=i
j= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+12)=1797285236
*_i32(a,uint32(l0)+8)=2036477234
*_i32(a,uint32(l0)+4)=857760878
*_i32(a,uint32(l0))=1634760805
*_i32(a,uint32(l0)+44)=j
return
}
func Fn25666(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f,g,h,i,b,j,d,k,l,n,o,e,c,p int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+4)
b=m.T0[i].(func(*base.Module,int32,int32)int32)(m,140,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b))=l6
d= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(b)+4)=d
k=Fn25614(m,b+8,d,l2,l4,l6)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto e
}
e=1
*_i32(a,uint32(l3))=e
*_i32(a,uint32(l7))=b
*_i32(a,uint32(l5))=e
c=0
b:p=m.G0
m.G0=p+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:c= -6
goto b
e:n= *_i32(a,uint32(l0)+12)
m.T0[n].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c= -1
goto b
}
func Fn25692(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,j,b,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l1))
if f!=0{goto d
}
e:n= *_i32(a,uint32(l1)+24)
if n!=0{goto f
}
b:p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(l1)+192)
Fn17305(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l1)+192)=0
i= *_i32(a,uint32(l1)+196)
Fn17305(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l1)+196)=0
b= *_i32(a,uint32(l1)+456)
if b!=0{goto g
}
h: *_i32(a,uint32(l1))=0
goto e
a:return
g:k= *_i32(a,uint32(l0)+12)
m.T0[k].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l1)+456)=0
goto h
f:Fn25691(m,l0,l1+24)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn25714(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
_=g
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
if l0==0{goto d
}
i=int32(*_u8(a,uint32(l0)+376))
if i&1!=0{goto e
}
a: *_i32(a,uint32(l0)+376)=0
*_i32(a,uint32(l0)+372)=l1
*_i32(a,uint32(l0)+368)=l2
b:m.G0=b+16
return l1
c:base.Wasm_trap_unreachable()
for{}
d:if l2==0{goto b
}
*_i32(a,uint32(b))=l2
f= *(*int32)(unsafe.Add(a,_consts[121]))
g=Fn37939(m,f,9740375,b)
a=m.M
h=m.ExcPending
if h==0{goto b
}
f:return 0
e:j= *_i32(a,uint32(l0)+368)
k= *_i32(a,uint32(l0)+12)
m.T0[k].(func(*base.Module,int32,int32))(m,j,l0)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
goto a
goto a
}
func Fn25821(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var c,d,e,f,b,g,h,i,j,k,l,n int32
if l0==0{goto a
}
if l1==0{goto a
}
if l2!=0{goto b
}
c:if l3!=0{goto d
}
e:if l4!=0{goto f
}
g:if l5!=0{goto h
}
i:b=int32(*_u8(a,uint32(l1)+28))
if l6!=0{goto j
}
k:g= *_i32(a,uint32(l1))
h= *_i32(a,uint32(l1)+4)
i=int32(*_u8(a,uint32(l1)+24))
j=int32(*_u8(a,uint32(l1)+25))
k=int32(*_u8(a,uint32(l1)+26))
l=int32(*_u8(a,uint32(l1)+27))
Fn25797(m,l0,g,h,i,j,b,k,l)
a=m.M
n=m.ExcPending
if n!=0{goto l
}
a:return
b:c= *_i32(a,uint32(l1))
*_i32(a,uint32(l2))=c
goto c
d:d= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l3))=d
goto e
f:e=int32(*_u8(a,uint32(l1)+24))
*_i32(a,uint32(l4))=e
goto g
h:f=int32(*_u8(a,uint32(l1)+25))
*_i32(a,uint32(l5))=f
goto i
j: *_i32(a,uint32(l6))=b
goto k
l:return
}
func Fn26001(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,c,g,d,h,i,j,k,l,e int32
f=m.G0
b=f-16
m.G0=b
c= *_i32(a,uint32(l0))
g= *_i32(a,uint32(c)+4)
d= *_i32(a,uint32(l0)+4)
if uint32(g-d)<uint32(l2){goto a
}
if l2!=0{goto b
}
c:l= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=l+l2
e=1
d:m.G0=b+16
return e
a:h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=i
Fn25952(m,h,9334741,b)
a=m.M
j=m.ExcPending
if j==0{e=0
goto d
}
return 0
b:k= *_i32(a,uint32(c))
base.MemoryCopy(m,l1,k+d,l2)
goto c
}
func Fn26101(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,d,f,g,h,i,j,k,b int32
if l0==0{goto c
}
e=1
c= *_i32(a,uint32(l0)+4)
if c==0{b=e
goto a
}
d= *_i32(a,uint32(l0)+24)
if d==0{b=e
goto a
}
f=int32(*_u8(a,uint32(c)+8))
if f&2==0{b=4
goto a
}
if l1==0{goto b
}
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l1))
if(int32(uint32(g)>>18)^int32(uint32(h)>>11))&1==0{goto b
}
*_i32(a,uint32(d))=9479923
b=8
a: *_i32(a,uint32(l0)+8)=b
return b
c:return 8
b:i= *_i32(a,uint32(c)+52)
j=m.T0[i].(func(*base.Module,int32,int32,int64,int32,int32)int32)(m,d,l1,0,1,l2)
a=m.M
k=m.ExcPending
if k==0{b=j
goto a
}
return 0
}
func Fn26278(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var c,d,e,a,g,f,i,j,h,k,l,n int32
c=l0
d=l2
e=0
for{if uint32(e)<uint32(l4){a=0
for{if uint32(l3)<=uint32(a){break
}
g=c+a
f=1
i=int32(*(*uint8)(unsafe.Add(b,uint32(g+f))))
j=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
h=a+(c+l1)
k=int32(*(*uint8)(unsafe.Add(b,uint32(h))))
l=int32(*(*uint8)(unsafe.Add(b,uint32(h+f))))
n=(i+j+k+l)<<(uint(f)%32)
*(*uint16)(unsafe.Add(b,uint32(d+a)))=uint16(n)
a=a+2
continue
break
}
c=c+l1<<1
d=d- -64
e=e+2
continue
}
break
break
}
return
}
func Fn26559(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){c:=m.M
var f,d,b,a,e,g,h int32
f=int32(*(*uint8)(unsafe.Add(c,uint32(l2+l4-1))))
d=l0
b=0
for{if base.B2i32(l3==b)==0{a=0
for{if base.B2i32(l2==a)==0{e=int32(*(*uint8)(unsafe.Add(c,uint32(l2+a)+uint32(_consts[158]))))
g=int32(*(*uint8)(unsafe.Add(c,uint32(l5+b))))
h=int32(uint32(f*((0-e)&255)+g*e+128)>>8)
*(*uint8)(unsafe.Add(c,uint32(d+a)))=uint8(h)
a=a+1
continue
}
break
break
}
d=d+l1
b=b+1
continue
}
break
break
}
return
}
func Fn26759(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){k:=m.M
var h,a,b,c,d,e,i,l,j,n,f,g,o int32
h=0
a=h
b=h
for{if l2==a{break
}
o=int32(*(*uint8)(unsafe.Add(k,uint32(l4+a))))
a=a+1
b=b+o
continue
break
}
c=l5
d=l3
e=b
for{if d!=0{i=1
l=int32(*(*uint8)(unsafe.Add(k,uint32(c))))
c=c+i
d=d-i
e=e+l
continue
}
break
break
}
j=l2+l3
n=base.I32_div_u_s(e+int32(uint32(j)>>1),j)
f=l0
g=l3
for{if g!=0{if l2!=0{base.MemoryFill(m,f,n,l2)
}else{}
f=f+l1
g=g-1
continue
}
break
break
}
return
}
func Fn26809(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,s,as,f,t,g,u,h,v,i,w,x,c,y,z,A int32
var B,C,D,E,F,G,j,d,H,k,I,J,K,L,N,O int32
var l,P,Q,R,S,T,U,V,W,X,Y,Z,n,aa,e,ab int32
var ac,ad,o,ae,at,af,ag,ah,ai,p,aj,au,ak,al,am,an int32
var q,ao,av,ap,aq,r,ar,aw int32
b=0
for{if b!=4{s=int32(*_u8(a,uint32(l3)))
as=int32(*_u8(a,uint32(l2)))
f=b+(l0-l1<<1)
t=int32(*_u8(a,uint32(f)))
g=b+(l0-l1)
u=int32(*_u8(a,uint32(g)))
h=l0+b
v=int32(*_u8(a,uint32(h)))
i=b+(l0+l1)
w=int32(*_u8(a,uint32(i)))
x=t-u
c=31
y=x>>(uint(c)%32)
z=w-v
A=z>>(uint(c)%32)
B=u-v
C=B>>(uint(c)%32)
D=1
E=t-w
F=E>>(uint(c)%32)
G=int32(*_u8(a,uint32(l4)))
j= -128
d=127
H=int32(*_u8(a,uint32(h)))
k=128
I=base.I32_extend8_s(H^k)
J=int32(*_u8(a,uint32(f)))
K=base.I32_extend8_s(J^k)
L=int32(*_u8(a,uint32(i)))
N=base.I32_extend8_s(L^k)
O=K-N
if d<=O{l=d
}else{l=O
}
if l<= -128{P=j
}else{P=l
}
Q=int32(*_u8(a,uint32(g)))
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
if Z<= -128{n=j
}else{n=Z
}
if 127<=n{aa=d
}else{aa=n
}
e=(0-base.B2i32(uint32(x^y-y)<=uint32(s))&base.B2i32(uint32(z^A-A)<=uint32(s))&base.B2i32(uint32((B^C-C)<<(uint(D)%32)+int32(uint32(E^F-F)>>(uint(D)%32)))<=uint32(as)))&aa
if 123<=e{ab=123
}else{ab=e
}
ac=base.I32_extend8_s(ab+4)>>3
ad=I-ac
if 127<=ad{o=d
}else{o=ad
}
if o<= -128{ae=j
}else{ae=o
}
at=ae^128
*_u8(a,uint32(h))=uint8(at)
af=124
if af<=e{ag=af
}else{ag=e
}
ah=3
ai=Y+base.I32_extend8_s(ag+ah)>>(uint(ah)%32)
if 127<=ai{p=127
}else{p=ai
}
if p<= -128{aj= -128
}else{aj=p
}
au=aj^128
*_u8(a,uint32(g))=uint8(au)
ak=1
if W!=0{al=int32(uint32(ac+ak)>>(uint(ak)%32))
}else{al=0
}
am=base.I32_extend8_s(al)
an=N-am
if 127<=an{q=127
}else{q=an
}
if q<= -128{ao= -128
}else{ao=q
}
av=ao^128
*_u8(a,uint32(i))=uint8(av)
ap=127
aq=am+K
if ap<=aq{r=ap
}else{r=aq
}
if r<= -128{ar= -128
}else{ar=r
}
aw=ar^128
*_u8(a,uint32(f))=uint8(aw)
b=b+1
continue
}
break
break
}
return
}
func Fn26950(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,k,l,c,n,d,e,h,i,b,j int32
f= *_i32(a,uint32(l1))
if f==0{goto c
}
g= *_i32(a,uint32(l0)+uint32(_consts[159]))
if g==0{goto d
}
k= *_i32(a,uint32(g)+16)
l= *_i32(a,uint32(k))
c= *_i32(a,uint32(l)+uint32(_consts[160]))
n=int32(*_u8(a,uint32(c)+76))
d= *_i32(a,uint32(c)+100)
e= *_i32(a,uint32(c)+96)
if d|e==0{b=262
goto a
}
if e!=1{goto b
}
if d!=0{goto b
}
b=261
a:if n!=0{goto e
}
j=b
f: *_i32(a,uint32(f))=j
return 0
c:return 8
d:return 1
b:if d==1{goto g
}
h=0
h:if e==1{goto i
}
i=0
j:b=i
goto a
g:h=258
goto h
i:i=h
goto j
e:j=b|2048
goto f
}
func Fn26975(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,e,k,f,g,h,i,l,j,b,c int32
d= -1
if l3<<1<l1{goto a
}
if l4<<1<l2{goto a
}
if l1<<4<l3{goto a
}
if l2<<4<l4{b= -1
c=d
goto b
}
e=2
k=base.I32_div_s(l4,e)
f=14
g=base.I32_div_s(k+l2<<(uint(f)%32),l4)
h=8
i=4
*_i32(a,uint32(l0)+12)=(g+h)>>(uint(i)%32)
l=base.I32_div_s(l3,e)
j=base.I32_div_s(l+l1<<(uint(f)%32),l3)
*_i32(a,uint32(l0)+8)=(j+h)>>(uint(i)%32)
b=g
c=j
b: *_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
return
a:b= -1
c=d
goto b
}
func Fn26989(m*base.Module,l0 int32){a:=m.M
var d,b,e,f,j,g,c,h,i,k int32
d=int32(*_i16(a,uint32(l0)))
b=base.I32_rem_s(d,int32(8))
if b==0{}else{e=d-b
*_u16(a,uint32(l0))=uint16(e)
if 65526<uint32((b-5)&65535){}else{if 0<b{f=8
}else{f= -8
}
j=e+f
*_u16(a,uint32(l0))=uint16(j)
}
}
g=int32(*_i16(a,uint32(l0)+2))
c=base.I32_rem_s(g,int32(8))
if c==0{}else{h=g-c
*_u16(a,uint32(l0)+2)=uint16(h)
if 65526<uint32((c-5)&65535){}else{if 0<c{i=8
}else{i= -8
}
k=h+i
*_u16(a,uint32(l0)+2)=uint16(k)
}
}
return
}
func Fn27169(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,j,N,s,t,b,k,c,u,v,O,P,w,x,l int32
var d,y,z,Q,A,B,e,n,f,C,D,R,S,o,E,g int32
var F,G,T,H,I,h,p,i,J,K,U,V,L int32
q=l0+21018
r=8
j=Fn27039(m,l1+r,q,r)
a=m.M
N=int32(*_u8(a,uint32(l1)+32))
if N!=0{s=int32(*_u16(a,uint32(l0)+uint32(_consts[161])))
t=int32(uint32(s)>>4)+5
b=q
k=0
for{c=int32(*_u16(a,uint32(b)))
if k<base.I32_extend8_s(j){u=c+(32768-c)>>(uint(t)%32)
}else{u=c-int32(uint32(c)>>(uint(t)%32))
}
*_u16(a,uint32(b))=uint16(u)
v=k+1
if 7!=v{b=b+2
k=v
continue
}
break
break
}
O=int32(*_u16(a,uint32(l0)+uint32(_consts[161])))
P=O+base.B2i32(uint32(s)<32)
*_u16(a,uint32(l0)+uint32(_consts[161]))=uint16(P)
}else{}
w=base.I32_extend8_s(j)
x=w+1
l=x*11>>5
if l!=0{d=l0+w*34
y=d+20968
z=Fn27039(m,l1+8,y,16)
a=m.M
Q=int32(*_u8(a,uint32(l1)+32))
if Q!=0{A=int32(*_u16(a,uint32(d)+uint32(_consts[162])))
B=int32(uint32(A)>>4)+5
e=y
n=0
for{f=int32(*_u16(a,uint32(e)))
if n<base.I32_extend8_s(z){C=f+(32768-f)>>(uint(B)%32)
}else{C=f-int32(uint32(f)>>(uint(B)%32))
}
*_u16(a,uint32(e))=uint16(C)
D=n+1
if 15!=D{e=e+2
n=D
continue
}
break
break
}
R=int32(*_u16(a,uint32(d)+uint32(_consts[162])))
S=R+base.B2i32(uint32(A)<32)
*_u16(a,uint32(d)+uint32(_consts[162]))=uint16(S)
}else{}
o=z<<4
}else{o=0
}
E=l*-3+x
if E!=0{g=l0+E*102+l*34
F=g+20934
G=Fn27039(m,l1+8,F,16)
a=m.M
T=int32(*_u8(a,uint32(l1)+32))
if T!=0{H=int32(*_u16(a,uint32(g)+uint32(_consts[163])))
I=int32(uint32(H)>>4)+5
h=F
p=0
for{i=int32(*_u16(a,uint32(h)))
if p<base.I32_extend8_s(G){J=i+(32768-i)>>(uint(I)%32)
}else{J=i-int32(uint32(i)>>(uint(I)%32))
}
*_u16(a,uint32(h))=uint16(J)
K=p+1
if 15!=K{h=h+2
p=K
continue
}
break
break
}
U=int32(*_u16(a,uint32(g)+uint32(_consts[163])))
V=U+base.B2i32(uint32(H)<32)
*_u16(a,uint32(g)+uint32(_consts[163]))=uint16(V)
}else{}
L=G+o
}else{L=o
}
*_u8(a,uint32(l2))=uint8(j)
return L&255
}
func Fn27175(m*base.Module,l0 int32)int32{d:=m.M
var b,c,f,a,g,h,e int32
b=int32(*(*int8)(unsafe.Add(d,uint32(l0))))
c=int32(*(*int8)(unsafe.Add(d,uint32(l0)+1)))
if c<=0{e=b
goto a
}
f=5
if base.B2i32(b<f)&base.B2i32(uint32(f)<=uint32(c))!=0{goto b
}
a=0
d:if a==9{goto b
}
g=int32(*(*uint8)(unsafe.Add(d,uint32(a)+uint32(_consts[164]))))
if g==b&255{goto e
}
c:a=a+1
goto d
a:return base.I32_extend8_s(e)
b:e=c<<2+b-13
goto a
f:e=a+20
goto a
e:h=int32(*(*uint8)(unsafe.Add(d,uint32(a)+uint32(_consts[165]))))
if h==c&255{goto f
}
goto c
goto c
}
func Fn27252(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ai,d,n,o,c,b,y,z,A,B,C,D,E,F,G,H int32
var I,p,J,aj,ak,al,e,K,L,N,am,an,O,P,Q,ao int32
var R,q,S,h,ap,aq,i,j,r,T,U,V,W,X,ar,f int32
var Y,Z,k,aa,as,at,s,t,u,au,av,ab,ac,aw,ax,g int32
var ad,ae,l,af,ay,az,v,w,x,aA,ag,aB,aC,ah int32
var aD,aE,aF,aG int64
ai=m.G0
d=ai-160
m.G0=d
n= *_i32(a,uint32(l1))
if n!=0{o=8
c=n+o
b=d+12
y= *_i32(a,uint32(c)+64)
*_i32(a,uint32(b)+40)=y
z= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b)+44)=z
A= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b)+48)=A
B= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+16)=B
C= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+24)=C
aD= *_i64(a,uint32(c)+48)
D= *_i32(a,uint32(c)+28)
*_i32(a,uint32(b))=D
E= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+8)=E
F= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+4)=int32(uint32(D+F)>>(uint(F)%32))
G= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+12)=int32(uint32(E+G)>>(uint(G)%32))
H= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+20)=int32(uint32(B+H)>>(uint(H)%32))
*_i64(a,uint32(b)+128)=aD
I= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+28)=int32(uint32(C+I)>>(uint(I)%32))
p= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+32)=p
J= *_i32(a,uint32(c)+80)
*_i32(a,uint32(b)+36)=J
aj= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+104)=aj
aE= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+108)=aE
aF= *_i64(a,uint32(c)+20)
*_i64(a,uint32(b)+120)=aF
ak= *_i32(a,uint32(c)+16)
*_u8(a,uint32(b)+116)=uint8(ak)
al=int32(*_u8(a,uint32(c)+1))
if al&o==0{L=p
N=0
}else{e=1
*_i32(a,uint32(b)+48)=int32(uint32(A)>>(uint(e)%32))
*_i32(a,uint32(b)+44)=int32(uint32(z)>>(uint(e)%32))
*_i32(a,uint32(b)+40)=int32(uint32(y)>>(uint(e)%32))
*_i32(a,uint32(b)+36)=J>>(uint(e)%32)
K=p>>(uint(e)%32)
*_i32(a,uint32(b)+32)=K
L=K
N=o
}
*_i32(a,uint32(b)+140)=N
aG= *_i64(a,uint32(c)+56)
*_i64(a,uint32(b)+92)=aG
am= *_i32(a,uint32(c)+120)
*_i32(a,uint32(b)+144)=am
an= *_i32(a,uint32(c)+28)
O=base.I32_div_s(L-(an+31)&-32,int32(2))
P=0
if P<O{Q=O
}else{Q=P
}
*_i32(a,uint32(b)+84)=Q
ao= *_i32(a,uint32(l0)+2824)
R= *_i32(a,uint32(ao)+228)
q=d+12
S= *_i32(a,uint32(n))
if 7<uint32(S){}else{h= *_i32(a,uint32(R+S<<2)+uint32(_consts[166]))
if h==0{}else{ap= *_i32(a,uint32(R)+uint32(_consts[167]))
aq=int32(*_u8(a,uint32(ap)+77))
if aq!=0{i=1
}else{i=3
}
j=0
if j<i{r=i
}else{r=j
}
T=h+1260
U=d+44
V=d+20
W=h+1268
X=d+52
ar=int32(*_u8(a,uint32(q)+140))
if ar&8!=0{f=j
for{if f==r{break
}
Y=0
Z=2
k=base.B2i32(f!=Y)<<(uint(Z)%32)
aa=f<<(uint(Z)%32)
as= *_i32(a,uint32(W+aa))
at= *_i32(a,uint32(aa+X))
s=as
t=at
u=Y
for{au= *_i32(a,uint32(k+V))
if au<=u{break
}
av= *_i32(a,uint32(q+k))
ab=av<<1
if ab!=0{ac=1
base.MemoryCopy(m,s<<(uint(ac)%32),t<<(uint(ac)%32),ab)
}else{}
aw= *_i32(a,uint32(T+k))
ax= *_i32(a,uint32(k+U))
s=s+aw
t=t+ax
u=u+1
continue
break
}
f=f+1
continue
break
}
}else{g=j
for{if g==r{break
}
ad=0
ae=2
l=base.B2i32(g!=ad)<<(uint(ae)%32)
af=g<<(uint(ae)%32)
ay= *_i32(a,uint32(W+af))
az= *_i32(a,uint32(af+X))
v=ay
w=az
x=ad
for{aA= *_i32(a,uint32(l+V))
if aA<=x{break
}
ag= *_i32(a,uint32(q+l))
if ag!=0{base.MemoryCopy(m,v,w,ag)
}else{}
aB= *_i32(a,uint32(T+l))
aC= *_i32(a,uint32(l+U))
v=v+aB
w=w+aC
x=x+1
continue
break
}
g=g+1
continue
break
}
}
Fn26132(m,h+1228,i)
a=m.M
}
}
ah=0
}else{ah=8
}
m.G0=d+160
return ah
}
func Fn27575(m*base.Module,l0 int32,l1 int32)int32{k:=m.M
var a,i,f,g,d,b,e,c,j,h int32
_=i
a=base.I32_div_s(l1<<16,l0)
if a< -72302{goto c
}
if a< -3193{goto d
}
i=base.B2i32(a<59426)
if a<59426{goto e
}
f=31
f:if a<59426{goto g
}
g=24
h:d=f
b=g
a:e=b<<2+25355616
c=b
i:if uint32(d)<uint32(c){goto j
}
j= *(*int32)(unsafe.Add(k,uint32(e)))
if a<=j{h=c
goto b
}
e=e+4
c=c+1
goto i
c:d=7
b=0
goto a
d:d=15
b=8
goto a
e:f=23
goto f
g:g=16
goto h
k:return h
b:goto k
j:h=31
goto b
}
func Fn27578(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,d,g,h,i,b,e,c,j,k,l,n int32
f=1
d=l0+l2<<(uint(f)%32)
g=int32(*_u16(a,uint32(d)))
h=4
i=int32(uint32(g)>>(uint(h)%32))+base.B2i32(3<uint32(l2))+h
b=l0
e=0
for{c=int32(*_u16(a,uint32(b)))
if e<l1{j=c+(32768-c)>>(uint(i)%32)
}else{j=c-int32(uint32(c)>>(uint(i)%32))
}
*_u16(a,uint32(b))=uint16(j)
k=e+1
if l2-f!=k{b=b+2
e=k
continue
}
break
break
}
l=int32(*_u16(a,uint32(d)))
n=l+base.B2i32(uint32(g)<32)
*_u16(a,uint32(d))=uint16(n)
return
}
func Fn27588(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){h:=m.M
var i,j,c,d,e,f,a,g,k,l,b,n int32
i=1
j=l3<<(uint(i)%32)
c=l0
d=l1
e=0
for{if l2==e{break
}
f=l4|l4>>31+i
a=c
g=d
for{if f!=0{k=int32(*(*uint16)(unsafe.Add(h,uint32(g))))
l=int32(*(*uint16)(unsafe.Add(h,uint32(a))))
b=2
n=int32(uint32(k+(l*3+b))>>(uint(b)%32))
*(*uint16)(unsafe.Add(h,uint32(a)))=uint16(n)
f=f-1
a=a+b
g=g+b
continue
}
break
break
}
c=c+j
d=d+j
e=e+1
continue
break
}
return
}
func Fn27638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){b:=m.M
var d,g,e,f,a,c,h,i,j,k,l int32
d=1
g=l0
e=l1
f=0
for{if base.B2i32(l4==f)==0{a=g
c=0
for{if base.B2i32(c==l5)==0{h=int32(*(*uint16)(unsafe.Add(b,uint32(a))))
i=int32(*(*uint8)(unsafe.Add(b,uint32(l6))))
j=int32(*(*uint16)(unsafe.Add(b,uint32(a+l3<<(uint(d)%32)))))
k=int32(*(*uint8)(unsafe.Add(b,uint32(l6)+1)))
l=int32(uint32(h*i+j*k- -64)>>7)
*(*uint8)(unsafe.Add(b,uint32(e+c)))=uint8(l)
a=a+2
c=c+1
continue
}
break
break
}
g=a+(l2<<(uint(d)%32)-l5<<(uint(d)%32))
e=e+l5
f=f+1
continue
}
break
break
}
return
}
func Fn27649(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,v,w,x,j,k,f,g,F,G,H,y,I,J,l int32
var z,A,B,n,o,d,h,K,L,N,O,P,e,p,q,r int32
var s,c,Q,R,t,S,u,T,C,i,U int32
var D int64
E=m.G0
b=E-16512
m.G0=b
v=l2<<1
w=128
x=l0
j=b- -8192
k=0
for{if base.B2i32(k==65)==0{f=x
g=0
for{if base.B2i32(g==w)==0{F=int32(*_u8(a,uint32(v)+uint32(_consts[168])))
G=int32(*_u8(a,uint32(f)))
H=int32(*_u8(a,uint32(v)+uint32(_consts[169])))
y=f+1
I=int32(*_u8(a,uint32(y)))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(j+g))=uint16(J)
f=y
g=g+2
continue
}
break
break
}
x=f+(l1-64)
j=j+w
k=k+1
continue
}
break
break
}
l=64
z=l3<<1
A=0
B=b- -8192
n=b+4096
o=A
for{if base.B2i32(l==o)==0{d=B
h=0
for{if base.B2i32(h==l)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(d+128)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u8(a,uint32(n+h))=uint8(P)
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
e=64
p=b
q=l7
r=b+4096
s=0
for{if base.B2i32(s==e)==0{c=0
for{if base.B2i32(c==e)==0{Q=int32(*_u8(a,uint32(q+c)))
R=int32(*_u8(a,uint32(c+r)))
t=1
S=int32(uint32(Q+R+t)>>(uint(t)%32))
*_u8(a,uint32(p+c))=uint8(S)
c=c+t
continue
}
break
break
}
p=p+e
q=q+e
r=r+e
s=s+1
continue
}
break
break
}
u=64
T=m.G0
C=16
i=T-C
m.G0=i
Fn27634(m,b,u,l4,l5,u,u,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+C
m.G0=b+16512
return U-base.I32_wrap_i64(int64(uint64(D*D)>>12))
}
func Fn27652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,t,u,v,j,k,e,f,F,G,H,w,I,J,x int32
var y,z,A,l,n,d,g,K,L,N,O,P,h,o,p,q int32
var r,c,Q,R,s,S,B,T,C,i,U int32
var D int64
E=m.G0
b=E-8320
m.G0=b
t=l2<<1
u=128
v=l0
j=b+4096
k=0
for{if base.B2i32(k==33)==0{e=v
f=0
for{if base.B2i32(f==u)==0{F=int32(*_u8(a,uint32(t)+uint32(_consts[168])))
G=int32(*_u8(a,uint32(e)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[169])))
w=e+1
I=int32(*_u8(a,uint32(w)))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(j+f))=uint16(J)
e=w
f=f+2
continue
}
break
break
}
v=e+(l1-64)
j=j+u
k=k+1
continue
}
break
break
}
x=64
y=l3<<1
z=0
A=b+4096
l=b+2048
n=z
for{if base.B2i32(32==n)==0{d=A
g=0
for{if base.B2i32(g==x)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(y)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(d+128)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[169])))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u8(a,uint32(l+g))=uint8(P)
d=d+2
g=g+1
continue
}
break
break
}
A=d+z
l=l+x
n=n+1
continue
}
break
break
}
h=64
o=b
p=l7
q=b+2048
r=0
for{if base.B2i32(r==32)==0{c=0
for{if base.B2i32(c==h)==0{Q=int32(*_u8(a,uint32(p+c)))
R=int32(*_u8(a,uint32(c+q)))
s=1
S=int32(uint32(Q+R+s)>>(uint(s)%32))
*_u8(a,uint32(o+c))=uint8(S)
c=c+s
continue
}
break
break
}
o=o+h
p=p+h
q=q+h
r=r+1
continue
}
break
break
}
B=64
T=m.G0
C=16
i=T-C
m.G0=i
Fn27634(m,b,B,l4,l5,B,32,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+C
m.G0=b+8320
return U-base.I32_wrap_i64(int64(uint64(D*D)>>11))
}
func Fn27703(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,u,v,w,j,k,e,f,F,G,H,x,I,J,y int32
var z,A,B,l,n,d,g,K,L,N,O,P,h,o,p,q int32
var r,c,Q,R,s,S,C,T,t,i,U int32
var D int64
E=m.G0
b=E-4224
m.G0=b
u=l2<<1
v=128
w=l0
j=b+2048
k=0
for{if base.B2i32(k==17)==0{e=w
f=0
for{if base.B2i32(f==v)==0{F=int32(*_u8(a,uint32(u)+uint32(_consts[168])))
G=int32(*_u8(a,uint32(e)))
H=int32(*_u8(a,uint32(u)+uint32(_consts[169])))
x=e+1
I=int32(*_u8(a,uint32(x)))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(j+f))=uint16(J)
e=x
f=f+2
continue
}
break
break
}
w=e+(l1-64)
j=j+v
k=k+1
continue
}
break
break
}
y=64
z=l3<<1
A=0
B=b+2048
l=b+1024
n=A
for{if base.B2i32(16==n)==0{d=B
g=0
for{if base.B2i32(g==y)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(d+128)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u8(a,uint32(l+g))=uint8(P)
d=d+2
g=g+1
continue
}
break
break
}
B=d+A
l=l+y
n=n+1
continue
}
break
break
}
h=64
o=b
p=l7
q=b+1024
r=0
for{if base.B2i32(r==16)==0{c=0
for{if base.B2i32(c==h)==0{Q=int32(*_u8(a,uint32(p+c)))
R=int32(*_u8(a,uint32(c+q)))
s=1
S=int32(uint32(Q+R+s)>>(uint(s)%32))
*_u8(a,uint32(o+c))=uint8(S)
c=c+s
continue
}
break
break
}
o=o+h
p=p+h
q=q+h
r=r+1
continue
}
break
break
}
C=64
T=m.G0
t=16
i=T-t
m.G0=i
Fn27634(m,b,C,l4,l5,C,t,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+t
m.G0=b+4224
return U-base.I32_wrap_i64(int64(uint64(D*D)>>10))
}
func Fn27767(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var I,b,i,z,A,f,j,k,c,l,J,K,L,N,O,n int32
var B,C,g,o,p,d,q,P,Q,R,S,T,D,E,r,s int32
var t,u,v,w,e,x,U,V,y,W,F,X,G,h,Y int32
var H int64
I=m.G0
b=I-12352
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=64
f=l0<<(uint(i)%32)
j=b- -8192
k=0
for{if 65!=k{c=0
l=32
for{if l!=0{J=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
K=int32(*_u16(a,uint32(f+c)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
n=64
B=l3<<1
C=0
g=b- -8192
o=b+4096
p=C
for{if base.B2i32(n==p)==0{d=0
q=32
for{if q!=0{P=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
Q=int32(*_u16(a,uint32(g+d)))
R=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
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
s=64
t=int32(uint32(b+4096)>>(uint(D)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=E<<(uint(r)%32)
w=0
for{if base.B2i32(w==64)==0{e=0
x=32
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
F=32
X=m.G0
G=16
h=X-G
m.G0=h
Fn27713(m,E,F,l4,l5,F,64,l6,h+12)
a=m.M
H=int64(*_i32(a,uint32(h)+12))
Y= *_i32(a,uint32(l6))
m.G0=h+G
m.G0=b+12352
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>11))
}
func Fn27768(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,n int32
var B,C,g,o,p,d,q,R,S,T,U,V,D,E,r,s int32
var t,u,v,w,e,x,W,X,y,Y,F,Z,G,h,H int32
var I,aa,J int64
K=m.G0
b=K-12352
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=64
f=l0<<(uint(i)%32)
j=b- -8192
k=0
for{if 65!=k{c=0
l=32
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
n=64
B=l3<<1
C=0
g=b- -8192
o=b+4096
p=C
for{if base.B2i32(n==p)==0{d=0
q=32
for{if q!=0{R=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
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
s=64
t=int32(uint32(b+4096)>>(uint(D)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=E<<(uint(r)%32)
w=0
for{if base.B2i32(w==64)==0{e=0
x=32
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
F=32
Z=m.G0
G=16
h=Z-G
m.G0=h
Fn27715(m,E,F,l4,l5,F,64,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+G
J=aa-int64(uint64(I*I)>>11)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+12352
return H
}
func Fn27769(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,n int32
var B,C,g,o,p,d,q,R,S,T,U,V,D,E,r,s int32
var t,u,v,w,e,x,W,X,y,Y,F,Z,G,h,H int32
var I,aa,J int64
K=m.G0
b=K-12352
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=64
f=l0<<(uint(i)%32)
j=b- -8192
k=0
for{if 65!=k{c=0
l=32
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
n=64
B=l3<<1
C=0
g=b- -8192
o=b+4096
p=C
for{if base.B2i32(n==p)==0{d=0
q=32
for{if q!=0{R=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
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
s=64
t=int32(uint32(b+4096)>>(uint(D)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=E<<(uint(r)%32)
w=0
for{if base.B2i32(w==64)==0{e=0
x=32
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
F=32
Z=m.G0
G=16
h=Z-G
m.G0=h
Fn27717(m,E,F,l4,l5,F,64,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+G
J=aa-int64(uint64(I*I)>>11)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+12352
return H
}
func Fn27776(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,B int32
var C,D,E,g,n,o,d,p,R,S,T,U,V,F,G,H int32
var q,r,s,t,u,v,e,w,W,X,x,Y,y,Z,I,h int32
var aa int32
var J int64
K=m.G0
b=K-6208
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=64
f=l0<<(uint(i)%32)
j=b+4096
k=0
for{if 33!=k{c=0
l=32
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=32
C=l3<<1
D=0
E=64
g=b+4096
n=b+2048
o=D
for{if base.B2i32(B==o)==0{d=0
p=B
for{if p!=0{R=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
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
H=32
q=1
r=64
s=int32(uint32(b+2048)>>(uint(F)%32))<<(uint(q)%32)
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
y=32
Z=m.G0
I=16
h=Z-I
m.G0=h
Fn27713(m,G,y,l4,l5,y,y,l6,h+12)
a=m.M
J=int64(*_i32(a,uint32(h)+12))
aa= *_i32(a,uint32(l6))
m.G0=h+I
m.G0=b+6208
return aa-base.I32_wrap_i64(int64(uint64(J*J)>>10))
}
func Fn27777(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var N,b,i,z,A,f,j,k,c,l,O,P,Q,R,S,B int32
var C,D,E,g,n,o,d,p,T,U,V,W,X,F,G,H int32
var q,r,s,t,u,v,e,w,Y,Z,x,aa,y,ab,I,h int32
var J int32
var K,ac,L int64
N=m.G0
b=N-6208
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=64
f=l0<<(uint(i)%32)
j=b+4096
k=0
for{if 33!=k{c=0
l=32
for{if l!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=32
C=l3<<1
D=0
E=64
g=b+4096
n=b+2048
o=D
for{if base.B2i32(B==o)==0{d=0
p=B
for{if p!=0{T=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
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
H=32
q=1
r=64
s=int32(uint32(b+2048)>>(uint(F)%32))<<(uint(q)%32)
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
y=32
ab=m.G0
I=16
h=ab-I
m.G0=h
Fn27715(m,G,y,l4,l5,y,y,l6,h+12)
a=m.M
K=int64(*_i32(a,uint32(h)+12))
ac=int64(*_u32(a,uint32(l6)))
m.G0=h+I
L=ac-int64(uint64(K*K)>>10)
if 0<=L{J=base.I32_wrap_i64(L)
}else{J=0
}
m.G0=b+6208
return J
}
func Fn27778(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var N,b,i,z,A,f,j,k,c,l,O,P,Q,R,S,B int32
var C,D,E,g,n,o,d,p,T,U,V,W,X,F,G,H int32
var q,r,s,t,u,v,e,w,Y,Z,x,aa,y,ab,I,h int32
var J int32
var K,ac,L int64
N=m.G0
b=N-6208
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=64
f=l0<<(uint(i)%32)
j=b+4096
k=0
for{if 33!=k{c=0
l=32
for{if l!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=32
C=l3<<1
D=0
E=64
g=b+4096
n=b+2048
o=D
for{if base.B2i32(B==o)==0{d=0
p=B
for{if p!=0{T=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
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
H=32
q=1
r=64
s=int32(uint32(b+2048)>>(uint(F)%32))<<(uint(q)%32)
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
y=32
ab=m.G0
I=16
h=ab-I
m.G0=h
Fn27717(m,G,y,l4,l5,y,y,l6,h+12)
a=m.M
K=int64(*_i32(a,uint32(h)+12))
ac=int64(*_u32(a,uint32(l6)))
m.G0=h+I
L=ac-int64(uint64(K*K)>>10)
if 0<=L{J=base.I32_wrap_i64(L)
}else{J=0
}
m.G0=b+6208
return J
}
func Fn27785(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var I,b,i,z,A,f,j,k,c,l,J,K,L,N,O,B int32
var C,D,g,n,o,d,p,P,Q,R,S,T,E,F,q,r int32
var s,t,u,v,e,w,U,V,x,W,G,X,y,h,Y int32
var H int64
I=m.G0
b=I-3136
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=64
f=l0<<(uint(i)%32)
j=b+2048
k=0
for{if 17!=k{c=0
l=32
for{if l!=0{J=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
K=int32(*_u16(a,uint32(f+c)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=l3<<1
C=0
D=64
g=b+2048
n=b+1024
o=C
for{if base.B2i32(16==o)==0{d=0
p=32
for{if p!=0{P=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
Q=int32(*_u16(a,uint32(g+d)))
R=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
S=int32(*_u16(a,uint32(d+(g+D))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(n+d))=uint16(T)
d=d+2
p=p-1
continue
}
break
break
}
g=g+C+d
n=n+D
o=o+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
q=1
r=64
s=int32(uint32(b+1024)>>(uint(E)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=F<<(uint(q)%32)
v=0
for{if base.B2i32(v==16)==0{e=0
w=32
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
G=32
X=m.G0
y=16
h=X-y
m.G0=h
Fn27713(m,F,G,l4,l5,G,y,l6,h+12)
a=m.M
H=int64(*_i32(a,uint32(h)+12))
Y= *_i32(a,uint32(l6))
m.G0=h+y
m.G0=b+3136
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>9))
}
func Fn27786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,B int32
var C,D,g,n,o,d,p,R,S,T,U,V,E,F,q,r int32
var s,t,u,v,e,w,W,X,x,Y,G,Z,y,h,H int32
var I,aa,J int64
K=m.G0
b=K-3136
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=64
f=l0<<(uint(i)%32)
j=b+2048
k=0
for{if 17!=k{c=0
l=32
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=l3<<1
C=0
D=64
g=b+2048
n=b+1024
o=C
for{if base.B2i32(16==o)==0{d=0
p=32
for{if p!=0{R=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
U=int32(*_u16(a,uint32(d+(g+D))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(n+d))=uint16(V)
d=d+2
p=p-1
continue
}
break
break
}
g=g+C+d
n=n+D
o=o+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
q=1
r=64
s=int32(uint32(b+1024)>>(uint(E)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=F<<(uint(q)%32)
v=0
for{if base.B2i32(v==16)==0{e=0
w=32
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
G=32
Z=m.G0
y=16
h=Z-y
m.G0=h
Fn27715(m,F,G,l4,l5,G,y,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+y
J=aa-int64(uint64(I*I)>>9)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+3136
return H
}
func Fn27787(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,B int32
var C,D,g,n,o,d,p,R,S,T,U,V,E,F,q,r int32
var s,t,u,v,e,w,W,X,x,Y,G,Z,y,h,H int32
var I,aa,J int64
K=m.G0
b=K-3136
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=64
f=l0<<(uint(i)%32)
j=b+2048
k=0
for{if 17!=k{c=0
l=32
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=l3<<1
C=0
D=64
g=b+2048
n=b+1024
o=C
for{if base.B2i32(16==o)==0{d=0
p=32
for{if p!=0{R=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
U=int32(*_u16(a,uint32(d+(g+D))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(n+d))=uint16(V)
d=d+2
p=p-1
continue
}
break
break
}
g=g+C+d
n=n+D
o=o+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
q=1
r=64
s=int32(uint32(b+1024)>>(uint(E)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=F<<(uint(q)%32)
v=0
for{if base.B2i32(v==16)==0{e=0
w=32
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
G=32
Z=m.G0
y=16
h=Z-y
m.G0=h
Fn27717(m,F,G,l4,l5,G,y,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+y
J=aa-int64(uint64(I*I)>>9)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+3136
return H
}
func Fn27794(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var H,b,j,A,B,f,k,l,c,n,I,J,K,L,N,o int32
var C,D,g,p,q,d,r,O,P,Q,R,S,E,F,s,t int32
var u,v,w,x,e,y,T,U,z,V,h,W,i,X int32
var G int64
H=m.G0
b=H-3104
m.G0=b
j=1
A=l2<<(uint(j)%32)
B=32
f=l0<<(uint(j)%32)
k=b+2048
l=0
for{if 33!=l{c=0
n=16
for{if n!=0{I=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
J=int32(*_u16(a,uint32(f+c)))
K=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
L=int32(*_u16(a,uint32(c+(f+2))))
N=int32(uint32(I*J+K*L- -64)>>7)
*_u16(a,uint32(k+c))=uint16(N)
c=c+2
n=n-1
continue
}
break
break
}
f=f+(l1<<(uint(j)%32)-B)+c
k=k+B
l=l+1
continue
}
break
break
}
o=32
C=l3<<1
D=0
g=b+2048
p=b+1024
q=D
for{if base.B2i32(o==q)==0{d=0
r=16
for{if r!=0{O=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
P=int32(*_u16(a,uint32(g+d)))
Q=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
R=int32(*_u16(a,uint32(d+(g+o))))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u16(a,uint32(p+d))=uint16(S)
d=d+2
r=r-1
continue
}
break
break
}
g=g+D+d
p=p+o
q=q+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
s=1
t=32
u=int32(uint32(b+1024)>>(uint(E)%32))<<(uint(s)%32)
v=l7<<(uint(s)%32)
w=F<<(uint(s)%32)
x=0
for{if base.B2i32(x==32)==0{e=0
y=16
for{if y!=0{T=int32(*_u16(a,uint32(e+v)))
U=int32(*_u16(a,uint32(u+e)))
z=1
V=int32(uint32(T+U+z)>>(uint(z)%32))
*_u16(a,uint32(e+w))=uint16(V)
e=e+2
y=y-z
continue
}
break
break
}
u=u+t
v=v+t
w=w+t
x=x+1
continue
}
break
break
}
h=16
W=m.G0
i=W-h
m.G0=i
Fn27713(m,F,h,l4,l5,h,32,l6,i+12)
a=m.M
G=int64(*_i32(a,uint32(i)+12))
X= *_i32(a,uint32(l6))
m.G0=i+h
m.G0=b+3104
return X-base.I32_wrap_i64(int64(uint64(G*G)>>9))
}
func Fn27795(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var J,b,j,A,B,f,k,l,c,n,K,L,N,O,P,o int32
var C,D,g,p,q,d,r,Q,R,S,T,U,E,F,s,t int32
var u,v,w,x,e,y,V,W,z,X,h,Y,i,G int32
var H,Z,I int64
J=m.G0
b=J-3104
m.G0=b
j=1
A=l2<<(uint(j)%32)
B=32
f=l0<<(uint(j)%32)
k=b+2048
l=0
for{if 33!=l{c=0
n=16
for{if n!=0{K=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
L=int32(*_u16(a,uint32(f+c)))
N=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
O=int32(*_u16(a,uint32(c+(f+2))))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u16(a,uint32(k+c))=uint16(P)
c=c+2
n=n-1
continue
}
break
break
}
f=f+(l1<<(uint(j)%32)-B)+c
k=k+B
l=l+1
continue
}
break
break
}
o=32
C=l3<<1
D=0
g=b+2048
p=b+1024
q=D
for{if base.B2i32(o==q)==0{d=0
r=16
for{if r!=0{Q=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(g+d)))
S=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
T=int32(*_u16(a,uint32(d+(g+o))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(p+d))=uint16(U)
d=d+2
r=r-1
continue
}
break
break
}
g=g+D+d
p=p+o
q=q+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
s=1
t=32
u=int32(uint32(b+1024)>>(uint(E)%32))<<(uint(s)%32)
v=l7<<(uint(s)%32)
w=F<<(uint(s)%32)
x=0
for{if base.B2i32(x==32)==0{e=0
y=16
for{if y!=0{V=int32(*_u16(a,uint32(e+v)))
W=int32(*_u16(a,uint32(u+e)))
z=1
X=int32(uint32(V+W+z)>>(uint(z)%32))
*_u16(a,uint32(e+w))=uint16(X)
e=e+2
y=y-z
continue
}
break
break
}
u=u+t
v=v+t
w=w+t
x=x+1
continue
}
break
break
}
h=16
Y=m.G0
i=Y-h
m.G0=i
Fn27715(m,F,h,l4,l5,h,32,l6,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Z=int64(*_u32(a,uint32(l6)))
m.G0=i+h
I=Z-int64(uint64(H*H)>>9)
if 0<=I{G=base.I32_wrap_i64(I)
}else{G=0
}
m.G0=b+3104
return G
}
func Fn27796(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var J,b,j,A,B,f,k,l,c,n,K,L,N,O,P,o int32
var C,D,g,p,q,d,r,Q,R,S,T,U,E,F,s,t int32
var u,v,w,x,e,y,V,W,z,X,h,Y,i,G int32
var H,Z,I int64
J=m.G0
b=J-3104
m.G0=b
j=1
A=l2<<(uint(j)%32)
B=32
f=l0<<(uint(j)%32)
k=b+2048
l=0
for{if 33!=l{c=0
n=16
for{if n!=0{K=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
L=int32(*_u16(a,uint32(f+c)))
N=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
O=int32(*_u16(a,uint32(c+(f+2))))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u16(a,uint32(k+c))=uint16(P)
c=c+2
n=n-1
continue
}
break
break
}
f=f+(l1<<(uint(j)%32)-B)+c
k=k+B
l=l+1
continue
}
break
break
}
o=32
C=l3<<1
D=0
g=b+2048
p=b+1024
q=D
for{if base.B2i32(o==q)==0{d=0
r=16
for{if r!=0{Q=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(g+d)))
S=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
T=int32(*_u16(a,uint32(d+(g+o))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(p+d))=uint16(U)
d=d+2
r=r-1
continue
}
break
break
}
g=g+D+d
p=p+o
q=q+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
s=1
t=32
u=int32(uint32(b+1024)>>(uint(E)%32))<<(uint(s)%32)
v=l7<<(uint(s)%32)
w=F<<(uint(s)%32)
x=0
for{if base.B2i32(x==32)==0{e=0
y=16
for{if y!=0{V=int32(*_u16(a,uint32(e+v)))
W=int32(*_u16(a,uint32(u+e)))
z=1
X=int32(uint32(V+W+z)>>(uint(z)%32))
*_u16(a,uint32(e+w))=uint16(X)
e=e+2
y=y-z
continue
}
break
break
}
u=u+t
v=v+t
w=w+t
x=x+1
continue
}
break
break
}
h=16
Y=m.G0
i=Y-h
m.G0=i
Fn27717(m,F,h,l4,l5,h,32,l6,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Z=int64(*_u32(a,uint32(l6)))
m.G0=i+h
I=Z-int64(uint64(H*H)>>9)
if 0<=I{G=base.I32_wrap_i64(I)
}else{G=0
}
m.G0=b+3104
return G
}
func Fn27803(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var J,b,j,z,A,g,k,l,c,n,K,L,N,O,P,B int32
var C,D,E,h,o,p,d,q,Q,R,S,T,U,F,G,H int32
var r,s,t,u,v,w,e,x,V,W,y,X,f,Y,i,Z int32
var I int64
J=m.G0
b=J-1568
m.G0=b
j=1
z=l2<<(uint(j)%32)
A=32
g=l0<<(uint(j)%32)
k=b+1024
l=0
for{if 17!=l{c=0
n=16
for{if n!=0{K=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
L=int32(*_u16(a,uint32(g+c)))
N=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
O=int32(*_u16(a,uint32(c+(g+2))))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u16(a,uint32(k+c))=uint16(P)
c=c+2
n=n-1
continue
}
break
break
}
g=g+(l1<<(uint(j)%32)-A)+c
k=k+A
l=l+1
continue
}
break
break
}
B=16
C=l3<<1
D=0
E=32
h=b+1024
o=b+512
p=D
for{if base.B2i32(B==p)==0{d=0
q=B
for{if q!=0{Q=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(h+d)))
S=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
T=int32(*_u16(a,uint32(d+(h+E))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(o+d))=uint16(U)
d=d+2
q=q-1
continue
}
break
break
}
h=h+D+d
o=o+E
p=p+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=16
r=1
s=32
t=int32(uint32(b+512)>>(uint(F)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=G<<(uint(r)%32)
w=0
for{if base.B2i32(w==H)==0{e=0
x=H
for{if x!=0{V=int32(*_u16(a,uint32(e+u)))
W=int32(*_u16(a,uint32(t+e)))
y=1
X=int32(uint32(V+W+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(X)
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
f=16
Y=m.G0
i=Y-f
m.G0=i
Fn27713(m,G,f,l4,l5,f,f,l6,i+12)
a=m.M
I=int64(*_i32(a,uint32(i)+12))
Z= *_i32(a,uint32(l6))
m.G0=i+f
m.G0=b+1568
return Z-base.I32_wrap_i64(int64(uint64(I*I)>>8))
}
func Fn27804(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var L,b,j,z,A,g,k,l,c,n,N,O,P,Q,R,B int32
var C,D,E,h,o,p,d,q,S,T,U,V,W,F,G,H int32
var r,s,t,u,v,w,e,x,X,Y,y,Z,f,aa,i,I int32
var J,ab,K int64
L=m.G0
b=L-1568
m.G0=b
j=1
z=l2<<(uint(j)%32)
A=32
g=l0<<(uint(j)%32)
k=b+1024
l=0
for{if 17!=l{c=0
n=16
for{if n!=0{N=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
O=int32(*_u16(a,uint32(g+c)))
P=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
Q=int32(*_u16(a,uint32(c+(g+2))))
R=int32(uint32(N*O+P*Q- -64)>>7)
*_u16(a,uint32(k+c))=uint16(R)
c=c+2
n=n-1
continue
}
break
break
}
g=g+(l1<<(uint(j)%32)-A)+c
k=k+A
l=l+1
continue
}
break
break
}
B=16
C=l3<<1
D=0
E=32
h=b+1024
o=b+512
p=D
for{if base.B2i32(B==p)==0{d=0
q=B
for{if q!=0{S=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
T=int32(*_u16(a,uint32(h+d)))
U=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
V=int32(*_u16(a,uint32(d+(h+E))))
W=int32(uint32(S*T+U*V- -64)>>7)
*_u16(a,uint32(o+d))=uint16(W)
d=d+2
q=q-1
continue
}
break
break
}
h=h+D+d
o=o+E
p=p+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=16
r=1
s=32
t=int32(uint32(b+512)>>(uint(F)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=G<<(uint(r)%32)
w=0
for{if base.B2i32(w==H)==0{e=0
x=H
for{if x!=0{X=int32(*_u16(a,uint32(e+u)))
Y=int32(*_u16(a,uint32(t+e)))
y=1
Z=int32(uint32(X+Y+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(Z)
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
f=16
aa=m.G0
i=aa-f
m.G0=i
Fn27715(m,G,f,l4,l5,f,f,l6,i+12)
a=m.M
J=int64(*_i32(a,uint32(i)+12))
ab=int64(*_u32(a,uint32(l6)))
m.G0=i+f
K=ab-int64(uint64(J*J)>>8)
if 0<=K{I=base.I32_wrap_i64(K)
}else{I=0
}
m.G0=b+1568
return I
}
func Fn27805(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var L,b,j,z,A,g,k,l,c,n,N,O,P,Q,R,B int32
var C,D,E,h,o,p,d,q,S,T,U,V,W,F,G,H int32
var r,s,t,u,v,w,e,x,X,Y,y,Z,f,aa,i,I int32
var J,ab,K int64
L=m.G0
b=L-1568
m.G0=b
j=1
z=l2<<(uint(j)%32)
A=32
g=l0<<(uint(j)%32)
k=b+1024
l=0
for{if 17!=l{c=0
n=16
for{if n!=0{N=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
O=int32(*_u16(a,uint32(g+c)))
P=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
Q=int32(*_u16(a,uint32(c+(g+2))))
R=int32(uint32(N*O+P*Q- -64)>>7)
*_u16(a,uint32(k+c))=uint16(R)
c=c+2
n=n-1
continue
}
break
break
}
g=g+(l1<<(uint(j)%32)-A)+c
k=k+A
l=l+1
continue
}
break
break
}
B=16
C=l3<<1
D=0
E=32
h=b+1024
o=b+512
p=D
for{if base.B2i32(B==p)==0{d=0
q=B
for{if q!=0{S=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
T=int32(*_u16(a,uint32(h+d)))
U=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
V=int32(*_u16(a,uint32(d+(h+E))))
W=int32(uint32(S*T+U*V- -64)>>7)
*_u16(a,uint32(o+d))=uint16(W)
d=d+2
q=q-1
continue
}
break
break
}
h=h+D+d
o=o+E
p=p+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=16
r=1
s=32
t=int32(uint32(b+512)>>(uint(F)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=G<<(uint(r)%32)
w=0
for{if base.B2i32(w==H)==0{e=0
x=H
for{if x!=0{X=int32(*_u16(a,uint32(e+u)))
Y=int32(*_u16(a,uint32(t+e)))
y=1
Z=int32(uint32(X+Y+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(Z)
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
f=16
aa=m.G0
i=aa-f
m.G0=i
Fn27717(m,G,f,l4,l5,f,f,l6,i+12)
a=m.M
J=int64(*_i32(a,uint32(i)+12))
ab=int64(*_u32(a,uint32(l6)))
m.G0=i+f
K=ab-int64(uint64(J*J)>>8)
if 0<=K{I=base.I32_wrap_i64(K)
}else{I=0
}
m.G0=b+1568
return I
}
func Fn27812(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var H,b,j,z,A,f,k,l,c,n,I,J,K,L,N,B int32
var C,D,g,o,p,d,q,O,P,Q,R,S,E,F,r,s int32
var t,u,v,w,e,x,T,U,y,V,h,W,i,X int32
var G int64
H=m.G0
b=H-800
m.G0=b
j=1
z=l2<<(uint(j)%32)
A=32
f=l0<<(uint(j)%32)
k=b+512
l=0
for{if 9!=l{c=0
n=16
for{if n!=0{I=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
J=int32(*_u16(a,uint32(f+c)))
K=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
L=int32(*_u16(a,uint32(c+(f+2))))
N=int32(uint32(I*J+K*L- -64)>>7)
*_u16(a,uint32(k+c))=uint16(N)
c=c+2
n=n-1
continue
}
break
break
}
f=f+(l1<<(uint(j)%32)-A)+c
k=k+A
l=l+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+512
o=b+256
p=C
for{if base.B2i32(8==p)==0{d=0
q=16
for{if q!=0{O=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
P=int32(*_u16(a,uint32(g+d)))
Q=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
R=int32(*_u16(a,uint32(d+(g+D))))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u16(a,uint32(o+d))=uint16(S)
d=d+2
q=q-1
continue
}
break
break
}
g=g+C+d
o=o+D
p=p+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
r=1
s=32
t=int32(uint32(b+256)>>(uint(E)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=F<<(uint(r)%32)
w=0
for{if base.B2i32(w==8)==0{e=0
x=16
for{if x!=0{T=int32(*_u16(a,uint32(e+u)))
U=int32(*_u16(a,uint32(t+e)))
y=1
V=int32(uint32(T+U+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(V)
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
h=16
W=m.G0
i=W-h
m.G0=i
Fn27713(m,F,h,l4,l5,h,8,l6,i+12)
a=m.M
G=int64(*_i32(a,uint32(i)+12))
X= *_i32(a,uint32(l6))
m.G0=i+h
m.G0=b+800
return X-base.I32_wrap_i64(int64(uint64(G*G)>>7))
}
func Fn27813(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var J,b,j,z,A,f,k,l,c,n,K,L,N,O,P,B int32
var C,D,g,o,p,d,q,Q,R,S,T,U,E,F,r,s int32
var t,u,v,w,e,x,V,W,y,X,h,Y,i,G int32
var H,Z,I int64
J=m.G0
b=J-800
m.G0=b
j=1
z=l2<<(uint(j)%32)
A=32
f=l0<<(uint(j)%32)
k=b+512
l=0
for{if 9!=l{c=0
n=16
for{if n!=0{K=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
L=int32(*_u16(a,uint32(f+c)))
N=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
O=int32(*_u16(a,uint32(c+(f+2))))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u16(a,uint32(k+c))=uint16(P)
c=c+2
n=n-1
continue
}
break
break
}
f=f+(l1<<(uint(j)%32)-A)+c
k=k+A
l=l+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+512
o=b+256
p=C
for{if base.B2i32(8==p)==0{d=0
q=16
for{if q!=0{Q=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(g+d)))
S=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
T=int32(*_u16(a,uint32(d+(g+D))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(o+d))=uint16(U)
d=d+2
q=q-1
continue
}
break
break
}
g=g+C+d
o=o+D
p=p+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
r=1
s=32
t=int32(uint32(b+256)>>(uint(E)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=F<<(uint(r)%32)
w=0
for{if base.B2i32(w==8)==0{e=0
x=16
for{if x!=0{V=int32(*_u16(a,uint32(e+u)))
W=int32(*_u16(a,uint32(t+e)))
y=1
X=int32(uint32(V+W+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(X)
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
h=16
Y=m.G0
i=Y-h
m.G0=i
Fn27715(m,F,h,l4,l5,h,8,l6,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Z=int64(*_u32(a,uint32(l6)))
m.G0=i+h
I=Z-int64(uint64(H*H)>>7)
if 0<=I{G=base.I32_wrap_i64(I)
}else{G=0
}
m.G0=b+800
return G
}
func Fn27814(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var J,b,j,z,A,f,k,l,c,n,K,L,N,O,P,B int32
var C,D,g,o,p,d,q,Q,R,S,T,U,E,F,r,s int32
var t,u,v,w,e,x,V,W,y,X,h,Y,i,G int32
var H,Z,I int64
J=m.G0
b=J-800
m.G0=b
j=1
z=l2<<(uint(j)%32)
A=32
f=l0<<(uint(j)%32)
k=b+512
l=0
for{if 9!=l{c=0
n=16
for{if n!=0{K=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
L=int32(*_u16(a,uint32(f+c)))
N=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
O=int32(*_u16(a,uint32(c+(f+2))))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u16(a,uint32(k+c))=uint16(P)
c=c+2
n=n-1
continue
}
break
break
}
f=f+(l1<<(uint(j)%32)-A)+c
k=k+A
l=l+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+512
o=b+256
p=C
for{if base.B2i32(8==p)==0{d=0
q=16
for{if q!=0{Q=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(g+d)))
S=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
T=int32(*_u16(a,uint32(d+(g+D))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(o+d))=uint16(U)
d=d+2
q=q-1
continue
}
break
break
}
g=g+C+d
o=o+D
p=p+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
r=1
s=32
t=int32(uint32(b+256)>>(uint(E)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=F<<(uint(r)%32)
w=0
for{if base.B2i32(w==8)==0{e=0
x=16
for{if x!=0{V=int32(*_u16(a,uint32(e+u)))
W=int32(*_u16(a,uint32(t+e)))
y=1
X=int32(uint32(V+W+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(X)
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
h=16
Y=m.G0
i=Y-h
m.G0=i
Fn27717(m,F,h,l4,l5,h,8,l6,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Z=int64(*_u32(a,uint32(l6)))
m.G0=i+h
I=Z-int64(uint64(H*H)>>7)
if 0<=I{G=base.I32_wrap_i64(I)
}else{G=0
}
m.G0=b+800
return G
}
func Fn27821(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var I,b,i,A,B,f,j,k,c,l,J,K,L,N,O,n int32
var C,D,g,o,p,d,q,P,Q,R,S,T,E,F,r,s int32
var t,u,v,w,e,x,U,V,y,W,G,X,z,h,Y int32
var H int64
I=m.G0
b=I-784
m.G0=b
i=1
A=l2<<(uint(i)%32)
B=16
f=l0<<(uint(i)%32)
j=b+512
k=0
for{if 17!=k{c=0
l=8
for{if l!=0{J=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
K=int32(*_u16(a,uint32(f+c)))
L=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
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
f=f+(l1<<(uint(i)%32)-B)+c
j=j+B
k=k+1
continue
}
break
break
}
n=16
C=l3<<1
D=0
g=b+512
o=b+256
p=D
for{if base.B2i32(n==p)==0{d=0
q=8
for{if q!=0{P=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
Q=int32(*_u16(a,uint32(g+d)))
R=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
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
g=g+D+d
o=o+n
p=p+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
r=1
s=16
t=int32(uint32(b+256)>>(uint(E)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=F<<(uint(r)%32)
w=0
for{if base.B2i32(w==16)==0{e=0
x=8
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
G=8
X=m.G0
z=16
h=X-z
m.G0=h
Fn27713(m,F,G,l4,l5,G,z,l6,h+12)
a=m.M
H=int64(*_i32(a,uint32(h)+12))
Y= *_i32(a,uint32(l6))
m.G0=h+z
m.G0=b+784
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>7))
}
func Fn27822(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,A,B,f,j,k,c,l,L,N,O,P,Q,n int32
var C,D,g,o,p,d,q,R,S,T,U,V,E,F,r,s int32
var t,u,v,w,e,x,W,X,y,Y,G,Z,z,h,H int32
var I,aa,J int64
K=m.G0
b=K-784
m.G0=b
i=1
A=l2<<(uint(i)%32)
B=16
f=l0<<(uint(i)%32)
j=b+512
k=0
for{if 17!=k{c=0
l=8
for{if l!=0{L=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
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
f=f+(l1<<(uint(i)%32)-B)+c
j=j+B
k=k+1
continue
}
break
break
}
n=16
C=l3<<1
D=0
g=b+512
o=b+256
p=D
for{if base.B2i32(n==p)==0{d=0
q=8
for{if q!=0{R=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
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
g=g+D+d
o=o+n
p=p+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
r=1
s=16
t=int32(uint32(b+256)>>(uint(E)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=F<<(uint(r)%32)
w=0
for{if base.B2i32(w==16)==0{e=0
x=8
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
G=8
Z=m.G0
z=16
h=Z-z
m.G0=h
Fn27715(m,F,G,l4,l5,G,z,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+z
J=aa-int64(uint64(I*I)>>7)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+784
return H
}
func Fn27823(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,A,B,f,j,k,c,l,L,N,O,P,Q,n int32
var C,D,g,o,p,d,q,R,S,T,U,V,E,F,r,s int32
var t,u,v,w,e,x,W,X,y,Y,G,Z,z,h,H int32
var I,aa,J int64
K=m.G0
b=K-784
m.G0=b
i=1
A=l2<<(uint(i)%32)
B=16
f=l0<<(uint(i)%32)
j=b+512
k=0
for{if 17!=k{c=0
l=8
for{if l!=0{L=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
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
f=f+(l1<<(uint(i)%32)-B)+c
j=j+B
k=k+1
continue
}
break
break
}
n=16
C=l3<<1
D=0
g=b+512
o=b+256
p=D
for{if base.B2i32(n==p)==0{d=0
q=8
for{if q!=0{R=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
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
g=g+D+d
o=o+n
p=p+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
r=1
s=16
t=int32(uint32(b+256)>>(uint(E)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=F<<(uint(r)%32)
w=0
for{if base.B2i32(w==16)==0{e=0
x=8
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
G=8
Z=m.G0
z=16
h=Z-z
m.G0=h
Fn27717(m,F,G,l4,l5,G,z,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+z
J=aa-int64(uint64(I*I)>>7)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+784
return H
}
func Fn27830(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,B int32
var C,D,E,g,n,o,d,p,R,S,T,U,V,F,G,H int32
var q,r,s,t,u,v,e,w,W,X,x,Y,y,Z,I,h int32
var aa int32
var J int64
K=m.G0
b=K-400
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=16
f=l0<<(uint(i)%32)
j=b+256
k=0
for{if 9!=k{c=0
l=8
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=8
C=l3<<1
D=0
E=16
g=b+256
n=b+128
o=D
for{if base.B2i32(B==o)==0{d=0
p=B
for{if p!=0{R=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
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
H=8
q=1
r=16
s=int32(uint32(b+128)>>(uint(F)%32))<<(uint(q)%32)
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
y=8
Z=m.G0
I=16
h=Z-I
m.G0=h
Fn27713(m,G,y,l4,l5,y,y,l6,h+12)
a=m.M
J=int64(*_i32(a,uint32(h)+12))
aa= *_i32(a,uint32(l6))
m.G0=h+I
m.G0=b+400
return aa-base.I32_wrap_i64(int64(uint64(J*J)>>6))
}
func Fn27831(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var N,b,i,z,A,f,j,k,c,l,O,P,Q,R,S,B int32
var C,D,E,g,n,o,d,p,T,U,V,W,X,F,G,H int32
var q,r,s,t,u,v,e,w,Y,Z,x,aa,y,ab,I,h int32
var J int32
var K,ac,L int64
N=m.G0
b=N-400
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=16
f=l0<<(uint(i)%32)
j=b+256
k=0
for{if 9!=k{c=0
l=8
for{if l!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=8
C=l3<<1
D=0
E=16
g=b+256
n=b+128
o=D
for{if base.B2i32(B==o)==0{d=0
p=B
for{if p!=0{T=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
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
H=8
q=1
r=16
s=int32(uint32(b+128)>>(uint(F)%32))<<(uint(q)%32)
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
y=8
ab=m.G0
I=16
h=ab-I
m.G0=h
Fn27715(m,G,y,l4,l5,y,y,l6,h+12)
a=m.M
K=int64(*_i32(a,uint32(h)+12))
ac=int64(*_u32(a,uint32(l6)))
m.G0=h+I
L=ac-int64(uint64(K*K)>>6)
if 0<=L{J=base.I32_wrap_i64(L)
}else{J=0
}
m.G0=b+400
return J
}
func Fn27832(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var N,b,i,z,A,f,j,k,c,l,O,P,Q,R,S,B int32
var C,D,E,g,n,o,d,p,T,U,V,W,X,F,G,H int32
var q,r,s,t,u,v,e,w,Y,Z,x,aa,y,ab,I,h int32
var J int32
var K,ac,L int64
N=m.G0
b=N-400
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=16
f=l0<<(uint(i)%32)
j=b+256
k=0
for{if 9!=k{c=0
l=8
for{if l!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=8
C=l3<<1
D=0
E=16
g=b+256
n=b+128
o=D
for{if base.B2i32(B==o)==0{d=0
p=B
for{if p!=0{T=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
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
H=8
q=1
r=16
s=int32(uint32(b+128)>>(uint(F)%32))<<(uint(q)%32)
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
y=8
ab=m.G0
I=16
h=ab-I
m.G0=h
Fn27717(m,G,y,l4,l5,y,y,l6,h+12)
a=m.M
K=int64(*_i32(a,uint32(h)+12))
ac=int64(*_u32(a,uint32(l6)))
m.G0=h+I
L=ac-int64(uint64(K*K)>>6)
if 0<=L{J=base.I32_wrap_i64(L)
}else{J=0
}
m.G0=b+400
return J
}
func Fn27866(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var I,b,i,z,A,f,j,k,c,l,J,K,L,N,O,B int32
var C,D,g,n,o,d,p,P,Q,R,S,T,E,F,q,r int32
var s,t,u,v,e,w,U,V,x,W,G,X,y,h,Y int32
var H int64
I=m.G0
b=I-400
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=8
f=l0<<(uint(i)%32)
j=b+256
k=0
for{if 17!=k{c=0
l=4
for{if l!=0{J=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
K=int32(*_u16(a,uint32(f+c)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=l3<<1
C=0
D=8
g=b+256
n=b+128
o=C
for{if base.B2i32(16==o)==0{d=0
p=4
for{if p!=0{P=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
Q=int32(*_u16(a,uint32(g+d)))
R=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
S=int32(*_u16(a,uint32(d+(g+D))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(n+d))=uint16(T)
d=d+2
p=p-1
continue
}
break
break
}
g=g+C+d
n=n+D
o=o+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
q=1
r=8
s=int32(uint32(b+128)>>(uint(E)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=F<<(uint(q)%32)
v=0
for{if base.B2i32(v==16)==0{e=0
w=4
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
G=4
X=m.G0
y=16
h=X-y
m.G0=h
Fn27713(m,F,G,l4,l5,G,y,l6,h+12)
a=m.M
H=int64(*_i32(a,uint32(h)+12))
Y= *_i32(a,uint32(l6))
m.G0=h+y
m.G0=b+400
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>6))
}
func Fn27867(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,B int32
var C,D,g,n,o,d,p,R,S,T,U,V,E,F,q,r int32
var s,t,u,v,e,w,W,X,x,Y,G,Z,y,h,H int32
var I,aa,J int64
K=m.G0
b=K-400
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=8
f=l0<<(uint(i)%32)
j=b+256
k=0
for{if 17!=k{c=0
l=4
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=l3<<1
C=0
D=8
g=b+256
n=b+128
o=C
for{if base.B2i32(16==o)==0{d=0
p=4
for{if p!=0{R=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
U=int32(*_u16(a,uint32(d+(g+D))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(n+d))=uint16(V)
d=d+2
p=p-1
continue
}
break
break
}
g=g+C+d
n=n+D
o=o+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
q=1
r=8
s=int32(uint32(b+128)>>(uint(E)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=F<<(uint(q)%32)
v=0
for{if base.B2i32(v==16)==0{e=0
w=4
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
G=4
Z=m.G0
y=16
h=Z-y
m.G0=h
Fn27715(m,F,G,l4,l5,G,y,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+y
J=aa-int64(uint64(I*I)>>6)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+400
return H
}
func Fn27868(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,B int32
var C,D,g,n,o,d,p,R,S,T,U,V,E,F,q,r int32
var s,t,u,v,e,w,W,X,x,Y,G,Z,y,h,H int32
var I,aa,J int64
K=m.G0
b=K-400
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=8
f=l0<<(uint(i)%32)
j=b+256
k=0
for{if 17!=k{c=0
l=4
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=l3<<1
C=0
D=8
g=b+256
n=b+128
o=C
for{if base.B2i32(16==o)==0{d=0
p=4
for{if p!=0{R=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
U=int32(*_u16(a,uint32(d+(g+D))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(n+d))=uint16(V)
d=d+2
p=p-1
continue
}
break
break
}
g=g+C+d
n=n+D
o=o+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
q=1
r=8
s=int32(uint32(b+128)>>(uint(E)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=F<<(uint(q)%32)
v=0
for{if base.B2i32(v==16)==0{e=0
w=4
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
G=4
Z=m.G0
y=16
h=Z-y
m.G0=h
Fn27717(m,F,G,l4,l5,G,y,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+y
J=aa-int64(uint64(I*I)>>6)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+400
return H
}
func Fn27875(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var H,b,j,z,A,f,k,l,c,n,I,J,K,L,N,B int32
var C,D,g,o,p,d,q,O,P,Q,R,S,E,F,r,s int32
var t,u,v,w,e,x,T,U,y,V,h,W,i,X int32
var G int64
H=m.G0
b=H-416
m.G0=b
j=1
z=l2<<(uint(j)%32)
A=32
f=l0<<(uint(j)%32)
k=b+256
l=0
for{if 5!=l{c=0
n=16
for{if n!=0{I=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
J=int32(*_u16(a,uint32(f+c)))
K=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
L=int32(*_u16(a,uint32(c+(f+2))))
N=int32(uint32(I*J+K*L- -64)>>7)
*_u16(a,uint32(k+c))=uint16(N)
c=c+2
n=n-1
continue
}
break
break
}
f=f+(l1<<(uint(j)%32)-A)+c
k=k+A
l=l+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+256
o=b+128
p=C
for{if base.B2i32(4==p)==0{d=0
q=16
for{if q!=0{O=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
P=int32(*_u16(a,uint32(g+d)))
Q=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
R=int32(*_u16(a,uint32(d+(g+D))))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u16(a,uint32(o+d))=uint16(S)
d=d+2
q=q-1
continue
}
break
break
}
g=g+C+d
o=o+D
p=p+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
r=1
s=32
t=int32(uint32(b+128)>>(uint(E)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=F<<(uint(r)%32)
w=0
for{if base.B2i32(w==4)==0{e=0
x=16
for{if x!=0{T=int32(*_u16(a,uint32(e+u)))
U=int32(*_u16(a,uint32(t+e)))
y=1
V=int32(uint32(T+U+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(V)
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
h=16
W=m.G0
i=W-h
m.G0=i
Fn27713(m,F,h,l4,l5,h,4,l6,i+12)
a=m.M
G=int64(*_i32(a,uint32(i)+12))
X= *_i32(a,uint32(l6))
m.G0=i+h
m.G0=b+416
return X-base.I32_wrap_i64(int64(uint64(G*G)>>6))
}
func Fn27876(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var J,b,j,z,A,f,k,l,c,n,K,L,N,O,P,B int32
var C,D,g,o,p,d,q,Q,R,S,T,U,E,F,r,s int32
var t,u,v,w,e,x,V,W,y,X,h,Y,i,G int32
var H,Z,I int64
J=m.G0
b=J-416
m.G0=b
j=1
z=l2<<(uint(j)%32)
A=32
f=l0<<(uint(j)%32)
k=b+256
l=0
for{if 5!=l{c=0
n=16
for{if n!=0{K=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
L=int32(*_u16(a,uint32(f+c)))
N=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
O=int32(*_u16(a,uint32(c+(f+2))))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u16(a,uint32(k+c))=uint16(P)
c=c+2
n=n-1
continue
}
break
break
}
f=f+(l1<<(uint(j)%32)-A)+c
k=k+A
l=l+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+256
o=b+128
p=C
for{if base.B2i32(4==p)==0{d=0
q=16
for{if q!=0{Q=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(g+d)))
S=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
T=int32(*_u16(a,uint32(d+(g+D))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(o+d))=uint16(U)
d=d+2
q=q-1
continue
}
break
break
}
g=g+C+d
o=o+D
p=p+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
r=1
s=32
t=int32(uint32(b+128)>>(uint(E)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=F<<(uint(r)%32)
w=0
for{if base.B2i32(w==4)==0{e=0
x=16
for{if x!=0{V=int32(*_u16(a,uint32(e+u)))
W=int32(*_u16(a,uint32(t+e)))
y=1
X=int32(uint32(V+W+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(X)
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
h=16
Y=m.G0
i=Y-h
m.G0=i
Fn27715(m,F,h,l4,l5,h,4,l6,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Z=int64(*_u32(a,uint32(l6)))
m.G0=i+h
I=Z-int64(uint64(H*H)>>6)
if 0<=I{G=base.I32_wrap_i64(I)
}else{G=0
}
m.G0=b+416
return G
}
func Fn27877(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var J,b,j,z,A,f,k,l,c,n,K,L,N,O,P,B int32
var C,D,g,o,p,d,q,Q,R,S,T,U,E,F,r,s int32
var t,u,v,w,e,x,V,W,y,X,h,Y,i,G int32
var H,Z,I int64
J=m.G0
b=J-416
m.G0=b
j=1
z=l2<<(uint(j)%32)
A=32
f=l0<<(uint(j)%32)
k=b+256
l=0
for{if 5!=l{c=0
n=16
for{if n!=0{K=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
L=int32(*_u16(a,uint32(f+c)))
N=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
O=int32(*_u16(a,uint32(c+(f+2))))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u16(a,uint32(k+c))=uint16(P)
c=c+2
n=n-1
continue
}
break
break
}
f=f+(l1<<(uint(j)%32)-A)+c
k=k+A
l=l+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+256
o=b+128
p=C
for{if base.B2i32(4==p)==0{d=0
q=16
for{if q!=0{Q=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(g+d)))
S=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
T=int32(*_u16(a,uint32(d+(g+D))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(o+d))=uint16(U)
d=d+2
q=q-1
continue
}
break
break
}
g=g+C+d
o=o+D
p=p+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
r=1
s=32
t=int32(uint32(b+128)>>(uint(E)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=F<<(uint(r)%32)
w=0
for{if base.B2i32(w==4)==0{e=0
x=16
for{if x!=0{V=int32(*_u16(a,uint32(e+u)))
W=int32(*_u16(a,uint32(t+e)))
y=1
X=int32(uint32(V+W+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(X)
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
h=16
Y=m.G0
i=Y-h
m.G0=i
Fn27717(m,F,h,l4,l5,h,4,l6,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Z=int64(*_u32(a,uint32(l6)))
m.G0=i+h
I=Z-int64(uint64(H*H)>>6)
if 0<=I{G=base.I32_wrap_i64(I)
}else{G=0
}
m.G0=b+416
return G
}
func Fn27884(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var I,b,i,y,z,f,j,k,c,l,J,K,L,N,O,A int32
var B,C,g,n,o,d,p,P,Q,R,S,T,D,E,q,r int32
var s,t,u,v,e,w,U,V,x,W,F,X,G,h,Y int32
var H int64
I=m.G0
b=I-1552
m.G0=b
i=1
y=l2<<(uint(i)%32)
z=16
f=l0<<(uint(i)%32)
j=b+1024
k=0
for{if 33!=k{c=0
l=8
for{if l!=0{J=int32(*_u8(a,uint32(y)+uint32(_consts[168])))
K=int32(*_u16(a,uint32(f+c)))
L=int32(*_u8(a,uint32(y)+uint32(_consts[169])))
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
C=16
g=b+1024
n=b+512
o=B
for{if base.B2i32(32==o)==0{d=0
p=8
for{if p!=0{P=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
Q=int32(*_u16(a,uint32(g+d)))
R=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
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
r=16
s=int32(uint32(b+512)>>(uint(D)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=E<<(uint(q)%32)
v=0
for{if base.B2i32(v==32)==0{e=0
w=8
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
F=8
X=m.G0
G=16
h=X-G
m.G0=h
Fn27713(m,E,F,l4,l5,F,32,l6,h+12)
a=m.M
H=int64(*_i32(a,uint32(h)+12))
Y= *_i32(a,uint32(l6))
m.G0=h+G
m.G0=b+1552
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>8))
}
func Fn27885(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,y,z,f,j,k,c,l,L,N,O,P,Q,A int32
var B,C,g,n,o,d,p,R,S,T,U,V,D,E,q,r int32
var s,t,u,v,e,w,W,X,x,Y,F,Z,G,h,H int32
var I,aa,J int64
K=m.G0
b=K-1552
m.G0=b
i=1
y=l2<<(uint(i)%32)
z=16
f=l0<<(uint(i)%32)
j=b+1024
k=0
for{if 33!=k{c=0
l=8
for{if l!=0{L=int32(*_u8(a,uint32(y)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[169])))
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
C=16
g=b+1024
n=b+512
o=B
for{if base.B2i32(32==o)==0{d=0
p=8
for{if p!=0{R=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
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
r=16
s=int32(uint32(b+512)>>(uint(D)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=E<<(uint(q)%32)
v=0
for{if base.B2i32(v==32)==0{e=0
w=8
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
F=8
Z=m.G0
G=16
h=Z-G
m.G0=h
Fn27715(m,E,F,l4,l5,F,32,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+G
J=aa-int64(uint64(I*I)>>8)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+1552
return H
}
func Fn27886(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,y,z,f,j,k,c,l,L,N,O,P,Q,A int32
var B,C,g,n,o,d,p,R,S,T,U,V,D,E,q,r int32
var s,t,u,v,e,w,W,X,x,Y,F,Z,G,h,H int32
var I,aa,J int64
K=m.G0
b=K-1552
m.G0=b
i=1
y=l2<<(uint(i)%32)
z=16
f=l0<<(uint(i)%32)
j=b+1024
k=0
for{if 33!=k{c=0
l=8
for{if l!=0{L=int32(*_u8(a,uint32(y)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[169])))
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
C=16
g=b+1024
n=b+512
o=B
for{if base.B2i32(32==o)==0{d=0
p=8
for{if p!=0{R=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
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
r=16
s=int32(uint32(b+512)>>(uint(D)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=E<<(uint(q)%32)
v=0
for{if base.B2i32(v==32)==0{e=0
w=8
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
F=8
Z=m.G0
G=16
h=Z-G
m.G0=h
Fn27717(m,E,F,l4,l5,F,32,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+G
J=aa-int64(uint64(I*I)>>8)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+1552
return H
}
func Fn27893(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var I,b,i,y,z,f,j,k,c,l,J,K,L,N,O,A int32
var B,C,g,n,o,d,p,P,Q,R,S,T,D,E,q,r int32
var s,t,u,v,e,w,U,V,x,W,F,X,G,h,Y int32
var H int64
I=m.G0
b=I-1600
m.G0=b
i=1
y=l2<<(uint(i)%32)
z=64
f=l0<<(uint(i)%32)
j=b+1024
k=0
for{if 9!=k{c=0
l=32
for{if l!=0{J=int32(*_u8(a,uint32(y)+uint32(_consts[168])))
K=int32(*_u16(a,uint32(f+c)))
L=int32(*_u8(a,uint32(y)+uint32(_consts[169])))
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
C=64
g=b+1024
n=b+512
o=B
for{if base.B2i32(8==o)==0{d=0
p=32
for{if p!=0{P=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
Q=int32(*_u16(a,uint32(g+d)))
R=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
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
r=64
s=int32(uint32(b+512)>>(uint(D)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=E<<(uint(q)%32)
v=0
for{if base.B2i32(v==8)==0{e=0
w=32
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
F=32
X=m.G0
G=16
h=X-G
m.G0=h
Fn27713(m,E,F,l4,l5,F,8,l6,h+12)
a=m.M
H=int64(*_i32(a,uint32(h)+12))
Y= *_i32(a,uint32(l6))
m.G0=h+G
m.G0=b+1600
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>8))
}
func Fn27894(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,y,z,f,j,k,c,l,L,N,O,P,Q,A int32
var B,C,g,n,o,d,p,R,S,T,U,V,D,E,q,r int32
var s,t,u,v,e,w,W,X,x,Y,F,Z,G,h,H int32
var I,aa,J int64
K=m.G0
b=K-1600
m.G0=b
i=1
y=l2<<(uint(i)%32)
z=64
f=l0<<(uint(i)%32)
j=b+1024
k=0
for{if 9!=k{c=0
l=32
for{if l!=0{L=int32(*_u8(a,uint32(y)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[169])))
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
C=64
g=b+1024
n=b+512
o=B
for{if base.B2i32(8==o)==0{d=0
p=32
for{if p!=0{R=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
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
r=64
s=int32(uint32(b+512)>>(uint(D)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=E<<(uint(q)%32)
v=0
for{if base.B2i32(v==8)==0{e=0
w=32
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
F=32
Z=m.G0
G=16
h=Z-G
m.G0=h
Fn27715(m,E,F,l4,l5,F,8,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+G
J=aa-int64(uint64(I*I)>>8)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+1600
return H
}
func Fn27895(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,y,z,f,j,k,c,l,L,N,O,P,Q,A int32
var B,C,g,n,o,d,p,R,S,T,U,V,D,E,q,r int32
var s,t,u,v,e,w,W,X,x,Y,F,Z,G,h,H int32
var I,aa,J int64
K=m.G0
b=K-1600
m.G0=b
i=1
y=l2<<(uint(i)%32)
z=64
f=l0<<(uint(i)%32)
j=b+1024
k=0
for{if 9!=k{c=0
l=32
for{if l!=0{L=int32(*_u8(a,uint32(y)+uint32(_consts[168])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[169])))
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
C=64
g=b+1024
n=b+512
o=B
for{if base.B2i32(8==o)==0{d=0
p=32
for{if p!=0{R=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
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
r=64
s=int32(uint32(b+512)>>(uint(D)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=E<<(uint(q)%32)
v=0
for{if base.B2i32(v==8)==0{e=0
w=32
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
F=32
Z=m.G0
G=16
h=Z-G
m.G0=h
Fn27717(m,E,F,l4,l5,F,8,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+G
J=aa-int64(uint64(I*I)>>8)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+1600
return H
}
func Fn27902(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var H,b,j,z,A,f,k,l,c,n,I,J,K,L,N,B int32
var C,D,g,o,p,d,q,O,P,Q,R,S,E,F,r,s int32
var t,u,v,w,e,x,T,U,y,V,h,W,i,X int32
var G int64
H=m.G0
b=H-6176
m.G0=b
j=1
z=l2<<(uint(j)%32)
A=32
f=l0<<(uint(j)%32)
k=b+4096
l=0
for{if 65!=l{c=0
n=16
for{if n!=0{I=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
J=int32(*_u16(a,uint32(f+c)))
K=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
L=int32(*_u16(a,uint32(c+(f+2))))
N=int32(uint32(I*J+K*L- -64)>>7)
*_u16(a,uint32(k+c))=uint16(N)
c=c+2
n=n-1
continue
}
break
break
}
f=f+(l1<<(uint(j)%32)-A)+c
k=k+A
l=l+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+4096
o=b+2048
p=C
for{if base.B2i32(64==p)==0{d=0
q=16
for{if q!=0{O=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
P=int32(*_u16(a,uint32(g+d)))
Q=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
R=int32(*_u16(a,uint32(d+(g+D))))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u16(a,uint32(o+d))=uint16(S)
d=d+2
q=q-1
continue
}
break
break
}
g=g+C+d
o=o+D
p=p+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
r=1
s=32
t=int32(uint32(b+2048)>>(uint(E)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=F<<(uint(r)%32)
w=0
for{if base.B2i32(w==64)==0{e=0
x=16
for{if x!=0{T=int32(*_u16(a,uint32(e+u)))
U=int32(*_u16(a,uint32(t+e)))
y=1
V=int32(uint32(T+U+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(V)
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
h=16
W=m.G0
i=W-h
m.G0=i
Fn27713(m,F,h,l4,l5,h,64,l6,i+12)
a=m.M
G=int64(*_i32(a,uint32(i)+12))
X= *_i32(a,uint32(l6))
m.G0=i+h
m.G0=b+6176
return X-base.I32_wrap_i64(int64(uint64(G*G)>>10))
}
func Fn27903(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var J,b,j,z,A,f,k,l,c,n,K,L,N,O,P,B int32
var C,D,g,o,p,d,q,Q,R,S,T,U,E,F,r,s int32
var t,u,v,w,e,x,V,W,y,X,h,Y,i,G int32
var H,Z,I int64
J=m.G0
b=J-6176
m.G0=b
j=1
z=l2<<(uint(j)%32)
A=32
f=l0<<(uint(j)%32)
k=b+4096
l=0
for{if 65!=l{c=0
n=16
for{if n!=0{K=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
L=int32(*_u16(a,uint32(f+c)))
N=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
O=int32(*_u16(a,uint32(c+(f+2))))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u16(a,uint32(k+c))=uint16(P)
c=c+2
n=n-1
continue
}
break
break
}
f=f+(l1<<(uint(j)%32)-A)+c
k=k+A
l=l+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+4096
o=b+2048
p=C
for{if base.B2i32(64==p)==0{d=0
q=16
for{if q!=0{Q=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(g+d)))
S=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
T=int32(*_u16(a,uint32(d+(g+D))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(o+d))=uint16(U)
d=d+2
q=q-1
continue
}
break
break
}
g=g+C+d
o=o+D
p=p+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
r=1
s=32
t=int32(uint32(b+2048)>>(uint(E)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=F<<(uint(r)%32)
w=0
for{if base.B2i32(w==64)==0{e=0
x=16
for{if x!=0{V=int32(*_u16(a,uint32(e+u)))
W=int32(*_u16(a,uint32(t+e)))
y=1
X=int32(uint32(V+W+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(X)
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
h=16
Y=m.G0
i=Y-h
m.G0=i
Fn27715(m,F,h,l4,l5,h,64,l6,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Z=int64(*_u32(a,uint32(l6)))
m.G0=i+h
I=Z-int64(uint64(H*H)>>10)
if 0<=I{G=base.I32_wrap_i64(I)
}else{G=0
}
m.G0=b+6176
return G
}
func Fn27904(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var J,b,j,z,A,f,k,l,c,n,K,L,N,O,P,B int32
var C,D,g,o,p,d,q,Q,R,S,T,U,E,F,r,s int32
var t,u,v,w,e,x,V,W,y,X,h,Y,i,G int32
var H,Z,I int64
J=m.G0
b=J-6176
m.G0=b
j=1
z=l2<<(uint(j)%32)
A=32
f=l0<<(uint(j)%32)
k=b+4096
l=0
for{if 65!=l{c=0
n=16
for{if n!=0{K=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
L=int32(*_u16(a,uint32(f+c)))
N=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
O=int32(*_u16(a,uint32(c+(f+2))))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u16(a,uint32(k+c))=uint16(P)
c=c+2
n=n-1
continue
}
break
break
}
f=f+(l1<<(uint(j)%32)-A)+c
k=k+A
l=l+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+4096
o=b+2048
p=C
for{if base.B2i32(64==p)==0{d=0
q=16
for{if q!=0{Q=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(g+d)))
S=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
T=int32(*_u16(a,uint32(d+(g+D))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(o+d))=uint16(U)
d=d+2
q=q-1
continue
}
break
break
}
g=g+C+d
o=o+D
p=p+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
r=1
s=32
t=int32(uint32(b+2048)>>(uint(E)%32))<<(uint(r)%32)
u=l7<<(uint(r)%32)
v=F<<(uint(r)%32)
w=0
for{if base.B2i32(w==64)==0{e=0
x=16
for{if x!=0{V=int32(*_u16(a,uint32(e+u)))
W=int32(*_u16(a,uint32(t+e)))
y=1
X=int32(uint32(V+W+y)>>(uint(y)%32))
*_u16(a,uint32(e+v))=uint16(X)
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
h=16
Y=m.G0
i=Y-h
m.G0=i
Fn27717(m,F,h,l4,l5,h,64,l6,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Z=int64(*_u32(a,uint32(l6)))
m.G0=i+h
I=Z-int64(uint64(H*H)>>10)
if 0<=I{G=base.I32_wrap_i64(I)
}else{G=0
}
m.G0=b+6176
return G
}
func Fn27937(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var J,b,t,u,v,j,k,e,f,K,L,N,w,O,P,x int32
var y,z,A,B,l,n,d,g,Q,R,S,T,U,h,C,D int32
var E,o,p,q,r,s,c,F,V,W,X,G,Y,H,i,Z int32
var I int64
J=m.G0
b=J-8256
m.G0=b
t=l2<<1
u=64
v=l0
j=b+4096
k=0
for{if base.B2i32(k==65)==0{e=v
f=0
for{if base.B2i32(f==u)==0{K=int32(*_u8(a,uint32(t)+uint32(_consts[168])))
L=int32(*_u8(a,uint32(e)))
N=int32(*_u8(a,uint32(t)+uint32(_consts[169])))
w=e+1
O=int32(*_u8(a,uint32(w)))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u16(a,uint32(j+f))=uint16(P)
e=w
f=f+2
continue
}
break
break
}
v=e+(l1-32)
j=j+u
k=k+1
continue
}
break
break
}
x=32
y=64
z=l3<<1
A=0
B=b+4096
l=b+2048
n=A
for{if base.B2i32(y==n)==0{d=B
g=0
for{if base.B2i32(g==x)==0{Q=int32(*_u16(a,uint32(d)))
R=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
S=int32(*_u16(a,uint32(d+y)))
T=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u8(a,uint32(l+g))=uint8(U)
d=d+2
g=g+1
continue
}
break
break
}
B=d+A
l=l+x
n=n+1
continue
}
break
break
}
h=32
C=b+2048
if l9!=0{D=C
}else{D=l6
}
if l9!=0{E=l6
}else{E=C
}
o=b
p=E
q=l7
r=D
s=0
for{if base.B2i32(64==s)==0{c=0
for{if base.B2i32(h==c)==0{F=int32(*_u8(a,uint32(q+c)))
V=int32(*_u8(a,uint32(p+c)))
W=int32(*_u8(a,uint32(c+r)))
X=int32(uint32(F*V+W*(64-F)+32)>>6)
*_u8(a,uint32(o+c))=uint8(X)
c=c+1
continue
}
break
break
}
o=o+h
p=p+h
q=q+l8
r=r+h
s=s+1
continue
}
break
break
}
G=32
Y=m.G0
H=16
i=Y-H
m.G0=i
Fn27634(m,b,G,l4,l5,G,64,l10,i+12)
a=m.M
I=int64(*_i32(a,uint32(i)+12))
Z= *_i32(a,uint32(l10))
m.G0=i+H
m.G0=b+8256
return Z-base.I32_wrap_i64(int64(uint64(I*I)>>11))
}
func Fn27947(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var H,b,u,v,w,k,l,e,f,I,J,K,x,L,N,y int32
var z,A,B,n,o,d,g,O,P,Q,R,S,h,C,D,E int32
var p,q,r,s,t,c,F,T,U,V,i,W,j,X int32
var G int64
H=m.G0
b=H-4128
m.G0=b
u=l2<<1
v=32
w=l0
k=b+2048
l=0
for{if base.B2i32(l==65)==0{e=w
f=0
for{if base.B2i32(f==v)==0{I=int32(*_u8(a,uint32(u)+uint32(_consts[168])))
J=int32(*_u8(a,uint32(e)))
K=int32(*_u8(a,uint32(u)+uint32(_consts[169])))
x=e+1
L=int32(*_u8(a,uint32(x)))
N=int32(uint32(I*J+K*L- -64)>>7)
*_u16(a,uint32(k+f))=uint16(N)
e=x
f=f+2
continue
}
break
break
}
w=e+(l1-16)
k=k+v
l=l+1
continue
}
break
break
}
y=16
z=l3<<1
A=0
B=b+2048
n=b+1024
o=A
for{if base.B2i32(64==o)==0{d=B
g=0
for{if base.B2i32(g==y)==0{O=int32(*_u16(a,uint32(d)))
P=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
Q=int32(*_u16(a,uint32(d+32)))
R=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u8(a,uint32(n+g))=uint8(S)
d=d+2
g=g+1
continue
}
break
break
}
B=d+A
n=n+y
o=o+1
continue
}
break
break
}
h=16
C=b+1024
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
for{if base.B2i32(64==t)==0{c=0
for{if base.B2i32(h==c)==0{F=int32(*_u8(a,uint32(r+c)))
T=int32(*_u8(a,uint32(q+c)))
U=int32(*_u8(a,uint32(c+s)))
V=int32(uint32(F*T+U*(64-F)+32)>>6)
*_u8(a,uint32(p+c))=uint8(V)
c=c+1
continue
}
break
break
}
p=p+h
q=q+h
r=r+l8
s=s+h
t=t+1
continue
}
break
break
}
i=16
W=m.G0
j=W-i
m.G0=j
Fn27634(m,b,i,l4,l5,i,64,l10,j+12)
a=m.M
G=int64(*_i32(a,uint32(j)+12))
X= *_i32(a,uint32(l10))
m.G0=j+i
m.G0=b+4128
return X-base.I32_wrap_i64(int64(uint64(G*G)>>10))
}
func Fn27948(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var I,b,u,v,w,j,k,e,f,J,K,L,x,N,O,y int32
var z,A,B,l,n,d,g,P,Q,R,S,T,h,C,D,E int32
var o,p,q,r,s,c,F,U,V,W,G,X,t,i,Y int32
var H int64
I=m.G0
b=I-4224
m.G0=b
u=l2<<1
v=128
w=l0
j=b+2048
k=0
for{if base.B2i32(k==17)==0{e=w
f=0
for{if base.B2i32(f==v)==0{J=int32(*_u8(a,uint32(u)+uint32(_consts[168])))
K=int32(*_u8(a,uint32(e)))
L=int32(*_u8(a,uint32(u)+uint32(_consts[169])))
x=e+1
N=int32(*_u8(a,uint32(x)))
O=int32(uint32(J*K+L*N- -64)>>7)
*_u16(a,uint32(j+f))=uint16(O)
e=x
f=f+2
continue
}
break
break
}
w=e+(l1-64)
j=j+v
k=k+1
continue
}
break
break
}
y=64
z=l3<<1
A=0
B=b+2048
l=b+1024
n=A
for{if base.B2i32(16==n)==0{d=B
g=0
for{if base.B2i32(g==y)==0{P=int32(*_u16(a,uint32(d)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(d+128)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u8(a,uint32(l+g))=uint8(T)
d=d+2
g=g+1
continue
}
break
break
}
B=d+A
l=l+y
n=n+1
continue
}
break
break
}
h=64
C=b+1024
if l9!=0{D=C
}else{D=l6
}
if l9!=0{E=l6
}else{E=C
}
o=b
p=E
q=l7
r=D
s=0
for{if base.B2i32(16==s)==0{c=0
for{if base.B2i32(h==c)==0{F=int32(*_u8(a,uint32(q+c)))
U=int32(*_u8(a,uint32(p+c)))
V=int32(*_u8(a,uint32(c+r)))
W=int32(uint32(F*U+V*(64-F)+32)>>6)
*_u8(a,uint32(o+c))=uint8(W)
c=c+1
continue
}
break
break
}
o=o+h
p=p+h
q=q+l8
r=r+h
s=s+1
continue
}
break
break
}
G=64
X=m.G0
t=16
i=X-t
m.G0=i
Fn27634(m,b,G,l4,l5,G,t,l10,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Y= *_i32(a,uint32(l10))
m.G0=i+t
m.G0=b+4224
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>10))
}
func Fn27950(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,B int32
var C,D,E,g,q,r,d,s,V,W,X,Y,Z,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,aa,ab,ac int32
var y,ad,N,k,ae int32
var O int64
P=m.G0
b=P-112
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=8
f=l0<<(uint(l)%32)
n=b- -64
o=0
for{if 5!=o{c=0
p=4
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
B=4
C=l3<<1
D=0
E=8
g=b- -64
q=b+32
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{V=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
Y=int32(*_u16(a,uint32(d+(g+E))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+D+d
q=q+E
r=r+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=4
t=1
u=8
v=l7
h=int32(uint32(b+32)>>(uint(F)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=G<<(uint(t)%32)
for{if base.B2i32(w==H)==0{if l9!=0{I=h
}else{I=i
}
if l9!=0{J=i
}else{J=h
}
K=0
e=K
j=K
for{if base.B2i32(j==H)==0{L=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(J+e)))
ab=int32(*_u16(a,uint32(e+I)))
ac=int32(uint32(L*aa+ab*(64-L)+32)>>6)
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
y=4
ad=m.G0
N=16
k=ad-N
m.G0=k
Fn27713(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
O=int64(*_i32(a,uint32(k)+12))
ae= *_i32(a,uint32(l10))
m.G0=k+N
m.G0=b+112
return ae-base.I32_wrap_i64(int64(uint64(O*O)>>4))
}
func Fn27951(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var R,b,l,z,A,f,n,o,c,p,S,T,U,V,W,B int32
var C,D,E,g,q,r,d,s,X,Y,Z,aa,ab,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,ac,ad,ae int32
var y,af,N,k,O int32
var P,ag,Q int64
R=m.G0
b=R-112
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=8
f=l0<<(uint(l)%32)
n=b- -64
o=0
for{if 5!=o{c=0
p=4
for{if p!=0{S=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
T=int32(*_u16(a,uint32(f+c)))
U=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
V=int32(*_u16(a,uint32(c+(f+2))))
W=int32(uint32(S*T+U*V- -64)>>7)
*_u16(a,uint32(n+c))=uint16(W)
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
B=4
C=l3<<1
D=0
E=8
g=b- -64
q=b+32
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{X=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
Y=int32(*_u16(a,uint32(g+d)))
Z=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
aa=int32(*_u16(a,uint32(d+(g+E))))
ab=int32(uint32(X*Y+Z*aa- -64)>>7)
*_u16(a,uint32(q+d))=uint16(ab)
d=d+2
s=s-1
continue
}
break
break
}
g=g+D+d
q=q+E
r=r+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=4
t=1
u=8
v=l7
h=int32(uint32(b+32)>>(uint(F)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=G<<(uint(t)%32)
for{if base.B2i32(w==H)==0{if l9!=0{I=h
}else{I=i
}
if l9!=0{J=i
}else{J=h
}
K=0
e=K
j=K
for{if base.B2i32(j==H)==0{L=int32(*_u8(a,uint32(j+v)))
ac=int32(*_u16(a,uint32(J+e)))
ad=int32(*_u16(a,uint32(e+I)))
ae=int32(uint32(L*ac+ad*(64-L)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ae)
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
y=4
af=m.G0
N=16
k=af-N
m.G0=k
Fn27715(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
P=int64(*_i32(a,uint32(k)+12))
ag=int64(*_u32(a,uint32(l10)))
m.G0=k+N
Q=ag-int64(uint64(P*P)>>4)
if 0<=Q{O=base.I32_wrap_i64(Q)
}else{O=0
}
m.G0=b+112
return O
}
func Fn27952(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var R,b,l,z,A,f,n,o,c,p,S,T,U,V,W,B int32
var C,D,E,g,q,r,d,s,X,Y,Z,aa,ab,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,ac,ad,ae int32
var y,af,N,k,O int32
var P,ag,Q int64
R=m.G0
b=R-112
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=8
f=l0<<(uint(l)%32)
n=b- -64
o=0
for{if 5!=o{c=0
p=4
for{if p!=0{S=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
T=int32(*_u16(a,uint32(f+c)))
U=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
V=int32(*_u16(a,uint32(c+(f+2))))
W=int32(uint32(S*T+U*V- -64)>>7)
*_u16(a,uint32(n+c))=uint16(W)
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
B=4
C=l3<<1
D=0
E=8
g=b- -64
q=b+32
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{X=int32(*_u8(a,uint32(C)+uint32(_consts[168])))
Y=int32(*_u16(a,uint32(g+d)))
Z=int32(*_u8(a,uint32(C)+uint32(_consts[169])))
aa=int32(*_u16(a,uint32(d+(g+E))))
ab=int32(uint32(X*Y+Z*aa- -64)>>7)
*_u16(a,uint32(q+d))=uint16(ab)
d=d+2
s=s-1
continue
}
break
break
}
g=g+D+d
q=q+E
r=r+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=4
t=1
u=8
v=l7
h=int32(uint32(b+32)>>(uint(F)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=G<<(uint(t)%32)
for{if base.B2i32(w==H)==0{if l9!=0{I=h
}else{I=i
}
if l9!=0{J=i
}else{J=h
}
K=0
e=K
j=K
for{if base.B2i32(j==H)==0{L=int32(*_u8(a,uint32(j+v)))
ac=int32(*_u16(a,uint32(J+e)))
ad=int32(*_u16(a,uint32(e+I)))
ae=int32(uint32(L*ac+ad*(64-L)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ae)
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
y=4
af=m.G0
N=16
k=af-N
m.G0=k
Fn27717(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
P=int64(*_i32(a,uint32(k)+12))
ag=int64(*_u32(a,uint32(l10)))
m.G0=k+N
Q=ag-int64(uint64(P*P)>>4)
if 0<=Q{O=base.I32_wrap_i64(Q)
}else{O=0
}
m.G0=b+112
return O
}
func Fn27953(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var N,b,l,z,A,f,n,o,c,p,O,P,Q,R,S,q int32
var B,C,g,r,s,d,t,T,U,V,W,X,D,E,u,v int32
var w,h,i,x,y,F,G,H,e,j,I,Y,Z,aa,J,ab int32
var K,k,ac int32
var L int64
N=m.G0
b=N-208
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=8
f=l0<<(uint(l)%32)
n=b+128
o=0
for{if 9!=o{c=0
p=4
for{if p!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
q=8
B=l3<<1
C=0
g=b+128
r=b- -64
s=C
for{if base.B2i32(q==s)==0{d=0
t=4
for{if t!=0{T=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
W=int32(*_u16(a,uint32(d+(g+q))))
X=int32(uint32(T*U+V*W- -64)>>7)
*_u16(a,uint32(r+d))=uint16(X)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+q
s=s+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
u=1
v=8
w=l7
h=int32(uint32(b- -64)>>(uint(D)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=E<<(uint(u)%32)
for{if base.B2i32(x==8)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==4)==0{I=int32(*_u8(a,uint32(j+w)))
Y=int32(*_u16(a,uint32(G+e)))
Z=int32(*_u16(a,uint32(e+F)))
aa=int32(uint32(I*Y+Z*(64-I)+32)>>6)
*_u16(a,uint32(e+y))=uint16(aa)
e=e+2
j=j+1
continue
}
break
break
}
w=w+l8
h=v+h
i=i+v
x=x+1
y=y+v
continue
}
break
break
}
J=4
ab=m.G0
K=16
k=ab-K
m.G0=k
Fn27713(m,E,J,l4,l5,J,8,l10,k+12)
a=m.M
L=int64(*_i32(a,uint32(k)+12))
ac= *_i32(a,uint32(l10))
m.G0=k+K
m.G0=b+208
return ac-base.I32_wrap_i64(int64(uint64(L*L)>>5))
}
func Fn27954(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,q int32
var B,C,g,r,s,d,t,V,W,X,Y,Z,D,E,u,v int32
var w,h,i,x,y,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-208
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=8
f=l0<<(uint(l)%32)
n=b+128
o=0
for{if 9!=o{c=0
p=4
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
q=8
B=l3<<1
C=0
g=b+128
r=b- -64
s=C
for{if base.B2i32(q==s)==0{d=0
t=4
for{if t!=0{V=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
Y=int32(*_u16(a,uint32(d+(g+q))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(r+d))=uint16(Z)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+q
s=s+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
u=1
v=8
w=l7
h=int32(uint32(b- -64)>>(uint(D)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=E<<(uint(u)%32)
for{if base.B2i32(x==8)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==4)==0{I=int32(*_u8(a,uint32(j+w)))
aa=int32(*_u16(a,uint32(G+e)))
ab=int32(*_u16(a,uint32(e+F)))
ac=int32(uint32(I*aa+ab*(64-I)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ac)
e=e+2
j=j+1
continue
}
break
break
}
w=w+l8
h=v+h
i=i+v
x=x+1
y=y+v
continue
}
break
break
}
J=4
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27715(m,E,J,l4,l5,J,8,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>5)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+208
return L
}
func Fn27955(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,q int32
var B,C,g,r,s,d,t,V,W,X,Y,Z,D,E,u,v int32
var w,h,i,x,y,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-208
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=8
f=l0<<(uint(l)%32)
n=b+128
o=0
for{if 9!=o{c=0
p=4
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[169])))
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
q=8
B=l3<<1
C=0
g=b+128
r=b- -64
s=C
for{if base.B2i32(q==s)==0{d=0
t=4
for{if t!=0{V=int32(*_u8(a,uint32(B)+uint32(_consts[168])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(B)+uint32(_consts[169])))
Y=int32(*_u16(a,uint32(d+(g+q))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(r+d))=uint16(Z)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+q
s=s+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
u=1
v=8
w=l7
h=int32(uint32(b- -64)>>(uint(D)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=E<<(uint(u)%32)
for{if base.B2i32(x==8)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==4)==0{I=int32(*_u8(a,uint32(j+w)))
aa=int32(*_u16(a,uint32(G+e)))
ab=int32(*_u16(a,uint32(e+F)))
ac=int32(uint32(I*aa+ab*(64-I)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ac)
e=e+2
j=j+1
continue
}
break
break
}
w=w+l8
h=v+h
i=i+v
x=x+1
y=y+v
continue
}
break
break
}
J=4
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27717(m,E,J,l4,l5,J,8,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>5)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+208
return L
}
func Fn27956(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var N,b,l,y,z,f,n,o,c,p,O,P,Q,R,S,A int32
var B,C,g,q,r,d,s,T,U,V,W,X,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,Y,Z,aa,J,ab int32
var K,k,ac int32
var L int64
N=m.G0
b=N-208
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=16
f=l0<<(uint(l)%32)
n=b+128
o=0
for{if 5!=o{c=0
p=8
for{if p!=0{O=int32(*_u8(a,uint32(y)+uint32(_consts[168])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(y)+uint32(_consts[169])))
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
C=16
g=b+128
q=b- -64
r=B
for{if base.B2i32(4==r)==0{d=0
s=8
for{if s!=0{T=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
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
u=16
v=l7
h=int32(uint32(b- -64)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==4)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==8)==0{I=int32(*_u8(a,uint32(j+v)))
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
J=8
ab=m.G0
K=16
k=ab-K
m.G0=k
Fn27713(m,E,J,l4,l5,J,4,l10,k+12)
a=m.M
L=int64(*_i32(a,uint32(k)+12))
ac= *_i32(a,uint32(l10))
m.G0=k+K
m.G0=b+208
return ac-base.I32_wrap_i64(int64(uint64(L*L)>>5))
}
func Fn27957(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,y,z,f,n,o,c,p,Q,R,S,T,U,A int32
var B,C,g,q,r,d,s,V,W,X,Y,Z,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-208
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=16
f=l0<<(uint(l)%32)
n=b+128
o=0
for{if 5!=o{c=0
p=8
for{if p!=0{Q=int32(*_u8(a,uint32(y)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(y)+uint32(_consts[169])))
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
C=16
g=b+128
q=b- -64
r=B
for{if base.B2i32(4==r)==0{d=0
s=8
for{if s!=0{V=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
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
u=16
v=l7
h=int32(uint32(b- -64)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==4)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==8)==0{I=int32(*_u8(a,uint32(j+v)))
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
J=8
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27715(m,E,J,l4,l5,J,4,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>5)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+208
return L
}
func Fn27958(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,y,z,f,n,o,c,p,Q,R,S,T,U,A int32
var B,C,g,q,r,d,s,V,W,X,Y,Z,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-208
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=16
f=l0<<(uint(l)%32)
n=b+128
o=0
for{if 5!=o{c=0
p=8
for{if p!=0{Q=int32(*_u8(a,uint32(y)+uint32(_consts[168])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(y)+uint32(_consts[169])))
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
C=16
g=b+128
q=b- -64
r=B
for{if base.B2i32(4==r)==0{d=0
s=8
for{if s!=0{V=int32(*_u8(a,uint32(A)+uint32(_consts[168])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(A)+uint32(_consts[169])))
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
u=16
v=l7
h=int32(uint32(b- -64)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==4)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==8)==0{I=int32(*_u8(a,uint32(j+v)))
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
J=8
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27717(m,E,J,l4,l5,J,4,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>5)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+208
return L
}
func Fn28536(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
var e,f,g,h,i,j,k,l float32
b=l2*12
e= *_f32(a,uint32(l0+b))
c=l2<<2
f= *_f32(a,uint32(l0+c))
g=base.F32_add(f,f)
h= *_f32(a,uint32(l0))
d=l2<<3
i= *_f32(a,uint32(l0+d))
j=base.F32_add(h,i)
*_f32(a,uint32(l1))=base.F32_add(g,j)
k=base.F32_sub(h,i)
l=base.F32_sub(base.F32_sub(float32(0),e),e)
*_f32(a,uint32(l1+c))=base.F32_add(k,l)
*_f32(a,uint32(l1+d))=base.F32_sub(j,g)
*_f32(a,uint32(l1+b))=base.F32_sub(k,l)
return
}
func Fn28572(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{p:=m.M
var j,a,c,d,e,o int64
var f,k,l,n,g,h,b,i int32
j=0
f=0
if f<l3{k=l3
}else{k=f
}
l=0
if l<l2{n=l2
}else{n=l
}
g=l0
a=j
h=f
c=j
for{if base.B2i32(h==k)==0{d=a
b=0
e=c
for{if base.B2i32(b==n)==0{i=int32(*(*uint8)(unsafe.Add(p,uint32(g+b))))
d=d+base.I64_extend_i32_u(i)
b=b+1
e=e+base.I64_extend_i32_u(i*i)
continue
}
break
break
}
g=g+l1
a=d
h=h+1
c=e
continue
}
break
break
}
o=base.I64_div_u_s(a*a,base.I64_extend_i32_s(l2*l3))
return c-o
}
func Fn29086(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,i,c,j,k,b,l,n,d int32
e=int32(*_u8(a,uint32(l0)+uint32(_consts[170])))
if e&253!=0{goto a
}
f= *_i32(a,uint32(l0)+uint32(_consts[171]))
if f!=0{goto a
}
g=int32(*_u8(a,uint32(l0)+uint32(_consts[172])))
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[173]))
if h==0{goto b
}
c:c= *_i32(a,uint32(l0)+uint32(_consts[174]))
if c==0{goto d
}
d=c
e: *_i32(a,uint32(l0)+uint32(_consts[175]))=d
a:return
b:i= *_i32(a,uint32(l0)+uint32(_consts[176]))
if i==0{goto a
}
goto c
d:j= *_i32(a,uint32(l0)+uint32(_consts[167]))
k=int32(*_u8(a,uint32(j)+77))
b=Fn26111(m,8,int32(base.Ui32(int32(2))>>(uint(k)%32))<<16)
a=m.M
if b==0{goto f
}
g: *_i32(a,uint32(l0)+uint32(_consts[174]))=b
d=b
goto e
f:l= *_i32(a,uint32(l0)+uint32(_consts[177]))
Fn26098(m,l,2,8701930,0)
a=m.M
n=m.ExcPending
if n==0{goto g
}
return
}
func Fn29088(m*base.Module,l0 int32){a:=m.M
var g,b,h,c,d,i,j,e,f,k,l int32
_=h
g= *_i32(a,uint32(l0)+uint32(_consts[167]))
b=int32(*_u8(a,uint32(g)+28))
h=base.B2i32(b==12)
if b==12{goto a
}
c=4
b:d= *_i32(a,uint32(l0)+uint32(_consts[178]))
if d!=0{goto c
}
d:if b==12{goto e
}
e=174656
f:f=Fn26111(m,8,e)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[178]))=f
if f==0{goto g
}
h: *_i32(a,uint32(l0)+uint32(_consts[179]))=c
i:return
a:c=1
goto b
c:i= *_i32(a,uint32(l0)+uint32(_consts[179]))
if c==i{goto i
}
if d!=0{goto j
}
k: *_i32(a,uint32(l0)+uint32(_consts[178]))=0
goto d
j:j= *_i32(a,uint32(d-4))
Fn38023(m,j)
a=m.M
goto k
e:e=43664
goto f
g:k= *_i32(a,uint32(l0)+uint32(_consts[177]))
Fn26098(m,k,2,9392762,0)
a=m.M
l=m.ExcPending
if l==0{goto h
}
return
}
func Fn29258(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,b,c,d,e,f,g,i,j int32
*_i32(a,uint32(l0))=l2
*_i32(a,uint32(l0)+28)=l4
*_i32(a,uint32(l0)+24)=l3
h=0
*_u8(a,uint32(l0)+8)=uint8(h)
b=int32(*_i16(a,uint32(l2)+2))
c= -1
d=31
e=int32(*_i16(a,uint32(l2)))
f=3
*_i32(a,uint32(l0)+4)=((b+int32(uint32(b^c)>>(uint(d)%32)))<<13+24576)&-65536|int32(uint32(e+int32(uint32(e^c)>>(uint(d)%32))+f)>>(uint(f)%32))&65535
if l1!=0{*_i32(a,uint32(l0)+12)=l1
g= *_i32(a,uint32(l1)+uint32(_consts[180]))
i= *_i32(a,uint32(g))
*_i32(a,uint32(l0)+16)=i
j= *_i32(a,uint32(g)+4)
*_i32(a,uint32(l0)+20)=j
}else{}
return
}
func Fn29340(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,h,c,d,i,e,f,j,k int32
b= *_i32(a,uint32(l1)+288)
g= *_i32(a,uint32(l0)+uint32(_consts[181]))
if b==g{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[182]))
if h==b{goto b
}
c=l1+130112
d=int32(*_u8(a,uint32(l2)+uint32(_consts[183])))
i= *_i32(a,uint32(c+d*3176)+3172)
if i!=b{goto c
}
d:return c
a:return l0+385604
b:return l0+404660
c:e=int32(*_u8(a,uint32(d)+uint32(_consts[183])))
f=2
j= *_i32(a,uint32(e<<(uint(f)%32))+uint32(_consts[184]))
m.T0[j].(func(*base.Module,int32,int32,int32))(m,c+e*3176,b,base.B2i32(l2&254==f))
a=m.M
k=m.ExcPending
if k==0{goto d
}
return 0
}
func Fn29378(m*base.Module,l0 int32)int32{d:=m.M
var b,c,f,a,g,h,e int32
b=int32(*(*int8)(unsafe.Add(d,uint32(l0))))
c=int32(*(*int8)(unsafe.Add(d,uint32(l0)+1)))
if c<=0{e=b
goto a
}
f=5
if base.B2i32(b<f)&base.B2i32(uint32(f)<=uint32(c))!=0{goto b
}
a=0
d:if a==9{goto b
}
g=int32(*(*uint8)(unsafe.Add(d,uint32(a)+uint32(_consts[185]))))
if g==b&255{goto e
}
c:a=a+1
goto d
a:return base.I32_extend8_s(e)
b:e=c<<2+b-13
goto a
f:e=a+20
goto a
e:h=int32(*(*uint8)(unsafe.Add(d,uint32(a)+uint32(_consts[186]))))
if h==c&255{goto f
}
goto c
goto c
}
func Fn29499(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64)int32{a:=m.M
var t,u,C,d,D,v,E,F,G,H,j,g,I,J,k,b int32
var K,L,f,h,w,l,x,y,N,e,O,z,P,Q,R,S int32
var n,i,T,U,o,c,V,A,B int32
var p,q float64
var r,W,X,s,Y,Z int64
_=V
if l1!=0{goto g
}
t=1000000
h:if l1!=0{goto i
}
u=2000000
j:C= *_i32(a,uint32(l0)+uint32(_consts[187]))
if C!=0{goto k
}
d=u
l:D= *_i32(a,uint32(l0)+uint32(_consts[167]))
v= *_i32(a,uint32(D)+72)
p=Fn29485(m,l2,v)
a=m.M
E= *_i32(a,uint32(l0)+uint32(_consts[188]))
if l1!=0{}
if l1!=0{b=d
goto a
}
if E!=1{b=d
goto a
}
if v!=8{b=d
goto a
}
F= *_i32(a,uint32(l0)+uint32(_consts[189]))
if F==0{b=d
goto a
}
G= *_i32(a,uint32(l0)+uint32(_consts[190]))
if G==0{b=d
goto a
}
H= *_i32(a,uint32(l0)+uint32(_consts[191]))
if H!=0{b=d
goto a
}
j= *_i32(a,uint32(l0)+uint32(_consts[192]))
if 70<j{b=d
goto a
}
g= *_i32(a,uint32(l0)+uint32(_consts[193]))
if g!=0{goto m
}
n:r= *_i64(a,uint32(l0)+uint32(_consts[197]))
if uint64(r)<=1000{goto o
}
p:b=d<<3
a:K= *_i32(a,uint32(l0)+uint32(_consts[198]))
L= *_i32(a,uint32(l0)+uint32(_consts[199]))
f=L
h=K
q:if f<h{goto r
}
return f-l2
g:t=750000
goto h
i:u=1500000
goto j
k:d=t
goto l
s:k= *_i32(a,uint32(l0)+uint32(_consts[196]))
if g<=k<<2{goto c
}
W= *_i64(a,uint32(l0)+uint32(_consts[197]))
if uint64(W)<501{goto c
}
b=d<<3
goto a
m:I= *_i32(a,uint32(l0)+uint32(_consts[194]))
J= *_i32(a,uint32(l0)+uint32(_consts[195]))
if J<=I{goto s
}
goto n
d:b=d<<(uint(base.B2i32(400<uint64(r)))%32)
goto a
t:if 9<j{goto d
}
b=d<<2
goto a
o:if uint64(r)<501{goto d
}
if j!=0{goto t
}
goto p
c:if g<=k<<1{goto u
}
X= *_i64(a,uint32(l0)+uint32(_consts[197]))
if!(uint64(X)<201){b=d<<2
goto a
}
u:b=d<<(uint(base.B2i32(k<g))%32)
goto a
r:w=1
l=(f+h)>>(uint(w)%32)
if l1!=0{goto v
}
x=1000000
w:if l1!=0{goto x
}
y=2000000
y:N= *_i32(a,uint32(l0)+uint32(_consts[187]))
if N!=0{goto z
}
e=y
A:O= *_i32(a,uint32(l0)+uint32(_consts[167]))
z= *_i32(a,uint32(O)+72)
q=Fn29485(m,l,z)
a=m.M
P= *_i32(a,uint32(l0)+uint32(_consts[188]))
if l1!=0{}
if l1!=0{c=e
goto b
}
if P!=1{c=e
goto b
}
if z!=8{c=e
goto b
}
Q= *_i32(a,uint32(l0)+uint32(_consts[189]))
if Q==0{c=e
goto b
}
R= *_i32(a,uint32(l0)+uint32(_consts[190]))
if R==0{c=e
goto b
}
S= *_i32(a,uint32(l0)+uint32(_consts[191]))
if S!=0{c=e
goto b
}
n= *_i32(a,uint32(l0)+uint32(_consts[192]))
if 70<n{c=e
goto b
}
i= *_i32(a,uint32(l0)+uint32(_consts[193]))
if i!=0{goto B
}
C:s= *_i64(a,uint32(l0)+uint32(_consts[197]))
if uint64(s)<=1000{goto D
}
E:c=e<<3
b:V=base.B2i32(base.I32_trunc_sat_f64_s(base.F64_mul(l3,base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(float64(1),base.F64_convert_i32_u(b)),p)))))<base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(float64(1),base.F64_convert_i32_u(c)),q)))
if base.I32_trunc_sat_f64_s(base.F64_mul(l3,base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(float64(1),base.F64_convert_i32_u(b)),p)))))<base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(float64(1),base.F64_convert_i32_u(c)),q)){goto F
}
A=f
G:if base.I32_trunc_sat_f64_s(base.F64_mul(l3,base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(float64(1),base.F64_convert_i32_u(b)),p)))))<base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(float64(1),base.F64_convert_i32_u(c)),q)){goto H
}
B=l
I:f=A
h=B
goto q
v:x=750000
goto w
x:y=1500000
goto y
z:e=x
goto A
J:o= *_i32(a,uint32(l0)+uint32(_consts[196]))
if i<=o<<2{goto e
}
Y= *_i64(a,uint32(l0)+uint32(_consts[197]))
if uint64(Y)<501{goto e
}
c=e<<3
goto b
B:T= *_i32(a,uint32(l0)+uint32(_consts[194]))
U= *_i32(a,uint32(l0)+uint32(_consts[195]))
if U<=T{goto J
}
goto C
f:c=e<<(uint(base.B2i32(400<uint64(s)))%32)
goto b
K:if 9<n{goto f
}
c=e<<2
goto b
D:if uint64(s)<501{goto f
}
if n!=0{goto K
}
goto E
e:if i<=o<<1{goto L
}
Z= *_i64(a,uint32(l0)+uint32(_consts[197]))
if!(uint64(Z)<201){c=e<<2
goto b
}
L:c=e<<(uint(base.B2i32(o<i))%32)
goto b
F:A=l+w
goto G
H:B=h
goto I
}
func Fn29528(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,f,g,b,e,h,i int32
if l3!=0{goto a
}
b:return
a: *_i32(a,uint32(l3)+uint32(_consts[200]))=l3+458752
*_i32(a,uint32(l3)+uint32(_consts[201]))=l3+327684
*_i32(a,uint32(l3)+uint32(_consts[202]))=l3+196616
*_i32(a,uint32(l3)+uint32(_consts[203]))=l3+65548
c=l3+524288
if l1!=0{goto c
}
if l2!=0{goto d
}
b=c
e: *_i32(a,uint32(l3)+uint32(_consts[180]))=b
e=base.I32_extend8_s(l2)
Fn27620(m,l3,l0,0)
a=m.M
h= *_i32(a,uint32(b))
Fn27624(m,h,l0+10,e)
a=m.M
i= *_i32(a,uint32(b)+4)
Fn27624(m,i,l0+148,e)
a=m.M
goto b
c: *_i32(a,uint32(l3)+uint32(_consts[180]))=c
d= -1
Fn27620(m,l3,l0,0)
a=m.M
f= *_i32(a,uint32(l3)+uint32(_consts[203]))
Fn27624(m,f,l0+10,d)
a=m.M
g= *_i32(a,uint32(l3)+uint32(_consts[202]))
Fn27624(m,g,l0+148,d)
a=m.M
return
d:b=l3+524296
goto e
}
func Fn29565(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,g,h,c,d,f,e,i,j int32
var k,l,n int64
b= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+4)=g
*_i32(a,uint32(l1))=b
h=m.G0
c=h-32
k= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+24)=k
l= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+16)=l
n= *_i64(a,uint32(b))
*_i64(a,uint32(c)+8)=n
d=l0+44
f=l2
e=c+8
for{if f!=0{i= *_i32(a,uint32(e))
*_i32(a,uint32(d-16))=i
j= *_i32(a,uint32(e+12))
*_i32(a,uint32(d))=j
d=d+1336
f=f-1
e=e+4
continue
}
break
break
}
return
}
func Fn29571(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{g:=m.M
var h,a,b,i,j,k,l int64
var n,o,c,d,e,p,s,q,f,r int32
h=0
n=0
if n<l2{o=l2
}else{o=n
}
c=l0
d=l1
e=o
a=h
b=h
for{if e!=0{p= *(*int32)(unsafe.Add(g,uint32(c)))
i=base.I64_extend_i32_s(p)
s= *(*int32)(unsafe.Add(g,uint32(d)))
j=base.I64_extend_i32_s(p-s)
q=4
c=c+q
d=d+q
e=e-1
a=i*i+a
b=j*j+b
continue
}
break
break
}
f=1
r=l4<<(uint(f)%32)-16
k=base.I64_extend_i32_u(int32(uint32(f<<(uint(r)%32))>>(uint(f)%32)))
l=base.I64_extend_i32_u(r)
*(*int64)(unsafe.Add(g,uint32(l3)))=int64(uint64(a+k)>>(uint(l)%64))
return int64(uint64(k+b)>>(uint(l)%64))
}
func Fn29575(m*base.Module,l0 int32)int32{d:=m.M
var b,c,f,a,g,h,e int32
b=int32(*(*int8)(unsafe.Add(d,uint32(l0))))
c=int32(*(*int8)(unsafe.Add(d,uint32(l0)+1)))
if c<=0{e=b
goto a
}
f=5
if base.B2i32(b<f)&base.B2i32(uint32(f)<=uint32(c))!=0{goto b
}
a=0
d:if a==9{goto b
}
g=int32(*(*uint8)(unsafe.Add(d,uint32(a)+uint32(_consts[204]))))
if g==b&255{goto e
}
c:a=a+1
goto d
a:return base.I32_extend8_s(e)
b:e=c<<2+b-13
goto a
f:e=a+20
goto a
e:h=int32(*(*uint8)(unsafe.Add(d,uint32(a)+uint32(_consts[205]))))
if h==c&255{goto f
}
goto c
goto c
}
func Fn29580(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,i,j,d,e,f,k,l,n,g int32
h=m.G0
b=h-16
m.G0=b
if 8<=l2{c=l2<<1
i=int32(*_u8(a,uint32(c)+uint32(_consts[206])))
j=int32(*_u8(a,uint32(c)+uint32(_consts[207])))
d=i
e=j
}else{d=255
e=l2
}
*_u8(a,uint32(b)+15)=uint8(d)
*_u8(a,uint32(b)+14)=uint8(e)
f=1
k= *_i32(a,uint32(l0)+uint32(_consts[208]))
if int32(uint32(k)>>(uint(l2)%32))&f==0{l= *_i32(a,uint32(l0)+uint32(_consts[209]))
n=Fn29586(m,l0,l1,b+14,l+40)
a=m.M
g=n
}else{g=f
}
m.G0=b+16
return g
}
func Fn29609(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,g,c,h,i,d,j,k,l,e,f,n,o,p int32
b=0
g=int32(*_u8(a,uint32(l0)+155))
c=int32(*_i8(a,uint32(l0)+16))
if base.B2i32(g&128==b)&base.B2i32(c<=b)!=0{}else{h= *_i32(a,uint32(l2))
i=int32(*_u8(a,uint32(l1)))
d=h|base.B2i32(i==c&255)
*_i32(a,uint32(l2))=d
j= *_i32(a,uint32(l2)+4)
k=int32(*_u8(a,uint32(l1)+1))
l=int32(*_u8(a,uint32(l0)+16))
e=j|base.B2i32(k==l)
*_i32(a,uint32(l2)+4)=e
f=int32(*_i8(a,uint32(l0)+17))
if f<=0{}else{n=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(l2))=d|base.B2i32(n==f&255)
o=int32(*_u8(a,uint32(l1)+1))
p=int32(*_u8(a,uint32(l0)+17))
*_i32(a,uint32(l2)+4)=e|base.B2i32(o==p)
}
}
return
}
func Fn29622(m*base.Module,l0 int32,l1 float64){a:=m.M
var c,d int32
var b float64
var e,f int64
if l0!=0{c= *_i32(a,uint32(l0))
b=float64(0.5)
*_i32(a,uint32(l0))=c+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l1,base.F64_convert_i32_s(c)),b))
e= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=e+base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(l1,base.F64_convert_i64_s(e)),b))
f= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=f+base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(l1,base.F64_convert_i64_s(f)),b))
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l1,base.F64_convert_i32_s(d)),b))
}else{}
return
}
func Fn29628(m*base.Module,l0 int32)int32{d:=m.M
var b,c,f,a,g,h,e int32
b=int32(*(*int8)(unsafe.Add(d,uint32(l0))))
c=int32(*(*int8)(unsafe.Add(d,uint32(l0)+1)))
if c<=0{e=b
goto a
}
f=5
if base.B2i32(b<f)&base.B2i32(uint32(f)<=uint32(c))!=0{goto b
}
a=0
d:if a==9{goto b
}
g=int32(*(*uint8)(unsafe.Add(d,uint32(a)+uint32(_consts[210]))))
if g==b&255{goto e
}
c:a=a+1
goto d
a:return base.I32_extend8_s(e)
b:e=c<<2+b-13
goto a
f:e=a+20
goto a
e:h=int32(*(*uint8)(unsafe.Add(d,uint32(a)+uint32(_consts[211]))))
if h==c&255{goto f
}
goto c
goto c
}
func Fn29696(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,j,b,c,d,f,k,l,h,g,i int32
var n,o int64
e=0
j= *_i32(a,uint32(l0))
if j==e{i=e
}else{b=e
c=l0+496
d=448
f=l0+4
for{if d==480{i=b
break
}
k= *_i32(a,uint32(c))
if k==0{g=b
}else{l= *_i32(a,uint32(c-16))
if l!=l1{g=b
}else{h=l0+d
n= *_i64(a,uint32(h)+8)
*_i64(a,uint32(l2)+8)=n
o= *_i64(a,uint32(h))
*_i64(a,uint32(l2))=o
g=f
}
}
b=g
c=c+4
d=d+16
f=f+148
continue
break
}
}
return i
}
func Fn29716(m*base.Module,l0 int32,l1 float64,l2 int32)int32{k:=m.M
var c,l,n,d,o,B,p,a,e,q,r,f,s,C,t,u int32
var g,b,h,v,w,i,x,D,y,j,z int32
var A float64
switch l2-8{case 0:c=25073424
goto a
default:p=65535
case 2:goto f
case 4:goto g
}
h:A=base.F64_mul(l1,base.F64_convert_i32_s(base.I32_extend16_s(p)))
if base.F64_lt(l1,float64(1))!=0{goto i
}
u=255
if l0<=u{goto j
}
g=l0
k:b=l0
l:if b==g{z=g
goto e
}
switch l2-8{case 0:h=25073424
goto b
default:y=65535
case 2:goto m
case 4:goto n
}
o:if base.F64_le(A,base.F64_convert_i32_s(base.I32_extend16_s(y)))!=0{j=b
goto c
}
b=b+1
goto l
a:l=l0+0
n=0
if n<l{goto p
}
d=n
q:if 255<=d{goto r
}
o=d
s:B=int32(*(*uint16)(unsafe.Add(k,uint32(c+o<<1))))
p=B
goto h
g:c=25074448
goto a
f:c=25073936
goto a
p:d=l
goto q
r:o=255
goto s
e:return z
c:z=j
goto e
i:a=l0
t:if a<=0{j=a
goto c
}
switch l2-8{case 0:e=25073424
goto d
default:t=65535
case 2:goto u
case 4:goto v
}
w:if base.F64_ge(A,base.F64_convert_i32_s(base.I32_extend16_s(t)))!=0{j=a
goto c
}
a=a-1
goto t
d:q=a+0
r=0
if r<q{goto x
}
f=r
y:if 255<=f{goto z
}
s=f
A:C=int32(*(*uint16)(unsafe.Add(k,uint32(e+s<<1))))
t=C
goto w
v:e=25074448
goto d
u:e=25073936
goto d
x:f=q
goto y
z:s=255
goto A
j:g=u
goto k
b:v=b+0
w=0
if w<v{goto B
}
i=w
C:if 255<=i{goto D
}
x=i
E:D=int32(*(*uint16)(unsafe.Add(k,uint32(h+x<<1))))
y=D
goto o
n:h=25074448
goto b
m:h=25073936
goto b
B:i=v
goto C
D:x=255
goto E
}
func Fn29783(m*base.Module,l0 int32,l1 int32)int32{k:=m.M
var a,i,f,g,d,b,e,c,j,h int32
_=i
a=base.I32_div_s(l1<<16,l0)
if a< -72302{goto c
}
if a< -3193{goto d
}
i=base.B2i32(a<59426)
if a<59426{goto e
}
f=31
f:if a<59426{goto g
}
g=24
h:d=f
b=g
a:e=b<<2+25620608
c=b
i:if uint32(d)<uint32(c){goto j
}
j= *(*int32)(unsafe.Add(k,uint32(e)))
if a<=j{h=c
goto b
}
e=e+4
c=c+1
goto i
c:d=7
b=0
goto a
d:d=15
b=8
goto a
e:f=23
goto f
g:g=16
goto h
k:return h
b:goto k
j:h=31
goto b
}
func Fn29812(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,g,f,c,d int32
var b int64
e=0
*_i32(a,uint32(l0)+20)=e
*_i32(a,uint32(l0))=e
*_i64(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+8)=386547056640
b=base.I64_extend_i32_s(l2)*base.I64_extend_i32_s(l1)
g=base.B2i32(921599<b)
*_i32(a,uint32(l0)+4)=g
if 921599<b{goto a
}
if b<230400{d=90
goto b
}
c=115
c: *_i32(a,uint32(l0)+12)=c
d=c
b: *_i32(a,uint32(l0)+32)=15
*_i32(a,uint32(l0)+16)=int32(uint32(d)>>1)+d
return
a:if 2073599<b{goto d
}
f=140
e:c=f
goto c
d:f=200
goto e
}
func Fn29894(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,c,i,j,d,k,l,b int32
e=int32(*_u8(a,uint32(l0+95)))
f=int32(*_u8(a,uint32(l0-29)))
g=int32(*_u8(a,uint32(l0+63)))
h=int32(*_u8(a,uint32(l0-30)))
c=31
i=int32(*_u8(a,uint32(l0+c)))
j=int32(*_u8(a,uint32(l0-c)))
d=32
k=int32(*_u8(a,uint32(l0-d)))
l=int32(*_u8(a,uint32(l0-1)))
b=int32(uint32((e+(f+(g+(h+(i+(j+(k+l))))))+4)&65528)>>3)*16843009
*_i32(a,uint32(l0+96))=b
*_i32(a,uint32(l0- -64))=b
*_i32(a,uint32(l0+d))=b
*_i32(a,uint32(l0))=b
return
}
func Fn29913(m*base.Module,l0 int32){b:=m.M
var a int64
a= -9187201950435737472
*(*int64)(unsafe.Add(b,uint32(l0)+224))=a
*(*int64)(unsafe.Add(b,uint32(l0)+192))=a
*(*int64)(unsafe.Add(b,uint32(l0)+160))=a
*(*int64)(unsafe.Add(b,uint32(l0)+128))=a
*(*int64)(unsafe.Add(b,uint32(l0)+96))=a
*(*int64)(unsafe.Add(b,uint32(l0)+64))=a
*(*int64)(unsafe.Add(b,uint32(l0)+32))=a
*(*int64)(unsafe.Add(b,uint32(l0)))=a
return
}
func Fn29918(m*base.Module){a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[212]))
c= *(*int32)(unsafe.Add(a,_consts[213]))
if b!=c{*(*int32)(unsafe.Add(a,_consts[214]))=18883
*(*int32)(unsafe.Add(a,_consts[215]))=18884
*(*int32)(unsafe.Add(a,_consts[216]))=18885
*(*int32)(unsafe.Add(a,_consts[217]))=18886
*(*int32)(unsafe.Add(a,_consts[218]))=18887
*(*int32)(unsafe.Add(a,_consts[219]))=18888
*(*int32)(unsafe.Add(a,_consts[220]))=18889
*(*int32)(unsafe.Add(a,_consts[213]))=b
*(*int32)(unsafe.Add(a,_consts[221]))=0
}else{}
return
}
func Fn29955(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,h,d,e,i,j,k,l,n,f,o,g,p int32
if 0<l2{b=l0
c=l1
h=l2
d=l3
for{e=4
i=c+e
j= *_i32(a,uint32(i))
k= *_i32(a,uint32(c))
l=1
n=int32(uint32(j^k)>>(uint(l)%32))&2139062143+k&j
f= -16711936
o= *_i32(a,uint32(b))
g=16711935
*_i32(a,uint32(d))=(n&f+o&f)&f|(n&g+o&g)&g
p=h-l
if p!=0{b=b+e
c=i
h=p
d=d+e
continue
}
break
break
}
}else{}
return
}
func Fn30156(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,p,G,b,H,I,q,J,r,s,t,u,v,d,w int32
var K,c,x,e,y,f,g,h,i,L,N,z,O,A,B,P int32
var Q,R,C,j,S,D,k,E,l,T,U int32
var F int64
n= *_i32(a,uint32(l0))
o=n*l2>>8
if l1!=0{goto d
}
b=o
e: *_i32(a,uint32(l0))=b
if 126<b{goto a
}
H=int32(*_u8(a,uint32(b)+uint32(_consts[222])))
*_i32(a,uint32(l0))=H
I= *_i32(a,uint32(l0)+4)
q=int32(*_u8(a,uint32(b)+uint32(_consts[223])))
*_i32(a,uint32(l0)+4)=I<<(uint(q)%32)
J= *_i32(a,uint32(l0)+12)
r=q+J
*_i32(a,uint32(l0)+12)=r
if r<=0{goto a
}
s= *_i32(a,uint32(l0)+12)
t=8
*_i32(a,uint32(l0)+12)=s-t
u= *_i32(a,uint32(l0)+4)
v=s+t
d=u>>(uint(v)%32)
*_i32(a,uint32(l0)+4)=u-d<<(uint(v)%32)
w=255
if d&w!=w{goto f
}
U= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=U+1
a:return l1
d:p=o+1
G= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=p+G
b=n-p
goto e
f:K= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+20)
F=base.I64_extend_i32_u(K+1)+base.I64_extend_i32_u(c)
if 4294967296<=uint64(F){goto g
}
x= *_i32(a,uint32(l0)+24)
e=base.I32_wrap_i64(F)
if uint32(x)<uint32(e){goto h
}
i:z=d&256
if z==0{goto b
}
if c==0{goto b
}
O= *_i32(a,uint32(l0)+16)
A=1
B=O+c-A
P=int32(*_u8(a,uint32(B)))
Q=P+A
*_u8(a,uint32(B))=uint8(Q)
b:R= *_i32(a,uint32(l0)+8)
if 0<R{goto j
}
l=c
k:T= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(T+l))=uint8(d)
*_i32(a,uint32(l0)+20)=l+1
goto a
g: *_i32(a,uint32(l0)+28)=1
goto a
h:y=x<<1
if uint32(e)<uint32(y){goto l
}
f=e
m:if uint32(f)<=1024{goto n
}
g=f
o:h=Fn30193(m,1,g)
a=m.M
if h==0{goto p
}
i= *_i32(a,uint32(l0)+20)
if i==0{goto c
}
if i==0{goto c
}
L= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,h,L,i)
c:N= *_i32(a,uint32(l0)+16)
Fn38023(m,N)
a=m.M
*_i32(a,uint32(l0)+24)=g
*_i32(a,uint32(l0)+16)=h
goto i
l:f=y
goto m
n:g=1024
goto o
p: *_i32(a,uint32(l0)+28)=1
goto a
j:if z!=0{goto q
}
C= -1
r:j=c
s:S= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(S+j))=uint8(C)
D= *_i32(a,uint32(l0)+8)
k=1
*_i32(a,uint32(l0)+8)=D-k
E=j+k
if k<D{j=E
goto s
}
l=E
goto k
q:C=0
goto r
}
func Fn30162(m*base.Module,l0 int32){a:=m.M
var ac,x,ad,f,ae,af,y,z,A,B,C,D,d,E,ag,b int32
var F,g,G,h,i,j,k,ah,ai,H,aj,I,J,ak,al,am int32
var K,l,an,L,n,N,o,ao,ap,O,P,Q,e,R,aq,c int32
var S,p,T,q,r,s,t,ar,as,U,at,V,W,au,av,aw int32
var X,u,ax,Y,v,Z,w,ay,az int32
var aa,ab int64
ac= *_i32(a,uint32(l0)+12)
x=int32(1)<<(uint(8-ac)%32)
g:ad= *_i32(a,uint32(l0))
f=ad>>1
*_i32(a,uint32(l0))=f
if 126<f{goto a
}
ae=int32(*_u8(a,uint32(f)+uint32(_consts[222])))
*_i32(a,uint32(l0))=ae
af= *_i32(a,uint32(l0)+4)
y=1
*_i32(a,uint32(l0)+4)=af<<(uint(y)%32)
z= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=z+y
if z<0{goto a
}
A= *_i32(a,uint32(l0)+12)
B=8
*_i32(a,uint32(l0)+12)=A-B
C= *_i32(a,uint32(l0)+4)
D=A+B
d=C>>(uint(D)%32)
*_i32(a,uint32(l0)+4)=C-d<<(uint(D)%32)
E=255
if d&E!=E{goto h
}
ap= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=ap+1
a:O=int32(uint32(x)>>1)
if O!=0{x=O
goto g
}
*_i32(a,uint32(l0)+12)=0
P=8
*_i32(a,uint32(l0)+12)= -8
Q= *_i32(a,uint32(l0)+4)
e=Q>>(uint(P)%32)
*_i32(a,uint32(l0)+4)=Q-e<<(uint(P)%32)
R=255
if e&R!=R{goto i
}
az= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=az+1
b:return
h:ag= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(l0)+20)
aa=base.I64_extend_i32_u(ag+1)+base.I64_extend_i32_u(b)
if 4294967296<=uint64(aa){goto j
}
F= *_i32(a,uint32(l0)+24)
g=base.I32_wrap_i64(aa)
if uint32(F)<uint32(g){goto k
}
l:H=d&256
if H==0{goto c
}
if b==0{goto c
}
aj= *_i32(a,uint32(l0)+16)
I=1
J=aj+b-I
ak=int32(*_u8(a,uint32(J)))
al=ak+I
*_u8(a,uint32(J))=uint8(al)
c:am= *_i32(a,uint32(l0)+8)
if 0<am{goto m
}
o=b
n:ao= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(ao+o))=uint8(d)
*_i32(a,uint32(l0)+20)=o+1
goto a
j: *_i32(a,uint32(l0)+28)=1
goto a
k:G=F<<1
if uint32(g)<uint32(G){goto o
}
h=g
p:if uint32(h)<=1024{goto q
}
i=h
r:j=Fn30193(m,1,i)
a=m.M
if j==0{goto s
}
k= *_i32(a,uint32(l0)+20)
if k==0{goto d
}
if k==0{goto d
}
ah= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,j,ah,k)
d:ai= *_i32(a,uint32(l0)+16)
Fn38023(m,ai)
a=m.M
*_i32(a,uint32(l0)+24)=i
*_i32(a,uint32(l0)+16)=j
goto l
o:h=G
goto p
q:i=1024
goto r
s: *_i32(a,uint32(l0)+28)=1
goto a
m:if H!=0{goto t
}
K= -1
u:l=b
v:an= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(an+l))=uint8(K)
L= *_i32(a,uint32(l0)+8)
n=1
*_i32(a,uint32(l0)+8)=L-n
N=l+n
if n<L{l=N
goto v
}
o=N
goto n
t:K=0
goto u
i:aq= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+20)
ab=base.I64_extend_i32_u(aq+1)+base.I64_extend_i32_u(c)
if 4294967296<=uint64(ab){goto w
}
S= *_i32(a,uint32(l0)+24)
p=base.I32_wrap_i64(ab)
if uint32(S)<uint32(p){goto x
}
y:U=e&256
if U==0{goto e
}
if c==0{goto e
}
at= *_i32(a,uint32(l0)+16)
V=1
W=at+c-V
au=int32(*_u8(a,uint32(W)))
av=au+V
*_u8(a,uint32(W))=uint8(av)
e:aw= *_i32(a,uint32(l0)+8)
if 0<aw{goto z
}
w=c
A:ay= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(ay+w))=uint8(e)
*_i32(a,uint32(l0)+20)=w+1
goto b
w: *_i32(a,uint32(l0)+28)=1
goto b
x:T=S<<1
if uint32(p)<uint32(T){goto B
}
q=p
C:if uint32(q)<=1024{goto D
}
r=q
E:s=Fn30193(m,1,r)
a=m.M
if s==0{goto F
}
t= *_i32(a,uint32(l0)+20)
if t==0{goto f
}
if t==0{goto f
}
ar= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,s,ar,t)
f:as= *_i32(a,uint32(l0)+16)
Fn38023(m,as)
a=m.M
*_i32(a,uint32(l0)+24)=r
*_i32(a,uint32(l0)+16)=s
goto y
B:q=T
goto C
D:r=1024
goto E
F: *_i32(a,uint32(l0)+28)=1
goto b
z:if U!=0{goto G
}
X= -1
H:u=c
I:ax= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(ax+u))=uint8(X)
Y= *_i32(a,uint32(l0)+8)
v=1
*_i32(a,uint32(l0)+8)=Y-v
Z=u+v
if v<Y{u=Z
goto I
}
w=Z
goto A
G:X=0
goto H
}
func Fn30788(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,l,n,o,b,h,i,f,j,p,q,r,g,s,t,u int32
var k,c,d int32
e=0
l=m.G0
n=m.G4
if l-n<65536{goto b
}
o=m.G0
b=o-16
m.G0=b
h=0
if l0==h{c=e
d=h
goto a
}
i=0
f= *_i32(a,uint32(l0)+92)
if f==i{c=e
d=i
goto a
}
j=0
p= *_i32(a,uint32(l0)+16)
if p==j{c=e
d=j
goto a
}
*_i32(a,uint32(b)+12)=l1
c:q= *_i32(a,uint32(f)+12)
r= *_i32(a,uint32(q)+16)
g=m.T0[r].(func(*base.Module,int32,int32)int32)(m,f,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
t= *_i32(a,uint32(l0)+16)
if uint32(t)<=uint32(g){goto c
}
u= *_i32(a,uint32(b)+12)
if g!=0{goto e
}
k=0
f:c=g
d=k
a:if l2!=0{goto g
}
h:m.G0=b+16
return d
b:base.Wasm_trap_unreachable()
for{}
d:return 0
e:k=u
goto f
g: *_i32(a,uint32(l2))=c
goto h
}
func Fn31021(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,i,j,k,b,l,c,f,n,o,p,g,q,r,s,d int32
var h,t int32
e=0
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
b= *_i32(a,uint32(l0)+760)
l= *_i32(a,uint32(b)+1188)
c=int32(*_u16(a,uint32(l+l1<<1)))
if c==65535{d=e
goto a
}
if 391<=uint32(c){goto c
}
g= *_i32(a,uint32(b)+3080)
if g==0{d=e
goto a
}
q= *_i32(a,uint32(g)+20)
r=m.T0[q].(func(*base.Module,int32)int32)(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
d=r
a:h=d
e:t=m.G0
m.G0=t+32
return h
b:base.Wasm_trap_unreachable()
for{}
c:f=c-391
n= *_i32(a,uint32(b)+1356)
if uint32(n)<=uint32(f){d=e
goto a
}
o= *_i32(a,uint32(b)+1360)
p= *_i32(a,uint32(o+f<<2))
h=p
goto e
d:return 0
}
func Fn31066(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,b,k,c,l,d,n,e,o,p,q,r,f,g int32
var s int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
b= *_i32(a,uint32(l0)+600)
if b==0{goto d
}
k=int32(*_u8(a,uint32(l0)+9))
if k&1!=0{goto a
}
c= *_i32(a,uint32(l0)+760)
if c==0{goto a
}
l=int32(*_u8(a,uint32(c)+32))
if l==0{goto a
}
d=int32(*_u16(a,uint32(c)+3116))
if d==0{goto a
}
n= *_i32(a,uint32(b))
e=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l0,d)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if e!=0{f=e
goto e
}
a:p= *_i32(a,uint32(b)+16)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
f=q
e:g=f
f:s=m.G0
m.G0=s+32
return g
c:base.Wasm_trap_unreachable()
for{}
d:g=11
goto f
b:return 0
}
func Fn31070(m*base.Module,l0 int32)int32{a:=m.M
var n,o,p,f,q,r,s,c,g,h,d,i,t,u,v,j int32
var b,k,w,l,x,y,z,e,A int32
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
f= *_i32(a,uint32(l0)+760)
q=int32(*_u8(a,uint32(l0)+8))
if q&8==0{goto a
}
r= *_i32(a,uint32(l0)+580)
if r==0{goto a
}
s= *_i32(a,uint32(l0)+96)
c= *_i32(a,uint32(s)+4)
if c==0{goto f
}
g= *_i32(a,uint32(c)+16)
if g==0{goto g
}
h=c+20
d=h
h:i= *_i32(a,uint32(d))
t= *_i32(a,uint32(i))
u= *_i32(a,uint32(t)+8)
v=Fn37990(m,u,8482298)
a=m.M
if v==0{goto i
}
j=d+4
if uint32(j)<uint32(h+g<<2){d=j
goto h
}
b=0
b:k=Fn30793(m,b,8936335,0)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
if k==0{goto a
}
l= *_i32(a,uint32(k))
if l==0{goto a
}
x=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
e=x
d:A=m.G0
m.G0=A+32
return e
e:base.Wasm_trap_unreachable()
for{}
a:if f==0{goto j
}
z= *_i32(a,uint32(f)+1348)
e=z
goto d
f:b=0
goto b
g:b=0
goto b
i:b=i
goto b
c:return 0
j:e=0
goto d
}
func Fn31073(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,g,h,d,s,t,e,i,j,f,k,u,v,w int32
var l,c,n,x,o,y,z,b,A int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
g=150
h= *_i32(a,uint32(l0)+12)
if h==25728240{b=g
goto a
}
if h==25728280{b=g
goto a
}
d=0
s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(s)+96)
e= *_i32(a,uint32(t)+4)
if e==d{goto e
}
i= *_i32(a,uint32(e)+16)
if i==0{goto f
}
j=e+20
f=j
g:k= *_i32(a,uint32(f))
u= *_i32(a,uint32(k))
v= *_i32(a,uint32(u)+8)
w=Fn37990(m,v,8482298)
a=m.M
if w==0{goto h
}
l=f+4
if uint32(l)<uint32(j+i<<2){f=l
goto g
}
c=0
b:n=Fn30793(m,c,8559672,0)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
if n==0{b=d
goto a
}
o= *_i32(a,uint32(n))
if o==0{b=d
goto a
}
y=m.T0[o].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
b=y
a:A=m.G0
m.G0=A+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:c=0
goto b
f:c=0
goto b
h:c=k
goto b
c:return 0
}
func Fn31206(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,c,j,k,b,l,n,o,d int32
e= *_i32(a,uint32(l1)+168)
if uint32(e)<uint32(l0+4){goto c
}
d:g= *_i32(a,uint32(l1)+168)
h=int32(*_u8(a,uint32(l0)+3))
i=int32(*_u8(a,uint32(l0)+2))
c=h|i<<8
if base.B2i32(uint32(l0+c)<=uint32(g))&base.B2i32(261<uint32(c))==0{goto e
}
f:k= *_i32(a,uint32(l1)+172)
if k!=0{goto g
}
h:return 0
c:Fn30746(m,l1,8)
a=m.M
f=m.ExcPending
if f==0{goto d
}
a:return 0
e:Fn30746(m,l1,8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto f
g:b=0
i:l= *_i32(a,uint32(l1)+180)
n=int32(*_u8(a,uint32(b+(l0+6))))
if uint32(l)<=uint32(n){goto j
}
b:d=b+1
if d!=256{b=d
goto i
}
goto h
j:Fn30746(m,l1,16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn31370(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,n,f,g,o,p,c,b,d,h,i,j,k,l int32
var q int64
e=Fn31362(m,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
if e!=0{}else{f= *_i32(a,uint32(l1)+24)
if f<=0{}else{g= *_i32(a,uint32(l1)+28)
o= *_i32(a,uint32(l2)+4)
p= *_i32(a,uint32(l2)+8)
c=o
b=g
d=p
for{q= *_i64(a,uint32(b+16))
*_i64(a,uint32(c))=q
h=2
i=int32(*_u16(a,uint32(b)))
if i&h!=0{j=h
}else{j=1
}
if i&1!=0{k=0
}else{k=j
}
*_u8(a,uint32(d))=uint8(k)
l=b+40
if uint32(l)<uint32(g+f*40){c=c+8
b=l
d=d+1
continue
}
break
break
}
}
}
return e
}
func Fn31438(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,j,k,d,b,l,n,c,o,e,p,f,q,g,r,h int32
i=base.I32_div_s(l0,int32(-4))
if l1!=0{j= *_i32(a,uint32(l3))
k= *_i32(a,uint32(l3)+4)
d=l1
b=l2
for{l=int32(*_u16(a,uint32(b)+2))
if l!=0{n=int32(*_u8(a,uint32(b)+4))
c=0
for{o=int32(*_u16(a,uint32(b)))
e=j+k*i+int32(uint32(c+o)>>2)
p=int32(*_u8(a,uint32(e)))
f=int32(uint32(n+8)>>4)+p
q=f-int32(uint32(f)>>8)
*_u8(a,uint32(e))=uint8(q)
g=c+1
r=int32(*_u16(a,uint32(b)+2))
if uint32(g)<uint32(r){c=g
continue
}
break
break
}
}else{}
h=d-1
if h!=0{d=h
b=b+6
continue
}
break
break
}
}else{}
return
}
func Fn31474(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,g,c,h,i,d,j,k int32
e=Fn37990(m,l1,9089443)
a=m.M
if e==0{b= *_i32(a,uint32(l2))
if uint32(b-33)<4294967265{return 6
}
*_i32(a,uint32(l0)+64)=b
return 0
}
f=Fn37990(m,l1,8750367)
a=m.M
if f==0{g= *_i32(a,uint32(l2))
c=0
*_u8(a,uint32(l0)+68)=uint8(base.B2i32(g!=c))
return c
}
h=Fn37990(m,l1,8424742)
a=m.M
if h==0{i= *_i32(a,uint32(l2))
d=0
*_u8(a,uint32(l0)+69)=uint8(base.B2i32(i!=d))
return d
}
j=Fn37990(m,l1,8559698)
a=m.M
if j!=0{return 12
}
k=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(l0)+70)=uint8(k)
return 0
}
func Fn31527(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,b,c,i,d,j,k,l,n,o int32
var p,q int64
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+8)
if b!=0{goto b
}
c:d= *_i32(a,uint32(l0)+1512)
if d!=0{goto d
}
e:o=m.G0
m.G0=o+32
return
a:base.Wasm_trap_unreachable()
for{}
b:c= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+124)=i
p= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+116)=p
q= *_i64(a,uint32(c))
*_i64(a,uint32(b)+108)=q
goto c
d:j= *_i32(a,uint32(l0)+1508)
m.T0[d].(func(*base.Module,int32))(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
l= *_i32(a,uint32(l0)+1508)
Fn30730(m,h,l)
a=m.M
n=m.ExcPending
if n==0{*_i32(a,uint32(l0)+1508)=0
goto e
}
f:return
}
func Fn31544(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,j,k,d,l,b,n,o,e,f,g,p,q,r,s int32
var h int32
c= *_i32(a,uint32(l0)+12)
i=int32(*_u16(a,uint32(c)+22))
j=int32(*_u16(a,uint32(c)+58))
k= *_i32(a,uint32(c)+4)
if uint32(k)<uint32(i+j+1){goto a
}
b:b= *_i32(a,uint32(l0)+20)
n=int32(*_u8(a,uint32(l0)+65))
if n!=0{goto c
}
d:r=int32(*_u16(a,uint32(b)+2))
s=r+1
*_u16(a,uint32(b)+2)=uint16(s)
h=0
e:return h
a:d=Fn30733(m,c,1,0)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
if d!=0{h=d
goto e
}
goto b
f:return 0
c:o= *_i32(a,uint32(b)+4)
e=int32(*_u16(a,uint32(b)+2))
f=o+e<<3
g=10
*_i32(a,uint32(f)+4)=l2>>(uint(g)%32)
*_i32(a,uint32(f))=l1>>(uint(g)%32)
p= *_i32(a,uint32(b)+8)
q=1
*_u8(a,uint32(e+p))=uint8(q)
goto d
}
func Fn31581(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,i,j,k,f,l,g,n,b,c,d,o,p,q,h int32
if 255<uint32(l1){goto a
}
e= *_i32(a,uint32(l0)+604)
i= *_i32(a,uint32(e)+24)
j=int32(*_u16(a,uint32(i+l1<<1)))
k= *_i32(a,uint32(e)+20)
f=m.T0[k].(func(*base.Module,int32)int32)(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
g= *_i32(a,uint32(l0)+584)
if g==0{goto a
}
n= *_i32(a,uint32(l0)+580)
b=0
c=n
d:d= *_i32(a,uint32(c))
if d==0{goto b
}
o=int32(*_u8(a,uint32(d)))
p=int32(*_u8(a,uint32(f)))
if o!=p{goto b
}
q=Fn37990(m,d,f)
a=m.M
if q!=0{goto b
}
return b
a:return-1
c:return 0
b:h=b+1
if g!=h{b=h
c=c+4
goto d
}
goto a
goto a
}
func Fn31599(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,l,n,c,d,g,h,i,j,k int32
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1))
if e<b{goto a
}
if b<e{goto b
}
if 0<b{goto c
}
d:return 0
a:return 1
b:return-1
c:f=b<<2-4
l= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l1)+12)
c=f+l
d=n+f
g=b
e:h= *_i32(a,uint32(c))
i= *_i32(a,uint32(d))
if uint32(i)<uint32(h){goto f
}
if uint32(h)<uint32(i){goto g
}
j=4
k=g-1
if k!=0{c=c-j
d=d-j
g=k
goto e
}
goto d
f:return 1
g:return-1
}
func Fn31629(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,b,h,C,i,j,k,D,l,n,o,p,E,q,F,r int32
var G,c,s,t,H,I,f,g,u,v,w,x,y,d,z,J int32
var e,K,A int32
B=m.G0
b=B-16
m.G0=b
h=Fn31608(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if h==0{goto e
}
A=h
f:m.G0=b+16
return A
a:return 0
e:i= *_i32(a,uint32(l1))
if i==0{goto g
}
j=i-1
k=j*28
D= *_i32(a,uint32(l1)+12)
l= *_i32(a,uint32(D+j<<2))
if l!=0{goto h
}
n=k
i:o=n
d:p=Fn31603(m,l0,o,b,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if p!=0{e=p
goto b
}
q=Fn31618(m,b,l2,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if q!=0{e=q
goto b
}
r=Fn31625(m,l0,b,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if r!=0{e=r
goto b
}
c= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l1))
if s<c{goto j
}
if c<s{goto k
}
if 0<c{goto l
}
m:d=0
c:if d== -1{goto n
}
z=Fn31639(m,l0,l1,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if z==0{goto d
}
e=z
b:Fn31597(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
A=e
goto f
g:o=0
goto d
h:n=k-base.I32_clz(l)+32
goto i
j:d=1
goto c
k:d= -1
goto c
l:t=c<<2-4
H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(l1)+12)
f=t+H
g=I+t
u=c
o:v= *_i32(a,uint32(f))
w= *_i32(a,uint32(g))
if uint32(w)<uint32(v){goto p
}
if uint32(v)<uint32(w){goto q
}
x=4
y=u-1
if y!=0{f=f-x
g=g-x
u=y
goto o
}
goto m
p:d=1
goto c
q:d= -1
goto c
n:e=0
goto b
}
func Fn31645(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,h,b,i,j,k,f,l,n,o,p,d,g,q,c int32
e=0
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l1))
if e<i{c=e
}else{j=int32(*_i8(a,uint32(l0+101)))
k=int32(*_i8(a,uint32(l0+119)))
if k<j{f=1
}else{f=19
}
if f==19{l=int32(*_i8(a,uint32(l0)+119))
if l<=0{c=1970
}else{n= *_i32(a,uint32(l0)+80)
c=n
}
}else{o=int32(*_i8(a,uint32(l0)+101))
if o<=0{d=2513
}else{p= *_i32(a,uint32(l0)+8)
d=p
}
*_i32(a,uint32(b)+12)=d
g=d+ -543
*_i32(a,uint32(b+12))=g
if 1^base.B2i32(g<d)!=0{*_i32(a,uint32(l1))=1
c=0
}else{q= *_i32(a,uint32(b)+12)
c=q
}
}
}
m.G0=b+16
return c
}
func Fn31699(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,c,d,e,h,i,b,j,f int32
g= *_i32(a,uint32(l2))
if g<=0{c=1
*_u8(a,uint32(l0)+102)=uint8(c)
*_u8(a,uint32(l0)+123)=uint8(c)
d=257
*_u16(a,uint32(l0)+105)=uint16(d)
*_u8(a,uint32(l0)+119)=uint8(c)
*_u16(a,uint32(l0)+100)=uint16(d)
e=int32(*_i8(a,uint32(l0)+156))
*_i32(a,uint32(l0)+12)=e
*_i32(a,uint32(l0)+96)=e
h=int32(*_i8(a,uint32(l0)+157))
*_i32(a,uint32(l0)+24)=h
i=int32(*_i16(a,uint32(l0)+158))
*_i32(a,uint32(l0)+28)=i
b= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+80)=b
j=base.B2i32(0<b)
*_i32(a,uint32(l0)+4)=j
if 0<b{f=b
}else{f=c-b
}
*_i32(a,uint32(l0)+8)=f
}else{}
return
}
func Fn31814(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,c,h,i,e,j,k,l,n,f,o,p,q,r,b int32
d=0
g= *_i32(a,uint32(l1))
if d<g{b=d
goto a
}
c=1
h=int32(*_i8(a,uint32(l0+101)))
i=int32(*_i8(a,uint32(l0+119)))
if i<h{goto c
}
e=19
d:if e==19{goto e
}
l=int32(*_i8(a,uint32(l0)+100))
if l<=0{goto b
}
n= *_i32(a,uint32(l0)+4)
switch n{case 0:goto f
case 1:goto b
default:}
*_i32(a,uint32(l1))=1
b=0
a:return b
c:e=c
goto d
e:j=int32(*_i8(a,uint32(l0)+119))
if j<=0{b=c
goto a
}
k= *_i32(a,uint32(l0)+80)
return k
b:q=int32(*_i8(a,uint32(l0)+101))
if q<=0{b=c
goto a
}
r= *_i32(a,uint32(l0)+8)
return r
f:f=0
o=int32(*_i8(a,uint32(l0)+101))
if o<=f{b=f
goto a
}
p= *_i32(a,uint32(l0)+8)
return 1-p
}
func Fn31911(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,b,v,w,x,y,z int32
_,_,_,_,_,_,_,_,_,_=c,e,g,i,k,n,p,r,t,y
c=Fn35521(m,l0+648)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn35521(m,l0+584)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn35521(m,l0+520)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn35521(m,l0+456)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35521(m,l0+372)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35521(m,l0+300)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35521(m,l0+236)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn35521(m,l0+172)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn35521(m,l0+108)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b= *_i32(a,uint32(l0)+32)
if b!=0{goto c
}
b:y=Fn32298(m,l0+12)
a=m.M
z=m.ExcPending
if z==0{return
}
a:return
c:v= *_i32(a,uint32(b))
w= *_i32(a,uint32(v)+4)
m.T0[w].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn32048(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var e,b,d,c,f,g int32
var h int64
var i float64
e= *_i32(a,uint32(l1))
if e<=0{goto a
}
b:return float64(0)
a:b=l0
c:d= *_i32(a,uint32(b)+24)
if d!=6{goto d
}
c= *_i32(a,uint32(b)+8)
if c==0{goto e
}
f=Fn15043(m,c,26254212,25852228,0)
a=m.M
g=m.ExcPending
if g!=0{goto f
}
if f!=0{b=c+8
goto c
}
g: *_i32(a,uint32(l1))=3
goto b
d:switch d-1{case 0:case 1,4:goto h
default:goto g
}
i= *_f64(a,uint32(b)+8)
return i
h:h= *_i64(a,uint32(b)+8)
return base.F64_convert_i64_s(h)
e: *_i32(a,uint32(l1))=7
return float64(0)
f:return float64(0)
}
func Fn32255(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,b,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l2))
if 0<f{goto d
}
b= *_i32(a,uint32(l1)+4)
if b==0{goto e
}
l= *_i32(a,uint32(b))
n= *_i32(a,uint32(l)+8)
m.T0[n].(func(*base.Module,int32,int32,int32))(m,l0,b,l2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g=2
*_u16(a,uint32(l0)+4)=uint16(g)
*_i32(a,uint32(l0))=26254004
Fn35503(m,l0)
a=m.M
h=m.ExcPending
if h==0{goto a
}
b:return
e:i=2
*_u16(a,uint32(l0)+4)=uint16(i)
*_i32(a,uint32(l0))=26254004
j= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l2))=j
Fn35503(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
goto a
}
func Fn32256(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,b,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l2))
if 0<f{goto d
}
b= *_i32(a,uint32(l1)+4)
if b==0{goto e
}
l= *_i32(a,uint32(b))
n= *_i32(a,uint32(l)+12)
m.T0[n].(func(*base.Module,int32,int32,int32))(m,l0,b,l2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g=2
*_u16(a,uint32(l0)+4)=uint16(g)
*_i32(a,uint32(l0))=26254004
Fn35503(m,l0)
a=m.M
h=m.ExcPending
if h==0{goto a
}
b:return
e:i=2
*_u16(a,uint32(l0)+4)=uint16(i)
*_i32(a,uint32(l0))=26254004
j= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l2))=j
Fn35503(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
goto a
}
func Fn32334(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,e,f,g,h,i,c,j int32
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l4))
if 0<e{goto a
}
f= *_i32(a,uint32(l1)+24)
if f!=4{goto b
}
g= *_i32(a,uint32(l4))
if 0<g{goto a
}
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=26254056
c=0
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=b+8
Fn32333(m,l0,c,c,i,c,h,b,l3,l4)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
a:m.G0=b+16
return l2
b: *_i32(a,uint32(l4))=1
goto a
c:return 0
}
func Fn32511(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n int32
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=25856816
Fn35503(m,l1)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
Fn35503(m,l1- -64)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn35503(m,l1+128)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn35503(m,l1+192)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35503(m,l1+256)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn35503(m,l1+320)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn35503(m,l1+384)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn35503(m,l1+448)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn35503(m,l1+512)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn35503(m,l1+576)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn35503(m,l1+640)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn35503(m,l1+704)
a=m.M
n=m.ExcPending
if n==0{return l0
}
a:return 0
}
func Fn32546(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,h,i,j,k,l,c,d,e,f,n,o,p,q,r int32
var s,t,u int32
_,_,_,_=i,n,q,t
g=m.G0
b=g-32
m.G0=b
h=int32(*_u8(a,uint32(l1)+8))
if h==0{goto e
}
*_i32(a,uint32(b)+28)=0
*_i64(a,uint32(b)+16)=0
k=int32(*_u8(a,uint32(l2)+4))
switch k{case 0:e=9844351
goto c
case 1:goto f
case 2:goto g
default:}
base.Wasm_trap_unreachable()
for{}
a:m.G0=b+32
return
e:i=Fn31828(m,l0,l1+12)
a=m.M
j=m.ExcPending
if j==0{goto a
}
b:return
d:n=Fn35198(m,f,b+16,4,b+28)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(b)+28)
if p<=0{goto h
}
t=Fn31830(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto a
c:f=e
goto d
f:e=l2+19
goto c
g:l= *_i32(a,uint32(l2)+28)
c= *_i32(a,uint32(l)+4)
if c!=0{goto i
}
d=9844351
j:f=d
goto d
i:d=c
goto j
h: *_i32(a,uint32(b)+12)=b+16
q=Fn31827(m,l0,b+12,l3)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=s
goto a
}
func Fn32585(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,b,c,g,h,i,d,j,k,l,n,e,o,p int32
_=l
f=m.G0
b=f+ -64
m.G0=b
c=Fn32080(m,l1,l2,l0+4,l4)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=int32(*_u8(a,uint32(l0)+268))
if h==1{goto b
}
e=c
c:o=Fn32080(m,l1,l3+e,l0+136,l4)
a=m.M
p=m.ExcPending
if p==0{m.G0=b- -64
return o+e
}
a:return 0
b:i=2
*_u16(a,uint32(b)+4)=uint16(i)
*_i32(a,uint32(b))=26254004
d=0
j=Fn32079(m,l1,l2+c,l3+c,b,d,d,d,l4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn35521(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=j+c
goto c
}
func Fn32669(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,g,b,h,i,c,j,k,l int32
_=k
d=1536
if l2&d==d{b=384
}else{if l2&1024!=0{b=224
}else{e=768
if l2&e==e{b=368
}else{if l2&512!=0{f=376
}else{f=216
}
if l2&256!=0{g=208
}else{g=f
}
b=g
}
}
}
h=b+l1
i= *_i32(a,uint32(h)+4)
c= *_i32(a,uint32(h))
if i==c{j=2
*_u16(a,uint32(l0)+4)=uint16(j)
*_i32(a,uint32(l0))=26254004
return
}
k=Fn35519(m,l0,l1+4,c,i-c)
a=m.M
l=m.ExcPending
if l!=0{return
}
return
}
func Fn32720(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,O,aj,ak,b,al,P,c,d,Q,R,S,v,w,k,T int32
var x,U,y,z,l,V,A,W,n,B,o,X,C,Y,D,Z int32
var e,f,g,j,am,E,p,q,F,aa,G,ab,ac,H,r,s int32
var I,ad,ae,af,J,t,K,ag,L,ah,ai,N,h,i int32
u=0
*_i32(a,uint32(l0)+8)=u
*_u16(a,uint32(l0)+4)=uint16(u)
*_i32(a,uint32(l0))=u
if l0==l1{goto c
}
O= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=O
aj= *_i32(a,uint32(l1))
if aj==0{goto c
}
if 0<O{goto c
}
ak=int32(*_i16(a,uint32(l1)+4))
b=Fn34278(m,ak+1)
a=m.M
al=m.ExcPending
if al!=0{goto i
}
*_i32(a,uint32(l0))=b
if b==0{goto j
}
P=int32(*_i16(a,uint32(l1)+4))
*_u16(a,uint32(l0)+4)=uint16(P)
c= *_i32(a,uint32(l1))
d=P+1
if(b^c)&3!=0{goto k
}
Q=0
R=base.B2i32(d!=Q)
if c&3==Q{goto l
}
if d==0{goto m
}
S=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b))=uint8(S)
if S==0{goto n
}
v=1
w=b+v
k=d-v
T=0
x=c+v
if x&3==T{goto d
}
if k==0{goto d
}
U=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(w))=uint8(U)
if U==0{h=k
i=w
goto a
}
y=2
z=b+y
l=d-y
V=0
A=c+y
if A&3==V{goto e
}
if l==0{goto e
}
W=int32(*_u8(a,uint32(A)))
*_u8(a,uint32(z))=uint8(W)
if W==0{h=l
i=z
goto a
}
n=3
B=b+n
o=d-n
X=0
C=c+n
if C&n==X{goto f
}
if o==0{goto f
}
Y=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(B))=uint8(Y)
if Y==0{h=o
i=B
goto a
}
D=4
Z=d-D
e=Z
f=b+D
g=c+D
j=base.B2i32(Z!=0)
b:if j==0{N=f
goto g
}
am=int32(*_u8(a,uint32(g)))
if am==0{goto o
}
if uint32(e)<4{r=e
s=f
I=g
goto h
}
E=e
p=f
q=g
p:F= *_i32(a,uint32(q))
aa= -2139062144
if(16843008-F|F)&aa!=aa{ad=E
ae=p
af=q
goto q
}
*_i32(a,uint32(p))=F
G=4
ab=p+G
ac=q+G
H=E-G
if 3<uint32(H){E=H
p=ab
q=ac
goto p
}
r=H
s=ab
I=ac
h:if r==0{N=s
goto g
}
ad=r
ae=s
af=I
q:J=ad
t=ae
K=af
r:ag=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(t))=uint8(ag)
if ag==0{goto s
}
L=1
ah=t+L
ai=J-L
if ai!=0{J=ai
t=ah
K=K+L
goto r
}
N=ah
g:h=0
i=N
a:if h!=0{goto t
}
c:return l0
i:return 0
j: *_i32(a,uint32(l0)+8)=7
return l0
k:r=d
s=b
I=c
goto h
l:e=d
f=b
g=c
j=R
goto b
m:e=d
f=b
g=c
j=R
goto b
n:h=d
i=b
goto a
d:e=k
f=w
g=x
j=base.B2i32(k!=T)
goto b
e:e=l
f=z
g=A
j=base.B2i32(l!=V)
goto b
f:e=o
f=B
g=C
j=base.B2i32(o!=X)
goto b
o:h=e
i=f
goto a
s:h=J
i=t
goto a
t:base.MemoryFill(m,i,int32(0),h)
goto c
}
func Fn32721(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,aj,N,ak,al,am,an,b,ao,O,c,d,P,Q,R,u int32
var v,k,S,w,T,x,y,l,U,z,V,n,A,o,W,B int32
var X,C,Y,e,f,g,j,ap,D,p,q,E,Z,F,aa,ab int32
var G,r,s,H,ac,ad,ae,I,t,J,af,K,ag,ah,L,h int32
var i int32
if l0==l1{goto c
}
ai=0
*_u16(a,uint32(l0)+4)=uint16(ai)
aj= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=aj
N= *_i32(a,uint32(l0))
if N!=0{goto i
}
j:al= *_i32(a,uint32(l1))
if al==0{goto c
}
am= *_i32(a,uint32(l1)+8)
if 0<am{goto c
}
an=int32(*_i16(a,uint32(l1)+4))
b=Fn34278(m,an+1)
a=m.M
ao=m.ExcPending
if ao!=0{goto k
}
*_i32(a,uint32(l0))=b
if b==0{goto l
}
O=int32(*_i16(a,uint32(l1)+4))
*_u16(a,uint32(l0)+4)=uint16(O)
c= *_i32(a,uint32(l1))
d=O+1
if(b^c)&3!=0{goto m
}
P=0
Q=base.B2i32(d!=P)
if c&3==P{goto n
}
if d==0{goto o
}
R=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b))=uint8(R)
if R==0{goto p
}
u=1
v=b+u
k=d-u
S=0
w=c+u
if w&3==S{goto d
}
if k==0{goto d
}
T=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(v))=uint8(T)
if T==0{h=k
i=v
goto a
}
x=2
y=b+x
l=d-x
U=0
z=c+x
if z&3==U{goto e
}
if l==0{goto e
}
V=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(y))=uint8(V)
if V==0{h=l
i=y
goto a
}
n=3
A=b+n
o=d-n
W=0
B=c+n
if B&n==W{goto f
}
if o==0{goto f
}
X=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(A))=uint8(X)
if X==0{h=o
i=A
goto a
}
C=4
Y=d-C
e=Y
f=b+C
g=c+C
j=base.B2i32(Y!=0)
b:if j==0{L=f
goto g
}
ap=int32(*_u8(a,uint32(g)))
if ap==0{goto q
}
if uint32(e)<4{r=e
s=f
H=g
goto h
}
D=e
p=f
q=g
r:E= *_i32(a,uint32(q))
Z= -2139062144
if(16843008-E|E)&Z!=Z{ac=D
ad=p
ae=q
goto s
}
*_i32(a,uint32(p))=E
F=4
aa=p+F
ab=q+F
G=D-F
if 3<uint32(G){D=G
p=aa
q=ab
goto r
}
r=G
s=aa
H=ab
h:if r==0{L=s
goto g
}
ac=r
ad=s
ae=H
s:I=ac
t=ad
J=ae
t:af=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(t))=uint8(af)
if af==0{goto u
}
K=1
ag=t+K
ah=I-K
if ah!=0{I=ah
t=ag
J=J+K
goto t
}
L=ag
g:h=0
i=L
a:if h!=0{goto v
}
c:return
i:Fn34280(m,N)
a=m.M
ak=m.ExcPending
if ak==0{*_i32(a,uint32(l0))=0
goto j
}
k:return
l: *_i32(a,uint32(l0)+8)=7
return
m:r=d
s=b
H=c
goto h
n:e=d
f=b
g=c
j=Q
goto b
o:e=d
f=b
g=c
j=Q
goto b
p:h=d
i=b
goto a
d:e=k
f=v
g=w
j=base.B2i32(k!=S)
goto b
e:e=l
f=y
g=z
j=base.B2i32(l!=U)
goto b
f:e=o
f=A
g=B
j=base.B2i32(o!=W)
goto b
q:h=e
i=f
goto a
u:h=I
i=t
goto a
v:base.MemoryFill(m,i,int32(0),h)
goto c
}
func Fn32992(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 float64,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var f,b,d,g,h,i,j,e,k,l,n,o,p,c int32
var q,r float64
_=i
f=m.G0
b=f-16
m.G0=b
d= *_i32(a,uint32(l0)+24)
if d==0{goto c
}
i=Fn33081(m,d,l1,l2,0,l4,l6,l7,l8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=1
k= *_i32(a,uint32(l2)+4)
if k==0{c=e
goto b
}
*_i32(a,uint32(b)+12)=0
q=Fn32048(m,l8,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+44)
r=m.T0[o].(func(*base.Module,int32,float64,float64)float64)(m,l0,q,l3)
a=m.M
Fn32050(m,l8,r)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=e
b:m.G0=b+16
return c
c:g=Fn32984(m,l0,l1,l2,l3,l4,l5,l6,l7,l8)
a=m.M
h=m.ExcPending
if h==0{c=g
goto b
}
a:return 0
}
func Fn33074(m*base.Module,l0 int32){a:=m.M
var b,e,c,h,i,j,k,g,d,l,n,o,f,p,q,r int32
var s,t,u int32
_=s
b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:return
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
func Fn33114(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,h,i,j,b,k,d,l,n,o,p,f,q,r,s,c int32
var t,g int32
_=n
e=Fn33113(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l1))
if i<=0{goto c
}
g=0
d:return g
a:return 0
c:j= *_i32(a,uint32(e)+16)
b=Fn34278(m,16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto e
}
n=Fn33103(m,b,j)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l1))
if 0<p{c=b
goto b
}
f= *_i32(a,uint32(b)+12)
if f<=0{c=b
goto b
}
*_i32(a,uint32(l1))=f
q= *_i32(a,uint32(b))
r= *_i32(a,uint32(q)+4)
m.T0[r].(func(*base.Module,int32))(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=0
b:Fn34825(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=c
goto d
e:d=0
l= *_i32(a,uint32(l1))
if d<l{c=d
goto b
}
*_i32(a,uint32(l1))=7
c=d
goto b
}
func Fn33152(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,c,b int32
d= *_i32(a,uint32(l3))
if d<=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0)+16)
b=c& -769
switch l1+1{case 0:goto c
default:case 17:goto d
case 25:goto e
case 26:goto f
}
*_i32(a,uint32(l3))=1
goto b
c: *_i32(a,uint32(l0)+16)=b|l2&768
return
f: *_i32(a,uint32(l0)+16)=c|768
return
e: *_i32(a,uint32(l0)+16)=b|512
return
d: *_i32(a,uint32(l0)+16)=b
return
}
func Fn33287(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,g,b,h,c,i,d,j,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
_=t
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g+ -64
m.G0=b
h= *_i32(a,uint32(l1)+192)
if h!=0{goto c
}
v=2
*_u16(a,uint32(l0)+4)=uint16(v)
*_i32(a,uint32(l0))=26254004
Fn35503(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:m.G0=b- -64
return
b:base.Wasm_trap_unreachable()
for{}
c:c=Fn35514(m,b,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= *_i32(a,uint32(l1)+192)
j=Fn35554(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(d))
n= *_i32(a,uint32(l)+36)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,d,j)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1))
r= *_i32(a,uint32(q)+168)
m.T0[r].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,o,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn35521(m,c)
a=m.M
u=m.ExcPending
if u==0{goto d
}
a:return
}
func Fn33323(m*base.Module,l0 int32)int32{b:=m.M
var i,j,k,a,l,e,c,n,o,p,q,f,r,s,t,u int32
var v,d int32
var w,x,g,y int64
var h float64
_=n
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
a=k-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+28))=0
l=m.G0
e=16
c=l-e
m.G0=c
n=Fn37732(m,c)
b=m.M
w= *(*int64)(unsafe.Add(b,uint32(c)))
x= *(*int64)(unsafe.Add(b,uint32(c)+8))
m.G0=c+e
g=1000
y=base.I64_div_s(x,g)
h=base.F64_convert_i64_s(w*g+y)
o= *(*int32)(unsafe.Add(b,uint32(l0)))
p= *(*int32)(unsafe.Add(b,uint32(o)+24))
m.T0[p].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,l0,h,0,a+24,a+20,a+28)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
f=1
r= *(*int32)(unsafe.Add(b,uint32(a)+20))
if r!=0{d=f
goto b
}
s=Fn33324(m,l0,h,0,a+8,a+4,a)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto e
}
c:d=0
b:m.G0=a+32
return d
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:u= *(*int32)(unsafe.Add(b,uint32(a)))
v= *(*int32)(unsafe.Add(b,uint32(u)+72))
if v!=0{d=f
goto b
}
goto c
goto c
}
func Fn33349(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,c,d,h,i,j,e,k,f,l,n,o int32
_,_=i,l
g= *_i32(a,uint32(l2))
if g<=0{goto c
}
d:return l1
c:b=int32(*_u16(a,uint32(l1)+4))
if b&1!=0{goto e
}
c=b&30
f: *_u16(a,uint32(l1)+4)=uint16(c)
d=l0+160
h=int32(*_u16(a,uint32(l0)+100))
if uint32(h)<=31{goto g
}
e=l0+96
k=int32(*_u16(a,uint32(l0)+164))
if 32<=uint32(k){goto h
}
a:l=Fn35515(m,l1,e,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
return l1
e:c=2
goto f
g:i=Fn35515(m,l1,d,0)
a=m.M
j=m.ExcPending
if j==0{return l1
}
b:return 0
i:Fn34831(m,f,d,e,l1,l2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto d
h:f= *_i32(a,uint32(l0)+224)
if f!=0{goto i
}
goto a
goto a
}
func Fn33540(m*base.Module,l0 int32)int32{a:=m.M
var d,c,u,g,l,v,n,h,w,x,i,j,y,k,o,b int32
var p,q,r,e,s,f,t int32
d= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0))
u= *_i32(a,uint32(c)+8)
g=int32(*_i16(a,uint32(c)+4))
if g<0{goto c
}
l=g>>5
d:if uint32(l)<=uint32(d){f=65535
goto b
}
v= *_i32(a,uint32(c)+16)
if g&2!=0{goto e
}
n=v
f:h=int32(*_u16(a,uint32(d<<1+n)))
if h&64512!=55296{f=h
goto b
}
w= *_i32(a,uint32(l0)+8)
if w<=d+1{f=h
goto b
}
x= *_i32(a,uint32(c)+8)
i=int32(*_i16(a,uint32(c)+4))
if i<0{goto g
}
j=i>>5
h:if uint32(j)<=uint32(d){e=65535
goto a
}
y= *_i32(a,uint32(c)+16)
if i&2!=0{goto i
}
k=y
j:o=k+d<<1
b=int32(*_u16(a,uint32(o)))
if b&63488!=55296{e=b
goto a
}
if b&1024==0{goto k
}
if d<=0{e=b
goto a
}
r=int32(*_u16(a,uint32(o-2)))
if r&64512!=55296{e=b
goto a
}
e=b+r<<10-56613888
a:s=e
l:return s
b:if f&63488==55296{goto m
}
t=f
n:return t
c:l=u
goto d
e:n=c+6
goto f
g:j=x
goto h
i:k=c+6
goto j
k:p=d+1
if p==j{e=b
goto a
}
q=int32(*_u16(a,uint32(k+p<<1)))
if q&64512!=56320{e=b
goto a
}
s=b<<10+q-56613888
goto l
m:t= -1
goto n
}
func Fn33687(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,b,g,h,i,j,e,k,l,n,o,p,f,q int32
_=h
c=0
*_u8(a,uint32(l0)+24)=uint8(c)
d= *_i32(a,uint32(l0)+20)
if d==c{goto e
}
e=d
f:k= *_i32(a,uint32(l3))
if 0<k{goto b
}
Fn35878(m,e,l1,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l3))
if 0<n{goto b
}
o= *_i32(a,uint32(l0)+20)
Fn35878(m,o,l2,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
e:b=Fn34278(m,24)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto g
}
j= *_i32(a,uint32(l3))
if 0<j{goto c
}
*_i32(a,uint32(l3))=7
c: *_i32(a,uint32(l0)+20)=b
e=b
goto f
a:return
g:h=Fn35870(m,b,l3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto c
b:f= *_i32(a,uint32(l0)+28)
if f!=0{goto h
}
d:return
h:m.T0[f].(func(*base.Module,int32))(m,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto d
goto d
}
func Fn33710(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,h,e,i,a,j,k,l,f,n,d int32
var g int64
c=0
h= *(*int32)(unsafe.Add(b,uint32(l1)))
if c<h{d=c
goto a
}
e=Fn34201(m)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
a=Fn34278(m,124)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
if e==0{goto c
}
if a==0{d=c
goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+104))=32
l=2
*(*uint16)(unsafe.Add(b,uint32(a)+8))=uint16(l)
*(*int32)(unsafe.Add(b,uint32(a)+100))=a+68
*(*int32)(unsafe.Add(b,uint32(a)+4))=26254004
*(*int32)(unsafe.Add(b,uint32(a)))=26274720
f=0
*(*int32)(unsafe.Add(b,uint32(a)+120))=f
*(*int32)(unsafe.Add(b,uint32(a)+116))=e
*(*int32)(unsafe.Add(b,uint32(a)+112))=f
*(*int32)(unsafe.Add(b,uint32(a)))=25886576
n= *(*int32)(unsafe.Add(b,uint32(e)+4))
*(*int32)(unsafe.Add(b,uint32(a)+108))=n
d=a
a:return d
b:return 0
c:if a==0{d=c
goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+104))=32
k=2
*(*uint16)(unsafe.Add(b,uint32(a)+8))=uint16(k)
*(*int32)(unsafe.Add(b,uint32(a)+100))=a+68
*(*int32)(unsafe.Add(b,uint32(a)+4))=26254004
*(*int32)(unsafe.Add(b,uint32(a)))=26274720
g=0
*(*int64)(unsafe.Add(b,uint32(a)+108))=g
*(*int32)(unsafe.Add(b,uint32(a)))=25886576
*(*int64)(unsafe.Add(b,uint32(a)+116))=g
return a
}
func Fn33716(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,g,c,h,i,j,d,k,l int32
e=m.G0
b=e-16
m.G0=b
Fn35503(m,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn35368(m,28249164)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+12)=0
c=Fn33703(m,l0,l1,b+12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+12)
j= *(*int32)(unsafe.Add(a,_consts[224]))
Fn37808(m,j)
a=m.M
if c==0{goto b
}
if 0<i{goto b
}
d= *_i32(a,uint32(c))
if d==0{goto b
}
*_i32(a,uint32(b)+8)=d
Fn35513(m,l2,1,b+8,-1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=l
b:m.G0=b+16
return l2
a:return 0
}
func Fn33807(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,f,g,n,o,h,i,d,p,q,j,k,e,r,b,s int32
var c,t,u,v,w,x,y int32
_=t
l= *_i32(a,uint32(l2))
if 0<l{goto e
}
f=l1+16
g=9844351
n=int32(*_u8(a,uint32(f)+4))
switch n{case 0:d=g
goto b
case 1:goto f
case 2:goto g
default:}
h:base.Wasm_trap_unreachable()
for{}
e:return l1
i:if r==0{goto j
}
b=Fn34278(m,56)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b!=0{goto k
}
*_i32(a,uint32(l2))=7
Fn34825(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
c:r=Fn37990(m,d,e)
a=m.M
goto i
l:e=l0+19
goto c
b:p=int32(*_u8(a,uint32(l0)+4))
switch p{case 0:e=g
goto c
case 1:goto l
case 2:goto m
default:goto h
}
f:d=l1+35
goto b
g:o= *_i32(a,uint32(f)+28)
h= *_i32(a,uint32(o)+4)
if h!=0{goto n
}
i=9844351
o:d=i
goto b
n:i=h
goto o
m:q= *_i32(a,uint32(l0)+28)
j= *_i32(a,uint32(q)+4)
if j!=0{goto p
}
k=9844351
q:e=k
goto c
p:k=j
goto q
j:return l1
a:return 0
k: *_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b))=25875200
c= *_i32(a,uint32(l1)+52)
t=Fn34402(m,b+16,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+52)=c
if c!=0{goto r
}
d:w= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=w+1
Fn34825(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return b
r:v= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=v+1
goto d
goto d
}
func Fn33911(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,h,f,d,i,j,k,l,n,b,e int32
g= *_i32(a,uint32(l1))
if g<=0{goto c
}
d:e=0
b:return e
c:if l0==0{goto e
}
c=3
h= *_i32(a,uint32(l0)+4)
if h!=944111087{b=c
goto a
}
f= *_i32(a,uint32(l0)+12)
if f==0{e=l0
goto b
}
d= *_i32(a,uint32(f))
if d==0{b=c
goto a
}
i= *_i32(a,uint32(d))
if i!=944111087{b=c
goto a
}
j=int32(*_u8(a,uint32(d)+4))
if j!=2{b=c
goto a
}
k=int32(*_u8(a,uint32(d)+5))
if k!=0{b=c
goto a
}
l=int32(*_u8(a,uint32(d)+6))
if l!=0{b=c
goto a
}
n=int32(*_u8(a,uint32(d)+7))
if n==0{e=l0
goto b
}
b=c
a: *_i32(a,uint32(l1))=b
goto d
e:b=1
goto a
}
func Fn34170(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,b,d,h,i,j,k,l,n,o,p,c int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
b=g-16
m.G0=b
d= -1
if l2<0{c=d
goto a
}
if l3<l2{c=d
goto a
}
h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(h)+32)
j=m.T0[i].(func(*base.Module,int32)int32)(m,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j<l3{c=d
goto a
}
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l2
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l)+48)
m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1,b,0,1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(b)+12)
c=p
a:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn34176(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,h,i,j,k,l,b,c,d,e,n,o,p,q int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(i)+32)
k=m.T0[j].(func(*base.Module,int32)int32)(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
b= *_i32(a,uint32(l2))
if b<0{goto a
}
c= *_i32(a,uint32(l2)+8)
if c<b{goto a
}
d= *_i32(a,uint32(l2)+12)
if d<c{goto a
}
e= *_i32(a,uint32(l2)+4)
if e<d{goto a
}
if k<e{goto a
}
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+48)
m.T0[o].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1,l2,0,1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
a:q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
}
func Fn34234(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c int64
var d,g,e,b,h,f int32
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=25989008
c=0
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0)+16)=c
*_i64(a,uint32(l0)+24)=c
d=0
*_i32(a,uint32(l0)+32)=d
*_i32(a,uint32(l0))=25895464
g= *_i32(a,uint32(l1))
if g<=d{goto a
}
b:return l0
a:e=l0+8
b=Fn34278(m,56)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
if b!=0{goto d
}
*_i32(a,uint32(l1))=7
*_i32(a,uint32(e))=0
goto b
c:return 0
d:f=0
*_u16(a,uint32(b)+8)=uint16(f)
*_i32(a,uint32(b)+52)=f
*_i32(a,uint32(b)+4)=40
*_i32(a,uint32(b))=b+9
*_i32(a,uint32(e))=b
return l0
}
func Fn34407(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,j,e,f,b,k,l,g,h,c,n int32
d=9844351
i=int32(*_u8(a,uint32(l1)+4))
switch i{case 0:b=d
goto a
case 1:goto c
case 2:goto d
default:}
e:base.Wasm_trap_unreachable()
for{}
b:n=Fn37990(m,b,c)
a=m.M
return base.B2i32(n==0)
f:c=l0+19
goto b
a:k=int32(*_u8(a,uint32(l0)+4))
switch k{case 0:c=d
goto b
case 1:goto f
case 2:goto g
default:goto e
}
c:b=l1+19
goto a
d:j= *_i32(a,uint32(l1)+28)
e= *_i32(a,uint32(j)+4)
if e!=0{goto h
}
f=9844351
i:b=f
goto a
h:f=e
goto i
g:l= *_i32(a,uint32(l0)+28)
g= *_i32(a,uint32(l)+4)
if g!=0{goto j
}
h=9844351
k:c=h
goto b
j:h=g
goto k
}
func Fn34496(m*base.Module,l0 int32)int32{a:=m.M
var c,f,g,h,i,j,k,l,n,o,d,p,b,e int32
c=0
f= *_i32(a,uint32(l0))
if f<=c{goto d
}
b=c
e:if b!=0{goto f
}
e=0
g:return e
d:g= *(*int32)(unsafe.Add(a,_consts[225]))
if g==2{goto b
}
h=Fn35370(m,28250084)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
j=Fn34495(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[227]))=j
Fn34999(m,15,22369)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
*(*int32)(unsafe.Add(a,_consts[226]))=n
Fn35371(m,28250084)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c:p= *(*int32)(unsafe.Add(a,_consts[227]))
b=p
goto e
b:d= *(*int32)(unsafe.Add(a,_consts[226]))
if d<=0{goto c
}
*_i32(a,uint32(l0))=d
goto c
a:return 0
f:e=b+4
goto g
}
func Fn34497(m*base.Module,l0 int32)int32{a:=m.M
var c,f,g,h,i,j,k,l,n,o,d,p,b,e int32
c=0
f= *_i32(a,uint32(l0))
if f<=c{goto d
}
b=c
e:if b!=0{goto f
}
e=0
g:return e
d:g= *(*int32)(unsafe.Add(a,_consts[225]))
if g==2{goto b
}
h=Fn35370(m,28250084)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
j=Fn34495(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[227]))=j
Fn34999(m,15,22369)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
*(*int32)(unsafe.Add(a,_consts[226]))=n
Fn35371(m,28250084)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c:p= *(*int32)(unsafe.Add(a,_consts[227]))
b=p
goto e
b:d= *(*int32)(unsafe.Add(a,_consts[226]))
if d<=0{goto c
}
*_i32(a,uint32(l0))=d
goto c
a:return 0
f:e=b+16
goto g
}
func Fn34498(m*base.Module,l0 int32)int32{a:=m.M
var c,f,g,h,i,j,k,l,n,o,d,p,b,e int32
c=0
f= *_i32(a,uint32(l0))
if f<=c{goto d
}
b=c
e:if b!=0{goto f
}
e=0
g:return e
d:g= *(*int32)(unsafe.Add(a,_consts[225]))
if g==2{goto b
}
h=Fn35370(m,28250084)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
j=Fn34495(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[227]))=j
Fn34999(m,15,22369)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
*(*int32)(unsafe.Add(a,_consts[226]))=n
Fn35371(m,28250084)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c:p= *(*int32)(unsafe.Add(a,_consts[227]))
b=p
goto e
b:d= *(*int32)(unsafe.Add(a,_consts[226]))
if d<=0{goto c
}
*_i32(a,uint32(l0))=d
goto c
a:return 0
f:e=b+24
goto g
}
func Fn34581(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var d,a,e,c,i,f,g,b int32
if l1<=0{b=l0
goto a
}
d=1
a=l0
e=l1+d
b:c=int32(*(*uint16)(unsafe.Add(h,uint32(a))))
if 256<=uint32(c){goto c
}
i=int32(*(*uint8)(unsafe.Add(h,uint32(c)+uint32(_consts[228]))))
if i&4==0{b=a
goto a
}
d:f=1
g=e-f
if f<g{a=a+2
e=g
goto b
}
b=l0+l1<<(uint(d)%32)
a:return b
c:if uint32((c-8234)&65535)<65508{b=a
goto a
}
if 24<=uint32((c-8208)&65535){goto d
}
b=a
goto a
}
func Fn34606(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t int32
_,_,_,_,_=i,k,n,p,r
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25983160
b= *_i32(a,uint32(l0)+764)
if b!=0{goto c
}
d:i=Fn35414(m,l0+612)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35414(m,l0+460)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35414(m,l0+308)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35414(m,l0+156)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0))=25983124
r=Fn35414(m,l0+4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=m.G0
m.G0=t+32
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
func Fn34871(m*base.Module,l0 int32){a:=m.M
var b,i,c,j,d,k,e,l,f,n,g,o,h,p,q int32
if l0!=0{goto c
}
d:return
c: *_i32(a,uint32(l0))=0
b= *_i32(a,uint32(l0)+44)
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+48)
if c!=0{goto g
}
h:d= *_i32(a,uint32(l0)+52)
if d!=0{goto i
}
j:e= *_i32(a,uint32(l0)+56)
if e!=0{goto k
}
l:f= *_i32(a,uint32(l0)+60)
if f!=0{goto m
}
n:g= *_i32(a,uint32(l0)+64)
if g!=0{goto o
}
p:h= *_i32(a,uint32(l0)+344)
if h!=0{goto q
}
b:Fn34280(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto d
e:Fn34280(m,b)
a=m.M
i=m.ExcPending
if i==0{goto f
}
a:return
g:Fn34280(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto h
i:Fn34280(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto j
k:Fn34280(m,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto l
m:Fn34280(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto n
o:Fn34280(m,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto p
q:Fn34280(m,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn35052(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var ah,f,ai,aj,ak,al,g,i,L,j,p,N,e,q,r,s int32
var t,am,u,v,k,w,x,y,z,A,an,B,C,D,l,E int32
var F,G,H,I,h,n,d,O,P,J,Q,K,ao,R,S,T int32
var U,V,W,X,b,Y,c,ap,Z,aq,aa,ar,ab,as,o,at int32
var ac,au,ad,av,ae,aw,af,ag int32
if 2<l4{goto a
}
if l0!=0{goto g
}
h: *_i32(a,uint32(l5))=0
f= *_i32(a,uint32(l1)+4)
ai=int32(*_u8(a,uint32(f)+62))
if ai!=1{goto c
}
aj=int32(*_u8(a,uint32(f)+66))
if aj==0{goto c
}
ak= *_i32(a,uint32(l5))
if 0<ak{goto a
}
g=26227964
i:i=1
L=l1+16
j= *_i32(a,uint32(l1)+20)
p=l1+24
N=0
e= *_i32(a,uint32(L))
if p==N{goto d
}
q= *_i32(a,uint32(p))
if q==0{goto d
}
if uint32(e)<uint32(j){goto j
}
F=g
G=e
H=i
I=q
e: *_i32(a,uint32(p))=I
h=F
n=G
d=H
b: *_i32(a,uint32(L))=n
if 0<d{goto k
}
a:return
g:if l4!=0{goto a
}
ah=int32(*_u8(a,uint32(l0)))
if ah!=105{goto a
}
goto h
c:al= *_i32(a,uint32(l5))
if 0<al{goto a
}
g=26227966
goto i
j:x=g
y=i
z=e
A=q
l: *_i32(a,uint32(A))=N
an=int32(*_u16(a,uint32(x)))
*_u16(a,uint32(z))=uint16(an)
B=y-1
C=A+4
D=2
l=z+D
E=x+D
if uint32(y)<uint32(D){F=E
G=l
H=B
I=C
goto e
}
if uint32(l)<uint32(j){x=E
y=B
z=l
A=C
goto l
}
F=E
G=l
H=B
I=C
goto e
d:if uint32(j)<=uint32(e){goto m
}
r=g
s=i
t=e
n:am=int32(*_u16(a,uint32(r)))
*_u16(a,uint32(t))=uint16(am)
u=s-1
v=2
k=t+v
w=r+v
if uint32(s)<uint32(v){h=w
n=k
d=u
goto b
}
if uint32(k)<uint32(j){r=w
s=u
t=k
goto n
}
h=w
n=k
d=u
goto b
m:h=g
n=e
d=i
goto b
k:if f==0{goto f
}
*_u8(a,uint32(f)+65)=uint8(d)
O=f+116
P=d&7
if P==0{goto o
}
J=h
Q=P
K=O
p:ao=int32(*_u16(a,uint32(J)))
*_u16(a,uint32(K))=uint16(ao)
R=2
S=K+R
T=J+R
U=Q-1
if U!=0{J=T
Q=U
K=S
goto p
}
V=T
W=S
X=d& -8
q:if uint32(d)<8{goto f
}
b=V
Y=X+8
c=W
r:ap=int32(*_u16(a,uint32(b)))
*_u16(a,uint32(c))=uint16(ap)
Z=2
aq=int32(*_u16(a,uint32(b+Z)))
*_u16(a,uint32(c+Z))=uint16(aq)
aa=4
ar=int32(*_u16(a,uint32(b+aa)))
*_u16(a,uint32(c+aa))=uint16(ar)
ab=6
as=int32(*_u16(a,uint32(b+ab)))
*_u16(a,uint32(c+ab))=uint16(as)
o=8
at=int32(*_u16(a,uint32(b+o)))
*_u16(a,uint32(c+o))=uint16(at)
ac=10
au=int32(*_u16(a,uint32(b+ac)))
*_u16(a,uint32(c+ac))=uint16(au)
ad=12
av=int32(*_u16(a,uint32(b+ad)))
*_u16(a,uint32(c+ad))=uint16(av)
ae=14
aw=int32(*_u16(a,uint32(b+ae)))
*_u16(a,uint32(c+ae))=uint16(aw)
af=16
ag=Y-o
if o<ag{b=b+af
Y=ag
c=c+af
goto r
}
f: *_i32(a,uint32(l5))=15
goto a
o:V=h
W=O
X=d
goto q
}
func Fn35143(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,h,i,j,c,d,e,f,g,k int32
b= *_i32(a,uint32(l0)+8)
if 2<=l1{goto a
}
*_i64(a,uint32(l0)+44)=65535
*_i32(a,uint32(b)+44)=0
j=65534
*_u16(a,uint32(b))=uint16(j)
c=int32(*_u16(a,uint32(b)+4))
*_u16(a,uint32(b)+8)=uint16(c)
d= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=d
if l1==1{goto b
}
e=c
f=d
c: *_i32(a,uint32(b)+12)=f
g=0
*_u16(a,uint32(b)+2)=uint16(g)
*_i32(a,uint32(l0)+56)=g
k=1
*_u16(a,uint32(b)+24)=uint16(k)
*_u16(a,uint32(b)+6)=uint16(e)
b:return
a:h=int32(*_u16(a,uint32(b)+4))
i= *_i32(a,uint32(b)+20)
e=h
f=i
goto c
}
func Fn35172(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,h,i,b,e,c,j,d,k,l,n,g int32
f= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(f)+36)
i=int32(*_u8(a,uint32(f)+29))
b=l1
e= -1024
for{c=e+(h+i<<10)
j= *_i32(a,uint32(c+1024))
d=0
*_u8(a,uint32(b))=uint8(base.B2i32(d<=j))
k= *_i32(a,uint32(c+1028))
*_u8(a,uint32(b+1))=uint8(base.B2i32(d<=k))
l= *_i32(a,uint32(c+1032))
*_u8(a,uint32(b+2))=uint8(base.B2i32(d<=l))
n= *_i32(a,uint32(c+1036))
*_u8(a,uint32(b+3))=uint8(base.B2i32(d<=n))
g=e+16
if g!=0{b=b+4
e=g
continue
}
break
break
}
return
}
func Fn35267(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,c,e,l,f,d,g,q,n,o,p,h,i,r,j int32
k=0
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
if b==c{goto c
}
e=0
if b==e{j=e
goto a
}
if c==0{j=e
goto a
}
l=int32(*_u16(a,uint32(b)))
if l==0{h=c
i=k
goto b
}
f=l
d=c
g=b+2
d:q=int32(*_u16(a,uint32(d)))
if q!=f&65535{goto e
}
n=2
o=d+n
p=int32(*_u16(a,uint32(g)))
if p!=0{f=p
d=o
g=g+n
goto d
}
h=o
i=k
b:r=int32(*_u16(a,uint32(h)))
j=base.B2i32(r==i&65535)
a:return j
c:return 1
e:h=d
i=f
goto b
}
func Fn35336(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var f,c,a,b,g,d int32
_=g
if l1<0{goto b
}
c=l1
c:if c==4{goto d
}
e:d=0
f:return d
b:f=Fn37997(m,l0)
e=m.M
c=f
goto c
d:a=0
g:b=int32(*(*int8)(unsafe.Add(e,uint32(l0+a))))
g=base.B2i32(uint32((b&223-65)&255)<26)
if uint32((b&223-65)&255)<26{goto h
}
a:if uint32((b&223-65)&255)<26{d=1
goto f
}
goto e
h:if a!=3{a=a+1
goto g
}
goto a
goto a
}
func Fn35591(m*base.Module)int32{a:=m.M
var c,d,e,f,g,h,i,j,b int32
c= *(*int32)(unsafe.Add(a,_consts[229]))
Fn35230(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[229]))=0
e= *(*int32)(unsafe.Add(a,_consts[230]))
Fn34280(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[230]))=0
g= *(*int32)(unsafe.Add(a,_consts[231]))
Fn34280(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[231]))=0
i= *(*int32)(unsafe.Add(a,_consts[232]))
Fn34280(m,i)
a=m.M
j=m.ExcPending
if j==0{b=0
*(*int32)(unsafe.Add(a,_consts[233]))=b
*(*int32)(unsafe.Add(a,_consts[232]))=b
*(*int32)(unsafe.Add(a,_consts[234]))=b
*(*int32)(unsafe.Add(a,_consts[235]))=b
*(*int32)(unsafe.Add(a,_consts[236]))=b
return 1
}
a:return 0
}
func Fn35727(m*base.Module,l0 int32)int32{a:=m.M
var e,f,c,l,g,n,b,o,p,q,h,r,i,j,s,t int32
var d,k int32
e= *_i32(a,uint32(l0)+12)
if e==0{goto b
}
k=e
c:return k
b:f= *_i32(a,uint32(l0)+44)
if f==0{goto d
}
b=f
e:o= *_i32(a,uint32(l0)+4)
p=int32(*_u8(a,uint32(b)+4))
if p&1!=0{goto f
}
g:h=0
r= *_i32(a,uint32(b)+8)
i=int32(*_i16(a,uint32(b)+4))
if i<h{goto h
}
j=i>>5
i:Fn35557(m,b,h,j,o)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+44)
d=t
j: *_i32(a,uint32(l0)+12)=d
k=d
goto c
d:c=Fn34278(m,64)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{goto k
}
n=2
*_u16(a,uint32(c)+4)=uint16(n)
*_i32(a,uint32(c))=26254004
*_i32(a,uint32(l0)+44)=c
b=c
goto e
a:return 0
k:g=0
*_i32(a,uint32(l0)+44)=g
d=g
goto j
f:q=2
*_u16(a,uint32(b)+4)=uint16(q)
goto g
h:j=r
goto i
}
func Fn35949(m*base.Module,l0 int32){a:=m.M
var e,b,f,g,c,d,k,l,n,o,h,p,i,j,q int32
if l0!=0{goto b
}
c:return
b:e= *_i32(a,uint32(l0))
if e!=0{goto d
}
e:Fn36083(m,l0,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto c
d:b=e
f=0
f:g= *_i32(a,uint32(b))
if g!=0{goto g
}
h:Fn36083(m,b,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
i=f+1
j= *_i32(a,uint32(l0+i<<2))
if j!=0{b=j
f=i
goto f
}
goto e
g:c=g
d=b+4
i:k=int32(*_u8(a,uint32(c)+16))
if k&32!=0{goto j
}
k:Fn36083(m,c,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
h= *_i32(a,uint32(d))
if h!=0{c=h
d=d+4
goto i
}
goto h
j:l= *_i32(a,uint32(c)+12)
Fn36083(m,l,0)
a=m.M
n=m.ExcPending
if n==0{goto k
}
a:return
}
func Fn36015(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,i,j,e,f,g,k,l,d,n,o,p,q,b,r int32
c=0
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
if l1==0{b=c
goto a
}
if l2<=0{b=c
goto a
}
e= *_i32(a,uint32(l0)+40)
if e==0{b=c
goto a
}
f= *_i32(a,uint32(e)+4)
if f==0{b=c
goto a
}
g= *_i32(a,uint32(f)+16)
k= *_i32(a,uint32(g)+8)
l= *_i32(a,uint32(k)+16)
d=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,g,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=o& -16
if 0<=d{b=d
goto a
}
p= *(*int32)(unsafe.Add(a,_consts[94]))
if p!=6{b=d
goto a
}
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=q|10
b=d
a:r=m.G0
m.G0=r+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn36016(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,i,j,e,f,g,k,l,d,n,o,p,q,b,r int32
c=0
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
if l1==0{b=c
goto a
}
if l2<=0{b=c
goto a
}
e= *_i32(a,uint32(l0)+40)
if e==0{b=c
goto a
}
f= *_i32(a,uint32(e)+4)
if f==0{b=c
goto a
}
g= *_i32(a,uint32(f)+16)
k= *_i32(a,uint32(g)+8)
l= *_i32(a,uint32(k)+12)
d=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,g,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=o& -16
if 0<=d{b=d
goto a
}
p= *(*int32)(unsafe.Add(a,_consts[94]))
if p!=6{b=d
goto a
}
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=q|9
b=d
a:r=m.G0
m.G0=r+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn36017(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,j,k,e,f,g,h,l,n,c,o,p,q,r,b int32
var s int32
d=0
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
e=Fn37997(m,l1)
a=m.M
if e<=0{b=d
goto a
}
f= *_i32(a,uint32(l0)+40)
if f==0{b=d
goto a
}
g= *_i32(a,uint32(f)+4)
if g==0{b=d
goto a
}
h= *_i32(a,uint32(g)+16)
l= *_i32(a,uint32(h)+8)
n= *_i32(a,uint32(l)+16)
c=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,h,l1,e)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=p& -16
if 0<=c{b=c
goto a
}
q= *(*int32)(unsafe.Add(a,_consts[94]))
if q!=6{b=c
goto a
}
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=r|10
b=c
a:s=m.G0
m.G0=s+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn36125(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,b,j,k,c,l,d,n,o,e,p,f,q int32
g=m.G0
h=m.G4
if g-h<65536{base.Wasm_trap_unreachable()
for{}
}else{i=m.G0
m.G0=i-32
b= *_i32(a,uint32(l1))
j= *_i32(a,uint32(l1)+4)
k= *_i32(a,uint32(l2))
c= *_i32(a,uint32(l1)+8)
if 2<=c{l= *_i32(a,uint32(l1)+20)
d=l
}else{d=l1+16
}
n= *_i32(a,uint32(l2)+4)
o= *_i32(a,uint32(l2)+8)
e=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,b,b+j,c,d,n,o)
a=m.M
p=m.ExcPending
if p!=0{return 0
}
if e==0{f=0
}else{*_i32(a,uint32(l2)+12)=e
f=1
}
q=m.G0
m.G0=q+32
return f
}
}
func Fn36153(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,g,c,b,k,d,l,n,o,p,q,r,s,t,j,h int32
var e,f int32
i=0
g= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(g){e=i
f=g
goto a
}
c=i
b=g
c:k= *_i32(a,uint32(l2)+20)
d=m.T0[k].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n= *_i32(a,uint32(l2))
o=m.T0[n].(func(*base.Module,int32)int32)(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if 127<uint32(d){e=c
f=b
goto a
}
q= *_i32(a,uint32(l2)+48)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,d,4)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r==0{e=c
f=b
goto a
}
t=base.I32_div_u_s(-2147483601-d,int32(10))
if t<c{goto d
}
j=c*10+d-48
h=b+o
if uint32(h)<uint32(l1){c=j
b=h
goto c
}
e=j
f=h
a: *_i32(a,uint32(l0))=f
return e
b:return 0
d:return-1
}
func Fn36284(m*base.Module,l0 int32)int32{a:=m.M
var b,c,k,w,l,d,x,e,n,y,o,z,p,f,q,A int32
var B,r,g,h,i,s,C,D,t,u,v,j int32
b=2
c=3
k=base.I32_div_s(b,c)
w= *_i32(a,uint32(l0+k<<(uint(b)%32)))
l=255
d=1
x=int32(*_u16(a,uint32(int32(uint32(w)>>(uint(16-(b-k*c)<<(uint(c)%32))%32))&255&l<<(uint(d)%32))+uint32(_consts[237])))
e=3
n=base.I32_div_s(d,e)
y= *_i32(a,uint32(l0+n<<2))
o=255
z=int32(*_u16(a,uint32(int32(uint32(y)>>(uint(16-(d-n*e)<<(uint(e)%32))%32))&l&o<<1)+uint32(_consts[238])))
p=0
f=3
q=base.I32_div_s(p,f)
A= *_i32(a,uint32(l0+q<<2))
B=int32(*_u16(a,uint32(int32(uint32(A)>>(uint(16-(p-q*f)<<(uint(f)%32))%32))&o&255<<1)+uint32(_consts[238])))
r=x+z+B
if 1846<uint32(r){j= -1
goto a
}
g=int32(*_i16(a,uint32(r<<1)+uint32(_consts[239])))
if 0<=g{goto b
}
c:j= -1
a:return j
b:h=l0
i=g<<2+27934112
s=1
d:C= *_i32(a,uint32(h))
D= *_i32(a,uint32(i))
if C==D{goto e
}
v= -1
f:if v==0{j=g
goto a
}
goto c
e:t=4
u=s-1
if u!=0{h=h+t
i=i+t
s=u
goto d
}
v=0
goto f
}
func Fn36435(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,c,h,i,j,k,l,b,d,n,o int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
c=l2+9
if l0!=0{goto b
}
l=Fn38022(m,c)
a=m.M
b=l
c:if b!=0{goto d
}
e:o=m.G0
m.G0=o+32
return b
a:base.Wasm_trap_unreachable()
for{}
b:h= *_i32(a,uint32(l0)+508)
i= *_i32(a,uint32(l0)+500)
j=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,l0,c,h)
a=m.M
k=m.ExcPending
if k==0{b=j
goto c
}
return 0
d: *_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l0
d=b+8
if l2!=0{goto f
}
g:n=0
*_u8(a,uint32(d+l2))=uint8(n)
goto e
f:base.MemoryCopy(m,d,l1,l2)
goto g
}
func Fn36456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,d,b,h,c,i,j,k,e,f int32
g=m.G0
d=16
b=g-d
m.G0=b
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=l3
h=m.G0
c=h-d
m.G0=c
*_i32(a,uint32(c)+12)=l1
if 49<=uint32(l1){goto a
}
if base.I32_wrap_i64(int64(base.Ui64(int64(286014822275585))>>(uint(base.I64_extend_i32_u(l1))%64)))&1==0{goto a
}
i=int32(*_u8(a,uint32(l1)+uint32(_consts[240])))
e=i
b:f=16
m.G0=c+f
m.G0=b+f
return e
a:Fn36457(m,l0,b+8,c+12,l2,0)
a=m.M
j=m.ExcPending
if j==0{k= *_i32(a,uint32(c)+12)
e=k
goto b
}
return 0
}
func Fn36516(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g,c,h,i int32
d=m.G0
b=d-32
m.G0=b
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(e))=43
if l1!=0{goto c
}
c= *_i32(a,uint32(l0)+24)
if l2!=0{goto d
}
Fn36460(m,c,9393967,8647738,0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:m.G0=b+32
return
c:f= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+16)=l1
Fn36460(m,f,9387173,8635152,b+16)
a=m.M
g=m.ExcPending
if g==0{goto a
}
b:return
d: *_i32(a,uint32(b))=l2
Fn36460(m,c,9429816,8635152,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
goto a
goto a
}
func Fn36523(m*base.Module,l0 int32){a:=m.M
var f,b,d,i,g,c,j,k,h,l,e,n int32
f=0
b= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(b)+20)
if d==f{e=f
}else{i= *_i32(a,uint32(b)+12)
g=d+i<<2
c= *_i32(a,uint32(g))
if c==0{e=d
}else{*_i32(a,uint32(g))=0
j= *_i32(a,uint32(c)+20)
if j!=0{k= *_i32(a,uint32(c)+4)
Fn38023(m,k)
a=m.M
}else{}
Fn38023(m,c)
a=m.M
h= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(b)+12)
*_i32(a,uint32(h+l<<2))=0
e=h
}
}
Fn38023(m,e)
a=m.M
*_i32(a,uint32(b)+20)=0
n= *_i32(a,uint32(b)+60)
Fn38023(m,n)
a=m.M
Fn38023(m,b)
a=m.M
return
}
func Fn36584(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,e,b,j,f,g,h,c,k,d int32
if l0==0{goto a
}
if l1==0{goto c
}
e= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0))
f=e+(b-j)
if uint32(l1)<=uint32(f){d=b
goto b
}
g=(l1-f)&-1024+1024
h=g+e
if uint32(h)<uint32(l1){goto a
}
c=Fn38025(m,b,h)
a=m.M
if c==0{goto a
}
*_i32(a,uint32(l0)+8)=c
k= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=k+g
d=c
b: *_i32(a,uint32(l0))=l1+d
a:return
c:i= *_i32(a,uint32(l0)+8)
d=i
goto b
}
func Fn36606(m*base.Module,l0 int32)int32{a:=m.M
var A,bc,j,B,aw,V,bd,W,ax,X,Y,be,ay,bf,az,r int32
var b,bg,Z,aA,aB,aa,aC,C,aD,aE,ab,aF,D,aG,ac,ad int32
var aH,E,aI,aJ,f,d,g,s,bh,F,G,ae,af,aK,ag,aL int32
var aM,ah,t,u,v,k,l,n,H,I,aN,aO,ai,aP,aQ,aR int32
var J,K,bi,bj,bk,aS,bl,bm,aj,aT,ak,c,al,aU,aV,am int32
var aW,L,aX,aY,an,aZ,N,a0,ao,ap,a1,O,a2,a3,h,e int32
var i,w,bn,P,Q,aq,ar,a4,as,a5,a6,at,x,y,z,o int32
var p,q,R,S,a7,a8,au,a9,ba,bb,T,U,bo,bp,av int32
_,_=bj,bp
A=0
bc=m.G0
j=bc-1056
m.G0=j
B=9298737
Fn37763(m)
a=m.M
aw=Fn37989(m,B,61)
a=m.M
if B==aw{goto l
}
V=aw-B
bd=int32(*_u8(a,uint32(V)+uint32(_consts[241])))
if bd!=0{r=A
goto c
}
W= *(*int32)(unsafe.Add(a,_consts[242]))
if W==0{r=A
goto c
}
ax= *_i32(a,uint32(W))
if ax==0{r=A
goto c
}
X=ax
Y=W+4
m:be=Fn38000(m,B,X,V)
a=m.M
if be==0{goto n
}
o:az= *_i32(a,uint32(Y))
if az!=0{X=az
Y=Y+4
goto m
}
r=A
c:b=r
p:if b==0{goto j
}
bg=int32(*_u8(a,uint32(b)))
if bg==0{goto j
}
Z=1023
if(l0^b)&3!=0{goto q
}
if b&3==0{goto r
}
aA=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l0))=uint8(aA)
if aA==0{goto s
}
aB=1
aa=l0+aB
aC=1022
C=b+aB
if C&3==0{f=aa
d=C
g=aC
s=1
goto d
}
aD=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(aa))=uint8(aD)
if aD==0{k=aa
l=C
n=aC
goto a
}
aE=2
ab=l0+aE
aF=1021
D=b+aE
if D&3==0{f=ab
d=D
g=aF
s=1
goto d
}
aG=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(ab))=uint8(aG)
if aG==0{k=ab
l=D
n=aF
goto a
}
ac=3
ad=l0+ac
aH=1020
E=b+ac
if E&ac==0{f=ad
d=E
g=aH
s=1
goto d
}
aI=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(ad))=uint8(aI)
if aI==0{k=ad
l=E
n=aH
goto a
}
aJ=4
f=l0+aJ
d=b+aJ
g=1019
s=1
d:if s==0{J=f
K=d
goto f
}
bh=int32(*_u8(a,uint32(d)))
if bh==0{t=f
u=d
v=g
goto g
}
if uint32(g)<4{t=f
u=d
v=g
goto g
}
F=f
G=d
ae=g
t:af= *_i32(a,uint32(G))
aK= -2139062144
if(16843008-af|af)&aK!=aK{k=F
l=G
n=ae
goto a
}
*_i32(a,uint32(F))=af
ag=4
aL=F+ag
aM=G+ag
ah=ae-ag
if 3<uint32(ah){F=aL
G=aM
ae=ah
goto t
}
t=aL
u=aM
v=ah
g:if v==0{J=t
K=u
goto f
}
k=t
l=u
n=v
a:H=k
I=l
aN=n
u:aO=int32(*_u8(a,uint32(I)))
*_u8(a,uint32(H))=uint8(aO)
if aO==0{J=H
K=I
goto f
}
ai=1
aP=H+ai
aQ=I+ai
aR=aN-ai
if aR!=0{H=aP
I=aQ
aN=aR
goto u
}
J=aP
K=aQ
f:bi=0
*_u8(a,uint32(J))=uint8(bi)
bj=Fn37997(m,K)
a=m.M
av=1
k:m.G0=j+1056
return av
j:bk=Fn14085(m)
a=m.M
aS=1024
bl=Fn14088(m,bk,j+1028,j,aS,j+aS)
a=m.M
bm=m.ExcPending
if bm!=0{goto v
}
aj=0
aT= *_i32(a,uint32(j)+1024)
ak=base.B2i32(bl==aj)&base.B2i32(aT!=aj)
if ak==aj{av=ak
goto k
}
c= *_i32(a,uint32(aT)+20)
al=1023
if(l0^c)&3!=0{goto w
}
if c&3==0{goto x
}
aU=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(l0))=uint8(aU)
if aU==0{goto y
}
aV=1
am=l0+aV
aW=1022
L=c+aV
if L&3==0{h=am
e=L
i=aW
w=1
goto e
}
aX=int32(*_u8(a,uint32(L)))
*_u8(a,uint32(am))=uint8(aX)
if aX==0{o=am
p=L
q=aW
goto b
}
aY=2
an=l0+aY
aZ=1021
N=c+aY
if N&3==0{h=an
e=N
i=aZ
w=1
goto e
}
a0=int32(*_u8(a,uint32(N)))
*_u8(a,uint32(an))=uint8(a0)
if a0==0{o=an
p=N
q=aZ
goto b
}
ao=3
ap=l0+ao
a1=1020
O=c+ao
if O&ao==0{h=ap
e=O
i=a1
w=1
goto e
}
a2=int32(*_u8(a,uint32(O)))
*_u8(a,uint32(ap))=uint8(a2)
if a2==0{o=ap
p=O
q=a1
goto b
}
a3=4
h=l0+a3
e=c+a3
i=1019
w=1
e:if w==0{T=h
U=e
goto h
}
bn=int32(*_u8(a,uint32(e)))
if bn==0{x=h
y=e
z=i
goto i
}
if uint32(i)<4{x=h
y=e
z=i
goto i
}
P=h
Q=e
aq=i
z:ar= *_i32(a,uint32(Q))
a4= -2139062144
if(16843008-ar|ar)&a4!=a4{o=P
p=Q
q=aq
goto b
}
*_i32(a,uint32(P))=ar
as=4
a5=P+as
a6=Q+as
at=aq-as
if 3<uint32(at){P=a5
Q=a6
aq=at
goto z
}
x=a5
y=a6
z=at
i:if z==0{T=x
U=y
goto h
}
o=x
p=y
q=z
b:R=o
S=p
a7=q
A:a8=int32(*_u8(a,uint32(S)))
*_u8(a,uint32(R))=uint8(a8)
if a8==0{T=R
U=S
goto h
}
au=1
a9=R+au
ba=S+au
bb=a7-au
if bb!=0{R=a9
S=ba
a7=bb
goto A
}
T=a9
U=ba
h:bo=0
*_u8(a,uint32(T))=uint8(bo)
bp=Fn37997(m,U)
a=m.M
av=ak
goto k
l:b=0
goto p
B:r=ay+1
goto c
n:ay=X+V
bf=int32(*_u8(a,uint32(ay)))
if bf==61{goto B
}
goto o
q:t=l0
u=b
v=Z
goto g
r:f=l0
d=b
g=Z
s=1
goto d
s:k=l0
l=b
n=Z
goto a
v:return 0
w:x=l0
y=c
z=al
goto i
x:h=l0
e=c
i=al
w=1
goto e
y:o=l0
p=c
q=al
goto b
}
func Fn36687(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,i,j,k,l,c,n,o,d,p,q,e,f int32
var g int64
h=m.G0
b=h-32
m.G0=b
i=Fn36688(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i<0{goto b
}
*_i32(a,uint32(b)+8)=l1
g=4294967300
*_i64(a,uint32(b))=g
*_i32(a,uint32(b)+20)=l2
*_i64(a,uint32(b)+12)=g
k= *_i32(a,uint32(l0)+768)
l= *_i32(a,uint32(k))
c=Fn36661(m,l0,l,b+28,b+24,b,2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto c
}
o= *_i32(a,uint32(c)+28)
d=o
d:Fn36628(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+28)
if d!=1{goto e
}
e=q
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
func Fn36700(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,c,h,b,p,i,j,k,l,d,q,n,r,s,t int32
var u,v,o,w,x,e int32
f= -1
g= *_i32(a,uint32(l1)+808)
c= *_i32(a,uint32(l1)+804)
if g<=c{e=f
goto a
}
h= *_i32(a,uint32(l1)+792)
b=0
c:p=int32(*_u8(a,uint32(b+(h+c))))
if p!=0{goto d
}
if l0!=0{goto e
}
b:r= *_i32(a,uint32(l1)+804)
s=Fn36743(m,l0,b)
a=m.M
if s!=0{goto f
}
g: *_i32(a,uint32(l1)+804)=b+c+1
e=0
a:return e
d:i=b+1
if g-c!=i{b=i
goto c
}
e=f
goto a
e:j= *_i32(a,uint32(l0))
if j!=26626304{goto h
}
l=256
d=Fn38022(m,l)
a=m.M
*_i32(a,uint32(l0))=d
if d==0{goto i
}
q=0
*_u8(a,uint32(d))=uint8(q)
n=l
j: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0)+8)=n
goto b
h:k=0
*_i32(a,uint32(l0)+4)=k
*_u8(a,uint32(j))=uint8(k)
goto b
i: *_i32(a,uint32(l0))=26626304
n=0
goto j
f:if b!=0{goto k
}
l:v= *_i32(a,uint32(l0)+4)
o=v+b
*_i32(a,uint32(l0)+4)=o
w= *_i32(a,uint32(l0))
x=0
*_u8(a,uint32(w+o))=uint8(x)
goto g
k:t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,t+u,h+r,b)
goto l
}
func Fn36827(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,e,a,f,g,h,b int32
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
if uint32((d+127)&255)<13{a=2
goto c
}
if uint32((d+112)&255)<12{a=3
goto c
}
if d&254==156{goto d
}
e=1
e:a=e
c:if l1<a{goto b
}
if uint32(a)<=1{b=a
goto a
}
f=int32(*(*int8)(unsafe.Add(c,uint32(l0)+1)))
if 0<=f{goto b
}
if a==2{b=a
goto a
}
g=int32(*(*int8)(unsafe.Add(c,uint32(l0)+2)))
if 0<=g{goto b
}
if uint32(a)<4{b=a
goto a
}
h=int32(*(*int8)(unsafe.Add(c,uint32(l0)+3)))
if h<0{b=a
goto a
}
b:b= -1
a:return b
d:e=4
goto e
}
func Fn36861(m*base.Module,l0 int32,l1 int32,l2 int32)int32{j:=m.M
var d,e,f,a,b,c,g,i,h int32
if l2==0{goto a
}
d=l0
e=l1
f=l2-1
c:a=int32(*(*uint8)(unsafe.Add(j,uint32(d))))
b=int32(*(*uint8)(unsafe.Add(j,uint32(e))))
if a==b{i=a
goto b
}
if uint32((a-65)&255)<26{goto d
}
c=a
e:if uint32((b-65)&255)<26{goto f
}
g=b
g:if c==g{i=c
goto b
}
return c-g
a:return 0
b:if i==0{goto a
}
h=1
if f!=0{d=d+h
e=e+h
f=f-h
goto c
}
goto a
d:c=a|32
goto e
f:g=b|32
goto g
}
func Fn37112(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,b,c,f,g,h,i int32
d= *_i32(a,uint32(l1)+32)
e= *_i32(a,uint32(l0)+232)
if d==e{goto b
}
c:b= *_i32(a,uint32(l1)+4)
if 13<uint32(b){goto a
}
c=int32(1)<<(uint(b)%32)
if c&410==0{goto d
}
g=int32(*_u16(a,uint32(l1)+58))
h=g|l2<<12
*_u16(a,uint32(l1)+58)=uint16(h)
a:return
b: *_i32(a,uint32(l0)+276)=1
goto c
e:i= *_i32(a,uint32(l1)+92)
*_i32(a,uint32(l1)+92)=i|l2<<27
goto a
d:if c&8704!=0{goto e
}
if b!=2{goto a
}
f= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l1)+40)=f|l2<<27
goto a
}
func Fn37124(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,e,i,j,f,k,c,d,l,n,o,p int32
if l0==0{goto a
}
if l1==0{goto a
}
g= *_i32(a,uint32(l0)+144)
b= *_i32(a,uint32(l1)+48)
h= *_i32(a,uint32(b)+28)
e= *_i32(a,uint32(g+h*12))
if e==0{goto a
}
Fn16142(m,e)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
j= *_i32(a,uint32(b)+28)
f= *_i32(a,uint32(l0)+144)
k= *_i32(a,uint32(b)+20)
c=12
d=0
*_i32(a,uint32(f+k*c)+8)=d
*_i32(a,uint32(f+j*c))=d
l= *_i32(a,uint32(l0)+144)
n= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l+n*c)+8)=d
o= *_i32(a,uint32(l0)+144)
p= *_i32(a,uint32(b)+28)
*_i32(a,uint32(o+p*c)+4)=d
a:return
b:return
}
func Fn37158(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,i,j,f,k,l,g,n,o,p int32
var h int64
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+12)
if c==0{goto b
}
b=c
d:d= *_i32(a,uint32(b))
e= *_i32(a,uint32(b)+4)
if e!=0{goto e
}
f:f= *_i32(a,uint32(b)+8)
if f!=0{goto g
}
h:g= *_i32(a,uint32(b)+12)
if g!=0{goto i
}
c:h= -1
*_i64(a,uint32(b)+8)=h
*_i64(a,uint32(b))=h
o= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d!=0{b=d
goto d
}
b:return
e:i= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[i].(func(*base.Module,int32))(m,e)
a=m.M
j=m.ExcPending
if j==0{goto f
}
a:return
g:k= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[k].(func(*base.Module,int32))(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto h
i:Fn15165(m,g,23492)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto c
goto c
}
func Fn37192(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,d,b,e,k,l,f,c,g,n,o,p,q,r int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
if l0!=0{goto d
}
e:r=m.G0
m.G0=r+32
return
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(l0)+4)
if d!=0{goto f
}
g:f= *_i32(a,uint32(l0)+8)
if f!=0{goto h
}
b:p= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[p].(func(*base.Module,int32))(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto e
f:b=d
i:e= *_i32(a,uint32(b))
k= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e!=0{b=e
goto i
}
goto g
a:return
h:c=f
j:g= *_i32(a,uint32(c))
n= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g!=0{c=g
goto j
}
goto b
goto b
}
func Fn37219(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,j,f,g,k,l,h,c,i,n,o,d int32
e= *_i32(a,uint32(l0)+28)
if 0<e{goto c
}
d:return
c:b=e
e:if b<=l1{goto a
}
j= *_i32(a,uint32(l0)+36)
f= *_i32(a,uint32(j+b<<2-4))
g= *_i32(a,uint32(f)+36)
if g<= -2{goto a
}
if 0<=g{goto f
}
h=b
g:c=h-1
*_i32(a,uint32(l0)+28)=c
if c!=0{b=c
goto e
}
d=0
b: *_i32(a,uint32(l0)+24)=d
goto d
a:i=0
if b<=i{d=i
goto b
}
n= *_i32(a,uint32(l0)+36)
o= *_i32(a,uint32(n+b<<2-4))
d=o
goto b
f:Fn37144(m,f)
a=m.M
k=m.ExcPending
if k==0{l= *_i32(a,uint32(l0)+28)
h=l
goto g
}
return
}
func Fn37302(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,h,k,c,b,l,n,i,d,o,p,f,g,q,r,s int32
var t,j,u,v,w int32
_=s
e=0
if l0==e{c=e
goto d
}
h= *_i32(a,uint32(l0)+12)
if h==0{c=e
goto d
}
k= *_i32(a,uint32(h)+100)
c=k
d:b=Fn37140(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto f
}
if c==0{goto b
}
if b==0{goto b
}
*_i32(a,uint32(b)+36)=1
i=0
*_i32(a,uint32(b)+28)=i
d= *_i32(a,uint32(c)+240)
if d==i{goto e
}
o=int32(*_u8(a,uint32(d)+44))
if o&2==0{goto e
}
p= *_i32(a,uint32(d)+32)
*_i32(a,uint32(b)+24)=p
*_i32(a,uint32(d)+32)=b
b:g=Fn15385(m,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if g==0{goto g
}
s=Fn15399(m,b,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
j=Fn16163(m,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if j==0{goto h
}
Fn16145(m,l0,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:return
a:return
f:Fn16139(m,l0,15)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=15
return
e:f= *_i32(a,uint32(c)+244)
*_i32(a,uint32(b)+24)=f
if f!=0{goto i
}
j: *_i32(a,uint32(c)+244)=b
goto b
i: *_i32(a,uint32(f)+28)=b
goto j
g:Fn16139(m,l0,15)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=15
return
h:Fn16139(m,l0,15)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=15
return
}
func Fn37456(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,d,e,f,b,n,g,o,p,h,i,c,q int32
var r int64
_=r
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
d=l0+12
e= *_i32(a,uint32(l0)+32)
if e==0{goto d
}
f=e-1
*_i32(a,uint32(l0)+32)=f
b=0
if f!=0{c=b
goto a
}
r=Fn37455(m,l0,0,0,2)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
g= *_i32(a,uint32(l0))
if g==0{c=b
goto a
}
o=Fn37456(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if 0<=o{c=b
goto a
}
h=b
i=20
e:if d!=0{goto f
}
g:c=h
a:q=m.G0
m.G0=q+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:h= -1
i=18
goto e
b:return 0
f: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=i
goto g
}
func Fn37489(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int64{a:=m.M
var f,g,e int64
var h,b,c,d int32
switch l3{case 0,2,5,19,20:e=0
goto b
case 1,4,6,7,18,21:goto c
case 3:goto d
case 8,9,10,11,12,13,15,17:goto e
case 14:goto f
default:}
d=l0+12
if d!=0{goto g
}
a:e= -1
b:return e
f:if uint64(l2)<=7{goto h
}
g= *_i64(a,uint32(l1))
return g
e:b=l0+12
if b!=0{goto i
}
j:goto a
c:f=Fn37455(m,l0,l1,l2,l3)
a=m.M
h=m.ExcPending
if h!=0{goto k
}
return f
d:return 64
k:return 0
i: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=28
goto j
h:c=l0+12
if c!=0{goto l
}
m:goto a
l: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c))=20
goto m
g: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=28
goto a
}
func Fn37568(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,i,j,k,l,n,b,c,o,p,q,r int32
var s int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
Fn37545(m,l0+112,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+72)
Fn37542(m,h,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+68)
Fn37542(m,j,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+20)
Fn37542(m,l,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+8)
if c!=0{goto d
}
Fn37542(m,b,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn37542(m,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s=m.G0
m.G0=s+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:m.T0[c].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn37542(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn37652(m*base.Module,l0 int32)int64{c:=m.M
var b,d,f,h,i,a int64
var k,g,e,l,j int32
b=0
if l0==0{a=b
}else{k= *(*int32)(unsafe.Add(c,uint32(l0)))
if 1<uint32(k){a=b
}else{g= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if 1016<uint32(g-8){a=b
}else{if g&3!=0{a=b
}else{d= *(*int64)(unsafe.Add(c,uint32(l0)+16))
if d< -1{a=b
}else{if d==0{a=b
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if uint32(e)<16{f= -1
}else{f=0
}
if d== -1{a=f
}else{if 15<uint32(e){a=f
}else{if uint32(e)<=15{l=int32(*(*uint8)(unsafe.Add(c,uint32(e)+uint32(_consts[243]))))
j=l
}else{j= -1
}
h=base.I64_extend_i32_u(j)+(d+base.I64_extend_i32_u(g))
if uint64(h)<=9223372036854775804{i=h
}else{i=0
}
a=i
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
func Fn37699(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,h,e,f int32
var g int64
c=l0
a=Fn38022(m,136)
b=m.M
if a==0{if l2!=0{*(*int32)(unsafe.Add(b,uint32(l2)+4))=0
*(*int32)(unsafe.Add(b,uint32(l2)))=14
}else{}
return a
}
g=0
*(*int64)(unsafe.Add(b,uint32(a)+106))=g
d=0
*(*uint8)(unsafe.Add(b,uint32(a)+12))=uint8(d)
h=1
*(*uint8)(unsafe.Add(b,uint32(a)+4))=uint8(h)
*(*int32)(unsafe.Add(b,uint32(a)))=l2
*(*int64)(unsafe.Add(b,uint32(a)+114))=g
*(*uint16)(unsafe.Add(b,uint32(a)+122))=uint16(d)
if 10<=uint32(l1){e= -2147483642
}else{e=l1| -2147483648
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=e
if c!=14{f=2
}else{f=0
}
*(*int32)(unsafe.Add(b,uint32(a)+124))=f
base.MemoryFill(m,a+16,int32(0),int32(88))
*(*uint16)(unsafe.Add(b,uint32(a)+104))=uint16(c)
return a
}
func Fn37705(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,a,c,e,f int32
var g int64
d=l0
a=Fn38022(m,136)
b=m.M
if a==0{if l2!=0{*(*int32)(unsafe.Add(b,uint32(l2)+4))=0
*(*int32)(unsafe.Add(b,uint32(l2)))=14
}else{}
return a
}
g=0
*(*int64)(unsafe.Add(b,uint32(a)+106))=g
c=0
*(*uint8)(unsafe.Add(b,uint32(a)+12))=uint8(c)
*(*uint8)(unsafe.Add(b,uint32(a)+4))=uint8(c)
*(*int32)(unsafe.Add(b,uint32(a)))=l2
*(*int64)(unsafe.Add(b,uint32(a)+114))=g
*(*uint16)(unsafe.Add(b,uint32(a)+122))=uint16(c)
if 10<=uint32(l1){e= -2147483642
}else{e=l1| -2147483648
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=e
if d!=14{f=2
}else{f=0
}
*(*int32)(unsafe.Add(b,uint32(a)+124))=f
base.MemoryFill(m,a+16,int32(0),int32(88))
*(*uint16)(unsafe.Add(b,uint32(a)+104))=uint16(d)
return a
}
func Fn37886(m*base.Module,l0 float64,l1 float64)float64{var a,b,c,d,e int64
var f,g float64
if base.F64_eq(l0,l0)&base.F64_eq(l1,l1)==0{goto a
}
a=base.I64_reinterpret_f64(l0)
b=base.I64_reinterpret_f64(l1)
if a!=b{goto b
}
g=l1
c:return g
a:return base.F64_add(l0,l1)
b:c=9223372036854775807
d=b&c
e=a&c
if e==0{goto d
}
if base.B2i32(0<=a^b)&base.B2i32(uint64(e)<=uint64(d))==0{goto e
}
g=base.F64_reinterpret_i64(a+1)
goto c
d:if d==0{goto f
}
f=base.F64_copysign(float64(5e-324),l1)
g:return f
f:f=l1
goto g
e:return base.F64_reinterpret_i64(a-1)
}
func Fn37890(m*base.Module,l0 float32)float32{var d,e int32
var a,b,f,c,g,h float32
d=base.I32_reinterpret_f32(l0)
e=int32(uint32(d)>>23)&255
if uint32(e)<=149{goto b
}
h=l0
c:return h
b:if uint32(e)<=125{goto d
}
a=base.F32_abs(l0)
b=base.F32_sub(base.F32_add(base.F32_add(a,float32(8.388608e+06)),float32(-8.388608e+06)),a)
if base.F32_gt(b,float32(0.5))!=0{goto e
}
f=base.F32_add(a,b)
if base.F32_le(b,float32(-0.5))==0{c=f
goto a
}
c=base.F32_add(f,float32(1))
a:if d<0{goto f
}
g=c
g:h=g
goto c
d:return base.F32_mul(l0,float32(0))
e:c=base.F32_add(base.F32_add(a,b),float32(-1))
goto a
f:g=base.F32_neg(c)
goto g
}
func Fn37895(m*base.Module,l0 float64)float64{v:=m.M
var Y,f,k,w,x,Z,y,aa,z,A,B,ab,C,D int32
var l,E,d,n,g,F,a,G,i,H,I,J,K,L,o,p float64
var N,c,q,h,O,b,r,e,P,Q,R,S,T,s,U,V float64
var W,j float64
var t,u,X int64
Y=m.G0
f=Y-16
m.G0=f
k=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32))&2147483647
if uint32(k)<=1072243195{if uint32(k)<1044381696{j=l0
}else{l=float64(0)
w=0
t=base.I64_reinterpret_f64(l0)
x=base.B2i32(uint64(t&9223372002495037440)<4604249089280835585)
if x==w{Z=base.B2i32(0<=t)
if 0<=t{E=l
}else{E=base.F64_neg(l)
}
d=base.F64_add(base.F64_sub(float64(0.7853981633974483),base.F64_abs(l0)),base.F64_sub(float64(3.061616997868383e-17),E))
n=float64(0)
y=Z
}else{d=l0
n=l
y=w
}
g=base.F64_mul(d,d)
F=base.F64_mul(d,g)
a=base.F64_mul(g,g)
G=base.F64_add(base.F64_mul(F,float64(0.3333333333333341)),base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(F,base.F64_add(base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(-1.8558637485527546e-05)),float64(7.817944429395571e-05))),float64(0.0005880412408202641))),float64(0.0035920791075913124))),float64(0.021869488294859542))),float64(0.13333333333320124)),base.F64_mul(g,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(2.590730518636337e-05)),float64(7.140724913826082e-05))),float64(0.0002464631348184699))),float64(0.0014562094543252903))),float64(0.0088632398235993))),float64(0.05396825397622605))))),n)),n))
i=base.F64_add(d,G)
if x==0{H=base.F64_convert_i32_s(int32(1))
I=base.F64_add(d,base.F64_sub(G,base.F64_div(base.F64_mul(i,i),base.F64_add(i,H))))
J=base.F64_sub(H,base.F64_add(I,I))
if y!=0{K=J
}else{K=base.F64_neg(J)
}
L=K
}else{L=i
}
j=L
}
}else{if 2146435072<=uint32(k){j=base.F64_sub(l0,l0)
}else{aa=Fn37864(m,l0,f)
v=m.M
o= *(*float64)(unsafe.Add(v,uint32(f)))
p= *(*float64)(unsafe.Add(v,uint32(f)+8))
z=aa&1
A=0
u=base.I64_reinterpret_f64(o)
B=base.B2i32(uint64(u&9223372002495037440)<4604249089280835585)
if B==A{ab=base.B2i32(0<=u)
if 0<=u{N=p
}else{N=base.F64_neg(p)
}
c=base.F64_add(base.F64_sub(float64(0.7853981633974483),base.F64_abs(o)),base.F64_sub(float64(3.061616997868383e-17),N))
q=float64(0)
C=ab
}else{c=o
q=p
C=A
}
h=base.F64_mul(c,c)
O=base.F64_mul(c,h)
b=base.F64_mul(h,h)
r=base.F64_add(base.F64_mul(O,float64(0.3333333333333341)),base.F64_add(base.F64_mul(h,base.F64_add(base.F64_mul(O,base.F64_add(base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(-1.8558637485527546e-05)),float64(7.817944429395571e-05))),float64(0.0005880412408202641))),float64(0.0035920791075913124))),float64(0.021869488294859542))),float64(0.13333333333320124)),base.F64_mul(h,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(2.590730518636337e-05)),float64(7.140724913826082e-05))),float64(0.0002464631348184699))),float64(0.0014562094543252903))),float64(0.0088632398235993))),float64(0.05396825397622605))))),q)),q))
e=base.F64_add(c,r)
if B==0{D=1
P=base.F64_convert_i32_s(D-z<<(uint(D)%32))
Q=base.F64_add(c,base.F64_sub(r,base.F64_div(base.F64_mul(e,e),base.F64_add(e,P))))
R=base.F64_sub(P,base.F64_add(Q,Q))
if C!=0{S=R
}else{S=base.F64_neg(R)
}
W=S
}else{if z!=0{T=base.F64_div(float64(-1),e)
X= -4294967296
s=base.F64_reinterpret_i64(base.I64_reinterpret_f64(T)&X)
U=base.F64_reinterpret_i64(base.I64_reinterpret_f64(e)&X)
V=base.F64_add(base.F64_mul(T,base.F64_add(base.F64_mul(s,base.F64_sub(r,base.F64_sub(U,c))),base.F64_add(base.F64_mul(s,U),float64(1)))),s)
}else{V=e
}
W=V
}
j=W
}
}
m.G0=f+16
return j
}
func Fn37935(m*base.Module,l0 int32,l1 int64,l2 int32)int64{a:=m.M
var g,h,i,b,d,e,j,f,k int32
var l,c int64
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
b=i-16
m.G0=b
*_i64(a,uint32(b)+8)=l1
if 3<=uint32(l2){goto c
}
d= *_i32(a,uint32(l0)+76)
e= *_i32(a,uint32(d)+12)
if e==0{goto d
}
j= *_i32(a,uint32(d))
f=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,j,b+8,l2)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
if f<0{goto f
}
l= *_i64(a,uint32(b)+8)
c=l
a:m.G0=b+16
return c
b:base.Wasm_trap_unreachable()
for{}
c: *(*int32)(unsafe.Add(a,_consts[94]))=28
c= -1
goto a
d: *(*int32)(unsafe.Add(a,_consts[94]))=58
c= -1
goto a
e:return 0
f:c=base.I64_extend_i32_s(f)
goto a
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
