//go:build !arm64 && !amd64

package p231
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p230"
"math"
"unsafe"
)
func Fn256(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,d,o,p,q,c,r,s,t,u,e int32
var f,v,w,x,y,g,z,A,h,B int32
var C,D,E,F int64
i=m.G0
b=i-32
m.G0=b
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=l
n= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(b)+12)=n
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
if k==8{goto c
}
d=0
d:o=Fn11539(m,j,d,9241041,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o== -1{goto a
}
q= *_i32(a,uint32(b)+28)
c= *_i32(a,uint32(q))
r=int32(*_u8(a,uint32(c-24)))
if r==0{goto e
}
u= *_i32(a,uint32(b)+24)
e= *_i32(a,uint32(u))
f= *_i32(a,uint32(e-8))
if f==0{goto f
}
x= *_i32(a,uint32(c-20))
switch x-1{case 0:goto g
case 1:goto h
case 2:goto i
default:}
a:m.G0=b+32
return
c:d=l0+16
goto d
b:return
e:s= *_i32(a,uint32(c)+16)
Fn195(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
f:v= *_i32(a,uint32(e)+16)
Fn195(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
h:F= *_i64(a,uint32(c-16))
h=4
B= *_i32(a,uint32(c-h))
*_i32(a,uint32(l1)+8)=h
*_i64(a,uint32(l1))=F+base.I64_extend_i32_s(B*3600)
goto a
g:E= *_i64(a,uint32(c-16))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=E
goto a
i:C= *_i64(a,uint32(f)+176)
y= *_i32(a,uint32(c-16))
g=Fn359(m,C,y)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
D=int64(*_i32(a,uint32(g)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=D
Fn377(m,g)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto a
goto a
}
func Fn271(m*base.Module,l0 int32,l1 int64,l2 int64){a:=m.M
var n,b,o,c,p,q,r,s,e,t,f,u,g,d,v,w int32
var x,y,h,z,i,A,B int32
var j,k,l int64
_,_=r,x
n=m.G0
b=n-32
m.G0=b
if 18446744071562067976<uint64(l2-2147483640){goto c
}
o= *_i32(a,uint32(l0)+12)
if o!=0{goto c
}
c=Fn12010(m)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(b))=c
*_i64(a,uint32(b)+8)=2147483640
q= *(*int32)(unsafe.Add(a,_consts[3]))
r=Fn11991(m,q,0,9012058,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
e= *_i32(a,uint32(c)+4)
if e&64!=0{goto a
}
t= *_i32(a,uint32(c))
f=t-1
*_i32(a,uint32(c))=f
if f!=0{goto a
}
if e&128!=0{goto d
}
Fn11415(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
a:m.G0=b+32
return
c:j=1
k=int64(uint64(l1)>>(uint(j)%64))&j
*_u8(a,uint32(l0)+26)=uint8(k)
g=(base.I32_wrap_i64(l1)^ -1)&1
*_u8(a,uint32(l0)+25)=uint8(g)
l=base.I64_extend_i32_u(g)+(l2+k)
if 2147483640<=l{goto e
}
B=1
*_u8(a,uint32(l0)+24)=uint8(B)
*_u32(a,uint32(l0)+20)=uint32(l)
goto a
b:return
d:Fn38023(m,c)
a=m.M
goto a
e:d=Fn12010(m)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+24)=2147483640
w= *(*int32)(unsafe.Add(a,_consts[2]))
x=Fn11991(m,w,0,9517412,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
h= *_i32(a,uint32(d)+4)
if h&64!=0{goto a
}
z= *_i32(a,uint32(d))
i=z-1
*_i32(a,uint32(d))=i
if i!=0{goto a
}
if h&128!=0{goto f
}
Fn11415(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto a
f:Fn38023(m,d)
a=m.M
goto a
}
func Fn308(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,j,k,u,d,v,w,x,l,y,n,e,z,A,B int32
var C,o,f,g,h,p,D,E,F int32
var q,G,i,r,H,c,s int64
t=m.G0
b=t-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
if uint32(j-3)<=4294967293{goto e
}
d=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto f
}
w=Fn11526(m,d,b+8,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{n=9
goto g
}
G= *_i64(a,uint32(b)+8)
i=G
h:if 0<=i{goto i
}
l=1
Fn11511(m,l,9434711,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
n=l
g:f=d
g=n
h=1
b:p=0
Fn11503(m,g,h,p,p,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:m.G0=b+16
return
d:Fn309(m,l1,i,s)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
j:if uint64(c)<1000000000{s=c
goto d
}
Fn11511(m,2,9431822,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto c
e:k=1
Fn11502(m,k,2)
a=m.M
u=m.ExcPending
if u==0{f=0
g=k
h=0
goto b
}
a:return
i:if j==1{goto k
}
e=l0- -64
z=int32(*_u8(a,uint32(l0)+72))
if z==4{goto l
}
A=Fn11526(m,e,b+8,2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{o=9
goto m
}
H= *_i64(a,uint32(b)+8)
c=H
n:if 0<=c{goto j
}
Fn11511(m,2,9434711,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
o=1
m:f=e
g=o
h=2
goto b
f:q= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=q
i=q
goto h
k:s=0
goto d
l:r= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=r
c=r
goto n
}
func Fn358(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var w,d,O,g,P,b,x,Q,R,S,l,y,h,z,T,U int32
var A,i,V,W,n,o,p,q,X,r,e,B,Y,Z,aa,ab int32
var j,ac,c,C,ad,ae,af,ag,ah,s,D,f,E,ai,aj,F int32
var k,ak,al,am,an,G int32
var H,t,I,ao,ap,J,K,u,aq,L,ar,v,N,as,at int64
_=X
w=0
H= *_i64(a,uint32(l0)+56)
if H!=0{goto d
}
e:O= *_i32(a,uint32(l0)+140)
if O!=0{goto f
}
ap= *_i64(a,uint32(l0)+64)
if ap!=1{G=0
goto c
}
*_i64(a,uint32(l2))=int64(-9223372036854775807-1)
V= *_i32(a,uint32(l0)+88)
return V
c:return G
g:J= *_i64(a,uint32(d))
if l1<J{goto h
}
n=base.I32_wrap_i64(H)-1
K= *_i64(a,uint32(d+n<<3))
if l1<K{goto i
}
ab= *_i32(a,uint32(l0)+140)
if ab!=0{goto j
}
*_i64(a,uint32(l2))=K
ak= *_i32(a,uint32(l0)+88)
al= *_i32(a,uint32(l0)+84)
am= *_i32(a,uint32(l0)+56)
an=int32(*_u8(a,uint32(al+am-1)))
G=ak+an*20
goto c
d:d= *_i32(a,uint32(l0)+80)
if d!=0{goto g
}
goto e
f: *_i64(a,uint32(l2))=int64(-9223372036854775807-1)
g=0
P=m.G0
b=P-336
m.G0=b
base.MemoryFill(m,b+8,g,int32(104))
x= *_i32(a,uint32(l0)+140)
Q= *_i32(a,uint32(x)+36)
if Q==g{goto k
}
Fn389(m,b+112,l1)
a=m.M
t= *_i64(a,uint32(b)+112)
I=1
l=b+8
Fn364(m,l0,t-I,l)
a=m.M
Fn364(m,l0,t,l)
a=m.M
Fn364(m,l0,t+I,l)
a=m.M
y= *_i32(a,uint32(b)+8)
if uint32(y)<2{i=g
goto a
}
h=b- -64
z=y-1
l:ao= *_i64(a,uint32(h-40))
if l1<ao{goto m
}
A=z-1
if A!=0{h=h+8
z=A
goto l
}
i=g
a:m.G0=b+336
return i
k:R= *_i32(a,uint32(l0)+88)
S= *_i32(a,uint32(x)+40)
i=R+S*20
goto a
m:T= *_i32(a,uint32(l0)+88)
U= *_i32(a,uint32(h))
i=T+U*20
goto a
h: *_i64(a,uint32(l2))=int64(-9223372036854775807-1)
W= *_i32(a,uint32(l0)+88)
return W
i:if 2<=uint32(n){goto n
}
B=w
L=J
o: *_i64(a,uint32(l2))=L
Y= *_i32(a,uint32(l0)+88)
Z= *_i32(a,uint32(l0)+84)
aa=int32(*_u8(a,uint32(Z+B)))
return Y+aa*20
n:o=w
p=n
p:q=int32(uint32(o+p)>>1)
u= *_i64(a,uint32(d+q<<3))
X=base.B2i32(l1<u)
if l1<u{goto q
}
r=p
r:if l1<u{goto s
}
e=q
t:if 1<uint32(r-e){o=e
p=r
goto p
}
aq= *_i64(a,uint32(d+e<<3))
B=e
L=aq
goto o
q:r=q
goto r
s:e=o
goto t
j:j=0
ac=m.G0
c=ac-336
m.G0=c
base.MemoryFill(m,c+8,j,int32(104))
C= *_i32(a,uint32(l0)+140)
ad= *_i32(a,uint32(C)+36)
if ad==j{goto u
}
Fn389(m,c+112,l1)
a=m.M
v= *_i64(a,uint32(c)+112)
N=1
s=c+8
Fn364(m,l0,v-N,s)
a=m.M
Fn364(m,l0,v,s)
a=m.M
Fn364(m,l0,v+N,s)
a=m.M
D= *_i32(a,uint32(c)+8)
if uint32(D)<2{k=j
goto b
}
f=c- -64
E=D-1
v:as= *_i64(a,uint32(f-40))
if l1<as{goto w
}
F=E-1
if F!=0{f=f+8
E=F
goto v
}
k=j
b:m.G0=c+336
return k
u:if l2!=0{goto x
}
y:ag= *_i32(a,uint32(l0)+88)
ah= *_i32(a,uint32(C)+40)
k=ag+ah*20
goto b
x:ae= *_i32(a,uint32(l0)+80)
af= *_i32(a,uint32(l0)+56)
ar= *_i64(a,uint32(ae+af<<3-8))
*_i64(a,uint32(l2))=ar
goto y
w:if l2!=0{goto z
}
A:ai= *_i32(a,uint32(l0)+88)
aj= *_i32(a,uint32(f))
k=ai+aj*20
goto b
z:at= *_i64(a,uint32(f-48))
*_i64(a,uint32(l2))=at
goto A
}
func Fn589(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,n,o,p,q,r,s,g,c,t,h,e,u,i,v int32
var w,x,j,d,y,k,f,z,A int32
l=m.G0
b=l-96
m.G0=b
n=Fn13254(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=n
p=Fn37997(m,l1)
a=m.M
Fn11557(m,l0,l1,p,b+8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn18597(m,l2,8438167,b+32,64,b+28)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if 0<r{goto b
}
c:w=Fn18597(m,l2,9137268,b+32,64,b+28)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if 0<w{goto d
}
e:m.G0=b+96
return
a:return
b:g= *_i32(a,uint32(b)+28)
c=Fn11462(m,(g+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
e= *_i32(a,uint32(b)+28)
if e!=0{goto f
}
g:u=0
*_u8(a,uint32(h+e))=uint8(u)
i=8
Fn11554(m,b+i,8413241,i,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
f:base.MemoryCopy(m,h,b+32,e)
goto g
d:j= *_i32(a,uint32(b)+28)
d=Fn11462(m,(j+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d)+16)=j
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
f= *_i32(a,uint32(b)+28)
if f!=0{goto h
}
i:z=0
*_u8(a,uint32(f+k))=uint8(z)
Fn11554(m,b+8,8414140,7,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto e
h:base.MemoryCopy(m,k,b+32,f)
goto i
}
func Fn627(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,n,b,o,g,j,h,p,k,q,r,s,e,t,f,u int32
var v,w,x,i,y,z,A,B,C,D,E,l,F,G,c int32
d=0
n=m.G0
b=n-48
m.G0=b
o= *(*int32)(unsafe.Add(a,_consts[4]))
g=Fn18785(m,l0+24,o)
a=m.M
if g==0{c=d
goto b
}
j= *_i32(a,uint32(g)+4)
if j==0{c=d
goto b
}
h= *_i32(a,uint32(j)+100)
if h==0{c=d
goto b
}
p= *_i32(a,uint32(h)+4)
if p==0{c=d
goto b
}
k=0
q=Fn636(m,g,h+4,k,k,b+32)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{c=d
goto b
}
s=int32(*_u8(a,uint32(b)+40))
if s==1{c=d
goto b
}
e=Fn464(m,b+32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=Fn465(m,b+32)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if e==0{goto c
}
if f==0{goto d
}
i= *_i32(a,uint32(f)+16)
if uint32(l3)<=uint32(i){goto e
}
A= *_i32(a,uint32(e)+16)
if uint32(l5)<uint32(A){goto f
}
if i!=0{goto g
}
h:D= *_i32(a,uint32(f)+16)
E=0
*_u8(a,uint32(l2+D))=uint8(E)
l= *_i32(a,uint32(e)+16)
if l!=0{goto i
}
j:F= *_i32(a,uint32(e)+16)
Fn13803(m,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=F
b:m.G0=b+48
return c
a:return 0
c:Fn13803(m,b+32)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=d
goto b
d:Fn13803(m,b+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn13880(m,8396113,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=d
goto b
e: *_i32(a,uint32(b)+16)=l3
Fn13880(m,8581878,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn13803(m,b+32)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=d
goto b
f: *_i32(a,uint32(b))=l5
Fn13880(m,8582003,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn13803(m,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=d
goto b
g:base.MemoryCopy(m,l2,f+20,i)
goto h
i:base.MemoryCopy(m,l4,e+20,l)
goto j
}
func Fn661(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var a,b,e,h,i,n,f,c,d,j,o,k,l int32
a=l0
b=0
c:e= *(*int32)(unsafe.Add(g,uint32(a)))
h=int32(uint32(e)>>16)
switch h-32768{case 0:f=0
goto b
case 1:goto d
case 2,8,15,16,17,18,19,20,21,26,34,35,36,37,38,39,40:goto e
case 3:goto f
default:case 13:goto g
case 24:goto h
case 25:goto i
case 41,45,47,49,51:goto j
}
if e<0{c=a
d=b
goto a
}
k=a
l=b
k:a=k+4
b=l
goto c
a:j=h&32767
if 63<uint32(j){goto l
}
o=int32(*(*uint8)(unsafe.Add(g,uint32(j)+uint32(_consts[5]))))
k=c+o<<2
l=d
goto k
b:return f
g:if l1!=1{c=a
d=b
goto a
}
f=a
goto b
i:if b==0{goto m
}
c=a
d=b-1
goto a
d:if l1|b!=0{c=a
d=b
goto a
}
f=a
goto b
e:c=a
d=b+1
goto a
j:n= *(*int32)(unsafe.Add(g,uint32(a)+4))
c=a+n<<2
d=b
goto a
h:switch e&65535-15{case 0,1:goto n
default:c=a
d=b
goto a
case 12,13:goto o
}
f:if 9<uint32(e&65534){goto p
}
i=0
q:c=a+i
d=b
goto a
p:i=4
goto q
o:c=a+8
d=b
goto a
n:c=a+4
d=b
goto a
m:return a
l:return 0
}
func Fn676(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,k,l,n,o,e,f,b,p,q,r,s,t,g,u,v int32
var h,w,x,y,z,d,A,B,C,i,j,D,E,F int32
var G int64
c= *_i32(a,uint32(l0))
k=int32(*_u8(a,uint32(c)))
if k==118{l=int32(*(*uint8)(unsafe.Add(a,_consts[6])))
e=l
}else{n=int32(*_u8(a,uint32(c)+6))
o=int32(*_u8(a,uint32(c)+5))
e=n|o<<8
}
*_i32(a,uint32(l2))=e
f= *_i32(a,uint32(l1)+160)
if f==0{return 0
}
b= *_i32(a,uint32(l1)+152)
*_i32(a,uint32(b)+16)=l0+80
p= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(b)+12)=p
q= *_i32(a,uint32(l1)+108)
*_i32(a,uint32(b)+20)=q
r= *_i32(a,uint32(l0)+56)
s= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(b)+36)=r-s
t= *_i32(a,uint32(l0)+84)
g=1
*_i32(a,uint32(b)+8)=int32(uint32(t)>>(uint(g)%32))+g
u=int32(*_u8(a,uint32(c)+2))
v=int32(*_u8(a,uint32(c)+1))
h=8
*_i32(a,uint32(b)+40)=u|v<<(uint(h)%32)
w=int32(*_u8(a,uint32(c)+4))
x=int32(*_u8(a,uint32(c)+3))
*_i32(a,uint32(b)+44)=w|x<<(uint(h)%32)
y=int32(*_u8(a,uint32(c)))
if y==118{z=int32(*_u8(a,uint32(c)+5))
d=0
*_i32(a,uint32(b)+48)=d
*_i32(a,uint32(b)+4)=z
i=d
j=d
}else{*_i32(a,uint32(b)+4)=0
A=int32(*_u8(a,uint32(c)+8))
B=int32(*_u8(a,uint32(c)+7))
*_i32(a,uint32(b)+48)=A|B<<8
C= *_i32(a,uint32(l2))
i=c+10
j=C-11
}
*_i32(a,uint32(b)+52)=j
*_i32(a,uint32(b)+56)=i
G= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+80)= -1
D= *_i32(a,uint32(l1)+156)
E=m.T0[f].(func(*base.Module,int32,int32)int32)(m,b,D)
a=m.M
F=m.ExcPending
if F!=0{return 0
}
*_i32(a,uint32(b)+60)=0
*_i64(a,uint32(l0)+80)=G
return E
}
func Fn958(m*base.Module,l0 int64)int32{a:=m.M
var f,k,b,l,c,n,g,o,p,q,r,h,e,s,i,t int32
var d int32
var j int64
_,_=o,q
f=0
k=m.G0
b=k-48
m.G0=b
j=l0-50
if 70<uint64(j){goto c
}
switch base.I32_wrap_i64(j)-1{case 0,1,2,3,4,5,6,7,8,10,11,12,13,14,15,16,17,18,20,21,22,23,24,25,26,27,28,30,31,32,33,35,36,37,38,40,41,42,43,44,45,46,47,48,50,51,52,53,54,55,56,57,58,60,61,62,63,64,65,66,67,68:goto c
default:}
if 69<uint64(l0){d=f
goto a
}
*_i64(a,uint32(b)+32)=l0
Fn10898(m,0,8192,9044757,b+32)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
d=f
a:m.G0=b+48
return d
c:c=Fn960(m)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[7]))
if l0!= -1{goto d
}
*_i32(a,uint32(b))=c+20
q=Fn11991(m,g,0,8633480,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
e:h= *_i32(a,uint32(c)+4)
if h&64!=0{goto f
}
e= -1
s= *_i32(a,uint32(c))
i=s-1
*_i32(a,uint32(c))=i
if i!=0{d=e
goto a
}
if h&128!=0{goto g
}
Fn11415(m,c)
a=m.M
t=m.ExcPending
if t==0{d=e
goto a
}
b:return 0
d: *_i64(a,uint32(b)+16)=l0
*_i32(a,uint32(b)+24)=c+20
o=Fn11991(m,g,0,8633455,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto e
f:d= -1
goto a
g:Fn38023(m,c)
a=m.M
d=e
goto a
}
func Fn964(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,q,g,h,r,s,c,t,u,v,e int32
var w,x,y,i,z,d,A,B,C,f,j,D int32
var E,F,G int64
k=m.G0
b=k-48
m.G0=b
*_i32(a,uint32(b)+40)=0
*_i64(a,uint32(b)+32)= -1
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b))=b+44
n=Fn11538(m,l,9236590,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
E= *_i64(a,uint32(b)+32)
p=Fn958(m,E)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
g= *_i32(a,uint32(b)+44)
h= *_i32(a,uint32(b)+40)
if h!=0{goto d
}
c=Fn11437(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(c)+16)=11
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
u=0
*_u8(a,uint32(c)+31)=uint8(u)
F= *(*int64)(unsafe.Add(a,_consts[8]))
*_i64(a,uint32(c)+20)=F
v= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(c)+27)=v
e=Fn13479(m,g,b+12,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*_u8(a,uint32(c)+4))
if x&64!=0{d=e
goto c
}
y= *_i32(a,uint32(c))
i=y-1
*_i32(a,uint32(c))=i
if i!=0{d=e
goto c
}
Fn11415(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=e
c:if d==0{goto b
}
*_i64(a,uint32(b)+24)=0
G= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+16)=G
Fn959(m,l1,d,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn11670(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+12)
f=C
e:j= *_i32(a,uint32(f)+8)
Fn11415(m,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if j!=0{f=j
goto e
}
b:m.G0=b+48
return
a:return
d:r=Fn13479(m,g,b+12,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=r
goto c
}
func Fn1013(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var C,D,E,l,F,f,n,o,p,G,g,q,H,I,J,K int32
var L,N,O,h,P,r,Q,R,c,i,S,T,s,U,d,t int32
var V,u,v,W,X,w,x int32
var e,j,y,z,A,k,B,b int64
C= *_i32(a,uint32(l1)+4)
if C!=0{goto f
}
e=0
l= *_i32(a,uint32(l1))
if l!=0{goto g
}
k=e
h:G= *_i32(a,uint32(l1)+16)
if G!=0{goto i
}
B=k
j:b=B
c:if l5!=0{goto k
}
if b==0{goto d
}
l:h=0
e:P= *_i32(a,uint32(l4))
r=Fn1052(m,l0,b,l2,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if r!=0{goto m
}
c= *_i32(a,uint32(l2))
i= *_i32(a,uint32(c)+4)
if i==0{goto b
}
S= *_i32(a,uint32(c)+8)
T= *_i32(a,uint32(c))
s=S+T
U=int32(*_u8(a,uint32(s+i-1)))
if U!=0{goto b
}
d=i-1
n: *_i32(a,uint32(c)+4)=d
t=d-1
V=int32(*_u8(a,uint32(t+s)))
if V!=0{goto b
}
if d!=0{d=t
goto n
}
b:if h!=0{goto o
}
p:return 0
f:if l6!=0{goto q
}
Fn11511(m,1,8471945,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return-1
q:Fn13880(m,8471945,0)
a=m.M
D=m.ExcPending
if D==0{return-1
}
a:return 0
g:F= *_i32(a,uint32(l1)+8)
j=e
f=F
n=l
r:if 922337203685477580<j{b=e
goto c
}
y=j*10
z=int64(*_i8(a,uint32(f)))
if z^9223372036854775807<y{b=e
goto c
}
o=1
A=y+z
p=n-o
if p!=0{j=A
f=f+o
n=p
goto r
}
k=A
goto h
i:B=0-k
goto j
d:J= *_i32(a,uint32(l1))
if uint32(J)<=1{goto s
}
t:if l6!=0{goto u
}
Fn11511(m,1,8959499,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return-1
v: *_i32(a,uint32(l4))=0
goto d
k:if 0<b{goto w
}
if 0<=b{goto v
}
*_i32(a,uint32(l4))=l3+10
if uint32(l3)<2147483638{h=1
goto e
}
Fn13880(m,8959521,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return-1
w:g=l3*base.I32_wrap_i64(b)
*_i32(a,uint32(l4))=g
q=0
if base.B2i32(uint32(l3)<=uint32(g))&base.B2i32(q<=g)!=0{h=q
goto e
}
Fn13880(m,8959521,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return-1
s:K= *_i32(a,uint32(l1)+8)
L=int32(*_u8(a,uint32(K)))
if L==0{goto l
}
goto t
u:Fn13880(m,8959499,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return-1
m:Fn1002(m,r,l6^1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return-1
o:u= *_i32(a,uint32(l4))
v=10
W= *_i32(a,uint32(l2))
X= *_i32(a,uint32(W)+4)
w=u-X
if uint32(v)<=uint32(w){goto x
}
x=w
y: *_i32(a,uint32(l4))=u-x
goto p
x:x=v
goto y
}
func Fn1029(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,I,b,o,J,p,K,q,L,r,s,t,u,N,v,O int32
var c,g,P,w,h,x,e,f,y,Q,R,z,i,A,j,d int32
var S,B,C,D,E,T,U,V,W,k,F,X,Y,G,Z,aa int32
var ab,ac,ad,ae int32
var H,af,ag,l,ah int64
_,_=ac,af
n=0
I=m.G0
b=I-16
m.G0=b
o=1
J= *_i32(a,uint32(l0)+28)
if J!=o{goto h
}
q=l0+48
L=int32(*_u8(a,uint32(l0)+56))
if L==7{goto i
}
r=q
s=9
t=6
u=1
j:Fn11503(m,s,u,0,t,r)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b+16
return
i:v= *_i32(a,uint32(q))
O= *(*int32)(unsafe.Add(a,_consts[10]))
c= *_i32(a,uint32(O)+92)
H= *_i64(a,uint32(c)+8)
if H==0{goto k
}
l=H
l:g= *_i32(a,uint32(v)+16)
P= *_i32(a,uint32(v)+12)
w= *_i32(a,uint32(g+(P|base.I32_wrap_i64(l))<<2))
if w== -1{goto m
}
h=w+g
x= *_i32(a,uint32(h)+24)
if x==c{j=h
goto e
}
e=h
f=x
n:ah= *_i64(a,uint32(e)+16)
if ah!=l{goto c
}
if f==0{goto c
}
y= *_i32(a,uint32(f)+16)
Q= *_i32(a,uint32(c)+16)
if y!=Q{goto c
}
R=Fn37983(m,f+20,c+20,y)
a=m.M
if R==0{j=e
goto e
}
c:z= *_i32(a,uint32(e)+12)
if z== -1{goto o
}
i=z+g
A= *_i32(a,uint32(i)+24)
if A!=c{e=i
f=A
goto n
}
j=i
e:d=j
f:if d==0{goto d
}
S=int32(*_u8(a,uint32(d)+8))
if S!=6{goto d
}
B= *_i32(a,uint32(d))
C= *_i32(a,uint32(B)+16)
if C==0{goto d
}
D= *_i32(a,uint32(l0)+16)
E=D-8
T= *_i32(a,uint32(E))
if T!=0{goto p
}
k=0
*_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b)+12)=k
F=B+20
X=Fn1060(m,b+12,F,F+C,k,b+8,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto q
}
g:Fn1045(m,b+12)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d:aa= *(*int32)(unsafe.Add(a,_consts[11]))
ab= *_i32(a,uint32(aa)+4)
*_i32(a,uint32(b))=ab
ac=Fn11991(m,0,0,8522588,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
h:p=1
Fn11502(m,p,p)
a=m.M
K=m.ExcPending
if K==0{r=n
s=o
t=n
u=0
goto j
}
a:return
r:ae= *_i32(a,uint32(b)+12)
*_i32(a,uint32(E))=ae
*_i32(a,uint32(D-12))=G
goto b
k:af=Fn13772(m,c)
a=m.M
ag= *_i64(a,uint32(c)+8)
l=ag
goto l
m:d=0
goto f
o:d=0
goto f
p:U= *(*int32)(unsafe.Add(a,_consts[11]))
V= *_i32(a,uint32(U)+4)
Fn12053(m,V+20,8884994)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
q:G= *_i32(a,uint32(b)+8)
if 0<=G{goto r
}
goto g
goto g
}
func Fn1033(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,f,H,o,p,q,g,e,r,i,j,s,I,J,k,t int32
var u,v,l,w,b,c,K,d,L,x,N,O,y,P,Q,z int32
var R,S,A,T,U,B,V,W,C,X,Y,D,Z,aa,E,F int32
var G,n int32
if uint32(l1+4)<=uint32(l2){h=l0
f=l1
for{H= *_i32(a,uint32(f))
*_i32(a,uint32(h))=H^808464432
o=4
p=f+o
q=h+o
if uint32(f+8)<=uint32(l2){h=q
f=p
continue
}
break
break
}
g=q
e=p
}else{g=l0
e=l1
}
if uint32(l2)<=uint32(e){n=g
}else{r=(l2-e)&7
if r==0{l=g
w=e
}else{i=g
j=e
s=r
for{I=int32(*_u8(a,uint32(j)))
J=I^48
*_u8(a,uint32(i))=uint8(J)
k=1
t=j+k
u=i+k
v=s-k
if v!=0{i=u
j=t
s=v
continue
}
break
break
}
l=u
w=t
}
if 4294967288<uint32(e-l2){n=l
}else{b=l
c=w
for{K=int32(*_u8(a,uint32(c)))
d=48
L=K^d
*_u8(a,uint32(b))=uint8(L)
x=1
N=int32(*_u8(a,uint32(c+x)))
O=N^d
*_u8(a,uint32(b+x))=uint8(O)
y=2
P=int32(*_u8(a,uint32(c+y)))
Q=P^d
*_u8(a,uint32(b+y))=uint8(Q)
z=3
R=int32(*_u8(a,uint32(c+z)))
S=R^d
*_u8(a,uint32(b+z))=uint8(S)
A=4
T=int32(*_u8(a,uint32(c+A)))
U=T^d
*_u8(a,uint32(b+A))=uint8(U)
B=5
V=int32(*_u8(a,uint32(c+B)))
W=V^d
*_u8(a,uint32(b+B))=uint8(W)
C=6
X=int32(*_u8(a,uint32(c+C)))
Y=X^d
*_u8(a,uint32(b+C))=uint8(Y)
D=7
Z=int32(*_u8(a,uint32(c+D)))
aa=Z^d
*_u8(a,uint32(b+D))=uint8(aa)
E=8
F=b+E
G=c+E
if G!=l2{b=F
c=G
continue
}
break
break
}
n=F
}
}
return n
}
func Fn1162(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,y,z,A,o,B,d,C,e,b,D,j,f,E,p,F int32
var k,l,q,r,s,g,t,h,u,G,i,H,I,c,J,K int32
var L,v,N,O,n,P,Q,R,S,T,U,w,V,W int32
x=m.G0
y=m.G4
if x-y<65536{goto f
}
z=m.G0
m.G0=z-32
A= *_i32(a,uint32(l0)+28)
if A!=1{goto g
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[12]))
D=int32(*_u8(a,uint32(l0)+56))
if D==8{goto h
}
n=b
i:if n==0{goto j
}
Q= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,Q+20,0,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:W=m.G0
m.G0=W+32
return
f:base.Wasm_trap_unreachable()
for{}
g:o=1
Fn11502(m,o,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
C=m.ExcPending
if C==0{goto b
}
a:return
k: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=c
goto b
c:Fn11968(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
w=0
Fn10898(m,w,2,8948991,w)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:S= *_i32(a,uint32(c)+4)
if S&-1008!=0{goto c
}
Fn13207(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
h:j= *_i32(a,uint32(e))
if b==0{i=j
goto e
}
f= *_i32(a,uint32(j)+16)
if f==b{i=j
goto e
}
E=int32(*_u8(a,uint32(b)+16))
if E&1!=0{goto m
}
s=f
n:g= *_i32(a,uint32(s)+8)
t=base.B2i32(g==b)
if g==b{h=t
goto d
}
if g!=0{s=g
goto n
}
h=t
d:u=h
o:if u==0{goto p
}
G= *_i32(a,uint32(e))
i=G
e:H= *_i32(a,uint32(i)+20)
I= *_i32(a,uint32(H)+12)
c=m.T0[I].(func(*base.Module,int32)int32)(m,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[13]))
if K==0{goto k
}
if c==0{goto c
}
L= *_i32(a,uint32(c))
v=L-1
*_i32(a,uint32(c))=v
if v!=0{goto l
}
Fn13596(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
p:O= *(*int32)(unsafe.Add(a,_consts[12]))
n=O
goto i
m:p= *_i32(a,uint32(f)+312)
if p==0{goto q
}
F= *_i32(a,uint32(f)+328)
k=F
l=p-1
r:q= *_i32(a,uint32(k))
r=base.B2i32(q==b)
if q==b{h=r
goto d
}
if l!=0{k=k+4
l=l-1
goto r
}
h=r
goto d
q:u=0
goto o
j:Fn11503(m,9,1,0,18,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
goto b
}
func Fn1229(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,i,y,d,z,A,j,k,B,l,e,C,D,n,o,E int32
var p,f,F,G,q,r,H,g,h,s,t,u,v,I,b,J int32
var K,L,N,O,P,w,x,Q,R int32
c=0
i= *_i32(a,uint32(l0)+28)
if i&-2!=2{goto d
}
d=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto e
}
j=1
k=Fn11520(m,d,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if k==0{g=d
h=j
goto c
}
l=k
f:e=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==6{goto g
}
n=2
o=Fn11520(m,e,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if o==0{g=e
h=n
goto c
}
p=o
h:if i==2{b=c
goto b
}
f=l0+80
F=int32(*_u8(a,uint32(l0)+88))
if F==6{goto i
}
q=3
r=Fn11520(m,f,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if r!=0{b=r
goto b
}
g=f
h=q
c:s=g
t=4
u=h
v=9
j:Fn11503(m,v,u,0,t,s)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
b:J= *(*int32)(unsafe.Add(a,_consts[14]))
K= *_i32(a,uint32(l0)+16)
Fn11636(m,J,K,9147760,4,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[14]))
O= *_i32(a,uint32(l0)+16)
Fn11636(m,N,O,8933533,8,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
w= *_i32(a,uint32(l0)+16)
x= *(*int32)(unsafe.Add(a,_consts[14]))
if b!=0{goto k
}
Fn11637(m,x,w,8931317,4,8781707)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
d:Fn11502(m,2,3)
a=m.M
y=m.ExcPending
if y==0{s=0
t=c
u=c
v=1
goto j
}
a:return
e:A= *_i32(a,uint32(d))
l=A
goto f
g:D= *_i32(a,uint32(e))
p=D
goto h
i:G= *_i32(a,uint32(f))
b=G
goto b
k:Fn11636(m,x,w,8931317,4,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
}
func Fn1377(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,b,q,d,r,s,t,u,c,e,v,w,x,f,g,h int32
var i,j,k,y,z,A,B,C,D,E,F,l,n,o,G,H int32
p=m.G0
b=p-48
m.G0=b
q= *_i32(a,uint32(l0)+28)
if l2&1!=0{goto d
}
d=27972584
e:r= *_i32(a,uint32(d))
*_i32(a,uint32(b)+36)=r
*_i32(a,uint32(b)+32)=b+44
s=Fn11538(m,q,9242667,b+32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+44)
c= *_i32(a,uint32(u))
e= *_i32(a,uint32(c-16))
if e==0{goto f
}
f= *_i32(a,uint32(e))
g= *_i32(a,uint32(f)+4)
if int32(1)<<(uint(g)%32)&30272!=0{goto g
}
h=0
h:if h==0{goto i
}
l= *_i32(a,uint32(c-12))
if l!=0{goto j
}
c:o=10401464
k:G=int32(*_u8(a,uint32(o)+9))
Fn1428(m,9,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
d:d=27972648
goto e
a:return
f:v= *_i32(a,uint32(c)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9202913,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:h=base.B2i32(uint32(g)<=14)
goto h
i:i= *_i32(a,uint32(l0)+16)
j=i-16
k= *_i32(a,uint32(j))
if k==0{goto l
}
B= *_i32(a,uint32(k))
C=Fn1374(m,f,j,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto m
}
F= *_i32(a,uint32(c))
*_i32(a,uint32(c))=F+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=c
goto b
l:y= *_i32(a,uint32(i)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b)+16)=z
Fn13876(m,0,9202913,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
m:if l2&1==0{*_i32(a,uint32(l1)+8)=2
goto b
}
Fn1428(m,11,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
j:n= *_i32(a,uint32(l)+4)
if n!=0{o=n
goto k
}
goto c
goto c
}
func Fn1442(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,q,r,s,n,t,u,v,w,x,b,y,c,d,f,g int32
var z,o,A,B,C,D,h,E,F,p,e,G,H,I,J,i int32
var j,K,L,N,k,O,P int32
_=v
l=0
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
m.G0=s-32
n=l0- -64
t=int32(*_u8(a,uint32(l0)+72))
if t==0{goto e
}
f:k= *_i32(a,uint32(n))
O= *_i32(a,uint32(k))
*_i32(a,uint32(k))=O+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=k
P=m.G0
m.G0=P+32
return 0
d:base.Wasm_trap_unreachable()
for{}
e:u= *(*int32)(unsafe.Add(a,_consts[15]))
v=Fn11547(m,n,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+64)
b=x-80
y=m.G0
c=y-16
m.G0=c
d=0
*_i32(a,uint32(b)+60)=d
f= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+64)=f
g= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+68)=g
z= *_i32(a,uint32(f)+4)
o=1
*_i32(a,uint32(f)+4)=z+o
A= *_i32(a,uint32(g)+20)
*_i32(a,uint32(g)+20)=A+o
Fn13253(m,b,d,d,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+64)
D= *_i32(a,uint32(C))
h=Fn15437(m,D,8549002,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if h!=0{goto g
}
h:p=0
*_u8(a,uint32(c)+15)=uint8(p)
i=p
j=l
b: *_i32(a,uint32(b)+56)=j
K=int32(*_u8(a,uint32(c)+15))
if K==1{goto i
}
c:m.G0=c+16
goto f
a:return 0
j:e=Fn449(m,h,c+15)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if e==0{goto k
}
Fn1807(m,b,e,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn11471(m,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
i=e
j=I
goto b
g:F= *_i32(a,uint32(h)+12)
if F!=0{goto j
}
goto h
k:i=0
j=l
goto b
i:L= *(*int32)(unsafe.Add(a,_consts[16]))
m.T0[L].(func(*base.Module,int32))(m,i)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
goto c
}
func Fn1476(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,u,v,w,e,h,x,y,z,A,i,j,B,C,D int32
var d,E,F,k,l,n,G,H,f,o,I,p,J,K,q,r int32
var s,L,g,t int32
c=m.G0
b=c+ -64
m.G0=b
u= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+36)=l1
*_i32(a,uint32(b)+40)=c+ -5
*_i32(a,uint32(b)+32)=c+ -4
v=Fn11538(m,u,9140414,c+-32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(e-16))
if h==0{goto d
}
A= *_i32(a,uint32(b)+60)
i= *_i32(a,uint32(A))
j= *_i32(a,uint32(i-16))
if j==0{goto e
}
d= *_i32(a,uint32(j))
E= *_i32(a,uint32(d)+20)
F= *_i32(a,uint32(h))
if E!=F{goto f
}
f= *_i32(a,uint32(e-12))
o= *_i32(a,uint32(d)+40)
I=int32(*_u8(a,uint32(b)+59))
if I==1{goto g
}
if o!=2{goto c
}
J= *_i32(a,uint32(d)+32)
Fn15509(m,J,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
q=0
h: *_i32(a,uint32(d)+40)=q
c:if f==0{goto b
}
r= *_i32(a,uint32(f)+8)
s=2
L=int32(*_u8(a,uint32(f)+24))
if L==s{goto i
}
g=3
j:if uint32(g)<uint32(r){goto k
}
t=g
l: *_i32(a,uint32(f)+8)=t
b:m.G0=b- -64
return
a:return
d:x= *_i32(a,uint32(e)+16)
y= *_i32(a,uint32(x)+4)
*_i32(a,uint32(b))=y
Fn13876(m,0,9202913,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
e:B= *_i32(a,uint32(i)+16)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(b)+16)=C
Fn13876(m,0,9202913,c+-48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
f:k= *_i32(a,uint32(e-12))
if k!=0{goto m
}
n:n=10401464
o:G=int32(*_u8(a,uint32(n)+9))
Fn1428(m,8,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
m:l= *_i32(a,uint32(k)+4)
if l!=0{n=l
goto o
}
goto n
g:p=2
if o!=p{q=p
goto h
}
goto c
i:g=s
goto j
k:t=r
goto l
}
func Fn1906(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,f,u,k,v,l,g,n,w,o,d,x,p,e,y int32
var h,q,r,z,A,s,B,t,i,C int32
var j float64
c= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(c)+20)
f= *_i32(a,uint32(c)+32)
if f==0{goto c
}
l= *_i32(a,uint32(c)+16)
g= *_i32(a,uint32(b))
n= *_i32(a,uint32(g)+12)
w= *_i32(a,uint32(n)+24)
if w!=8{goto d
}
p=l
e:e= *_i32(a,uint32(p)+28)
if e==0{goto b
}
y=int32(*_u8(a,uint32(e)+4))
if y!=1{p=e
goto e
}
i=e
f: *_i32(a,uint32(c)+16)=i
*_i32(a,uint32(l0))=1239
C= *_i32(a,uint32(c))
*_i32(a,uint32(C)+16)=i
return l1
c: *_i32(a,uint32(l0)+12)=b
u=int32(*_u8(a,uint32(b)+36))
if u!=0{goto g
}
k=1241
h: *_i32(a,uint32(l0))=k
v= *_i32(a,uint32(b))
return v
g:k=1250
goto h
b: *_i32(a,uint32(l0)+12)=b
h= *_i32(a,uint32(n)+28)
q= *_i32(a,uint32(h))
if q==0{goto i
}
z= *_i32(a,uint32(h)+4)
j=base.F64_div(base.F64_sub(base.F64_convert_i32_u(f),base.F64_convert_i32_s(z)),base.F64_convert_i32_s(q))
if base.F64_ge(j,float64(0))==0{goto a
}
if base.F64_ne(base.F64_sub(j,base.F64_trunc(j)),float64(0))!=0{goto a
}
j:A=int32(*_u8(a,uint32(b)+36))
if A!=0{goto k
}
s=1240
l: *_i32(a,uint32(l0))=s
return g
d:o=l
m:d= *_i32(a,uint32(o)+24)
if d==0{goto b
}
x=int32(*_u8(a,uint32(d)+4))
if x!=1{o=d
goto m
}
i=d
goto f
a:B=int32(*_u8(a,uint32(b)+36))
if B!=0{goto n
}
t=1241
o: *_i32(a,uint32(l0))=t
return g
i:r= *_i32(a,uint32(h)+4)
if r<0{goto a
}
if r==f{goto j
}
goto a
k:s=1249
goto l
n:t=1250
goto o
}
func Fn1957(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,U,V,W,b,x,X,l,Y,y,Z,aa,z,ab,ac,n int32
var A,ad,B,e,ae,o,af,ag,ah,ai,aj,ak,al,C,D,E int32
var am,an,F,p,g,G,h,q,ao,ap,H,aq,I,ar,as,f int32
var r,at,au,J,av,s,K,L,aw,t,i,u,N,c,d,j int32
var O,P,ax,ay,az,Q,aA,aB,R,v,w,S,T int32
var aC,aD,aE,aF int64
k= *_i32(a,uint32(l1))
U= *_i32(a,uint32(l1)+4)
V= *_i32(a,uint32(l0))
W= *_i32(a,uint32(l0)+8)
b=V+W<<5
x= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=x
*_i32(a,uint32(b)+4)=U
*_i32(a,uint32(b))=k
if x&65280!=0{goto b
}
c:l= *_i32(a,uint32(l1)+16)
Y= *_i32(a,uint32(l1)+20)
y= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+24)=y
*_i32(a,uint32(b)+20)=Y
*_i32(a,uint32(b)+16)=l
if y&65280!=0{goto d
}
e:aa= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b)+28)=aa
z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+12)=z
ab= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(l0)+16)
n=1
A=ab+z&(ac-n)<<2
ad= *_i32(a,uint32(A))
*_i32(a,uint32(b)+28)=ad
B= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(A))=B
e=B+n
*_i32(a,uint32(l0)+8)=e
ae= *_i32(a,uint32(l0)+12)
o=ae+n
*_i32(a,uint32(l0)+12)=o
af= *_i32(a,uint32(l0)+16)
if af==e{goto f
}
g:return
b:X= *_i32(a,uint32(k))
*_i32(a,uint32(k))=X+1
goto c
d:Z= *_i32(a,uint32(l))
*_i32(a,uint32(l))=Z+1
goto e
f:if uint32(e)<=uint32(int32(uint32(o)>>5)+o){goto h
}
i:C=0
D= *_i32(a,uint32(l0)+16)
E=D<<2
if E!=0{goto j
}
k:an= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=an
F= *_i32(a,uint32(l0)+12)
if F==0{goto l
}
p=D-1
g= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l0)+8)
if G==F{goto m
}
as=int32(*_u8(a,uint32(g)+8))
if as==0{goto n
}
f=g
r=C
o:at= *_i32(a,uint32(l0)+4)
au= *_i32(a,uint32(f+12))
J=at+au&p<<2
av= *_i32(a,uint32(J))
*_i32(a,uint32(f+28))=av
*_i32(a,uint32(J))=r
s=r+1
K= *_i32(a,uint32(l0)+8)
if uint32(K)<=uint32(s){goto a
}
L=f+32
aw=int32(*_u8(a,uint32(f+40)))
if aw!=0{f=L
r=s
goto o
}
t=L
i=s
u=K
p:N=i+1
if uint32(N)<uint32(u){goto q
}
T=i
r: *_i32(a,uint32(l0)+8)=T
a:goto g
h:ag= *_i32(a,uint32(l0))
ah=Fn11463(m,ag,e<<6)
a=m.M
ai=m.ExcPending
if ai!=0{goto s
}
*_i32(a,uint32(l0))=ah
aj= *_i32(a,uint32(l0)+4)
ak=Fn11463(m,aj,e<<3)
a=m.M
al=m.ExcPending
if al==0{*_i32(a,uint32(l0)+16)=e<<1
*_i32(a,uint32(l0)+4)=ak
goto i
}
s:return
j:am= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,am,int32(255),E)
goto k
l: *_i32(a,uint32(l0)+8)=0
goto a
m:h=g+28
q=0
t:ao= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(h-16))
H=ao+ap&p<<2
aq= *_i32(a,uint32(H))
*_i32(a,uint32(h))=aq
*_i32(a,uint32(H))=q
I=q+1
ar= *_i32(a,uint32(l0)+8)
if uint32(I)<uint32(ar){h=h+32
q=I
goto t
}
goto a
n:t=g
i=C
u=G
goto p
q:c=t
d=t+32
j=i
O=u
P=N
u:ax=int32(*_u8(a,uint32(d+8)))
if ax!=0{goto v
}
R=c
v=j
w=O
w:S=P+1
if uint32(S)<uint32(w){c=R
d=d+32
j=v
O=w
P=S
goto u
}
T=v
goto r
v:aC= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aC
aD= *_i64(a,uint32(d)+24)
*_i64(a,uint32(c)+24)=aD
aE= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+16)=aE
aF= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aF
ay= *_i32(a,uint32(l0)+4)
az= *_i32(a,uint32(c)+12)
Q=ay+az&p<<2
aA= *_i32(a,uint32(Q))
*_i32(a,uint32(c)+28)=aA
*_i32(a,uint32(Q))=j
aB= *_i32(a,uint32(l0)+8)
R=c+32
v=j+1
w=aB
goto w
}
func Fn2089(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,z,b,A,B,C,D,E,F,G,j,c,k,f,l,n int32
var o,p,q,r,H,d,s,I,g,J,h,t,K int32
var e,L,u,N,O,v,P,w,Q,x,y int64
i=0
z=m.G0
b=z-16
m.G0=b
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=i
A= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
B=Fn11538(m,A,9511338,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:D= *_i32(a,uint32(l0)+16)
Fn1922(m,D-8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+12)
e=int64(*_i32(a,uint32(b)+8))
G= *_i32(a,uint32(l0)+16)
j=8
c= *_i32(a,uint32(G-j))
L= *_i64(a,uint32(c)+32)
k=base.I32_wrap_i64(e+L)
if uint32(j)<=uint32(k){goto d
}
r=8
e:u=base.I64_extend_i32_u(r)
N= *_i64(a,uint32(c)+8)
if N<u{goto f
}
g:O= *_i64(a,uint32(c)+32)
*_i64(a,uint32(c)+32)=O+e
if e!=0{goto h
}
i:goto c
d:f=1
l=k-f
n=int32(uint32(l)>>(uint(f)%32))|l
o=int32(uint32(n)>>2)|n
p=int32(uint32(o)>>4)|o
q=int32(uint32(p)>>8)|p
r=int32(uint32(q)>>16)|q+f
goto e
f:Fn1925(m,c,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto g
h:d=base.I32_wrap_i64(e)<<4+F-16
v=e
j:P= *_i64(a,uint32(c)+8)
w=1
Q= *_i64(a,uint32(c)+16)
x=(P-w)&(Q-w)
*_i64(a,uint32(c)+16)=x
s=4
I= *_i32(a,uint32(d+s))
g= *_i32(a,uint32(d))
J= *_i32(a,uint32(c))
h=J+base.I32_wrap_i64(x)<<(uint(s)%32)
t= *_i32(a,uint32(d+8))
*_i32(a,uint32(h)+8)=t
*_i32(a,uint32(h)+4)=I
*_i32(a,uint32(h))=g
if t&65280!=0{goto k
}
l:y=v-1
if y!=0{d=d-16
v=y
goto j
}
goto i
k:K= *_i32(a,uint32(g))
*_i32(a,uint32(g))=K+1
goto l
}
func Fn2104(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,C,D,E,F,b,G,j,k,l,n,o,c,d,p,q int32
var r,s,t,e,u,v,H,w int32
var f,g,I,J,K,L,N,x,h,y,O,z,i,P,Q,R int64
var A int64
B= *_i32(a,uint32(l0)+28)
if B!=0{goto c
}
D= *_i32(a,uint32(l0)+16)
Fn1922(m,D-8)
a=m.M
E=m.ExcPending
if E!=0{goto d
}
F= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(F-8))
G=m.G0
j=G-16
m.G0=j
f= *_i64(a,uint32(b)+16)
g= *_i64(a,uint32(b)+24)
if f<g{goto e
}
if f==g{goto a
}
N= *_i64(a,uint32(b)+8)
x=N-1
h=f
y=g
f:s= *_i32(a,uint32(b))
t=4
e=s+base.I32_wrap_i64(h)<<(uint(t)%32)
O= *_i64(a,uint32(e))
z=1
i=(y-z)&x
u=base.I32_wrap_i64(i)<<(uint(t)%32)
v=s+u
P= *_i64(a,uint32(v))
*_i64(a,uint32(e))=P
Q= *_i64(a,uint32(e)+8)
R= *_i64(a,uint32(v)+8)
*_i64(a,uint32(e)+8)=R
H= *_i32(a,uint32(b))
w=H+u
*_i64(a,uint32(w)+8)=Q
*_i64(a,uint32(w))=O
A=(h+z)&x
if A!=i{h=A
y=i
goto f
}
a:m.G0=j+16
return
c:Fn11501(m)
a=m.M
C=m.ExcPending
if C==0{return
}
d:return
e:k= *_i32(a,uint32(b))
l=4
n=k+base.I32_wrap_i64(f)<<(uint(l)%32)
o=k+base.I32_wrap_i64(g)<<(uint(l)%32)-16
if uint32(n)<uint32(o){goto g
}
b:goto a
g:c=o
d=n
h:I= *_i64(a,uint32(d)+8)
J= *_i64(a,uint32(c)+8)
*_i64(a,uint32(d)+8)=J
K= *_i64(a,uint32(d))
L= *_i64(a,uint32(c))
*_i64(a,uint32(d))=L
*_i64(a,uint32(c))=K
*_i64(a,uint32(c)+8)=I
p=16
q=d+p
r=c-p
if uint32(q)<uint32(r){c=r
d=q
goto h
}
goto b
goto b
}
func Fn2520(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,A,d,B,c,b,C,D,e,E,o,F,h,i,p,q int32
var r,f,s,g,t,G,j,H,u,I,J,v,w,x,K,L int32
var N,O,P,Q,k,R,y,l,S,z int32
n= *_i32(a,uint32(l0)+28)
if uint32(n-3)<=4294967293{goto f
}
c=l0+48
b= *(*int32)(unsafe.Add(a,_consts[17]))
C=int32(*_u8(a,uint32(l0)+56))
if C==8{goto g
}
j=b
h:if j!=0{goto i
}
Fn11503(m,9,1,0,18,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
f:Fn11502(m,1,2)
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
b:S= *_i32(a,uint32(l)+uint32(_consts[18]))
if S!=0{goto j
}
z=2
k: *_i32(a,uint32(l1)+8)=z
return
c:R= *_i32(a,uint32(c))
y= *_i32(a,uint32(R-8))
*_i32(a,uint32(y)+uint32(_consts[18]))=k
l=y
goto b
l:k=0
goto c
m:P= *_i32(a,uint32(c))
Q= *_i32(a,uint32(P-8))
l=Q
goto b
i:N= *_i32(a,uint32(j)+4)
Fn11503(m,3,1,N+20,0,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
d:u=1
if n==u{goto n
}
v=int32(*_u8(a,uint32(l0)+72))
if v==3{k=u
goto c
}
switch v-1{case 0:goto m
case 1:goto l
default:}
w=l0- -64
x=Fn11523(m,w,2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if x==2{goto o
}
k=base.B2i32(x!=0)
goto c
g:if b==0{goto d
}
D= *_i32(a,uint32(c))
e= *_i32(a,uint32(D)+16)
if e==b{goto d
}
E=int32(*_u8(a,uint32(b)+16))
if E&1!=0{goto p
}
r=e
q:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto e
}
if f!=0{r=f
goto q
}
g=s
e:t=g
r:if t!=0{goto d
}
G= *(*int32)(unsafe.Add(a,_consts[17]))
j=G
goto h
p:o= *_i32(a,uint32(e)+312)
if o==0{goto s
}
F= *_i32(a,uint32(e)+328)
h=F
i=o-1
t:p= *_i32(a,uint32(h))
q=base.B2i32(p==b)
if p==b{g=q
goto e
}
if i!=0{h=h+4
i=i-1
goto t
}
g=q
goto e
s:t=0
goto r
n:I= *_i32(a,uint32(c))
J= *_i32(a,uint32(I-8))
l=J
goto b
o:Fn11503(m,9,2,0,3,w)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
j:z=3
goto k
}
func Fn2583(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,p,c,q,r,i,s,j,t,u,v,w,x,y,z,A int32
var B,C,k,D,f,d,e,E,F,G,H,I,J,K,L,l int32
var g,n,o,b int32
h=0
p=m.G0
c=p-16
m.G0=c
if l2!=0{goto e
}
y=Fn2649(m,l1+12,l0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y==0{b=h
goto a
}
A=Fn2650(m,l1+4112,l0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A==0{b=h
goto a
}
f:C= *_i32(a,uint32(l1)+uint32(_consts[19]))
if C!=0{b=1
goto a
}
k= *_i32(a,uint32(l1)+uint32(_consts[20]))
if 0<=k{goto g
}
h: *_i32(a,uint32(l1)+uint32(_consts[20]))= -1
i:f= -1024
j:d=0
e=l1+f
E=Fn2649(m,e+1040,l0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E==0{b=d
goto a
}
G=Fn2649(m,e+2064,l0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G==0{b=d
goto a
}
I=Fn2649(m,e+3088,l0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if I==0{b=d
goto a
}
if l2!=0{goto k
}
d:l=f+4
if l!=0{f=l
goto j
}
g=1
n= *_i32(a,uint32(l1)+12)
if n<=0{b=g
goto a
}
o=n<<2
if o==0{b=g
goto a
}
base.MemoryFill(m,l1+3088,int32(0),o)
b=g
a:m.G0=c+16
return b
e:q=Fn2649(m,c+12,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{goto c
}
i= *_i32(a,uint32(c)+12)
s= *_i32(a,uint32(l1)+uint32(_consts[19]))
if i!=s{goto c
}
if i==0{goto l
}
m:w=Fn2652(m,l1+4112,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w!=0{goto f
}
c:b=0
goto a
b:return 0
l:j=l1+12
t=Fn2650(m,j,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{goto c
}
v= *_i32(a,uint32(j))
if 256<v{goto c
}
goto m
g:D= *_i32(a,uint32(l1)+12)
if k<D{goto i
}
goto h
k:K=Fn2649(m,e+7224,l0)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if K==0{b=d
goto a
}
goto d
goto d
}
func Fn3004(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,F,e,G,H,n,o,I,p,f,J,K,q,r,L int32
var g,N,s,t,u,v,w,O,c,x,y,P,Q,h,i,R int32
var z,A,j,k,l,B,C,D,E,S int32
b=0
d= *_i32(a,uint32(l0)+28)
if uint32(d-5)<=4294967292{goto g
}
e=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==6{goto h
}
n=1
o=Fn11520(m,e,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if o==0{z=e
A=n
goto c
}
p=o
i:f=l0- -64
J=int32(*_u8(a,uint32(l0)+72))
if J==6{goto j
}
q=2
r=Fn11520(m,f,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if r==0{z=f
A=q
goto c
}
g=r
k:N= *_i32(a,uint32(g)+16)
if d==2{goto l
}
s=int32(*_u8(a,uint32(l0)+88))
if s==3{c=1
goto d
}
t=2
if s!=t{goto m
}
c=0
d:x=4
if d!=x{h=c
i=0
goto e
}
y=l0+96
P=int32(*_u8(a,uint32(l0)+104))
if P!=7{goto n
}
Q= *_i32(a,uint32(y))
h=c
i=Q
e:Fn3005(m,l1,p,g+20,N,h,0,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
f:Fn11503(m,E,D,0,C,B)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
g:Fn11502(m,2,4)
a=m.M
F=m.ExcPending
if F==0{B=b
C=b
D=b
E=1
goto f
}
a:return
b:B=j
C=k
D=l
E=9
goto f
c:j=z
k=4
l=A
goto b
h:H= *_i32(a,uint32(e))
p=H
goto i
j:K= *_i32(a,uint32(f))
g=K
goto k
l:h=b
i=0
goto e
m:u=3
v=l0+80
w=Fn11523(m,v,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if w==2{j=v
k=t
l=u
goto b
}
c=base.B2i32(w!=0)
goto d
n:j=y
k=6
l=x
goto b
}
func Fn3097(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,g,q,b,r,s,t,i,u,v,w,j,x,c,d,y int32
var k,z,e,A,l,B,C,D,h,f,E,F,n,G int32
var o int64
p=m.G0
g=p-16
m.G0=g
if l1!=0{goto f
}
g:m.G0=g+16
return
f:q= *(*int32)(unsafe.Add(a,_consts[21]))
if q!=0{goto h
}
c=Fn37997(m,l1)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto i
}
j:z=0
*_u8(a,uint32(c+k))=uint8(z)
e=d
b:if l0!=0{h=l0
goto d
}
o= *(*int64)(unsafe.Add(a,_consts[22]))
if o!=0{goto k
}
e:l=27981276
B=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
if B!=1{h=l
goto d
}
C= *(*int32)(unsafe.Add(a,_consts[24]))
Fn11992(m,C,e,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h=l
d:f= *_i32(a,uint32(h))
if f==0{goto c
}
E=int32(*_u8(a,uint32(f)+4))
if E&64!=0{goto c
}
F= *_i32(a,uint32(f))
n=F-1
*_i32(a,uint32(f))=n
if n!=0{goto c
}
Fn11415(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c: *_i32(a,uint32(h))=e
goto g
h:b=Fn12010(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+16)
t=Fn37997(m,l1)
a=m.M
i=Fn13786(m,b+20,s,9614745,4,l1,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=int32(*_u8(a,uint32(b)+4))
if v&64!=0{e=i
goto b
}
w= *_i32(a,uint32(b))
j=w-1
*_i32(a,uint32(b))=j
if j!=0{e=i
goto b
}
Fn11415(m,b)
a=m.M
x=m.ExcPending
if x==0{e=i
goto b
}
a:return
i:base.MemoryCopy(m,k,l1,c)
goto j
k: *_i32(a,uint32(g))=l1
Fn10898(m,0,base.I32_wrap_i64(o),8635152,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto e
goto e
}
func Fn3213(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,o,b,p,q,r,s,h,t,u,v,e,i,w,j,k int32
var x,y,f,l,z,A,B,C,c,d,D,n,E int32
g=0
o=m.G0
b=o-32
m.G0=b
*_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+20)=g
Fn3096(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if r==8{goto c
}
h=0
d:t=Fn11539(m,q,h,8784391,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+20)
e= *_i32(a,uint32(v))
i=e-32
Fn3096(m,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j= *_i32(a,uint32(e-24))
if j==0{goto e
}
y= *_i32(a,uint32(b)+24)
f=e-28
l=Fn33821(m,j,y,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(f))
*(*int32)(unsafe.Add(a,_consts[26]))=A
B= *_i32(a,uint32(f))
if 0<B{goto f
}
c=Fn37997(m,l)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
n=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
E=0
*_u8(a,uint32(c+n))=uint8(E)
b:m.G0=b+32
return
a:return
c:h=l0+16
goto d
e:k=0
Fn13876(m,k,8656298,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
f:Fn3104(m,i,8956440)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:base.MemoryCopy(m,n,l,c)
goto h
}
func Fn3247(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,B,b,i,C,j,D,e,E,F,k,l,G,n,o,p int32
var q,H,f,r,c,g,s,t,u,I,v,J,w,K,x,L int32
var N,O,y,P,z,Q int32
var A,h int64
d=0
B=m.G0
b=B-16
m.G0=b
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=d
i=1
C= *_i32(a,uint32(l0)+28)
if C!=i{goto e
}
e=l0+48
E=int32(*_u8(a,uint32(l0)+56))
if E==6{goto f
}
k=1
l=Fn11520(m,e,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if l!=0{f=l
goto c
}
n=e
o=k
p=9
q=4
g:Fn11503(m,p,o,0,q,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+16
return
c:r=f+20
c= *_i32(a,uint32(f)+16)
if c!=0{goto h
}
i:h=base.I64_extend_i32_s(c)
d:if 0<=h{goto j
}
*_i32(a,uint32(b)+4)=0
Fn3088(m,b+12,b+8,r,c,b+4)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
w= *_i32(a,uint32(b)+4)
if 0<w{goto k
}
N= *_i32(a,uint32(b)+12)
O= *_i32(a,uint32(b)+8)
y=Fn3268(m,N,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
z= *_i32(a,uint32(b)+12)
if z!=0{goto l
}
m:if 0<=y{goto n
}
*_i32(a,uint32(l1)+8)=2
goto b
e:j=1
Fn11502(m,j,j)
a=m.M
D=m.ExcPending
if D==0{n=d
o=d
p=i
q=0
goto g
}
a:return
f:F= *_i32(a,uint32(e))
f=F
goto c
h:g=r
s=c
o:A= -1
t=int32(*_i8(a,uint32(g)))
if t<0{h=A
goto d
}
u=g+1
if t==13{goto p
}
q:v=s-1
if v!=0{g=u
s=v
goto o
}
goto i
p:I=int32(*_u8(a,uint32(u)))
if I==10{h=A
goto d
}
goto q
j: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(c)
goto b
k: *(*int32)(unsafe.Add(a,_consts[26]))=w
Fn3097(m,0,9382815)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
x= *_i32(a,uint32(b)+12)
if x!=0{goto r
}
s: *_i32(a,uint32(l1)+8)=1
goto b
r:Fn11415(m,x)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto s
l:Fn11415(m,z)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto m
n: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(y)
goto b
}
func Fn3305(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,p,b,q,r,s,t,h,u,v,w,c,i,x,j,k int32
var y,z,A,B,l,d,C,e,D,n,f,E,F,G,H,I int32
var o,J,K int32
_,_=A,J
g=0
p=m.G0
b=p-80
m.G0=b
*_i32(a,uint32(b)+76)=g
Fn3096(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+28)
s=int32(*_u8(a,uint32(l0)+24))
t= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b))=b+76
if s==8{goto d
}
h=0
e:u=Fn11539(m,r,h,9242667,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
w= *_i32(a,uint32(b)+76)
c= *_i32(a,uint32(w))
i=c-16
Fn3096(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j= *_i32(a,uint32(c-8))
if j==0{goto f
}
z=2
*_u16(a,uint32(b)+16)=uint16(z)
*_i32(a,uint32(b)+12)=26254004
A=Fn35527(m,b+12,j+4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l=int32(*_u16(a,uint32(b)+16))
d=base.I32_extend16_s(l)
if l&17!=0{e=0
goto c
}
if d&2!=0{e=b+18
goto c
}
C= *_i32(a,uint32(b)+28)
e=C
c:D= *_i32(a,uint32(b)+20)
if d<0{goto g
}
n=d>>5
h:f=c-12
E=Fn3090(m,e,n,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(f))
*(*int32)(unsafe.Add(a,_consts[26]))=G
H= *_i32(a,uint32(f))
if 0<H{goto i
}
*_i32(a,uint32(l1))=E
o=262
j: *_i32(a,uint32(l1)+8)=o
J=Fn35521(m,b+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=b+80
return
a:return
d:h=l0+16
goto e
f:k=0
Fn13876(m,k,8927173,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
g:n=D
goto h
i:Fn3104(m,i,9370612)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
o=2
goto j
}
func Fn3389(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,o,b,p,q,r,s,h,t,u,v,e,i,w,j,k int32
var x,y,f,l,z,A,B,C,c,d,D,n,E int32
g=0
o=m.G0
b=o-32
m.G0=b
*_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+20)=g
Fn3096(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if r==8{goto c
}
h=0
d:t=Fn11539(m,q,h,8784391,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+20)
e= *_i32(a,uint32(v))
i=e-16
Fn3096(m,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j= *_i32(a,uint32(e-8))
if j==0{goto e
}
y= *_i32(a,uint32(b)+24)
f=e-12
l=Fn33821(m,j,y,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(f))
*(*int32)(unsafe.Add(a,_consts[26]))=A
B= *_i32(a,uint32(f))
if 0<B{goto f
}
c=Fn37997(m,l)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
n=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
E=0
*_u8(a,uint32(c+n))=uint8(E)
b:m.G0=b+32
return
a:return
c:h=l0+16
goto d
e:k=0
Fn13876(m,k,8656183,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
f:Fn3104(m,i,8956440)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:base.MemoryCopy(m,n,l,c)
goto h
}
func Fn3839(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,q,r,g,s,t,u,v,h,w,x,y,c,z,d,f int32
var i,A,j,e,B,C,D,E,k,F,l,n,G,H,I,J int32
var K,o,p,L int32
b= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(l0)+20)
r=int32(*_u8(a,uint32(q)+51))
if r==1{goto d
}
u= *_i32(a,uint32(l1)+56)
if u!=10{c=l1
goto b
}
Fn3865(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=Fn3864(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if h!=0{c=h
goto b
}
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x)+52)
return base.B2i32(y!=0)
b:z= *_i32(a,uint32(b)+8)
if z==0{goto c
}
d= *_i32(a,uint32(b)+4)
if d==0{goto c
}
f= *_i32(a,uint32(d)+16)
if f==0{goto c
}
i= *_i32(a,uint32(f)+24)
A= *_i32(a,uint32(d)+24)
if uint32(A)<uint32(i){goto e
}
f: *_i32(a,uint32(f)+24)=0
c:j= *_i32(a,uint32(c)+56)
if j!=20{goto g
}
I= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=I
J= *_i32(a,uint32(l0))
Fn3908(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
o=0
*_i32(a,uint32(l0)+164)=o
p= *_i32(a,uint32(l0)+20)
*_u8(a,uint32(p)+51)=uint8(o)
*_i32(a,uint32(p)+4)=l2
return 1
d:g=Fn3844(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g!=0{c=g
goto b
}
t=0
*_u8(a,uint32(l0)+160)=uint8(t)
*_i32(a,uint32(l0)+164)=2
return 1
a:return 0
e: *_i32(a,uint32(d)+24)=i
goto f
h:L=0
*_u8(a,uint32(l0)+160)=uint8(L)
*_i32(a,uint32(l0)+164)=2
return 1
g:e= *_i32(a,uint32(l0)+32)
B=int32(*_u8(a,uint32(e)+8))
if B!=1{l=e-12
*_i32(a,uint32(l0)+32)=l
n= *_i32(a,uint32(l0)+20)
G= *_i32(a,uint32(l))
*_i32(a,uint32(n)+4)=G
H= *_i32(a,uint32(e-8))
*_i32(a,uint32(n)+16)=H
return 1
}
if j!=28{goto i
}
k=e
j: *_i32(a,uint32(l0)+32)=k-12
F= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(F)+4)=2682
return 1
i:C=Fn3844(m,l0,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto h
}
E= *_i32(a,uint32(l0)+32)
k=E
goto j
}
func Fn4016(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,f,c,j,g,h,k,l,n,i,o,p,q,e,d int32
_=j
a= *(*int32)(unsafe.Add(b,uint32(l0)))
f=int32(*(*int8)(unsafe.Add(b,uint32(a))))
c=f&255
if 0<=f{goto b
}
if c&224==192{goto c
}
if c&240==224{goto d
}
if c&248==240{goto e
}
d=a+1
a: *(*int32)(unsafe.Add(b,uint32(l0)))=d
return 2097151
b:j=base.B2i32(l1-a<=0)
if l1-a<=0{goto f
}
g=a+1
g: *(*int32)(unsafe.Add(b,uint32(l0)))=g
if l1-a<=0{goto h
}
h=c
i:return h
f:g=l1
goto g
h:h=2097151
goto i
c:if l1-a<2{d=l1
goto a
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
*(*int32)(unsafe.Add(b,uint32(l0)))=a+2
return c<<6&1984|k&127
d:if l1-a<3{d=l1
goto a
}
l=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
n=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
*(*int32)(unsafe.Add(b,uint32(l0)))=a+3
i=127
return n&i|(c<<12&61440|l&i<<6)
e:if l1-a<4{d=l1
goto a
}
o=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
p=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
q=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
*(*int32)(unsafe.Add(b,uint32(l0)))=a+4
e=127
return q&e|(c<<18&1835008|o&e<<12|p&e<<6)
}
func Fn4403(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,d,g,h,i,x,e,j,k,l,y,n,o,p,q,z int32
var r,s,f,A,t,B,C,D,u,b,c,E,v,F int32
w=m.G0
d=w-16
m.G0=d
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto e
}
if g==0{goto b
}
e=l0+48
j=int32(*_u8(a,uint32(l0)+56))
if j==6{goto f
}
k=1
if j==k{goto b
}
l=Fn11520(m,e,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if l!=0{s=l
goto d
}
n=9
o=5
p=e
q=k
g:Fn11503(m,n,q,0,o,p)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:m.G0=d+16
return
b:D= *(*int32)(unsafe.Add(a,_consts[29]))
u= *_i32(a,uint32(D)+4)
b=Fn37997(m,u)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
v=c+20
if b!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
F=0
*_u8(a,uint32(b+v))=uint8(F)
goto c
d:f=s+20
A=Fn37997(m,f)
a=m.M
t=Fn4760(m,f,A)
a=m.M
if t==0{goto j
}
C=1
*(*uint8)(unsafe.Add(a,_consts[30]))=uint8(C)
*(*int32)(unsafe.Add(a,_consts[29]))=t
*_i32(a,uint32(l1)+8)=3
goto c
f:r= *_i32(a,uint32(e))
if r==0{goto b
}
s=r
goto d
e:h=1
i=0
Fn11502(m,i,h)
a=m.M
x=m.ExcPending
if x==0{n=h
o=i
p=0
q=0
goto g
}
a:return
j: *_i32(a,uint32(d))=f
Fn11511(m,1,8760058,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
h:base.MemoryCopy(m,v,u,b)
goto i
}
func Fn4480(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var S,b,r,c,s,e,f,t,T,u,U,v,g,w,h,x int32
var y,z,i,j,A,V,B,W,C,k,D,l,E,X,d,F int32
var G,n,o,H,Y,I,Z,J,p,K,q,L,aa,N,O,P int32
var Q,ab,ac,ad int32
var R int64
S=m.G0
b=S-16
m.G0=b
if l1!=0{goto f
}
R=270582939649
*(*int64)(unsafe.Add(a,_consts[31]))=R
*(*int64)(unsafe.Add(a,_consts[32]))=R
a:m.G0=b+16
return 0
f:r= *_i32(a,uint32(l1)+16)
if r!=4{d=r
goto b
}
c=l1+20
s=8926596
if c==s{goto g
}
e=c
f=s
t=4
h:T=int32(*_u8(a,uint32(e)))
u=int32(*_u8(a,uint32(T)+uint32(_consts[33])))
U=int32(*_u8(a,uint32(f)))
v=int32(*_u8(a,uint32(U)+uint32(_consts[33])))
if u==v{goto i
}
h=u-v
c:if h==0{goto j
}
y= *_i32(a,uint32(l1)+16)
if y!=4{d=y
goto b
}
z=8842416
if c==z{goto k
}
i=c
j=z
A=4
l:V=int32(*_u8(a,uint32(i)))
B=int32(*_u8(a,uint32(V)+uint32(_consts[33])))
W=int32(*_u8(a,uint32(j)))
C=int32(*_u8(a,uint32(W)+uint32(_consts[33])))
if B==C{goto m
}
l=B-C
d:if l==0{goto n
}
X= *_i32(a,uint32(l1)+16)
d=X
b:if d==6{goto o
}
N=d
p:O=1
*(*int32)(unsafe.Add(a,_consts[32]))=O
*(*int32)(unsafe.Add(a,_consts[31]))=O
if N==0{goto a
}
P=0
*_i32(a,uint32(b)+12)=P
Q=Fn37981(m,l1+20,b+12,P)
a=m.M
ab=m.ExcPending
if ab!=0{goto q
}
ac= *_i32(a,uint32(b)+12)
ad=int32(*_u8(a,uint32(ac)))
if ad!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[34]))=Q
*(*int32)(unsafe.Add(a,_consts[35]))=Q
goto a
g:h=0
goto c
r:h=0
goto c
i:g=1
w=t-g
if w!=0{e=e+g
f=f+g
t=w
goto h
}
goto r
j:x=0
*(*int32)(unsafe.Add(a,_consts[32]))=x
*(*int32)(unsafe.Add(a,_consts[31]))=x
goto a
k:l=0
goto d
s:l=0
goto d
m:k=1
D=A-k
if D!=0{i=i+k
j=j+k
A=D
goto l
}
goto s
n:E=2
*(*int32)(unsafe.Add(a,_consts[32]))=E
*(*int32)(unsafe.Add(a,_consts[31]))=E
goto a
o:F=l1+20
G=8396532
if F==G{goto t
}
n=F
o=G
H=6
u:Y=int32(*_u8(a,uint32(n)))
I=int32(*_u8(a,uint32(Y)+uint32(_consts[33])))
Z=int32(*_u8(a,uint32(o)))
J=int32(*_u8(a,uint32(Z)+uint32(_consts[33])))
if I==J{goto v
}
q=I-J
e:if q==0{goto w
}
aa= *_i32(a,uint32(l1)+16)
N=aa
goto p
t:q=0
goto e
x:q=0
goto e
v:p=1
K=H-p
if K!=0{n=n+p
o=o+p
H=K
goto u
}
goto x
w:L=3
*(*int32)(unsafe.Add(a,_consts[32]))=L
*(*int32)(unsafe.Add(a,_consts[31]))=L
goto a
q:return 0
}
func Fn4732(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,g,q,j,b,k,h,r,l,i,c,e,s,o,t,d int32
var f,u,p,v,w,x,y,z,A,B int32
n=l0+l1
if l1==0{b=n
goto a
}
g=n
d:q=int32(*_i8(a,uint32(g)))
if-65<q{b=g
goto a
}
j=g-1
if uint32(l0)<uint32(j){g=j
goto d
}
b=j
a:k=l2+b
if uint32(k)<uint32(l3){goto e
}
d=l3-b
if 2<=uint32(d){goto f
}
if l3==b{goto g
}
x=int32(*_u8(a,uint32(b)))
y= *_i32(a,uint32(x<<2)+uint32(_consts[36]))
return y
h:if i==b{goto i
}
A=int32(*_u8(a,uint32(b)))
B= *_i32(a,uint32(A<<2)+uint32(_consts[36]))
return B
e:if l2==0{i=k
goto b
}
h=k
j:r=int32(*_i8(a,uint32(h)))
if-65<r{i=h
goto b
}
l=h-1
if uint32(b)<uint32(l){h=l
goto j
}
i=l
b:c=i-b
if uint32(c)<2{goto h
}
e=Fn11465(m,c,1,24)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
*_i32(a,uint32(e)+16)=c
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
o=e+20
if c!=0{goto k
}
l:t=0
*_u8(a,uint32(c+o))=uint8(t)
return e
c:return 0
k:base.MemoryCopy(m,o,b,c)
goto l
f:f=Fn11465(m,d,1,24)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
p=f+20
if d!=0{goto m
}
n:v=0
*_u8(a,uint32(d+p))=uint8(v)
return f
m:base.MemoryCopy(m,p,b,d)
goto n
g:w= *(*int32)(unsafe.Add(a,_consts[37]))
return w
i:z= *(*int32)(unsafe.Add(a,_consts[37]))
return z
}
func Fn4771(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,s,t,u,v,w,x,d,j,y,z,A,B,C,D,k int32
var E,F,G,H,I,b,l,n,e,o,J,f,p,K,L,N int32
var g,O,q,h,r,P,i int32
var Q int64
_,_=w,L
c=0
*_i64(a,uint32(l0)+8)=0
s= *_i32(a,uint32(l2))
if s==c{goto f
}
if l4==0{d=c
goto b
}
t= *_i32(a,uint32(l0))
Q=Fn36448(m,t,7)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if Q!=0{d=c
goto b
}
v= *_i32(a,uint32(l0))
w=Fn36443(m,v,7,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=1
b:j= *_i32(a,uint32(l0))
if l1!=0{goto g
}
k=0
E= *_i32(a,uint32(l2)+4)
F= *_i32(a,uint32(l2)+8)
G= *_i32(a,uint32(l2))
H=Fn36477(m,j,k,k,E,F,G,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b=H
h:l=0
*_i32(a,uint32(l0)+12)=l
*_i32(a,uint32(l0)+8)=b
if uint32(b)<33{goto i
}
j:n= *_i32(a,uint32(l0))
e=0
if n==e{f=e
goto c
}
o= *_i32(a,uint32(n)+540)
if o==0{f=e
goto c
}
J= *_i32(a,uint32(o)+24)
f=J
c: *_i32(a,uint32(l0)+12)=f
p=1
k:if d!=0{goto l
}
m:if p!=0{goto n
}
if l3==0{goto o
}
g=Fn4785(m,l0,l3,0,l5)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+8)=g
if 33<=uint32(g){goto d
}
if base.I32_wrap_i64(int64(base.Ui64(int64(4318068737))>>(uint(base.I64_extend_i32_u(g))%64)))&1==0{goto d
}
return 1
f: *_i32(a,uint32(l0)+8)=33
return 0
a:return 0
g:y= *_i32(a,uint32(l1)+16)
z= *_i32(a,uint32(l2)+4)
A= *_i32(a,uint32(l2)+8)
B= *_i32(a,uint32(l2))
C=Fn36477(m,j,l1+20,y,z,A,B,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=C
goto h
i:if base.I32_wrap_i64(int64(base.Ui64(int64(4318068737))>>(uint(base.I64_extend_i32_u(b))%64)))&1!=0{p=l
goto k
}
goto j
l:K= *_i32(a,uint32(l0))
L=Fn36443(m,K,7,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto m
n:return 0
o:return 1
d:q= *_i32(a,uint32(l0))
h=0
if q==h{i=h
goto e
}
r= *_i32(a,uint32(q)+540)
if r==0{i=h
goto e
}
P= *_i32(a,uint32(r)+24)
i=P
e: *_i32(a,uint32(l0)+12)=i
return 0
}
func Fn4912(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,d,w,x,y,z,i,e,f,g,j,A,k,l,n,o int32
var B,p,q,r,s,b int32
var C,c,t,D,u,E,F,v,G int64
h= -1
d= *_i32(a,uint32(l1))
if d==0{b=h
goto a
}
w=int32(*_u8(a,uint32(d)+8))
if w!=7{b=h
goto a
}
x= *_i32(a,uint32(d))
y=Fn13301(m,x,l2)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
i=int32(*_u8(a,uint32(l2)+8))
if uint32(i)<=6{goto d
}
if i!=10{goto e
}
f:o=l0+24
B= *_i32(a,uint32(l0)+16)
p=3
q=8
r=o+B<<(uint(p)%32)-q
F= *_i64(a,uint32(r))
*_i64(a,uint32(r))=F-1
s=0
v= *_i64(a,uint32(l0)+16)
G= *_i64(a,uint32(o+base.I32_wrap_i64(v)<<(uint(p)%32)-q))
if 0<G{b=s
goto a
}
*_i64(a,uint32(l0)+16)=v-1
b=s
a:return b
c:return 0
d:e= *_i32(a,uint32(l0)+uint32(_consts[38]))
if e==0{goto b
}
C= *_i64(a,uint32(e))
f=e
c=C
g:if c!=1024{goto h
}
g= *_i32(a,uint32(f)+8)
if g==0{goto b
}
t= *_i64(a,uint32(g))
if t!=0{f=g
c=t
goto g
}
i: *_i64(a,uint32(f))=c-1
*_i32(a,uint32(l2)+8)=0
b:j=l0+24
A= *_i32(a,uint32(l0)+16)
k=3
l=8
n=j+A<<(uint(k)%32)-l
D= *_i64(a,uint32(n))
*_i64(a,uint32(n))=D-1
u= *_i64(a,uint32(l0)+16)
E= *_i64(a,uint32(j+base.I32_wrap_i64(u)<<(uint(k)%32)-l))
if 0<E{b=0
goto a
}
*_i64(a,uint32(l0)+16)=u-1
return 0
h:if c!=0{goto i
}
goto b
e: *_i32(a,uint32(l2)+8)=12
*_i32(a,uint32(l2))=y
goto f
}
func Fn4962(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,c,b,n,o,p,g,q,r,s,h,t,u,e,f int32
var v,w,x,y,z,A,B,d,C,D,E,F,i,G,H,I int32
var J,K int32
var j int64
_=J
k=m.G0
l=m.G4
if k-l<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[39]))
*_i32(a,uint32(b)+36)=p
*_i32(a,uint32(b)+32)=c+ -4
*_i32(a,uint32(b)+40)=c+ -16
if o==8{goto d
}
g=0
e:q=Fn11539(m,n,g,8805101,c+-32)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
j= *_i64(a,uint32(b)+48)
if j<0{goto f
}
u= *_i32(a,uint32(b)+60)
e= *_i32(a,uint32(u))
f= *_i32(a,uint32(e-8))
if f==0{goto g
}
y= *_i32(a,uint32(f)+8)
if uint32(y)<=1{goto h
}
d= *_i32(a,uint32(f))
C= *_i32(a,uint32(d)+60)
D=m.T0[C].(func(*base.Module,int32)int32)(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if uint32(D)<=uint32(base.I32_wrap_i64(j)){goto i
}
H= *_i32(a,uint32(b)+48)
I= *_i32(a,uint32(d)+72)
J=m.T0[I].(func(*base.Module,int32,int32)int32)(m,d,H)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:g=l0+16
goto e
a:return
f:s=int32(*_u8(a,uint32(l0)+24))
if s==8{goto j
}
h=2
k:Fn11511(m,h,9434711,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
j:h=1
goto k
g:v= *_i32(a,uint32(e)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9048228,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:z= *_i32(a,uint32(e)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+16)=A
Fn13876(m,0,9022407,c+-48)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
i:F=int32(*_u8(a,uint32(l0)+24))
if F==8{goto l
}
i=2
m:Fn11511(m,i,8508940,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
l:i=1
goto m
}
func Fn5049(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,b,o,p,q,g,r,s,t,d,e,u,v,w int32
var x,y,z,A,h,i,B,C,D,E,F,G,H,f,I,c int32
var J,K,j,L int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
b=n-48
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(b)+36)=q
*_i32(a,uint32(b)+32)=b+44
if p==8{goto e
}
g=0
f:r=Fn11539(m,o,g,9242667,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(b)+44)
d= *_i32(a,uint32(t))
e= *_i32(a,uint32(d-8))
if e==0{goto g
}
x= *_i32(a,uint32(e)+8)
if uint32(x)<=1{goto h
}
h= *_i32(a,uint32(e))
i= *_i32(a,uint32(h))
B= *_i32(a,uint32(i)+4)
C= *_i32(a,uint32(B)+104)
D=m.T0[C].(func(*base.Module,int32)int32)(m,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto i
}
c: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
d:base.Wasm_trap_unreachable()
for{}
e:g=l0+16
goto f
a:return
g:u= *_i32(a,uint32(d)+16)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b))=v
Fn13876(m,0,9048228,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
h:y= *_i32(a,uint32(d)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b)+16)=z
Fn13876(m,0,9022407,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
j:c=Fn11470(m,1,12)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(c)+8)=2
*_i32(a,uint32(c))=f
*_i32(a,uint32(c)+4)=f
K= *(*int32)(unsafe.Add(a,_consts[41]))
j=Fn5112(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=j
*_i32(a,uint32(j-8))=c
goto b
i:F= *_i32(a,uint32(h))
G= *_i32(a,uint32(F))
H= *_i32(a,uint32(G))
f=Fn5098(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if f!=0{goto j
}
goto c
goto c
}
func Fn5114(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ae,af,ag,b,l,H,n,ah,I,o,J,d,e,K,ai,aj int32
var L,p,N,q,r,O,s,t,ak,P,u,Q,f,g,R,al int32
var am,S,v,T,w,h,an,ao,ap,aq,U,ar,x,as,at,au int32
var y,z,av,V,A,W,i,j,X,aw,ax,Y,B,Z,C,k int32
var ay,az,aA,aB,aa,aC,D,aD,aE,aF,aG,c int32
var ab,aH,aI,E,aJ,ac,aK,aL,F,aM,ad,aN,aO,G,aP int64
_,_,_=aH,aK,aN
ae=m.G0
af=m.G4
if ae-af<65536{goto p
}
ag=m.G0
b=ag-16
m.G0=b
l=l0-4
H= *_i32(a,uint32(l))
ab= *_i64(a,uint32(l1)+8)
if ab==0{goto q
}
E=ab
r:n= *_i32(a,uint32(H)+16)
ah= *_i32(a,uint32(H)+12)
I= *_i32(a,uint32(n+(ah|base.I32_wrap_i64(E))<<2))
if I== -1{goto s
}
o=I+n
J= *_i32(a,uint32(o)+24)
if J==l1{q=o
goto f
}
d=o
e=J
t:aJ= *_i64(a,uint32(d)+16)
if aJ!=E{goto c
}
if e==0{goto c
}
K= *_i32(a,uint32(e)+16)
ai= *_i32(a,uint32(l1)+16)
if K!=ai{goto c
}
aj=Fn37983(m,e+20,l1+20,K)
a=m.M
if aj==0{q=d
goto f
}
c:L= *_i32(a,uint32(d)+12)
if L== -1{goto u
}
p=L+n
N= *_i32(a,uint32(p)+24)
if N!=l1{d=p
e=N
goto t
}
q=p
f:r=q
g:if r!=0{goto v
}
aF=Fn13588(m,l0,l1,l2,l3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
c=base.B2i32(aF!=0)
b:m.G0=b+16
return c
p:base.Wasm_trap_unreachable()
for{}
q:aH=Fn13772(m,l1)
a=m.M
aI= *_i64(a,uint32(l1)+8)
E=aI
goto r
s:r=0
goto g
u:r=0
goto g
v:O=1
switch l2-O{case 0:goto w
case 1:c=O
goto b
default:}
y= *_i32(a,uint32(l))
if y==0{goto h
}
ad= *_i64(a,uint32(l1)+8)
if ad==0{goto x
}
G=ad
y:z= *_i32(a,uint32(y)+16)
av= *_i32(a,uint32(y)+12)
V= *_i32(a,uint32(z+(av|base.I32_wrap_i64(G))<<2))
if V== -1{goto z
}
A=V+z
W= *_i32(a,uint32(A)+24)
if W==l1{C=A
goto i
}
i=A
j=W
A:aP= *_i64(a,uint32(i)+16)
if aP!=G{goto d
}
if j==0{goto d
}
X= *_i32(a,uint32(j)+16)
aw= *_i32(a,uint32(l1)+16)
if X!=aw{goto d
}
ax=Fn37983(m,j+20,l1+20,X)
a=m.M
if ax==0{C=i
goto i
}
d:Y= *_i32(a,uint32(i)+12)
if Y== -1{goto B
}
B=Y+z
Z= *_i32(a,uint32(B)+24)
if Z!=l1{i=B
j=Z
goto A
}
C=B
i:k=C
j:if k==0{goto h
}
ay= *_i32(a,uint32(k))
az= *_i32(a,uint32(ay))
aA=m.T0[az].(func(*base.Module,int32,int32,int32)int32)(m,l0-8,b,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto C
}
c=0
goto b
w:s= *_i32(a,uint32(l))
if s==0{goto k
}
ac= *_i64(a,uint32(l1)+8)
if ac==0{goto D
}
F=ac
E:t= *_i32(a,uint32(s)+16)
ak= *_i32(a,uint32(s)+12)
P= *_i32(a,uint32(t+(ak|base.I32_wrap_i64(F))<<2))
if P== -1{goto F
}
u=P+t
Q= *_i32(a,uint32(u)+24)
if Q==l1{w=u
goto l
}
f=u
g=Q
G:aM= *_i64(a,uint32(f)+16)
if aM!=F{goto e
}
if g==0{goto e
}
R= *_i32(a,uint32(g)+16)
al= *_i32(a,uint32(l1)+16)
if R!=al{goto e
}
am=Fn37983(m,g+20,l1+20,R)
a=m.M
if am==0{w=f
goto l
}
e:S= *_i32(a,uint32(f)+12)
if S== -1{goto H
}
v=S+t
T= *_i32(a,uint32(v)+24)
if T!=l1{f=v
g=T
goto G
}
w=v
l:h=w
m:if h==0{goto k
}
an= *_i32(a,uint32(h))
ao= *_i32(a,uint32(an))
ap=m.T0[ao].(func(*base.Module,int32,int32,int32)int32)(m,l0-8,b,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{goto I
}
c=0
goto b
n:as=Fn13668(m,x)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn13803(m,x)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=as
goto b
I:x=b
goto n
k:U=Fn13554(m,l0,l1,3,l3,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if U!=28089048{x=U
goto n
}
c=0
goto b
D:aK=Fn13772(m,l1)
a=m.M
aL= *_i64(a,uint32(l1)+8)
F=aL
goto E
F:h=0
goto m
H:h=0
goto m
a:return 0
o:aD=int32(*_u8(a,uint32(D)+8))
Fn13803(m,D)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
c=base.B2i32(aD!=1)
goto b
C:D=b
goto o
h:aa=Fn13554(m,l0,l1,3,l3,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aa!=28089048{D=aa
goto o
}
c=0
goto b
x:aN=Fn13772(m,l1)
a=m.M
aO= *_i64(a,uint32(l1)+8)
G=aO
goto y
z:k=0
goto j
B:k=0
goto j
}
func Fn5251(m*base.Module,l0 int32)int32{a:=m.M
var b,g,d,h,i,j,k,l,c,n,o,p,q,r,s,e int32
var t,u,f,v,w,x,y int32
_=x
base.MemoryFill(m,int32(27990016),int32(0),int32(368))
b=Fn11413(m,32792)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+16)=32768
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
*(*int32)(unsafe.Add(a,_consts[42]))=b
d=Fn13250(m,28088176,8958481,12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(d)+84)
j=int32(*_u8(a,uint32(d)+76))
Fn13406(m,23274544,i,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if l!=1{goto c
}
c= *(*int32)(unsafe.Add(a,_consts[44]))
n=Fn37990(m,c,8816925)
a=m.M
if n==0{goto b
}
o=Fn37990(m,c,8653919)
a=m.M
if o==0{goto b
}
p=Fn37990(m,c,8817747)
a=m.M
if p==0{goto b
}
q=Fn37990(m,c,8817738)
a=m.M
if q!=0{goto c
}
b:Fn13870(m,2,9029892,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c:s=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if s!=0{goto d
}
e= *(*int32)(unsafe.Add(a,_consts[44]))
t=Fn37990(m,e,8816925)
a=m.M
if t!=0{goto e
}
f: *(*int32)(unsafe.Add(a,_consts[46]))=9271772
f=0
*(*uint8)(unsafe.Add(a,_consts[47]))=uint8(f)
Fn13517(m,28093036,f,3898)
a=m.M
v=m.ExcPending
if v==0{return 0
}
a:return 0
d:w=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if w!=0{goto g
}
h:return 0
e:u=Fn37990(m,e,8861825)
a=m.M
if u!=0{goto d
}
goto f
g: *_i32(a,uint32(l0)+96)=0
x=28100180
y= *(*int32)(unsafe.Add(a,_consts[49]))
*(*int32)(unsafe.Add(a,_consts[50]))=y
*(*int32)(unsafe.Add(a,_consts[49]))=3899
goto h
}
func Fn5377(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,g,t,u,v,w,x,y,c,j,z,A,d,k int32
var B,C,D,E,F,G,l,h,e,n,H,I,f,o,J,K int32
var L,N,O,P,p,b,Q,R,i,S int32
q=m.G0
r=m.G4
if q-r<65536{goto h
}
s=m.G0
m.G0=s-32
g=1
t= *_i32(a,uint32(l0)+64)
u=int32(*_u8(a,uint32(t)+17))
if int32(uint32(u)>>(uint(l1)%32))&g!=0{i=g
goto c
}
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+20)
if w==0{i=g
goto c
}
x=int32(*_u16(a,uint32(l0)+14))
y=x|16
*_u16(a,uint32(l0)+14)=uint16(y)
c= *_i32(a,uint32(l0)+16)
if c==0{goto b
}
j= *_i32(a,uint32(c)+20)
if j==0{goto b
}
z= *_i32(a,uint32(c)+8)
A= *_i32(a,uint32(c)+16)
d=A
k=j
i:B=int32(*_u8(a,uint32(d+8)))
if B==0{goto d
}
C= *_i32(a,uint32(d))
D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(D)+20)
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,l0,C,l1)
a=m.M
G=m.ExcPending
if G!=0{goto e
}
if F!=0{goto d
}
b=0
a:Q=int32(*_u16(a,uint32(l0)+14))
R=Q&65519
*_u16(a,uint32(l0)+14)=uint16(R)
i=b
c:S=m.G0
m.G0=S+32
return i
h:base.Wasm_trap_unreachable()
for{}
b:h=1
e= *_i32(a,uint32(l0)+24)
if e==0{b=h
goto a
}
n= *_i32(a,uint32(e)+20)
if n==0{b=h
goto a
}
H= *_i32(a,uint32(e)+8)
I= *_i32(a,uint32(e)+16)
f=I
o=n
j:J=int32(*_u8(a,uint32(f+8)))
if J==0{goto f
}
K= *_i32(a,uint32(f))
L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L)+20)
O=m.T0[N].(func(*base.Module,int32,int32,int32)int32)(m,l0,K,l1)
a=m.M
P=m.ExcPending
if P!=0{goto e
}
if O!=0{goto f
}
b=0
goto a
d:l=k-1
if l!=0{d=d+(32-z<<2&16)
k=l
goto i
}
goto b
e:return 0
g:b=h
goto a
f:p=o-1
if p!=0{f=f+(32-H<<2&16)
o=p
goto j
}
goto g
goto g
}
func Fn5404(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,e,n,o,c,g,p,q,r,s,d,t,h,u int32
var b,i,v,w,x,y,z,A,B,C,D,E,F,f,G,H int32
var I,J,K,L,N,O,P,Q int32
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
e=l-16
m.G0=e
n= *_i32(a,uint32(l0)+28)
if n!=0{goto f
}
c= *_i32(a,uint32(l0)+16)
g=c-32
p= *_i32(a,uint32(g))
if p==0{goto g
}
d=c-82
t=int32(*_u8(a,uint32(d)))
if t&16!=0{goto h
}
b=c-96
i= *_i32(a,uint32(b))
v= *_i32(a,uint32(i)+40)
if v==0{goto c
}
f=c-88
G=int32(*(*uint16)(unsafe.Add(a,_consts[51])))
*_u16(a,uint32(f)+4)=uint16(G)
H= *(*int32)(unsafe.Add(a,_consts[52]))
*_i32(a,uint32(f))=H
I= *_i32(a,uint32(i)+40)
J=m.T0[I].(func(*base.Module,int32)int32)(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto i
}
P=int32(*_u16(a,uint32(d)))
Q=P&65534
*_u16(a,uint32(d))=uint16(Q)
*_i32(a,uint32(l1)+8)=3
b:m.G0=e+16
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{goto b
}
a:return
g:q= *_i32(a,uint32(c)+16)
r= *_i32(a,uint32(q)+4)
*_i32(a,uint32(e))=r+20
Fn13876(m,0,9022203,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
h:h=0
Fn13876(m,h,8852646,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
c:w= *_i32(a,uint32(b))
x= *_i32(a,uint32(w)+8)
y=m.T0[x].(func(*base.Module,int32,int32,int64)int32)(m,b,0,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto c
}
A= *_i32(a,uint32(b))
B= *_i32(a,uint32(A)+36)
if B!=0{goto j
}
k:E=int32(*_u16(a,uint32(d)))
F=E&65534
*_u16(a,uint32(d))=uint16(F)
*_i32(a,uint32(l1)+8)=3
goto b
j:C=Fn5403(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto c
}
goto k
i:L=Fn37990(m,f,9432357)
a=m.M
if L!=0{goto l
}
d: *_i32(a,uint32(l1)+8)=2
goto b
l:N= *_i32(a,uint32(g))
Fn5343(m,N,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
goto d
}
func Fn5798(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,o,p,q,r,s,d,t,u,v,e,h,w,i,x int32
var y,z,A,B,f,j,C,k,D,g,E,l,F,G,c int32
_=A
n=m.G0
b=n-16
m.G0=b
*_i64(a,uint32(b))=0
o=Fn9457(m)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(b)+12)=o
Fn9452(m,b,l1,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *_i32(a,uint32(b)+12)
Fn9459(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
d= -1
t= *(*int32)(unsafe.Add(a,_consts[13]))
if t!=0{c=d
goto a
}
Fn5827(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v= *(*int32)(unsafe.Add(a,_consts[13]))
if v!=0{goto c
}
y= *_i32(a,uint32(l0)+16)
if y!=0{goto d
}
g= *_i32(a,uint32(l1))
E= *_i32(a,uint32(l1)+4)
l= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=l
*_i32(a,uint32(l0)+4)=E
*_i32(a,uint32(l0))=g
if l&65280!=0{goto e
}
f:G= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+16)=G
c=0
a:m.G0=b+16
return c
b:return 0
c:e= *_i32(a,uint32(b))
h= *_i32(a,uint32(e)+4)
if h&64!=0{c=d
goto a
}
w= *_i32(a,uint32(e))
i=w-1
*_i32(a,uint32(e))=i
if i!=0{c=d
goto a
}
if h&128!=0{goto g
}
Fn11415(m,e)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c=d
goto a
g:Fn38023(m,e)
a=m.M
c=d
goto a
d:z= *(*int32)(unsafe.Add(a,_consts[53]))
A=Fn11991(m,z,0,9556787,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
f= *_i32(a,uint32(b))
j= *_i32(a,uint32(f)+4)
if j&64!=0{c=d
goto a
}
C= *_i32(a,uint32(f))
k=C-1
*_i32(a,uint32(f))=k
if k!=0{c=d
goto a
}
if j&128!=0{goto h
}
Fn11415(m,f)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
c=d
goto a
h:Fn38023(m,f)
a=m.M
c=d
goto a
e:F= *_i32(a,uint32(g))
*_i32(a,uint32(g))=F+1
goto f
}
func Fn5842(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var p,z,d,q,r,A,B,f,C,s,t,D,g,h,i,u int32
var v,w,j,x,k,c,E,l,F,G,H,y,I,J,n,e int32
var o,K,b int32
_=I
p=0
z=m.G0
d=z-16
m.G0=d
if l6!=0{goto f
}
g:if l2==0{goto h
}
B= *_i32(a,uint32(l2)+16)
f=Fn5892(m,l0,l1,l2+20,B,l6)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
if f==0{goto i
}
s=1
t= *_i32(a,uint32(f))
D= *_i32(a,uint32(t)+16)
if D!=l1{e=s
goto d
}
g=0
if l1==g{k=g
goto e
}
h=t+20
i=l0
u=l1
j:v=int32(*_u8(a,uint32(h)))
w=int32(*_u8(a,uint32(i)))
if v==w{goto k
}
k=v-w
e:if k!=0{e=s
goto d
}
c=f
l:if l3!=0{goto a
}
E= *_i32(a,uint32(c)+32)
if E!=0{goto a
}
l=int32(*_u16(a,uint32(c)+268))
if l&8!=0{goto a
}
if l&64==0{goto m
}
G=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if G!=1{goto a
}
n:H=Fn13251(m,c+40,8693447,14)
a=m.M
if H!=0{goto a
}
y= -1
if l6==0{b=y
goto b
}
*_i32(a,uint32(d))=l0
I=Fn13850(m,l6,0,8878253,d)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
b=y
b:m.G0=d+16
return b
f: *_i32(a,uint32(l6))=0
goto g
d:if l5!=0{goto o
}
p:o= -1
if base.B2i32(e==0)|int32(uint32(l4&8)>>3)!=0{b=o
goto b
}
if l6==0{b=o
goto b
}
Fn11415(m,l6)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
b=o
goto b
h:q=0
r=Fn5892(m,l0,l1,q,q,l6)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
if r!=0{c=r
goto l
}
e=p
goto d
c:return 0
i:e=p
goto d
k:j=1
x=u-j
if x!=0{h=h+j
i=i+j
u=x
goto j
}
k=g
goto e
a:n=0
if l5==n{b=n
goto b
}
*_i32(a,uint32(l5))=c
b=n
goto b
m:if l&32==0{goto a
}
F=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if F&1!=0{goto n
}
goto a
o: *_i32(a,uint32(l5))=0
goto p
}
func Fn5852(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,A,c,q,j,r,k,l,B,s,C,d,D,E,g,F int32
var n,G,H,I,J,K,L,N,O,t,u,P,Q,R,h,e int32
var S,T,v,w,o,U,i,V,f,W,X,x,y,z,Y,b int32
_=Q
p=0
A=m.G0
c=A-16
m.G0=c
*_i32(a,uint32(l1))=p
q= *(*int32)(unsafe.Add(a,_consts[55]))
if q!=0{d=q
goto c
}
j=0
r= *(*int32)(unsafe.Add(a,_consts[21]))
if r==j{d=j
goto c
}
k=r
d:l= *_i32(a,uint32(k)+12)
if l!=0{goto e
}
f:s= *_i32(a,uint32(k)+32)
if s!=0{k=s
goto d
}
d=j
c:if d==0{goto g
}
g=d+20
F= *_i32(a,uint32(d)+16)
n=0
G=Fn5842(m,g,F,l0,n,8,n,n)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G==0{b=p
goto a
}
I=Fn11941(m,9155448,24)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if I==0{goto h
}
N=Fn10881(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N!=0{b= -1
goto a
}
t=0
*_i32(a,uint32(c)+12)=t
u=Fn11241(m,g,9137603,26,c+12,t)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if u==0{goto i
}
w= *_i32(a,uint32(c)+12)
if w!=0{goto j
}
o=d
k:U= *_i32(a,uint32(o)+16)
i=Fn5846(m,u,o+20,U,l0,0,l1)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
f= *_i32(a,uint32(c)+12)
if f==0{b=i
goto a
}
W=int32(*_u8(a,uint32(f)+4))
if W&64!=0{b=i
goto a
}
X= *_i32(a,uint32(f))
x=X-1
*_i32(a,uint32(f))=x
if x!=0{b=i
goto a
}
y=f
z=i
l:Fn11415(m,y)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
b=z
a:m.G0=c+16
return b
m:C= *_i32(a,uint32(l)+104)
d=C
goto c
e:B=int32(*_u8(a,uint32(l)))
if B!=1{goto m
}
goto f
g:D=Fn11471(m,8712489)
a=m.M
E=m.ExcPending
if E==0{*_i32(a,uint32(l1))=D
b= -1
goto a
}
b:return 0
h:K=Fn11471(m,8683512)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(l1))=K
b= -1
goto a
i: *_i32(a,uint32(c))=g
Q=Fn13850(m,l1,0,9591069,c)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
h= -1
e= *_i32(a,uint32(c)+12)
if e==0{b=h
goto a
}
S=int32(*_u8(a,uint32(e)+4))
if S&64!=0{b=h
goto a
}
T= *_i32(a,uint32(e))
v=T-1
*_i32(a,uint32(e))=v
if v==0{y=e
z=h
goto l
}
b=h
goto a
j:o=w
goto k
}
func Fn5888(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,s,t,l,n,i,g,u,v,e,w,x,o,y,c,p int32
var b,q,z,A,B,C,D,h,E,r,F,G,j int32
var H,I,f,J,d,K int64
k=Fn5886(m,l0,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if k==0{goto f
}
if l2!=0{goto g
}
b=l0
h:q=int32(*_u16(a,uint32(b)+122))
if q&8!=0{j=0
goto d
}
if q&256!=0{goto i
}
r=b- -64
j:f= *_i64(a,uint32(r))
switch l1{case 0:goto k
case 1:goto l
case 2:goto m
default:d=0
}
c:if d<f{goto n
}
K=int64(*_u32(a,uint32(b)))
if f+K<d{j= -1
goto d
}
F=Fn11225(m,k,d,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=F
d:return j
a:return 0
f:return-1
g:t= *_i32(a,uint32(l0)+108)
if t==0{c=l0
goto b
}
l=l0
n=l0
o:i=0
g=Fn5885(m,l)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if g==0{c=i
goto b
}
v= *_i32(a,uint32(g)+108)
if v==0{goto p
}
e=Fn5885(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if e==0{c=i
goto b
}
x= *_i32(a,uint32(e)+108)
if x==0{goto q
}
o=Fn5885(m,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if o!=e{l=e
n=o
goto o
}
c=i
b:if c!=0{goto r
}
p=l0
s:b=p
goto h
p:c=g
goto b
q:c=e
goto b
r:p=c
goto s
i:z= *(*int32)(unsafe.Add(a,_consts[56]))
A= *_i32(a,uint32(b)+104)
B= *_i32(a,uint32(A)+264)
C= *_i32(a,uint32(z+B*12)+8)
D= *_i32(a,uint32(b)+116)
h=C+D<<4
E= *_i32(a,uint32(h))
if E!=0{goto e
}
H= *_i64(a,uint32(h)+8)
if H!=0{goto e
}
I= *_i64(a,uint32(b)+64)
*_i64(a,uint32(h)+8)=I
e:r=h+8
goto j
k:d=f
goto c
l:d=f
goto c
m:J=int64(*_u32(a,uint32(b)))
d=J+f
goto c
n:return-1
}
func Fn5896(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,p,q,r,c,s,t,u,e,b,f,v,g,w int32
var x,y,h,z,A,B,C,D,d,E,F,G,i int32
var j,k int64
_=o
*_i32(a,uint32(l2))=0
l= *_i32(a,uint32(l1)+88)
if l==2{goto c
}
b= *_i32(a,uint32(l1)+108)
if b!=0{goto d
}
e:h=Fn11160(m,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+80)=h
if h==0{goto f
}
C= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+20)=C
D=int32(*_u16(a,uint32(l1)+122))
d=2
E=D|d
*_u16(a,uint32(l1)+122)=uint16(E)
F=int32(*_u16(a,uint32(l0)+268))
G=F|d
*_u16(a,uint32(l0)+268)=uint16(G)
*_i32(a,uint32(l1)+88)=d
*_i32(a,uint32(l1)+16)=438
k=0
*_i64(a,uint32(l1)+8)=k
i=0
*_i32(a,uint32(l1))=i
*_i64(a,uint32(l1)+64)=k
return i
c:n= *_i32(a,uint32(l1)+80)
o=Fn11227(m,n,0)
a=m.M
p=m.ExcPending
if p==0{q= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+20)=q
r=int32(*_u16(a,uint32(l1)+122))
c=2
s=r|c
*_u16(a,uint32(l1)+122)=uint16(s)
t=int32(*_u16(a,uint32(l0)+268))
u=t|c
*_u16(a,uint32(l0)+268)=uint16(u)
*_i32(a,uint32(l1)+88)=c
*_i32(a,uint32(l1)+16)=438
j=0
*_i64(a,uint32(l1)+8)=j
e=0
*_i32(a,uint32(l1))=e
*_i64(a,uint32(l1)+64)=j
return e
}
a:return 0
d:f= *_i32(a,uint32(b)+4)
if f&64!=0{goto b
}
v= *_i32(a,uint32(b))
g=v-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
if f&128!=0{goto g
}
Fn11415(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b: *_i32(a,uint32(l1)+108)=0
x=int32(*_u16(a,uint32(l1)+122))
y=x<<25>>31&48
*_u8(a,uint32(l1)+112)=uint8(y)
goto e
g:Fn38023(m,b)
a=m.M
goto b
f:A=Fn11471(m,8944369)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l2))=A
return-1
}
func Fn5982(m*base.Module,l0 int32,l1 int64)int64{a:=m.M
var e,k,t,d,f,u,l,n,v,g,o,w,c int64
var x,y,z,b,p,q,h,A,B,C,D,r,i,j,E,F int32
var G,H,s,I,J int32
e=0
x=m.G0
y=m.G4
if x-y<65536{goto d
}
z=m.G0
b=z-32
m.G0=b
p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(l0))
h=0
k=e
e:A= *_i32(a,uint32(q)+4)
m.T0[A].(func(*base.Module,int32,int32))(m,b+16,p)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C= *(*int32)(unsafe.Add(a,_consts[13]))
if C!=0{c=e
goto a
}
t= *_i64(a,uint32(b)+16)
d=t<<(uint(base.I64_extend_i32_u(h<<3))%64)|k
D= *_i32(a,uint32(b)+24)
r=D+h
if uint32(r)<8{h=r
k=d
goto e
}
if l1== -1{goto f
}
f=l1+1
if f&l1==0{goto g
}
u=base.I64_rem_u_s(int64(-1),f)
l= -2-u
if uint64(d)<=uint64(l){o=d
goto c
}
i=1
h:j=0
n=0
i:E= *_i32(a,uint32(q)+4)
m.T0[E].(func(*base.Module,int32,int32))(m,b+16,p)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
G= *(*int32)(unsafe.Add(a,_consts[13]))
if G!=0{c=e
goto a
}
v= *_i64(a,uint32(b)+16)
g=v<<(uint(base.I64_extend_i32_u(j<<3))%64)|n
H= *_i32(a,uint32(b)+24)
s=H+j
if uint32(s)<8{j=s
n=g
goto i
}
if uint64(g)<=uint64(l){o=g
goto c
}
if i!=50{i=i+1
goto h
}
*_i32(a,uint32(b))=50
I= *(*int32)(unsafe.Add(a,_consts[57]))
Fn13876(m,I,8534374,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
c=e
a:m.G0=b+32
return c
d:base.Wasm_trap_unreachable()
for{}
b:return 0
f:c=d
goto a
g:c=l1&d
goto a
c:w=base.I64_rem_u_s(o,f)
c=w
goto a
}
func Fn5998(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,c,f,v,g,w,e,x,h,y,z,i,j,k,l,A int32
var B,n,b,C,o,D,E,F,G,H,p,I,J,K,L,q int32
var r,N,d,s,t int64
u=m.G0
c=u-16
m.G0=c
f=1
v= *_i32(a,uint32(l0)+28)
if v!=f{goto d
}
e=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==4{goto e
}
h=1
y=Fn11526(m,e,c+8,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto f
}
i=h
j=e
k=9
g:l=0
Fn11503(m,k,i,l,l,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=c+16
return
c:if d<=0{goto h
}
s=4026531840
if uint64(s)<=uint64(d){goto i
}
t=d
j:n=base.I32_wrap_i64(t)
b=Fn11462(m,(n+28)&-8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+16)=n
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
o=b+20
D= *_i32(a,uint32(c)+8)
E=Fn5951(m,o,D,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E== -1{goto k
}
J= *_i32(a,uint32(c)+8)
K=0
*_u8(a,uint32(o+J))=uint8(K)
*_i32(a,uint32(l1))=b
L= *_i32(a,uint32(b)+4)
if L&64!=0{goto l
}
q=262
m: *_i32(a,uint32(l1)+8)=q
goto b
f:N= *_i64(a,uint32(c)+8)
d=N
goto c
d:g=1
Fn11502(m,g,g)
a=m.M
w=m.ExcPending
if w==0{i=0
j=0
k=f
goto g
}
a:return
e:r= *_i64(a,uint32(e))
*_i64(a,uint32(c)+8)=r
d=r
goto c
h:Fn11511(m,1,9435437,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
i:t=s
goto j
k:G=int32(*_u8(a,uint32(b)+4))
if G&64!=0{goto b
}
H= *_i32(a,uint32(b))
p=H-1
*_i32(a,uint32(b))=p
if p!=0{goto b
}
Fn11415(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
l:q=6
goto m
}
func Fn6384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,w,b,x,l,y,f,z,A,n,o,B,p,q,C,g int32
var h,i,j,D,d,r,E,F,G,s,H,t,I,e,u,J int32
var K,v,L,N,k int32
c=0
w=m.G0
b=w-16
m.G0=b
*_i32(a,uint32(b)+8)=c
*_i64(a,uint32(b))=0
x= *_i32(a,uint32(l0)+28)
if x!=2{goto f
}
f=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto g
}
n=1
o=Fn11520(m,f,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if o!=0{p=o
goto b
}
g=f
h=4
i=n
j=9
c:Fn11503(m,j,i,0,h,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k= -1
d:m.G0=b+16
return k
h:d= *_i32(a,uint32(q))
r= *_i32(a,uint32(d)+24)
if r==0{k= -1
goto d
}
E=Fn37997(m,l2)
a=m.M
Fn6483(m,b,r+1,l2,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn6526(m,b,p,l1,l6)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
s= *_i32(a,uint32(d)+20)
if s!=0{goto i
}
j:L= *_i32(a,uint32(b))
*_i32(a,uint32(l4))=L
N= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l5))=N
k=0
goto d
f:l=2
Fn11502(m,l,l)
a=m.M
y=m.ExcPending
if y==0{g=c
h=c
i=c
j=1
goto c
}
a:return 0
b:q=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==7{goto h
}
g=q
h=6
i=2
j=9
goto c
g:A= *_i32(a,uint32(f))
p=A
goto b
i:H= *_i32(a,uint32(d)+8)
if l3!=0{goto k
}
t=0
l:I= *_i32(a,uint32(d)+16)
e=I
u=s
m:J=int32(*_u8(a,uint32(e+8)))
if J!=0{goto n
}
e:v=u-1
if v!=0{e=e+(32-H<<2&16)
u=v
goto m
}
goto j
k:t=l1
goto l
n:Fn6523(m,b,e,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto e
goto e
}
func Fn6406(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var i,j,a,k,l,n,c,d,e,f,o,p,q,r,s,g int32
var h int32
i=0
j=m.G0
a=j-96
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+80))=0
*(*int64)(unsafe.Add(b,uint32(a)+72))= -1
*(*uint8)(unsafe.Add(b,uint32(a)+71))=uint8(i)
k= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a- -64)))=a+71
*(*int32)(unsafe.Add(b,uint32(a)+48))=a+92
*(*int32)(unsafe.Add(b,uint32(a)+52))=a+88
*(*int32)(unsafe.Add(b,uint32(a)+56))=a+80
*(*int32)(unsafe.Add(b,uint32(a)+60))=a+72
l=Fn11538(m,k,9138393,a+48)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto b
}
h= -1
c:m.G0=a+96
return h
a:return 0
b:c= *(*int32)(unsafe.Add(b,uint32(a)+72))
d= *(*int32)(unsafe.Add(b,uint32(a)+80))
e= *(*int32)(unsafe.Add(b,uint32(a)+88))
f= *(*int32)(unsafe.Add(b,uint32(a)+92))
o=int32(*(*uint8)(unsafe.Add(b,uint32(a)+71)))
if o==1{goto d
}
*(*int32)(unsafe.Add(b,uint32(a)+44))=c
*(*int32)(unsafe.Add(b,uint32(a)+40))=d
*(*int32)(unsafe.Add(b,uint32(a)+36))=e
*(*int32)(unsafe.Add(b,uint32(a)+32))=f
r=Fn6514(m,l1,l4,l2,9187493,9076371,a+32)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
g=r
e: *(*int32)(unsafe.Add(b,uint32(l3)))=g
h=0
goto c
d: *(*int32)(unsafe.Add(b,uint32(a+20)))=3
*(*int32)(unsafe.Add(b,uint32(a+16)))=9193539
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=d
*(*int32)(unsafe.Add(b,uint32(a)+4))=e
*(*int32)(unsafe.Add(b,uint32(a)))=f
p=Fn6514(m,l1,l4,l2,9187493,8600318,a)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
g=p
goto e
}
func Fn6446(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{b:=m.M
var h,a,i,j,k,c,d,l,n,o,p,q,r,s,t,u int32
var v,w,x,y,z,A,e int32
var B,f,C,g int64
h=m.G0
a=h-80
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+72))=0
*(*int64)(unsafe.Add(b,uint32(a)+64))=0
*(*int64)(unsafe.Add(b,uint32(a)+32))= -1
i= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+16)))=a+52
*(*int32)(unsafe.Add(b,uint32(a+20)))=a+40
*(*int32)(unsafe.Add(b,uint32(a+24)))=a+32
*(*int32)(unsafe.Add(b,uint32(a)))=a+60
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+48
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+56
*(*int32)(unsafe.Add(b,uint32(a)+12))=a+44
j=Fn11538(m,i,8784299,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto b
}
e= -1
c:m.G0=a+80
return e
a:return 0
b:if l3!=0{goto d
}
c=4
e:B= *(*int64)(unsafe.Add(b,uint32(a)+32))
if B<0{goto f
}
d=c
g:l=Fn37997(m,l2)
b=m.M
Fn6483(m,a- -64,d,l2,l)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(b,uint32(a)+60))
p= *(*int32)(unsafe.Add(b,uint32(a)+48))
Fn6525(m,a- -64,o,p,l1,l6)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *(*int32)(unsafe.Add(b,uint32(a)+56))
s= *(*int32)(unsafe.Add(b,uint32(a)+44))
Fn6484(m,a- -64,r,s)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(b,uint32(a)+52))
v= *(*int32)(unsafe.Add(b,uint32(a)+40))
Fn6484(m,a- -64,u,v)
b=m.M
w=m.ExcPending
if w!=0{goto a
}
f= *(*int64)(unsafe.Add(b,uint32(a)+32))
if 0<=f{goto h
}
i:z= *(*int32)(unsafe.Add(b,uint32(a)+64))
*(*int32)(unsafe.Add(b,uint32(l4)))=z
A= *(*int32)(unsafe.Add(b,uint32(a)+68))
*(*int32)(unsafe.Add(b,uint32(l5)))=A
e=0
goto c
d:c=5
goto e
f:d=3
goto g
h:if l3!=0{goto j
}
g=f
k:Fn6521(m,a- -64,g)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
goto i
j:Fn6484(m,a- -64,9187542,5)
b=m.M
x=m.ExcPending
if x!=0{goto a
}
C= *(*int64)(unsafe.Add(b,uint32(a)+32))
g=C
goto k
}
func Fn6448(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,b,l,d,n,o,p,e,f,g,h,q,r,s,t,u int32
var v,w,i,x,y,c int32
var j,z,A,B,C,D,E int64
k=m.G0
b=k-48
m.G0=b
*_i32(a,uint32(b)+40)=0
*_i64(a,uint32(b)+32)=0
j= -1
*_i64(a,uint32(b)+24)=j
*_i64(a,uint32(b)+16)=j
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+16
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b))=b+12
d= -1
n=Fn11538(m,l,8792711,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{c=d
goto b
}
p= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(p))
f= *_i32(a,uint32(e)+24)
if f<=0{c=d
goto b
}
z= *_i64(a,uint32(b)+24)
if 0<=z{goto c
}
g=0
d:A= *_i64(a,uint32(b)+16)
if 0<=A{goto e
}
h=0
f:Fn6483(m,b+32,f<<1+g+h|1,9319764,5)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
B= *_i64(a,uint32(b)+24)
if 0<=B{goto g
}
h:D= *_i64(a,uint32(b)+16)
if 0<=D{goto i
}
j:v=Fn6449(m,b+32,e,l1,l4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i= *_i32(a,uint32(b)+32)
if v<0{goto k
}
*_i32(a,uint32(l2))=i
y= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l3))=y
c=0
b:m.G0=b+48
return c
a:return 0
c:g=2
goto d
e:h=2
goto f
g:Fn6484(m,b+32,9187542,5)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
C= *_i64(a,uint32(b)+24)
Fn6521(m,b+32,C)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto h
i:Fn6484(m,b+32,9268562,5)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
E= *_i64(a,uint32(b)+16)
Fn6521(m,b+32,E)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto j
k:Fn11415(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=d
goto b
}
func Fn6467(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,u,b,j,v,e,w,x,k,l,y,n,o,p,q,r int32
var s,z,f,g,h,i,A,c,B,C,D,E,F,G,t int32
d=0
u=m.G0
b=u-16
m.G0=b
*_i32(a,uint32(b)+8)=d
*_i64(a,uint32(b))=0
j= *_i32(a,uint32(l0)+28)
if j&-2!=2{goto e
}
e=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==6{goto f
}
k=1
l=Fn11520(m,e,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if l!=0{n=l
goto c
}
f=e
g=k
h=4
i=9
d:Fn11503(m,i,g,0,h,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
t= -1
g:m.G0=b+16
return t
b:Fn6483(m,b,c|2,9214525,6)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn6526(m,b,n,l1,l4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn6523(m,b,l0- -64,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if c!=0{goto h
}
i:F= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=F
G= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=G
t=0
goto g
j:c=base.B2i32(s!=0)
goto b
k:c=0
goto b
e:Fn11502(m,2,3)
a=m.M
v=m.ExcPending
if v==0{f=d
g=d
h=d
i=1
goto d
}
a:return 0
c:if j==2{c=0
goto b
}
o=int32(*_u8(a,uint32(l0)+88))
if o==3{c=1
goto b
}
p=2
if o==p{goto k
}
q=3
r=l0+80
s=Fn11523(m,r,q)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if s!=2{goto j
}
f=r
g=q
h=p
i=9
goto d
f:x= *_i32(a,uint32(e))
n=x
goto c
h:Fn6484(m,b,9220026,10)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l5))= -559038242
goto i
}
func Fn6500(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,b,f,d,l,n,c,e,o,h,p,q,r,s,g,t int32
var i,u,v,w,x,y,z,j int32
_=x
k=m.G0
b=k-32
m.G0=b
if 0<l2{goto e
}
f:m.G0=b+32
return
e:f=0
g:d=Fn6501(m,l0,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d==0{goto h
}
switch l3-1{case 0:goto i
case 1:goto j
case 2:goto b
default:}
c:c= *_i32(a,uint32(b)+12)
if 2<=uint32(c){goto k
}
if c==0{goto l
}
r=int32(*_u8(a,uint32(d)))
s= *_i32(a,uint32(r<<2)+uint32(_consts[36]))
g=s
d: *_i32(a,uint32(b)+16)=g
t= *_i32(a,uint32(g)+4)
if t&64!=0{goto m
}
i=262
n: *_i32(a,uint32(b)+24)=i
o:w= *_i32(a,uint32(l1))
x=Fn13302(m,w,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn11415(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
p:j=f+1
if l2!=j{f=j
goto g
}
goto f
a:return
h:Fn11567(m,l1,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto p
b:u= *_i32(a,uint32(b)+12)
Fn6502(m,l0,d,u,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto o
i:if f&1==0{goto b
}
goto c
j:if f&1==0{goto c
}
goto b
k:e=Fn11465(m,c,1,24)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(e)+16)=c
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
h=e+20
if c!=0{goto q
}
r:p=0
*_u8(a,uint32(c+h))=uint8(p)
g=e
goto d
q:base.MemoryCopy(m,h,d,c)
goto r
l:q= *(*int32)(unsafe.Add(a,_consts[37]))
g=q
goto d
m:i=6
goto n
}
func Fn6640(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,v,w,x,k,y,z,l,A,B,e,f,n,o,C int32
var g,h,p,i,q,D,E,F,r,c,d,G,H,s,I,j int32
var J,t,K int32
u=m.G0
b=u-32
m.G0=b
v= *_i32(a,uint32(l0)+28)
w=int32(*_u8(a,uint32(l0)+24))
x= *(*int32)(unsafe.Add(a,_consts[58]))
*_i32(a,uint32(b)+4)=x
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
if w==8{goto c
}
k=0
d:y=Fn11539(m,v,k,9211129,b)
a=m.M
z=m.ExcPending
if z!=0{goto e
}
if y== -1{goto f
}
l= *_i32(a,uint32(b)+28)
A=int32(*_u8(a,uint32(l)+8))
if A==8{goto g
}
h: *_i32(a,uint32(l1)+8)=2
a:m.G0=b+32
return
c:k=l0+16
goto d
e:return
f: *_i32(a,uint32(l1)+8)=2
goto a
i:f= *_i32(a,uint32(b)+24)
n=0
o= *_i32(a,uint32(e))
if n<o{goto j
}
k:c=0
l:if c==0{goto m
}
d= *_i32(a,uint32(c))
G=int32(*_u8(a,uint32(c)+8))
if G!=10{goto n
}
j= *_i32(a,uint32(d)+8)
J= *_i32(a,uint32(d)+12)
t= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l1)+8)=t
*_i32(a,uint32(l1)+4)=J
*_i32(a,uint32(l1))=j
if t&65280==0{goto a
}
K= *_i32(a,uint32(j))
*_i32(a,uint32(j))=K+1
goto a
g:B= *_i32(a,uint32(l))
e= *_i32(a,uint32(B-8))
if e!=0{goto i
}
goto h
j:C= *_i32(a,uint32(e)+4)
g=C
h=n
p=o
o:i= *_i32(a,uint32(g))
if i!=f{goto p
}
q:F= *_i32(a,uint32(e)+8)
c=F-h
goto l
b:r=p-1
if r!=0{g=g+4
h=h-16
p=r
goto o
}
goto k
p:q= *_i32(a,uint32(f)+16)
D= *_i32(a,uint32(i)+16)
if q!=D{goto b
}
E=Fn37983(m,f+20,i+20,q)
a=m.M
if E!=0{goto b
}
goto q
m: *_i32(a,uint32(l1)+8)=1
goto a
n:H= *_i32(a,uint32(c)+4)
s= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=s
*_i32(a,uint32(l1)+4)=H
*_i32(a,uint32(l1))=d
if s&65280==0{goto a
}
I= *_i32(a,uint32(d))
*_i32(a,uint32(d))=I+1
goto a
}
func Fn6967(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,b,f,o,g,p,q,r,s,t,u,v,w,x,y int32
var z,A,B,c,h,C,i,D,e,E,F,G,d,j,H,k int32
var I,J int32
var K int64
_=E
Fn6968(m,l0,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
b= *_i32(a,uint32(n)+136)
if b==0{goto b
}
f= *_i32(a,uint32(b)+4)
if f&64!=0{goto b
}
o= *_i32(a,uint32(b))
g=o-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
if f&128!=0{goto f
}
Fn11415(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:q= *_i32(a,uint32(l0))
Fn6480(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0))
Fn11415(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+20)
Fn13313(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+uint32(_consts[59]))
Fn13313(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+20)
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+uint32(_consts[59]))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c= *_i32(a,uint32(l0)+uint32(_consts[60]))
if c==0{goto c
}
h= *_i32(a,uint32(c)+4)
if h&64!=0{goto c
}
C= *_i32(a,uint32(c))
i=C-1
*_i32(a,uint32(c))=i
if i!=0{goto c
}
if h&128!=0{goto g
}
Fn11415(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:e= *_i32(a,uint32(l0)+uint32(_consts[61]))
if e==0{goto d
}
K= *_i64(a,uint32(l0)+uint32(_consts[62]))
if K!=0{goto h
}
d=e
i:j= *_i32(a,uint32(d)+4)
if j&64!=0{goto d
}
H= *_i32(a,uint32(d))
k=H-1
*_i32(a,uint32(d))=k
if k!=0{goto d
}
if j&128!=0{goto j
}
Fn11415(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d:if l1!=0{goto k
}
e:return
a:return
f:Fn38023(m,b)
a=m.M
goto b
g:Fn38023(m,c)
a=m.M
goto c
h:E=Fn13309(m,28089568,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+uint32(_consts[61]))
d=G
goto i
j:Fn38023(m,d)
a=m.M
goto d
k:Fn11415(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto e
goto e
}
func Fn7730(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,k,l,e,n,o,p,q,r,f,g,s,t,b,u int32
var v,h,w,x,y,z,A,B,C,D,E,F,G,H int32
var i,j int64
_,_,_,_,_,_,_,_=o,q,w,y,A,C,E,G
c= *_i32(a,uint32(l1))
d=c+80
k=int32(*_u8(a,uint32(c)+88))
if k==10{goto d
}
e=d
e:n=int32(*_u8(a,uint32(e)+8))
if n!=3{goto c
}
if l2==1{goto f
}
q=Fn15442(m,l0,9007405,8879606)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c:f= *_i32(a,uint32(l1))
g=f+96
s=int32(*_u8(a,uint32(f)+104))
if s==10{goto g
}
b=g
h:u=int32(*_u8(a,uint32(b)+8))
switch u-4{case 0:goto i
default:case 2:goto j
}
b:return
d:l= *_i32(a,uint32(d))
e=l+8
goto e
f:o=Fn15442(m,l0,9007424,9426750)
a=m.M
p=m.ExcPending
if p==0{goto c
}
a:return
g:t= *_i32(a,uint32(g))
b=t+8
goto h
i:i= *_i64(a,uint32(b))
if l2==1{goto k
}
j=i-1
if 2<uint64(j){goto b
}
switch base.I32_wrap_i64(j)-1{case 0:goto l
case 1:goto m
default:}
C=Fn15442(m,l0,8942006,8451195)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
j:v= *_i32(a,uint32(b))
h=v+20
if l2==1{goto n
}
y=Fn15442(m,l0,8942006,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
n:w=Fn15442(m,l0,8640273,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
k:if i!=1{goto b
}
A=Fn15442(m,l0,8640273,8451152)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
m:G=Fn15442(m,l0,8942006,8655138)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
l:E=Fn15442(m,l0,8942006,8926477)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
}
func Fn7882(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,b,R,S,T,U,V,k,q,r,s,W,c,t,X,Y int32
var Z,g,aa,ab,d,e,ac,u,ad,ae,v,af,ag,ah,l,w int32
var h,n,x,y,z,o,f,ai,A,B,aj,i,C,D,ak,E int32
var F,al,G,H,p,I,J,j,K,L,am,N,O,P int32
_=Y
Q=m.G0
b=Q-16
m.G0=b
R= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
S=Fn11538(m,R,8391991,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto c
}
k= *_i32(a,uint32(b)+12)
q=int32(*_u8(a,uint32(k)+8))
if q==10{goto d
}
c=k
t=q
e:if t&255!=6{goto f
}
g= *_i32(a,uint32(c))
aa=int32(*_u8(a,uint32(c)+9))
if aa!=0{goto g
}
h:d= *_i32(a,uint32(g)+16)
e=Fn11462(m,(d+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
u=e+20
if d!=0{goto i
}
j:ad=0
*_u8(a,uint32(d+u))=uint8(ad)
ae=int32(*_u8(a,uint32(c)+9))
if ae!=0{goto k
}
l: *_i32(a,uint32(c))=e
*_i32(a,uint32(c)+8)=262
ag= *_i32(a,uint32(b)+12)
ah= *_i32(a,uint32(ag))
l=ah
m:w=l+20
h= *_i32(a,uint32(l)+16)
n=0
if h==n{goto b
}
x=h&3
y=1
if 4<=uint32(h){goto n
}
I=y
J=n
o:j=w+J
K=I
L=x
p:am=int32(*_u8(a,uint32(j)))
N=K+am
*_u8(a,uint32(j))=uint8(N)
O=1
P=L-O
if P!=0{j=j+O
K=int32(uint32(N)>>8)
L=P
goto p
}
b:m.G0=b+16
return
a:return
c:U= *(*int32)(unsafe.Add(a,_consts[13]))
Fn7880(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
d:r= *_i32(a,uint32(k))
s=r+8
*_i32(a,uint32(b)+12)=s
W=int32(*_u8(a,uint32(r)+16))
c=s
t=W
goto e
f:X= *(*int32)(unsafe.Add(a,_consts[63]))
Y=Fn11970(m,X,9050945,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
g:ab= *_i32(a,uint32(g))
if uint32(ab)<2{l=g
goto m
}
goto h
i:base.MemoryCopy(m,u,g+20,d)
goto j
k:v= *_i32(a,uint32(c))
af= *_i32(a,uint32(v))
*_i32(a,uint32(v))=af-1
goto l
n:z=y
o=n
q:f=w+o
ai=int32(*_u8(a,uint32(f)))
A=z+ai
*_u8(a,uint32(f))=uint8(A)
B=f+1
aj=int32(*_u8(a,uint32(B)))
i=8
C=aj+int32(uint32(A)>>(uint(i)%32))
*_u8(a,uint32(B))=uint8(C)
D=f+2
ak=int32(*_u8(a,uint32(D)))
E=ak+int32(uint32(C)>>(uint(i)%32))
*_u8(a,uint32(D))=uint8(E)
F=f+3
al=int32(*_u8(a,uint32(F)))
G=al+int32(uint32(E)>>(uint(i)%32))
*_u8(a,uint32(F))=uint8(G)
H=int32(uint32(G)>>(uint(i)%32))
p=o+4
if h&-4!=p{z=H
o=p
goto q
}
if x==0{goto b
}
I=H
J=p
goto o
}
func Fn7951(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,r,s,e,t,u,v,w,x,c,y,z int32
var A,d,B,f,C,g,D,h,i,E,j,F,k,G,l int32
n=m.G0
b=n-32
m.G0=b
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+28
p=Fn11538(m,o,8549570,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto d
}
e= *_i32(a,uint32(b)+20)
t= *_i32(a,uint32(b)+16)
if e!=t{goto e
}
w= *_i32(a,uint32(b)+24)
x=m.G0
c=x-16
y= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+12)=y
*_i32(a,uint32(c)+8)=w
z=0
*_u8(a,uint32(c)+7)=uint8(z)
A=1
*_u8(a,uint32(c)+6)=uint8(A)
if e!=0{goto f
}
b:G=int32(*_u8(a,uint32(c)+6))
l=int32(*_u8(a,uint32(c)+7))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(G+(l+l)-1)
c:m.G0=b+32
return
a:return
d:r= *(*int32)(unsafe.Add(a,_consts[13]))
Fn7880(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
e:u= *(*int32)(unsafe.Add(a,_consts[63]))
Fn11514(m,u,1,8825874,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
f:d=e-1
g:B=int32(*_u8(a,uint32(c)+7))
f=int32(*_u8(a,uint32(c)+6))
C= *_i32(a,uint32(c)+8)
g=int32(*_u8(a,uint32(C+d)))
D= *_i32(a,uint32(c)+12)
h=int32(*_u8(a,uint32(D+d)))
i=8
E=B|f&int32(uint32(g-h)>>(uint(i)%32))
*_u8(a,uint32(c)+7)=uint8(E)
j=1
F=f&int32(uint32(g^h-j)>>(uint(i)%32))
*_u8(a,uint32(c)+6)=uint8(F)
k=d-j
if k!= -1{d=k
goto g
}
goto b
goto b
}
func Fn7995(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,b,N,O,P,Q,R,S,T,l,U,V,c,t,W,u int32
var v,f,X,n,g,w,h,x,y,z,d,o,A,i,e,Y int32
var j,Z,aa,B,C,ab,ac,ad,D,E,ae,af,ag,F,G,ah int32
var ai,aj,p,q,k,r,H,ak,al,am,s,I,an,J,K,ao int32
var ap,aq int32
var ar int64
_=ap
L=m.G0
b=L-32
m.G0=b
N= *_i32(a,uint32(l0)+28)
O= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(b)+4)=O
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+20
P=Fn11538(m,N,8603560,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto d
}
T= *_i32(a,uint32(b)+24)
ar=int64(*_u32(a,uint32(b)+20))
l=base.I32_wrap_i64(ar)
U= *_i32(a,uint32(b)+28)
V= *_i32(a,uint32(U))
c=V-256
t=c+228
W=int32(*_u8(a,uint32(t)))
if W!=0{goto e
}
v=0
f:if l!=0{goto g
}
h:if v==0{goto b
}
ao= *(*int32)(unsafe.Add(a,_consts[63]))
ap=Fn11970(m,ao,8647430,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b:m.G0=b+32
return
a:return
d:R= *(*int32)(unsafe.Add(a,_consts[13]))
Fn7880(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
e:Fn36925(m,c)
a=m.M
u=0
*_i32(a,uint32(c+224))=u
*_u8(a,uint32(t))=uint8(u)
v= -1
goto f
g:f=c+224
X= *_i32(a,uint32(f))
n=X
g=0
i:if n==168{goto j
}
h=n
k:x=g+T
y=168-h
z=l-g
if uint32(y)<uint32(z){goto l
}
d=z
m:o=0
if d==o{goto c
}
A=d&3
if 4<=uint32(d){goto n
}
q=o
o:k=c+(h+q)
r=x+q
H=A
p:ak=int32(*_u8(a,uint32(k)))
al=int32(*_u8(a,uint32(r)))
am=ak^al
*_u8(a,uint32(k))=uint8(am)
s=1
I=H-s
if I!=0{k=k+s
r=r+s
H=I
goto p
}
c:an= *_i32(a,uint32(f))
J=an+d
*_i32(a,uint32(f))=J
K=g+d
if uint32(K)<uint32(l){n=J
g=K
goto i
}
goto h
j:Fn36925(m,c)
a=m.M
w=0
*_i32(a,uint32(f))=w
h=w
goto k
l:d=y
goto m
n:i=o
q:e=i+(c+h)
Y=int32(*_u8(a,uint32(e)))
j=x+i
Z=int32(*_u8(a,uint32(j)))
aa=Y^Z
*_u8(a,uint32(e))=uint8(aa)
B=1
C=e+B
ab=int32(*_u8(a,uint32(C)))
ac=int32(*_u8(a,uint32(j+B)))
ad=ab^ac
*_u8(a,uint32(C))=uint8(ad)
D=2
E=e+D
ae=int32(*_u8(a,uint32(E)))
af=int32(*_u8(a,uint32(j+D)))
ag=ae^af
*_u8(a,uint32(E))=uint8(ag)
F=3
G=e+F
ah=int32(*_u8(a,uint32(G)))
ai=int32(*_u8(a,uint32(j+F)))
aj=ah^ai
*_u8(a,uint32(G))=uint8(aj)
p=i+4
if d&-4!=p{i=p
goto q
}
if A==0{goto c
}
q=p
goto o
}
func Fn7999(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,b,N,O,P,Q,R,S,T,l,U,V,c,t,W,u int32
var v,f,X,n,g,w,h,x,y,z,d,o,A,i,e,Y int32
var j,Z,aa,B,C,ab,ac,ad,D,E,ae,af,ag,F,G,ah int32
var ai,aj,p,q,k,r,H,ak,al,am,s,I,an,J,K,ao int32
var ap,aq int32
var ar int64
_=ap
L=m.G0
b=L-32
m.G0=b
N= *_i32(a,uint32(l0)+28)
O= *(*int32)(unsafe.Add(a,_consts[65]))
*_i32(a,uint32(b)+4)=O
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+20
P=Fn11538(m,N,8603560,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto d
}
T= *_i32(a,uint32(b)+24)
ar=int64(*_u32(a,uint32(b)+20))
l=base.I32_wrap_i64(ar)
U= *_i32(a,uint32(b)+28)
V= *_i32(a,uint32(U))
c=V-256
t=c+228
W=int32(*_u8(a,uint32(t)))
if W!=0{goto e
}
v=0
f:if l!=0{goto g
}
h:if v==0{goto b
}
ao= *(*int32)(unsafe.Add(a,_consts[63]))
ap=Fn11970(m,ao,8647430,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b:m.G0=b+32
return
a:return
d:R= *(*int32)(unsafe.Add(a,_consts[13]))
Fn7880(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
e:Fn36925(m,c)
a=m.M
u=0
*_i32(a,uint32(c+224))=u
*_u8(a,uint32(t))=uint8(u)
v= -1
goto f
g:f=c+224
X= *_i32(a,uint32(f))
n=X
g=0
i:if n==136{goto j
}
h=n
k:x=g+T
y=136-h
z=l-g
if uint32(y)<uint32(z){goto l
}
d=z
m:o=0
if d==o{goto c
}
A=d&3
if 4<=uint32(d){goto n
}
q=o
o:k=c+(h+q)
r=x+q
H=A
p:ak=int32(*_u8(a,uint32(k)))
al=int32(*_u8(a,uint32(r)))
am=ak^al
*_u8(a,uint32(k))=uint8(am)
s=1
I=H-s
if I!=0{k=k+s
r=r+s
H=I
goto p
}
c:an= *_i32(a,uint32(f))
J=an+d
*_i32(a,uint32(f))=J
K=g+d
if uint32(K)<uint32(l){n=J
g=K
goto i
}
goto h
j:Fn36925(m,c)
a=m.M
w=0
*_i32(a,uint32(f))=w
h=w
goto k
l:d=y
goto m
n:i=o
q:e=i+(c+h)
Y=int32(*_u8(a,uint32(e)))
j=x+i
Z=int32(*_u8(a,uint32(j)))
aa=Y^Z
*_u8(a,uint32(e))=uint8(aa)
B=1
C=e+B
ab=int32(*_u8(a,uint32(C)))
ac=int32(*_u8(a,uint32(j+B)))
ad=ab^ac
*_u8(a,uint32(C))=uint8(ad)
D=2
E=e+D
ae=int32(*_u8(a,uint32(E)))
af=int32(*_u8(a,uint32(j+D)))
ag=ae^af
*_u8(a,uint32(E))=uint8(ag)
F=3
G=e+F
ah=int32(*_u8(a,uint32(G)))
ai=int32(*_u8(a,uint32(j+F)))
aj=ah^ai
*_u8(a,uint32(G))=uint8(aj)
p=i+4
if d&-4!=p{i=p
goto q
}
if A==0{goto c
}
q=p
goto o
}
func Fn8852(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,y,b,f,z,g,A,c,B,h,i,C,D,d,E,j int32
var F,k,l,n,o,p,G,H,I,J,K,L,N,q,O,r int32
var s,t,u,v,P,Q,R,S int32
var T int64
var w,x float64
e=0
y=m.G0
b=y-4208
m.G0=b
f=1
z= *_i32(a,uint32(l0)+28)
if z!=f{goto c
}
c=l0+48
B=int32(*_u8(a,uint32(l0)+56))
if B!=6{goto d
}
D= *_i32(a,uint32(c))
d=D
e:E= *_i32(a,uint32(d)+16)
j=d+20
F=Fn37997(m,j)
a=m.M
if E==F{goto f
}
k=1
g:l=c
n=k
o=9
p=16
h:Fn11503(m,o,n,0,p,l)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b+4208
return
f:H=Fn10879(m,j,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto i
}
J=Fn10881(m,b+16)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto j
}
L=Fn14099(m,b+16,b+4112)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto k
}
r= *(*int32)(unsafe.Add(a,_consts[66]))
s= *(*int32)(unsafe.Add(a,_consts[67]))
if s==0{goto l
}
u=s
m:if uint32(r)<=76{goto n
}
v=0
o:P=int32(*_u16(a,uint32(v<<1)+uint32(_consts[68])))
Q= *_i32(a,uint32(u)+20)
R=Fn37851(m,P+26781896,Q)
a=m.M
*_i32(a,uint32(b))=R
Fn10898(m,0,2,8635152,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
c:g=1
Fn11502(m,g,g)
a=m.M
A=m.ExcPending
if A==0{l=e
n=e
o=f
p=0
goto h
}
a:return
d:h=1
i=Fn11520(m,c,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if i!=0{d=i
goto e
}
k=h
goto g
i: *_i32(a,uint32(l1)+8)=2
goto b
j: *_i32(a,uint32(l1)+8)=2
goto b
k:T= *_i64(a,uint32(b)+uint32(_consts[69]))
w=base.F64_convert_i64_u(T)
q= *_i32(a,uint32(b)+uint32(_consts[70]))
if q!=0{goto p
}
O= *_i32(a,uint32(b)+uint32(_consts[20]))
x=base.F64_mul(w,base.F64_convert_i32_u(O))
q: *_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=x
goto b
p:x=base.F64_mul(base.F64_convert_i32_u(q),w)
goto q
l:t=28255024
*(*int32)(unsafe.Add(a,_consts[67]))=t
u=t
goto m
n:v=r
goto o
}
func Fn8853(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,y,b,f,z,g,A,c,B,h,i,C,D,d,E,j int32
var F,k,l,n,o,p,G,H,I,J,K,L,N,q,O,r int32
var s,t,u,v,P,Q,R,S int32
var T int64
var w,x float64
e=0
y=m.G0
b=y-4208
m.G0=b
f=1
z= *_i32(a,uint32(l0)+28)
if z!=f{goto c
}
c=l0+48
B=int32(*_u8(a,uint32(l0)+56))
if B!=6{goto d
}
D= *_i32(a,uint32(c))
d=D
e:E= *_i32(a,uint32(d)+16)
j=d+20
F=Fn37997(m,j)
a=m.M
if E==F{goto f
}
k=1
g:l=c
n=k
o=9
p=16
h:Fn11503(m,o,n,0,p,l)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b+4208
return
f:H=Fn10879(m,j,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto i
}
J=Fn10881(m,b+16)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto j
}
L=Fn14099(m,b+16,b+4112)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto k
}
r= *(*int32)(unsafe.Add(a,_consts[66]))
s= *(*int32)(unsafe.Add(a,_consts[67]))
if s==0{goto l
}
u=s
m:if uint32(r)<=76{goto n
}
v=0
o:P=int32(*_u16(a,uint32(v<<1)+uint32(_consts[68])))
Q= *_i32(a,uint32(u)+20)
R=Fn37851(m,P+26781896,Q)
a=m.M
*_i32(a,uint32(b))=R
Fn10898(m,0,2,8635152,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
c:g=1
Fn11502(m,g,g)
a=m.M
A=m.ExcPending
if A==0{l=e
n=e
o=f
p=0
goto h
}
a:return
d:h=1
i=Fn11520(m,c,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if i!=0{d=i
goto e
}
k=h
goto g
i: *_i32(a,uint32(l1)+8)=2
goto b
j: *_i32(a,uint32(l1)+8)=2
goto b
k:T= *_i64(a,uint32(b)+uint32(_consts[71]))
w=base.F64_convert_i64_u(T)
q= *_i32(a,uint32(b)+uint32(_consts[70]))
if q!=0{goto p
}
O= *_i32(a,uint32(b)+uint32(_consts[20]))
x=base.F64_mul(w,base.F64_convert_i32_u(O))
q: *_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=x
goto b
p:x=base.F64_mul(base.F64_convert_i32_u(q),w)
goto q
l:t=28255024
*(*int32)(unsafe.Add(a,_consts[67]))=t
u=t
goto m
n:v=r
goto o
}
func Fn8961(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,B,c,e,l,C,f,D,E,n,o,F,p,g,G,q int32
var H,I,h,r,s,t,J,i,j,k,u,v,w,x,K,L int32
var d,N,y,z,O,P,A int32
var Q int64
b=0
B=m.G0
c=B-16
m.G0=c
*_i64(a,uint32(c)+8)=11
e= *_i32(a,uint32(l0)+28)
if uint32(e-4)<=4294967292{goto f
}
f=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==6{goto g
}
n=1
o=Fn11520(m,f,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if o!=0{p=o
goto c
}
i=f
j=n
k=4
d:u=9
v=i
w=k
x=j
h:Fn11503(m,u,x,0,w,v)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
i:m.G0=c+16
return
b:N= *_i32(a,uint32(c)+8)
if d!=0{goto j
}
y=0
k:z=Fn8952(m,p,1,N,y)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1))=z
P= *_i32(a,uint32(z)+4)
if P&64!=0{goto l
}
A=262
m: *_i32(a,uint32(l1)+8)=A
goto i
n:L= *_i32(a,uint32(h))
d=L
goto b
f:l=1
Fn11502(m,l,3)
a=m.M
C=m.ExcPending
if C==0{u=l
v=b
w=b
x=b
goto h
}
a:return
c:if e==1{d=b
goto b
}
g=l0- -64
G=int32(*_u8(a,uint32(l0)+72))
if G==4{goto o
}
q=2
H=Fn11526(m,g,c+8,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto e
}
i=g
j=q
k=0
goto d
g:E= *_i32(a,uint32(f))
p=E
goto c
e:if e!=3{d=b
goto b
}
h=l0+80
r=int32(*_u8(a,uint32(l0)+88))
if r==6{goto n
}
if r==1{d=b
goto b
}
s=3
t=Fn11520(m,h,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if t!=0{d=t
goto b
}
i=h
j=s
k=5
goto d
o:Q= *_i64(a,uint32(g))
*_i64(a,uint32(c)+8)=Q
goto e
j:y=d+20
goto k
l:A=6
goto m
}
func Fn8985(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,E,b,F,G,l,u,H,e,h,c,I,d,J,K,L int32
var N,v,n,O,w,i,P,x,j,k,Q,R,o,y,S,z int32
var A,T,B,C,U,p,q,r,D,s,t,V,f int32
g=0
E=m.G0
b=E-16
m.G0=b
if l1!=0{goto f
}
g:F=Fn11225(m,l0,0,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{f=g
goto b
}
l=0
u=Fn11221(m,l0,l,l,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if u==0{f=g
goto b
}
e=u
h=g
c=g
h:I= *(*int32)(unsafe.Add(a,_consts[72]))
if I!=0{B=h
C=c
goto c
}
d=Fn11471(m,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+4)=b+12
K=Fn37960(m,e,9097381,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=2{j=h
k=c
goto d
}
N=Fn37997(m,d)
a=m.M
v=Fn37984(m,d,95,N+1)
a=m.M
if v!=0{goto i
}
n=d
j:O=Fn37990(m,8826803,n)
a=m.M
if O==0{goto k
}
i=h
l:P=Fn37990(m,8504552,n)
a=m.M
if P!=0{goto m
}
x= *_i32(a,uint32(b)+12)
if i!=0{z=x
A=i
goto e
}
j=0
k=x
d:Fn11415(m,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn11415(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
o=0
y=Fn11221(m,l0,o,o,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if y!=0{e=y
h=j
c=k
goto h
}
p=j
q=k
n:r=0
D=base.B2i32(p==r)|base.B2i32(q==r)
if D!=0{goto o
}
s=16
p:if l1==0{f=s
goto b
}
if D!=0{f=s
goto b
}
t=Fn11470(m,1,24)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(t)+4)=q
*_i32(a,uint32(t))=p
*_i32(a,uint32(l1))=t
f=16
b:m.G0=b+16
return f
f: *_i32(a,uint32(l1))=0
goto g
a:return 0
c:Fn11415(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p=B
q=C
goto n
q:Fn11415(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
B=A
C=z
goto c
e:goto q
i:n=v+1
goto j
k:w= *_i32(a,uint32(b)+12)
if c!=0{z=c
A=w
goto e
}
i=w
goto l
m:j=i
k=c
goto d
o:s=r
goto p
}
func Fn9003(m*base.Module,l0 int32){a:=m.M
var k,b,l,n,o,e,p,c,q,f,g,d,r,s,h,t int32
var u,v,w,x,y,z,A,B,i,C,D,E,F,G,H,I int32
var J,j,K,L,N int32
_,_=A,H
k=m.G0
b=k-80
m.G0=b
l= *_i32(a,uint32(l0)+44)
if l==0{goto d
}
e:o= *(*int32)(unsafe.Add(a,_consts[73]))
if o==0{goto f
}
Fn9005(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+64)=x
Fn9006(m,1,b- -64)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[73]))
if z!=0{goto c
}
A=Fn10962(m,9783798,9)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:i= *_i32(a,uint32(l0)+44)
if i!=0{goto g
}
Fn9005(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(b)+36)=E
*_i32(a,uint32(b)+32)=8743810
Fn9007(m,2,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[73]))
if G==0{goto h
}
i:Fn11006(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b+80
return
j:j= *_i32(a,uint32(l0)+20)
K= *(*int32)(unsafe.Add(a,_consts[73]))
if K==0{goto k
}
*_i32(a,uint32(b)+16)=j
Fn9004(m,9742251,b+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
d:n= *_i32(a,uint32(l0)+48)
if n==0{goto j
}
goto e
f:e= *_i32(a,uint32(l0)+20)
p=Fn37997(m,e)
a=m.M
c=Fn9404(m,e,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=c+20
g= *_i32(a,uint32(c)+16)
if g!=0{goto l
}
m:t= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+56)=t
*_i32(a,uint32(b)+52)=c
*_i32(a,uint32(b)+48)=c
Fn9004(m,9790254,b+48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn11415(m,c)
a=m.M
v=m.ExcPending
if v==0{goto c
}
a:return
l:d=f
n:r=int32(*_u8(a,uint32(d)))
s=int32(*_u8(a,uint32(r)+uint32(_consts[33])))
*_u8(a,uint32(d))=uint8(s)
h=d+1
if uint32(h)<uint32(f+g){d=h
goto n
}
goto m
g:m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
h:H=Fn10962(m,9783798,9)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto i
k: *_i32(a,uint32(b))=j
Fn9004(m,9779819,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
goto b
}
func Fn9021(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,u,e,j,k,l,v,n,o,p,q,w,r,s int32
var f,x,c,d,y,t,z,b,A,B,C,D int32
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto d
}
if g==0{goto b
}
e=l0+48
j=int32(*_u8(a,uint32(l0)+56))
if j==6{goto e
}
k=1
if j==k{goto b
}
l=Fn11520(m,e,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l!=0{s=l
goto c
}
n=9
o=5
p=e
q=k
f:Fn11503(m,n,q,0,o,p)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
b:b=Fn11437(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+16)=5
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
B=0
*_u8(a,uint32(b)+25)=uint8(B)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
C= *(*int32)(unsafe.Add(a,_consts[74]))
*_i32(a,uint32(b)+20)=C
D=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
*_u8(a,uint32(b)+24)=uint8(D)
return
c:f=Fn11610(m,s+20)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f==0{goto g
}
c=Fn37997(m,f)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
t=d+20
if c!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
z=0
*_u8(a,uint32(c+t))=uint8(z)
return
e:r= *_i32(a,uint32(e))
if r==0{goto b
}
s=r
goto c
d:h=1
i=0
Fn11502(m,i,h)
a=m.M
u=m.ExcPending
if u==0{n=h
o=i
p=0
q=0
goto f
}
a:return
g: *_i32(a,uint32(l1)+8)=2
return
h:base.MemoryCopy(m,t,f,c)
goto i
}
func Fn9329(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,h,G,b,i,H,j,k,I,J,l,n,o,c,p,K int32
var q,r,L,N,s,t,u,d,v,O,w,x,P,Q,y,z int32
var A,B,R,e,f,C,D,E,F,S int32
g=0
h= *_i32(a,uint32(l0)+28)
if uint32(h-5)<=4294967293{goto d
}
b=l0+48
i=int32(*_u8(a,uint32(l0)+56))
if i!=6{goto e
}
J= *_i32(a,uint32(b))
l=J
f:n=l
o=0
g:c=l0- -64
p=int32(*_u8(a,uint32(l0)+72))
if p!=6{goto h
}
N= *_i32(a,uint32(c))
s=N
i:t=s
u=0
j:d=l0+80
v=int32(*_u8(a,uint32(l0)+88))
if v!=6{goto k
}
Q= *_i32(a,uint32(d))
y=Q
l:z=y
A=0
m:if h!=3{goto n
}
B=0
o:Fn9330(m,l1,o,n,u,t,A,z,B,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
c:Fn11503(m,F,E,0,C,D)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
d:Fn11502(m,3,4)
a=m.M
G=m.ExcPending
if G==0{C=0
D=g
E=g
F=1
goto c
}
a:return
b:C=26
D=e
E=f
F=9
goto c
e:if i==7{goto p
}
j=1
k=Fn11520(m,b,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if k!=0{l=k
goto f
}
e=b
f=j
goto b
p:H= *_i32(a,uint32(b))
n=0
o=H
goto g
h:if p==7{goto q
}
q=2
r=Fn11520(m,c,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if r==0{e=c
f=q
goto b
}
s=r
goto i
q:K= *_i32(a,uint32(c))
t=0
u=K
goto j
k:if v==7{goto r
}
w=3
x=Fn11520(m,d,w)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if x==0{e=d
f=w
goto b
}
y=x
goto l
r:O= *_i32(a,uint32(d))
z=0
A=O
goto m
n:B=l0+96
goto o
}
func Fn9645(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,D,n,E,g,o,p,q,F,r,s,t,u,G,v int32
var w,H,I,c,d,J,e,f,K,h,L,x,i,N,y,z int32
var b,O,P,Q,A,B,R,S,j,T,C,U int32
_=P
k=0
l=1
D= *_i32(a,uint32(l0)+28)
if D!=l{goto g
}
g=l0+48
o=int32(*_u8(a,uint32(l0)+56))
if o==6{goto h
}
p=1
if o==p{goto d
}
q=Fn11520(m,g,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if q!=0{c=q
goto e
}
r=9
s=g
t=p
u=5
i:Fn11503(m,r,t,0,u,s)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
c:return
f:j= *_i32(a,uint32(l0)+16)
T= *_i32(a,uint32(l0)+20)
C= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=C
*_i32(a,uint32(l1)+4)=T
*_i32(a,uint32(l1))=j
if C&65280==0{goto c
}
U= *_i32(a,uint32(j))
*_i32(a,uint32(j))=U+1
goto c
e:d=0
J=m.G0
e=J-16
m.G0=e
f=c+20
K= *_i32(a,uint32(c)+16)
h=f+K
if f==d{b=d
goto b
}
if uint32(h)<=uint32(f){b=d
goto b
}
L=int32(*_u8(a,uint32(f)))
switch L-65{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57:goto j
default:b=d
}
b:if b!=1{goto k
}
A=d
l:m.G0=e+16
if A== -1{goto c
}
B= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(B)+16)
Fn11636(m,R,B,8932470,6,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto f
d:w= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(w)+16)
Fn11632(m,H,w,8932470,6)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto f
h:v= *_i32(a,uint32(g))
if v!=0{c=v
goto e
}
goto d
g:n=1
Fn11502(m,n,n)
a=m.M
E=m.ExcPending
if E==0{r=l
s=k
t=k
u=0
goto i
}
a:return
j:x=c+21
if uint32(h)<=uint32(x){b=1
goto b
}
i=x
m:N=int32(*_u8(a,uint32(i)))
switch N-43{case 0,2,3,5,6,7,8,9,10,11,12,13,14,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79:goto n
default:b=0
goto b
}
o:b=y
goto b
n:y=1
z=i+y
if z!=h{i=z
goto m
}
goto o
k: *_i32(a,uint32(e))=8932470
O= *(*int32)(unsafe.Add(a,_consts[76]))
P=Fn11991(m,O,0,9057210,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
A= -1
goto l
}
func Fn9646(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,F,o,G,i,p,q,r,H,s,t,u,v,I,w int32
var x,J,K,d,y,L,e,f,N,g,b,j,O,P,Q,z int32
var A,B,c,h,R,S,T,C,D,U,V,k,W,E,X int32
_=S
l=0
n=1
F= *_i32(a,uint32(l0)+28)
if F!=n{goto i
}
i=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==6{goto j
}
q=1
if p==q{goto e
}
r=Fn11520(m,i,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if r!=0{d=r
goto f
}
s=9
t=i
u=q
v=5
k:Fn11503(m,s,u,0,v,t)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
c:return
g:k= *_i32(a,uint32(l0)+16)
W= *_i32(a,uint32(l0)+20)
E= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=W
*_i32(a,uint32(l1))=k
if E&65280==0{goto c
}
X= *_i32(a,uint32(k))
*_i32(a,uint32(k))=X+1
goto c
f:y=0
L=m.G0
e=L-16
m.G0=e
f=d+20
N= *_i32(a,uint32(d)+16)
g=f+N
if f==y{goto l
}
if g==0{goto m
}
if uint32(g)<=uint32(f){c=1
goto b
}
b=f
n:j=0
O=int32(*_u8(a,uint32(b)))
switch O-33{case 0,3,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,25,26,28,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:z=b
goto h
default:c=j
case 4:goto o
}
b:h=c
d:if h!=1{goto p
}
C=y
q:m.G0=e+16
if C== -1{goto c
}
D= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(D)+16)
Fn11636(m,U,D,8701616,8,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto g
e:x= *_i32(a,uint32(l0)+16)
J= *_i32(a,uint32(x)+16)
Fn11632(m,J,x,8701616,8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto g
j:w= *_i32(a,uint32(i))
if w!=0{d=w
goto f
}
goto e
i:o=1
Fn11502(m,o,o)
a=m.M
G=m.ExcPending
if G==0{s=n
t=l
u=l
v=0
goto k
}
a:return
l:h=0
goto d
m:h=0
goto d
r:c=A
goto b
h:A=1
B=z+A
if uint32(B)<uint32(g){b=B
goto n
}
goto r
o:if g-b<3{goto s
}
P=int32(*_u8(a,uint32(b)+1))
switch P-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto t
default:c=j
goto b
}
s:h=0
goto d
t:Q=int32(*_u8(a,uint32(b)+2))
switch Q-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:z=b+2
goto h
default:c=j
goto b
}
p: *_i32(a,uint32(e))=8701616
R= *(*int32)(unsafe.Add(a,_consts[76]))
S=Fn11991(m,R,0,9057210,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
C= -1
goto q
}
func Fn9650(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,F,o,G,i,p,q,r,H,s,t,u,v,I,w int32
var x,J,K,d,y,L,e,f,N,g,b,j,O,P,Q,z int32
var A,B,c,h,R,S,T,C,D,U,V,k,W,E,X int32
_=S
l=0
n=1
F= *_i32(a,uint32(l0)+28)
if F!=n{goto i
}
i=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==6{goto j
}
q=1
if p==q{goto e
}
r=Fn11520(m,i,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if r!=0{d=r
goto f
}
s=9
t=i
u=q
v=5
k:Fn11503(m,s,u,0,v,t)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
c:return
g:k= *_i32(a,uint32(l0)+16)
W= *_i32(a,uint32(l0)+20)
E= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=W
*_i32(a,uint32(l1))=k
if E&65280==0{goto c
}
X= *_i32(a,uint32(k))
*_i32(a,uint32(k))=X+1
goto c
f:y=0
L=m.G0
e=L-16
m.G0=e
f=d+20
N= *_i32(a,uint32(d)+16)
g=f+N
if f==y{goto l
}
if g==0{goto m
}
if uint32(g)<=uint32(f){c=1
goto b
}
b=f
n:j=0
O=int32(*_u8(a,uint32(b)))
switch O-33{case 0,3,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:z=b
goto h
default:c=j
case 4:goto o
}
b:h=c
d:if h==0{goto p
}
C=y
q:m.G0=e+16
if C== -1{goto c
}
D= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(D)+16)
Fn11636(m,U,D,8404567,5,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto g
e:x= *_i32(a,uint32(l0)+16)
J= *_i32(a,uint32(x)+16)
Fn11632(m,J,x,8404567,5)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto g
j:w= *_i32(a,uint32(i))
if w!=0{d=w
goto f
}
goto e
i:o=1
Fn11502(m,o,o)
a=m.M
G=m.ExcPending
if G==0{s=n
t=l
u=l
v=0
goto k
}
a:return
l:h=0
goto d
m:h=0
goto d
r:c=A
goto b
h:A=1
B=z+A
if uint32(B)<uint32(g){b=B
goto n
}
goto r
o:if g-b<3{goto s
}
P=int32(*_u8(a,uint32(b)+1))
switch P-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto t
default:c=j
goto b
}
s:h=0
goto d
t:Q=int32(*_u8(a,uint32(b)+2))
switch Q-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:z=b+2
goto h
default:c=j
goto b
}
p: *_i32(a,uint32(e))=8404567
R= *(*int32)(unsafe.Add(a,_consts[76]))
S=Fn11991(m,R,0,9057210,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
C= -1
goto q
}
func Fn9651(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,F,o,G,i,p,q,r,H,s,t,u,v,I,w int32
var x,J,K,d,y,L,e,f,N,g,b,j,O,P,Q,z int32
var A,B,c,h,R,S,T,C,D,U,V,k,W,E,X int32
_=S
l=0
n=1
F= *_i32(a,uint32(l0)+28)
if F!=n{goto i
}
i=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==6{goto j
}
q=1
if p==q{goto e
}
r=Fn11520(m,i,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if r!=0{d=r
goto f
}
s=9
t=i
u=q
v=5
k:Fn11503(m,s,u,0,v,t)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
c:return
g:k= *_i32(a,uint32(l0)+16)
W= *_i32(a,uint32(l0)+20)
E= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=W
*_i32(a,uint32(l1))=k
if E&65280==0{goto c
}
X= *_i32(a,uint32(k))
*_i32(a,uint32(k))=X+1
goto c
f:y=0
L=m.G0
e=L-16
m.G0=e
f=d+20
N= *_i32(a,uint32(d)+16)
g=f+N
if f==y{goto l
}
if g==0{goto m
}
if uint32(g)<=uint32(f){c=1
goto b
}
b=f
n:j=0
O=int32(*_u8(a,uint32(b)))
switch O-33{case 0,3,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:z=b
goto h
default:c=j
case 4:goto o
}
b:h=c
d:if h==0{goto p
}
C=y
q:m.G0=e+16
if C== -1{goto c
}
D= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(D)+16)
Fn11636(m,U,D,8490075,8,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto g
e:x= *_i32(a,uint32(l0)+16)
J= *_i32(a,uint32(x)+16)
Fn11632(m,J,x,8490075,8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto g
j:w= *_i32(a,uint32(i))
if w!=0{d=w
goto f
}
goto e
i:o=1
Fn11502(m,o,o)
a=m.M
G=m.ExcPending
if G==0{s=n
t=l
u=l
v=0
goto k
}
a:return
l:h=0
goto d
m:h=0
goto d
r:c=A
goto b
h:A=1
B=z+A
if uint32(B)<uint32(g){b=B
goto n
}
goto r
o:if g-b<3{goto s
}
P=int32(*_u8(a,uint32(b)+1))
switch P-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto t
default:c=j
goto b
}
s:h=0
goto d
t:Q=int32(*_u8(a,uint32(b)+2))
switch Q-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:z=b+2
goto h
default:c=j
goto b
}
p: *_i32(a,uint32(e))=8490075
R= *(*int32)(unsafe.Add(a,_consts[76]))
S=Fn11991(m,R,0,9057210,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
C= -1
goto q
}
func Fn9692(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,h,p,q,f,r,s,t,u,v,w,x,y,i,b,c int32
var g,z,A,j,B,C,d,e,D,k,l,n int32
if l1!=0{goto d
}
b=l0
e:c= *_i32(a,uint32(b)+16)
if c==0{goto b
}
g= *_i32(a,uint32(b)+20)
if g==0{goto b
}
z= *_i32(a,uint32(b)+28)
if z==0{goto f
}
g:j=1
B=Fn13786(m,9165946,j,c,g-c,9165802,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=B
h:n=0
i:return n
d:o=int32(*_u8(a,uint32(l0)+172))
if o==0{goto j
}
k:y= *_i32(a,uint32(l0)+168)
if y!=0{goto l
}
i=0
m:b=l0+i
goto e
j:h=l0+168
Fn9766(m,l0,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+168)
if q==0{goto c
}
f=l0+84
r=Fn9752(m,f,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{n= -1
goto i
}
t= *_i32(a,uint32(h))
u=Fn9770(m,f,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto c
}
Fn9780(m,f,23633176)
a=m.M
w=m.ExcPending
if w==0{base.MemoryFill(m,f,int32(0),int32(84))
return-1
}
a:return 0
c:x=1
*_u8(a,uint32(l0)+172)=uint8(x)
goto k
l:i=84
goto m
b: *_i32(a,uint32(l2)+8)=1
goto h
n:d=g-c
e=Fn11462(m,(d+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
k=e+20
if d!=0{goto o
}
p: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=e
l=0
*_u8(a,uint32(d+k))=uint8(l)
return l
f:A= *_i32(a,uint32(b)+32)
if A==0{goto n
}
goto g
o:base.MemoryCopy(m,k,c,d)
goto p
}
func Fn9773(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,b,f,g,h,i,j,k,l,n,o,p,c int32
if uint32(l2)<=uint32(l1){goto b
}
b=l2-l1
if b<=1{goto c
}
h=int32(*_u8(a,uint32(l1)+1))
switch h-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto d
default:}
o= *_i32(a,uint32(l0))
Fn9780(m,o,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=1
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0)+8)=l1+c
return 0
b:d= *_i32(a,uint32(l0))
Fn9780(m,d,l3)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l2
return 0
}
a:return 0
c:f= *_i32(a,uint32(l0))
Fn9780(m,f,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l2
return 0
d:if b==2{goto e
}
k=int32(*_u8(a,uint32(l1)+2))
switch k-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto f
default:}
l= *_i32(a,uint32(l0))
Fn9780(m,l,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l1+2
return 0
e:i= *_i32(a,uint32(l0))
Fn9780(m,i,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l2
return 0
f:return l1+3
}
func Fn9974(m*base.Module,l0 int32)int32{a:=m.M
var e,b,c,r,s,t,u,v,w,x,y,i,z,A,d,j int32
var k,B,f,l,C,n,o,D,g,h,E,p,q,F,G,H int32
var I,J int64
e=m.G0
b=e+ -64
m.G0=b
c= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+16)
if r==1{goto d
}
u= *_i32(a,uint32(c)+16)
if u!=11{goto b
}
I= *_i64(a,uint32(c)+20)
J= *_i64(a,uint32(c+23))
if I^8247343735774601055|(J^8386676065534439023)!=0{goto b
}
v= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=v+20
w=Fn9949(m,8517457,e+-32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=w
c:j=95
k=Fn37989(m,d,j)
a=m.M
B=int32(*_u8(a,uint32(k)))
if B==j{goto e
}
f=0
f:if f!=0{goto g
}
h:h= *(*int32)(unsafe.Add(a,_consts[77]))
if h!=0{goto i
}
q=9437024
j: *_i32(a,uint32(b))=q
*_i32(a,uint32(b)+4)=d
F= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(b)+8)=F
*_i32(a,uint32(b)+12)=c+20
G=Fn9949(m,9343077,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn38023(m,d)
a=m.M
m.G0=b- -64
return G
d: *_i32(a,uint32(b)+16)=c+20
s=Fn9949(m,8610139,e+-48)
a=m.M
t=m.ExcPending
if t==0{d=s
goto c
}
a:return 0
b:y= *_i32(a,uint32(l0))
i=20
*_i32(a,uint32(b)+52)=c+i
*_i32(a,uint32(b)+48)=y+i
z=Fn9949(m,8610122,e+-16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=z
goto c
e:f=k
goto f
g:l=f
k:C=45
*_u8(a,uint32(l))=uint8(C)
n=95
o=Fn37989(m,d,n)
a=m.M
D=int32(*_u8(a,uint32(o)))
if D==n{goto l
}
g=0
m:if g!=0{l=g
goto k
}
goto h
l:g=o
goto m
i:E=int32(*_u8(a,uint32(h)))
if E!=0{goto n
}
p=9437024
o:q=p
goto j
n:p=h
goto o
}
func Fn10210(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,o,k,b,p,q,r,s,t,u,v,e,f,j,l,w int32
var x,g,y,z,A,h,B,c,d,C,n,D,E int32
var F int64
i=0
o=m.G0
k=32
b=o-k
m.G0=b
*_i32(a,uint32(b)+28)=i
*_i32(a,uint32(b)+24)=i
F= *(*int64)(unsafe.Add(a,_consts[79]))
*_i64(a,uint32(b)+16)=F
p=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if p&k==i{goto d
}
r= *(*int32)(unsafe.Add(a,_consts[81]))
if r!=0{goto e
}
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+16
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b))=b+28
u=Fn11538(m,t,8785018,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
e=0
f= *(*int32)(unsafe.Add(a,_consts[82]))
if f==0{g=e
goto c
}
j= *_i32(a,uint32(f)+4)
if uint32(j)<=uint32(e){g=e
goto c
}
l=j+ -1
if uint32(j)<=uint32(l){g=e
goto c
}
w= *_i32(a,uint32(f)+12)
x= *_i32(a,uint32(f)+8)
g=w+x*l
c:y= *_i32(a,uint32(b)+28)
z= *_i32(a,uint32(g)+72)
A= *_i32(a,uint32(b)+16)
h=Fn10211(m,y,z,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if h!=0{goto f
}
Fn13870(m,8,9034266,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+32
return
d:Fn13870(m,8,9066203,0)
a=m.M
q=m.ExcPending
if q==0{goto b
}
a:return
e:Fn13870(m,8,9033712,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:c=Fn37997(m,h)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
n=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
D=0
*_u8(a,uint32(c+n))=uint8(D)
Fn38023(m,h)
a=m.M
goto b
g:base.MemoryCopy(m,n,h,c)
goto h
}
func Fn10344(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,w,x,y,k,z,A,B,C,d,l,D,f,n,o int32
var g,E,h,p,q,F,r,i,j,G,s,H,t,u,I,e int32
var v int32
c=m.G0
b=c+ -64
m.G0=b
w= *_i32(a,uint32(l0)+28)
x=int32(*_u8(a,uint32(l0)+24))
y= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(b)+20)=y
*_i32(a,uint32(c+-32))=c+ -8
*_i32(a,uint32(c+-28))=c+ -16
*_i32(a,uint32(b)+16)=c+ -20
*_i32(a,uint32(b)+24)=c+ -4
*_i32(a,uint32(b)+28)=c+ -12
if x==8{goto e
}
k=0
f:z=Fn11539(m,w,k,8549569,c+-48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto b
}
B= *_i32(a,uint32(b)+44)
C= *_i32(a,uint32(B))
d= *_i32(a,uint32(C-8))
if d==0{goto g
}
f= *_i32(a,uint32(b)+60)
if f==0{goto h
}
n=1
o=0
g=Fn15204(m,f,-1,o)
a=m.M
if g==o{h=n
goto d
}
if f==g{h=n
goto d
}
E=int32(*_u8(a,uint32(g)))
h=base.B2i32(E&255!=0)
d:p=h
i:q= *_i32(a,uint32(b)+60)
if p!=0{goto j
}
r= *_i32(a,uint32(b)+56)
i= -1
j=Fn16105(m,d,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if j== -1{e=i
goto c
}
if r!=0{goto k
}
t=j
l:u=Fn16090(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if u== -1{e=i
goto c
}
e=u+t
c:if e== -1{goto m
}
v=3
n: *_i32(a,uint32(l1)+8)=v
b:m.G0=b- -64
return
e:k=l0+16
goto f
a:return
g:l=0
Fn13876(m,l,8520852,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
h:p= -1
goto i
j: *_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=8514941
Fn11511(m,2,8759905,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
k:s=Fn16099(m,d,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if s== -1{e=i
goto c
}
t=s+j
goto l
m:v=2
goto n
}
func Fn10632(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,p,q,b,r,s,t,e,u,v,d,w,f,g,h,i int32
var x,y,c,z,A,j,B,C,D,k,l,E,F,G,H,I int32
var J,K,L,N,n int32
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
b=q-32
m.G0=b
*_i64(a,uint32(b)+24)=0
r= *_i32(a,uint32(l0)+864)
s= *_i32(a,uint32(r)+212)
m.T0[s].(func(*base.Module,int32,int32,int32))(m,l0,b+24,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e= *_i32(a,uint32(b)+24)
if e!=0{goto d
}
e:d=Fn10631(m,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if d!=0{goto f
}
f=9844351
g: *_i32(a,uint32(b))=f
g= *_i32(a,uint32(b)+24)
if g!=0{goto h
}
h=9844351
i: *_i32(a,uint32(b)+4)=h
if l1!=0{goto j
}
i=8612350
k:x=Fn13850(m,b+20,0,i,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c= *_i32(a,uint32(b)+24)
if c!=0{goto l
}
m: *_i32(a,uint32(b)+28)=0
if d!=0{goto n
}
o:k= *_i32(a,uint32(b)+20)
if k==0{goto p
}
H= *_i32(a,uint32(l0)+864)
I= *_i32(a,uint32(H)+12)
J=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,l0,k,x)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+20)
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
n=J
q:m.G0=b+32
return n
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:u= *_i32(a,uint32(e)+16)
v=0
*_u8(a,uint32(e+u)+20)=uint8(v)
goto e
f:f=d
goto g
h:h=g+20
goto i
j:i=8612315
goto k
l:z=int32(*_u8(a,uint32(c)+4))
if z&64!=0{goto b
}
A= *_i32(a,uint32(c))
j=A-1
*_i32(a,uint32(c))=j
if j!=0{goto b
}
Fn11415(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b: *_i32(a,uint32(b)+24)=0
goto m
n:C= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[C].(func(*base.Module,int32))(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto o
p:l= *_i32(a,uint32(l0)+136)
E= *_i32(a,uint32(l)+556)
F= *_i32(a,uint32(E)+4)
m.T0[F].(func(*base.Module,int32,int32,int32,int32))(m,l,2008,9431854,8402354)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=1
goto q
}
func Fn11327(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aY,n,ac,aZ,h,ad,a0,a1,ae,a2,af,a3,ag,ah,o,a4 int32
var ai,B,C,i,aj,a5,a6,ak,a7,al,a8,am,an,p,a9,ao int32
var D,E,j,ap,ba,bb,aq,bc,ar,bd,as,at,q,be,au,F int32
var G,k,av,bf,bg,aw,bh,ax,bi,ay,az,r,bj,aA,H,I int32
var d,b,J,s,bk,K,L,l,aB,N,aC,aD,aE,O,bl,aF int32
var aG,aH,bm,f,aI,bn,bo,aJ,bp,aK,bq,aL,aM,t,br,aN int32
var P,Q,R,bs,aO,S,aP,u,v,aQ,bt,bu,aR,T,aS,U int32
var V,g,W int32
var w,bv,bw,x,bx,by,y,bz,bA,e,bB,bC,aT,X,aU,Y int64
var z,A,bD,bE,aV,bF,bG,Z,bH int64
var c,aW,aa,aX,bI,ab float64
_=bF
aY=m.G0
n=aY-16
m.G0=n
ac= -1
aZ=int32(*_u8(a,uint32(l2)+8))
switch aZ-2{case 0:goto x
case 1:goto y
case 2:goto z
case 3:goto A
case 4:goto B
default:W=ac
}
j:m.G0=n+16
return W
a: *_i32(a,uint32(l0))=g
W=0
goto j
B:d= *_i32(a,uint32(l1))
b= *_i32(a,uint32(l2))
J=int32(*_i8(a,uint32(b)+20))
if 57<J{goto c
}
s= *_i32(a,uint32(b)+16)
if J<=47{goto C
}
D:K=b+20
L=n+8
l=0
aB=int32(*_u8(a,uint32(K)))
N=base.B2i32(aB==45)
aC=K+N
aT=int64(*_i8(a,uint32(aC)))
if base.B2i32(1<uint32(s))&base.B2i32(aT==48)!=0{f=l
goto b
}
if 19<s-N{f=l
goto b
}
X=aT-48
*_i64(a,uint32(L))=X
if aB==45{goto E
}
aD=1
F:if s!=aD{goto G
}
z=X
H:bm=int32(*_u8(a,uint32(K)))
if bm==45{goto I
}
if z<0{f=l
goto b
}
J:f=1
b:if f==0{goto c
}
A= *_i64(a,uint32(n)+8)
aI=0
bn=int32(*_u8(a,uint32(d)+8))
if bn&4!=0{goto K
}
aK= *_i32(a,uint32(d)+16)
bq= *_i32(a,uint32(d)+12)
aL= *_i32(a,uint32(aK+(bq|base.I32_wrap_i64(A))<<2))
if aL== -1{P=aI
goto d
}
aM=aL
L:t=aM+aK
bE= *_i64(a,uint32(t)+16)
if bE!=A{goto k
}
br= *_i32(a,uint32(t)+24)
if br!=0{goto k
}
Q=t
l:g=Q
goto a
A:c= *_f64(a,uint32(l2))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(c)<<1){goto M
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto N
}
ab=c
e=base.I64_trunc_sat_f64_s(c)
m:if base.F64_ne(ab,base.F64_convert_i64_s(e))!=0{W=ac
goto j
}
k= *_i32(a,uint32(l1))
av=0
bf=int32(*_u8(a,uint32(k)+8))
if bf&4!=0{goto O
}
ax= *_i32(a,uint32(k)+16)
bi= *_i32(a,uint32(k)+12)
ay= *_i32(a,uint32(ax+(bi|base.I32_wrap_i64(e))<<2))
if ay== -1{H=av
goto e
}
az=ay
P:r=az+ax
bC= *_i64(a,uint32(r)+16)
if bC!=e{goto n
}
bj= *_i32(a,uint32(r)+24)
if bj!=0{goto n
}
I=r
o:g=I
goto a
z:j= *_i32(a,uint32(l1))
y= *_i64(a,uint32(l2))
ap=0
ba=int32(*_u8(a,uint32(j)+8))
if ba&4!=0{goto Q
}
ar= *_i32(a,uint32(j)+16)
bd= *_i32(a,uint32(j)+12)
as= *_i32(a,uint32(ar+(bd|base.I32_wrap_i64(y))<<2))
if as== -1{F=ap
goto f
}
at=as
R:q=at+ar
bA= *_i64(a,uint32(q)+16)
if bA!=y{goto p
}
be= *_i32(a,uint32(q)+24)
if be!=0{goto p
}
G=q
q:g=G
goto a
y:i= *_i32(a,uint32(l1))
x=1
aj=0
a5=int32(*_u8(a,uint32(i)+8))
if a5&4!=0{goto S
}
al= *_i32(a,uint32(i)+16)
a8= *_i32(a,uint32(i)+12)
am= *_i32(a,uint32(al+(a8|base.I32_wrap_i64(x))<<2))
if am== -1{D=aj
goto g
}
an=am
T:p=an+al
by= *_i64(a,uint32(p)+16)
if by!=x{goto r
}
a9= *_i32(a,uint32(p)+24)
if a9!=0{goto r
}
E=p
s:g=E
goto a
x:h= *_i32(a,uint32(l1))
w=0
ad=0
a0=int32(*_u8(a,uint32(h)+8))
if a0&4!=0{goto U
}
af= *_i32(a,uint32(h)+16)
a3= *_i32(a,uint32(h)+12)
ag= *_i32(a,uint32(af+(a3|base.I32_wrap_i64(w))<<2))
if ag== -1{B=ad
goto h
}
ah=ag
V:o=ah+af
bw= *_i64(a,uint32(o)+16)
if bw!=w{goto t
}
a4= *_i32(a,uint32(o)+24)
if a4!=0{goto t
}
C=o
u:g=C
goto a
h:C=B
goto u
U:bv=int64(*_u32(a,uint32(h)+20))
if uint64(w)<uint64(bv){goto W
}
X:C=0
goto u
W:a1= *_i32(a,uint32(h)+16)
ae=a1+base.I32_wrap_i64(w)<<4
a2=int32(*_u8(a,uint32(ae)+8))
if a2!=0{B=ae
goto h
}
goto X
Y:B=ad
goto h
t:ai= *_i32(a,uint32(o)+12)
if ai!= -1{ah=ai
goto V
}
goto Y
g:E=D
goto s
S:bx=int64(*_u32(a,uint32(i)+20))
if uint64(x)<uint64(bx){goto Z
}
aa:E=0
goto s
Z:a6= *_i32(a,uint32(i)+16)
ak=a6+base.I32_wrap_i64(x)<<4
a7=int32(*_u8(a,uint32(ak)+8))
if a7!=0{D=ak
goto g
}
goto aa
ab:D=aj
goto g
r:ao= *_i32(a,uint32(p)+12)
if ao!= -1{an=ao
goto T
}
goto ab
f:G=F
goto q
Q:bz=int64(*_u32(a,uint32(j)+20))
if uint64(y)<uint64(bz){goto ac
}
ad:G=0
goto q
ac:bb= *_i32(a,uint32(j)+16)
aq=bb+base.I32_wrap_i64(y)<<4
bc=int32(*_u8(a,uint32(aq)+8))
if bc!=0{F=aq
goto f
}
goto ad
ae:F=ap
goto f
p:au= *_i32(a,uint32(q)+12)
if au!= -1{at=au
goto R
}
goto ae
M:ab=c
e=0
goto m
N:aW=float64(1.8446744073709552e+19)
aa=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),aW)),c)
if base.F64_lt(aa,float64(0))!=0{goto af
}
aX=aa
ag:bI= *_f64(a,uint32(l2))
ab=bI
e=base.I64_trunc_sat_f64_u(aX)
goto m
af:aX=base.F64_add(aa,aW)
goto ag
e:I=H
goto o
O:bB=int64(*_u32(a,uint32(k)+20))
if uint64(e)<uint64(bB){goto ah
}
ai:I=0
goto o
ah:bg= *_i32(a,uint32(k)+16)
aw=bg+base.I32_wrap_i64(e)<<4
bh=int32(*_u8(a,uint32(aw)+8))
if bh!=0{H=aw
goto e
}
goto ai
aj:H=av
goto e
n:aA= *_i32(a,uint32(r)+12)
if aA!= -1{az=aA
goto P
}
goto aj
c:aV= *_i64(a,uint32(b)+8)
if aV==0{goto ak
}
Z=aV
al:R= *_i32(a,uint32(d)+16)
bs= *_i32(a,uint32(d)+12)
aO= *_i32(a,uint32(R+(bs|base.I32_wrap_i64(Z))<<2))
if aO== -1{goto am
}
S=aO+R
aP= *_i32(a,uint32(S)+24)
if aP==b{U=S
goto v
}
u=S
v=aP
an:bH= *_i64(a,uint32(u)+16)
if bH!=Z{goto i
}
if v==0{goto i
}
aQ= *_i32(a,uint32(v)+16)
bt= *_i32(a,uint32(b)+16)
if aQ!=bt{goto i
}
bu=Fn37983(m,v+20,b+20,aQ)
a=m.M
if bu==0{U=u
goto v
}
i:aR= *_i32(a,uint32(u)+12)
if aR== -1{goto ao
}
T=aR+R
aS= *_i32(a,uint32(T)+24)
if aS!=b{u=T
v=aS
goto an
}
U=T
v:V=U
w:g=V
goto a
C:if J!=45{goto c
}
bk=int32(*_u8(a,uint32(b)+21))
if uint32((bk-58)&255)<246{goto c
}
goto D
E:aD=2
goto F
G:aE=N^ -1+s
aU=X
O=aC+1
ap:bl=int32(*_u8(a,uint32(O)))
aF=bl-48
if 9<uint32(aF&255){f=l
goto b
}
Y=aU*10+base.I64_extend_i32_u(aF)&255
*_i64(a,uint32(L))=Y
aG=1
aH=aE-aG
if aH!=0{aE=aH
aU=Y
O=O+aG
goto ap
}
z=Y
goto H
I:if z-1<0{f=l
goto b
}
*_i64(a,uint32(L))=0-z
goto J
d:Q=P
goto l
K:bD=int64(*_u32(a,uint32(d)+20))
if uint64(A)<uint64(bD){goto aq
}
ar:Q=0
goto l
aq:bo= *_i32(a,uint32(d)+16)
aJ=bo+base.I32_wrap_i64(A)<<4
bp=int32(*_u8(a,uint32(aJ)+8))
if bp!=0{P=aJ
goto d
}
goto ar
as:P=aI
goto d
k:aN= *_i32(a,uint32(t)+12)
if aN!= -1{aM=aN
goto L
}
goto as
ak:bF=Fn13772(m,b)
a=m.M
bG= *_i64(a,uint32(b)+8)
Z=bG
goto al
am:V=0
goto w
ao:V=0
goto w
}
func Fn11605(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,h,K,L,t,e,N,O,i,P,Q,u,f,v,R,w int32
var c,x,y,S,z,A,d,B,C,T,U,V,j,k,l,W int32
var D,n,o,p,E,F,G,q,H,r,X,Y,I,Z,J,aa int32
var g,s int32
b=0
h= *_i32(a,uint32(l0)+16)
if h!=0{goto d
}
e=b
e:N= *_i32(a,uint32(l0))
O= *_i32(a,uint32(l1))
i= *_i32(a,uint32(l1)+16)
if i!=0{goto f
}
f=0
g:v=1
if e!=0{goto h
}
c=N
x=v
y=b
i:if f!=0{goto j
}
A=v
d=O
B=b
k:if c==d{s=1
goto b
}
if(B|y)&x&A&1==0{g=b
goto a
}
C=int32(*_u8(a,uint32(c)))
T=int32(*_u8(a,uint32(d)))
if C!=T{g=b
goto a
}
U= *_i32(a,uint32(c)+12)
V= *_i32(a,uint32(d)+12)
if U!=V{g=b
goto a
}
j= *_i32(a,uint32(c)+8)
k= *_i32(a,uint32(d)+8)
if j!=k{goto l
}
m:if C==2{goto n
}
if e!=0{goto o
}
I=c+56
p:Z= *_i32(a,uint32(I))
if f!=0{goto q
}
J=d+56
r:aa= *_i32(a,uint32(J))
g=base.B2i32(Z==aa)
a:s=g
b:return s
d:K= *_i32(a,uint32(h)+16)
L= *(*int32)(unsafe.Add(a,_consts[85]))
if K==L{goto s
}
t=0
t:e=t
goto e
s:t=h
goto t
f:P= *_i32(a,uint32(i)+16)
Q= *(*int32)(unsafe.Add(a,_consts[85]))
if P==Q{goto u
}
u=0
v:f=u
goto g
u:u=i
goto v
h:R=int32(*_u8(a,uint32(e)+54))
w=int32(uint32(R)>>7)
c=e+48
x=w
y=w
goto i
j:S=int32(*_u8(a,uint32(f)+54))
z=int32(uint32(S)>>7)
A=z
d=f+48
B=z
goto k
l:l= *_i32(a,uint32(j)+16)
W= *_i32(a,uint32(k)+16)
if l!=W{g=b
goto a
}
D=20
n=0
if l==n{r=n
goto c
}
o=j+D
p=k+D
E=l
w:F=int32(*_u8(a,uint32(o)))
G=int32(*_u8(a,uint32(p)))
if F==G{goto x
}
r=F-G
c:if r!=0{g=b
goto a
}
goto m
x:q=1
H=E-q
if H!=0{o=o+q
p=p+q
E=H
goto w
}
r=n
goto c
n:X= *_i32(a,uint32(c)+68)
Y= *_i32(a,uint32(d)+68)
s=base.B2i32(X==Y)
goto b
o:I=e+212
goto p
q:J=f+212
goto r
}
func Fn11717(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,Y,c,A,Z,b,B,aa,ab,ac,ad,ae,af,ag,ah,j int32
var k,ai,aj,ak,al,am,an,l,n,o,ao,C,p,q,r,D int32
var E,F,s,G,t,ap,aq,ar,as,d,u,at,au,H,g,av int32
var aw,v,ax,ay,I,h,J,az,K,e,L,N,aA,O,P,f int32
var Q,R,aB,aC,aD,w,x,S,aE,T,aF,aG,aH,U,aI,V int32
var aJ,i,y,W,X int32
z= *_i32(a,uint32(l0)+20)
if z!=0{goto f
}
g:return 0
f:Y= *_i32(a,uint32(l0)+16)
c=Y
A=z<<5
h:Z=int32(*_u8(a,uint32(c+8)))
if Z==0{goto a
}
b= *_i32(a,uint32(c))
B= *_i32(a,uint32(b)+16)
if B==0{goto i
}
j:ab= *_i32(a,uint32(b)+12)
ac= *_i32(a,uint32(l1)+12)
if ab!=ac{goto a
}
ad= *_i32(a,uint32(b)+4)
ae= *_i32(a,uint32(l1)+4)
if ad!=ae{goto a
}
af= *_i32(a,uint32(b)+8)
ag= *_i32(a,uint32(l1)+8)
if af!=ag{goto a
}
ah= *_i32(a,uint32(l1)+16)
if B!=ah{goto k
}
return c
a:W=32
X=A-W
if X!=0{c=c+W
A=X
goto h
}
goto g
k:d=0
u= *_i32(a,uint32(b)+16)
if u!=0{goto l
}
g=d
m:av= *_i32(a,uint32(b))
aw= *_i32(a,uint32(l1))
v= *_i32(a,uint32(l1)+16)
if v!=0{goto n
}
h=0
o:J=1
if g!=0{goto p
}
e=av
L=J
N=d
q:if h!=0{goto r
}
P=J
f=aw
Q=d
s:if e==f{y=1
goto c
}
if(Q|N)&L&P&1==0{i=d
goto b
}
R=int32(*_u8(a,uint32(e)))
aB=int32(*_u8(a,uint32(f)))
if R!=aB{i=d
goto b
}
aC= *_i32(a,uint32(e)+12)
aD= *_i32(a,uint32(f)+12)
if aC!=aD{i=d
goto b
}
w= *_i32(a,uint32(e)+8)
x= *_i32(a,uint32(f)+8)
if w!=x{goto t
}
u:if R==2{goto v
}
if g!=0{goto w
}
U=e+56
x:aI= *_i32(a,uint32(U))
if h!=0{goto y
}
V=f+56
z:aJ= *_i32(a,uint32(V))
i=base.B2i32(aI==aJ)
b:y=i
c:if y==0{goto a
}
return c
A:j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(b))
ai=int32(*_u8(a,uint32(k)+6))
if ai&4==0{goto d
}
aj=int32(*_u8(a,uint32(j)+6))
if aj&4==0{goto d
}
ak= *_i32(a,uint32(b)+12)
al= *_i32(a,uint32(l1)+12)
if ak!=al{goto a
}
am= *_i32(a,uint32(b)+4)
an= *_i32(a,uint32(l1)+4)
if am!=an{goto a
}
l= *_i32(a,uint32(k)+8)
n= *_i32(a,uint32(j)+8)
if l==n{goto B
}
o= *_i32(a,uint32(l)+16)
ao= *_i32(a,uint32(n)+16)
if o!=ao{goto a
}
C=20
p=0
if o==p{t=p
goto e
}
q=l+C
r=n+C
D=o
C:E=int32(*_u8(a,uint32(q)))
F=int32(*_u8(a,uint32(r)))
if E==F{goto D
}
t=E-F
e:if t!=0{goto a
}
return c
i:aa= *_i32(a,uint32(l1)+16)
if aa==0{goto A
}
goto j
d:if j!=k{goto a
}
ap= *_i32(a,uint32(b)+12)
aq= *_i32(a,uint32(l1)+12)
if ap!=aq{goto a
}
ar= *_i32(a,uint32(b)+4)
as= *_i32(a,uint32(l1)+4)
if ar!=as{goto a
}
return c
B:return c
D:s=1
G=D-s
if G!=0{q=q+s
r=r+s
D=G
goto C
}
t=p
goto e
l:at= *_i32(a,uint32(u)+16)
au= *(*int32)(unsafe.Add(a,_consts[85]))
if at==au{goto E
}
H=0
F:g=H
goto m
E:H=u
goto F
n:ax= *_i32(a,uint32(v)+16)
ay= *(*int32)(unsafe.Add(a,_consts[85]))
if ax==ay{goto G
}
I=0
H:h=I
goto o
G:I=v
goto H
p:az=int32(*_u8(a,uint32(g)+54))
K=int32(uint32(az)>>7)
e=g+48
L=K
N=K
goto q
r:aA=int32(*_u8(a,uint32(h)+54))
O=int32(uint32(aA)>>7)
P=O
f=h+48
Q=O
goto s
t:S= *_i32(a,uint32(w)+16)
aE= *_i32(a,uint32(x)+16)
if S!=aE{i=d
goto b
}
T=20
aF=Fn37983(m,w+T,x+T,S)
a=m.M
if aF!=0{i=d
goto b
}
goto u
v:aG= *_i32(a,uint32(e)+68)
aH= *_i32(a,uint32(f)+68)
y=base.B2i32(aG==aH)
goto c
w:U=g+212
goto x
y:V=h+212
goto z
}
func Fn11838(m*base.Module,l0 int32)int32{a:=m.M
var s,t,u,d,v,w,x,e,f,y,V,z,W,A,g,B int32
var h,X,Y,b,i,C,Z,D,E,F,j,k,G,aa,H,ab int32
var I,l,J,n,ac,ad,c,K,L,ae,N,O,P,o,p,Q int32
var af,R,ag,S,q,T,r,U int32
s= *_i32(a,uint32(l0)+16)
t= *(*int32)(unsafe.Add(a,_consts[10]))
u= *_i32(a,uint32(t)+260)
d= *_i32(a,uint32(u)+16)
if s==d{goto g
}
b=s
i=t
h:C= *_i32(a,uint32(i)+264)
Z= *_i32(a,uint32(C)+16)
if Z==b{goto i
}
c=b
K=i
j:L= *_i32(a,uint32(K)+84)
ae= *_i32(a,uint32(L)+16)
if ae!=c{goto k
}
N=20
O=l0+N
P=L+N
if O==P{goto l
}
if c==0{goto a
}
o=O
p=P
Q=c
m:af=int32(*_u8(a,uint32(o)))
R=int32(*_u8(a,uint32(af)+uint32(_consts[33])))
ag=int32(*_u8(a,uint32(p)))
S=int32(*_u8(a,uint32(ag)+uint32(_consts[33])))
if R==S{goto n
}
r=R-S
b:if r!=0{goto o
}
U=3
p:return U
g:v=20
w=l0+v
x=u+v
if w==x{goto q
}
if d==0{goto c
}
e=w
f=x
y=d
r:V=int32(*_u8(a,uint32(e)))
z=int32(*_u8(a,uint32(V)+uint32(_consts[33])))
W=int32(*_u8(a,uint32(f)))
A=int32(*_u8(a,uint32(W)+uint32(_consts[33])))
if z==A{goto s
}
h=z-A
d:if h==0{goto t
}
X= *(*int32)(unsafe.Add(a,_consts[10]))
Y= *_i32(a,uint32(l0)+16)
b=Y
i=X
goto h
q:h=0
goto d
c:h=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto d
s:g=1
B=y-g
if B!=0{e=e+g
f=f+g
y=B
goto r
}
goto c
t:return 1
i:D=20
E=l0+D
F=C+D
if E==F{goto u
}
if b==0{goto e
}
j=E
k=F
G=b
v:aa=int32(*_u8(a,uint32(j)))
H=int32(*_u8(a,uint32(aa)+uint32(_consts[33])))
ab=int32(*_u8(a,uint32(k)))
I=int32(*_u8(a,uint32(ab)+uint32(_consts[33])))
if H==I{goto w
}
n=H-I
f:if n==0{goto x
}
ac= *(*int32)(unsafe.Add(a,_consts[10]))
ad= *_i32(a,uint32(l0)+16)
c=ad
K=ac
goto j
u:n=0
goto f
e:n=base.B2i32(uint32(b)<uint32(b))-base.B2i32(uint32(b)<uint32(b))
goto f
w:l=1
J=G-l
if J!=0{j=j+l
k=k+l
G=J
goto v
}
goto e
x:return 2
k:return 0
l:r=0
goto b
a:r=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto b
n:q=1
T=Q-q
if T!=0{o=o+q
p=p+q
Q=T
goto m
}
goto a
o:U=0
goto p
}
func Fn11842(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,d,i,j,k,c,e,l int32
var f,b int64
*_i32(a,uint32(l0)+20)=0
*_i64(a,uint32(l0)+12)=17592186044417
g=int32(*_u8(a,uint32(l0)))
h=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if h&4!=0{goto c
}
d: *_i64(a,uint32(l0)+32)=0
d=base.B2i32(g==1)
Fn13253(m,l0+104,8,0,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn13253(m,l0+160,8,0,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn13253(m,l0+48,8,3882,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+280)=23768808
c=0
*_i32(a,uint32(l0)+216)=c
*_i32(a,uint32(l0)+40)=c
f=0
*_i64(a,uint32(l0)+352)=f
*_i64(a,uint32(l0)+344)=f
*_i32(a,uint32(l0)+224)=c
*_i64(a,uint32(l0)+24)=f
if l1==c{goto b
}
b=0
*_i64(a,uint32(l0)+228)=b
e=0
*_i32(a,uint32(l0)+8)=e
*_i64(a,uint32(l0)+236)=b
*_i64(a,uint32(l0)+244)=b
*_i64(a,uint32(l0)+252)=b
*_i64(a,uint32(l0)+260)=b
*_i64(a,uint32(l0)+268)=b
*_i32(a,uint32(l0)+276)=e
*_i64(a,uint32(l0)+284)=b
*_i64(a,uint32(l0)+292)=b
*_i64(a,uint32(l0)+300)=b
*_i64(a,uint32(l0)+308)=b
*_i64(a,uint32(l0)+316)=b
*_i64(a,uint32(l0)+324)=b
*_i64(a,uint32(l0)+332)=b
*_i32(a,uint32(l0)+340)=e
l=int32(*_u8(a,uint32(l0)))
if l!=1{goto b
}
*_i64(a,uint32(l0)+360)=0
b:return
c: *_i32(a,uint32(l0)+16)=1073745920
goto d
a:return
}
func Fn11886(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,p,d,z,q,A,B,r,C,D,E,e,f,F,s,g int32
var h,i,t,u,v,j,w,k,c,l,n,G,H,x,I,y int32
var b,J,K,L,N,O,P,Q int32
o= *(*int32)(unsafe.Add(a,_consts[87]))
p= *_i32(a,uint32(o)+76)
if p==0{goto d
}
r=p
e:C=Fn13286(m,r,l0,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[10]))
e= *_i32(a,uint32(E)+88)
if l0==e{goto b
}
f= *_i32(a,uint32(l0)+16)
F= *_i32(a,uint32(e)+16)
if f==F{goto f
}
g:c= *(*int32)(unsafe.Add(a,_consts[87]))
l= *_i32(a,uint32(c)+64)
*_i32(a,uint32(c)+64)=l+1
n= *(*int32)(unsafe.Add(a,_consts[88]))
if uint32(l)<uint32(n){goto h
}
*(*int32)(unsafe.Add(a,_consts[88]))=n<<2
H= *_i32(a,uint32(c)+68)
x=Fn11463(m,H,n*112)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(c)+68)=x
y=x
i:b=y+l*28
*_i64(a,uint32(b)+4)= -1
*_i64(a,uint32(b)+12)=4294967295
*_i32(a,uint32(b)+24)=2231
J= *(*int32)(unsafe.Add(a,_consts[89]))
*_i32(a,uint32(b)+20)=J
K=Fn11882(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+4)=K
N= *(*int32)(unsafe.Add(a,_consts[87]))
O= *_i32(a,uint32(N)+76)
P= *_i32(a,uint32(O)+16)
*_i32(a,uint32(b)+16)=C-P|l2
return
d:d= *_i32(a,uint32(o)+12)
if d!=0{goto j
}
k:q=Fn13254(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(B)+76)=q
r=q
goto e
j:z= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=z|16384
goto k
a:return
b:Fn13872(m,64,8955352,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:s=20
g=0
if f==g{k=g
goto c
}
h=l0+s
i=e+s
t=f
l:u=int32(*_u8(a,uint32(h)))
v=int32(*_u8(a,uint32(i)))
if u==v{goto m
}
k=u-v
c:if k==0{goto b
}
goto g
m:j=1
w=t-j
if w!=0{h=h+j
i=i+j
t=w
goto l
}
k=g
goto c
h:G= *_i32(a,uint32(c)+68)
y=G
goto i
}
func Fn12068(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,z,b,A,k,l,B,d,n,C,g,D,o,E,F,p int32
var q,e,G,r,s,H,I,J,K,L,N,O,t,u,P,Q int32
var R,h,i,S,T,U,V,v,W,X,Y,j,Z,aa,w,x int32
var ab,ac,y,ad,f int32
c=0
z=m.G0
b=z-32
m.G0=b
A= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(l2))=A
if l0==c{f=c
goto b
}
k=10
if l0==0{goto d
}
l= *_i32(a,uint32(l0)+20)
if l==0{goto d
}
B= *_i32(a,uint32(l0)+16)
d=B
n=l<<4
e:C=int32(*_u8(a,uint32(d+8)))
if C==0{goto c
}
g= *_i32(a,uint32(d))
D= *_i32(a,uint32(g)+20)
if D!=0{goto c
}
o= *_i32(a,uint32(g)+4)
E= *_i32(a,uint32(o)+16)
if E!=k{goto c
}
F=Fn37983(m,o+20,9045571,k)
a=m.M
if F==0{e=g
goto f
}
c:p=16
q=n-p
if q!=0{d=d+p
n=q
goto e
}
d:e=0
f:if e==0{f=c
goto b
}
G= *_i32(a,uint32(e)+24)
if G==0{f=c
goto b
}
r= *(*int32)(unsafe.Add(a,_consts[37]))
s=0
*_i32(a,uint32(b)+24)=s
H= *(*int32)(unsafe.Add(a,_consts[90]))
I=Fn11705(m,b+16,H,e,l1,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!= -1{goto g
}
y= -1
h:Fn13803(m,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=y
b:m.G0=b+32
return f
a:return 0
g:K= *(*int32)(unsafe.Add(a,_consts[90]))
L= *_i32(a,uint32(b)+16)
N= *(*int32)(unsafe.Add(a,_consts[10]))
O= *_i32(a,uint32(N)+112)
t=0
u=Fn11639(m,K,L,O,t,t)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*_u8(a,uint32(u)+8))
if Q==6{goto i
}
h=r
j:i=0
S= *(*int32)(unsafe.Add(a,_consts[90]))
T= *_i32(a,uint32(b)+16)
U= *(*int32)(unsafe.Add(a,_consts[10]))
V= *_i32(a,uint32(U)+340)
v=Fn11639(m,S,T,V,i,i)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=int32(*_u8(a,uint32(v)+8))
if X==6{goto k
}
j=r
l:Z= *_i32(a,uint32(j)+16)
aa= *_i32(a,uint32(h)+16)
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+4)=j
if aa!=0{goto m
}
w=9844351
n: *_i32(a,uint32(b)+8)=w
if Z!=0{goto o
}
x=9844351
p: *_i32(a,uint32(b))=x
ab=Fn13852(m,0,9198490,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l2))=ab
y=i
goto h
i:R= *_i32(a,uint32(u))
h=R
goto j
k:Y= *_i32(a,uint32(v))
j=Y
goto l
m:w=9716809
goto n
o:x=9606821
goto p
}
func Fn12187(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,g,o,h,i,j,p,q,r,s,t,u,v,w int32
var x,y,k,z,c,A,B,l int32
var C,D int64
var d,E,n float64
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(e)+8)
if f==3{k=2
goto d
}
if uint32(f)<4{k=3
goto d
}
*_i32(a,uint32(l0))=l1
b=e
f:g=int32(*_u8(a,uint32(b)+8))
if g!=10{goto g
}
w= *_i32(a,uint32(b))
b=w+8
goto f
e:return l+28
c:A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+A)+8)=c
B= *_i32(a,uint32(l0))
l=B
goto e
b:c=3
goto c
d:z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+z)+8)=k
l=l1
goto e
a:c=2
goto c
h:x= *_i32(a,uint32(b))
y= *_i32(a,uint32(x)+24)
if y==0{goto b
}
goto a
g:switch g-3{case 0:goto a
case 1:goto i
case 2:goto j
case 3:goto k
case 4:case 5:goto l
case 6:goto m
default:goto b
}
goto h
m:v= *_i32(a,uint32(b))
D= *_i64(a,uint32(v)+8)
if D==0{goto b
}
goto a
l:q= *_i32(a,uint32(b))
r= *_i32(a,uint32(q)+20)
s= *_i32(a,uint32(r)+72)
if s==3658{goto a
}
t=Fn13669(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto n
}
if t==0{goto b
}
goto a
k:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+16)
if 1<uint32(i){goto a
}
j=3
if i==0{c=j
goto c
}
p=int32(*_u8(a,uint32(h)+20))
if p!=48{goto a
}
c=j
goto c
j:d= *_f64(a,uint32(b))
if base.F64_ne(d,d)!=0{goto o
}
n=d
p:if base.F64_eq(n,float64(0))!=0{goto b
}
goto a
i:C= *_i64(a,uint32(b))
if C!=0{goto a
}
goto b
o:Fn13644(m,18)
a=m.M
o=m.ExcPending
if o==0{E= *_f64(a,uint32(b))
n=E
goto p
}
n:return 0
}
func Fn12222(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,b,x,c,o,p,q,y,d,e,z,A,f,B,r,g int32
var h,i,s,t,u,j,v,k,C,D,E,F,G,H int32
var I,J,K,L int64
var N,O,P,Q,l,n float64
w= *_i32(a,uint32(l1)+8)
b=l0+w
x= *_i32(a,uint32(l1)+4)
c=l0+x
o=int32(*_u8(a,uint32(c)+8))
if o!=4{goto g
}
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto h
}
J= *_i64(a,uint32(c))
K= *_i64(a,uint32(b))
if J!=K{goto a
}
b:H= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+H)+8)=3
return l1+28
c:F=Fn12209(m,l0,l1,c,b)
a=m.M
G=m.ExcPending
if G!=0{goto e
}
return F
a:E= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+E)+8)=2
return l1+28
i:y=int32(*_u8(a,uint32(b)+8))
if y!=6{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto b
}
z=int32(*_i8(a,uint32(d)+20))
if z<=57{goto j
}
k:f= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(e)+16)
if f!=B{goto a
}
r=20
g=0
if f==g{k=g
goto f
}
h=d+r
i=e+r
s=f
l:t=int32(*_u8(a,uint32(h)))
u=int32(*_u8(a,uint32(i)))
if t==u{goto m
}
k=t-u
f:if k==0{goto b
}
goto a
d:if base.F64_eq(n,l)!=0{goto b
}
goto a
n:q=int32(*_u8(a,uint32(b)+8))
if q!=5{goto o
}
P= *_f64(a,uint32(c))
Q= *_f64(a,uint32(b))
l=P
n=Q
goto d
g:switch o-5{case 0:goto n
case 1:goto i
default:goto c
}
h:if p!=5{goto c
}
I= *_i64(a,uint32(c))
N= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(I)
n=N
goto d
o:if q!=4{goto c
}
O= *_f64(a,uint32(c))
L= *_i64(a,uint32(b))
l=O
n=base.F64_convert_i64_s(L)
goto d
p:C=Fn13716(m,d,e)
a=m.M
D=m.ExcPending
if D!=0{goto e
}
if C!=0{goto b
}
goto a
j:A=int32(*_i8(a,uint32(e)+20))
if A<58{goto p
}
goto k
m:j=1
v=s-j
if v!=0{h=h+j
i=i+j
s=v
goto l
}
k=g
goto f
e:return 0
}
func Fn12239(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,b,x,c,o,p,q,y,d,e,z,A,f,B,r,g int32
var h,i,s,t,u,j,v,k,C,D,E,F,G,H int32
var I,J,K,L int64
var N,O,P,Q,l,n float64
w= *_i32(a,uint32(l1)+8)
b=l0+w
x= *_i32(a,uint32(l1)+4)
c=l0+x
o=int32(*_u8(a,uint32(c)+8))
if o!=4{goto g
}
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto h
}
J= *_i64(a,uint32(c))
K= *_i64(a,uint32(b))
if J==K{goto a
}
b:H= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+H)+8)=3
return l1+28
c:F=Fn12226(m,l0,l1,c,b)
a=m.M
G=m.ExcPending
if G!=0{goto e
}
return F
a:E= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+E)+8)=2
return l1+28
i:y=int32(*_u8(a,uint32(b)+8))
if y!=6{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto a
}
z=int32(*_i8(a,uint32(d)+20))
if z<=57{goto j
}
k:f= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(e)+16)
if f!=B{goto b
}
r=20
g=0
if f==g{k=g
goto f
}
h=d+r
i=e+r
s=f
l:t=int32(*_u8(a,uint32(h)))
u=int32(*_u8(a,uint32(i)))
if t==u{goto m
}
k=t-u
f:if k!=0{goto b
}
goto a
d:if base.F64_ne(n,l)!=0{goto b
}
goto a
n:q=int32(*_u8(a,uint32(b)+8))
if q!=5{goto o
}
P= *_f64(a,uint32(c))
Q= *_f64(a,uint32(b))
l=P
n=Q
goto d
g:switch o-5{case 0:goto n
case 1:goto i
default:goto c
}
h:if p!=5{goto c
}
I= *_i64(a,uint32(c))
N= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(I)
n=N
goto d
o:if q!=4{goto c
}
O= *_f64(a,uint32(c))
L= *_i64(a,uint32(b))
l=O
n=base.F64_convert_i64_s(L)
goto d
p:C=Fn13716(m,d,e)
a=m.M
D=m.ExcPending
if D!=0{goto e
}
if C==0{goto b
}
goto a
j:A=int32(*_i8(a,uint32(e)+20))
if A<58{goto p
}
goto k
m:j=1
v=s-j
if v!=0{h=h+j
i=i+j
s=v
goto l
}
k=g
goto f
e:return 0
}
func Fn12446(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,p,i,j,k,q,r,s,t,u,v,w int32
var x,y,z,l,A,c,B,C,n int32
var D,E int64
var d,F,o float64
e=3
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(f)+8)
if g==e{l=e
goto d
}
if uint32(g)<4{l=2
goto d
}
*_i32(a,uint32(l0))=l1
b=f
f:h=int32(*_u8(a,uint32(b)+8))
if h!=10{goto g
}
x= *_i32(a,uint32(b))
b=x+8
goto f
e:return n+28
c:B= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+B)+8)=c
C= *_i32(a,uint32(l0))
n=C
goto e
b:c=2
goto c
d:A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+A)+8)=l
n=l1
goto e
a:c=3
goto c
h:y= *_i32(a,uint32(b))
z= *_i32(a,uint32(y)+24)
if z==0{goto b
}
goto a
g:switch h-3{case 0:goto a
case 1:goto i
case 2:goto j
case 3:goto k
case 4:case 5:goto l
case 6:goto m
default:goto b
}
goto h
m:w= *_i32(a,uint32(b))
E= *_i64(a,uint32(w)+8)
if E==0{goto b
}
goto a
l:r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r)+20)
t= *_i32(a,uint32(s)+72)
if t==3658{goto a
}
u=Fn13669(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto n
}
if u==0{goto b
}
goto a
k:i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+16)
if 1<uint32(j){goto a
}
k=2
if j==0{c=k
goto c
}
q=int32(*_u8(a,uint32(i)+20))
if q!=48{goto a
}
c=k
goto c
j:d= *_f64(a,uint32(b))
if base.F64_ne(d,d)!=0{goto o
}
o=d
p:if base.F64_eq(o,float64(0))!=0{goto b
}
goto a
i:D= *_i64(a,uint32(b))
if D!=0{goto a
}
goto b
o:Fn13644(m,18)
a=m.M
p=m.ExcPending
if p==0{F= *_f64(a,uint32(b))
o=F
goto p
}
n:return 0
}
func Fn12784(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,y,z,A,c,l,d,h,n,B,e,i,o,j,C int32
var D,f,E,F,G,p,q,H,r,I,J,K,L,s,N,b int32
var t,O int32
var P,Q,g,u,v,k int64
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
m.G0=y-32
z=int32(*_u8(a,uint32(l1)+8))
if z==0{goto e
}
c=l1
f:l=int32(*_u8(a,uint32(l0)+8))
if l!=8{goto g
}
r= *_i32(a,uint32(l0))
I= *_i32(a,uint32(r)+20)
J= *_i32(a,uint32(I)+48)
K=m.T0[J].(func(*base.Module,int32,int32,int32)int32)(m,r,c,1)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
b=base.B2i32(K==0)
a:t=b
h:O=m.G0
m.G0=O+32
return t
d:base.Wasm_trap_unreachable()
for{}
e:Fn12086(m,l2)
a=m.M
A=m.ExcPending
if A==0{c=28089048
goto f
}
b:return 0
c:s= *_i32(a,uint32(l0))
u=int64(*_u32(a,uint32(s)+16))
if g<0{goto i
}
k=g
j:if uint64(u)<=uint64(k){b=d
goto a
}
N=int32(*_u8(a,uint32(s+base.I32_wrap_i64(k)+20)))
t=base.B2i32(N==48)
goto h
g:d=1
if l!=6{b=d
goto a
}
h=int32(*_u8(a,uint32(c)+8))
if h!=4{goto k
}
q=c
l:P= *_i64(a,uint32(q))
g=P
goto c
m:Q=Fn13641(m,e,1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
g=Q
goto c
k:if h==10{goto n
}
e=c
i=h
o:o=i&255
if 6<=uint32(o){goto p
}
p=i
q:if p&255!=4{goto m
}
q=e
goto l
n:n= *_i32(a,uint32(c))
B=int32(*_u8(a,uint32(n)+16))
e=n+8
i=B
goto o
p:if o!=6{b=d
goto a
}
j= *_i32(a,uint32(e))
C=int32(*_i8(a,uint32(j)+20))
if 57<C{b=d
goto a
}
D= *_i32(a,uint32(j)+16)
f=0
E=Fn13637(m,j+20,D,f,f,f,f,f)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E!=4{b=d
goto a
}
G=int32(*_u8(a,uint32(e)+8))
p=G
goto q
i:v=g+u
if v<0{b=d
goto a
}
k=v
goto j
}
func Fn13168(m*base.Module,l0 int32,l1 int32,l2 int32)int64{a:=m.M
var l,b,c,h,n,f,o,p,i,q,r,s,t,u,v,w int32
var x,y,z,A int32
var B,C,D,e int64
var d,j,g,k float64
l=m.G0
b=l-16
m.G0=b
c=l0
g:h=int32(*_u8(a,uint32(c)+8))
if h!=10{goto h
}
z= *_i32(a,uint32(c))
c=z+8
goto g
b:m.G0=b+16
return e
c:e=0
goto b
i:Fn12085(m,c,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
h:switch h{case 0:goto j
case 1,2,3:goto d
case 4:goto k
case 5:goto l
case 6:goto m
default:}
e:goto i
d:Fn13870(m,2,9049660,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
D=Fn13641(m,c,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=D
goto b
j:Fn12086(m,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto d
l:Fn13870(m,2,9049660,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d= *_f64(a,uint32(c))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(d)<<1){goto c
}
if base.F64_lt(d,float64(-9.223372036854776e+18))|base.F64_ge(d,float64(9.223372036854776e+18))!=0{goto n
}
e=base.I64_trunc_sat_f64_s(d)
goto b
m:n=0
*_u8(a,uint32(b)+7)=uint8(n)
f= *_i32(a,uint32(c))
o=int32(*_i8(a,uint32(f)+20))
if 57<o{goto e
}
p= *_i32(a,uint32(f)+16)
i=0
q=Fn13637(m,f+20,p,b+8,i,1,i,b+7)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=4{goto e
}
s=int32(*_u8(a,uint32(b)+7))
if s!=1{goto f
}
if l1==5{goto f
}
t= *_i32(a,uint32(c))
*_i32(a,uint32(b))=t
Fn13870(m,2,9595835,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f:C= *_i64(a,uint32(b)+8)
e=C
goto b
k:B= *_i64(a,uint32(c))
e=B
goto b
a:return 0
n:j=float64(1.8446744073709552e+19)
g=base.F64_copysign(base.F64_sub(d,base.F64_mul(base.F64_trunc(base.F64_mul(d,float64(5.421010862427522e-20))),j)),d)
if base.F64_lt(g,float64(0))!=0{goto o
}
k=g
p:e=base.I64_trunc_sat_f64_u(k)
goto b
o:k=base.F64_add(g,j)
goto p
}
func Fn13292(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,q,O,P,Q,R,S,T,U,V,e,r,c,W,s,X int64
var t,Y,u,Z,v,aa,w,ab,x,ac,y,h,ad int64
var b,z,A,B,C,i,d,D,j,k,l,n,o,E,F,ae int32
var af,ag,ah,ai,aj,ak,G,H,al,I,am,an,J,ao,ap,aq int32
var ar,f,K,as,L,g,at,au,av,N,aw,ax,ay int32
_,_=af,aj
p=5381
if 8<=uint32(l2){goto i
}
d=l1
D=l2
c=p
j:switch D-1{case 0:E=d
x=c
goto b
case 1:o=d
w=c
goto c
case 2:n=d
v=c
goto d
case 3:l=d
u=c
goto e
case 4:k=d
t=c
goto f
case 5:j=d
s=c
goto g
case 6:goto k
default:y=c
}
l:h=y|int64(-9223372036854775807-1)
F= *_i32(a,uint32(l0)+8)
if F&12!=0{goto m
}
n:ah= *_i32(a,uint32(l0)+20)
ai= *_i32(a,uint32(l0)+28)
if uint32(ah)<uint32(ai){goto h
}
aj=Fn13288(m,l0,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
h:G= *_i32(a,uint32(l0)+20)
H=1
*_i32(a,uint32(l0)+20)=G+H
al= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=al+H
I=(l2+28)& -8
am= *_i32(a,uint32(l0)+16)
an= *_i32(a,uint32(l0)+4)
J=an&128
if J!=0{goto o
}
aq=Fn11462(m,I)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f=aq
p: *_i32(a,uint32(f)+16)=l2
*_i32(a,uint32(f))=1
*_i32(a,uint32(f)+4)=J|22
K=f+20
if l2!=0{goto q
}
r:as=0
*_u8(a,uint32(l2+K))=uint8(as)
L=G<<5
g=am+L
*_i32(a,uint32(g)+24)=f
*_i64(a,uint32(g)+16)=h
at= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=at& -17
*_i64(a,uint32(f)+8)=h
ad= *_i64(a,uint32(l3))
au= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(g)+8)=au
*_i64(a,uint32(g))=ad
av= *_i32(a,uint32(l0)+12)
N=(av|base.I32_wrap_i64(h))<<2
aw= *_i32(a,uint32(l0)+16)
ax= *_i32(a,uint32(N+aw))
*_i32(a,uint32(g)+12)=ax
ay= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(ay+N))=L
return
i:b=l1
z=l2
q=p
s:A=7
O=int64(*_i8(a,uint32(b+A)))
P=int64(*_i8(a,uint32(b+6)))
Q=int64(*_i8(a,uint32(b+5)))
R=int64(*_i8(a,uint32(b+4)))
S=int64(*_i8(a,uint32(b+3)))
T=int64(*_i8(a,uint32(b+2)))
U=int64(*_i8(a,uint32(b+1)))
V=int64(*_i8(a,uint32(b)))
e=33
r=O+(P+(Q+(R+(S+(T+(U+(V+q*e)*e)*e)*e)*e)*e)*e)*e
B=8
C=b+B
i=z-B
if uint32(A)<uint32(i){b=C
z=i
q=r
goto s
}
d=C
D=i
c=r
goto j
b:ac=int64(*_i8(a,uint32(E)))
y=ac+x*33
goto l
c:ab=int64(*_i8(a,uint32(o)))
E=o+1
x=ab+w*33
goto b
d:aa=int64(*_i8(a,uint32(n)))
o=n+1
w=aa+v*33
goto c
e:Z=int64(*_i8(a,uint32(l)))
n=l+1
v=Z+u*33
goto d
f:Y=int64(*_i8(a,uint32(k)))
l=k+1
u=Y+t*33
goto e
g:X=int64(*_i8(a,uint32(j)))
k=j+1
t=X+s*33
goto f
k:W=int64(*_i8(a,uint32(d)))
j=d+1
s=W+c*33
goto g
m:if F&8!=0{goto t
}
af=Fn13267(m,l0,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto n
t:Fn13265(m,l0)
a=m.M
ae=m.ExcPending
if ae==0{goto h
}
a:return
o:ao=Fn11413(m,I)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
f=ao
goto p
q:base.MemoryCopy(m,K,l1,l2)
goto r
}
func Fn13468(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,b,l,n,o,p int64
var q,r,s,t,u,v,w,x,y,z,A,B,C,D,E int32
_,_,_,_,_,_=q,r,s,u,v,z
c= *(*int64)(unsafe.Add(a,_consts[91]))
*_i64(a,uint32(l0))=c
d= *(*int64)(unsafe.Add(a,_consts[92]))
*_i64(a,uint32(l0)+8)=d
e= *(*int64)(unsafe.Add(a,_consts[93]))
*_i64(a,uint32(l0)+16)=e
f= *(*int64)(unsafe.Add(a,_consts[94]))
*_i64(a,uint32(l0)+36)=f
q=28094044
g= *(*int64)(unsafe.Add(a,_consts[95]))
*_i64(a,uint32(l0)+28)=g
*(*int32)(unsafe.Add(a,_consts[96]))=0
*(*int64)(unsafe.Add(a,_consts[97]))=0
*(*int32)(unsafe.Add(a,_consts[95]))=4
h= *(*int64)(unsafe.Add(a,_consts[98]))
*_i64(a,uint32(l0)+72)=h
r=28094080
i= *(*int64)(unsafe.Add(a,_consts[99]))
*_i64(a,uint32(l0)+64)=i
*(*int32)(unsafe.Add(a,_consts[100]))=0
*(*int64)(unsafe.Add(a,_consts[101]))=0
*(*int32)(unsafe.Add(a,_consts[99]))=8
s=28094076
t= *(*int32)(unsafe.Add(a,_consts[102]))
*_i32(a,uint32(l0)+60)=t
u=28094068
j= *(*int64)(unsafe.Add(a,_consts[103]))
*_i64(a,uint32(l0)+52)=j
v=28094060
k= *(*int64)(unsafe.Add(a,_consts[104]))
*_i64(a,uint32(l0)+44)=k
w=0
*(*uint8)(unsafe.Add(a,_consts[102]))=uint8(w)
b=0
*(*int64)(unsafe.Add(a,_consts[103]))=b
*(*int64)(unsafe.Add(a,_consts[104]))=b
l= *(*int64)(unsafe.Add(a,_consts[105]))
*_i64(a,uint32(l0)+104)=l
n= *(*int64)(unsafe.Add(a,_consts[106]))
*_i64(a,uint32(l0)+96)=n
o= *(*int64)(unsafe.Add(a,_consts[107]))
*_i64(a,uint32(l0)+112)=o
x= *(*int32)(unsafe.Add(a,_consts[108]))
*_i32(a,uint32(l0)+80)=x
y= *(*int32)(unsafe.Add(a,_consts[109]))
*_i32(a,uint32(l0)+24)=y
z=28088588
p= *(*int64)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=0
A= *(*int32)(unsafe.Add(a,_consts[111]))
*_i32(a,uint32(l0)+92)=A
*_i64(a,uint32(l0)+84)=base.I64_rotl(p,int64(32))
B= *(*int32)(unsafe.Add(a,_consts[112]))
*_i32(a,uint32(l0)+120)=B
C= *(*int32)(unsafe.Add(a,_consts[113]))
*_i32(a,uint32(l0)+124)=C
D= *(*int32)(unsafe.Add(a,_consts[114]))
*_i32(a,uint32(l0)+128)=D
E= *(*int32)(unsafe.Add(a,_consts[115]))
*_i32(a,uint32(l0)+132)=E
return
}
func Fn13729(m*base.Module,l0 int32)int32{b:=m.M
var c,g,h,d,i,j,e,k,l,a,n,o,f,p,q int32
if l0<=127{goto c
}
if l0<=4095{goto d
}
if 32767<l0{goto e
}
if l0==4096{goto f
}
a=232
a:n= *(*int32)(unsafe.Add(b,_consts[10]))
o= *(*int32)(unsafe.Add(b,uint32(n+a)))
f=Fn11649(m,o)
b=m.M
p=m.ExcPending
if p!=0{goto b
}
q=1
*(*uint16)(unsafe.Add(b,uint32(f)+2))=uint16(q)
return f
g:a=244
goto a
h:base.Wasm_trap_unreachable()
for{}
i:e=Fn11655(m,1)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
l=15
*(*uint16)(unsafe.Add(b,uint32(e)+2))=uint16(l)
return e
j:d=Fn11655(m,1)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
j=7
*(*uint16)(unsafe.Add(b,uint32(d)+2))=uint16(j)
return d
f:c=Fn11655(m,1)
b=m.M
g=m.ExcPending
if g!=0{goto b
}
h=12
*(*uint16)(unsafe.Add(b,uint32(c)+2))=uint16(h)
return c
k:a=252
goto a
e:if l0==32768{goto i
}
a=236
goto a
l:a=212
goto a
m:a=120
goto a
n:a=220
goto a
o:a=216
goto a
p:a=240
goto a
c:switch l0-3{case 0,2,3,4,6,7,8,10,11,12,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60:goto h
case 1:goto p
case 5:goto g
case 9:goto l
case 13:goto o
case 29:goto n
case 61:goto m
default:a=248
goto a
}
d:if l0==128{goto j
}
if l0!=256{goto k
}
a=16
goto a
b:return 0
}
func Fn13826(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,c,k,B,n,o,C,p,q,r,D,d,i,s,E,F int32
var t,G,u,H,v,w,j,I,x,l,f,y,J,K,L,b int32
var N,g,O,P,Q,R,S,z,T,e int32
var h,U,V,W int64
A=m.G0
c=A-32
m.G0=c
if l1==0{goto f
}
n=int32(*_u8(a,uint32(l1)+8))
if n==10{goto g
}
p=l1
q=n
h:if q&255!=8{goto i
}
d=l0-56
i= *_i32(a,uint32(p))
h=base.I64_extend_i32_u(int32(uint32(i)>>3))
s=0
E=int32(*_u8(a,uint32(d)+8))
if E&4!=0{goto j
}
u= *_i32(a,uint32(d)+16)
H= *_i32(a,uint32(d)+12)
v= *_i32(a,uint32(u+(H|base.I32_wrap_i64(h))<<2))
if v== -1{l=s
goto c
}
w=v
k:j=w+u
V= *_i64(a,uint32(j)+16)
if V!=h{goto d
}
I= *_i32(a,uint32(j)+24)
if I!=0{goto d
}
f=j
e:y=1
if uint32(l2-y)<=uint32(y){goto l
}
if f!=0{e=f
goto a
}
if l2==3{e=0
goto a
}
Q= *_i32(a,uint32(i)+16)
R= *_i32(a,uint32(Q)+4)
S= *_i32(a,uint32(i)+8)
*_i32(a,uint32(c)+4)=S
*_i32(a,uint32(c))=R
z=0
Fn13876(m,z,8696115,c)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
e=z
a:m.G0=c+32
return e
f:k=0
Fn13876(m,k,8696090,k)
a=m.M
B=m.ExcPending
if B==0{e=k
goto a
}
b:return 0
g:o= *_i32(a,uint32(l1))
C=int32(*_u8(a,uint32(o)+16))
p=o+8
q=C
goto h
i:r=0
Fn13878(m,8521776,r)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
e=r
goto a
c:f=l
goto e
j:U=int64(*_u32(a,uint32(d)+20))
if uint64(h)<uint64(U){goto m
}
n:f=0
goto e
m:F= *_i32(a,uint32(d)+16)
t=F+base.I32_wrap_i64(h)<<4
G=int32(*_u8(a,uint32(t)+8))
if G!=0{l=t
goto c
}
goto n
o:l=s
goto c
d:x= *_i32(a,uint32(j)+12)
if x!= -1{w=x
goto k
}
goto o
l:if f==0{goto p
}
b=f
q:N=int32(*_u8(a,uint32(b)+8))
if N==10{e=b
goto a
}
g=Fn11437(m)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
*_i64(a,uint32(g))=111669149697
W= *_i64(a,uint32(b))
P= *_i32(a,uint32(b)+8)
*_i32(a,uint32(g)+24)=0
*_i32(a,uint32(g)+16)=P
*_i64(a,uint32(g)+8)=W
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=g
e=b
goto a
p:Fn13816(m,i,d|1)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
*_i32(a,uint32(c)+24)=1
K=Fn13300(m,d,h,c+16)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
b=K
goto q
}
func Fn14518(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,b,V,t,W,u,f,v,X,w,g,x,i,j,Y,y int32
var c,k,Z,z,aa,l,ab,h,A,n,B,d,o,C,D,E int32
var p,F,q,ac,G,H,I,J,ad,ae,af,K,L,N,O,r int32
var P,ag,s,ah,ai,Q,R,aj,ak,S,T,e,al int32
U=m.G0
b=U-32
m.G0=b
V= *_i32(a,uint32(l0)+uint32(_consts[116]))
if uint32(V-4)<4294967293{goto a
}
t= *_i32(a,uint32(l1)+28)
if t==0{goto a
}
W= *_i32(a,uint32(t))
switch base.I32_rotl(W-6,int32(31)){case 0:goto g
default:case 14:goto h
case 23:goto i
case 35:goto j
case 44:e=736
goto b
}
a:m.G0=b+32
return
b:Fn14610(m,l0,l1,e)
a=m.M
al=m.ExcPending
if al!=0{goto k
}
goto a
g:e=739
goto b
h:e=738
goto b
j:e=737
goto b
i:u= *_i32(a,uint32(l1)+20)
if u!=0{goto l
}
m:g=0
n:if g==0{goto a
}
x= *_i32(a,uint32(g)+24)
if x==0{goto a
}
i=x
o:j=int32(*_i8(a,uint32(i)))
if j==0{goto a
}
if uint32(j)<=127{goto p
}
y=0
q:if y!=0{i=i+1
goto o
}
c= *_i32(a,uint32(g)+24)
k=0
if c==k{l=k
goto d
}
Z=int32(*_u8(a,uint32(c)))
if Z==0{l=k
goto d
}
z=1
aa=Fn37997(m,c+z)
a=m.M
l=aa+z
d:ab=0
*_u8(a,uint32(b))=uint8(ab)
h=l
r:A=int32(*_u8(a,uint32(h+(c-1))))
switch A-46{case 0:goto s
case 1:goto c
default:}
if A==92{goto c
}
G=1
H=h-G
if G<H{h=H
goto r
}
c:I=8866644
J=int32(*_i8(a,uint32(b)))
ad=Fn14713(m,J)
a=m.M
ae=int32(*(*int8)(unsafe.Add(a,_consts[117])))
af=Fn14713(m,ae)
a=m.M
if ad==af{goto t
}
Q=b
R=I
u:aj=int32(*_i8(a,uint32(Q)))
ak=int32(*_i8(a,uint32(R)))
if ak<aj{goto v
}
S= -1
w:T=S
x:if T!=0{goto a
}
e=740
goto b
l:f=u
y:v= *_i32(a,uint32(f)+4)
if v==0{goto z
}
X= *_i32(a,uint32(v))
if X==141{g=f
goto n
}
z:w= *_i32(a,uint32(f))
if w!=0{f=w
goto y
}
goto m
p:Y= *_i32(a,uint32(j<<2)+uint32(_consts[118]))
y=int32(uint32(Y)>>3)&1
goto q
s:n=h+c-1
if b==0{goto e
}
if n==0{goto e
}
B=int32(*_u8(a,uint32(n)))
if B==0{q=b
goto f
}
d=b
o=n+1
C=B
D=19
A: *_u8(a,uint32(d))=uint8(C)
E=int32(*_u8(a,uint32(o)))
if E==0{goto B
}
p=1
F=D-p
if F!=0{d=d+p
o=o+p
C=E
D=F
goto A
}
q=d+1
f:ac=0
*_u8(a,uint32(q))=uint8(ac)
e:goto c
B:q=d+1
goto f
t:K=b
L=I
N=J
C:if N&255==0{goto D
}
O=1
r=K+O
P=int32(*_i8(a,uint32(r)))
ag=Fn14713(m,P)
a=m.M
s=L+O
ah=int32(*_i8(a,uint32(s)))
ai=Fn14713(m,ah)
a=m.M
if ag==ai{K=r
L=s
N=P
goto C
}
Q=r
R=s
goto u
D:T=0
goto x
v:S=1
goto w
k:return
}
func Fn14658(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ae,af,ag,z,ah,ai,c,aj,ak,al,am,an,q,A,r,B int32
var ao,C,D,d,E,s,l,ap,aq,ar,f,t,F,G,H,I int32
var J,K,u,g,b,n,h,L,as,o,at,N,O,i,j,P int32
var au,Q,p,R,S,v,T,U,V,av,W,X,w,Y,k,aw int32
var x,Z,aa,ax,e,ab,ac,y,ad,ay int32
_=at
ae=m.G0
af=m.G4
if ae-af<65536{goto g
}
ag=m.G0
m.G0=ag-32
z= *_i32(a,uint32(l0)+uint32(_consts[119]))
ah= *_i32(a,uint32(z))
ai= *_i32(a,uint32(ah))
c=m.T0[ai].(func(*base.Module,int32,int32)int32)(m,z,12)
a=m.M
aj=m.ExcPending
if aj!=0{goto d
}
ak= *_i32(a,uint32(l0)+uint32(_consts[119]))
al=Fn14437(m,ak,l1)
a=m.M
am=m.ExcPending
if am!=0{goto d
}
*_i32(a,uint32(c)+8)=al
an= *_i32(a,uint32(l0)+uint32(_consts[120]))
if an==0{goto h
}
i:d=0
*_i32(a,uint32(c))=d
*_i32(a,uint32(c)+4)=l2
E= *_i32(a,uint32(l0)+128)
s= *_i32(a,uint32(l0)+68)
l= *_i32(a,uint32(s)+36)
ap= *_i32(a,uint32(l0)+472)
if ap!=0{goto e
}
aq= *_i32(a,uint32(s)+28)
if aq!=0{goto e
}
f=0
j:t=0
F=base.B2i32(l&8188!=t)|base.B2i32(uint32(E-3)<2)
if F!=0{goto k
}
G=base.B2i32(E&-3==t)
l:if l==0{goto m
}
if base.B2i32(l!=393216)|f!=0{goto n
}
Q=131072
o:p=Q
b:if p==131072{goto p
}
if l1==0{e=d
goto a
}
W=int32(*_u8(a,uint32(l1)))
if W==0{e=d
goto a
}
X=W
w=l1+1
Y=d
q:k=base.I32_extend8_s(X)
if 127<uint32(k){x=k
goto f
}
aw= *_i32(a,uint32(k<<2)+uint32(_consts[118]))
if aw&64==0{x=k
goto f
}
x=k+32
f:Z=base.I32_extend8_s(x)+Y*31
aa=int32(*_u8(a,uint32(w)))
if aa!=0{X=aa
w=w+1
Y=Z
goto q
}
ax=base.I32_rem_u_s(Z,int32(1021))
e=ax
a:ab=l0+1644+e<<2
ac= *_i32(a,uint32(ab))
if ac==0{goto r
}
y=ac
s:ad= *_i32(a,uint32(y))
if ad!=0{y=ad
goto s
}
*_i32(a,uint32(y))=c
t:ay=m.G0
m.G0=ay+32
return
g:base.Wasm_trap_unreachable()
for{}
d:return
h:q= *_i32(a,uint32(c)+8)
A=int32(*_u8(a,uint32(q)))
if A!=0{goto u
}
v: *_i32(a,uint32(c)+8)=q
goto i
u:r=q
B=A
w:ao=Fn14713(m,base.I32_extend8_s(B))
a=m.M
*_u8(a,uint32(r))=uint8(ao)
C=r+1
D=int32(*_u8(a,uint32(C)))
if D!=0{r=C
B=D
goto w
}
goto v
e:ar= *_i32(a,uint32(l0)+204)
f=base.B2i32(ar==0)
goto j
k:G=t
goto l
m:H=131072
if f!=0{goto x
}
I=H
y:if l!=0{goto z
}
J=I
A:p=J
goto b
x:I=262144
goto y
z:J=H
goto A
n:K= *_i32(a,uint32(s)+32)
if G&f==0{goto B
}
if K&393216==262144{p=262144
goto b
}
B:u=0
g=u
b=u
n=24027152
h=u
C:if int32(1)<<(uint(g)%32)&659455!=0{goto D
}
L=0
E:if L!=0{i=b
j=h
goto c
}
if F&base.B2i32(uint32(g-17)<4294967285)!=0{i=b
j=h
goto c
}
as= *_i32(a,uint32(n+4))
if as&K==0{i=b
j=h
goto c
}
o= *_i32(a,uint32(n))
at=base.B2i32(uint32(b-1)<uint32(o))
if uint32(b-1)<uint32(o){goto F
}
N=g
G:if uint32(b-1)<uint32(o){goto H
}
O=o
I:i=O
j=N
c:P=g+1
if P!=19{g=P
b=i
n=n+28
h=j
goto C
}
if i==0{goto J
}
au= *_i32(a,uint32(j*28)+uint32(_consts[121]))
Q=au
goto o
D:L=f
goto E
F:N=h
goto G
H:O=b
goto I
J:p=0
goto b
p:if l1==0{e=d
goto a
}
R=int32(*_u8(a,uint32(l1)))
if R==0{e=d
goto a
}
S=R
v=l1+1
T=d
K:U=base.I32_extend8_s(S)+T*31
V=int32(*_u8(a,uint32(v)))
if V!=0{S=V
v=v+1
T=U
goto K
}
av=base.I32_rem_u_s(U,int32(1021))
e=av
goto a
r: *_i32(a,uint32(ab))=c
goto t
}
func Fn14716(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,b,f,g,c,v,h,i,d,j,w,k,x,e int32
var y,z,A,B,C,D,E,l,F,G,H,I,n,J,K,L int32
var N,o,O,P,Q,p,R,S,q,T,U,V,W,X,r,Y int32
var Z,aa,ab int32
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
m.G0=u-32
if l1!=0{goto f
}
g:ab=m.G0
m.G0=ab+32
return
e:base.Wasm_trap_unreachable()
for{}
f:b=l1
h:f= *_i32(a,uint32(b)+8)
g= *_i32(a,uint32(b)+20)
if g!=0{goto i
}
j:R= *_i32(a,uint32(b)+12)
Fn14716(m,l0,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
q= *_i32(a,uint32(l0)+uint32(_consts[119]))
T= *_i32(a,uint32(b)+32)
U= *_i32(a,uint32(q))
V= *_i32(a,uint32(U)+8)
m.T0[V].(func(*base.Module,int32,int32))(m,q,T)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+44)
if X!=0{goto k
}
*_i32(a,uint32(b)+12)=0
d:if f!=0{b=f
goto h
}
goto g
i:c=g
l:v= *_i32(a,uint32(c)+20)
if v==0{goto b
}
h= *_i32(a,uint32(c)+4)
if h==0{goto b
}
i= *_i32(a,uint32(h))
if base.B2i32(i!=87)&base.B2i32(i!=64)!=0{goto b
}
d=0
if b==d{e=d
goto c
}
j= *_i32(a,uint32(b)+28)
if j==0{e=d
goto c
}
w= *_i32(a,uint32(j))
k=w-1
if 63<uint32(k){e=d
goto c
}
x=int32(*_u8(a,uint32(k)+uint32(_consts[122])))
e=x
c:if e==0{goto b
}
y= *_i32(a,uint32(c)+24)
Fn14636(m,l0,y,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:A= *_i32(a,uint32(c))
*_i32(a,uint32(b)+20)=A
B= *_i32(a,uint32(c)+8)
Fn14716(m,l0,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(c)+12)
Fn14716(m,l0,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
l= *_i32(a,uint32(l0)+uint32(_consts[119]))
F= *_i32(a,uint32(c)+20)
G= *_i32(a,uint32(l))
H= *_i32(a,uint32(G)+8)
m.T0[H].(func(*base.Module,int32,int32))(m,l,F)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
n= *_i32(a,uint32(l0)+uint32(_consts[119]))
J= *_i32(a,uint32(c)+24)
K= *_i32(a,uint32(n))
L= *_i32(a,uint32(K)+8)
m.T0[L].(func(*base.Module,int32,int32))(m,n,J)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
o= *_i32(a,uint32(l0)+uint32(_consts[119]))
O= *_i32(a,uint32(o))
P= *_i32(a,uint32(O)+8)
m.T0[P].(func(*base.Module,int32,int32))(m,o,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
p= *_i32(a,uint32(b)+20)
if p!=0{c=p
goto l
}
goto j
a:return
k:r= *_i32(a,uint32(l0)+uint32(_consts[119]))
Y= *_i32(a,uint32(r))
Z= *_i32(a,uint32(Y)+8)
m.T0[Z].(func(*base.Module,int32,int32))(m,r,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto d
goto d
}
func Fn14944(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,g,h,i,Y,E,Z,j,k,l,aa,ab,F,G,f,c int32
var b,n,z,A,d,H,o,I,p,q,r,ac,ad,J,K,ae int32
var af,L,N,O,P,Q,R,S,s,t,u,ag,ah,T,U,V int32
var v,w,x,ai,aj,W,X,ak,B,al,C,y,am,D,an,ao int32
var ap int32
e=0
g= *_i32(a,uint32(l0)+12)
if g==e{goto a
}
h= *_i32(a,uint32(l0)+4)
if uint32(g)<=uint32(h){goto a
}
i= *_i32(a,uint32(l0)+24)
if uint32(i)<=uint32(l3){goto h
}
B=i
i:al= *_i32(a,uint32(l0)+20)
if uint32(l3)<uint32(al){goto a
}
if uint32(B)<=uint32(l3){goto a
}
C=B-l3
if uint32(C)<uint32(l5){goto a
}
y= *_i32(a,uint32(l2))
if y!=0{goto j
}
g:D=3
*_i32(a,uint32(l1+y<<(uint(D)%32))+4)=C
an= *_i32(a,uint32(l2))
ao= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1+an<<(uint(D)%32)))=ao+D
ap= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=ap+1
a:return
h:if uint32(i)<uint32(l3){goto k
}
l:c= *_i32(a,uint32(l0)+12)
if c!=0{goto m
}
n: *_i64(a,uint32(l0)+20)= -1
b:ak= *_i32(a,uint32(l0)+24)
B=ak
goto i
k:Y= *_i32(a,uint32(l0)+8)
E=Y+(l3-i)
if E==0{f=e
goto c
}
if h==g{f=e
goto c
}
Z= *_i32(a,uint32(l0))
j=Z+h*12+8
k=h+1
l=E
o:aa= *_i32(a,uint32(j))
ab= *_i32(a,uint32(j-4))
F=aa+ab
if uint32(l)<uint32(F){goto p
}
*_i32(a,uint32(l0)+4)=k
G=l-F
if G==0{f=e
goto c
}
if k!=g{j=j+12
k=k+1
l=G
goto o
}
f=e
c: *_i32(a,uint32(l0)+8)=f
goto l
p:f=l
goto c
q:n= *_i32(a,uint32(l0))
z=n+b*12
A= *_i32(a,uint32(z)+4)
d= *_i32(a,uint32(l0)+8)
H=A-d
if uint32(H)<=uint32(A){goto r
}
o=0
s:if uint32(l4)<=uint32(o){goto t
}
ae= *_i32(a,uint32(z)+8)
af= *_i32(a,uint32(z))
*_i32(a,uint32(l0)+28)=af
L=l3+o
*_i32(a,uint32(l0)+20)=L
N=d-A
if uint32(N)<=uint32(d){goto u
}
O=0
v:P=ae-O
Q=L+P
*_i32(a,uint32(l0)+24)=Q
R=l3+l4
if uint32(R)<uint32(Q){goto w
}
V=d+o+P
if V==0{goto d
}
if b==c{goto d
}
v=b+1
w=b*12+n+8
x=V
x:ai= *_i32(a,uint32(w))
aj= *_i32(a,uint32(w-4))
W=ai+aj
if uint32(x)<uint32(W){goto y
}
*_i32(a,uint32(l0)+4)=v
X=x-W
if X==0{goto d
}
if base.B2i32(v==c)==0{v=v+1
w=w+12
x=X
goto x
}
d: *_i32(a,uint32(l0)+8)=0
goto b
m:b= *_i32(a,uint32(l0)+4)
if uint32(b)<uint32(c){goto q
}
goto n
y: *_i32(a,uint32(l0)+8)=x
goto b
z: *_i32(a,uint32(l0)+8)=u
goto b
A: *_i32(a,uint32(l0)+8)=r
goto b
r:o=H
goto s
t: *_i64(a,uint32(l0)+20)= -1
I=l4+d
if I==0{goto e
}
if b==c{goto e
}
p=b+1
q=b*12+n+8
r=I
B:ac= *_i32(a,uint32(q))
ad= *_i32(a,uint32(q-4))
J=ac+ad
if uint32(r)<uint32(J){goto A
}
*_i32(a,uint32(l0)+4)=p
K=r-J
if K==0{goto e
}
if base.B2i32(p==c)==0{p=p+1
q=q+12
r=K
goto B
}
e: *_i32(a,uint32(l0)+8)=0
goto b
u:O=N
goto v
w: *_i32(a,uint32(l0)+24)=R
S=l4+d
if S==0{goto f
}
if b==c{goto f
}
s=b+1
t=b*12+n+8
u=S
C:ag= *_i32(a,uint32(t))
ah= *_i32(a,uint32(t-4))
T=ag+ah
if uint32(u)<uint32(T){goto z
}
*_i32(a,uint32(l0)+4)=s
U=u-T
if U==0{goto f
}
if base.B2i32(s==c)==0{s=s+1
t=t+12
u=U
goto C
}
f: *_i32(a,uint32(l0)+8)=0
goto b
j:if 4095<uint32(y){goto a
}
am= *_i32(a,uint32(l1+y<<3-4))
if uint32(C)<=uint32(am){goto a
}
goto g
goto g
}
func Fn15116(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,y,b,z,A,d,e,B,f,g,C,h,i,D int32
var j,k,E,l,n,F,o,p,G,q,H,r,I,c,s,t int32
var J,u,K int32
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
m.G0=x-32
y= *(*int32)(unsafe.Add(a,_consts[123]))
b=m.T0[y].(func(*base.Module,int32)int32)(m,80)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b!=0{goto e
}
t=0
f:u=t
g:K=m.G0
m.G0=K+32
return u
d:base.Wasm_trap_unreachable()
for{}
b:Fn15109(m,b)
a=m.M
J=m.ExcPending
if J==0{u=0
goto g
}
a:return 0
e:base.MemoryFill(m,b,int32(0),int32(80))
*_i32(a,uint32(b)+4)=17
A= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(b)+48)=A
d= *_i32(a,uint32(l0)+8)
if d!=0{goto h
}
i:f= *_i32(a,uint32(l0)+52)
if f!=0{goto j
}
k:h= *_i32(a,uint32(l0)+56)
if h!=0{goto l
}
m:j= *_i32(a,uint32(l0)+40)
if j!=0{goto n
}
o:l= *_i32(a,uint32(l0)+36)
if l!=0{goto p
}
q:o= *_i32(a,uint32(l0)+64)
if o!=0{goto r
}
s:q= *_i32(a,uint32(l0)+12)
if q!=0{goto t
}
u:t=b
goto f
h:e=Fn15578(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+8)=e
if e==0{goto b
}
goto i
j:g=Fn15578(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+52)=g
if g==0{goto b
}
goto k
l:i=Fn15578(m,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+56)=i
if i==0{goto b
}
goto m
n:k=Fn15578(m,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+40)=k
if k==0{goto b
}
goto o
p:n=Fn15578(m,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+36)=n
if n==0{goto b
}
goto q
r:p=Fn15578(m,o)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+64)=p
if p==0{goto b
}
goto s
t:H= *_i32(a,uint32(b)+32)
r=Fn15407(m,q,H,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+12)=r
c=r
v:if c!=0{goto w
}
c: *_i32(a,uint32(b)+16)=c
goto u
w:s= *_i32(a,uint32(c)+24)
if s!=0{c=s
goto v
}
goto c
goto c
}
func Fn15179(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,af,g,ag,A,B,C,D,i,E,F,G,j,H,I,J int32
var K,h,k,L,l,N,O,P,n,Q,R,o,p,c,S,T int32
var q,r,s,U,V,W,X,ah,t,Y,u,Z,v,aa,b,ab int32
var ai,aj,ak,al,w,am,an,ac,d,x,ad,y,z,ae,ao,ap int32
var e int32
f=0
af=m.G0
g=af-16
m.G0=g
if l0==f{e=f
goto a
}
if l1==0{e=f
goto a
}
ag= *_i32(a,uint32(l0)+4)
if ag==0{e=f
goto a
}
A= *_i32(a,uint32(l0)+16)
B=base.I32_rotl(A,int32(15))
C=A^15104
D=int32(*_u8(a,uint32(l1)))
if D!=0{goto i
}
J=B
K=C
j:h=K*9
k=base.I32_rotl(J+h,int32(7))*5
if l2==0{o=k
p=h
goto d
}
L=int32(*_u8(a,uint32(l2)))
if L==0{o=k
p=h
goto d
}
l=l2+1
N=L
O=k
P=h
k:n=(P+N&255)*9
Q=base.I32_rotl(n+O,int32(7))*5
R=int32(*_u8(a,uint32(l)))
if R!=0{l=l+1
N=R
O=Q
P=n
goto k
}
o=Q
p=n
d:c=0
S=p*9
T=5
q=base.I32_rotl(o+S,int32(7))*T
r=q^S+base.I32_rotl(q,int32(14))
s=r^q+base.I32_rotl(r,int32(26))
U=s^r+base.I32_rotl(s,T)
V=U^s+base.I32_rotl(U,int32(24))
W=g+12
X= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(l0)+4)
t=ah-1
Y=t&V
u=X+Y*20
Z= *_i32(a,uint32(u))
if Z==c{goto l
}
v=0
aa=Z
b=u
m:if aa!=V|-2147483648{goto b
}
ab= *_i32(a,uint32(b)+4)
ai= *_i32(a,uint32(l0)+12)
if ai==0{goto c
}
if l1!=ab{goto c
}
aj= *_i32(a,uint32(b)+8)
if aj!=l2{goto c
}
ak= *_i32(a,uint32(b)+12)
if ak==c{goto e
}
c:al=Fn37990(m,ab,l1)
a=m.M
if al!=0{goto b
}
w= *_i32(a,uint32(b)+8)
if l2==0{goto f
}
if w==0{goto f
}
am=Fn37990(m,w,l2)
a=m.M
if am==0{goto g
}
b:ac=v+(Y+1)
if ac&t!=0{goto n
}
d=X
o:x= *_i32(a,uint32(d))
if x==0{y=d
z=c
goto h
}
ad=v+1
if uint32(ad)<=uint32((ac-x)&t){v=ad
aa=x
b=d
goto m
}
y=d
z=c
h: *_i32(a,uint32(W))=z
ae=y
p:ao= *_i32(a,uint32(g)+12)
if ao==0{e=c
goto a
}
ap= *_i32(a,uint32(ae)+16)
e=ap
a:m.G0=g+16
return e
i:i=l1+1
E=D
F=B
G=C
q:j=(G+E&255)*9
H=base.I32_rotl(j+F,int32(7))*5
I=int32(*_u8(a,uint32(i)))
if I!=0{i=i+1
E=I
F=H
G=j
goto q
}
J=H
K=j
goto j
l: *_i32(a,uint32(W))=0
ae=u
goto p
e:y=b
z=1
goto h
g:an= *_i32(a,uint32(b)+12)
if c|an!=0{goto b
}
goto e
f:if l2|w!=0{goto b
}
goto g
n:d=b+20
goto o
}
func Fn15353(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,C,D,E,F,G,b,H,u,I,v,J,f,i,j,k int32
var l,w,K,x,c,L,g,d,n,o,p,q,y,N,z,e int32
var O,A,P,Q,B,R,S,T,U,r,h,V int32
var s int64
t=0
C=m.G0
D=m.G4
if C-D<65536{goto i
}
E=m.G0
m.G0=E-32
if l0!=0{goto j
}
k:G= *(*int32)(unsafe.Add(a,_consts[123]))
b=m.T0[G].(func(*base.Module,int32)int32)(m,24)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if b==0{r=t
goto f
}
s=0
*_i64(a,uint32(b))=s
*_i64(a,uint32(b)+16)=s
*_i64(a,uint32(b)+8)=s
*_i32(a,uint32(b)+4)=18
if l1!=0{goto l
}
m:if l2!=0{goto n
}
o:if l0==0{goto p
}
f= *_i32(a,uint32(l0)+48)
if f==0{goto q
}
i= *_i32(a,uint32(f)+12)
j= *_i32(a,uint32(b)+12)
if i==j{goto r
}
if i==0{goto s
}
if j==0{goto t
}
k=i
l=j
u:w=int32(*_u8(a,uint32(k)))
K=int32(*_u8(a,uint32(l)))
if w!=K{goto v
}
x=1
if w!=0{k=k+x
l=l+x
goto u
}
c=1
b:if c!=0{goto w
}
x:g=f
g:d= *_i32(a,uint32(g))
if d==0{goto y
}
n= *_i32(a,uint32(d)+12)
o= *_i32(a,uint32(b)+12)
if n==o{goto z
}
if n==0{goto A
}
if o==0{goto B
}
p=n
q=o
C:y=int32(*_u8(a,uint32(p)))
N=int32(*_u8(a,uint32(q)))
if y!=N{goto D
}
z=1
if y!=0{p=p+z
q=q+z
goto C
}
e=1
c:if e==0{g=d
goto g
}
O= *_i32(a,uint32(d)+8)
if O==0{g=d
goto g
}
d:A= *_i32(a,uint32(b)+8)
if A!=0{goto E
}
F:B= *_i32(a,uint32(b)+12)
if B!=0{goto G
}
h:T= *(*int32)(unsafe.Add(a,_consts[16]))
m.T0[T].(func(*base.Module,int32))(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
r=0
f:h=r
e:V=m.G0
m.G0=V+32
return h
i:base.Wasm_trap_unreachable()
for{}
y: *_i32(a,uint32(g))=b
h=b
goto e
j:F= *_i32(a,uint32(l0)+4)
if F!=1{r=t
goto f
}
goto k
a:return 0
l:u=Fn15578(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+8)=u
if u==0{goto d
}
goto m
n:v=Fn15578(m,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+12)=v
if v==0{goto d
}
goto o
p:h=b
goto e
q: *_i32(a,uint32(l0)+48)=b
h=b
goto e
r:c=1
goto b
s:c=0
goto b
t:c=0
goto b
v:c=0
goto b
w:L= *_i32(a,uint32(f)+8)
if L!=0{goto d
}
goto x
z:e=1
goto c
A:e=0
goto c
B:e=0
goto c
D:e=0
goto c
E:P= *(*int32)(unsafe.Add(a,_consts[16]))
m.T0[P].(func(*base.Module,int32))(m,A)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto F
G:R= *(*int32)(unsafe.Add(a,_consts[16]))
m.T0[R].(func(*base.Module,int32))(m,B)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto h
goto h
}
func Fn15527(m*base.Module,l0 int32)int32{a:=m.M
var o,A,d,c,B,f,p,C,q,r,s,D,E,t,u,g int32
var F,G,b,v,h,j,k,w,H,I,J,K,L,i,l,x int32
var y,n,z,e int32
_=F
o=0
A=m.G0
d=A-16
m.G0=d
if l0==o{goto e
}
c=1
B= *_i32(a,uint32(l0)+44)
if B<=0{e=c
goto b
}
f= *_i32(a,uint32(l0)+40)
if f==0{e=c
goto b
}
p= *_i32(a,uint32(f))
if p==0{b=c
goto a
}
C= *_i32(a,uint32(p)+36)
if C!=4{b=c
goto a
}
q= *_i32(a,uint32(f)+8)
if q==0{b=c
goto a
}
r=0
s=Fn15741(m,q,r,r)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
if 0<s{b=c
goto a
}
if s== -5{goto f
}
t= *_i32(a,uint32(f)+4)
u= *_i32(a,uint32(t)+8)
*_i64(a,uint32(d)+4)=0
*_i32(a,uint32(d))=u
g=0
F=Fn15486(m,l0,t,504,2,u,g,g,g,9745842,d)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
b=g
a:v= *_i32(a,uint32(l0)+44)
if v<=0{e=b
goto b
}
h=v-1
*_i32(a,uint32(l0)+44)=h
j= *_i32(a,uint32(l0)+52)
k=j+h*12
w= *_i32(a,uint32(k))
*_i64(a,uint32(k))=0
if w==0{i=h
l=j
goto d
}
H= *_i32(a,uint32(w)+36)
if H!=4{i=h
l=j
goto d
}
I= *_i32(a,uint32(k)+8)
Fn15740(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
K= *_i32(a,uint32(l0)+44)
L= *_i32(a,uint32(l0)+52)
i=K
l=L
d:x=12
y=l+i*x
n=0
*_i32(a,uint32(y)+8)=n
if n<i{goto g
}
z=n
h: *_i32(a,uint32(l0)+40)=z
e=b
b:m.G0=d+16
return e
e:e=o
goto b
c:return 0
f:Fn15483(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
b=0
goto a
g:z=y-x
goto h
}
func Fn15571(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,e,f,z,n,g,A,B,C,o,i,D,b,E int32
var F,G,H,j,I,J,K,k,c,L,p,l,N,O,q,r int32
var s,P,h,t,Q,R,u,S,T,U,v,d int32
w=m.G0
x=m.G4
if w-x<65536{goto h
}
y=m.G0
e=y-16
m.G0=e
f= -1
if l0==0{d=f
goto a
}
z= *_i32(a,uint32(l0)+28)
if z!=0{d=f
goto a
}
n=4000
if l1<=n{goto i
}
g=l1
j:A= *_i32(a,uint32(l0)+4)
if A==0{goto k
}
B= *_i32(a,uint32(l0)+12)
if B==0{goto l
}
o= *_i32(a,uint32(l0)+20)
if o!=0{b=o
goto c
}
i=Fn15070(m,6000)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(l0)+20)=i
if i!=0{b=i
goto c
}
*_i32(a,uint32(l0)+28)=2
d=f
a:m.G0=e+16
return d
h:base.Wasm_trap_unreachable()
for{}
i:g=n
goto j
e:Q= *_i32(a,uint32(l0)+12)
if Q==0{d=t
goto a
}
R= *_i32(a,uint32(l0)+4)
if R!=0{goto m
}
u=g
n: *_i32(a,uint32(e)+12)=u
S=Fn15126(m,l0,e+12,0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
U= *_i32(a,uint32(e)+12)
if S!=0{goto o
}
v=U
p:d=v
goto a
k:t=0
goto e
c:E=Fn15075(m,b,g)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E<0{goto q
}
G= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(l0))
j=0
if b==j{k=j
goto f
}
I=int32(*_u8(a,uint32(b)+20))
if I&3!=0{k=j
goto f
}
J= *_i32(a,uint32(b))
K= *_i32(a,uint32(b)+8)
k=J+K
f:c=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,H,k,g)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if 0<c{goto g
}
*_i32(a,uint32(l0)+4)=10384
if 0<=c{goto g
}
if c== -1{goto r
}
p=0-c
s: *_i32(a,uint32(l0)+28)=p
t:d= -1
goto a
l:C= *_i32(a,uint32(l0)+16)
b=C
goto c
b:return 0
q: *_i32(a,uint32(l0)+28)=2
d=f
goto a
g:l= -1
if b==0{h=l
goto d
}
N=int32(*_u8(a,uint32(b)+20))
if N&7!=0{h=l
goto d
}
O= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(b)+8)
if uint32(O-q)<uint32(c){h=l
goto d
}
r=c+q
*_i32(a,uint32(b)+8)=r
s=0
P= *_i32(a,uint32(b))
*_u8(a,uint32(P+r))=uint8(s)
h=s
d:if 0<=h{t=c
goto e
}
*_i32(a,uint32(l0)+28)=2
goto t
r:p=1500
goto s
m:u= -1
goto n
o:v= -1
goto p
}
func Fn15602(m*base.Module,l0 int32)int32{a:=m.M
var e,A,B,C,c,p,l,f,g,h,q,i,r,j,D,k int32
var E,s,t,d,n,u,F,G,v,w,x,y,H,o,I,J int32
var K,b,z,L int32
e=0
A=m.G0
B=m.G4
if A-B<65536{goto c
}
C=m.G0
m.G0=C-32
if l0==0{b=e
goto a
}
c= *_i32(a,uint32(l0))
if c==0{b=e
goto a
}
p=int32(*_u8(a,uint32(c)))
if p==0{goto d
}
l=e
f=e
g=p
e:h=f+base.B2i32(g&255==37)
q=1
i=l+q
r=int32(*_u8(a,uint32(l+c+q)))
if r!=0{l=i
f=h
g=r
goto e
}
if h==0{b=c
goto a
}
j=0
if h<j{b=j
goto a
}
if uint32(h^2147483647)<uint32(i){b=j
goto a
}
D= *(*int32)(unsafe.Add(a,_consts[123]))
k=m.T0[D].(func(*base.Module,int32)int32)(m,f+base.B2i32(g&255==37)+i+1)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if k!=0{goto f
}
o=j
g:I= *_i32(a,uint32(l0))
J= *(*int32)(unsafe.Add(a,_consts[16]))
m.T0[J].(func(*base.Module,int32))(m,I)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(l0))=o
b=o
a:z=b
h:L=m.G0
m.G0=L+32
return z
c:base.Wasm_trap_unreachable()
for{}
d:z=c
goto h
b:return 0
f:s= *_i32(a,uint32(l0))
t=int32(*_u8(a,uint32(s)))
if t!=0{goto i
}
j:H=0
*_u8(a,uint32(k+(f+base.B2i32(g&255==37))+i))=uint8(H)
o=k
goto g
i:d=k
n=s
u=t
k: *_u8(a,uint32(d))=uint8(u)
F=int32(*_u8(a,uint32(n)))
if F==37{goto l
}
v=d
m:w=1
x=n+w
y=int32(*_u8(a,uint32(x)))
if y!=0{d=v+w
n=x
u=y
goto k
}
goto j
l:G=37
*_u8(a,uint32(d)+1)=uint8(G)
v=d+1
goto m
}
func Fn15739(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,n,o,p,q,r,s,b,t,e,u,v,w,g,x,f int32
var y,z,A,B,h,C,D,i,j,k,c,l,E int32
d=0
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
if l0==0{c=d
goto a
}
q= *_i32(a,uint32(l0)+40)
if q==0{goto d
}
e:s= *(*int32)(unsafe.Add(a,_consts[123]))
b=m.T0[s].(func(*base.Module,int32)int32)(m,92)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if b==0{c=d
goto a
}
e=0
base.MemoryFill(m,b+12,e,int32(80))
*_i32(a,uint32(b)+36)=e
*_i64(a,uint32(b))=4294967296
*_i32(a,uint32(b)+8)=l0
u= *_i32(a,uint32(l0)+40)
if u==e{goto f
}
g: *_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+12)=l1
*_i64(a,uint32(b)+24)=0
g= *_i32(a,uint32(l0)+20)
if 0<g{goto h
}
i=0
*_i32(a,uint32(b)+44)=i
j=i
i:k=0
*_i32(a,uint32(b)+88)=k
*_i32(a,uint32(b)+80)=k
*_i64(a,uint32(b)+68)= -4294967296
*_i64(a,uint32(b)+48)=0
*_i32(a,uint32(b)+84)=j
c=b
a:l=c
j:E=m.G0
m.G0=E+32
return l
c:base.Wasm_trap_unreachable()
for{}
d:r= *_i32(a,uint32(l0)+8)
if r==0{c=d
goto a
}
goto e
b:return 0
f:v= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(v))
*_i32(a,uint32(b)+20)=w
goto g
h:x= *(*int32)(unsafe.Add(a,_consts[123]))
f=m.T0[x].(func(*base.Module,int32)int32)(m,g<<3)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(b)+44)=f
if f==0{goto k
}
B= *_i32(a,uint32(l0)+20)
h=B<<3
if h!=0{goto l
}
m:C= *_i32(a,uint32(b)+44)
D= *_i32(a,uint32(l0)+20)
j=C+D<<2
goto i
k:z= *(*int32)(unsafe.Add(a,_consts[16]))
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
l=0
goto j
l:base.MemoryFill(m,f,int32(0),h)
goto m
}
func Fn16103(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,q,f,d,r,s,t,u,v,w,h,i,x,j,y,z int32
var A,B,e,C,D,b,E,F,k,G,H,I,J,K,l,n int32
var L,N,O,P,Q,R,S,o,T,U,p,V,W,X,c int32
_,_=E,W
g=0
q=m.G0
f=q-16
m.G0=f
d= -1
if l0==g{c=d
goto b
}
if l2==0{c=d
goto b
}
r= *_i32(a,uint32(l0)+8)
if r==0{c=d
goto b
}
s=int32(*_u8(a,uint32(l2)))
if s==0{c=d
goto b
}
if l1!=0{goto c
}
h=g
d:i=Fn15592(m,h,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=Fn16101(m,l0,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[16]))
m.T0[z].(func(*base.Module,int32))(m,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if j<0{c=d
goto b
}
if l3!=0{goto e
}
f:c=j
b:m.G0=f+16
return c
c:t=Fn15578(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn15592(m,t,9362624)
a=m.M
w=m.ExcPending
if w==0{h=v
goto d
}
a:return 0
e:B= *(*int32)(unsafe.Add(a,_consts[123]))
e=m.T0[B].(func(*base.Module,int32)int32)(m,12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if e==0{goto g
}
k=Fn15578(m,8565601)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if l1!=0{goto h
}
l=k
i: *_i32(a,uint32(e))=l
n=Fn15578(m,l3)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(e)+4)=n
if n==0{goto j
}
o= *_i32(a,uint32(l0)+4)
if o==0{goto k
}
T= *_i32(a,uint32(o))
U= *_i32(a,uint32(T))
p=U
l: *_i32(a,uint32(e)+8)=p
V= *_i32(a,uint32(l0)+8)
W=Fn15480(m,V,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto f
g:D= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(f))=9830569
b=0
E=Fn15158(m,b,b,b,D,b,25,2,3,b,b,b,b,b,8635152,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=d
goto b
h:H=Fn15592(m,k,9362624)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn15592(m,H,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l=J
goto i
j:Fn16086(m,l0,2,9830569)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(e))
P= *(*int32)(unsafe.Add(a,_consts[16]))
m.T0[P].(func(*base.Module,int32))(m,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[16]))
m.T0[R].(func(*base.Module,int32))(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=d
goto b
k:p=0
goto l
}
func Fn16566(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,r,n,s,t,i,u,v,j,e,w,x,y,f,z,A int32
var B,C,b,D,k,E,c,o,F,G,H,I,J,K,L,l int32
var N,O,p,P,g,q,Q,R,S,T,h int32
_=B
d=0
if l0==d{h=d
goto b
}
r= *_i32(a,uint32(l0))
if r!=0{h=d
goto b
}
if l1!=0{goto h
}
i:s= *_i32(a,uint32(l0)+1896)
if s==0{goto c
}
t=int32(*_u8(a,uint32(l0)+72))
if t&1!=0{goto c
}
i=0
if l0==i{j=i
goto f
}
u= *_i32(a,uint32(l0))
if u!=0{j=i
goto f
}
v= *_i32(a,uint32(l0)+128)
j=v
f:if j!=0{goto c
}
e=0
if l0==e{f=e
goto d
}
w= *_i32(a,uint32(l0))
if w!=0{f=e
goto d
}
x= *_i32(a,uint32(l0)+116)
if x!=0{f=e
goto d
}
y= *_i32(a,uint32(l0)+96)
f=base.B2i32(y==0)
d:if f!=0{goto c
}
z= *_i32(a,uint32(l0)+2596)
A= *_i32(a,uint32(l0)+1896)
B=Fn16565(m,z,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:b= *_i32(a,uint32(l0)+8)
D= *_i32(a,uint32(l0)+12)
if b==D{goto g
}
k=0
if l0==k{g=k
goto e
}
E= *_i32(a,uint32(l0))
if E!=0{g=k
goto e
}
c= *_i32(a,uint32(l0)+12)
if b==c{q=1
goto j
}
o= *_i32(a,uint32(l0)+56)
F= *_i32(a,uint32(c))
G= *_i32(a,uint32(b))
if F==G{goto k
}
H= *_i32(a,uint32(c)+36)
m.T0[H].(func(*base.Module,int32))(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0)+12)=b
J= *_i32(a,uint32(b)+28)
K=m.T0[J].(func(*base.Module,int32)int32)(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
l=K
l:N= *_i32(a,uint32(c)+44)
if N==o{goto m
}
O= *_i32(a,uint32(c)+40)
if o!=O{g=l
goto e
}
p=40
n:P= *_i32(a,uint32(p+b))
*_i32(a,uint32(l0)+56)=P
g=l
e:q=g
j:if q!=0{goto g
}
Fn16556(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return 0
b:return h
h:n= *_i32(a,uint32(l1)+800)
*_i32(a,uint32(l1)+800)=n+1
if n<=0{h=d
goto b
}
goto i
a:return 0
g:if l1!=0{goto o
}
p:S= *_i32(a,uint32(l0)+1896)
Fn16556(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+1896)=l1
h=1
goto b
k: *_i32(a,uint32(l0)+12)=b
l=1
goto l
m:p=44
goto n
o:R= *_i32(a,uint32(l1)+680)
*_i32(a,uint32(l0)+1992)=R
goto p
}
func Fn16684(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32,l18 int32,l19 int32,l20 int32,l21 int32,l22 int32,l23 int32,l24 int32,l25 int32,l26 int32,l27 int32,l28 int32,l29 int32,l30 int32,l31 int32)int32{a:=m.M
var l,e,n,f,o,b,p,q,r,s,g,t,h,c,u,i int32
var v,w,x,j,y,k,z,A,B,d int32
_,_=p,A
l=l6
e=Fn16710(m,l0,l1,l2,l3,l4,l5,l15,l16,l18,l21,l22,l23,l26,l27,l28,l29,l31)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e!=1{d=e
goto b
}
f=Fn16306(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b= *_i32(a,uint32(l31))
*_i32(a,uint32(b)+2616)=f
if f==0{goto d
}
h=1
*_i32(a,uint32(b)+2656)=h
*_u16(a,uint32(b)+32)=uint16(l)
*_i32(a,uint32(b)+8)=h
switch l2-65277{case 0,2:goto e
case 1:goto c
default:}
if l2==131071{c=24122832
goto f
}
if l2!=256{goto c
}
e:c=24122516
f: *_i32(a,uint32(b)+2684)=c
u= *_i32(a,uint32(c))
i=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b,l5,l9,l10,l11,l12,l13,l14,l15,l16,l17,l18,l19)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i==1{d=1
goto b
}
k=i
g:z= *_i32(a,uint32(l31))
A=Fn16685(m,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l31))=0
d=k
b:return d
a:return 0
d:p=Fn16685(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l31))=0
Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9128932,603,8653404)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,20,524308,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return-2
c:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9128932,622,8653404)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=0
Fn17930(m,20,786691,j,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k= -2
goto g
}
func Fn16903(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,n,c,d,o,p,q,r,e,s,f,g,t,u int32
var v,w,x,h,i,y,z,b,A int32
j=m.G0
k=m.G4
if j-k<65536{goto f
}
l=m.G0
m.G0=l-32
if l1== -1{goto g
}
r= *_i32(a,uint32(l0)+60)
if r==0{goto h
}
w= *_i32(a,uint32(l0)+168)
if w!=12{goto a
}
x= *_i32(a,uint32(l0)+116)
if x!=50{goto a
}
*_i32(a,uint32(l0)+128)=1
h= *_i32(a,uint32(l0)+2720)
if h==0{goto a
}
i= *_i32(a,uint32(h)+64)
if i==0{goto a
}
y= *_i32(a,uint32(l0)+2728)
m.T0[i].(func(*base.Module,int32,int32))(m,y,1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
a:b=1
c:A=m.G0
m.G0=A+32
return b
f:base.Wasm_trap_unreachable()
for{}
g:n= *_i32(a,uint32(l0)+116)
if n&-2!=50{goto a
}
*_i32(a,uint32(l0)+128)=1
c= *_i32(a,uint32(l0)+2720)
if c==0{goto d
}
d= *_i32(a,uint32(c)+64)
if d==0{goto d
}
o= *_i32(a,uint32(l0)+2728)
m.T0[d].(func(*base.Module,int32,int32))(m,o,1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
d:q= *_i32(a,uint32(l0)+168)
if q!=3{goto a
}
*_i32(a,uint32(l0)+168)=7
b=1
goto c
b:return 0
h:e= *_i32(a,uint32(l0)+116)
if l1!=0{goto i
}
if e!=50{goto a
}
j: *_i32(a,uint32(l0)+128)=1
f= *_i32(a,uint32(l0)+2720)
if f==0{goto e
}
g= *_i32(a,uint32(f)+64)
if g==0{goto e
}
t= *_i32(a,uint32(l0)+2728)
m.T0[g].(func(*base.Module,int32,int32))(m,t,1)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
e:if l1==0{goto a
}
v= *_i32(a,uint32(l0)+168)
if v!=3{goto a
}
*_i32(a,uint32(l0)+168)=7
b=1
goto c
i:if e&-2!=50{goto a
}
s= *_i32(a,uint32(l0)+168)
if s!=4{goto j
}
goto a
goto a
}
func Fn17262(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,k,l,n,o,g,p,d,q,w,e,x,r,h,y,s int32
var c,i,b,z,A,B,C,t,D,f,j,E,u int32
v= *_i32(a,uint32(l0)+40)
k= *_i32(a,uint32(l0)+28)
l= *_i32(a,uint32(v+int32(uint32(k^-1)>>7)&4))
*_i32(a,uint32(l0)+28)=k& -16
n=2147483647
o= *_i32(a,uint32(l))
if uint32(n)<=uint32(o){goto b
}
g=o
c:p=l2-1
if g<p{goto d
}
d=p
e:if d<=0{goto f
}
w= *_i32(a,uint32(l)+4)
e=0
g:x=int32(*_u8(a,uint32(e+w)))
if x!=10{goto h
}
h=e+1
i:y= *_i32(a,uint32(l0)+40)
s= *_i32(a,uint32(l0)+28)
c= *_i32(a,uint32(y+int32(uint32(s^-1)>>7)&4))
*_i32(a,uint32(l0)+28)=s& -16
i= *_i32(a,uint32(c))
if uint32(h)<uint32(i){goto j
}
b=i
k:if l1==0{goto a
}
if b<=0{goto a
}
if b!=0{goto l
}
m:A= *_i32(a,uint32(c))
*_i32(a,uint32(c))=A-b
B= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=B-b
C= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=C+b
j=b
n:E=0
*_u8(a,uint32(l1+j))=uint8(E)
u=j
o:return u
b:g=n
goto c
d:d=g
goto e
f:q=0
*_u8(a,uint32(l1))=uint8(q)
return q
h:r=e+1
if d!=r{e=r
goto g
}
h=d
goto i
j:b=h
goto k
a:if i==0{goto p
}
f=b
q:if f<=0{u=f
goto o
}
j=f
goto n
l:z= *_i32(a,uint32(c)+4)
base.MemoryCopy(m,l1,z,b)
goto m
p:t= *_i32(a,uint32(l0)+36)
if t!=0{D= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=D|9
f=t
goto q
}
return 0
}
func Fn17754(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,l,n,d,o,p,q,r,e,s,b,t,f,u int32
var v,g,w,h,x,y,z,A,B,C,D,E,F,G,H,c int32
var I int32
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
if l2==0{goto f
}
p= *_i32(a,uint32(l2)+8)
if p==0{goto g
}
b=Fn18827(m,112,9134136,44)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b!=0{goto h
}
i:c=0
b:I=m.G0
m.G0=I+32
return c
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9134136,36,8429259)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=0
Fn17930(m,16,108,d,d)
a=m.M
o=m.ExcPending
if o==0{c=0
goto b
}
a:return 0
g:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9134136,40,8429259)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=0
Fn17930(m,16,786689,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=0
goto b
h: *_i32(a,uint32(b)+104)=l0
if l1!=0{goto j
}
k: *_i32(a,uint32(b))=l2
v=int32(*_u8(a,uint32(l2)))
if v&2==0{goto l
}
d: *_i32(a,uint32(b)+28)=4
*_i32(a,uint32(b)+20)=0
y= *_i32(a,uint32(l2)+8)
z=m.T0[y].(func(*base.Module,int32)int32)(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{c=b
goto b
}
c:B= *_i32(a,uint32(b)+8)
Fn17307(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+12)
Fn17307(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+108)
Fn18829(m,F,9134136,72)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn18829(m,b,9134136,73)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto i
j:f=Fn18840(m,l1,9134136,50)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+108)=f
if f==0{goto c
}
goto k
l:g=Fn17308(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+8)=g
if g==0{goto c
}
h=Fn17308(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+12)=h
if h==0{goto c
}
goto d
goto d
}
func Fn18356(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,o,b,h,i,p,q,j,r,k,s,l,c,e,t,u int32
var v,n,w,x,y,z,A,B,C,D,E,F,G,H,f,I int32
var d int32
g=0
o=m.G0
b=o-32
m.G0=b
h= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+12)=g
if h!=0{goto d
}
e:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9128858,106,8973053)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
j=0
Fn17930(m,16,123,j,j)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=g
b:m.G0=b+32
return d
f: *_i32(a,uint32(b)+24)=i
k=32
s= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(s))
switch l-1034{case 0:c=k
goto c
case 1:goto g
default:}
if l==1087{c=k
goto c
}
c=57
c: *_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+16)=c
e=Fn17107(m,b+16,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if e<0{goto h
}
x= *_i32(a,uint32(l1)+8)
y= *_i32(a,uint32(x))
z=Fn19055(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+12)
C=Fn17072(m,l0,z,-1,0,B,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{d=1
goto b
}
E= *_i32(a,uint32(b)+12)
Fn18831(m,E,e,9128858,122)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9128858,123,8973053)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=0
Fn17930(m,16,524301,f,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=f
goto b
d:i= *_i32(a,uint32(h)+68)
if i!=0{goto f
}
goto e
a:return 0
g:c=56
goto c
h:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9128858,116,8973053)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
n=0
Fn17930(m,16,524301,n,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=0
goto b
}
func Fn18502(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,l,n,o,h,p,q,r,s,t,d,u,v,i,w,x int32
var e,y,f,b,z,j,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,k,c int32
g=Fn18496(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if g<=0{c=g
goto b
}
switch l0-1{case 0:goto f
default:case 7:goto g
}
c:b=Fn18495(m,l0,l1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b<=0{c=b
goto b
}
switch l0-2{case 0:goto h
default:c=b
case 5:goto i
}
b:return c
a:return 0
d: *_i32(a,uint32(l2)+20)=f
goto c
g:v= *_i32(a,uint32(l2)+4)
if v!=1{goto c
}
i= *_i32(a,uint32(l2)+24)
if i!=0{goto j
}
e=9844351
k: *_i32(a,uint32(l2)+24)=e
y=Fn37997(m,e)
a=m.M
f=y
goto d
f:n= *_i32(a,uint32(l2)+4)
switch n-1{case 0:goto l
case 1:default:goto c
}
h= *_i32(a,uint32(l2)+24)
if h==0{goto m
}
s=Fn18080(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=s
n: *_i32(a,uint32(l2)+24)=d
u=Fn37997(m,d)
a=m.M
f=u
goto d
l:o= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+36)=o
*_i32(a,uint32(l2)+24)=l2+40
f=50
goto d
m:p= *_i32(a,uint32(l2)+20)
q=Fn19057(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=q
goto n
j:w=Fn18080(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=w
goto k
e: *_i32(a,uint32(l2)+20)=k
c=b
goto b
i:H= *_i32(a,uint32(l2)+4)
if H!=2{c=b
goto b
}
I= *_i32(a,uint32(l2))
J= *_i32(a,uint32(I)+4)
K= *_i32(a,uint32(l2)+24)
L=Fn18478(m,J,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l2)+24)=L
k=0
goto e
h:j=1
A= *_i32(a,uint32(l2)+4)
if A!=j{c=b
goto b
}
B= *_i32(a,uint32(l2))
C= *_i32(a,uint32(B)+4)
D= *_i32(a,uint32(l2)+24)
E=Fn18478(m,C,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(G))=E
k=j
goto e
}
func Fn18514(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,l,n,o,h,p,q,r,s,t,d,u,v,i,w,x int32
var e,y,f,b,z,j,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,k,c int32
g=Fn18496(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if g<=0{c=g
goto b
}
switch l0-1{case 0:goto f
default:case 7:goto g
}
c:b=Fn18495(m,l0,l1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b<=0{c=b
goto b
}
switch l0-2{case 0:goto h
default:c=b
case 5:goto i
}
b:return c
a:return 0
d: *_i32(a,uint32(l2)+20)=f
goto c
g:v= *_i32(a,uint32(l2)+4)
if v!=1{goto c
}
i= *_i32(a,uint32(l2)+24)
if i!=0{goto j
}
e=9844351
k: *_i32(a,uint32(l2)+24)=e
y=Fn37997(m,e)
a=m.M
f=y
goto d
f:n= *_i32(a,uint32(l2)+4)
switch n-1{case 0:goto l
case 1:default:goto c
}
h= *_i32(a,uint32(l2)+24)
if h==0{goto m
}
s=Fn18079(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=s
n: *_i32(a,uint32(l2)+24)=d
u=Fn37997(m,d)
a=m.M
f=u
goto d
l:o= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+36)=o
*_i32(a,uint32(l2)+24)=l2+40
f=50
goto d
m:p= *_i32(a,uint32(l2)+20)
q=Fn19057(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=q
goto n
j:w=Fn18079(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=w
goto k
e: *_i32(a,uint32(l2)+20)=k
c=b
goto b
i:H= *_i32(a,uint32(l2)+4)
if H!=2{c=b
goto b
}
I= *_i32(a,uint32(l2))
J= *_i32(a,uint32(I)+4)
K= *_i32(a,uint32(l2)+24)
L=Fn18475(m,J,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l2)+24)=L
k=0
goto e
h:j=1
A= *_i32(a,uint32(l2)+4)
if A!=j{c=b
goto b
}
B= *_i32(a,uint32(l2))
C= *_i32(a,uint32(B)+4)
D= *_i32(a,uint32(l2)+24)
E=Fn18475(m,C,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(G))=E
k=j
goto e
}
func Fn18586(m*base.Module,l0 int32)int32{a:=m.M
var b,o,az,p,aA,N,O,aB,P,aC,c,q,aD,r,aE,Q int32
var R,aF,S,aG,d,s,aH,t,aI,T,U,aJ,V,aK,e,u int32
var aL,v,aM,W,X,aN,Y,aO,f,w,aP,x,aQ,Z,aa,aR int32
var ab,aS,g,y,aT,z,aU,ac,ad,aV,ae,aW,h,A,aX,B int32
var aY,af,ag,aZ,ah,a0,i,C,a1,D,a2,ai,aj,a3,ak,a4 int32
var j,E,a5,F,a6,al,am,a7,an,a8,k,G,a9,H,ba,ao int32
var ap,bb,aq,bc,l,I,bd,J,be,ar,as,bf,at,bg,n,K int32
var bh,L,bi,au,av,bj,aw,bk,bl,bm,ax,bn,bo,bp,bq,br int32
var ay int32
b=l0
o=9328761
b:az=int32(*_i8(a,uint32(b)))
p=Fn18778(m,az)
a=m.M
aA=int32(*_i8(a,uint32(o)))
N=Fn18778(m,aA)
a=m.M
if p!=N{P=N
goto c
}
O=1
aB=int32(*_u8(a,uint32(b)))
if aB!=0{b=b+O
o=o+O
goto b
}
P=p
c:if p-P==0{goto d
}
c=l0
q=9207618
e:aD=int32(*_i8(a,uint32(c)))
r=Fn18778(m,aD)
a=m.M
aE=int32(*_i8(a,uint32(q)))
Q=Fn18778(m,aE)
a=m.M
if r!=Q{S=Q
goto f
}
R=1
aF=int32(*_u8(a,uint32(c)))
if aF!=0{c=c+R
q=q+R
goto e
}
S=r
f:if r-S==0{goto g
}
d=l0
s=9323131
h:aH=int32(*_i8(a,uint32(d)))
t=Fn18778(m,aH)
a=m.M
aI=int32(*_i8(a,uint32(s)))
T=Fn18778(m,aI)
a=m.M
if t!=T{V=T
goto i
}
U=1
aJ=int32(*_u8(a,uint32(d)))
if aJ!=0{d=d+U
s=s+U
goto h
}
V=t
i:if t-V==0{goto j
}
e=l0
u=9364180
k:aL=int32(*_i8(a,uint32(e)))
v=Fn18778(m,aL)
a=m.M
aM=int32(*_i8(a,uint32(u)))
W=Fn18778(m,aM)
a=m.M
if v!=W{Y=W
goto l
}
X=1
aN=int32(*_u8(a,uint32(e)))
if aN!=0{e=e+X
u=u+X
goto k
}
Y=v
l:if v-Y==0{goto m
}
f=l0
w=9368472
n:aP=int32(*_i8(a,uint32(f)))
x=Fn18778(m,aP)
a=m.M
aQ=int32(*_i8(a,uint32(w)))
Z=Fn18778(m,aQ)
a=m.M
if x!=Z{ab=Z
goto o
}
aa=1
aR=int32(*_u8(a,uint32(f)))
if aR!=0{f=f+aa
w=w+aa
goto n
}
ab=x
o:if x-ab==0{goto p
}
g=l0
y=9364157
q:aT=int32(*_i8(a,uint32(g)))
z=Fn18778(m,aT)
a=m.M
aU=int32(*_i8(a,uint32(y)))
ac=Fn18778(m,aU)
a=m.M
if z!=ac{ae=ac
goto r
}
ad=1
aV=int32(*_u8(a,uint32(g)))
if aV!=0{g=g+ad
y=y+ad
goto q
}
ae=z
r:if z-ae==0{goto s
}
h=l0
A=9368451
t:aX=int32(*_i8(a,uint32(h)))
B=Fn18778(m,aX)
a=m.M
aY=int32(*_i8(a,uint32(A)))
af=Fn18778(m,aY)
a=m.M
if B!=af{ah=af
goto u
}
ag=1
aZ=int32(*_u8(a,uint32(h)))
if aZ!=0{h=h+ag
A=A+ag
goto t
}
ah=B
u:if B-ah==0{goto v
}
i=l0
C=9405206
w:a1=int32(*_i8(a,uint32(i)))
D=Fn18778(m,a1)
a=m.M
a2=int32(*_i8(a,uint32(C)))
ai=Fn18778(m,a2)
a=m.M
if D!=ai{ak=ai
goto x
}
aj=1
a3=int32(*_u8(a,uint32(i)))
if a3!=0{i=i+aj
C=C+aj
goto w
}
ak=D
x:if D-ak==0{goto y
}
j=l0
E=9276512
z:a5=int32(*_i8(a,uint32(j)))
F=Fn18778(m,a5)
a=m.M
a6=int32(*_i8(a,uint32(E)))
al=Fn18778(m,a6)
a=m.M
if F!=al{an=al
goto A
}
am=1
a7=int32(*_u8(a,uint32(j)))
if a7!=0{j=j+am
E=E+am
goto z
}
an=F
A:if F-an==0{goto B
}
k=l0
G=9276485
C:a9=int32(*_i8(a,uint32(k)))
H=Fn18778(m,a9)
a=m.M
ba=int32(*_i8(a,uint32(G)))
ao=Fn18778(m,ba)
a=m.M
if H!=ao{aq=ao
goto D
}
ap=1
bb=int32(*_u8(a,uint32(k)))
if bb!=0{k=k+ap
G=G+ap
goto C
}
aq=H
D:if H-aq==0{goto E
}
l=l0
I=9174540
F:bd=int32(*_i8(a,uint32(l)))
J=Fn18778(m,bd)
a=m.M
be=int32(*_i8(a,uint32(I)))
ar=Fn18778(m,be)
a=m.M
if J!=ar{at=ar
goto G
}
as=1
bf=int32(*_u8(a,uint32(l)))
if bf!=0{l=l+as
I=I+as
goto F
}
at=J
G:if J-at==0{goto H
}
n=l0
K=9328846
I:bh=int32(*_i8(a,uint32(n)))
L=Fn18778(m,bh)
a=m.M
bi=int32(*_i8(a,uint32(K)))
au=Fn18778(m,bi)
a=m.M
if L!=au{aw=au
goto J
}
av=1
bj=int32(*_u8(a,uint32(n)))
if bj!=0{n=n+av
K=K+av
goto I
}
aw=L
J:if L-aw==0{goto K
}
bl=Fn19060(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ax=Fn18392(m,bl)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if ax!=0{goto L
}
bo=Fn19061(m,l0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn18392(m,bo)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
ay=bq
M:return ay
d:aC= *(*int32)(unsafe.Add(a,_consts[124]))
return aC
g:aG= *(*int32)(unsafe.Add(a,_consts[125]))
return aG
j:aK= *(*int32)(unsafe.Add(a,_consts[126]))
return aK
m:aO= *(*int32)(unsafe.Add(a,_consts[127]))
return aO
p:aS= *(*int32)(unsafe.Add(a,_consts[128]))
return aS
s:aW= *(*int32)(unsafe.Add(a,_consts[129]))
return aW
v:a0= *(*int32)(unsafe.Add(a,_consts[130]))
return a0
y:a4= *(*int32)(unsafe.Add(a,_consts[131]))
return a4
B:a8= *(*int32)(unsafe.Add(a,_consts[132]))
return a8
E:bc= *(*int32)(unsafe.Add(a,_consts[133]))
return bc
H:bg= *(*int32)(unsafe.Add(a,_consts[134]))
return bg
K:bk= *(*int32)(unsafe.Add(a,_consts[135]))
return bk
a:return 0
L:ay=ax
goto M
}
func Fn18688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,a1,b,cF,cG,e,c,cH,cI,i,p,q,cJ,a2,cK,r int32
var j,a3,a4,a5,s,a6,a7,t,u,a8,a9,v,w,ba,x,y int32
var bb,z,A,bc,bd,be,bf,bg,bh,bi,bj,cL,B,bk,bl,C int32
var bm,D,E,bn,F,G,bo,H,I,bp,bq,J,f,K,L,N int32
var cM,br,cN,O,k,bs,bt,bu,P,bv,bw,Q,R,bx,by,S int32
var T,bz,U,V,bA,W,X,bB,bC,bD,bE,bF,bG,bH,bI,cO int32
var Y,bJ,bK,Z,bL,aa,ab,bM,ac,ad,bN,ae,af,bO,bP,ag int32
var cP,cQ,cR,l,ah,ai,cS,bQ,cT,aj,n,bR,bS,bT,ak,bU int32
var bV,al,am,bW,bX,an,ao,bY,ap,aq,bZ,ar,as,b0,b1,b2 int32
var b3,b4,b5,b6,b7,cU,at,b8,b9,au,ca,av,aw,cb,ax,ay int32
var cc,az,aA,cd,ce,aB,g,aC,aD,aE,cV,cf,cW,aF,o,cg int32
var ch,ci,aG,cj,ck,aH,aI,cl,cm,aJ,aK,cn,aL,aM,co,aN int32
var aO,cp,cq,cr,cs,ct,cu,cv,cw,cX,aP,cx,cy,aQ,cz,aR int32
var aS,cA,aT,aU,cB,aV,aW,cC,cD,aX,cY,cZ,cE,c0,c1,c2 int32
var aY,c3,aZ,c4,a0 int32
var d int64
h=0
a1=m.G0
b=a1+ -64
m.G0=b
*_i32(a,uint32(b)+60)=h
d=0
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
if l1==h{a0=h
goto c
}
cF=Fn18677(m,b,l1)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF==0{a0=h
goto c
}
if l3!=0{goto i
}
e=a1+ -4
j: *_i32(a,uint32(b)+32)= -1
*_i32(a,uint32(b)+40)=2
c= *_i32(a,uint32(b))
cH=int32(*_u8(a,uint32(l1)+40))
if cH&4!=0{goto k
}
if c==0{goto b
}
cR= *_i32(a,uint32(b)+4)
if cR==0{goto b
}
l=0
ah= *_i32(a,uint32(c)+4)
ai=ah-1
cS=int32(*_u8(a,uint32(c)+16))
if cS&4!=0{goto l
}
if ah==0{goto m
}
cU= *_i32(a,uint32(c))
at= *_i32(a,uint32(cU+ai<<2))
b8=0
b9=16
au=int32(uint32(at)>>(uint(b9)%32))
if au!=0{goto n
}
ca=b8
o:if au!=0{goto p
}
av=at
q:aw=int32(uint32(av)>>8)
if aw!=0{goto r
}
cb=0
s:if aw!=0{goto t
}
ax=av
u:ay=int32(uint32(ax)>>4)
if ay!=0{goto v
}
cc=0
w:if ay!=0{goto x
}
az=ax
y:aA=int32(uint32(az)>>2)
if aA!=0{goto z
}
cd=0
A:if aA!=0{goto B
}
ce=az
C:aB=ai<<5|base.B2i32(at!=b8)|ca|cb|cc|cd+base.B2i32(1<uint32(ce))
d:g= *_i32(a,uint32(b)+4)
aC=0
aD= *_i32(a,uint32(g)+4)
aE=aD-1
cV=int32(*_u8(a,uint32(g)+16))
if cV&4!=0{goto D
}
if aD==0{goto E
}
cX= *_i32(a,uint32(g))
aP= *_i32(a,uint32(cX+aE<<2))
cx=0
cy=16
aQ=int32(uint32(aP)>>(uint(cy)%32))
if aQ!=0{goto F
}
cz=cx
G:if aQ!=0{goto H
}
aR=aP
I:aS=int32(uint32(aR)>>8)
if aS!=0{goto J
}
cA=0
K:if aS!=0{goto L
}
aT=aR
M:aU=int32(uint32(aT)>>4)
if aU!=0{goto N
}
cB=0
O:if aU!=0{goto P
}
aV=aT
Q:aW=int32(uint32(aV)>>2)
if aW!=0{goto R
}
cC=0
S:if aW!=0{goto T
}
cD=aV
U:aX=aE<<5|base.B2i32(aP!=cx)|cz|cA|cB|cC+base.B2i32(1<uint32(cD))
e:cY=Fn18681(m,l0,b,l,l2,aB,aX,e,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
cE=cY
V:if cE==0{goto b
}
aZ=1
f:Fn18668(m,b)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
a0=aZ
c:m.G0=b- -64
return a0
a:return 0
i:e=l3
goto j
b:c0=int32(*_u8(a,uint32(e)))
if c0&8==0{goto W
}
Fn17928(m)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
Fn17929(m,9131210,125,8896722)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
aY=0
Fn17930(m,5,120,aY,aY)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
aZ=aY
goto f
k:if c!=0{goto X
}
Y: *_i32(a,uint32(e))=2048
goto b
Z:i=0
p= *_i32(a,uint32(c)+4)
q=p-1
cJ=int32(*_u8(a,uint32(c)+16))
if cJ&4!=0{goto aa
}
if p==0{goto ab
}
cL= *_i32(a,uint32(c))
B= *_i32(a,uint32(cL+q<<2))
bk=0
bl=16
C=int32(uint32(B)>>(uint(bl)%32))
if C!=0{goto ac
}
bm=bk
ad:if C!=0{goto ae
}
D=B
af:E=int32(uint32(D)>>8)
if E!=0{goto ag
}
bn=0
ah:if E!=0{goto ai
}
F=D
aj:G=int32(uint32(F)>>4)
if G!=0{goto ak
}
bo=0
al:if G!=0{goto am
}
H=F
an:I=int32(uint32(H)>>2)
if I!=0{goto ao
}
bp=0
ap:if I!=0{goto aq
}
bq=H
ar:J=q<<5|base.B2i32(B!=bk)|bm|bn|bo|bp+base.B2i32(1<uint32(bq))
g:f= *_i32(a,uint32(b)+4)
K=0
L= *_i32(a,uint32(f)+4)
N=L-1
cM=int32(*_u8(a,uint32(f)+16))
if cM&4!=0{goto as
}
if L==0{goto at
}
cO= *_i32(a,uint32(f))
Y= *_i32(a,uint32(cO+N<<2))
bJ=0
bK=16
Z=int32(uint32(Y)>>(uint(bK)%32))
if Z!=0{goto au
}
bL=bJ
av:if Z!=0{goto aw
}
aa=Y
ax:ab=int32(uint32(aa)>>8)
if ab!=0{goto ay
}
bM=0
az:if ab!=0{goto aA
}
ac=aa
aB:ad=int32(uint32(ac)>>4)
if ad!=0{goto aC
}
bN=0
aD:if ad!=0{goto aE
}
ae=ac
aF:af=int32(uint32(ae)>>2)
if af!=0{goto aG
}
bO=0
aH:if af!=0{goto aI
}
bP=ae
aJ:ag=N<<5|base.B2i32(Y!=bJ)|bL|bM|bN|bO+base.B2i32(1<uint32(bP))
h:cP=Fn18684(m,l0,b,i,J,ag,e,0)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cE=cP
goto V
X:cI= *_i32(a,uint32(b)+4)
if cI!=0{goto Z
}
goto Y
aa:a2= *_i32(a,uint32(c)+8)
if 0<a2{goto aK
}
bi=i
aL:if p!=0{goto aM
}
bj=0
aN:J=bj
goto g
aK:cK= *_i32(a,uint32(c))
r=cK
j=q
a3=i
a4=a2
a5=i
aO:if j!=0{goto aP
}
s= -1
aQ:a6=0
a7=16
t= *_i32(a,uint32(r))
u=int32(uint32(t)>>(uint(a7)%32))
if u!=0{goto aR
}
a8=a6
aS:a9=0
if u!=0{goto aT
}
v=t
aU:w=int32(uint32(v)>>8)
if w!=0{goto aV
}
ba=a9
aW:if w!=0{goto aX
}
x=v
aY:y=int32(uint32(x)>>4)
if y!=0{goto aZ
}
bb=0
a0:if y!=0{goto a1
}
z=x
a2:A=int32(uint32(z)>>2)
if A!=0{goto a3
}
bc=0
a4:if A!=0{goto a5
}
bd=z
a6:if j!=0{goto a7
}
be=a8|base.B2i32(t!=a9)|ba|bb|bc+base.B2i32(1<uint32(bd))
a8:bf=(s^-1)&32+a3+be
bg=1
bh=a4-bg
if bh!=0{r=r+4
j=j-bg
a3=bf
a4=bh
a5=s
goto aO
}
bi=bf
goto aL
aP:s=a5
goto aQ
aR:a8=a7
goto aS
aT:v=u
goto aU
aV:ba=8
goto aW
aX:x=w
goto aY
aZ:bb=4
goto a0
a1:z=y
goto a2
a3:bc=2
goto a4
a5:bd=A
goto a6
a7:be=a6
goto a8
aM:bj=bi
goto aN
ab:J=0
goto g
ac:bm=bl
goto ad
ae:D=C
goto af
ag:bn=8
goto ah
ai:F=E
goto aj
ak:bo=4
goto al
am:H=G
goto an
ao:bp=2
goto ap
aq:bq=I
goto ar
as:br= *_i32(a,uint32(f)+8)
if 0<br{goto a9
}
bH=K
ba:if L!=0{goto bb
}
bI=0
bc:ag=bI
goto h
a9:cN= *_i32(a,uint32(f))
O=cN
k=N
bs=K
bt=br
bu=K
bd:if k!=0{goto be
}
P= -1
bf:bv=0
bw=16
Q= *_i32(a,uint32(O))
R=int32(uint32(Q)>>(uint(bw)%32))
if R!=0{goto bg
}
bx=bv
bh:by=0
if R!=0{goto bi
}
S=Q
bj:T=int32(uint32(S)>>8)
if T!=0{goto bk
}
bz=by
bl:if T!=0{goto bm
}
U=S
bn:V=int32(uint32(U)>>4)
if V!=0{goto bo
}
bA=0
bp:if V!=0{goto bq
}
W=U
br:X=int32(uint32(W)>>2)
if X!=0{goto bs
}
bB=0
bt:if X!=0{goto bu
}
bC=W
bv:if k!=0{goto bw
}
bD=bx|base.B2i32(Q!=by)|bz|bA|bB+base.B2i32(1<uint32(bC))
bx:bE=(P^-1)&32+bs+bD
bF=1
bG=bt-bF
if bG!=0{O=O+4
k=k-bF
bs=bE
bt=bG
bu=P
goto bd
}
bH=bE
goto ba
be:P=bu
goto bf
bg:bx=bw
goto bh
bi:S=R
goto bj
bk:bz=8
goto bl
bm:U=T
goto bn
bo:bA=4
goto bp
bq:W=V
goto br
bs:bB=2
goto bt
bu:bC=X
goto bv
bw:bD=bv
goto bx
bb:bI=bH
goto bc
at:ag=0
goto h
au:bL=bK
goto av
aw:aa=Z
goto ax
ay:bM=8
goto az
aA:ac=ab
goto aB
aC:bN=4
goto aD
aE:ae=ad
goto aF
aG:bO=2
goto aH
aI:bP=af
goto aJ
l:bQ= *_i32(a,uint32(c)+8)
if 0<bQ{goto by
}
b6=l
bz:if ah!=0{goto bA
}
b7=0
bB:aB=b7
goto d
by:cT= *_i32(a,uint32(c))
aj=cT
n=ai
bR=l
bS=bQ
bT=l
bC:if n!=0{goto bD
}
ak= -1
bE:bU=0
bV=16
al= *_i32(a,uint32(aj))
am=int32(uint32(al)>>(uint(bV)%32))
if am!=0{goto bF
}
bW=bU
bG:bX=0
if am!=0{goto bH
}
an=al
bI:ao=int32(uint32(an)>>8)
if ao!=0{goto bJ
}
bY=bX
bK:if ao!=0{goto bL
}
ap=an
bM:aq=int32(uint32(ap)>>4)
if aq!=0{goto bN
}
bZ=0
bO:if aq!=0{goto bP
}
ar=ap
bQ:as=int32(uint32(ar)>>2)
if as!=0{goto bR
}
b0=0
bS:if as!=0{goto bT
}
b1=ar
bU:if n!=0{goto bV
}
b2=bW|base.B2i32(al!=bX)|bY|bZ|b0+base.B2i32(1<uint32(b1))
bW:b3=(ak^-1)&32+bR+b2
b4=1
b5=bS-b4
if b5!=0{aj=aj+4
n=n-b4
bR=b3
bS=b5
bT=ak
goto bC
}
b6=b3
goto bz
bD:ak=bT
goto bE
bF:bW=bV
goto bG
bH:an=am
goto bI
bJ:bY=8
goto bK
bL:ap=ao
goto bM
bN:bZ=4
goto bO
bP:ar=aq
goto bQ
bR:b0=2
goto bS
bT:b1=as
goto bU
bV:b2=bU
goto bW
bA:b7=b6
goto bB
m:aB=0
goto d
n:ca=b9
goto o
p:av=au
goto q
r:cb=8
goto s
t:ax=aw
goto u
v:cc=4
goto w
x:az=ay
goto y
z:cd=2
goto A
B:ce=aA
goto C
D:cf= *_i32(a,uint32(g)+8)
if 0<cf{goto bX
}
cv=aC
bY:if aD!=0{goto bZ
}
cw=0
b0:aX=cw
goto e
bX:cW= *_i32(a,uint32(g))
aF=cW
o=aE
cg=aC
ch=cf
ci=aC
b1:if o!=0{goto b2
}
aG= -1
b3:cj=0
ck=16
aH= *_i32(a,uint32(aF))
aI=int32(uint32(aH)>>(uint(ck)%32))
if aI!=0{goto b4
}
cl=cj
b5:cm=0
if aI!=0{goto b6
}
aJ=aH
b7:aK=int32(uint32(aJ)>>8)
if aK!=0{goto b8
}
cn=cm
b9:if aK!=0{goto ca
}
aL=aJ
cb:aM=int32(uint32(aL)>>4)
if aM!=0{goto cc
}
co=0
cd:if aM!=0{goto ce
}
aN=aL
cf:aO=int32(uint32(aN)>>2)
if aO!=0{goto cg
}
cp=0
ch:if aO!=0{goto ci
}
cq=aN
cj:if o!=0{goto ck
}
cr=cl|base.B2i32(aH!=cm)|cn|co|cp+base.B2i32(1<uint32(cq))
cl:cs=(aG^-1)&32+cg+cr
ct=1
cu=ch-ct
if cu!=0{aF=aF+4
o=o-ct
cg=cs
ch=cu
ci=aG
goto b1
}
cv=cs
goto bY
b2:aG=ci
goto b3
b4:cl=ck
goto b5
b6:aJ=aI
goto b7
b8:cn=8
goto b9
ca:aL=aK
goto cb
cc:co=4
goto cd
ce:aN=aM
goto cf
cg:cp=2
goto ch
ci:cq=aO
goto cj
ck:cr=cj
goto cl
bZ:cw=cv
goto b0
E:aX=0
goto e
F:cz=cy
goto G
H:aR=aQ
goto I
J:cA=8
goto K
L:aT=aS
goto M
N:cB=4
goto O
P:aV=aU
goto Q
R:cC=2
goto S
T:cD=aW
goto U
W:aZ=0
goto f
}
func Fn18913(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,n,o,f,p,q,r,s,g,t,b,u,v,w,x,h int32
var y,i,z,c,d,A,j,k,B,C,l,D,E int32
if l1|l3!=0{goto c
}
e=0
d:if e==0{goto e
}
q= *_i32(a,uint32(l0)+4)
if l4!=q{goto f
}
b= *_i32(a,uint32(l0)+12)
u=base.B2i32(b==0)
if l3!=0{goto g
}
h:v= *_i32(a,uint32(l0)+8)
if v==0{goto i
}
if l1==0{goto b
}
i= *_i32(a,uint32(l1))
if i!=0{goto j
}
c=b+(base.B2i32(l4==4)|u)
d=Fn18826(m,c,9123201,1364)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if d==0{goto k
}
*_i32(a,uint32(l2))=c
*_i32(a,uint32(l1))=d
j=c
k=d
l:if uint32(j)<uint32(b){goto m
}
if b==0{goto b
}
E= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,k,E,b)
b:return 1
c:e=l0
goto d
e:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9123201,1337,8802308)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=0
Fn17930(m,15,786690,f,f)
a=m.M
p=m.ExcPending
if p==0{return 0
}
a:return 0
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9123201,1341,8802308)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,15,129,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
g: *_i32(a,uint32(l3))=b
goto h
i:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123201,1356,8802308)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=0
Fn17930(m,15,786690,h,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
j:z= *_i32(a,uint32(l2))
j=z
k=i
goto l
k:return 0
m:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9123201,1373,8802308)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l=0
Fn17930(m,15,116,l,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return 0
}
func Fn19155(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,k,l,n,g,o,p,q,r,s,e,t,h,u,v,i int32
var w,x,y,z,b,A,B,C,D,j,E,F,d,G,H,I int32
var J,K,L,f int32
c=Fn17099(m,24338508)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{goto e
}
p=Fn19055(m,158)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(c))=p
r=Fn17060(m,l1,24363748,c+4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto f
}
h=32
g:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9132852,h,8862865)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
Fn17930(m,35,524301,i,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17094(m,c,24338508)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=0
d:if b==0{goto b
}
if l2!=0{goto h
}
i:if l4!=0{goto j
}
k:if l0==0{f=b
goto c
}
j= *_i32(a,uint32(l0))
if j!=0{goto l
}
d=Fn19435(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if d!=0{goto m
}
n: *_i32(a,uint32(l0))=d
if d==0{goto b
}
H=Fn19448(m,d,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{f=b
goto c
}
J= *_i32(a,uint32(l0))
Fn19439(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0))=0
b:Fn19147(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f=0
c:return f
a:return 0
e:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9132852,27,8862865)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=0
Fn17930(m,35,524301,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=0
goto d
o: *_i32(a,uint32(e)+4)=c
y=Fn19055(m,152)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(e))=y
b=e
goto d
f:e=Fn17099(m,24338584)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if e!=0{goto o
}
h=36
goto g
h:A=Fn19153(m,b,l2,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto b
}
goto i
j:C=Fn19152(m,b,l4,l5)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto b
}
goto k
l:E=Fn19448(m,j,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto b
}
f=b
goto c
m: *_i32(a,uint32(d)+24)=11796
goto n
}
func Fn19198(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,d,o,e,p,q,f,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,g,E,h,i,j,F,b,G,H,k,I,J int32
var K,c,L,l int32
n= *_i32(a,uint32(l0)+16)
d=Fn19065(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
switch l1-1{case 0:goto c
case 1:goto d
default:}
Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9134218,66,8785767)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=0
Fn17930(m,33,110,c,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
l=c
e:return l
a:return 0
d:if d==22{goto f
}
Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9134218,60,8785767)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
k=0
Fn17930(m,33,104,k,k)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
c:if d==22{goto g
}
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9134218,45,8785767)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
g=0
Fn17930(m,33,104,g,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 0
g:e= *_i32(a,uint32(l0)+20)
if e==0{goto h
}
*_i32(a,uint32(l0)+12)=l2
if l2==0{goto i
}
s= *_i32(a,uint32(e)+20)
t= *_i32(a,uint32(s)+16)
u=Fn19065(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=21{l=l2
goto e
}
w= *_i32(a,uint32(l0)+20)
x= *_i32(a,uint32(w)+20)
y= *_i32(a,uint32(x)+20)
Fn17052(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+20)
B= *_i32(a,uint32(A)+20)
*_i32(a,uint32(B)+20)=0
return l2
h:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9134218,32,8785767)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn17930(m,33,122,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
i:return 0
f:h=1
i= *_i32(a,uint32(l0)+20)
if i==0{b=h
goto b
}
j= *_i32(a,uint32(i)+20)
if j==0{b=h
goto b
}
F= *_i32(a,uint32(j)+20)
b=base.B2i32(F==0)
b: *_i32(a,uint32(l0)+12)=b
return b
}
func Fn19331(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,w,x,y,b,c,d,z,A,B,C,D,E,i,k,l int32
var F,G,H,I,J,K,f,L,n,o,p,q,r,s,N,t int32
var O,P,u,j,Q,R,S,g,h,T,U,v int32
var V,W int64
e=0
w=m.G0
x=m.G4
if w-x<65536{goto e
}
y=m.G0
b=y-48
m.G0=b
c= *_i32(a,uint32(l0)+12)
d=Fn18877(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if d!=0{goto f
}
v=e
g:m.G0=b+48
return v
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:A= *_i32(a,uint32(c)+16)
if A==0{goto c
}
B= *_i32(a,uint32(c)+20)
if B==0{goto c
}
C=Fn19348(m,c,d,0,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto h
}
E= *_i32(a,uint32(c)+24)
if E!=0{goto i
}
i=2
j:k= *_i32(a,uint32(c)+68)
if k!=0{goto k
}
u=i
l:j=Fn18887(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if j==0{goto c
}
R=m.T0[l2].(func(*base.Module,int32,int32,int32)int32)(m,l1,u,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
g=j
h=R
d:Fn18935(m,g)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn18878(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
v=h
goto g
c:g=0
h=e
goto d
h:g=0
h=e
goto d
i:i=3
goto j
k:l=0
*_i32(a,uint32(b)+44)=l
*_i32(a,uint32(b)+40)=l
F=Fn19353(m,k,b+44,b+40,b+36,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto b
}
H= *_i32(a,uint32(b)+44)
I= *_i32(a,uint32(H))
J= *_i32(a,uint32(b)+40)
K= *_i32(a,uint32(J))
f=b+12
if f==0{goto m
}
L= *(*int32)(unsafe.Add(a,_consts[136]))
*_i32(a,uint32(f)+16)=L
V= *(*int64)(unsafe.Add(a,_consts[137]))
*_i64(a,uint32(f)+8)=V
W= *(*int64)(unsafe.Add(a,_consts[138]))
*_i64(a,uint32(f))=W
n=1
n:if n==0{goto b
}
o=b+12
if o==0{goto o
}
*_i32(a,uint32(o))=I
p=1
p:if p==0{goto b
}
q=b+12
if q==0{goto q
}
*_i32(a,uint32(q)+8)=K
r=1
r:if r==0{goto b
}
s=b+12
N= *_i32(a,uint32(b)+36)
if s==0{goto s
}
*_i32(a,uint32(s)+12)=N
t=1
t:if t==0{goto b
}
O=Fn19349(m,b+12,d,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto u
}
b:g=0
h=e
goto d
u:u=i|128
goto l
m:n=0
goto n
o:p=0
goto p
q:r=0
goto r
s:t=0
goto t
}
func Fn19913(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,J,B,b,C,D,K,e,L,N,O,p,q,E,P,f int32
var c,Q,j,R,S,k,T,U,r,V,W,s,t,F,X,g int32
var Y,Z,u,aa,d,ab,l,ac,ad,n,ae,af,v,w int32
var G,ag,ah,ai,aj,ak,h,H,x,y,al,am,an,ao,i,I int64
var z,A int64
_=L
o=0
J=m.G0
B=16
b=J-B
m.G0=b
C=8
D=b+C
K=m.G0
e=K-B
m.G0=e
*_i64(a,uint32(e)+8)=0
G=1000000000
L=Fn37745(m,o,G,e+C)
a=m.M
ag= *_i64(a,uint32(e)+8)
ah=base.I64_div_u_s(ag,G)
if D!=0{goto k
}
l:m.G0=e+16
if l0==0{goto d
}
N=int32(*_u8(a,uint32(l0)+12))
if N&64!=0{goto d
}
O= *_i32(a,uint32(l0)+4)
switch O-23{case 0:goto m
case 1:goto n
default:}
d:am= *_i64(a,uint32(b)+8)
s=m.G0
t=s+ -64
m.G0=t
*_i64(a,uint32(t)+56)=am
F=s+ -56
an= *_i64(a,uint32(s+-8))
X=Fn17482(m,an,F)
a=m.M
if X!=0{goto o
}
g=0
p:if g==0{goto q
}
if l1==0{goto e
}
d=0
ab=m.G0
l=ab-16
m.G0=l
ac=Fn17481(m,g,l+8)
a=m.M
if ac==d{n=d
goto b
}
ao= *_i64(a,uint32(l)+8)
i=ao+base.I64_extend_i32_s(l1)*86400
if 0<i{goto r
}
z=base.I64_extend_i32_s(d)
if i==0{A=z
goto f
}
if z<int64(-9223372036854775807-1)-i{n=d
goto b
}
A=z
f:ad=Fn17482(m,i+A,g)
a=m.M
n=ad
b:m.G0=l+16
if n!=0{goto e
}
v=0
g:m.G0=t- -64
w=v
h:m.G0=b+16
return w
k: *_i64(a,uint32(D))=ah
goto l
n:al= *_i64(a,uint32(b)+8)
V=Fn17486(m,l0,al,l1,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
w=V
goto h
m:ai= *_i64(a,uint32(b)+8)
p=m.G0
q=p+ -64
m.G0=q
*_i64(a,uint32(q)+56)=ai
E=p+ -56
aj= *_i64(a,uint32(p+-8))
P=Fn17482(m,aj,E)
a=m.M
if P!=0{goto s
}
f=0
t:if f==0{r=o
goto i
}
if l1!=0{goto u
}
v:T=Fn17491(m,l0,f,23)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
r=T
i:m.G0=q- -64
w=r
goto h
s:f=E
goto t
u:c=0
Q=m.G0
j=Q-16
m.G0=j
R=Fn17481(m,f,j+8)
a=m.M
if R==c{k=c
goto c
}
ak= *_i64(a,uint32(j)+8)
h=ak+base.I64_extend_i32_s(l1)*86400
if 0<h{goto w
}
x=base.I64_extend_i32_s(c)
if h==0{y=x
goto j
}
if x<int64(-9223372036854775807-1)-h{k=c
goto c
}
y=x
j:S=Fn17482(m,h+y,f)
a=m.M
k=S
c:m.G0=j+16
if k==0{r=o
goto i
}
goto v
w:H=base.I64_extend_i32_s(c)
if H<=h^9223372036854775807{y=H
goto j
}
k=c
goto c
a:return 0
o:g=F
goto p
q:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9131619,320,8813510)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
u=0
Fn17930(m,13,173,u,u)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
v=u
goto g
e:ae=Fn17491(m,l0,g,-1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
v=ae
goto g
r:I=base.I64_extend_i32_s(d)
if I<=i^9223372036854775807{A=I
goto f
}
n=d
goto b
}
func Fn21067(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,t,b,p,d,g,h,i,k,l,u,v,w,q,x,y int32
var z,n,o,e,f,r,s,A,B,C,D,j int32
c=0
t=m.G0
b=t-16
m.G0=b
if l0==c{j=c
goto b
}
if l1==0{goto c
}
p= *_i32(a,uint32(l1))
if p==0{goto c
}
d=l1
g=p
h=c
i=c
k=c
l=c
h:u=int32(*_u8(a,uint32(g)))
switch u-100{case 0:goto i
default:n=h
o=i
e=k
f=l
case 12:goto j
}
d:r=d+20
s= *_i32(a,uint32(r))
if s!=0{d=r
g=s
h=n
i=o
k=e
l=f
goto h
}
*_i32(a,uint32(b)+12)=l0+36
if e==0{goto e
}
A=Fn18912(m,e,b+12,256)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto e
}
j=0
b:m.G0=b+16
return j
c:j=1
goto b
f:n=h
o=i
e=k
f=l
goto d
g:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9110405,q,8672587)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b))=g
Fn17930(m,57,252,9040380,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j=0
goto b
j:w=Fn37990(m,8594314,g+1)
a=m.M
if w!=0{goto f
}
if i==0{n=h
o=d
e=d
f=l
goto d
}
q=55
goto g
i:v=Fn37990(m,8908573,g+1)
a=m.M
if v!=0{goto f
}
if h==0{n=d
o=i
e=k
f=d
goto d
}
q=44
goto g
a:return 0
e: *_i32(a,uint32(b)+12)=l0+4
if f==0{goto c
}
C=Fn18912(m,f,b+12,32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto c
}
j=0
goto b
}
func Fn21810(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,J,K,L,c,k,l,d,N,O,b,P,Q,w,R,x int32
var S,y,z,T,U,h,V,W,A,n,o,X,Y,Z,aa,f int32
var ab,ac,ad,ae,af,B,ag,C,p,ah,i,D,j,q,r,E int32
var F,ai,aj,s,t,u,G,ak,al,v,am,an,H,I,ao,g int32
e=0
J=m.G0
K=m.G4
if J-K<65536{goto h
}
L=m.G0
c=L-16
m.G0=c
k=0
*_i32(a,uint32(c)+12)=k
*_i32(a,uint32(c)+8)=k
if l1&4==k{g=e
goto b
}
if l0==0{g=e
goto b
}
l=l1&3
if l==1{g=e
goto b
}
d=Fn18877(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if d==0{g=e
goto b
}
O= *_i32(a,uint32(l0)+44)
b=Fn17281(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if b==0{f=e
goto c
}
Fn17286(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
w=0
R= *_i32(a,uint32(l0)+8)
x=Fn17717(m,R,d,w,b,c+8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
y=0
z=base.B2i32(l==w)&base.B2i32(x!=y)
if l==y{h=z
goto d
}
if x==0{h=z
goto d
}
T=Fn21811(m,l0,d,0,l1&1,c+12)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
h=T
d:if l1&128!=0{goto i
}
A=h
j:n=0
if A==n{f=n
goto c
}
o=Fn18887(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if o==0{f=n
goto c
}
Y=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,o,l3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn18936(m,o)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f=Y
c:Fn18878(m,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(c)+12)
Fn18829(m,ac,9121902,546)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(c)+8)
Fn18829(m,ae,9121902,547)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if b!=0{goto k
}
e:Fn17285(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
g=f
b:m.G0=c+16
return g
h:base.Wasm_trap_unreachable()
for{}
a:return 0
i:if h==0{goto l
}
V=Fn21812(m,l0,d,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
A=base.B2i32(V!=0)
goto j
l:f=0
goto c
k:B= *_i32(a,uint32(b)+36)
if B!=0{goto m
}
ag= *_i32(a,uint32(b)+24)
C=ag-1
*_i32(a,uint32(b)+24)=C
p= *_i32(a,uint32(b)+32)
ah= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(ah+C<<2))
if uint32(p)<=uint32(i){goto f
}
D= *_i32(a,uint32(b)+12)
j=p-i
*_i32(a,uint32(b)+12)=D-j
q=1
r=(D-q)&15
if j&q==0{s=j
t=r
goto g
}
E=1
F=j-E
if r!=0{s=F
t=r-E
goto g
}
ai= *_i32(a,uint32(b)+4)
aj= *_i32(a,uint32(ai)+320)
*_i32(a,uint32(b)+4)=aj
s=F
t=15
g:if p==i+q{goto f
}
u=t
G=s
n:if u==0{goto o
}
v=u-1
p:if v!=0{goto q
}
am= *_i32(a,uint32(b)+4)
an= *_i32(a,uint32(am)+320)
*_i32(a,uint32(b)+4)=an
H=15
r:I=G-2
if I!=0{u=H
G=I
goto n
}
f: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=i
goto e
m: *_i32(a,uint32(b)+36)=B-1
goto e
o:ak= *_i32(a,uint32(b)+4)
al= *_i32(a,uint32(ak)+320)
*_i32(a,uint32(b)+4)=al
v=15
goto p
q:H=v-1
goto r
}
func Fn22082(m*base.Module,l0 int32)int32{a:=m.M
var b,o,c,p,q,d,r,s,t,e,h,u,v,i,w,j int32
var x,y,z,A,B,C,D,E,k,l,n,f,F,G,H,I int32
var J,K,L,N,g,O int32
b=Fn18827(m,116,9119998,85)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b!=0{goto c
}
d:Fn18829(m,b,9119998,87)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
e:base.MemoryCopy(m,b,l0,int32(116))
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+4)=c
*_i64(a,uint32(b)+8)=0
d=b+8
r= *_i32(a,uint32(l0)+4)
s=Fn18695(m,c,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto f
}
g:x= *_i32(a,uint32(b)+4)
Fn18694(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn20067(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+16)
B= *_i32(a,uint32(b)+20)
Fn18831(m,A,B,9119998,103)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn18829(m,b,9119998,104)
a=m.M
D=m.ExcPending
if D==0{return 0
}
a:return 0
c:c=Fn18693(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c!=0{goto e
}
goto d
h:E= *_i32(a,uint32(l0)+16)
if E==0{goto b
}
k=1
l= *_i32(a,uint32(l0)+20)
if uint32(l)<=uint32(k){goto i
}
n=l
j:f=Fn18826(m,n,9119998,132)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+16)=f
if f==0{goto k
}
g= *_i32(a,uint32(l0)+20)
if g==0{goto b
}
if g==0{goto b
}
O= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,f,O,g)
b:return b
f:e=l0+8
h= *_i32(a,uint32(e)+4)
if h!=0{goto l
}
i=0
m: *_i32(a,uint32(d)+4)=i
w= *_i32(a,uint32(e))
*_i32(a,uint32(d))=w
j=1
n:if j!=0{goto h
}
goto g
l:u=Fn17989(m,h)
a=m.M
if u!=0{v= *_i32(a,uint32(e)+4)
i=v
goto m
}
j=0
goto n
i:n=k
goto j
k:G= *_i32(a,uint32(b)+4)
Fn18694(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn20067(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+16)
K= *_i32(a,uint32(b)+20)
Fn18831(m,J,K,9119998,103)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn18829(m,b,9119998,104)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return 0
}
func Fn22149(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,u,d,v,c,e,w,f,x,g,y,h,z,i,A,j int32
var B,k,C,l,D,n,E,o,F,p,G,q,H,r,I,s int32
var J,K,t,L,N int32
if l1==0{return 0
}
b= *_i32(a,uint32(l0)+140)
u=int32(*_u8(a,uint32(b)+75))
d=u+1
*_u8(a,uint32(b)+75)=uint8(d)
v=int32(*_u8(a,uint32(b)+74))
c=8
e=v+int32(uint32(d)>>(uint(c)%32))
*_u8(a,uint32(b)+74)=uint8(e)
w=int32(*_u8(a,uint32(b)+73))
f=w+int32(uint32(e)>>(uint(c)%32))
*_u8(a,uint32(b)+73)=uint8(f)
x=int32(*_u8(a,uint32(b)+72))
g=x+int32(uint32(f)>>(uint(c)%32))
*_u8(a,uint32(b)+72)=uint8(g)
y=int32(*_u8(a,uint32(b)+71))
h=y+int32(uint32(g)>>(uint(c)%32))
*_u8(a,uint32(b)+71)=uint8(h)
z=int32(*_u8(a,uint32(b)+70))
i=z+int32(uint32(h)>>(uint(c)%32))
*_u8(a,uint32(b)+70)=uint8(i)
A=int32(*_u8(a,uint32(b)+69))
j=A+int32(uint32(i)>>(uint(c)%32))
*_u8(a,uint32(b)+69)=uint8(j)
B=int32(*_u8(a,uint32(b)+68))
k=B+int32(uint32(j)>>(uint(c)%32))
*_u8(a,uint32(b)+68)=uint8(k)
C=int32(*_u8(a,uint32(b)+67))
l=C+int32(uint32(k)>>(uint(c)%32))
*_u8(a,uint32(b)+67)=uint8(l)
D=int32(*_u8(a,uint32(b)+66))
n=D+int32(uint32(l)>>(uint(c)%32))
*_u8(a,uint32(b)+66)=uint8(n)
E=int32(*_u8(a,uint32(b)+65))
o=E+int32(uint32(n)>>(uint(c)%32))
*_u8(a,uint32(b)+65)=uint8(o)
F=int32(*_u8(a,uint32(b)+64))
p=F+int32(uint32(o)>>(uint(c)%32))
*_u8(a,uint32(b)+64)=uint8(p)
G=int32(*_u8(a,uint32(b)+63))
q=G+int32(uint32(p)>>(uint(c)%32))
*_u8(a,uint32(b)+63)=uint8(q)
H=int32(*_u8(a,uint32(b)+62))
r=H+int32(uint32(q)>>(uint(c)%32))
*_u8(a,uint32(b)+62)=uint8(r)
I=int32(*_u8(a,uint32(b)+61))
s=I+int32(uint32(r)>>(uint(c)%32))
*_u8(a,uint32(b)+61)=uint8(s)
J=int32(*_u8(a,uint32(b)+60))
K=J+int32(uint32(s)>>(uint(c)%32))
*_u8(a,uint32(b)+60)=uint8(K)
t=0
L=Fn22162(m,l0,l1,l2,l3,l4,t,t)
a=m.M
N=m.ExcPending
if N!=0{return 0
}
return L
}
func Fn22244(m*base.Module,l0 int32)int32{a:=m.M
var b,p,d,e,q,f,c,r,s,t,g,h,i,u,j,k int32
var v,l,w,n,x,y,z,A,B,C,D,E,F,G,H,I int32
var o int64
b=Fn18843(m,l0,352,9130168,644)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c:o=0
*_i64(a,uint32(b)+4)=o
*_i32(a,uint32(b)+344)=0
*_i64(a,uint32(b)+336)=o
d= *_i32(a,uint32(l0)+8)
if d!=0{goto e
}
f=0
f: *_i32(a,uint32(b)+8)=f
c= *_i32(a,uint32(l0)+336)
if c!=0{goto g
}
g=0
h: *_i32(a,uint32(b)+336)=g
h= *_i32(a,uint32(l0)+340)
if h!=0{goto i
}
j:j= *_i32(a,uint32(l0)+4)
if j!=0{goto k
}
l:l= *_i32(a,uint32(l0)+344)
if l==0{goto m
}
w= *_i32(a,uint32(l0)+348)
n=Fn18843(m,l,w,9130168,668)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+344)=n
if n!=0{return b
}
b:y= *_i32(a,uint32(b)+340)
Fn17985(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+336)
Fn17981(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+344)
Fn18829(m,C,9130168,630)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+4)
Fn18829(m,E,9130168,631)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+8)
Fn18226(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn18829(m,b,9130168,633)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto d
e:e= *_i32(a,uint32(d)+80)
*_i32(a,uint32(d)+80)=e+1
if base.B2i32(0<e)==0{goto b
}
q= *_i32(a,uint32(l0)+8)
f=q
goto f
g:r= *_i32(a,uint32(c)+16)
if r==0{goto n
}
o:t= *_i32(a,uint32(l0)+336)
g=t
goto h
n:s= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=s+1
goto o
i:i=Fn17998(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+340)=i
if i==0{goto b
}
goto j
k:k=Fn18840(m,j,9130168,665)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+4)=k
if k==0{goto b
}
goto l
m:return b
}
func Fn22570(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,t,b,u,v,w,x,y,z,A,o,B,C,D,p,E int32
var F,g,G,H,I,J,K,L,e,N,O,P,h,Q,d,i int32
var q,r,s,j,R,S,T,U,k,l,V,n,W,X,Y,Z int32
var f int32
c=0
t=m.G0
b=t-32
m.G0=b
u=int32(*_u8(a,uint32(l0)+12))
v=u|1
*_u8(a,uint32(l0)+12)=uint8(v)
w=Fn22566(m,l0,l2,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{f=c
goto c
}
y=Fn22571(m,l0,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{f=c
goto c
}
A= *_i32(a,uint32(l0)+328)
if A==0{goto g
}
h:C= *_i32(a,uint32(l0)+324)
D= *_i32(a,uint32(C))
*_i32(a,uint32(l0)+320)=0
p=l0+63
E=Fn18863(m,b+4,p,256)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto e
}
g=b+4
if D!=1143{e=c
goto d
}
G=Fn21668(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{e=c
goto d
}
I=Fn21663(m,g,-1,24517136,10)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{e=c
goto d
}
K=Fn21669(m,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e=base.B2i32(K!=0)
d:if e==0{goto e
}
N=Fn18868(m,b+4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto i
}
e:Fn18876(m,b+4)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:W= *_i32(a,uint32(l0)+328)
X= *_i32(a,uint32(l0)+324)
Y=Fn17987(m,W,X,l3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f=base.B2i32(Y!=0)
c:m.G0=b+32
return f
a:return 0
g:o=Fn17984(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+328)=o
if o==0{f=c
goto c
}
goto h
i:h=l0+320
if h==0{goto j
}
Q= *_i32(a,uint32(b+4)+12)
*_i32(a,uint32(h))=Q
j:d=b+4
i=0
q= *_i32(a,uint32(d)+4)
if q==i{goto k
}
j=q
l:R=int32(*_u8(a,uint32(d)+24))
if R&1!=0{goto m
}
U= *_i32(a,uint32(d)+8)
k=j+U
f:l=k
n:Fn18876(m,b+4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if l==0{goto b
}
n= *_i32(a,uint32(h))
if n==0{goto b
}
if n==0{goto b
}
base.MemoryCopy(m,p,l,n)
goto b
k:r= *_i32(a,uint32(d))
if r==0{k=i
goto f
}
s= *_i32(a,uint32(r)+4)
if s==0{k=i
goto f
}
j=s
goto l
m:S= *_i32(a,uint32(d)+16)
T= *_i32(a,uint32(d)+8)
l=j+S-T
goto n
}
func Fn22803(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,l,n,o,p,h,i,q,r,d,s,e,t,u,v,w int32
var x,j,k,y,z,f,A,g,B,c int32
b=0
if l1==b{c=b
goto a
}
if l2==0{c=b
goto a
}
l=Fn37990(m,l2,8547355)
a=m.M
if l==0{goto d
}
u=Fn37990(m,l2,8498039)
a=m.M
if u!=0{c=b
goto a
}
v= *_i32(a,uint32(l0)+20)
w= *_i32(a,uint32(l0)+24)
Fn18831(m,v,w,9135620,186)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i64(a,uint32(l0)+20)=0
j= *_i32(a,uint32(l1)+12)
if j==0{goto e
}
z= *_i32(a,uint32(l1)+8)
if z==0{goto c
}
f=Fn18826(m,j,9135620,194)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(l0)+20)=f
if f==0{c=b
goto a
}
g= *_i32(a,uint32(l1)+12)
if g!=0{goto f
}
g: *_i32(a,uint32(l0)+24)=g
c:c=1
a:return c
d:n= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(l0)+16)
Fn18831(m,n,o,9135620,186)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i64(a,uint32(l0)+12)=0
h= *_i32(a,uint32(l1)+12)
if h==0{goto h
}
r= *_i32(a,uint32(l1)+8)
if r==0{goto c
}
d=Fn18826(m,h,9135620,194)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l0)+12)=d
if d==0{c=b
goto a
}
e= *_i32(a,uint32(l1)+12)
if e!=0{goto i
}
j: *_i32(a,uint32(l0)+16)=e
goto c
b:return 0
h:i=Fn18826(m,1,9135620,191)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(l0)+12)=i
if i!=0{goto c
}
c=b
goto a
i:t= *_i32(a,uint32(l1)+8)
base.MemoryCopy(m,d,t,e)
goto j
e:k=Fn18826(m,1,9135620,191)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(l0)+20)=k
if k!=0{goto c
}
c=b
goto a
f:B= *_i32(a,uint32(l1)+8)
base.MemoryCopy(m,f,B,g)
goto g
}
func Fn23064(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,c,k,r,b,l,d,n,o,s,t,u,e,v,w,x int32
var y,z,f,A,h,B,i,C,g,p,D,E,F,j int32
var G int64
_=x
q=m.G0
c=q-16
m.G0=c
if l0==0{goto f
}
b= *_i32(a,uint32(l0)+20)
l=1
if l2|l3<0{f=l
goto b
}
G=int64(*_i32(a,uint32(l0)))
if G<base.I64_extend_i32_u(l3)+base.I64_extend_i32_u(l2){f=l
goto b
}
d= *_i32(a,uint32(l0)+16)
if d!=0{goto g
}
h:f=4
b: *_i32(a,uint32(b)+64)=f
Fn22921(m,b,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=f
c:if g==0{goto i
}
d:E=Fn22912(m,b,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
j=E
e:m.G0=c+16
return j
f: *_i32(a,uint32(c)+8)=9116851
*_i32(a,uint32(c)+4)=106384
*_i32(a,uint32(c))=8900726
k=21
Fn22847(m,k,9158234,c)
a=m.M
r=m.ExcPending
if r==0{j=k
goto e
}
a:return 0
j: *_i32(a,uint32(b)+64)=e
*_i32(a,uint32(d)+36)=e
if e==0{goto k
}
i=e
l:Fn22921(m,b,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=i
goto c
g:n= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(n)+8)
s= *_i32(a,uint32(o)+4)
t= *_i32(a,uint32(o))
*_i32(a,uint32(s)+4)=t
u= *_i32(a,uint32(l0)+4)
e=m.T0[l4].(func(*base.Module,int32,int32,int32,int32)int32)(m,n,u+l3,l2,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if e!=4{goto j
}
w=int32(*_u8(a,uint32(d)+151))
if w!=0{goto m
}
n:Fn22850(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
goto h
m:x=Fn22911(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto n
o: *_i32(a,uint32(b)+68)= -1
g=h
goto c
k:h=0
B= *_i32(a,uint32(b)+292)
if B==h{goto o
}
i=h
goto l
i:p=0
D=int32(*_u8(a,uint32(b)+87))
if D==p{j=p
goto e
}
goto d
goto d
}
func Fn23114(m*base.Module,l0 int32)int32{a:=m.M
var e,o,p,h,q,r,s,c,t,u,v,w,x,f,y,z int32
var A,g,B,C,i,D,b,d int32
var j,k,l,n int64
_=z
e=0
o= *(*int32)(unsafe.Add(a,_consts[139]))
if o!=0{goto e
}
C= *(*int32)(unsafe.Add(a,_consts[143]))
i=m.T0[C].(func(*base.Module,int32)int32)(m,512)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if i==0{d=e
goto b
}
b=i
d:base.MemoryFill(m,b,int32(0),int32(512))
*_i32(a,uint32(b))=l0
d=b
b:return d
e:p= *(*int32)(unsafe.Add(a,_consts[140]))
h=m.T0[p].(func(*base.Module,int32)int32)(m,512)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[141]))
if uint32(r)<=511{goto f
}
g:j= *(*int64)(unsafe.Add(a,_consts[142]))
if j<=0{goto c
}
k=base.I64_extend_i32_s(h)
l=int64(*(*uint32)(unsafe.Add(a,_consts[144])))
if j-k<=l{goto h
}
*(*int32)(unsafe.Add(a,_consts[145]))=0
c:s= *(*int32)(unsafe.Add(a,_consts[143]))
c=m.T0[s].(func(*base.Module,int32)int32)(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c==0{d=e
goto b
}
u= *(*int32)(unsafe.Add(a,_consts[146]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[144]))
f=v+x
*(*int32)(unsafe.Add(a,_consts[144]))=f
y= *(*int32)(unsafe.Add(a,_consts[147]))
if uint32(y)<uint32(f){goto i
}
j:z=28166884
A= *(*int32)(unsafe.Add(a,_consts[148]))
g=A+1
*(*int32)(unsafe.Add(a,_consts[148]))=g
B= *(*int32)(unsafe.Add(a,_consts[149]))
if uint32(g)<=uint32(B){b=c
goto d
}
*(*int32)(unsafe.Add(a,_consts[149]))=g
b=c
goto d
a:return 0
f: *(*int32)(unsafe.Add(a,_consts[141]))=512
goto g
h: *(*int32)(unsafe.Add(a,_consts[145]))=1
n= *(*int64)(unsafe.Add(a,_consts[150]))
if n==0{goto c
}
if l<n-k{goto c
}
d=e
goto b
i: *(*int32)(unsafe.Add(a,_consts[147]))=f
goto j
}
func Fn23128(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,v,w,c,b,x,y,d,h,i,j,k,l,z,A,B int32
var n,o,C,D,E,F,G,H,I,J,K,L,N,O,p,e int32
var q,r,s,t,P,Q,R,u,S,T,U,f int32
_=J
g=0
v=m.G0
w=m.G4
if v-w<65536{goto d
}
c=m.G0
b=c+ -64
m.G0=b
x= *_i32(a,uint32(l0)+12)
y=Fn14070(m,x)
a=m.M
if y!=0{goto e
}
D=int32(*_u8(a,uint32(l0)+18))
if D&8==0{f=g
goto b
}
E= *_i32(a,uint32(l0)+32)
F= *(*int32)(unsafe.Add(a,_consts[151]))
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,E,c+-4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto c
}
I= *_i32(a,uint32(b)+60)
J=Fn14070(m,I)
a=m.M
K= *_i32(a,uint32(b)+60)
L= *(*int32)(unsafe.Add(a,_consts[152]))
N=m.T0[L].(func(*base.Module,int32)int32)(m,K)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto c
}
p= *_i32(a,uint32(l0)+32)
e= *(*int32)(unsafe.Add(a,_consts[66]))
q= *(*int32)(unsafe.Add(a,_consts[67]))
if q==0{goto f
}
s=q
g:if uint32(e)<=76{goto h
}
t=0
i:P=int32(*_u16(a,uint32(t<<1)+uint32(_consts[68])))
Q= *_i32(a,uint32(s)+20)
R=Fn37851(m,P+26781896,Q)
a=m.M
*_i32(a,uint32(c+-48))=R
if p!=0{goto j
}
u=9844351
k: *_i32(a,uint32(b)+12)=u
*_i32(a,uint32(b)+8)=8903133
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=44145
Fn22847(m,4106,8633691,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c:T=int32(*_u16(a,uint32(l0)+18))
U=T&65527
*_u16(a,uint32(l0)+18)=uint16(U)
f=g
b:m.G0=b- -64
return f
d:base.Wasm_trap_unreachable()
for{}
e:d= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(l0)+20)=d
h= *_i32(a,uint32(l0)+32)
i= *(*int32)(unsafe.Add(a,_consts[67]))
if i==0{goto l
}
k=i
m:if uint32(d)<=76{goto n
}
l=0
o:z=int32(*_u16(a,uint32(l<<1)+uint32(_consts[68])))
A= *_i32(a,uint32(k)+20)
B=Fn37851(m,z+26781896,A)
a=m.M
*_i32(a,uint32(c+-16))=B
if h!=0{goto p
}
n=9844351
q: *_i32(a,uint32(b)+44)=n
*_i32(a,uint32(b)+40)=9108395
*_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=44131
o=1034
Fn22847(m,o,8633691,c+-32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f=o
goto b
l:j=28255024
*(*int32)(unsafe.Add(a,_consts[67]))=j
k=j
goto m
n:l=d
goto o
p:n=h
goto q
a:return 0
f:r=28255024
*(*int32)(unsafe.Add(a,_consts[67]))=r
s=r
goto g
h:t=e
goto i
j:u=p
goto k
}
func Fn23452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var u,v,i,b,w,j,x,c,k,y,z,l,n,e,A,o int32
var f,g,h,p,q,B,r,s,t,C int32
var d int64
u=l1
if l2!=0{goto b
}
i=0
c:b=Fn22872(m,l0,base.I64_extend_i32_u(i+52))
a=m.M
w=m.ExcPending
if w!=0{goto d
}
if b!=0{goto e
}
f:return b
b:v= *_i32(a,uint32(l2)+4)
i=v+1
goto c
d:return 0
e:d=0
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b))=d
j=0
*_i32(a,uint32(b)+48)=j
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
x=65535
*_u16(a,uint32(b)+34)=uint16(x)
*_u8(a,uint32(b))=uint8(u)
if i==j{goto a
}
c=b+52
*_i32(a,uint32(b)+8)=c
k= *_i32(a,uint32(l2)+4)
if k!=0{goto g
}
l=j
h:n=0
*_u8(a,uint32(l+c))=uint8(n)
if l3==n{goto a
}
e=int32(*_u8(a,uint32(c)))
A=int32(*_i8(a,uint32(e)+uint32(_consts[153])))
if 0<=A{goto a
}
if e==34{goto i
}
o=67108864
j: *_i32(a,uint32(b)+4)=o
if e==91{goto k
}
f=e
l:g=1
h=c
m:p=int32(*_u8(a,uint32(g+c)))
if f==p{goto n
}
r=p
s=g
o: *_u8(a,uint32(h))=uint8(r)
t=1
g=s+t
h=h+t
goto m
a: *_i32(a,uint32(b)+24)=1
goto f
g:if k!=0{goto p
}
q:z= *_i32(a,uint32(l2)+4)
l=z
goto h
p:y= *_i32(a,uint32(l2))
base.MemoryCopy(m,c,y,k)
goto q
i:o=67108992
goto j
k:f=93
goto l
r:C=0
*_u8(a,uint32(h))=uint8(C)
goto a
n:q=g+1
B=int32(*_u8(a,uint32(c+q)))
if B!=f{goto r
}
r=f
s=q
goto o
}
func Fn23952(m*base.Module,l0 int32){a:=m.M
var k,l,n,d,o,p,b,q,g,h,c,r,s,t,u,v int32
var e,i,j,w,x,y,z,A,B,f,C,D,E,F,G,H int32
var I,J,K,L,N int32
_,_=G,I
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
d= *_i32(a,uint32(l0))
o= *_i32(a,uint32(d)+16)
p= *_i32(a,uint32(d)+4)
if uint32(o)<=uint32(p){goto b
}
e:b= *_i32(a,uint32(d)+48)
q=int32(*_u16(a,uint32(b)+14))
if q!=0{goto b
}
g= *_i32(a,uint32(b)+28)
h= *_i32(a,uint32(b)+24)
*_i32(a,uint32(g)+24)=h
*_i32(a,uint32(h)+28)=g
*_i32(a,uint32(b)+24)=0
c= *_i32(a,uint32(b)+20)
r= *_i32(a,uint32(c)+44)
*_i32(a,uint32(c)+44)=r-1
s= *_i32(a,uint32(c)+56)
t= *_i32(a,uint32(b)+8)
u= *_i32(a,uint32(c)+52)
v=base.I32_rem_u_s(t,u)
e=s+v<<2
f:i= *_i32(a,uint32(e))
j=i+16
if b!=i{e=j
goto f
}
w= *_i32(a,uint32(j))
*_i32(a,uint32(e))=w
x= *_i32(a,uint32(c)+48)
*_i32(a,uint32(c)+48)=x-1
Fn23955(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(d)+4)
if uint32(A)<uint32(z){goto e
}
b:B= *_i32(a,uint32(l0)+48)
if B!=0{goto c
}
f= *_i32(a,uint32(l0)+64)
if f==0{goto c
}
C= *(*int32)(unsafe.Add(a,_consts[139]))
if C!=0{goto g
}
h:K= *(*int32)(unsafe.Add(a,_consts[154]))
m.T0[K].(func(*base.Module,int32))(m,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i64(a,uint32(l0)+60)=0
c:N=m.G0
m.G0=N+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
g:D= *(*int32)(unsafe.Add(a,_consts[146]))
E=m.T0[D].(func(*base.Module,int32)int32)(m,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=28166848
H= *(*int32)(unsafe.Add(a,_consts[144]))
*(*int32)(unsafe.Add(a,_consts[144]))=H-E
I=28166884
J= *(*int32)(unsafe.Add(a,_consts[148]))
*(*int32)(unsafe.Add(a,_consts[148]))=J-1
goto h
}
func Fn24046(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,b,p,q,c,r,e,s,h,t,i,j,u,d,v,w int32
var k,f,g,l,x,y,n,z int32
_=x
o=m.G0
b=o-32
m.G0=b
p= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(p)+160)=l4
q= *_i32(a,uint32(l0)+20)
c=Fn24013(m,q,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
e=c&255
s= *_i32(a,uint32(l4))
if s!=0{goto c
}
if c==0{goto c
}
if e==11{goto f
}
switch c-100{case 0:goto g
case 1:goto h
default:}
if c==516{d=9269090
goto a
}
j=8646069
if 28<uint32(e){d=j
goto a
}
if int32(1)<<(uint(e)%32)&21037060!=0{d=j
goto a
}
u= *_i32(a,uint32(e<<2)+uint32(_consts[155]))
d=u
a: *_i32(a,uint32(b)+24)=d
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=l1
v=Fn22877(m,8622873,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i32(a,uint32(l4))=v
f=c
d:g= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(g)+52)
if l!=0{goto i
}
e:n=0
*_i32(a,uint32(g)+44)=n
z= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(z)+160)=n
m.G0=b+32
return f
b:return 0
c:if e!=11{goto j
}
k=0
k:f=k
goto d
f: *_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
h=Fn22877(m,8609986,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l4))=h
if h!=0{goto l
}
i=7
m:f=i
goto d
l:i=0
goto m
h:d=8953956
goto a
g:d=8953370
goto a
j:k=c
goto k
i: *_i32(a,uint32(g)+52)=0
x=Fn23062(m,l)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto e
goto e
}
func Fn24392(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,s,t,u,v,c,j,f,k,l,w,h,x,n,y,g int32
var o,i,z,d,p,A,B,C,D,E,q,r,F,G,H,I int32
var e,J int32
_=H
b=0
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
m.G0=u-32
v=int32(*_u8(a,uint32(l0)+17))
if v&1!=0{e=b
goto a
}
c= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(c)+88)
if l2!=259{goto g
}
if j==0{e=b
goto a
}
g=c+36
o=b
h:i= *_i32(a,uint32(g))
z=m.G0
d=z-16
m.G0=d
if i==0{goto e
}
p=0
*_i32(a,uint32(d)+12)=p
A= *_i32(a,uint32(i))
B= *_i32(a,uint32(A)+52)
C=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,i,l1,16,d+12,p)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C!=0{goto e
}
E= *_i32(a,uint32(d)+12)
q=base.B2i32(E!=0)
i:m.G0=d+16
if q==0{goto j
}
G= *_i32(a,uint32(g))
H=Fn24316(m,G,l1,1,259,l3,l4)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
c:e=0
a:J=m.G0
m.G0=J+32
return e
f:base.Wasm_trap_unreachable()
for{}
g:if j==0{e=b
goto a
}
f=c+40
k=b
k:l= *_i32(a,uint32(f-4))
if l==0{goto d
}
w= *_i32(a,uint32(f))
if w!=0{goto d
}
h=Fn24316(m,l,l1,0,l2,l3,l4)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if h==81{goto d
}
if h!=0{e=h
goto a
}
d:n=k+1
y= *_i32(a,uint32(c)+88)
if uint32(n)<uint32(y){f=f+28
k=n
goto k
}
goto c
b:return 0
e:q=0
goto i
j:r=o+1
F= *_i32(a,uint32(c)+88)
if uint32(r)<uint32(F){g=g+28
o=r
goto h
}
goto c
goto c
}
func Fn24481(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,v,w,x,f,l,g,y,z,k,A,B,C,D,n,E int32
var o,F,p,G,H,I,c,J,q,K,L,N,r,O,P,Q int32
var h,b,R,i,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var s,ae,af,ag,e,t,d,ah,u,ai,aj,ak,al,am,an int32
j=0
v=m.G0
w=m.G4
if v-w<65536{goto j
}
x=m.G0
f=x-16
m.G0=f
l=0
*_u8(a,uint32(l2))=uint8(l)
g= *_i32(a,uint32(l0)+8)
y= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=l1
z= *_i32(a,uint32(g))
if z==l{d=j
goto b
}
k= *_i32(a,uint32(l0)+4)
if k==0{d=j
goto b
}
A= *_i32(a,uint32(k))
B= *_i32(a,uint32(A)+44)
C=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,k,l1,l2)
a=m.M
D=m.ExcPending
if D!=0{goto d
}
if C==0{d=j
goto b
}
n=1
E=int32(*_u8(a,uint32(l2)))
if E!=n{d=n
goto b
}
o=0
*_u8(a,uint32(l2))=uint8(o)
F= *_i32(a,uint32(l0)+4)
p=Fn24304(m,F,l1,g+8,o,f+12)
a=m.M
G=m.ExcPending
if G!=0{goto d
}
if p==81{goto k
}
if p!=0{goto g
}
H=Fn24482(m,l0,l1)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
if H!=0{goto g
}
c= *_i32(a,uint32(g))
J=int32(*_u8(a,uint32(c)+1624))
if J&2!=0{h=0
goto f
}
q=1
K= *_i32(a,uint32(c)+24)
L= *_i32(a,uint32(c)+1452)
if K!=L{h=q
goto f
}
N=int32(*_u8(a,uint32(c)+1623))
r=int32(*_u8(a,uint32(c)+1624))
if N|r&8!=0{goto h
}
O= *_i32(a,uint32(c)+56)
if O==0{goto h
}
P= *_i32(a,uint32(c)+1548)
Q= *_i32(a,uint32(c)+1432)
if uint32(Q)<uint32(P){h=q
goto f
}
h:h=base.B2i32(r&12==0)
f:if h!=0{goto l
}
b= *_i32(a,uint32(g))
R=int32(*_u8(a,uint32(b)+1624))
if R&2!=0{e=0
goto c
}
i=1
S= *_i32(a,uint32(b)+328)
if S!=0{e=i
goto c
}
T= *_i32(a,uint32(b)+32)
if T!=0{e=i
goto c
}
U= *_i32(a,uint32(b)+44)
if U!=0{e=i
goto c
}
V=Fn25468(m,b+72)
a=m.M
if V==0{goto a
}
W=Fn25468(m,b+104)
a=m.M
if W==0{goto a
}
X=Fn25468(m,b+136)
a=m.M
if X==0{goto a
}
Y=Fn25468(m,b+168)
a=m.M
if Y==0{goto a
}
Z=Fn25468(m,b+200)
a=m.M
if Z==0{goto a
}
aa=Fn25468(m,b+232)
a=m.M
if aa==0{goto a
}
ab=Fn25468(m,b+264)
a=m.M
if ab==0{goto a
}
ac=Fn25468(m,b+296)
a=m.M
if ac!=0{goto m
}
a:ad= *_i32(a,uint32(b)+1516)
if 0<ad{e=i
goto c
}
m:s=0
ae= *_i32(a,uint32(b)+56)
if ae==s{e=s
goto c
}
af= *_i32(a,uint32(b)+1548)
ag= *_i32(a,uint32(b)+1432)
e=base.B2i32(uint32(ag)<uint32(af))
c:t=e
n:d=base.B2i32(t!=0)
b:if l1==0{goto e
}
ah=int32(*_u8(a,uint32(l1)+1075))
if ah&64==0{goto e
}
u= *_i32(a,uint32(l1)+2064)
if u!=0{goto o
}
i:aj= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(aj)+8)
if ak<=0{goto e
}
al=int32(*_u8(a,uint32(l2)))
*_i32(a,uint32(f)+4)=al
*_i32(a,uint32(f))=d
Fn24491(m,l1,l0,9093284,f)
a=m.M
am=m.ExcPending
if am!=0{goto d
}
e:an= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(an)+4)=y
m.G0=f+16
return d
j:base.Wasm_trap_unreachable()
for{}
d:return 0
k:d=1
goto b
g:d=0
goto b
l:t=1
goto n
o:ai= *_i32(a,uint32(u)+4)
if ai<=0{goto e
}
goto i
goto i
}
func Fn24873(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,d,b,c,e,f,g,h,n,i,o,j,p,q,r,s int32
var t,u,v,w,k,x,y int32
l=m.G0
d=32
b=l-d
m.G0=b
c= *_i32(a,uint32(l2)+440)
if c&544==d{goto f
}
f=c
g:g=int32(uint32(f^-1)>>9)&1
*_i32(a,uint32(b)+16)=g*5+24602719
h=Fn24833(m,l0,l1,8635152,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
if h!=0{goto a
}
*_i32(a,uint32(l1)+136)=g
if l0==0{goto d
}
i=int32(*_u8(a,uint32(l1)+152))
if i==32{goto d
}
o=int32(*_u8(a,uint32(l0)+1075))
if o&64==0{goto b
}
j= *_i32(a,uint32(l0)+2064)
if j!=0{goto h
}
r= *(*int32)(unsafe.Add(a,_consts[156]))
if r<=0{goto b
}
i: *_i32(a,uint32(b)+4)=9178446
s= *_i32(a,uint32(i<<2)+uint32(_consts[157]))
*_i32(a,uint32(b))=s
Fn24498(m,l0,9158798,b)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
b:u=32
*_u8(a,uint32(l1)+152)=uint8(u)
j:w=int32(*_u8(a,uint32(l0)+1075))
if w&64==0{goto a
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto k
}
e:Fn24489(m,l0,8409650,0)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
a:m.G0=b+32
return h
f:e=c|512
*_i32(a,uint32(l2)+440)=e
f=e
goto g
c:return 0
d:v=32
*_u8(a,uint32(l1)+152)=uint8(v)
if l0==0{goto a
}
goto j
h:p= *_i32(a,uint32(j)+4)
if p<=0{goto b
}
q= *(*int32)(unsafe.Add(a,_consts[156]))
if 0<q{goto i
}
goto b
k:x= *_i32(a,uint32(k)+4)
if x<=0{goto a
}
goto e
goto e
}
func Fn24958(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var b,d,s,t,h,i,j,k,e,c,l,f,n,g,o,p int64
var u,q,r,v int64
*_i64(a,uint32(l0)+48)=0
*_i64(a,uint32(l0)+32)=1000000
b= *_i64(a,uint32(l0))
*_i64(a,uint32(l0)+16)=b
d= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+24)=d
*_i64(a,uint32(l0)+40)=b
s= *_i64(a,uint32(l1))
*_i64(a,uint32(l0)+56)=s
t= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+64)=t
if uint64(l2-9223372036854776)<18437520701672696842{goto a
}
if b==0{goto a
}
if 100<=uint64(l2){goto b
}
k=1
c:e=l2-k
c=base.I64_div_s(e*1000,b)
if c<2{goto a
}
if uint64(c)<=999{goto d
}
l=1000
f=base.I64_div_u_s(c,l)
n=c-f*l
g=base.I64_div_u_s(n,f)
if uint64(n)<uint64(f){goto a
}
o=b*g
if uint64(o+999)<1999{goto a
}
p=1000
u=base.I64_div_s(o,p)
q=u+b
*_i64(a,uint32(l0)+40)=q
*_i64(a,uint32(l0)+16)=q
*_i64(a,uint32(l0)+32)=g*p+1000000
if d==0{goto a
}
r=d*g
if uint64(r+999)<1999{goto a
}
v=base.I64_div_s(r,int64(1000))
*_i64(a,uint32(l0)+24)=v+d
a:return
b:h=4096
i=base.I64_div_u_s(l2,int64(100))
if uint64(h)<=uint64(i){goto e
}
j=i
f:k=j
goto c
e:j=h
goto f
d: *_i64(a,uint32(l0)+40)=e
*_i64(a,uint32(l0)+16)=e
*_i64(a,uint32(l0)+32)=c*1000
return
}
func Fn25332(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,b,f,k,g,v,l,w,c,d,h,i,x,y int32
var z,A,n,o,p,B,C,j,q,r,e,D,E int32
_=A
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
b=u-224
m.G0=b
f= *(*int32)(unsafe.Add(a,_consts[158]))
k= *(*int32)(unsafe.Add(a,_consts[159]))
if k==24609188{goto d
}
g=k
e:v= *(*int32)(unsafe.Add(a,_consts[160]))
if g!=v{goto f
}
g:if l1!=0{goto h
}
i:m.G0=b+224
return 0
c:base.Wasm_trap_unreachable()
for{}
d:g=f
goto e
f: *(*int32)(unsafe.Add(a,_consts[160]))=g
l=28167792
w=0
*(*uint8)(unsafe.Add(a,_consts[161]))=uint8(w)
if f!=0{goto j
}
r=l
k: *(*int32)(unsafe.Add(a,_consts[162]))=r-28167792
goto g
j:c=l
d=f
h=27921688
l:i= *(*int32)(unsafe.Add(a,_consts[160]))
x= *_i32(a,uint32(d)+24)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,b+16,200)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto m
}
j=c
n:q= *_i32(a,uint32(h))
if q!=0{c=j
d=q
h=h+4
goto l
}
r=j
goto k
a:return 0
m:A=base.B2i32(d==i)
if d==i{goto o
}
n=9560404
p: *_i32(a,uint32(b)+12)=n
if d==i{goto q
}
o=9560759
r: *_i32(a,uint32(b)+4)=o
if c==28167792{goto s
}
p=9718121
t: *_i32(a,uint32(b))=p
*_i32(a,uint32(b)+8)=b+16
B=Fn24725(m,c,28167992-c,8605786,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=B+c
goto n
o:n=9844351
goto p
q:o=9844351
goto r
s:p=9844351
goto t
h:e= *(*int32)(unsafe.Add(a,_consts[162]))
if uint32(e)<uint32(l1){goto u
}
if l1!=0{goto v
}
b:goto i
u:if e!=0{goto w
}
x:D=0
*_u8(a,uint32(l0+e))=uint8(D)
goto b
w:base.MemoryCopy(m,l0,int32(28167792),e)
goto x
v:E=0
*_u8(a,uint32(l0))=uint8(E)
goto b
}
func Fn25683(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ae,j,G,t,c,af,H,I,ag,k,ah,b,ai,aj,J,K int32
var p,u,g,ak,al,L,d,N,v,w,x,am,O,P,y,h int32
var z,l,Q,A,R,S,q,r,T,U,an,V,W,X,B,Y int32
var C,Z,D,E,n,e,ao,ap,aa,ab,s,F,i,aq,ar,ac int32
var o,ad,f int32
ae= *_i32(a,uint32(l0)+72)
if ae!=0{goto l
}
j=27922000
m:G= *_i32(a,uint32(l1)+48)
if G!=0{goto n
}
C= -1
Z= *_i32(a,uint32(j))
if Z==0{f=C
goto c
}
D=Z
E=j+4
o:n= *_i32(a,uint32(D))
if n==0{f=C
goto c
}
e=Fn37997(m,n)
a=m.M
if l2==0{goto a
}
if n==0{goto a
}
if uint32(l3)<=uint32(e-1){goto a
}
ao=Fn38000(m,l2,n,e)
a=m.M
if ao!=0{goto h
}
if l3==e{goto p
}
ap=int32(*_u8(a,uint32(l2+e)))
if ap!=44{goto h
}
o=l2
d:if o==0{goto q
}
*_i32(a,uint32(l1)+32)=D
f=0
c:return f
l:j=27921984
goto m
n:t=0
c=G
f:if c==0{goto r
}
af=int32(*_u8(a,uint32(c)))
if af==0{goto s
}
H=44
I=Fn37989(m,c,H)
a=m.M
ag=int32(*_u8(a,uint32(I)))
if ag==H{goto t
}
k=0
u:if k!=0{goto v
}
ah=Fn37997(m,c)
a=m.M
b=ah
w:if l2==0{goto b
}
if c==0{goto b
}
if uint32(l3)<=uint32(b-1){goto b
}
ai=Fn38000(m,l2,c,b)
a=m.M
if ai!=0{goto i
}
if l3==b{goto x
}
aj=int32(*_u8(a,uint32(l2+b)))
if aj!=44{goto i
}
d=l2
e:if d!=0{goto y
}
if k!=0{goto z
}
Y=0
A:if d==0{c=Y
goto f
}
f=t
goto c
r:return-1
s:return-1
t:k=I
goto u
v:b=k-c
goto w
b:d=0
goto e
i:J=Fn37982(m,l2,44,l3)
a=m.M
if J==0{goto b
}
K=l2+l3
p=J
B:if p==K{goto b
}
u=K-p
if uint32(l3)<uint32(u){goto b
}
if uint32(u)<=uint32(b){goto b
}
g=p+1
ak=Fn38000(m,g,c,b)
a=m.M
if ak!=0{goto j
}
if l3==g+(b-l2){goto C
}
al=int32(*_u8(a,uint32(b+g)))
if al!=44{goto j
}
d=g
goto e
x:d=l2
goto e
j:L=Fn37982(m,g,44,u-1)
a=m.M
if L!=0{p=L
goto B
}
goto b
C:d=g
goto e
y:N= *_i32(a,uint32(j))
if N==0{f= -1
goto c
}
v=N
w=j+4
D:x= *_i32(a,uint32(v))
am=Fn37997(m,x)
a=m.M
if am==b{goto E
}
F:W= *_i32(a,uint32(w))
if W!=0{v=W
w=w+4
goto D
}
X= -1
if d==0{t=X
goto f
}
f=X
goto c
G: *_i32(a,uint32(l1)+32)=v
B=0
if d==B{t=B
goto f
}
f=B
goto c
E:if b==0{goto H
}
O=int32(*_u8(a,uint32(x)))
if O==0{goto I
}
P=1
y=x+P
h=c
z=b-P
l=O
J:Q=int32(*_u8(a,uint32(h)))
if l!=Q{q=h
r=l
goto g
}
if Q==0{q=h
r=l
goto g
}
if z==0{q=h
r=l
goto g
}
A=1
R=h+A
S=int32(*_u8(a,uint32(y)))
if S!=0{y=y+A
h=R
z=z-A
l=S
goto J
}
q=R
r=0
g:T=q
U=r
K:an=int32(*_u8(a,uint32(T)))
V=U-an
L:if V==0{goto G
}
goto F
H:V=0
goto L
I:T=c
U=0
goto K
z:Y=k+1
goto A
a:o=0
goto d
h:aa=Fn37982(m,l2,44,l3)
a=m.M
if aa==0{goto a
}
ab=l2+l3
s=aa
M:if s==ab{goto a
}
F=ab-s
if uint32(l3)<uint32(F){goto a
}
if uint32(F)<=uint32(e){goto a
}
i=s+1
aq=Fn38000(m,i,n,e)
a=m.M
if aq!=0{goto k
}
if l3==i+(e-l2){goto N
}
ar=int32(*_u8(a,uint32(e+i)))
if ar!=44{goto k
}
o=i
goto d
p:o=l2
goto d
k:ac=Fn37982(m,i,44,F-1)
a=m.M
if ac!=0{s=ac
goto M
}
goto a
N:o=i
goto d
q:ad= *_i32(a,uint32(E))
if ad==0{f=C
goto c
}
D=ad
E=E+4
goto o
}
func Fn25772(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var w,c,i,e,j,k,x,f,b,y,z,l,n,A,B,g int32
var C,o,p,q,r,d,s,t,u,h,D,v int32
w= *_i32(a,uint32(l0)+96)
if w<0{return-9
}
c= *_i32(a,uint32(l1))
i= *_i32(a,uint32(l0)+52)
e= *_i32(a,uint32(l0)+64)
if i<e{j=i
}else{j=e
}
k= *_i32(a,uint32(l0)+264)
x= *_i32(a,uint32(l0)+260)
f=j-k+x*e
if uint32(c)<uint32(f){b=c
}else{b=f
}
if l2==0{g=c
}else{y= *_i32(a,uint32(l0)+100)
z= *_i32(a,uint32(l0)+68)
l=y+z&k
n= *_i32(a,uint32(l2))
if n==0{*_i32(a,uint32(l2))=l
g=c
}else{if b!=0{base.MemoryCopy(m,n,l,b)
}else{}
A= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=A+b
B= *_i32(a,uint32(l1))
g=B
}
}
*_i32(a,uint32(l1))=g-b
C= *_i32(a,uint32(l0)+264)
o=C+b
*_i32(a,uint32(l0)+264)=o
if l3!=0{*_i32(a,uint32(l3))=o
}else{}
p=1
q= *_i32(a,uint32(l0)+588)
r=p<<(uint(int32(uint32(q)>>6))%32)
d= *_i32(a,uint32(l0)+64)
if uint32(c)<uint32(f){s=3
if r==d{t=s
}else{t=1
}
if l4!=0{u=s
}else{u=t
}
return u
}
if r!=d{}else{h= *_i32(a,uint32(l0)+52)
if h<d{}else{*_i32(a,uint32(l0)+52)=h-d
D= *_i32(a,uint32(l0)+260)
*_i32(a,uint32(l0)+260)=D+1
if d!=h{v=8
}else{v=0
}
*_i32(a,uint32(l0)+588)=q&-9|v
}
}
return p
}
func Fn25889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,i,c,j,k,l,f,n,o,g,p,q,r,s,t,h int32
var u,d,e,v,w,x,y,z int32
b=l3
i=m.G0
c=i-768
m.G0=c
if l0==0{goto b
}
if l1==0{goto b
}
j=int32(*_u8(a,uint32(l1)+25))
if j==3{goto e
}
if 256<uint32(b){goto f
}
g:if b!=0{goto h
}
f=1
i:if f!=0{goto j
}
k:Fn25806(m,l0,8888895)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=c+768
return
f:Fn25808(m,l0,8825805)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
e:if 0<=b{goto l
}
m:Fn25806(m,l0,8825805)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:k=int32(*_u8(a,uint32(l1)+24))
if b<=int32(1)<<(uint(k)%32){goto g
}
goto m
a:return
c:Fn25791(m,l0,l1,4096,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+420)
Fn25824(m,l0,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn25825(m,l0,768)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+420)=s
h=Fn25825(m,l0,768)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_u16(a,uint32(l1)+20)=uint16(b)
*_i32(a,uint32(l1)+16)=h
*_u16(a,uint32(l0)+424)=uint16(b)
if b==0{goto d
}
d=b*3
e=0
v=base.B2i32(d==e)
if v==e{goto n
}
o:if d==e{goto d
}
w= *_i32(a,uint32(l0)+420)
base.MemoryCopy(m,w,c,d)
d:x= *_i32(a,uint32(l1)+200)
*_i32(a,uint32(l1)+200)=x|4096
y= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=y|8
goto b
p:g=b*3
if g==0{goto c
}
base.MemoryCopy(m,c,l2,g)
goto c
h:f=l2
goto i
j:if b!=0{goto p
}
n=int32(*_u8(a,uint32(l0)+744))
if n&1!=0{goto c
}
goto k
n:base.MemoryCopy(m,h,c,d)
goto o
}
func Fn26102(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,p,q,r,h,k,s,t,c,u,v,b,d,l,w,x int32
var n,i,o,y,z,A,e,B,C,D,E,g,f,F int32
j=0
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
if l0==0{g=j
goto a
}
if l1==0{goto e
}
h= *_i32(a,uint32(l0)+4)
if h!=0{goto f
}
g: *_i32(a,uint32(l0)+8)=1
f=0
b:F=m.G0
m.G0=F+32
return f
d:base.Wasm_trap_unreachable()
for{}
a:f=g
goto b
e: *_i32(a,uint32(l0)+8)=8
f=0
goto b
h:s=int32(*_u8(a,uint32(h)+8))
if s&2==0{goto i
}
t= *_i32(a,uint32(h)+56)
c=m.T0[t].(func(*base.Module,int32,int32)int32)(m,k,l1)
a=m.M
u=m.ExcPending
if u!=0{goto j
}
if c==0{g=j
goto a
}
v= *_i32(a,uint32(c))
if v!=0{goto k
}
b= *_i32(a,uint32(l0)+24)
d= *_i32(a,uint32(b)+8)
if d==0{goto c
}
l= *_i32(a,uint32(c)+8)
if l==d{goto c
}
w= *_i32(a,uint32(b)+12)
x= *_i32(a,uint32(b)+20)
n= *_i32(a,uint32(b)+16)
i= *_i32(a,uint32(c)+12)
if uint32(w)<uint32(x+(n+i)){goto c
}
if i!=0{goto l
}
m:o=b+24
base.MemoryCopy(m,o,c,int32(168))
*_i32(a,uint32(b)+32)=d
y= *_i32(a,uint32(b)+36)
z= *_i32(a,uint32(b)+20)
A= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+36)=y+(z+A)
e=o
n:B= *_i32(a,uint32(e)+8)
if d!=B{g=e
goto a
}
C= *_i32(a,uint32(e)+12)
*_i32(a,uint32(b)+8)=d+C
D= *_i32(a,uint32(b)+12)
E= *_i32(a,uint32(e)+12)
*_i32(a,uint32(b)+12)=D-E
g=e
goto a
f:k= *_i32(a,uint32(l0)+24)
if k!=0{goto h
}
goto g
i: *_i32(a,uint32(l0)+8)=4
f=0
goto b
j:return 0
k:f=c
goto b
c:e=c
goto n
l:base.MemoryCopy(m,d+n,l,i)
goto m
}
func Fn26219(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,b,f,w,g,x,y,I,h,i,d,z,A,B,J,j int32
var k,l,n,C,c,o,D,E,K,p,q,e,F,L,G,N int32
var H,O,r,s,t,P,u int32
v=0
*_i32(a,uint32(l0)+24)=l1
*_i32(a,uint32(l0)+20)=l3
b=(l2+31)& -32
*_i32(a,uint32(l0)+28)=b
if v<l3{goto g
}
f=v
h:w=l0+4
g=w
x=f+1
i:y=4
if l1!=0{goto j
}
k:h=l1*y
i=Fn26112(m,h)
a=m.M
if i==0{goto b
}
if h!=0{goto l
}
m:d=i
n:z=x-1
if z==0{goto o
}
*_i32(a,uint32(g))=d
if d!=0{g=g+4
x=z
goto i
}
return 1
g:f=l3
goto h
o: *_i32(a,uint32(l0))=d
A=1
if d==0{u=A
goto c
}
B=4
if l1!=0{goto p
}
q:j=l1*B
k=Fn26112(m,j)
a=m.M
if k==0{goto d
}
if j!=0{goto r
}
s:l=k
t: *_i32(a,uint32(l0)+16)=l
if l==0{u=A
goto c
}
n=0
if n<l1{goto u
}
C=n
v:c=n
w:if c==C{goto a
}
o=w
D=f+1
x:E=1
if b!=0{goto y
}
z:p=b*E
q=Fn26112(m,p)
a=m.M
if q==0{goto e
}
if p!=0{goto A
}
B:e=q
C:F=D-1
if F==0{goto D
}
L= *_i32(a,uint32(o))
*_i32(a,uint32(L+c<<2))=e
if e!=0{o=o+4
D=F
goto x
}
a:u=base.B2i32(c<l1)
c:return u
b:d=0
goto n
j:I=base.I32_div_u_s(int32(2147418101),l1)
if uint32(I)<uint32(y){goto b
}
goto k
l:base.MemoryFill(m,i,int32(0),h)
goto m
d:l=0
goto t
p:J=base.I32_div_u_s(int32(2147418101),l1)
if uint32(J)<uint32(B){goto d
}
goto q
r:base.MemoryFill(m,k,int32(0),j)
goto s
u:C=l1
goto v
D:G=c<<2
N= *_i32(a,uint32(l0))
*_i32(a,uint32(G+N))=e
if e==0{goto a
}
H=1
if b!=0{goto E
}
F:r=b*H
s=Fn26112(m,r)
a=m.M
if s==0{goto f
}
if r!=0{goto G
}
H:t=s
I:P= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(P+G))=t
if t!=0{c=c+1
goto w
}
goto a
e:e=0
goto C
y:K=base.I32_div_u_s(int32(2147418101),b)
if uint32(K)<uint32(E){goto e
}
goto z
A:base.MemoryFill(m,q,int32(0),p)
goto B
f:t=0
goto I
E:O=base.I32_div_u_s(int32(2147418101),b)
if uint32(O)<uint32(H){goto f
}
goto F
G:base.MemoryFill(m,s,int32(0),r)
goto H
}
func Fn27108(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var w,e,h,x,y,b,z,A,B,C,D,E,i,d,j,k int32
var f,F,G,l,n,H,I,o,p,q,c,g,J,K,r,s int32
var t,u,v,L int32
w=m.G0
e=w-16
m.G0=e
h= *_i32(a,uint32(l2))
if uint32(l0-h)<=uint32(l4-1){goto d
}
b=h
e:switch l4-1{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
default:i= -1
}
j:d=i
a:if l7==0{goto b
}
j=l4<<3
k=1
if int32(uint32(d)>>(uint(j-k)%32))!=k{goto b
}
f=int32(uint32(d)>>(uint(j-8)%32))&127
if l6<f{goto k
}
l=b
l:n=l3+(l6-f)<<9+l5<<3
H= *_i32(a,uint32(n)+4)
I= *_i32(a,uint32(n))
o=H
p=l
q=I
c=0
m:g=l4+p
*_i32(a,uint32(l2))=g
if uint32(l0-g)<uint32(c){goto n
}
if c!=0{goto o
}
r=o
p:if c!=0{goto q
}
s=q
r:t=r
u=s
s:v=l3+l6<<9+l5<<3
*_i32(a,uint32(v))=u
*_i32(a,uint32(v)+4)=t
L= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=L+c
m.G0=e+16
return
d:Fn26098(m,l1,7,8825927,0)
a=m.M
x=m.ExcPending
if x==0{y= *_i32(a,uint32(l2))
b=y
goto e
}
c:return
i:E= *_i32(a,uint32(b))
i=E
goto j
h:B=int32(*_u8(a,uint32(b)))
C=int32(*_u8(a,uint32(b)+1))
D=int32(*_u8(a,uint32(b)+2))
d=B|(C<<8|D<<16)
goto a
g:A=int32(*_u16(a,uint32(b)))
d=A
goto a
f:z=int32(*_u8(a,uint32(b)))
d=z
goto a
b:o=0
p=b
q=0
c=d+1
goto m
k: *_i32(a,uint32(e)+4)=f
*_i32(a,uint32(e))=l6
Fn26098(m,l1,7,9092255,e)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
G= *_i32(a,uint32(l2))
l=G
goto l
n:Fn26098(m,l1,7,8871881,0)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
K= *_i32(a,uint32(l2))
t=c
u=K
goto s
o:r=c
goto p
q:s=g
goto r
}
func Fn27505(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aA,b,k,l,L,n,N,aB,aC,aD,O,P,Q,R,S,aE int32
var aF,aG,T,U,V,W,aH,X,aI,Y,aJ,aK,o,g,Z,p int32
var q,r,e,aL,aM,aa,s,aN,ab,t,ac,aO,aP,aQ,aR,aS int32
var u,ad,ae,v,w,d,af,ag,aT,x,ah,aU,f,ai,c,aV int32
var aj,h,ak,al,am,y,z,aW,A,i,an,B,j,C,ao,ap int32
var aq,ar,as,D,aX,aY,aZ,at,a0,a1,E,a2,a3,au,a4,a5 int32
var av,a6,aw,ax,F,G,H,I,J,K,ay,az int64
aA=m.G0
b=aA-80
m.G0=b
k= *_i32(a,uint32(l2)+12)
l= *_i32(a,uint32(l2)+44)
L=l0+243744
n= *_i32(a,uint32(l2)+48)
N=L+n<<2
aB= *_i32(a,uint32(N)+uint32(_consts[163]))
aC= *_i32(a,uint32(N)+uint32(_consts[164]))
*_i32(a,uint32(b)+20)=n
aD= *_i32(a,uint32(l0)+uint32(_consts[165]))
O= *_i32(a,uint32(aD)+36)
*_i32(a,uint32(b)+8)=aC<<(uint(O)%32)
P=aB<<(uint(O)%32)
Q= *_i32(a,uint32(l0)+uint32(_consts[166]))
if P<Q{goto c
}
R=Q
d: *_i32(a,uint32(b)+12)=R
S=L+l<<2
aE= *_i32(a,uint32(S)+uint32(_consts[167]))
aF= *_i32(a,uint32(S)+uint32(_consts[168]))
*_i32(a,uint32(b)+16)=l
aG= *_i32(a,uint32(l0)+uint32(_consts[165]))
T= *_i32(a,uint32(aG)+36)
*_i32(a,uint32(b))=aF<<(uint(T)%32)
U=aE<<(uint(T)%32)
V= *_i32(a,uint32(l0)+uint32(_consts[169]))
if U<V{goto e
}
W=V
f: *_i32(a,uint32(b)+4)=W
aH=int32(*_u8(a,uint32(l0)+uint32(_consts[170])))
X=1
aI=aH^X
*_u8(a,uint32(b)+72)=uint8(aI)
Y=l1+224
aJ= *_i32(a,uint32(l0)+uint32(_consts[165]))
aK=int32(*_u8(a,uint32(aJ)+77))
if aK!=0{goto g
}
o=3
h:g=0
if g<o{goto i
}
Z=g
j:p=g
q=Z
r=g
k:if q!=0{goto l
}
aa= *_i32(a,uint32(l2)+16)
s= *_i32(a,uint32(k))
*_i32(a,uint32(l2)+4)=aa+s
aN= *_i32(a,uint32(l2)+52)
if aN==0{goto m
}
t=s
n:ac= *_i32(a,uint32(l2)+24)
if uint32(ac)<=uint32(t){goto o
}
u=t
ad=aa
ae=ac
p:v=b+24
*_i32(a,uint32(v)+8)=ae-u
*_i32(a,uint32(v)+4)=u+ad
w=0
*_i32(a,uint32(v))=w
d=b+40
*_i64(a,uint32(d)+24)=4294410240
*_i64(a,uint32(d)+16)=0
*_i32(a,uint32(d)+8)=w
af=62025
ag=Fn38022(m,af)
a=m.M
*_i32(a,uint32(d)+4)=af
*_i32(a,uint32(d))=ag
if ag==w{goto q
}
r:Fn27506(m,l0,l1,b,b+24,l,n)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
x=b+24
ah=0
aU=m.G0
f=aU-16
m.G0=f
ai= -1
c=b+40
aV= *_i32(a,uint32(c)+28)
if aV==ah{goto s
}
as=ah
t:D=as
u:if D==0{E=ai
goto b
}
aX= *_i32(a,uint32(f)+12)
aY= *_i32(a,uint32(x)+8)
if uint32(aY)<uint32(aX){E=ai
goto b
}
aZ=Fn27473(m,c)
a=m.M
at= *_i32(a,uint32(f)+12)
if at!=0{goto v
}
w:a1= *_i32(a,uint32(f)+12)
*_i32(a,uint32(x))=a1
E=aZ
b:Fn733(m,c)
a=m.M
m.G0=f+16
if E<0{goto x
}
y:au= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l2)+8)=au
a4= *_i32(a,uint32(l2)+52)
if a4==0{goto z
}
A:m.G0=b+80
return
c:R=P
goto d
e:W=U
goto f
g:o=X
goto h
i:Z=o
goto j
l:e=Y+r
aL=3
*_u16(a,uint32(e)+uint32(_consts[171]))=uint16(aL)
*_i32(a,uint32(e)+uint32(_consts[172]))= -458749
aM=15
*_u16(a,uint32(e)+uint32(_consts[173]))=uint16(aM)
*_i32(a,uint32(e)+uint32(_consts[174]))=1048569
av=1125869843120106
*_i64(a,uint32(e)+uint32(_consts[175]))=av
*_i64(a,uint32(e)+uint32(_consts[176]))=av
*_i64(a,uint32(Y+p)+uint32(_consts[177]))=137438953440
p=p+12
q=q-1
r=r+32
goto k
m:ab=s+4
*_i32(a,uint32(k))=ab
t=ab
goto n
o:aO= *_i32(a,uint32(l1)+uint32(_consts[178]))
Fn26098(m,aO,1,8597259,0)
a=m.M
aP=m.ExcPending
if aP==0{aQ= *_i32(a,uint32(l2)+24)
aR= *_i32(a,uint32(l2)+16)
aS= *_i32(a,uint32(k))
u=aS
ad=aR
ae=aQ
goto p
}
a:return
q: *_i32(a,uint32(d)+28)= -1
*_i32(a,uint32(d)+4)=0
goto r
s:a6= *_i64(a,uint32(c)+16)
aj= *_i32(a,uint32(c))
h=int32(*_i16(a,uint32(c)+26))
ak=(h+17)>>3
al=0
if al<ak{goto B
}
am=al
C:y= *_i32(a,uint32(c)+8)
z=am+y
aW= *_i32(a,uint32(c)+4)
if uint32(aW)<uint32(z){goto D
}
i=aj
E:if-9<=h{goto F
}
ar=y
G: *_i32(a,uint32(f+12))=ar
as=i
goto t
B:am=ak
goto C
D:A=Fn38025(m,aj,z)
a=m.M
if A!=0{*_i32(a,uint32(c)+4)=z
*_i32(a,uint32(c))=A
i=A
goto E
}
*_i32(a,uint32(c)+28)= -1
D=0
goto u
F:aw= -1
ax=base.I64_extend_i32_u(h+16)
B=h+18
C=y
G=(a6+16383)&-32768|16384
I=ax
K=aw<<(uint(ax)%64)^aw
an=B
j=C
F=G
H=I
J=K
H:ay=int64(uint64(F)>>(uint(H)%64))
*_u8(a,uint32(j+i))=uint8(ay)
if ay&256!=0{goto I
}
J:az=8
ao=j+1
ap=8
aq=an-ap
if ap<aq{B=aq
C=ao
G=F&J
I=H-az
K=int64(uint64(J)>>(uint(az)%64))
an=B
j=C
F=G
H=I
J=K
goto H
}
ar=ao
goto G
I:Fn27471(m,i,j-1)
a=m.M
goto J
v:a0= *_i32(a,uint32(x)+4)
base.MemoryCopy(m,a0,D,at)
goto w
x:a2= *_i32(a,uint32(l1)+uint32(_consts[178]))
Fn26098(m,a2,1,8597259,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto y
z:a5= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(a5))=au-1
goto A
}
func Fn27525(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var aj,bo,ak,al,bp,b,am,bq,br,bs,bt,r,j,J,k,s int32
var bu,t,bv,an,ao,bw,K,ap,u,aq,ar,bx,l,e,v,as int32
var at,L,au,av,w,aw,n,ax,ay,az,o,by,bz,bA,bB,bC int32
var bD,bE,bF,bG,bH,N,aA,aB,bI,aC,bJ,aD,aE,O,bK,P int32
var Q,aF,aG,x,R,y,aH,aI,bL,bM,bN,bO,bP,bQ,z,A int32
var S,B,T,bR,U,bS,aJ,aK,bT,V,aL,C,aM,aN,bU,f int32
var c,h,aO,aP,W,aQ,aR,aS,D,aT,p,aU,aV,aW,aX,X int32
var bV,aY,bW,bX,aZ,bY,bZ,b0,b1,b2,b3,a0,b4,b5,a1,a2 int32
var Y,a3,a4,Z,a5,a6,aa,ab,ac,b6,b7,b8,b9,E,F,ad int32
var G,ae,ca,af,cb,a7,a8,cc,ag,a9,H,ba,bb,cd,g,d int32
var i,bc,bd,ah,be,bf,bg,I,bh,q,bi,bj,bk,bl,ai,ce int32
var bm,cf,cg,bn,ch,ci,cj,ck int32
aj=0
bo=int32(*_u8(a,uint32(l3)+1))
if bo==aj{goto a
}
ak= *_i32(a,uint32(l1)+4)
al= *_i32(a,uint32(l1))
bp= *_i32(a,uint32(l1)+4048)
b= *_i32(a,uint32(bp))
am=int32(*_u8(a,uint32(l3)+168))
if l6!=0{goto l
}
if am&255!=0{goto a
}
if l5==0{goto b
}
bq=int32(*_u8(a,uint32(l3)))
if bq==0{goto c
}
br=int32(*_u8(a,uint32(l3)+1))
if br==0{goto c
}
bs= *_i32(a,uint32(l0)+uint32(_consts[179]))
bt= *_i32(a,uint32(bs)+108)
if bt!=0{goto m
}
r=1
n:j=l0+244212
J=int32(*_u8(a,uint32(l1)+4053))
k= *_i32(a,uint32(l1)+4)
s= *_i32(a,uint32(l1))
bu= *_i32(a,uint32(l0)+uint32(_consts[180]))
t= *_i32(a,uint32(bu)+80)
bv=int32(*_u8(a,uint32(l1)+4052))
if bv==1{goto o
}
u=255
if J&1==0{as=u
at=u
goto p
}
aq=u
ar=u
q:bx=Fn27183(m,j,t,s,k-r)
a=m.M
l=aq
e=ar
v=bx
r:if e!=255{goto s
}
as=l
at=v
p:L=as
au=255
av=at
t:w=L
aw=au
n=av
ax=L
u:if w==255{goto v
}
if n==255{o=w
goto d
}
if aw==ax{goto w
}
az=n
x:o=az
d:by=int32(*_u8(a,uint32(b)))
Fn27537(m,j,t,by,s,k,o)
a=m.M
bz= *_i32(a,uint32(l0)+uint32(_consts[181]))
bA=int32(*_u8(a,uint32(b)))
Fn27537(m,j,bz,bA,s,k,o)
a=m.M
bB=int32(*_u16(a,uint32(b)+155))
bC=bB&65528|o&7
*_u16(a,uint32(b)+155)=uint16(bC)
y:bD=int32(*_u8(a,uint32(l3)+3))
if bD!=0{bE=int32(*_u16(a,uint32(b)+155))
bF=bE&65527
*_u16(a,uint32(b)+155)=uint16(bF)
return
}
a:return
b:bG=int32(*_u8(a,uint32(l3)+3))
if bG!=0{goto z
}
b6=int32(*_u8(a,uint32(l3)))
if b6==0{goto e
}
b7=int32(*_u8(a,uint32(l3)+1))
if b7==0{goto e
}
b8= *_i32(a,uint32(l0)+uint32(_consts[179]))
b9= *_i32(a,uint32(b8)+108)
if b9!=0{goto A
}
E=1
B:F=l0+244212
ad=int32(*_u8(a,uint32(l1)+4053))
G= *_i32(a,uint32(l1)+4)
ae= *_i32(a,uint32(l1))
ca= *_i32(a,uint32(l0)+uint32(_consts[180]))
af= *_i32(a,uint32(ca)+80)
cb=int32(*_u8(a,uint32(l1)+4052))
if cb==1{goto C
}
H=255
if ad&1==0{bc=H
bd=H
goto D
}
ba=H
bb=H
E:cd=Fn27183(m,F,af,ae,G-E)
a=m.M
g=ba
d=bb
i=cd
F:if d!=255{goto G
}
bc=g
bd=i
D:ah=bc
be=255
bf=bd
bg=0
H:I=ah
bh=be
q=bf
bi=bg
bj=ah
I:if I==255{goto J
}
if q==255{ai=I
goto f
}
if bh==bj{goto K
}
bl=q
L:ai=bl
f:ce=int32(*_u16(a,uint32(b)+155))
bm=7
cf= *_i32(a,uint32(l3)+164)
cg=Fn27490(m,ce&bm,ai,cf+1)
a=m.M
bn=18
Fn27491(m,l2,cg,l4+bi*bn+bn,8)
a=m.M
ch= *_i32(a,uint32(l0)+uint32(_consts[180]))
ci= *_i32(a,uint32(ch)+80)
cj=int32(*_u8(a,uint32(b)))
ck=int32(*_u16(a,uint32(b)+155))
Fn27537(m,F,ci,cj,ae,G,ck&bm)
a=m.M
e:goto a
l:if am&255==0{goto a
}
goto b
c:goto y
m:r=2
goto n
s:if l!=e{goto g
}
if e!=v{goto g
}
w=l
aw=e
n=e
ax=e
goto u
o:an=s-r
ao=255
if J&1!=0{goto M
}
K=ao
N:ap=Fn27183(m,j,t,an,k)
a=m.M
if J&1!=0{aq=ap
ar=K
goto q
}
l=ap
e=K
v=ao
goto r
M:bw=Fn27183(m,j,t,an,k-r)
a=m.M
K=bw
goto N
g:L=l
au=e
av=v
goto t
v:if n!=255{goto O
}
ay=0
P:o=ay
goto d
O:ay=n
goto P
w:az=w
goto x
z:bH=int32(*_u16(a,uint32(b)+155))
N=int32(uint32(bH)>>3)&1
aA= *_i32(a,uint32(l1)+4056)
aB= *_i32(a,uint32(l1)+4060)
if aB!=0{goto Q
}
aC=aj
R:if aA!=0{goto S
}
aD=0
T:aE=6
O=l4+aD*aE+aC*aE
Fn27472(m,l2+16,N,O,2)
a=m.M
bK=int32(*_u8(a,uint32(l2)+48))
if bK!=0{goto U
}
V:if N==0{goto W
}
b2= *_i32(a,uint32(l0)+uint32(_consts[180]))
b3= *_i32(a,uint32(b2)+80)
a0=int32(*_u8(a,uint32(b)))
b4=int32(*_u16(a,uint32(b)+155))
b5= *_i32(a,uint32(l0)+uint32(_consts[169]))
a1=b5-al
a2=int32(*_u8(a,uint32(a0)+uint32(_consts[182])))
if a1<a2{goto X
}
Y=a2
Y:a3=0
if a3<Y{goto Z
}
a4=a3
aa:Z= *_i32(a,uint32(l0)+uint32(_consts[166]))
a5=Z-ak
a6=int32(*_u8(a,uint32(a0)+uint32(_consts[183])))
if a5<a6{goto ab
}
aa=a6
ac:ab=b3+al*Z+ak
ac=a4
ad:if ac!=0{goto ae
}
return
Q:bI=int32(*_u16(a,uint32(aB)+155))
aC=int32(uint32(bI)>>3)&1
goto R
S:bJ=int32(*_u16(a,uint32(aA)+155))
aD=int32(uint32(bJ)>>3)&1
goto T
U:P=4
Q=O+P
aF=int32(*_u16(a,uint32(Q)))
aG=int32(uint32(aF)>>(uint(P)%32))+P
x=O
R=0
af:y=int32(*_u16(a,uint32(x)))
if R<base.I32_extend8_s(N){goto ag
}
aH=y-int32(uint32(y)>>(uint(aG)%32))
ah: *_u16(a,uint32(x))=uint16(aH)
aI=R+1
if 1!=aI{x=x+2
R=aI
goto af
}
bL=int32(*_u16(a,uint32(Q)))
bM=bL+base.B2i32(uint32(aF)<32)
*_u16(a,uint32(Q))=uint16(bM)
goto V
ag:aH=y+(32768-y)>>(uint(aG)%32)
goto ah
W:bN=int32(*_u8(a,uint32(l3)))
if bN==0{goto h
}
bO=int32(*_u8(a,uint32(l3)+1))
if bO==0{goto h
}
bP= *_i32(a,uint32(l0)+uint32(_consts[179]))
bQ= *_i32(a,uint32(bP)+108)
if bQ!=0{goto ai
}
z=1
aj:A=l0+244212
S=int32(*_u8(a,uint32(l1)+4053))
B= *_i32(a,uint32(l1)+4)
T= *_i32(a,uint32(l1))
bR= *_i32(a,uint32(l0)+uint32(_consts[180]))
U= *_i32(a,uint32(bR)+80)
bS=int32(*_u8(a,uint32(l1)+4052))
if bS==1{goto ak
}
C=255
if S&1==0{aO=C
aP=C
goto al
}
aM=C
aN=C
am:bU=Fn27183(m,A,U,T,B-z)
a=m.M
f=aM
c=aN
h=bU
an:if c!=255{goto ao
}
aO=f
aP=h
al:W=aO
aQ=255
aR=aP
aS=0
ap:D=W
aT=aQ
p=aR
aU=aS
aV=W
aq:if D==255{goto ar
}
if p==255{X=D
goto i
}
if aT==aV{goto as
}
aX=p
at:X=aX
i:bV=int32(*_u16(a,uint32(b)+155))
aY=7
bW= *_i32(a,uint32(l3)+164)
bX=Fn27490(m,bV&aY,X,bW+1)
a=m.M
aZ=18
Fn27491(m,l2,bX,l4+aU*aZ+aZ,8)
a=m.M
bY= *_i32(a,uint32(l0)+uint32(_consts[180]))
bZ= *_i32(a,uint32(bY)+80)
b0=int32(*_u8(a,uint32(b)))
b1=int32(*_u16(a,uint32(b)+155))
Fn27537(m,A,bZ,b0,T,B,b1&aY)
a=m.M
h:return
ai:z=2
goto aj
ao:if f!=c{goto j
}
if c!=h{goto j
}
D=f
aT=c
p=c
aU=2
aV=c
goto aq
ak:aJ=T-z
aK=255
if S&1!=0{goto au
}
V=aK
av:aL=Fn27183(m,A,U,aJ,B)
a=m.M
if S&1!=0{aM=aL
aN=V
goto am
}
f=aL
c=V
h=aK
goto an
au:bT=Fn27183(m,A,U,aJ,B-z)
a=m.M
V=bT
goto av
j:W=f
aQ=c
aR=h
aS=base.B2i32(c==h)|base.B2i32(f==h)|base.B2i32(f==c)
goto ap
ar:if p!=255{goto aw
}
aW=0
ax:X=aW
goto i
aw:aW=p
goto ax
as:aX=D
goto at
X:Y=a1
goto Y
Z:a4=Y
goto aa
ab:aa=a5
goto ac
ae:if aa!=0{goto ay
}
az:ab=ab+Z
ac=ac-1
goto ad
ay:base.MemoryFill(m,ab,b4&7,aa)
goto az
A:E=2
goto B
G:if g!=d{goto k
}
if d!=i{goto k
}
I=g
bh=d
q=d
bi=2
bj=d
goto I
C:a7=ae-E
a8=255
if ad&1!=0{goto aA
}
ag=a8
aB:a9=Fn27183(m,F,af,a7,G)
a=m.M
if ad&1!=0{ba=a9
bb=ag
goto E
}
g=a9
d=ag
i=a8
goto F
aA:cc=Fn27183(m,F,af,a7,G-E)
a=m.M
ag=cc
goto aB
k:ah=g
be=d
bf=i
bg=base.B2i32(d==i)|base.B2i32(g==i)|base.B2i32(g==d)
goto H
J:if q!=255{goto aC
}
bk=0
aD:ai=bk
goto f
aC:bk=q
goto aD
K:bl=I
goto L
}
func Fn27532(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var U,V,W,l,n,X,o,p,q,r,Y,s,t,Z,aa,ab int32
var ac,u,v,w,x,y,z,A,b,B,C,D,E,f,c,g int32
var d,h,e,ad,ae,af,F,G,ag,ah,H,I,J,K,L,N int32
var O,P,Q,R,S,T,i,j,k,ai,aj int32
U=m.G0
V=m.G4
if U-V<65536{goto c
}
W=m.G0
m.G0=W-32
l=int32(*_u8(a,uint32(l6)+uint32(_consts[184])))
n= *_i32(a,uint32(l3)+4092)
if n<0{goto d
}
o=l
e:p=o>>2
q=int32(*_u8(a,uint32(l6)+uint32(_consts[185])))
r= *_i32(a,uint32(l3)+4084)
if r<0{goto f
}
s=q
g:t=s>>2
if p<=l8{goto a
}
if t<=l9{goto a
}
if l5==0{goto h
}
i:Fn29109(m,l1,l2,l0,l8,l9,l5,l7,l10)
a=m.M
a:aj=m.G0
m.G0=aj+32
return
c:base.Wasm_trap_unreachable()
for{}
d:X= *_i32(a,uint32(l3+l5*1336+24))
o=n>>(uint(X+3)%32)+l
goto e
f:Y= *_i32(a,uint32(l3+l5*1336+20))
s=r>>(uint(Y+3)%32)+q
goto g
j:u=l10<<2
v= *_i32(a,uint32(u)+uint32(_consts[186]))
w=t-l9
if v<w{goto k
}
x=w
l:y= *_i32(a,uint32(u)+uint32(_consts[187]))
z=p-l8
if y<z{goto m
}
A=z
n:b=int32(*_u8(a,uint32(l10)+uint32(_consts[188])))
B=b<<2
C= *_i32(a,uint32(B)+uint32(_consts[187]))
D= *_i32(a,uint32(B)+uint32(_consts[186]))
E=l7
f=0
o:if A<=f{goto a
}
c=l8+f
g=0
d=E
p:if x<=g{goto q
}
h=0
e=g+l9
ad=m.G0
ae=m.G4
if ad-ae<65536{goto r
}
af=m.G0
m.G0=af-32
F=Fn27533(m,l3,l6,h)
a=m.M
G=Fn27534(m,l3,l6,h)
a=m.M
if F<=c{goto b
}
if G<=e{goto b
}
ag=Fn27536(m,l6,c,e)
a=m.M
ah=int32(*_u8(a,uint32(ag+l4+134)))
if b!=ah{goto s
}
Fn29109(m,l1,l2,l0,c,e,h,d,b)
a=m.M
b:ai=m.G0
m.G0=ai+32
g=g+D
d=d+C*D
goto p
h:Z=int32(*_u8(a,uint32(l6)+uint32(_consts[189])))
aa=int32(*_u8(a,uint32(l6)+uint32(_consts[190])))
ab=int32(*_u8(a,uint32(l6)+uint32(_consts[191])))
ac=int32(*_u8(a,uint32(int32(int64(l8>>(uint(Z)%32)<<(uint(aa)%32))+int64(l9>>(uint(ab)%32)))+l4+134)))
if l10!=ac{goto j
}
goto i
k:x=v
goto l
m:A=y
goto n
q:E=d
f=f+C
goto o
r:base.Wasm_trap_unreachable()
for{}
s:H=b<<2
I= *_i32(a,uint32(H)+uint32(_consts[186]))
J=G-e
if I<J{goto t
}
K=J
u:L= *_i32(a,uint32(H)+uint32(_consts[187]))
N=F-c
if L<N{goto v
}
O=N
w:P=int32(*_u8(a,uint32(b)+uint32(_consts[188])))
Q=P<<2
R= *_i32(a,uint32(Q)+uint32(_consts[187]))
S= *_i32(a,uint32(Q)+uint32(_consts[186]))
T=d
i=h
x:if O<=i{goto b
}
j=0
k=T
y:if K<=j{goto z
}
Fn27532(m,l0,l1,l2,l3,l4,0,l6,k,c+i,j+e,P)
a=m.M
j=j+S
k=k+R*S
goto y
t:K=I
goto u
v:O=L
goto w
z:T=k
i=i+R
goto x
}
func Fn28523(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r float32
var s,t,u,v,w,x float32
var y,z,A,B,C,D,E int32
b=float32(0)
c= *_f32(a,uint32(l0))
y=l2<<4
d= *_f32(a,uint32(l0+y))
e=base.F32_add(c,d)
z=l2<<3
f= *_f32(a,uint32(l0+z))
A=l2*24
g= *_f32(a,uint32(l0+A))
h=base.F32_add(f,g)
i=base.F32_add(e,h)
B=l2<<2
j= *_f32(a,uint32(l0+B))
C=l2*20
k= *_f32(a,uint32(l0+C))
l=base.F32_add(j,k)
D=l2*12
n= *_f32(a,uint32(l0+D))
E=l2*28
o= *_f32(a,uint32(l0+E))
p=base.F32_add(n,o)
q=base.F32_add(l,p)
*_f32(a,uint32(l1))=base.F32_add(i,q)
r=base.F32_sub(c,d)
s=base.F32_sub(j,k)
t=base.F32_sub(n,o)
u=float32(0.707107)
v=base.F32_mul(base.F32_sub(s,t),u)
*_f32(a,uint32(l1+B))=base.F32_add(r,v)
*_f32(a,uint32(l1+z))=base.F32_sub(e,h)
*_f32(a,uint32(l1+D))=base.F32_sub(r,v)
*_f32(a,uint32(l1+y))=base.F32_sub(i,q)
w=base.F32_sub(f,g)
x=base.F32_mul(base.F32_add(s,t),u)
*_f32(a,uint32(l1+C))=base.F32_sub(base.F32_sub(b,w),x)
*_f32(a,uint32(l1+A))=base.F32_add(base.F32_sub(p,l),b)
*_f32(a,uint32(l1+E))=base.F32_sub(w,x)
return
}
func Fn29153(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,A,c,k,l,n,o,p,q,B,e,C,D,r,b,f int32
var g,s,E,h,t,F,u,G,H,v,w,i,x,y,I,j int32
var J,z int32
var K int64
d=0
A=m.G0
c=A-16
m.G0=c
k=l0+224
l= -1
n=d
o=d
p=d
q=d
d:if l!=1{goto e
}
b=o
f=p
g=q
s=n
f:if s!=0{goto g
}
*_i32(a,uint32(l0)+220)=1
h:E=int32(*_u8(a,uint32(b)+uint32(_consts[192])))
if E!=0{goto a
}
h= *_i32(a,uint32(b)+uint32(_consts[193]))
if h==g{goto a
}
*_i32(a,uint32(b)+uint32(_consts[193]))=h+1
t= *_i32(a,uint32(f))
F= *_i32(a,uint32(b)+uint32(_consts[194]))
u=int32(*_u16(a,uint32(b+h<<4)+uint32(_consts[195])))
*_i32(a,uint32(t)+uint32(_consts[196]))=F+u*23792+32
Fn27505(m,b,t,l1+u*60)
a=m.M
G=m.ExcPending
if G!=0{goto i
}
goto h
j: *_i32(a,uint32(l0)+220)=0
m.G0=c+16
return z
b:goto j
e:B= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(B)+uint32(_consts[178]))=l0+12
e= *_i32(a,uint32(l0))
C= *_i32(a,uint32(e)+uint32(_consts[197]))
D= *_i32(a,uint32(e)+uint32(_consts[198]))
r=c+12
if r!=0{*_i32(a,uint32(k)+4)=1
*_i32(a,uint32(k))=r
b=e
f=l0+4
g=D*C
s=0
goto f
}
base.Wasm_trap_unreachable()
for{}
g:z=0
goto b
a:z=1
goto b
i:H=int32(m.ExcTag)
K=int64(m.ExcVals[0])
m.ExcPending=0
if H==0{goto k
}
m.ExcPending=1
l:return 0
k:v=int32(K)
m.G0=c
w= *_i32(a,uint32(v+4))
i= *_i32(a,uint32(v))
x=c+12
y= *_i32(a,uint32(i)+4)
if y==0{goto c
}
if x==0{goto c
}
I= *_i32(a,uint32(i))
if I==x{goto m
}
j=0
n:if j==0{goto o
}
l=j
n=w
o=b
p=f
q=g
goto d
c:base.Wasm_trap_unreachable()
for{}
m:j=y
goto n
o:Fn14365(m,i,w)
a=m.M
J=m.ExcPending
if J!=0{goto l
}
base.Wasm_trap_unreachable()
for{}
}
func Fn29222(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,r,g,b,s,t,h,u,v,i,w,x,y,z,d,j int32
var k,l,n,o,p,A,B,C,D int32
var e,q,c,E,F,G,H int64
f=0
r=m.G0
g=16
b=r-g
m.G0=b
s= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0))
h=s+t
*_i32(a,uint32(l1))=h
u= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(l0)+4)
i=u+v
*_i32(a,uint32(l1)+4)=i
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=w-x
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+12)=y-z
e=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
d=l2<<8+25277216
j= *_i32(a,uint32(d-2432))
q=e+base.I64_extend_i32_s(j*h)
k=i*j
c=base.I64_extend_i32_u(l2)
E=(q+base.I64_extend_i32_s(f-k))>>(uint(c)%64)
*_u32(a,uint32(b)+4)=uint32(E)
F=(q+base.I64_extend_i32_s(k))>>(uint(c)%64)
*_u32(a,uint32(b))=uint32(F)
l= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(d-2368))
o= *_i32(a,uint32(l1)+12)
p= *_i32(a,uint32(d-2496))
G=(e+base.I64_extend_i32_s(l*n)+base.I64_extend_i32_s(o*p))>>(uint(c)%64)
*_u32(a,uint32(b)+8)=uint32(G)
H=(base.I64_extend_i32_s(n*o)+(e+base.I64_extend_i32_s(f-l*p)))>>(uint(c)%64)
*_u32(a,uint32(b)+12)=uint32(H)
A= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=A
B= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+4)=B
C= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+8)=C
D= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+12)=D
m.G0=b+g
return
}
func Fn29349(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var E,b,F,n,G,o,H,I,p,q,J,r,s,c,t,u int32
var d,v,w,e,x,y,f,g,h,i,j,k,z,A,B,C int32
var l,K,D int32
Fn29348(m,l0,l1,l2,l3,l4,l5)
a=m.M
E= *_i32(a,uint32(l2)+uint32(_consts[199]))
b= *_i32(a,uint32(E))
F=int32(*_u16(a,uint32(b)+155))
n=F& -8
*_u16(a,uint32(b)+155)=uint16(n)
G=int32(*_u8(a,uint32(l0)+uint32(_consts[200])))
if G!=0{o=0
H= *_i32(a,uint32(l0)+uint32(_consts[201]))
if H==o{I=int32(*_u8(a,uint32(l0)+uint32(_consts[202])))
if I!=0{p=442776
}else{p=253708
}
q= *_i32(a,uint32(l0+p))
if q!=0{J= *_i32(a,uint32(l0)+uint32(_consts[169]))
r=J-l3
s=int32(*_u8(a,uint32(l5)+uint32(_consts[203])))
if r<s{c=r
}else{c=s
}
t=0
if t<c{u=c
}else{u=t
}
d= *_i32(a,uint32(l0)+uint32(_consts[166]))
v=d-l4
w=int32(*_u8(a,uint32(l5)+uint32(_consts[204])))
if v<w{e=v
}else{e=w
}
x=0
if x<e{y=e
}else{y=x
}
f=8
g=q+l3*d+l4
h=0
for{if h!=u{i=f
j=g
k=y
for{if k!=0{z=i&255
A=int32(*_u8(a,uint32(j)))
if uint32(z)<uint32(A){B=z
}else{B=A
}
C=1
i=B
j=j+C
k=k-C
continue
}
break
break
}
f=i
g=g+d
h=h+1
continue
}
break
break
}
l=f&7
}else{l=0
}
K=n|l
*_u16(a,uint32(b)+155)=uint16(K)
D=l
}else{D=o
}
Fn27462(m,l0,l2,D,0)
a=m.M
}else{}
return
}
func Fn29429(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int32{a:=m.M
var s,T,U,t,f,h,b,g,i,V,u,v,W,w,X,Y int32
var x,j,Z,k,c,l,y,z,aa,ab,A,B,C,D,E,n int32
var F,o,p,d,q,G,H,ac,ad,I,J,K,L,N,r,O int32
var e int32
var ae,af float64
var P,Q,ag,R,S,ah int64
s=1
T= *_i32(a,uint32(l0)+uint32(_consts[205]))
U= *_i32(a,uint32(l0)+uint32(_consts[206]))
t=int32(int64(s<<(uint(T+8)%32))|int64(s<<(uint(U)%32)))
f= *_i32(a,uint32(l0)+uint32(_consts[165]))
h= *_i32(a,uint32(l0))
b=l2
g=24036
i=f+116
d:V= *_i32(a,uint32(f)+112)
if!(g-24036<=V){return b
}
u= *_i32(a,uint32(i))
if u&t!=t{goto e
}
v=0
f:if v!=0{e=b
goto a
}
W= *_i32(a,uint32(l0))
w=int32(*_u8(a,uint32(W+g)))
if 27<uint32(w){e=b
goto a
}
X=int32(*_u8(a,uint32(f)+321))
Y=int32(*_i8(a,uint32(f)+69))
ae=Fn29241(m,w*80+25383696,X,Y)
a=m.M
af= *_f64(a,uint32(l0)+uint32(_consts[207]))
x=base.I32_trunc_sat_f64_s(base.F64_div(ae,af))
if l4==0{goto g
}
o=x<<2
if b<=o{e=b
goto a
}
p= *_i32(a,uint32(h)+uint32(_consts[209]))
d=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(p),float64(100)),base.F64_convert_i32_s(o)),base.F64_convert_i64_s(l3-base.I64_extend_i32_s(o))))
*_i32(a,uint32(h)+uint32(_consts[210]))=d
q=0
if d==q{r=q
goto b
}
if l3<=0{r=q
goto b
}
if p<=0{goto h
}
G=p*100+d
if 1024<=d{goto i
}
I=G
J=d
j:ah=base.I64_div_s(l3*base.I64_extend_i32_s(J),base.I64_extend_i32_s(I))
K=base.I32_wrap_i64(ah)
L=0
if L<K{goto k
}
N=L
l:r=N
b:O=r
m:e=O
a:b=e
g=g+1
i=i+4
goto d
e:v=u
goto f
g:j=x<<3
if b<=j{e=b
goto a
}
Z= *_i32(a,uint32(l1)+44)
k=Z-1
c=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(k),float64(100)),base.F64_convert_i32_s(j)),base.F64_convert_i64_s(l3-base.I64_extend_i32_s(j))))
*_i32(a,uint32(h)+uint32(_consts[208]))=c
l=0
if c==l{n=l
goto c
}
if l3<=0{n=l
goto c
}
if k<=0{goto n
}
y=k*100+c
if 1024<=c{goto o
}
A=y
B=c
p:ag=base.I64_div_s(l3*base.I64_extend_i32_s(B),base.I64_extend_i32_s(A))
C=base.I32_wrap_i64(ag)
D=0
if D<C{goto q
}
E=D
r:n=E
c:F=n
s:e=F
goto a
n:P=2147483647
if uint64(P)<=uint64(l3){goto t
}
Q=l3
u:F=base.I32_wrap_i64(Q)
goto s
t:Q=P
goto u
o:z=int32(uint32(c)>>10)
aa=base.I32_div_u_s(y,z)
ab=base.I32_div_u_s(c,z)
A=aa
B=ab
goto p
q:E=C
goto r
h:R=2147483647
if uint64(R)<=uint64(l3){goto v
}
S=l3
w:O=base.I32_wrap_i64(S)
goto m
v:S=R
goto w
i:H=int32(uint32(d)>>10)
ac=base.I32_div_u_s(G,H)
ad=base.I32_div_u_s(d,H)
I=ac
J=ad
goto j
k:N=K
goto l
}
func Fn29476(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,r,s,d,e,t,u,f,g,v,w,h,i,x,y int32
var z,A,j,k,B,l,n,o,p,q,F int32
var C,D,G,E int64
c=l1
b=0
for{if base.B2i32(l0&-2==b)==0{C=int64(*_i32(a,uint32(c)))
D=C<<7
if C<0{G=base.I64_div_s(D-32768,int64(65536))
E=G
}else{E=int64(uint64(D+32768)>>16)
}
*_u16(a,uint32(l2+b))=uint16(E)
c=c+4
b=b+2
continue
}
break
break
}
if l0==7{r= -5
s=int32(*_i16(a,uint32(l2)))
if s<=r{d=r
}else{d=s
}
if 10<=d{e=10
}else{e=d
}
*_u16(a,uint32(l2))=uint16(e)
t= -23
u=int32(*_i16(a,uint32(l2)+2))
if u<=t{f=t
}else{f=u
}
if 8<=f{g=8
}else{g=f
}
*_u16(a,uint32(l2)+2)=uint16(g)
v= -17
w=int32(*_i16(a,uint32(l2)+4))
if w<=v{h=v
}else{h=w
}
if 46<=h{i=46
}else{i=h
}
*_u16(a,uint32(l2)+4)=uint16(i)
o=g
p=i
q=e
}else{x=int32(*_i16(a,uint32(l2)))
y=0
*_u16(a,uint32(l2))=uint16(y)
z= -17
A=int32(*_i16(a,uint32(l2)+2))
if A<=z{j=z
}else{j=A
}
if 46<=j{k=46
}else{k=j
}
*_u16(a,uint32(l2)+4)=uint16(k)
B= -23
if x<=B{l=B
}else{l=x
}
if 8<=l{n=8
}else{n=l
}
*_u16(a,uint32(l2)+2)=uint16(n)
o=n
p=k
q=y
}
*_u16(a,uint32(l2)+10)=uint16(o)
*_u16(a,uint32(l2)+12)=uint16(q)
*_u16(a,uint32(l2)+8)=uint16(p)
F=0-(o+q+p)<<1
*_u16(a,uint32(l2)+6)=uint16(F)
return
}
func Fn29647(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32,l5 int32){a:=m.M
var G,b,H,I,J,i,K,L,j,N,k,l,c,O,n,o int32
var e,f,p,q,r,s,g,t,u,v,w,x,P,Q,y,R float64
var z,A,B,S,C,D float64
var d,h,E,F int64
_=O
G=m.G0
b=G-16
m.G0=b
H= *_i32(a,uint32(l0)+uint32(_consts[211]))
I=int32(*_u8(a,uint32(H)+140))
if I&8!=0{J= *_i32(a,uint32(l0)+uint32(_consts[212]))
i=J-5
}else{i=3
}
if l2==0{*_i64(a,uint32(l5))=0
*_i32(a,uint32(l4))=0
}else{e=base.F64_convert_i32_u(l3)
f=base.F64_div(base.F64_convert_i64_s(l2),e)
K= *_i32(a,uint32(l0)+68)
L=int32(*_i16(a,uint32(K)+2))
j=L>>(uint(i)%32)
p=base.F64_convert_i32_u(j)
if 1<j{q=base.F64_mul(p,p)
}else{q=float64(1)
}
r=Fn37884(m,base.F64_div(f,q))
a=m.M
N=int32(*_u8(a,uint32(l1)+uint32(_consts[213])))
s=float64(-14.999999)
if base.F64_gt(r,s)!=0{g=r
}else{g=s
}
t=float64(15.999999)
if base.F64_lt(g,t)!=0{u=g
}else{u=t
}
v=base.F64_add(u,float64(15.5))
w=base.F64_add(v,v)
k=base.I32_trunc_sat_f64_s(base.F64_floor(w))
l=k<<3-8
x=base.F64_sub(w,base.F64_convert_i32_s(k))
P=Fn29534(m,N*520+l+25559136,x)
a=m.M
*_f64(a,uint32(b))=P
Q=Fn29534(m,base.F64_gt(f,float64(16))*520+l+25561216,x)
a=m.M
*_f64(a,uint32(b)+8)=Q
y=float64(0)
R= *_f64(a,uint32(b))
z=base.F64_mul(R,e)
if base.F64_lt(z,y)!=0{A=y
}else{A=z
}
c=base.I32_trunc_sat_f64_s(base.F64_add(A,float64(0.5)))
if c==0{F=l2<<4
o=0
}else{B=float64(0)
S= *_f64(a,uint32(b)+8)
C=base.F64_mul(base.F64_mul(f,S),e)
if base.F64_lt(C,B)!=0{D=B
}else{D=C
}
d=base.I64_trunc_sat_f64_s(base.F64_add(D,float64(0.5)))
h=int64(*_i32(a,uint32(l0)+uint32(_consts[214])))
O=base.B2i32(d<<7+(h*base.I64_extend_i32_s(c)+256)>>9<l2<<11)
if d<<7+(h*base.I64_extend_i32_s(c)+256)>>9<l2<<11{E=d
}else{E=l2<<4
}
if d<<7+(h*base.I64_extend_i32_s(c)+256)>>9<l2<<11{n=c
}else{n=0
}
F=E
o=n
}
*_i64(a,uint32(l5))=F
*_i32(a,uint32(l4))=o
}
m.G0=b+16
return
}
func Fn29795(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var q,G,b,H,c,I,J,d,K,L,N,O,e,P,Q,f int32
var r,s,R,S,T,U,t,g,V,W,u,h,i,X,Y,Z int32
var aa,j,ab,ac,v,k,ad,ae,af,ag,l,w,x,y,z,A int32
var ah,n,o,ai,aj,ak,B,al,C,am,an,p int32
var ao,D,ap,E,F,aq int64
q=0
G=m.G0
b=G-48
m.G0=b
H= *_i32(a,uint32(l1)+uint32(_consts[199]))
c= *_i32(a,uint32(H))
I=int32(*_u8(a,uint32(l0)+uint32(_consts[215])))
if I==1{goto f
}
D=9223372036854775807
g:Fn29740(m,l0,l1,b+8,l2,D)
a=m.M
J=m.ExcPending
if J!=0{goto h
}
d= *_i32(a,uint32(b)+8)
if d==2147483647{p=q
goto a
}
K=int32(*_u16(a,uint32(c)+155))
L= *_i32(a,uint32(l1+K&7<<2)+uint32(_consts[216]))
if L!=0{o=d
goto b
}
N=int32(*_u8(a,uint32(c)))
if N==0{o=d
goto b
}
O=int32(*_u8(a,uint32(c)+133))
e=0
if l2==e{n=e
goto c
}
P=int32(*_u8(a,uint32(l1)+uint32(_consts[217])))
if P!=2{n=e
goto c
}
Q=int32(*_u8(a,uint32(l2)+uint32(_consts[218])))
f=Q*60+l1+31764
r=l2+25620512
i:s=int32(*_u8(a,uint32(r)))
if base.B2i32(O==s)==0{goto j
}
R= *_i32(a,uint32(l1)+uint32(_consts[199]))
S= *_i32(a,uint32(R))
T=int32(*_u8(a,uint32(S)))
U=int32(*_u8(a,uint32(T)+uint32(_consts[219])))
t=U<<2
g=int32(*_u8(a,uint32(l1)+uint32(_consts[220])))
V= *_i32(a,uint32(l1)+uint32(_consts[221]))
W= *_i32(a,uint32(l1)+uint32(_consts[222]))
u=int32(*_u8(a,uint32(W)))
h=int32(*_u8(a,uint32(l1)+uint32(_consts[223])))
if h!=1{j=u
goto d
}
i= *_i32(a,uint32(l1)+uint32(_consts[224]))
X=int32(*_u8(a,uint32(i)+155))
if X&128==0{goto k
}
l:Z=int32(*_u8(a,uint32(i)))
aa=int32(*_u8(a,uint32(Z)+uint32(_consts[225])))
j=aa
d:ab= *_i32(a,uint32(t)+uint32(_consts[226]))
ac= *_i32(a,uint32(t)+uint32(_consts[227]))
v=int32(*_u8(a,uint32(V)))
if g&1==0{l=v
goto e
}
k= *_i32(a,uint32(l1)+uint32(_consts[228]))
ad=int32(*_u8(a,uint32(k)+155))
if ad&128==0{goto m
}
n:af=int32(*_u8(a,uint32(k)))
ag=int32(*_u8(a,uint32(af)+uint32(_consts[229])))
l=ag
e:w=base.B2i32(ab<=l&255)
x=base.B2i32(ac<=j)
if g&1!=0{goto o
}
y=0
p:if h!=0{goto q
}
z=y
r:if g&h!=0{goto s
}
A=z
t:ah= *_i32(a,uint32(f+A*20))
n=ah
c:o=d-n
b:ai=int32(*_u8(a,uint32(c)+2))
aj= *_i32(a,uint32(l3+ai<<2))
ak=Fn29789(m,l0,l1,c,l2,aj)
a=m.M
B=ak+d
ap=int64(*_i32(a,uint32(l1)+uint32(_consts[214])))
E= *_i64(a,uint32(b)+16)
F=(base.I64_extend_i32_s(B)*ap+256)>>9+E<<7
aq= *_i64(a,uint32(l4))
if aq<=F{p=q
goto a
}
base.MemoryCopy(m,l9,c,int32(160))
*_i32(a,uint32(l5))=B
*_i64(a,uint32(l4))=F
*_i32(a,uint32(l6))=o
*_i64(a,uint32(l7))=E
al=int32(*_u8(a,uint32(b)+40))
*_u8(a,uint32(l8))=uint8(al)
C= *_i32(a,uint32(l10)+316)
if C!=0{goto u
}
v:p=1
a:m.G0=b+48
return p
f:ao= *_i64(a,uint32(l4))
D=ao
goto g
h:return 0
j:f=f+4
r=s+25622432
goto i
k:Y=int32(*_i8(a,uint32(i)+16))
if Y<=0{j=u
goto d
}
goto l
m:ae=int32(*_i8(a,uint32(k)+16))
if ae<=0{l=v
goto e
}
goto n
o:y=w
goto p
q:z=x
goto r
s:A=w+x
goto t
u:am= *_i32(a,uint32(l10)+312)
an= *_i32(a,uint32(l1)+uint32(_consts[230]))
base.MemoryCopy(m,am,an,C)
goto v
}
func Fn29896(m*base.Module,l0 int32){a:=m.M
var d,e,b,i,j,t,f,g,k,l,h,c,n,o,u,p int32
var v,w,q,r,s,x int32
d=int32(*_u8(a,uint32(l0)+31))
e=int32(*_u8(a,uint32(l0)+63))
b=1
i=int32(uint32(d+e+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+98)=uint8(i)
j=int32(*_u8(a,uint32(l0)+95))
t=int32(uint32(e+j+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+96)=uint8(t)
*_u8(a,uint32(l0)+64)=uint8(i)
f=int32(*_u8(a,uint32(l0-b)))
g=int32(*_u8(a,uint32(l0-33)))
k=int32(uint32(f+g+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+34)=uint8(k)
l=int32(uint32(f+d+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+66)=uint8(l)
*_u8(a,uint32(l0))=uint8(k)
*_u8(a,uint32(l0)+32)=uint8(l)
h=int32(*_u8(a,uint32(l0-32)))
c=2
n=f+c
o=int32(uint32(h+(n+g<<(uint(b)%32)))>>(uint(c)%32))
*_u8(a,uint32(l0)+35)=uint8(o)
u=int32(*_u8(a,uint32(l0-30)))
p=int32(*_u8(a,uint32(l0-31)))
v=int32(uint32(u+(h+p<<(uint(b)%32))+c)>>(uint(c)%32))
*_u8(a,uint32(l0)+3)=uint8(v)
w=int32(uint32(p+(g+h<<(uint(b)%32))+c)>>(uint(c)%32))
*_u8(a,uint32(l0)+2)=uint8(w)
q=d+c
r=int32(uint32(g+(q+f<<(uint(b)%32)))>>(uint(c)%32))
*_u8(a,uint32(l0)+67)=uint8(r)
*_u8(a,uint32(l0)+1)=uint8(o)
s=int32(uint32(e+n+d<<(uint(b)%32))>>(uint(c)%32))
*_u8(a,uint32(l0)+99)=uint8(s)
*_u8(a,uint32(l0)+33)=uint8(r)
x=int32(uint32(q+j+e<<(uint(b)%32))>>(uint(c)%32))
*_u8(a,uint32(l0)+97)=uint8(x)
*_u8(a,uint32(l0)+65)=uint8(s)
return
}
func Fn29898(m*base.Module,l0 int32){a:=m.M
var d,g,b,h,e,i,f,j,k,t,l,c,n,u,o,v int32
var p,q,w,r,s,x int32
d=int32(*_u8(a,uint32(l0-32)))
g=int32(*_u8(a,uint32(l0-33)))
b=1
h=int32(uint32(d+g+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+65)=uint8(h)
e=int32(*_u8(a,uint32(l0-31)))
i=int32(uint32(d+e+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+66)=uint8(i)
*_u8(a,uint32(l0))=uint8(h)
f=int32(*_u8(a,uint32(l0-30)))
j=int32(uint32(e+f+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+67)=uint8(j)
*_u8(a,uint32(l0)+1)=uint8(i)
k=int32(*_u8(a,uint32(l0-29)))
t=int32(uint32(f+k+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+3)=uint8(t)
*_u8(a,uint32(l0)+2)=uint8(j)
l=int32(*_u8(a,uint32(l0-b)))
c=2
n=l+c
u=int32(*_u8(a,uint32(l0)+63))
o=int32(*_u8(a,uint32(l0)+31))
v=int32(uint32(n+u+o<<(uint(b)%32))>>(uint(c)%32))
*_u8(a,uint32(l0)+96)=uint8(v)
p=int32(uint32(d+(n+g<<(uint(b)%32)))>>(uint(c)%32))
*_u8(a,uint32(l0)+97)=uint8(p)
q=g+c
w=int32(uint32(o+q+l<<(uint(b)%32))>>(uint(c)%32))
*_u8(a,uint32(l0)+64)=uint8(w)
r=int32(uint32(e+(q+d<<(uint(b)%32)))>>(uint(c)%32))
*_u8(a,uint32(l0)+98)=uint8(r)
*_u8(a,uint32(l0)+32)=uint8(p)
s=int32(uint32(f+(d+e<<(uint(b)%32))+c)>>(uint(c)%32))
*_u8(a,uint32(l0)+99)=uint8(s)
*_u8(a,uint32(l0)+33)=uint8(r)
x=int32(uint32(k+(e+f<<(uint(b)%32))+c)>>(uint(c)%32))
*_u8(a,uint32(l0)+35)=uint8(x)
*_u8(a,uint32(l0)+34)=uint8(s)
return
}
func Fn30224(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,h,i,j,k,y,n,z,o,A,p,q,r,c,b,s int32
var B,t,e,C,u,v,D,E,F,G,w,l,f,g,H,I int32
var J,x int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
h=l1
i=l3
j=l4
b:k=i<<2
y= *_i32(a,uint32(l2)+8)
n= *_i32(a,uint32(k+y))
z= *_i32(a,uint32(l2)+4)
o= *_i32(a,uint32(z+k))
A= *_i32(a,uint32(l2))
p= *_i32(a,uint32(A+k))
q= *_i32(a,uint32(h))
r=0
if d!=1{goto c
}
f=r
g=q
d:H=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(f+p))=uint8(H)
I=int32(*_u8(a,uint32(g)+1))
*_u8(a,uint32(f+o))=uint8(I)
J=int32(*_u8(a,uint32(g)+2))
*_u8(a,uint32(f+n))=uint8(J)
e:x=1
if 2<=j{h=h+4
i=i+x
j=j-x
goto b
}
a:return
c:c=r
b=q
f:s=c+p
B=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(s))=uint8(B)
t=c+o
e=1
C=int32(*_u8(a,uint32(b+e)))
*_u8(a,uint32(t))=uint8(C)
u=c+n
v=2
D=int32(*_u8(a,uint32(b+v)))
*_u8(a,uint32(u))=uint8(D)
E=int32(*_u8(a,uint32(b+3)))
*_u8(a,uint32(s+e))=uint8(E)
F=int32(*_u8(a,uint32(b+4)))
*_u8(a,uint32(t+e))=uint8(F)
G=int32(*_u8(a,uint32(b+5)))
*_u8(a,uint32(u+e))=uint8(G)
w=b+6
l=c+v
if d&-2!=l{c=l
b=w
goto f
}
if d&1==0{goto e
}
f=l
g=w
goto d
}
func Fn30225(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,h,i,j,k,y,n,z,o,A,p,q,r,c,b,s int32
var B,t,e,C,u,v,D,E,F,G,w,l,f,g,H,I int32
var J,x int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
h=l1
i=l3
j=l4
b:k=i<<2
y= *_i32(a,uint32(l2)+8)
n= *_i32(a,uint32(k+y))
z= *_i32(a,uint32(l2)+4)
o= *_i32(a,uint32(z+k))
A= *_i32(a,uint32(l2))
p= *_i32(a,uint32(A+k))
q= *_i32(a,uint32(h))
r=0
if d!=1{goto c
}
f=r
g=q
d:H=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(f+p))=uint8(H)
I=int32(*_u8(a,uint32(g)+1))
*_u8(a,uint32(f+o))=uint8(I)
J=int32(*_u8(a,uint32(g)+2))
*_u8(a,uint32(f+n))=uint8(J)
e:x=1
if 2<=j{h=h+4
i=i+x
j=j-x
goto b
}
a:return
c:c=r
b=q
f:s=c+p
B=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(s))=uint8(B)
t=c+o
e=1
C=int32(*_u8(a,uint32(b+e)))
*_u8(a,uint32(t))=uint8(C)
u=c+n
v=2
D=int32(*_u8(a,uint32(b+v)))
*_u8(a,uint32(u))=uint8(D)
E=int32(*_u8(a,uint32(b+4)))
*_u8(a,uint32(s+e))=uint8(E)
F=int32(*_u8(a,uint32(b+5)))
*_u8(a,uint32(t+e))=uint8(F)
G=int32(*_u8(a,uint32(b+6)))
*_u8(a,uint32(u+e))=uint8(G)
w=b+8
l=c+v
if d&-2!=l{c=l
b=w
goto f
}
if d&1==0{goto e
}
f=l
g=w
goto d
}
func Fn30226(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,h,i,j,k,y,n,z,o,A,p,q,r,c,b,s int32
var t,B,u,e,C,v,D,E,F,G,w,l,f,g,H,I int32
var J,x int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
h=l1
i=l3
j=l4
b:k=i<<2
y= *_i32(a,uint32(l2)+8)
n= *_i32(a,uint32(k+y))
z= *_i32(a,uint32(l2)+4)
o= *_i32(a,uint32(z+k))
A= *_i32(a,uint32(l2))
p= *_i32(a,uint32(A+k))
q= *_i32(a,uint32(h))
r=0
if d!=1{goto c
}
f=r
g=q
d:H=int32(*_u8(a,uint32(g)+2))
*_u8(a,uint32(f+p))=uint8(H)
I=int32(*_u8(a,uint32(g)+1))
*_u8(a,uint32(f+o))=uint8(I)
J=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(f+n))=uint8(J)
e:x=1
if 2<=j{h=h+4
i=i+x
j=j-x
goto b
}
a:return
c:c=r
b=q
f:s=c+p
t=2
B=int32(*_u8(a,uint32(b+t)))
*_u8(a,uint32(s))=uint8(B)
u=c+o
e=1
C=int32(*_u8(a,uint32(b+e)))
*_u8(a,uint32(u))=uint8(C)
v=c+n
D=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(v))=uint8(D)
E=int32(*_u8(a,uint32(b+5)))
*_u8(a,uint32(s+e))=uint8(E)
F=int32(*_u8(a,uint32(b+4)))
*_u8(a,uint32(u+e))=uint8(F)
G=int32(*_u8(a,uint32(b+3)))
*_u8(a,uint32(v+e))=uint8(G)
w=b+6
l=c+t
if d&-2!=l{c=l
b=w
goto f
}
if d&1==0{goto e
}
f=l
g=w
goto d
}
func Fn30227(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,h,i,j,k,y,n,z,o,A,p,q,r,c,b,s int32
var t,B,u,e,C,v,D,E,F,G,w,l,f,g,H,I int32
var J,x int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
h=l1
i=l3
j=l4
b:k=i<<2
y= *_i32(a,uint32(l2)+8)
n= *_i32(a,uint32(k+y))
z= *_i32(a,uint32(l2)+4)
o= *_i32(a,uint32(z+k))
A= *_i32(a,uint32(l2))
p= *_i32(a,uint32(A+k))
q= *_i32(a,uint32(h))
r=0
if d!=1{goto c
}
f=r
g=q
d:H=int32(*_u8(a,uint32(g)+2))
*_u8(a,uint32(f+p))=uint8(H)
I=int32(*_u8(a,uint32(g)+1))
*_u8(a,uint32(f+o))=uint8(I)
J=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(f+n))=uint8(J)
e:x=1
if 2<=j{h=h+4
i=i+x
j=j-x
goto b
}
a:return
c:c=r
b=q
f:s=c+p
t=2
B=int32(*_u8(a,uint32(b+t)))
*_u8(a,uint32(s))=uint8(B)
u=c+o
e=1
C=int32(*_u8(a,uint32(b+e)))
*_u8(a,uint32(u))=uint8(C)
v=c+n
D=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(v))=uint8(D)
E=int32(*_u8(a,uint32(b+6)))
*_u8(a,uint32(s+e))=uint8(E)
F=int32(*_u8(a,uint32(b+5)))
*_u8(a,uint32(u+e))=uint8(F)
G=int32(*_u8(a,uint32(b+4)))
*_u8(a,uint32(v+e))=uint8(G)
w=b+8
l=c+t
if d&-2!=l{c=l
b=w
goto f
}
if d&1==0{goto e
}
f=l
g=w
goto d
}
func Fn30307(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var j,k,l,G,f,n,o,g,p,q,r,s,t,u,v,b int32
var c,d,w,x,y,e,z,A,B,C,h,D,H,E,i,I int32
var F,J,K,L int32
j=int32(*_u8(a,uint32(l2)))
k=int32(*_u8(a,uint32(l3)))
l=j-k
*_i32(a,uint32(l4))=l
G= *_i32(a,uint32(l0)+360)
f=l5-1
if f==0{}else{if f&1!=0{n=int32(*_u8(a,uint32(l2)+1))
o=int32(*_u8(a,uint32(l3)+1))
g=1
*_i32(a,uint32(l4)+4)=n-(o+l>>(uint(g)%32))
p=l2+g
q=l3+g
r=l4+4
s=o
t=l5-2
u=n
}else{p=l2
q=l3
r=l4
s=k
t=f
u=j
}
if l5==2{}else{v=2
b=p+v
c=q+v
d=r+8
w=s
x=t
y=u
for{e=1
z=int32(*_u8(a,uint32(b-e)))
A=int32(*_u8(a,uint32(c-e)))
*_i32(a,uint32(d-4))=z-((y-w)>>(uint(e)%32)+A)
B=int32(*_u8(a,uint32(b)))
C=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(d))=B-((z-A)>>(uint(e)%32)+C)
h=2
D=x-h
if D!=0{b=b+h
c=c+h
d=d+8
w=C
x=D
y=B
continue
}
break
break
}
}
}
H= *_i32(a,uint32(l0)+200)
if H==0{}else{E=G+l1<<2
i=E+52
I= *_i32(a,uint32(i))
F=I-1
*_i32(a,uint32(i))=F
if F!=0{}else{J= *_i32(a,uint32(l0)+200)
K= *_i32(a,uint32(l0)+264)
L=base.I32_div_u_s(J,K)
*_i32(a,uint32(i))=L
*_i32(a,uint32(E+12))=19163
}
}
return
}
func Fn30318(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var j,k,l,H,e,n,o,f,p,q,r,s,t,u,v,b int32
var c,d,w,x,y,g,h,z,A,B,C,D,E,I,F,i int32
var J,G,K,L,N int32
j=int32(*_i16(a,uint32(l2)))
k=int32(*_i16(a,uint32(l3)))
l=j-k
*_i32(a,uint32(l4))=l
H= *_i32(a,uint32(l0)+360)
e=l5-1
if e==0{}else{if e&1!=0{n=int32(*_i16(a,uint32(l2)+2))
o=int32(*_i16(a,uint32(l3)+2))
*_i32(a,uint32(l4)+4)=n-(o+l>>1)
f=2
p=l2+f
q=l3+f
r=l4+4
s=o
t=l5-f
u=n
}else{p=l2
q=l3
r=l4
s=k
t=e
u=j
}
if l5==2{}else{v=4
b=p+v
c=q+v
d=r+8
w=s
x=t
y=u
for{g=4
h=2
z=int32(*_i16(a,uint32(b-h)))
A=1
B=int32(*_i16(a,uint32(c-h)))
*_i32(a,uint32(d-g))=z-((y-w)>>(uint(A)%32)+B)
C=int32(*_i16(a,uint32(b)))
D=int32(*_i16(a,uint32(c)))
*_i32(a,uint32(d))=C-((z-B)>>(uint(A)%32)+D)
E=x-h
if E!=0{b=b+g
c=c+g
d=d+8
w=D
x=E
y=C
continue
}
break
break
}
}
}
I= *_i32(a,uint32(l0)+200)
if I==0{}else{F=H+l1<<2
i=F+52
J= *_i32(a,uint32(i))
G=J-1
*_i32(a,uint32(i))=G
if G!=0{}else{K= *_i32(a,uint32(l0)+200)
L= *_i32(a,uint32(l0)+264)
N=base.I32_div_u_s(K,L)
*_i32(a,uint32(i))=N
*_i32(a,uint32(F+12))=19174
}
}
return
}
func Fn30328(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var j,k,l,H,e,n,o,f,p,q,r,s,t,u,v,b int32
var c,d,w,x,y,g,h,z,A,B,C,D,E,I,F,i int32
var J,G,K,L,N int32
j=int32(*_u16(a,uint32(l2)))
k=int32(*_u16(a,uint32(l3)))
l=j-k
*_i32(a,uint32(l4))=l
H= *_i32(a,uint32(l0)+360)
e=l5-1
if e==0{}else{if e&1!=0{n=int32(*_u16(a,uint32(l2)+2))
o=int32(*_u16(a,uint32(l3)+2))
*_i32(a,uint32(l4)+4)=n-(o+l>>1)
f=2
p=l2+f
q=l3+f
r=l4+4
s=o
t=l5-f
u=n
}else{p=l2
q=l3
r=l4
s=k
t=e
u=j
}
if l5==2{}else{v=4
b=p+v
c=q+v
d=r+8
w=s
x=t
y=u
for{g=4
h=2
z=int32(*_u16(a,uint32(b-h)))
A=1
B=int32(*_u16(a,uint32(c-h)))
*_i32(a,uint32(d-g))=z-((y-w)>>(uint(A)%32)+B)
C=int32(*_u16(a,uint32(b)))
D=int32(*_u16(a,uint32(c)))
*_i32(a,uint32(d))=C-((z-B)>>(uint(A)%32)+D)
E=x-h
if E!=0{b=b+g
c=c+g
d=d+8
w=D
x=E
y=C
continue
}
break
break
}
}
}
I= *_i32(a,uint32(l0)+200)
if I==0{}else{F=H+l1<<2
i=F+52
J= *_i32(a,uint32(i))
G=J-1
*_i32(a,uint32(i))=G
if G!=0{}else{K= *_i32(a,uint32(l0)+200)
L= *_i32(a,uint32(l0)+264)
N=base.I32_div_u_s(K,L)
*_i32(a,uint32(i))=N
*_i32(a,uint32(F+12))=19185
}
}
return
}
func Fn30359(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var h,t,u,b,c,i,j,A,k,l,n,B,d,v,w,e int32
var f,o,p,C,q,r,s,D,g,x,y,z int32
h=0
if h<l2{t=32
if t<=l2{u=t
}else{u=l2
}
b=l4
c=h
i=l1
j=h
for{A= *_i32(a,uint32(i))
k=int32(*_i16(a,uint32(l0+A<<1)))
if k==0{d=c
}else{l=k>>31
n=int32(uint32(k^l-l)>>(uint(l3)%32))
if n==0{d=c
}else{*_u16(a,uint32(b))=uint16(n)
B=n^l
*_u16(a,uint32(b+128))=uint16(B)
d=int32(int64(c)|int64(int32(1)<<(uint(j)%32)))
}
}
v=j+1
if u!=v{b=b+2
c=d
i=i+4
j=v
continue
}
break
break
}
*_i32(a,uint32(l5))=d
w=0
if 33<=l2{e=l4+192
f=w
o=l1+128
p=0
for{C= *_i32(a,uint32(o))
q=int32(*_i16(a,uint32(l0+C<<1)))
if q==0{g=f
}else{r=q>>31
s=int32(uint32(q^r-r)>>(uint(l3)%32))
if s==0{g=f
}else{D=s^r
*_u16(a,uint32(e))=uint16(D)
*_u16(a,uint32(e-128))=uint16(s)
g=int32(int64(f)|int64(int32(1)<<(uint(p)%32)))
}
}
x=p+1
if l2-32!=x{e=e+2
f=g
o=o+4
p=x
continue
}
break
break
}
y=g
}else{y=w
}
*_i32(a,uint32(l5)+4)=y
return
}
z=0
*_i32(a,uint32(l5))=z
*_i32(a,uint32(l5)+4)=z
return
}
func Fn30385(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var Z,aa,g,ab,d,j,t,u,v,w,k,l,ac,ad,x,y int32
var z,A,B,C,D,e,E,f,F,h,ae,af,G,ag,ah,H int32
var ai,aj,I,ak,al,J,K,L,N,am,O,P,n,i,o,p int32
var Q,an,q,c,r,R,S,T,U,V,b,W,s,X,Y int32
Z= *_i32(a,uint32(l0)+332)
aa= *_i32(a,uint32(Z)+20)
g= *_i32(a,uint32(l0)+236)
ab= *_i32(a,uint32(l0)+28)
if g<=0{}else{d=ab<<1
j=0
t=l2+j
u=l3+j
v=g&3
if v==j{B=g
C=u
D=t
}else{w=v
k=u
l=t
for{if d!=0{ac= *_i32(a,uint32(k))
ad= *_i32(a,uint32(l))
base.MemoryCopy(m,ac,ad,d)
}else{}
x=4
y=k+x
z=l+x
A=w-1
if A!=0{w=A
k=y
l=z
continue
}
break
break
}
B=g& -4
C=y
D=z
}
if uint32(g)<4{}else{e=C
E=B+4
f=D
for{F=0
h=base.B2i32(d==F)
if h==F{ae= *_i32(a,uint32(e))
af= *_i32(a,uint32(f))
base.MemoryCopy(m,ae,af,d)
}else{}
if h==0{G=4
ag= *_i32(a,uint32(e+G))
ah= *_i32(a,uint32(f+G))
base.MemoryCopy(m,ag,ah,d)
}else{}
if h==0{H=8
ai= *_i32(a,uint32(e+H))
aj= *_i32(a,uint32(f+H))
base.MemoryCopy(m,ai,aj,d)
}else{}
if h==0{I=12
ak= *_i32(a,uint32(e+I))
al= *_i32(a,uint32(f+I))
base.MemoryCopy(m,ak,al,d)
}else{}
J=16
K=4
L=E-K
if K<L{e=e+J
E=L
f=f+J
continue
}
break
break
}
}
}
N= *_i32(a,uint32(l0)+236)
if N<=0{}else{am= *_i32(a,uint32(l1)+28)
if aa!=0{O=0
}else{O=3
}
P=am<<(uint(O)%32)
n= *_i32(a,uint32(l0)+28)
i=P-n
if i<=0{}else{o=i&7
p=0
for{Q=2
an= *_i32(a,uint32(l3+p<<(uint(Q)%32)))
q=an+n<<1
c=int32(*_u16(a,uint32(q-Q)))
if o!=0{r=q
R=o
for{*_u16(a,uint32(r))=uint16(c)
S=r+2
T=R-1
if T!=0{r=S
R=T
continue
}
break
break
}
U=S
V=i-o
}else{U=q
V=i
}
if base.B2i32(4294967288<uint32(n-P))==0{b=U
W=V+8
for{*_u16(a,uint32(b))=uint16(c)
*_u16(a,uint32(b+14))=uint16(c)
*_u16(a,uint32(b+12))=uint16(c)
*_u16(a,uint32(b+10))=uint16(c)
s=8
*_u16(a,uint32(b+s))=uint16(c)
*_u16(a,uint32(b+6))=uint16(c)
*_u16(a,uint32(b+4))=uint16(c)
*_u16(a,uint32(b+2))=uint16(c)
X=W-s
if s<X{b=b+16
W=X
continue
}
break
break
}
}else{}
Y=p+1
if Y!=N{p=Y
continue
}
break
break
}
}
}
return
}
func Fn30427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,h,i,j,k,y,n,z,o,A,p,q,r,c,b,s int32
var B,e,t,C,u,v,D,E,F,G,w,l,f,g,H,I int32
var J,x int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+112)
if d==0{goto a
}
h=l2
i=l3
j=l4
b:k=h<<2
y= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(k+y))
z= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(z+k))
A= *_i32(a,uint32(l1))
p= *_i32(a,uint32(A+k))
q= *_i32(a,uint32(i))
r=0
if d!=1{goto c
}
f=r
g=q
d:H=int32(*_u8(a,uint32(f+p)))
*_u8(a,uint32(g))=uint8(H)
I=int32(*_u8(a,uint32(f+o)))
*_u8(a,uint32(g)+1)=uint8(I)
J=int32(*_u8(a,uint32(f+n)))
*_u8(a,uint32(g)+2)=uint8(J)
e:x=1
if 2<=j{h=h+x
i=i+4
j=j-x
goto b
}
a:return
c:c=r
b=q
f:s=c+p
B=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(b))=uint8(B)
e=1
t=c+o
C=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(b+e))=uint8(C)
u=2
v=c+n
D=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(b+u))=uint8(D)
E=int32(*_u8(a,uint32(s+e)))
*_u8(a,uint32(b+3))=uint8(E)
F=int32(*_u8(a,uint32(t+e)))
*_u8(a,uint32(b+4))=uint8(F)
G=int32(*_u8(a,uint32(v+e)))
*_u8(a,uint32(b+5))=uint8(G)
w=b+6
l=c+u
if d&-2!=l{c=l
b=w
goto f
}
if d&1==0{goto e
}
f=l
g=w
goto d
}
func Fn30429(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,h,i,j,k,y,n,z,o,A,p,q,r,c,b,s int32
var t,B,e,u,C,v,D,E,F,G,w,l,f,g,H,I int32
var J,x int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+112)
if d==0{goto a
}
h=l2
i=l3
j=l4
b:k=h<<2
y= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(k+y))
z= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(z+k))
A= *_i32(a,uint32(l1))
p= *_i32(a,uint32(A+k))
q= *_i32(a,uint32(i))
r=0
if d!=1{goto c
}
f=r
g=q
d:H=int32(*_u8(a,uint32(f+p)))
*_u8(a,uint32(g)+2)=uint8(H)
I=int32(*_u8(a,uint32(f+o)))
*_u8(a,uint32(g)+1)=uint8(I)
J=int32(*_u8(a,uint32(f+n)))
*_u8(a,uint32(g))=uint8(J)
e:x=1
if 2<=j{h=h+x
i=i+4
j=j-x
goto b
}
a:return
c:c=r
b=q
f:s=2
t=c+p
B=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(b+s))=uint8(B)
e=1
u=c+o
C=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(b+e))=uint8(C)
v=c+n
D=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(b))=uint8(D)
E=int32(*_u8(a,uint32(t+e)))
*_u8(a,uint32(b+5))=uint8(E)
F=int32(*_u8(a,uint32(u+e)))
*_u8(a,uint32(b+4))=uint8(F)
G=int32(*_u8(a,uint32(v+e)))
*_u8(a,uint32(b+3))=uint8(G)
w=b+6
l=c+s
if d&-2!=l{c=l
b=w
goto f
}
if d&1==0{goto e
}
f=l
g=w
goto d
}
func Fn30673(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,c,x,f,g,h,i,o,j,p,k,d,y,z,A,B int32
var C,D,E,q,r,s,b,e,t,l,F,G,u,H,I,J int32
var K,L,N,O,P,Q,R,S,T,v,w int32
n=0
if l3<=n{}else{c= *_i32(a,uint32(l0)+112)
if c==0{}else{x= *_i32(a,uint32(l0)+460)
f= *_i32(a,uint32(x)+28)
g= *_i32(a,uint32(f)+8)
h= *_i32(a,uint32(f)+4)
i= *_i32(a,uint32(f))
o=1
j=n
for{p=j<<2
k= *_i32(a,uint32(l2+p))
d= *_i32(a,uint32(p+l1))
if c&o!=0{y=int32(*_u8(a,uint32(d)+2))
z=int32(*_u8(a,uint32(g+y)))
A=int32(*_u8(a,uint32(d)+1))
B=int32(*_u8(a,uint32(h+A)))
C=int32(*_u8(a,uint32(d)))
D=int32(*_u8(a,uint32(i+C)))
E=z+(B+D)
*_u8(a,uint32(k))=uint8(E)
q=d+3
r=k+1
s=c-o
}else{q=d
r=k
s=c
}
if c!=1{b=q
e=r
t=s
for{l=2
F=int32(*_u8(a,uint32(b+l)))
G=int32(*_u8(a,uint32(g+F)))
u=1
H=int32(*_u8(a,uint32(b+u)))
I=int32(*_u8(a,uint32(h+H)))
J=int32(*_u8(a,uint32(b)))
K=int32(*_u8(a,uint32(i+J)))
L=G+(I+K)
*_u8(a,uint32(e))=uint8(L)
N=int32(*_u8(a,uint32(b+5)))
O=int32(*_u8(a,uint32(g+N)))
P=int32(*_u8(a,uint32(b+4)))
Q=int32(*_u8(a,uint32(h+P)))
R=int32(*_u8(a,uint32(b+3)))
S=int32(*_u8(a,uint32(i+R)))
T=O+(Q+S)
*_u8(a,uint32(e+u))=uint8(T)
v=t-l
if v!=0{b=b+6
e=e+l
t=v
continue
}
break
break
}
}else{}
w=j+1
if w!=l3{j=w
continue
}
break
break
}
}
}
return
}
func Fn31482(m*base.Module,l0 int32)int32{a:=m.M
var x,b,l,y,n,z,d,A,B,C,D,o,E,p,F,G int32
var q,e,H,I,r,f,J,K,s,g,h,L,t,i,N,O int32
var u,j,k,P,v,w,Q,R,c int32
x=m.G0
b=x-16
m.G0=b
l=Fn30803(m,l0,0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if l!=0{c=l
goto a
}
n=Fn30801(m,l0,b+8,4)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if n!=0{c=n
goto a
}
d=3
A=int32(*_u8(a,uint32(b)+8))
if A!=31{c=d
goto a
}
B=int32(*_u8(a,uint32(b)+9))
if B!=139{c=d
goto a
}
C=int32(*_u8(a,uint32(b)+10))
if C!=8{c=d
goto a
}
D=int32(*_u8(a,uint32(b)+11))
if 31<uint32(D){c=d
goto a
}
o=Fn30804(m,l0,6)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(b)+12)=o
p=int32(*_u8(a,uint32(b)+11))
if p&4!=0{goto e
}
r=o
f=p
f:if f&8!=0{goto c
}
t=r
i=f
g:if i&16!=0{goto d
}
v=t
w=i
h:if w&2==0{c=v
goto a
}
Q=Fn30804(m,l0,2)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
c=Q
a:m.G0=b+16
return c
i:base.Wasm_trap_unreachable()
for{}
b:return 0
e:F=Fn30828(m,l0,b+12)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
q= *_i32(a,uint32(b)+12)
if q!=0{c=q
goto a
}
e=Fn30804(m,l0,F)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i32(a,uint32(b)+12)=e
if e!=0{c=e
goto a
}
I=int32(*_u8(a,uint32(b)+11))
r=0
f=I
goto f
c:J=Fn30827(m,l0,b+12)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J!=0{goto j
}
s=3
k:g= *_i32(a,uint32(b)+12)
if g!=0{goto l
}
h=s
m:if h==0{goto c
}
if h-3!=0{c=g
goto a
}
L=int32(*_u8(a,uint32(b)+11))
t=g
i=L
goto g
j:s=0
goto k
l:h=2
goto m
d:N=Fn30827(m,l0,b+12)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N!=0{goto n
}
u=5
o:j= *_i32(a,uint32(b)+12)
if j!=0{goto p
}
k=u
q:if k==0{goto d
}
switch k-3{case 0,1:goto i
case 2:goto r
default:c=j
goto a
}
n:u=0
goto o
p:k=2
goto q
r:P=int32(*_u8(a,uint32(b)+11))
v=j
w=P
goto h
}
func Fn31526(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var h,e,i,j,f,k,l,b,c,n,g,o,p,q,r,s int32
var t,u,v,w,d,x,y,z,A,B,C int64
base.MemoryFill(m,l0,int32(0),int32(1516))
h= *_i32(a,uint32(l1)+96)
e=Fn30793(m,h,8559681,1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if e==0{return 7
}
j=1
*_u8(a,uint32(l0)+68)=uint8(j)
f=0
*_i32(a,uint32(l0)+64)=f
*_i32(a,uint32(l0)+1348)=e
*_i32(a,uint32(l0)+8)=l3
*_i32(a,uint32(l0)+4)=l1
k= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l0))=k
if l3==f{}else{l= *_i32(a,uint32(l3)+156)
b= *_i32(a,uint32(l))
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+20)=b+56
*_i32(a,uint32(l0)+16)=b+20
c=0
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+48)=c
t= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b)+64)=t
n= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+88)=n
u= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+56)=u
v= *_i64(a,uint32(b)+36)
*_i64(a,uint32(b)+72)=v
w= *_i64(a,uint32(b)+44)
*_i64(a,uint32(b)+80)=w
g=0
*_i32(a,uint32(l0)+72)=g
o= *_i32(a,uint32(l2)+40)
p= *_i32(a,uint32(o))
*_i32(a,uint32(l0)+76)=p
if l6==g{}else{q= *_i32(a,uint32(l3)+156)
r= *_i32(a,uint32(q)+36)
*_i32(a,uint32(l0)+72)=r
}
}
d=0
*_i64(a,uint32(l0)+40)=d
*_i64(a,uint32(l0)+32)=d
*_i64(a,uint32(l0)+24)=d
x= *(*int64)(unsafe.Add(a,_consts[231]))
*_i64(a,uint32(l0)+80)=x
y= *(*int64)(unsafe.Add(a,_consts[232]))
*_i64(a,uint32(l0)+88)=y
z= *(*int64)(unsafe.Add(a,_consts[233]))
*_i64(a,uint32(l0)+96)=z
A= *(*int64)(unsafe.Add(a,_consts[234]))
*_i64(a,uint32(l0)+104)=A
*_i32(a,uint32(l0)+1472)=l7
*_i32(a,uint32(l0)+1356)=l4
*_i32(a,uint32(l0)+1476)=l8
*_i32(a,uint32(l0)+1468)=l5
s= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+1352)=s
B= *(*int64)(unsafe.Add(a,_consts[235]))
*_i64(a,uint32(l0)+1480)=B
C= *(*int64)(unsafe.Add(a,_consts[236]))
*_i64(a,uint32(l0)+1488)=C
return 0
}
func Fn31673(m*base.Module,l0 int32)int32{a:=m.M
var aP,aQ,N,O,b,u,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0 int32
var P,a1,a2,Q,R,c,v,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,S,bd,be,T,U,d,w,bf,bg,bh,bi,bj,bk,bl,bm int32
var bn,bo,V,bp,bq,W,X,e,x,br,bs,bt,bu,bv,bw,bx int32
var by,bz,bA,Y,bB,bC,Z,aa,f,y,bD,bE,bF,bG,bH,bI int32
var bJ,bK,bL,bM,ab,bN,bO,ac,ad,g,z,bP,bQ,bR,bS,bT int32
var bU,bV,bW,bX,bY,ae,bZ,b0,af,ag,h,A,b1,b2,b3,b4 int32
var b5,b6,b7,b8,b9,ca,ah,cb,cc,ai,aj,i,B,cd,ce,cf int32
var cg,ch,ci,cj,ck,cl,cm,ak,cn,co,al,am,j,C,cp,cq int32
var cr,cs,ct,cu,cv,cw,cx,cy,an,cz,cA,ao,ap,k,D,cB int32
var cC,cD,cE,cF,cG,cH,cI,cJ,cK,aq,cL,cM,ar,as,l,E int32
var cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,at,cX,cY,au,av,n int32
var F,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,aw,c9,da,ax,ay int32
var o,G,db,dc,dd,de,df,dg,dh,di,dj,dk,az,dl,dm,aA int32
var aB,p,H,dn,do,dp,dq,dr,ds,dt,du,dv,dw,aC,dx,dy int32
var aD,aE,q,I,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,aF,dJ int32
var dK,aG,aH,r,J,dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,aI int32
var dV,dW,aJ,aK,s,K,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6 int32
var aL,d7,d8,aM,aN,t,L,d9,ea,eb,ec,ed,ee,ef,eg,eh int32
var ei,aO,ej int32
if l0==0{goto s
}
aP=int32(*(*uint8)(unsafe.Add(a,_consts[237])))
aQ=int32(*_u8(a,uint32(l0)))
if aQ!=0{goto t
}
aY=aP
u:if aY&255!=0{goto v
}
aZ=0
w:a0=aZ
x:P=a0
a:if P==0{goto y
}
if l0==0{goto z
}
a1=int32(*(*uint8)(unsafe.Add(a,_consts[238])))
a2=int32(*_u8(a,uint32(l0)))
if a2!=0{goto A
}
ba=a1
B:if ba&255!=0{goto C
}
bb=0
D:bc=bb
E:S=bc
b:if S==0{goto F
}
if l0==0{goto G
}
bd=int32(*(*uint8)(unsafe.Add(a,_consts[239])))
be=int32(*_u8(a,uint32(l0)))
if be!=0{goto H
}
bm=bd
I:if bm&255!=0{goto J
}
bn=0
K:bo=bn
L:V=bo
c:if V==0{goto M
}
if l0==0{goto N
}
bp=int32(*(*uint8)(unsafe.Add(a,_consts[240])))
bq=int32(*_u8(a,uint32(l0)))
if bq!=0{goto O
}
by=bp
P:if by&255!=0{goto Q
}
bz=0
R:bA=bz
S:Y=bA
d:if Y==0{goto T
}
if l0==0{goto U
}
bB=int32(*(*uint8)(unsafe.Add(a,_consts[241])))
bC=int32(*_u8(a,uint32(l0)))
if bC!=0{goto V
}
bK=bB
W:if bK&255!=0{goto X
}
bL=0
Y:bM=bL
Z:ab=bM
e:if ab==0{goto aa
}
if l0==0{goto ab
}
bN=int32(*(*uint8)(unsafe.Add(a,_consts[242])))
bO=int32(*_u8(a,uint32(l0)))
if bO!=0{goto ac
}
bW=bN
ad:if bW&255!=0{goto ae
}
bX=0
af:bY=bX
ag:ae=bY
f:if ae==0{goto ah
}
if l0==0{goto ai
}
bZ=int32(*(*uint8)(unsafe.Add(a,_consts[243])))
b0=int32(*_u8(a,uint32(l0)))
if b0!=0{goto aj
}
b8=bZ
ak:if b8&255!=0{goto al
}
b9=0
am:ca=b9
an:ah=ca
g:if ah==0{goto ao
}
if l0==0{goto ap
}
cb=int32(*(*uint8)(unsafe.Add(a,_consts[244])))
cc=int32(*_u8(a,uint32(l0)))
if cc!=0{goto aq
}
ck=cb
ar:if ck&255!=0{goto as
}
cl=0
at:cm=cl
au:ak=cm
h:if ak==0{goto av
}
if l0==0{goto aw
}
cn=int32(*(*uint8)(unsafe.Add(a,_consts[245])))
co=int32(*_u8(a,uint32(l0)))
if co!=0{goto ax
}
cw=cn
ay:if cw&255!=0{goto az
}
cx=0
aA:cy=cx
aB:an=cy
i:if an==0{goto aC
}
if l0==0{goto aD
}
cz=int32(*(*uint8)(unsafe.Add(a,_consts[246])))
cA=int32(*_u8(a,uint32(l0)))
if cA!=0{goto aE
}
cI=cz
aF:if cI&255!=0{goto aG
}
cJ=0
aH:cK=cJ
aI:aq=cK
j:if aq==0{goto aJ
}
if l0==0{goto aK
}
cL=int32(*(*uint8)(unsafe.Add(a,_consts[247])))
cM=int32(*_u8(a,uint32(l0)))
if cM!=0{goto aL
}
cU=cL
aM:if cU&255!=0{goto aN
}
cV=0
aO:cW=cV
aP:at=cW
k:if at==0{goto aQ
}
if l0==0{goto aR
}
cX=int32(*(*uint8)(unsafe.Add(a,_consts[248])))
cY=int32(*_u8(a,uint32(l0)))
if cY!=0{goto aS
}
c6=cX
aT:if c6&255!=0{goto aU
}
c7=0
aV:c8=c7
aW:aw=c8
l:if aw==0{goto aX
}
if l0==0{goto aY
}
c9=int32(*(*uint8)(unsafe.Add(a,_consts[249])))
da=int32(*_u8(a,uint32(l0)))
if da!=0{goto aZ
}
di=c9
a0:if di&255!=0{goto a1
}
dj=0
a2:dk=dj
a3:az=dk
m:if az==0{goto a4
}
if l0==0{goto a5
}
dl=int32(*(*uint8)(unsafe.Add(a,_consts[250])))
dm=int32(*_u8(a,uint32(l0)))
if dm!=0{goto a6
}
du=dl
a7:if du&255!=0{goto a8
}
dv=0
a9:dw=dv
ba:aC=dw
n:if aC==0{goto bb
}
if l0==0{goto bc
}
dx=int32(*(*uint8)(unsafe.Add(a,_consts[251])))
dy=int32(*_u8(a,uint32(l0)))
if dy!=0{goto bd
}
dG=dx
be:if dG&255!=0{goto bf
}
dH=0
bg:dI=dH
bh:aF=dI
o:if aF==0{goto bi
}
if l0==0{goto bj
}
dJ=int32(*(*uint8)(unsafe.Add(a,_consts[252])))
dK=int32(*_u8(a,uint32(l0)))
if dK!=0{goto bk
}
dS=dJ
bl:if dS&255!=0{goto bm
}
dT=0
bn:dU=dT
bo:aI=dU
p:if aI==0{goto bp
}
if l0==0{goto bq
}
dV=int32(*(*uint8)(unsafe.Add(a,_consts[253])))
dW=int32(*_u8(a,uint32(l0)))
if dW!=0{goto br
}
d4=dV
bs:if d4&255!=0{goto bt
}
d5=0
bu:d6=d5
bv:aL=d6
q:if aL==0{goto bw
}
if l0==0{goto bx
}
d7=int32(*(*uint8)(unsafe.Add(a,_consts[254])))
d8=int32(*_u8(a,uint32(l0)))
if d8!=0{goto by
}
eg=d7
bz:if eg&255!=0{goto bA
}
eh=0
bB:ei=eh
bC:aO=ei
r:if aO!=0{goto bD
}
ej=17
bE:return ej
s:P= -1
goto a
t:N=l0+1
O=25833293
b=aP
u=aQ
bF:if b&255==0{goto bG
}
if uint32((u-65)&255)<26{goto bH
}
aR=u
bI:aS=255
if uint32((b-65)&aS)<26{goto bJ
}
aT=b
bK:aU=aR&aS-aT&255
if aU!=0{a0=aU
goto x
}
aV=int32(*_u8(a,uint32(O)))
aW=int32(*_u8(a,uint32(N)))
aX=1
if aW!=0{N=N+aX
O=O+aX
b=aV
u=aW
goto bF
}
aY=aV
goto u
bG:P=1
goto a
bH:aR=u|32
goto bI
bJ:aT=b|32
goto bK
v:aZ= -1
goto w
y:return 0
z:S= -1
goto b
A:Q=l0+1
R=8905991
c=a1
v=a2
bL:if c&255==0{goto bM
}
if uint32((v-65)&255)<26{goto bN
}
a3=v
bO:a4=255
if uint32((c-65)&a4)<26{goto bP
}
a5=c
bQ:a6=a3&a4-a5&255
if a6!=0{bc=a6
goto E
}
a7=int32(*_u8(a,uint32(R)))
a8=int32(*_u8(a,uint32(Q)))
a9=1
if a8!=0{Q=Q+a9
R=R+a9
c=a7
v=a8
goto bL
}
ba=a7
goto B
bM:S=1
goto b
bN:a3=v|32
goto bO
bP:a5=c|32
goto bQ
C:bb= -1
goto D
F:return 1
G:V= -1
goto c
H:T=l0+1
U=8460866
d=bd
w=be
bR:if d&255==0{goto bS
}
if uint32((w-65)&255)<26{goto bT
}
bf=w
bU:bg=255
if uint32((d-65)&bg)<26{goto bV
}
bh=d
bW:bi=bf&bg-bh&255
if bi!=0{bo=bi
goto L
}
bj=int32(*_u8(a,uint32(U)))
bk=int32(*_u8(a,uint32(T)))
bl=1
if bk!=0{T=T+bl
U=U+bl
d=bj
w=bk
goto bR
}
bm=bj
goto I
bS:V=1
goto c
bT:bf=w|32
goto bU
bV:bh=d|32
goto bW
J:bn= -1
goto K
M:return 2
N:Y= -1
goto d
O:W=l0+1
X=9107745
e=bp
x=bq
bX:if e&255==0{goto bY
}
if uint32((x-65)&255)<26{goto bZ
}
br=x
b0:bs=255
if uint32((e-65)&bs)<26{goto b1
}
bt=e
b2:bu=br&bs-bt&255
if bu!=0{bA=bu
goto S
}
bv=int32(*_u8(a,uint32(X)))
bw=int32(*_u8(a,uint32(W)))
bx=1
if bw!=0{W=W+bx
X=X+bx
e=bv
x=bw
goto bX
}
by=bv
goto P
bY:Y=1
goto d
bZ:br=x|32
goto b0
b1:bt=e|32
goto b2
Q:bz= -1
goto R
T:return 3
U:ab= -1
goto e
V:Z=l0+1
aa=8766386
f=bB
y=bC
b3:if f&255==0{goto b4
}
if uint32((y-65)&255)<26{goto b5
}
bD=y
b6:bE=255
if uint32((f-65)&bE)<26{goto b7
}
bF=f
b8:bG=bD&bE-bF&255
if bG!=0{bM=bG
goto Z
}
bH=int32(*_u8(a,uint32(aa)))
bI=int32(*_u8(a,uint32(Z)))
bJ=1
if bI!=0{Z=Z+bJ
aa=aa+bJ
f=bH
y=bI
goto b3
}
bK=bH
goto W
b4:ab=1
goto e
b5:bD=y|32
goto b6
b7:bF=f|32
goto b8
X:bL= -1
goto Y
aa:return 4
ab:ae= -1
goto f
ac:ac=l0+1
ad=8796924
g=bN
z=bO
b9:if g&255==0{goto ca
}
if uint32((z-65)&255)<26{goto cb
}
bP=z
cc:bQ=255
if uint32((g-65)&bQ)<26{goto cd
}
bR=g
ce:bS=bP&bQ-bR&255
if bS!=0{bY=bS
goto ag
}
bT=int32(*_u8(a,uint32(ad)))
bU=int32(*_u8(a,uint32(ac)))
bV=1
if bU!=0{ac=ac+bV
ad=ad+bV
g=bT
z=bU
goto b9
}
bW=bT
goto ad
ca:ae=1
goto f
cb:bP=z|32
goto cc
cd:bR=g|32
goto ce
ae:bX= -1
goto af
ah:return 5
ai:ah= -1
goto g
aj:af=l0+1
ag=9114131
h=bZ
A=b0
cf:if h&255==0{goto cg
}
if uint32((A-65)&255)<26{goto ch
}
b1=A
ci:b2=255
if uint32((h-65)&b2)<26{goto cj
}
b3=h
ck:b4=b1&b2-b3&255
if b4!=0{ca=b4
goto an
}
b5=int32(*_u8(a,uint32(ag)))
b6=int32(*_u8(a,uint32(af)))
b7=1
if b6!=0{af=af+b7
ag=ag+b7
h=b5
A=b6
goto cf
}
b8=b5
goto ak
cg:ah=1
goto g
ch:b1=A|32
goto ci
cj:b3=h|32
goto ck
al:b9= -1
goto am
ao:return 6
ap:ak= -1
goto h
aq:ai=l0+1
aj=8436116
i=cb
B=cc
cl:if i&255==0{goto cm
}
if uint32((B-65)&255)<26{goto cn
}
cd=B
co:ce=255
if uint32((i-65)&ce)<26{goto cp
}
cf=i
cq:cg=cd&ce-cf&255
if cg!=0{cm=cg
goto au
}
ch=int32(*_u8(a,uint32(aj)))
ci=int32(*_u8(a,uint32(ai)))
cj=1
if ci!=0{ai=ai+cj
aj=aj+cj
i=ch
B=ci
goto cl
}
ck=ch
goto ar
cm:ak=1
goto h
cn:cd=B|32
goto co
cp:cf=i|32
goto cq
as:cl= -1
goto at
av:return 7
aw:an= -1
goto i
ax:al=l0+1
am=8905933
j=cn
C=co
cr:if j&255==0{goto cs
}
if uint32((C-65)&255)<26{goto ct
}
cp=C
cu:cq=255
if uint32((j-65)&cq)<26{goto cv
}
cr=j
cw:cs=cp&cq-cr&255
if cs!=0{cy=cs
goto aB
}
ct=int32(*_u8(a,uint32(am)))
cu=int32(*_u8(a,uint32(al)))
cv=1
if cu!=0{al=al+cv
am=am+cv
j=ct
C=cu
goto cr
}
cw=ct
goto ay
cs:an=1
goto i
ct:cp=C|32
goto cu
cv:cr=j|32
goto cw
az:cx= -1
goto aA
aC:return 8
aD:aq= -1
goto j
aE:ao=l0+1
ap=8766601
k=cz
D=cA
cx:if k&255==0{goto cy
}
if uint32((D-65)&255)<26{goto cz
}
cB=D
cA:cC=255
if uint32((k-65)&cC)<26{goto cB
}
cD=k
cC:cE=cB&cC-cD&255
if cE!=0{cK=cE
goto aI
}
cF=int32(*_u8(a,uint32(ap)))
cG=int32(*_u8(a,uint32(ao)))
cH=1
if cG!=0{ao=ao+cH
ap=ap+cH
k=cF
D=cG
goto cx
}
cI=cF
goto aF
cy:aq=1
goto j
cz:cB=D|32
goto cA
cB:cD=k|32
goto cC
aG:cJ= -1
goto aH
aJ:return 9
aK:at= -1
goto k
aL:ar=l0+1
as=9113293
l=cL
E=cM
cD:if l&255==0{goto cE
}
if uint32((E-65)&255)<26{goto cF
}
cN=E
cG:cO=255
if uint32((l-65)&cO)<26{goto cH
}
cP=l
cI:cQ=cN&cO-cP&255
if cQ!=0{cW=cQ
goto aP
}
cR=int32(*_u8(a,uint32(as)))
cS=int32(*_u8(a,uint32(ar)))
cT=1
if cS!=0{ar=ar+cT
as=as+cT
l=cR
E=cS
goto cD
}
cU=cR
goto aM
cE:at=1
goto k
cF:cN=E|32
goto cG
cH:cP=l|32
goto cI
aN:cV= -1
goto aO
aQ:return 10
aR:aw= -1
goto l
aS:au=l0+1
av=9113941
n=cX
F=cY
cJ:if n&255==0{goto cK
}
if uint32((F-65)&255)<26{goto cL
}
cZ=F
cM:c0=255
if uint32((n-65)&c0)<26{goto cN
}
c1=n
cO:c2=cZ&c0-c1&255
if c2!=0{c8=c2
goto aW
}
c3=int32(*_u8(a,uint32(av)))
c4=int32(*_u8(a,uint32(au)))
c5=1
if c4!=0{au=au+c5
av=av+c5
n=c3
F=c4
goto cJ
}
c6=c3
goto aT
cK:aw=1
goto l
cL:cZ=F|32
goto cM
cN:c1=n|32
goto cO
aU:c7= -1
goto aV
aX:return 11
aY:az= -1
goto m
aZ:ax=l0+1
ay=8779680
o=c9
G=da
cP:if o&255==0{goto cQ
}
if uint32((G-65)&255)<26{goto cR
}
db=G
cS:dc=255
if uint32((o-65)&dc)<26{goto cT
}
dd=o
cU:de=db&dc-dd&255
if de!=0{dk=de
goto a3
}
df=int32(*_u8(a,uint32(ay)))
dg=int32(*_u8(a,uint32(ax)))
dh=1
if dg!=0{ax=ax+dh
ay=ay+dh
o=df
G=dg
goto cP
}
di=df
goto a0
cQ:az=1
goto m
cR:db=G|32
goto cS
cT:dd=o|32
goto cU
a1:dj= -1
goto a2
a4:return 12
a5:aC= -1
goto n
a6:aA=l0+1
aB=9423715
p=dl
H=dm
cV:if p&255==0{goto cW
}
if uint32((H-65)&255)<26{goto cX
}
dn=H
cY:do=255
if uint32((p-65)&do)<26{goto cZ
}
dp=p
c0:dq=dn&do-dp&255
if dq!=0{dw=dq
goto ba
}
dr=int32(*_u8(a,uint32(aB)))
ds=int32(*_u8(a,uint32(aA)))
dt=1
if ds!=0{aA=aA+dt
aB=aB+dt
p=dr
H=ds
goto cV
}
du=dr
goto a7
cW:aC=1
goto n
cX:dn=H|32
goto cY
cZ:dp=p|32
goto c0
a8:dv= -1
goto a9
bb:return 13
bc:aF= -1
goto o
bd:aD=l0+1
aE=8817724
q=dx
I=dy
c1:if q&255==0{goto c2
}
if uint32((I-65)&255)<26{goto c3
}
dz=I
c4:dA=255
if uint32((q-65)&dA)<26{goto c5
}
dB=q
c6:dC=dz&dA-dB&255
if dC!=0{dI=dC
goto bh
}
dD=int32(*_u8(a,uint32(aE)))
dE=int32(*_u8(a,uint32(aD)))
dF=1
if dE!=0{aD=aD+dF
aE=aE+dF
q=dD
I=dE
goto c1
}
dG=dD
goto be
c2:aF=1
goto o
c3:dz=I|32
goto c4
c5:dB=q|32
goto c6
bf:dH= -1
goto bg
bi:return 14
bj:aI= -1
goto p
bk:aG=l0+1
aH=9150157
r=dJ
J=dK
c7:if r&255==0{goto c8
}
if uint32((J-65)&255)<26{goto c9
}
dL=J
da:dM=255
if uint32((r-65)&dM)<26{goto db
}
dN=r
dc:dO=dL&dM-dN&255
if dO!=0{dU=dO
goto bo
}
dP=int32(*_u8(a,uint32(aH)))
dQ=int32(*_u8(a,uint32(aG)))
dR=1
if dQ!=0{aG=aG+dR
aH=aH+dR
r=dP
J=dQ
goto c7
}
dS=dP
goto bl
c8:aI=1
goto p
c9:dL=J|32
goto da
db:dN=r|32
goto dc
bm:dT= -1
goto bn
bp:return 15
bq:aL= -1
goto q
br:aJ=l0+1
aK=9152366
s=dV
K=dW
dd:if s&255==0{goto de
}
if uint32((K-65)&255)<26{goto df
}
dX=K
dg:dY=255
if uint32((s-65)&dY)<26{goto dh
}
dZ=s
di:d0=dX&dY-dZ&255
if d0!=0{d6=d0
goto bv
}
d1=int32(*_u8(a,uint32(aK)))
d2=int32(*_u8(a,uint32(aJ)))
d3=1
if d2!=0{aJ=aJ+d3
aK=aK+d3
s=d1
K=d2
goto dd
}
d4=d1
goto bs
de:aL=1
goto q
df:dX=K|32
goto dg
dh:dZ=s|32
goto di
bt:d5= -1
goto bu
bw:return 16
bx:aO= -1
goto r
by:aM=l0+1
aN=9149732
t=d7
L=d8
dj:if t&255==0{goto dk
}
if uint32((L-65)&255)<26{goto dl
}
d9=L
dm:ea=255
if uint32((t-65)&ea)<26{goto dn
}
eb=t
do:ec=d9&ea-eb&255
if ec!=0{ei=ec
goto bC
}
ed=int32(*_u8(a,uint32(aN)))
ee=int32(*_u8(a,uint32(aM)))
ef=1
if ee!=0{aM=aM+ef
aN=aN+ef
t=ed
L=ee
goto dj
}
eg=ed
goto bz
dk:aO=1
goto r
dl:d9=L|32
goto dm
dn:eb=t|32
goto do
bA:eh= -1
goto bB
bD:ej= -1
goto bE
}
func Fn31933(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,c,q,j,r,s,t,k,b,u,g,d,h,f,v,l int32
var w,x,y,z,n,A,i,B,o,C,D,E,F,G,H,I int32
var e int64
_,_,_,_=u,D,F,H
p=m.G0
c=p-400
m.G0=c
q= *_i32(a,uint32(l4))
if 0<q{goto b
}
j= *_i32(a,uint32(l0)+112)
if j==0{goto e
}
if l3!=0{goto c
}
if 4294967294<uint64(l1+2147483647){goto c
}
s=int32(*_u8(a,uint32(j)+uint32(_consts[255])))
if s&1==0{goto c
}
Fn31925(m,l0,base.I32_wrap_i64(l1),base.I32_wrap_i64(int64(uint64(l1)>>63)),l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=c+400
return l2
e: *_i32(a,uint32(l4))=7
Fn35503(m,l2)
a=m.M
r=m.ExcPending
if r==0{goto b
}
a:return 0
c:k=8
b=c+k
*_i32(a,uint32(b))=25842336
u=Fn32068(m,c+12)
a=m.M
g=0
*_i32(a,uint32(b)+280)=g
*_u8(a,uint32(b)+148)=uint8(g)
*_i32(a,uint32(b)+144)=k
*_i32(a,uint32(b)+140)=c+160
*_u8(a,uint32(b)+136)=uint8(g)
*_i32(a,uint32(b))=25858020
d=c+296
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
f=c+360
v=17
*_u8(a,uint32(f)+10)=uint8(v)
l=0
*_u16(a,uint32(f)+8)=uint16(l)
*_i32(a,uint32(f)+4)=l
*_i32(a,uint32(f))=25849780
*_i32(a,uint32(b)+364)=9844351
Fn32409(m,d,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+112)
Fn32450(m,x+752,b,l4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if l3==0{goto d
}
z= *_i32(a,uint32(l4))
if 0<z{goto d
}
n=int32(*_i16(a,uint32(l2)+4))
A= *_i32(a,uint32(l2)+8)
i=Fn32104(m,c+376,l3,l4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if n<0{goto f
}
o=n>>5
g: *_i32(a,uint32(i)+4)=o
Fn32095(m,b,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn32105(m,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d: *_i32(a,uint32(c)+380)=l2
*_i32(a,uint32(c)+376)=26254056
F=Fn32091(m,b,c+376,l4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn32623(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
f:o=A
goto g
}
func Fn32122(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{a:=m.M
var l,n,g,o,K,p,L,q,r,c,s,N,t,O,u,v int64
var P,w,Q,x,y,h,R,e int64
var S,b,T,i,z,U,A,V,f,B,W,j,d,C,D,X int32
var E,F,G,Y,Z,k,H,I,J int32
l=0
S=m.G0
b=S-16
m.G0=b
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+12)=l1
T= *_i32(a,uint32(l4))
if 0<T{e=l
goto a
}
if 12<=uint32(l2){goto c
}
j=l1
d:n=base.I64_extend_i32_s(j)
g=n-1
o=4
if 0<=g{goto e
}
p=1
L=base.I64_div_s(g+p,o)
q=L-p
f:d= *_i32(a,uint32(b)+12)
C= *_i32(a,uint32(l0)+244)
D=base.B2i32(C<=d)
*_u8(a,uint32(l0)+248)=uint8(D)
X=int32(*_u8(a,uint32(l0)+249))
if X!=0{goto g
}
F=D
h:G=j&3
r=q+n*365+1721058
if F==0{goto i
}
if G!=0{k=0
goto b
}
Y=base.I32_rem_s(d,int32(100))
if Y!=0{k=1
goto b
}
Z=base.I32_rem_s(d,int32(400))
k=base.B2i32(Z==0)
b:c=base.I64_extend_i32_s(d)-1
s=400
if 0<=c{goto j
}
t=1
O=base.I64_div_s(c+t,s)
u=O-t
k:v=100
if 0<=c{goto l
}
w=1
Q=base.I64_div_s(c+w,v)
x=Q-w
m:y=32
H=k
h=((u-x)<<(uint(y)%64)+8589934592)>>(uint(y)%64)+r
n:I= *_i32(a,uint32(b)+8)
if I==0{e=h
goto a
}
if H!=0{goto o
}
J=25842960
p:R=int64(*_i16(a,uint32(I<<1+J)))
e=h+R
a:m.G0=b+16
return e
q: *_i32(a,uint32(l4))=1
e=l
goto a
c:i=12
z=b+8
if 0<=l2{goto r
}
A=1
V=base.I32_div_s(l2+A,i)
f=V-A
s:if z!=0{goto t
}
u:B=f+l1
*_i32(a,uint32(b+12))=B
if base.B2i32(l1<0)^base.B2i32(B<f)!=0{goto q
}
W= *_i32(a,uint32(b)+12)
j=W
goto d
r:U=base.I32_div_s(l2,i)
f=U
goto s
t: *_i32(a,uint32(z))=l2-i*f
goto u
e:K=base.I64_div_s(g,o)
q=K
goto f
g:E=base.B2i32(d<C)
*_u8(a,uint32(l0)+248)=uint8(E)
F=E
goto h
i:H=base.B2i32(G==0)
h=r
goto n
j:N=base.I64_div_s(c,s)
u=N
goto k
l:P=base.I64_div_s(c,v)
x=P
goto m
o:J=25842928
goto p
}
func Fn32168(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,b int32
var s int32
c= *_i32(a,uint32(l2))
if c<=0{goto b
}
c:return
a:Fn31688(m,l0,2,b)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
return
b:d=Fn37997(m,l1)
a=m.M
if 1<uint32(d-3){goto e
}
e=Fn37990(m,l1,9423704)
a=m.M
if e==0{goto f
}
f=Fn37990(m,l1,9411251)
a=m.M
if f==0{goto g
}
g=Fn37990(m,l1,9401706)
a=m.M
if g==0{goto h
}
h=Fn37990(m,l1,9395481)
a=m.M
if h==0{goto i
}
i=Fn37990(m,l1,9388054)
a=m.M
if i==0{goto j
}
j=Fn37990(m,l1,9266041)
a=m.M
if j==0{goto k
}
k=Fn37990(m,l1,9383325)
a=m.M
if k==0{goto l
}
l=Fn37990(m,l1,9373538)
a=m.M
if l==0{goto m
}
n=Fn37990(m,l1,9369643)
a=m.M
if n==0{goto n
}
o=Fn37990(m,l1,9364450)
a=m.M
if o==0{goto o
}
p=Fn37990(m,l1,9430794)
a=m.M
if p==0{goto p
}
q=Fn37990(m,l1,9423217)
a=m.M
if q==0{goto q
}
r=Fn37990(m,l1,9408676)
a=m.M
if r==0{b=12
goto a
}
e: *_i32(a,uint32(l2))=1
goto c
f:b=0
goto a
g:b=1
goto a
h:b=2
goto a
i:b=3
goto a
j:b=4
goto a
k:b=5
goto a
l:b=6
goto a
m:b=7
goto a
n:b=8
goto a
o:b=9
goto a
p:b=10
goto a
q:b=11
goto a
d:return
}
func Fn32377(m*base.Module,l0 int32){a:=m.M
var l,n,D,o,p,E,q,r,e,s,F,t,f,g,u int64
var h,b,i,c,v,w,x,j,y,z,A,B,k,C,d int32
l=0
h=0
b=int32(*_u16(a,uint32(l0)))
if b==h{goto a
}
if base.I32_extend16_s(b)<=0{goto a
}
i=base.I32_extend16_s(b)
if b!=1{goto b
}
s=l
y=h
c:z=l0+4+y<<2
F=int64(*_u32(a,uint32(z)))
t=F*10+s
*_i32(a,uint32(z))=base.I32_wrap_i64(t)&268435455
f=int64(uint64(t)>>28)
d:if f==0{goto a
}
if uint32(b)<=127{goto e
}
f:base.Wasm_trap_unreachable()
for{}
a:return
b:n=l
c=l0+8
v=h
g:w=c-4
D=int64(*_u32(a,uint32(w)))
o=10
p=D*o+n
x=268435455
*_i32(a,uint32(w))=base.I32_wrap_i64(p)&x
E=int64(*_u32(a,uint32(c)))
q=28
r=E*o+int64(uint64(p)>>(uint(q)%64))
*_i32(a,uint32(c))=base.I32_wrap_i64(r)&x
e=int64(uint64(r)>>(uint(q)%64))
j=v+2
if i&32766!=j{n=e
c=c+8
v=j
goto g
}
if b&1==0{f=e
goto d
}
s=e
y=j
goto c
e:A=128
if uint32(b)<=uint32(A){goto h
}
B=b
i:g=f
k=i<<2+l0+4
C=i
j: *_i32(a,uint32(k))=base.I32_wrap_i64(g)&268435455
d=C+1
u=int64(uint64(g)>>28)
if u==0{goto k
}
if d!=B{g=u
k=k+4
C=d
goto j
}
*_u16(a,uint32(l0))=uint16(d)
goto f
h:B=A
goto i
k: *_u16(a,uint32(l0))=uint16(d)
return
}
func Fn32432(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,v,w,x,y,z,A,B,C,j,c,f,D,k,l,E int32
var d,n,g,h,F,G,e,o,p,q,r,s,H,b int32
var t,I,u int64
i=0
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+16)
x=m.T0[w].(func(*base.Module,int32)int32)(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if x!=0{goto e
}
z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z)+12)
B=m.T0[A].(func(*base.Module,int32)int32)(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
if B!=0{goto f
}
j=1
c= *_i32(a,uint32(l0)+12)
if c==0{b=j
goto a
}
f= *_i32(a,uint32(l0)+8)
if l1!=0{goto d
}
D= *_i32(a,uint32(l0)+44)
if 0<=f+D{goto d
}
b=0
a:return b&1
c:return 0
e:b=i
goto a
f:b=i
goto a
d:k=f+c-1
if k<18{b=j
goto a
}
l=0
if k!=18{b=l
goto a
}
if 0<c{goto g
}
h:H=int32(*_u8(a,uint32(l0)+16))
b=H
goto a
g:E=int32(*_u8(a,uint32(l0)+56))
d=18-f
n=l
g=72-f<<2
h=25855232
t=base.I64_extend_i32_u(c)
i:if E&1!=0{goto j
}
if 15<uint32(d){e=0
goto b
}
I= *_i64(a,uint32(l0)+48)
e=base.I32_wrap_i64(int64(uint64(I)>>(uint(base.I64_extend_i32_u(g))%64)))&15
b:o=base.I32_extend8_s(e)
p=int32(*_u8(a,uint32(h)))
q=base.I32_extend8_s(p)
r=base.B2i32(o<q)|base.B2i32(o<=q)&n
if e&255!=p{b=r
goto a
}
s=1
u=t-1
if u!=0{d=d-s
n=r
g=g-4
h=h+s
t=u
goto i
}
goto h
j:if uint32(c)<=uint32(d){e=0
goto b
}
F= *_i32(a,uint32(l0)+48)
G=int32(*_u8(a,uint32(F+d)))
e=G
goto b
}
func Fn32706(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v int32
_,_,_,_,_,_,_,_,_=d,f,h,j,l,o,q,s,u
c=m.G0
b=c-48
m.G0=b
switch l0{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
default:}
base.Wasm_trap_unreachable()
for{}
a:m.G0=b+48
return
c:u=Fn35502(m,l1,25860280,0,-1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(b)+12)=25860280
goto a
k:s=Fn35502(m,l1,25860542,0,-1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(b)+44)=25860542
goto a
j:q=Fn35502(m,l1,25860514,0,-1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(b)+40)=25860514
goto a
i:o=Fn35502(m,l1,25860458,0,-1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(b)+36)=25860458
goto a
h:l=Fn35502(m,l1,25860424,0,-1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
*_i32(a,uint32(b)+32)=25860424
goto a
g:j=Fn35502(m,l1,25860378,0,-1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(b)+28)=25860378
goto a
f:h=Fn35502(m,l1,25860346,0,-1)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(b)+24)=25860346
goto a
e:f=Fn35502(m,l1,25860324,0,-1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(b)+20)=25860324
goto a
d:d=Fn35502(m,l1,25860300,0,-1)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(b)+16)=25860300
goto a
}
b:return
}
func Fn32983(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var r,c,s,t,u,v,w,x,y,z,A,f,B,i,C,D int32
var E,F,g,G,H,d,I,J,K,L,N,h,O,j,k,P int32
var Q,R,S int32
var b,l,e,n float64
var o,p,q int64
_,_,_=K,P,R
r=m.G0
c=r+ -64
m.G0=c
s= *_i32(a,uint32(l5))
if 0<s{goto b
}
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+36)
b=m.T0[u].(func(*base.Module,int32,float64)float64)(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if base.F64_eq(base.F64_abs(b),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto e
}
f= *_i32(a,uint32(l0)+8)
if base.F64_eq(base.F64_floor(b),b)!=0{goto f
}
if f==0{goto c
}
E= *_i32(a,uint32(l0)+4)
Fn32969(m,f,b,l2,E+l3,l4,l5)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=c- -64
return
a:return
e:w= *_i32(a,uint32(l0)+8)
x=Fn32970(m,w,math.Float64frombits(uint64(0x7ff0000000000000)))
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+4)
Fn33080(m,x,b,l2,z+l3,l4,l5)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
c:g= *_i32(a,uint32(l0)+12)
if g==0{goto b
}
G=2
*_u16(a,uint32(c)+4)=uint16(G)
*_i32(a,uint32(c))=26254004
H=m.G0
d=H-16
m.G0=d
*_i32(a,uint32(d)+12)=0
*_i64(a,uint32(d)+4)=4294967295
*_i32(a,uint32(d))=25842244
I= *_i32(a,uint32(g))
J= *_i32(a,uint32(I)+32)
K=m.T0[J].(func(*base.Module,int32,float64,int32,int32)int32)(m,g,b,c,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
m.G0=d+16
N= *_i32(a,uint32(l0)+4)
h=0
O= *_i32(a,uint32(c)+8)
j=int32(*_i16(a,uint32(c)+4))
if j<h{goto g
}
k=j>>5
h:P=Fn35558(m,l2,N+l3,h,c,h,k)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn35521(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
f:if f==0{goto c
}
B=Fn34592(m,b)
a=m.M
if B!=0{goto i
}
l=float64(-1.8014398509481984e+16)
if base.F64_lt(b,l)!=0{e=l
goto d
}
if base.F64_gt(b,float64(1.8014398509481984e+16))==0{e=b
goto d
}
e=float64(1.8014398509481984e+16)
d:i=base.F64_lt(e,float64(0))
if i!=0{goto j
}
n=e
k:o=base.I64_trunc_sat_f64_s(base.F64_floor(n))
if i!=0{goto l
}
p=o
m:q=p
n:C= *_i32(a,uint32(l0)+4)
Fn32966(m,f,q,l2,C+l3,l4,l5)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
i:q=0
goto n
j:n=base.F64_neg(e)
goto k
l:p=0-o
goto m
g:k=O
goto h
}
func Fn33551(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,as,at,C,au,D,v,E,f,w,F,G,H,o,av,x int32
var I,aw,J,ax,b,K,p,L,N,ay,O,az,c,aA,P,aB int32
var aC,aD,i,j,Q,R,d,q,S,T,U,aE,V,aF,aG,y int32
var W,X,Y,aH,Z,aI,aJ,r,g,aK,aa,aL,aM,aN,k,l int32
var ab,ac,e,s,ad,ae,af,aO,ag,aP,aQ,z,ah,ai,aj,aR int32
var ak,aS,aT,t,h,al,aU,aV,am,an,ao,ap,A,aW,aq,B int32
var ar,u int32
n=0
as= *_i32(a,uint32(l0)+8)
at= *_i32(a,uint32(l0)+4)
C=as-at
au= *_i32(a,uint32(l1)+8)
D=int32(*_i16(a,uint32(l1)+4))
if D<n{goto m
}
v=D>>5
n:if C<v{goto o
}
E=v
p:if E<=0{u=n
goto g
}
f=n
w=n
q:F=65535
G= *_i32(a,uint32(l0)+4)
H=f+G
o= *_i32(a,uint32(l0))
av= *_i32(a,uint32(o)+8)
x=int32(*_i16(a,uint32(o)+4))
if x<0{goto r
}
I=x>>5
s:if uint32(H)<uint32(I){goto t
}
b=F
u:K= *_i32(a,uint32(l1)+8)
p=int32(*_i16(a,uint32(l1)+4))
L=p>>5
if p<0{goto v
}
N=L
w:if uint32(f)<uint32(N){goto x
}
c=F
y:if l2==0{goto h
}
if c==b{goto h
}
if uint32(b)<=55295{goto z
}
if uint32(b)<=65535{goto A
}
if 1114111<uint32(b){i=3596
goto c
}
if 919551<uint32(b){i=13540
goto c
}
aC=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[256])))
aD=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+aC<<1)+uint32(_consts[257])))
i=b&31+aD<<2
c:j=int32(*_u16(a,uint32(i<<1)+uint32(_consts[257])))
if j&8==0{goto B
}
Q=int32(uint32(j)>>3)&8190
R=int32(*_i16(a,uint32(Q)+uint32(_consts[258])))
if 0<=R{goto i
}
if b==73{goto C
}
if b!=304{goto i
}
g=105
a:if uint32(c)<=55295{goto D
}
if uint32(c)<=65535{goto E
}
if 1114111<uint32(c){k=3596
goto d
}
if 919551<uint32(c){k=13540
goto d
}
aM=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[256])))
aN=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+aM<<1)+uint32(_consts[257])))
k=c&31+aN<<2
d:l=int32(*_u16(a,uint32(k<<1)+uint32(_consts[257])))
if l&8==0{goto F
}
ab=int32(uint32(l)>>3)&8190
ac=int32(*_i16(a,uint32(ab)+uint32(_consts[258])))
if 0<=ac{goto j
}
if c==73{goto G
}
if c!=304{goto j
}
h=105
b:if g!=h{u=f
goto g
}
al=int32(*_i16(a,uint32(l1)+4))
aU= *_i32(a,uint32(l1)+8)
aV= *_i32(a,uint32(l0)+4)
am=al
an=aU
ao=al>>5
ap=aV
H:A=f+1
aW= *_i32(a,uint32(l0)+8)
aq=aW-ap
if am<0{goto I
}
B=ao
J:if aq<B{goto K
}
ar=B
L:if A<ar{f=A
w=w+2
goto q
}
u=A
g:return u
m:v=au
goto n
o:E=C
goto p
r:I=av
goto s
t:aw= *_i32(a,uint32(o)+16)
if x&2!=0{goto M
}
J=aw
N:ax=int32(*_u16(a,uint32(H<<1+J)))
b=ax
goto u
M:J=o+6
goto N
v:N=K
goto w
x:ay= *_i32(a,uint32(l1)+16)
if p&2!=0{goto O
}
O=ay
P:az=int32(*_u16(a,uint32(O+w)))
c=az
goto y
O:O=l1+6
goto P
h:if c!=b{u=f
goto g
}
am=p
an=K
ao=L
ap=G
goto H
e:g=r
goto a
z:aA=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[257])))
i=b&31+aA<<2
goto c
A:if uint32(b)<56320{goto Q
}
P=0
R:aB=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+P)+uint32(_consts[257])))
i=b&31+aB<<2
goto c
Q:P=640
goto R
B:if j&2==0{r=b
goto e
}
g=b+base.I32_extend16_s(j)>>7
goto a
i:d=R&65535
if d&512!=0{r=b
goto e
}
q=Q+26021906
if d&16!=0{goto S
}
S=0
T:if S==0{goto U
}
T=int32(*_u8(a,uint32(d&15)+uint32(_consts[259])))
U=0
if d&256==U{goto V
}
V=q+T<<2
aF=int32(*_u16(a,uint32(V)))
aG=int32(*_u16(a,uint32(V)+2))
y=aF<<16|aG
W:if d&1024!=0{goto X
}
W=y
Y:g=W+b
goto a
C:g=305
goto a
k:Y=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(X)%32))^int64(int32(-1)))&d)+uint32(_consts[259])))
if d&256==0{goto Z
}
Z=q+Y<<2
aI=int32(*_u16(a,uint32(Z)))
aJ=int32(*_u16(a,uint32(Z)+2))
r=aI<<16|aJ
goto e
aa:if d&1==0{r=b
goto e
}
X=0
goto k
S:S=j&2
goto T
U:if d&2==0{goto aa
}
X=1
goto k
V:aE=int32(*_u16(a,uint32(q+T<<1)))
y=aE
goto W
X:W=U-y
goto Y
Z:aH=int32(*_u16(a,uint32(q+Y<<1)))
g=aH
goto a
f:h=t
goto b
D:aK=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[257])))
k=c&31+aK<<2
goto d
E:if uint32(c)<56320{goto ab
}
aa=0
ac:aL=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+aa)+uint32(_consts[257])))
k=c&31+aL<<2
goto d
ab:aa=640
goto ac
F:if l&2==0{t=c
goto f
}
h=c+base.I32_extend16_s(l)>>7
goto b
j:e=ac&65535
if e&512!=0{t=c
goto f
}
s=ab+26021906
if e&16!=0{goto ad
}
ad=0
ae:if ad==0{goto af
}
ae=int32(*_u8(a,uint32(e&15)+uint32(_consts[259])))
af=0
if e&256==af{goto ag
}
ag=s+ae<<2
aP=int32(*_u16(a,uint32(ag)))
aQ=int32(*_u16(a,uint32(ag)+2))
z=aP<<16|aQ
ah:if e&1024!=0{goto ai
}
ah=z
aj:h=ah+c
goto b
G:h=305
goto b
l:aj=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(ai)%32))^int64(int32(-1)))&e)+uint32(_consts[259])))
if e&256==0{goto ak
}
ak=s+aj<<2
aS=int32(*_u16(a,uint32(ak)))
aT=int32(*_u16(a,uint32(ak)+2))
t=aS<<16|aT
goto f
al:if e&1==0{t=c
goto f
}
ai=0
goto l
ad:ad=l&2
goto ae
af:if e&2==0{goto al
}
ai=1
goto l
ag:aO=int32(*_u16(a,uint32(s+ae<<1)))
z=aO
goto ah
ai:ah=af-z
goto aj
ak:aR=int32(*_u16(a,uint32(s+aj<<1)))
h=aR
goto b
I:B=an
goto J
K:ar=aq
goto L
}
func Fn34269(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,u,k,b,l,c,v,n,o,d,e,w,x,y,z,p int32
var q,f,A,r,s,g,h,B,C,D,E,t,i int32
j=0
u= *_i32(a,uint32(l3))
if j<u{i=j
goto b
}
k= *_i32(a,uint32(l0)+4)
if l1<=k{i=1
goto b
}
if l2!=0{goto h
}
b=l1+k
i:if b<=l1{goto c
}
if b<=0{goto c
}
l= *_i32(a,uint32(l0)+52)
c=Fn34278(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{goto c
}
if l<0{goto d
}
n=l+1
o= *_i32(a,uint32(l0)+4)
if n<o{goto j
}
d=o
k:if d<b{goto l
}
e=b
m:if e==0{goto d
}
w= *_i32(a,uint32(l0))
base.MemoryCopy(m,c,w,e)
d:x=int32(*_u8(a,uint32(l0)+8))
if x!=0{goto n
}
o:p=1
*_u8(a,uint32(l0)+8)=uint8(p)
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
return p
b:return i
c:if l1<=0{goto e
}
q= *_i32(a,uint32(l0)+52)
f=Fn34278(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if f==0{goto e
}
if q<0{goto f
}
r=q+1
s= *_i32(a,uint32(l0)+4)
if r<s{goto p
}
g=s
q:if g<l1{goto r
}
h=l1
s:if h==0{goto f
}
B= *_i32(a,uint32(l0))
base.MemoryCopy(m,f,B,h)
f:C=int32(*_u8(a,uint32(l0)+8))
if C!=0{goto t
}
g:t=1
*_u8(a,uint32(l0)+8)=uint8(t)
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=f
return t
h:b=l2
goto i
a:return 0
j:d=n
goto k
l:e=d
goto m
n:y= *_i32(a,uint32(l0))
Fn34280(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto o
e: *_i32(a,uint32(l3))=7
i=0
goto b
p:g=r
goto q
r:h=g
goto s
t:D= *_i32(a,uint32(l0))
Fn34280(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto g
goto g
}
func Fn34515(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,C,n,D,o,p,E,F,G,c,j,H,I,d,J,q int32
var K,r,s,k,t,u,L,l,v,w,N,x,O,y,P,e int32
var f,Q,g,z,R,S,A,T,B,U,V,h,i int32
b= *_i32(a,uint32(l0)+4)
C=int32(*_u16(a,uint32(b)+8))
if l1<C{i=1
goto a
}
if uint32(l1)<=65535{goto d
}
c= *_i32(a,uint32(b)+32)
j= *_i32(a,uint32(c)+4)
if uint32(l1)<=1114111{goto e
}
P= *_i32(a,uint32(c)+12)
e=j
f=P-1
b:Q=int32(*_u16(a,uint32(e+f<<1)))
g=Q
f:z=g&65535
R=int32(*_u16(a,uint32(b)+18))
if uint32(z)<uint32(R){i=1
goto a
}
S=int32(*_u16(a,uint32(b)+22))
if uint32(S)<=uint32(z){goto g
}
T= *_i32(a,uint32(b)+36)
B=T+g&65534
U=int32(*_u8(a,uint32(B)))
if U&128==0{h=1
goto c
}
V=int32(*_u16(a,uint32(B-2)))
h=base.B2i32(uint32(V)<256)
c:i=h
a:return i
d:n=1
D= *_i32(a,uint32(b)+40)
o=int32(*_u8(a,uint32(D+int32(uint32(l1)>>8))))
if o==0{h=n
goto c
}
if int32(1)<<(uint(int32(uint32(l1)>>5)&7)%32)&o==0{h=n
goto c
}
if l1&64512==55296{g=1
goto f
}
p= *_i32(a,uint32(b)+32)
E= *_i32(a,uint32(p))
F=int32(*_u16(a,uint32(E+int32(uint32(l1)>>5)&134217726)))
G= *_i32(a,uint32(p)+4)
e=G
f=F+l1&63
goto b
e:H= *_i32(a,uint32(c)+16)
if H<=l1{goto h
}
d= *_i32(a,uint32(c))
J=int32(*_u8(a,uint32(c)+22))
if J!=0{goto i
}
q=2040
j:K=int32(*_u16(a,uint32(d+l1>>14<<1+q)))
r=int32(*_i16(a,uint32(d+int32(uint32(l1)>>8)&62+K<<1)))
s=r&65535
k=int32(uint32(l1)>>4)
t=k&31
if 0<=r{goto k
}
l=1
v=2
w=d+s&32767<<(uint(l)%32)+k&24<<(uint(l)%32)+int32(uint32(t)>>(uint(v)%32))&6
N=int32(*_u16(a,uint32(w)))
x=k&7<<(uint(l)%32)
O=int32(*_u16(a,uint32(w+x)+2))
y=N<<(uint(x+v)%32)&196608|O
l:e=j
f=y+l1&15
goto b
h:I= *_i32(a,uint32(c)+12)
e=j
f=I-2
goto b
i:q=128
goto j
k:u=1
L=int32(*_u16(a,uint32(d+t<<(uint(u)%32)+s<<(uint(u)%32))))
y=L
goto l
g:A=g&65535
i=base.B2i32(uint32(A)<64513)|base.B2i32(A==65024)
goto a
}
func Fn34681(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,y,z,c,A,d,e,o,b,p,g,B,h,j,C,D int32
var q,E,F,r,G,H,s,I,k,t,u,l,n,v,J,K int32
var w,x,i int32
f=0
y= *_i32(a,uint32(l3))
if f<y{i=f
goto a
}
z= *_i32(a,uint32(l0)+224)
c= *_i32(a,uint32(z)+16)
A= *_i32(a,uint32(l0)+236)
d= *_i32(a,uint32(c+A<<2))
if l2<d{goto b
}
e=d
c:if e<=0{i=d
goto a
}
o=e&3
if 4<=uint32(e){goto d
}
t=f
e:u=t<<2
l=l1+u
n=u+c+4
v=o
f:J= *_i32(a,uint32(l0)+236)
K= *_i32(a,uint32(n+J<<2))
*_i32(a,uint32(l))=K
w=4
x=v-1
if x!=0{l=l+w
n=n+w
v=x
goto f
}
i=d
a:return i
b: *_i32(a,uint32(l3))=15
e=l2
goto c
d:b=0
p=f
g:g=l1+b
B= *_i32(a,uint32(l0)+236)
h=2
j=4
C= *_i32(a,uint32(c+(b+B<<(uint(h)%32))+j))
*_i32(a,uint32(g))=C
D= *_i32(a,uint32(l0)+236)
q=8
E= *_i32(a,uint32(c+(b+D<<(uint(h)%32))+q))
*_i32(a,uint32(g+j))=E
F= *_i32(a,uint32(l0)+236)
r=12
G= *_i32(a,uint32(c+(b+F<<(uint(h)%32))+r))
*_i32(a,uint32(g+q))=G
H= *_i32(a,uint32(l0)+236)
s=16
I= *_i32(a,uint32(c+(b+H<<(uint(h)%32))+s))
*_i32(a,uint32(g+r))=I
k=p+j
if e&2147483644!=k{b=b+s
p=k
goto g
}
if o==0{i=d
goto a
}
t=k
goto e
}
func Fn34947(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aD,b,T,q,aE,r,U,aF,V,aG,i,s,aH,c,aI,W int32
var t,j,X,Y,u,Z,aa,ab,v,ac,w,x,aJ,aK,y,aL int32
var z,ad,aM,ae,aN,k,A,aO,d,aP,af,B,l,ag,ah,C int32
var ai,aj,ak,D,al,E,F,aQ,aR,G,am,n,H,aS,o,aT int32
var I,J,aU,f,an,K,ao,aV,L,p,N,ap,aq,ar,e,aW int32
var as,O,aX,g,aY,P,Q,at,au,R,av,S,aw,ax,ay,az int32
var aA,h,aB,aC,aZ,a0,a1,a2 int32
_,_,_,_=aJ,aQ,aZ,a1
aD=m.G0
b=aD-128
m.G0=b
T=65535
q= *_i32(a,uint32(l1))
aE= *_i32(a,uint32(l0)+8)
r=int32(*_i16(a,uint32(l0)+4))
if r<0{goto e
}
U=r>>5
f:if uint32(q)<uint32(U){goto g
}
i=T
h:s=q+1
aH=m.G0
c=aH-16
m.G0=c
aI= *_i32(a,uint32(l0)+8)
W=int32(*_u16(a,uint32(l0)+4))
t=base.I32_extend16_s(W)
if t<0{goto i
}
j=t>>5
j:if s<j{goto k
}
X=j
l:Y=0
if Y<=s{goto m
}
u=Y
n:if W&17==0{goto o
}
p:w= -2
x=l0+6
b: *_i32(a,uint32(c)+12)=x+u<<1
aJ=Fn35510(m,b- -64,0,c+12,w)
a=m.M
aK= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=aK
m.G0=c+16
y= *_i32(a,uint32(l2))
aL= *_i32(a,uint32(l0)+8)
z=int32(*_i16(a,uint32(l0)+4))
if z<0{goto q
}
ad=z>>5
r:if uint32(y)<uint32(ad){goto s
}
k=T
t:A=y+1
aO=m.G0
d=aO-16
m.G0=d
aP= *_i32(a,uint32(l0)+8)
af=int32(*_u16(a,uint32(l0)+4))
B=base.I32_extend16_s(af)
if B<0{goto u
}
l=B>>5
v:if A<l{goto w
}
ag=l
x:ah=0
if ah<=A{goto y
}
C=ah
z:if af&17==0{goto A
}
B:E= -2
F=l0+6
c: *_i32(a,uint32(d)+12)=F+C<<1
aQ=Fn35510(m,b,0,d+12,E)
a=m.M
aR= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+8)=aR
m.G0=d+16
G=int32(*_i16(a,uint32(b)+68))
am=int32(*_u16(a,uint32(b)+4))
if am&1!=0{goto C
}
n=b- -64
H=0
aS= *_i32(a,uint32(b)+72)
if G<H{goto D
}
o=G>>5
E:aT= *_i32(a,uint32(b)+16)
I=base.I32_extend16_s(am)
if I&2!=0{goto F
}
J=aT
G:aU= *_i32(a,uint32(b)+8)
if I<0{goto H
}
f=I>>5
I:an=0
if an<f{goto J
}
K=an
K:ao=int32(*_u16(a,uint32(n)+4))
if ao&1!=0{h=255
goto a
}
aV= *_i32(a,uint32(n)+8)
L=base.I32_extend16_s(ao)
if L<0{goto L
}
p=L>>5
M:if H<p{goto N
}
N=p
O:ap=p-N
if o<ap{goto P
}
aq=ap
Q:ar=0
if ar<=o{goto R
}
e=ar
S:if J==0{goto T
}
aW= *_i32(a,uint32(n)+16)
as=f&(f>>31)<<1
O=J+as
if K<0{goto U
}
g=K
V:aY=base.B2i32(e<g)
P=base.B2i32(g<e)-aY
if e<g{goto W
}
Q=g
X:if Q<=0{h=P
goto a
}
if L&2!=0{goto Y
}
at=aW
Z:au=N<<1+at
if au==O{h=P
goto a
}
R=au
av=Q+1
S=O
aa:aw=int32(*_u16(a,uint32(R)))
ax=int32(*_u16(a,uint32(S)))
if aw==ax{goto ab
}
h=int32(uint32(aw-ax)>>15)|1
a:aB=base.I32_extend8_s(h)
ac:aC=aB
ad:aZ=Fn35521(m,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto d
}
a1=Fn35521(m,b- -64)
a=m.M
a2=m.ExcPending
if a2!=0{goto d
}
m.G0=b+128
return aC
e:U=aE
goto f
g:aF= *_i32(a,uint32(l0)+16)
if r&2!=0{goto ae
}
V=aF
af:aG=int32(*_u16(a,uint32(q<<1+V)))
i=aG
goto h
ae:V=l0+6
goto af
i:j=aI
goto j
k:X=s
goto l
m:u=X
goto n
o:Z=j-u
if i<Z{goto ag
}
aa=Z
ah:ab=0
if ab<=i{goto ai
}
v=ab
aj:if t&2!=0{goto ak
}
ac= *_i32(a,uint32(l0)+16)
if ac!=0{w=v
x=ac
goto b
}
goto p
ag:aa=i
goto ah
ai:v=aa
goto aj
ak:w=v
x=l0+6
goto b
q:ad=aL
goto r
s:aM= *_i32(a,uint32(l0)+16)
if z&2!=0{goto al
}
ae=aM
am:aN=int32(*_u16(a,uint32(y<<1+ae)))
k=aN
goto t
al:ae=l0+6
goto am
u:l=aP
goto v
w:ag=A
goto x
y:C=ag
goto z
A:ai=l-C
if k<ai{goto an
}
aj=ai
ao:ak=0
if ak<=k{goto ap
}
D=ak
aq:if B&2!=0{goto ar
}
al= *_i32(a,uint32(l0)+16)
if al!=0{E=D
F=al
goto c
}
goto B
an:aj=k
goto ao
ap:D=aj
goto aq
ar:E=D
F=l0+6
goto c
C:aC=(G^ -1)&1
goto ad
D:o=aS
goto E
F:J=b+6
goto G
H:f=aU
goto I
J:K=f
goto K
L:p=aV
goto M
N:N=H
goto O
P:aq=o
goto Q
R:e=aq
goto S
T:aB=base.I32_extend8_s(base.B2i32(e!=0))
goto ac
U:aX=Fn35766(m,O+as)
a=m.M
g=aX
goto V
W:Q=e
goto X
Y:at=n+6
goto Z
ab:ay=2
az=1
aA=av-az
if az<aA{R=R+ay
av=aA
S=S+ay
goto aa
}
h=P
goto a
d:return 0
}
func Fn35058(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,k,c,v,h,d,w,x,D,l,n,E,y,o,g int32
var i,p,z,q,F,A,G,r,s,b,e,f,B,C,j,H int32
t=0
u=int32(*_u8(a,uint32(l1)))
if u==t{j=l0
goto b
}
k=l1
c=u
v=t
h=l0
h:d=k+1
if base.I32_extend8_s(c)<0{goto d
}
w=1
x=int32(*_u8(a,uint32(c&255)+uint32(_consts[260])))
switch x{case 0:goto d
case 1:goto i
case 2:b=d
e=c
f=w
goto a
default:}
b=d
e=x
f=0
a: *_u8(a,uint32(h))=uint8(e)
B=h+1
C=int32(*_u8(a,uint32(b)))
if C!=0{k=b
c=C
v=f
h=B
goto h
}
j=B
b:H=0
*_u8(a,uint32(j))=uint8(H)
return l0
c:b=g
e=i
f=s
goto a
j:s=1
goto c
e:if o&255==0{j=h
goto b
}
g=k+2
i=o
k:if base.I32_extend8_s(i)<0{goto f
}
p=0
z=int32(*_u8(a,uint32(i&255)+uint32(_consts[260])))
switch z{case 0:goto f
case 1:goto l
case 2:goto j
default:b=g
e=z
f=p
goto a
}
i:if v&255!=0{b=d
e=c
f=w
goto a
}
l=0
n=int32(*_i8(a,uint32(d)))
if n<l{b=d
e=c
f=l
goto a
}
E=int32(*_u8(a,uint32(n)+uint32(_consts[260])))
y=1
if uint32(y)<uint32((E-y)&255){b=d
e=c
f=l
goto a
}
o=n
goto e
d:D=int32(*_u8(a,uint32(d)))
o=D
goto e
m:j=h
goto b
g:if r&255!=0{g=g+1
i=r
goto k
}
goto m
f:G=int32(*_u8(a,uint32(g)))
r=G
goto g
l:q=int32(*_i8(a,uint32(g)))
if q<0{s=p
goto c
}
F=int32(*_u8(a,uint32(q)+uint32(_consts[260])))
A=1
if uint32((F-A)&255)<=uint32(A){r=q
goto g
}
s=p
goto c
}
func Fn35673(m*base.Module)int32{a:=m.M
var H,c,I,J,K,p,q,r,s,t,L,u,d,i,N,v int32
var e,j,w,b,O,P,Q,R,k,S,x,T,l,U,y,f int32
var z,V,W,n,A,B,C,D,E,X,F,g,o,Y,G,h int32
var Z,aa,ab int32
H=m.G0
c=H-16
m.G0=c
I= *(*int32)(unsafe.Add(a,_consts[261]))
if I!=0{goto f
}
g: *(*int32)(unsafe.Add(a,_consts[262]))=0
m.G0=c+16
return 1
f:Fn35368(m,28252868)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[261]))
if K==0{goto b
}
h: *_i32(a,uint32(c)+12)= -1
p= *(*int32)(unsafe.Add(a,_consts[261]))
q=c+12
r= *_i32(a,uint32(q))
s=r+1
t= *_i32(a,uint32(p)+28)
if t<=s{goto i
}
L= *_i32(a,uint32(p))
u=12
d=L+r*u+u
i=s
j:N= *_i32(a,uint32(d))
if 0<=N{goto k
}
v=i+1
if v<t{d=d+12
i=v
goto j
}
e=0
c:if e==0{goto b
}
j=e
w=0
l:b= *_i32(a,uint32(j)+4)
O= *_i32(a,uint32(b)+64)
if O==0{goto m
}
n=w
n:A= *(*int32)(unsafe.Add(a,_consts[261]))
B=c+12
C= *_i32(a,uint32(B))
D=C+1
E= *_i32(a,uint32(A)+28)
if E<=D{goto o
}
X= *_i32(a,uint32(A))
F=12
g=X+C*F+F
o=D
p:Y= *_i32(a,uint32(g))
if 0<=Y{goto q
}
G=o+1
if G<E{g=g+12
o=G
goto p
}
h=0
d:if h!=0{j=h
w=n
goto l
}
if n&255!=0{goto h
}
b:Z= *(*int32)(unsafe.Add(a,_consts[263]))
Fn37808(m,Z)
a=m.M
aa= *(*int32)(unsafe.Add(a,_consts[261]))
Fn35245(m,aa)
a=m.M
ab=m.ExcPending
if ab==0{*(*int32)(unsafe.Add(a,_consts[261]))=0
goto g
}
a:return 0
i:e=0
goto c
k: *_i32(a,uint32(q))=i
e=d
goto c
m:P= *(*int32)(unsafe.Add(a,_consts[261]))
Fn35261(m,P,j)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn35693(m,b+20)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
k= *_i32(a,uint32(b))
if k==0{goto e
}
if k==b+60{goto e
}
Fn34280(m,k)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e:x= *_i32(a,uint32(b)+4)
if x!=0{goto r
}
s:l= *_i32(a,uint32(b)+16)
if l!=0{goto t
}
u:y= *_i32(a,uint32(b)+12)
if y!=0{goto v
}
w:Fn34280(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
n=1
goto n
r:Fn34280(m,x)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto s
t:U= *_i32(a,uint32(l)+64)
*_i32(a,uint32(l)+64)=U-1
goto u
v:f=y
x:z= *_i32(a,uint32(f)+12)
if z!=0{f=z
goto x
}
V= *_i32(a,uint32(f)+64)
*_i32(a,uint32(f)+64)=V-1
goto w
o:h=0
goto d
q: *_i32(a,uint32(B))=o
h=g
goto d
}
func Fn35818(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,I,i,J,b,K,t,e,c,d,u,L,j,v,N,w int32
var x,O,P,y,k,l,z,Q,n,A,R,B,C,S,T,D int32
var o,p,U,V,W,E,q,f,X,r,F,s int32
var h,G,H int64
_=U
g=0
I=m.G0
i=I-16
m.G0=i
J= *_i32(a,uint32(l5))
if g<J{s=g
goto a
}
b= *_i32(a,uint32(l0)+60)
if l3!=0{goto b
}
if l4==0{goto b
}
*_i32(a,uint32(l5))=1
b:if l2<l1{goto f
}
K= *_i32(a,uint32(b)+8)
t=int32(*_i16(a,uint32(b)+4))
if t<0{goto g
}
e=t>>5
h:h=base.I64_extend_i32_s(e)
if l2<h{goto i
}
G=h
j:if 0<=l2{goto k
}
c=0
l:if l1<h{goto m
}
H=h
n:if 0<=l1{goto o
}
d=0
p:if d<e{goto q
}
l=d
r:if c<e{goto s
}
p=c
t:U=Fn35518(m,b,l,p-l,l3,0,l4)
a=m.M
V=m.ExcPending
if V!=0{goto u
}
*_i32(a,uint32(i)+12)=l3
W= *_i32(a,uint32(b)+8)
E=int32(*_u16(a,uint32(b)+4))
q=base.I32_extend16_s(E)
if q<0{goto v
}
f=q>>5
w:if E&17!=0{r=g
goto c
}
if q&2!=0{goto x
}
X= *_i32(a,uint32(b)+16)
r=X
c: *_i32(a,uint32(l0)+44)=f
*_i32(a,uint32(l0)+48)=r
*_i32(a,uint32(l0)+28)=f
*_i64(a,uint32(l0)+16)=base.I64_extend_i32_s(f)
F=f-e
*_i32(a,uint32(l0)+40)=F+p
s=F
a:m.G0=i+16
return s
f: *_i32(a,uint32(l5))=8
s=g
goto a
g:e=K
goto h
i:G=l2
goto j
k:c=base.I32_wrap_i64(G)
goto l
m:H=l1
goto n
o:d=base.I32_wrap_i64(H)
goto p
q:u=0
L= *_i32(a,uint32(b)+8)
j=int32(*_i16(a,uint32(b)+4))
if j<u{goto y
}
v=j>>5
z:if uint32(d)<uint32(v){goto A
}
y=u
B:k=y
d:l=k
goto r
y:v=L
goto z
A:if d<=0{goto C
}
N= *_i32(a,uint32(b)+16)
if j&2!=0{goto D
}
w=N
E:x=d<<1+w
O=int32(*_u16(a,uint32(x)))
if O&-1024!=56320{goto F
}
P=int32(*_u16(a,uint32(x-2)))
y=d-base.B2i32(P&64512==55296)
goto B
C:k=d
goto d
D:w=b+6
goto E
F:k=d
goto d
s:z=0
Q= *_i32(a,uint32(b)+8)
n=int32(*_i16(a,uint32(b)+4))
if n<z{goto G
}
A=n>>5
H:if uint32(c)<uint32(A){goto I
}
D=z
J:o=D
e:p=o
goto t
G:A=Q
goto H
I:if c<=0{goto K
}
R= *_i32(a,uint32(b)+16)
if n&2!=0{goto L
}
B=R
M:C=c<<1+B
S=int32(*_u16(a,uint32(C)))
if S&-1024!=56320{goto N
}
T=int32(*_u16(a,uint32(C-2)))
D=c-base.B2i32(T&64512==55296)
goto J
K:o=c
goto e
L:B=b+6
goto M
N:o=c
goto e
u:return 0
v:f=W
goto w
x:r=b+6
goto c
}
func Fn35971(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,n,o,p,q,g,r,c,s,e,d,t,u int32
var f,h,v,w,i,x,y,z int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
b=l-32
m.G0=b
n=int32(*(*uint8)(unsafe.Add(a,_consts[264])))
if n&1!=0{goto e
}
b:g= *_i32(a,uint32(l1)+64)
if g!=0{goto f
}
c= *_i32(a,uint32(l1)+60)
if c==0{goto c
}
s= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=s-1
e=c- -64
g:d= *_i32(a,uint32(e))
if d!=0{goto h
}
i:if l1!=d{goto c
}
t= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(e))=t
c:u= *_i32(a,uint32(l0))
f=Fn36052(m,u+12,l1)
a=m.M
if l1!=f{goto j
}
h=0
k:if h==0{goto l
}
Fn37790(m,8651386,9121030,1032,8481200)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:base.Wasm_trap_unreachable()
for{}
e:o= *_i32(a,uint32(l1)+20)
p= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+20)=p
*_i32(a,uint32(b)+16)=o
Fn36001(m,1,9825125,b+16)
a=m.M
q=m.ExcPending
if q==0{goto b
}
a:return
f:Fn35971(m,l0,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
h:if l1!=d{e=d+68
goto g
}
goto i
j:h=f
goto k
l:v=int32(*(*uint8)(unsafe.Add(a,_consts[264])))
if v&1!=0{goto m
}
n:Fn35972(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
m.G0=b+32
return
m:w= *_i32(a,uint32(l1))
if f!=0{goto o
}
i=8476251
p: *_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=w
*_i32(a,uint32(b))=l1
Fn36001(m,1,9764681,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto n
o:i=9844351
goto p
}
func Fn35984(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,j,f,b,g,h,i,n,o,p,q,r,c,k,l,d int32
var s int32
e=0
if l2==e{goto d
}
j=int32(*_u8(a,uint32(l2)))
if j==0{d=e
goto b
}
if l1<=0{d=e
goto b
}
f=l2
b=e
g=j
e:h=g&255
switch h-33{case 0,3,5,6,7,8,9,10,12,13,25,26,28,31,62,93:goto c
default:case 11:goto f
case 14:goto g
case 30:goto a
}
if base.B2i32(uint32(h-48)<10)|base.B2i32(uint32(h|32-97)<26)==0{goto a
}
c: *_u8(a,uint32(l0+b))=uint8(g)
c=b+1
h:k=f+1
l=int32(*_u8(a,uint32(k)))
if l==0{d=c
goto b
}
if c<l1{f=k
b=c
g=l
goto e
}
d=c
b:s=0
*_u8(a,uint32(l0+d))=uint8(s)
return d
d:return 0
a:i=l0+b
n=37
*_u8(a,uint32(i))=uint8(n)
o=int32(*_u8(a,uint32(f)))
p=int32(*_u8(a,uint32(int32(uint32(o)>>4))+uint32(_consts[265])))
*_u8(a,uint32(i+1))=uint8(p)
q=int32(*_u8(a,uint32(f)))
r=int32(*_u8(a,uint32(q&15)+uint32(_consts[265])))
*_u8(a,uint32(i+2))=uint8(r)
c=b+3
goto h
g:if 2<=uint32(l3){goto a
}
goto c
f:if l3&1==0{goto c
}
goto a
goto a
}
func Fn36178(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,b,d,u,f,v,j,B,k,e,w,l,x,g,y,n int32
var o,C,D,E,h,p,F,i,q,G,H,z,r,c int32
var s,t int64
_=C
A=m.G0
b=A-16
m.G0=b
d= -5
u= *_i32(a,uint32(l1)+388)
if u==0{goto f
}
v=u
g:j=v
h:if j==0{c=d
goto a
}
B= *_i32(a,uint32(j)+8)
if B==0{goto i
}
j:x= *_i32(a,uint32(l1)+388)
if x==0{goto k
}
y=x
l:n=y
m:if n==0{c=d
goto a
}
if l3-l2<=0{i= -231
goto b
}
o= *_i32(a,uint32(n)+8)
*_i32(a,uint32(b)+4)= -1
if o==0{goto c
}
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l2
C=Fn36271(m,o,b+8,b+4)
a=m.M
D=m.ExcPending
if D!=0{goto d
}
E= *_i32(a,uint32(b)+4)
if E<0{goto c
}
*_i32(a,uint32(l0)+40)=l3
*_i32(a,uint32(l0)+36)=l2
i= -219
b:if l4<=0{c=d
goto a
}
q= *_i32(a,uint32(l1)+388)
if q==0{c=d
goto a
}
G= *_i32(a,uint32(q)+12)
if G<l4{c=d
goto a
}
H= *_i32(a,uint32(q)+20)
z=92
r=H+l4*z
if r==z{c=d
goto a
}
*_i32(a,uint32(r-72))=l3
*_i32(a,uint32(r-76))=l2
c=i
a:m.G0=b+16
return c
f:f=Fn38022(m,24)
a=m.M
if f!=0{s=0
*_i64(a,uint32(f)+16)=s
*_i64(a,uint32(f)+8)=s
*_i64(a,uint32(f))=s
*_i32(a,uint32(l1)+388)=f
v=f
goto g
}
j=0
goto h
i:k=Fn36269(m,5)
a=m.M
if k<=0{goto e
}
e=Fn38022(m,16)
a=m.M
if e==0{goto e
}
*_i32(a,uint32(e)+8)=0
*_i32(a,uint32(e))=27933760
*_i32(a,uint32(e)+4)=k
w=Fn38024(m,k,4)
a=m.M
*_i32(a,uint32(e)+12)=w
if w!=0{goto n
}
Fn38023(m,e)
a=m.M
e:l=0
o:if l==0{c=d
goto a
}
*_i32(a,uint32(j)+8)=l
goto j
n:l=e
goto o
k:g=Fn38022(m,24)
a=m.M
if g!=0{t=0
*_i64(a,uint32(g)+16)=t
*_i64(a,uint32(g)+8)=t
*_i64(a,uint32(g))=t
*_i32(a,uint32(l1)+388)=g
y=g
goto l
}
n=0
goto m
c:h=Fn38022(m,8)
a=m.M
if h==0{i= -5
goto b
}
*_i32(a,uint32(h)+4)=l3
*_i32(a,uint32(h))=l2
p=Fn36272(m,o,h,l4)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if p==0{i=0
goto b
}
Fn38023(m,h)
a=m.M
i=p&(p>>31)
goto b
d:return 0
}
func Fn36188(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,aK,aL,aM,b,j,aN,p,aO,D,aP,aQ,aR,c,k,aS int32
var q,aT,E,F,aU,aV,aW,r,aX,G,H,I,J,aY,K,L int32
var N,O,s,P,Q,aZ,R,a0,S,a1,f,t,a2,T,a3,a4 int32
var a5,U,a6,a7,a8,d,l,a9,u,ba,V,W,bb,bc,bd,v int32
var be,X,Y,Z,aa,bf,ab,ac,ad,ae,w,af,ag,bg,ah,bh int32
var ai,bi,g,n,bj,bk,aj,ak,bl,bm,bn,e,o,bo,x,bp int32
var al,am,bq,br,bs,y,bt,an,ao,ap,aq,bu,ar,as,at,au int32
var z,av,aw,bv,ax,bw,ay,bx,h,A,by,az,aA,bz,aB,aC int32
var aD,aE,B,aF,aG,bA,aH,bB,aI,bC,i,aJ,bD int32
C=0
aK=m.G0
aL=m.G4
if aK-aL<65536{goto q
}
aM=m.G0
m.G0=aM-32
b=l0
j=C
e:aN= *_i32(a,uint32(b))
switch aN-3{case 0:goto r
case 1:goto f
case 2:goto s
case 3:goto t
case 4,5:goto u
default:i=j
}
a:aJ=i
v:bD=m.G0
m.G0=bD+32
return aJ
q:base.Wasm_trap_unreachable()
for{}
g:i=0
goto a
r:bz= *_i32(a,uint32(b)+12)
if bz<=0{i=j
goto a
}
aB= *_i32(a,uint32(l1)+128)
if aB!=0{goto w
}
aC=l1- -64
x:aD= *_i32(a,uint32(b)+40)
if aD!=0{goto y
}
aE=b+16
z:B=aE
aF=C
A:aG= *_i32(a,uint32(B))
bA= *_i32(a,uint32(l1)+52)
if bA<aG{goto B
}
aH= *_i32(a,uint32(aC+aG<<3))
bB= *_i32(a,uint32(aH)+4)
*_i32(a,uint32(aH)+4)=bB|65536
aI=aF+1
bC= *_i32(a,uint32(b)+12)
if aI<bC{B=B+4
aF=aI
goto A
}
goto g
s:a5= *_i32(a,uint32(b)+12)
U=0
a6=m.G0
a7=m.G4
if a6-a7<65536{goto C
}
a8=m.G0
m.G0=a8-32
d=a5
l=U
h:a9= *_i32(a,uint32(d))
switch a9-3{case 0:goto D
case 1:goto i
case 2:goto E
case 3:goto F
case 4,5:goto G
default:g=l
}
b:n=g
H:bj=m.G0
m.G0=bj+32
bk= *_i32(a,uint32(b)+16)
if bk!=3{i=n
goto a
}
if n!=0{i=n
goto a
}
aj= *_i32(a,uint32(b)+20)
if aj!=0{goto I
}
J:az=0
aA= *_i32(a,uint32(b)+24)
if aA!=0{b=aA
j=az
goto e
}
i=az
goto a
f:a4= *_i32(a,uint32(b)+12)
b=a4
goto e
t:a3= *_i32(a,uint32(b)+16)
if 15<a3{i=j
goto a
}
goto f
u:p=b
K:aO= *_i32(a,uint32(p)+12)
D=0
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto L
}
aR=m.G0
m.G0=aR-32
c=aO
k=D
j:aS= *_i32(a,uint32(c))
switch aS-3{case 0:goto M
case 1:goto k
case 2:goto N
case 3:goto O
case 4,5:goto P
default:f=k
}
c:t=f
Q:a2=m.G0
m.G0=a2+32
if t!=0{i=t
goto a
}
T= *_i32(a,uint32(p)+16)
if T!=0{p=T
goto K
}
goto g
L:base.Wasm_trap_unreachable()
for{}
l:f=0
goto c
M:aY= *_i32(a,uint32(c)+12)
if aY<=0{f=k
goto c
}
K= *_i32(a,uint32(l1)+128)
if K!=0{goto R
}
L=l1- -64
S:N= *_i32(a,uint32(c)+40)
if N!=0{goto T
}
O=c+16
U:s=O
P=D
V:Q= *_i32(a,uint32(s))
aZ= *_i32(a,uint32(l1)+52)
if aZ<Q{goto W
}
R= *_i32(a,uint32(L+Q<<3))
a0= *_i32(a,uint32(R)+4)
*_i32(a,uint32(R)+4)=a0|65536
S=P+1
a1= *_i32(a,uint32(c)+12)
if S<a1{s=s+4
P=S
goto V
}
goto l
N:aW= *_i32(a,uint32(c)+12)
r=Fn36188(m,aW,l1)
a=m.M
aX= *_i32(a,uint32(c)+16)
if aX!=3{f=r
goto c
}
if r!=0{f=r
goto c
}
G= *_i32(a,uint32(c)+20)
if G!=0{goto X
}
Y:I=0
J= *_i32(a,uint32(c)+24)
if J!=0{c=J
k=I
goto j
}
f=I
goto c
k:aV= *_i32(a,uint32(c)+12)
c=aV
goto j
O:aU= *_i32(a,uint32(c)+16)
if 15<aU{f=k
goto c
}
goto k
P:q=c
Z:aT= *_i32(a,uint32(q)+12)
E=Fn36188(m,aT,l1)
a=m.M
if E!=0{f=E
goto c
}
F= *_i32(a,uint32(q)+16)
if F!=0{q=F
goto Z
}
goto l
X:H=Fn36188(m,G,l1)
a=m.M
if H!=0{f=H
goto c
}
goto Y
R:L=K
goto S
T:O=N
goto U
W:t= -208
goto Q
C:base.Wasm_trap_unreachable()
for{}
m:g=0
goto b
D:bf= *_i32(a,uint32(d)+12)
if bf<=0{g=l
goto b
}
ab= *_i32(a,uint32(l1)+128)
if ab!=0{goto aa
}
ac=l1- -64
ab:ad= *_i32(a,uint32(d)+40)
if ad!=0{goto ac
}
ae=d+16
ad:w=ae
af=U
ae:ag= *_i32(a,uint32(w))
bg= *_i32(a,uint32(l1)+52)
if bg<ag{goto af
}
ah= *_i32(a,uint32(ac+ag<<3))
bh= *_i32(a,uint32(ah)+4)
*_i32(a,uint32(ah)+4)=bh|65536
ai=af+1
bi= *_i32(a,uint32(d)+12)
if ai<bi{w=w+4
af=ai
goto ae
}
goto m
E:bd= *_i32(a,uint32(d)+12)
v=Fn36188(m,bd,l1)
a=m.M
be= *_i32(a,uint32(d)+16)
if be!=3{g=v
goto b
}
if v!=0{g=v
goto b
}
X= *_i32(a,uint32(d)+20)
if X!=0{goto ag
}
ah:Z=0
aa= *_i32(a,uint32(d)+24)
if aa!=0{d=aa
l=Z
goto h
}
g=Z
goto b
i:bc= *_i32(a,uint32(d)+12)
d=bc
goto h
F:bb= *_i32(a,uint32(d)+16)
if 15<bb{g=l
goto b
}
goto i
G:u=d
ai:ba= *_i32(a,uint32(u)+12)
V=Fn36188(m,ba,l1)
a=m.M
if V!=0{g=V
goto b
}
W= *_i32(a,uint32(u)+16)
if W!=0{u=W
goto ai
}
goto m
ag:Y=Fn36188(m,X,l1)
a=m.M
if Y!=0{g=Y
goto b
}
goto ah
aa:ac=ab
goto ab
ac:ae=ad
goto ad
af:n= -208
goto H
I:ak=0
bl=m.G0
bm=m.G4
if bl-bm<65536{goto aj
}
bn=m.G0
m.G0=bn-32
e=aj
o=ak
n:bo= *_i32(a,uint32(e))
switch bo-3{case 0:goto ak
case 1:goto o
case 2:goto al
case 3:goto am
case 4,5:goto an
default:h=o
}
d:A=h
ao:by=m.G0
m.G0=by+32
if A!=0{i=A
goto a
}
goto J
aj:base.Wasm_trap_unreachable()
for{}
p:h=0
goto d
ak:bu= *_i32(a,uint32(e)+12)
if bu<=0{h=o
goto d
}
ar= *_i32(a,uint32(l1)+128)
if ar!=0{goto ap
}
as=l1- -64
aq:at= *_i32(a,uint32(e)+40)
if at!=0{goto ar
}
au=e+16
as:z=au
av=ak
at:aw= *_i32(a,uint32(z))
bv= *_i32(a,uint32(l1)+52)
if bv<aw{goto au
}
ax= *_i32(a,uint32(as+aw<<3))
bw= *_i32(a,uint32(ax)+4)
*_i32(a,uint32(ax)+4)=bw|65536
ay=av+1
bx= *_i32(a,uint32(e)+12)
if ay<bx{z=z+4
av=ay
goto at
}
goto p
al:bs= *_i32(a,uint32(e)+12)
y=Fn36188(m,bs,l1)
a=m.M
bt= *_i32(a,uint32(e)+16)
if bt!=3{h=y
goto d
}
if y!=0{h=y
goto d
}
an= *_i32(a,uint32(e)+20)
if an!=0{goto av
}
aw:ap=0
aq= *_i32(a,uint32(e)+24)
if aq!=0{e=aq
o=ap
goto n
}
h=ap
goto d
o:br= *_i32(a,uint32(e)+12)
e=br
goto n
am:bq= *_i32(a,uint32(e)+16)
if 15<bq{h=o
goto d
}
goto o
an:x=e
ax:bp= *_i32(a,uint32(x)+12)
al=Fn36188(m,bp,l1)
a=m.M
if al!=0{h=al
goto d
}
am= *_i32(a,uint32(x)+16)
if am!=0{x=am
goto ax
}
goto p
av:ao=Fn36188(m,an,l1)
a=m.M
if ao!=0{h=ao
goto d
}
goto aw
ap:as=ar
goto aq
ar:au=at
goto as
au:A= -208
goto ao
w:aC=aB
goto x
y:aE=aD
goto z
B:aJ= -208
goto v
}
func Fn36207(m*base.Module,l0 int32)int32{a:=m.M
var aJ,aK,aL,b,u,o,aM,A,T,aN,aO,aP,aQ,c,v,p int32
var aR,B,U,aS,aT,V,W,aU,aV,aW,aX,aY,aZ,a0,C,a1 int32
var a2,a3,h,X,a4,D,Y,a5,Z,a6,a7,aa,a8,ab,ac,a9 int32
var ba,bb,bc,bd,d,w,q,be,E,ad,bf,bg,ae,af,bh,bi int32
var bj,bk,bl,bm,bn,F,bo,bp,bq,i,ag,br,G,ah,bs,ai int32
var bt,bu,aj,bv,bw,bx,by,bz,H,bA,bB,bC,bD,e,x,r int32
var bE,I,ak,bF,bG,al,am,bH,bI,bJ,bK,bL,bM,bN,J,bO int32
var bP,bQ,j,an,bR,K,ao,bS,ap,bT,bU,aq,bV,bW,k,ar int32
var bX,bY,bZ,f,y,s,b0,L,as,b1,b2,at,au,b3,b4,b5 int32
var b6,b7,b8,b9,N,ca,cb,cc,l,av,cd,O,aw,ce,ax,cf int32
var cg,ay,ch,P,az,ci,cj,ck,g,z,t,cl,Q,aA,cm,cn int32
var aB,aC,co,cp,cq,cr,cs,ct,cu,R,cv,cw,cx,n,aD,cy int32
var S,aE,cz,aF,cA,cB,aG,cC,aH,cD,cE,aI,cF int32
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto s
}
aL=m.G0
m.G0=aL-32
b=l0
u=0
m:o=0
aM= *_i32(a,uint32(b))
switch aM-4{case 0:goto g
case 1:goto t
case 2:goto u
case 3,4:goto v
case 5:goto w
default:k=o
}
a:aI=k|u
x:cF=m.G0
m.G0=cF+32
return aI
s:base.Wasm_trap_unreachable()
for{}
g:cE= *_i32(a,uint32(b)+12)
b=cE
goto m
y:ar= *_i32(a,uint32(b)+20)
if ar!=0{goto z
}
P=0
A:az= *_i32(a,uint32(b)+24)
if az!=0{goto B
}
aH=P
C:cD= *_i32(a,uint32(b)+12)
b=cD
u=aH|u
goto m
t:bz= *_i32(a,uint32(b)+16)
switch bz{case 0:goto D
default:goto g
case 3:goto y
}
w:ba= *_i32(a,uint32(b)+12)
bb=m.G0
bc=m.G4
if bb-bc<65536{goto E
}
bd=m.G0
m.G0=bd-32
d=ba
w=0
n:q=0
be= *_i32(a,uint32(d))
switch be-4{case 0:goto h
case 1:goto F
case 2:goto G
case 3,4:goto H
case 5:goto I
default:i=q
}
b:aj=i|w
J:bv=m.G0
m.G0=bv+32
if aj==0{k=o
goto a
}
bw= *_i32(a,uint32(b)+12)
bx=int32(*_u8(a,uint32(bw)+4))
if bx&8==0{k=1
goto a
}
by= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=by|64
aI=u|1
goto x
u:a9= *_i32(a,uint32(b)+16)
if 15<a9{k=o
goto a
}
goto g
v:A=b
T=o
K:aN= *_i32(a,uint32(A)+12)
aO=m.G0
aP=m.G4
if aO-aP<65536{goto L
}
aQ=m.G0
m.G0=aQ-32
c=aN
v=0
o:p=0
aR= *_i32(a,uint32(c))
switch aR-4{case 0:goto i
case 1:goto M
case 2:goto N
case 3,4:goto O
case 5:goto P
default:h=p
}
c:aa=h|v
Q:a8=m.G0
m.G0=a8+32
ab=aa|T
ac= *_i32(a,uint32(A)+16)
if ac!=0{A=ac
T=ab
goto K
}
k=ab
goto a
L:base.Wasm_trap_unreachable()
for{}
i:a7= *_i32(a,uint32(c)+12)
c=a7
goto o
R:X= *_i32(a,uint32(c)+20)
if X!=0{goto S
}
D=0
T:Y= *_i32(a,uint32(c)+24)
if Y!=0{goto U
}
Z=D
V:a6= *_i32(a,uint32(c)+12)
c=a6
v=Z|v
goto o
M:a0= *_i32(a,uint32(c)+16)
switch a0{case 0:goto W
default:goto i
case 3:goto R
}
P:aV= *_i32(a,uint32(c)+12)
aW=Fn36207(m,aV)
a=m.M
if aW==0{h=p
goto c
}
aX= *_i32(a,uint32(c)+12)
aY=int32(*_u8(a,uint32(aX)+4))
if aY&8==0{h=1
goto c
}
aZ= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=aZ|64
aa=v|1
goto Q
N:aU= *_i32(a,uint32(c)+16)
if 15<aU{h=p
goto c
}
goto i
O:B=c
U=p
X:aS= *_i32(a,uint32(B)+12)
aT=Fn36207(m,aS)
a=m.M
V=aT|U
W= *_i32(a,uint32(B)+16)
if W!=0{B=W
U=V
goto X
}
h=V
goto c
W:C= *_i32(a,uint32(c)+4)
if C&16!=0{h=p
goto c
}
if C&8!=0{h=1
goto c
}
*_i32(a,uint32(c)+4)=C|16
a1= *_i32(a,uint32(c)+12)
a2=Fn36207(m,a1)
a=m.M
a3= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=a3& -17
h=a2
goto c
S:a4=Fn36207(m,X)
a=m.M
D=a4
goto T
U:a5=Fn36207(m,Y)
a=m.M
Z=a5|D
goto V
E:base.Wasm_trap_unreachable()
for{}
h:bu= *_i32(a,uint32(d)+12)
d=bu
goto n
Y:ag= *_i32(a,uint32(d)+20)
if ag!=0{goto Z
}
G=0
aa:ah= *_i32(a,uint32(d)+24)
if ah!=0{goto ab
}
ai=G
ac:bt= *_i32(a,uint32(d)+12)
d=bt
w=ai|w
goto n
F:bn= *_i32(a,uint32(d)+16)
switch bn{case 0:goto ad
default:goto h
case 3:goto Y
}
I:bi= *_i32(a,uint32(d)+12)
bj=Fn36207(m,bi)
a=m.M
if bj==0{i=q
goto b
}
bk= *_i32(a,uint32(d)+12)
bl=int32(*_u8(a,uint32(bk)+4))
if bl&8==0{i=1
goto b
}
bm= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=bm|64
aj=w|1
goto J
G:bh= *_i32(a,uint32(d)+16)
if 15<bh{i=q
goto b
}
goto h
H:E=d
ad=q
ae:bf= *_i32(a,uint32(E)+12)
bg=Fn36207(m,bf)
a=m.M
ae=bg|ad
af= *_i32(a,uint32(E)+16)
if af!=0{E=af
ad=ae
goto ae
}
i=ae
goto b
ad:F= *_i32(a,uint32(d)+4)
if F&16!=0{i=q
goto b
}
if F&8!=0{i=1
goto b
}
*_i32(a,uint32(d)+4)=F|16
bo= *_i32(a,uint32(d)+12)
bp=Fn36207(m,bo)
a=m.M
bq= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=bq& -17
i=bp
goto b
Z:br=Fn36207(m,ag)
a=m.M
G=br
goto aa
ab:bs=Fn36207(m,ah)
a=m.M
ai=bs|G
goto ac
D:H= *_i32(a,uint32(b)+4)
if H&16!=0{k=o
goto a
}
if H&8!=0{k=1
goto a
}
*_i32(a,uint32(b)+4)=H|16
bA= *_i32(a,uint32(b)+12)
bB=m.G0
bC=m.G4
if bB-bC<65536{goto af
}
bD=m.G0
m.G0=bD-32
e=bA
x=0
p:r=0
bE= *_i32(a,uint32(e))
switch bE-4{case 0:goto j
case 1:goto ag
case 2:goto ah
case 3,4:goto ai
case 5:goto aj
default:j=r
}
d:aq=j|x
ak:bV=m.G0
m.G0=bV+32
bW= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=bW& -17
k=aq
goto a
af:base.Wasm_trap_unreachable()
for{}
j:bU= *_i32(a,uint32(e)+12)
e=bU
goto p
al:an= *_i32(a,uint32(e)+20)
if an!=0{goto am
}
K=0
an:ao= *_i32(a,uint32(e)+24)
if ao!=0{goto ao
}
ap=K
ap:bT= *_i32(a,uint32(e)+12)
e=bT
x=ap|x
goto p
ag:bN= *_i32(a,uint32(e)+16)
switch bN{case 0:goto aq
default:goto j
case 3:goto al
}
aj:bI= *_i32(a,uint32(e)+12)
bJ=Fn36207(m,bI)
a=m.M
if bJ==0{j=r
goto d
}
bK= *_i32(a,uint32(e)+12)
bL=int32(*_u8(a,uint32(bK)+4))
if bL&8==0{j=1
goto d
}
bM= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bM|64
aq=x|1
goto ak
ah:bH= *_i32(a,uint32(e)+16)
if 15<bH{j=r
goto d
}
goto j
ai:I=e
ak=r
ar:bF= *_i32(a,uint32(I)+12)
bG=Fn36207(m,bF)
a=m.M
al=bG|ak
am= *_i32(a,uint32(I)+16)
if am!=0{I=am
ak=al
goto ar
}
j=al
goto d
aq:J= *_i32(a,uint32(e)+4)
if J&16!=0{j=r
goto d
}
if J&8!=0{j=1
goto d
}
*_i32(a,uint32(e)+4)=J|16
bO= *_i32(a,uint32(e)+12)
bP=Fn36207(m,bO)
a=m.M
bQ= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bQ& -17
j=bP
goto d
am:bR=Fn36207(m,an)
a=m.M
K=bR
goto an
ao:bS=Fn36207(m,ao)
a=m.M
ap=bS|K
goto ap
z:bX=m.G0
bY=m.G4
if bX-bY<65536{goto as
}
bZ=m.G0
m.G0=bZ-32
f=ar
y=0
q:s=0
b0= *_i32(a,uint32(f))
switch b0-4{case 0:goto k
case 1:goto at
case 2:goto au
case 3,4:goto av
case 5:goto aw
default:l=s
}
e:ay=l|y
ax:ch=m.G0
m.G0=ch+32
P=ay
goto A
as:base.Wasm_trap_unreachable()
for{}
k:cg= *_i32(a,uint32(f)+12)
f=cg
goto q
ay:av= *_i32(a,uint32(f)+20)
if av!=0{goto az
}
O=0
aA:aw= *_i32(a,uint32(f)+24)
if aw!=0{goto aB
}
ax=O
aC:cf= *_i32(a,uint32(f)+12)
f=cf
y=ax|y
goto q
at:b9= *_i32(a,uint32(f)+16)
switch b9{case 0:goto aD
default:goto k
case 3:goto ay
}
aw:b4= *_i32(a,uint32(f)+12)
b5=Fn36207(m,b4)
a=m.M
if b5==0{l=s
goto e
}
b6= *_i32(a,uint32(f)+12)
b7=int32(*_u8(a,uint32(b6)+4))
if b7&8==0{l=1
goto e
}
b8= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=b8|64
ay=y|1
goto ax
au:b3= *_i32(a,uint32(f)+16)
if 15<b3{l=s
goto e
}
goto k
av:L=f
as=s
aE:b1= *_i32(a,uint32(L)+12)
b2=Fn36207(m,b1)
a=m.M
at=b2|as
au= *_i32(a,uint32(L)+16)
if au!=0{L=au
as=at
goto aE
}
l=at
goto e
aD:N= *_i32(a,uint32(f)+4)
if N&16!=0{l=s
goto e
}
if N&8!=0{l=1
goto e
}
*_i32(a,uint32(f)+4)=N|16
ca= *_i32(a,uint32(f)+12)
cb=Fn36207(m,ca)
a=m.M
cc= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=cc& -17
l=cb
goto e
az:cd=Fn36207(m,av)
a=m.M
O=cd
goto aA
aB:ce=Fn36207(m,aw)
a=m.M
ax=ce|O
goto aC
B:ci=m.G0
cj=m.G4
if ci-cj<65536{goto aF
}
ck=m.G0
m.G0=ck-32
g=az
z=0
r:t=0
cl= *_i32(a,uint32(g))
switch cl-4{case 0:goto l
case 1:goto aG
case 2:goto aH
case 3,4:goto aI
case 5:goto aJ
default:n=t
}
f:aG=n|z
aK:cC=m.G0
m.G0=cC+32
aH=aG|P
goto C
aF:base.Wasm_trap_unreachable()
for{}
l:cB= *_i32(a,uint32(g)+12)
g=cB
goto r
aL:aD= *_i32(a,uint32(g)+20)
if aD!=0{goto aM
}
S=0
aN:aE= *_i32(a,uint32(g)+24)
if aE!=0{goto aO
}
aF=S
aP:cA= *_i32(a,uint32(g)+12)
g=cA
z=aF|z
goto r
aG:cu= *_i32(a,uint32(g)+16)
switch cu{case 0:goto aQ
default:goto l
case 3:goto aL
}
aJ:cp= *_i32(a,uint32(g)+12)
cq=Fn36207(m,cp)
a=m.M
if cq==0{n=t
goto f
}
cr= *_i32(a,uint32(g)+12)
cs=int32(*_u8(a,uint32(cr)+4))
if cs&8==0{n=1
goto f
}
ct= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=ct|64
aG=z|1
goto aK
aH:co= *_i32(a,uint32(g)+16)
if 15<co{n=t
goto f
}
goto l
aI:Q=g
aA=t
aR:cm= *_i32(a,uint32(Q)+12)
cn=Fn36207(m,cm)
a=m.M
aB=cn|aA
aC= *_i32(a,uint32(Q)+16)
if aC!=0{Q=aC
aA=aB
goto aR
}
n=aB
goto f
aQ:R= *_i32(a,uint32(g)+4)
if R&16!=0{n=t
goto f
}
if R&8!=0{n=1
goto f
}
*_i32(a,uint32(g)+4)=R|16
cv= *_i32(a,uint32(g)+12)
cw=Fn36207(m,cv)
a=m.M
cx= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=cx& -17
n=cw
goto f
aM:cy=Fn36207(m,aD)
a=m.M
S=cy
goto aN
aO:cz=Fn36207(m,aE)
a=m.M
aF=cz|S
goto aP
}
func Fn36484(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,u,c,v,f,w,e,x,i,j,y,z,k,A,B,l int32
var b,g,n,C,o,p,D,E,q,F,G,H,I,J,K,r int32
var s,L,t,N,O,P,Q,R,S,T,d int32
h=0
u=m.G0
c=u-16
m.G0=c
if l1==h{d=h
goto a
}
if l0==0{d=38
goto a
}
if l0==0{goto c
}
v= *_i32(a,uint32(l0)+36)
f=v
d:if l1==0{goto e
}
w= *_i32(a,uint32(l1)+4)
e=w
f:if l0==0{goto g
}
x= *_i32(a,uint32(l0)+40)
i=x
h:j=f+e
y= *_i32(a,uint32(l0)+508)
z= *_i32(a,uint32(l0)+504)
k=m.T0[z].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,i,j*16800,y)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if k==0{d=17
goto a
}
*_i32(a,uint32(l0)+36)=j
*_i32(a,uint32(l0)+40)=k
B=int32(*_u8(a,uint32(l0)))
l=B|8
*_u8(a,uint32(l0))=uint8(l)
if e!=0{goto i
}
t=l
j:N=t&247
*_u8(a,uint32(l0))=uint8(N)
O=Fn36481(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
d=O
a:m.G0=c+16
return d
c:f=0
goto d
e:e=0
goto f
g:i=0
goto h
b:return 0
k:Q=int32(*_u8(a,uint32(l0)))
R=Q&247
*_u8(a,uint32(l0))=uint8(R)
S=Fn36462(m,l0,17,9429065)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
d=S
goto a
i:b=l1+88
g=f
n=e
l:if l0==0{goto m
}
C= *_i32(a,uint32(l0)+40)
o=C+g*16800
n:p=b+36
*_i32(a,uint32(c)+8)=p
D=Fn37997(m,p)
a=m.M
*_i32(a,uint32(c)+12)=D
E=int32(*_u16(a,uint32(b-76)))
q=b-32
F= *_i32(a,uint32(q))
G= *_i32(a,uint32(b))
H=Fn36490(m,l0,o,c+8,E,F,G)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H==0{goto k
}
J= *_i32(a,uint32(q))
if 2<=uint32(J){goto o
}
p:r=1
s=n-r
if s!=0{b=b+384
g=g+r
n=s
goto l
}
L=int32(*_u8(a,uint32(l0)))
t=L
goto j
m:o=0
goto n
o:K=1
*_u8(a,uint32(l0)+456)=uint8(K)
goto p
}
func Fn36786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,c,k,d,v,f,b,w,x,y,z,A,B,C,h int32
var g,l,n,D,E,o,F,G,p,q,r,s,t,u,H,i int32
e=Fn37997(m,l0)
a=m.M
j=e+l2
c=Fn38022(m,j+1)
a=m.M
if c==0{goto d
}
if e!=0{goto e
}
f:if l2!=0{goto g
}
h: *_i32(a,uint32(l3))=3499117
k=l3+3
d=0
v=m.G0
f=v-16
m.G0=f
*_i32(a,uint32(l4))=d
b=Fn36845(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b==0{goto i
}
x=Fn36846(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<0{goto b
}
z=Fn36847(m,b,c,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z<0{goto b
}
B=Fn36848(m,b,f,16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<0{goto b
}
h=d
g=k
j:l=1
n=int32(*_u8(a,uint32(f+h)))
D=int32(*_u8(a,uint32(n&15)+uint32(_consts[266])))
*_u8(a,uint32(g+l))=uint8(D)
E=int32(*_u8(a,uint32(int32(uint32(n)>>4))+uint32(_consts[266])))
*_u8(a,uint32(g))=uint8(E)
o=h+l
if o!=16{h=o
g=g+2
goto j
}
F=0
*_u8(a,uint32(k)+32)=uint8(F)
Fn36849(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=1
c:m.G0=f+16
Fn38023(m,c)
a=m.M
return i
d: *_i32(a,uint32(l4))=8402340
return 0
e:base.MemoryCopy(m,c,l0,e)
goto f
g:base.MemoryCopy(m,e+c,l1,l2)
goto h
a:return 0
i: *_i32(a,uint32(l4))=8402340
i=d
goto c
b:if b==0{goto k
}
p= *_i32(a,uint32(b)+8)
if p!=0{goto l
}
q= *_i32(a,uint32(b)+4)
if q==1{goto m
}
r=8546690
n:if q==2{goto o
}
s=r
p:t=s
q:u=t
r: *_i32(a,uint32(l4))=u
Fn36849(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
i=d
goto c
k:u=8402340
goto r
l:t=p
goto q
m:r=8795351
goto n
o:s=8911985
goto p
}
func Fn37256(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,h,d,t,k,u,v,w,H,b,x,f,y,I,z,g int32
var l,A,J,K,n,L,e,N,B,O,i,C,o,p,D,P int32
var E,j,F,Q,R,S,q,T,U,G,V,W,r,X,Y,Z int32
var c int32
s=0
h=m.G0
d=h+ -64
m.G0=d
t=9439340
if l2==s{goto e
}
k=Fn37997(m,t)
a=m.M
if k<=0{goto h
}
u=int32(*_u8(a,uint32(l2)))
if u==0{goto e
}
v=0
if v<k{goto i
}
w=v
j:H=int32(*(*uint8)(unsafe.Add(a,_consts[267])))
b=l2
x=u
k:if x&255!=H{goto g
}
if b==t{goto l
}
f=0
m:y=int32(*_u8(a,uint32(b+f)))
I=int32(*_u8(a,uint32(f)+uint32(_consts[267])))
if y!=I{goto g
}
if f==w-1{goto n
}
if y!=0{f=f+1
goto m
}
g=b
d:if g==0{goto o
}
e=Fn15461(m,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if e==0{goto p
}
i= *_i32(a,uint32(e))
if i!=0{goto q
}
r:if l0==0{goto c
}
F= *_i32(a,uint32(l0))
if F==0{goto c
}
Q= *_i32(a,uint32(e)+24)
R=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto c
}
*_i32(a,uint32(d)+32)=l2
q=0
Fn37099(m,l1,q,q,9766169,h+-32)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn15450(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=q
b:m.G0=d- -64
return c
e:g=s
goto d
h:g=l2
goto d
i:w=k
goto j
g:z=int32(*_u8(a,uint32(b)+1))
if z!=0{b=b+1
x=z
goto k
}
goto e
l:g=b
goto d
n:g=b
goto d
o:l=1
if l0==0{c=l
goto b
}
A= *_i32(a,uint32(l0))
if A==0{c=l
goto b
}
J=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{c=l
goto b
}
*_i32(a,uint32(d))=l2
n=0
Fn37099(m,l1,n,n,9766169,d)
a=m.M
L=m.ExcPending
if L==0{c=n
goto b
}
a:return 0
p: *_i32(a,uint32(d)+16)=l2
B=0
Fn37099(m,l1,B,B,9736397,h+-48)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c= -1
goto b
c:Fn15450(m,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=1
goto b
s:if l0==0{goto c
}
G= *_i32(a,uint32(l0)+12)
if G==0{goto c
}
V=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto c
}
*_i32(a,uint32(d)+48)=l2
r=0
Fn37099(m,l1,r,r,9766201,h+-16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn15450(m,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c=r
goto b
q:C=8947381
if i==C{goto t
}
if i==0{goto u
}
o=i
p=C
v:D=int32(*_u8(a,uint32(o)))
P=int32(*_u8(a,uint32(p)))
if D!=P{goto w
}
E=1
if D!=0{o=o+E
p=p+E
goto v
}
j=1
f:if j==0{goto s
}
goto r
t:j=1
goto f
u:j=0
goto f
w:j=0
goto f
}
func Fn37300(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,w,x,h,y,z,c,d,i,j,k,A,l,n,B int32
var b,f,C,D,E,F,G,H,e,I,J,K,o,L,g,p int32
var q,N,O,r,P,Q,R,S,s,t,T,U,V,W,X,Y int32
var Z,aa,ab int32
u=m.G0
v=m.G4
if u-v<65536{goto g
}
w=m.G0
m.G0=w-32
if l1!=1{goto h
}
h= *_i32(a,uint32(l0)+16)
if h==0{goto i
}
y= *_i32(a,uint32(h))
switch y-1{case 0,8:goto j
default:}
i:Fn16139(m,l0,11)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
b:ab=m.G0
m.G0=ab+32
return
g:base.Wasm_trap_unreachable()
for{}
c:goto b
h:Fn16139(m,l0,12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
j:c=0
if l0==c{b=c
goto d
}
d= *_i32(a,uint32(l0)+20)
if d<=0{b=c
goto d
}
i=1
j=d-i
*_i32(a,uint32(l0)+20)=j
k= *_i32(a,uint32(l0)+28)
if d!=i{goto k
}
l=c
l: *_i32(a,uint32(l0)+16)=l
n=k+j<<2
B= *_i32(a,uint32(n))
*_i32(a,uint32(n))=0
b=B
d:f= *_i32(a,uint32(b)+4)
if f==0{goto e
}
C= *_i32(a,uint32(f))
if C==0{goto e
}
D= *_i32(a,uint32(f)+8)
if D!=0{goto m
}
e:Fn16142(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn16175(m,9844351)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn16145(m,l0,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
m:e=Fn15087(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if e==0{goto n
}
o= *_i32(a,uint32(b)+4)
L= *_i32(a,uint32(o))
if 0<L{goto o
}
f:Fn16142(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn15088(m,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn16176(m,V)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn16145(m,l0,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn15092(m,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
k:A= *_i32(a,uint32(k+d<<2-8))
l=A
goto l
n:Fn16139(m,l0,15)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
Fn16142(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
o:g=0
p=o
q=0
p:N= *_i32(a,uint32(p)+8)
O= *_i32(a,uint32(N+g))
r=Fn15408(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn15094(m,e,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[16]))
m.T0[R].(func(*base.Module,int32))(m,r)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
s=q+1
t= *_i32(a,uint32(b)+4)
T= *_i32(a,uint32(t))
if s<T{g=g+4
p=t
q=s
goto p
}
goto f
goto f
}
func Fn37491(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){a:=m.M
var C,b,c,d,e,f,D,g,h,E,F,i,j,k,G,l int32
var H,I,n,o,J,K,p,L,N,q,r,O,P,s,t,u int32
var Q,v,R,S,w,x,T,U,y,z int32
var A,B int64
C=m.G0
b=C-16
m.G0=b
if l3!=0{c=l2
A=l3
d=l1
for{e=int32(*_u8(a,uint32(c)))
if l1!=0{f= *_i32(a,uint32(l0)+8)
D= *_i32(a,uint32(l0))
*_u8(a,uint32(b)+14)=uint8(e)
g=b+14
if g==0{i=0
}else{h=D^ -1^ -1
E=int32(*_u8(a,uint32(g)))
F= *_i32(a,uint32((E^h)&255<<2)+uint32(_consts[268]))
i=F^int32(uint32(h)>>8)^ -1
}
j= -1
k=i^j
*_i32(a,uint32(l0))=k
G= *_i32(a,uint32(l0)+4)
l=(G+k&255)*134775813+1
*_i32(a,uint32(l0)+4)=l
H=int32(uint32(l)>>24)
*_u8(a,uint32(b)+14)=uint8(H)
I= *_i32(a,uint32(l0)+8)
n=b+14
if n==0{p=0
}else{o=I^j^ -1
J=int32(*_u8(a,uint32(n)))
K= *_i32(a,uint32((J^o)&255<<2)+uint32(_consts[268]))
p=K^int32(uint32(o)>>8)^ -1
}
*_i32(a,uint32(l0)+8)=p^ -1
L=e^int32(uint32((f|2)*(f&65533^3))>>8)
*_u8(a,uint32(d))=uint8(L)
}else{*_u8(a,uint32(b)+15)=uint8(e)
N= *_i32(a,uint32(l0))
q=b+15
if q==0{s=0
}else{r=N^ -1^ -1
O=int32(*_u8(a,uint32(q)))
P= *_i32(a,uint32((O^r)&255<<2)+uint32(_consts[268]))
s=P^int32(uint32(r)>>8)^ -1
}
t= -1
u=s^t
*_i32(a,uint32(l0))=u
Q= *_i32(a,uint32(l0)+4)
v=(Q+u&255)*134775813+1
*_i32(a,uint32(l0)+4)=v
R=int32(uint32(v)>>24)
*_u8(a,uint32(b)+15)=uint8(R)
S= *_i32(a,uint32(l0)+8)
w=b+15
if w==0{y=0
}else{x=S^t^ -1
T=int32(*_u8(a,uint32(w)))
U= *_i32(a,uint32((T^x)&255<<2)+uint32(_consts[268]))
y=U^int32(uint32(x)>>8)^ -1
}
*_i32(a,uint32(l0)+8)=y^ -1
}
z=1
B=A-1
if B!=0{c=c+z
A=B
d=d+z
continue
}
break
break
}
}else{}
m.G0=b+16
return
}
func Fn37584(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,c,z,A,k,b,B,d,l,g,i,j,n,C,e,o int32
var p,q,r,s,t,u,v,w,D,E,h int32
var f,x int64
y=m.G0
c=y-32
m.G0=c
z= *_i32(a,uint32(l0)+16)
if z!=23681{goto d
}
e: *_i32(a,uint32(l0)+16)=23681
k= *_i32(a,uint32(l0))
if k==0{goto f
}
d=k
g: *_i64(a,uint32(d)+48)=0
l=8
g=1
i= *_i32(a,uint32(l2)+12)
if 4<uint32(i){e=g
goto a
}
j= *_i32(a,uint32(l2)+16)
if 4<uint32(j){e=g
goto a
}
if 4<uint32(i+j){e=g
goto a
}
n= *_i32(a,uint32(l2)+20)
if 4<uint32(n){e=g
goto a
}
C=(n*5+j)*9+i
*_u8(a,uint32(d+56))=uint8(C)
e=0
a:if e!=0{h=l
goto b
}
o= *_i32(a,uint32(l2))
if uint32(o)<4096{h=l
goto b
}
*_i64(a,uint32(d)+61)= -1
p=1
q=o-p
r=int32(uint32(q)>>2)|q
s=int32(uint32(r)>>3)|r
t=int32(uint32(s)>>4)|s
u=int32(uint32(t)>>8)|t
v=int32(uint32(u)>>16)|u+p
if v!=0{goto h
}
w= -1
i: *_i32(a,uint32(d)+57)=w
x=0
*_i64(a,uint32(c)+16)=x
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=23684
*_i64(a,uint32(c))=4611686018427387905
*_i64(a,uint32(c)+24)=x
D=Fn37544(m,d,l1,c)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
h=D
b:m.G0=c+32
return h
d:Fn37545(m,l0,l1)
a=m.M
A=m.ExcPending
if A==0{goto e
}
c:return 0
f:b=Fn37541(m,72,l1)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
if b!=0{*_i32(a,uint32(l0)+24)=23682
*_i32(a,uint32(l0)+20)=23683
*_i32(a,uint32(l0))=b
*_i64(a,uint32(b)+8)= -1
f=0
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b))=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+40)=f
d=b
goto g
}
h=5
goto b
h:w=v
goto i
}
func Fn37915(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,z,c,A,B,k,b,l,n,o,C,p,D,e,f,q int32
var r,E,s,F,G,H,t,I,J,K,u,v,L,d,w,x int32
var N,O,g,y,h,i int32
_,_=F,J
j=0
z=m.G0
c=z-32
m.G0=c
A=int32(*_i8(a,uint32(l1)))
B=Fn37982(m,9140770,A,4)
a=m.M
if B==j{goto e
}
k=0
b=Fn38022(m,1160)
a=m.M
if b==k{i=k
goto b
}
l=0
base.MemoryFill(m,b,l,int32(128))
n=43
o=Fn37989(m,l1,n)
a=m.M
C=int32(*_u8(a,uint32(o)))
if C==n{goto f
}
p=l
g:if p==0{goto h
}
f=j
i:q=101
r=Fn37989(m,l1,q)
a=m.M
E=int32(*_u8(a,uint32(r)))
if E==q{goto j
}
s=0
k:if s!=0{goto l
}
m:H=int32(*_u8(a,uint32(l1)))
if H==97{goto n
}
v=f
o: *_i32(a,uint32(b)+72)= -1
*_i32(a,uint32(b)+44)=1024
*_i32(a,uint32(b)+56)=l0
*_i32(a,uint32(b)+40)=b+136
if v&8!=0{goto c
}
L=m.G0
d=L-32
m.G0=d
w=Fn37746(m,l0,d+8)
a=m.M
if w!=0{g=w
goto a
}
x=59
N=int32(*_u8(a,uint32(d)+8))
if N!=2{g=x
goto a
}
O=int32(*_u8(a,uint32(d)+16))
if O&36!=0{g=x
goto a
}
y=1
p:m.G0=d+32
if y==0{goto c
}
*_i32(a,uint32(b)+72)=10
c: *_i32(a,uint32(b)+36)=23800
*_i32(a,uint32(b)+32)=23801
*_i32(a,uint32(b)+28)=23802
*_i32(a,uint32(b)+12)=23803
h= *(*int32)(unsafe.Add(a,_consts[269]))
*_i32(a,uint32(b)+52)=h
if h!=0{goto q
}
r: *(*int32)(unsafe.Add(a,_consts[269]))=b
i=b
b:m.G0=c+32
return i
e: *(*int32)(unsafe.Add(a,_consts[66]))=28
i=0
goto b
f:p=o
goto g
h:D=int32(*_u8(a,uint32(l1)))
if D==114{goto s
}
e=4
t: *_i32(a,uint32(b))=e
f=e
goto i
s:e=8
goto t
j:s=r
goto k
l: *_i32(a,uint32(c)+16)=1
F=Fn14043(m,l0,2,c+16)
a=m.M
G=m.ExcPending
if G==0{goto m
}
d:return 0
n:t=Fn14043(m,l0,3,0)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
if t&1==0{goto u
}
v:u=f|128
*_i32(a,uint32(b))=u
v=u
goto o
u: *_i32(a,uint32(c))=t|1
J=Fn14043(m,l0,4,c)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
goto v
a: *(*int32)(unsafe.Add(a,_consts[66]))=g
y=0
goto p
q: *_i32(a,uint32(h)+48)=b
goto r
}
func Fn37919(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,b,d,g,o,C,D,i,j,p,E,q,c,e,k,r int32
var s,F,G,f,H,t,h,u,v,I,w,x,J,y,K,z int32
var A,L,l,N,n int32
_=D
B=m.G0
b=B-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=l1
d= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b))=d
g= *_i32(a,uint32(l0)+20)
o=g-d
*_i32(a,uint32(b)+4)=o
C= *_i32(a,uint32(l0)+56)
D=base.B2i32(d==g)
if d==g{goto c
}
i=b
d:if d==g{goto e
}
j=2
f:p=Fn14040(m,C,i,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q=l2+o
if p!=q{goto g
}
h:l= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+24)=l
*_i32(a,uint32(l0)+20)=l
N= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+16)=l+N
n=l2
b:m.G0=b+16
return n
c:i=b|8
goto d
e:j=1
goto f
a:return 0
g:c=p
e=i
k=j
r=q
i:if c<0{goto j
}
f= *_i32(a,uint32(e)+4)
H=base.B2i32(uint32(f)<uint32(c))
if uint32(f)<uint32(c){goto k
}
t=0
l:h=e+t
if uint32(f)<uint32(c){goto m
}
u=0
n:v=c-u
I= *_i32(a,uint32(h))
*_i32(a,uint32(h))=v+I
if uint32(f)<uint32(c){goto o
}
w=4
p:x=e+w
J= *_i32(a,uint32(x))
*_i32(a,uint32(x))=J-v
y=r-c
K= *_i32(a,uint32(l0)+56)
z=k-H
A=Fn14040(m,K,h,z)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if y!=A{c=A
e=h
k=z
r=y
goto i
}
goto h
j:s=0
*_i32(a,uint32(l0)+24)=s
*_i64(a,uint32(l0)+16)=0
F= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=F|32
if k==2{n=s
goto b
}
G= *_i32(a,uint32(e)+4)
n=l2-G
goto b
k:t=8
goto l
m:u=f
goto n
o:w=12
goto p
}
func Fn37951(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,V,W,X,Y,Z,aa,ab,u,b,v,y,z,l,A,B int32
var f,C,w,D,d,ac,g,E,ad,ae,af,ag,F,ah,ai,aj int32
var n,G,o,H,c,I,J,K,x,ak,L,al,N,p,am,an int32
var ao,O,ap,h,aq,P,q,ar,Q,as,at,r,s,t,e,au int32
var i,R,j,S,T,av,U,aw int32
_=ai
k=0
V=m.G0
W=m.G4
if V-W<65536{goto e
}
X=m.G0
m.G0=X-32
Y= *_i32(a,uint32(l3)+68)
if Y<0{goto f
}
Z= *_i32(a,uint32(l3)+68)
aa=28255056
ab= *(*int32)(unsafe.Add(a,_consts[270]))
if ab!=aa{goto g
}
h:u= *(*int32)(unsafe.Add(a,_consts[271]))
if Z&-1073741825==u{o=0
goto b
}
b=l3+68
v= *_i32(a,uint32(b))
if v!=0{goto i
}
y=u
j: *_i32(a,uint32(b))=y
z=1
if v==0{o=z
goto b
}
l= *_i32(a,uint32(b))
A=u|1073741824
if l!=0{goto k
}
B=A
l: *_i32(a,uint32(b))=B
if l==0{o=z
goto b
}
f=l
m:if f&1073741824==0{goto n
}
d=f
o:ac=m.G0
g=ac-16
m.G0=g
E= -100
p:ad= *_i32(a,uint32(b))
if ad!=d{goto a
}
*_i32(a,uint32(g)+12)=0
ae= *_i32(a,uint32(b))
if ae!=d{goto a
}
*_i32(a,uint32(g)+12)=0
af= *_i32(a,uint32(b))
if af!=d{goto a
}
*_i32(a,uint32(g)+12)=0
ag= *_i32(a,uint32(b))
if ag!=d{goto a
}
*_i32(a,uint32(g)+12)=0
F=E+4
if F!=0{E=F
goto p
}
ah= *_i32(a,uint32(b))
if ah!=d{goto a
}
q:ai=Fn38010(m,b,d,0)
a=m.M
aj= *_i32(a,uint32(b))
if aj==d{goto q
}
a:m.G0=g+16
r:n= *_i32(a,uint32(b))
if n!=0{goto s
}
G=A
t: *_i32(a,uint32(b))=G
if n!=0{f=n
goto m
}
o=1
b:H=base.B2i32(o==0)
u:c=l1*l2
I= *_i32(a,uint32(l3)+16)
if I!=0{goto v
}
J= *_i32(a,uint32(l3)+64)
*_i32(a,uint32(l3)+64)=J-1|J
K= *_i32(a,uint32(l3))
if K&8!=0{goto w
}
*_i64(a,uint32(l3)+4)=0
x= *_i32(a,uint32(l3)+40)
*_i32(a,uint32(l3)+24)=x
*_i32(a,uint32(l3)+20)=x
ak= *_i32(a,uint32(l3)+44)
*_i32(a,uint32(l3)+16)=x+ak
L=0
x:if L!=0{i=k
goto c
}
al= *_i32(a,uint32(l3)+16)
N=al
y:p= *_i32(a,uint32(l3)+20)
if uint32(N-p)<uint32(c){goto z
}
if c==0{r=l0
s=k
t=p
e=c
goto d
}
O=0
ap= *_i32(a,uint32(l3)+72)
if ap<O{r=l0
s=k
t=p
e=c
goto d
}
h=O
A:aq=int32(*_u8(a,uint32(h+(l0+c)-1)))
if aq==10{goto B
}
P=h-1
if c+P!=0{h=P
goto A
}
r=l0
s=k
t=p
e=c
d:if e!=0{goto C
}
D:au= *_i32(a,uint32(l3)+20)
*_i32(a,uint32(l3)+20)=au+e
i=e+s
c:if H==0{goto E
}
F:if c==i{goto G
}
av=base.I32_div_u_s(i,l1)
U=av
H:aw=m.G0
m.G0=aw+32
return U
e:base.Wasm_trap_unreachable()
for{}
f:H=1
goto u
g:Fn37797(m)
a=m.M
goto h
i:y=v
goto j
k:B=l
goto l
n:C=f|1073741824
w= *_i32(a,uint32(b))
if f==w{goto I
}
D=w
J: *_i32(a,uint32(b))=D
if f!=w{goto r
}
d=C
goto o
I:D=C
goto J
s:G=n
goto t
v:N=I
goto y
w: *_i32(a,uint32(l3))=K|32
L= -1
goto x
z:am= *_i32(a,uint32(l3)+32)
an=m.T0[am].(func(*base.Module,int32,int32,int32)int32)(m,l3,l0,c)
a=m.M
ao=m.ExcPending
if ao==0{i=an
goto c
}
K:return 0
B:q=h+c
ar= *_i32(a,uint32(l3)+32)
Q=m.T0[ar].(func(*base.Module,int32,int32,int32)int32)(m,l3,l0,q)
a=m.M
as=m.ExcPending
if as!=0{goto K
}
if uint32(Q)<uint32(q){i=Q
goto c
}
at= *_i32(a,uint32(l3)+20)
r=l0+q
s=q
t=at
e=0-h
goto d
C:base.MemoryCopy(m,t,r,e)
goto D
E:R=l3+68
L:j= *_i32(a,uint32(R))
if j!=j{goto M
}
S=0
N: *_i32(a,uint32(R))=S
if j!=j{goto L
}
goto F
M:S=j
goto N
G:if l1!=0{goto O
}
T=0
P:U=T
goto H
O:T=l2
goto P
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
