//go:build !arm64 && !amd64

package p269
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p268"
"unsafe"
)
func Fn341(m*base.Module,l0 int32)int32{a:=m.M
var b,f,g,c,h,i,d,e int32
b=1
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l0)+20)
c=Fn11470(m,b,f-g+b)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l0)+20)
e=i-d
if e!=0{base.MemoryCopy(m,c,d,e)
}else{}
return c
}
func Fn392(m*base.Module,l0 int32,l1 int64){a:=m.M
var d int64
var b,e,c int32
d=l1
b= *_i32(a,uint32(l0)+60)
if b!=0{goto a
}
b:c=1
*_i32(a,uint32(l0)+216)=c
*_i32(a,uint32(l0)+192)=c
*_u32(a,uint32(l0)+56)=uint32(d)
*_i64(a,uint32(l0)+60)=0
*_i32(a,uint32(l0)+68)=0
return
a:Fn11415(m,b)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn578(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{f:=m.M
var c,d,e,a,b int32
c= -1
if l3==0{b=c
}else{d= *(*int32)(unsafe.Add(f,uint32(l3)))
if d==0{b=c
}else{e= *(*int32)(unsafe.Add(f,uint32(l3)+4))
if e<l1{a=e
}else{a=l1
}
if a==0{b=a
}else{base.MemoryCopy(m,l0,d,a)
b=a
}
}
}
return b
}
func Fn668(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l0!=0{goto b
}
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+4)
m.T0[f].(func(*base.Module,int32,int32))(m,l0,e)
a=m.M
g=m.ExcPending
if g==0{goto c
}
return
}
func Fn855(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,b,g,c,h,d int32
if l5!=16{goto a
}
e=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
f= *(*int32)(unsafe.Add(a,_consts[1]))
if f!=0{goto b
}
b=0
c:g= *(*int32)(unsafe.Add(a,_consts[2]))
if g!=0{goto d
}
c=0
e:if(e|b|c)&8==0{goto a
}
Fn10898(m,8786758,2,8484470,0)
a=m.M
h=m.ExcPending
if h!=0{goto f
}
return-1
a:if l1!=0{goto g
}
d=0
h: *_i32(a,uint32(l2+l3))=d
return 0
b:b=16
goto c
d:c=32
goto e
f:return 0
g:d=l1+20
goto h
}
func Fn990(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g int32
c=m.G0
b=c-16
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+4)=9066992
*_i32(a,uint32(b))=8466720
Fn9007(m,2,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn11006(m,l0)
a=m.M
g=m.ExcPending
if g==0{m.G0=b+16
return
}
a:return
}
func Fn1354(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if b!=0{goto a
}
Fn13870(m,8192,9044266,0)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[4]))
if d!=0{return-1
}
a: *_i32(a,uint32(l1)+8)=1
return 0
b:return 0
}
func Fn1509(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if b!=0{goto a
}
Fn13870(m,8192,9044164,0)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[4]))
if d!=0{return-1
}
a: *_i32(a,uint32(l1)+8)=1
return 0
b:return 0
}
func Fn1510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if b!=0{goto a
}
Fn13870(m,8192,9044120,0)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[4]))
if d!=0{return-1
}
a: *_i32(a,uint32(l1)+8)=1
return 0
b:return 0
}
func Fn1511(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if b!=0{goto a
}
Fn13870(m,8192,9042978,0)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[4]))
if d!=0{return-1
}
a: *_i32(a,uint32(l1)+8)=1
return 0
b:return 0
}
func Fn1522(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c,f int32
b=l0+64
d=int32(*_u8(a,uint32(b)+8))
if d==0{goto a
}
b:c= *_i32(a,uint32(b))
f= *_i32(a,uint32(c))
*_i32(a,uint32(c))=f+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=c
return 0
a:Fn1770(m,b,1)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return 0
}
func Fn1569(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h int32
var i int64
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
e= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(e-16))
f= *_i32(a,uint32(b)+52)
g= *_i32(a,uint32(f))
i=m.T0[g].(func(*base.Module,int32)int64)(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=i
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn1598(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,g,b,h,e,i,f,j int32
c=0
if l0==c{b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
g= *_i32(a,uint32(d))
b=g
a:if b==0{goto b
}
e= *_i32(a,uint32(b)+4)
if(base.B2i32(14<uint32(e))|int32(base.Ui32(int32(10855))>>(uint(e)%32)))&1!=0{goto c
}
f=c
d:Fn1768(m,f,l1,l0)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
return 0
b:Fn1428(m,11,1)
a=m.M
h=m.ExcPending
if h==0{return-1
}
e:return 0
c:i= *_i32(a,uint32(b)+12)
f=i
goto d
}
func Fn1599(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,g,b,h,e,i,f,j int32
c=0
if l0==c{b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
g= *_i32(a,uint32(d))
b=g
a:if b==0{goto b
}
e= *_i32(a,uint32(b)+4)
if(base.B2i32(14<uint32(e))|int32(base.Ui32(int32(10855))>>(uint(e)%32)))&1!=0{goto c
}
f=c
d:Fn1768(m,f,l1,l0)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
return 0
b:Fn1428(m,11,1)
a=m.M
h=m.ExcPending
if h==0{return-1
}
e:return 0
c:i= *_i32(a,uint32(b)+16)
f=i
goto d
}
func Fn1602(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,g,b,f,c,h,i,j int32
d=0
if l0==d{b=d
goto a
}
e= *_i32(a,uint32(l0))
if e==0{b=d
goto a
}
g= *_i32(a,uint32(e))
b=g
a:if b!=0{goto c
}
Fn1428(m,11,1)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
return-1
c:f=b
d:c= *_i32(a,uint32(f)+28)
if c!=0{goto e
}
f:Fn1768(m,c,l1,l0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
return 0
e:h= *_i32(a,uint32(c)+4)
if h!=1{f=c
goto d
}
goto f
b:return 0
}
func Fn1603(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,g,b,f,c,h,i,j int32
d=0
if l0==d{b=d
goto a
}
e= *_i32(a,uint32(l0))
if e==0{b=d
goto a
}
g= *_i32(a,uint32(e))
b=g
a:if b!=0{goto c
}
Fn1428(m,11,1)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
return-1
c:f=b
d:c= *_i32(a,uint32(f)+24)
if c!=0{goto e
}
f:Fn1768(m,c,l1,l0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
return 0
e:h= *_i32(a,uint32(c)+4)
if h!=1{f=c
goto d
}
goto f
b:return 0
}
func Fn1698(m*base.Module,l0 int32)int64{a:=m.M
var d,h,i,e int64
var j,f,k,o,b,p,q,r,c,s,l,g,t,n int32
d=0
j= *_i32(a,uint32(l0))
f=0
if j==f{b=f
}else{k= *_i32(a,uint32(j))
if k==0{b=f
}else{o= *_i32(a,uint32(k))
b=o
}
}
if b==0{e=d
}else{p= *_i32(a,uint32(b)+4)
if p==5{q= *_i32(a,uint32(b)+32)
r= *_i32(a,uint32(b)+8)
c=Fn15112(m,q,r)
a=m.M
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=c
if c==0{*_i32(a,uint32(b)+40)=0
}else{s= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+40)=s
}
}else{}
l= *_i32(a,uint32(b)+12)
if l==0{e=d
}else{g=l
h=d
for{t= *_i32(a,uint32(g)+4)
i=h+base.I64_extend_i32_u(base.B2i32(t==1))
n= *_i32(a,uint32(g)+24)
if n!=0{g=n
h=i
continue
}
break
break
}
e=i
}
}
return e
}
func Fn1776(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,c,b,g int32
d= *_i32(a,uint32(l1)+20)
Fn1777(m,l0,l1,l2,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn15435(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if l1!=l2{goto c
}
b:return
a:return
c:c=l1
d:b= *_i32(a,uint32(c)+24)
Fn15435(m,l0,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=l2{c=b
goto d
}
goto b
goto b
}
func Fn1788(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,f,e int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if c==0{goto a
}
a=c
b:d= *(*int32)(unsafe.Add(b,uint32(a)+4))
f=base.B2i32(d==l1)
if d==l1{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a)+24))
if e!=0{a=e
goto b
}
c:return f
a:return 0
}
func Fn1795(m*base.Module)int32{b:=m.M
var a,d,c,e int32
a=Fn11442(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int64)(unsafe.Add(b,uint32(a)+8))=0
*(*int32)(unsafe.Add(b,uint32(a)+4))=1220
*(*int32)(unsafe.Add(b,uint32(a)))=1221
c=0
Fn13253(m,a+16,c,501,c)
b=m.M
e=m.ExcPending
if e==0{*(*int32)(unsafe.Add(b,uint32(a)+72))=0
return a
}
a:return 0
}
func Fn1827(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e int32
var f int64
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
Fn1813(m,b-80)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
f=int64(*_u32(a,uint32(b-56)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn1830(m*base.Module,l0 int32)int32{a:=m.M
var j,d,o,b,e,p,q,f,g,r,k,s,h,i,t,l int32
var c,u,n int32
j= *_i32(a,uint32(l0)+48)
d=j-80
Fn1813(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
b= *_i32(a,uint32(l0)+80)
e= *_i32(a,uint32(d)+20)
p=int32(*_u8(a,uint32(d)+8))
if p&4!=0{goto c
}
if uint32(e)<=uint32(b){c=b
goto a
}
s= *_i32(a,uint32(d)+16)
h=s+b<<5+8
i=b
d:t=int32(*_u8(a,uint32(h)))
if t!=0{c=i
goto a
}
l=i+1
if e!=l{h=h+32
i=l
goto d
}
e:c=e
a: *_i32(a,uint32(l0)+80)=c
u= *_i32(a,uint32(j-60))
if uint32(u)<=uint32(c){goto f
}
n=0
g:return n
b:return 0
c:if uint32(e)<=uint32(b){c=b
goto a
}
q= *_i32(a,uint32(d)+16)
f=q+b<<4+8
g=b
h:r=int32(*_u8(a,uint32(f)))
if r!=0{c=g
goto a
}
k=g+1
if e!=k{f=f+16
g=k
goto h
}
goto e
f:n= -1
goto g
}
func Fn1918(m*base.Module,l0 int32)int32{a:=m.M
var o,p,c,b,q,h,r,f,g,i,j,k,d,l,e,n int32
o=int32(*_u8(a,uint32(l0)+8))
if o!=8{goto b
}
p= *_i32(a,uint32(l0))
c= *_i32(a,uint32(p)+16)
b= *(*int32)(unsafe.Add(a,_consts[5]))
if c==b{goto c
}
q=int32(*_u8(a,uint32(b)+16))
if q&1!=0{goto d
}
k=c
e:d= *_i32(a,uint32(k)+8)
l=base.B2i32(d==b)
if d==b{e=l
goto a
}
if d!=0{k=d
goto e
}
e=l
a:n=e
f:return n
b:return 0
c:return 1
d:h= *_i32(a,uint32(c)+312)
if h==0{goto g
}
r= *_i32(a,uint32(c)+328)
f=r
g=h-1
h:i= *_i32(a,uint32(f))
j=base.B2i32(i==b)
if i==b{e=j
goto a
}
if g!=0{f=f+4
g=g-1
goto h
}
e=j
goto a
g:n=0
goto f
}
func Fn1921(m*base.Module)int32{a:=m.M
var b,d,e,f int32
var c int64
b=Fn11470(m,1,48)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn1910(m,8)
a=m.M
f=m.ExcPending
if f==0{c=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=8
*_i32(a,uint32(b))=e
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+32)=c
return b
}
a:return 0
}
func Fn2002(m*base.Module,l0 int32)int32{a:=m.M
var O,P,f,Q,R,n,g,k,S,o,T,U,p,h,q,V int32
var d,e,r,W,l,s,t,X,u,Y,v,w,x,i,y,j int32
var z,A,B,C,D,E,b,c,F,G,H,I,J,K,L,N int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai int64
O= *_i32(a,uint32(l0)+24)
P= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(O-int32(uint32(P^-1)>>30)&1)<<4+48)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
Fn13598(m,f,l0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
n=0
*_i32(a,uint32(f)+24)=n
g= *_i32(a,uint32(l0)+24)
if g==n{goto a
}
k=f+32
S=int32(*_u8(a,uint32(l0)+19))
if S&2==0{goto c
}
o= *_i32(a,uint32(l0)+216)
if o==0{goto c
}
T= *(*int32)(unsafe.Add(a,_consts[6]))
U= *_i32(a,uint32(T+o))
p=U
d:h= *_i32(a,uint32(p))
q=h+g<<4
V=int32(*_u8(a,uint32(l0)))
if V!=1{goto e
}
x=g&3
if x!=0{goto f
}
D=k
E=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=D
c=E
h:ab= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ab
ac= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ac
F=24
ad= *_i64(a,uint32(c+F))
*_i64(a,uint32(b+F))=ad
G=16
ae= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ae
H=40
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=32
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=48
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=56
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L= -64
N=c-L
if N!=q{b=b-L
c=N
goto h
}
a: *_i32(a,uint32(f)+20)=27974944
return f
b:return 0
c:p=l0+32
goto d
e:d=k
e=h
i:r=4
W= *_i32(a,uint32(e+r))
l= *_i32(a,uint32(e))
s=8
t= *_i32(a,uint32(e+s))
*_i32(a,uint32(d+s))=t
*_i32(a,uint32(d+r))=W
*_i32(a,uint32(d))=l
if t&65280!=0{goto j
}
k:u=12
Y= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=Y
v=16
w=e+v
if w!=q{d=d+v
e=w
goto i
}
goto a
j:X= *_i32(a,uint32(l))
*_i32(a,uint32(l))=X+1
goto k
f:i=k
y=x
j=h
l:Z= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=Z
aa= *_i64(a,uint32(j))
*_i64(a,uint32(i))=aa
z=16
A=i+z
B=j+z
C=y-1
if C!=0{i=A
y=C
j=B
goto l
}
D=A
E=B
goto g
}
func Fn2048(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0-8)))
*(*int32)(unsafe.Add(b,uint32(l1)))=1
Fn1931(m,d,a)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)))
m.G0=a+16
return f
}
func Fn2058(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0-8)))
*(*int32)(unsafe.Add(b,uint32(l1)))=1
Fn1975(m,d,a)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)))
m.G0=a+16
return f
}
func Fn2287(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
Fn2243(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
Fn2243(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+24)
Fn11415(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
Fn11415(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+12)
Fn11415(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11415(m,l0)
a=m.M
l=m.ExcPending
if l==0{goto c
}
a:return
}
func Fn2326(m*base.Module)int32{b:=m.M
var a int32
a=0
*(*int32)(unsafe.Add(b,_consts[7]))=a
*(*int32)(unsafe.Add(b,_consts[8]))=a
*(*int32)(unsafe.Add(b,_consts[9]))=a
*(*int32)(unsafe.Add(b,_consts[10]))=a
*(*int32)(unsafe.Add(b,_consts[11]))=a
return a
}
func Fn2328(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g int32
c=m.G0
b=c-16
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+4)=9066992
*_i32(a,uint32(b))=8851709
Fn9007(m,2,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn11006(m,l0)
a=m.M
g=m.ExcPending
if g==0{m.G0=b+16
return
}
a:return
}
func Fn2480(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_=d
b= *_i32(a,uint32(l0)+28)
c= *_i32(a,uint32(l0)+32)
if c!=0{goto a
}
b:f=Fn11217(m,b,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return f
a:d=Fn11217(m,b,l0+36,c)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+32)=0
goto b
}
c:return 0
}
func Fn2486(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_=d
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
b:Fn11415(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
return
a:c= *_i32(a,uint32(l0)+32)
if c!=0{goto d
}
e: *_i32(a,uint32(l0)+28)=0
goto b
d:d=Fn11217(m,b,l0+36,c)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+32)=0
goto e
}
c:return
}
func Fn2603(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c int32
b=0
if l0==b{c=b
}else{if 30<uint32(l1){c=b
}else{d=int32(*_u8(a,uint32(l1)+uint32(_consts[12])))
*_i32(a,uint32(l0)+uint32(_consts[13]))=d
e= *_i32(a,uint32(l1<<2)+uint32(_consts[14]))
*_i32(a,uint32(l0)+uint32(_consts[15]))=e
c=1
}
}
return c
}
func Fn2619(m*base.Module,l0 float64,l1 float64)float64{a:=m.M
var b,i,e,f,j,k,l,n,c,h float64
var o,d,g,p int32
if base.F64_ne(l0,float64(0))!=0{b=base.F64_mul(l0,float64(3.141592653589793))
o=m.G0
d=o-16
m.G0=d
g=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(g)<=1072243195{if uint32(g)<1045430272{c=b
}else{i=Fn37865(m,b,float64(0),0)
a=m.M
c=i
}
}else{if 2146435072<=uint32(g){c=base.F64_sub(b,b)
}else{p=Fn37864(m,b,d)
a=m.M
e= *_f64(a,uint32(d)+8)
f= *_f64(a,uint32(d))
switch p&3-1{case 0:k=Fn37863(m,f,e)
a=m.M
c=k
case 1:l=Fn37865(m,f,e,1)
a=m.M
c=base.F64_neg(l)
case 2:n=Fn37863(m,f,e)
a=m.M
c=base.F64_neg(n)
default:j=Fn37865(m,f,e,1)
a=m.M
c=j
}
}
}
m.G0=d+16
h=base.F64_div(c,b)
}else{h=float64(1)
}
return h
}
func Fn2620(m*base.Module,l0 float64,l1 float64)float64{var a,b float64
if base.F64_lt(l0,float64(0))!=0{a=base.F64_neg(l0)
}else{a=l0
}
if base.F64_lt(a,float64(1))!=0{b=base.F64_sub(float64(1),a)
}else{b=float64(0)
}
return b
}
func Fn2709(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var d,a,c,e,f int32
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
c= *(*int32)(unsafe.Add(b,_consts[16]))
if c!=0{goto a
}
b:m.G0=a+16
return
a:e= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.T0[c].(func(*base.Module,int32,int32,int32))(m,l0,l1,e)
b=m.M
f=m.ExcPending
if f==0{goto b
}
return
}
func Fn2748(m*base.Module,l0 int32){a:=m.M
var c,b,e,f,g,d,h,i int32
c= *_i32(a,uint32(l0))
if c!=0{goto b
}
c:Fn11415(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
b:b=c
d:e= *_i32(a,uint32(b)+4)
f= *_i32(a,uint32(l0)+20)
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d= *_i32(a,uint32(b))
Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d!=0{b=d
goto d
}
goto c
a:return
}
func Fn2781(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b int32
c=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
if c==1{b=0
base.MemoryFill(m,int32(27978404),b,int32(2496))
*(*int32)(unsafe.Add(a,_consts[18]))=624
*(*uint8)(unsafe.Add(a,_consts[17]))=uint8(b)
}else{}
return 0
}
func Fn2852(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0))=uint8(b)
c=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+1)=uint8(c)
d= *_i32(a,uint32(l1))
e=int32(uint32(d)>>8)
*_u8(a,uint32(l0)+2)=uint8(e)
f= *_i32(a,uint32(l1))
*_u8(a,uint32(l0)+3)=uint8(f)
*_i32(a,uint32(l1))=0
return
}
func Fn2900(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,c,a,d int32
e= *(*int32)(unsafe.Add(b,uint32(l1)))
c=e*9
a=(int32(uint32(c)>>11)^c)*32769
d=8
*(*int32)(unsafe.Add(b,uint32(l0)))=int32(uint32((a^base.I32_rotr(a,int32(16)))&-16711936)>>(uint(d)%32))^base.I32_rotr(a,d)
*(*int32)(unsafe.Add(b,uint32(l1)))=0
return
}
func Fn2917(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int64
var f int32
b= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l2)+8)=b
c= *_i64(a,uint32(l1))
*_i64(a,uint32(l2))=c
d= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l2)+16)=d
e= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l2)+24)=e
f= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l2)+32)=f
return 0
}
func Fn2921(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int64
var f int32
b= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l2)+8)=b
c= *_i64(a,uint32(l1))
*_i64(a,uint32(l2))=c
d= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l2)+16)=d
e= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l2)+24)=e
f= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l2)+32)=f
return 0
}
func Fn2965(m*base.Module,l0 int32,l1 int32){a:=m.M
base.MemoryFill(m,l0+24,int32(0),int32(80))
*_i64(a,uint32(l0)+16)= -1110518062304271993
*_i64(a,uint32(l0)+8)= -81985529216486896
*_i64(a,uint32(l0))=81985529216486895
return
}
func Fn3033(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,c,d,g,h,i,j,b int32
e= *(*int32)(unsafe.Add(a,_consts[1]))
if e==0{goto c
}
f= *(*int32)(unsafe.Add(a,_consts[19]))
c=f
d:if c!=0{goto e
}
f:b=0
a:return b
c:c=0
goto d
e:d= -1
g=Fn10981(m,l0,l1,8663311,16)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g!=0{b=d
goto a
}
i=Fn10981(m,l0,l1,8663328,17)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=0{b=d
goto a
}
goto f
b:return 0
}
func Fn3085(m*base.Module,l0 int32){b:=m.M
var a,c,d int32
a=1
for{if uint32(a)<16{a=a<<1
continue
}
break
break
}
*(*int32)(unsafe.Add(b,uint32(l0)+4))=0
*(*int32)(unsafe.Add(b,uint32(l0)))=a
c=Fn11470(m,a,8)
b=m.M
d=m.ExcPending
if d!=0{return
}
*(*int32)(unsafe.Add(b,uint32(l0)+8))=c
return
}
func Fn3102(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l0==0{goto b
}
*_i32(a,uint32(l0)+4)=l1
*(*int32)(unsafe.Add(a,_consts[20]))=l1
Fn3097(m,l0,l2)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c:Fn3097(m,0,l2)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
return
b: *(*int32)(unsafe.Add(a,_consts[20]))=l1
goto c
a:return
}
func Fn3111(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e int32
*(*int64)(unsafe.Add(a,_consts[21]))=0
c= *(*int32)(unsafe.Add(a,_consts[22]))
if c!=0{goto a
}
b:Fn3096(m,0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return 0
a:b= *(*int32)(unsafe.Add(a,_consts[22]))
if b!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[22]))=0
goto b
d:Fn32794(m,b)
a=m.M
d=m.ExcPending
if d==0{goto e
}
c:return 0
}
func Fn3114(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,d,e int32
var b int64
c= *_i32(a,uint32(l0))
b=Fn13420(m,l1,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i64(a,uint32(l2+l3))=b
if b!=0{goto c
}
b:return 0
a:return 0
c:Fn10898(m,8729643,8192,8550760,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
goto b
goto b
}
func Fn3151(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+48)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return
}
func Fn3202(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f,g int32
b= *_i32(a,uint32(l0-56))
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0-52))
if c!=0{goto e
}
b:Fn3096(m,l0-8)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn13600(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
c:Fn35002(m,b)
a=m.M
d=m.ExcPending
if d==0{goto d
}
a:return
e:Fn35002(m,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
goto b
goto b
}
func Fn3260(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var b,d,h,e,c,f,g,i,a int32
b=0
if l1==b{a=b
goto a
}
d=Fn34897(m,l0)
h=m.ExcPending
if h!=0{goto b
}
if d== -1{a=b
goto a
}
e=l1
c=d
c:f=e-1
if f==0{a=c
goto a
}
g=Fn34897(m,l0)
i=m.ExcPending
if i!=0{goto b
}
if g!= -1{e=f
c=g
goto c
}
a=c
a:return a
b:return 0
}
func Fn3280(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,c int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
b=Fn3098(m,f-16)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(l1))=b
h= *_i32(a,uint32(b)+4)
if h&64!=0{goto c
}
c=262
d: *_i32(a,uint32(l1)+8)=c
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
b:return
c:c=6
goto d
}
func Fn3282(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b,f int32
_=d
c= *(*int32)(unsafe.Add(a,_consts[23]))
d=Fn11547(m,l1,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b= *_i32(a,uint32(l1))
Fn3096(m,b-16)
a=m.M
f=m.ExcPending
if f==0{*_u8(a,uint32(b-4))=uint8(base.B2i32(l2!=0))
*_i32(a,uint32(b-8))=l0
return
}
a:return
}
func Fn3325(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d int32
var e int64
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
*(*int32)(unsafe.Add(b,uint32(a)+8))=2410
e= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=e
Fn3326(m,a,l0,l1)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn3332(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d int32
var e int64
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
*(*int32)(unsafe.Add(b,uint32(a)+8))=2411
e= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=e
Fn3333(m,a,l0,l1)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn3334(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d int32
var e int64
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
*(*int32)(unsafe.Add(b,uint32(a)+8))=2412
e= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=e
Fn3333(m,a,l0,l1)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn3434(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,c int64
var e int32
b= *_i64(a,uint32(l0)+72)
e= *_i32(a,uint32(l0)+120)
if e!=2{c=b
}else{if b!=0{c=b
}else{d= *_i64(a,uint32(l0)+128)
c=d
}
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=c
return
}
func Fn3457(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,b,h,i,c int32
Fn3096(m,0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b=Fn3098(m,g-40)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l1))=b
i= *_i32(a,uint32(b)+4)
if i&64!=0{goto c
}
c=262
d: *_i32(a,uint32(l1)+8)=c
return
a:return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
c:c=6
goto d
}
func Fn3466(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,c int32
d= *_i32(a,uint32(l0))
b=4
e= *_i32(a,uint32(d-b))
f= *_i32(a,uint32(e)+4)
g= *_i32(a,uint32(l1))
h= *_i32(a,uint32(g-b))
i= *_i32(a,uint32(h)+4)
if f==i{goto a
}
c=0
b:return c
a:j= *_i32(a,uint32(l0)+112)
k= *_i32(a,uint32(l1)+112)
l=Fn35798(m,j,k)
a=m.M
n=m.ExcPending
if n==0{c=base.B2i32(l!=0)
goto b
}
return 0
}
func Fn3549(m*base.Module,l0 int32){a:=m.M
var d,b,e,c,f,g int32
Fn3096(m,l0-16)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b= *_i32(a,uint32(l0-8))
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0-4))
if c!=0{goto e
}
b:Fn13600(m,l0)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
c:Fn35641(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
goto d
e:Fn35641(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
goto b
}
func Fn3551(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f int32
c=int32(*_u8(a,uint32(l0)+104))
if c!=0{goto b
}
c:b= *_i32(a,uint32(l0)+112)
if b!=0{goto d
}
e:Fn13803(m,l0+48)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
b:Fn13803(m,l0+96)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+104)=0
goto c
}
a:return
d:Fn11415(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0)+112)=0
goto e
}
func Fn3556(m*base.Module,l0 int32){a:=m.M
var c,d,b,e int32
*_i64(a,uint32(l0)+120)=0
c=int32(*_u8(a,uint32(l0)+104))
if c!=0{goto a
}
b:b= *_i32(a,uint32(l0)+112)
if b!=0{goto c
}
d:return
a:Fn13803(m,l0+96)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+104)=0
goto b
}
e:return
c:Fn11415(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto e
}
*_i32(a,uint32(l0)+112)=0
goto d
}
func Fn3743(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,c int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:if l1!=0{goto d
}
c=l0
e:return c
a:return 0
b: *_i64(a,uint32(l0)+4)=0
d=Fn4330(m,b)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0))=d
goto c
}
f:return 0
d:f=Fn4330(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto f
}
c=f
goto e
}
func Fn3748(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c int32
if l0==0{return 3
}
if l1==0{return 7
}
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0)+8)=0
b=Fn4327(m,l1<<2)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
*_i32(a,uint32(l0))=b
if b!=0{c=0
}else{c=2
}
return c
}
func Fn3788(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,e,f,g,d int32
c=0
if l0==c{return 0
}
b=Fn3779(m,l1,l2+1)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=b
if b!=0{f=0
*_u8(a,uint32(b))=uint8(f)
g= *_i32(a,uint32(l0))
d=g
}else{d=c
}
return d
}
func Fn3806(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=21374448
d=Fn3805(m,l0,21370704,a)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn3830(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h int32
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0))
if c!=0{goto d
}
e:f= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(f))
Fn3762(m,g,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
d:b=c
f:d= *_i32(a,uint32(b)+40)
Fn3827(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d!=0{b=d
goto f
}
goto e
a:return
}
func Fn3894(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var f,u,h,k,l,n,i,j,e,v,o,p,g,w,q,r int32
var s,d,b,t,a,x,y int32
f=l2+1
u=m.G0
h=u-16
m.G0=h
*(*int32)(unsafe.Add(c,uint32(h)+12))=f
if uint32(l3)<=uint32(f){goto d
}
k=int32(*(*uint8)(unsafe.Add(c,uint32(f))))
l=base.I32_extend8_s(k)
if 0<=l{goto e
}
d=1
b=Fn3876(m,h+12,l3)
c=m.M
if b==2097151{a=d
goto a
}
if uint32(b)<=12271{goto f
}
if uint32(b)<12289{goto b
}
if uint32(b)<=64975{goto g
}
if uint32(b)<65008{goto b
}
if uint32(b)<65534{a=d
goto a
}
if uint32(b-65536)<1048576{a=d
goto a
}
b:t=b-8204
if 53<=uint32(t){goto h
}
a=base.I32_wrap_i64(int64(base.Ui64(int64(6755399441055747))>>(uint(base.I64_extend_i32_u(t))%64)))
a:m.G0=h+16
if a&1!=0{goto i
}
*(*int32)(unsafe.Add(c,uint32(l1)+12))=64
*(*int32)(unsafe.Add(c,uint32(l1)+56))=12
*(*int32)(unsafe.Add(c,uint32(l1)+4))=1
return f
d:a=0
goto a
e:if k!=92{goto j
}
q=1
r=l2+2
if uint32(l3)<=uint32(r){a=q
goto a
}
s=int32(*(*uint8)(unsafe.Add(c,uint32(r))))
if 14<=uint32(s){a=q
goto a
}
a=int32(base.Ui32(int32(3071))>>(uint(s)%32))
goto a
j:if k!=45{g=l
goto c
}
n=l2+2
if uint32(l3)<=uint32(n){goto k
}
i=int32(*(*uint8)(unsafe.Add(c,uint32(n))))
j=base.I32_extend8_s(i)
if j<0{g=j
goto c
}
if j==45{goto l
}
e=1
v=int32(*(*uint8)(unsafe.Add(c,uint32(i)+uint32(_consts[24]))))
if v==e{a=e
goto a
}
if i==0{a=e
goto a
}
if i!=92{g=j
goto c
}
o=l2+3
if uint32(l3)<=uint32(o){a=e
goto a
}
p=int32(*(*uint8)(unsafe.Add(c,uint32(o))))
if 13<uint32(p){a=e
goto a
}
if int32(1)<<(uint(p)%32)&13312==0{a=e
goto a
}
g=92
c:w=int32(*(*uint8)(unsafe.Add(c,uint32(g&255)+uint32(_consts[24]))))
a=base.B2i32(g==0)|base.B2i32(w==1)
goto a
k:a=0
goto a
l:a=1
goto a
f:if uint32(b)<=8191{goto m
}
if uint32(b)<8304{goto b
}
if 4294964624<=uint32(b-11264){goto b
}
a=d
goto a
m:if 894<uint32(b){a=d
goto a
}
if 645<=uint32(b-248){goto b
}
a=d
goto a
g:if 4294960896<=uint32(b-63744){goto b
}
a=d
goto a
h:a=0
goto a
i: *(*int32)(unsafe.Add(c,uint32(l1)+56))=3
x=Fn3881(m,l0,l1,f,l3)
c=m.M
y=m.ExcPending
if y==0{return x
}
return 0
}
func Fn3919(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,e,b,f,c int32
a=0
if l1==a{c=a
goto a
}
if l2==0{c=a
goto a
}
e= *(*int32)(unsafe.Add(d,_consts[25]))
b=Fn3771(m,l0,e,l1,l2)
d=m.M
f=m.ExcPending
if f!=0{goto b
}
if b==0{c=a
goto a
}
*(*int32)(unsafe.Add(d,uint32(b)+28))=b
c=b
a:return c
b:return 0
}
func Fn3924(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,d,h,i,j,k,e,f int32
b=Fn3940(m,l0,l1,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto b
}
c=0
*_i32(a,uint32(l0)+56)=c
d=52
h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h)+88)
j=Fn3795(m,l0+d,l1+d,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto c
}
e=2
d:f=e
e:return f
a:return 0
b:f=b
goto e
c:e=c
goto d
}
func Fn3925(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g int32
var h int64
c=m.G0
b=c-16
m.G0=b
h= *_i64(a,uint32(l0)+52)
*_i64(a,uint32(b)+8)=h
d= *_i32(a,uint32(l0)+16)
Fn3941(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(d)+88)
Fn3790(m,b+8,f)
a=m.M
g=m.ExcPending
if g==0{m.G0=b+16
return
}
a:return
}
func Fn3926(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
c= *_i32(a,uint32(l0)+84)
b=Fn3780(m,c,60)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b: *_i32(a,uint32(b)+44)=8
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=e
f=Fn3924(m,b,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto d
}
Fn3925(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
d:return b
}
func Fn3946(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e,f,g int32
var h int64
c=m.G0
b=c-16
m.G0=b
h= *_i64(a,uint32(l0)+60)
*_i64(a,uint32(b)+8)=h
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d)+88)
Fn3925(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn3790(m,b+8,e)
a=m.M
g=m.ExcPending
if g==0{m.G0=b+16
return 0
}
a:return 0
}
func Fn3947(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
c= *_i32(a,uint32(l0)+84)
b=Fn3780(m,c,60)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b: *_i32(a,uint32(b)+44)=3
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=e
f=Fn3924(m,b,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto d
}
Fn3925(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
d:return b
}
func Fn3997(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[26]))
d=f
}else{d=c
}
return d
}
func Fn3999(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[27]))
d=f
}else{d=c
}
return d
}
func Fn4000(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[28]))
d=f
}else{d=c
}
return d
}
func Fn4001(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[29]))
d=f
}else{d=c
}
return d
}
func Fn4002(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[30]))
d=f
}else{d=c
}
return d
}
func Fn4003(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[31]))
d=f
}else{d=c
}
return d
}
func Fn4004(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[32]))
d=f
}else{d=c
}
return d
}
func Fn4005(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[33]))
d=f
}else{d=c
}
return d
}
func Fn4006(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[34]))
d=f
}else{d=c
}
return d
}
func Fn4007(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[35]))
d=f
}else{d=c
}
return d
}
func Fn4008(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[36]))
d=f
}else{d=c
}
return d
}
func Fn4009(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[37]))
d=f
}else{d=c
}
return d
}
func Fn4010(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[38]))
d=f
}else{d=c
}
return d
}
func Fn4011(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[39]))
d=f
}else{d=c
}
return d
}
func Fn4012(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[40]))
d=f
}else{d=c
}
return d
}
func Fn4017(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[41]))
d=f
}else{d=c
}
return d
}
func Fn4018(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[42]))
d=f
}else{d=c
}
return d
}
func Fn4019(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[43]))
d=f
}else{d=c
}
return d
}
func Fn4020(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[44]))
d=f
}else{d=c
}
return d
}
func Fn4021(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[45]))
d=f
}else{d=c
}
return d
}
func Fn4022(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[46]))
d=f
}else{d=c
}
return d
}
func Fn4023(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[47]))
d=f
}else{d=c
}
return d
}
func Fn4024(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[48]))
d=f
}else{d=c
}
return d
}
func Fn4025(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[49]))
d=f
}else{d=c
}
return d
}
func Fn4026(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[50]))
d=f
}else{d=c
}
return d
}
func Fn4027(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[51]))
d=f
}else{d=c
}
return d
}
func Fn4028(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{f= *_i32(a,uint32(c*12)+uint32(_consts[52]))
d=f
}else{d=c
}
return d
}
func Fn4110(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a,c,d,e int32
a=l3
if 128<=uint32(a){goto b
}
a:c= *(*int32)(unsafe.Add(b,uint32(l1)))
d=1
*(*int32)(unsafe.Add(b,uint32(l1)))=c+d
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(a)
e=d
c:return base.I32_extend8_s(e)
b:if a&-128!=63360{e=255
goto c
}
goto a
goto a
}
func Fn4133(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
_=h
b= *_i32(a,uint32(l0)+92)
c= *_i32(a,uint32(l0)+16)
Fn3941(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto c
}
b:return 0
a:return 0
c:e= *_i32(a,uint32(c)+88)
Fn3790(m,b,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(c)+84)
h=Fn3782(m,g,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn4138(m*base.Module)int32{var a,b,c,d,e int32
a=Fn4329(m,1,152)
b=m.ExcPending
if b!=0{goto a
}
if a==0{goto b
}
c=Fn3931(m,a,0,3081,3082,3083,1,2)
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto c
}
Fn3933(m,a)
e=m.ExcPending
if e==0{return 0
}
a:return 0
b:return 0
c:return a
}
func Fn4148(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var b,a int32
if 197<uint32(l0){a=l2
}else{if 7<uint32(l1){a=l2
}else{b= *(*int32)(unsafe.Add(c,uint32(l0<<5+27810752+l1<<2)))
a=base.B2i32(b&l2!=0)
}
}
return a&1
}
func Fn4150(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,d,c int32
a=Fn3761(m,l1)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{c= *(*int32)(unsafe.Add(b,uint32(l0)+28))
if c==0{*(*int32)(unsafe.Add(b,uint32(l0)+24))=a
}else{*(*int32)(unsafe.Add(b,uint32(a)+32))=c
*(*int32)(unsafe.Add(b,uint32(c)+28))=a
}
*(*int32)(unsafe.Add(b,uint32(l0)+28))=a
}else{}
return a
}
func Fn4174(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int32
b=int32(*_u8(a,uint32(l1)))
if b==62{goto a
}
if b==0{goto b
}
c:d= *_i32(a,uint32(l0)+44)
Fn3912(m,d,l1,34)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
a: *_i32(a,uint32(l0))=3094
return l1
b:c=int32(*_u8(a,uint32(l0)+128))
if c!=0{goto a
}
goto c
d:return 0
}
func Fn4193(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,b int32
var e int64
c=int32(*_u8(a,uint32(l0)+128))
if c==0{d= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=d
b= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b))=l1
e= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(b)+8)=e
}else{}
*_i32(a,uint32(l0))=3119
return l1
}
func Fn4198(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,b int32
var e int64
c=int32(*_u8(a,uint32(l0)+128))
if c==0{d= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=d
b= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b))=l1
e= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(b)+8)=e
}else{}
*_i32(a,uint32(l0))=3125
return l1
}
func Fn4203(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,b int32
var e int64
c=int32(*_u8(a,uint32(l0)+128))
if c==0{d= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=d
b= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b))=l1
e= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(b)+8)=e
}else{}
*_i32(a,uint32(l0))=3130
return l1
}
func Fn4223(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,b int32
var e int64
c=int32(*_u8(a,uint32(l0)+128))
if c==0{d= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=d
b= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b))=l1
e= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(b)+8)=e
}else{}
*_i32(a,uint32(l0))=3149
return l1
}
func Fn4255(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c=int32(*_u8(a,uint32(l1)))
d=int32(*_u8(a,uint32(c)+uint32(_consts[53])))
if d==255{goto a
}
b=3179
b: *_i32(a,uint32(l0))=b
return l1
a:e= *_i32(a,uint32(l0)+44)
Fn3912(m,e,l1,3)
a=m.M
f=m.ExcPending
if f==0{g= *_i32(a,uint32(l0)+4)
b=g
goto b
}
return 0
}
func Fn4256(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c=int32(*_u8(a,uint32(l1)))
d=int32(*_u8(a,uint32(c)+uint32(_consts[54])))
if d==255{goto a
}
b=3180
b: *_i32(a,uint32(l0))=b
return l1
a:e= *_i32(a,uint32(l0)+44)
Fn3912(m,e,l1,3)
a=m.M
f=m.ExcPending
if f==0{g= *_i32(a,uint32(l0)+4)
b=g
goto b
}
return 0
}
func Fn4291(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e int32
var f int64
if l0==0{goto a
}
b=Fn3744(m,l0)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
if b==0{goto a
}
*_i32(a,uint32(b))=l2
f= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+4)=f
d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+12)=d-e
a:return
b:return
}
func Fn4352(m*base.Module){a:=m.M
var b,c,d,e int32
*(*int32)(unsafe.Add(a,_consts[55]))=0
b= *(*int32)(unsafe.Add(a,_consts[56]))
if b!=0{goto a
}
b:c= *(*int32)(unsafe.Add(a,_consts[57]))
if c!=0{goto c
}
d:return
a:if b!=0{goto e
}
f:goto b
e: *_i32(a,uint32(b)+8)=0
goto f
c:d=Fn4330(m,c)
a=m.M
e=m.ExcPending
if e==0{*(*int32)(unsafe.Add(a,_consts[57]))=d
goto d
}
return
}
func Fn4399(m*base.Module,l0 int32){a:=m.M
var b,c,d,f,e int32
b= *_i32(a,uint32(l0)+40)
if b!=0{goto a
}
b:c= *_i32(a,uint32(l0)+48)
if c!=0{goto c
}
d:d= *_i32(a,uint32(l0)+112)
if d!=0{goto e
}
f:e= *_i32(a,uint32(l0)+116)
if e!=0{goto g
}
h:return
a:Fn38023(m,b)
a=m.M
goto b
c:Fn38023(m,c)
a=m.M
goto d
e:Fn641(m,d)
a=m.M
f=m.ExcPending
if f==0{goto f
}
return
g:Fn38023(m,e)
a=m.M
goto h
}
func Fn4521(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
if 128<=l0{b= -1
}else{b=l0
}
f= *_i32(a,uint32(l1)+24)
g= *_i32(a,uint32(l1)+16)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,b,f)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn4755(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
_=g
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return 0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(l0)+24)
g=m.T0[b].(func(*base.Module,int32)int32)(m,f)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn5120(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d,e,f,g int32
Fn13313(m,27985112)
a=m.ExcPending
if a!=0{goto a
}
Fn13313(m,27985280)
b=m.ExcPending
if b!=0{goto a
}
Fn13313(m,27985336)
c=m.ExcPending
if c!=0{goto a
}
Fn13313(m,27985224)
d=m.ExcPending
if d!=0{goto a
}
Fn13313(m,27985168)
e=m.ExcPending
if e!=0{goto a
}
Fn13313(m,27984408)
f=m.ExcPending
if f!=0{goto a
}
Fn13408(m,l1,l0)
g=m.ExcPending
if g==0{return 0
}
a:return 0
}
func Fn5160(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var c,a,d,h,i,j,v,k,l,n,o,p,e,q,r,s int32
var t,w,u,f,g,x int32
c=l1+20
a:a=c+1
d=int32(*(*int8)(unsafe.Add(b,uint32(c))))
h=d&255
if h==32{c=a
goto a
}
if 4294967290<uint32(d-14){c=a
goto a
}
i=1
switch h-43{case 0:j=i
goto b
default:case 2:goto c
}
k=a-1
l=d
n=i
d:o=0
p=l-48
if uint32(p)<=9{goto e
}
f=o
f:if n!=0{goto g
}
g=f
h:if uint32(g-51)<=4294967245{goto i
}
*(*float64)(unsafe.Add(b,uint32(l2+l3)))=base.F64_div(base.F64_convert_i32_u(g),float64(100))
return 0
b:v=int32(*(*int8)(unsafe.Add(b,uint32(a))))
k=a
l=v
n=j
goto d
c:j=0
goto b
e:e=k+1
q=p
r=o
j:s=10
t=r*s-q
w=int32(*(*int8)(unsafe.Add(b,uint32(e))))
u=w-48
if uint32(u)<uint32(s){e=e+1
q=u
r=t
goto j
}
f=t
goto f
g:g=0-f
goto h
i:Fn5134(m,2,9818814,0)
b=m.M
x=m.ExcPending
if x==0{return-1
}
return 0
}
func Fn5174(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,e,c,d,f int32
b= *_i32(a,uint32(l0))
if b==0{d=0
}else{e= *_i32(a,uint32(l1)+316)
c=b-e
*_i32(a,uint32(l0))=c
d=c
}
Fn5175(m,l3+d,l1,l2,l3)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
func Fn5220(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d int32
_=c
c=27990356
a= *(*int32)(unsafe.Add(b,_consts[58]))
*(*int32)(unsafe.Add(b,_consts[58]))=a+(l1+7)&-8
if l1!=0{base.MemoryCopy(m,a,l0,l1)
}else{}
Fn11415(m,l0)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
return a
}
func Fn5338(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
_,_=e,i
b=Fn13251(m,28088176,8706570,3)
a=m.M
if b!=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+4)
e=Fn13311(m,27991288,c,d)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+4)
i=Fn13311(m,27991232,g,h)
a=m.M
j=m.ExcPending
if j==0{goto b
}
c:return
}
func Fn5341(m*base.Module,l0 int32)int32{a:=m.M
var b,c,e,f,g,h,d int32
b=0
c= *_i32(a,uint32(l0)+68)
if c==b{d=b
}else{e= *(*int32)(unsafe.Add(a,_consts[59]))
f= *_i32(a,uint32(c)+8)
g=int32(*_u8(a,uint32(e+f<<2)))
if g&1!=0{d=b
}else{h=int32(*_u8(a,uint32(c)+5))
d=base.B2i32(h&2==0)
}
}
return d
}
func Fn5385(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,a,e,f,g,h int32
c=0
d=m.G0
a=d-16
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l2)+16))
Fn12023(m,l0,l2,e,a,c,c,l1,c)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+8)))
Fn13803(m,a)
b=m.M
h=m.ExcPending
if h==0{m.G0=a+16
return base.B2i32(g==0)
}
a:return 0
}
func Fn5502(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,e,f,d,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+16)
if c!=0{goto c
}
Fn11566(m,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
d:d= *_i32(a,uint32(b)+20)
if d!=0{goto e
}
b:return
c:Fn11565(m,l2,base.I64_extend_i32_u(c))
a=m.M
e=m.ExcPending
if e==0{goto d
}
a:return
e:Fn11571(m,l2,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn5504(m*base.Module,l0 int32)int32{a:=m.M
var b,i,j,k,c,l,d,n,o,e,f,p,g,h int32
b= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(b))
j=Fn36646(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto b
}
c:n= *_i32(a,uint32(b))
Fn36614(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d:e=0
f= *_i32(a,uint32(b))
if f==e{goto e
}
p= *_i32(a,uint32(f)+256)
g=p
f:if g!=0{goto g
}
h=e
h:return h
a:return 0
b:c= *_i32(a,uint32(b))
if c==0{goto i
}
l= *_i32(a,uint32(c)+256)
d=l
j:if d!=1{goto d
}
goto c
i:d=1
goto j
e:g=1
goto f
g:h= -1
goto h
}
func Fn5542(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var b,c,d,e,f,g,h int32
var i int64
b=0
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(c))
e=Fn22904(m,d,l1+20,b,b,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto b
}
h= *_i32(a,uint32(c))
i=int64(*_i32(a,uint32(h)+104))
return i
a:return 0
b:Fn5529(m,l0,0,9124219,206)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return-1
}
func Fn5574(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d int64
var b,e,c,f int32
d= *(*int64)(unsafe.Add(a,_consts[60]))
*(*int64)(unsafe.Add(a,_consts[61]))=d
b=0
*(*int32)(unsafe.Add(a,_consts[62]))=b
Fn13253(m,27991832,b,4190,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn13253(m,27991888,c,4190,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn5864(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c,e,f,g int32
_=f
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+88)
if d!=3{goto a
}
c= *_i32(a,uint32(b)+80)
if c==0{goto a
}
e= *_i32(a,uint32(b)+92)
if e!=0{goto a
}
f=Fn11207(m,c,3)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(b)+80)=0
a:return 0
b:return 0
}
func Fn5955(m*base.Module,l0 int32,l1 int64,l2 int64)int64{b:=m.M
var c,a,d int32
var e,f int64
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=23313120
e= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=e
f=Fn5986(m,a,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
m.G0=a+16
return f
}
func Fn5965(m*base.Module,l0 int32,l1 int64,l2 int64)int64{b:=m.M
var c,a,d int32
var e,f int64
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=23313140
e= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=e
f=Fn5986(m,a,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
m.G0=a+16
return f
}
func Fn5970(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,c,e,f int32
var g int64
_=e
d=m.G0
a=d-16
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+8))=0
c=8
e=Fn5951(m,a+c,c,1)
b=m.M
f=m.ExcPending
if f!=0{return
}
*(*int64)(unsafe.Add(b,uint32(l0)+8))=8
g= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(l0)))=g
m.G0=a+16
return
}
func Fn5973(m*base.Module,l0 int32,l1 int64,l2 int64)int64{b:=m.M
var c,a,d int32
var e,f int64
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=23313180
e= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=e
f=Fn5986(m,a,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
m.G0=a+16
return f
}
func Fn5975(m*base.Module,l0 int32,l1 int64,l2 int64)int64{b:=m.M
var c,a,d int32
var e,f int64
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=23313200
e= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=e
f=Fn5986(m,a,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
m.G0=a+16
return f
}
func Fn6024(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
Fn13803(m,27996056)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[63]))=0
c=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if c!=0{goto b
}
c:return 0
a:return 0
b:Fn14260(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn13803(m,27996072)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[64]))=0
goto c
}
func Fn6295(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g int32
_=f
c=int32(*_u8(a,uint32(l0)+24))
if c==8{goto a
}
b:e= *(*int32)(unsafe.Add(a,_consts[65]))
f=Fn11970(m,e,8421528,0)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return
d: *_i64(a,uint32(b)+192)=0
return
a:d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
if b!=0{goto d
}
goto b
c:return
}
func Fn6522(m*base.Module,l0 int32,l1 int64){b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-48
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)))=l1
c=a+16
e=Fn11088(m,c,21,8442292,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn6484(m,l0,c,e)
b=m.M
g=m.ExcPending
if g==0{m.G0=a+48
return
}
a:return
}
func Fn6633(m*base.Module,l0 int32){a:=m.M
var c,b,d,f,g,e,h,i int32
c=l0-8
b= *_i32(a,uint32(c))
if b!=0{goto b
}
c:Fn13600(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
b:d= *_i32(a,uint32(b)+84)
if d!=0{goto d
}
e=b
e:Fn6634(m,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
d:Fn6634(m,d)
a=m.M
f=m.ExcPending
if f==0{g= *_i32(a,uint32(c))
e=g
goto e
}
a:return
}
func Fn6685(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+40)
if c!=0{goto b
}
c:Fn13518(m,b+8)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(b))
Fn6596(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
b:Fn13313(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(b)+40)
Fn11415(m,e)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
}
func Fn6694(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b=Fn11435(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=0
d=Fn6695(m,l0,l1,9263302,3,b,4980)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d<0{goto b
}
c:return
a:return
b:Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn6697(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b=Fn11435(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=0
d=Fn6695(m,l0,l1,9267497,6,b,4980)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d<0{goto b
}
c:return
a:return
b:Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn6966(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:return
b:c= *_i32(a,uint32(b)+40)
if c!=0{goto d
}
e:Fn13518(m,b+8)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(b))
Fn6596(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto c
d:Fn13313(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(b)+40)
Fn11415(m,e)
a=m.M
f=m.ExcPending
if f==0{goto e
}
a:return
}
func Fn6999(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b int32
if l3!=0{goto a
}
Fn6988(m,l0,l1,l2,l3)
b=m.ExcPending
if b!=0{goto b
}
c:return
a:Fn6985(m,l0,l1,l2,l3)
a=m.ExcPending
if a==0{goto c
}
b:return
}
func Fn7320(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(e-32))
f= *_i32(a,uint32(b))
*_i32(a,uint32(b))=f+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=b
return
}
func Fn7478(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
e=Fn7479(m,d,l1,6)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto c
}
d:return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
c:Fn13803(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=6
h= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(l1))=h
goto d
}
func Fn7501(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var d,a,e,c,f int32
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l1
e= *(*int32)(unsafe.Add(b,uint32(l1)+4))
if e&64!=0{c=6
}else{c=262
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
Fn7518(m,l0,a,0)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn7502(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,a,e,c,f,g int32
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l1
e= *(*int32)(unsafe.Add(b,uint32(l1)+4))
if e&64!=0{c=6
}else{c=262
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
f=Fn7517(m,l0,a,l2,0)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+16
return f
}
func Fn7589(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,c,f,g,h,d,i int32
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b)+16)
c=9155648
f=Fn37997(m,c)
a=m.M
Fn11631(m,e,b,c,f,l1)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=int32(*_u8(a,uint32(l1)+9))
if h!=0{d= *_i32(a,uint32(l1))
i= *_i32(a,uint32(d))
*_i32(a,uint32(d))=i-1
}else{}
return
}
func Fn7590(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,c,e,f,g int32
_=f
b= *(*int32)(unsafe.Add(a,_consts[67]))
if b!=0{goto a
}
b:return
a:d=int32(*_u8(a,uint32(l0)+9))
if d!=0{goto c
}
d:f=Fn13303(m,b,base.I64_extend_i32_u(l1),l0)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
goto b
c:c= *_i32(a,uint32(l0))
e= *_i32(a,uint32(c))
*_i32(a,uint32(c))=e+1
goto d
e:return
}
func Fn7600(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,d,i,n,x,e,y,o,b,j,p,q,c,r,z,f int32
var k,g,s,t,h,u,l,A,B,C,v int32
w=m.G0
d=w-16
m.G0=d
i=l0+20
n=Fn37997(m,l1)
a=m.M
x=Fn37997(m,i)
a=m.M
e=i
c:y=Fn37998(m,e,l1,n)
a=m.M
if y==0{goto d
}
u=Fn37988(m,e,10)
a=m.M
if u!=0{e=u+1
goto c
}
l=0
e:if l!=0{goto f
}
v=0
g:m.G0=d+16
return v
d:o=e+n
b=o
j=o
h:p=int32(*_u8(a,uint32(b)))
if base.B2i32(p!=32)&base.B2i32(p!=9)==0{goto i
}
c=Fn37988(m,b,10)
a=m.M
if c==0{goto j
}
if uint32(c)<=uint32(b){h=c
goto a
}
r=c-1
z=int32(*_u8(a,uint32(r)))
if z==13{goto k
}
f=c
l:if uint32(f)<=uint32(b){t=f
goto b
}
k=f
m:g=k-1
s=int32(*_u8(a,uint32(g)))
if base.B2i32(s!=32)&base.B2i32(s!=9)!=0{t=k
goto b
}
if uint32(b)<uint32(g){k=g
goto m
}
h=g
a: *_i32(a,uint32(d+12))=h-j
l=b
goto e
i:q=1
b=b+q
j=j+q
goto h
j:h=i+x
goto a
b:h=t
goto a
k:f=r
goto l
f:A= *_i32(a,uint32(d)+12)
B=Fn11472(m,l,A)
a=m.M
C=m.ExcPending
if C==0{v=B
goto g
}
return 0
}
func Fn7762(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g int32
_=d
c=int32(*_u8(a,uint32(l0-8)))
if c==0{goto b
}
Fn13803(m,l0-16)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c:Fn13600(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
b:b= *_i32(a,uint32(l0-32))
if b<0{goto c
}
d=Fn14042(m,b)
a=m.M
Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn7871(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,b,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *(*int32)(unsafe.Add(a,_consts[68]))
g= *_i32(a,uint32(f)+292)
b=m.T0[g].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn7880(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=m.G0
m.G0=j+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn8015(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,f,e,g,h,a int32
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if d== -1{a=c
goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l1)+16))
if f== -1{a=c
goto a
}
e=20
g=Fn36964(m,l1+e,l0+e,base.I64_extend_i32_u(d))
b=m.M
h=m.ExcPending
if h!=0{goto b
}
a=base.B2i32(g==0)
a:return a
b:return 0
}
func Fn8173(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,j,d int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-4128))
if b==0{goto c
}
i=Fn11213(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{goto d
}
d=2
e: *_i32(a,uint32(l1)+8)=d
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
c:c=0
Fn13876(m,c,9022530,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
d:d=3
goto e
}
func Fn8181(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g int32
_=f
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
e= *(*int32)(unsafe.Add(b,uint32(l0)+16))
*(*int32)(unsafe.Add(b,uint32(a)))=e-4144
f=Fn11538(m,d,8805266,a)
b=m.M
g=m.ExcPending
if g!=0{return
}
m.G0=a+16
return
}
func Fn8192(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,j,d int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-4128))
if b==0{goto c
}
i=Fn11223(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{goto d
}
d=3
e: *_i32(a,uint32(l1)+8)=d
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
c:c=0
Fn13876(m,c,9022530,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
d:d=2
goto e
}
func Fn8200(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto b
}
f= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(f-4128))
if b==0{goto c
}
Fn8837(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
c:c=0
Fn13876(m,c,9022530,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
}
func Fn8210(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,c,f,g,h int32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b-4128))
if d!=0{goto a
}
e= *_i32(a,uint32(b-4156))
if e!=0{goto a
}
c=0
Fn13876(m,c,8892423,c)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return 0
a:g=Fn13579(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h==0{return g
}
b:return 0
}
func Fn8253(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f,g int32
b= *_i32(a,uint32(l0)+80)
if b==0{goto a
}
d= *_i32(a,uint32(b)+20)
c=d-1
*_i32(a,uint32(b)+20)=c
if c!=0{goto a
}
e= *_i32(a,uint32(l0)+80)
Fn11415(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:Fn13803(m,l0+48)
a=m.M
g=m.ExcPending
if g==0{return
}
b:return
}
func Fn8283(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g int32
var h int64
b= *_i32(a,uint32(l0-24))
*_i32(a,uint32(l1))=b
h= *_i64(a,uint32(l0-32))
*_u32(a,uint32(l2))=uint32(h)
c= *_i32(a,uint32(l0)+24)
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d)+24)
if e==0{return 0
}
a:f=Fn13540(m,l0)
a=m.M
g=m.ExcPending
if g==0{return f
}
return 0
}
func Fn8338(m*base.Module,l0 int32){a:=m.M
var d,b,e,f,c,g int32
d=int32(*_u8(a,uint32(l0)+9))
if d!=0{b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b))
*_i32(a,uint32(b))=e+1
}else{}
f=int32(*_u8(a,uint32(l0)+25))
if f!=0{c= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(c))
*_i32(a,uint32(c))=g+1
}else{}
return
}
func Fn8361(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(e-72))
if b== -1{*_i32(a,uint32(l1)+8)=2
return
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(b)
return
}
func Fn8414(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c,g,h int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(b-56))
if f== -1{goto c
}
Fn8412(m,b-128)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
c:c=0
Fn13876(m,c,9057933,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
}
func Fn8472(m*base.Module,l0 int32){b:=m.M
var a,d,e,c,f int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if a==0{goto a
}
d=int32(*(*uint8)(unsafe.Add(b,uint32(a)+4)))
if d&64!=0{goto a
}
e= *(*int32)(unsafe.Add(b,uint32(a)))
c=e-1
*(*int32)(unsafe.Add(b,uint32(a)))=c
if c!=0{goto a
}
Fn11415(m,a)
b=m.M
f=m.ExcPending
if f!=0{goto b
}
a:return
b:return
}
func Fn8488(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,z,g,d,q,b,e,A,r,B,h,i,C,s,D,j int32
var k,E,t,c,u,F,G,l,n,H,v,o,p,I,w,f int32
var x int32
var J int64
y= *_i32(a,uint32(l0)+28)
if y!=0{goto d
}
g= *_i32(a,uint32(l0)+16)
d=g-88
q=g-24
b= *_i32(a,uint32(d)+20)
e= *_i32(a,uint32(q))
A= *_i32(a,uint32(d)+8)
r=A&4
if r!=0{goto e
}
if uint32(b)<=uint32(e){goto a
}
D= *_i32(a,uint32(d)+16)
j=e
k=D+e<<5+8
f:E=int32(*_u8(a,uint32(k)))
if E!=0{c=j
goto c
}
t=j+1
if b!=t{j=t
k=k+32
goto f
}
a:x=g-32
J= *_i64(a,uint32(x))
*_i64(a,uint32(x))=J+1
return
d:Fn11501(m)
a=m.M
z=m.ExcPending
if z==0{return
}
return
c:if uint32(b)<=uint32(c){goto a
}
u=b-1
if r!=0{goto g
}
if c==u{f=b
goto b
}
G= *_i32(a,uint32(d)+16)
o=G+c<<5+40
p=c+1
h:I=int32(*_u8(a,uint32(o)))
if I==0{goto i
}
f=p
b: *_i32(a,uint32(q))=f
goto a
e:if uint32(b)<=uint32(e){goto a
}
B= *_i32(a,uint32(d)+16)
h=e
i=B+e<<4+8
j:C=int32(*_u8(a,uint32(i)))
if C!=0{c=h
goto c
}
s=h+1
if b!=s{h=s
i=i+16
goto j
}
goto a
k:l=F+c<<4+24
n=c+1
l:H=int32(*_u8(a,uint32(l)))
if H==0{goto m
}
f=n
goto b
g:if c==u{f=b
goto b
}
F= *_i32(a,uint32(d)+16)
goto k
m:v=n+1
if v!=b{l=l+16
n=v
goto l
}
f=b
goto b
i:w=p+1
if w!=b{o=o+32
p=w
goto h
}
f=b
goto b
}
func Fn8497(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,c,a,e,f,g,h int32
_=g
d=m.G0
c=16
a=d-c
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
f= *(*int32)(unsafe.Add(b,uint32(l0)+16))
*(*int32)(unsafe.Add(b,uint32(a)))=f-c
g=Fn11538(m,e,8805266,a)
b=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=a+16
return
}
func Fn8978(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,d,e,g,h,f,a int32
b=0
if l0==b{a=b
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d==0{a=b
goto a
}
e=l0+4
g=Fn11211(m,d,e,l1)
c=m.M
h=m.ExcPending
if h!=0{goto b
}
if g==l1{a=e
goto a
}
f=0
*(*int32)(unsafe.Add(c,uint32(l0)))=f
a=f
a:return a
b:return 0
}
func Fn9061(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,c,h,i,j,d int32
b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
e= *_i32(a,uint32(b))
f= *(*int32)(unsafe.Add(a,_consts[69]))
g= *(*int32)(unsafe.Add(a,_consts[70]))
c=Fn13503(m,e,0,f,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c!=0{goto c
}
d=0
d:return d
b:return 0
a:return 0
c:i=Fn11213(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=i^1
goto d
}
func Fn9087(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,c,e,a,f,g int32
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
if d!=3{goto b
}
Fn9088(m,l1,l0+48,l0- -64,l0+80)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
return
b:c=3
Fn11502(m,c,c)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
a=0
Fn11503(m,1,a,a,a,a)
b=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn9181(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b,c,e,f,g int32
var d int64
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b))
if c==0{return-1
}
e=Fn11225(m,c,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *_i32(a,uint32(b))
d= *_i64(a,uint32(g)+120)
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(l3))=d
return e
}
func Fn9208(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[71]))
if b==0{goto b
}
e= *_i32(a,uint32(b))
Fn11184(m,l1,e)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
d:return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
c:return
b: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto d
}
func Fn9362(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,c int32
d= *_i32(a,uint32(l0)+28)
if d!=0{Fn11501(m)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
b=0
*(*int32)(unsafe.Add(a,_consts[72]))=b
*(*int32)(unsafe.Add(a,_consts[73]))=b
*(*uint8)(unsafe.Add(a,_consts[74]))=uint8(b)
c= *(*int32)(unsafe.Add(a,_consts[75]))
if c!=0{Fn38023(m,c)
a=m.M
*(*int32)(unsafe.Add(a,_consts[75]))=0
}else{}
*_i32(a,uint32(l1)+8)=3
return
}
func Fn9369(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,f,b,g,h,i,d int32
e= *_i32(a,uint32(l0)+28)
if e!=1{goto b
}
h=Fn13668(m,l0+48)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto c
}
d=2
d: *_i32(a,uint32(l1)+8)=d
return
b:c=1
Fn11502(m,c,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
c:d=3
goto d
}
func Fn9371(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,b,f,g int32
d= *_i32(a,uint32(l0)+28)
if d!=1{goto a
}
g=int32(*_u8(a,uint32(l0)+56))
if g==1{goto b
}
*_i32(a,uint32(l1)+8)=2
return
a:c=1
Fn11502(m,c,c)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
f=m.ExcPending
if f==0{return
}
c:return
b: *_i32(a,uint32(l1)+8)=3
return
}
func Fn9373(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,g,b,h,d,i,e int32
f= *_i32(a,uint32(l0)+28)
if f!=1{goto a
}
d=2
i=int32(*_u8(a,uint32(l0)+56))
if i&254==d{goto b
}
e=d
c: *_i32(a,uint32(l1)+8)=e
return
a:c=1
Fn11502(m,c,c)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
h=m.ExcPending
if h==0{return
}
d:return
b:e=3
goto c
}
func Fn9374(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,b,f,g int32
d= *_i32(a,uint32(l0)+28)
if d!=1{goto a
}
g=int32(*_u8(a,uint32(l0)+56))
if g==4{goto b
}
*_i32(a,uint32(l1)+8)=2
return
a:c=1
Fn11502(m,c,c)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
f=m.ExcPending
if f==0{return
}
c:return
b: *_i32(a,uint32(l1)+8)=3
return
}
func Fn9375(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,b,f,g int32
d= *_i32(a,uint32(l0)+28)
if d!=1{goto a
}
g=int32(*_u8(a,uint32(l0)+56))
if g==5{goto b
}
*_i32(a,uint32(l1)+8)=2
return
a:c=1
Fn11502(m,c,c)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
f=m.ExcPending
if f==0{return
}
c:return
b: *_i32(a,uint32(l1)+8)=3
return
}
func Fn9376(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,b,f,g int32
d= *_i32(a,uint32(l0)+28)
if d!=1{goto a
}
g=int32(*_u8(a,uint32(l0)+56))
if g==6{goto b
}
*_i32(a,uint32(l1)+8)=2
return
a:c=1
Fn11502(m,c,c)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
f=m.ExcPending
if f==0{return
}
c:return
b: *_i32(a,uint32(l1)+8)=3
return
}
func Fn9377(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,b,f,g int32
d= *_i32(a,uint32(l0)+28)
if d!=1{goto a
}
g=int32(*_u8(a,uint32(l0)+56))
if g==7{goto b
}
*_i32(a,uint32(l1)+8)=2
return
a:c=1
Fn11502(m,c,c)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
f=m.ExcPending
if f==0{return
}
c:return
b: *_i32(a,uint32(l1)+8)=3
return
}
func Fn9379(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,b,f,g int32
d= *_i32(a,uint32(l0)+28)
if d!=1{goto a
}
g=int32(*_u8(a,uint32(l0)+56))
if g==8{goto b
}
*_i32(a,uint32(l1)+8)=2
return
a:c=1
Fn11502(m,c,c)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
f=m.ExcPending
if f==0{return
}
c:return
b: *_i32(a,uint32(l1)+8)=3
return
}
func Fn9384(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,i,b,j,d,k,l,n,o,p,e,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=1{goto a
}
d=l0+48
k=int32(*_u8(a,uint32(d)+8))
switch k-7{case 0:e=1
goto b
case 1:goto c
default:}
e=0
b:f=e
d:if f!=0{goto e
}
g=2
f: *_i32(a,uint32(l1)+8)=g
return
a:c=1
Fn11502(m,c,c)
a=m.M
i=m.ExcPending
if i!=0{goto g
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
j=m.ExcPending
if j==0{return
}
g:return
c:l= *_i32(a,uint32(d))
n= *_i32(a,uint32(l)+16)
o= *(*int32)(unsafe.Add(a,_consts[5]))
p=Fn13699(m,n,o)
a=m.M
f=p
goto d
e:g=3
goto f
}
func Fn9521(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g int32
if l2!=0{goto a
}
d=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if d==0{goto b
}
c:f=Fn10974(m,l0,l1,7388,0,l3)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
return f
a:b=0
Fn10898(m,b,2,8663268,b)
a=m.M
c=m.ExcPending
if c==0{return 0
}
d:return 0
b:e=1
*(*uint8)(unsafe.Add(a,_consts[76]))=uint8(e)
goto c
}
func Fn9587(m*base.Module,l0 int32)int32{a:=m.M
var j,s,e,t,k,f,l,b,c,n,u,v,o,g,p,h int32
var d,q,w int32
var r,x,y,i,z int64
_,_=s,x
if l0==0{goto e
}
s=28081088
r= *_i64(a,uint32(l0)+8)
if r==0{goto f
}
i=r
g:e= *(*int32)(unsafe.Add(a,_consts[77]))
t= *(*int32)(unsafe.Add(a,_consts[78]))
k= *_i32(a,uint32(e+(t|base.I32_wrap_i64(i))<<2))
if k== -1{goto h
}
f=k+e
l= *_i32(a,uint32(f)+24)
if l==l0{h=f
goto b
}
b=f
c=l
i:z= *_i64(a,uint32(b)+16)
if z!=i{goto a
}
if c==0{goto a
}
n= *_i32(a,uint32(c)+16)
u= *_i32(a,uint32(l0)+16)
if n!=u{goto a
}
v=Fn37983(m,c+20,l0+20,n)
a=m.M
if v==0{h=b
goto b
}
a:o= *_i32(a,uint32(b)+12)
if o== -1{goto j
}
g=o+e
p= *_i32(a,uint32(g)+24)
if p!=l0{b=g
c=p
goto i
}
h=g
b:d=h
c:if d!=0{q=d
goto d
}
return 0
d:w= *_i32(a,uint32(q))
return w
e:j=Fn13251(m,28081088,8785535,9)
a=m.M
if j!=0{q=j
goto d
}
return 0
f:x=Fn13772(m,l0)
a=m.M
y= *_i64(a,uint32(l0)+8)
i=y
goto g
h:d=0
goto c
j:d=0
goto c
}
func Fn9663(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0-4))
f= *_i32(a,uint32(l0-8))
g= *_i32(a,uint32(f)+16)
m.T0[g].(func(*base.Module,int32))(m,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn13600(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=m.G0
m.G0=j+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn9758(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,g,h,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d==0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if e==0{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if f==0{b=a
}else{g= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if g==0{b=a
}else{h= *(*int32)(unsafe.Add(c,uint32(l0)+16))
b=base.B2i32(h!=0)
}
}
}
}
}
return b
}
func Fn9796(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var i,q,e,k,r,d,b,l,f,s,n,g,t,o,h,u int32
var p,v,a,j int32
i=0
q=m.G0
e=q-16
m.G0=e
if l0==i{j=i
}else{if l1==0{j=i
}else{k=e+12
r=m.G0
d=r-16
m.G0=d
b=1
if k==0{a=b
}else{if l0==0{a=b
}else{if uint32(l1)<=uint32(l0){a=b
}else{l=0
*(*uint8)(unsafe.Add(c,uint32(d)+12))=uint8(l)
f=Fn9755(m,d+12,l0,l1)
c=m.M
if f==l{a=b
}else{if uint32(l1)<=uint32(f){a=b
}else{s=int32(*(*uint8)(unsafe.Add(c,uint32(f))))
if s!=46{a=b
}else{n=d+12
Fn9756(m,n,k)
c=m.M
g=Fn9755(m,n,f+1,l1)
c=m.M
if g==0{a=b
}else{if uint32(l1)<=uint32(g){a=b
}else{t=int32(*(*uint8)(unsafe.Add(c,uint32(g))))
if t!=46{a=b
}else{o=d+12
Fn9756(m,o,e+13)
c=m.M
h=Fn9755(m,o,g+1,l1)
c=m.M
if h==0{a=b
}else{if uint32(l1)<=uint32(h){a=b
}else{u=int32(*(*uint8)(unsafe.Add(c,uint32(h))))
if u!=46{a=b
}else{p=d+12
Fn9756(m,p,e+14)
c=m.M
v=Fn9755(m,p,h+1,l1)
c=m.M
if v!=l1{a=b
}else{Fn9756(m,d+12,e+15)
c=m.M
a=0
}
}
}
}
}
}
}
}
}
}
}
}
}
m.G0=d+16
j=base.B2i32(a==0)
}
}
m.G0=e+16
return j
}
func Fn9821(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f int32
_,_=c,e
c=28084956
d= *(*int32)(unsafe.Add(a,_consts[79]))
*(*int32)(unsafe.Add(a,_consts[80]))=d
b=0
*(*int32)(unsafe.Add(a,_consts[79]))=b
e=28084952
f= *(*int32)(unsafe.Add(a,_consts[81]))
*(*int32)(unsafe.Add(a,_consts[82]))=f
*(*int32)(unsafe.Add(a,_consts[81]))=b
return
}
func Fn9892(m*base.Module,l0 int32){a:=m.M
var b,f,c,d,g,h,i,e,j int32
b=0
f= *_i32(a,uint32(l0)+12)
if b<f{goto a
}
b:return
a:c=b
d=b
c:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g+c))
Fn9925(m,h,l0)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
e=d+1
j= *_i32(a,uint32(l0)+12)
if e<j{c=c+4
d=e
goto c
}
goto b
d:return
}
func Fn9897(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,c,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:Fn38023(m,l0)
a=m.M
k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
c= *_i32(a,uint32(b)+4)
if c!=0{goto e
}
f:Fn38023(m,b)
a=m.M
j=m.G0
m.G0=j+32
goto c
d:base.Wasm_trap_unreachable()
for{}
e:Fn9897(m,c)
a=m.M
goto f
}
func Fn9934(m*base.Module,l0 int32)int32{b:=m.M
var e,a,k,f,g,h,i,c,d,l int32
var j int64
e=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(12)))
a=Fn38022(m,e)
b=m.M
if a==0{}else{k=int32(*(*uint8)(unsafe.Add(b,uint32(a-4))))
if k&3==0{}else{if e==0{}else{base.MemoryFill(m,a,int32(0),e)
}
}
}
if l0!=0{f=1
g=int32(uint32(l0)>>3)+base.B2i32(l0&7!=0)
j=base.I64_extend_i32_u(f)*base.I64_extend_i32_u(g)
h=base.I32_wrap_i64(j)
if uint32(f|g)<65536{c=h
}else{if base.I32_wrap_i64(int64(uint64(j)>>32))!=0{i= -1
}else{i=h
}
c=i
}
d=Fn38022(m,c)
b=m.M
if d==0{}else{l=int32(*(*uint8)(unsafe.Add(b,uint32(d-4))))
if l&3==0{}else{if c==0{}else{base.MemoryFill(m,d,int32(0),c)
}
}
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=d
}else{}
*(*int32)(unsafe.Add(b,uint32(a)))=l0
return a
}
func Fn9988(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c int32
a=Fn38022(m,l1+1)
b=m.M
if a!=0{if l1==0{}else{if l1==0{}else{base.MemoryCopy(m,a,l0,l1)
}
}
c=0
*(*uint8)(unsafe.Add(b,uint32(l1+a)))=uint8(c)
}else{}
return a
}
func Fn10005(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var c,b int32
*_i32(a,uint32(l0)+8)=l3
*_i32(a,uint32(l0)+4)=l2
*_i32(a,uint32(l0))=l1
if l4!=0{c= *_i32(a,uint32(l4)+12)
*_i32(a,uint32(l4)+12)=c+1
b=l4
}else{b=0
}
*_i32(a,uint32(l0)+20)=l6
*_i32(a,uint32(l0)+16)=l5
*_i32(a,uint32(l0)+12)=b
return
}
func Fn10060(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b int32
c=2
d=int32(*(*uint8)(unsafe.Add(a,_consts[83])))
if d&4==0{b=c
goto a
}
Fn10048(m)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if f!=1{b=c
goto a
}
*(*int64)(unsafe.Add(a,_consts[85]))=1
b=3
a: *_i32(a,uint32(l1)+8)=b
return
b:return
}
func Fn10088(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,g,e,f int32
c= *(*int32)(unsafe.Add(b,_consts[86]))
if c!=0{goto a
}
b:return 0
a:a=27827472
d=c
c:g=Fn37990(m,d,l0)
b=m.M
if g==0{goto d
}
e=a+16
f= *(*int32)(unsafe.Add(b,uint32(e)))
if f!=0{a=e
d=f
goto c
}
goto b
d:return a
}
func Fn10200(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
Fn9881(m,e,9783798,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0))
Fn9882(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn10409(m*base.Module,l0 int32){a:=m.M
var b int32
*_i64(a,uint32(l0)+40)=80
*_i64(a,uint32(l0)+32)=2
b=0
*_u8(a,uint32(l0)+24)=uint8(b)
*_i32(a,uint32(l0)+20)=b
*_u8(a,uint32(l0)+16)=uint8(b)
*_i64(a,uint32(l0)+8)=0
*_u8(a,uint32(l0))=uint8(b)
return
}
func Fn10445(m*base.Module,l0 int32)int64{a:=m.M
var c,d,b,e,f int32
var g,h int64
c= *_i32(a,uint32(l0))
if c==0{g=int64(*_i32(a,uint32(l0)+24))
return g
}
d= *_i32(a,uint32(c))
if d==0{h=int64(*_i32(a,uint32(l0)+24))
return h
}
b=d+8
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(b)+8)
Fn38023(m,f)
a=m.M
*_i32(a,uint32(b)+8)=0
return base.I64_extend_i32_s(e)
}
func Fn10446(m*base.Module,l0 int32)int64{a:=m.M
var c,d,b,e,f int32
var g,h int64
c= *_i32(a,uint32(l0))
if c==0{g=int64(*_i32(a,uint32(l0)+28))
return g
}
d= *_i32(a,uint32(c))
if d==0{h=int64(*_i32(a,uint32(l0)+28))
return h
}
b=d+8
e= *_i32(a,uint32(b)+4)
f= *_i32(a,uint32(b)+8)
Fn38023(m,f)
a=m.M
*_i32(a,uint32(b)+8)=0
return base.I64_extend_i32_s(e)
}
func Fn10451(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_=d
b= *_i32(a,uint32(l0)+20)
if b!=0{goto a
}
b:return
a:c= *_i32(a,uint32(b))
if c!=0{goto c
}
d:Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
*_i32(a,uint32(l0)+20)=0
goto b
c:d=Fn37412(m,c)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(b))=0
goto d
}
e:return
}
func Fn10553(m*base.Module,l0 int32)int32{a:=m.M
var d,j,g,k,h,b,c,i,q,r,l,n,o,e,f,s int32
var t,u,p,v int32
if l0!=0{goto c
}
d:return 0
c:d=23656528
e:j= *_i32(a,uint32(d+4))
g=0
k=int32(*_u8(a,uint32(j)))
if k==g{e=l0
f=g
goto a
}
h=j+1
b=l0
c=k
f:i=int32(*_u8(a,uint32(b)))
if i==0{goto g
}
if c==i{goto b
}
q=Fn37838(m,c)
a=m.M
r=Fn37838(m,i)
a=m.M
if q==r{goto b
}
e=b
f=c
a:s=Fn37838(m,f)
a=m.M
t=int32(*_u8(a,uint32(e)))
u=Fn37838(m,t)
a=m.M
if s-u==0{goto h
}
p=d+28
v= *_i32(a,uint32(p))
if v!=0{d=p
goto e
}
goto d
i:e=n
f=g
goto a
g:e=b
f=c
goto a
b:l=1
n=b+l
o=int32(*_u8(a,uint32(h)))
if o!=0{h=h+l
b=n
c=o
goto f
}
goto i
h:return d
}
func Fn10579(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,d,f,g,h,b int32
c=l1
e= *(*int32)(unsafe.Add(a,_consts[87]))
d=m.T0[e].(func(*base.Module)int32)(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+556)=d
g= *_i32(a,uint32(d))
m.T0[g].(func(*base.Module,int32))(m,l0)
a=m.M
h=m.ExcPending
if h==0{b=l0+524
*_u8(a,uint32(b)+20)=uint8(c)
*_i32(a,uint32(b)+16)=8149
*_i32(a,uint32(b)+12)=16
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
*_u8(a,uint32(l0)+552)=uint8(c)
return
}
a:return
}
func Fn10580(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *(*int32)(unsafe.Add(a,_consts[88]))
m.T0[f].(func(*base.Module,int32,int32))(m,b,1)
a=m.M
g=m.ExcPending
if g==0{goto c
}
return
}
func Fn10596(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
var j int64
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
j= *_i64(a,uint32(l0)+24)
e= *_i32(a,uint32(l0)+860)
f= *_i32(a,uint32(e)+20)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,base.B2i32(j!=base.I64_extend_i32_u(l1)))
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn10628(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b=0
f= *_i32(a,uint32(l0)+864)
g= *_i32(a,uint32(f)+208)
h=m.T0[g].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1,b,b)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn10629(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,a,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
a=0
f= *(*int32)(unsafe.Add(b,uint32(l0)+864))
g= *(*int32)(unsafe.Add(b,uint32(f)+208))
h=m.T0[g].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,a,a,a)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn10649(m*base.Module,l0 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
_=i
d=27829656
e= *(*int32)(unsafe.Add(a,_consts[89]))
b=m.T0[e].(func(*base.Module,int32,int32)int32)(m,d,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
c= *_i32(a,uint32(b))
if c==0{goto b
}
g= *_i32(a,uint32(c)+864)
h= *_i32(a,uint32(g)+244)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,c,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return b
a:return 0
}
func Fn10693(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,c,g,h,i int32
_=g
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+36)
if c!=0{goto b
}
c:i=m.G0
m.G0=i+32
return 1
a:base.Wasm_trap_unreachable()
for{}
b:g=m.T0[c].(func(*base.Module,int32)int32)(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn10751(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,g,f,a int32
c=9432357
if l0==0{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)))
if d==0{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(d)+88))
g=int32(*(*uint8)(unsafe.Add(b,uint32(e)+513)))
if g!=0{f=e+513
}else{f=9432357
}
a=f
}
}
return a
}
func Fn10781(m*base.Module,l0 int32,l1 int64)int32{b:=m.M
var d,e,f,a,g,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
a= *(*int32)(unsafe.Add(b,uint32(l0)+24))
if a==0{goto b
}
g= *(*int32)(unsafe.Add(b,uint32(a)+16))
h=m.T0[g].(func(*base.Module,int32,int64)int32)(m,a,l1)
b=m.M
i=m.ExcPending
if i!=0{goto c
}
c=h
d:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=1
goto d
c:return 0
}
func Fn10818(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+80)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn11217(m,g,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=m.G0
m.G0=k+32
return i
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn10891(m*base.Module)int32{a:=m.M
var b,e,c,f,d int32
b= *(*int32)(unsafe.Add(a,_consts[90]))
if b!=0{goto c
}
d:c= *(*int32)(unsafe.Add(a,_consts[91]))
if c!=0{goto e
}
a:d=9370927
b:return d
c:e=int32(*_u8(a,uint32(b)))
if e!=0{d=b
goto b
}
goto d
e:f=int32(*_u8(a,uint32(c)))
if f!=0{d=c
goto b
}
goto a
goto a
}
func Fn10892(m*base.Module)int32{a:=m.M
var b,e,c,f,d int32
b= *(*int32)(unsafe.Add(a,_consts[92]))
if b!=0{goto c
}
d:c= *(*int32)(unsafe.Add(a,_consts[91]))
if c!=0{goto e
}
a:d=9370927
b:return d
c:e=int32(*_u8(a,uint32(b)))
if e!=0{d=b
goto b
}
goto d
e:f=int32(*_u8(a,uint32(c)))
if f!=0{d=c
goto b
}
goto a
goto a
}
func Fn10893(m*base.Module)int32{a:=m.M
var b,e,c,f,d int32
b= *(*int32)(unsafe.Add(a,_consts[93]))
if b!=0{goto c
}
d:c= *(*int32)(unsafe.Add(a,_consts[91]))
if c!=0{goto e
}
a:d=9370927
b:return d
c:e=int32(*_u8(a,uint32(b)))
if e!=0{d=b
goto b
}
goto d
e:f=int32(*_u8(a,uint32(c)))
if f!=0{d=c
goto b
}
goto a
goto a
}
func Fn10901(m*base.Module,l0 int32)int32{c:=m.M
var d,e,a,f,g,h,i,b int32
d=0
e=m.G0
a=e-144
m.G0=a
f= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if f!=0{b=d
goto a
}
g=Fn11219(m,l0,a)
c=m.M
h=m.ExcPending
if h!=0{goto b
}
if g!=0{b=d
goto a
}
i= *(*int32)(unsafe.Add(c,uint32(a)+48))
b=i
a:m.G0=a+144
return b
b:return 0
}
func Fn10908(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g int32
c=m.G0
b=c-16
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+4)=9432964
*_i32(a,uint32(b))=8743583
Fn9007(m,2,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn11006(m,l0)
a=m.M
g=m.ExcPending
if g==0{m.G0=b+16
return
}
a:return
}
func Fn10972(m*base.Module)int32{var c,a,e,f,g,d,h,i,b int32
c=0
a=Fn10974(m,23672256,22,8496,c,112)
e=m.ExcPending
if e!=0{goto a
}
f=Fn10975(m,a)
g=m.ExcPending
if g!=0{goto a
}
if f==0{b=c
goto b
}
d= -1
if a==0{b=d
goto b
}
Fn10958(m,a)
h=m.ExcPending
if h!=0{goto a
}
Fn11415(m,a)
i=m.ExcPending
if i!=0{goto a
}
b=d
b:return b
a:return 0
}
func Fn10994(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e int32
var f,b int64
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *(*int32)(unsafe.Add(a,_consts[1]))
if e!=0{f=int64(*(*int32)(unsafe.Add(a,_consts[19])))
b=f
}else{b=0
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=b
return
}
func Fn10995(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b int32
var e int64
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
b= *(*int32)(unsafe.Add(a,_consts[1]))
if b!=0{e=int64(*_u32(a,uint32(b)+24))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
return
}
*_i32(a,uint32(l1)+8)=2
return
}
func Fn10996(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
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
f= *(*int32)(unsafe.Add(a,_consts[1]))
if f!=0{goto d
}
b:return
c:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
d:Fn13758(m,1,8498,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn11105(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,g,b int32
if 0<=l1{goto a
}
b: *_i32(a,uint32(l0)+8)=3
return-1
c:d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+16)
f=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
if f!=0{goto e
}
b=0
f:return b
a:c=int32(*_u8(a,uint32(l0)+16))
if c&1!=0{goto c
}
goto b
d:return 0
e:b= -1
goto f
}
func Fn11125(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
if l1!=b{*_i32(a,uint32(l1))=0
*_i32(a,uint32(l1)+4)=b
if b!=0{c=b
}else{c=l0
}
*_i32(a,uint32(c))=l1
*_i32(a,uint32(l1)+8)=l0
*_i32(a,uint32(l0)+4)=l1
}else{}
return
}
func Fn11166(m*base.Module,l0 int32)int32{a:=m.M
var c,d,f,b,g,h,e,i,j int32
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(c))
if d==0{goto a
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if f==1{goto b
}
e=d
c:i=Fn37926(m,e)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
return i
a:return 0
b:b=0
Fn8856(m,b,b,b)
a=m.M
g=m.ExcPending
if g==0{h= *_i32(a,uint32(c))
e=h
goto c
}
d:return 0
}
func Fn11189(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-16
m.G0=a
if l2&8!=0{goto a
}
b:m.G0=a+16
return
a: *(*int32)(unsafe.Add(b,uint32(a)+12))=l5
c=0
e=Fn13851(m,c,l4,l5)
b=m.M
f=m.ExcPending
if f!=0{goto c
}
Fn11190(m,l0,l1,c,2,1,l3,e)
b=m.M
g=m.ExcPending
if g==0{goto b
}
c:return
}
func Fn11218(m*base.Module,l0 int32)int32{c:=m.M
var d,a,e,f,g,b int32
d=m.G0
a=d-16
m.G0=a
e=Fn11211(m,l0,a+15,1)
c=m.M
f=m.ExcPending
if f!=0{return 0
}
g=int32(*(*uint8)(unsafe.Add(c,uint32(a)+15)))
m.G0=a+16
if e<=0{b= -1
}else{b=g
}
return b
}
func Fn11243(m*base.Module)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=Fn11470(m,1,32)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn13254(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=d
f= *(*int32)(unsafe.Add(a,_consts[95]))
g=Fn13502(m,b,f)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(b)+24)=g
return b
}
a:return 0
}
func Fn11474(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[96]))
c=int32(*_u8(a,uint32(b)+172))
d=1
*_u8(a,uint32(b)+172)=uint8(d)
e=Fn11462(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *(*int32)(unsafe.Add(a,_consts[96]))
*_u8(a,uint32(g)+172)=uint8(c)
return e
}
func Fn11477(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[96]))
c=int32(*_u8(a,uint32(b)+172))
d=1
*_u8(a,uint32(b)+172)=uint8(d)
e=Fn11463(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *(*int32)(unsafe.Add(a,_consts[96]))
*_u8(a,uint32(g)+172)=uint8(c)
return e
}
func Fn11504(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,_consts[4]))
if d==0{goto a
}
b:Fn11415(m,l1)
b=m.M
f=m.ExcPending
if f!=0{goto c
}
m.G0=a+16
return
a: *(*int32)(unsafe.Add(b,uint32(a)))=l1
Fn11510(m,l0,8634010,a)
b=m.M
e=m.ExcPending
if e==0{goto b
}
c:return
}
func Fn11505(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,_consts[4]))
if d==0{goto a
}
b:Fn11415(m,l1)
b=m.M
f=m.ExcPending
if f!=0{goto c
}
m.G0=a+16
return
a: *(*int32)(unsafe.Add(b,uint32(a)))=l1
Fn11510(m,l0,8633817,a)
b=m.M
e=m.ExcPending
if e==0{goto b
}
c:return
}
func Fn11520(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,d,g,h,i,e int32
f= *(*int32)(unsafe.Add(a,_consts[97]))
b= *_i32(a,uint32(f)+32)
if b==0{goto a
}
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
d=0
g= *_i32(a,uint32(c)+4)
if g<d{e=d
goto b
}
a:h=Fn11521(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
e=h
b:return e
c:return 0
}
func Fn11526(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,c,d,g,h,i,e int32
f= *(*int32)(unsafe.Add(a,_consts[97]))
b= *_i32(a,uint32(f)+32)
if b==0{goto a
}
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
d=0
g= *_i32(a,uint32(c)+4)
if g<d{e=d
goto b
}
a:h=Fn11525(m,l0,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
e=h
b:return e
c:return 0
}
func Fn11527(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,f,g,h,e int32
b= *(*int32)(unsafe.Add(a,_consts[97]))
if b==0{goto a
}
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
d=0
f= *_i32(a,uint32(c)+4)
if f<d{e=d
goto b
}
a:g=Fn11525(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
e=g
b:return e
c:return 0
}
func Fn11532(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,f,g,h,e int32
b= *(*int32)(unsafe.Add(a,_consts[97]))
if b==0{goto a
}
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
d=0
f= *_i32(a,uint32(c)+4)
if f<d{e=d
goto b
}
a:g=Fn11521(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
e=g
b:return e
c:return 0
}
func Fn11562(m*base.Module,l0 int32,l1 int64,l2 int32){b:=m.M
var d,a,e,c,f,g,h int32
_=g
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l2
e= *(*int32)(unsafe.Add(b,uint32(l2)+4))
if e&64!=0{c=6
}else{c=262
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
f= *(*int32)(unsafe.Add(b,uint32(l0)))
g=Fn13303(m,f,l1,a)
b=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=a+16
return
}
func Fn11570(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e,c,f,g,h int32
_=g
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l1
e= *(*int32)(unsafe.Add(b,uint32(l1)+4))
if e&64!=0{c=6
}else{c=262
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
f= *(*int32)(unsafe.Add(b,uint32(l0)))
g=Fn13301(m,f,a)
b=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=a+16
return
}
func Fn11613(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f,d,e,g,c,h,i int32
_=h
b=0
f= *(*int32)(unsafe.Add(a,_consts[97]))
d= *_i32(a,uint32(f)+32)
if d==b{c=b
}else{e= *_i32(a,uint32(d)+12)
if e==0{c=b
}else{g= *_i32(a,uint32(e)+4)
c=int32(uint32(g)>>31)
}
}
h=Fn11612(m,l0,l1,c)
a=m.M
i=m.ExcPending
if i!=0{return
}
return
}
func Fn11626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,a,e,f int32
var c int64
d=m.G0
a=d-16
m.G0=a
c=0
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
e=Fn11625(m,l0,l1,l2,l3,l4,a)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
m.G0=a+16
return e
}
func Fn11641(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,b,e,f int32
_=c
c=28089396
d= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=l0
if l2!=0{b=3
}else{b=0
}
e=Fn13583(m,l0,l1,b)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
*(*int32)(unsafe.Add(a,_consts[98]))=d
return e
}
func Fn11645(m*base.Module,l0 int32)int32{a:=m.M
var j,k,d,e,f,l,b,c,g,n,h,i int32
j=int32(*_u8(a,uint32(l0)+8))
switch j-7{case 0:i=1
goto a
case 1:goto b
default:}
i=0
a:return i
b:k= *_i32(a,uint32(l0))
d= *_i32(a,uint32(k)+16)
e= *(*int32)(unsafe.Add(a,_consts[5]))
f= *_i32(a,uint32(d)+312)
if f==0{goto c
}
l= *_i32(a,uint32(d)+328)
b=l
c=f-1
d:g= *_i32(a,uint32(b))
n=base.B2i32(g==e)
if g==e{goto e
}
if c!=0{b=b+4
c=c-1
goto d
}
e:h=n
f:return h
c:h=0
goto f
}
func Fn11839(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,b,e,f,g,h,i int32
d= *(*int32)(unsafe.Add(a,_consts[99]))
c=Fn13251(m,d,l0,l1)
a=m.M
if c==0{goto a
}
b= *_i32(a,uint32(c))
e=int32(*_u8(a,uint32(b)+9))
if e!=1{goto a
}
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(b)+4)
h=m.T0[g].(func(*base.Module,int32)int32)(m,f)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_u8(a,uint32(b)+9)=uint8(h)
a:return
b:return
}
func Fn11875(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c= *(*int32)(unsafe.Add(a,_consts[100]))
if uint32(b)<=uint32(c){goto b
}
e= *(*int32)(unsafe.Add(a,_consts[101]))
Fn11891(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn11892(m,e,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
m.G0=b
return
b:Fn11863(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn11940(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,l,b,c,h,d,i,j,e,k int32
f=1
g= *_i32(a,uint32(l0)+12)
if g&f!=0{goto c
}
if g&4!=0{goto d
}
b= *_i32(a,uint32(l0)+24)
if b!=0{goto e
}
f:if l1==0{goto g
}
d=l1
h:i=base.B2i32(b==d)
if i==0{goto i
}
a:e=i
b:k=e
j:return k
c:k=f
goto j
d:l= *_i32(a,uint32(l0)+24)
return base.B2i32(l==l1)
e:c=b
k:if l1==c{goto l
}
h= *_i32(a,uint32(c)+8)
if h!=0{c=h
goto k
}
goto f
l:e=1
goto b
g:e=0
goto b
i:j= *_i32(a,uint32(d)+8)
if j!=0{d=j
goto h
}
goto a
goto a
}
func Fn11961(m*base.Module,l0 int32)int32{a:=m.M
var c,b,q,h,r,f,g,i,j,k,d,l,e,n,o,s int32
var p int32
c= *_i32(a,uint32(l0)+16)
b= *(*int32)(unsafe.Add(a,_consts[68]))
if c!=b{goto b
}
p=b
c:return p
b:q=int32(*_u8(a,uint32(b)+16))
if q&1!=0{goto d
}
k=c
e:d= *_i32(a,uint32(k)+8)
l=base.B2i32(d==b)
if d==b{e=l
goto a
}
if d!=0{k=d
goto e
}
e=l
a:n=e
f:if n&1!=0{goto g
}
o=28091152
h:s= *_i32(a,uint32(o))
p=s
goto c
d:h= *_i32(a,uint32(c)+312)
if h==0{goto i
}
r= *_i32(a,uint32(c)+328)
f=r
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
goto f
g:o=28091028
goto h
}
func Fn11996(m*base.Module){a:=m.M
var c,d,b,e int32
c=Fn13602(m,28091552)
a=m.M
d=m.ExcPending
if d!=0{return
}
*(*int32)(unsafe.Add(a,_consts[4]))=c
b= *(*int32)(unsafe.Add(a,_consts[97]))
e= *_i32(a,uint32(b))
*_i32(a,uint32(b))=28089832
*(*int32)(unsafe.Add(a,_consts[102]))=e
return
}
func Fn11999(m*base.Module,l0 int32)int32{a:=m.M
var b,c,h,d,e,f,i,j,g int32
b=int32(*_u8(a,uint32(l0)+8))
if b==12{goto b
}
d=l0
e=b
c:if e==8{goto d
}
a:g=0
e:return g
b:c= *_i32(a,uint32(l0))
h=int32(*_u8(a,uint32(c)+8))
d=c
e=h
goto c
d:f=1
i= *_i32(a,uint32(d))
j= *_i32(a,uint32(i))
if j==f{g=f
goto e
}
goto a
goto a
}
func Fn12076(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=d
Fn13876(m,0,9557447,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn12080(m*base.Module,l0 int32){b:=m.M
var d,a,e,f int32
var c int64
d=m.G0
a=d-16
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)))
c= *(*int64)(unsafe.Add(b,uint32(e)+8))
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
Fn13870(m,2,9531794,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn12458(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,b,e,f int32
d= *_i32(a,uint32(l1)+12)
c= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(c))
*_i32(a,uint32(l0+d))=b
e=int32(*_u8(a,uint32(c)+9))
if e!=0{f= *_i32(a,uint32(b))
*_i32(a,uint32(b))=f+1
}else{}
return l1+28
}
func Fn12468(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d int32
var b int64
c= *(*int32)(unsafe.Add(a,_consts[103]))
if c&-4438!=0{}else{d= *_i32(a,uint32(l1)+4)
b= *_i64(a,uint32(l0+d))
if b&-4438==0{}else{*(*uint32)(unsafe.Add(a,_consts[103]))=uint32(b)
}
}
return l1+28
}
func Fn12486(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,c,g int32
var h int64
d= *_i32(a,uint32(l1)+4)
b=l0+d
h= *_i64(a,uint32(b))
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l1)+12)
c=e+f
g= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=g
*_i64(a,uint32(c))=h
return l1+28
}
func Fn12664(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+8)
Fn12572(m,f,g,1,l1,l0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i= *_i32(a,uint32(l0))
return i+28
a:d=Fn12665(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12679(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(c)+24)
if d<0{goto a
}
h=Fn12668(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
return h
a: *_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
b=0
Fn12598(m,l0+e,b,b,l1,l0)
a=m.M
f=m.ExcPending
if f==0{g= *_i32(a,uint32(l0))
return g+28
}
b:return 0
}
func Fn12754(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,d,e,k,f,g,l,n,o,h,a,p int32
i=m.G0
c=i-16
m.G0=c
j= *(*int32)(unsafe.Add(b,uint32(l1)))
d=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+8)))
if d==10{goto b
}
f=l0
g=d
c:switch g&255-2{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
case 6:goto j
case 7:goto k
case 8,9,13,15:goto l
case 10:goto m
case 11:goto n
case 12:goto o
case 14:goto p
case 16:goto q
case 17:goto r
default:h=8793884
}
s:a=h
a: *(*int32)(unsafe.Add(b,uint32(c)+4))=a
*(*int32)(unsafe.Add(b,uint32(c)))=j
Fn13876(m,0,8615619,c)
b=m.M
p=m.ExcPending
if p!=0{goto t
}
m.G0=c+16
return
q:h=8787396
goto s
e:a=8879606
goto a
d:a=8905609
goto a
l:base.Wasm_trap_unreachable()
for{}
r:a=8524527
goto a
p:a=9023364
goto a
o:a=9017202
goto a
i:a=8423666
goto a
n:a=8952703
goto a
m:a=8952984
goto a
k:a=8987399
goto a
h:a=8850815
goto a
g:a=8524692
goto a
f:a=8482294
goto a
j:l= *(*int32)(unsafe.Add(b,uint32(f)))
n= *(*int32)(unsafe.Add(b,uint32(l)+16))
o= *(*int32)(unsafe.Add(b,uint32(n)+4))
a=o+20
goto a
b:e= *(*int32)(unsafe.Add(b,uint32(l0)))
k=int32(*(*uint8)(unsafe.Add(b,uint32(e)+16)))
f=e+8
g=k
goto c
t:return
}
func Fn13051(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=f+g
return l1+28
}
func Fn13055(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=base.F64_add(f,g)
return l1+28
}
func Fn13057(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+8)
f= *_i64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+4)
g= *_i64(a,uint32(d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=g-f
return l1+28
}
func Fn13058(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=f-g
return l1+28
}
func Fn13063(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+8)
f= *_f64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+4)
g= *_f64(a,uint32(d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=base.F64_sub(g,f)
return l1+28
}
func Fn13064(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=base.F64_sub(f,g)
return l1+28
}
func Fn13066(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=f*g
return l1+28
}
func Fn13070(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=base.F64_mul(f,g)
return l1+28
}
func Fn13135(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c int32
var g,d int64
e= *_i32(a,uint32(l1)+4)
b=l0+e
g= *_i64(a,uint32(b))
d=g+1
*_i64(a,uint32(b))=d
f= *_i32(a,uint32(l1)+12)
c=l0+f
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=d
return l1+28
}
func Fn13139(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c int32
var g,d int64
e= *_i32(a,uint32(l1)+4)
b=l0+e
g= *_i64(a,uint32(b))
d=g-1
*_i64(a,uint32(b))=d
f= *_i32(a,uint32(l1)+12)
c=l0+f
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=d
return l1+28
}
func Fn13178(m*base.Module,l0 int32){b:=m.M
var c,d,e,a,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
a= *(*int32)(unsafe.Add(b,uint32(l0)+24))
if a!=0{goto b
}
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[a].(func(*base.Module,int32))(m,l0)
b=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn13189(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
_=b
b=28089384
c= *(*int32)(unsafe.Add(a,_consts[104]))
d= *_i32(a,uint32(l0)+144)
*(*int32)(unsafe.Add(a,_consts[104]))=d
Fn12044(m)
a=m.M
e=m.ExcPending
if e!=0{return
}
*_i64(a,uint32(l0)+136)=0
*(*int32)(unsafe.Add(a,_consts[104]))=c
*_i32(a,uint32(l0)+56)=0
return
}
func Fn13196(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,c,h,i,d,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{Fn11501(m)
a=m.M
g=m.ExcPending
if g!=0{return
}
return
}
b=2
c= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(c)+72)
if h==b{i= *_i32(a,uint32(c)+108)
if i!=0{d=2
}else{d=3
}
e=d
}else{e=b
}
*_i32(a,uint32(l1)+8)=e
return
}
func Fn13197(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,h,c,d int32
e= *_i32(a,uint32(l0)+28)
if e!=0{Fn11501(m)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
b= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(b)+72)
if g!=1{h= *_i32(a,uint32(b)+108)
if h!=0{c=3
}else{c=2
}
d=c
}else{d=3
}
*_i32(a,uint32(l1)+8)=d
return
}
func Fn13248(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l0)+48)
c=int32(*_u8(a,uint32(b)+64))
if c!=0{goto a
}
d= *_i32(a,uint32(b)+48)
if d==0{goto a
}
e= *_i32(a,uint32(b)+136)
if e!=0{goto a
}
Fn13228(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g=int32(*_u8(a,uint32(b)+204))
h=g|4
*_u8(a,uint32(b)+204)=uint8(h)
a:Fn13228(m,b)
a=m.M
i=m.ExcPending
if i==0{return
}
b:return
}
func Fn13338(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int64
b= *_i64(a,uint32(l0)+8)
c= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=c
d= *_i64(a,uint32(l0))
e= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=e
*_i64(a,uint32(l1))=d
*_i64(a,uint32(l1)+8)=b
return
}
func Fn13411(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var c,g,b int64
var h,d,i,e,f,j int32
c=0
h= *(*int32)(unsafe.Add(a,_consts[105]))
d=Fn13251(m,h,l0,l1)
a=m.M
if d==0{b=c
goto a
}
i= *_i32(a,uint32(d))
e= *_i32(a,uint32(i)+20)
if e==0{b=c
goto a
}
f=0
g=Fn37979(m,e+20,f,f)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
b=g
a:return b
b:return 0
}
func Fn13412(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var c,f,b float64
var g,d,h,e,i int32
c=float64(0)
g= *(*int32)(unsafe.Add(a,_consts[105]))
d=Fn13251(m,g,l0,l1)
a=m.M
if d==0{b=c
goto a
}
h= *_i32(a,uint32(d))
e= *_i32(a,uint32(h)+20)
if e==0{b=c
goto a
}
f=Fn13787(m,e+20,0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
b=f
a:return b
b:return float64(0)
}
func Fn13436(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,h,d,i,b,j int32
c=l0+88
e=int32(*_u8(a,uint32(l0)+96))
if e==0{goto a
}
b:return c
a:f= *_i32(a,uint32(l0)+80)
g= *_i32(a,uint32(f)+284)
h= *_i32(a,uint32(g)+8)
d= *_i32(a,uint32(l0)+48)
i= *_i32(a,uint32(d)+16)
b=0
Fn12023(m,h,d,i,c,b,b,b,b)
a=m.M
j=m.ExcPending
if j==0{goto b
}
return 0
}
func Fn13533(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[106]))
f=m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4,l5)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn13534(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[107]))
f=m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,0)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn13561(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=d
Fn13876(m,0,9200340,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn13584(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=d
Fn13876(m,0,9200159,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn13782(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_=b
b=28088891
c=int32(*(*uint8)(unsafe.Add(a,_consts[108])))
d=1
*(*uint8)(unsafe.Add(a,_consts[108]))=uint8(d)
e= *(*int32)(unsafe.Add(a,_consts[109]))
f=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,0)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
*(*uint8)(unsafe.Add(a,_consts[108]))=uint8(c)
return f
}
func Fn13802(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(e&15<<2)+uint32(_consts[110]))
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn13820(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(e-8))
if b!=0{f= *_i32(a,uint32(b))
*_i32(a,uint32(b))=f+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=b
}else{}
return
}
func Fn13857(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
if l1!=0{b=int32(*_u8(a,uint32(l0)+4))
if b&64==0{c= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=c+1
}else{}
*_i32(a,uint32(l1))=l0
}else{}
d=Fn37934(m,l0+20,9137603)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn13866(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,b,f,g,h,i,j,e int32
if l0!=0{goto a
}
b:return
a:d=l0
c=l1
c:b= *_i32(a,uint32(c))
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(b)+8)
h= *_i32(a,uint32(b)+4)
i= *_i32(a,uint32(b)+12)
Fn13865(m,f,g,h,i)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
e=d-1
if e!=0{d=e
c=c+4
goto c
}
goto b
d:return
}
func Fn13872(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,c,d,e,i,j,k,l,n,o,f,p,g,q,r int32
var s,t,u int32
h=m.G0
b=h-16
m.G0=b
c=b+12
d=b+8
if base.I32_popcnt(l0)!=1{goto a
}
e=base.I32_ctz(l0)
if 14<uint32(e){goto a
}
if int32(1)<<(uint(e)%32)&30671==0{goto a
}
i=int32(*(*uint8)(unsafe.Add(a,_consts[112])))
if i!=0{goto c
}
l=Fn12007(m)
a=m.M
if l==0{goto a
}
n=Fn12015(m)
a=m.M
*_i32(a,uint32(c))=n
o=Fn12016(m)
a=m.M
f=o
d: *_i32(a,uint32(d))=f
p= *_i32(a,uint32(c))
if p==0{goto b
}
e: *_i32(a,uint32(b)+4)=l2
s= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(b)+8)
Fn13869(m,l0,s,t,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto f
}
base.Wasm_trap_unreachable()
for{}
b:q= *(*int32)(unsafe.Add(a,_consts[111]))
r= *_i32(a,uint32(q)+44)
*_i32(a,uint32(c))=r
goto e
a:g=0
*_i32(a,uint32(d))=g
*_i32(a,uint32(c))=g
goto b
c:j= *(*int32)(unsafe.Add(a,_consts[113]))
*_i32(a,uint32(c))=j
k= *(*int32)(unsafe.Add(a,_consts[114]))
f=k
goto d
f:return
}
func Fn13896(m*base.Module)int32{e:=m.M
var a,b,f,g,c,d int32
a=23773888
b:b= *(*int32)(unsafe.Add(e,uint32(a)))
if b==0{goto a
}
f=Fn11588(m,b)
e=m.M
g=m.ExcPending
if g!=0{goto c
}
if f!=0{goto a
}
d= -1
d:return d
e:d=0
goto d
a:c=a+4
if uint32(c)<23774168{a=c
goto b
}
goto e
c:return 0
}
func Fn13958(m*base.Module){a:=m.M
var c,d,e,b int32
c=int32(*(*uint8)(unsafe.Add(a,_consts[115])))
if c!=0{goto a
}
b:e=0
*(*uint8)(unsafe.Add(a,_consts[116]))=uint8(e)
b= *(*int32)(unsafe.Add(a,_consts[117]))
if b!=0{goto c
}
d:return
a:Fn13313(m,28117168)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
c:Fn38023(m,b)
a=m.M
goto d
}
func Fn13965(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,b,g int32
c= *_i32(a,uint32(l0)+8)
if c<0{goto a
}
d= *_i32(a,uint32(l0)+24)
if d==0{goto b
}
b=1
c:Fn13960(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
return b
a:return 1
b:e=Fn13963(m,l0,1)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0)+24)=1
b=e
goto c
}
d:return 0
}
func Fn14120(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
var d int64
_=b
if 63<=uint32(l0-1){*(*int32)(unsafe.Add(a,_consts[118]))=28
return-1
}
b=28151192
d= *(*int64)(unsafe.Add(a,_consts[119]))
*(*int64)(unsafe.Add(a,_consts[119]))=d|int64(1)<<(uint(base.I64_extend_i32_u(l0))%64)
Fn14118(m)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return 0
}
func Fn14126(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b,d int32
if uint32(l1-1025)<=4294966271{*(*int32)(unsafe.Add(c,_consts[118]))=28
return-1
}
a=1
b=l1-a
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0+int32(uint32(b)>>3)))))
return int32(uint32(d)>>(uint(b&7)%32))&a
}
func Fn14132(m*base.Module){a:=m.M
var c,d,e,b,f,g int32
var h int64
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
b=e-16
m.G0=b
h= *(*int64)(unsafe.Add(a,_consts[120]))
*_i64(a,uint32(b)+8)=h
f= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[f].(func(*base.Module,int32))(m,b+8)
a=m.M
g=m.ExcPending
if g!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
}
func Fn14344(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,h,c int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
f=int32(*_u8(a,uint32(b-40)))
if f==0{goto b
}
c:h=int32(*_u8(a,uint32(b-8)))
if h!=0{goto d
}
c=2
e: *_i32(a,uint32(l1)+8)=c
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
f:return
b:Fn14341(m,b-48)
a=m.M
g=m.ExcPending
if g!=0{goto f
}
goto c
d:c=3
goto e
}
func Fn14450(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var d,a,c,e,f,g int32
_=e
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l3
c=l1-1
e=Fn37964(m,l0,c,l2,l3)
b=m.M
f=m.ExcPending
if f!=0{return
}
g=0
*(*uint8)(unsafe.Add(b,uint32(l0+c)))=uint8(g)
m.G0=a+16
return
}
func Fn14477(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,d,f int32
b= *_i32(a,uint32(l0)+68)
e= *_i32(a,uint32(b)+112)
c= *_i32(a,uint32(b)+116)
d=e-c
if 0<d{*_i32(a,uint32(b)+96)=l1
f= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+100)=f+c<<4
}else{}
return d
}
func Fn14481(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+uint32(_consts[122]))
if b!=0{goto a
}
b:d= *_i32(a,uint32(l0)+uint32(_consts[123]))
Fn14471(m,10,d)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
f= *_i32(a,uint32(l0)+uint32(_consts[124]))
*_i32(a,uint32(l0)+uint32(_consts[124]))=f+1
g= *_i32(a,uint32(l0)+uint32(_consts[125]))
if g!=0{goto d
}
e:return
a:Fn14482(m,l0)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return
d: *_i32(a,uint32(l0)+uint32(_consts[125]))=0
goto e
}
func Fn14532(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
*_i32(a,uint32(l1))=l0
b= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+4)=b
if b!=0{*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(l0)+16)=l1
return
}
*_i32(a,uint32(l0)+12)=l1
*_i32(a,uint32(l0)+16)=l1
return
}
func Fn14584(m*base.Module,l0 int32)int32{e:=m.M
var b,d,c,a int32
b=0
if l0==b{a=b
}else{d= *(*int32)(unsafe.Add(e,uint32(l0)+28))
if d==0{a=b
}else{c= *(*int32)(unsafe.Add(e,uint32(d)))
if c==0{a=b
}else{if uint32(c-40)<5{a=1
}else{a=base.B2i32(c==45)
}
}
}
}
return a
}
func Fn14593(m*base.Module,l0 int32)int32{a:=m.M
var b,c,f,r,s,t,g,h,i,j,d,k,u,e,v,w int32
var l,n,x,y,o,p,q int32
b= -32
a:c= *_i32(a,uint32(b)+uint32(_consts[126]))
f=int32(*_i8(a,uint32(l0)))
r=Fn14713(m,f)
a=m.M
s=int32(*_i8(a,uint32(c)))
t=Fn14713(m,s)
a=m.M
if r==t{goto b
}
l=l0
n=c
c:x=int32(*_i8(a,uint32(l)))
y=int32(*_i8(a,uint32(n)))
if y<x{goto d
}
o= -1
e:p=o
f:if p==0{goto g
}
q=b+32
if uint32(q)<=3295{b=q
goto a
}
return 0
g:return b+24002336
b:g=l0
h=c
i=f
h:if i&255==0{goto i
}
j=1
d=g+j
k=int32(*_i8(a,uint32(d)))
u=Fn14713(m,k)
a=m.M
e=h+j
v=int32(*_i8(a,uint32(e)))
w=Fn14713(m,v)
a=m.M
if u==w{g=d
h=e
i=k
goto h
}
l=d
n=e
goto c
i:p=0
goto f
d:o=1
goto e
}
func Fn14626(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,f,e int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+20))
if c!=0{goto b
}
a:return 0
b:a=c
c:d= *(*int32)(unsafe.Add(b,uint32(a)+4))
if d==0{goto d
}
f= *(*int32)(unsafe.Add(b,uint32(d)))
if f==l1{return a
}
d:e= *(*int32)(unsafe.Add(b,uint32(a)))
if e!=0{a=e
goto c
}
goto a
goto a
}
func Fn14629(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,c,d,i,j,e,f,k,l,g,n,o,p,q,r int32
var s int32
h= *_i32(a,uint32(l0)+20)
if h!=0{goto a
}
b:return 0
a:b=h
c:c= *_i32(a,uint32(b)+20)
if c==0{goto d
}
d=int32(*_u8(a,uint32(c)))
i=int32(*_u8(a,uint32(l1)))
if d==i{goto e
}
o=d
p=i
f:if base.I32_extend8_s(p)<base.I32_extend8_s(o){goto g
}
q= -1
h:r=q
i:if r==0{return b
}
d:s= *_i32(a,uint32(b))
if s!=0{b=s
goto c
}
goto b
e:j=1
e=c+j
f=l1+j
k=d
j:if k==0{goto k
}
l=int32(*_u8(a,uint32(f)))
g=int32(*_u8(a,uint32(e)))
n=1
if g==l{e=e+n
f=f+n
k=g
goto j
}
o=g
p=l
goto f
k:r=0
goto i
g:q=1
goto h
}
func Fn14732(m*base.Module,l0 int32)int32{d:=m.M
var b,c,e,f,a int32
b=0
if base.I32_popcnt(l0)!=1{a=b
}else{c=base.I32_ctz(l0)
if 18<uint32(c){a=b
}else{if int32(base.Ui32(int32(401407))>>(uint(c)%32))&1==0{a=b
}else{e= *(*int32)(unsafe.Add(d,uint32(c<<2)+uint32(_consts[127])))
f= *(*int32)(unsafe.Add(d,uint32(e)+16))
a=f
}
}
}
return a
}
func Fn14741(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g int32
var c int64
d= *_i32(a,uint32(l0)+uint32(_consts[128]))
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e))
b=m.T0[f].(func(*base.Module,int32,int32)int32)(m,d,28)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
*_i32(a,uint32(b)+24)=0
c=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
return b
}
func Fn14783(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,f,c,g,d,e int32
a=l1
for{f=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
c=l0+f<<2
g= *(*int32)(unsafe.Add(b,uint32(c)))
d=1
*(*int32)(unsafe.Add(b,uint32(c)))=g+d
e=a+d
if uint32(e)<uint32(l1+512){a=e
continue
}
break
break
}
return
}
func Fn14811(m*base.Module,l0 int32)int32{var a,b,c,d int32
if uint32(l0)<=4278255359{goto a
}
b:d= -72
c:return d
a:a=131072
if uint32(l0)<uint32(a){goto d
}
b=0
e:c=int32(uint32(l0)>>8)+l0+b
if c!=0{d=c
goto c
}
goto b
d:b=int32(uint32(a-l0)>>11)
goto e
}
func Fn15023(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,d,e,f,g int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+12))=d
e=Fn15022(m,l0,a+12,l2,l3,-1)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *(*int32)(unsafe.Add(b,uint32(a)+12))
*(*int32)(unsafe.Add(b,uint32(l1)))=g
m.G0=a+16
return e
}
func Fn15075(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,g,h,a int32
c= -1
if l0==0{a=c
goto a
}
d=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+20)))
if d&7!=0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(l0)+12))
f= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if uint32(l1)<=uint32(e-f){a=0
goto a
}
g=Fn15076(m,l0,l1)
b=m.M
h=m.ExcPending
if h!=0{goto b
}
a=g
a:return a
b:return 0
}
func Fn15086(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l0==0{}else{if l1==0{}else{b= *_i32(a,uint32(l0))
*_i32(a,uint32(l1)+12)=b
*_i32(a,uint32(l1)+16)=l2+b
c= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+20)=b+c
}
}
return
}
func Fn15142(m*base.Module,l0 int32,l1 int32)int32{var b,a int32
if l0!=3{a=0
}else{b=1
if uint32(l1-b)<2{a=b
}else{if uint32(l1-115)<2{a=b
}else{a=base.B2i32(uint32(l1-1500)<100)
}
}
}
return a
}
func Fn15189(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var c,e,a,d,f int32
c=0
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=l4
*(*int32)(unsafe.Add(b,uint32(a)))=l3
d=1
Fn15275(m,l0,d,l1,d,l3,l4,c,c,l2,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn15251(m*base.Module,l0 int32){a:=m.M
var b,e,c,f,d,g,h int32
b= *_i32(a,uint32(l0)+352)
if b==0{goto a
}
Fn15181(m,b,10347,l0)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
c= *_i32(a,uint32(l0)+352)
if c==0{goto c
}
f= *_i32(a,uint32(c)+8)
d=f
d:if d!=0{goto a
}
g= *_i32(a,uint32(l0)+352)
Fn15165(m,g,0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
*_i32(a,uint32(l0)+352)=0
a:return
b:return
c:d= -1
goto d
}
func Fn15275(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l9
Fn15276(m,l0,0,l1,l2,l3,l4,l5,l6,l7,l8,l9)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn15360(m*base.Module,l0 int32)int32{b:=m.M
var c,a,f,d,g,e int32
if l0==0{goto b
}
c= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if c!=0{goto c
}
a:g= *(*int32)(unsafe.Add(b,uint32(l0)+44))
e=g
d:return e
b:return 0
c:a=c
e:f= *(*int32)(unsafe.Add(b,uint32(a)+4))
if f==14{e=a
goto d
}
d= *(*int32)(unsafe.Add(b,uint32(a)+24))
if d!=0{a=d
goto e
}
goto a
goto a
}
func Fn15478(m*base.Module,l0 int32)int32{f:=m.M
var a,b,c,d,e int32
if l0==0{return-1
}
a= *(*int32)(unsafe.Add(f,uint32(l0)))
b=a
c= -1
for{d=c+1
e= *(*int32)(unsafe.Add(f,uint32(b)))
if e!=a{b=e
c=d
continue
}
break
break
}
return d
}
func Fn15483(m*base.Module,l0 int32){a:=m.M
var d,e,f,c,g,h,i,b,j int32
if l0!=0{goto b
}
b=0
Fn15147(m,b,b,b,23,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
b:d=int32(*_u8(a,uint32(l0)+28))
if d&2!=0{goto c
}
c=0
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0))
Fn15147(m,c,g,h,23,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
c:e= *_i32(a,uint32(l0))
Fn15273(m,e)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn15494(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
c:return
b:b=l0
d:c= *_i32(a,uint32(b))
d= *_i32(a,uint32(b)+4)
e= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[e].(func(*base.Module,int32))(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c!=0{b=c
goto d
}
goto c
a:return
}
func Fn15510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,e,d,t,u,v,w,x,y,h,z,A,i,B,C,j int32
var D,E,F,G,k,l,n,o,H,I,p,J,K,L,b,N int32
var q,O,T,U,V,W,X,Y,P,r,s,Q,Z,c,R,S int32
var g int32
f=0
if l0==f{g=f
goto b
}
if l1==0{g=f
goto b
}
e= *_i32(a,uint32(l0)+64)
if e==0{g=f
goto b
}
d=0
if e==d{c=d
goto a
}
if l1==0{c=d
goto a
}
t= *_i32(a,uint32(e)+4)
if t==0{c=d
goto a
}
u= *_i32(a,uint32(e)+16)
v=base.I32_rotl(u,int32(15))
w=u^15104
x=int32(*_u8(a,uint32(l1)))
if x!=0{goto f
}
j=w
D=v
g:E= *_i32(a,uint32(e))
F=j*81
G=7
k=5
l=base.I32_rotl(F+base.I32_rotl(D+j*9,G)*k,G)*k
n=l^F+base.I32_rotl(l,int32(14))
o=n^l+base.I32_rotl(n,int32(26))
H=o^n+base.I32_rotl(o,k)
I=H^o+base.I32_rotl(H,int32(24))
p=t-1
J=I&p
K=E+J*20
L= *_i32(a,uint32(K))
if L==0{c=d
goto a
}
b=K
N=L
q=0
h:if N!=I|-2147483648{goto c
}
O= *_i32(a,uint32(b)+4)
T= *_i32(a,uint32(e)+12)
if T==0{goto d
}
if l1!=O{goto d
}
U= *_i32(a,uint32(b)+8)
if U!=0{goto d
}
V= *_i32(a,uint32(b)+12)
if V==0{goto e
}
d:W=Fn37990(m,O,l1)
a=m.M
if W!=0{goto c
}
X= *_i32(a,uint32(b)+8)
if X!=0{goto c
}
Y= *_i32(a,uint32(b)+12)
if Y==0{goto e
}
c:P=q+(J+1)
if P&p!=0{goto i
}
r=E
j:s= *_i32(a,uint32(r))
if s==0{c=d
goto a
}
Q=q+1
if uint32(Q)<=uint32((P-s)&p){b=r
N=s
q=Q
goto h
}
c=d
a:if c==0{g=f
goto b
}
R= *_i32(a,uint32(c)+8)
if R!=0{goto k
}
S=l0
l:g=S
b:return g
f:y=x
h=l1+1
z=w
A=v
m:i=(z+y&255)*9
B=base.I32_rotl(i+A,int32(7))*5
C=int32(*_u8(a,uint32(h)))
if C!=0{y=C
h=h+1
z=i
A=B
goto m
}
j=i
D=B
goto g
n:Z= *_i32(a,uint32(b)+16)
c=Z
goto a
e:goto n
i:r=b+20
goto j
k:S=R
goto l
}
func Fn15532(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
if l0!=0{goto a
}
b:m.G0=a+16
return
a: *(*int32)(unsafe.Add(b,uint32(a)+12))=l2
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
Fn15481(m,l0,10367,a+8)
b=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn15573(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,e,c,f,g,a int32
b= -1
if l0==0{a=b
goto a
}
if l1==0{a=b
goto a
}
e= *(*int32)(unsafe.Add(d,uint32(l0)+28))
if e!=0{a=b
goto a
}
c=Fn37997(m,l1)
d=m.M
if c<=0{a=c
goto a
}
f=Fn15539(m,l0,c,l1)
d=m.M
g=m.ExcPending
if g!=0{goto b
}
a=f
a:return a
b:return 0
}
func Fn15586(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var b,a,c,d,e int32
if l0==0{goto a
}
b=int32(*(*uint8)(unsafe.Add(f,uint32(l0))))
if b==0{goto a
}
a=l0
c=b
b:if l1==c{goto c
}
d=a+1
e=int32(*(*uint8)(unsafe.Add(f,uint32(d))))
if e!=0{a=d
c=e
goto b
}
a:return 0
c:return a
}
func Fn15911(m*base.Module)int32{b:=m.M
var d,a,e,c,f int32
d= *(*int32)(unsafe.Add(b,_consts[130]))
a=m.T0[d].(func(*base.Module,int32)int32)(m,12)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a==0{goto b
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=0
*(*int64)(unsafe.Add(b,uint32(a)))=0
return a
a:return 0
b:c=0
Fn15147(m,c,c,c,16,c)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
return a
}
func Fn16043(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var e,c,d,f,g,a,h,i int32
e=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+32)))
if e&16!=0{goto a
}
a=0
h=Fn15892(m,l0,a,l2,l3,a,1,a,a)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
return h
a:c=0
d=1
f=Fn15892(m,l0,c,l2,l3,l1+24,d,d,c)
b=m.M
g=m.ExcPending
if g==0{return f
}
b:return 0
}
func Fn16138(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0==0{goto a
}
*_i32(a,uint32(l0)+8)=15
b= *_i32(a,uint32(l0)+12)
if b==0{goto a
}
c= *_i32(a,uint32(b)+132)
d= *_i32(a,uint32(b)+128)
Fn15147(m,c,0,d,12,b+136)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
a:return
b:return
}
func Fn16139(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l1<<2)+uint32(_consts[131])))
*(*int32)(unsafe.Add(b,uint32(a)))=d
Fn16140(m,l0,l1,9742251,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn16279(m*base.Module,l0 int32){a:=m.M
var g,e,b,h,d,i,j,k,l,f,c,n int32
g= *_i32(a,uint32(l0)+940)
e= *_i32(a,uint32(g)+272)
b= *_i32(a,uint32(e))
if b!=0{goto b
}
c:if b!=0{goto d
}
e:return
b:h= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e))=h
goto c
d:d=b
f:i= *_i32(a,uint32(d)+8)
Fn16928(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn16305(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+940)
f= *_i32(a,uint32(l)+272)
c= *_i32(a,uint32(f))
if c!=0{goto g
}
h:if c!=0{d=c
goto f
}
goto e
a:return
g:n= *_i32(a,uint32(c)+12)
*_i32(a,uint32(f))=n
goto h
}
func Fn16381(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f int32
if l1==0{goto a
}
if l3==0{goto a
}
b= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l1)+76)=b+1
if!(0<b){return 0
}
a:if l2!=0{goto b
}
c=64
c:d=l0+c
e= *_i32(a,uint32(d))
Fn19852(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto d
}
*_i32(a,uint32(d))=l1
return 1
b:c=60
goto c
d:return 0
}
func Fn16386(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a int32
c= *(*int32)(unsafe.Add(b,uint32(l1)+992))
if uint32(l0)<uint32(c+9){goto a
}
a=0
b:return a
a:if!(9<=uint32(l0)){a=l0<<3+24110704
goto b
}
d= *(*int32)(unsafe.Add(b,uint32(l1)+220))
return d+l0<<3-72
}
func Fn16393(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b=Fn16394(m,l0+16,l1)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if b==0{goto b
}
d= *_i32(a,uint32(l0)+8)
if d==0{goto c
}
e= *_i32(a,uint32(l0)+16)
f=Fn16395(m,l0,l0+8,l0+12,e)
a=m.M
g=m.ExcPending
if g==0{return f
}
a:return 0
b:return 0
c:return 1
}
func Fn16409(m*base.Module,l0 int64)int32{a:=m.M
var b int64
var c,d,e,f,g int32
if l0&128==0{goto b
}
b=12
c:c=Fn18804(m,b|l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto d
}
e=Fn19032(m,28160824,10584)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=int32(*(*uint8)(unsafe.Add(a,_consts[132])))
return base.B2i32(e!=0)&g
b:b=76
goto c
a:return 0
d:return 0
}
func Fn16414(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
if b!=0{goto d
}
e:Fn19451(m,b,10588)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+8)
Fn18829(m,d,9131380,678)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9131380,679)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto c
d: *_i32(a,uint32(b)+24)=10587
goto e
a:return
}
func Fn16421(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{if l1==0{b=a
}else{if l2==0{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+2312))
if d==0{b=a
}else{*(*int32)(unsafe.Add(c,uint32(l1)))=d
e= *(*int32)(unsafe.Add(c,uint32(l0)+2316))
*(*int32)(unsafe.Add(c,uint32(l2)))=e
b=1
}
}
}
}
return b
}
func Fn16443(m*base.Module,l0 int32)int32{c:=m.M
var a,i,e,d,f,g,h,b int32
a=0
if l0==a{b=a
}else{i= *(*int32)(unsafe.Add(c,uint32(l0)))
if i!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+1896))
if e==0{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(e)+672))
if d==0{b=a
}else{f=0
g= *(*int32)(unsafe.Add(c,uint32(d)+112))
*(*int32)(unsafe.Add(c,uint32(d)+112))=g+1
if f<g{h=d
}else{h=f
}
b=h
}
}
}
}
return b
}
func Fn16465(m*base.Module,l0 int32)int32{a:=m.M
var f,c,d,e,b int32
if l0==0{goto a
}
f= *_i32(a,uint32(l0))
if f!=0{goto a
}
c= *_i32(a,uint32(l0)+1000)
if c!=0{b=c
goto b
}
d= *_i32(a,uint32(l0)+4)
if d==0{goto a
}
e= *_i32(a,uint32(d)+8)
if e!=0{b=e
goto b
}
a:b=0
b:return b
}
func Fn16477(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,e,f,d int32
b=0
*_i32(a,uint32(l2))=b
c= *_i32(a,uint32(l0)+720)
if c==b{d=b
}else{e= *_i32(a,uint32(c)+12)
if e==0{d=b
}else{*_i32(a,uint32(l1))=e
f= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l2))=f
d=1
}
}
return d
}
func Fn16544(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,e,f,g,h int32
if l1==0{goto b
}
f= *_i32(a,uint32(l0)+216)
g=Fn16541(m,f,l1,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9134436,387,8418754)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,20,786690,b,b)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn16587(m*base.Module,l0 int32)int32{a:=m.M
var b,f,g,h,i,d,e,c int32
b=0
if l0==b{c=b
goto a
}
f= *_i32(a,uint32(l0))
if f!=0{c=b
goto a
}
g=Fn16324(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g==0{c=b
goto a
}
i= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(i))
if d==65536{goto c
}
e=d
d: *_i32(a,uint32(l0)+36)=e
c=1
a:return c
b:return 0
c:e=772
goto d
}
func Fn16588(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
d=Fn18980(m,l0,9237189,10650,a+8)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn16590(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e int32
_=d
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
d=Fn18980(m,l0,9283068,10652,a+8)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return 1
}
func Fn16649(m*base.Module,l0 int32)int32{var c,a,d,e,f,g,b int32
c=m.G0
a=c-16
m.G0=a
d=Fn16317(m,l0,1)
e=m.ExcPending
if e!=0{goto a
}
if d!=0{goto b
}
b=0
c:m.G0=a+16
return b
a:return 0
b:f=Fn16497(m,l0,l0+1464,64,a+12)
g=m.ExcPending
if g!=0{goto a
}
b=base.B2i32(f!=0)
goto c
}
func Fn16650(m*base.Module,l0 int32)int32{var c,a,d,e,f,g,b int32
c=m.G0
a=c-16
m.G0=a
d=Fn16317(m,l0,1)
e=m.ExcPending
if e!=0{goto a
}
if d!=0{goto b
}
b=0
c:m.G0=a+16
return b
a:return 0
b:f=Fn16497(m,l0,l0+1400,64,a+12)
g=m.ExcPending
if g!=0{goto a
}
b=base.B2i32(f!=0)
goto c
}
func Fn16679(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+32)
f= *_i32(a,uint32(l0)+2784)
g= *_i32(a,uint32(l0)+2780)
h=m.T0[g].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,l1,l2,f)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn16718(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+2684)
f= *_i32(a,uint32(e)+32)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn16790(m*base.Module,l0 int32)int32{a:=m.M
var f,c,d,e,b int32
if l0==0{goto a
}
f= *_i32(a,uint32(l0))
if f!=0{goto a
}
c= *_i32(a,uint32(l0)+2600)
if c!=0{b=c
goto b
}
d= *_i32(a,uint32(l0)+4)
if d==0{goto a
}
e= *_i32(a,uint32(d)+596)
if e!=0{b=e
goto b
}
a:b=0
b:return b
}
func Fn16844(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l4)+8)
if b!=0{goto b
}
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(l4))
m.T0[b].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l3,f)
a=m.M
g=m.ExcPending
if g==0{goto c
}
return
}
func Fn16866(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,b,f int32
c= *_i32(a,uint32(l1)+8)
if c==0{*_i32(a,uint32(l0)+2616)=2
return 1
}
Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9123752,1569,8821822)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn16899(m,l0,50,278,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn16928(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+32)
Fn18829(m,b,9123273,109)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+36)
Fn18829(m,d,9123273,110)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9123273,111)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
}
func Fn16958(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c,e int32
a=24124156
a:b=a+8
c= *(*int32)(unsafe.Add(d,uint32(a+4)))
if c==0{goto b
}
if l0!=c{a=b
goto a
}
b:e= *(*int32)(unsafe.Add(d,uint32(b)))
return e
}
func Fn16995(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,e,c,k,f,d,l,g,n,o,h,p,q,b,i int32
j= *_i32(a,uint32(l0)+4)
e=256
c=j&e
k= *_i32(a,uint32(l1)+4)
if c!=k&e{goto b
}
d= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l1))
g=d-l
if g!=0{b=g
goto a
}
if d!=0{goto c
}
d:p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(l1)+4)
b=p-q
a:if c!=0{goto e
}
i=b
f:return i
b:if c!=0{goto g
}
f=1
h:return f
g:f= -1
goto h
c:n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l1)+8)
h=Fn37983(m,n,o,d)
a=m.M
if h!=0{b=h
goto a
}
goto d
e:i=0-b
goto f
}
func Fn17058(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var b,d,a,e,f int32
b=0
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(c,uint32(a)+12))=l1
e=Fn17057(m,l0,a+12,l2,b,b,l3,l4)
c=m.M
f=m.ExcPending
if f!=0{return 0
}
m.G0=a+16
return e
}
func Fn17101(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,e,a,f,g,h,d int32
c=0
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
f=Fn17100(m,a+12,l0,c,l1,l2)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
if f!=0{d=h
}else{d=0
}
return d
}
func Fn17145(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,e,q,l,r,s,t,n,f,o,b,c,g,p,u int32
var v,w,x,y,z,A,B,C,d,h,i int32
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l1))
e= *_i32(a,uint32(j)+12)
q= *_i32(a,uint32(k)+12)
l=e-q
if l!=0{goto d
}
if e==0{goto e
}
r= *_i32(a,uint32(j)+16)
s= *_i32(a,uint32(k)+16)
t=Fn37983(m,r,s,e)
a=m.M
n=t
f:f=n
g:if f!=0{i=f
goto b
}
o=0
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l1)+4)
if b|c==o{i=o
goto b
}
g= -1
if b==0{d=g
goto a
}
if c==0{d=g
goto a
}
p= *_i32(a,uint32(b))
u= *_i32(a,uint32(c))
if p!=u{d=g
goto a
}
switch p-1{case 0:goto h
default:case 4:d=0
goto a
case 5:goto i
}
A= *_i32(a,uint32(b)+4)
B= *_i32(a,uint32(c)+4)
C=Fn17056(m,A,B)
a=m.M
d=C
a:h=d
c:i=h
b:return i
d:n=l
goto f
e:f=0
goto g
h:y= *_i32(a,uint32(b)+4)
z= *_i32(a,uint32(c)+4)
h=y-z
goto c
i:v= *_i32(a,uint32(b)+4)
w= *_i32(a,uint32(c)+4)
x=Fn19073(m,v,w)
a=m.M
h=x
goto c
}
func Fn17190(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c int32
b=Fn18827(m,12,9119336,54)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b==0{return 0
}
c=1
*_i32(a,uint32(b)+8)=c
*_i64(a,uint32(b))=0
*_i32(a,uint32(l0)+40)=b
*_i32(a,uint32(l0)+20)=c
return c
}
func Fn17253(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,f,g,h,i,d,e int32
c=0
b=Fn37997(m,l1)
a=m.M
if b<c{goto a
}
f= *_i32(a,uint32(l0)+20)
if f!=0{goto b
}
e=c
c:return e
a:return-1
b:g= *_i32(a,uint32(l0)+40)
h=Fn37951(m,l1,b,1,g)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
if h!=0{goto e
}
d=0
f:e=d
goto c
d:return 0
e:d=b
goto f
}
func Fn17281(m*base.Module,l0 int32)int32{b:=m.M
var a,d int32
var c int64
a=Fn18827(m,52,9119283,126)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{c=0
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int32)(unsafe.Add(b,uint32(a)+48))=l0
}else{}
return a
}
func Fn17282(m*base.Module)int32{b:=m.M
var a,d int32
var c int64
a=Fn18827(m,52,9119283,126)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{c=0
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int32)(unsafe.Add(b,uint32(a)+48))=0
}else{}
return a
}
func Fn17284(m*base.Module)int32{b:=m.M
var a,d int32
var c int64
a=Fn18827(m,52,9119283,126)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{c=0
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+44))=8
}else{}
return a
}
func Fn17329(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,f,g,b int32
a=0
if l1<a{b=a
}else{d=int32(uint32(l1)>>5)
e= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if e<=d{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(l0)))
g= *(*int32)(unsafe.Add(c,uint32(f+d<<2)))
b=int32(uint32(g)>>(uint(l1)%32))&1
}
}
return b
}
func Fn17336(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,a int32
c=1
d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if d==c{goto c
}
a:if l1!=0{a=0
goto b
}
a=base.B2i32(d==0)
b:return a
c:e= *(*int32)(unsafe.Add(b,uint32(l0)))
f= *(*int32)(unsafe.Add(b,uint32(e)))
if f==l1{a=c
goto b
}
goto a
goto a
}
func Fn17338(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+4)
if b==1{goto a
}
b:return base.B2i32(l1|b==0)
c:if l1==0{goto d
}
e= *_i32(a,uint32(l0)+12)
return base.B2i32(e==0)
a:c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c))
if d==l1{goto c
}
goto b
d:return 1
}
func Fn17370(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,w,d,x,y,z,A,B,e,o,C,p,f,D,b,q int32
var c,g,h,r,s,E,F,i,j,k,t,G,H,l,I,J int32
var u,v int32
n=0
Fn17286(m,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=Fn17288(m,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if d==0{e=n
goto b
}
y=Fn17312(m,d,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{e=n
goto b
}
A=Fn17368(m,l0,d,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=A
b:if l3!=0{goto f
}
c:return e
a:return 0
f:o= *_i32(a,uint32(l3)+36)
if o!=0{goto g
}
C= *_i32(a,uint32(l3)+24)
p=C-1
*_i32(a,uint32(l3)+24)=p
f= *_i32(a,uint32(l3)+32)
D= *_i32(a,uint32(l3)+20)
b= *_i32(a,uint32(D+p<<2))
if uint32(f)<=uint32(b){goto d
}
q= *_i32(a,uint32(l3)+12)
c=f-b
*_i32(a,uint32(l3)+12)=q-c
g=1
h=(q-g)&15
if c&g==0{i=c
j=h
goto e
}
r=1
s=c-r
if h!=0{i=s
j=h-r
goto e
}
E= *_i32(a,uint32(l3)+4)
F= *_i32(a,uint32(E)+320)
*_i32(a,uint32(l3)+4)=F
i=s
j=15
e:if f==b+g{goto d
}
k=j
t=i
h:if k==0{goto i
}
l=k-1
j:if l!=0{goto k
}
I= *_i32(a,uint32(l3)+4)
J= *_i32(a,uint32(I)+320)
*_i32(a,uint32(l3)+4)=J
u=15
l:v=t-2
if v!=0{k=u
t=v
goto h
}
d: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=b
goto c
g: *_i32(a,uint32(l3)+36)=o-1
goto c
i:G= *_i32(a,uint32(l3)+4)
H= *_i32(a,uint32(G)+320)
*_i32(a,uint32(l3)+4)=H
l=15
goto j
k:u=l-1
goto l
}
func Fn17373(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0==0{goto b
}
Fn17305(m,l0)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
Fn17305(m,l0+20)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17305(m,l0+40)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=int32(*_u8(a,uint32(l0)+72))
if e&1==0{goto b
}
Fn18829(m,l0,9121342,257)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:return
a:return
}
func Fn17430(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
if l0==3{goto b
}
c:return 1
b:b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+32)
Fn18570(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(b)+28)
Fn20024(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(b)+36)
Fn17985(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+40)
Fn18622(m,i)
a=m.M
j=m.ExcPending
if j==0{goto c
}
a:return 0
}
func Fn17552(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=Fn17983(m,l5,l4,l6,l7)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if b==0{goto b
}
d=Fn17551(m,l0,l1,l2,l3,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(b)+12)
Fn18622(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17985(m,b)
a=m.M
h=m.ExcPending
if h==0{return d
}
a:return 0
b:return-1
}
func Fn17555(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b int32
c= *_i32(a,uint32(l0))
switch c{case 0:goto a
case 1:goto b
default:b= -1
}
c:return b
b:g= *_i32(a,uint32(l0)+4)
h=Fn17537(m,g,l1)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
b=h
goto c
a:d= *_i32(a,uint32(l0)+4)
e=Fn17536(m,d,l1)
a=m.M
f=m.ExcPending
if f==0{return e
}
d:return 0
}
func Fn17577(m*base.Module,l0 int32)int32{a:=m.M
var b int64
if l0==0{return 0
}
*_i32(a,uint32(l0)+24)=0
b=0
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i32(a,uint32(l0)+4)=24147664
*_i32(a,uint32(l0))=27910572
return 1
}
func Fn17621(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
Fn20024(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
Fn20024(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+28)
Fn18829(m,f,9119162,64)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9119162,65)
a=m.M
h=m.ExcPending
if h==0{goto c
}
a:return
}
func Fn17624(m*base.Module,l0 int32)int32{b:=m.M
var c,g,h,d,e,f,a int32
c=0
g= *(*int32)(unsafe.Add(b,uint32(l0)))
if g!=0{a=c
}else{h=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+40)))
if h!=4{a=c
}else{d=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+41)))
if d==1{e=668
}else{e=0
}
if d==3{f=794
}else{f=e
}
a=f
}
}
return a
}
func Fn17661(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h int32
var b int64
c= *_i32(a,uint32(l0)+40)
Fn17305(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+68)
Fn17305(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+72)
Fn17305(m,g)
a=m.M
h=m.ExcPending
if h==0{b=0
*_i64(a,uint32(l0)+52)=b
*_i64(a,uint32(l0)+44)=b
*_i64(a,uint32(l0)+60)= -4294967296
return
}
a:return
}
func Fn17686(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,e,f,g,c,h int32
d= *_i32(a,uint32(l0)+40)
b=Fn17658(m,l1,l2,d,l3)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto c
}
b:return b
a:return 0
c:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9127586,929,8437772)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,16,165,c,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn17691(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,c,a,e,f,g,h int32
if l3==0{goto b
}
d= *(*int32)(unsafe.Add(b,uint32(l3)+48))
c=d
c:a=Fn17754(m,c,0,24166900)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a!=0{goto d
}
e:return 0
b:c=0
goto c
a:return 0
d:f=Fn17768(m,a,l0,l1,l2,l3)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto f
}
Fn17755(m,a)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto e
f:return a
}
func Fn17715(m*base.Module,l0 int32)int32{a:=m.M
var b,d,o,e,p,h,i,q,j,r,c,f,s,g,t,k int32
var l,u,n,v int32
if l0==0{goto a
}
b=l0
d=8501600
b:o=int32(*_i8(a,uint32(b)))
e=Fn18778(m,o)
a=m.M
p=int32(*_i8(a,uint32(d)))
h=Fn18778(m,p)
a=m.M
if e!=h{j=h
goto c
}
i=1
q=int32(*_u8(a,uint32(b)))
if q!=0{b=b+i
d=d+i
goto b
}
j=e
c:if e-j==0{goto d
}
c=l0
f=8873764
e:s=int32(*_i8(a,uint32(c)))
g=Fn18778(m,s)
a=m.M
t=int32(*_i8(a,uint32(f)))
k=Fn18778(m,t)
a=m.M
if g!=k{n=k
goto f
}
l=1
u=int32(*_u8(a,uint32(c)))
if u!=0{c=c+l
f=f+l
goto e
}
n=g
f:if g-n!=0{goto g
}
v= *(*int32)(unsafe.Add(a,_consts[133]))
return v
a:return 1
d:r= *(*int32)(unsafe.Add(a,_consts[134]))
return r
g:return-1
}
func Fn17746(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,e,f,g,b int32
a=0
if l0==a{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if d==0{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if e==0{b=a
goto a
}
f=Fn17795(m,e,d,l1,l2,0)
c=m.M
g=m.ExcPending
if g!=0{goto b
}
b=f
a:return b
b:return 0
}
func Fn17761(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+104)
d= *_i32(a,uint32(l0)+108)
e= *_i32(a,uint32(l0))
b=Fn17754(m,c,d,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
g=Fn17758(m,b,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto c
}
Fn17755(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:return 0
a:return 0
c:return b
}
func Fn17982(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f int32
if l0!=0{goto b
}
c:return 1
b:b= *_i32(a,uint32(l0)+8)
if b&1024==0{goto d
}
e:Fn17980(m,l0,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18832(m,l0,24)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto c
d:c= *_i32(a,uint32(l0)+12)
Fn18622(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+12)=0
goto e
}
a:return 0
}
func Fn18000(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
c:g=Fn17999(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:b= *_i32(a,uint32(l0)+8)
if b&1024==0{goto d
}
e:Fn17980(m,l0,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18832(m,l0,24)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto c
d:c= *_i32(a,uint32(l0)+12)
Fn18622(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+12)=0
goto e
}
a:return 0
}
func Fn18007(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,h,b,d,e,f int32
c=Fn19043(m,l0,1)
a=m.M
g=m.ExcPending
if g!=0{return
}
h= *_i32(a,uint32(l1))
if h== -1{}else{if c==0{}else{b= *_i32(a,uint32(c))
d= *_i32(a,uint32(l1))
if b!=d{e= -1
}else{e=b
}
if d!=0{f=e
}else{f=b
}
*_i32(a,uint32(l1))=f
}
}
return
}
func Fn18050(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,h,i,b,d,e,f int32
c=Fn19043(m,l0,2)
a=m.M
g=m.ExcPending
if g!=0{return
}
h= *_i32(a,uint32(l1))
if h== -1{}else{if c==0{}else{if c==0{b=0
}else{i= *_i32(a,uint32(c))
b=i
}
d= *_i32(a,uint32(l1))
if b!=d{e= -1
}else{e=b
}
if d!=0{f=e
}else{f=b
}
*_i32(a,uint32(l1))=f
}
}
return
}
func Fn18119(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=int32(*_u8(a,uint32(l1)+4))
if b&1!=0{goto a
}
c=b|1
*_u8(a,uint32(l1)+4)=uint8(c)
d= *_i32(a,uint32(l1))
e=Fn19448(m,d,l0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if e<=0{goto a
}
g=int32(*_u8(a,uint32(l1)+4))
h=g&254
*_u8(a,uint32(l1)+4)=uint8(h)
a:return
b:return
}
func Fn18156(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,b int32
if l1!=0{goto a
}
b:if l2!=0{goto c
}
d:g= *_i32(a,uint32(l0)+108)
b=1
*_i32(a,uint32(l0)+108)=g+b
return b
a:c= *_i32(a,uint32(l0)+68)
Fn17305(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+68)=l1
goto b
}
e:return 0
c:e= *_i32(a,uint32(l0)+72)
Fn17305(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
*_i32(a,uint32(l0)+72)=l2
goto d
}
func Fn18229(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,b int32
if l1!=0{goto a
}
b:if l2!=0{goto c
}
d:g= *_i32(a,uint32(l0)+104)
b=1
*_i32(a,uint32(l0)+104)=g+b
return b
a:c= *_i32(a,uint32(l0)+64)
Fn17307(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+64)=l1
goto b
}
e:return 0
c:e= *_i32(a,uint32(l0)+68)
Fn17307(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
*_i32(a,uint32(l0)+68)=l2
goto d
}
func Fn18230(m*base.Module,l0 int32)int32{a:=m.M
var ac,d,a4,i,j,k,a5,ad,a6,l,g,ae,af,ag,n,ah int32
var ai,o,p,aj,ak,q,r,al,s,t,am,u,v,an,ao,ap int32
var aq,ar,as,at,au,a7,w,av,aw,x,ax,y,z,ay,A,B int32
var az,C,D,aA,aB,b,e,E,F,G,a8,aC,a9,H,h,aD int32
var aE,aF,I,aG,aH,J,K,aI,aJ,L,N,aK,O,P,aL,Q int32
var R,aM,aN,aO,aP,aQ,aR,aS,aT,ba,S,aU,aV,T,aW,U int32
var V,aX,W,X,aY,Y,Z,aZ,a0,f,c,a1,a2,a3,aa,ab int32
ac= -1
d= *_i32(a,uint32(l0)+8)
if d==0{ab=ac
goto b
}
a4= *_i32(a,uint32(l0)+12)
if a4==0{ab=ac
goto b
}
i=0
j= *_i32(a,uint32(d)+4)
k=j-1
a5=int32(*_u8(a,uint32(d)+16))
if a5&4!=0{goto f
}
if j==0{goto g
}
a7= *_i32(a,uint32(d))
w= *_i32(a,uint32(a7+k<<2))
av=0
aw=16
x=int32(uint32(w)>>(uint(aw)%32))
if x!=0{goto h
}
ax=av
i:if x!=0{goto j
}
y=w
k:z=int32(uint32(y)>>8)
if z!=0{goto l
}
ay=0
m:if z!=0{goto n
}
A=y
o:B=int32(uint32(A)>>4)
if B!=0{goto p
}
az=0
q:if B!=0{goto r
}
C=A
s:D=int32(uint32(C)>>2)
if D!=0{goto t
}
aA=0
u:if D!=0{goto v
}
aB=C
w:b=k<<5|base.B2i32(w!=av)|ax|ay|az|aA+base.B2i32(1<uint32(aB))
c:e= *_i32(a,uint32(l0)+12)
E=0
F= *_i32(a,uint32(e)+4)
G=F-1
a8=int32(*_u8(a,uint32(e)+16))
if a8&4!=0{goto x
}
if F==0{goto y
}
ba= *_i32(a,uint32(e))
S= *_i32(a,uint32(ba+G<<2))
aU=0
aV=16
T=int32(uint32(S)>>(uint(aV)%32))
if T!=0{goto z
}
aW=aU
A:if T!=0{goto B
}
U=S
C:V=int32(uint32(U)>>8)
if V!=0{goto D
}
aX=0
E:if V!=0{goto F
}
W=U
G:X=int32(uint32(W)>>4)
if X!=0{goto H
}
aY=0
I:if X!=0{goto J
}
Y=W
K:Z=int32(uint32(Y)>>2)
if Z!=0{goto L
}
aZ=0
M:if Z!=0{goto N
}
a0=Y
O:f=G<<5|base.B2i32(S!=aU)|aW|aX|aY|aZ+base.B2i32(1<uint32(a0))
d:if 15359<b{c=256
goto a
}
if 7679<b{c=192
goto a
}
if 3071<b{c=128
goto a
}
if 2047<b{c=112
goto a
}
if b<1024{goto P
}
c=80
a:if f!= -1{goto Q
}
a3=c
R:aa=a3
e:ab=aa
b:return ab
f:ad= *_i32(a,uint32(d)+8)
if 0<ad{goto S
}
at=i
T:if j!=0{goto U
}
au=0
V:b=au
goto c
S:a6= *_i32(a,uint32(d))
l=a6
g=k
ae=i
af=ad
ag=i
W:if g!=0{goto X
}
n= -1
Y:ah=0
ai=16
o= *_i32(a,uint32(l))
p=int32(uint32(o)>>(uint(ai)%32))
if p!=0{goto Z
}
aj=ah
aa:ak=0
if p!=0{goto ab
}
q=o
ac:r=int32(uint32(q)>>8)
if r!=0{goto ad
}
al=ak
ae:if r!=0{goto af
}
s=q
ag:t=int32(uint32(s)>>4)
if t!=0{goto ah
}
am=0
ai:if t!=0{goto aj
}
u=s
ak:v=int32(uint32(u)>>2)
if v!=0{goto al
}
an=0
am:if v!=0{goto an
}
ao=u
ao:if g!=0{goto ap
}
ap=aj|base.B2i32(o!=ak)|al|am|an+base.B2i32(1<uint32(ao))
aq:aq=(n^-1)&32+ae+ap
ar=1
as=af-ar
if as!=0{l=l+4
g=g-ar
ae=aq
af=as
ag=n
goto W
}
at=aq
goto T
X:n=ag
goto Y
Z:aj=ai
goto aa
ab:q=p
goto ac
ad:al=8
goto ae
af:s=r
goto ag
ah:am=4
goto ai
aj:u=t
goto ak
al:an=2
goto am
an:ao=v
goto ao
ap:ap=ah
goto aq
U:au=at
goto V
g:b=0
goto c
h:ax=aw
goto i
j:y=x
goto k
l:ay=8
goto m
n:A=z
goto o
p:az=4
goto q
r:C=B
goto s
t:aA=2
goto u
v:aB=D
goto w
x:aC= *_i32(a,uint32(e)+8)
if 0<aC{goto ar
}
aS=E
as:if F!=0{goto at
}
aT=0
au:f=aT
goto d
ar:a9= *_i32(a,uint32(e))
H=a9
h=G
aD=E
aE=aC
aF=E
av:if h!=0{goto aw
}
I= -1
ax:aG=0
aH=16
J= *_i32(a,uint32(H))
K=int32(uint32(J)>>(uint(aH)%32))
if K!=0{goto ay
}
aI=aG
az:aJ=0
if K!=0{goto aA
}
L=J
aB:N=int32(uint32(L)>>8)
if N!=0{goto aC
}
aK=aJ
aD:if N!=0{goto aE
}
O=L
aF:P=int32(uint32(O)>>4)
if P!=0{goto aG
}
aL=0
aH:if P!=0{goto aI
}
Q=O
aJ:R=int32(uint32(Q)>>2)
if R!=0{goto aK
}
aM=0
aL:if R!=0{goto aM
}
aN=Q
aN:if h!=0{goto aO
}
aO=aI|base.B2i32(J!=aJ)|aK|aL|aM+base.B2i32(1<uint32(aN))
aP:aP=(I^-1)&32+aD+aO
aQ=1
aR=aE-aQ
if aR!=0{H=H+4
h=h-aQ
aD=aP
aE=aR
aF=I
goto av
}
aS=aP
goto as
aw:I=aF
goto ax
ay:aI=aH
goto az
aA:L=K
goto aB
aC:aK=8
goto aD
aE:O=N
goto aF
aG:aL=4
goto aH
aI:Q=P
goto aJ
aK:aM=2
goto aL
aM:aN=R
goto aN
aO:aO=aG
goto aP
at:aT=aS
goto au
y:f=0
goto d
z:aW=aV
goto A
B:U=T
goto C
D:aX=8
goto E
F:W=V
goto G
H:aY=4
goto I
J:Y=X
goto K
L:aZ=2
goto M
N:a0=Z
goto O
P:aa=0
goto e
Q:if f<160{goto aQ
}
a1=int32(uint32(f)>>1)
if uint32(a1)<uint32(c){goto aR
}
a2=c
aS:a3=a2
goto R
aQ:aa=0
goto e
aR:a2=a1
goto aS
}
func Fn18282(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,g,e,h,i,b int32
c= -2
f= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(f)+8)
g= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(g)+8)
if e==0{b=c
goto a
}
if d==0{b=c
goto a
}
h=Fn17771(m,e,d,0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
b=base.B2i32(h==0)
a:return b
b:return 0
}
func Fn18288(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c,g,h,i int32
b= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(b)+16)
if d==0{goto b
}
h=Fn17734(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return h
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9128758,418,8810106)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,16,125,c,c)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
}
func Fn18358(m*base.Module,l0 int32)int32{d:=m.M
var b,e,c,a int32
b=32
e= *(*int32)(unsafe.Add(d,uint32(l0)+8))
c= *(*int32)(unsafe.Add(d,uint32(e)))
switch c-1034{case 0:a=b
goto a
case 1:goto b
default:}
if c==1087{a=b
goto a
}
a=57
a:return a
b:return 56
}
func Fn18359(m*base.Module,l0 int32)int32{d:=m.M
var b,e,c,a int32
b=253
e= *(*int32)(unsafe.Add(d,uint32(l0)+8))
c= *(*int32)(unsafe.Add(d,uint32(e)))
switch c-1034{case 0:a=b
goto a
case 1:goto b
default:}
if c==1087{a=b
goto a
}
a=456
a:return a
b:return 448
}
func Fn18442(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var d,e,f,a,g,h,b,i int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
a= *(*int32)(unsafe.Add(c,uint32(l0)+40))
if a==0{goto b
}
g=m.T0[a].(func(*base.Module,int32,int32)int32)(m,l1,l2)
c=m.M
h=m.ExcPending
if h!=0{goto c
}
b=g
d:i=m.G0
m.G0=i+32
return b
a:base.Wasm_trap_unreachable()
for{}
b:b=1
goto d
c:return 0
}
func Fn18444(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var d,e,f,a,g,h,b,i int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
a= *(*int32)(unsafe.Add(c,uint32(l0)+108))
if a==0{goto b
}
g=m.T0[a].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,l3)
c=m.M
h=m.ExcPending
if h!=0{goto c
}
b=g
d:i=m.G0
m.G0=i+32
return b
a:base.Wasm_trap_unreachable()
for{}
b:b=0
goto d
c:return 0
}
func Fn18463(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+36)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,e,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn18493(m*base.Module,l0 int32)int32{var b,c,d,e,a,f,g,h int32
b=Fn18585(m,l0)
c=m.ExcPending
if c!=0{goto a
}
if b!=408{goto b
}
g=Fn18580(m,l0)
h=m.ExcPending
if h==0{return g
}
a:return 0
b:Fn17928(m)
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9119184,79,8481629)
e=m.ExcPending
if e!=0{goto a
}
a=0
Fn17930(m,6,142,a,a)
f=m.ExcPending
if f!=0{goto a
}
return 0
}
func Fn18581(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
c= *_i32(a,uint32(l0))
if c!=116{goto b
}
g=Fn18580(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9133819,836,8481697)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,6,129,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn18614(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
c= *_i32(a,uint32(l0))
if c!=2{goto b
}
g=Fn18612(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9126013,203,8764946)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,6,151,b,b)
a=m.M
f=m.ExcPending
if f==0{return-1
}
a:return 0
}
func Fn18615(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
c= *_i32(a,uint32(l0))
if c!=4{goto b
}
g=Fn18612(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9126013,212,8764677)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,6,151,b,b)
a=m.M
f=m.ExcPending
if f==0{return-1
}
a:return 0
}
func Fn18749(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(g)+8)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,e,f)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn18840(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,e,b,c,f,d int32
a=0
if l0==a{d=a
goto a
}
e=Fn37997(m,l0)
b=e+1
c=Fn18826(m,b,l1,l2)
f=m.ExcPending
if f!=0{goto b
}
if c==0{d=a
goto a
}
if b!=0{goto c
}
d:d=c
a:return d
b:return 0
c:base.MemoryCopy(m,c,l0,b)
goto d
}
func Fn18843(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,c,d,b int32
a=0
if l0==a{b=a
goto a
}
if 2147483646<uint32(l1){b=a
goto a
}
c=Fn18826(m,l1,l2,l3)
d=m.ExcPending
if d!=0{goto b
}
if c==0{b=a
goto a
}
if l1!=0{goto c
}
d:b=c
a:return b
b:return 0
c:base.MemoryCopy(m,c,l0,l1)
goto d
}
func Fn18876(m*base.Module,l0 int32){a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+20)
if c!=0{goto a
}
b: *_i32(a,uint32(l0)+20)=0
return
a:b=c
c:d= *_i32(a,uint32(b))
Fn18829(m,b,9122434,533)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
if d!=0{b=d
goto c
}
goto b
d:return
}
func Fn18918(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b int32
if l2==0{b=l3
}else{if l3!=0{b=l3
}else{c=Fn37997(m,l2)
a=m.M
b=c
}
}
*_i32(a,uint32(l0)+16)= -1
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=4
*_i32(a,uint32(l0))=l1
return
}
func Fn18953(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,b,e,f,g,h,i,j,k int32
_=j
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+40)
c=d
c:b=Fn18739(m,c,18)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto d
}
f= *_i32(a,uint32(l0)+100)
g= *_i32(a,uint32(b))
if f==g{goto e
}
h= *_i32(a,uint32(l0)+100)
i= *_i32(a,uint32(b)+40)
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,h,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
b:c=0
goto c
a:return
d:return
e:return
}
func Fn18966(m*base.Module,l0 int32)int32{a:=m.M
var e,d,b,f,g,h,i,c int32
e= *_i32(a,uint32(l0)+8)
d=1
b=e+d
*_i32(a,uint32(l0)+8)=b
f=int32(*_u8(a,uint32(l0)+104))
if f&d==0{c=b
goto a
}
g=Fn18952(m,l0,0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g!=0{c=b
goto a
}
Fn18963(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
c=0
a:return c
b:return 0
}
func Fn19011(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,e,f,c,g,d int32
b=Fn18739(m,l0,12)
a=m.M
e=m.ExcPending
if e!=0{return
}
if l1!=0{if b!=0{f= *_i32(a,uint32(b))
c=f
}else{c=0
}
*_i32(a,uint32(l1))=c
}else{}
if l2!=0{if b!=0{g= *_i32(a,uint32(b)+4)
d=g
}else{d=0
}
*_i32(a,uint32(l2))=d
}else{}
return
}
func Fn19032(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
if e==0{goto b
}
c:g=m.G0
m.G0=g+32
return 1
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[l1].(func(*base.Module))(m)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0))=1
goto c
}
return 0
}
func Fn19036(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
if uint32(b)<=255{*_i32(a,uint32(l0))=257
c=b<<3
d=0
*_i32(a,uint32(c)+uint32(_consts[135]))=d
*_u8(a,uint32(c)+uint32(_consts[136]))=uint8(d)
}else{}
return
}
func Fn19054(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f int32
b= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(b)+8)
c=d-1
*_i32(a,uint32(b)+8)=c
if c==0{goto a
}
b:Fn18829(m,l0,9122570,226)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
return
a:Fn17014(m,b)
a=m.M
e=m.ExcPending
if e==0{goto b
}
c:return
}
func Fn19073(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,h,p,q,c,d,e,i,j,k,f,l,g,n int32
b= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(l1)+12)
h=b-o
if h!=0{goto b
}
if b==0{goto c
}
p= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(l1)+16)
c=0
if b==c{g=c
goto a
}
d=p
e=q
i=b
d:j=int32(*_u8(a,uint32(d)))
k=int32(*_u8(a,uint32(e)))
if j==k{goto e
}
g=j-k
a:n=g
f:return n
b:n=h
goto f
c:return 0
e:f=1
l=i-f
if l!=0{d=d+f
e=e+f
i=l
goto d
}
g=c
goto a
}
func Fn19078(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,g,e,h,i,f int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+4)
if d!=0{goto b
}
a:h= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(c)+8)
f=h-i
c:return f
b:g= *_i32(a,uint32(b)+4)
e=g-d
if e!=0{f=e
goto c
}
goto a
goto a
}
func Fn19107(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b int32
if l3==0{return
}
if l1!=0{b= *_i32(a,uint32(l3))
*_i32(a,uint32(l1))=b
}else{}
if l0!=0{*_i32(a,uint32(l0))=l3+8
}else{}
if l2!=0{*_i32(a,uint32(l2))=l3+40
}else{}
return
}
func Fn19143(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
c= *_i32(a,uint32(b)+28)
Fn18829(m,c,9125285,35)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
e= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(e)+28)=0
a:Fn17094(m,l0,24338312)
a=m.M
f=m.ExcPending
if f==0{return
}
b:return
}
func Fn19202(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,k,l,c int32
b=0
d= *_i32(a,uint32(l0)+20)
if d==b{c=b
goto a
}
e= *_i32(a,uint32(l0)+16)
f=Fn19065(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if f!=22{goto d
}
c:k= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(k)+8)
c=l
a:return c
b:return 0
d:h= *_i32(a,uint32(l0)+16)
i=Fn19065(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=24{c=b
goto a
}
goto c
goto c
}
func Fn19289(m*base.Module,l0 int32,l1 int32)int32{var c,e,f,g,a,b,h,i,d int32
c=Fn18739(m,0,5)
e=m.ExcPending
if e!=0{goto a
}
if c!=0{goto b
}
a=0
c:if a!=0{goto d
}
d=0
e:return d
a:return 0
b:f=Fn19283(m,0,c)
g=m.ExcPending
if g!=0{goto a
}
a=f
goto c
d:b=0
h=Fn19266(m,a,l0,l1,b,b,b)
i=m.ExcPending
if i!=0{goto a
}
d=h
goto e
}
func Fn19362(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l3)+12)
f= *_i32(a,uint32(e)+4)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn19363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l3)+12)
f= *_i32(a,uint32(e)+12)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn19364(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l3)+12)
f= *_i32(a,uint32(e)+16)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn19365(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l3)+12)
f= *_i32(a,uint32(e)+8)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn19386(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var b,c,d,f,g,a int32
b= -1
if l0==0{a=b
goto a
}
c= *(*int32)(unsafe.Add(e,uint32(l0)+60))
if base.B2i32(c!=912)&base.B2i32(c!=6)!=0{a=b
goto a
}
d= -1
f=Fn18636(m,l0,d,d,4097,l1,0)
e=m.M
g=m.ExcPending
if g!=0{goto b
}
a=f
a:return a
b:return 0
}
func Fn19387(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var b,c,d,f,g,a int32
b= -1
if l0==0{a=b
goto a
}
c= *(*int32)(unsafe.Add(e,uint32(l0)+60))
if base.B2i32(c!=912)&base.B2i32(c!=6)!=0{a=b
goto a
}
d= -1
f=Fn18636(m,l0,d,d,4102,0,l1)
e=m.M
g=m.ExcPending
if g!=0{goto b
}
a=f
a:return a
b:return 0
}
func Fn19389(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,c,e,f,a int32
b= -1
if l0==0{a=b
goto a
}
c= *(*int32)(unsafe.Add(d,uint32(l0)+60))
if base.B2i32(c!=912)&base.B2i32(c!=6)!=0{a=b
goto a
}
e=Fn18636(m,l0,-1,51184,4101,0,l1)
d=m.M
f=m.ExcPending
if f!=0{goto b
}
a=e
a:return a
b:return 0
}
func Fn19390(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,c,e,f,a int32
b= -1
if l0==0{a=b
goto a
}
c= *(*int32)(unsafe.Add(d,uint32(l0)+60))
if base.B2i32(c!=912)&base.B2i32(c!=6)!=0{a=b
goto a
}
e=Fn18636(m,l0,-1,51184,4104,0,l1)
d=m.M
f=m.ExcPending
if f!=0{goto b
}
a=e
a:return a
b:return 0
}
func Fn19391(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,c,e,f,a int32
b= -1
if l0==0{a=b
goto a
}
c= *(*int32)(unsafe.Add(d,uint32(l0)+60))
if base.B2i32(c!=912)&base.B2i32(c!=6)!=0{a=b
goto a
}
e=Fn18636(m,l0,-1,49648,4098,l1,0)
d=m.M
f=m.ExcPending
if f!=0{goto b
}
a=e
a:return a
b:return 0
}
func Fn19411(m*base.Module,l0 int32)int32{a:=m.M
var b int32
var c,d int64
if l0==0{return 0
}
b= *(*int32)(unsafe.Add(a,_consts[137]))
*_i32(a,uint32(l0)+16)=b
c= *(*int64)(unsafe.Add(a,_consts[138]))
*_i64(a,uint32(l0)+8)=c
d= *(*int64)(unsafe.Add(a,_consts[139]))
*_i64(a,uint32(l0))=d
return 1
}
func Fn19429(m*base.Module,l0 int32)int32{var a int32
switch l0-672{case 0:return 52
case 1:return 54
case 2:return 53
default:if l0!=64{a= -1
}else{a=51
}
return a
}
}
func Fn19494(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0!=0{goto b
}
c:return
b:Fn18789(m,14,l0,l0+36)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0))
Fn18829(m,c,9133983,637)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0))=0
Fn18829(m,l0,9133983,639)
a=m.M
e=m.ExcPending
if e==0{goto c
}
a:return
}
func Fn19501(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(b)+4)
if c!=0{goto b
}
c:Fn19451(m,c,11953)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(b))
Fn17401(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(b)+8)
Fn19031(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn18829(m,b,9124096,163)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
b: *_i32(a,uint32(c)+24)=11952
goto c
a:return
}
func Fn19502(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f int32
c= *_i32(a,uint32(l0))
Fn18829(m,c,9124096,151)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b!=0{goto b
}
c:Fn19451(m,b,11955)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9124096,153)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
b: *_i32(a,uint32(b)+24)=11954
goto c
}
func Fn19515(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
Fn18829(m,b,9131357,118)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+8)
Fn18829(m,d,9131357,119)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9131357,120)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
}
func Fn19527(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b int32
if l0!=0{b=0
*_i32(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+20)=0
*_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=l4
}else{}
return
}
func Fn19632(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,c,g,d int32
b= *_i32(a,uint32(l0))
if l1!=0{if b!=0{e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,e,f,b)
}else{}
c= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=c+g
d=c
}else{d=b
}
return d
}
func Fn19719(m*base.Module,l0 int32)int32{c:=m.M
var f,d,e,a,h,i,j,b,g int32
f=0
if f<=l0{goto b
}
g=f
c:return g
b:if uint32(l0)<=9{goto d
}
d= *(*int32)(unsafe.Add(c,_consts[140]))
e=l0-10
a=0
if d==a{b=a
goto a
}
if e<0{b=a
goto a
}
h= *(*int32)(unsafe.Add(c,uint32(d)))
if h<=e{b=a
goto a
}
i= *(*int32)(unsafe.Add(c,uint32(d)+4))
j= *(*int32)(unsafe.Add(c,uint32(i+e<<2)))
b=j
a:g=b
goto c
d:return l0*28+27911664
}
func Fn19804(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d,e int32
if l2==0{goto b
}
a=Fn18851(m,l1,l2)
b=m.ExcPending
if b!=0{goto a
}
if a==0{goto c
}
c=Fn17213(m,l0,a)
d=m.ExcPending
if d!=0{goto a
}
Fn18829(m,a,9127126,1470)
e=m.ExcPending
if e!=0{goto a
}
return base.B2i32(0<c)
b:return 1
a:return 0
c:return 0
}
func Fn19816(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,e,h,d,b,i,j,k,c int32
if l0==0{goto c
}
d= *_i32(a,uint32(l0)+4)
b=0
if d==b{c=b
goto a
}
if l1<0{c=b
goto a
}
i= *_i32(a,uint32(d))
if i<=l1{c=b
goto a
}
j= *_i32(a,uint32(d)+4)
k= *_i32(a,uint32(j+l1<<2))
c=k
a:return c
c:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
Fn17929(m,9120913,442,8916533)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
e=0
Fn17930(m,11,786690,e,e)
a=m.M
h=m.ExcPending
if h==0{return 0
}
b:return 0
}
func Fn19877(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,g,f,a,h,i,j,b,e int32
d=0
if l0==d{return 0
}
if l0==0{f= -1
}else{g= *(*int32)(unsafe.Add(c,uint32(l0)))
f=g
}
if l1<0{e=d
}else{if f<=l1{e=d
}else{a=0
if l0==a{b=a
}else{if l1<0{b=a
}else{h= *(*int32)(unsafe.Add(c,uint32(l0)))
if h<=l1{b=a
}else{i= *(*int32)(unsafe.Add(c,uint32(l0)+4))
j= *(*int32)(unsafe.Add(c,uint32(i+l1<<2)))
b=j
}
}
}
e=b
}
}
return e
}
func Fn19882(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,e,a int32
c=Fn19714(m,l1,-1,0)
b=m.M
d=m.ExcPending
if d!=0{goto c
}
if c!=1{a=3
goto a
}
if l2&4==0{goto d
}
b:a=3
a:return a
c:return 0
d:e=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+133)))
if e&32!=0{a=1
goto a
}
goto b
goto b
}
func Fn19946(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,i,h,e,b,j,k,l,c,f int32
d=0
if l0==d{return 0
}
g= *_i32(a,uint32(l0))
if g==0{h= -1
}else{i= *_i32(a,uint32(g))
h=i
}
if l1<0{f=d
}else{if h<=l1{f=d
}else{e= *_i32(a,uint32(l0))
b=0
if e==b{c=b
}else{if l1<0{c=b
}else{j= *_i32(a,uint32(e))
if j<=l1{c=b
}else{k= *_i32(a,uint32(e)+4)
l= *_i32(a,uint32(k+l1<<2))
c=l
}
}
}
f=c
}
}
return f
}
func Fn19985(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g int32
b=Fn17089(m,l0,0,24362904)
a=m.M
c=m.ExcPending
if c!=0{return
}
if b<=0{}else{if l1!=0{d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l1))=e
}else{}
if l2==0{}else{f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(f))
*_i32(a,uint32(l2))=g
}
}
return
}
func Fn20006(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,d,e,f,g,b,h int32
c= *_i32(a,uint32(l0))
d=Fn17141(m,c,l1,l2,l3)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{goto c
}
if l4!=0{goto d
}
b:return 1
a:return 0
c:return 0
d:f= *_i32(a,uint32(l0)+4)
Fn17053(m,f,l4,l5)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=0|h&-16|8
goto b
goto b
}
func Fn20033(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,f,g,d int32
b=0
e= *_i32(a,uint32(l0)+200)
if e==b{d=b
}else{c= *_i32(a,uint32(e)+8)
if c==0{d=b
}else{if l1!=0{f= *_i32(a,uint32(c))
*_i32(a,uint32(l1))=f
}else{}
g= *_i32(a,uint32(c)+8)
d=g
}
}
return d
}
func Fn20034(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,f,g,d int32
b=0
e= *_i32(a,uint32(l0)+200)
if e==b{d=b
}else{c= *_i32(a,uint32(e)+12)
if c==0{d=b
}else{if l1!=0{f= *_i32(a,uint32(c))
*_i32(a,uint32(l1))=f
}else{}
g= *_i32(a,uint32(c)+8)
d=g
}
}
return d
}
func Fn20065(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,c,g int32
b= *_i32(a,uint32(l1)+4)
if b!=0{d= *_i32(a,uint32(b)+20)
if d==0{e= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=e+1
}else{}
f= *_i32(a,uint32(l1)+4)
c=f
}else{c=0
}
*_i32(a,uint32(l0)+4)=c
g= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=g
return 1
}
func Fn20068(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,c,g int32
b= *_i32(a,uint32(l1)+4)
if b!=0{d= *_i32(a,uint32(b)+16)
if d==0{e= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=e+1
}else{}
f= *_i32(a,uint32(l1)+4)
c=f
}else{c=0
}
*_i32(a,uint32(l0)+4)=c
g= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=g
return 1
}
func Fn20074(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,c,d int32
if l0!=0{goto a
}
c=0
*_i32(a,uint32(l2))=c
d=c
b: *_i32(a,uint32(l3))=d
return 1
a:b=Fn18843(m,l0,l1,9127774,238)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
*_i32(a,uint32(l2))=b
if b!=0{d=l1
goto b
}
return 0
c:return 0
}
func Fn20082(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b= *_i32(a,uint32(l0)+4)
Fn19369(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
Fn17981(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+20)
Fn17981(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+24)
Fn18829(m,h,9133150,336)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,l0,9133150,338)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
}
func Fn20090(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=0
if l0==b{c=b
goto a
}
if l1==0{c=b
goto a
}
d= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=d+1
if base.B2i32(0<d)==0{c=b
goto a
}
e= *_i32(a,uint32(l0)+4)
Fn17726(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*_i32(a,uint32(l0)+4)=l1
g=Fn20091(m,l0,l2)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
c=g
a:return c
b:return 0
}
func Fn20099(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,384,9123506,52)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24404636
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=16
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20103(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,384,9123506,54)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24404636
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
*(*int32)(unsafe.Add(b,uint32(a)+68))=16
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
f=e|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(f)
if l0!=0{g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=g
}else{}
c=a
}else{c=0
}
return c
}
func Fn20105(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,384,9123506,56)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24404636
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
c=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20107(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,384,9123506,58)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24404624
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
d=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=d
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&d|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20109(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,384,9123506,60)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24404624
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20111(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,384,9123506,62)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24404624
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20113(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,384,9123506,64)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24404648
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20115(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,384,9123506,66)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24404648
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20117(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,384,9123506,68)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24404648
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20119(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,384,9123506,70)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24403544
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20121(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,384,9123506,72)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24403544
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20123(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,384,9123506,74)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24403544
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20125(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,384,9123506,76)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24403556
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20126(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,384,9123506,78)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24403556
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20127(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,384,9123506,80)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24403556
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20128(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,384,9123506,82)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24403568
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20129(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,384,9123506,84)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24403568
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20130(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,384,9123506,86)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24403568
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20131(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,384,9123506,88)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24404660
*(*int32)(unsafe.Add(b,uint32(a)+56))=5
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20133(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,384,9123506,90)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24404660
*(*int32)(unsafe.Add(b,uint32(a)+56))=5
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20135(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,384,9123506,92)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24404660
*(*int32)(unsafe.Add(b,uint32(a)+56))=5
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20166(m*base.Module,l0 int32)int32{d:=m.M
var b,a,e,f,c int32
b=0
if l0==b{c=b
goto a
}
a=Fn18843(m,l0,904,9126598,46)
d=m.M
e=m.ExcPending
if e!=0{goto b
}
if a==0{c=b
goto a
}
f= *(*int32)(unsafe.Add(d,uint32(a)+584))
if f!=0{goto c
}
d:c=a
a:return c
b:return 0
c: *(*int32)(unsafe.Add(d,uint32(a)+584))=a+648
goto d
}
func Fn20298(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d int32
a=Fn18827(m,648,9122595,130)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24407596
*(*int32)(unsafe.Add(b,uint32(a)+56))=65537
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=64
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
d=a
}else{d=0
}
return d
}
func Fn20309(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,e int32
a=Fn18827(m,648,9122595,130)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24407596
*(*int32)(unsafe.Add(b,uint32(a)+56))=65537
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
e=a
}else{e=0
}
return e
}
func Fn20313(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134475,44)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415644
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=16
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20316(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,408,9134475,46)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415644
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
*(*int32)(unsafe.Add(b,uint32(a)+68))=16
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
f=e|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(f)
if l0!=0{g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=g
}else{}
c=a
}else{c=0
}
return c
}
func Fn20317(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134475,48)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415644
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
c=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20318(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134475,50)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415632
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
d=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=d
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&d|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20319(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134475,52)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415632
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20320(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134475,54)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415632
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20321(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134475,56)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415656
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20322(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134475,58)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415656
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20323(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134475,60)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415656
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20324(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134475,62)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415668
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20325(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134475,64)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415668
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20326(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134475,66)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415668
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20327(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134475,68)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415680
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20328(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134475,70)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415680
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20329(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134475,72)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415680
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20330(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134475,74)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415692
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20331(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134475,76)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415692
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20332(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134475,78)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415692
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20333(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134475,80)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415704
*(*int32)(unsafe.Add(b,uint32(a)+56))=5
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20334(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134475,82)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415704
*(*int32)(unsafe.Add(b,uint32(a)+56))=5
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20335(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134475,84)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24415704
*(*int32)(unsafe.Add(b,uint32(a)+56))=5
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20338(m*base.Module,l0 int32)int32{d:=m.M
var b,a,e,f,c int32
b=0
if l0==b{c=b
goto a
}
a=Fn18843(m,l0,392,9126909,39)
d=m.M
e=m.ExcPending
if e!=0{goto b
}
if a==0{c=b
goto a
}
f= *(*int32)(unsafe.Add(d,uint32(a)+100))
if f!=0{goto c
}
d:c=a
a:return c
b:return 0
c: *(*int32)(unsafe.Add(d,uint32(a)+100))=a+112
goto d
}
func Fn20346(m*base.Module,l0 int32)int32{d:=m.M
var b,a,e,f,c int32
b=0
if l0==b{c=b
goto a
}
a=Fn18843(m,l0,928,9126702,38)
d=m.M
e=m.ExcPending
if e!=0{goto b
}
if a==0{c=b
goto a
}
f= *(*int32)(unsafe.Add(d,uint32(a)+584))
if f!=0{goto c
}
d:c=a
a:return c
b:return 0
c: *(*int32)(unsafe.Add(d,uint32(a)+584))=a+648
goto d
}
func Fn20352(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134523,50)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423484
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=16
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20355(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,408,9134523,52)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423484
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
*(*int32)(unsafe.Add(b,uint32(a)+68))=16
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
f=e|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(f)
if l0!=0{g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=g
}else{}
c=a
}else{c=0
}
return c
}
func Fn20356(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134523,54)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423484
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
c=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20357(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134523,56)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423472
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
d=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=d
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&d|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20358(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134523,58)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423472
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20359(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134523,60)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423472
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20360(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134523,62)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423496
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20361(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134523,64)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423496
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20362(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134523,66)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423496
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20363(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134523,68)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423508
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20364(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134523,70)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423508
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20365(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134523,72)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423508
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20366(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134523,74)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423520
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20367(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134523,76)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423520
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20368(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134523,78)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423520
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20369(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134523,80)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423532
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20370(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134523,82)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423532
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20371(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134523,84)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423532
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20372(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134523,86)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423544
*(*int32)(unsafe.Add(b,uint32(a)+56))=5
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20373(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,408,9134523,88)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423544
*(*int32)(unsafe.Add(b,uint32(a)+56))=5
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20374(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,408,9134523,90)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423544
*(*int32)(unsafe.Add(b,uint32(a)+56))=5
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20388(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,e int32
a=Fn18827(m,248,9135708,61)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24423836
*(*int32)(unsafe.Add(b,uint32(a)+56))=0
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
e=a
}else{e=0
}
return e
}
func Fn20434(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,256,9134957,44)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24430220
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
c=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20437(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,256,9134957,46)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24430208
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn20438(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,256,9134957,48)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24430256
*(*int32)(unsafe.Add(b,uint32(a)+56))=5
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20439(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,256,9134957,50)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24430232
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20440(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,256,9134957,52)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24430244
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn20443(m*base.Module,l0 int32)int32{d:=m.M
var b,a,e,f,c int32
b=0
if l0==b{c=b
goto a
}
a=Fn18843(m,l0,240,9126961,39)
d=m.M
e=m.ExcPending
if e!=0{goto b
}
if a==0{c=b
goto a
}
f= *(*int32)(unsafe.Add(d,uint32(a)+100))
if f!=0{goto c
}
d:c=a
a:return c
b:return 0
c: *(*int32)(unsafe.Add(d,uint32(a)+100))=a+112
goto d
}
func Fn20450(m*base.Module,l0 int32)int32{d:=m.M
var b,a,e,f,c int32
b=0
if l0==b{c=b
goto a
}
a=Fn18843(m,l0,776,9126754,40)
d=m.M
e=m.ExcPending
if e!=0{goto b
}
if a==0{c=b
goto a
}
f= *(*int32)(unsafe.Add(d,uint32(a)+584))
if f!=0{goto c
}
d:c=a
a:return c
b:return 0
c: *(*int32)(unsafe.Add(d,uint32(a)+584))=a+648
goto d
}
func Fn20451(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,v,j,k,e,w,x,y,g,h,l,z,G,H,n,L int32
var o,c,b,N,f,O,d,P,Q,A,p,q,i,I,R,r int32
var S,T,U,V,B,s,W,t,X,Y,Z,aa,C,D,ab,u int32
var ac,ad,ae,af,E,J,K,ag,ah,ai int32
F=l0+648
v= *_i32(a,uint32(l1)+12)
j=16
k= -16711936
e=8
w= *_i32(a,uint32(l1)+8)
x= *_i32(a,uint32(l1)+4)
y= *_i32(a,uint32(l1))
g=0
h=int32(uint32((v^base.I32_rotr(v,j))&k)>>(uint(e)%32))^base.I32_rotr(v,e)^ -1301273892
l=int32(uint32((w^base.I32_rotr(w,j))&k)>>(uint(e)%32))^base.I32_rotr(w,e)^1736282519
z=int32(uint32((x^base.I32_rotr(x,j))&k)>>(uint(e)%32))^base.I32_rotr(x,e)^1453994832
G=int32(uint32((y^base.I32_rotr(y,j))&k)>>(uint(e)%32))^base.I32_rotr(y,e)^ -1548633402
H= -4
for{n=g+F
L= *_i32(a,uint32(g)+uint32(_consts[141]))
o=h^L^l^z
c=16
b=255
N=int32(*_u8(a,uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[142])))
f=24
O=int32(*_u8(a,uint32(int32(uint32(o)>>(uint(f)%32)))+uint32(_consts[142])))
d=8
P=int32(*_u8(a,uint32(int32(uint32(o)>>(uint(d)%32))&b)+uint32(_consts[142])))
Q=int32(*_u8(a,uint32(o&b)+uint32(_consts[142])))
A=N<<(uint(c)%32)|O<<(uint(f)%32)|P<<(uint(d)%32)|Q
p=13
q=23
i=G^base.I32_rotl(A,p)^base.I32_rotl(A,q)^A
*_i32(a,uint32(n))=i
I=4
R= *_i32(a,uint32(g)+uint32(_consts[143]))
r=h^R^l^i
S=int32(*_u8(a,uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[142])))
T=int32(*_u8(a,uint32(int32(uint32(r)>>(uint(f)%32)))+uint32(_consts[142])))
U=int32(*_u8(a,uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[142])))
V=int32(*_u8(a,uint32(r&b)+uint32(_consts[142])))
B=S<<(uint(c)%32)|T<<(uint(f)%32)|U<<(uint(d)%32)|V
s=base.I32_rotl(B,p)^base.I32_rotl(B,q)^z^B
*_i32(a,uint32(n+I))=s
W= *_i32(a,uint32(g)+uint32(_consts[144]))
t=h^W^i^s
X=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[142])))
Y=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(f)%32)))+uint32(_consts[142])))
Z=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[142])))
aa=int32(*_u8(a,uint32(t&b)+uint32(_consts[142])))
C=X<<(uint(c)%32)|Y<<(uint(f)%32)|Z<<(uint(d)%32)|aa
D=base.I32_rotl(C,p)^base.I32_rotl(C,q)^l^C
*_i32(a,uint32(n+d))=D
ab= *_i32(a,uint32(g)+uint32(_consts[145]))
u=i^ab^s^D
ac=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[142])))
ad=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(f)%32)))+uint32(_consts[142])))
ae=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[142])))
af=int32(*_u8(a,uint32(u&b)+uint32(_consts[142])))
E=ac<<(uint(c)%32)|ad<<(uint(f)%32)|ae<<(uint(d)%32)|af
J=base.I32_rotl(E,p)^base.I32_rotl(E,q)^h^E
*_i32(a,uint32(n+12))=J
K=H+I
if uint32(K)<28{g=g+c
h=J
l=D
z=s
G=i
H=K
continue
}
break
break
}
Fn20175(m,l0+208,F,12783)
a=m.M
ag=m.ExcPending
if ag!=0{return 0
}
*_i32(a,uint32(l0)+640)=0
ah=int32(*_u8(a,uint32(l0)+52))
ai=ah|4
*_u8(a,uint32(l0)+52)=uint8(ai)
return 1
}
func Fn20510(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var O,P,Q,R,o,S,p,h,T,U,V,i,q,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,r,ai,j,s,t,u,aj int32
var ak,v,f,al,aY,aZ,a0,w,am,an,d,a1,x,y,ao,b int32
var z,a2,a3,a4,ap,aq,ar,a5,as,at,A,au,av,aw,B,ax int32
var C,k,ay,az,aA,l,D,aB,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,E,aM,n,F,G,H,aN,aO,I,g,aP,a6,a7,a8 int32
var J,aQ,aR,e,a9,K,L,aS,c,N,ba,bb,bc,aT,aU,aV int32
var bd,aW,aX int32
O=0
*_i32(a,uint32(l0)+512)=O
P=l0+128
Q= *_i32(a,uint32(l1))
R= *_i32(a,uint32(l1)+4)
o=4
S=(Q^int32(uint32(R)>>(uint(o)%32)))&252645135
p=S<<(uint(o)%32)^R
h=18
T= -859045888
U=(p<<(uint(h)%32)^p)&T
V=int32(uint32(U)>>(uint(h)%32))|U^p
i=1
q=Q^S
W=(q<<(uint(h)%32)^q)&T
X=int32(uint32(W)>>(uint(h)%32))|W^q
Y=1431655765
Z=(int32(uint32(V)>>(uint(i)%32))^X)&Y
aa=Z^X
ab=8
ac=Z<<(uint(i)%32)^V
ad=(int32(uint32(aa)>>(uint(ab)%32))^ac)&16711935
ae=ad^ac
af=ad<<(uint(ab)%32)^aa
ag=(int32(uint32(ae)>>(uint(i)%32))^af)&Y
ah=ag^af
r=ag<<(uint(i)%32)^ae
ai=16
j=P
s=int32(uint32(ah)>>(uint(o)%32))&251658240|r&65280|r<<(uint(ai)%32)&16711680|int32(uint32(r)>>(uint(ai)%32))&255
t=ah
u=O
for{aj=1
ak=aj<<(uint(u)%32)&33027
if ak!=0{v=aj
}else{v=2
}
f=int32(uint32(s)>>(uint(v)%32))
al=2
aY= *_i32(a,uint32((int32(uint32(f)>>7)&3|int32(uint32(f)>>8)&60)<<(uint(al)%32))+uint32(_consts[146]))
aZ= *_i32(a,uint32(f&63<<(uint(al)%32))+uint32(_consts[147]))
a0= *_i32(a,uint32(int32(uint32(f)>>13)&252)+uint32(_consts[148]))
if ak!=0{w=27
}else{w=26
}
am=int32(int64(f)|int64(s<<(uint(w)%32)))
an=48
d=2
a1= *_i32(a,uint32((int32(uint32(f)>>21)&15|int32(uint32(am)>>22)&an)<<(uint(d)%32))+uint32(_consts[149]))
x=aY|aZ|a0|a1
y=16
ao=268435455
b=int32(uint32(t&ao)>>(uint(v)%32))
z=6
a2= *_i32(a,uint32((int32(uint32(b)>>(uint(z)%32))&3|int32(uint32(b)>>7)&60)<<(uint(d)%32))+uint32(_consts[150]))
a3= *_i32(a,uint32(b&63<<(uint(d)%32))+uint32(_consts[151]))
a4= *_i32(a,uint32((int32(uint32(b)>>13)&15|int32(uint32(b)>>14)&an)<<(uint(d)%32))+uint32(_consts[152]))
ap=int32(int64(b)|int64(t<<(uint(w)%32)))
aq=20
ar=1
a5= *_i32(a,uint32(int32(uint32(ap)>>(uint(aq)%32))&224|(int32(uint32(b)>>(uint(aq)%32))&ar|int32(uint32(b)>>21)&z)<<(uint(d)%32))+uint32(_consts[153]))
as=a2|a3|a4|a5
*_i32(a,uint32(j))=base.I32_rotl(x<<(uint(y)%32),d)|as&65535<<(uint(d)%32)
*_i32(a,uint32(j+4))=(x&67043328|int32(uint32(as)>>(uint(y)%32)))<<(uint(z)%32)|int32(uint32(x)>>26)
at=u+ar
if at!=y{j=j+8
s=am&ao
t=ap
u=at
continue
}
break
break
}
A=8
au=l1+A
av= *_i32(a,uint32(au))
aw= *_i32(a,uint32(au)+4)
B=4
ax=(av^int32(uint32(aw)>>(uint(B)%32)))&252645135
C=ax<<(uint(B)%32)^aw
k=18
ay= -859045888
az=(C<<(uint(k)%32)^C)&ay
aA=int32(uint32(az)>>(uint(k)%32))|az^C
l=1
D=av^ax
aB=(D<<(uint(k)%32)^D)&ay
aC=int32(uint32(aB)>>(uint(k)%32))|aB^D
aD=1431655765
aE=(int32(uint32(aA)>>(uint(l)%32))^aC)&aD
aF=aE^aC
aG=aE<<(uint(l)%32)^aA
aH=(int32(uint32(aF)>>(uint(A)%32))^aG)&16711935
aI=aH^aG
aJ=aH<<(uint(A)%32)^aF
aK=(int32(uint32(aI)>>(uint(l)%32))^aJ)&aD
aL=aK^aJ
E=aK<<(uint(l)%32)^aI
aM=16
n=l0+256
F=int32(uint32(aL)>>(uint(B)%32))&251658240|E&65280|E<<(uint(aM)%32)&16711680|int32(uint32(E)>>(uint(aM)%32))&255
G=aL
H=0
for{aN=1
aO=aN<<(uint(H)%32)&33027
if aO!=0{I=aN
}else{I=2
}
g=int32(uint32(F)>>(uint(I)%32))
aP=2
a6= *_i32(a,uint32((int32(uint32(g)>>7)&3|int32(uint32(g)>>8)&60)<<(uint(aP)%32))+uint32(_consts[146]))
a7= *_i32(a,uint32(g&63<<(uint(aP)%32))+uint32(_consts[147]))
a8= *_i32(a,uint32(int32(uint32(g)>>13)&252)+uint32(_consts[148]))
if aO!=0{J=27
}else{J=26
}
aQ=int32(int64(g)|int64(F<<(uint(J)%32)))
aR=48
e=2
a9= *_i32(a,uint32((int32(uint32(g)>>21)&15|int32(uint32(aQ)>>22)&aR)<<(uint(e)%32))+uint32(_consts[149]))
K=a6|a7|a8|a9
L=16
aS=268435455
c=int32(uint32(G&aS)>>(uint(I)%32))
N=6
ba= *_i32(a,uint32((int32(uint32(c)>>(uint(N)%32))&3|int32(uint32(c)>>7)&60)<<(uint(e)%32))+uint32(_consts[150]))
bb= *_i32(a,uint32(c&63<<(uint(e)%32))+uint32(_consts[151]))
bc= *_i32(a,uint32((int32(uint32(c)>>13)&15|int32(uint32(c)>>14)&aR)<<(uint(e)%32))+uint32(_consts[152]))
aT=int32(int64(c)|int64(G<<(uint(J)%32)))
aU=20
aV=1
bd= *_i32(a,uint32(int32(uint32(aT)>>(uint(aU)%32))&224|(int32(uint32(c)>>(uint(aU)%32))&aV|int32(uint32(c)>>21)&N)<<(uint(e)%32))+uint32(_consts[153]))
aW=ba|bb|bc|bd
*_i32(a,uint32(n))=base.I32_rotl(K<<(uint(L)%32),e)|aW&65535<<(uint(e)%32)
*_i32(a,uint32(n+4))=(K&67043328|int32(uint32(aW)>>(uint(L)%32)))<<(uint(N)%32)|int32(uint32(K)>>26)
aX=H+aV
if aX!=L{n=n+8
F=aQ&aS
G=aT
H=aX
continue
}
break
break
}
base.MemoryCopy(m,l0+384,P,int32(128))
return 1
}
func Fn20511(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ah,ai,aj,u,ak,v,k,al,am,an,l,w,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,az,x,aA,n,y,z,A,aB,aC int32
var B,h,aD,bK,bL,bM,C,aE,aF,e,bN,D,E,aG,b,F int32
var bO,bP,bQ,aH,aI,aJ,bR,aK,aL,G,aM,aN,aO,H,aP,I int32
var o,aQ,aR,aS,p,J,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2 int32
var a3,K,a4,q,L,N,O,a5,a6,P,i,a7,bS,bT,bU,Q int32
var a8,a9,f,bV,R,S,ba,c,T,bW,bX,bY,bb,bc,bd,bZ int32
var be,bf,U,bg,bh,bi,V,bj,W,r,bk,bl,bm,s,X,bn int32
var bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,Y,t,Z,aa,ab int32
var bz,bA,ac,j,bB,b0,b1,b2,ad,bC,bD,g,b3,ae,af,bE int32
var d,ag,b4,b5,b6,bF,bG,bH,b7,bI,bJ int32
ah=0
*_i32(a,uint32(l0)+512)=ah
ai= *_i32(a,uint32(l1))
aj= *_i32(a,uint32(l1)+4)
u=4
ak=(ai^int32(uint32(aj)>>(uint(u)%32)))&252645135
v=ak<<(uint(u)%32)^aj
k=18
al= -859045888
am=(v<<(uint(k)%32)^v)&al
an=int32(uint32(am)>>(uint(k)%32))|am^v
l=1
w=ai^ak
ao=(w<<(uint(k)%32)^w)&al
ap=int32(uint32(ao)>>(uint(k)%32))|ao^w
aq=1431655765
ar=(int32(uint32(an)>>(uint(l)%32))^ap)&aq
as=ar^ap
at=8
au=ar<<(uint(l)%32)^an
av=(int32(uint32(as)>>(uint(at)%32))^au)&16711935
aw=av^au
ax=av<<(uint(at)%32)^as
ay=(int32(uint32(aw)>>(uint(l)%32))^ax)&aq
az=ay^ax
x=ay<<(uint(l)%32)^aw
aA=16
n=l0+128
y=int32(uint32(az)>>(uint(u)%32))&251658240|x&65280|x<<(uint(aA)%32)&16711680|int32(uint32(x)>>(uint(aA)%32))&255
z=az
A=ah
for{aB=1
aC=aB<<(uint(A)%32)&33027
if aC!=0{B=aB
}else{B=2
}
h=int32(uint32(y)>>(uint(B)%32))
aD=2
bK= *_i32(a,uint32((int32(uint32(h)>>7)&3|int32(uint32(h)>>8)&60)<<(uint(aD)%32))+uint32(_consts[146]))
bL= *_i32(a,uint32(h&63<<(uint(aD)%32))+uint32(_consts[147]))
bM= *_i32(a,uint32(int32(uint32(h)>>13)&252)+uint32(_consts[148]))
if aC!=0{C=27
}else{C=26
}
aE=int32(int64(h)|int64(y<<(uint(C)%32)))
aF=48
e=2
bN= *_i32(a,uint32((int32(uint32(h)>>21)&15|int32(uint32(aE)>>22)&aF)<<(uint(e)%32))+uint32(_consts[149]))
D=bK|bL|bM|bN
E=16
aG=268435455
b=int32(uint32(z&aG)>>(uint(B)%32))
F=6
bO= *_i32(a,uint32((int32(uint32(b)>>(uint(F)%32))&3|int32(uint32(b)>>7)&60)<<(uint(e)%32))+uint32(_consts[150]))
bP= *_i32(a,uint32(b&63<<(uint(e)%32))+uint32(_consts[151]))
bQ= *_i32(a,uint32((int32(uint32(b)>>13)&15|int32(uint32(b)>>14)&aF)<<(uint(e)%32))+uint32(_consts[152]))
aH=int32(int64(b)|int64(z<<(uint(C)%32)))
aI=20
aJ=1
bR= *_i32(a,uint32(int32(uint32(aH)>>(uint(aI)%32))&224|(int32(uint32(b)>>(uint(aI)%32))&aJ|int32(uint32(b)>>21)&F)<<(uint(e)%32))+uint32(_consts[153]))
aK=bO|bP|bQ|bR
*_i32(a,uint32(n))=base.I32_rotl(D<<(uint(E)%32),e)|aK&65535<<(uint(e)%32)
*_i32(a,uint32(n+4))=(D&67043328|int32(uint32(aK)>>(uint(E)%32)))<<(uint(F)%32)|int32(uint32(D)>>26)
aL=A+aJ
if aL!=E{n=n+8
y=aE&aG
z=aH
A=aL
continue
}
break
break
}
G=8
aM=l1+G
aN= *_i32(a,uint32(aM))
aO= *_i32(a,uint32(aM)+4)
H=4
aP=(aN^int32(uint32(aO)>>(uint(H)%32)))&252645135
I=aP<<(uint(H)%32)^aO
o=18
aQ= -859045888
aR=(I<<(uint(o)%32)^I)&aQ
aS=int32(uint32(aR)>>(uint(o)%32))|aR^I
p=1
J=aN^aP
aT=(J<<(uint(o)%32)^J)&aQ
aU=int32(uint32(aT)>>(uint(o)%32))|aT^J
aV=1431655765
aW=(int32(uint32(aS)>>(uint(p)%32))^aU)&aV
aX=aW^aU
aY=aW<<(uint(p)%32)^aS
aZ=(int32(uint32(aX)>>(uint(G)%32))^aY)&16711935
a0=aZ^aY
a1=aZ<<(uint(G)%32)^aX
a2=(int32(uint32(a0)>>(uint(p)%32))^a1)&aV
a3=a2^a1
K=a2<<(uint(p)%32)^a0
a4=16
q=l0+256
L=int32(uint32(a3)>>(uint(H)%32))&251658240|K&65280|K<<(uint(a4)%32)&16711680|int32(uint32(K)>>(uint(a4)%32))&255
N=a3
O=0
for{a5=1
a6=a5<<(uint(O)%32)&33027
if a6!=0{P=a5
}else{P=2
}
i=int32(uint32(L)>>(uint(P)%32))
a7=2
bS= *_i32(a,uint32((int32(uint32(i)>>7)&3|int32(uint32(i)>>8)&60)<<(uint(a7)%32))+uint32(_consts[146]))
bT= *_i32(a,uint32(i&63<<(uint(a7)%32))+uint32(_consts[147]))
bU= *_i32(a,uint32(int32(uint32(i)>>13)&252)+uint32(_consts[148]))
if a6!=0{Q=27
}else{Q=26
}
a8=int32(int64(i)|int64(L<<(uint(Q)%32)))
a9=48
f=2
bV= *_i32(a,uint32((int32(uint32(i)>>21)&15|int32(uint32(a8)>>22)&a9)<<(uint(f)%32))+uint32(_consts[149]))
R=bS|bT|bU|bV
S=16
ba=268435455
c=int32(uint32(N&ba)>>(uint(P)%32))
T=6
bW= *_i32(a,uint32((int32(uint32(c)>>(uint(T)%32))&3|int32(uint32(c)>>7)&60)<<(uint(f)%32))+uint32(_consts[150]))
bX= *_i32(a,uint32(c&63<<(uint(f)%32))+uint32(_consts[151]))
bY= *_i32(a,uint32((int32(uint32(c)>>13)&15|int32(uint32(c)>>14)&a9)<<(uint(f)%32))+uint32(_consts[152]))
bb=int32(int64(c)|int64(N<<(uint(Q)%32)))
bc=20
bd=1
bZ= *_i32(a,uint32(int32(uint32(bb)>>(uint(bc)%32))&224|(int32(uint32(c)>>(uint(bc)%32))&bd|int32(uint32(c)>>21)&T)<<(uint(f)%32))+uint32(_consts[153]))
be=bW|bX|bY|bZ
*_i32(a,uint32(q))=base.I32_rotl(R<<(uint(S)%32),f)|be&65535<<(uint(f)%32)
*_i32(a,uint32(q+4))=(R&67043328|int32(uint32(be)>>(uint(S)%32)))<<(uint(T)%32)|int32(uint32(R)>>26)
bf=O+bd
if bf!=S{q=q+8
L=a8&ba
N=bb
O=bf
continue
}
break
break
}
U=16
bg=l1+U
bh= *_i32(a,uint32(bg))
bi= *_i32(a,uint32(bg)+4)
V=4
bj=(bh^int32(uint32(bi)>>(uint(V)%32)))&252645135
W=bj<<(uint(V)%32)^bi
r=18
bk= -859045888
bl=(W<<(uint(r)%32)^W)&bk
bm=int32(uint32(bl)>>(uint(r)%32))|bl^W
s=1
X=bh^bj
bn=(X<<(uint(r)%32)^X)&bk
bo=int32(uint32(bn)>>(uint(r)%32))|bn^X
bp=1431655765
bq=(int32(uint32(bm)>>(uint(s)%32))^bo)&bp
br=bq^bo
bs=8
bt=bq<<(uint(s)%32)^bm
bu=(int32(uint32(br)>>(uint(bs)%32))^bt)&16711935
bv=bu^bt
bw=bu<<(uint(bs)%32)^br
bx=(int32(uint32(bv)>>(uint(s)%32))^bw)&bp
by=bx^bw
Y=bx<<(uint(s)%32)^bv
t=l0+384
Z=int32(uint32(by)>>(uint(V)%32))&251658240|Y&65280|Y<<(uint(U)%32)&16711680|int32(uint32(Y)>>(uint(U)%32))&255
aa=by
ab=0
for{bz=1
bA=bz<<(uint(ab)%32)&33027
if bA!=0{ac=bz
}else{ac=2
}
j=int32(uint32(Z)>>(uint(ac)%32))
bB=2
b0= *_i32(a,uint32((int32(uint32(j)>>7)&3|int32(uint32(j)>>8)&60)<<(uint(bB)%32))+uint32(_consts[146]))
b1= *_i32(a,uint32(j&63<<(uint(bB)%32))+uint32(_consts[147]))
b2= *_i32(a,uint32(int32(uint32(j)>>13)&252)+uint32(_consts[148]))
if bA!=0{ad=27
}else{ad=26
}
bC=int32(int64(j)|int64(Z<<(uint(ad)%32)))
bD=48
g=2
b3= *_i32(a,uint32((int32(uint32(j)>>21)&15|int32(uint32(bC)>>22)&bD)<<(uint(g)%32))+uint32(_consts[149]))
ae=b0|b1|b2|b3
af=16
bE=268435455
d=int32(uint32(aa&bE)>>(uint(ac)%32))
ag=6
b4= *_i32(a,uint32((int32(uint32(d)>>(uint(ag)%32))&3|int32(uint32(d)>>7)&60)<<(uint(g)%32))+uint32(_consts[150]))
b5= *_i32(a,uint32(d&63<<(uint(g)%32))+uint32(_consts[151]))
b6= *_i32(a,uint32((int32(uint32(d)>>13)&15|int32(uint32(d)>>14)&bD)<<(uint(g)%32))+uint32(_consts[152]))
bF=int32(int64(d)|int64(aa<<(uint(ad)%32)))
bG=20
bH=1
b7= *_i32(a,uint32(int32(uint32(bF)>>(uint(bG)%32))&224|(int32(uint32(d)>>(uint(bG)%32))&bH|int32(uint32(d)>>21)&ag)<<(uint(g)%32))+uint32(_consts[153]))
bI=b4|b5|b6|b7
*_i32(a,uint32(t))=base.I32_rotl(ae<<(uint(af)%32),g)|bI&65535<<(uint(g)%32)
*_i32(a,uint32(t+4))=(ae&67043328|int32(uint32(bI)>>(uint(af)%32)))<<(uint(ag)%32)|int32(uint32(ae)>>26)
bJ=ab+bH
if bJ!=af{t=t+8
Z=bC&bE
aa=bF
ab=bJ
continue
}
break
break
}
return 1
}
func Fn20520(m*base.Module,l0 int32)int32{a:=m.M
base.MemoryFill(m,l0+20,int32(0),int32(76))
*_i32(a,uint32(l0)+16)= -1009589776
*_i64(a,uint32(l0)+8)=1167088121787636990
*_i64(a,uint32(l0))= -1167088121787636991
return 1
}
func Fn20543(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,b,f int32
c=int32(*_u8(a,uint32(l0)+80))
if c&8!=0{*_i32(a,uint32(l2))=0
return 1
}
Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9125473,522,8802944)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,57,114,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn20559(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
*_i32(a,uint32(l0)+108)=l2
*_i32(a,uint32(l0)+16)= -1
*_i64(a,uint32(l0)+4)=51539607560
*_i32(a,uint32(l0)+12)=int32(uint32(l1)>>3)
b=int32(*_u8(a,uint32(l0)))
c=b&225
*_u8(a,uint32(l0))=uint8(c)
return
}
func Fn20610(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9119859,225)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+12)
Fn17981(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+8)
Fn17985(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18831(m,l0,556,9119859,228)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
}
func Fn20636(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,e,f,g,h,d,a int32
c=0
if uint32(l3)<36{a=c
goto a
}
e=Fn20624(m,l1,l0)
b=m.M
f=m.ExcPending
if f!=0{goto b
}
if e!=0{goto c
}
d=0
d:if d==0{a=c
goto a
}
*(*int32)(unsafe.Add(b,uint32(l2)))=36
a=1
a:return a
b:return 0
c:g=Fn20518(m,l1+16,l0+92)
b=m.M
h=m.ExcPending
if h!=0{goto b
}
d=g
goto d
}
func Fn20682(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto b
}
c:f= *_i32(a,uint32(l0)+352)
*_i32(a,uint32(l0)+356)=f
g=Fn20683(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=g
d:return c
b:d=Fn17982(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{c=0
goto d
}
goto c
a:return 0
}
func Fn20686(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9119672,83)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+12)
Fn17981(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+8)
Fn17985(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18831(m,l0,360,9119672,86)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
}
func Fn20856(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b=l1
*_i64(a,uint32(l0)+20)=0
*_u8(a,uint32(l0)+19)=uint8(b)
*_i32(a,uint32(l0)+28)=0
c=int32(uint32(b)>>8)
*_u8(a,uint32(l0)+18)=uint8(c)
d=int32(uint32(b)>>16)
*_u8(a,uint32(l0)+17)=uint8(d)
e=int32(uint32(b)>>24)
*_u8(a,uint32(l0)+16)=uint8(e)
return
}
func Fn21174(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
c= *_i32(a,uint32(l0)+12)
if c==0{goto b
}
g=Fn17703(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9118415,730,8678969)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,57,220,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn21482(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,36,9129421,100)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int64)(unsafe.Add(b,uint32(a)+12))=4294967295
*(*int32)(unsafe.Add(b,uint32(a)))=c
d=a
}else{d=0
}
return d
}
func Fn21564(m*base.Module,l0 int32)int32{b:=m.M
var a,d,c int32
a=Fn18827(m,60,9130889,132)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+12))=32
*(*int32)(unsafe.Add(b,uint32(a)))=l0
*(*int64)(unsafe.Add(b,uint32(a)+48))=1
c=a
}else{c=0
}
return c
}
func Fn21681(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,d,g,h,i,b int32
c=0
e=Fn21682(m,l1,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e==0{b=c
goto b
}
d=Fn21683(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d<=0{b=d
goto b
}
*_i32(a,uint32(l0)+20)=4096
h=Fn21684(m,l0,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=h
b:return b
a:return 0
}
func Fn21687(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,c,f,g,h,b int32
d=Fn21682(m,l1,1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{b=0
goto b
}
c=Fn21683(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if c<=0{b=c
goto b
}
*_i32(a,uint32(l0)+20)=8192
g=Fn21684(m,l0,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=g
b:return b
a:return 0
}
func Fn21797(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,a int32
c=0
if l1!=4{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)))
e= *(*int32)(unsafe.Add(b,uint32(d)+8))
if e==0{a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(e)+16))
if f==1172{a=c
}else{*(*int32)(unsafe.Add(b,uint32(l0)))=0
a=d
}
}
}
return a
}
func Fn21818(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,a int32
c=0
if l1!=4{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)))
e= *(*int32)(unsafe.Add(b,uint32(d)+8))
if e==0{a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(e)+16))
if f!=1172{a=c
}else{*(*int32)(unsafe.Add(b,uint32(l0)))=0
a=d
}
}
}
return a
}
func Fn21845(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l0)+20)
Fn18831(m,b,c,9121762,863)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+4)
Fn18829(m,e,9121762,864)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn18829(m,l0,9121762,865)
a=m.M
g=m.ExcPending
if g==0{goto c
}
a:return
}
func Fn21867(m*base.Module,l0 int32)int32{b:=m.M
var c,f,d,a,g,e int32
c=0
if l0==c{d=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
d=f
}
a=Fn18827(m,32,9121663,68)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+28))=0
*(*int32)(unsafe.Add(b,uint32(a)))=d
*(*int32)(unsafe.Add(b,uint32(a)+4))=1
e=a
}else{e=c
}
return e
}
func Fn21882(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+12)
Fn18836(m,b,c,9121663,532)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn20064(m,l0+16)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9121663,534)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
}
func Fn21883(m*base.Module,l0 int32)int32{b:=m.M
var c,g,d,a,h,e,f int32
c=0
if l0==c{d=0
}else{g= *(*int32)(unsafe.Add(b,uint32(l0)+4))
d=g
}
a=Fn18827(m,32,9121663,68)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
if a!=0{e=1
*(*int32)(unsafe.Add(b,uint32(a)+28))=e
*(*int32)(unsafe.Add(b,uint32(a)))=d
*(*int32)(unsafe.Add(b,uint32(a)+4))=e
f=a
}else{f=c
}
return f
}
func Fn21903(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,c,d,e,f int32
a=Fn18827(m,44,9121993,469)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return 0
a:return 0
b: *(*int32)(unsafe.Add(b,uint32(a)))=l0
d=Fn21904(m,a,l2)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if d!=0{goto d
}
Fn18829(m,a,9121993,472)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
goto c
d:return a
}
func Fn21921(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var b,c,d,a int32
b=0
if l0==b{a=b
goto a
}
switch l1&3{case 0:a=1
goto a
default:case 2:c=32
goto b
}
c=40
b:d= *(*int32)(unsafe.Add(e,uint32(l0+c)))
a=base.B2i32(d!=0)
a:return a
}
func Fn21930(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+80)
if b!=0{goto d
}
e:d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9121808,805)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9121808,806)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto c
d:Fn18832(m,b,64)
a=m.M
c=m.ExcPending
if c==0{goto e
}
a:return
}
func Fn21942(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9121716,80)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
Fn18570(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+20)
Fn18570(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9121716,83)
a=m.M
h=m.ExcPending
if h==0{goto c
}
a:return
}
func Fn21949(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,d,e,a int32
b=0
if l0==b{a=b
goto a
}
switch l1&3{case 0:a=1
goto a
default:case 2:goto b
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+24))
a=base.B2i32(1<uint32(e))
a:return a
b:d= *(*int32)(unsafe.Add(c,uint32(l0)+24))
return base.B2i32(d!=0)
}
func Fn22168(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+140)
Fn18832(m,b+16,111)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn18832(m,b+127,111)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn18832(m,b+238,111)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+136)=0
return 1
}
a:return 0
}
func Fn22422(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0)+584)
Fn17985(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+300)
Fn18832(m,l0+268,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+588)
Fn18829(m,f,9130069,82)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9130069,83)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
}
func Fn22533(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,b,i,c int32
d= *_i32(a,uint32(l0)+164)
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(e)+16)
g=Fn17304(m,f)
a=m.M
h=base.I32_div_s(g+7,int32(8))
b=Fn18826(m,h,9129927,625)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(l0)+164)=b
c=base.B2i32(b!=0)
c:return c
a:c=1
goto c
b:return 0
}
func Fn22547(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
Fn20891(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+316)
Fn18829(m,d,9130118,83)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18832(m,l0+268,32)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn18829(m,l0,9130118,85)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn22613(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,4296,9129197,52)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24523004
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
*(*int32)(unsafe.Add(b,uint32(a)+68))=8
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
f=e|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(f)
if l0!=0{g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=g
}else{}
c=a
}else{c=0
}
return c
}
func Fn22617(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,4296,9129197,54)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24522992
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22619(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,4296,9129197,56)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24523016
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
*(*int32)(unsafe.Add(b,uint32(a)+64))=8
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22621(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,4296,9129197,58)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24523028
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=8
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22632(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,264,9134741,53)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24531820
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
*(*int32)(unsafe.Add(b,uint32(a)+68))=8
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
f=e|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(f)
if l0!=0{g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=g
}else{}
c=a
}else{c=0
}
return c
}
func Fn22635(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,264,9134741,55)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24531808
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22636(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,264,9134741,57)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24531832
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
*(*int32)(unsafe.Add(b,uint32(a)+64))=8
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22637(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,264,9134741,59)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24531844
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=8
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22650(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,264,9123446,40)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24532784
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
c=8
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(16)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22656(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,264,9123446,40)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24532796
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(16)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22658(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,264,9123446,40)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24532808
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(16)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn22660(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,264,9123446,40)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24532820
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(16)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn22662(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,264,9123446,40)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24532832
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(16)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn22663(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,264,9123446,40)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24532844
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(16)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn22678(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,344,9134575,51)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24533612
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
*(*int32)(unsafe.Add(b,uint32(a)+68))=8
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
f=e|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(f)
if l0!=0{g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=g
}else{}
c=a
}else{c=0
}
return c
}
func Fn22682(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,344,9134575,53)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24533576
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22684(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,344,9134575,55)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24533588
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
*(*int32)(unsafe.Add(b,uint32(a)+64))=8
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22686(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,344,9134575,57)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24533600
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=8
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22722(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d int32
a=Fn18827(m,392,9135004,117)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24535628
*(*int32)(unsafe.Add(b,uint32(a)+56))=0
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=5
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
d=a
}else{d=0
}
return d
}
func Fn22728(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d int32
a=Fn18827(m,392,9135004,119)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24535628
*(*int32)(unsafe.Add(b,uint32(a)+56))=0
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
d=a
}else{d=0
}
return d
}
func Fn22730(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d int32
a=Fn18827(m,680,9134790,56)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24535608
*(*int32)(unsafe.Add(b,uint32(a)+56))=0
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(257)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
d=a
}else{d=0
}
return d
}
func Fn22748(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,256,9132774,50)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24540332
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
c=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22751(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,d int32
a=Fn18827(m,256,9132774,52)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24540320
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
if l0!=0{h=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=h
}else{}
d=a
}else{d=0
}
return d
}
func Fn22752(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,256,9132774,54)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24540344
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn22753(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,e int32
a=Fn18827(m,256,9132774,56)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24540356
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
c=16
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(0)))>>3)&32|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
if l0!=0{i=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=i
}else{}
e=a
}else{e=0
}
return e
}
func Fn22781(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0)+28)=1
*_i32(a,uint32(l0))=0
*_i64(a,uint32(l0)+20)=2676586395008836901
*_i64(a,uint32(l0)+12)=5931894172722287186
b=Fn22782(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn22896(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,d,b,j,c,k,l int32
var e,f,g,n,h,o,p int64
_=k
i=m.G0
d=16
b=i-d
m.G0=b
j=m.G0
c=j-d
m.G0=c
if b!=0{*_i64(a,uint32(c)+8)=0
k=Fn37745(m,0,1000,c+8)
a=m.M
e= *_i64(a,uint32(c)+8)
f=1000000000
g=base.I64_div_u_s(e,f)
*_i64(a,uint32(b))=g
l=base.I32_div_u_s(base.I32_wrap_i64(e-g*f),int32(1000))
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(l)
}else{}
m.G0=c+16
n= *_i64(a,uint32(b))
h=1000
o= *_i64(a,uint32(b)+8)
p=base.I64_div_s(o,h)
*_i64(a,uint32(l1))=n*h+p+210866760000000
m.G0=b+16
return 0
}
func Fn22898(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,d,e,c,f int32
a= -348
a:d= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[154])))
e=Fn37990(m,l1,d)
b=m.M
if e==0{goto b
}
c=a+12
if c!=0{a=c
goto a
}
return 0
b:f= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[155])))
return f
}
func Fn22995(m*base.Module,l0 int32,l1 float64){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0))
c=int32(*_u8(a,uint32(b)+17))
if c&144!=0{goto a
}
e=1
*_u16(a,uint32(b)+16)=uint16(e)
b:if base.F64_eq(l1,l1)!=0{goto c
}
d:return
a:Fn22918(m,b)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
c:f=8
*_u16(a,uint32(b)+16)=uint16(f)
*_f64(a,uint32(b))=l1
goto d
}
func Fn23013(m*base.Module,l0 int32,l1 int64)int32{var c,d,e,f,a,b int32
if l0!=0{goto b
}
e=Fn22859(m,l1)
f=m.ExcPending
if f!=0{goto c
}
a=e
d:if a==0{goto a
}
b=base.I32_wrap_i64(l1)
if b==0{goto a
}
base.MemoryFill(m,a,int32(0),b)
a:return a
b:c=Fn22872(m,l0,l1)
d=m.ExcPending
if d==0{a=c
goto d
}
c:return 0
}
func Fn23071(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,e,f,d int32
*_i32(a,uint32(l0)+368)=l2
*_i32(a,uint32(l0)+364)=l1
c= *_i32(a,uint32(l0)+4)
if c!=0{b=c
for{e=int32(*_u16(a,uint32(b)+152))
f=e&65532|2
*_u16(a,uint32(b)+152)=uint16(f)
d= *_i32(a,uint32(b)+8)
if d!=0{b=d
continue
}
break
break
}
}else{}
return
}
func Fn23088(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,f,c,d,e int32
_=f
a=0
*(*int32)(unsafe.Add(b,uint32(l0)+456))=a
f=base.B2i32(a<l1)
if a<l1{c=l1
}else{c=a
}
*(*int32)(unsafe.Add(b,uint32(l0)+500))=c
if a<l1{d=l0
}else{d=0
}
*(*int32)(unsafe.Add(b,uint32(l0)+452))=d
if a<l1{e=15582
}else{e=0
}
*(*int32)(unsafe.Add(b,uint32(l0)+448))=e
return
}
func Fn23090(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{b:=m.M
var a,c,e,f,g,h,d int32
a=0
c=Fn23091(m,l0,l1,l2,l3,l4,l5,l6,l7,a,a,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if c==0{goto c
}
b:g=Fn22912(m,l0,c)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
d=g
d:return d
a:return 0
c:f=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+87)))
if f==0{d=a
goto d
}
goto b
goto b
}
func Fn23133(m*base.Module,l0 int32)int32{a:=m.M
var c,b,e,f,d int32
c= *_i32(a,uint32(l0)+44)
if c!=0{d=c
}else{b=4096
*_i32(a,uint32(l0)+44)=b
e= *_i32(a,uint32(l0)+48)
f=int32(*_u16(a,uint32(l0)+18))
*_i32(a,uint32(l0)+48)=e|f<<8&b|32768
d=b
}
return d
}
func Fn23134(m*base.Module,l0 int32)int32{a:=m.M
var d,e,b,f,g,c int32
d= *_i32(a,uint32(l0)+44)
if d!=0{e= *_i32(a,uint32(l0)+48)
return e
}
b=4096
*_i32(a,uint32(l0)+44)=b
f= *_i32(a,uint32(l0)+48)
g=int32(*_u16(a,uint32(l0)+18))
c=f|g<<8&b|32768
*_i32(a,uint32(l0)+48)=c
return c
}
func Fn23203(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,b,c int32
a=4
a:b=a+1
c=int32(*(*int8)(unsafe.Add(d,uint32(a+l1))))
if 0<=c{goto b
}
if uint32(a)<12{a=b
goto a
}
b:return b
}
func Fn23330(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,c,g,h int32
b= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(d+l1<<2))
f= *_i32(a,uint32(b)+76)
c=m.T0[f].(func(*base.Module,int32,int32)int32)(m,b,e)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h= *_i32(a,uint32(l0)+12)
*_u16(a,uint32(h+l1<<1))=uint16(c)
return c
}
func Fn23347(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(b)+44)
m.T0[f].(func(*base.Module,int32,int32,int32))(m,b,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn23348(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(b)+48)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn23350(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(b)+56)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn23352(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(b)+68)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn23379(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e int32
var f int64
b=Fn23400(m,l0,l2)
a=m.M
c=m.ExcPending
if c!=0{return
}
if b==0{if l2!=0{d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,d+e,l1,l2)
}else{}
f= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=f+base.I64_extend_i32_u(l2)
}else{}
return
}
func Fn23404(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e int32
var b,f int64
c=l1
b= *_i64(a,uint32(l0)+16)
f= *_i64(a,uint32(l0)+8)
if uint64(f)<=uint64(b){Fn23405(m,l0,c)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
*_i64(a,uint32(l0)+16)=b+1
e= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(e+base.I32_wrap_i64(b)))=uint8(c)
return
}
func Fn23463(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e int32
if l1!=0{goto b
}
if l2!=0{goto c
}
a:return
b: *_i32(a,uint32(l1)+20)=l2
b= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=b|4198400
Fn23459(m,l0,l1)
a=m.M
c=m.ExcPending
if c==0{return
}
d:return
c:d= *_i32(a,uint32(l0))
Fn23322(m,d,l2,1)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
goto a
goto a
}
func Fn23477(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,c int32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto b
}
d= *_i32(a,uint32(l0)+120)
if d!=0{goto a
}
e= *_i32(a,uint32(l0))
f=int32(*_u8(a,uint32(e)+80))
if f&8!=0{goto a
}
g=int32(*_u16(a,uint32(l0)+27))
h=g|128
*_u16(a,uint32(l0)+27)=uint16(h)
a:i=Fn23043(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:return c
b:c=b
goto d
c:return 0
}
func Fn23525(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
_=d
b= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(b)+16)
if l1==c{return 0
}
*_i32(a,uint32(b)+16)=l1
d=Fn23505(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
*_i32(a,uint32(b)+16)=c
return 1
}
func Fn23541(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c= *_i32(a,uint32(l0))
d=int32(*_u8(a,uint32(c)+87))
if d==0{goto a
}
b:return
a:e= *_i32(a,uint32(l0)+104)
b=e+l1*20
f=int32(*_i8(a,uint32(b)+1))
g= *_i32(a,uint32(b)+16)
Fn23059(m,c,f,g)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(b)+16)=0
i=189
*_u16(a,uint32(b))=uint16(i)
goto b
}
return
}
func Fn23780(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
c=int32(*_u8(a,uint32(l1)))
if c!=168{}else{b=int32(*_i16(a,uint32(l1)+32))
if b<0{}else{d=int32(*_u16(a,uint32(l0)+20))
e= *_i32(a,uint32(l0)+24)
f= *_i32(a,uint32(e)+4)
g=int32(*_u16(a,uint32(f+b*12)+10))
h=d|g
*_u16(a,uint32(l0)+20)=uint16(h)
}
}
return 0
}
func Fn23819(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b= *_i32(a,uint32(l2))
c= *_i32(a,uint32(l2)+4)
d= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(d)+104)
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(e+f*20-4))
h=Fn23249(m,b,c,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto c
}
b:return
a:return
c:j= *_i32(a,uint32(l2))
Fn23002(m,l0,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn23824(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d,e,f,g int32
var c int64
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+20)
c= *_i64(a,uint32(d)+40)
e=int32(*_u8(a,uint32(b)+17))
if e&144!=0{Fn22916(m,b,c)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
g=4
*_u16(a,uint32(b)+16)=uint16(g)
*_i64(a,uint32(b))=c
return
}
func Fn23825(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d,e,f,g int32
var c int64
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+20)
c= *_i64(a,uint32(d)+104)
e=int32(*_u8(a,uint32(b)+17))
if e&144!=0{Fn22916(m,b,c)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
g=4
*_u16(a,uint32(b)+16)=uint16(g)
*_i64(a,uint32(b))=c
return
}
func Fn23826(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d,e,f,g int32
var c int64
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+20)
c= *_i64(a,uint32(d)+112)
e=int32(*_u8(a,uint32(b)+17))
if e&144!=0{Fn22916(m,b,c)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
g=4
*_u16(a,uint32(b)+16)=uint16(g)
*_i64(a,uint32(b))=c
return
}
func Fn23876(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,b int32
var h int64
c= *_i32(a,uint32(l0)+8)
d=int32(*_i16(a,uint32(c)+16))
if 0<=d{goto a
}
g= *_i32(a,uint32(c)+8)
b=g
b:if b!=0{goto c
}
d:return
a:e=Fn23012(m,l0,8)
a=m.M
f=m.ExcPending
if f==0{b=e
goto b
}
return
c:h= *_i64(a,uint32(b))
*_i64(a,uint32(b))=h+1
goto d
}
func Fn23882(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,b int32
var h int64
c= *_i32(a,uint32(l0)+8)
d=int32(*_i16(a,uint32(c)+16))
if 0<=d{goto a
}
g= *_i32(a,uint32(c)+8)
b=g
b:if b!=0{goto c
}
d:return
a:e=Fn23012(m,l0,24)
a=m.M
f=m.ExcPending
if f==0{b=e
goto b
}
return
c:h= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=h+1
goto d
}
func Fn24030(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,e,d,f,g,h,i,b int32
var j int64
c= *_i32(a,uint32(l0))
if c!=0{b=c
goto a
}
e= *_i32(a,uint32(l1)+20)
d=Fn24028(m,e,0,l2,l3)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if d!=0{b=d
goto a
}
g= *_i32(a,uint32(l1)+20)
j= *_i64(a,uint32(l3))
h=Fn24029(m,g,l2,j)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
b=h
a: *_i32(a,uint32(l0))=b
return
b:return
}
func Fn24047(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+32)
f= *_i32(a,uint32(l0)+12)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,e,l1,l2,l3,l4,l7)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn24050(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+32)
b=0
g= *_i32(a,uint32(l0)+28)
h=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,f,l1,l2,l3,l4,b,b,l5)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn24146(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,c,h,d,e int32
var f int64
g= *_i32(a,uint32(l0))
b= *_i32(a,uint32(g)+20)
c=Fn24021(m,b,0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
if c!=0{e=c
}else{f= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1))=f
if f<=0{d=267
}else{d=0
}
e=d
}
return e
}
func Fn24154(m*base.Module,l0 int32)int64{a:=m.M
var b,c,d,e,f,g int32
var h,i,j int64
b= *_i32(a,uint32(l0)+56)
if b!=0{h= *_i64(a,uint32(b)+8)
return h
}
c= *_i32(a,uint32(l0)+24)
if 5<=c{d= *_i32(a,uint32(l0)+48)
i=Fn22902(m,d,0)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return i
}
f= *_i32(a,uint32(l0)+52)
g= *_i32(a,uint32(f)+8)
j= *_i64(a,uint32(g)+24)
return j
}
func Fn24275(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d int32
var c int64
b=0
d= *_i32(a,uint32(l1)+4)
c=0
*_i64(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+20)=l2
*_i32(a,uint32(l0)+28)=b
*_i32(a,uint32(l0)+16)=b
*_i64(a,uint32(l0))=c
*_i32(a,uint32(l0)+24)=d
*_i32(a,uint32(l0)+12)=l1
return
}
func Fn24311(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
if l0==0{goto b
}
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+16)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
b=h
d:j=m.G0
m.G0=j+32
return b
a:base.Wasm_trap_unreachable()
for{}
b:b=2
goto d
c:return 0
}
func Fn24318(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,c int32
if uint32(l1)<=1{goto a
}
c=0
b:return c
a:b= *_i32(a,uint32(l0+l1<<2)+192)
if b==0{e= *_i32(a,uint32(l0)+36)
f=int32(*_u8(a,uint32(e)+24))
c=int32(uint32(f&16)>>4)
goto b
}
d=int32(*_u8(a,uint32(b)+17))
return d&1
}
func Fn24319(m*base.Module,l0 int32)int32{b:=m.M
var c,f,d,h,i,e,g,a int32
c=0
if l0==c{a=c
goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l0)+192))
if f==0{a=c
goto a
}
d=f
b:h= *(*int32)(unsafe.Add(b,uint32(d)))
i=int32(*(*uint8)(unsafe.Add(b,uint32(h)+4)))
e=int32(uint32(i&8)>>3)
if e!=0{a=e
goto a
}
g= *(*int32)(unsafe.Add(b,uint32(d)+4))
if g!=0{d=g
goto b
}
a=e
a:return a
}
func Fn24337(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,e,f,g,h,i,j,d int32
c=0
b= *_i32(a,uint32(l1)+192)
if b==c{d=c
goto a
}
e= *_i32(a,uint32(b)+12)
f=int32(*_u8(a,uint32(e)+440))
if f&4!=0{d=c
goto a
}
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+44)
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,b,l0,l2)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
d=i
a:return d
b:return 0
}
func Fn24346(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f int32
c=int32(*_u16(a,uint32(l0)+4))
if c==0{}else{b= *_i32(a,uint32(l0))
if b==0{}else{d= *_i32(a,uint32(b))
if d!=764702{}else{e=int32(*_u16(a,uint32(b)+84))
if uint32(e)<uint32(c){}else{f=c-1
*_u16(a,uint32(b)+84)=uint16(f)
}
}
}
}
return
}
func Fn24374(m*base.Module,l0 int32,l1 int32,l2 int32)int32{f:=m.M
var a,b,g,c,d,e int32
if l0!=0{goto a
}
b:e=0
c:return e
a:a=l0
b=0
d:g= *(*int32)(unsafe.Add(f,uint32(a)+4))
if l1==g{goto e
}
c=b
f:d= *(*int32)(unsafe.Add(f,uint32(a)+28))
if d!=0{a=d
b=c
goto d
}
goto b
e:if l2==b{e=a
goto c
}
c=b+1
goto f
}
func Fn24377(m*base.Module,l0 int32)int32{a:=m.M
var z,c4,b0,y,c5,f,a4,b1,ae,b2,a5,af,C,D,W,b3 int32
var b4,ag,b5,a6,a7,a8,a9,ah,ba,b6,c6,ai,c7,b7,d,bb int32
var s,g,b8,b9,l,j,c8,bc,aj,ca,c9,bd,ak,cb,da,be int32
var al,cc,db,cd,bf,bg,ce,am,X,dc,bh,an,dd,bi,ao,de int32
var bj,ap,df,cf,bk,cg,aq,ar,E,F,G,dg,ch,ci,o,p int32
var t,Y,dh,bl,cj,bm,ck,H,I,as,at,au,cl,av,cm,aw int32
var bn,bo,ax,bp,bq,cn,di,w,ay,J,Z,dj,A,K,br,co int32
var bs,az,aA,aB,cp,cq,dk,aC,cr,dl,cs,dm,ct,dn,bt,bu int32
var bv,cu,aD,do,dp,bw,cv,b,L,dq,h,bx,cw,aE,cx,by int32
var aF,N,O,aa,cy,cz,aG,cA,bz,bA,bB,bC,aH,bD,cB,dr int32
var aI,ds,cC,e,bE,u,i,cD,cE,n,k,dt,bF,aJ,cF,du int32
var bG,aK,cG,dv,bH,aL,cH,dw,cI,bI,bJ,cJ,aM,ab,dx,bK int32
var aN,dy,bL,aO,dz,bM,aP,dA,cK,bN,cL,aQ,aR,P,Q,R int32
var dB,cM,cN,q,r,v,ac,dC,bO,cO,bP,cP,S,T,aS,aT int32
var aU,cQ,aV,cR,aW,bQ,bR,aX,bS,bT,cS,dD,x,aY,U,ad int32
var dE,B,V,bU,cT,bV,aZ,a0,a1,cU,cV,dF,a2,cW,dG,cX int32
var dH,cY,dI,bW,bX,bY,cZ,a3,dJ,dK,bZ,c0,c,c1 int32
var c2,dL,dM,c3,dN,dO int64
z=0
c4=m.G0
b0=16
y=c4-b0
m.G0=y
c5=m.G0
f=c5-b0
m.G0=f
switch z{case 0:goto G
case 1:goto H
default:b= -1
}
a:m.G0=f+16
if b<=0{goto I
}
c1=1
J:m.G0=y+16
return c1
H:c2=0
*_i64(a,uint32(f)+8)=c2
*_i64(a,uint32(f))=c2
ai=int32(*_u8(a,uint32(l0)))
if ai==0{b=ai
goto a
}
if ai==58{goto K
}
b7=l0
L:d=b7
bb=ai
s=z
g=z
M:b8=255
b9=bb&b8
l=s+f
if uint32((bb-48)&b8)<10{goto u
}
j=0
switch b9-46{case 0:o=j
p=d
t=g
goto c
default:b=j
goto a
case 12:goto N
case 19,20,21,22,23,24,51,52,53,54,55,56:goto u
}
G:a4=0
*_u8(a,uint32(f))=uint8(a4)
b1=int32(*_u8(a,uint32(l0)))
if b1==a4{b=a4
goto a
}
ae=b1
b2=z
a5=l0+1
af=z
C=f
D=z
O:if uint32((ae-48)&255)<=9{goto P
}
a6=0
if ae&255!=46{b=a6
goto a
}
if af==0{b=a6
goto a
}
if D==4{b=a6
goto a
}
a7=0
*_u8(a,uint32(C)+1)=uint8(a7)
a8=a7
a9=C+1
ah=D
ba=a7
v:b6=int32(*_u8(a,uint32(a5)))
if b6!=0{ae=b6
b2=a8
a5=a5+1
af=ba
C=a9
D=ah
goto O
}
if ah<4{b=0
goto a
}
c6= *_i32(a,uint32(f))
*_i32(a,uint32(y))=c6
b=1
goto a
P:W=0
b3=b2&255
if base.B2i32(b3==W)&base.B2i32(af!=W)!=0{b=W
goto a
}
b4=255
ag=b3*10+ae&b4-48
if uint32(b4)<uint32(ag){b=W
goto a
}
*_u8(a,uint32(C))=uint8(ag)
if af!=0{a8=ag
a9=C
ah=D
ba=1
goto v
}
if 3<D{b=W
goto a
}
b5=1
a8=ag
a9=C
ah=D+b5
ba=b5
goto v
m:dL= *_i64(a,uint32(f)+8)
*_i64(a,uint32(y)+8)=dL
dM= *_i64(a,uint32(f))
*_i64(a,uint32(y))=dM
b=1
goto a
g:b=0
goto a
K:c7=int32(*_u8(a,uint32(l0)+1))
if c7!=58{goto g
}
b7=l0+1
goto L
n:if K!=0{goto Q
}
if A==16{goto m
}
goto g
R:A=s
K=s+f
goto n
h:if 14<uint32(s){goto g
}
dj=int32(uint32(J)>>8)
*_u8(a,uint32(l))=uint8(dj)
*_u8(a,uint32(l+1))=uint8(J)
A=s+2
K=Z
goto n
o:J=ay
Z=l
goto h
c:if 12<uint32(s){b=o
goto a
}
Y=0
dh=m.G0
bl=dh-16
*_u8(a,uint32(bl)+12)=uint8(Y)
cj=int32(*_u8(a,uint32(p)))
if cj==Y{w=Y
goto e
}
bm=p+1
ck=Y
H=Y
I=bl+12
as=z
at=cj
S:if uint32((at-48)&255)<=9{goto T
}
aw=0
if as==aw{w=aw
goto e
}
if at!=46{w=aw
goto e
}
if H==4{w=aw
goto e
}
bn=0
*_u8(a,uint32(I)+1)=uint8(bn)
bo=bn
ax=H
bp=I+1
bq=bn
w:cn=int32(*_u8(a,uint32(bm)))
if cn!=0{bm=bm+1
ck=bo
H=ax
I=bp
as=bq
at=cn
goto S
}
if ax<4{w=0
goto e
}
di= *_i32(a,uint32(bl)+12)
*_i32(a,uint32(l))=di
w=1
e:if w==0{b=o
goto a
}
A=s+4
K=t
goto n
U:if cg!=46{b=j
goto a
}
o=j
p=X
t=l
goto c
i:if 14<uint32(s){goto g
}
dg=int32(uint32(E)>>8)
*_u8(a,uint32(l))=uint8(dg)
*_u8(a,uint32(l+1))=uint8(E)
ch=s+2
ci=int32(*_u8(a,uint32(F)))
if ci!=0{d=F
bb=ci
s=ch
g=G
goto M
}
A=ch
K=G
goto n
N:if g!=0{b=j
goto a
}
am=int32(*_u8(a,uint32(d)+1))
if am==0{goto R
}
X=d+1
if uint32((am-48)&255)<10{goto x
}
switch am&255-46{case 0:o=j
p=X
t=l
goto c
default:b=j
goto a
case 19,20,21,22,23,24,51,52,53,54,55,56:goto x
}
u:c8=int32(*_u8(a,uint32(b9)+uint32(_consts[156])))
bc=c8&15
aj=int32(*_u8(a,uint32(d)+1))
if aj==0{J=bc
Z=g
goto h
}
if uint32((aj-48)&255)<10{goto V
}
ca=0
switch aj&255-46{case 0:o=ca
p=d
t=g
goto c
default:b=ca
goto a
case 12:E=bc
F=d+2
G=g
goto i
case 19,20,21,22,23,24,51,52,53,54,55,56:}
V:c9=int32(*_u8(a,uint32(aj)+uint32(_consts[156])))
bd=c9&15|bc<<4
ak=int32(*_u8(a,uint32(d)+2))
if ak==0{J=bd
Z=g
goto h
}
if uint32((ak-48)&255)<10{goto W
}
cb=0
switch ak&255-46{case 0:o=cb
p=d
t=g
goto c
default:b=cb
goto a
case 12:E=bd
F=d+3
G=g
goto i
case 19,20,21,22,23,24,51,52,53,54,55,56:}
W:da=int32(*_u8(a,uint32(ak)+uint32(_consts[156])))
be=da&15|bd<<4
al=int32(*_u8(a,uint32(d)+3))
if al==0{J=be
Z=g
goto h
}
if uint32((al-48)&255)<10{goto X
}
cc=0
switch al&255-46{case 0:o=cc
p=d
t=g
goto c
default:b=cc
goto a
case 12:E=be
F=d+4
G=g
goto i
case 19,20,21,22,23,24,51,52,53,54,55,56:}
X:db=int32(*_u8(a,uint32(al)+uint32(_consts[156])))
cd=db&15|be<<4
bf=int32(*_u8(a,uint32(d)+4))
if bf==0{J=cd
Z=g
goto h
}
bg=0
if uint32((bf-48)&255)<10{b=bg
goto a
}
ce=bf&255
if ce==58{goto Y
}
if ce==46{o=bg
p=d
t=g
goto c
}
b=bg
goto a
Y:E=cd
F=d+5
G=g
goto i
x:dc=int32(*_u8(a,uint32(am)+uint32(_consts[156])))
bh=dc&15
an=int32(*_u8(a,uint32(d)+2))
if an==0{ay=bh
goto o
}
if uint32((an-48)&255)<10{goto y
}
switch an&255-46{case 0:o=j
p=X
t=l
goto c
default:b=j
goto a
case 12:goto Z
case 19,20,21,22,23,24,51,52,53,54,55,56:goto y
}
p:E=aq
F=ar
G=l
goto i
Z:aq=bh
ar=d+3
goto p
y:dd=int32(*_u8(a,uint32(an)+uint32(_consts[156])))
bi=dd&15|bh<<4
ao=int32(*_u8(a,uint32(d)+3))
if ao==0{ay=bi
goto o
}
if uint32((ao-48)&255)<10{goto aa
}
switch ao&255-46{case 0:o=j
p=X
t=l
goto c
default:b=j
goto a
case 12:goto ab
case 19,20,21,22,23,24,51,52,53,54,55,56:}
aa:de=int32(*_u8(a,uint32(ao)+uint32(_consts[156])))
bj=de&15|bi<<4
ap=int32(*_u8(a,uint32(d)+4))
if ap==0{ay=bj
goto o
}
if uint32((ap-48)&255)<10{goto z
}
switch ap&255-46{case 0:o=j
p=X
t=l
goto c
default:b=j
goto a
case 12:goto ac
case 19,20,21,22,23,24,51,52,53,54,55,56:goto z
}
ab:aq=bi
ar=d+4
goto p
z:df=int32(*_u8(a,uint32(ap)+uint32(_consts[156])))
cf=df&15|bj<<4
bk=int32(*_u8(a,uint32(d)+5))
if bk==0{ay=cf
goto o
}
if uint32((bk-48)&255)<10{b=j
goto a
}
cg=bk&255
if cg!=58{goto U
}
aq=cf
ar=d+6
goto p
ac:aq=bj
ar=d+5
goto p
T:au=0
cl=ck&255
if as&base.B2i32(cl==au)!=0{w=au
goto e
}
av=at+cl*10-48
if 255<uint32(av){w=au
goto e
}
*_u8(a,uint32(I))=uint8(av)
if as!=0{bo=av
ax=H
bp=I
bq=1
goto w
}
if 3<H{w=au
goto e
}
cm=1
bo=av
ax=H+cm
bp=I
bq=cm
goto w
Q:if A==16{goto g
}
br=A+f-K
if br<=0{goto m
}
co=br&3
bs=A+f
if uint32(K-bs)<=4294967292{goto ad
}
bu=1
ae:bv=f-bu+16
cu=co
aD=bs-bu
af:do=int32(*_u8(a,uint32(aD)))
*_u8(a,uint32(bv))=uint8(do)
dp=0
*_u8(a,uint32(aD))=uint8(dp)
bw=1
cv=cu-bw
if cv!=0{bv=bv-bw
cu=cv
aD=aD-bw
goto af
}
goto m
ad:az= -1
ag:aA=az+f
aB=az+(bs-4)
cp=4
cq=aB+cp
dk=int32(*_u8(a,uint32(cq)))
*_u8(a,uint32(aA+16))=uint8(dk)
aC=0
*_u8(a,uint32(cq))=uint8(aC)
cr=aB+3
dl=int32(*_u8(a,uint32(cr)))
*_u8(a,uint32(aA+15))=uint8(dl)
*_u8(a,uint32(cr))=uint8(aC)
cs=aB+2
dm=int32(*_u8(a,uint32(cs)))
*_u8(a,uint32(aA+14))=uint8(dm)
*_u8(a,uint32(cs))=uint8(aC)
ct=aB+1
dn=int32(*_u8(a,uint32(ct)))
*_u8(a,uint32(aA+13))=uint8(dn)
*_u8(a,uint32(ct))=uint8(aC)
bt=az-cp
if br&2147483644+bt!= -1{az=bt
goto ag
}
if co==0{goto m
}
bu=0-bt
goto ae
I:L=0
dq=m.G0
h=dq-16
m.G0=h
switch int32(1){case 0:goto ah
case 1:goto ai
default:c= -1
}
b:m.G0=h+16
c1=base.B2i32(0<c)
goto J
ai:c3=0
*_i64(a,uint32(h)+8)=c3
*_i64(a,uint32(h))=c3
aI=int32(*_u8(a,uint32(l0)))
if aI==0{c=aI
goto b
}
if aI==58{goto aj
}
cC=l0
ak:e=cC
bE=aI
u=L
i=L
al:cD=255
cE=bE&cD
n=u+h
if uint32((bE-48)&cD)<10{goto A
}
k=0
switch cE-46{case 0:q=k
r=e
v=i
goto d
default:c=k
goto b
case 12:goto am
case 19,20,21,22,23,24,51,52,53,54,55,56:goto A
}
ah:bx=0
*_u8(a,uint32(h))=uint8(bx)
cw=int32(*_u8(a,uint32(l0)))
if cw==bx{c=bx
goto b
}
aE=cw
cx=L
by=l0+1
aF=L
N=h
O=L
an:if uint32((aE-48)&255)<=9{goto ao
}
bz=0
if aE&255!=46{c=bz
goto b
}
if aF==0{c=bz
goto b
}
if O==4{c=bz
goto b
}
bA=0
*_u8(a,uint32(N)+1)=uint8(bA)
bB=bA
bC=N+1
aH=O
bD=bA
B:cB=int32(*_u8(a,uint32(by)))
if cB!=0{aE=cB
cx=bB
by=by+1
aF=bD
N=bC
O=aH
goto an
}
if aH<4{c=0
goto b
}
dr= *_i32(a,uint32(h))
*_i32(a,uint32(y))=dr
c=1
goto b
ao:aa=0
cy=cx&255
if base.B2i32(cy==aa)&base.B2i32(aF!=aa)!=0{c=aa
goto b
}
cz=255
aG=cy*10+aE&cz-48
if uint32(cz)<uint32(aG){c=aa
goto b
}
*_u8(a,uint32(N))=uint8(aG)
if aF!=0{bB=aG
bC=N
aH=O
bD=1
goto B
}
if 3<O{c=aa
goto b
}
cA=1
bB=aG
bC=N
aH=O+cA
bD=cA
goto B
q:dN= *_i64(a,uint32(h)+8)
*_i64(a,uint32(y)+8)=dN
dO= *_i64(a,uint32(h))
*_i64(a,uint32(y))=dO
c=1
goto b
j:c=0
goto b
aj:ds=int32(*_u8(a,uint32(l0)+1))
if ds!=58{goto j
}
cC=l0+1
goto ak
r:if V!=0{goto ap
}
if B==16{goto q
}
goto j
aq:B=u
V=u+h
goto r
k:if 14<uint32(u){goto j
}
dE=int32(uint32(U)>>8)
*_u8(a,uint32(n))=uint8(dE)
*_u8(a,uint32(n+1))=uint8(U)
B=u+2
V=ad
goto r
s:U=aY
ad=n
goto k
d:if 12<uint32(u){c=q
goto b
}
ac=0
dC=m.G0
bO=dC-16
*_u8(a,uint32(bO)+12)=uint8(ac)
cO=int32(*_u8(a,uint32(r)))
if cO==ac{x=ac
goto f
}
bP=r+1
cP=ac
S=ac
T=bO+12
aS=L
aT=cO
ar:if uint32((aT-48)&255)<=9{goto as
}
aW=0
if aS==aW{x=aW
goto f
}
if aT!=46{x=aW
goto f
}
if S==4{x=aW
goto f
}
bQ=0
*_u8(a,uint32(T)+1)=uint8(bQ)
bR=bQ
aX=S
bS=T+1
bT=bQ
C:cS=int32(*_u8(a,uint32(bP)))
if cS!=0{bP=bP+1
cP=bR
S=aX
T=bS
aS=bT
aT=cS
goto ar
}
if aX<4{x=0
goto f
}
dD= *_i32(a,uint32(bO)+12)
*_i32(a,uint32(n))=dD
x=1
f:if x==0{c=q
goto b
}
B=u+4
V=v
goto r
at:if cL!=46{c=k
goto b
}
q=k
r=ab
v=n
goto d
l:if 14<uint32(u){goto j
}
dB=int32(uint32(P)>>8)
*_u8(a,uint32(n))=uint8(dB)
*_u8(a,uint32(n+1))=uint8(P)
cM=u+2
cN=int32(*_u8(a,uint32(Q)))
if cN!=0{e=Q
bE=cN
u=cM
i=R
goto al
}
B=cM
V=R
goto r
am:if i!=0{c=k
goto b
}
aM=int32(*_u8(a,uint32(e)+1))
if aM==0{goto aq
}
ab=e+1
if uint32((aM-48)&255)<10{goto D
}
switch aM&255-46{case 0:q=k
r=ab
v=n
goto d
default:c=k
goto b
case 19,20,21,22,23,24,51,52,53,54,55,56:goto D
}
A:dt=int32(*_u8(a,uint32(cE)+uint32(_consts[156])))
bF=dt&15
aJ=int32(*_u8(a,uint32(e)+1))
if aJ==0{U=bF
ad=i
goto k
}
if uint32((aJ-48)&255)<10{goto au
}
cF=0
switch aJ&255-46{case 0:q=cF
r=e
v=i
goto d
default:c=cF
goto b
case 12:P=bF
Q=e+2
R=i
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
au:du=int32(*_u8(a,uint32(aJ)+uint32(_consts[156])))
bG=du&15|bF<<4
aK=int32(*_u8(a,uint32(e)+2))
if aK==0{U=bG
ad=i
goto k
}
if uint32((aK-48)&255)<10{goto av
}
cG=0
switch aK&255-46{case 0:q=cG
r=e
v=i
goto d
default:c=cG
goto b
case 12:P=bG
Q=e+3
R=i
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
av:dv=int32(*_u8(a,uint32(aK)+uint32(_consts[156])))
bH=dv&15|bG<<4
aL=int32(*_u8(a,uint32(e)+3))
if aL==0{U=bH
ad=i
goto k
}
if uint32((aL-48)&255)<10{goto aw
}
cH=0
switch aL&255-46{case 0:q=cH
r=e
v=i
goto d
default:c=cH
goto b
case 12:P=bH
Q=e+4
R=i
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
aw:dw=int32(*_u8(a,uint32(aL)+uint32(_consts[156])))
cI=dw&15|bH<<4
bI=int32(*_u8(a,uint32(e)+4))
if bI==0{U=cI
ad=i
goto k
}
bJ=0
if uint32((bI-48)&255)<10{c=bJ
goto b
}
cJ=bI&255
if cJ==58{goto ax
}
if cJ==46{q=bJ
r=e
v=i
goto d
}
c=bJ
goto b
ax:P=cI
Q=e+5
R=i
goto l
D:dx=int32(*_u8(a,uint32(aM)+uint32(_consts[156])))
bK=dx&15
aN=int32(*_u8(a,uint32(e)+2))
if aN==0{aY=bK
goto s
}
if uint32((aN-48)&255)<10{goto E
}
switch aN&255-46{case 0:q=k
r=ab
v=n
goto d
default:c=k
goto b
case 12:goto ay
case 19,20,21,22,23,24,51,52,53,54,55,56:goto E
}
t:P=aQ
Q=aR
R=n
goto l
ay:aQ=bK
aR=e+3
goto t
E:dy=int32(*_u8(a,uint32(aN)+uint32(_consts[156])))
bL=dy&15|bK<<4
aO=int32(*_u8(a,uint32(e)+3))
if aO==0{aY=bL
goto s
}
if uint32((aO-48)&255)<10{goto az
}
switch aO&255-46{case 0:q=k
r=ab
v=n
goto d
default:c=k
goto b
case 12:goto aA
case 19,20,21,22,23,24,51,52,53,54,55,56:}
az:dz=int32(*_u8(a,uint32(aO)+uint32(_consts[156])))
bM=dz&15|bL<<4
aP=int32(*_u8(a,uint32(e)+4))
if aP==0{aY=bM
goto s
}
if uint32((aP-48)&255)<10{goto F
}
switch aP&255-46{case 0:q=k
r=ab
v=n
goto d
default:c=k
goto b
case 12:goto aB
case 19,20,21,22,23,24,51,52,53,54,55,56:goto F
}
aA:aQ=bL
aR=e+4
goto t
F:dA=int32(*_u8(a,uint32(aP)+uint32(_consts[156])))
cK=dA&15|bM<<4
bN=int32(*_u8(a,uint32(e)+5))
if bN==0{aY=cK
goto s
}
if uint32((bN-48)&255)<10{c=k
goto b
}
cL=bN&255
if cL!=58{goto at
}
aQ=cK
aR=e+6
goto t
aB:aQ=bM
aR=e+5
goto t
as:aU=0
cQ=cP&255
if aS&base.B2i32(cQ==aU)!=0{x=aU
goto f
}
aV=aT+cQ*10-48
if 255<uint32(aV){x=aU
goto f
}
*_u8(a,uint32(T))=uint8(aV)
if aS!=0{bR=aV
aX=S
bS=T
bT=1
goto C
}
if 3<S{x=aU
goto f
}
cR=1
bR=aV
aX=S+cR
bS=T
bT=cR
goto C
ap:if B==16{goto j
}
bU=B+h-V
if bU<=0{goto q
}
cT=bU&3
bV=B+h
if uint32(V-bV)<=4294967292{goto aC
}
bX=1
aD:bY=h-bX+16
cZ=cT
a3=bV-bX
aE:dJ=int32(*_u8(a,uint32(a3)))
*_u8(a,uint32(bY))=uint8(dJ)
dK=0
*_u8(a,uint32(a3))=uint8(dK)
bZ=1
c0=cZ-bZ
if c0!=0{bY=bY-bZ
cZ=c0
a3=a3-bZ
goto aE
}
goto q
aC:aZ= -1
aF:a0=aZ+h
a1=aZ+(bV-4)
cU=4
cV=a1+cU
dF=int32(*_u8(a,uint32(cV)))
*_u8(a,uint32(a0+16))=uint8(dF)
a2=0
*_u8(a,uint32(cV))=uint8(a2)
cW=a1+3
dG=int32(*_u8(a,uint32(cW)))
*_u8(a,uint32(a0+15))=uint8(dG)
*_u8(a,uint32(cW))=uint8(a2)
cX=a1+2
dH=int32(*_u8(a,uint32(cX)))
*_u8(a,uint32(a0+14))=uint8(dH)
*_u8(a,uint32(cX))=uint8(a2)
cY=a1+1
dI=int32(*_u8(a,uint32(cY)))
*_u8(a,uint32(a0+13))=uint8(dI)
*_u8(a,uint32(cY))=uint8(a2)
bW=aZ-cU
if bU&2147483644+bW!= -1{aZ=bW
goto aF
}
if cT==0{goto q
}
bX=0-bW
goto aD
}
func Fn24381(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,c int32
b=0
d= *_i32(a,uint32(l0)+4)
e=int32(*_u8(a,uint32(d)+17))
if e&1==b{c=b
goto a
}
f=int32(*_u8(a,uint32(l0)+17))
if f&1!=0{c=b
goto a
}
g=Fn24334(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i=Fn24996(m,l1,l2,g,2,1)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c=i
a:return c
b:return 0
}
func Fn24415(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,f,i,j,k,g,h,d int32
b=0
if l0==b{d=b
}else{e= *_i32(a,uint32(l0))
if e==0{d=b
}else{c=e
f=b
for{i= *_i32(a,uint32(c)+4)
j= *_i32(a,uint32(i)+100)
k=Fn37990(m,l1,j)
a=m.M
g=f+base.B2i32(k==0)
h= *_i32(a,uint32(c)+12)
if h!=0{c=h
f=g
continue
}
break
break
}
d=g
}
}
return d
}
func Fn24446(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+4)
if int32(uint32(c)>>5)&1==0{goto a
}
b= *_i32(a,uint32(l0)+40)
if b==0{goto a
}
d= *_i32(a,uint32(l0)+48)
m.T0[b].(func(*base.Module,int32,int32,int32,int32))(m,l1,5,2,d)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
a:return
b:return
c:return
}
func Fn24448(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+4)
if int32(uint32(c)>>5)&1==0{goto a
}
b= *_i32(a,uint32(l0)+44)
if b==0{goto a
}
d= *_i32(a,uint32(l0)+48)
m.T0[b].(func(*base.Module,int32,int32,int32))(m,l1,5,d)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
a:return
b:return
c:return
}
func Fn24449(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,c,e,f int32
b= *_i32(a,uint32(l0)+40)
if b==0{goto b
}
d= *_i32(a,uint32(b)+4)
if int32(uint32(d)>>(uint(l1)%32))&1==0{goto a
}
c= *_i32(a,uint32(b)+44)
if c==0{goto a
}
e= *_i32(a,uint32(b)+48)
m.T0[c].(func(*base.Module,int32,int32,int32))(m,l0,l1,e)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
a:return
b:return
c:return
}
func Fn24522(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var b,c,d,e,f,a int32
b=Fn37997(m,l1)
c=Fn24532(m,l0+96,l1,b+1,l2,l3)
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
e=Fn37997(m,l1)
m.T0[l3].(func(*base.Module,int32,int32,int32))(m,l1,e+1,l2)
f=m.ExcPending
if f!=0{goto a
}
a=27
c:return a
a:return 0
b:a=0
goto c
}
func Fn24562(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,j,d,h,k,f,g,i int32
var c int64
b=Fn38022(m,5040)
a=m.M
if b!=0{e=0
*_i32(a,uint32(b)+92)=e
*_i32(a,uint32(b)+36)=e
*_i32(a,uint32(b)+32)=16653
*_i32(a,uint32(b)+28)=16654
Fn803(m,b+8)
a=m.M
c=0
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+260)=c
*_i64(a,uint32(b)+48)=c
*_i32(a,uint32(b)+100)=e
*_i64(a,uint32(b)+596)=c
*_i64(a,uint32(b)+64)=c
*_i32(a,uint32(b)+252)=e
*_i64(a,uint32(b)+140)=c
*_i64(a,uint32(b)+156)=c
*_i64(a,uint32(b)+116)=c
*_i64(a,uint32(b)+124)=c
*_i32(a,uint32(b)+584)=e
*_i64(a,uint32(b)+576)=c
*_i64(a,uint32(b)+568)=c
*_i64(a,uint32(b)+560)=c
*_i32(a,uint32(b)+60)=e
*_i64(a,uint32(b)+76)=64424509456
*_i64(a,uint32(b)+84)=17179869195
j= *_i32(a,uint32(b)+588)
*_i32(a,uint32(b)+588)=j&-4096|16
*_i32(a,uint32(b)+608)=e
*_i32(a,uint32(b)+268)=63
*_i64(a,uint32(b)+172)=c
*_i32(a,uint32(b)+72)=e
d=Fn38022(m,740)
a=m.M
if d!=0{h=0
base.MemoryFill(m,d,h,int32(740))
*_u8(a,uint32(d)+716)=uint8(h)
k=1
*_u8(a,uint32(d)+192)=uint8(k)
*_i32(a,uint32(d)+196)=24654496
*_i32(a,uint32(d)+736)=h
*_i32(a,uint32(d)+732)=16653
*_i32(a,uint32(d)+728)=16654
*_i32(a,uint32(d)+452)=24778156
f=d
}else{f=0
}
*_i32(a,uint32(b)+604)=f
if f!=0{*_i32(a,uint32(b)+552)=0
*_i64(a,uint32(b)+544)=0
}else{}
if f!=0{g=b
}else{Fn38023(m,b)
a=m.M
g=0
}
}else{g=0
}
*_i32(a,uint32(l1)+uint32(_consts[157]))=g
if g!=0{i=0
}else{i=27
}
return i
}
func Fn24614(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,c,d,l,n,b,o,f,g,h,p,q,i,e,r int32
j= *_i32(a,uint32(l2)+8)
k= *_i32(a,uint32(l1)+4)
c=0
d=Fn25435(m,l0,base.I64_extend_i32_s(k))
a=m.M
if d==c{b=c
goto b
}
l=int32(*_u8(a,uint32(d)+92))
if l&2!=0{b=c
goto b
}
n= *_i32(a,uint32(d)+44)
b=n
b:if b==0{goto a
}
o=int32(*_u8(a,uint32(l1)+8))
if o!=1{goto a
}
f=j+104
g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(f))
if h==0{goto a
}
p= *_i32(a,uint32(f)+8)
q=base.I32_rem_u_s(g,p)
i=h+q<<2
c:e= *_i32(a,uint32(i))
if e==0{goto a
}
r= *_i32(a,uint32(e)+8)
if g!=r{i=e
goto c
}
a:return 0
}
func Fn24687(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+16)
f= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{return
}
*_i32(a,uint32(l0)+16)=0
h=m.G0
m.G0=h+32
return
}
}
func Fn24776(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l2!=0{goto b
}
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:Fn24995(m,l2)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
f= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[f].(func(*base.Module,int32))(m,l2)
a=m.M
g=m.ExcPending
if g==0{goto c
}
d:return
}
func Fn24782(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
Fn25170(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn24798(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,o,p,c,q,r,g,h,i,j,k,l,s,t,n,u int32
var v,w,x,b,f,d int32
e=0
if l0==l1{goto d
}
if l0==0{d=e
goto b
}
if l1==0{d=e
goto b
}
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(l1))
if o!=p{d=e
goto b
}
c=0
if l0==l1{goto e
}
if l0==0{b=c
goto a
}
if l1==0{b=c
goto a
}
q=int32(*_u16(a,uint32(l0)+20))
r=int32(*_u16(a,uint32(l1)+20))
if q!=r{b=c
goto a
}
g=int32(*_u8(a,uint32(l0)+22))
h=1
i=g&h
j=int32(*_u8(a,uint32(l1)+22))
if i!=j&h{b=c
goto a
}
if(g^j)&6!=0{b=c
goto a
}
k= *_i32(a,uint32(l1)+4)
l= *_i32(a,uint32(l0)+4)
if i==0{goto f
}
t=Fn37990(m,l,k)
a=m.M
if t!=0{b=c
goto a
}
g:n= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(l1)+16)
if n!=u{b=c
goto a
}
if n!=0{goto h
}
v= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(l1)+8)
x=Fn25109(m,v,w)
a=m.M
b=base.B2i32(x!=0)
a:f=b
c:d=f
b:return d
d:return 1
e:f=1
goto c
f:s=Fn25109(m,l,k)
a=m.M
if s!=0{goto g
}
b=c
goto a
h:f=1
goto c
}
func Fn24807(m*base.Module,l0 int32,l1 int64){a:=m.M
var b,c,d,e int32
if 0<=l1{*_i64(a,uint32(l0)+1128)=l1
b=int32(*_u8(a,uint32(l0)+1564))
c=b|2
*_u8(a,uint32(l0)+1564)=uint8(c)
return
}
*_i64(a,uint32(l0)+1128)=0
d=int32(*_u8(a,uint32(l0)+1564))
e=d& -3
*_u8(a,uint32(l0)+1564)=uint8(e)
return
}
func Fn24808(m*base.Module,l0 int32,l1 int64){a:=m.M
var b,c,d,e int32
if 0<=l1{*_i64(a,uint32(l0)+1232)=l1
b=int32(*_u8(a,uint32(l0)+1564))
c=b|4
*_u8(a,uint32(l0)+1564)=uint8(c)
return
}
*_i64(a,uint32(l0)+1232)=0
d=int32(*_u8(a,uint32(l0)+1564))
e=d& -5
*_u8(a,uint32(l0)+1564)=uint8(e)
return
}
func Fn24857(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c,f,g,h int32
d= *_i32(a,uint32(l0)+16)
b=Fn25192(m,d,8746198)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
c=0
f=Fn24830(m,l0,b,c,c)
a=m.M
g=m.ExcPending
if g==0{h=int32(*_u8(a,uint32(b)+152))
*_u8(a,uint32(l1))=uint8(base.B2i32(h==0))
return f
}
a:return 0
b:return 2
}
func Fn24921(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,h,b,f,i,j,k,c,d,l,n,g,o,p int32
e=Fn24524(m,l0,8398516)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if e!=0{goto c
}
d:return
b:return
c:b=e+16
f= *_i32(a,uint32(b)+4)
if uint32(f)<=uint32(l1){goto e
}
c=f-l1
d= *_i32(a,uint32(b)+4)
if uint32(d)<uint32(c){goto a
}
if c==d{goto a
}
if c==0{goto f
}
if c!=0{goto g
}
h: *_i32(a,uint32(b)+4)=c
o= *_i32(a,uint32(b))
p=0
*_u8(a,uint32(o+c))=uint8(p)
a:goto d
e:i= *_i32(a,uint32(b)+4)
if i!=0{goto i
}
j: *_i32(a,uint32(b)+4)=0
return
i:j= *_i32(a,uint32(b))
k=0
*_u8(a,uint32(j))=uint8(k)
goto j
f:if d!=0{goto k
}
l: *_i32(a,uint32(b)+4)=0
goto a
k:l= *_i32(a,uint32(b))
n=0
*_u8(a,uint32(l))=uint8(n)
goto l
g:g= *_i32(a,uint32(b))
base.MemoryCopy(m,g,g+(d-c),c)
goto h
}
func Fn24938(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c,f,g,h int32
d= *_i32(a,uint32(l0)+16)
b=Fn25192(m,d,8746280)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
c=0
f=Fn24830(m,l0,b,c,c)
a=m.M
g=m.ExcPending
if g==0{h= *_i32(a,uint32(b)+88)
*_u8(a,uint32(l1))=uint8(base.B2i32(h==0))
return f
}
a:return 0
b:return 2
}
func Fn24978(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
Fn25153(m,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[f].(func(*base.Module,int32))(m,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn25064(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=Fn17984(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0))=b
if b==0{goto b
}
e=Fn17991(m,b,24236444)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto c
}
g= *_i32(a,uint32(l0))
Fn17985(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=2
d:return c
a:return 0
b:return 27
c:c=0
goto d
}
func Fn25136(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l0)+348)
*_i32(a,uint32(l0)+1936)=c
d= *_i32(a,uint32(l0)+296)
*_i32(a,uint32(l0)+1940)=d
e= *_i32(a,uint32(l0)+2164)
f=int32(*_u8(a,uint32(l0)+2163))
if f==4{b=65536
}else{b=0
}
*_i32(a,uint32(l0)+2164)=e&-65537|b
return
}
func Fn25190(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var b,c,d,e,f,a int32
b=Fn37997(m,l1)
c=Fn24532(m,l0+44,l1,b+1,l2,l3)
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
e=Fn37997(m,l1)
m.T0[l3].(func(*base.Module,int32,int32,int32))(m,l1,e+1,l2)
f=m.ExcPending
if f!=0{goto a
}
a=27
c:return a
a:return 0
b:a=0
goto c
}
func Fn25282(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f,g int32
c=m.G0
a=c-16
m.G0=a
d=Fn18779(m,6)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=d
*(*int32)(unsafe.Add(b,uint32(a)))=9256246
f=Fn24725(m,l0,l1,8609615,a)
b=m.M
g=m.ExcPending
if g==0{m.G0=a+16
return f
}
a:return 0
}
func Fn25305(m*base.Module)int32{a:=m.M
var e,c,f,d,g,h,b int32
e=int32(*(*uint8)(unsafe.Add(a,_consts[159])))
if e!=0{b=1
goto a
}
c=1
*(*uint8)(unsafe.Add(a,_consts[159]))=uint8(c)
f= *(*int32)(unsafe.Add(a,_consts[160]))
d= *_i32(a,uint32(f)+16)
if d==0{b=c
goto a
}
g=m.T0[d].(func(*base.Module)int32)(m)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
b=g
a:return b
b:return 0
}
func Fn25359(m*base.Module)int32{a:=m.M
var d,b,e,c,f,g int32
_,_=d,f
d=28167996
b= *(*int32)(unsafe.Add(a,_consts[161]))
if b!=0{c=b
}else{e= *(*int32)(unsafe.Add(a,_consts[161]))
c=e
}
*(*int32)(unsafe.Add(a,_consts[161]))=c+1
f=28168000
g= *(*int32)(unsafe.Add(a,_consts[162]))
*(*int32)(unsafe.Add(a,_consts[162]))=g
return 0
}
func Fn25361(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
_=e
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e=Fn25378(m,l2,0,1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[g].(func(*base.Module,int32))(m,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn25379(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c int32
d= *_i32(a,uint32(l1)+36)
e=int32(*_u8(a,uint32(d)+8))
if e&48==0{goto a
}
b=Fn25192(m,l1,8746260)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if b==0{goto a
}
c= *_i32(a,uint32(b)+52)
if c==0{goto a
}
*_i32(a,uint32(c))=l0
a:return
b:return
}
func Fn25396(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var f,a,b,g,c,d int32
f=m.G0
a=f-16
m.G0=a
*(*int32)(unsafe.Add(e,uint32(a)+12))=l2
b=Fn24726(m,l0,l1,l2)
e=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+16
if b==2{c=100
}else{c=27
}
if b!=0{d=c
}else{d=0
}
return d
}
func Fn25406(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
_=f
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l0!=0{goto b
}
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e= *(*int32)(unsafe.Add(a,_consts[163]))
f=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,l1)
a=m.M
g=m.ExcPending
if g==0{goto c
}
return
}
func Fn25420(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c int32
b= *_i32(a,uint32(l0))
d=int32(*_u8(a,uint32(b)))
switch d-10{case 0,3: *_i32(a,uint32(l0))=b+1
c=0
default:c=6
}
return c
}
func Fn25422(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,f,j,k,l,g,b,h,c,n,i,o,p,d,e,q int32
var r,v,s,w,t int32
if l1!=0{goto b
}
w= *_i32(a,uint32(l0)+4)
t=base.B2i32(w!=0)
c:return t
b:u= *_i32(a,uint32(l0)+4)
f=Fn37997(m,l1)
a=m.M
if u!=f{t=0
goto c
}
j= *_i32(a,uint32(l0))
if f==0{goto d
}
k=int32(*_u8(a,uint32(j)))
if k==0{goto e
}
l=1
g=j+l
b=l1
h=f-l
c=k
f:n=int32(*_u8(a,uint32(b)))
if c!=n{d=b
e=c
goto a
}
if n==0{d=b
e=c
goto a
}
if h==0{d=b
e=c
goto a
}
i=1
o=b+i
p=int32(*_u8(a,uint32(g)))
if p!=0{g=g+i
b=o
h=h-i
c=p
goto f
}
d=o
e=0
a:q=d
r=e
g:v=int32(*_u8(a,uint32(q)))
s=r-v
h:return base.B2i32(s==0)
d:s=0
goto h
e:q=l1
r=0
goto g
}
func Fn25436(m*base.Module,l0 int32){b:=m.M
var a int32
a=24610599
*(*int32)(unsafe.Add(b,uint32(l0)+16))=a
*(*int32)(unsafe.Add(b,uint32(l0)+12))=a
*(*int32)(unsafe.Add(b,uint32(l0)+8))=a
*(*int32)(unsafe.Add(b,uint32(l0)+4))=a
*(*int32)(unsafe.Add(b,uint32(l0)))=a
return
}
func Fn25438(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
*_i32(a,uint32(l0)+16)=l1
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0)+12)=l1
*_i32(a,uint32(l0)+8)=l1
*_i32(a,uint32(l0))=l1
if l2!=0{*_i32(a,uint32(l0)+4)=l1+l2
}else{}
return
}
func Fn25463(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
if b!=0{*_i32(a,uint32(b)+88)=l1
}else{*_i32(a,uint32(l0))=l1
}
*_i32(a,uint32(l0)+4)=l1
c= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=c+1
return
}
func Fn25522(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,w,g,h,i,x,j,y,k,b,z,A,l,n,o,B int32
var c,C,p,q,r,d int32
var s,D,t,e,u,v,E int64
f= -1
s=base.I64_extend_i32_s(l1)
w= *_i32(a,uint32(l0)+24)
if w==0{goto a
}
g= *_i32(a,uint32(l0)+4)
D= *_i64(a,uint32(l0)+16)
t=D^s
e=33
u=(int64(uint64(t)>>(uint(e)%64))^t)* -49064778989728563
v=(int64(uint64(u)>>(uint(e)%64))^u)* -4265267296055464877
h= *_i32(a,uint32(l0)+28)
i=base.I32_wrap_i64(int64(uint64(int64(uint64(v)>>(uint(e)%64))^v)>>(uint(base.I64_extend_i32_u(64-h))%64)))
x= *_i32(a,uint32(g+i<<2))
if x==0{goto a
}
j= -1
y= *_i32(a,uint32(l0))
k=1
b=i
c:E= *_i64(a,uint32(y+b<<3))
if s==E{goto d
}
l=1
n=k+l
o=(b+l)&int32(int64(j<<(uint(h)%32))^int64(j))
B= *_i32(a,uint32(g+o<<2))
if uint32(n)<=uint32(B){k=n
b=o
goto c
}
a:c=0
e:if c==0{d=f
goto b
}
C=int32(*_u8(a,uint32(c)+92))
if C&2!=0{d=f
goto b
}
p= *_i32(a,uint32(c)+64)
q=0
if q<p{goto f
}
r=q
g:d=r
b:return d
d:z= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(z+b<<2))
c=A
goto e
f:r=p
goto g
}
func Fn25524(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,w,g,h,i,x,j,y,k,b,z,A,l,n,o,B int32
var c,C,p,q,r,d int32
var s,D,t,e,u,v,E int64
f= -1
s=base.I64_extend_i32_s(l1)
w= *_i32(a,uint32(l0)+24)
if w==0{goto a
}
g= *_i32(a,uint32(l0)+4)
D= *_i64(a,uint32(l0)+16)
t=D^s
e=33
u=(int64(uint64(t)>>(uint(e)%64))^t)* -49064778989728563
v=(int64(uint64(u)>>(uint(e)%64))^u)* -4265267296055464877
h= *_i32(a,uint32(l0)+28)
i=base.I32_wrap_i64(int64(uint64(int64(uint64(v)>>(uint(e)%64))^v)>>(uint(base.I64_extend_i32_u(64-h))%64)))
x= *_i32(a,uint32(g+i<<2))
if x==0{goto a
}
j= -1
y= *_i32(a,uint32(l0))
k=1
b=i
c:E= *_i64(a,uint32(y+b<<3))
if s==E{goto d
}
l=1
n=k+l
o=(b+l)&int32(int64(j<<(uint(h)%32))^int64(j))
B= *_i32(a,uint32(g+o<<2))
if uint32(n)<=uint32(B){k=n
b=o
goto c
}
a:c=0
e:if c==0{d=f
goto b
}
C=int32(*_u8(a,uint32(c)+92))
if C&2!=0{d=f
goto b
}
p= *_i32(a,uint32(c)+60)
q=0
if q<p{goto f
}
r=q
g:d=r
b:return d
d:z= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(z+b<<2))
c=A
goto e
f:r=p
goto g
}
func Fn25573(m*base.Module,l0 int32)int32{b:=m.M
var c,e,a int32
var d,f int64
c= -1
e=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+89)))
if e&64!=0{a=c
goto a
}
d= *(*int64)(unsafe.Add(b,uint32(l0)+8))
if d!= -1{goto c
}
b:a=0
a:return a
c:f= *(*int64)(unsafe.Add(b,uint32(l0)+16))
if d!=f{a=c
goto a
}
goto b
goto b
}
func Fn25716(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{e:=m.M
var c,f,d,b,a int32
c=Fn14035(m,l0,l1,l2,l3)
e=m.M
f=m.ExcPending
if f!=0{return 0
}
if 0<=c{a=c
}else{d= -6
b= *(*int32)(unsafe.Add(e,_consts[118]))
if b==6{a=d
}else{if b==27{a=d
}else{a=0-b
}
}
}
return a
}
func Fn25723(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
*_i32(a,uint32(l1))=0
*_i32(a,uint32(l1)+8)=l0
b= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(l1)+4)=b
if b!=0{*_i32(a,uint32(b))=l1
return
}
*_i32(a,uint32(l0)+4)=l1
return
}
func Fn25784(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,c,d,e,a int32
if l0!=0{goto b
}
a=0
c:return a
b:if l2==0{goto a
}
b=base.I32_div_u_s(int32(-1),l2)
if uint32(l1)<uint32(b){goto a
}
Fn25808(m,l0,9556752)
c=m.ExcPending
if c!=0{goto d
}
return 0
a:d=Fn25829(m,l0,l1*l2)
e=m.ExcPending
if e==0{a=d
goto c
}
d:return 0
}
func Fn25794(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,c int32
d= *_i32(a,uint32(l0)+256)
if d==0{b=l1+7
if uint32(b)<=9{e= *_i32(a,uint32(b<<2)+uint32(_consts[164]))
c=e
}else{c=8984415
}
*_i32(a,uint32(l0)+256)=c
}else{}
return
}
func Fn25809(m*base.Module,l0 int32){b:=m.M
var d,a,c,e,f,g,h int32
_,_=e,g
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l0
c= *(*int32)(unsafe.Add(b,_consts[165]))
e=Fn37939(m,c,8626059,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn37942(m,10,c)
b=m.M
h=m.ExcPending
if h==0{m.G0=a+16
return
}
a:return
}
func Fn25814(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f int32
c=int32(*_u8(a,uint32(l0)+222))
if c&32!=0{goto b
}
Fn25806(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+180)
if b!=0{goto c
}
Fn25809(m,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return
c:m.T0[b].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn25888(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c int32
b=l4
if l0==0{}else{if l1==0{}else{*_u8(a,uint32(l1)+160)=uint8(b)
*_i32(a,uint32(l1)+156)=l3
*_i32(a,uint32(l1)+152)=l2
c= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=c|128
}
}
return
}
func Fn26020(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,c,f,g,d int32
e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
a=e-l1
if 8<=uint32(a){c=8
f= *(*int32)(unsafe.Add(b,uint32(l0)))
g= *(*int32)(unsafe.Add(b,uint32(f)))
*(*int32)(unsafe.Add(b,uint32(g+l1)))=int32(uint32((a^base.I32_rotr(a,int32(16)))&-16711936)>>(uint(c)%32))^base.I32_rotr(a,c)
d=0
}else{d=29
}
return d
}
func Fn26036(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,d,s,t,c,n,g,o,p,u,v,w,h,x,y,b int32
var z,A,e,i,j,B,C,q,D,f,E,r,k,F int32
l=0
d= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(l0)+12)
if d==s{goto d
}
h=d
e: *_i32(a,uint32(l0)+8)=h+1
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+4)
b=x+y*h
a:if b==0{goto f
}
if l2!=0{goto g
}
D= *_i32(a,uint32(b))
Fn38023(m,D)
a=m.M
*_i64(a,uint32(b))=0
h:f=0
b:if f!=0{goto i
}
*_i32(a,uint32(b)+8)=l3
return 0
d:t= *_i32(a,uint32(l0)+4)
c=t*d
if c|d<0{b=l
goto a
}
n= *_i32(a,uint32(l0))
g=Fn25953(m,c<<1)
a=m.M
if g==0{b=l
goto a
}
*_i32(a,uint32(l0))=g
o=0
p=base.B2i32(c==o)
if p==o{goto j
}
k:if p==0{goto l
}
m:v= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=v<<1
Fn38023(m,n)
a=m.M
w= *_i32(a,uint32(l0)+8)
h=w
goto e
j:base.MemoryFill(m,c+g,int32(0),c)
goto k
l:u= *_i32(a,uint32(l0))
base.MemoryCopy(m,u,n,c)
goto m
f:return 26
g:z= *_i32(a,uint32(b)+4)
if l2==z{goto n
}
e=Fn25953(m,l2)
a=m.M
if e==0{goto o
}
i= *_i32(a,uint32(b)+4)
if i==0{goto c
}
if uint32(i)<uint32(l2){goto p
}
j=l2
q:if j==0{goto c
}
B= *_i32(a,uint32(b))
base.MemoryCopy(m,e,B,j)
c:C= *_i32(a,uint32(b))
Fn38023(m,C)
a=m.M
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=e
q=e
r:if l2==0{goto h
}
base.MemoryCopy(m,q,l1,l2)
f=0
goto b
n:A= *_i32(a,uint32(b))
q=A
goto r
o:f=26
goto b
p:j=i
goto q
i:E= *_i32(a,uint32(l0)+8)
r=E-1
*_i32(a,uint32(l0)+8)=r
k= *_i32(a,uint32(l0)+4)
if k!=0{goto s
}
t:return f
s:F= *_i32(a,uint32(l0))
base.MemoryFill(m,F+k*r,int32(0),k)
goto t
}
func Fn26097(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=l1
if l2!=0{goto a
}
b:return
a: *_i32(a,uint32(l0)+4)=1
b=Fn37964(m,l0+8,199,l2,l3)
a=m.M
c=m.ExcPending
if c==0{d=0
*_u8(a,uint32(l0)+207)=uint8(d)
goto b
}
return
}
func Fn26103(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,d,c int32
a= *(*int32)(unsafe.Add(b,uint32(l0)))
d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if uint32(a)<uint32(d){*(*int32)(unsafe.Add(b,uint32(l0)))=a+1
c=168
base.MemoryCopy(m,l0+a*c+8,l1,c)
}else{}
return
}
func Fn26105(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f int32
if l0==0{}else{if l0==0{}else{c= *_i32(a,uint32(l0)+120)
if c==0{}else{Fn26107(m,c)
a=m.M
*_i32(a,uint32(l0)+120)=0
}
}
b= *_i32(a,uint32(l0)+108)
if b==0{}else{d= *_i32(a,uint32(l0)+112)
if d==0{}else{if b!=0{e= *_i32(a,uint32(b-4))
Fn38023(m,e)
a=m.M
}else{}
}
}
f= *_i32(a,uint32(l0)+116)
if f==0{}else{Fn38023(m,l0)
a=m.M
}
}
return
}
func Fn26113(m*base.Module,l0 int32,l1 int32)int32{var c,a,b int32
if l0!=0{goto b
}
c:a=l0*l1
b=Fn26111(m,8,a)
if b==0{goto a
}
if a!=0{goto d
}
e:return b
a:return 0
b:c=base.I32_div_u_s(int32(2147418101),l0)
if uint32(c)<uint32(l1){goto a
}
goto c
d:base.MemoryFill(m,b,int32(0),a)
goto e
}
func Fn26155(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var d,b,a,c,f,g int32
d=0
b=l0
a=d
c=d
for{if a==16{break
}
f=int32(*(*int16)(unsafe.Add(e,uint32(l1+a))))
g=int32(*(*uint16)(unsafe.Add(e,uint32(b))))
b=b+256
a=a+2
c=f*g+c
continue
break
}
return c
}
func Fn26157(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){g:=m.M
var d,e,a,b,c,h,f int32
d=0
if d<l2{e=l2
}else{e=d
}
a=l0
b=e
c=l3
for{if b!=0{h=int32(*(*uint8)(unsafe.Add(g,uint32(a))))
*(*uint8)(unsafe.Add(g,uint32(c)))=uint8(h)
f=1
a=a+l1
b=b-f
c=c+f
continue
}
break
break
}
return
}
func Fn26158(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){g:=m.M
var d,e,a,b,c,h,f int32
d=0
if d<l2{e=l2
}else{e=d
}
a=l0
b=e
c=l3
for{if b!=0{h=int32(*(*uint8)(unsafe.Add(g,uint32(c))))
*(*uint8)(unsafe.Add(g,uint32(a)))=uint8(h)
f=1
a=a+l1
b=b-f
c=c+f
continue
}
break
break
}
return
}
func Fn26170(m*base.Module,l0 int32,l1 int32){f:=m.M
var g,a,c,d,b,e int32
if l1!=8{g=base.I32_div_s(l1,int32(2))
a= *(*int32)(unsafe.Add(f,uint32(l0)))
c=base.I32_div_s(g+a<<3,l1)
d=16
if d<=a{b=d
}else{b=a
}
if b<c{e=c
}else{e=b
}
*(*int32)(unsafe.Add(f,uint32(l0)))=e
}else{}
return
}
func Fn26230(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
var c int64
b=0
base.MemoryFill(m,l0,b,int32(4096))
*_i32(a,uint32(l0)+uint32(_consts[166]))=b
*_i32(a,uint32(l0)+uint32(_consts[167]))=b
*_u8(a,uint32(l0)+uint32(_consts[168]))=uint8(b)
*_u16(a,uint32(l0)+uint32(_consts[169]))=uint16(b)
c= *_i64(a,uint32(l1)+96)
*_i64(a,uint32(l0)+uint32(_consts[170]))=c
return
}
func Fn26407(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c int32
var d,e int64
a=l0
c=8
for{if c!=0{d= *(*int64)(unsafe.Add(b,uint32(l2)+8))
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
e= *(*int64)(unsafe.Add(b,uint32(l2)))
*(*int64)(unsafe.Add(b,uint32(a)))=e
a=a+l1<<1
c=c-1
continue
}
break
break
}
return
}
func Fn26426(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c int32
var d,e int64
a=l0
c=4
for{if c!=0{d= *(*int64)(unsafe.Add(b,uint32(l2)+8))
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
e= *(*int64)(unsafe.Add(b,uint32(l2)))
*(*int64)(unsafe.Add(b,uint32(a)))=e
a=a+l1<<1
c=c-1
continue
}
break
break
}
return
}
func Fn26427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c int32
var d,e int64
a=l0
c=16
for{if c!=0{d= *(*int64)(unsafe.Add(b,uint32(l2)+8))
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
e= *(*int64)(unsafe.Add(b,uint32(l2)))
*(*int64)(unsafe.Add(b,uint32(a)))=e
a=a+l1<<1
c=c-1
continue
}
break
break
}
return
}
func Fn26435(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c int32
var d,e int64
a=l0
c=32
for{if c!=0{d= *(*int64)(unsafe.Add(b,uint32(l2)+8))
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
e= *(*int64)(unsafe.Add(b,uint32(l2)))
*(*int64)(unsafe.Add(b,uint32(a)))=e
a=a+l1<<1
c=c-1
continue
}
break
break
}
return
}
func Fn26439(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var b,a,d int32
b=l0
a=0
for{if base.B2i32(a==4)==0{d=int32(*(*uint8)(unsafe.Add(c,uint32(a+l3))))
*(*int32)(unsafe.Add(c,uint32(b)))=d*16843009
b=b+l1
a=a+1
continue
}
break
break
}
return
}
func Fn26440(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var b,a int32
var d int64
b=l0
a=0
for{if base.B2i32(a==8)==0{d=int64(*(*uint8)(unsafe.Add(c,uint32(a+l3))))
*(*int64)(unsafe.Add(c,uint32(b)))=d*72340172838076673
b=b+l1
a=a+1
continue
}
break
break
}
return
}
func Fn26450(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var b,a,d int32
b=l0
a=0
for{if base.B2i32(a==8)==0{d=int32(*(*uint8)(unsafe.Add(c,uint32(a+l3))))
*(*int32)(unsafe.Add(c,uint32(b)))=d*16843009
b=b+l1
a=a+1
continue
}
break
break
}
return
}
func Fn26451(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var b,a int32
var d int64
b=l0
a=0
for{if base.B2i32(a==4)==0{d=int64(*(*uint8)(unsafe.Add(c,uint32(a+l3))))
*(*int64)(unsafe.Add(c,uint32(b)))=d*72340172838076673
b=b+l1
a=a+1
continue
}
break
break
}
return
}
func Fn26452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var b,a int32
var d int64
b=l0
a=0
for{if base.B2i32(a==16)==0{d=int64(*(*uint8)(unsafe.Add(c,uint32(a+l3))))
*(*int64)(unsafe.Add(c,uint32(b)))=d*72340172838076673
b=b+l1
a=a+1
continue
}
break
break
}
return
}
func Fn26458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var b,a,d int32
b=l0
a=0
for{if base.B2i32(a==16)==0{d=int32(*(*uint8)(unsafe.Add(c,uint32(a+l3))))
*(*int32)(unsafe.Add(c,uint32(b)))=d*16843009
b=b+l1
a=a+1
continue
}
break
break
}
return
}
func Fn26460(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var b,a int32
var d int64
b=l0
a=0
for{if base.B2i32(a==32)==0{d=int64(*(*uint8)(unsafe.Add(c,uint32(a+l3))))
*(*int64)(unsafe.Add(c,uint32(b)))=d*72340172838076673
b=b+l1
a=a+1
continue
}
break
break
}
return
}
func Fn26782(m*base.Module,l0 int32)int32{e:=m.M
var b,c,d,a int32
b=0
c= *(*int32)(unsafe.Add(e,uint32(l0)))
if c== -1{a=b
}else{d= *(*int32)(unsafe.Add(e,uint32(l0)+4))
if d== -1{a=b
}else{if c!=16384{a=1
}else{a=base.B2i32(d!=16384)
}
}
}
return a
}
func Fn26785(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b=int32(*_u8(a,uint32(l0)+7))
if b==2{c= *_i32(a,uint32(l1<<4)+uint32(_consts[171]))
d=int32(*_i8(a,uint32(l0)+5))
e=int32(*_i8(a,uint32(l0)+4))
f= *_i32(a,uint32(c+d<<6+e<<2))
return f+24798208
}
g= *_i32(a,uint32(l0))
return g
}
func Fn26805(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
if 7<uint32((l1-1)&255){goto a
}
a= *(*int32)(unsafe.Add(b,uint32(l0+l1<<2+216)))
if a!= -1{return l0+a<<4+268
}
a:return 0
}
func Fn26819(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,b int32
a=1
b=3
return 0-base.B2i32(uint32(l1-l2+a)<uint32(b))&base.B2i32(uint32(l4-l3+a)<uint32(b))&base.B2i32(uint32(l0-l2+a)<uint32(b))&base.B2i32(uint32(l5-l3+a)<uint32(b))
}
func Fn26882(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d,e int32
a=l1>>6
if a!=0{b=base.I32_clz(a)
if 12<=uint32(b^28){c=16
}else{c=35-b
}
d=c
}else{d=4
}
if l1!=0{e=(l0*d+8)>>4
}else{e=0
}
return e
}
func Fn26886(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var A,B,b,c,r,s,t,u,d,e,f,g,h,i,C,v int32
var j,w,x,y,k,l,n,o,p,q,D,z int32
A= *_i32(a,uint32(l0)+uint32(_consts[172]))
B=int32(*_u8(a,uint32(A)+76))
if B!=0{b=0
c=1
if b<l7{r=l7
}else{r=b
}
s=0
if s<l8{t=l8
}else{t=s
}
u=1
d=l1
e=l3<<(uint(c)%32)+l4*l6<<(uint(c)%32)+l5<<(uint(c)%32)
f=b
for{if f==r{break
}
g=e
h=t
i=d
for{if h!=0{C=int32(*_u16(a,uint32(g)))
*_u16(a,uint32(i))=uint16(C)
v=2
g=g+v
h=h-1
i=i+v
continue
}
break
break
}
d=d+l2<<(uint(u)%32)
e=e+l6<<(uint(u)%32)
f=f+1
continue
break
}
return
}
j=0
if j<l7{w=l7
}else{w=j
}
x=0
if x<l8{y=l8
}else{y=x
}
k=l1
l=l3+l4*l6+l5
n=j
for{if n==w{break
}
o=l
p=y
q=k
for{if p!=0{D=int32(*_u8(a,uint32(o)))
*_u16(a,uint32(q))=uint16(D)
z=1
o=o+z
p=p-z
q=q+2
continue
}
break
break
}
k=k+l2<<1
l=l+l6
n=n+1
continue
break
}
return
}
func Fn26902(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,h,i,d,b int32
c=0
e=int32(*_u8(a,uint32(l0)))
if e&253!=0{b=c
}else{f=int32(*_u8(a,uint32(l0)+443))
if f!=1{b=c
}else{g=int32(*_u8(a,uint32(l0)+444))
if g==0{b=c
}else{h= *_i32(a,uint32(l0)+uint32(_consts[172]))
i=int32(*_u8(a,uint32(h)+28))
if i==15{d=2
}else{d=4
}
b=d
}
}
}
return b
}
func Fn26912(m*base.Module,l0 int32)int32{var a,c,d,e,f,b int32
a=0
b:if a==32{goto c
}
c=Fn26909(m,l0)
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto d
}
e=Fn26910(m,l0,a)
f=m.ExcPending
if f!=0{goto a
}
b= -1
return e+int32(int64(b<<(uint(a)%32))^int64(b))
c:return-1
a:return 0
d:a=a+1
goto b
}
func Fn26914(m*base.Module,l0 int32,l1 int32)int32{var b,a int32
if uint32(l0<<1)<uint32(l1){a=l1
}else{if l1&1==0{a=int32(uint32(l1)>>1)+l0
}else{b=1
a=l0-int32(uint32(l1+b)>>(uint(b)%32))
}
}
return a&65535
}
func Fn26949(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[173]))
if c==0{return 1
}
d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+uint32(_consts[174]))
g= *_i32(a,uint32(f)+72)
*_i32(a,uint32(b))=g
return 0
}
func Fn26952(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[173]))
if c==0{return 1
}
d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+uint32(_consts[175]))
*_i32(a,uint32(b))=f+1
return 0
}
func Fn26960(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[173]))
if c==0{return 1
}
d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+uint32(_consts[176]))
*_i32(a,uint32(b))=f
return 0
}
func Fn26961(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[173]))
if c==0{return 1
}
d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+uint32(_consts[177]))
*_i32(a,uint32(b))=f
return 0
}
func Fn26966(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[173]))
if c==0{return 1
}
d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
f=int32(*_u8(a,uint32(e)+uint32(_consts[178])))
*_i32(a,uint32(b))=base.B2i32(f==15)
return 0
}
func Fn26968(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
var f int64
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[173]))
if c==0{return 1
}
d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
f= *_i64(a,uint32(e)+uint32(_consts[179]))
*_i64(a,uint32(b))=f
return 0
}
func Fn26990(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,b,d,e,f,j,g,h,i,k,l,n int32
c=0
for{if c!=8{b=l1+c
if l4!=0{Fn26989(m,b)
a=m.M
}else{if l0!=0{}else{d=int32(*_u16(a,uint32(b)))
if d&1!=0{e=base.I32_extend16_s(d)
if e<=0{f=1
}else{f= -1
}
j=f+e
*_u16(a,uint32(b))=uint16(j)
}else{}
g=int32(*_u16(a,uint32(b)+2))
if g&1==0{}else{h=base.I32_extend16_s(g)
if h<=0{i=1
}else{i= -1
}
k=i+h
*_u16(a,uint32(b)+2)=uint16(k)
}
}
}
c=c+4
continue
}
break
break
}
l= *_i32(a,uint32(l1))
*_i32(a,uint32(l2))=l
n= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l3))=n
return
}
func Fn27005(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b=int32(*_u8(a,uint32(l0)+2))
c=int32(*_u8(a,uint32(l0)))
d=int32(*_u8(a,uint32(c)+uint32(_consts[180])))
e=int32(*_u8(a,uint32(c)+uint32(_consts[181])))
if uint32(d)<uint32(e){f=d
}else{f=e
}
return base.B2i32(1<uint32(l1))&(base.B2i32(b==15)|base.B2i32(b==23))&base.B2i32(7<uint32(f))
}
func Fn27020(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){e:=m.M
var c,a,b,d int32
c=1
a=l1
b=l0+l3<<(uint(c)%32)
for{if a!=0{d=0
*(*uint16)(unsafe.Add(e,uint32(b)))=uint16(d)
a=a-1
b=b+l2<<(uint(c)%32)
continue
}
break
break
}
return
}
func Fn27033(m*base.Module,l0 int32)int32{var b,a int32
b=3
switch l0-11{case 0,1:a=b
goto a
case 2,3,4,5:goto b
case 6:goto c
case 7:goto d
default:}
if l0==4{a=b
goto a
}
b:a=l0
a:return a
c:return 9
d:return 10
}
func Fn27044(m*base.Module,l0 int32,l1 int32)int32{var a,c,d,b,e,f,g int64
var h int32
if 0<l1{a=1
c=a<<(uint(base.I64_extend_i32_u(l1)-a)%64)
d=0-c
b=base.I64_extend_i32_s(l0)
e=c-a
if b<e{f=b
}else{f=e
}
if b<d{g=d
}else{g=f
}
h=base.I32_wrap_i64(g)
}else{h=l0
}
return h
}
func Fn27051(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a int32
var c,d int64
a=0
for{if a!=16{c=int64(*(*int32)(unsafe.Add(b,uint32(l0+a))))
d=int64(uint64(c*5793+2048)>>12)
*(*uint32)(unsafe.Add(b,uint32(l1+a)))=uint32(d)
a=a+4
continue
}
break
break
}
return
}
func Fn27053(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a int32
var c,d int64
a=0
for{if a!=64{c=int64(*(*int32)(unsafe.Add(b,uint32(l0+a))))
d=int64(uint64(c*11586+2048)>>12)
*(*uint32)(unsafe.Add(b,uint32(l1+a)))=uint32(d)
a=a+4
continue
}
break
break
}
return
}
func Fn27087(m*base.Module,l0 int32)int32{a:=m.M
var c,e,d,f,g,h,b int32
c=0
e=int32(*_u8(a,uint32(l0)+450))
if e!=0{b=c
}else{d= *_i32(a,uint32(l0)+uint32(_consts[172]))
f= *_i32(a,uint32(d)+52)
if f==0{b=c
}else{g= *_i32(a,uint32(d)+40)
if g==0{b=c
}else{h=int32(*_u8(a,uint32(l0)))
b=base.B2i32(h&253!=0)
}
}
}
return b
}
func Fn27088(m*base.Module,l0 int32,l1 int32)int32{var b,a,e,c,f,g,d int32
b=base.I32_clz(l1)
a=Fn26910(m,l0,31-b)
e=m.ExcPending
if e!=0{goto a
}
c=int32(1)<<(uint(32-b)%32)-l1
if c<=a{goto b
}
d=a
c:return d
a:return 0
b:f=Fn26909(m,l0)
g=m.ExcPending
if g!=0{goto a
}
d=f+(a<<1-c)
goto c
}
func Fn27136(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,e,d int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[182])))
c= *_i32(a,uint32(l0)+4092)
if c<0{e= *_i32(a,uint32(l0+l2*1336+24))
d=c>>(uint(e+3)%32)+b
}else{d=b
}
return d>>2
}
func Fn27137(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,e,d int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[183])))
c= *_i32(a,uint32(l0)+4084)
if c<0{e= *_i32(a,uint32(l0+l2*1336+20))
d=c>>(uint(e+3)%32)+b
}else{d=b
}
return d>>2
}
func Fn27145(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,f,c,g,d int32
b=l2&255
e=int32(*_u8(a,uint32(l0)+16))
if b!=e{goto a
}
b:if l1&1!=0{goto c
}
c=20
d:g=int32(*_u16(a,uint32(l0+c)))
d=g
e:return d&255
a:f=int32(*_u8(a,uint32(l0)+17))
if f!=b{d=3
goto e
}
goto b
c:c=22
goto d
}
func Fn27164(m*base.Module,l0 int32)int32{d:=m.M
var b,e,c,a int32
b=0
e=int32(*(*uint16)(unsafe.Add(d,uint32(l0))))
if 32766<uint32((e+16383)&65535){a=b
}else{c=int32(*(*int16)(unsafe.Add(d,uint32(l0)+2)))
if c< -16383{a=b
}else{a=base.B2i32(c<16384)
}
}
return a
}
func Fn27178(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,g,f int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[184])))
c=int32(*_u8(a,uint32(l1)+uint32(_consts[185])))
if uint32(b)<uint32(c){goto a
}
d=c
b:e=base.B2i32(7<uint32(d))
switch l0{case 0,1,3:f=e
goto c
case 2:goto d
default:}
e:f=0
c:return f
a:d=b
goto b
d:if e==0{goto e
}
g= *_i32(a,uint32(l1<<4)+uint32(_consts[186]))
return base.B2i32(0<g)
}
func Fn27180(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){var c,d,a,b int32
c=0
if c<l3{d=l3
}else{d=c
}
a=l0+l1
b=d
for{if b!=0{if l2!=0{base.MemoryFill(m,a,l5,l2)
}else{}
a=a+l4
b=b-1
continue
}
break
break
}
return
}
func Fn27257(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,c int32
d=8
b= *_i32(a,uint32(l1))
if b<0{c=d
}else{e= *_i32(a,uint32(l0)+2824)
f= *_i32(a,uint32(e)+uint32(_consts[187]))
if f<=b{c=d
}else{g= *_i32(a,uint32(e)+228)
*_i32(a,uint32(g)+uint32(_consts[188]))=b
c=0
}
}
return c
}
func Fn27380(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,c,f,g,h int32
d= *_i32(a,uint32(l0)+2824)
e= *_i32(a,uint32(d)+228)
b= *_i32(a,uint32(e))
c= *_i32(a,uint32(l1))
f= *_i32(a,uint32(c))
*_i32(a,uint32(b)+uint32(_consts[189]))=f
g= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+uint32(_consts[190]))=g
h= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+uint32(_consts[191]))=h
return 0
}
func Fn27480(m*base.Module,l0 int32,l1 int32)int32{var b,a int32
if uint32(l0<<1)<uint32(l1){a=l1
}else{if uint32(l0)<=uint32(l1){a=(l1-l0)<<1
}else{b=1
a=(l0-l1)<<(uint(b)%32)-b
}
}
return a&65535
}
func Fn27487(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,l,n,o,p,f,L,d,q,g,r,s,e,t,h,i int32
var u,v,j,w,x,N int32
var O,k,y,z,A,B,c,C,D,E,F,G,H,I,J,K int64
b=l0+16
O= *_i64(a,uint32(b)+16)
l=int32(*_u16(a,uint32(b)+24))
n=int32(uint32(l&-256)>>1)+4
o=l-n
if l1!=0{goto b
}
p=0
c:k=O+base.I64_extend_i32_u(p)
if l1!=0{goto d
}
f=o
e:L= *_i32(a,uint32(b)+28)
if L==0{goto f
}
a:return
b:p=o
goto c
d:f=n
goto e
f:d=15-(base.I32_clz(f)^31)
q=int32(*_i16(a,uint32(b)+26))
g=d+q
if 40<=g{goto g
}
K=k
x=g
h: *_u16(a,uint32(b)+26)=uint16(x)
N=f<<(uint(d)%32)
*_u16(a,uint32(b)+24)=uint16(N)
*_i64(a,uint32(b)+16)=K<<(uint(base.I64_extend_i32_u(d))%64)
goto a
g:r= *_i32(a,uint32(b))
s= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(b)+8)
if uint32(s)<uint32(e+8){goto i
}
i=r
j:u=3
v=(int32(uint32(g)>>(uint(u)%32))+1)&255
j=v<<(uint(u)%32)
w=q-j
y=base.I64_extend_i32_u(w+24)
z=int64(uint64(k)>>(uint(y)%64))
A=1
B=A<<(uint(base.I64_extend_i32_u(j))%64)
c=z&(B-A)
C=56
D=65280
E=40
F=16711680
G=24
H=4278190080
I=8
*_i64(a,uint32(i+e))=int64(uint64(c<<(uint(C)%64)|c&D<<(uint(E)%64)|(c&F<<(uint(G)%64)|c&H<<(uint(I)%64))|(int64(uint64(c)>>(uint(I)%64))&H|int64(uint64(c)>>(uint(G)%64))&F|(int64(uint64(c)>>(uint(E)%64))&D|int64(uint64(c)>>(uint(C)%64)))))>>(uint(base.I64_extend_i32_u(64-j))%64))
J= -1
if z&B!=0{goto k
}
l: *_i32(a,uint32(b)+8)=v+e
K=k&(J<<(uint(y)%64)^J)
x=d+w
goto h
i:t=s<<1+8
h=Fn38025(m,r,t)
a=m.M
if h!=0{*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b))=h
i=h
goto j
}
*_i32(a,uint32(b)+28)= -1
goto a
k:Fn27471(m,i,e-1)
a=m.M
goto l
}
func Fn27502(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,i,b,c,v,d,j,w,x,k,y,z,l,A int32
var B,e,f,C,g,n,D,E,o,F,G,p,H,I,J,h int32
var q,r int32
s= *_i32(a,uint32(l0)+uint32(_consts[172]))
t=int32(*_u8(a,uint32(s)+66))
if t!=0{goto a
}
b:return
a:u=int32(*_u8(a,uint32(l0)+72))
if u==8{goto c
}
e= *_i32(a,uint32(l1)+4)
f=base.I32_div_s(e,int32(8))
C= *_i32(a,uint32(l1))
g=f+C
n=e-f<<3
if n==0{goto d
}
E=int32(*_u8(a,uint32(g)))
o=7-n
F=E&base.I32_rotl(int32(-2),o)
*_u8(a,uint32(g))=uint8(F)
G= *_i32(a,uint32(l1))
p=G+f
H=int32(*_u8(a,uint32(p)))
I=int32(int64(H)|int64(int32(1)<<(uint(o)%32)))
*_u8(a,uint32(p))=uint8(I)
e: *_i32(a,uint32(l1)+4)=e+1
J=int32(*_u8(a,uint32(l0)+72))
h=3
f:if 0<h{goto g
}
goto b
c:i=0
b= *_i32(a,uint32(l1)+4)
c=base.I32_div_s(b,int32(8))
v= *_i32(a,uint32(l1))
d=c+v
j=b-c<<3
if j==i{goto h
}
x=int32(*_u8(a,uint32(d)))
k=7-j
y=x&base.I32_rotl(int32(-2),k)
*_u8(a,uint32(d))=uint8(y)
z= *_i32(a,uint32(l1))
l=z+c
A=int32(*_u8(a,uint32(l)))
B=int32(int64(A)|int64(i<<(uint(k)%32)))
*_u8(a,uint32(l))=uint8(B)
i: *_i32(a,uint32(l1)+4)=b+1
return
h:w=0
*_u8(a,uint32(d))=uint8(w)
goto i
d:D=128
*_u8(a,uint32(g))=uint8(D)
goto e
g:q=1
r=h-q
Fn27475(m,l1,int32(uint32(J-9)>>(uint(r)%32))&q)
a=m.M
h=r
goto f
}
func Fn27528(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,g,f int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[192])))
c=int32(*_u8(a,uint32(l1)+uint32(_consts[193])))
if uint32(b)<uint32(c){goto a
}
d=c
b:e=base.B2i32(7<uint32(d))
switch l0{case 0,1,3:f=e
goto c
case 2:goto d
default:}
e:f=0
c:return f
a:d=b
goto b
d:if e==0{goto e
}
g= *_i32(a,uint32(l1<<4)+uint32(_consts[186]))
return base.B2i32(0<g)
}
func Fn27533(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,e,d int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[193])))
c= *_i32(a,uint32(l0)+4092)
if c<0{e= *_i32(a,uint32(l0+l2*1336+24))
d=c>>(uint(e+3)%32)+b
}else{d=b
}
return d>>2
}
func Fn27534(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,e,d int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[192])))
c= *_i32(a,uint32(l0)+4084)
if c<0{e= *_i32(a,uint32(l0+l2*1336+20))
d=c>>(uint(e+3)%32)+b
}else{d=b
}
return d>>2
}
func Fn27561(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var b,c,a,d int32
if l3==3{b=2
}else{b=l3
}
c= -1
a=l2-4
d=int32(int64(c<<(uint(a)%32))^int64(c))
return int32(1)<<(uint(l2)%32)<<(uint(l2)%32)*b*((l1+d)>>(uint(a)%32))*((l0+d)>>(uint(a)%32))
}
func Fn27562(m*base.Module,l0 int32)int32{a:=m.M
var e,h,f,i,j,k,b,g,l,n,o,c,p,d int32
e=0
h=int32(*_u8(a,uint32(l0)+uint32(_consts[194])))
switch h-1{case 0:goto d
case 1:goto e
default:d=e
}
a:return d
d:g=0
l= *_i32(a,uint32(l0)+uint32(_consts[195]))
if 1<uint32(l){c=g
goto b
}
n= *_i32(a,uint32(l0)+uint32(_consts[196]))
if 1<uint32(n){c=g
goto b
}
o= *_i32(a,uint32(l0)+uint32(_consts[197]))
c=base.B2i32(uint32(o)<2)
b:if c==0{d=e
goto a
}
p= *_i32(a,uint32(l0)+uint32(_consts[198]))
d=base.B2i32(uint32(p)<2)
goto a
e:f=0
i= *_i32(a,uint32(l0)+uint32(_consts[195]))
if 1<uint32(i){b=f
goto c
}
j= *_i32(a,uint32(l0)+uint32(_consts[196]))
if 1<uint32(j){b=f
goto c
}
k= *_i32(a,uint32(l0)+uint32(_consts[197]))
b=base.B2i32(uint32(k)<2)
c:return b
}
func Fn27594(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,e,a,c,f,g int32
d=0
if d<l1{e=l1
}else{e=d
}
a=l0
c=e
for{if c==0{break
}
f= *(*int32)(unsafe.Add(b,uint32(a)))
if f!=0{g= *(*int32)(unsafe.Add(b,uint32(f-4)))
Fn38023(m,g)
b=m.M
}else{}
*(*int32)(unsafe.Add(b,uint32(a)))=0
a=a+72
c=c-1
continue
break
}
return
}
func Fn27602(m*base.Module,l0 int32)int32{b:=m.M
var a int32
if 12<uint32(l0){goto a
}
if int32(1)<<(uint(l0)%32)&6160!=0{return 1024
}
a:if!(uint32((l0-17)&255)<2){a= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[199])))
return a
}
return 512
}
func Fn27604(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,d,c,e,f int32
b=l0+l1*72
d= *_i32(a,uint32(b))
c=int32(*_u8(a,uint32(l5)+uint32(_consts[200])))
e= *_i32(a,uint32(b)+12)
Fn29238(m,d+(l3*c+l4)<<3,e+l2<<6,c,l6)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
func Fn27608(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c int32
b=l0
c=1
*_i32(a,uint32(l4)+24)=l2
*_i32(a,uint32(l4)+20)=l1
*_i32(a,uint32(l4)+16)=l3
*_u8(a,uint32(l4)+4)=uint8(b)
*_i32(a,uint32(l4))=int32(base.Ui32(int32(400920))>>(uint(b)%32))&c+int32(base.Ui32(int32(6160))>>(uint(b)%32))&c
*_i64(a,uint32(l4)+8)=0
return
}
func Fn27611(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,e,d int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[200])))
c= *_i32(a,uint32(l0)+4084)
if c<0{e= *_i32(a,uint32(l0+l2*1336+20))
d=c>>(uint(e+3)%32)+b
}else{d=b
}
return d>>2
}
func Fn27612(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,e,d int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[201])))
c= *_i32(a,uint32(l0)+4092)
if c<0{e= *_i32(a,uint32(l0+l2*1336+24))
d=c>>(uint(e+3)%32)+b
}else{d=b
}
return d>>2
}
func Fn27630(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,f,h,p,q,g,d,b,e,r,i,j,c,s,t,k int32
var l,n,u int32
o= *_i32(a,uint32(l1)+uint32(_consts[202]))
f= *_i32(a,uint32(o))
h=f+16
p=int32(*_u16(a,uint32(f)+155))
q=int32(*_u8(a,uint32(f)+2))
g=int32(uint32(p)>>4)&3+base.B2i32(uint32((q-21)&255)<2)
d=l1+11376
b=int32(*_i8(a,uint32(h)))
e=int32(*_i8(a,uint32(h)+1))
if e<=0{goto d
}
j=5
if base.B2i32(b<j)&base.B2i32(uint32(j)<=uint32(e))!=0{goto a
}
c=0
e:if c==9{goto a
}
s=int32(*_u8(a,uint32(c)+uint32(_consts[203])))
if s==b&255{goto f
}
g:c=c+1
goto e
h:return
b:u= *_i32(a,uint32(n))
*_i32(a,uint32(l0))=u
goto h
d:r=int32(*_u8(a,uint32(d+b+1160)))
if g<r{goto i
}
i=d+b<<2+1192
j:n=i
goto b
i:i=d+b<<5+g<<3
goto j
c:if l2!=0{goto k
}
l=0
l:n=d+base.I32_extend8_s(k)<<5+g<<3+l
goto b
a:k=e<<2+b-13
goto c
m:k=c+20
goto c
f:t=int32(*_u8(a,uint32(c)+uint32(_consts[204])))
if t==e&255{goto m
}
goto g
k:l=4
goto l
}
func Fn27633(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{d:=m.M
var a,q,b,n,o,p,e,f,g,h,i,c,j,k,r,s int32
var l,t int32
a=0
q=m.G0
b=q-16
m.G0=b
if a<l5{n=l5
}else{n=a
}
o=0
if o<l4{p=l4
}else{p=o
}
e=l0
f=l2
g=a
h=a
i=a
for{if base.B2i32(g==n)==0{c=0
j=h
k=i
for{if base.B2i32(c==p)==0{r=int32(*(*uint8)(unsafe.Add(d,uint32(e+c))))
s=int32(*(*uint8)(unsafe.Add(d,uint32(f+c))))
l=r-s
c=c+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(b+8)))=h
*(*int32)(unsafe.Add(d,uint32(b+12)))=i
t= *(*int32)(unsafe.Add(d,uint32(b)+12))
m.G0=b+16
return t
}
func Fn27704(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var c,o,d,e,f,g,h,i,j,a,k,l,p,q,n,r int32
c=0
o=m.G0
d=16
e=o-d
m.G0=e
f=l0
g=l2
h=c
i=c
j=c
for{if base.B2i32(h==d)==0{a=0
k=i
l=j
for{if base.B2i32(a==d)==0{p=int32(*(*uint8)(unsafe.Add(b,uint32(f+a))))
q=int32(*(*uint8)(unsafe.Add(b,uint32(g+a))))
n=p-q
a=a+1
k=n+k
l=n*n+l
continue
}
break
break
}
f=f+l1
g=g+l3
h=h+1
i=k
j=l
continue
}
break
break
}
*(*int32)(unsafe.Add(b,uint32(e+12)))=i
*(*int32)(unsafe.Add(b,uint32(l4)))=j
r= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=e+16
return r
}
func Fn27705(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var c,o,n,d,e,f,g,h,i,a,j,k,p,q,l,r int32
c=0
o=m.G0
n=16
d=o-n
m.G0=d
e=l0
f=l2
g=c
h=c
i=c
for{if base.B2i32(g==8)==0{a=0
j=h
k=i
for{if base.B2i32(a==n)==0{p=int32(*(*uint8)(unsafe.Add(b,uint32(e+a))))
q=int32(*(*uint8)(unsafe.Add(b,uint32(f+a))))
l=p-q
a=a+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*(*int32)(unsafe.Add(b,uint32(d+12)))=h
*(*int32)(unsafe.Add(b,uint32(l4)))=i
r= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return r
}
func Fn27706(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var c,o,n,d,e,f,g,h,i,a,j,k,p,q,l,r int32
c=0
o=m.G0
n=16
d=o-n
m.G0=d
e=l0
f=l2
g=c
h=c
i=c
for{if base.B2i32(g==n)==0{a=0
j=h
k=i
for{if base.B2i32(a==8)==0{p=int32(*(*uint8)(unsafe.Add(b,uint32(e+a))))
q=int32(*(*uint8)(unsafe.Add(b,uint32(f+a))))
l=p-q
a=a+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*(*int32)(unsafe.Add(b,uint32(d+12)))=h
*(*int32)(unsafe.Add(b,uint32(l4)))=i
r= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return r
}
func Fn27707(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var c,o,d,n,e,f,g,h,i,a,j,k,p,q,l,r int32
c=0
o=m.G0
d=o-16
m.G0=d
n=8
e=l0
f=l2
g=c
h=c
i=c
for{if base.B2i32(g==n)==0{a=0
j=h
k=i
for{if base.B2i32(a==n)==0{p=int32(*(*uint8)(unsafe.Add(b,uint32(e+a))))
q=int32(*(*uint8)(unsafe.Add(b,uint32(f+a))))
l=p-q
a=a+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*(*int32)(unsafe.Add(b,uint32(d+12)))=h
*(*int32)(unsafe.Add(b,uint32(l4)))=i
r= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return r
}
func Fn27708(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{b:=m.M
var e,u,a,p,q,r,c,f,g,h,s,i,j,d,v,w int32
var k int32
var t,l,n,o,x int64
e=0
t=0
u=m.G0
a=u-16
m.G0=a
if e<l5{p=l5
}else{p=e
}
q=0
if q<l4{r=l4
}else{r=q
}
c=1
f=l0<<(uint(c)%32)
g=l2<<(uint(c)%32)
h=e
l=t
n=t
for{if h!=p{s=0
i=s
j=r
d=s
o=n
for{if j!=0{v=int32(*(*uint16)(unsafe.Add(b,uint32(f+d))))
w=int32(*(*uint16)(unsafe.Add(b,uint32(g+d))))
k=v-w
i=k+i
j=j-1
d=d+2
o=o+base.I64_extend_i32_u(k*k)
continue
}
break
break
}
f=f+l1<<(uint(c)%32)
g=g+l3<<(uint(c)%32)
h=h+1
l=l+base.I64_extend_i32_s(i)
n=o
continue
}
break
break
}
*(*int64)(unsafe.Add(b,uint32(a)))=l
*(*int64)(unsafe.Add(b,uint32(a+8)))=n
x= *(*int64)(unsafe.Add(b,uint32(a)+8))
m.G0=a+16
return x
}
func Fn27914(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var f,c,d,g,a,h int32
var e,i,j int64
f=m.G0
c=16
d=f-c
m.G0=d
g=m.G0
a=g-c
m.G0=a
e=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=e
*(*int64)(unsafe.Add(b,uint32(a)))=e
Fn27709(m,l0,l1,l2,l3,c,c,a+8,a)
b=m.M
i= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*uint32)(unsafe.Add(b,uint32(l4)))=uint32(i)
j= *(*int64)(unsafe.Add(b,uint32(a)))
*(*uint32)(unsafe.Add(b,uint32(d+12)))=uint32(j)
m.G0=a+c
h= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return h
}
func Fn27915(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var g,c,d,h,a,i int32
var e,j,k,l,f,n int64
g=m.G0
c=16
d=g-c
m.G0=d
h=m.G0
a=h-c
m.G0=a
e=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=e
*(*int64)(unsafe.Add(b,uint32(a)))=e
Fn27709(m,l0,l1,l2,l3,c,c,a+8,a)
b=m.M
j= *(*int64)(unsafe.Add(b,uint32(a)+8))
k=int64(uint64(j+8)>>4)
*(*uint32)(unsafe.Add(b,uint32(l4)))=uint32(k)
l= *(*int64)(unsafe.Add(b,uint32(a)))
f=2
n=int64(uint64(l+f)>>(uint(f)%64))
*(*uint32)(unsafe.Add(b,uint32(d+12)))=uint32(n)
m.G0=a+c
i= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return i
}
func Fn27916(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var g,c,d,h,a,i int32
var e,j,f,k,l,n int64
g=m.G0
c=16
d=g-c
m.G0=d
h=m.G0
a=h-c
m.G0=a
e=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=e
*(*int64)(unsafe.Add(b,uint32(a)))=e
Fn27709(m,l0,l1,l2,l3,c,c,a+8,a)
b=m.M
j= *(*int64)(unsafe.Add(b,uint32(a)+8))
f=8
k=int64(uint64(j+128)>>(uint(f)%64))
*(*uint32)(unsafe.Add(b,uint32(l4)))=uint32(k)
l= *(*int64)(unsafe.Add(b,uint32(a)))
n=int64(uint64(l+f)>>4)
*(*uint32)(unsafe.Add(b,uint32(d+12)))=uint32(n)
m.G0=a+c
i= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return i
}
func Fn27917(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var g,c,d,e,h,a,i int32
var f,j,k int64
g=m.G0
c=16
d=g-c
m.G0=d
e=8
h=m.G0
a=h-c
m.G0=a
f=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn27709(m,l0,l1,l2,l3,c,e,a+e,a)
b=m.M
j= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*uint32)(unsafe.Add(b,uint32(l4)))=uint32(j)
k= *(*int64)(unsafe.Add(b,uint32(a)))
*(*uint32)(unsafe.Add(b,uint32(d+12)))=uint32(k)
m.G0=a+c
i= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return i
}
func Fn27918(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var h,c,d,e,i,a,j int32
var f,k,l,n,g,o int64
h=m.G0
c=16
d=h-c
m.G0=d
e=8
i=m.G0
a=i-c
m.G0=a
f=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn27709(m,l0,l1,l2,l3,c,e,a+e,a)
b=m.M
k= *(*int64)(unsafe.Add(b,uint32(a)+8))
l=int64(uint64(k+8)>>4)
*(*uint32)(unsafe.Add(b,uint32(l4)))=uint32(l)
n= *(*int64)(unsafe.Add(b,uint32(a)))
g=2
o=int64(uint64(n+g)>>(uint(g)%64))
*(*uint32)(unsafe.Add(b,uint32(d+12)))=uint32(o)
m.G0=a+c
j= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return j
}
func Fn27919(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var h,c,d,e,i,a,j int32
var f,k,g,l,n,o int64
h=m.G0
c=16
d=h-c
m.G0=d
e=8
i=m.G0
a=i-c
m.G0=a
f=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn27709(m,l0,l1,l2,l3,c,e,a+e,a)
b=m.M
k= *(*int64)(unsafe.Add(b,uint32(a)+8))
g=8
l=int64(uint64(k+128)>>(uint(g)%64))
*(*uint32)(unsafe.Add(b,uint32(l4)))=uint32(l)
n= *(*int64)(unsafe.Add(b,uint32(a)))
o=int64(uint64(n+g)>>4)
*(*uint32)(unsafe.Add(b,uint32(d+12)))=uint32(o)
m.G0=a+c
j= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return j
}
func Fn27920(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var g,c,d,e,h,a,i int32
var f,j,k int64
g=m.G0
c=16
d=g-c
m.G0=d
e=8
h=m.G0
a=h-c
m.G0=a
f=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn27709(m,l0,l1,l2,l3,e,c,a+e,a)
b=m.M
j= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*uint32)(unsafe.Add(b,uint32(l4)))=uint32(j)
k= *(*int64)(unsafe.Add(b,uint32(a)))
*(*uint32)(unsafe.Add(b,uint32(d+12)))=uint32(k)
m.G0=a+c
i= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return i
}
func Fn27921(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var h,c,d,e,i,a,j int32
var f,k,l,n,g,o int64
h=m.G0
c=16
d=h-c
m.G0=d
e=8
i=m.G0
a=i-c
m.G0=a
f=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn27709(m,l0,l1,l2,l3,e,c,a+e,a)
b=m.M
k= *(*int64)(unsafe.Add(b,uint32(a)+8))
l=int64(uint64(k+8)>>4)
*(*uint32)(unsafe.Add(b,uint32(l4)))=uint32(l)
n= *(*int64)(unsafe.Add(b,uint32(a)))
g=2
o=int64(uint64(n+g)>>(uint(g)%64))
*(*uint32)(unsafe.Add(b,uint32(d+12)))=uint32(o)
m.G0=a+c
j= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return j
}
func Fn27922(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var h,c,d,e,i,a,j int32
var f,k,g,l,n,o int64
h=m.G0
c=16
d=h-c
m.G0=d
e=8
i=m.G0
a=i-c
m.G0=a
f=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn27709(m,l0,l1,l2,l3,e,c,a+e,a)
b=m.M
k= *(*int64)(unsafe.Add(b,uint32(a)+8))
g=8
l=int64(uint64(k+128)>>(uint(g)%64))
*(*uint32)(unsafe.Add(b,uint32(l4)))=uint32(l)
n= *(*int64)(unsafe.Add(b,uint32(a)))
o=int64(uint64(n+g)>>4)
*(*uint32)(unsafe.Add(b,uint32(d+12)))=uint32(o)
m.G0=a+c
j= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return j
}
func Fn27923(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var g,c,d,e,h,a,i int32
var f,j,k int64
g=m.G0
c=16
d=g-c
m.G0=d
e=8
h=m.G0
a=h-c
m.G0=a
f=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn27709(m,l0,l1,l2,l3,e,e,a+e,a)
b=m.M
j= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*uint32)(unsafe.Add(b,uint32(l4)))=uint32(j)
k= *(*int64)(unsafe.Add(b,uint32(a)))
*(*uint32)(unsafe.Add(b,uint32(d+12)))=uint32(k)
m.G0=a+c
i= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return i
}
func Fn28232(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,q,r,k,l int32
var n,o,p,b,y,z,s,t int32
u=m.G0
d=u-2048
m.G0=d
e=32
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==64)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
q=32
r=0
k=l0
l=d
n=r
o=r
for{if base.B2i32(64==o)==0{p=n
b=0
for{if base.B2i32(q==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(k+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
s=y-z
t=s>>31
p=p+(s^t-t)
b=b+1
continue
}
break
break
}
k=k+l1
l=l+q
n=p
o=o+1
continue
}
break
break
}
m.G0=d+2048
return n
}
func Fn28238(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,k,r,l,n int32
var o,p,q,b,y,z,s,t int32
u=m.G0
d=u-1024
m.G0=d
e=32
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==e)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
k=32
r=0
l=l0
n=d
o=r
p=r
for{if base.B2i32(k==p)==0{q=o
b=0
for{if base.B2i32(k==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(n+b))))
s=y-z
t=s>>31
q=q+(s^t-t)
b=b+1
continue
}
break
break
}
l=l+l1
n=n+k
o=q
p=p+1
continue
}
break
break
}
m.G0=d+1024
return o
}
func Fn28244(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,q,r,k,l int32
var n,o,p,b,y,z,s,t int32
u=m.G0
d=u-512
m.G0=d
e=32
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==16)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
q=32
r=0
k=l0
l=d
n=r
o=r
for{if base.B2i32(16==o)==0{p=n
b=0
for{if base.B2i32(q==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(k+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
s=y-z
t=s>>31
p=p+(s^t-t)
b=b+1
continue
}
break
break
}
k=k+l1
l=l+q
n=p
o=o+1
continue
}
break
break
}
m.G0=d+512
return n
}
func Fn28250(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,q,r,k,l int32
var n,o,p,b,y,z,s,t int32
u=m.G0
d=u-512
m.G0=d
e=16
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==32)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
q=16
r=0
k=l0
l=d
n=r
o=r
for{if base.B2i32(32==o)==0{p=n
b=0
for{if base.B2i32(q==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(k+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
s=y-z
t=s>>31
p=p+(s^t-t)
b=b+1
continue
}
break
break
}
k=k+l1
l=l+q
n=p
o=o+1
continue
}
break
break
}
m.G0=d+512
return n
}
func Fn28256(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,k,r,l,n int32
var o,p,q,b,y,z,s,t int32
u=m.G0
d=u-256
m.G0=d
e=16
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==e)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
k=16
r=0
l=l0
n=d
o=r
p=r
for{if base.B2i32(k==p)==0{q=o
b=0
for{if base.B2i32(k==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(n+b))))
s=y-z
t=s>>31
q=q+(s^t-t)
b=b+1
continue
}
break
break
}
l=l+l1
n=n+k
o=q
p=p+1
continue
}
break
break
}
m.G0=d+256
return o
}
func Fn28262(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,q,r,k,l int32
var n,o,p,b,y,z,s,t int32
u=m.G0
d=u-128
m.G0=d
e=16
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==8)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
q=16
r=0
k=l0
l=d
n=r
o=r
for{if base.B2i32(8==o)==0{p=n
b=0
for{if base.B2i32(q==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(k+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
s=y-z
t=s>>31
p=p+(s^t-t)
b=b+1
continue
}
break
break
}
k=k+l1
l=l+q
n=p
o=o+1
continue
}
break
break
}
m.G0=d+128
return n
}
func Fn28266(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,q,r,k,l int32
var n,o,p,b,y,z,s,t int32
u=m.G0
d=u-128
m.G0=d
e=8
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==16)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
q=8
r=0
k=l0
l=d
n=r
o=r
for{if base.B2i32(16==o)==0{p=n
b=0
for{if base.B2i32(q==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(k+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
s=y-z
t=s>>31
p=p+(s^t-t)
b=b+1
continue
}
break
break
}
k=k+l1
l=l+q
n=p
o=o+1
continue
}
break
break
}
m.G0=d+128
return n
}
func Fn28272(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,k,r,l,n int32
var o,p,q,b,y,z,s,t int32
u=m.G0
d=u+ -64
m.G0=d
e=8
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==e)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
k=8
r=0
l=l0
n=d
o=r
p=r
for{if base.B2i32(k==p)==0{q=o
b=0
for{if base.B2i32(k==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(n+b))))
s=y-z
t=s>>31
q=q+(s^t-t)
b=b+1
continue
}
break
break
}
l=l+l1
n=n+k
o=q
p=p+1
continue
}
break
break
}
m.G0=d- -64
return o
}
func Fn28291(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,q,r,k,l int32
var n,o,p,b,y,z,s,t int32
u=m.G0
d=u-256
m.G0=d
e=8
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==32)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
q=8
r=0
k=l0
l=d
n=r
o=r
for{if base.B2i32(32==o)==0{p=n
b=0
for{if base.B2i32(q==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(k+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
s=y-z
t=s>>31
p=p+(s^t-t)
b=b+1
continue
}
break
break
}
k=k+l1
l=l+q
n=p
o=o+1
continue
}
break
break
}
m.G0=d+256
return n
}
func Fn28296(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,q,r,k,l int32
var n,o,p,b,y,z,s,t int32
u=m.G0
d=u-256
m.G0=d
e=32
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==8)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
q=32
r=0
k=l0
l=d
n=r
o=r
for{if base.B2i32(8==o)==0{p=n
b=0
for{if base.B2i32(q==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(k+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
s=y-z
t=s>>31
p=p+(s^t-t)
b=b+1
continue
}
break
break
}
k=k+l1
l=l+q
n=p
o=o+1
continue
}
break
break
}
m.G0=d+256
return n
}
func Fn28299(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,q,r,k,l int32
var n,o,p,b,y,z,s,t int32
u=m.G0
d=u-1024
m.G0=d
e=16
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==64)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
q=16
r=0
k=l0
l=d
n=r
o=r
for{if base.B2i32(64==o)==0{p=n
b=0
for{if base.B2i32(q==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(k+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
s=y-z
t=s>>31
p=p+(s^t-t)
b=b+1
continue
}
break
break
}
k=k+l1
l=l+q
n=p
o=o+1
continue
}
break
break
}
m.G0=d+1024
return n
}
func Fn28434(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=32
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(64==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=32
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(64==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28435(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,u,e,f,g,h,i,j,k,b,C,v,D,E,w,x int32
var l,y,n,o,p,q,r,s,t,c,F,z,G,H,A,B int32
if l7==0{d=32
u=0
e=l0
f=l2
g=l4
h=l5
i=u
j=u
for{if base.B2i32(d==j)==0{k=i
b=0
for{if base.B2i32(d==b)==0{C=int32(*_u8(a,uint32(g+b)))
v=int32(*_u8(a,uint32(h+b)))
D=int32(*_u8(a,uint32(f+b)))
E=int32(*_u8(a,uint32(e+b)))
w=((C*(64-v)+D*v)<<10+32768)>>16-E
x=w>>31
k=k+(w^x-x)
b=b+1
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+d
h=h+l6
i=k
j=j+1
continue
}
break
break
}
return i
}
l=32
y=0
n=l0
o=l4
p=l2
q=l5
r=y
s=y
for{if base.B2i32(l==s)==0{t=r
c=0
for{if base.B2i32(l==c)==0{F=int32(*_u8(a,uint32(p+c)))
z=int32(*_u8(a,uint32(q+c)))
G=int32(*_u8(a,uint32(o+c)))
H=int32(*_u8(a,uint32(n+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
t=t+(A^B-B)
c=c+1
continue
}
break
break
}
n=n+l1
o=o+l
p=p+l3
q=q+l6
r=t
s=s+1
continue
}
break
break
}
return r
}
func Fn28436(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=32
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(16==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=32
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(16==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28437(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=16
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(32==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=16
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(32==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28438(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,u,e,f,g,h,i,j,k,b,C,v,D,E,w,x int32
var l,y,n,o,p,q,r,s,t,c,F,z,G,H,A,B int32
if l7==0{d=16
u=0
e=l0
f=l2
g=l4
h=l5
i=u
j=u
for{if base.B2i32(d==j)==0{k=i
b=0
for{if base.B2i32(d==b)==0{C=int32(*_u8(a,uint32(g+b)))
v=int32(*_u8(a,uint32(h+b)))
D=int32(*_u8(a,uint32(f+b)))
E=int32(*_u8(a,uint32(e+b)))
w=((C*(64-v)+D*v)<<10+32768)>>16-E
x=w>>31
k=k+(w^x-x)
b=b+1
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+d
h=h+l6
i=k
j=j+1
continue
}
break
break
}
return i
}
l=16
y=0
n=l0
o=l4
p=l2
q=l5
r=y
s=y
for{if base.B2i32(l==s)==0{t=r
c=0
for{if base.B2i32(l==c)==0{F=int32(*_u8(a,uint32(p+c)))
z=int32(*_u8(a,uint32(q+c)))
G=int32(*_u8(a,uint32(o+c)))
H=int32(*_u8(a,uint32(n+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
t=t+(A^B-B)
c=c+1
continue
}
break
break
}
n=n+l1
o=o+l
p=p+l3
q=q+l6
r=t
s=s+1
continue
}
break
break
}
return r
}
func Fn28439(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=16
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(8==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=16
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(8==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28440(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=8
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(16==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=8
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(16==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28441(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,u,e,f,g,h,i,j,k,b,C,v,D,E,w,x int32
var l,y,n,o,p,q,r,s,t,c,F,z,G,H,A,B int32
if l7==0{d=8
u=0
e=l0
f=l2
g=l4
h=l5
i=u
j=u
for{if base.B2i32(d==j)==0{k=i
b=0
for{if base.B2i32(d==b)==0{C=int32(*_u8(a,uint32(g+b)))
v=int32(*_u8(a,uint32(h+b)))
D=int32(*_u8(a,uint32(f+b)))
E=int32(*_u8(a,uint32(e+b)))
w=((C*(64-v)+D*v)<<10+32768)>>16-E
x=w>>31
k=k+(w^x-x)
b=b+1
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+d
h=h+l6
i=k
j=j+1
continue
}
break
break
}
return i
}
l=8
y=0
n=l0
o=l4
p=l2
q=l5
r=y
s=y
for{if base.B2i32(l==s)==0{t=r
c=0
for{if base.B2i32(l==c)==0{F=int32(*_u8(a,uint32(p+c)))
z=int32(*_u8(a,uint32(q+c)))
G=int32(*_u8(a,uint32(o+c)))
H=int32(*_u8(a,uint32(n+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
t=t+(A^B-B)
c=c+1
continue
}
break
break
}
n=n+l1
o=o+l
p=p+l3
q=q+l6
r=t
s=s+1
continue
}
break
break
}
return r
}
func Fn28442(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=8
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(4==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=8
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(4==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28443(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=4
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(8==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=4
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(8==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28444(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,u,e,f,g,h,i,j,k,b,C,v,D,E,w,x int32
var l,y,n,o,p,q,r,s,t,c,F,z,G,H,A,B int32
if l7==0{d=4
u=0
e=l0
f=l2
g=l4
h=l5
i=u
j=u
for{if base.B2i32(d==j)==0{k=i
b=0
for{if base.B2i32(d==b)==0{C=int32(*_u8(a,uint32(g+b)))
v=int32(*_u8(a,uint32(h+b)))
D=int32(*_u8(a,uint32(f+b)))
E=int32(*_u8(a,uint32(e+b)))
w=((C*(64-v)+D*v)<<10+32768)>>16-E
x=w>>31
k=k+(w^x-x)
b=b+1
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+d
h=h+l6
i=k
j=j+1
continue
}
break
break
}
return i
}
l=4
y=0
n=l0
o=l4
p=l2
q=l5
r=y
s=y
for{if base.B2i32(l==s)==0{t=r
c=0
for{if base.B2i32(l==c)==0{F=int32(*_u8(a,uint32(p+c)))
z=int32(*_u8(a,uint32(q+c)))
G=int32(*_u8(a,uint32(o+c)))
H=int32(*_u8(a,uint32(n+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
t=t+(A^B-B)
c=c+1
continue
}
break
break
}
n=n+l1
o=o+l
p=p+l3
q=q+l6
r=t
s=s+1
continue
}
break
break
}
return r
}
func Fn28445(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=4
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(16==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=4
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(16==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28446(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=16
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(4==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=16
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(4==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28447(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=8
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(32==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=8
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(32==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28448(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=32
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(8==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=32
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(8==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28449(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=16
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(64==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=16
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(64==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28457(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f,y,d,g,h,i,j,k,l,n,o,b,z,G,H,I int32
var A,B,p,C,e,q,r,s,t,u,v,w,x,c,D,J int32
var K,L,E,F int32
if l7==0{f=64
y=0
d=1
g=l0<<(uint(d)%32)
h=l2<<(uint(d)%32)
i=l4<<(uint(d)%32)
j=y
k=l5
l=y
for{if base.B2i32(f==l)==0{n=k
o=j
b=0
for{if base.B2i32(b==f)==0{z=int32(*_u8(a,uint32(n)))
G=int32(*_u16(a,uint32(h+b)))
H=int32(*_u16(a,uint32(i+b)))
I=int32(*_u16(a,uint32(g+b)))
A=int32(uint32(z*G+H*(64-z)+32)>>6)&65535-I
B=A>>31
n=n+1
o=A^B-B+o
b=b+2
continue
}
break
break
}
g=g+l1<<(uint(d)%32)
h=h+l3<<(uint(d)%32)
i=i+f
j=o
k=k+l6
l=l+1
continue
}
break
break
}
return j
}
p=64
C=0
e=1
q=l0<<(uint(e)%32)
r=l4<<(uint(e)%32)
s=l2<<(uint(e)%32)
t=C
u=l5
v=C
for{if base.B2i32(p==v)==0{w=u
x=t
c=0
for{if base.B2i32(c==p)==0{D=int32(*_u8(a,uint32(w)))
J=int32(*_u16(a,uint32(r+c)))
K=int32(*_u16(a,uint32(s+c)))
L=int32(*_u16(a,uint32(q+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
w=w+1
x=E^F-F+x
c=c+2
continue
}
break
break
}
q=q+l1<<(uint(e)%32)
r=r+p
s=s+l3<<(uint(e)%32)
t=x
u=u+l6
v=v+1
continue
}
break
break
}
return t
}
func Fn28458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=64
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(32==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=64
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(32==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28459(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=64
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(16==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=64
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(16==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28460(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f,y,d,g,h,i,j,k,l,n,o,b,z,G,H,I int32
var A,B,p,C,e,q,r,s,t,u,v,w,x,c,D,J int32
var K,L,E,F int32
if l7==0{f=32
y=0
d=1
g=l0<<(uint(d)%32)
h=l2<<(uint(d)%32)
i=l4<<(uint(d)%32)
j=y
k=l5
l=y
for{if base.B2i32(f==l)==0{n=k
o=j
b=0
for{if base.B2i32(b==f)==0{z=int32(*_u8(a,uint32(n)))
G=int32(*_u16(a,uint32(h+b)))
H=int32(*_u16(a,uint32(i+b)))
I=int32(*_u16(a,uint32(g+b)))
A=int32(uint32(z*G+H*(64-z)+32)>>6)&65535-I
B=A>>31
n=n+1
o=A^B-B+o
b=b+2
continue
}
break
break
}
g=g+l1<<(uint(d)%32)
h=h+l3<<(uint(d)%32)
i=i+f
j=o
k=k+l6
l=l+1
continue
}
break
break
}
return j
}
p=32
C=0
e=1
q=l0<<(uint(e)%32)
r=l4<<(uint(e)%32)
s=l2<<(uint(e)%32)
t=C
u=l5
v=C
for{if base.B2i32(p==v)==0{w=u
x=t
c=0
for{if base.B2i32(c==p)==0{D=int32(*_u8(a,uint32(w)))
J=int32(*_u16(a,uint32(r+c)))
K=int32(*_u16(a,uint32(s+c)))
L=int32(*_u16(a,uint32(q+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
w=w+1
x=E^F-F+x
c=c+2
continue
}
break
break
}
q=q+l1<<(uint(e)%32)
r=r+p
s=s+l3<<(uint(e)%32)
t=x
u=u+l6
v=v+1
continue
}
break
break
}
return t
}
func Fn28461(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=32
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(16==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=32
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(16==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=32
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(8==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=32
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(8==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28463(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f,y,d,g,h,i,j,k,l,n,o,b,z,G,H,I int32
var A,B,p,C,e,q,r,s,t,u,v,w,x,c,D,J int32
var K,L,E,F int32
if l7==0{f=16
y=0
d=1
g=l0<<(uint(d)%32)
h=l2<<(uint(d)%32)
i=l4<<(uint(d)%32)
j=y
k=l5
l=y
for{if base.B2i32(f==l)==0{n=k
o=j
b=0
for{if base.B2i32(b==f)==0{z=int32(*_u8(a,uint32(n)))
G=int32(*_u16(a,uint32(h+b)))
H=int32(*_u16(a,uint32(i+b)))
I=int32(*_u16(a,uint32(g+b)))
A=int32(uint32(z*G+H*(64-z)+32)>>6)&65535-I
B=A>>31
n=n+1
o=A^B-B+o
b=b+2
continue
}
break
break
}
g=g+l1<<(uint(d)%32)
h=h+l3<<(uint(d)%32)
i=i+f
j=o
k=k+l6
l=l+1
continue
}
break
break
}
return j
}
p=16
C=0
e=1
q=l0<<(uint(e)%32)
r=l4<<(uint(e)%32)
s=l2<<(uint(e)%32)
t=C
u=l5
v=C
for{if base.B2i32(p==v)==0{w=u
x=t
c=0
for{if base.B2i32(c==p)==0{D=int32(*_u8(a,uint32(w)))
J=int32(*_u16(a,uint32(r+c)))
K=int32(*_u16(a,uint32(s+c)))
L=int32(*_u16(a,uint32(q+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
w=w+1
x=E^F-F+x
c=c+2
continue
}
break
break
}
q=q+l1<<(uint(e)%32)
r=r+p
s=s+l3<<(uint(e)%32)
t=x
u=u+l6
v=v+1
continue
}
break
break
}
return t
}
func Fn28464(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=16
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(8==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=16
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(8==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28465(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=16
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(4==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=16
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(4==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28466(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f,y,d,g,h,i,j,k,l,n,o,b,z,G,H,I int32
var A,B,p,C,e,q,r,s,t,u,v,w,x,c,D,J int32
var K,L,E,F int32
if l7==0{f=8
y=0
d=1
g=l0<<(uint(d)%32)
h=l2<<(uint(d)%32)
i=l4<<(uint(d)%32)
j=y
k=l5
l=y
for{if base.B2i32(f==l)==0{n=k
o=j
b=0
for{if base.B2i32(b==f)==0{z=int32(*_u8(a,uint32(n)))
G=int32(*_u16(a,uint32(h+b)))
H=int32(*_u16(a,uint32(i+b)))
I=int32(*_u16(a,uint32(g+b)))
A=int32(uint32(z*G+H*(64-z)+32)>>6)&65535-I
B=A>>31
n=n+1
o=A^B-B+o
b=b+2
continue
}
break
break
}
g=g+l1<<(uint(d)%32)
h=h+l3<<(uint(d)%32)
i=i+f
j=o
k=k+l6
l=l+1
continue
}
break
break
}
return j
}
p=8
C=0
e=1
q=l0<<(uint(e)%32)
r=l4<<(uint(e)%32)
s=l2<<(uint(e)%32)
t=C
u=l5
v=C
for{if base.B2i32(p==v)==0{w=u
x=t
c=0
for{if base.B2i32(c==p)==0{D=int32(*_u8(a,uint32(w)))
J=int32(*_u16(a,uint32(r+c)))
K=int32(*_u16(a,uint32(s+c)))
L=int32(*_u16(a,uint32(q+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
w=w+1
x=E^F-F+x
c=c+2
continue
}
break
break
}
q=q+l1<<(uint(e)%32)
r=r+p
s=s+l3<<(uint(e)%32)
t=x
u=u+l6
v=v+1
continue
}
break
break
}
return t
}
func Fn28467(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=8
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(4==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=8
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(4==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28468(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=8
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(16==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=8
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(16==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28469(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=32
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(4==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=32
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(4==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28470(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=16
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(32==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=16
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(32==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28471(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=64
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(8==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=64
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(8==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28472(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=32
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(64==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=32
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(64==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28546(m*base.Module,l0 int32,l1 float64)float64{c:=m.M
var a,b,d,e float64
var f int32
a= *(*float64)(unsafe.Add(c,uint32(l0)+16))
b= *(*float64)(unsafe.Add(c,uint32(l0)+24))
if base.F64_gt(l1,b)!=0{d=b
}else{d=l1
}
if base.F64_lt(l1,a)!=0{e=a
}else{e=d
}
f= *(*int32)(unsafe.Add(c,uint32(l0)+32))
return base.F64_div(base.F64_mul(base.F64_sub(e,a),base.F64_convert_i32_s(f-1)),base.F64_sub(b,a))
}
func Fn28556(m*base.Module,l0 int32){a:=m.M
var c,e,d,f int32
var b int64
if l0!=0{c= *_i32(a,uint32(l0)+4)
if c!=0{e= *_i32(a,uint32(c-4))
Fn38023(m,e)
a=m.M
}else{}
d= *_i32(a,uint32(l0))
if d!=0{f= *_i32(a,uint32(d-4))
Fn38023(m,f)
a=m.M
}else{}
b=0
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
}else{}
return
}
func Fn28601(m*base.Module,l0 int32)int32{a:=m.M
var d,f,g,h,i,c,j,e,k,l,b int32
d=0
f= *_i32(a,uint32(l0)+uint32(_consts[205]))
if f!=0{c=0
}else{g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+uint32(_consts[206]))
if h==0{c=1
}else{i=int32(*_u8(a,uint32(l0)+uint32(_consts[194])))
c=base.B2i32(i==1)
}
}
if c==0{b=d
}else{j= *_i32(a,uint32(l0)+uint32(_consts[207]))
if j!=0{b=d
}else{e=1
k=int32(*_u8(a,uint32(l0)+uint32(_consts[194])))
if k==e{b=e
}else{l= *_i32(a,uint32(l0)+uint32(_consts[208]))
b=base.B2i32(1<l)
}
}
}
return b
}
func Fn28605(m*base.Module,l0 int32)int32{a:=m.M
var b,g,h,f,i,j,c,e,k,l,n,d int32
b=0
g=Fn27568(m,l0)
a=m.M
if g==b{c=b
}else{h= *_i32(a,uint32(l0)+uint32(_consts[207]))
if h!=0{c=b
}else{f=1
i=int32(*_u8(a,uint32(l0)+uint32(_consts[194])))
if i==f{c=f
}else{j= *_i32(a,uint32(l0)+uint32(_consts[208]))
c=base.B2i32(1<j)
}
}
}
if c==0{d=b
}else{e= *_i32(a,uint32(l0))
k= *_i32(a,uint32(e)+uint32(_consts[187]))
if k!=1{d=b
}else{l= *_i32(a,uint32(e)+uint32(_consts[209]))
if l!=1{d=b
}else{n= *_i32(a,uint32(e)+uint32(_consts[210]))
d=base.B2i32(n==0)
}
}
}
return d
}
func Fn28614(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var g,h,b,c int64
var i,d,e,f int32
g=int64(*_i32(a,uint32(l0)+52))
h=int64(*_i32(a,uint32(l0)+64))
i= *_i32(a,uint32(l0)+uint32(_consts[172]))
d=int32(*_u8(a,uint32(i)+69))
if d==1{b=30
}else{b=36
}
if d!=0{c=b
}else{c=15
}
e=129
if uint32(l1)<=uint32(e){f=e
}else{f=l1
}
return base.F64_div(base.F64_convert_i64_s(g*h*c>>3),base.F64_convert_i32_u(f-128))
}
func Fn28733(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,e,h,c,f,i int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
e=4
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),e,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+e
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{f=c+l4
i= *(*int32)(unsafe.Add(b,uint32(f)))
*(*int32)(unsafe.Add(b,uint32(f)))=int32(uint32(i)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28735(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,f,g,c,e,h int32
d=1
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28315(m,l0,l1<<(uint(d)%32),f,l3<<(uint(d)%32),8,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
h= *(*int32)(unsafe.Add(b,uint32(e)))
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(h)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28737(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,f,g,c,e,h int32
d=1
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28315(m,l0,l1<<(uint(d)%32),f,l3<<(uint(d)%32),16,32)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
h= *(*int32)(unsafe.Add(b,uint32(e)))
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(h)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28739(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,f,g,c,e,h int32
d=1
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28315(m,l0,l1<<(uint(d)%32),f,l3<<(uint(d)%32),64,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
h= *(*int32)(unsafe.Add(b,uint32(e)))
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(h)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28741(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,e,h,c,f,i int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
e=8
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),e,e)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{f=c+l4
i= *(*int32)(unsafe.Add(b,uint32(f)))
*(*int32)(unsafe.Add(b,uint32(f)))=int32(uint32(i)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,f,g,c,e,h int32
d=1
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28315(m,l0,l1<<(uint(d)%32),f,l3<<(uint(d)%32),16,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
h= *(*int32)(unsafe.Add(b,uint32(e)))
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(h)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28745(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,e,h,c,f,i int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
e=16
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),e,e)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{f=c+l4
i= *(*int32)(unsafe.Add(b,uint32(f)))
*(*int32)(unsafe.Add(b,uint32(f)))=int32(uint32(i)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28747(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,f,g,c,e,h int32
d=1
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28315(m,l0,l1<<(uint(d)%32),f,l3<<(uint(d)%32),32,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
h= *(*int32)(unsafe.Add(b,uint32(e)))
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(h)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28749(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,f,g,c,e,h int32
d=1
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28315(m,l0,l1<<(uint(d)%32),f,l3<<(uint(d)%32),32,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
h= *(*int32)(unsafe.Add(b,uint32(e)))
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(h)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28751(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,e,h,c,f,i int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
e=32
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),e,e)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{f=c+l4
i= *(*int32)(unsafe.Add(b,uint32(f)))
*(*int32)(unsafe.Add(b,uint32(f)))=int32(uint32(i)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,f,g,c,e,h int32
d=1
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28315(m,l0,l1<<(uint(d)%32),f,l3<<(uint(d)%32),64,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
h= *(*int32)(unsafe.Add(b,uint32(e)))
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(h)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28755(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,f,g,c,e,h int32
d=1
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28315(m,l0,l1<<(uint(d)%32),f,l3<<(uint(d)%32),64,32)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
h= *(*int32)(unsafe.Add(b,uint32(e)))
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(h)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28757(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,e,h,c,f,i int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
e=64
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),e,e)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{f=c+l4
i= *(*int32)(unsafe.Add(b,uint32(f)))
*(*int32)(unsafe.Add(b,uint32(f)))=int32(uint32(i)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28759(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,f,g,c,e,h int32
d=1
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28315(m,l0,l1<<(uint(d)%32),f,l3<<(uint(d)%32),128,32)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
h= *(*int32)(unsafe.Add(b,uint32(e)))
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(h)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28761(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,f,g,c,e,h int32
d=1
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28315(m,l0,l1<<(uint(d)%32),f,l3<<(uint(d)%32),128,64)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
h= *(*int32)(unsafe.Add(b,uint32(e)))
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(h)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28807(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28327(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28808(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28327(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28811(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28321(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28812(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28321(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28815(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28314(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28816(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28314(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28819(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28395(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28820(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28395(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28822(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28392(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28823(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28392(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28825(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28389(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28826(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28389(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28828(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28385(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28829(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28385(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28832(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28379(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28833(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28379(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28836(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28375(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28837(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28375(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28840(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28369(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28841(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28369(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28844(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28333(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28845(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28333(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28848(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28351(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28849(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28351(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28852(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28345(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28853(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28345(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28856(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28339(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28857(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28339(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28860(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28363(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28861(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28363(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28864(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28357(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28865(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28357(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28868(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28398(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28869(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28398(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28871(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28402(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28872(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28402(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28874(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28404(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28875(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28404(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28878(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28409(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28879(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28409(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28882(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28412(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28883(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28412(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28886(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28417(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,e,f,c,d,g int32
a=0
for{if a!=16{e= *(*int32)(unsafe.Add(b,uint32(l2+a)))
f=Fn28417(m,l0,l1,e,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=f
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
g= *(*int32)(unsafe.Add(b,uint32(d)))
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(g)>>2)
c=c+4
continue
}
break
break
}
return
}
func Fn28890(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,h,e,i,c,f,j,g int32
d=1
a=0
for{if a!=16{h= *(*int32)(unsafe.Add(b,uint32(l2+a)))
e=4
i=Fn28315(m,l0,l1<<(uint(d)%32),h,l3<<(uint(d)%32),e,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=i<<1
a=a+e
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{f=c+l4
j= *(*int32)(unsafe.Add(b,uint32(f)))
g=4
*(*int32)(unsafe.Add(b,uint32(f)))=int32(uint32(j)>>(uint(g)%32))
c=c+g
continue
}
break
break
}
return
}
func Fn28892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,h,c,e,i,f int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),8,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
i= *(*int32)(unsafe.Add(b,uint32(e)))
f=4
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(i)>>(uint(f)%32))
c=c+f
continue
}
break
break
}
return
}
func Fn28894(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,h,c,e,i,f int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),16,32)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
i= *(*int32)(unsafe.Add(b,uint32(e)))
f=4
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(i)>>(uint(f)%32))
c=c+f
continue
}
break
break
}
return
}
func Fn28896(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,h,c,e,i,f int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),64,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
i= *(*int32)(unsafe.Add(b,uint32(e)))
f=4
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(i)>>(uint(f)%32))
c=c+f
continue
}
break
break
}
return
}
func Fn28898(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,h,e,i,c,f,j,g int32
d=1
a=0
for{if a!=16{h= *(*int32)(unsafe.Add(b,uint32(l2+a)))
e=8
i=Fn28315(m,l0,l1<<(uint(d)%32),h,l3<<(uint(d)%32),e,e)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=i<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{f=c+l4
j= *(*int32)(unsafe.Add(b,uint32(f)))
g=4
*(*int32)(unsafe.Add(b,uint32(f)))=int32(uint32(j)>>(uint(g)%32))
c=c+g
continue
}
break
break
}
return
}
func Fn28900(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,h,c,e,i,f int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),16,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
i= *(*int32)(unsafe.Add(b,uint32(e)))
f=4
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(i)>>(uint(f)%32))
c=c+f
continue
}
break
break
}
return
}
func Fn28902(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,h,e,i,c,f,j,g int32
d=1
a=0
for{if a!=16{h= *(*int32)(unsafe.Add(b,uint32(l2+a)))
e=16
i=Fn28315(m,l0,l1<<(uint(d)%32),h,l3<<(uint(d)%32),e,e)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=i<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{f=c+l4
j= *(*int32)(unsafe.Add(b,uint32(f)))
g=4
*(*int32)(unsafe.Add(b,uint32(f)))=int32(uint32(j)>>(uint(g)%32))
c=c+g
continue
}
break
break
}
return
}
func Fn28904(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,h,c,e,i,f int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),32,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
i= *(*int32)(unsafe.Add(b,uint32(e)))
f=4
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(i)>>(uint(f)%32))
c=c+f
continue
}
break
break
}
return
}
func Fn28906(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,h,c,e,i,f int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),32,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
i= *(*int32)(unsafe.Add(b,uint32(e)))
f=4
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(i)>>(uint(f)%32))
c=c+f
continue
}
break
break
}
return
}
func Fn28908(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,h,e,i,c,f,j,g int32
d=1
a=0
for{if a!=16{h= *(*int32)(unsafe.Add(b,uint32(l2+a)))
e=32
i=Fn28315(m,l0,l1<<(uint(d)%32),h,l3<<(uint(d)%32),e,e)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=i<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{f=c+l4
j= *(*int32)(unsafe.Add(b,uint32(f)))
g=4
*(*int32)(unsafe.Add(b,uint32(f)))=int32(uint32(j)>>(uint(g)%32))
c=c+g
continue
}
break
break
}
return
}
func Fn28910(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,h,c,e,i,f int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),64,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
i= *(*int32)(unsafe.Add(b,uint32(e)))
f=4
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(i)>>(uint(f)%32))
c=c+f
continue
}
break
break
}
return
}
func Fn28912(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,h,c,e,i,f int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),64,32)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
i= *(*int32)(unsafe.Add(b,uint32(e)))
f=4
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(i)>>(uint(f)%32))
c=c+f
continue
}
break
break
}
return
}
func Fn28914(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,h,e,i,c,f,j,g int32
d=1
a=0
for{if a!=16{h= *(*int32)(unsafe.Add(b,uint32(l2+a)))
e=64
i=Fn28315(m,l0,l1<<(uint(d)%32),h,l3<<(uint(d)%32),e,e)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=i<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{f=c+l4
j= *(*int32)(unsafe.Add(b,uint32(f)))
g=4
*(*int32)(unsafe.Add(b,uint32(f)))=int32(uint32(j)>>(uint(g)%32))
c=c+g
continue
}
break
break
}
return
}
func Fn28916(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,h,c,e,i,f int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),128,32)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
i= *(*int32)(unsafe.Add(b,uint32(e)))
f=4
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(i)>>(uint(f)%32))
c=c+f
continue
}
break
break
}
return
}
func Fn28918(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,g,h,c,e,i,f int32
d=1
a=0
for{if a!=16{g= *(*int32)(unsafe.Add(b,uint32(l2+a)))
h=Fn28315(m,l0,l1<<(uint(d)%32),g,l3<<(uint(d)%32),128,64)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a+l4)))=h<<1
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{e=c+l4
i= *(*int32)(unsafe.Add(b,uint32(e)))
f=4
*(*int32)(unsafe.Add(b,uint32(e)))=int32(uint32(i)>>(uint(f)%32))
c=c+f
continue
}
break
break
}
return
}
func Fn28964(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28327(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28965(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28327(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28968(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28321(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28969(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28321(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28972(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28314(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28973(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28314(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28976(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28395(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28977(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28395(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28979(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28392(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28980(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28392(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28982(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28389(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28983(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28389(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28985(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28385(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28986(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28385(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28989(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28379(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28990(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28379(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28993(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28375(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28994(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28375(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28997(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28369(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn28998(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28369(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29001(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28333(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29002(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28333(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29005(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28351(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29006(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28351(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29009(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28345(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29010(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28345(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29013(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28339(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29014(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28339(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29017(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28363(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29018(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28363(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29021(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28357(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29022(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28357(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29025(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28398(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29026(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28398(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29028(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28402(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29029(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28402(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29031(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28404(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29032(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28404(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29035(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28409(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29036(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28409(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29039(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28412(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29040(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28412(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29043(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28417(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if c!=16{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29044(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,f,g,c,d,h,e int32
a=0
for{if a!=16{f= *(*int32)(unsafe.Add(b,uint32(l2+a)))
g=Fn28417(m,l0,l1,f,l3)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=g
a=a+4
continue
}
break
break
}
c=0
for{if base.B2i32(c==16)==0{d=c+l4
h= *(*int32)(unsafe.Add(b,uint32(d)))
e=4
*(*int32)(unsafe.Add(b,uint32(d)))=int32(uint32(h)>>(uint(e)%32))
c=c+e
continue
}
break
break
}
return
}
func Fn29054(m*base.Module,l0 int32){a:=m.M
var b,g,c,h,d,i,e,j int32
var f int64
b= *_i32(a,uint32(l0)+4)
if b!=0{g= *_i32(a,uint32(b-4))
Fn38023(m,g)
a=m.M
}else{}
c= *_i32(a,uint32(l0)+8)
if c!=0{h= *_i32(a,uint32(c-4))
Fn38023(m,h)
a=m.M
}else{}
d= *_i32(a,uint32(l0)+12)
if d!=0{i= *_i32(a,uint32(d-4))
Fn38023(m,i)
a=m.M
}else{}
e= *_i32(a,uint32(l0))
if e!=0{j= *_i32(a,uint32(e-4))
Fn38023(m,j)
a=m.M
}else{}
f=0
*_i64(a,uint32(l0)+8)=f
*_i64(a,uint32(l0))=f
return
}
func Fn29080(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,c,e,a int32
b= -1
c= *(*int32)(unsafe.Add(d,uint32(l0)+uint32(_consts[211])))
if c==0{a=b
}else{e=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[212]))))
if e!=0{a=b
}else{base.MemoryCopy(m,l1,c+1228,int32(148))
a=0
}
}
return a
}
func Fn29142(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
b=Fn26111(m,8,l2<<2)
a=m.M
*_i32(a,uint32(l0))=b
if b==0{goto a
}
b: *_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+12)=l2
return
a:c= *_i32(a,uint32(l1)+44)
Fn26098(m,c,2,8570745,0)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn29154(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int64
var e,f,d int32
b= *_i64(a,uint32(l0))
c= *_i64(a,uint32(l1))
if uint64(c)<uint64(b){return-1
}
if b!=c{return 1
}
e=int32(*_u16(a,uint32(l0)+8))
f=int32(*_u16(a,uint32(l1)+8))
if uint32(f)<uint32(e){d=1
}else{d= -1
}
return d
}
func Fn29163(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,a,c,f,d int32
e=m.G0
a=e-176
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+20))=240
*(*int32)(unsafe.Add(b,uint32(a)+16))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=1
if l1!=0{c= *(*int32)(unsafe.Add(b,uint32(l1)))
f= *(*int32)(unsafe.Add(b,uint32(l1)+4))
if uint32(c)<uint32(f){*(*int32)(unsafe.Add(b,uint32(l1)))=c+1
d=168
base.MemoryCopy(m,l1+c*d+8,a+8,d)
}else{}
}else{}
m.G0=a+176
return
}
func Fn29229(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a int32
var c,d int64
a=0
for{if a==16{break
}
c=int64(*(*int32)(unsafe.Add(b,uint32(l0+a))))
d=int64(uint64(c*5793+2048)>>12)
*(*uint32)(unsafe.Add(b,uint32(l1+a)))=uint32(d)
a=a+4
continue
break
}
return
}
func Fn29232(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
a=0
for{if a==128{break
}
c= *(*int32)(unsafe.Add(b,uint32(l0+a)))
*(*int32)(unsafe.Add(b,uint32(l1+a)))=c<<2
a=a+4
continue
break
}
return
}
func Fn29237(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var t,H,c,I,b,h,J,K,u,v,f,L,N,O,P,w int32
var x,y,Q,R,z,i,A,S,T,U,g,B,j,C,D,k int32
var l,n,V,d,W,E,F,o,G,X,Y,p,q,r,Z,aa int32
var e,ab,ac int32
var s int64
_=L
t=0
H=m.G0
c=H-320
m.G0=c
I=14
b=c+12
*_u8(a,uint32(b))=uint8(I)
h=(l3-4)&255
if uint32(h)<=11{J=int32(*_u8(a,uint32(h)+uint32(_consts[213])))
K=int32(*_u8(a,uint32(h)+uint32(_consts[214])))
u=K
v=J
}else{u=t
v=t
}
*_i32(a,uint32(b)+8)=v
*_i32(a,uint32(b)+4)=u
f=2
L=56
N= *(*int32)(unsafe.Add(a,_consts[215]))
*_i32(a,uint32(b)+12)=N
s=0
*_i64(a,uint32(b)+34)=s
*_i64(a,uint32(b)+26)=s
*_i64(a,uint32(b)+18)=s
O=int32(*_u8(a,uint32(l3)+uint32(_consts[216])))
P= *(*int32)(unsafe.Add(a,_consts[217]))
w=P-f
x=25278320
y=int32(*_u8(a,uint32(O+(w<<(uint(f)%32)+x))))
*_u8(a,uint32(b)+43)=uint8(y)
Q=int32(*_u8(a,uint32(l3)+uint32(_consts[218])))
R= *(*int32)(unsafe.Add(a,_consts[219]))
z=R-f
i=int32(*_u8(a,uint32(Q+(z<<(uint(f)%32)+x))))
*_u8(a,uint32(b)+42)=uint8(i)
A=w*5+z
S=int32(*_u8(a,uint32(A)+uint32(_consts[220])))
*_u8(a,uint32(b)+17)=uint8(S)
T=int32(*_u8(a,uint32(A)+uint32(_consts[221])))
*_u8(a,uint32(b)+16)=uint8(T)
U=int32(*_i8(a,uint32(y)+uint32(_consts[222])))
*_i32(a,uint32(b)+48)=U
g=int32(*_i8(a,uint32(i)+uint32(_consts[222])))
*_i32(a,uint32(b)+44)=g
B=0
if B<g{j=g
}else{j=B
}
if 12<=j{C=12
}else{C=j
}
D= *_i32(a,uint32(i<<2)+uint32(_consts[223]))
k=C
l=c+30
n=D
for{if k!=0{V=int32(*_i8(a,uint32(n)))
d=1
W=int32(uint32(V+d)>>(uint(d)%32))
*_u8(a,uint32(l))=uint8(W)
k=k-d
l=l+d
n=n+d
continue
}
break
break
}
E= *_i32(a,uint32(b)+48)
F=0
if F<E{o=E
}else{o=F
}
if 12<=o{G=12
}else{G=o
}
X=int32(*_u8(a,uint32(b)+43))
Y= *_i32(a,uint32(X<<2)+uint32(_consts[223]))
p=G
q=c+42
r=Y
for{if p!=0{Z=int32(*_i8(a,uint32(g+D-1)))
aa=int32(*_i8(a,uint32(r)))
e=1
ab=int32(uint32(Z+aa+e)>>(uint(e)%32))
*_u8(a,uint32(q))=uint8(ab)
p=p-e
q=q+e
r=r+e
continue
}
break
break
}
Fn29235(m,l0,l1,l2,c+12,c- -64,l4)
a=m.M
ac=m.ExcPending
if ac!=0{return
}
m.G0=c+320
return
}
func Fn29326(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,d int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l1)+4)
if c<b{return-1
}
if b<c{return 1
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l1))
if e<f{d= -1
}else{d=1
}
return d
}
func Fn29337(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,e,a,g,f,h int32
c=int32(*(*int16)(unsafe.Add(b,uint32(l1))))
d= -1
e=31
a=3
g=int32(uint32(c+int32(uint32(c^d)>>(uint(e)%32))+a)>>(uint(a)%32))
*(*uint16)(unsafe.Add(b,uint32(l0)))=uint16(g)
f=int32(*(*int16)(unsafe.Add(b,uint32(l1)+2)))
h=int32(uint32(f+int32(uint32(f^d)>>(uint(e)%32))+a)>>(uint(a)%32))
*(*uint16)(unsafe.Add(b,uint32(l0)+2))=uint16(h)
return
}
func Fn29341(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=0
d= *_i32(a,uint32(l0)+uint32(_consts[224]))
if d==b{c=b
}else{e= *_i32(a,uint32(l0))
f=int32(*_u8(a,uint32(l0)+uint32(_consts[225])))
g=int32(*_u8(a,uint32(e+f)+256))
if g!=3{c=b
}else{h= *_i32(a,uint32(l0)+uint32(_consts[226]))
c=base.B2i32(h<3)
}
}
return c
}
func Fn29351(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,b,c,h,d int32
e= *_i32(a,uint32(l0)+uint32(_consts[227]))
f=int32(*_i8(a,uint32(e+l2)))
g=int32(*_u8(a,uint32(l3)+uint32(_consts[228])))
b=1
c=g-b
h=int32(*_i8(a,uint32(l0+l1&31)+uint32(_consts[229])))
d=2
return int32(uint32(f)>>(uint(c)%32))&b|int32(uint32(h)>>(uint(c)%32))<<(uint(b)%32)&d|c<<(uint(d)%32)
}
func Fn29388(m*base.Module,l0 int32,l1 int32,l2 int64)int64{if 0<=l1{return l2<<7+(base.I64_extend_i32_s(l0)*base.I64_extend_i32_u(l1)+256)>>9
}
return l2<<7-(base.I64_extend_i32_s(l0)*base.I64_extend_i32_u(0-l1)+256)>>9
}
func Fn29395(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,g,f int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[230])))
c=int32(*_u8(a,uint32(l1)+uint32(_consts[231])))
if uint32(b)<uint32(c){goto a
}
d=c
b:e=base.B2i32(7<uint32(d))
switch l0{case 0,1,3:f=e
goto c
case 2:goto d
default:}
e:f=0
c:return f
a:d=b
goto b
d:if e==0{goto e
}
g= *_i32(a,uint32(l1<<4)+uint32(_consts[186]))
return base.B2i32(0<g)
}
func Fn29402(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(l0)+28)
j= *_i32(a,uint32(l0)+32)
Fn29403(m,b,c,d,e,f,g,h,i,j)
a=m.M
return 1
}
func Fn29414(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,h,i,c int32
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l0)+4)
b=int32(*_u8(a,uint32(l0)+40))
f=int32(*_u8(a,uint32(b)+uint32(_consts[232])))
if e+f<=d{g= *_i32(a,uint32(l1)+16)
h= *_i32(a,uint32(l0)+8)
i=int32(*_u8(a,uint32(b)+uint32(_consts[233])))
c=base.B2i32(h+i<=g)
}else{c=0
}
return c
}
func Fn29422(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,f,g,i,j,c,d int32
var h,k float64
b=0
e= *_i32(a,uint32(l1))
f=e+l2*240
g= *_i32(a,uint32(l0)+204)
if b<=l2{goto c
}
j= *_i32(a,uint32(g))
if uint32(f)<uint32(j){c=b
goto a
}
d:c=e+l2*240
a:if c==0{d=b
goto b
}
h= *_f64(a,uint32(c)+72)
k= *_f64(a,uint32(c)+56)
if base.F64_gt(h,k)==0{d=b
goto b
}
d=base.F64_ge(h,float64(0.5))
b:return d
c:i= *_i32(a,uint32(g)+4)
if uint32(f)<uint32(i){goto d
}
c=b
goto a
}
func Fn29468(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,e,G,H,ac,I,J,f,g,h,ad,ae,K,L,i,N int32
var j,k,l,n,af,ag,c,o,O,P,ah,Q,R,p,q,r int32
var ai,aj,S,T,s,U,t,u,v,w,ak,al,d,x,V,W int32
var am,X,Y,y,z,A,an,ao,Z,aa,B,ab,C,D,E,F int32
var ap,aq int32
switch l2-1{case 0:c= *_i32(a,uint32(l0+12))
o= *_i32(a,uint32(l0+4))
O= *_i32(a,uint32(l1)+44)
P= *_i32(a,uint32(l0)+44)
ah=int32(*_u8(a,uint32(l0)+140))
if ah&8==0{Q=0
if Q<c{R=c
}else{R=Q
}
p=R
q=O
r=P
for{if p==0{break
}
if o!=0{base.MemoryCopy(m,q,r,o)
}else{}
ai= *_i32(a,uint32(l1)+36)
aj= *_i32(a,uint32(l0)+36)
p=p-1
q=q+ai
r=r+aj
continue
break
}
}else{S=0
if S<c{T=c
}else{T=S
}
s=1
U=o<<(uint(s)%32)
t=T
u=O<<(uint(s)%32)
v=P<<(uint(s)%32)
for{if t==0{break
}
if U!=0{base.MemoryCopy(m,u,v,U)
}else{}
w=1
ak= *_i32(a,uint32(l1)+36)
al= *_i32(a,uint32(l0)+36)
t=t-w
u=u+ak<<(uint(w)%32)
v=v+al<<(uint(w)%32)
continue
break
}
}
return
case 1:d= *_i32(a,uint32(l0+12))
x= *_i32(a,uint32(l0+4))
V= *_i32(a,uint32(l1)+48)
W= *_i32(a,uint32(l0)+48)
am=int32(*_u8(a,uint32(l0)+140))
if am&8==0{X=0
if X<d{Y=d
}else{Y=X
}
y=Y
z=V
A=W
for{if y==0{break
}
if x!=0{base.MemoryCopy(m,z,A,x)
}else{}
an= *_i32(a,uint32(l1)+36)
ao= *_i32(a,uint32(l0)+36)
y=y-1
z=z+an
A=A+ao
continue
break
}
}else{Z=0
if Z<d{aa=d
}else{aa=Z
}
B=1
ab=x<<(uint(B)%32)
C=aa
D=V<<(uint(B)%32)
E=W<<(uint(B)%32)
for{if C==0{break
}
if ab!=0{base.MemoryCopy(m,D,E,ab)
}else{}
F=1
ap= *_i32(a,uint32(l1)+36)
aq= *_i32(a,uint32(l0)+36)
C=C-F
D=D+ap<<(uint(F)%32)
E=E+aq<<(uint(F)%32)
continue
break
}
}
return
default:b= *_i32(a,uint32(l0+8))
e= *_i32(a,uint32(l0+0))
G= *_i32(a,uint32(l1)+40)
H= *_i32(a,uint32(l0)+40)
ac=int32(*_u8(a,uint32(l0)+140))
if ac&8==0{I=0
if I<b{J=b
}else{J=I
}
f=J
g=G
h=H
for{if f==0{break
}
if e!=0{base.MemoryCopy(m,g,h,e)
}else{}
ad= *_i32(a,uint32(l1)+32)
ae= *_i32(a,uint32(l0)+32)
f=f-1
g=g+ad
h=h+ae
continue
break
}
}else{K=0
if K<b{L=b
}else{L=K
}
i=1
N=e<<(uint(i)%32)
j=L
k=G<<(uint(i)%32)
l=H<<(uint(i)%32)
for{if j==0{break
}
if N!=0{base.MemoryCopy(m,k,l,N)
}else{}
n=1
af= *_i32(a,uint32(l1)+32)
ag= *_i32(a,uint32(l0)+32)
j=j-n
k=k+af<<(uint(n)%32)
l=l+ag<<(uint(n)%32)
continue
break
}
}
return
}
}
func Fn29472(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{a:=m.M
var b,d,c,e,f int32
var g int64
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l4*12+l3<<2)+uint32(_consts[234]))
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32,int32)int64)(m,l1,l2,b,d-b,c,e-c)
a=m.M
return g
}
func Fn29500(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,b int32
c=1
d= *_i32(a,uint32(l0)+48)
e= *_i32(a,uint32(l0)+64)
if d!=e{b=c
}else{f= *_i32(a,uint32(l0)+56)
if d!=f{b=c
}else{g= *_i32(a,uint32(l0)+68)
h= *_i32(a,uint32(l0)+60)
b=base.B2i32(g!=h)
}
}
return b
}
func Fn29547(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b=int32(*_u8(a,uint32(l0)+2))
c=int32(*_u8(a,uint32(l0)))
d=int32(*_u8(a,uint32(c)+uint32(_consts[235])))
e=int32(*_u8(a,uint32(c)+uint32(_consts[236])))
if uint32(d)<uint32(e){f=d
}else{f=e
}
return base.B2i32(1<uint32(l1))&(base.B2i32(b==15)|base.B2i32(b==23))&base.B2i32(7<uint32(f))
}
func Fn29574(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,g,e,h,f int32
b=0
c= *_i32(a,uint32(l0)+4056)
d= *_i32(a,uint32(l0)+4060)
if d!=0{g=int32(*_u8(a,uint32(d)+132))
e=g
}else{e=b
}
if c!=0{h=int32(*_u8(a,uint32(c)+132))
f=h
}else{f=b
}
return f+e
}
func Fn29600(m*base.Module,l0 int32)int32{a:=m.M
var h,r,b,s,t,i,j,k,l,n,o,p,u,q,d,e int32
var f,v,w,x,c,g int32
h=0
r= *_i32(a,uint32(l0)+4048)
b= *_i32(a,uint32(r))
s=int32(*_u8(a,uint32(b)+155))
if s&64!=0{g=h
goto b
}
t=int32(*_u8(a,uint32(b)+24))
if t==2{g=h
goto b
}
i=0
j=int32(*_u8(a,uint32(b)+2))
if base.B2i32(j!=23)&base.B2i32(j!=15)!=0{c=i
goto a
}
k=int32(*_u8(a,uint32(b)))
l=int32(*_u8(a,uint32(k)+uint32(_consts[237])))
n=int32(*_u8(a,uint32(k)+uint32(_consts[238])))
if uint32(l)<uint32(n){goto c
}
o=n
d:if uint32(o)<2{c=i
goto a
}
p=1
u=int32(*_i8(a,uint32(b)+17))
if 0<u{goto e
}
q=p
f:d=b+16
e=q
g:if e==0{c=p
goto a
}
f=1
v=int32(*_i8(a,uint32(d)))
w= *_i32(a,uint32(l0)+uint32(_consts[239]))
x=int32(*_u8(a,uint32(w+v*36)+32))
if x!=f{d=d+f
e=e-f
goto g
}
c=0
a:g=c^1
b:return g
c:o=l
goto d
e:q=2
goto f
}
func Fn29617(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b=int32(*_u8(a,uint32(l0)+2))
c=int32(*_u8(a,uint32(l0)))
d=int32(*_u8(a,uint32(c)+uint32(_consts[240])))
e=int32(*_u8(a,uint32(c)+uint32(_consts[241])))
if uint32(d)<uint32(e){f=d
}else{f=e
}
return base.B2i32(1<uint32(l1))&(base.B2i32(b==15)|base.B2i32(b==23))&base.B2i32(7<uint32(f))
}
func Fn29656(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b=int32(*_u8(a,uint32(l0)+2))
c=int32(*_u8(a,uint32(l0)))
d=int32(*_u8(a,uint32(c)+uint32(_consts[242])))
e=int32(*_u8(a,uint32(c)+uint32(_consts[243])))
if uint32(d)<uint32(e){f=d
}else{f=e
}
return base.B2i32(1<uint32(l1))&(base.B2i32(b==15)|base.B2i32(b==23))&base.B2i32(7<uint32(f))
}
func Fn29672(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b int32
c= *_i32(a,uint32(l2<<2)+uint32(_consts[244]))
*_i32(a,uint32(l0)+8)=c
switch l1-1{case 0:b=18797
goto a
case 1:goto b
default:}
c:return
a: *_i32(a,uint32(l0)+8)=b
goto c
b:b=18798
goto a
}
func Fn29727(m*base.Module,l0 int32)int32{b:=m.M
var a int32
if 12<uint32(l0){goto a
}
if int32(1)<<(uint(l0)%32)&6160!=0{return 1024
}
a:if!(uint32((l0-17)&255)<2){a= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[245])))
return a
}
return 512
}
func Fn29770(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var c,a,b,d,e int32
c=m.G0
a=c-16
m.G0=a
if l3!=0{b=12809864
}else{b=25619984
}
d=m.T0[l0].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,b,0,a+12)
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn29788(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var b,f,g,c,d,a int32
b=0
if l1==255{a=b
}else{f= *(*int32)(unsafe.Add(e,uint32(l0)+uint32(_consts[172])))
g=int32(*(*uint8)(unsafe.Add(e,uint32(f)+60)))
if g==0{a=b
}else{c=1
if c<<(uint(l1)%32)&2033663!=0{d=int32(base.Ui32(int32(3083263))>>(uint(l1)%32))&c
}else{d=0
}
a=d
}
}
return a
}
func Fn29801(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a int32
c=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[246]))))
if c==2{a=0
Fn29802(m,l0,l0+475672,0,l1,a,a,a,a,a)
b=m.M
*(*int64)(unsafe.Add(b,uint32(l0)+uint32(_consts[247])))=base.I64_extend_i32_s(l1>>3+15)
}else{}
return
}
func Fn29811(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,b int32
a=l0-6
if int32(base.Ui32(int32(585))>>(uint(a)%32))&1!=0{d=int32(*(*uint8)(unsafe.Add(c,uint32(a&255)+uint32(_consts[248]))))
e=int32(*(*uint8)(unsafe.Add(c,uint32(d+l1*6)+uint32(_consts[249]))))
b=e
}else{b=255
}
return b
}
func Fn30103(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,g,e,f int32
c=0
b= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+4)=b
if b==c{e=c
f=0
}else{d= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(b)+8)
e=d
f=d+g<<3
}
*_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l0))=e
return
}
func Fn30176(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,d int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
if uint32(c)<uint32(b){return-1
}
if uint32(b)<uint32(c){return 1
}
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l1)+4)
if e<f{d= -1
}else{d=1
}
return d
}
func Fn30180(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,h,b,f int32
var d,i,g int64
c=0
*_i32(a,uint32(l1)+8)=c
*_i32(a,uint32(l1)+16)=l1
d=base.I64_extend_i32_s(l0)
e=4
if d!=0{goto b
}
c:h=Fn38022(m,e*base.I32_wrap_i64(d))
a=m.M
b=h
a: *_i32(a,uint32(l1))=b
if b!=0{goto d
}
f=c
e:return f
b:i=base.I64_div_u_s(int64(2147418112),d)
g=base.I64_extend_i32_u(e)
if 4294967295<uint64(d*g){b=c
goto a
}
if uint64(i)<uint64(g){b=c
goto a
}
goto c
d: *_i32(a,uint32(l1)+12)=l0
*_i32(a,uint32(l1)+4)=b
f=1
goto e
}
func Fn30259(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+20)=27
f= *_i32(a,uint32(b))
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn30260(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+20)=27
f= *_i32(a,uint32(b))
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn30365(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
var g,h int64
b= *_i32(a,uint32(l0)+364)
c= *_i32(a,uint32(l0)+24)
g= *_i64(a,uint32(c))
*_i64(a,uint32(b)+32)=g
Fn30369(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn30368(m,b,127,7)
a=m.M
e=m.ExcPending
if e==0{*_i64(a,uint32(b)+40)=0
f= *_i32(a,uint32(l0)+24)
h= *_i64(a,uint32(b)+32)
*_i64(a,uint32(f))=h
return
}
a:return
}
func Fn30405(m*base.Module,l0 int32){a:=m.M
var b,c int32
b=0
*_i32(a,uint32(l0)+216)=b
*_i32(a,uint32(l0)+416)=b
*_i32(a,uint32(l0)+144)=b
c= *_i32(a,uint32(l0)+440)
*_i32(a,uint32(c)+164)=b
*_i32(a,uint32(c)+24)=b
*_i64(a,uint32(c)+12)=0
return
}
func Fn30527(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,d,e,a,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
a=0
f= *(*int32)(unsafe.Add(b,uint32(l0)+432))
g= *(*int32)(unsafe.Add(b,uint32(f)+4))
m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,a,a,a,l1,l2,l3)
b=m.M
h=m.ExcPending
if h!=0{return
}
i=m.G0
m.G0=i+32
return
}
}
func Fn30531(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,d,e,a,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
a=0
f= *(*int32)(unsafe.Add(b,uint32(l0)+432))
g= *(*int32)(unsafe.Add(b,uint32(f)+8))
m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,a,a,a,l1,l2,l3)
b=m.M
h=m.ExcPending
if h!=0{return
}
i=m.G0
m.G0=i+32
return
}
}
func Fn30535(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,d,e,a,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
a=0
f= *(*int32)(unsafe.Add(b,uint32(l0)+432))
g= *(*int32)(unsafe.Add(b,uint32(f)+12))
m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,a,a,a,l1,l2,l3)
b=m.M
h=m.ExcPending
if h!=0{return
}
i=m.G0
m.G0=i+32
return
}
}
func Fn30615(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+8)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn30352(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn37793(m,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn30670(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+20)=46
f= *_i32(a,uint32(b))
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn30749(m*base.Module,l0 int32){b:=m.M
var c,d,e,a,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0==0{goto a
}
a= *(*int32)(unsafe.Add(b,uint32(l0)+24))
if a==0{goto a
}
m.T0[a].(func(*base.Module,int32))(m,l0)
b=m.M
f=m.ExcPending
if f!=0{goto c
}
a:g=m.G0
m.G0=g+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn30750(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+28)
c= *_i32(a,uint32(l0)+24)
if c!=0{goto b
}
c:if l1!=0{goto a
}
e= *_i32(a,uint32(b)+8)
m.T0[e].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
f=m.ExcPending
if f!=0{goto d
}
a:return
b:m.T0[c].(func(*base.Module,int32))(m,l0)
a=m.M
d=m.ExcPending
if d==0{goto c
}
d:return
}
func Fn30826(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l0)+36)
b= *_i32(a,uint32(l0)+32)
if uint32(c)<=uint32(b+3){*_i32(a,uint32(l0)+32)=b
return 0
}
d= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+32)=b+4
return d
}
func Fn30860(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
var c,d int64
*_i32(a,uint32(l1)+72)=1869968492
b= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1)+124)=b
c= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(l1)+108)=c
d= *_i64(a,uint32(l0)+28)
*_i64(a,uint32(l1)+116)=d
*_i32(a,uint32(l1)+124)=b& -2
return 0
}
func Fn30897(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d int32
if 0<=l1{a=l1+l2+32
b=0
if b<a{c=a
}else{c=b
}
return c&2147483584
}
d=0-(l2-l1+32)&-64
return d&(d>>31)
}
func Fn30898(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,c,d,a,e,f int32
if 0<=l1{b=32
c=l1+l2
if c<0{d=b
}else{d=c&-64|b
}
return d
}
a= -32
e=(l2-l1)& -64
if e<a{f=a
}else{f=e^a
}
return f
}
func Fn30900(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d int32
if 0<=l1{a=l1+l2+16
b=0
if b<a{c=a
}else{c=b
}
return c&2147483616
}
d=0-(l2-l1+16)&-32
return d&(d>>31)
}
func Fn30903(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d int32
if 0<=l1{a=l1+l2+63
b=0
if b<a{c=a
}else{c=b
}
return c&2147483584
}
d=0-(l2-l1+63)&-64
return d&(d>>31)
}
func Fn30956(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,b,f,g,c,h,i int32
d= *_i32(a,uint32(l0)+516)
if d==0{e= *_i32(a,uint32(l1)+8)
b=e+l2<<3
f= *_i32(a,uint32(b))
*_i32(a,uint32(b))=f+l3
}else{}
g= *_i32(a,uint32(l1)+16)
c=g+l2
h=int32(*_u8(a,uint32(c)))
i=h|8
*_u8(a,uint32(c))=uint8(i)
return
}
func Fn30958(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,b,f,g,c,h,i int32
d= *_i32(a,uint32(l0)+516)
if d!=7{e= *_i32(a,uint32(l1)+8)
b=e+l2<<3
f= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=f+l3
}else{}
g= *_i32(a,uint32(l1)+16)
c=g+l2
h=int32(*_u8(a,uint32(c)))
i=h|16
*_u8(a,uint32(c))=uint8(i)
return
}
func Fn31015(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,e,a,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
a=0
f= *(*int32)(unsafe.Add(b,uint32(l1)+52))
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,a,a,a)
b=m.M
h=m.ExcPending
if h!=0{return
}
*(*int32)(unsafe.Add(b,uint32(l0)+544))=g
i=m.G0
m.G0=i+32
return
}
}
func Fn31023(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+760)
g= *_i32(a,uint32(f)+3080)
h= *_i32(a,uint32(g)+8)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn31024(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+760)
g= *_i32(a,uint32(f)+3080)
h= *_i32(a,uint32(g)+12)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn31053(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+48)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+56)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31058(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+68)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31059(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+588)
if b!=0{goto b
}
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b)+72)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g==0{goto c
}
return
}
func Fn31064(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+600)
if b!=0{goto b
}
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b)+8)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g==0{goto c
}
return
}
func Fn31212(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0)+16)=l1
b=int32(*_u8(a,uint32(l1)+7))
c=int32(*_u8(a,uint32(l1)+6))
*_i64(a,uint32(l0)+32)=4294967295
*_i32(a,uint32(l0)+40)=int32(uint32(b|c<<8)>>1)
return 0
}
func Fn31232(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
*_i32(a,uint32(l0)+16)=l1
b= *_i32(a,uint32(l1)+12)
c=0
*_u8(a,uint32(l0)+32)=uint8(c)
d=8
*_i32(a,uint32(l0)+48)=int32(uint32((b^base.I32_rotr(b,int32(16)))&-16711936)>>(uint(d)%32))^base.I32_rotr(b,d)
return c
}
func Fn31245(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0)+16)=l1
b= *_i32(a,uint32(l1)+6)
*_i64(a,uint32(l0)+36)=0
c=8
*_i32(a,uint32(l0)+32)=int32(uint32((b^base.I32_rotr(b,int32(16)))&-16711936)>>(uint(c)%32))^base.I32_rotr(b,c)
return 0
}
func Fn31348(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,b,g,n,o,c,e,h,i,d,j,k,f,p int32
l=m.G0
b=l-16
m.G0=b
g=Fn31298(m,l0,l1,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
if g==0{goto d
}
a:m.G0=b+16
return g
c:return 0
d:o= *_i32(a,uint32(b)+12)
if uint32(l3)<2{f=l2
goto b
}
c=l2
e=o
h=l3
e:i=int32(*_u8(a,uint32(e)))
if i==0{f=c
goto b
}
*_u8(a,uint32(c))=uint8(i)
d=1
j=c+d
k=h-d
if uint32(d)<uint32(k){c=j
e=e+d
h=k
goto e
}
f=j
b:p=0
*_u8(a,uint32(f))=uint8(p)
goto a
goto a
}
func Fn31407(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,b int32
c= *_i32(a,uint32(l0)+4)
if c!=0{b=c
goto a
}
d= *_i32(a,uint32(l0))
e=Fn31421(m,l0+16,l1,d)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if e!=0{b=e
goto a
}
g=Fn31421(m,l0+52,l1,d)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
b=g
a:return b
b:return 0
}
func Fn31415(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=0
*_i32(a,uint32(l0)+140)=b
*_i32(a,uint32(l0)+112)=b
c= *_i32(a,uint32(l0)+12)
Fn31416(m,l0+28,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn31416(m,l0- -64,c)
a=m.M
e=m.ExcPending
if e==0{*_i64(a,uint32(l0)+12)=0
return
}
a:return
}
func Fn31432(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+52)
f= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(f)+56)
h= *_i32(a,uint32(g)+12)
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,e,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn31442(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+52)
b=0
g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(g)+56)
i= *_i32(a,uint32(h)+8)
m.T0[i].(func(*base.Module,int32,int32,int32))(m,f,b,b)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return 0
}
}
func Fn31520(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,e,f,g,h,i,d int32
c=0
if l1==c{d=c
goto a
}
b= *_i32(a,uint32(l0)+12)
e=int32(*_u16(a,uint32(b)+22))
f=int32(*_u16(a,uint32(b)+58))
g= *_i32(a,uint32(b)+4)
if uint32(l1+e+f)<=uint32(g){d=c
goto a
}
h=Fn30733(m,b,l1,0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
d=h
a:return d
b:return 0
}
func Fn31553(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c,f,g int32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+420)
*_i32(a,uint32(l0)+24)=d
e= *_i32(a,uint32(b)+424)
*_i32(a,uint32(l0)+28)=e
c= *_i32(a,uint32(b)+488)
f= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l0)+20)=f
g= *_i32(a,uint32(c)+28)
*_i32(a,uint32(l0)+16)=g
return 0
}
func Fn31598(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,B,k,l,b,n,o,C,D,g,h,p,q,r,s,t int32
var c,d,u,v,E,F,i,j,w,x,y,z,A,e int32
f= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(l1)+8)
if f!=B{goto c
}
if f==1{goto d
}
d= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l1))
if u<d{goto e
}
if d<u{goto f
}
if 0<d{goto g
}
h:e=0
a:return e
c:k=1
if f==k{goto i
}
l=k
j:return l
i:l= -1
goto j
d:b= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l0))
if n<b{goto k
}
if b<n{goto l
}
if 0<b{goto m
}
n:c=0
b:return c
k:c=1
goto b
l:c= -1
goto b
m:o=b<<2-4
C= *_i32(a,uint32(l1)+12)
D= *_i32(a,uint32(l0)+12)
g=o+C
h=D+o
p=b
o:q= *_i32(a,uint32(g))
r= *_i32(a,uint32(h))
if uint32(r)<uint32(q){goto p
}
if uint32(q)<uint32(r){goto q
}
s=4
t=p-1
if t!=0{g=g-s
h=h-s
p=t
goto o
}
goto n
p:c=1
goto b
q:c= -1
goto b
e:e=1
goto a
f:e= -1
goto a
g:v=d<<2-4
E= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(l1)+12)
i=v+E
j=F+v
w=d
r:x= *_i32(a,uint32(i))
y= *_i32(a,uint32(j))
if uint32(y)<uint32(x){goto s
}
if uint32(x)<uint32(y){goto t
}
z=4
A=w-1
if A!=0{i=i-z
j=j-z
w=A
goto r
}
goto h
s:e=1
goto a
t:e= -1
goto a
}
func Fn31604(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int64
b= *_i64(a,uint32(l0)+8)
c= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=c
d= *_i64(a,uint32(l0))
e= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=e
*_i64(a,uint32(l1))=d
*_i64(a,uint32(l1)+8)=b
return
}
func Fn31611(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,c,d,b int32
e= *_i32(a,uint32(l0)+8)
if e==1{b= -1
goto a
}
f= *_i32(a,uint32(l0))
if 1<f{goto b
}
g= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(g))
if uint32(l1)<uint32(c){b=1
goto a
}
if uint32(c)<uint32(l1){goto c
}
d=0
d:b=d
a:return b
b:return 1
c:d= -1
goto d
}
func Fn31624(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=0
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+8)=b
c= *_i32(a,uint32(l0)+4)
if c<=b{}else{d=c<<2
if d==0{}else{e= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,e,int32(0),d)
}
}
return
}
func Fn31675(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g int32
c=7
if uint32(c)<=uint32(l1){d=c
}else{d=l1
}
if l1!=0{b=d
}else{b=1
}
e=int32(*_u8(a,uint32(l0)+143))
if b!=e{*_u8(a,uint32(l0)+143)=uint8(b)
f=int32(*_u8(a,uint32(l0)+140))
g=f&253
*_u8(a,uint32(l0)+140)=uint8(g)
}else{}
return
}
func Fn31676(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
if l1!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+136)
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+136)=l1
f=int32(*_u8(a,uint32(l0)+140))
g=f&253
*_u8(a,uint32(l0)+140)=uint8(g)
goto b
c:c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+4)
m.T0[d].(func(*base.Module,int32))(m,b)
a=m.M
e=m.ExcPending
if e==0{goto d
}
return
}
func Fn31719(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+88)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,6,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return base.B2i32(g==366)
}
}
func Fn31747(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c,g,h int32
_=g
a=Fn34278(m,48)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:e=0
*(*uint8)(unsafe.Add(b,uint32(a)+8))=uint8(e)
*(*int32)(unsafe.Add(b,uint32(a)))=25833332
f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
*(*int32)(unsafe.Add(b,uint32(a)+4))=f
c=12
g=Fn34402(m,a+c,l0+c)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn31810(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l2))
if b<=0{goto b
}
c:return
b:c=Fn37990(m,l1,9401236)
a=m.M
if c==0{goto d
}
Fn31721(m,l0,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto c
d:Fn31688(m,l0,2,12)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn31688(m,l0,22,0)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn31884(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c,g,h int32
_=g
a=Fn34278(m,48)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:e=0
*(*uint8)(unsafe.Add(b,uint32(a)+8))=uint8(e)
*(*int32)(unsafe.Add(b,uint32(a)))=25837944
f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
*(*int32)(unsafe.Add(b,uint32(a)+4))=f
c=12
g=Fn34402(m,a+c,l0+c)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn31928(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+56)
g=m.T0[f].(func(*base.Module,int32,int64,int32,int32)int32)(m,l0,base.I64_extend_i32_s(l1),l2,l3)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31975(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l2))
if c<=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+112)
if b==0{goto d
}
Fn32666(m,l1,b+8,0,l2)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn31908(m,l0,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
goto c
d: *_i32(a,uint32(l2))=7
return
a:return
}
func Fn32116(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
var e float64
var f int64
b=Fn31669(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(b))=25842684
e= *_f64(a,uint32(l1)+232)
*_f64(a,uint32(b)+232)=e
f= *_i64(a,uint32(l1)+240)
*_i64(a,uint32(b)+240)=f
d=int32(*_u16(a,uint32(l1)+248))
*_u16(a,uint32(b)+248)=uint16(d)
return b
}
func Fn32125(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+80)
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+164)
h=m.T0[g].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn32127(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var b,c,d,e int32
var f float64
Fn31687(m,l0,l1)
a=m.M
b=m.ExcPending
if b!=0{return float64(0)
}
f= *_f64(a,uint32(l0)+128)
c= *_i32(a,uint32(l0)+68)
d= *_i32(a,uint32(l0)+64)
e=base.I32_div_s(c+d,int32(1000))
return base.F64_floor(base.F64_div(base.F64_add(base.F64_div(f,float64(1000)),base.F64_convert_i32_s(e)),float64(86400)))
}
func Fn32141(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var c,b,d,a int32
if 0<=l0{c=base.I32_div_s(l0,l1)
a=c
}else{b=1
d=base.I32_div_s(l0+b,l1)
a=d-b
}
if l2!=0{*(*int32)(unsafe.Add(e,uint32(l2)))=l0-l1*a
}else{}
return a
}
func Fn32240(m*base.Module)int32{a:=m.M
var b,d,e,f,c int32
b= *(*int32)(unsafe.Add(a,_consts[250]))
if b!=0{goto a
}
b:c=0
*(*int32)(unsafe.Add(a,_consts[251]))=c
*(*int32)(unsafe.Add(a,_consts[252]))=c
return 1
a:d=Fn32234(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f==0{*(*int32)(unsafe.Add(a,_consts[250]))=0
goto b
}
c:return 0
}
func Fn32261(m*base.Module)int32{a:=m.M
var b,c,d,e int32
b= *(*int32)(unsafe.Add(a,_consts[253]))
if b!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[253]))=0
return 1
a:c= *_i32(a,uint32(b))
if c!=0{goto c
}
d:Fn33742(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto e
}
goto b
c:Fn35245(m,c)
a=m.M
d=m.ExcPending
if d==0{goto d
}
e:return 0
}
func Fn32262(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
_,_,_,_=b,d,f,h
*_i32(a,uint32(l0))=25849160
b=Fn35521(m,l0+196)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+132)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+68)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn35521(m,l0+4)
a=m.M
i=m.ExcPending
if i==0{return l0
}
a:return 0
}
func Fn32278(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,g,h,a,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *(*int32)(unsafe.Add(b,uint32(l0)+140))
g=m.T0[f].(func(*base.Module,int32)int32)(m,l1)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
if g!=0{a=144
}else{a=4
}
i=m.G0
m.G0=i+32
return l0+a
}
}
func Fn32279(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,g,h,a,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *(*int32)(unsafe.Add(b,uint32(l0)+140))
g=m.T0[f].(func(*base.Module,int32)int32)(m,l1)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
if g!=0{a=212
}else{a=72
}
i=m.G0
m.G0=i+32
return l0+a
}
}
func Fn32282(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d,h,i int32
_,_=f,h
a=Fn34278(m,140)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c: *(*int32)(unsafe.Add(b,uint32(a)))=25849596
c=8
f=Fn35514(m,a+c,l0+c)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
d=76
h=Fn35514(m,a+d,l0+d)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn32312(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+12)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,b,f)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn32319(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,d,e,a,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
a=e-80
m.G0=a
f= *(*int32)(unsafe.Add(b,uint32(l0)))
g= *(*int32)(unsafe.Add(b,uint32(f)+44))
m.T0[g].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,a+8,l2)
b=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=a+80
return
}
}
func Fn32499(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,c int32
if 5<=uint32(l1){base.Wasm_trap_unreachable()
for{}
}else{*_i32(a,uint32(l0)+8)=l1
b=l1<<1
d=int32(*_u16(a,uint32(b)+uint32(_consts[254])))
*_u16(a,uint32(l0)+4)=uint16(d)
c=int32(*_u16(a,uint32(b)+uint32(_consts[255])))
*_u16(a,uint32(l0)+2)=uint16(c)
*_u16(a,uint32(l0))=uint16(c)
return
}
}
func Fn32565(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+1324)
f= *_i32(a,uint32(e)+36)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0+1324,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn32568(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
_,_,_,_=b,d,f,h
*_i32(a,uint32(l0))=25857024
b=Fn35521(m,l0+196)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+132)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+68)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn35521(m,l0+4)
a=m.M
i=m.ExcPending
if i==0{return l0
}
a:return 0
}
func Fn32702(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,f,b int32
a=int32(*(*int8)(unsafe.Add(c,uint32(l0)+8)))
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+9)))
if d!=0{b=a
}else{if a<2{b=1
}else{e=base.I32_rem_s(l1,a)
f=base.I32_rem_s(base.I32_extend16_s(e+a),a)
b=f+1
}
}
return b+(l1^ -1)
}
func Fn32703(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,f,b int32
a=int32(*(*int8)(unsafe.Add(c,uint32(l0)+4)))
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+5)))
if d!=0{b=a
}else{if a<2{b=1
}else{e=base.I32_rem_s(l1,a)
f=base.I32_rem_s(base.I32_extend16_s(e+a),a)
b=f+1
}
}
return b+(l1^ -1)
}
func Fn32718(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0))
switch c-1{case 0,1:goto b
default:}
a: *_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=2
return
b:b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(d)+4)
m.T0[e].(func(*base.Module,int32))(m,b)
a=m.M
f=m.ExcPending
if f==0{goto a
}
return
}
func Fn32771(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+44)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,base.I32_wrap_i64(l1),l2,l3)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn32805(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c,g,h int32
_=g
a=Fn34278(m,48)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:e=0
*(*uint8)(unsafe.Add(b,uint32(a)+8))=uint8(e)
*(*int32)(unsafe.Add(b,uint32(a)))=25862596
f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
*(*int32)(unsafe.Add(b,uint32(a)+4))=f
c=12
g=Fn34402(m,a+c,l0+c)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn32851(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
*_i32(a,uint32(l0))=25863940
b=int32(*_u8(a,uint32(l0)+40))
if b!=0{goto b
}
c: *_i32(a,uint32(l0))=25862932
e=int32(*_u8(a,uint32(l0)+12))
if e!=0{goto d
}
a:return l0
b:c= *_i32(a,uint32(l0)+32)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto c
}
e:return 0
d:f= *_i32(a,uint32(l0)+4)
Fn34280(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
goto a
goto a
}
func Fn32913(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
*_i32(a,uint32(l0)+28)=l4
*_i32(a,uint32(l0)+24)=0
*_i32(a,uint32(l0)+20)=l3
*_i64(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=25866260
return l0
}
func Fn32939(m*base.Module,l0 int32,l1 int32,l2 int32)int32{l:=m.M
var b,c,d,e,h,i,j,f,k,g,a int32
if l0|l1==0{a=1
goto a
}
b=0
if base.B2i32(l0!=b)^base.B2i32(l1!=b)!=0{a=b
goto a
}
if l0==l1{a=1
goto a
}
c=0
if l2==c{g=c
goto b
}
d=l0
e=l1
h=l2
c:i=int32(*(*uint8)(unsafe.Add(l,uint32(d))))
j=int32(*(*uint8)(unsafe.Add(l,uint32(e))))
if i==j{goto d
}
g=i-j
b:a=base.B2i32(g==0)
a:return a
d:f=1
k=h-f
if k!=0{d=d+f
e=e+f
h=k
goto c
}
g=c
goto b
}
func Fn33036(m*base.Module,l0 int32){a:=m.M
var c,b,d,e int32
c=0
*_i32(a,uint32(l0)+360)=c
*_i32(a,uint32(l0)+16)=c
b= *_i32(a,uint32(l0)+364)
if b!=0{*_i32(a,uint32(b)+132)=0
d=int32(*_u16(a,uint32(b)+8))
if d&1!=0{e=2
}else{e=d&30
}
*_u16(a,uint32(b)+8)=uint16(e)
}else{}
return
}
func Fn33109(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e,f,g,h,i int32
_=d
a=Fn34278(m,16)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return 0
a:return 0
b:d=Fn33103(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
if f<=0{goto d
}
g= *(*int32)(unsafe.Add(b,uint32(a)))
h= *(*int32)(unsafe.Add(b,uint32(g)+4))
m.T0[h].(func(*base.Module,int32))(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto c
d:return a
}
func Fn33132(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,b,i,g,d,j,k,l,e,f int32
c=0
h= *_i32(a,uint32(l1))
if c<h{f=c
}else{b= *_i32(a,uint32(l0)+108)
i= *_i32(a,uint32(l0)+116)
if i<=b{f=c
}else{*_i32(a,uint32(l0)+108)=b+1
g=l0+112
d=0
if b<d{e=d
}else{j= *_i32(a,uint32(g)+4)
if j<=b{e=d
}else{k= *_i32(a,uint32(g)+12)
l= *_i32(a,uint32(k+b<<2))
e=l
}
}
f=e
}
}
return f
}
func Fn33143(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c,g,h int32
_=g
a=Fn34278(m,48)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:e=0
*(*uint8)(unsafe.Add(b,uint32(a)+8))=uint8(e)
*(*int32)(unsafe.Add(b,uint32(a)))=25874956
f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
*(*int32)(unsafe.Add(b,uint32(a)+4))=f
c=12
g=Fn34402(m,a+c,l0+c)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn33171(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0)+12)=0
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=25875200
b=Fn34402(m,l0+16,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(l0)+52)=l2
if l2!=0{d= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=d+1
}else{}
return l0
}
func Fn33204(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
_,_,_=d,f,h
*_i32(a,uint32(l0))=25879052
b= *_i32(a,uint32(l0)+uint32(_consts[256]))
Fn34280(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+7272)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35905(m,l0+7212)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn35905(m,l0+7192)
a=m.M
i=m.ExcPending
if i==0{return l0
}
a:return 0
}
func Fn33218(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,d,e,q,f,g,r,h,k,b,l,n,o,c,i,p int32
var s int32
j= *_i32(a,uint32(l0)+736)
if j==0{goto b
}
d= *_i32(a,uint32(l0)+732)
e=j-1
q= *_i32(a,uint32(d)+8)
f=int32(*_i16(a,uint32(d)+4))
if f<0{goto c
}
g=f>>5
d:if uint32(g)<=uint32(e){c=65535
goto a
}
r= *_i32(a,uint32(d)+16)
if f&2!=0{goto e
}
h=r
f:k=h+e<<1
b=int32(*_u16(a,uint32(k)))
if b&63488!=55296{c=b
goto a
}
if b&1024==0{goto g
}
if e<=0{c=b
goto a
}
o=int32(*_u16(a,uint32(k-2)))
if o&64512!=55296{c=b
goto a
}
c=b+o<<10-56613888
a:i=c
h:if uint32(i)<65536{goto i
}
p= -2
j:s= *_i32(a,uint32(l0)+736)
*_i32(a,uint32(l0)+736)=p+s
return i
b:return-1
c:g=q
goto d
e:h=d+6
goto f
g:l=e+1
if l==g{c=b
goto a
}
n=int32(*_u16(a,uint32(h+l<<1)))
if n&64512!=56320{c=b
goto a
}
i=b<<10+n-56613888
goto h
i:p= -1
goto j
}
func Fn33245(m*base.Module,l0 int32)int32{a:=m.M
var b int64
b=0
*_i64(a,uint32(l0))=b
*_i64(a,uint32(l0)+156)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+32)=b
*_i32(a,uint32(l0)+40)=0
return l0
}
func Fn33289(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{b:=m.M
var d,a,c,e int32
d=m.G0
a=d-16
m.G0=a
c= *(*int32)(unsafe.Add(b,uint32(l0)+124))
if c!=0{goto a
}
b:m.G0=a+16
return l2
a: *(*int32)(unsafe.Add(b,uint32(a)+12))=0
Fn33290(m,l0,l1,c,l2,a+12)
b=m.M
e=m.ExcPending
if e==0{goto b
}
return 0
}
func Fn33292(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{b:=m.M
var d,a,c,e int32
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
c= *(*int32)(unsafe.Add(b,uint32(l0)+124))
if c!=0{goto a
}
b:m.G0=a+16
return l2
a:Fn33293(m,l0,l1,c,l2,a+12)
b=m.M
e=m.ExcPending
if e==0{goto b
}
return 0
}
func Fn33335(m*base.Module,l0 int32){a:=m.M
var c,d int32
var b int64
*_i32(a,uint32(l0)+72)= -1
c=2
*_u16(a,uint32(l0)+12)=uint16(c)
b=0
*_i64(a,uint32(l0)+76)=b
d=0
*_u8(a,uint32(l0)+4)=uint8(d)
*_i64(a,uint32(l0)+84)=b
*_i32(a,uint32(l0)+8)=26254004
*_i32(a,uint32(l0))=25880248
return
}
func Fn33350(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,c,e,f int32
_=e
d= *_i32(a,uint32(l2))
if d<=0{goto a
}
b:return l1
a:b=int32(*_u16(a,uint32(l1)+4))
if b&1!=0{goto c
}
c=b&30
d: *_u16(a,uint32(l1)+4)=uint16(c)
e=Fn35515(m,l1,l0+96,0)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
goto b
c:c=2
goto d
e:return 0
}
func Fn33351(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,c,e,f int32
_=e
d= *_i32(a,uint32(l2))
if d<=0{goto a
}
b:return l1
a:b=int32(*_u16(a,uint32(l1)+4))
if b&1!=0{goto c
}
c=b&30
d: *_u16(a,uint32(l1)+4)=uint16(c)
e=Fn35515(m,l1,l0+160,0)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
goto b
c:c=2
goto d
e:return 0
}
func Fn33361(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,d,h,i,b,e,f int32
c=0
g= *_i32(a,uint32(l0)+24)
d=int32(*_u8(a,uint32(g+int32(uint32(l1)>>24))))
if base.B2i32(d==c)&base.B2i32(2<=uint32(l1))==c{return l1&16777215|d<<24
}
h= *_i32(a,uint32(l0)+28)
if uint32(l1)<uint32(h){i= *_i32(a,uint32(l0)+32)
b=i
for{e= *_i32(a,uint32(b))
if uint32(e)<=uint32(l1|65535){b=b+4
continue
}
break
break
}
f=e<<24+l1
}else{f=l1
}
return f
}
func Fn33465(m*base.Module,l0 int32,l1 int32)int32{var a,b int64
var c int32
if l0!=38{a=int64(1)<<(uint(base.I64_extend_i32_u(l0))%64)
b=0
c=base.B2i32(a&17187585530!=b)|base.B2i32(l1<3)&base.B2i32(a&503840772!=b)
}else{c=0
}
return c
}
func Fn33475(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c,g,h int32
_=g
a=Fn34278(m,48)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:e=0
*(*uint8)(unsafe.Add(b,uint32(a)+8))=uint8(e)
*(*int32)(unsafe.Add(b,uint32(a)))=25883376
f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
*(*int32)(unsafe.Add(b,uint32(a)+4))=f
c=12
g=Fn34402(m,a+c,l0+c)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn33495(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,b,c,f,g int32
d=0
e=m.G0
b=e-32
m.G0=b
*_i32(a,uint32(b)+28)=d
c=b+12
*_u16(a,uint32(c)+12)=uint16(d)
*_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(c))=25842484
*_i32(a,uint32(c)+4)=d
f=Fn33496(m,l0,l1,l2,c,b+28)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=b+32
return f
}
func Fn33498(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var c,a,b,d,e,f,g,h int32
_=g
c=m.G0
a=c-32
m.G0=a
b=Fn32104(m,a+8,l3,l4)
d=m.ExcPending
if d!=0{goto a
}
e=Fn33496(m,l0,l1,l2,b,l4)
f=m.ExcPending
if f!=0{goto a
}
g=Fn32105(m,b)
h=m.ExcPending
if h==0{m.G0=a+32
return e
}
a:return 0
}
func Fn33501(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c,f,d,e,g,h int32
_=g
if l1<0{goto a
}
if l3<=l1{goto a
}
a=l2+l1<<6
c=0
f= *(*int32)(unsafe.Add(b,uint32(a)+8))
d=int32(*(*int16)(unsafe.Add(b,uint32(a)+4)))
if d<c{goto b
}
e=d>>5
c:g=Fn35560(m,l0,a,c,e)
b=m.M
h=m.ExcPending
if h!=0{goto d
}
a:return
b:e=f
goto c
d:return
}
func Fn33524(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h int32
c= *_i32(a,uint32(l0)+320)
if c!=0{goto c
}
d:b=Fn34278(m,564)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto e
}
b: *_i32(a,uint32(l0)+320)=b
return
c:d=Fn33454(m,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f==0{goto d
}
a:return
e:Fn33453(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn33537(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,c,d int32
e=l2
b=0
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+8)
c=int32(*_i16(a,uint32(l1)+4))
*_u8(a,uint32(l0)+12)=uint8(e)
if c<b{d=f
}else{d=c>>5
}
*_i32(a,uint32(l0)+8)=d
return l0
}
func Fn33556(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,g,B,C,D,E,F,G,o,h,p,H,c,i,q,r int32
var s,t,u,j,I,b,k,v,d,J,K,l,e,w,L,x int32
var N,f,n,O,y int32
var P float64
var z,Q,R int64
A=m.G0
g=A-16
m.G0=g
B= *_i32(a,uint32(l2))
if B<=0{C= *_i32(a,uint32(l0)+240)
if C<=l1{D= *_i32(a,uint32(l0)+152)
E=int32(*_i8(a,uint32(l0)+157))
F=int32(*_i8(a,uint32(l0)+156))
G=int32(*_i16(a,uint32(l0)+158))
b=D
k=F
v=E
d=G
}else{o=l1-1721424
P=Fn32142(m,base.F64_add(base.F64_mul(base.F64_convert_i32_s(o),float64(4)),float64(1464)),1461,g+12)
a=m.M
h=base.I32_trunc_sat_f64_s(P)
p=h-1
H=Fn32139(m,p,4)
a=m.M
c=o-H+p*-365
i=h&3
if i!=0{q=25842960
}else{q=25842928
}
if i!=0{r=2
}else{r=1
}
if i!=0{s=59
}else{s=60
}
if s<=c{t=r
}else{t=0
}
u=base.I32_div_s((c+t)*12+6,int32(367))
j=1
I=int32(*_i16(a,uint32(q+u<<(uint(j)%32))))
b=h
k=u
v=c-I+j
d=c+j
}
J= *_i32(a,uint32(l0)+244)
if b!=J{l=d
}else{K= *_i32(a,uint32(l0)+240)
if l1<K{l=d
}else{z=base.I64_extend_i32_s(b)-1
Q=Fn32140(m,z,400)
a=m.M
R=Fn32140(m,z,100)
a=m.M
l=d+base.I32_wrap_i64(Q-R)+2
}
}
e=1
*_u8(a,uint32(l0)+102)=uint8(e)
*_i32(a,uint32(l0)+12)=k
*_u8(a,uint32(l0)+123)=uint8(e)
*_i32(a,uint32(l0)+96)=k
*_i32(a,uint32(l0)+24)=v
w=257
*_u16(a,uint32(l0)+105)=uint16(w)
*_i32(a,uint32(l0)+28)=l
*_u8(a,uint32(l0)+119)=uint8(e)
*_i32(a,uint32(l0)+80)=b
*_u16(a,uint32(l0)+100)=uint16(w)
L=base.B2i32(0<b)
*_i32(a,uint32(l0)+4)=L
if 0<b{x=b
}else{x=e-b
}
*_i32(a,uint32(l0)+8)=x
}else{}
m.G0=g+16
N=257
*_u16(a,uint32(l0)+100)=uint16(N)
f= *_i32(a,uint32(l0)+80)
n=1911
O=base.B2i32(n<f)
*_i32(a,uint32(l0)+4)=O
if n<f{y=f-n
}else{y=1912-f
}
*_i32(a,uint32(l0)+8)=y
return
}
func Fn33586(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+36)
h=m.T0[g].(func(*base.Module,int32)int32)(m,l0)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if h!=0{b=3600000
}else{b=0
}
j=m.G0
m.G0=j+32
return b
}
}
func Fn33662(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+20)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn33663(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+24)
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn33664(m*base.Module,l0 int32,l1 int32,l2 float64,l3 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+28)
i=m.T0[h].(func(*base.Module,int32,int32,float64,int32)int32)(m,b,l1,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn33665(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+32)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,l1,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn33666(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+36)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,l1,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn33667(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+40)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,l1,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn33668(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+44)
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn33669(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+52)
m.T0[h].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
i=m.ExcPending
if i!=0{return
}
j=m.G0
m.G0=j+32
return
}
}
func Fn33754(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,f,p,q,r,s,t,c,u,g,v,w,x,y,z,h int32
var A,i,B,j,d,C,e,k,D,l,E,F,G,H,I,b int32
var n int32
if l0==l1{goto b
}
o= *_i32(a,uint32(l0))
f=4
p= *_i32(a,uint32(o-f))
q= *_i32(a,uint32(p)+4)
r= *_i32(a,uint32(l1))
s= *_i32(a,uint32(r-f))
t= *_i32(a,uint32(s)+4)
if q!=t{goto c
}
c=0
if l0==l1{goto d
}
u= *_i32(a,uint32(l0))
g=4
v= *_i32(a,uint32(u-g))
w= *_i32(a,uint32(v)+4)
x= *_i32(a,uint32(l1))
y= *_i32(a,uint32(x-g))
z= *_i32(a,uint32(y)+4)
if w!=z{b=c
goto a
}
h=int32(*_u16(a,uint32(l0)+8))
if h&1!=0{goto e
}
i=int32(*_u16(a,uint32(l1)+8))
if i&1!=0{b=c
goto a
}
B= *_i32(a,uint32(l0)+12)
j=base.I32_extend16_s(h)
if j<0{goto f
}
d=j>>5
g:C= *_i32(a,uint32(l1)+12)
e=base.I32_extend16_s(i)
if e<0{goto h
}
k=e>>5
i:if d!=k{b=c
goto a
}
D= *_i32(a,uint32(l1)+20)
if e&2!=0{goto j
}
l=D
k:E=Fn35533(m,l0+4,l,d)
a=m.M
if E==0{b=c
goto a
}
l:F= *_i32(a,uint32(l0)+68)
G= *_i32(a,uint32(l1)+68)
if F!=G{b=c
goto a
}
H= *_i32(a,uint32(l0)+72)
I= *_i32(a,uint32(l1)+72)
b=base.B2i32(H==I)
a:n=b
m:return n
b:return 1
c:return 0
d:n=1
goto m
e:A=int32(*_u16(a,uint32(l1)+8))
if A&1!=0{goto l
}
b=c
goto a
f:d=B
goto g
h:k=C
goto i
j:l=l1+10
goto k
}
func Fn33783(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
*_i32(a,uint32(l0))=25887940
*_f64(a,uint32(l0)+8)=l1
b= *_i32(a,uint32(l2))
c= *_i32(a,uint32(b)+12)
d=m.T0[c].(func(*base.Module,int32)int32)(m,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0)+16)=d
f= *_i32(a,uint32(l3))
g= *_i32(a,uint32(f)+12)
h=m.T0[g].(func(*base.Module,int32)int32)(m,l3)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l0)+20)=h
return l0
}
a:return 0
}
func Fn33799(m*base.Module,l0 int32)int32{b:=m.M
var d,a,e,f,g,h,c int32
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
if l0!=0{goto a
}
c= -1
b:m.G0=a+16
return c
a:e= *(*int32)(unsafe.Add(b,uint32(l0)))
f= *(*int32)(unsafe.Add(b,uint32(e)+96))
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,5,a+12)
b=m.M
h=m.ExcPending
if h==0{c=g
goto b
}
return 0
}
func Fn33812(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c,g,h int32
_=g
a=Fn34278(m,48)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:e=0
*(*uint8)(unsafe.Add(b,uint32(a)+8))=uint8(e)
*(*int32)(unsafe.Add(b,uint32(a)))=25888124
f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
*(*int32)(unsafe.Add(b,uint32(a)+4))=f
c=12
g=Fn34402(m,a+c,l0+c)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn33823(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,c,b,d,e,f,j,k,l,n int32
_=k
g=m.G0
h=m.G4
if g-h<65536{base.Wasm_trap_unreachable()
for{}
}else{i=m.G0
m.G0=i-32
c=0
*_i32(a,uint32(l0)+360)=c
*_i32(a,uint32(l0)+16)=c
b= *_i32(a,uint32(l0)+364)
if b!=0{*_i32(a,uint32(b)+132)=0
d=int32(*_u16(a,uint32(b)+8))
if d&1!=0{e=2
}else{e=d&30
}
*_u16(a,uint32(b)+8)=uint16(e)
}else{}
f= *_i32(a,uint32(l0)+376)
j= *_i32(a,uint32(f)+28)
k=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,f,l1,0)
a=m.M
l=m.ExcPending
if l!=0{return
}
n=m.G0
m.G0=n+32
return
}
}
func Fn33843(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,c,h,d,b int32
if l1!=0{goto b
}
c:b=0
a:return b
b:e= *_i32(a,uint32(l1))
if 0<e{b=0
goto a
}
if l0!=0{goto d
}
d=1
e: *_i32(a,uint32(l1))=d
goto c
d:f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+16)
c=m.T0[g].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto f
}
if c!=0{b=c
goto a
}
d=7
goto e
f:return 0
}
func Fn33899(m*base.Module,l0 int32){a:=m.M
var g,j,f,h,k,c,l,i,d,n,o,p,q,r,b,e int32
var s,t,u int32
g=0
j=m.G0
f=j-16
m.G0=f
*_i32(a,uint32(f)+12)=g
h=f+12
k= *_i32(a,uint32(h))
if k<=g{goto c
}
d:e=0
b:if e!=0{goto e
}
f:m.G0=f+16
return
c:if l0==0{goto g
}
c=3
l= *_i32(a,uint32(l0)+4)
if l!=944111087{b=c
goto a
}
i= *_i32(a,uint32(l0)+12)
if i==0{e=l0
goto b
}
d= *_i32(a,uint32(i))
if d==0{b=c
goto a
}
n= *_i32(a,uint32(d))
if n!=944111087{b=c
goto a
}
o=int32(*_u8(a,uint32(d)+4))
if o!=2{b=c
goto a
}
p=int32(*_u8(a,uint32(d)+5))
if p!=0{b=c
goto a
}
q=int32(*_u8(a,uint32(d)+6))
if q!=0{b=c
goto a
}
r=int32(*_u8(a,uint32(d)+7))
if r==0{e=l0
goto b
}
b=c
a: *_i32(a,uint32(h))=b
goto d
g:b=1
goto a
e:s= *_i32(a,uint32(e))
t= *_i32(a,uint32(s)+4)
m.T0[t].(func(*base.Module,int32))(m,e)
a=m.M
u=m.ExcPending
if u==0{goto f
}
return
}
func Fn33915(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f int32
var c int64
_=e
d=0
*_i32(a,uint32(l0))=25889192
*_i32(a,uint32(l0)+4)=657779934
b=l0+12
c=0
*_i64(a,uint32(b)+24)=c
*_u8(a,uint32(b)+20)=uint8(d)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=l0+64
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
*_i32(a,uint32(l0)+8)=0
e=Fn35438(m,b)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
*_i32(a,uint32(l0)+164)= -1
return l0
}
func Fn33923(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c int32
b= *_i32(a,uint32(l0)+380)
d= *_i32(a,uint32(l0)+384)
if b==d{return 0
}
c=int32(*_u16(a,uint32(b)))
if c&64512==56320{*_i32(a,uint32(l0)+380)=b+2
}else{}
return c
}
func Fn33952(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c,g int32
b=l0+380
d= *_i32(a,uint32(l0)+388)
if d==3{goto a
}
c=b
b:g= *_i32(a,uint32(c))
return g
a:e= *_i32(a,uint32(b))
if e!=0{c=l0+396
goto b
}
f= *_i32(a,uint32(l0+392))
return f
}
func Fn33957(m*base.Module,l0 int32)int32{a:=m.M
var c,f,g,h,d,e,b int32
c=0
f= *_i32(a,uint32(l0)+388)
if f!=0{b=c
}else{g= *_i32(a,uint32(l0)+384)
if 0<=g{b=c
}else{h= *_i32(a,uint32(l0)+380)
d=1
e=h-d
*_i32(a,uint32(l0)+384)=e
*_i32(a,uint32(l0)+380)=e
b=d
}
}
return b
}
func Fn33995(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,f,g,h,d int32
b=0
e=int32(*_u16(a,uint32(l0)+1110))
c=l1-e
if c<b{d=b
}else{f= *_i32(a,uint32(l0)+1112)
if f<=c{d=b
}else{g= *_i32(a,uint32(l0)+1104)
h= *_i32(a,uint32(g+c<<2))
d=h
}
}
return d
}
func Fn34015(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=d
*_i32(a,uint32(l0))=25890616
b=4
*_i32(a,uint32(l0-b))=25890584
c=l0-8
*_i32(a,uint32(c))=25890520
d=Fn35521(m,l0+b)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return c
}
func Fn34017(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
_=c
*_i32(a,uint32(l0)+4)=25890616
*_i32(a,uint32(l0))=25890584
b=l0-4
*_i32(a,uint32(b))=25890520
c=Fn35521(m,l0+8)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn33742(m,b)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn34018(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_=d
*_i32(a,uint32(l0))=25890616
b=4
*_i32(a,uint32(l0-b))=25890584
c=l0-8
*_i32(a,uint32(c))=25890520
d=Fn35521(m,l0+b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,c)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn34047(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+24)
m.T0[g].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{return
}
i=m.G0
m.G0=i+32
return
}
}
func Fn34060(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+24)
m.T0[g].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{return
}
i=m.G0
m.G0=i+32
return
}
}
func Fn34062(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,b,d,j,e,k,l,n,f,g int32
c=0
h= *_i32(a,uint32(l0)+4)
i=int32(*_u16(a,uint32(h)+1110))
b=l1-i
if b<c{g=c
}else{d= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(d)+4)
if j<=b{g=c
}else{e=0
if b<e{f=e
}else{k= *_i32(a,uint32(d)+4)
if k<=b{f=e
}else{l= *_i32(a,uint32(d)+12)
n= *_i32(a,uint32(l+b<<2))
f=n
}
}
g=f
}
}
return g
}
func Fn34075(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e int32
c=l3
b=Fn34166(m,l0,l1,0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
*_u8(a,uint32(b)+80)=uint8(c)
*_i32(a,uint32(b)+76)=l2
*_i32(a,uint32(b))=25891384
e= *_i32(a,uint32(l2+4)+1040)
*_i32(a,uint32(b)+72)=e
return b
}
func Fn34077(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
*_i32(a,uint32(l0))=25891384
c=int32(*_u8(a,uint32(l0)+80))
if c==0{goto b
}
b= *_i32(a,uint32(l0)+76)
if b==0{goto b
}
d=Fn33994(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g=Fn34167(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn33742(m,g)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
}
func Fn34120(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,f,d,g,h int32
_=g
b=Fn34278(m,228)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto c
}
b:return b
a:return 0
c:c=Fn34168(m,b,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(c))=25892536
d=76
g=Fn35408(m,c+d,l0+d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn34213(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n int32
_,_,_=d,h,l
*_i32(a,uint32(l0))=25894868
b=Fn34415(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34402(m,l0+4,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn34415(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn34402(m,l0+40,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn34415(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn34402(m,l0+76,j)
a=m.M
n=m.ExcPending
if n==0{return l0
}
a:return 0
}
func Fn34299(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c,g,h,i int32
*_i32(a,uint32(l0))=25895828
b= *_i32(a,uint32(l0)+8)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+4)
if c!=0{goto e
}
b:return l0
c:d=Fn32234(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f==0{goto d
}
a:return 0
e:g=Fn32234(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn33742(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn34300(m*base.Module,l0 int32){a:=m.M
var b,d,e,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=25895828
b= *_i32(a,uint32(l0)+8)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+4)
if c!=0{goto e
}
b:Fn33742(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
c:d=Fn32234(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f==0{goto d
}
a:return
e:g=Fn32234(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn33742(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn34305(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+52)
h=m.T0[g].(func(*base.Module,int32)int32)(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn34304(m,l0,h)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return j
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34310(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+72)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn34304(m,l0,h)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return j
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34311(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+60)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn34304(m,l0,h)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return j
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34321(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+24)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn34322(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+28)
m.T0[g].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{return
}
i=m.G0
m.G0=i+32
return
}
}
func Fn34323(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+32)
m.T0[g].(func(*base.Module,int32,int32,int32))(m,b,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return
}
i=m.G0
m.G0=i+32
return
}
}
func Fn34324(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+36)
m.T0[g].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{return
}
i=m.G0
m.G0=i+32
return
}
}
func Fn34326(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
*_i32(a,uint32(l3))= -126
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+16)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn34327(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
_=h
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+88)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return l0
}
}
func Fn34342(m*base.Module,l0 int32)int32{a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+4)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+18)=b
*_i32(a,uint32(l0))=25896328
return l0
}
func Fn34366(m*base.Module)int32{a:=m.M
var b,d,e,f,c int32
_=d
b= *(*int32)(unsafe.Add(a,_consts[257]))
if b!=0{goto a
}
b:c=0
*(*int32)(unsafe.Add(a,_consts[258]))=c
*(*int32)(unsafe.Add(a,_consts[257]))=c
return 1
a:d=Fn32234(m,b+4)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
Fn33742(m,b)
a=m.M
f=m.ExcPending
if f==0{goto b
}
c:return 0
}
func Fn34464(m*base.Module)int32{a:=m.M
var b,c,d,e int32
b= *(*int32)(unsafe.Add(a,_consts[259]))
if b!=0{goto a
}
b:return 1
a:c= *_i32(a,uint32(b))
if c!=0{goto c
}
d:Fn33742(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto e
}
*(*int32)(unsafe.Add(a,_consts[259]))=0
goto b
c:Fn35245(m,c)
a=m.M
d=m.ExcPending
if d==0{goto d
}
e:return 0
}
func Fn34493(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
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
return 0
}
func Fn34514(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,d,h,e,i,b,j,k,f int32
c=0
g= *_i32(a,uint32(l2))
if g<=c{goto a
}
f=c
b:return f
a:d= *_i32(a,uint32(l1))
h= *_i32(a,uint32(l1)+4)
e=d+h
i= *_i32(a,uint32(l0)+4)
b=0
j=Fn34564(m,i,b,d,e,b,b,l2)
a=m.M
k=m.ExcPending
if k==0{f=base.B2i32(j==e)
goto b
}
return 0
}
func Fn34524(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,g,b,h,d,i,j,k,e int32
c=0
f= *_i32(a,uint32(l2))
if f<=c{goto a
}
e=c
b:return e
a:g= *_i32(a,uint32(l0)+4)
b=0
h=int32(*_i8(a,uint32(l0)+8))
d= *_i32(a,uint32(l1))
i= *_i32(a,uint32(l1)+4)
j=Fn34572(m,g,b,h,d,d+i,b,b,l2)
a=m.M
k=m.ExcPending
if k==0{e=j
goto b
}
return 0
}
func Fn34551(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
_=g
*_i32(a,uint32(l0))=25935516
b= *_i32(a,uint32(l0)+52)
if b!=0{goto b
}
c:return l0
b:c= *_i32(a,uint32(b))
Fn35353(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(b)+4)
Fn34280(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn35874(m,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn33742(m,b)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return 0
}
func Fn34591(m*base.Module)float64{b:=m.M
var i,d,a,j,c,k,l int32
var e,f,g,n,o,h,p int64
_=k
i=m.G0
d=16
a=i-d
m.G0=a
j=m.G0
c=j-d
m.G0=c
if a!=0{*(*int64)(unsafe.Add(b,uint32(c)+8))=0
k=Fn37745(m,0,1000,c+8)
b=m.M
e= *(*int64)(unsafe.Add(b,uint32(c)+8))
f=1000000000
g=base.I64_div_u_s(e,f)
*(*int64)(unsafe.Add(b,uint32(a)))=g
l=base.I32_div_u_s(base.I32_wrap_i64(e-g*f),int32(1000))
*(*int64)(unsafe.Add(b,uint32(a)+8))=base.I64_extend_i32_u(l)
}else{}
m.G0=c+16
n= *(*int64)(unsafe.Add(b,uint32(a)))
o= *(*int64)(unsafe.Add(b,uint32(a)+8))
m.G0=a+16
h=1000
p=base.I64_div_s(o,h)
return base.F64_convert_i64_s(n*h+p)
}
func Fn34653(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+12)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn34692(m*base.Module,l0 int32)int32{a:=m.M
var d,b,c,e,f int32
d=0
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+232)=c
*_u8(a,uint32(b)+288)=uint8(d)
e= *_i32(a,uint32(l0)+20)
f=int32(*_u16(a,uint32(l0+e<<1+536)))
*_i32(a,uint32(b)+236)=f
return c
}
func Fn34776(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,f,d,e,g,h int32
_=g
b=int32(*_u16(a,uint32(l0)+204))
if b&1==0{goto a
}
b:return l1
a:c=0
f= *_i32(a,uint32(l0)+208)
d=base.I32_extend16_s(b)
if d<c{goto c
}
e=d>>5
d:g=Fn35560(m,l1,l0+200,c,e)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
goto b
c:e=f
goto d
e:return 0
}
func Fn34795(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+84)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,-1,0,l3)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn34796(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+84)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,0,l4)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn34855(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(f)+68)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l1,e,1)
a=m.M
i=m.ExcPending
if i!=0{return
}
*_i32(a,uint32(l0)+8)=h
j=m.G0
m.G0=j+32
return
}
}
func Fn34917(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0))
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,l1,l2+1,l3)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn34941(m*base.Module,l0 int32)int32{a:=m.M
var b int64
var c int32
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=25989008
b=0
*_i64(a,uint32(l0)+72)=b
c=2
*_u16(a,uint32(l0)+12)=uint16(c)
*_i32(a,uint32(l0)+8)=26254004
*_i32(a,uint32(l0))=26224112
*_i64(a,uint32(l0)+80)=b
*_i64(a,uint32(l0)+88)=b
return l0
}
func Fn34942(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
_=f
*_i32(a,uint32(l0))=26224112
b= *_i32(a,uint32(l0)+72)
if b!=0{goto b
}
c:d= *_i32(a,uint32(l0)+84)
Fn34280(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+8)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn34847(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return h
b:Fn33742(m,b)
a=m.M
c=m.ExcPending
if c==0{goto c
}
a:return 0
}
func Fn34981(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,c int32
b= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+12)
if b<d{c=65535
}else{e= *_i32(a,uint32(l0)+16)
if e<=b{c=65535
}else{f= *_i32(a,uint32(l0)+20)
g=int32(*_u16(a,uint32(f+b<<1)))
c=g
}
}
return c
}
func Fn34983(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,f,g,d int32
b= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+16)
if b<e{c=1
*_i32(a,uint32(l0)+8)=b+c
f= *_i32(a,uint32(l0)+20)
g=int32(*_u16(a,uint32(f+b<<(uint(c)%32))))
d=g
}else{d=65535
}
return d
}
func Fn35040(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l1)+8)
m.T0[f].(func(*base.Module,int32,int32,int32))(m,e,0,1114111)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn35062(m*base.Module)int32{a:=m.M
var b,d,c int32
b= *(*int32)(unsafe.Add(a,_consts[260]))
if b!=0{goto a
}
b:c=0
*(*int32)(unsafe.Add(a,_consts[261]))=c
base.MemoryFill(m,int32(28251080),c,int32(72))
return 1
a:Fn35230(m,b)
a=m.M
d=m.ExcPending
if d==0{*(*int32)(unsafe.Add(a,_consts[260]))=0
goto b
}
return 0
}
func Fn35087(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+28)
if b&14==0{goto a
}
*_i32(a,uint32(l2))=1
b:return
a:c=b&1
*_i32(a,uint32(l0)+48)=c<<3^8
if c==0{goto b
}
*_i32(a,uint32(l0)+52)=1
return
}
func Fn35100(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aA,aB,h,aC,b,i,l,aD,C,aE,aF,n,D,E,F,aG int32
var G,H,I,o,p,J,aH,q,K,L,N,O,P,d,e,aI int32
var Q,aJ,R,aK,S,aL,T,aM,U,aN,V,aO,W,aP,X,Y int32
var aQ,aR,aS,Z,r,s,aa,t,j,aT,c,k,u,aU,ab,aV int32
var aW,v,ac,ad,ae,aX,af,ag,ah,w,x,ai,aY,y,aj,ak int32
var al,am,an,f,g,aZ,ao,a0,ap,a1,aq,a2,ar,a3,as,a4 int32
var at,a5,au,a6,av,aw,a7,a8,a9,ax,z,A,ay,B,az int32
aA= *_i32(a,uint32(l0)+4)
aB= *_i32(a,uint32(aA)+48)
switch aB-8{case 0:goto h
case 1:goto i
default:az= -9
}
j:return az
i:j= *_i32(a,uint32(l0)+4)
aT= *_i32(a,uint32(j)+48)
if 8<=aT{goto k
}
ay= -9
l:B=ay
a:az=B
goto j
h:h= *_i32(a,uint32(l0)+4)
aC= *_i32(a,uint32(h)+48)
if 8<=aC{goto m
}
aa= -9
n:t=aa
b:return t
m:b= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+12)
if uint32(i)<=uint32(b){goto o
}
l=b+2
if uint32(i)<uint32(l){goto p
}
aF=int32(*_u8(a,uint32(b)+1))
n=int32(*_u8(a,uint32(b)))
D=aF|n<<8
if n&248==216{goto q
}
Z=D
r:r=Z
s=l
c: *_i32(a,uint32(l0)+8)=s
aa=r
goto n
o: *_i32(a,uint32(l1))=8
t=65535
goto b
p:aD=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(h)+37)=uint8(aD)
C=1
*_i32(a,uint32(l0)+8)=b+C
*_i32(a,uint32(l1))=11
aE= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(aE)+36)=uint8(C)
t=65535
goto b
q:if n&4!=0{goto d
}
E=b+4
if uint32(E)<=uint32(i){goto s
}
G=i-b
*_u8(a,uint32(h)+36)=uint8(G)
H=h+37
I=G&7
if I==0{goto t
}
o=H
p=b
J=I
u:aH=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(o))=uint8(aH)
q=1
K=o+q
L=p+q
N=J-q
if N!=0{o=K
p=L
J=N
goto u
}
O=K
P=L
v:if uint32(b-i)<=4294967288{goto w
}
x: *_i32(a,uint32(l1))=11
r=65535
s=i
goto c
d:aQ=2
*_u8(a,uint32(h)+36)=uint8(aQ)
aR=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(h)+37)=uint8(aR)
aS=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(h)+38)=uint8(aS)
*_i32(a,uint32(l1))=12
Z=65535
goto r
s:F=int32(*_u8(a,uint32(l)))
if F&252!=220{goto d
}
aG=int32(*_u8(a,uint32(b)+3))
r=aG|F<<8+D<<10-56613888
s=E
goto c
t:O=H
P=b
goto v
w:d=O
e=P
y:aI=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(d))=uint8(aI)
Q=1
aJ=int32(*_u8(a,uint32(e+Q)))
*_u8(a,uint32(d+Q))=uint8(aJ)
R=2
aK=int32(*_u8(a,uint32(e+R)))
*_u8(a,uint32(d+R))=uint8(aK)
S=3
aL=int32(*_u8(a,uint32(e+S)))
*_u8(a,uint32(d+S))=uint8(aL)
T=4
aM=int32(*_u8(a,uint32(e+T)))
*_u8(a,uint32(d+T))=uint8(aM)
U=5
aN=int32(*_u8(a,uint32(e+U)))
*_u8(a,uint32(d+U))=uint8(aN)
V=6
aO=int32(*_u8(a,uint32(e+V)))
*_u8(a,uint32(d+V))=uint8(aO)
W=7
aP=int32(*_u8(a,uint32(e+W)))
*_u8(a,uint32(d+W))=uint8(aP)
X=8
Y=e+X
if Y!=i{d=d+X
e=Y
goto y
}
goto x
k:c= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0)+12)
if uint32(k)<=uint32(c){goto z
}
u=c+2
if uint32(k)<uint32(u){goto A
}
aW=int32(*_u8(a,uint32(c)))
v=int32(*_u8(a,uint32(c)+1))
ac=aW|v<<8
if v&248==216{goto B
}
ax=ac
C:z=ax
A=u
e: *_i32(a,uint32(l0)+8)=A
ay=z
goto l
z: *_i32(a,uint32(l1))=8
B=65535
goto a
A:aU=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(j)+37)=uint8(aU)
ab=1
*_i32(a,uint32(l0)+8)=c+ab
*_i32(a,uint32(l1))=11
aV= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(aV)+36)=uint8(ab)
B=65535
goto a
B:if v&4!=0{goto f
}
ad=c+4
if uint32(ad)<=uint32(k){goto D
}
af=k-c
*_u8(a,uint32(j)+36)=uint8(af)
ag=j+37
ah=af&7
if ah==0{goto E
}
w=ag
x=c
ai=ah
F:aY=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(w))=uint8(aY)
y=1
aj=w+y
ak=x+y
al=ai-y
if al!=0{w=aj
x=ak
ai=al
goto F
}
am=aj
an=ak
G:if uint32(c-k)<=4294967288{goto H
}
g: *_i32(a,uint32(l1))=11
z=65535
A=k
goto e
f:a7=2
*_u8(a,uint32(j)+36)=uint8(a7)
a8=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(j)+37)=uint8(a8)
a9=int32(*_u8(a,uint32(c)+1))
*_u8(a,uint32(j)+38)=uint8(a9)
*_i32(a,uint32(l1))=12
ax=65535
goto C
D:ae=int32(*_u8(a,uint32(c)+3))
if ae&252!=220{goto f
}
aX=int32(*_u8(a,uint32(u)))
z=aX|ae<<8+ac<<10-56613888
A=ad
goto e
E:am=ag
an=c
goto G
H:f=am
g=an
I:aZ=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(f))=uint8(aZ)
ao=1
a0=int32(*_u8(a,uint32(g+ao)))
*_u8(a,uint32(f+ao))=uint8(a0)
ap=2
a1=int32(*_u8(a,uint32(g+ap)))
*_u8(a,uint32(f+ap))=uint8(a1)
aq=3
a2=int32(*_u8(a,uint32(g+aq)))
*_u8(a,uint32(f+aq))=uint8(a2)
ar=4
a3=int32(*_u8(a,uint32(g+ar)))
*_u8(a,uint32(f+ar))=uint8(a3)
as=5
a4=int32(*_u8(a,uint32(g+as)))
*_u8(a,uint32(f+as))=uint8(a4)
at=6
a5=int32(*_u8(a,uint32(g+at)))
*_u8(a,uint32(f+at))=uint8(a5)
au=7
a6=int32(*_u8(a,uint32(g+au)))
*_u8(a,uint32(f+au))=uint8(a6)
av=8
aw=g+av
if aw!=k{f=f+av
g=aw
goto I
}
goto g
goto g
}
func Fn35115(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,c int32
d= *_i32(a,uint32(l0)+28)
b=d&15
if uint32(b)<=1{e=0
*_u8(a,uint32(l0)+36)=uint8(e)
c=16777216
*_i32(a,uint32(l0)+44)=c
*_i32(a,uint32(l0)+52)=b<<28|c
return
}
*_i32(a,uint32(l2))=1
return
}
func Fn35116(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
if l1<=1{goto b
}
a:c= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=c&-268435456|16777216
c:return
b:b=0
*_u8(a,uint32(l0)+36)=uint8(b)
*_i32(a,uint32(l0)+44)=16777216
if l1==1{goto c
}
goto a
goto a
}
func Fn35232(m*base.Module,l0 int32)int32{c:=m.M
var d,a,g,h,e,j,i,f,b int32
d= -1
if l0==0{b=d
}else{a= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if a==0{b=d
}else{g= *(*int32)(unsafe.Add(c,uint32(l0)+24))
if g<0{b=d
}else{h=0
if a==h{f=h
}else{e=int32(*(*uint16)(unsafe.Add(c,uint32(a))))
j=int32(*(*uint8)(unsafe.Add(c,uint32(a)+8)))
if j==0{f=e
}else{i=8
f=e<<(uint(i)%32)|int32(uint32(e&65280)>>(uint(i)%32))
}
}
b=g-f&65535
}
}
}
return b
}
func Fn35325(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,c,i,b,d,e,f,j,g,k int32
h= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(h))
i=int32(*_u8(a,uint32(c)))
if i==0{return 0
}
b=c
d=0
for{e=1
f=d+e
j=Fn37997(m,b)
a=m.M
g=j+b+e
k=int32(*_u8(a,uint32(g)))
if k!=0{b=g
d=f
continue
}
break
break
}
return f
}
func Fn35363(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f int32
c=int32(*_u8(a,uint32(l1)+4))
if c!=0{goto b
}
Fn35361(m,63,9067473)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn35361(m,b,9058659)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:d= *_i32(a,uint32(l1))
b=Fn37805(m,l0,d)
a=m.M
if b!=0{goto c
}
return
a:return
}
func Fn35385(m*base.Module)int32{b:=m.M
var d,a,e,f,g,c int32
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
e=Fn35386(m,a+12)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *(*int32)(unsafe.Add(b,_consts[262]))
m.G0=a+16
if e!=0{c=g
}else{c=0
}
return c
}
func Fn35389(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+28)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,b,f)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn35565(m*base.Module,l0 int32)int32{e:=m.M
var o,f,a,p,b,c,h,q,i,g,j,r,k,l,d,n int32
o= *(*int32)(unsafe.Add(e,uint32(l0)+16))
f=int32(*(*int16)(unsafe.Add(e,uint32(l0)+4)))
if f&2!=0{a=l0+6
}else{a=o
}
p= *(*int32)(unsafe.Add(e,uint32(l0)+8))
if f<0{b=p
}else{b=f>>5
}
c=0
if a==c{d=c
}else{h=32
q=base.I32_div_s(b-h,h)
if b<=0{d=c
}else{i=1
g=a
j=c
for{r=int32(*(*uint16)(unsafe.Add(e,uint32(g))))
k=r+j*37
l=g+(q<<(uint(i)%32)+2)
if uint32(l)<uint32(a+b<<(uint(i)%32)){g=l
j=k
continue
}
break
break
}
d=k
}
}
if uint32(d)<=1{n=1
}else{n=d
}
return n
}
func Fn35566(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a,e,f,g,h int32
c=l1
d=m.G0
a=d-16
m.G0=a
*(*uint16)(unsafe.Add(b,uint32(a)+14))=uint16(c)
e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
f=Fn35502(m,e,a+14,0,1)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
h=int32(*(*uint8)(unsafe.Add(b,uint32(f)+4)))
m.G0=a+16
return base.B2i32(h&17==0)
}
func Fn35629(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,g,e,h,i,j,b,k,l,f,n,c int32
d=0
if 65535<l1{c=d
}else{if uint32(l1)<=55295{g=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[263])))
b=l1&31+g<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{e=640
}else{e=0
}
h=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+e)+uint32(_consts[263])))
b=l1&31+h<<2
}else{if 1114111<uint32(l1){b=6052
}else{i=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[264])))
j=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+i<<1)+uint32(_consts[263])))
b=l1&31+j<<2
}
}
}
k=int32(*_u16(a,uint32(b<<1)+uint32(_consts[263])))
l= *_i32(a,uint32(k<<2)+uint32(_consts[265]))
f=int32(uint32(l)>>5)&31
if 9<uint32(f){c=d
}else{n= *_i32(a,uint32(f<<2)+uint32(_consts[266]))
c=n
}
}
return c
}
func Fn35699(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=0
f= *_i32(a,uint32(l1))
if f<=b{c= *_i32(a,uint32(l0)+12)
if c&-268435456!=1879048192{*_i32(a,uint32(l1))=17
}else{}
d=4
e=c<<(uint(d)%32)>>(uint(d)%32)
}else{e=b
}
return e
}
func Fn35700(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,d int32
b=0
e= *_i32(a,uint32(l1))
if e<=b{c= *_i32(a,uint32(l0)+12)
if c&-268435456!=1879048192{*_i32(a,uint32(l1))=17
}else{}
d=c&268435455
}else{d=b
}
return d
}
func Fn35712(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,c,a,e,f int32
d=m.G0
c=16
a=d-c
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
e= *(*int32)(unsafe.Add(b,uint32(l0)+16))
f=Fn35710(m,l0,e,a+8,a+12)
b=m.M
m.G0=a+c
return f
}
func Fn35724(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+44)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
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
return 0
}
func Fn35751(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=d
*_i32(a,uint32(l0))=26274720
b= *_i32(a,uint32(l0)+100)
if b==0{goto a
}
if b==l0+68{goto a
}
Fn34280(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
a:d=Fn35521(m,l0+4)
a=m.M
e=m.ExcPending
if e==0{return l0
}
b:return 0
}
func Fn35770(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var a,b,d,c,e int32
a=l0
b=l1
a:d=int32(*(*uint16)(unsafe.Add(f,uint32(b))))
c=int32(*(*uint16)(unsafe.Add(f,uint32(a))))
if c==0{goto b
}
e=2
if d==c{a=a+e
b=b+e
goto a
}
b:return c-d
}
func Fn35808(m*base.Module,l0 int32)int64{a:=m.M
var b,c,f,g,d,h,e int32
b= *_i32(a,uint32(l0)+88)
if b<0{c= *_i32(a,uint32(l0)+92)
f= *_i32(a,uint32(l0)+60)
g=Fn37997(m,c+f)
a=m.M
d=g+c
*_i32(a,uint32(l0)+88)=d
h= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=h& -3
e=d
}else{e=b
}
return base.I64_extend_i32_s(e)
}
func Fn35816(m*base.Module,l0 int32,l1 int64,l2 int32)int32{f:=m.M
var a,b,c int64
var g,d,e int32
_=g
a=int64(*(*int32)(unsafe.Add(f,uint32(l0)+44)))
if l1<a{b=l1
}else{b=a
}
g=base.B2i32(l1<0)
if l1<0{d=0
}else{d=base.I32_wrap_i64(b)
}
*(*int32)(unsafe.Add(f,uint32(l0)+40))=d
if l1<0{c=0
}else{c=b
}
if l2!=0{e=base.B2i32(c<a)
}else{e=base.B2i32(0<c)
}
return e
}
func Fn35861(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var e,a,c,f int32
var d int64
e=m.G0
a=e-16
m.G0=a
d= *(*int64)(unsafe.Add(b,uint32(l1)))
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
*(*int64)(unsafe.Add(b,uint32(a)))=d
c=1
Fn35862(m,l0,a,c,c,l2,l3,l4)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn35863(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,e int32
var c int64
d=m.G0
a=d-16
m.G0=a
c= *(*int64)(unsafe.Add(b,uint32(l1)))
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
Fn35862(m,l0,a,1,0,l2,l3,l4)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn35864(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,a,e int32
var c int64
d=m.G0
a=d-16
m.G0=a
c= *(*int64)(unsafe.Add(b,uint32(l1)))
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
Fn35862(m,l0,a,0,1,l2,l3,l4)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn35865(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var c,e,a,f int32
var d int64
c=0
e=m.G0
a=e-16
m.G0=a
d= *(*int64)(unsafe.Add(b,uint32(l1)))
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
*(*int64)(unsafe.Add(b,uint32(a)))=d
Fn35862(m,l0,a,c,c,l2,l3,l4)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn35914(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var a,f,b,g,h,c,d int32
a=0
f=m.G0
b=f-16
m.G0=b
g=Fn35915(m,l0,l1,b+12,a,a,a,a,l2)
e=m.M
h=m.ExcPending
if h!=0{return 0
}
c= *(*int32)(unsafe.Add(e,uint32(b)+12))
m.G0=b+16
if c!=0{d=c
}else{d=g
}
return d
}
func Fn35919(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f int32
if l0!=0{goto c
}
d:return
c:b= *_i32(a,uint32(l0))
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+8)
if c!=0{goto g
}
a:Fn36083(m,l0,0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
goto d
e:Fn36083(m,b,0)
a=m.M
d=m.ExcPending
if d==0{goto f
}
b:return
g:Fn36083(m,c,0)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
goto a
goto a
}
func Fn36102(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,e,f,c,g,h int32
d=m.G0
a=d-16
m.G0=a
e=Fn14043(m,l0,3,0)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if l1!=0{goto b
}
c=0
c: *(*int32)(unsafe.Add(b,uint32(a)))=e&-5|c
g=Fn14043(m,l0,4,a)
b=m.M
h=m.ExcPending
if h==0{m.G0=a+16
return g
}
a:return 0
b:c=4
goto c
}
func Fn36132(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,f,g,e,b int32
a=0
if l1<=a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+388))
if c==0{b=a
}else{f= *(*int32)(unsafe.Add(d,uint32(c)+12))
if f<l1{b=a
}else{g= *(*int32)(unsafe.Add(d,uint32(c)+20))
e=92
b=g+l1*e-e
}
}
}
return b
}
func Fn36289(m*base.Module,l0 int32)int32{var a int32
if uint32(l0)<128{return 1
}
if uint32(l0)<2048{return 2
}
if uint32(l0)<65536{return 3
}
if uint32(l0)<2097152{a=4
}else{a= -400
}
return a
}
func Fn36294(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var a,b,d,c int32
if uint32(l0)<uint32(l1){goto a
}
c=l1
b:return c
a:a=l1
c:b=a-1
if uint32(a)<=uint32(l0){goto d
}
d=int32(*(*int8)(unsafe.Add(e,uint32(a))))
if d< -64{a=b
goto c
}
d:c=b+1
goto b
}
func Fn36316(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b=l0+3
if uint32(l1)<=uint32(b){goto a
}
c=int32(*_u8(a,uint32(b)))
if c!=10{goto a
}
d=int32(*_u8(a,uint32(l0)+2))
if d!=0{goto a
}
e=int32(*_u8(a,uint32(l0)+1))
if e!=0{goto a
}
f=int32(*_u8(a,uint32(l0)))
if f==0{return 1
}
a:return 0
}
func Fn36323(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b=l0+3
if uint32(l1)<=uint32(b){goto a
}
c=int32(*_u8(a,uint32(l0)))
if c!=10{goto a
}
d=int32(*_u8(a,uint32(l0)+1))
if d!=0{goto a
}
e=int32(*_u8(a,uint32(l0)+2))
if e!=0{goto a
}
f=int32(*_u8(a,uint32(b)))
if f==0{return 1
}
a:return 0
}
func Fn36336(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
if uint32(l0)<15{return-2
}
*_i32(a,uint32(l1))=128
b=l0-15
if 1<uint32(b){return-6
}
c= *_i32(a,uint32(b<<2)+uint32(_consts[267]))
*_i32(a,uint32(l2))=c
return 0
}
func Fn36347(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
if uint32(l0)<15{return-2
}
*_i32(a,uint32(l1))=128
b=l0-15
if 1<uint32(b){return-6
}
c= *_i32(a,uint32(b<<2)+uint32(_consts[268]))
*_i32(a,uint32(l2))=c
return 0
}
func Fn36605(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,c,d,e,j,k int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l1)+108)
if b!=0{goto b
}
c:k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:i= *_i32(a,uint32(l1)+112)
if l1==0{goto d
}
c= *_i32(a,uint32(l1)+128)
if c!=0{goto e
}
d=9844351
f:e=d
g:m.T0[b].(func(*base.Module,int32,int32))(m,i,e)
a=m.M
j=m.ExcPending
if j!=0{goto h
}
goto c
d:e=9844351
goto g
e:d=c
goto f
h:return
}
func Fn36611(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,d,b,g,n,h,o,p,q,i,j,e,r,s,t,u int32
var v,k,w,x,y,z,l,c int32
f=l1
d= -1
b= *_i32(a,uint32(l0)+820)
if f==0{goto d
}
h=b+5
o=Fn36699(m,h,l0)
a=m.M
if o!=0{goto e
}
p= *_i32(a,uint32(l0)+812)
q= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(p+q))=uint8(f)
i=b+1
j=h
f: *_i32(a,uint32(l0)+828)=j
*_i32(a,uint32(l0)+824)=i
e=0
b:if e!=0{c=d
goto a
}
r= *_i32(a,uint32(l0)+828)
s=Fn36699(m,r+l3,l0)
a=m.M
if s!=0{goto g
}
if l3!=0{goto h
}
i:v= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=v+l3
k=0
j:if k!=0{c=d
goto a
}
w=Fn36709(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
if w!=0{c=d
goto a
}
y=Fn36714(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
if y!=0{goto k
}
l=0
l:c=l
a:return c
d:g=b+4
n=Fn36699(m,g,l0)
a=m.M
if n==0{i=b
j=g
goto f
}
e= -1
goto b
e:e= -1
goto b
g:k= -1
goto j
h:t= *_i32(a,uint32(l0)+812)
u= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,t+u,l2,l3)
goto i
c:return 0
k:l= -1
goto l
}
func Fn36619(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,e,b,f,g,h,c int32
a=0
if l0==a{c=a
goto a
}
if l1==0{c=a
goto a
}
e=l0+740
b:b= *(*int32)(unsafe.Add(d,uint32(e)))
if b==0{c=a
goto a
}
f= *(*int32)(unsafe.Add(d,uint32(b)+4))
g=Fn37990(m,f,l1)
d=m.M
if g!=0{e=b
goto b
}
h= *(*int32)(unsafe.Add(d,uint32(b)+8))
c=h
a:return c
}
func Fn36633(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f,g int32
c= *_i32(a,uint32(l0)+840)
Fn36628(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
*_u8(a,uint32(l0)+844)=uint8(b)
*_i32(a,uint32(l0)+840)=b
e= *_i32(a,uint32(l0)+848)
Fn36628(m,e)
a=m.M
f=m.ExcPending
if f==0{g=1
*_u8(a,uint32(l0)+844)=uint8(g)
*_i32(a,uint32(l0)+848)=0
return
}
a:return
}
func Fn36646(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=0
if l0==b{goto b
}
d=int32(*_u8(a,uint32(l0)+275))
if d==1{goto c
}
d:g=Fn36711(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=int32(uint32(g^-1)>>31)
e:return c
b:return 0
c:e=Fn36714(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e<0{c=b
goto e
}
goto d
a:return 0
}
func Fn36665(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var b,d,a,f,c int32
b=0
if l0==b{c=b
goto a
}
d=l0+132
b:a= *(*int32)(unsafe.Add(e,uint32(d)))
if a==0{c=b
goto a
}
f=int32(*(*int8)(unsafe.Add(e,uint32(a)+4)))
if l1!=f{d=a
goto b
}
c=a+5
a:return c
}
func Fn36714(m*base.Module,l0 int32)int32{a:=m.M
var b,c,e,f,g,d,h,i int32
_=e
b= *_i32(a,uint32(l0)+820)
if b<=0{goto a
}
c= *_i32(a,uint32(l0)+220)
if c!=0{goto b
}
d=b
c:h=Fn36710(m,l0,d)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
return h
a:return 0
b:e=Fn37926(m,c)
a=m.M
f=m.ExcPending
if f==0{g= *_i32(a,uint32(l0)+820)
d=g
goto c
}
d:return 0
}
func Fn36748(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,d,e,g,h,i,j,k,b,v,l,f,n,o,p,q int32
var r,s,c,w,x,y,t,z,A int32
u=l1
d=0
if l0==d{c=d
goto a
}
e= *_i32(a,uint32(l0)+8)
if e==0{c=d
goto a
}
g= *_i32(a,uint32(l0)+4)
if uint32(g^2147483647)<=1{goto b
}
j=g+2
if uint32(j)<=uint32(e){c=1
goto a
}
k=e
c:b=k<<1
if uint32(b)<uint32(j){k=b
goto c
}
v= *_i32(a,uint32(l0))
l=2147483647
if uint32(l)<=uint32(b){goto d
}
f=b
e:n=Fn38025(m,v,f)
a=m.M
if n!=0{goto f
}
o= *_i32(a,uint32(l0))
if o!=26626304{goto g
}
h:p=0
*_i32(a,uint32(l0)+4)=p
*_i32(a,uint32(l0))=26626304
q=p
i:r=q
s=0
j: *_i32(a,uint32(l0)+8)=r
c=s
a:if c!=0{goto k
}
l:return
b:h= *_i32(a,uint32(l0))
if h!=26626304{goto m
}
n:i=0
*_i32(a,uint32(l0)+4)=i
*_i32(a,uint32(l0))=26626304
q=i
goto i
m:Fn38023(m,h)
a=m.M
goto n
d:f=l
goto e
f: *_i32(a,uint32(l0))=n
r=f
s=1
goto j
g:Fn38023(m,o)
a=m.M
goto h
k:w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(w+x))=uint8(u)
y= *_i32(a,uint32(l0)+4)
t=y+1
*_i32(a,uint32(l0)+4)=t
z= *_i32(a,uint32(l0))
A=0
*_u8(a,uint32(z+t))=uint8(A)
goto l
}
func Fn36757(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,a int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+40))
switch l1-2{case 0:goto a
default:case 9:a=1
goto b
}
a=0
b:return a
a:d=int32(*(*uint8)(unsafe.Add(b,uint32(c)+871)))
return d
}
func Fn36798(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
a=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
if uint32((a+127)&255)<13{return 2
}
if uint32((a+112)&255)<12{return 3
}
if a&254==156{b=4
}else{b=1
}
return b
}
func Fn36843(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var g,h,i,c,a,d,e,f int32
if uint32(l0)<=41{g= *(*int32)(unsafe.Add(b,uint32(l0*28)+uint32(_consts[269])))
h=m.T0[g].(func(*base.Module,int32)int32)(m,l1)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
return h
}
c= -1
a=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
if a==127{d=c
}else{d=1
}
if uint32(a)<32{e=c
}else{e=d
}
if a!=0{f=e
}else{f=0
}
return f
}
func Fn37067(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
d= *(*int32)(unsafe.Add(b,_consts[270]))
e=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,l1)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn37077(m*base.Module,l0 int32)int32{var b,c,a,d,e int32
b=3
c=base.I32_div_u_s(l0,b)
a=c<<2
switch c*b^ -1+l0{case 0:d=a
goto a
case 1:goto b
default:e=a
}
c:return e
a:e=d+2
goto c
b:d=a|1
goto a
}
func Fn37103(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g int32
_=f
c=m.G0
b=c-16
m.G0=b
d= *(*int32)(unsafe.Add(a,_consts[271]))
if d!=0{goto a
}
b:m.G0=b+16
return
a: *_i32(a,uint32(b)+12)=l2
e= *(*int32)(unsafe.Add(a,_consts[271]))
f=Fn38011(m,e,l1,l2)
a=m.M
g=m.ExcPending
if g==0{goto b
}
return
}
func Fn37168(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+52)
if b==0{goto a
}
Fn15180(m,b,23494,l0)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
d= *_i32(a,uint32(l0)+52)
Fn15165(m,d,23495)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
*_i32(a,uint32(l0)+52)=0
a:return
b:return
}
func Fn37176(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0==0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[272]))
if b==0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[272]))
Fn15187(m,c,l0,8785027)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
a:return
b:return
}
func Fn37264(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g int32
var h,b int64
_=d
if l1!=0{goto b
}
d=28255512
h= *(*int64)(unsafe.Add(a,_consts[273]))
b=h*6364136223846793005+1
*(*int64)(unsafe.Add(a,_consts[273]))=b
e=Fn16173(m,base.F64_div(base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(b)>>33))),float64(2.147483647e+09)))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn16145(m,l0,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c:return
b:Fn16139(m,l0,12)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=12
return
a:return
}
func Fn37371(m*base.Module,l0 int32,l1 int64){a:=m.M
var d,b int32
var e,c,f int64
d=0
e= *_i64(a,uint32(l0)+16)
c=e+l1
if uint64(c)<uint64(e){b=d
}else{f= *_i64(a,uint32(l0)+8)
if uint64(f)<uint64(c){b=d
}else{*_i64(a,uint32(l0)+16)=c
b=1
}
}
*_u8(a,uint32(l0))=uint8(b)
return
}
func Fn37415(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,h,i,j,c,k,d,b,l,n int32
var o int64
e=18
o= *_i64(a,uint32(l0)+48)
if uint64(o)<=uint64(l1){d=e
goto b
}
f=base.I32_wrap_i64(l1)
g= *_i32(a,uint32(l0)+64)
h=l2&8
if h==0{goto c
}
d:j=g+f<<4
c= *_i32(a,uint32(j))
if c==0{d=e
goto b
}
if h!=0{b=c
goto a
}
k=int32(*_u8(a,uint32(j)+12))
if k&1==0{b=c
goto a
}
d=23
b:Fn37398(m,l0+8,d,0)
a=m.M
b=0
a:if b==0{goto e
}
if l3!=0{goto f
}
g:if l4!=0{goto h
}
i:return 0
c:i= *_i32(a,uint32(g+f<<4)+4)
if i!=0{b=i
goto a
}
goto d
e:return-1
f:l=int32(*_u8(a,uint32(b)+9))
*_u8(a,uint32(l3))=uint8(l)
goto g
h:n= *_i32(a,uint32(b)+68)
*_i32(a,uint32(l4))=n
goto i
}
func Fn37438(m*base.Module,l0 int32,l1 int32)int32{var a int32
if l1==0{return 0
}
a=Fn38022(m,l1)
if a==0{return 0
}
if l1!=0{base.MemoryCopy(m,a,l0,l1)
}else{}
return a
}
func Fn37461(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,i,b,c int32
d=l0+20
e=int32(*_u8(a,uint32(l0)+4))
if e==1{goto a
}
h=Fn15010(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
b=h
c:if b!=0{goto d
}
e:return base.B2i32(b==0)
a:f=Fn14995(m,d)
a=m.M
g=m.ExcPending
if g==0{b=f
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
func Fn37462(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var c int64
var d,b int32
c=l2
if uint64(c)<=4294967295{goto a
}
b:b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:return 0
e: *_i32(a,uint32(l0)+20)=l1
*_u32(a,uint32(l0)+24)=uint32(c)
return 1
a:d= *_i32(a,uint32(l0)+24)
if d==0{goto e
}
goto b
c: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=18
goto d
}
func Fn37515(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,b,p,q,r,c,d,e,j,k,l,f,n,g,o int32
h=0
if l1!=0{goto b
}
i=h
c:if i==0{goto d
}
b=int32(*_u16(a,uint32(l0)+4))
p=int32(*_u16(a,uint32(l1)+4))
if b==p{goto e
}
o=h
f:return o
b:i=l0
goto c
d:return base.B2i32(l0==l1)
e:q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l1))
c=0
if b==c{g=c
goto a
}
d=q
e=r
j=b
g:k=int32(*_u8(a,uint32(d)))
l=int32(*_u8(a,uint32(e)))
if k==l{goto h
}
g=k-l
a:o=base.B2i32(g==0)
goto f
h:f=1
n=j-f
if n!=0{d=d+f
e=e+f
j=n
goto g
}
g=c
goto a
}
func Fn37537(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var c int64
var d,b int32
c=l2
if uint64(c)<=4294967295{goto a
}
b:b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:return 0
e: *_i32(a,uint32(l0)+16)=l1
*_u32(a,uint32(l0)+20)=uint32(c)
return 1
a:d= *_i32(a,uint32(l0)+20)
if d==0{goto e
}
goto b
c: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=18
goto d
}
func Fn37659(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
Fn37545(m,l0+8,l1)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
Fn37545(m,l0+328,l1)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+376)
Fn37588(m,d,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn37595(m,l0+248,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn37542(m,l0,l1)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn37675(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var c,d,e int64
var b int32
c= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l1))=c
d= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l2))=d
if l3==0{b=0
}else{e= *_i64(a,uint32(l0)+80)
if uint64(l3)<uint64(e){b=6
}else{*_i64(a,uint32(l0)+72)=l3
b=0
}
}
return b
}
func Fn37694(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var c,d,e int64
var b int32
c= *_i64(a,uint32(l0)+320)
*_i64(a,uint32(l1))=c
d= *_i64(a,uint32(l0)+312)
*_i64(a,uint32(l2))=d
if l3==0{b=0
}else{e= *_i64(a,uint32(l0)+320)
if uint64(l3)<uint64(e){b=6
}else{*_i64(a,uint32(l0)+312)=l3
b=0
}
}
return b
}
func Fn37785(m*base.Module,l0 int32)int32{a:=m.M
var G,e,H,f,I,J,g,K,c,s,L,t,N,O,P,u int32
var v,Q,w,R,l,S,b,n,T,ai,U,V,x,aj,o,W int32
var h,i,y,ak,al,p,z,X,Y,q,Z,d,j,aa,A,B int32
var ab,am,ac,ad,ae,k,C,af,D,ag,E,r,ah,F int32
if l0&3==0{c=l0
goto b
}
G=int32(*_u8(a,uint32(l0)))
if G==0{goto k
}
if G!=61{goto l
}
n=l0
e:if l0!=n{goto m
}
n:U=0
V=Fn37989(m,l0,61)
a=m.M
if l0!=V{goto o
}
p: *(*int32)(unsafe.Add(a,_consts[118]))=28
Z= -1
q:return Z
r:d=0
Fn37763(m)
a=m.M
j= *(*int32)(unsafe.Add(a,_consts[274]))
if j==d{k=d
goto f
}
aa= *_i32(a,uint32(j))
if aa==0{k=d
goto f
}
A=j
B=aa
ab=d
s:am=Fn38000(m,l0,B,T+1)
a=m.M
if am==0{goto t
}
ac=ab+1
ad=A+4
ae= *_i32(a,uint32(ad))
if ae!=0{A=ad
B=ae
ab=ac
goto s
}
k=ac
f:C=k<<2
af=C+8
D= *(*int32)(unsafe.Add(a,_consts[275]))
if D==j{goto u
}
E=Fn38022(m,af)
a=m.M
if E==0{goto c
}
if k==0{goto g
}
if C==0{goto g
}
base.MemoryCopy(m,E,j,C)
g:Fn38023(m,D)
a=m.M
r=E
v: *(*int32)(unsafe.Add(a,_consts[275]))=r
*(*int32)(unsafe.Add(a,_consts[274]))=r
ah=r+k<<2
*_i32(a,uint32(ah))=l0
*_i32(a,uint32(ah+4))=0
F=0
h:return F
a:n=b
goto e
b:s= *_i32(a,uint32(c))
L= -2139062144
if(16843008-s|s)&L!=L{w=c
goto i
}
t=c
N=s
w:O=N^1027423549
P= -2139062144
if(16843008-O|O)&P!=P{w=t
goto i
}
u=t+4
v= *_i32(a,uint32(u))
Q= -2139062144
if(16843008-v|v)&Q==Q{t=u
N=v
goto w
}
w=u
i:R=w-1
x:l=R+1
S=int32(*_u8(a,uint32(l)))
if S==0{b=l
goto a
}
if S!=61{R=l
goto x
}
b=l
goto a
l:e=l0+1
if e&3==0{goto y
}
H=int32(*_u8(a,uint32(e)))
if H==0{b=e
goto a
}
if H==61{b=e
goto a
}
f=l0+2
if f&3==0{goto z
}
I=int32(*_u8(a,uint32(f)))
if I==0{b=f
goto a
}
if I==61{b=f
goto a
}
J=3
g=l0+J
if g&J==0{goto A
}
K=int32(*_u8(a,uint32(g)))
if K==0{b=g
goto a
}
if K==61{b=g
goto a
}
c=l0+4
goto b
k:n=l0
goto e
y:c=e
goto b
z:c=f
goto b
A:c=g
goto b
m:T=n-l0
ai=int32(*_u8(a,uint32(l0+T)))
if ai!=0{goto r
}
goto n
B:Fn37763(m)
a=m.M
o= *(*int32)(unsafe.Add(a,_consts[274]))
if o==0{q=U
goto d
}
W= *_i32(a,uint32(o))
if W==0{q=U
goto d
}
h=o
i=W
y=o
C:ak=Fn38000(m,l0,i,x)
a=m.M
if ak!=0{goto j
}
al=int32(*_u8(a,uint32(i+x)))
if al!=61{goto j
}
Fn37786(m,i,0)
a=m.M
p=h
D:z=y+4
X= *_i32(a,uint32(z))
if X!=0{h=p
i=X
y=z
goto C
}
Y=0
if p==z{q=Y
goto d
}
*_i32(a,uint32(p))=0
q=Y
d:Z=q
goto q
o:x=V-l0
aj=int32(*_u8(a,uint32(l0+x)))
if aj==0{goto B
}
goto p
j:if h!=y{goto E
}
F:p=h+4
goto D
E: *_i32(a,uint32(h))=i
goto F
t: *_i32(a,uint32(A))=l0
Fn37786(m,B,d)
a=m.M
F=0
goto h
c:Fn38023(m,d)
a=m.M
F= -1
goto h
u:ag=Fn38025(m,D,af)
a=m.M
if ag!=0{r=ag
goto v
}
goto c
goto c
}
func Fn37790(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,a,d,e int32
_=d
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
*(*int32)(unsafe.Add(b,uint32(a)+8))=l3
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=l0
d=Fn37939(m,27963088,9825166,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn37816(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
if l0!=0{*_i32(a,uint32(l0))=0
}else{}
if l1!=0{*_i32(a,uint32(l1))=0
}else{}
if l2!=0{*_i32(a,uint32(l2))=0
}else{}
if l3!=0{*_i32(a,uint32(l3))=26783640
}else{}
return
}
func Fn37836(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
if uint32(l0)<=131071{b=int32(*_u8(a,uint32(int32(uint32(l0)>>8))+uint32(_consts[276])))
c=int32(*_u8(a,uint32(int32(uint32(l0)>>3)&31|b<<5)+uint32(_consts[276])))
return int32(uint32(c)>>(uint(l0&7)%32))&1
}
return base.B2i32(uint32(l0)<196606)
}
func Fn37844(m*base.Module,l0 int32){if base.B2i32(l0!=0)&base.B2i32(l0!=26797160)&base.B2i32(l0!=26797184)&base.B2i32(l0!=28255296)&base.B2i32(l0!=28255320)!=0{Fn38023(m,l0)
}else{}
return
}
func Fn37961(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,b,d,e,j,k,c,f,l,n int32
*_i32(a,uint32(l0)+32)=23801
g=int32(*_u8(a,uint32(l0)))
if g&64!=0{goto b
}
h= *_i32(a,uint32(l0)+56)
i=m.G0
b=i-32
m.G0=b
d=Fn37746(m,h,b+8)
a=m.M
if d!=0{c=d
goto a
}
e=59
j=int32(*_u8(a,uint32(b)+8))
if j!=2{c=e
goto a
}
k=int32(*_u8(a,uint32(b)+16))
if k&36!=0{c=e
goto a
}
f=1
c:m.G0=b+32
if f!=0{goto b
}
*_i32(a,uint32(l0)+72)= -1
b:l=Fn37919(m,l0,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
return l
a: *(*int32)(unsafe.Add(a,_consts[118]))=c
f=0
goto c
d:return 0
}
func Fn38004(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,t,c,f,u,v,g,h,n,w,o,p,q,i,j,x int32
var k,r,d,l,y,z,s int32
var e int64
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:return b
b:t=m.G0
c=t-32
m.G0=c
f=int32(*_u8(a,uint32(l1)))
if f!=0{goto d
}
e:v=Fn37989(m,b,base.I32_extend8_s(f))
a=m.M
d=v
a:m.G0=c+32
l=d-b+b
y=int32(*_u8(a,uint32(l)))
if y!=0{goto f
}
s=0
g: *_i32(a,uint32(l0))=s
goto c
h:e=0
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
g=l1+1
h=f
i:n=c+int32(uint32(h)>>3)&28
w= *_i32(a,uint32(n))
o=1
*_i32(a,uint32(n))=int32(int64(w)|int64(o<<(uint(h)%32)))
p=int32(*_u8(a,uint32(g)))
if p!=0{g=g+o
h=p
goto i
}
q=int32(*_u8(a,uint32(b)))
if q==0{d=b
goto a
}
i=b
j=q
j:x= *_i32(a,uint32(c+int32(uint32(j)>>3)&28))
if int32(uint32(x)>>(uint(j)%32))&1!=0{d=i
goto a
}
k=i+1
r=int32(*_u8(a,uint32(k)))
if r!=0{i=k
j=r
goto j
}
d=k
goto a
d:u=int32(*_u8(a,uint32(l1)+1))
if u!=0{goto h
}
goto e
f:z=0
*_u8(a,uint32(l))=uint8(z)
s=l+1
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
