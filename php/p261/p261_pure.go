//go:build !arm64 && !amd64

package p261
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p260"
"math"
"unsafe"
)
func Fn282(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,d,i,e,b,c,j,f,k int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
d=Fn166(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d!=0{goto c
}
d:return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
c:e= *_i32(a,uint32(d))
b=Fn37997(m,e)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
j=m.ExcPending
if j!=0{goto a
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
goto d
e:base.MemoryCopy(m,f,e,b)
goto f
}
func Fn296(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,j,k,l,c int32
var f,g,h,i int64
b= *_i32(a,uint32(l0)+48)
d= *_i32(a,uint32(b-20))
if d!=0{e= *_i32(a,uint32(b-24))
f= *_i64(a,uint32(e)+176)
g= *_i64(a,uint32(d)+176)
if f==g{h= *_i64(a,uint32(d)+48)
i= *_i64(a,uint32(e)+48)
j=int32(*_u8(a,uint32(b-6)))
if j==1{c=base.B2i32(h<i)
}else{c=base.B2i32(h<=i)
}
}else{c=base.B2i32(g<=f)
}
}else{k= *_i32(a,uint32(l0)+100)
l= *_i32(a,uint32(b-12))
c=base.B2i32(l<=k)
}
return 0-c
}
func Fn641(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,b,c,d,i,j,k,l,n,o,p int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
if l0!=0{goto c
}
d:p=m.G0
m.G0=p+32
return
b:base.Wasm_trap_unreachable()
for{}
c:h=int32(*_u8(a,uint32(l0)+74))
if h&4==0{goto a
}
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(b)+1088)
if c==0{goto a
}
d=c-1
*_i32(a,uint32(b)+1088)=d
if d!=0{goto a
}
i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+4)
m.T0[j].(func(*base.Module,int32,int32))(m,b,i)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
a:l= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+4)
m.T0[n].(func(*base.Module,int32,int32))(m,l0,l)
a=m.M
o=m.ExcPending
if o==0{goto d
}
e:return
}
func Fn695(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,e,q,b,r,c,s,t,u,v,w,f,x,g,y,h int32
var z,i,A,j,k,B,C,D,E,F,G,l,d,H,n,I int32
var J,K,L,N,o int32
p=m.G0
e=p-16
m.G0=e
*_i32(a,uint32(e)+12)=l0
q=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
if q!=0{goto c
}
if l0!=0{goto d
}
b=e+12
if b!=0{goto e
}
d=4
b:if d<0{goto c
}
H= *_i32(a,uint32(e)+12)
n=H
f:if 32<uint32(n+1){goto c
}
I=1
*(*uint8)(unsafe.Add(a,_consts[0]))=uint8(I)
J= *(*int32)(unsafe.Add(a,_consts[2]))
o=J
g:m.G0=e+16
return o
c:K= *(*int32)(unsafe.Add(a,_consts[1]))
L=Fn672(m,l1,K)
a=m.M
N=m.ExcPending
if N!=0{goto h
}
o=L
goto g
d:n=l0
goto f
e:if l1==0{goto i
}
r= *_i32(a,uint32(l1)+56)
if r!=1346589253{goto j
}
c= *_i32(a,uint32(l1)+72)
if c&1==0{goto k
}
switch int32(4){case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 8:goto t
case 9:goto u
case 10:goto v
case 11:goto w
case 12:goto x
case 13:goto y
case 14:goto z
case 15:goto A
case 16:goto B
case 17:goto C
case 18:goto D
case 19:goto E
case 20:goto F
case 21:goto G
case 22:goto H
case 23:goto I
case 24:goto J
case 25:goto K
case 26:goto L
default:l= -34
}
M:d=l
goto b
i:d= -51
goto b
j:d= -31
goto b
k:d= -32
goto b
a:l=0
goto M
H:G= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(b))=G
goto a
F:F=int32(*_u16(a,uint32(l1)+98))
*_i32(a,uint32(b))=F
goto a
E: *_i32(a,uint32(b))=l1+112
goto a
C:E=int32(*_u16(a,uint32(l1)+110))
*_i32(a,uint32(b))=E
goto a
D:D=int32(*_u16(a,uint32(l1)+108))
*_i32(a,uint32(b))=D
goto a
B:C=int32(*_u16(a,uint32(l1)+102))
*_i32(a,uint32(b))=C
goto a
A:B=int32(*_u16(a,uint32(l1)+100))
*_i32(a,uint32(b))=B
goto a
z:k= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(b))=k
if k!= -1{goto a
}
d= -55
goto b
y: *_i32(a,uint32(b))=int32(uint32(c)>>13)&1
goto a
w:if c&128!=0{goto N
}
j=0
O: *_i32(a,uint32(b))=j
goto a
x: *_i32(a,uint32(b))=int32(uint32(c)>>7)&1
goto a
v: *_i32(a,uint32(b))=0
goto a
u: *_i32(a,uint32(b))=int32(uint32(c)>>10)&1
goto a
K:i= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(b))=i
if i!= -1{goto a
}
d= -55
goto b
t: *_i32(a,uint32(b))=int32(uint32(c)>>11)&1
goto a
I: *_i32(a,uint32(b))=int32(uint32(c)>>22)&1
goto a
J:z=int32(*_u16(a,uint32(l1)+104))
*_i32(a,uint32(b))=z<<3+88
goto a
s: *_i32(a,uint32(b))=(l1+20)&(c<<25>>31)
goto a
q:if c&16!=0{goto P
}
h=0
Q: *_i32(a,uint32(b))=h
goto a
r:if c&16!=0{goto R
}
g=int32(uint32(c)>>8)&2
S: *_i32(a,uint32(b))=g
goto a
L:x= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(b))=x
goto a
G:f= *_i32(a,uint32(l1)+84)
*_i32(a,uint32(b))=f
if f!= -1{goto a
}
d= -55
goto b
p:w=int32(*_u16(a,uint32(l1)+104))
*_i32(a,uint32(b))=w
goto a
o:v=int32(*_u16(a,uint32(l1)+96))
*_i32(a,uint32(b))=v
goto a
n:u=int32(*_u16(a,uint32(l1)+106))
*_i32(a,uint32(b))=u
goto a
m:t= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(b))=t
goto a
l:s= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(b))=s
goto a
R:g=1
goto S
P:y= *_i32(a,uint32(l1)+88)
h=y
goto Q
N:A= *_i32(a,uint32(l1)+92)
j=A
goto O
h:return 0
}
func Fn743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,c,o int32
_,_=e,j
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(b)+12)=l3
e=Fn13849(m,b+8,l2,l3)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if l0==0{goto b
}
g=int32(*_u8(a,uint32(l0)+1))
if g!=1{goto b
}
h= *(*int32)(unsafe.Add(a,_consts[3]))
i= *_i32(a,uint32(b)+8)
j=Fn11970(m,h,i,base.I64_extend_i32_s(l1))
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d:c= *_i32(a,uint32(b)+8)
if c!=0{goto e
}
c:m.G0=b+16
return
a:return
b:l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b))=l
Fn10898(m,0,2,8635152,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto d
e:Fn11415(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
goto c
}
func Fn752(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,f,l,n,o,p,g,q,d,e,c,r,h,i,j int32
_=r
k=m.G0
b=k-16
m.G0=b
f= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
n=Fn11538(m,l,8805266,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p=int32(*_u8(a,uint32(f-72)))
if p==0{goto c
}
d= *_i32(a,uint32(f-68))
e= *_i32(a,uint32(b)+8)
c=0
*_i32(a,uint32(d)+456)=c
r=base.B2i32(c<e)
if c<e{goto d
}
h=c
e: *_i32(a,uint32(d)+500)=h
if c<e{goto f
}
i=0
g: *_i32(a,uint32(d)+452)=i
if c<e{goto h
}
j=0
i: *_i32(a,uint32(d)+448)=j
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+16
return
a:return
c:g=0
Fn13876(m,g,9048417,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
d:h=e
goto e
f:i=d
goto g
h:j=15582
goto i
}
func Fn872(m*base.Module,l0 int32){a:=m.M
var b,e,f,c,g,h,d,i,j,k,l int32
_=e
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto b
}
e=Fn14995(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c= *_i32(a,uint32(b)+56)
g=int32(*_u8(a,uint32(b)+76))
if g==1{goto c
}
Fn11415(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d:d= *_i32(a,uint32(b)+64)
i=int32(*_u8(a,uint32(b)+76))
if i==1{goto e
}
Fn11415(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f:k=int32(*_u8(a,uint32(b)+76))
if k==1{goto g
}
Fn11415(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:return
a:return
c:Fn38023(m,c)
a=m.M
goto d
e:Fn38023(m,d)
a=m.M
goto f
g:Fn38023(m,b)
a=m.M
return
}
func Fn880(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,n,e,o,b,p,q,f,g,r,h,i,j,k,s int32
var l,t,u int32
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
b:t= *(*int32)(unsafe.Add(a,_consts[4]))
Fn919(m,t,l,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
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
func Fn982(m*base.Module,l0 int32){a:=m.M
var c,g,h,d,b,e,i,f,j,k int32
c=l0-8
g= *_i32(a,uint32(c))
if g!=0{goto c
}
d:d=l0-16
b= *_i32(a,uint32(d))
if b!=0{goto e
}
f:Fn13600(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
return
c:Fn1045(m,c)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(c))=0
goto d
}
b:return
e:e= *_i32(a,uint32(b)+4)
if e&64!=0{goto a
}
i= *_i32(a,uint32(b))
f=i-1
*_i32(a,uint32(b))=f
if f!=0{goto a
}
if e&128!=0{goto g
}
Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
a: *_i32(a,uint32(d))=0
goto f
g:Fn38023(m,b)
a=m.M
goto a
}
func Fn1050(m*base.Module,l0 int32)int64{b:=m.M
var a,c,g,h,i,d,j,e int64
var k,p,f,l,n,o,q int32
a=0
k= *(*int32)(unsafe.Add(b,uint32(l0)))
if k!=0{goto b
}
d=a
c:q= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if q!=0{goto d
}
j=d
e:e=j
a:return e
b:p= *(*int32)(unsafe.Add(b,uint32(l0)+8))
c=a
f=p
l=k
f:if 922337203685477580<c{e=a
goto a
}
g=c*10
h=int64(*(*int8)(unsafe.Add(b,uint32(f))))
if h^9223372036854775807<g{e=a
goto a
}
n=1
i=g+h
o=l-n
if o!=0{c=i
f=f+n
l=o
goto f
}
d=i
goto c
d:j=0-d
goto e
}
func Fn1088(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var b,f,g,d,h,i,j,k,l,n,o,p,q,e,r,c int32
_=f
b= *_i32(a,uint32(l1)+8)
if b==0{c= -1
goto b
}
f=Fn15061(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=0
*_i32(a,uint32(b)+4)=d
h= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b))=h
i= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+16)=i
j= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+20)=j
k=int32(*_u8(a,uint32(b)+65))
l=k|4
*_u8(a,uint32(b)+65)=uint8(l)
n= *_i32(a,uint32(b)+68)
o= *_i32(a,uint32(b)+72)
p=Fn15057(m,b,n,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{c=d
goto b
}
e=0
Fn10898(m,e,2,8892087,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c= -1
b:return c
a:return 0
}
func Fn1252(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var g,a,c,h,i,j,e,f,k,l,n,d int32
g=m.G0
a=g-16
m.G0=a
if l1==0{goto c
}
i= *(*int32)(unsafe.Add(b,uint32(l0)))
Fn1296(m,a+4,l1+20)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
e=0
f=Fn1298(m,i,a+4,e)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+12))=f
Fn1293(m,a+4)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if f==0{goto d
}
Fn1294(m,a+12)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
d=e
b:m.G0=a+16
return d
c:c=0
Fn10898(m,c,2,9068725,c)
b=m.M
h=m.ExcPending
if h==0{d=c
goto b
}
a:return 0
d:d= -1
goto b
}
func Fn1297(m*base.Module,l0 int32)int32{a:=m.M
var i,b,c,j,e,f,k,l,n,g,h,o,p,d int32
_=k
i=m.G0
b=i-16
m.G0=b
c= *_i32(a,uint32(l0))
if c==0{goto a
}
j=int32(*_u8(a,uint32(c)))
if j==0{goto a
}
e= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b))=c
if e!=0{goto d
}
f=9844351
e: *_i32(a,uint32(b)+4)=f
k=Fn13850(m,b+12,0,8607161,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n= *_i32(a,uint32(b)+12)
d=n
c:m.G0=b+16
return d
a:g=0
h= *_i32(a,uint32(l0)+4)
if h==g{d=g
goto c
}
o=Fn11471(m,h)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
d=o
goto c
d:f=e
goto e
b:return 0
}
func Fn1357(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,c,d,e,j,k,l,n,f,o,p,q int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
d=c-16
e= *_i32(a,uint32(d))
if e==0{goto d
}
n= *_i32(a,uint32(e))
f=Fn15381(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if f==0{goto e
}
Fn1735(m,f,l1,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto b
}
a:return
d:j= *_i32(a,uint32(c)+16)
k= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b))=k
Fn13876(m,0,9202913,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
e:Fn1428(m,11,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn1413(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,j,u,c,v,d,b,w,x,k,y,h,i,l,n,o int32
var e,p,f,q,r,z,s,A,B,C,D,t,E int32
_=A
g=0
if l0==g{c=g
goto b
}
j= *_i32(a,uint32(l0))
if j==0{c=g
goto b
}
u= *_i32(a,uint32(j))
c=u
b:if c==0{goto d
}
d= *_i32(a,uint32(l0)+32)
b= *(*int32)(unsafe.Add(a,_consts[5]))
if d==b{goto e
}
x=int32(*_u8(a,uint32(b)+16))
if x&1!=0{goto f
}
o=d
g:e= *_i32(a,uint32(o)+8)
p=base.B2i32(e==b)
if e==b{f=p
goto a
}
if e!=0{o=e
goto g
}
f=p
a:q=f
h:if q&1!=0{goto i
}
r=27973164
j:z= *_i32(a,uint32(r))
s=z
k:A=Fn11547(m,l1,s)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
C= *_i32(a,uint32(l1))
D= *_i32(a,uint32(c)+48)
t=0
Fn1672(m,l0,C-16,D,t,t,10399776)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
return 0
d:Fn1428(m,11,1)
a=m.M
v=m.ExcPending
if v==0{return-1
}
c:return 0
e:w= *(*int32)(unsafe.Add(a,_consts[6]))
s=w
goto k
f:k= *_i32(a,uint32(d)+312)
if k==0{goto l
}
y= *_i32(a,uint32(d)+328)
h=y
i=k-1
m:l= *_i32(a,uint32(h))
n=base.B2i32(l==b)
if l==b{f=n
goto a
}
if i!=0{h=h+4
i=i-1
goto m
}
f=n
goto a
l:q=0
goto h
i:r=27973228
goto j
}
func Fn1414(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,j,u,c,v,d,b,w,x,k,y,h,i,l,n,o int32
var e,p,f,q,r,z,s,A,B,C,D,t,E int32
_=A
g=0
if l0==g{c=g
goto b
}
j= *_i32(a,uint32(l0))
if j==0{c=g
goto b
}
u= *_i32(a,uint32(j))
c=u
b:if c==0{goto d
}
d= *_i32(a,uint32(l0)+32)
b= *(*int32)(unsafe.Add(a,_consts[5]))
if d==b{goto e
}
x=int32(*_u8(a,uint32(b)+16))
if x&1!=0{goto f
}
o=d
g:e= *_i32(a,uint32(o)+8)
p=base.B2i32(e==b)
if e==b{f=p
goto a
}
if e!=0{o=e
goto g
}
f=p
a:q=f
h:if q&1!=0{goto i
}
r=27973164
j:z= *_i32(a,uint32(r))
s=z
k:A=Fn11547(m,l1,s)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
C= *_i32(a,uint32(l1))
D= *_i32(a,uint32(c)+36)
t=0
Fn1672(m,l0,C-16,D,t,t,10399800)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
return 0
d:Fn1428(m,11,1)
a=m.M
v=m.ExcPending
if v==0{return-1
}
c:return 0
e:w= *(*int32)(unsafe.Add(a,_consts[6]))
s=w
goto k
f:k= *_i32(a,uint32(d)+312)
if k==0{goto l
}
y= *_i32(a,uint32(d)+328)
h=y
i=k-1
m:l= *_i32(a,uint32(h))
n=base.B2i32(l==b)
if l==b{f=n
goto a
}
if i!=0{h=h+4
i=i-1
goto m
}
f=n
goto a
l:q=0
goto h
i:r=27973228
goto j
}
func Fn1422(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,f,b,g,h,c,i,j,e,k,l,n int32
if l2!=0{goto b
}
b=Fn11444(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.MemoryFill(m,b,int32(0),int32(112))
Fn13459(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c= *_i32(a,uint32(l1))
i= *_i32(a,uint32(c))
*_i32(a,uint32(c))=i+1
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=c
*_i32(a,uint32(b)+64)=10398936
j= *_i32(a,uint32(l1))
e= *_i32(a,uint32(j-16))
k= *_i32(a,uint32(e)+52)
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32,int64,int32))(m,e,0,b+80)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return b
b:d=0
Fn13876(m,d,8989971,d)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn1481(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,c,i,d,j,e,f,k,l,n,o,g,p int32
h=m.G0
b=h-16
m.G0=b
c= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+27))
if i&8!=0{goto c
}
e= *_i32(a,uint32(l0)+16)
f=e-16
k= *_i32(a,uint32(f))
if k==0{goto d
}
if c!=0{goto e
}
g=0
f:Fn1720(m,f,g,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:d=0
Fn11503(m,10,c,d,d,d)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
d:l= *_i32(a,uint32(e)+16)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=n
Fn13876(m,0,9202913,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:g=l0+48
goto f
}
func Fn1484(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,c,i,d,j,e,f,k,l,n,o,g,p int32
h=m.G0
b=h-16
m.G0=b
c= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+27))
if i&8!=0{goto c
}
e= *_i32(a,uint32(l0)+16)
f=e-16
k= *_i32(a,uint32(f))
if k==0{goto d
}
if c!=0{goto e
}
g=0
f:Fn1722(m,f,g,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:d=0
Fn11503(m,10,c,d,d,d)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
d:l= *_i32(a,uint32(e)+16)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=n
Fn13876(m,0,9202913,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:g=l0+48
goto f
}
func Fn1542(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,d,g,o,b,p,h,i,e,j,q,c,r,s int32
var t,u,v,w,x,f,y int32
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
d=0
if l0==d{b=d
goto b
}
g= *_i32(a,uint32(l0))
if g==0{b=d
goto b
}
o= *_i32(a,uint32(g))
b=o
b:if b==0{goto f
}
h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(h)+16)
e=0
if i==e{c=e
goto c
}
j=Fn3787(m,21380656,h+20,i)
a=m.M
if j==0{c=e
goto c
}
q= *_i32(a,uint32(j)+4)
c=q
c:if c!=0{goto g
}
Fn13880(m,8856294,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f= -1
d:y=m.G0
m.G0=y+32
return f
e:base.Wasm_trap_unreachable()
for{}
f:Fn1428(m,11,1)
a=m.M
p=m.ExcPending
if p==0{f= -1
goto d
}
a:return 0
g:r= *_i32(a,uint32(b)+60)
s= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[s].(func(*base.Module,int32))(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c)+20)
v=Fn15578(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+60)=v
f=0
goto d
}
func Fn1629(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,c,d,l,n,o,e,f,p,g,h int32
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c-16))
if d==0{goto c
}
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+4)
if(base.B2i32(14<uint32(f))|int32(base.Ui32(int32(10855))>>(uint(f)%32)))&1!=0{goto d
}
h=2
e: *_i32(a,uint32(l1)+8)=h
a:m.G0=b+16
return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto a
}
f:return
c:l= *_i32(a,uint32(c)+16)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=n
Fn13876(m,0,9202913,b)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
goto a
d:p= *_i32(a,uint32(e)+12)
if p!=0{goto g
}
g=2
h:h=g
goto e
g:g=3
goto h
}
func Fn1632(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,c,d,k,l,n,e,o,p,f,g int32
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c-16))
if d==0{goto c
}
e= *_i32(a,uint32(d))
o= *_i32(a,uint32(e)+4)
if o==1{goto d
}
g=2
e: *_i32(a,uint32(l1)+8)=g
a:m.G0=b+16
return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto a
}
f:return
c:k= *_i32(a,uint32(c)+16)
l= *_i32(a,uint32(k)+4)
*_i32(a,uint32(b))=l
Fn13876(m,0,9202913,b)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
goto a
d:p= *_i32(a,uint32(e)+44)
if p!=0{goto g
}
f=2
h:g=f
goto e
g:f=3
goto h
}
func Fn1659(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,i,j,k,l,s,A,t,b,u,B,e,v,C,f,n int32
var o,w,D,x,c,g,E,h,F,p,q,y,G,z,d,H int32
var I,J,K int32
r=0
i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l1)+8)
if i==j{goto e
}
if i==0{goto f
}
if j==0{goto g
}
k=i
l=j
h:s=int32(*_u8(a,uint32(k)))
A=int32(*_u8(a,uint32(l)))
if s!=A{goto i
}
t=1
if s!=0{k=k+t
l=l+t
goto h
}
b=1
a:if b==0{goto j
}
u= *_i32(a,uint32(l0)+36)
if u!=0{goto k
}
e=r
l:v= *_i32(a,uint32(l1)+36)
if v!=0{goto m
}
f=r
n:if e==f{goto o
}
if e==0{goto p
}
if f==0{goto q
}
n=e
o=f
r:w=int32(*_u8(a,uint32(n)))
D=int32(*_u8(a,uint32(o)))
if w!=D{goto s
}
x=1
if w!=0{n=n+x
o=o+x
goto r
}
c=1
b:if c==0{goto t
}
g=Fn15408(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
h=Fn15408(m,l1)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
if g==h{goto u
}
if g==0{goto v
}
if h==0{goto w
}
p=g
q=h
x:y=int32(*_u8(a,uint32(p)))
G=int32(*_u8(a,uint32(q)))
if y!=G{goto y
}
z=1
if y!=0{p=p+z
q=q+z
goto x
}
d=1
d:H= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[H].(func(*base.Module,int32))(m,g)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[J].(func(*base.Module,int32))(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
return base.B2i32(d!=0)
e:b=1
goto a
f:b=0
goto a
g:b=0
goto a
i:b=0
goto a
j:return 0
k:B= *_i32(a,uint32(u)+8)
e=B
goto l
m:C= *_i32(a,uint32(v)+8)
f=C
goto n
o:c=1
goto b
p:c=0
goto b
q:c=0
goto b
s:c=0
goto b
t:return 0
c:return 0
u:d=1
goto d
v:d=0
goto d
w:d=0
goto d
y:d=0
goto d
}
func Fn1669(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,g,d,h,i,j,k,l,n,o,p,c int32
var q int64
e=m.G0
b=e-32
m.G0=b
if l1==0{goto c
}
Fn1668(m,b+16,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b)+24)
if uint32(j)<=1{goto d
}
o= *_i32(a,uint32(l0-16))
q= *_i64(a,uint32(b)+16)
Fn1673(m,o,q,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=l3
b:m.G0=b+32
return c
c:f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b))=g
d=0
Fn13876(m,d,9202082,b)
a=m.M
h=m.ExcPending
if h==0{c=d
goto b
}
a:return 0
d:k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(k)+4)
Fn13877(m,l,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=0
goto b
}
func Fn1677(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,g,i,b,d,j,k,l,h,n,o,p,q,r,s int32
var e int32
c=0
f= *_i32(a,uint32(l0))
if f==c{b=c
goto c
}
g= *_i32(a,uint32(f))
if g==0{b=c
goto c
}
i= *_i32(a,uint32(g))
b=i
c:if b==0{e=c
goto a
}
if l2!=0{goto e
}
l= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l)+4)
if h==0{goto d
}
n=int32(*_u8(a,uint32(h)+24))
if n!=2{goto d
}
o= *_i32(a,uint32(l1)+16)
p=Fn1791(m,b,l1+20,o)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
return p
a:return e
e:d=Fn15437(m,b,l1+20,l2)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if d==0{goto f
}
k= *_i32(a,uint32(d)+4)
if k==16{e=c
goto a
}
return d
b:return 0
f:return d
d:r=Fn15436(m,b,l1+20)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
e=r
goto a
}
func Fn1751(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,g,h,d,i,j,k,e,l,n,o,p,c int32
var q int64
f=m.G0
b=f-16
m.G0=b
if l1==0{goto c
}
j=int32(*_u8(a,uint32(l1)+8))
if j==10{goto d
}
e=l1
e:l=Fn1766(m,e,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto f
}
o= *_i32(a,uint32(l0-16))
q= *_i64(a,uint32(b)+8)
Fn1673(m,o,q,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=l3
b:m.G0=b+16
return c
c:g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b))=h
d=0
Fn13876(m,d,8506863,b)
a=m.M
i=m.ExcPending
if i==0{c=d
goto b
}
a:return 0
d:k= *_i32(a,uint32(l1))
e=k+8
goto e
f: *_i32(a,uint32(l3)+8)=1
c=l3
goto b
}
func Fn1782(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,h,b,p,q,i,j,d,e,f,g,k,r,l,c,n int32
if l0==0{goto a
}
if l1!=0{goto e
}
f:h= *_i32(a,uint32(l0)+48)
if h==0{goto a
}
b=h
g:p= *_i32(a,uint32(b)+12)
if p!=0{goto c
}
q= *_i32(a,uint32(b)+8)
if q==0{goto c
}
return b
a:return 0
h:j= *_i32(a,uint32(l0)+48)
if j==0{goto a
}
d=j
i:e= *_i32(a,uint32(d)+12)
if e==0{goto d
}
if l1==e{goto j
}
if l1==0{goto k
}
if e==0{goto l
}
f=l1
g=e
m:k=int32(*_u8(a,uint32(f)))
r=int32(*_u8(a,uint32(g)))
if k!=r{goto n
}
l=1
if k!=0{f=f+l
g=g+l
goto m
}
c=1
b:if c==0{goto d
}
return d
e:o=int32(*_u8(a,uint32(l1)))
if o!=0{goto h
}
goto f
c:i= *_i32(a,uint32(b))
if i!=0{b=i
goto g
}
goto a
d:n= *_i32(a,uint32(d))
if n!=0{d=n
goto i
}
goto a
j:c=1
goto b
k:c=0
goto b
l:c=0
goto b
n:c=0
goto b
}
func Fn1783(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,c,d,i,e,j,f,k,l,n,g,o,b,p,q,r int32
if l0!=0{goto b
}
c=0
c:d=0
i= *_i32(a,uint32(l1)+8)
e=Fn15353(m,d,i,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f= *_i32(a,uint32(l1)+12)
if f!=0{goto d
}
g=8565601
e:o= *_i32(a,uint32(l1)+8)
b=Fn15378(m,c,0,g,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+36)=e
*_i32(a,uint32(b)+20)=l0
*_i32(a,uint32(b)+4)=18
Fn1735(m,b,l2,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l2))
*_i32(a,uint32(r-24))=l3
return
b:h= *_i32(a,uint32(l0)+32)
c=h
goto c
a:return
d:k=Fn15578(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(e)+12)=k
n= *_i32(a,uint32(l1)+12)
g=n
goto e
}
func Fn1828(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,q,n,c,r,b,s,t,e,d,u,v,f,g,w,o int32
var x,h,i,y,p,j,k,z,A int32
if l2!=0{goto e
}
n= *_i32(a,uint32(l1))
c=n-80
Fn1813(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=Fn11443(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn13459(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=b+80
d= *_i32(a,uint32(c)+20)
u=int32(*_u8(a,uint32(c)+8))
if u&4!=0{goto f
}
if d!=0{goto g
}
*_i32(a,uint32(e))=0
c:k= *_i32(a,uint32(l1))
z= *_i32(a,uint32(k))
*_i32(a,uint32(k))=z+1
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=k
*_i32(a,uint32(b)+64)=10420544
A= *_i32(a,uint32(n-20))
*_i32(a,uint32(b)+84)=A
return b
e:l=0
Fn13876(m,l,8989971,l)
a=m.M
q=m.ExcPending
if q==0{return 0
}
a:return 0
b: *_i32(a,uint32(e))=j
goto c
d:j=d
goto b
g:x= *_i32(a,uint32(c)+16)
h=0
i=x+8
h:y=int32(*_u8(a,uint32(i)))
if y!=0{j=h
goto b
}
p=h+1
if d!=p{h=p
i=i+32
goto h
}
goto d
i:v= *_i32(a,uint32(c)+16)
f=0
g=v+8
j:w=int32(*_u8(a,uint32(g)))
if w!=0{j=f
goto b
}
o=f+1
if d!=o{f=o
g=g+16
goto j
}
goto d
f:if d!=0{goto i
}
*_i32(a,uint32(e))=0
goto c
}
func Fn1871(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,b,c,i,j,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
g= *(*int32)(unsafe.Add(a,_consts[8]))
if g!=0{goto c
}
c=9774929
d:i= *(*int32)(unsafe.Add(a,_consts[9]))
j= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[j].(func(*base.Module,int32,int32,int32))(m,i,c,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn1856(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e:o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
f:Fn1863(m,b,l0,l1,0,b+24,1236)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto e
c:h= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(h)+128)
if b!=0{goto f
}
c=9729228
goto d
a:return
}
func Fn1872(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,b,c,i,j,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
g= *(*int32)(unsafe.Add(a,_consts[8]))
if g!=0{goto c
}
c=9774929
d:i= *(*int32)(unsafe.Add(a,_consts[9]))
j= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[j].(func(*base.Module,int32,int32,int32))(m,i,c,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn1856(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e:o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
f:Fn1863(m,b,l0,l1,1,b+24,1236)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto e
c:h= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(h)+128)
if b!=0{goto f
}
c=9729228
goto d
a:return
}
func Fn1887(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,b,c,i,j,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
g= *(*int32)(unsafe.Add(a,_consts[8]))
if g!=0{goto c
}
c=9774929
d:i= *(*int32)(unsafe.Add(a,_consts[9]))
j= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[j].(func(*base.Module,int32,int32,int32))(m,i,c,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn1856(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e:o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
f:Fn1866(m,b,l0,l1,b+24,1236)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto e
c:h= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(h)+128)
if b!=0{goto f
}
c=9729228
goto d
a:return
}
func Fn1923(m*base.Module,l0 int32){a:=m.M
var c,h,i,j,k,l int32
var d,n,o,b,e,f,g int64
c= *_i32(a,uint32(l0)+40)
if c!=0{goto b
}
d= *_i64(a,uint32(l0)+32)
if 0<d{goto c
}
d:j= *_i32(a,uint32(l0))
Fn11415(m,j)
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
b: *_i32(a,uint32(l0)+40)=c-1
return
c:n= *_i64(a,uint32(l0)+8)
o= *_i64(a,uint32(l0)+16)
b=o
e=d
e:h= *_i32(a,uint32(l0))
Fn13803(m,h+base.I32_wrap_i64(b&(n+4294967295))<<4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
f=1
g=e-f
if g!=0{b=b+f
e=g
goto e
}
goto d
a:return
}
func Fn1978(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,g,h,b,i,c,j int32
d= *_i32(a,uint32(l0))
e=Fn1956(m,d,l1,l3)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto b
}
if l2==0{goto c
}
b= *_i32(a,uint32(l2))
i= *_i32(a,uint32(l2)+4)
c= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l3)+8)=c
*_i32(a,uint32(l3)+4)=i
*_i32(a,uint32(l3))=b
if c&65280==0{goto b
}
j= *_i32(a,uint32(b))
*_i32(a,uint32(b))=j+1
b:return
a:return
c:g= *(*int32)(unsafe.Add(a,_consts[11]))
Fn1920(m,g,9001928,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l3)+8)=1
return
}
func Fn1999(m*base.Module,l0 int32)int32{a:=m.M
var d,h,c,i,e,f,j,k,b,l,g,n,o int32
d=Fn11470(m,1,4)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c= *_i32(a,uint32(l0))
*_i32(a,uint32(d))=c
i= *_i32(a,uint32(c)+24)
e=1
*_i32(a,uint32(c)+24)=i+e
f= *(*int32)(unsafe.Add(a,_consts[12]))
j= *_i32(a,uint32(f)+24)
k= *_i32(a,uint32(f)+16)
b=Fn11462(m,(j-int32(uint32(k^-1)>>30)&e)<<4+56)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i64(a,uint32(b))=0
g=b+8
n= *(*int32)(unsafe.Add(a,_consts[12]))
Fn13598(m,g,n)
a=m.M
o=m.ExcPending
if o==0{*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+28)=27974840
return g
}
a:return 0
}
func Fn2016(m*base.Module,l0 int32)int32{a:=m.M
var d,h,c,i,e,f,j,k,b,l,g,n,o int32
d=Fn11470(m,1,4)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c= *_i32(a,uint32(l0))
*_i32(a,uint32(d))=c
i= *_i32(a,uint32(c)+24)
e=1
*_i32(a,uint32(c)+24)=i+e
f= *(*int32)(unsafe.Add(a,_consts[13]))
j= *_i32(a,uint32(f)+24)
k= *_i32(a,uint32(f)+16)
b=Fn11462(m,(j-int32(uint32(k^-1)>>30)&e)<<4+56)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i64(a,uint32(b))=0
g=b+8
n= *(*int32)(unsafe.Add(a,_consts[13]))
Fn13598(m,g,n)
a=m.M
o=m.ExcPending
if o==0{*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+28)=27974736
return g
}
a:return 0
}
func Fn2077(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,g,h,i,j,k,l,n,o,d,p int32
e=m.G0
b=e-16
m.G0=b
c= *_i32(a,uint32(l0)+28)
if c!=0{goto c
}
n= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(n-8))
d=0
Fn1930(m,o,d,d,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c: *_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
f=Fn11538(m,c,8635180,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f== -1{goto b
}
h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h-8))
j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(b)+8)
Fn1930(m,i,j,k,l1)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
}
func Fn2114(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,g,h,i,j,k,l,n,o,d,p int32
e=m.G0
b=e-16
m.G0=b
c= *_i32(a,uint32(l0)+28)
if c!=0{goto c
}
n= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(n-8))
d=0
Fn1966(m,o,d,d,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c: *_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
f=Fn11538(m,c,8635180,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f== -1{goto b
}
h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h-8))
j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(b)+8)
Fn1966(m,i,j,k,l1)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
}
func Fn2117(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h,i,j,k,l,n,o int32
var p int64
c=0
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
f=Fn11538(m,e,9511338,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto c
}
b:m.G0=b+16
return
a:return
c:h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h-8))
Fn1973(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(k-8))
p=int64(*_i32(a,uint32(b)+8))
n= *_i32(a,uint32(b)+12)
Fn1962(m,l,p,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn2146(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h,i,j,k,l,n,o,p int32
c=0
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
f=Fn11538(m,e,8391203,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto c
}
b:m.G0=b+16
return
a:return
c:h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h-8))
Fn1973(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(k-8))
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(b)+8)
Fn1976(m,l,n,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn2150(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h,i,j,k,l,n,o,p int32
c=0
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
f=Fn11538(m,e,8391105,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto c
}
b:m.G0=b+16
return
a:return
c:h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h-8))
Fn1973(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(k-8))
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(b)+8)
Fn1978(m,l,n,o,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn2190(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,j,b,k,c,d,l,n,e,o,p,q,r int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
h= *_i32(a,uint32(l0)+16)
Fn1984(m,h-80)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-80))
k= *_i32(a,uint32(b)+8)
if k!=0{goto d
}
b: *_i32(a,uint32(b)+8)=0
p= *_i32(a,uint32(b))
q=Fn11463(m,p,128)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+4)=8
*_i32(a,uint32(b))=q
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
d:c=0
d=0
e:l= *_i32(a,uint32(b))
Fn13803(m,l+c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=d+1
o= *_i32(a,uint32(b)+8)
if uint32(e)<uint32(o){c=c+16
d=e
goto e
}
goto b
goto b
}
func Fn2205(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var f,a,c,g,h,i,j,k,d,l,e int32
f=m.G0
a=f-16
m.G0=a
if l1!=0{goto b
}
c:if l1!=0{goto d
}
d=0
e: *(*int32)(unsafe.Add(b,uint32(l2+l3)))=d
e=0
f:m.G0=a+16
return e
g: *(*int32)(unsafe.Add(b,uint32(a)))=c
Fn10898(m,0,2,9571327,a)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
e= -1
goto f
b:c=l1+20
g= *(*int32)(unsafe.Add(b,uint32(l1)+16))
h=Fn13534(m,c,g,a+12,a+8)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto g
}
j= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn11415(m,j)
b=m.M
k=m.ExcPending
if k==0{goto c
}
a:return 0
d:d=l1+20
goto e
}
func Fn2416(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,k,c,l,n,o,b,g,h,i,d,j int32
e=Fn18785(m,l0+24,0)
a=m.M
f= *_i32(a,uint32(e)+uint32(_consts[14]))
if f!=0{goto b
}
c:c=0
l= *_i32(a,uint32(l0)+20)
n= *_i32(a,uint32(l))
if base.B2i32(n==1)==0{j=c
goto d
}
o= *_i32(a,uint32(l0))
if o!=0{d=c
goto a
}
b= *_i32(a,uint32(l0)+1896)
if b==0{d=c
goto a
}
g= *_i32(a,uint32(b)+800)
*_i32(a,uint32(b)+800)=g+1
h=0
if h<g{goto e
}
i=h
f:d=i
a:j=d
d: *_i32(a,uint32(e)+uint32(_consts[14]))=j
return 0
b:Fn16556(m,f)
a=m.M
k=m.ExcPending
if k==0{goto c
}
return 0
e:i=b
goto f
}
func Fn2624(m*base.Module,l0 float64,l1 float64)float64{a:=m.M
var b,w,k,l,x,y,z,A,c,u,v,f,B,n,o,C float64
var D,E,F,d,g,G,p,q,H,I,J,K,e float64
var L,h,r,N,O,i,s,P,Q,j,t,R int32
if base.F64_ne(l0,float64(0))!=0{b=base.F64_mul(l0,float64(3.141592653589793))
L=m.G0
h=L-16
m.G0=h
r=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(r)<=1072243195{if uint32(r)<1045430272{c=b
}else{w=Fn37865(m,b,float64(0),0)
a=m.M
c=w
}
}else{if 2146435072<=uint32(r){c=base.F64_sub(b,b)
}else{N=Fn37864(m,b,h)
a=m.M
k= *_f64(a,uint32(h)+8)
l= *_f64(a,uint32(h))
switch N&3-1{case 0:y=Fn37863(m,l,k)
a=m.M
c=y
case 1:z=Fn37865(m,l,k,1)
a=m.M
c=base.F64_neg(z)
case 2:A=Fn37863(m,l,k)
a=m.M
c=base.F64_neg(A)
default:x=Fn37865(m,l,k,1)
a=m.M
c=x
}
}
}
m.G0=h+16
u=base.F64_div(c,b)
}else{u=float64(1)
}
v=base.F64_div(l0,l1)
f=base.F64_mul(v,float64(6.283185307179586))
O=m.G0
i=O-16
m.G0=i
s=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32))&2147483647
if uint32(s)<=1072243195{if uint32(s)<1044816030{d=float64(1)
}else{B=Fn37863(m,f,float64(0))
a=m.M
d=B
}
}else{if 2146435072<=uint32(s){d=base.F64_sub(f,f)
}else{P=Fn37864(m,f,i)
a=m.M
n= *_f64(a,uint32(i)+8)
o= *_f64(a,uint32(i))
switch P&3-1{case 0:D=Fn37865(m,o,n,1)
a=m.M
d=base.F64_neg(D)
case 1:E=Fn37863(m,o,n)
a=m.M
d=base.F64_neg(E)
case 2:F=Fn37865(m,o,n,1)
a=m.M
d=F
default:C=Fn37863(m,o,n)
a=m.M
d=C
}
}
}
m.G0=i+16
g=base.F64_mul(v,float64(3.141592653589793))
Q=m.G0
j=Q-16
m.G0=j
t=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(g))>>32))&2147483647
if uint32(t)<=1072243195{if uint32(t)<1044816030{e=float64(1)
}else{G=Fn37863(m,g,float64(0))
a=m.M
e=G
}
}else{if 2146435072<=uint32(t){e=base.F64_sub(g,g)
}else{R=Fn37864(m,g,j)
a=m.M
p= *_f64(a,uint32(j)+8)
q= *_f64(a,uint32(j))
switch R&3-1{case 0:I=Fn37865(m,q,p,1)
a=m.M
e=base.F64_neg(I)
case 1:J=Fn37863(m,q,p)
a=m.M
e=base.F64_neg(J)
case 2:K=Fn37865(m,q,p,1)
a=m.M
e=K
default:H=Fn37863(m,q,p)
a=m.M
e=H
}
}
}
m.G0=j+16
return base.F64_mul(base.F64_add(base.F64_mul(d,float64(0.07999999821186066)),base.F64_add(base.F64_mul(e,float64(0.5)),float64(0.41999998688697815))),u)
}
func Fn2625(m*base.Module,l0 float64,l1 float64)float64{var b,a,c float64
b=float64(0)
if base.F64_lt(l0,b)!=0{a=base.F64_neg(l0)
}else{a=l0
}
if base.F64_le(a,float64(0.5))!=0{return base.F64_sub(float64(0.75),base.F64_mul(a,a))
}
if base.F64_le(a,float64(1.5))!=0{c=base.F64_add(base.F64_add(base.F64_mul(a,base.F64_mul(a,float64(0.5))),base.F64_mul(a,float64(-1.5))),float64(1.125))
}else{c=b
}
return c
}
func Fn2653(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,d,j,k,e,l,n,f,o,p,g,q,h,b int32
c=0
i= *_i32(a,uint32(l1))
d=m.T0[i].(func(*base.Module,int32)int32)(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if d== -1{b=c
goto a
}
k= *_i32(a,uint32(l1))
e=m.T0[k].(func(*base.Module,int32)int32)(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if e== -1{b=c
goto a
}
n= *_i32(a,uint32(l1))
f=m.T0[n].(func(*base.Module,int32)int32)(m,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if f== -1{b=c
goto a
}
p= *_i32(a,uint32(l1))
g=m.T0[p].(func(*base.Module,int32)int32)(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if g== -1{b=c
goto a
}
h=1
if l0==0{b=h
goto a
}
*_i32(a,uint32(l0))=e<<8|f<<16|g<<24|d
b=h
a:return b
b:return 0
}
func Fn2743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,d,q,b,i,j,e,r,c,k,l,f,n,o,g,p int32
h=0
if h<l4{d=l4
}else{d=h
}
q= *_i32(a,uint32(l0)+8)
b=q-1
if d<b{i=d
}else{i=b
}
*_i32(a,uint32(l0)+uint32(_consts[15]))=i
j=0
if j<l3{e=l3
}else{e=j
}
r= *_i32(a,uint32(l0)+4)
c=r-1
if e<c{k=e
}else{k=c
}
*_i32(a,uint32(l0)+uint32(_consts[16]))=k
l=0
if l<l2{f=l2
}else{f=l
}
if f<b{n=f
}else{n=b
}
*_i32(a,uint32(l0)+uint32(_consts[17]))=n
o=0
if o<l1{g=l1
}else{g=o
}
if g<c{p=g
}else{p=c
}
*_i32(a,uint32(l0)+uint32(_consts[18]))=p
return
}
func Fn2851(m*base.Module,l0 int32,l1 int32,l2 int32){f:=m.M
var g,h,i,a,j,k,l,t,b,c,n,u,v,d,e,o int32
var p,q,r,s,w,x int32
g= *(*int32)(unsafe.Add(f,uint32(l0)))
h=int32(uint32(g)>>16)
i=g&65535
if l2!=0{a=l1
j=l2
k=i
l=h
for{t=int32(*(*uint8)(unsafe.Add(f,uint32(a))))
b=k+t
c=b+l
if 2147483647<=uint32(c){n=65521
u=base.I32_rem_u_s(c,n)
v=base.I32_rem_u_s(b,n)
d=v
e=u
}else{d=b
e=c
}
o=1
p=j-o
if p!=0{a=a+o
j=p
k=d
l=e
continue
}
break
break
}
q=d
r=e
}else{q=i
r=h
}
s=65521
w=base.I32_rem_u_s(q,s)
x=base.I32_rem_u_s(r,s)
*(*int32)(unsafe.Add(f,uint32(l0)))=w|x<<16
return
}
func Fn3061(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var k,d,b,l,n,e,o,p,q,r,c,f,g,h,s,i int32
var t,j int32
k=m.G0
d=k-16
m.G0=d
b= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+152)=0
l= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(b)+16)
e=Fn14354(m,l,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if e== -1{goto b
}
c= *_i32(a,uint32(b))
f= *_i32(a,uint32(c))
if f!= -1{goto c
}
d:g= *_i32(a,uint32(c)+4)
if g!= -1{goto e
}
f:h= *_i32(a,uint32(c)+8)
if h!= -1{goto g
}
h:s= *_i32(a,uint32(c)+20)
Fn38023(m,s)
a=m.M
i= *_i32(a,uint32(c)+24)
t= *_i32(a,uint32(c)+20)
if i!=t{goto i
}
j:Fn38023(m,c)
a=m.M
*_i32(a,uint32(b))=e
j=0
k:m.G0=d+16
return j
a:return 0
b:p= *_i32(a,uint32(b)+16)
q= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+4)=q
*_i32(a,uint32(d))=p
Fn10898(m,0,2,8892137,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j= -1
goto k
c:Fn37849(m,f)
a=m.M
goto d
e:Fn37849(m,g)
a=m.M
goto f
g:Fn37849(m,h)
a=m.M
goto h
i:Fn38023(m,i)
a=m.M
goto j
}
func Fn3091(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,e,f,c,i,g,j,d int32
h=m.G0
b=h-16
m.G0=b
e=1
f= *_i32(a,uint32(l2))
if f<0{d=e
}else{if uint32(l1)<uint32(f){d=e
}else{c=0
*_i32(a,uint32(l3))=c
i= *_i32(a,uint32(l2))
Fn35784(m,c,c,b+12,l0,i,-1,l3)
a=m.M
g= *_i32(a,uint32(l3))
if base.B2i32(g!=15)&base.B2i32(0<g)!=0{d=c
}else{*_i32(a,uint32(l3))=0
j= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l2))=j
d=1
}
}
}
m.G0=b+16
return d
}
func Fn3138(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,j,b,k,f,l,g,c,n,h,o,i,d,p,q,r int32
var s int32
e=0
j=m.G0
b=j-32
m.G0=b
k=int32(*_u8(a,uint32(l1)+8))
if k!=6{goto c
}
f=Fn3126(m,l1,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
g=f
c=f
d:n=int32(*_u8(a,uint32(l2)+8))
if n==6{goto e
}
i=l2
d=e
f:p=Fn13683(m,g,i)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=base.I64_extend_i32_s(p)
if c!=0{goto g
}
h:if d!=0{goto i
}
b:m.G0=b+32
return 0
c:g=l1
c=e
goto d
a:return 0
e:h=Fn3126(m,l2,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
i=h
d=h
goto f
g:Fn13803(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto h
i:Fn13803(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn3271(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,l,g,n,h,c,o,d,i,p,j,q,r,k,s int32
var b int32
e=0
f=int32(*_u16(a,uint32(l0)+4))
if f&1!=0{l=int32(*_u16(a,uint32(l1)+4))
b=l
}else{g=int32(*_u16(a,uint32(l1)+4))
if g&1!=0{b=e
}else{n= *_i32(a,uint32(l0)+8)
h=base.I32_extend16_s(f)
if h<0{c=n
}else{c=h>>5
}
o= *_i32(a,uint32(l1)+8)
d=base.I32_extend16_s(g)
if d<0{i=o
}else{i=d>>5
}
if c!=i{b=e
}else{p= *_i32(a,uint32(l1)+16)
if d&2!=0{j=l1+6
}else{j=p
}
q= *_i32(a,uint32(l0)+16)
r=int32(*_u16(a,uint32(l0)+4))
if r&2!=0{k=l0+6
}else{k=q
}
s=Fn37983(m,k,j,c<<1)
a=m.M
b=base.B2i32(base.B2i32(s==0)!=0)
}
}
}
return b&1
}
func Fn3423(m*base.Module,l0 int32)int32{a:=m.M
var S,T,b,U,l,V,q,h,n,W,r,X,Y,s,i,t int32
var Z,e,f,u,aa,o,v,w,ab,x,ac,y,z,A,j,B int32
var k,C,D,E,F,G,H,c,d,I,J,K,L,N,O,P int32
var Q,R,p int32
var g,ad,ae,af,ag,ah,ai,aj,ak,al,am int64
S= *_i32(a,uint32(l0)+24)
T= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(S-int32(uint32(T^-1)>>30)&1)<<4+88)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
g=0
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
l=b+40
Fn13598(m,l,l0)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
q=0
*_i32(a,uint32(l)+24)=q
h= *_i32(a,uint32(l0)+24)
if h==q{goto a
}
n=b+72
W=int32(*_u8(a,uint32(l0)+19))
if W&2==0{goto c
}
r= *_i32(a,uint32(l0)+216)
if r==0{goto c
}
X= *(*int32)(unsafe.Add(a,_consts[19]))
Y= *_i32(a,uint32(X+r))
s=Y
d:i= *_i32(a,uint32(s))
t=i+h<<4
Z=int32(*_u8(a,uint32(l0)))
if Z!=1{goto e
}
A=h&3
if A!=0{goto f
}
G=n
H=i
g:if uint32((h-1)&268435455)<3{goto a
}
c=G
d=H
h:af= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=af
ag= *_i64(a,uint32(d))
*_i64(a,uint32(c))=ag
I=24
ah= *_i64(a,uint32(d+I))
*_i64(a,uint32(c+I))=ah
J=16
ai= *_i64(a,uint32(d+J))
*_i64(a,uint32(c+J))=ai
K=40
aj= *_i64(a,uint32(d+K))
*_i64(a,uint32(c+K))=aj
L=32
ak= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=ak
N=48
al= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=al
O=56
am= *_i64(a,uint32(d+O))
*_i64(a,uint32(c+O))=am
P= -64
Q=d-P
if Q!=t{c=c-P
d=Q
goto h
}
a:if b!=0{goto i
}
R=27981276
j: *_i64(a,uint32(R))=0
p=0
*_i32(a,uint32(b)+32)=p
*_i32(a,uint32(b)+8)=p
*_i32(a,uint32(b)+24)=p
return l
b:return 0
c:s=l0+32
goto d
e:e=n
f=i
k:u=4
aa= *_i32(a,uint32(f+u))
o= *_i32(a,uint32(f))
v=8
w= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=w
*_i32(a,uint32(e+u))=aa
*_i32(a,uint32(e))=o
if w&65280!=0{goto l
}
m:x=12
ac= *_i32(a,uint32(f+x))
*_i32(a,uint32(e+x))=ac
y=16
z=f+y
if z!=t{e=e+y
f=z
goto k
}
goto a
l:ab= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ab+1
goto m
f:j=n
B=A
k=i
n:ad= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=ad
ae= *_i64(a,uint32(k))
*_i64(a,uint32(j))=ae
C=16
D=j+C
E=k+C
F=B-1
if F!=0{j=D
B=F
k=E
goto n
}
G=D
H=E
goto g
i:R=b
goto j
}
func Fn3433(m*base.Module,l0 int32){a:=m.M
var g,h,i,c,d,j,e,f,k,l,b,n,o,p,q,r int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
c= *_i32(a,uint32(l0)+48)
d=c-40
Fn3105(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=c-32
f= *_i32(a,uint32(e))
if f==0{goto c
}
b=f
d:n= *_i32(a,uint32(b))
o= *_i32(a,uint32(n)+40)
p=m.T0[o].(func(*base.Module,int32)int32)(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+88)=4
*_i64(a,uint32(l0)+80)=base.I64_extend_i32_s(p)
r=m.G0
m.G0=r+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c:Fn3102(m,d,27,9036502)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(e))
b=l
goto d
}
func Fn3450(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,i,j,c,k,b,d,l,n,o,p,q,r int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
Fn3096(m,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
if i!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
Fn3096(m,c-40)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b= *_i32(a,uint32(c-32))
if b==0{goto e
}
n= *_i32(a,uint32(b))
o= *_i32(a,uint32(n)+56)
p=m.T0[o].(func(*base.Module,int32)int32)(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(p)
b:r=m.G0
m.G0=r+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:Fn11501(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
e:d=0
Fn13876(m,d,8641601,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn3460(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,i,j,c,k,b,d,l,n,o,p,q,r int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
Fn3096(m,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
if i!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
Fn3096(m,c-40)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b= *_i32(a,uint32(c-32))
if b==0{goto e
}
n= *_i32(a,uint32(b))
o= *_i32(a,uint32(n)+76)
p=m.T0[o].(func(*base.Module,int32)int32)(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(p)
b:r=m.G0
m.G0=r+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:Fn11501(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
e:d=0
Fn13876(m,d,8641601,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn3595(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,c,h,i,j,k,l,n int32
var o,p,q,r int64
d=m.G0
b=d-16
m.G0=b
Fn3096(m,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
c=b+12
if c!=0{goto c
}
d:h=Fn13254(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=h
o=int64(*_u8(a,uint32(b)+12))
Fn11565(m,l1,o)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
p=int64(*_u8(a,uint32(b)+13))
Fn11565(m,l1,p)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
q=int64(*_u8(a,uint32(b)+14))
Fn11565(m,l1,q)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
r=int64(*_u8(a,uint32(b)+15))
Fn11565(m,l1,r)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e:m.G0=b+16
return
a:return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto e
c: *_i32(a,uint32(c))=17
goto d
}
func Fn3745(m*base.Module,l0 int32)int32{a:=m.M
var f,b,i,j,k,g,l,c,n,o,d,h,p,e int32
f=0
b= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+4)
if uint32(b)<uint32(i){goto b
}
if 4294967167<uint32(b){e=f
goto a
}
k= *_i32(a,uint32(l0))
g=b+128
l= *_i32(a,uint32(l0)+12)
c=Fn4328(m,k,g*l<<2)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
if c==0{e=f
goto a
}
*_i32(a,uint32(l0)+4)=g
*_i32(a,uint32(l0))=c
o= *_i32(a,uint32(l0)+8)
d=o
h=c
d: *_i32(a,uint32(l0)+8)=d+1
p= *_i32(a,uint32(l0)+12)
e=h+p*d
a:return e
b:j= *_i32(a,uint32(l0))
d=b
h=j
goto d
c:return 0
}
func Fn3757(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{d:=m.M
var e,f,g,a,h,b,c,k,i,l,j int32
if l0!=0{goto a
}
if l2==0{goto b
}
l=48
*(*uint8)(unsafe.Add(d,uint32(l1)))=uint8(l)
j=1
c:return j
a:if l3!=0{goto d
}
e=21365344
e:f=0
g=l0
f:a=f+1
h=int32(uint32(g)>>4)
if h!=0{f=a
g=h
goto f
}
b=l0
c=l1+a-1
g:k=int32(*(*uint8)(unsafe.Add(d,uint32(e+b&15))))
*(*uint8)(unsafe.Add(d,uint32(c)))=uint8(k)
i=int32(uint32(b)>>4)
if i!=0{b=i
c=c-1
goto g
}
j=a
goto c
d:e=21365376
goto e
b:return 0
}
func Fn3768(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,k,f,g,l,h,n,i,o,p,j,q,c int32
if l0==0{goto c
}
d=32
if uint32(l1)<=uint32(d){goto d
}
b=l1
e: *_i32(a,uint32(l0)+12)=b
e=Fn3740(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0))=e
f=int32(uint32(b)>>1)
g=Fn3758(m,e,f,40)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if g!=0{c=g
goto b
}
h=Fn3747(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+4)=h
i=Fn3776(m,h,f*12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if i!=0{c=i
goto b
}
p= *_i32(a,uint32(l0)+12)
j=Fn4329(m,p,4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+8)=j
if j==0{goto f
}
*_i32(a,uint32(l0)+16)=40
c=0
b:return c
c:return 3
d:b=d
goto e
a:return 0
f:return 2
}
func Fn3776(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,k,f,l,b,n,g,o,h,p,i,c,j,d int32
if l0==0{goto c
}
if l1==0{goto d
}
e=Fn3740(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0))=e
f=Fn3773(m,e,l1+4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f!=0{d=f
goto b
}
b=Fn3747(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+4)=b
if b!=0{goto e
}
c=3
f:if c!=0{d=c
goto b
}
j=0
*_i32(a,uint32(l0)+8)=j
d=j
b:return d
c:return 3
d:return 9
a:return 0
e:g=Fn3740(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b))=g
h=Fn3758(m,g,512,24)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if h!=0{goto g
}
*_i64(a,uint32(b)+4)=0
i=0
h:c=i
goto f
g:i=h
goto h
}
func Fn3796(m*base.Module,l0 int32){a:=m.M
var e,h,i,b,f,g,j,k,n,c,d,l int32
e=0
h= *_i32(a,uint32(l0)+4)
if h==e{*_i32(a,uint32(l0)+4)=0
return
}
i= *_i32(a,uint32(l0))
b=e
f=e
g=h
for{j=int32(*_u8(a,uint32(f+i)))
k=j-9
if 23<uint32(k){c=b
d=g
}else{if int32(1)<<(uint(k)%32)&8388635==0{c=b
d=g
}else{*_u8(a,uint32(b+i))=uint8(j)
n= *_i32(a,uint32(l0)+4)
c=b+1
d=n
}
}
l=f+1
if uint32(l)<uint32(d){b=c
f=l
g=d
continue
}
break
break
}
*_i32(a,uint32(l0)+4)=c
return
}
func Fn3915(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+44)
switch b-1{case 0:goto c
default:case 2:goto d
case 3:goto e
case 6:goto f
case 7:goto g
case 8:goto h
case 9:goto i
case 10:goto j
}
t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(t)+84)
v=Fn3782(m,u,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return v
b:return 0
j:r=Fn3928(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return r
i:p=Fn3930(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return p
h:n=Fn3928(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return n
g:k=Fn3927(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return k
f:i=Fn3946(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
e:g=Fn3923(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
d:e=Fn3927(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return e
c:c=Fn3936(m,l0)
a=m.M
d=m.ExcPending
if d==0{return c
}
a:return 0
}
func Fn4115(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,e,f,g,h,i,j,k,l,a,n int32
c=m.G0
d=m.G4
if c-d<65536{goto d
}
e=m.G0
m.G0=e-32
if 198<=uint32(l1){goto e
}
if 7<uint32(l2){goto a
}
h= *(*int32)(unsafe.Add(b,uint32(l1<<5+l2<<2)+uint32(_consts[20])))
i=m.T0[h].(func(*base.Module,int32)int32)(m,l0)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
a=i
c:if a!=0{goto f
}
g:n=m.G0
m.G0=n+32
return a
d:base.Wasm_trap_unreachable()
for{}
a:k=Fn3934(m,l0)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
a=k
goto c
e:if l2-2!=0{goto a
}
f=Fn4134(m,l0)
b=m.M
g=m.ExcPending
if g==0{a=f
goto c
}
b:return 0
f: *(*int32)(unsafe.Add(b,uint32(a)+12))=l2
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
goto g
}
func Fn4268(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,A,q,h,r,B,e,s,t,u,C,D,f,E,F,G int32
var v,w,i,H,I,J,x,K,L,N,O,P,y,z,Q,R int32
var S,g,d,T,U,V,c,b,W,X,l,Y,n,o,p,Z int32
var aa,ab,ac,ad,j int32
k=0
A=m.G0
q=16
h=A-q
m.G0=h
r=h+12
B=m.G0
e=B-q
m.G0=e
*_i32(a,uint32(r))=k
s=0
t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(t)+8)
if u==s{f=s
goto h
}
C= *_i32(a,uint32(t))
D= *_i32(a,uint32(C+u<<2-4))
f=D
h:E=int32(*_u8(a,uint32(l0)+40))
if E!=1{g=f
goto a
}
F= *_i32(a,uint32(f)+12)
if F!=2{d=f
goto b
}
G= *_i32(a,uint32(f)+4)
v=G-178
if 11<uint32(v){d=f
goto b
}
if int32(1)<<(uint(v)%32)&2371==0{d=f
goto b
}
w=Fn4325(m,l0,181,e+12)
a=m.M
i=Fn4325(m,l0,178,e+8)
a=m.M
if w!=0{goto i
}
if i!=0{goto f
}
x= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(x)+8)
if K==0{goto j
}
L= *_i32(a,uint32(x))
N= *_i32(a,uint32(L))
g=N
a:if g!=0{d=g
goto b
}
c=0
c:m.G0=e+16
if c==0{j=k
goto d
}
b=Fn4269(m,l0,l1,l2)
a=m.M
W=m.ExcPending
if W!=0{goto e
}
if b==0{j=k
goto d
}
X= *_i32(a,uint32(h)+12)
if X==1{goto k
}
p= *_i32(a,uint32(c)+36)
if p!=0{goto l
}
*_i32(a,uint32(c)+32)=b
m: *_i32(a,uint32(b)+24)=p
*_i32(a,uint32(b)+20)=0
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(c)+36)=b
n:Z= *_i32(a,uint32(l0)+16)
aa=Fn3749(m,Z,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto e
}
if aa==0{goto o
}
ac=Fn4117(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto e
}
j=ac
d:m.G0=h+16
return j
b:T= *_i32(a,uint32(d)+4)
if T!=181{c=d
goto c
}
U= *_i32(a,uint32(d)+12)
if U!=2{c=d
goto c
}
V= *_i32(a,uint32(d)+92)
c=V
goto c
f:O= *_i32(a,uint32(i)+28)
if O!=0{goto p
}
P= *_i32(a,uint32(e)+8)
y=P-1
z= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(z)+8)
if uint32(Q)<=uint32(y){goto q
}
R= *_i32(a,uint32(z))
S= *_i32(a,uint32(R+y<<2))
g=S
goto a
i:if i!=0{goto r
}
s:J= *_i32(a,uint32(w)+92)
c=J
goto c
r:H= *_i32(a,uint32(e)+12)
I= *_i32(a,uint32(e)+8)
if uint32(H)<=uint32(I){goto f
}
goto s
j:g=0
goto a
p: *_i32(a,uint32(r))=1
g=i
goto a
q:g=0
goto a
e:return 0
k:l= *_i32(a,uint32(c)+24)
if l!=0{goto t
}
n= *_i32(a,uint32(c)+28)
if n==0{goto u
}
*_i32(a,uint32(n)+32)=b
o=n
g: *_i32(a,uint32(b)+24)=l
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+28)=o
*_i32(a,uint32(c)+24)=b
goto n
t: *_i32(a,uint32(l)+20)=b
Y= *_i32(a,uint32(c)+28)
o=Y
goto g
u:o=0
goto g
l: *_i32(a,uint32(p)+20)=b
goto m
o:j=b
goto d
}
func Fn4364(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,d,g,e,h,f,a int32
b=0
d=l1-l0
if uint32(d)<2{a=b
}else{g=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
if 25<uint32((g&223-65)&255){a=b
}else{e=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+1)))
if base.B2i32(e!=124)&base.B2i32(e!=58)!=0{a=b
}else{if d==2{a=1
}else{h=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+2)))
f=h-35
if 57<uint32(f&255){a=0
}else{a=base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425))>>(uint(base.I64_extend_i32_u(f))%64)))
}
}
}
}
}
return a&1
}
func Fn4366(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,h,e,i,j,f,k,l,n,o,g int32
var p int64
_=l
b= *_i32(a,uint32(l0))
if b==0{goto b
}
c= *_i32(a,uint32(l1))
if c!=0{goto c
}
f=b
d:k= *_i32(a,uint32(l0)+4)
l=Fn3789(m,l1,l2,f,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l1))
if o!=0{goto e
}
g=2
f:return g
b:p= *_i64(a,uint32(l0))
*_i64(a,uint32(l1))=p
return 0
c:d= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l1)+4)
if uint32(d)<=uint32(h){goto g
}
Fn3790(m,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0))
f=j
goto d
g:e=d+1
if e!=0{goto h
}
i:return 0
h:base.MemoryCopy(m,c,b,e)
goto i
a:return 0
e:g=0
goto f
}
func Fn4485(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var g,a,h,c,i,d,j,e,k,l,f int32
g=m.G0
a=g-16
m.G0=a
h= *(*int32)(unsafe.Add(b,_consts[21]))
if l2!=0{goto a
}
c=h
b:i= *(*int32)(unsafe.Add(b,_consts[22]))
if l2!=0{goto c
}
d=i
d:if d==1{goto e
}
f: *(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
e=0
k=Fn4434(m,a+12,a+8,1,c,d,e,e)
b=m.M
l=m.ExcPending
if l!=0{goto g
}
f=k
h:m.G0=a+16
return f
a:c=l2
goto b
c:d=l3
goto d
e:j= *(*int32)(unsafe.Add(b,uint32(c)))
if j==23254548{f=0
goto h
}
goto f
g:return 0
}
func Fn4503(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,g,h,d,e,i,b,j,c,k,l,n,o,p,q int32
f= *_i32(a,uint32(l5)+12)
g=Fn36128(m,l4,l0,l1,f)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
d=g<<2
e= *_i32(a,uint32(l5)+12)
i= *_i32(a,uint32(e)+8)
b= *_i32(a,uint32(d+i))
if b<0{goto a
}
j= *_i32(a,uint32(e)+12)
c= *_i32(a,uint32(j+d))
if c<=b{goto a
}
k= *_i32(a,uint32(l5)+8)
if uint32(k)<uint32(c){goto a
}
l= *_i32(a,uint32(l5))
n= *_i32(a,uint32(l5)+4)
Fn11556(m,l,l0,l1-l0,n+b,c-b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
return 0
a:p= *_i32(a,uint32(l5))
Fn11552(m,p,l0,l1-l0,0)
a=m.M
q=m.ExcPending
if q==0{return 0
}
b:return 0
}
func Fn4713(m*base.Module,l0 int32)int32{var a int32
switch l0-33{case 0,1,2,3,4,5,9,26,27,28,29,31,58,60,61,62,63,90,91,92:a=1
default:a=0
}
return a
}
func Fn4723(m*base.Module,l0 int32)int32{var b,c,d,a int32
b=l0-65
if uint32(b&255)<26{a=b
goto a
}
if uint32((l0-97)&255)<=25{goto b
}
c=255
if uint32((l0-48)&c)<=9{goto c
}
d=l0-43
if 2<uint32(d&255){a=c
goto a
}
a=int32(base.Ui32(int32(16531262))>>(uint(d<<3&248)%32))
a:return a&255
b:return(l0-71)&255
c:return(l0+4)&255
}
func Fn4822(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,c,d,e,j,k,l,n,o,p int32
_=o
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
i= *_i32(a,uint32(l0)+16)
c=i-16
d= *_i32(a,uint32(c))
if d==0{goto d
}
if d!=0{}
e: *_i32(a,uint32(b)+12)=3555
k=Fn13254(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=k
n= *_i32(a,uint32(c))
o=Fn36492(m,n,b+12,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
d:e=0
Fn13876(m,e,9058008,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto e
}
func Fn4881(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,g,h,i,j,c,k,l,d,n,o,p,q,r,e int32
f=m.G0
b=f-16
m.G0=b
*_i64(a,uint32(b))=0
Fn4889(m,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(b)+12)
Fn4891(m,b,l2,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn4890(m,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c= *_i32(a,uint32(b))
if c!=0{goto b
}
e=0
c:m.G0=b+16
return e
a:return 0
b:k= *_i32(a,uint32(c)+16)
l=0
*_u8(a,uint32(c+k)+20)=uint8(l)
d= *_i32(a,uint32(b))
n= *_i32(a,uint32(d)+16)
o=Fn11472(m,d+20,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0))=o
q= *_i32(a,uint32(b))
r= *_i32(a,uint32(q)+16)
*_i32(a,uint32(l1))=r
e=1
goto c
}
func Fn5159(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var x,b,d,c,f,j,k,l,y,n,o,p,q,r,g,s int32
var t,u,v,z,w,h,e,A,B,i int32
x=m.G0
b=x-32
m.G0=b
d=l1+20
a:c=d+1
f=int32(*_i8(a,uint32(d)))
j=f&255
if j==32{d=c
goto a
}
if 4294967290<uint32(f-14){d=c
goto a
}
k=1
switch j-43{case 0:l=k
goto b
default:case 2:goto d
}
n=c-1
o=f
p=k
e:q=0
r=o-48
if uint32(r)<=9{goto f
}
h=q
g:if p!=0{goto h
}
e=h
i:if e<=199{goto j
}
if 1000001<=uint32(e){goto k
}
*_i64(a,uint32(l2+l3))=base.I64_extend_i32_s(e)
i=0
c:m.G0=b+32
return i
b:y=int32(*_i8(a,uint32(c)))
n=c
o=y
p=l
goto e
d:l=0
goto b
f:g=n+1
s=r
t=q
l:u=10
v=t*u-s
z=int32(*_i8(a,uint32(g)))
w=z-48
if uint32(w)<uint32(u){g=g+1
s=w
t=v
goto l
}
h=v
goto g
h:e=0-h
goto i
j: *_i32(a,uint32(b))=200
Fn5134(m,2,9819723,b)
a=m.M
A=m.ExcPending
if A==0{i= -1
goto c
}
m:return 0
k: *_i32(a,uint32(b)+16)=1000000
Fn5134(m,2,9819663,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto m
}
i= -1
goto c
}
func Fn5333(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,c,l,b,d,n,e,o,p,q,f,g int32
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
c= *(*int32)(unsafe.Add(a,_consts[23]))
if c!=0{goto d
}
e:return
c:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
d:l= *(*int32)(unsafe.Add(a,_consts[24]))
b=l
d=c<<5
f:n=int32(*_u8(a,uint32(b+8)))
if n!=0{goto g
}
b:f=32
g=d-f
if g!=0{b=b+f
d=g
goto f
}
goto e
g:e= *_i32(a,uint32(b))
o= *_i32(a,uint32(e))
p= *_i32(a,uint32(e)+4)
Fn11572(m,l1,o,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn5409(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,k,d,l,e,f,g,n,o,p,q,h,i,j,r,s int32
var t,c int32
b= *_i32(a,uint32(l0))
k= *_i32(a,uint32(b)+16)
d=Fn13252(m,k+48,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d!=0{c=d
goto c
}
e=b-32
f= *_i32(a,uint32(e))
if f==0{goto b
}
g= *_i32(a,uint32(f)+56)
if g==0{goto d
}
i=g
e:j=Fn13252(m,i,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if j!=0{c=j
goto c
}
b:s=Fn13579(m,l0,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=s
c:return c
a:return 0
d:n= *_i32(a,uint32(b-28))
o=Fn5364(m,n-8,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q= *_i32(a,uint32(e))
h= *_i32(a,uint32(q)+56)
if h==0{goto b
}
i=h
goto e
}
func Fn5489(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,f,g,k,l,n,o,p,c,d,q,r,e int32
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i!=0{goto c
}
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f-8))
k= *_i32(a,uint32(g)+60)
if k==0{goto d
}
p= *_i32(a,uint32(g)+4)
c= *_i32(a,uint32(p))
d=0
if c==d{e=d
goto b
}
q= *_i32(a,uint32(c)+256)
if q!=0{e=d
goto b
}
r= *_i32(a,uint32(c)+728)
e=r
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(e)
a:m.G0=b+16
return
c:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto a
}
e:return
d:l= *_i32(a,uint32(f)+16)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=n+20
Fn13876(m,0,9022203,b)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
goto a
goto a
}
func Fn5539(m*base.Module,l0 int32){a:=m.M
var b,e,d,f,c,g,h,i,j int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:return
b:Fn5540(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
d= *_i32(a,uint32(b))
if d!=0{goto d
}
e:c= *_i32(a,uint32(b)+16)
if c!=0{goto f
}
g:i=int32(*_u8(a,uint32(l0)+16))
if i&1!=0{goto h
}
Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
i: *_i32(a,uint32(l0)+4)=0
goto c
a:return
d:Fn23087(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b))=0
goto e
f:g=int32(*_u8(a,uint32(l0)+16))
if g&1!=0{goto j
}
Fn11415(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
k: *_i32(a,uint32(b)+16)=0
goto g
j:Fn38023(m,c)
a=m.M
goto k
h:Fn38023(m,b)
a=m.M
goto i
}
func Fn5749(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,a,f,g,h,i,c,j,k,l,n,o,d int32
e=m.G0
a=e-32
m.G0=a
f=1
*(*uint8)(unsafe.Add(b,uint32(a)+15))=uint8(f)
g= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+28
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+20
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+15
h=Fn11538(m,g,9136247,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!= -1{goto b
}
c:m.G0=a+32
return
a:return
b:c=2
j= *(*int32)(unsafe.Add(b,uint32(a)+28))
k= *(*int32)(unsafe.Add(b,uint32(a)+20))
l=int32(*(*uint8)(unsafe.Add(b,uint32(a)+15)))
n=Fn5841(m,j,k,a+24,a+16,l,c,1)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto d
}
d=3
e: *(*int32)(unsafe.Add(b,uint32(l1)+8))=d
goto c
d:d=c
goto e
}
func Fn5751(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto b
}
d=Fn13254(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
Fn11572(m,l1,9385462,3)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn11572(m,l1,9425641,5)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn11572(m,l1,9380586,7)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn11572(m,l1,9409776,7)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn11572(m,l1,9256246,7)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn11572(m,l1,9377628,14)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11572(m,l1,9409421,14)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn6050(m*base.Module,l0 int32)int32{a:=m.M
var o,R,S,f,T,k,U,p,g,l,V,q,W,X,r,h int32
var s,Y,d,e,t,Z,n,u,v,aa,w,ab,x,y,z,i int32
var A,j,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P,Q int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
o=1
R= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l0)+16)
f=Fn11470(m,o,(R-int32(uint32(S^-1)>>30)&o)<<4+56)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
*_i32(a,uint32(f))=0
k=f+8
Fn13598(m,k,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
g= *_i32(a,uint32(l0)+24)
if g==p{goto a
}
l=f+40
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[19]))
X= *_i32(a,uint32(W+q))
r=X
d:h= *_i32(a,uint32(r))
s=h+g<<4
Y=int32(*_u8(a,uint32(l0)))
if Y!=1{goto e
}
z=g&3
if z!=0{goto f
}
F=l
G=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=F
c=G
h:ae= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(c))
*_i64(a,uint32(b))=af
H=24
ag= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ag
I=16
ah= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ah
J=40
ai= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ai
K=32
aj= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=aj
L=48
ak= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=ak
N=56
al= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=al
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a:Q=27996204
base.MemoryCopy(m,Q,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[25]))=4574
*(*int32)(unsafe.Add(a,_consts[26]))=8
*_i32(a,uint32(f)+28)=Q
*(*int32)(unsafe.Add(a,_consts[27]))=0
return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=h
i:t=4
Z= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Z
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
ab= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=ab
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:aa= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aa+1
goto k
f:i=l
A=z
j=h
l:ac= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ac
ad= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ad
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
func Fn6462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,c int32
d=m.G0
a=d-32
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+16))=a+28
f=Fn11538(m,e,9223099,a+16)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c= -1
c:m.G0=a+32
return c
a:return 0
b:h=Fn37997(m,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)))=l3
*(*int32)(unsafe.Add(b,uint32(a)+4))=h
i= *(*int32)(unsafe.Add(b,uint32(a)+28))
*(*int32)(unsafe.Add(b,uint32(a)+8))=i
j=Fn6514(m,l2,l6,l4,9263237,9198487,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l5)))=j
c=0
goto c
}
func Fn6516(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,j,e,f,b,k,g,c,h,l int32
d= *_i32(a,uint32(l0)+136)
if d==0{return 0
}
i= *_i32(a,uint32(l2))
j= *_i32(a,uint32(d)+16)
e=i+j
f=1
b=Fn11470(m,e+f,f)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
g= *_i32(a,uint32(l0)+136)
c= *_i32(a,uint32(g)+16)
if c!=0{base.MemoryCopy(m,b,g+20,c)
}else{}
h= *_i32(a,uint32(l2))
if h!=0{l= *_i32(a,uint32(l1))
base.MemoryCopy(m,c+b,l,h)
}else{}
*_i32(a,uint32(l2))=e
*_i32(a,uint32(l1))=b
return 1
}
func Fn6536(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,b,c,g,h,i,j,k,l,n,o,d int32
var p int64
_=n
e=0
f=m.G0
b=f-32
m.G0=b
c=Fn6501(m,l2,b+28)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c==0{goto c
}
*_i32(a,uint32(b)+16)=0
Fn6537(m,c,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn11415(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=int32(*_u16(a,uint32(l2)+148))
if j==0{goto d
}
l= *_i32(a,uint32(l3))
n=Fn13302(m,l,b+8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=e
b:m.G0=b+32
return d
a:return 0
c: *_i32(a,uint32(l1)+8)=2
d= -1
goto b
d:k= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=k
p= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=p
d=e
goto b
}
func Fn6548(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,c,d,h,i,j,b,k,e,l,f int32
g=m.G0
c=g-16
m.G0=c
d=Fn6501(m,l2,c+12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d!=0{goto b
}
b=0
c:k=int32(*_u16(a,uint32(l2)+148))
if k==0{goto d
}
Fn11567(m,l3,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e:if b!=0{goto f
}
f= -1
g:m.G0=c+16
return f
a:return 0
b:i=int32(*_u8(a,uint32(d)))
Fn11415(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=base.B2i32(i==43)
goto c
d:if b!=0{goto h
}
e=2
i: *_i32(a,uint32(l1)+8)=e
goto e
h:e=3
goto i
f: *_i64(a,uint32(l2)+128)=base.I64_extend_i32_u(l4)
f=0
goto g
}
func Fn6632(m*base.Module,l0 int32)int32{a:=m.M
var o,R,S,f,T,k,U,p,g,l,V,q,W,X,r,h int32
var s,Y,d,e,t,Z,n,u,v,aa,w,ab,x,y,z,i int32
var A,j,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P,Q int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
o=1
R= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l0)+16)
f=Fn11470(m,o,(R-int32(uint32(S^-1)>>30)&o)<<4+56)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
*_i32(a,uint32(f))=0
k=f+8
Fn13598(m,k,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
g= *_i32(a,uint32(l0)+24)
if g==p{goto a
}
l=f+40
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[19]))
X= *_i32(a,uint32(W+q))
r=X
d:h= *_i32(a,uint32(r))
s=h+g<<4
Y=int32(*_u8(a,uint32(l0)))
if Y!=1{goto e
}
z=g&3
if z!=0{goto f
}
F=l
G=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=F
c=G
h:ae= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(c))
*_i64(a,uint32(b))=af
H=24
ag= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ag
I=16
ah= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ah
J=40
ai= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ai
K=32
aj= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=aj
L=48
ak= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=ak
N=56
al= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=al
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a:Q=27996332
base.MemoryCopy(m,Q,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[28]))=4940
*(*int32)(unsafe.Add(a,_consts[29]))=8
*_i32(a,uint32(f)+28)=Q
*(*int32)(unsafe.Add(a,_consts[30]))=0
return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=h
i:t=4
Z= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Z
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
ab= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=ab
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:aa= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aa+1
goto k
f:i=l
A=z
j=h
l:ac= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ac
ad= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ad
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
func Fn6674(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,t,b,c,n,d,e,u,f,g,h,o,p,q,i int32
var r,j,v,s int32
k=0
l= *_i32(a,uint32(l0))
if k<l{goto c
}
d:return 0
c:t= *_i32(a,uint32(l0)+4)
b=t
c=k
n=l
e:d= *_i32(a,uint32(b))
if d!=l1{goto f
}
g:v= *_i32(a,uint32(l0)+8)
return v-c
a:s=n-1
if s!=0{b=b+4
c=c-16
n=s
goto e
}
goto d
f:e= *_i32(a,uint32(l1)+16)
u= *_i32(a,uint32(d)+16)
if e!=u{goto a
}
f=0
if e==f{j=f
goto b
}
g=l1+20
h=d+20
o=e
h:p=int32(*_u8(a,uint32(g)))
q=int32(*_u8(a,uint32(h)))
if p==q{goto i
}
j=p-q
b:if j!=0{goto a
}
goto g
i:i=1
r=o-i
if r!=0{g=g+i
h=h+i
o=r
goto h
}
j=f
goto b
}
func Fn6699(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,k,f,av,N,aw,t,u,ax,O,ay,v,w,az,P,l int32
var Q,g,h,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,e,b int32
var x,n,aL,R,i,S,c,aM,T,U,o,V,y,z,aN,aO int32
var W,p,X,aP,A,Y,Z,aa,ab,B,aQ,ac,aR,ad,q,ae int32
var C,D,aS,aT,af,r,ag,aU,E,ah,ai,aj,ak,F,aV,al int32
var aW,am,an,G,ao,H,I,aX,ap,s,aq,ar,J,aY,aZ,K int32
var as,at,L,a0,au,a1,d,a2 int32
_=aB
j=0
k= *_i32(a,uint32(l1)+20)
f= *_i32(a,uint32(l2))
av= *_i32(a,uint32(l1)+8)
N=av&4
if N!=0{goto g
}
if uint32(k)<=uint32(f){g=j
goto b
}
ay= *_i32(a,uint32(l1)+16)
v=f
w=ay+f<<5+8
h:az=int32(*_u8(a,uint32(w)))
if az!=0{l=v
goto d
}
P=v+1
if k!=P{v=P
w=w+32
goto h
}
g=j
b:h=g
i:if h==0{goto j
}
aD=int32(*_u8(a,uint32(h)+8))
if aD!=6{goto k
}
l:aF= *_i32(a,uint32(h))
*_i32(a,uint32(l3)+24)=aF+20
aG= *_i32(a,uint32(h))
aH= *_i32(a,uint32(aG)+16)
*_i32(a,uint32(l3)+28)=aH
aI= *_i32(a,uint32(l0))
aJ=Fn6516(m,aI,l3+24,l3+28)
a=m.M
aK=m.ExcPending
if aK!=0{goto e
}
*_i32(a,uint32(l3)+32)=aJ
e= *_i32(a,uint32(l3)+24)
b= *_i32(a,uint32(l3)+28)
x=0
if b<=x{i=x
goto f
}
n=x
m:aL=int32(*_u8(a,uint32(e+n)))
if aL==123{i=n
goto f
}
R=n+1
if b!=R{n=R
goto m
}
n:if b<=0{goto o
}
U=0
if b!=1{goto p
}
ab=e
B=U
q:aQ=int32(*_u8(a,uint32(ab)))
ac=8
aR=int32(*_u16(a,uint32((aQ^int32(uint32(B&65280)>>(uint(ac)%32)))<<1)+uint32(_consts[31])))
d=aR^B<<(uint(ac)%32)
a:a2=d&16383
*_u16(a,uint32(l3)+36)=uint16(a2)
return 0
d:if uint32(k)<=uint32(l){g=j
goto b
}
Q= *_i32(a,uint32(l1)+16)
if N!=0{goto r
}
g=Q+l<<5
goto b
g:if uint32(k)<=uint32(f){g=j
goto b
}
aw= *_i32(a,uint32(l1)+16)
t=f
u=aw+f<<4+8
s:ax=int32(*_u8(a,uint32(u)))
if ax!=0{l=t
goto d
}
O=t+1
if k!=O{t=O
u=u+16
goto s
}
g=j
goto b
r:h=Q+l<<4
goto i
j:aA= *(*int32)(unsafe.Add(a,_consts[32]))
aB=Fn11970(m,aA,8648449,0)
a=m.M
aC=m.ExcPending
if aC==0{return-1
}
e:return 0
k:Fn13646(m,h)
a=m.M
aE=m.ExcPending
if aE!=0{goto e
}
goto l
t:if c<=0{goto u
}
am=e+i
an=0
if c!=1{goto v
}
at=am
L=an
w:a0=int32(*_u8(a,uint32(at)+1))
au=8
a1=int32(*_u16(a,uint32((a0^int32(uint32(L&65280)>>(uint(au)%32)))<<1)+uint32(_consts[31])))
d=a1^L<<(uint(au)%32)
goto a
c:if b<=0{goto x
}
ad=0
if b!=1{goto y
}
ak=e
F=ad
z:aV=int32(*_u8(a,uint32(ak)))
al=8
aW=int32(*_u16(a,uint32((aV^int32(uint32(F&65280)>>(uint(al)%32)))<<1)+uint32(_consts[31])))
d=aW^F<<(uint(al)%32)
goto a
A:if i^-1+b==c{goto c
}
if c!=0{goto t
}
goto c
f:if b==i{goto n
}
S=i+1
if b<=S{goto c
}
c=0
B:aM=int32(*_u8(a,uint32(c+(e+S))))
if aM==125{goto A
}
T=c+1
if i^-1+b!=T{c=T
goto B
}
goto c
o:d=0
goto a
p:o=e
V=b&2147483646
y=U
C:z=1
aN=int32(*_u8(a,uint32(o+z)))
aO=int32(*_u8(a,uint32(o)))
W=65280
p=8
X=int32(*_u16(a,uint32((aO^int32(uint32(y&W)>>(uint(p)%32)))<<(uint(z)%32))+uint32(_consts[31])))
aP=int32(*_u16(a,uint32((aN^int32(uint32((X^y<<(uint(p)%32))&W)>>(uint(p)%32)))<<(uint(z)%32))+uint32(_consts[31])))
A=aP^X<<(uint(p)%32)
Y=2
Z=o+Y
aa=V-Y
if aa!=0{o=Z
V=aa
y=A
goto C
}
if b&1==0{d=A
goto a
}
ab=Z
B=A
goto q
x:d=0
goto a
y:q=e
ae=b&2147483646
C=ad
D:D=1
aS=int32(*_u8(a,uint32(q+D)))
aT=int32(*_u8(a,uint32(q)))
af=65280
r=8
ag=int32(*_u16(a,uint32((aT^int32(uint32(C&af)>>(uint(r)%32)))<<(uint(D)%32))+uint32(_consts[31])))
aU=int32(*_u16(a,uint32((aS^int32(uint32((ag^C<<(uint(r)%32))&af)>>(uint(r)%32)))<<(uint(D)%32))+uint32(_consts[31])))
E=aU^ag<<(uint(r)%32)
ah=2
ai=q+ah
aj=ae-ah
if aj!=0{q=ai
ae=aj
C=E
goto D
}
if b&1==0{d=E
goto a
}
ak=ai
F=E
goto z
u:d=0
goto a
v:G=am
ao=c&2147483646
H=an
E:I=1
aX=int32(*_u8(a,uint32(G+I)))
ap=65280
s=8
aq=int32(*_u16(a,uint32((aX^int32(uint32(H&ap)>>(uint(s)%32)))<<(uint(I)%32))+uint32(_consts[31])))
ar=2
J=G+ar
aY=int32(*_u8(a,uint32(J)))
aZ=int32(*_u16(a,uint32((int32(uint32((aq^H<<(uint(s)%32))&ap)>>(uint(s)%32))^aY)<<(uint(I)%32))+uint32(_consts[31])))
K=aZ^aq<<(uint(s)%32)
as=ao-ar
if as!=0{G=J
ao=as
H=K
goto E
}
if c&1==0{d=K
goto a
}
at=J
L=K
goto w
}
func Fn7069(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j,k int32
var l int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto b
}
k=int32(*_u8(a,uint32(b)))
if k==2{goto c
}
*_i32(a,uint32(l1)+8)=2
d:return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
b:c= *(*int32)(unsafe.Add(a,_consts[33]))
if c!=0{goto f
}
g:d=0
Fn13876(m,d,8521472,d)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
return
f:h= *_i32(a,uint32(c)+16)
i= *(*int32)(unsafe.Add(a,_consts[34]))
if h==i{goto d
}
goto g
c:l=int64(*_u32(a,uint32(b)+108))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=l
return
}
func Fn7070(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j,k int32
var l int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto b
}
k=int32(*_u8(a,uint32(b)))
if k==2{goto c
}
*_i32(a,uint32(l1)+8)=2
d:return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
b:c= *(*int32)(unsafe.Add(a,_consts[33]))
if c!=0{goto f
}
g:d=0
Fn13876(m,d,8521472,d)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
return
f:h= *_i32(a,uint32(c)+16)
i= *(*int32)(unsafe.Add(a,_consts[34]))
if h==i{goto d
}
goto g
c:l=int64(*_u32(a,uint32(b)+112))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=l
return
}
func Fn7102(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,c,j,k,d,l,n,e,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==0{goto b
}
n= *_i32(a,uint32(b)+8)
e= *_i32(a,uint32(n)+8)
if e&2097152!=0{goto c
}
if e&262141==128{goto d
}
f=2
e: *_i32(a,uint32(l1)+8)=f
f:return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
g:return
b:c= *(*int32)(unsafe.Add(a,_consts[33]))
if c!=0{goto h
}
i:d=0
Fn13876(m,d,8521472,d)
a=m.M
l=m.ExcPending
if l!=0{goto g
}
return
h:j= *_i32(a,uint32(c)+16)
k= *(*int32)(unsafe.Add(a,_consts[34]))
if j==k{goto f
}
goto i
c: *_i32(a,uint32(l1)+8)=2
return
d:f=3
goto e
}
func Fn7141(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,c,j,k,d,l,n,o,p,e,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==0{goto b
}
n=int32(*_u8(a,uint32(b)+5))
if n&32!=0{goto c
}
f=2
d: *_i32(a,uint32(l1)+8)=f
e:return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[33]))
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
k= *(*int32)(unsafe.Add(a,_consts[34]))
if j==k{goto e
}
goto h
c:o= *_i32(a,uint32(b)+28)
p=int32(*_u8(a,uint32(o-9)))
if p&32!=0{goto i
}
e=3
j:f=e
goto d
i:e=2
goto j
}
func Fn7143(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,c,j,k,d,l,n,o,p,e,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==0{goto b
}
n=int32(*_u8(a,uint32(b)+5))
if n&32!=0{goto c
}
f=2
d: *_i32(a,uint32(l1)+8)=f
e:return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[33]))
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
k= *(*int32)(unsafe.Add(a,_consts[34]))
if j==k{goto e
}
goto h
c:o= *_i32(a,uint32(b)+28)
p=int32(*_u8(a,uint32(o-9)))
if p&32!=0{goto i
}
e=2
j:f=e
goto d
i:e=3
goto j
}
func Fn7166(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,h,b,e,i,j,f,k,l,c,n,o,g,p int32
d=0
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==d{goto b
}
l= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(b)+24)
n=int32(*_u8(a,uint32(c)))
if n==2{goto c
}
g=d
d:Fn7073(m,l0,l1,l,0,c,16,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e:return
b:e= *(*int32)(unsafe.Add(a,_consts[33]))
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
j= *(*int32)(unsafe.Add(a,_consts[34]))
if i==j{goto e
}
goto g
a:return
c:o= *_i32(a,uint32(c)+360)
g=o
goto d
}
func Fn7174(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j,k,l,n,o,p,q int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto d
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto e
}
k=Fn13254(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=k
n=Fn11543(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto b
}
Fn7175(m,b,1,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn7175(m,b,0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:return
d:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
e:c= *(*int32)(unsafe.Add(a,_consts[33]))
if c!=0{goto f
}
c:d=0
Fn13876(m,d,8521472,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
f:h= *_i32(a,uint32(c)+16)
i= *(*int32)(unsafe.Add(a,_consts[34]))
if h==i{goto b
}
goto c
goto c
}
func Fn7182(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j,k int32
var l int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto b
}
k=int32(*_u8(a,uint32(b)))
if k==2{goto c
}
*_i32(a,uint32(l1)+8)=2
d:return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
b:c= *(*int32)(unsafe.Add(a,_consts[33]))
if c!=0{goto f
}
g:d=0
Fn13876(m,d,8521472,d)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
return
f:h= *_i32(a,uint32(c)+16)
i= *(*int32)(unsafe.Add(a,_consts[34]))
if h==i{goto d
}
goto g
c:l=int64(*_u32(a,uint32(b)+364))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=l
return
}
func Fn7183(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j,k int32
var l int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto b
}
k=int32(*_u8(a,uint32(b)))
if k==2{goto c
}
*_i32(a,uint32(l1)+8)=2
d:return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
b:c= *(*int32)(unsafe.Add(a,_consts[33]))
if c!=0{goto f
}
g:d=0
Fn13876(m,d,8521472,d)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
return
f:h= *_i32(a,uint32(c)+16)
i= *(*int32)(unsafe.Add(a,_consts[34]))
if h==i{goto d
}
goto g
c:l=int64(*_u32(a,uint32(b)+368))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=l
return
}
func Fn7383(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,i,c,j,k,l,b,n,o,d int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
if g==10{goto c
}
d:c=0
Fn10898(m,c,2,8736836,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
f: *_i32(a,uint32(l1))=b
o= *_i32(a,uint32(b)+4)
if o&64!=0{goto g
}
d=262
h: *_i32(a,uint32(l1)+8)=d
return
i:k= *(*int32)(unsafe.Add(a,_consts[37]))
l= *_i32(a,uint32(k)+4)
b=m.T0[l].(func(*base.Module)int32)(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b!=0{goto f
}
goto e
c:h= *(*int32)(unsafe.Add(a,_consts[36]))
i=int32(*_u8(a,uint32(h)+16))
if i==7{goto i
}
goto d
g:d=6
goto h
}
func Fn7384(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,c,k,d,l,n,o,p,e,f int32
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=0
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
i=Fn11538(m,h,9223099,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:c=2
k= *(*int32)(unsafe.Add(a,_consts[38]))
if k!=c{goto d
}
n= *_i32(a,uint32(b)+12)
o=Fn7370(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto e
}
e=3
f:f=e
g: *_i32(a,uint32(l1)+8)=f
goto c
d:d=0
Fn10898(m,d,2,8737269,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=c
goto g
e:e=2
goto f
}
func Fn7394(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,d,k,e,l,n,o,p,f,q int32
var c int64
_=o
g=m.G0
b=g-32
m.G0=b
c=0
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
h= *_i32(a,uint32(l0)+28)
if h!=0{goto c
}
j= *(*int32)(unsafe.Add(a,_consts[39]))
d=Fn13251(m,j,8902858,19)
a=m.M
if d!=0{goto d
}
e=0
e: *_i32(a,uint32(b)+4)=e
l=Fn8722(m,b+4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto b
}
o=Fn7371(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn10898(m,f,2,9052442,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+32
return
c:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto b
}
a:return
d:k= *_i32(a,uint32(d))
e=k
goto e
}
func Fn7415(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j int32
if l5!=16{goto b
}
c=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if c&1==0{goto b
}
b=0
Fn13876(m,b,8767830,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
return-1
b:e= *(*int32)(unsafe.Add(a,_consts[38]))
if e==2{goto d
}
if l5==8{goto c
}
g=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if g&1==0{goto c
}
Fn7365(m,8485191)
a=m.M
h=m.ExcPending
if h==0{return-1
}
a:return 0
d:Fn7367(m,2,8875545)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return-1
c:i=Fn13426(m,l0,l1,l2,l3,l4,l5)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
}
func Fn7419(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i int32
if l5!=16{goto a
}
c=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if c&1==0{goto a
}
b=0
Fn13876(m,b,8767830,b)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
return-1
a:e= *(*int32)(unsafe.Add(a,_consts[38]))
if e==2{goto d
}
if l5==8{goto c
}
g=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if g&1==0{goto c
}
Fn7365(m,8485191)
a=m.M
h=m.ExcPending
if h==0{return-1
}
b:return 0
d:Fn7367(m,2,8875545)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return-1
c:i=Fn13417(m,l1)
a=m.M
*_u8(a,uint32(l2+l3))=uint8(i)
return 0
}
func Fn7458(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,n,o,c,p,d,e,q,f int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
i= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+12
j=Fn11538(m,h,9242667,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
o= *_i32(a,uint32(n-32))
c=0
p=Fn14137(m,o,c,c)
a=m.M
if p!=0{goto d
}
f=3
e: *_i32(a,uint32(l1)+8)=f
goto c
d:d=2
e=0
Fn10898(m,e,d,9543276,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=d
goto e
}
func Fn7485(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,c,j,d,k,e,f,g,l,n,o,p,q,r int32
_=q
h= *_i32(a,uint32(l0)+28)
if h!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
c=b-32
j=int32(*_u8(a,uint32(c)))
if j!=0{goto d
}
e:return
c:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
d:d=b-40
k= *_i32(a,uint32(d))
e= *_i32(a,uint32(k-72))
if e!=0{goto f
}
b:g=0
Fn13876(m,g,9022258,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn13803(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(c))=0
return
g:Fn13803(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c))=0
p= *_i32(a,uint32(f)+24)
q=Fn7461(m,b-72,p,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto e
f:f= *_i32(a,uint32(e))
if f!=0{goto g
}
goto b
goto b
}
func Fn7587(m*base.Module,l0 int32){a:=m.M
var b,e,h,f,i,d,j,k,l,c,n,o,g,p,q int32
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b)+8)
if e!=0{goto d
}
e:f= *_i32(a,uint32(b)+4)
if f!=0{goto f
}
g:d= *_i32(a,uint32(b)+20)
if d!=0{goto h
}
c:c= *_i32(a,uint32(b)+12)
if c==0{goto b
}
n=int32(*_u8(a,uint32(c)+4))
if n&64!=0{goto b
}
o= *_i32(a,uint32(c))
g=o-1
*_i32(a,uint32(c))=g
if g!=0{goto b
}
Fn11415(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:Fn11415(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
d:Fn11415(m,e)
a=m.M
h=m.ExcPending
if h==0{goto e
}
a:return
f:Fn11415(m,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto g
h:Fn13803(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn13803(m,d+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11415(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto c
goto c
}
func Fn7630(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+12)
if c!=0{goto a
}
b:d= *_i32(a,uint32(b)+16)
if d!=0{goto c
}
d:e= *_i32(a,uint32(b))
if e!=0{goto e
}
f:f= *_i32(a,uint32(b)+4)
if f!=0{goto g
}
h:g= *_i32(a,uint32(b)+8)
if g!=0{goto i
}
j:h= *_i32(a,uint32(b)+28)
if h!=0{goto k
}
l:Fn38023(m,b)
a=m.M
return
a:Fn38023(m,c)
a=m.M
goto b
c:Fn38023(m,d)
a=m.M
goto d
e:Fn38023(m,e)
a=m.M
goto f
g:Fn38023(m,f)
a=m.M
goto h
i:Fn38023(m,g)
a=m.M
goto j
k:Fn13313(m,h)
a=m.M
i=m.ExcPending
if i==0{j= *_i32(a,uint32(b)+28)
Fn38023(m,j)
a=m.M
goto l
}
return
}
func Fn7736(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,u,v,j,w,k,x,d,c,y,l,z,g,h int32
var n,o,p,e,q,f,r,i int32
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
u=Fn11538(m,t,8391991,b)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
if u!=0{goto b
}
j= *_i32(a,uint32(b)+12)
w=int32(*_u8(a,uint32(j)+8))
if w!=8{goto b
}
k=3
x= *_i32(a,uint32(j))
d= *_i32(a,uint32(x)+16)
c= *(*int32)(unsafe.Add(a,_consts[43]))
if d==c{i=k
goto c
}
y=int32(*_u8(a,uint32(c)+16))
if y&1!=0{goto e
}
p=d
f:e= *_i32(a,uint32(p)+8)
q=base.B2i32(e==c)
if e==c{f=q
goto a
}
if e!=0{p=e
goto f
}
f=q
a:r=f
g:if r!=0{i=k
goto c
}
b:i=2
c: *_i32(a,uint32(l1)+8)=i
m.G0=b+16
return
d:return
e:l= *_i32(a,uint32(d)+312)
if l==0{goto h
}
z= *_i32(a,uint32(d)+328)
g=z
h=l-1
i:n= *_i32(a,uint32(g))
o=base.B2i32(n==c)
if n==c{f=o
goto a
}
if h!=0{g=g+4
h=h-1
goto i
}
f=o
goto a
h:r=0
goto g
}
func Fn7971(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,c,B,h,C,l,D,E,d,i,n,o,j,p,q int32
var r,e,f,s,t,u,v,w,x,F,b,k,g,G,H,I int32
var J,K,L,N,O,P,Q,R,S,y,T,U int32
z= *_i32(a,uint32(l0)+28)
if z!=0{goto c
}
c=Fn11440(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(c)+16)=32
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
b:Fn37028(m,h,32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l=c+51
D=int32(*_u8(a,uint32(l)))
E=D&31
*_u8(a,uint32(l))=uint8(E)
d=32
i=1
n=0
d:o=h+d
j=2
p=int32(*_u8(a,uint32(o-j)))
q=d+26720336
r=int32(*_u8(a,uint32(q-j)))
e=8
f=1
s=int32(*_u8(a,uint32(q-f)))
t=int32(*_u8(a,uint32(o-f)))
u=(s^t-f)>>(uint(e)%32)&i
v=(p-r)>>(uint(e)%32)&u|((t-s)>>(uint(e)%32)&i|n)
w=d-j
if w!=0{d=w
i=(p^r-f)>>(uint(e)%32)&u
n=v
goto d
}
if base.B2i32(v!=0)==0{goto b
}
x=0
F=m.G0
b=F-16
*_u8(a,uint32(b)+15)=uint8(x)
k=x
e:g=h+k
G=int32(*_u8(a,uint32(g)))
H=int32(*_u8(a,uint32(b)+15))
I=G|H
*_u8(a,uint32(b)+15)=uint8(I)
J=int32(*_u8(a,uint32(g+1)))
K=int32(*_u8(a,uint32(b)+15))
L=J|K
*_u8(a,uint32(b)+15)=uint8(L)
N=int32(*_u8(a,uint32(g+2)))
O=int32(*_u8(a,uint32(b)+15))
P=N|O
*_u8(a,uint32(b)+15)=uint8(P)
Q=int32(*_u8(a,uint32(g+3)))
R=int32(*_u8(a,uint32(b)+15))
S=Q|R
*_u8(a,uint32(b)+15)=uint8(S)
y=k+4
if 32!=y{k=y
goto e
}
T=int32(*_u8(a,uint32(b)+15))
if int32(uint32(T-1)>>31)!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
U=0
*_u8(a,uint32(c)+52)=uint8(U)
return
c:Fn11501(m)
a=m.M
A=m.ExcPending
if A==0{return
}
a:return
}
func Fn8076(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,a,c,f,g,h,i,j,k int32
var d int64
e=m.G0
a=e-32
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+16))=0
c= *(*int32)(unsafe.Add(b,uint32(l0)+28))
if c==0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+16
*(*int32)(unsafe.Add(b,uint32(a)))=a+28
f=Fn11538(m,c,8805118,a)
b=m.M
g=m.ExcPending
if g!=0{goto b
}
if f== -1{goto a
}
d=int64(*(*uint16)(unsafe.Add(b,uint32(a)+16)))
*(*int64)(unsafe.Add(b,uint32(a)+16))=d
h= *(*int32)(unsafe.Add(b,uint32(l0)+16))
i= *(*int32)(unsafe.Add(b,uint32(a)+28))
j= *(*int32)(unsafe.Add(b,uint32(l0)+28))
Fn8054(m,l0+16,h-56,i,d,base.B2i32(j==1))
b=m.M
k=m.ExcPending
if k!=0{goto b
}
a:m.G0=a+32
return
b:return
}
func Fn8183(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k int32
var c,d,e int64
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
i=Fn11538(m,h,8805266,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
c= *_i64(a,uint32(b)+8)
if c<0{goto c
}
d=4026531840
if uint64(d)<=uint64(c){goto d
}
e=c
e: *_u32(a,uint32(g-4092))=uint32(e)
b:m.G0=b+16
return
a:return
c:Fn11511(m,1,9434711,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
d:e=d
goto e
}
func Fn8206(m*base.Module,l0 int32){a:=m.M
var h,i,c,d,j,k,e,b,l,f,n,o,g int32
_,_=j,n
Fn13601(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0-4148))
switch i-1{case 0:goto c
case 1:goto d
default:}
b:return
a:return
d:e=l0-4128
b= *_i32(a,uint32(e))
if b==0{goto b
}
l=int32(*_u16(a,uint32(b)+80))
if l&1!=0{goto e
}
f=3
f:n=Fn11207(m,b,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
*_i32(a,uint32(l0-4072))=g
*_i32(a,uint32(e))=g
goto b
c:c=l0-4128
d= *_i32(a,uint32(c))
if d==0{goto b
}
j=Fn11207(m,d,3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(c))=0
return
e:f=19
goto f
}
func Fn8208(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,g,h,c,i int32
var j,k int64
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
*_i32(a,uint32(b)+64)=23402192
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=c
j= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+80)=j
k= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+88)=k
return b
b:d=0
Fn13876(m,d,8989971,d)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn8296(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,c,i,d,e,f,j,k,l,n,o,p,q,r int32
_,_=k,q
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
b=16
c=l0+b
i= *_i32(a,uint32(c))
d= *_i32(a,uint32(i-b))
e= *_i32(a,uint32(d)+20)
if e&1!=0{goto d
}
if e&2==0{goto e
}
f=9478948
f:j= *(*int32)(unsafe.Add(a,_consts[44]))
k=Fn11970(m,j,f,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
e:n=Fn8297(m,d,l1,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto g
}
b:return
d:f=9477748
goto f
g:p= *(*int32)(unsafe.Add(a,_consts[44]))
q=Fn11970(m,p,8695615,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn8430(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,j,b,k,c,l,d,n,e,o,p int32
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
e= *_i32(a,uint32(n)+12)
if e!=0{goto f
}
*_i32(a,uint32(l1)+8)=1
a:p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto a
}
b:return
e:c=0
Fn13876(m,c,9057933,c)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
f:m.T0[e].(func(*base.Module,int32,int32))(m,d,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto a
goto a
}
func Fn8442(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,j,b,k,c,l,d,n,o,p,e,q,r int32
var s,t int32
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
d= *_i32(a,uint32(b-32))
n= *_i32(a,uint32(d)+64)
o= *_i32(a,uint32(n)+20)
m.T0[o].(func(*base.Module,int32))(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=b-128
q=Fn8439(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto f
}
b:t=m.G0
m.G0=t+32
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
f:Fn8440(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn8468(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,j,d,k,e,f,g,h,l,n,o,i,p,q int32
_=p
b= *_i32(a,uint32(l0)+28)
if uint32(b-3)<=4294967293{goto b
}
k=int32(*_u8(a,uint32(l0)+56))
if k==8{goto c
}
e=9
f=l0+48
g=1
h=18
d:Fn11503(m,e,g,0,h,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
c:n= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(l0)+48)
if b!=1{goto e
}
i=0
f:p=Fn8469(m,n-88,o,i)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
b:c=1
Fn11502(m,c,2)
a=m.M
j=m.ExcPending
if j==0{d=0
e=c
f=d
g=0
h=d
goto d
}
a:return
e:i=l0- -64
goto f
}
func Fn8486(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,w,p,d,e,f,b,x,q,y,h,i,z,r,A,j int32
var k,B,s,g,t,c,l,n,o,C,u,D int32
v= *_i32(a,uint32(l0)+28)
if v!=0{goto c
}
p= *_i32(a,uint32(l0)+16)
d=p-88
e=0
f= *_i32(a,uint32(d)+20)
b= *_i32(a,uint32(p-24))
x= *_i32(a,uint32(d)+8)
q=x&4
if q!=0{goto d
}
if uint32(f)<=uint32(b){c=e
goto a
}
A= *_i32(a,uint32(d)+16)
j=b
k=A+b<<5+8
e:B=int32(*_u8(a,uint32(k)))
if B!=0{g=j
goto b
}
s=j+1
if f!=s{j=s
k=k+32
goto e
}
c=e
a:l=c
f:if l==0{goto g
}
n= *_i32(a,uint32(l))
o= *_i32(a,uint32(n)+8)
C= *_i32(a,uint32(n)+12)
u= *_i32(a,uint32(n)+16)
*_i32(a,uint32(l1)+8)=u
*_i32(a,uint32(l1)+4)=C
*_i32(a,uint32(l1))=o
if u&65280!=0{goto h
}
i:return
c:Fn11501(m)
a=m.M
w=m.ExcPending
if w==0{return
}
return
b:if uint32(f)<=uint32(g){c=e
goto a
}
t= *_i32(a,uint32(d)+16)
if q!=0{goto j
}
c=t+g<<5
goto a
d:if uint32(f)<=uint32(b){c=e
goto a
}
y= *_i32(a,uint32(d)+16)
h=b
i=y+b<<4+8
k:z=int32(*_u8(a,uint32(i)))
if z!=0{g=h
goto b
}
r=h+1
if f!=r{h=r
i=i+16
goto k
}
c=e
goto a
j:l=t+g<<4
goto f
g: *_i32(a,uint32(l1)+8)=1
return
h:D= *_i32(a,uint32(o))
*_i32(a,uint32(o))=D+1
goto i
}
func Fn8719(m*base.Module,l0 int32)int32{a:=m.M
var b,h,i,g,j,c,k,l,d,n,o,e,p,q,f,r int32
b= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(b)+24)
g= *_i32(a,uint32(b))
j=int32(*_u8(a,uint32(g)+6))
if j&4==0{e=g
goto a
}
c=Fn11446(m)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *_i32(a,uint32(b))
base.MemoryCopy(m,c,l,int32(156))
d= *_i32(a,uint32(c)+8)
n=int32(*_u8(a,uint32(d)+4))
if n&64!=0{e=c
goto a
}
o= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+1
e=c
a:p= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(b)+8)
f=0
Fn12023(m,e,p,q,f,i,h,f,f)
a=m.M
r=m.ExcPending
if r==0{return 0
}
b:return 0
}
func Fn8929(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b=0
*_u8(a,uint32(l1))=uint8(b)
c=Fn11221(m,l0,l1,511,b)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
if c!=0{goto c
}
d:return b
b:return 0
c:e=int32(*_u8(a,uint32(l1)))
if 9<uint32((e-48)&255){goto a
}
f=int32(*_u8(a,uint32(l1)+1))
if 9<uint32((f-48)&255){goto a
}
g=int32(*_u8(a,uint32(l1)+2))
if 9<uint32((g-48)&255){goto a
}
h=int32(*_u8(a,uint32(l1)+3))
if h!=32{goto a
}
i=Fn37981(m,l1,0,10)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
return i
a:k=Fn11221(m,l0,l1,511,0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k!=0{goto c
}
goto d
goto d
}
func Fn9370(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,e,i,c,j,f,k,b,l,n,o,p,d,q,g int32
h= *_i32(a,uint32(l0)+28)
if h!=1{goto c
}
f=l0+48
k=int32(*_u8(a,uint32(l0)+56))
if k==6{goto d
}
o=Fn13655(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=o
b: *_i32(a,uint32(l1))=d
q= *_i32(a,uint32(d)+4)
if q&64!=0{goto e
}
g=262
f: *_i32(a,uint32(l1)+8)=g
return
c:e=1
Fn11502(m,e,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
d:b= *_i32(a,uint32(f))
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{d=b
goto b
}
n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=n+1
d=b
goto b
e:g=6
goto f
}
func Fn9385(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,e,o,b,p,q,f,r,s,g,h,i,t,c,d,j int32
var u,k,l int32
n= *_i32(a,uint32(l0)+28)
if n!=1{goto a
}
q=int32(*_u8(a,uint32(l0)+56))
switch q-7{case 0:goto b
case 1:goto c
default:}
*_i32(a,uint32(l1)+8)=2
return
a:e=1
Fn11502(m,e,e)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
p=m.ExcPending
if p==0{return
}
d:return
c:f= *_i32(a,uint32(l0)+48)
r= *_i32(a,uint32(f)+20)
s= *_i32(a,uint32(r)+76)
if s!=0{goto e
}
g= *_i32(a,uint32(f)+16)
h= *(*int32)(unsafe.Add(a,_consts[45]))
i= *_i32(a,uint32(g)+312)
if i==0{goto f
}
t= *_i32(a,uint32(g)+328)
c=t
d=i-1
g:j= *_i32(a,uint32(c))
u=base.B2i32(j==h)
if j==h{goto h
}
if d!=0{c=c+4
d=d-1
goto g
}
h:k=u
i:if k!=0{goto j
}
l=2
k: *_i32(a,uint32(l1)+8)=l
return
b: *_i32(a,uint32(l1)+8)=3
return
e: *_i32(a,uint32(l1)+8)=3
return
f:k=0
goto i
j:l=3
goto k
}
func Fn9394(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,d,e int32
var f,g,h,i int64
b= *_i32(a,uint32(l1)+16)
if 32<=uint32(b){goto b
}
c:Fn10898(m,8729643,8192,9043285,0)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d:d=Fn9395(m,l1,1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return d
b:f= *_i64(a,uint32(l1)+20)
g= *_i64(a,uint32(l1+28))
h= *_i64(a,uint32(l1+36))
i= *_i64(a,uint32(l1+44))
if f^7002084106551442785|(g^7378429356548384114)|(h^8303904808401790508|(i^4426319831556186994))==0{goto d
}
goto c
a:return 0
}
func Fn9457(m*base.Module)int32{a:=m.M
var h,c,b,i,j,d,k,l,e,f,g int32
h= *(*int32)(unsafe.Add(a,_consts[46]))
if h==0{goto b
}
c:b=Fn11441(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn13253(m,b,16,501,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
*_u8(a,uint32(b)+60)=uint8(d)
*_i32(a,uint32(b)+56)=d
k= *(*int32)(unsafe.Add(a,_consts[46]))
if k!=0{g=b
goto d
}
*(*int32)(unsafe.Add(a,_consts[48]))=b
e=b
f=1
e: *(*int32)(unsafe.Add(a,_consts[47]))=f
g=e
d:return g
f:l= *(*int32)(unsafe.Add(a,_consts[48]))
e=l
f=c+1
goto e
b:c= *(*int32)(unsafe.Add(a,_consts[47]))
if c!=0{goto f
}
goto c
a:return 0
}
func Fn9505(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,l,c,d,e,n int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
h= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=b+12
i=Fn11538(m,g,9242667,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=0{goto a
}
k= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(k))
c=l-8
d= *_i32(a,uint32(c))
if d==0{goto c
}
Fn14136(m,d)
a=m.M
*_i32(a,uint32(c))=0
*_i32(a,uint32(l1)+8)=3
a:m.G0=b+16
return
b:return
c:e=0
Fn13876(m,e,9023170,e)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
goto a
}
func Fn9525(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
c=m.G0
b=c-48
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+36)=9066992
*_i32(a,uint32(b)+32)=8466160
Fn9007(m,2,b+32)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+20)=24013385
*_i32(a,uint32(b)+16)=8743176
Fn9007(m,2,b+16)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+4)=24013374
*_i32(a,uint32(b))=8906442
Fn9007(m,2,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn9008(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn11006(m,l0)
a=m.M
i=m.ExcPending
if i==0{m.G0=b+48
return
}
a:return
}
func Fn9580(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,c,j,d,k,l,e,n,f int32
var o,g int64
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
c=b+32
j=int32(*_u8(a,uint32(b)+40))
switch j{case 0:goto b
default:e=c
case 10:goto c
}
d:o= *_i64(a,uint32(e))
g=o-392
if uint64(g)<=5{goto e
}
f=2
f: *_i32(a,uint32(l1)+8)=f
return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
g:return
c:l= *_i32(a,uint32(c))
e=l+8
goto d
b:d=0
Fn13876(m,d,8726495,d)
a=m.M
k=m.ExcPending
if k!=0{goto g
}
return
e:n=int32(*_u8(a,uint32(base.I32_wrap_i64(g))+uint32(_consts[50])))
f=n
goto f
}
func Fn9672(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,h,e,i,b,j,k,l,n,o,f,c int32
_=k
if l0==0{goto c
}
b= *_i32(a,uint32(l0))
j= *_i32(a,uint32(b)+24)
if j!=0{goto d
}
Fn13804(m,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=l1
e:o= *(*int32)(unsafe.Add(a,_consts[33]))
if o!=0{goto f
}
f=0
g:c=f
b:return c
c:d=0
g=int32(*_u8(a,uint32(l1)+4))
if g&64!=0{c=d
goto b
}
h= *_i32(a,uint32(l1))
e=h-1
*_i32(a,uint32(l1))=e
if e!=0{c=d
goto b
}
Fn13315(m,l1)
a=m.M
i=m.ExcPending
if i==0{return 0
}
a:return 0
d:k=Fn11622(m,b,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto e
f:f= -1
goto g
}
func Fn9753(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,g,c,h,i,d,j,k,l int32
Fn9764(m,l0,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b= *_i32(a,uint32(l0)+24)
if b!=0{goto d
}
c= *_i32(a,uint32(l0)+28)
if c==0{goto b
}
h= *_i32(a,uint32(l2)+16)
m.T0[h].(func(*base.Module,int32,int32))(m,l2,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
b:if 64<=uint32(l1){goto e
}
f:return
a:return
d:f= *_i32(a,uint32(l2)+16)
m.T0[f].(func(*base.Module,int32,int32))(m,l2,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
goto b
e:d= *_i32(a,uint32(l0)+40)
j= *_i32(a,uint32(l0)+44)
if d!=j{goto g
}
c: *_i64(a,uint32(l0)+40)=0
goto f
g:k= *_i32(a,uint32(l2)+16)
m.T0[k].(func(*base.Module,int32,int32))(m,l2,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto c
goto c
}
func Fn9853(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,d,e,i,j,k,l,n,c,o,p int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+4)
if d!=0{goto b
}
c:o= *_i32(a,uint32(b)+12)
Fn38023(m,o)
a=m.M
Fn38023(m,b)
a=m.M
Fn38023(m,l0)
a=m.M
p=m.G0
m.G0=p+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e=d
d:i= *_i32(a,uint32(b)+12)
j= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(b)+16)
m.T0[k].(func(*base.Module,int32))(m,i+j*(e-1))
a=m.M
l=m.ExcPending
if l!=0{goto e
}
n= *_i32(a,uint32(b)+4)
c=n-1
*_i32(a,uint32(b)+4)=c
if c!=0{e=c
goto d
}
goto c
e:return
}
func Fn9890(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,l,e,b,f,n,o,g,c,p,q,h,r,d,i int32
var s int32
j=m.G0
k=m.G4
if j-k<65536{goto a
}
l=m.G0
m.G0=l-32
e= *_i32(a,uint32(l0)+12)
if 0<e{goto b
}
c:s=m.G0
m.G0=s+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b=0
f=e
d:n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n+b<<2))
g= *_i32(a,uint32(o))
if g!=0{goto e
}
d=f
f:i=b+1
if i<d{b=i
f=d
goto d
}
goto c
e:c=g
g:p= *_i32(a,uint32(c))
m.T0[l2].(func(*base.Module,int32,int32))(m,l1,p)
a=m.M
q=m.ExcPending
if q!=0{goto h
}
h= *_i32(a,uint32(c)+8)
if h!=0{c=h
goto g
}
r= *_i32(a,uint32(l0)+12)
d=r
goto f
h:return
}
func Fn9923(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,c,b,e,d,f,g int32
if l1==0{h= *_i32(a,uint32(l0)+4)
c=h
}else{c=l1
}
b=Fn38022(m,12)
a=m.M
*_i32(a,uint32(b))=l2
e= *_i32(a,uint32(l0)+12)
if e==0{*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+4)=b
}else{*_i32(a,uint32(b)+4)=c
d= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=d
if d!=0{f=d
}else{f=l0
}
*_i32(a,uint32(f)+4)=b
*_i32(a,uint32(c)+8)=b
}
g=1
*_i32(a,uint32(l0)+12)=e+g
return g
}
func Fn9996(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,e,d,f int32
b=Fn38022(m,16)
a=m.M
*_i32(a,uint32(b)+8)=l4
*_i32(a,uint32(b)+4)=l3
c= *_i32(a,uint32(l0)+4)
if c!=0{e= *_i32(a,uint32(c)+4)
if e==0{}else{d= *_i32(a,uint32(c))
if d==0{}else{Fn38023(m,d)
a=m.M
}
}
Fn38023(m,c)
a=m.M
}else{}
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b))=l1
*_i32(a,uint32(l0)+4)=b
if l4!=0{}else{f=Fn38006(m,l1,9357596)
a=m.M
if f==0{}else{*_i32(a,uint32(b)+8)=1
}
}
return
}
func Fn10030(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,k,b,l,c,e,n,f,g,h,o,p,i,q int32
var j int64
d=0
k= *_i32(a,uint32(l1))
b= *_i32(a,uint32(k))
l= *_i32(a,uint32(b))
if l!=0{goto a
}
b:p= *_i32(a,uint32(b)+8)
Fn38023(m,p)
a=m.M
i= *_i32(a,uint32(b)+12)
if i!=0{goto c
}
d:j=0
*_i64(a,uint32(b)+8)=j
*_i64(a,uint32(b))=j
return
a:c=d
e=d
e:n= *_i32(a,uint32(b)+8)
f= *_i32(a,uint32(n+c))
g= *_i32(a,uint32(f)+8)
if g!=0{goto f
}
g:Fn38023(m,f)
a=m.M
h=e+1
o= *_i32(a,uint32(b))
if uint32(h)<uint32(o){c=c+4
e=h
goto e
}
goto b
f:Fn38023(m,g)
a=m.M
goto g
c:Fn9893(m,i)
a=m.M
q=m.ExcPending
if q==0{goto d
}
return
}
func Fn10066(m*base.Module)int32{a:=m.M
var d,e,f,g,h,i,j,k,l,n,o,p,q,b,r,s int32
var c,t int32
_,_=k,p
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
g=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if g&4==0{goto a
}
*(*int32)(unsafe.Add(a,_consts[53]))=0
h=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if h!=1{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[55]))
j= *_i32(a,uint32(i)+4)
k=m.T0[j].(func(*base.Module,int32)int32)(m,28082012)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if n==1{goto d
}
e: *(*int64)(unsafe.Add(a,_consts[56]))=0
q=0
*(*uint8)(unsafe.Add(a,_consts[54]))=uint8(q)
a:b= *(*int32)(unsafe.Add(a,_consts[52]))
if b!=0{goto f
}
c=0
g:t=m.G0
m.G0=t+32
return c
c:base.Wasm_trap_unreachable()
for{}
b:return 0
d:o= *(*int32)(unsafe.Add(a,_consts[57]))
p=Fn14042(m,o)
a=m.M
goto e
f:r=m.T0[b].(func(*base.Module)int32)(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=r
goto g
}
func Fn10121(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,f,g,h,j,i,k,d,e int32
c=0
*(*int32)(unsafe.Add(a,_consts[58]))=c
*(*int64)(unsafe.Add(a,_consts[59]))=4294967296
b= *(*int32)(unsafe.Add(a,_consts[60]))
f= *_i32(a,uint32(b)+4)
if f==c{d=c
e=0
}else{g= *_i32(a,uint32(b)+12)
if g==0{h=0
d=h
e=h
}else{j= *_i32(a,uint32(b)+8)
i=1
k=int32(*_u16(a,uint32(g+j*(f-i))+28))
d=int32(uint32(k)>>(uint(i)%32))
e=b
}
}
*(*int32)(unsafe.Add(a,_consts[61]))=e
*(*int32)(unsafe.Add(a,_consts[62]))=d
return
}
func Fn10126(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,l,c,A,h,n,o,d,B,i,p,q,e,C,j int32
var r,f,D,k,s,E,F,G,H,t,u,v,I,J,g,K int32
var w,L int32
var x,y int64
z= *_i32(a,uint32(l0)+100)
if z!=0{goto c
}
d:return
c:b=Fn38022(m,24)
a=m.M
x=0
*_i64(a,uint32(b)+4)=x
*_i32(a,uint32(b))=8410325
*_i64(a,uint32(b)+12)=x
*_i32(a,uint32(b)+20)=0
l=0
c=Fn38022(m,20)
a=m.M
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8565601
A=Fn9952(m,9413470,24)
a=m.M
*_i32(a,uint32(c)+16)=l
*_i32(a,uint32(c)+12)=l
*_i32(a,uint32(c)+8)=A
h=b+8
e:n= *_i32(a,uint32(h))
if n!=0{h=n+12
goto e
}
*_i32(a,uint32(h))=c
o=0
d=Fn38022(m,20)
a=m.M
*_i32(a,uint32(d)+4)=12
*_i32(a,uint32(d))=8835609
B=Fn9952(m,8835622,30)
a=m.M
*_i32(a,uint32(d)+16)=o
*_i32(a,uint32(d)+12)=o
*_i32(a,uint32(d)+8)=B
i=b+8
f:p= *_i32(a,uint32(i))
if p!=0{i=p+12
goto f
}
*_i32(a,uint32(i))=d
q=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8939413
C=Fn9952(m,9026235,19)
a=m.M
*_i32(a,uint32(e)+16)=q
*_i32(a,uint32(e)+12)=q
*_i32(a,uint32(e)+8)=C
j=b+8
g:r= *_i32(a,uint32(j))
if r!=0{j=r+12
goto g
}
*_i32(a,uint32(j))=e
f=Fn38022(m,24)
a=m.M
y=0
*_i64(a,uint32(f)+4)=y
*_i32(a,uint32(f))=8479533
*_i64(a,uint32(f)+12)=y
*_i32(a,uint32(f)+20)=0
Fn10076(m,f,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k=b+12
h:s= *_i32(a,uint32(k))
if s!=0{k=s+16
goto h
}
*_i32(a,uint32(k))=f
Fn10068(m,l0,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=m.G0
G=m.G4
if F-G<65536{goto i
}
H=m.G0
m.G0=H-32
t= *_i32(a,uint32(b)+16)
if t!=0{goto j
}
k:u= *_i32(a,uint32(b)+12)
if u!=0{goto l
}
m:v= *_i32(a,uint32(b)+8)
if v!=0{goto n
}
o:I= *_i32(a,uint32(b)+20)
if I!=0{goto p
}
q:g= *_i32(a,uint32(b)+4)
if g!=0{goto r
}
s:Fn38023(m,b)
a=m.M
L=m.G0
m.G0=L+32
goto d
a:return
i:base.Wasm_trap_unreachable()
for{}
j:Fn9997(m,t)
a=m.M
goto k
l:Fn9997(m,u)
a=m.M
goto m
n:Fn9998(m,v)
a=m.M
goto o
p:J= *_i32(a,uint32(b))
Fn38023(m,J)
a=m.M
goto q
r:K= *_i32(a,uint32(g)+4)
if K==0{goto b
}
w= *_i32(a,uint32(g))
if w==0{goto b
}
Fn38023(m,w)
a=m.M
b:Fn38023(m,g)
a=m.M
goto s
}
func Fn10159(m*base.Module,l0 int32)int32{a:=m.M
var Y,Z,y,i,z,k,aa,A,ab,ac,n,o,ad,ae,aJ,af int32
var ag,aK,ah,ai,B,aj,C,aL,ak,c,D,E,al,am,an,l int32
var b,aM,ao,ap,aq,F,G,p,ar,H,as,I,J,q,at,K int32
var au,r,L,s,av,N,aw,O,ax,d,e,f,j,aN,P,t int32
var u,Q,ay,R,az,aA,S,v,w,T,aB,aC,aD,U,x,V int32
var aE,W,aF,aG,X,g,h,aH int32
var aI int64
Y=9604375
Z=int32(*_u8(a,uint32(l0)))
if Z==0{goto k
}
y=l0+1
i=Y
z=8
k=Z
l:aa=int32(*_u8(a,uint32(i)))
if k!=aa{n=i
o=k
goto c
}
if aa==0{n=i
o=k
goto c
}
if z==0{n=i
o=k
goto c
}
A=1
ab=i+A
ac=int32(*_u8(a,uint32(y)))
if ac!=0{y=y+A
i=ab
z=z-A
k=ac
goto l
}
n=ab
o=0
c:ad=n
ae=o
m:aJ=int32(*_u8(a,uint32(ad)))
if ae-aJ!=0{goto n
}
af=10
ag=Fn37989(m,l0,af)
a=m.M
aK=int32(*_u8(a,uint32(ag)))
if aK==af{goto o
}
ah=0
p:if ah!=0{goto q
}
r:aL=Fn37997(m,l0)
a=m.M
ak=aL+l0
s:c=ak-l0
D=1
E=c+D
al=0
if E==al{l=al
goto e
}
aI=base.I64_extend_i32_u(E)*base.I64_extend_i32_u(D)
am=base.I32_wrap_i64(aI)
if uint32(E|D)<65536{l=am
goto e
}
if base.I32_wrap_i64(int64(uint64(aI)>>32))!=0{goto t
}
an=am
u:l=an
e:b=Fn38022(m,l)
a=m.M
if b==0{goto d
}
aM=int32(*_u8(a,uint32(b-4)))
if aM&3==0{goto d
}
if l==0{goto d
}
base.MemoryFill(m,b,int32(0),l)
d:if(b^l0)&3!=0{goto v
}
ao=0
ap=base.B2i32(c!=ao)
if l0&3==ao{goto w
}
if c==0{goto x
}
aq=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(b))=uint8(aq)
if aq==0{goto y
}
F=1
G=b+F
p=c-F
ar=0
H=l0+F
if H&3==ar{goto f
}
if p==0{goto f
}
as=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(G))=uint8(as)
if as==0{g=p
h=G
goto a
}
I=2
J=b+I
q=c-I
at=0
K=l0+I
if K&3==at{goto g
}
if q==0{goto g
}
au=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(J))=uint8(au)
if au==0{g=q
h=J
goto a
}
r=3
L=b+r
s=c-r
av=0
N=l0+r
if N&r==av{goto h
}
if s==0{goto h
}
aw=int32(*_u8(a,uint32(N)))
*_u8(a,uint32(L))=uint8(aw)
if aw==0{g=s
h=L
goto a
}
O=4
ax=c-O
d=ax
e=b+O
f=l0+O
j=base.B2i32(ax!=0)
b:if j==0{X=e
goto i
}
aN=int32(*_u8(a,uint32(f)))
if aN==0{goto z
}
if uint32(d)<4{v=d
w=e
T=f
goto j
}
P=d
t=e
u=f
A:Q= *_i32(a,uint32(u))
ay= -2139062144
if(16843008-Q|Q)&ay!=ay{aB=P
aC=t
aD=u
goto B
}
*_i32(a,uint32(t))=Q
R=4
az=t+R
aA=u+R
S=P-R
if 3<uint32(S){P=S
t=az
u=aA
goto A
}
v=S
w=az
T=aA
j:if v==0{X=w
goto i
}
aB=v
aC=w
aD=T
B:U=aB
x=aC
V=aD
C:aE=int32(*_u8(a,uint32(V)))
*_u8(a,uint32(x))=uint8(aE)
if aE==0{goto D
}
W=1
aF=x+W
aG=U-W
if aG!=0{U=aG
x=aF
V=V+W
goto C
}
X=aF
i:g=0
h=X
a:if g!=0{goto E
}
F:aH=b
G:return aH
k:ad=Y
ae=0
goto m
n:aH=0
goto G
o:ah=ag
goto p
q:ai=Fn38006(m,l0,9605497)
a=m.M
if ai!=0{goto H
}
C=0
I:if C!=0{ak=C
goto s
}
goto r
H:B=ai
J:aj=Fn38006(m,B+1,9605497)
a=m.M
if aj!=0{B=aj
goto J
}
C=B
goto I
t:an= -1
goto u
v:v=c
w=b
T=l0
goto j
w:d=c
e=b
f=l0
j=ap
goto b
x:d=c
e=b
f=l0
j=ap
goto b
y:g=c
h=b
goto a
f:d=p
e=G
f=H
j=base.B2i32(p!=ar)
goto b
g:d=q
e=J
f=K
j=base.B2i32(q!=at)
goto b
h:d=s
e=L
f=N
j=base.B2i32(s!=av)
goto b
z:g=d
h=e
goto a
D:g=U
h=x
goto a
E:base.MemoryFill(m,h,int32(0),g)
goto F
}
func Fn10168(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,f,e,g int32
d= *(*int32)(unsafe.Add(a,_consts[63]))
if d==0{*_i32(a,uint32(l1)+8)=2
return
}
b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
f=m.ExcPending
if f!=0{return
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{base.MemoryCopy(m,e,d,b)
}else{}
*_i32(a,uint32(l1))=c
g=0
*_u8(a,uint32(b+e))=uint8(g)
*_i32(a,uint32(l1)+8)=262
return
}
func Fn10261(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,c,n,o,p int32
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+28)
f= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=b+12
g=Fn11538(m,e,9242667,b)
a=m.M
h=m.ExcPending
if h!=0{return
}
if g!= -1{i= *_i32(a,uint32(b)+12)
j= *_i32(a,uint32(i))
k= *_i32(a,uint32(j-288))
l= *_i32(a,uint32(k)+12)
c= *_i32(a,uint32(l)+36)
n= *_i32(a,uint32(c)+36)
o= *_i32(a,uint32(c)+16)
p= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(n+o-p)
}else{}
m.G0=b+16
return
}
func Fn10262(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,l,n,c,d,o,e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
h= *(*int32)(unsafe.Add(a,_consts[64]))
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
b:k= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(k))
n=int32(*_u8(a,uint32(l-10)))
if n==1{goto d
}
e=3
e: *_i32(a,uint32(l1)+8)=e
goto c
d:c=2
d=0
Fn10898(m,d,c,8845947,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=c
goto e
}
func Fn10284(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var F,G,g,H,s,h,t,b,c,u,I,J,v,i,w,j int32
var d,K,L,N,k,O,x,l,y,e,f,z,P,Q,A,n int32
var B,o,p,R,S,T,U,C,V int32
var D,W,X,q,Y,E,Z,aa,r,ab int64
_,_,_,_=G,N,W,Z
if l3!=0{goto j
}
N=28085400
E= *_i64(a,uint32(l1)+8)
if E==0{goto k
}
r=E
l:k= *(*int32)(unsafe.Add(a,_consts[65]))
O= *(*int32)(unsafe.Add(a,_consts[66]))
x= *_i32(a,uint32(k+(O|base.I32_wrap_i64(r))<<2))
if x== -1{goto m
}
l=x+k
y= *_i32(a,uint32(l)+24)
if y==l1{o=l
goto d
}
e=l
f=y
n:ab= *_i64(a,uint32(e)+16)
if ab!=r{goto a
}
if f==0{goto a
}
z= *_i32(a,uint32(f)+16)
P= *_i32(a,uint32(l1)+16)
if z!=P{goto a
}
Q=Fn37983(m,f+20,l1+20,z)
a=m.M
if Q==0{o=e
goto d
}
a:A= *_i32(a,uint32(e)+12)
if A== -1{goto o
}
n=A+k
B= *_i32(a,uint32(n)+24)
if B!=l1{e=n
f=B
goto n
}
o=n
d:p=o
e:if p!=0{goto b
}
f:R=Fn13558(m,l0,l1,l2,l3)
a=m.M
S=m.ExcPending
if S!=0{goto g
}
return R
b:T= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(T)+4)
C=20
Fn12053(m,U+C,l1+C)
a=m.M
V=m.ExcPending
if V!=0{goto g
}
return l2
j:F= *_i32(a,uint32(l3))
if F!=28085400{goto p
}
L= *_i32(a,uint32(l3)+4)
if L==0{goto f
}
goto b
p:G=28085400
D= *_i64(a,uint32(l1)+8)
if D==0{goto q
}
q=D
r:g= *(*int32)(unsafe.Add(a,_consts[65]))
H= *(*int32)(unsafe.Add(a,_consts[66]))
s= *_i32(a,uint32(g+(H|base.I32_wrap_i64(q))<<2))
if s== -1{goto s
}
h=s+g
t= *_i32(a,uint32(h)+24)
if t==l1{j=h
goto h
}
b=h
c=t
t:Y= *_i64(a,uint32(b)+16)
if Y!=q{goto c
}
if c==0{goto c
}
u= *_i32(a,uint32(c)+16)
I= *_i32(a,uint32(l1)+16)
if u!=I{goto c
}
J=Fn37983(m,c+20,l1+20,u)
a=m.M
if J==0{j=b
goto h
}
c:v= *_i32(a,uint32(b)+12)
if v== -1{goto u
}
i=v+g
w= *_i32(a,uint32(i)+24)
if w!=l1{b=i
c=w
goto t
}
j=i
h:d=j
i:if d==0{goto f
}
K= *_i32(a,uint32(d))
*_i32(a,uint32(l3)+4)=K
*_i32(a,uint32(l3))=28085400
goto b
q:W=Fn13772(m,l1)
a=m.M
X= *_i64(a,uint32(l1)+8)
q=X
goto r
s:d=0
goto i
u:d=0
goto i
k:Z=Fn13772(m,l1)
a=m.M
aa= *_i64(a,uint32(l1)+8)
r=aa
goto l
m:p=0
goto e
o:p=0
goto e
g:return 0
}
func Fn10408(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
c=m.G0
b=c-48
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+36)=9066992
*_i32(a,uint32(b)+32)=8467763
Fn9007(m,2,b+32)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+20)=9433047
*_i32(a,uint32(b)+16)=8743459
Fn9007(m,2,b+16)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+4)=9396243
*_i32(a,uint32(b))=8743619
Fn9007(m,2,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn9008(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn11006(m,l0)
a=m.M
i=m.ExcPending
if i==0{m.G0=b+48
return
}
a:return
}
func Fn10548(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,g,e,h,i,f,b,k,j int32
d=(l1+7)& -8
c= *_i32(a,uint32(l0))
g= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c))
if uint32(d)<=uint32(g-e){*_i32(a,uint32(c))=e+d
return e
}
h=d+16
i=g-c
if uint32(i)<uint32(h){f=h
}else{f=i
}
b=Fn11462(m,f)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(l0))=b
*_i32(a,uint32(b)+4)=b+f
j=b+16
*_i32(a,uint32(b))=j+d
return j
}
func Fn10623(m*base.Module,l0 int32){a:=m.M
var d,b,f,c,g,e int32
var h,i int64
d=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if d!=1{}else{b= *(*int32)(unsafe.Add(a,_consts[68]))
if b==0{}else{f= *_i32(a,uint32(b))
if f==52{}else{h= *_i64(a,uint32(b)+424)
*_i64(a,uint32(b)+424)=h+1
}
}
}
if d==0{}else{c= *_i32(a,uint32(l0)+788)
if c==0{}else{g= *_i32(a,uint32(c))
if g==52{}else{i= *_i64(a,uint32(c)+424)
*_i64(a,uint32(c)+424)=i+1
}
}
}
e=0
*_i32(a,uint32(l0)+128)=e
*_i32(a,uint32(l0)+712)=e
return
}
func Fn10934(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,i,j,k,b,c,l,d,e,f,g int32
if l1==0{goto a
}
if base.B2i32(l5==16)|base.B2i32(l5==32)==0{goto a
}
h= *_i32(a,uint32(l1)+16)
if h==0{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[69]))
if i==0{goto b
}
j=Fn10881(m,l1+20)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if j!=0{g= -1
goto d
}
b:c=l2+l3
e:l= *_i32(a,uint32(l1)+16)
if l!=0{goto f
}
d=0
g:e=c
f=d
h: *_i32(a,uint32(e))=f
g=0
d:return g
a:b=l2+l3
if l1!=0{c=b
goto e
}
e=b
f=0
goto h
c:return 0
f:d=l1+20
goto g
}
func Fn10935(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,b,g,h,c,i,j,k,l,n,d int32
var o,e int64
f=m.G0
b=f-16
m.G0=b
if l1!=0{goto b
}
c=1073741824
c:i=Fn11480(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto d
}
e=base.I64_extend_i32_u(c)
*(*int64)(unsafe.Add(a,_consts[70]))=e
*(*int64)(unsafe.Add(a,_consts[71]))=e
d=0
e:m.G0=b+16
return d
b:g= *_i32(a,uint32(l0))
o=Fn13421(m,l1,g)
a=m.M
h=m.ExcPending
if h==0{c=base.I32_wrap_i64(o)
goto c
}
a:return 0
d:k= *(*int32)(unsafe.Add(a,_consts[72]))
l= *_i32(a,uint32(k+140))
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=c
Fn13870(m,1,9518004,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d= -1
goto e
}
func Fn10944(m*base.Module,l0 int32)int32{a:=m.M
var n,g,b,e,h,i,o,j,k,f,c,d,p,l,q int32
n=m.G0
g=1024
b=n-g
m.G0=b
e=Fn37789(m,l0)
a=m.M
h=Fn37997(m,e)
a=m.M
if uint32(g)<=uint32(h){i=1023
base.MemoryCopy(m,b,e,i)
o=0
*_u8(a,uint32(b+i))=uint8(o)
k=68
}else{j=h+1
if j!=0{base.MemoryCopy(m,b,e,j)
}else{}
k=0
}
if k!=0{f=8646096
}else{f=b
}
c=Fn37997(m,f)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{return 0
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
l=d+20
if c!=0{base.MemoryCopy(m,l,f,c)
}else{}
q=0
*_u8(a,uint32(c+l))=uint8(q)
m.G0=b+1024
return d
}
func Fn11003(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i,j,k int32
c=m.G0
a=c-32
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+12))=a+16
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+24
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+20
*(*int32)(unsafe.Add(b,uint32(a)))=a+28
e=Fn11538(m,d,8549570,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto b
}
c:m.G0=a+32
return
a:return
b:g= *(*int32)(unsafe.Add(b,uint32(a)+28))
h= *(*int32)(unsafe.Add(b,uint32(a)+20))
i= *(*int32)(unsafe.Add(b,uint32(a)+24))
j= *(*int32)(unsafe.Add(b,uint32(a)+16))
Fn9387(m,g,h,i,j,0)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l1)+8))=3
goto c
}
func Fn11215(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,h,c,i,j,k,l,n,o,d,p int32
e=l1
f=m.G0
b=f-16
m.G0=b
*_u8(a,uint32(b)+15)=uint8(e)
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g))
if h==0{goto c
}
j= *_i32(a,uint32(l0)+32)
if j!=0{goto d
}
n=Fn11216(m,l0,b+15,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
e:if d==0{goto b
}
p= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=p| -2147483648
b:m.G0=b+16
return
c:c=0
Fn11193(m,l0,c,8,c,13,8950865,c)
a=m.M
i=m.ExcPending
if i==0{goto b
}
a:return
d:k=Fn11208(m,l0,b+15,1,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=k
goto e
}
func Fn11356(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,l,b,f,n,g,h,i,j,o,k,p,d,e,q,r int32
c=0
l=m.G0
b=l-16
m.G0=b
f=9272142
n= *_i32(a,uint32(l1)+40)
g= *_i32(a,uint32(n+l2<<5)+8)
if g<c{d=c
e=f
}else{h= *_i32(a,uint32(l0)+68)
if h==0{d=c
e=f
}else{i=h+g*28
j=int32(*_u8(a,uint32(i)+24))
if 213<uint32(j){k=0
}else{o= *_i32(a,uint32(j<<2)+uint32(_consts[73]))
k=o
}
p= *_i32(a,uint32(i)+20)
d=p
e=k
}
}
q= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(b))=e
Fn13867(m,2,q,d,8579665,b)
a=m.M
r=m.ExcPending
if r!=0{return
}
m.G0=b+16
return
}
func Fn11461(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f,g,h,c,i,j,d,e,k,l int32
b= *(*int32)(unsafe.Add(a,_consts[72]))
f= *_i32(a,uint32(b))
if f!=0{goto c
}
if l0&4095!=0{goto a
}
c=l0& -2097152
i= *_i32(a,uint32(c))
if i!=b{goto a
}
j= *_i32(a,uint32(b)+8)
d=l1+4095
*_i32(a,uint32(b)+8)=j-d&-4096
e=12
Fn11428(m,b,c,int32(uint32(l0)>>(uint(e)%32))&511,int32(uint32(d)>>(uint(e)%32)))
a=m.M
k=m.ExcPending
if k!=0{goto b
}
return
c:g= *_i32(a,uint32(b)+220)
m.T0[g].(func(*base.Module,int32))(m,l0)
a=m.M
h=m.ExcPending
if h==0{return
}
b:return
a:Fn11412(m,9034478)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
}
func Fn11470(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,i,j,c,d,k,e int32
var f int64
g=m.G0
b=g-16
m.G0=b
f=base.I64_extend_i32_u(l0)*base.I64_extend_i32_u(l1)
if int64(uint64(f)>>32)!=0{goto b
}
c=base.I32_wrap_i64(f)
d=Fn11462(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if c==0{e=d
goto a
}
base.MemoryFill(m,d,int32(0),c)
e=d
a:m.G0=b+16
return e
b:h= *(*int32)(unsafe.Add(a,_consts[72]))
i=int32(*_u8(a,uint32(h)+172))
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b)+8)=0
Fn11410(m,i,9513995,b)
a=m.M
j=m.ExcPending
if j==0{e=0
goto a
}
c:return 0
}
func Fn11536(m*base.Module,l0 int32){a:=m.M
var g,b,h,d,e,i,c,j,k,f,l int32
g=m.G0
b=g-16
m.G0=b
h= *(*int32)(unsafe.Add(a,_consts[8]))
d= *_i32(a,uint32(h)+12)
e= *_i32(a,uint32(d)+12)
if e!=0{i= *_i32(a,uint32(e)+4)
c=i+20
}else{c=9844351
}
j=int32(*_u8(a,uint32(c)))
k= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b))=c
if j!=0{f=9362338
}else{f=9844351
}
*_i32(a,uint32(b)+4)=f
Fn13872(m,16,8632621,b)
a=m.M
l=m.ExcPending
if l!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn11557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var w,d,l,f,x,g,c,n,h,o,p,q,i,y,r,s int32
var t,z,b,A,B,C,D int32
var u,j,v,k,e,E int64
_,_=A,C
w=m.G0
d=w-16
m.G0=d
l= *_i32(a,uint32(l0))
f=int32(*_i8(a,uint32(l1)))
if 57<f{goto b
}
if f<=47{goto d
}
e:g=d+8
c=0
n=int32(*_u8(a,uint32(l1)))
h=base.B2i32(n==45)
o=l1+h
u=int64(*_i8(a,uint32(o)))
if base.B2i32(1<uint32(l2))&base.B2i32(u==48)!=0{b=c
goto a
}
if 19<l2-h{b=c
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
if e<0{b=c
goto a
}
k:b=1
a:if b==0{goto b
}
E= *_i64(a,uint32(d)+8)
A=Fn13303(m,l,E,l3)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
l:m.G0=d+16
return
b:C=Fn13293(m,l,l1,l2,l3)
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
if 9<uint32(r&255){b=c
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
j:if e-1<0{b=c
goto a
}
*_i64(a,uint32(g))=0-e
goto k
c:return
}
func Fn11564(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32){a:=m.M
var e,b,c,f,d,g,h,i,j int32
_=i
e=m.G0
b=e-16
m.G0=b
c=Fn11462(m,(l3+28)&-8)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(c)+16)=l3
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d=c+20
if l3!=0{goto b
}
c:g=0
*_u8(a,uint32(l3+d))=uint8(g)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=c
h= *_i32(a,uint32(l0))
i=Fn13303(m,h,l1,b)
a=m.M
j=m.ExcPending
if j==0{m.G0=b+16
return
}
a:return
b:base.MemoryCopy(m,d,l2,l3)
goto c
}
func Fn11572(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,c,f,d,g,h,i,j int32
_=i
e=m.G0
b=e-16
m.G0=b
c=Fn11462(m,(l2+28)&-8)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(c)+16)=l2
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d=c+20
if l2!=0{goto b
}
c:g=0
*_u8(a,uint32(l2+d))=uint8(g)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=c
h= *_i32(a,uint32(l0))
i=Fn13301(m,h,b)
a=m.M
j=m.ExcPending
if j==0{m.G0=b+16
return
}
a:return
b:base.MemoryCopy(m,d,l1,l2)
goto c
}
func Fn11725(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,h,i,j,c,k int32
var l,n int64
d= *_i32(a,uint32(l0)+28)
if d!=0{goto c
}
b=Fn11438(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+16)=14
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
g=0
*_u8(a,uint32(b)+34)=uint8(g)
l= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(b)+20)=l
n= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(b)+26)=n
Fn13410(m,b,9426750)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=int32(*_u8(a,uint32(b)+4))
if i&64!=0{goto b
}
j= *_i32(a,uint32(b))
c=j-1
*_i32(a,uint32(b))=c
if c!=0{goto b
}
Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return
c:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn11726(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,h,i,j,c,k int32
var l,n int64
d= *_i32(a,uint32(l0)+28)
if d!=0{goto c
}
b=Fn11438(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+16)=14
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
g=0
*_u8(a,uint32(b)+34)=uint8(g)
l= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(b)+20)=l
n= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(b)+26)=n
Fn13410(m,b,9436744)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=int32(*_u8(a,uint32(b)+4))
if i&64!=0{goto b
}
j= *_i32(a,uint32(b))
c=j-1
*_i32(a,uint32(b))=c
if c!=0{goto b
}
Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return
c:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn11841(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,b,d,e,h,i,j,k,l,n,c int32
f=l1
g=m.G0
b=g-16
m.G0=b
d= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
e=Fn13284(m,d,l0,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if e!=0{goto b
}
c:m.G0=b+16
return
a:return
b:i=int32(*_u8(a,uint32(d)+4))
if i&128!=0{goto d
}
l=Fn11435(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=l
e: *_i32(a,uint32(e))=c
*_u8(a,uint32(c)+8)=uint8(f)
*_i32(a,uint32(c)+4)=l2
*_i32(a,uint32(c))=l0
goto c
d:j=Fn11413(m,12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=j
goto e
}
func Fn11947(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j,k int32
c=m.G0
b=c-32
m.G0=b
d=int32(*_u8(a,uint32(l1)+19))
if d&16!=0{goto b
}
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=f
Fn13872(m,1,9204321,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:i= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b)+16)=i
Fn13872(m,1,9204409,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:e= *_i32(a,uint32(l1)+348)
if e==0{goto c
}
m.G0=b+32
return 0
a:return 0
}
func Fn11959(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,d,h,e,f,i,j,c,k,l,b,n,o,p,q,r int32
_=p
g=int32(*_u8(a,uint32(l0)+19))
if g&1==0{goto a
}
d= *_i32(a,uint32(l0)+216)
if d==0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[19]))
e= *_i32(a,uint32(h+d))
if e!=0{goto e
}
f:i=Fn11541(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c=i
c:k=Fn37997(m,l1)
a=m.M
l=Fn13251(m,c,l1,k)
a=m.M
b= *_i32(a,uint32(l))
n=int32(*_u8(a,uint32(b)+8))
if n==11{goto g
}
d:r= *_i32(a,uint32(b))
return r
a:c=l0+160
goto c
e:f= *_i32(a,uint32(e)+4)
if f!=0{c=f
goto c
}
goto f
b:return 0
g:o= *_i32(a,uint32(b)+24)
p=Fn12019(m,b,o)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto d
goto d
}
func Fn11960(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,d,h,e,f,i,j,c,k,b,l,n,o,p,q int32
_=o
g=int32(*_u8(a,uint32(l0)+19))
if g&1==0{goto a
}
d= *_i32(a,uint32(l0)+216)
if d==0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[19]))
e= *_i32(a,uint32(h+d))
if e!=0{goto e
}
f:i=Fn11541(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c=i
c:k= *_i32(a,uint32(c)+16)
b= *_i32(a,uint32(k+l1<<5-32))
l=int32(*_u8(a,uint32(b)+8))
if l==11{goto g
}
d:q= *_i32(a,uint32(b))
return q
a:c=l0+160
goto c
e:f= *_i32(a,uint32(e)+4)
if f!=0{c=f
goto c
}
goto f
b:return 0
g:n= *_i32(a,uint32(b)+24)
o=Fn12019(m,b,n)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto d
goto d
}
func Fn12011(m*base.Module,l0 int32)int32{a:=m.M
var b,d,f,g,h,i,j,c,k,l,e int32
b= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+12)
if d!=0{goto c
}
if b==0{goto a
}
i=int32(*_u8(a,uint32(b)+4))
if i&64!=0{e=b
goto b
}
j= *_i32(a,uint32(b))
*_i32(a,uint32(b))=j+1
return b
b:return e
a:c=Fn11437(m)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
l=0
*_u8(a,uint32(c)+24)=uint8(l)
*_i64(a,uint32(c)+16)=7955997337506021380
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c
goto b
c:if b==0{goto a
}
f= *_i32(a,uint32(d)+4)
g=Fn11828(m,f,b)
a=m.M
h=m.ExcPending
if h==0{return g
}
d:return 0
}
func Fn12391(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,b,h,i,j,c,k,d,l,e,n,o,p int32
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(l1)+32)
b=l0+g
h=int32(*_u8(a,uint32(b)+8))
if h==0{goto c
}
d:Fn12390(m,l0+16,l0+f,b,l1,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1)+8)
c=l0+j
k=int32(*_u8(a,uint32(c)+9))
if k==0{goto b
}
d= *_i32(a,uint32(c))
l= *_i32(a,uint32(d))
e=l-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
n= *_i32(a,uint32(c))
Fn13802(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:p= *_i32(a,uint32(l0))
return p+56
c: *_i32(a,uint32(b)+8)=1
goto d
a:return 0
}
func Fn12394(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,j,k,d,l,n,c,o,e,p,f,q,r int32
var s int32
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(l1)+32)
b=l0+i
j=int32(*_u8(a,uint32(b)+8))
if j==12{goto c
}
d=b
d:Fn12379(m,l0+g,h,d,l1,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1)+32)
c=l0+n
o=int32(*_u8(a,uint32(c)+9))
if o==0{goto b
}
e= *_i32(a,uint32(c))
p= *_i32(a,uint32(e))
f=p-1
*_i32(a,uint32(e))=f
if f!=0{goto b
}
q= *_i32(a,uint32(c))
Fn13802(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s= *_i32(a,uint32(l0))
return s+56
c:k= *_i32(a,uint32(b))
d=k
goto d
a:return 0
}
func Fn12460(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,d,g,b,h,c,i,j,k,l,n,o,p,e int32
f= *_i32(a,uint32(l1)+12)
d=l0+f
g= *_i32(a,uint32(l1)+8)
b=l0+g
h=int32(*_u8(a,uint32(b)+8))
if h==6{goto a
}
*_i32(a,uint32(l0))=l1
k=int32(*_u8(a,uint32(b)+8))
if k==0{goto b
}
c:n=Fn13655(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
*_i32(a,uint32(d))=n
p= *_i32(a,uint32(l0))
e=p
e:return e+28
a:c= *_i32(a,uint32(b))
i=int32(*_u8(a,uint32(c)+4))
if i&64==0{goto f
}
g: *_i32(a,uint32(d))=c
e=l1
goto e
f:j= *_i32(a,uint32(c))
*_i32(a,uint32(c))=j+1
goto g
b:Fn12086(m,l0)
a=m.M
l=m.ExcPending
if l==0{goto c
}
d:return 0
}
func Fn12478(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,g,d,h,e,i,j,k,l,n,o,p int32
var q int64
f= *_i32(a,uint32(l1)+4)
b=l0+f
c= *_i32(a,uint32(l0)+8)
if c==0{goto c
}
q= *_i64(a,uint32(b))
n= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=n
*_i64(a,uint32(c))=q
a:o=Fn12476(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
return o
c:g=int32(*_u8(a,uint32(b)+9))
if g==0{goto a
}
d= *_i32(a,uint32(b))
h= *_i32(a,uint32(d))
e=h-1
*_i32(a,uint32(d))=e
if e!=0{goto a
}
*_i32(a,uint32(l0))=l1
i= *_i32(a,uint32(b))
Fn13802(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k=Fn12476(m,l0,l1)
a=m.M
l=m.ExcPending
if l==0{return k
}
b:return 0
}
func Fn12724(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,d,b,c,e,h,f,i,j,k,l int32
g= *_i32(a,uint32(l1)+8)
d=g-1
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(c)+20)
if uint32(e)<=uint32(d){goto b
}
f=d
c:i= *_i32(a,uint32(c)+28)
j=int32(*_u8(a,uint32(i+f*20)+11))
if j&6==0{goto a
}
k= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=k| -2147483648
d:return l1+28
a:l= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=l&2147483647
goto d
b:h=int32(*_u8(a,uint32(c)+5))
if h&64==0{goto a
}
f=e
goto c
}
func Fn12756(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,b,c,i,j,d,k,e,l,f,n,o int32
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(l1)+8)
b=l0+h
c=int32(*_u8(a,uint32(b)+8))
if c!=6{goto d
}
e=b
e:Fn12754(m,g,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c:o= *_i32(a,uint32(l0))
return o
b:f=0
Fn13876(m,f,8850268,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto c
d:if c!=10{goto f
}
d= *_i32(a,uint32(b))
k=int32(*_u8(a,uint32(d)+16))
if k!=6{goto b
}
e=d+8
goto e
f:if c!=0{goto b
}
Fn12086(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[33]))
if j!=0{goto c
}
goto b
a:return 0
}
func Fn12880(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,j,k,b,f,w,l,g,n,c,d,o,x,y int32
var p,h,q,i,e,z,A,B,C,D,r,E,F,G int32
var s,H int64
t= *_i32(a,uint32(l0)+40)
u= *_i32(a,uint32(l1)+16)
v= *_i32(a,uint32(t+u))
if v==0{goto d
}
e:return l1+28
f:G= *_i32(a,uint32(l0))
return G
d:j= *(*int32)(unsafe.Add(a,_consts[77]))
k= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(k)+16)
f= *_i32(a,uint32(j)+16)
w= *_i32(a,uint32(j)+12)
s= *_i64(a,uint32(b)+8)
l= *_i32(a,uint32(f+(w|base.I32_wrap_i64(s))<<2))
if l== -1{goto g
}
g=l+f
n= *_i32(a,uint32(g)+24)
if n==b{i=g
goto b
}
c=g
d=n
h:H= *_i64(a,uint32(c)+16)
if H!=s{goto a
}
if d==0{goto a
}
o= *_i32(a,uint32(d)+16)
x= *_i32(a,uint32(b)+16)
if o!=x{goto a
}
y=Fn37983(m,d+20,b+20,o)
a=m.M
if y==0{i=c
goto b
}
a:p= *_i32(a,uint32(c)+12)
if p== -1{goto i
}
h=p+f
q= *_i32(a,uint32(h)+24)
if q!=b{c=h
d=q
goto h
}
i=h
b:e=i
c:if e==0{goto j
}
*_i32(a,uint32(l0))=l1
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(z))
B=Fn11831(m,e,k,A)
a=m.M
C=m.ExcPending
if C!=0{goto k
}
D= *(*int32)(unsafe.Add(a,_consts[33]))
if D!=0{goto f
}
r=B
l:E= *_i32(a,uint32(l0)+40)
F= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(E+F))=r
goto e
g:e=0
goto c
i:e=0
goto c
j:r=0
goto l
k:return 0
}
func Fn12899(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e int64
var b,f,g,h,i,c,j,k,l,d int32
_=h
e= *(*int64)(unsafe.Add(a,_consts[78]))
if e<=0{goto a
}
d=l1+28
b:return d
a:b= *_i32(a,uint32(l1)+8)
f=int32(*_u8(a,uint32(l1)+27))
if f!=0{goto c
}
d:h=27830836
i= *(*int32)(unsafe.Add(a,_consts[79]))
c=i-1
*(*int32)(unsafe.Add(a,_consts[79]))=c
if c==0{goto e
}
f:j=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if j!=1{d=b
goto b
}
k=Fn12112(m,l0,b)
a=m.M
l=m.ExcPending
if l!=0{goto g
}
return k
c:g= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+g)+8)=3
goto d
e: *(*int32)(unsafe.Add(a,_consts[79]))=65536
m.Gophper.Yield(m)
a=m.M
goto f
g:return 0
}
func Fn12906(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,c,h,i,d,j,k,e,f,l,n int32
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l1)+4)
b=l0+g
c=int32(*_u8(a,uint32(b)+8))
if c==12{goto c
}
d= *_i32(a,uint32(l1)+8)
if c==10{e=b
f=d
goto b
}
Fn13870(m,8,8884338,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn12716(m,b,d,1,l1,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d:n= *_i32(a,uint32(l0))
return n+28
b:Fn12598(m,e,f,1,l1,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto d
c:h= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(b))
e=i
f=h
goto b
a:return 0
}
func Fn13209(m*base.Module,l0 int32){a:=m.M
var f,b,n,g,c,o,d,h,p,e,q,r,i,s,t,j int32
var u,v,w,x,k,y,l int32
_,_,_,_=q,s,u,w
f= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=f&1023
b=int32(uint32(f)>>10)&1048575
n= *(*int32)(unsafe.Add(a,_consts[81]))
if 524288<=uint32(n){g= *(*int32)(unsafe.Add(a,_consts[82]))
c=g+b<<2
o= *_i32(a,uint32(c))
if o&-4!=l0{d=c
for{h=d+2097152
p= *_i32(a,uint32(d)+uint32(_consts[83]))
if l0!=p&-4{d=h
continue
}
break
break
}
e=h
}else{e=c
}
q=28093216
r= *(*int32)(unsafe.Add(a,_consts[84]))
i=2
*(*int32)(unsafe.Add(a,_consts[84]))=(e-g)>>(uint(i)%32)
s=28093232
t= *(*int32)(unsafe.Add(a,_consts[85]))
j=1
*(*int32)(unsafe.Add(a,_consts[85]))=t-j
*_i32(a,uint32(e))=r<<(uint(i)%32)|j
return
}
u=28093216
v= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=b
w=28093232
x= *(*int32)(unsafe.Add(a,_consts[85]))
k=1
*(*int32)(unsafe.Add(a,_consts[85]))=x-k
y= *(*int32)(unsafe.Add(a,_consts[82]))
l=2
*_i32(a,uint32(y+b<<(uint(l)%32)))=v<<(uint(l)%32)|k
return
}
func Fn13238(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,d,f,g,h,i,j,k,b,l,n,c,o int32
_,_=f,j
e= *_i32(a,uint32(l1))
d= *_i32(a,uint32(e)+48)
if d==0{goto c
}
if l2==0{goto b
}
h= *_i32(a,uint32(d)+12)
i=int32(*_u8(a,uint32(h)+5))
if i&16!=0{goto b
}
j=Fn11970(m,0,8989364,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
c:f=Fn11970(m,0,8642691,0)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
b:b=Fn11442(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn13459(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c= *_i32(a,uint32(l1))
o= *_i32(a,uint32(c))
*_i32(a,uint32(c))=o+1
*_i32(a,uint32(b)+64)=23707200
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=c
return b
}
func Fn13341(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,h,i,j,k,l,b,n,c,o,d,p,e,f,q int32
_=h
g=int32(*_u8(a,uint32(l0)+8))
if g&4!=0{goto c
}
d:j= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=j+1
Fn13340(m,l0,309,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0))
b=l-1
*_i32(a,uint32(l0))=b
if b==0{goto e
}
c= *_i32(a,uint32(l0)+4)
if c==26{goto f
}
e=l0
f=c
g:if f&-1008!=0{goto b
}
Fn13207(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:return
c:h=Fn13267(m,l0,0)
a=m.M
i=m.ExcPending
if i==0{goto d
}
a:return
e:Fn13315(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
f:o=int32(*_u8(a,uint32(l0)+17))
if o&2==0{goto b
}
d= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(d)+4)
e=d
f=p
goto g
}
func Fn13504(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var G,b,H,I,e,c,f,g,p,q,J,K,L,r,N,s int32
var t,u,v,h,w,O,x,d,P,i,j,k,y,z,Q,R int32
var S,A,T,l,B,C,D,E,U,n,F,V,o int32
G=m.G0
b=G-32
m.G0=b
H= *_i32(a,uint32(l0)+16)
if H==l2{goto f
}
e=0
if l1==e{o=e
goto b
}
c=b+28
f= *(*int32)(unsafe.Add(a,_consts[8]))
if f==0{goto g
}
g= *_i32(a,uint32(f)+12)
p=int32(*_u8(a,uint32(g)))
if p!=1{goto h
}
v=g
i:h= *_i32(a,uint32(v)+12)
if c!=0{goto j
}
k:if h==0{goto l
}
O= *_i32(a,uint32(h)+4)
d=O+20
a:P= *_i32(a,uint32(b)+28)
i=0
j= *(*int32)(unsafe.Add(a,_consts[8]))
if j==i{n=i
goto c
}
k= *_i32(a,uint32(j)+12)
y=int32(*_u8(a,uint32(k)))
if y==1{E=k
goto d
}
z= *_i32(a,uint32(j))
Q=int32(*_u8(a,uint32(z)+24))
if Q&252==204{goto m
}
l=k
B=y
n:switch B-1{case 0:E=l
goto d
case 1:goto o
default:n=i
}
c:F=n
p: *_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=F
*_i32(a,uint32(b)+4)=P
*_i32(a,uint32(b))=d
Fn13878(m,8987082,b)
a=m.M
V=m.ExcPending
if V!=0{goto q
}
o=e
b:m.G0=b+32
return o
f:I= *_i32(a,uint32(l0)+20)
o=I
goto b
e:x=9844351
*_i32(a,uint32(c))=x
d=x
goto a
g:if c!=0{goto e
}
d=9844351
goto a
r:if c!=0{goto e
}
d=9844351
goto a
h:q= *_i32(a,uint32(f))
J=int32(*_u8(a,uint32(q)+24))
if J&252==204{goto s
}
s=g
t=p
t:u=1
if uint32(u)<uint32((t-u)&255){goto r
}
v=s
goto i
s:K= *(*int32)(unsafe.Add(a,_consts[86]))
L= *_i32(a,uint32(q)+16)
r= *_i32(a,uint32(K+L<<2))
N=int32(*_u8(a,uint32(r)))
s=r
t=N
goto t
j:if h!=0{goto u
}
w=9844351
v: *_i32(a,uint32(c))=w
goto k
u:w=9362338
goto v
l:d=9844351
goto a
d:U= *_i32(a,uint32(E)+8)
n=U+20
goto c
o:C= *_i32(a,uint32(l)+8)
if C!=0{goto w
}
D=8749315
x:F=D
goto p
m:R= *(*int32)(unsafe.Add(a,_consts[86]))
S= *_i32(a,uint32(z)+16)
A= *_i32(a,uint32(R+S<<2))
T=int32(*_u8(a,uint32(A)))
l=A
B=T
goto n
w:D=C+20
goto x
q:return 0
}
func Fn13518(m*base.Module,l0 int32){a:=m.M
var f,g,h,c,b,d,e,i,j,k,l int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
c= *_i32(a,uint32(l0))
if c!=0{goto b
}
c: *_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
l=m.G0
m.G0=l+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b=c
d:d= *_i32(a,uint32(b))
e= *_i32(a,uint32(l0)+16)
if e!=0{goto e
}
f:j=int32(*_u8(a,uint32(l0)+20))
if j!=0{goto g
}
Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto h
}
i:if d!=0{b=d
goto d
}
goto c
e:m.T0[e].(func(*base.Module,int32))(m,b+8)
a=m.M
i=m.ExcPending
if i==0{goto f
}
h:return
g:Fn38023(m,b)
a=m.M
goto i
}
func Fn13602(m*base.Module,l0 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j,k int32
d= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(d-int32(uint32(e^-1)>>30)&1)<<4+48)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+16)=l0
*_i64(a,uint32(b))=34359738369
c=0
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+24)=c
g= *_i32(a,uint32(l0)+280)
*_i32(a,uint32(b)+20)=g
Fn13595(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=int32(*_u8(a,uint32(l0)+19))
if i&64!=0{goto b
}
c:return b
a:return 0
b:j= *_i32(a,uint32(b)+16)
k= *_i32(a,uint32(j)+24)
*_i64(a,uint32(b+k<<4+40))=0
goto c
}
func Fn13603(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,i,j,b,e,k,f,l,g,n,h,o int32
d=0
c= *_i32(a,uint32(l0)+16)
i=int32(*_u8(a,uint32(c)+18))
if i&32==d{}else{j= *_i32(a,uint32(c)+24)
if j==0{}else{b=l0+40
e=d
for{if l1!=0{k=int32(*_u8(a,uint32(b)))
if k==0{}else{f=b+4
l= *_i32(a,uint32(f))
*_i32(a,uint32(f))=l|2
}
}else{g=b+4
n= *_i32(a,uint32(g))
*_i32(a,uint32(g))=n& -3
}
h=e+1
o= *_i32(a,uint32(c)+24)
if uint32(h)<uint32(o){b=b+16
e=h
continue
}
break
break
}
}
}
return
}
func Fn13701(m*base.Module,l0 int32)int32{j:=m.M
var c,d,a,e,f,g,h,i,b int32
c= *(*int32)(unsafe.Add(j,uint32(l0)+16))
if c==0{goto c
}
d=l0+20
a=d
d:e=0
f=int32(*(*uint8)(unsafe.Add(j,uint32(a))))
if uint32((f-123)&255)<181{b=e
goto a
}
g=f-58
if uint32(g&255)<=38{goto e
}
b:h=1
i=a+h
if uint32(i)<uint32(d+c){a=i
goto d
}
b=h
a:return b
c:return 1
e:if base.I32_wrap_i64(int64(base.Ui64(int64(541165879423))>>(uint(base.I64_extend_i32_u(g))%64)))&1!=0{b=e
goto a
}
goto b
goto b
}
func Fn13753(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,j,e,k,l,f,n,o,g,h,b,i int32
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+8)
if c<d{goto a
}
e=d+16
*_i32(a,uint32(l0)+8)=e
k= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(l0))
f=Fn11467(m,k,l,e,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
*_i32(a,uint32(l0)+12)=f
o= *_i32(a,uint32(l0)+4)
g=o
h=f
c:b= *_i32(a,uint32(l0))
if b!=0{goto d
}
e:i= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=i+1
return i
a:j= *_i32(a,uint32(l0)+12)
g=c
h=j
goto c
b:return 0
d:base.MemoryCopy(m,h+g*b,l1,b)
goto e
}
func Fn13769(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,s,d,e,f,t,n,g,h,i,o,p,q,j,r int32
var k,u,v,w,x,b int32
c=0
l=int32(*_u8(a,uint32(l0)+28))
s=int32(*_u8(a,uint32(l1)+28))
if l!=s{b=c
goto a
}
switch l{case 0:goto c
case 1:goto d
case 2:goto e
default:b=c
}
a:return b
e:w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l1))
b=base.B2i32(w==x)
goto a
d:u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(l1))
return base.B2i32(u==v)
c:d= *_i32(a,uint32(l0)+20)
e= *_i32(a,uint32(l1)+20)
if d==e{goto f
}
f= *_i32(a,uint32(d)+16)
t= *_i32(a,uint32(e)+16)
if f!=t{b=c
goto a
}
n=20
g=0
if f==g{k=g
goto b
}
h=d+n
i=e+n
o=f
g:p=int32(*_u8(a,uint32(h)))
q=int32(*_u8(a,uint32(i)))
if p==q{goto h
}
k=p-q
b:return base.B2i32(k==0)
f:return 1
h:j=1
r=o-j
if r!=0{h=h+j
i=i+j
o=r
goto g
}
k=g
goto b
}
func Fn13841(m*base.Module,l0 int32){a:=m.M
var c,d,h,b,e,i,j,k,f,g,l,n,o int32
c=l0-56
d= *_i32(a,uint32(l0-36))
if d!=0{goto b
}
c:Fn13316(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn13313(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn13600(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
b:h= *_i32(a,uint32(l0-40))
b=h+16
e=d<<5
d:i=int32(*_u8(a,uint32(b-8)))
if i!=0{goto e
}
f:f=32
g=e-f
if g!=0{b=b+f
e=g
goto d
}
goto c
e:j= *_i32(a,uint32(b))
Fn13817(m,j<<3,c|1,0)
a=m.M
k=m.ExcPending
if k==0{goto f
}
a:return
}
func Fn13856(m*base.Module,l0 int32){a:=m.M
var f,b,g,d,h,i,c,j,k,l,n,o,p,e,q int32
_=l
f=m.G0
b=f-16
m.G0=b
*_i64(a,uint32(b)+8)=0
Fn13854(m,b+8,l0,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d= *_i32(a,uint32(b)+8)
h= *_i32(a,uint32(d)+16)
i=0
*_u8(a,uint32(d+h)+20)=uint8(i)
c= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(c)+16)
k= *(*int32)(unsafe.Add(a,_consts[87]))
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,c+20,j)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*_u8(a,uint32(c)+4))
if o&64!=0{goto b
}
p= *_i32(a,uint32(c))
e=p-1
*_i32(a,uint32(c))=e
if e!=0{goto b
}
Fn11415(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+16
return
a:return
}
func Fn13878(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,b,g,h,i,j,d,k,e,l int32
_=i
f=m.G0
c=f-16
m.G0=c
*_i32(a,uint32(c)+12)=l1
b=Fn13851(m,0,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(c))=b
h= *(*int32)(unsafe.Add(a,_consts[88]))
i=Fn11991(m,h,0,9204975,c)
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
b:m.G0=c+16
return
a:return
c:Fn38023(m,b)
a=m.M
goto b
}
func Fn13880(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,b,g,h,i,j,d,k,e,l int32
_=i
f=m.G0
c=f-16
m.G0=c
*_i32(a,uint32(c)+12)=l1
b=Fn13851(m,0,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(c))=b
h= *(*int32)(unsafe.Add(a,_consts[89]))
i=Fn11991(m,h,0,9204975,c)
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
b:m.G0=c+16
return
a:return
c:Fn38023(m,b)
a=m.M
goto b
}
func Fn13895(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,b,g,h,i,j,d int32
var c,e int64
f=m.G0
b=f-32
m.G0=b
g= *_i32(a,uint32(l0))
c=Fn13421(m,l1,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{goto c
}
if 49151<uint64(c){e=c
goto b
}
i= *_i32(a,uint32(l0))
*_i64(a,uint32(b+16))=c
*_i64(a,uint32(b)+8)=49152
*_i32(a,uint32(b))=i
Fn13870(m,2,9723871,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d= -1
d:m.G0=b+32
return d
b: *(*int64)(unsafe.Add(a,_consts[90]))=e
d=0
goto d
a:return 0
c:e=49152
goto b
}
func Fn13942(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,g,h,i,d,j,k,l,e,n,f int32
b= *_i32(a,uint32(l0)+20)
c= *_i32(a,uint32(b)+100)
if c==0{goto a
}
i= *_i32(a,uint32(b)+104)
d=Fn11469(m,c,l2+i+1)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
*_i32(a,uint32(b)+100)=d
if l2!=0{goto c
}
d:l= *_i32(a,uint32(b)+104)
e=l+l2
*_i32(a,uint32(b)+104)=e
n= *_i32(a,uint32(b)+100)
f=0
*_u8(a,uint32(n+e))=uint8(f)
return f
a:g=Fn11473(m,l1,l2)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(b)+104)=l2
*_i32(a,uint32(b)+100)=g
return 0
}
b:return 0
c:k= *_i32(a,uint32(b)+104)
base.MemoryCopy(m,d+k,l1,l2)
goto d
}
func Fn14071(m*base.Module,l0 int32)int32{a:=m.M
var c,n,o,f,g,h,p,d,q,b,i,j,r,s,e,k int32
var l int32
_=n
c=0
n=base.B2i32(l0<c)
if l0<c{goto c
}
o= *(*int32)(unsafe.Add(a,_consts[92]))
if o<=l0{goto c
}
f= *(*int32)(unsafe.Add(a,_consts[93]))
if f==0{goto e
}
g=f+l0*20
h= *_i32(a,uint32(g))
if 0<=h{d=h
goto a
}
p=int32(*_u8(a,uint32(g)+8))
if p!=1{d=l0
goto a
}
*(*int32)(unsafe.Add(a,_consts[91]))=8
return 0
d:return l
a:q=m.G0
b=q-32
m.G0=b
i=Fn37746(m,d,b+8)
a=m.M
if i!=0{e=i
goto b
}
j=59
r=int32(*_u8(a,uint32(b)+8))
if r!=2{e=j
goto b
}
s=int32(*_u8(a,uint32(b)+16))
if s&36!=0{e=j
goto b
}
k=1
f:m.G0=b+32
l=k
goto d
c:if l0<c{l=c
goto d
}
d=l0
goto a
e:d=l0
goto a
b: *(*int32)(unsafe.Add(a,_consts[91]))=e
k=0
goto f
}
func Fn14105(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,v,g,i,w,x,b,j,e,y,k,z,h,l,n,A int32
var o int32
var c,B,C,D,E,p,d,q,r,s,t,u,F,G,H int64
f= -1
v=m.G0
g=v-16
m.G0=g
i=Fn14097(m,l0,g+12,28254700,28254704,1)
a=m.M
if i==f{goto b
}
w= *(*int32)(unsafe.Add(a,_consts[94]))
x=m.G0
b=x+ -64
m.G0=b
j=Fn37751(m,i,0,w,b)
a=m.M
if j!=0{goto c
}
c=0
*_i64(a,uint32(l1)+24)=c
B= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l1)+16)=B
C= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1)+8)=C
D= *_i64(a,uint32(b))
*_i64(a,uint32(l1))=D
*_i64(a,uint32(l1)+32)=c
*_i64(a,uint32(l1)+40)=c
*_i64(a,uint32(l1)+56)=c
E= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l1)+48)=E
*_i64(a,uint32(l1)+64)=c
e=0
*_i32(a,uint32(l1)+100)=e
*_i32(a,uint32(l1)+84)=e
p= *_i64(a,uint32(b)+56)
d=1000000000
q=base.I64_div_u_s(p,d)
*_i64(a,uint32(l1)+104)=q
r= *_i64(a,uint32(b)+48)
s=base.I64_div_u_s(r,d)
*_i64(a,uint32(l1)+88)=s
t= *_i64(a,uint32(b)+40)
u=base.I64_div_u_s(t,d)
*_i64(a,uint32(l1)+72)=u
F=t-u*d
*_u32(a,uint32(l1)+80)=uint32(F)
G=r-s*d
*_u32(a,uint32(l1)+96)=uint32(G)
H=p-q*d
*_u32(a,uint32(l1)+112)=uint32(H)
*_i32(a,uint32(l1)+140)=e
*_i64(a,uint32(l1)+132)=c
*_i64(a,uint32(l1)+124)=c
*_i64(a,uint32(l1)+116)=c
y=int32(*_u8(a,uint32(b)+16))
k=(y-2)&255
if 5<uint32(k){h=e
goto a
}
z=int32(*_u16(a,uint32(k<<1)+uint32(_consts[95])))
*_i32(a,uint32(l1+24))=z
h=e
a:m.G0=b- -64
l=h
d:m.G0=g+16
if l==0{goto e
}
o=f
f:return o
b: *(*int32)(unsafe.Add(a,_consts[91]))=44
l=f
goto d
c: *(*int32)(unsafe.Add(a,_consts[91]))=j
h= -1
goto a
e:n=0
Fn14103(m,l0,l1,n)
a=m.M
A=m.ExcPending
if A==0{o=n
goto f
}
return 0
}
func Fn14119(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,i,j,b,k,l,n int32
var c,o int64
_=i
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
g=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if g==0{goto c
}
d:n=m.G0
m.G0=n+32
return
b:base.Wasm_trap_unreachable()
for{}
c:h=1
*(*uint8)(unsafe.Add(a,_consts[96]))=uint8(h)
c=m.Gophper.Sig_take(m)
a=m.M
if c!=0{goto e
}
f:b= *(*int32)(unsafe.Add(a,_consts[98]))
if b!=0{goto g
}
a:l=0
*(*uint8)(unsafe.Add(a,_consts[96]))=uint8(l)
goto d
e:i=28151192
o= *(*int64)(unsafe.Add(a,_consts[97]))
*(*int64)(unsafe.Add(a,_consts[97]))=o|c
Fn14118(m)
a=m.M
j=m.ExcPending
if j==0{goto f
}
h:return
g:m.T0[b].(func(*base.Module,int32))(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto h
}
goto a
goto a
}
func Fn14156(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,b,g,e,h,i,f,j,k,l int32
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(l2))
if d<c{goto d
}
b=d
e:if 76695842<=b{goto b
}
g= *_i32(a,uint32(l0)+4)
if b<g{goto c
}
e=Fn31607(m,l0,b+1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if e==0{goto c
}
if e!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:Fn14151(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:b=c
goto e
c:f=Fn31595(m,l1,l2,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if f!=0{goto f
}
return
a:return
f:if f!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14157(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,b,g,e,h,i,f,j,k,l int32
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(l2))
if d<c{goto d
}
b=d
e:if 76695842<=b{goto b
}
g= *_i32(a,uint32(l0)+4)
if b<g{goto c
}
e=Fn31607(m,l0,b+1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if e==0{goto c
}
if e!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:Fn14151(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:b=c
goto e
c:f=Fn31623(m,l1,l2,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if f!=0{goto f
}
return
a:return
f:if f!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14163(m*base.Module,l0 int32)int64{a:=m.M
var d,e,j,f,k,b,g int64
var h,c,i,l int32
d=0
h= *_i32(a,uint32(l0))
if h<=0{b=d
}else{c= *_i32(a,uint32(l0)+12)
e=int64(*_u32(a,uint32(c)))
i=h-1
if i==0{b=e
}else{j=int64(*_u32(a,uint32(c)+4))
f=j<<28|e
if i==1{b=f
}else{k=int64(*_u32(a,uint32(c)+8))
b=k<<56|f
}
}
}
l= *_i32(a,uint32(l0)+8)
if l==1{g=d-b|int64(-9223372036854775807-1)
}else{g=b&9223372036854775807
}
return g
}
func Fn14437(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,j,k,c,l,n,d,o,b,e,f,p int32
g=m.G0
h=m.G4
if g-h<65536{goto a
}
i=m.G0
m.G0=i-32
if l1==0{goto b
}
j=int32(*_u8(a,uint32(l1)))
if j!=0{goto c
}
c=1
d:l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l))
d=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l0,c)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
b=0
f:e=int32(*_u8(a,uint32(l1+b)))
*_u8(a,uint32(d+b))=uint8(e)
if e!=0{b=b+1
goto f
}
f=d
g:p=m.G0
m.G0=p+32
return f
a:base.Wasm_trap_unreachable()
for{}
b:f=0
goto g
c:k=Fn37997(m,l1+1)
a=m.M
c=k+2
goto d
e:return 0
}
func Fn14440(m*base.Module,l0 int32,l1 int32){b:=m.M
var f,a,c,g,h,i,d,j,e,k int32
if l0==0{goto a
}
if l1==0{goto a
}
f=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
if f==0{e=l0
goto b
}
a=l0
c=l1+1
g=f
h=19
d: *(*uint8)(unsafe.Add(b,uint32(a)))=uint8(g)
i=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
if i==0{goto c
}
d=1
j=h-d
if j!=0{a=a+d
c=c+d
g=i
h=j
goto d
}
e=a+1
b:k=0
*(*uint8)(unsafe.Add(b,uint32(e)))=uint8(k)
a:return
c:e=a+1
goto b
goto c
}
func Fn14470(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,h,c,i,j,b,k,d,e,l int32
f=m.G0
g=m.G4
if f-g<65536{base.Wasm_trap_unreachable()
for{}
}else{h=m.G0
m.G0=h-32
c= *_i32(a,uint32(l0)+uint32(_consts[99]))
i= *_i32(a,uint32(c))
j= *_i32(a,uint32(i))
b=m.T0[j].(func(*base.Module,int32,int32)int32)(m,c,24)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
d=0
*_i32(a,uint32(b)+20)=d
*_i64(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=l2
e=b+16
*_i32(a,uint32(e))=l1
*_i32(a,uint32(e)+4)=10130
*_i32(a,uint32(b)+12)=1
l=m.G0
m.G0=l+32
return b
}
}
func Fn14516(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,d,c,a,f int32
e= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[100])))
if uint32(e-4)<4294967293{goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l1)+28))
if d==0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(d)))
switch c-76{case 0:goto c
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto a
case 18:a=728
goto b
default:}
if c!=6{goto d
}
a=731
b:Fn14610(m,l0,l1,a)
b=m.M
f=m.ExcPending
if f!=0{goto e
}
a:return
c:a=729
goto b
d:if c!=34{goto a
}
a=730
goto b
e:return
}
func Fn14517(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,d,c,a,f int32
e= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[100])))
if uint32(e-4)<4294967293{goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l1)+28))
if d==0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(d)))
switch c-76{case 0:goto c
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto a
case 18:a=744
goto b
default:}
if c!=6{goto d
}
a=746
b:Fn14610(m,l0,l1,a)
b=m.M
f=m.ExcPending
if f!=0{goto e
}
a:return
c:a=745
goto b
d:if c!=34{goto a
}
a=747
goto b
e:return
}
func Fn14535(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,j,k,a,e,f,l,g,d,n,h,o,p,q,r,c int32
var s int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
m.G0=k-32
if l1!=0{goto d
}
e:s=m.G0
m.G0=s+32
return
c:base.Wasm_trap_unreachable()
for{}
d:a=l1
f:e= *(*int32)(unsafe.Add(b,uint32(a)+8))
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
if f!=0{goto g
}
h:if a==0{goto i
}
g= *(*int32)(unsafe.Add(b,uint32(a)+44))
if g==5{goto j
}
d=base.B2i32(g==7)
a:if d==0{goto k
}
l:q=Fn14534(m,l0,a)
b=m.M
r=m.ExcPending
if r!=0{goto m
}
c=q
b:if c!=0{a=c
goto f
}
goto e
g:Fn14535(m,l0,f)
b=m.M
l=m.ExcPending
if l==0{goto h
}
m:return
i:d=0
goto a
j:d=1
goto a
k:if a==0{goto n
}
n= *(*int32)(unsafe.Add(b,uint32(a)+44))
h=base.B2i32(n==4)
o:if h==0{c=e
goto b
}
o= *(*int32)(unsafe.Add(b,uint32(a)+36))
p= *(*int32)(unsafe.Add(b,uint32(a)+40))
if uint32(o)<uint32(p){c=e
goto b
}
goto l
n:h=0
goto o
}
func Fn14618(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c,g,h,i int32
a=0
a:d= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[101])))
if d==l0{goto b
}
e= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[102])))
if e==l0{goto c
}
f= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[103])))
if f==l0{goto d
}
c=a+24
if c!=2328{a=c
goto a
}
return 9317212
b:i= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[104])))
return i
c:h= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[105])))
return h
d:g= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[106])))
return g
}
func Fn14696(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,d,i,j,k,l,e,n,o int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
if l1!=0{goto d
}
e:o=m.G0
m.G0=o+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b=l1
f:c= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(b)+28)
if d==0{goto a
}
i= *_i32(a,uint32(d)+20)
if i!=10135{goto a
}
j= *_i32(a,uint32(l0)+68)
k= *_i32(a,uint32(b)+12)
Fn14688(m,j,k)
a=m.M
l=m.ExcPending
if l!=0{goto g
}
b:if c!=0{b=c
goto f
}
goto e
a:e= *_i32(a,uint32(b)+12)
if e==0{goto b
}
Fn14696(m,l0,e)
a=m.M
n=m.ExcPending
if n==0{goto b
}
g:return
}
func Fn14731(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,h,i,c,j,b,k,l,n,o,p,q,r,s,g int32
var d,t,u,v,w int32
var x,y int64
e= *_i32(a,uint32(l0)+68)
f= *_i32(a,uint32(e)+124)
h= *_i32(a,uint32(f))
i= *_i32(a,uint32(h))
c=m.T0[i].(func(*base.Module,int32,int32)int32)(m,f,68)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
base.MemoryFill(m,c,int32(0),int32(68))
*_i32(a,uint32(c)+44)=4
x= *_i64(a,uint32(e))
*_i64(a,uint32(c)+48)=x
b=27832384
d:k= *_i32(a,uint32(b-96))
if k==l1{goto e
}
l= *_i32(a,uint32(b+-64))
if l==l1{goto f
}
n= *_i32(a,uint32(b-32))
if n==l1{goto g
}
o= *_i32(a,uint32(b))
if o==l1{g=b
goto b
}
p= *_i32(a,uint32(b+32))
if p==l1{goto h
}
q= *_i32(a,uint32(b- -64))
if q==l1{goto i
}
r= *_i32(a,uint32(b+96))
if r==l1{goto j
}
s= *_i32(a,uint32(b+128))
if s==l1{goto k
}
if uint32(b+160)<27837152{b=b+256
goto d
}
d=0
a: *_i32(a,uint32(c)+60)=1
*_i32(a,uint32(c)+44)=5
t= *_i32(a,uint32(l0)+uint32(_consts[99]))
u= *_i32(a,uint32(d)+4)
v=Fn14437(m,t,u)
a=m.M
w=m.ExcPending
if w==0{*_i32(a,uint32(c)+28)=d
*_i32(a,uint32(c)+32)=v
y= *_i64(a,uint32(e)+48)
*_i64(a,uint32(c)+36)=y
return c
}
c:return 0
b:d=g
goto a
e:g=b-96
goto b
f:d=b+ -64
goto a
g:d=b-32
goto a
h:d=b+32
goto a
i:d=b- -64
goto a
j:d=b+96
goto a
k:d=b+128
goto a
}
func Fn15094(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,i,f,j,k,l,g,n,o,h,p,q int32
if l0==0{goto a
}
if l1==0{goto a
}
if l1==0{goto b
}
c=Fn37997(m,l1)
a=m.M
d=0
if d<c{goto c
}
e=d
d:b=e
e:if b==0{goto f
}
i= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+4)
if uint32(i-f)<=uint32(b){goto g
}
g=f
h:if b!=0{goto i
}
j:o= *_i32(a,uint32(l0)+4)
h=o+b
*_i32(a,uint32(l0)+4)=h
p= *_i32(a,uint32(l0))
q=0
*_u8(a,uint32(p+h))=uint8(q)
a:return
b:b=0
goto e
c:e=c
goto d
f:return
g:j=Fn15090(m,l0,b)
a=m.M
k=m.ExcPending
if k!=0{goto k
}
if j<0{goto l
}
l= *_i32(a,uint32(l0)+4)
g=l
goto h
k:return
l:return
i:n= *_i32(a,uint32(l0))
base.MemoryCopy(m,n+g,l1,b)
goto j
}
func Fn15118(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,i,c int32
if l1==0{goto b
}
*_i32(a,uint32(l1))=0
b=32
if uint32(l0-b)<4294967265{c=b
goto a
}
if l0==1{goto c
}
d=l0*28
e=int32(1)<<(uint(l0)%32)
if e&2118122481==0{goto d
}
if e&385!=0{c=b
goto a
}
f= *_i32(a,uint32(d)+uint32(_consts[107]))
g=0
h=Fn15119(m,f,f,3,g,g,l1)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
c=h
a:return c
b:return 115
c:return 0
d: *_i32(a,uint32(l1))=d+24050576
return 0
e:return 0
}
func Fn15255(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c= *_i32(a,uint32(l0)+36)
d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(l0)+204)
if e!=0{f=e
}else{f=l1
}
b=d+f
g=Fn38006(m,b,l2)
a=m.M
if g==0{h= *_i32(a,uint32(c)+20)
i=h-l3
if uint32(h-b)<uint32(l3){j=b
}else{j=i+1
}
k=j-d
if 0<=k{*_i32(a,uint32(l0)+204)=k
return 0
}
*_i32(a,uint32(l0)+204)=0
return i
}
*_i32(a,uint32(l0)+204)=0
return g
}
func Fn15318(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,k,l,e,c,n,f,o,g,d,p,q,r,h,i,j int32
var s,t,u int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
k= *_i32(a,uint32(l0)+32)
if k!=0{goto c
}
d:if b==0{goto e
}
e= *_i32(a,uint32(b)+12)
if e!=0{goto f
}
g:o= *_i32(a,uint32(b)+44)
g=o
h:d=g
i:if d==0{goto j
}
Fn15401(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
Fn15358(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
h= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(h)+44)=0
i=h
k:j=Fn15361(m,i,l1,l2,l3)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(t)+44)=j
if j!=0{goto a
}
Fn15273(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
a:return
c:l= *_i32(a,uint32(l0)+172)
if l!=1{goto a
}
goto d
e:d=0
goto i
f:c=e
l:n= *_i32(a,uint32(c)+4)
if n==14{g=c
goto h
}
f= *_i32(a,uint32(c)+24)
if f!=0{c=f
goto l
}
goto g
j:p= *_i32(a,uint32(l0)+8)
i=p
goto k
b:return
}
func Fn15475(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,e,c,h,i,j,k,l,n,b,o,d,f int32
if l0==0{goto a
}
g= *_i32(a,uint32(l0))
e=g
c:c= *_i32(a,uint32(e))
h= *_i32(a,uint32(l0))
if c!=h{goto d
}
e:n= *(*int32)(unsafe.Add(a,_consts[108]))
b=m.T0[n].(func(*base.Module,int32)int32)(m,12)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if b==0{goto a
}
d= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(d))
*_i32(a,uint32(f)+4)=b
*_i32(a,uint32(b))=f
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(d))=b
a:return
d:i= *_i32(a,uint32(c)+8)
j= *_i32(a,uint32(l0)+8)
k=m.T0[j].(func(*base.Module,int32,int32)int32)(m,i,l1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k<0{e=c
goto c
}
goto e
b:return
}
func Fn15480(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,c,j,b,k,d,e,f,l int32
g=m.G0
h=m.G4
if g-h<65536{goto a
}
i=m.G0
m.G0=i-32
if l0==0{goto b
}
c= *_i32(a,uint32(l0))
j= *(*int32)(unsafe.Add(a,_consts[108]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,12)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if b!=0{goto d
}
e=0
e:f=e
f:l=m.G0
m.G0=l+32
return f
a:base.Wasm_trap_unreachable()
for{}
b:f=0
goto f
c:return 0
d:d= *_i32(a,uint32(c))
*_i32(a,uint32(d)+4)=b
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(c))=b
e=1
goto e
}
func Fn15500(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,h,i,c,j,k,d,l,n,o,p,q int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l0!=0{goto d
}
e:q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b= *_i32(a,uint32(l0))
if b!=0{goto f
}
g:c= *_i32(a,uint32(l0)+4)
if c!=0{goto h
}
i:d= *_i32(a,uint32(l0)+8)
if d!=0{goto j
}
b:o= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[o].(func(*base.Module,int32))(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto e
f:h= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{goto g
}
a:return
h:j= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[j].(func(*base.Module,int32))(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto i
j:l= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[l].(func(*base.Module,int32))(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn15578(m*base.Module,l0 int32)int32{c:=m.M
var e,g,h,i,a,j,b,k,l,d,f,n int32
e=0
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
if l0==0{goto c
}
a=Fn37997(m,l0)
c=m.M
if a<0{d=e
goto a
}
j= *(*int32)(unsafe.Add(c,_consts[108]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,a+1)
c=m.M
k=m.ExcPending
if k!=0{goto d
}
if b==0{d=e
goto a
}
if a!=0{goto e
}
f:l=0
*(*uint8)(unsafe.Add(c,uint32(a+b)))=uint8(l)
d=b
a:f=d
g:n=m.G0
m.G0=n+32
return f
b:base.Wasm_trap_unreachable()
for{}
c:f=0
goto g
d:return 0
e:base.MemoryCopy(m,b,l0,a)
goto f
}
func Fn15585(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,i,j,f,k,g,e,h int32
if l0==l1{goto a
}
if l2<=0{goto a
}
if l0==0{goto b
}
if l1==0{goto c
}
b=l0
c=l1
d=l2-1
d:i=int32(*_u8(a,uint32(b)))
j=int32(*_u8(a,uint32(i)+uint32(_consts[109])))
f=int32(*_u8(a,uint32(c)))
k=int32(*_u8(a,uint32(f)+uint32(_consts[109])))
g=j-k
if g!=0{h=g
goto e
}
if d==0{goto a
}
e=1
if f!=0{b=b+e
c=c+e
d=d-e
goto d
}
a:h=0
e:return h
b:return-1
c:return 1
}
func Fn15649(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,f,b,d int32
if l0==0{return
}
*_i32(a,uint32(l0)+288)=1
c=l1&256
*_i32(a,uint32(l0)+208)=base.B2i32(int32(uint32(c)>>8)==0)
e= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=e&6889572|l1&74000869
if c!=0{f= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+72)=10349
}else{}
if l1&524288==0{}else{b= *_i32(a,uint32(l0)+296)
if b==0{}else{d=0
if b==d{}else{*_i32(a,uint32(b)+28)=d
}
}
}
*_i32(a,uint32(l0)+364)=0
return
}
func Fn15677(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,b,g,h,i,j,e,k,l,n,o,p,q,r,s int32
var f int32
_,_,_=l,p,r
d= *_i32(a,uint32(l1)+12)
if d!=0{goto c
}
d:return
c:c= *_i32(a,uint32(l0)+8)
b=d
e:g= *_i32(a,uint32(b)+4)
switch g-3{case 0:goto f
default:case 2:goto g
}
b:f= *_i32(a,uint32(b)+24)
if f!=0{b=f
goto e
}
goto d
g:l=Fn15539(m,c,1,9582293)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+8)
p=Fn15573(m,c,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn15539(m,c,1,9360477)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f:h= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(b)+40)
j= *_i32(a,uint32(l0))
if j!=0{goto h
}
e=3
i:Fn15538(m,h,i,-1,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
h:e=1
goto i
a:return
}
func Fn15681(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,b,j,k,c,d,l,n,e,o,p,q,r,f int32
var s int32
_=o
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
if l0==0{goto d
}
b= *_i32(a,uint32(l0)+8)
if b!=0{goto e
}
c= -1
f:d= *_i32(a,uint32(l0))
if d!=0{goto g
}
h:e= *_i32(a,uint32(l0)+8)
if e!=0{goto i
}
b:q= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[q].(func(*base.Module,int32))(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=c
j:s=m.G0
m.G0=s+32
return f
c:base.Wasm_trap_unreachable()
for{}
d:f= -1
goto j
e:j=Fn15551(m,b)
a=m.M
k=m.ExcPending
if k==0{c=j
goto f
}
a:return 0
g:l= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[l].(func(*base.Module,int32))(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto h
i:o=Fn15550(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn15684(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,i,c,j,h,k,l,n,o,d,e,p,q,f,r int32
var s,t,u,v int32
_,_=l,u
if l2!=0{goto d
}
e:if l1==0{goto b
}
g=0
*_i32(a,uint32(l1))=g
if l0==g{goto b
}
b=Fn15549(m,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto f
}
h=0
Fn15685(m,b,l0,h,h)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn15551(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+28)
if o==0{goto g
}
h:u=Fn15550(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:return
d: *_i32(a,uint32(l2))=0
goto e
a:return
f:c=0
Fn15147(m,c,c,c,7,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
g:if l2!=0{goto i
}
j:r= *_i32(a,uint32(b)+16)
s=Fn15072(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1))=s
goto h
i:d= *_i32(a,uint32(b)+16)
e=0
if d==e{f=e
goto c
}
p=int32(*_u8(a,uint32(d)+20))
if p&3!=0{f=e
goto c
}
q= *_i32(a,uint32(d)+8)
f=q
c: *_i32(a,uint32(l2))=f
goto j
}
func Fn15752(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,g,c,e,h,f,i,j,d,k int32
a=0
g=m.G0
c=g-16
m.G0=c
e=1450
*(*int32)(unsafe.Add(b,uint32(l0)+12))=e
h= *(*int32)(unsafe.Add(b,uint32(l0)+4))
f= *(*int32)(unsafe.Add(b,uint32(l0)))
*(*int32)(unsafe.Add(b,uint32(c)))=l1
i=Fn15158(m,a,a,a,a,a,14,e,3,a,l1,f,a,h-f,9740734,c)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if i<0{goto c
}
b:m.G0=c+16
return
a:return
c: *(*int32)(unsafe.Add(b,uint32(l0)+12))=2
d=0
Fn15147(m,d,d,d,14,d)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn15878(m*base.Module,l0 int32){a:=m.M
var d,h,e,i,b,f,j,k,c,g,l,n,o,p int32
if l0!=0{goto d
}
e:return
d:d= *_i32(a,uint32(l0)+32)
if d!=0{goto f
}
g:e= *_i32(a,uint32(l0)+36)
if e!=0{goto h
}
b:b= *_i32(a,uint32(l0)+16)
if b==0{goto c
}
f= *_i32(a,uint32(b))
j= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f==0{goto c
}
c=f
i:g= *_i32(a,uint32(c))
l= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if g!=0{c=g
goto i
}
c:o= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[o].(func(*base.Module,int32))(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto e
f:Fn16058(m,d)
a=m.M
h=m.ExcPending
if h==0{goto g
}
a:return
h:Fn15766(m,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn15909(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var g,b,h,i,c,j,d,k,e,l,f,n,o int32
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=0
Fn15903(m,b+12,l0,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+12)
c=Fn15592(m,i,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+12)=c
d=Fn15592(m,c,9822789)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+12)=d
e=0
Fn15894(m,l0,1,l1,l2,e,d,l4,l5,l6,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f= *_i32(a,uint32(b)+12)
if f!=0{goto c
}
b:m.G0=b+16
return
a:return
c:n= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[n].(func(*base.Module,int32))(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn15926(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,e,f,g,b,h,d,i,j,k,l,n,o,p,q,r int32
var s int32
c=Fn15408(m,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c==0{goto c
}
b=c
d:h= *_i32(a,uint32(l0)+80)
d=Fn15102(m,h,b,-1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d==0{goto e
}
b:r=Fn16017(m,l0,l1,l2,d,l3,l4)
a=m.M
s=m.ExcPending
if s==0{return r
}
a:return 0
c:f=Fn15578(m,9844351)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=f
goto d
e: *_i32(a,uint32(l0)+16)=2
l= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=l+1
n= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(l0)+4)
Fn15147(m,n,o,p,16,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn15989(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var e,f,g,c,d,h,i,b,j,k int32
e=m.G0
f=m.G4
if e-f<65536{goto d
}
g=m.G0
m.G0=g-32
if l0==0{goto a
}
c= *_i32(a,uint32(l0)+8)
if c==0{goto b
}
d= *_i32(a,uint32(c)+116)
if d==0{goto b
}
h= *_i32(a,uint32(l0)+16)
m.T0[d].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32))(m,h,l1,l2,l3,l4,l5,l6,l7,l8)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
b:b= *_i32(a,uint32(l0)+148)
if b==0{goto a
}
Fn15964(m,b,l1,b,l3,l4,l5,l6,b,l8)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
a:k=m.G0
m.G0=k+32
return
d:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn15997(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var q,a,F,r,h,i,s,G,t,d,u,j,k,v,H,w int32
var e,x,l,n,y,I,z,f,A,B,o,p,C,J,D,g int32
var K,L,E,N,c,O,P int32
q=1
a=Fn15408(m,l1)
b=m.M
F=m.ExcPending
if F!=0{goto a
}
r=8879606
if a==r{goto h
}
if a==0{goto i
}
h=a
i=r
j:s=int32(*(*uint8)(unsafe.Add(b,uint32(h))))
G=int32(*(*uint8)(unsafe.Add(b,uint32(i))))
if s!=G{goto k
}
t=1
if s!=0{h=h+t
i=i+t
goto j
}
d=1
c:if d!=0{c=q
goto b
}
u=8905609
if a==u{goto l
}
if a==0{goto m
}
j=a
k=u
n:v=int32(*(*uint8)(unsafe.Add(b,uint32(j))))
H=int32(*(*uint8)(unsafe.Add(b,uint32(k))))
if v!=H{goto o
}
w=1
if v!=0{j=j+w
k=k+w
goto n
}
e=1
d:if e!=0{goto p
}
x=9426750
if a==x{goto q
}
if a==0{goto r
}
l=a
n=x
s:y=int32(*(*uint8)(unsafe.Add(b,uint32(l))))
I=int32(*(*uint8)(unsafe.Add(b,uint32(n))))
if y!=I{goto t
}
z=1
if y!=0{l=l+z
n=n+z
goto s
}
f=1
e:if f!=0{c=q
goto b
}
A=0
B=9436744
if a==B{goto u
}
if a==0{goto v
}
o=a
p=B
w:C=int32(*(*uint8)(unsafe.Add(b,uint32(o))))
J=int32(*(*uint8)(unsafe.Add(b,uint32(p))))
if C!=J{goto x
}
D=1
if C!=0{o=o+D
p=p+D
goto w
}
g=1
f:if g!=0{c=A
goto b
}
K=Fn16054(m,15)
b=m.M
L=m.ExcPending
if L!=0{goto a
}
E=0
Fn15914(m,l0,1714,l1,K,E,a,E)
b=m.M
N=m.ExcPending
if N!=0{goto a
}
c=A
b:if a!=0{goto y
}
g:return c
a:return 0
h:d=1
goto c
i:d=0
goto c
k:d=0
goto c
l:e=1
goto d
m:e=0
goto d
o:e=0
goto d
p:c=0
goto b
q:f=1
goto e
r:f=0
goto e
t:f=0
goto e
u:g=1
goto f
v:g=0
goto f
x:g=0
goto f
y:O= *(*int32)(unsafe.Add(b,_consts[7]))
m.T0[O].(func(*base.Module,int32))(m,a)
b=m.M
P=m.ExcPending
if P!=0{goto a
}
goto g
goto g
}
func Fn16026(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,p,q,r,b,g,h,s,t,u,c,i,j,v,k,w int32
var d,l,x,n,y,e,o,z int32
f=0
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
m.G0=r-32
b= *_i32(a,uint32(l1)+80)
if b==0{e=f
goto a
}
if l0==b{goto d
}
g= *_i32(a,uint32(b)+48)
if g&512!=0{e=f
goto a
}
*_i32(a,uint32(b)+48)=g|512
h=0
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
m.G0=u-32
c= *_i32(a,uint32(b)+80)
if c==0{d=h
goto b
}
if l0==c{goto f
}
i= *_i32(a,uint32(c)+48)
if i&512!=0{d=h
goto b
}
j=512
*_i32(a,uint32(c)+48)=i|j
v=Fn16026(m,l0,c)
a=m.M
k= *_i32(a,uint32(b)+80)
w= *_i32(a,uint32(k)+48)
*_i32(a,uint32(k)+48)=w^j
d=v
b:l=d
g:x=m.G0
m.G0=x+32
n= *_i32(a,uint32(l1)+80)
y= *_i32(a,uint32(n)+48)
*_i32(a,uint32(n)+48)=y^512
e=l
a:o=e
h:z=m.G0
m.G0=z+32
return o
c:base.Wasm_trap_unreachable()
for{}
d:o=l1
goto h
e:base.Wasm_trap_unreachable()
for{}
f:l=b
goto g
}
func Fn16094(m*base.Module,l0 int32)int32{a:=m.M
var c,g,j,k,d,l,e,n,o,f,p,q,r,h,s,i int32
var t,u,b int32
c= -1
if l0==0{b=c
goto a
}
g= *_i32(a,uint32(l0)+4)
if g==0{goto c
}
j= *_i32(a,uint32(g))
k= *_i32(a,uint32(j))
d=k
d:if d==0{b=c
goto a
}
if d==0{goto e
}
l= *_i32(a,uint32(d)+8)
e=l
f:if e==0{b=c
goto a
}
n= *_i32(a,uint32(e)+4)
if 1<uint32(n-9){b=c
goto a
}
o= *_i32(a,uint32(l0))
f=Fn15573(m,o,9358281)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if f<0{b=c
goto a
}
q= *_i32(a,uint32(l0)+16)
if q!=0{goto g
}
i=f
h:t= *_i32(a,uint32(l0)+4)
Fn15479(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=i
a:return b
c:d=0
goto d
e:e=0
goto f
b:return 0
g:r= *_i32(a,uint32(l0))
h=Fn15573(m,r,9843598)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if h<0{b=c
goto a
}
i=f+h
goto h
}
func Fn16095(m*base.Module,l0 int32)int32{a:=m.M
var c,g,j,k,d,l,e,n,o,f,p,q,r,h,s,i int32
var t,u,b int32
c= -1
if l0==0{b=c
goto a
}
g= *_i32(a,uint32(l0)+4)
if g==0{goto c
}
j= *_i32(a,uint32(g))
k= *_i32(a,uint32(j))
d=k
d:if d==0{b=c
goto a
}
if d==0{goto e
}
l= *_i32(a,uint32(d)+8)
e=l
f:if e==0{b=c
goto a
}
n= *_i32(a,uint32(e)+4)
if 1<uint32(n-11){b=c
goto a
}
o= *_i32(a,uint32(l0))
f=Fn15573(m,o,9358281)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if f<0{b=c
goto a
}
q= *_i32(a,uint32(l0)+16)
if q!=0{goto g
}
i=f
h:t= *_i32(a,uint32(l0)+4)
Fn15479(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=i
a:return b
c:d=0
goto d
e:e=0
goto f
b:return 0
g:r= *_i32(a,uint32(l0))
h=Fn15573(m,r,9843598)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if h<0{b=c
goto a
}
i=f+h
goto h
}
func Fn16227(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,c,d,e,h,f int32
g=m.G0
b=g-16
m.G0=b
c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(c)+204)
if uint32(l1)<=uint32(d){goto a
}
b: *_i32(a,uint32(c)+208)=d
*_i32(a,uint32(b))=9074634
Fn16140(m,l0,25,9742251,b)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
f= -1
d:m.G0=b+16
return f
e: *_i32(a,uint32(c)+208)=l1+e
f=0
goto d
a:e= *_i32(a,uint32(c)+208)
if uint32(e)<=uint32(d-l1){goto e
}
goto b
c:return 0
}
func Fn16314(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,c,h,i,j,k,l,n,d,o,p int32
_,_=j,o
b=Fn17197(m,24127388)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
i= *_i32(a,uint32(l0)+292)
j=Fn17198(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+292)=0
l= *_i32(a,uint32(l0)+296)
Fn17985(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+292)=b
d=0
*_i32(a,uint32(l0)+296)=d
o=Fn17205(m,b,9,1,d)
a=m.M
p=m.ExcPending
if p==0{return 1
}
a:return 0
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9133198,30,9117945)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn16899(m,l0,80,524320,c,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
}
func Fn16343(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,b,e,h,i,c,j,k,l,n,o,p,q,r,s int32
var f int32
d=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=d
if l1!=0{goto c
}
f=d
d:m.G0=b+16
return f
c:e= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(e))
i= *_i32(a,uint32(e)+672)
c=Fn18623(m,h,l1,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c==0{goto b
}
k=Fn18611(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k<=0{goto b
}
n=Fn18615(m,c,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if 0<n{goto b
}
p= *_i32(a,uint32(b)+12)
Fn18570(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+12)=0
b:Fn18622(m,c)
a=m.M
r=m.ExcPending
if r==0{s= *_i32(a,uint32(b)+12)
f=s
goto d
}
a:return 0
}
func Fn16346(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,j,d,k,e,l,n,f,o,g,b,p,q,r,s int32
var t,u,h int32
c= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(c)+116)
j=int32(*_u8(a,uint32(i)+40))
if j&8!=0{goto a
}
d= *_i32(a,uint32(c))
if d<772{goto a
}
if d==65536{goto a
}
k= *_i32(a,uint32(l0)+952)
if k==0{goto d
}
e:r=Fn16645(m,l0,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
return base.B2i32(r!=0)
c:return h
a:t=Fn16342(m,l0,l1,l2,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
h=t
goto c
d:e=0
l= *_i32(a,uint32(l0)+4)
n=Fn16340(m,l0)
a=m.M
f=n&255
if uint32(f)<=14{goto f
}
g=e
g:b=0
p=Fn16644(m,l0,g,b,b,b,l0+1016)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{h=e
goto c
}
goto e
f:o= *_i32(a,uint32(l+f<<2)+840)
g=o
goto g
b:return 0
}
func Fn16397(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,e,j,k,l,n,f,g,h,c,o,p,q,r,s int32
var t,u,d int32
b=0
if l0==b{d=b
goto a
}
i= *_i32(a,uint32(l0))
if i!=0{d=b
goto a
}
e=l0+1000
j=Fn16394(m,l0+1008,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *_i32(a,uint32(l0)+1000)
if l!=0{goto d
}
if l0==0{goto c
}
n= *_i32(a,uint32(l0))
if n!=0{goto c
}
f= *_i32(a,uint32(l0)+1000)
if f!=0{c=f
goto e
}
g= *_i32(a,uint32(l0)+4)
if g==0{goto c
}
h= *_i32(a,uint32(g)+8)
if h!=0{c=h
goto e
}
c:c=0
e:if c==0{goto d
}
o=Fn19434(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(e))=o
d:if j==0{d=b
goto a
}
q= *_i32(a,uint32(e))
if q==0{goto f
}
r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l0)+1008)
t=Fn16395(m,r,e,l0+1004,s)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
d=t
a:return d
b:return 0
f:return 1
}
func Fn16413(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,b,n,o int32
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0)+4)
Fn18829(m,c,9131380,87)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+12)
Fn18829(m,e,9131380,88)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+40)
Fn18570(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+52)
Fn18829(m,i,9131380,90)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+20)
Fn18829(m,k,9131380,91)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b= *_i32(a,uint32(l0)+28)
if b!=0{goto d
}
e:Fn19451(m,b,10586)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn18829(m,l0,9131380,93)
a=m.M
o=m.ExcPending
if o==0{goto c
}
a:return
d: *_i32(a,uint32(b)+24)=10585
goto e
}
func Fn16446(m*base.Module,l0 int32)int32{a:=m.M
var g,b,c,h,i,d,j,e,k,l,f,n,o,p int32
if l0!=0{goto b
}
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133944,2118,8413686)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,20,177,d,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
d:e= *_i32(a,uint32(b)+4)
if e==0{goto e
}
o=Fn19830(m,c,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return o
b:g= *_i32(a,uint32(l0)+216)
b= *_i32(a,uint32(g))
c= *_i32(a,uint32(b))
if c!=0{goto d
}
goto c
a:return 0
e:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9133944,2122,8413686)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=0
Fn17930(m,20,190,f,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
}
func Fn16543(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,g,c,h,i,j,d,k,l,n,o int32
if l1==0{goto b
}
c=Fn16638(m,0,l0,l1,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c!=1{goto c
}
l= *_i32(a,uint32(l0)+216)
n=Fn16540(m,l,l1,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return n
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9134436,246,8897589)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b=0
Fn17930(m,20,786690,b,b)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9134436,252,8897589)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
Fn17930(m,20,c,d,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
}
func Fn16704(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,c,h,i,j int32
b= *_i32(a,uint32(l0)+2504)
if b==0{goto b
}
g= *_i32(a,uint32(l0)+2508)
c=g+l1
if uint64(base.I64_extend_i32_u(b)+base.I64_extend_i32_u(l2))<uint64(base.I64_extend_i32_u(c)){goto c
}
*_i32(a,uint32(l0)+2508)=c
return 1
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9125522,504,8807083)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn16699(m,l0,10,164)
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
Fn17929(m,9125522,513,8807083)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn16699(m,l0,10,164)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn16705(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,h,i,j,b,k,l,n,c int32
d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(l0)+12)
if d!=e{goto b
}
i= *_i32(a,uint32(l1)+8)
j= *_i32(a,uint32(l0)+2492)
if j!=0{goto c
}
b=16704
d:if uint32(b)<uint32(i){goto e
}
c=1
f:return c
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9125522,947,8677687)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn16699(m,l0,70,267)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
c:b=17728
goto d
e:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9125522,962,8677687)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn16699(m,l0,22,150)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=0
goto f
}
func Fn16839(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,h,a,c,i,e,f,g int32
d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if d!=0{goto d
}
a:g=0
e:return g
d:h= *(*int32)(unsafe.Add(b,uint32(l0)))
a=h
c=0
f:i=int32(*(*uint16)(unsafe.Add(b,uint32(a))))
if l2!=i{goto b
}
if l1==2{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if l1==e{goto c
}
if e!=2{goto b
}
c:if l3==0{g=a
goto e
}
*(*int32)(unsafe.Add(b,uint32(l3)))=c
return a
b:f=c+1
if d!=f{a=a+36
c=f
goto f
}
goto a
goto a
}
func Fn16850(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,d,e,i,j,k,l,n,o,p,q,b,r,c int32
var s int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
d=1
e= *_i32(a,uint32(l0)+2192)
if e==0{c=d
goto b
}
i= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(l0)+2196)
n=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,j,k,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{c=d
goto b
}
Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9123752,276,8512828)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=b
b:s=m.G0
m.G0=s+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn17046(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var c,d,e,f,g,b,h,i,j,k,l,a,n int32
if l1<0{return-1
}
c=1
if 31<=l2{d=l2
e=c
for{f=e+1
g=int32(uint32(d)>>7)
if g!=0{d=g
e=f
continue
}
break
break
}
b=f
}else{b=c
}
if l0==2{a=b+3
}else{h=b+1
if uint32(l1)<128{a=h
}else{i=h
j=l1
for{k=i+1
l=int32(uint32(j)>>8)
if l!=0{i=k
j=l
continue
}
break
break
}
a=k
}
}
if l1^2147483647<=a{n= -1
}else{n=l1+a
}
return n
}
func Fn17222(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,d,j,b,e,f,g,c int32
if l0==0{goto d
}
b=l0
e:e= *_i32(a,uint32(b)+4)
if e==0{goto a
}
f= *_i32(a,uint32(e))
if l1&255==0{goto f
}
if l1==f{c=b
goto b
}
a:g= *_i32(a,uint32(b)+44)
if g!=0{b=g
goto e
}
c=0
b:return c
d:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
Fn17929(m,9133859,838,8916473)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
d=0
Fn17930(m,32,786690,d,d)
a=m.M
j=m.ExcPending
if j==0{return 0
}
c:return 0
f:if l1&f==0{goto a
}
c=b
goto b
}
func Fn17312(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,d,b,i,j,k,e,f,l,n,o,g,p int32
if l0!=l1{goto a
}
b:return l0
a:c=4
h=int32(*_u8(a,uint32(l1)+16))
if h&c!=0{goto c
}
d=c
d:b= *_i32(a,uint32(l1+d))
i= *_i32(a,uint32(l0)+8)
if b<=i{goto e
}
j=Fn17310(m,l0,b)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
if j==0{return 0
}
e:e= *_i32(a,uint32(l1)+4)
if 0<e{goto g
}
g=e
h: *_i32(a,uint32(l0)+4)=g
p= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=p
goto b
c:d=8
goto d
f:return 0
g:f=b<<2
if f!=0{goto i
}
j:o= *_i32(a,uint32(l1)+4)
g=o
goto h
i:l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l1))
base.MemoryCopy(m,l,n,f)
goto j
}
func Fn17427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var f,a,c,d,e,g,h int32
f=m.G0
a=f-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+28))=0
*(*int64)(unsafe.Add(b,uint32(a)+16))=17179869188
*(*int32)(unsafe.Add(b,uint32(a)+4))=l2
*(*int32)(unsafe.Add(b,uint32(a)))=l1
c=l3<<3
d=16
e=8
*(*int32)(unsafe.Add(b,uint32(a)+12))=int32(uint32((c^base.I32_rotr(c,d))&-16711936)>>(uint(e)%32))^base.I32_rotr(c,e)
*(*int32)(unsafe.Add(b,uint32(a)+24))=a+12
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+d
g=Fn17089(m,a,l0,24146420)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
m.G0=a+32
return g
}
func Fn17539(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,c,i,d,j,k,l,e,n,o,p int32
b=Fn19726(m,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
d=Fn17050(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d==0{goto c
}
o= *_i32(a,uint32(l0))
Fn17052(m,o)
a=m.M
p=m.ExcPending
if p==0{*_i32(a,uint32(l0))=d
return 1
}
a:return 0
b:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9133598,777,9016454)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
Fn17930(m,46,160,c,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9133598,782,9016454)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn17930(m,46,524301,e,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
}
func Fn17585(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,g,E,h,F,q,r,G,s,c,i,H,j,I,t int32
var u,J,v,w,d,k,K,l,L,x,y,N,z,e,n,O int32
var o,P,A,B,Q,C,R,S,D,T,f int32
p=1
b=l0
g=8746113
c:E=int32(*_i8(a,uint32(b)))
h=Fn18778(m,E)
a=m.M
F=int32(*_i8(a,uint32(g)))
q=Fn18778(m,F)
a=m.M
if h!=q{s=q
goto d
}
r=1
G=int32(*_u8(a,uint32(b)))
if G!=0{b=b+r
g=g+r
goto c
}
s=h
d:if h-s==0{f=p
goto a
}
c=l0
i=8879606
e:H=int32(*_i8(a,uint32(c)))
j=Fn18778(m,H)
a=m.M
I=int32(*_i8(a,uint32(i)))
t=Fn18778(m,I)
a=m.M
if j!=t{v=t
goto f
}
u=1
J=int32(*_u8(a,uint32(c)))
if J!=0{c=c+u
i=i+u
goto e
}
v=j
f:if j-v==0{f=p
goto a
}
w=0
d=l0
k=8866974
g:K=int32(*_i8(a,uint32(d)))
l=Fn18778(m,K)
a=m.M
L=int32(*_i8(a,uint32(k)))
x=Fn18778(m,L)
a=m.M
if l!=x{z=x
goto h
}
y=1
N=int32(*_u8(a,uint32(d)))
if N!=0{d=d+y
k=k+y
goto g
}
z=l
h:if l-z==0{f=w
goto a
}
e=l0
n=8905609
i:O=int32(*_i8(a,uint32(e)))
o=Fn18778(m,O)
a=m.M
P=int32(*_i8(a,uint32(n)))
A=Fn18778(m,P)
a=m.M
if o!=A{C=A
goto j
}
B=1
Q=int32(*_u8(a,uint32(e)))
if Q!=0{e=e+B
n=n+B
goto i
}
C=o
j:if o-C==0{f=w
goto a
}
Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
Fn17929(m,9130627,201,8787260)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
D=0
Fn17930(m,14,122,D,D)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
return 0
a: *_i32(a,uint32(l1))=f
return 1
b:return 0
}
func Fn17619(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,b,h,i,j,d,k,l,e,n,o,p,q,f int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=c
h= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+8)=h
i=Fn17106(m,b+12,b+8,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{goto b
}
f=c
c:m.G0=b+16
return f
a:return 0
b:d= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=k
l= *_i32(a,uint32(d))
e=Fn17618(m,l0,b+8,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e!=0{goto d
}
e:p= *_i32(a,uint32(b)+12)
Fn17052(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=e
goto c
d:o= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=o+l2
goto e
}
func Fn17631(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,j,g,h,k,b,c,l,n,d,o,i int32
e=786690
f=163
if l0==0{b=e
c=f
goto b
}
if l1==0{b=e
c=f
goto b
}
j= *_i32(a,uint32(l0))
g= *_i32(a,uint32(j)+12)
if g==0{goto c
}
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if h!=0{i=h
goto d
}
b=106
c=171
b:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9133838,c,9108634)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=0
Fn17930(m,37,b,d,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
i=d
d:return i
c:b=108
c=167
goto b
a:return 0
}
func Fn17676(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,d,j,k,l,n,c,o,e,p,q,f,r,s int32
var t,b,u int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
d=1
j=Fn17777(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j!=0{b=d
goto a
}
l= *_i32(a,uint32(l1)+12)
n= *_i32(a,uint32(l)+4)
if n==0{b=d
goto a
}
c=0
o= *_i32(a,uint32(l0))
e= *_i32(a,uint32(o)+108)
if e==c{b=c
goto a
}
p=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{b=c
goto a
}
f= *_i32(a,uint32(l1)+12)
r= *_i32(a,uint32(l1)+8)
s=Fn17652(m,f,r,f)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=s
a:u=m.G0
m.G0=u+32
return b
c:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn17764(m*base.Module,l0 int32)int32{c:=m.M
var d,e,f,g,h,a,i,j,b,k int32
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
g= *(*int32)(unsafe.Add(c,uint32(l0)))
h= *(*int32)(unsafe.Add(c,uint32(g)+36))
a=m.T0[h].(func(*base.Module,int32)int32)(m,l0)
c=m.M
i=m.ExcPending
if i!=0{return 0
}
if 511<a{b=256
}else{if 383<a{b=192
}else{if 255<a{b=128
}else{if 223<a{b=112
}else{if 159<a{b=80
}else{j=base.I32_div_s(a,int32(2))
b=j
}
}
}
}
}
k=m.G0
m.G0=k+32
return b
}
}
func Fn17789(m*base.Module,l0 int32){a:=m.M
var d,e,b,f,c,g,j,h,k,i,l,n int32
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+24)
e=1
*_i32(a,uint32(l0)+24)=d-e
if e<d{goto b
}
b= *_i32(a,uint32(l0)+16)
if b!=0{goto c
}
d:Fn18829(m,l0,9122186,101)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:return
c:f= *_i32(a,uint32(b))
if f!=0{goto e
}
i=b
f:Fn18829(m,i,9122186,98)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto d
e:c=b+4
g=f
g:Fn17756(m,g)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
h= *_i32(a,uint32(c))
if h!=0{c=c+4
g=h
goto g
}
k= *_i32(a,uint32(l0)+16)
i=k
goto f
a:return
}
func Fn17801(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var h,b,d,i,j,c,k,e,f,l,n,o,g int32
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=l3
if l3!=0{goto b
}
if l6!=0{goto c
}
d=0
d:if d!=0{goto b
}
i=Fn17710(m,l7)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l4))=i
e:g=1
f:m.G0=b+16
return g
b:c=Fn17807(m,l1,l2,l5,l6,l7)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{goto g
}
if l3!=0{goto h
}
f=0
i:l=Fn17707(m,c,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l4))=l
Fn17705(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto e
c:d=l5
goto d
a:return 0
g:e=0
*_i32(a,uint32(l4))=e
g=e
goto f
h:f=b+12
goto i
}
func Fn17969(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,h,d,i,j,b,k,l,n,o,p,g,q,r,s int32
var e int32
c=0
if l1==c{e=c
goto a
}
if l2<=0{e=c
goto a
}
f= *_i32(a,uint32(l0)+40)
if l0==0{goto e
}
h= *_i32(a,uint32(l0)+44)
d=h
f:if f==0{b=c
goto c
}
if d==0{b=c
goto c
}
i=Fn17210(m,d,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
b=i
c:k= *_i32(a,uint32(l0)+20)
if k==0{goto b
}
if b<=0{goto b
}
l=Fn17992(m,f,l1,b)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
if l!=0{goto b
}
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=o& -16
return 0
a:return e
e:d=0
goto f
d:return 0
b:if d==0{e=b
goto a
}
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=p& -16
g= *_i32(a,uint32(l0)+44)
q= *_i32(a,uint32(g)+32)
*_i32(a,uint32(l0)+32)=q
r= *_i32(a,uint32(l0)+28)
s= *_i32(a,uint32(g)+28)
*_i32(a,uint32(l0)+28)=r|s&15
e=b
goto a
}
func Fn18022(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,ab,o,h,s,t,ac,G,H,I,f,p,ad,ae,J,u int32
var e,i,v,w,K,L,N,O,af,ag,q,ah,ai,x,y,aj int32
var ak,al,P,j,k,Q,R,S,am,b,l,g,T,U,an,ao int32
var z,ap,A,B,aq,ar,as,V,W,X,Y,at,au,av,r,aw int32
var C,D,ax,ay,az,Z,c,d,aA,aB,aC,E,aa,F int32
n=0
ab=m.G0
o=ab-16
m.G0=o
*_i32(a,uint32(o)+12)=n
h= *_i32(a,uint32(l0))
if h==n{F=n
}else{s=l0+4
t=0
if l0==t{f=24173120
p=24172864
}else{ac= *_i32(a,uint32(l0)+88)
G=ac&2
if G!=0{H=24172608
}else{H=24173120
}
if G!=0{I=24172352
}else{I=24172864
}
f=H
p=I
}
ad= *_i32(a,uint32(o+12))
ae=base.I32_div_s(ad,int32(4))
J=3
u=ae*J
if h<J{b=l1
l=0
g=t
T=2
}else{e=l1
i=0
v=t
for{w=s+i
K=int32(*_u8(a,uint32(w+1)))
L=2
N=int32(*_u8(a,uint32(w+L)))
O=int32(*_u8(a,uint32(w)))
af=int32(*_u8(a,uint32(p+O)))
*_u8(a,uint32(e))=uint8(af)
ag=int32(*_u8(a,uint32(f+N)))
*_u8(a,uint32(e)+3)=uint8(ag)
q=4
ah=int32(*_u8(a,uint32(f+O<<(uint(q)%32)&48+int32(uint32(K)>>(uint(q)%32)))))
*_u8(a,uint32(e)+1)=uint8(ah)
ai=int32(*_u8(a,uint32(f+K<<(uint(L)%32)&60+int32(uint32(N)>>6))))
*_u8(a,uint32(e)+2)=uint8(ai)
x=v+q
y=e+q
if l0==0{j=y
k=x
}else{aj=base.I32_rem_s(i+(u+3),int32(48))
if aj!=0{j=y
k=x
}else{ak=int32(*_u8(a,uint32(l0)+88))
if ak&1!=0{j=y
k=x
}else{al=10
*_u8(a,uint32(e)+4)=uint8(al)
P=5
j=e+P
k=v+P
}
}
}
Q=i+3
if i+5<h{e=j
i=Q
v=k
continue
}
break
break
}
R=3
S=h-R
am=base.I32_rem_u_s(S,R)
b=j
l=Q
g=k
T=S-am+5
}
switch l^ -1+h{case 0:U=int32(*_u8(a,uint32(s+l)))
an=15677
*_u16(a,uint32(b)+2)=uint16(an)
ao=int32(*_u8(a,uint32(U+p)))
*_u8(a,uint32(b))=uint8(ao)
z=4
ap=int32(*_u8(a,uint32(f+U<<(uint(z)%32)&48)))
*_u8(a,uint32(b)+1)=uint8(ap)
A=g+z
B=b+z
if l0==0{c=A
d=B
}else{aq=base.I32_rem_s(l+u+1,int32(48))
if aq!=0{c=A
d=B
}else{ar=int32(*_u8(a,uint32(l0)+88))
if ar&1!=0{c=A
d=B
}else{as=10
*_u8(a,uint32(b)+4)=uint8(as)
V=5
c=g+V
d=b+V
}
}
}
case 1:W=s+l
X=int32(*_u8(a,uint32(W)+1))
Y=int32(*_u8(a,uint32(W)))
at=61
*_u8(a,uint32(b)+3)=uint8(at)
au=int32(*_u8(a,uint32(Y+p)))
*_u8(a,uint32(b))=uint8(au)
av=int32(*_u8(a,uint32(f+X<<2&60)))
*_u8(a,uint32(b)+2)=uint8(av)
r=4
aw=int32(*_u8(a,uint32(f+Y<<(uint(r)%32)&48+int32(uint32(X)>>(uint(r)%32)))))
*_u8(a,uint32(b)+1)=uint8(aw)
C=g+r
D=b+r
if l0==0{c=C
d=D
}else{ax=base.I32_rem_s(T+u,int32(48))
if ax!=0{c=C
d=D
}else{ay=int32(*_u8(a,uint32(l0)+88))
if ay&1!=0{c=C
d=D
}else{az=10
*_u8(a,uint32(b)+4)=uint8(az)
Z=5
c=g+Z
d=b+Z
}
}
}
default:c=g
d=b
}
aA=0
*_u8(a,uint32(d))=uint8(aA)
if c==0{F=n
}else{aB=int32(*_u8(a,uint32(l0)+88))
if aB&1!=0{E=c
}else{aC=10
*_u8(a,uint32(l1+c))=uint8(aC)
E=c+1
}
aa=0
*_u8(a,uint32(E+l1))=uint8(aa)
*_i32(a,uint32(l0))=aa
F=E
}
}
*_i32(a,uint32(l2))=F
m.G0=o+16
return
}
func Fn18116(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,i,b,c,j,f,d,g,k,l,n int32
var h,o,p int64
e=0
i=m.G0
b=i-96
m.G0=b
c=b+32
if l1==e{f=e
}else{j=Fn37997(m,l1)
a=m.M
f=j
}
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=f
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=4
*_i32(a,uint32(c))=8667458
d=b+12
g=0
*_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=g
*_i32(a,uint32(d)+8)=g
*_i32(a,uint32(d)+4)=4
*_i32(a,uint32(d))=8594220
*_i32(a,uint32(b)+88)=0
h=0
*_i64(a,uint32(b)+80)=h
*_i64(a,uint32(b)+72)=h
o= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=o
p= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=p
k= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=k
l=Fn18109(m,l0,b+32)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
m.G0=b+96
return l
}
func Fn18121(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,d,b,j,k,l,n,o,p,e,q,r,f,g,h int32
c= *_i32(a,uint32(l1)+12)
if c==0{goto b
}
h=c
c:return h
b:if l0==0{goto d
}
i= *_i32(a,uint32(l0))
d=i
e:b= *_i32(a,uint32(l1))
j= *_i32(a,uint32(b)+48)
k= *_i32(a,uint32(j)+20)
l=Fn18107(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if k!=l{goto f
}
f=b+52
g:g= *_i32(a,uint32(f))
*_i32(a,uint32(l1)+12)=g
h=g
goto c
d:d=0
goto e
a:return 0
f: *_i32(a,uint32(l1)+8)=l0
o= *_i32(a,uint32(b)+48)
p= *_i32(a,uint32(b)+52)
e= *_i32(a,uint32(l1)+4)
q=Fn18445(m,o,p,e<<1&2|e,11373,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{f=l1+16
goto g
}
return 0
}
func Fn18127(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,c,i,j,k,l,n,d,b,o int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l0==0{goto d
}
h= *_i32(a,uint32(l0))
switch h-1{case 0:goto e
case 1:goto f
default:d=0
}
g:b=d
a:o=m.G0
m.G0=o+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:b=1
goto a
f:k= *_i32(a,uint32(l0)+8)
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
d=l
goto g
e:c= *_i32(a,uint32(l0)+8)
if c==0{goto h
}
i= *_i32(a,uint32(l0)+4)
m.T0[c].(func(*base.Module,int32,int32,int32))(m,l1,l2,i)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
b=1
goto a
h:b=1
goto a
b:return 0
}
func Fn18139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,g,h,c,i,j,d,k,l,n,o,p,q,r int32
var s,t int32
var u,v int64
b=Fn17308(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto c
}
f=int32(*_u8(a,uint32(l1)+76))
if f&1==0{d=0
goto b
}
g= *_i32(a,uint32(l1)+104)
h= *_i32(a,uint32(l1)+8)
c=Fn17376(m,l1+80,g,h,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c!=0{d=c
goto b
}
Fn17305(m,b)
a=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
c:return 0
b:u= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=u
v= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=v
k= *_i32(a,uint32(l2)+16)
l= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=k&-4|(l&1|4)|2
n= *_i32(a,uint32(l1)+16)
o= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(l1)+100)
q= *_i32(a,uint32(p)+12)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l1,l3,n,b,o,l0,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17305(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return base.B2i32(r!=0)
}
func Fn18285(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,c,e,f,g,h,i,j,k,l,n,o,b int32
switch l1-3{case 0:goto c
default:b= -2
case 6:goto d
case 7:goto e
}
b:return b
e:k=Fn18493(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn17746(m,k,4,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=n
goto b
d:c=0
e= *_i32(a,uint32(l0))
if e==c{b=c
goto b
}
f= *_i32(a,uint32(l0)+48)
if f!=0{b=c
goto b
}
g=Fn18493(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn17747(m,g,l3,l2,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
c:d= *_i32(a,uint32(l0))
if d!=1172{*_i32(a,uint32(l3))=672
return 1
}
*_i32(a,uint32(l3))=1143
return 2
a:return 0
}
func Fn18319(m*base.Module,l0 int32)int64{b:=m.M
var g,e,P,Q,R,S,T int32
var i,az,aA,U,aB,aC,aD,j,c,V,a,W,k,X,f,Y int64
var d,Z,aa,l,n,ab,ac,ad,o,p,ae,af,ag,q,r,ah int64
var ai,aj,s,ak,t,al,am,an,u,v,ao,ap,aq,w,x,ar int64
var as,y,z,A,h,B,at,C,D,au,E,F,av,G,H,aw int64
var I,J,ax,K,L,ay,N,O,aE int64
g=m.G0
e=g+ -64
m.G0=e
i= *(*int64)(unsafe.Add(b,uint32(l0)+56))
*(*int64)(unsafe.Add(b,uint32(e)+56))=i
az= *(*int64)(unsafe.Add(b,uint32(l0)+48))
*(*int64)(unsafe.Add(b,uint32(e)+48))=az
aA= *(*int64)(unsafe.Add(b,uint32(l0)+40))
*(*int64)(unsafe.Add(b,uint32(e)+40))=aA
U= *(*int64)(unsafe.Add(b,uint32(l0)+32))
*(*int64)(unsafe.Add(b,uint32(e)+32))=U
aB= *(*int64)(unsafe.Add(b,uint32(l0)+24))
*(*int64)(unsafe.Add(b,uint32(e)+24))=aB
aC= *(*int64)(unsafe.Add(b,uint32(l0)+16))
*(*int64)(unsafe.Add(b,uint32(e)+16))=aC
aD= *(*int64)(unsafe.Add(b,uint32(l0)+8))
*(*int64)(unsafe.Add(b,uint32(e)+8))=aD
j= *(*int64)(unsafe.Add(b,uint32(l0)))
*(*int64)(unsafe.Add(b,uint32(e)))=j
c=56
V=int64(uint64(i)>>(uint(c)%64))
a=72057594037927935
W=V+j&a
k=W-a
X=k&a
f=1
Y=base.I64_extend_i32_u(base.B2i32(uint64(k)<uint64(W)))-f
d=8
Z=Y<<(uint(d)%64)|int64(uint64(k)>>(uint(c)%64))
P=g+ -56
aa= *(*int64)(unsafe.Add(b,uint32(P)))
l=Z+(aa&a+int64(uint64(j)>>(uint(c)%64)))
n=l-a
ab=Y+base.I64_extend_i32_u(base.B2i32(uint64(l)<uint64(Z)))+base.I64_extend_i32_u(base.B2i32(uint64(n)<uint64(l)))-f
ac=ab<<(uint(d)%64)|int64(uint64(n)>>(uint(c)%64))
Q=g+ -48
ad= *(*int64)(unsafe.Add(b,uint32(Q)))
o=ac+(int64(uint64(aa)>>(uint(c)%64))+ad&a)
p=o-a
ae=ab>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(o)<uint64(ac)))+base.I64_extend_i32_u(base.B2i32(uint64(p)<uint64(o)))-f
af=ae<<(uint(d)%64)|int64(uint64(p)>>(uint(c)%64))
R=g+ -40
ag= *(*int64)(unsafe.Add(b,uint32(R)))
q=af+(ag&a+int64(uint64(ad)>>(uint(c)%64)))
r=q-a
ah=ae>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(q)<uint64(af)))+base.I64_extend_i32_u(base.B2i32(uint64(r)<uint64(q)))-f
ai=ah<<(uint(d)%64)|int64(uint64(r)>>(uint(c)%64))
aj=U+V
s=ai+(int64(uint64(ag)>>(uint(c)%64))+aj&a)
ak=72057594037927934
t=s-ak
al=ah>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(s)<uint64(ai)))+base.I64_extend_i32_u(base.B2i32(uint64(t)<uint64(s)))-f
am=al<<(uint(d)%64)|int64(uint64(t)>>(uint(c)%64))
S=g+ -24
an= *(*int64)(unsafe.Add(b,uint32(S)))
u=am+(int64(uint64(aj)>>(uint(c)%64))+an&a)
v=u-a
ao=al>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(u)<uint64(am)))+base.I64_extend_i32_u(base.B2i32(uint64(v)<uint64(u)))-f
ap=ao<<(uint(d)%64)|int64(uint64(v)>>(uint(c)%64))
T=g+ -16
aq= *(*int64)(unsafe.Add(b,uint32(T)))
w=ap+(aq&a+int64(uint64(an)>>(uint(c)%64)))
x=w-a
ar=ao>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(w)<uint64(ap)))+base.I64_extend_i32_u(base.B2i32(uint64(x)<uint64(w)))-f
as=ar<<(uint(d)%64)|int64(uint64(x)>>(uint(c)%64))
y=as+(i&a+int64(uint64(aq)>>(uint(c)%64)))
z=y-a
A=(ar>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(y)<uint64(as)))+base.I64_extend_i32_u(base.B2i32(uint64(z)<uint64(y))))<<(uint(d)%64)|int64(uint64(z)>>(uint(c)%64))-256
h=A&a
B=X+h
*(*int64)(unsafe.Add(b,uint32(e)))=B&a
at=base.I64_extend_i32_u(base.B2i32(uint64(B)<uint64(X)))<<(uint(d)%64)|int64(uint64(B)>>(uint(c)%64))
C=at+n&a
D=C+h
*(*int64)(unsafe.Add(b,uint32(P)))=D&a
au=(base.I64_extend_i32_u(base.B2i32(uint64(C)<uint64(at)))+base.I64_extend_i32_u(base.B2i32(uint64(D)<uint64(C))))<<(uint(d)%64)|int64(uint64(D)>>(uint(c)%64))
E=au+p&a
F=E+h
*(*int64)(unsafe.Add(b,uint32(Q)))=F&a
av=(base.I64_extend_i32_u(base.B2i32(uint64(E)<uint64(au)))+base.I64_extend_i32_u(base.B2i32(uint64(F)<uint64(E))))<<(uint(d)%64)|int64(uint64(F)>>(uint(c)%64))
G=av+r&a
H=G+h
*(*int64)(unsafe.Add(b,uint32(R)))=H&a
aw=(base.I64_extend_i32_u(base.B2i32(uint64(G)<uint64(av)))+base.I64_extend_i32_u(base.B2i32(uint64(H)<uint64(G))))<<(uint(d)%64)|int64(uint64(H)>>(uint(c)%64))
I=aw+t&a
J=I+A&ak
*(*int64)(unsafe.Add(b,uint32(e)+32))=J&a
ax=(base.I64_extend_i32_u(base.B2i32(uint64(I)<uint64(aw)))+base.I64_extend_i32_u(base.B2i32(uint64(J)<uint64(I))))<<(uint(d)%64)|int64(uint64(J)>>(uint(c)%64))
K=ax+v&a
L=K+h
*(*int64)(unsafe.Add(b,uint32(S)))=L&a
ay=(base.I64_extend_i32_u(base.B2i32(uint64(K)<uint64(ax)))+base.I64_extend_i32_u(base.B2i32(uint64(L)<uint64(K))))<<(uint(d)%64)|int64(uint64(L)>>(uint(c)%64))
N=ay+x&a
O=N+h
*(*int64)(unsafe.Add(b,uint32(T)))=O&a
*(*int64)(unsafe.Add(b,uint32(e)+56))=((base.I64_extend_i32_u(base.B2i32(uint64(N)<uint64(ay)))+base.I64_extend_i32_u(base.B2i32(uint64(O)<uint64(N))))<<(uint(d)%64)|int64(uint64(O)>>(uint(c)%64))+z+A)&a
aE= *(*int64)(unsafe.Add(b,uint32(e)))
m.G0=e- -64
return 0-aE&1
}
func Fn18424(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,n,e,c,f,d,o,p,q,b,r,k,g,s,t int32
var u,v,l,h int32
i=0
j= *_i32(a,uint32(l0)+60)
if j==i{goto e
}
n= *_i32(a,uint32(j))
e=n
f:if 0<e{goto g
}
b:h=0
c:return h
e:e= -1
goto f
g:c=i
h:f= *_i32(a,uint32(l0)+60)
d=0
if f==d{b=d
goto a
}
if c<0{b=d
goto a
}
o= *_i32(a,uint32(f))
if o<=c{b=d
goto a
}
p= *_i32(a,uint32(f)+4)
q= *_i32(a,uint32(p+c<<2))
b=q
a:r= *_i32(a,uint32(b)+8)
k=135
if r&k!=k{goto d
}
g= *_i32(a,uint32(b))
if l1==g{h=b
goto c
}
s= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(g)+4)
if s!=t{goto d
}
u= *_i32(a,uint32(l1)+20)
v= *_i32(a,uint32(g)+20)
if u==v{h=b
goto c
}
d:l=c+1
if e!=l{c=l
goto h
}
goto b
goto b
}
func Fn18622(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
if l0!=0{goto b
}
c:return
b:Fn18624(m,l0)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+32)
Fn18829(m,c,9134002,1237)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+28)
Fn18829(m,e,9134002,1238)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i64(a,uint32(l0)+28)=0
g= *_i32(a,uint32(l0)+16)
Fn18433(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+8)
Fn18829(m,i,9134002,247)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+64)
Fn18570(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+68)
Fn18570(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+76)
Fn17307(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn18829(m,l0,9134002,251)
a=m.M
r=m.ExcPending
if r==0{goto c
}
a:return
}
func Fn18668(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,i,j,k,l,n,c int32
var b int64
d= *_i32(a,uint32(l0))
Fn17307(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+4)
Fn17307(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+8)
Fn17307(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+12)
Fn17307(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+16)
Fn18829(m,l,9123177,41)
a=m.M
n=m.ExcPending
if n==0{b=0
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+48)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
*_i32(a,uint32(l0)+40)=3
c= -1
*_i32(a,uint32(l0)+32)=c
*_i32(a,uint32(l0)+24)=c
return
}
a:return
}
func Fn18691(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,c int32
d=m.G0
b=d-80
m.G0=b
e= *_i32(a,uint32(l0))
if e==0{goto a
}
f= *_i32(a,uint32(l0)+4)
g=Fn17994(m,f,b,b+76)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g==0{goto a
}
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l0)+12)
k=Fn17999(m,i,j)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k==0{goto a
}
n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(b)+76)
p=Fn17992(m,n,b,o)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{goto a
}
r= *_i32(a,uint32(l0)+4)
s=Fn17994(m,r,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s!=0{c=1
goto c
}
a:c=0
c:m.G0=b+80
return c
b:return 0
}
func Fn18841(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{g:=m.M
var d,h,a,k,i,j,e,b,c,l,n,f int32
d=0
if l0==d{f=d
goto a
}
if l1==0{e=l0
goto b
}
h=l1
a=l0
c:k=int32(*(*uint8)(unsafe.Add(g,uint32(a))))
if k==0{e=a
goto b
}
i=1
j=h-i
if j!=0{h=j
a=a+i
goto c
}
e=l1+l0
b:b=e-l0
c=Fn18826(m,b+1,l2,l3)
g=m.M
l=m.ExcPending
if l!=0{goto d
}
if c==0{f=d
goto a
}
if b!=0{goto e
}
f:n=0
*(*uint8)(unsafe.Add(g,uint32(c+b)))=uint8(n)
f=c
a:return f
d:return 0
e:base.MemoryCopy(m,c,l0,b)
goto f
}
func Fn18936(m*base.Module,l0 int32){a:=m.M
var b,c,e,f,g,h,i,d,j,k int32
if l0!=0{goto c
}
d:return
c:b=l0-16
e:c=b+20
e= *_i32(a,uint32(b+16))
if e!=0{b=c
goto e
}
f= *_i32(a,uint32(c))
if f==127{goto f
}
g:d= *_i32(a,uint32(b+32))
if uint32(d-1)<=4294967293{goto h
}
a:Fn18829(m,l0,9124641,257)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto d
f:g= *_i32(a,uint32(b+24))
h= *_i32(a,uint32(b+28))
Fn18836(m,g,h,9124641,254)
a=m.M
i=m.ExcPending
if i==0{goto g
}
b:return
h:Fn18832(m,l0,d)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
goto a
}
func Fn19100(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,c,g,h,i,j,k,l,d,n,o,p,q int32
b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
h= *_i32(a,uint32(b))
i=Fn19065(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=365{goto c
}
o= *_i32(a,uint32(b)+4)
p=Fn17061(m,o,24337348)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return p
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9127908,120,9113688)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,39,108,c,c)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9127908,124,9113688)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,39,104,d,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
}
func Fn19279(m*base.Module,l0 int32,l1 int32)int32{var a,g,d,h,e,i,j,k,f,l,n,c,o,p,q,r int32
var b int32
a=Fn18732(m,l0)
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
d=Fn19019(m,1,a)
h=m.ExcPending
if h!=0{goto a
}
if d!=0{b=d
goto b
}
e=Fn19275(m,l0,l1)
i=m.ExcPending
if i!=0{goto a
}
if e==0{goto c
}
j=Fn19019(m,2,a)
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto e
}
d:c=Fn19281(m,a,e,65536,420)
o=m.ExcPending
if o!=0{goto a
}
p=Fn19022(m,1,a,c)
q=m.ExcPending
if q!=0{goto a
}
if p!=0{b=c
goto b
}
Fn19264(m,c)
r=m.ExcPending
if r!=0{goto a
}
c:b=0
b:return b
a:return 0
e:f=0
l=Fn18825(m,f,a,11858)
n=m.ExcPending
if n!=0{goto a
}
if l==0{b=f
goto b
}
goto d
goto d
}
func Fn19283(m*base.Module,l0 int32,l1 int32)int32{var a,g,d,h,e,i,j,k,f,l,n,c,o,p,q,r int32
var b int32
a=Fn18732(m,l0)
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
d=Fn19019(m,2,a)
h=m.ExcPending
if h!=0{goto a
}
if d!=0{b=d
goto b
}
e=Fn19275(m,l0,l1)
i=m.ExcPending
if i!=0{goto a
}
if e==0{goto c
}
j=Fn19019(m,1,a)
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto e
}
d:c=Fn19281(m,a,e,65536,420)
o=m.ExcPending
if o!=0{goto a
}
p=Fn19022(m,2,a,c)
q=m.ExcPending
if q!=0{goto a
}
if p!=0{b=c
goto b
}
Fn19264(m,c)
r=m.ExcPending
if r!=0{goto a
}
c:b=0
b:return b
a:return 0
e:f=0
l=Fn18825(m,f,a,11858)
n=m.ExcPending
if n!=0{goto a
}
if l==0{b=f
goto b
}
goto d
goto d
}
func Fn19306(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,c,g,h,i,j,k,d,l,n,o,p,q,e int32
b=Fn17099(m,24342612)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
if l2!=20{goto c
}
d:j=Fn17147(m,b,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
if l1!=0{goto e
}
d=l0
f:l=Fn17150(m,b+4,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
o=Fn17147(m,b+16,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{e=b
goto g
}
b:Fn19337(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
g:return e
a:return 0
c:c=Fn17054(m,2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+8)=c
if c==0{goto b
}
h=Fn17000(m,c,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
goto d
e:d=l1
goto f
}
func Fn19372(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,f,g,h,i,j,k,l,e,n,c int32
b=0
d= *_i32(a,uint32(l0)+16)
if l1|d==b{c=b
goto a
}
f= *_i32(a,uint32(l0)+20)
if l2|f==0{c=b
goto a
}
if l1!=0{goto d
}
e:if l2!=0{goto f
}
g:if l3!=0{goto h
}
b:e=1
n= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=n+e
c=e
a:return c
d:Fn17307(m,d)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(l0)+16)=l1
goto e
}
c:return 0
f:h= *_i32(a,uint32(l0)+20)
Fn17307(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
*_i32(a,uint32(l0)+20)=l2
goto g
h:j= *_i32(a,uint32(l0)+24)
Fn17305(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
*_i32(a,uint32(l0)+24)=l3
l= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(l3)+16)=l|4
goto b
goto b
}
func Fn19422(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
switch l0-672{case 0:goto b
case 1:goto c
case 2:goto d
case 3:goto e
default:}
switch l0-1094{case 0:goto f
case 1:goto g
default:}
if l0==64{a=24343680
goto a
}
b=0
h:return b
a:c= *(*int32)(unsafe.Add(d,uint32(a)+4))
b=c
goto h
g:a=24343728
goto a
f:a=24343720
goto a
d:a=24343712
goto a
c:a=24343704
goto a
b:a=24343696
goto a
e:a=24343688
goto a
}
func Fn19449(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,l,f,g,h,i,j,k,n,d int32
b=0
if l0==b{d=b
}else{e= *_i32(a,uint32(l0))
if e==0{d=b
}else{c= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(c))
f=1
g=e-f
if g!=0{h=g<<2
if h!=0{base.MemoryCopy(m,c,c+4,h)
}else{}
i= *_i32(a,uint32(l0))
j=base.B2i32(i<3)
k=i-1
}else{j=f
k=b
}
*_i32(a,uint32(l0))=k
n= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=j|base.B2i32(n!=0)
d=l
}
}
return d
}
func Fn19462(m*base.Module,l0 int32)int32{a:=m.M
var b,f,d,e,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,c int32
b= *_i32(a,uint32(l0)+36)
if b==0{goto a
}
if b==0{goto e
}
f= *_i32(a,uint32(b))
d=f
f:e= *_i32(a,uint32(l0)+36)
if d==0{goto g
}
if e!=0{c=0
goto b
}
a:h= *_i32(a,uint32(l0)+4)
if h!=0{goto h
}
c:p= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+28)
s=m.T0[r].(func(*base.Module,int32)int32)(m,p)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
c=s
b:return base.B2i32(c!=0)
e:d= -1
goto f
g:Fn19439(m,e)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(l0)+36)=0
goto a
}
d:return 0
h:i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+84)
l=m.T0[k].(func(*base.Module,int32)int32)(m,i)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
o= *_i32(a,uint32(l0)+4)
if o!=0{c=l
goto b
}
goto c
goto c
}
func Fn19489(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,g,h,c,i,j,d,k,e,l,f int32
b=Fn19490(m,l1,1,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{goto c
}
h= *_i32(a,uint32(l0)+4)
if h!=0{goto b
}
c=Fn19435(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c!=0{goto d
}
e: *_i32(a,uint32(l0)+4)=c
if c!=0{goto b
}
e= -1
f:Fn19487(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=e
g:return f
a:return 0
c:return-1
b: *_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=l5
*_i32(a,uint32(b)+20)=l4
j= *_i32(a,uint32(l0)+4)
d=Fn19448(m,j,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if 0<d{f=d
goto g
}
e=d-1
goto f
d: *_i32(a,uint32(c)+24)=11942
goto e
}
func Fn19491(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var b,g,h,c,i,j,d,k,e,l,f int32
b=Fn19490(m,l1,2,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{goto c
}
h= *_i32(a,uint32(l0)+4)
if h!=0{goto b
}
c=Fn19435(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c!=0{goto d
}
e: *_i32(a,uint32(l0)+4)=c
if c!=0{goto b
}
e= -1
f:Fn19487(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=e
g:return f
a:return 0
c:return-1
b: *_i32(a,uint32(b)+28)=l6
*_i32(a,uint32(b)+24)=l5
*_i32(a,uint32(b)+20)=l4
j= *_i32(a,uint32(l0)+4)
d=Fn19448(m,j,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if 0<d{f=d
goto g
}
e=d-1
goto f
d: *_i32(a,uint32(c)+24)=11942
goto e
}
func Fn19503(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,c,d,l,e,t,f,n,g,h,u,o,v,p,b,i int32
var q,r,w,x,y,z,s,A,B,C,j int32
if l1!=2{j=0
goto c
}
k= *_i32(a,uint32(l0)+12)
if l3==3{goto d
}
B=Fn19504(m,k,l2,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=B
c:return j
d:c=9229000
d=0
Fn37763(m)
a=m.M
l=Fn37989(m,c,61)
a=m.M
if c==l{goto e
}
e=l-c
t=int32(*_u8(a,uint32(e)+uint32(_consts[110])))
if t!=0{b=d
goto b
}
f= *(*int32)(unsafe.Add(a,_consts[111]))
if f==0{b=d
goto b
}
n= *_i32(a,uint32(f))
if n==0{b=d
goto b
}
g=n
h=f+4
f:u=Fn38000(m,c,g,e)
a=m.M
if u==0{goto g
}
h:p= *_i32(a,uint32(h))
if p!=0{g=p
h=h+4
goto f
}
b=d
b:i=b
i:if i==0{goto j
}
q=i
k:r=1
w=Fn19504(m,k,q,r)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{j=r
goto c
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9124096,99,8785628)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
s=0
Fn17930(m,11,103,s,s)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
e:i=0
goto i
l:b=o+1
goto b
g:o=g+e
v=int32(*_u8(a,uint32(o)))
if v==61{goto l
}
goto h
j:q=8533930
goto k
a:return 0
}
func Fn19531(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,c,d,j,k,e,l,n,o,f,p int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
b= *_i32(a,uint32(l0)+24)
if b==0{goto b
}
c= *_i32(a,uint32(l0)+20)
if c==0{goto b
}
d= *_i32(a,uint32(c)+4)
if d!=0{goto d
}
b:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9130474,483,8722630)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn17930(m,34,148,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=0
e:p=m.G0
m.G0=p+32
return f
c:base.Wasm_trap_unreachable()
for{}
d:n=m.T0[d].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
o=m.ExcPending
if o==0{f=n
goto e
}
a:return 0
}
func Fn19560(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var e,f,b,g,a,h,i,j,c,k,l,n,o,p,d int32
if l2==0{goto b
}
a=Fn17054(m,22)
h=m.ExcPending
if h!=0{goto a
}
if a==0{goto c
}
l=Fn37997(m,l2)
n=Fn17049(m,a,l2,l)
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto d
}
Fn17052(m,a)
p=m.ExcPending
if p!=0{goto a
}
d=0
e:return d
b:Fn17928(m)
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9134846,48,9280791)
f=m.ExcPending
if f!=0{goto a
}
b=0
Fn17930(m,34,107,b,b)
g=m.ExcPending
if g==0{return 0
}
a:return 0
c:Fn17928(m)
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9134846,52,9280791)
j=m.ExcPending
if j!=0{goto a
}
c=0
Fn17930(m,34,524301,c,c)
k=m.ExcPending
if k!=0{goto a
}
return 0
d:d=a
goto e
}
func Fn19717(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,b,h,i,j,k,l,n,o,p,q,r,s,t,u int32
var e,f,c int32
d=0
g=m.G0
b=g-16
m.G0=b
if l0==d{goto c
}
h= *_i32(a,uint32(l1)+20)
i=Fn19065(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn19074(m,i,0,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto d
}
n= *_i32(a,uint32(b)+12)
o=Fn19057(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn18588(m,l0,o)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{c=d
goto b
}
s=Fn18588(m,l0,9328761)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+12)
if u!=912{goto e
}
e=0
f:if s!=0{goto g
}
f=77
h:c=f
b:m.G0=b+16
return c
c:c=24
goto b
a:return 0
d:c=76
goto b
e:e=77
goto f
g:f=e
goto h
}
func Fn19733(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var a,f,g,b,h,c,i,d int32
_=h
if l2==0{goto c
}
a= *(*int32)(unsafe.Add(e,uint32(l1)+132))
f=a&2
if f!=0{goto d
}
e:if a&1!=0{goto f
}
b=8256
h=base.B2i32(a&b==b)
if a&b==b{goto g
}
c=4
h:if a&b==b{d=c
goto a
}
if f!=0{d=c
goto a
}
if a&8==0{goto b
}
i=int32(*(*uint8)(unsafe.Add(e,uint32(l1)+144)))
if i&7==0{goto b
}
return 5
c:return 1
a:return d
b:d=0
goto a
d:g=int32(*(*uint8)(unsafe.Add(e,uint32(l1)+136)))
if g&4==0{goto b
}
goto e
f:return int32(uint32(a)>>4)&1
g:c=3
goto h
}
func Fn19753(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,c,b,h,i,j,d,k,f,l,n,o,e int32
g=m.G0
c=g-16
m.G0=c
b=Fn17054(m,4)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto c
}
f=Fn18849(m,l2,c+12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+8)=f
if f==0{goto d
}
o= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b))=o
e=b
b:m.G0=c+16
return e
a:return 0
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9132669,40,9279310)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
Fn17930(m,34,524301,d,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=d
goto b
d:Fn17052(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
goto b
}
func Fn19778(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,f,g,e,h,b,i,c,j,k int32
if l1!=0{goto b
}
c:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9134697,36,9280751)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
e=0
Fn17930(m,34,786690,e,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
d:b=Fn18826(m,d+1,9134697,39)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto e
}
c= *_i32(a,uint32(l1))
if c!=0{goto f
}
g:k=0
*_u8(a,uint32(b+c))=uint8(k)
return b
b:d= *_i32(a,uint32(l1))
if d!=0{goto d
}
goto c
a:return 0
e:return 0
f:j= *_i32(a,uint32(l1)+8)
base.MemoryCopy(m,b,j,c)
goto g
}
func Fn19833(m*base.Module,l0 int32)int32{b:=m.M
var a,q,r,j,c,e,s,t,u,d,k,h,i,f,v,w int32
var x,g,y,l,n,z,o,A,p int32
a=Fn19434(m,l0)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if a==0{goto d
}
if a==0{goto e
}
r= *(*int32)(unsafe.Add(b,uint32(a)))
j=r
f:if 0<j{goto g
}
h:return a
d:return 0
a:return 0
e:j= -1
goto f
g:c=0
i:e=0
if a==e{d=e
goto b
}
if c<0{d=e
goto b
}
s= *(*int32)(unsafe.Add(b,uint32(a)))
if s<=c{d=e
goto b
}
t= *(*int32)(unsafe.Add(b,uint32(a)+4))
u= *(*int32)(unsafe.Add(b,uint32(t+c<<2)))
d=u
b:k= *(*int32)(unsafe.Add(b,uint32(d)+112))
*(*int32)(unsafe.Add(b,uint32(d)+112))=k+1
if base.B2i32(0<k)==0{goto j
}
o=c+1
if a==0{goto k
}
A= *(*int32)(unsafe.Add(b,uint32(a)))
p=A
l:if o<p{c=o
goto i
}
goto h
j:if c!=0{goto m
}
n:Fn19439(m,a)
b=m.M
z=m.ExcPending
if z!=0{goto a
}
goto d
m:h=c+1
o:i=h-2
f=0
if a==f{g=f
goto c
}
if i<0{g=f
goto c
}
v= *(*int32)(unsafe.Add(b,uint32(a)))
if v<=i{g=f
goto c
}
w= *(*int32)(unsafe.Add(b,uint32(a)+4))
x= *(*int32)(unsafe.Add(b,uint32(w+i<<2)))
g=x
c:Fn20024(m,g)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
l=1
n=h-l
if l<n{h=n
goto o
}
goto n
k:p= -1
goto l
}
func Fn19944(m*base.Module,l0 int32)int32{a:=m.M
var i,b,g,j,k,c,l,f,d,n,o,p,e,q,r,h int32
i=m.G0
b=i-96
m.G0=b
*_i32(a,uint32(b)+8)=l0
g= *(*int32)(unsafe.Add(a,_consts[112]))
if g==0{goto b
}
Fn19455(m,g)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
k= *(*int32)(unsafe.Add(a,_consts[112]))
c=Fn19446(m,k,b+8)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
if c<0{goto b
}
f= *(*int32)(unsafe.Add(a,_consts[112]))
d=0
if f==d{e=d
goto a
}
if c<0{e=d
goto a
}
n= *_i32(a,uint32(f))
if n<=c{e=d
goto a
}
o= *_i32(a,uint32(f)+4)
p= *_i32(a,uint32(o+c<<2))
e=p
a:h=e
d:m.G0=b+96
return h
b:q=Fn19067(m,b+8,24361648,6,88,12261)
a=m.M
r=m.ExcPending
if r==0{h=q
goto d
}
c:return 0
}
func Fn20095(m*base.Module,l0 int32)int32{a:=m.M
var b,l,c,f,g,d,e,h,n,o,i,p,j,q,r,s int32
var k,t int32
var u int64
b=Fn18827(m,16,9133227,139)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c:u= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=u
*_i64(a,uint32(b)+8)=0
c= *_i32(a,uint32(b)+4)
if c==0{goto b
}
f= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=f+1
if 0<f{goto b
}
k=147
e:Fn18829(m,b,9133227,k)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto d
b:g=8
d=b+g
e=l0+g
h= *_i32(a,uint32(e)+4)
if h!=0{goto f
}
i=0
g: *_i32(a,uint32(d)+4)=i
p= *_i32(a,uint32(e))
*_i32(a,uint32(d))=p
j=1
h:if j!=0{goto i
}
q= *_i32(a,uint32(b)+4)
Fn17726(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn20067(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
k=131
goto e
f:n=Fn17989(m,h)
a=m.M
if n!=0{o= *_i32(a,uint32(e)+4)
i=o
goto g
}
j=0
goto h
i:return b
}
func Fn20402(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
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
j= *_i32(a,uint32(i)+16)
k=m.T0[j].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+696)=1
d:n=Fn20403(m,l0,l5)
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
func Fn20404(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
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
j= *_i32(a,uint32(i)+16)
k=m.T0[j].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+696)=1
d:n=Fn20403(m,l0,l5)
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
func Fn20661(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,c,e,d,f int32
g=m.G0
b=g-16
*_i32(a,uint32(b)+4)=base.B2i32(uint32(l0)<15)
h= *_i32(a,uint32(b)+4)
if h==0{return 0
}
c=int32(uint32(l0*13109)>>16)*-5+l0
e=2-c
d=e&(c-8380420)>>31
*_i32(a,uint32(b)+8)=d
f=d^ -1
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(l1))=f&e|d&(8380419-c)
return 1
}
func Fn20917(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,b,i,j,k,l,n,o,d,p,f,g,q,r,s int32
var t,u,c int32
e=0
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l4)+20)
j=Fn17991(m,l3,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{c=e
goto b
}
*_i32(a,uint32(b)+12)=64
l=Fn17992(m,l3,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto c
}
if l3==0{goto d
}
o= *_i32(a,uint32(l3))
d=o
e:if d==0{goto f
}
p= *_i32(a,uint32(d)+12)
f=1
g=int32(uint32(p)>>(uint(f)%32))&f
g:if g!=0{goto h
}
s=Fn17994(m,l3,l0,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+12)
c=base.B2i32(s!=0)&base.B2i32(u==64)
b:m.G0=b+16
return c
a:return 0
c:c=e
goto b
d:d=0
goto e
f:g=0
goto g
h:q=Fn17995(m,l3,l0,64)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=base.B2i32(q!=0)
goto b
}
func Fn20929(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,b,i,j,k,l,n,o,d,p,f,g,q,r,s int32
var t,u,c int32
e=0
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l4)+12)
j=Fn17991(m,l3,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{c=e
goto b
}
*_i32(a,uint32(b)+12)=l1
l=Fn17992(m,l3,l2,33)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto c
}
if l3==0{goto d
}
o= *_i32(a,uint32(l3))
d=o
e:if d==0{goto f
}
p= *_i32(a,uint32(d)+12)
f=1
g=int32(uint32(p)>>(uint(f)%32))&f
g:if g!=0{goto h
}
s=Fn17994(m,l3,l0,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+12)
c=base.B2i32(s!=0)&base.B2i32(u==l1)
b:m.G0=b+16
return c
a:return 0
c:c=e
goto b
d:d=0
goto e
f:g=0
goto g
h:q=Fn17995(m,l3,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=base.B2i32(q!=0)
goto b
}
func Fn21012(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,c,h,d,i,j,k,f,l,n,o,e int32
b=0
g=m.G0
c=g-16
m.G0=c
h= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+12)=h
d=Fn20003(m,c+12,l1,b,b,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d==0{e=b
goto b
}
j= *_i32(a,uint32(d))
if j!=28{goto c
}
f=Fn18584(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn18570(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if f==0{e=b
goto b
}
o= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0))=o
e=f
b:m.G0=c+16
return e
a:return 0
c:Fn18570(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=b
goto b
}
func Fn21013(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,c,h,d,i,j,k,f,l,n,o,e int32
b=0
g=m.G0
c=g-16
m.G0=c
h= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+12)=h
d=Fn20003(m,c+12,l1,b,b,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d==0{e=b
goto b
}
j= *_i32(a,uint32(d))
if j!=920{goto c
}
f=Fn18584(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn18570(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if f==0{e=b
goto b
}
o= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0))=o
e=f
b:m.G0=c+16
return e
a:return 0
c:Fn18570(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=b
goto b
}
func Fn21147(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,g,d,h,b,i,j,k,e,l,n,o,p int32
c= *_i32(a,uint32(l0)+72)
if c==0{goto b
}
b=Fn17002(m,c,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto c
}
n=Fn17111(m,b,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17055(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return n
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9118415,518,8678887)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=0
Fn17930(m,57,221,d,d)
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
Fn17929(m,9118415,522,8678887)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn17930(m,57,160,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
}
func Fn21152(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,g,d,h,b,i,j,k,e,l,n,o,p int32
c= *_i32(a,uint32(l0)+68)
if c==0{goto b
}
b=Fn17002(m,c,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto c
}
n=Fn17111(m,b,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17055(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return n
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9118415,496,8678950)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=0
Fn17930(m,57,220,d,d)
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
Fn17929(m,9118415,500,8678950)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn17930(m,57,160,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
}
func Fn21161(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,g,d,h,b,i,j,k,e,l,n,o,p int32
c= *_i32(a,uint32(l0)+68)
if c==0{goto b
}
b=Fn17002(m,c,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto c
}
n=Fn17111(m,b,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17055(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return n
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9118415,634,8678910)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=0
Fn17930(m,57,221,d,d)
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
Fn17929(m,9118415,638,8678910)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn17930(m,57,160,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
}
func Fn21166(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,g,d,h,b,i,j,k,e,l,n,o,p int32
c= *_i32(a,uint32(l0)+64)
if c==0{goto b
}
b=Fn17002(m,c,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto c
}
n=Fn17111(m,b,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17055(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return n
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9118415,612,8678992)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=0
Fn17930(m,57,220,d,d)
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
Fn17929(m,9118415,616,8678992)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn17930(m,57,160,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
}
func Fn21466(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,h,b,c,i,f,j,d,k,l,n,o,p,g int32
_=o
e=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=e
c=Fn20062(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c!=0{goto c
}
g=e
d:m.G0=b+16
return g
a:return 0
c:f=Fn17446(m,c,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if 0<=f{goto e
}
b:o=Fn17198(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=int32(uint32(f^-1)>>31)
goto d
e:d= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l2))=k
l= *_i32(a,uint32(d))
*_i32(a,uint32(l3))=l
Fn18829(m,d,9125633,99)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn21655(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o int32
var b int64
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0))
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
if n!=0{goto a
}
b=0
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
Fn18829(m,l0,9130394,145)
a=m.M
o=m.ExcPending
if o==0{goto c
}
a:return
}
func Fn21815(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,j,c,b,k,d,l,n,f,o,p,q,e,r int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
if l0==0{goto e
}
j= *_i32(a,uint32(l0)+4)
c=j
f:b=Fn17752(m,c,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto g
}
b:e=0
c:r=m.G0
m.G0=r+32
return e
d:base.Wasm_trap_unreachable()
for{}
e:c=0
goto f
a:return 0
g:d=Fn17634(m,c,1172)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+8)=d
if d==0{goto h
}
n= *_i32(a,uint32(b))
f= *_i32(a,uint32(n)+20)
if f==0{e=b
goto c
}
o=m.T0[f].(func(*base.Module,int32,int32)int32)(m,b,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{e=b
goto c
}
h:Fn17726(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn21841(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,c,b,e,f,g,h,i,j,k,l,n int32
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+4)
c=d
c:b=Fn18827(m,24,9121762,520)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto d
}
e:return 0
b:c=0
goto c
a:return 0
d: *_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b))=c
f=Fn21842(m,b,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto f
}
h= *_i32(a,uint32(b)+16)
i= *_i32(a,uint32(b)+20)
Fn18831(m,h,i,9121762,863)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b)+4)
Fn18829(m,k,9121762,864)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn18829(m,b,9121762,865)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto e
f:return b
}
func Fn21926(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,f,c,g,h,i,j int32
if l1&5==0{goto b
}
b=Fn18827(m,84,9121808,733)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b))=l0
e=Fn21927(m,b,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto d
}
c= *_i32(a,uint32(b)+80)
if c!=0{goto e
}
c:h= *_i32(a,uint32(b)+4)
Fn18829(m,h,9121808,805)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,b,9121808,806)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return 0
a:return 0
d:return b
e:Fn18832(m,c,64)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto c
goto c
}
func Fn21993(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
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
*_i32(a,uint32(i)+88)=q|4096
r= *_i32(a,uint32(b)+12)
d=r
a:m.G0=b+16
return d
c:e=0
goto d
b:return 0
}
func Fn22087(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,b,h,c,i,d,j,k,l,n,e int32
f=0
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+24)
if h!=0{goto c
}
j= *_i32(a,uint32(l0)+4)
k=Fn18691(m,j,l1,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
if k==0{e=f
goto a
}
n= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l2))=n
b:e=1
a:m.G0=b+16
return e
c:c= *_i32(a,uint32(l0)+112)
if c==0{e=f
goto a
}
if l2!=0{goto e
}
d=c
f:if d==0{goto b
}
base.MemoryCopy(m,l1,l0+48,d)
goto b
e: *_i32(a,uint32(l2))=c
i= *_i32(a,uint32(l0)+112)
d=i
goto f
d:return 0
}
func Fn22145(m*base.Module,l0 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn18827(m,144,9123900,649)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b==0{return 0
}
*_i32(a,uint32(l0)+140)=b
*_i32(a,uint32(b)+24)=1
*_i32(a,uint32(l0)+92)=2147483647
*_i64(a,uint32(l0)+84)=9223372034707292159
*_i64(a,uint32(l0)+76)=2147483647
*_i64(a,uint32(l0)+68)=65536
c= *_i32(a,uint32(b)+20)
if c!=0{*_i32(a,uint32(l0)+72)=c
d=1
*_i32(a,uint32(l0)+80)=int32(uint32(c)>>(uint(d)%32))
e=d
}else{e=1
}
return e
}
func Fn22654(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,e,c,f,n,g,h,d,i,o,b,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var j,J int32
k=Fn20545(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto d
}
if l1==0{goto b
}
e= *_i32(a,uint32(l1))
if e==0{goto b
}
c=l1
f=e
e:n=Fn37990(m,8412610,f)
a=m.M
if n==0{goto f
}
g=c+20
h= *_i32(a,uint32(g))
if h!=0{c=g
f=h
goto e
}
b:d=0
g:if d==0{goto h
}
i= *_i32(a,uint32(l0)+60)
if i==0{goto c
}
o= *_i32(a,uint32(l0)+120)
b= *_i32(a,uint32(d)+8)
p=Fn19278(m,o,b,i,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p<=0{goto c
}
r=int32(*_u8(a,uint32(b)))
s=int32(*_u8(a,uint32(r)+uint32(_consts[113])))
*_u8(a,uint32(b))=uint8(s)
t=int32(*_u8(a,uint32(b)+1))
u=int32(*_u8(a,uint32(t)+uint32(_consts[113])))
*_u8(a,uint32(b)+1)=uint8(u)
v=int32(*_u8(a,uint32(b)+2))
w=int32(*_u8(a,uint32(v)+uint32(_consts[113])))
*_u8(a,uint32(b)+2)=uint8(w)
x=int32(*_u8(a,uint32(b)+3))
y=int32(*_u8(a,uint32(x)+uint32(_consts[113])))
*_u8(a,uint32(b)+3)=uint8(y)
z=int32(*_u8(a,uint32(b)+4))
A=int32(*_u8(a,uint32(z)+uint32(_consts[113])))
*_u8(a,uint32(b)+4)=uint8(A)
B=int32(*_u8(a,uint32(b)+5))
C=int32(*_u8(a,uint32(B)+uint32(_consts[113])))
*_u8(a,uint32(b)+5)=uint8(C)
D=int32(*_u8(a,uint32(b)+6))
E=int32(*_u8(a,uint32(D)+uint32(_consts[113])))
*_u8(a,uint32(b)+6)=uint8(E)
F=int32(*_u8(a,uint32(b)+7))
G=int32(*_u8(a,uint32(F)+uint32(_consts[113])))
*_u8(a,uint32(b)+7)=uint8(G)
return 1
a:return 0
d:return 0
f:d=c
goto g
h:return 1
c:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9123446,144,8568746)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
j=0
Fn17930(m,57,121,j,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return 0
}
func Fn22744(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,x,y,i,z,j,o,A,p,b,c,q,r,s,t,f int32
var k,u,g,h,d,v,B,w,e,l int32
n=0
if l2!=13{l=n
goto b
}
x=int32(*_u8(a,uint32(l1)+12))
y=int32(*_u8(a,uint32(l1)+11))
i=x|y<<8
z=int32(*_u8(a,uint32(l0)+80))
if z&2==0{goto c
}
p=i
d: *_i32(a,uint32(l0)+668)=p
b=l0+576
base.MemoryCopy(m,b,l0+392,int32(92))
c=13
q= *_i32(a,uint32(b)+20)
r= *_i32(a,uint32(b)+16)
s=r+104
if uint32(s)<uint32(r){goto e
}
t=q
f: *_i32(a,uint32(b)+16)=s
*_i32(a,uint32(b)+20)=t+0
f= *_i32(a,uint32(b)+88)
if f!=0{goto g
}
h=l1
d=c
h:v=int32(uint32(d)>>6)
if v!=0{goto i
}
w=h
e=d
j:if e==0{goto a
}
*_i32(a,uint32(b)+88)=e
if e==0{goto a
}
base.MemoryCopy(m,l0+600,w,e)
a:l=16
b:return l
c:if uint32(i)<16{l=n
goto b
}
j=i-16
o=8
A=j<<(uint(o)%32)|int32(uint32(j&65280)>>(uint(o)%32))
*_u16(a,uint32(l1)+11)=uint16(A)
p=j
goto d
e:t=q+1
goto f
i:Fn20622(m,b,h,v)
a=m.M
w=h+d&-64
e=d&63
goto j
k:base.MemoryCopy(m,u,l1,c)
B= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=B+c
goto a
g:k=l0+600
u=k+f
if uint32(c+f|c)<64{goto k
}
g=64-f
if g!=0{goto l
}
m:Fn20622(m,b,k,1)
a=m.M
base.MemoryFill(m,k,int32(0),int32(68))
h=l1+g
d=c-g
goto h
l:base.MemoryCopy(m,u,l1,g)
goto m
}
func Fn22835(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,g,h,c,i,d,e,f,j,k,l int32
b= *_i32(a,uint32(l0)+52)
if b!=0{goto b
}
d=l0+32
e= *_i32(a,uint32(l0)+48)
f= *_i32(a,uint32(l0)+116)
j=int32(*_u8(a,uint32(l0)+80))
if j&2!=0{goto c
}
Fn20207(m,l2,l1,l3,f,d,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 1
b:g= *_i32(a,uint32(l0)+116)
h=int32(*_u8(a,uint32(l0)+80))
c=1
m.T0[b].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,l2,l1,l3,g,l0+32,int32(uint32(h)>>(uint(c)%32))&c)
a=m.M
i=m.ExcPending
if i==0{return 1
}
a:return 0
c:Fn20206(m,l2,l1,l3,f,d,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 1
}
func Fn22852(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,i,j,k,l,n,b,c,o,p int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
g= *_i32(a,uint32(l0)+360)
if uint32(g)<=uint32(l1){goto a
}
h= *_i32(a,uint32(l0)+348)
if uint32(h)<=uint32(l1){b=128
goto b
}
i= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(i){goto a
}
j=int32(*_u16(a,uint32(l0)+310))
b=j
b:c= *_i32(a,uint32(l0)+528)
o= *_i32(a,uint32(c))
*_i32(a,uint32(c))=o+b
p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
a:k= *(*int32)(unsafe.Add(a,_consts[114]))
l=m.T0[k].(func(*base.Module,int32)int32)(m,l1)
a=m.M
n=m.ExcPending
if n==0{b=l
goto b
}
return
}
func Fn22860(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p int32
_,_=i,k
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l0!=0{goto b
}
c:p=m.G0
m.G0=p+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e= *(*int32)(unsafe.Add(a,_consts[115]))
if e!=0{goto d
}
e:n= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
goto c
d:f= *(*int32)(unsafe.Add(a,_consts[114]))
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h==0{i=28166848
j= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=j-g
k=28166884
l= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=l-1
goto e
}
f:return
}
func Fn22889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k,l,n int32
var o int64
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
b=f-144
m.G0=b
if l2==0{goto c
}
k= *(*int32)(unsafe.Add(a,_consts[120]))
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,l1,6)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l3))=base.B2i32(l==0)
d:m.G0=b+144
return 0
b:base.Wasm_trap_unreachable()
for{}
c:g= *(*int32)(unsafe.Add(a,_consts[119]))
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l1,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto e
}
j= *_i32(a,uint32(b)+24)
o= *_i64(a,uint32(b)+48)
c=base.B2i32(j&61440!=32768)|base.B2i32(0<o)
f: *_i32(a,uint32(l3))=c
goto d
a:return 0
e:c=0
goto f
}
func Fn22980(m*base.Module,l0 int32)int32{a:=m.M
var c,g,h,d,i,e,j,k,f,l,n,o,p,q,r,b int32
c=0
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+12)
d=g+h
if d<=c{goto b
}
e=d
c:j=Fn22914(m,l0,e,1)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
if j!=0{b=7
goto a
}
f= *_i32(a,uint32(l0))
if f!=0{goto e
}
f:o= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(l0))
*_i32(a,uint32(l0)+12)=o+p
q=int32(*_u16(a,uint32(l0)+16))
r=q&63999
*_u16(a,uint32(l0)+16)=uint16(r)
b=0
a:return b
b:i=int32(*_u8(a,uint32(l0)+16))
if i&16==0{b=c
goto a
}
e=1
goto c
d:return 0
e:l= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,l+n,int32(0),f)
goto f
}
func Fn23156(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var b,d,e,g,h,c int32
var i,f int64
b= *_i32(a,uint32(l0)+4)
i= *_i64(a,uint32(b))
if i<l3+base.I64_extend_i32_s(l2){goto b
}
if l2!=0{goto c
}
d:c=0
a:return c
b:if l2!=0{goto e
}
f:d=522
f= *_i64(a,uint32(b))
if f<=l3{c=d
goto a
}
e=base.I32_wrap_i64(f-l3)
if e==0{c=d
goto a
}
g= *_i32(a,uint32(b)+24)
base.MemoryCopy(m,l1,g+base.I32_wrap_i64(l3),e)
return 522
e:base.MemoryFill(m,l1,int32(0),l2)
goto f
c:h= *_i32(a,uint32(b)+24)
base.MemoryCopy(m,l1,h+base.I32_wrap_i64(l3),l2)
goto d
}
func Fn23360(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p int32
_,_=i,k
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l0!=0{goto b
}
c:p=m.G0
m.G0=p+32
return 0
a:base.Wasm_trap_unreachable()
for{}
b:e= *(*int32)(unsafe.Add(a,_consts[115]))
if e!=0{goto d
}
e:n= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
goto c
d:f= *(*int32)(unsafe.Add(a,_consts[114]))
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h==0{i=28166848
j= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=j-g
k=28166884
l= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=l-1
goto e
}
f:return 0
}
func Fn23688(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,b,c,d,h,i,j,k,l,e int32
_=j
f=0
g=m.G0
b=g-16
m.G0=b
c= *_i32(a,uint32(l1)+24)
d= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(d))
if c==h{e=f
goto a
}
i= *_i32(a,uint32(c))
if i==0{e=f
goto a
}
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b))=c
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(l0)+24)=b
j=Fn23505(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(l0)+24)=d
l= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=l& -1073741825
e=1
a:m.G0=b+16
return e
b:return 0
}
func Fn23879(m*base.Module,l0 int32){a:=m.M
var e,h,i,j,k,b,c,l,n,o int32
var f,p,g,d int64
e= *_i32(a,uint32(l0)+8)
h=int32(*_i16(a,uint32(e)+16))
if 0<=h{goto a
}
k= *_i32(a,uint32(e)+8)
b=k
b:if b!=0{goto c
}
d:return
a:i=Fn23012(m,l0,24)
a=m.M
j=m.ExcPending
if j==0{b=i
goto b
}
e:return
c:f= *_i64(a,uint32(b))
p= *_i64(a,uint32(b)+8)
if p!=0{goto f
}
d=f
g:c= *_i32(a,uint32(l0))
l=int32(*_u8(a,uint32(c)+17))
if l&144!=0{goto h
}
o=4
*_u16(a,uint32(c)+16)=uint16(o)
*_i64(a,uint32(c))=d
goto d
f: *_i64(a,uint32(b)+8)=0
g=f+1
*_i64(a,uint32(b))=g
d=g
goto g
h:Fn22916(m,c,d)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
return
}
func Fn23885(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,i,c,b,j,k,l,n int32
var o,p int64
var d float64
e= *_i32(a,uint32(l0)+8)
f=int32(*_i16(a,uint32(e)+16))
if 0<=f{goto c
}
i= *_i32(a,uint32(e)+8)
c=i
d:if c==0{goto a
}
o= *_i64(a,uint32(c)+8)
p= *_i64(a,uint32(c)+16)
d=base.F64_div(base.F64_convert_i64_s(o),base.F64_convert_i64_s(p))
b= *_i32(a,uint32(l0))
j=int32(*_u8(a,uint32(b)+17))
if j&144!=0{goto e
}
l=1
*_u16(a,uint32(b)+16)=uint16(l)
b:if base.F64_ne(d,d)!=0{goto a
}
n=8
*_u16(a,uint32(b)+16)=uint16(n)
*_f64(a,uint32(b))=d
a:return
c:g=Fn23012(m,l0,0)
a=m.M
h=m.ExcPending
if h==0{c=g
goto d
}
f:return
e:Fn22918(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
goto b
goto b
}
func Fn23956(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,g,b,e,h,i,f,j,k int32
c= *_i32(a,uint32(l0)+56)
d= *_i32(a,uint32(l0)+52)
g=base.I32_rem_u_s(l2,d)
b=c+g<<2
for{e= *_i32(a,uint32(b))
if l1!=e{b=e+16
continue
}
break
break
}
h= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b))=h
i=base.I32_rem_u_s(l3,d)
f=c+i<<2
j= *_i32(a,uint32(f))
*_i32(a,uint32(l1)+16)=j
*_i32(a,uint32(l1)+8)=l3
*_i32(a,uint32(f))=l1
k= *_i32(a,uint32(l0)+36)
if uint32(k)<uint32(l3){*_i32(a,uint32(l0)+36)=l3
}else{}
return
}
func Fn24309(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,e,f,d,g,h,i,j int32
b=l2
c=l1+b<<2+192
e= *_i32(a,uint32(c))
*_i32(a,uint32(l3)+4)=e
*_u8(a,uint32(l3)+16)=uint8(b)
*_i32(a,uint32(l3)+12)=l1
*_i32(a,uint32(c))=l3
if l0==0{goto a
}
f=int32(*_u8(a,uint32(l0)+1075))
if f&64==0{goto a
}
d= *_i32(a,uint32(l0)+2064)
if d!=0{goto b
}
c:h= *_i32(a,uint32(l3))
i= *_i32(a,uint32(h)+8)
if i<=0{goto a
}
Fn24491(m,l0,l3,9075429,0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
a:return
b:g= *_i32(a,uint32(d)+4)
if g<=0{goto a
}
goto c
d:return
}
func Fn24313(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,l,e,f,n,o,g,h,c,p,i,j,q,r,k int32
_,_=n,q
d= *_i32(a,uint32(l1)+192)
if d!=0{goto b
}
c:h= *_i32(a,uint32(l1)+196)
if h!=0{goto d
}
e:return
b:b=d
f:l= *_i32(a,uint32(b))
e= *_i32(a,uint32(l)+40)
if e!=16107{goto g
}
h:g= *_i32(a,uint32(b)+4)
if g!=0{b=g
goto f
}
goto c
g:f=0
n=m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b,l0,256,f,f)
a=m.M
o=m.ExcPending
if o==0{goto h
}
i:return
d:c=h
j:p= *_i32(a,uint32(c))
i= *_i32(a,uint32(p)+40)
if i!=16107{goto k
}
a:k= *_i32(a,uint32(c)+4)
if k!=0{c=k
goto j
}
goto e
k:j=0
q=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,l0,256,j,j)
a=m.M
r=m.ExcPending
if r!=0{goto i
}
goto a
goto a
}
func Fn24411(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,g,h,i,d,j,k,l,n,o,e,f int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0))
if c!=0{goto c
}
d:f=0
e:return f
b:return 0
c:b=c
f:g= *_i32(a,uint32(b)+4)
if l1!=0{goto g
}
d=c
h:j= *_i32(a,uint32(d)+4)
Fn24677(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l)+144)
Fn24410(m,n,j,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=1
goto e
i:e= *_i32(a,uint32(b)+12)
if e!=0{b=e
goto f
}
goto d
g:h= *_i32(a,uint32(g)+100)
i=Fn37990(m,l1,h)
a=m.M
if i!=0{goto i
}
d=b
goto h
a:return 0
}
func Fn24495(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,c,g,h,i,d,j int32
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
i= *(*int32)(unsafe.Add(a,_consts[121]))
if i<=0{goto a
}
c: *_i32(a,uint32(b)+12)=l2
d=0
Fn24490(m,l0,27921248,d,d,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
a:m.G0=b+16
return
b:g= *_i32(a,uint32(c)+4)
if g<=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[121]))
if 0<h{goto c
}
goto a
d:return
}
func Fn24496(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,c,g,h,i,d,j int32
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
i= *(*int32)(unsafe.Add(a,_consts[122]))
if i<=0{goto a
}
c: *_i32(a,uint32(b)+12)=l2
d=0
Fn24490(m,l0,27921256,d,d,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
a:m.G0=b+16
return
b:g= *_i32(a,uint32(c)+4)
if g<=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[122]))
if 0<h{goto c
}
goto a
d:return
}
func Fn24497(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,c,g,h,i,d,j int32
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
i= *(*int32)(unsafe.Add(a,_consts[123]))
if i<=0{goto a
}
c: *_i32(a,uint32(b)+12)=l2
d=0
Fn24490(m,l0,27921264,d,d,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
a:m.G0=b+16
return
b:g= *_i32(a,uint32(c)+4)
if g<=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[123]))
if 0<h{goto c
}
goto a
d:return
}
func Fn24498(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,c,g,h,i,d,j int32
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
i= *(*int32)(unsafe.Add(a,_consts[124]))
if i<=0{goto a
}
c: *_i32(a,uint32(b)+12)=l2
d=0
Fn24490(m,l0,27921288,d,d,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
a:m.G0=b+16
return
b:g= *_i32(a,uint32(c)+4)
if g<=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[124]))
if 0<h{goto c
}
goto a
d:return
}
func Fn24499(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,c,g,h,i,d,j int32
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
i= *(*int32)(unsafe.Add(a,_consts[125]))
if i<=0{goto a
}
c: *_i32(a,uint32(b)+12)=l2
d=0
Fn24490(m,l0,27921296,d,d,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
a:m.G0=b+16
return
b:g= *_i32(a,uint32(c)+4)
if g<=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[125]))
if 0<h{goto c
}
goto a
d:return
}
func Fn24500(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,c,g,h,i,d,j int32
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
i= *(*int32)(unsafe.Add(a,_consts[126]))
if i<=0{goto a
}
c: *_i32(a,uint32(b)+12)=l2
d=0
Fn24490(m,l0,27921304,d,d,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
a:m.G0=b+16
return
b:g= *_i32(a,uint32(c)+4)
if g<=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[126]))
if 0<h{goto c
}
goto a
d:return
}
func Fn24501(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,c,g,h,i,d,j int32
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
c: *_i32(a,uint32(b)+12)=l2
d=0
Fn24490(m,l0,27921312,d,d,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto d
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
d:return
}
func Fn24502(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,c,g,h,i,d,j int32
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
i= *(*int32)(unsafe.Add(a,_consts[128]))
if i<=0{goto a
}
c: *_i32(a,uint32(b)+12)=l2
d=0
Fn24490(m,l0,27921320,d,d,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
a:m.G0=b+16
return
b:g= *_i32(a,uint32(c)+4)
if g<=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[128]))
if 0<h{goto c
}
goto a
d:return
}
func Fn24504(m*base.Module,l0 int32){a:=m.M
var b,e,i,f,c,j,k,l,n,g,o,p,d,q,r,h int32
b=0
e= *_i32(a,uint32(l0))
if e==b{d=b
goto a
}
i= *_i32(a,uint32(l0)+4)
if i==0{d=e
goto a
}
f=0
c=b
b:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j+c))
l= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[l].(func(*base.Module,int32))(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
g=f+1
o= *_i32(a,uint32(l0)+4)
if uint32(g)<uint32(o){f=g
c=c+4
goto b
}
p= *_i32(a,uint32(l0))
d=p
a:q= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[q].(func(*base.Module,int32))(m,d)
a=m.M
r=m.ExcPending
if r==0{h=0
*_i32(a,uint32(l0)+16)=h
*_i64(a,uint32(l0))=0
*_i32(a,uint32(l0)+8)=h
return
}
c:return
}
func Fn24535(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,g,h,i,e,j,k,l,n,f,b,o,p,q,r,s int32
var c,t int32
d=0
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
e= *_i32(a,uint32(l0))
if e==0{c=d
goto a
}
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+4)
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,j)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
f=e+l<<2
d:b= *_i32(a,uint32(f))
if b==0{c=d
goto a
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(l0)+8)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,b+16,o,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{f=b
goto d
}
s= *_i32(a,uint32(b)+4)
c=s
a:t=m.G0
m.G0=t+32
return c
c:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn24554(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,g,d,h,i,c int32
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(l1)+uint32(_consts[130]))=16195
*_i32(a,uint32(l1)+uint32(_consts[131]))=16196
f=Fn15007(m,l1+16408)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto c
}
*_i32(a,uint32(l1)+16)=1
c=0
b:m.G0=b+16
return c
a:return 0
c:d= *_i32(a,uint32(l1)+uint32(_consts[132]))
if d!=0{goto d
}
Fn24486(m,l0,9472877,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=61
goto b
d: *_i32(a,uint32(b))=d
Fn24486(m,l0,8626078,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=61
goto b
}
func Fn24587(m*base.Module,l0 int32)int32{a:=m.M
var F,b,o,p,d,j,e,q,r,s,G,t,u,v,H,w int32
var x,f,k,g,c,y,I,h,l,z,A,B,C,J,i,D int32
var E,K,n int32
F=m.G0
b=F-16
m.G0=b
*_i32(a,uint32(b)+12)=l0
o=1
p=b+12
d=b+4
j= *_i32(a,uint32(p))
e=Fn37992(m,j,9362314)
a=m.M
if e!=0{goto c
}
*_i32(a,uint32(d))=0
*_i32(a,uint32(d)+4)=e
q=2
d:if q!=0{n=o
goto b
}
r=b+12
s= *_i32(a,uint32(r))
G=int32(*_u8(a,uint32(s)))
if G==58{goto e
}
t=5
f:if t!=0{goto g
}
h:x=b+12
f=b+4
k= *_i32(a,uint32(x))
g=Fn37992(m,k,9836296)
a=m.M
if g!=0{goto i
}
*_i32(a,uint32(f))=0
*_i32(a,uint32(f)+4)=g
j:c=b+4
y= *_i32(a,uint32(c)+4)
if y==0{goto a
}
I= *_i32(a,uint32(c))
h=y-1
l=I
k:z=int32(*_u8(a,uint32(l)))
if base.B2i32(z!=32)&base.B2i32(z!=9)==0{goto l
}
J= *_i32(a,uint32(c))
i=h
m:D=int32(*_u8(a,uint32(i+J)))
if base.B2i32(D!=32)&base.B2i32(D!=9)!=0{goto a
}
*_i32(a,uint32(c)+4)=i
E=i-1
if E!= -1{i=E
goto m
}
a:K= *_i32(a,uint32(b)+8)
n=base.B2i32(K==0)
b:m.G0=b+16
return n
c: *_i32(a,uint32(d))=j
*_i32(a,uint32(p))=e+j
*_i32(a,uint32(d)+4)=e
q=0
goto d
e: *_i32(a,uint32(r))=s+1
t=0
goto f
g:u=b+12
v= *_i32(a,uint32(u))
H=int32(*_u8(a,uint32(v)))
if H==59{goto n
}
w=5
o:if w!=0{n=o
goto b
}
goto h
n: *_i32(a,uint32(u))=v+1
w=0
goto o
i: *_i32(a,uint32(f))=k
*_i32(a,uint32(x))=g+k
*_i32(a,uint32(f)+4)=g
goto j
l: *_i32(a,uint32(c)+4)=h
A=1
B=l+A
*_i32(a,uint32(c))=B
C=h-A
if C!= -1{h=C
l=B
goto k
}
goto a
goto a
}
func Fn24595(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var c,d,f,g,h,i,a,b int32
c=43
d= -1
if l2!=3{a=c
b=d
}else{f=int32(*(*uint8)(unsafe.Add(e,uint32(l1))))
if uint32((f-58)&255)<246{a=c
b=d
}else{g=int32(*(*uint8)(unsafe.Add(e,uint32(l1)+1)))
if uint32((g-58)&255)<246{a=c
b=d
}else{h=int32(*(*uint8)(unsafe.Add(e,uint32(l1)+2)))
if uint32((h-58)&255)<246{a=c
b=d
}else{i=10
a=0
b=(f*i+g)*i+h-5328
}
}
}
}
*(*int32)(unsafe.Add(e,uint32(l0)))=b
return a
}
func Fn24682(m*base.Module,l0 int32){b:=m.M
var a,c,e int32
var d int64
if l0==0{}else{a= *(*int32)(unsafe.Add(b,uint32(l0)))
if a==0{}else{c=0
*(*int32)(unsafe.Add(b,uint32(a)+28))=c
d=0
*(*int64)(unsafe.Add(b,uint32(a)+20))=d
*(*int32)(unsafe.Add(b,uint32(a)+100))=c
*(*int64)(unsafe.Add(b,uint32(a)+92))=d
*(*int64)(unsafe.Add(b,uint32(a)+64))=d
*(*int32)(unsafe.Add(b,uint32(a)+36))=c
*(*int32)(unsafe.Add(b,uint32(a)+16))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
*(*int32)(unsafe.Add(b,uint32(a)+360))=1
*(*int32)(unsafe.Add(b,uint32(a)+72))=c
*(*int32)(unsafe.Add(b,uint32(l0)))=c
e= *(*int32)(unsafe.Add(b,uint32(a)+12))
*(*int32)(unsafe.Add(b,uint32(a)+12))=e& -5
*(*int32)(unsafe.Add(b,uint32(a)+32))=a
}
}
return
}
func Fn24721(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var h,a,c,i,e,f,j,g,k,l,d int32
h=m.G0
a=h-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
*(*int32)(unsafe.Add(b,uint32(a)+8))=0
*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
c=Fn24723(m,a+4,16281,l2,l3)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
e= *(*int32)(unsafe.Add(b,uint32(a)+12))
if e==0{d=c
}else{f= *(*int32)(unsafe.Add(b,uint32(a)+4))
j= *(*int32)(unsafe.Add(b,uint32(a)+8))
if j==e{g=1
k=0
*(*uint8)(unsafe.Add(b,uint32(f-g)))=uint8(k)
d=c-g
}else{l=0
*(*uint8)(unsafe.Add(b,uint32(f)))=uint8(l)
d=c
}
}
m.G0=a+16
return d
}
func Fn24886(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,b,h,i,j,f,k,l,n,o,e,p,q,r,s int32
var c int32
d=0
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0))
i=int32(*_u8(a,uint32(h)+34))
if i&1==d{c=d
goto a
}
j= *_i32(a,uint32(l1)+4)
if j==0{goto c
}
l= *_i32(a,uint32(l1)+8)
if l==0{c=d
goto a
}
n= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(l1)+8)
e=Fn25389(m,n,o,b+12,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if e!=0{c=e
goto a
}
q= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(b)+8)
Fn24513(m,l1,q,r,16188)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=e
a:m.G0=b+16
return c
c:f=0
Fn24513(m,l1,9844351,f,f)
a=m.M
k=m.ExcPending
if k==0{c=d
goto a
}
b:return 0
}
func Fn24953(m*base.Module,l0 int32)int32{a:=m.M
var Y,Z,aa,b,L,j,k,l,n,N,ab,ac,ad,O,o,p int32
var c,P,q,r,s,ae,af,ag,d,ah,Q,t,u,v,w,R int32
var ai,aj,ak,S,x,y,e,T,z,A,B,al,am,an,f,ao int32
var g,U,C,D,E,F,V,ap,aq,ar,W,G,H,h,X,I int32
var J,K,as,at,au,i int32
Y=int32(*_u8(a,uint32(l0)))
Z=int32(*_u8(a,uint32(Y)+uint32(_consts[133])))
switch Z-103{case 0:goto h
default:case 12:goto i
}
d:return 0
h:ao=8555854
g=l0+1
U=6
if g==0{goto j
}
C=int32(*(*uint8)(unsafe.Add(a,_consts[134])))
if C==0{goto k
}
D=8555855
E=g
F=U
V=C
l:ap=int32(*_u8(a,uint32(V)+uint32(_consts[135])))
aq=int32(*_u8(a,uint32(E)))
ar=int32(*_u8(a,uint32(aq)+uint32(_consts[135])))
if ap!=ar{goto m
}
W=1
G=E+W
H=F-W
h=int32(*_u8(a,uint32(D)))
if h==0{I=G
J=h
K=H
goto e
}
X=1
if F!=X{D=D+X
E=G
F=H
V=h
goto l
}
I=G
J=h
K=H
e:if K==0{goto n
}
as=int32(*_u8(a,uint32(J)+uint32(_consts[135])))
at=int32(*_u8(a,uint32(I)))
au=int32(*_u8(a,uint32(at)+uint32(_consts[135])))
i=base.B2i32(as==au)
a:if i==0{goto d
}
return 24603800
i:aa=9154851
b=l0+1
L=6
if b==0{goto o
}
j=int32(*(*uint8)(unsafe.Add(a,_consts[136])))
if j==0{goto p
}
k=9154852
l=b
n=L
N=j
q:ab=int32(*_u8(a,uint32(N)+uint32(_consts[135])))
ac=int32(*_u8(a,uint32(l)))
ad=int32(*_u8(a,uint32(ac)+uint32(_consts[135])))
if ab!=ad{goto r
}
O=1
o=l+O
p=n-O
c=int32(*_u8(a,uint32(k)))
if c==0{q=o
r=c
s=p
goto f
}
P=1
if n!=P{k=k+P
l=o
n=p
N=c
goto q
}
q=o
r=c
s=p
f:if s==0{goto s
}
ae=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
af=int32(*_u8(a,uint32(q)))
ag=int32(*_u8(a,uint32(af)+uint32(_consts[135])))
d=base.B2i32(ae==ag)
b:if d!=0{goto t
}
ah=8835364
Q=6
if b==0{goto u
}
t=int32(*(*uint8)(unsafe.Add(a,_consts[137])))
if t==0{goto v
}
u=8835365
v=b
w=Q
R=t
w:ai=int32(*_u8(a,uint32(R)+uint32(_consts[135])))
aj=int32(*_u8(a,uint32(v)))
ak=int32(*_u8(a,uint32(aj)+uint32(_consts[135])))
if ai!=ak{goto x
}
S=1
x=v+S
y=w-S
e=int32(*_u8(a,uint32(u)))
if e==0{z=x
A=e
B=y
goto g
}
T=1
if w!=T{u=u+T
v=x
w=y
R=e
goto w
}
z=x
A=e
B=y
g:if B==0{goto y
}
al=int32(*_u8(a,uint32(A)+uint32(_consts[135])))
am=int32(*_u8(a,uint32(z)))
an=int32(*_u8(a,uint32(am)+uint32(_consts[135])))
f=base.B2i32(al==an)
c:if f==0{goto d
}
return 24604504
o:d=base.B2i32(aa|b==0)&1
goto b
p:q=b
r=j
s=L
goto f
r:d=0
goto b
s:d=1
goto b
t:return 24604440
u:f=base.B2i32(ah|b==0)&1
goto c
v:z=b
A=t
B=Q
goto g
x:f=0
goto c
y:f=1
goto c
j:i=base.B2i32(ao|g==0)&1
goto a
k:I=g
J=C
K=U
goto e
m:i=0
goto a
n:i=1
goto a
}
func Fn25021(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,b,i,j,c,k,d,e,l,n,f int32
g= *_i32(a,uint32(l2)+28)
h= *(*int32)(unsafe.Add(a,_consts[138]))
b=m.T0[h].(func(*base.Module,int32,int32)int32)(m,1,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+8)=b
j= *_i32(a,uint32(l2)+12)
c=m.T0[j].(func(*base.Module,int32,int32)int32)(m,l1,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c!=0{goto c
}
d=b
d: *_i32(a,uint32(l0))=d
if c==0{f=0
goto e
}
e=c
f:l= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=e
e:return f
a:return 0
b: *_i32(a,uint32(l0))=0
e=27
goto f
c:d=0
goto d
}
func Fn25030(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,b,i,j,c,k,d,e,l,n,f int32
g= *_i32(a,uint32(l2)+40)
h= *(*int32)(unsafe.Add(a,_consts[138]))
b=m.T0[h].(func(*base.Module,int32,int32)int32)(m,1,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+8)=b
j= *_i32(a,uint32(l2)+4)
c=m.T0[j].(func(*base.Module,int32,int32)int32)(m,l1,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c!=0{goto c
}
d=b
d: *_i32(a,uint32(l0))=d
if c==0{f=0
goto e
}
e=c
f:l= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=e
e:return f
a:return 0
b: *_i32(a,uint32(l0))=0
e=27
goto f
c:d=0
goto d
}
func Fn25281(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,c,h,i,j,k,l,n,o,p,d,q,r,s,t int32
var e,u,v,f int32
_,_=o,u
g=m.G0
b=g-16
m.G0=b
c=Fn17197(m,24127388)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{goto b
}
i= *_i32(a,uint32(l1)+4)
if i!=0{goto c
}
d: *_i32(a,uint32(l1)+4)=0
l=Fn17025(m,c,l0,0,197403)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto e
}
o=Fn17205(m,c,115,0,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(d)+4)
r= *_i32(a,uint32(d))
s=Fn25394(m,l1,q,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=s
f:u=Fn17198(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=e
g:m.G0=b+16
return f
a:return 0
b:f=27
goto g
c:j= *_i32(a,uint32(l1))
k=0
*_u8(a,uint32(j))=uint8(k)
goto d
e:e=27
goto f
}
func Fn25317(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,j,c,k,l,d,n,o,p,q,e,r int32
var s int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=l1
j= *_i32(a,uint32(b))
c= *_i32(a,uint32(j)+32)
if c!=0{goto c
}
d:d= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(d))
o= *_i32(a,uint32(n)+28)
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,d,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=p
e:r= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(r)+36)=i
s=m.G0
m.G0=s+32
return e
b:base.Wasm_trap_unreachable()
for{}
c:k=m.T0[c].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{e=1
goto e
}
goto d
a:return 0
}
func Fn25409(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,c,d,e,f,i,g int32
h= *_i32(a,uint32(l0))
*_i64(a,uint32(l1))=0
b=0
b:c=b+h
d=int32(*_u8(a,uint32(c)))
if d==0{goto a
}
if d==l3&255{goto a
}
e=1
f=b+e
if uint32(f)<=uint32(l2){b=f
goto b
}
g=e
c:return g
d:if b==0{goto e
}
i= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=i
*_i32(a,uint32(l1)+4)=b
*_i32(a,uint32(l0))=c
g=0
goto c
a:goto d
e:return 2
}
func Fn25487(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,b,h,i,j int32
*_i32(a,uint32(l1)+48)=0
c=int32(*_u8(a,uint32(l1)+92))
d=c&243
*_u8(a,uint32(l1)+92)=uint8(d)
e=int32(*_u8(a,uint32(l1)+94))
switch e{case 0:goto a
case 1:goto c
default:}
Fn37790(m,9426600,9125777,911,8874198)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,9214071,9125777,915,8874198)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
a:return
c:g=int32(*_u8(a,uint32(l1)+96))
b=g&127
if 8<=uint32(b){goto d
}
Fn25467(m,l0+b<<5+72,l1+4)
a=m.M
h=m.ExcPending
if h==0{i=0
*_u8(a,uint32(l1)+94)=uint8(i)
goto a
}
b:return
}
func Fn25575(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,g,h,i,d,c,e,f int32
b=Fn25565(m,l3,l2+25)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
if b==0{return-901
}
*_i32(a,uint32(l0))=b
h= *_i32(a,uint32(l3))
i= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=h
*_i32(a,uint32(b)+12)=l2+1
*_i32(a,uint32(b)+8)=b+24
*_i64(a,uint32(b)+16)=1
d= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+12)=l2
c= *_i32(a,uint32(d)+8)
if l2!=0{if l2!=0{base.MemoryCopy(m,c,l1,l2)
}else{}
e=c+l2
}else{e=c
}
f=0
*_u8(a,uint32(e))=uint8(f)
return f
}
func Fn25577(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,c,g,h,i,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+16)
if b== -1{goto a
}
if b<=0{goto d
}
c=b-1
*_i32(a,uint32(l0)+16)=c
if c!=0{goto a
}
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+4)
m.T0[h].(func(*base.Module,int32,int32))(m,l0,g)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:k=m.G0
m.G0=k+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,9435856,9130334,90,8867737)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
b:return
}
func Fn25757(m*base.Module,l0 int32,l1 int64){a:=m.M
var c,d int64
var e,f,g,h,i,b,j,k,l int32
if l0==0{goto a
}
c= *_i64(a,uint32(l0)+uint32(_consts[139]))
if l1==c{goto c
}
d: *_i64(a,uint32(l0)+uint32(_consts[139]))=l1
*_i64(a,uint32(l0)+uint32(_consts[140]))=l1
Fn25754(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
f= *_i32(a,uint32(l0)+uint32(_consts[141]))
if f!=0{goto e
}
f:l=0
*_u8(a,uint32(l0)+uint32(_consts[142]))=uint8(l)
a:return
c:d= *_i64(a,uint32(l0)+uint32(_consts[140]))
if d==l1{goto a
}
goto d
b:return
e:g= *_i32(a,uint32(l0)+uint32(_consts[143]))
h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(h))
b= *_i32(a,uint32(i)+76)
j= *_i32(a,uint32(b)+12)
m.T0[j].(func(*base.Module,int32,int32))(m,g,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(l0)+uint32(_consts[141]))=0
*_i64(a,uint32(l0)+uint32(_consts[143]))=0
goto f
}
func Fn25793(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,c,d,e,f,g,h,b,j,k,l int32
i=m.G0
c=16
d=i-c
e=8
*_i32(a,uint32(d)+11)=int32(uint32((l1^base.I32_rotr(l1,c))&-16711936)>>(uint(e)%32))^base.I32_rotr(l1,e)
if l0==0{goto a
}
f= *_i32(a,uint32(l0)+724)
if f==0{goto a
}
g= *_i32(a,uint32(l0)+728)
h=5
b=g+f*h-h
b:j= *_i32(a,uint32(d)+11)
k= *_i32(a,uint32(b))
if j==k{goto c
}
if uint32(g)<uint32(b){b=b-5
goto b
}
a:return 0
c:l=int32(*_u8(a,uint32(b+4)))
return l
}
func Fn25936(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i int32
var b int64
if l1&1==0{}else{c= *_i32(a,uint32(l0)+12)
if c==0{}else{d= *_i32(a,uint32(l0)+48)
if d!=0{e= *_i32(a,uint32(l0)+24)
Fn38023(m,e)
a=m.M
f= *_i32(a,uint32(l0)+28)
Fn38023(m,f)
a=m.M
g= *_i32(a,uint32(l0)+32)
Fn38023(m,g)
a=m.M
}else{}
*_i32(a,uint32(l0)+48)=0
b=0
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
}
}
if l1&2!=0{h= *_i32(a,uint32(l0)+60)
if h!=0{i= *_i32(a,uint32(l0)+52)
Fn38023(m,i)
a=m.M
}else{}
*_i32(a,uint32(l0)+60)=0
*_i64(a,uint32(l0)+52)=0
}else{}
return
}
func Fn26043(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,al,h,G,i,H,j,k,t,am,I,u,J,an,ao,K int32
var L,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD int32
var N,aE,aF,aG,aH,aI,aJ,aK,c,O,P,l,Q,aL,R,v int32
var S,aM,aN,aO,aP,aQ,d,n,T,w,o,x,aR,U,y,V int32
var aS,aT,W,X,aU,aV,e,p,Y,z,q,A,aW,Z,B,aa int32
var aX,aY,ab,ac,aZ,a0,f,r,ad,C,s,D,a1,ae,E,af int32
var a2,a3,ag,ah,a4,a5,g,ai,a6,aj,a7,a8,a9,ak,b int32
F=0
al=m.G0
h=al-16
m.G0=h
G=h+12
i= *_i32(a,uint32(l0)+4)
if G!=0{goto g
}
h:H=26
j=12
if uint32(i^-1)<uint32(j){c=H
goto b
}
k=j+i
t= *_i32(a,uint32(l0))
am= *_i32(a,uint32(t)+4)
if uint32(am)<uint32(k){goto i
}
K=i
L=t
j:ap= *_i32(a,uint32(L))
base.MemoryFill(m,ap+K,int32(0),j)
aq=Fn2322(m,12)
a=m.M
ar= *_i32(a,uint32(l0))
as= *_i32(a,uint32(ar))
at= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(as+at))=aq
au= *_i32(a,uint32(l0))
av= *_i32(a,uint32(au))
aw= *_i32(a,uint32(l0)+4)
ax= *(*int32)(unsafe.Add(a,_consts[144]))
*_i32(a,uint32(av+aw)+4)=ax
ay= *_i32(a,uint32(l0))
az= *_i32(a,uint32(ay))
aA= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(az+aA+8))=uint8(F)
aB= *_i32(a,uint32(l0))
aC= *_i32(a,uint32(aB))
aD= *_i32(a,uint32(l0)+4)
N=0
*_u8(a,uint32(aC+aD+9))=uint8(N)
aE= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(aE))
aG= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(aF+aG+10))=uint8(N)
aH= *_i32(a,uint32(l0))
aI= *_i32(a,uint32(aH))
aJ= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(aI+aJ+11))=uint8(F)
aK= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aK+j
c=0
b:if c!=0{b=c
goto a
}
O=26
P= *_i32(a,uint32(l0)+4)
if 4294967291<uint32(P){d=O
goto c
}
l=P+4
Q= *_i32(a,uint32(l0))
aL= *_i32(a,uint32(Q)+4)
if uint32(aL)<uint32(l){goto k
}
l:aM=Fn2322(m,0)
a=m.M
aN= *_i32(a,uint32(l0))
aO= *_i32(a,uint32(aN))
aP= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aO+aP))=aM
aQ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aQ+4
d=0
c:if d!=0{b=d
goto a
}
n=4
T=26
w= *_i32(a,uint32(l0)+4)
if uint32(w^-1)<uint32(n){e=T
goto d
}
o=n+w
x= *_i32(a,uint32(l0))
aR= *_i32(a,uint32(x)+4)
if uint32(aR)<uint32(o){goto m
}
W=w
X=x
n:aU= *_i32(a,uint32(X))
base.MemoryCopy(m,aU+W,l1,n)
aV= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aV+n
e=0
d:if e!=0{b=e
goto a
}
p=12
Y=26
z= *_i32(a,uint32(l0)+4)
if uint32(z^-1)<uint32(p){f=Y
goto e
}
q=p+z
A= *_i32(a,uint32(l0))
aW= *_i32(a,uint32(A)+4)
if uint32(aW)<uint32(q){goto o
}
ab=z
ac=A
p:aZ= *_i32(a,uint32(ac))
base.MemoryFill(m,aZ+ab,int32(0),p)
a0= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=a0+p
f=0
e:if f!=0{b=f
goto a
}
r=1
ad=26
C= *_i32(a,uint32(l0)+4)
if uint32(C^-1)<uint32(r){g=ad
goto f
}
s=r+C
D= *_i32(a,uint32(l0))
a1= *_i32(a,uint32(D)+4)
if uint32(a1)<uint32(s){goto q
}
ag=C
ah=D
r:a4= *_i32(a,uint32(ah))
base.MemoryCopy(m,a4+ag,int32(9844351),r)
a5= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=a5+r
g=0
f:if g!=0{b=g
goto a
}
ai= *_i32(a,uint32(h)+12)
a6= *_i32(a,uint32(l0)+4)
aj=a6-ai
if 8<=uint32(aj){goto s
}
ak=29
t:b=ak
a:m.G0=h+16
return b
g: *_i32(a,uint32(G))=i
goto h
i:I=k&1048575
if I!=0{goto u
}
u=0
v:if uint32(u^-1)<uint32(k){c=H
goto b
}
J=Fn25954(m,t,u+k)
a=m.M
if J!=0{c=J
goto b
}
an= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(l0)+4)
K=ao
L=an
goto j
u:u=1048576-I
goto v
k:R=l&1048575
if R!=0{goto w
}
v=0
x:if uint32(v^-1)<uint32(l){d=O
goto c
}
S=Fn25954(m,Q,l+v)
a=m.M
if S!=0{d=S
goto c
}
goto l
w:v=1048576-R
goto x
m:U=o&1048575
if U!=0{goto y
}
y=0
z:if uint32(y^-1)<uint32(o){e=T
goto d
}
V=Fn25954(m,x,y+o)
a=m.M
if V!=0{e=V
goto d
}
aS= *_i32(a,uint32(l0))
aT= *_i32(a,uint32(l0)+4)
W=aT
X=aS
goto n
y:y=1048576-U
goto z
o:Z=q&1048575
if Z!=0{goto A
}
B=0
B:if uint32(B^-1)<uint32(q){f=Y
goto e
}
aa=Fn25954(m,A,B+q)
a=m.M
if aa!=0{f=aa
goto e
}
aX= *_i32(a,uint32(l0))
aY= *_i32(a,uint32(l0)+4)
ab=aY
ac=aX
goto p
A:B=1048576-Z
goto B
q:ae=s&1048575
if ae!=0{goto C
}
E=0
D:if uint32(E^-1)<uint32(s){g=ad
goto f
}
af=Fn25954(m,D,E+s)
a=m.M
if af!=0{g=af
goto f
}
a2= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(l0)+4)
ag=a3
ah=a2
goto r
C:E=1048576-ae
goto D
s:a7=Fn2322(m,aj)
a=m.M
a8= *_i32(a,uint32(l0))
a9= *_i32(a,uint32(a8))
*_i32(a,uint32(a9+ai))=a7
ak=0
goto t
}
func Fn26606(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){c:=m.M
var j,d,e,b,a,f,g,h,k,l,n,o,p,q,r,i int32
var s,t,u,v,w int32
j=1
d=int32(*(*uint16)(unsafe.Add(c,uint32(l4-2))))
e=l0
b=0
for{if l3!=b{a=0
for{if a!=l2<<(uint(j)%32){f=int32(*(*uint16)(unsafe.Add(c,uint32(l5+b<<1))))
g=int32(*(*uint16)(unsafe.Add(c,uint32(a+l4))))
h=f+g-d
k=h-g
l=31
n=k>>(uint(l)%32)
o=k^n-n
p=h-d
q=p>>(uint(l)%32)
r=p^q-q
if uint32(r)<uint32(o){i=d
}else{i=g
}
s=h-f
t=s>>31
u=s^t-t
if uint32(r)<uint32(u){v=i
}else{v=f
}
if uint32(o)<uint32(u){w=i
}else{w=v
}
*(*uint16)(unsafe.Add(c,uint32(e+a)))=uint16(w)
a=a+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)
b=b+1
continue
}
break
break
}
return
}
func Fn26839(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var f,b,V,W,g,k,h,l,i,n,o,p,q,d,r,s int32
var t,u,v,w,x,y,z,X,A,B,c,C,D,E,Y,F int32
var G,H,I,J,K,L,N,O,P,Q,R,e,Z,S,aa,ab int32
var T,ac,ad,ae,af,U,j,ag,ah,ai,aj int32
f=4
b=l0+2
for{if f!=0{V=int32(*_u8(a,uint32(l3)))
W=int32(*_u8(a,uint32(l2)))
g=b-6
k=int32(*_u16(a,uint32(g)))
h=b-4
l=int32(*_u16(a,uint32(h)))
i=b-2
n=int32(*_u16(a,uint32(i)))
o=int32(*_u16(a,uint32(b)))
p=l5-8
q=k-o
d=31
r=q>>(uint(d)%32)
s=1
t=l-n
u=t>>(uint(d)%32)
v=k-l
w=v>>(uint(d)%32)
x=base.I32_extend16_s(V<<(uint(p)%32))
y=o-n
z=y>>(uint(d)%32)
X=int32(*_u8(a,uint32(l4)))
A=int32(*_u16(a,uint32(g)))
B=l5-8
c=int32(128)<<(uint(B)%32)
C=base.I32_extend16_s(A-c)
D=int32(*_u16(a,uint32(b)))
E=base.I32_extend16_s(D-c)
Y=Fn26837(m,C-E,l5)
a=m.M
F=base.I32_extend16_s(X<<(uint(B)%32))
G=int32(*_u16(a,uint32(h)))
H=A-G
I=31
J=H>>(uint(I)%32)
K=int32(*_u16(a,uint32(i)))
L=D-K
N=L>>(uint(I)%32)
O=base.B2i32(H^J-J<=F)&base.B2i32(L^N-N<=F)
if O!=0{P=0
}else{P=Y
}
Q=base.I32_extend16_s(K-c)
R=base.I32_extend16_s(G-c)
e=3
Z=Fn26837(m,P+(Q-R)*e,l5)
a=m.M
S=Z&(0-base.B2i32(int32(uint32(q^r-r)>>(uint(s)%32))+(t^u-u)<<(uint(s)%32)<=base.I32_extend16_s(W<<(uint(p)%32)))&(base.B2i32(v^w-w<=x)&base.B2i32(y^z-z<=x)))
aa=Fn26837(m,S+4,l5)
a=m.M
ab=Fn26837(m,S+e,l5)
a=m.M
T=aa>>(uint(e)%32)
ac=Fn26837(m,Q-T,l5)
a=m.M
ad=int32(int64(ac)+int64(c))
*_u16(a,uint32(i))=uint16(ad)
ae=Fn26837(m,ab>>(uint(e)%32)+R,l5)
a=m.M
af=int32(int64(ae)+int64(c))
*_u16(a,uint32(h))=uint16(af)
U=1
if O!=0{j=(T+U)>>(uint(U)%32)
}else{j=0
}
ag=Fn26837(m,E-j,l5)
a=m.M
ah=int32(int64(ag)+int64(c))
*_u16(a,uint32(b))=uint16(ah)
ai=Fn26837(m,j+C,l5)
a=m.M
aj=int32(int64(ai)+int64(c))
*_u16(a,uint32(g))=uint16(aj)
f=f-1
b=b+l1<<1
continue
}
break
break
}
return
}
func Fn26908(m*base.Module,l0 int64,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var b,f,c,d,g,l,a int32
var h,i,e,j int64
b= -1
h=l0
f=0
for{c=f+1
i=int64(uint64(h)>>7)
if i!=0{h=i
f=c
continue
}
break
break
}
if 4294967295<uint64(l0){a=b
}else{if 8<uint32(c){a=b
}else{if l3==0{a=b
}else{if l2==0{a=b
}else{if uint32(l1)<uint32(c){a=b
}else{e=l0
d=0
for{if d==c{break
}
j=int64(uint64(e)>>7)
if j==0{g=0
}else{g= -128
}
l=base.I32_wrap_i64(e)&127|g
*(*uint8)(unsafe.Add(k,uint32(l2+d)))=uint8(l)
e=j
d=d+1
continue
break
}
*(*int32)(unsafe.Add(k,uint32(l3)))=c
a=0
}
}
}
}
}
return a
}
func Fn26909(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,j,b,c,k,l,d,e,n,o,f,p int32
g=m.G0
h=m.G4
if g-h<65536{goto a
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+8)
c=j+int32(uint32(b)>>3)
k= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(k){goto b
}
e= *_i32(a,uint32(l0)+16)
if e!=0{goto c
}
d:f=0
e:p=m.G0
m.G0=p+32
return f
a:base.Wasm_trap_unreachable()
for{}
b:l=int32(*_u8(a,uint32(c)))
d=1
*_i32(a,uint32(l0)+8)=b+d
f=int32(uint32(l)>>(uint((b^-1)&7)%32))&d
goto e
c:n= *_i32(a,uint32(l0)+12)
m.T0[e].(func(*base.Module,int32))(m,n)
a=m.M
o=m.ExcPending
if o==0{goto d
}
return 0
}
func Fn26943(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,e,i,f,j,b,c,k,l,n,o,p,q,r,s,t int32
var u,v,g,w,F,G,x,H,d,y,z,A,I,J,B,C int32
var D,K,E int32
var L,N,O,P int64
h=0
e= *_i32(a,uint32(l1))
if e==h{E=8
}else{i= *_i32(a,uint32(e)+4)
*_i32(a,uint32(l0)+uint32(_consts[145]))=i
f=0
j=i
b=l0+408
for{if j<=f{E=h
break
}
c= *_i32(a,uint32(e))
*_i32(a,uint32(e))=c+128
k= *_i32(a,uint32(c)+64)
*_i32(a,uint32(b)+40)=k
l= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b)+44)=l
n= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b)+48)=n
o= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+16)=o
p= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+24)=p
L= *_i64(a,uint32(c)+48)
q= *_i32(a,uint32(c)+28)
*_i32(a,uint32(b))=q
r= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+8)=r
s= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+4)=int32(uint32(q+s)>>(uint(s)%32))
t= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+12)=int32(uint32(r+t)>>(uint(t)%32))
u= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+20)=int32(uint32(o+u)>>(uint(u)%32))
*_i64(a,uint32(b)+128)=L
v= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+28)=int32(uint32(p+v)>>(uint(v)%32))
g= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+32)=g
w= *_i32(a,uint32(c)+80)
*_i32(a,uint32(b)+36)=w
F= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+104)=F
N= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+108)=N
O= *_i64(a,uint32(c)+20)
*_i64(a,uint32(b)+120)=O
G= *_i32(a,uint32(c)+16)
*_u8(a,uint32(b)+116)=uint8(G)
x=8
H=int32(*_u8(a,uint32(c)+1))
if H&x==0{z=g
A=0
}else{d=1
*_i32(a,uint32(b)+48)=int32(uint32(n)>>(uint(d)%32))
*_i32(a,uint32(b)+44)=int32(uint32(l)>>(uint(d)%32))
*_i32(a,uint32(b)+40)=int32(uint32(k)>>(uint(d)%32))
*_i32(a,uint32(b)+36)=w>>(uint(d)%32)
y=g>>(uint(d)%32)
*_i32(a,uint32(b)+32)=y
z=y
A=x
}
*_i32(a,uint32(b)+140)=A
P= *_i64(a,uint32(c)+56)
*_i64(a,uint32(b)+92)=P
I= *_i32(a,uint32(c)+120)
*_i32(a,uint32(b)+144)=I
J= *_i32(a,uint32(c)+28)
B=base.I32_div_s(z-(J+31)&-32,int32(2))
C=0
if C<B{D=B
}else{D=C
}
*_i32(a,uint32(b)+84)=D
K= *_i32(a,uint32(l0)+uint32(_consts[145]))
f=f+1
j=K
b=b+148
continue
break
}
}
return E
}
func Fn26951(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,c,l,n,v,b,i,j,o,w,e,f,x,g,d,p int32
var q,y,z,A,B,r,C,D,E,F,G,s,H,I,J,k int32
var t,K,L,h int32
u=m.G0
c=u-16
m.G0=c
l= *_i32(a,uint32(l1))
if l==0{goto d
}
n= *_i32(a,uint32(l0)+uint32(_consts[146]))
if n==0{goto e
}
v= *_i32(a,uint32(n)+16)
b= *_i32(a,uint32(v))
i=c+12
j=c+8
o=0
w= *_i32(a,uint32(b)+uint32(_consts[147]))
if w==o{goto f
}
I= *_i32(a,uint32(b)+uint32(_consts[148]))
*_i32(a,uint32(i))=I
J= *_i32(a,uint32(b)+uint32(_consts[149]))
*_i32(a,uint32(j))=J
k=1
b:t=k
g:if t==0{h=7
goto a
}
K= *_i32(a,uint32(c)+8)
L= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l))=K<<2+L<<18
h=0
a:m.G0=c+16
return h
d:h=8
goto a
e:h=1
goto a
f:e=b+26612
f=o
h:x= *_i32(a,uint32(b)+uint32(_consts[150]))
if x<=f{goto i
}
D= *_i32(a,uint32(b)+uint32(_consts[151]))
E= *_i32(a,uint32(D)+32)
F= *_i32(a,uint32(e))
G= *_i32(a,uint32(e-4))
s=E*(F-G)
if f==0{goto c
}
H= *_i32(a,uint32(i))
if s==H{goto c
}
t=0
goto g
i:g=b+26872
d=0
j:p= *_i32(a,uint32(b)+uint32(_consts[152]))
q=base.B2i32(p<=d)
if p<=d{k=q
goto b
}
y= *_i32(a,uint32(b)+uint32(_consts[151]))
z= *_i32(a,uint32(y)+32)
A= *_i32(a,uint32(g))
B= *_i32(a,uint32(g-4))
r=z*(A-B)
if d!=0{goto k
}
l: *_i32(a,uint32(j))=r
g=g+4
d=d+1
goto j
k:C= *_i32(a,uint32(j))
if r!=C{k=q
goto b
}
goto l
c: *_i32(a,uint32(i))=s
e=e+4
f=f+1
goto h
}
func Fn26987(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,d,e,f,b,r,g,h,i,s,j,k,l,c,t,n int32
var o,p int32
q= *_i32(a,uint32(l3)+4080)
d=l1<<3
e=128
f=q-d-e
b=int32(*_i16(a,uint32(l0)+2))
r= *_i32(a,uint32(l3)+4084)
g=d+r+e
if b<g{h=b
}else{h=g
}
if b<f{i=f
}else{i=h
}
*_u16(a,uint32(l0)+2)=uint16(i)
s= *_i32(a,uint32(l3)+4088)
j=l2<<3
k=128
l=s-j-k
c=int32(*_i16(a,uint32(l0)))
t= *_i32(a,uint32(l3)+4092)
n=j+t+k
if c<n{o=c
}else{o=n
}
if c<l{p=l
}else{p=o
}
*_u16(a,uint32(l0))=uint16(p)
return
}
func Fn26993(m*base.Module,l0 int32){a:=m.M
var o,d,b,e,h,i,p,c,f,q,r,s,t,j,k,u int32
var l,n,g int32
o= *_i32(a,uint32(l0)+uint32(_consts[153]))
d=o+40
b=1
e=l0+15988
for{if b!=8{h=0
if 7<uint32((b-1)&255){c=h
}else{i= *_i32(a,uint32(l0+b<<2+216))
if i== -1{c=h
}else{p= *_i32(a,uint32(l0+i<<2+396))
c=p
}
}
f=0
q= *_i32(a,uint32(d))
if q==f{g=f
}else{if c==0{g=f
}else{r= *_i32(a,uint32(c)+4)
s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(d))
if t==0{n=0
}else{j=r-s
k=1
u= *_i32(a,uint32(d)+4)
l=k<<(uint(u)%32)
n=j&(l-k)-l&j
}
g=base.B2i32(0<n)
}
}
*_i32(a,uint32(e))=g
b=b+1
e=e+4
continue
}
break
break
}
return
}
func Fn27068(m*base.Module,l0 int32){a:=m.M
var b,f,g,h,e,i,j,k,c,l,n,o,d int32
b=0
*_i32(a,uint32(l0)+uint32(_consts[154]))=b
f= *_i32(a,uint32(l0)+uint32(_consts[155]))
if f!=0{g= *_i32(a,uint32(l0)+uint32(_consts[156]))
if g==0{h= *_i32(a,uint32(l0)+uint32(_consts[157]))
e=base.B2i32(h==0)
}else{e=b
}
i= *_i32(a,uint32(l0)+uint32(_consts[158]))
if i!=0{c=0
}else{j= *_i32(a,uint32(l0)+uint32(_consts[159]))
if j!=0{c=0
}else{k= *_i32(a,uint32(l0)+uint32(_consts[160]))
c=base.B2i32(k==0)
}
}
l= *_i32(a,uint32(l0)+uint32(_consts[161]))
if l!=0{d=b
}else{n= *_i32(a,uint32(l0)+uint32(_consts[162]))
if n!=0{d=b
}else{o= *_i32(a,uint32(l0)+uint32(_consts[163]))
d=base.B2i32(o==0)
}
}
*_i32(a,uint32(l0)+uint32(_consts[154]))=d&(e&c)
}else{}
return
}
func Fn27139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,j,k,g,l,n,b,c,h,d,e,i int32
f=l2<<2
j= *_i32(a,uint32(f)+uint32(_consts[164]))
k= *_i32(a,uint32(f)+uint32(_consts[165]))
g=int32(*_u8(a,uint32(l3)+uint32(_consts[166])))
l=int32(*_u8(a,uint32(g)+uint32(_consts[167])))
n=int32(*_u8(a,uint32(g)+uint32(_consts[168])))
b=l1
c=n
for{if c!=0{*_u8(a,uint32(b))=uint8(j)
h=1
b=b+h
c=c-h
continue
}
break
break
}
d=l0
e=l
for{if e!=0{*_u8(a,uint32(d))=uint8(k)
i=1
d=d+i
e=e-i
continue
}
break
break
}
return
}
func Fn27196(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,c,f,g,b,h,i,d,j,k,l,n,o int32
e= *_i32(a,uint32(l1)+4048)
c= *_i32(a,uint32(e))
f=int32(*_u8(a,uint32(c)+155))
if f&128!=0{goto a
}
g=int32(*_i8(a,uint32(c)+16))
if 0<g{goto a
}
b=0
c:h= *_i32(a,uint32(l0)+uint32(_consts[151]))
i=int32(*_u8(a,uint32(h)+77))
if i!=0{goto d
}
d=2
e:if uint32(d)<=uint32(b){goto a
}
if b!=0{goto f
}
g:k= *_i32(a,uint32(l1)+4048)
l= *_i32(a,uint32(k))
n=int32(*_u8(a,uint32(l+b+130)))
if n==0{goto b
}
m.T0[l3].(func(*base.Module,int32,int32,int32))(m,l1,b,l2)
a=m.M
o=m.ExcPending
if o!=0{goto h
}
b:b=b+1
goto c
a:return
d:d=1
goto e
f:j=int32(*_u8(a,uint32(l1)+12))
if j!=1{goto b
}
goto g
h:return
}
func Fn27199(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,b int32
c=0
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l1)+8)
if d!=e{b=c
}else{f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l1))
if f!=g{b=c
}else{h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l1)+12)
if h!=i{b=c
}else{j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l1)+4)
if j!=k{b=c
}else{l= *_i32(a,uint32(l0)+32)
n= *_i32(a,uint32(l1)+32)
if l!=n{b=c
}else{o= *_i32(a,uint32(l0)+36)
p= *_i32(a,uint32(l1)+36)
if o!=p{b=c
}else{q= *_i32(a,uint32(l0)+84)
r= *_i32(a,uint32(l1)+84)
if q!=r{b=c
}else{s= *_i32(a,uint32(l1)+140)
t= *_i32(a,uint32(l0)+140)
b=int32(uint32(s^t^-1)>>3)&1
}
}
}
}
}
}
}
return b
}
func Fn27274(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,d,b,l,g,e,h,i,j,k,n,o,p,c int32
f=8
d= *_i32(a,uint32(l1))
if uint32(d-5)<4294967292{c=f
goto a
}
b= *_i32(a,uint32(l0)+2824)
l= *_i32(a,uint32(b)+uint32(_consts[169]))
if l!=0{c=f
goto a
}
*_i32(a,uint32(b)+uint32(_consts[170]))=d
g= *_i32(a,uint32(b)+228)
e= *_i32(a,uint32(g)+uint32(_consts[171]))
h=d-1
if e<h{goto b
}
i=h
c:j=0
if j<=e{goto d
}
k=j
e: *_i32(a,uint32(g)+uint32(_consts[171]))=k
n= *_i32(a,uint32(b)+240)
if n!=0{c=0
goto a
}
o=Fn27256(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
c=o
a:return c
b:i=e
goto c
d:k=i
goto e
f:return 0
}
func Fn27378(m*base.Module,l0 int32){a:=m.M
var A,B,c,C,d,k,l,e,g,n,f,o,h,p,q,r int32
var D,E,i,s,t,F,u,v,b,j,G,w,x,H int32
var y,z int64
A= *_i32(a,uint32(l0)+uint32(_consts[172]))
B= *_i32(a,uint32(l0)+uint32(_consts[173]))
if uint32(A)<=uint32(B){goto a
}
c= *_i32(a,uint32(l0))
C= *_i32(a,uint32(c)+uint32(_consts[169]))
if C!=0{goto c
}
G= *_i32(a,uint32(l0)+uint32(_consts[176]))
w=G>>1
x= *_i32(a,uint32(l0)+uint32(_consts[177]))
H=base.I32_div_s(x,int32(3))
if base.B2i32(H<=w)&base.B2i32(w<=x)!=0{goto a
}
*_i64(a,uint32(l0)+uint32(_consts[178]))=0
z= *_i64(a,uint32(c)+uint32(_consts[179]))
*_i64(a,uint32(c)+uint32(_consts[180]))=z
*_i64(a,uint32(c)+uint32(_consts[181]))=z
a:return
c:d=0
k= *_i32(a,uint32(l0)+uint32(_consts[173]))
if d<k{goto d
}
l=d
e:e=d
g=d
f:if base.B2i32(e==l)==0{goto g
}
return
d:l=k
goto e
g:n= *_i32(a,uint32(l0)+uint32(_consts[174]))
f= *_i32(a,uint32(l0)+uint32(_consts[175]))
o=f*13568
h=n+o*e
p=h+o
q= *_i32(a,uint32(p-13044))
if q!=0{goto h
}
i:D= *_i32(a,uint32(h)+536)
E= *_i32(a,uint32(h)+524)
i=E
s=D
j:t=s>>1
F=base.I32_div_s(i,int32(3))
if base.B2i32(F<=t)&base.B2i32(t<=i)!=0{goto b
}
u=0
if u<f{goto k
}
v=u
l:b=n+g*f
j=v
m:if j==0{goto b
}
*_i64(a,uint32(b+588))=0
y= *_i64(a,uint32(b)+uint32(_consts[182]))
*_i64(a,uint32(b)+uint32(_consts[183]))=y
*_i64(a,uint32(b)+uint32(_consts[184]))=y
b=b+13568
j=j-1
goto m
h:r= *_i32(a,uint32(p-13032))
if r!=0{i=q
s=r
goto j
}
goto i
b:e=e+1
g=g+13568
goto f
k:v=f
goto l
}
func Fn27424(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h,k,i,j,l,n,o int32
c=int32(*_i16(a,uint32(l0)))
b=1
d=int32(*_i16(a,uint32(l0+l1<<(uint(b)%32))))
e=(c-d)>>(uint(b)%32)
f=int32(*_i16(a,uint32(l0+l1<<2)))
g=int32(*_i16(a,uint32(l0+l1*6)))
h=(f-g)>>(uint(b)%32)
k=e-h
*_u16(a,uint32(l2)+6)=uint16(k)
i=(c+d)>>(uint(b)%32)
j=(g+f)>>(uint(b)%32)
l=i-j
*_u16(a,uint32(l2)+4)=uint16(l)
n=h+e
*_u16(a,uint32(l2)+2)=uint16(n)
o=j+i
*_u16(a,uint32(l2))=uint16(o)
return
}
func Fn27434(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){k:=m.M
var c,f,g,h,d,a,i,e,b,j,l,n int32
c=0
if c<l4{f=l4
}else{f=c
}
g=0
if g<l3{h=l3
}else{h=g
}
d=l1
a=c
for{if a!=f{i=0
e=i
b=i
for{if b==h{break
}
n=int32(*(*uint8)(unsafe.Add(k,uint32(d+b))))
e=e+n
b=b+1
continue
break
}
j=1
l=base.I32_extend16_s(e)>>(uint(l5)%32)
*(*uint16)(unsafe.Add(k,uint32(l0+a<<(uint(j)%32))))=uint16(l)
d=d+l2
a=a+j
continue
}
break
break
}
return
}
func Fn27521(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var t,u,g,h,v,i,e,w,x,j,k,b,l,y,n,o int32
var p,c,f,d,q,r,z,A,s int32
t=int32(*_u8(a,uint32(l0)+uint32(_consts[185])))
if t!=0{goto a
}
b:g= *_i32(a,uint32(l1)+4056)
h= *_i32(a,uint32(l1)+4060)
if h!=0{goto c
}
i=0
d:e=int32(*_u8(a,uint32(l3)+132))
w= *_i32(a,uint32(l1)+uint32(_consts[187]))
if g!=0{goto e
}
j=0
f:k=6
b=w+j*k+i*k
l=b+11870
Fn27472(m,l4+16,e,l,2)
a=m.M
y=int32(*_u8(a,uint32(l4)+48))
if y!=0{goto g
}
h:s=e
i:return s
a:u=int32(*_u8(a,uint32(l0+l2<<2)+uint32(_consts[186])))
if u&64!=0{s=1
goto i
}
goto b
c:v=int32(*_u8(a,uint32(h)+132))
i=v
goto d
e:x=int32(*_u8(a,uint32(g)+132))
j=x
goto f
g:n=4
o=int32(*_u16(a,uint32(b)+uint32(_consts[188])))
p=int32(uint32(o)>>(uint(n)%32))+n
c=l
f=0
j:d=int32(*_u16(a,uint32(c)))
if f<base.I32_extend8_s(e){goto k
}
q=d-int32(uint32(d)>>(uint(p)%32))
l: *_u16(a,uint32(c))=uint16(q)
r=f+1
if 1!=r{c=c+2
f=r
goto j
}
z=int32(*_u16(a,uint32(b)+uint32(_consts[188])))
A=z+base.B2i32(uint32(o)<32)
*_u16(a,uint32(b)+uint32(_consts[188]))=uint16(A)
goto h
k:q=d+(32768-d)>>(uint(p)%32)
goto l
}
func Fn27527(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,i,j,d,c,k,e,l,n,f,g,o int32
h= *_i32(a,uint32(l1)+uint32(_consts[189]))
b= *_i32(a,uint32(h))
i=int32(*_u8(a,uint32(b)+2))
j=int32(*_u16(a,uint32(b)+155))
d=base.B2i32(uint32((i-21)&255)<2)+int32(uint32(j)>>4)&3
c= *_i32(a,uint32(l1)+uint32(_consts[190]))
k=int32(*_i8(a,uint32(b)+17))
if 0<k{if l2!=0{e=4
}else{e=0
}
g=c+d<<3+e
}else{l=int32(*_i8(a,uint32(b)+16))
n=int32(*_u8(a,uint32(c)+40))
if uint32(d)<uint32(n){f=c+d<<3
}else{f=c+l<<2+44
}
g=f
}
o= *_i32(a,uint32(g))
*_i32(a,uint32(l0))=o
return
}
func Fn27535(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,j,k,g,l,n,b,c,h,d,e,i int32
f=l2<<2
j= *_i32(a,uint32(f)+uint32(_consts[191]))
k= *_i32(a,uint32(f)+uint32(_consts[192]))
g=int32(*_u8(a,uint32(l3)+uint32(_consts[193])))
l=int32(*_u8(a,uint32(g)+uint32(_consts[194])))
n=int32(*_u8(a,uint32(g)+uint32(_consts[195])))
b=l1
c=n
for{if c!=0{*_u8(a,uint32(b))=uint8(j)
h=1
b=b+h
c=c-h
continue
}
break
break
}
d=l0
e=l
for{if e!=0{*_u8(a,uint32(d))=uint8(k)
i=1
d=d+i
e=e-i
continue
}
break
break
}
return
}
func Fn27595(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,e,b,f,o,p,g,h,i,j,d,k,c,q,r int32
l= *_i32(a,uint32(l0)+uint32(_consts[153]))
n=int32(*_u8(a,uint32(l)+77))
if n!=0{goto b
}
e=216
c:b=0
d:if b!=e{goto e
}
return
b:e=72
goto c
e:if b!=0{goto f
}
g=0
g:h=int32(base.Ui32(int32(16384))>>(uint(g)%32))<<1
i=0
j=35
if uint64(2147418112-base.I64_extend_i32_u(j))<uint64(base.I64_extend_i32_u(h)){c=i
goto a
}
d=Fn38022(m,h+j)
a=m.M
if d==0{c=i
goto a
}
k=(d+35)& -32
*_i32(a,uint32(k-4))=d
c=k
a: *_i32(a,uint32(l1+b))=c
if c==0{goto h
}
i:b=b+72
goto d
f:f= *_i32(a,uint32(l0)+uint32(_consts[153]))
o= *_i32(a,uint32(f)+100)
p= *_i32(a,uint32(f)+96)
g=o+p
goto g
h:q= *_i32(a,uint32(l0)+44)
Fn26098(m,q,2,8867072,0)
a=m.M
r=m.ExcPending
if r==0{goto i
}
return
}
func Fn27658(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,v,w,x,j,k,f,g,F,G,H,y,I,J,l int32
var z,A,B,n,o,d,h,K,L,N,O,P,e,p,q,r int32
var s,c,Q,R,t,S,u,T,C,i,U int32
var D int64
E=m.G0
b=E-4160
m.G0=b
v=l2<<1
w=64
x=l0
j=b+2048
k=0
for{if base.B2i32(k==33)==0{f=x
g=0
for{if base.B2i32(g==w)==0{F=int32(*_u8(a,uint32(v)+uint32(_consts[196])))
G=int32(*_u8(a,uint32(f)))
H=int32(*_u8(a,uint32(v)+uint32(_consts[197])))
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
x=f+(l1-32)
j=j+w
k=k+1
continue
}
break
break
}
l=32
z=l3<<1
A=0
B=b+2048
n=b+1024
o=A
for{if base.B2i32(l==o)==0{d=B
h=0
for{if base.B2i32(h==l)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[196])))
N=int32(*_u16(a,uint32(d+64)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[197])))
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
e=32
p=b
q=l7
r=b+1024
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
u=32
T=m.G0
C=16
i=T-C
m.G0=i
Fn27634(m,b,u,l4,l5,u,u,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+C
m.G0=b+4160
return U-base.I32_wrap_i64(int64(uint64(D*D)>>10))
}
func Fn27661(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,u,v,w,j,k,e,f,F,G,H,x,I,J,y int32
var z,A,B,l,n,d,g,K,L,N,O,P,h,o,p,q int32
var r,c,Q,R,s,S,C,T,t,i,U int32
var D int64
E=m.G0
b=E-2112
m.G0=b
u=l2<<1
v=64
w=l0
j=b+1024
k=0
for{if base.B2i32(k==17)==0{e=w
f=0
for{if base.B2i32(f==v)==0{F=int32(*_u8(a,uint32(u)+uint32(_consts[196])))
G=int32(*_u8(a,uint32(e)))
H=int32(*_u8(a,uint32(u)+uint32(_consts[197])))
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
w=e+(l1-32)
j=j+v
k=k+1
continue
}
break
break
}
y=32
z=l3<<1
A=0
B=b+1024
l=b+512
n=A
for{if base.B2i32(16==n)==0{d=B
g=0
for{if base.B2i32(g==y)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[196])))
N=int32(*_u16(a,uint32(d+64)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[197])))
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
h=32
o=b
p=l7
q=b+512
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
C=32
T=m.G0
t=16
i=T-t
m.G0=i
Fn27634(m,b,C,l4,l5,C,t,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+t
m.G0=b+2112
return U-base.I32_wrap_i64(int64(uint64(D*D)>>9))
}
func Fn27664(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,u,v,w,k,l,e,f,F,G,H,x,I,J,y int32
var z,A,B,C,n,o,d,g,K,L,N,O,P,h,p,q int32
var r,s,c,Q,R,t,S,i,T,j,U int32
var D int64
E=m.G0
b=E-2080
m.G0=b
u=l2<<1
v=32
w=l0
k=b+1024
l=0
for{if base.B2i32(l==33)==0{e=w
f=0
for{if base.B2i32(f==v)==0{F=int32(*_u8(a,uint32(u)+uint32(_consts[196])))
G=int32(*_u8(a,uint32(e)))
H=int32(*_u8(a,uint32(u)+uint32(_consts[197])))
x=e+1
I=int32(*_u8(a,uint32(x)))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(k+f))=uint16(J)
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
z=32
A=l3<<1
B=0
C=b+1024
n=b+512
o=B
for{if base.B2i32(z==o)==0{d=C
g=0
for{if base.B2i32(g==y)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(A)+uint32(_consts[196])))
N=int32(*_u16(a,uint32(d+z)))
O=int32(*_u8(a,uint32(A)+uint32(_consts[197])))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u8(a,uint32(n+g))=uint8(P)
d=d+2
g=g+1
continue
}
break
break
}
C=d+B
n=n+y
o=o+1
continue
}
break
break
}
h=16
p=b
q=l7
r=b+512
s=0
for{if base.B2i32(s==32)==0{c=0
for{if base.B2i32(c==h)==0{Q=int32(*_u8(a,uint32(q+c)))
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
p=p+h
q=q+h
r=r+h
s=s+1
continue
}
break
break
}
i=16
T=m.G0
j=T-i
m.G0=j
Fn27634(m,b,i,l4,l5,i,32,l6,j+12)
a=m.M
D=int64(*_i32(a,uint32(j)+12))
U= *_i32(a,uint32(l6))
m.G0=j+i
m.G0=b+2080
return U-base.I32_wrap_i64(int64(uint64(D*D)>>9))
}
func Fn27667(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var D,b,v,w,x,k,l,g,h,E,F,G,y,H,I,n int32
var z,A,B,o,p,d,i,J,K,L,N,O,e,q,r,s int32
var t,c,P,Q,u,R,f,S,j,T int32
var C int64
D=m.G0
b=D-1056
m.G0=b
v=l2<<1
w=32
x=l0
k=b+512
l=0
for{if base.B2i32(l==17)==0{g=x
h=0
for{if base.B2i32(h==w)==0{E=int32(*_u8(a,uint32(v)+uint32(_consts[196])))
F=int32(*_u8(a,uint32(g)))
G=int32(*_u8(a,uint32(v)+uint32(_consts[197])))
y=g+1
H=int32(*_u8(a,uint32(y)))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(k+h))=uint16(I)
g=y
h=h+2
continue
}
break
break
}
x=g+(l1-16)
k=k+w
l=l+1
continue
}
break
break
}
n=16
z=l3<<1
A=0
B=b+512
o=b+256
p=A
for{if base.B2i32(n==p)==0{d=B
i=0
for{if base.B2i32(i==n)==0{J=int32(*_u16(a,uint32(d)))
K=int32(*_u8(a,uint32(z)+uint32(_consts[196])))
L=int32(*_u16(a,uint32(d+32)))
N=int32(*_u8(a,uint32(z)+uint32(_consts[197])))
O=int32(uint32(J*K+L*N- -64)>>7)
*_u8(a,uint32(o+i))=uint8(O)
d=d+2
i=i+1
continue
}
break
break
}
B=d+A
o=o+n
p=p+1
continue
}
break
break
}
e=16
q=b
r=l7
s=b+256
t=0
for{if base.B2i32(t==e)==0{c=0
for{if base.B2i32(c==e)==0{P=int32(*_u8(a,uint32(r+c)))
Q=int32(*_u8(a,uint32(c+s)))
u=1
R=int32(uint32(P+Q+u)>>(uint(u)%32))
*_u8(a,uint32(q+c))=uint8(R)
c=c+u
continue
}
break
break
}
q=q+e
r=r+e
s=s+e
t=t+1
continue
}
break
break
}
f=16
S=m.G0
j=S-f
m.G0=j
Fn27634(m,b,f,l4,l5,f,f,l6,j+12)
a=m.M
C=int64(*_i32(a,uint32(j)+12))
T= *_i32(a,uint32(l6))
m.G0=j+f
m.G0=b+1056
return T-base.I32_wrap_i64(int64(uint64(C*C)>>8))
}
func Fn27670(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var D,b,u,v,w,k,l,e,f,E,F,G,x,H,I,y int32
var z,A,B,n,o,d,g,J,K,L,N,O,h,p,q,r int32
var s,c,P,Q,t,R,i,S,j,T int32
var C int64
D=m.G0
b=D-544
m.G0=b
u=l2<<1
v=32
w=l0
k=b+256
l=0
for{if base.B2i32(l==9)==0{e=w
f=0
for{if base.B2i32(f==v)==0{E=int32(*_u8(a,uint32(u)+uint32(_consts[196])))
F=int32(*_u8(a,uint32(e)))
G=int32(*_u8(a,uint32(u)+uint32(_consts[197])))
x=e+1
H=int32(*_u8(a,uint32(x)))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(k+f))=uint16(I)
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
B=b+256
n=b+128
o=A
for{if base.B2i32(8==o)==0{d=B
g=0
for{if base.B2i32(g==y)==0{J=int32(*_u16(a,uint32(d)))
K=int32(*_u8(a,uint32(z)+uint32(_consts[196])))
L=int32(*_u16(a,uint32(d+32)))
N=int32(*_u8(a,uint32(z)+uint32(_consts[197])))
O=int32(uint32(J*K+L*N- -64)>>7)
*_u8(a,uint32(n+g))=uint8(O)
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
p=b
q=l7
r=b+128
s=0
for{if base.B2i32(s==8)==0{c=0
for{if base.B2i32(c==h)==0{P=int32(*_u8(a,uint32(q+c)))
Q=int32(*_u8(a,uint32(c+r)))
t=1
R=int32(uint32(P+Q+t)>>(uint(t)%32))
*_u8(a,uint32(p+c))=uint8(R)
c=c+t
continue
}
break
break
}
p=p+h
q=q+h
r=r+h
s=s+1
continue
}
break
break
}
i=16
S=m.G0
j=S-i
m.G0=j
Fn27634(m,b,i,l4,l5,i,8,l6,j+12)
a=m.M
C=int64(*_i32(a,uint32(j)+12))
T= *_i32(a,uint32(l6))
m.G0=j+i
m.G0=b+544
return T-base.I32_wrap_i64(int64(uint64(C*C)>>7))
}
func Fn27673(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var F,b,u,v,w,j,k,e,f,G,H,I,x,J,K,y int32
var z,A,B,C,l,n,d,g,L,N,O,P,Q,h,o,p int32
var q,r,c,R,S,s,T,D,U,t,i,V int32
var E int64
F=m.G0
b=F-528
m.G0=b
u=l2<<1
v=16
w=l0
j=b+256
k=0
for{if base.B2i32(k==17)==0{e=w
f=0
for{if base.B2i32(f==v)==0{G=int32(*_u8(a,uint32(u)+uint32(_consts[196])))
H=int32(*_u8(a,uint32(e)))
I=int32(*_u8(a,uint32(u)+uint32(_consts[197])))
x=e+1
J=int32(*_u8(a,uint32(x)))
K=int32(uint32(G*H+I*J- -64)>>7)
*_u16(a,uint32(j+f))=uint16(K)
e=x
f=f+2
continue
}
break
break
}
w=e+(l1-8)
j=j+v
k=k+1
continue
}
break
break
}
y=8
z=16
A=l3<<1
B=0
C=b+256
l=b+128
n=B
for{if base.B2i32(z==n)==0{d=C
g=0
for{if base.B2i32(g==y)==0{L=int32(*_u16(a,uint32(d)))
N=int32(*_u8(a,uint32(A)+uint32(_consts[196])))
O=int32(*_u16(a,uint32(d+z)))
P=int32(*_u8(a,uint32(A)+uint32(_consts[197])))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u8(a,uint32(l+g))=uint8(Q)
d=d+2
g=g+1
continue
}
break
break
}
C=d+B
l=l+y
n=n+1
continue
}
break
break
}
h=8
o=b
p=l7
q=b+128
r=0
for{if base.B2i32(r==16)==0{c=0
for{if base.B2i32(c==h)==0{R=int32(*_u8(a,uint32(p+c)))
S=int32(*_u8(a,uint32(c+q)))
s=1
T=int32(uint32(R+S+s)>>(uint(s)%32))
*_u8(a,uint32(o+c))=uint8(T)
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
D=8
U=m.G0
t=16
i=U-t
m.G0=i
Fn27634(m,b,D,l4,l5,D,t,l6,i+12)
a=m.M
E=int64(*_i32(a,uint32(i)+12))
V= *_i32(a,uint32(l6))
m.G0=i+t
m.G0=b+528
return V-base.I32_wrap_i64(int64(uint64(E*E)>>7))
}
func Fn27676(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,v,w,x,j,k,f,g,F,G,H,y,I,J,l int32
var z,A,B,n,o,d,h,K,L,N,O,P,e,p,q,r int32
var s,c,Q,R,t,S,u,T,C,i,U int32
var D int64
E=m.G0
b=E-272
m.G0=b
v=l2<<1
w=16
x=l0
j=b+128
k=0
for{if base.B2i32(k==9)==0{f=x
g=0
for{if base.B2i32(g==w)==0{F=int32(*_u8(a,uint32(v)+uint32(_consts[196])))
G=int32(*_u8(a,uint32(f)))
H=int32(*_u8(a,uint32(v)+uint32(_consts[197])))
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
x=f+(l1-8)
j=j+w
k=k+1
continue
}
break
break
}
l=8
z=l3<<1
A=0
B=b+128
n=b- -64
o=A
for{if base.B2i32(l==o)==0{d=B
h=0
for{if base.B2i32(h==l)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[196])))
N=int32(*_u16(a,uint32(d+16)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[197])))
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
e=8
p=b
q=l7
r=b- -64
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
u=8
T=m.G0
C=16
i=T-C
m.G0=i
Fn27634(m,b,u,l4,l5,u,u,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+C
m.G0=b+272
return U-base.I32_wrap_i64(int64(uint64(D*D)>>6))
}
func Fn27679(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,t,u,v,j,k,e,f,F,G,H,w,I,J,x int32
var y,z,A,l,n,d,g,K,L,N,O,P,h,o,p,q int32
var r,c,Q,R,s,S,B,T,C,i,U int32
var D int64
E=m.G0
b=E-144
m.G0=b
t=l2<<1
u=16
v=l0
j=b- -64
k=0
for{if base.B2i32(k==5)==0{e=v
f=0
for{if base.B2i32(f==u)==0{F=int32(*_u8(a,uint32(t)+uint32(_consts[196])))
G=int32(*_u8(a,uint32(e)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[197])))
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
v=e+(l1-8)
j=j+u
k=k+1
continue
}
break
break
}
x=8
y=l3<<1
z=0
A=b- -64
l=b+32
n=z
for{if base.B2i32(4==n)==0{d=A
g=0
for{if base.B2i32(g==x)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(y)+uint32(_consts[196])))
N=int32(*_u16(a,uint32(d+16)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[197])))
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
h=8
o=b
p=l7
q=b+32
r=0
for{if base.B2i32(r==4)==0{c=0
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
B=8
T=m.G0
C=16
i=T-C
m.G0=i
Fn27634(m,b,B,l4,l5,B,4,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+C
m.G0=b+144
return U-base.I32_wrap_i64(int64(uint64(D*D)>>5))
}
func Fn27682(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var F,b,t,u,v,j,k,e,f,G,H,I,w,J,K,x int32
var y,z,A,B,l,n,d,g,L,N,O,P,Q,h,o,p int32
var q,r,c,R,S,s,T,C,U,D,i,V int32
var E int64
F=m.G0
b=F-144
m.G0=b
t=l2<<1
u=8
v=l0
j=b- -64
k=0
for{if base.B2i32(k==9)==0{e=v
f=0
for{if base.B2i32(f==u)==0{G=int32(*_u8(a,uint32(t)+uint32(_consts[196])))
H=int32(*_u8(a,uint32(e)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[197])))
w=e+1
J=int32(*_u8(a,uint32(w)))
K=int32(uint32(G*H+I*J- -64)>>7)
*_u16(a,uint32(j+f))=uint16(K)
e=w
f=f+2
continue
}
break
break
}
v=e+(l1-4)
j=j+u
k=k+1
continue
}
break
break
}
x=4
y=8
z=l3<<1
A=0
B=b- -64
l=b+32
n=A
for{if base.B2i32(y==n)==0{d=B
g=0
for{if base.B2i32(g==x)==0{L=int32(*_u16(a,uint32(d)))
N=int32(*_u8(a,uint32(z)+uint32(_consts[196])))
O=int32(*_u16(a,uint32(d+y)))
P=int32(*_u8(a,uint32(z)+uint32(_consts[197])))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u8(a,uint32(l+g))=uint8(Q)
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
h=4
o=b
p=l7
q=b+32
r=0
for{if base.B2i32(r==8)==0{c=0
for{if base.B2i32(c==h)==0{R=int32(*_u8(a,uint32(p+c)))
S=int32(*_u8(a,uint32(c+q)))
s=1
T=int32(uint32(R+S+s)>>(uint(s)%32))
*_u8(a,uint32(o+c))=uint8(T)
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
C=4
U=m.G0
D=16
i=U-D
m.G0=i
Fn27634(m,b,C,l4,l5,C,8,l6,i+12)
a=m.M
E=int64(*_i32(a,uint32(i)+12))
V= *_i32(a,uint32(l6))
m.G0=i+D
m.G0=b+144
return V-base.I32_wrap_i64(int64(uint64(E*E)>>5))
}
func Fn27685(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,v,w,x,j,k,f,g,F,G,H,y,I,J,l int32
var z,A,B,n,o,d,h,K,L,N,O,P,e,p,q,r int32
var s,c,Q,R,t,S,u,T,C,i,U int32
var D int64
E=m.G0
b=E-80
m.G0=b
v=l2<<1
w=8
x=l0
j=b+32
k=0
for{if base.B2i32(k==5)==0{f=x
g=0
for{if base.B2i32(g==w)==0{F=int32(*_u8(a,uint32(v)+uint32(_consts[196])))
G=int32(*_u8(a,uint32(f)))
H=int32(*_u8(a,uint32(v)+uint32(_consts[197])))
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
x=f+(l1-4)
j=j+w
k=k+1
continue
}
break
break
}
l=4
z=l3<<1
A=0
B=b+32
n=b+16
o=A
for{if base.B2i32(l==o)==0{d=B
h=0
for{if base.B2i32(h==l)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[196])))
N=int32(*_u16(a,uint32(d+8)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[197])))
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
e=4
p=b
q=l7
r=b+16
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
u=4
T=m.G0
C=16
i=T-C
m.G0=i
Fn27634(m,b,u,l4,l5,u,u,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+C
m.G0=b+80
return U-base.I32_wrap_i64(int64(uint64(D*D)>>4))
}
func Fn27688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,u,v,w,j,k,e,f,F,G,H,x,I,J,y int32
var z,A,B,l,n,d,g,K,L,N,O,P,h,o,p,q int32
var r,c,Q,R,s,S,C,T,t,i,U int32
var D int64
E=m.G0
b=E-272
m.G0=b
u=l2<<1
v=8
w=l0
j=b+128
k=0
for{if base.B2i32(k==17)==0{e=w
f=0
for{if base.B2i32(f==v)==0{F=int32(*_u8(a,uint32(u)+uint32(_consts[196])))
G=int32(*_u8(a,uint32(e)))
H=int32(*_u8(a,uint32(u)+uint32(_consts[197])))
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
w=e+(l1-4)
j=j+v
k=k+1
continue
}
break
break
}
y=4
z=l3<<1
A=0
B=b+128
l=b- -64
n=A
for{if base.B2i32(16==n)==0{d=B
g=0
for{if base.B2i32(g==y)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[196])))
N=int32(*_u16(a,uint32(d+8)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[197])))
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
h=4
o=b
p=l7
q=b- -64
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
C=4
T=m.G0
t=16
i=T-t
m.G0=i
Fn27634(m,b,C,l4,l5,C,t,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+t
m.G0=b+272
return U-base.I32_wrap_i64(int64(uint64(D*D)>>6))
}
func Fn27691(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var D,b,u,v,w,k,l,e,f,E,F,G,x,H,I,y int32
var z,A,B,n,o,d,g,J,K,L,N,O,h,p,q,r int32
var s,c,P,Q,t,R,i,S,j,T int32
var C int64
D=m.G0
b=D-288
m.G0=b
u=l2<<1
v=32
w=l0
k=b+128
l=0
for{if base.B2i32(l==5)==0{e=w
f=0
for{if base.B2i32(f==v)==0{E=int32(*_u8(a,uint32(u)+uint32(_consts[196])))
F=int32(*_u8(a,uint32(e)))
G=int32(*_u8(a,uint32(u)+uint32(_consts[197])))
x=e+1
H=int32(*_u8(a,uint32(x)))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(k+f))=uint16(I)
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
B=b+128
n=b- -64
o=A
for{if base.B2i32(4==o)==0{d=B
g=0
for{if base.B2i32(g==y)==0{J=int32(*_u16(a,uint32(d)))
K=int32(*_u8(a,uint32(z)+uint32(_consts[196])))
L=int32(*_u16(a,uint32(d+32)))
N=int32(*_u8(a,uint32(z)+uint32(_consts[197])))
O=int32(uint32(J*K+L*N- -64)>>7)
*_u8(a,uint32(n+g))=uint8(O)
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
p=b
q=l7
r=b- -64
s=0
for{if base.B2i32(s==4)==0{c=0
for{if base.B2i32(c==h)==0{P=int32(*_u8(a,uint32(q+c)))
Q=int32(*_u8(a,uint32(c+r)))
t=1
R=int32(uint32(P+Q+t)>>(uint(t)%32))
*_u8(a,uint32(p+c))=uint8(R)
c=c+t
continue
}
break
break
}
p=p+h
q=q+h
r=r+h
s=s+1
continue
}
break
break
}
i=16
S=m.G0
j=S-i
m.G0=j
Fn27634(m,b,i,l4,l5,i,4,l6,j+12)
a=m.M
C=int64(*_i32(a,uint32(j)+12))
T= *_i32(a,uint32(l6))
m.G0=j+i
m.G0=b+288
return T-base.I32_wrap_i64(int64(uint64(C*C)>>6))
}
func Fn27694(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,t,u,v,j,k,e,f,F,G,H,w,I,J,x int32
var y,z,A,l,n,d,g,K,L,N,O,P,h,o,p,q int32
var r,c,Q,R,s,S,B,T,C,i,U int32
var D int64
E=m.G0
b=E-1040
m.G0=b
t=l2<<1
u=16
v=l0
j=b+512
k=0
for{if base.B2i32(k==33)==0{e=v
f=0
for{if base.B2i32(f==u)==0{F=int32(*_u8(a,uint32(t)+uint32(_consts[196])))
G=int32(*_u8(a,uint32(e)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[197])))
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
v=e+(l1-8)
j=j+u
k=k+1
continue
}
break
break
}
x=8
y=l3<<1
z=0
A=b+512
l=b+256
n=z
for{if base.B2i32(32==n)==0{d=A
g=0
for{if base.B2i32(g==x)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(y)+uint32(_consts[196])))
N=int32(*_u16(a,uint32(d+16)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[197])))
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
h=8
o=b
p=l7
q=b+256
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
B=8
T=m.G0
C=16
i=T-C
m.G0=i
Fn27634(m,b,B,l4,l5,B,32,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+C
m.G0=b+1040
return U-base.I32_wrap_i64(int64(uint64(D*D)>>8))
}
func Fn27697(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,t,u,v,j,k,e,f,F,G,H,w,I,J,x int32
var y,z,A,l,n,d,g,K,L,N,O,P,h,o,p,q int32
var r,c,Q,R,s,S,B,T,C,i,U int32
var D int64
E=m.G0
b=E-1088
m.G0=b
t=l2<<1
u=64
v=l0
j=b+512
k=0
for{if base.B2i32(k==9)==0{e=v
f=0
for{if base.B2i32(f==u)==0{F=int32(*_u8(a,uint32(t)+uint32(_consts[196])))
G=int32(*_u8(a,uint32(e)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[197])))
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
v=e+(l1-32)
j=j+u
k=k+1
continue
}
break
break
}
x=32
y=l3<<1
z=0
A=b+512
l=b+256
n=z
for{if base.B2i32(8==n)==0{d=A
g=0
for{if base.B2i32(g==x)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(y)+uint32(_consts[196])))
N=int32(*_u16(a,uint32(d+64)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[197])))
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
h=32
o=b
p=l7
q=b+256
r=0
for{if base.B2i32(r==8)==0{c=0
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
B=32
T=m.G0
C=16
i=T-C
m.G0=i
Fn27634(m,b,B,l4,l5,B,8,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+C
m.G0=b+1088
return U-base.I32_wrap_i64(int64(uint64(D*D)>>8))
}
func Fn28574(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{l:=m.M
var b,h,i,j,c,d,e,a,n,o,k int32
var f,g int64
b=0
if b<l5{h=l5
}else{h=b
}
i=0
if i<l4{j=l4
}else{j=i
}
c=l0
d=l2
e=b
f=0
for{if base.B2i32(e==h)==0{a=0
g=f
for{if base.B2i32(a==j)==0{n=int32(*(*uint8)(unsafe.Add(l,uint32(c+a))))
o=int32(*(*uint8)(unsafe.Add(l,uint32(d+a))))
k=n-o
a=a+1
g=g+base.I64_extend_i32_u(k*k)
continue
}
break
break
}
c=c+l1
d=d+l3
e=e+1
f=g
continue
}
break
break
}
return f
}
func Fn29052(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,c,g,h,i,k,j,l int32
d=7
b=2
e=(l2+d)>>(uint(b)%32)
f= -2
*_i32(a,uint32(l0)+12)=e&f
c=(l1+d)>>(uint(b)%32)
*_i32(a,uint32(l0)+16)=c&f
g=(c+30)& -32
*_i32(a,uint32(l0)+44)=g
h=(c+b)>>(uint(b)%32)
*_i32(a,uint32(l0)+4)=h
i=(e+b)>>(uint(b)%32)
*_i32(a,uint32(l0))=i
*_i32(a,uint32(l0)+8)=h*i
k=int32(*_u8(a,uint32(l0)+32))
j=int32(*_u8(a,uint32(k)+uint32(_consts[198])))
l=base.I32_div_s(g+j-1,j)
*_i32(a,uint32(l0)+28)=l
return
}
func Fn29094(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,j,k,d,l,n,o,p,e,q,r,f,s,t,u,v int32
var g,w,x,h,y,z,A,B,i,C,b int32
c=0
j=2
k= *_i32(a,uint32(l0+l1<<(uint(j)%32))+uint32(_consts[199]))
if k<j{b=c
goto a
}
if l1!=8{goto e
}
h=0
y= *_i32(a,uint32(l0)+uint32(_consts[200]))
z=int32(*_u8(a,uint32(y)+68))
if z==h{i=h
goto b
}
A=int32(*_u8(a,uint32(l0)+uint32(_consts[203])))
if A!=0{i=h
goto b
}
B= *_i32(a,uint32(l0)+uint32(_consts[202]))
i=base.B2i32(B==0)
b:if i==0{b=c
goto a
}
C= *_i32(a,uint32(l0+l2*44)+uint32(_consts[204]))
b=base.B2i32(C!=0)
a:return b
e:d=0
l= *_i32(a,uint32(l0)+uint32(_consts[200]))
n=int32(*_u8(a,uint32(l)+67))
if n==d{e=d
goto c
}
o=int32(*_u8(a,uint32(l0)+uint32(_consts[201])))
if o!=0{e=d
goto c
}
p= *_i32(a,uint32(l0)+uint32(_consts[202]))
e=base.B2i32(p==0)
c:if e==0{b=c
goto a
}
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+uint32(_consts[205]))
if r!=0{b=c
goto a
}
f=0
s= *_i32(a,uint32(l0)+uint32(_consts[200]))
t=int32(*_u8(a,uint32(s)+68))
if t==f{g=f
goto d
}
u=int32(*_u8(a,uint32(l0)+uint32(_consts[203])))
if u!=0{g=f
goto d
}
v= *_i32(a,uint32(l0)+uint32(_consts[202]))
g=base.B2i32(v==0)
d:if g!=0{b=c
goto a
}
w= *_i32(a,uint32(l0)+uint32(_consts[206]))
x= *_i32(a,uint32(l0)+uint32(_consts[207]))
return base.B2i32(w==x)
}
func Fn29194(m*base.Module,l0 float64,l1 int32){a:=m.M
var h,b int32
var c,f,d,g,i,e,j,k,l float64
h=m.G0
b=h-32
m.G0=b
c=base.F64_mul(l0,l0)
f=float64(-0.5)
d=base.F64_mul(l0,c)
g=float64(0.5)
*_f64(a,uint32(b)+24)=base.F64_add(base.F64_mul(c,f),base.F64_mul(d,g))
*_f64(a,uint32(b)+16)=base.F64_add(base.F64_mul(d,float64(-1.5)),base.F64_add(base.F64_mul(l0,g),base.F64_add(c,c)))
*_f64(a,uint32(b)+8)=base.F64_add(base.F64_mul(d,float64(1.5)),base.F64_add(base.F64_mul(c,float64(-2.5)),float64(1)))
*_f64(a,uint32(b))=base.F64_add(base.F64_mul(d,f),base.F64_add(base.F64_mul(l0,f),c))
i= *_f64(a,uint32(b))
e=float64(16384)
*_i32(a,uint32(l1))=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(i,e)))
j= *_f64(a,uint32(b)+8)
*_i32(a,uint32(l1)+4)=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(j,e)))
k= *_f64(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(k,e)))
l= *_f64(a,uint32(b)+24)
*_i32(a,uint32(l1)+12)=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(l,e)))
m.G0=b+32
return
}
func Fn29269(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l1)+16)
d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+20)
if f!=0{goto b
}
if b!=0{goto c
}
p= *_i32(a,uint32(l0)+132)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,c,l2,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
b:g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+28)
i= *_i32(a,uint32(e)+36)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,d,c,l2,l3,b,f,g,h)
a=m.M
k=m.ExcPending
if k==0{return j
}
a:return 0
c:l= *_i32(a,uint32(e)+8)
n=m.T0[l].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,c,l2,l3,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return n
}
func Fn29392(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,j,k,g,l,n,b,c,h,d,e,i int32
f=l2<<2
j= *_i32(a,uint32(f)+uint32(_consts[208]))
k= *_i32(a,uint32(f)+uint32(_consts[209]))
g=int32(*_u8(a,uint32(l3)+uint32(_consts[210])))
l=int32(*_u8(a,uint32(g)+uint32(_consts[211])))
n=int32(*_u8(a,uint32(g)+uint32(_consts[212])))
b=l1
c=n
for{if c!=0{*_u8(a,uint32(b))=uint8(j)
h=1
b=b+h
c=c-h
continue
}
break
break
}
d=l0
e=l
for{if e!=0{*_u8(a,uint32(d))=uint8(k)
i=1
d=d+i
e=e-i
continue
}
break
break
}
return
}
func Fn29401(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,J,q,K,c,g,r,s,h,L,t,i,u,v,j int32
var k,l,N,w,x,O,P,y,z,A,n,o,p,Q,R,B int32
var S,T,C,D,E,F,f,G,e,U,V,H,W,X,I,Y int32
var Z int32
b=l3
d=0
f:if d==4{goto b
}
if l2==d{goto a
}
J= *_i32(a,uint32(l1)+52)
if J&(int32(1)<<(uint(d)%32))==0{goto a
}
q= *_i32(a,uint32(l1)+56)
if q<=0{goto g
}
c=q
h:g= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+12)
s=g*r
h=s*c
L= *_i32(a,uint32(b))
if L<h{goto i
}
j: *_i32(a,uint32(b)+16)=g
*_i32(a,uint32(b)+12)=r
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=c
i=1
if c<=i{goto k
}
u=c
l:v=s<<2
j=u-1
k=b+24
l=v
m:if j==0{w=i
goto c
}
N= *_i32(a,uint32(b)+20)
*_i32(a,uint32(k))=N+l
j=j-1
k=k+4
l=l+v
goto m
n:return base.B2i32(3<uint32(d))
b:goto n
a:b=b+1044
d=d+1
goto f
g:K= *_i32(a,uint32(l0)+4)
c=K
goto h
o:if w==0{goto b
}
x= *_i32(a,uint32(l0)+16)
O= *_i32(a,uint32(b)+8)
if x!=O{goto d
}
P= *_i32(a,uint32(b)+16)
if P!=x{goto d
}
y=0
if y<c{goto p
}
z=y
q:A=20
n=z
o=b+A
p=l0+A
r:if n==0{goto e
}
Q= *_i32(a,uint32(l0)+8)
R= *_i32(a,uint32(l0)+12)
B=Q*R<<2
if B!=0{goto s
}
t:C=4
n=n-1
o=o+C
p=p+C
goto r
c:goto o
i:Fn29400(m,b)
a=m.M
t=Fn26112(m,h<<2)
a=m.M
*_i32(a,uint32(b)+20)=t
if t!=0{*_i32(a,uint32(b))=h
goto j
}
w=0
goto c
k:u=i
goto l
e:goto a
d:D=0
if D<c{goto u
}
E=D
v:F=20
f=0
w:if f==E{goto e
}
G=f<<2
e=0
x:U= *_i32(a,uint32(b)+12)
if U<=e{goto y
}
V= *_i32(a,uint32(b)+8)
H=V<<2
if H!=0{goto z
}
A:e=e+1
goto x
p:z=c
goto q
s:S= *_i32(a,uint32(o))
T= *_i32(a,uint32(p))
base.MemoryCopy(m,S,T,B)
goto t
u:E=c
goto v
y:f=f+1
goto w
z:W= *_i32(a,uint32(G+(b+F)))
X= *_i32(a,uint32(b)+16)
I=2
Y= *_i32(a,uint32(l0+F+G))
Z= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,W+X*e<<(uint(I)%32),Y+Z*e<<(uint(I)%32),H)
goto A
}
func Fn29423(m*base.Module,l0 int32)float64{a:=m.M
var p,c,i,d,q,r,e,j,s,f,k,g,l,t,u,h float64
var b,n,o float64
p= *_f64(a,uint32(l0)+40)
c= *_f64(a,uint32(l0)+32)
i=base.F64_sub(p,c)
d= *_f64(a,uint32(l0)+56)
if base.F64_gt(c,float64(0.01))==0{e=d
}else{q= *_f64(a,uint32(l0)+16)
if base.F64_lt(base.F64_div(q,base.F64_add(c,float64(1e-06))),float64(5))==0{e=d
}else{r= *_f64(a,uint32(l0)+80)
e=base.F64_sub(d,r)
}
}
if base.F64_gt(i,float64(0.01))!=0{j=float64(1)
s= *_f64(a,uint32(l0)+16)
f=base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(j,e),float64(100)),float64(-0.005)),base.F64_add(base.F64_div(base.F64_mul(i,float64(-0.25)),s),j))
}else{f=float64(1)
}
k=float64(0.75)
if base.F64_gt(f,k)!=0{g=f
}else{g=k
}
l=float64(1)
t= *_f64(a,uint32(l0)+56)
u= *_f64(a,uint32(l0)+64)
h=base.F64_mul(base.F64_sub(t,u),float64(0.5))
if base.F64_gt(h,l)!=0{b=l
}else{if base.F64_lt(h,float64(0))==0{b=h
}else{b=float64(0)
}
}
n=base.F64_add(base.F64_mul(base.F64_sub(float64(1),g),b),g)
if base.F64_gt(b,n)!=0{o=b
}else{o=n
}
return o
}
func Fn29541(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var F,e,k,l,n,o,p,q,f,r,s,t,d,u,b,g int32
var v,w,h,x,y,z,c,i,A,B,j,C,D,E int32
F= *_i32(a,uint32(l0)+uint32(_consts[153]))
e=int32(*_u8(a,uint32(F)+28))
if uint32(e)<uint32(l3){p=l3
q=l3
}else{k=l3+2
if uint32(k)<uint32(e){l=k
}else{l=e
}
n=l3-2
if uint32(n)<=uint32(l3){o=n
}else{o=0
}
p=l
q=o
}
f=0
r=255
s=q&r
t=p&r
d=l2<<6
if uint32(f)<uint32(l5){u=l5
}else{u=f
}
b=f
for{if b!=u{g=s
for{v=g&255
if uint32(t)<uint32(v){break
}
w=l1+b<<2+v*676
h= *_i32(a,uint32(w))
if l4!=b{x=h+1
if x<d{y=x
}else{y=d
}
z=y
}else{z=h-h>>4
}
*_i32(a,uint32(w))=z
g=g+1
continue
break
}
b=b+1
continue
}
break
break
}
c=156
for{if c!=169{i=s
for{A=i&255
if uint32(t)<uint32(A){break
}
B=l1+c<<2+A*676
j= *_i32(a,uint32(B))
if l4!=c{C=j+1
if C<d{D=C
}else{D=d
}
E=D
}else{E=j-j>>4
}
*_i32(a,uint32(B))=E
i=i+1
continue
break
}
c=c+1
continue
}
break
break
}
return
}
func Fn29552(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int64,l4 int32)int32{a:=m.M
var c,b,e int64
var f,g,h,d,i,j int32
c=4
f= *_i32(a,uint32(l0)+uint32(_consts[213]))
g=int32(*_u8(a,uint32(l1)+uint32(_consts[214])))
if l2<=base.I64_extend_i32_u(f<<(uint(g+7)%32)){b=c
}else{h= *_i32(a,uint32(l0)+uint32(_consts[215]))
d=l4<<2
i= *_i32(a,uint32(d)+uint32(_consts[216]))
if h<i{b=c
}else{j= *_i32(a,uint32(d)+uint32(_consts[217]))
b=base.I64_extend_i32_s(j<<2)
}
}
e=int64(*_i32(a,uint32(l4<<2)+uint32(_consts[218])))
return base.B2i32(l2==9223372036854775807)|base.B2i32(l3<=e*(l2*b)>>6)
}
func Fn29596(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,f,g,h,i,j,c,d int32
e=l1
b=0
*_u8(a,uint32(l0)+3)=uint8(b)
*_u8(a,uint32(l0)+2)=uint8(e)
f=int32(*_u16(a,uint32(l0)+155))
g=f&65487
*_u16(a,uint32(l0)+155)=uint16(g)
h=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(l0)+16)=uint8(h)
i=int32(*_u8(a,uint32(l2)+1))
*_u16(a,uint32(l0)+130)=uint16(b)
*_u8(a,uint32(l0)+17)=uint8(i)
*_i64(a,uint32(l0)+8)=0
*_u8(a,uint32(l0)+79)=uint8(b)
j=255
*_u8(a,uint32(l0)+64)=uint8(j)
*_u8(a,uint32(l0)+24)=uint8(b)
c=int32(*_u8(a,uint32(l3)+453))
if c!=4{d=c
}else{d=b
}
*_i32(a,uint32(l0)+20)=d*65537
return
}
func Fn29610(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,o,p,q,b,r,g,h,c,d,e,i,j,k,l,n int32
f=0
o=int32(*_u8(a,uint32(l1)+17))
p=int32(*_u8(a,uint32(l1)+16))
q=m.G0
b=q-16
r=int32(*_u8(a,uint32(l0)+16))
*_u8(a,uint32(b)+14)=uint8(r)
g=int32(*_i8(a,uint32(l0)+17))
*_u8(a,uint32(b)+15)=uint8(g)
if f<g{h=2
}else{h=1
}
c=b+14
d=h
e=f
for{if d!=0{i=1
j=int32(*_u8(a,uint32(c)))
if j==o{k=i
}else{k=e
}
if j==p{l=i
}else{l=k
}
n=1
c=c+n
d=d-n
e=l
continue
}
break
break
}
return e
}
func Fn29616(m*base.Module,l0 int32,l1 int32)float32{a:=m.M
var b,d,c float32
var r,e,s,t,f,g,h,i,j,k,u,l,n,o,p,q int32
b=float32(0)
d= *_f32(a,uint32(l0)+uint32(_consts[219]))
if base.F32_le(d,b)!=0{c=b
goto a
}
r=int32(*_u8(a,uint32(l0)+uint32(_consts[220])))
if r!=0{c=b
goto a
}
e=l0+258760
s=int32(*_i8(a,uint32(l1)+16))
t=int32(*_u8(a,uint32(e+s*36)+32))
f=int32(*_u8(a,uint32(l1)+2))
g=int32(*_u8(a,uint32(l1)))
h=int32(*_u8(a,uint32(g)+uint32(_consts[221])))
i=int32(*_u8(a,uint32(g)+uint32(_consts[222])))
if uint32(h)<uint32(i){goto b
}
j=i
c:if base.B2i32(1<uint32(t))&(base.B2i32(f==15)|base.B2i32(f==23))&base.B2i32(7<uint32(j))!=0{goto d
}
k=int32(*_i8(a,uint32(l1)+17))
if k<=0{c=b
goto a
}
u=int32(*_u8(a,uint32(e+k*36)+32))
l=int32(*_u8(a,uint32(l1)+2))
n=int32(*_u8(a,uint32(l1)))
o=int32(*_u8(a,uint32(n)+uint32(_consts[221])))
p=int32(*_u8(a,uint32(n)+uint32(_consts[222])))
if uint32(o)<uint32(p){goto e
}
q=p
f:if base.B2i32(1<uint32(u))&(base.B2i32(l==15)|base.B2i32(l==23))&base.B2i32(7<uint32(q))==0{c=b
goto a
}
c=base.F32_div(d,float32(100))
a:return c
b:j=h
goto c
d:return base.F32_div(d,float32(100))
e:q=o
goto f
}
func Fn29653(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
if l4!=0{b=25576536
k=b
l=b
}else{c=25579136
d=int32(*_u8(a,uint32(l1)))
if d!=4{e=25577728
}else{e=c
}
if 5<=l3{f=c
}else{f=e
}
g=25579136
h=int32(*_u8(a,uint32(l1)+2))
if h!=4{i=25577728
}else{i=g
}
if 5<=l2{j=g
}else{j=i
}
k=f+d<<3
l=j+h<<3
}
*_i32(a,uint32(l0)+4)=k
*_i32(a,uint32(l0))=l
return
}
func Fn29713(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{e:=m.M
var b,f,g,h,c,d,j,i,a int32
b=1
f=int32(*(*uint8)(unsafe.Add(e,uint32(l0+l1))))
if f&254==4{a=b
goto a
}
g=95
h= *(*int32)(unsafe.Add(e,uint32(l0)+uint32(_consts[223])))
if g<=h{goto c
}
c=h
d:if l3!=0{goto e
}
f:if l4==0{goto b
}
if f!=1{goto b
}
if l1<c{a=b
goto a
}
b:a=0
a:return a
c:c=g
goto d
e:d=2
j= *(*int32)(unsafe.Add(e,uint32(l0+l1<<(uint(d)%32)+752)))
if l2==d{goto g
}
i=d
h:if i<j{a=b
goto a
}
if c<=l1{a=b
goto a
}
goto f
g:i=3
goto h
}
func Fn29752(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,j,k,g,l,n,b,c,h,d,e,i int32
f=l2<<2
j= *_i32(a,uint32(f)+uint32(_consts[224]))
k= *_i32(a,uint32(f)+uint32(_consts[225]))
g=int32(*_u8(a,uint32(l3)+uint32(_consts[226])))
l=int32(*_u8(a,uint32(g)+uint32(_consts[227])))
n=int32(*_u8(a,uint32(g)+uint32(_consts[228])))
b=l1
c=n
for{if c!=0{*_u8(a,uint32(b))=uint8(j)
h=1
b=b+h
c=c-h
continue
}
break
break
}
d=l0
e=l
for{if e!=0{*_u8(a,uint32(d))=uint8(k)
i=1
d=d+i
e=e-i
continue
}
break
break
}
return
}
func Fn29798(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{h:=m.M
var i,j,a,b,c,d,k,p,q,r,l,e,f,n,o int32
var g int64
i=0
if i<l3{j=l3
}else{j=i
}
a=l0
b=l1
c=l2
d=j
g=0
for{if d!=0{k= -32768
p=int32(*(*int16)(unsafe.Add(h,uint32(b))))
q=int32(*(*uint8)(unsafe.Add(h,uint32(c))))
r=int32(*(*int16)(unsafe.Add(h,uint32(a))))
l=p*q+r<<6
if l<=k{e=k
}else{e=l
}
if 32767<=e{f=32767
}else{f=e
}
n=1
o=2
a=a+o
b=b+o
c=c+n
d=d-n
g=g+base.I64_extend_i32_u(f*f)
continue
}
break
break
}
return int64(uint64(g+2048)>>12)
}
func Fn29826(m*base.Module,l0 int32)int32{a:=m.M
var d,g,h,i,j,k,b,l,e,n,f,o,p,q,c,r int32
_=o
d=0
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+12)
if j<=0{c=d
goto a
}
k= *_i32(a,uint32(l0)+16)
if k<=0{c=d
goto a
}
b= *_i32(a,uint32(l0)+40)
l= *_i32(a,uint32(b)+44)
e=m.T0[l].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
f= *_i32(a,uint32(b)+48)
if f!=0{goto e
}
c:q= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=q+e
c=1
a:r=m.G0
m.G0=r+32
return c
d:base.Wasm_trap_unreachable()
for{}
b:return 0
e:o=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,e)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto c
goto c
}
func Fn30073(m*base.Module,l0 int32)int32{f:=m.M
var a,g,b,c,d int32
var e,h int64
var i float64
if uint32(l0)<=65535{goto a
}
i=Fn37880(m,base.F64_convert_i32_u(l0))
f=m.M
d=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(i,float64(1.2102203161561485e+07)),float64(0.5)))
b:return d
a:a=base.I32_clz(l0)^31-7
g= *(*int32)(unsafe.Add(f,uint32(int32(uint32(l0)>>(uint(a)%32))<<2)+uint32(_consts[229])))
b=g+a<<23
if uint32(l0)<4096{d=b
goto b
}
c= -1
e=base.I64_extend_i32_u(l0)
h=base.I64_div_u_s(base.I64_extend_i32_u(l0&int32(int64(c<<(uint(a)%32))^int64(c)))*12102203+int64(uint64(e)>>1),e)
return b+base.I32_wrap_i64(h)
}
func Fn30084(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,n,f,o,p,c,g,q,d,K,h,r,s,t,u int32
var L,i,v,w,x,y,N,j,z,A,B,C,O,k,D,E int32
var l,F,G,H,I,J int32
if 0<l2{e=l0-4
b=l1
n=l2
f=l3
for{o= *_i32(a,uint32(b))
p= *_i32(a,uint32(e))
c=int32(uint32(o^p)>>1)&2139062143+p&o
g=24
q=int32(uint32(c)>>(uint(g)%32))
d= *_i32(a,uint32(b-4))
K=base.I32_div_s(q-int32(uint32(d)>>(uint(g)%32)),int32(2))
h=q+base.I32_extend16_s(K)
if uint32(h)<256{r=h
}else{r=int32(uint32(h^-1)>>(uint(g)%32))
}
s=24
t=255
u=c&t
L=base.I32_div_s(u-d&t,int32(2))
i=u+base.I32_extend16_s(L)
if uint32(i)<256{v=i
}else{v=int32(uint32(i^-1)>>(uint(s)%32))
}
w=16
x=255
y=int32(uint32(c)>>(uint(w)%32))&x
N=base.I32_div_s(y-int32(uint32(d)>>(uint(w)%32))&x,int32(2))
j=y+base.I32_extend16_s(N)
if uint32(j)<256{z=j
}else{z=int32(uint32(j^-1)>>24)
}
A=8
B=255
C=int32(uint32(c)>>(uint(A)%32))&B
O=base.I32_div_s(C-int32(uint32(d)>>(uint(A)%32))&B,int32(2))
k=C+base.I32_extend16_s(O)
if uint32(k)<256{D=k
}else{D=int32(uint32(k^-1)>>24)
}
E=r<<(uint(s)%32)+v+z<<16+D<<8
l=4
F=e+l
G= *_i32(a,uint32(F))
H= -16711936
I=16711935
*_i32(a,uint32(f))=(G|16711680-E&H)&H|(G|65280-E&I)&I
J=n-1
if J!=0{e=F
b=b+l
n=J
f=f+l
continue
}
break
break
}
}else{}
return
}
func Fn30085(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,t,h,c,d,e,f,i,u,v,j,k,w,l,n int32
var o,x,p,q,r,y,z,s,A,B,C,D,E int32
if 0<l2{g=l0-4
b=l1
t=l2
h=l3
for{c= *_i32(a,uint32(b))
d=24
e= *_i32(a,uint32(g))
f= *_i32(a,uint32(b-4))
i=int32(uint32(c)>>(uint(d)%32))+int32(uint32(e)>>(uint(d)%32))-int32(uint32(f)>>(uint(d)%32))
if uint32(i)<256{u=i
}else{u=int32(uint32(i^-1)>>(uint(d)%32))
}
v=24
j=255
k=c&j+e&j-f&j
if uint32(k)<256{w=k
}else{w=int32(uint32(k^-1)>>(uint(v)%32))
}
l=16
n=255
o=int32(uint32(c)>>(uint(l)%32))&n+int32(uint32(e)>>(uint(l)%32))&n-int32(uint32(f)>>(uint(l)%32))&n
if uint32(o)<256{x=o
}else{x=int32(uint32(o^-1)>>24)
}
p=8
q=255
r=int32(uint32(c)>>(uint(p)%32))&q+int32(uint32(e)>>(uint(p)%32))&q-int32(uint32(f)>>(uint(p)%32))&q
if uint32(r)<256{y=r
}else{y=int32(uint32(r^-1)>>24)
}
z=u<<(uint(v)%32)+w+x<<16+y<<8
s=4
A=g+s
B= *_i32(a,uint32(A))
C= -16711936
D=16711935
*_i32(a,uint32(h))=(B|16711680-z&C)&C|(B|65280-z&D)&D
E=t-1
if E!=0{g=A
b=b+s
t=E
h=h+s
continue
}
break
break
}
}else{}
return
}
func Fn30086(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){e:=m.M
var h,f,p,i,c,d,a,g,q,r,b,s,j,t,u,v int32
var k,w,x,y,z,A,B,C,D,E,l,F,G,H,I,J int32
var n,o,K,L,N,O,P int32
if 0<l2{h=l0-4
f=l1
p=l2
i=l3
for{c= *(*int32)(unsafe.Add(e,uint32(f)))
d= *(*int32)(unsafe.Add(e,uint32(h)))
a=255
g= *(*int32)(unsafe.Add(e,uint32(f-4)))
q=g&a
r=d&a-q
b=31
s=r>>(uint(b)%32)
j=24
t=int32(uint32(g)>>(uint(j)%32))
u=int32(uint32(d)>>(uint(j)%32))-t
v=u>>(uint(b)%32)
k=8
w=int32(uint32(g)>>(uint(k)%32))&a
x=int32(uint32(d)>>(uint(k)%32))&a-w
y=x>>(uint(b)%32)
z=int32(uint32(c)>>(uint(j)%32))-t
A=z>>(uint(b)%32)
B=c&a-q
C=B>>(uint(b)%32)
D=int32(uint32(c)>>(uint(k)%32))&a-w
E=D>>(uint(b)%32)
l=16
F=int32(uint32(g)>>(uint(l)%32))&a
G=int32(uint32(c)>>(uint(l)%32))&a-F
H=G>>(uint(b)%32)
I=int32(uint32(d)>>(uint(l)%32))&a-F
J=I>>(uint(b)%32)
if r^s-s+(u^v-v)+(x^y-y)-(z^A-A+(B^C-C)+(D^E-E)+(G^H-H))+(I^J-J)<=0{n=c
}else{n=d
}
o=4
K=h+o
L= *(*int32)(unsafe.Add(e,uint32(K)))
N= -16711936
O=16711935
*(*int32)(unsafe.Add(e,uint32(i)))=(L|16711680-n&N)&N|(L|65280-n&O)&O
P=p-1
if P!=0{h=K
f=f+o
p=P
i=i+o
continue
}
break
break
}
}else{}
return
}
func Fn30087(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,h,d,i,j,e,f,k,l,n,o,p,g,q,r int32
var s,t,u int32
if 0<l2{c=l0-4
b=l1
h=l2
d=l3
for{i= *_i32(a,uint32(b)+4)
j= *_i32(a,uint32(b))
e=1
f=2139062143
k=int32(uint32(i^j)>>(uint(e)%32))&f+i&j
l= *_i32(a,uint32(b-4))
n= *_i32(a,uint32(c))
o=int32(uint32(l^n)>>(uint(e)%32))&f+n&l
p=int32(uint32(k^o)>>(uint(e)%32))&f+o&k
g=4
q=c+g
r= *_i32(a,uint32(q))
s= -16711936
t=16711935
*_i32(a,uint32(d))=(r|16711680-p&s)&s|(r|65280-p&t)&t
u=h-1
if u!=0{c=q
b=b+g
h=u
d=d+g
continue
}
break
break
}
}else{}
return
}
func Fn30088(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var e,a,f,c,g,h,i,d,j,k,l,n,o int32
if 0<l2{e=l0-4
a=l1
f=l2
c=l3
for{g= *(*int32)(unsafe.Add(b,uint32(a)+4))
h= *(*int32)(unsafe.Add(b,uint32(a)))
i=int32(uint32(g^h)>>1)&2139062143+g&h
d=4
j=e+d
k= *(*int32)(unsafe.Add(b,uint32(j)))
l= -16711936
n=16711935
*(*int32)(unsafe.Add(b,uint32(c)))=(k|16711680-i&l)&l|(k|65280-i&n)&n
o=f-1
if o!=0{e=j
a=a+d
f=o
c=c+d
continue
}
break
break
}
}else{}
return
}
func Fn30089(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var e,a,f,c,g,h,i,d,j,k,l,n,o int32
if 0<l2{e=l0-4
a=l1
f=l2
c=l3
for{g= *(*int32)(unsafe.Add(b,uint32(a)))
h= *(*int32)(unsafe.Add(b,uint32(a-4)))
i=int32(uint32(g^h)>>1)&2139062143+g&h
d=4
j=e+d
k= *(*int32)(unsafe.Add(b,uint32(j)))
l= -16711936
n=16711935
*(*int32)(unsafe.Add(b,uint32(c)))=(k|16711680-i&l)&l|(k|65280-i&n)&n
o=f-1
if o!=0{e=j
a=a+d
f=o
c=c+d
continue
}
break
break
}
}else{}
return
}
func Fn30090(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,f,d,g,h,i,e,j,k,l,n,o int32
if 0<l2{b=l0-4
c=l1
f=l2
d=l3
for{g= *_i32(a,uint32(c))
h= *_i32(a,uint32(b))
i=int32(uint32(g^h)>>1)&2139062143+h&g
e=4
j=b+e
k= *_i32(a,uint32(j))
l= -16711936
n=16711935
*_i32(a,uint32(d))=(k|16711680-i&l)&l|(k|65280-i&n)&n
o=f-1
if o!=0{b=j
c=c+e
f=o
d=d+e
continue
}
break
break
}
}else{}
return
}
func Fn30091(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,f,d,g,h,i,e,j,k,l,n,o int32
if 0<l2{b=l0-4
c=l1
f=l2
d=l3
for{g= *_i32(a,uint32(c-4))
h= *_i32(a,uint32(b))
i=int32(uint32(g^h)>>1)&2139062143+h&g
e=4
j=b+e
k= *_i32(a,uint32(j))
l= -16711936
n=16711935
*_i32(a,uint32(d))=(k|16711680-i&l)&l|(k|65280-i&n)&n
o=f-1
if o!=0{b=j
c=c+e
f=o
d=d+e
continue
}
break
break
}
}else{}
return
}
func Fn30092(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,f,d,g,h,i,j,k,l,n,e,o,p,q,r int32
var s int32
if 0<l2{c=l0-4
b=l1
f=l2
d=l3
for{g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(c))
i=1
j=2139062143
k=int32(uint32(g^h)>>(uint(i)%32))&j+h&g
l= *_i32(a,uint32(b))
n=int32(uint32(k^l)>>(uint(i)%32))&j+k&l
e=4
o=c+e
p= *_i32(a,uint32(o))
q= -16711936
r=16711935
*_i32(a,uint32(d))=(p|16711680-n&q)&q|(p|65280-n&r)&r
s=f-1
if s!=0{c=o
b=b+e
f=s
d=d+e
continue
}
break
break
}
}else{}
return
}
func Fn30093(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){d:=m.M
var e,a,f,b,g,c,h,i,j,k,l int32
if 0<l2{e=l0-4
a=l1
f=l2
b=l3
for{g= *(*int32)(unsafe.Add(d,uint32(a-4)))
c=4
h=e+c
i= *(*int32)(unsafe.Add(d,uint32(h)))
j= -16711936
k=16711935
*(*int32)(unsafe.Add(d,uint32(b)))=(i|16711680-g&j)&j|(i|65280-g&k)&k
l=f-1
if l!=0{e=h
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
func Fn30198(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{b:=m.M
var h,i,c,d,a,j,s,t,e,u,f,k,l,n,o,g int32
var p int32
var q,r int64
if l3<=0{return 0
}
h= -1
i=int32(int64(h<<(uint(l4)%32))^int64(h))
c=l0
d=l1
a=l2
j=l3
q=0
for{s=int32(*(*uint16)(unsafe.Add(b,uint32(c))))
t=int32(*(*uint16)(unsafe.Add(b,uint32(d))))
e=s-t
u=int32(*(*uint16)(unsafe.Add(b,uint32(a))))
f=e+u
if f<i{k=f
}else{k=i
}
l=0
if l<=f{n=k
}else{n=l
}
*(*uint16)(unsafe.Add(b,uint32(a)))=uint16(n)
o=e>>31
r=q+base.I64_extend_i32_u(e^o-o)
g=2
p=j-1
if p!=0{c=c+g
d=d+g
a=a+g
j=p
q=r
continue
}
break
break
}
return r
}
func Fn30206(m*base.Module,l0 int32,l1 int32,l2 int32){e:=m.M
var a,b,f,c,g,h,i,d,j,k int32
if 0<l2{a=l0
b=l1
f=l2
for{c= *(*int32)(unsafe.Add(e,uint32(a)))
if uint32(c)<=4278190079{g=256-int32(uint32(c)>>24)
h= *(*int32)(unsafe.Add(e,uint32(b)))
i=8
d=16711935
*(*int32)(unsafe.Add(e,uint32(a)))=c+g*(int32(uint32(h)>>(uint(i)%32))&d)&-16711936+int32(uint32(h&d*g)>>(uint(i)%32))&d
}else{}
j=4
k=f-1
if k!=0{a=a+j
b=b+j
f=k
continue
}
break
break
}
}else{}
return
}
func Fn30276(m*base.Module,l0 int32,l1 int32,l2 int32){f:=m.M
var g,c,b,a,h,d,i,n,j,k,o,e,l int32
g=0
c=l0
b=g
for{a= *(*int32)(unsafe.Add(f,uint32(l1+b)))
h=a>>1
d= *(*int32)(unsafe.Add(f,uint32(l2+b)))
if d<0{i=h-d
if a<=i{n=base.I32_div_s(i,a)
j=n
}else{j=g
}
e=0-j
}else{k=h+d
if k<a{e=0
}else{o=base.I32_div_s(k,a)
e=o
}
}
*(*uint16)(unsafe.Add(f,uint32(c)))=uint16(e)
l=b+4
if l!=256{c=c+2
b=l
continue
}
break
break
}
return
}
func Fn30336(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,b,c,d,k,e,l,n,o,f,p,q,r int32
g=l1
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
b= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(b))
d=1
*_i32(a,uint32(b))=c+d
*_u8(a,uint32(c))=uint8(g)
k= *_i32(a,uint32(b)+4)
e=k-d
*_i32(a,uint32(b)+4)=e
if e!=0{goto a
}
l= *_i32(a,uint32(b)+12)
n=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{goto a
}
f= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+20)=24
p= *_i32(a,uint32(f))
m.T0[p].(func(*base.Module,int32))(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
a:r=m.G0
m.G0=r+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
}
func Fn30502(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,b,i,c,j,k,l,n,o,e,p,d,q int32
f=m.G0
g=m.G4
if f-g<65536{base.Wasm_trap_unreachable()
for{}
}else{h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+444)
i= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=0
c= *_i32(a,uint32(l0)+440)
j= *_i32(a,uint32(c)+24)
k=base.I32_div_s(i,int32(8))
*_i32(a,uint32(c)+24)=j+k
l= *_i32(a,uint32(c)+8)
n=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
a=m.M
o=m.ExcPending
if o!=0{return 0
}
if n==0{d=0
}else{e=1
p= *_i32(a,uint32(l0)+416)
if p!=0{d=e
}else{*_i32(a,uint32(b)+16)=0
d=e
}
}
q=m.G0
m.G0=q+32
return d
}
}
func Fn30614(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,j,k,d,l,n,o,p int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0))
if l1<0{goto d
}
l= *_i32(a,uint32(b)+104)
if l1<=l{goto e
}
a:p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:c= *_i32(a,uint32(b)+108)
if c!=0{goto f
}
g:i= *_i32(a,uint32(b)+8)
m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(b)+108)
d=k
h: *_i32(a,uint32(b)+108)=d+1
goto a
f:h= *_i32(a,uint32(b)+104)
if h<3{d=c
goto h
}
goto g
b:return
e:n= *_i32(a,uint32(b)+8)
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto a
goto a
}
func Fn30736(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,c,d,j int32
e=m.G0
f=m.G4
if e-f<65536{base.Wasm_trap_unreachable()
for{}
}else{g=m.G0
m.G0=g-32
*_i32(a,uint32(l0)+16)=19629
*_i32(a,uint32(l0)+12)=19630
*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=1035087118416
h= *_i32(a,uint32(l1)+4)
b=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l1,964)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if b==0{*_i32(a,uint32(l0)+20)=b
d=64
}else{c=0
base.MemoryFill(m,b,c,int32(964))
*_i32(a,uint32(l0)+20)=b
d=c
}
j=m.G0
m.G0=j+32
return d
}
}
func Fn30739(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,c,d,j int32
e=m.G0
f=m.G4
if e-f<65536{base.Wasm_trap_unreachable()
for{}
}else{g=m.G0
m.G0=g-32
*_i32(a,uint32(l0)+16)=19631
*_i32(a,uint32(l0)+12)=19632
*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=1035087118416
h= *_i32(a,uint32(l1)+4)
b=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l1,964)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if b==0{*_i32(a,uint32(l0)+20)=b
d=64
}else{c=0
base.MemoryFill(m,b,c,int32(964))
*_i32(a,uint32(l0)+20)=b
d=c
}
j=m.G0
m.G0=j+32
return d
}
}
func Fn30762(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,o,c,d,f,e,g,h int32
var i,b,j,k,l,n,p int64
_=o
a=0
i=base.I64_extend_i32_s(l2)
o=base.B2i32(l2<a)
if l2<a{b=0-i
}else{b=i
}
if b==0{c=2147483647
}else{j=base.I64_extend_i32_s(l1)
if l1<0{k=0-j
}else{k=j
}
l=base.I64_extend_i32_s(l0)
if l0<0{n=0-l
}else{n=l
}
p=base.I64_div_u_s(k*n+int64(uint64(b)>>1),b)
c=base.I32_wrap_i64(p)
}
d=0
f=l0>>31|1
if l1<d{e=d-f
}else{e=f
}
if l2<a{g=d-e
}else{g=e
}
if g<0{h=a-c
}else{h=c
}
return h
}
func Fn30782(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,O,P,r,Q,s,R,S,T,t,U,V,W,b,X,l int32
var c,u,v,Y,d,Z,aa,w,x,f,ab,y,z,n,o,A int32
var p,g,B,ac,e,C,ad int32
var h,D,E,F,ae,G,H,af,q,ag,I,i,j,k,ah,J int64
var ai,K,aj,L int64
_=ab
N=m.G0
O=m.G4
if N-O<65536{goto b
}
P=m.G0
m.G0=P-32
r=35
if l0==0{e=r
goto a
}
Q=int32(*_u8(a,uint32(l0)+8))
if Q&2==0{e=r
goto a
}
s=6
if l1<0{e=s
goto a
}
R= *_i32(a,uint32(l0)+28)
if R<=l1{e=s
goto a
}
S= *_i32(a,uint32(l0)+96)
T= *_i32(a,uint32(S)+12)
t= *_i32(a,uint32(T)+92)
if t!=0{goto c
}
b= *_i32(a,uint32(l0)+88)
X= *_i32(a,uint32(l0)+32)
l=X+l1<<4
c= *_i32(a,uint32(l)+8)
u=32
v=6
Y=int32(uint32(c+u)>>(uint(v)%32))
*_u16(a,uint32(b)+12)=uint16(Y)
d= *_i32(a,uint32(l)+12)
Z=int32(uint32(d+u)>>(uint(v)%32))
*_u16(a,uint32(b)+14)=uint16(Z)
aa=int32(*_u8(a,uint32(l0)+8))
if aa&1!=0{goto d
}
*_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=281474976776192
ac=int32(*_i16(a,uint32(l)))
*_i32(a,uint32(b)+32)=ac<<6
*_i32(a,uint32(b)+36)=c
e:e=0
a:C=e
f:ad=m.G0
m.G0=ad+32
return C
b:base.Wasm_trap_unreachable()
for{}
c:U= *_i32(a,uint32(l0)+88)
V=m.T0[t].(func(*base.Module,int32,int32)int32)(m,U,l1)
a=m.M
W=m.ExcPending
if W==0{C=V
goto f
}
return 0
d:h=int64(*_u16(a,uint32(l0)+68))
if h==0{goto g
}
f=0
D=int64(uint64(h)>>1)
E=base.I64_extend_i32_s(c)
ab=base.B2i32(c<f)
if c<f{goto h
}
F=E
i:ae=base.I64_div_u_s(D|F<<16,h)
y=base.I32_wrap_i64(ae)
if c<f{goto j
}
z=y
k:G=base.I64_extend_i32_s(d)
if d<0{goto l
}
H=G
m:af=base.I64_div_u_s(D|H<<16,h)
n=z
o=base.I32_wrap_i64(af)
A=int32(uint32(d)>>31)
n: *_i32(a,uint32(b)+16)=n
if A!=0{goto o
}
p=o
p: *_i32(a,uint32(b)+20)=p
q=base.I64_extend_i32_s(p)
ag=int64(*_i16(a,uint32(l0)+72))
I=q*ag
i=63
j=32768
k=16
g= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(I+I>>(uint(i)%64)+j)>>(uint(k)%64)))&g
ah=int64(*_i16(a,uint32(l0)+70))
J=ah*q
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(J+J>>(uint(i)%64)+j)>>(uint(k)%64)))+63)&g
ai=int64(*_i16(a,uint32(l0)+74))
K=ai*q
B=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(K+K>>(uint(i)%64)+j)>>(uint(k)%64)))+B)&g
aj=int64(*_i16(a,uint32(l0)+76))
L=aj*base.I64_extend_i32_s(n)
*_i32(a,uint32(b)+36)=(base.I32_wrap_i64(int64(uint64(L+L>>(uint(i)%64)+j)>>(uint(k)%64)))+B)&g
goto e
g:w=2147483647
if c<0{goto q
}
x=w
r:n=x
o=w
A=int32(uint32(d)>>31)
goto n
q:x= -2147483647
goto r
h:F=0-E
goto i
j:z=f-y
goto k
l:H=0-G
goto m
o:p=0-o
goto p
}
func Fn30784(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var l,a,c,d,e,f,g,h,i,j,k,n,o int32
l=m.G0
a=l-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
if l2!=0{c=l2
}else{c=l3
}
if c!=0{d=c
}else{d=72
}
*(*int32)(unsafe.Add(b,uint32(a)+24))=d
if l3!=0{e=l3
}else{e=l2
}
if l2!=0{f=e
}else{f=l3
}
if c!=0{g=f
}else{g=72
}
*(*int32)(unsafe.Add(b,uint32(a)+28))=g
h=64
if l1<=h{i=h
}else{i=l1
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=i
j=64
if l1<=j{k=j
}else{k=l1
}
*(*int32)(unsafe.Add(b,uint32(a)+20))=k
n=Fn30783(m,l0,a+12)
b=m.M
o=m.ExcPending
if o!=0{return 0
}
m.G0=a+32
return n
}
func Fn30816(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var d,e,i,j,f,a,k,b,g,h int32
d= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if uint32(l1)<uint32(d){goto b
}
h=85
c:return h
b:e= *(*int32)(unsafe.Add(c,uint32(l0)+20))
if e!=0{goto d
}
f=d-l1
if uint32(f)<uint32(l3){goto e
}
a=l3
f:if l3==0{b=a
goto a
}
if a==0{b=a
goto a
}
k= *(*int32)(unsafe.Add(c,uint32(l0)))
base.MemoryCopy(m,l2,k+l1,a)
b=a
a: *(*int32)(unsafe.Add(c,uint32(l0)+8))=l1+b
if uint32(b)<uint32(l3){goto g
}
g=0
h:h=g
goto c
d:i=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
c=m.M
j=m.ExcPending
if j==0{b=i
goto a
}
return 0
e:a=f
goto f
g:g=85
goto h
}
func Fn30839(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var g,h,i,j,d,k,e,f,a,b,l int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
if 0<l2{goto c
}
if l2!=0{goto d
}
f=0
e:a=0
b=f
f:if l2==0{goto a
}
if l1==0{goto a
}
if b!=0{goto a
}
if l2==0{goto a
}
base.MemoryCopy(m,a,l1,l2)
a: *(*int32)(unsafe.Add(c,uint32(l3)))=b
l=m.G0
m.G0=l+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:j= *(*int32)(unsafe.Add(c,uint32(l0)+4))
d=m.T0[j].(func(*base.Module,int32,int32)int32)(m,l0,l2)
c=m.M
k=m.ExcPending
if k!=0{goto g
}
if d!=0{goto h
}
e=64
i:a=d
b=e
goto f
g:return 0
h:e=0
goto i
d:f=6
goto e
}
func Fn30869(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,i,e,j,u,v,k,g,c,f,l,n,h,o int32
var w,x,y,p,d,z,q,A,B,C,b,D int32
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
m.G0=t-32
if l1==0{goto c
}
i= *(*int32)(unsafe.Add(a,_consts[230]))
if i==0{goto c
}
e=25724308
j=i
e:u=Fn37990(m,j,l1)
a=m.M
if u==0{goto f
}
k= *_i32(a,uint32(e+4))
if k!=0{e=e+8
j=k
goto e
}
c:g=0
g:if g!=0{b=g
goto a
}
c=0
if l0==c{b=c
goto a
}
f= *_i32(a,uint32(l0)+4)
if f==0{b=c
goto a
}
if f==0{goto h
}
l= *_i32(a,uint32(f)+16)
if l==0{goto i
}
n=f+20
h=n
j:o= *_i32(a,uint32(h))
w= *_i32(a,uint32(o))
x= *_i32(a,uint32(w)+8)
y=Fn37990(m,x,8482298)
a=m.M
if y==0{goto k
}
p=h+4
if uint32(p)<uint32(n+l<<2){h=p
goto j
}
d=0
b:if d==0{b=c
goto a
}
z= *_i32(a,uint32(d))
q= *_i32(a,uint32(z)+20)
if q==0{b=c
goto a
}
A= *_i32(a,uint32(q)+16)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
C=m.ExcPending
if C!=0{goto l
}
b=B
a:D=m.G0
m.G0=D+32
return b
d:base.Wasm_trap_unreachable()
for{}
f:v= *_i32(a,uint32(e))
g=v
goto g
h:d=0
goto b
i:d=0
goto b
k:d=o
goto b
l:return 0
}
func Fn30895(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,N,c,O,b,P,l,d,s,t,Q,e,R,S,u int32
var v,f,T,w,x,n,o,y,p,g,z,U,V,W,X,A int32
var Y,q,Z int32
var h,B,C,D,aa,E,F,ab,r,ac,G,i,j,k,ad,H int64
var ae,I,af,J int64
_,_=T,V
K=m.G0
L=m.G4
if K-L<65536{goto b
}
N=m.G0
m.G0=N-32
*_i32(a,uint32(l0)+100)=l1
c= *_i32(a,uint32(l0))
O=int32(*_u8(a,uint32(c)+8))
if O&1!=0{goto c
}
W= *_i32(a,uint32(c)+580)
X= *_i32(a,uint32(W)+116)
A=m.T0[X].(func(*base.Module,int32,int32,int32)int32)(m,c,l1,l0+12)
a=m.M
Y=m.ExcPending
if Y!=0{goto d
}
if A==0{goto e
}
*_i32(a,uint32(l0)+100)= -1
q=A
a:Z=m.G0
m.G0=Z+32
return q
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(c)+88)
P= *_i32(a,uint32(c)+32)
l=P+l1<<4
d= *_i32(a,uint32(l)+8)
s=32
t=6
Q=int32(uint32(d+s)>>(uint(t)%32))
*_u16(a,uint32(b)+12)=uint16(Q)
e= *_i32(a,uint32(l)+12)
R=int32(uint32(e+s)>>(uint(t)%32))
*_u16(a,uint32(b)+14)=uint16(R)
S=int32(*_u8(a,uint32(c)+8))
if S&1!=0{goto f
}
*_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=281474976776192
U=int32(*_i16(a,uint32(l)))
*_i32(a,uint32(b)+32)=U<<6
*_i32(a,uint32(b)+36)=d
g:V=Fn30894(m,l0)
a=m.M
q=0
goto a
f:h=int64(*_u16(a,uint32(c)+68))
if h==0{goto h
}
f=0
B=int64(uint64(h)>>1)
C=base.I64_extend_i32_s(d)
T=base.B2i32(d<f)
if d<f{goto i
}
D=C
j:aa=base.I64_div_u_s(B|D<<16,h)
w=base.I32_wrap_i64(aa)
if d<f{goto k
}
x=w
l:E=base.I64_extend_i32_s(e)
if e<0{goto m
}
F=E
n:ab=base.I64_div_u_s(B|F<<16,h)
n=x
o=base.I32_wrap_i64(ab)
y=int32(uint32(e)>>31)
o: *_i32(a,uint32(b)+16)=n
if y!=0{goto p
}
p=o
q: *_i32(a,uint32(b)+20)=p
r=base.I64_extend_i32_s(p)
ac=int64(*_i16(a,uint32(c)+72))
G=r*ac
i=63
j=32768
k=16
g= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(G+G>>(uint(i)%64)+j)>>(uint(k)%64)))&g
ad=int64(*_i16(a,uint32(c)+70))
H=ad*r
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(H+H>>(uint(i)%64)+j)>>(uint(k)%64)))+63)&g
ae=int64(*_i16(a,uint32(c)+74))
I=ae*r
z=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(I+I>>(uint(i)%64)+j)>>(uint(k)%64)))+z)&g
af=int64(*_i16(a,uint32(c)+76))
J=af*base.I64_extend_i32_s(n)
*_i32(a,uint32(b)+36)=(base.I32_wrap_i64(int64(uint64(J+J>>(uint(i)%64)+j)>>(uint(k)%64)))+z)&g
goto g
h:u=2147483647
if d<0{goto r
}
v=u
s:n=v
o=u
y=int32(uint32(e)>>31)
goto o
r:v= -2147483647
goto s
i:D=0-C
goto j
k:x=f-w
goto l
m:F=0-E
goto n
p:p=0-o
goto q
d:return 0
e:q=0
goto a
}
func Fn30923(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,e,f,g,h,c,d int32
b= *_i32(a,uint32(l0)+784)
if b!=0{goto b
}
if l1!=0{goto c
}
d:if l2!=0{goto e
}
f:c=0
if l4==c{goto a
}
d=c
g: *_i32(a,uint32(l4))=d
a:return 0
b:if l1!=0{goto h
}
i:if l2!=0{goto j
}
k:if l3!=0{goto l
}
m:if l4==0{goto a
}
h= *_i32(a,uint32(b)+12)
d=h
goto g
h:e= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=e
goto i
j:f= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l2))=f
goto k
l:g= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l3))=g
goto m
c: *_i32(a,uint32(l1))=0
goto d
e: *_i32(a,uint32(l2))=0
goto f
}
func Fn30959(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,h,c,i,d,j,e,k int32
var f,g int64
b= *_i32(a,uint32(l0)+468)
if b!=0{h= *_i32(a,uint32(l1)+4)
c=h+l2<<3
i= *_i32(a,uint32(c))
f=base.I64_extend_i32_s(b)*base.I64_extend_i32_s(l3)
*_i32(a,uint32(c))=i+base.I32_wrap_i64(int64(uint64(f+f>>63+32768)>>16))
}else{}
d= *_i32(a,uint32(l0)+472)
if d!=0{j= *_i32(a,uint32(l1)+4)
e=j+l2<<3
k= *_i32(a,uint32(e)+4)
g=base.I64_extend_i32_s(d)*base.I64_extend_i32_s(l3)
*_i32(a,uint32(e)+4)=k+base.I32_wrap_i64(int64(uint64(g+g>>63+32768)>>16))
}else{}
return
}
func Fn30982(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,o,y,i,j,c,z,A,B,p,q,k,b,l,d,r int32
var n,s,t,e,f,u,v,C,w,x,g int32
h=0
if 65535<uint32(l1){g=h
goto a
}
o= *_i32(a,uint32(l2)+288)
if o<=0{g=h
goto a
}
y= *_i32(a,uint32(l2)+292)
i=y
j=h
d:c= *_i32(a,uint32(i))
if c==0{goto b
}
z=int32(*_u8(a,uint32(c)))
A=int32(*_u8(a,uint32(l0)))
if z!=A{goto b
}
B=Fn37997(m,c)
a=m.M
if B!=l1{goto b
}
if l1==0{goto e
}
p=int32(*_u8(a,uint32(c)))
if p==0{goto f
}
q=1
k=c+q
b=l0
l=l1-q
d=p
g:r=int32(*_u8(a,uint32(b)))
if d!=r{e=b
f=d
goto c
}
if r==0{e=b
f=d
goto c
}
if l==0{e=b
f=d
goto c
}
n=1
s=b+n
t=int32(*_u8(a,uint32(k)))
if t!=0{k=k+n
b=s
l=l-n
d=t
goto g
}
e=s
f=0
c:u=e
v=f
h:C=int32(*_u8(a,uint32(u)))
w=v-C
i:if w==0{g=j
goto a
}
b:x=j+1
if o!=x{i=i+4
j=x
goto d
}
g=0
a:return g
e:w=0
goto i
f:u=l0
v=0
goto h
}
func Fn31037(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,b,h,c,i,j,k,l,n,o,p,q,r,s int32
var d int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+128)
c= *_i32(a,uint32(h)+52)
if c!=0{goto b
}
q= *_i32(a,uint32(l0)+760)
r=Fn31039(m,q+1204,l1,l2,l3)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
d=r
d:m.G0=b+16
return d
a:base.Wasm_trap_unreachable()
for{}
b:i= *_i32(a,uint32(c)+4)
j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j))
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,i,l1,b+8)
a=m.M
n=m.ExcPending
if n==0{o= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l2))=o
p= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l3))=p
d=l
goto d
}
c:return 0
}
func Fn31038(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,b,h,c,i,j,k,l,n,d,o,p,q int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+128)
c= *_i32(a,uint32(h)+52)
if c!=0{goto c
}
d= *_i32(a,uint32(l0)+760)
o= *_i32(a,uint32(d)+1236)
if o!=0{goto a
}
p= *_i32(a,uint32(d)+1204)
Fn30820(m,p,l1)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
a:m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(b)+12)=l2
i= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+8)=i
j= *_i32(a,uint32(c)+4)
k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32,int32))(m,j,b+8)
a=m.M
n=m.ExcPending
if n==0{goto a
}
d:return
}
func Fn31134(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,h,b,i,j,c,f,k,g,l,n,o,d int32
e=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=e
i= *_i32(a,uint32(l2)+80)
if i!=0{d=e
goto a
}
j= *_i32(a,uint32(l2))
c=l1-l0
f=Fn30775(m,j,c+1,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(l2)+80)=f
g= *_i32(a,uint32(b)+12)
if g!=0{d=g
goto a
}
if c!=0{goto c
}
d:l= *_i32(a,uint32(l2)+80)
n=0
*_u8(a,uint32(l+c))=uint8(n)
o= *_i32(a,uint32(b)+12)
d=o
a:m.G0=b+16
return d
b:return 0
c:base.MemoryCopy(m,f,l0,c)
goto d
}
func Fn31287(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,j,c,k,d,e,l,n,f,o,b,p int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+556)
c=m.T0[j].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1886352244,l1,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if c!=0{b=c
goto a
}
d=l0+492
e=Fn30831(m,l1,25741584,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if e!=0{b=e
goto a
}
n= *_i32(a,uint32(d))
f=base.I32_rotl(n-65536,int32(20))
if 32<uint32(f){b=154
goto a
}
o=int32(*_u8(a,uint32(f)+uint32(_consts[231])))
b=o
a:p=m.G0
m.G0=p+32
return b
c:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn31311(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,c,i,j,k,l,n,o,p int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+928)
if b!=0{goto c
}
d:p=m.G0
m.G0=p+32
return
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(l0)+100)
h= *_i32(a,uint32(l0)+104)
c= *_i32(a,uint32(l0)+588)
i= *_i32(a,uint32(c)+64)
m.T0[i].(func(*base.Module,int32,int32))(m,l0,b+68)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(c)+60)
m.T0[k].(func(*base.Module,int32,int32))(m,l0,b+40)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn30820(m,h,b+80)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn30730(m,g,b)
a=m.M
o=m.ExcPending
if o==0{goto d
}
a:return
}
func Fn31319(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,h,i,j,f,k,l,n,g,e,o,c int32
d=0
b= *_i32(a,uint32(l2))
h= *_i32(a,uint32(l0)+36)
if uint32(b)<uint32(h){c=d
}else{i= *_i32(a,uint32(l0)+80)
j= *_i32(a,uint32(l0)+84)
f=i+j
if uint32(f-4)<uint32(b){c=d
}else{*_i32(a,uint32(l2))=b+3
k=int32(*_u8(a,uint32(b)+2))
l=int32(*_u8(a,uint32(b)+1))
n=int32(*_u8(a,uint32(b)))
g=k|(l<<8|n<<16)
if g==0{c=d
}else{e=l1+g
if uint32(f)<=uint32(e){c=d
}else{o= *_i32(a,uint32(l0)+36)
if uint32(e)<uint32(o){c=d
}else{*_i32(a,uint32(l3))=e
c=1
}
}
}
}
}
return c
}
func Fn31341(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,c,h,d,e int32
switch l1{case 0:goto a
case 1:goto b
case 2:goto c
case 3:goto d
case 4:goto e
case 5:goto f
case 6:goto g
default:e=0
}
h:return e
g:h= *_i32(a,uint32(l0)+620)
if h!=0{goto i
}
d=0
j:e=d
goto h
b:return l0+268
f:return l0+492
c:g=int32(*_u16(a,uint32(l0)+388))
if g!=65535{goto k
}
c=0
l:return c
e:f=int32(*_u8(a,uint32(l0)+305))
if f!=0{goto m
}
b=0
n:return b
d:return l0+216
a:return l0+160
m:b=l0+308
goto n
k:c=l0+388
goto l
i:d=l0+620
goto j
}
func Fn31360(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l int64
var n,e,b,f,g,h,i,o,c,d,j int32
_=o
*_i32(a,uint32(l0)+2756)=l1
k= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(l0)+4)=k
l= *_i64(a,uint32(l1)+500)
*_i64(a,uint32(l0)+12)=l
n= *_i32(a,uint32(l1)+28)
e=4
*_i32(a,uint32(l0)+2748)=n|e
b= *_i32(a,uint32(l1)+24)
f=2
g=base.B2i32(b&-2==f)
h=g|f
if b==e{i=h
}else{i=g
}
o=base.B2i32(b==2)
if b==2{c=h
}else{c=i
}
if b&-3==1{d=c
}else{d=c|4
}
if b==2{j=d|8
}else{j=d
}
*_i32(a,uint32(l0)+2752)=j
return 0
}
func Fn31478(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,i,b,f,c,j,g,k,d int32
var h,l int64
e=0
i=m.G0
b=i-16
m.G0=b
f= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+12)=e
if f==e{goto b
}
c=Fn30775(m,f,16,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
g= *_i32(a,uint32(b)+12)
if g!=0{d=g
goto a
}
h=0
*_i64(a,uint32(c)+8)=h
*_i64(a,uint32(c))=h
l= *_i64(a,uint32(l0))
*_i64(a,uint32(c))=l
k= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c)+12)=k
*_i32(a,uint32(l1)+4)=c
d=0
a:m.G0=b+16
return d
b:d=6
goto a
c:return 0
}
func Fn31545(m*base.Module,l0 int32)int32{a:=m.M
var b,i,c,j,k,l,d,n,e,o,f,p,q,r,g,h int32
b= *_i32(a,uint32(l0)+20)
i=int32(*_u8(a,uint32(l0)+65))
if i!=0{goto a
}
b:r=int32(*_u16(a,uint32(b)))
g=r+1
c: *_u16(a,uint32(b))=uint16(g)
h=0
d:return h
a:c= *_i32(a,uint32(l0)+12)
j=int32(*_u16(a,uint32(c)+56))
k=int32(*_u16(a,uint32(c)+20))
l= *_i32(a,uint32(c)+8)
if uint32(l)<=uint32(j+k){goto e
}
f:e=int32(*_u16(a,uint32(b)))
if e==0{g=1
goto c
}
o= *_i32(a,uint32(b)+12)
f=1
p=int32(*_u16(a,uint32(b)+2))
q=p-f
*_u16(a,uint32(o+e<<(uint(f)%32)-2))=uint16(q)
goto b
e:d=Fn30733(m,c,0,1)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
if d!=0{h=d
goto d
}
goto f
g:return 0
}
func Fn31574(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,f,d,e,i,g,b,j,c int32
h= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+8)
if uint32((h-f)>>3)<=uint32(l1){goto b
}
g=f+l1<<3
b= *_i32(a,uint32(g))
j= *_i32(a,uint32(g)+4)
switch j-1{case 0:goto c
case 1:goto d
default:c=b
}
a:return c
b:d=0
e= *_i32(a,uint32(l0)+4)
if e==d{c=d
goto a
}
i= *_i32(a,uint32(e))
if i!=0{c=d
goto a
}
*_i32(a,uint32(e))=130
return 0
c:c=(b+b>>31- -8192)>>14
goto a
d:return b<<16
}
func Fn31575(m*base.Module,l0 int32)int32{a:=m.M
var c,i,d,e,j,k,f,g,l,h,n,b int32
c= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+8)
if c==i{goto b
}
k= *_i32(a,uint32(c-4))
if k!=2{goto c
}
h=c-8
*_i32(a,uint32(l0)+12)=h
n= *_i32(a,uint32(h))
b=n
a:return b
b:d=0
e= *_i32(a,uint32(l0)+4)
if e==d{b=d
goto a
}
j= *_i32(a,uint32(e))
if j!=0{b=d
goto a
}
*_i32(a,uint32(e))=161
return 0
c:f=0
g= *_i32(a,uint32(l0)+4)
if g==f{b=f
goto a
}
l= *_i32(a,uint32(g))
if l!=0{b=f
goto a
}
*_i32(a,uint32(g))=160
return 0
}
func Fn31576(m*base.Module,l0 int32)int32{a:=m.M
var f,d,h,e,i,g,b,j,c int32
f=0
d= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(l0)+8)
if d==h{goto b
}
g=d-8
*_i32(a,uint32(l0)+12)=g
b= *_i32(a,uint32(g))
j= *_i32(a,uint32(d-4))
switch j-1{case 0:goto c
case 1:goto d
default:c=b
}
a:return c
b:e= *_i32(a,uint32(l0)+4)
if e==0{c=f
goto a
}
i= *_i32(a,uint32(e))
if i!=0{c=f
goto a
}
*_i32(a,uint32(e))=161
return 0
c:c=(b+b>>31- -8192)>>14
goto a
d:return b<<16
}
func Fn31743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,i,b,e,j,c,k,l,n,o,p,d,q,r,s int32
var t,u,f int32
_,_,_=o,r,t
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-48
m.G0=b
e=0
j= *_i32(a,uint32(l3))
if j<=e{goto d
}
f=e
e:m.G0=b+48
return f
c:base.Wasm_trap_unreachable()
for{}
d:c=Fn34399(m,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l)+44)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l1,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=Fn34278(m,256)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=0{goto f
}
*_i32(a,uint32(l3))=7
b:t=Fn34397(m,c)
a=m.M
u=m.ExcPending
if u==0{f=d
goto e
}
a:return 0
f:r=Fn32112(m,d,c,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn31778(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,g,h,i,j,k,l,c,n,o,p,d int32
e= *_i32(a,uint32(l3))
if 0<e{goto c
}
b=l2
d:if b<l1{goto e
}
f=Fn31796(m,l0,b,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn31771(m,l0,base.F64_convert_i32_s(b+25),1,l3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn31796(m,l0,h,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f==j{goto f
}
b:c=0
n=Fn31771(m,l0,base.F64_convert_i32_s(b-25),c,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l3))
if p<=0{b=n
goto d
}
d=c
g:return d
c:return 0
e:return 0
a:return 0
f:l= *_i32(a,uint32(l3))
if l<=0{d=1
goto g
}
goto b
goto b
}
func Fn31940(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,d,h,i,j,k,l,n,o int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
b=g-16
m.G0=b
if l1==0{goto a
}
c= *_i32(a,uint32(l0)+112)
if c!=0{goto d
}
l= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32))(m,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(c)+744)
if d!=0{goto e
}
f: *_i32(a,uint32(c)+744)=l1
*_i32(a,uint32(b)+12)=0
Fn31908(m,l0,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
e:h= *_i32(a,uint32(d))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,d)
a=m.M
j=m.ExcPending
if j==0{goto f
}
b:return
}
func Fn31943(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,d,h,i,j,k,l,n,o int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
b=g-16
m.G0=b
c= *_i32(a,uint32(l0)+112)
if c!=0{goto d
}
if l1==0{goto a
}
l= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32))(m,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(c)+40)
if d!=0{goto e
}
f: *_i32(a,uint32(c)+40)=l1
*_i32(a,uint32(b)+12)=0
Fn31908(m,l0,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
e:h= *_i32(a,uint32(d))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,d)
a=m.M
j=m.ExcPending
if j==0{goto f
}
b:return
}
func Fn32013(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,c,l,n,o,p,q,r int32
var s int32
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
Fn33742(m,l0)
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
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{goto e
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
func Fn32176(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{g:=m.M
var o,a,b,h,p,i,q,c,j,d,r,s,e,k,f,l int32
var n int32
o=m.G0
a=o-16
m.G0=a
*(*int32)(unsafe.Add(g,uint32(a)+12))=l2
if 12<=uint32(l2){b=12
h=a+b
if 0<=l2{p=base.I32_div_s(l2,b)
c=p
}else{i=1
q=base.I32_div_s(l2+i,b)
c=q-i
}
if h!=0{*(*int32)(unsafe.Add(g,uint32(h)))=l2-b*c
}else{}
j=c+l1
}else{j=l1
}
d=j+78
if d&3!=0{e=0
}else{r=base.I32_rem_s(d,int32(100))
if r!=0{e=1
}else{s=base.I32_rem_s(d,int32(400))
e=base.B2i32(s==0)
}
}
k= *(*int32)(unsafe.Add(g,uint32(a)+12))
m.G0=a+16
if uint32(k-1)<5{f=31
}else{f=30
}
if k!=0{l=f
}else{l=31
}
if e!=0{n=l
}else{n=f
}
return n
}
func Fn32199(m*base.Module,l0 int32,l1 int32)int32{l:=m.M
var a,n,b,o,c,d,e,f,g,h,i,j,k int32
a=Fn31686(m,l0,19,l1)
l=m.M
n=m.ExcPending
if n!=0{return 0
}
b=0
o= *(*int32)(unsafe.Add(l,uint32(l1)))
if o<=b{if 1397<=a{c=a-1397
d=67
e=base.I32_div_u_s(c,d)
if 32<uint32(c-e*d){f= -1
}else{f=0
}
j=f-e<<1
}else{g=1396-a
h=67
i=base.I32_div_u_s(g,h)
j=i<<1-base.B2i32(uint32(g-i*h)<34)+2
}
k=j+a+579
}else{k=b
}
return k
}
func Fn32236(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,c,d,h,i,b,e,f int32
g= *_i32(a,uint32(l3))
if g<=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0)+8)
if l1<c{goto a
}
d=l1-c
h= *_i32(a,uint32(l0)+4)
if h<=d{goto a
}
i= *_i32(a,uint32(l0))
b= *_i32(a,uint32(i+d<<2))
if b==0{goto a
}
e=255
*_i32(a,uint32(l2)+8)=b&e
*_i32(a,uint32(l2)+4)=int32(uint32(b)>>8)&e
if b== -2147483391{goto d
}
f=b>>16
e: *_i32(a,uint32(l2))=f
return
a: *_i32(a,uint32(l3))=1
goto c
d:f= -1
goto e
}
func Fn32306(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,h,i,j,b,k,l,n,o,c,p int32
_=i
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25852212
g=Fn32037(m,l0+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+104)=0
if l0!=l1{goto c
}
d:p=m.G0
m.G0=p+32
return l0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:i=Fn32041(m,g,l1+8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b= *_i32(a,uint32(l1)+104)
if b!=0{goto e
}
c=0
f: *_i32(a,uint32(l0)+104)=c
goto d
e:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+12)
n=m.T0[l].(func(*base.Module,int32)int32)(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=n
goto f
}
func Fn32520(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,h,i,j,c,b int32
d=int32(*_u8(a,uint32(l0)))
switch d-100{case 0:goto c
default:case 3:goto d
case 12:goto e
}
a:j= *_i32(a,uint32(l1))
if 0<j{b=5
goto b
}
c=Fn33533(m,l0)
a=m.M
if 0<=c{b=c
goto b
}
*_i32(a,uint32(l1))=1
b=5
b:return b
e:g=int32(*_u8(a,uint32(l0)+1))
if g!=101{goto a
}
h=int32(*_u8(a,uint32(l0)+2))
if h!=114{goto a
}
i=int32(*_u8(a,uint32(l0)+3))
if i!=0{goto a
}
return 9
d:f=Fn37990(m,l0+1,8676787)
a=m.M
if f!=0{goto a
}
return 10
c:e=Fn37990(m,l0+1,8781194)
a=m.M
if e!=0{goto a
}
return 8
}
func Fn32545(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,h,b,g,n,o,i,p,q,r,j,c,e,s,t,u int32
var v,w,d,f,k,x int32
_=q
l=m.G0
h=16
b=l-h
m.G0=b
*_i32(a,uint32(b)+12)=0
g=l1+h
n= *_i32(a,uint32(l1)+24)
o= *_i32(a,uint32(l2<<2)+uint32(_consts[232]))
i=Fn35200(m,g,n,o,b+12,l3)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if i==g{goto e
}
*_i32(a,uint32(b)+8)=i
j=8
c= *_i32(a,uint32(b)+12)
*_u16(a,uint32(l0)+4)=uint16(j)
*_i32(a,uint32(l0))=26254004
e= *_i32(a,uint32(b+j))
if e==0{goto f
}
if c< -1{goto a
}
if 0&base.B2i32(c== -1)!=0{goto a
}
if c== -1{goto g
}
t=int32(*_u16(a,uint32(e+c<<1)))
if t!=0{goto a
}
d=c
f=8
c:if d<=1023{goto h
}
*_i32(a,uint32(l0)+8)=d
k=f| -32
i: *_i32(a,uint32(l0)+16)=e
*_u16(a,uint32(l0)+4)=uint16(k)
*_i32(a,uint32(l0)+12)=d+1
d:x= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=x
j:m.G0=b+16
return
b:return
e:q=Fn35508(m,l0,g,3)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto j
f:s=2
*_u16(a,uint32(l0)+4)=uint16(s)
goto d
g:if c!= -1{d=c
f=8
goto c
}
v=Fn35766(m,e)
a=m.M
w=int32(*_u16(a,uint32(l0)+4))
d=v
f=w
goto c
a:u=1
*_u16(a,uint32(l0)+4)=uint16(u)
*_i64(a,uint32(l0)+12)=0
goto d
h:k=f&31|d<<5
goto i
}
func Fn32652(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
_,_,_,_=b,d,f,k
*_i32(a,uint32(l0)+8)=25858472
*_i32(a,uint32(l0)+4)=25858428
*_i32(a,uint32(l0))=25858376
b=Fn35521(m,l0+264)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+184)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+120)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=int32(*_u8(a,uint32(l0)+72))
if h!=0{goto c
}
b:k=Fn32298(m,l0+44)
a=m.M
l=m.ExcPending
if l==0{return l0
}
a:return 0
c:i= *_i32(a,uint32(l0)+64)
Fn34280(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn32735(m*base.Module,l0 int32){a:=m.M
var f,b,k,g,h,c,i,l,d,n,o,p,e,j,q,r int32
var s,t int32
f=0
b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:return
c:Fn32728(m,b+52)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g= *_i32(a,uint32(b)+4)
if 0<g{goto e
}
f:q=int32(*_u8(a,uint32(b)+16))
if q!=0{goto g
}
b:Fn33742(m,b)
a=m.M
t=m.ExcPending
if t==0{goto d
}
a:return
e:h=g
c=f
i=f
h:l= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(l+c))
if d!=0{goto i
}
e=h
j:j=i+1
if j<e{h=e
c=c+4
i=j
goto h
}
goto f
i:Fn32729(m,d+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn33742(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+4)
e=p
goto j
g:r= *_i32(a,uint32(b)+8)
Fn34280(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn32759(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,k,l,n,f,c,d,e,g,h,i,o,p,q int32
var r,s int64
b=Fn32062(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b))=25861952
if b!=l1{goto b
}
c:return b
a:return 0
b:Fn32063(m,b,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=int32(*_u8(a,uint32(l1)+76))
*_u8(a,uint32(b)+76)=uint8(l)
r= *_i64(a,uint32(l1)+80)
*_i64(a,uint32(b)+80)=r
s= *_i64(a,uint32(l1)+88)
*_i64(a,uint32(b)+88)=s
n=int32(*_u8(a,uint32(l1)+96))
*_u8(a,uint32(b)+96)=uint8(n)
f=98
c=b+f
d=l1+f
e=3
d:g=int32(*_u16(a,uint32(d)))
*_u16(a,uint32(c))=uint16(g)
if g==0{goto e
}
h=2
i=1
if uint32(i)<uint32(e){c=c+h
d=d+h
e=e-i
goto d
}
e:o=0
*_u16(a,uint32(b)+104)=uint16(o)
p=int32(*_u8(a,uint32(l1)+97))
*_u8(a,uint32(b)+97)=uint8(p)
q= *_i32(a,uint32(l1)+108)
*_i32(a,uint32(b)+108)=q
goto c
}
func Fn32782(m*base.Module)int32{a:=m.M
var d,e,f,b,g,h,i,c,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
*(*int32)(unsafe.Add(a,_consts[233]))=0
b= *(*int32)(unsafe.Add(a,_consts[234]))
if b!=0{goto b
}
c: *(*int32)(unsafe.Add(a,_consts[235]))=0
c= *(*int32)(unsafe.Add(a,_consts[236]))
if c!=0{goto d
}
e:k=m.G0
m.G0=k+32
return 1
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{*(*int32)(unsafe.Add(a,_consts[234]))=0
goto c
}
f:return 0
d:Fn35245(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
*(*int32)(unsafe.Add(a,_consts[236]))=0
goto e
}
func Fn32951(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,g,c,h,i,j,k,l,d,n,o,p,q,e int32
var r int64
b=0
f= *_i32(a,uint32(l2))
if f<=b{goto d
}
e=b
e:return e
d:g=int32(*(*uint8)(unsafe.Add(a,_consts[237])))
if g!=0{goto f
}
c=0
g:if l1<c{goto b
}
h=Fn32948(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn35425(m,h,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto c
}
l=int32(*(*uint8)(unsafe.Add(a,_consts[237])))
if l!=0{goto h
}
d=0
i:if l1<=d{goto b
}
n=Fn32948(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35425(m,n,l1-1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto b
}
return 366
c:e=365
goto e
b:r=base.I64_rem_s(base.I64_extend_i32_s(l1)*25+11,int64(33))
if 8<=r{goto c
}
return 366
f:c=1502
goto g
a:return 0
h:d=1502
goto i
}
func Fn33051(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,d,c,f,g,h,i,j,k,l,n,o int32
e=m.G0
b=e-112
m.G0=b
*_i32(a,uint32(b)+8)=l3
d=l0+80
c=Fn34966(m,b+12,b+8,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=g
h=Fn34968(m,c,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto b
}
c:Fn34967(m,c)
a=m.M
o=m.ExcPending
if o==0{m.G0=b+112
return
}
a:return
b:j= *_i32(a,uint32(c)+92)
Fn33053(m,l0,l1,c+24,l2,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn34968(m,c,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto b
}
goto c
goto c
}
func Fn33070(m*base.Module,l0 int32)int32{a:=m.M
var d,b,g,h,i,j,f,c,k,l,n,e,o,p,q,r int32
var s int32
_=r
d= *_i32(a,uint32(l0)+80)
b= *_i32(a,uint32(l0)+84)
if d!=b{goto c
}
c=d
d:if c!=0{goto e
}
f: *_i32(a,uint32(l0)+80)=0
e= *_i32(a,uint32(l0)+92)
if e!=0{goto g
}
b: *_i32(a,uint32(l0)+92)=0
r=Fn35521(m,l0+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return l0
c:if b!=0{goto h
}
f=d
i: *_i32(a,uint32(l0)+84)=0
c=f
goto d
h:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{j= *_i32(a,uint32(l0)+80)
f=j
goto i
}
a:return 0
e:k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto f
g:o= *_i32(a,uint32(e))
p= *_i32(a,uint32(o)+4)
m.T0[p].(func(*base.Module,int32))(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn33118(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,d,f,g,h,b,i,j,k,l,n int32
e= *_i32(a,uint32(l1))
if 0<e{goto b
}
c= *_i32(a,uint32(l0)+12)
if 0<c{goto c
}
d=Fn34278(m,136)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if d==0{goto d
}
h= *_i32(a,uint32(l0)+4)
b=Fn33119(m,d,h,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1))
if j<=0{goto e
}
k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:return 0
c: *_i32(a,uint32(l1))=c
return 0
a:return 0
d:g= *_i32(a,uint32(l1))
if 0<g{goto b
}
*_i32(a,uint32(l1))=7
return 0
e:return b
}
func Fn33128(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n,o,p,q,r int32
var s,t int32
_,_,_=n,p,r
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25874360
b= *_i32(a,uint32(l0)+68)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+72)
if c!=0{goto f
}
b:n=Fn35521(m,l0+140)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35521(m,l0+76)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn35521(m,l0+4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=m.G0
m.G0=t+32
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
f:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn33471(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,f,g,d,h,i,c,j,k int32
_=j
b=int32(*_i16(a,uint32(l0)+4))
if l1!=0{goto b
}
if b&1==0{goto b
}
e=int32(*_u8(a,uint32(l0)+4))
if e&1!=0{goto c
}
a:c=0
j=Fn35518(m,l0,c,c,c,c,c)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
return
b:g= *_i32(a,uint32(l0)+8)
if b<0{goto e
}
d=b>>5
f:if uint32(d)<=uint32(l1){goto a
}
if l1<=1023{goto g
}
*_i32(a,uint32(l0)+8)=l1
i=b|65504
*_u16(a,uint32(l0)+4)=uint16(i)
goto a
c:f=2
*_u16(a,uint32(l0)+4)=uint16(f)
goto a
e:d=g
goto f
g:h=b&31|l1<<5
*_u16(a,uint32(l0)+4)=uint16(h)
goto a
d:return
}
func Fn33530(m*base.Module)int32{a:=m.M
var b,c,g,h,i,d,j,k,l,e,n,o,p,q,f int32
b= *(*int32)(unsafe.Add(a,_consts[238]))
if b!=0{goto c
}
d:f=0
*(*int32)(unsafe.Add(a,_consts[239]))=f
*(*int32)(unsafe.Add(a,_consts[238]))=f
return 1
c:c= *_i32(a,uint32(b))
if c!=0{goto e
}
f: *_i32(a,uint32(b))=0
d= *_i32(a,uint32(b)+4)
if d!=0{goto g
}
h: *_i32(a,uint32(b)+4)=0
e= *_i32(a,uint32(b)+8)
if e!=0{goto i
}
b:Fn33742(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto d
e:g=Fn35414(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn33742(m,g)
a=m.M
i=m.ExcPending
if i==0{goto f
}
a:return 0
g:j=Fn35414(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn33742(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto h
i:n=Fn35414(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn33742(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn33546(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,e,i,n,f,j,o,d,p,g,q,r,s,t,c int32
var h,k,u int32
l=m.G0
b=l-16
m.G0=b
e= *_i32(a,uint32(l1))
i=int32(*_u16(a,uint32(e)+4))
if i&17!=0{f=0
goto a
}
if i&2!=0{f=e+6
goto a
}
n= *_i32(a,uint32(e)+16)
f=n
a:j= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+12)=f+j<<1
o= *_i32(a,uint32(l1)+8)
d=o-j
p=8
*_u16(a,uint32(l0)+4)=uint16(p)
*_i32(a,uint32(l0))=26254004
g= *_i32(a,uint32(b+12))
if g==0{goto d
}
if d< -1{goto b
}
if 1&base.B2i32(d== -1)!=0{goto b
}
if d!= -1{c=d
h=8
goto e
}
s=Fn35766(m,g)
a=m.M
t=int32(*_u16(a,uint32(l0)+4))
c=s
h=t
e:if c<=1023{goto f
}
*_i32(a,uint32(l0)+8)=c
k=h| -32
g: *_i32(a,uint32(l0)+16)=g
*_u16(a,uint32(l0)+4)=uint16(k)
*_i32(a,uint32(l0)+12)=c+0
c:u= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=u
m.G0=b+16
return
d:q=2
*_u16(a,uint32(l0)+4)=uint16(q)
goto c
b:r=1
*_u16(a,uint32(l0)+4)=uint16(r)
*_i64(a,uint32(l0)+12)=0
goto c
f:k=h&31|c<<5
goto g
}
func Fn33584(m*base.Module,l0 int32)int32{b:=m.M
var d,h,a,e,i,c,j,k,l,n,o,p,q,r,f,g int32
d=0
h=m.G0
a=h-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=d
e=Fn35679(m,d,9393026,a+12)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
c=Fn35666(m,e,8591141,0,a+12)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn33583(m,c,l0,a+12)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35656(m,c,k,0,a+12)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn35641(m,c)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn35641(m,e)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
m.G0=a+16
f=0
if p<=f{goto b
}
g=f
c:return g
a:return 0
b:g=n
goto c
}
func Fn33585(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,h,b,i,j,k,l,n,o,p,q,r,s,d,e int32
var f int32
_=l
g= *_i32(a,uint32(l1))
if g<=0{goto b
}
f=0
c:return f
b:c=Fn35679(m,0,9393026,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=Fn35666(m,c,8591141,0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn33583(m,b,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn35666(m,c,8565323,b,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn35656(m,b,j,0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1))
Fn35641(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn35641(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=0
if q<=d{goto d
}
e=d
e:f=e
goto c
a:return 0
d:e=o
goto e
}
func Fn33674(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 int32)int32{a:=m.M
var e,b,f,g,h,i,j,c,d,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
_,_,_,_=h,p,t,v
e=m.G0
b=e-128
m.G0=b
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+40)
h=m.T0[g].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=int32(*_u16(a,uint32(l4)+4))
if uint32(j)<=31{goto b
}
c:m.G0=b+128
return l4
a:return 0
b:c=b- -64
d=0
*_u16(a,uint32(b)+4)=uint16(d)
*_i32(a,uint32(b))=26254004
if c==d{goto d
}
l=0
*_i32(a,uint32(b)+16)=c
*_u16(a,uint32(b)+4)=uint16(l)
*_i32(a,uint32(b)+12)=32
e:n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+28)
p=m.T0[o].(func(*base.Module,int32,int32,float64,int32)int32)(m,l0,l1,l3,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+36)
t=m.T0[s].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,l2,l4)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn35521(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
d:k=2
*_u16(a,uint32(b)+4)=uint16(k)
goto e
}
func Fn33739(m*base.Module)int32{a:=m.M
var d,e,f,c,g,b,h,i,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
c= *(*int32)(unsafe.Add(a,_consts[240]))
if c!=0{goto b
}
c: *(*int32)(unsafe.Add(a,_consts[241]))=0
b= *(*int32)(unsafe.Add(a,_consts[242]))
if b!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[243]))=0
k=m.G0
m.G0=k+32
return 1
a:base.Wasm_trap_unreachable()
for{}
b:Fn35245(m,c)
a=m.M
g=m.ExcPending
if g==0{*(*int32)(unsafe.Add(a,_consts[240]))=0
goto c
}
f:return 0
d:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
*(*int32)(unsafe.Add(a,_consts[242]))=0
goto e
}
func Fn33764(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,k,h,l,n,o,p,q,r,s,t,u,b,c,e,v int32
var i,w,x,y,z,A,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,d,j,Q,R,S,T,f int32
g=0
if l0==l1{return 1
}
k= *_i32(a,uint32(l0))
h=4
l= *_i32(a,uint32(k-h))
n= *_i32(a,uint32(l)+4)
o= *_i32(a,uint32(l1))
p= *_i32(a,uint32(o-h))
q= *_i32(a,uint32(p)+4)
if n!=q{f=g
}else{r= *_i32(a,uint32(l0)+68)
s= *_i32(a,uint32(l1)+68)
if r!=s{f=g
}else{t= *_i32(a,uint32(l0)+72)
u= *_i32(a,uint32(l1)+72)
if t!=u{f=g
}else{b= *_i32(a,uint32(l0)+76)
c= *_i32(a,uint32(l1)+76)
e=0
if b==c{j=1
}else{v= *_i32(a,uint32(b))
i=4
w= *_i32(a,uint32(v-i))
x= *_i32(a,uint32(w)+4)
y= *_i32(a,uint32(c))
z= *_i32(a,uint32(y-i))
A= *_i32(a,uint32(z)+4)
if x!=A{d=e
}else{B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(c)+4)
if B!=C{d=e
}else{D= *_i32(a,uint32(b)+8)
E= *_i32(a,uint32(c)+8)
if D!=E{d=e
}else{F= *_i32(a,uint32(b)+12)
G= *_i32(a,uint32(c)+12)
if F!=G{d=e
}else{H= *_i32(a,uint32(b)+16)
I= *_i32(a,uint32(c)+16)
if H!=I{d=e
}else{J= *_i32(a,uint32(b)+20)
K= *_i32(a,uint32(c)+20)
if J!=K{d=e
}else{L= *_i32(a,uint32(b)+24)
N= *_i32(a,uint32(c)+24)
if L!=N{d=e
}else{O= *_i32(a,uint32(b)+28)
P= *_i32(a,uint32(c)+28)
d=base.B2i32(O==P)
}
}
}
}
}
}
}
j=d
}
if j==0{f=g
}else{Q= *_i32(a,uint32(l0)+80)
R= *_i32(a,uint32(l1)+80)
if Q!=R{f=g
}else{S= *_i32(a,uint32(l0)+84)
T= *_i32(a,uint32(l1)+84)
f=base.B2i32(S==T)
}
}
}
}
}
return f
}
func Fn33855(m*base.Module,l0 int32,l1 int32)float64{b:=m.M
var c,g,a,d,h,e,i int32
var f int64
var j float64
c=0
g=m.G0
a=g-48
m.G0=a
f=0
*(*int64)(unsafe.Add(b,uint32(a)+16))=f
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)+24))=f
*(*uint16)(unsafe.Add(b,uint32(a)+40))=uint16(c)
d=9844351
*(*int32)(unsafe.Add(b,uint32(a)+36))=d
*(*int32)(unsafe.Add(b,uint32(a)+32))=d
h= *(*int32)(unsafe.Add(b,uint32(l0)))
e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
j=Fn32386(m,a+8,h,e,a+4)
b=m.M
i= *(*int32)(unsafe.Add(b,uint32(a)+4))
if i!=e{*(*int32)(unsafe.Add(b,uint32(l1)))=3
}else{}
m.G0=a+48
return j
}
func Fn33926(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,f,e,b,g,h,c int32
d= *_i32(a,uint32(l0)+380)
f= *_i32(a,uint32(l0)+376)
if d==f{return-1
}
e=d-2
*_i32(a,uint32(l0)+380)=e
b=int32(*_u16(a,uint32(e)))
if e==f{c=b
}else{if b&64512!=56320{c=b
}else{g=d-4
h=int32(*_u16(a,uint32(g)))
if h&64512!=55296{c=b
}else{*_i32(a,uint32(l0)+380)=g
c=b+h<<10-56613888
}
}
}
return c
}
func Fn34024(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,s,k,l,d,n,t,e,f,u,g,b,o,c int32
var h,v,i,w,x,y,z,A,j,B int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
s= *_i32(a,uint32(l0)+20)
k=int32(*_i16(a,uint32(l0)+16))
if k<0{goto e
}
l=k>>5
f:if l==0{goto g
}
d=l0+12
n=0
t= *_i32(a,uint32(d)+8)
e=int32(*_i16(a,uint32(d)+4))
if e<n{goto h
}
f=e>>5
i:if uint32(f)<=uint32(n){c=65535
goto a
}
u= *_i32(a,uint32(d)+16)
if e&2!=0{goto j
}
g=u
k:b=int32(*_u16(a,uint32(g+0)))
if b&63488!=55296{c=b
goto a
}
if b&1024==0{goto l
}
c=b
a:h=c
m:v= *_i32(a,uint32(l0)+76)
i=Fn33996(m,v,h)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if i==0{goto n
}
x= *_i32(a,uint32(i))
y= *_i32(a,uint32(x)+16)
z=m.T0[y].(func(*base.Module,int32,int32)int32)(m,i,l1)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
j=z
c:B=m.G0
m.G0=B+32
return j
d:base.Wasm_trap_unreachable()
for{}
e:l=s
goto f
g:j=1
goto c
h:f=t
goto i
j:g=l0+18
goto k
l:if 1==f{c=b
goto a
}
o=int32(*_u16(a,uint32(g+2)))
if o&64512!=56320{c=b
goto a
}
h=b<<10+o-56613888
goto m
b:return 0
n:j=base.B2i32(l1==h&255)
goto c
}
func Fn34025(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,s,k,l,d,n,t,e,f,u,g,b,o,c int32
var h,v,i,w,x,y,z,A,j,B int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
s= *_i32(a,uint32(l0)+16)
k=int32(*_i16(a,uint32(l0)+12))
if k<0{goto e
}
l=k>>5
f:if l==0{goto g
}
d=l0+8
n=0
t= *_i32(a,uint32(d)+8)
e=int32(*_i16(a,uint32(d)+4))
if e<n{goto h
}
f=e>>5
i:if uint32(f)<=uint32(n){c=65535
goto a
}
u= *_i32(a,uint32(d)+16)
if e&2!=0{goto j
}
g=u
k:b=int32(*_u16(a,uint32(g+0)))
if b&63488!=55296{c=b
goto a
}
if b&1024==0{goto l
}
c=b
a:h=c
m:v= *_i32(a,uint32(l0)+72)
i=Fn33996(m,v,h)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if i==0{goto n
}
x= *_i32(a,uint32(i))
y= *_i32(a,uint32(x)+16)
z=m.T0[y].(func(*base.Module,int32,int32)int32)(m,i,l1)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
j=z
c:B=m.G0
m.G0=B+32
return j
d:base.Wasm_trap_unreachable()
for{}
e:l=s
goto f
g:j=1
goto c
h:f=t
goto i
j:g=l0+14
goto k
l:if 1==f{c=b
goto a
}
o=int32(*_u16(a,uint32(g+2)))
if o&64512!=56320{c=b
goto a
}
h=b<<10+o-56613888
goto m
b:return 0
n:j=base.B2i32(l1==h&255)
goto c
}
func Fn34155(m*base.Module,l0 int32)int32{a:=m.M
var c,h,f,i,g,d,b,j,e,k int32
c=Fn34278(m,80)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c!=0{goto c
}
d:return c
a:return 0
c:f=Fn34168(m,c,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(f))=25893512
g= *_i32(a,uint32(l0)+76)
d=0
e:b=d+2
j=int32(*_u16(a,uint32(d+g)))
if j!=65535{d=b
goto e
}
e=Fn34278(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e==0{goto b
}
if b==0{goto b
}
base.MemoryCopy(m,e,g,b)
b: *_i32(a,uint32(f)+76)=e
goto d
}
func Fn34158(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,b,d,i,j,k,l,n,g,o,e,p,f int32
c=0
h=m.G0
b=h-16
m.G0=b
d= *_i32(a,uint32(l1))
i=Fn37997(m,d)
a=m.M
j=int32(*_i8(a,uint32(i+d)+1))
*_i32(a,uint32(b)+12)=c
k=Fn34336(m,d,j,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+12)
if 0<n{f=c
goto b
}
g=Fn34278(m,80)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g==0{f=c
goto b
}
e=Fn34166(m,g,l0,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(e)+76)=k
*_i32(a,uint32(e))=25894088
f=e
b:m.G0=b+16
return f
a:return 0
}
func Fn34197(m*base.Module,l0 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,l,n,o,c int32
_,_=i,n
d=m.G0
a=d-80
m.G0=a
e=Fn15043(m,l0,25885348,25866540,0)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(a)+76))=0
h=2
*(*uint16)(unsafe.Add(b,uint32(a)+16))=uint16(h)
*(*int32)(unsafe.Add(b,uint32(a)+12))=26254004
i=Fn35527(m,a+12,l0+4)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn34194(m,a+12,a+76)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35521(m,a+12)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
c=k
c:m.G0=a+80
return c
a:return 0
b:g= *(*int32)(unsafe.Add(b,uint32(l0)+116))
c=g
goto c
}
func Fn34316(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,g,w,k,N,h,O,l,n,P,d,x,o,y,Q int32
var p,i,q,z,A,B,c,R,C,r,S,e,T,s,t,D int32
var E,u,F,v,G,H,I,J,K,f,L int32
b= *_i32(a,uint32(l0))
j=int32(*_i16(a,uint32(b)+4))
g= *_i32(a,uint32(l1))
w=int32(*_u16(a,uint32(g)+4))
if w&1!=0{goto b
}
k=0
N= *_i32(a,uint32(b)+8)
if j<k{goto c
}
h=j>>5
d:O= *_i32(a,uint32(g)+16)
l=base.I32_extend16_s(w)
if l&2!=0{goto e
}
n=O
f:P= *_i32(a,uint32(g)+8)
if l<0{goto g
}
d=l>>5
h:x=0
if x<d{goto i
}
o=x
j:y=int32(*_u16(a,uint32(b)+4))
if y&1!=0{f=255
goto a
}
Q= *_i32(a,uint32(b)+8)
p=base.I32_extend16_s(y)
if p<0{goto k
}
i=p>>5
l:if k<i{goto m
}
q=i
n:z=i-q
if h<z{goto o
}
A=z
p:B=0
if B<=h{goto q
}
c=B
r:if n==0{goto s
}
R= *_i32(a,uint32(b)+16)
C=d&(d>>31)<<1
r=n+C
if o<0{goto t
}
e=o
u:T=base.B2i32(c<e)
s=base.B2i32(e<c)-T
if c<e{goto v
}
t=e
w:if t<=0{f=s
goto a
}
if p&2!=0{goto x
}
D=R
y:E=q<<1+D
if E==r{f=s
goto a
}
u=E
F=t+1
v=r
z:G=int32(*_u16(a,uint32(u)))
H=int32(*_u16(a,uint32(v)))
if G==H{goto A
}
f=int32(uint32(G-H)>>15)|1
a:L=base.I32_extend8_s(f)
B:return L
b:return(j^ -1)&1
c:h=N
goto d
e:n=g+6
goto f
g:d=P
goto h
i:o=d
goto j
k:i=Q
goto l
m:q=k
goto n
o:A=h
goto p
q:c=A
goto r
s:L=base.I32_extend8_s(base.B2i32(c!=0))
goto B
t:S=Fn35766(m,r+C)
a=m.M
e=S
goto u
v:t=c
goto w
x:D=b+6
goto y
A:I=2
J=1
K=F-J
if J<K{u=u+I
F=K
v=v+I
goto z
}
f=s
goto a
}
func Fn34335(m*base.Module,l0 int32)int32{a:=m.M
var c,f,g,h,i,j,k,l,d,n,b,e int32
c=0
f= *_i32(a,uint32(l0))
if f<=c{goto d
}
b=c
e:if b!=0{goto f
}
e=0
g:return e
d:g= *(*int32)(unsafe.Add(a,_consts[244]))
if g==2{goto b
}
h=Fn35370(m,28249756)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
Fn34333(m,9113263,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0))
*(*int32)(unsafe.Add(a,_consts[245]))=k
Fn35371(m,28249756)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c:n= *(*int32)(unsafe.Add(a,_consts[246]))
b=n
goto e
b:d= *(*int32)(unsafe.Add(a,_consts[245]))
if d<=0{goto c
}
*_i32(a,uint32(l0))=d
goto c
a:return 0
f:e=b+4
goto g
}
func Fn34341(m*base.Module,l0 int32)int32{a:=m.M
var c,f,g,h,i,j,k,l,d,n,b,e int32
c=0
f= *_i32(a,uint32(l0))
if f<=c{goto d
}
b=c
e:if b!=0{goto f
}
e=0
g:return e
d:g= *(*int32)(unsafe.Add(a,_consts[244]))
if g==2{goto b
}
h=Fn35370(m,28249756)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
Fn34333(m,9113263,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0))
*(*int32)(unsafe.Add(a,_consts[245]))=k
Fn35371(m,28249756)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c:n= *(*int32)(unsafe.Add(a,_consts[246]))
b=n
goto e
b:d= *(*int32)(unsafe.Add(a,_consts[245]))
if d<=0{goto c
}
*_i32(a,uint32(l0))=d
goto c
a:return 0
f:e=b+16
goto g
}
func Fn34373(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,i,j,k,p,f,g,q,h,c,l,d,b,r,n,s int32
var t,u,e,v,w,x,y,z,A,B,C int32
o= *_i32(a,uint32(l2)+8)
i=int32(*_i16(a,uint32(l2)+4))
if i<0{goto e
}
j=i>>5
f:if j<=0{goto a
}
k=0
p= *_i32(a,uint32(l2)+8)
f=int32(*_i16(a,uint32(l2)+4))
if f<k{goto g
}
g=f>>5
h:if uint32(g)<=uint32(k){d=65535
goto b
}
q= *_i32(a,uint32(l2)+16)
if f&2!=0{goto i
}
h=q
j:c=int32(*_u16(a,uint32(h+0)))
if c&63488!=55296{d=c
goto b
}
if c&1024==0{goto k
}
d=c
b:b=d
l:if uint32(b)<=55295{goto m
}
if uint32(b)<=65535{goto n
}
if 1114111<uint32(b){e=4756
goto c
}
t=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[247])))
u=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+t<<1)+uint32(_consts[248])))
e=b&31+u<<2
c:v=int32(*_u16(a,uint32(e<<1)+uint32(_consts[248])))
if base.B2i32(v&31==2)==0{goto a
}
w= *_i32(a,uint32(l0)+332)
if w==0{goto a
}
x= *_i32(a,uint32(l0)+328)
if x!=258{goto o
}
p:Fn35368(m,28249832)
a=m.M
z=m.ExcPending
if z!=0{goto d
}
A= *_i32(a,uint32(l0)+332)
Fn35582(m,l2,A,l0+4,768)
a=m.M
B=m.ExcPending
if B!=0{goto d
}
C= *(*int32)(unsafe.Add(a,_consts[249]))
Fn37808(m,C)
a=m.M
a:return l2
e:j=o
goto f
g:g=p
goto h
i:h=l2+6
goto j
k:if 1==g{d=c
goto b
}
l=int32(*_u16(a,uint32(h+2)))
if l&64512!=56320{d=c
goto b
}
b=c<<10+l-56613888
goto l
m:r=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[248])))
e=b&31+r<<2
goto c
n:if uint32(b)<56320{goto q
}
n=0
r:s=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+n)+uint32(_consts[248])))
e=b&31+s<<2
goto c
q:n=640
goto r
o:y=int32(*_u8(a,uint32(l0+l1)+600))
if y!=1{goto a
}
goto p
d:return 0
}
func Fn34379(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c= *_i32(a,uint32(l0)+592)
if c==513{goto c
}
d:b=l0+44
f= *_i32(a,uint32(l0)+596)
if f==768{goto e
}
Fn34369(m,b,8534527,0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:i=Fn34373(m,l0,1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
c:Fn34369(m,l0+44,8468674,0,l1,l2)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=int32(*_u8(a,uint32(l2)+4))
if e&1==0{goto b
}
goto d
a:return 0
e:Fn34368(m,b,8534527,0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn34380(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,c,g,h,i,j,k int32
b=Fn34585(m,4106,l1,1)
a=m.M
d= *_i32(a,uint32(l0)+592)
if d==513{goto c
}
d:c=l0+44
g= *_i32(a,uint32(l0)+596)
if g==768{goto e
}
Fn34369(m,c,8534527,0,b,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:j=Fn34373(m,l0,1,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return j
c:Fn34369(m,l0+44,8468674,0,b,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=int32(*_u8(a,uint32(l2)+4))
if f&1==0{goto b
}
goto d
a:return 0
e:Fn34368(m,c,8534527,0,b,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn34381(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c= *_i32(a,uint32(l0)+592)
if c==513{goto c
}
d:b=l0+84
f= *_i32(a,uint32(l0)+596)
if f==768{goto e
}
Fn34369(m,b,8594886,0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:i=Fn34373(m,l0,2,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
c:Fn34369(m,l0+84,8468700,0,l1,l2)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=int32(*_u8(a,uint32(l2)+4))
if e&1==0{goto b
}
goto d
a:return 0
e:Fn34368(m,b,8594886,0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn34491(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,b,h,i,j,k,l,n,o,p,c int32
var d int64
_=o
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g-80
m.G0=b
h= *_i32(a,uint32(l2))
if h<=0{goto c
}
c=0
d:m.G0=b+80
return c
b:base.Wasm_trap_unreachable()
for{}
c:d= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
Fn35523(m,b+16,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+44)
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l0,b+16,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn35521(m,b+16)
a=m.M
p=m.ExcPending
if p==0{c=base.B2i32(l!=0)
goto d
}
a:return 0
}
func Fn34522(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var d,e,f,g,h,i,b,j,k,l,n,o,p,q int32
var c int64
_=k
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l5))
if g<=0{goto b
}
c:q=m.G0
m.G0=q+32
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
i=int32(*_i8(a,uint32(l0)+8))
b= *_i32(a,uint32(l2))
j= *_i32(a,uint32(l2)+4)
k=Fn34572(m,h,l1,i,b,b+j,l3,l4,l5)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
n= *_i32(a,uint32(l3))
o= *_i32(a,uint32(n)+16)
m.T0[o].(func(*base.Module,int32))(m,l3)
a=m.M
p=m.ExcPending
if p==0{goto c
}
e:return
}
func Fn34539(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var b int64
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l5))
if f<=0{goto d
}
e:r=m.G0
m.G0=r+32
return
c:base.Wasm_trap_unreachable()
for{}
d:if l4!=0{goto f
}
g:if l1&16384==0{goto h
}
b:o= *_i32(a,uint32(l3))
p= *_i32(a,uint32(o)+16)
m.T0[p].(func(*base.Module,int32))(m,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto e
f:if l1&8192==0{goto i
}
j:g= *_i32(a,uint32(l2)+4)
Fn34292(m,l4,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto g
i:b=0
*_i64(a,uint32(l4)+16)=b
*_i64(a,uint32(l4)+8)=b
goto j
a:return
h:i= *_i32(a,uint32(l2))
j= *_i32(a,uint32(l2)+4)
k= *_i32(a,uint32(l3))
l= *_i32(a,uint32(k)+8)
m.T0[l].(func(*base.Module,int32,int32,int32))(m,l3,i,j)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn34609(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
_,_,_,_=i,k,n,p
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25983320
b= *_i32(a,uint32(l0)+612)
if b!=0{goto c
}
d:i=Fn35414(m,l0+460)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35414(m,l0+308)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35414(m,l0+156)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0))=25983124
p=Fn35414(m,l0+4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=m.G0
m.G0=r+32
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
func Fn34612(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
_,_,_,_=i,k,n,p
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25983480
b= *_i32(a,uint32(l0)+612)
if b!=0{goto c
}
d:i=Fn35414(m,l0+460)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35414(m,l0+308)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35414(m,l0+156)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0))=25983124
p=Fn35414(m,l0+4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=m.G0
m.G0=r+32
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
func Fn34614(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
_,_,_,_=i,k,n,p
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25983640
b= *_i32(a,uint32(l0)+612)
if b!=0{goto c
}
d:i=Fn35414(m,l0+460)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35414(m,l0+308)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35414(m,l0+156)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0))=25983124
p=Fn35414(m,l0+4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=m.G0
m.G0=r+32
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
func Fn34644(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,e,b,h,i,f,j,k,l,n,o,p,q int32
var d int64
_=p
g=m.G0
c=g-16
m.G0=c
e= *_i32(a,uint32(l0)+4)
if e==0{goto c
}
f=e
d:j=Fn35425(m,f,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto b
}
*_i32(a,uint32(c)+12)=0
l=Fn35586(m,l1,4106)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+4)
p=Fn35488(m,o,4106,l,c+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=c+16
return
c:b=Fn34278(m,152)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto e
}
d=0
*_i64(a,uint32(b)+24)=d
i=0
*_u8(a,uint32(b)+20)=uint8(i)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=b+52
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
*_i32(a,uint32(l0)+4)=b
f=b
goto d
a:return
e: *_i32(a,uint32(l0)+4)=0
goto b
}
func Fn34724(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,g,b,h,i,c,j,k,l,n int32
_=j
d= *_i32(a,uint32(l3))
if d<=0{goto b
}
c:return
b:e= *_i32(a,uint32(l0)+8)
f=Fn35250(m,e,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto d
}
b=Fn34278(m,72)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto e
}
*_i32(a,uint32(b)+68)=0
i=2
*_u16(a,uint32(b)+8)=uint16(i)
*_i32(a,uint32(b)+4)=26254004
c=b+4
j=Fn35527(m,c,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+68)=l2
l= *_i32(a,uint32(l0)+8)
Fn35252(m,l,c,b,l3)
a=m.M
n=m.ExcPending
if n==0{goto c
}
a:return
d: *_i32(a,uint32(l3))=66054
return
e: *_i32(a,uint32(l3))=7
return
}
func Fn34746(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,l,g,n,h,c,o,d,i,p,j,q,r,k,s int32
var b int32
e=0
f=int32(*_u16(a,uint32(l1)+4))
if f&1!=0{l=int32(*_u16(a,uint32(l0)+8))
b=l
}else{g=int32(*_u16(a,uint32(l0)+8))
if g&1!=0{b=e
}else{n= *_i32(a,uint32(l1)+8)
h=base.I32_extend16_s(f)
if h<0{c=n
}else{c=h>>5
}
o= *_i32(a,uint32(l0)+12)
d=base.I32_extend16_s(g)
if d<0{i=o
}else{i=d>>5
}
if c!=i{b=e
}else{p= *_i32(a,uint32(l0)+20)
if d&2!=0{j=l0+10
}else{j=p
}
q= *_i32(a,uint32(l1)+16)
r=int32(*_u16(a,uint32(l1)+4))
if r&2!=0{k=l1+6
}else{k=q
}
s=Fn37983(m,k,j,c<<1)
a=m.M
b=base.B2i32(base.B2i32(s==0)!=0)
}
}
}
return b&1
}
func Fn34755(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b,j,k,l,n,o,p,q,r int32
var s int32
_=o
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25987556
Fn35368(m,28250416)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+72)
m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *_i32(a,uint32(l0)+76)
if b!=0{goto d
}
b: *_i32(a,uint32(l0)+76)=0
n= *(*int32)(unsafe.Add(a,_consts[250]))
Fn37808(m,n)
a=m.M
o=Fn35521(m,l0+8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn34809(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=m.G0
m.G0=s+32
return q
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn34787(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,b,h,i,c,j,k,l,n,o,p,q,r,s int32
var t,u,d int32
_,_=o,t
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g+ -64
m.G0=b
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+32)
c=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c==0{goto c
}
k=2
*_u16(a,uint32(b)+4)=uint16(k)
*_i32(a,uint32(b))=26254004
l= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l)+20)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l1,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(c))
r=Fn35250(m,q,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn35521(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=base.B2i32(r!=0)
d:m.G0=b- -64
return d
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:d=0
goto d
}
func Fn34812(m*base.Module,l0 int32){a:=m.M
var i,j,k,l,e,f,b,g,c,n,o,p,d,q,r,s int32
var h,t,u int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
Fn35368(m,28250484)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e= *_i32(a,uint32(l0)+4)
if e==0{goto b
}
f= *_i32(a,uint32(e)+4)
if f<=0{goto b
}
b=0
e:g= *_i32(a,uint32(l0)+4)
c=0
if b<c{d=c
goto c
}
n= *_i32(a,uint32(g)+4)
if n<=b{d=c
goto c
}
o= *_i32(a,uint32(g)+12)
p= *_i32(a,uint32(o+b<<2))
d=p
c:q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+24)
m.T0[r].(func(*base.Module,int32,int32))(m,l0,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=b+1
if f!=h{b=h
goto e
}
b:t= *(*int32)(unsafe.Add(a,_consts[251]))
Fn37808(m,t)
a=m.M
u=m.G0
m.G0=u+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn34859(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,g,h,i,j,k,l,n,e,o,p,q,r,s int32
var t,u,b int32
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
if r!=s{b=c
goto a
}
t= *_i32(a,uint32(l0)+24)
u= *_i32(a,uint32(l1)+24)
b=base.B2i32(t==u)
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
func Fn34957(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
_=k
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+24)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+20)
m.T0[g].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
j= *_i32(a,uint32(l0)+20)
k=Fn34958(m,l1,i,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_i8(a,uint32(l0)+12))
o= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(l1))
q= *_i32(a,uint32(p)+48)
r=m.T0[q].(func(*base.Module,int32)int32)(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(l1))
v= *_i32(a,uint32(u)+72)
w=m.T0[v].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,n,o,r+t-1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+8)=w
y=m.G0
m.G0=y+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn35030(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,e,l,n,o int32
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto e
}
f:i=int32(*_u8(a,uint32(l0)+16))
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+20)
d= *_i32(a,uint32(j)+8)
if d!=0{goto g
}
h:e= *_i32(a,uint32(l0)+8)
if e!=0{goto i
}
b:Fn34280(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
a:o=m.G0
m.G0=o+32
return
d:base.Wasm_trap_unreachable()
for{}
e:c=b-1
*_i32(a,uint32(l0)+4)=c
if c!=0{goto a
}
goto f
g:m.T0[d].(func(*base.Module,int32))(m,l0)
a=m.M
k=m.ExcPending
if k==0{goto h
}
c:return
i:Fn35230(m,e)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
goto b
goto b
}
func Fn35066(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,b,l,c,n,o,p,q,d,r,g,h,i,j,k int32
e=0
f= *_i32(a,uint32(l0)+4)
b=int32(*_u16(a,uint32(f)))
l= *(*int32)(unsafe.Add(a,_consts[252]))
if uint32(b)<uint32(l){goto a
}
g=0
if l1==g{k=e
goto b
}
h=g
i=e
c: *_i32(a,uint32(l1))=i
j=h
d:k=j
b:return k
a:c=1
n=b+c
*_u16(a,uint32(f))=uint16(n)
o= *(*int32)(unsafe.Add(a,_consts[253]))
p= *(*int32)(unsafe.Add(a,_consts[254]))
q=int32(*_u16(a,uint32(p+b<<(uint(c)%32))))
d=o+q<<(uint(c)%32)
if l1==0{j=d
goto d
}
r=Fn37997(m,d)
a=m.M
h=d
i=r
goto c
}
func Fn35238(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,f,g,h,c,i,e,j,k,l,n,b int32
d=0
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
c=h-16
m.G0=c
if l0==0{goto c
}
i= *_i32(a,uint32(l2))
if 0<i{b=d
goto a
}
e= *_i32(a,uint32(l0)+20)
if e!=0{goto d
}
*_i32(a,uint32(l2))=16
b=d
a:m.G0=c+16
return b
b:base.Wasm_trap_unreachable()
for{}
c:b=d
goto a
d:if l1!=0{goto e
}
*_i32(a,uint32(c)+12)=0
l=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,l0,c+12,l2)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
b=l
goto a
e:j=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
k=m.ExcPending
if k==0{b=j
goto a
}
f:return 0
}
func Fn35269(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,d,j,o,e,p,g,k,q,h,l,i,n,r,c int32
f=0
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l1))
if b==d{goto b
}
if b==0{c=f
goto a
}
if d==0{c=f
goto a
}
j= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(d)+4)
if j!=o{c=f
goto a
}
if j==0{goto c
}
e=0
d:p= *_i32(a,uint32(b))
g=int32(*_i8(a,uint32(p+e)))
if uint32((g-65)&255)<26{goto e
}
k=g
f:q= *_i32(a,uint32(d))
h=int32(*_i8(a,uint32(q+e)))
if uint32((h-65)&255)<26{goto g
}
l=h
h:i=base.B2i32(k==l)
if i==0{c=i
goto a
}
n=e+1
r= *_i32(a,uint32(b)+4)
if uint32(n)<uint32(r){e=n
goto d
}
c=i
a:return c
b:return 1
c:return 1
e:k=g|32
goto f
g:l=h|32
goto h
}
func Fn35302(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,g,b,h,e,c,i int32
var f int64
d=0
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(l0)+52)=d
*_i32(a,uint32(l0)+4)=40
*_u16(a,uint32(l0)+8)=uint16(d)
*_i32(a,uint32(l0))=l0+9
h= *_i32(a,uint32(l2))
if h<=d{goto a
}
b:m.G0=b+32
return
a:e=b+16
*_i32(a,uint32(e)+4)=l0
*_i32(a,uint32(e))=25895284
f= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+8)=f
c=0
Fn35303(m,b+8,e,c,c,c,c,l2)
a=m.M
i=m.ExcPending
if i==0{goto b
}
return
}
func Fn35304(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,g,b,h,e,c,i int32
var f int64
d=0
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(l0)+52)=d
*_i32(a,uint32(l0)+4)=40
*_u16(a,uint32(l0)+8)=uint16(d)
*_i32(a,uint32(l0))=l0+9
h= *_i32(a,uint32(l2))
if h<=d{goto a
}
b:m.G0=b+32
return
a:e=b+16
*_i32(a,uint32(e)+4)=l0
*_i32(a,uint32(e))=25895284
f= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+8)=f
c=0
Fn35303(m,b+8,c,e,c,c,c,l2)
a=m.M
i=m.ExcPending
if i==0{goto b
}
return
}
func Fn35305(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,g,b,h,e,c,i int32
var f int64
d=0
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(l0)+52)=d
*_i32(a,uint32(l0)+4)=40
*_u16(a,uint32(l0)+8)=uint16(d)
*_i32(a,uint32(l0))=l0+9
h= *_i32(a,uint32(l2))
if h<=d{goto a
}
b:m.G0=b+32
return
a:e=b+16
*_i32(a,uint32(e)+4)=l0
*_i32(a,uint32(e))=25895284
f= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+8)=f
c=0
Fn35303(m,b+8,c,c,e,c,c,l2)
a=m.M
i=m.ExcPending
if i==0{goto b
}
return
}
func Fn35306(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,g,b,h,e,c,i int32
var f int64
d=0
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(l0)+52)=d
*_i32(a,uint32(l0)+4)=40
*_u16(a,uint32(l0)+8)=uint16(d)
*_i32(a,uint32(l0))=l0+9
h= *_i32(a,uint32(l2))
if h<=d{goto a
}
b:m.G0=b+32
return
a:e=b+16
*_i32(a,uint32(e)+4)=l0
*_i32(a,uint32(e))=25895284
f= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+8)=f
c=0
Fn35303(m,b+8,c,c,c,e,c,l2)
a=m.M
i=m.ExcPending
if i==0{goto b
}
return
}
func Fn35446(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var f,k,a,b,g,d,e,h,i,j,l int32
f=0
k=m.G0
a=k-16
m.G0=a
if f<l2{goto a
}
b=f
b:g=0
if g<l1{goto c
}
d=g
d:if 1114111<=d{goto e
}
e=d
f:if uint32(e)<=uint32(b){goto g
}
h:m.G0=a+16
return
a:b=l2
goto b
c:d=l1
goto d
e:e=1114111
goto f
g: *(*int32)(unsafe.Add(c,uint32(a)+12))=1114112
*(*int32)(unsafe.Add(c,uint32(a)+4))=e
h=1114111
if uint32(h)<=uint32(b){goto i
}
i=b
j: *(*int32)(unsafe.Add(c,uint32(a)+8))=i+1
j=2
Fn35442(m,l0,a+4,j,j)
c=m.M
l=m.ExcPending
if l!=0{goto k
}
goto h
i:i=h
goto j
k:return
}
func Fn35480(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,G,d,o,p,f,q,r,s,b,t,u,H,I,J,v int32
var K,L,N,O,P,g,h,w,x,e,y,z,Q,R,A,B int32
var i,C,S,D,j,T,U,V,k,W,l,X,E,Y,F,Z int32
var n int32
_=X
c=0
G=m.G0
d=G-16
m.G0=d
o= *_i32(a,uint32(l0)+16)
p=2
f=base.I32_div_s(o,p)
if o<p{i=c
goto b
}
q=3
r=f&q
s= *_i32(a,uint32(l0)+8)
if uint32(q)<=uint32(f-1){goto d
}
w=c
x=c
e:e=s+x<<3
y=w
z=r
f:Q= *_i32(a,uint32(e+4))
R= *_i32(a,uint32(e))
A=Q+y-R
B=z-1
if B!=0{e=e+8
y=A
z=B
goto f
}
i=A
b:C= *_i32(a,uint32(l0)+44)
if C!=0{goto g
}
D=c
h:if D+i<30{goto i
}
*_i32(a,uint32(d)+12)=0
j=Fn35474(m,34,d+12)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(d)+12)
if 0<U{goto j
}
V= *_i32(a,uint32(l0)+16)
k=base.I32_div_s(V,int32(2))
W= *_i32(a,uint32(j)+16)
l=base.I32_div_s(W,int32(2))
X=base.B2i32(l<k)
if l<k{goto k
}
E=l0
l:Fn35443(m,l1,E)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if l<k{goto m
}
F=j
n:Fn35443(m,l1,F)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
n=l1
c:m.G0=d+16
return n
d:b=s
t=c
u=c
o:H= *_i32(a,uint32(b+28))
I= *_i32(a,uint32(b+20))
J= *_i32(a,uint32(b+12))
v=4
K= *_i32(a,uint32(b+v))
L= *_i32(a,uint32(b+24))
N= *_i32(a,uint32(b+16))
O= *_i32(a,uint32(b))
P= *_i32(a,uint32(b+8))
g=H+(I+(J+(K+t)))-(L+(N+(O+P)))
h=u+v
if f&1073741820!=h{b=b+32
t=g
u=h
goto o
}
if r==0{i=g
goto b
}
w=g
x=h
goto e
g:S= *_i32(a,uint32(C)+4)
D=S
goto h
i:n=l0
goto c
a:return 0
j:n=l0
goto c
k:E=j
goto l
m:F=l0
goto n
}
func Fn35492(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,c,q,i,r,s,t,d,u,v,j,w,x,f,k int32
var g,l,n,e,h,o int32
p=m.G0
b=p-16
m.G0=b
c=b+12
if c!=0{if uint32(l0)<=55295{q=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[255])))
d=l0&31+q<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{i=640
}else{i=0
}
r=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+i)+uint32(_consts[255])))
d=l0&31+r<<2
}else{if 1114111<uint32(l0){d=6052
}else{s=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[256])))
t=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+s<<1)+uint32(_consts[255])))
d=l0&31+t<<2
}
}
}
u=0
*_u16(a,uint32(c)+2)=uint16(u)
v=int32(*_u16(a,uint32(d<<1)+uint32(_consts[255])))
j= *_i32(a,uint32(v<<2)+uint32(_consts[257]))
w=int32(uint32(j)>>26)
*_u8(a,uint32(c))=uint8(w)
x=int32(uint32(j)>>24)&3
*_u8(a,uint32(c)+1)=uint8(x)
}else{}
f= *_i32(a,uint32(b)+12)
k=8
if int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(k)%32))^base.I32_rotr(f,k)!=0{g= *_i32(a,uint32(b)+12)
l=16
n= -16711936
e=8
h= *_i32(a,uint32(l1))
o=base.B2i32(uint32(int32(uint32((g^base.I32_rotr(g,l))&n)>>(uint(e)%32))^base.I32_rotr(g,e))<=uint32(int32(uint32((h^base.I32_rotr(h,l))&n)>>(uint(e)%32))^base.I32_rotr(h,e)))
}else{o=0
}
m.G0=b+16
return o
}
func Fn35559(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,h,d,e,f,i,j,k,g,l,n,o int32
_=n
b=int32(*_u16(a,uint32(l0)+4))
if b&17!=0{goto c
}
c= *_i32(a,uint32(l2)+4)
if c<0{goto d
}
g=0
l= *_i32(a,uint32(l2))
n=Fn35518(m,l0,g,l1,l,g,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c:return
d:if b&4==0{goto b
}
h= *_i32(a,uint32(l0)+16)
d=h-4
e= *_i32(a,uint32(d))
f=1
*_i32(a,uint32(d))=e-f
if e!=f{goto b
}
i= *_i32(a,uint32(l0)+16)
Fn34280(m,i-4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:k=1
*_u16(a,uint32(l0)+4)=uint16(k)
*_i64(a,uint32(l0)+12)=0
return
a:return
}
func Fn35561(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,g,d,e,f,h,i,j,k,l,n int32
_=l
c=int32(*_u16(a,uint32(l0)+4))
if c&17!=0{goto a
}
b= *_i32(a,uint32(l1)+4)
if b==0{goto a
}
if b<0{goto d
}
k= *_i32(a,uint32(l1))
l=Fn35502(m,l0,k,0,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
a:return
d:if c&4==0{goto c
}
g= *_i32(a,uint32(l0)+16)
d=g-4
e= *_i32(a,uint32(d))
f=1
*_i32(a,uint32(d))=e-f
if e!=f{goto c
}
h= *_i32(a,uint32(l0)+16)
Fn34280(m,h-4)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
c:j=1
*_u16(a,uint32(l0)+4)=uint16(j)
*_i64(a,uint32(l0)+12)=0
return
b:return
}
func Fn35567(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,f,a,g,h,d,i,j,k,l,e int32
c=l1
f=m.G0
a=f-16
m.G0=a
if uint32(c)<=65535{goto a
}
if 1114111<uint32(c){e=0
goto b
}
g=c&1023|56320
*(*uint16)(unsafe.Add(b,uint32(a)+14))=uint16(g)
h=int32(uint32(c)>>10)-10304
*(*uint16)(unsafe.Add(b,uint32(a)+12))=uint16(h)
d=2
c:i= *(*int32)(unsafe.Add(b,uint32(l0)+4))
j=Fn35502(m,i,a+12,0,d)
b=m.M
k=m.ExcPending
if k!=0{goto d
}
l=int32(*(*uint8)(unsafe.Add(b,uint32(j)+4)))
e=base.B2i32(l&17==0)
b:m.G0=a+16
return e
a: *(*uint16)(unsafe.Add(b,uint32(a)+12))=uint16(c)
d=1
goto c
d:return 0
}
func Fn35586(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,g,h,d,i,j,k,l,e,n,o,p,b,q int32
if l1<=4095{goto c
}
if uint32(l1)<=4122{goto d
}
if l1!=8192{goto e
}
if uint32(l0)<=55295{goto f
}
if uint32(l0)<=65535{goto g
}
if 1114111<uint32(l0){b=4756
goto a
}
o=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[247])))
p=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+o<<1)+uint32(_consts[248])))
b=l0&31+p<<2
a:q=int32(*_u16(a,uint32(b<<1)+uint32(_consts[248])))
return int32(1)<<(uint(q&31)%32)
c:if 75<uint32(l1){goto h
}
c=l1*12
f= *_i32(a,uint32(c)+uint32(_consts[258]))
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,c+26254256,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
return g
h:return 0
b:return 0
d:d=l1*20
i= *_i32(a,uint32(d)+uint32(_consts[259]))
j=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,d+26173248,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
return j
e:return 0
f:l=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[248])))
b=l0&31+l<<2
goto a
g:if uint32(l0)<56320{goto i
}
e=0
j:n=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[248])))
b=l0&31+n<<2
goto a
i:e=640
goto j
}
func Fn35652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,y,z,A,l,h,t,o,u,B,C,b,i,D,E,F int32
var G,H,p,I,d,e,v,q,J,K,n,w,r,x,L,N int32
var c,j,O,P,Q,R,S,s,T,f,g int32
if l1&-268435456==805306368{goto d
}
K= *_i32(a,uint32(l0)+4)
n=K+20
w=0
if l1&-268435456==1610612736{goto e
}
if 268435455<uint32(l1){f=w
g=w
goto a
}
if l1!=0{goto f
}
s=26272368
g:T= *_i32(a,uint32(s))
f=s+4
g=T
a:if l3!=0{goto h
}
i:return f
d:k=Fn35653(m,l0,l2,0,l4)
a=m.M
y=m.ExcPending
if y!=0{goto j
}
z= *_i32(a,uint32(l4))
if 0<z{q=0
goto c
}
if k!=0{goto k
}
v=1
l: *_i32(a,uint32(l4))=v
q=0
c:Fn35641(m,k)
a=m.M
J=m.ExcPending
if J==0{return q
}
j:return 0
k:A= *_i32(a,uint32(k)+4)
l=A+20
h= *_i32(a,uint32(k)+88)
t=0
if h&-268435456==1610612736{goto m
}
if 268435455<uint32(h){d=t
e=t
goto b
}
if h!=0{goto n
}
p=26272368
o:I= *_i32(a,uint32(p))
d=p+4
e=I
b:if l3!=0{goto p
}
q:if d!=0{q=d
goto c
}
v=17
goto l
m:o=h&268435455
u= *_i32(a,uint32(l)+28)
if o<u{goto r
}
C= *_i32(a,uint32(l)+8)
b=C+(o-u)<<1
s:i=int32(*_u16(a,uint32(b)))
if i&64512!=56320{goto t
}
if uint32(i)<=57326{goto u
}
if uint32(i)<=57342{goto v
}
F=int32(*_u16(a,uint32(b)+4))
G=int32(*_u16(a,uint32(b)+2))
d=b+6
e=F|G<<16
goto b
r:B= *_i32(a,uint32(l)+24)
b=B+o<<1
goto s
t:D=Fn35766(m,b)
a=m.M
d=b
e=D
goto b
u:d=b+2
e=i&1023
goto b
v:E=int32(*_u16(a,uint32(b)+2))
d=b+4
e=E|i<<16+537985024
goto b
n:H= *_i32(a,uint32(l)+4)
p=H+h<<2
goto o
p: *_i32(a,uint32(l3))=e
goto q
e:r=l1&268435455
x= *_i32(a,uint32(n)+28)
if r<x{goto w
}
N= *_i32(a,uint32(n)+8)
c=N+(r-x)<<1
x:j=int32(*_u16(a,uint32(c)))
if j&64512!=56320{goto y
}
if uint32(j)<=57326{goto z
}
if uint32(j)<=57342{goto A
}
Q=int32(*_u16(a,uint32(c)+4))
R=int32(*_u16(a,uint32(c)+2))
f=c+6
g=Q|R<<16
goto a
w:L= *_i32(a,uint32(n)+24)
c=L+r<<1
goto x
y:O=Fn35766(m,c)
a=m.M
f=c
g=O
goto a
z:f=c+2
g=j&1023
goto a
A:P=int32(*_u16(a,uint32(c)+2))
f=c+4
g=P|j<<16+537985024
goto a
f:S= *_i32(a,uint32(n)+4)
s=S+l1<<2
goto g
h: *_i32(a,uint32(l3))=g
goto i
}
func Fn35695(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,i,c int32
b=l1&268435455
switch int32(uint32(l1)>>28){case 0,1,3,6,7,14:c=1
goto b
case 2:goto c
case 4,8:goto d
case 5,9:goto e
default:}
a:c=0
b:return c
e:h= *_i32(a,uint32(l0)+8)
i=int32(*_u16(a,uint32(h+b<<1)))
return i
c:if b==0{goto a
}
f= *_i32(a,uint32(l0)+4)
g=int32(*_u16(a,uint32(f+b<<2)))
return g
d:if b==0{goto a
}
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(d+b<<2))
return e
}
func Fn35753(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,i,j,k,l,d,n,o,e,p,q,r,f,g,s int32
var t,b,u int32
_=p
c=0
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k)+28)
d=m.T0[l].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d==0{b=c
goto b
}
o= *_i32(a,uint32(l2))
if 0<o{b=c
goto b
}
e=l0+4
p=Fn35527(m,e,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l1!=0{goto d
}
e:s=Fn35554(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=s
b:u=m.G0
m.G0=u+32
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:r= *_i32(a,uint32(l0)+12)
f=int32(*_i16(a,uint32(l0)+8))
if f<0{goto f
}
g=f>>5
g: *_i32(a,uint32(l1))=g
goto e
f:g=r
goto g
}
func Fn35760(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,e,l,f,n,o,c,p,q,g,r,h,i,s int32
var t,d int32
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+108)
e=Fn35237(m,k,b+12,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e==0{d=0
goto b
}
f=0
n= *_i32(a,uint32(l1))
if f<n{d=f
goto b
}
o= *_i32(a,uint32(b)+12)
c=l0+4
p=int32(*_u8(a,uint32(c)+4))
if p&1!=0{goto c
}
d:g=0
r= *_i32(a,uint32(l0)+12)
h=int32(*_i16(a,uint32(l0)+8))
if h<g{goto e
}
i=h>>5
f:s=Fn35518(m,c,g,i,e,0,o)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=s
b:m.G0=b+16
return d
a:return 0
c:q=2
*_u16(a,uint32(c)+4)=uint16(q)
goto d
e:i=r
goto f
}
func Fn35851(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,f,c,g,h,d int32
e= *_i32(a,uint32(l3))
if e<=0{goto a
}
b:return
a:if 1114112<=uint32(l1){goto c
}
b= *_i32(a,uint32(l0)+52)
if b!=0{goto d
}
e: *_i32(a,uint32(l3))=30
return
c: *_i32(a,uint32(l3))=1
return
f:c=Fn35850(m,b,l1,1)
a=m.M
g=m.ExcPending
if g!=0{goto g
}
if c<0{goto h
}
h= *_i32(a,uint32(b)+uint32(_consts[261]))
d=2
*_i32(a,uint32(h+c<<(uint(d)%32)+l1&31<<(uint(d)%32)))=l2
goto b
d:f=int32(*_u8(a,uint32(b)+uint32(_consts[260])))
if f==0{goto f
}
goto e
g:return
h: *_i32(a,uint32(l3))=7
return
}
func Fn35957(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,c,b,f,g,h,i int32
if l0!=0{goto b
}
Fn37790(m,9260851,9118395,46,8398999)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9260256,9118395,48,8398999)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,9560263,9118395,47,8398999)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:d= *_i32(a,uint32(l0))
e=int32(*_u16(a,uint32(d)+48))
if e!=2{goto d
}
if l1==0{goto c
}
c=l1
e:b= *_i32(a,uint32(c)+12)
if b!=0{goto f
}
g:return b
f:f= *_i32(a,uint32(b)+4)
if f!=100{c=b
goto e
}
goto g
a:return 0
}
func Fn36053(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,i,j,c,k,l,n,o,d,p,q,r,s int32
var e,t int32
b=0
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
if l0==0{goto c
}
i=int32(*_u8(a,uint32(l0)+12))
if i!=0{goto d
}
j= *_i32(a,uint32(l0)+4)
c=j
e:k=Fn36053(m,c,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(l0)+13))
if n!=0{goto f
}
o= *_i32(a,uint32(l0)+8)
d=o
g:p=Fn36053(m,d,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l1!=0{goto h
}
i:if l0!=0{goto j
}
k:e=p+k+1
l:t=m.G0
m.G0=t+32
return e
b:base.Wasm_trap_unreachable()
for{}
c:e=0
goto l
d:c=b
goto e
a:return 0
f:d=b
goto g
h:r= *_i32(a,uint32(l0))
m.T0[l1].(func(*base.Module,int32))(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto i
j:Fn38023(m,l0)
a=m.M
goto k
}
func Fn36092(m*base.Module,l0 int32){a:=m.M
var b,f,g,c,l,d,h,e,i,j,k int32
if l0!=0{b=l0-8
f=0
for{g=b+4
c=f+1
l= *_i32(a,uint32(b+8))
if l!=0{b=g
f=c
continue
}
break
break
}
if c!=1{d=g
h=c
for{e= *_i32(a,uint32(d))
if e!=0{i= *_i32(a,uint32(e)+4)
if i!=0{Fn38023(m,i)
a=m.M
}else{}
Fn38023(m,e)
a=m.M
}else{}
j=1
k=h-j
if j<k{d=d-4
h=k
continue
}
break
break
}
}else{}
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn36121(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,n,o,p,d,e,q,h,f,g,r,s,i,j,k int32
var b int32
c=1
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l1))
if l!=n{b=c
goto a
}
o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(l1)+4)
if o!=p{b=c
goto a
}
d= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l1)+12)
h= *_i32(a,uint32(l1)+8)
if d-e!=q-h{b=c
goto a
}
if uint32(e)<uint32(d){goto c
}
b:b=0
a:return b
c:f=e
g=h
d:r=int32(*_u8(a,uint32(f)))
s=int32(*_u8(a,uint32(g)))
i=r-s
if i!=0{b=i
goto a
}
j=1
k=f+j
if k!=d{f=k
g=g+j
goto d
}
goto b
goto b
}
func Fn36314(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,a,e,i,f,g,j,b,h int32
d=l1-1
if uint32(l0)<uint32(d){goto b
}
h=l0
c:return base.B2i32(h==l1)
b:a=l0
d:e=int32(*(*uint8)(unsafe.Add(c,uint32(a)+1)))
i= *(*int32)(unsafe.Add(c,uint32(e<<2)+uint32(_consts[262])))
f=e&252
if f==216{goto e
}
if f!=220{goto a
}
return 0
f:h=b
goto c
a:b=a+i
if uint32(b)<uint32(d){a=b
goto d
}
goto f
e:g=a+3
if uint32(l1)<=uint32(g){goto a
}
j=int32(*(*uint8)(unsafe.Add(c,uint32(g))))
if j&252==220{goto a
}
return 0
}
func Fn36331(m*base.Module,l0 int32)int32{e:=m.M
var b,c,f,d,g,a int32
if uint32(l0)<128{goto c
}
b=l0&16711680
if b==9371648{goto d
}
if b!=0{goto a
}
if l0&65280!=0{goto e
}
if 255<uint32(l0){goto a
}
d=1
g= *(*int32)(unsafe.Add(e,uint32(l0<<2)+uint32(_consts[263])))
if g==d{a=d
goto b
}
a:a= -400
b:return a
c:return 1
d:return 3
e:c=2
f= *(*int32)(unsafe.Add(e,uint32(int32(uint32(l0)>>6)&1020)+uint32(_consts[263])))
if f!=c{goto a
}
a=c
goto b
}
func Fn36426(m*base.Module,l0 int32,l1 int32)int32{i:=m.M
var b,c,e,f,d,g,h,a int32
b=0
if uint32(l0)<uint32(l1){goto b
}
c:a=1
a:return a
b:c=l0
d:e=int32(*(*int8)(unsafe.Add(i,uint32(c))))
if e<0{goto e
}
g=1
f:h=c+g
if uint32(h)<uint32(l1){c=h
goto d
}
goto c
e:if uint32((e+1)&255)<162{a=b
goto a
}
f=c+1
if uint32(l1)<=uint32(f){a=b
goto a
}
d=int32(*(*uint8)(unsafe.Add(i,uint32(f))))
if uint32(d)<64{a=b
goto a
}
if d==255{a=b
goto a
}
if uint32((d-127)&255)<34{a=b
goto a
}
g=2
goto f
}
func Fn36640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var d,e,b,f,g,h,i,j,k,c int32
d=0
e=m.G0
b=e-16
m.G0=b
f=Fn36637(m,l0,1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{c=d
goto b
}
if l1==0{goto c
}
if 65536<=uint32(l2){goto d
}
j=Fn36641(m,l0,l1,9844351,l2,l3,l4,l5,l6)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=j
b:m.G0=b+16
return c
a:return 0
c:Fn36713(m,l0,8657358,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=d
goto b
d: *_i32(a,uint32(b))=65535
Fn36713(m,l0,9101901,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=d
goto b
}
func Fn36671(m*base.Module,l0 int32)int32{a:=m.M
var b,v,e,l,n,i,c,j,f,o,k,p,q,g,h,r int32
var s,w,x,y,z,t,A,u,d int32
b=0
v=m.G0
e=v-16
m.G0=e
*_i32(a,uint32(e)+12)=b
if l0==b{d=b
goto a
}
l=9607861
n=int32(*_u8(a,uint32(l0+32)))
if n==0{goto c
}
i=l0+33
c=l
j=6
f=n
d:o=int32(*_u8(a,uint32(c)))
if f!=o{g=c
h=f
goto b
}
if o==0{g=c
h=f
goto b
}
if j==0{g=c
h=f
goto b
}
k=1
p=c+k
q=int32(*_u8(a,uint32(i)))
if q!=0{i=i+k
c=p
j=j-k
f=q
goto d
}
g=p
h=0
b:r=g
s=h
e:w=int32(*_u8(a,uint32(r)))
if s-w!=0{d=b
goto a
}
x=int32(*_u8(a,uint32(l0)+39))
if uint32((x-58)&255)<246{d=b
goto a
}
y=Fn37980(m,l0+39,e+12,10)
a=m.M
z=m.ExcPending
if z!=0{goto f
}
t= *_i32(a,uint32(e)+12)
if t==0{d=b
goto a
}
A=int32(*_u8(a,uint32(t)))
u=32
if A|u!=u{d=b
goto a
}
d=y
a:m.G0=e+16
return d
c:r=l
s=0
goto e
f:return 0
}
func Fn36693(m*base.Module,l0 int32)int32{a:=m.M
var g,b,h,i,j,k,c,l,n,d,o,p,e,f int32
g=m.G0
b=g-32
m.G0=b
h=Fn36688(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if 0<=h{goto b
}
f=0
c:m.G0=b+32
return f
a:return 0
b: *_i32(a,uint32(b)+28)=393216
*_i64(a,uint32(b)+20)=4294967300
j= *_i32(a,uint32(l0)+768)
k= *_i32(a,uint32(j)+8)
c=Fn36661(m,l0,k,b+16,b+12,b+20,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{goto d
}
n= *_i32(a,uint32(c)+28)
d=n
e:Fn36628(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+16)
if d==1{goto f
}
e=0
g:f=e
goto c
d:d=7
goto e
f:e=p
goto g
}
func Fn36859(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
var r,s,t,u,v,w,x,y,z,A int32
a=Fn19277(m)
b=m.ExcPending
if b!=0{goto a
}
if a==1{goto b
}
Fn19273(m)
c=m.ExcPending
if c!=0{goto a
}
d=Fn19277(m)
e=m.ExcPending
if e!=0{goto a
}
if d==1{goto b
}
Fn19273(m)
f=m.ExcPending
if f!=0{goto a
}
g=Fn19277(m)
h=m.ExcPending
if h!=0{goto a
}
if g==1{goto b
}
Fn19273(m)
i=m.ExcPending
if i!=0{goto a
}
j=Fn19277(m)
k=m.ExcPending
if k!=0{goto a
}
if j==1{goto b
}
Fn19273(m)
l=m.ExcPending
if l!=0{goto a
}
n=Fn19277(m)
o=m.ExcPending
if o!=0{goto a
}
if n==1{goto b
}
Fn19273(m)
p=m.ExcPending
if p!=0{goto a
}
q=Fn19277(m)
r=m.ExcPending
if r!=0{goto a
}
if q==1{goto b
}
Fn19273(m)
s=m.ExcPending
if s!=0{goto a
}
t=Fn19277(m)
u=m.ExcPending
if u!=0{goto a
}
if t==1{goto b
}
Fn19273(m)
v=m.ExcPending
if v!=0{goto a
}
w=Fn19277(m)
x=m.ExcPending
if x!=0{goto a
}
if w==1{goto b
}
Fn19273(m)
y=m.ExcPending
if y!=0{goto a
}
b:z=Fn19284(m,l0,l1)
A=m.ExcPending
if A==0{return base.B2i32(z==1)
}
a:return 0
}
func Fn36976(m*base.Module,l0 int32,l1 int32){a:=m.M
var aJ,b,L,aa,ab,ac,A,ad,N,ae,B,af,O,ag,C,ah int32
var D,ai,aj,P,E,c,d,g,F,aK,Q,aL,G,h,ak,aM int32
var H,aN,i,aO,j,R,aP,al,aQ,am,aR,an,k,aS,S,aT int32
var T,aU,ao,l,U,aV,aW,aX,n,aY,aZ,a0,o,a1,a2,a3 int32
var p,a4,ap,a5,a6,q,a7,a8,a9,I,ba,bb,bc,bd,aq,ar int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,V,W,e,f,r int32
var X,be,aD,bf,Y,s,bg,Z,bh,J,bi,t,aE,bj,bk,bl int32
var u,bm,aF,bn,aG,bo,v,aH,bp,bq,br,w,bs,bt,bu,x int32
var bv,bw,bx,y,by,bz,bA,z,bB,bC,bD,K,bE,bF,bG,bH int32
var aI,bI,bJ,bK int32
aJ=m.G0
b=aJ-176
m.G0=b
L=b+96
Fn36968(m,L,l1+80)
a=m.M
Fn36970(m,b+48,l1,L)
a=m.M
Fn36970(m,b,l1+40,L)
a=m.M
aa= *_i32(a,uint32(b+32))
ab=28
ac= *_i32(a,uint32(b+ab))
A=24
ad= *_i32(a,uint32(b+A))
N=20
ae= *_i32(a,uint32(b+N))
B=16
af= *_i32(a,uint32(b+B))
O=12
ag= *_i32(a,uint32(b+O))
C=8
ah= *_i32(a,uint32(b+C))
D=4
ai= *_i32(a,uint32(b+D))
aj= *_i32(a,uint32(b))
P= *_i32(a,uint32(b+36))
E=19
c=25
d=26
g=((aa+(ac+(ad+(ae+(af+(ag+(ah+(ai+(aj+int32(uint32(P*E+16777216)>>(uint(c)%32)))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32)+P)>>(uint(c)%32)*E+aj
*_u8(a,uint32(l0))=uint8(g)
F=2
aK=int32(uint32(g)>>(uint(B)%32))
*_u8(a,uint32(l0+F))=uint8(aK)
Q=1
aL=int32(uint32(g)>>(uint(C)%32))
*_u8(a,uint32(l0+Q))=uint8(aL)
G=5
h=ai+g>>(uint(d)%32)
ak=14
aM=int32(uint32(h)>>(uint(ak)%32))
*_u8(a,uint32(l0+G))=uint8(aM)
H=6
aN=int32(uint32(h)>>(uint(H)%32))
*_u8(a,uint32(l0+D))=uint8(aN)
i=3
aO=int32(uint32(g)>>(uint(A)%32))&i|h<<(uint(F)%32)
*_u8(a,uint32(l0+i))=uint8(aO)
j=ah+h>>(uint(c)%32)
R=13
aP=int32(uint32(j)>>(uint(R)%32))
*_u8(a,uint32(l0+C))=uint8(aP)
al=7
aQ=int32(uint32(j)>>(uint(G)%32))
*_u8(a,uint32(l0+al))=uint8(aQ)
am=22
aR=j<<(uint(i)%32)|int32(uint32(h&29360128)>>(uint(am)%32))
*_u8(a,uint32(l0+H))=uint8(aR)
an=11
k=ag+j>>(uint(d)%32)
aS=int32(uint32(k)>>(uint(an)%32))
*_u8(a,uint32(l0+an))=uint8(aS)
S=10
aT=int32(uint32(k)>>(uint(i)%32))
*_u8(a,uint32(l0+S))=uint8(aT)
T=21
aU=k<<(uint(G)%32)|int32(uint32(j&65011712)>>(uint(T)%32))
*_u8(a,uint32(l0+9))=uint8(aU)
ao=15
l=af+k>>(uint(c)%32)
U=18
aV=int32(uint32(l)>>(uint(U)%32))
*_u8(a,uint32(l0+ao))=uint8(aV)
aW=int32(uint32(l)>>(uint(S)%32))
*_u8(a,uint32(l0+ak))=uint8(aW)
aX=int32(uint32(l)>>(uint(F)%32))
*_u8(a,uint32(l0+R))=uint8(aX)
n=ae+l>>(uint(d)%32)
*_u8(a,uint32(l0+B))=uint8(n)
aY=l<<(uint(H)%32)|int32(uint32(k&33030144)>>(uint(E)%32))
*_u8(a,uint32(l0+O))=uint8(aY)
aZ=int32(uint32(n)>>(uint(B)%32))
*_u8(a,uint32(l0+U))=uint8(aZ)
a0=int32(uint32(n)>>(uint(C)%32))
*_u8(a,uint32(l0+17))=uint8(a0)
o=ad+n>>(uint(c)%32)
a1=int32(uint32(o)>>(uint(ao)%32))
*_u8(a,uint32(l0+T))=uint8(a1)
a2=int32(uint32(o)>>(uint(al)%32))
*_u8(a,uint32(l0+N))=uint8(a2)
a3=int32(uint32(n)>>(uint(A)%32))&Q|o<<(uint(Q)%32)
*_u8(a,uint32(l0+E))=uint8(a3)
p=ac+o>>(uint(d)%32)
a4=int32(uint32(p)>>(uint(R)%32))
*_u8(a,uint32(l0+A))=uint8(a4)
ap=23
a5=int32(uint32(p)>>(uint(G)%32))
*_u8(a,uint32(l0+ap))=uint8(a5)
a6=p<<(uint(i)%32)|int32(uint32(o&58720256)>>(uint(ap)%32))
*_u8(a,uint32(l0+am))=uint8(a6)
q=aa+p>>(uint(c)%32)
a7=int32(uint32(q)>>(uint(O)%32))
*_u8(a,uint32(l0+27))=uint8(a7)
a8=int32(uint32(q)>>(uint(D)%32))
*_u8(a,uint32(l0+d))=uint8(a8)
a9=q<<(uint(D)%32)|int32(uint32(p&31457280)>>(uint(T)%32))
*_u8(a,uint32(l0+c))=uint8(a9)
I=P+q>>(uint(d)%32)
ba=int32(uint32(I)>>(uint(S)%32))
*_u8(a,uint32(l0+30))=uint8(ba)
bb=int32(uint32(I)>>(uint(F)%32))
*_u8(a,uint32(l0+29))=uint8(bb)
bc=int32(uint32(I&33292288)>>(uint(U)%32))
*_u8(a,uint32(l0+31))=uint8(bc)
bd=I<<(uint(H)%32)|int32(uint32(q&66060288)>>(uint(N)%32))
*_u8(a,uint32(l0+ab))=uint8(bd)
aq= *_i32(a,uint32(b+80))
ar= *_i32(a,uint32(b+76))
as=24
at= *_i32(a,uint32(b+72))
au= *_i32(a,uint32(b+68))
av=16
aw= *_i32(a,uint32(b+64))
ax= *_i32(a,uint32(b+60))
ay=8
az= *_i32(a,uint32(b+56))
aA=4
aB= *_i32(a,uint32(b+52))
aC= *_i32(a,uint32(b+48))
V= *_i32(a,uint32(b+84))
W=19
e=25
f=26
r=((aq+(ar+(at+(au+(aw+(ax+(az+(aB+(aC+int32(uint32(V*W+16777216)>>(uint(e)%32)))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32)+V)>>(uint(e)%32)*W+aC
*_u8(a,uint32(b+144))=uint8(r)
X=2
be=int32(uint32(r)>>(uint(av)%32))
*_u8(a,uint32(b+146))=uint8(be)
aD=1
bf=int32(uint32(r)>>(uint(ay)%32))
*_u8(a,uint32(b+145))=uint8(bf)
Y=5
s=aB+r>>(uint(f)%32)
bg=int32(uint32(s)>>14)
*_u8(a,uint32(b+149))=uint8(bg)
Z=6
bh=int32(uint32(s)>>(uint(Z)%32))
*_u8(a,uint32(b+148))=uint8(bh)
J=3
bi=int32(uint32(r)>>(uint(as)%32))&J|s<<(uint(X)%32)
*_u8(a,uint32(b+147))=uint8(bi)
t=az+s>>(uint(e)%32)
aE=13
bj=int32(uint32(t)>>(uint(aE)%32))
*_u8(a,uint32(b+152))=uint8(bj)
bk=int32(uint32(t)>>(uint(Y)%32))
*_u8(a,uint32(b+151))=uint8(bk)
bl=t<<(uint(J)%32)|int32(uint32(s&29360128)>>22)
*_u8(a,uint32(b+150))=uint8(bl)
u=ax+t>>(uint(f)%32)
bm=int32(uint32(u)>>11)
*_u8(a,uint32(b+155))=uint8(bm)
aF=10
bn=int32(uint32(u)>>(uint(J)%32))
*_u8(a,uint32(b+154))=uint8(bn)
aG=21
bo=u<<(uint(Y)%32)|int32(uint32(t&65011712)>>(uint(aG)%32))
*_u8(a,uint32(b+153))=uint8(bo)
v=aw+u>>(uint(e)%32)
aH=18
bp=int32(uint32(v)>>(uint(aH)%32))
*_u8(a,uint32(b+159))=uint8(bp)
bq=int32(uint32(v)>>(uint(aF)%32))
*_u8(a,uint32(b+158))=uint8(bq)
br=int32(uint32(v)>>(uint(X)%32))
*_u8(a,uint32(b+157))=uint8(br)
w=au+v>>(uint(f)%32)
*_u8(a,uint32(b+160))=uint8(w)
bs=v<<(uint(Z)%32)|int32(uint32(u&33030144)>>(uint(W)%32))
*_u8(a,uint32(b+156))=uint8(bs)
bt=int32(uint32(w)>>(uint(av)%32))
*_u8(a,uint32(b+162))=uint8(bt)
bu=int32(uint32(w)>>(uint(ay)%32))
*_u8(a,uint32(b+161))=uint8(bu)
x=at+w>>(uint(e)%32)
bv=int32(uint32(x)>>15)
*_u8(a,uint32(b+165))=uint8(bv)
bw=int32(uint32(x)>>7)
*_u8(a,uint32(b+164))=uint8(bw)
bx=int32(uint32(w)>>(uint(as)%32))&aD|x<<(uint(aD)%32)
*_u8(a,uint32(b+163))=uint8(bx)
y=ar+x>>(uint(f)%32)
by=int32(uint32(y)>>(uint(aE)%32))
*_u8(a,uint32(b+168))=uint8(by)
bz=int32(uint32(y)>>(uint(Y)%32))
*_u8(a,uint32(b+167))=uint8(bz)
bA=y<<(uint(J)%32)|int32(uint32(x&58720256)>>23)
*_u8(a,uint32(b+166))=uint8(bA)
z=aq+y>>(uint(e)%32)
bB=int32(uint32(z)>>12)
*_u8(a,uint32(b+171))=uint8(bB)
bC=int32(uint32(z)>>(uint(aA)%32))
*_u8(a,uint32(b+170))=uint8(bC)
bD=z<<(uint(aA)%32)|int32(uint32(y&31457280)>>(uint(aG)%32))
*_u8(a,uint32(b+169))=uint8(bD)
K=V+z>>(uint(f)%32)
bE=int32(uint32(K)>>(uint(aF)%32))
*_u8(a,uint32(b+174))=uint8(bE)
bF=int32(uint32(K)>>(uint(X)%32))
*_u8(a,uint32(b+173))=uint8(bF)
bG=int32(uint32(K&33292288)>>(uint(aH)%32))
*_u8(a,uint32(b+175))=uint8(bG)
bH=K<<(uint(Z)%32)|int32(uint32(z&66060288)>>20)
*_u8(a,uint32(b+172))=uint8(bH)
aI=l0+31
bI=int32(*_u8(a,uint32(aI)))
bJ=int32(*_u8(a,uint32(b)+144))
bK=bI^bJ<<7
*_u8(a,uint32(aI))=uint8(bK)
m.G0=b+176
return
}
func Fn37104(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,b,d,h,i,j,e,k,l,f int32
c=0
*_i32(a,uint32(l2))=c
if l0==c{f=c
goto a
}
if l1==0{f=c
goto a
}
g=int32(*_u8(a,uint32(l1)))
if g==58{e=l1
goto b
}
b=1
d=g
d:if d==0{e=l1
goto b
}
if d!=58{goto e
}
i=Fn15102(m,l0,l1,b-1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
*_i32(a,uint32(l2))=i
e=l1+b
b:k=Fn15102(m,l0,e,-1)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
f=k
a:return f
e:h=int32(*_u8(a,uint32(l1+b)))
b=b+1
d=h
goto d
c:return 0
}
func Fn37139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,l,b,n,f,g,e,h,i,j,k,o,p,q,r,s int32
var t,u,d int32
c=0
if l0==c{d=c
goto a
}
if l1==0{d=c
goto a
}
if l2==0{d=c
goto a
}
l= *_i32(a,uint32(l1)+4)
if l!=1{d=c
goto a
}
b=Fn37095(m,l1,l2,l3)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if b==0{goto d
}
*_i32(a,uint32(l4))=1
if b==0{goto c
}
g=int32(*_u8(a,uint32(b)))
if g==0{goto c
}
e=b
h=g
e:if 123==h{goto f
}
i=e+1
j=int32(*_u8(a,uint32(i)))
if j!=0{e=i
h=j
goto e
}
c:k=0
g:if k!=0{goto h
}
q= *_i32(a,uint32(l0)+184)
r=Fn15102(m,q,b,-1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
d=r
a:return d
b:return 0
d:f=0
*_i32(a,uint32(l4))=f
return f
f:k=e
goto g
h:o= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
return 0
}
func Fn37362(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var d,e,f,g,b,h,i,c int32
d=0
if 4294967295<uint64(l1){c=d
goto a
}
if l0==0{goto b
}
g=Fn38022(m,24)
a=m.M
if g==0{c=d
goto a
}
b=g
h=l0
c: *_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=h
i=1
*_u8(a,uint32(b))=uint8(i)
*_u8(a,uint32(b)+1)=uint8(base.B2i32(l0==0))
c=b
a:return c
b:e=Fn38022(m,base.I32_wrap_i64(l1))
a=m.M
if e==0{c=d
goto a
}
f=Fn38022(m,24)
a=m.M
if f!=0{b=f
h=e
goto c
}
Fn38023(m,e)
a=m.M
return 0
}
func Fn37378(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var g,h,u,i,j,c,d,v,k,e int32
var l,n,b,w,f,o,p,q,r,s,t int64
if l1==0{e=1
goto a
}
g=l0+16
l=16
if l1!=0{goto c
}
d:c=1
b:if c==0{e=0
goto a
}
f= *_i64(a,uint32(l0)+8)
o= *_i64(a,uint32(l0)+16)
if uint64(f)<uint64(o){goto e
}
t=o
f: *_i64(a,uint32(l0)+8)=t
e=1
a:return e
c:n= *_i64(a,uint32(g))
b=n+l1
if uint64(n)<=uint64(b){goto g
}
h:h=0
Fn37398(m,l2,14,h)
a=m.M
c=h
goto b
i:u= *_i32(a,uint32(l0))
i=Fn38025(m,u,base.I32_wrap_i64(l*b))
a=m.M
if i==0{goto j
}
*_i64(a,uint32(g))=b
*_i32(a,uint32(l0))=i
goto d
g:w=base.I64_div_u_s(int64(4294967295),l)
if uint64(b)<=uint64(w){goto i
}
goto h
j:j=0
Fn37398(m,l2,14,j)
a=m.M
c=j
goto b
e:p=f
d=base.I32_wrap_i64(f)<<4
k:v= *_i32(a,uint32(l0))
k=v+d
q=0
*_i64(a,uint32(k)+5)=q
*_i64(a,uint32(k))=q
r=p+1
s= *_i64(a,uint32(l0)+16)
if uint64(r)<uint64(s){p=r
d=d+16
goto k
}
t=s
goto f
}
func Fn37424(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var j,e,f,b,c,k,l,n,g,o,p,h,q,d,r,i int32
if l3!=0{goto c
}
f=0
d:b=l0+8
c=Fn37508(m,l0,l1,l2,f,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c!=0{goto e
}
i=0
f:return i
c:j=int32(*_u8(a,uint32(l3)))
if j!=0{goto g
}
e=0
h:f=e
goto d
g:e=l3
goto h
a:return 0
e:l=Fn37488(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<0{goto i
}
d=Fn38022(m,16)
a=m.M
if d==0{goto j
}
*_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
*_i32(a,uint32(d)+12)=c
i=d
goto f
i:if c==0{goto k
}
g=Fn37471(m,c)
a=m.M
if b==0{goto b
}
o= *_i32(a,uint32(g))
*_i32(a,uint32(b))=o
p= *_i32(a,uint32(g)+4)
h=p
l: *_i32(a,uint32(b)+4)=h
b:Fn37479(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
k:if b==0{goto b
}
*_i32(a,uint32(b))=18
h=0
goto l
j:if b!=0{goto m
}
n:Fn37479(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
m: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=14
goto n
}
func Fn37528(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,c,h,d,i,j,e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b))=438
c=Fn14064(m,g,67108864,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c<0{goto b
}
d=Fn37915(m,c,9137603)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+28)=d
if d!=0{e=1
goto c
}
d:j= *(*int32)(unsafe.Add(a,_consts[91]))
if l0!=0{goto e
}
f:e=0
c:m.G0=b+16
return e
a:return 0
b: *_i32(a,uint32(l0)+28)=0
goto d
e: *_i32(a,uint32(l0)+4)=j
*_i32(a,uint32(l0))=11
goto f
}
func Fn37684(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,i,b,j,e,f,g,k,h,c int32
d=8
if l3!=1{c=d
goto a
}
i=int32(*_u8(a,uint32(l2)))
if 40<uint32(i){c=d
goto a
}
b=Fn37541(m,96,l1)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if b==0{goto c
}
e=int32(*_u8(a,uint32(l2)))
if e!=40{goto d
}
h= -1
e: *_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b))=h
*_i32(a,uint32(l0))=b
c=0
a:return c
b:return 0
c:return 5
d:f=1
g=e&f|2
*_i32(a,uint32(b))=g
k=int32(*_u8(a,uint32(l2)))
h=g<<(uint(int32(uint32(k)>>(uint(f)%32))+11)%32)
goto e
}
func Fn37776(m*base.Module,l0 int32)int32{a:=m.M
var t,f,k,u,c,e,v,w,l,n,o,x,d,b,g,p int32
var y,h,q,r,i,z,j,s int32
_,_=v,z
t=m.G0
f=t-16
m.G0=f
k=Fn14097(m,l0,f+12,28254700,28254704,1)
a=m.M
if k== -1{goto f
}
u= *(*int32)(unsafe.Add(a,_consts[94]))
c=Fn37757(m,k,u,67117060)
a=m.M
if c== -1{j=0
goto b
}
e=0
v=base.B2i32(c<e)
if c<e{goto c
}
w= *(*int32)(unsafe.Add(a,_consts[92]))
if w<=c{goto c
}
l= *(*int32)(unsafe.Add(a,_consts[93]))
if l==0{goto g
}
n=l+c*20
o= *_i32(a,uint32(n))
if 0<=o{d=o
goto a
}
x=int32(*_u8(a,uint32(n)+8))
if x!=1{d=c
goto a
}
*(*int32)(unsafe.Add(a,_consts[91]))=8
i=0
h:if i!=0{j=i
goto b
}
z=Fn14042(m,c)
a=m.M
j=0
b:s=j
i:m.G0=f+16
return s
f: *(*int32)(unsafe.Add(a,_consts[91]))=44
s=0
goto i
d:i=r
goto h
a:b=Fn38022(m,40)
a=m.M
if b!=0{goto j
}
q=0
k:r=q
goto d
c:if c<e{r=e
goto d
}
d=c
goto a
g:d=c
goto a
j:g=Fn38022(m,4096)
a=m.M
*_i32(a,uint32(b)+16)=g
if g==0{goto l
}
p=Fn37749(m,d,g,4096,0,b+28)
a=m.M
if p!=0{goto m
}
*_i64(a,uint32(b)+32)=4294967296
*_i64(a,uint32(b)+20)=17592186044416
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b))=d
h=b
e:q=h
goto k
l:Fn38023(m,b)
a=m.M
h=0
goto e
m:y= *_i32(a,uint32(b)+16)
Fn38023(m,y)
a=m.M
Fn38023(m,b)
a=m.M
*(*int32)(unsafe.Add(a,_consts[91]))=p
h=0
goto e
}
func Fn37857(m*base.Module,l0 float64)float64{var l,f int32
var d,a,i,g,n,o,p,b,q,r,j,s,k,c,t,h float64
var u,w,x float64
var e,v int64
l=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>52))&2047
if uint32(l)<=1023{goto e
}
if uint32(l)<=1048{goto f
}
x=Fn37880(m,l0)
return base.F64_add(x,float64(0.6931471805599453))
e:d=base.F64_add(l0,float64(-1))
a=base.F64_add(d,base.F64_sqrt(base.F64_add(base.F64_mul(d,d),base.F64_add(d,d))))
i=float64(0)
e=base.I64_reinterpret_f64(a)
if e<=4601133429810003967{goto g
}
if uint64(e)<=9218868437227405311{goto b
}
h=a
a:return h
c:h=t
goto a
d:j=base.F64_div(b,base.F64_add(b,float64(2)))
s=base.F64_mul(b,base.F64_mul(b,float64(0.5)))
k=base.F64_mul(j,j)
c=base.F64_mul(k,k)
t=base.F64_add(base.F64_mul(q,float64(0.6931471803691238)),base.F64_add(b,base.F64_sub(base.F64_add(base.F64_mul(j,base.F64_add(s,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(k,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),r),s)))
goto c
b:g=base.F64_add(a,float64(1))
v=base.I64_reinterpret_f64(g)
f=base.I32_wrap_i64(int64(uint64(v)>>32))+614242
if uint32(f)<=1129316351{goto h
}
o=i
i:p=base.F64_convert_i32_s(int32(uint32(f)>>20)-1023)
b=base.F64_add(base.F64_reinterpret_i64(v&4294967295|base.I64_extend_i32_u(f&1048575+1072079006)<<32),float64(-1))
q=p
r=base.F64_add(base.F64_mul(p,float64(1.9082149292705877e-10)),o)
goto d
g:if 13830554455654793216<=uint64(e){goto j
}
if uint32(base.I32_wrap_i64(int64(uint64(e)>>31)))<2034237440{goto k
}
if 13822319959671308288<=uint64(e){goto b
}
b=a
q=i
r=i
goto d
j:if base.F64_eq(a,float64(-1))!=0{t=math.Float64frombits(uint64(0xfff0000000000000))
goto c
}
h=base.F64_div(base.F64_sub(a,a),float64(0))
goto a
k:h=a
goto a
h:if 1074790399<uint32(f){goto l
}
n=base.F64_sub(a,base.F64_add(g,float64(-1)))
m:o=base.F64_div(n,g)
goto i
l:n=base.F64_add(base.F64_sub(a,g),float64(1))
goto m
f:u=float64(-1)
w=Fn37880(m,base.F64_add(base.F64_add(l0,l0),base.F64_div(u,base.F64_add(l0,base.F64_sqrt(base.F64_add(base.F64_mul(l0,l0),u))))))
return w
}
func Fn37862(m*base.Module,l0 float64)float64{var b,n,o,a,i,f,p,q,r,c,s,t,j,u,k,d float64
var v,g,l,w float64
var x,e,y int64
var z,h int32
b=base.F64_abs(l0)
x=base.I64_reinterpret_f64(l0)
z=base.I32_wrap_i64(int64(uint64(x)>>52))&2047
if uint32(z)<=1021{goto e
}
o=base.F64_div(b,base.F64_sub(float64(1),b))
a=base.F64_add(o,o)
f:i=float64(0)
e=base.I64_reinterpret_f64(a)
if e<=4601133429810003967{goto g
}
if uint64(e)<=9218868437227405311{goto b
}
g=a
a:l=base.F64_mul(g,float64(0.5))
h:if x<0{goto i
}
w=l
j:return w
e:if uint32(z)<991{l=b
goto h
}
n=base.F64_add(b,b)
a=base.F64_add(n,base.F64_div(base.F64_mul(b,n),base.F64_sub(float64(1),b)))
goto f
c:g=v
goto a
d:j=base.F64_div(c,base.F64_add(c,float64(2)))
u=base.F64_mul(c,base.F64_mul(c,float64(0.5)))
k=base.F64_mul(j,j)
d=base.F64_mul(k,k)
v=base.F64_add(base.F64_mul(s,float64(0.6931471803691238)),base.F64_add(c,base.F64_sub(base.F64_add(base.F64_mul(j,base.F64_add(u,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(k,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),t),u)))
goto c
b:f=base.F64_add(a,float64(1))
y=base.I64_reinterpret_f64(f)
h=base.I32_wrap_i64(int64(uint64(y)>>32))+614242
if uint32(h)<=1129316351{goto k
}
q=i
l:r=base.F64_convert_i32_s(int32(uint32(h)>>20)-1023)
c=base.F64_add(base.F64_reinterpret_i64(y&4294967295|base.I64_extend_i32_u(h&1048575+1072079006)<<32),float64(-1))
s=r
t=base.F64_add(base.F64_mul(r,float64(1.9082149292705877e-10)),q)
goto d
g:if 13830554455654793216<=uint64(e){goto m
}
if uint32(base.I32_wrap_i64(int64(uint64(e)>>31)))<2034237440{goto n
}
if 13822319959671308288<=uint64(e){goto b
}
c=a
s=i
t=i
goto d
m:if base.F64_eq(a,float64(-1))!=0{v=math.Float64frombits(uint64(0xfff0000000000000))
goto c
}
g=base.F64_div(base.F64_sub(a,a),float64(0))
goto a
n:g=a
goto a
k:if 1074790399<uint32(h){goto o
}
p=base.F64_sub(a,base.F64_add(f,float64(-1)))
p:q=base.F64_div(p,f)
goto l
o:p=base.F64_add(base.F64_sub(a,f),float64(1))
goto p
i:w=base.F64_neg(l)
goto j
}
func Fn37964(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var e,a,c,d,f,g int32
e=m.G0
a=e-144
m.G0=a
if l1!=0{c=l0
}else{c=a+142
}
*(*int32)(unsafe.Add(b,uint32(a)+132))=c
d=0
*(*int32)(unsafe.Add(b,uint32(a)+136))=l1-base.B2i32(l1!=d)
base.MemoryFill(m,a,d,int32(128))
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(d)
*(*int32)(unsafe.Add(b,uint32(a)+72))= -1
*(*int32)(unsafe.Add(b,uint32(a)+32))=23809
*(*int32)(unsafe.Add(b,uint32(a)+76))=a+132
*(*int32)(unsafe.Add(b,uint32(a)+40))=a+143
f=Fn38011(m,a,l2,l3)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+144
return f
}
func Fn37970(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var i,j,k,a,b,c,d,f,l,g,e,h,n int32
i=m.G0
j=m.G4
if i-j<65536{goto a
}
k=m.G0
m.G0=k-32
if l2!=0{goto b
}
c:h=0
d:n=m.G0
m.G0=n+32
return h
a:base.Wasm_trap_unreachable()
for{}
b:a=l1
b=l2
e:c=int32(uint32(b)>>1)
d=a+c*l3
f=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l0,d)
l=m.ExcPending
if l!=0{goto f
}
if f<0{goto g
}
if f==0{h=d
goto d
}
g=l3+d
e=b+(c^ -1)
h:if e!=0{a=g
b=e
goto e
}
goto c
f:return 0
g:g=a
e=c
goto h
}
func Fn37986(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var g,j,h,c,a,d,k,l,n,o,p,e,b,q,i,r int32
g=0
j=int32(*(*uint8)(unsafe.Add(f,uint32(l0))))
if j==g{e=l1
b=g
goto a
}
h=l0+1
c=l1
a=j
c:d=int32(*(*uint8)(unsafe.Add(f,uint32(c))))
if d==0{goto d
}
if a==d{goto b
}
if uint32(a-65)<26{goto e
}
k=a
f:if uint32(d-65)<26{goto g
}
l=d
h:if k==l{goto b
}
e=c
b=a
a:if uint32(b-65)<26{goto i
}
q=b
j:i=int32(*(*uint8)(unsafe.Add(f,uint32(e))))
if uint32(i-65)<26{goto k
}
r=i
l:return q-r
m:e=o
b=g
goto a
d:e=c
b=a
goto a
b:n=1
o=c+n
p=int32(*(*uint8)(unsafe.Add(f,uint32(h))))
if p!=0{h=h+n
c=o
a=p
goto c
}
goto m
e:k=a|32
goto f
g:l=d|32
goto h
i:q=b|32
goto j
k:r=i|32
goto l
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
