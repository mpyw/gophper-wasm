//go:build !arm64 && !amd64

package p265
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p264"
"math"
"unsafe"
)
func Fn145(m*base.Module,l0 int32)int32{a:=m.M
var b,g,h,d,i,e,j,c,k,f int32
b=Fn13540(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=int32(*_u8(a,uint32(l0-8)))
if h==1{goto b
}
f=b
c:return f
a:return 0
b:d= *_i32(a,uint32(b))
if 2<=uint32(d){goto d
}
c=b
e:Fn263(m,l0-16,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=c
goto c
d:i=int32(*_u8(a,uint32(b)+4))
if i&64==0{goto f
}
g:e=Fn13279(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+24)=e
c=e
goto e
f: *_i32(a,uint32(b))=d-1
goto g
}
func Fn303(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,c,j,b,k,d,e,f,l,n int32
var o,p int64
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
c= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(c)+292)
b=m.T0[j].(func(*base.Module,int32)int32)(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=16
e=b-d
f=l0-d
o= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=o
p= *_i64(a,uint32(f))
*_i64(a,uint32(e))=p
Fn13604(m,b,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=m.G0
m.G0=n+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn331(m*base.Module,l0 int64,l1 int64,l2 int64)int32{h:=m.M
var c,d,a,b int32
var e,f,g int64
c=0
if uint64(l1-13)<18446744073709551604{b=c
goto a
}
if l2<=0{b=c
goto a
}
if l0&3==0{goto d
}
b:a=9854304
c:g=int64(*(*int32)(unsafe.Add(h,uint32(a+base.I32_wrap_i64(l1)<<2))))
b=base.B2i32(l2<=g)
a:return b
d:d=9854240
e=base.I64_rem_s(l0,int64(100))
if e!=0{a=d
goto c
}
f=base.I64_rem_s(l0,int64(400))
if f==0{a=d
goto c
}
goto b
goto b
}
func Fn375(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,h,i,j,b,k,c,f,g int32
d=Fn37997(m,l1)
a=m.M
e= *_i32(a,uint32(l0)+60)
if e!=0{goto a
}
b:i=Fn11471(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
*_i32(a,uint32(l0)+60)=i
if d!=0{goto d
}
e:return
a:Fn11415(m,e)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l0)+60)=0
goto b
}
c:return
d:b=0
f:k= *_i32(a,uint32(l0)+60)
c=int32(*_u8(a,uint32(l1+b)))
if uint32(c-97)<26{goto g
}
f=c
h: *_u8(a,uint32(k+b))=uint8(f)
g=b+1
if d!=g{b=g
goto f
}
goto e
g:f=c&95
goto h
}
func Fn393(m*base.Module,l0 int32,l1 int32){a:=m.M
var d int64
var b,e,f,g,c,h,i,j,k,l int32
d= *_i64(a,uint32(l0)+176)
b=Fn359(m,d,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0)+64)=l1
f= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+56)=f
g= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+68)=g
c= *_i32(a,uint32(l0)+60)
if c!=0{goto c
}
b:i= *_i32(a,uint32(b)+12)
j=Fn11471(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+60)=j
Fn377(m,b)
a=m.M
l=m.ExcPending
if l==0{*_i32(a,uint32(l0)+216)=3
*_i32(a,uint32(l0)+192)=1
return
}
a:return
c:Fn11415(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,c,i,d,e,b,j,k,f,g int32
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(c)+12)=l4
Fn421(m,1,0,l3,l4,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{return
}
d= *(*int32)(unsafe.Add(a,_consts[0]))
if d==0{}else{e= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d+24))=e
if e!=0{b=e+8
}else{b=0
}
if b==0{}else{j= *_i32(a,uint32(b)+16)
if j!=0{}else{k=Fn37997(m,l0)
a=m.M
f=k+1
g=Fn38022(m,f)
a=m.M
if g==0{}else{if f==0{}else{base.MemoryCopy(m,g,l0,f)
}
}
*_i32(a,uint32(b)+16)=g
}
}
}
m.G0=c+16
return
}
func Fn444(m*base.Module,l0 int32)int32{a:=m.M
var d,b,h,e,f,g,i,c int32
d=0
if l0==d{c=d
goto a
}
b= *_i32(a,uint32(l0))
if b==0{c=d
goto a
}
h= *_i32(a,uint32(b)+4)
e=h-1
*_i32(a,uint32(b)+4)=e
if e!=0{c=e
goto a
}
f= *_i32(a,uint32(b))
if f!=0{goto b
}
c:g= *_i32(a,uint32(b)+8)
if g!=0{goto d
}
e:Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto f
}
c=0
a:return c
b: *_i32(a,uint32(f))=0
goto c
d: *_i32(a,uint32(g))=0
goto e
f:return 0
}
func Fn445(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,b,f,d int32
c= *_i32(a,uint32(l0)+4)
if c!=0{e= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=e+1
return
}
if l1==0{return
}
b=Fn11437(m)
a=m.M
f=m.ExcPending
if f!=0{return
}
*_i32(a,uint32(b)+20)=1
*_i32(a,uint32(b))=l1
*_i32(a,uint32(l0)+4)=b
d=0
*_u16(a,uint32(b)+24)=uint16(d)
*_i32(a,uint32(b)+16)=10237680
*_i32(a,uint32(b)+12)=d
*_i64(a,uint32(b)+4)=4294967296
return
}
func Fn449(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,i,j,f,g,h,k,l,c int32
d=0
*_u8(a,uint32(l1))=uint8(d)
e=9844351
b= *_i32(a,uint32(l0)+12)
if b==d{c=e
goto a
}
i= *_i32(a,uint32(b)+4)
if i!=3{goto b
}
j= *_i32(a,uint32(b)+24)
if j!=0{goto b
}
f= *_i32(a,uint32(b)+40)
if f!=0{goto c
}
g=9844351
d:return g
a:return c
b:h=Fn15408(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
if h==0{c=e
goto a
}
l=1
*_u8(a,uint32(l1))=uint8(l)
c=h
goto a
c:g=f
goto d
e:return 0
}
func Fn488(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d,e,f,g,h,i,j int32
Fn11233(m,8559508)
a=m.ExcPending
if a!=0{goto a
}
Fn11233(m,8559527)
b=m.ExcPending
if b!=0{goto a
}
Fn11252(m,8785150)
c=m.ExcPending
if c!=0{goto a
}
Fn11252(m,8570539)
d=m.ExcPending
if d!=0{goto a
}
Fn11252(m,9433088)
e=m.ExcPending
if e!=0{goto a
}
Fn11252(m,9425250)
f=m.ExcPending
if f!=0{goto a
}
Fn11252(m,9412251)
g=m.ExcPending
if g!=0{goto a
}
Fn11252(m,9402249)
h=m.ExcPending
if h!=0{goto a
}
Fn11251(m,8694144,218)
i=m.ExcPending
if i!=0{goto a
}
Fn13408(m,l1,l0)
j=m.ExcPending
if j==0{return 0
}
a:return 0
}
func Fn563(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,b,c,e,f,g,h int32
a=l0
b=l1
c=0
a:for{e=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
switch e{case 0:break a
default: *(*uint8)(unsafe.Add(d,uint32(b)))=uint8(e)
f=1
a=a+f
b=b+f
continue
case 10,13:g=1
a=a+g
c=c+g
continue
}
break
}
h=0
*(*uint8)(unsafe.Add(d,uint32(b)))=uint8(h)
return c
}
func Fn667(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,f,g,c,a,h,d,i int32
e=m.G0
f=m.G4
if e-f<65536{base.Wasm_trap_unreachable()
for{}
}else{g=m.G0
m.G0=g-32
if l0!=0{c=l0
}else{c=333
}
a=m.T0[c].(func(*base.Module,int32,int32)int32)(m,12,0)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+8))=0
*(*int32)(unsafe.Add(b,uint32(a)))=c
if l1!=0{d=l1
}else{d=332
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=d
}else{}
i=m.G0
m.G0=i+32
return a
}
}
func Fn783(m*base.Module,l0 int32){a:=m.M
var b,c,e,f,d,g,h,i,j int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+8)
if c==0{goto a
}
e=int32(*_u8(a,uint32(c)+4))
if e&64!=0{goto a
}
f= *_i32(a,uint32(c))
d=f-1
*_i32(a,uint32(c))=d
if d!=0{goto a
}
Fn11415(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:h=int32(*_u8(a,uint32(b)+32))
if h!=1{goto c
}
d:Fn11415(m,b)
a=m.M
j=m.ExcPending
if j==0{return
}
b:return
c:Fn13803(m,b+24)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(b)+32)=0
goto d
}
func Fn786(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,i,c,j,d,k,e,l,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(b-24))
if i!=0{goto b
}
c:d=0
Fn13876(m,d,9048336,d)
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
e:e= *_i32(a,uint32(c))
if e==0{goto f
}
l=int32(*_u16(a,uint32(e)+144))
f=l
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(f)
return
b:c= *_i32(a,uint32(b-20))
j=int32(*_u8(a,uint32(c)+8))
if j!=0{goto e
}
goto c
f:f=0
goto g
}
func Fn802(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h int32
c=m.G0
b=c-32
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+20)=9066992
*_i32(a,uint32(b)+16)=8467095
Fn9007(m,2,b+16)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+4)=24559936
*_i32(a,uint32(b))=8405158
Fn9007(m,2,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn9008(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn11006(m,l0)
a=m.M
h=m.ExcPending
if h==0{m.G0=b+32
return
}
a:return
}
func Fn839(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e int64
var d,f,b,g,c,h,i int32
e= *(*int64)(unsafe.Add(a,_consts[1]))
if e==0{goto c
}
d:f=1
*(*uint8)(unsafe.Add(a,_consts[2]))=uint8(f)
b=Fn10974(m,l0,l1,445,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto e
}
b:return b
c:if l2!=0{goto f
}
d=16384
g: *(*int64)(unsafe.Add(a,_consts[1]))=base.I64_extend_i32_u(d)
goto d
f:d=l2
goto g
a:return 0
e:c=Fn11470(m,1,136)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(c)+36)=435
*_i32(a,uint32(c)+32)=436
Fn10979(m,b,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn840(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,d,c,g,h,i,j,k,l,n,o,b int32
e= *(*int32)(unsafe.Add(a,_consts[3]))
if e==0{goto c
}
f= *(*int32)(unsafe.Add(a,_consts[4]))
d=f
d:if 0<d{goto e
}
f:b=0
a:return b
c:d=0
goto d
e:c= -1
g=Fn10981(m,l0,l1,8738873,23)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g!=0{b=c
goto a
}
i=Fn10981(m,l0,l1,8663255,12)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=0{b=c
goto a
}
k=Fn10981(m,l0,l1,8663328,17)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k!=0{b=c
goto a
}
n=Fn10981(m,l0,l1,8658363,12)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{b=c
goto a
}
goto f
b:return 0
}
func Fn859(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,g,h,d,e,i,j,k int32
_=i
b= *_i32(a,uint32(l0)+4)
if l1==0{goto b
}
c= *_i32(a,uint32(b))
if c==0{goto c
}
g=Fn15025(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b))=0
d=g
d:e= *_i32(a,uint32(b)+4)
if e!=0{goto e
}
f:Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return d
b:Fn11415(m,b)
a=m.M
f=m.ExcPending
if f==0{return-1
}
a:return 0
c:d= -1
goto d
e:i=Fn11207(m,e,3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto f
}
func Fn862(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,g,b,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
switch l1-6{case 0,5:goto b
default:c= -2
}
c:l=m.G0
m.G0=l+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(g)+4)
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+32)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,l1,l2,l3)
a=m.M
k=m.ExcPending
if k==0{c=j
goto c
}
return 0
}
func Fn871(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var d,b,g,e,h,f,i,j,c int32
var k int64
d= -1
if l1==0{c=d
goto a
}
b= *_i32(a,uint32(l1)+8)
if b==0{c=d
goto a
}
g=Fn14996(m,b)
a=m.M
if g!=0{goto b
}
f=0
*_i32(a,uint32(b)+4)=f
i=1
*_u8(a,uint32(b)+77)=uint8(i)
j= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b))=j
k= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+12)=k
c=f
a:return c
b:e=0
Fn10898(m,e,2,8892041,e)
a=m.M
h=m.ExcPending
if h==0{return-1
}
return 0
}
func Fn928(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,g,e,h,i,c,f int32
d= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+4)
if b==g{goto a
}
c=b
f=d
b: *_i32(a,uint32(l0)+8)=c+1
*_i32(a,uint32(f+c<<2))=l1
return
a: *_i32(a,uint32(l0)+4)=b<<1
e=Fn11463(m,d,b<<3)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l0))=e
i= *_i32(a,uint32(l0)+8)
c=i
f=e
goto b
}
return
}
func Fn935(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,d,S,k,T,o,g,l,U,p,V,W,q,h,r int32
var X,e,f,s,Y,n,t,u,Z,v,aa,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,P int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+144)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
k=d+96
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
o=0
*_i32(a,uint32(k)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto a
}
l=d+128
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[5]))
W= *_i32(a,uint32(V+p))
q=W
d:h= *_i32(a,uint32(q))
r=h+g<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
y=g&3
if y!=0{goto f
}
E=l
F=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=E
c=F
h:ae= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(c))
*_i64(a,uint32(b))=af
G=24
ag= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ag
H=16
ah= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ah
I=40
ai= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ai
J=32
aj= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=aj
K=48
ak= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ak
L=56
al= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=al
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a: *_i32(a,uint32(d)+116)=27970192
P=0
*_i64(a,uint32(d)+48)=P
*_i64(a,uint32(d)+28)=P
ab=0
*_u16(a,uint32(d))=uint16(ab)
return k
b:return 0
c:q=l0+32
goto d
e:e=l
f=h
i:s=4
Y= *_i32(a,uint32(f+s))
n= *_i32(a,uint32(f))
t=8
u= *_i32(a,uint32(f+t))
*_i32(a,uint32(e+t))=u
*_i32(a,uint32(e+s))=Y
*_i32(a,uint32(e))=n
if u&65280!=0{goto j
}
k:v=12
aa= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=aa
w=16
x=f+w
if x!=r{e=e+w
f=x
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:i=l
z=y
j=h
l:ac= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ac
ad= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ad
A=16
B=i+A
C=j+A
D=z-1
if D!=0{i=B
z=D
j=C
goto l
}
E=B
F=C
goto g
}
func Fn945(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,c,g,d,h,i,j int32
var k int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
c=b-96
g=int32(*_u16(a,uint32(c)))
if g==0{goto d
}
i=int32(*_u16(a,uint32(b-32)))
if i==0{goto e
}
a:k= *_i64(a,uint32(b-24))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
return
c:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
b:return
d:d=0
Fn13876(m,d,8641966,d)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
return
e:Fn946(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
goto a
}
func Fn947(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,c,g,d,h,i,j int32
var k int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
c=b-96
g=int32(*_u16(a,uint32(c)))
if g==0{goto d
}
i=int32(*_u16(a,uint32(b-32)))
if i==0{goto e
}
a:k=int64(*_u32(a,uint32(b-16)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
return
c:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
b:return
d:d=0
Fn13876(m,d,8641966,d)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
return
e:Fn946(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
goto a
}
func Fn948(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,c,g,d,h,i,j int32
var k int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
c=b-96
g=int32(*_u16(a,uint32(c)))
if g==0{goto d
}
i=int32(*_u16(a,uint32(b-32)))
if i==0{goto e
}
a:k= *_i64(a,uint32(b-8))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
return
c:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
b:return
d:d=0
Fn13876(m,d,8641966,d)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
return
e:Fn946(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
goto a
}
func Fn1296(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,d,h,b,e,i,j,k,l,f,n,o int32
g=int32(*_u8(a,uint32(l1)))
if g!=91{goto b
}
c=93
d=Fn37989(m,l1,c)
a=m.M
h=int32(*_u8(a,uint32(d)))
if h==c{goto c
}
b=0
d:if b==0{goto b
}
e=l1+1
i=Fn11472(m,e,b-e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0))=i
f=b+1
e:n=Fn11471(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+4)=n
return
b:k=Fn11471(m,9844351)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0))=k
f=l1
goto e
c:b=d
goto d
a:return
}
func Fn1379(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,d,h,i,j,k,l int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c-16))
if d==0{goto d
}
k= *_i32(a,uint32(d))
Fn1773(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:m.G0=b+16
return
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto a
}
b:return
d:h= *_i32(a,uint32(c)+16)
i= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b))=i
Fn13876(m,0,9202913,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
goto a
}
func Fn1418(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j,k int32
c= *(*int32)(unsafe.Add(a,_consts[6]))
b=m.T0[c].(func(*base.Module,int32)int32)(m,80)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
base.MemoryFill(m,b,int32(0),int32(80))
*_i32(a,uint32(b)+4)=12
e=Fn15578(m,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+8)=e
g=Fn15578(m,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+52)=g
i=Fn15578(m,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+56)=i
if l0!=0{goto b
}
c:return b
a:return 0
b: *_i32(a,uint32(b)+20)=l0
k= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+32)=k
goto c
}
func Fn1436(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,j,t,c,u,k,l,v,d,n,w,e,g,h,o,x int32
var y,p,z,b,q,i,r,A,B,s int32
f=0
if l0==f{c=f
goto b
}
j= *_i32(a,uint32(l0))
if j==0{c=f
goto b
}
t= *_i32(a,uint32(j))
c=t
b:if c==0{goto d
}
k=0
l= *_i32(a,uint32(l0)+4)
if l==k{i=k
goto c
}
v=int32(*_u8(a,uint32(l)+24))
if v!=2{i=0
goto c
}
d=0
n= *_i32(a,uint32(c)+32)
if n==d{b=d
goto a
}
w= *_i32(a,uint32(n)+4)
if w!=13{b=d
goto a
}
e= *_i32(a,uint32(c)+36)
if e==0{b=d
goto a
}
g= *_i32(a,uint32(e)+16)
h= *(*int32)(unsafe.Add(a,_consts[7]))
if g==h{goto e
}
if g&1!=0{goto f
}
o=g
g:if o!=0{b=d
goto a
}
x= *_i32(a,uint32(e)+8)
y=Fn15581(m,x,h)
a=m.M
if y==0{b=d
goto a
}
p=1
z= *_i32(a,uint32(e)+16)
if z!=0{b=p
goto a
}
*_i32(a,uint32(e)+16)=h
b=p
a:q=b
h:i=q
c:r=Fn1589(m,c,i)
a=m.M
A=m.ExcPending
if A!=0{goto i
}
*_i32(a,uint32(l1))=r
B= *_i32(a,uint32(r)+4)
if B&64!=0{goto j
}
s=262
k: *_i32(a,uint32(l1)+8)=s
return 0
d:Fn1428(m,11,1)
a=m.M
u=m.ExcPending
if u==0{return-1
}
i:return 0
e:q=1
goto h
f:o=0
goto g
j:s=6
goto k
}
func Fn1439(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,i,b,j,d,k,f,g,l,n,o,h int32
c=0
if l0==c{b=c
goto a
}
e= *_i32(a,uint32(l0))
if e==0{b=c
goto a
}
i= *_i32(a,uint32(e))
b=i
a:if b==0{goto c
}
d= *_i32(a,uint32(l0)+4)
if d==0{goto b
}
k= *_i32(a,uint32(d)+8)
f=k+1
if f==0{goto b
}
*_i32(a,uint32(d)+8)=f
b:g=0
l= *_i32(a,uint32(l1))
n=Fn1785(m,b,g,8549002,l+20)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
if n!=0{goto e
}
h= -1
f:return h
c:Fn1428(m,11,1)
a=m.M
j=m.ExcPending
if j==0{return-1
}
d:return 0
e:h=g
goto f
}
func Fn1501(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,h,b,i,d,j,f,k,g,l,n int32
c=0
if l0==c{b=c
goto a
}
e= *_i32(a,uint32(l0))
if e==0{b=c
goto a
}
h= *_i32(a,uint32(e))
b=h
a:if b==0{goto d
}
d= *_i32(a,uint32(l0)+4)
if d==0{goto b
}
j= *_i32(a,uint32(d)+8)
f=j+1
if f==0{goto b
}
*_i32(a,uint32(d)+8)=f
b:Fn1784(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
g= *_i32(a,uint32(l1))
l= *_i32(a,uint32(g)+16)
Fn15428(m,b,g+20,l)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
return 0
d:Fn1428(m,11,1)
a=m.M
i=m.ExcPending
if i==0{return-1
}
c:return 0
}
func Fn1513(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,p,b,q,e,f,h,i,j,r,k,l,n,s,c int32
var t,o,u int32
d=0
if l0==d{b=d
goto b
}
g= *_i32(a,uint32(l0))
if g==0{b=d
goto b
}
p= *_i32(a,uint32(g))
b=p
b:if b==0{goto e
}
e= *_i32(a,uint32(b)+32)
f= *_i32(a,uint32(b)+8)
if e==0{goto a
}
h= *_i32(a,uint32(e)+44)
if h==0{goto c
}
i= *_i32(a,uint32(h)+48)
if i==0{goto c
}
j=Fn15177(m,i,f)
a=m.M
if j!=0{c=j
goto d
}
c:r= *_i32(a,uint32(e)+40)
if r==1{goto a
}
k= *_i32(a,uint32(e)+48)
if k==0{goto a
}
l= *_i32(a,uint32(k)+48)
if l==0{goto a
}
n=Fn15177(m,l,f)
a=m.M
if n!=0{c=n
goto d
}
a:s=Fn15111(m,f)
a=m.M
c=s
d: *_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=c
if c!=0{goto f
}
o=d
g: *_i32(a,uint32(b)+40)=o
Fn1768(m,c,l1,l0)
a=m.M
u=m.ExcPending
if u!=0{goto h
}
return 0
e:Fn1428(m,11,1)
a=m.M
q=m.ExcPending
if q==0{return-1
}
h:return 0
f:t= *_i32(a,uint32(c)+40)
o=t
goto g
}
func Fn1594(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,j,b,k,l,d,e,i,n,f,o,g,p int32
c=0
if l0==c{b=c
goto a
}
h= *_i32(a,uint32(l0))
if h==0{b=c
goto a
}
j= *_i32(a,uint32(h))
b=j
a:if b==0{goto d
}
l= *_i32(a,uint32(b)+4)
if l==18{goto e
}
o= *_i32(a,uint32(b)+20)
g=o
f:if g==0{goto b
}
Fn1735(m,g,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto g
}
return 0
d:Fn1428(m,11,1)
a=m.M
k=m.ExcPending
if k==0{return-1
}
g:return 0
b: *_i32(a,uint32(l1)+8)=1
return 0
e:d= *_i32(a,uint32(l0-8))
if d==0{goto b
}
e=0
if d==e{f=e
goto c
}
i= *_i32(a,uint32(d))
if i==0{f=e
goto c
}
n= *_i32(a,uint32(i))
f=n
c:g=f
goto f
}
func Fn1614(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,h,b,i,e,j,f,g,k int32
c=0
if l0==c{b=c
goto b
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto b
}
h= *_i32(a,uint32(d))
b=h
b:if b==0{goto c
}
e= *_i32(a,uint32(l0)+4)
if e==0{goto a
}
j=int32(*_u8(a,uint32(e)+24))
if j!=2{goto a
}
f= *_i32(a,uint32(b)+4)
if int32(1)<<(uint(f)%32)&2462!=0{goto d
}
g=0
e:if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
return 0
c:Fn1428(m,11,1)
a=m.M
i=m.ExcPending
if i==0{return-1
}
f:return 0
a:Fn1786(m,b,l1,0)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
return 0
d:g=base.B2i32(uint32(f)<=11)
goto e
}
func Fn1670(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,g,h,i,j,k,c int32
var d,l int64
e=m.G0
b=e-16
m.G0=b
Fn1668(m,b,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(b)+8)
if uint32(g)<=1{goto c
}
d= *_i64(a,uint32(b))
if d<0{c=0
goto b
}
l=Fn1671(m,l0-16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=base.B2i32(d<l)
b:m.G0=b+16
return c
a:return 0
c:h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h)+4)
Fn13877(m,i,l1,3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=0
goto b
}
func Fn1711(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,i,c,j,f,d,k,l,g,h,n int32
b=0
if l0==b{c=b
goto a
}
e= *_i32(a,uint32(l0))
if e==0{c=b
goto a
}
i= *_i32(a,uint32(e))
c=i
a:if c==0{goto c
}
f= *_i32(a,uint32(c)+12)
if f!=0{goto d
}
h=b
e:Fn1768(m,h,l1,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
return 0
c:Fn1428(m,11,1)
a=m.M
j=m.ExcPending
if j==0{return-1
}
b:return 0
d:d=f
f:k= *_i32(a,uint32(d)+4)
if k==1{goto g
}
g= *_i32(a,uint32(d)+24)
if g!=0{d=g
goto f
}
h=0
goto e
g:Fn1768(m,d,l1,l0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
return 0
}
func Fn1712(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,i,c,j,f,d,k,l,g,h,n int32
b=0
if l0==b{c=b
goto a
}
e= *_i32(a,uint32(l0))
if e==0{c=b
goto a
}
i= *_i32(a,uint32(e))
c=i
a:if c==0{goto c
}
f= *_i32(a,uint32(c)+16)
if f!=0{goto d
}
h=b
e:Fn1768(m,h,l1,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
return 0
c:Fn1428(m,11,1)
a=m.M
j=m.ExcPending
if j==0{return-1
}
b:return 0
d:d=f
f:k= *_i32(a,uint32(d)+4)
if k==1{goto g
}
g= *_i32(a,uint32(d)+28)
if g!=0{d=g
goto f
}
h=0
goto e
g:Fn1768(m,d,l1,l0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
return 0
}
func Fn1725(m*base.Module,l0 int32)int32{a:=m.M
var c,f,g,d,b,h,i,e int32
var j,k int64
if l0==0{goto a
}
d= *_i32(a,uint32(l0)+4)
if d==0{goto b
}
e=d
c:return e
a:c=Fn11435(m)
a=m.M
f=m.ExcPending
if f==0{g= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(c)+8)=g
j= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(c))=j
return c
}
d:return 0
b:b=Fn11435(m)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
*_i32(a,uint32(l0)+4)=b
i= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(b)+8)=i
k= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(b))=k
e=b
goto c
}
func Fn1920(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,c,b,f,g,h,d,i int32
_=g
e=m.G0
c=e-16
m.G0=c
*_i32(a,uint32(c)+12)=l2
b=Fn13851(m,0,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn11970(m,l0,b+20,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d= *_i32(a,uint32(b)+4)
if d&64!=0{goto b
}
if d&128!=0{goto c
}
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:m.G0=c+16
return
a:return
c:Fn38023(m,b)
a=m.M
goto b
}
func Fn1938(m*base.Module)int32{a:=m.M
var b,e,f,g,c,h int32
var d int64
b=Fn11470(m,1,28)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn11470(m,8,32)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b))=f
c=Fn11437(m)
a=m.M
h=m.ExcPending
if h==0{*_i64(a,uint32(b)+16)=34359738376
*_i32(a,uint32(b)+4)=c
*_i64(a,uint32(b)+8)=0
d= -1
*_i64(a,uint32(c))=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+24)=d
return b
}
a:return 0
}
func Fn1981(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+64)
g= *_i32(a,uint32(f)+8)
h=m.T0[g].(func(*base.Module,int32)int32)(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+64)
k= *_i32(a,uint32(j)+12)
m.T0[k].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1))
Fn1955(m,n,b,h)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn13803(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
m.G0=b+16
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn1992(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,b,g,d,h,i int32
c= *(*int32)(unsafe.Add(a,_consts[10]))
e= *_i32(a,uint32(c)+24)
f= *_i32(a,uint32(c)+16)
b=Fn11462(m,(e-int32(uint32(f^-1)>>30)&1)<<4+56)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i64(a,uint32(b))=0
d=b+8
h= *(*int32)(unsafe.Add(a,_consts[10]))
Fn13598(m,d,h)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+28)=27974632
return d
}
a:return 0
}
func Fn1993(m*base.Module,l0 int32)int32{a:=m.M
var e,f,c,g,h,b,i,d,j,k int32
e=Fn1921(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[10]))
g= *_i32(a,uint32(c)+24)
h= *_i32(a,uint32(c)+16)
b=Fn11462(m,(g-int32(uint32(h^-1)>>30)&1)<<4+56)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i64(a,uint32(b))=0
d=b+8
j= *(*int32)(unsafe.Add(a,_consts[10]))
Fn13598(m,d,j)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(b))=e
*_i32(a,uint32(b)+28)=27974632
return d
}
a:return 0
}
func Fn1997(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,b,g,d,h,i int32
c= *(*int32)(unsafe.Add(a,_consts[11]))
e= *_i32(a,uint32(c)+24)
f= *_i32(a,uint32(c)+16)
b=Fn11462(m,(e-int32(uint32(f^-1)>>30)&1)<<4+56)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i64(a,uint32(b))=0
d=b+8
h= *(*int32)(unsafe.Add(a,_consts[11]))
Fn13598(m,d,h)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+28)=27974840
return d
}
a:return 0
}
func Fn1998(m*base.Module,l0 int32)int32{a:=m.M
var e,f,c,g,h,b,i,d,j,k int32
e=Fn1958(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[11]))
g= *_i32(a,uint32(c)+24)
h= *_i32(a,uint32(c)+16)
b=Fn11462(m,(g-int32(uint32(h^-1)>>30)&1)<<4+56)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i64(a,uint32(b))=0
d=b+8
j= *(*int32)(unsafe.Add(a,_consts[11]))
Fn13598(m,d,j)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(b))=e
*_i32(a,uint32(b)+28)=27974840
return d
}
a:return 0
}
func Fn2014(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,b,g,d,h,i int32
c= *(*int32)(unsafe.Add(a,_consts[12]))
e= *_i32(a,uint32(c)+24)
f= *_i32(a,uint32(c)+16)
b=Fn11462(m,(e-int32(uint32(f^-1)>>30)&1)<<4+56)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i64(a,uint32(b))=0
d=b+8
h= *(*int32)(unsafe.Add(a,_consts[12]))
Fn13598(m,d,h)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+28)=27974736
return d
}
a:return 0
}
func Fn2015(m*base.Module,l0 int32)int32{a:=m.M
var e,f,c,g,h,b,i,d,j,k int32
e=Fn1958(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[12]))
g= *_i32(a,uint32(c)+24)
h= *_i32(a,uint32(c)+16)
b=Fn11462(m,(g-int32(uint32(h^-1)>>30)&1)<<4+56)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i64(a,uint32(b))=0
d=b+8
j= *(*int32)(unsafe.Add(a,_consts[12]))
Fn13598(m,d,j)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(b))=e
*_i32(a,uint32(b)+28)=27974736
return d
}
a:return 0
}
func Fn2028(m*base.Module,l0 int32){a:=m.M
var d,e,b,f,c,g,h,i,j,k int32
d= *_i32(a,uint32(l0)+88)
Fn1940(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b= *_i32(a,uint32(l0)+92)
f= *_i32(a,uint32(b))
c=f-1
*_i32(a,uint32(b))=c
if c==0{goto c
}
h= *_i32(a,uint32(b)+4)
if h&-1008!=0{goto b
}
Fn13207(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:j=int32(*_u8(a,uint32(l0)+56))
if j!=0{goto d
}
e:return
a:return
c:Fn13596(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
d:Fn13803(m,l0+48)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+56)=0
goto e
}
func Fn2035(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,c,f,d,g int32
b= *_i32(a,uint32(l0)+84)
e=int32(*_u8(a,uint32(b)+8))
if e==0{}else{c= *_i32(a,uint32(b))
f= *_i32(a,uint32(b)+4)
d= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=d
*_i32(a,uint32(l1)+4)=f
*_i32(a,uint32(l1))=c
if d&65280==0{}else{g= *_i32(a,uint32(c))
*_i32(a,uint32(c))=g+1
}
}
return
}
func Fn2037(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,b,h,c,i,j,k int32
d= *_i32(a,uint32(l0)+84)
Fn1985(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=int32(*_u8(a,uint32(l0)+56))
if f!=0{goto c
}
d:b= *_i32(a,uint32(l0)+80)
h= *_i32(a,uint32(b))
c=h-1
*_i32(a,uint32(b))=c
if c==0{goto e
}
j= *_i32(a,uint32(b)+4)
if j&-1008==0{goto f
}
b:return
a:return
c:Fn13803(m,l0+48)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+56)=0
goto d
e:Fn13596(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
f:Fn13207(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn2041(m*base.Module,l0 int32){a:=m.M
var b,e,c,f,g,h,d,i int32
var j int64
b= *_i32(a,uint32(l0)+84)
e= *_i32(a,uint32(b)+8)
if e==0{goto b
}
c=l0+48
f= *_i32(a,uint32(l0)+88)
Fn1988(m,b,c,f)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
h=int32(*_u8(a,uint32(l0)+57))
if h==0{goto a
}
d= *_i32(a,uint32(c))
i= *_i32(a,uint32(d))
*_i32(a,uint32(d))=i-1
a:j= *_i64(a,uint32(l0)+96)
*_i64(a,uint32(l0)+96)=j+1
return
b: *_i32(a,uint32(l0)+56)=0
goto a
c:return
}
func Fn2109(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l int32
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
Fn1922(m,g-8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(i-8))
k= *_i32(a,uint32(b)+12)
Fn1933(m,j,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn2276(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,c,h,i int32
if l1==0{goto b
}
d= *_i32(a,uint32(l0))
if d!=0{goto b
}
b=0
Fn2270(m,l0,b,9075861,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return-1
b:f= *_i32(a,uint32(l0)+16)
Fn11415(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i64(a,uint32(l0)+16)=0
c= *_i32(a,uint32(l0)+24)
if c!=0{goto c
}
d: *_i32(a,uint32(l0)+36)= -1
i= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=i& -2
return 0
a:return 0
c:Fn11415(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
goto d
}
func Fn2309(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e,f,g,h,i,j,k int32
_,_,_=e,h,j
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=128
c= *(*int32)(unsafe.Add(a,_consts[13]))
e=Fn37939(m,c,9614441,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn2249(m,c,l1,128)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn37942(m,10,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn37942(m,10,c)
a=m.M
k=m.ExcPending
if k==0{m.G0=b+16
return
}
a:return
}
func Fn2323(m*base.Module,l0 int64)int64{var a,b,c,d,e,f,g int64
a=56
b=65280
c=40
d=16711680
e=24
f=4278190080
g=8
return l0<<(uint(a)%64)|l0&b<<(uint(c)%64)|(l0&d<<(uint(e)%64)|l0&f<<(uint(g)%64))|(int64(uint64(l0)>>(uint(g)%64))&f|int64(uint64(l0)>>(uint(e)%64))&d|(int64(uint64(l0)>>(uint(c)%64))&b|int64(uint64(l0)>>(uint(a)%64))))
}
func Fn2437(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var u,f,j,g,b,h,c,k,i,l,n,d,e,o,p,v int32
var q,r,s,w,t,x int32
u=Fn37990(m,l1,9740302)
a=m.M
if u!=0{goto b
}
r=8623523
c:s=l0-4
if uint32(s)<=3{goto d
}
t=1
e:Fn10896(m,0,t,r,l2)
a=m.M
x=m.ExcPending
if x!=0{goto f
}
return
b:f=8719849
j=int32(*_u8(a,uint32(l1)))
if j==0{goto g
}
g=l1+1
b=f
h=43
c=j
h:k=int32(*_u8(a,uint32(b)))
if c!=k{d=b
e=c
goto a
}
if k==0{d=b
e=c
goto a
}
if h==0{d=b
e=c
goto a
}
i=1
l=b+i
n=int32(*_u8(a,uint32(g)))
if n!=0{g=g+i
b=l
h=h-i
c=n
goto h
}
d=l
e=0
a:o=d
p=e
i:v=int32(*_u8(a,uint32(o)))
if p-v!=0{goto j
}
q=f
k:r=q
goto c
g:o=f
p=0
goto i
j:q=l1
goto k
d:w=int32(*_u8(a,uint32(s)+uint32(_consts[14])))
t=w
goto e
f:return
}
func Fn2638(m*base.Module,l0 int32)int32{b:=m.M
var c,a,e,d int32
c=0
if l0==c{d=c
goto a
}
a=Fn11474(m,36)
b=m.M
e=m.ExcPending
if e!=0{goto b
}
if a==0{d=c
goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=1785
*(*int32)(unsafe.Add(b,uint32(a)))=1786
*(*int32)(unsafe.Add(b,uint32(a)+32))=l0
*(*int32)(unsafe.Add(b,uint32(a)+20))=1787
*(*int32)(unsafe.Add(b,uint32(a)+12))=1788
*(*int32)(unsafe.Add(b,uint32(a)+4))=1789
*(*int32)(unsafe.Add(b,uint32(a)+24))=1790
*(*int32)(unsafe.Add(b,uint32(a)+16))=1791
d=a
a:return d
b:return 0
}
func Fn2848(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,a,d int32
c=1
if l1+l2!=1600{a=c
}else{if 1599<uint32(l1-1){a=c
}else{if l1&7!=0{a=c
}else{base.MemoryFill(m,l0,int32(0),int32(200))
*(*int64)(unsafe.Add(b,uint32(l0)+204))=0
*(*int32)(unsafe.Add(b,uint32(l0)+200))=l1
a=0
}
}
}
if a!=0{}else{d=6
*(*uint8)(unsafe.Add(b,uint32(l0)+216))=uint8(d)
*(*int32)(unsafe.Add(b,uint32(l0)+212))=l3
}
return
}
func Fn2874(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1929
b=128
*_u16(a,uint32(l0)+170)=uint16(b)
c=3
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2878(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1929
b=160
*_u16(a,uint32(l0)+170)=uint16(b)
c=3
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2880(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1929
b=192
*_u16(a,uint32(l0)+170)=uint16(b)
c=3
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2882(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1929
b=224
*_u16(a,uint32(l0)+170)=uint16(b)
c=3
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2884(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1929
b=256
*_u16(a,uint32(l0)+170)=uint16(b)
c=3
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2886(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1930
b=128
*_u16(a,uint32(l0)+170)=uint16(b)
c=4
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2888(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1930
b=160
*_u16(a,uint32(l0)+170)=uint16(b)
c=4
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2889(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1930
b=192
*_u16(a,uint32(l0)+170)=uint16(b)
c=4
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2890(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1930
b=224
*_u16(a,uint32(l0)+170)=uint16(b)
c=4
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2891(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1930
b=256
*_u16(a,uint32(l0)+170)=uint16(b)
c=4
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2892(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1931
b=128
*_u16(a,uint32(l0)+170)=uint16(b)
c=5
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2894(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1931
b=160
*_u16(a,uint32(l0)+170)=uint16(b)
c=5
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2895(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1931
b=192
*_u16(a,uint32(l0)+170)=uint16(b)
c=5
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2896(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1931
b=224
*_u16(a,uint32(l0)+170)=uint16(b)
c=5
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2897(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d,e,f,g int64
*_i64(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+172)=1931
b=256
*_u16(a,uint32(l0)+170)=uint16(b)
c=5
*_u8(a,uint32(l0)+168)=uint8(c)
d= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(l0)+8)=e
f= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(l0)+24)=g
return
}
func Fn2933(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i64(a,uint32(l0)+40)=0
*_i64(a,uint32(l0)+32)=4336155066020087143
*_i64(a,uint32(l0)+24)= -8526495038839145832
*_i64(a,uint32(l0)+16)=8526495042105434608
*_i64(a,uint32(l0)+8)=1167088121787636990
*_i64(a,uint32(l0))= -1167088121787636991
return
}
func Fn2977(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
if l1!=2{goto a
}
b= *_i32(a,uint32(l0)+4)
c=Fn3001(m,l0,l2,9488901)
a=m.M
if c!=0{goto b
}
d= *_i32(a,uint32(b)+96)
if 63<uint32(d){goto c
}
e= -2000
f= *_i32(a,uint32(b)+100)
g=d<<3
if g+8<=f{goto d
}
h=0
e:if f<g{goto f
}
i=h
g:j=i
h:return j
a:return-1
b:j=c
goto h
c:return-2000
d:h=e
goto e
f:i=e
goto g
}
func Fn3026(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,d,S,k,T,p,g,l,U,q,V,W,r,h,s int32
var X,e,f,t,Y,n,u,v,Z,w,aa,x,y,z,i,A int32
var j,B,C,D,E,F,G,b,c,H,I,J,K,L,N,O int32
var P int32
var o,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+72)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=0
*_i64(a,uint32(d)+16)=o
*_i64(a,uint32(d)+8)=o
*_i64(a,uint32(d))=o
k=d+24
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
g= *_i32(a,uint32(l0)+24)
if g==p{goto a
}
l=d+56
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[5]))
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
F=l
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
a: *_i32(a,uint32(d)+44)=27981124
return k
b:return 0
c:r=l0+32
goto d
e:e=l
f=h
i:t=4
Y= *_i32(a,uint32(f+t))
n= *_i32(a,uint32(f))
u=8
v= *_i32(a,uint32(f+u))
*_i32(a,uint32(e+u))=v
*_i32(a,uint32(e+t))=Y
*_i32(a,uint32(e))=n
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
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:i=l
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
func Fn3237(m*base.Module,l0 int32){a:=m.M
var d,e,f,c,b,g,h,i,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
c=l0-8
b= *_i32(a,uint32(c))
if b!=0{goto c
}
d:Fn3096(m,l0-16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn13600(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(c))=0
goto d
}
a:return
}
func Fn3244(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,b,c,h,i,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
Fn13600(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=l0-16
if b!=0{goto d
}
e:l=m.G0
m.G0=l+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:c= *_i32(a,uint32(b)+8)
if c!=0{goto f
}
b: *_i32(a,uint32(b)+8)=0
Fn3096(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto e
f:h= *_i32(a,uint32(c))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn3274(m*base.Module,l0 int32)int32{a:=m.M
var R,S,d,T,k,U,o,g,l,V,p,W,X,q,h,r int32
var Y,e,f,s,Z,n,t,u,aa,v,ab,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,P int32
var Q,ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
R= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(R-int32(uint32(S^-1)>>30)&1)<<4- -64)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
Q=0
*_i64(a,uint32(d)+8)=Q
*_i64(a,uint32(d))=Q
k=d+16
Fn13598(m,k,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
o=0
*_i32(a,uint32(k)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto a
}
l=d+48
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[5]))
X= *_i32(a,uint32(W+p))
q=X
d:h= *_i32(a,uint32(q))
r=h+g<<4
Y=int32(*_u8(a,uint32(l0)))
if Y!=1{goto e
}
y=g&3
if y!=0{goto f
}
E=l
F=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=E
c=F
h:ae= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(c))
*_i64(a,uint32(b))=af
G=24
ag= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ag
H=16
ah= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ah
I=40
ai= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ai
J=32
aj= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=aj
K=48
ak= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ak
L=56
al= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=al
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a:if d!=0{goto i
}
P=27981276
j: *_i64(a,uint32(P))=0
*_i32(a,uint32(d)+36)=27981956
*_i32(a,uint32(d)+8)=0
return k
b:return 0
c:q=l0+32
goto d
e:e=l
f=h
k:s=4
Z= *_i32(a,uint32(f+s))
n= *_i32(a,uint32(f))
t=8
u= *_i32(a,uint32(f+t))
*_i32(a,uint32(e+t))=u
*_i32(a,uint32(e+s))=Z
*_i32(a,uint32(e))=n
if u&65280!=0{goto l
}
m:v=12
ab= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=ab
w=16
x=f+w
if x!=r{e=e+w
f=x
goto k
}
goto a
l:aa= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aa+1
goto m
f:i=l
z=y
j=h
n:ac= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ac
ad= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ad
A=16
B=i+A
C=j+A
D=z-1
if D!=0{i=B
z=D
j=C
goto n
}
E=B
F=C
goto g
i:P=d
goto j
}
func Fn3286(m*base.Module,l0 int32)int32{a:=m.M
var S,T,d,U,k,V,o,g,l,W,p,X,Y,q,h,r int32
var Z,e,f,s,aa,n,t,u,ab,v,ac,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,P,Q int32
var R,ad,ae,af,ag,ah,ai,aj,ak,al,am int64
S= *_i32(a,uint32(l0)+24)
T= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(S-int32(uint32(T^-1)>>30)&1)<<4- -64)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
R=0
*_i64(a,uint32(d)+8)=R
*_i64(a,uint32(d))=R
k=d+16
Fn13598(m,k,l0)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
o=0
*_i32(a,uint32(k)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto a
}
l=d+48
W=int32(*_u8(a,uint32(l0)+19))
if W&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
X= *(*int32)(unsafe.Add(a,_consts[5]))
Y= *_i32(a,uint32(X+p))
q=Y
d:h= *_i32(a,uint32(q))
r=h+g<<4
Z=int32(*_u8(a,uint32(l0)))
if Z!=1{goto e
}
y=g&3
if y!=0{goto f
}
E=l
F=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=E
c=F
h:af= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=af
ag= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ag
G=24
ah= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ah
H=16
ai= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ai
I=40
aj= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=aj
J=32
ak= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ak
K=48
al= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=al
L=56
am= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=am
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a:if d!=0{goto i
}
P=27981276
j: *_i64(a,uint32(P))=0
Q=0
*_u8(a,uint32(d)+12)=uint8(Q)
*_i32(a,uint32(d)+8)=Q
return k
b:return 0
c:q=l0+32
goto d
e:e=l
f=h
k:s=4
aa= *_i32(a,uint32(f+s))
n= *_i32(a,uint32(f))
t=8
u= *_i32(a,uint32(f+t))
*_i32(a,uint32(e+t))=u
*_i32(a,uint32(e+s))=aa
*_i32(a,uint32(e))=n
if u&65280!=0{goto l
}
m:v=12
ac= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=ac
w=16
x=f+w
if x!=r{e=e+w
f=x
goto k
}
goto a
l:ab= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ab+1
goto m
f:i=l
z=y
j=h
n:ad= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ad
ae= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ae
A=16
B=i+A
C=j+A
D=z-1
if D!=0{i=B
z=D
j=C
goto n
}
E=B
F=C
goto g
i:P=d
goto j
}
func Fn3403(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,d,S,T,l,U,p,g,n,V,q,W,X,r,h int32
var s,Y,e,f,t,Z,o,u,v,aa,w,ab,x,y,z,i int32
var A,j,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var k,ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+80)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
k=0
*_i64(a,uint32(d)+24)=k
*_i64(a,uint32(d)+16)=k
*_i64(a,uint32(d)+8)=k
*_i64(a,uint32(d))=k
Fn3405(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
l=d+32
Fn13598(m,l,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p=0
*_i32(a,uint32(l)+24)=p
g= *_i32(a,uint32(l0)+24)
if g==p{goto b
}
n=d+64
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[5]))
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
F=n
G=h
g:if uint32((g-1)&268435455)<3{goto b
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
b:return l
a:return 0
c:r=l0+32
goto d
e:e=n
f=h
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
goto b
j:aa= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aa+1
goto k
f:i=n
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
func Fn3406(m*base.Module,l0 int32){a:=m.M
var b,e,c,f,d,g,h,i,j int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+8)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+12)
if c!=0{goto f
}
g:d= *_i32(a,uint32(l0)+24)
if d!=0{goto h
}
i: *_i32(a,uint32(l0)+8)=0
Fn3096(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto c
d:Fn32794(m,b)
a=m.M
e=m.ExcPending
if e==0{goto e
}
a:return
f:Fn11415(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
goto g
h:Fn13313(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+24)
Fn11415(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
goto i
}
func Fn3422(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,b,h,c,d,i,j,k,e,l int32
_=j
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(f)+8)
b=m.T0[g].(func(*base.Module,int32)int32)(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==28250344{goto c
}
if b==27982512{goto d
}
c=27982392
e:d=c
f:if l2!=0{goto g
}
b:e= *_i32(a,uint32(l0))
Fn3096(m,e-40)
a=m.M
l=m.ExcPending
if l==0{*_i32(a,uint32(e-32))=l1
return
}
a:return
c:d=27982396
goto f
d:c=27982400
goto e
g:i= *_i32(a,uint32(d))
j=Fn11547(m,l0,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn3430(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,c,j,d,e,k,f,l,b,n,o int32
_=n
Fn3096(m,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
Fn3096(m,c-16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d= *_i32(a,uint32(c-8))
if d==0{goto c
}
f= *_i32(a,uint32(d)+48)
l= *_i32(a,uint32(f)+16)
b=0
n=Fn13433(m,f,l,b,8529778,13,l1,b,b,b)
a=m.M
o=m.ExcPending
if o==0{return
}
a:return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
c:e=0
Fn13876(m,e,8641336,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
}
func Fn3468(m*base.Module,l0 int32)int32{a:=m.M
var g,c,d,b,h,e,i,j,k,f int32
g=m.G0
c=g-16
m.G0=c
d= *_i32(a,uint32(l0)+120)
if d==0{goto a
}
f=d
b:m.G0=c+16
return f
a:b=Fn34278(m,24)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(c)+12)=21352164
e=0
*_i32(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=26224340
*_i32(a,uint32(b))=26224548
i= *_i32(a,uint32(c+12))
*_i32(a,uint32(b)+20)=i
*_i32(a,uint32(l0)+120)=b
j= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=j
k= *_i32(a,uint32(l0)+120)
f=k
goto b
}
return 0
}
func Fn3483(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,g,b,h,i,j,k,l int32
var c,n int64
d= *_i32(a,uint32(l2))
if 0<d{goto b
}
if l1!=0{goto c
}
d: *_i32(a,uint32(l2))=1
b:return l0
c:e= *_i32(a,uint32(l0)+112)
c=Fn35792(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+112)
b=Fn35799(m,g,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+112)=b
i= *_i32(a,uint32(l2))
if 0<i{goto b
}
Fn35793(m,b,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+112)
n=Fn35792(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if n==c{goto b
}
goto d
a:return 0
}
func Fn3487(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,d,S,T,k,U,o,g,l,V,p,W,X,q,h int32
var r,Y,e,f,s,Z,n,t,u,aa,v,ab,w,x,y,i int32
var z,j,A,B,C,D,E,F,b,c,G,H,I,J,K,L int32
var N,O int32
var P,ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4- -64)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
P=0
*_i64(a,uint32(d)+8)=P
*_i64(a,uint32(d))=P
Fn3096(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
k=d+16
Fn13598(m,k,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
o=0
*_i32(a,uint32(k)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto b
}
l=d+48
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[5]))
X= *_i32(a,uint32(W+p))
q=X
d:h= *_i32(a,uint32(q))
r=h+g<<4
Y=int32(*_u8(a,uint32(l0)))
if Y!=1{goto e
}
y=g&3
if y!=0{goto f
}
E=l
F=h
g:if uint32((g-1)&268435455)<3{goto b
}
b=E
c=F
h:ae= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(c))
*_i64(a,uint32(b))=af
G=24
ag= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ag
H=16
ah= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ah
I=40
ai= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ai
J=32
aj= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=aj
K=48
ak= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ak
L=56
al= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=al
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
b: *_i32(a,uint32(d)+36)=27982516
return k
a:return 0
c:q=l0+32
goto d
e:e=l
f=h
i:s=4
Z= *_i32(a,uint32(f+s))
n= *_i32(a,uint32(f))
t=8
u= *_i32(a,uint32(f+t))
*_i32(a,uint32(e+t))=u
*_i32(a,uint32(e+s))=Z
*_i32(a,uint32(e))=n
if u&65280!=0{goto j
}
k:v=12
ab= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=ab
w=16
x=f+w
if x!=r{e=e+w
f=x
goto i
}
goto b
j:aa= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aa+1
goto k
f:i=l
z=y
j=h
l:ac= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ac
ad= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ad
A=16
B=i+A
C=j+A
D=z-1
if D!=0{i=B
z=D
j=C
goto l
}
E=B
F=C
goto g
}
func Fn3488(m*base.Module,l0 int32){a:=m.M
var d,e,f,c,b,g,h,i,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
c=l0-8
b= *_i32(a,uint32(c))
if b!=0{goto c
}
d: *_i32(a,uint32(c))=0
Fn3096(m,l0-16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn13600(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{goto d
}
a:return
}
func Fn3637(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,h,c,i,d,j,k,l,e,f,n int32
_=j
g=l2
if l1&128!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0))
if b==0{goto c
}
h= *_i32(a,uint32(b)+16)
c=h+1
i= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(i){e=c
f=b
goto d
}
d=c
e:j=Fn13743(m,l0,d,0)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
l= *_i32(a,uint32(l0))
e=d
f=l
d: *_u8(a,uint32(e+f+19))=uint8(g)
n= *_i32(a,uint32(l0))
*_i32(a,uint32(n)+16)=e
goto b
c:d=1
goto e
f:return
}
func Fn3752(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,h,g int32
b= *_i32(a,uint32(l0)+8)
if uint32(l1)<uint32(b){c=l1+1
if uint32(c)<uint32(b){d=(b-c)<<2
if d!=0{e= *_i32(a,uint32(l0))
f=2
base.MemoryCopy(m,e+l1<<(uint(f)%32),e+c<<(uint(f)%32),d)
}else{}
h= *_i32(a,uint32(l0)+8)
g=h-1
}else{g=l1
}
*_i32(a,uint32(l0)+8)=g
}else{}
return
}
func Fn3774(m*base.Module,l0 int32){a:=m.M
var e,b,c,f,g,h,i,j,d,k int32
_=i
if l0!=0{goto a
}
b:return
a:e= *_i32(a,uint32(l0))
b=e
c:c= *_i32(a,uint32(b)+16)
if c==0{d=0
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(l0)+12)=1
k= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=k
goto b
}
f= *_i32(a,uint32(b))
g=Fn4330(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
*_i32(a,uint32(b))=g
i=Fn4330(m,b)
a=m.M
j=m.ExcPending
if j==0{b=c
goto c
}
d:return
}
func Fn3799(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var a,b,c,f,h,g,d int32
if l2==0{goto a
}
a=l0
b=l1
c=l2-1
b:f=int32(*(*uint8)(unsafe.Add(e,uint32(a))))
h=int32(*(*uint8)(unsafe.Add(e,uint32(b))))
g=int32(*(*uint8)(unsafe.Add(e,uint32(h)+uint32(_consts[19]))))
if f!=g{goto c
}
d=1
if c!=0{a=a+d
b=b+d
c=c-d
goto b
}
c:return base.B2i32(f==g)
a:return 1
}
func Fn3828(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f,g int32
b= *_i32(a,uint32(l0)+44)
d= *_i32(a,uint32(l0)+40)
if d!=0{*_i32(a,uint32(d)+44)=b
}else{}
if b!=0{*_i32(a,uint32(b)+40)=d
}else{}
c= *_i32(a,uint32(l0)+48)
e= *_i32(a,uint32(c))
if l0==e{f= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(c))=f
}else{}
g= *_i32(a,uint32(c)+4)
if l0==g{*_i32(a,uint32(c)+4)=b
}else{}
return
}
func Fn3864(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,b,h,c,i,j,k,l,n,o,d,p int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(l0))
c=Fn3907(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c==0{goto c
}
l= *_i32(a,uint32(b))
n=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,l0,c,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
d:p=m.G0
m.G0=p+32
return d
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+52)
*_i32(a,uint32(l0)+164)=k
d=0
goto d
}
func Fn3908(m*base.Module,l0 int32){a:=m.M
var b,d,e,f,g,h,c,i,j,k,l,n int32
_=j
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c:return
b:d= *_i32(a,uint32(b)+68)
*_i32(a,uint32(l0)+12)=d
e= *_i32(a,uint32(l0)+16)
if b==e{goto d
}
e:f=int32(*_u8(a,uint32(b)+64))
if f==1{goto f
}
g:l= *_i32(a,uint32(l0))
Fn3762(m,l,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto c
d: *_i32(a,uint32(l0)+16)=0
goto e
f:g= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(b)+56)
if h==11{goto h
}
c=12
i:i= *_i32(a,uint32(b+c))
j=Fn3782(m,g,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto g
h:c=44
goto i
a:return
}
func Fn3943(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,c,d int32
b= *_i32(a,uint32(l0)+24)
if b!=0{*_i32(a,uint32(b)+20)=l1
e= *_i32(a,uint32(l0)+28)
d=e
}else{c= *_i32(a,uint32(l0)+28)
if c==0{d=0
}else{*_i32(a,uint32(c)+32)=l1
d=c
}
}
*_i32(a,uint32(l1)+24)=b
*_i32(a,uint32(l1)+20)=l0
*_i32(a,uint32(l1)+28)=d
*_i32(a,uint32(l0)+24)=l1
return
}
func Fn4140(m*base.Module,l0 int32)int32{a:=m.M
var b,h,c,d,e,i,j,k,f,l,n,o,g int32
_=i
b= *_i32(a,uint32(l0)+108)
h= *_i32(a,uint32(b)+20)
if h==1{goto a
}
g=10
b:return g
a:c= *_i32(a,uint32(b)+4)
d= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(d)+140)
if e!=0{goto c
}
d:k= *_i32(a,uint32(c))
f=Fn4161(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
*_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+20)=2
n= *_i32(a,uint32(b))
o= *_i32(a,uint32(b)+8)
*_i32(a,uint32(n)+48)=o
g=f
goto b
c:i=m.T0[e].(func(*base.Module,int32)int32)(m,d)
a=m.M
j=m.ExcPending
if j==0{goto d
}
e:return 0
}
func Fn4151(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,b,f,c,g int32
d= *_i32(a,uint32(l0)+24)
if l1==d{e= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+24)=e
}else{}
b= *_i32(a,uint32(l1)+32)
f= *_i32(a,uint32(l0)+28)
if l1==f{*_i32(a,uint32(l0)+28)=b
}else{}
c= *_i32(a,uint32(l1)+28)
if c!=0{*_i32(a,uint32(c)+32)=b
}else{}
if b!=0{*_i32(a,uint32(b)+28)=c
}else{}
*_i64(a,uint32(l1)+28)=0
Fn4149(m,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{return
}
return
}
func Fn4158(m*base.Module,l0 int32){a:=m.M
var b,d,e,f,g,h,i,j,c int32
b=0
*_u8(a,uint32(l0)+128)=uint8(b)
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=3087
*_i32(a,uint32(l0)+48)=b
*_i32(a,uint32(l0)+136)=b
*_i32(a,uint32(l0)+124)=b
d= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=d
e= *_i32(a,uint32(l0)+28)
Fn3777(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+36)
Fn3759(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+40)
Fn3759(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c= *_i32(a,uint32(l0)+44)
if c!=0{goto b
}
c:return
a:return
b: *_i32(a,uint32(c)+8)=0
goto c
}
func Fn4162(m*base.Module,l0 int32)int32{a:=m.M
var b,d,f,e,g,h,k,i,j,l,c int32
b=0
d= *_i32(a,uint32(l0)+48)
if d==b{c=b
goto a
}
f= *_i32(a,uint32(d)+16)
e= *_i32(a,uint32(f)+8)
g= *_i32(a,uint32(d)+8)
if e==1{goto b
}
h=0
c:if h==0{goto d
}
j=g
e:l= *_i32(a,uint32(j)+12)
c=l
a:return c
b:h=g
goto c
d:if e==0{c=b
goto a
}
k= *_i32(a,uint32(f))
i= *_i32(a,uint32(k+e<<2-4))
if i==0{c=b
goto a
}
j=i
goto e
}
func Fn4284(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,b,i,c,s,e,j,k,f,g,h,l,n,o,d int32
var p,t,u,v,w int32
q= *_i32(a,uint32(l1)+16)
r= *_i32(a,uint32(q)+96)
b= *_i32(a,uint32(l1)+4)
if b!=37{goto d
}
i=0
e:if 36<uint32(b){goto f
}
c=b*40+21376448
g:s= *_i32(a,uint32(c)+20)
if s!=13{goto b
}
e=int32(*_u8(a,uint32(c)))
j=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
k=base.B2i32(e==j)
if e==0{d=k
goto a
}
if e!=j{d=k
goto a
}
f=8785268
g=c+1
h:h=int32(*_u8(a,uint32(g)))
l=int32(*_u8(a,uint32(f)))
n=base.B2i32(h==l)
if h==0{d=n
goto a
}
o=1
if h==l{f=f+o
g=g+o
goto h
}
d=n
a:if d==0{goto b
}
p=Fn3919(m,r,9256590,13)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if p==0{goto i
}
u= *_i32(a,uint32(p)+28)
*_i32(a,uint32(l1)+56)=u
b:v=Fn4271(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
return v
d:i=b
goto e
f:c=i
goto g
c:return 0
i:return 1
}
func Fn4286(m*base.Module,l0 int32){a:=m.M
var b,c,g,d,e,h,f int32
b= *_i32(a,uint32(l0)+20)
c= *_i32(a,uint32(b)+8)
if c!=0{goto b
}
c:return
b:g= *_i32(a,uint32(b))
d=g+c<<2-4
e=c
d:h= *_i32(a,uint32(d))
if h!=27983344{goto e
}
*_i32(a,uint32(b)+8)=e-1
return
a: *_i32(a,uint32(b)+8)=f
goto c
e:f=e-1
if f!=0{d=d-4
e=f
goto d
}
goto a
goto a
}
func Fn4324(m*base.Module,l0 int32)int32{a:=m.M
var d,e,i,b,f,c,j,k,g,h int32
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d)+8)
if e!=0{goto b
}
a:h=0
c:return h
b:i= *_i32(a,uint32(d))
b=i
f=0
d:c= *_i32(a,uint32(b))
j= *_i32(a,uint32(c)+4)
if j!=181{goto e
}
k= *_i32(a,uint32(c)+12)
if k==2{h=c
goto c
}
e:g=f+1
if e!=g{b=b+4
f=g
goto d
}
goto a
goto a
}
func Fn4349(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var a,c,f,g,e,d int32
var h,i int64
if uint32(l0)<uint32(l1){a=l1
for{c=a-8
f=int32(*(*uint8)(unsafe.Add(b,uint32(a-4))))
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+4)))
if uint32(f)<=uint32(g){d=c
}else{h= *(*int64)(unsafe.Add(b,uint32(a)))
i= *(*int64)(unsafe.Add(b,uint32(c)))
*(*int64)(unsafe.Add(b,uint32(a)))=i
*(*int64)(unsafe.Add(b,uint32(c)))=h
if uint32(a)<uint32(l1){e=a+8
}else{e=c
}
d=e
}
if uint32(l0)<uint32(d){a=d
continue
}
break
break
}
}else{}
return
}
func Fn4392(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,o,D,t,E,u,v,F,i,G,H,I,J,K,j,d int32
var L,N,O,p,w,P,Q,R,ap,S,T,U,e,x,V,q int32
var b,k,W,y,X,z,A,Y,l,Z,aa,ab,ac,ad,n,f int32
var ae,af,ag,r,B,ah,ai,aj,aq,ak,al,am,g,C,an,s int32
var c,ao int32
h=0
o=Fn37997(m,l1)
a=m.M
switch o+1{case 0:goto j
case 1:q=h
goto c
default:}
p=l1
w=o
P=h
k:Q=int32(*_u8(a,uint32(p)))
if l0!=0{goto l
}
m:e=1
d:if uint32(w)<uint32(e){goto n
}
if Q==92{goto o
}
x=P
p:V=w-e
if V!=0{p=p+e
w=V
P=x
goto k
}
q=x
c:b=q
g:k=0
switch o+1{case 0:goto q
case 1:s=k
goto e
default:}
r=l1
B=o
ah=k
r:ai=int32(*_u8(a,uint32(r)))
if l0!=0{goto s
}
t:g=1
f:if uint32(B)<uint32(g){goto u
}
if ai==47{goto v
}
C=ah
w:an=B-g
if an!=0{r=r+g
B=an
ah=C
goto r
}
s=C
e:c=s
h:if b==0{goto i
}
if c==0{goto i
}
if uint32(c)<uint32(b){goto x
}
return c+1
j:D=int32(*_u8(a,uint32(l1)))
if D==0{q=h
goto c
}
t=l1
E=D
u=h
v=h
y:if u!=0{j=u
d=v
goto a
}
F=E&255
if F==92{goto z
}
i=v
A:if l0!=0{goto B
}
C:j=1
d=i
a:L=1
N=t+L
O=int32(*_u8(a,uint32(N)))
if O!=0{t=N
E=O
u=j-L
v=d
goto y
}
q=d
goto c
z:i=t
goto A
D:K=int32(*_u8(a,uint32(G+F)))
if K!=0{j=K
d=i
goto a
}
b=0
goto g
B:G= *_i32(a,uint32(l0)+16)
if G!=0{goto D
}
H=2
I= *_i32(a,uint32(l0)+20)
if I&H!=0{j=H
d=i
goto a
}
J=4
if I&J!=0{j=J
d=i
goto a
}
goto C
l:R= *_i32(a,uint32(l0)+16)
if R!=0{goto E
}
S=2
T= *_i32(a,uint32(l0)+20)
if T&S!=0{e=S
goto d
}
U=4
if T&U!=0{e=U
goto d
}
goto m
E:ap=int32(*_u8(a,uint32(Q+R)))
e=ap
goto d
n:b=0
goto g
o:x=p
goto p
q:W=int32(*_u8(a,uint32(l1)))
if W==0{s=k
goto e
}
y=l1
X=W
z=k
A=k
F:if z!=0{n=z
f=A
goto b
}
Y=X&255
if Y==47{goto G
}
l=A
H:if l0!=0{goto I
}
J:n=1
f=l
b:ae=1
af=y+ae
ag=int32(*_u8(a,uint32(af)))
if ag!=0{y=af
X=ag
z=n-ae
A=f
goto F
}
s=f
goto e
G:l=y
goto H
K:ad=int32(*_u8(a,uint32(Z+Y)))
if ad!=0{n=ad
f=l
goto b
}
c=0
goto h
I:Z= *_i32(a,uint32(l0)+16)
if Z!=0{goto K
}
aa=2
ab= *_i32(a,uint32(l0)+20)
if ab&aa!=0{n=aa
f=l
goto b
}
ac=4
if ab&ac!=0{n=ac
f=l
goto b
}
goto J
s:aj= *_i32(a,uint32(l0)+16)
if aj!=0{goto L
}
ak=2
al= *_i32(a,uint32(l0)+20)
if al&ak!=0{g=ak
goto f
}
am=4
if al&am!=0{g=am
goto f
}
goto t
L:aq=int32(*_u8(a,uint32(ai+aj)))
g=aq
goto f
u:c=0
goto h
v:C=r
goto w
i:if b!=0{goto M
}
if c!=0{goto N
}
ao=l1
O:return ao
x:return b+1
M:return b+1
N:ao=c+1
goto O
}
func Fn4477(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,e,c,g,d,h,b,i,j,k,l,n,o,p int32
_=k
if l1!=0{goto d
}
e:c= *(*int32)(unsafe.Add(a,_consts[22]))
if c!=0{goto f
}
g:d= *(*int32)(unsafe.Add(a,_consts[23]))
if d!=0{goto h
}
b:b=9370927
c:i=0
*(*uint8)(unsafe.Add(a,_consts[21]))=uint8(i)
j=Fn37997(m,b)
a=m.M
k=Fn4400(m,b,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
i:n=1
*(*uint8)(unsafe.Add(a,_consts[21]))=uint8(n)
o=Fn4400(m,l1+20,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return o
d:Fn10898(m,8846738,8192,9041418,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
e= *_i32(a,uint32(l1)+16)
if e!=0{goto i
}
goto e
a:return 0
f:g=int32(*_u8(a,uint32(c)))
if g!=0{b=c
goto c
}
goto g
h:h=int32(*_u8(a,uint32(d)))
if h!=0{b=d
goto c
}
goto b
goto b
}
func Fn4522(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b,l int32
c=m.G0
d=m.G4
if c-d<65536{goto d
}
e=m.G0
m.G0=e-32
if uint32(l0)<=127{goto e
}
j=Fn4752(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if 0<=j{goto b
}
b= -1
c:l=m.G0
m.G0=l+32
return b
d:base.Wasm_trap_unreachable()
for{}
b:b=0
goto c
e:f= *_i32(a,uint32(l1)+24)
g= *_i32(a,uint32(l1)+16)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if 0<=h{goto b
}
b= -1
goto c
a:return 0
}
func Fn4605(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b,k,l,n,o int32
_,_=i,l
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f=int32(*_u8(a,uint32(l0)+28))
if f&15!=0{goto c
}
d: *_i32(a,uint32(l0)+28)=0
b= *_i32(a,uint32(l0)+20)
if b!=0{goto e
}
a:o=m.G0
m.G0=o+32
return 0
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+16)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,-1,g)
a=m.M
j=m.ExcPending
if j==0{goto d
}
f:return 0
e:k= *_i32(a,uint32(l0)+24)
l=m.T0[b].(func(*base.Module,int32)int32)(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
goto a
goto a
}
func Fn4719(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b,k,l,n,o int32
_,_=i,l
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+32)
if f!=0{goto c
}
d:b= *_i32(a,uint32(l0)+20)
if b!=0{goto e
}
a:o=m.G0
m.G0=o+32
return 0
b:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(l0)+32)=0
g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+16)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,-1,g)
a=m.M
j=m.ExcPending
if j==0{goto d
}
f:return 0
e:k= *_i32(a,uint32(l0)+24)
l=m.T0[b].(func(*base.Module,int32)int32)(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
goto a
goto a
}
func Fn4727(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b,k,l,n,o int32
_,_=i,l
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
d:b= *_i32(a,uint32(l0)+20)
if b!=0{goto e
}
a:o=m.G0
m.G0=o+32
return 0
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+16)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,-1,g)
a=m.M
j=m.ExcPending
if j==0{*_i32(a,uint32(l0)+28)=0
goto d
}
f:return 0
e:k= *_i32(a,uint32(l0)+24)
l=m.T0[b].(func(*base.Module,int32)int32)(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
goto a
goto a
}
func Fn4748(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b,l int32
c=m.G0
d=m.G4
if c-d<65536{goto d
}
e=m.G0
m.G0=e-32
if uint32(l0)<=255{goto e
}
j=Fn4752(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if 0<=j{goto b
}
b= -1
c:l=m.G0
m.G0=l+32
return b
d:base.Wasm_trap_unreachable()
for{}
b:b=0
goto c
e:f= *_i32(a,uint32(l1)+24)
g= *_i32(a,uint32(l1)+16)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if 0<=h{goto b
}
b= -1
goto c
a:return 0
}
func Fn4861(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,d,g,h,b,e,f int32
c=2
if l1==0{b=c
goto a
}
d=l1+20
g=Fn37990(m,d,8391696)
a=m.M
if g==0{b=c
goto a
}
h=Fn37990(m,d,9138593)
a=m.M
if h!=0{f= -1
goto b
}
b=1
a: *(*int32)(unsafe.Add(a,_consts[24]))=b
if l1!=0{goto c
}
e=0
d: *_i32(a,uint32(l2+l3))=e
f=0
b:return f
c:e=l1+20
goto d
}
func Fn4877(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f,g,h,i int32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto b
}
c:return
b:if b==0{goto d
}
d= *_i32(a,uint32(b)+104)
c=d
e:Fn36509(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=int32(*_u8(a,uint32(c)))
if f==1{goto f
}
Fn11415(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
g:h=int32(*_u8(a,uint32(c)))
if h==1{goto h
}
Fn11415(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
i: *_i32(a,uint32(l0)+20)=0
goto c
d:c=0
goto e
a:return
f:Fn38023(m,b)
a=m.M
goto g
h:Fn38023(m,c)
a=m.M
goto i
}
func Fn4889(m*base.Module,l0 int32){a:=m.M
var b,f,c,g,d,h,i,j,e int32
b= *(*int32)(unsafe.Add(a,_consts[25]))
if b!=0{goto b
}
c=Fn11440(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0))=c
d=0
Fn13253(m,c,10,d,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0))
*(*int32)(unsafe.Add(a,_consts[26]))=i
j= *(*int32)(unsafe.Add(a,_consts[25]))
e=j
c: *(*int32)(unsafe.Add(a,_consts[25]))=e+1
return
b:f= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(l0))=f
e=b
goto c
a:return
}
func Fn4895(m*base.Module,l0 int32){a:=m.M
var b,e,c,j,d,k,l,f,n,g,h,i,o,p int32
_=k
b= *_i32(a,uint32(l0))
if b==0{goto a
}
e= *_i32(a,uint32(b)+16)
c=e+1
j= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(j){g=b
h=c
i=e
goto b
}
d=c
c:k=Fn13743(m,l0,d,0)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
f= *_i32(a,uint32(l0))
n= *_i32(a,uint32(f)+16)
g=f
h=d
i=n
b:o=192
*_u8(a,uint32(g+i)+20)=uint8(o)
p= *_i32(a,uint32(l0))
*_i32(a,uint32(p)+16)=h
return
a:d=1
goto c
d:return
}
func Fn4972(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,d,h,i,c,j,k int32
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-8))
if f==0{goto b
}
c:return
b:b=Fn11470(m,1,20)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=Fn10649(m,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b))=d
if d==0{goto d
}
c=Fn11470(m,1,12)
a=m.M
j=m.ExcPending
if j==0{*_i32(a,uint32(c)+8)=1
*_i32(a,uint32(c))=b
k= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(k-8))=c
goto c
}
a:return
d:Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
}
func Fn5055(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
var i,j,k int64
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
i= *(*int64)(unsafe.Add(a,_consts[27]))
Fn11550(m,l1,8801347,5,i)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
j= *(*int64)(unsafe.Add(a,_consts[28]))
Fn11550(m,l1,8572601,13,j)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
k= *(*int64)(unsafe.Add(a,_consts[29]))
Fn11550(m,l1,8572615,13,k)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn5260(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *(*int32)(unsafe.Add(a,_consts[30]))
b=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4,l5)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
if b==0{h=1
*(*uint8)(unsafe.Add(a,_consts[31]))=uint8(h)
*(*int32)(unsafe.Add(a,_consts[32]))=l1
*(*int32)(unsafe.Add(a,_consts[33]))=0
}else{}
i=m.G0
m.G0=i+32
return b
}
}
func Fn5411(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,b,e,f,g int32
var h,i int64
c= *_i32(a,uint32(l1)+16)
if c!=11{goto a
}
h= *_i64(a,uint32(l1)+20)
i= *_i64(a,uint32(l1+23))
if h^8247308598697620849|(i^7453010373643565426)!=0{goto a
}
d=int32(*_u8(a,uint32(l0)+40))
if d==0{goto a
}
b=0
Fn13876(m,b,8408560,b)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
return l2
a:f=Fn13558(m,l0,l1,l2,l3)
a=m.M
g=m.ExcPending
if g==0{return f
}
b:return 0
}
func Fn5414(m*base.Module,l0 int32){a:=m.M
var b,c,f,d,e,g,h,i,j,k int32
b= *_i32(a,uint32(l0-8))
if b==0{goto b
}
c=0
*_i32(a,uint32(b)+60)=c
f= *_i32(a,uint32(b)+96)
d=f-1
*_i32(a,uint32(b)+96)=d
e=b+96
if d==c{goto c
}
i= *_i32(a,uint32(b)+100)
if i&-1008!=0{goto b
}
Fn13207(m,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
c:Fn13596(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn13600(m,l0)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
}
func Fn5437(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h int32
c=m.G0
b=c-32
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+20)=9066992
*_i32(a,uint32(b)+16)=9257282
Fn9007(m,2,b+16)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+4)=9432956
*_i32(a,uint32(b))=8742534
Fn9007(m,2,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn9008(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn11006(m,l0)
a=m.M
h=m.ExcPending
if h==0{m.G0=b+32
return
}
a:return
}
func Fn5447(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,i,b,c,j,k,d,l,n,o int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h))
b= *_i32(a,uint32(i))
c=0
j= *_i32(a,uint32(b)+864)
k= *_i32(a,uint32(j)+208)
d=m.T0[k].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,1,c,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d!=0{goto d
}
b:o=m.G0
m.G0=o+32
return base.B2i32(d==0)
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:Fn5440(m,l0,0,9124145,383)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn5448(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,i,c,b,j,k,d,l,n,o int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h))
c= *_i32(a,uint32(i))
b=0
j= *_i32(a,uint32(c)+864)
k= *_i32(a,uint32(j)+208)
d=m.T0[k].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,b,b,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d!=0{goto d
}
b:o=m.G0
m.G0=o+32
return base.B2i32(d==0)
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:Fn5440(m,l0,0,9124145,396)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn5544(m*base.Module,l0 int32)int32{a:=m.M
var c,d,g,e,h,b,f,i,j int32
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(c)+48)
if uint32(d)<=2{goto c
}
e=9249486
d:h= *_i32(a,uint32(c))
b=0
f=Fn22904(m,h,e,b,b,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if f!=0{goto e
}
b:return base.B2i32(f==0)
c:g= *_i32(a,uint32(d<<2)+uint32(_consts[34]))
e=g
goto d
a:return 0
e:Fn5529(m,l0,0,9124219,266)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn5567(m*base.Module,l0 int32){a:=m.M
var b,c,e,f,g,h,i int32
var j,d,k int64
_,_=h,i
b= *_i32(a,uint32(l0)+20)
a:c=Fn36648(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
if c!=0{goto c
}
Fn36601(m,b)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(l0)+20)=0
h=27991744
j= *(*int64)(unsafe.Add(a,_consts[35]))
d=1
*(*int64)(unsafe.Add(a,_consts[35]))=j-d
i=27991736
k= *(*int64)(unsafe.Add(a,_consts[36]))
*(*int64)(unsafe.Add(a,_consts[36]))=k-d
return
}
b:return
c:Fn36628(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
goto a
goto a
}
func Fn5573(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,c,b,h,i,d,e int32
Fn13408(m,l1,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn13313(m,27991944)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=44
c:b= *_i32(a,uint32(c)+uint32(_consts[36]))
h=int32(*_u8(a,uint32(b)+4))
if h&64!=0{goto b
}
i= *_i32(a,uint32(b))
d=i-1
*_i32(a,uint32(b))=d
if d!=0{goto b
}
Fn38023(m,b)
a=m.M
b:e=c+4
if e!=88{c=e
goto c
}
return 0
a:return 0
}
func Fn5746(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
b=Fn11437(m)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
*_i32(a,uint32(b)+16)=5
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
f=0
*_u8(a,uint32(b)+25)=uint8(f)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
g= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(b)+20)=g
h=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
*_u8(a,uint32(b)+24)=uint8(h)
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn5752(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto c
}
d=Fn13254(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
Fn5844(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if g==1{goto d
}
e:i=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if i==1{goto f
}
b:return
c:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
d:Fn11572(m,l1,9166347,2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto e
f:Fn11572(m,l1,9405182,5)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn5809(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,c,h,i,j int32
var k int64
_=i
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(f))
c= *_i32(a,uint32(b-g))
if c==0{goto b
}
k=int64(*_u32(a,uint32(c)+16))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k&4294905344
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:h= *(*int32)(unsafe.Add(a,_consts[41]))
i=Fn11991(m,h,0,8521345,0)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
return
}
func Fn5834(m*base.Module,l0 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,c int32
d=m.G0
b=d-16
m.G0=b
*_i64(a,uint32(b))=0
e= *_i32(a,uint32(l0)+16)
if e!=0{goto a
}
f=int32(*_u8(a,uint32(l0)+8))
if f==0{goto a
}
g=Fn9457(m)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
*_i32(a,uint32(b)+12)=g
Fn9452(m,b,l0,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
j= *_i32(a,uint32(b)+12)
Fn9459(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
c= *_i32(a,uint32(b))
if c==0{goto a
}
*_i32(a,uint32(l0)+16)=c
a:m.G0=b+16
return
b:return
}
func Fn5951(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,a,f,g,h,d,i,j,k,c int32
_,_=g,j
e=m.G0
a=e-128
m.G0=a
f=Fn37754(m,l0,l1)
b=m.M
if f==0{goto c
}
g=Fn11088(m,a,128,9516204,0)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
d= -1
if l2==0{c=d
goto b
}
i= *(*int32)(unsafe.Add(b,_consts[42]))
j=Fn11970(m,i,a,0)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=d
b:m.G0=a+128
return c
c:c=0
goto b
a:return 0
}
func Fn6461(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,b,e,f,g,h,i,c int32
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
g=Fn37997(m,l3)
a=m.M
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=l3
h=Fn6514(m,l2,l6,l4,9263237,8635180,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(l5))=h
c=0
c:m.G0=b+16
return c
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{c= -1
goto c
}
b:return 0
}
func Fn6478(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g,c,h,i int32
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
f=Fn11538(m,e,9223099,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f== -1{goto b
}
c= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(c)+16)
Fn6502(m,l2,c+20,h,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c:m.G0=b+16
return
a:return
b: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn6479(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f int32
Fn6480(m,l0)
a=m.M
b=m.ExcPending
if b!=0{return
}
if l1==0{}else{c=int32(*_u8(a,uint32(l1)+4))
if c&64!=0{}else{d= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=d+1
}
}
*_i32(a,uint32(l0)+16)=l1
if l2==0{}else{e=int32(*_u8(a,uint32(l2)+4))
if e&64!=0{}else{f= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=f+1
}
}
*_i32(a,uint32(l0)+20)=l2
return
}
func Fn6519(m*base.Module,l0 int32,l1 float64){b:=m.M
var f,a,g,h,d,e,i,c,j,k int32
f=m.G0
a=f-80
m.G0=a
*(*float64)(unsafe.Add(b,uint32(a)))=l1
g=Fn11088(m,a+16,64,8863009,a)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
d=44
e=Fn37989(m,a+16,d)
b=m.M
i=int32(*(*uint8)(unsafe.Add(b,uint32(e))))
if i==d{goto b
}
c=0
c:if c!=0{goto d
}
e:Fn6484(m,l0,a+16,g)
b=m.M
k=m.ExcPending
if k==0{m.G0=a+80
return
}
a:return
b:c=e
goto c
d:j=46
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(j)
goto e
}
func Fn6981(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{b:=m.M
var e,h,a,c,i,j,k,l,d int32
var f,g int64
e=0
h=m.G0
a=h-16
m.G0=a
if l2==0{d=e
goto b
}
f=l2
c:c=Fn6501(m,l0,a+12)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if c==0{goto d
}
j= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn11572(m,l1,c,j)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11415(m,c)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
g=f-1
if g!=0{f=g
goto c
}
d=e
b:m.G0=a+16
return d
a:return 0
d:d= -1
goto b
}
func Fn7026(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{var e,a,b,f,g,h,i,j int32
var c,d int64
var k float64
e=m.G0
a=e-16
m.G0=a
if l2!=0{goto c
}
d:m.G0=a+16
return 0
c:c=l2
e:b=Fn6501(m,l0,a+12)
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto f
}
Fn11567(m,l1,0)
j=m.ExcPending
if j!=0{goto a
}
b:d=c-1
if d!=0{c=d
goto e
}
goto d
a:return 0
f:k=Fn37967(m,b)
g=m.ExcPending
if g!=0{goto a
}
Fn11569(m,l1,k)
h=m.ExcPending
if h!=0{goto a
}
Fn11415(m,b)
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn7064(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l=int32(*_u8(a,uint32(b)))
if l==1{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7065(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,c,j,k,d,l,e,n,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==0{goto b
}
e=2
n=int32(*_u8(a,uint32(b)))
if n==e{goto c
}
f=e
d: *_i32(a,uint32(l1)+8)=f
e:return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
k= *(*int32)(unsafe.Add(a,_consts[44]))
if j==k{goto e
}
goto h
c:f=3
goto d
}
func Fn7109(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l=int32(*_u8(a,uint32(b)+4))
if l!=0{goto c
}
e=3
d: *_i32(a,uint32(l1)+8)=e
e:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=2
goto d
}
func Fn7116(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,c,j,k,d,l,e,n,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==0{goto b
}
e=2
n= *_i32(a,uint32(b)+4)
if n&e!=0{goto c
}
f=e
d: *_i32(a,uint32(l1)+8)=f
e:return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
k= *(*int32)(unsafe.Add(a,_consts[44]))
if j==k{goto e
}
goto h
c:f=3
goto d
}
func Fn7130(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+4)
if l&32!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7132(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j,k int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto c
}
k= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+8)=k&1|2
d:return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
c:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
i= *(*int32)(unsafe.Add(a,_consts[44]))
if h==i{goto d
}
goto a
goto a
}
func Fn7133(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+4)
if l&4!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7137(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+4)
if l&16!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7149(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+16)
if l!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7158(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j,k int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto c
}
k= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+8)=k&1|2
d:return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
c:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
i= *(*int32)(unsafe.Add(a,_consts[44]))
if h==i{goto d
}
goto a
goto a
}
func Fn7159(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+12)
if l&4!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7160(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,c,j,k,d,l,e,n,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==0{goto b
}
e=2
n= *_i32(a,uint32(b)+12)
if n&e!=0{goto c
}
f=e
d: *_i32(a,uint32(l1)+8)=f
e:return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
k= *(*int32)(unsafe.Add(a,_consts[44]))
if j==k{goto e
}
goto h
c:f=3
goto d
}
func Fn7161(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+12)
if l&32!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7180(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+16)
if l&4!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7201(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j,k int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto c
}
k= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=k&1|2
d:return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
c:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
i= *(*int32)(unsafe.Add(a,_consts[44]))
if h==i{goto d
}
goto a
goto a
}
func Fn7202(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,c,j,k,d,l,e,n,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==0{goto b
}
e=2
n= *_i32(a,uint32(b)+16)
if n&e!=0{goto c
}
f=e
d: *_i32(a,uint32(l1)+8)=f
e:return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
k= *(*int32)(unsafe.Add(a,_consts[44]))
if j==k{goto e
}
goto h
c:f=3
goto d
}
func Fn7204(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+16)
if l&32!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7248(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b))
if l!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7249(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b))
if l!=0{goto c
}
e=3
d: *_i32(a,uint32(l1)+8)=e
e:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=2
goto d
}
func Fn7288(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l=int32(*_u8(a,uint32(b)+76))
if l==1{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7289(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,c,j,k,d,l,e,n,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==0{goto b
}
e=2
n=int32(*_u8(a,uint32(b)+76))
if n==e{goto c
}
f=e
d: *_i32(a,uint32(l1)+8)=f
e:return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
k= *(*int32)(unsafe.Add(a,_consts[44]))
if j==k{goto e
}
goto h
c:f=3
goto d
}
func Fn7314(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+348)
if l!=0{goto c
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
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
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
j= *(*int32)(unsafe.Add(a,_consts[44]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7335(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,c,g,h,d,i,j,e,k,l int32
f= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(f-16))
if b==0{goto b
}
j= *_i32(a,uint32(b)+24)
e=0
k= *_i32(a,uint32(b)+20)
Fn7073(m,l0,l1,j,e,e,64,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c:return
b:c= *(*int32)(unsafe.Add(a,_consts[43]))
if c!=0{goto d
}
e:d=0
Fn13876(m,d,8521472,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
d:g= *_i32(a,uint32(c)+16)
h= *(*int32)(unsafe.Add(a,_consts[44]))
if g==h{goto c
}
goto e
a:return
}
func Fn7493(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,f,g,c,h,i int32
if l2!=0{goto b
}
b=Fn11443(m)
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
*_i32(a,uint32(b)+64)=23378320
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=c
i= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+80)=i-72
return b
b:d=0
Fn13876(m,d,8989971,d)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn7585(m*base.Module){a:=m.M
var b,c,g,h,d,i,e,f,j int32
b=0
*(*int32)(unsafe.Add(a,_consts[45]))=b
*(*int32)(unsafe.Add(a,_consts[46]))=b
*(*int32)(unsafe.Add(a,_consts[47]))=b
c= *(*int32)(unsafe.Add(a,_consts[48]))
if c!=0{goto b
}
d=Fn11440(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[48]))=d
e=d
c:f=0
Fn13253(m,e,f,501,f)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
b:Fn13313(m,c)
a=m.M
g=m.ExcPending
if g==0{h= *(*int32)(unsafe.Add(a,_consts[48]))
e=h
goto c
}
a:return
}
func Fn7686(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,h,e,f,i,g,j,k,b int32
c=0
if l1!=0{goto b
}
c:if l2==0{goto d
}
e= *_i32(a,uint32(l0)+36)
if e==0{goto e
}
g=e
f:j= *_i32(a,uint32(g)+8)
k=Fn37990(m,j,l2)
a=m.M
b=base.B2i32(k==0)
a:return b
b:d= *_i32(a,uint32(l0)+8)
if d==0{b=c
goto a
}
h=Fn37990(m,d,l1)
a=m.M
if h!=0{b=c
goto a
}
goto c
d:return 1
e:f=Fn15433(m,l0,0)
a=m.M
i=m.ExcPending
if i!=0{goto g
}
if f==0{b=c
goto a
}
g=f
goto f
g:return 0
}
func Fn7688(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,d,f,c,g,h,e int32
if l0!=0{goto c
}
d:return 0
c:a=l0
e:d= *(*int32)(unsafe.Add(b,uint32(a)+8))
if d==0{goto a
}
f=Fn37990(m,d,l1)
b=m.M
if f!=0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(a)+36))
if l2==0{goto b
}
if c==0{goto b
}
g= *(*int32)(unsafe.Add(b,uint32(c)+8))
h=Fn37990(m,g,l2)
b=m.M
if h==0{return a
}
a:e= *(*int32)(unsafe.Add(b,uint32(a)+24))
if e!=0{a=e
goto e
}
goto d
b:if l2|c!=0{goto a
}
return a
}
func Fn7703(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h int32
c=m.G0
b=c-32
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+20)=9066992
*_i32(a,uint32(b)+16)=8493721
Fn9007(m,2,b+16)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+4)=9066992
*_i32(a,uint32(b))=8654724
Fn9007(m,2,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn9008(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn11006(m,l0)
a=m.M
h=m.ExcPending
if h==0{m.G0=b+32
return
}
a:return
}
func Fn7735(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,c,f,g,h,i,j int32
d=m.G0
b=d-16
m.G0=b
e=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if e!=0{c=3
}else{c=2
}
*_i32(a,uint32(l1)+8)=c
f=1
*_u8(a,uint32(b)+15)=uint8(f)
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
h=Fn11538(m,g,9136266,b)
a=m.M
i=m.ExcPending
if i!=0{return
}
if h==0{j=int32(*_u8(a,uint32(b)+15))
*(*uint8)(unsafe.Add(a,_consts[49]))=uint8(j)
}else{}
m.G0=b+16
return
}
func Fn7746(m*base.Module,l0 int32,l1 int32){a:=m.M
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
c= *_i32(a,uint32(b)+528)
g= *_i32(a,uint32(b)+532)
d= *_i32(a,uint32(b)+536)
*_i32(a,uint32(l1)+8)=d
*_i32(a,uint32(l1)+4)=g
*_i32(a,uint32(l1))=c
if d&65280!=0{h= *_i32(a,uint32(c))
*_i32(a,uint32(c))=h+1
}else{}
return
}
func Fn7747(m*base.Module,l0 int32,l1 int32){a:=m.M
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
c= *_i32(a,uint32(b)+544)
g= *_i32(a,uint32(b)+548)
d= *_i32(a,uint32(b)+552)
*_i32(a,uint32(l1)+8)=d
*_i32(a,uint32(l1)+4)=g
*_i32(a,uint32(l1))=c
if d&65280!=0{h= *_i32(a,uint32(c))
*_i32(a,uint32(c))=h+1
}else{}
return
}
func Fn7748(m*base.Module,l0 int32,l1 int32){a:=m.M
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
c= *_i32(a,uint32(b)+560)
g= *_i32(a,uint32(b)+564)
d= *_i32(a,uint32(b)+568)
*_i32(a,uint32(l1)+8)=d
*_i32(a,uint32(l1)+4)=g
*_i32(a,uint32(l1))=c
if d&65280!=0{h= *_i32(a,uint32(c))
*_i32(a,uint32(c))=h+1
}else{}
return
}
func Fn7749(m*base.Module,l0 int32,l1 int32){a:=m.M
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
c= *_i32(a,uint32(b)+576)
g= *_i32(a,uint32(b)+580)
d= *_i32(a,uint32(b)+584)
*_i32(a,uint32(l1)+8)=d
*_i32(a,uint32(l1)+4)=g
*_i32(a,uint32(l1))=c
if d&65280!=0{h= *_i32(a,uint32(c))
*_i32(a,uint32(c))=h+1
}else{}
return
}
func Fn7752(m*base.Module,l0 int32,l1 int32){a:=m.M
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
c= *_i32(a,uint32(b)+480)
g= *_i32(a,uint32(b)+484)
d= *_i32(a,uint32(b)+488)
*_i32(a,uint32(l1)+8)=d
*_i32(a,uint32(l1)+4)=g
*_i32(a,uint32(l1))=c
if d&65280!=0{h= *_i32(a,uint32(c))
*_i32(a,uint32(c))=h+1
}else{}
return
}
func Fn7816(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g int32
var c int64
d=m.G0
b=d-16
m.G0=b
c=Fn7817(m,l0,l2)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
f= *_i32(a,uint32(l2)+56)
if f!=0{goto a
}
if uint64(c-2147483648)<=18446744069414584319{goto c
}
*_u32(a,uint32(l1))=uint32(c)
a:m.G0=b+16
return
b:return
c: *_i32(a,uint32(b))=8482089
Fn7818(m,l2,8635152,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
goto a
goto a
}
func Fn7851(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,g,h,i,c,d,j int32
var e int64
f=m.G0
b=f-16
m.G0=b
e=Fn7817(m,l0,l2)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
h= *_i32(a,uint32(l2)+56)
if h!=0{goto a
}
if 65536<=uint64(e){goto c
}
c=base.I32_wrap_i64(e)
d=8
j=(c<<(uint(d)%32)|int32(uint32(c)>>(uint(d)%32)))&65535
*_u16(a,uint32(l1))=uint16(j)
a:m.G0=b+16
return
b:return
c: *_i32(a,uint32(b))=8668030
Fn7818(m,l2,8635152,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
goto a
}
func Fn8043(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i,j int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+8
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
e=Fn11538(m,d,8391203,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=a+16
return
a:return
c:g= *(*int32)(unsafe.Add(b,uint32(l0)+16))
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
i= *(*int32)(unsafe.Add(b,uint32(a)+8))
Fn8044(m,0,g,h,i)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn8067(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
e=Fn11538(m,d,8391991,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=a+16
return
a:return
c:g= *(*int32)(unsafe.Add(b,uint32(l0)+16))
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn8065(m,l1,g-56,8465830,6,h)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn8068(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
e=Fn11538(m,d,8391991,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=a+16
return
a:return
c:g= *(*int32)(unsafe.Add(b,uint32(l0)+16))
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn8065(m,l1,g-56,8465795,6,h)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn8077(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,k,d,s,t,b,l,u,v,n,e,c,w,x,f int32
var g,y,o,z,h,i,A,p,j,B,C int32
_=B
q= *_i32(a,uint32(l0)+28)
if q!=0{goto e
}
k= *_i32(a,uint32(l0)+16)
d=k-56
s=Fn8039(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b= *_i32(a,uint32(s))
l= *_i32(a,uint32(k-36))
if l== -1{goto f
}
v= *(*int32)(unsafe.Add(a,_consts[50]))
n=4
e=v+l*12+n
c= *_i32(a,uint32(b)+20)
w=int32(*_u8(a,uint32(b)+8))
if w&n!=0{goto g
}
if c!=0{goto h
}
*_i32(a,uint32(e))=0
c:B=Fn8051(m,d,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return
e:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{return
}
a:return
f:Fn8050(m,b,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
b: *_i32(a,uint32(e))=j
goto c
d:j=c
goto b
h:z= *_i32(a,uint32(b)+16)
h=0
i=z+8
i:A=int32(*_u8(a,uint32(i)))
if A!=0{j=h
goto b
}
p=h+1
if c!=p{h=p
i=i+32
goto i
}
goto d
j:x= *_i32(a,uint32(b)+16)
f=0
g=x+8
k:y=int32(*_u8(a,uint32(g)))
if y!=0{j=f
goto b
}
o=f+1
if c!=o{f=o
g=g+16
goto k
}
goto d
g:if c!=0{goto j
}
*_i32(a,uint32(e))=0
goto c
}
func Fn8100(m*base.Module,l0 int32){a:=m.M
var b,o,d,e,j,p,q,r,f,s,k,g,h,t,l,i int32
var c,u,v,n,w,x,y int32
b= *_i32(a,uint32(l0-36))
if b!= -1{goto e
}
f:c= *_i32(a,uint32(l0-40))
if c==0{goto a
}
u=int32(*_u8(a,uint32(c)+4))
if u&64!=0{goto a
}
v= *_i32(a,uint32(c))
n=v-1
*_i32(a,uint32(c))=n
if n!=0{goto a
}
Fn13315(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
a:Fn13600(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
Fn13803(m,l0-56)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
return
e:o= *(*int32)(unsafe.Add(a,_consts[50]))
d=o+b*12
e= *_i32(a,uint32(d))
if 4294967293<uint32(e-1){goto c
}
j=int32(*_u8(a,uint32(e)+10))
if j==255{goto c
}
p=j-1
*_u8(a,uint32(e)+10)=uint8(p)
c: *_i32(a,uint32(d))=0
q= *_i32(a,uint32(d)+8)
if b!=q{goto g
}
h:r= *(*int32)(unsafe.Add(a,_consts[51]))
if r-1==b{goto i
}
j:goto f
g:Fn13277(m,b)
a=m.M
goto h
i:f=0
if b==f{i=f
goto d
}
s= *(*int32)(unsafe.Add(a,_consts[50]))
k=12
g=b
h=s+b*k-k
k:t= *_i32(a,uint32(h))
if t!=0{goto l
}
l=g-1
if l!=0{g=l
h=h-12
goto k
}
i=f
d: *(*int32)(unsafe.Add(a,_consts[51]))=i
goto j
l:i=g
goto d
b:return
}
func Fn8102(m*base.Module,l0 int32)int32{a:=m.M
var l,n,A,B,d,o,p,C,D,q,r,E,s,b,c,F int32
var t,G,g,h,H,u,v,I,i,j,J,w,e,K,k,L int32
var N,x,f,y,z int32
_=K
l= *_i32(a,uint32(l0)+48)
n=l-56
A=Fn8039(m,n)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
d= *_i32(a,uint32(A))
o=l-36
p= *_i32(a,uint32(o))
if p== -1{goto d
}
q=p
e:r=0
E= *(*int32)(unsafe.Add(a,_consts[50]))
s=4
b= *_i32(a,uint32(d)+20)
c= *_i32(a,uint32(E+q*12+s))
F= *_i32(a,uint32(d)+8)
t=F&s
if t==r{goto f
}
v=3
if uint32(b)<=uint32(c){f=v
goto a
}
I= *_i32(a,uint32(d)+16)
i=c
j=I+c<<4+8
g:J=int32(*_u8(a,uint32(j)))
if J!=0{e=i
goto b
}
w=i+1
if b!=w{i=w
j=j+16
goto g
}
f=v
a:y=f
h:if y==3{goto i
}
z=r
j:return z
c:return 0
d:Fn8050(m,d,n)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
D= *_i32(a,uint32(o))
q=D
goto e
b:K=base.B2i32(uint32(b)<=uint32(e))
if uint32(b)<=uint32(e){goto k
}
k=2
l:if t!=0{f=k
goto a
}
if uint32(b)<=uint32(e){f=k
goto a
}
L= *_i32(a,uint32(d)+16)
N= *_i32(a,uint32(L+e<<5)+24)
if N!=0{goto m
}
x=2
n:f=x
goto a
f:if uint32(b)<=uint32(c){e=c
goto b
}
G= *_i32(a,uint32(d)+16)
g=c
h=G+c<<5+8
o:H=int32(*_u8(a,uint32(h)))
if H!=0{e=g
goto b
}
u=g+1
if b!=u{g=u
h=h+32
goto o
}
y=3
goto h
k:k=3
goto l
m:x=1
goto n
i:z= -1
goto j
}
func Fn8151(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
e= *(*int32)(unsafe.Add(a,_consts[52]))
*_i32(a,uint32(b)+12)=e
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
g=Fn11538(m,f,9320220,b)
a=m.M
h=m.ExcPending
if h!=0{return
}
if g!= -1{i= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d-4136))=i
}else{}
m.G0=b+16
return
}
func Fn8152(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
e= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(b)+12)=e
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
g=Fn11538(m,f,9320220,b)
a=m.M
h=m.ExcPending
if h!=0{return
}
if g!= -1{i= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d-4132))=i
}else{}
m.G0=b+16
return
}
func Fn8160(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,c int32
var i,j int64
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
g=Fn11538(m,f,8805266,b)
a=m.M
h=m.ExcPending
if h!=0{return
}
if g!= -1{c=e-4144
i= *_i64(a,uint32(b)+8)
j= *_i64(a,uint32(c))
*_i64(a,uint32(c))=i&32752|j&-32753
}else{}
m.G0=b+16
return
}
func Fn8204(m*base.Module,l0 int32)int32{a:=m.M
var P,Q,d,R,S,T,n,U,o,g,k,V,p,W,X,q int32
var h,r,Y,e,f,s,Z,l,t,u,aa,v,ab,w,x,y int32
var i,z,j,A,B,C,D,E,F,b,c,G,H,I,J,K int32
var L,N,O int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
P= *_i32(a,uint32(l0)+24)
Q= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(P-int32(uint32(Q^-1)>>30)&1)<<4+4216)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
base.MemoryFill(m,d,int32(0),int32(116))
S= *(*int32)(unsafe.Add(a,_consts[52]))
*_i32(a,uint32(d)+32)=S
T= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(d)+36)=T
n=d+4168
Fn13598(m,n,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
o=0
*_i32(a,uint32(d)+uint32(_consts[54]))=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto a
}
k=d+4200
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[5]))
X= *_i32(a,uint32(W+p))
q=X
d:h= *_i32(a,uint32(q))
r=h+g<<4
Y=int32(*_u8(a,uint32(l0)))
if Y!=1{goto e
}
y=g&3
if y!=0{goto f
}
E=k
F=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=E
c=F
h:ae= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(c))
*_i64(a,uint32(b))=af
G=24
ag= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ag
H=16
ah= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ah
I=40
ai= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ai
J=32
aj= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=aj
K=48
ak= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ak
L=56
al= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=al
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a:return n
b:return 0
c:q=l0+32
goto d
e:e=k
f=h
i:s=4
Z= *_i32(a,uint32(f+s))
l= *_i32(a,uint32(f))
t=8
u= *_i32(a,uint32(f+t))
*_i32(a,uint32(e+t))=u
*_i32(a,uint32(e+s))=Z
*_i32(a,uint32(e))=l
if u&65280!=0{goto j
}
k:v=12
ab= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=ab
w=16
x=f+w
if x!=r{e=e+w
f=x
goto i
}
goto a
j:aa= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aa+1
goto k
f:i=k
z=y
j=h
l:ac= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ac
ad= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ad
A=16
B=i+A
C=j+A
D=z-1
if D!=0{i=B
z=D
j=C
goto l
}
E=B
F=C
goto g
}
func Fn8270(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i,j int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+8
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
e=Fn11538(m,d,8391203,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=a+16
return
a:return
c:g= *(*int32)(unsafe.Add(b,uint32(l0)+16))
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
i= *(*int32)(unsafe.Add(b,uint32(a)+8))
Fn8271(m,g-32,h,i)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn8329(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,f,g,c,h int32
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
*_i32(a,uint32(b)+80)=l0
*_i32(a,uint32(b)+64)=23407904
*_i32(a,uint32(b)+96)=0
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
func Fn8334(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,f,g,c,h int32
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
*_i32(a,uint32(b)+80)=l0
*_i32(a,uint32(b)+64)=23408800
*_i32(a,uint32(b)+96)=0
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
func Fn8343(m*base.Module,l0 int32){a:=m.M
var e,b,c,d,f,g,h,i,j,k int32
_,_=g,i
e= *_i32(a,uint32(l0)+48)
b= *_i32(a,uint32(e-16))
c= *_i32(a,uint32(b)+20)
if c&1!=0{goto b
}
if c&2==0{goto c
}
d=9478948
d:f= *(*int32)(unsafe.Add(a,_consts[55]))
g=Fn11970(m,f,d,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
c:i=Fn8297(m,b,0,l0+48)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn13434(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
b:d=9477748
goto d
a:return
}
func Fn8514(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h,i,j int32
_=i
c= *(*int32)(unsafe.Add(a,_consts[56]))
if c!=0{goto c
}
if l1==0{goto a
}
e=int32(*_u8(a,uint32(l1)+8))
if e!=8{goto a
}
f=int32(*_u8(a,uint32(l0-16)))
if f&2==0{goto d
}
a:Fn13566(m,l0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return
c:b=0
Fn13876(m,b,9035678,b)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
d:h= *_i32(a,uint32(l1))
i=Fn8470(m,l0-88,h,l2)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
return
}
func Fn8735(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,i,d,j,e,b,k,l int32
f= *_i32(a,uint32(l0)+28)
if f!=0{Fn11501(m)
a=m.M
g=m.ExcPending
if g!=0{return
}
return
}
h= *(*int32)(unsafe.Add(a,_consts[57]))
c=Fn13251(m,h,8827380,12)
a=m.M
if c==0{b=0
}else{i= *_i32(a,uint32(c))
d= *_i32(a,uint32(20+i))
j= *(*int32)(unsafe.Add(a,_consts[58]))
if d!=0{e=d
}else{e=j
}
b=e
}
if b==0{*_i32(a,uint32(l1)+8)=2
return
}
*_i32(a,uint32(l1))=b
k=int32(*_u8(a,uint32(b)+4))
if k&64!=0{*_i32(a,uint32(l1)+8)=6
return
}
l= *_i32(a,uint32(b))
*_i32(a,uint32(b))=l+1
*_i32(a,uint32(l1)+8)=262
return
}
func Fn8893(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var g,h,i,c,d,b,e,j,k,f,l int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
c= *_i32(a,uint32(l1)+8)
d=0
*_i32(a,uint32(c)+140)=d
b= *_i32(a,uint32(c))
if b==d{goto a
}
e= *_i32(a,uint32(b)+8)
if e==0{goto a
}
j=m.T0[e].(func(*base.Module,int32)int32)(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if j!=0{f= -1
goto d
}
a:f=0
d:l=m.G0
m.G0=l+32
return f
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn9047(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c,g,h,i,j,k int32
_=i
d= *_i32(a,uint32(l0)+28)
if d!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
f=int32(*_u8(a,uint32(b-24)))
if f==1{goto e
}
a:g=int32(*_u8(a,uint32(b-23)))
if g!=0{goto b
}
h= *(*int32)(unsafe.Add(a,_consts[59]))
i=Fn11970(m,h,8667612,0)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
return
d:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:return
f:Fn9028(m,c,b-56)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
goto b
e:c= *_i32(a,uint32(b-16))
if c!=0{goto f
}
goto a
goto a
}
func Fn9214(m*base.Module,l0 int32)int32{a:=m.M
var i,d,j,e,k,l,c,n,f,g,h,o,p,b int32
i= *(*int32)(unsafe.Add(a,_consts[60]))
d=Fn13505(m,l0,0,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d!=0{b=d
goto b
}
e=0
k= *(*int32)(unsafe.Add(a,_consts[61]))
l= *(*int32)(unsafe.Add(a,_consts[62]))
c=Fn13506(m,l0,e,k,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{b=e
goto b
}
f= *_i32(a,uint32(c)+116)
if f!=0{goto d
}
c:h=Fn11243(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(h)+24)
*_i32(a,uint32(c)+116)=p
b=h
b:return b
a:return 0
d:g= *_i32(a,uint32(f)+20)
if g!=0{b=g
goto b
}
goto c
goto c
}
func Fn9368(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,g,b,h,d,i,j int32
var k,l,e float64
f= *_i32(a,uint32(l0)+28)
if f!=1{goto b
}
d=l0+48
i=int32(*_u8(a,uint32(l0)+56))
if i==5{goto c
}
l=Fn13654(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=l
d: *_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=e
return
b:c=1
Fn11502(m,c,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
c:k= *_f64(a,uint32(d))
e=k
goto d
}
func Fn9520(m*base.Module,l0 int32){a:=m.M
var e,b,c,f,d,g,h,i,j,k,l,n,o,p,q int32
Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=l0-4
c= *_i32(a,uint32(b))
if c==0{goto b
}
f= *_i32(a,uint32(c)+8)
d=f-1
*_i32(a,uint32(c)+8)=d
if d!=0{goto b
}
g= *_i32(a,uint32(c)+4)
Fn14434(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+4)
Fn11415(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b))
n= *_i32(a,uint32(l))
Fn14746(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b))
Fn11415(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:return
a:return
}
func Fn9559(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,c,h,i,d,j,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-4))
if c!=0{goto b
}
d=9022647
c:Fn13876(m,0,d,0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
d:return
e:k= *_i32(a,uint32(b-16))
l= *_i32(a,uint32(k)+12)
if l!=0{goto f
}
e=2
g: *_i32(a,uint32(l1)+8)=e
return
b:h= *_i32(a,uint32(b-8))
i= *_i32(a,uint32(c)+12)
if h==i{goto e
}
d=9047372
goto c
f:e=3
goto g
}
func Fn9756(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,b,j int32
c=int32(*_u8(a,uint32(l0)))
switch c-1{case 0:goto b
case 1:goto c
case 2:goto d
default:}
e:j=0
*_u8(a,uint32(l0))=uint8(j)
return
a: *_u8(a,uint32(l1))=uint8(b)
goto e
d:g=int32(*_u8(a,uint32(l0)+3))
h=int32(*_u8(a,uint32(l0)+2))
i=int32(*_u8(a,uint32(l0)+1))
b=g+(h*10+i*100)
goto a
c:e=int32(*_u8(a,uint32(l0)+2))
f=int32(*_u8(a,uint32(l0)+1))
b=e+f*10
goto a
b:d=int32(*_u8(a,uint32(l0)+1))
b=d
goto a
}
func Fn9884(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,f,g,e,c,h int32
d=0
b=Fn38022(m,20)
a=m.M
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b)+12)=l0
f=Fn38022(m,l0<<2)
a=m.M
*_i32(a,uint32(b))=f
if d<l0{g=l0
e=f
for{c=Fn38022(m,16)
a=m.M
*_i32(a,uint32(c)+8)=7674
*_i32(a,uint32(c)+12)=0
*_i64(a,uint32(c))=0
*_i32(a,uint32(e))=c
h=g-1
if h!=0{g=h
e=e+4
continue
}
break
break
}
}else{}
return b
}
func Fn9886(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,g,d,c,h int32
e=0
b=Fn38022(m,20)
a=m.M
*_i32(a,uint32(b)+16)=e
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b)+12)=l0
f=Fn38022(m,l0<<2)
a=m.M
*_i32(a,uint32(b))=f
if e<l0{g=l0
d=f
for{c=Fn38022(m,16)
a=m.M
*_i32(a,uint32(c)+8)=7674
*_i32(a,uint32(c)+12)=0
*_i64(a,uint32(c))=0
*_i32(a,uint32(d))=c
h=g-1
if h!=0{g=h
d=d+4
continue
}
break
break
}
}else{}
*_i32(a,uint32(b)+8)=l2
return b
}
func Fn9915(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,j,k,l,f,g,h,c,i int32
d=0
b=Fn38022(m,8)
a=m.M
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=l1
e= *(*int32)(unsafe.Add(a,_consts[63]))
j= *_i32(a,uint32(e))
if uint32(l0)<uint32(j){k= *_i32(a,uint32(e)+4)
l=int32(*_u8(a,uint32(k+int32(uint32(l0)>>3))))
f=l&(int32(1)<<(uint(l0&7)%32))
}else{f=d
}
if f!=0{g=l0<<2
h= *_i32(a,uint32(g)+uint32(_consts[64]))
if h==0{*_i32(a,uint32(g)+uint32(_consts[64]))=b
return
}
c=h
for{i= *_i32(a,uint32(c)+4)
if i!=0{c=i
continue
}
break
break
}
*_i32(a,uint32(c)+4)=b
return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn9916(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,b,k,l,n,c,d,e,o,p,f,g,q int32
h=m.G0
i=m.G4
if h-i<65536{goto a
}
j=m.G0
m.G0=j-32
b= *(*int32)(unsafe.Add(a,_consts[63]))
k= *_i32(a,uint32(b))
if uint32(l0)<uint32(k){goto b
}
c=0
c:if c==0{goto d
}
d=2
e= *_i32(a,uint32(l0<<(uint(d)%32))+uint32(_consts[65]))
if e!=0{goto e
}
f=d
f:g=f
g:q=m.G0
m.G0=q+32
return g
a:base.Wasm_trap_unreachable()
for{}
b:l= *_i32(a,uint32(b)+4)
n=int32(*_u8(a,uint32(l+int32(uint32(l0)>>3))))
c=n&(int32(1)<<(uint(l0&7)%32))
goto c
d:g=2
goto g
e:o=m.T0[e].(func(*base.Module,int32)int32)(m,l1)
a=m.M
p=m.ExcPending
if p==0{f=o
goto f
}
return 0
}
func Fn10048(m*base.Module){a:=m.M
var b,e,f,g,h,c,d,i int32
b=0
e=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if e&4==b{goto a
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if f&1!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[68]))
switch g-1{case 0:goto b
default:c=b
case 3:goto c
}
d:d=c
e:if d==0{goto a
}
Fn10045(m)
a=m.M
i=m.ExcPending
if i!=0{goto f
}
a:return
b:h=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
c=base.B2i32(h&36!=0)
goto d
c:d=1
goto e
f:return
}
func Fn10051(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,b,o int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if f!=1{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[70]))
h= *_i32(a,uint32(g)+28)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
if i!= -1{goto a
}
b=0
d:o=m.G0
m.G0=o+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:k= *(*int32)(unsafe.Add(a,_consts[69]))
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
n=m.ExcPending
if n==0{b=l
goto d
}
c:return 0
}
func Fn10100(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,H,t,f,I,J,K,u,b,L,i,j,v,N,O,w int32
var g,P,x,y,k,l,Q,R,z,S,T,A,c,n,o,U int32
var V,B,h,W,C,D,p,q,X,Y,Z,aa,E,d,ab,r int32
var F,s,G int32
e=Fn9983(m,l1,l2,2,l3)
a=m.M
H=m.ExcPending
if H!=0{goto e
}
if e==0{goto f
}
t= *_i32(a,uint32(e)+8)
if t!=0{goto g
}
h:b=0
i:if b!=0{goto j
}
E=0
d=Fn38022(m,20)
a=m.M
*_i32(a,uint32(d)+4)=5
*_i32(a,uint32(d))=8516106
ab=Fn9952(m,8494788,8)
a=m.M
*_i32(a,uint32(d)+16)=E
*_i32(a,uint32(d)+12)=E
*_i32(a,uint32(d)+8)=ab
r=e+8
k:F= *_i32(a,uint32(r))
if F!=0{r=F+12
goto k
}
*_i32(a,uint32(r))=d
l:s=l0+12
m:G= *_i32(a,uint32(s))
if G!=0{s=G+16
goto m
}
*_i32(a,uint32(s))=e
return 0
e:return 0
f:return-1
g:f=t
n:I= *_i32(a,uint32(f))
J=Fn37990(m,I,8516106)
a=m.M
if J==0{goto o
}
u= *_i32(a,uint32(f)+12)
if u!=0{f=u
goto n
}
goto h
o:K= *_i32(a,uint32(f)+8)
b=K
goto i
j:L=32
i= *_i32(a,uint32(b)+4)
if i==0{goto a
}
j= *_i32(a,uint32(b))
if j==0{goto a
}
v=1
if uint32(i-v)<uint32(j+v){goto a
}
N= *_i32(a,uint32(b)+8)
k=N
l=j
c: *_u8(a,uint32(k+l))=uint8(L)
Q= *_i32(a,uint32(b)+8)
R= *_i32(a,uint32(b))
z=1
S=0
*_u8(a,uint32(Q+R+z))=uint8(S)
T= *_i32(a,uint32(b))
*_i32(a,uint32(b))=T+z
A=8494788
c=Fn37997(m,A)
a=m.M
n= *_i32(a,uint32(b)+4)
if n==0{goto b
}
o= *_i32(a,uint32(b))
if o==0{goto b
}
if uint32(n-1)<uint32(c+o){goto b
}
U= *_i32(a,uint32(b)+8)
p=U
q=o
d:if c!=0{goto p
}
q:X= *_i32(a,uint32(b)+8)
Y= *_i32(a,uint32(b))
Z=0
*_u8(a,uint32(X+Y+c))=uint8(Z)
aa= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aa+c
goto l
a:O= *_i32(a,uint32(b)+8)
w=1025
g=Fn38025(m,O,i+w)
a=m.M
*_i32(a,uint32(b)+8)=g
P= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=P+w
x= *_i32(a,uint32(b))
if x!=0{k=g
l=x
goto c
}
y=0
*_u8(a,uint32(g))=uint8(y)
k=g
l=y
goto c
b:V= *_i32(a,uint32(b)+8)
B=c+1024
h=Fn38025(m,V,n+B)
a=m.M
*_i32(a,uint32(b)+8)=h
W= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=W+B
C= *_i32(a,uint32(b))
if C!=0{p=h
q=C
goto d
}
D=0
*_u8(a,uint32(h))=uint8(D)
p=h
q=D
goto d
p:base.MemoryCopy(m,p+q,A,c)
goto q
}
func Fn10115(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,n,f,o,g,b,p,d,h,q,r,i,s,j,c,t int32
var e,k int32
l= *_i32(a,uint32(l0))
n= *(*int32)(unsafe.Add(a,_consts[71]))
f= *_i32(a,uint32(n<<2)+uint32(_consts[72]))
o=Fn37997(m,f)
a=m.M
g=0
b=Fn38022(m,20)
a=m.M
*_i32(a,uint32(b)+4)=6
*_i32(a,uint32(b))=8530283
p=Fn9952(m,f,o)
a=m.M
*_i32(a,uint32(b)+16)=g
*_i32(a,uint32(b)+12)=g
*_i32(a,uint32(b)+8)=p
d=l+8
for{h= *_i32(a,uint32(d))
if h!=0{d=h+12
continue
}
break
break
}
*_i32(a,uint32(d))=b
q= *_i32(a,uint32(l0))
r= *(*int32)(unsafe.Add(a,_consts[73]))
i= *_i32(a,uint32(r<<2)+uint32(_consts[74]))
s=Fn37997(m,i)
a=m.M
j=0
c=Fn38022(m,20)
a=m.M
*_i32(a,uint32(c)+4)=6
*_i32(a,uint32(c))=8711517
t=Fn9952(m,i,s)
a=m.M
*_i32(a,uint32(c)+16)=j
*_i32(a,uint32(c)+12)=j
*_i32(a,uint32(c)+8)=t
e=q+8
for{k= *_i32(a,uint32(e))
if k!=0{e=k+12
continue
}
break
break
}
*_i32(a,uint32(e))=c
return
}
func Fn10122(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,f,n,g,b,o,d,h,p,q,i,r,j,c,s,e int32
var k int32
*(*int32)(unsafe.Add(a,_consts[71]))=3
l= *_i32(a,uint32(l0))
f= *(*int32)(unsafe.Add(a,_consts[75]))
n=Fn37997(m,f)
a=m.M
g=0
b=Fn38022(m,20)
a=m.M
*_i32(a,uint32(b)+4)=6
*_i32(a,uint32(b))=8530283
o=Fn9952(m,f,n)
a=m.M
*_i32(a,uint32(b)+16)=g
*_i32(a,uint32(b)+12)=g
*_i32(a,uint32(b)+8)=o
d=l+8
for{h= *_i32(a,uint32(d))
if h!=0{d=h+12
continue
}
break
break
}
*_i32(a,uint32(d))=b
p= *_i32(a,uint32(l0))
q= *(*int32)(unsafe.Add(a,_consts[73]))
i= *_i32(a,uint32(q<<2)+uint32(_consts[74]))
r=Fn37997(m,i)
a=m.M
j=0
c=Fn38022(m,20)
a=m.M
*_i32(a,uint32(c)+4)=6
*_i32(a,uint32(c))=8711517
s=Fn9952(m,i,r)
a=m.M
*_i32(a,uint32(c)+16)=j
*_i32(a,uint32(c)+12)=j
*_i32(a,uint32(c)+8)=s
e=p+8
for{k= *_i32(a,uint32(e))
if k!=0{e=k+12
continue
}
break
break
}
*_i32(a,uint32(e))=c
return
}
func Fn10133(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,d,g int32
e= *_i32(a,uint32(l1))
Fn38023(m,e)
a=m.M
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(b)+4)
if c&64!=0{goto a
}
f= *_i32(a,uint32(b))
d=f-1
*_i32(a,uint32(b))=d
if d!=0{goto a
}
if c&128!=0{goto b
}
Fn11415(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a:Fn38023(m,l1)
a=m.M
return
b:Fn38023(m,b)
a=m.M
Fn38023(m,l1)
a=m.M
return
c:return
}
func Fn10142(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h int32
c=m.G0
b=c-16
m.G0=b
d=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if d&1==0{goto b
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if f==0{goto c
}
a:h=0
*(*uint8)(unsafe.Add(a,_consts[76]))=uint8(h)
d:m.G0=b+16
return
b: *_i32(a,uint32(b))=8690115
Fn13870(m,2,9565637,b)
a=m.M
e=m.ExcPending
if e==0{goto d
}
e:return
c:Fn13870(m,8,9033789,0)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
goto a
goto a
}
func Fn10202(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,c,h,i,j,k,l int32
var n int64
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
b=f-16
m.G0=b
n=Fn9959(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=Fn9960(m,n)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=c
Fn9881(m,i,9774181,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn38023(m,c)
a=m.M
k= *_i32(a,uint32(l0))
Fn9882(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn10427(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,d,g,h,i,b,e int32
c= *_i32(a,uint32(l0))
if c!=0{goto a
}
b:Fn13748(m,l0,l2)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+4)
b=i
e=h
d:if l2!=0{goto e
}
f: *_i32(a,uint32(l0)+4)=l2+b
return 1
a:f= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+4)
if uint32(l2)<uint32(f-d){b=d
e=c
goto d
}
goto b
c:return 0
e:base.MemoryCopy(m,b+e,l1,l2)
goto f
}
func Fn10455(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
e=Fn11538(m,d,8685424,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto b
}
g= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(g))
i= *(*int32)(unsafe.Add(a,_consts[77]))
j=Fn13504(m,h,8401704,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
Fn13501(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=b+16
return
a:return
}
func Fn10622(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,b,h,i,j,k,l,n,o,c,p int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+716)
b=g-1
*_i32(a,uint32(l0)+716)=b
if b==0{goto b
}
c=0
c:p=m.G0
m.G0=p+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:h= *_i32(a,uint32(l0)+864)
i= *_i32(a,uint32(h)+180)
j=m.T0[i].(func(*base.Module,int32)int32)(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
l= *_i32(a,uint32(l0)+864)
n= *_i32(a,uint32(l)+156)
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o==0{c=j
goto c
}
d:return 0
}
func Fn10658(m*base.Module,l0 int32)int32{a:=m.M
var c,b,h,i,d,e,f,j,g,k int32
c=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(176)))
b=Fn38022(m,c)
a=m.M
if b==0{goto a
}
h=int32(*_u8(a,uint32(b-4)))
if h&3==0{goto a
}
if c==0{goto a
}
base.MemoryFill(m,b,int32(0),c)
a:i=Fn14000(m)
a=m.M
*_i32(a,uint32(b)+12)=i
d=b+20
*_i32(a,uint32(d)+12)=0
*_i64(a,uint32(d)+4)=0
*_i32(a,uint32(d))=4
e=b+36
*_i32(a,uint32(e)+12)=0
*_i64(a,uint32(e)+4)=0
*_i32(a,uint32(e))=8
f=0
Fn13253(m,b+56,f,f,f)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
g=0
Fn13253(m,b+112,g,8225,g)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(b)+172)=l0
*_i32(a,uint32(b)+168)=27829532
return b
}
b:return 0
}
func Fn10724(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,c,p int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b=0
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g)+4)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,b,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=1{goto c
}
c=1
d:p=m.G0
m.G0=p+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(k)+152)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,l0,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=base.B2i32(n==1)
goto d
}
func Fn10728(m*base.Module,l0 int32)int32{a:=m.M
var c,f,g,h,e,d,i,j,k,l,b,n int32
c=0
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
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
i= *_i32(a,uint32(d)+864)
j= *_i32(a,uint32(i)+136)
k=m.T0[j].(func(*base.Module,int32)int32)(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
b=int32(uint32(k&8)>>3)
a:n=m.G0
m.G0=n+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn10774(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,b,c,d,e,k,l,f,g,n int32
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
b= *_i32(a,uint32(l0)+24)
if b==0{goto c
}
d=b
d:e= *_i32(a,uint32(d))
if e==0{goto a
}
k=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
g=k
f:n=m.G0
m.G0=n+32
return g
b:base.Wasm_trap_unreachable()
for{}
a:f=0
*_u8(a,uint32(l3))=uint8(f)
g=f
goto f
c:c= *_i32(a,uint32(l0)+28)
if c==0{goto a
}
d=c
goto d
e:return 0
}
func Fn10791(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,b,h,i,j,k,l,n,o int32
_=j
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+104)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:l= *_i32(a,uint32(l0)+32)
Fn10549(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c:h= *_i32(a,uint32(b)+864)
i= *_i32(a,uint32(h)+168)
j=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0))=0
goto d
}
func Fn10795(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,h,c,i,j,d,k,l,n int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+48)
if b!=0{goto b
}
c:n=m.G0
m.G0=n+32
return
a:base.Wasm_trap_unreachable()
for{}
b:h= *_i32(a,uint32(b)+8)
c= *_i32(a,uint32(h)+8)
if c!=0{goto d
}
d=b
e:k= *(*int32)(unsafe.Add(a,_consts[78]))
m.T0[k].(func(*base.Module,int32))(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
*_i32(a,uint32(l0)+48)=0
goto c
d:m.T0[c].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{j= *_i32(a,uint32(l0)+48)
d=j
goto e
}
f:return
}
func Fn10805(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
if l0!=0{goto c
}
d:o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
c:e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+124)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+68)
m.T0[i].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=int32(*_u8(a,uint32(l0)+4))
l= *(*int32)(unsafe.Add(a,_consts[79]))
m.T0[l].(func(*base.Module,int32,int32))(m,l0,k)
a=m.M
n=m.ExcPending
if n==0{goto d
}
a:return
}
func Fn10807(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,g,h,b,i,j,c,k,l,n,o,p,q,r int32
_,_=k,p
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
if l0==0{goto b
}
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+80)
b=m.T0[h].(func(*base.Module,int32)int32)(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto b
}
j=int32(*_u8(a,uint32(l0)+4))
if j!=0{goto d
}
c=11
e:k=Fn11207(m,b,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+84)
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,l0,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:r=m.G0
m.G0=r+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:c=27
goto e
}
func Fn10928(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,c,j,k,l,f,n,g,h,d,i,o,b int32
e= -1
c=l1+20
j= *_i32(a,uint32(l1)+16)
k=Fn37982(m,c,0,j)
a=m.M
if k!=0{b=e
goto a
}
l=Fn37992(m,c,9836296)
a=m.M
f=l+c
n=int32(*_u8(a,uint32(f)))
if n!=0{goto b
}
g=0
c:if g!=0{b=e
goto a
}
if l1!=0{goto d
}
h=0
e: *_i32(a,uint32(l2+l3))=h
d=0
i= *(*int32)(unsafe.Add(a,_consts[80]))
if i==d{b=d
goto a
}
m.T0[i].(func(*base.Module))(m)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
b=d
a:return b
b:g=f
goto c
d:h=l1+20
goto e
f:return 0
}
func Fn10962(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,i,j,k,c,d,l int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
b= *(*int32)(unsafe.Add(a,_consts[81]))
if b&1048576!=0{goto b
}
if b&2!=0{goto c
}
i= *(*int32)(unsafe.Add(a,_consts[82]))
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
c=j
e:d=c
f:l=m.G0
m.G0=l+32
return d
a:base.Wasm_trap_unreachable()
for{}
b:Fn10963(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{d=l1
goto f
}
d:return 0
c:c=0
goto e
}
func Fn11001(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i int32
_=g
c=m.G0
a=c-16
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+8))=1
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+8
e=Fn11538(m,d,9136266,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
if e!= -1{g=28086648
h= *(*int32)(unsafe.Add(b,_consts[81]))
i= *(*int32)(unsafe.Add(b,uint32(a)+8))
*(*int32)(unsafe.Add(b,_consts[81]))=h&-2|base.B2i32(i!=0)
}else{}
m.G0=a+16
return
}
func Fn11007(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,b,i,j,c,d int32
e=int32(*_u8(a,uint32(l0)+8))
switch e-6{case 0:goto c
case 1:goto d
default:}
a:return
b:Fn38023(m,d)
a=m.M
goto a
c:b= *_i32(a,uint32(l0))
i=int32(*_u8(a,uint32(b)+4))
if i&64!=0{goto a
}
j= *_i32(a,uint32(b))
c=j-1
*_i32(a,uint32(b))=c
if c!=0{goto a
}
d=b
goto b
d:f= *_i32(a,uint32(l0))
Fn13313(m,f)
a=m.M
g=m.ExcPending
if g==0{h= *_i32(a,uint32(l0))
d=h
goto b
}
return
}
func Fn11094(m*base.Module,l0 int32){a:=m.M
var b,d,e,c,f,g,h,i int32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto b
}
c:return
b:d= *_i32(a,uint32(b))
Fn11108(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c= *_i32(a,uint32(b)+4)
f=int32(*_u8(a,uint32(l0)+16))
if f&2!=0{goto d
}
Fn11415(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
e:h=int32(*_u8(a,uint32(l0)+16))
if h&2!=0{goto f
}
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
g: *_i32(a,uint32(l0)+20)=0
goto c
a:return
d:Fn38023(m,c)
a=m.M
goto e
f:Fn38023(m,b)
a=m.M
goto g
}
func Fn11104(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,c,g,h,i,j int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
if l0!=0{goto d
}
a:j=m.G0
m.G0=j+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b= *_i32(a,uint32(l0))
if b==0{goto b
}
c= *_i32(a,uint32(b)+12)
if c==0{goto b
}
m.T0[c].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
b:h=int32(*_u8(a,uint32(l0)+16))
if h&2!=0{goto f
}
Fn11415(m,l0)
a=m.M
i=m.ExcPending
if i==0{goto a
}
e:return
f:Fn38023(m,l0)
a=m.M
goto a
}
func Fn11124(m*base.Module,l0 int32){a:=m.M
var d,b,e,c,f,g,h,i int32
d= *_i32(a,uint32(l0)+24)
b=d-1
*_i32(a,uint32(l0)+24)=b
if b==0{goto c
}
d:return
c:e=int32(*_u8(a,uint32(l0)+20))
if e!=1{goto a
}
c= *_i32(a,uint32(l0)+12)
f=int32(*_u8(a,uint32(l0)+21))
if f==1{goto e
}
Fn11415(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:h=int32(*_u8(a,uint32(l0)+21))
if h==1{goto f
}
Fn11415(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto d
e:Fn38023(m,c)
a=m.M
goto a
b:return
f:Fn38023(m,l0)
a=m.M
return
}
func Fn11162(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,e,j,k,l,f,c,g,h,d,n,o int32
b=Fn11447(m)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
e=0
base.MemoryFill(m,b+16,e,int32(152))
*_i32(a,uint32(b))=l0
*_i64(a,uint32(b)+8)=34359738371
j= *_i32(a,uint32(l0)+68)
if j<e{goto c
}
l=Fn37920(m,l0)
a=m.M
f= *_i32(a,uint32(l0)+56)
if l==0{c=f
goto a
}
Fn37921(m,l0)
a=m.M
c=f
a:if c<0{goto d
}
g=c
e:h=0
*_i32(a,uint32(b)+16)=h
*_i32(a,uint32(b)+4)=g
d=Fn11205(m,27830688,b,h,l1)
a=m.M
n=m.ExcPending
if n==0{o= *_i32(a,uint32(d)+100)
*_i32(a,uint32(d)+100)=o|1
return d
}
b:return 0
c:k= *_i32(a,uint32(l0)+56)
c=k
goto a
d: *(*int32)(unsafe.Add(a,_consts[83]))=8
g= -1
goto e
}
func Fn11227(m*base.Module,l0 int32,l1 int64)int32{b:=m.M
var f,g,h,a,i,c,d,j,e int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
a=h-16
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+8))=l1
i= *(*int32)(unsafe.Add(b,uint32(l0)))
c= *(*int32)(unsafe.Add(b,uint32(i)+32))
if c!=0{goto b
}
c:e= -2
d:m.G0=a+16
return e
a:base.Wasm_trap_unreachable()
for{}
b:d=m.T0[c].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,10,1,a+8)
b=m.M
j=m.ExcPending
if j!=0{goto e
}
if d!= -2{e=d
goto d
}
goto c
e:return 0
}
func Fn11247(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,k,l,f,n,d,o,p,c,g,h,i,q,e,j int32
b=0
if l1==b{c=b
goto a
}
k= *_i32(a,uint32(l1)+8)
l=Fn37997(m,l0)
a=m.M
f=Fn13251(m,k,l0,l)
a=m.M
if f==0{c=b
goto a
}
n= *_i32(a,uint32(f))
d=Fn13251(m,n,8547686,16)
a=m.M
if d==0{c=b
goto a
}
o=int32(*_u8(a,uint32(d)+8))
switch o-1{case 0:c=b
goto a
default:j=b
case 5:goto d
}
e:return j
a:if c==0{goto f
}
h=Fn13325(m,28081088,c)
a=m.M
if h!=0{i=h
goto b
}
e=0
c:j=e
goto e
d:p= *_i32(a,uint32(d))
c=p
goto a
b:q= *_i32(a,uint32(i))
e=q
goto c
f:g=Fn13251(m,28081088,8785535,9)
a=m.M
if g!=0{i=g
goto b
}
e=0
goto c
}
func Fn11256(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,e,a,f,g,h,i,d int32
c=0
e=m.G0
a=e-80
m.G0=a
base.MemoryFill(m,a+12,c,int32(68))
f=l1<<3&24
*(*uint8)(unsafe.Add(b,uint32(a)+12))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+8))=9
g=Fn11214(m,l0,7,c,a+8)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
i= *(*int32)(unsafe.Add(b,uint32(a)+72))
m.G0=a+80
if g!=0{d= -1
}else{d=i
}
return d
}
func Fn11615(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,e,c,i,f,g,j,d,k,l int32
_=k
h=m.G0
b=h-16
m.G0=b
if l1!=0{e=3
}else{e=2
}
*_i32(a,uint32(b)+8)=e
c=0
i= *(*int32)(unsafe.Add(a,_consts[84]))
f= *_i32(a,uint32(i)+32)
if f==c{d=c
}else{g= *_i32(a,uint32(f)+12)
if g==0{d=c
}else{j= *_i32(a,uint32(g)+4)
d=int32(uint32(j)>>31)
}
}
k=Fn11612(m,l0,b,d)
a=m.M
l=m.ExcPending
if l!=0{return
}
m.G0=b+16
return
}
func Fn11616(m*base.Module,l0 int32,l1 int64){a:=m.M
var c,g,b,h,e,f,i,d,j,k int32
_=j
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=l1
h= *(*int32)(unsafe.Add(a,_consts[84]))
e= *_i32(a,uint32(h)+32)
if e==c{d=c
}else{f= *_i32(a,uint32(e)+12)
if f==0{d=c
}else{i= *_i32(a,uint32(f)+4)
d=int32(uint32(i)>>31)
}
}
j=Fn11612(m,l0,b,d)
a=m.M
k=m.ExcPending
if k!=0{return
}
m.G0=b+16
return
}
func Fn11617(m*base.Module,l0 int32,l1 float64){a:=m.M
var c,g,b,h,e,f,i,d,j,k int32
_=j
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=l1
h= *(*int32)(unsafe.Add(a,_consts[84]))
e= *_i32(a,uint32(h)+32)
if e==c{d=c
}else{f= *_i32(a,uint32(e)+12)
if f==0{d=c
}else{i= *_i32(a,uint32(f)+4)
d=int32(uint32(i)>>31)
}
}
j=Fn11612(m,l0,b,d)
a=m.M
k=m.ExcPending
if k!=0{return
}
m.G0=b+16
return
}
func Fn11618(m*base.Module,l0 int32){a:=m.M
var c,g,b,h,i,e,f,j,d,k,l int32
_=k
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+8)=6
h= *(*int32)(unsafe.Add(a,_consts[58]))
*_i32(a,uint32(b))=h
i= *(*int32)(unsafe.Add(a,_consts[84]))
e= *_i32(a,uint32(i)+32)
if e==c{d=c
}else{f= *_i32(a,uint32(e)+12)
if f==0{d=c
}else{j= *_i32(a,uint32(f)+4)
d=int32(uint32(j)>>31)
}
}
k=Fn11612(m,l0,b,d)
a=m.M
l=m.ExcPending
if l!=0{return
}
m.G0=b+16
return
}
func Fn11622(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,b,h,e,f,i,d,j,k int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=l1
h= *(*int32)(unsafe.Add(a,_consts[84]))
e= *_i32(a,uint32(h)+32)
if e==c{d=c
}else{f= *_i32(a,uint32(e)+12)
if f==0{d=c
}else{i= *_i32(a,uint32(f)+4)
d=int32(uint32(i)>>31)
}
}
j=Fn11612(m,l0,b,d)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
m.G0=b+16
return j
}
func Fn11630(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
_,_=e,i
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e=28089396
f= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=l0
g= *_i32(a,uint32(l1)+20)
h= *_i32(a,uint32(g)+24)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,l2,l3,0)
a=m.M
j=m.ExcPending
if j!=0{return
}
*(*int32)(unsafe.Add(a,_consts[85]))=f
k=m.G0
m.G0=k+32
return
}
}
func Fn11699(m*base.Module,l0 int32,l1 int32){a:=m.M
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
c= *_i32(a,uint32(b)+32)
g= *_i32(a,uint32(b)+36)
d= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1)+8)=d
*_i32(a,uint32(l1)+4)=g
*_i32(a,uint32(l1))=c
if d&65280!=0{h= *_i32(a,uint32(c))
*_i32(a,uint32(c))=h+1
}else{}
return
}
func Fn11721(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
b=Fn11437(m)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
*_i32(a,uint32(b)+16)=5
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
f=0
*_u8(a,uint32(b)+25)=uint8(f)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
g= *(*int32)(unsafe.Add(a,_consts[86]))
*_i32(a,uint32(b)+20)=g
h=int32(*(*uint8)(unsafe.Add(a,_consts[87])))
*_u8(a,uint32(b)+24)=uint8(h)
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn11742(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,b,d,l,n,e,o,p,g,h,f,i,q,c,r int32
var s int32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
if l0==0{goto a
}
b=l0
c:d= *_i32(a,uint32(b)+16)
l=int32(*_u8(a,uint32(b)+24))
if l==8{goto d
}
if d!=0{h=d
goto e
}
e= *_i32(a,uint32(b)+12)
if e!=0{goto f
}
g:g= *_i32(a,uint32(b)+32)
if g!=0{b=g
goto c
}
a:h=0
e:f=h
h:if f==0{goto i
}
c= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l1))=c
r=int32(*_u8(a,uint32(c)+4))
if r&64!=0{goto j
}
s= *_i32(a,uint32(c))
*_i32(a,uint32(c))=s+1
*_i32(a,uint32(l1)+8)=262
return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
k:return
d:n= *_i32(a,uint32(d)+16)
f=n
goto h
f:o=int32(*_u8(a,uint32(e)))
if o!=1{goto a
}
p= *_i32(a,uint32(e)+12)
if p!=0{goto a
}
goto g
i:i=0
Fn13876(m,i,8548954,i)
a=m.M
q=m.ExcPending
if q!=0{goto k
}
return
j: *_i32(a,uint32(l1)+8)=6
return
}
func Fn11829(m*base.Module,l0 int32){a:=m.M
var e,c,f,d,b,g,h int32
e=int32(*_u8(a,uint32(l0)))
if e==2{c= *_i32(a,uint32(l0)+84)
if c!=0{f= *_i32(a,uint32(c))
*_i32(a,uint32(c))=f+1
}else{}
d=0
*_i32(a,uint32(l0)+72)=d
*_i32(a,uint32(l0)+36)=d
}else{}
b= *_i32(a,uint32(l0)+8)
if b==0{}else{g=int32(*_u8(a,uint32(b)+4))
if g&64!=0{}else{h= *_i32(a,uint32(b))
*_i32(a,uint32(b))=h+1
}
}
return
}
func Fn11840(m*base.Module,l0 int32)int32{a:=m.M
var s,t,u,k,f,v,l,g,n,c,d,o,w,x,p,h int32
var q,i,b,e,y,z,A,B,C,D int32
var r,E,F,j,G int64
_=E
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
m.G0=u-32
k= *(*int32)(unsafe.Add(a,_consts[88]))
r= *_i64(a,uint32(l0)+8)
if r==0{goto f
}
j=r
g:f= *_i32(a,uint32(k)+16)
v= *_i32(a,uint32(k)+12)
l= *_i32(a,uint32(f+(v|base.I32_wrap_i64(j))<<2))
if l== -1{goto h
}
g=l+f
n= *_i32(a,uint32(g)+24)
if n==l0{i=g
goto b
}
c=g
d=n
i:G= *_i64(a,uint32(c)+16)
if G!=j{goto a
}
if d==0{goto a
}
o= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(l0)+16)
if o!=w{goto a
}
x=Fn37983(m,d+20,l0+20,o)
a=m.M
if x==0{i=c
goto b
}
a:p= *_i32(a,uint32(c)+12)
if p== -1{goto j
}
h=p+f
q= *_i32(a,uint32(h)+24)
if q!=l0{c=h
d=q
goto i
}
i=h
b:b=i
c:if b==0{goto d
}
e= *_i32(a,uint32(b))
y=int32(*_u8(a,uint32(e)+9))
if y!=1{goto d
}
z= *_i32(a,uint32(e))
A= *_i32(a,uint32(e)+4)
B=m.T0[A].(func(*base.Module,int32)int32)(m,z)
a=m.M
C=m.ExcPending
if C!=0{goto k
}
*_u8(a,uint32(e)+9)=uint8(B)
d:D=m.G0
m.G0=D+32
return base.B2i32(b!=0)
e:base.Wasm_trap_unreachable()
for{}
f:E=Fn13772(m,l0)
a=m.M
F= *_i64(a,uint32(l0)+8)
j=F
goto g
h:b=0
goto c
j:b=0
goto c
k:return 0
}
func Fn11957(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,b,g,h,c,i,d,j int32
e=Fn37997(m,l1)
a=m.M
f= *(*int32)(unsafe.Add(a,_consts[89]))
b=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l1,e,1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn11956(m,l0,b,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c= *_i32(a,uint32(b)+4)
if c&64!=0{goto b
}
i= *_i32(a,uint32(b))
d=i-1
*_i32(a,uint32(b))=d
if d!=0{goto b
}
if c&128!=0{goto c
}
Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return
a:return
c:Fn38023(m,b)
a=m.M
return
}
func Fn12029(m*base.Module,l0 int32)int32{a:=m.M
var b,c,g,h,d,i,j,e,f int32
if l0==0{goto a
}
b=l0
c:c= *_i32(a,uint32(b)+16)
g=int32(*_u8(a,uint32(b)+24))
if g==8{goto d
}
if c!=0{f=c
goto e
}
d= *_i32(a,uint32(b)+12)
if d!=0{goto f
}
b:e= *_i32(a,uint32(b)+32)
if e!=0{b=e
goto c
}
a:f=0
e:return f
d:h= *_i32(a,uint32(c)+16)
return h
f:i=int32(*_u8(a,uint32(d)))
if i!=1{goto a
}
j= *_i32(a,uint32(d)+12)
if j!=0{goto a
}
goto b
goto b
}
func Fn12374(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,f,g,d,e,h int32
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(b))
f= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(l1)+12)
d=l0+g
e= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+8)=e
*_i32(a,uint32(d)+4)=f
*_i32(a,uint32(d))=c
if e&65280!=0{h= *_i32(a,uint32(c))
*_i32(a,uint32(c))=h+1
}else{}
return l1+28
}
func Fn12393(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,f,g,e,h,b,i,j,k int32
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+8)
d=l0+c
f=int32(*_u8(a,uint32(d)+8))
if f==0{goto a
}
e=d
b:h= *_i32(a,uint32(l1)+32)
b=l0+h
i=int32(*_u8(a,uint32(b)+8))
if i==0{goto c
}
d:Fn12390(m,l0+16,e,b,l1,l0)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
k= *_i32(a,uint32(l0))
return k+56
a:Fn12090(m,c,l0)
a=m.M
g=m.ExcPending
if g==0{e=28089048
goto b
}
e:return 0
c: *_i32(a,uint32(b)+8)=1
goto d
}
func Fn12484(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,f,g,h,d,e,i int32
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(b))
f= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l1)+12)
d=g+h
e= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+8)=e
*_i32(a,uint32(d)+4)=f
*_i32(a,uint32(d))=c
if e&65280!=0{i= *_i32(a,uint32(c))
*_i32(a,uint32(c))=i+1
}else{}
return l1+28
}
func Fn12535(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,i,j,k,c,l,d,n,o,p int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(l0+e))
g= *_i32(a,uint32(l1)+4)
b=l0+g
h=Fn13301(m,f,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto b
}
Fn12079(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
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
func Fn12554(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(f))
h= *_i32(a,uint32(l0)+40)
i= *_i32(a,uint32(l1)+16)
j= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(j)+44)
m.T0[k].(func(*base.Module,int32,int32,int32))(m,b,g,h+i)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
n= *_i32(a,uint32(l0))
o=m.G0
m.G0=o+32
return n+28
}
}
func Fn12573(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,c,j,d,k,l,n int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+8)
Fn12572(m,e,l0+f,2,l1,l0)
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
func Fn12641(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,c,j,d,k,l,n int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+8)
Fn12640(m,e,l0+f,2,l1,l0)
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
func Fn12643(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,c,j,d,k,l,n int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+8)
Fn12640(m,l0+e,f,1,l1,l0)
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
func Fn12717(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,c,j,d,k,l,n int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+8)
Fn12716(m,e,l0+f,2,l1,l0)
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
func Fn12739(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,b,c,h,i,j,d,k,l,n,e,o,p int32
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l0)+40)
g= *_i32(a,uint32(l1)+16)
b= *_i32(a,uint32(f+g))
if b==0{goto a
}
e=b
b:o= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+o))=e
p= *_i32(a,uint32(l0))
return p+28
a:c= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(c))
i= *_i32(a,uint32(c)+16)
j= *_i32(a,uint32(l1)+4)
d=Fn12039(m,h,i,j)
a=m.M
k=m.ExcPending
if k==0{l= *_i32(a,uint32(l0)+40)
n= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l+n))=d
e=d
goto b
}
return 0
}
func Fn12949(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,g,h,d,e,i int32
f= *_i32(a,uint32(l1)+4)
b=l0+f
c= *_i32(a,uint32(b))
g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(l1)+12)
d=l0+h
e= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+8)=e
*_i32(a,uint32(d)+4)=g
*_i32(a,uint32(d))=c
if e&65280!=0{i= *_i32(a,uint32(c))
*_i32(a,uint32(c))=i+1
}else{}
return l1+28
}
func Fn13044(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,g,h,i,c,j,k,d int32
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(f))
h= *_i32(a,uint32(l0)+40)
i= *_i32(a,uint32(l1)+12)
c=Fn12109(m,l0+4,g,b+12,h+i)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
if c==0{k= *_i32(a,uint32(l0))
d=k
}else{*_i32(a,uint32(c)+8)=20
d=l1+28
}
m.G0=b+16
return d
}
func Fn13143(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,c int32
var i,d,e,f int64
g= *_i32(a,uint32(l1)+4)
b=l0+g
i= *_i64(a,uint32(b))
h= *_i32(a,uint32(l1)+12)
c=l0+h
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=i
d= *_i64(a,uint32(b))
e=d+1
if e<d{*_i32(a,uint32(b)+8)=5
f=4890909195324358656
}else{f=e
}
*_i64(a,uint32(b))=f
return l1+28
}
func Fn13145(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,c int32
var i,d,e,f int64
g= *_i32(a,uint32(l1)+4)
b=l0+g
i= *_i64(a,uint32(b))
h= *_i32(a,uint32(l1)+12)
c=l0+h
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=i
d= *_i64(a,uint32(b))
e=d-1
if d<=e{*_i32(a,uint32(b)+8)=5
f= -4332462841530417152
}else{f=e
}
*_i64(a,uint32(b))=f
return l1+28
}
func Fn13157(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,g,h,i,j,c,k,d,l int32
var n int64
b= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(e))
g= *_i32(a,uint32(l1)+8)
if int32(uint32(f)>>(uint(g<<1+6)%32))&3!=0{h=Fn12494(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
return h
}
j= *_i32(a,uint32(l1)+4)
c=l0+j
n= *_i64(a,uint32(c))
k= *_i32(a,uint32(l1)+12)
d=b+k
l= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+8)=l
*_i64(a,uint32(d))=n
return l1+28
}
func Fn13182(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,c,g,h,b,i,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
c= *_i32(a,uint32(l0)+76)
if c==0{goto a
}
g= *_i32(a,uint32(l1))
h= *_i32(a,uint32(l1)+8)
b=m.T0[c].(func(*base.Module,int32,int32)int32)(m,g,h)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
if b==0{goto a
}
j= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=j+b
k= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=k+b
a:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn13222(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,e,c,d,f,g,h,i,j int32
b= *_i32(a,uint32(l1))
e= *_i32(a,uint32(l1)+12)
c= *_i32(a,uint32(e)+68)
if b!=c{goto b
}
c:return
b:d=base.I32_div_s(b-c,int32(28))
f= *_i32(a,uint32(l0)+52)
if f!=0{goto d
}
e:Fn12105(m,l1,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn12106(m,l1,d,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto c
d:g= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=l1
Fn13220(m,l0)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l0)+48)=g
goto e
}
a:return
}
func Fn13229(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h,i,j,k,l,n int32
_=l
c= *_i32(a,uint32(l0)+28)
if c!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
e=int32(*_u8(a,uint32(b)+64))
if e!=0{goto a
}
f= *_i32(a,uint32(b)+48)
if f==0{goto a
}
g= *_i32(a,uint32(b)+136)
if g!=0{goto a
}
Fn13228(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i=int32(*_u8(a,uint32(b)+204))
j=i|4
*_u8(a,uint32(b)+204)=uint8(j)
a:k=int32(*_u8(a,uint32(b)+204))
if k&4==0{goto e
}
c:return
d:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
e:l=Fn11970(m,0,8708624,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto c
goto c
}
func Fn13255(m*base.Module)int32{b:=m.M
var a,c int32
a=Fn11474(m,56)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+48))=501
*(*int64)(unsafe.Add(b,uint32(a)+40))=int64(-9223372036854775807-1)
*(*int64)(unsafe.Add(b,uint32(a)+20))=0
*(*int32)(unsafe.Add(b,uint32(a)+16))=23707240
*(*int64)(unsafe.Add(b,uint32(a)+8))= -8589934584
*(*int64)(unsafe.Add(b,uint32(a)))=30064771073
*(*int64)(unsafe.Add(b,uint32(a)+28))=8
}else{}
return a
}
func Fn13508(m*base.Module,l0 int32){a:=m.M
var p,q,r,d,g,s,h,t,u,i,v,j,w,k,l,b int32
var x,n,e,f,y,o,z,A int32
var c,B,C int64
_=s
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
d= *_i32(a,uint32(l0))
g= *_i32(a,uint32(d)+16)
if g<0{goto b
}
s=28094152
c=base.I64_extend_i32_u(g)
h=0
t=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if t&4!=0{goto f
}
j= *(*int32)(unsafe.Add(a,_consts[91]))
w= *(*int32)(unsafe.Add(a,_consts[92]))
k= *_i32(a,uint32(j+(w|base.I32_wrap_i64(c))<<2))
if k== -1{e=h
goto a
}
l=k
g:b=l+j
C= *_i64(a,uint32(b)+16)
if C!=c{goto c
}
x= *_i32(a,uint32(b)+24)
if x!=0{goto c
}
f=b
d:y= *_i32(a,uint32(f))
o= *_i32(a,uint32(y)+4)
if o==0{goto b
}
m.T0[o].(func(*base.Module,int32))(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto h
}
b:Fn38023(m,d)
a=m.M
A=m.G0
m.G0=A+32
return
e:base.Wasm_trap_unreachable()
for{}
a:f=e
goto d
f:B=int64(*(*uint32)(unsafe.Add(a,_consts[93])))
if uint64(c)<uint64(B){goto i
}
j:f=0
goto d
i:u= *(*int32)(unsafe.Add(a,_consts[91]))
i=u+base.I32_wrap_i64(c)<<4
v=int32(*_u8(a,uint32(i)+8))
if v!=0{e=i
goto a
}
goto j
k:e=h
goto a
c:n= *_i32(a,uint32(b)+12)
if n!= -1{l=n
goto g
}
goto k
h:return
}
func Fn13547(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var d,e,a,f,b,c int32
if l1==0{goto c
}
d=1
if l0==l1{c=d
goto a
}
e=l0
d:a= *(*int32)(unsafe.Add(g,uint32(e)+8))
if a!=0{goto e
}
f:if a!=0{c=d
goto a
}
f=l1
g:b= *(*int32)(unsafe.Add(g,uint32(f)+8))
if l0!=b{goto h
}
b:c=base.B2i32(b!=0)
a:return c
c:return 0
e:if l1!=a{e=a
goto d
}
goto f
h:if b!=0{f=b
goto g
}
goto b
goto b
}
func Fn13598(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
*_i64(a,uint32(l0))=34359738369
*_i32(a,uint32(l0)+16)=l1
b=0
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+24)=b
c= *_i32(a,uint32(l1)+280)
*_i32(a,uint32(l0)+20)=c
Fn13595(m,l0)
a=m.M
d=m.ExcPending
if d!=0{return
}
e=int32(*_u8(a,uint32(l1)+19))
if e&64!=0{f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+24)
*_i64(a,uint32(l0+g<<4+40))=0
}else{}
return
}
func Fn13611(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,c,b,i,j,d,k int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if h&4!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[95]))
if c==0{goto a
}
b=c
c:i= *_i32(a,uint32(b)+8)
m.T0[i].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
d= *_i32(a,uint32(b))
if d!=0{b=d
goto c
}
a:k=m.G0
m.G0=k+32
return
b:base.Wasm_trap_unreachable()
for{}
d:return
}
func Fn13612(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,c,b,i,j,d,k int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if h&4!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[96]))
if c==0{goto a
}
b=c
c:i= *_i32(a,uint32(b)+8)
m.T0[i].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
d= *_i32(a,uint32(b))
if d!=0{b=d
goto c
}
a:k=m.G0
m.G0=k+32
return
b:base.Wasm_trap_unreachable()
for{}
d:return
}
func Fn13624(m*base.Module,l0 int32){a:=m.M
var b,f,c,d,g,e,h int32
b= *_i32(a,uint32(l0)+72)
if b==0{goto a
}
if b&1!=0{goto b
}
d=b
c:Fn13315(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
e= *_i32(a,uint32(l0)+72)
if e&1!=0{goto e
}
*_i32(a,uint32(l0)+72)=0
a:return
b:f= *(*int32)(unsafe.Add(a,_consts[5]))
c= *_i32(a,uint32(f+b))
if c==0{goto a
}
d=c
goto c
d:return
e:h= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(h+e))=0
return
}
func Fn13723(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,g,d,h,e,i,j,f int32
if uint32(l0)<uint32(l1){goto b
}
c:return
b:b=l2+l0<<4
c=l1-l0
d:g=int32(*_u8(a,uint32(b+9)))
if g==0{goto a
}
d= *_i32(a,uint32(b))
h= *_i32(a,uint32(d))
e=h-1
*_i32(a,uint32(d))=e
if e!=0{goto a
}
i= *_i32(a,uint32(b))
Fn13802(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
a:f=c-1
if f!=0{b=b+16
c=f
goto d
}
goto c
e:return
}
func Fn13759(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,f,b,g,h,i,d,j,e,k int32
c=0
if l1==c{goto a
}
f= *_i32(a,uint32(l0)+4)
if f<=0{goto a
}
b=c
c:g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(l0))
m.T0[l1].(func(*base.Module,int32))(m,g+h*b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
d=b+1
j= *_i32(a,uint32(l0)+4)
if d<j{b=d
goto c
}
a:e= *_i32(a,uint32(l0)+12)
if e!=0{goto d
}
e: *_i64(a,uint32(l0)+4)=0
return
b:return
d:Fn11415(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(l0)+12)=0
goto e
}
func Fn13767(m*base.Module,l0 int32)int32{a:=m.M
var e,j,f,b,g,k,l,n,h,c,i,o,p,q,r,d int32
e=0
j=m.G0
f=144
b=j-f
m.G0=b
base.MemoryFill(m,b,e,f)
g= -1
if l0==e{d=g
goto a
}
k= *_i32(a,uint32(l0)+68)
if k<0{goto c
}
n=Fn37920(m,l0)
a=m.M
h= *_i32(a,uint32(l0)+56)
if n==0{c=h
goto b
}
Fn37921(m,l0)
a=m.M
c=h
b:if c<0{goto d
}
i=c
e:o=Fn14066(m,i,b)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
if o!=0{d=g
goto a
}
q= *_i32(a,uint32(b)+24)
if q&61440!=32768{d=0
goto a
}
r= *_i32(a,uint32(b)+48)
d=r
a:m.G0=b+144
return d
c:l= *_i32(a,uint32(l0)+56)
c=l
goto b
d: *(*int32)(unsafe.Add(a,_consts[83]))=8
i= -1
goto e
f:return 0
}
func Fn13809(m*base.Module){a:=m.M
var e,b,c,f,g,d,h int32
e= *(*int32)(unsafe.Add(a,_consts[97]))
if e!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[99]))=b
c=Fn11462(m,b+1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[97]))=c
g= *(*int32)(unsafe.Add(a,_consts[98]))
d=g+1
if d==0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[100]))
base.MemoryCopy(m,c,h,d)
a:return
b:return
}
func Fn13811(m*base.Module){a:=m.M
var b,d,e,c,f,g int32
b=0
for{d=b<<2
e= *_i32(a,uint32(d)+uint32(_consts[101]))
if e!=0{c=e
for{f= *_i32(a,uint32(c)+16)
Fn38023(m,c)
a=m.M
if f!=0{c=f
continue
}
break
break
}
}else{}
*_i32(a,uint32(d)+uint32(_consts[101]))=0
g=b+1
if g!=1024{b=g
continue
}
break
break
}
*(*int64)(unsafe.Add(a,_consts[102]))=0
return
}
func Fn13832(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,t,i,j,u,b,k,l,v,w,n,x,o,y,p int32
var q,c,z,r,e,f,s,A int32
var d,B,C int64
g=int32(*_u8(a,uint32(l1)+8))
if g==10{goto e
}
i=l1
j=g
f:if j&255!=8{goto g
}
b=l0-56
k= *_i32(a,uint32(i))
d=base.I64_extend_i32_u(int32(uint32(k)>>3))
l=0
v=int32(*_u8(a,uint32(b)+8))
if v&4!=0{goto h
}
o= *_i32(a,uint32(b)+16)
y= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o+(y|base.I32_wrap_i64(d))<<2))
if p== -1{e=l
goto a
}
q=p
i:c=q+o
C= *_i64(a,uint32(c)+16)
if C!=d{goto b
}
z= *_i32(a,uint32(c)+24)
if z!=0{goto b
}
f=c
c:if f!=0{goto j
}
d:return
e:h= *_i32(a,uint32(l1))
t=int32(*_u8(a,uint32(h)+16))
i=h+8
j=t
goto f
g:Fn13878(m,8521776,0)
a=m.M
u=m.ExcPending
if u==0{return
}
k:return
a:f=e
goto c
h:B=int64(*_u32(a,uint32(b)+20))
if uint64(d)<uint64(B){goto l
}
m:f=0
goto c
l:w= *_i32(a,uint32(b)+16)
n=w+base.I32_wrap_i64(d)<<4
x=int32(*_u8(a,uint32(n)+8))
if x!=0{e=n
goto a
}
goto m
n:e=l
goto a
b:r= *_i32(a,uint32(c)+12)
if r!= -1{q=r
goto i
}
goto n
j:s=1
Fn13817(m,k,b|s,s)
a=m.M
A=m.ExcPending
if A!=0{goto k
}
goto d
goto d
}
func Fn13874(m*base.Module){a:=m.M
var g,d,h,c,e,b,i,j,k,l,n,f int32
g=0
*(*uint8)(unsafe.Add(a,_consts[103]))=uint8(g)
d= *(*int32)(unsafe.Add(a,_consts[104]))
if d!=0{goto a
}
b:return
a:h= *(*int32)(unsafe.Add(a,_consts[105]))
c=h
e=d
c:b= *_i32(a,uint32(c))
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(b)+4)
l= *_i32(a,uint32(b)+12)
Fn13865(m,i,j,k,l)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
f=e-1
if f!=0{c=c+4
e=f
goto c
}
goto b
d:return
}
func Fn13899(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,f,g,h int32
_=g
d=m.G0
b=d-16
m.G0=b
c=Fn11413(m,24)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=49
*_u16(a,uint32(c)+20)=uint16(f)
*_i32(a,uint32(c)+16)=1
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=644245094401
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=c
g=Fn13293(m,l0,8550424,14,b)
a=m.M
h=m.ExcPending
if h==0{m.G0=b+16
return
}
a:return
}
func Fn13921(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,d,f,g,h,c,j,i int32
b= *(*int32)(unsafe.Add(a,_consts[106]))
e= *_i32(a,uint32(b)+224)
if e!=0{d= *_i32(a,uint32(b)+60)
f=d+l1
g= *_i32(a,uint32(b)+228)
if uint32(f)<uint32(g){h=f
}else{h=g
}
c=h-d
if c!=0{base.MemoryCopy(m,l0,d+e,c)
}else{}
j= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=c+j
i=c
}else{i=0
}
return i
}
func Fn13927(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g,c,h,i,j int32
_=f
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(b)+12)=0
e= *(*int32)(unsafe.Add(a,_consts[107]))
if e<l0{goto b
}
*_i32(a,uint32(b)+8)=l2
f=Fn13849(m,b+12,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c= *_i32(a,uint32(b)+12)
if c==0{goto b
}
Fn13926(m,l0,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+12)
Fn11415(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:m.G0=b+16
return
a:return
}
func Fn13987(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var h,b,a,e,f,c,i,j,g int32
if l1==0{goto b
}
h= *(*int32)(unsafe.Add(d,_consts[108]))
b=l0
a=l1
c:e=16384
if uint32(e)<=uint32(a){goto d
}
f=a
e:c=Fn37951(m,b,1,f,h)
d=m.M
i=m.ExcPending
if i!=0{goto a
}
if c==0{goto f
}
g=a-c
if g!=0{b=b+c
a=g
goto c
}
return l1
b:return 0
d:f=e
goto e
a:return 0
f:Fn10920(m)
d=m.M
j=m.ExcPending
if j!=0{goto a
}
return l1-a
}
func Fn13991(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var h,i int64
var e,b,a,f,j,c,g int32
h= *(*int64)(unsafe.Add(d,_consts[109]))
i= *(*int64)(unsafe.Add(d,_consts[110]))
e=base.I32_wrap_i64(h-i)
if uint32(l1)<uint32(e){goto a
}
b=e
b:if b==0{goto c
}
a=0
d:f=Fn14034(m,0,l0+a,b-a)
d=m.M
j=m.ExcPending
if j!=0{goto e
}
if 0<f{goto f
}
g=a
g:return g
a:b=l1
goto b
c:return 0
e:return 0
f:c=a+f
if uint32(c)<uint32(b){a=c
goto d
}
g=c
goto g
}
func Fn14037(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,g,h,i,o,d,b,p,q,j,r,e,s,t,u,c int32
var f,k,v,l int32
if l0<0{goto d
}
n= *(*int32)(unsafe.Add(a,_consts[111]))
if n<=l0{goto e
}
g= *(*int32)(unsafe.Add(a,_consts[112]))
if g==0{goto f
}
h=g+l0*20
i= *_i32(a,uint32(h))
if 0<=i{d=i
goto b
}
o=int32(*_u8(a,uint32(h)+8))
if o!=1{d=l0
goto b
}
*(*int32)(unsafe.Add(a,_consts[83]))=8
d= -1
b:b=d
a:if b<0{goto g
}
p= *(*int32)(unsafe.Add(a,_consts[113]))
if p<=b{goto c
}
q= *(*int32)(unsafe.Add(a,_consts[114]))
j=q+b*12
r=int32(*_u8(a,uint32(j)))
if r!=1{goto c
}
e=0
s=Fn14036(m,j,b,l1,l2,e,e,e)
a=m.M
t=m.ExcPending
if t!=0{goto h
}
return s
d:b=l0
goto a
e:b=l0
goto a
f:b=l0
goto a
g:return-1
c:u=m.G0
c=u-16
m.G0=c
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
f=Fn37750(m,b,c+8,1,c+4)
a=m.M
if f!=0{goto i
}
v= *_i32(a,uint32(c)+4)
l=v
j:m.G0=c+16
return l
h:return 0
i:if f==76{goto k
}
k=f
l: *(*int32)(unsafe.Add(a,_consts[83]))=k
l= -1
goto j
k:k=8
goto l
}
func Fn14136(m*base.Module,l0 int32){b:=m.M
var c,a,d,g,h,e,f int32
c=28151224
b:a= *(*int32)(unsafe.Add(b,uint32(c)))
if a+16!=l0{goto c
}
d=0
d:if d!=0{c=a
goto b
}
if a==0{goto e
}
g= *(*int32)(unsafe.Add(b,uint32(a)))
*(*int32)(unsafe.Add(b,uint32(c)))=g
h= *(*int32)(unsafe.Add(b,uint32(a)+4))
e=m.Gophper.Shm_detach(m,h)
b=m.M
Fn38023(m,a)
b=m.M
if e!=0{f=e
goto a
}
return
c:d=a
goto d
a: *(*int32)(unsafe.Add(b,_consts[83]))=f
return
e:f=28
goto a
}
func Fn14143(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var h,d,a,e,i,j,b,f,k,l,g int32
_,_=i,k
h=m.G0
d=128
a=h-d
m.G0=a
base.MemoryFill(m,a,int32(0),d)
e=0
i=Fn14127(m,e,a,e)
c=m.M
j=m.ExcPending
if j!=0{goto a
}
b=m.Gophper.Sem_op(m,l0,l1,l2)
c=m.M
if b!=0{goto c
}
g=b
d:m.G0=a+128
return g
a:return 0
c:if b==27{goto e
}
b: *(*int32)(unsafe.Add(c,_consts[83]))=b
g= -1
goto d
e:base.MemoryFill(m,a,int32(0),int32(128))
f=0
k=Fn14127(m,f,a,f)
c=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn14178(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var c,b,d,e,g,f,h,i,j int32
var k int64
c= *_i32(a,uint32(l1))
if c==0{goto d
}
k=base.I64_div_u_s(l2,int64(28))
if 18446744073632855772<uint64(base.I64_extend_i32_s(c)+k-76695842){goto e
}
f:Fn14151(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:return
d:b=0
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+8)=b
d= *_i32(a,uint32(l0)+4)
if d<=b{goto c
}
e=d<<2
if e==0{goto c
}
g= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,g,int32(0),e)
c:goto b
g:Fn14149(m,9722699)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:f=Fn31619(m,l1,base.I32_wrap_i64(l2),l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if f==0{goto b
}
if f== -2{goto g
}
goto f
a:return
}
func Fn14217(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,D,E,F,t,n,u,o,e,f,p,G,H,v,w int32
var x,i,j,I,J,K,y,q,z,r,g,h,s,L,N,A int32
var B,C,k,l,O,P,Q,R,S,d int32
c=0
b=Fn37854(m,l0,c)
a=m.M
if b==c{d=c
goto a
}
D=int32(*_u8(a,uint32(b)))
if D==67{goto f
}
g:F=Fn37990(m,b,9174115)
a=m.M
if F==0{d=c
goto a
}
t=9370347
n=0
u=int32(*_u8(a,uint32(b)))
if u==n{i=t
j=n
goto b
}
o=b+1
e=t
f=u
h:p=int32(*_u8(a,uint32(e)))
if p==0{goto i
}
if f==p{goto d
}
G=Fn37838(m,f)
a=m.M
H=Fn37838(m,p)
a=m.M
if G==H{goto d
}
i=e
j=f
b:I=Fn37838(m,j)
a=m.M
J=int32(*_u8(a,uint32(i)))
K=Fn37838(m,J)
a=m.M
if I-K==0{d=c
goto a
}
y=9367171
q=0
z=int32(*_u8(a,uint32(b)))
if z==q{k=y
l=q
goto c
}
r=b+1
g=y
h=z
j:s=int32(*_u8(a,uint32(g)))
if s==0{goto k
}
if h==s{goto e
}
L=Fn37838(m,h)
a=m.M
N=Fn37838(m,s)
a=m.M
if L==N{goto e
}
k=g
l=h
c:O=Fn37838(m,l)
a=m.M
P=int32(*_u8(a,uint32(k)))
Q=Fn37838(m,P)
a=m.M
if O-Q==0{d=c
goto a
}
R=Fn14213(m,b,l1)
a=m.M
S=m.ExcPending
if S!=0{goto l
}
d=R
a:return d
f:E=int32(*_u8(a,uint32(b)+1))
if E==0{d=c
goto a
}
goto g
m:i=w
j=n
goto b
i:i=e
j=f
goto b
d:v=1
w=e+v
x=int32(*_u8(a,uint32(o)))
if x!=0{o=o+v
e=w
f=x
goto h
}
goto m
n:k=B
l=q
goto c
k:k=g
l=h
goto c
e:A=1
B=g+A
C=int32(*_u8(a,uint32(r)))
if C!=0{r=r+A
g=B
h=C
goto j
}
goto n
l:return 0
}
func Fn14280(m*base.Module){a:=m.M
var b,c,e,f,g,h,i,d,j,k,l,n int32
_,_,_,_=f,h,j,l
b= *(*int32)(unsafe.Add(a,_consts[108]))
c= *(*int32)(unsafe.Add(a,_consts[115]))
if c!=0{goto b
}
c:h=Fn37926(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[13]))
j=Fn37942(m,7,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn37926(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
b:e= *(*int32)(unsafe.Add(a,_consts[116]))
f=Fn37951(m,e,1,c,b)
a=m.M
g=m.ExcPending
if g==0{*(*int32)(unsafe.Add(a,_consts[115]))=0
goto c
}
a:return
}
func Fn14316(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,c,j,d,k,l,f,n,g,h,i,o int32
_=k
b= *_i32(a,uint32(l0))
if b==0{goto a
}
e= *_i32(a,uint32(b)+16)
c=e+4
j= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(j){g=b
h=c
i=e
goto b
}
d=c
c:k=Fn13743(m,l0,d,0)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
f= *_i32(a,uint32(l0))
n= *_i32(a,uint32(f)+16)
g=f
h=d
i=n
b: *_i32(a,uint32(g+i)+20)=l1
o= *_i32(a,uint32(l0))
*_i32(a,uint32(o)+16)=h
return
a:d=4
goto c
d:return
}
func Fn14317(m*base.Module,l0 int32,l1 int64){a:=m.M
var b,e,c,j,d,k,l,f,n,g,h,i,o int32
_=k
b= *_i32(a,uint32(l0))
if b==0{goto a
}
e= *_i32(a,uint32(b)+16)
c=e+8
j= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(j){g=b
h=c
i=e
goto b
}
d=c
c:k=Fn13743(m,l0,d,0)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
f= *_i32(a,uint32(l0))
n= *_i32(a,uint32(f)+16)
g=f
h=d
i=n
b: *_i64(a,uint32(g+i)+20)=l1
o= *_i32(a,uint32(l0))
*_i32(a,uint32(o)+16)=h
return
a:d=8
goto c
d:return
}
func Fn14428(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h,i,j,k int32
_=i
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
b=f-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[117]))
if c!=0{goto c
}
*_i32(a,uint32(b))=l1
h= *(*int32)(unsafe.Add(a,_consts[13]))
i=Fn37939(m,h,9740230,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn37793(m,2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:base.Wasm_trap_unreachable()
for{}
c:m.T0[c].(func(*base.Module,int32))(m,l1)
a=m.M
g=m.ExcPending
if g==0{m.G0=b+16
return
}
a:return
}
func Fn14434(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,i,j,k,l,c,d,n int32
var e int64
f=m.G0
g=m.G4
if f-g<65536{base.Wasm_trap_unreachable()
for{}
}else{h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+8)
m.T0[k].(func(*base.Module,int32,int32))(m,b,i)
a=m.M
l=m.ExcPending
if l!=0{return
}
e=0
*_i64(a,uint32(l0)+4)=e
*_i64(a,uint32(l0)+12)=e
c= *_i32(a,uint32(l0))
if c!=0{d=c
}else{d=27832196
}
*_i32(a,uint32(l0))=d
n=m.G0
m.G0=n+32
return
}
}
func Fn14444(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,s,f,d,t,g,l,n,o,h,c,u,i,j,e,v int32
var k,p,q,w,x,r int32
b=int32(*_i8(a,uint32(l0)))
if 127<uint32(b){f=b
goto a
}
s= *_i32(a,uint32(b<<2)+uint32(_consts[118]))
if s&64==0{f=b
goto a
}
f=b+32
a:d=int32(*_i8(a,uint32(l1)))
if 127<uint32(d){g=d
goto b
}
t= *_i32(a,uint32(d<<2)+uint32(_consts[118]))
if t&64==0{g=d
goto b
}
g=d+32
b:if f==g{goto e
}
p=l0
q=l1
f:w=int32(*_i8(a,uint32(p)))
x=int32(*_i8(a,uint32(q)))
if x<w{goto g
}
r= -1
h:return r
e:l=l0
n=l1
o=b
i:if o&255==0{goto j
}
h=l+1
c=int32(*_i8(a,uint32(h)))
if 127<uint32(c){i=c
goto c
}
u= *_i32(a,uint32(c<<2)+uint32(_consts[118]))
if u&64==0{i=c
goto c
}
i=c+32
c:j=n+1
e=int32(*_i8(a,uint32(j)))
if 127<uint32(e){k=e
goto d
}
v= *_i32(a,uint32(e<<2)+uint32(_consts[118]))
if v&64==0{k=e
goto d
}
k=e+32
d:if i==k{l=h
n=j
o=c
goto i
}
p=h
q=j
goto f
j:return 0
g:r=1
goto h
}
func Fn14475(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,i,j,d,g,k,h,e int32
b=0
f= *_i32(a,uint32(l0)+68)
c= *_i32(a,uint32(f)+112)
if c-1<b{e=b
goto a
}
i= *_i32(a,uint32(f)+104)
j= *_i32(a,uint32(l1)+28)
d=i+c<<4-12
g=c
b:k= *_i32(a,uint32(d))
if j!=k{goto c
}
e=1
a:return e
c:h=g-1
if 0<h{d=d-16
g=h
goto b
}
e=b
goto a
}
func Fn14539(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,d,k,e,b,f,l,g,c,n,o,p,q int32
_=o
h= *_i32(a,uint32(l0)+120)
if h!=0{goto c
}
d:return
c:i= *_i32(a,uint32(l0)+264)
if i!=0{goto e
}
Fn14676(m,l0,l1,8430844)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto d
e:j= *_i32(a,uint32(l1)+32)
d=Fn14674(m,l0,j,8430844)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e= *_i32(a,uint32(l1)+20)
if e!=0{goto f
}
g:c=0
h:if c!=0{goto i
}
o=Fn14630(m,l0,l1,8549002,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:return
a:return
f:b=e
j:f= *_i32(a,uint32(b)+4)
if f==0{goto k
}
l= *_i32(a,uint32(f))
if l==26{c=b
goto h
}
k:g= *_i32(a,uint32(b))
if g!=0{b=g
goto j
}
goto g
i:Fn14637(m,l0,c,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn14697(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,e,d,l,n,o,c,p,f,g,q,r int32
h=m.G0
i=m.G4
if h-i<65536{goto a
}
j=m.G0
m.G0=j-32
if l1!=0{goto b
}
c:r=m.G0
m.G0=r+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b=l1
d:k= *_i32(a,uint32(b)+44)
if k==8{goto e
}
f:e= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(b)+12)
if d!=0{goto g
}
h:if e!=0{b=e
goto d
}
goto c
e: *_i32(a,uint32(b)+44)=4
goto f
g:l=m.G0
n=m.G4
if l-n<65536{goto i
}
o=m.G0
m.G0=o-32
if d!=0{goto j
}
k:q=m.G0
m.G0=q+32
goto h
i:base.Wasm_trap_unreachable()
for{}
j:c=d
l:p= *_i32(a,uint32(c)+44)
if p==8{goto m
}
n:f= *_i32(a,uint32(c)+8)
g= *_i32(a,uint32(c)+12)
if g!=0{goto o
}
p:if f!=0{c=f
goto l
}
goto k
m: *_i32(a,uint32(c)+44)=4
goto n
o:Fn14697(m,l0,g)
a=m.M
goto p
}
func Fn14721(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,b,i,j,k,l,c,n,o,p,q,d,r int32
var s,t int32
e= *_i32(a,uint32(l1)+8)
Fn14716(m,l0,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l1)+12)
Fn14716(m,l0,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b= *_i32(a,uint32(l0)+uint32(_consts[119]))
i= *_i32(a,uint32(l1)+20)
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+8)
m.T0[k].(func(*base.Module,int32,int32))(m,b,i)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c= *_i32(a,uint32(l0)+uint32(_consts[119]))
n= *_i32(a,uint32(l1)+24)
o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+8)
m.T0[p].(func(*base.Module,int32,int32))(m,c,n)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d= *_i32(a,uint32(l0)+uint32(_consts[119]))
r= *_i32(a,uint32(d))
s= *_i32(a,uint32(r)+8)
m.T0[s].(func(*base.Module,int32,int32))(m,d,l1)
a=m.M
t=m.ExcPending
if t==0{return
}
a:return
}
func Fn14806(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var l,e,bh,b,c,L,bi,dg,N,bj,bk,bl,bm,q,O,P int32
var z,dh,Q,R,bn,di,S,bo,bp,bq,br,bs,T,U,V,W int32
var X,bt,bu,Y,A,dj,bv,Z,dk,aa,bw,bx,by,bz,ab,bA int32
var dl,bB,bC,dm,ac,bD,ad,bE,bF,bG,ae,bH,bI,bJ,bK,dn int32
var af,bL,bM,r,ag,ah,B,do,ai,aj,bN,dp,ak,bO,bP,bQ int32
var al,am,an,ao,ap,bR,bS,aq,C,dq,D,ar,dr,as,bT,bU int32
var bV,bW,bX,bY,bZ,b0,at,ds,b1,dt,au,b2,av,b3,b4,b5 int32
var b6,b7,b8,b9,du,aw,ca,cb,s,ax,ay,E,dv,az,aA,cc int32
var dw,aB,cd,ce,cf,aC,aD,aE,aF,aG,cg,ch,aH,F,dx,G int32
var aI,dy,aJ,ci,cj,ck,cl,cm,cn,co,aK,dz,cp,dA,aL,cq int32
var aM,cr,cs,ct,cu,cv,cw,t,cx,aN,cy,cz,cA,cB,u,dB int32
var aO,dC,aP,aQ,cC,aR,cD,cE,cF,cG,cH,dD,aS,aT,aU,cI int32
var v,aV,aW,H,dE,cJ,dF,I,aX,dG,aY,cK,cL,dH,aZ,cM int32
var cN,cO,a0,a1,a2,a3,a4,cP,cQ,J,n,dI,h,a5,dJ,a6 int32
var a7,dK,a8,cR,cS,cT,cU,cV,cW,dL,cX,dM,a9,dN,ba,cY int32
var bb,cZ,c0,c1,c2,c3,bc,d,f,g,c4,c5,c6,bd,be,o int32
var c7,c8,bf,i,j,c9,da,p,db,dc,w,bg,K,k,x,y int32
var dd,de,df int32
l=l2-l1
if l5==0{goto e
}
o=0
if uint32(l)<17{k=o
goto b
}
if uint32(l4)<12{k=o
goto b
}
c7=6
c8=l1+c7
bf=l-c7
i=int32(uint32(l4+3)>>2)
j=Fn14801(m,c8,bf,l3,i,l6)
a=m.M
if 4294967176<uint32(j){goto f
}
if uint32(j-65536)<4294901761{k=o
goto b
}
*_u16(a,uint32(l1))=uint16(j)
c9=j+c8
da=l3+i
p=Fn14801(m,c9,bf-j,da,i,l6)
a=m.M
if 4294967176<uint32(p){goto g
}
if uint32(p-65536)<4294901761{k=o
goto b
}
*_u16(a,uint32(l1)+2)=uint16(p)
db=p+c9
dc=i+da
w=Fn14801(m,db,bf-(p+j),dc,i,l6)
a=m.M
if 4294967176<uint32(w){goto h
}
if uint32(w-65536)<4294901761{k=o
goto b
}
*_u16(a,uint32(l1)+4)=uint16(w)
bg=w+db
K=Fn14801(m,bg,l1+l-bg,dc+i,i*-3+l4,l6)
a=m.M
if 4294967176<uint32(K){goto i
}
if uint32(K-65536)<4294901761{k=o
goto b
}
k=K+bg-l1
b:x=k
c:y=x
j:if uint32(y)<=4294967176{goto k
}
df=y
l:return df
e:e=0
if uint32(l)<8{be=e
goto d
}
bh=4
b=l6+bh
c=l1+l-bh
L=int32(*_u8(a,uint32(l6)))
if base.B2i32(uint32(int32(uint32(L*l4)>>3)+8)<=uint32(l))&base.B2i32(uint32(L)<12)==0{goto m
}
switch L-8{case 0,1,2:goto n
case 3:goto o
default:}
t=base.I32_rem_s(l4,int32(3))
if t<=0{goto p
}
cx=0
if t!=1{goto q
}
cF=l4
cG=cx
cH=e
r:dD=int32(*_u8(a,uint32(cF+l3-1)))
aS= *_i32(a,uint32(b+dD<<2))
aT=int32(uint32(cG)>>(uint(aS)%32))|aS&-256
aU=aS+cH
s:cI=aU&255
*_i32(a,uint32(l1))=int32(uint32(aT)>>(uint(32-cI)%32))
v=l4-t
aV=aT
aW=aU&7
H=l1+int32(uint32(cI)>>3)
t:dE=base.I32_rem_s(v,int32(6))
if dE!=0{goto u
}
a0=H
a1=v
a2=aV
a3=aW
v:if a1<=0{d=a0
f=a2
g=a3
goto a
}
a4=a0
cP=a2
cQ=a3
J=a1-6
w:n=l3+J
dI=int32(*_u8(a,uint32(n+5)))
h=2
a5= *_i32(a,uint32(b+dI<<(uint(h)%32)))
dJ=int32(*_u8(a,uint32(n+4)))
a6= *_i32(a,uint32(b+dJ<<(uint(h)%32)))
a7=3
dK=int32(*_u8(a,uint32(n+a7)))
a8= *_i32(a,uint32(b+dK<<(uint(h)%32)))
cR=int32(uint32(int32(uint32(int32(uint32(cP)>>(uint(a5)%32))|a5)>>(uint(a6)%32))|a6)>>(uint(a8)%32))|a8
cS=32
cT=a8+(a6+(cQ+a5))
cU=255
cV=cT&cU
*_i32(a,uint32(a4))=int32(uint32(cR)>>(uint(cS-cV)%32))
cW=a4+int32(uint32(cV)>>(uint(a7)%32))
dL=int32(*_u8(a,uint32(n+h)))
cX= *_i32(a,uint32(b+dL<<(uint(h)%32)))
dM=int32(*_u8(a,uint32(n+1)))
a9= *_i32(a,uint32(b+dM<<(uint(h)%32)))
dN=int32(*_u8(a,uint32(n)))
ba= *_i32(a,uint32(b+dN<<(uint(h)%32)))
cY=ba+(a9+cX)
bb=int32(uint32(int32(uint32(cX)>>(uint(a9)%32))|a9)>>(uint(ba)%32))|int32(uint32(cR)>>(uint(cY)%32))|ba
cZ=7
c0=cY+cT&cZ
c1=c0&cU
*_i32(a,uint32(cW))=int32(uint32(bb)>>(uint(cS-c1)%32))
c2=c0&cZ
c3=cW+int32(uint32(c1)>>(uint(a7)%32))
bc=6
if uint32(bc)<uint32(J+bc){a4=c3
cP=bb
cQ=c2
J=J-bc
goto w
}
d=c3
f=bb
g=c2
a:c4=g-2147483647
c5=c4&15
*_i32(a,uint32(d))=int32(uint32(int32(uint32(f)>>1)|-2147483648)>>(uint(32-c5)%32))
c6=d+int32(uint32(c5)>>3)
if uint32(c)<uint32(c6){goto x
}
bd=c6
y:if uint32(c)<=uint32(bd){be=e
goto d
}
be=base.B2i32(c4&7!=0)-l1+bd
d:y=be
goto j
m:if l4&-2147483647!=1{goto z
}
bi=l4-1
dg=int32(*_u8(a,uint32(l3+bi)))
N= *_i32(a,uint32(b+dg<<2))
bj=N& -256
bk=N&255
*_i32(a,uint32(l1))=int32(uint32(bj)>>(uint(32-bk)%32))
bl=l1+int32(uint32(bk)>>3)
if uint32(c)<uint32(bl){goto A
}
bm=bl
B:q=bi
O=bj
P=N&7
z=bm
C:if q&3!=0{goto D
}
T=z
U=q
V=O
W=P
E:if U<=0{d=T
f=V
g=W
goto a
}
X=T
bt=V
bu=W
Y=U+4
F:A=l3+Y
dj=int32(*_u8(a,uint32(A-5)))
bv=2
Z= *_i32(a,uint32(b+dj<<(uint(bv)%32)))
dk=int32(*_u8(a,uint32(A-6)))
aa= *_i32(a,uint32(b+dk<<(uint(bv)%32)))
bw=int32(uint32(int32(uint32(bt)>>(uint(Z)%32))|Z)>>(uint(aa)%32))|aa&-256
bx=aa+(bu+Z)
by=bx&255
*_i32(a,uint32(X))=int32(uint32(bw)>>(uint(32-by)%32))
bz=X+int32(uint32(by)>>3)
if uint32(c)<uint32(bz){goto G
}
ab=bz
H:bA=7
dl=int32(*_u8(a,uint32(A-bA)))
bB=2
bC= *_i32(a,uint32(b+dl<<(uint(bB)%32)))
dm=int32(*_u8(a,uint32(A-8)))
ac= *_i32(a,uint32(b+dm<<(uint(bB)%32)))
bD=ac+bC
ad=int32(uint32(bC)>>(uint(ac)%32))|ac&-256|int32(uint32(bw)>>(uint(bD)%32))
bE=bD+bx&bA
bF=bE&255
*_i32(a,uint32(ab))=int32(uint32(ad)>>(uint(32-bF)%32))
bG=ab+int32(uint32(bF)>>3)
if uint32(c)<uint32(bG){goto I
}
ae=bG
J:bH=bE&7
bI=4
bJ=Y-bI
if uint32(bI)<uint32(bJ){X=ae
bt=ad
bu=bH
Y=bJ
goto F
}
d=ae
f=ad
g=bH
goto a
z:q=l4
O=0
P=e
z=l1
goto C
A:bm=c
goto B
D:dh=int32(*_u8(a,uint32(l3+q-1)))
Q=2
R= *_i32(a,uint32(b+dh<<(uint(Q)%32)))
bn=q-Q
di=int32(*_u8(a,uint32(l3+bn)))
S= *_i32(a,uint32(b+di<<(uint(Q)%32)))
bo=int32(uint32(int32(uint32(O)>>(uint(R)%32))|R)>>(uint(S)%32))|S&-256
bp=S+(P+R)
bq=bp&255
*_i32(a,uint32(z))=int32(uint32(bo)>>(uint(32-bq)%32))
br=z+int32(uint32(bq)>>3)
if uint32(c)<uint32(br){goto K
}
bs=br
L:T=bs
U=bn
V=bo
W=bp&7
goto E
K:bs=c
goto L
G:ab=c
goto H
I:ae=c
goto J
n:if l4&-2147483647!=1{goto M
}
b9=l4-1
du=int32(*_u8(a,uint32(l3+b9)))
aw= *_i32(a,uint32(b+du<<2))
ca=aw& -256
cb=aw&255
*_i32(a,uint32(l1))=int32(uint32(ca)>>(uint(32-cb)%32))
s=b9
ax=ca
ay=aw&7
E=l1+int32(uint32(cb)>>3)
N:if s&3!=0{goto O
}
aC=E
aD=s
aE=ax
aF=ay
P:if aD<=0{d=aC
f=aE
g=aF
goto a
}
aG=aC
cg=aE
ch=aF
aH=aD+4
Q:F=l3+aH
dx=int32(*_u8(a,uint32(F-5)))
G=2
aI= *_i32(a,uint32(b+dx<<(uint(G)%32)))
dy=int32(*_u8(a,uint32(F-6)))
aJ= *_i32(a,uint32(b+dy<<(uint(G)%32)))
ci=int32(uint32(int32(uint32(cg)>>(uint(aI)%32))|aI)>>(uint(aJ)%32))|aJ
cj=32
ck=aJ+(ch+aI)
cl=255
cm=ck&cl
*_i32(a,uint32(aG))=int32(uint32(ci)>>(uint(cj-cm)%32))
cn=3
co=aG+int32(uint32(cm)>>(uint(cn)%32))
aK=7
dz=int32(*_u8(a,uint32(F-aK)))
cp= *_i32(a,uint32(b+dz<<(uint(G)%32)))
dA=int32(*_u8(a,uint32(F-8)))
aL= *_i32(a,uint32(b+dA<<(uint(G)%32)))
cq=aL+cp
aM=int32(uint32(cp)>>(uint(aL)%32))|int32(uint32(ci)>>(uint(cq)%32))|aL
cr=cq+ck&aK
cs=cr&cl
*_i32(a,uint32(co))=int32(uint32(aM)>>(uint(cj-cs)%32))
ct=cr&aK
cu=co+int32(uint32(cs)>>(uint(cn)%32))
cv=4
cw=aH-cv
if uint32(cv)<uint32(cw){aG=cu
cg=aM
ch=ct
aH=cw
goto Q
}
d=cu
f=aM
g=ct
goto a
o:if l4&-2147483647!=1{goto R
}
bK=l4-1
dn=int32(*_u8(a,uint32(l3+bK)))
af= *_i32(a,uint32(b+dn<<2))
bL=af& -256
bM=af&255
*_i32(a,uint32(l1))=int32(uint32(bL)>>(uint(32-bM)%32))
r=bK
ag=bL
ah=af&7
B=l1+int32(uint32(bM)>>3)
S:if r&3!=0{goto T
}
al=B
am=r
an=ag
ao=ah
U:if am<=0{d=al
f=an
g=ao
goto a
}
ap=al
bR=an
bS=ao
aq=am+4
V:C=l3+aq
dq=int32(*_u8(a,uint32(C-5)))
D=2
ar= *_i32(a,uint32(b+dq<<(uint(D)%32)))
dr=int32(*_u8(a,uint32(C-6)))
as= *_i32(a,uint32(b+dr<<(uint(D)%32)))
bT= -256
bU=int32(uint32(int32(uint32(bR)>>(uint(ar)%32))|ar)>>(uint(as)%32))|as&bT
bV=32
bW=as+(bS+ar)
bX=255
bY=bW&bX
*_i32(a,uint32(ap))=int32(uint32(bU)>>(uint(bV-bY)%32))
bZ=3
b0=ap+int32(uint32(bY)>>(uint(bZ)%32))
at=7
ds=int32(*_u8(a,uint32(C-at)))
b1= *_i32(a,uint32(b+ds<<(uint(D)%32)))
dt=int32(*_u8(a,uint32(C-8)))
au= *_i32(a,uint32(b+dt<<(uint(D)%32)))
b2=au+b1
av=int32(uint32(b1)>>(uint(au)%32))|au&bT|int32(uint32(bU)>>(uint(b2)%32))
b3=b2+bW&at
b4=b3&bX
*_i32(a,uint32(b0))=int32(uint32(av)>>(uint(bV-b4)%32))
b5=b3&at
b6=b0+int32(uint32(b4)>>(uint(bZ)%32))
b7=4
b8=aq-b7
if uint32(b7)<uint32(b8){ap=b6
bR=av
bS=b5
aq=b8
goto V
}
d=b6
f=av
g=b5
goto a
R:r=l4
ag=0
ah=e
B=l1
goto S
T:do=int32(*_u8(a,uint32(l3+r-1)))
ai=2
aj= *_i32(a,uint32(b+do<<(uint(ai)%32)))
bN=r-ai
dp=int32(*_u8(a,uint32(l3+bN)))
ak= *_i32(a,uint32(b+dp<<(uint(ai)%32)))
bO=int32(uint32(int32(uint32(ag)>>(uint(aj)%32))|aj)>>(uint(ak)%32))|ak&-256
bP=ak+(ah+aj)
bQ=bP&255
*_i32(a,uint32(B))=int32(uint32(bO)>>(uint(32-bQ)%32))
al=B+int32(uint32(bQ)>>3)
am=bN
an=bO
ao=bP&7
goto U
M:s=l4
ax=0
ay=e
E=l1
goto N
O:dv=int32(*_u8(a,uint32(l3+s-1)))
az=2
aA= *_i32(a,uint32(b+dv<<(uint(az)%32)))
cc=s-az
dw=int32(*_u8(a,uint32(l3+cc)))
aB= *_i32(a,uint32(b+dw<<(uint(az)%32)))
cd=int32(uint32(int32(uint32(ax)>>(uint(aA)%32))|aA)>>(uint(aB)%32))|aB
ce=aB+(ay+aA)
cf=ce&255
*_i32(a,uint32(E))=int32(uint32(cd)>>(uint(32-cf)%32))
aC=E+int32(uint32(cf)>>3)
aD=cc
aE=cd
aF=ce&7
goto P
p:v=l4
aV=0
aW=e
H=l1
goto t
q:aN=l4
cy=cx
cz=e
cA=t&2147483646
W:cB=aN+l3
u=2
dB=int32(*_u8(a,uint32(cB-u)))
aO= *_i32(a,uint32(b+dB<<(uint(u)%32)))
dC=int32(*_u8(a,uint32(cB-1)))
aP= *_i32(a,uint32(b+dC<<(uint(u)%32)))
aQ=aO+(aP+cz)
cC= -256
aR=aO&cC|int32(uint32(aP&cC|int32(uint32(cy)>>(uint(aP)%32)))>>(uint(aO)%32))
cD=aN-u
cE=cA-u
if cE!=0{aN=cD
cy=aR
cz=aQ
cA=cE
goto W
}
if t&1==0{aT=aR
aU=aQ
goto s
}
cF=cD
cG=aR
cH=aQ
goto r
u:cJ=l3+v
dF=int32(*_u8(a,uint32(cJ-1)))
I=2
aX= *_i32(a,uint32(b+dF<<(uint(I)%32)))
dG=int32(*_u8(a,uint32(cJ-I)))
aY= *_i32(a,uint32(b+dG<<(uint(I)%32)))
cK=3
cL=v-cK
dH=int32(*_u8(a,uint32(l3+cL)))
aZ= *_i32(a,uint32(b+dH<<(uint(I)%32)))
cM=int32(uint32(int32(uint32(int32(uint32(aV)>>(uint(aX)%32))|aX)>>(uint(aY)%32))|aY)>>(uint(aZ)%32))|aZ
cN=aZ+(aY+(aW+aX))
cO=cN&255
*_i32(a,uint32(H))=int32(uint32(cM)>>(uint(32-cO)%32))
a0=H+int32(uint32(cO)>>(uint(cK)%32))
a1=cL
a2=cM
a3=cN&7
goto v
x:bd=c
goto y
f:x=j
goto c
g:x=p
goto c
h:x=w
goto c
i:x=K
goto c
k:if y==0{goto X
}
dd=l1+y-l0
if uint32(dd)<uint32(l4-1){goto Y
}
de=0
Z:df=de
goto l
X:return 0
Y:de=dd
goto Z
}
func Fn15033(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,f,g,d,h,i,j,k,c int32
b=0
if l0==b{c=b
goto a
}
e= *_i32(a,uint32(l0)+16)
if e!=31153{c=b
goto a
}
f= *_i32(a,uint32(l0)+104)
if f!=0{goto c
}
d:d=0
Fn15027(m,l0,d,d)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if l2<0{goto e
}
j=Fn15034(m,l0,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
c=j
a:return c
c:g= *_i32(a,uint32(l0)+56)
if g==0{c=b
goto a
}
goto d
b:return 0
e:Fn15027(m,l0,-3,8481895)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
return 0
}
func Fn15056(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,f,g,h,i int32
_,_=e,g
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(b)+4)=9364353
*_i32(a,uint32(b))=l0
c= *(*int32)(unsafe.Add(a,_consts[13]))
e=Fn37939(m,c,9841369,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if l0==1007{goto c
}
b:Fn37793(m,3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
c:g=Fn37951(m,9839298,1056,1,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn15072(m*base.Module,l0 int32)int32{a:=m.M
var b,h,d,e,i,j,k,l,n,o,f,c int32
var g int64
b=0
if l0==b{c=b
goto a
}
h=int32(*_u8(a,uint32(l0)+20))
if h&7!=0{c=b
goto a
}
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+4)
if d!=e{goto b
}
f=e
c:g=0
*_i64(a,uint32(l0)+8)=g
*_i64(a,uint32(l0))=g
c=f
a:return c
b:i= *_i32(a,uint32(l0)+8)
j=Fn15577(m,d,i)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
l= *_i32(a,uint32(l0)+4)
n= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[n].(func(*base.Module,int32))(m,l)
a=m.M
o=m.ExcPending
if o==0{f=j
goto c
}
d:return 0
}
func Fn15088(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,h,i,j,k,l,c,d int32
if l0==0{goto c
}
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+12)
if e!=3{c=b
goto a
}
f= *_i32(a,uint32(l0)+16)
if b==f{c=b
goto a
}
g= *_i32(a,uint32(l0)+4)
h=Fn15577(m,b,g)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
j= *_i32(a,uint32(l0)+16)
k= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[k].(func(*base.Module,int32))(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
c=h
a:d=0
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+16)=d
*_i64(a,uint32(l0))=0
return c
c:return 0
b:return 0
}
func Fn15098(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var e,a,f,b,i,g,h,d int32
e= -1
if l1==0{d=e
goto a
}
a=l0
c:if a==0{d=e
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(a)+16))
if f!=0{goto d
}
b:h= *(*int32)(unsafe.Add(c,uint32(a)+20))
if h!=0{a=h
goto c
}
d=0
a:return d
d:b=f
e:if uint32(l1)<uint32(b+20){goto f
}
i= *(*int32)(unsafe.Add(c,uint32(b)+4))
if!(uint32(i)<uint32(l1)){return 1
}
f:g= *(*int32)(unsafe.Add(c,uint32(b)))
if g!=0{b=g
goto e
}
goto b
goto b
}
func Fn15108(m*base.Module)int32{b:=m.M
var d,e,a,f,c int32
_,_=d,e
d=28159904
e=28159900
a= *(*int32)(unsafe.Add(b,_consts[121]))
f= *(*int32)(unsafe.Add(b,_consts[122]))
c=a^f
*(*int32)(unsafe.Add(b,_consts[122]))=base.I32_rotl(c,int32(13))
*(*int32)(unsafe.Add(b,_consts[121]))=c<<9^base.I32_rotl(a,int32(26))^c
return(a*-957401248|int32(uint32(a*-1640531525)>>27))*5
}
func Fn15178(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,at,f,au,D,E,F,G,H,j,I,J,k,K,L,N int32
var O,g,l,P,Q,n,R,S,o,T,U,V,W,X,Y,h int32
var p,Z,aa,q,ab,ac,r,ad,ae,af,ag,ah,i,s,t,ai int32
var aj,ak,u,al,av,v,am,w,an,x,ao,b,ap,aw,ax,ay int32
var az,y,aA,z,aB,aq,d,A,ar,B,C,as,aC,aD,e int32
c=0
at=m.G0
f=at-16
m.G0=f
if l0==c{e=c
goto b
}
if l1==0{e=c
goto b
}
au= *_i32(a,uint32(l0)+4)
if au==0{e=c
goto b
}
D= *_i32(a,uint32(l0)+16)
E=base.I32_rotl(D,int32(15))
F=D^15104
G=int32(*_u8(a,uint32(l1)))
if G==0{goto i
}
H=F
j=0
I=E
J=G
j:k=(H+J)*9
K=base.I32_rotl(k+I,int32(7))*5
L=int32(*_u8(a,uint32(l1+1+j)))
if L!=0{H=k
j=j+1
I=K
J=L
goto j
}
N=k
O=K
k:g=N*9
l=base.I32_rotl(O+g,int32(7))*5
if l2==0{X=g
Y=l
goto l
}
P=int32(*_u8(a,uint32(l2)))
if P==0{goto m
}
Q=g
n=0
R=l
S=P
n:o=(Q+S)*9
T=base.I32_rotl(o+R,int32(7))*5
U=int32(*_u8(a,uint32(l2+1+n)))
if U!=0{Q=o
n=n+1
R=T
S=U
goto n
}
V=o
W=T
o:X=V
Y=W
l:h=X*9
p=base.I32_rotl(Y+h,int32(7))*5
if l3==0{ah=h
i=p
goto p
}
Z=int32(*_u8(a,uint32(l3)))
if Z==0{goto q
}
aa=h
q=0
ab=p
ac=Z
r:r=(aa+ac)*9
ad=base.I32_rotl(r+ab,int32(7))*5
ae=int32(*_u8(a,uint32(l3+1+q)))
if ae!=0{aa=r
q=q+1
ab=ad
ac=ae
goto r
}
af=r
ag=ad
s:ah=af
i=ag
p:s=ah^i+base.I32_rotl(i,int32(14))
t=s^i+base.I32_rotl(s,int32(26))
ai=t^s+base.I32_rotl(t,int32(5))
aj=ai^t+base.I32_rotl(ai,int32(24))
ak=f+12
u=0
al= *_i32(a,uint32(l0))
av= *_i32(a,uint32(l0)+4)
v=av-1
am=v&aj
w=al+am*20
an= *_i32(a,uint32(w))
if an==u{goto t
}
x=0
ao=an
b=w
u:if ao!=aj|-2147483648{goto a
}
ap= *_i32(a,uint32(b)+4)
aw= *_i32(a,uint32(l0)+12)
if aw==0{goto c
}
if l1!=ap{goto c
}
ax= *_i32(a,uint32(b)+8)
if ax!=l2{goto c
}
ay= *_i32(a,uint32(b)+12)
if ay==l3{goto d
}
c:az=Fn37990(m,ap,l1)
a=m.M
if az!=0{goto a
}
y= *_i32(a,uint32(b)+8)
if l2==0{goto e
}
if y==0{goto e
}
aA=Fn37990(m,y,l2)
a=m.M
if aA==0{goto f
}
a:aq=x+(am+1)
if aq&v!=0{goto v
}
d=al
w:A= *_i32(a,uint32(d))
if A==0{B=d
C=u
goto g
}
ar=x+1
if uint32(ar)<=uint32((aq-A)&v){x=ar
ao=A
b=d
goto u
}
B=d
C=u
g: *_i32(a,uint32(ak))=C
as=B
x:aC= *_i32(a,uint32(f)+12)
if aC==0{e=c
goto b
}
aD= *_i32(a,uint32(as)+16)
e=aD
b:m.G0=f+16
return e
i:N=F
O=E
goto k
m:V=g
W=l
goto o
q:af=h
ag=p
goto s
t: *_i32(a,uint32(ak))=0
as=w
goto x
d:B=b
C=1
goto g
f:z= *_i32(a,uint32(b)+12)
if l3==0{goto h
}
if z==0{goto h
}
aB=Fn37990(m,z,l3)
a=m.M
if aB!=0{goto a
}
goto d
e:if l2|y!=0{goto a
}
goto f
h:if l3|z!=0{goto a
}
goto d
v:d=b+20
goto w
}
func Fn15332(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,c,k,l,n,o,p,b,d,e,f,q,g int32
if l0!=0{goto c
}
d:return
c:h= *_i32(a,uint32(l0)+32)
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+104)
if i==0{goto a
}
j= *_i32(a,uint32(l0)+12)
if j==0{goto a
}
c= *_i32(a,uint32(l0)+8)
if c==0{goto a
}
k= *_i32(a,uint32(c)+44)
if k==0{goto a
}
l= *_i32(a,uint32(l0)+52)
n=Fn15528(m,l0+108,c,l)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
p= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=n&p
a: *_i32(a,uint32(l0)+264)= -1
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+56)
if b<=0{goto b
}
d=1
e=b-d
*_i32(a,uint32(l0)+56)=e
f= *_i32(a,uint32(l0)+64)
if b!=d{goto f
}
g=0
g: *_i32(a,uint32(l0)+52)=g
*_i32(a,uint32(f+e<<2))=0
b:goto d
e:return
f:q= *_i32(a,uint32(f+b<<2-8))
g=q
goto g
}
func Fn15356(m*base.Module,l0 int32){a:=m.M
var b,c,d,f,g,e,h,i,j,k int32
if l0!=0{goto c
}
d:return
c:b=l0
e:c= *_i32(a,uint32(b))
d= *_i32(a,uint32(b)+8)
if d!=0{goto f
}
g:e= *_i32(a,uint32(b)+12)
if e!=0{goto h
}
a:j= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if c!=0{b=c
goto e
}
goto d
f:f= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[f].(func(*base.Module,int32))(m,d)
a=m.M
g=m.ExcPending
if g==0{goto g
}
b:return
h:h= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[h].(func(*base.Module,int32))(m,e)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
goto a
}
func Fn15394(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,e,f,d,g,h,i,j,b int32
a=0
if l0==a{b=a
goto a
}
if l1==0{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if e==18{b=a
goto a
}
if l0==l1{b=a
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(l1)+4))
if f==18{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+24))
if d==l1{goto b
}
g= *(*int32)(unsafe.Add(c,uint32(l0)+32))
h= *(*int32)(unsafe.Add(c,uint32(l0)+20))
i=Fn15395(m,g,l1,h,l0,d,0)
c=m.M
j=m.ExcPending
if j!=0{goto c
}
b=i
a:return b
b:return l1
c:return 0
}
func Fn15397(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,e,f,d,g,h,i,j,b int32
a=0
if l0==a{b=a
goto a
}
if l1==0{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if e==18{b=a
goto a
}
if l0==l1{b=a
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(l1)+4))
if f==18{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+28))
if d==l1{goto b
}
g= *(*int32)(unsafe.Add(c,uint32(l0)+32))
h= *(*int32)(unsafe.Add(c,uint32(l0)+20))
i=Fn15395(m,g,l1,h,d,l0,0)
c=m.M
j=m.ExcPending
if j!=0{goto c
}
b=i
a:return b
b:return l1
c:return 0
}
func Fn15479(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
if l0==0{goto a
}
c= *_i32(a,uint32(l0))
b= *_i32(a,uint32(c))
if b==c{goto a
}
d= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(b))
*_i32(a,uint32(d))=e
*_i32(a,uint32(e)+4)=d
f= *_i32(a,uint32(l0)+4)
if f!=0{goto b
}
c:h= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
a:return
b:m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
g=m.ExcPending
if g==0{goto c
}
d:return
}
func Fn15481(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,g,c,b,h,i,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
if l1==0{goto a
}
g= *_i32(a,uint32(l0))
c=g
c:b= *_i32(a,uint32(c))
h= *_i32(a,uint32(l0))
if b==h{goto a
}
i= *_i32(a,uint32(b)+8)
j=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,i,l2)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
if j!=0{c=b
goto c
}
a:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
d:return
}
func Fn15499(m*base.Module,l0 int32){a:=m.M
var b,e,f,c,g,h,d,i,j,k,l int32
if l0!=0{goto c
}
d:return
c:b= *_i32(a,uint32(l0))
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+4)
if c!=0{goto g
}
h:d= *_i32(a,uint32(l0)+8)
if d!=0{goto i
}
b:k= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[k].(func(*base.Module,int32))(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto d
e:e= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[e].(func(*base.Module,int32))(m,b)
a=m.M
f=m.ExcPending
if f==0{goto f
}
a:return
g:g= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[g].(func(*base.Module,int32))(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto h
i:i= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[i].(func(*base.Module,int32))(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn15557(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,k,c,d,f,a,l,n,g,o,h,i,j int32
e=0
if l2<=e{goto a
}
k= *(*int32)(unsafe.Add(b,uint32(l0)))
c=l1
d=l2
f=e
b:a=Fn14037(m,k,c,d)
b=m.M
l=m.ExcPending
if l!=0{goto c
}
if a<0{goto d
}
i=a+f
j=d-a
if 0<j{c=a+c
d=j
f=i
goto b
}
return i
a:return 0
c:return 0
d:n= *(*int32)(unsafe.Add(b,_consts[83]))
g=n-2
if uint32(g)<=73{goto e
}
h=1500
f:return 0-h
e:o=int32(*(*uint16)(unsafe.Add(b,uint32(g<<1)+uint32(_consts[123]))))
h=o
goto f
}
func Fn15584(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,h,i,d,j,e,f,g int32
if l0!=l1{goto a
}
b:g=0
c:return g
a:if l0==0{goto d
}
if l1==0{goto e
}
b=l0
c=l1
f:h=int32(*_u8(a,uint32(b)))
i=int32(*_u8(a,uint32(h)+uint32(_consts[124])))
d=int32(*_u8(a,uint32(c)))
j=int32(*_u8(a,uint32(d)+uint32(_consts[124])))
e=i-j
if e!=0{g=e
goto c
}
f=1
if d!=0{b=b+f
c=c+f
goto f
}
goto b
d:return-1
e:return 1
}
func Fn15678(m*base.Module,l0 int32){a:=m.M
var b,f,g,h,i,c,d,e,j,k int32
_=j
b= *_i32(a,uint32(l0)+12)
if b&512!=0{goto a
}
if b&1024==0{goto b
}
c:g= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l0)+92)
i= *_i32(a,uint32(l0)+16)
c=i+1
d= *_i32(a,uint32(l0)+88)
if c<d{goto d
}
e=d
e:j=Fn15539(m,g,h*e,l0+24)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
a:return
b:f= *(*int32)(unsafe.Add(a,_consts[125]))
if f==0{goto a
}
goto c
d:e=c
goto e
f:return
}
func Fn15729(m*base.Module,l0 int32)int32{a:=m.M
var d,b,c,e,f int32
if l0==0{return-1
}
d= *_i32(a,uint32(l0)+64)
if d==0{return 0
}
b= *_i32(a,uint32(l0)+68)
if b!=0{c= *_i32(a,uint32(l0)+72)
e= *_i32(a,uint32(b)+4)
switch e-2{case 0,16:return c+1
default:return c+2
}
}else{f= *_i32(a,uint32(l0)+72)
return f
}
}
func Fn15777(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,f,g,c,h int32
b=0
if l0==b{c=b
goto a
}
if l1==0{c=b
goto a
}
if l3<0{c=b
goto a
}
if l2!=0{goto d
}
d=Fn15747(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
if d!=0{goto e
}
c:g= *_i32(a,uint32(l0)+28)
c=g
a:return c
d:Fn15753(m,l0,l1,0,l2,l3,-1)
a=m.M
h=m.ExcPending
if h==0{return l2
}
b:return 0
e: *_i32(a,uint32(l0)+28)=d
Fn15753(m,l0,l1,0,d,l3,-1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
goto c
goto c
}
func Fn15778(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,f,g,c,h int32
b=0
if l0==b{c=b
goto a
}
if l1==0{c=b
goto a
}
if l3<0{c=b
goto a
}
if l2!=0{goto d
}
d=Fn15747(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
if d!=0{goto e
}
c:g= *_i32(a,uint32(l0)+28)
c=g
a:return c
d:Fn15753(m,l0,l1,0,l2,-1,l3)
a=m.M
h=m.ExcPending
if h==0{return l2
}
b:return 0
e: *_i32(a,uint32(l0)+28)=d
Fn15753(m,l0,l1,0,d,-1,l3)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
goto c
goto c
}
func Fn15876(m*base.Module)int32{b:=m.M
var d,e,f,g,a,h,i int32
var c int64
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
g= *(*int32)(unsafe.Add(b,_consts[6]))
a=m.T0[g].(func(*base.Module,int32)int32)(m,40)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
if a!=0{c=0
*(*int64)(unsafe.Add(b,uint32(a)+32))=c
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
}else{}
i=m.G0
m.G0=i+32
return a
}
}
func Fn15975(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var d,e,f,b,c,g,h,i,j int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
c= *_i32(a,uint32(b)+32)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,g,l1,l2,l3,l4,l5,l6)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
d:j=m.G0
m.G0=j+32
return
b:base.Wasm_trap_unreachable()
for{}
a:Fn15494(m,l6)
a=m.M
i=m.ExcPending
if i==0{goto d
}
c:return
}
func Fn15992(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b,g,h,i,j int32
if l0==0{goto a
}
c= *_i32(a,uint32(l0))
if c!= -599541215{goto a
}
*_i32(a,uint32(l0))=0
d= *_i32(a,uint32(l0)+148)
Fn15961(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
f= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(f))=b
if b!=0{goto c
}
d:i= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
a:return
b:return
c:g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(g))=h
goto d
}
func Fn16072(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var e,a,f,g,h,b,i,j,k,l,n,c int32
e= -2
if l0==0{c=e
goto a
}
if l1==0{c=e
goto a
}
a= *(*int32)(unsafe.Add(d,uint32(l0)))
f=2
if a==f{goto b
}
g=3
c:if a==1{goto d
}
h=g
e:b= *(*int32)(unsafe.Add(d,uint32(l1)))
i=2
if b==i{goto f
}
j=3
g:if b==1{goto h
}
k=j
i:l=Fn16073(m,a,l0,0,h,b,l1,0,k)
d=m.M
n=m.ExcPending
if n!=0{goto j
}
c=l
a:return c
b:g=f
goto c
d:h=1
goto e
f:j=i
goto g
h:k=1
goto i
j:return 0
}
func Fn16179(m*base.Module,l0 int32)int32{b:=m.M
var e,a,f,c int32
var d int64
e= *(*int32)(unsafe.Add(b,_consts[6]))
a=m.T0[e].(func(*base.Module,int32)int32)(m,216)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{c=0
base.MemoryFill(m,a+8,c,int32(208))
*(*int32)(unsafe.Add(b,uint32(a)+88))=c
*(*int32)(unsafe.Add(b,uint32(a)+48))=c
*(*int32)(unsafe.Add(b,uint32(a)+4))=c
*(*int32)(unsafe.Add(b,uint32(a)))=l0
d=0
*(*int64)(unsafe.Add(b,uint32(a)+16))=d
*(*int64)(unsafe.Add(b,uint32(a)+24))=d
*(*int64)(unsafe.Add(b,uint32(a)+68))= -1
}else{}
return a
}
func Fn16340(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f,g,h,c int32
d= *_i32(a,uint32(l0)+608)
if d==0{goto b
}
b= *_i32(a,uint32(d)+52)
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(e)+116)
g=int32(*_u8(a,uint32(f)+40))
if g&4!=0{goto c
}
h=int32(*_u16(a,uint32(d)+16))
if h&456==0{c=b
goto a
}
if b!=1285{c=b
goto a
}
c=2313
a:return c
b:return-1
c:if b!=2313{c=b
goto a
}
return 1028
}
func Fn16510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,b,i,j,k,l,n int32
c=Fn18558(m,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn16384(m,l0,262151,c,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e==0{goto b
}
j= *_i32(a,uint32(l0)+216)
k= *_i32(a,uint32(j)+4)
Fn18570(m,k)
a=m.M
l=m.ExcPending
if l==0{n= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(n)+4)=l1
return 1
}
a:return 0
b:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9133944,7800,8412375)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=0
Fn17930(m,20,394,b,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
}
func Fn16538(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,f,l,n,o,B,p,q,r,s,t,g,u,v,w int32
var x,C,y,h,d,z,A,e,i,D,j,k int32
c=l1
a:b=c+1
f=int32(*_i8(a,uint32(c)))
l=f&255
if l==32{c=b
goto a
}
if 4294967290<uint32(f-14){c=b
goto a
}
n=1
switch l-43{case 0:o=n
goto b
default:case 2:goto e
}
p=b-1
q=f
r=n
f:s=0
t=q-48
if uint32(t)<=9{goto g
}
h=s
h:if r!=0{goto i
}
d=h
j:if d<0{k=0
goto c
}
z= *_i32(a,uint32(l0)+12)
if z!=0{goto k
}
A=0
l:e= *_i32(a,uint32(l0)+16)
if e==0{k=A
goto c
}
i=0
if e==i{j=i
goto d
}
D= *_i32(a,uint32(e))
if D!=0{j=i
goto d
}
*_i32(a,uint32(e)+uint32(_consts[126]))=d
j=1
d:k=j
c:return k
b:B=int32(*_i8(a,uint32(b)))
p=b
q=B
r=o
goto f
e:o=0
goto b
g:g=p+1
u=t
v=s
m:w=10
x=v*w-u
C=int32(*_i8(a,uint32(g)))
y=C-48
if uint32(y)<uint32(w){g=g+1
u=y
v=x
goto m
}
h=x
goto h
i:d=0-h
goto j
k: *_i32(a,uint32(z)+648)=d
A=1
goto l
}
func Fn16560(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,h,i,j,k,l,n,o,p,d,e,f,g int32
c=0
b=c
b:h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h))
j= *_i32(a,uint32(l2))
k=Fn19282(m,i,l1,j,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k<=0{g=c
goto c
}
n= *_i32(a,uint32(l2))
o=Fn16433(m,l0,l1,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto d
}
d=10
e=b+1
if e!=d{b=e
goto b
}
f=d
e:g=base.B2i32(uint32(f)<10)
c:return g
a:return 0
d:f=b
goto e
}
func Fn16643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var b,e,f,c,g,h,i,d,j int32
b= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(b)+672)
c=Fn16642(m,e,f,l1,l2,l3,l4,l5,l6,l7,l8,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c==0{goto c
}
b:return c
a:return 0
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133211,117,9007613)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn16899(m,l0,80,786691,d,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn16646(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,h,c,i,b,d,j,k,l,e,n,f,o,p int32
g= *_i32(a,uint32(l0)+4)
h=Fn16340(m,l0)
a=m.M
c=h&255
if uint32(c)<=14{goto b
}
b=0
c:d=Fn18082(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d<=0{goto d
}
*_i32(a,uint32(l4))=d
f=0
o=Fn16644(m,l0,b,l2,f,f,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return o
b:i= *_i32(a,uint32(g+c<<2)+840)
b=i
goto c
a:return 0
d:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9133211,259,8510518)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn16899(m,l0,80,786691,e,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
}
func Fn16713(m*base.Module,l0 int32)int32{a:=m.M
var f,b,c,g,h,i,j,k,d,l,e int32
f=m.G0
b=f-16
m.G0=b
if l0==0{goto a
}
c= *_i32(a,uint32(l0)+1008)
if c!=0{goto b
}
d=1
c:Fn16711(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
e=d
e:m.G0=b+16
return e
a:e=1
goto e
b:g= *_i32(a,uint32(l0)+44)
h= *_i32(a,uint32(l0)+992)
i= *_i32(a,uint32(l0)+1004)
j=Fn17212(m,g,h+i,c,b+12)
a=m.M
k=m.ExcPending
if k==0{d=j
goto c
}
d:return 0
}
func Fn16789(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,e,g,h,i,j,d,k,b int32
c=1
if l2==0{b=c
goto a
}
f= *_i32(a,uint32(l0)+60)
if f==0{b=c
goto a
}
e= *_i32(a,uint32(l0)+2572)
if e==0{b=c
goto a
}
g= *_i32(a,uint32(e)+620)
h= *_i32(a,uint32(g)+572)
if h!=0{b=c
goto a
}
Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
Fn17929(m,9123030,2052,8805638)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
d=0
Fn16899(m,l0,109,310,d,d)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
b=d
a:return b
b:return 0
}
func Fn16878(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,f,g,h,i,j,k,b,l,c int32
d=2
e=int32(*_u8(a,uint32(l0)+225))
if e&d==0{c=d
goto b
}
f=Fn18870(m,l1,23,2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto d
}
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9123752,1914,8567209)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=b
b:return c
a:return 0
d:h=Fn18870(m,l1,0,2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{c=1
goto b
}
goto c
goto c
}
func Fn16897(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,c,g,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0)+128)=1
b= *_i32(a,uint32(l0)+2720)
if b==0{goto a
}
c= *_i32(a,uint32(b)+64)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+2728)
m.T0[c].(func(*base.Module,int32,int32))(m,g,1)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a: *_i32(a,uint32(l0)+120)=21
i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn16971(m*base.Module,l0 int32)int32{a:=m.M
var c,f,g,h,d,i,j,b,k,e int32
c= *_i32(a,uint32(l0)+2636)
if c!=0{goto b
}
d=2844
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9133899,d,9153477)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=b
d:return e
b:f= *_i32(a,uint32(l0)+296)
g=Fn17999(m,f,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{e=1
goto d
}
d=2849
goto c
a:return 0
}
func Fn17061(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,g,c,h,i,j,d,k int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+12)=f
g= *_i32(a,uint32(l0))
c=Fn17080(m,0,b+12,g,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{goto c
}
b:m.G0=b+16
return c
a:return 0
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9128311,61,8811133)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
Fn17930(m,13,110,d,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn17062(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,g,c,h,i,j,d,k int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+12)=f
g= *_i32(a,uint32(l0))
c=Fn17079(m,0,b+12,g,l1,l2,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{goto c
}
b:m.G0=b+16
return c
a:return 0
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9128311,75,8430264)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
Fn17930(m,13,110,d,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn17175(m*base.Module,l0 int32){a:=m.M
var b,d,e,f,c,g,h,i,j,k,l int32
_=k
b=Fn19019(m,5,1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
h= *_i32(a,uint32(l0)+8)
Fn18829(m,h,9133043,147)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
j= *_i32(a,uint32(b))
k=Fn19448(m,j,l0)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9133043,144,9138195)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,51,786691,c,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
}
func Fn17183(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+40)
d= *_i32(a,uint32(c)+8)
Fn18829(m,d,9130557,78)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(c)+20)
Fn18829(m,f,9130557,79)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+40)
Fn18829(m,h,9130557,80)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=0
*_i32(a,uint32(l0)+28)=b
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+40)=b
return 1
b:return 0
a:return 0
}
func Fn17228(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var h,i,j,c,d,k,l,a,n,e,f,g,o int32
h=m.G0
i=m.G4
if h-i<65536{base.Wasm_trap_unreachable()
for{}
}else{j=m.G0
m.G0=j-32
c=2147483647
if uint32(c)<=uint32(l2){d=c
}else{d=l2
}
k= *(*int32)(unsafe.Add(b,uint32(l0)+4))
l= *(*int32)(unsafe.Add(b,uint32(k)+12))
a=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,d)
b=m.M
n=m.ExcPending
if n!=0{return 0
}
e=0
if e<a{f=a
}else{f=e
}
*(*int32)(unsafe.Add(b,uint32(l3)))=f
if 0<a{g=1
}else{g=a
}
o=m.G0
m.G0=o+32
return g
}
}
func Fn17303(m*base.Module,l0 int32)int32{var h,i,a,j,b,c,k,d,e,l,f,g,n,o int32
h=0
i=16
a=int32(uint32(l0)>>(uint(i)%32))
if a!=0{j=i
}else{j=h
}
if a!=0{b=a
}else{b=l0
}
c=int32(uint32(b)>>8)
if c!=0{k=8
}else{k=0
}
if c!=0{d=c
}else{d=b
}
e=int32(uint32(d)>>4)
if e!=0{l=4
}else{l=0
}
if e!=0{f=e
}else{f=d
}
g=int32(uint32(f)>>2)
if g!=0{n=2
}else{n=0
}
if g!=0{o=g
}else{o=f
}
return base.B2i32(l0!=h)|j|k|l|n+base.B2i32(1<uint32(o))
}
func Fn17330(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f,c,g,d,h,e int32
if l1<0{goto a
}
b=int32(uint32(l1)>>5)
f= *_i32(a,uint32(l0)+4)
if f<=b{goto a
}
c=l1&31
if c==0{goto b
}
*_i32(a,uint32(l0)+4)=b+1
g= *_i32(a,uint32(l0))
d=g+b<<2
h= *_i32(a,uint32(d))
e= -1
*_i32(a,uint32(d))=h&int32(int64(e<<(uint(c)%32))^int64(e))
a:return
b: *_i32(a,uint32(l0)+4)=b
return
}
func Fn17358(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,b,e,f,g,h,i,j int32
if l0==l3{goto b
}
f=Fn17351(m,l0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto c
}
h= *_i32(a,uint32(l0)+12)
if h==0{goto d
}
i=Fn17348(m,l0,l0,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
b:Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9132309,194,8809996)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,3,524550,b,b)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
d:return 1
}
func Fn17401(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
if l0!=0{goto c
}
d:return
c:b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
c= *_i32(a,uint32(l0)+8)
d=int32(*_u8(a,uint32(l0)+12))
if d&1!=0{goto e
}
Fn18831(m,b,c,9124351,49)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:Fn18829(m,l0,9124351,51)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
goto d
e:Fn18836(m,b,c,9124351,47)
a=m.M
e=m.ExcPending
if e==0{goto a
}
b:return
}
func Fn17439(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b= *_i32(a,uint32(l1))
switch l0-1{case 0:goto b
default:case 2:goto c
}
d:return 1
c:f= *_i32(a,uint32(b)+36)
Fn18622(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(b)+40)
Fn18030(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b)+24)
Fn17052(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto d
b:c=Fn18029(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+40)=c
if c==0{goto e
}
Fn18088(m,c)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(b)+36)=0
return 1
}
a:return 0
e:return 0
}
func Fn17463(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,f,g,d,h,i,e int32
b=0
if l3==b{e=b
goto a
}
c= *_i32(a,uint32(l3))
if c==0{e=b
goto a
}
f= *_i32(a,uint32(c)+20)
Fn18829(m,f,9130604,171)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
d=0
*_i32(a,uint32(c)+20)=d
*_i32(a,uint32(l2))=d
*_i32(a,uint32(l1))=d
h= *_i32(a,uint32(l3))
Fn18829(m,h,9130604,185)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(l3))=0
e=1
a:return e
b:return 0
}
func Fn17486(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var g,h,i,n,p,b,d,q,e,r,s,f,t,u,j int32
var v,w,c,o,k,l int64
g=0
h=m.G0
i=h+ -64
m.G0=i
*_i64(a,uint32(i)+56)=l1
n=h+ -56
v= *_i64(a,uint32(h+-8))
p=Fn17482(m,v,n)
a=m.M
if p!=0{goto d
}
b=g
e:if b==0{j=g
goto b
}
if l2|l3!=0{goto f
}
g:t=Fn17491(m,l0,b,24)
a=m.M
u=m.ExcPending
if u!=0{goto h
}
j=t
b:m.G0=i- -64
return j
d:b=n
goto e
f:d=0
q=m.G0
e=q-16
m.G0=e
r=Fn17481(m,b,e+8)
a=m.M
if r==d{f=d
goto a
}
w= *_i64(a,uint32(e)+8)
c=w+base.I64_extend_i32_s(l2)*86400
if 0<c{goto i
}
k=base.I64_extend_i32_s(l3)
if c==0{l=k
goto c
}
if k<int64(-9223372036854775807-1)-c{f=d
goto a
}
l=k
c:s=Fn17482(m,c+l,b)
a=m.M
f=s
a:m.G0=e+16
if f==0{j=g
goto b
}
goto g
i:o=base.I64_extend_i32_s(l3)
if o<=c^9223372036854775807{l=o
goto c
}
f=d
goto a
h:return 0
}
func Fn17499(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c= *_i32(a,uint32(l0)+8)
if c!=5{goto b
}
if l1!=0{goto c
}
d:if l2!=0{goto e
}
f:return 1
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9128453,30,8859966)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,46,197,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g)+4)
*_i32(a,uint32(l1))=h+20
goto d
e:i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(i)+4)
k= *_i32(a,uint32(j)+28)
*_i32(a,uint32(l2))=k
goto f
}
func Fn17503(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c= *_i32(a,uint32(l0)+8)
if c!=1{goto b
}
if l1!=0{goto c
}
d:if l2!=0{goto e
}
f:return 1
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9128476,27,8860004)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,46,181,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g)+12)
*_i32(a,uint32(l1))=h
goto d
e:i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(i)+8)
*_i32(a,uint32(l2))=j
goto f
}
func Fn17505(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,i,j,d,e,k,f,g,l,h,c,n,o,p,q int32
b= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(b)+20)
Fn18622(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
*_i32(a,uint32(b)+20)=d
if l1==d{goto c
}
e= *_i32(a,uint32(b)+28)
if e==0{goto d
}
k= *_i32(a,uint32(e))
f=k
e:g= *_i32(a,uint32(b)+28)
if g==0{goto f
}
l= *_i32(a,uint32(g)+4)
h=l
g:c=Fn18623(m,f,l1,h)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto b
}
o=Fn18398(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<=0{goto b
}
*_i32(a,uint32(b)+20)=c
return
a:return
c:return
b:Fn18622(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
d:f=0
goto e
f:h=0
goto g
}
func Fn17521(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,g,h,d,e,f,i,j,k,l,n,o int32
_,_=j,n
b=0
if l0==b{d=b
e=b
goto b
}
c= *_i32(a,uint32(l0))
if c==0{goto d
}
g= *_i32(a,uint32(c)+12)
h= *_i32(a,uint32(c)+8)
d=h
e=g
b:f=Fn17079(m,l0,l1,l2,24145020,d,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if f!=0{goto e
}
c:return f
d:d=0
e=b
goto b
a:return 0
e:j=Fn17932(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17522(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn17933(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
goto c
}
func Fn17524(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,f,d,e,g,h,c int32
a=Fn17101(m,24145020,l0,l1)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if a!=0{goto d
}
b:c=0
c:return c
a:return 0
d:d=0
*(*int32)(unsafe.Add(b,uint32(a)+12))=d
*(*int32)(unsafe.Add(b,uint32(a)+8))=l0
if l1==d{c=a
goto c
}
e=Fn18840(m,l1,9133598,64)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+12))=e
if e!=0{c=a
goto c
}
Fn17094(m,a,24145020)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn17571(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,c,g,i,h int32
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1))
if d!=e{goto a
}
b:b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l0)+4)
if c==0{goto c
}
if b==0{goto d
}
i=Fn37990(m,c,b)
a=m.M
h=i
e:return h
a:f=Fn37990(m,d,e)
a=m.M
if f!=0{h=f
goto e
}
goto b
c:if c!=b{goto f
}
g=0
g:return g
f:g= -1
goto g
d:return 1
}
func Fn17572(m*base.Module,l0 int32){a:=m.M
var d,e,b,c,f,g,h,i,j int32
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+20)
Fn18829(m,d,9128498,141)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto b
}
*_i32(a,uint32(b)+48)=0
c= *_i32(a,uint32(l0)+8)
Fn18718(m,c,11096,11097,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+8)
Fn18717(m,g,11098)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+8)
Fn18712(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return
a:return
}
func Fn17576(m*base.Module,l0 int32)int32{b:=m.M
var d,e,f,a,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=Fn18826(m,28,9130627,115)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a!=0{goto c
}
d:c=0
e:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:h= *(*int32)(unsafe.Add(b,uint32(l0)+8))
i=m.T0[h].(func(*base.Module,int32)int32)(m,a)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{goto f
}
Fn18829(m,a,9130627,118)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
goto d
f:c=a
goto e
}
func Fn17600(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,b,g,h,d,i,j,e,k int32
c=0
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=c
g=Fn17599(m,l0,l1,c,b+12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d= *_i32(a,uint32(b)+12)
if d!=0{goto c
}
b:m.G0=b+16
return g
a:return 0
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9126126,95,9396746)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=0
Fn17930(m,13,d,e,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn17625(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b int32
c=0
d= *_i32(a,uint32(l0))
switch d+1{case 0:b=c
goto a
case 1:goto b
default:}
j= *_i32(a,uint32(l0)+4)
b=base.B2i32(j!=0)
a:return b
b:e= *_i32(a,uint32(l0)+12)
if e==0{b=c
goto a
}
f=int32(*_u8(a,uint32(l0)+40))
if f!=4{b=c
goto a
}
g=int32(*_u8(a,uint32(l0)+41))
if g&253!=1{b=c
goto a
}
h= *_i32(a,uint32(l0)+44)
if h==0{b=c
goto a
}
i= *_i32(a,uint32(l0)+48)
return base.B2i32(i!=0)
}
func Fn17659(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,b,i,c,j,k,l,n,o,p,d int32
e=Fn17308(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+40)=e
g=Fn17308(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+68)=g
b=Fn17308(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+72)=b
c= *_i32(a,uint32(l0)+40)
if c==0{goto b
}
j= *_i32(a,uint32(l0)+68)
if j==0{goto b
}
if b!=0{d=1
goto c
}
b:Fn17307(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+68)
Fn17307(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+72)
Fn17307(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
c:return d
a:return 0
}
func Fn17667(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,b,i,c,j,k,l,n,o,p,d int32
e=Fn17308(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+8)=e
g=Fn17308(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+12)=g
b=Fn17308(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+16)=b
c= *_i32(a,uint32(l0)+8)
if c==0{goto b
}
j= *_i32(a,uint32(l0)+12)
if j==0{goto b
}
if b!=0{d=1
goto c
}
b:Fn17307(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+12)
Fn17307(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+16)
Fn17307(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
c:return d
a:return 0
}
func Fn17710(m*base.Module,l0 int32)int32{b:=m.M
var c,j,a,f,e,g,k,h,i,d int32
c=0
j=m.G0
a=j-16
m.G0=a
if l0==c{d=c
goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if f==0{d=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(f)+8))
if e==0{d=c
goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=e
*(*int32)(unsafe.Add(b,uint32(a)+12))=e
g=Fn17707(m,a+8,0)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
h=0
if h<g{goto c
}
i=h
d:d=i
a:m.G0=a+16
return d
b:return 0
c:i=g
goto d
}
func Fn17872(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,f,g,h,d,i,e,j,k int32
c= *_i32(a,uint32(l0)+12)
if c!=0{e=c
goto b
}
b=Fn19435(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+12)=b
if b!=0{e=b
goto b
}
Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9133673,376,8455936)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
Fn17930(m,60,524303,d,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
b:j=Fn19448(m,e,l1)
a=m.M
k=m.ExcPending
if k==0{return base.B2i32(0<j)
}
a:return 0
c: *_i32(a,uint32(b)+24)=11250
goto d
}
func Fn17925(m*base.Module)int32{a:=m.M
var c,e,f,g,h,i,j,d,b int32
_=j
c=0
e=Fn19032(m,28160892,11285)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if e==0{b=c
}else{g= *(*int32)(unsafe.Add(a,_consts[127]))
if g==0{b=c
}else{h= *(*int32)(unsafe.Add(a,_consts[128]))
i= *_i32(a,uint32(h))
if base.B2i32(i==1)==0{b=c
}else{j=27910660
d= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=d+1
b=d
}
}
}
return b
}
func Fn17934(m*base.Module)int32{d:=m.M
var e,a,l,h,i,f,b,n,j,k,g,c int32
e=0
a=Fn17915(m)
d=m.M
l=m.ExcPending
if l!=0{goto b
}
if a==0{c=e
goto a
}
h= *(*int32)(unsafe.Add(d,uint32(a)+580))
i= *(*int32)(unsafe.Add(d,uint32(a)+576))
if h==i{c=e
goto a
}
f=e
b=i
c:n= *(*int32)(unsafe.Add(d,uint32(a- -64+b<<2)))
if n!=0{c=f
goto a
}
j=1
k=f+j
if b<=0{goto d
}
g=b-j
e:if h!=g{f=k
b=g
goto c
}
c=k
a:return c
b:return 0
d:g=15
goto e
}
func Fn17963(m*base.Module,l0 int32)int32{a:=m.M
var c,b,f,g,h,i,j,e,d int32
c=0
if l0==c{d=c
goto b
}
b= *_i32(a,uint32(l0)+40)
if b==0{d=c
goto b
}
f= *_i32(a,uint32(b)+2560)
Fn18829(m,f,9135073,105)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i64(a,uint32(b)+2560)=0
h= *_i32(a,uint32(b)+28)
Fn18019(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,b,9135073,109)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=0
*_i32(a,uint32(l0)+40)=e
*_i32(a,uint32(l0)+20)=e
d=1
b:return d
a:return 0
}
func Fn17986(m*base.Module,l0 int32)int32{a:=m.M
var b,c,f,g,d,h,e,i int32
b= *_i32(a,uint32(l0)+16)
if b!=0{goto c
}
d:return 1
c:c= *_i32(a,uint32(l0)+4)
if c==0{goto e
}
e= *_i32(a,uint32(c)+68)
if e!=0{goto f
}
b: *_i32(a,uint32(l0)+16)=0
goto d
e:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9121063,123,8425292)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=0
Fn17930(m,6,134,d,d)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
f:m.T0[e].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn18053(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{b:=m.M
var e,a,f,c,g,h,d,i int32
e=m.G0
a=e-48
m.G0=a
if l0==0{goto c
}
f= *(*int32)(unsafe.Add(b,uint32(l0)+40))
c=f
d: *(*int32)(unsafe.Add(b,uint32(a)+28))=0
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
g=Fn18052(m,a+8,l0,l1,l2,l3,l4,l5,l6)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
d= *(*int32)(unsafe.Add(b,uint32(a)+28))
if d!=0{goto e
}
b:m.G0=a+48
return g
c:c=0
goto d
a:return 0
e:Fn19216(m,d)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn18270(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,l,f,c,g,h,i,n,j,k,b int32
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(d)+8)
l= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l)+12)
c= -2
g= *_i32(a,uint32(d)+12)
if e==0{b=c
goto a
}
if f==0{b=c
goto a
}
if g==0{b=c
goto a
}
h=0
i=Fn17772(m,e,f,g,h)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if i!=1{goto c
}
j=h
d:if i!=0{goto e
}
k=1
f:b=k
a:return b
b:return 0
c:j= -2
goto d
e:k=j
goto f
}
func Fn18343(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+80)
c=1
*_i32(a,uint32(l0)+80)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9118763,77)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+68)
g= *_i32(a,uint32(l0)+72)
Fn18836(m,f,g,9118763,81)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn18829(m,l0,9118763,83)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:return
a:return
}
func Fn18391(m*base.Module,l0 int32)int32{a:=m.M
var e,h,b,f,i,c,g,j,k,d int32
e=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=e
f= *_i32(a,uint32(l0)+48)
if f!=0{i= *_i32(a,uint32(f)+12)
d=i
}else{c= *_i32(a,uint32(l0)+8)
if c==0{d=e
}else{g=b+12
if c==0{}else{if g!=0{j= *_i32(a,uint32(c)+12)
*_i32(a,uint32(g))=j
}else{}
}
k= *_i32(a,uint32(b)+12)
d=k
}
}
m.G0=b+16
return d
}
func Fn18438(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,d,j,b,e,f,k,l,n,o,c,p int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
d= *_i32(a,uint32(l0)+20)
if d==0{goto d
}
j= *_i32(a,uint32(d)+108)
b=j
e:e= *_i32(a,uint32(l0)+32)
if e==0{goto f
}
n=m.T0[e].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=n
b:p=m.G0
m.G0=p+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:b=0
goto e
f:f= *_i32(a,uint32(l0)+28)
if f==0{goto g
}
k=m.T0[f].(func(*base.Module,int32)int32)(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=k
goto b
g:c=0
goto b
a:return 0
}
func Fn18492(m*base.Module,l0 int32)int32{a:=m.M
var c,h,i,d,j,b,k,e,f,g int32
c= *_i32(a,uint32(l0))
if c==6{goto b
}
if c==912{goto b
}
Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9119184,43,8481675)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,6,127,d,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
b:b=Fn18580(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto c
}
e=0
f= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=f+1
if e<f{goto d
}
g=e
e:return g
a:return 0
c:return 0
d:g=b
goto e
}
func Fn18523(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,l,n,d,o,p,q,r,b int32
c=0
e= *_i32(a,uint32(l2)+24)
f=Fn18585(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=6{goto d
}
c:k= *_i32(a,uint32(l2)+24)
l=Fn18491(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d= *_i32(a,uint32(l)+16)
if d==0{b=c
goto b
}
o= *_i32(a,uint32(l2)+32)
p= *_i32(a,uint32(o)+4)
if p!=2{b=c
goto b
}
*_i32(a,uint32(l2)+24)=d
q=Fn18495(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
b:return b
a:return 0
d:h= *_i32(a,uint32(l2)+24)
i=Fn18585(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=912{b=c
goto b
}
goto c
goto c
}
func Fn18524(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,l,n,d,o,p,q,r,b int32
c=0
e= *_i32(a,uint32(l2)+24)
f=Fn18585(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=6{goto d
}
c:k= *_i32(a,uint32(l2)+24)
l=Fn18491(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d= *_i32(a,uint32(l)+20)
if d==0{b=c
goto b
}
o= *_i32(a,uint32(l2)+32)
p= *_i32(a,uint32(o)+4)
if p!=2{b=c
goto b
}
*_i32(a,uint32(l2)+24)=d
q=Fn18495(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
b:return b
a:return 0
d:h= *_i32(a,uint32(l2)+24)
i=Fn18585(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=912{b=c
goto b
}
goto c
goto c
}
func Fn18525(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,l,n,d,o,p,q,r,b int32
c=0
e= *_i32(a,uint32(l2)+24)
f=Fn18585(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=6{goto d
}
c:k= *_i32(a,uint32(l2)+24)
l=Fn18491(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d= *_i32(a,uint32(l)+24)
if d==0{b=c
goto b
}
o= *_i32(a,uint32(l2)+32)
p= *_i32(a,uint32(o)+4)
if p!=2{b=c
goto b
}
*_i32(a,uint32(l2)+24)=d
q=Fn18495(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
b:return b
a:return 0
d:h= *_i32(a,uint32(l2)+24)
i=Fn18585(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=912{b=c
goto b
}
goto c
goto c
}
func Fn18526(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,l,n,d,o,p,q,r,b int32
c=0
e= *_i32(a,uint32(l2)+24)
f=Fn18585(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=6{goto d
}
c:k= *_i32(a,uint32(l2)+24)
l=Fn18491(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d= *_i32(a,uint32(l)+28)
if d==0{b=c
goto b
}
o= *_i32(a,uint32(l2)+32)
p= *_i32(a,uint32(o)+4)
if p!=2{b=c
goto b
}
*_i32(a,uint32(l2)+24)=d
q=Fn18495(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
b:return b
a:return 0
d:h= *_i32(a,uint32(l2)+24)
i=Fn18585(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=912{b=c
goto b
}
goto c
goto c
}
func Fn18527(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,l,n,d,o,p,q,r,b int32
c=0
e= *_i32(a,uint32(l2)+24)
f=Fn18585(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=6{goto d
}
c:k= *_i32(a,uint32(l2)+24)
l=Fn18491(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d= *_i32(a,uint32(l)+32)
if d==0{b=c
goto b
}
o= *_i32(a,uint32(l2)+32)
p= *_i32(a,uint32(o)+4)
if p!=2{b=c
goto b
}
*_i32(a,uint32(l2)+24)=d
q=Fn18495(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
b:return b
a:return 0
d:h= *_i32(a,uint32(l2)+24)
i=Fn18585(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=912{b=c
goto b
}
goto c
goto c
}
func Fn18536(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,l,n,d,o,p,q,r,b int32
c=0
e= *_i32(a,uint32(l2)+24)
f=Fn18585(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=6{goto d
}
c:k= *_i32(a,uint32(l2)+24)
l=Fn18491(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d= *_i32(a,uint32(l)+36)
if d==0{b=c
goto b
}
o= *_i32(a,uint32(l2)+32)
p= *_i32(a,uint32(o)+4)
if p!=2{b=c
goto b
}
*_i32(a,uint32(l2)+24)=d
q=Fn18495(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
b:return b
a:return 0
d:h= *_i32(a,uint32(l2)+24)
i=Fn18585(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=912{b=c
goto b
}
goto c
goto c
}
func Fn18537(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,l,n,d,o,p,q,r,b int32
c=0
e= *_i32(a,uint32(l2)+24)
f=Fn18585(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=6{goto d
}
c:k= *_i32(a,uint32(l2)+24)
l=Fn18491(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d= *_i32(a,uint32(l)+40)
if d==0{b=c
goto b
}
o= *_i32(a,uint32(l2)+32)
p= *_i32(a,uint32(o)+4)
if p!=2{b=c
goto b
}
*_i32(a,uint32(l2)+24)=d
q=Fn18495(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
b:return b
a:return 0
d:h= *_i32(a,uint32(l2)+24)
i=Fn18585(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=912{b=c
goto b
}
goto c
goto c
}
func Fn18546(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,l,n,d,o,p,q,r,b int32
c=0
e= *_i32(a,uint32(l2)+24)
f=Fn18585(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=6{goto d
}
c:k= *_i32(a,uint32(l2)+24)
l=Fn18491(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d= *_i32(a,uint32(l)+44)
if d==0{b=c
goto b
}
o= *_i32(a,uint32(l2)+32)
p= *_i32(a,uint32(o)+4)
if p!=2{b=c
goto b
}
*_i32(a,uint32(l2)+24)=d
q=Fn18495(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
b:return b
a:return 0
d:h= *_i32(a,uint32(l2)+24)
i=Fn18585(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=912{b=c
goto b
}
goto c
goto c
}
func Fn18570(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+20)
c=1
*_i32(a,uint32(l0)+20)=b-c
if c<b{goto b
}
Fn18565(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn18789(m,17,l0,l0+40)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+24)
Fn19031(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+28)
Fn19451(m,h,11585)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,l0,9133819,1769)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return
a:return
}
func Fn18584(m*base.Module,l0 int32)int32{a:=m.M
var c,h,i,d,j,b,k,e,f,g int32
c= *_i32(a,uint32(l0))
if c==28{goto b
}
if c==920{goto b
}
Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133819,947,8481654)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,6,128,d,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
b:b=Fn18580(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto c
}
e=0
f= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=f+1
if e<f{goto d
}
g=e
e:return g
a:return 0
c:return 0
d:g=b
goto e
}
func Fn18616(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,b,h int32
if l0!=0{goto b
}
c:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9126013,298,8499755)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=0
Fn17930(m,6,150,b,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return-2
b:c= *_i32(a,uint32(l0)+12)
if c==0{goto d
}
Fn18624(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+16)
if e!=0{*_i32(a,uint32(l0))=8
return 1
}
d: *_i32(a,uint32(l0))=0
goto c
a:return 0
}
func Fn18687(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var aa,x,o,e,ab,b,y,z,A,ac,ad,p,q,B,C,D int32
var E,F,f,g,G,H,r,h,ae,c,I,J,K,af,ag,s int32
var t,L,N,O,P,Q,i,j,ah,ai,aj,R,u,k,ak,d int32
var S,T,U,al,am,v,w,V,W,X,Y,Z,l,n,an int32
_,_=aa,aj
aa=24142280
if l4==0{goto l
}
o= *_i32(a,uint32(l4)+12)
if o!=0{goto m
}
e=1
n:ab= *(*int32)(unsafe.Add(a,_consts[130]))
if o!=ab{f=e
goto a
}
b= *_i32(a,uint32(l4)+4)
y= *(*int32)(unsafe.Add(a,_consts[131]))
if y<b{f=e
goto a
}
if o!=0{goto o
}
z= -1
p:if b<y{goto h
}
if b<=0{goto q
}
A=b<<2-4
ac= *_i32(a,uint32(l4))
ad= *(*int32)(unsafe.Add(a,_consts[132]))
p=A+ac
q=ad+A
B=b+1
r:C= *_i32(a,uint32(p))
D= *_i32(a,uint32(q))
if uint32(D)<uint32(C){f=e
goto a
}
if uint32(C)<uint32(D){goto h
}
E=4
F=B-1
if 2<=F{p=p-E
q=q-E
B=F
goto r
}
g=0
d:if g<=0{goto e
}
if l2!=0{goto s
}
G=0
t:if G==0{goto u
}
r= *_i32(a,uint32(l4)+12)
if r!=0{goto v
}
h=1
w:ae= *_i32(a,uint32(l2)+12)
if r!=ae{i=h
goto b
}
c= *_i32(a,uint32(l4)+4)
I= *_i32(a,uint32(l2)+4)
if I<c{i=h
goto b
}
if r!=0{goto x
}
J= -1
y:if c<I{goto i
}
if c<=0{goto z
}
K=c<<2-4
af= *_i32(a,uint32(l4))
ag= *_i32(a,uint32(l2))
s=K+af
t=ag+K
L=c+1
A:N= *_i32(a,uint32(s))
O= *_i32(a,uint32(t))
if uint32(O)<uint32(N){i=h
goto b
}
if uint32(N)<uint32(O){goto i
}
P=4
Q=L-1
if 2<=Q{s=s-P
t=t-P
L=Q
goto A
}
j=0
f:if 0<=j{goto e
}
ah=Fn17299(m,l5,l4,l3,l2,l0,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto B
}
if ah==0{goto j
}
aj=24142280
if l5==0{goto C
}
u= *_i32(a,uint32(l5)+12)
if u!=0{goto D
}
k=1
E:ak= *(*int32)(unsafe.Add(a,_consts[130]))
if u!=ak{l=k
goto c
}
d= *_i32(a,uint32(l5)+4)
S= *(*int32)(unsafe.Add(a,_consts[131]))
if S<d{l=k
goto c
}
if u!=0{goto F
}
T= -1
G:if d<S{goto k
}
if d<=0{goto H
}
U=d<<2-4
al= *_i32(a,uint32(l5))
am= *(*int32)(unsafe.Add(a,_consts[132]))
v=U+al
w=am+U
V=d+1
I:W= *_i32(a,uint32(v))
X= *_i32(a,uint32(w))
if uint32(X)<uint32(W){l=k
goto c
}
if uint32(W)<uint32(X){goto k
}
Y=4
Z=V-1
if 2<=Z{v=v-Y
w=w-Y
V=Z
goto I
}
n=0
g:if n!=0{goto e
}
return 1
j:return 0
e:an= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=an|8
goto j
l:if l4!=0{goto J
}
x=1
K:g=x
goto d
J:x= -1
goto K
m:e= -1
goto n
a:g=f
goto d
o:z=1
goto p
h:f=z
goto a
q:g=0
goto d
s:G=l4
goto t
u:if l4!=0{goto L
}
H=base.B2i32(l2!=0)
M:j=H
goto f
L:H= -1
goto M
v:h= -1
goto w
b:j=i
goto f
x:J=1
goto y
i:i=J
goto b
z:j=0
goto f
B:return 0
C:if l5!=0{goto N
}
R=1
O:n=R
goto g
N:R= -1
goto O
D:k= -1
goto E
c:n=l
goto g
F:T=1
goto G
k:l=T
goto c
H:n=0
goto g
}
func Fn18694(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
_,_,_=c,f,i
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+8)
c=Fn17982(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+12)
f=Fn17982(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+4)
i=Fn17982(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0))=0
k= *_i32(a,uint32(l0)+8)
Fn17985(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+12)
Fn17985(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+4)
Fn17985(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn18829(m,l0,9133430,199)
a=m.M
r=m.ExcPending
if r==0{goto c
}
a:return
}
func Fn18781(m*base.Module,l0 int32){a:=m.M
var b,g,c,e,d,h,f,i,j int32
b=Fn18740(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto b
}
c:return
a:return
b:c=4
d:e=c+b
d= *_i32(a,uint32(e))
if d!=0{goto e
}
f:Fn19451(m,d,11622)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(e))=0
f=c+4
if f!=76{c=f
goto d
}
i= *_i32(a,uint32(b))
Fn19031(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b))=0
goto c
e: *_i32(a,uint32(d)+24)=11621
goto f
}
func Fn18803(m*base.Module,l0 int32)int32{a:=m.M
var b,g,h,i,j,c,d,e,k,l,n,o,p,f int32
b=0
g=int32(*(*uint8)(unsafe.Add(a,_consts[133])))
if g==b{goto b
}
f=1
c:return f
b:if l0==0{goto d
}
h= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l0))
c=h
d=i
e=j
e:k=Fn18736(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn17610(m,k,e,d,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=1
*(*uint8)(unsafe.Add(a,_consts[133]))=uint8(p)
f=n
goto c
d:c=50
d=b
e=0
goto e
a:return 0
}
func Fn18831(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,f,b,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0!=0{goto c
}
a:h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
c:if l1!=0{goto d
}
e:b= *(*int32)(unsafe.Add(a,_consts[134]))
if b!=11645{goto f
}
Fn38023(m,l0)
a=m.M
goto a
d:Fn18832(m,l0,l1)
a=m.M
f=m.ExcPending
if f==0{goto e
}
g:return
f:m.T0[b].(func(*base.Module,int32,int32,int32))(m,l0,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{goto g
}
goto a
goto a
}
func Fn18863(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,f,d,g,c int32
b=0
if l1==b{c=b
goto a
}
if l2==0{c=b
goto a
}
*_i32(a,uint32(l0)+16)=l2
*_i32(a,uint32(l0))=0
*_i32(a,uint32(l0)+4)=l1
*_i64(a,uint32(l0)+8)=0
e=int32(*_u8(a,uint32(l0)+24))
f=e|1
*_u8(a,uint32(l0)+24)=uint8(f)
d=Fn18827(m,20,9122434,110)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(l0)+20)=d
c=base.B2i32(d!=0)
a:return c
b:return 0
}
func Fn18952(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,i,d,b,j,e,k,l,n,o,c,p int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
if l0==0{goto d
}
i= *_i32(a,uint32(l0)+40)
d=i
e:b=Fn18739(m,d,18)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b==0{goto f
}
e= *_i32(a,uint32(l0)+100)
k= *_i32(a,uint32(b))
if e==k{goto g
}
l= *_i32(a,uint32(b)+36)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,e,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=n
b:p=m.G0
m.G0=p+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:d=0
goto e
a:return 0
f:c=0
goto b
g:c=1
goto b
}
func Fn19249(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,g,b,e,h,i,f,j,k,c int32
a=0
g=m.G0
b=g-16
m.G0=b
if l0==a{c=a
goto a
}
if l2==0{c=a
goto a
}
e=Fn19253(m,l1,l2,0)
d=m.M
h=m.ExcPending
if h!=0{goto b
}
*(*int32)(unsafe.Add(d,uint32(b)+12))=e
if e==0{c=a
goto a
}
i= *(*int32)(unsafe.Add(d,uint32(l0)))
f=0
j=Fn19051(m,b+12,l0+8,i,24,11845,f,f)
d=m.M
k=m.ExcPending
if k!=0{goto b
}
c=j
a:m.G0=b+16
return c
b:return 0
}
func Fn19293(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,f,g,h int32
if l0!=0{goto c
}
d:return
c:d= *_i32(a,uint32(l0)+8)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+12)
if e!=0{goto e
}
Fn18831(m,c,b,9127656,101)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:Fn18829(m,l0,9127656,104)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
goto d
e:Fn18836(m,c,b,9127656,99)
a=m.M
f=m.ExcPending
if f==0{goto a
}
b:return
}
func Fn19300(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,c,g,h int32
d= *_i32(a,uint32(l0)+24)
b= *_i32(a,uint32(l0)+4)
if uint32(d-b)<uint32(l1){goto b
}
if l1!=0{goto c
}
d:return
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9127656,394,9007075)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,36,125,c,c)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
c: *_i32(a,uint32(l0)+4)=l1+b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=h+l2
goto d
}
func Fn19311(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,W,X,x,y,Y,Z,z,A,aa,b,ab,c,B,C int32
var p,h,ac,d,D,E,F,ad,ae,q,r,G,H,I,J,K int32
var i,j,af,e,ag,f,L,N,s,k,ah,g,O,P,Q,ai int32
var aj,t,u,R,S,T,U,V,l,n,o int32
v=1
w= *_i32(a,uint32(l0)+12)
if w==0{goto h
}
W= *_i32(a,uint32(w)+12)
X= *_i32(a,uint32(W)+36)
x=X
i:if x&1!=0{o=v
goto c
}
y= *_i32(a,uint32(l1)+12)
if y==0{goto j
}
Y= *_i32(a,uint32(y)+12)
Z= *_i32(a,uint32(Y)+36)
z=Z
k:if z&1!=0{o=v
goto c
}
A=0
aa= *_i32(a,uint32(l1)+12)
b= *_i32(a,uint32(aa)+16)
ab= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(ab)+16)
if c!=0{goto l
}
B=A
m:if B==0{goto n
}
p= *_i32(a,uint32(b)+12)
if p!=0{goto o
}
h=1
p:ac= *_i32(a,uint32(c)+12)
if p!=ac{i=h
goto a
}
d= *_i32(a,uint32(b)+4)
D= *_i32(a,uint32(c)+4)
if D<d{i=h
goto a
}
if p!=0{goto q
}
E= -1
r:if d<D{goto f
}
if d<=0{goto s
}
F=d<<2-4
ad= *_i32(a,uint32(b))
ae= *_i32(a,uint32(c))
q=F+ad
r=ae+F
G=d+1
t:H= *_i32(a,uint32(q))
I= *_i32(a,uint32(r))
if uint32(I)<uint32(H){i=h
goto a
}
if uint32(H)<uint32(I){goto f
}
J=4
K=G-1
if 2<=K{q=q-J
r=r-J
G=K
goto t
}
j=0
d:if j!=0{o=A
goto c
}
af= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(af)+20)
ag= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(ag)+20)
if f!=0{goto u
}
L=0
v:if L==0{goto w
}
s= *_i32(a,uint32(e)+12)
if s!=0{goto x
}
k=1
y:ah= *_i32(a,uint32(f)+12)
if s!=ah{l=k
goto b
}
g= *_i32(a,uint32(e)+4)
O= *_i32(a,uint32(f)+4)
if O<g{l=k
goto b
}
if s!=0{goto z
}
P= -1
A:if g<O{goto g
}
if g<=0{goto B
}
Q=g<<2-4
ai= *_i32(a,uint32(e))
aj= *_i32(a,uint32(f))
t=Q+ai
u=aj+Q
R=g+1
C:S= *_i32(a,uint32(t))
T= *_i32(a,uint32(u))
if uint32(T)<uint32(S){l=k
goto b
}
if uint32(S)<uint32(T){goto g
}
U=4
V=R-1
if 2<=V{t=t-U
u=u-U
R=V
goto C
}
n=0
e:o=base.B2i32(n==0)
c:return o
h:x=0
goto i
j:z=0
goto k
l:B=b
goto m
n:if b!=0{goto D
}
C=base.B2i32(c!=0)
E:j=C
goto d
D:C= -1
goto E
o:h= -1
goto p
a:j=i
goto d
q:E=1
goto r
f:i=E
goto a
s:j=0
goto d
u:L=e
goto v
w:if e!=0{goto F
}
N=base.B2i32(f!=0)
G:n=N
goto e
F:N= -1
goto G
x:k= -1
goto y
b:n=l
goto e
z:P=1
goto A
g:l=P
goto b
B:n=0
goto e
}
func Fn19409(m*base.Module,l0 int32)int32{a:=m.M
var f,g,l,h,b,e,c,n,o,p,d,q,r,i,j,s int32
var k,t,u,v,w,x,y int32
f=0
g= *_i32(a,uint32(l0)+72)
if g==f{goto c
}
l= *_i32(a,uint32(g))
h=l
d:if 0<h{goto e
}
f:t= *_i32(a,uint32(l0)+92)
Fn17373(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+96)
Fn17373(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+100)
Fn17373(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 1
c:h= -1
goto d
e:b=f
g:e= *_i32(a,uint32(l0)+72)
c=0
if e==c{d=c
goto b
}
if b<0{d=c
goto b
}
n= *_i32(a,uint32(e))
if n<=b{d=c
goto b
}
o= *_i32(a,uint32(e)+4)
p= *_i32(a,uint32(o+b<<2))
d=p
b:q= *_i32(a,uint32(d)+16)
Fn17373(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=b+1
j= *_i32(a,uint32(l0)+72)
if j==0{goto h
}
s= *_i32(a,uint32(j))
k=s
i:if i<k{b=i
goto g
}
goto f
a:return 0
h:k= -1
goto i
}
func Fn19559(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,g,e,h,i,d int32
b=0
if l1==b{d=b
goto a
}
f= *_i32(a,uint32(l1))
if f<=0{d=b
goto a
}
c=Fn18826(m,f+1,9134846,36)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if c==0{d=b
goto a
}
e= *_i32(a,uint32(l1))
if e!=0{goto c
}
d:i=0
*_u8(a,uint32(e+c))=uint8(i)
d=c
a:return d
b:return 0
c:h= *_i32(a,uint32(l1)+8)
base.MemoryCopy(m,c,h,e)
goto d
}
func Fn19668(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var e,a,d,f,g,h,i,j,k,c int32
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=9844351
*(*int32)(unsafe.Add(b,uint32(a)))=l3
d=0
f=Fn17237(m,l2,8605332,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f<=0{c=d
goto b
}
h=Fn19745(m,l2,l1)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h<=0{c=d
goto b
}
j=Fn17213(m,l2,9843598)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=base.B2i32(0<j)
b:m.G0=a+16
return c
a:return 0
}
func Fn19718(m*base.Module,l0 int32)int32{c:=m.M
var h,a,d,e,f,i,g,b int32
h=m.G0
a=h-32
m.G0=a
d=l0-1
if uint32(d)<10{b=d
goto a
}
e= *(*int32)(unsafe.Add(c,_consts[135]))
if e==0{b= -1
goto a
}
*(*int32)(unsafe.Add(c,uint32(a)+4))=l0
f=Fn19446(m,e,a+4)
c=m.M
i=m.ExcPending
if i!=0{goto b
}
if f<0{goto c
}
g=f+10
d:b=g
a:m.G0=a+32
return b
b:return 0
c:g= -1
goto d
}
func Fn19722(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,c,g,h,i,d int32
b=Fn19723(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
if b!=0{goto c
}
f= *_i32(a,uint32(l0)+132)
c=f&2
g=int32(*_u8(a,uint32(l1)+133))
if g&4!=0{goto d
}
if c==0{goto a
}
i=int32(*_u8(a,uint32(l0)+136))
if i&4!=0{goto a
}
return 32
b:return 0
c:d=b
e:return d
a:d=0
goto e
d:if c==0{goto a
}
h=int32(*_u8(a,uint32(l0)+136))
if h&128!=0{goto a
}
return 39
}
func Fn19823(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,f,g,h,d,i,e,j,k int32
c= *_i32(a,uint32(l0))
if c!=0{e=c
goto b
}
b=Fn19435(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto c
}
d: *_i32(a,uint32(l0))=b
if b!=0{e=b
goto b
}
Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9124805,184,8436195)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
Fn17930(m,11,524303,d,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
b:j=Fn19824(m,e,l1,l2)
a=m.M
k=m.ExcPending
if k==0{return j
}
a:return 0
c: *_i32(a,uint32(b)+24)=12216
goto d
}
func Fn19825(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,g,c,h,i,j,d int32
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b)+12)=l0
if l0==0{goto b
}
i=Fn19826(m,b+12,l1,0)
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
Fn17929(m,9124805,236,8533915)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,11,786690,c,c)
a=m.M
h=m.ExcPending
if h==0{d=c
goto c
}
a:return 0
}
func Fn19848(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,g,f,h,i,j,k,l,n,o,p,d int32
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b))
c= *_i32(a,uint32(l1))
g= *_i32(a,uint32(c))
f=e-g
if f!=0{d=f
goto a
}
switch e-1{case 0:goto b
case 1:goto c
default:d=0
}
a:return d
c:l= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(c)+4)
o=Fn19819(m,l,n)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
d=o
goto a
b:h= *_i32(a,uint32(b)+4)
i= *_i32(a,uint32(c)+4)
j=Fn19818(m,h,i)
a=m.M
k=m.ExcPending
if k==0{return j
}
d:return 0
}
func Fn19918(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,d,c,e,f int32
a=Fn18827(m,156,9118514,2914)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto b
}
c:return 0
a:return 0
b: *(*int32)(unsafe.Add(b,uint32(a)+148))=l0
if l1==0{goto d
}
c=Fn18840(m,l1,9118514,2921)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+152))=c
if c!=0{goto e
}
Fn18829(m,a,9118514,2923)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
goto c
d:return a
e:return a
}
func Fn19940(m*base.Module,l0 int32)int32{a:=m.M
var c,e,b,f,d,g,h int32
c= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0))
b=Fn18827(m,8,9126223,38)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
d=Fn18843(m,e,c,9126223,39)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b))=d
if d!=0{*_i32(a,uint32(b)+4)=c
return b
}
b:Fn18829(m,b,9126223,42)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
}
func Fn19959(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,f,a,d,g,h,i,j,k,e,l,n int32
c=0
f=m.G0
a=f-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
d=Fn17446(m,l0,a+12)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if 0<=d{goto b
}
e=c
c:l= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn17401(m,l)
b=m.M
n=m.ExcPending
if n==0{m.G0=a+16
return e
}
a:return 0
b:h= *(*int32)(unsafe.Add(b,uint32(a)+12))
i= *(*int32)(unsafe.Add(b,uint32(h)+4))
*(*int32)(unsafe.Add(b,uint32(a)+8))=i
j=Fn17065(m,0,a+8,d,l1,l2)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
e=j
goto c
}
func Fn19973(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,j,k,e,f,g,h,l,c,n,o,i,p,q,r int32
var s,t int32
b=l0+44
d=l0+4
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(d))
e=Fn19073(m,j,k)
a=m.M
if e!=0{c=e
goto b
}
f=0
g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(d)+4)
if g|h==f{c=f
goto b
}
l=Fn17038(m,g,h)
a=m.M
c=l
b:if c!=0{goto c
}
q= *_i32(a,uint32(l0)+136)
r= *_i32(a,uint32(l0)+140)
s=Fn17552(m,24362348,b,l0+52,l0,0,l1,q,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return s
c:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9127511,470,8410732)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
i=0
Fn17930(m,11,147,i,i)
a=m.M
p=m.ExcPending
if p==0{return 0
}
a:return 0
}
func Fn20011(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,b,c,g,h,d,i,j int32
e= *_i32(a,uint32(l1))
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=e
if l4!=0{c=l4
}else{c=27910552
}
g=int32(*_u8(a,uint32(c)+1))
if g&1!=0{d=0
}else{h= *(*int32)(unsafe.Add(a,_consts[136]))
d=h
}
i=Fn17496(m,l0,b+12,l2,24363128,0,d,0,c)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
m.G0=b+16
return i
}
func Fn20026(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,b,c,g,d int32
if l0==0{goto a
}
*_i32(a,uint32(l0)+216)=l1
e= *_i32(a,uint32(l0)+220)
Fn18829(m,e,9134655,144)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
b=0
*_i32(a,uint32(l0)+220)=b
if l2==b{goto a
}
c=Fn18840(m,l2,9134655,147)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(l0)+220)=c
if c==0{d=b
goto c
}
a:d=1
c:return d
b:return 0
}
func Fn20141(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,k,g,h,c,i,l,n,d,o,p,q,r,j int32
var s,t,u int32
if l1==0{goto b
}
e= *_i32(a,uint32(l1))
if e==0{goto b
}
b=l1
f=e
d:k=Fn37990(m,8969189,f)
a=m.M
if k==0{goto e
}
g=b+20
h= *_i32(a,uint32(g))
if h!=0{b=g
f=h
goto d
}
b:c=0
f:if c==0{goto c
}
i= *_i32(a,uint32(l0)+76)
if uint32(i)<=2{goto g
}
d=0
h:if d!=0{goto i
}
j:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9110134,59,8568681)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j=0
Fn17930(m,57,104,j,j)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
c:t=Fn20545(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return t
e:c=b
goto f
g:l= *_i32(a,uint32(i<<2)+uint32(_consts[137]))
n= *_i32(a,uint32(l)+4)
d=n
goto h
i:o=Fn18915(m,c,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto c
}
goto j
a:return 0
}
func Fn20182(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
if l0!=0{goto c
}
d:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+20)
Fn18831(m,e,f,9120663,52)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h)+12)
m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18831(m,l0,416,9120663,54)
a=m.M
k=m.ExcPending
if k==0{goto d
}
a:return
}
func Fn20239(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,l,c,n int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b=Fn18826(m,88,9120612,68)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
d:c=0
e:n=m.G0
m.G0=n+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:h= *_i32(a,uint32(l0)+80)
i= *_i32(a,uint32(h)+20)
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto f
}
Fn18829(m,b,9120612,72)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto d
f:c=b
goto e
}
func Fn20378(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,k,g,h,c,i,l,n,d,o,p,q,r,j int32
var s,t,u int32
if l1==0{goto b
}
e= *_i32(a,uint32(l1))
if e==0{goto b
}
b=l1
f=e
d:k=Fn37990(m,8969189,f)
a=m.M
if k==0{goto e
}
g=b+20
h= *_i32(a,uint32(g))
if h!=0{b=g
f=h
goto d
}
b:c=0
f:if c==0{goto c
}
i= *_i32(a,uint32(l0)+76)
if uint32(i)<=2{goto g
}
d=0
h:if d!=0{goto i
}
j:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9110187,56,8568708)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j=0
Fn17930(m,57,104,j,j)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
c:t=Fn20545(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return t
e:c=b
goto f
g:l= *_i32(a,uint32(i<<2)+uint32(_consts[137]))
n= *_i32(a,uint32(l)+4)
d=n
goto h
i:o=Fn18915(m,c,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto c
}
goto j
a:return 0
}
func Fn20399(m*base.Module,l0 int32)int32{a:=m.M
var b,i,d,e,j,k,c,f,g,l,n,h int32
b=Fn18827(m,704,9134896,47)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if b!=0{*_i32(a,uint32(b)+112)=24424232
*_i32(a,uint32(b)+56)=0
*_i32(a,uint32(b)+64)=12
d=32
*_i32(a,uint32(b)+60)=d
e=1
*_i32(a,uint32(b)+68)=e
j=int32(*_u8(a,uint32(b)+80))
k=j|int32(uint32(base.I32_wrap_i64(int64(3)))>>3)&d|e
*_u8(a,uint32(b)+80)=uint8(k)
*_i32(a,uint32(b)+688)= -1
c=b+128
*_i32(a,uint32(c)+112)=24423836
*_i32(a,uint32(c)+56)=0
*_i32(a,uint32(c)+64)=16
f=32
*_i32(a,uint32(c)+60)=f
g=1
*_i32(a,uint32(c)+68)=g
l=int32(*_u8(a,uint32(c)+80))
n=l|int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&f|g
*_u8(a,uint32(c)+80)=uint8(n)
h=b
}else{h=0
}
return h
}
func Fn20482(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,e,i,f,g,c,j,k,l,n,h,o,p,q int32
if l0==0{goto b
}
d= *_i32(a,uint32(l0))
if d==0{goto b
}
b=l0
e=d
d:i=Fn37990(m,8407762,e)
a=m.M
if i==0{goto e
}
f=b+20
g= *_i32(a,uint32(f))
if g!=0{b=f
e=g
goto d
}
b:c=0
f:if c==0{goto c
}
j=Fn18897(m,c,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto c
}
Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9125554,194,8569499)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h=0
Fn17930(m,57,104,h,h)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
c:p=Fn20527(m,l0,l1,16,l2,l3,l4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return p
e:c=b
goto f
a:return 0
}
func Fn20555(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var e,f,b,c,g,h,a,i,d int32
if uint32(l3)<uint32(l5){goto b
}
e=Fn20556(m,l0,l1,l2,l4,l5)
f=m.ExcPending
if f!=0{goto a
}
if e!=0{d=1
goto c
}
b=102
c=279
d:Fn17928(m)
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9126856,c,8895812)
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
c=274
goto d
a:return 0
}
func Fn20706(m*base.Module,l0 int32)int32{a:=m.M
base.MemoryFill(m,l0+32,int32(0),int32(76))
*_i32(a,uint32(l0)+108)=28
*_i64(a,uint32(l0)+24)= -4685344894838272089
*_i64(a,uint32(l0)+16)=7518782744944446257
*_i64(a,uint32(l0)+8)= -644479594506691305
*_i64(a,uint32(l0))=3926247204440088280
return 1
}
func Fn20707(m*base.Module,l0 int32)int32{a:=m.M
var b int32
b=32
base.MemoryFill(m,l0+b,int32(0),int32(76))
*_i32(a,uint32(l0)+108)=b
*_i64(a,uint32(l0)+24)=6620516960021240235
*_i64(a,uint32(l0)+16)= -7276294671082564993
*_i64(a,uint32(l0)+8)= -6534734903820487822
*_i64(a,uint32(l0))= -4942790177982912921
return 1
}
func Fn20748(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
base.MemoryFill(m,l0+32,int32(0),int32(76))
*_i32(a,uint32(l0)+108)=24
*_i64(a,uint32(l0)+24)=6620516960021240235
*_i64(a,uint32(l0)+16)= -7276294671082564993
*_i64(a,uint32(l0)+8)= -6534734903820487822
*_i64(a,uint32(l0))= -4942790177982912921
return 1
}
func Fn20855(m*base.Module,l0 int32,l1 int64){h:=m.M
var a,b,c,d,e,f,g int64
a=56
b=65280
c=40
d=16711680
e=24
f=4278190080
g=8
*(*int64)(unsafe.Add(h,uint32(l0)+8))=l1<<(uint(a)%64)|l1&b<<(uint(c)%64)|(l1&d<<(uint(e)%64)|l1&f<<(uint(g)%64))|(int64(uint64(l1)>>(uint(g)%64))&f|int64(uint64(l1)>>(uint(e)%64))&d|(int64(uint64(l1)>>(uint(c)%64))&b|int64(uint64(l1)>>(uint(a)%64))))
return
}
func Fn20863(m*base.Module,l0 int32,l1 int64){h:=m.M
var a,b,c,d,e,f,g int64
a=56
b=65280
c=40
d=16711680
e=24
f=4278190080
g=8
*(*int64)(unsafe.Add(h,uint32(l0)+1))=l1<<(uint(a)%64)|l1&b<<(uint(c)%64)|(l1&d<<(uint(e)%64)|l1&f<<(uint(g)%64))|(int64(uint64(l1)>>(uint(g)%64))&f|int64(uint64(l1)>>(uint(e)%64))&d|(int64(uint64(l1)>>(uint(c)%64))&b|int64(uint64(l1)>>(uint(a)%64))))
return
}
func Fn21190(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,f,g,c,h,i int32
if l0==0{goto b
}
g= *_i32(a,uint32(l0)+72)
c=Fn18843(m,l0+9,g,9118415,800)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{goto c
}
*_i32(a,uint32(l1))=c
i= *_i32(a,uint32(l0)+72)
return i
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9118415,796,8678930)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,57,786690,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:return 0
}
func Fn21290(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,b,g,h,i,c,j,d,k int32
if l0==0{goto b
}
h= *_i32(a,uint32(l0)+144)
i= *_i32(a,uint32(h)+12)
c=i<<1
j= *_i32(a,uint32(l0)+128)
d=Fn18843(m,j,c,9118415,1042)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d==0{goto c
}
*_i32(a,uint32(l1))=d
return c
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9118415,1038,8678988)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b=0
Fn17930(m,57,786690,b,b)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
c:return 0
}
func Fn21465(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,e,f,a,g,c,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=l0
c:g= *(*int32)(unsafe.Add(b,uint32(a)))
switch g{case 0:goto a
default:case 10:goto d
}
a=a+8
goto c
b:base.Wasm_trap_unreachable()
for{}
e:i=m.G0
m.G0=i+32
return
a:goto e
d:c= *(*int32)(unsafe.Add(b,uint32(a+4)))
if c==0{goto a
}
m.T0[c].(func(*base.Module,int32))(m,l1)
b=m.M
h=m.ExcPending
if h==0{goto a
}
return
}
func Fn21503(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,d,c,h,e,i,j,k int32
b=Fn18827(m,12,9129513,53)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b: *_i32(a,uint32(b))=l1
if l1==0{goto d
}
g= *_i32(a,uint32(l1)+4)
d=g
e:c=Fn18405(m,d,l0,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{goto f
}
e=Fn18401(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+4)=e
Fn18407(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if e!=0{return b
}
f:Fn18829(m,b,9129513,70)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto c
d:d=0
goto e
}
func Fn21576(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j int32
var b int64
c= *_i32(a,uint32(l0))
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
if j==0{b=0
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
return
}
a:return
}
func Fn21603(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+16)
Fn18829(m,b,9121190,97)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+12)
Fn18831(m,d,e,9121190,99)
a=m.M
f=m.ExcPending
if f==0{*_i64(a,uint32(l0)+48)=1074790400
*_i64(a,uint32(l0)+40)=1
*_i64(a,uint32(l0)+32)=8
*_i64(a,uint32(l0)+24)=1048576
*_i32(a,uint32(l0)+8)=0
return
}
a:return
}
func Fn21613(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j int32
var b int64
c= *_i32(a,uint32(l0))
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
if j==0{b=0
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
return
}
a:return
}
func Fn21665(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var f,a,b,c,e,g,h int32
f=m.G0
a=f-16
m.G0=a
*(*int32)(unsafe.Add(d,uint32(a)+12))=0
if l2!=0{b=l2
c=a+12|3
for{*(*uint8)(unsafe.Add(d,uint32(c)))=uint8(b)
e=int32(uint32(b)>>8)
if e!=0{b=e
c=c-1
continue
}
break
break
}
}else{}
g=Fn21664(m,l0,l1,a+12,4)
d=m.M
h=m.ExcPending
if h!=0{return 0
}
m.G0=a+16
return g
}
func Fn21789(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,c,a,e,f,g,h int32
if l0==0{goto c
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=d
d:if l1&135==0{goto b
}
a=Fn18827(m,80,9121902,996)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a==0{goto b
}
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=c
f=Fn21790(m,a,l2)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto e
}
Fn21791(m,a)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
b:return 0
c:c=0
goto d
a:return 0
e:return a
}
func Fn21891(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,l,f,c,n,g,o,h,i,p,d,j,b,q,r,k int32
_=q
e=0
if l0==e{goto b
}
l= *_i32(a,uint32(l0)+4)
f=l
c:c=Fn20669(m,f,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c!=0{goto d
}
k=e
e:return k
b:f=0
goto c
a:return 0
d:g=Fn22822(m,l0,9072240)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g!=0{goto f
}
h=0
g:i=Fn22822(m,l0,9072202)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
if g!=0{goto h
}
j=2
i:b=0
q=Fn20668(m,c,h|base.B2i32(i!=d),base.B2i32(i==d)|j,b,b,b,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
k=c
goto e
f:h=2
goto g
h:j=d
goto i
}
func Fn22058(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
_=c
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
c=Fn18027(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn18832(m,l0+68,32)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18832(m,l0+4,32)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn18832(m,l0+36,32)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18832(m,l0+100,32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+132)= -1
i= *_i32(a,uint32(l0))
Fn18030(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,l0,9133449,91)
a=m.M
k=m.ExcPending
if k==0{goto c
}
a:return
}
func Fn22072(m*base.Module,l0 int32)int32{a:=m.M
var i,b,j,k,l,n,o,d,e,c,f,p,q,g,r,h int32
var s,t,u,v int32
i= *_i32(a,uint32(l0))
b=Fn22071(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b:k= *_i32(a,uint32(b)+4)
l= *_i32(a,uint32(l0)+4)
n=Fn18048(m,k,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto d
}
d=8
e=b+d
c=l0+d
f= *_i32(a,uint32(c)+4)
if f!=0{goto e
}
g=0
f: *_i32(a,uint32(e)+4)=g
r= *_i32(a,uint32(c))
*_i32(a,uint32(e))=r
h=1
g:if h!=0{return b
}
d:s= *_i32(a,uint32(b)+4)
Fn18030(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn20064(m,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn18829(m,b,9120041,61)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
e:p=Fn18033(m,f)
a=m.M
if p!=0{q= *_i32(a,uint32(c)+4)
g=q
goto f
}
h=0
goto g
}
func Fn22115(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,f,d int32
var g int64
if l1!=0{b=l1
}else{b=16
}
switch b-8{case 0,8:e= *_i32(a,uint32(l0)+44)
if e!=0{c=e
}else{c=16
}
*_i32(a,uint32(l0)+44)=c
f=1
if b==c{d=f
}else{*_i32(a,uint32(l0)+44)=b
g= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=g^238
d=f
}
default:d=0
}
return d
}
func Fn22141(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,f,g,h,b,d,i,j,k,e,l int32
c= *_i32(a,uint32(l1)+8)
if c!=0{goto b
}
b=0
c:d= *_i32(a,uint32(l1)+36)
if d!=0{goto d
}
e=b
e:l= *_i32(a,uint32(l2+e*20))
*_i32(a,uint32(l3))=base.B2i32(l==0)
return 1
f:return 0
b:f= *_i32(a,uint32(l0)+68)
g=Fn18902(m,c,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto f
}
b=1
goto c
a:return 0
d:i= *_i32(a,uint32(l0)+120)
j=Fn18902(m,d,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{e=b+1
goto e
}
return 0
}
func Fn22146(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+140)
if b==0{goto b
}
c= *_i32(a,uint32(b))
Fn18030(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(b)+4)
Fn18030(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(b)+8)
Fn18030(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+12)
Fn18028(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b)+16)
Fn18028(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn18836(m,b,144,9123900,686)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:Fn22139(m,l0)
a=m.M
o=m.ExcPending
if o==0{return
}
a:return
}
func Fn22158(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,g,d,h,i,e,j,f,k,l,a int32
c=0
g=m.G0
d=g-32
m.G0=d
if l0==c{a=c
goto a
}
h=Fn22152(m,l1,d)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(l0)))
if e!=0{goto d
}
c:f=Fn22153(m,l0,d)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *(*int32)(unsafe.Add(b,uint32(l0)))
if l==0{a=f
goto a
}
a=f
a:m.G0=d+32
return a
b:return 0
d:j= *(*int32)(unsafe.Add(b,uint32(e)))
if base.B2i32(j==1)==0{a=c
goto a
}
goto c
goto c
}
func Fn22165(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c int32
b=Fn18827(m,352,9129296,437)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b==0{return 0
}
*_i32(a,uint32(l0)+132)=111
*_i32(a,uint32(l0)+140)=b
c=2147483647
*_i32(a,uint32(l0)+92)=c
*_i64(a,uint32(l0)+84)=9223372034707292159
*_i32(a,uint32(l0)+76)=c
*_i32(a,uint32(l0)+68)=65536
return 1
}
func Fn22176(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,g,d,h,i,e,j,f,k,l,a int32
c=0
g=m.G0
d=g-32
m.G0=d
if l0==c{a=c
goto a
}
h=Fn22172(m,l1,d)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(l0)))
if e!=0{goto d
}
c:f=Fn22173(m,l0,d)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *(*int32)(unsafe.Add(b,uint32(l0)))
if l==0{a=f
goto a
}
a=f
a:m.G0=d+32
return a
b:return 0
d:j= *(*int32)(unsafe.Add(b,uint32(e)))
if base.B2i32(j==1)==0{a=c
goto a
}
goto c
goto c
}
func Fn22195(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c,e,f,g int32
b= *_i32(a,uint32(l0))
if b==0{goto b
}
d= *_i32(a,uint32(b))
if d!=1{return 0
}
b:c= *_i32(a,uint32(l0)+140)
Fn18832(m,c+16,64)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18832(m,c+80,64)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+136)=0
g= *_i32(a,uint32(l0))
if g==0{}
c:return 1
a:return 0
goto c
}
func Fn22197(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,g,d,h,i,e,j,f,k,l,a int32
c=0
g=m.G0
d=g-32
m.G0=d
if l0==c{a=c
goto a
}
h=Fn22193(m,l1,d)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(l0)))
if e!=0{goto d
}
c:f=Fn22194(m,l0,d)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *(*int32)(unsafe.Add(b,uint32(l0)))
if l==0{a=f
goto a
}
a=f
a:m.G0=d+32
return a
b:return 0
d:j= *(*int32)(unsafe.Add(b,uint32(e)))
if base.B2i32(j==1)==0{a=c
goto a
}
goto c
goto c
}
func Fn22385(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var c,a,e,d,f,g,h,i,j,k,l,b,n,o int32
c=0
a=Fn17984(m)
e=m.ExcPending
if e!=0{goto a
}
d=Fn18003(m,l0,9376737,0)
f=m.ExcPending
if f!=0{goto a
}
if a==0{b=c
goto b
}
if d==0{b=c
goto b
}
g=Fn17991(m,a,d)
h=m.ExcPending
if h!=0{goto a
}
if g==0{b=c
goto b
}
i=Fn17992(m,a,l1,l2)
j=m.ExcPending
if j!=0{goto a
}
if i==0{b=c
goto b
}
k=Fn17995(m,a,l3,64)
l=m.ExcPending
if l!=0{goto a
}
b=base.B2i32(k!=0)
b:Fn17985(m,a)
n=m.ExcPending
if n!=0{goto a
}
Fn17981(m,d)
o=m.ExcPending
if o==0{return b
}
a:return 0
}
func Fn22431(m*base.Module,l0 int32)int32{b:=m.M
var d,e,i,a,f,j,k,l,g,n,c,h int32
d=0
e=Fn22226(m,l0)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if e!=0{goto c
}
if l0==0{c=d
goto b
}
a=24512256
f=7
d:j= *(*int32)(unsafe.Add(b,uint32(a+4)))
k=Fn18072(m,l0,j)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto e
}
n= *(*int32)(unsafe.Add(b,uint32(a)))
c=n
b:h=c
f:return h
a:return 0
c:h=e
goto f
e:g=f-1
if g!=0{a=a+8
f=g
goto d
}
c=d
goto b
}
func Fn22544(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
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
Fn17929(m,9130118,208,8498580)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17930(m,57,122,8563699,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return 0
b:if l2!=0{goto c
}
f= *_i32(a,uint32(l0))
if f==0{goto c
}
g=Fn22545(m,l0,l3)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
c:i=Fn22541(m,l0,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
}
func Fn22576(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b= *_i32(a,uint32(l0)+328)
Fn17985(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+324)
Fn17981(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i64(a,uint32(l0)+324)=0
f= *_i32(a,uint32(l0)+8)
Fn17726(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+4)
Fn18829(m,h,9130214,348)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+336)
Fn18829(m,j,9130214,349)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn18829(m,l0,9130214,350)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
}
func Fn22592(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
if l0!=0{goto c
}
d:return
c:b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9131400,118)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+8)
if d!=1{goto e
}
b:Fn18829(m,l0,9131400,124)
a=m.M
k=m.ExcPending
if k==0{goto d
}
a:return
e:e= *_i32(a,uint32(l0)+16)
Fn17890(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+24)
Fn18829(m,g,9131400,121)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+20)
Fn18829(m,i,9131400,122)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn22982(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,d,g,h,i,c int32
b=int32(*_u16(a,uint32(l0)+16))
if b&2==0{goto b
}
e=int32(*_u8(a,uint32(l0)+18))
if e==1{f= *_i32(a,uint32(l0)+12)
return f
}
b:if b&16!=0{goto c
}
if b&1!=0{c=0
goto a
}
h=Fn22983(m,l0,1)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
c=h
a:return c
c:d= *_i32(a,uint32(l0)+12)
if b&1024==0{c=d
goto a
}
g= *_i32(a,uint32(l0))
return g+d
d:return 0
}
func Fn23008(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j,c,k,l,n,o int32
d=int32(*_u16(a,uint32(l0)+50))
if d==0{goto a
}
b:return
a:e=int32(*_u8(a,uint32(l0)+1))
f=e|2
*_u8(a,uint32(l0)+1)=uint8(f)
b= *_i32(a,uint32(l0)+116)
g= *_i32(a,uint32(b)+56)
h=int32(*_u16(a,uint32(b)+26))
i= *_i32(a,uint32(b)+64)
j=int32(*_u16(a,uint32(l0)+70))
c=i+j<<1
k=int32(*_u8(a,uint32(c)))
l=int32(*_u8(a,uint32(c)+1))
n= *_i32(a,uint32(b)+80)
m.T0[n].(func(*base.Module,int32,int32,int32))(m,b,g+h&(k<<8|l),l0+32)
a=m.M
o=m.ExcPending
if o==0{goto b
}
return
}
func Fn23136(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,b,c,d,e,f,g,j,k,l,h,n int32
i=m.G0
b=i-32
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[83]))
d= *(*int32)(unsafe.Add(a,_consts[138]))
if d==0{e=28255024
*(*int32)(unsafe.Add(a,_consts[138]))=e
f=e
}else{f=d
}
if uint32(c)<=76{g=c
}else{g=0
}
j=int32(*_u16(a,uint32(g<<1)+uint32(_consts[139])))
k= *_i32(a,uint32(f)+20)
l=Fn37851(m,j+26781896,k)
a=m.M
*_i32(a,uint32(b+16))=l
if l2!=0{h=l2
}else{h=9844351
}
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=l3
Fn22847(m,l0,8633691,b)
a=m.M
n=m.ExcPending
if n!=0{return
}
m.G0=b+32
return
}
func Fn23394(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,h,s,d,c,f,b,i,j,k,t,l,u,v,n,w int32
var x,y,z,o,A,B,C,D,E,F,G,H,e,g,I,p int32
var J,K,L,N,O int32
var q int64
r=m.G0
h=r-16
m.G0=h
s= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+4)=d
c=h+12
if uint32(d)<=uint32(l1){goto c
}
f= *_i32(a,uint32(l0))
b=f+l1
i=int32(*_u8(a,uint32(b)))
j=int32(uint32(i)>>4)
if uint32(i)<=191{e=j
g=1
goto b
}
switch j-12{case 0:goto d
case 1:goto e
case 2:goto f
default:}
o=l1+8
if uint32(d)<=uint32(o){goto g
}
A=int32(*_u8(a,uint32(b+1)))
if A!=0{goto h
}
B=int32(*_u8(a,uint32(b+2)))
if B!=0{goto i
}
C=int32(*_u8(a,uint32(b+3)))
if C!=0{goto j
}
D=int32(*_u8(a,uint32(b+4)))
if D!=0{goto k
}
E=int32(*_u8(a,uint32(o+f)))
F=int32(*_u8(a,uint32(b+6)))
G=int32(*_u8(a,uint32(b+5)))
H=int32(*_u8(a,uint32(b+7)))
e=E|(F<<16|G<<24|H<<8)
g=9
b:q=base.I64_extend_i32_u(g)+(base.I64_extend_i32_u(e)+base.I64_extend_i32_u(l1))
if uint64(base.I64_extend_i32_u(d))<uint64(q){goto l
}
m:p=e
n: *_i32(a,uint32(c))=p
a: *_i32(a,uint32(l0)+4)=s
J= *_i32(a,uint32(h)+12)
K= *_i32(a,uint32(l0)+40)
L=Fn23398(m,l0,l1,J+K)
a=m.M
N=m.ExcPending
if N!=0{goto o
}
O= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=L+O
m.G0=h+16
return
c: *_i32(a,uint32(c))=0
goto a
f:n=l1+4
if uint32(d)<=uint32(n){goto p
}
w=int32(*_u8(a,uint32(n+f)))
x=int32(*_u8(a,uint32(b+2)))
y=int32(*_u8(a,uint32(b+1)))
z=int32(*_u8(a,uint32(b+3)))
e=w|(x<<16|y<<24|z<<8)
g=5
goto b
e:l=l1+2
if uint32(d)<=uint32(l){goto q
}
u=int32(*_u8(a,uint32(l+f)))
v=int32(*_u8(a,uint32(b+1)))
e=u|v<<8
g=3
goto b
d:k=l1+1
if!(uint32(d)<=uint32(k)){t=int32(*_u8(a,uint32(k+f)))
e=t
g=2
goto b
}
*_i32(a,uint32(c))=0
goto a
q: *_i32(a,uint32(c))=0
goto a
p: *_i32(a,uint32(c))=0
goto a
g: *_i32(a,uint32(c))=0
goto a
h: *_i32(a,uint32(c))=0
goto a
i: *_i32(a,uint32(c))=0
goto a
j: *_i32(a,uint32(c))=0
goto a
k: *_i32(a,uint32(c))=0
goto a
l:I= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(d-I))<uint64(q){p=0
goto n
}
goto m
o:return
}
func Fn23455(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f int32
if l1!=0{goto b
}
e= *_i32(a,uint32(l0))
Fn23323(m,e,l2)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
a:return
b: *_i32(a,uint32(l1)+44)=l2
*_i32(a,uint32(l2)+72)=l1
b= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=b|16908288
if b&4==0{goto a
}
c=int32(*_u8(a,uint32(l2)+16))
if c==167{goto a
}
Fn22913(m,l0,8562304,0)
a=m.M
d=m.ExcPending
if d==0{return
}
c:return
}
func Fn23485(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var d,a,e,c,f,g,h,i,j int32
_=f
d= *(*int32)(unsafe.Add(b,uint32(l0)+120))
if d!=0{goto b
}
a=l0
c:e= *(*int32)(unsafe.Add(b,uint32(a)+92))
c=int32(1)<<(uint(l2)%32)
if e&c!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+92))=int32(int64(c)|int64(e))
if l2!=1{goto a
}
f=Fn22931(m,a)
b=m.M
g=m.ExcPending
if g!=0{goto d
}
a:h= *(*int32)(unsafe.Add(b,uint32(a)+88))
*(*int32)(unsafe.Add(b,uint32(a)+88))=int32(int64(h)|int64(c))
i=int32(*(*uint8)(unsafe.Add(b,uint32(a)+20)))
j=i|l1
*(*uint8)(unsafe.Add(b,uint32(a)+20))=uint8(j)
return
b:a=d
goto c
d:return
}
func Fn23486(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,g,d,h,i,j,c int32
var f int64
e=l1
b= *_i32(a,uint32(l0)+108)
g= *_i32(a,uint32(l0)+112)
if g<=b{d=0
h=Fn23055(m,l0,e,d,d,d)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
return h
}
*_i32(a,uint32(l0)+108)=b+1
j= *_i32(a,uint32(l0)+104)
c=j+b*20
f=0
*_i64(a,uint32(c)+1)=f
*_u8(a,uint32(c))=uint8(e)
*_i64(a,uint32(c)+9)=f
*_i32(a,uint32(c)+16)=0
return b
}
func Fn23495(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,f,d,g,h,i,b,e int32
_=g
c= *_i32(a,uint32(l0)+108)
f= *_i32(a,uint32(l0)+112)
if f<=c{d=0
g=Fn23055(m,l0,9,d,l1,d)
a=m.M
h=m.ExcPending
if h!=0{return
}
return
}
*_i32(a,uint32(l0)+108)=c+1
i= *_i32(a,uint32(l0)+104)
b=i+c*20
e=0
*_i32(a,uint32(b)+16)=e
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+8)=l1
*_i64(a,uint32(b))=9
return
}
func Fn23561(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var t,b,d,u,v,w,x,c,e,h,i,j,k,l,n,y int32
var z,A,o,p,B,q,f,C,r,s,D,E,F,G int32
var g int64
_=F
t=m.G0
b=t-32
m.G0=b
d= *_i32(a,uint32(l1)+24)
u=m.G0
v=m.G4
if u-v<65536{goto b
}
w=m.G0
m.G0=w-32
x= *_i32(a,uint32(d))
if 0<x{goto c
}
d:E=m.G0
m.G0=E+32
g=0
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
*_i64(a,uint32(b)+16)=g
*_i32(a,uint32(b)+24)=l3
*_i32(a,uint32(b)+8)=15626
*_i32(a,uint32(b)+4)=15659
F=Fn23505(m,b,l1)
a=m.M
G=m.ExcPending
if G!=0{goto e
}
m.G0=b+32
return
b:base.Wasm_trap_unreachable()
for{}
c:c=d+8
e=0
f:if l2==e{goto a
}
h= *_i32(a,uint32(c)+16)
i=int32(*_u16(a,uint32(c)+13))
if i&128!=0{goto g
}
h:k= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=k+1
l=2
n=4
*_i32(a,uint32(l3+h<<(uint(l)%32)+n))=k
y= *_i32(a,uint32(c)+16)
z= *_i32(a,uint32(l3+y<<(uint(l)%32)+n))
A=int32(*_u16(a,uint32(c)+13))
o=A
p=z
i: *_i32(a,uint32(c)+16)=p
if o&4==0{goto a
}
B= *_i32(a,uint32(c)+44)
q= *_i32(a,uint32(B))
if q==0{goto a
}
f=q
j:C= *_i32(a,uint32(f)+24)
Fn23729(m,l0,l3,C,-1)
a=m.M
r= *_i32(a,uint32(f)+44)
if r!=0{f=r
goto j
}
a:s=e+1
D= *_i32(a,uint32(d))
if s<D{c=c+48
e=s
goto f
}
goto d
g:j= *_i32(a,uint32(l3+h<<2+4))
if j!=0{o=i
p=j
goto i
}
goto h
e:return
}
func Fn23641(m*base.Module,l0 int32)int32{a:=m.M
var e,b,f,i,j,g,c,h,d,k,l int32
e= *_i32(a,uint32(l0)+4)
if e&532480==0{d=l0
goto a
}
b=l0
f=e
b:if f&524288!=0{goto c
}
j=int32(*_u8(a,uint32(b)))
if j!=114{d=b
goto a
}
g=b+12
d:c= *_i32(a,uint32(g))
h= *_i32(a,uint32(c)+4)
if h&532480!=0{b=c
f=h
goto b
}
d=c
a:k= *_i32(a,uint32(d)+8)
l=int32(*_u8(a,uint32(k)+4))
return base.B2i32(l==0)
c:i= *_i32(a,uint32(b)+20)
g=i+8
goto d
}
func Fn23648(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
c=m.G0
b=c-16
m.G0=b
d=int32(*_u8(a,uint32(l1)+7))
if d&64==0{goto b
}
c:f=int32(*_u8(a,uint32(l2)+6))
if f&8==0{goto d
}
e: *_i32(a,uint32(b))=l1
Fn22913(m,l0,9557081,b)
a=m.M
i=m.ExcPending
if i!=0{goto f
}
a:m.G0=b+16
return
b:e=int32(*_u8(a,uint32(l0)+22))
if e&32==0{goto a
}
goto c
d:g= *_i32(a,uint32(l0))
h=int32(*_u8(a,uint32(g)+32))
if h&128!=0{goto a
}
goto e
f:return
}
func Fn23798(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,b,h,i,j,k,l int32
c= *_i32(a,uint32(l0)+8)
d=int32(*_i16(a,uint32(c)+16))
if 0<=d{goto d
}
g= *_i32(a,uint32(c)+8)
b=g
e:if b==0{goto a
}
h=int32(*_u16(a,uint32(b)+16))
if h!=0{goto f
}
b:k= *_i32(a,uint32(b)+24)
if k==0{goto a
}
g:Fn22978(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
a:return
d:e=Fn23012(m,l0,0)
a=m.M
f=m.ExcPending
if f==0{b=e
goto e
}
c:return
f:Fn23002(m,l0,b)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
j=int32(*_u8(a,uint32(b)+17))
if j&144!=0{goto g
}
goto b
goto b
}
func Fn23836(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,b,h int32
var i,j int64
c= *_i32(a,uint32(l0)+8)
d=int32(*_i16(a,uint32(c)+16))
if 0<=d{goto c
}
g= *_i32(a,uint32(c)+8)
b=g
d:if l1!=0{goto e
}
a:if b==0{goto b
}
j= *_i64(a,uint32(b))
*_i64(a,uint32(b))=j+1
b:return
c:e=Fn23012(m,l0,8)
a=m.M
f=m.ExcPending
if f==0{b=e
goto d
}
return
e:h= *_i32(a,uint32(l2))
i=int64(*_u16(a,uint32(h)+16))
if base.I32_wrap_i64(int64(base.Ui64(int64(6148914691236517205))>>(uint(i)%64)))&1==0{goto b
}
goto a
goto a
}
func Fn23838(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,b,h int32
var i,j int64
c= *_i32(a,uint32(l0)+8)
d=int32(*_i16(a,uint32(c)+16))
if 0<=d{goto c
}
g= *_i32(a,uint32(c)+8)
b=g
d:if l1!=0{goto e
}
a:if b==0{goto b
}
j= *_i64(a,uint32(b))
*_i64(a,uint32(b))=j-1
b:return
c:e=Fn23012(m,l0,8)
a=m.M
f=m.ExcPending
if f==0{b=e
goto d
}
return
e:h= *_i32(a,uint32(l2))
i=int64(*_u16(a,uint32(h)+16))
if base.I32_wrap_i64(int64(base.Ui64(int64(6148914691236517205))>>(uint(i)%64)))&1==0{goto b
}
goto a
goto a
}
func Fn23889(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,e,f,g,h,b,i,j,k,d,l,n,o int32
c= *_i32(a,uint32(l0)+8)
e=int32(*_i16(a,uint32(c)+16))
if 0<=e{goto b
}
h= *_i32(a,uint32(c)+8)
b=h
c:if b!=0{goto d
}
e:return
b:f=Fn23012(m,l0,8)
a=m.M
g=m.ExcPending
if g==0{b=f
goto c
}
a:return
d:i= *_i32(a,uint32(b))
Fn22976(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l2))
d=Fn22988(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b))=d
if d!=0{o= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=o+1
goto e
}
Fn22993(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
}
func Fn24074(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var g,h,i,b,j,c,k,d,l,e,f,n int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
b= *_i32(a,uint32(l1)+40)
j= *_i32(a,uint32(b)+16)
c=m.T0[j].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,b,l2,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c!=0{e=c
goto b
}
d=Fn24082(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d!=0{e=d
goto b
}
f=0
d:n=m.G0
m.G0=n+32
return f
c:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(l1)+8)=0
f=e
goto d
a:return 0
}
func Fn24162(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,b,d,h,c,e,i,f int32
g=m.G0
b=g-16
m.G0=b
d=Fn24163(m,l0,l1,l2,b+12)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
if d==0{c=0
*_i32(a,uint32(l3))=c
*_i32(a,uint32(l4))=c
e= *_i32(a,uint32(l2))
i= *_i32(a,uint32(b)+12)
if e!=0{f=e+i
}else{f=c
}
*_i32(a,uint32(l2)+4)=f
Fn24164(m,l0,l2,l3,l4)
a=m.M
}else{}
m.G0=b+16
return d
}
func Fn24195(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{b:=m.M
var c,d,e,a,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)+8))=l7
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0+20
f= *(*int32)(unsafe.Add(b,uint32(l0)+16))
g= *(*int32)(unsafe.Add(b,uint32(l0)+12))
h=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,f,a+4,l2,l3,l4,l5,l6,15725)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
m.G0=a+16
return h
}
}
func Fn24308(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,g,b,h,c,i int32
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
g= *(*int32)(unsafe.Add(a,_consts[140]))
b=m.T0[g].(func(*base.Module,int32,int32)int32)(m,1,20)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
if b==0{*_i32(a,uint32(l0))=b
c=27
}else{*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b))=l1
*_i32(a,uint32(l0))=b
c=0
}
i=m.G0
m.G0=i+32
return c
}
}
func Fn24321(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,e,c,g,h,i,j,k,d int32
f=m.G0
b=f-16
m.G0=b
e=48
if l1==0{d=e
goto a
}
c= *_i32(a,uint32(l1)+192)
if c==0{d=e
goto a
}
*_i32(a,uint32(b)+12)=0
g= *_i32(a,uint32(c))
h= *_i32(a,uint32(g)+52)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,l0,8,b+12,l3)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(b)+12)
*_u8(a,uint32(l2))=uint8(base.B2i32(k!=0))
d=i
a:m.G0=b+16
return d
b:return 0
}
func Fn24336(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,c,b,j,d,e,f,k,g,h int32
if 1<uint32(l1){goto a
}
i= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(i+l1<<2)+192)
if c!=0{goto b
}
c:h=0
d:return h
a:return 43
b:b=c
e:j= *_i32(a,uint32(b))
d= *_i32(a,uint32(j)+40)
if d!=16107{goto f
}
g:g= *_i32(a,uint32(b)+4)
if g!=0{b=g
goto e
}
goto c
f:e=0
f=m.T0[d].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b,l0,258,e,e)
a=m.M
k=m.ExcPending
if k!=0{goto h
}
if f!=0{h=f
goto d
}
goto g
h:return 0
}
func Fn24342(m*base.Module,l0 int32)int32{f:=m.M
var b,c,g,d,e,h,i,a int32
b=0
if l0==b{a=b
goto a
}
c= *(*int32)(unsafe.Add(f,uint32(l0)+20))
if c==0{a=b
goto a
}
g=int32(*(*uint16)(unsafe.Add(f,uint32(c)+84)))
if g==0{a=b
goto a
}
d=c+86
e=g-1
b:h=int32(*(*uint16)(unsafe.Add(f,uint32(d))))
i=base.B2i32(16383<uint32(h))
if 16383<uint32(h){a=i
goto a
}
if e!=0{d=d+2
e=e-1
goto b
}
a=i
a:return a
}
func Fn24489(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,c,g,h,d,i int32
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
c: *_i32(a,uint32(b)+12)=l2
h= *_i32(a,uint32(l0)+2064)
d=0
Fn24490(m,l0,h,d,d,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
a:m.G0=b+16
return
b:g= *_i32(a,uint32(c)+4)
if g<=0{goto a
}
goto c
d:return
}
func Fn24513(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,b,c,g,h int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
c= *_i32(a,uint32(l0))
if c==0{goto a
}
m.T0[c].(func(*base.Module,int32))(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a: *_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=l3
h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn24622(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,e,b,j,k,f,c,l,n,o,p,d,q int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
e= *_i32(a,uint32(l0)+8)
if e==0{goto a
}
b= *_i32(a,uint32(e+8))
if b==0{goto d
}
j= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(b)+12)
f=base.B2i32(uint32(k)<=uint32(j))
e:if f!=0{goto a
}
d=1
b:q=m.G0
m.G0=q+32
return d
c:base.Wasm_trap_unreachable()
for{}
a:c= *_i32(a,uint32(l0)+4)
if c==0{goto f
}
l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+28)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
p=m.ExcPending
if p!=0{goto g
}
d=o
goto b
d:f=1
goto e
f:d=0
goto b
g:return 0
}
func Fn24647(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,e,f,c,g,h,i,j,k,l,n int32
_=j
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+8)
if uint32(l3)<=101{goto b
}
c=8646096
c: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=l3
Fn24486(m,l1,9519842,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(e))
i= *_i32(a,uint32(l2)+140)
j=Fn25526(m,h,i,5)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=int32(*_u8(a,uint32(l2)+144))
n=l|6
*_u8(a,uint32(l2)+144)=uint8(n)
m.G0=b+16
return
b:f= *_i32(a,uint32(l3<<2)+uint32(_consts[141]))
c=f
goto c
a:return
}
func Fn24705(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,e,c,h,i,f,j,k,l,d int32
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
e=27
c=Fn24728(m,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{d=e
goto b
}
i= *_i32(a,uint32(l0))
f=Fn25067(m,i,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if f!=0{goto c
}
k= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=e
b:m.G0=b+16
return d
a:return 0
c: *_i32(a,uint32(l0))=f
d=0
goto b
}
func Fn24757(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,h,i,j,e,d,c,k,l,n,o int32
f=m.G0
b=f-16
m.G0=b
g=Fn24345(m,b+8,l0,10,b+4)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if l0==0{goto c
}
if g==0{goto c
}
i=Fn24756(m,l0,1000,0,1)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
*_i32(a,uint32(b)+4)=i
c:e=b+8
d=int32(*_u16(a,uint32(e)+4))
if d==0{goto a
}
c= *_i32(a,uint32(e))
if c==0{goto a
}
k= *_i32(a,uint32(c))
if k!=764702{goto a
}
l=int32(*_u16(a,uint32(c)+84))
if uint32(l)<uint32(d){goto a
}
n=d-1
*_u16(a,uint32(c)+84)=uint16(n)
a:o= *_i32(a,uint32(b)+4)
m.G0=b+16
return o
b:return 0
}
func Fn24825(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,j,k,c,d,l int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *(*int32)(unsafe.Add(a,_consts[140]))
b=m.T0[h].(func(*base.Module,int32,int32)int32)(m,1,16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+8)= -1
j=Fn24522(m,l0,8398663,b,16298)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto d
}
c=0
e:d=c
f:l=m.G0
m.G0=l+32
return d
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:d=27
goto f
d:c=27
goto e
}
func Fn24878(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,g,f,h,b int32
c=1
d=int32(*_u8(a,uint32(l0)))
if 9<uint32((d-48)&255){b=c
}else{e=int32(*_u8(a,uint32(l0)+1))
if 9<uint32((e-48)&255){b=c
}else{g=int32(*_u8(a,uint32(d)+uint32(_consts[143])))
f=15
h=int32(*_u8(a,uint32(e)+uint32(_consts[143])))
*_i32(a,uint32(l1))=g&f*10+h&f
b=0
}
}
return b
}
func Fn24931(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l2)+4)
f= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l2)+4)=0
h= *_i32(a,uint32(l2)+8)
i= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[i].(func(*base.Module,int32))(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l2)+8)=0
k= *(*int32)(unsafe.Add(a,_consts[142]))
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
func Fn24957(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int32){a:=m.M
var b,c int64
var d,e int32
*_i64(a,uint32(l0)+16)=l1
*_i64(a,uint32(l0))=l1
*_i64(a,uint32(l0)+48)=0
*_i64(a,uint32(l0)+32)=1000000
*_i64(a,uint32(l0)+24)=l2
*_i64(a,uint32(l0)+8)=l2
*_i64(a,uint32(l0)+40)=l1
b= *_i64(a,uint32(l3))
*_i64(a,uint32(l0)+56)=b
c= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(l0)+64)=c
d=int32(*_u8(a,uint32(l0)+72))
e=d&254
*_u8(a,uint32(l0)+72)=uint8(e)
return
}
func Fn25039(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,c,b,j,k,d,l,e,f,n int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
c= *_i32(a,uint32(l0)+208)
if c==0{goto c
}
b=c
d:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+32)
d=m.T0[k].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
if d==0{goto f
}
a:f=d
g:n=m.G0
m.G0=n+32
return f
b:base.Wasm_trap_unreachable()
for{}
c:f=0
goto g
e:return 0
f:e= *_i32(a,uint32(b)+4)
if e!=0{b=e
goto d
}
goto a
goto a
}
func Fn25070(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,c,g,h,i,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0!=0{goto c
}
d:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b=l0
e:c= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(b))
h= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[h].(func(*base.Module,int32))(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b))=0
j= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c!=0{b=c
goto e
}
goto d
a:return
}
func Fn25071(m*base.Module,l0 int32)int32{j:=m.M
var d,e,b,c,f,g,h,i,a int32
d=1
if l0==0{a=d
goto a
}
e=Fn37997(m,l0)
j=m.M
if e==0{a=d
goto a
}
b=l0
c=e-1
b:f=int32(*(*int8)(unsafe.Add(j,uint32(b))))
g=0
h=base.B2i32(g<=f)
if f<g{a=h
goto a
}
i=1
if c!=0{b=b+i
c=c-i
goto b
}
a=h
a:return a
}
func Fn25094(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+8)=0
k=m.G0
m.G0=k+32
return
b:base.Wasm_trap_unreachable()
for{}
c:Fn24796(m,b+36)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn24664(m,b+40)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn24276(m,b+4)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j==0{goto d
}
a:return
}
func Fn25108(m*base.Module,l0 int32,l1 int32)int32{j:=m.M
var e,a,b,f,g,h,c,i,d int32
e=0
if l0==e{goto a
}
if l1==0{goto a
}
a=l0
b=l1
f=e
c:g=int32(*(*uint8)(unsafe.Add(j,uint32(b))))
h=int32(*(*uint8)(unsafe.Add(j,uint32(a))))
c=f|base.I32_extend8_s(g^h)
if h==0{d=c
goto b
}
i=1
if g!=0{a=a+i
b=b+i
f=c
goto c
}
d=c
b:return d
a:d=base.B2i32(l0|l1!=0)
goto b
}
func Fn25162(m*base.Module,l0 int32){a:=m.M
var b int64
var c int32
*_i32(a,uint32(l0)+60)=0
b=0
*_i64(a,uint32(l0)+52)=b
*_i64(a,uint32(l0)+44)=b
*_i64(a,uint32(l0)+36)=b
*_i64(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
c=3
*_u8(a,uint32(l0)+62)=uint8(c)
*_i32(a,uint32(l0)+8)=l0+52
*_i32(a,uint32(l0)+4)=l0+44
*_i32(a,uint32(l0))=l0+12
return
}
func Fn25170(m*base.Module,l0 int32){a:=m.M
var d,c,e,f,g int32
var b int64
d= *_i32(a,uint32(l0))
if d!=0{goto a
}
b:b=0
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
return
a:c=d
c:e= *_i32(a,uint32(c))
f= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[f].(func(*base.Module,int32))(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
if e!=0{c=e
goto c
}
goto b
d:return
}
func Fn25316(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=l1
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+48)
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(k)+36)=f
l=m.G0
m.G0=l+32
return i
}
}
func Fn25348(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l1)+28)
i= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[i].(func(*base.Module,int32))(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l1)+20)
l= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[l].(func(*base.Module,int32))(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[o].(func(*base.Module,int32))(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=m.G0
m.G0=q+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn25349(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p int32
if l0!=0{goto b
}
c:return
b:b=l0+36
c= *_i32(a,uint32(b))
if c!=0{goto d
}
e= *_i32(a,uint32(l0))
f= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+28)
i= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[i].(func(*base.Module,int32))(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+20)
l= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[l].(func(*base.Module,int32))(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[o].(func(*base.Module,int32))(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto c
d:Fn24677(m,b)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn25362(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l2))
f= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l2))=0
Fn25153(m,l2+20)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn25153(m,l2+4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[j].(func(*base.Module,int32))(m,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn25402(m*base.Module,l0 int32)int32{b:=m.M
var e,g,a,c,h,f,i,j,d int32
e=0
g=m.G0
a=g-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+16))=e
c=Fn14043(m,l0,3,a+16)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if c<0{goto c
}
if c&4!=0{d=e
goto b
}
f=4
*(*int32)(unsafe.Add(b,uint32(a)))=c|f
i=Fn14043(m,l0,f,a)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
d=i
b:m.G0=a+32
return d
a:return 0
c:d= -1
goto b
}
func Fn25425(m*base.Module,l0 int32){a:=m.M
var s,b,f,e,t,d,u,g,h,i,v,w,x,c,y,z int32
var A,j int32
var k,l,n,B,C,o,p,q,D,r int64
_=y
s=m.G0
b=s-32
m.G0=b
f=16
e=b+f
t=m.G0
d=t-f
m.G0=d
u= *(*int32)(unsafe.Add(a,_consts[144]))
g=Fn37745(m,u,1,d+8)
a=m.M
if g!=0{*(*int32)(unsafe.Add(a,_consts[83]))=g
i= -1
}else{h=0
*_i32(a,uint32(e)+12)=h
k= *_i64(a,uint32(d)+8)
l=1000000000
n=base.I64_div_u_s(k,l)
*_i64(a,uint32(e))=n
B=k-n*l
*_u32(a,uint32(e)+8)=uint32(B)
i=h
}
m.G0=d+16
if i==0{C= *_i64(a,uint32(b)+16)
v= *_i32(a,uint32(b)+24)
w=base.I32_div_s(v,int32(1000))
r=C
j=w
}else{x=m.G0
c=x-16
m.G0=c
if b!=0{*_i64(a,uint32(c)+8)=0
y=Fn37745(m,0,1000,c+8)
a=m.M
o= *_i64(a,uint32(c)+8)
p=1000000000
q=base.I64_div_u_s(o,p)
*_i64(a,uint32(b))=q
z=base.I32_div_u_s(base.I32_wrap_i64(o-q*p),int32(1000))
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(z)
}else{}
m.G0=c+16
D= *_i64(a,uint32(b))
A= *_i32(a,uint32(b)+8)
r=D
j=A
}
*_i32(a,uint32(l0)+8)=j
*_i64(a,uint32(l0))=r
m.G0=b+32
return
}
func Fn25426(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var c,d,b int64
var e,f,g int32
c= *_i64(a,uint32(l0))
d= *_i64(a,uint32(l1))
b=c-d
if 9223372036854774<b{return 9223372036854775807
}
if b< -9223372036854774{return int64(-9223372036854775807-1)
}
e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l1)+8)
g=base.I32_div_s(e-f,int32(1000))
return base.I64_extend_i32_s(g)+b*1000
}
func Fn25427(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var c,d,b,e,f int64
c= *_i64(a,uint32(l0))
d= *_i64(a,uint32(l1))
b=c-d
if 9223372036853<b{return 9223372036854775807
}
if b< -9223372036853{return int64(-9223372036854775807-1)
}
e=int64(*_i32(a,uint32(l0)+8))
f=int64(*_i32(a,uint32(l1)+8))
return e+b*1000000-f
}
func Fn25475(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,c,d,h,i,j,b int32
e=int32(*_u8(a,uint32(l0)+1624))
if e&1!=0{b=0
goto a
}
f= *_i32(a,uint32(l0)+1500)
*_i32(a,uint32(l0)+492)=15
if l2!=0{goto b
}
c=0
c:d=Fn25474(m,l0,f,l1,l2,c,1)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
if d!=0{b=d
goto a
}
i=int32(*_u8(a,uint32(l0)+1624))
j=i|1
*_u8(a,uint32(l0)+1624)=uint8(j)
b=0
a:return b
b:g=Fn37997(m,l2)
a=m.M
c=g
goto c
d:return 0
}
func Fn25518(m*base.Module,l0 int32)int32{a:=m.M
var e,c,f,g,h,d,i,j,k,b int32
e=int32(*_u8(a,uint32(l0)+1624))
if e&2!=0{b=0
goto a
}
c=1
f= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+1452)
if f!=g{b=c
goto a
}
h=int32(*_u8(a,uint32(l0)+1623))
d=int32(*_u8(a,uint32(l0)+1624))
if h|d&8!=0{goto b
}
i= *_i32(a,uint32(l0)+56)
if i==0{goto b
}
j= *_i32(a,uint32(l0)+1548)
k= *_i32(a,uint32(l0)+1432)
if uint32(k)<uint32(j){b=c
goto a
}
b:b=base.B2i32(d&12==0)
a:return b
}
func Fn25668(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
if l1==0{goto a
}
b= *_i32(a,uint32(l1))
if b==0{goto a
}
f= *_i32(a,uint32(b)+8)
Fn18030(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(l0)+12)
m.T0[i].(func(*base.Module,int32,int32))(m,h,l0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
*_i32(a,uint32(l1))=0
a:k=m.G0
m.G0=k+32
return 0
c:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn25674(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,e,f,d,g,h int32
b= *_i32(a,uint32(l5))
c= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+4)=l4
*_i32(a,uint32(b))=l3
e=Fn14998(m,b,1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto b
}
d= *_i32(a,uint32(b)+16)
if d!=0{*_i32(a,uint32(l2))=c-d
return 0
}
b:g=Fn25714(m,l0,-29,8911354)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
}
func Fn25676(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,l,c,n int32
_,_=g,i
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l2))
if b!=0{goto c
}
d:c=0
*_i32(a,uint32(l2))=c
n=m.G0
m.G0=n+32
return c
b:base.Wasm_trap_unreachable()
for{}
c:if l1!=0{goto e
}
i=Fn15010(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f:k= *_i32(a,uint32(l0)+12)
m.T0[k].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto d
e:g=Fn14995(m,b)
a=m.M
h=m.ExcPending
if h==0{goto f
}
a:return 0
}
func Fn25717(m*base.Module,l0 int32)int64{i:=m.M
var a,b,c,d,e,f,g,h int64
a= *(*int64)(unsafe.Add(i,uint32(l0)))
b=56
c=65280
d=40
e=16711680
f=24
g=4278190080
h=8
return a<<(uint(b)%64)|a&c<<(uint(d)%64)|(a&e<<(uint(f)%64)|a&g<<(uint(h)%64))|(int64(uint64(a)>>(uint(h)%64))&g|int64(uint64(a)>>(uint(f)%64))&e|(int64(uint64(a)>>(uint(d)%64))&c|int64(uint64(a)>>(uint(b)%64))))
}
func Fn25799(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var i,u,g,l,n,o,j,a,b,v,p,q,h,r,e,s int32
var c,f,t,w,x,k int32
i=0
u=m.G0
g=u-16
m.G0=g
*(*int32)(unsafe.Add(d,uint32(g)+12))=i
*(*int32)(unsafe.Add(d,uint32(g)+8))=i
l=g+12
n=g+8
o= *(*int32)(unsafe.Add(d,uint32(l)))
j= *(*int32)(unsafe.Add(d,uint32(n)))
if uint32(l1)<=uint32(j){c=o
f=j
goto a
}
a=o
b=j
e:v=int32(*(*uint8)(unsafe.Add(d,uint32(l0+b))))
p=v-43
q=p&255
if 58<uint32(q){c=a
f=b
goto a
}
if base.I32_wrap_i64(int64(base.Ui64(int64(288230376218853357))>>(uint(base.I64_extend_i32_u(p))%64)))&1==0{c=a
f=b
goto a
}
h=int32(*(*uint16)(unsafe.Add(d,uint32(q<<1)+uint32(_consts[145]))))
switch h&60|a&3-4{case 0:goto f
default:c=a
f=b
case 2:goto g
case 4:goto h
case 5:goto i
case 6:goto j
case 12:goto k
case 28:goto l
case 29:goto m
}
a: *(*int32)(unsafe.Add(d,uint32(n)))=f
*(*int32)(unsafe.Add(d,uint32(l)))=c
if int32(uint32(c)>>3)&1==0{k=i
goto c
}
t= *(*int32)(unsafe.Add(d,uint32(g)+8))
if l1!=t{goto n
}
d:x= *(*int32)(unsafe.Add(d,uint32(g)+12))
k=x
c:m.G0=g+16
return k
o:c=e
f=l1
goto a
b:s=b+1
if l1!=s{a=e
b=s
goto e
}
goto o
j:e=a|72
goto b
g:if a&60!=0{c=a
f=b
goto a
}
e=a|4
goto b
m:if a&8==0{c=a
f=b
goto a
}
e=a&448|2
goto b
i:e=a|h|64
goto b
l:if a&8==0{c=a
f=b
goto a
}
e=a&448|2
goto b
h:if a&16!=0{goto p
}
r=a
q:e=r|h|64
goto b
k:if a&16!=0{c=a
f=b
goto a
}
if a&8!=0{e=a|h
goto b
}
e=a&448|h|1
goto b
f:if a&60!=0{c=a
f=b
goto a
}
e=a|h
goto b
p:r=a&384|17
goto q
n:w=int32(*(*uint8)(unsafe.Add(d,uint32(l0+t))))
if w!=0{k=i
goto c
}
goto d
goto d
}
func Fn25813(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,H,I,b,J,c,i,K,L,N,u,f,o,v,j,O int32
var P,w,Q,R,g,p,x,k,S,T,y,U,V,h,z,l int32
var W,X,A,Y,B,Z,e,q,aa,ab,d,r,C,s,D,E int32
var t,n,ac,F,ad,ae int32
G=m.G0
H=m.G4
if G-H<65536{goto g
}
I=m.G0
b=I-224
m.G0=b
if l0==0{goto h
}
c= *_i32(a,uint32(l0)+388)
i=int32(uint32(c)>>24)
if base.B2i32(4294967238<=uint32(i-123))&base.B2i32(5<uint32(i-91))==0{goto i
}
u=i
f=1
j: *_u8(a,uint32(b))=uint8(u)
o=int32(uint32(c)>>16)
v=o&255
if uint32(v-123)<4294967238{goto c
}
if uint32(v-91)<6{goto c
}
*_u8(a,uint32(b+f))=uint8(o)
g=f+1
k:p=int32(uint32(c)>>8)
x=p&255
if uint32(x-123)<4294967238{goto d
}
if uint32(x-91)<6{goto d
}
*_u8(a,uint32(b+g))=uint8(p)
h=g+1
l:z=c&255
if uint32(z-123)<4294967238{goto e
}
if uint32(z-91)<6{goto e
}
*_u8(a,uint32(b+h))=uint8(c)
e=h+1
m:q=e+b
if l1==0{goto n
}
ab=8250
*_u16(a,uint32(q))=uint16(ab)
d= -195
o:r=d+l1
C=int32(*_u8(a,uint32(r+195)))
if C==0{goto p
}
s=d+q
*_u8(a,uint32(s+197))=uint8(C)
D=int32(*_u8(a,uint32(r+196)))
if D==0{goto q
}
*_u8(a,uint32(s+198))=uint8(D)
E=int32(*_u8(a,uint32(r+197)))
if E==0{goto r
}
*_u8(a,uint32(s+199))=uint8(E)
t=d+3
if t!=0{d=t
goto o
}
n=t+e+197
a:ac=0
*_u8(a,uint32(n+b))=uint8(ac)
s:F= *_i32(a,uint32(l0)+180)
if F!=0{goto t
}
Fn25809(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto f
}
b:m.G0=b+224
return
g:base.Wasm_trap_unreachable()
for{}
h:Fn25809(m,l1)
a=m.M
J=m.ExcPending
if J==0{goto b
}
f:return
i:K=93
*_u8(a,uint32(b+3))=uint8(K)
L=int32(*_u8(a,uint32(i&15)+uint32(_consts[146])))
*_u8(a,uint32(b+2))=uint8(L)
N=int32(*_u8(a,uint32(int32(uint32(c)>>28))+uint32(_consts[146])))
*_u8(a,uint32(b+1))=uint8(N)
u=91
f=4
goto j
c:j=b+f
O=91
*_u8(a,uint32(j))=uint8(O)
P=93
*_u8(a,uint32(j+3))=uint8(P)
w=15
Q=int32(*_u8(a,uint32(o&w)+uint32(_consts[146])))
*_u8(a,uint32(j+2))=uint8(Q)
R=int32(*_u8(a,uint32(int32(uint32(c)>>20)&w)+uint32(_consts[146])))
*_u8(a,uint32(j+1))=uint8(R)
g=f+4
goto k
d:k=b+g
S=91
*_u8(a,uint32(k))=uint8(S)
T=93
*_u8(a,uint32(k+3))=uint8(T)
y=15
U=int32(*_u8(a,uint32(p&y)+uint32(_consts[146])))
*_u8(a,uint32(k+2))=uint8(U)
V=int32(*_u8(a,uint32(int32(uint32(c)>>12)&y)+uint32(_consts[146])))
*_u8(a,uint32(k+1))=uint8(V)
h=g+4
goto l
e:l=b+h
W=91
*_u8(a,uint32(l))=uint8(W)
X=93
*_u8(a,uint32(l+3))=uint8(X)
A=15
Y=int32(*_u8(a,uint32(c&A)+uint32(_consts[146])))
*_u8(a,uint32(l+2))=uint8(Y)
B=4
Z=int32(*_u8(a,uint32(int32(uint32(c)>>(uint(B)%32))&A)+uint32(_consts[146])))
*_u8(a,uint32(l+1))=uint8(Z)
e=h+B
goto m
n:aa=0
*_u8(a,uint32(q))=uint8(aa)
goto s
p:n=d+e+197
goto a
r:n=d+e+199
goto a
q:n=d+e+198
goto a
t:m.T0[F].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto f
}
goto b
goto b
}
func Fn25815(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
f=int32(*_u8(a,uint32(l0)+222))
if f&64!=0{goto d
}
Fn25806(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
b:j=m.G0
m.G0=j+32
return
d:b= *_i32(a,uint32(l0)+180)
if b!=0{goto e
}
Fn25809(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
e:m.T0[b].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
}
func Fn25948(m*base.Module,l0 int32){a:=m.M
var h,b,c,i,d,j,k,e,l,f int32
var g int64
h= *_i32(a,uint32(l0)+8)
if h!=0{b=4
c=0
for{i= *_i32(a,uint32(l0))
d=i+b
j= *_i32(a,uint32(d-4))
Fn38023(m,j)
a=m.M
k= *_i32(a,uint32(d))
Fn38023(m,k)
a=m.M
e=c+1
l= *_i32(a,uint32(l0)+8)
if uint32(e)<uint32(l){b=b+8
c=e
continue
}
break
break
}
}else{}
*_i32(a,uint32(l0)+8)=0
f= *_i32(a,uint32(l0))
if f!=0{Fn38023(m,f)
a=m.M
}else{}
g=0
*_i64(a,uint32(l0)+8)=g
*_i64(a,uint32(l0))=g
Fn38023(m,l0)
a=m.M
return
}
func Fn25959(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,f,g,c int32
d=0
*_i32(a,uint32(l2))=d
if uint32(l1)<5{goto b
}
b=d
c:e=l0+b
f= *_i32(a,uint32(e))
if f==704662861{goto a
}
g= *_i32(a,uint32(e))
if g==2771273{goto a
}
c=b+1
*_i32(a,uint32(l2))=c
if c!=l1-4{b=c
goto c
}
return 17
b:return 17
a:return 0
}
func Fn26077(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,e,h,i,c,d,j,f,g,o,p,k,b,q,r,s int32
var t,l,u,v int32
n=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(l1))=uint8(n)
e=l2-1
if 3<=l2{h=1
i=e& -2>>(uint(h)%32)
if 0<i{c=l0
d=l1+h
j=i
for{f=1
g=c+f
o=int32(*_u8(a,uint32(g)))
p=int32(*_u8(a,uint32(c)))
k=3
b=2
q=int32(uint32(o+p*k+b)>>(uint(b)%32))
*_u8(a,uint32(d))=uint8(q)
r=int32(*_u8(a,uint32(c)))
s=int32(*_u8(a,uint32(g)))
t=int32(uint32(r+s*k+b)>>(uint(b)%32))
*_u8(a,uint32(d+f))=uint8(t)
l=j-f
if l!=0{c=g
d=d+b
j=l
continue
}
break
break
}
}else{}
}else{}
u=base.I32_div_s(e,int32(2))
v=int32(*_u8(a,uint32(l0+u)))
*_u8(a,uint32(l1+e))=uint8(v)
return
}
func Fn26107(m*base.Module,l0 int32){a:=m.M
var e,g,b,c,f,h,d,i int32
e=0
if l0!=0{g= *_i32(a,uint32(l0)+4)
if g==0{}else{b=e
c=e
for{f= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0))
if uint32(h)<=uint32(b){break
}
d= *_i32(a,uint32(f+c))
if d!=0{i= *_i32(a,uint32(d)+4)
Fn38023(m,i)
a=m.M
Fn38023(m,d)
a=m.M
}else{}
b=b+1
c=c+4
continue
break
}
Fn38023(m,f)
a=m.M
}
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn26144(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,g,h,i,c,d,e,f int32
b=l1+l2<<2
g= *_i32(a,uint32(b)+uint32(_consts[147]))
h= *_i32(a,uint32(b)+uint32(_consts[148]))
*_i32(a,uint32(l0)+16)=l2
i= *_i32(a,uint32(l1)+uint32(_consts[149]))
c= *_i32(a,uint32(i)+36)
*_i32(a,uint32(l0))=h<<(uint(c)%32)
d=g<<(uint(c)%32)
e= *_i32(a,uint32(l1)+480)
if d<e{f=d
}else{f=e
}
*_i32(a,uint32(l0)+4)=f
return
}
func Fn26145(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,g,h,i,c,d,e,f int32
b=l1+l2<<2
g= *_i32(a,uint32(b)+uint32(_consts[150]))
h= *_i32(a,uint32(b)+uint32(_consts[151]))
*_i32(a,uint32(l0)+20)=l2
i= *_i32(a,uint32(l1)+uint32(_consts[149]))
c= *_i32(a,uint32(i)+36)
*_i32(a,uint32(l0)+8)=h<<(uint(c)%32)
d=g<<(uint(c)%32)
e= *_i32(a,uint32(l1)+484)
if d<e{f=d
}else{f=e
}
*_i32(a,uint32(l0)+12)=f
return
}
func Fn26168(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var b,c,d,e,f,g,h,a int32
b=0
if l2<<2<l0{a=b
}else{if l3<<2<l1{a=b
}else{c=l0<<4
if c<l2{a=b
}else{d=l1<<4
if d<l3{a=b
}else{e=base.I32_rem_s(l2<<4,l0)
if e!=0{a=b
}else{f=base.I32_rem_s(c,l2)
if f!=0{a=b
}else{g=base.I32_rem_s(l3<<4,l1)
if g!=0{a=b
}else{h=base.I32_rem_s(d,l3)
a=base.B2i32(h==0)
}
}
}
}
}
}
}
return a
}
func Fn26186(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,e,f,i,g,j,b,c,d,k int32
h= *_i32(a,uint32(l0)+64)
if l1==0{e=0
b=e
c=e
}else{f= *_i32(a,uint32(l0)+uint32(_consts[149]))
i= *_i32(a,uint32(f)+100)
g=0
j= *_i32(a,uint32(f)+96)
b=base.B2i32(i!=g)
c=base.B2i32(j!=g)
}
d=1
*_i32(a,uint32(l2))=(h+int32(uint32(int32(1)<<(uint(c)%32))>>(uint(d)%32)))>>(uint(c)%32)
k= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l3))=(k+int32(uint32(d<<(uint(b)%32))>>(uint(d)%32)))>>(uint(b)%32)
return
}
func Fn26203(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){d:=m.M
var b,a,c,e int32
b=l1
a=0
for{if l1<=a{break
}
if l3<b{c=l3
}else{c=b
}
e= *(*int32)(unsafe.Add(d,uint32(l0)+48))
Fn26192(m,l4+a,c,l2,l5,e,l0+52,l6+a,l7,l8,l9,0)
d=m.M
b=b-l3
a=l3+a
continue
break
}
return
}
func Fn26205(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){d:=m.M
var b,a,c,e int32
b=l1
a=0
for{if l1<=a{break
}
if l3<b{c=l3
}else{c=b
}
e= *(*int32)(unsafe.Add(d,uint32(l0)+48))
Fn26192(m,l4+a,c,l2,l5,e,l0+52,l6+a,l7,l8,l9,1)
d=m.M
b=b-l3
a=l3+a
continue
break
}
return
}
func Fn26226(m*base.Module,l0 int64,l1 int32,l2 int32)int32{var e,a,f,b,c,d,g int64
e=1
a=base.I64_extend_i32_u(l2)
f=e<<(uint(a)%64)>>(uint(e)%64)
b=l0*base.I64_extend_i32_s(l1)
if b<0{c=0-(f-b)>>(uint(a)%64)
}else{c=(b+f)>>(uint(a)%64)
}
if c<=57345{d=57345
}else{d=c
}
if 73727<=d{g=73727
}else{g=d
}
return base.I32_wrap_i64(g)
}
func Fn26642(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,d int32
var b int64
a=l0
d=32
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
func Fn26645(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){f:=m.M
var d,e,b,c,a int32
d=1
e=int32(128)<<(uint(l4-8)%32)
b=l0
c=0
for{if base.B2i32(l3==c)==0{a=0
for{if base.B2i32(a==l2<<(uint(d)%32))==0{*(*uint16)(unsafe.Add(f,uint32(b+a)))=uint16(e)
a=a+2
continue
}
break
break
}
b=b+l1<<(uint(d)%32)
c=c+1
continue
}
break
break
}
return
}
func Fn26655(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,d int32
var b int64
a=l0
d=16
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
func Fn26661(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,d int32
var b int64
a=l0
d=8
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
func Fn26719(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){h:=m.M
var e,a,b,f,g,c,d int32
e=0
a=e
b=e
for{if base.B2i32(l2==a)==0{f=int32(*(*uint8)(unsafe.Add(h,uint32(l4+a))))
a=a+1
b=b+f
continue
}
break
break
}
g=base.I32_div_u_s(b+int32(uint32(l2)>>1),l2)
c=l0
d=l3
for{if d!=0{if l2!=0{base.MemoryFill(m,c,g,l2)
}else{}
c=c+l1
d=d-1
continue
}
break
break
}
return
}
func Fn26865(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var c,e,a,b int32
c=3
e=int32(*(*uint8)(unsafe.Add(d,uint32(l0<<2+24791040+l1<<1+l2))))
a=int32(*(*uint8)(unsafe.Add(d,uint32(e)+uint32(_consts[152]))))
switch a-11{case 0,1:b=c
goto a
case 2,3,4,5:goto b
case 6:goto c
case 7:goto d
default:}
if a==4{b=c
goto a
}
b:b=a
a:return b
c:return 9
d:return 10
}
func Fn26991(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,q,g,c,h,i,r,j,k,l,s,n,o int32
var p,t int32
if l2!=0{d=int32(*_i16(a,uint32(l0)))
b=base.I32_rem_s(d,int32(8))
if b==0{}else{e=d-b
*_u16(a,uint32(l0))=uint16(e)
if 65526<uint32((b-5)&65535){}else{if 0<b{f=8
}else{f= -8
}
q=e+f
*_u16(a,uint32(l0))=uint16(q)
}
}
g=int32(*_i16(a,uint32(l0)+2))
c=base.I32_rem_s(g,int32(8))
if c==0{}else{h=g-c
*_u16(a,uint32(l0)+2)=uint16(h)
if 65526<uint32((c-5)&65535){}else{if 0<c{i=8
}else{i= -8
}
r=h+i
*_u16(a,uint32(l0)+2)=uint16(r)
}
}
return
}
if l1!=0{}else{j=int32(*_u16(a,uint32(l0)))
if j&1!=0{k=base.I32_extend16_s(j)
if k<=0{l=1
}else{l= -1
}
s=l+k
*_u16(a,uint32(l0))=uint16(s)
}else{}
n=int32(*_u16(a,uint32(l0)+2))
if n&1==0{}else{o=base.I32_extend16_s(n)
if o<=0{p=1
}else{p= -1
}
t=p+o
*_u16(a,uint32(l0)+2)=uint16(t)
}
}
return
}
func Fn27078(m*base.Module,l0 int32){c:=m.M
var d,a,b,e int32
d= *(*int32)(unsafe.Add(c,uint32(l0)+uint32(_consts[153])))
a=l0+332640
b=0
for{if b!=8{if int32(uint32(d)>>(uint(b)%32))&1!=0{e= *(*int32)(unsafe.Add(c,uint32(l0)+uint32(_consts[154])))
*(*int32)(unsafe.Add(c,uint32(a)))=1
*(*int32)(unsafe.Add(c,uint32(a-305464)))=e
}else{}
a=a+4
b=b+1
continue
}
break
break
}
return
}
func Fn27214(m*base.Module,l0 int32,l1 int32,l2 int32)int32{g:=m.M
var a,d,e,b,h,f,c int32
a=l2-8
d=l1>>(uint(a)%32)
e=l0+d<<2
b= *(*int32)(unsafe.Add(g,uint32(e)))
if a==0{c=b
}else{if d==255{c=b
}else{h= *(*int32)(unsafe.Add(g,uint32(e+4)))
f= -1
c=int32(int64((h-b)*(l1&int32(int64(f<<(uint(a)%32))^int64(f))))+int64(int32(1)<<(uint(l2-9)%32)))>>(uint(a)%32)+b
}
}
return c
}
func Fn27361(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,c,f,g,n,j,d,o,p,q,h,i,e,r,s int32
var k int32
l=m.G0
b=l-592
m.G0=b
base.MemoryCopy(m,b+4,l0+1076,int32(588))
c= *_i32(a,uint32(l1))
f=8710958
g=b+88
n= *_i32(a,uint32(l0)+2824)
j=n+51776
if c==0{goto c
}
d= *_i32(a,uint32(g))
if d!=0{goto d
}
e:if f!=d{goto f
}
g:p=Fn37990(m,c,f)
a=m.M
if p!=0{goto h
}
*_i32(a,uint32(g))=f
a:e=0
b:if e==0{goto i
}
k=e
j:m.G0=b+592
return k
c:base.MemoryCopy(m,j,int32(9454732),int32(42))
e=8
goto b
d:o=Fn37990(m,c,d)
a=m.M
if o==0{goto a
}
goto e
f:Fn26114(m,d)
a=m.M
goto g
h:q=Fn37997(m,c)
a=m.M
h=q+1
i=Fn26112(m,h)
a=m.M
if i==0{base.MemoryCopy(m,j,int32(9449089),int32(50))
e=2
goto b
}
if h!=0{goto k
}
l: *_i32(a,uint32(g))=i
goto a
k:base.MemoryCopy(m,i,c,h)
goto l
i:r=Fn27249(m,l0,b+4)
a=m.M
s=m.ExcPending
if s==0{k=r
goto j
}
return 0
}
func Fn27362(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,c,f,g,n,j,d,o,p,q,h,i,e,r,s int32
var k int32
l=m.G0
b=l-592
m.G0=b
base.MemoryCopy(m,b+4,l0+1076,int32(588))
c= *_i32(a,uint32(l1))
f=9510092
g=b+92
n= *_i32(a,uint32(l0)+2824)
j=n+51776
if c==0{goto c
}
d= *_i32(a,uint32(g))
if d!=0{goto d
}
e:if f!=d{goto f
}
g:p=Fn37990(m,c,f)
a=m.M
if p!=0{goto h
}
*_i32(a,uint32(g))=f
a:e=0
b:if e==0{goto i
}
k=e
j:m.G0=b+592
return k
c:base.MemoryCopy(m,j,int32(9454732),int32(42))
e=8
goto b
d:o=Fn37990(m,c,d)
a=m.M
if o==0{goto a
}
goto e
f:Fn26114(m,d)
a=m.M
goto g
h:q=Fn37997(m,c)
a=m.M
h=q+1
i=Fn26112(m,h)
a=m.M
if i==0{base.MemoryCopy(m,j,int32(9449089),int32(50))
e=2
goto b
}
if h!=0{goto k
}
l: *_i32(a,uint32(g))=i
goto a
k:base.MemoryCopy(m,i,c,h)
goto l
i:r=Fn27249(m,l0,b+4)
a=m.M
s=m.ExcPending
if s==0{k=r
goto j
}
return 0
}
func Fn27364(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,c,f,g,n,j,d,o,p,q,h,i,e,r,s int32
var k int32
l=m.G0
b=l-592
m.G0=b
base.MemoryCopy(m,b+4,l0+1076,int32(588))
c= *_i32(a,uint32(l1))
f=8447882
g=b+100
n= *_i32(a,uint32(l0)+2824)
j=n+51776
if c==0{goto c
}
d= *_i32(a,uint32(g))
if d!=0{goto d
}
e:if f!=d{goto f
}
g:p=Fn37990(m,c,f)
a=m.M
if p!=0{goto h
}
*_i32(a,uint32(g))=f
a:e=0
b:if e==0{goto i
}
k=e
j:m.G0=b+592
return k
c:base.MemoryCopy(m,j,int32(9454732),int32(42))
e=8
goto b
d:o=Fn37990(m,c,d)
a=m.M
if o==0{goto a
}
goto e
f:Fn26114(m,d)
a=m.M
goto g
h:q=Fn37997(m,c)
a=m.M
h=q+1
i=Fn26112(m,h)
a=m.M
if i==0{base.MemoryCopy(m,j,int32(9449089),int32(50))
e=2
goto b
}
if h!=0{goto k
}
l: *_i32(a,uint32(g))=i
goto a
k:base.MemoryCopy(m,i,c,h)
goto l
i:r=Fn27249(m,l0,b+4)
a=m.M
s=m.ExcPending
if s==0{k=r
goto j
}
return 0
}
func Fn27409(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,e,b,v,k,l,n,w,g,c,o,p,x,h,i,f int32
var q,y,z,A,B,C,D,E,F,G,H,I,J,r,K,L int32
var N,d,O,P,Q,R,S,s,t,T,U,j int32
var V,W int64
u=m.G0
e=u-160
m.G0=e
b= *_i32(a,uint32(l1))
if b==0{j=8
}else{v= *_i32(a,uint32(l0)+2824)
k= *_i32(a,uint32(v)+228)
l= -1
n= *_i32(a,uint32(k)+uint32(_consts[155]))
if n==0{g=l
}else{w=int32(*_u8(a,uint32(k)+uint32(_consts[156])))
if w!=0{g=l
}else{base.MemoryCopy(m,e+12,n+1228,int32(148))
g=0
}
}
if g!=0{j=1
}else{c=e+12
o= *_i32(a,uint32(c)+96)
if o==0{p= *_i32(a,uint32(c)+92)
if p==0{*_i32(a,uint32(b))=262
h=0
i=2310
f=24
}else{*_i32(a,uint32(b))=261
h=p
i=2309
f=16
}
}else{*_i32(a,uint32(b))=258
x= *_i32(a,uint32(c)+92)
h=x
i=2306
f=12
}
q=8
*_i32(a,uint32(b)+36)=q
y= *_i32(a,uint32(c)+104)
*_i32(a,uint32(b)+4)=y
V= *_i64(a,uint32(c)+108)
*_i64(a,uint32(b)+8)=V
z=int32(*_u8(a,uint32(c)+116))
*_i32(a,uint32(b)+16)=z
W= *_i64(a,uint32(c)+120)
*_i64(a,uint32(b)+20)=W
A= *_i32(a,uint32(c))
*_i32(a,uint32(b)+28)=A
B= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+32)=B
C= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+40)=C
D= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+44)=D
E= *_i32(a,uint32(c)+128)
*_i32(a,uint32(b)+48)=E
*_i32(a,uint32(b)+60)=o
*_i32(a,uint32(b)+56)=h
F= *_i32(a,uint32(c)+132)
*_i32(a,uint32(b)+52)=F
G= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+64)=G
H= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+68)=H
I= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+72)=I
J= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+76)=J
r= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+84)=r
*_i32(a,uint32(b)+80)=r
K=int32(*_u8(a,uint32(c)+140))
if K&q!=0{*_i32(a,uint32(b))=i
L= *_i32(a,uint32(c)+100)
*_i32(a,uint32(b)+36)=L
N= *_i32(a,uint32(c)+40)
d=1
*_i32(a,uint32(b)+64)=N<<(uint(d)%32)
O= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+68)=O<<(uint(d)%32)
P= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+72)=P<<(uint(d)%32)
Q= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+76)=Q<<(uint(d)%32)
R= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+80)=R<<(uint(d)%32)
S= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+84)=S<<(uint(d)%32)
s=f<<(uint(d)%32)
}else{s=f
}
t=0
*_i32(a,uint32(b)+104)=t
*_i32(a,uint32(b)+92)=s
*_i64(a,uint32(b)+112)=0
*_i32(a,uint32(b)+120)=t
T= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+108)=T
U= *_i32(a,uint32(c)+88)
*_i32(a,uint32(b)+88)=U
j=0
}
}
m.G0=e+160
return j
}
func Fn27465(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,a,c,d int32
if l0<41{a=10
}else{if uint32(l0)<101{a=9
}else{if uint32(l0)<161{a=8
}else{if uint32(l0)<201{a=7
}else{if uint32(l0)<221{a=6
}else{if uint32(l0)<241{b=5
}else{b=4
}
a=b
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
func Fn27492(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var f,g,h,b,c,i,d,e int32
f=l5
g= *_i32(a,uint32(l0)+32)
if g==0{}else{switch l2-3{case 0,3:h= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=h+1
default:}
}
b=l3&l4
if b!=0{c=4
}else{c=0
}
i=l2<<3|c|2
*_u8(a,uint32(l6))=uint8(i)
d=1
if b==d{*_u8(a,uint32(l6)+1)=uint8(f)
e=2
}else{e=d
}
return e
}
func Fn27715(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var f,v,b,q,r,s,c,g,h,i,t,j,k,d,w,x int32
var l int32
var e,n,o,p,y,z,A,u,B int64
f=0
v=m.G0
b=v-16
m.G0=b
e=0
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
if f<l5{q=l5
}else{q=f
}
r=0
if r<l4{s=l4
}else{s=r
}
c=1
g=l0<<(uint(c)%32)
h=l2<<(uint(c)%32)
i=f
n=e
o=e
for{if i!=q{t=0
j=t
k=s
d=t
p=o
for{if k!=0{w=int32(*_u16(a,uint32(g+d)))
x=int32(*_u16(a,uint32(h+d)))
l=w-x
j=l+j
k=k-1
d=d+2
p=p+base.I64_extend_i32_u(l*l)
continue
}
break
break
}
g=g+l1<<(uint(c)%32)
h=h+l3<<(uint(c)%32)
i=i+1
n=n+base.I64_extend_i32_s(j)
o=p
continue
}
break
break
}
*_i64(a,uint32(b))=n
*_i64(a,uint32(b+8))=o
y= *_i64(a,uint32(b)+8)
z=int64(uint64(y+8)>>4)
*_u32(a,uint32(l6))=uint32(z)
A= *_i64(a,uint32(b))
u=2
B=int64(uint64(A+u)>>(uint(u)%64))
*_u32(a,uint32(l7))=uint32(B)
m.G0=b+16
return
}
func Fn27717(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var f,v,b,q,r,s,c,g,h,i,t,j,k,d,w,x int32
var l int32
var e,n,o,p,y,u,z,A,B int64
f=0
v=m.G0
b=v-16
m.G0=b
e=0
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
if f<l5{q=l5
}else{q=f
}
r=0
if r<l4{s=l4
}else{s=r
}
c=1
g=l0<<(uint(c)%32)
h=l2<<(uint(c)%32)
i=f
n=e
o=e
for{if i!=q{t=0
j=t
k=s
d=t
p=o
for{if k!=0{w=int32(*_u16(a,uint32(g+d)))
x=int32(*_u16(a,uint32(h+d)))
l=w-x
j=l+j
k=k-1
d=d+2
p=p+base.I64_extend_i32_u(l*l)
continue
}
break
break
}
g=g+l1<<(uint(c)%32)
h=h+l3<<(uint(c)%32)
i=i+1
n=n+base.I64_extend_i32_s(j)
o=p
continue
}
break
break
}
*_i64(a,uint32(b))=n
*_i64(a,uint32(b+8))=o
y= *_i64(a,uint32(b)+8)
u=8
z=int64(uint64(y+128)>>(uint(u)%64))
*_u32(a,uint32(l6))=uint32(z)
A= *_i64(a,uint32(b))
B=int64(uint64(A+u)>>4)
*_u32(a,uint32(l7))=uint32(B)
m.G0=b+16
return
}
func Fn28565(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,g,h,e,f,i,j,k,l int32
c= *_i32(a,uint32(l0)+12)
b=c<<3
d=b*c
if d!=0{g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l1))
base.MemoryCopy(m,g,h,d)
}else{}
e=0
f=base.B2i32(b==e)
if f==e{i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l1)+8)
base.MemoryCopy(m,i,j,b)
}else{}
if f==0{k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l1)+4)
base.MemoryCopy(m,k,l,b)
}else{}
return
}
func Fn28568(m*base.Module,l0 int32){a:=m.M
var h,l,c,d,n,e,f,b,o,p,q,i,j,r,k,s int32
var g int64
h= *_i32(a,uint32(l0)+60)
if h!=0{l= *_i32(a,uint32(h-4))
Fn38023(m,l)
a=m.M
}else{}
c=0
for{if c==12{break
}
i=l0+c
j= *_i32(a,uint32(i+48))
if j!=0{r= *_i32(a,uint32(j-4))
Fn38023(m,r)
a=m.M
}else{}
k= *_i32(a,uint32(i+36))
if k!=0{s= *_i32(a,uint32(k-4))
Fn38023(m,s)
a=m.M
}else{}
c=c+4
continue
break
}
d=l0+96
if d!=0{n= *_i32(a,uint32(d)+496)
Fn26114(m,n)
a=m.M
e= -240
for{if e!=0{f=d+e
Fn28551(m,f+496)
a=m.M
Fn28551(m,f+256)
a=m.M
Fn28551(m,f+512)
a=m.M
Fn28551(m,f+272)
a=m.M
e=e+80
continue
}
break
break
}
base.MemoryFill(m,d,int32(0),int32(512))
}else{}
b=l0- -64
if b!=0{o= *_i32(a,uint32(b)+4)
Fn26114(m,o)
a=m.M
p= *_i32(a,uint32(b))
Fn26114(m,p)
a=m.M
g=0
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
}else{}
if l0!=0{q= *_i32(a,uint32(l0-4))
Fn38023(m,q)
a=m.M
}else{}
return
}
func Fn29135(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,c,f,d,e,g,h int32
a=l1
c=l1*28-4
a:if a<=0{goto b
}
f= *(*int32)(unsafe.Add(b,uint32(l0)+52))
d=f+c
*(*int32)(unsafe.Add(b,uint32(d)))=0
if a==1{goto c
}
e=27922980
d:g= *(*int32)(unsafe.Add(b,uint32(e)))
m.T0[g].(func(*base.Module,int32))(m,d-24)
b=m.M
h=m.ExcPending
if h!=0{goto e
}
a=a-1
c=c-28
goto a
b:return
c:e=27922984
goto d
e:return
}
func Fn29207(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var d,a,b,f,g,h,e int32
d=0
a=d
c:if a!=8{goto d
}
e=d
e:return e
a:a=a+4
goto c
d:b= *(*int32)(unsafe.Add(c,uint32(l3+a)))
if b== -1{goto a
}
f=int32(*(*int8)(unsafe.Add(c,uint32(l0))))
if f!=b{goto f
}
b:h= *(*int32)(unsafe.Add(c,uint32(l1+b<<2-4)))
if l2<=h{goto a
}
e=1
goto e
f:g=int32(*(*int8)(unsafe.Add(c,uint32(l0)+1)))
if b!=g{goto a
}
goto b
goto b
}
func Fn29211(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,d,c,e int32
b= *_i32(a,uint32(l0+l3<<2)+uint32(_consts[157]))
if 0<b{if b!=1{d= *_i32(a,uint32(l1))
c=d
}else{*_i32(a,uint32(l1))=l2
c=l2
}
e=int32(*_u8(a,uint32(l0+l3+250)))
*_i32(a,uint32(l0+l3<<2)+uint32(_consts[158]))=l2+e-c
}else{}
return
}
func Fn29221(m*base.Module,l0 int32,l1 int32,l2 int32){f:=m.M
var e,b,c,d,a,g int32
e=0
b=l0
c=e
d=e
for{if d!=2{a=0
for{if a==2{break
}
g=int32(*(*uint8)(unsafe.Add(f,uint32(b+a))))
*(*uint8)(unsafe.Add(f,uint32(a+(l2+c))))=uint8(g)
a=a+1
continue
break
}
b=b+l1
c=a+c
d=d+1
continue
}
break
break
}
return
}
func Fn29306(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var g,h,A,b,B,C,D,E,F,i,d,G,H,e,I,j int32
var k,l,n,o,p,q,r,s,t,u,v,w,x,y,c,z int32
var J,K,f int32
g=0
h= *_i32(a,uint32(l3))
if uint32(h)<=uint32(l0){f=g
}else{A=m.G0
b=A-16
m.G0=b
B= *_i32(a,uint32(l2)+28)
C= *_i32(a,uint32(l2)+12)
D=int32(*_u8(a,uint32(l2)+8))
E=int32(*_u16(a,uint32(l1)))
F=int32(*_u16(a,uint32(l2)+4))
i=3
d=(E-F)<<(uint(i)%32)
*_u16(a,uint32(b)+12)=uint16(d)
G=int32(*_u16(a,uint32(l1)+2))
H=int32(*_u16(a,uint32(l2)+6))
e=(G-H)<<(uint(i)%32)
*_u16(a,uint32(b)+14)=uint16(e)
switch D{case 0:I=Fn29264(m,b+12,C,l2+16)
a=m.M
c=int32(uint32(I*B+256)>>9)
case 1:j=base.I32_extend16_s(e)
k=31
l=j>>(uint(k)%32)
n=base.I32_extend16_s(d)
o=n>>(uint(k)%32)
c=(j^l-l+(n^o-o))<<2
case 2:p=base.I32_extend16_s(e)
q=31
r=p>>(uint(q)%32)
s=base.I32_extend16_s(d)
t=s>>(uint(q)%32)
c=int32(uint32((p^r-r+(s^t-t))*15)>>3)
case 3:u=base.I32_extend16_s(e)
v=31
w=u>>(uint(v)%32)
x=base.I32_extend16_s(d)
y=x>>(uint(v)%32)
c=u^w-w+(x^y-y)
default:c=0
}
m.G0=b+16
z=c+l0
if uint32(h)<=uint32(z){f=g
}else{if l4!=0{*_i32(a,uint32(l4))=l0
}else{}
*_i32(a,uint32(l3))=z
if l6!=0{J= *_i32(a,uint32(l5))
*_i32(a,uint32(l6))=J
}else{}
K= *_i32(a,uint32(l1))
*_i32(a,uint32(l5))=K
f=1
}
}
return f
}
func Fn29426(m*base.Module,l0 int32,l1 int32)float64{c:=m.M
var d,a,h,e,b,f,g float64
var i int32
d=float64(0.5)
a=float64(1)
h= *(*float64)(unsafe.Add(c,uint32(l1)+88))
e= *(*float64)(unsafe.Add(c,uint32(l1)+96))
i= *(*int32)(unsafe.Add(c,uint32(l0)+16))
b=base.F64_sub(a,base.F64_add(base.F64_mul(h,d),base.F64_div(base.F64_add(e,e),base.F64_convert_i32_s(i))))
if base.F64_gt(b,a)!=0{f=a
}else{f=b
}
if base.F64_lt(b,float64(0.5))!=0{g=d
}else{g=f
}
return g
}
func Fn29432(m*base.Module,l0 int32){a:=m.M
var g,h,i,c,j,k,l,n,o,d,b,e,f int32
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+236)
i=int32(*_u8(a,uint32(l0)+uint32(_consts[159])))
c= *_i32(a,uint32(h+i<<4)+8)
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+236)
l=int32(*_u8(a,uint32(l0)+uint32(_consts[159])))
n= *_i32(a,uint32(k+l<<4)+16)
if n<=c{goto a
}
b=c
b:e= *_i32(a,uint32(l0)+uint32(_consts[161]))
if e<b{goto c
}
f=b
d: *_i32(a,uint32(l0)+uint32(_consts[161]))=f
e:return
a:o= *_i32(a,uint32(l0))
d= *_i32(a,uint32(o)+uint32(_consts[160]))
if d<=0{goto e
}
b=d
goto b
c:f=e
goto d
}
func Fn29435(m*base.Module,l0 int32,l1 int32){c:=m.M
var a,q,j,w,x,y,d,z,A,r,B,s,e,C,k,N float64
var b,t,l,D,E,F,f,G,H,u,I,v,g,J,n,O float64
var h,K,i,L int64
var o,P,Q,R,p,S int32
if l1!=0{goto i
}
j:return
i:a= *(*float64)(unsafe.Add(c,uint32(l1)+16))
q=float64(0)
h=base.I64_reinterpret_f64(a)
if h<=4601133429810003967{goto k
}
if uint64(h)<=9218868437227405311{goto c
}
k=a
a: *(*float64)(unsafe.Add(c,uint32(l0)+uint32(_consts[162])))=k
P= *(*int32)(unsafe.Add(c,uint32(l0)))
Q= *(*int32)(unsafe.Add(c,uint32(P)+uint32(_consts[163])))
R= *(*int32)(unsafe.Add(c,uint32(Q)+12))
N= *(*float64)(unsafe.Add(c,uint32(R)+24))
if base.F64_lt(N,float64(0))==0{goto l
}
m:O= *(*float64)(unsafe.Add(c,uint32(l1)+88))
S=base.F64_ge(O,float64(0.15))
*(*uint8)(unsafe.Add(c,uint32(l0)+uint32(_consts[164])))=uint8(S)
goto j
d:k=C
goto a
e:r=base.F64_div(d,base.F64_add(d,float64(2)))
B=base.F64_mul(d,base.F64_mul(d,float64(0.5)))
s=base.F64_mul(r,r)
e=base.F64_mul(s,s)
C=base.F64_add(base.F64_mul(z,float64(0.6931471803691238)),base.F64_add(d,base.F64_sub(base.F64_add(base.F64_mul(r,base.F64_add(B,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(s,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),A),B)))
goto d
c:j=base.F64_add(a,float64(1))
K=base.I64_reinterpret_f64(j)
o=base.I32_wrap_i64(int64(uint64(K)>>32))+614242
if uint32(o)<=1129316351{goto n
}
x=q
o:y=base.F64_convert_i32_s(int32(uint32(o)>>20)-1023)
d=base.F64_add(base.F64_reinterpret_i64(K&4294967295|base.I64_extend_i32_u(o&1048575+1072079006)<<32),float64(-1))
z=y
A=base.F64_add(base.F64_mul(y,float64(1.9082149292705877e-10)),x)
goto e
k:if 13830554455654793216<=uint64(h){goto p
}
if uint32(base.I32_wrap_i64(int64(uint64(h)>>31)))<2034237440{goto q
}
if 13822319959671308288<=uint64(h){goto c
}
d=a
z=q
A=q
goto e
p:if base.F64_eq(a,float64(-1))!=0{C=math.Float64frombits(uint64(0xfff0000000000000))
goto d
}
k=base.F64_div(base.F64_sub(a,a),float64(0))
goto a
q:k=a
goto a
n:if 1074790399<uint32(o){goto r
}
w=base.F64_sub(a,base.F64_add(j,float64(-1)))
s:x=base.F64_div(w,j)
goto o
r:w=base.F64_add(base.F64_sub(a,j),float64(1))
goto s
l:b= *(*float64)(unsafe.Add(c,uint32(l1)+24))
t=float64(0)
i=base.I64_reinterpret_f64(b)
if i<=4601133429810003967{goto t
}
if uint64(i)<=9218868437227405311{goto f
}
n=b
b: *(*float64)(unsafe.Add(c,uint32(l0)+uint32(_consts[165])))=n
goto m
g:n=J
goto b
h:u=base.F64_div(f,base.F64_add(f,float64(2)))
I=base.F64_mul(f,base.F64_mul(f,float64(0.5)))
v=base.F64_mul(u,u)
g=base.F64_mul(v,v)
J=base.F64_add(base.F64_mul(G,float64(0.6931471803691238)),base.F64_add(f,base.F64_sub(base.F64_add(base.F64_mul(u,base.F64_add(I,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(v,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),H),I)))
goto g
f:l=base.F64_add(b,float64(1))
L=base.I64_reinterpret_f64(l)
p=base.I32_wrap_i64(int64(uint64(L)>>32))+614242
if uint32(p)<=1129316351{goto u
}
E=t
v:F=base.F64_convert_i32_s(int32(uint32(p)>>20)-1023)
f=base.F64_add(base.F64_reinterpret_i64(L&4294967295|base.I64_extend_i32_u(p&1048575+1072079006)<<32),float64(-1))
G=F
H=base.F64_add(base.F64_mul(F,float64(1.9082149292705877e-10)),E)
goto h
t:if 13830554455654793216<=uint64(i){goto w
}
if uint32(base.I32_wrap_i64(int64(uint64(i)>>31)))<2034237440{goto x
}
if 13822319959671308288<=uint64(i){goto f
}
f=b
G=t
H=t
goto h
w:if base.F64_eq(b,float64(-1))!=0{J=math.Float64frombits(uint64(0xfff0000000000000))
goto g
}
n=base.F64_div(base.F64_sub(b,b),float64(0))
goto b
x:n=b
goto b
u:if 1074790399<uint32(p){goto y
}
D=base.F64_sub(b,base.F64_add(l,float64(-1)))
z:E=base.F64_div(D,l)
goto v
y:D=base.F64_add(base.F64_sub(b,l),float64(1))
goto z
}
func Fn29519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,b,g,c,d,h int32
if l3<l1{e= *_i32(a,uint32(l4+l0<<2))
return e
}
if l1<l2{f= *_i32(a,uint32(l5+l0<<2))
return f
}
b=l0<<2
g= *_i32(a,uint32(l5+b))
c= *_i32(a,uint32(b+l4))
d=l3-l2
h=base.I32_div_s((g-c)*(l3-l1)+int32(uint32(d)>>1),d)
return h+c
}
func Fn29687(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d,e,l,f,g,h,i,j,k int32
b=2
c=8-(l2<<(uint(b)%32)+l4)
d= -8-(l2+l3)<<(uint(b)%32)
if d<c{e=c
}else{e=d
}
*_i32(a,uint32(l1)+8)=e
l= *_i32(a,uint32(l0)+12)
f=l-l2
g=2
h=8
i=l4+(f-l3)<<(uint(g)%32)-h
j=f<<(uint(g)%32)+h
if i<j{k=i
}else{k=j
}
*_i32(a,uint32(l1)+12)=k
return
}
func Fn29688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d,e,l,f,g,h,i,j,k int32
b=2
c=8-(l2<<(uint(b)%32)+l4)
d= -8-(l2+l3)<<(uint(b)%32)
if d<c{e=c
}else{e=d
}
*_i32(a,uint32(l1))=e
l= *_i32(a,uint32(l0)+16)
f=l-l2
g=2
h=8
i=l4+(f-l3)<<(uint(g)%32)-h
j=f<<(uint(g)%32)+h
if i<j{k=i
}else{k=j
}
*_i32(a,uint32(l1)+4)=k
return
}
func Fn29854(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,c int32
var b int64
d=2
if l0==0{c=d
}else{if l2==0{c=d
}else{b=0
*_i64(a,uint32(l2)+32)=b
*_i64(a,uint32(l2)+24)=b
*_i64(a,uint32(l2)+16)=b
*_i64(a,uint32(l2)+8)=b
*_i64(a,uint32(l2))=b
e=Fn29852(m,l0,l1,l2,l2+4,l2+8,l2+12,l2+16,0)
a=m.M
c=e
}
}
return c
}
func Fn29933(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,c,f,g,h,i int32
d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l1))
b=1
c=2139062143
f=int32(uint32(d^e)>>(uint(b)%32))&c+d&e
g= *_i32(a,uint32(l1-4))
h= *_i32(a,uint32(l0))
i=int32(uint32(g^h)>>(uint(b)%32))&c+h&g
return int32(uint32(f^i)>>(uint(b)%32))&c+i&f
}
func Fn29943(m*base.Module,l0 int32,l1 int32,l2 int32){d:=m.M
var c,a,b,e,g,h,f int32
if 0<l1{c=l0
a=l2
for{b= *(*int32)(unsafe.Add(d,uint32(c)))
e=240
g=b&e|int32(uint32(b)>>28)
*(*uint8)(unsafe.Add(d,uint32(a+1)))=uint8(g)
h=int32(uint32(b)>>16)&e|int32(uint32(b)>>12)&15
*(*uint8)(unsafe.Add(d,uint32(a)))=uint8(h)
f=c+4
if uint32(f)<uint32(l0+l1<<2){c=f
a=a+2
continue
}
break
break
}
}else{}
return
}
func Fn30016(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+280)
if b!=0{base.MemoryFill(m,b,int32(0),int32(2048))
c= *(*int32)(unsafe.Add(a,_consts[166]))
d= *(*int32)(unsafe.Add(a,_consts[167]))
if c!=d{*(*int32)(unsafe.Add(a,_consts[168]))=18959
*(*int32)(unsafe.Add(a,_consts[169]))=18960
*(*int32)(unsafe.Add(a,_consts[170]))=18961
*(*int32)(unsafe.Add(a,_consts[167]))=c
}else{}
}else{}
return
}
func Fn30165(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,c,h,b,i int32
var d,e,j,g int64
f=0
d=0
*_i64(a,uint32(l0)+16)=d
*_i64(a,uint32(l0)+8)=d
*_i64(a,uint32(l0))=d
e=1
c=l1&-1024+1024
j=base.I64_div_u_s(int64(2147418112),e)
g=base.I64_extend_i32_u(c)
if 4294967295<uint64(e*g){b=f
}else{if uint64(j)<uint64(g){b=f
}else{h=Fn38022(m,c*base.I32_wrap_i64(e))
a=m.M
b=h
}
}
if b==0{*_i32(a,uint32(l0)+20)=1
return 0
}
i= *_i32(a,uint32(l0)+8)
Fn38023(m,i)
a=m.M
*_i32(a,uint32(l0)+16)=b+c
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+8)=b
return 1
}
func Fn30544(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,b,l,n int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l2))
g= *_i32(a,uint32(l5))
h= *_i32(a,uint32(l0)+452)
i= *_i32(a,uint32(h)+36)
m.T0[i].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,f,l4+g<<2)
a=m.M
j=m.ExcPending
if j!=0{return
}
k= *_i32(a,uint32(l5))
b=1
*_i32(a,uint32(l5))=k+b
l= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=l+b
n=m.G0
m.G0=n+32
return
}
}
func Fn30765(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,h,i,b,j,k,e,l,n,f,c,o int32
d=0
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
if l0==0{c=d
goto a
}
b= *_i32(a,uint32(l0)+92)
if b==0{c=d
goto a
}
j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(j)+12)
e=m.T0[k].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
n= *_i32(a,uint32(l0)+16)
if uint32(e)<uint32(n){goto d
}
f=0
e:c=f
a:o=m.G0
m.G0=o+32
return c
b:base.Wasm_trap_unreachable()
for{}
c:return 0
d:f=e
goto e
}
func Fn30778(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,f,d,g,e,h,i,j,k int32
c= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+12)
if b<c{f=c
}else{f=b
}
if b<0{d=f
}else{d=c-b
}
if l1==0{g=base.I32_div_s(d*12,int32(10))
e=g
}else{e=l1
}
*_i32(a,uint32(l0)+28)=e
h=base.I32_div_s(e-d,int32(2))
*_i32(a,uint32(l0)+24)=h
i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+16)
k=base.I32_div_s(j,int32(-2))
*_i32(a,uint32(l0)+20)=i+k
return
}
func Fn30792(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,d,i,g,j,k,h,l,c int32
b=0
if l0==b{c=b
goto a
}
if l1==0{c=b
goto a
}
e= *_i32(a,uint32(l0)+16)
if e==0{c=b
goto a
}
f=l0+20
d=f
b:i= *_i32(a,uint32(d))
g= *_i32(a,uint32(i))
j= *_i32(a,uint32(g)+8)
k=Fn37990(m,j,l1)
a=m.M
if k!=0{goto c
}
l= *_i32(a,uint32(g)+20)
c=l
a:return c
c:h=d+4
if uint32(h)<uint32(f+e<<2){d=h
goto b
}
c=b
goto a
}
func Fn30803(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,c,d,h,i,j,b,k int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
c= *_i32(a,uint32(l0)+20)
if c!=0{goto d
}
j= *_i32(a,uint32(l0)+4)
if uint32(l1)<=uint32(j){goto a
}
b=85
b:k=m.G0
m.G0=k+32
return b
c:base.Wasm_trap_unreachable()
for{}
a: *_i32(a,uint32(l0)+8)=l1
b=0
goto b
d:d=0
h=m.T0[c].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,d,d)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
if h==0{goto a
}
b=85
goto b
e:return 0
}
func Fn30821(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,b,c,h,i,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+20)
if g!=0{goto b
}
c: *_i64(a,uint32(l0)+32)=0
j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0))
if b!=0{goto d
}
e: *_i32(a,uint32(l0))=0
goto c
d:c= *_i32(a,uint32(l0)+28)
h= *_i32(a,uint32(c)+8)
m.T0[h].(func(*base.Module,int32,int32))(m,c,b)
a=m.M
i=m.ExcPending
if i==0{goto e
}
return
}
func Fn30845(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,c,g,h,i,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(l0))
if c!=0{goto b
}
c: *_i32(a,uint32(l0)+24)=0
*_i64(a,uint32(l0))=0
i= *_i32(a,uint32(b)+8)
m.T0[i].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(b)+8)
m.T0[g].(func(*base.Module,int32,int32))(m,b,c)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn30891(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i64(a,uint32(l3))=0
b= *_i32(a,uint32(l0)+580)
if b==0{goto a
}
f= *_i32(a,uint32(l0)+876)
if f==0{goto a
}
g= *_i32(a,uint32(b)+88)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
*_i32(a,uint32(l3))=h
a:j=m.G0
m.G0=j+32
return 0
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn30944(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,h,b,c,d int32
e=Fn37990(m,l1,8740818)
a=m.M
if e!=0{goto b
}
if l3!=0{goto c
}
h= *_i32(a,uint32(l2))
b=h
d:switch b-35{case 0:c=b
goto a
default:d=7
case 3,5:goto e
}
f:return d
b:return 12
c:f=Fn37981(m,l2,0,10)
a=m.M
g=m.ExcPending
if g==0{b=f
goto d
}
return 0
a: *_i32(a,uint32(l0)+56)=c
d=0
goto f
e:c=40
goto a
}
func Fn31090(m*base.Module,l0 int32)int32{a:=m.M
var T,r,s,b,h,U,w,V,W,X,x,Y,y,o,k,z int32
var A,t,B,C,Z,aa,c,d,i,ab,D,ac,ad,ae,E,af int32
var F,p,l,G,H,u,I,J,ag,ah,e,f,j,ai,K,aj int32
var ak,al,L,am,N,q,n,O,P,v,Q,R,an,ao,g,S int32
T= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+16)
if uint32(r+12)<=uint32(T){goto g
}
S=161
h:return S
g:s= *_i32(a,uint32(l0)+32)
b= *_i32(a,uint32(r))
h=int32(*_u8(a,uint32(b)))
if h!=255{goto i
}
W=int32(*_u8(a,uint32(b)+3))
X=int32(*_u8(a,uint32(b)+2))
x=8
Y=int32(*_u8(a,uint32(b)+1))
y=16
c=((W|(X<<(uint(x)%32)|Y<<(uint(y)%32)))<<(uint(x)%32)+32768)>>(uint(y)%32)
a: *_i32(a,uint32(s)+128)=c
d= *_i32(a,uint32(r+4))
i=int32(*_u8(a,uint32(d)))
if i!=255{goto j
}
ad=int32(*_u8(a,uint32(d)+3))
ae=int32(*_u8(a,uint32(d)+2))
E=8
af=int32(*_u8(a,uint32(d)+1))
F=16
e=((ad|(ae<<(uint(E)%32)|af<<(uint(F)%32)))<<(uint(E)%32)+32768)>>(uint(F)%32)
b: *_i32(a,uint32(s)+132)=e
f= *_i32(a,uint32(r+8))
j=int32(*_u8(a,uint32(f)))
if j!=255{goto k
}
ak=int32(*_u8(a,uint32(f)+3))
al=int32(*_u8(a,uint32(f)+2))
L=8
am=int32(*_u8(a,uint32(f)+1))
N=16
g=((ak|(al<<(uint(L)%32)|am<<(uint(N)%32)))<<(uint(L)%32)+32768)>>(uint(N)%32)
c: *_i32(a,uint32(s)+136)=g
S=0
goto h
l:o=b+1
k= *_i32(a,uint32(l0)+8)
switch h-28{case 0:goto m
case 1:goto n
default:}
if uint32(h)<=246{goto o
}
C=base.B2i32(uint32(k)<uint32(o))|base.B2i32(uint32(b+2)<=uint32(k))
if uint32(h)<=250{goto p
}
if C==0{goto q
}
aa=int32(*_u8(a,uint32(o)))
c=64148-(aa|h<<8)
goto a
i:if h!=30{goto l
}
U= *_i32(a,uint32(l0)+8)
w=0
V=Fn31085(m,b,U,w,w)
a=m.M
c=V>>16
goto a
n:if uint32(b+5)<=uint32(k){goto d
}
if uint32(k)<uint32(o){goto d
}
c=0
goto a
m:if uint32(b+3)<=uint32(k){goto r
}
if!(uint32(k)<uint32(o)){c=0
goto a
}
r:z=int32(*_u16(a,uint32(b)+1))
A=8
c=base.I32_extend16_s(z<<(uint(A)%32)|int32(uint32(z)>>(uint(A)%32)))
goto a
d:t= *_i32(a,uint32(b)+1)
B=8
c=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(B)%32))^base.I32_rotr(t,B)
goto a
o:c=h-139
goto a
p:if C!=0{Z=int32(*_u8(a,uint32(o)))
c=Z|h<<8-63124
goto a
}
c=0
goto a
q:c=0
goto a
s:p=d+1
l= *_i32(a,uint32(l0)+8)
switch i-28{case 0:goto t
case 1:goto u
default:}
if uint32(i)<=246{goto v
}
J=base.B2i32(uint32(l)<uint32(p))|base.B2i32(uint32(d+2)<=uint32(l))
if uint32(i)<=250{goto w
}
if J==0{goto x
}
ah=int32(*_u8(a,uint32(p)))
e=64148-(ah|i<<8)
goto b
j:if i!=30{goto s
}
ab= *_i32(a,uint32(l0)+8)
D=0
ac=Fn31085(m,d,ab,D,D)
a=m.M
e=ac>>16
goto b
u:if uint32(d+5)<=uint32(l){goto e
}
if uint32(l)<uint32(p){goto e
}
e=0
goto b
t:if uint32(d+3)<=uint32(l){goto y
}
if!(uint32(l)<uint32(p)){e=0
goto b
}
y:G=int32(*_u16(a,uint32(d)+1))
H=8
e=base.I32_extend16_s(G<<(uint(H)%32)|int32(uint32(G)>>(uint(H)%32)))
goto b
e:u= *_i32(a,uint32(d)+1)
I=8
e=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(I)%32))^base.I32_rotr(u,I)
goto b
v:e=i-139
goto b
w:if J!=0{ag=int32(*_u8(a,uint32(p)))
e=ag|i<<8-63124
goto b
}
e=0
goto b
x:e=0
goto b
z:q=f+1
n= *_i32(a,uint32(l0)+8)
switch j-28{case 0:goto A
case 1:goto B
default:}
if uint32(j)<=246{goto C
}
R=base.B2i32(uint32(n)<uint32(q))|base.B2i32(uint32(f+2)<=uint32(n))
if uint32(j)<=250{goto D
}
if R==0{goto E
}
ao=int32(*_u8(a,uint32(q)))
g=64148-(ao|j<<8)
goto c
k:if j!=30{goto z
}
ai= *_i32(a,uint32(l0)+8)
K=0
aj=Fn31085(m,f,ai,K,K)
a=m.M
g=aj>>16
goto c
B:if uint32(f+5)<=uint32(n){goto f
}
if uint32(n)<uint32(q){goto f
}
g=0
goto c
A:if uint32(f+3)<=uint32(n){goto F
}
if!(uint32(n)<uint32(q)){g=0
goto c
}
F:O=int32(*_u16(a,uint32(f)+1))
P=8
g=base.I32_extend16_s(O<<(uint(P)%32)|int32(uint32(O)>>(uint(P)%32)))
goto c
f:v= *_i32(a,uint32(f)+1)
Q=8
g=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(Q)%32))^base.I32_rotr(v,Q)
goto c
C:g=j-139
goto c
D:if R!=0{an=int32(*_u8(a,uint32(q)))
g=an|j<<8-63124
goto c
}
g=0
goto c
E:g=0
goto c
}
func Fn31115(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,h,i,c,j,d,k,l int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l1)+96)
h= *_i32(a,uint32(l0)+300)
if uint32(b)<uint32(h){goto b
}
c:l=m.G0
m.G0=l+32
return
a:base.Wasm_trap_unreachable()
for{}
b:i= *_i32(a,uint32(l0)+304)
c=i+b*252
j= *_i32(a,uint32(l1)+40)
d=m.T0[j].(func(*base.Module,int32,int32)int32)(m,l1,0)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(c)+180)=d
*_i32(a,uint32(c)+208)=d
goto c
}
return
}
func Fn31117(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,g,h,c,k,i,l,j,d int32
e=0
f= *_i32(a,uint32(l0))
b= *_i32(a,uint32(f)+408)
*_i32(a,uint32(l0)+16)=b
g= *_i32(a,uint32(f)+416)
*_i32(a,uint32(l0)+20)=g
if uint32(b)<2{d=e
goto a
}
h=b-1
c=g
b:k= *_i32(a,uint32(c))
i=c+16
l= *_i32(a,uint32(i))
if uint32(k)<uint32(l){goto c
}
d=8
a:return d
c:j=h-1
if j!=0{h=j
c=i
goto b
}
d=e
goto a
}
func Fn31146(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,d,g,h,f,i,j,b,k int32
var l,n,o int64
e= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+44)
if c==0{}else{d= *_i32(a,uint32(c))
if d==0{}else{g= *_i32(a,uint32(d)+96)
if g==0{}else{*_i32(a,uint32(d)+88)=c
}
}
}
h= *_i32(a,uint32(e)+504)
f=Fn30783(m,h,l1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if f==0{j= *_i32(a,uint32(e)+504)
b= *_i32(a,uint32(j)+88)
k= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l0)+36)=k
l= *_i64(a,uint32(b)+28)
*_i64(a,uint32(l0)+28)=l
n= *_i64(a,uint32(b)+20)
*_i64(a,uint32(l0)+20)=n
o= *_i64(a,uint32(b)+12)
*_i64(a,uint32(l0)+12)=o
}else{}
return f
}
func Fn31147(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,d,g,h,f,i,j,b,k int32
var l,n,o int64
e= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+44)
if c==0{}else{d= *_i32(a,uint32(c))
if d==0{}else{g= *_i32(a,uint32(d)+96)
if g==0{}else{*_i32(a,uint32(d)+88)=c
}
}
}
h= *_i32(a,uint32(e)+504)
f=Fn30782(m,h,l1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if f==0{j= *_i32(a,uint32(e)+504)
b= *_i32(a,uint32(j)+88)
k= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l0)+36)=k
l= *_i64(a,uint32(b)+28)
*_i64(a,uint32(l0)+28)=l
n= *_i64(a,uint32(b)+20)
*_i64(a,uint32(l0)+20)=n
o= *_i64(a,uint32(b)+12)
*_i64(a,uint32(l0)+12)=o
}else{}
return f
}
func Fn31173(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,b,e,c,i,f,g int32
d= *_i32(a,uint32(l0)+280)
if 0<d{goto b
}
a:g=0
c:return g
b:h= *_i32(a,uint32(l0)+284)
b=1
e=h-12
d:c=e+12
i= *_i32(a,uint32(c))
f=Fn37990(m,i,l1)
a=m.M
if d<=b{goto e
}
if f!=0{b=b+1
e=c
goto d
}
e:if f==0{g=c
goto c
}
goto a
goto a
}
func Fn31235(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,I,au,av,J,K,aw,ax,ay,e,j,b,L,l,N,n int32
var O,o,f,P,c,az,aA,aB,Q,R,S,p,T,U,V,W int32
var X,Y,Z,d,q,aa,r,ab,aC,ac,ad,ae,af,s,t,ag int32
var aD,aE,aF,aG,ah,ai,u,aj,v,aH,g,w,x,h,y,z int32
var ak,al,k,am,A,an,B,C,D,ao,ap,aq,ar,i,aI,as int32
var at,aJ,aK,aL,aM,E,aN,F,G int32
H=0
I= *_i32(a,uint32(l1))
if I== -1{G=H
goto a
}
au=int32(*_u8(a,uint32(l0)+32))
if au==0{goto b
}
av= *_i32(a,uint32(l0)+36)
if av!=I{goto b
}
J= *_i32(a,uint32(l0)+44)
K= *_i32(a,uint32(l0)+48)
if uint32(K)<=uint32(J){goto c
}
aw= *_i32(a,uint32(l0)+36)
ax= *_i32(a,uint32(l0)+16)
ay= *_i32(a,uint32(l0))
e=aw+1
j=J
i:b=ax+j*12
L=int32(*_u8(a,uint32(b)+17))
l=L<<16
N=int32(*_u8(a,uint32(b)+16))
n=N<<24
O=int32(*_u8(a,uint32(b)+18))
o=O<<8
f=int32(*_u8(a,uint32(b)+19))
P=l|n|o|f
if uint32(P)<uint32(e){goto j
}
c=P
k:az=int32(*_u8(a,uint32(b)+21))
aA=int32(*_u8(a,uint32(b)+20))
aB=int32(*_u8(a,uint32(b)+22))
Q=az<<16|aA<<24|aB<<8
R=int32(*_u8(a,uint32(b)+23))
S=Q|R
if uint32(S)<uint32(c){goto l
}
p=int32(*_u8(a,uint32(b)+27))
T=int32(*_u8(a,uint32(b)+26))
U=T<<8
V=int32(*_u8(a,uint32(b)+25))
W=V<<16
X=int32(*_u8(a,uint32(b)+24))
Y=X<<24
Z=c^ -1
d=0
q=Z+(l+n+o+f)
m:if uint32(q)<uint32(p|(U|(W|Y))){goto d
}
aa=d+(Y+c+W+U+p-f-o-l-n)
if aa!=0{goto n
}
if d==Z{goto c
}
r=1
ab=d+r
if uint32(c+ab-r)<uint32(S){d=ab
q=q-r
goto m
}
t=Q+R+1
e:ag=j+1
if ag!=K{e=t
j=ag
goto i
}
c:aD=0
*_u8(a,uint32(l0)+32)=uint8(aD)
o:aE=int32(*_u8(a,uint32(l0)+32))
if aE==0{G=H
goto a
}
aF= *_i32(a,uint32(l0)+40)
aG= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1))=aG
return aF
a:return G
b:ah=0
ai= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(ai)+12)
aj=8
v=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(aj)%32))^base.I32_rotr(u,aj)
if v==ah{goto p
}
aH= *_i32(a,uint32(l1))
g=aH+1
w=ah
x=v
q:h=int32(uint32(w+x)>>1)
y=ai+h*12
z= *_i32(a,uint32(y)+20)
ak=16
al= -16711936
k=8
am=int32(uint32((z^base.I32_rotr(z,ak))&al)>>(uint(k)%32))^base.I32_rotr(z,k)
A= *_i32(a,uint32(y)+16)
an=int32(uint32((A^base.I32_rotr(A,ak))&al)>>(uint(k)%32))^base.I32_rotr(A,k)
if uint32(an)<=uint32(g){goto r
}
B=h
C=w
s:if uint32(C)<uint32(B){w=C
x=B
goto q
}
i=0
t:aI= *_i32(a,uint32(l0))
if uint32(g)<=uint32(am){at=h
goto f
}
as=h+1
if as!=v{at=as
goto f
}
F=0
g:G=F
goto a
j:c=e
goto k
l:t=c
goto e
d:t=d+c
goto e
n:aC= *_i32(a,uint32(ay)+16)
if uint32(aC)<=uint32(aa){goto d
}
*_i32(a,uint32(l0)+44)=j
ac=O<<8
ad=N<<24
ae=L<<16
af=ac|(ad|ae)|f
if uint32(af)<uint32(e){goto u
}
s=af
v: *_i32(a,uint32(l0)+36)=s+d
*_i32(a,uint32(l0)+40)=s+X<<24+V<<16+T<<8+p-f-ac-ae-ad+d
goto o
u:s=e
goto v
p:F=0
goto g
w:D= *_i32(a,uint32(y)+24)
ao=8
ap=int32(uint32((D^base.I32_rotr(D,int32(16)))&-16711936)>>(uint(ao)%32))^base.I32_rotr(D,ao)
aq=g-an
if uint32(ap)<=uint32(aq^-1){goto x
}
ar=0
y:i=ar
goto t
r:if uint32(g)<=uint32(am){goto w
}
B=x
C=h+1
goto s
x:ar=ap+aq
goto y
z:F=E
goto g
f: *_i32(a,uint32(l0)+44)=at
*_i32(a,uint32(l0)+36)=g
aJ=1
*_u8(a,uint32(l0)+32)=uint8(aJ)
if i!=0{goto A
}
B:Fn31236(m,l0)
a=m.M
aL=int32(*_u8(a,uint32(l0)+32))
if aL==0{goto C
}
aM= *_i32(a,uint32(l0)+40)
E=aM
h:aN= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1))=aN
goto z
D: *_i32(a,uint32(l0)+40)=i
E=i
goto h
A:aK= *_i32(a,uint32(aI)+16)
if uint32(i)<uint32(aK){goto D
}
goto B
C:E=0
goto h
}
func Fn31241(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,D,V,W,h,E,X,Y,Z,b,i,j,F,k,G,H int32
var e,l,I,n,J,o,aa,K,ab,ac,ad,ae,L,N,p,O int32
var q,af,f,r,s,c,t,u,P,Q,g,R,v,w,x,y int32
var S,d,ag,T,U,ah,ai,aj,ak,z,al,A,B int32
C=0
D= *_i32(a,uint32(l1))
if D== -1{B=C
goto a
}
V=int32(*_u8(a,uint32(l0)+32))
if V==0{goto b
}
W= *_i32(a,uint32(l0)+36)
if W!=D{goto b
}
h= *_i32(a,uint32(l0)+44)
E= *_i32(a,uint32(l0)+48)
if uint32(h)<uint32(E){goto g
}
h:ab=0
*_u8(a,uint32(l0)+32)=uint8(ab)
i:ac=int32(*_u8(a,uint32(l0)+32))
if ac==0{B=C
goto a
}
ad= *_i32(a,uint32(l0)+40)
ae= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1))=ae
return ad
a:return B
b:L=0
N= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(N)+12)
O=8
q=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(O)%32))^base.I32_rotr(p,O)
if q==L{goto j
}
af= *_i32(a,uint32(l1))
f=af+1
r=L
s=q
k:c=int32(uint32(r+s)>>1)
t=N+c*12
u= *_i32(a,uint32(t)+20)
P=16
Q= -16711936
g=8
R=int32(uint32((u^base.I32_rotr(u,P))&Q)>>(uint(g)%32))^base.I32_rotr(u,g)
v= *_i32(a,uint32(t)+16)
if uint32(int32(uint32((v^base.I32_rotr(v,P))&Q)>>(uint(g)%32))^base.I32_rotr(v,g))<=uint32(f){goto l
}
w=c
x=r
m:if uint32(x)<uint32(w){r=x
s=w
goto k
}
d=0
n:ag= *_i32(a,uint32(l0))
if uint32(f)<=uint32(R){U=c
goto c
}
T=c+1
if T!=q{U=T
goto c
}
A=0
d:B=A
goto a
g:X= *_i32(a,uint32(l0)+16)
Y= *_i32(a,uint32(l0)+36)
Z= *_i32(a,uint32(l0))
b=X+h*12
i=h
j=Y+1
o:F=16
k= *_i32(a,uint32(b+F))
G=8
H=int32(uint32((k^base.I32_rotr(k,F))&-16711936)>>(uint(G)%32))^base.I32_rotr(k,G)
if uint32(H)<uint32(j){goto p
}
e=H
q:l= *_i32(a,uint32(b+20))
I=8
if uint32(int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(I)%32))^base.I32_rotr(l,I))<uint32(e){goto e
}
n= *_i32(a,uint32(b+24))
J=8
o=int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(J)%32))^base.I32_rotr(n,J)
if o==0{goto e
}
aa= *_i32(a,uint32(Z)+16)
if!(uint32(aa)<=uint32(o)){*_i32(a,uint32(l0)+44)=i
*_i32(a,uint32(l0)+40)=o
*_i32(a,uint32(l0)+36)=e
goto i
}
e:K=i+1
if E!=K{b=b+12
i=K
j=e
goto o
}
goto h
p:e=j
goto q
j:A=0
goto d
r:y= *_i32(a,uint32(t)+24)
S=8
d=int32(uint32((y^base.I32_rotr(y,int32(16)))&-16711936)>>(uint(S)%32))^base.I32_rotr(y,S)
goto n
l:if uint32(f)<=uint32(R){goto r
}
w=s
x=c+1
goto m
s:A=z
goto d
c: *_i32(a,uint32(l0)+44)=U
*_i32(a,uint32(l0)+36)=f
ah=1
*_u8(a,uint32(l0)+32)=uint8(ah)
if d!=0{goto t
}
u:Fn31242(m,l0)
a=m.M
aj=int32(*_u8(a,uint32(l0)+32))
if aj==0{goto v
}
ak= *_i32(a,uint32(l0)+40)
z=ak
f:al= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1))=al
goto s
w: *_i32(a,uint32(l0)+40)=d
z=d
goto f
t:ai= *_i32(a,uint32(ag)+16)
if uint32(d)<uint32(ai){goto w
}
goto u
v:z=0
goto f
}
func Fn31299(m*base.Module,l0 int32){a:=m.M
var b,e,f,g,c,h,i,j,d,k int32
b= *_i32(a,uint32(l0)+100)
e=int32(*_u16(a,uint32(l0)+686))
if e!=0{goto a
}
b:h=int32(*_u16(a,uint32(l0)+688))
if h!=0{goto c
}
d:k=0
*_u8(a,uint32(l0)+684)=uint8(k)
return
a:f= *_i32(a,uint32(l0)+692)
Fn30730(m,b,f)
a=m.M
g=m.ExcPending
if g==0{c=0
*_u16(a,uint32(l0)+686)=uint16(c)
*_i32(a,uint32(l0)+692)=c
goto b
}
e:return
c:i= *_i32(a,uint32(l0)+696)
Fn30730(m,b,i)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
d=0
*_u16(a,uint32(l0)+688)=uint16(d)
*_i32(a,uint32(l0)+696)=d
goto d
}
func Fn31349(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,h,a,e,b,i,j,k,l,f,g int32
d=0
h=m.G0
a=h-16
m.G0=a
e= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if d<e{goto b
}
c:g=0
d:m.G0=a+16
return g
b:b=d
e:i=Fn31298(m,l0,b,a+12)
c=m.M
j=m.ExcPending
if j!=0{goto f
}
if i==0{goto g
}
a:f=b+1
if e!=f{b=f
goto e
}
goto c
f:return 0
g:k= *(*int32)(unsafe.Add(c,uint32(a)+12))
l=Fn37990(m,l1,k)
c=m.M
if l==0{g=b
goto d
}
goto a
goto a
}
func Fn31428(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,c,h,i,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(b)+196)=21
*_i64(a,uint32(b)+188)=0
*_i64(a,uint32(b)+180)=4294967275
g= *_i32(a,uint32(l0)+52)
c=0
h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(h)+56)
j= *_i32(a,uint32(i)+8)
m.T0[j].(func(*base.Module,int32,int32,int32))(m,g,c,c)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
l=m.G0
m.G0=l+32
return 0
}
}
func Fn31543(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,g,h,c,d,e,i,f,j,k int32
b= *_i32(a,uint32(l0)+20)
g=int32(*_u8(a,uint32(l0)+65))
if g!=0{h= *_i32(a,uint32(b)+4)
c=int32(*_u16(a,uint32(b)+2))
d=h+c<<3
e=10
*_i32(a,uint32(d)+4)=l2>>(uint(e)%32)
*_i32(a,uint32(d))=l1>>(uint(e)%32)
i= *_i32(a,uint32(b)+8)
if l3!=0{f=1
}else{f=2
}
*_u8(a,uint32(c+i))=uint8(f)
}else{}
j=int32(*_u16(a,uint32(b)+2))
k=j+1
*_u16(a,uint32(b)+2)=uint16(k)
return
}
func Fn31579(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,f,b,g,d int32
c= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+16)
if c==e+f<<3{goto b
}
*_i32(a,uint32(c))=l1
d= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(d)+4)=2
*_i32(a,uint32(l0)+12)=d+8
a:return
b:b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
g= *_i32(a,uint32(b))
if g!=0{goto a
}
*_i32(a,uint32(b))=130
return
}
func Fn31580(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,f,b,g,d int32
c= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+16)
if c==e+f<<3{goto b
}
*_i32(a,uint32(c))=l1
d= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(d)+4)=0
*_i32(a,uint32(l0)+12)=d+8
a:return
b:b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
g= *_i32(a,uint32(b))
if g!=0{goto a
}
*_i32(a,uint32(b))=130
return
}
func Fn31595(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,g,p,q,b,h,i,r,s,e,f,j,k,l,n,o int32
var c,t,u,v,w int32
d= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l1)+8)
if d==g{goto c
}
b= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l1))
if h<b{goto d
}
if b<h{goto e
}
if 0<b{goto f
}
g:c=0
a:if c== -1{goto h
}
*_i32(a,uint32(l2)+8)=d
v=Fn31639(m,l0,l1,l2)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
return v
c: *_i32(a,uint32(l2)+8)=d
p=Fn31625(m,l0,l1,l2)
a=m.M
q=m.ExcPending
if q==0{return p
}
b:return 0
d:c=1
goto a
e:c= -1
goto a
f:i=b<<2-4
r= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(l1)+12)
e=i+r
f=s+i
j=b
i:k= *_i32(a,uint32(e))
l= *_i32(a,uint32(f))
if uint32(l)<uint32(k){goto j
}
if uint32(k)<uint32(l){goto k
}
n=4
o=j-1
if o!=0{e=e-n
f=f-n
j=o
goto i
}
goto g
j:c=1
goto a
k:c= -1
goto a
h: *_i32(a,uint32(l2)+8)=g
t=Fn31639(m,l1,l0,l2)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return t
}
func Fn31597(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j int32
var c int64
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c:j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e:c=0
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0))=c
goto c
d:h= *(*int32)(unsafe.Add(a,_consts[171]))
m.T0[h].(func(*base.Module,int32,int32))(m,b,g<<2)
a=m.M
i=m.ExcPending
if i==0{goto e
}
return
}
func Fn31623(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,o,p,q,b,g,h,r,s,e,f,i,j,k,l,n int32
var c,t,u,v,w int32
d= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l1)+8)
if d!=o{goto c
}
b= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l1))
if g<b{goto d
}
if b<g{goto e
}
if 0<b{goto f
}
g:c=0
a:if c!= -1{goto h
}
*_i32(a,uint32(l2)+8)=base.B2i32(d==0)
v=Fn31639(m,l1,l0,l2)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
return v
c: *_i32(a,uint32(l2)+8)=d
p=Fn31625(m,l0,l1,l2)
a=m.M
q=m.ExcPending
if q==0{return p
}
b:return 0
d:c=1
goto a
e:c= -1
goto a
f:h=b<<2-4
r= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(l1)+12)
e=h+r
f=s+h
i=b
i:j= *_i32(a,uint32(e))
k= *_i32(a,uint32(f))
if uint32(k)<uint32(j){goto j
}
if uint32(j)<uint32(k){goto k
}
l=4
n=i-1
if n!=0{e=e-l
f=f-l
i=n
goto i
}
goto g
j:c=1
goto a
k:c= -1
goto a
h: *_i32(a,uint32(l2)+8)=d
t=Fn31639(m,l0,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return t
}
func Fn31626(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,i,c,f,g,j,k,h int32
if l1<0{return-3
}
b=0
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+8)=b
d= *_i32(a,uint32(l0)+4)
if d<=b{}else{e=d<<2
if e==0{}else{i= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,i,int32(0),e)
}
}
c=base.I32_div_u_s(l1,int32(28))
f=c+1
g=Fn31607(m,l0,f)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
if g!=0{h=g
}else{*_i32(a,uint32(l0))=f
k= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(k+c<<2))=int32(1)<<(uint(l1-c*28)%32)
h=0
}
return h
}
func Fn31667(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n int32
_,_=i,k
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25829408
b= *_i32(a,uint32(l0)+136)
if b!=0{goto c
}
d:i=Fn34397(m,l0+196)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn34397(m,l0+160)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=m.G0
m.G0=n+32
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
func Fn31742(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,c,q int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
if l1==0{goto a
}
b=Fn15043(m,l1,26254212,26254172,0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if b==0{goto a
}
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+28)
j=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
c=j
d:q=m.G0
m.G0=q+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:l= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l)+12)
o=m.T0[n].(func(*base.Module,int32)int32)(m,l1)
a=m.M
p=m.ExcPending
if p==0{c=o
goto d
}
b:return 0
}
func Fn31829(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,t,h,i,u,j,v,w,c,k,l,n,o,p,x,d int32
var y,e,f,g,q,z,r,s,A int32
b=Fn32289(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{return 0
}
*_i32(a,uint32(b))=25837036
h=b+12
i=int32(*_i8(a,uint32(b)+10))
if i== -1{j=9844351
}else{u= *_i32(a,uint32(i<<2)+uint32(_consts[172]))
j=u
}
v=Fn37990(m,8420285,j)
a=m.M
if v!=0{w=0
*_u16(a,uint32(h))=uint16(w)
*_i32(a,uint32(l2))=1
return b
}
c=int32(*_i8(a,uint32(b)+10))
if c== -1{e=9844351
}else{k= *_i32(a,uint32(b)+4)
if k!=0{l= *_i32(a,uint32(k)+52)
if l!=0{n=l
}else{n=9844351
}
e=n
}else{o= -1
if c<0{d=o
}else{p=int32(*_i16(a,uint32(b)+8))
if p<0{d=o
}else{x= *_i32(a,uint32(c<<2)+uint32(_consts[173]))
d=x+p
}
}
y= *_i32(a,uint32(d<<2)+uint32(_consts[174]))
e=y
}
}
f=e
g=h
q=4
for{z=int32(*_u8(a,uint32(f)))
*_u16(a,uint32(g))=uint16(z)
r=1
s=q-r
if s!=0{f=f+r
g=g+2
q=s
continue
}
break
break
}
A=0
*_u16(a,uint32(b)+18)=uint16(A)
return b
}
func Fn31916(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,f,b,d,g,h,e,i int32
c=l1
f=m.G0
b=f-16
m.G0=b
d= *_i32(a,uint32(l0)+112)
if d==0{goto a
}
g=int32(*_u8(a,uint32(d)+68))
if g==c&255{goto a
}
*_u8(a,uint32(l0)+76)=uint8(c)
h= *_i32(a,uint32(l0)+112)
e=0
*_u8(a,uint32(h)+68)=uint8(base.B2i32(c!=e))
*_i32(a,uint32(b)+12)=e
Fn31908(m,l0,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:m.G0=b+16
return
b:return
}
func Fn31917(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,f,b,d,g,h,e,i int32
c=l1
f=m.G0
b=f-16
m.G0=b
d= *_i32(a,uint32(l0)+112)
if d==0{goto a
}
g=int32(*_u8(a,uint32(d)+445))
if g==c&255{goto a
}
*_u8(a,uint32(l0)+96)=uint8(c)
h= *_i32(a,uint32(l0)+112)
e=0
*_u8(a,uint32(h)+445)=uint8(base.B2i32(c!=e))
*_i32(a,uint32(b)+12)=e
Fn31908(m,l0,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:m.G0=b+16
return
b:return
}
func Fn31922(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,b,h,i,j,k,l,n,o,c,p int32
_=i
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+112)
if g==0{goto b
}
b=Fn34278(m,116)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto b
}
i=Fn31919(m,b,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b)+112)
if k!=0{goto d
}
l= *_i32(a,uint32(b))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32))(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:c=0
e:p=m.G0
m.G0=p+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:c=b
goto e
}
func Fn31961(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,b,f,g,d,h int32
e=m.G0
c=e-16
m.G0=c
b= *_i32(a,uint32(l0)+112)
if b==0{goto a
}
f=int32(*_u8(a,uint32(b)+372))
if f==0{goto b
}
c:d=0
*_u8(a,uint32(b)+372)=uint8(d)
*_i32(a,uint32(b)+376)=l1
*_i32(a,uint32(c)+12)=d
Fn31908(m,l0,c+12)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
a:m.G0=c+16
return
b:g= *_i32(a,uint32(b)+376)
if l1==g{goto a
}
goto c
d:return
}
func Fn31985(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j int32
c= *_i32(a,uint32(l1))
if 0<c{goto b
}
b=Fn34278(m,4580)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto c
}
Fn31986(m,b,l0,l1,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l1))
if g<=0{goto d
}
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return 0
a:return 0
c:e= *_i32(a,uint32(l1))
if 0<e{goto b
}
*_i32(a,uint32(l1))=7
return 0
d:return b
}
func Fn32067(m*base.Module,l0 int32,l1 int32,l2 int32){var b,f,a,d,g,h,i,j,k,c,e,l,n,o,p,q int32
_,_,_,_=h,j,n,p
b=0
f=m.G0
a=f-48
m.G0=a
d=Fn34401(m,a+12,l2,b,b,b)
g=m.ExcPending
if g!=0{goto a
}
h=Fn34405(m,l0+4,d)
i=m.ExcPending
if i!=0{goto a
}
j=Fn34397(m,d)
k=m.ExcPending
if k!=0{goto a
}
c=0
e=Fn34401(m,a+12,l1,c,c,c)
l=m.ExcPending
if l!=0{goto a
}
n=Fn34405(m,l0+40,e)
o=m.ExcPending
if o!=0{goto a
}
p=Fn34397(m,e)
q=m.ExcPending
if q==0{m.G0=a+48
return
}
a:return
}
func Fn32200(m*base.Module,l0 int32,l1 int32){var a,b,c,d,e,f,g,h int32
if 1977<=l1{a=l1-1977
b=65
c=base.I32_div_u_s(a,b)
g=c<<1|base.B2i32(31<uint32(a-c*b))
}else{d=1976-l1
e=65
f=base.I32_div_u_s(d,e)
g=base.B2i32(uint32(d-f*e)<33)-f<<1-2
}
Fn31688(m,l0,19,l1+g-579)
h=m.ExcPending
if h!=0{return
}
return
}
func Fn32219(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{j:=m.M
var g,a,b,c,h,d,i,e,f int32
if uint32(l1-1601)<=4294966994{goto a
}
i= *(*int32)(unsafe.Add(j,uint32(l1<<2)+uint32(_consts[175])))
if int32(uint32(i)>>(uint(11-l2)%32))&1!=0{goto b
}
e=29
c:f=e
d:return f
a:g=base.I32_rem_s(l2+1,int32(2))
a=g+29
if l2!=11{f=a
goto d
}
b=30
c=11
h=base.I32_rem_s(l1*c+14,b)
if h<c{goto e
}
d=a
f:return d
e:d=b
goto f
b:e=30
goto c
}
func Fn32257(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,b,i,j,k,l,n,c,d,o int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l2))
if h<=0{goto b
}
c=l1
c:d=c
d:o=m.G0
m.G0=o+32
return d
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+4)
if b==0{goto e
}
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+16)
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
c=l
goto c
e:i= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l2))=i
d=l1
goto d
f:return 0
}
func Fn32258(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,b,i,j,k,l,n,c,d,o int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l2))
if h<=0{goto b
}
c=0
c:d=c
d:o=m.G0
m.G0=o+32
return d
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+4)
if b==0{goto e
}
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+20)
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
c=l
goto c
e:i= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l2))=i
d=0
goto d
f:return 0
}
func Fn32260(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o int32
_,_=i,k
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0!=0{goto c
}
d:o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(l0)+140)
if b!=0{goto e
}
f:i=Fn34827(m,l0+72)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn34827(m,l0+4)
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
e:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto f
}
a:return
}
func Fn32301(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b,j int32
c= *_i32(a,uint32(l0)+4)
if c!=0{d= *_i32(a,uint32(c)+52)
if d!=0{e=d
}else{e=9844351
}
return e
}
f= -1
g=int32(*_i8(a,uint32(l0)+10))
if g<0{b=f
}else{h=int32(*_i16(a,uint32(l0)+8))
if h<0{b=f
}else{i= *_i32(a,uint32(g<<2)+uint32(_consts[173]))
b=i+h
}
}
j= *_i32(a,uint32(b<<2)+uint32(_consts[174]))
return j
}
func Fn32322(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,i,j,c,k,b,d,e,f,g,l,n,o int32
h=m.G0
i=m.G4
if h-i<65536{base.Wasm_trap_unreachable()
for{}
}else{j=m.G0
c=j-80
m.G0=c
k= *_i32(a,uint32(l0)+116)
if k!=l2{b=l0+112
d=0
*_i32(a,uint32(b)+92)=d
*_i32(a,uint32(b)+80)=d
*_i32(a,uint32(b)+95)=d
e=int32(*_u16(a,uint32(b)+12))
if e&1!=0{f=2
}else{f=e&30
}
*_u16(a,uint32(b)+12)=uint16(f)
*_i32(a,uint32(l0)+116)=l2
}else{}
if l3!=0{g=l3
}else{g=c+8
}
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l)+44)
m.T0[n].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,g,l4)
a=m.M
o=m.ExcPending
if o!=0{return
}
m.G0=c+80
return
}
}
func Fn32423(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,h,i,c int32
var j int64
d=0
e= *_i32(a,uint32(l0)+8)
b=l1-e
f=int32(*_u8(a,uint32(l0)+56))
if f==1{goto b
}
if 15<uint32(b){c=d
goto a
}
j= *_i64(a,uint32(l0)+48)
c=base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(b<<2))%64)))&15
a:return base.I32_extend8_s(c)
b:if b<0{c=d
goto a
}
g= *_i32(a,uint32(l0)+12)
if g<=b{c=d
goto a
}
h= *_i32(a,uint32(l0)+48)
i=int32(*_u8(a,uint32(h+b)))
return base.I32_extend8_s(i)
}
func Fn32554(m*base.Module,l0 int32)int32{a:=m.M
var h,U,l,d,n,V,b,W,y,z,o,f,q,A,B,X int32
var r,s,Y,C,Z,aa,D,E,ab,F,G,t,ac,ad,ae,af int32
var H,i,e,k,ag,c,ah,I,J,p,g,u,K,L,ai,v int32
var w,aj,N,ak,al,O,P,am,Q,R,x,an,ao,ap,aq,S int32
var j,T int32
var ar,as,at,au int64
h=0
U=m.G0
l=U-16
m.G0=l
*_i32(a,uint32(l)+12)=h
*_i32(a,uint32(l)+8)=25895776
d=l0+132
n=l+12
V=m.G0
b=V-48
m.G0=b
W= *_i32(a,uint32(d)+8)
y=int32(*_i16(a,uint32(d)+4))
if y<h{goto e
}
z=y>>5
f:if z==0{i=h
goto a
}
o=h
f=0
q=h
A=h
B=h
g:if f<0{goto h
}
if f!=0{goto i
}
ab= *_i32(a,uint32(d)+8)
F=int32(*_i16(a,uint32(d)+4))
if F<0{goto j
}
G=F>>5
k:if G<=0{i=o
goto a
}
c: *_i32(a,uint32(b)+20)=A
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+28)=B
*_i32(a,uint32(b)+24)=q
ar= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=ar
as= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=as
Fn32357(m,b+32,b,d,n)
a=m.M
t=0
ac= *_i32(a,uint32(n))
if t<ac{i=t
goto a
}
ad= *_i32(a,uint32(b)+40)
ae= *_i32(a,uint32(b)+36)
af= *_i32(a,uint32(b)+32)
H= *_i32(a,uint32(b)+44)
if H!= -1{o=t
f=af
q=ad
A=ae
B=H
goto g
}
i=1
a:m.G0=b+48
if i==0{goto l
}
T=1
m:m.G0=l+16
return T
e:z=W
goto f
h:i=o
goto a
i:switch q{case 0:default:goto c
case 2:goto n
}
aa= *_i32(a,uint32(d)+8)
D=int32(*_i16(a,uint32(d)+4))
if D<0{goto o
}
E=D>>5
p:if f<E{goto c
}
i=o
goto a
n:X= *_i32(a,uint32(d)+8)
r=int32(*_i16(a,uint32(d)+4))
if r<0{goto q
}
s=r>>5
r:if uint32(s)<=uint32(f){goto c
}
if f!=s-1{goto c
}
Y= *_i32(a,uint32(d)+16)
if r&2!=0{goto s
}
C=Y
t:Z=int32(*_u16(a,uint32(f<<1+C)))
if Z!=39{goto c
}
i=0
goto a
q:s=X
goto r
s:C=l0+138
goto t
o:E=aa
goto p
j:G=ab
goto k
l:e=l0+196
k=0
ag=m.G0
c=ag-48
m.G0=c
ah= *_i32(a,uint32(e)+8)
I=int32(*_i16(a,uint32(e)+4))
if I<k{goto u
}
J=I>>5
v:if J==0{j=k
goto b
}
p=k
g=0
u=k
K=k
L=k
w:if g<0{goto x
}
if g!=0{goto y
}
am= *_i32(a,uint32(e)+8)
Q=int32(*_i16(a,uint32(e)+4))
if Q<0{goto z
}
R=Q>>5
A:if R<=0{j=p
goto b
}
d: *_i32(a,uint32(c)+20)=K
*_i32(a,uint32(c)+16)=g
*_i32(a,uint32(c)+28)=L
*_i32(a,uint32(c)+24)=u
at= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c))=at
au= *_i64(a,uint32(c)+24)
*_i64(a,uint32(c)+8)=au
Fn32357(m,c+32,c,e,n)
a=m.M
x=0
an= *_i32(a,uint32(n))
if x<an{j=x
goto b
}
ao= *_i32(a,uint32(c)+40)
ap= *_i32(a,uint32(c)+36)
aq= *_i32(a,uint32(c)+32)
S= *_i32(a,uint32(c)+44)
if S!= -1{p=x
g=aq
u=ao
K=ap
L=S
goto w
}
j=1
b:m.G0=c+48
T=j
goto m
u:J=ah
goto v
x:j=p
goto b
y:switch u{case 0:default:goto d
case 2:goto B
}
al= *_i32(a,uint32(e)+8)
O=int32(*_i16(a,uint32(e)+4))
if O<0{goto C
}
P=O>>5
D:if g<P{goto d
}
j=p
goto b
B:ai= *_i32(a,uint32(e)+8)
v=int32(*_i16(a,uint32(e)+4))
if v<0{goto E
}
w=v>>5
F:if uint32(w)<=uint32(g){goto d
}
if g!=w-1{goto d
}
aj= *_i32(a,uint32(e)+16)
if v&2!=0{goto G
}
N=aj
H:ak=int32(*_u16(a,uint32(g<<1+N)))
if ak!=39{goto d
}
j=0
goto b
E:w=ai
goto F
G:N=l0+202
goto H
C:P=al
goto D
z:R=am
goto A
}
func Fn32600(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
_,_,_,_=b,d,f,h
*_i32(a,uint32(l0))=25857568
b=Fn35521(m,l0+652)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35414(m,l0+500)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+436)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn35414(m,l0+284)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0))=25857664
Fn32069(m,l0+136)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn32069(m,l0+4)
a=m.M
k=m.ExcPending
if k==0{return l0
}
a:return 0
}
func Fn32601(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
_,_,_,_=b,d,f,h
*_i32(a,uint32(l0))=25857568
b=Fn35521(m,l0+652)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35414(m,l0+500)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+436)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn35414(m,l0+284)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0))=25857664
Fn32069(m,l0+136)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn32069(m,l0+4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn33742(m,l0)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
}
func Fn32668(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var b,c,d,e,a,f,h,i int32
b=1536
if l1&b==b{a=384
}else{if l1&1024!=0{a=224
}else{c=768
if l1&c==c{a=368
}else{if l1&512!=0{d=376
}else{d=216
}
if l1&256!=0{e=208
}else{e=d
}
a=e
}
}
}
f=a+l0
h= *(*int32)(unsafe.Add(g,uint32(f)+4))
i= *(*int32)(unsafe.Add(g,uint32(f)))
return h-i
}
func Fn32749(m*base.Module,l0 int32)int32{a:=m.M
var c,b int32
c=0
*_u8(a,uint32(l0)+8)=uint8(c)
*_i32(a,uint32(l0)+4)=34
*_i32(a,uint32(l0))=l0+12
b=l0+60
*_u8(a,uint32(b)+24)=uint8(c)
*_i64(a,uint32(b)+16)=8927
*_i64(a,uint32(b)+8)=11884901889
*_i64(a,uint32(b))=4294967291705032713
*_i32(a,uint32(b)+12)=3
*_i32(a,uint32(l0)+76)=c
return l0
}
func Fn32811(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,b,j,k,l,n,o,c,p,q,r,s int32
var d,t int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+28)
b=m.T0[i].(func(*base.Module,int32)int32)(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k)+32)
n=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==n{goto c
}
c= *_i32(a,uint32(b))
p= *_i32(a,uint32(c))
q= *_i32(a,uint32(p)+16)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=r
d:t=m.G0
m.G0=t+32
return d
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:d=0
goto d
}
func Fn32853(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i int32
var b int64
c=0
b=0
*_i64(a,uint32(l0)+8)=b
*_u8(a,uint32(l0)+4)=uint8(c)
*_u16(a,uint32(l0)+16)=uint16(c)
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+48)=b
*_u16(a,uint32(l0)+56)=uint16(c)
*_i32(a,uint32(l0))=25855028
d=2
*_u16(a,uint32(l0)+140)=uint16(d)
e=26254004
*_i32(a,uint32(l0)+136)=e
*_u16(a,uint32(l0)+76)=uint16(d)
*_i32(a,uint32(l0)+72)=e
*_i64(a,uint32(l0)+64)=0
f=1
*_u8(a,uint32(l0)+4)=uint8(f)
Fn35503(m,l0+72)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn35503(m,l0+136)
a=m.M
h=m.ExcPending
if h==0{i=0
*_u16(a,uint32(l0)+200)=uint16(i)
return l0
}
a:return 0
}
func Fn32961(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,e,h,a,f,i,j,g,k,c int32
d=5
e= *(*int32)(unsafe.Add(b,uint32(l0)+48))
if e<=0{c=d
goto a
}
h= *(*int32)(unsafe.Add(b,uint32(l0)))
a=h
f=e
c:i= *(*int32)(unsafe.Add(b,uint32(a)))
if l1==i{goto d
}
b:g=f-1
if g!=0{a=a+12
f=g
goto c
}
c=d
a:return c
e:k= *(*int32)(unsafe.Add(b,uint32(a+8)))
c=k
goto a
d:j= *(*int32)(unsafe.Add(b,uint32(a+4)))
if j==l2{goto e
}
goto b
goto b
}
func Fn33044(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d,e,f,g,c,h,i int32
b= *_i32(a,uint32(l0)+4)
if-1<=b{goto a
}
b:e=Fn35902(m,l0,b+1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
if e==0{goto d
}
g= *_i32(a,uint32(l0)+4)
c=g
e:h= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(h+c<<2))=l1
i= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=i+1
d:return
a:d= *_i32(a,uint32(l0)+8)
if b<d{c=b
goto e
}
goto b
c:return
}
func Fn33058(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n,o,p int32
_=n
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+20)
if c!=0{goto f
}
a:n=Fn35521(m,l0+24)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p=m.G0
m.G0=p+32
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
func Fn33217(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,d,s,j,k,t,f,g,u,h,l,b,n,o,p,c int32
var i,q,v,r int32
e= *_i32(a,uint32(l0)+736)
d= *_i32(a,uint32(l0)+732)
s= *_i32(a,uint32(d)+8)
j=int32(*_i16(a,uint32(d)+4))
if j<0{goto b
}
k=j>>5
c:if e!=k{goto d
}
r= -1
e:return r
b:k=s
goto c
d:t= *_i32(a,uint32(d)+8)
f=int32(*_i16(a,uint32(d)+4))
if f<0{goto f
}
g=f>>5
g:if uint32(g)<=uint32(e){c=65535
goto a
}
u= *_i32(a,uint32(d)+16)
if f&2!=0{goto h
}
h=u
i:l=h+e<<1
b=int32(*_u16(a,uint32(l)))
if b&63488!=55296{c=b
goto a
}
if b&1024==0{goto j
}
if e<=0{c=b
goto a
}
p=int32(*_u16(a,uint32(l-2)))
if p&64512!=55296{c=b
goto a
}
c=b+p<<10-56613888
a:i=c
k:if uint32(i)<65536{goto l
}
q=2
m:v= *_i32(a,uint32(l0)+736)
*_i32(a,uint32(l0)+736)=q+v
r=i
goto e
f:g=t
goto g
h:h=d+6
goto i
j:n=e+1
if n==g{c=b
goto a
}
o=int32(*_u16(a,uint32(h+n<<1)))
if o&64512!=56320{c=b
goto a
}
i=b<<10+o-56613888
goto k
l:q=1
goto m
}
func Fn33240(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{h:=m.M
var b,a,c,d,e,f,g int32
b=0
if l3!= -1{goto a
}
a=b
b:c= *(*int32)(unsafe.Add(h,uint32(l0)))
if c<0{goto c
}
if a==c{g=1
goto d
}
d=0
e:e=d
f=512
f: *(*int32)(unsafe.Add(h,uint32(l0)))=f
g=e
d:return g
a:if l3!=192{d=b
goto e
}
a=256
goto b
c:e=1
f=a
goto f
}
func Fn33374(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n int32
_,_,_=f,h,l
c= *_i32(a,uint32(l3))
if c<=0{goto b
}
c:j=Fn34415(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn34402(m,l0,j)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
b:switch l2{case 0:goto d
case 1:goto e
default:}
*_i32(a,uint32(l3))=1
goto c
e:h=Fn34402(m,l0,l1+20)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
d:d= *_i32(a,uint32(l1)+12)
e=int32(*_u8(a,uint32(l1)+60))
if e!=0{goto f
}
b=d+88
g:f=Fn34402(m,l0,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
f:b=l1+20
goto g
a:return
}
func Fn33392(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,i,c,d,e,f,g,j,k,h int32
b=0
i= *_i32(a,uint32(l3))
if i<=b{goto b
}
h=b
c:return h
b:c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l2))
e= *_i32(a,uint32(l1))
if c!=0{goto d
}
f=1
e:if f!=0{goto f
}
g: *_i32(a,uint32(l3))=1
return 0
a:j=Fn33393(m,l0,e,c,d,g,l3)
a=m.M
k=m.ExcPending
if k!=0{goto h
}
h=j
goto c
d:f=e
goto e
f:g= *_i32(a,uint32(l2)+4)
if d!=0{goto a
}
if g==0{goto a
}
goto g
h:return 0
}
func Fn33425(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,e,c,b,f,g,h,i,j int32
if 12<=uint32(l3){*_i32(a,uint32(l7))=1
return 0
}
if l2&3!=0{b=0
}else{d=base.I32_rem_s(l2,int32(100))
if d!=0{b=12
}else{e=base.I32_rem_s(l2,int32(400))
if e!=0{c=0
}else{c=12
}
b=c
}
}
f=int32(*_i8(a,uint32(b+(l3+25843488))))
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+20)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4,l5,l6,f,l7)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
return i
}
func Fn33433(m*base.Module,l0 int32,l1 float64,l2 int32)int32{a:=m.M
var e,l,f,n,b,o,p,g,h,q,r,c,s,t,u,v int32
var w,x,y,z,A,i int32
var j,k,d float64
e=0
l= *_i32(a,uint32(l2))
if l<=e{goto d
}
i=e
e:return i
d:f=Fn34278(m,256)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if f==0{goto f
}
b=Fn32111(m,f,l0,l2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l2))
if p<=0{goto g
}
a:u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+48)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,b,l2)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y= *_i32(a,uint32(b))
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A==0{i=w
goto e
}
b:return 0
f: *_i32(a,uint32(l2))=7
return 0
h: *_i32(a,uint32(l2))=1
goto a
g:j=float64(1.838821689216e+17)
if base.F64_gt(l1,j)!=0{goto i
}
k=float64(-1.84303902528e+17)
if base.F64_lt(l1,k)!=0{goto j
}
q=Fn34592(m,l1)
a=m.M
if q!=0{goto h
}
r=int32(*_u8(a,uint32(b)+140))
d=l1
c=r
c: *_f64(a,uint32(b)+128)=d
s=c&240|9
*_u8(a,uint32(b)+140)=uint8(s)
base.MemoryFill(m,b+4,int32(0),int32(120))
t=2
*_u8(a,uint32(b)+124)=uint8(t)
goto a
i:g=int32(*_u8(a,uint32(b)+140))
if g&16!=0{d=j
c=g
goto c
}
*_i32(a,uint32(l2))=1
goto a
j:h=int32(*_u8(a,uint32(b)+140))
if h&16!=0{d=k
c=h
goto c
}
*_i32(a,uint32(l2))=1
goto a
}
func Fn33477(m*base.Module,l0 int32){a:=m.M
var b,e,f,g,c,h,i,j,d,k,l,n int32
_=h
b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+8)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+12)
if d!=0{goto g
}
b: *_i32(a,uint32(l0)+12)=0
*_i64(a,uint32(l0)+4)=0
return
c:e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e)+4)
m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
g=m.ExcPending
if g==0{goto d
}
a:return
e:h=Fn35521(m,c+24)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn33742(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto f
g:k= *_i32(a,uint32(d))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn33515(m*base.Module,l0 int32,l1 float64,l2 int32){a:=m.M
var j,b,k,e,f,l,n,c,o,p,q,g,r,s,t int32
var h,i,d float64
j= *_i32(a,uint32(l2))
if 0<j{goto b
}
b= *_i32(a,uint32(l0)+76)
if b==0{goto d
}
k= *_i32(a,uint32(l2))
if k<=0{goto e
}
a:q= *_i32(a,uint32(l2))
if 0<q{goto b
}
*_f64(a,uint32(l0)+328)=l1
g=1
*_u8(a,uint32(l0)+352)=uint8(g)
r= *_i32(a,uint32(l0)+76)
s=Fn31686(m,r,g,l2)
a=m.M
t=m.ExcPending
if t!=0{goto f
}
*_i32(a,uint32(l0)+340)=s
b:return
d: *_i32(a,uint32(l2))=1
return
g: *_i32(a,uint32(l2))=1
goto a
e:h=float64(1.838821689216e+17)
if base.F64_gt(l1,h)!=0{goto h
}
i=float64(-1.84303902528e+17)
if base.F64_lt(l1,i)!=0{goto i
}
l=Fn34592(m,l1)
a=m.M
if l!=0{goto g
}
n=int32(*_u8(a,uint32(b)+140))
d=l1
c=n
c: *_f64(a,uint32(b)+128)=d
o=c&240|9
*_u8(a,uint32(b)+140)=uint8(o)
base.MemoryFill(m,b+4,int32(0),int32(120))
p=2
*_u8(a,uint32(b)+124)=uint8(p)
goto a
h:e=int32(*_u8(a,uint32(b)+140))
if e&16!=0{d=h
c=e
goto c
}
*_i32(a,uint32(l2))=1
goto a
i:f=int32(*_u8(a,uint32(b)+140))
if f&16!=0{d=i
c=f
goto c
}
*_i32(a,uint32(l2))=1
goto a
f:return
}
func Fn33527(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,i,c,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+324)
if b!=0{goto d
}
e:c=Fn34278(m,840)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c!=0{goto f
}
b: *_i32(a,uint32(l0)+324)=c
l=m.G0
m.G0=l+32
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
f:Fn33603(m,c,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn33622(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,c int32
d= *_i32(a,uint32(l1))
if d<=0{goto c
}
c=0
d:return c
c:Fn35368(m,28248920)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+836)
if f!=0{goto b
}
b=Fn34278(m,44)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{goto e
}
h=Fn33732(m,b,l0+76)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+836)=h
b:j= *(*int32)(unsafe.Add(a,_consts[176]))
Fn37808(m,j)
a=m.M
k= *_i32(a,uint32(l0)+836)
c=k
goto d
a:return 0
e: *_i32(a,uint32(l1))=7
goto b
}
func Fn33656(m*base.Module,l0 int32){a:=m.M
var d,e,f,c,b,g,h,i,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
c= *_i32(a,uint32(l0)+4)
if c<=1{goto b
}
*_i32(a,uint32(l0)+4)=c-1
c:k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0))
if b!=0{goto d
}
e:Fn34280(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
goto c
d:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{goto e
}
f:return
}
func Fn33759(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
_=i
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25887664
b= *_i32(a,uint32(l0)+76)
if b!=0{goto b
}
c: *_i32(a,uint32(l0))=25887556
i=Fn35521(m,l0+4)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k=m.G0
m.G0=k+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return 0
}
func Fn33762(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,k,h,l,n,o,p,q,b,c,e,r,i,s,t,u int32
var v,w,x,y,z,A,B,C,D,E,F,G,H,I,J,K int32
var d,j,L,N,O,P,f int32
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
}else{b= *_i32(a,uint32(l0)+76)
c= *_i32(a,uint32(l1)+76)
e=0
if b==c{j=1
}else{r= *_i32(a,uint32(b))
i=4
s= *_i32(a,uint32(r-i))
t= *_i32(a,uint32(s)+4)
u= *_i32(a,uint32(c))
v= *_i32(a,uint32(u-i))
w= *_i32(a,uint32(v)+4)
if t!=w{d=e
}else{x= *_i32(a,uint32(b)+4)
y= *_i32(a,uint32(c)+4)
if x!=y{d=e
}else{z= *_i32(a,uint32(b)+8)
A= *_i32(a,uint32(c)+8)
if z!=A{d=e
}else{B= *_i32(a,uint32(b)+12)
C= *_i32(a,uint32(c)+12)
if B!=C{d=e
}else{D= *_i32(a,uint32(b)+16)
E= *_i32(a,uint32(c)+16)
if D!=E{d=e
}else{F= *_i32(a,uint32(b)+20)
G= *_i32(a,uint32(c)+20)
if F!=G{d=e
}else{H= *_i32(a,uint32(b)+24)
I= *_i32(a,uint32(c)+24)
if H!=I{d=e
}else{J= *_i32(a,uint32(b)+28)
K= *_i32(a,uint32(c)+28)
d=base.B2i32(J==K)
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
}else{L= *_i32(a,uint32(l0)+80)
N= *_i32(a,uint32(l1)+80)
if L!=N{f=g
}else{O= *_i32(a,uint32(l0)+84)
P= *_i32(a,uint32(l1)+84)
f=base.B2i32(O==P)
}
}
}
return f
}
func Fn33779(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,g,c int32
var h,d,i float64
b=0
e= *_i32(a,uint32(l0)+80)
if e<=b{c=b
}else{f= *_i32(a,uint32(l0)+84)
if f==0{c=b
}else{h= *_f64(a,uint32(f+e<<3-8))
g= *_i32(a,uint32(l0)+76)
if g==2{d=h
}else{d=base.F64_sub(h,base.F64_convert_i32_s(l1))
}
if g!=0{i=d
}else{i=base.F64_sub(d,base.F64_convert_i32_s(l2))
}
*_f64(a,uint32(l3))=i
c=1
}
}
return c
}
func Fn33785(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25887940
b= *_i32(a,uint32(l0)+16)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+20)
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
func Fn33898(m*base.Module)int32{a:=m.M
var c,e,f,g,d,h,i,j,b int32
c= *(*int32)(unsafe.Add(a,_consts[177]))
if c!=0{goto c
}
d: *(*int32)(unsafe.Add(a,_consts[177]))=0
d= *(*int32)(unsafe.Add(a,_consts[178]))
if d!=0{goto e
}
b:b=0
*(*int32)(unsafe.Add(a,_consts[179]))=b
*(*int32)(unsafe.Add(a,_consts[178]))=b
*(*int32)(unsafe.Add(a,_consts[180]))=b
return 1
c:e=Fn35414(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn33742(m,e)
a=m.M
g=m.ExcPending
if g==0{goto d
}
a:return 0
e:h=Fn35414(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn33742(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn34012(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0)+8)=25890616
*_i32(a,uint32(l0)+4)=25890584
*_i32(a,uint32(l0))=25890520
*_i32(a,uint32(l0)+12)=26254004
*_i64(a,uint32(l0)+84)= -1
*_i32(a,uint32(l0)+80)=l4
*_i32(a,uint32(l0)+76)=l5
b=2
*_u16(a,uint32(l0)+16)=uint16(b)
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+12)
m.T0[d].(func(*base.Module,int32,int32,int32,int32))(m,l1,l2,l3,l0+12)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return l0
}
func Fn34037(m*base.Module,l0 int32){a:=m.M
var d,e,f,c,b,g,h,i,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25890764
c=l0-4
*_i32(a,uint32(c))=25890712
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:Fn33742(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{goto c
}
d:return
}
func Fn34097(m*base.Module,l0 int32)int32{a:=m.M
var i,c,b,j,e,k,d,f,g,h,l,n,o,p int32
_=n
i=m.G0
c=i-80
m.G0=c
*_i32(a,uint32(c)+12)=25891660
b=c+16
j=8
*_u16(a,uint32(b)+4)=uint16(j)
*_i32(a,uint32(b))=26254004
e= *_i32(a,uint32(c+12))
if e==0{goto b
}
d=Fn35766(m,e)
a=m.M
f=int32(*_u16(a,uint32(b)+4))
if d<=1023{goto c
}
*_i32(a,uint32(b)+8)=d
g=f| -32
d: *_i32(a,uint32(b)+16)=e
*_u16(a,uint32(b)+4)=uint16(g)
*_i32(a,uint32(b)+12)=d+1
e:h=Fn34166(m,l0,b,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35521(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=p
*_i32(a,uint32(h))=25891688
m.G0=c+80
return h
b:k=2
*_u16(a,uint32(b)+4)=uint16(k)
goto e
c:g=f&31|d<<5
goto d
a:return 0
}
func Fn34196(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,c,e,f,g,h,i int32
d=m.G0
b=d-16
m.G0=b
c=Fn34194(m,l0,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c!=0{goto c
}
b:Fn35503(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d:m.G0=b+16
return
e: *_i32(a,uint32(b)+12)=c
Fn35513(m,l1,1,b+12,-1)
a=m.M
h=m.ExcPending
if h==0{i= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=i
goto d
}
a:return
c:f= *_i32(a,uint32(l2))
if f<=0{goto e
}
goto b
goto b
}
func Fn34331(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b int32
c=int32(*_u16(a,uint32(l3)))
if uint32(c)<20{goto a
}
d=int32(*_u8(a,uint32(l3)+4))
if d!=0{goto a
}
e=int32(*_u8(a,uint32(l3)+5))
if e!=0{goto a
}
f=int32(*_u8(a,uint32(l3)+8))
if f!=78{goto a
}
g=int32(*_u8(a,uint32(l3)+9))
if g!=114{goto a
}
h=int32(*_u8(a,uint32(l3)+10))
if h!=109{goto a
}
i=int32(*_u8(a,uint32(l3)+11))
if i!=50{goto a
}
j=int32(*_u8(a,uint32(l3)+12))
if j==5{b=1
goto b
}
a:b=0
b:return b
}
func Fn34420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,b,c,g,h,d,i,j int32
e=int32(*_u8(a,uint32(l0)+4))
switch e{case 0:d=9844351
goto a
case 1:goto c
case 2:goto d
default:}
base.Wasm_trap_unreachable()
for{}
a:i=Fn35298(m,d,l1,l2,l3,l4)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
return i
c:d=l0+19
goto a
d:f= *_i32(a,uint32(l0)+28)
b= *_i32(a,uint32(f)+4)
if b!=0{goto e
}
c=9844351
f:g=Fn35298(m,c,l1,l2,l3,l4)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
return g
e:c=b
goto f
b:return 0
}
func Fn34427(m*base.Module,l0 int32)int32{a:=m.M
var i,d,e,f,g,b,j,h,c int32
i=int32(*_u8(a,uint32(l0)+4))
switch i{case 0:c=9844351
goto a
case 1:goto b
case 2:goto c
default:}
base.Wasm_trap_unreachable()
for{}
a:return c
b:c=l0+19
goto a
c:d= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(d)+8)
if e!=0{c=e
goto a
}
f=9844351
g= *_i32(a,uint32(d)+4)
if g!=0{goto d
}
b=f
e:j=int32(*_u8(a,uint32(b)))
if j==64{goto f
}
h=b
g:return h
d:b=g
goto e
f:h=f
goto g
}
func Fn34470(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,f,g,h,i,j,d,k,l,n,o,b int32
c=0
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l1))
g=Fn37990(m,e,f)
a=m.M
if g!=0{b=c
}else{h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l1)+4)
j=Fn37990(m,h,i)
a=m.M
if j!=0{b=c
}else{d= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l1)+16)
if d!=k{b=c
}else{if 0<d{b=1
}else{l= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l1)+8)
o=Fn37990(m,l,n)
a=m.M
b=base.B2i32(o==0)
}
}
}
}
return b
}
func Fn34476(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,c,h,i,j,k,l,n int32
_=l
*_i32(a,uint32(l0))=25898480
b= *_i32(a,uint32(l0)+72)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+84)
if c!=0{goto e
}
f:l=Fn35521(m,l0+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return l0
c:d=int32(*_u8(a,uint32(b)+8))
if d!=0{goto g
}
h:Fn33742(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto d
g:e= *_i32(a,uint32(b))
Fn34280(m,e)
a=m.M
f=m.ExcPending
if f==0{goto h
}
a:return 0
e:h=int32(*_u8(a,uint32(c)+8))
if h!=0{goto i
}
b:Fn33742(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto f
i:i= *_i32(a,uint32(c))
Fn34280(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn34534(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,z,A,q,d,B,C,D,E,F,G,H,j,h,I int32
var o,J,e,K,L,r,f,N,O,g,P,Q,R,S,T,U int32
var k,V,c,s,t,W,X,Y,Z,u,v,w,x,y,aa,i int32
var p,l int32
n=1
b= *_i32(a,uint32(l0)+4)
z=int32(*_u16(a,uint32(b)+4))
if l1<z{l=n
goto c
}
if uint32(l1)<=65535{goto g
}
h:if l1&-1024!=55296{goto i
}
o=1
J=int32(*_u16(a,uint32(b)+22))
if uint32(o)<uint32(J){c=o
goto b
}
e=o
j:K=int32(*_u16(a,uint32(b)+30))
if uint32(K)<=uint32(e){i=0
goto a
}
L=int32(*_u16(a,uint32(b)+26))
if uint32(L)<=uint32(e){c=e
goto b
}
r=e&6
if 3<=uint32(r){goto k
}
p=int32(uint32(r)>>1)
f:l=base.B2i32(uint32(p)<2)
c:return l
g:A= *_i32(a,uint32(b)+40)
q=int32(*_u8(a,uint32(A+int32(uint32(l1)>>8))))
if q==0{l=n
goto c
}
if int32(1)<<(uint(int32(uint32(l1)>>5)&7)%32)&q==0{l=n
goto c
}
goto h
a:p=i
goto f
b:s=0
t=c&65535
W=int32(*_u16(a,uint32(b)+10))
if uint32(t)<=uint32(W){i=s
goto a
}
X=int32(*_u16(a,uint32(b)+12))
if t==X|1{i=s
goto a
}
Y= *_i32(a,uint32(b)+36)
Z=int32(*_u16(a,uint32(b)+22))
u=int32(*_u16(a,uint32(b)+26))
if uint32(c&65535)<uint32(u){goto l
}
v=Z+(c-u)
m:w=Y+v&65534
x=int32(*_u16(a,uint32(w)))
y=int32(uint32(x)>>8)
if x&128==0{i=y
goto a
}
aa=int32(*_u8(a,uint32(w-1)))
i=aa<<8|y
goto a
i:d= *_i32(a,uint32(b)+32)
B= *_i32(a,uint32(d)+4)
if uint32(l1)<=65535{goto n
}
if uint32(l1)<=1114111{goto o
}
H= *_i32(a,uint32(d)+12)
j=H-1
d:h=int32(*_u16(a,uint32(B+j<<1)))
I=int32(*_u16(a,uint32(b)+22))
if uint32(h)<uint32(I){c=h
goto b
}
if uint32(h)<64512{e=h
goto j
}
p=int32(uint32(h)>>1)&255*257
goto f
n:C= *_i32(a,uint32(d))
D=int32(*_u16(a,uint32(C+int32(uint32(l1)>>5)&134217726)))
j=D+l1&63
goto d
o:E= *_i32(a,uint32(d)+16)
if!(E<=l1){G=Fn35190(m,d,l1)
a=m.M
j=G
goto d
}
F= *_i32(a,uint32(d)+12)
j=F-2
goto d
k:f= *_i32(a,uint32(b)+32)
N= *_i32(a,uint32(f)+4)
O=int32(*_u16(a,uint32(b)+24))
g=l1+int32(uint32(e)>>3)-O
if uint32(g)<=65535{goto p
}
if uint32(g)<=1114111{goto q
}
U= *_i32(a,uint32(f)+12)
k=U-1
e:V=int32(*_u16(a,uint32(N+k<<1)))
c=V
goto b
p:P= *_i32(a,uint32(f))
Q=int32(*_u16(a,uint32(P+int32(uint32(g)>>5)&134217726)))
k=Q+g&63
goto e
q:R= *_i32(a,uint32(f)+16)
if!(R<=g){T=Fn35190(m,f,g)
a=m.M
k=T
goto e
}
S= *_i32(a,uint32(f)+12)
k=S-2
goto e
l:v=c
goto m
}
func Fn34597(m*base.Module,l0 float64)float64{var b int64
var c,a float64
b=base.I64_reinterpret_f64(l0)
if 9218868437227405312<uint64(b&9223372036854775807){a=math.Float64frombits(uint64(0x7ff8000000000000))
goto a
}
c=math.Float64frombits(uint64(0x7ff0000000000000))
if base.F64_eq(base.F64_abs(l0),c)!=0{a=c
goto a
}
if b<0{goto b
}
a=base.F64_floor(l0)
a:return a
b:return base.F64_ceil(l0)
}
func Fn34643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,d,e,f,g,b,h,i,j,k,l,n,o,p int32
var q,r int64
_=k
c= *_i32(a,uint32(l6))
if 0<c{goto b
}
Fn35793(m,l1,base.I64_extend_i32_s(l2))
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn35795(m,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
q=Fn35792(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if l3<=base.I32_wrap_i64(q){goto b
}
b=e
c:h= *_i32(a,uint32(l0)+4)
i=Fn35425(m,h,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto b
}
k=Fn35789(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35795(m,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
r=Fn35792(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if base.I32_wrap_i64(r)<l3{b=n
goto c
}
b:return 0
a:return 0
}
func Fn34668(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j int32
var c,k int64
_=f
d= *_i32(a,uint32(l2))
if 0<d{goto b
}
if l1!=0{goto c
}
d: *_i32(a,uint32(l2))=1
b:return l0
c:b=l0+112
c=Fn35792(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35799(m,b,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l2))
if 0<h{goto b
}
Fn35793(m,b,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
k=Fn35792(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if k==c{goto b
}
goto d
a:return 0
}
func Fn34737(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,c,g,b,h,i,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25987336
c= *_i32(a,uint32(l0)+4)
if c!=0{goto c
}
d:b= *_i32(a,uint32(l0)+8)
if b!=0{goto e
}
a:k=m.G0
m.G0=k+32
return l0
b:base.Wasm_trap_unreachable()
for{}
c:Fn35641(m,c)
a=m.M
g=m.ExcPending
if g==0{goto d
}
f:return 0
e:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
goto a
goto a
}
func Fn34745(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q int32
_,_=h,k
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+36)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=47
*_u16(a,uint32(b)+14)=uint16(j)
k=Fn35502(m,l1,b+14,0,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+20)
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
m.G0=b+16
return p
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34761(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
_=g
c=l3
d= *_i32(a,uint32(l4))
if 0<d{goto a
}
if l1==0{goto b
}
e=int32(*_u8(a,uint32(l2)+4))
if e&1!=0{goto b
}
b=Fn34278(m,76)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
if b==0{goto a
}
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=25987524
g=Fn35514(m,b+8,l2)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
*_u8(a,uint32(b)+72)=uint8(c)
return b
a:return 0
b: *_i32(a,uint32(l4))=1
goto a
c:return 0
}
func Fn34764(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
Fn35368(m,28250416)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+64)
m.T0[g].(func(*base.Module,int32))(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+72)
m.T0[j].(func(*base.Module,int32))(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[181]))
Fn37808(m,l)
a=m.M
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+16)
m.T0[o].(func(*base.Module,int32))(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=m.G0
m.G0=q+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn34794(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,f,b,c,g,h,i,j,k,l,n,o,p int32
_,_=h,o
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
b=f-48
m.G0=b
c=Fn34399(m,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn34462(m,l2,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+84)
l=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,c,-1,base.B2i32(l3==0),l4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn34397(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
m.G0=b+48
return l
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34807(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,j,k,b,l,g,d,n,o,p,e,f int32
c=0
h= *_i32(a,uint32(l1))
if c<h{f=c
goto a
}
i= *_i32(a,uint32(l0)+108)
j= *_i32(a,uint32(i)+72)
k= *_i32(a,uint32(l0)+112)
if j!=k{goto c
}
b= *_i32(a,uint32(l0)+140)
l= *_i32(a,uint32(l0)+120)
if l<=b{f=c
goto a
}
*_i32(a,uint32(l0)+140)=b+1
g=l0+116
d=0
if b<d{e=d
goto b
}
n= *_i32(a,uint32(g)+4)
if n<=b{e=d
goto b
}
o= *_i32(a,uint32(g)+12)
p= *_i32(a,uint32(o+b<<2))
e=p
b:f=e
a:return f
c: *_i32(a,uint32(l1))=25
return 0
}
func Fn34817(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,b,c,t,h,i,l,n,u,d,v,j,e,k,o,f int32
var w,p,x,q,r,y,z,A,g int32
s=m.G0
b=s-32
m.G0=b
c=0
t= *_i32(a,uint32(l4))
if c<t{g=c
goto a
}
h=l0+72
i=0
l=2147483647
n=20
u=m.G0
d=u-16
m.G0=d
if b==0{q=i
goto c
}
v= *_i32(a,uint32(h)+8)
j=int32(*_i16(a,uint32(h)+4))
if j<0{goto d
}
e=j>>5
e:if i<e{goto f
}
k=e
g:o=e-k
if l<o{goto h
}
f=o
i:if f<=n{goto j
}
k: *_i32(a,uint32(d)+12)=0
x=Fn35781(m,b,n,f,d+12)
a=m.M
q=x
c:m.G0=d+16
if 19<q{g=c
goto a
}
r=Fn34278(m,12)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if r==0{g=c
goto a
}
z=Fn34736(m,r,b,l1,l4)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
g=z
a:m.G0=b+32
return g
d:e=v
goto e
f:k=i
goto g
h:f=l
goto i
j:w= *_i32(a,uint32(h)+16)
if j&2!=0{goto l
}
p=w
m:Fn35272(m,k<<1+p,b,f)
a=m.M
goto k
l:p=l0+78
goto m
b:return 0
}
func Fn34819(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n int32
_=i
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25988460
b= *_i32(a,uint32(l0)+72)
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+72)=0
i=Fn35521(m,l0+76)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn34784(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=m.G0
m.G0=n+32
return k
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
func Fn34822(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,b,h,i,j,k int32
_=i
c= *_i32(a,uint32(l2))
if c<=0{goto c
}
d:return
c:d=int32(*_u8(a,uint32(l0)+68))
if d&1!=0{goto e
}
g= *_i32(a,uint32(l1))
b=Fn34278(m,64)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto f
}
b:Fn35252(m,g,b,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto d
e:e= *_i32(a,uint32(l1))
Fn35259(m,e,l0+76)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
f:i=Fn35514(m,b,l0+76)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn34825(m*base.Module,l0 int32){a:=m.M
var g,h,i,d,e,b,c,j,f,k,l,n int32
g=m.G0
h=m.G4
if g-h<65536{goto a
}
i=m.G0
m.G0=i-32
d= *_i32(a,uint32(l0)+8)
e=1
*_i32(a,uint32(l0)+8)=d-e
if d==e{goto b
}
c:n=m.G0
m.G0=n+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+12)
if b!=0{goto d
}
c=l0
e:j= *_i32(a,uint32(c))
if b!=0{goto f
}
f=4
g:k= *_i32(a,uint32(j+f))
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto h
}
goto c
d:c=b
goto e
f:f=12
goto g
h:return
}
func Fn34837(m*base.Module,l0 int32)int32{b:=m.M
var a,h,i,d,e,j,f,g,k,l,n int32
var c int64
_=l
a=Fn34278(m,152)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:c=0
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
i=0
*(*uint8)(unsafe.Add(b,uint32(a)+20))=uint8(i)
*(*int64)(unsafe.Add(b,uint32(a)+12))=4294967321
*(*int64)(unsafe.Add(b,uint32(a)+32))=c
*(*int64)(unsafe.Add(b,uint32(a)+40))=c
*(*int64)(unsafe.Add(b,uint32(a)+48))=4785074604081152
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+52
*(*int32)(unsafe.Add(b,uint32(a)+4))=26253776
*(*int32)(unsafe.Add(b,uint32(a)))=26253720
d= *(*int32)(unsafe.Add(b,_consts[182]))
if d!=0{goto d
}
e=28250520
e:Fn35434(m,a,e)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[183])))
if f!=0{goto f
}
g=28250520
g:Fn35434(m,a,g)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn35455(m,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
goto c
d:e=d
goto e
f:g=f
goto g
}
func Fn34973(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b=0
*_i32(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=26224340
*_i32(a,uint32(l0))=26224548
c= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+20)=c
return l0
}
func Fn34999(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
if l0==28{goto a
}
if uint32(l0)<=28{goto b
}
c:return
a: *(*int32)(unsafe.Add(a,_consts[184]))=l1
return
b:Fn35368(m,0)
a=m.M
b=m.ExcPending
if b==0{*_i32(a,uint32(l0<<2)+uint32(_consts[185]))=l1
c= *(*int32)(unsafe.Add(a,_consts[186]))
Fn37808(m,c)
a=m.M
goto c
}
return
}
func Fn35004(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,d,e,c,f,g,h,i int32
b=l2
d= *_i32(a,uint32(l3))
if d<=0{goto a
}
b:return
a:e= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(e)+12)
f=int32(*_i8(a,uint32(c)+71))
if b<=f{goto c
}
d: *_i32(a,uint32(l3))=1
return
e:if b!=0{goto f
}
g:i=0
*_u8(a,uint32(l0)+66)=uint8(i)
*_u8(a,uint32(l0)+61)=uint8(b)
goto b
c:g=int32(*_i8(a,uint32(c)+70))
if g<=b{goto e
}
goto d
f:h= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,h,l1,b)
goto g
}
func Fn35063(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,e,f,g,h,i,j,k,a int32
c=0
d=int32(*(*uint16)(unsafe.Add(b,uint32(l3))))
if uint32(d)<20{a=c
}else{e=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+4)))
if e!=0{a=c
}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+5)))
if f!=0{a=c
}else{g=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+8)))
if g!=67{a=c
}else{h=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+9)))
if h!=118{a=c
}else{i=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+10)))
if i!=65{a=c
}else{j=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+11)))
if j!=108{a=c
}else{k=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+12)))
a=base.B2i32(k==3)
}
}
}
}
}
}
}
return a
}
func Fn35230(m*base.Module,l0 int32){a:=m.M
var c,d,e,f int32
var b int64
if l0!=0{goto c
}
d:return
c:if l0==0{goto a
}
c= *_i32(a,uint32(l0)+20)
if c==0{goto a
}
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
*_i64(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+4)=0
a:e=int32(*_u8(a,uint32(l0)+12))
if e!=0{goto e
}
b=0
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
*_i32(a,uint32(l0)+24)= -1
goto d
b:return
e:Fn34280(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
}
func Fn35233(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,c,h,i,d,j,k,l int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l0!=0{goto d
}
a:l=m.G0
m.G0=l+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b= *_i32(a,uint32(l0)+8)
if b!=0{goto e
}
Fn34280(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
e:c= *_i32(a,uint32(l0))
if c!=0{goto f
}
d=b
g:m.T0[d].(func(*base.Module,int32))(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
f:Fn34280(m,c)
a=m.M
h=m.ExcPending
if h==0{i= *_i32(a,uint32(l0)+8)
d=i
goto g
}
b:return
}
func Fn35237(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,g,c,h,i,b,j int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto c
}
g= *_i32(a,uint32(l2))
if g<=0{goto d
}
e:b=0
a:j=m.G0
m.G0=j+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:b=0
goto a
d:c= *_i32(a,uint32(l0)+16)
if c==0{*_i32(a,uint32(l2))=16
goto e
}
h=m.T0[c].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
i=m.ExcPending
if i==0{b=h
goto a
}
return 0
}
func Fn35377(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,e,f,g,h,i,j,k,a int32
c=0
d=int32(*(*uint16)(unsafe.Add(b,uint32(l3))))
if uint32(d)<20{a=c
}else{e=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+4)))
if e!=0{a=c
}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+5)))
if f!=0{a=c
}else{g=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+8)))
if g!=117{a=c
}else{h=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+9)))
if h!=110{a=c
}else{i=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+10)))
if i!=97{a=c
}else{j=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+11)))
if j!=109{a=c
}else{k=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+12)))
a=base.B2i32(k==1)
}
}
}
}
}
}
}
return a
}
func Fn35402(m*base.Module,l0 int32)int32{a:=m.M
var b int64
var c int32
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
return l0
}
func Fn35412(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,c,h,i int32
d= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(l0)+48)
if d|e!=0{goto a
}
f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(f))=1114112
*_i32(a,uint32(l0)+16)=1
b= *_i32(a,uint32(l0)+36)
if b!=0{goto b
}
c:c= *_i32(a,uint32(l0)+44)
if c==0{goto a
}
Fn35875(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
a:i=1
*_u8(a,uint32(l0)+20)=uint8(i)
return
b:Fn34280(m,b)
a=m.M
g=m.ExcPending
if g==0{*_i64(a,uint32(l0)+36)=0
goto c
}
d:return
}
func Fn35413(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,e,b,f,d,g,h,i int32
c= *_i32(a,uint32(l0)+36)
if c!=0{goto b
}
c:b=Fn34278(m,l2<<1+2)
a=m.M
f=m.ExcPending
if f!=0{goto d
}
*_i32(a,uint32(l0)+36)=b
if b!=0{goto e
}
f:return
b:Fn34280(m,c)
a=m.M
e=m.ExcPending
if e==0{*_i64(a,uint32(l0)+36)=0
goto c
}
d:return
e: *_i32(a,uint32(l0)+40)=l2
if l2<=0{goto a
}
d=l2<<1
if d==0{goto a
}
base.MemoryCopy(m,b,l1,d)
a:g= *_i32(a,uint32(l0)+36)
h= *_i32(a,uint32(l0)+40)
i=0
*_u16(a,uint32(g+h<<1))=uint16(i)
goto f
}
func Fn35438(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,c,h,i int32
d= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(l0)+48)
if d|e==0{goto b
}
c:return l0
b:f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(f))=1114112
*_i32(a,uint32(l0)+16)=1
b= *_i32(a,uint32(l0)+36)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+44)
if c!=0{goto f
}
a:i=0
*_u8(a,uint32(l0)+20)=uint8(i)
goto c
d:Fn34280(m,b)
a=m.M
g=m.ExcPending
if g==0{*_i64(a,uint32(l0)+36)=0
goto e
}
g:return 0
f:Fn35875(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto g
}
goto a
goto a
}
func Fn35447(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,g,a,c,d,f,h int32
e=0
g=m.G0
a=g-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=1114112
if e<l1{c=l1
}else{c=e
}
if 1114111<=c{d=1114111
}else{d=c
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=d
*(*int32)(unsafe.Add(b,uint32(a)+8))=d+1
f=2
Fn35442(m,l0,a+4,f,f)
b=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=a+16
return
}
func Fn35476(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b int64
var c,d,e int32
b=0
*_i64(a,uint32(l0)+24)=b
c=0
*_u8(a,uint32(l0)+20)=uint8(c)
*_i64(a,uint32(l0)+12)=4294967321
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+40)=b
*_i32(a,uint32(l0)+48)=c
*_i32(a,uint32(l0)+8)=l0+52
*_i32(a,uint32(l0)+4)=26253776
*_i32(a,uint32(l0))=26253720
d=Fn35475(m,l0,l1,l2,1,l3,l4)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn35520(m*base.Module,l0 int32)int32{b:=m.M
var d,e,f,a,g,h,i,j,k,l,n,c,o int32
_=h
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=Fn34278(m,64)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a!=0{goto c
}
d:c=0
e:o=m.G0
m.G0=o+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:h=Fn35514(m,a,l0)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j=int32(*(*uint8)(unsafe.Add(b,uint32(a)+4)))
if j&1==0{goto f
}
k= *(*int32)(unsafe.Add(b,uint32(a)))
l= *(*int32)(unsafe.Add(b,uint32(k)+4))
m.T0[l].(func(*base.Module,int32))(m,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
goto d
f:c=a
goto e
}
func Fn35590(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,e,f,g,h,i,j,k,a int32
c=0
d=int32(*(*uint16)(unsafe.Add(b,uint32(l3))))
if uint32(d)<20{a=c
}else{e=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+4)))
if e!=0{a=c
}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+5)))
if f!=0{a=c
}else{g=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+8)))
if g!=76{a=c
}else{h=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+9)))
if h!=97{a=c
}else{i=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+10)))
if i!=121{a=c
}else{j=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+11)))
if j!=111{a=c
}else{k=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+12)))
a=base.B2i32(k==1)
}
}
}
}
}
}
}
return a
}
func Fn35600(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,b,c,h,i,j,k,l,n,d int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=0
c=Fn34339(m,l2-35,b+12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+12)
if i<=0{goto c
}
d=0
d:m.G0=b+16
return d
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+68)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=base.B2i32(l!=0)
goto d
}
func Fn35647(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,e,b int32
c= -1
if l1==0{b=c
goto a
}
f= *_i32(a,uint32(l1))
if 0<f{b=c
goto a
}
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+88)
if d&-268435456!=1879048192{goto c
}
e=4
b=d<<(uint(e)%32)>>(uint(e)%32)
a:return b
b: *_i32(a,uint32(l1))=1
return-1
c: *_i32(a,uint32(l1))=17
return-1
}
func Fn35671(m*base.Module,l0 int32)int32{a:=m.M
var i,b,e,f,c,d,j,k,g,l,n,h int32
i=m.G0
b=i-16
m.G0=b
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e))
*_i32(a,uint32(b)+12)=f
c= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+4)=f
d= *_i32(a,uint32(b+4))
if d==0{g=0
}else{j=Fn37997(m,d)
a=m.M
k=Fn35783(m,d,j)
a=m.M
g=k
}
*_i32(a,uint32(b))=c
*_i32(a,uint32(b)+8)=c
if c==0{h=0
}else{l=Fn37997(m,c)
a=m.M
n=Fn35783(m,c,l)
a=m.M
h=n
}
m.G0=b+16
return g+h*37
}
func Fn35690(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,h,i,f,j,g,k,d,e int32
c=0
b= *_i32(a,uint32(l0)+4)
if b==c{goto a
}
h= *_i32(a,uint32(b)+104)
i= *_i32(a,uint32(b)+108)
if i-1<=h{d=c
e=0
goto b
}
f=Fn35654(m,b,b+112,l2)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
if f==0{goto a
}
g= *_i32(a,uint32(f))
k=Fn37997(m,g)
a=m.M
d=g
e=k
b:if l1!=0{goto d
}
e:return d
a:d=c
e=0
goto b
c:return 0
d: *_i32(a,uint32(l1))=e
goto e
}
func Fn35780(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e int32
if l3==0{goto a
}
if l2<0{goto a
}
b= *_i32(a,uint32(l3))
if 0<b{goto a
}
if l2<l1{goto b
}
if l1==l2{goto c
}
d=15
d:e=d
e: *_i32(a,uint32(l3))=e
a:return l2
b:c=0
*_u16(a,uint32(l0+l2<<1))=uint16(c)
if b== -124{e=c
goto e
}
goto a
c:d= -124
goto d
}
func Fn35873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,c,e int32
*_i32(a,uint32(l0)+20)=l2
*_i32(a,uint32(l0)+16)=l1
b=0
*_i32(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=26276404
d= *_i32(a,uint32(l3))
if d<=b{goto a
}
b:return l0
a:c=Fn34278(m,32)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
*_i32(a,uint32(l0)+12)=c
if c==0{goto d
}
*_i32(a,uint32(l0)+8)=8
goto b
c:return 0
d: *_i32(a,uint32(l3))=7
return l0
}
func Fn35901(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,c,k,d,b,e,l,f,g,n,h,i int32
if 0<=l1{j= *_i32(a,uint32(l0)+4)
c=j-1
if l1<c{k= *_i32(a,uint32(l0)+16)
d=l1
b=k+l1<<2
for{e=b+4
l= *_i32(a,uint32(e))
*_i32(a,uint32(b))=l
f=1
g=d+f
n= *_i32(a,uint32(l0)+4)
h=n-f
if g<h{d=g
b=e
continue
}
break
break
}
i=h
}else{i=c
}
*_i32(a,uint32(l0)+4)=i
}else{}
return
}
func Fn36113(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c,e,f,g int32
_=e
if l0!=0{goto b
}
Fn37790(m,9260818,9130324,755,8902922)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9560280,9130324,756,8902922)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+4)
d=int32(*_u16(a,uint32(b)))
if d!=3{goto c
}
c= *_i32(a,uint32(b)+12)
if c!= -1{goto d
}
e:return 0
d:e=Fn14042(m,c)
a=m.M
goto e
a:return 0
}
func Fn36119(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,k,g,d,e,l,n,h,i,j,f int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1))
if b-c!=k-g{f=1
goto a
}
if uint32(c)<uint32(b){goto c
}
b:f=0
a:return f
c:d=c
e=g
d:l=int32(*_u8(a,uint32(d)))
n=int32(*_u8(a,uint32(e)))
h=l-n
if h!=0{f=h
goto a
}
i=1
j=d+i
if j!=b{d=j
e=e+i
goto d
}
goto b
goto b
}
func Fn36124(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,c,e,f int32
d=m.G0
a=d-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+24))=0
c= *(*int32)(unsafe.Add(b,uint32(l0)+84))
if c!=0{goto a
}
b:m.G0=a+32
return
a: *(*int32)(unsafe.Add(b,uint32(a)+20))=l1
*(*int32)(unsafe.Add(b,uint32(a)+12))=3322
*(*int32)(unsafe.Add(b,uint32(a)+16))=l0
e= *(*int32)(unsafe.Add(b,uint32(l0)+68))
*(*int32)(unsafe.Add(b,uint32(a)+28))=e
Fn36273(m,c,23155,a+12)
b=m.M
f=m.ExcPending
if f==0{goto b
}
return
}
func Fn36225(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b=0
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=0
c= *(*int32)(unsafe.Add(a,_consts[187]))
*_i32(a,uint32(l0))=c
d= *(*int32)(unsafe.Add(a,_consts[188]))
*_i32(a,uint32(l0)+4)=d
e= *(*int32)(unsafe.Add(a,_consts[189]))
*_i32(a,uint32(l0)+8)=e
f= *(*int32)(unsafe.Add(a,_consts[190]))
*_i32(a,uint32(l0)+16)=f
g= *(*int32)(unsafe.Add(a,_consts[191]))
*_i32(a,uint32(l0)+20)=g
return
}
func Fn36233(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,l,f,c,g,n,o,i,b,p,d,q,j,k,e int32
h= -30
l= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+8)
c=0
if f<=c{b=c
}else{g= *_i32(a,uint32(l)+388)
if g==0{b=c
}else{n= *_i32(a,uint32(g)+12)
if n<f{b=c
}else{o= *_i32(a,uint32(g)+20)
i=92
b=o+f*i-i
}
}
}
if b==0{e=h
}else{p= *_i32(a,uint32(b)+4)
if p!=1{e=h
}else{d= *_i32(a,uint32(b)+60)
if 0<=d{e= -230
}else{if uint32(d+223)<=8{q=int32(*_u8(a,uint32(d)+uint32(_consts[192])))
j=q
}else{j=0
}
if j!=0{k= -230
}else{k=d
}
e=k
}
}
}
return e
}
func Fn36268(m*base.Module,l0 int32)int32{a:=m.M
var c,b,f,g,h,i,d,e,k int32
var j int64
c= *(*int32)(unsafe.Add(a,_consts[193]))
if c<=0{goto b
}
b=Fn38022(m,16)
a=m.M
if b==0{goto b
}
f=0
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+4)=c
g=4
if c==f{d=f
goto c
}
j=base.I64_extend_i32_u(c)*base.I64_extend_i32_u(g)
h=base.I32_wrap_i64(j)
if uint32(c|g)<65536{d=h
goto c
}
if base.I32_wrap_i64(int64(uint64(j)>>32))!=0{goto d
}
i=h
e:d=i
c:e=Fn38022(m,d)
a=m.M
if e==0{goto a
}
k=int32(*_u8(a,uint32(e-4)))
if k&3==0{goto a
}
if d==0{goto a
}
base.MemoryFill(m,e,int32(0),d)
a: *_i32(a,uint32(b)+12)=e
if e!=0{goto f
}
Fn38023(m,b)
a=m.M
b:return 0
d:i= -1
goto e
f:return b
}
func Fn36310(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,e,f,g,h,d,i,j int32
b= *_i32(a,uint32(l1))
c=int32(*_i8(a,uint32(b)))
if c<0{goto a
}
e=int32(*_u8(a,uint32(b)+1))
if e==0{f=0
*_u8(a,uint32(l3)+1)=uint8(f)
g=int32(*_u8(a,uint32(c&255)+uint32(_consts[194])))
*_u8(a,uint32(l3))=uint8(g)
h= *_i32(a,uint32(l1))
d=2
*_i32(a,uint32(l1))=h+d
return d
}
a:i=Fn36274(m,27952936,l0,l1,l2,l3)
a=m.M
j=m.ExcPending
if j==0{return i
}
return 0
}
func Fn36444(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=0
if l0==b{goto b
}
if uint32(l1)<=6{goto c
}
g=Fn36456(m,l0,38,9401321,8527193,39)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:return 38
c:c=int32(1)<<(uint(l1)%32)
if c&89==0{goto d
}
e: *_i32(a,uint32(l0)+4)=l1
e=Fn36481(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return e
d:d=base.B2i32(c&6==0)|b
*_u8(a,uint32(l0)+456)=uint8(d)
goto e
a:return 0
}
func Fn36459(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,b,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
if l0!=0{goto d
}
a:k=m.G0
m.G0=k+32
return
c:base.Wasm_trap_unreachable()
for{}
d:f= *_i32(a,uint32(l0)+16)
Fn36459(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
b= *_i32(a,uint32(l0))
if b!=0{goto e
}
Fn38023(m,l0)
a=m.M
goto a
b:return
e:h= *_i32(a,uint32(b)+508)
i= *_i32(a,uint32(b)+496)
m.T0[i].(func(*base.Module,int32,int32,int32))(m,b,l0,h)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
goto a
}
func Fn36460(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-1040
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+1024))=l3
d=Fn37964(m,a,1024,l2,l3)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+1032))=d
*(*int32)(unsafe.Add(b,uint32(a)+1028))=a
*(*int32)(unsafe.Add(b,uint32(a)+1036))=43
Fn36457(m,l0,a+1028,a+1036,l1,0)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+1040
return
}
a:return
}
func Fn36478(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,c,b,z,A,B,d,C,D,E,F,G,h,r,i,f int32
var j,s,H,k,l,I,n,g,o,t,J,K,L,N,O,P int32
var u,p,Q,R,S,q,T,U,e int32
var V,v,w,x,W,X int64
_,_,_=C,E,I
y=m.G0
c=y-16
m.G0=c
b=Fn36479(m,l0,l1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
A=int32(*_u16(a,uint32(l0)+1))
if A&1==0{goto b
}
V= *_i64(a,uint32(l0)+472)
if V==0{goto b
}
B=m.G0
d=B-16
m.G0=d
if c!=0{goto e
}
f:m.G0=d+16
W= *_i64(a,uint32(c))
X= *_i64(a,uint32(l0)+472)
if W<=X{goto b
}
E=Fn36481(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
b:G= *_i32(a,uint32(l0)+4)
switch G{case 0:goto g
case 1,2,4,5:goto h
case 3:goto i
case 6:goto j
default:}
T=Fn18126(m,l0)
a=m.M
U=base.I32_rem_u_s(b,T)
e=U
a:m.G0=c+16
return e
c:return 0
e: *_i64(a,uint32(d)+8)=0
C=Fn37745(m,0,1000,d+8)
a=m.M
v= *_i64(a,uint32(d)+8)
w=1000000000
x=base.I64_div_u_s(v,w)
*_i64(a,uint32(c))=x
D=base.I32_div_u_s(base.I32_wrap_i64(v-x*w),int32(1000))
*_i64(a,uint32(c)+8)=base.I64_extend_i32_u(D)
goto f
j:u=0
if l0==u{q=u
goto d
}
p= *_i32(a,uint32(l0)+488)
if p!=0{goto k
}
S= *_i32(a,uint32(l0)+36)
q=(S-1)&b
d:e=q
goto a
i:N=Fn37906(m)
a=m.M
O=Fn18126(m,l0)
a=m.M
P=base.I32_rem_u_s(N,O)
e=P
goto a
g:K=Fn18126(m,l0)
a=m.M
L=base.I32_rem_u_s(b,K)
e=L
goto a
h:h= *_i32(a,uint32(l0)+480)
r= *_i32(a,uint32(l0)+464)
i=h+r<<3
if r!=0{goto l
}
o=i
m:if o==i{goto n
}
t=o
o:J= *_i32(a,uint32(t))
e=J
goto a
l:f=h
j=i
p:s=3
H=base.I32_div_s((j-f)>>(uint(s)%32),int32(2))
k=f+H<<(uint(s)%32)
l= *_i32(a,uint32(k)+4)
I=base.B2i32(uint32(l)<uint32(b))
if uint32(l)<uint32(b){goto q
}
n=f
r:if uint32(l)<uint32(b){goto s
}
g=k
t:if uint32(n)<uint32(g){f=n
j=g
goto p
}
o=g
goto m
q:n=k+8
goto r
s:g=j
goto t
n:t=h
goto o
k:Q= *_i32(a,uint32(p)+4)
R= *_i32(a,uint32(p+(Q-1)&b<<3)+12)
q=R
goto d
}
func Fn36581(m*base.Module,l0 int32)int32{b:=m.M
var c,a,f,d,e int32
c=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(12)))
a=Fn38022(m,c)
b=m.M
if a==0{goto a
}
f=int32(*(*uint8)(unsafe.Add(b,uint32(a-4))))
if f&3==0{goto a
}
if c==0{goto a
}
base.MemoryFill(m,a,int32(0),c)
a:if a!=0{goto c
}
d:return 0
c:if l0==0{goto e
}
d=l0&-1024+1024
if uint32(d)<uint32(l0){goto b
}
e=Fn38022(m,d)
b=m.M
if e==0{goto b
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=d
*(*int32)(unsafe.Add(b,uint32(a)))=e
*(*int32)(unsafe.Add(b,uint32(a)+8))=e
return a
e:return a
b:Fn38023(m,a)
b=m.M
goto d
}
func Fn36593(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b= *_i32(a,uint32(l0)+8)
Fn38023(m,b)
a=m.M
c= *_i32(a,uint32(l0)+12)
Fn38023(m,c)
a=m.M
d= *_i32(a,uint32(l0)+56)
Fn38023(m,d)
a=m.M
e= *_i32(a,uint32(l0)+60)
Fn38023(m,e)
a=m.M
f= *_i32(a,uint32(l0)+64)
Fn38023(m,f)
a=m.M
g= *_i32(a,uint32(l0)+68)
Fn38023(m,g)
a=m.M
h= *_i32(a,uint32(l0)+72)
Fn38023(m,h)
a=m.M
i= *_i32(a,uint32(l0)+84)
Fn38023(m,i)
a=m.M
j= *_i32(a,uint32(l0)+88)
Fn38023(m,j)
a=m.M
Fn38023(m,l0)
a=m.M
return
}
func Fn36645(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,f,d,g,h,i,e,b int32
a=0
if l0==a{b=a
}else{if l1<=0{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(l0)+260))
if f!=1{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+320))
if d==0{b=a
}else{g= *(*int32)(unsafe.Add(c,uint32(d)))
if 1<uint32(g){b=a
}else{h= *(*int32)(unsafe.Add(c,uint32(l0)+840))
if h!=0{b=a
}else{i=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+844)))
if i!=0{b=a
}else{*(*int32)(unsafe.Add(c,uint32(l0)+284))=l1
e=1
*(*uint16)(unsafe.Add(c,uint32(l0)+280))=uint16(e)
b=e
}
}
}
}
}
}
}
return b
}
func Fn36676(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,k,f,l,n,b,g,h,i,e,o,j,p,q,c int32
d= -1
if l0==0{c=d
goto a
}
k= *_i32(a,uint32(l0)+256)
if k==1{c=d
goto a
}
f=base.B2i32(l1!=0)
l=int32(*_u8(a,uint32(l0)+275))
if f!=l{goto c
}
d:c=0
a:return c
c:n= *_i32(a,uint32(l0)+320)
if n==0{goto e
}
f:p=Fn36714(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto g
}
if p!=0{c=d
goto a
}
*_u8(a,uint32(l0)+275)=uint8(f)
goto d
e:b=l0+884
if b!=0{goto h
}
b: *_i32(a,uint32(l0)+896)=0
goto f
h:g= *_i32(a,uint32(b))
if g!=26626304{goto i
}
i=256
e=Fn38022(m,i)
a=m.M
*_i32(a,uint32(b))=e
if e==0{goto j
}
o=0
*_u8(a,uint32(e))=uint8(o)
j=i
k: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=j
goto b
i:h=0
*_i32(a,uint32(b)+4)=h
*_u8(a,uint32(g))=uint8(h)
goto b
j: *_i32(a,uint32(b))=26626304
j=0
goto k
g:return 0
}
func Fn36679(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,b,e,f,g,d,k,h,l,n,o,p,i int32
if l0==0{goto b
}
j= *_i32(a,uint32(l0)+320)
if j==0{goto c
}
d:l= *_i32(a,uint32(l0)+744)
n=int32(*_u8(a,uint32(l0)+748))
o=Fn36680(m,l0,l1,l2,l3,l4,l,n)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
i=o
f:return i
b:c=0
*_u8(a,uint32(l1))=uint8(c)
if l4==c{i=c
goto f
}
*_i32(a,uint32(l4))=1
return 0
c:b=l0+884
if b!=0{goto g
}
a: *_i32(a,uint32(l0)+896)=0
goto d
g:e= *_i32(a,uint32(b))
if e!=26626304{goto h
}
g=256
d=Fn38022(m,g)
a=m.M
*_i32(a,uint32(b))=d
if d==0{goto i
}
k=0
*_u8(a,uint32(d))=uint8(k)
h=g
j: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=h
goto a
h:f=0
*_i32(a,uint32(b)+4)=f
*_u8(a,uint32(e))=uint8(f)
goto a
i: *_i32(a,uint32(b))=26626304
h=0
goto j
e:return 0
}
func Fn36713(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,c,f,b,g,h,i,j,k,l,n,o,d,p,q int32
e=m.G0
c=e-16
m.G0=c
f= *_i32(a,uint32(l0)+892)
if f!=0{goto a
}
b:m.G0=c+16
return
a:b=l0+884
g= *(*int32)(unsafe.Add(a,_consts[83]))
c: *(*int32)(unsafe.Add(a,_consts[83]))=g
*_i32(a,uint32(c)+12)=l2
h=Fn36744(m,b,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
if h==0{goto c
}
j=10
k=Fn36743(m,b,1)
a=m.M
if k!=0{goto e
}
f:goto b
d:return
e:l= *_i32(a,uint32(b))
n= *_i32(a,uint32(b)+4)
*_u8(a,uint32(l+n))=uint8(j)
o= *_i32(a,uint32(b)+4)
d=o+1
*_i32(a,uint32(b)+4)=d
p= *_i32(a,uint32(b))
q=0
*_u8(a,uint32(p+d))=uint8(q)
goto f
}
func Fn36718(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,c,o,p int32
d=m.G0
b=d-16
m.G0=b
if l0==0{goto a
}
e= *_i32(a,uint32(l0)+8)
if e==0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[83]))
b: *(*int32)(unsafe.Add(a,_consts[83]))=f
*_i32(a,uint32(b)+12)=l2
g=Fn36744(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
if g==0{goto b
}
i=10
j=Fn36743(m,l0,1)
a=m.M
if j!=0{goto d
}
a:m.G0=b+16
return
c:return
d:k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(k+l))=uint8(i)
n= *_i32(a,uint32(l0)+4)
c=n+1
*_i32(a,uint32(l0)+4)=c
o= *_i32(a,uint32(l0))
p=0
*_u8(a,uint32(o+c))=uint8(p)
goto a
}
func Fn36738(m*base.Module)int32{a:=m.M
var b,d,c,f,e int32
b=Fn38022(m,12)
a=m.M
if b!=0{d=256
c=Fn38022(m,d)
a=m.M
*_i32(a,uint32(b))=c
if c==0{*_i32(a,uint32(b))=26626304
e=0
}else{f=0
*_u8(a,uint32(c))=uint8(f)
e=d
}
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=e
}else{}
return b
}
func Fn36745(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g int32
c=m.G0
b=c-16
m.G0=b
if l0==0{goto a
}
d= *_i32(a,uint32(l0)+8)
if d==0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[83]))
b: *(*int32)(unsafe.Add(a,_consts[83]))=e
*_i32(a,uint32(b)+12)=l2
f=Fn36744(m,l0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
if f==0{goto b
}
a:m.G0=b+16
return
c:return
}
func Fn36763(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,d,h,e,i,f,j,b,c int32
g= *_i32(a,uint32(l0)+16)
if g!=1{goto a
}
d=8530283
h=Fn37990(m,l1,d)
a=m.M
if h==0{b=d
c=28
goto b
}
e=8925368
i=Fn37990(m,l1,e)
a=m.M
if i==0{b=e
c=32
goto b
}
f=8729665
j=Fn37990(m,l1,f)
a=m.M
if j!=0{goto a
}
b=f
c=36
b: *_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+24)=l0+c
a:return 0
}
func Fn36769(m*base.Module,l0 int32){a:=m.M
var e,f,g,c,b,d,h,i int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
c= *_i32(a,uint32(l0)+856)
b= *_i32(a,uint32(c)+8)
d= *_i32(a,uint32(b)+12)
if d!=0{goto b
}
c: *_i32(a,uint32(l0)+672)= -1
Fn38023(m,b)
a=m.M
*_i32(a,uint32(c)+8)=0
i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[d].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return
}
func Fn36790(m*base.Module,l0 int32)int32{b:=m.M
var d,e,a,f,g,h,i,c int32
d=0
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
f= *(*int32)(unsafe.Add(b,_consts[195]))
if uint32(l0)<uint32(f){c=d
goto a
}
g= *(*int32)(unsafe.Add(b,_consts[196]))
if uint32(g)<uint32(l0){c=d
goto a
}
h=Fn37970(m,a+12,26630096,34,8,23388)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
c=base.B2i32(h!=0)
a:m.G0=a+16
return c
b:return 0
}
func Fn36826(m*base.Module,l0 int32)int32{f:=m.M
var c,b,d,e,a int32
c=1
b=int32(*(*uint8)(unsafe.Add(f,uint32(l0))))
if uint32((b+127)&255)<13{a=c
}else{d=b& -2
if d&255==154{a=c
}else{if uint32((b+112)&255)<10{a=2
}else{if d&255==156{e=2
}else{e=1
}
a=e
}
}
}
return a
}
func Fn36834(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var e,b,c,g,h,f,a int32
e= -1
b=int32(*(*int8)(unsafe.Add(d,uint32(l0))))
if b<0{goto b
}
c=1
c:if l1<c{a=e
goto a
}
if b== -115{goto d
}
if 0<=b{a=1
goto a
}
e:h=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+1)))
if h!=0{goto f
}
f= -1
g:a=f
a:return a
b:c=2
goto c
d:g=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+1)))
if g!=32{goto e
}
a=e
goto a
f:f=c
goto g
}
func Fn36890(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,c,i,j,k,l,n,d,b,o,e,p,q,r,f,g int32
var s int32
h=m.G0
c=h-32
m.G0=c
if uint64(l2)<4294967280{goto b
}
Fn37036(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:i=Fn36889(m,c,l4,l5)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto c
}
g= -1
d:m.G0=c+32
return g
a:return 0
c:k=Fn36998(m,l0+16,l0,l1,l2,l3,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=m.G0
d=n-16
*_i32(a,uint32(d)+12)=c
b=0
e:o= *_i32(a,uint32(d)+12)
e=0
*_u8(a,uint32(o+b))=uint8(e)
p= *_i32(a,uint32(d)+12)
*_u8(a,uint32(p+b+1))=uint8(e)
q= *_i32(a,uint32(d)+12)
*_u8(a,uint32(q+b+2))=uint8(e)
r= *_i32(a,uint32(d)+12)
*_u8(a,uint32(r+b+3))=uint8(e)
f=b+4
if 32!=f{b=f
goto e
}
g=k
goto d
}
func Fn37027(m*base.Module){a:=m.M
var c,d,e,f,g,h,i,b,j,k int32
_=g
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
f= *(*int32)(unsafe.Add(a,_consts[197]))
if f!=0{goto a
}
g=28253544
*(*int32)(unsafe.Add(a,_consts[197]))=27962444
Fn37027(m)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[197]))
b= *_i32(a,uint32(i+8))
if b==0{goto a
}
m.T0[b].(func(*base.Module))(m)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
a:k=m.G0
m.G0=k+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
}
func Fn37111(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f,g,c,h int32
d=0
b= *_i32(a,uint32(l0)+4)
if 13<uint32(b){c=d
goto a
}
e=int32(1)<<(uint(b)%32)
if e&410==0{goto b
}
g=int32(*_u16(a,uint32(l0)+58))
c=int32(uint32(g)>>12)
a:return c
c:h= *_i32(a,uint32(l0)+92)
return h>>27
b:if e&8704!=0{goto c
}
if b!=2{c=d
goto a
}
f= *_i32(a,uint32(l0)+40)
return int32(uint32(f)>>27)
}
func Fn37116(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,g,h,c,i,j,k,l,d int32
if l0!=0{goto b
}
c=Fn16179(m,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c!=0{goto c
}
d=0
d:return d
b:e= *_i32(a,uint32(l0)+208)
b= *_i32(a,uint32(e)+220)
if b==0{goto e
}
*_i32(a,uint32(b)+196)=l2
f= *_i32(a,uint32(l0)+184)
*_i32(a,uint32(b)+192)=f
g=Fn16239(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
e:return 0
a:return 0
c: *_i32(a,uint32(c)+196)=l2
j=Fn16239(m,c,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn16180(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=j
goto d
}
func Fn37117(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,g,h,c,i,j,k,l,d int32
if l0!=0{goto b
}
c=Fn16179(m,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c!=0{goto c
}
d=0
d:return d
b:e= *_i32(a,uint32(l0)+208)
b= *_i32(a,uint32(e)+220)
if b==0{goto e
}
*_i32(a,uint32(b)+196)=0
f= *_i32(a,uint32(l0)+184)
*_i32(a,uint32(b)+192)=f
g=Fn16239(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
e:return 0
a:return 0
c: *_i32(a,uint32(c)+196)=0
j=Fn16239(m,c,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn16180(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=j
goto d
}
func Fn37164(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,f,d,b,g,e,h,i int32
_=h
if l0==0{goto a
}
if l1==0{goto a
}
if l2==0{goto a
}
if l3==0{goto a
}
c= *_i32(a,uint32(l0)+88)
if c!=0{goto c
}
d:d= *_i32(a,uint32(l0)+44)
if d==0{goto e
}
e=d
f:h=Fn15173(m,e,l1,l2,l3)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:return
c:Fn16167(m,c,l1,l2,l3)
a=m.M
f=m.ExcPending
if f==0{goto d
}
b:return
e:b=Fn15163(m,10)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(l0)+44)=b
if b==0{goto a
}
e=b
goto f
}
func Fn37169(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,b,c,g,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
if l1==0{goto a
}
if l2==0{goto a
}
b= *_i32(a,uint32(l0))
if b==0{goto a
}
c= *_i32(a,uint32(b)+4)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+4)
m.T0[c].(func(*base.Module,int32,int32,int32))(m,l1,l2,g)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn37171(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,b,c,g,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
if l1==0{goto a
}
if l2==0{goto a
}
b= *_i32(a,uint32(l0))
if b==0{goto a
}
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+4)
m.T0[c].(func(*base.Module,int32,int32,int32))(m,l1,l2,g)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn37175(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g int32
_=f
if l0==0{goto a
}
if l1==0{goto a
}
if l2==0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[198]))
if c==0{goto c
}
d:e= *(*int32)(unsafe.Add(a,_consts[198]))
f=Fn15176(m,e,l0,l1,l2,0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:return
c:b=Fn15163(m,10)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[198]))=b
if b==0{goto a
}
goto d
b:return
}
func Fn37187(m*base.Module,l0 int32)int32{a:=m.M
var b,d,k,e,h,f,i,j,g,l,c int32
b=0
if l0==b{c=b
goto a
}
d= *_i32(a,uint32(l0))
if d==0{c=b
goto a
}
k= *_i32(a,uint32(d)+20)
if k==0{goto d
}
b:c=1
a:return c
d:e=d
e:h= *_i32(a,uint32(e)+8)
if h!=0{g=h
goto c
}
f=e
f:i= *_i32(a,uint32(f)+4)
if i!=0{g=i
goto c
}
j= *_i32(a,uint32(f))
if j!=0{f=j
goto f
}
c=b
goto a
c:l= *_i32(a,uint32(g)+20)
if l==0{e=g
goto e
}
goto b
goto b
}
func Fn37194(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,k,e,l,n,o,c,f,p,g,h,d,i,q,r,s int32
var j,t int32
b=Fn15305(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto c
}
if l1!=0{goto d
}
e:if b==0{goto b
}
o= *_i32(a,uint32(b)+32)
if o!=0{goto f
}
c=1
*_i32(a,uint32(b)+288)=l2&c
f=int32(uint32(l2)>>(uint(c)%32))
*_i32(a,uint32(b)+16)=f&c
*_i32(a,uint32(b)+268)=int32(uint32(l2)>>7)&c
*_i32(a,uint32(b)+104)=int32(uint32(l2)>>4)&c
p= *_i32(a,uint32(b)+360)
*_i32(a,uint32(b)+360)=p&8087648|l2&133921791
g=8
*_i32(a,uint32(b)+276)=f&6|int32(uint32(l2)>>24)&g
h=l2^ -1
*_i32(a,uint32(b)+364)=int32(uint32(h)>>12)&c
*_i32(a,uint32(b)+208)=int32(uint32(h)>>(uint(g)%32))&c
b:d=0
i=Fn15294(m,b,l0,d,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if i!=0{goto g
}
j=d
h:Fn15304(m,b)
a=m.M
t=m.ExcPending
if t==0{return j
}
a:return 0
c:return 0
d:e= *_i32(a,uint32(b)+296)
if e!=0{goto i
}
j: *_i32(a,uint32(b)+296)=l1
if l1==0{goto k
}
n= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=n+1
k:goto e
i:Fn15097(m,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto j
f:Fn15649(m,b,l2)
a=m.M
goto b
g:r=Fn15264(m,b,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
j=r
goto h
}
func Fn37218(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,h,j,b,d,k,e,i,l,f,g,n,o,p,q,r int32
var s,t,u int32
c=0
if l0==c{b=c
goto b
}
h= *_i32(a,uint32(l0)+12)
if h==0{b=c
goto b
}
j= *_i32(a,uint32(h)+100)
b=j
b:if l1!=0{goto d
}
if b==0{goto e
}
r= *_i32(a,uint32(b)+72)
s=Fn16163(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn16145(m,l0,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
d:d=0
Fn37099(m,b,d,d,9726256,d)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(l0)+8)=12
return
}
a:return
e:e=0
if l0==e{f=e
goto c
}
i= *_i32(a,uint32(l0)+12)
if i==0{f=e
goto c
}
l= *_i32(a,uint32(i)+100)
f=l
c:g=0
Fn37099(m,f,g,g,9775766,g)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn16163(m,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn16145(m,l0,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
}
func Fn37292(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,c,h,i,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
if l0!=0{goto d
}
e:l=m.G0
m.G0=l+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b= *_i32(a,uint32(l0)+20)
if b!=0{goto f
}
g:c= *_i32(a,uint32(l0)+24)
if c!=0{goto h
}
a:j= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[j].(func(*base.Module,int32))(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto e
f:Fn16141(m,b)
a=m.M
g=m.ExcPending
if g==0{goto g
}
b:return
h:h= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[h].(func(*base.Module,int32))(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
goto a
}
func Fn37355(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var f,d,e int32
var b,c,g int64
f=int32(*_u8(a,uint32(l0)))
if f!=1{goto a
}
b= *_i64(a,uint32(l0)+16)
c=b+l1
if uint64(c)<uint64(b){goto a
}
g= *_i64(a,uint32(l0)+8)
if uint64(c)<=uint64(g){goto b
}
a:d=0
*_u8(a,uint32(l0))=uint8(d)
return d
b:e= *_i32(a,uint32(l0)+4)
if e!=0{*_i64(a,uint32(l0)+16)=c
return e+base.I32_wrap_i64(b)
}
return 0
}
func Fn37357(m*base.Module,l0 int32)int32{a:=m.M
var f,c,d,g int32
var b,e,h int64
f=int32(*_u8(a,uint32(l0)))
if f!=1{goto a
}
b= *_i64(a,uint32(l0)+16)
if 18446744073709551611<uint64(b){goto a
}
e=b+4
h= *_i64(a,uint32(l0)+8)
if uint64(e)<=uint64(h){goto b
}
a:c=0
*_u8(a,uint32(l0))=uint8(c)
return c
b:d= *_i32(a,uint32(l0)+4)
if d!=0{*_i64(a,uint32(l0)+16)=e
g= *_i32(a,uint32(d+base.I32_wrap_i64(b)))
return g
}
return 0
}
func Fn37358(m*base.Module,l0 int32)int64{a:=m.M
var e,f,c int32
var b,d,g,h int64
e=int32(*_u8(a,uint32(l0)))
if e!=1{goto a
}
b= *_i64(a,uint32(l0)+16)
if 18446744073709551607<uint64(b){goto a
}
d=b+8
g= *_i64(a,uint32(l0)+8)
if uint64(d)<=uint64(g){goto b
}
a:f=0
*_u8(a,uint32(l0))=uint8(f)
return 0
b:c= *_i32(a,uint32(l0)+4)
if c!=0{*_i64(a,uint32(l0)+16)=d
h= *_i64(a,uint32(c+base.I32_wrap_i64(b)))
return h
}
return 0
}
func Fn37367(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,c int32
var b,d,g int64
e=int32(*_u8(a,uint32(l0)))
if e!=1{goto a
}
b= *_i64(a,uint32(l0)+16)
if 18446744073709551611<uint64(b){goto a
}
d=b+4
g= *_i64(a,uint32(l0)+8)
if uint64(d)<=uint64(g){goto b
}
a:f=0
*_u8(a,uint32(l0))=uint8(f)
return
b:c= *_i32(a,uint32(l0)+4)
if c!=0{*_i64(a,uint32(l0)+16)=d
*_i32(a,uint32(c+base.I32_wrap_i64(b)))=l1
return
}
return
}
func Fn37368(m*base.Module,l0 int32,l1 int64){a:=m.M
var e,f,c int32
var b,d,g int64
e=int32(*_u8(a,uint32(l0)))
if e!=1{goto a
}
b= *_i64(a,uint32(l0)+16)
if 18446744073709551607<uint64(b){goto a
}
d=b+8
g= *_i64(a,uint32(l0)+8)
if uint64(d)<=uint64(g){goto b
}
a:f=0
*_u8(a,uint32(l0))=uint8(f)
return
b:c= *_i32(a,uint32(l0)+4)
if c!=0{*_i64(a,uint32(l0)+16)=d
*_i64(a,uint32(c+base.I32_wrap_i64(b)))=l1
return
}
return
}
func Fn37369(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,c int32
var d,b,h int64
e=l1
f=int32(*_u8(a,uint32(l0)))
if f!=1{goto a
}
d= *_i64(a,uint32(l0)+16)
b=d+1
if b==0{goto a
}
h= *_i64(a,uint32(l0)+8)
if uint64(b)<=uint64(h){goto b
}
a:g=0
*_u8(a,uint32(l0))=uint8(g)
return
b:c= *_i32(a,uint32(l0)+4)
if c!=0{*_i64(a,uint32(l0)+16)=b
*_u8(a,uint32(c+base.I32_wrap_i64(d)))=uint8(e)
return
}
return
}
func Fn37403(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,c,b,e,f,d int32
g=l0
c=l1
b=Fn38022(m,16)
a=m.M
if b==0{goto b
}
*_u16(a,uint32(b)+10)=uint16(c)
*_u16(a,uint32(b)+8)=uint16(g)
*_i32(a,uint32(b)+4)=768
*_i32(a,uint32(b))=0
if c!=0{goto c
}
*_i32(a,uint32(b)+12)=0
d:return b
b:return 0
c:if c==0{goto e
}
e=Fn38022(m,c)
a=m.M
if e==0{goto f
}
if c!=0{goto g
}
h:d=e
a: *_i32(a,uint32(b)+12)=d
if d!=0{goto d
}
Fn38023(m,b)
a=m.M
return 0
e:d=0
goto a
f:f=0
Fn37398(m,f,14,f)
a=m.M
d=f
goto a
g:base.MemoryCopy(m,e,l2,c)
goto h
}
func Fn37414(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var g,p,c,h,i,j,k,l,n,d,q,e,b,r,o,s int32
var f int32
var t int64
g=0
p=m.G0
c=p-16
m.G0=c
h=18
t= *_i64(a,uint32(l0)+48)
if uint64(t)<=uint64(l1){e=h
goto b
}
i=base.I32_wrap_i64(l1)
j= *_i32(a,uint32(l0)+64)
k=l3&8
if k==0{goto d
}
e:n=j+i<<4
d= *_i32(a,uint32(n))
if d==0{e=h
goto b
}
if k!=0{b=d
goto a
}
q=int32(*_u8(a,uint32(n)+12))
if q&1==0{b=d
goto a
}
e=23
b:Fn37398(m,l0+8,e,0)
a=m.M
b=0
a:if b==0{f=g
goto c
}
r= *_i32(a,uint32(b)+56)
o=Fn37517(m,r,c+12,l3,l0+8)
a=m.M
if o==0{f=g
goto c
}
if l2!=0{goto f
}
g:f=o
c:m.G0=c+16
return f
d:l= *_i32(a,uint32(j+i<<4)+4)
if l!=0{b=l
goto a
}
goto e
f:s= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2))=s
goto g
}
func Fn37425(m*base.Module,l0 int32,l1 int32,l2 int64)int64{a:=m.M
var c,d,b int64
var h,i,j,e,f,k,l,g int32
c= -1
if l0==0{b=c
goto a
}
h= *_i32(a,uint32(l0))
if h!=0{b=c
goto a
}
if l2<0{goto c
}
if l2==0{goto d
}
i= *_i32(a,uint32(l0)+12)
d=Fn37497(m,i,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
if 0<=d{b=d
goto a
}
e= *_i32(a,uint32(l0)+12)
if e==0{goto f
}
f=Fn37471(m,e)
a=m.M
if l0==0{goto b
}
k= *_i32(a,uint32(f))
*_i32(a,uint32(l0))=k
l= *_i32(a,uint32(f)+4)
g=l
g: *_i32(a,uint32(l0)+4)=g
b:b= -1
a:return b
c:if l0!=0{goto h
}
i:return-1
h: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=18
goto i
d:return 0
e:return 0
f:if l0==0{goto b
}
*_i32(a,uint32(l0))=18
g=0
goto g
}
func Fn37460(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d int64
var e,f,g,h,i,j,k,l,b,c int32
d=0
*_i64(a,uint32(l0)+20)=d
*_i64(a,uint32(l0)+32)=d
e=l0+20
f=int32(*_u8(a,uint32(l0)+4))
if f==1{goto a
}
k=Fn15006(m,e,-15)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
b=k
c:if b!=0{goto d
}
e:return base.B2i32(b==0)
a:g= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l0)+12)
i=Fn14994(m,e,g,8,-15,h,0)
a=m.M
j=m.ExcPending
if j==0{b=i
goto c
}
b:return 0
d:c= *_i32(a,uint32(l0))
if c!=0{goto f
}
g:goto e
f: *_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c))=13
goto g
}
func Fn37481(m*base.Module,l0 int32)int32{a:=m.M
var b,c,e,f int32
var d int64
b=Fn38022(m,64)
a=m.M
if b==0{if l0!=0{*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=14
}else{}
return b
}
c=0
*_i32(a,uint32(b)+8)=c
d=0
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+32)=d
*_u8(a,uint32(b)+40)=uint8(c)
*_i64(a,uint32(b)+44)=4294967296
e=b+12
*_i32(a,uint32(e)+8)=c
*_i64(a,uint32(e))=d
*_i64(a,uint32(b)+56)=0
f=0
*_u16(a,uint32(b)+52)=uint16(f)
return b
}
func Fn37536(m*base.Module,l0 int32)int32{a:=m.M
var d,f,g,h,i,j,b,c,k,e int32
d=l0+16
f=int32(*_u8(a,uint32(l0)+4))
if f==1{goto a
}
i=Fn15065(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
b=i
c:if b!=0{goto d
}
e:return base.B2i32(b==0)
a:g=Fn15061(m,d)
a=m.M
h=m.ExcPending
if h==0{b=g
goto c
}
b:return 0
d:c= *_i32(a,uint32(l0))
if uint32(b+7)<=11{goto f
}
e=20
g:if c!=0{goto h
}
i:goto e
f:k=int32(*_u8(a,uint32(b)+uint32(_consts[199])))
e=k
goto g
h: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c))=e
goto i
}
func Fn37541(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,c,b,d,i,j,k,l,e,n int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
c=1
if uint32(l0)<=uint32(c){goto c
}
b=l0
d:if l1==0{goto a
}
d= *_i32(a,uint32(l1))
if d==0{goto a
}
i= *_i32(a,uint32(l1)+8)
j=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,i,1,b)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
e=j
f:n=m.G0
m.G0=n+32
return e
b:base.Wasm_trap_unreachable()
for{}
c:b=c
goto d
a:l=Fn38022(m,b)
a=m.M
e=l
goto f
e:return 0
}
func Fn37543(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var c,e,d,f,a int32
c= *(*int32)(unsafe.Add(b,uint32(l1)))
e=l2-c
d= *(*int32)(unsafe.Add(b,uint32(l4)))
f=l5-d
if uint32(e)<uint32(f){a=e
}else{a=f
}
if a==0{}else{if a==0{}else{base.MemoryCopy(m,d+l3,l0+c,a)
}
}
*(*int32)(unsafe.Add(b,uint32(l4)))=d+a
*(*int32)(unsafe.Add(b,uint32(l1)))=a+c
return a
}
func Fn37546(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,g,h,i,j,b,k int32
var c,l int64
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
c= *_i64(a,uint32(l2))
l= *_i64(a,uint32(l0)+8)
if c!=l{goto c
}
if c== -1{goto d
}
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+40)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,l1,0,l2)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
b=i
a:k=m.G0
m.G0=k+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:b=11
goto a
d:b=0
goto a
e:return 0
}
func Fn37582(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,d,e,f,g,a int32
b=1
d= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if 4<uint32(d){a=b
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if 4<uint32(e){a=b
}else{if 4<uint32(d+e){a=b
}else{f= *(*int32)(unsafe.Add(c,uint32(l0)+20))
if 4<uint32(f){a=b
}else{g=(f*5+e)*9+d
*(*uint8)(unsafe.Add(c,uint32(l1)))=uint8(g)
a=0
}
}
}
}
return a
}
func Fn37595(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e,g,h,f int32
var i,j int64
d=0
if l0==d{goto a
}
i= *_i64(a,uint32(l0))
if i== -1{goto a
}
b=d
b:c=l0+b
e=c+8
g= *_i32(a,uint32(e))
Fn37542(m,g,l1)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
*_i64(a,uint32(c))= -1
*_i32(a,uint32(e))=0
if b==48{goto a
}
f=16
j= *_i64(a,uint32(c+f))
if j!= -1{b=b+f
goto b
}
a:return
c:return
}
func Fn37707(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,d,e int32
var c int64
a=Fn38022(m,48)
b=m.M
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
if base.B2i32(l1<=22)&base.B2i32(-131072<=l1)==0{*(*int32)(unsafe.Add(b,uint32(a)+8))=0
}else{}
c=0
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
d=0
*(*uint8)(unsafe.Add(b,uint32(a)+12))=uint8(d)
e=1
*(*uint8)(unsafe.Add(b,uint32(a)+4))=uint8(e)
*(*int32)(unsafe.Add(b,uint32(a)))=l2
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+32))=c
*(*int64)(unsafe.Add(b,uint32(a)+40))=c
}else{}
return a
}
func Fn37714(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,d int32
var c int64
a=Fn38022(m,48)
b=m.M
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
if base.B2i32(l1<=22)&base.B2i32(-131072<=l1)==0{*(*int32)(unsafe.Add(b,uint32(a)+8))=0
}else{}
c=0
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
d=0
*(*uint8)(unsafe.Add(b,uint32(a)+12))=uint8(d)
*(*uint8)(unsafe.Add(b,uint32(a)+4))=uint8(d)
*(*int32)(unsafe.Add(b,uint32(a)))=l2
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+32))=c
*(*int64)(unsafe.Add(b,uint32(a)+40))=c
}else{}
return a
}
func Fn37728(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,a,g,c,d,h,e int32
f=m.G0
a=f-16
m.G0=a
if l2<0{g=Fn37779(m,l0,l1,0)
b=m.M
e=g
}else{c=1000
d=base.I32_div_u_s(l2,c)
*(*int64)(unsafe.Add(b,uint32(a)))=base.I64_extend_i32_u(d)
*(*int32)(unsafe.Add(b,uint32(a)+8))=(l2-d*c)*1000000
h=Fn37779(m,l0,l1,a)
b=m.M
e=h
}
m.G0=a+16
return e
}
func Fn37741(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,a,c,d,g,e int32
f=m.G0
a=f-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
c=Fn37748(m,l0,a+8,1,a+4)
b=m.M
if c!=0{if c==76{d=8
}else{d=c
}
*(*int32)(unsafe.Add(b,_consts[83]))=d
e= -1
}else{g= *(*int32)(unsafe.Add(b,uint32(a)+4))
e=g
}
m.G0=a+16
return e
}
func Fn37743(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,a,c,d,g,e int32
f=m.G0
a=f-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
c=Fn37750(m,l0,a+8,1,a+4)
b=m.M
if c!=0{if c==76{d=8
}else{d=c
}
*(*int32)(unsafe.Add(b,_consts[83]))=d
e= -1
}else{g= *(*int32)(unsafe.Add(b,uint32(a)+4))
e=g
}
m.G0=a+16
return e
}
func Fn37765(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,d,c,g,h,e int32
_=h
b= *(*int32)(unsafe.Add(a,_consts[200]))
if l0==0{goto b
}
g=Fn37997(m,b)
a=m.M
if uint32(l1)<uint32(g+1){goto c
}
h=Fn37985(m,l0,b)
a=m.M
e=l0
d:return e
b:f=Fn37997(m,b)
a=m.M
d=f+1
c=Fn38022(m,d)
a=m.M
if c==0{goto a
}
if d==0{goto a
}
base.MemoryCopy(m,c,b,d)
a:if c!=0{e=c
goto d
}
*(*int32)(unsafe.Add(a,_consts[83]))=48
return 0
c: *(*int32)(unsafe.Add(a,_consts[83]))=68
return 0
}
func Fn37767(m*base.Module,l0 int32)int32{b:=m.M
var g,a,d,e,h,i,c,f int32
g=m.G0
a=g-32
m.G0=a
d=Fn37746(m,l0,a+8)
b=m.M
if d!=0{c=d
goto a
}
e=59
h=int32(*(*uint8)(unsafe.Add(b,uint32(a)+8)))
if h!=2{c=e
goto a
}
i=int32(*(*uint8)(unsafe.Add(b,uint32(a)+16)))
if i&36!=0{c=e
goto a
}
f=1
b:m.G0=a+32
return f
a: *(*int32)(unsafe.Add(b,_consts[83]))=c
f=0
goto b
}
func Fn37770(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,d,g,h,e int32
f=m.G0
b=f-16
m.G0=b
c=Fn14097(m,l0,b+12,28254700,28254704,1)
a=m.M
d= -1
if c==d{*(*int32)(unsafe.Add(a,_consts[83]))=44
e=d
}else{g= *(*int32)(unsafe.Add(a,_consts[201]))
h=Fn37757(m,c,g,l1)
a=m.M
e=h
}
m.G0=b+16
return e
}
func Fn37773(m*base.Module,l0 int32)int32{a:=m.M
var f,b,c,d,g,h,e int32
f=m.G0
b=f-16
m.G0=b
c=Fn14097(m,l0,b+12,28254700,28254704,1)
a=m.M
d= -1
if c==d{*(*int32)(unsafe.Add(a,_consts[83]))=44
e=d
}else{g= *(*int32)(unsafe.Add(a,_consts[201]))
h=Fn37760(m,c,g)
a=m.M
e=h
}
m.G0=b+16
return e
}
func Fn37774(m*base.Module,l0 int32)int32{a:=m.M
var f,b,c,d,g,h,e int32
f=m.G0
b=f-16
m.G0=b
c=Fn14097(m,l0,b+12,28254700,28254704,1)
a=m.M
d= -1
if c==d{*(*int32)(unsafe.Add(a,_consts[83]))=44
e=d
}else{g= *(*int32)(unsafe.Add(a,_consts[201]))
h=Fn37761(m,c,g)
a=m.M
e=h
}
m.G0=b+16
return e
}
func Fn37957(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c int32
b= -1
*_i32(a,uint32(l0)+72)=b
if l1==2{goto b
}
if 1<uint32(l1){c=b
goto c
}
if l1!=1{goto a
}
d= *_i32(a,uint32(l0)+44)
if d==0{goto a
}
*_i32(a,uint32(l0)+72)=10
a:e= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=e|64
c=0
c:return c
b: *_i32(a,uint32(l0)+44)=0
goto a
}
func Fn37960(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,c,f,d,a,g,h int32
e=m.G0
c=e-16
m.G0=c
*(*int32)(unsafe.Add(b,uint32(c)+12))=l2
f=m.G0
d=128
a=f-d
m.G0=a
base.MemoryFill(m,a,int32(0),d)
*(*int32)(unsafe.Add(b,uint32(a)+76))=l0
*(*int32)(unsafe.Add(b,uint32(a)+40))=l0
*(*int32)(unsafe.Add(b,uint32(a)+28))=23810
g=Fn38018(m,a,l1,l2)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
m.G0=a+128
m.G0=c+16
return g
}
func Fn37966(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,e,f,d,b,g int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+76))
e=l2+256
f=Fn37982(m,a,0,e)
c=m.M
if f!=0{d=f-a
}else{d=e
}
if uint32(d)<uint32(l2){b=d
}else{b=l2
}
if b!=0{base.MemoryCopy(m,l1,a,b)
}else{}
g=d+a
*(*int32)(unsafe.Add(c,uint32(l0)+76))=g
*(*int32)(unsafe.Add(c,uint32(l0)+8))=g
*(*int32)(unsafe.Add(c,uint32(l0)+4))=b+a
return b
}
func Fn37990(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var f,a,j,g,h,i,b,k,c,d int32
f=int32(*(*uint8)(unsafe.Add(e,uint32(l1))))
a=int32(*(*uint8)(unsafe.Add(e,uint32(l0))))
if a==0{c=f
d=a
goto a
}
if f!=a{c=f
d=a
goto a
}
j=1
g=l0+j
h=l1+j
b:i=int32(*(*uint8)(unsafe.Add(e,uint32(h))))
b=int32(*(*uint8)(unsafe.Add(e,uint32(g))))
if b==0{c=i
d=b
goto a
}
k=1
if i==b{g=g+k
h=h+k
goto b
}
c=i
d=b
a:return d-c
}
func Fn37994(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,g,k,l,b,h,c,n,i,j int32
d= *(*int32)(unsafe.Add(a,_consts[138]))
if d==0{goto a
}
f=d
b:if uint32(l0)<=76{goto c
}
g=0
d:k=int32(*_u16(a,uint32(g<<1)+uint32(_consts[139])))
l= *_i32(a,uint32(f)+20)
b=Fn37851(m,k+26781896,l)
a=m.M
h=Fn37997(m,b)
a=m.M
if uint32(l2)<=uint32(h){goto e
}
i=h+1
if i!=0{goto f
}
g:j=0
h:return j
a:e=28255024
*(*int32)(unsafe.Add(a,_consts[138]))=e
f=e
goto b
c:g=l0
goto d
e:if l2==0{j=68
goto h
}
c=l2-1
if c!=0{goto i
}
j:n=0
*_u8(a,uint32(l1+c))=uint8(n)
return 68
i:base.MemoryCopy(m,l1,b,c)
goto j
f:base.MemoryCopy(m,l1,b,i)
goto g
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
