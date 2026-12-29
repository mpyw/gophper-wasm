//go:build !arm64 && !amd64

package p253
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p252"
"unsafe"
)
func Fn132(m*base.Module,l0 int32)int32{a:=m.M
var d,W,X,e,Y,h,Z,q,i,o,aa,r,ab,ac,s,j int32
var t,ad,f,g,u,ae,p,v,w,af,x,ag,y,z,A,k int32
var B,l,C,D,E,F,G,H,b,c,I,J,K,L,N,O int32
var P,Q,ah,n,ai,R,aj,ak,S,T,al,am,an,ao,U,V int32
var ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az int64
d= *_i32(a,uint32(l0)+16)
W= *_i32(a,uint32(d)+24)
X= *_i32(a,uint32(d)+16)
e=Fn11462(m,(W-int32(uint32(X^-1)>>30)&1)<<4+56)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i64(a,uint32(e))=0
h=e+8
Fn13598(m,h,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
q=0
*_i32(a,uint32(h)+24)=q
i= *_i32(a,uint32(d)+24)
if i==q{goto b
}
o=e+40
aa=int32(*_u8(a,uint32(d)+19))
if aa&2==0{goto c
}
r= *_i32(a,uint32(d)+216)
if r==0{goto c
}
ab= *(*int32)(unsafe.Add(a,_consts[0]))
ac= *_i32(a,uint32(ab+r))
s=ac
e:j= *_i32(a,uint32(s))
t=j+i<<4
ad=int32(*_u8(a,uint32(d)))
if ad!=1{goto f
}
A=i&3
if A!=0{goto g
}
G=o
H=j
h:if uint32((i-1)&268435455)<3{goto b
}
b=G
c=H
i:as= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=as
at= *_i64(a,uint32(c))
*_i64(a,uint32(b))=at
I=24
au= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=au
J=16
av= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=av
K=40
aw= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=aw
L=32
ax= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=ax
N=48
ay= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ay
O=56
az= *_i64(a,uint32(c+O))
*_i64(a,uint32(b+O))=az
P= -64
Q=c-P
if Q!=t{b=b-P
c=Q
goto i
}
b:Fn13604(m,h,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
n=l0-8
ai= *_i32(a,uint32(n))
if ai==0{goto d
}
R=Fn368(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(e))=R
ak= *_i32(a,uint32(n))
base.MemoryCopy(m,R,ak,int32(224))
S= *_i32(a,uint32(n))
T= *_i32(a,uint32(S)+60)
if T!=0{goto j
}
U=S
k:V= *_i32(a,uint32(U)+64)
if V==0{goto d
}
ap= *_i32(a,uint32(e))
*_i32(a,uint32(ap)+64)=V
d:return h
a:return 0
c:s=d+32
goto e
f:f=o
g=j
l:u=4
ae= *_i32(a,uint32(g+u))
p= *_i32(a,uint32(g))
v=8
w= *_i32(a,uint32(g+v))
*_i32(a,uint32(f+v))=w
*_i32(a,uint32(f+u))=ae
*_i32(a,uint32(f))=p
if w&65280!=0{goto m
}
n:x=12
ag= *_i32(a,uint32(g+x))
*_i32(a,uint32(f+x))=ag
y=16
z=g+y
if z!=t{f=f+y
g=z
goto l
}
goto b
m:af= *_i32(a,uint32(p))
*_i32(a,uint32(p))=af+1
goto n
g:k=o
B=A
l=j
o:aq= *_i64(a,uint32(l)+8)
*_i64(a,uint32(k)+8)=aq
ar= *_i64(a,uint32(l))
*_i64(a,uint32(k))=ar
C=16
D=k+C
E=l+C
F=B-1
if F!=0{k=D
B=F
l=E
goto o
}
G=D
H=E
goto h
j:al=Fn11471(m,T)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(e))
*_i32(a,uint32(an)+60)=al
ao= *_i32(a,uint32(n))
U=ao
goto k
}
func Fn214(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,q,b,f,r,g,s,c,t,u,h,i,v,j,k,l int32
var n,w,d,x,o,p,y,z,A,B int32
e=0
q=m.G0
b=q-16
m.G0=b
f=1
r= *_i32(a,uint32(l0)+28)
if r!=f{goto c
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==6{goto d
}
h=1
i=Fn11520(m,c,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i!=0{d=i
goto b
}
j=c
k=9
l=h
n=4
e:Fn11503(m,k,l,0,n,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f:m.G0=b+16
return
b:x= *_i32(a,uint32(d)+16)
o= *(*int32)(unsafe.Add(a,_consts[1]))
if o!=0{goto g
}
p=10236884
h:y=Fn337(m,d+20,x,b+12,p)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+12)
Fn215(m,l1,y,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto f
c:g=1
Fn11502(m,g,g)
a=m.M
s=m.ExcPending
if s==0{j=e
k=f
l=e
n=0
goto e
}
a:return
d:u= *_i32(a,uint32(c))
d=u
goto b
g:p=o
goto h
}
func Fn410(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,d,i,j,k,l,c,n,e,o,p,q int32
var f int64
g= *(*int32)(unsafe.Add(a,_consts[2]))
if g!=0{goto d
}
e:return 0
d:b= *(*int32)(unsafe.Add(a,_consts[3]))
if b==0{goto c
}
h= *_i32(a,uint32(b))
d=h-1
*_i32(a,uint32(b))=d
if d==0{goto f
}
j= *_i32(a,uint32(b)+4)
if j&-1008!=0{goto c
}
Fn13207(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c:Fn11603(m,27964156)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[4]))
if c==0{goto b
}
n= *_i32(a,uint32(c))
e=n-1
*_i32(a,uint32(c))=e
if e==0{goto g
}
p= *_i32(a,uint32(c)+4)
if p&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:f=0
*(*int64)(unsafe.Add(a,_consts[5]))=f
*(*int64)(unsafe.Add(a,_consts[2]))=f
*(*int32)(unsafe.Add(a,_consts[4]))=0
goto e
f:Fn13596(m,b)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return 0
g:Fn13596(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn414(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,c,j,b,k,l,n,o,p,q,r,e,s,f int32
var t int32
var d int64
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
if l0==0{goto a
}
c= *_i32(a,uint32(l0)+52)
if c==0{goto d
}
s= *_i32(a,uint32(c))
*_i32(a,uint32(l1))=s
f=c
e: *_i32(a,uint32(f))=l1
a:t=m.G0
m.G0=t+32
return
c:base.Wasm_trap_unreachable()
for{}
d:j= *(*int32)(unsafe.Add(a,_consts[6]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,24)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(l0)+52)=b
if b==0{goto a
}
d=0
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
l= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l)+4)=18
n=Fn15578(m,8994066)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(p)+8)=n
q=Fn15578(m,8792038)
a=m.M
r=m.ExcPending
if r==0{e= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(e)+12)=q
f=e
goto e
}
b:return
}
func Fn435(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,g,q,r,s,h,c,d,t,i,u,v,w int32
var x,y,j,k,e,l,f,z int32
_=w
n=m.G0
b=n-16
m.G0=b
o= *_i32(a,uint32(l0)+28)
if o!=0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[7]))
if g!=0{goto d
}
*_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
a:m.G0=b+16
return
c:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{goto a
}
b:return
d:q= *_i32(a,uint32(g)+8)
r=Fn13257(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=r
h= *(*int32)(unsafe.Add(a,_consts[7]))
c= *_i32(a,uint32(h))
*_i32(a,uint32(h+24))=c
if c!=0{goto e
}
d=0
f:if d==0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[8]))
if t!=0{goto a
}
i=d
g:Fn434(m,b,i)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v= *_i32(a,uint32(l1))
w=Fn13301(m,v,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y= *(*int32)(unsafe.Add(a,_consts[7]))
j=y+24
k= *_i32(a,uint32(j))
if k==0{goto h
}
e= *_i32(a,uint32(k))
*_i32(a,uint32(j))=e
if e!=0{goto i
}
l=0
j:f=l
k:if f==0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[8]))
if z==0{i=f
goto g
}
goto a
e:d=c+8
goto f
h:f=0
goto k
i:l=e+8
goto j
}
func Fn438(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,r,f,g,h,i,j,k,s,l,n,o,p,t int32
var b,u,v,q int32
_=u
c= *_i32(a,uint32(l0)+28)
if 2<=uint32(c){goto c
}
f=1
if c==0{b=f
goto a
}
g=int32(*_u8(a,uint32(l0)+56))
if g==3{b=f
goto a
}
h=2
if g==h{goto d
}
i=1
j=l0+48
k=Fn11523(m,j,i)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if k!=2{goto e
}
l=j
n=9
o=i
p=h
f:Fn11503(m,n,o,0,p,l)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
return
a:u=27964176
v=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
*(*uint8)(unsafe.Add(a,_consts[9]))=uint8(b)
if v!=0{goto g
}
q=2
h: *_i32(a,uint32(l1)+8)=q
return
e:b=base.B2i32(k!=0)
goto a
d:b=0
goto a
c:d=1
e=0
Fn11502(m,e,d)
a=m.M
r=m.ExcPending
if r==0{l=e
n=d
o=0
p=0
goto f
}
b:return
g:q=3
goto h
}
func Fn474(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,f,k,l,n,d,o,e,b,c,p,g,q int32
_=l
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
j= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(j-8))
if f==0{goto c
}
d= *_i32(a,uint32(f)+716)
if d==0{goto d
}
if d==0{goto e
}
o= *_i32(a,uint32(d)+4)
e=o
f:b=Fn37997(m,e)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if b!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(b+g))=uint8(q)
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
c:k= *(*int32)(unsafe.Add(a,_consts[10]))
l=Fn11970(m,k,9019099,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
d: *_i32(a,uint32(l1)+8)=1
return
e:e=9542638
goto f
g:base.MemoryCopy(m,g,e,b)
goto h
}
func Fn728(m*base.Module,l0 int32){a:=m.M
var c,b,h,j,d,k,e,i,l,f,n,g,o,p,q,r int32
var s,t,u int32
c=m.G0
b=c+ -64
m.G0=b
h=11
j=Fn663(m,h,0)
a=m.M
d=Fn38022(m,j+1)
a=m.M
k=Fn663(m,h,d)
a=m.M
if k!=0{goto b
}
Fn38023(m,d)
a=m.M
e=0
c:i=10
l=Fn663(m,i,0)
a=m.M
f=Fn38022(m,l+1)
a=m.M
n=Fn663(m,i,f)
a=m.M
if n!=0{goto d
}
Fn38023(m,f)
a=m.M
g=0
e:Fn9005(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+52)=9066992
*_i32(a,uint32(b)+48)=8467899
Fn9007(m,2,c+-16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+36)=e
*_i32(a,uint32(b)+32)=8743155
Fn9007(m,2,c+-32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn38023(m,e)
a=m.M
*_i32(a,uint32(b)+20)=g
*_i32(a,uint32(b)+16)=8743474
Fn9007(m,2,c+-48)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn38023(m,g)
a=m.M
*_i32(a,uint32(b)+4)=8750055
*_i32(a,uint32(b))=8467626
Fn9007(m,2,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn9008(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn11006(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
m.G0=b- -64
return
b:e=d
goto c
d:g=f
goto e
a:return
}
func Fn744(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,c,d,l,n,e,o,p,f,g,h,q,r int32
var s,t,u,v int32
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
if j!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
d=c-72
l=int32(*_u8(a,uint32(d)))
if l==1{goto e
}
f: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+16
return
d:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto b
}
a:return
e:n= *_i32(a,uint32(c-36))
if n!=0{goto g
}
Fn13518(m,c-32)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=c-68
g= *_i32(a,uint32(f))
if g==0{goto c
}
h=Fn23084(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h==0{goto c
}
r= *_i32(a,uint32(f))
s=Fn22924(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b))=s
Fn743(m,d,h,8626846,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:e=0
Fn13876(m,e,8812656,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
c:v=0
*_u8(a,uint32(d))=uint8(v)
goto f
}
func Fn981(m*base.Module,l0 int32)int32{a:=m.M
var d,U,V,e,W,n,X,r,i,o,Y,s,Z,aa,t,j int32
var u,ab,f,g,v,ac,p,w,x,ad,y,ae,z,A,B,k int32
var C,l,D,E,F,G,H,I,b,c,J,K,L,N,O,P int32
var Q,R,S,q,af,h,ag,ah,ai int32
var T,aj,ak,al,am,an,ao,ap,aq,ar,as int64
d= *(*int32)(unsafe.Add(a,_consts[11]))
U= *_i32(a,uint32(d)+24)
V= *_i32(a,uint32(d)+16)
e=Fn11462(m,(U-int32(uint32(V^-1)>>30)&1)<<4- -64)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
T=0
*_i64(a,uint32(e)+8)=T
*_i64(a,uint32(e))=T
n=e+16
Fn13598(m,n,d)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
r=0
*_i32(a,uint32(n)+24)=r
i= *_i32(a,uint32(d)+24)
if i==r{goto a
}
o=e+48
Y=int32(*_u8(a,uint32(d)+19))
if Y&2==0{goto c
}
s= *_i32(a,uint32(d)+216)
if s==0{goto c
}
Z= *(*int32)(unsafe.Add(a,_consts[0]))
aa= *_i32(a,uint32(Z+s))
t=aa
d:j= *_i32(a,uint32(t))
u=j+i<<4
ab=int32(*_u8(a,uint32(d)))
if ab!=1{goto e
}
B=i&3
if B!=0{goto f
}
H=o
I=j
g:if uint32((i-1)&268435455)<3{goto a
}
b=H
c=I
h:al= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=al
am= *_i64(a,uint32(c))
*_i64(a,uint32(b))=am
J=24
an= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=an
K=16
ao= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ao
L=40
ap= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=ap
N=32
aq= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=aq
O=48
ar= *_i64(a,uint32(c+O))
*_i64(a,uint32(b+O))=ar
P=56
as= *_i64(a,uint32(c+P))
*_i64(a,uint32(b+P))=as
Q= -64
R=c-Q
if R!=u{b=b-Q
c=R
goto h
}
a:S=1
*_i32(a,uint32(e)+4)=S
q= *_i32(a,uint32(l0-8))
*_i32(a,uint32(e)+8)=q
af= *_i32(a,uint32(q)+12)
*_i32(a,uint32(q)+12)=af+S
h= *_i32(a,uint32(l0-16))
if h!=0{goto i
}
j:ai= *_i32(a,uint32(l0-12))
*_i32(a,uint32(e)+4)=ai
return n
b:return 0
c:t=d+32
goto d
e:f=o
g=j
k:v=4
ac= *_i32(a,uint32(g+v))
p= *_i32(a,uint32(g))
w=8
x= *_i32(a,uint32(g+w))
*_i32(a,uint32(f+w))=x
*_i32(a,uint32(f+v))=ac
*_i32(a,uint32(f))=p
if x&65280!=0{goto l
}
m:y=12
ae= *_i32(a,uint32(g+y))
*_i32(a,uint32(f+y))=ae
z=16
A=g+z
if A!=u{f=f+z
g=A
goto k
}
goto a
l:ad= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ad+1
goto m
f:k=o
C=B
l=j
n:aj= *_i64(a,uint32(l)+8)
*_i64(a,uint32(k)+8)=aj
ak= *_i64(a,uint32(l))
*_i64(a,uint32(k))=ak
D=16
E=k+D
F=l+D
G=C-1
if G!=0{k=E
C=G
l=F
goto n
}
H=E
I=F
goto g
i:ag=int32(*_u8(a,uint32(h)+4))
if ag&64==0{goto o
}
p: *_i32(a,uint32(e))=h
goto j
o:ah= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ah+1
goto p
}
func Fn1028(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,d,e,n,f,g,o,p,h,q,c,r,s int32
var i,t,u,v,w int32
_=v
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
if k!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
e=Fn13254(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=e
f=d-16
g= *_i32(a,uint32(f))
if g==0{goto c
}
c=g
d: *_i32(a,uint32(b))=c
r=int32(*_u8(a,uint32(c)+4))
if r&64!=0{goto e
}
s= *_i32(a,uint32(c))
*_i32(a,uint32(c))=s+1
i=262
f: *_i32(a,uint32(b)+8)=i
t= *(*int32)(unsafe.Add(a,_consts[12]))
u= *_i32(a,uint32(t)+92)
v=Fn13286(m,e,u,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g:m.G0=b+16
return
b:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto g
}
a:return
c:o= *_i32(a,uint32(d-8))
p= *_i32(a,uint32(d-12))
h=Fn1051(m,o,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(f))=h
c=h
goto d
e:i=6
goto f
}
func Fn1241(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,i,j,k,e,c,d,l,f,n,o,g int32
var p int64
h=m.G0
b=h-32
m.G0=b
i= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+24)=l1+20
j= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+28)=j
p= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=p
Fn1292(m,b+16,i,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e= *_i32(a,uint32(b)+16)
if e==0{goto b
}
c= *_i32(a,uint32(b)+20)
d=Fn11462(m,(c+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto c
}
d:n=0
*_u8(a,uint32(c+f))=uint8(n)
Fn11415(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=d
e:m.G0=b+32
return g
a:return 0
b:g=0
goto e
c:base.MemoryCopy(m,f,e,c)
goto d
}
func Fn1254(m*base.Module,l0 int32)int32{a:=m.M
var b,f,j,g,k,h,l,n,o,e,p,c,d,q,i,r int32
var s int32
b= *_i32(a,uint32(l0))
f= *_i32(a,uint32(b)+16)
if f!=0{goto b
}
c:g= *_i32(a,uint32(b)+20)
if g!=0{goto d
}
e: *_i64(a,uint32(b)+16)=0
h= *_i32(a,uint32(b)+24)
if h!=0{goto f
}
g: *_i64(a,uint32(b)+24)=0
n=Fn1300(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto h
}
e=Fn1297(m,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
if c!=0{goto i
}
j:r=0
*_u8(a,uint32(c+i))=uint8(r)
Fn11415(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return d
b:Fn11415(m,f)
a=m.M
j=m.ExcPending
if j==0{goto c
}
a:return 0
d:Fn11415(m,g)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto e
f:Fn11415(m,h)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto g
h:return 0
i:base.MemoryCopy(m,i,e,c)
goto j
}
func Fn1275(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,l,n,o,p,c,e,q,r,s,d int32
var t,u,f int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
k= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
l=Fn11538(m,j,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
c= *_i32(a,uint32(p-8))
if c==0{goto d
}
r= *_i32(a,uint32(c)+44)
s= *_i32(a,uint32(r)+32)
d=m.T0[s].(func(*base.Module,int32)int32)(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if d!=0{goto e
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:e=0
Fn13876(m,e,9049024,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e: *_i32(a,uint32(l1))=d
u= *_i32(a,uint32(d)+4)
if u&64!=0{goto f
}
f=262
g: *_i32(a,uint32(l1)+8)=f
goto b
f:f=6
goto g
}
func Fn1276(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,l,n,o,p,c,e,q,r,s,d int32
var t,u,f int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
k= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
l=Fn11538(m,j,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
c= *_i32(a,uint32(p-8))
if c==0{goto d
}
r= *_i32(a,uint32(c)+44)
s= *_i32(a,uint32(r)+36)
d=m.T0[s].(func(*base.Module,int32)int32)(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if d!=0{goto e
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:e=0
Fn13876(m,e,9049024,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e: *_i32(a,uint32(l1))=d
u= *_i32(a,uint32(d)+4)
if u&64!=0{goto f
}
f=262
g: *_i32(a,uint32(l1)+8)=f
goto b
f:f=6
goto g
}
func Fn1459(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,g,h,i,j,k,l,c,d,n,o,p,q,r,s int32
var t,e,u,v int32
_=r
f=m.G0
b=f-32
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
h=Fn11538(m,g,9240643,b+16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *_i32(a,uint32(b)+28)
k= *_i32(a,uint32(j)+16)
if k<0{goto c
}
c= *_i32(a,uint32(l0)+16)
d=c-16
n= *_i32(a,uint32(d))
if n==0{goto d
}
r=Fn11547(m,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1))
e=0
u= *_i32(a,uint32(b)+28)
Fn1672(m,d,t-16,e,u,e,10399680)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+32
return
a:return
c:Fn11511(m,1,8841766,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d:o= *_i32(a,uint32(c)+16)
p= *_i32(a,uint32(o)+4)
*_i32(a,uint32(b))=p
Fn13876(m,0,9202913,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn1485(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,v,w,x,y,c,i,j,z,A,e,k,B,C,f int32
var l,D,E,n,o,p,F,d,g,h,G,H,I,J,q,r int32
var s,t,K,L,N,O,P int32
u=m.G0
b=u-48
m.G0=b
v= *_i32(a,uint32(l0)+28)
w= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+24)=w
*_i32(a,uint32(b)+16)=b+44
*_i32(a,uint32(b)+20)=b+36
x=Fn11538(m,v,9240855,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto b
}
c= *_i32(a,uint32(b)+44)
i= *_i32(a,uint32(c)+16)
if i==11{goto f
}
e=i
g:if e==10{goto h
}
f=e
i:if f==9{goto j
}
n=f
k:o= -1
if n!=8{g=o
goto d
}
p=8
F=Fn13678(m,c+20,p,9006521,p)
a=m.M
if F!=0{g=o
goto d
}
d=4
c: *_i32(a,uint32(b+40))=d
g=0
d:if g!=0{goto l
}
N= *_i32(a,uint32(b)+40)
O= *_i32(a,uint32(b)+36)
Fn1487(m,l0,l1,N,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:m.G0=b+48
return
a:return
f:j=11
z=Fn13678(m,c+20,j,8747646,j)
a=m.M
if z==0{d=1
goto c
}
A= *_i32(a,uint32(c)+16)
e=A
goto g
h:k=10
B=Fn13678(m,c+20,k,8747635,k)
a=m.M
if B==0{d=2
goto c
}
C= *_i32(a,uint32(c)+16)
f=C
goto i
j:l=9
D=Fn13678(m,c+20,l,9006939,l)
a=m.M
if D==0{d=3
goto c
}
E= *_i32(a,uint32(c)+16)
n=E
goto k
l:h= *_i32(a,uint32(l0)+16)
G= *_i32(a,uint32(h-16))
if G==0{goto m
}
q=12
r= *_i32(a,uint32(h-q))
if r!=0{goto n
}
e:t=10401464
o:K=int32(*_u8(a,uint32(t)+9))
Fn1428(m,q,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
m:H= *_i32(a,uint32(h)+16)
I= *_i32(a,uint32(H)+4)
*_i32(a,uint32(b))=I
Fn13876(m,0,9202913,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
n:s= *_i32(a,uint32(r)+4)
if s!=0{t=s
goto o
}
goto e
goto e
}
func Fn1486(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,c,d,z,Y,A,Z,B,e,C,f,aa,g,D int32
var E,h,i,F,ab,G,ac,H,j,I,k,ad,l,J,K,n int32
var o,L,ae,N,af,O,p,P,q,ag,Q,R,S,T,r,s int32
var U,ah,V,ai,W,t,X,u,b,v int32
w= *_i32(a,uint32(l1)+16)
if w==11{goto h
}
g=w
i:if g==10{goto j
}
l=g
k:if l==9{goto l
}
Q=l
m:R= -1
if Q!=8{v=R
goto b
}
S=l1+20
T=9006521
if S==T{goto n
}
r=S
s=T
U=8
o:ah=int32(*_u8(a,uint32(r)))
V=int32(*_u8(a,uint32(ah)+uint32(_consts[15])))
ai=int32(*_u8(a,uint32(s)))
W=int32(*_u8(a,uint32(ai)+uint32(_consts[15])))
if V==W{goto p
}
u=V-W
c:if u!=0{v=R
goto b
}
b=4
a: *_i32(a,uint32(l0))=b
v=0
b:return v
h:x=l1+20
y=8747646
if x==y{goto q
}
c=x
d=y
z=11
r:Y=int32(*_u8(a,uint32(c)))
A=int32(*_u8(a,uint32(Y)+uint32(_consts[15])))
Z=int32(*_u8(a,uint32(d)))
B=int32(*_u8(a,uint32(Z)+uint32(_consts[15])))
if A==B{goto s
}
f=A-B
d:if f==0{b=1
goto a
}
aa= *_i32(a,uint32(l1)+16)
g=aa
goto i
q:f=0
goto d
t:f=0
goto d
s:e=1
C=z-e
if C!=0{c=c+e
d=d+e
z=C
goto r
}
goto t
j:D=l1+20
E=8747635
if D==E{goto u
}
h=D
i=E
F=10
v:ab=int32(*_u8(a,uint32(h)))
G=int32(*_u8(a,uint32(ab)+uint32(_consts[15])))
ac=int32(*_u8(a,uint32(i)))
H=int32(*_u8(a,uint32(ac)+uint32(_consts[15])))
if G==H{goto w
}
k=G-H
e:if k==0{b=2
goto a
}
ad= *_i32(a,uint32(l1)+16)
l=ad
goto k
u:k=0
goto e
x:k=0
goto e
w:j=1
I=F-j
if I!=0{h=h+j
i=i+j
F=I
goto v
}
goto x
l:J=l1+20
K=9006939
if J==K{goto y
}
n=J
o=K
L=9
z:ae=int32(*_u8(a,uint32(n)))
N=int32(*_u8(a,uint32(ae)+uint32(_consts[15])))
af=int32(*_u8(a,uint32(o)))
O=int32(*_u8(a,uint32(af)+uint32(_consts[15])))
if N==O{goto A
}
q=N-O
f:if q==0{b=3
goto a
}
ag= *_i32(a,uint32(l1)+16)
Q=ag
goto m
y:q=0
goto f
B:q=0
goto f
A:p=1
P=L-p
if P!=0{n=n+p
o=o+p
L=P
goto z
}
goto B
n:u=0
goto c
g:u=0
goto c
p:t=1
X=U-t
if X!=0{r=r+t
s=s+t
U=X
goto o
}
goto g
goto g
}
func Fn1508(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,j,b,k,l,f,n,c,d,o,h,i int32
e=0
if l0==e{b=e
goto a
}
g= *_i32(a,uint32(l0))
if g==0{b=e
goto a
}
j= *_i32(a,uint32(g))
b=j
a:if b==0{goto b
}
l= *_i32(a,uint32(b)+48)
if l!=3{goto c
}
f= *_i32(a,uint32(b)+40)
if f==0{goto d
}
c=Fn37997(m,f)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
if c!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
i=0
*_u8(a,uint32(c+h))=uint8(i)
return i
b:Fn1428(m,11,1)
a=m.M
k=m.ExcPending
if k==0{return-1
}
e:return 0
c: *_i32(a,uint32(l1)+8)=1
return 0
d: *_i32(a,uint32(l1)+8)=6
n= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(l1))=n
return 0
f:base.MemoryCopy(m,h,f,c)
goto g
}
func Fn1517(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,p,b,e,q,f,r,c,s,t,g,h,u,i,j,k int32
var l,v,n,w,x,o,y,z int32
d=0
p=m.G0
b=p-16
m.G0=b
e=1
q= *_i32(a,uint32(l0)+28)
if q!=e{goto d
}
c=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==6{goto e
}
g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{n=h
goto c
}
i=9
j=c
k=g
l=4
f:Fn11503(m,i,k,0,l,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+16
return
c:w= *_i32(a,uint32(l0)+16)
Fn1518(m,b+8,n,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
o= *_i32(a,uint32(b)+12)
if o!=0{goto g
}
*_i32(a,uint32(l1)+8)=1
goto b
d:f=1
Fn11502(m,f,f)
a=m.M
r=m.ExcPending
if r==0{i=e
j=d
k=d
l=0
goto f
}
a:return
e:t= *_i32(a,uint32(c))
n=t
goto c
g:y= *_i32(a,uint32(b)+8)
Fn1735(m,o,l1,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn1775(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,k,s,b,d,e,l,n,t,f,h,i,j,o,u,p int32
var c,q,v,g,w int32
r= *_i32(a,uint32(l1)+4)
if r==1{goto e
}
f:return
e:k= *_i32(a,uint32(l1)+48)
if k!=0{goto g
}
h:Fn15435(m,l0,l1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto f
g:s= *_i32(a,uint32(l1)+20)
b=k
d=0
i:e= *_i32(a,uint32(b))
l= *_i32(a,uint32(b)+8)
if l==0{goto j
}
n=Fn15434(m,s,l)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if n==0{goto k
}
f= *_i32(a,uint32(b)+12)
if f==0{goto d
}
h= *_i32(a,uint32(n)+12)
if h==f{goto l
}
if h==0{goto m
}
if f==0{goto n
}
i=h
j=f
o:o=int32(*_u8(a,uint32(i)))
u=int32(*_u8(a,uint32(j)))
if o!=u{goto p
}
p=1
if o!=0{i=i+p
j=j+p
goto o
}
c=1
a:if c!=0{goto d
}
g=b
c:if e!=0{b=e
d=g
goto i
}
goto h
j:g=b
goto c
b:return
k:g=b
goto c
d:q=0
*_i32(a,uint32(b))=q
if d==q{goto q
}
*_i32(a,uint32(d))=e
r:Fn414(m,l0,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
g=d
goto c
l:c=1
goto a
m:c=0
goto a
n:c=0
goto a
p:c=0
goto a
q: *_i32(a,uint32(l1)+48)=e
goto r
}
func Fn1791(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,B,Y,h,q,r,C,Z,aa,D,ab,d,E,F,ac,G int32
var b,H,e,f,I,l,s,J,K,t,g,u,i,L,v,N int32
var O,n,o,P,Q,ad,R,S,ae,w,x,y,T,af,U,j int32
var z,A,V,ag,W,k,X,p,ah int32
c=0
B= *_i32(a,uint32(l0)+32)
if B==c{d=c
goto a
}
Y= *_i32(a,uint32(B)+4)
if Y!=13{d=c
goto a
}
h= *_i32(a,uint32(l0)+36)
if h==0{d=c
goto a
}
q= *_i32(a,uint32(h)+16)
r= *(*int32)(unsafe.Add(a,_consts[17]))
if q==r{goto j
}
if q&1!=0{goto k
}
C=q
l:if C!=0{d=c
goto a
}
Z= *_i32(a,uint32(h)+8)
aa=Fn15581(m,Z,r)
a=m.M
if aa==0{d=c
goto a
}
D=1
ab= *_i32(a,uint32(h)+16)
if ab!=0{d=D
goto a
}
*_i32(a,uint32(h)+16)=r
d=D
a:E=d
m:if E!=0{goto n
}
b=l1
o:H= *_i32(a,uint32(l0)+44)
if H==0{p=c
goto e
}
e=H
p:f= *_i32(a,uint32(e)+8)
I= *_i32(a,uint32(e)+36)
if I==0{goto g
}
l= *_i32(a,uint32(I)+12)
if l==0{goto g
}
s=Fn37997(m,l)
a=m.M
if s==0{goto q
}
J=int32(*_u8(a,uint32(b)))
if J==0{goto r
}
K=1
t=b+K
g=l
u=s-K
i=J
s:L=int32(*_u8(a,uint32(g)))
if i!=L{n=g
o=i
goto f
}
if L==0{n=g
o=i
goto f
}
if u==0{n=g
o=i
goto f
}
v=1
N=g+v
O=int32(*_u8(a,uint32(t)))
if O!=0{t=t+v
g=N
u=u-v
i=O
goto s
}
n=N
o=0
f:P=n
Q=o
t:ad=int32(*_u8(a,uint32(P)))
R=Q-ad
u:if R!=0{goto b
}
S=b+s
ae=int32(*_u8(a,uint32(S)))
if ae!=58{goto b
}
w=S+1
if w==f{goto v
}
if w==0{goto w
}
if f==0{goto x
}
x=w
y=f
y:T=int32(*_u8(a,uint32(x)))
af=int32(*_u8(a,uint32(y)))
if T!=af{goto z
}
U=1
if T!=0{x=x+U
y=y+U
goto y
}
j=1
c:if j==0{goto b
}
p=e
e:if l1!=b{goto A
}
h:return p
j:E=1
goto m
k:C=0
goto l
n:F=Fn13711(m,l1,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto i
}
if F!=0{goto B
}
G=l1
C:b=G
goto o
i:return 0
B:G=F
goto C
D:p=c
goto e
b:X= *_i32(a,uint32(e)+24)
if X!=0{e=X
goto p
}
goto D
g:if f==b{goto E
}
if f==0{goto F
}
if b==0{goto G
}
z=f
A=b
H:V=int32(*_u8(a,uint32(z)))
ag=int32(*_u8(a,uint32(A)))
if V!=ag{goto I
}
W=1
if V!=0{z=z+W
A=A+W
goto H
}
k=1
d:if k==0{goto b
}
p=e
goto e
q:R=0
goto u
r:P=l
Q=0
goto t
v:j=1
goto c
w:j=0
goto c
x:j=0
goto c
z:j=0
goto c
E:k=1
goto d
F:k=0
goto d
G:k=0
goto d
I:k=0
goto d
A:Fn11415(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto i
}
goto h
goto h
}
func Fn1801(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,d,i,j,e,s,f,k,t,u,v,l int32
var w,x,y,c,g,n,z,h,A,B int32
o=m.G0
b=o-32
m.G0=b
*_i32(a,uint32(b)+24)=0
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+28
q=Fn11538(m,p,8527515,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
d= *_i32(a,uint32(b)+28)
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
u= *_i32(a,uint32(b)+28)
v= *_i32(a,uint32(b)+24)
l=Fn15377(m,0,u,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if l==0{goto i
}
y= *_i32(a,uint32(l0)+16)
c=y-16
g=0
if c==g{h=g
goto d
}
n= *_i32(a,uint32(c))
if n==0{h=g
goto d
}
z= *_i32(a,uint32(n))
h=z
d:if h!=0{goto j
}
e:Fn443(m,c,l,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+32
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
x=m.ExcPending
if x!=0{goto a
}
goto b
j:Fn448(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto e
goto e
}
func Fn1819(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,G,q,H,f,I,r,s,J,t,c,K,L,u,b int32
var N,g,O,h,P,v,i,w,d,e,x,Q,R,y,j,z int32
var k,l,A,B,C,D,E,S int32
var F,T,U,n,V int64
_=T
o=0
p=1
G= *_i32(a,uint32(l0)+28)
if G!=p{goto h
}
f=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I!=6{goto i
}
t= *_i32(a,uint32(f))
if t!=0{c=t
goto c
}
b=0
j:N= *_i32(a,uint32(l0)+16)
g=N-80
Fn1813(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
F= *_i64(a,uint32(b)+8)
if F==0{goto k
}
n=F
l:h= *_i32(a,uint32(g)+16)
P= *_i32(a,uint32(g)+12)
v= *_i32(a,uint32(h+(P|base.I32_wrap_i64(n))<<2))
if v== -1{goto m
}
i=v+h
w= *_i32(a,uint32(i)+24)
if w==b{k=i
goto d
}
d=i
e=w
n:V= *_i64(a,uint32(d)+16)
if V!=n{goto b
}
if e==0{goto b
}
x= *_i32(a,uint32(e)+16)
Q= *_i32(a,uint32(b)+16)
if x!=Q{goto b
}
R=Fn37983(m,e+20,b+20,x)
a=m.M
if R==0{k=d
goto d
}
b:y= *_i32(a,uint32(d)+12)
if y== -1{goto o
}
j=y+h
z= *_i32(a,uint32(j)+24)
if z!=b{d=j
e=z
goto n
}
k=j
d:l=k
e:if l!=0{goto p
}
A=2
q: *_i32(a,uint32(l1)+8)=A
return
f:Fn11503(m,C,E,0,B,D)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
h:q=1
Fn11502(m,q,q)
a=m.M
H=m.ExcPending
if H==0{B=0
C=p
D=o
E=o
goto f
}
a:return
g:B=16
C=9
D=f
E=u
goto f
c:K= *_i32(a,uint32(c)+16)
L=Fn37997(m,c+20)
a=m.M
if K==L{b=c
goto j
}
u=1
goto g
i:r=1
s=Fn11520(m,f,r)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if s==0{u=r
goto g
}
c=s
goto c
k:T=Fn13772(m,b)
a=m.M
U= *_i64(a,uint32(b)+8)
n=U
goto l
m:l=0
goto e
o:l=0
goto e
p:A=3
goto q
}
func Fn1821(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,k,b,c,l,n,f,g,d,o,p,q,r,h,s,i int32
var t,j int32
e=0
if l1==e{goto b
}
k= *(*int32)(unsafe.Add(a,_consts[18]))
b=l0
c=e
c:l=int32(*_u8(a,uint32(b+8)))
if l!=6{goto d
}
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+16)
d=f+20
o=Fn37997(m,d)
a=m.M
if g!=o{goto e
}
if g==0{goto f
}
r=Fn37992(m,d,k)
a=m.M
h=r+d
s=int32(*_u8(a,uint32(h)))
if s!=0{goto g
}
i=0
h:if i!=0{goto i
}
j=c+1
if l1!=j{b=b+16
c=j
goto c
}
return 1
b:return 1
d:Fn11508(m,c+1,4,b)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
e:Fn11511(m,c+1,8582139,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
f:Fn1427(m,12,8763780,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
g:i=h
goto h
i:Fn1427(m,5,8993907,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
}
func Fn1861(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,b,p,h,B,q,C,D,r,s,E,i,j,F,t,k int32
var u,c,d,v,G,H,w,l,x,n,e,I,f,J,y,K int32
var L,N,O,g int32
var z,P,Q,o,R int64
_,_=N,P
A=m.G0
b=A-16
m.G0=b
if l1==0{goto f
}
r= *_i32(a,uint32(l0)+4)
if r==0{goto g
}
i=r
h:z= *_i64(a,uint32(l1)+8)
if z==0{goto i
}
o=z
j:j= *_i32(a,uint32(i)+16)
F= *_i32(a,uint32(i)+12)
t= *_i32(a,uint32(j+(F|base.I32_wrap_i64(o))<<2))
if t== -1{goto k
}
k=t+j
u= *_i32(a,uint32(k)+24)
if u==l1{n=k
goto d
}
c=k
d=u
l:R= *_i64(a,uint32(c)+16)
if R!=o{goto b
}
if d==0{goto b
}
v= *_i32(a,uint32(d)+16)
G= *_i32(a,uint32(l1)+16)
if v!=G{goto b
}
H=Fn37983(m,d+20,l1+20,v)
a=m.M
if H==0{n=c
goto d
}
b:w= *_i32(a,uint32(c)+12)
if w== -1{goto m
}
l=w+j
x= *_i32(a,uint32(l)+24)
if x!=l1{c=l
d=x
goto l
}
n=l
d:e=n
e:if e!=0{goto n
}
f=Fn11441(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
y=0
Fn13253(m,f,y,1233,y)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(f)+56)=0
L= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=f
N=Fn13285(m,L,l1,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
g=f
c:m.G0=b+16
return g
f:p= *_i32(a,uint32(l0))
if p!=0{g=p
goto c
}
h=Fn11441(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0))=h
q=0
Fn13253(m,h,q,1233,q)
a=m.M
C=m.ExcPending
if C==0{*_i32(a,uint32(h)+56)=0
D= *_i32(a,uint32(l0))
g=D
goto c
}
a:return 0
g:s=Fn13254(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+4)=s
i=s
goto h
i:P=Fn13772(m,l1)
a=m.M
Q= *_i64(a,uint32(l1)+8)
o=Q
goto j
k:e=0
goto e
m:e=0
goto e
n:I= *_i32(a,uint32(e))
g=I
goto c
}
func Fn1931(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,j,k,b,f,g,h int64
var l,n,o,p,q,r,c,s,t,u,i,v int32
_=s
d= *_i64(a,uint32(l0)+32)
if d==0{goto b
}
o=Fn13257(m,base.I32_wrap_i64(d))
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=o
e= *_i64(a,uint32(l0)+32)
if 0<e{goto c
}
d:return
b:l=Fn13254(m)
a=m.M
n=m.ExcPending
if n==0{*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=l
return
}
a:return
c:j= *_i64(a,uint32(l0)+8)
k= *_i64(a,uint32(l0)+16)
b=k
f=e
e:q= *_i32(a,uint32(l1))
r= *_i32(a,uint32(l0))
c=r+base.I32_wrap_i64(b&(j+4294967295))<<4
s=Fn13301(m,q,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u8(a,uint32(c)+9))
if u!=0{goto f
}
g:g=1
h=f-g
if h!=0{b=b+g
f=h
goto e
}
goto d
f:i= *_i32(a,uint32(c))
v= *_i32(a,uint32(i))
*_i32(a,uint32(i))=v+1
goto g
}
func Fn1941(m*base.Module,l0 int32){a:=m.M
var c,k,e,b,d,l,f,n,o,g,p,q,h,r,i,s int32
var j,t,u,v,w int32
c= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l0)+12)
if k!=0{goto b
}
j=c
c:Fn11415(m,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+4)
Fn11415(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn11415(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
b:e= *_i32(a,uint32(l0)+8)
if e!=0{goto d
}
i=c
e: *_i64(a,uint32(l0)+8)=0
s= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=s
j=i
goto c
d:b=c
f:d=b+8
l=int32(*_u8(a,uint32(d)))
if l!=0{goto g
}
h:h=b+32
if uint32(h)<uint32(c+e<<5){b=h
goto f
}
r= *_i32(a,uint32(l0))
i=r
goto e
g:f=b+24
n=int32(*_u8(a,uint32(f)))
if n!=0{goto i
}
j:Fn13803(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(d))=0
k: *_i32(a,uint32(b+28))= -1
goto h
i:Fn13803(m,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
*_i32(a,uint32(f))=g
p=int32(*_u8(a,uint32(d)))
if p==g{goto k
}
goto j
a:return
}
func Fn1989(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,b,l,d,f,n,o,c,g,p,q,h,r,s,i,j int32
var t,e,u,v,w,x int32
_=u
k=m.G0
b=k-16
m.G0=b
if l1==0{goto a
}
l=int32(*_u8(a,uint32(l1)+8))
if l==7{goto d
}
r=int32(*_u8(a,uint32(l1)+8))
if r!=8{goto e
}
s= *_i32(a,uint32(l1))
i= *_i32(a,uint32(s)+16)
j= *(*int32)(unsafe.Add(a,_consts[19]))
if i==j{goto f
}
t=Fn13700(m,i,j)
a=m.M
e=t
b:if e!=0{goto g
}
w= *(*int32)(unsafe.Add(a,_consts[20]))
Fn1920(m,w,8522245,0)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
a:m.G0=b+16
return
d:d= *_i32(a,uint32(l1))
f= *_i32(a,uint32(d)+20)
if f==0{goto a
}
n= *_i32(a,uint32(d)+8)
o= *_i32(a,uint32(d)+16)
c=o
g=f
h:p=int32(*_u8(a,uint32(c+8)))
if p!=0{goto i
}
j:h=g-1
if h!=0{c=c+(32-n<<2&16)
g=h
goto h
}
goto a
i:Fn1987(m,l0,c,l2)
a=m.M
q=m.ExcPending
if q==0{goto j
}
c:return
e:e=0
goto b
f:e=1
goto b
g: *_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=l0
u=Fn8446(m,l1,1261,b+8)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
goto a
goto a
}
func Fn2008(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,g,h,i,j,k,l,c int32
var n,o,p,q,d int64
e=m.G0
b=e-48
m.G0=b
n= *_i64(a,uint32(l1))
f= *_i32(a,uint32(l1)+8)
o= *_i64(a,uint32(l0))
g= *_i32(a,uint32(l0)+8)
*(*int32)(unsafe.Add(a,_consts[21]))=2
*(*int32)(unsafe.Add(a,_consts[22]))=b
*(*int32)(unsafe.Add(a,_consts[23]))=b+16
*_i32(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=o
*_i32(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=n
h=Fn12021(m,27975176,27975224)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
c=0
c:m.G0=b+48
return c
a:return 0
b:j=int32(*_u8(a,uint32(b)+8))
if j==4{goto d
}
q=Fn13641(m,b,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=q
e:Fn13803(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=base.I32_wrap_i64(d)
goto c
d:p= *_i64(a,uint32(b))
d=p
goto e
}
func Fn2148(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,g,b,h,i,j,k,l,n,o,c,p,d,q,f,r int32
e=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+8)=e
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
i=Fn11538(m,h,8391105,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i== -1{goto a
}
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(k-8))
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(b)+8)
c=Fn1977(m,l,n,o)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if c==0{goto a
}
d= *_i32(a,uint32(c))
q= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1)+4)=q
*_i32(a,uint32(l1))=d
if f&65280==0{goto a
}
r= *_i32(a,uint32(d))
*_i32(a,uint32(d))=r+1
a:m.G0=b+16
return
b:return
}
func Fn2186(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,c,l,n,e,f,o,p,q,r,s,t,g,d int32
var h,u,v,w,i,x int32
var y,z,A,B,C,D,E,F int64
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+16)
c=k-80
l=int32(*_u8(a,uint32(c)+76))
if l==1{goto c
}
e=1262
d:f=0
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+8)=f
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
p=Fn11538(m,o,9511338,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(l0)+16)
Fn1984(m,r-80)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+8)
if t<=0{goto b
}
g=0
d=g
h=g
e:u= *_i32(a,uint32(c))
v= *_i32(a,uint32(b)+12)
Fn1987(m,u,v+d,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=h+1
x= *_i32(a,uint32(b)+8)
if i<x{d=d+16
h=i
goto e
}
b:m.G0=b+16
return
c:y= *_i64(a,uint32(c)+48)
*(*int64)(unsafe.Add(a,_consts[24]))=y
z= *_i64(a,uint32(c)+40)
*(*int64)(unsafe.Add(a,_consts[25]))=z
A= *_i64(a,uint32(c)+32)
*(*int64)(unsafe.Add(a,_consts[22]))=A
B= *_i64(a,uint32(c)+24)
*(*int64)(unsafe.Add(a,_consts[26]))=B
C= *_i64(a,uint32(c)+16)
*(*int64)(unsafe.Add(a,_consts[27]))=C
D= *_i64(a,uint32(c)+8)
*(*int64)(unsafe.Add(a,_consts[28]))=D
E= *_i64(a,uint32(c)+56)
*(*int64)(unsafe.Add(a,_consts[29]))=E
F= *_i64(a,uint32(c)+64)
*(*int64)(unsafe.Add(a,_consts[30]))=F
n= *_i32(a,uint32(c)+72)
*(*int32)(unsafe.Add(a,_consts[31]))=n
e=1263
goto d
a:return
}
func Fn2551(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,g,h,i,j,k,l,n,b,o,p,e int32
var d int64
f=m.G0
c=f-16
m.G0=c
g= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(c)+4)=g
*_i32(a,uint32(c))=c+12
h=Fn11538(m,1,9242667,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!= -1{goto b
}
c:m.G0=c+16
return
a:return
b:j= *_i32(a,uint32(c)+12)
k= *_i32(a,uint32(j))
l= *_i32(a,uint32(k-8))
n=m.G0
b=n-48
m.G0=b
d=0
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i32(a,uint32(b)+32)= -1077936128
*_i32(a,uint32(b))=1069547520
o=Fn2582(m,l,b,float32(1),float32(127))
a=m.M
p=m.ExcPending
if p!=0{goto a
}
m.G0=b+48
if o==1{goto d
}
e=2
e: *_i32(a,uint32(l1)+8)=e
goto c
d:e=3
goto e
}
func Fn2578(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,b,c,f,e,j,k,l,n,o,p,q,r,g,s,t int32
var u,h,d int32
i=m.G0
b=i-16
m.G0=b
if 0<l2{goto d
}
e:d=0
a:m.G0=b+16
return d
d:c=l0+3088
f=l2
f:e=1
j=Fn2649(m,b+4,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j==0{d=e
goto a
}
l=Fn2649(m,b+8,l1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l==0{d=e
goto a
}
o=Fn2649(m,b+12,l1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{d=e
goto a
}
if l3!=0{goto g
}
c:g=1
*_i32(a,uint32(c))=g
s= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c-3072))=s
t= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c-2048))=t
u= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c-1024))=u
h=f-g
if h!=0{c=c+4
f=h
goto f
}
goto e
b:return 0
g:q=Fn2649(m,b,l1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{d=e
goto a
}
goto c
goto c
}
func Fn2791(m*base.Module,l0 int64,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var e,f,b,c,g int32
var d int64
if l0<=0{goto c
}
switch base.I32_wrap_i64(l1)&3-2{case 0:b= -1
goto d
case 1:goto e
default:}
b=1
d: *_i32(a,uint32(l2))=b
d=l1&28
if 16<uint64(d){goto a
}
switch base.I32_wrap_i64(d)-1{case 0,1,2,4,5,6,8,9,10,11,12,13,14:goto a
case 3:goto f
case 7:goto g
default:}
*_i32(a,uint32(l3))=0
return 1
c:Fn11511(m,2,9426023,0)
a=m.M
e=m.ExcPending
if e==0{return 0
}
b:return 0
e:Fn11511(m,3,8561574,0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return 0
a:Fn11511(m,3,8561613,0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return 0
g:c=1
*_i32(a,uint32(l3))=c
return c
f: *_i32(a,uint32(l3))= -1
return 1
}
func Fn2855(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,j,c,d,k,p,l,e,q,n,f,r,s,g,h,i int32
var o,t,u int32
b=0
if l2==b{goto a
}
j= *_i32(a,uint32(l0))
if l2!=1{goto b
}
i=j
o=b
c:t=int32(*_u8(a,uint32(l1+o)))
u= *_i32(a,uint32((t^int32(uint32(i)>>24))<<2)+uint32(_consts[33]))
*_i32(a,uint32(l0))=u^i<<8
a:return
b:c=j
d=b
d:k=l1+d
p=int32(*_u8(a,uint32(k)))
l=24
e=2
q= *_i32(a,uint32((p^int32(uint32(c)>>(uint(l)%32)))<<(uint(e)%32))+uint32(_consts[33]))
n=8
f=q^c<<(uint(n)%32)
*_i32(a,uint32(l0))=f
r=int32(*_u8(a,uint32(k+1)))
s= *_i32(a,uint32((r^int32(uint32(f)>>(uint(l)%32)))<<(uint(e)%32))+uint32(_consts[33]))
g=s^f<<(uint(n)%32)
*_i32(a,uint32(l0))=g
h=d+e
if l2&-2!=h{c=g
d=h
goto d
}
if l2&1==0{goto a
}
i=g
o=h
goto c
}
func Fn2912(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,l,c,d,e,f,g,h,i,j,k,n,o,p,q,r int32
b= *_i32(a,uint32(l1))
l= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(l1)+4)
d=c&3
if d!=0{e=int32(uint32(c)>>(uint(32-d<<3)%32))
f=(int32(uint32(e*-862048943)>>17)|e*380141568)*461845907^b
}else{f=b
}
g=f^l
h=16
i=(int32(uint32(g)>>(uint(h)%32))^g)* -2048144789
j=(int32(uint32(i)>>13)^i)* -1028477387
k=int32(uint32(j)>>(uint(h)%32))^j
*_i32(a,uint32(l1))=k
n=int32(uint32(k)>>24)
*_u8(a,uint32(l0))=uint8(n)
o=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+1)=uint8(o)
p= *_i32(a,uint32(l1))
q=int32(uint32(p)>>8)
*_u8(a,uint32(l0)+2)=uint8(q)
r= *_i32(a,uint32(l1))
*_u8(a,uint32(l0)+3)=uint8(r)
return
}
func Fn3287(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,c,n,o,d,p,q,r,s,b,e,t int32
var u,v,w,x,y,f,g,z int32
_=t
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
k=int32(*_u8(a,uint32(l0)+8))
if k!=8{goto b
}
l=int32(*_u8(a,uint32(l1)+8))
if l!=8{goto b
}
c= *_i32(a,uint32(l0))
n= *_i32(a,uint32(c)+20)
o= *_i32(a,uint32(n)+96)
d= *_i32(a,uint32(l1))
p= *_i32(a,uint32(d)+20)
q= *_i32(a,uint32(p)+96)
if o==q{goto e
}
b:r=Fn13586(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=r
f:z=m.G0
m.G0=z+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:b= *_i32(a,uint32(c-8))
if b!=0{goto g
}
c:t=Fn11970(m,0,9007504,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h:f=1
i:g=f
goto f
a:return 0
j:v= *_i32(a,uint32(b))
w= *_i32(a,uint32(v)+12)
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,b,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{f=0
goto i
}
goto h
g:e= *_i32(a,uint32(d-8))
if e!=0{goto j
}
goto c
goto c
}
func Fn3364(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,h,b,i,j,k,l,d,n,o,p,e,q,f,g,r int32
var s int32
c=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=b+12
if k==8{goto c
}
d=0
d:n=Fn11539(m,j,d,9242667,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(p))
Fn3096(m,e-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f= *_i32(a,uint32(e-8))
if f==0{goto e
}
s=int32(*_u8(a,uint32(f)+140))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(int32(uint32(s)>>5))
b:m.G0=b+16
return
a:return
c:d=l0+16
goto d
e:g=0
Fn13876(m,g,8684739,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn3365(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,h,b,i,j,k,l,d,n,o,p,e,q,f,g,r int32
var s int32
c=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=b+12
if k==8{goto c
}
d=0
d:n=Fn11539(m,j,d,9242667,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(p))
Fn3096(m,e-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f= *_i32(a,uint32(e-8))
if f==0{goto e
}
s=int32(*_u16(a,uint32(f)+141))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(s&7)
b:m.G0=b+16
return
a:return
c:d=l0+16
goto d
e:g=0
Fn13876(m,g,8684739,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn3379(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,h,b,i,j,k,l,d,n,o,p,e,q,f,g,r int32
var s float64
c=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=b+12
if k==8{goto c
}
d=0
d:n=Fn11539(m,j,d,9242667,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(p))
Fn3096(m,e-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f= *_i32(a,uint32(e-8))
if f==0{goto e
}
s= *_f64(a,uint32(f)+232)
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=s
b:m.G0=b+16
return
a:return
c:d=l0+16
goto d
e:g=0
Fn13876(m,g,8684739,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn3407(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,h,b,i,j,k,l,d,n,o,p,e,f,q,r,g int32
var s,t,u int32
c=0
h=m.G0
b=h-32
m.G0=b
*_i32(a,uint32(b)+24)=c
Fn3096(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+8)=b+28
if k==8{goto c
}
d=0
d:n=Fn11539(m,j,d,9154809,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p= *_i32(a,uint32(b)+24)
e= *_i32(a,uint32(p))
f=e-32
Fn3096(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(e-24))
if r==0{goto e
}
t= *_i32(a,uint32(b)+28)
Fn3408(m,f,t,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+32
return
a:return
c:d=l0+16
goto d
e:g=0
Fn13876(m,g,8656438,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn3427(m*base.Module,l0 int32){a:=m.M
var h,i,j,k,d,c,l,n,o,e,b,f,p,g,q,r int32
var s,t int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
Fn13803(m,l0-24)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=l0-32
c= *_i32(a,uint32(d))
if c!=0{goto d
}
e:e=l0-8
b= *_i32(a,uint32(e))
if b!=0{goto f
}
g:Fn3096(m,l0-40)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn13600(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=m.G0
m.G0=t+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(d))=0
goto e
f:f= *_i32(a,uint32(b)+4)
if f&64!=0{goto b
}
p= *_i32(a,uint32(b))
g=p-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
if f&128!=0{goto h
}
Fn11415(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b: *_i32(a,uint32(e))=0
goto g
h:Fn38023(m,b)
a=m.M
goto b
}
func Fn3467(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,c,d,j,b,k,f,l,n,o,e,p,q,r int32
var s int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
c=i-16
m.G0=c
d=Fn34278(m,124)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d==0{goto b
}
b=Fn34214(m,d,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=0
*_i32(a,uint32(b)+120)=f
*_i64(a,uint32(b)+112)= -4294967296
*_i32(a,uint32(b))=21352072
*_i32(a,uint32(c)+12)=f
if l0==b{goto b
}
l= *_i32(a,uint32(l0)+112)
n=Fn35799(m,0,l,c+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+112)=n
e= *_i32(a,uint32(b)+120)
if e!=0{goto e
}
c: *_i64(a,uint32(b)+116)=4294967295
s= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(b)+116)=s
b:m.G0=c+16
return d
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:p= *_i32(a,uint32(e))
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32))(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
goto c
}
func Fn3543(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,i,b,j,k,l,n,e,o,p,q,f,r,c,g,s int32
var t,h int32
d=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=d
Fn3096(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=b+12
if l==8{goto c
}
e=0
d:o=Fn11539(m,k,e,9242667,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(q))
Fn3096(m,f-16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c= *_i32(a,uint32(f-8))
if c==0{goto e
}
if c==0{goto f
}
t= *_i32(a,uint32(c)+108)
h=t
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(h)
b:m.G0=b+16
return
a:return
c:e=l0+16
goto d
e:g=0
Fn13876(m,g,8948204,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f:h=0
goto g
}
func Fn3765(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,h,r,s,i,j,k,t,u,l,d,e,n,o int32
var v,w,p,q,f int32
b=0
if l1!=0{goto a
}
f=0
b:return(f^int32(uint32(f)>>11))*32769
a:if l1!=1{goto c
}
n=b
o=b
d:v=int32(*_u8(a,uint32(l0+o)))
w=int32(*_u8(a,uint32(v)+uint32(_consts[38])))
p=(n+w)*1025
q=int32(uint32(p)>>6)^p
e:f=q*9
goto b
c:g=b
c=b
f:h=l0+c
r=int32(*_u8(a,uint32(h)))
s=int32(*_u8(a,uint32(r)+uint32(_consts[38])))
i=1025
j=(g+s)*i
k=6
t=int32(*_u8(a,uint32(h+1)))
u=int32(*_u8(a,uint32(t)+uint32(_consts[38])))
l=(int32(uint32(j)>>(uint(k)%32))^j+u)*i
d=int32(uint32(l)>>(uint(k)%32))^l
e=c+2
if l1&-2!=e{g=d
c=e
goto f
}
if l1&1==0{q=d
goto e
}
n=d
o=e
goto d
}
func Fn3808(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,c,d,j,h,e,k,f,l,b,i,n int32
g=l4
c= *_i32(a,uint32(l0)+32)
d=c+12
*_i32(a,uint32(l0)+32)=d
j= *_i32(a,uint32(l0)+28)
if uint32(d)<uint32(j){goto b
}
h= *_i32(a,uint32(l0)+24)
e=d-h
k=base.I32_div_s(e,int32(12))
if uint32(k)<=4294966271{goto c
}
d: *_i32(a,uint32(l0)+164)=2
return 0
a:n= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(n)+4)=l1
return i
b: *_u8(a,uint32(c)+20)=uint8(g)
*_i32(a,uint32(c)+16)=l3
*_i32(a,uint32(c)+12)=l2
i=d
goto a
e: *_i32(a,uint32(l0)+24)=f
b=e+f
*_i32(a,uint32(l0)+32)=b
*_u8(a,uint32(b)+8)=uint8(g)
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l2
*_i32(a,uint32(l0)+28)=b+12288
i=b
goto a
c:f=Fn4328(m,h,e+12288)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
if f!=0{goto e
}
goto d
f:return 0
}
func Fn3890(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,i,j,k,l,h int32
b=int32(*_u8(a,uint32(l2)))
switch b-43{case 0,2:goto c
default:}
if uint32((b-48)&255)<10{goto b
}
e=b
f=l2
d:if e&255!=46{goto a
}
g=f+1
if uint32(l3)<=uint32(g){goto a
}
i=int32(*_u8(a,uint32(g)))
if 9<uint32((i-48)&255){goto a
}
b:j=0
*_u8(a,uint32(l1)+25)=uint8(j)
k=Fn3885(m,l0,l1,l2,l3)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
return k
a: *_i32(a,uint32(l1)+12)=46
*_i32(a,uint32(l1)+56)=12
h=1
*_i32(a,uint32(l1)+4)=h
return l2+h
c:c=l2+1
if uint32(l3)<=uint32(c){goto a
}
d=int32(*_u8(a,uint32(c)))
if 10<=uint32((d-48)&255){e=d
f=c
goto d
}
goto b
e:return 0
}
func Fn3988(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,b,c,d,n,i,o,j,p,k,e,l,q int32
f= *_i32(a,uint32(l1))
if uint32(f)<uint32(l2){goto a
}
b:return 0
a:g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(l0)+8)
b=f
c=g
d=g<<2
c:n=int32(*_i8(a,uint32(b)))
if 0<=n{goto d
}
if uint32(h)<=uint32(c){goto e
}
j=b+1
*_i32(a,uint32(l1))=j
p=int32(*_u8(a,uint32(b)))
k=p|63232
e=j
f:l=c+1
*_i32(a,uint32(l0)+12)=l
q= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(q+d))=k
if uint32(e)<uint32(l2){b=e
c=l
d=d+4
goto c
}
goto b
d:if!(uint32(h)<=uint32(c)){i=b+1
*_i32(a,uint32(l1))=i
o=int32(*_u8(a,uint32(b)))
k=o
e=i
goto f
}
return 15
e:return 15
}
func Fn4117(m*base.Module,l0 int32)int32{a:=m.M
var d,f,g,h,i,e,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,c,b,B int32
d=0
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
if l0==0{c=d
goto c
}
i= *_i32(a,uint32(l0)+44)
switch i-1{case 0,2,7,8,9:goto e
case 1:goto f
case 3:goto g
default:c=d
case 6:goto h
case 10:goto i
}
c:b=c
a:B=m.G0
m.G0=B+32
return b
d:base.Wasm_trap_unreachable()
for{}
h:z=Fn3946(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c=z
goto c
i:x=Fn3928(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
b=x
goto a
g:v=Fn3923(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=v
goto a
f:t=Fn3920(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=t
goto a
e:e= *_i32(a,uint32(l0)+4)
if 198<=uint32(e){goto j
}
p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(e<<5+p<<2)+uint32(_consts[39]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
b=r
goto a
j:j= *_i32(a,uint32(l0)+12)
if j==2{goto k
}
n=Fn3936(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
b=n
goto a
k:k=Fn3928(m,l0)
a=m.M
l=m.ExcPending
if l==0{b=k
goto a
}
b:return 0
}
func Fn4221(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,j,k,f,g,d,h,c,l,e,n int32
b= *_i32(a,uint32(l0)+68)
i=int32(*_u8(a,uint32(l1)))
j= *_i32(a,uint32(i<<2)+uint32(_consts[40]))
if j!=255{goto a
}
f=3143
b: *_i32(a,uint32(l0))=f
g= *_i32(a,uint32(l0)+72)
if uint32(g)<uint32(b+1){goto c
}
e=b
d:n=47
*_u8(a,uint32(e))=uint8(n)
*_i32(a,uint32(l0)+68)=e+1
return l1
a:k= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+100)=b-k+1
f=3148
goto b
e: *_i32(a,uint32(l0)+124)=2
return l2
c:d= *_i32(a,uint32(l0)+64)
h=g-d+4097
c=Fn4328(m,d,h)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
*_i32(a,uint32(l0)+64)=c
if c==0{goto e
}
*_i32(a,uint32(l0)+72)=c+h
e=c+(b-d)
goto d
f:return 0
}
func Fn4239(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,c,d,h,b,l,i,n,j,e,k int32
*_i32(a,uint32(l0)+112)=0
f=int32(*_u8(a,uint32(l1)))
if f|32==120{goto a
}
*_i32(a,uint32(l0))=3169
return l1
b: *_i32(a,uint32(l0)+124)=2
return l2
a:g= *_i32(a,uint32(l0)+72)
c= *_i32(a,uint32(l0)+68)
if uint32(g)<uint32(c+1){goto c
}
j=f
e=c
d: *_u8(a,uint32(e))=uint8(j)
*_i32(a,uint32(l0))=3168
k=1
*_i32(a,uint32(l0)+68)=e+k
return l1+k
c:d= *_i32(a,uint32(l0)+64)
h=g-d+4097
b=Fn4328(m,d,h)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
*_i32(a,uint32(l0)+64)=b
if b==0{goto b
}
*_i32(a,uint32(l0)+72)=b+h
i=b+(c-d)
*_i32(a,uint32(l0)+68)=i
n=int32(*_u8(a,uint32(l1)))
j=n
e=i
goto d
e:return 0
}
func Fn4266(m*base.Module,l0 int32)int32{a:=m.M
var n,N,O,f,P,c,o,p,q,r,Q,s,t,g,h,u int32
var v,R,w,x,y,d,z,S,A,B,C,D,E,T,F,G int32
var i,j,H,I,U,J,K,L,e,k,l,b int32
n=0
N= *_i32(a,uint32(l0)+12)
switch N-3{case 0:goto e
case 1:goto f
default:}
b:return 0
a:return b
f:k=1
l= *_i32(a,uint32(l0)+4)
if l==46{b=k
goto a
}
if l==188{b=k
goto a
}
if l!=86{goto b
}
b=k
goto a
e:O= *_i32(a,uint32(l0)+4)
if O!=16{goto b
}
f=Fn3937(m,l0,8857443,8)
a=m.M
P=m.ExcPending
if P!=0{goto g
}
if f==0{b=n
goto a
}
c= *_i32(a,uint32(f)+60)
if c==0{b=n
goto a
}
o= *_i32(a,uint32(c)+4)
if o==9{goto h
}
A=c
B=o
i:if B!=21{goto b
}
C= *_i32(a,uint32(A))
D=int32(*_u8(a,uint32(C)))
E=int32(*_u8(a,uint32(D)+uint32(_consts[38])))
T=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
F=int32(*_u8(a,uint32(T)+uint32(_consts[38])))
G=base.B2i32(E==F)
if D==0{e=G
goto c
}
if E!=F{e=G
goto c
}
i=C+1
j=8790193
j:H=int32(*_u8(a,uint32(i)))
I=int32(*_u8(a,uint32(H)+uint32(_consts[38])))
U=int32(*_u8(a,uint32(j)))
J=int32(*_u8(a,uint32(U)+uint32(_consts[38])))
K=base.B2i32(I==J)
if H==0{e=K
goto c
}
L=1
if I==J{i=i+L
j=j+L
goto j
}
e=K
c:if e==0{goto b
}
return 1
g:return 0
h:p= *_i32(a,uint32(c))
q=int32(*_u8(a,uint32(p)))
r=int32(*_u8(a,uint32(q)+uint32(_consts[38])))
Q=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
s=int32(*_u8(a,uint32(Q)+uint32(_consts[38])))
t=base.B2i32(r==s)
if q==0{d=t
goto d
}
if r!=s{d=t
goto d
}
g=p+1
h=8792239
k:u=int32(*_u8(a,uint32(g)))
v=int32(*_u8(a,uint32(u)+uint32(_consts[38])))
R=int32(*_u8(a,uint32(h)))
w=int32(*_u8(a,uint32(R)+uint32(_consts[38])))
x=base.B2i32(v==w)
if u==0{d=x
goto d
}
y=1
if v==w{g=g+y
h=h+y
goto k
}
d=x
d:if d==0{z= *_i32(a,uint32(f)+60)
S= *_i32(a,uint32(z)+4)
A=z
B=S
goto i
}
return 1
}
func Fn4400(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,b,k,l,g,c,h,d,n,i,o,p,e,f,q,r int32
var z,s,t,A,u,B,C,v,w,x,D,j int32
y=m.G0
b=y-16
m.G0=b
if l1!=4{goto b
}
k=8547355
l=int32(*_u8(a,uint32(l0)))
if l==0{goto e
}
g=l0+1
c=k
h=3
d=l
f:n=int32(*_u8(a,uint32(c)))
if d!=n{e=c
f=d
goto a
}
if n==0{e=c
f=d
goto a
}
if h==0{e=c
f=d
goto a
}
i=1
o=c+i
p=int32(*_u8(a,uint32(g)))
if p!=0{g=g+i
c=o
h=h-i
d=p
goto f
}
e=o
f=0
a:q=e
r=f
g:z=int32(*_u8(a,uint32(q)))
if r-z!=0{goto b
}
s=1
t=Fn11492(m,s,4)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
*_i32(a,uint32(t))=23254548
*_i32(a,uint32(b)+12)=t
w=s
h:x= *(*int32)(unsafe.Add(a,_consts[43]))
if x!=0{goto i
}
j: *(*int32)(unsafe.Add(a,_consts[44]))=w
D= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[43]))=D
j=0
d:m.G0=b+16
return j
b:u= -1
B=Fn4408(m,l0,l1,b+12,b+8,1,0)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
if B== -1{j=u
goto d
}
v= *_i32(a,uint32(b)+8)
if v==0{j=u
goto d
}
w=v
goto h
e:q=k
r=0
goto g
c:return 0
i:Fn38023(m,x)
a=m.M
goto j
}
func Fn4642(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,j,c,k,l,n,o,p,q,r,s,t,u int32
var v,w,d,e,x,y,z,b,A int32
_=y
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(l0)+28)
*_i64(a,uint32(l0)+28)=0
c= -1
switch j-1{case 0:goto e
case 1:goto f
default:}
c:d=0
e= *_i32(a,uint32(l0)+20)
if e==d{b=d
goto a
}
x= *_i32(a,uint32(l0)+24)
y=m.T0[e].(func(*base.Module,int32)int32)(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
b=d
a:A=m.G0
m.G0=A+32
return b
d:base.Wasm_trap_unreachable()
for{}
f:p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(l0)+16)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,61,p)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r<0{b=c
goto a
}
t= *_i32(a,uint32(l0)+24)
u= *_i32(a,uint32(l0)+16)
v=m.T0[u].(func(*base.Module,int32,int32)int32)(m,i,t)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v<0{b=c
goto a
}
goto c
e:k= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(l0)+16)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,61,k)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if 0<=n{goto c
}
b=c
goto a
b:return 0
}
func Fn4672(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,i,j,g,h,k,l,n,o,p,d,e,f,b int32
c= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l1))
j=c+i
if i==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:k=int32(*_i8(a,uint32(h)))
l=k&255
if k<0{goto e
}
p=l
f: *_i32(a,uint32(g))=p
d=g+4
e=h+1
if uint32(j)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=j-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:n=int32(*_u16(a,uint32(l<<1)+uint32(_consts[45])))
if n!=0{goto g
}
o= -1
h:p=o
goto f
g:o=n
goto h
}
func Fn4674(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,i,j,g,h,k,l,n,o,p,d,e,f,b int32
c= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l1))
j=c+i
if i==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:k=int32(*_i8(a,uint32(h)))
l=k&255
if k<= -97{goto e
}
p=l
f: *_i32(a,uint32(g))=p
d=g+4
e=h+1
if uint32(j)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=j-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:n=int32(*_u16(a,uint32(l<<1)+uint32(_consts[46])))
if n!=0{goto g
}
o= -1
h:p=o
goto f
g:o=n
goto h
}
func Fn4676(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,i,j,g,h,k,l,n,o,p,d,e,f,b int32
c= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l1))
j=c+i
if i==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:k=int32(*_i8(a,uint32(h)))
l=k&255
if k<0{goto e
}
p=l
f: *_i32(a,uint32(g))=p
d=g+4
e=h+1
if uint32(j)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=j-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:n=int32(*_u16(a,uint32(l<<1)+uint32(_consts[47])))
if n!=0{goto g
}
o= -1
h:p=o
goto f
g:o=n
goto h
}
func Fn4678(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,i,j,g,h,k,l,n,o,p,d,e,f,b int32
c= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l1))
j=c+i
if i==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:k=int32(*_i8(a,uint32(h)))
l=k&255
if k<0{goto e
}
p=l
f: *_i32(a,uint32(g))=p
d=g+4
e=h+1
if uint32(j)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=j-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:n=int32(*_u16(a,uint32(l<<1)+uint32(_consts[48])))
if n!=0{goto g
}
o= -1
h:p=o
goto f
g:o=n
goto h
}
func Fn4680(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,i,j,g,h,k,l,n,o,p,d,e,f,b int32
c= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l1))
j=c+i
if i==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:k=int32(*_i8(a,uint32(h)))
l=k&255
if k<0{goto e
}
p=l
f: *_i32(a,uint32(g))=p
d=g+4
e=h+1
if uint32(j)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=j-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:n=int32(*_u16(a,uint32(l<<1)+uint32(_consts[49])))
if n!=0{goto g
}
o= -1
h:p=o
goto f
g:o=n
goto h
}
func Fn4682(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,i,j,g,h,k,l,n,o,p,d,e,f,b int32
c= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l1))
j=c+i
if i==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:k=int32(*_i8(a,uint32(h)))
l=k&255
if k<0{goto e
}
p=l
f: *_i32(a,uint32(g))=p
d=g+4
e=h+1
if uint32(j)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=j-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:n=int32(*_u16(a,uint32(l<<1)+uint32(_consts[50])))
if n!=0{goto g
}
o= -1
h:p=o
goto f
g:o=n
goto h
}
func Fn4684(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,i,j,g,h,k,l,n,o,p,d,e,f,b int32
c= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l1))
j=c+i
if i==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:k=int32(*_i8(a,uint32(h)))
l=k&255
if k<0{goto e
}
p=l
f: *_i32(a,uint32(g))=p
d=g+4
e=h+1
if uint32(j)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=j-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:n=int32(*_u16(a,uint32(l<<1)+uint32(_consts[51])))
if n!=0{goto g
}
o= -1
h:p=o
goto f
g:o=n
goto h
}
func Fn4872(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,j,k,l,n,o,f,p,q,c,r,g,s,t,u int32
var v,d,h,w,i,x int32
_,_=l,t
b= *_i32(a,uint32(l0))
if b==0{goto c
}
k= *_i32(a,uint32(l1)+16)
l=Fn36453(m,b,l1+20,k,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if b==0{goto d
}
o= *_i32(a,uint32(b)+104)
f=o
e:p=int32(*_u8(a,uint32(f)+2))
if p!=1{goto a
}
if b==0{goto f
}
q= *_i32(a,uint32(b)+104)
c=q
g:r=int32(*_u8(a,uint32(c)+2))
if r!=1{goto a
}
g= *_i32(a,uint32(c)+4)
s= *_i32(a,uint32(g)+16)
t=Fn36453(m,b,g+20,s,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v=0
*_u8(a,uint32(c)+2)=uint8(v)
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(d)+4)
if h&64!=0{goto a
}
w= *_i32(a,uint32(d))
i=w-1
*_i32(a,uint32(d))=i
if i!=0{goto a
}
if h&128!=0{goto h
}
Fn11415(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
a:return 0
c:e=0
Fn10898(m,e,2,8883298,e)
a=m.M
j=m.ExcPending
if j==0{return-1
}
b:return 0
d:f=0
goto e
f:c=0
goto g
h:Fn38023(m,d)
a=m.M
return 0
}
func Fn4887(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,n,o,p,c,q,r,d,s,e int32
var t,f int32
g=m.G0
b=g-32
m.G0=b
*_i64(a,uint32(b)+16)=0
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
i=Fn11538(m,h,8391991,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto b
}
c:m.G0=b+32
return
a:return
b:k= *_i32(a,uint32(b)+24)
Fn4889(m,b+28)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+28)
Fn4891(m,b+16,k,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn4890(m,b+28)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c= *_i32(a,uint32(b)+16)
if c!=0{goto d
}
t= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(l1))=t
f=6
e: *_i32(a,uint32(l1)+8)=f
goto c
d:q= *_i32(a,uint32(c)+16)
r=0
*_u8(a,uint32(c+q)+20)=uint8(r)
d= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1))=d
s=int32(*_u8(a,uint32(d)+4))
if s&64!=0{goto f
}
e=262
g:f=e
goto e
f:e=6
goto g
}
func Fn4888(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,c,h,i,j,k,l,n,o,p,q,r int32
var s int32
_,_=j,n
d=m.G0
b=d-32
m.G0=b
*_i32(a,uint32(b)+24)=0
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+4)=b+24
f=Fn11538(m,e,8391131,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f== -1{goto b
}
c= *_i32(a,uint32(b)+28)
if c==0{goto c
}
h= *_i32(a,uint32(b)+24)
if h==0{goto d
}
l= *_i32(a,uint32(c)+16)
n=Fn4886(m,b+8,c+20,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+24)
q=Fn4936(m,l1,p,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto e
}
f:Fn13803(m,b+8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+32
return
a:return
c: *_i32(a,uint32(l1)+8)=1
goto b
d:i= *_i32(a,uint32(c)+16)
j=Fn4886(m,l1,c+20,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=1
goto f
}
func Fn4900(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,g,e int64
var n,h,c,i,j,b,o,k,p,f,d int32
l= *_i64(a,uint32(l0)+16)
if l==0{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[52]))
if h!=0{goto b
}
j=0
c:b=Fn11454(m,16400)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
k=0
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=0
p= *_i32(a,uint32(l0)+uint32(_consts[53]))
if p==k{goto e
}
*_i32(a,uint32(j)+8)=b
f: *_i32(a,uint32(l0)+uint32(_consts[52]))=b
f=b
e=0
g: *_i64(a,uint32(f))=e+1
d=f+base.I32_wrap_i64(e)<<4+16
h: *_i32(a,uint32(l2))=d
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=base.I64_extend_i32_u(l1)
return 0
a:n= *_i32(a,uint32(l0))
d=n
goto h
b:c=h
i:g= *_i64(a,uint32(c))
if g!=1024{f=c
e=g
goto g
}
i= *_i32(a,uint32(c)+8)
if i!=0{c=i
goto i
}
j=c
goto c
d:return 0
e: *_i32(a,uint32(l0)+uint32(_consts[53]))=b
goto f
}
func Fn4902(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,g,e int64
var n,h,c,i,j,b,o,k,p,f,d int32
l= *_i64(a,uint32(l0)+16)
if l==0{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[52]))
if h!=0{goto b
}
j=0
c:b=Fn11454(m,16400)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
k=0
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=0
p= *_i32(a,uint32(l0)+uint32(_consts[53]))
if p==k{goto e
}
*_i32(a,uint32(j)+8)=b
f: *_i32(a,uint32(l0)+uint32(_consts[52]))=b
f=b
e=0
g: *_i64(a,uint32(f))=e+1
d=f+base.I32_wrap_i64(e)<<4+16
h: *_i32(a,uint32(l2))=d
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=base.I64_extend_i32_s(l1)
return 0
a:n= *_i32(a,uint32(l0))
d=n
goto h
b:c=h
i:g= *_i64(a,uint32(c))
if g!=1024{f=c
e=g
goto g
}
i= *_i32(a,uint32(c)+8)
if i!=0{c=i
goto i
}
j=c
goto c
d:return 0
e: *_i32(a,uint32(l0)+uint32(_consts[53]))=b
goto f
}
func Fn4903(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var l,g,e int64
var n,h,c,i,j,b,o,k,p,f,d int32
l= *_i64(a,uint32(l0)+16)
if l==0{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[52]))
if h!=0{goto b
}
j=0
c:b=Fn11454(m,16400)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
k=0
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=0
p= *_i32(a,uint32(l0)+uint32(_consts[53]))
if p==k{goto e
}
*_i32(a,uint32(j)+8)=b
f: *_i32(a,uint32(l0)+uint32(_consts[52]))=b
f=b
e=0
g: *_i64(a,uint32(f))=e+1
d=f+base.I32_wrap_i64(e)<<4+16
h: *_i32(a,uint32(l2))=d
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=l1
return 0
a:n= *_i32(a,uint32(l0))
d=n
goto h
b:c=h
i:g= *_i64(a,uint32(c))
if g!=1024{f=c
e=g
goto g
}
i= *_i32(a,uint32(c)+8)
if i!=0{c=i
goto i
}
j=c
goto c
d:return 0
e: *_i32(a,uint32(l0)+uint32(_consts[53]))=b
goto f
}
func Fn4904(m*base.Module,l0 int32,l1 float32,l2 int32)int32{a:=m.M
var l,g,e int64
var n,h,c,i,j,b,o,k,p,f,d int32
l= *_i64(a,uint32(l0)+16)
if l==0{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[52]))
if h!=0{goto b
}
j=0
c:b=Fn11454(m,16400)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
k=0
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=0
p= *_i32(a,uint32(l0)+uint32(_consts[53]))
if p==k{goto e
}
*_i32(a,uint32(j)+8)=b
f: *_i32(a,uint32(l0)+uint32(_consts[52]))=b
f=b
e=0
g: *_i64(a,uint32(f))=e+1
d=f+base.I32_wrap_i64(e)<<4+16
h: *_i32(a,uint32(l2))=d
*_i32(a,uint32(d)+8)=5
*_f64(a,uint32(d))=base.F64_promote_f32(l1)
return 0
a:n= *_i32(a,uint32(l0))
d=n
goto h
b:c=h
i:g= *_i64(a,uint32(c))
if g!=1024{f=c
e=g
goto g
}
i= *_i32(a,uint32(c)+8)
if i!=0{c=i
goto i
}
j=c
goto c
d:return 0
e: *_i32(a,uint32(l0)+uint32(_consts[53]))=b
goto f
}
func Fn4905(m*base.Module,l0 int32,l1 float64,l2 int32)int32{a:=m.M
var l,g,e int64
var n,h,c,i,j,b,o,k,p,f,d int32
l= *_i64(a,uint32(l0)+16)
if l==0{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[52]))
if h!=0{goto b
}
j=0
c:b=Fn11454(m,16400)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
k=0
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=0
p= *_i32(a,uint32(l0)+uint32(_consts[53]))
if p==k{goto e
}
*_i32(a,uint32(j)+8)=b
f: *_i32(a,uint32(l0)+uint32(_consts[52]))=b
f=b
e=0
g: *_i64(a,uint32(f))=e+1
d=f+base.I32_wrap_i64(e)<<4+16
h: *_i32(a,uint32(l2))=d
*_i32(a,uint32(d)+8)=5
*_f64(a,uint32(d))=l1
return 0
a:n= *_i32(a,uint32(l0))
d=n
goto h
b:c=h
i:g= *_i64(a,uint32(c))
if g!=1024{f=c
e=g
goto g
}
i= *_i32(a,uint32(c)+8)
if i!=0{c=i
goto i
}
j=c
goto c
d:return 0
e: *_i32(a,uint32(l0)+uint32(_consts[53]))=b
goto f
}
func Fn5025(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,d,l,n,o,p,e,q,g,h,r,f,i,b,s,t int32
var u,v,c,w,j int32
k=m.G0
d=k-16
m.G0=d
l= *_i32(a,uint32(l0)+28)
if l!=0{goto c
}
o= *(*int32)(unsafe.Add(a,_consts[54]))
p= *_i32(a,uint32(l0)+16)
e=Fn11640(m,o,p,8891539,8,1,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=int32(*_u8(a,uint32(e)+8))
if g==10{goto d
}
f=e
i=g
e:if i&255==6{goto f
}
u=Fn13655(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=u
b: *_i32(a,uint32(l1))=c
w= *_i32(a,uint32(c)+4)
if w&64!=0{goto g
}
j=262
h: *_i32(a,uint32(l1)+8)=j
i:m.G0=d+16
return
c:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{goto i
}
a:return
d:h= *_i32(a,uint32(e))
r=int32(*_u8(a,uint32(h)+16))
f=h+8
i=r
goto e
f:b= *_i32(a,uint32(f))
s=int32(*_u8(a,uint32(b)+4))
if s&64!=0{c=b
goto b
}
t= *_i32(a,uint32(b))
*_i32(a,uint32(b))=t+1
c=b
goto b
g:j=6
goto h
}
func Fn5096(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,c,d,i,j,k,l,n,o,p,q,e,r int32
var s,t int32
var u int64
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
b=h-32
m.G0=b
c= *_i32(a,uint32(l0)+80)
d= *_i32(a,uint32(c))
if d==0{goto d
}
l= *_i32(a,uint32(d)+8)
if uint32(l)<=1{goto e
}
q= *_i32(a,uint32(d))
e=l0+88
Fn13803(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
Fn5127(m,e,q,1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t=int32(*_u8(a,uint32(l0)+96))
if t!=7{goto a
}
u= *_i64(a,uint32(l0)+104)
*_i64(a,uint32(l0)+104)=u+1
a:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
d:i= *_i32(a,uint32(c)+24)
j= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b))=j
Fn13876(m,0,9048228,b)
a=m.M
k=m.ExcPending
if k==0{goto a
}
b:return
e:n= *_i32(a,uint32(c)+24)
o= *_i32(a,uint32(n)+4)
*_i32(a,uint32(b)+16)=o
Fn13876(m,0,9022407,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
goto a
}
func Fn5267(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,c,p,d,e,q,f,g,b,h,i,r,s,j int32
var t,u,v,k int32
var w int64
l=m.G0
n=m.G4
if l-n<65536{goto a
}
o=m.G0
c=o-16
m.G0=c
p=int32(*_u8(a,uint32(l1)+6))
if p&64!=0{goto b
}
f=l1
g=l1+8
c:b=f
d:h=b+4
i= *_i32(a,uint32(h))
if i&4194304!=0{goto e
}
j=i
f:if j&16777216!=0{goto g
}
h:k=b+8
if uint32(k)<uint32(g){b=k
goto d
}
m.G0=c+16
return
a:base.Wasm_trap_unreachable()
for{}
b:d= *_i32(a,uint32(l1))
e=d+4
q= *_i32(a,uint32(d))
f=e
g=e+q<<3
goto c
e:w= *_i64(a,uint32(b))
*_i64(a,uint32(c)+8)=w
Fn5267(m,l0,c+8)
a=m.M
r=m.ExcPending
if r==0{s= *_i32(a,uint32(h))
j=s
goto f
}
i:return
g:t= *_i32(a,uint32(b))
u=m.T0[l0].(func(*base.Module,int32)int32)(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto i
}
*_i32(a,uint32(b))=u
goto h
}
func Fn5483(m*base.Module,l0 int32){a:=m.M
var b,c,h,e,i,j,k,l,d,n,f,o,p,q,r,s int32
var g int64
b= *_i32(a,uint32(l0)+44)
if b!=0{goto d
}
e:return
d:c= *_i32(a,uint32(b)+12)
if c==0{goto c
}
h= *_i32(a,uint32(c))
e=h-1
*_i32(a,uint32(c))=e
if e==0{goto f
}
j= *_i32(a,uint32(c)+4)
if j&-1008!=0{goto c
}
Fn13207(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c:Fn11603(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d= *_i32(a,uint32(b)+16)
if d==0{goto b
}
n= *_i32(a,uint32(d))
f=n-1
*_i32(a,uint32(d))=f
if f==0{goto g
}
p= *_i32(a,uint32(d)+4)
if p&-1008!=0{goto b
}
Fn13207(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b: *_i32(a,uint32(b)+16)=0
g=0
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
r= *_i32(a,uint32(l0)+44)
Fn11415(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
goto e
f:Fn13596(m,c)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return
g:Fn13596(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn5558(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,j,g,k,l,n,h,o,b,c,p,i,q,r,d int32
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(e)+4)
if f==0{goto b
}
j=int32(*_u16(a,uint32(f)+144))
g=j
c:if g<=l1{goto d
}
n= *_i32(a,uint32(e)+4)
h=Fn22922(m,n,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=Fn37997(m,h)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
i=c+20
if b!=0{goto e
}
f:q=0
*_u8(a,uint32(b+i))=uint8(q)
r= *_i32(a,uint32(l0)+28)
d=r+l1*24
*_i64(a,uint32(d)+16)=0
*_i64(a,uint32(d)+8)= -1
*_i32(a,uint32(d))=c
return 1
b:g=0
goto c
d:k= *_i32(a,uint32(l0)+64)
Fn5529(m,k,l0,9121568,245)
a=m.M
l=m.ExcPending
if l==0{return 0
}
a:return 0
e:base.MemoryCopy(m,i,h,b)
goto f
}
func Fn5764(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,d,l,n,e,c,o,p,q,r,s,f,t int32
var u,v,w,g,x,h int32
_=p
i=m.G0
b=i-144
m.G0=b
j= *_i32(a,uint32(l0)+28)
if j!=0{goto c
}
d= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(d)+20)
n= *_i32(a,uint32(l))
e=d-n
c= *_i32(a,uint32(e))
if c==0{goto d
}
r=int32(*_u8(a,uint32(c)+268))
if r&4==0{goto e
}
s= *_i32(a,uint32(c))
f=0
t=Fn11238(m,s+20,f,b,f)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t!=0{goto f
}
x= *_i32(a,uint32(b)+24)
if x&146!=0{goto g
}
h=2
h: *_i32(a,uint32(l1)+8)=h
a:m.G0=b+144
return
c:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto a
}
b:return
d:o= *(*int32)(unsafe.Add(a,_consts[55]))
p=Fn11991(m,o,0,8520894,0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
e: *_i32(a,uint32(l1)+8)=2
goto a
f:v= *_i32(a,uint32(e))
w=int32(*_u16(a,uint32(v)+268))
if w&8!=0{goto i
}
g=2
j: *_i32(a,uint32(l1)+8)=g
goto a
i:g=3
goto j
g:h=3
goto h
}
func Fn5961(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,h,i,c,d,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_,_,_=k,q,y
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
d=Fn13254(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
*_i32(a,uint32(b)+8)=7
*_i32(a,uint32(b))=23707240
k=Fn13301(m,d,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn13254(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=n
p= *_i32(a,uint32(l1))
q=Fn13301(m,p,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(c-4))
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(c-8))
v= *_i32(a,uint32(u)+12)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,s,t)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto b
}
y=Fn11970(m,0,9062412,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto b
}
a:return
}
func Fn6361(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,p,b,f,q,g,r,c,s,t,h,i,u,j,k,l int32
var n,v,d,w,x,y,o int32
e=0
p=m.G0
b=p-16
m.G0=b
f=1
q= *_i32(a,uint32(l0)+28)
if q!=f{goto c
}
c=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==6{goto d
}
h=1
i=Fn11520(m,c,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if i!=0{d=i
goto b
}
j=c
k=9
l=h
n=4
e:Fn11503(m,k,l,0,n,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
o= -1
f:m.G0=b+16
return o
b:w= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+4)=w
*_i32(a,uint32(b))=d+20
x=Fn6514(m,l1,l5,l3,l2,8813435,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l4))=x
o=0
goto f
c:g=1
Fn11502(m,g,g)
a=m.M
r=m.ExcPending
if r==0{j=e
k=f
l=e
n=0
goto e
}
a:return 0
d:t= *_i32(a,uint32(c))
d=t
goto b
}
func Fn6421(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,l,c int32
var n float64
d=m.G0
a=d-80
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+44))=a+60
*(*int32)(unsafe.Add(b,uint32(a)+40))=a- -64
*(*int32)(unsafe.Add(b,uint32(a)+36))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+32))=a+76
f=Fn11538(m,e,8391839,a+32)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c= -1
c:m.G0=a+80
return c
a:return 0
b:h= *(*int32)(unsafe.Add(b,uint32(a)+60))
*(*int32)(unsafe.Add(b,uint32(a+16)))=h
i= *(*int32)(unsafe.Add(b,uint32(a)+76))
*(*int32)(unsafe.Add(b,uint32(a)))=i
j= *(*int32)(unsafe.Add(b,uint32(a)+72))
*(*int32)(unsafe.Add(b,uint32(a)+4))=j
n= *(*float64)(unsafe.Add(b,uint32(a)+64))
*(*float64)(unsafe.Add(b,uint32(a)+8))=n
k=Fn6514(m,l1,l4,l2,9172831,8438394,a)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l3)))=k
c=0
goto c
}
func Fn6454(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var i,b,j,e,k,l,g,n,o,p int32
var f,q,r,c,d,h int64
var s,t float64
i=m.G0
b=i-32
m.G0=b
f= -1
j=int32(*_u8(a,uint32(l1)+8))
switch j-4{case 0:goto d
case 1:goto e
case 2:goto f
default:d=f
}
b: *_i32(a,uint32(b))=l0
Fn10898(m,0,2,9050505,b)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
h=d
g:m.G0=b+32
return h
a:if 0<=c{h=c
goto g
}
d=c
goto b
f:e= *_i32(a,uint32(l1))
k=int32(*_i8(a,uint32(e)+20))
if 57<k{d=f
goto b
}
l= *_i32(a,uint32(e)+16)
g=0
n=Fn13637(m,e+20,l,b+24,b+16,1,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
switch n-4{case 0:goto h
case 1:goto i
default:d=f
goto b
}
e:s= *_f64(a,uint32(l1))
c=base.I64_trunc_sat_f64_s(s)
goto a
d:q= *_i64(a,uint32(l1))
c=q
goto a
h:r= *_i64(a,uint32(b)+24)
c=r
goto a
i:t= *_f64(a,uint32(b)+16)
c=base.I64_trunc_sat_f64_s(t)
goto a
c:return 0
}
func Fn6488(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d,g,e,h,c,i,f,j int32
b= *_i32(a,uint32(l0)+176)
if b!=0{goto d
}
e:if l1==0{goto b
}
if l2<=0{goto b
}
c=Fn11462(m,(l2+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
*_i32(a,uint32(c)+16)=l2
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
if l2!=0{goto f
}
g: *_i32(a,uint32(l0)+176)=c
j=0
*_u8(a,uint32(l2+f))=uint8(j)
b:return
d:d= *_i32(a,uint32(b)+4)
if d&64!=0{goto a
}
g= *_i32(a,uint32(b))
e=g-1
*_i32(a,uint32(b))=e
if e!=0{goto a
}
if d&128!=0{goto h
}
Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a: *_i32(a,uint32(l0)+176)=0
goto e
h:Fn38023(m,b)
a=m.M
goto a
c:return
f:base.MemoryCopy(m,f,l1,l2)
goto g
}
func Fn6547(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,A,b,i,j,B,C,D,d,c,e,k,l,n,E,o int32
var p,q,r,f,s,F,t,G,H,u,I,J,K,L,N int32
var v,w,x,y,g,z,O int64
_=L
h=0
A=m.G0
b=A-1056
m.G0=b
i=b+32
j=1024
base.MemoryFill(m,i,h,j)
v=0
*_i64(a,uint32(b)+24)=v
*_i64(a,uint32(b)+16)=v
B=Fn6487(m,l2,i,j,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 0<=B{goto d
}
e: *_i32(a,uint32(b)+24)=2
u= -1
f:I=int32(*_u16(a,uint32(l2)+148))
if I==0{goto g
}
K= *_i32(a,uint32(l3))
L=Fn13302(m,K,b+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h:m.G0=b+1056
return u
a:return 0
d:D=int32(*_i8(a,uint32(b)+32))
w=0
d=b+32|1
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
default:case 2:goto i
}
o=c-1
p=e
q=l
j:r=p-48
if uint32(r)<=9{goto k
}
g=w
l:if q!=0{goto m
}
z=g
n:G=Fn6546(m,b+16,l2,D,z,l4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if 0<=G{u=h
goto f
}
goto e
c:E=int32(*_i8(a,uint32(c)))
o=c
p=E
q=n
goto j
i:n=0
goto c
k:f=o+1
s=r
x=w
o:y=x*10-base.I64_extend_i32_u(s)
F=int32(*_i8(a,uint32(f)))
t=F-48
if uint32(t)<10{f=f+1
s=t
x=y
goto o
}
g=y
goto l
m:z=0-g
goto n
g:J= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+8)=J
O= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1))=O
goto h
}
func Fn6576(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var f,b,g,h,i,j,k,l,n,o,p,q,r,s,c int32
var d,e int64
_=r
f=m.G0
b=f-32
m.G0=b
g=Fn13257(m,base.I32_wrap_i64(l2))
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=g
if 0<l2{goto c
}
d:c=0
e:m.G0=b+32
return c
a:return 0
c:d=l2
f:i=Fn6499(m,l0,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i<0{c= -1
goto e
}
k=Fn13254(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=k
n= *_i32(a,uint32(b)+12)
Fn6500(m,l0,b+16,n,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if base.B2i32(l3!= -559038242)==0{goto g
}
b:q= *_i32(a,uint32(l1))
r=Fn13301(m,q,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=d-1
if e!=0{d=e
goto f
}
goto d
g:Fn6551(m,b+16,2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn6668(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,d,b,i,j,k,e,l,n,f,o,p,c,g,q int32
h=m.G0
d=16
b=h-d
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto d
}
e=0
e:l=Fn11539(m,i,e,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto f
}
f= *_i32(a,uint32(b)+12)
o=int32(*_u8(a,uint32(f)+8))
if o!=8{goto b
}
p= *_i32(a,uint32(f))
c= *_i32(a,uint32(p-8))
if c==0{goto b
}
g= *_i32(a,uint32(c)+12)
if g!=0{goto g
}
b: *_i32(a,uint32(l1)+8)=2
c:m.G0=b+16
return
d:e=l0+d
goto e
a:return
f: *_i32(a,uint32(l1)+8)=2
goto c
g:Fn6678(m,g,l1,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(c)+12)=0
goto c
}
func Fn6952(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,n,d,e,c,f,g,o,p,b,q,r,s int32
var t,h,i,u int64
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l0))
switch n-36{case 0,7,9:goto e
default:case 6:goto f
}
a:Fn11415(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
s=m.G0
m.G0=s+32
return
d:base.Wasm_trap_unreachable()
for{}
b:Fn11415(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
goto a
f:e= *_i32(a,uint32(l0)+32)
if e==0{goto a
}
t= *_i64(a,uint32(l0)+24)
if t<=0{b=e
goto b
}
c=0
h=0
g:f= *_i32(a,uint32(l0)+32)
g= *_i32(a,uint32(f+c))
if g==0{b=f
goto b
}
Fn6952(m,g,l1)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
i=h+1
u= *_i64(a,uint32(l0)+24)
if i<u{c=c+4
h=i
goto g
}
p= *_i32(a,uint32(l0)+32)
b=p
goto b
e:if l1==0{goto a
}
d= *_i32(a,uint32(l0)+16)
if d!=0{b=d
goto b
}
goto a
c:return
}
func Fn7210(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,d,c,h,b,e,i,j,f,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
_,_=t,v
g=m.G0
d=16
c=g-d
m.G0=c
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-d))
if b==0{goto d
}
l= *_i32(a,uint32(l0)+28)
if l!=0{goto e
}
o=int32(*_u8(a,uint32(b)))
if o!=1{goto c
}
p= *_i32(a,uint32(b)+292)
if p==0{goto c
}
q=int32(*_u8(a,uint32(b)+16))
if q&32==0{goto c
}
r= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c))=r
s= *(*int32)(unsafe.Add(a,_consts[58]))
t=Fn11991(m,s,0,8638912,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
a:m.G0=c+16
return
d:e= *(*int32)(unsafe.Add(a,_consts[57]))
if e!=0{goto f
}
g:f=0
Fn13876(m,f,8521472,f)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
f:i= *_i32(a,uint32(e)+16)
j= *(*int32)(unsafe.Add(a,_consts[58]))
if i==j{goto a
}
goto g
b:return
e:Fn11501(m)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
c:v=Fn11547(m,l1,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
goto a
}
func Fn7279(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,d,e,l,n,f,o,g,b,c,p,h,q int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
k= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(k-16))
if d==0{goto c
}
g= *_i32(a,uint32(d)+20)
b=Fn37997(m,g)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(b+h))=uint8(q)
f:return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
c:e= *(*int32)(unsafe.Add(a,_consts[57]))
if e!=0{goto g
}
h:f=0
Fn13876(m,f,8521472,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
g:l= *_i32(a,uint32(e)+16)
n= *(*int32)(unsafe.Add(a,_consts[58]))
if l==n{goto f
}
goto h
d:base.MemoryCopy(m,h,g,b)
goto e
}
func Fn7292(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,d,e,l,n,f,o,g,b,c,p,h,q int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
k= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(k-16))
if d==0{goto c
}
g= *_i32(a,uint32(d))
b=Fn37997(m,g)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(b+h))=uint8(q)
f:return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
c:e= *(*int32)(unsafe.Add(a,_consts[57]))
if e!=0{goto g
}
h:f=0
Fn13876(m,f,8521472,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
g:l= *_i32(a,uint32(e)+16)
n= *(*int32)(unsafe.Add(a,_consts[58]))
if l==n{goto f
}
goto h
d:base.MemoryCopy(m,h,g,b)
goto e
}
func Fn7634(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,G,q,r,c,s,H,I,t,i,u,v,J,f,w int32
var x,j,b,k,d,y,l,z,A,g,h,B,C,K,L,N int32
var O,D,e,E,P,Q,F,n,R,S,T,U,V,W int32
o= *_i32(a,uint32(l1))
if o==0{goto g
}
q=o
h: *_i64(a,uint32(q))=0
r= *_i32(a,uint32(l0)+44)
if r!=0{goto i
}
j:i=0
k:u= *_i32(a,uint32(l1))
v=0
*_u8(a,uint32(u)+4)=uint8(v)
if i==v{goto a
}
J= *_i32(a,uint32(i)+12)
f= *_i32(a,uint32(J)+40)
w=8879606
x=int32(*_u8(a,uint32(f)))
if x==0{goto l
}
j=f+1
b=w
k=4
d=x
m:y=int32(*_u8(a,uint32(b)))
if d!=y{g=b
h=d
goto b
}
if y==0{g=b
h=d
goto b
}
if k==0{g=b
h=d
goto b
}
l=1
z=b+l
A=int32(*_u8(a,uint32(j)))
if A!=0{j=j+l
b=z
k=k-l
d=A
goto m
}
g=z
h=0
b:B=g
C=h
n:K=int32(*_u8(a,uint32(B)))
if C-K!=0{goto o
}
p:O=1
*_u8(a,uint32(u)+4)=uint8(O)
a:D= *_i32(a,uint32(l0)+44)
if D!=0{goto q
}
r:n=0
s:if n==0{goto t
}
c:S= *_i32(a,uint32(n)+12)
T= *_i32(a,uint32(S)+40)
U=Fn11471(m,T)
a=m.M
V=m.ExcPending
if V!=0{goto d
}
W= *_i32(a,uint32(l1))
*_i32(a,uint32(W))=U
return
g:p=Fn11434(m)
a=m.M
G=m.ExcPending
if G==0{*_i32(a,uint32(l1))=p
q=p
goto h
}
d:return
i:c=r
u:s= *_i32(a,uint32(c)+8)
if s==0{goto e
}
H=Fn37990(m,s,9023392)
a=m.M
if H!=0{goto e
}
I= *_i32(a,uint32(c)+36)
if 0|I==0{i=c
goto k
}
e:t= *_i32(a,uint32(c)+24)
if t!=0{c=t
goto u
}
goto j
l:B=w
C=0
goto n
o:L=int32(*_u8(a,uint32(f)))
if L!=49{goto a
}
N=int32(*_u8(a,uint32(f)+1))
if N!=0{goto a
}
goto p
q:e=D
v:E= *_i32(a,uint32(e)+8)
if E==0{goto f
}
P=Fn37990(m,E,8884994)
a=m.M
if P!=0{goto f
}
Q= *_i32(a,uint32(e)+36)
if 0|Q==0{n=e
goto s
}
f:F= *_i32(a,uint32(e)+24)
if F!=0{e=F
goto v
}
goto r
t:Fn13870(m,1,8882527,0)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
goto c
goto c
}
func Fn7829(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,h,i,j,k,l,d,n,o,e,p,q,r,s,f int32
var c int64
g=m.G0
b=g-32
m.G0=b
c=Fn7817(m,l0,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l2)+56)
if i!=0{goto b
}
if 104857601<=uint64(c){goto c
}
*_i32(a,uint32(l1)+12)=1
k=Fn11434(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+28)=k
d=l2+100
Fn13516(m,d,b+28)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+8)=o
e=base.I32_wrap_i64(c)
p=Fn11462(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+28)=p
Fn13516(m,d,b+28)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+28)
f= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(f)+4)=e
*_i32(a,uint32(f))=s
b:m.G0=b+32
return
a:return
c: *_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=104857600
Fn7818(m,l2,9012003,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn7884(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,r,s,d,t,u,v,w,x,e,y,c int32
var f,z,A,i,B,C,j,D,E,F,k,G,H,I,g,h int32
var J,K,L,N,O,P,Q,l int32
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
d= *_i32(a,uint32(b)+20)
t= *_i32(a,uint32(b)+16)
if d!=t{goto e
}
w= *_i32(a,uint32(b)+28)
x= *_i32(a,uint32(b)+24)
e=0
y=m.G0
c=y-16
*_i32(a,uint32(c)+12)=w
*_i32(a,uint32(c)+8)=x
*_u8(a,uint32(c)+7)=uint8(e)
if d==e{goto b
}
if d!=1{goto f
}
h=e
g:J=int32(*_u8(a,uint32(c)+7))
K= *_i32(a,uint32(c)+8)
L=int32(*_u8(a,uint32(K+h)))
N= *_i32(a,uint32(c)+12)
O=int32(*_u8(a,uint32(N+h)))
P=J|(L^O)
*_u8(a,uint32(c)+7)=uint8(P)
b:Q=int32(*_u8(a,uint32(c)+7))
l=1
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(int32(uint32(Q-l)>>31)-l)
c:m.G0=b+32
return
a:return
d:r= *(*int32)(unsafe.Add(a,_consts[57]))
Fn7880(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
e:u= *(*int32)(unsafe.Add(a,_consts[59]))
Fn11514(m,u,1,8825874,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
f:f=e
h:z=int32(*_u8(a,uint32(c)+7))
A= *_i32(a,uint32(c)+8)
i=A+f
B=int32(*_u8(a,uint32(i)))
C= *_i32(a,uint32(c)+12)
j=C+f
D=int32(*_u8(a,uint32(j)))
E=z|(B^D)
*_u8(a,uint32(c)+7)=uint8(E)
F=int32(*_u8(a,uint32(c)+7))
k=1
G=int32(*_u8(a,uint32(i+k)))
H=int32(*_u8(a,uint32(j+k)))
I=F|(G^H)
*_u8(a,uint32(c)+7)=uint8(I)
g=f+2
if d&-2!=g{f=g
goto h
}
if d&1==0{goto b
}
h=g
goto g
}
func Fn8030(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,b,g,r,d,s,h,i,j,t,c,k,u,v int32
var w,x,y,l,n,e,f int32
_=x
o= *_i32(a,uint32(l0)+28)
if o!=0{goto d
}
q=m.G0
b=q-16
m.G0=b
g= *(*int32)(unsafe.Add(a,_consts[60]))
if g==0{goto e
}
r= *_i32(a,uint32(g)+24)
d=Fn13257(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=775
i= *(*int32)(unsafe.Add(a,_consts[60]))
j= *_i32(a,uint32(i)+20)
if j==0{e=d
f=h
goto b
}
t= *_i32(a,uint32(i)+16)
c=t
k=j<<5
f:u=int32(*_u8(a,uint32(c+8)))
if u!=0{goto g
}
c:l=32
n=k-l
if n!=0{c=c+l
k=n
goto f
}
e=d
f=h
b: *_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1))=e
m.G0=b+16
return
d:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{return
}
a:return
e:e=23707240
f=7
goto b
g:v= *_i32(a,uint32(c))
Fn11609(m,v,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn13301(m,d,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto c
goto c
}
func Fn8215(m*base.Module,l0 int32)int32{a:=m.M
var b,i,h,c,j,k,l,d,n,o,e,p,q,r,f,s int32
var g int32
b= *_i32(a,uint32(l0)+96)
i= *_i32(a,uint32(b)+24)
h=i&240
if h!=0{goto c
}
e=l0+80
p=int32(*_u8(a,uint32(l0)+88))
if p!=0{g=e
goto a
}
q=Fn8125(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q== -1{goto d
}
f=0
Fn8128(m,f,b,f,f,e)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
return e
a:return g
e:g=l0+48
goto a
c:if h!=32{goto e
}
c=l0+80
j=int32(*_u8(a,uint32(l0)+88))
if j!=0{g=c
goto a
}
k=Fn8125(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto f
}
d= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c))=d
n=int32(*_u8(a,uint32(d)+4))
if n&64!=0{goto g
}
o= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+1
*_i32(a,uint32(l0)+88)=262
return c
b:return 0
f:return 0
g: *_i32(a,uint32(l0)+88)=6
return c
d:return 0
}
func Fn8299(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,l,b,n,g,h,i,d,j,o,p,q,r,s,t,u int32
var v,w,x,c int32
var y,z,e,k int64
_=q
f=0
l=m.G0
b=l-16
m.G0=b
n= *(*int32)(unsafe.Add(a,_consts[57]))
if n!=0{c=f
goto a
}
g=16
h=l1+g
i=l0+g
if l2==0{goto c
}
d= *_i32(a,uint32(l2))
j=d-8
o= *_i32(a,uint32(j))
if o==0{goto c
}
p= *_i32(a,uint32(d)+16)
q=Fn13433(m,d,p,j,8914091,7,b,2,i,h)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s= *(*int32)(unsafe.Add(a,_consts[57]))
if s!=0{c=f
goto a
}
t=int32(*_u8(a,uint32(b)+8))
if t==4{goto d
}
z=Fn13641(m,b,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
e=z
e:k=0
Fn13803(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
c=base.B2i32(k<e)-base.B2i32(e<k)
a:m.G0=b+16
return c
c:w=Fn13685(m,i,h)
a=m.M
x=m.ExcPending
if x==0{c=w
goto a
}
b:return 0
d:y= *_i64(a,uint32(b))
e=y
goto e
}
func Fn8374(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,c,o,f,p,g,q,d,h,i,j,r,e,k,s int32
var b,t int32
var u int64
l= *_i32(a,uint32(l0)+28)
if l!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(c-56))
if o== -1{goto c
}
g=c-120
q=int32(*_u8(a,uint32(g)))
if q!=0{goto d
}
*_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{return
}
e:return
c:f=0
Fn13876(m,f,9057933,f)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
return
d:d=c-128
h= *_i32(a,uint32(g))
if h&65280==0{b=d
goto a
}
if h&255==10{goto f
}
e=d
g:k= *_i32(a,uint32(e))
s= *_i32(a,uint32(k))
*_i32(a,uint32(k))=s+1
b=e
a:u= *_i64(a,uint32(b))
t= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=t
*_i64(a,uint32(l1))=u
return
f:i= *_i32(a,uint32(d))
j=i+8
r=int32(*_u8(a,uint32(i)+17))
if r==0{b=j
goto a
}
e=j
goto g
}
func Fn8378(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,c,o,f,p,g,q,d,h,i,j,r,e,k,s int32
var b,t int32
var u int64
l= *_i32(a,uint32(l0)+28)
if l!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(c-56))
if o== -1{goto c
}
g=c-72
q=int32(*_u8(a,uint32(g)))
if q!=0{goto d
}
*_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{return
}
e:return
c:f=0
Fn13876(m,f,9057933,f)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
return
d:d=c-80
h= *_i32(a,uint32(g))
if h&65280==0{b=d
goto a
}
if h&255==10{goto f
}
e=d
g:k= *_i32(a,uint32(e))
s= *_i32(a,uint32(k))
*_i32(a,uint32(k))=s+1
b=e
a:u= *_i64(a,uint32(b))
t= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=t
*_i64(a,uint32(l1))=u
return
f:i= *_i32(a,uint32(d))
j=i+8
r=int32(*_u8(a,uint32(i)+17))
if r==0{b=j
goto a
}
e=j
goto g
}
func Fn8379(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,c,o,f,p,g,q,d,h,i,j,r,e,k,s int32
var b,t int32
var u int64
l= *_i32(a,uint32(l0)+28)
if l!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(c-56))
if o== -1{goto c
}
g=c-88
q=int32(*_u8(a,uint32(g)))
if q!=0{goto d
}
*_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{return
}
e:return
c:f=0
Fn13876(m,f,9057933,f)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
return
d:d=c-96
h= *_i32(a,uint32(g))
if h&65280==0{b=d
goto a
}
if h&255==10{goto f
}
e=d
g:k= *_i32(a,uint32(e))
s= *_i32(a,uint32(k))
*_i32(a,uint32(k))=s+1
b=e
a:u= *_i64(a,uint32(b))
t= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=t
*_i64(a,uint32(l1))=u
return
f:i= *_i32(a,uint32(d))
j=i+8
r=int32(*_u8(a,uint32(i)+17))
if r==0{b=j
goto a
}
e=j
goto g
}
func Fn8437(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,l,c,e,n,o,p,q,r,s,f,t int32
var d,u,v,g,w,x,y int32
_,_=r,u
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
c= *_i32(a,uint32(l0)+16)
e=c-56
n= *_i32(a,uint32(e))
if n!= -1{goto e
}
*_i32(a,uint32(e))=7
f=c-48
t= *(*int32)(unsafe.Add(a,_consts[62]))
d=0
u=Fn11548(m,f,t,d,d,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[62]))
w= *_i32(a,uint32(g)+296)
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,g,f,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c-32))=x
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
e:o= *(*int32)(unsafe.Add(a,_consts[61]))
p= *_i32(a,uint32(o)+4)
*_i32(a,uint32(b))=p
q= *(*int32)(unsafe.Add(a,_consts[55]))
r=Fn11991(m,q,0,8991349,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn8449(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,b,k,l,c,n,e,o,p,f,q,r,s,t int32
var u,v,w,g,x,y,z,A,d int32
_,_=t,z
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+64)
l= *_i32(a,uint32(k)+8)
c=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=2
o= *(*int32)(unsafe.Add(a,_consts[57]))
if o!=0{d=e
goto b
}
if c==0{d=e
goto b
}
p= *_i32(a,uint32(l0)+64)
f= *_i32(a,uint32(p)+12)
if f!=0{goto d
}
w=int32(*_u8(a,uint32(c)+9))
if w!=0{goto e
}
f:y= *_i32(a,uint32(l1))
z=Fn13301(m,y,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g:d=0
b:m.G0=b+16
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:m.T0[f].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[57]))
if r!=0{d=e
goto b
}
s= *_i32(a,uint32(l1))
t=Fn11573(m,s,b,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn13803(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto g
e:g= *_i32(a,uint32(c))
x= *_i32(a,uint32(g))
*_i32(a,uint32(g))=x+1
goto f
}
func Fn8462(m*base.Module,l0 int32){a:=m.M
var f,b,g,c,h,d,n,i,o,p,q,r,s,t,u,e int32
var j,k,v,l,w,x,y int32
f= *_i32(a,uint32(l0)+48)
b=f-88
g= *_i32(a,uint32(b))
if g!=0{goto b
}
c:Fn13803(m,l0+48)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
b:c=f-84
h= *_i32(a,uint32(c))
if 0<h{goto d
}
l=g
e:w=Fn11463(m,l,40)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c))=0
*_i32(a,uint32(b))=w
goto c
d:d=h
f:n= *_i32(a,uint32(b))
i=n+d*40
o=int32(*_u8(a,uint32(i)+16))
if o!=0{goto g
}
e=d
h:j=1
k=e-j
*_i32(a,uint32(c))=k
if j<e{d=k
goto f
}
v= *_i32(a,uint32(b))
l=v
goto e
g:p= *_i32(a,uint32(i))
Fn13460(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b))
s= *_i32(a,uint32(c))
Fn13803(m,r+s*40+8)
a=m.M
t=m.ExcPending
if t==0{u= *_i32(a,uint32(c))
e=u
goto h
}
a:return
}
func Fn8632(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,g,h,i,j,k,l int32
var n,o,p,q,c,d int64
_=h
e=m.G0
b=e-48
m.G0=b
n= *_i64(a,uint32(l1))
f= *_i32(a,uint32(l1)+8)
o= *_i64(a,uint32(l0))
g= *_i32(a,uint32(l0)+8)
*(*int32)(unsafe.Add(a,_consts[63]))=2
*(*int32)(unsafe.Add(a,_consts[64]))=b
*(*int32)(unsafe.Add(a,_consts[65]))=b+16
*_i32(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=o
*_i32(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=n
h=Fn12021(m,28000792,28000840)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=int32(*_u8(a,uint32(b)+8))
if j==4{goto b
}
q=Fn13641(m,b,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn13803(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=q
c:m.G0=b+48
d=0
return base.B2i32(d<c)-base.B2i32(c<d)
a:return 0
b:p= *_i64(a,uint32(b))
c=p
goto c
}
func Fn8733(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,D,n,E,o,f,F,G,p,q,H,r,s,t,u,I int32
var b,v,g,J,w,h,x,c,d,y,K,L,z,i,A,j int32
var e,B,N,O,P,Q,R,S,T int32
var C,U,V,k,W int64
_,_=S,U
l=1
D= *_i32(a,uint32(l0)+28)
if D!=l{goto g
}
f=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==6{goto h
}
p=1
q=Fn11520(m,f,p)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if q!=0{b=q
goto d
}
r=f
s=9
t=p
u=4
i:Fn11503(m,s,t,0,u,r)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
return
d:v= *(*int32)(unsafe.Add(a,_consts[66]))
C= *_i64(a,uint32(b)+8)
if C==0{goto j
}
k=C
k:g= *_i32(a,uint32(v)+16)
J= *_i32(a,uint32(v)+12)
w= *_i32(a,uint32(g+(J|base.I32_wrap_i64(k))<<2))
if w== -1{goto l
}
h=w+g
x= *_i32(a,uint32(h)+24)
if x==b{j=h
goto e
}
c=h
d=x
m:W= *_i64(a,uint32(c)+16)
if W!=k{goto c
}
if d==0{goto c
}
y= *_i32(a,uint32(d)+16)
K= *_i32(a,uint32(b)+16)
if y!=K{goto c
}
L=Fn37983(m,d+20,b+20,y)
a=m.M
if L==0{j=c
goto e
}
c:z= *_i32(a,uint32(c)+12)
if z== -1{goto n
}
i=z+g
A= *_i32(a,uint32(i)+24)
if A!=b{c=i
d=A
goto m
}
j=i
e:e=j
f:if e==0{goto a
}
B= *_i32(a,uint32(e))
N=int32(*_u8(a,uint32(B)+36))
if N&1==0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[67]))
if O!=0{goto o
}
a:return
g:n=1
Fn11502(m,n,n)
a=m.M
E=m.ExcPending
if E==0{o=0
r=o
s=l
t=0
u=o
goto i
}
b:return
h:G= *_i32(a,uint32(f))
b=G
goto d
j:U=Fn13772(m,b)
a=m.M
V= *_i64(a,uint32(b)+8)
k=V
goto k
l:e=0
goto f
n:e=0
goto f
o:P=Fn13403(m,B,16)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[67]))
S=Fn13309(m,R,b)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
goto a
goto a
}
func Fn8756(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,c,d,e,j,k,l,n,o int32
var p,q,r float64
f=m.G0
b=f-32
m.G0=b
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
i=m.G0
c=i-32
m.G0=c
d=m.Gophper.Load_average(m,c)
a=m.M
if d<0{goto d
}
base.MemoryCopy(m,b,c,int32(24))
e=3
e:m.G0=c+32
if e== -1{goto f
}
j=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=j
p= *_f64(a,uint32(b))
Fn11561(m,l1,0,p)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
q= *_f64(a,uint32(b)+8)
Fn11561(m,l1,1,q)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
r= *_f64(a,uint32(b)+16)
Fn11561(m,l1,2,r)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=b+32
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
d: *(*int32)(unsafe.Add(a,_consts[68]))=0-d
e= -1
goto e
f: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn8838(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,p,d,q,e,f,r,s,b,t,u,v,w,g,h,i int32
var j,k,l,n,x,o,y,z,A int32
c=1
p= *_i32(a,uint32(l0)+28)
if p!=c{goto c
}
f=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==9{goto d
}
e:g= *(*int32)(unsafe.Add(a,_consts[57]))
if g!=0{goto f
}
h=9
g:if g!=0{goto h
}
i=14
i:j=i
k=h
l=f
n=1
j:Fn11503(m,k,n,0,j,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
b:o= *_i32(a,uint32(b)+20)
Fn11185(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn8837(m,o,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn11188(m,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
c:d=1
Fn11502(m,d,d)
a=m.M
q=m.ExcPending
if q==0{e=0
j=e
k=c
l=0
n=e
goto j
}
a:return
d:s= *(*int32)(unsafe.Add(a,_consts[69]))
b= *_i32(a,uint32(f))
t= *_i32(a,uint32(b)+16)
if s==t{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[70]))
v= *_i32(a,uint32(b)+16)
if u==v{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:h=1
goto g
h:i=0
goto i
}
func Fn9096(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,D,r,E,i,F,s,G,j,H,t,I,u,v,w,x int32
var y,z,J,k,A,B,g,e,h int32
var K,l,c,L,n,d,N,O,P,f,Q,o,b float64
var C,p int64
q=0
D= *_i32(a,uint32(l0)+28)
if D!=2{goto e
}
i=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==5{goto f
}
s=1
l=Fn11529(m,i,s)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if base.F64_ne(l,l)!=0{u=i
v=s
goto g
}
c=l
h:j=l0- -64
H=int32(*_u8(a,uint32(l0)+72))
if H==5{goto i
}
t=2
n=Fn11529(m,j,t)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if base.F64_eq(n,n)!=0{d=n
goto d
}
u=j
v=t
g:w=20
x=u
y=v
z=9
j:Fn11503(m,z,y,0,w,x)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
return
d: *_i32(a,uint32(l1)+8)=5
if base.F64_eq(d,d)&base.F64_eq(c,c)==0{goto k
}
C=base.I64_reinterpret_f64(d)
k=base.I32_wrap_i64(int64(uint64(C)>>32))
A=base.I32_wrap_i64(C)
if k-1072693248|A==0{goto l
}
B=int32(uint32(k)>>30)&2
p=base.I64_reinterpret_f64(c)
g=B|base.I32_wrap_i64(int64(uint64(p)>>63))
e=base.I32_wrap_i64(int64(uint64(p)>>32))&2147483647
if e|base.I32_wrap_i64(p)==0{goto m
}
h=k&2147483647
if h|A==0{goto n
}
if h!=2146435072{goto o
}
if e!=2146435072{goto p
}
O= *_f64(a,uint32(g<<3)+uint32(_consts[71]))
b=O
a: *_f64(a,uint32(l1))=b
return
e:r=2
Fn11502(m,r,r)
a=m.M
E=m.ExcPending
if E==0{w=0
x=q
y=q
z=1
goto j
}
b:return
f:K= *_f64(a,uint32(i))
c=K
goto h
i:L= *_f64(a,uint32(j))
d=L
goto d
k:b=base.F64_add(c,d)
goto a
l:N=Fn37860(m,c)
a=m.M
b=N
goto a
c:b=o
goto a
p:Q= *_f64(a,uint32(g<<3)+uint32(_consts[72]))
o=Q
goto c
o:if base.B2i32(e!=2146435072)&base.B2i32(uint32(e)<=uint32(h+67108864))==0{goto q
}
if B!=0{goto r
}
s:P=Fn37860(m,base.F64_abs(base.F64_div(c,d)))
a=m.M
f=P
t:switch g-1{case 0:goto u
case 1:goto v
case 2:goto w
default:o=f
goto c
}
x:b=float64(-3.141592653589793)
goto a
y:b=float64(3.141592653589793)
goto a
m:switch g-2{case 0:goto y
case 1:goto x
default:o=c
goto c
}
n:b=base.F64_copysign(float64(1.5707963267948966),c)
goto a
q:b=base.F64_copysign(float64(1.5707963267948966),c)
goto a
r:if uint32(e+67108864)<uint32(h){f=float64(0)
goto t
}
goto s
w:b=base.F64_add(base.F64_add(f,float64(-1.2246467991473532e-16)),float64(-3.141592653589793))
goto a
v:b=base.F64_sub(float64(3.141592653589793),base.F64_add(f,float64(-1.2246467991473532e-16)))
goto a
u:b=base.F64_neg(f)
goto a
}
func Fn9128(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,am,D,an,k,ao,E,ap,l,aq,F,ar,G,H,I,J int32
var K,L,as,N,n,O,P,Q,R,o,g,S,T,U,p,h int32
var V,W,q,X,Y,i int32
var at,r,b,au,s,d,Z,aa,e float64
var f,t,c,ab,ac,ad,ae,u,af,ag,ah,v,w,x,ai,aj int64
var y,z,j,A,ak,B,al int64
C=0
am= *_i32(a,uint32(l0)+28)
if am!=2{goto g
}
k=l0+48
ao=int32(*_u8(a,uint32(l0)+56))
if ao==5{goto h
}
E=1
r=Fn11529(m,k,E)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
if base.F64_ne(r,r)!=0{G=k
H=E
goto i
}
b=r
j:l=l0- -64
aq=int32(*_u8(a,uint32(l0)+72))
if aq==5{goto k
}
F=2
s=Fn11529(m,l,F)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if base.F64_eq(s,s)!=0{d=s
goto c
}
G=l
H=F
i:I=20
J=G
K=H
L=9
l:Fn11503(m,L,K,0,I,J)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
return
c: *_i32(a,uint32(l1)+8)=5
f=base.I64_reinterpret_f64(d)
t=f<<1
if t==0{goto d
}
if base.F64_ne(d,d)!=0{goto d
}
c=base.I64_reinterpret_f64(b)
N=2047
n=base.I32_wrap_i64(int64(uint64(c)>>52))&N
if n!=N{goto m
}
d:Z=base.F64_mul(b,d)
e=base.F64_div(Z,Z)
a: *_f64(a,uint32(l1))=e
return
g:D=2
Fn11502(m,D,D)
a=m.M
an=m.ExcPending
if an==0{I=0
J=C
K=C
L=1
goto l
}
b:return
h:at= *_f64(a,uint32(k))
b=at
goto j
k:au= *_f64(a,uint32(l))
d=au
goto c
m:ab=c<<1
if uint64(ab)<=uint64(t){goto n
}
O=base.I32_wrap_i64(int64(uint64(f)>>52))&2047
if n==0{goto o
}
g=n
u=c&4503599627370495|4503599627370496
p:if O==0{goto q
}
h=O
v=f&4503599627370495|4503599627370496
r:if h<g{goto s
}
y=u
q=g
t:z=y-v
if z<0{j=y
goto e
}
if z!=0{j=z
goto e
}
e=base.F64_mul(b,float64(0))
goto a
n:if t==ab{goto u
}
aa=b
v:e=aa
goto a
u:aa=base.F64_mul(b,float64(0))
goto v
o:P=0
ac=c<<12
if 0<=ac{goto w
}
o=P
x:g=o
u=c<<(uint(base.I64_extend_i32_u(1-o))%64)
goto p
w:ad=ac
Q=P
y:R=Q-1
ae=ad<<1
if 0<=ae{ad=ae
Q=R
goto y
}
o=R
goto x
q:S=0
af=f<<12
if 0<=af{goto z
}
p=S
A:h=p
v=f<<(uint(base.I64_extend_i32_u(1-p))%64)
goto r
z:ag=af
T=S
B:U=T-1
ah=ag<<1
if 0<=ah{ag=ah
T=U
goto B
}
p=U
goto A
s:w=u
V=g
C:x=w-v
if x<0{ai=w
goto f
}
if x!=0{ai=x
goto f
}
e=base.F64_mul(b,float64(0))
goto a
D:y=aj
q=h
goto t
f:aj=ai<<1
W=V-1
if h<W{w=aj
V=W
goto C
}
goto D
e:if uint64(j)<=4503599627370495{goto E
}
B=j
i=q
F:if 0<i{goto G
}
al=int64(uint64(B)>>(uint(base.I64_extend_i32_u(1-i))%64))
H:e=base.F64_reinterpret_i64(al|c&int64(-9223372036854775807-1))
goto a
E:A=j
X=q
I:Y=X-1
ak=A<<1
if uint64(A)<2251799813685248{A=ak
X=Y
goto I
}
B=ak
i=Y
goto F
G:al=B-4503599627370496|base.I64_extend_i32_u(i)<<52
goto H
}
func Fn9129(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,s,g,t,b,u,h,v,c,w,i,x,j,k,l,n int32
var o,p,y int32
var z,d,q,A,e,r float64
f=0
s= *_i32(a,uint32(l0)+28)
if s!=2{goto c
}
b=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==5{goto d
}
h=1
d=Fn11529(m,b,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if base.F64_ne(d,d)!=0{j=b
k=h
goto e
}
q=d
f:c=l0- -64
w=int32(*_u8(a,uint32(l0)+72))
if w==5{goto g
}
i=2
e=Fn11529(m,c,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if base.F64_eq(e,e)!=0{r=e
goto b
}
j=c
k=i
e:l=20
n=j
o=k
p=9
h:Fn11503(m,p,o,0,l,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
b: *_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=base.F64_div(q,r)
return
c:g=2
Fn11502(m,g,g)
a=m.M
t=m.ExcPending
if t==0{l=0
n=f
o=f
p=1
goto h
}
a:return
d:z= *_f64(a,uint32(b))
q=z
goto f
g:A= *_f64(a,uint32(c))
r=A
goto b
}
func Fn9130(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,s,g,t,b,u,h,v,c,w,i,x,j,k,l,n int32
var o,p,y int32
var z,d,q,A,e,r,B float64
f=0
s= *_i32(a,uint32(l0)+28)
if s!=2{goto c
}
b=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==5{goto d
}
h=1
d=Fn11529(m,b,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if base.F64_ne(d,d)!=0{j=b
k=h
goto e
}
q=d
f:c=l0- -64
w=int32(*_u8(a,uint32(l0)+72))
if w==5{goto g
}
i=2
e=Fn11529(m,c,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if base.F64_eq(e,e)!=0{r=e
goto b
}
j=c
k=i
e:l=20
n=j
o=k
p=9
h:Fn11503(m,p,o,0,l,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
b: *_i32(a,uint32(l1)+8)=5
B=Fn37887(m,q,r)
a=m.M
*_f64(a,uint32(l1))=B
return
c:g=2
Fn11502(m,g,g)
a=m.M
t=m.ExcPending
if t==0{l=0
n=f
o=f
p=1
goto h
}
a:return
d:z= *_f64(a,uint32(b))
q=z
goto f
g:A= *_f64(a,uint32(c))
r=A
goto b
}
func Fn9151(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,i,j,k int32
var l,c,n,e,o,p,f,d int64
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
b=Fn11079(m)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
l= *(*int64)(unsafe.Add(a,_consts[73]))
if l!= -1{goto e
}
a:if b==0{goto f
}
n=int64(*_u32(a,uint32(b)+28))
*(*int64)(unsafe.Add(a,_consts[73]))=n
e=int64(*_u32(a,uint32(b)+32))
*(*int64)(unsafe.Add(a,_consts[74]))=e
o= *_i64(a,uint32(b)+8)
*(*int64)(unsafe.Add(a,_consts[75]))=o
p= *_i64(a,uint32(b)+88)
*(*int64)(unsafe.Add(a,_consts[76]))=p
d=e
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
d:return
f:j=Fn14085(m)
a=m.M
*(*int64)(unsafe.Add(a,_consts[73]))=base.I64_extend_i32_u(j)
k=Fn14086(m)
a=m.M
f=base.I64_extend_i32_u(k)
*(*int64)(unsafe.Add(a,_consts[74]))=f
d=f
goto b
g:if 0<=c{d=c
goto b
}
*_i32(a,uint32(l1)+8)=2
return
e:c= *(*int64)(unsafe.Add(a,_consts[74]))
if c!= -1{goto g
}
goto a
goto a
}
func Fn9213(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,o,e,p,f,g,h,q,i,j,k,l,r,b,s,t int32
var c,u,n,v int32
d=1
o= *_i32(a,uint32(l0)+28)
if o!=d{goto b
}
g=l0+48
h=9
q=int32(*_u8(a,uint32(l0)+56))
if q==h{goto c
}
i=1
j=h
k=g
l=14
d:Fn11503(m,j,i,0,l,k)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
c:b=Fn9214(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{goto e
}
c= *_i32(a,uint32(b)+8)
u= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=u
*_i32(a,uint32(l1))=c
if n&65280!=0{goto f
}
g:return
b:e=1
Fn11502(m,e,e)
a=m.M
p=m.ExcPending
if p==0{f=0
i=f
j=d
k=0
l=f
goto d
}
a:return
e:Fn11510(m,1,8448226,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
f:v= *_i32(a,uint32(c))
*_i32(a,uint32(c))=v+1
goto g
}
func Fn9412(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,f,c,i,j,d,e,k,l,q,n,g,o,p,h,r int32
if l2!=0{goto b
}
h=l0
c:r=0
*(*uint8)(unsafe.Add(b,uint32(h)))=uint8(r)
return h-l0
b:a=l1
f=l2
c=l0
d:i=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
j=f-1
if uint32(j)<2{goto a
}
if i!=37{goto a
}
d=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if base.B2i32(uint32(d-48)<10)|base.B2i32(uint32(d|32-97)<6)==0{goto a
}
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if base.B2i32(uint32(e-48)<10)|base.B2i32(uint32(e|32-97)<6)==0{goto a
}
k=6
l=9
q=int32(uint32(e)>>(uint(k)%32))*l+(e&15|(int32(uint32(d)>>(uint(k)%32))*l+d)<<4)
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(q)
n=a+2
g=f-3
e:o=1
p=c+o
if g!=0{a=n+o
f=g
c=p
goto d
}
h=p
goto c
a: *(*uint8)(unsafe.Add(b,uint32(c)))=uint8(i)
n=a
g=j
goto e
}
func Fn9440(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,b,o,p,d,q,e,f,g,c,h,i int32
var j,k,l int64
n= *_i32(a,uint32(l3))
b= *_i32(a,uint32(n))
if b==0{goto c
}
j= *_i64(a,uint32(b))
d=Fn9441(m,l0,l1,l2,l3)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
if d==0{goto e
}
f:return d
c:o=Fn9441(m,l0,l1,l2,l3)
a=m.M
p=m.ExcPending
if p==0{return o
}
d:return 0
e:k= *_i64(a,uint32(b))
if k<=j{goto a
}
e=base.I32_wrap_i64(j)
f=(base.I32_wrap_i64(k)-e)<<2
if f==0{goto a
}
base.MemoryFill(m,b+e<<2+12,int32(0),f)
a:g= *_i32(a,uint32(b)+8)
if g==0{goto g
}
c=g
h:l= *_i64(a,uint32(c))
if l<=0{goto b
}
h=base.I32_wrap_i64(l)<<2
if h==0{goto b
}
base.MemoryFill(m,c+12,int32(0),h)
b:i= *_i32(a,uint32(c)+8)
if i!=0{c=i
goto h
}
goto f
g:return 0
}
func Fn9571(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,g,w,x,c,h,y,z,i,j,A,B,b,C,D,E int32
var k,F,l,n,o,G,p,H,I,q,J,d,K,r,e,L int32
var s,N,O,t,u,P,v,Q,R,S int32
_=R
if l1==0{goto g
}
f= *_i32(a,uint32(l1)+16)
if f==4{goto h
}
c=f
i:if c==3{goto j
}
i=c
k:if i!=2{goto e
}
j=2
A=Fn13678(m,l1+20,j,8746113,j)
a=m.M
if A!=0{goto e
}
b=1
b:if l5!=16{goto l
}
D=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
E= *(*int32)(unsafe.Add(a,_consts[78]))
if E!=0{goto m
}
k=0
n:F= *(*int32)(unsafe.Add(a,_consts[79]))
if F!=0{goto o
}
l=0
p:n=D|k|l
if int32(uint32(n&4)>>2)&b!=0{goto q
}
if n&8!=0{goto r
}
I=Fn13417(m,l1)
a=m.M
*_u8(a,uint32(l2+l3))=uint8(I)
if b==0{goto c
}
q=14
J= *(*int32)(unsafe.Add(a,_consts[78]))
if J==0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[80]))
if d==0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[81]))
if d<=0{goto a
}
r=d
e=K
s:L= *_i32(a,uint32(e))
s= *_i32(a,uint32(L))
N= *_i32(a,uint32(s)+16)
if N!=q{goto f
}
O=Fn37983(m,s+20,8663296,q)
a=m.M
if O!=0{goto f
}
u=1
t:if u!=0{goto c
}
P=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if P&1==0{goto c
}
v=Fn10974(m,8663296,14,7388,0,112)
a=m.M
Q=m.ExcPending
if Q!=0{goto d
}
if v==0{goto c
}
R=Fn10975(m,v)
a=m.M
S=m.ExcPending
if S!=0{goto d
}
c:return 0
g:b=0
goto b
h:g=4
w=Fn13678(m,l1+20,g,8879606,g)
a=m.M
if w!=0{x= *_i32(a,uint32(l1)+16)
c=x
goto i
}
b=1
goto b
e:B=Fn37968(m,l1+20)
a=m.M
b=base.B2i32(B!=0)
goto b
j:h=3
y=Fn13678(m,l1+20,h,8578816,h)
a=m.M
if y!=0{z= *_i32(a,uint32(l1)+16)
i=z
goto k
}
b=1
goto b
l:C=Fn13417(m,l1)
a=m.M
*_u8(a,uint32(l2+l3))=uint8(C)
return 0
m:k=16
goto n
o:l=32
goto p
q:o=0
Fn10898(m,o,2,8452113,o)
a=m.M
G=m.ExcPending
if G==0{return-1
}
d:return 0
r:p=0
Fn10898(m,p,2,8484415,p)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
return-1
a:u=0
goto t
f:t=r-1
if t!=0{r=t
e=e+4
goto s
}
goto a
goto a
}
func Fn9644(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,b,l,f,g,c,n,h,o,d,p,e,i,q,r int32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(b)+16)
f= *_i32(a,uint32(l)+24)
if f!=0{goto b
}
d=b
c: *_i32(a,uint32(d)+104)=6
p= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(d)+96)=p
e= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+4)=q
*_i32(a,uint32(l1)+8)=i
*_i32(a,uint32(l1))=e
if i&65280!=0{goto d
}
e:return
a:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
f:return
b:g=b+32
c=g
g:Fn13599(m,b,c)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
*_i32(a,uint32(c+8))=1
h=c+16
if h!=g+f<<4{c=h
goto g
}
o= *_i32(a,uint32(l0)+16)
d=o
goto c
d:r= *_i32(a,uint32(e))
*_i32(a,uint32(e))=r+1
goto e
}
func Fn9813(m*base.Module,l0 int32){a:=m.M
var d,e,f,c,g,h,i,j,k,l,n,b,o,p,q,r int32
var s,t int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
c=f-16
m.G0=c
Fn9929(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[83]))
if h==0{goto c
}
d:l=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if l&4!=0{goto e
}
f:Fn11006(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
m.G0=c+16
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c:Fn9005(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(c))=9248527
Fn9006(m,1,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn9008(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto d
e:n=m.G0
b=n-32
m.G0=b
Fn9005(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+20)=9066992
*_i32(a,uint32(b)+16)=8667929
Fn9006(m,2,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b))=8419188
q= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(b)+4)=q
Fn9007(m,2,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn9008(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
m.G0=b+32
goto f
}
func Fn9926(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,l,b,c,n,d,e,f,g,o,p,q,h,r int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+12)
if l==0{goto a
}
c:b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
c= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(l0))
if n==b{goto d
}
d= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d)+8)=c
e=d
e:if c!=0{goto f
}
f=l0
g: *_i32(a,uint32(f)+4)=e
g= *_i32(a,uint32(l0)+8)
if g!=0{goto h
}
i:Fn38023(m,b)
a=m.M
q= *_i32(a,uint32(l0)+12)
h=q-1
*_i32(a,uint32(l0)+12)=h
if h!=0{goto c
}
a:Fn38023(m,l0)
a=m.M
r=m.G0
m.G0=r+32
return
b:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l0))=c
e=0
goto e
f:f=c
goto g
h:o= *_i32(a,uint32(b))
m.T0[g].(func(*base.Module,int32,int32))(m,l1,o)
a=m.M
p=m.ExcPending
if p==0{goto i
}
return
}
func Fn9944(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,e,k,l,h,c,n,i,j,f,g,o,p,q,r int32
b= *_i32(a,uint32(l1)+16)
d= *_i32(a,uint32(l0)+4)
if d==0{goto a
}
e= *_i32(a,uint32(l0))
if e==0{goto a
}
if uint32(d-1)<uint32(b+e){goto a
}
k= *_i32(a,uint32(l0)+8)
f=k
g=e
b:if b!=0{goto c
}
d:o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(l0))
q=0
*_u8(a,uint32(o+p+b))=uint8(q)
r= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=r+b
return
a:l= *_i32(a,uint32(l0)+8)
h=b+1024
c=Fn38025(m,l,d+h)
a=m.M
*_i32(a,uint32(l0)+8)=c
n= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=n+h
i= *_i32(a,uint32(l0))
if i!=0{f=c
g=i
goto b
}
j=0
*_u8(a,uint32(c))=uint8(j)
f=c
g=j
goto b
c:base.MemoryCopy(m,f+g,l1+20,b)
goto d
}
func Fn10027(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,e,h,i,j,k,l,c,d,n,o,p,f int32
g=m.G0
b=g-16
m.G0=b
*_i64(a,uint32(b)+8)=0
e=2
h=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if h&e==0{goto a
}
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
k=Fn11538(m,j,8784403,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
c=1
*(*uint8)(unsafe.Add(a,_consts[86]))=uint8(c)
d=int32(*_u8(a,uint32(b)+8))
n=d&c
*(*uint8)(unsafe.Add(a,_consts[87]))=uint8(n)
o=int32(uint32(d)>>2)&c
*(*uint8)(unsafe.Add(a,_consts[88]))=uint8(o)
p=int32(uint32(d)>>(uint(c)%32))&c
*(*uint8)(unsafe.Add(a,_consts[89]))=uint8(p)
f=3
d: *_i32(a,uint32(l1)+8)=f
c:m.G0=b+16
return
a:Fn13870(m,2,9573760,0)
a=m.M
i=m.ExcPending
if i==0{f=e
goto d
}
b:return
}
func Fn10080(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,f,k,d,t,c,g,u,l,n,v,w,h,e,x int32
var o,y,z,A,p,i,B,C,D,E,F,G,j,H,I,J int32
var K,q,r,L,N,O int32
var P,Q float64
_,_=D,G
s=m.G0
b=s-32
m.G0=b
f= *_i32(a,uint32(l1))
k= *_i32(a,uint32(f)+4)
d= *_i32(a,uint32(f)+8)
t=m.G0
c=t-16
m.G0=c
*_i32(a,uint32(c)+12)=0
if base.I32_popcnt(k)!=1{goto a
}
switch base.I32_ctz(k){case 0,1:goto e
case 2,3:goto f
case 4:goto g
default:}
a:j= *_i32(a,uint32(c)+12)
m.G0=c+16
H= *_i32(a,uint32(j)+4)
P=Fn37884(m,base.F64_convert_i32_s(H))
a=m.M
I= *_i32(a,uint32(f))
J= *_i32(a,uint32(base.I32_trunc_sat_f64_s(P)<<3)+uint32(_consts[90]))
*_i32(a,uint32(b)+20)=J
*_i32(a,uint32(b)+16)=I
Fn9927(m,2,10,0,9498129,b+16)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
q= *_i32(a,uint32(j)+4)
r=1
if uint32(q-r)<=uint32(r){goto h
}
Q=Fn37884(m,base.F64_convert_i32_s(q))
a=m.M
N= *_i32(a,uint32(base.I32_trunc_sat_f64_s(Q)<<3)+uint32(_consts[90]))
*_i32(a,uint32(b))=N
Fn9927(m,2,10,0,9476897,b)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
c:m.G0=b+32
return
g:E= *(*int32)(unsafe.Add(a,_consts[91]))
F=Fn37997(m,d)
a=m.M
G=Fn9889(m,E,d,F,c+12)
a=m.M
goto a
f:B= *(*int32)(unsafe.Add(a,_consts[92]))
C=Fn37997(m,d)
a=m.M
D=Fn9889(m,B,d,C,c+12)
a=m.M
goto a
e:g=Fn9867(m)
a=m.M
Fn9870(m,9582906,d,g,-1)
a=m.M
u= *(*int32)(unsafe.Add(a,_consts[93]))
l= *_i32(a,uint32(u))
if l==0{goto i
}
n= *_i32(a,uint32(g)+4)
v= *_i32(a,uint32(n)+4)
w=Fn37968(m,v)
a=m.M
h=l
j:e= *_i32(a,uint32(h))
x= *_i32(a,uint32(e)+32)
if x==w{goto k
}
l:p= *_i32(a,uint32(h)+8)
if p!=0{h=p
goto j
}
i=e
d: *_i32(a,uint32(c)+12)=i
Fn9868(m,g)
a=m.M
goto a
i:i=0
goto d
k:o= *_i32(a,uint32(e)+28)
y= *_i32(a,uint32(n))
z= *_i32(a,uint32(o)+16)
A=Fn37983(m,o+20,y,z)
a=m.M
if A==0{i=e
goto d
}
goto l
b:return
h:Fn10087(m,j)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
goto c
goto c
}
func Fn10150(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,g,d,e,h,i,q,r,c,f int32
var s,t int32
j=m.G0
b=j-32
m.G0=b
*_i64(a,uint32(b)+24)=2
k=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if k&1==0{goto c
}
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
o=Fn11538(m,n,8784403,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
if o== -1{goto a
}
g= *_i32(a,uint32(b)+24)
d=0
if g<d{c=d
goto b
}
e= *(*int32)(unsafe.Add(a,_consts[94]))
if e==0{c=d
goto b
}
h= *_i32(a,uint32(e)+4)
if uint32(h)<=uint32(g){c=d
goto b
}
i=h+(g^ -1)
if uint32(h)<=uint32(i){c=d
goto b
}
q= *_i32(a,uint32(e)+12)
r= *_i32(a,uint32(e)+8)
c=q+r*i
b:if c==0{goto a
}
f= *_i32(a,uint32(c)+72)
*_i32(a,uint32(l1))=f
s=int32(*_u8(a,uint32(f)+4))
if s&64!=0{goto e
}
t= *_i32(a,uint32(f))
*_i32(a,uint32(f))=t+1
*_i32(a,uint32(l1)+8)=262
a:m.G0=b+32
return
c: *_i32(a,uint32(b))=8690115
Fn13870(m,2,9565637,b)
a=m.M
l=m.ExcPending
if l==0{goto a
}
d:return
e: *_i32(a,uint32(l1)+8)=6
goto a
}
func Fn10402(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,g,h,r,i,s,e,f,j,t,k,l,u,n,o,p int32
var q,v,w,c,d,x,y int32
_=x
b=0
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto c
}
s= *_i32(a,uint32(l0)+16)
e=0
if g==e{c=e
d=b
goto a
}
f=l0+48
j=int32(*_u8(a,uint32(l0)+56))
if j==6{goto d
}
switch j-1{case 0:c=e
d=b
goto a
default:case 6:goto e
}
k=1
l=Fn11520(m,f,k)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if l!=0{c=l
d=b
goto a
}
n=9
o=f
p=k
q=27
f:Fn11503(m,n,p,0,q,o)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
return
a:x=Fn1860(m,s-24,c,d)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
return
d:w= *_i32(a,uint32(f))
c=w
d=b
goto a
c:h=1
Fn11502(m,0,h)
a=m.M
r=m.ExcPending
if r==0{i=0
n=h
o=i
p=b
q=i
goto f
}
b:return
e:t= *_i32(a,uint32(f))
c=e
d=t
goto a
}
func Fn10457(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,f,b,g,h,i,j,k,l,d,n,o,p,q,r,s int32
var t,e int32
c=0
f=m.G0
b=f-32
m.G0=b
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=c
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b)+8)=b+20
*_i32(a,uint32(b)+12)=b+16
h=Fn11538(m,g,8527519,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *_i32(a,uint32(b)+24)
k= *_i32(a,uint32(j))
l= *(*int32)(unsafe.Add(a,_consts[95]))
d=Fn13504(m,k,8399737,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d==0{goto b
}
o= *_i32(a,uint32(b)+28)
p= *_i32(a,uint32(o))
q= *(*int32)(unsafe.Add(a,_consts[96]))
r=Fn13504(m,p,8401704,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
t= *_i32(a,uint32(d))
if t!=0{goto c
}
e=2
d: *_i32(a,uint32(l1)+8)=e
b:m.G0=b+32
return
a:return
c:e=3
goto d
}
func Fn10468(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,q,d,c,r,s,g,t,u,e,v,w int32
var h,i,f,j,k int32
l=m.G0
b=l-16
m.G0=b
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
o=Fn11538(m,n,8635180,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o== -1{goto a
}
q= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(q-32))
if d!=0{goto e
}
f:Fn13880(m,8521288,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
a:m.G0=b+16
return
b:return
g:s=int32(*_u8(a,uint32(d)+14))
if s==1{goto h
}
u= *_i32(a,uint32(b)+8)
if u==0{goto i
}
e= *_i32(a,uint32(b)+12)
if c==0{f= -1
goto c
}
v= *_i32(a,uint32(c)+28)
Fn38023(m,v)
a=m.M
if e==0{goto d
}
w=int32(*_u8(a,uint32(e)))
if w==0{goto d
}
h=Fn37993(m,e)
a=m.M
*_i32(a,uint32(c)+28)=h
if h!=0{f=0
goto c
}
Fn37398(m,c+8,14,0)
a=m.M
j= -1
j:if j!=0{goto k
}
k=3
l: *_i32(a,uint32(l1)+8)=k
goto a
e:c= *_i32(a,uint32(d))
if c!=0{goto g
}
goto f
h:g=0
Fn13876(m,g,9049254,g)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
i: *_i32(a,uint32(l1)+8)=2
goto a
c:j=f
goto j
d:i=0
*_i32(a,uint32(c)+28)=i
f=i
goto c
k:k=2
goto l
}
func Fn10734(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,e,f,k,b,c,l,g,n,o,p,q,r,s int32
var d,t,u,v int32
var w int64
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
e=1
if l0==0{d=e
goto c
}
f= *_i32(a,uint32(l0))
if f==0{d=e
goto c
}
k=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if k!=1{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[99]))
if b==0{goto a
}
if l1!=0{goto e
}
c=63
f:l= *_i32(a,uint32(b))
if c==l{goto a
}
g=b+c<<3
w= *_i64(a,uint32(g)+8)
*_i64(a,uint32(g)+8)=w+1
a:n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(n)+44)
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[r].(func(*base.Module,int32))(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
d=p
c:t= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v=m.G0
m.G0=v+32
return d
d:base.Wasm_trap_unreachable()
for{}
e:c=64
goto f
b:return 0
}
func Fn10738(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,d,b,f,o,g,p,q,r,h,s,t,u,i int32
var v,w,x,e,y,z,c,j,A int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
d=1
if l0==0{c=d
goto a
}
b= *_i32(a,uint32(l0))
if b==0{c=d
goto a
}
f= *_i32(a,uint32(b))
if f==0{c=d
goto a
}
o= *_i32(a,uint32(b)+24)
if o==0{goto d
}
h= *_i32(a,uint32(b)+88)
s= *_i32(a,uint32(h)+556)
t= *_i32(a,uint32(s))
m.T0[t].(func(*base.Module,int32))(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
i= *_i32(a,uint32(f)+136)
v= *_i32(a,uint32(i)+556)
w= *_i32(a,uint32(v))
m.T0[w].(func(*base.Module,int32))(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
e=0
y= *_i32(a,uint32(b)+36)
if y==e{c=e
goto a
}
z=1
*_u8(a,uint32(b)+40)=uint8(z)
c=e
a:j=c
e:A=m.G0
m.G0=A+32
return j
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(b)+88)
p= *_i32(a,uint32(g)+556)
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32,int32,int32,int32))(m,g,2030,9431854,9052991)
a=m.M
r=m.ExcPending
if r==0{j=1
goto e
}
b:return 0
}
func Fn10820(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var d,f,g,h,i,j,c int64
var b,e int32
d= -2
if l1==0{c=d
goto a
}
b= *_i32(a,uint32(l0))
e=int32(*_u8(a,uint32(b)))
if uint32(e)<=250{goto b
}
switch e-251{case 0:goto c
case 1:goto d
case 2:goto e
default:}
if uint32(l1)<9{c=d
goto a
}
*_i32(a,uint32(l0))=b+9
j=int64(*_u32(a,uint32(b)+1))
c=j
a:return c
b: *_i32(a,uint32(l0))=b+1
f=int64(*_u8(a,uint32(b)))
return f
e:if uint32(l1)<4{c=d
goto a
}
*_i32(a,uint32(l0))=b+4
h=int64(*_u16(a,uint32(b)+1))
i=int64(*_u8(a,uint32(b)+3))
return h|i<<16
d:if uint32(l1)<3{c=d
goto a
}
*_i32(a,uint32(l0))=b+3
g=int64(*_u16(a,uint32(b)+1))
return g
c: *_i32(a,uint32(l0))=b+1
return-1
}
func Fn10860(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,j,k,l,c,n,o,p,q,r,d,s,e int32
var t,u,v,w,f,x int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
b= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l0)+788)
l= *_i32(a,uint32(l0)+136)
c= *_i32(a,uint32(b))
n= *_i32(a,uint32(b)+4)
o=Fn10846(m,l1,b,j,k,l,l0+700,c,n,10)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto c
}
f=1
d:x=m.G0
m.G0=x+32
return f
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:q= *_i32(a,uint32(l1))
r= *(*int32)(unsafe.Add(a,_consts[100]))
d=m.T0[r].(func(*base.Module,int32)int32)(m,q+1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+12)=d
e= *_i32(a,uint32(l1))
if e!=0{goto e
}
f:t= *_i32(a,uint32(l1)+12)
u= *_i32(a,uint32(l1))
v=0
*_u8(a,uint32(t+u))=uint8(v)
w= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+16)=w
f=0
goto d
e:base.MemoryCopy(m,d,c,e)
goto f
}
func Fn10941(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,f,g,e,h,i,j,k,l,n,o,b int32
var d int64
c= -1
f= *_i32(a,uint32(l1)+16)
switch f-3{case 0:goto c
default:b=c
case 2:goto d
case 4:goto e
}
a:return b
b: *(*int64)(unsafe.Add(a,_consts[101]))=d
b=0
goto a
f:n=int32(*_u16(a,uint32(l1)+20))
o=int32(*_u8(a,uint32(e)))
if n^24946|(o^119)!=0{b=c
goto a
}
d=3
goto b
d:k= *_i32(a,uint32(l1)+20)
l=int32(*_u8(a,uint32(l1+24)))
if k^1768125281|(l^105)!=0{b=c
goto a
}
d=2
goto b
e:i= *_i32(a,uint32(l1)+20)
j= *_i32(a,uint32(l1+23))
if i^1663922030|(j^1819440227)!=0{b=c
goto a
}
d=1
goto b
c:g=int32(*_u16(a,uint32(l1)+20))
e=l1+22
h=int32(*_u8(a,uint32(e)))
if g^27745|(h^108)!=0{goto f
}
d=0
goto b
}
func Fn10957(m*base.Module){a:=m.M
var v,w,x,y,z,A,l,g,n,h,i,B,o,C,b,p int32
var q,c,j,D,r,d,E,F,G,H,I,s,J,K,k,e int32
var t,f,L,N,O,P,Q,R,S int32
var u int64
_=R
v=int32(*(*uint8)(unsafe.Add(a,_consts[102])))
if v!=0{goto e
}
w= *(*int32)(unsafe.Add(a,_consts[103]))
if w!=0{goto b
}
x=int32(*(*uint8)(unsafe.Add(a,_consts[104])))
if x!=0{goto g
}
A= *(*int32)(unsafe.Add(a,_consts[105]))
if base.B2i32(A!=0)==0{goto h
}
l= *(*int32)(unsafe.Add(a,_consts[106]))
if l!=0{b=l
goto c
}
g=0
n= *(*int32)(unsafe.Add(a,_consts[105]))
if n==g{b=g
goto c
}
h=n
i:i= *_i32(a,uint32(h)+12)
if i!=0{goto j
}
k:o= *_i32(a,uint32(h)+32)
if o!=0{h=o
goto i
}
b=g
c: *(*int32)(unsafe.Add(a,_consts[103]))=b
p=0
u= *(*int64)(unsafe.Add(a,_consts[107]))
if u== -1{goto l
}
e=base.I32_wrap_i64(u)
d:t=e
m: *(*int32)(unsafe.Add(a,_consts[108]))=t
h:f= *(*int32)(unsafe.Add(a,_consts[103]))
if f==0{goto b
}
L=int32(*_u8(a,uint32(f)+4))
if L&64!=0{goto b
}
N= *_i32(a,uint32(f))
*_i32(a,uint32(f))=N+1
b:O=Fn11074(m)
a=m.M
P=m.ExcPending
if P!=0{goto n
}
Q=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if base.B2i32(O!= -1)&(Q^1)!=0{goto e
}
R=28086648
S= *(*int32)(unsafe.Add(a,_consts[77]))
*(*int32)(unsafe.Add(a,_consts[77]))=S|2
e:return
g:y= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[103]))=y
z= *(*int32)(unsafe.Add(a,_consts[111]))
t=z
goto m
o:C= *_i32(a,uint32(i)+104)
b=C
goto c
j:B=int32(*_u8(a,uint32(i)))
if B!=1{goto o
}
goto k
l:q= *(*int32)(unsafe.Add(a,_consts[105]))
if q==0{k=p
goto f
}
c=q
p:j= *_i32(a,uint32(c)+12)
if j!=0{goto q
}
r:r= *_i32(a,uint32(c)+32)
if r!=0{c=r
goto p
}
k=p
f:e=k
goto d
s:d= *_i32(a,uint32(c))
if d==0{goto t
}
G= *(*int32)(unsafe.Add(a,_consts[57]))
if G==0{goto a
}
H=int32(*_u8(a,uint32(d)+24))
if H!=149{goto a
}
I= *_i32(a,uint32(d)+20)
if I!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[112]))
if s==0{goto a
}
J= *_i32(a,uint32(s)+20)
e=J
goto d
q:D=int32(*_u8(a,uint32(j)))
if D!=1{goto s
}
goto r
t:E= *_i32(a,uint32(j)+68)
F= *_i32(a,uint32(E)+20)
e=F
goto d
a:K= *_i32(a,uint32(d)+20)
k=K
goto f
n:return
}
func Fn11000(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,e,f,g,h,i,j,k,l,n int32
var o,p,q,r,s,t int64
c=Fn13254(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=c
b= *_i32(a,uint32(l0))
e=int32(*_u8(a,uint32(b)+4))
if e&64==0{goto b
}
c:Fn11554(m,l1,8939413,4,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
o=int64(*_u32(a,uint32(l0)+4))
Fn11550(m,l1,8922776,4,o&15)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
p=int64(*_i32(a,uint32(l0)+4))
Fn11550(m,l1,8577833,5,p)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
q=int64(*_i32(a,uint32(l0)+8))
Fn11550(m,l1,8798479,5,q)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
r=int64(*_u32(a,uint32(l0)+12))
Fn11550(m,l1,8870184,10,r)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
s=int64(*_u32(a,uint32(l0)+20))
Fn11550(m,l1,8870058,11,s)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
t=int64(*_u32(a,uint32(l0)+24))
Fn11550(m,l1,9045880,11,t)
a=m.M
n=m.ExcPending
if n==0{return l1
}
a:return 0
b:f= *_i32(a,uint32(b))
*_i32(a,uint32(b))=f+1
goto c
}
func Fn11021(m*base.Module,l0 int32){a:=m.M
var b,e,o,c,f,p,g,q,h,i,r,j,d,k,s,t int32
var l,u,v,n int32
b= *_i32(a,uint32(l0)+16)
if b!=0{e= *_i32(a,uint32(l0))
if e!=0{o= *_i32(a,uint32(l0)+8)
c=b+o<<2
f=e
for{p= *_i32(a,uint32(c))
Fn38023(m,p)
a=m.M
g=f-1
if g!=0{c=c+4
f=g
continue
}
break
break
}
q= *_i32(a,uint32(l0)+16)
h=q
}else{h=b
}
Fn38023(m,h)
a=m.M
*_i32(a,uint32(l0)+16)=0
}else{}
i= *_i32(a,uint32(l0)+20)
if i!=0{r= *_i32(a,uint32(l0))
if r!=0{j=0
d=j
k=j
for{s= *_i32(a,uint32(l0)+20)
t= *_i32(a,uint32(s+d))
Fn38023(m,t)
a=m.M
l=k+1
u= *_i32(a,uint32(l0))
if uint32(l)<uint32(u){d=d+4
k=l
continue
}
break
break
}
v= *_i32(a,uint32(l0)+20)
n=v
}else{n=i
}
Fn38023(m,n)
a=m.M
*_i32(a,uint32(l0)+20)=0
}else{}
return
}
func Fn11036(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,c,h,e,i,j,k,l,d,n,f,o int32
g=m.G0
b=g-16
m.G0=b
if 2<=uint32(l2){goto c
}
if l2==0{goto d
}
k=int32(*_u8(a,uint32(l1)))
l= *_i32(a,uint32(k<<2)+uint32(_consts[113]))
d=l
a: *_i32(a,uint32(b))=d
n= *_i32(a,uint32(d)+4)
if n&64!=0{goto e
}
f=262
f: *_i32(a,uint32(b)+8)=f
Fn11035(m,l0,b,l3)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
m.G0=b+16
return
c:c=Fn11465(m,l2,1,24)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
*_i32(a,uint32(c)+16)=l2
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if l2!=0{goto g
}
h:i=0
*_u8(a,uint32(l2+e))=uint8(i)
d=c
goto a
b:return
g:base.MemoryCopy(m,e,l1,l2)
goto h
d:j= *(*int32)(unsafe.Add(a,_consts[16]))
d=j
goto a
e:f=6
goto f
}
func Fn11081(m*base.Module)float64{a:=m.M
var l,n,o,b,e,p,q,r,c,s,t int32
var f,u,g,d float64
var h,i,j,k,v,w int64
_=s
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
b=o-16
m.G0=b
f= *(*float64)(unsafe.Add(a,_consts[114]))
if base.F64_ne(f,float64(0))!=0{d=f
goto a
}
e= *(*int32)(unsafe.Add(a,_consts[115]))
if e==0{goto b
}
p=m.T0[e].(func(*base.Module,int32)int32)(m,28087448)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
if p== -1{goto b
}
u= *(*float64)(unsafe.Add(a,_consts[114]))
d=u
a:m.G0=b+16
return d
c:base.Wasm_trap_unreachable()
for{}
b:h=0
*_i64(a,uint32(b)+8)=h
*_i64(a,uint32(b))=h
r=m.G0
c=r-16
m.G0=c
if b!=0{goto e
}
f:m.G0=c+16
v= *_i64(a,uint32(b)+8)
w= *_i64(a,uint32(b))
g=base.F64_add(base.F64_div(base.F64_convert_i64_s(v),float64(1e+06)),base.F64_convert_i64_s(w))
*(*float64)(unsafe.Add(a,_consts[114]))=g
d=g
goto a
d:return float64(0)
e: *_i64(a,uint32(c)+8)=0
s=Fn37745(m,0,1000,c+8)
a=m.M
i= *_i64(a,uint32(c)+8)
j=1000000000
k=base.I64_div_u_s(i,j)
*_i64(a,uint32(b))=k
t=base.I32_div_u_s(base.I32_wrap_i64(i-k*j),int32(1000))
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(t)
goto f
}
func Fn11188(m*base.Module,l0 int32){a:=m.M
var e,c,i,j,f,b,k,l,d,g,n,h,o int32
_=j
e= *(*int32)(unsafe.Add(a,_consts[116]))
if e!=0{goto b
}
c= *(*int32)(unsafe.Add(a,_consts[117]))
if c!=0{goto c
}
d:return
b: *(*int32)(unsafe.Add(a,_consts[116]))=e-1
return
c:i= *_i32(a,uint32(c)+8)
if i==0{goto e
}
g= *_i32(a,uint32(l0)+116)
if g!=0{goto f
}
h=0
g:Fn11186(m,h)
a=m.M
o=m.ExcPending
if o!=0{goto h
}
goto d
e:j=28009968
f= *(*int32)(unsafe.Add(a,_consts[118]))
b=f-1
*(*int32)(unsafe.Add(a,_consts[118]))=b
k= *(*int32)(unsafe.Add(a,_consts[119]))
if uint32(b)<=uint32(k){d=0
goto a
}
if uint32(b)<=8{d=b*12+28009976
goto a
}
l= *(*int32)(unsafe.Add(a,_consts[120]))
d=l+f*12-120
a: *_i64(a,uint32(c))=0
*(*int32)(unsafe.Add(a,_consts[117]))=d
return
f:n= *_i32(a,uint32(g)+20)
h=n
goto g
h:return
}
func Fn11259(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,p,h,c,i,C,q,j,r,d,e,s int32
var D,E,t,k,u,l,f,F,g,G,H,I,J,v,K,w int32
var L,N,O,n int32
var x,P,Q,o,R int64
_=P
y=m.G0
b=y-32
m.G0=b
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
A=Fn11538(m,z,9223099,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!= -1{goto f
}
g:m.G0=b+32
return
a:return
f:p= *(*int32)(unsafe.Add(a,_consts[121]))
if p!=0{goto h
}
h=28087856
i:c= *_i32(a,uint32(b)+28)
x= *_i64(a,uint32(c)+8)
if x==0{goto j
}
o=x
k:i= *_i32(a,uint32(h)+16)
C= *_i32(a,uint32(h)+12)
q= *_i32(a,uint32(i+(C|base.I32_wrap_i64(o))<<2))
if q== -1{goto l
}
j=q+i
r= *_i32(a,uint32(j)+24)
if r==c{l=j
goto c
}
d=j
e=r
m:R= *_i64(a,uint32(d)+16)
if R!=o{goto b
}
if e==0{goto b
}
s= *_i32(a,uint32(e)+16)
D= *_i32(a,uint32(c)+16)
if s!=D{goto b
}
E=Fn37983(m,e+20,c+20,s)
a=m.M
if E==0{l=d
goto c
}
b:t= *_i32(a,uint32(d)+12)
if t== -1{goto n
}
k=t+i
u= *_i32(a,uint32(k)+24)
if u!=c{d=k
e=u
goto m
}
l=k
c:f=l
d:if f!=0{goto o
}
g=0
p:G= *_i32(a,uint32(b)+28)
H=Fn11235(m,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{goto q
}
w=3
L= *_i32(a,uint32(g))
if L!=23673504{n=w
goto e
}
N= *_i32(a,uint32(g)+16)
Fn13499(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
n=w
e: *_i32(a,uint32(l1)+8)=n
goto g
h:h=p
goto i
j:P=Fn13772(m,c)
a=m.M
Q= *_i64(a,uint32(c)+8)
o=Q
goto k
l:f=0
goto d
n:f=0
goto d
o:F= *_i32(a,uint32(f))
g=F
goto p
q:J= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b))=J+20
v=2
Fn11192(m,g,0,8,v,1,46,9439166,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
n=v
goto e
}
func Fn11286(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,i,f,j,g,h,k,d,l,n,o,p,c int32
var q,r int64
e= -1
b= *_i32(a,uint32(l0)+4)
if b==0{c=e
goto a
}
switch l1{case 0:goto b
case 1,2,3,5:goto c
case 4:goto d
default:c=e
}
a:return c
d:d=0
if l2==d{c=d
goto a
}
*_i32(a,uint32(l2)+4)=2
l= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=l
q= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l2)+8)=q
r= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l2)+16)=r
n=int32(*_u8(a,uint32(b)+4))
o=int32(*_u8(a,uint32(l2)+24))
p=n|o&254
*_u8(a,uint32(l2)+24)=uint8(p)
c=d
goto a
c:h=0
if l2==h{c=h
goto a
}
k= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=k
return 0
b:if l2==0{goto e
}
i= *_i32(a,uint32(b))
f=Fn37915(m,i,l0+82)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
*_i32(a,uint32(l2))=f
if f!=0{goto g
}
g= -1
h:return g
e:return 0
f:return 0
g:g=0
goto h
}
func Fn11295(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var z,c,o,p,A,B,b,C,D,g,E,q,h,r,d,e int32
var s,F,G,t,i,u,j,f,H,k,v,I,J,w,K,L int32
var x,N int32
var y,l,O,P,n,Q int64
_,_=I,O
z=m.G0
c=z-16
m.G0=c
o= *_i32(a,uint32(l1)+124)
p=4
A= *_i32(a,uint32(o+l2<<(uint(p)%32)))
B= *_i32(a,uint32(o+l3<<(uint(p)%32)))
b=Fn11828(m,A,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+16)
y=Fn13773(m,b+20,D)
a=m.M
*_i64(a,uint32(b)+8)=y
l=y+base.I64_extend_i32_u(l4)
*_i64(a,uint32(b)+8)=l
if l==0{goto f
}
n=l
g:g= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(g+(E|base.I32_wrap_i64(n))<<2))
if q== -1{goto h
}
h=q+g
r= *_i32(a,uint32(h)+24)
if r==b{j=h
goto c
}
d=h
e=r
i:Q= *_i64(a,uint32(d)+16)
if Q!=n{goto b
}
if e==0{goto b
}
s= *_i32(a,uint32(e)+16)
F= *_i32(a,uint32(b)+16)
if s!=F{goto b
}
G=Fn37983(m,e+20,b+20,s)
a=m.M
if G==0{j=d
goto c
}
b:t= *_i32(a,uint32(d)+12)
if t== -1{goto j
}
i=t+g
u= *_i32(a,uint32(i)+24)
if u!=b{d=i
e=u
goto i
}
j=i
c:f=j
d:if f!=0{goto k
}
k= *_i32(a,uint32(l5))
if l4==3{goto l
}
v=8
m: *_i32(a,uint32(l5))=k+v
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=base.I64_extend_i32_u(k)
I=Fn13284(m,l0,b,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
w=k
n:K=int32(*_u8(a,uint32(b)+4))
if K&64!=0{goto e
}
L= *_i32(a,uint32(b))
x=L-1
*_i32(a,uint32(b))=x
if x!=0{goto e
}
Fn11415(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e:m.G0=c+16
return w
a:return 0
f:O=Fn13772(m,b)
a=m.M
P= *_i64(a,uint32(b)+8)
n=P
goto g
h:f=0
goto d
j:f=0
goto d
k:H= *_i32(a,uint32(f))
w=H
goto n
l:v=12
goto m
}
func Fn11323(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,g,f,h,i,j,k,l,c int32
d= -1
e=int32(*_u8(a,uint32(l2)+8))
if 5<uint32(e){c=d
goto a
}
if int32(1)<<(uint(e)%32)&50==0{c=d
goto a
}
b= *_i32(a,uint32(l2))
g= *_i32(a,uint32(l2)+4)
f= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l0)+4)=g
*_i32(a,uint32(l0))=b
if f&65280!=0{goto d
}
e:switch l1-34{case 0,2:goto b
case 1:goto f
default:}
switch l1-132{case 0,2:goto b
default:}
f:j=int32(*_u8(a,uint32(l2)+8))
if j==1{goto g
}
Fn13704(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
h:c=0
a:return c
d:h= *_i32(a,uint32(b))
*_i32(a,uint32(b))=h+1
goto e
b:Fn13702(m,l0)
a=m.M
i=m.ExcPending
if i==0{goto h
}
c:return 0
g:Fn13803(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
return-1
}
func Fn11453(m*base.Module)int32{a:=m.M
var b,j,k,l,n,o,d,g,h,c,e,p,q,f,i,r int32
var s,t int32
b= *(*int32)(unsafe.Add(a,_consts[122]))
j= *_i32(a,uint32(b))
if j!=0{goto c
}
o= *_i32(a,uint32(b)+8)
d=o+1280
*_i32(a,uint32(b)+8)=d
g= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(g){goto d
}
h=d
e: *_i32(a,uint32(b)+12)=h
c= *_i32(a,uint32(b)+116)
if c!=0{goto f
}
r=Fn11424(m,b,24)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return r
c:k= *_i32(a,uint32(b)+216)
l=m.T0[k].(func(*base.Module,int32)int32)(m,1280)
a=m.M
n=m.ExcPending
if n==0{return l
}
a:return 0
d:h=g
goto e
g:Fn11412(m,9034478)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:e= *_i32(a,uint32(c))
if e!=0{goto h
}
b: *_i32(a,uint32(b)+116)=e
return c
h:p= *_i32(a,uint32(b)+16)
q= *_i32(a,uint32(c)+1276)
f=p^(q^(c+1276))
i=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f,i){goto g
}
goto b
goto b
}
func Fn11475(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,j,b,g,h,k,l,n,c,d,o,p,e int32
var i int64
f=0
j=m.G0
b=j-16
m.G0=b
g= *(*int32)(unsafe.Add(a,_consts[122]))
h=int32(*_u8(a,uint32(g)+172))
k=1
*_u8(a,uint32(g)+172)=uint8(k)
i=base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l0)
if int64(uint64(i)>>32)!=0{goto b
}
c=base.I32_wrap_i64(i)
d=Fn11462(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
p= *(*int32)(unsafe.Add(a,_consts[122]))
*_u8(a,uint32(p)+172)=uint8(h)
if d==0{e=f
goto a
}
if c!=0{goto d
}
e:e=d
a:m.G0=b+16
return e
b: *_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
Fn11410(m,1,9513995,b)
a=m.M
l=m.ExcPending
if l==0{n= *(*int32)(unsafe.Add(a,_consts[122]))
*_u8(a,uint32(n)+172)=uint8(h)
e=f
goto a
}
c:return 0
d:base.MemoryFill(m,d,int32(0),c)
goto e
}
func Fn11544(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,e,h,c,i,j,k,l,n,o,p,q,r,s int32
var t,u,d int32
var v int64
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l1)+28)
if g&33554431!=0{goto d
}
r= *_i32(a,uint32(l1)+20)
s=Fn12019(m,l0,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=s
b:m.G0=b+16
return d
c:Fn13803(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d= -1
goto b
d:e= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=e
h= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=h
c= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=c
if e&65280!=0{goto e
}
f:j= *_i32(a,uint32(l1)+20)
k=Fn12019(m,b,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto c
}
n=Fn12057(m,l1,b,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto c
}
Fn13803(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+8)=q
v= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=v
d=0
goto b
e:i= *_i32(a,uint32(c))
*_i32(a,uint32(c))=i+1
goto f
a:return 0
}
func Fn11696(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,e,f,p,c,q,g,r,s,h,i,j,k,t,l int32
var n,u,v,d int64
o=m.G0
b=o-16
m.G0=b
n=127
*_i64(a,uint32(b)+8)=n
e= *_i32(a,uint32(l0)+28)
if 2<=uint32(e){goto c
}
if e==0{d=n
goto a
}
c=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q==4{goto d
}
g=1
r=Fn11526(m,c,b+8,g)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r!=0{goto e
}
h=9
i=c
j=g
f:k=0
Fn11503(m,h,j,k,k,i)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
g:m.G0=b+16
return
a:l= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l)+40)=4
*_i64(a,uint32(l)+32)=d
goto g
e:v= *_i64(a,uint32(b)+8)
d=v
goto a
c:f=1
Fn11502(m,0,f)
a=m.M
p=m.ExcPending
if p==0{h=f
i=0
j=0
goto f
}
b:return
d:u= *_i64(a,uint32(c))
d=u
goto a
}
func Fn11824(m*base.Module,l0 int32)int32{var a int32
switch l0-22{case 0,1,2,3,4,5,6,7,12,13,16,17,38,51,107,108,109,110,111,138,144:a=1
default:a=0
}
return a
}
func Fn11993(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,c,d,e,k,l,n,f,o,p,q,r int32
_=j
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+28)=l1
h=Fn13851(m,0,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=28089824
c= *(*int32)(unsafe.Add(a,_consts[57]))
d=0
*(*int32)(unsafe.Add(a,_consts[57]))=d
e= *_i32(a,uint32(c))
*_i32(a,uint32(b)+16)=776
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(c))=e
if e==d{goto c
}
l= *_i32(a,uint32(c)+4)
if l&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:f= *(*int32)(unsafe.Add(a,_consts[105]))
if f!=0{goto d
}
e:p=Fn13655(m,b+8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=h
Fn13872(m,1,9200948,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
c:Fn13596(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
d:o= *(*int32)(unsafe.Add(a,_consts[112]))
*_i32(a,uint32(f))=o
goto e
}
func Fn12046(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,d,n,e,o,p,f,q,c,g,h,i,r,j,s int32
var k,t int32
l=m.G0
b=l-32
m.G0=b
d=Fn12011(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
if l0==e{c=e
goto b
}
if l1==0{c=e
goto b
}
o= *_i32(a,uint32(l0)+20)
if uint32(o)<uint32(l1){c=e
goto b
}
p= *_i32(a,uint32(l0)+28)
f=20
q= *_i32(a,uint32(p+l1*f-f))
c=q+f
b:if c!=0{goto d
}
g=9844351
e: *_i32(a,uint32(b+16))=g
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=d
if c!=0{goto f
}
h=9844351
g: *_i32(a,uint32(b)+12)=h
if c!=0{goto h
}
i=9844351
i: *_i32(a,uint32(b)+8)=i
Fn13876(m,0,8990024,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j= *_i32(a,uint32(d)+4)
if j&64!=0{goto c
}
s= *_i32(a,uint32(d))
k=s-1
*_i32(a,uint32(d))=k
if k!=0{goto c
}
if j&128!=0{goto j
}
Fn11415(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c:m.G0=b+32
return
a:return
d:g=9560404
goto e
f:h=c
goto g
h:i=9582593
goto i
j:Fn38023(m,d)
a=m.M
goto c
}
func Fn12061(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,f,c,x,y,k,z,l,n,A,o,B,b,C,p int32
var D,g,h,q,r,s,d,t,e,u,v,w int32
i= *_i32(a,uint32(l0))
if i!=0{goto e
}
f:w=1
g:return w
e:j=l0+4
f=j
h:c= *_i32(a,uint32(f))
x=int32(*_u8(a,uint32(c)+4))
if x&32!=0{goto i
}
o=Fn12035(m,c,388)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
if o!=0{b=o
goto a
}
return 0
a:if l1==b{goto d
}
C=int32(*_u8(a,uint32(b)+16))
if C&1!=0{goto j
}
s=l1
k:d= *_i32(a,uint32(s)+8)
t=base.B2i32(d==b)
if d==b{e=t
goto b
}
if d!=0{s=d
goto k
}
e=t
b:u=e
l:if u!=0{goto d
}
return 0
i:y= *(*int32)(unsafe.Add(a,_consts[123]))
k= *_i32(a,uint32(c))
if uint32(int32(uint32(k-1)>>2))<uint32(y){goto m
}
n:n=Fn12027(m,c,0,128)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
if n==0{w=0
goto g
}
b=n
goto a
m:z= *(*int32)(unsafe.Add(a,_consts[0]))
l= *_i32(a,uint32(z+k))
if l!=0{b=l
goto a
}
goto n
c:return 0
d:v=f+8
if uint32(v)<uint32(j+i<<3){f=v
goto h
}
goto f
j:p= *_i32(a,uint32(l1)+312)
if p==0{goto o
}
D= *_i32(a,uint32(l1)+328)
g=D
h=p-1
p:q= *_i32(a,uint32(g))
r=base.B2i32(q==b)
if q==b{e=r
goto b
}
if h!=0{g=g+4
h=h-1
goto p
}
e=r
goto b
o:u=0
goto l
}
func Fn12396(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,b,n,o,e,p,q,c,r,f,s,g,t,u int32
var v,d,w,h,x,i,y,z,A int32
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+4)
k= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(l1)+32)
b=l0+l
n=int32(*_u8(a,uint32(b)+8))
if n==12{goto d
}
e=b
e:Fn12382(m,l0+j,l0+k,e,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+8)
c=l0+q
r=int32(*_u8(a,uint32(c)+9))
if r==0{goto b
}
f= *_i32(a,uint32(c))
s= *_i32(a,uint32(f))
g=s-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
t= *_i32(a,uint32(c))
Fn13802(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:v= *_i32(a,uint32(l1)+32)
d=l0+v
w=int32(*_u8(a,uint32(d)+9))
if w==0{goto c
}
h= *_i32(a,uint32(d))
x= *_i32(a,uint32(h))
i=x-1
*_i32(a,uint32(h))=i
if i!=0{goto c
}
y= *_i32(a,uint32(d))
Fn13802(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:A= *_i32(a,uint32(l0))
return A+56
d:o= *_i32(a,uint32(b))
e=o
goto e
a:return 0
}
func Fn12737(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,n,e,o,p,c,q,f,r,g,s,h,t,u,v int32
var d,w,i,x,j,k,y,z,A int32
*_i32(a,uint32(l0))=l1
l= *_i32(a,uint32(l1)+4)
b=l0+l
n=int32(*_u8(a,uint32(b)+8))
if n!=8{goto c
}
s=int32(*_u8(a,uint32(b)+9))
if s!=0{goto d
}
e:Fn11994(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v= *_i32(a,uint32(l1)+4)
d=l0+v
w=int32(*_u8(a,uint32(d)+9))
if w==0{goto a
}
i= *_i32(a,uint32(d))
x= *_i32(a,uint32(i))
j=x-1
*_i32(a,uint32(i))=j
if j!=0{goto a
}
k=d
f:y= *_i32(a,uint32(k))
Fn13802(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
a:A= *_i32(a,uint32(l0))
return A
c:e=0
Fn13876(m,e,8542591,e)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l1)+4)
c=l0+p
q=int32(*_u8(a,uint32(c)+9))
if q==0{goto a
}
f= *_i32(a,uint32(c))
r= *_i32(a,uint32(f))
g=r-1
*_i32(a,uint32(f))=g
if g==0{k=c
goto f
}
goto a
b:return 0
d:h= *_i32(a,uint32(b))
t= *_i32(a,uint32(h))
*_i32(a,uint32(h))=t+1
goto e
}
func Fn12864(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,c,k,d,e,l,n,o,b,p,f,q,r,s int32
var t,u,g,v,w,x int32
_,_=n,r
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
k=int32(*_u8(a,uint32(c)+8))
if k==6{goto e
}
b=Fn13655(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
f= *_i32(a,uint32(b)+16)
if f!=0{goto f
}
c:t=int32(*_u8(a,uint32(b)+4))
if t&64!=0{goto a
}
u= *_i32(a,uint32(b))
g=u-1
*_i32(a,uint32(b))=g
if g!=0{goto a
}
Fn11415(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
a:w= *_i32(a,uint32(l0))
x=m.G0
m.G0=x+32
return w+28
d:base.Wasm_trap_unreachable()
for{}
e:d= *_i32(a,uint32(c))
e= *_i32(a,uint32(d)+16)
if e==0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[124]))
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,d+20,e)
a=m.M
o=m.ExcPending
if o==0{goto a
}
b:return 0
f:q= *(*int32)(unsafe.Add(a,_consts[124]))
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,b+20,f)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto c
goto c
}
func Fn12940(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,d,h,b,i,j,e,k,l,f,n,o,p,q int32
var r,s int64
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l1)+4)
d=l0+g
h=int32(*_u8(a,uint32(d)+8))
if h==10{goto b
}
s= *_i64(a,uint32(d))
o= *_i32(a,uint32(d)+8)
*_i32(a,uint32(c)+96)=o
*_i64(a,uint32(c)+88)=s
a:p= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[105]))=p
Fn13221(m,c,1)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
return 1
b:b= *_i32(a,uint32(d))
r= *_i64(a,uint32(b)+8)
i= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+96)=i
*_i64(a,uint32(c)+88)=r
j= *_i32(a,uint32(b))
e=j-1
*_i32(a,uint32(b))=e
if e==0{goto d
}
l=int32(*_u8(a,uint32(b)+17))
if l==0{goto a
}
f= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(f))
*_i32(a,uint32(f))=n+1
goto a
d:Fn11458(m,b)
a=m.M
k=m.ExcPending
if k==0{goto a
}
c:return 0
}
func Fn13281(m*base.Module,l0 int32){a:=m.M
var A,c,d,q,B,C,D,E,F,r,s,t,b,e,u,v int32
var G,f,g,w,H,I,J,h,K,i,j,L,x,k,N,O int32
var l,P,y,n,o,Q,z,p int32
A= *(*int32)(unsafe.Add(a,_consts[125]))
c=A+l0*12
d= *_i32(a,uint32(c))
if 4294967293<uint32(d-1){goto a
}
q=int32(*_u8(a,uint32(d)+10))
if q==255{goto a
}
B=q-1
*_u8(a,uint32(d)+10)=uint8(B)
a: *_i32(a,uint32(c))=0
C= *_i32(a,uint32(c)+8)
if l0!=C{goto e
}
f:O= *(*int32)(unsafe.Add(a,_consts[126]))
if O-1==l0{goto g
}
h:return
e:D=m.G0
E=m.G4
if D-E<65536{goto i
}
F=m.G0
m.G0=F-32
r= *(*int32)(unsafe.Add(a,_consts[125]))
s=r+l0*12
t= *_i32(a,uint32(s)+8)
if l0!=t{goto j
}
k: *_i32(a,uint32(s)+8)=l0
N=m.G0
m.G0=N+32
goto f
i:base.Wasm_trap_unreachable()
for{}
j:b=t
l:e=b*12
u=r+e
v= *_i32(a,uint32(u)+8)
*_i32(a,uint32(u)+8)=b
G= *(*int32)(unsafe.Add(a,_consts[125]))
f=G+e
g= *_i32(a,uint32(f))
if 4294967293<uint32(g-1){goto b
}
w=int32(*_u8(a,uint32(g)+10))
if w==255{goto b
}
H=w-1
*_u8(a,uint32(g)+10)=uint8(H)
b: *_i32(a,uint32(f))=0
I= *_i32(a,uint32(f)+8)
if b!=I{goto m
}
n:J= *(*int32)(unsafe.Add(a,_consts[126]))
if J-1==b{goto o
}
p:if v!=l0{b=v
goto l
}
goto k
m:Fn13277(m,b)
a=m.M
goto n
o:h=0
if b==h{k=h
goto c
}
K= *(*int32)(unsafe.Add(a,_consts[125]))
i=b
j=K+e-12
q:L= *_i32(a,uint32(j))
if L!=0{goto r
}
x=i-1
if x!=0{i=x
j=j-12
goto q
}
k=h
c: *(*int32)(unsafe.Add(a,_consts[126]))=k
goto p
r:k=i
goto c
g:l=0
if l0==l{p=l
goto d
}
P= *(*int32)(unsafe.Add(a,_consts[125]))
y=12
n=l0
o=P+l0*y-y
s:Q= *_i32(a,uint32(o))
if Q!=0{goto t
}
z=n-1
if z!=0{n=z
o=o-12
goto s
}
p=l
d: *(*int32)(unsafe.Add(a,_consts[126]))=p
goto h
t:p=n
goto d
}
func Fn13443(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,b,j,k,c,l,e,d,f,n,o,p,q,r,g,h int32
_=o
i=m.G0
b=i-16
m.G0=b
j=Fn11547(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto b
}
c=Fn11462(m,(l3+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(c)+16)=l3
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if l3!=0{goto c
}
d:d=0
*_u8(a,uint32(l3+e))=uint8(d)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=c
f= *_i32(a,uint32(l0))
n= *_i32(a,uint32(f)+16)
o=Fn13433(m,f,n,d,8872586,11,d,1,b,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn13803(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[57]))
if r!=0{goto e
}
g=0
f:h=g
g:m.G0=b+16
return h
a:return 0
b:h= -1
goto g
c:base.MemoryCopy(m,e,l2,l3)
goto d
e:g= -1
goto f
}
func Fn13737(m*base.Module,l0 int32){a:=m.M
var ao,N,ap,O,aq,P,ar,as,Q,at,b,t,c,j,au,R int32
var av,u,v,aw,S,ax,w,x,ay,T,e,U,az,aA,y,z int32
var aB,V,A,B,aC,W,k,h,i,aD,X,aE,C,D,aF,Y int32
var Z,aG,E,F,aH,aa,l,aI,G,aJ,aK,ab,n,ac,aL,aM int32
var o,aN,d,ad,f,p,ae,af,H,aO,ag,aP,ah,aQ,aR,ai int32
var aS,s,aj,aT,ak,aU,q,g,aV,aW,I,J,aX,al,aY,K int32
var L,aZ,am,r,a0,an,a1,a2 int32
var a3 int64
_=aI
Fn13803(m,l0+136)
a=m.M
ao=m.ExcPending
if ao!=0{goto f
}
N=0
*_i32(a,uint32(l0)+144)=N
ap=int32(*_u8(a,uint32(l0)+129))
if ap==N{goto g
}
O= *_i32(a,uint32(l0)+120)
aq= *_i32(a,uint32(O))
P=aq-1
*_i32(a,uint32(O))=P
if P!=0{goto g
}
ar= *_i32(a,uint32(l0)+120)
Fn13802(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto f
}
g:Q=0
*_i32(a,uint32(l0)+128)=Q
at=int32(*_u8(a,uint32(l0)+81))
if at==Q{goto m
}
aM=int32(*_u8(a,uint32(l0)+104))
if aM!=0{goto h
}
o= *_i32(a,uint32(l0)+112)
aN= *_i32(a,uint32(l0)+48)
d= *_i32(a,uint32(aN)+24)
ad= *(*int32)(unsafe.Add(a,_consts[125]))
f=ad+o*12
p= *_i32(a,uint32(f))
if d!=p{goto n
}
o:a0= *_i32(a,uint32(f)+4)
an=a0
p:a1= *(*int32)(unsafe.Add(a,_consts[125]))
a2= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(a1+a2*12)+4)=an+1
h:return
f:return
m:b= *_i32(a,uint32(l0)+88)
t=b+32
c= *_i32(a,uint32(b)+20)
j= *_i32(a,uint32(t))
au= *_i32(a,uint32(b)+8)
R=au&4
if R!=0{goto q
}
if uint32(c)<=uint32(j){goto a
}
ax= *_i32(a,uint32(b)+16)
w=j
x=ax+j<<5+8
r:ay=int32(*_u8(a,uint32(x)))
if ay!=0{e=w
goto i
}
T=w+1
if c!=T{w=T
x=x+32
goto r
}
a:h= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(t))
aD= *_i32(a,uint32(b)+8)
X=aD&4
if X==0{goto s
}
Z=3
if uint32(h)<=uint32(i){n=Z
goto c
}
aG= *_i32(a,uint32(b)+16)
E=i
F=aG+i<<4+8
t:aH=int32(*_u8(a,uint32(F)))
if aH!=0{l=E
goto e
}
aa=E+1
if h!=aa{E=aa
F=F+16
goto t
}
n=Z
c:ac=n
u:if ac!=3{goto h
}
aL=1
*_u8(a,uint32(l0)+81)=uint8(aL)
return
i:if uint32(c)<=uint32(e){goto a
}
U=c-1
if R!=0{goto v
}
if e==U{k=c
goto b
}
aA= *_i32(a,uint32(b)+16)
A=aA+e<<5+40
B=e+1
w:aC=int32(*_u8(a,uint32(A)))
if aC==0{goto x
}
k=B
b: *_i32(a,uint32(t))=k
goto a
q:if uint32(c)<=uint32(j){goto a
}
av= *_i32(a,uint32(b)+16)
u=j
v=av+j<<4+8
y:aw=int32(*_u8(a,uint32(v)))
if aw!=0{e=u
goto i
}
S=u+1
if c!=S{u=S
v=v+16
goto y
}
goto a
z:y=az+e<<4+24
z=e+1
A:aB=int32(*_u8(a,uint32(y)))
if aB==0{goto B
}
k=z
goto b
v:if e==U{k=c
goto b
}
az= *_i32(a,uint32(b)+16)
goto z
B:V=z+1
if V!=c{y=y+16
z=V
goto A
}
k=c
goto b
x:W=B+1
if W!=c{A=A+32
B=W
goto w
}
k=c
goto b
e:aI=base.B2i32(uint32(h)<=uint32(l))
if uint32(h)<=uint32(l){goto C
}
G=2
D:if X!=0{n=G
goto c
}
if uint32(h)<=uint32(l){n=G
goto c
}
aJ= *_i32(a,uint32(b)+16)
aK= *_i32(a,uint32(aJ+l<<5)+24)
if aK!=0{goto E
}
ab=2
F:n=ab
goto c
s:if uint32(h)<=uint32(i){l=i
goto e
}
aE= *_i32(a,uint32(b)+16)
C=i
D=aE+i<<5+8
G:aF=int32(*_u8(a,uint32(D)))
if aF!=0{l=C
goto e
}
Y=C+1
if h!=Y{C=Y
D=D+32
goto G
}
ac=3
goto u
C:G=3
goto D
E:ab=1
goto F
n:ae= *_i32(a,uint32(f)+8)
if o!=ae{goto H
}
s=p
I:if 4294967293<uint32(s-1){goto j
}
aj=int32(*_u8(a,uint32(s)+10))
if aj==255{goto j
}
aT=aj-1
*_u8(a,uint32(s)+10)=uint8(aT)
j:ak=int32(*_u8(a,uint32(d)+10))
if ak!=255{goto J
}
K: *_i32(a,uint32(f))=d
q= *_i32(a,uint32(d)+20)
g= *_i32(a,uint32(d)+32)
aV=int32(*_u8(a,uint32(d)+8))
if aV&4!=0{goto L
}
if uint32(q)<=uint32(g){r=g
goto d
}
aY= *_i32(a,uint32(d)+16)
K=g
L=aY+g<<5+8
M:aZ=int32(*_u8(a,uint32(L)))
if aZ!=0{r=K
goto d
}
am=K+1
if q!=am{K=am
L=L+32
goto M
}
k:r=q
d: *_i32(a,uint32(f)+4)=r
goto o
H:af=ae
N:H=ad+af*12
aO= *_i32(a,uint32(H))
if d==aO{goto O
}
ai= *_i32(a,uint32(H)+8)
if ai!=o{af=ai
goto N
}
Fn13277(m,o)
a=m.M
aS= *_i32(a,uint32(f))
s=aS
goto I
O:if 4294967293<uint32(p-1){goto l
}
ag=int32(*_u8(a,uint32(p)+10))
if ag==255{goto l
}
aP=ag-1
*_u8(a,uint32(p)+10)=uint8(aP)
l:ah=int32(*_u8(a,uint32(d)+10))
if ah!=255{goto P
}
Q:a3= *_i64(a,uint32(H))
*_i64(a,uint32(f))=a3
Fn13277(m,o)
a=m.M
aR= *_i32(a,uint32(f)+4)
an=aR
goto p
P:aQ=ah+1
*_u8(a,uint32(d)+10)=uint8(aQ)
goto Q
J:aU=ak+1
*_u8(a,uint32(d)+10)=uint8(aU)
goto K
L:if uint32(q)<=uint32(g){r=g
goto d
}
aW= *_i32(a,uint32(d)+16)
I=g
J=aW+g<<4+8
R:aX=int32(*_u8(a,uint32(J)))
if aX!=0{r=I
goto d
}
al=I+1
if q!=al{I=al
J=J+16
goto R
}
goto k
goto k
}
func Fn13748(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,h,d,e,i,j,k,l,b,f,n,o,p int32
c= *_i32(a,uint32(l0))
if c==0{goto b
}
b= *_i32(a,uint32(l0)+4)
if uint32(l1)<=uint32(b^-1){goto c
}
Fn13872(m,1,8435332,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(l0)+4)=0
if uint32(l1)<=255{goto d
}
d=l1|4095
*_i32(a,uint32(l0)+8)=d
e=l1&-4096+4096
if uint32(d)<=2097150{goto e
}
k=Fn11462(m,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0))=k
return
d: *_i32(a,uint32(l0)+8)=255
g=Fn11449(m)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l0))=g
return
}
a:return
e:i=Fn11454(m,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0))=i
return
c:f=l1+b
*_i32(a,uint32(l0)+8)=f|4095
n=Fn11464(m,c,f&-4096+4096,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0))=n
return
}
func Fn13807(m*base.Module,l0 int32){a:=m.M
var i,j,k,l,g,d,n,b,c,o,h,p,e,f int32
i=int32(*_u8(a,uint32(l0)+8))
if i==7{goto b
}
g=262
d= *_i32(a,uint32(l0))
n=int32(*_u8(a,uint32(d)+4))
if n&64!=0{goto c
}
b= *_i32(a,uint32(d)+16)
c=Fn11462(m,(b+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto e
}
f:p=0
*_u8(a,uint32(b+h))=uint8(p)
e=c
f=g
a: *_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l0))=e
return
b:j= *_i32(a,uint32(l0))
k=Fn13279(m,j)
a=m.M
l=m.ExcPending
if l==0{e=k
f=775
goto a
}
d:return
c:e=d
f=g
goto a
e:base.MemoryCopy(m,h,d+20,b)
goto f
}
func Fn13829(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,y,g,i,j,z,k,l,A,n,B,c,C int32
var o,D,E,p,F,q,G,r,s,d,H,t,h,e,I,u int32
var f,J,K int64
v=m.G0
b=v-16
m.G0=b
w= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
x=Fn11538(m,w,8391991,b)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x!= -1{goto g
}
h:m.G0=b+16
return
b:return
g:g= *_i32(a,uint32(b)+12)
i=int32(*_u8(a,uint32(g)+8))
if i==10{goto i
}
k=g
l=i
j:if l&255!=8{goto k
}
n=3
B= *_i32(a,uint32(l0)+16)
c=B-56
C= *_i32(a,uint32(k))
f=base.I64_extend_i32_u(int32(uint32(C)>>(uint(n)%32)))
o=0
D=int32(*_u8(a,uint32(c)+8))
if D&4!=0{goto l
}
q= *_i32(a,uint32(c)+16)
G= *_i32(a,uint32(c)+12)
r= *_i32(a,uint32(q+(G|base.I32_wrap_i64(f))<<2))
if r== -1{h=o
goto a
}
s=r
m:d=s+q
K= *_i64(a,uint32(d)+16)
if K!=f{goto c
}
H= *_i32(a,uint32(d)+24)
if H!=0{goto c
}
e=d
d:if e==0{goto e
}
I=int32(*_u8(a,uint32(e)+8))
if I!=1{u=n
goto n
}
e:u=2
n: *_i32(a,uint32(l1)+8)=u
goto h
i:j= *_i32(a,uint32(g))
z=int32(*_u8(a,uint32(j)+16))
k=j+8
l=z
goto j
k:Fn13878(m,8521776,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto e
a:e=h
goto d
l:J=int64(*_u32(a,uint32(c)+20))
if uint64(f)<uint64(J){goto o
}
p:e=0
goto d
o:E= *_i32(a,uint32(c)+16)
p=E+base.I32_wrap_i64(f)<<4
F=int32(*_u8(a,uint32(p)+8))
if F!=0{h=p
goto a
}
goto p
f:h=o
goto a
c:t= *_i32(a,uint32(d)+12)
if t!= -1{s=t
goto m
}
goto f
goto f
}
func Fn13882(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,n,b,o,e,p,q,r,s,t,c,f,u,v int32
var g,h,w,x,d,y,z,A,i,B int32
_=p
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
n= *(*int32)(unsafe.Add(a,_consts[127]))
b=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l1,8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e= *_i32(a,uint32(l1)+24)
if e!=0{goto d
}
e:if b!=0{goto f
}
i= -1
g:B=m.G0
m.G0=B+32
return i
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:p=Fn13298(m,28089272,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto e
f:Fn12113(m,b,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[8]))
if s!=0{goto h
}
i:c=0
f= *(*int32)(unsafe.Add(a,_consts[57]))
if f==c{d=c
goto b
}
u=int32(*(*uint8)(unsafe.Add(a,_consts[128])))
if u!=0{goto j
}
h=f
k:w=Fn11966(m,h,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=w
b:Fn13624(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn13619(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn11460(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=d
goto g
h:Fn11491(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto i
j:Fn13881(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[57]))
if g==0{d=c
goto b
}
h=g
goto k
}
func Fn14063(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,l,f,g,h,n,c,i,j,k,o,d int32
_=l
b=0
e= *(*int32)(unsafe.Add(a,_consts[129]))
l=base.B2i32(l0<b)
if l0<b{goto c
}
if e<=l0{goto c
}
f= *(*int32)(unsafe.Add(a,_consts[130]))
if f==0{goto d
}
g=f+l0*20
h= *_i32(a,uint32(g))
if 0<=h{c=h
goto b
}
n=int32(*_u8(a,uint32(g)+8))
if n!=1{c=l0
goto b
}
*(*int32)(unsafe.Add(a,_consts[68]))=8
return 0
a:return d
b:if e<=c{d=b
goto a
}
i= *(*int32)(unsafe.Add(a,_consts[130]))
if i==0{d=b
goto a
}
j=i+c*20
k= *_i32(a,uint32(j)+12)
if k==0{d=b
goto a
}
o= *_i32(a,uint32(j)+16)
*_i32(a,uint32(l1))=o
d=k
goto a
c:if l0<b{d=b
goto a
}
c=l0
goto b
d:c=l0
goto b
}
func Fn14172(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,k,l,f,g,n,h,o,p,i,j,q,r int32
b= *_i32(a,uint32(l0)+12)
if b<=l1{goto c
}
d:return l0+l1<<4+16
b:Fn14151(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn14149(m,9722699)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:c=l0+16
d=b
f:e=Fn31610(m,c+d<<4,8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e!=0{goto g
}
l= *_i32(a,uint32(l0)+12)
f=l<<4
g=l0+f
n= *_i32(a,uint32(g))
if 38347922<=n{goto b
}
h=Fn31622(m,g,f+c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if h!=0{goto h
}
i= *_i32(a,uint32(l0)+12)
j=i+1
*_i32(a,uint32(l0)+12)=j
if i<l1{d=j
goto f
}
goto d
a:return 0
g:if e== -2{goto e
}
goto b
h:if h!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14225(m*base.Module,l0 int32){a:=m.M
var h,i,e,q,b,j,k,f,l,r,s,d,n,t,u,v int32
var w,o,x,y,z,A,B,C,D,g,p,E,F,G,H int32
var c int64
h= *_i32(a,uint32(l0)+28)
if h!=0{i=h
e=0
for{q= *_i32(a,uint32(l0)+24)
b= *_i32(a,uint32(q+e<<2))
j= *_i32(a,uint32(b)+8)
k=1
*_i32(a,uint32(b)+8)=j-k
if j<=k{f=28158248
for{l= *_i32(a,uint32(f))
if l!=b{f=l
continue
}
break
break
}
r= *_i32(a,uint32(b))
*_i32(a,uint32(f))=r
Fn14229(m,b)
a=m.M
s= *_i32(a,uint32(b)+100)
if s!=0{d=4
n=0
for{t= *_i32(a,uint32(b)+96)
u= *_i32(a,uint32(t+d-4))
Fn38023(m,u)
a=m.M
v= *_i32(a,uint32(b)+96)
w= *_i32(a,uint32(v+d))
Fn38023(m,w)
a=m.M
o=n+1
x= *_i32(a,uint32(b)+100)
if uint32(o)<uint32(x){d=d+12
n=o
continue
}
break
break
}
}else{}
y= *_i32(a,uint32(b)+96)
Fn38023(m,y)
a=m.M
c=0
*_i64(a,uint32(b)+96)=c
z= *_i32(a,uint32(b)+104)
Fn38023(m,z)
a=m.M
*_i32(a,uint32(b)+104)=0
A= *_i32(a,uint32(b)+112)
Fn38023(m,A)
a=m.M
*_i64(a,uint32(b)+128)=c
*_i64(a,uint32(b)+120)=c
*_i64(a,uint32(b)+112)=c
B= *_i32(a,uint32(b)+64)
Fn38023(m,B)
a=m.M
*_i64(a,uint32(b)+64)=c
C= *_i32(a,uint32(b)+4)
Fn38023(m,C)
a=m.M
Fn38023(m,b)
a=m.M
D= *_i32(a,uint32(l0)+28)
g=D
}else{g=i
}
p=e+1
if uint32(p)<uint32(g){i=g
e=p
continue
}
break
break
}
}else{}
E= *_i32(a,uint32(l0)+24)
Fn38023(m,E)
a=m.M
F= *_i32(a,uint32(l0)+4)
Fn38023(m,F)
a=m.M
G= *_i32(a,uint32(l0)+8)
Fn38023(m,G)
a=m.M
H= *_i32(a,uint32(l0)+12)
Fn38023(m,H)
a=m.M
Fn38023(m,l0)
a=m.M
return
}
func Fn14274(m*base.Module,l0 int32){a:=m.M
var c,i,j,k,l,n,d,b,e,f,g,h int32
_=i
c=int32(*(*uint8)(unsafe.Add(a,_consts[131])))
if l0==45{goto b
}
if c&1==0{goto c
}
d= *(*int32)(unsafe.Add(a,_consts[133]))
if 9999<d{g=99999
goto d
}
b=d
e:e=0
if e<b{goto f
}
f=e
g:g=l0+f*10-48
d: *(*int32)(unsafe.Add(a,_consts[133]))=g
a:h=1
*(*uint8)(unsafe.Add(a,_consts[131]))=uint8(h)
*(*uint8)(unsafe.Add(a,_consts[134]))=uint8(h)
return
b:if c&1==0{*(*int32)(unsafe.Add(a,_consts[133]))= -1
l=1
*(*uint8)(unsafe.Add(a,_consts[132]))=uint8(l)
goto a
}
i=28158534
j=int32(*(*uint8)(unsafe.Add(a,_consts[132])))
k=j^1
*(*uint8)(unsafe.Add(a,_consts[132]))=uint8(k)
goto a
c:n=0
*(*uint8)(unsafe.Add(a,_consts[132]))=uint8(n)
b= -1
goto e
f:f=b
goto g
}
func Fn14466(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,g,h,b,i,f,d,j,k,l,n,c int32
e= *_i32(a,uint32(l0)+uint32(_consts[135]))
g= *_i32(a,uint32(e))
h= *_i32(a,uint32(g))
b=m.T0[h].(func(*base.Module,int32,int32)int32)(m,e,324)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
f=0
base.MemoryFill(m,b+4,f,int32(316))
*_i32(a,uint32(b)+296)=l2
*_i64(a,uint32(b)+288)=4294967297
*_i32(a,uint32(b)+320)=l0
*_i32(a,uint32(b))=f
*_i32(a,uint32(b)+20)=5
d= *_i32(a,uint32(l0)+uint32(_consts[135]))
*_i32(a,uint32(b)+8)=d
j= *_i32(a,uint32(d))
k= *_i32(a,uint32(j))
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,d,20)
a=m.M
n=m.ExcPending
if n==0{*_i32(a,uint32(b)+284)=0
*_i32(a,uint32(b)+12)=l
c=b+304
*_i32(a,uint32(c)+12)=10127
*_i32(a,uint32(c)+4)=10128
*_i32(a,uint32(c)+8)=10129
*_i32(a,uint32(c))=l1
*_i32(a,uint32(b)+300)=1
return b
}
a:return 0
}
func Fn14506(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,c,g,b,h,k,l,n,d,o,i,j,p,q int32
e= *_i32(a,uint32(l0)+12)
f=e+1
c= *_i32(a,uint32(l0)+8)
if uint32(f)<uint32(c){goto a
}
if c!=0{goto b
}
g=256
c:b=g
d:if uint32(b)<=uint32(f){b=b<<1
goto d
}
h= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(h))
n= *_i32(a,uint32(l)+4)
d=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,h,k,b<<2)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
if d==0{goto a
}
i= *_i32(a,uint32(l0)+8)
j=(b-i)<<2
if j!=0{goto f
}
g: *_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(l0)+8)=b
a:p= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(p+e<<2))=l1
q= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=q+1
return
b:g=c
goto c
e:return
f:base.MemoryFill(m,d+i<<2,int32(0),j)
goto g
}
func Fn14526(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,w,h,i,x,c,d,y,z,A,j,k,B,l int32
var b,C,D,E,F,n,G,e,f,H,I,J,o,p,K,q int32
var g,r,L,s,N int32
t=m.G0
u=m.G4
if t-u<65536{goto d
}
v=m.G0
m.G0=v-32
if l1==0{goto e
}
w= *_i32(a,uint32(l1)+44)
h=base.B2i32(w==4)
f:if h==0{goto a
}
i= *_i32(a,uint32(l1)+36)
x= *_i32(a,uint32(l1)+40)
if uint32(i)<uint32(x){goto g
}
h:l= *_i32(a,uint32(l1)+12)
if l==0{goto a
}
b=l
i:C=m.G0
D=m.G4
if C-D<65536{goto j
}
E=m.G0
m.G0=E-32
F=Fn14579(m,b)
a=m.M
if F==0{goto b
}
n= *_i32(a,uint32(b)+36)
G= *_i32(a,uint32(b)+40)
if uint32(n)<uint32(G){goto k
}
c:q= *_i32(a,uint32(b)+12)
if q==0{goto b
}
g=q
l:Fn14526(m,l0,g)
a=m.M
r= *_i32(a,uint32(g)+8)
if r!=0{g=r
goto l
}
b:L=m.G0
m.G0=L+32
s= *_i32(a,uint32(b)+8)
if s!=0{b=s
goto i
}
a:N=m.G0
m.G0=N+32
return
d:base.Wasm_trap_unreachable()
for{}
e:h=0
goto f
g:c=i
m:d= *_i32(a,uint32(l0)+uint32(_consts[136]))
if 126<d{goto a
}
y= *_i32(a,uint32(l0)+68)
z= *_i32(a,uint32(y)+84)
A=int32(*_u8(a,uint32(z+c)))
j=1
*_i32(a,uint32(l0)+uint32(_consts[136]))=d+j
*_u8(a,uint32(d+(l0+6464)))=uint8(A)
k=c+j
B= *_i32(a,uint32(l1)+40)
if uint32(k)<uint32(B){c=k
goto m
}
goto h
j:base.Wasm_trap_unreachable()
for{}
k:e=n
n:f= *_i32(a,uint32(l0)+uint32(_consts[136]))
if 126<f{goto b
}
H= *_i32(a,uint32(l0)+68)
I= *_i32(a,uint32(H)+84)
J=int32(*_u8(a,uint32(I+e)))
o=1
*_i32(a,uint32(l0)+uint32(_consts[136]))=f+o
*_u8(a,uint32(f+(l0+6464)))=uint8(J)
p=e+o
K= *_i32(a,uint32(b)+40)
if uint32(p)<uint32(K){e=p
goto n
}
goto c
goto c
}
func Fn14665(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,r,s,ao,t,u,c,d,v,w,ap,aq,ar,x,y,z int32
var A,h,B,as,i,at,au,C,D,av,aw,E,F,e,G,H int32
var ax,ay,az,I,J,K,L,j,N,aA,k,aB,aC,O,P,aD int32
var aE,Q,R,f,S,T,aF,aG,aH,U,V,W,X,l,Y,aI int32
var n,aJ,aK,Z,aa,aL,aM,ab,ac,g,ad,ae,aN,aO,aP,af int32
var ag,ah,ai,o,aj,aQ,p,aR,aS,ak,al,aT,aU,am,an,b int32
var aV int32
q=598
if l2==0{b=q
goto a
}
r= *_i32(a,uint32(l2)+24)
if r==0{b=q
goto a
}
s=int32(*_i8(a,uint32(r)))
if uint32(s)<=127{goto c
}
u=0
d:if u!=0{goto b
}
c=555
d= *_i32(a,uint32(l2)+24)
if d==0{b=c
goto a
}
v=8808122
w=int32(*_i8(a,uint32(d)))
ap=Fn14713(m,w)
a=m.M
aq=int32(*(*int8)(unsafe.Add(a,_consts[137])))
ar=Fn14713(m,aq)
a=m.M
if ap==ar{goto e
}
C=d
D=v
f:av=int32(*_i8(a,uint32(C)))
aw=int32(*_i8(a,uint32(D)))
if aw<av{goto g
}
E= -1
h:F=E
i:if F==0{goto b
}
e= *_i32(a,uint32(l2)+24)
if e==0{b=c
goto a
}
G=8866373
H=int32(*_i8(a,uint32(e)))
ax=Fn14713(m,H)
a=m.M
ay=int32(*(*int8)(unsafe.Add(a,_consts[138])))
az=Fn14713(m,ay)
a=m.M
if ax==az{goto j
}
O=e
P=G
k:aD=int32(*_i8(a,uint32(O)))
aE=int32(*_i8(a,uint32(P)))
if aE<aD{goto l
}
Q= -1
m:R=Q
n:if R==0{goto b
}
f= *_i32(a,uint32(l2)+24)
if f==0{b=c
goto a
}
S=8485787
T=int32(*_i8(a,uint32(f)))
aF=Fn14713(m,T)
a=m.M
aG=int32(*(*int8)(unsafe.Add(a,_consts[139])))
aH=Fn14713(m,aG)
a=m.M
if aF==aH{goto o
}
Z=f
aa=S
p:aL=int32(*_i8(a,uint32(Z)))
aM=int32(*_i8(a,uint32(aa)))
if aM<aL{goto q
}
ab= -1
r:ac=ab
s:if ac==0{goto b
}
g= *_i32(a,uint32(l2)+24)
if g==0{b=c
goto a
}
ad=8689801
ae=int32(*_i8(a,uint32(g)))
aN=Fn14713(m,ae)
a=m.M
aO=int32(*(*int8)(unsafe.Add(a,_consts[140])))
aP=Fn14713(m,aO)
a=m.M
if aN==aP{goto t
}
ak=g
al=ad
u:aT=int32(*_i8(a,uint32(ak)))
aU=int32(*_i8(a,uint32(al)))
if aU<aT{goto v
}
am= -1
w:an=am
x:if an==0{goto b
}
b=c
a:Fn14611(m,l0,l1,l2,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto y
}
b:return
c:ao= *_i32(a,uint32(s<<2)+uint32(_consts[141]))
t=1
u=int32(uint32(ao)>>(uint(t)%32))&t
goto d
e:x=d
y=v
z=w
z:if z&255==0{goto A
}
A=1
h=x+A
B=int32(*_i8(a,uint32(h)))
as=Fn14713(m,B)
a=m.M
i=y+A
at=int32(*_i8(a,uint32(i)))
au=Fn14713(m,at)
a=m.M
if as==au{x=h
y=i
z=B
goto z
}
C=h
D=i
goto f
A:F=0
goto i
g:E=1
goto h
j:I=e
J=G
K=H
B:if K&255==0{goto C
}
L=1
j=I+L
N=int32(*_i8(a,uint32(j)))
aA=Fn14713(m,N)
a=m.M
k=J+L
aB=int32(*_i8(a,uint32(k)))
aC=Fn14713(m,aB)
a=m.M
if aA==aC{I=j
J=k
K=N
goto B
}
O=j
P=k
goto k
C:R=0
goto n
l:Q=1
goto m
o:U=f
V=S
W=T
D:if W&255==0{goto E
}
X=1
l=U+X
Y=int32(*_i8(a,uint32(l)))
aI=Fn14713(m,Y)
a=m.M
n=V+X
aJ=int32(*_i8(a,uint32(n)))
aK=Fn14713(m,aJ)
a=m.M
if aI==aK{U=l
V=n
W=Y
goto D
}
Z=l
aa=n
goto p
E:ac=0
goto s
q:ab=1
goto r
t:af=g
ag=ad
ah=ae
F:if ah&255==0{goto G
}
ai=1
o=af+ai
aj=int32(*_i8(a,uint32(o)))
aQ=Fn14713(m,aj)
a=m.M
p=ag+ai
aR=int32(*_i8(a,uint32(p)))
aS=Fn14713(m,aR)
a=m.M
if aQ==aS{af=o
ag=p
ah=aj
goto F
}
ak=o
al=p
goto u
G:an=0
goto x
v:am=1
goto w
y:return
}
func Fn15011(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,bE,bF,f,bG,s,bH,g,h,bI,t,u,U,V,W,v int32
var X,Y,Z,aa,ab,w,c,bJ,ac,bK,ad,bL,ae,bM,af,bN int32
var ag,bO,ah,bP,ai,bQ,aj,bR,ak,bS,al,bT,am,bU,an,bV int32
var ao,bW,ap,bX,aq,bY,x,ar,as,at,o,p,au,y,i,av int32
var aw,ax,ay,b,az,aA,aB,bZ,aC,b0,aD,b1,aE,b2,aF,b3 int32
var aG,b4,aH,b5,aI,b6,aJ,b7,aK,b8,aL,b9,aM,ca,aN,cb int32
var aO,cc,aP,cd,aQ,aR,ce,q,z,aS,aT,r,A,l,B,C int32
var aU,aV,aW,D,aX,aY,aZ,E,a0,a1,cf,F,a2,a3,a4,a5 int32
var G,H,a6,j,a7,a8,cg,a9,ch,ba,ci,bb,cj,I,bc,bd int32
var be,n,J,bf,ck,bg,bh,K,bi,bj,bk,L,bl,bm,cl,N int32
var bn,bo,bp,bq,O,P,br,k,bs,bt,cm,bu,cn,bv,co,bw int32
var cp,Q,bx,by,bz,R,S,bA,cq,cr,bB,bC,bD,T,cs,ct int32
var cu,d int32
e= -2
if l0==0{d=e
goto a
}
bE= *_i32(a,uint32(l0)+32)
if bE==0{d=e
goto a
}
bF= *_i32(a,uint32(l0)+36)
if bF==0{d=e
goto a
}
f= *_i32(a,uint32(l0)+28)
if f==0{d=e
goto a
}
bG= *_i32(a,uint32(f))
if bG!=l0{d=e
goto a
}
s= *_i32(a,uint32(f)+4)
if 31<uint32(s-16180){d=e
goto a
}
bH= *_i32(a,uint32(f)+12)
if bH!=0{goto g
}
if s!=16190{goto h
}
i:g=1
h=0
if l2==g{goto j
}
if l1!=0{goto k
}
bD=1
l:T=bD
c:cs= *_i32(a,uint32(f)+28)
if T!=cs{d= -3
goto a
}
h:ct=Fn15009(m,l0,l1+l2,l2)
a=m.M
cu=m.ExcPending
if cu!=0{goto m
}
if ct!=0{goto n
}
*_i32(a,uint32(f)+16)=1
d=0
a:return d
g:if s==16190{goto i
}
d=e
goto a
j:bI=int32(*_u8(a,uint32(l1)))
t=g+bI
if 65520<uint32(t){goto o
}
u=t
p:U=u+h
V=U<<16
if 65520<uint32(U){goto q
}
W=V
r:T=W|u
goto c
o:u=t-65521
goto p
q:W=V+983040
goto r
k:if 16<=uint32(l2){goto s
}
if l2==0{n=g
J=h
goto d
}
aV=l2&3
if aV==0{goto t
}
aW=l2
D=l1
aX=g
aY=h
aZ=aV
u:E=1
a0=D+E
a1=aW-E
cf=int32(*_u8(a,uint32(D)))
F=aX+cf
a2=F+aY
a3=aZ-E
if a3!=0{aW=a1
D=a0
aX=F
aY=a2
aZ=a3
goto u
}
a4=a1
a5=a0
G=F
H=a2
v:if uint32(l2)<4{n=G
J=H
goto d
}
a6=a4
j=a5
a7=G
a8=H
w:cg=int32(*_u8(a,uint32(j)))
a9=a7+cg
ch=int32(*_u8(a,uint32(j+1)))
ba=a9+ch
ci=int32(*_u8(a,uint32(j+2)))
bb=ba+ci
cj=int32(*_u8(a,uint32(j+3)))
I=bb+cj
bc=I+(bb+(ba+(a8+a9)))
bd=4
be=a6-bd
if be!=0{a6=be
j=j+bd
a7=I
a8=bc
goto w
}
n=I
J=bc
d:bf=65521
ck=base.I32_rem_u_s(J,bf)
if 65520<uint32(n){goto x
}
bg=n
y:T=ck<<16|bg
goto c
e:bD=bC<<16|bB
goto l
b:bA=65521
cq=base.I32_rem_u_s(S,bA)
cr=base.I32_rem_u_s(R,bA)
bB=cr
bC=cq
goto e
f:if uint32(l)<4{R=O
S=P
goto b
}
br=bp
k=bq
bs=O
bt=P
z:cm=int32(*_u8(a,uint32(k)))
bu=bs+cm
cn=int32(*_u8(a,uint32(k+1)))
bv=bu+cn
co=int32(*_u8(a,uint32(k+2)))
bw=bv+co
cp=int32(*_u8(a,uint32(k+3)))
Q=bw+cp
bx=Q+(bw+(bv+(bt+bu)))
by=4
bz=br-by
if bz!=0{br=bz
k=k+by
bs=Q
bt=bx
goto z
}
R=Q
S=bx
goto b
A:bh=l
K=A
bi=B
bj=C
bk=aU
B:L=1
bl=K+L
bm=bh-L
cl=int32(*_u8(a,uint32(K)))
N=bi+cl
bn=N+bj
bo=bk-L
if bo!=0{bh=bm
K=bl
bi=N
bj=bn
bk=bo
goto B
}
bp=bm
bq=bl
O=N
P=bn
goto f
s:if 5552<=uint32(l2){goto C
}
av=l1
aw=l2
ax=g
ay=h
D:b=av
az=aw
aA=ax
aB=ay
E:bZ=int32(*_u8(a,uint32(b)))
aC=aA+bZ
b0=int32(*_u8(a,uint32(b+1)))
aD=aC+b0
b1=int32(*_u8(a,uint32(b+2)))
aE=aD+b1
b2=int32(*_u8(a,uint32(b+3)))
aF=aE+b2
b3=int32(*_u8(a,uint32(b+4)))
aG=aF+b3
b4=int32(*_u8(a,uint32(b+5)))
aH=aG+b4
b5=int32(*_u8(a,uint32(b+6)))
aI=aH+b5
b6=int32(*_u8(a,uint32(b+7)))
aJ=aI+b6
b7=int32(*_u8(a,uint32(b+8)))
aK=aJ+b7
b8=int32(*_u8(a,uint32(b+9)))
aL=aK+b8
b9=int32(*_u8(a,uint32(b+10)))
aM=aL+b9
ca=int32(*_u8(a,uint32(b+11)))
aN=aM+ca
cb=int32(*_u8(a,uint32(b+12)))
aO=aN+cb
cc=int32(*_u8(a,uint32(b+13)))
aP=aO+cc
cd=int32(*_u8(a,uint32(b+14)))
aQ=aP+cd
aR=15
ce=int32(*_u8(a,uint32(b+aR)))
q=aQ+ce
z=aC+aB+aD+aE+aF+aG+aH+aI+aJ+aK+aL+aM+aN+aO+aP+aQ+q
aS=16
aT=b+aS
r=az-aS
if uint32(aR)<uint32(r){b=aT
az=r
aA=q
aB=z
goto E
}
if r==0{R=q
S=z
goto b
}
A=aT
l=r
B=q
C=z
F:aU=l&3
if aU!=0{goto A
}
bp=l
bq=A
O=B
P=C
goto f
C:v=l1
X=l2
Y=g
Z=h
G:aa=Y
ab=Z
w=0
H:c=v+w
bJ=int32(*_u8(a,uint32(c)))
ac=aa+bJ
bK=int32(*_u8(a,uint32(c+1)))
ad=ac+bK
bL=int32(*_u8(a,uint32(c+2)))
ae=ad+bL
bM=int32(*_u8(a,uint32(c+3)))
af=ae+bM
bN=int32(*_u8(a,uint32(c+4)))
ag=af+bN
bO=int32(*_u8(a,uint32(c+5)))
ah=ag+bO
bP=int32(*_u8(a,uint32(c+6)))
ai=ah+bP
bQ=int32(*_u8(a,uint32(c+7)))
aj=ai+bQ
bR=int32(*_u8(a,uint32(c+8)))
ak=aj+bR
bS=int32(*_u8(a,uint32(c+9)))
al=ak+bS
bT=int32(*_u8(a,uint32(c+10)))
am=al+bT
bU=int32(*_u8(a,uint32(c+11)))
an=am+bU
bV=int32(*_u8(a,uint32(c+12)))
ao=an+bV
bW=int32(*_u8(a,uint32(c+13)))
ap=ao+bW
bX=int32(*_u8(a,uint32(c+14)))
aq=ap+bX
bY=int32(*_u8(a,uint32(c+15)))
x=aq+bY
ar=ac+ab+ad+ae+af+ag+ah+ai+aj+ak+al+am+an+ao+ap+aq+x
as=w+16
if as!=5552{aa=x
ab=ar
w=as
goto H
}
at=65521
o=base.I32_rem_u_s(ar,at)
p=base.I32_rem_u_s(x,at)
au=5552
y=v+au
i=X-au
if 5551<uint32(i){v=y
X=i
Y=p
Z=o
goto G
}
if i==0{bB=p
bC=o
goto e
}
if uint32(i)<16{A=y
l=i
B=p
C=o
goto F
}
av=y
aw=i
ax=p
ay=o
goto D
t:a4=l2
a5=l1
G=g
H=h
goto v
x:bg=n-bf
goto y
m:return 0
n: *_i32(a,uint32(f)+4)=16210
return-4
}
func Fn15061(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,d,b,l,e,n,o,p,f,q,r,s,g,t int32
var u,v,w,x,y,z,h,c,A int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
d= -2
if l0==0{c=d
goto a
}
b= *_i32(a,uint32(l0)+32)
if b==0{c=d
goto a
}
l= *_i32(a,uint32(b))
if l!=l0{c=d
goto a
}
e= *_i32(a,uint32(b)+16)
if e!=0{goto e
}
f:f= *_i32(a,uint32(b)+20)
if f!=0{goto g
}
h:g= *_i32(a,uint32(b)+24)
if g!=0{goto i
}
c:w= *_i32(a,uint32(l0)+44)
x= *_i32(a,uint32(l0)+32)
y= *_i32(a,uint32(l0)+40)
m.T0[y].(func(*base.Module,int32,int32))(m,w,x)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
h=0
*_i32(a,uint32(l0)+32)=h
c=h
a:A=m.G0
m.G0=A+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:n= *_i32(a,uint32(l0)+44)
o= *_i32(a,uint32(l0)+40)
m.T0[o].(func(*base.Module,int32,int32))(m,n,e)
a=m.M
p=m.ExcPending
if p==0{goto f
}
b:return 0
g:q= *_i32(a,uint32(l0)+44)
r= *_i32(a,uint32(l0)+40)
m.T0[r].(func(*base.Module,int32,int32))(m,q,f)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto h
i:t= *_i32(a,uint32(l0)+44)
u= *_i32(a,uint32(l0)+40)
m.T0[u].(func(*base.Module,int32,int32))(m,t,g)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto c
goto c
}
func Fn15100(m*base.Module,l0 int32,l1 int32)int32{j:=m.M
var k,d,e,b,l,n,c,f,o,p,a,g,h,i,q int32
k= *(*int32)(unsafe.Add(j,uint32(l0)+24))
d=base.I32_rotl(k,int32(15))
e=k^15104
b=0
for{l=l1+b
n=int32(*(*uint8)(unsafe.Add(j,uint32(l))))
if n==0{a=d
g=e
break
}
c=(e+n)*9
f=base.I32_rotl(c+d,int32(7))*5
if b== -2{a=f
g=c
break
}
o=int32(*(*uint8)(unsafe.Add(j,uint32(l+1))))
if o==0{a=f
g=c
break
}
p=(c+o)*9
d=base.I32_rotl(p+f,int32(7))*5
e=p
b=b+2
continue
break
}
h=a^g+base.I32_rotl(a,int32(14))
i=h^a+base.I32_rotl(h,int32(26))
q=i^h+base.I32_rotl(i,int32(5))
return q^i+base.I32_rotl(q,int32(24))| -2147483648
}
func Fn15382(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,d,h,i,j,k,l,n,e int32
var c int64
f= *(*int32)(unsafe.Add(a,_consts[6]))
b=m.T0[f].(func(*base.Module,int32)int32)(m,60)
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
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i32(a,uint32(b)+8)=24056016
*_i32(a,uint32(b)+4)=3
if l0!=0{goto d
}
e:i= *(*int32)(unsafe.Add(a,_consts[142]))
if i==0{goto f
}
j= *(*int32)(unsafe.Add(a,_consts[143]))
if j==0{goto g
}
k= *(*int32)(unsafe.Add(a,_consts[143]))
m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return b
h:Fn15359(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
goto c
d:d=Fn15578(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+40)=d
if d==0{goto h
}
goto e
f:return b
g:return b
}
func Fn15531(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,c,b,j,k,l,e,n,g,h,o,p,q,r,f int32
_=j
d=0
i=m.G0
c=i-16
m.G0=c
if l0==d{goto b
}
if l1==0{goto c
}
l=int32(*_u8(a,uint32(l0)+28))
if l&2!=0{goto d
}
g=d
h=d
e: *_i32(a,uint32(l0)+36)=1
*_i32(a,uint32(l0)+32)=l1
o= *_i32(a,uint32(l1)+68)
Fn15180(m,o,10366,l0)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
q=int32(*_u8(a,uint32(l0)+28))
if q&2!=0{goto g
}
h:r= *_i32(a,uint32(l0)+36)
f=r
a:m.G0=c+16
return f
b:f=0
goto a
c:b=0
*_i32(a,uint32(c))=b
j=Fn15486(m,l0,b,521,2,b,b,b,b,9776118,c)
a=m.M
k=m.ExcPending
if k==0{f=b
goto a
}
f:return 0
d:e= *_i32(a,uint32(l0))
n= *_i32(a,uint32(e)+36)
*_i32(a,uint32(e)+36)=0
g=e
h=n
goto e
g: *_i32(a,uint32(g)+36)=h
goto h
}
func Fn15536(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aH,k,aI,b,l,K,i,e,L,N,O,P,Q,R,n,S int32
var T,o,U,V,p,W,X,Y,Z,q,r,s,t,aa,ab,u int32
var ac,ad,ae,c,af,v,ag,aJ,aK,aL,aM,aN,aO,ah,w,x int32
var ai,aP,f,aj,j,g,ak,al,am,an,ao,ap,y,aq,ar,z int32
var as,at,A,au,av,aw,ax,B,C,D,E,ay,az,F,aA,aB int32
var aC,d,aD,G,aE,aQ,aR,aS,aT,aU,aV,aF,H,I,aG,aW int32
var h,J,aX,aY int32
_=aX
aH=m.G0
k=aH-16
m.G0=k
if l0==0{goto c
}
aI= *_i32(a,uint32(l0)+48)
if aI!=3{goto c
}
b= *_i32(a,uint32(l0)+40)
if b==0{goto c
}
l= *_i32(a,uint32(l0)+32)
if l==0{goto h
}
K= *_i32(a,uint32(l)+44)
if K==0{goto h
}
i= *_i32(a,uint32(K)+36)
if i!=0{goto l
}
m:aj= *_i32(a,uint32(l)+48)
if aj==0{goto i
}
j= *_i32(a,uint32(aj)+36)
if j==0{goto i
}
g=0
if j==g{h=g
goto a
}
if b==0{h=g
goto a
}
ak= *_i32(a,uint32(j)+4)
if ak==0{h=g
goto a
}
al= *_i32(a,uint32(j)+16)
am=base.I32_rotl(al,int32(15))
an=al^15104
ao=int32(*_u8(a,uint32(b)))
if ao!=0{goto n
}
A=an
au=am
o:av= *_i32(a,uint32(j))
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
if aC==0{h=g
goto a
}
d=aB
aD=aC
G=0
p:if aD!=az|-2147483648{goto d
}
aE= *_i32(a,uint32(d)+4)
aQ= *_i32(a,uint32(j)+12)
if aQ==0{goto e
}
if b!=aE{goto e
}
aR= *_i32(a,uint32(d)+8)
if aR!=0{goto e
}
aS= *_i32(a,uint32(d)+12)
if aS==0{goto j
}
e:aT=Fn37990(m,aE,b)
a=m.M
if aT!=0{goto d
}
aU= *_i32(a,uint32(d)+8)
if aU!=0{goto d
}
aV= *_i32(a,uint32(d)+12)
if aV==0{goto j
}
d:aF=G+(aA+1)
if aF&F!=0{goto q
}
H=av
r:I= *_i32(a,uint32(H))
if I==0{h=g
goto a
}
aG=G+1
if uint32(aG)<=uint32((aF-I)&F){d=H
aD=I
G=aG
goto p
}
h=g
a:if h!=0{goto c
}
i: *_i64(a,uint32(k)+4)=0
*_i32(a,uint32(k))=b
J=0
aX=Fn15486(m,l1,l,537,2,b,J,J,J,9766266,k)
a=m.M
aY=m.ExcPending
if aY!=0{goto s
}
h: *_i32(a,uint32(l1)+36)=0
c:m.G0=k+16
return
l:e=0
if i==e{f=e
goto b
}
if b==0{f=e
goto b
}
L= *_i32(a,uint32(i)+4)
if L==0{f=e
goto b
}
N= *_i32(a,uint32(i)+16)
O=base.I32_rotl(N,int32(15))
P=N^15104
Q=int32(*_u8(a,uint32(b)))
if Q!=0{goto t
}
p=P
W=O
u:X= *_i32(a,uint32(i))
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
if ae==0{f=e
goto b
}
c=ad
af=ae
v=0
v:if af!=ab|-2147483648{goto f
}
ag= *_i32(a,uint32(c)+4)
aJ= *_i32(a,uint32(i)+12)
if aJ==0{goto g
}
if b!=ag{goto g
}
aK= *_i32(a,uint32(c)+8)
if aK!=0{goto g
}
aL= *_i32(a,uint32(c)+12)
if aL==0{goto k
}
g:aM=Fn37990(m,ag,b)
a=m.M
if aM!=0{goto f
}
aN= *_i32(a,uint32(c)+8)
if aN!=0{goto f
}
aO= *_i32(a,uint32(c)+12)
if aO==0{goto k
}
f:ah=v+(ac+1)
if ah&u!=0{goto w
}
w=X
x:x= *_i32(a,uint32(w))
if x==0{f=e
goto b
}
ai=v+1
if uint32(ai)<=uint32((ah-x)&u){c=w
af=x
v=ai
goto v
}
f=e
b:if f!=0{goto c
}
goto m
t:R=Q
n=b+1
S=P
T=O
y:o=(S+R&255)*9
U=base.I32_rotl(o+T,int32(7))*5
V=int32(*_u8(a,uint32(n)))
if V!=0{R=V
n=n+1
S=o
T=U
goto y
}
p=o
W=U
goto u
z:aP= *_i32(a,uint32(c)+16)
f=aP
goto b
k:goto z
w:w=c+20
goto x
n:ap=ao
y=b+1
aq=an
ar=am
A:z=(aq+ap&255)*9
as=base.I32_rotl(z+ar,int32(7))*5
at=int32(*_u8(a,uint32(y)))
if at!=0{ap=at
y=y+1
aq=z
ar=as
goto A
}
A=z
au=as
goto o
B:aW= *_i32(a,uint32(d)+16)
h=aW
goto a
j:goto B
q:H=d+20
goto r
s:return
}
func Fn15587(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,d,f,g,h,l,a,i,c,j,n,k int32
e=0
if l0==e{goto a
}
if l1==0{goto a
}
d=Fn37997(m,l1)
b=m.M
if d<=0{goto c
}
f=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if f==0{goto a
}
g=0
if g<d{goto d
}
h=g
e:l=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
a=l0
i=f
f:if i&255!=l{goto b
}
if a==l1{goto g
}
c=0
h:j=int32(*(*uint8)(unsafe.Add(b,uint32(a+c))))
n=int32(*(*uint8)(unsafe.Add(b,uint32(l1+c))))
if j!=n{goto b
}
if c==h-1{goto i
}
if j!=0{c=c+1
goto h
}
return a
a:return e
c:return l0
d:h=d
goto e
b:k=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if k!=0{a=a+1
i=k
goto f
}
goto a
g:return a
i:return a
}
func Fn15719(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,n,d,g,o,p,h,q,e,r,i,j,k,s,l,t int32
var f,u,b int32
c=0
n=m.G0
d=n-16
m.G0=d
if l0==c{b=c
goto b
}
g= *_i32(a,uint32(l0)+64)
if g==0{b=c
goto b
}
o=Fn15405(m,g,l1,d+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<0{goto d
}
i= *_i32(a,uint32(d)+12)
if i==0{b=c
goto b
}
j= *_i32(a,uint32(i)+8)
if j==0{b=c
goto b
}
k=Fn15578(m,j)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if k!=0{b=k
goto b
}
l= *_i32(a,uint32(l0)+20)
if l!=0{goto e
}
f=0
Fn15147(m,f,f,f,1,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
b=0
b:m.G0=d+16
return b
a:return 0
d:h= *_i32(a,uint32(l0)+20)
if h!=0{goto f
}
e=0
Fn15147(m,e,e,e,1,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
f:Fn15273(m,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto c
e:Fn15273(m,l)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto c
goto c
}
func Fn15836(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,c,e,b,j,k,s,l,f,t,n,d,u,v,w,x int32
var o,y,g,h,p,z,A,B,C,q,r int32
i=0
c= *_i32(a,uint32(l0)+60)
e= *_i32(a,uint32(c)+4)
if e==i{goto c
}
if e!=0{goto g
}
h:d=0
b: *_i32(a,uint32(c)+4)=d
if d==0{goto c
}
if l1==0{r= -1
goto d
}
u= *_i32(a,uint32(c))
v= *_i32(a,uint32(u)+8)
w= *_i32(a,uint32(d)+8)
Fn15828(m,l0,26,v,w,0)
a=m.M
x=m.ExcPending
if x!=0{goto e
}
return-1
d:return r
c:o= *_i32(a,uint32(c)+8)
if 0<o{goto i
}
j:r=0
goto d
g:b=e
k:j= *_i32(a,uint32(b)+4)
if 20<uint32(j){d=b
goto b
}
k=int32(1)<<(uint(j)%32)
if k&1573248!=0{goto a
}
if k&24==0{d=b
goto b
}
s=int32(*_u8(a,uint32(l0)+28))
if s&4!=0{goto a
}
l= *_i32(a,uint32(b)+40)
if l==0{goto a
}
f=l
l:t=int32(*_u8(a,uint32(f)))
switch t{case 0:goto a
default:d=b
goto b
case 9,10,13,32:goto m
}
n:goto h
a:n= *_i32(a,uint32(b)+24)
if n!=0{b=n
goto k
}
goto n
m:f=f+1
goto l
e:return 0
i:y= *_i32(a,uint32(c)+28)
g=y
h=i
o:p= *_i32(a,uint32(g))
if p!=0{goto p
}
q=h+1
if o!=q{g=g+4
h=q
goto o
}
goto j
p:if l1!=0{goto q
}
f:return h^ -1
q:z= *_i32(a,uint32(p)+8)
A= *_i32(a,uint32(c))
B= *_i32(a,uint32(A)+8)
Fn15828(m,l0,27,z,B,0)
a=m.M
C=m.ExcPending
if C!=0{goto e
}
goto f
goto f
}
func Fn15884(m*base.Module,l0 int32)int32{a:=m.M
var g,b,h,c,i,j,d,k,e,l,n,o,f,p,q,r int32
if l0==0{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[6]))
b=m.T0[g].(func(*base.Module,int32)int32)(m,140)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto c
}
base.MemoryFill(m,b+4,int32(0),int32(136))
*_i32(a,uint32(b))=1
j= *(*int32)(unsafe.Add(a,_consts[6]))
d=m.T0[j].(func(*base.Module,int32)int32)(m,12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d==0{goto d
}
*_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
*_i32(a,uint32(b)+128)=d
f=Fn15095(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+80)=f
q=Fn15102(m,f,l0,-1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+44)=q
return b
b:return 0
a:return 0
c:c=0
Fn15147(m,c,c,c,16,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
d:e=0
Fn15147(m,e,e,e,16,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+128)=0
n= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[n].(func(*base.Module,int32))(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
}
func Fn15935(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var o,c,p,d,q,e,f,a,g,h,r,i,s,t,u,j int32
var v,k,w,l,x,y,z,n int32
o=m.G0
c=o-16
m.G0=c
*(*int32)(unsafe.Add(b,uint32(c)+12))=0
p= *(*int32)(unsafe.Add(b,uint32(l0)))
d= *(*int32)(unsafe.Add(b,uint32(l1)))
if d==1{goto c
}
switch d-1{case 0,3:f=8718872
goto d
case 1:goto e
case 2,8,9,10,11,12,18,19,20:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 13:goto k
case 14:goto l
case 15:goto m
case 16:goto n
case 17:goto o
case 21:goto p
case 22:goto q
case 23:goto r
case 24:goto s
case 25:goto t
default:}
switch d-2000{case 0:goto u
case 1:goto v
default:}
f:f=8486425
d:a=f
a:g=a
w:h=Fn15592(m,p,g)
b=m.M
r=m.ExcPending
if r!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(l0)))=h
i=Fn15592(m,h,9582283)
b=m.M
s=m.ExcPending
if s!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(l0)))=i
t=Fn15945(m,c+12,l1)
b=m.M
u=m.ExcPending
if u!=0{goto b
}
j=Fn15592(m,i,t)
b=m.M
v=m.ExcPending
if v!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(l0)))=j
k=Fn15592(m,j,9582284)
b=m.M
w=m.ExcPending
if w!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(l0)))=k
l= *(*int32)(unsafe.Add(b,uint32(c)+12))
if l!=0{goto x
}
n=k
y:m.G0=c+16
return n
c:q= *(*int32)(unsafe.Add(b,uint32(l1)+88))
if q==45{goto z
}
e=8718872
A:g=e
goto w
z:e=8718586
goto A
v:a=8719903
goto a
u:a=8990488
goto a
e:a=9512072
goto a
r:a=8480609
goto a
q:a=8480585
goto a
p:a=8480636
goto a
s:a=8949671
goto a
j:a=9526375
goto a
i:a=9530713
goto a
h:a=9530657
goto a
o:a=8731458
goto a
m:a=8718477
goto a
n:a=8718454
goto a
l:a=8731494
goto a
t:a=8901933
goto a
k:a=8731438
goto a
g:a=8718586
goto a
b:return 0
x:x= *(*int32)(unsafe.Add(b,_consts[144]))
m.T0[x].(func(*base.Module,int32))(m,l)
b=m.M
y=m.ExcPending
if y!=0{goto b
}
z= *(*int32)(unsafe.Add(b,uint32(l0)))
n=z
goto y
}
func Fn16051(m*base.Module){a:=m.M
var d,j,k,e,b,c,f,l,n,o,p,q,r,s,g,t int32
var u,v,w,x,h,i,y,z int32
d= *(*int32)(unsafe.Add(a,_consts[145]))
if d!=0{goto b
}
c:y= *(*int32)(unsafe.Add(a,_consts[146]))
Fn15165(m,y,10457)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[146]))=0
return
b:j= *_i32(a,uint32(d)+84)
Fn15877(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[145]))
b= *_i32(a,uint32(e)+28)
if b!=0{goto d
}
h=e
e:i=0
*_i32(a,uint32(h)+28)=i
*(*int32)(unsafe.Add(a,_consts[145]))=i
goto c
a:return
d:c= *_i32(a,uint32(b)+12)
if c!=0{goto f
}
g:v= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[145]))
h=x
goto e
f:f= *_i32(a,uint32(c)+12)
if f!=0{goto h
}
g=c
i:t= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[t].(func(*base.Module,int32))(m,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto g
h:l= *_i32(a,uint32(f)+12)
Fn15877(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o)+12)
q= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[q].(func(*base.Module,int32))(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+12)
g=s
goto i
}
func Fn16076(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,c,d,a,e,g,h,i,j,k,l,n,o,p,r,q int32
f=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if f!=0{goto b
}
p=l1
c:r=int32(*(*uint8)(unsafe.Add(b,uint32(p))))
if r==0{goto d
}
if l2!=0{goto e
}
q= -1
f:return q
b:c=l0+1
d=l1
a=f
g:e=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
switch e{case 0:goto h
default:case 9,10,13:goto i
}
if uint32(a)<uint32(e){goto j
}
if a==e{goto a
}
if l2!=0{goto k
}
j=1
l:return j
m:p=n
goto c
a:l=1
n=d+l
o=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
if o!=0{c=c+l
d=n
a=o
goto g
}
goto m
h:if l2!=0{goto n
}
k=1
o:return k
i:if a==32{goto a
}
if uint32(a)<=31{goto p
}
if l2!=0{goto q
}
h=1
r:return h
p:if l2!=0{goto s
}
g= -1
t:return g
s:g=1
goto t
q:h= -1
goto r
j:if l2!=0{goto u
}
i= -1
v:return i
u:i=1
goto v
k:j= -1
goto l
n:k= -1
goto o
d:return 0
e:q=1
goto f
}
func Fn16087(m*base.Module,l0 int32)int32{c:=m.M
var e,i,d,f,j,b,k,l,g,n,a,o,p,q,r,h int32
_,_,_=k,o,q
e=0
i=m.G0
d=i-32
m.G0=d
f=Fn15558(m,l0,e,e)
c=m.M
j=m.ExcPending
if j!=0{goto a
}
if f==0{goto c
}
g=Fn16081(m,f)
c=m.M
n=m.ExcPending
if n!=0{goto a
}
if g==0{goto d
}
*(*int64)(unsafe.Add(c,uint32(g)+16))=0
h=g
b:m.G0=d+32
return h
a:return 0
c: *(*int32)(unsafe.Add(c,uint32(d)))=9754865
b=0
k=Fn15158(m,b,b,b,b,b,25,1516,3,b,b,b,b,b,8635152,d)
c=m.M
l=m.ExcPending
if l!=0{goto a
}
h=e
goto b
d: *(*int32)(unsafe.Add(c,uint32(d)+16))=9830526
a=0
o=Fn15158(m,a,a,a,a,a,25,2,3,a,a,a,a,a,8635152,d+16)
c=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn15550(m,f)
c=m.M
r=m.ExcPending
if r!=0{goto a
}
h=a
goto b
}
func Fn16363(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,q,b,j,r,s,k,f,g,l,t,h,u,n,v int32
var w,x,d,o,p,i int32
c=0
if l1==c{i=c
goto a
}
e= *_i32(a,uint32(l0)+24)
if e==0{i=c
goto a
}
q= *_i32(a,uint32(l0)+20)
b=q
j=e
d:r= *_i32(a,uint32(b))
if l1==r{goto e
}
f:k=j-1
if k!=0{b=b+20
j=k
goto d
}
f=0
g=e
l=c
g:t= *_i32(a,uint32(l0)+20)
h=t+f
u= *_i32(a,uint32(h+4))
if u==0{d=g
goto b
}
n= *_i32(a,uint32(h))
if n==0{d=g
goto b
}
v=Fn19822(m,n,l1)
a=m.M
w=m.ExcPending
if w!=0{goto h
}
if v==0{p=h
goto c
}
x= *_i32(a,uint32(l0)+24)
d=x
b:o=l+1
if uint32(o)<uint32(d){f=f+20
g=d
l=o
goto g
}
return 0
a:return i
c: *_i32(a,uint32(l0))=p
i=1
goto a
e:s= *_i32(a,uint32(b+4))
if s!=0{p=b
goto c
}
goto f
h:return 0
}
func Fn16401(m*base.Module,l0 int32)int32{d:=m.M
var b,c,a int32
if l0==0{goto b
}
b= *(*int32)(unsafe.Add(d,uint32(l0)+32))
if b==769{goto c
}
switch b-768{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:c=9402257
goto h
default:}
switch b-65277{case 0:goto i
case 1:goto j
case 2:goto k
default:}
if b==256{goto l
}
j:c=8707918
h:a=c
a:return a
b:return 9542638
c:return 9433096
l:a=9364997
goto a
i:a=9412259
goto a
k:a=9413517
goto a
d:a=9396827
goto a
e:a=9413518
goto a
f:a=9425258
goto a
g:a=9412260
goto a
}
func Fn16466(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,b,q,r,s,t,u,v,g,h,c,i,d,w,x int32
var y,e,z,j,k,A,l,B,C,f,D,n int32
o= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(l0)+216)
b=Fn16398(m,l0,o,l0+8,l0+12,l1,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto c
}
r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(r)+104)
t=m.T0[s].(func(*base.Module)int32)(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if 0<t{goto d
}
n=1
e:return n
a:return 0
c:return 0
d:if b==0{goto f
}
v= *_i32(a,uint32(b))
g=v
g:if g<=0{goto h
}
h=0
c=h
i=h
i:d=0
if b==d{e=d
goto b
}
if c<0{e=d
goto b
}
w= *_i32(a,uint32(b))
if w<=c{e=d
goto b
}
x= *_i32(a,uint32(b)+4)
y= *_i32(a,uint32(x+c<<2))
e=y
b:z= *_i32(a,uint32(e)+32)
j=i+base.B2i32(z<772)
k=c+1
if b==0{goto j
}
A= *_i32(a,uint32(b))
l=A
k:if k<l{c=k
i=j
goto i
}
if j!=0{return 1
}
h:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9133944,3563,8459076)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f=0
Fn17930(m,20,185,f,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
n=f
goto e
f:g= -1
goto g
j:l= -1
goto k
}
func Fn16648(m*base.Module,l0 int32)int32{a:=m.M
var c,f,b,d,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,e int32
c=0
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+4)=c
d= *_i32(a,uint32(l0)+1896)
g= *_i32(a,uint32(l0)+608)
*_i32(a,uint32(d)+716)=g
*_i32(a,uint32(b))=c
h= *_i32(a,uint32(l0)+4)
i=Fn16389(m,h,d,b+12,b+8,b+4,b,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto b
}
l= *_i32(a,uint32(l0)+668)
Fn16474(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+668)=o
p= *_i32(a,uint32(l0)+672)
Fn16473(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+672)=r
s= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0)+676)=s
t= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+680)=t
e=1
c:m.G0=b+16
return e
a:return 0
b:Fn16898(m,l0,80)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=c
goto c
}
func Fn17032(m*base.Module,l0 int32)int32{a:=m.M
var h,k,b,l,n,i,o,p,q,j,r,s,c,t,f,d int32
var u,v,w,e,x,y,g int32
_=p
h=0
k=m.G0
b=k-32
m.G0=b
if l0<=h{goto e
}
p=Fn18804(m,64)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+12)=l0
j= *(*int32)(unsafe.Add(a,_consts[147]))
if j==0{goto c
}
Fn19455(m,j)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[147]))
c=Fn19446(m,s,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c<0{goto c
}
f= *(*int32)(unsafe.Add(a,_consts[147]))
d=0
if f==d{e=d
goto b
}
if c<0{e=d
goto b
}
u= *_i32(a,uint32(f))
if u<=c{e=d
goto b
}
v= *_i32(a,uint32(f)+4)
w= *_i32(a,uint32(v+c<<2))
e=w
b:g=e
d:m.G0=b+32
return g
e:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9132646,133,8515658)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
i=0
Fn17930(m,13,524550,i,i)
a=m.M
o=m.ExcPending
if o==0{g=h
goto d
}
a:return 0
c:x=Fn19067(m,b+12,24125120,28,20,10926)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=x
goto d
}
func Fn17260(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,d,b,e,c,i,j,k,l,n,f,o,g int32
h= *_i32(a,uint32(l0)+40)
d= *_i32(a,uint32(l0)+28)
b= *_i32(a,uint32(h+int32(uint32(d^-1)>>7)&4))
*_i32(a,uint32(l0)+28)=d& -16
if 0<=l2{goto b
}
c:c=l2
d:if l1==0{goto a
}
if c<=0{goto a
}
if c!=0{goto e
}
f:j= *_i32(a,uint32(b))
*_i32(a,uint32(b))=j-c
k= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=k-c
l= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=l+c
return c
b:e= *_i32(a,uint32(b))
if uint32(e)<uint32(l2){c=e
goto d
}
goto c
a:n= *_i32(a,uint32(b))
if n==0{goto g
}
g=c
h:return g
e:i= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,l1,i,c)
goto f
g:f= *_i32(a,uint32(l0)+36)
if f!=0{o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=o|9
g=f
goto h
}
return 0
}
func Fn17271(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,g,e,h,i,j,k,b,l,f,n,o int32
c=0
*(*int32)(unsafe.Add(a,_consts[68]))=c
d= *_i32(a,uint32(l0)+36)
g= *_i32(a,uint32(l0)+40)
e= *_i32(a,uint32(g)+116)
if e==c{goto b
}
j=Fn14035(m,d,l1,l2,e)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
b=j
d:l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=l& -16
f=1
if uint32(f)<uint32(b+f){goto a
}
n= *(*int32)(unsafe.Add(a,_consts[68]))
switch n-6{case 0,1,20,21,47,59:goto e
default:}
a:return b
b:h=Fn14037(m,d,l1,l2)
a=m.M
i=m.ExcPending
if i==0{b=h
goto d
}
c:return 0
e:o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=o|10
goto a
goto a
}
func Fn17458(m*base.Module,l0 int32)int32{b:=m.M
var d,h,i,j,a,e,k,l,f,n,o,p,q,r,g,c int32
var s int32
_,_=k,n
d=0
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
if l0==0{c=d
goto b
}
a= *(*int32)(unsafe.Add(b,uint32(l0)+40))
if a==0{c=d
goto b
}
e= *(*int32)(unsafe.Add(b,uint32(a)+36))
if e!=0{goto e
}
f:f= *(*int32)(unsafe.Add(b,uint32(a)+44))
if f!=0{goto g
}
c:p= *(*int32)(unsafe.Add(b,uint32(a)+4))
Fn18829(m,p,9135497,146)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn18829(m,a,9135497,147)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
*(*int32)(unsafe.Add(b,uint32(l0)+40))=g
*(*int32)(unsafe.Add(b,uint32(l0)+20))=g
c=1
b:s=m.G0
m.G0=s+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:k=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,a+48,a+52,a+60)
b=m.M
l=m.ExcPending
if l==0{goto f
}
a:return 0
g:n=m.T0[f].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,a+48,a+52,a+60)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
goto c
}
func Fn17569(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,E,b,f,s,i,F,j,t,k,l,G,u,H,v,d int32
var w,x,y,I,J,K,g,z,n,L,o,A,p,q,N,B int32
var O,C,e,r,P,D,Q,R,c int32
h=0
E=m.G0
b=E-16
m.G0=b
if l2==h{c=h
goto a
}
if l0==0{goto g
}
x= *_i32(a,uint32(l0)+8)
if x==0{c=h
goto a
}
if l1==0{goto d
}
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b)+8)=l2
y=Fn18716(m,x,b+4)
a=m.M
I=m.ExcPending
if I!=0{goto e
}
if y!=0{goto h
}
K=Fn37990(m,l1,9178871)
a=m.M
if K!=0{goto d
}
g=0
Fn37763(m)
a=m.M
z=Fn37989(m,l2,61)
a=m.M
if l2==z{goto i
}
n=z-l2
L=int32(*_u8(a,uint32(l2+n)))
if L!=0{e=g
goto b
}
o= *(*int32)(unsafe.Add(a,_consts[148]))
if o==0{e=g
goto b
}
A= *_i32(a,uint32(o))
if A==0{e=g
goto b
}
p=A
q=o+4
j:N=Fn38000(m,l2,p,n)
a=m.M
if N==0{goto k
}
f:C= *_i32(a,uint32(q))
if C!=0{p=C
q=q+4
goto j
}
e=g
b:r=e
l:if r!=0{c=r
goto a
}
d: *_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=8497425
P= *_i32(a,uint32(l0)+8)
D=Fn18716(m,P,b+4)
a=m.M
Q=m.ExcPending
if Q!=0{goto e
}
if D==0{c=0
goto a
}
R= *_i32(a,uint32(D)+8)
c=R
a:m.G0=b+16
return c
g:f=0
Fn37763(m)
a=m.M
s=Fn37989(m,l2,61)
a=m.M
if l2==s{goto m
}
i=s-l2
F=int32(*_u8(a,uint32(l2+i)))
if F!=0{d=f
goto c
}
j= *(*int32)(unsafe.Add(a,_consts[148]))
if j==0{d=f
goto c
}
t= *_i32(a,uint32(j))
if t==0{d=f
goto c
}
k=t
l=j+4
n:G=Fn38000(m,l2,k,i)
a=m.M
if G==0{goto o
}
p:v= *_i32(a,uint32(l))
if v!=0{k=v
l=l+4
goto n
}
d=f
c:w=d
q:c=w
goto a
m:w=0
goto q
r:d=u+1
goto c
o:u=k+i
H=int32(*_u8(a,uint32(u)))
if H==61{goto r
}
goto p
e:return 0
h:J= *_i32(a,uint32(y)+8)
c=J
goto a
i:r=0
goto l
s:e=B+1
goto b
k:B=p+n
O=int32(*_u8(a,uint32(B)))
if O==61{goto s
}
goto f
goto f
}
func Fn17680(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,D,E,F,d,g,G,b,s,H,t,I,h,J,K,L int32
var N,O,P,Q,R,S,T,U,V,u,c,v,W,w,i,X int32
var e,x,f,j,k,y,z,Y,Z,l,n,o,A,aa,ab,p int32
var ac,ad,B,C,ae,q int32
r=1
D= *_i32(a,uint32(l1)+20)
if D!=0{q=r
goto c
}
E=Fn17777(m,l0,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{q=r
goto c
}
d=0
if l2!=0{b=l2
s=0
goto d
}
g=Fn17282(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if g!=0{b=g
s=g
goto d
}
return 0
c:return q
a:return 0
d:Fn17286(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
t=Fn17288(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
h=Fn17288(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if h==0{c=d
goto b
}
K=Fn17776(m,l0,l1,t,h,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{c=d
goto b
}
N= *_i32(a,uint32(l1)+8)
O=Fn17312(m,N,t)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{c=d
goto b
}
Q= *_i32(a,uint32(l1)+12)
R=Fn17312(m,Q,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{c=d
goto b
}
T= *_i32(a,uint32(l1)+16)
U=Fn17316(m,T,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{c=d
goto b
}
u=1
*_i32(a,uint32(l1)+20)=u
c=u
b:if b!=0{goto h
}
e:Fn17285(m,s)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
q=c
goto c
h:v= *_i32(a,uint32(b)+36)
if v!=0{goto i
}
W= *_i32(a,uint32(b)+24)
w=W-1
*_i32(a,uint32(b)+24)=w
i= *_i32(a,uint32(b)+32)
X= *_i32(a,uint32(b)+20)
e= *_i32(a,uint32(X+w<<2))
if uint32(i)<=uint32(e){goto f
}
x= *_i32(a,uint32(b)+12)
f=i-e
*_i32(a,uint32(b)+12)=x-f
j=1
k=(x-j)&15
if f&j==0{l=f
n=k
goto g
}
y=1
z=f-y
if k!=0{l=z
n=k-y
goto g
}
Y= *_i32(a,uint32(b)+4)
Z= *_i32(a,uint32(Y)+320)
*_i32(a,uint32(b)+4)=Z
l=z
n=15
g:if i==e+j{goto f
}
o=n
A=l
j:if o==0{goto k
}
p=o-1
l:if p!=0{goto m
}
ac= *_i32(a,uint32(b)+4)
ad= *_i32(a,uint32(ac)+320)
*_i32(a,uint32(b)+4)=ad
B=15
n:C=A-2
if C!=0{o=B
A=C
goto j
}
f: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=e
goto e
i: *_i32(a,uint32(b)+36)=v-1
goto e
k:aa= *_i32(a,uint32(b)+4)
ab= *_i32(a,uint32(aa)+320)
*_i32(a,uint32(b)+4)=ab
p=15
goto l
m:B=p-1
goto n
}
func Fn17701(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,d,k,l,b,n,o,p,e,q,f,r,s,t,c int32
var u,g,v,h int32
if l0==0{goto b
}
l= *_i32(a,uint32(l0)+8)
b=Fn17696(m,l,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto c
}
f=Fn17089(m,b,l1,24167288)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f==0{goto d
}
g=f
e:Fn17094(m,b,24167288)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=g
f:return h
b:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9135555,1094,8553180)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
Fn17930(m,16,786690,d,d)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9135555,915,8553129)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=0
Fn17930(m,16,120,e,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h=0
goto f
d:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9135555,919,8553129)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=0
Fn17930(m,16,121,c,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=c
goto e
}
func Fn17910(m*base.Module)int32{a:=m.M
var f,i,j,k,l,n,c,o,p,q,g,r,d,s,t,e int32
var u,v,w,h,x,b int32
_,_=p,v
f=0
i=Fn19032(m,28160892,11285)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{b=f
goto b
}
k= *(*int32)(unsafe.Add(a,_consts[149]))
if k==0{b=f
goto b
}
l= *(*int32)(unsafe.Add(a,_consts[150]))
n= *_i32(a,uint32(l))
if n==1{goto d
}
c:d=1
s= *(*int32)(unsafe.Add(a,_consts[150]))
t= *_i32(a,uint32(s))
if base.B2i32(t==d)==0{b=d
goto b
}
e=24169168
e:u= *(*int32)(unsafe.Add(a,_consts[151]))
v=Fn18714(m,u,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=e+8
x= *_i32(a,uint32(h))
if x!=0{e=h
goto e
}
b=d
b:return b
a:return 0
d:c=24168816
f:o= *(*int32)(unsafe.Add(a,_consts[151]))
p=Fn18714(m,o,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=c+8
r= *_i32(a,uint32(g))
if r!=0{c=g
goto f
}
goto c
goto c
}
func Fn18002(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,j,c,b,k,g,e,l,n,h,i,o,p,q,r,s int32
var d,t int32
f=0
j=m.G0
c=j-16
m.G0=c
b=Fn18051(m,l0,1,9409721,f,11322,11323,11324)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g=0
*_i32(a,uint32(c)+12)=g
if b==g{d=f
goto b
}
e=Fn18001(m,l1,l2,l3,c+12,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+16)
if n!=0{d=e
goto b
}
h= *_i32(a,uint32(b)+40)
i=1
*_i32(a,uint32(b)+40)=h-i
if i<h{d=e
goto b
}
o= *_i32(a,uint32(b)+28)
Fn18829(m,o,9121063,1011)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+36)
Fn18963(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn18829(m,b,9121063,1014)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=e
b:if l4!=0{goto c
}
d:m.G0=c+16
return d
a:return 0
c:t= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l4))=t
goto d
}
func Fn18034(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,v,w,x,i,j,y,c,z,k,d,l,A,n,o,e int32
var p,B,C,q,f,r,D,s,t,g,u,E,F,b,G int32
h=0
v=m.G0
w=m.G4
if v-w<65536{goto f
}
x=m.G0
m.G0=x-32
i= *_i32(a,uint32(l0))
if i==0{b=h
goto a
}
j= *_i32(a,uint32(i)+100)
if j==0{b=h
goto a
}
y= *_i32(a,uint32(l0)+144)
c=m.T0[j].(func(*base.Module,int32,int32)int32)(m,y,l1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if c<=0{b=c
goto a
}
if l1==0{goto c
}
k= *_i32(a,uint32(l1))
if k==0{goto c
}
d=l1
l=k
g:A=Fn37990(m,8762350,l)
a=m.M
if A==0{goto h
}
n=d+20
o= *_i32(a,uint32(n))
if o!=0{d=n
l=o
goto g
}
c:e=0
i:if e==0{goto d
}
p=l0+84
B=Fn18895(m,e,p)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B!=0{goto d
}
*_i32(a,uint32(p))= -1
j:b=0
a:G=m.G0
m.G0=G+32
return b
f:base.Wasm_trap_unreachable()
for{}
b:return 0
d:if l1==0{goto e
}
q= *_i32(a,uint32(l1))
if q==0{goto e
}
f=l1
r=q
k:D=Fn37990(m,8762364,r)
a=m.M
if D==0{goto l
}
s=f+20
t= *_i32(a,uint32(s))
if t!=0{f=s
r=t
goto k
}
e:g=0
m:if g==0{b=c
goto a
}
u=l0+88
E=Fn18895(m,g,u)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E!=0{b=c
goto a
}
*_i32(a,uint32(u))= -1
goto j
h:e=d
goto i
l:g=f
goto m
}
func Fn18095(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,b,i,n,o,f,p,g,d,q,r,s,c,j,t,h int32
var u,k,v,e int32
l=m.G0
b=l-32
m.G0=b
if l1==0{goto d
}
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=l0
i= *(*int32)(unsafe.Add(a,_consts[152]))
if i!=0{goto e
}
f:j=Fn19067(m,b+8,24173968,34,24,11339)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if j==0{e=0
goto b
}
h=j
g:if l2!=0{goto h
}
i:k=1
if l3==0{e=k
goto b
}
v= *_i32(a,uint32(h)+20)
*_i32(a,uint32(l3))=v
e=k
b:m.G0=b+32
return e
d:e=0
goto b
e:Fn19455(m,i)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[152]))
f=Fn19446(m,o,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[152]))
d=0
if g==d{c=d
goto c
}
if f<0{c=d
goto c
}
q= *_i32(a,uint32(g))
if q<=f{c=d
goto c
}
r= *_i32(a,uint32(g)+4)
s= *_i32(a,uint32(r+f<<2))
c=s
c:if c!=0{h=c
goto g
}
goto f
a:return 0
h:u= *_i32(a,uint32(h)+12)
*_i32(a,uint32(l2))=u
goto i
}
func Fn18181(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,s,b,i,d,j,t,k,l,e,n,f,o,u,p,q int32
var g,v,w,x,y,z,r,A,B,C,D,E,F,G,h int32
c=0
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
if l0==c{h=c
goto b
}
if l1==0{goto c
}
i= *_i32(a,uint32(l1))
if i==0{goto c
}
d=l1
j=i
g:t=Fn37990(m,8438167,j)
a=m.M
if t==0{goto h
}
k=d+20
l= *_i32(a,uint32(k))
if l!=0{d=k
j=l
goto g
}
c:e=0
i:if l1==0{goto d
}
n= *_i32(a,uint32(l1))
if n==0{goto d
}
f=l1
o=n
j:u=Fn37990(m,9137268,o)
a=m.M
if u==0{goto k
}
p=f+20
q= *_i32(a,uint32(p))
if q!=0{f=p
o=q
goto j
}
d:g=0
l:if l2==0{goto e
}
if e==0{goto e
}
v=Fn18909(m,e,b+12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto f
}
e:if g!=0{goto m
}
r=0
n:A= *_i32(a,uint32(b)+12)
B=Fn18156(m,l0,r,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{h=1
goto b
}
f:D= *_i32(a,uint32(b)+12)
Fn17305(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+8)
Fn17307(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=0
b:m.G0=b+16
return h
h:e=d
goto i
k:g=f
goto l
a:return 0
m:x=Fn18909(m,g,b+8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto f
}
z= *_i32(a,uint32(b)+8)
r=z
goto n
}
func Fn18458(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,b,k,l,e,n,f,c,o,p,q,r,s,t int32
var g,u,v,d,w int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
b=Fn18827(m,8,9134155,24)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b))=l0
l= *_i32(a,uint32(l0)+20)
e= *_i32(a,uint32(l0))
if e==0{goto e
}
n= *_i32(a,uint32(e)+108)
f=n
f:c=m.T0[l].(func(*base.Module,int32)int32)(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c==0{goto g
}
p= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=p+1
d=b
b:w=m.G0
m.G0=w+32
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:d=0
goto b
e:f=0
goto f
g:q= *_i32(a,uint32(l0)+28)
m.T0[q].(func(*base.Module,int32))(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9134155,31,8436587)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
Fn17930(m,6,524294,g,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn18829(m,b,9134155,32)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=0
goto b
}
func Fn18565(m*base.Module,l0 int32){a:=m.M
var h,i,j,k,b,l,n,c,o,d,e,f,p,g,q,r int32
var s,t,u int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
Fn18422(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto d
}
d=b
e:e= *_i32(a,uint32(l0)+16)
if e!=0{goto f
}
g:f= *_i32(a,uint32(d)+88)
if f!=0{goto h
}
i: *_i32(a,uint32(l0)+12)=0
b:g= *_i32(a,uint32(l0)+48)
if g!=0{goto j
}
k: *_i32(a,uint32(l0))=0
u=m.G0
m.G0=u+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:l= *_i32(a,uint32(l0)+16)
if l==0{goto b
}
n= *_i32(a,uint32(l0))
c=Fn18383(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{goto b
}
d=c
goto e
f: *_i32(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+12)=e
goto g
h:m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto i
j:q= *_i32(a,uint32(l0)+52)
Fn18439(m,g,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+48)
Fn18433(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(l0)+48)=0
goto k
}
func Fn18702(m*base.Module,l0 int32)int32{var d,e,a,f,g,h,b,i,c int32
switch l0{case 0:goto c
default:case 16:c=24243824
goto b
case 17:goto d
case 18:goto e
case 32:goto f
case 33:goto g
}
Fn17928(m)
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9127827,188,9020940)
h=m.ExcPending
if h!=0{goto a
}
b=0
Fn17930(m,57,176,b,b)
i=m.ExcPending
if i!=0{goto a
}
return 0
b:return c
g:c=24243968
goto b
f:return 24243932
e:return 24243896
d:return 24243860
c:Fn17928(m)
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9127827,181,9020940)
e=m.ExcPending
if e!=0{goto a
}
a=0
Fn17930(m,57,176,a,a)
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn18997(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,j,k,l,b,n,o,p,d,e,q,r,s,t,c,f int32
var u,v,w,g,h,x,y,z,A int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+40)
b=Fn19286(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto c
}
o= *_i32(a,uint32(b))
p= *_i32(a,uint32(o)+92)
if base.B2i32(p!=0)==0{goto c
}
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(d)+56)
if e!=0{goto e
}
c=d
f:f= *_i32(a,uint32(c)+96)
if f!=0{goto g
}
g=c
h:h= *_i32(a,uint32(g)+60)
if h==0{goto b
}
x= *_i32(a,uint32(b)+4)
m.T0[h].(func(*base.Module,int32))(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:A=m.G0
m.G0=A+32
return
d:base.Wasm_trap_unreachable()
for{}
c:Fn18836(m,l1,l2,9132750,71)
a=m.M
z=m.ExcPending
if z==0{goto b
}
a:return
e:q= *_i32(a,uint32(b)+4)
r=m.T0[e].(func(*base.Module,int32)int32)(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
t= *_i32(a,uint32(b))
c=t
goto f
g:u= *_i32(a,uint32(b)+4)
m.T0[f].(func(*base.Module,int32,int32,int32))(m,u,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b))
g=w
goto h
}
func Fn19268(m*base.Module,l0 int32)int32{a:=m.M
var l,n,c,b,d,e,f,o,p,q,r,g,s,t,u,v int32
var w,h,x,y,z,i,j int32
var k int64
l=m.G0
n=m.G4
if l-n<65536{goto b
}
c=m.G0
b=c+ -64
m.G0=b
d=c+ -48
*_i64(a,uint32(d)+12)= -4294967292
*_i32(a,uint32(d)+8)=c+ -52
*_i32(a,uint32(d)+4)=1
*_i32(a,uint32(d))=8892664
*_i32(a,uint32(b)+52)=0
k=0
*_i64(a,uint32(b)+44)=k
*_i64(a,uint32(b)+36)=k
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+56)
if f!=0{goto c
}
g=e
d:s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(g)+80)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,s,c+-48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0))
h= *_i32(a,uint32(w)+60)
if h!=0{goto e
}
f:z= *_i32(a,uint32(b)+12)
if u!=0{goto g
}
i=2
h:j=i
i:m.G0=b- -64
return j
b:base.Wasm_trap_unreachable()
for{}
c:o= *_i32(a,uint32(l0)+4)
p=m.T0[f].(func(*base.Module,int32)int32)(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{j=2
goto i
}
r= *_i32(a,uint32(l0))
g=r
goto d
a:return 0
e:x= *_i32(a,uint32(l0)+4)
m.T0[h].(func(*base.Module,int32))(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto f
g:i=z
goto h
}
func Fn19394(m*base.Module,l0 int32)int32{a:=m.M
var j,k,v,f,c,w,l,n,d,x,y,g,e,z,A,B int32
var b,o,p,h,C,q,D,E,r,s,i,t,u,F int32
j=0
k= *_i32(a,uint32(l0)+72)
if k==j{goto e
}
v= *_i32(a,uint32(k))
f=v
f:if f<=0{goto d
}
c=Fn17282(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{goto d
}
l=l0+28
n=l0+32
d=j
g:x= *_i32(a,uint32(n))
y= *_i32(a,uint32(l))
g= *_i32(a,uint32(l0)+72)
e=0
if g==e{b=e
goto b
}
if d<0{b=e
goto b
}
z= *_i32(a,uint32(g))
if z<=d{b=e
goto b
}
A= *_i32(a,uint32(g)+4)
B= *_i32(a,uint32(A+d<<2))
b=B
b:o=b+12
p= *_i32(a,uint32(b)+12)
if p==0{goto h
}
q=p
i:D=Fn17381(m,q,y,x,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{i=c
goto c
}
r=1
s=d+r
if s!=f{l=o
n=b
d=s
goto g
}
t=r
u=c
j:Fn17285(m,u)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return t
c:t=0
u=i
goto j
d:i=0
goto c
e:f= -1
goto f
a:return 0
h:h=Fn17309(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(o))=h
if h==0{i=c
goto c
}
q=h
goto i
}
func Fn19716(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,h,j,A,n,B,C,o,D,E,k,F,p,q,G int32
var r,l,H,s,t,u,v,b,I,w,e,i,J,K,L,f int32
var N,x,O,y,z,P,Q,R,d int32
c=0
if l1==c{d=c
goto a
}
g= *_i32(a,uint32(l1))
if g==0{goto b
}
h= *_i32(a,uint32(l0)+148)
if h==0{goto b
}
j= *_i32(a,uint32(g))
A= *_i32(a,uint32(h))
n=j-A
if n!=0{k=n
goto d
}
if j!=0{goto e
}
f:D= *_i32(a,uint32(g)+4)
E= *_i32(a,uint32(h)+4)
k=D-E
d:if k==0{goto b
}
return 30
a:return d
b:F= *_i32(a,uint32(l1)+8)
if F!=0{goto g
}
h:b= *_i32(a,uint32(l1)+4)
if b==0{d=c
goto a
}
if b==0{goto i
}
I= *_i32(a,uint32(b))
w=I
j:if w<=0{d=c
goto a
}
e=0
k:i=0
if b==i{f=i
goto c
}
if e<0{f=i
goto c
}
J= *_i32(a,uint32(b))
if J<=e{f=i
goto c
}
K= *_i32(a,uint32(b)+4)
L= *_i32(a,uint32(K+e<<2))
f=L
c:N= *_i32(a,uint32(f))
if N!=4{goto l
}
z= *_i32(a,uint32(f)+4)
if z==0{d=c
goto a
}
P= *_i32(a,uint32(l0)+28)
Q=Fn19817(m,z,P)
a=m.M
R=m.ExcPending
if R!=0{goto m
}
if Q==0{d=c
goto a
}
n:d=31
goto a
e:B= *_i32(a,uint32(g)+8)
C= *_i32(a,uint32(h)+8)
o=Fn37983(m,B,C,j)
a=m.M
if o!=0{k=o
goto d
}
goto f
g:p=l0+4
q= *_i32(a,uint32(l1)+8)
G= *_i32(a,uint32(p)+4)
r=256
l=G&r
H= *_i32(a,uint32(q)+4)
if l!=H&r{goto o
}
t=Fn17056(m,p,q)
a=m.M
if l!=0{goto p
}
u=t
q:v=u
r:if v!=0{goto n
}
goto h
o:if l!=0{goto s
}
s=1
t:v=s
goto r
s:s= -1
goto t
p:u=0-t
goto q
i:w= -1
goto j
l:x=e+1
if b==0{goto u
}
O= *_i32(a,uint32(b))
y=O
v:if x<y{e=x
goto k
}
d=c
goto a
u:y= -1
goto v
m:return 0
}
func Fn19771(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,j,b,f,k,l,g,n,o,h,p,q,r,s,d int32
var e,t,i,u,v int64
c=0
j=m.G0
b=j-48
m.G0=b
e=0
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
f= *_i32(a,uint32(l0))
if f==c{d=c
goto a
}
k=Fn16997(m,b+40,f)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k==0{d=c
goto a
}
g= *_i32(a,uint32(l0)+4)
if g!=0{goto c
}
d:h= *_i32(a,uint32(l0)+8)
if h!=0{goto e
}
i=0
f: *_i64(a,uint32(b+16))=i
u= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b))=u
v= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+8)=v
r=Fn17237(m,l1,9010509,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
d=base.B2i32(0<r)
a:m.G0=b+48
return d
b:return 0
c:n=Fn16997(m,b+32,g)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n==0{d=c
goto a
}
goto d
e:p=Fn16997(m,b+24,h)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{d=c
goto a
}
t= *_i64(a,uint32(b)+24)
i=t
goto f
}
func Fn19866(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,j,f,k,c,l,n,o,p,d,q,r,s,t,g int32
var u,h,v,w,x,y,e int32
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+24)
f=Fn19807(m,j,l1,-1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f<0{goto d
}
n= *_i32(a,uint32(l0)+24)
o=Fn19808(m,n,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=Fn19816(m,o,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=0{goto e
}
b:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9124577,133,9017440)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
Fn17930(m,11,122,g,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=0
c:m.G0=b+16
return e
a:return 0
d:c=Fn19435(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c!=0{goto f
}
g:e=c
goto c
f: *_i32(a,uint32(c)+24)=12225
goto g
h:h= *_i32(a,uint32(d)+4)
v= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b)+12)=v
w= *_i32(a,uint32(h))
x=Fn17080(m,0,b+12,w,24362780)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=x
goto c
e:r= *_i32(a,uint32(d))
if r==16{goto h
}
goto b
goto b
}
func Fn19952(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,af,l,ag,e,b,ah,r,c,g,H,ai,s,h,I,aj int32
var f,i,t,u,n,J,o,K,ak,v,L,al,w,N,O,am int32
var x,P,an,y,z,Q,ao,R,ap,aq,S,A,d,j,T,U int32
var V,ar,B,W,as,C,X,Y,at,D,Z,au,E,aa,ab,ac int32
var ad,F,av,aw,ax,k,p,ay,az,ae,aA,aB,aC,aD,aE,G int32
q=0
af=m.G0
l=af-16
m.G0=l
if l1<=q{goto i
}
e=l1
j:b=Fn18826(m,e+1,9128593,38)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if b==0{G=q
goto d
}
r=0
if e<=0{goto k
}
c=e
g=l0
l:H=int32(*_i8(a,uint32(g)))
if H<0{goto e
}
ai=int32(*_u8(a,uint32(H)+uint32(_consts[153])))
if ai!=224{goto e
}
s=1
if s<c{c=c-s
g=g+s
goto l
}
p=0
f:if p<0{goto m
}
*_i32(a,uint32(l)+12)=b
aC=Fn17080(m,0,l+12,p,24127064)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn18829(m,b,9128593,48)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
G=aC
d:m.G0=l+16
return G
i:ag=Fn37997(m,l0)
a=m.M
e=ag
goto j
a:return 0
b:p=k
goto f
c:t= -1
if f&3!=0{k=t
goto b
}
if f==0{goto n
}
if 5<=f{goto o
}
d=b
j=i
T=3
p:U=255
V=int32(*_i8(a,uint32(j)))
if 0<=V{goto q
}
B=U
r:W=int32(*_i8(a,uint32(j)+1))
if 0<=W{goto s
}
C=U
t:X=255
Y=int32(*_i8(a,uint32(j)+2))
if 0<=Y{goto u
}
D=X
v:Z=int32(*_i8(a,uint32(j)+3))
if 0<=Z{goto w
}
E=X
x:if base.I32_extend8_s(B|C|D|E)<0{k=t
goto b
}
aa=255
ab=C&aa<<12|B&aa<<18
ac=D<<6&16320
ad=ab|ac
F=int32(uint32(ab)>>16)
switch int32(-1){case 0:goto y
case 1:goto z
default:}
*_u8(a,uint32(d))=uint8(F)
aw=E|ac
*_u8(a,uint32(d)+2)=uint8(aw)
ax=int32(uint32(ad)>>8)
*_u8(a,uint32(d)+1)=uint8(ax)
g:k=T-r
goto b
k:f=e
i=l0
goto c
e:if uint32(c)<4{goto A
}
h=0
B:I=int32(*_i8(a,uint32(l0+e-1+h)))
if I<0{goto h
}
aj=int32(*_u8(a,uint32(I)+uint32(_consts[153])))
if aj&236!=224{goto h
}
if 4<c+h{h=h-1
goto B
}
k= -1
goto b
A:f=c
i=g
goto c
C:f=c+h
i=g
goto c
h:goto C
n:p=0
goto f
o:u=r
n=r
D:J=255
o=i+u
K=int32(*_i8(a,uint32(o)))
if 0<=K{goto E
}
v=J
F:L=int32(*_i8(a,uint32(o+1)))
if 0<=L{goto G
}
w=J
H:N=255
O=int32(*_i8(a,uint32(o+2)))
if 0<=O{goto I
}
x=N
J:P=int32(*_i8(a,uint32(o+3)))
if 0<=P{goto K
}
y=N
L:if base.I32_extend8_s(v|w|x|y)<0{k=t
goto b
}
z=b+n
Q=x<<6
ao=y|Q
*_u8(a,uint32(z+2))=uint8(ao)
R=w<<12
ap=int32(uint32(R|Q&16128)>>8)
*_u8(a,uint32(z+1))=uint8(ap)
aq=int32(uint32(R&983040|v<<18)>>16)
*_u8(a,uint32(z))=uint8(aq)
S=n+3
A=u+4
if A<f-4{u=A
n=S
goto D
}
d=b+S
j=i+A
T=n+6
goto p
E:ak=int32(*_u8(a,uint32(K)+uint32(_consts[153])))
v=ak
goto F
G:al=int32(*_u8(a,uint32(L)+uint32(_consts[153])))
w=al
goto H
I:am=int32(*_u8(a,uint32(O)+uint32(_consts[153])))
x=am
goto J
K:an=int32(*_u8(a,uint32(P)+uint32(_consts[153])))
y=an
goto L
q:ar=int32(*_u8(a,uint32(V)+uint32(_consts[153])))
B=ar
goto r
s:as=int32(*_u8(a,uint32(W)+uint32(_consts[153])))
C=as
goto t
u:at=int32(*_u8(a,uint32(Y)+uint32(_consts[153])))
D=at
goto v
w:au=int32(*_u8(a,uint32(Z)+uint32(_consts[153])))
E=au
goto x
y: *_u8(a,uint32(d))=uint8(F)
av=int32(uint32(ad)>>8)
*_u8(a,uint32(d)+1)=uint8(av)
goto g
z: *_u8(a,uint32(d))=uint8(F)
goto g
m:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9128593,42,8983674)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
ae=0
Fn17930(m,11,118,ae,ae)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn18829(m,b,9128593,43)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
G=q
goto d
}
func Fn20514(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,r,s,i,aP,t,aQ,d,f,b,u,v,j,w,x,y int32
var z,A,k,B,C,l,D,E,F,G,H,I,J,K,e,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,g,c,ae,af,ag,n,ah,ai,aj,ak,al,o,am,an,p int32
var ao,ap,aq,ar,as,at,au,av,h,aw,ax,ay,az,aA,aB,aC int32
var aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO int32
var aR,aS int64
if 8<=uint32(l3){q=l0+384
r=l0+256
s=l0+128
i=0
for{aP=int32(*_u8(a,uint32(l0)+80))
t=1
aQ=m.G0
d=aQ-16
m.G0=d
aR= *_i64(a,uint32(l2+i))
*_i64(a,uint32(d)+8)=aR
if int32(uint32(aP)>>(uint(t)%32))&t!=0{f=8
b=d+f
u= *_i32(a,uint32(b))
v= *_i32(a,uint32(b)+4)
j=4
w=252645135
x=(u^int32(uint32(v)>>(uint(j)%32)))&w
y=x<<(uint(j)%32)^v
z=65535
A=u^x
k=16
B=y&z^int32(uint32(A)>>(uint(k)%32))
C=B^y
l=2
D=B<<(uint(k)%32)^A
E=858993459
F=(int32(uint32(C)>>(uint(l)%32))^D)&E
G=F^D
H=F<<(uint(l)%32)^C
I=16711935
J=(int32(uint32(G)>>(uint(f)%32))^H)&I
K=J^H
e=1
L=J<<(uint(f)%32)^G
N=1431655765
O=(int32(uint32(K)>>(uint(e)%32))^L)&N
*_i32(a,uint32(b))=O^L
*_i32(a,uint32(b)+4)=O<<(uint(e)%32)^K
Fn20498(m,b,s,e)
a=m.M
Fn20498(m,b,r,0)
a=m.M
Fn20498(m,b,q,e)
a=m.M
P= *_i32(a,uint32(b))
Q= *_i32(a,uint32(b)+4)
R=(P^int32(uint32(Q)>>(uint(e)%32)))&N
S=R^P
T=R<<(uint(e)%32)^Q
U=(int32(uint32(S)>>(uint(f)%32))^T)&I
V=U^T
W=U<<(uint(f)%32)^S
X=(int32(uint32(V)>>(uint(l)%32))^W)&E
Y=X<<(uint(l)%32)^V
Z=W^X
aa=Y&z^int32(uint32(Z)>>(uint(k)%32))
ab=aa^Y
ac=aa<<(uint(k)%32)^Z
ad=(int32(uint32(ab)>>(uint(j)%32))^ac)&w
*_i32(a,uint32(b))=ad^ac
*_i32(a,uint32(b)+4)=ad<<(uint(j)%32)^ab
}else{g=8
c=d+g
ae=0
af= *_i32(a,uint32(c))
ag= *_i32(a,uint32(c)+4)
n=4
ah=252645135
ai=(af^int32(uint32(ag)>>(uint(n)%32)))&ah
aj=ai<<(uint(n)%32)^ag
ak=65535
al=af^ai
o=16
am=aj&ak^int32(uint32(al)>>(uint(o)%32))
an=am^aj
p=2
ao=am<<(uint(o)%32)^al
ap=858993459
aq=(int32(uint32(an)>>(uint(p)%32))^ao)&ap
ar=aq^ao
as=aq<<(uint(p)%32)^an
at=16711935
au=(int32(uint32(ar)>>(uint(g)%32))^as)&at
av=au^as
h=1
aw=au<<(uint(g)%32)^ar
ax=1431655765
ay=(int32(uint32(av)>>(uint(h)%32))^aw)&ax
*_i32(a,uint32(c))=ay^aw
*_i32(a,uint32(c)+4)=ay<<(uint(h)%32)^av
Fn20498(m,c,q,ae)
a=m.M
Fn20498(m,c,r,h)
a=m.M
Fn20498(m,c,s,ae)
a=m.M
az= *_i32(a,uint32(c))
aA= *_i32(a,uint32(c)+4)
aB=(az^int32(uint32(aA)>>(uint(h)%32)))&ax
aC=aB^az
aD=aB<<(uint(h)%32)^aA
aE=(int32(uint32(aC)>>(uint(g)%32))^aD)&at
aF=aE^aD
aG=aE<<(uint(g)%32)^aC
aH=(int32(uint32(aF)>>(uint(p)%32))^aG)&ap
aI=aH<<(uint(p)%32)^aF
aJ=aH^aG
aK=aI&ak^int32(uint32(aJ)>>(uint(o)%32))
aL=aK^aI
aM=aK<<(uint(o)%32)^aJ
aN=(int32(uint32(aL)>>(uint(n)%32))^aM)&ah
*_i32(a,uint32(c))=aN^aM
*_i32(a,uint32(c)+4)=aN<<(uint(n)%32)^aL
}
aS= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l1+i))=aS
m.G0=d+16
aO=i+8
if uint32(aO)<=uint32(l3-8){i=aO
continue
}
break
break
}
}else{}
return 1
}
func Fn21025(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,l,b,n,d,o,p,q,r,s,t,h,u,e,v,i int32
var j,k,f,w,x,g int32
c=0
l=m.G0
b=l-16
m.G0=b
n= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+12)=n
d=Fn20003(m,b+12,l1,c,c,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if d==0{g=c
goto b
}
p= *_i32(a,uint32(d))
q=Fn18392(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=1087{goto d
}
e=Fn18580(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if e==0{f=0
goto c
}
i=0
j= *_i32(a,uint32(e)+80)
*_i32(a,uint32(e)+80)=j+1
if i<j{goto e
}
k=i
f:f=k
c:Fn18570(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if f==0{g=c
goto b
}
x= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0))=x
g=f
b:m.G0=b+16
return g
a:return 0
d:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9133819,876,9170248)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=0
Fn17930(m,6,219,h,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
goto c
e:k=e
goto f
}
func Fn21088(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,a,e,f,g,h,i,j,k,b,l int32
if l3!=0{goto b
}
if l4&1!=0{goto c
}
if l4&2!=0{goto d
}
Fn17928(m)
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9118415,1502,8973940)
k=m.ExcPending
if k!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
l=m.ExcPending
if l!=0{goto a
}
return 0
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9118415,1502,8973940)
d=m.ExcPending
if d!=0{goto a
}
a=0
Fn17930(m,57,524550,a,a)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:f=Fn21093(m,l0,l1,l2,6,9171583,13344,13345,l5,l6,13346,13347)
g=m.ExcPending
if g!=0{goto a
}
return f
d:h=Fn21093(m,l0,l1,l2,6,9172248,13344,13345,l5,l6,13346,13348)
i=m.ExcPending
if i!=0{goto a
}
return h
}
func Fn21340(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,a,e,f,g,h,i,j,k,b,l int32
if l3!=0{goto b
}
if l4&1!=0{goto c
}
if l4&2!=0{goto d
}
Fn17928(m)
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9118415,1726,8978132)
k=m.ExcPending
if k!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
l=m.ExcPending
if l!=0{goto a
}
return 0
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9118415,1726,8978132)
d=m.ExcPending
if d!=0{goto a
}
a=0
Fn17930(m,57,524550,a,a)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:f=Fn21093(m,l0,l1,l2,6,9171583,13344,13345,l5,l6,13346,13347)
g=m.ExcPending
if g!=0{goto a
}
return f
d:h=Fn21093(m,l0,l1,l2,6,9172248,13344,13345,l5,l6,13346,13348)
i=m.ExcPending
if i!=0{goto a
}
return h
}
func Fn21350(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,a,e,f,g,h,i,j,k,b,l int32
if l3!=0{goto b
}
if l4&1!=0{goto c
}
if l4&2!=0{goto d
}
Fn17928(m)
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9118415,1748,8978273)
k=m.ExcPending
if k!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
l=m.ExcPending
if l!=0{goto a
}
return 0
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9118415,1748,8978273)
d=m.ExcPending
if d!=0{goto a
}
a=0
Fn17930(m,57,524550,a,a)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:f=Fn21093(m,l0,l1,l2,6,9171583,13344,13345,l5,l6,13346,13347)
g=m.ExcPending
if g!=0{goto a
}
return f
d:h=Fn21093(m,l0,l1,l2,6,9172248,13344,13345,l5,l6,13346,13348)
i=m.ExcPending
if i!=0{goto a
}
return h
}
func Fn21352(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,a,e,f,g,h,i,j,k,b,l int32
if l3!=0{goto b
}
if l4&1!=0{goto c
}
if l4&2!=0{goto d
}
Fn17928(m)
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9118415,1750,8978246)
k=m.ExcPending
if k!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
l=m.ExcPending
if l!=0{goto a
}
return 0
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9118415,1750,8978246)
d=m.ExcPending
if d!=0{goto a
}
a=0
Fn17930(m,57,524550,a,a)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:f=Fn21093(m,l0,l1,l2,912,9171505,13344,13345,l5,l6,13346,13347)
g=m.ExcPending
if g!=0{goto a
}
return f
d:h=Fn21093(m,l0,l1,l2,912,9172195,13344,13345,l5,l6,13346,13348)
i=m.ExcPending
if i!=0{goto a
}
return h
}
func Fn22076(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var k,a,d,e,l,n,h,i,j,o,p,f,g,q,r,b int32
k=m.G0
a=k-16
m.G0=a
if l2==0{goto d
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if 0<=l2{f=l1
g=l2
goto c
}
e=0
l=Fn18036(m,d,e,a+12,l1,2147483647)
c=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{b=e
goto b
}
h=2147483647
i=l1+h
j=l2-h
if 0<=j{goto e
}
o=Fn18036(m,d,0,a+12,i,2147483647)
c=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{b=e
goto b
}
f=l1-2
g=1
c:q=Fn18036(m,d,0,a+12,f,g)
c=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
b:m.G0=a+16
return b
d:b=1
goto b
a:return 0
e:f=i
g=j
goto c
}
func Fn22298(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,g,b,h,i,j,k,l,n,o,p,e,f,q,r,s int32
var t,u,v,w,c int32
d=0
g=m.G0
b=g-80
m.G0=b
h= *_i32(a,uint32(l0)+12)
if h==16384{goto c
}
v=Fn22299(m,l0,l1,l2,l3,l4,l5)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
c=v
a:m.G0=b+80
return c
c:if l1==0{goto d
}
n= *_i32(a,uint32(l0)+336)
o=Fn17992(m,n,l4,l5)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o<=0{c=d
goto a
}
e=0
*_i32(a,uint32(b)+12)=e
f= *_i32(a,uint32(l0)+336)
if f==e{c=d
goto a
}
q=Fn17994(m,f,b+16,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{c=d
goto a
}
s= *_i32(a,uint32(b)+12)
t=Fn22299(m,l0,l1,l2,l3,b+16,s)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
c=t
goto a
d:i= *_i32(a,uint32(l0)+336)
if i==0{c=d
goto a
}
j= *_i32(a,uint32(l0)+8)
k=Fn17710(m,j)
a=m.M
l=m.ExcPending
if l==0{*_i32(a,uint32(l2))=k
c=1
goto a
}
b:return 0
}
func Fn22426(m*base.Module,l0 int32)int32{a:=m.M
var b,h,c,i,d,j,e,f,k,l,n,o,p,q,g,r int32
b=Fn18843(m,l0,596,9130069,121)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c:c= *_i32(a,uint32(l0)+588)
if c==0{goto b
}
i= *_i32(a,uint32(l0)+592)
d=Fn18843(m,c,i,9130069,127)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+588)=d
if d!=0{goto b
}
g=133
e:Fn18829(m,b,9130069,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto d
b:e= *_i32(a,uint32(l0)+584)
if e==0{goto f
}
f=Fn17998(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+584)=f
if f!=0{goto g
}
Fn17985(m,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+300)
Fn18832(m,b+268,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+588)
Fn18829(m,p,9130069,82)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=83
goto e
f:return b
g:return b
}
func Fn22609(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
c= *_i32(a,uint32(l0))
*_u8(a,uint32(l1))=uint8(c)
d= *_i32(a,uint32(l0))
b=8
e=int32(uint32(d)>>(uint(b)%32))
*_u8(a,uint32(l1)+1)=uint8(e)
f=int32(*_u16(a,uint32(l0)+2))
*_u8(a,uint32(l1)+2)=uint8(f)
g=int32(*_u8(a,uint32(l0)+3))
*_u8(a,uint32(l1)+3)=uint8(g)
h= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(l1)+4)=uint8(h)
i= *_i32(a,uint32(l0)+4)
j=int32(uint32(i)>>(uint(b)%32))
*_u8(a,uint32(l1)+5)=uint8(j)
k=int32(*_u16(a,uint32(l0)+6))
*_u8(a,uint32(l1)+6)=uint8(k)
l=int32(*_u8(a,uint32(l0)+7))
*_u8(a,uint32(l1)+7)=uint8(l)
n= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(l1)+8)=uint8(n)
o= *_i32(a,uint32(l0)+8)
p=int32(uint32(o)>>(uint(b)%32))
*_u8(a,uint32(l1)+9)=uint8(p)
q=int32(*_u16(a,uint32(l0)+10))
*_u8(a,uint32(l1)+10)=uint8(q)
r=int32(*_u8(a,uint32(l0)+11))
*_u8(a,uint32(l1)+11)=uint8(r)
s= *_i32(a,uint32(l0)+12)
*_u8(a,uint32(l1)+12)=uint8(s)
t= *_i32(a,uint32(l0)+12)
u=int32(uint32(t)>>(uint(b)%32))
*_u8(a,uint32(l1)+13)=uint8(u)
v=int32(*_u16(a,uint32(l0)+14))
*_u8(a,uint32(l1)+14)=uint8(v)
w=int32(*_u8(a,uint32(l0)+15))
*_u8(a,uint32(l1)+15)=uint8(w)
return
}
func Fn22630(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aN,f,aO,N,d,x,y,z,O,aP,A,b,aQ,P,Q,R int32
var S,T,U,V,W,X,Y,Z,aa,B,C,ab,ac,ad,k,D int32
var l,ae,af,n,o,g,h,E,aR,aS,aT,p,ag,ah,ai,aU int32
var aj,aV,ak,aW,aX,aY,aZ,q,al,am,an,ao,ap,r,e,aq int32
var a0,F,c,a1,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC int32
var aD,G,H,aE,aF,aG,s,I,t,aH,aI,u,v,i,j,J int32
var a2,a3,a4,w,K,aJ,aK,a5,aL,a6,aM,a7,a8,a9,ba,L int32
var bb int32
aN=m.G0
f=aN-16
m.G0=f
aO= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(f)+12)=aO
N=l0+128
if 1073741824<=uint32(l3){d=l0+32
x=l1
y=l2
z=l3
for{O=f+12
aP=m.G0
A=16
b=aP-A
m.G0=b
aQ= *_i32(a,uint32(O))
P=int32(*_u8(a,uint32(d)+7))
*_u8(a,uint32(b)+15)=uint8(P)
Q=int32(*_u8(a,uint32(d)+6))
*_u8(a,uint32(b)+14)=uint8(Q)
R=int32(*_u8(a,uint32(d)+5))
*_u8(a,uint32(b)+13)=uint8(R)
S=int32(*_u8(a,uint32(d)+4))
*_u8(a,uint32(b)+12)=uint8(S)
T=int32(*_u8(a,uint32(d)+3))
*_u8(a,uint32(b)+11)=uint8(T)
U=int32(*_u8(a,uint32(d)+2))
*_u8(a,uint32(b)+10)=uint8(U)
V=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(b)+9)=uint8(V)
W=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(b)+8)=uint8(W)
X=24
Y=8
Z=P|(R<<(uint(A)%32)|S<<(uint(X)%32)|Q<<(uint(Y)%32))
*_i32(a,uint32(b)+4)=Z
aa=T|(V<<(uint(A)%32)|W<<(uint(X)%32)|U<<(uint(Y)%32))
*_i32(a,uint32(b))=aa
B=y
C=x
ab=1073741824
ac=Z
ad=aa
k=aQ&7
D=0
for{if k==0{Fn22623(m,b,N)
a=m.M
l= *_i32(a,uint32(b))
ae=16
af= -16711936
n=8
*_i32(a,uint32(b)+8)=int32(uint32((l^base.I32_rotr(l,ae))&af)>>(uint(n)%32))^base.I32_rotr(l,n)
o= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+12)=int32(uint32((o^base.I32_rotr(o,ae))&af)>>(uint(n)%32))^base.I32_rotr(o,n)
g=o
h=l
E=D+1
}else{g=ac
h=ad
E=D
}
aR=int32(*_u8(a,uint32(b+8+k)))
aS=int32(*_u8(a,uint32(B)))
aT=aR^aS
*_u8(a,uint32(C))=uint8(aT)
p=1
ag=(k+p)&7
ah=ab-p
if ah!=0{B=B+p
C=C+p
ab=ah
ac=g
ad=h
k=ag
D=E
continue
}
break
break
}
if E==0{}else{*_u8(a,uint32(d)+7)=uint8(g)
*_u8(a,uint32(d)+3)=uint8(h)
ai=8
aU=int32(uint32(g)>>(uint(ai)%32))
*_u8(a,uint32(d)+6)=uint8(aU)
aj=16
aV=int32(uint32(g)>>(uint(aj)%32))
*_u8(a,uint32(d)+5)=uint8(aV)
ak=24
aW=int32(uint32(g)>>(uint(ak)%32))
*_u8(a,uint32(d)+4)=uint8(aW)
aX=int32(uint32(h)>>(uint(ai)%32))
*_u8(a,uint32(d)+2)=uint8(aX)
aY=int32(uint32(h)>>(uint(aj)%32))
*_u8(a,uint32(d)+1)=uint8(aY)
aZ=int32(uint32(h)>>(uint(ak)%32))
*_u8(a,uint32(d))=uint8(aZ)
}
*_i32(a,uint32(O))=ag
m.G0=b+16
q=1073741824
al=x+q
am=y+q
an=z-q
if z<q{x=al
y=am
z=an
continue
}
break
break
}
ao=al
ap=am
r=an
}else{ao=l1
ap=l2
r=l3
}
if r!=0{e=l0+32
aq=f+12
a0=m.G0
F=16
c=a0-F
m.G0=c
a1= *_i32(a,uint32(aq))
ar=int32(*_u8(a,uint32(e)+7))
*_u8(a,uint32(c)+15)=uint8(ar)
as=int32(*_u8(a,uint32(e)+6))
*_u8(a,uint32(c)+14)=uint8(as)
at=int32(*_u8(a,uint32(e)+5))
*_u8(a,uint32(c)+13)=uint8(at)
au=int32(*_u8(a,uint32(e)+4))
*_u8(a,uint32(c)+12)=uint8(au)
av=int32(*_u8(a,uint32(e)+3))
*_u8(a,uint32(c)+11)=uint8(av)
aw=int32(*_u8(a,uint32(e)+2))
*_u8(a,uint32(c)+10)=uint8(aw)
ax=int32(*_u8(a,uint32(e)+1))
*_u8(a,uint32(c)+9)=uint8(ax)
ay=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(c)+8)=uint8(ay)
az=24
aA=8
aB=ar|(at<<(uint(F)%32)|au<<(uint(az)%32)|as<<(uint(aA)%32))
*_i32(a,uint32(c)+4)=aB
aC=av|(ax<<(uint(F)%32)|ay<<(uint(az)%32)|aw<<(uint(aA)%32))
*_i32(a,uint32(c))=aC
aD=a1&7
if r==0{L=aD
}else{G=ap
H=ao
aE=r
aF=aB
aG=aC
s=aD
I=0
for{if s==0{Fn22623(m,c,N)
a=m.M
t= *_i32(a,uint32(c))
aH=16
aI= -16711936
u=8
*_i32(a,uint32(c)+8)=int32(uint32((t^base.I32_rotr(t,aH))&aI)>>(uint(u)%32))^base.I32_rotr(t,u)
v= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+12)=int32(uint32((v^base.I32_rotr(v,aH))&aI)>>(uint(u)%32))^base.I32_rotr(v,u)
i=v
j=t
J=I+1
}else{i=aF
j=aG
J=I
}
a2=int32(*_u8(a,uint32(c+8+s)))
a3=int32(*_u8(a,uint32(G)))
a4=a2^a3
*_u8(a,uint32(H))=uint8(a4)
w=1
K=(s+w)&7
aJ=aE-w
if aJ!=0{G=G+w
H=H+w
aE=aJ
aF=i
aG=j
s=K
I=J
continue
}
break
break
}
if J==0{L=K
}else{*_u8(a,uint32(e)+7)=uint8(i)
*_u8(a,uint32(e)+3)=uint8(j)
aK=8
a5=int32(uint32(i)>>(uint(aK)%32))
*_u8(a,uint32(e)+6)=uint8(a5)
aL=16
a6=int32(uint32(i)>>(uint(aL)%32))
*_u8(a,uint32(e)+5)=uint8(a6)
aM=24
a7=int32(uint32(i)>>(uint(aM)%32))
*_u8(a,uint32(e)+4)=uint8(a7)
a8=int32(uint32(j)>>(uint(aK)%32))
*_u8(a,uint32(e)+2)=uint8(a8)
a9=int32(uint32(j)>>(uint(aL)%32))
*_u8(a,uint32(e)+1)=uint8(a9)
ba=int32(uint32(j)>>(uint(aM)%32))
*_u8(a,uint32(e))=uint8(ba)
L=K
}
}
*_i32(a,uint32(aq))=L
m.G0=c+16
}else{}
bb= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l0)+108)=bb
m.G0=f+16
return 1
}
func Fn22645(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aN,f,aO,N,d,x,y,z,O,aP,A,b,aQ,P,Q,R int32
var S,T,U,V,W,X,Y,Z,aa,B,C,ab,ac,ad,k,D int32
var l,ae,af,n,o,g,h,E,aR,aS,aT,p,ag,ah,ai,aU int32
var aj,aV,ak,aW,aX,aY,aZ,q,al,am,an,ao,ap,r,e,aq int32
var a0,F,c,a1,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC int32
var aD,G,H,aE,aF,aG,s,I,t,aH,aI,u,v,i,j,J int32
var a2,a3,a4,w,K,aJ,aK,a5,aL,a6,aM,a7,a8,a9,ba,L int32
var bb int32
aN=m.G0
f=aN-16
m.G0=f
aO= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(f)+12)=aO
N=l0+128
if 1073741824<=uint32(l3){d=l0+32
x=l1
y=l2
z=l3
for{O=f+12
aP=m.G0
A=16
b=aP-A
m.G0=b
aQ= *_i32(a,uint32(O))
P=int32(*_u8(a,uint32(d)+7))
*_u8(a,uint32(b)+15)=uint8(P)
Q=int32(*_u8(a,uint32(d)+6))
*_u8(a,uint32(b)+14)=uint8(Q)
R=int32(*_u8(a,uint32(d)+5))
*_u8(a,uint32(b)+13)=uint8(R)
S=int32(*_u8(a,uint32(d)+4))
*_u8(a,uint32(b)+12)=uint8(S)
T=int32(*_u8(a,uint32(d)+3))
*_u8(a,uint32(b)+11)=uint8(T)
U=int32(*_u8(a,uint32(d)+2))
*_u8(a,uint32(b)+10)=uint8(U)
V=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(b)+9)=uint8(V)
W=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(b)+8)=uint8(W)
X=24
Y=8
Z=P|(R<<(uint(A)%32)|S<<(uint(X)%32)|Q<<(uint(Y)%32))
*_i32(a,uint32(b)+4)=Z
aa=T|(V<<(uint(A)%32)|W<<(uint(X)%32)|U<<(uint(Y)%32))
*_i32(a,uint32(b))=aa
B=y
C=x
ab=1073741824
ac=Z
ad=aa
k=aQ&7
D=0
for{if k==0{Fn22638(m,b,N)
a=m.M
l= *_i32(a,uint32(b))
ae=16
af= -16711936
n=8
*_i32(a,uint32(b)+8)=int32(uint32((l^base.I32_rotr(l,ae))&af)>>(uint(n)%32))^base.I32_rotr(l,n)
o= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+12)=int32(uint32((o^base.I32_rotr(o,ae))&af)>>(uint(n)%32))^base.I32_rotr(o,n)
g=o
h=l
E=D+1
}else{g=ac
h=ad
E=D
}
aR=int32(*_u8(a,uint32(b+8+k)))
aS=int32(*_u8(a,uint32(B)))
aT=aR^aS
*_u8(a,uint32(C))=uint8(aT)
p=1
ag=(k+p)&7
ah=ab-p
if ah!=0{B=B+p
C=C+p
ab=ah
ac=g
ad=h
k=ag
D=E
continue
}
break
break
}
if E==0{}else{*_u8(a,uint32(d)+7)=uint8(g)
*_u8(a,uint32(d)+3)=uint8(h)
ai=8
aU=int32(uint32(g)>>(uint(ai)%32))
*_u8(a,uint32(d)+6)=uint8(aU)
aj=16
aV=int32(uint32(g)>>(uint(aj)%32))
*_u8(a,uint32(d)+5)=uint8(aV)
ak=24
aW=int32(uint32(g)>>(uint(ak)%32))
*_u8(a,uint32(d)+4)=uint8(aW)
aX=int32(uint32(h)>>(uint(ai)%32))
*_u8(a,uint32(d)+2)=uint8(aX)
aY=int32(uint32(h)>>(uint(aj)%32))
*_u8(a,uint32(d)+1)=uint8(aY)
aZ=int32(uint32(h)>>(uint(ak)%32))
*_u8(a,uint32(d))=uint8(aZ)
}
*_i32(a,uint32(O))=ag
m.G0=b+16
q=1073741824
al=x+q
am=y+q
an=z-q
if z<q{x=al
y=am
z=an
continue
}
break
break
}
ao=al
ap=am
r=an
}else{ao=l1
ap=l2
r=l3
}
if r!=0{e=l0+32
aq=f+12
a0=m.G0
F=16
c=a0-F
m.G0=c
a1= *_i32(a,uint32(aq))
ar=int32(*_u8(a,uint32(e)+7))
*_u8(a,uint32(c)+15)=uint8(ar)
as=int32(*_u8(a,uint32(e)+6))
*_u8(a,uint32(c)+14)=uint8(as)
at=int32(*_u8(a,uint32(e)+5))
*_u8(a,uint32(c)+13)=uint8(at)
au=int32(*_u8(a,uint32(e)+4))
*_u8(a,uint32(c)+12)=uint8(au)
av=int32(*_u8(a,uint32(e)+3))
*_u8(a,uint32(c)+11)=uint8(av)
aw=int32(*_u8(a,uint32(e)+2))
*_u8(a,uint32(c)+10)=uint8(aw)
ax=int32(*_u8(a,uint32(e)+1))
*_u8(a,uint32(c)+9)=uint8(ax)
ay=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(c)+8)=uint8(ay)
az=24
aA=8
aB=ar|(at<<(uint(F)%32)|au<<(uint(az)%32)|as<<(uint(aA)%32))
*_i32(a,uint32(c)+4)=aB
aC=av|(ax<<(uint(F)%32)|ay<<(uint(az)%32)|aw<<(uint(aA)%32))
*_i32(a,uint32(c))=aC
aD=a1&7
if r==0{L=aD
}else{G=ap
H=ao
aE=r
aF=aB
aG=aC
s=aD
I=0
for{if s==0{Fn22638(m,c,N)
a=m.M
t= *_i32(a,uint32(c))
aH=16
aI= -16711936
u=8
*_i32(a,uint32(c)+8)=int32(uint32((t^base.I32_rotr(t,aH))&aI)>>(uint(u)%32))^base.I32_rotr(t,u)
v= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+12)=int32(uint32((v^base.I32_rotr(v,aH))&aI)>>(uint(u)%32))^base.I32_rotr(v,u)
i=v
j=t
J=I+1
}else{i=aF
j=aG
J=I
}
a2=int32(*_u8(a,uint32(c+8+s)))
a3=int32(*_u8(a,uint32(G)))
a4=a2^a3
*_u8(a,uint32(H))=uint8(a4)
w=1
K=(s+w)&7
aJ=aE-w
if aJ!=0{G=G+w
H=H+w
aE=aJ
aF=i
aG=j
s=K
I=J
continue
}
break
break
}
if J==0{L=K
}else{*_u8(a,uint32(e)+7)=uint8(i)
*_u8(a,uint32(e)+3)=uint8(j)
aK=8
a5=int32(uint32(i)>>(uint(aK)%32))
*_u8(a,uint32(e)+6)=uint8(a5)
aL=16
a6=int32(uint32(i)>>(uint(aL)%32))
*_u8(a,uint32(e)+5)=uint8(a6)
aM=24
a7=int32(uint32(i)>>(uint(aM)%32))
*_u8(a,uint32(e)+4)=uint8(a7)
a8=int32(uint32(j)>>(uint(aK)%32))
*_u8(a,uint32(e)+2)=uint8(a8)
a9=int32(uint32(j)>>(uint(aL)%32))
*_u8(a,uint32(e)+1)=uint8(a9)
ba=int32(uint32(j)>>(uint(aM)%32))
*_u8(a,uint32(e))=uint8(ba)
L=K
}
}
*_i32(a,uint32(aq))=L
m.G0=c+16
}else{}
bb= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l0)+108)=bb
m.G0=f+16
return 1
}
func Fn22670(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aD,f,aE,G,d,n,o,p,H,aF,q,b,aG,I,J,K int32
var L,N,O,P,Q,R,S,T,U,r,s,V,g,t,W,X int32
var Y,Z,aa,u,v,w,aH,aI,aJ,h,ab,ac,i,ad,ae,af int32
var ag,ah,j,e,ai,aK,x,c,aL,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,y,z,aw,k,A,ax,ay,az,aA,aB int32
var B,C,D,aM,aN,aO,l,E,aC,F,aP int32
aD=m.G0
f=aD-16
m.G0=f
aE= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(f)+12)=aE
G=l0+128
if 1073741824<=uint32(l3){d=l0+32
n=l1
o=l2
p=l3
for{H=f+12
aF=m.G0
q=16
b=aF-q
m.G0=b
aG= *_i32(a,uint32(H))
I=int32(*_u8(a,uint32(d)+7))
*_u8(a,uint32(b)+15)=uint8(I)
J=int32(*_u8(a,uint32(d)+6))
*_u8(a,uint32(b)+14)=uint8(J)
K=int32(*_u8(a,uint32(d)+5))
*_u8(a,uint32(b)+13)=uint8(K)
L=int32(*_u8(a,uint32(d)+4))
*_u8(a,uint32(b)+12)=uint8(L)
N=int32(*_u8(a,uint32(d)+3))
*_u8(a,uint32(b)+11)=uint8(N)
O=int32(*_u8(a,uint32(d)+2))
*_u8(a,uint32(b)+10)=uint8(O)
P=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(b)+9)=uint8(P)
Q=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(b)+8)=uint8(Q)
R=8
S=24
T=L|K<<(uint(R)%32)|J<<(uint(q)%32)|I<<(uint(S)%32)
*_i32(a,uint32(b)+4)=T
U=Q|P<<(uint(R)%32)|O<<(uint(q)%32)|N<<(uint(S)%32)
*_i32(a,uint32(b))=U
r=o
s=n
V=1073741824
g=aG&7
t=0
W=T
X=U
for{if g==0{Y=1
Fn20497(m,b,G,Y)
a=m.M
Z= *_i32(a,uint32(b))
*_i32(a,uint32(b)+8)=Z
aa= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+12)=aa
u=t+Y
v=aa
w=Z
}else{u=t
v=W
w=X
}
aH=int32(*_u8(a,uint32(b+8+g)))
aI=int32(*_u8(a,uint32(r)))
aJ=aH^aI
*_u8(a,uint32(s))=uint8(aJ)
h=1
ab=(g+h)&7
ac=V-h
if ac!=0{r=r+h
s=s+h
V=ac
g=ab
t=u
W=v
X=w
continue
}
break
break
}
if u==0{}else{*_i32(a,uint32(d)+4)=v
*_i32(a,uint32(d))=w
}
*_i32(a,uint32(H))=ab
m.G0=b+16
i=1073741824
ad=n+i
ae=o+i
af=p-i
if p<i{n=ad
o=ae
p=af
continue
}
break
break
}
ag=ad
ah=ae
j=af
}else{ag=l1
ah=l2
j=l3
}
if j!=0{e=l0+32
ai=f+12
aK=m.G0
x=16
c=aK-x
m.G0=c
aL= *_i32(a,uint32(ai))
aj=int32(*_u8(a,uint32(e)+7))
*_u8(a,uint32(c)+15)=uint8(aj)
ak=int32(*_u8(a,uint32(e)+6))
*_u8(a,uint32(c)+14)=uint8(ak)
al=int32(*_u8(a,uint32(e)+5))
*_u8(a,uint32(c)+13)=uint8(al)
am=int32(*_u8(a,uint32(e)+4))
*_u8(a,uint32(c)+12)=uint8(am)
an=int32(*_u8(a,uint32(e)+3))
*_u8(a,uint32(c)+11)=uint8(an)
ao=int32(*_u8(a,uint32(e)+2))
*_u8(a,uint32(c)+10)=uint8(ao)
ap=int32(*_u8(a,uint32(e)+1))
*_u8(a,uint32(c)+9)=uint8(ap)
aq=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(c)+8)=uint8(aq)
ar=8
as=24
at=am|al<<(uint(ar)%32)|ak<<(uint(x)%32)|aj<<(uint(as)%32)
*_i32(a,uint32(c)+4)=at
au=aq|ap<<(uint(ar)%32)|ao<<(uint(x)%32)|an<<(uint(as)%32)
*_i32(a,uint32(c))=au
av=aL&7
if j==0{F=av
}else{y=ah
z=ag
aw=j
k=av
A=0
ax=at
ay=au
for{if k==0{az=1
Fn20497(m,c,G,az)
a=m.M
aA= *_i32(a,uint32(c))
*_i32(a,uint32(c)+8)=aA
aB= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+12)=aB
B=A+az
C=aB
D=aA
}else{B=A
C=ax
D=ay
}
aM=int32(*_u8(a,uint32(c+8+k)))
aN=int32(*_u8(a,uint32(y)))
aO=aM^aN
*_u8(a,uint32(z))=uint8(aO)
l=1
E=(k+l)&7
aC=aw-l
if aC!=0{y=y+l
z=z+l
aw=aC
k=E
A=B
ax=C
ay=D
continue
}
break
break
}
if B==0{F=E
}else{*_i32(a,uint32(e)+4)=C
*_i32(a,uint32(e))=D
F=E
}
}
*_i32(a,uint32(ai))=F
m.G0=c+16
}else{}
aP= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l0)+108)=aP
m.G0=f+16
return 1
}
func Fn22694(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aQ,f,aR,N,d,y,z,A,O,aS,b,P,Q,R,S,T int32
var U,V,W,X,Y,Z,aa,ab,ac,B,C,ad,ae,af,k,D int32
var l,ag,ah,n,o,g,h,E,aT,aU,aV,p,F,ai,aj,aW int32
var ak,aX,al,aY,aZ,a0,a1,G,q,am,an,ao,ap,aq,r,e int32
var ar,a2,c,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,H,I,aH,aI,aJ,s,J,t,aK,aL,u,v,i,j int32
var K,a3,a4,a5,w,L,aM,aN,a6,aO,a7,aP,a8,a9,ba,bb int32
var x,bc int32
aQ=m.G0
f=aQ-16
m.G0=f
aR= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(f)+12)=aR
N=l0+128
if 1073741824<=uint32(l3){d=l0+32
y=l1
z=l2
A=l3
for{O=f+12
aS=m.G0
b=aS-16
m.G0=b
P= *_i32(a,uint32(O))
if P<0{G= -1
}else{Q=int32(*_u8(a,uint32(d)+7))
*_u8(a,uint32(b)+15)=uint8(Q)
R=int32(*_u8(a,uint32(d)+6))
*_u8(a,uint32(b)+14)=uint8(R)
S=int32(*_u8(a,uint32(d)+5))
*_u8(a,uint32(b)+13)=uint8(S)
T=int32(*_u8(a,uint32(d)+4))
*_u8(a,uint32(b)+12)=uint8(T)
U=int32(*_u8(a,uint32(d)+3))
*_u8(a,uint32(b)+11)=uint8(U)
V=int32(*_u8(a,uint32(d)+2))
*_u8(a,uint32(b)+10)=uint8(V)
W=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(b)+9)=uint8(W)
X=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(b)+8)=uint8(X)
Y=16
Z=24
aa=8
ab=Q|(S<<(uint(Y)%32)|T<<(uint(Z)%32)|R<<(uint(aa)%32))
*_i32(a,uint32(b)+4)=ab
ac=U|(W<<(uint(Y)%32)|X<<(uint(Z)%32)|V<<(uint(aa)%32))
*_i32(a,uint32(b))=ac
B=z
C=y
ad=1073741824
ae=ab
af=ac
k=P&7
D=0
for{if k==0{Fn22690(m,b,N)
a=m.M
l= *_i32(a,uint32(b))
ag=16
ah= -16711936
n=8
*_i32(a,uint32(b)+8)=int32(uint32((l^base.I32_rotr(l,ag))&ah)>>(uint(n)%32))^base.I32_rotr(l,n)
o= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+12)=int32(uint32((o^base.I32_rotr(o,ag))&ah)>>(uint(n)%32))^base.I32_rotr(o,n)
g=o
h=l
E=D+1
}else{g=ae
h=af
E=D
}
aT=int32(*_u8(a,uint32(b+8+k)))
aU=int32(*_u8(a,uint32(B)))
aV=aT^aU
*_u8(a,uint32(C))=uint8(aV)
p=1
F=(k+p)&7
ai=ad-p
if ai!=0{B=B+p
C=C+p
ad=ai
ae=g
af=h
k=F
D=E
continue
}
break
break
}
if E==0{G=F
}else{*_u8(a,uint32(d)+7)=uint8(g)
*_u8(a,uint32(d)+3)=uint8(h)
aj=8
aW=int32(uint32(g)>>(uint(aj)%32))
*_u8(a,uint32(d)+6)=uint8(aW)
ak=16
aX=int32(uint32(g)>>(uint(ak)%32))
*_u8(a,uint32(d)+5)=uint8(aX)
al=24
aY=int32(uint32(g)>>(uint(al)%32))
*_u8(a,uint32(d)+4)=uint8(aY)
aZ=int32(uint32(h)>>(uint(aj)%32))
*_u8(a,uint32(d)+2)=uint8(aZ)
a0=int32(uint32(h)>>(uint(ak)%32))
*_u8(a,uint32(d)+1)=uint8(a0)
a1=int32(uint32(h)>>(uint(al)%32))
*_u8(a,uint32(d))=uint8(a1)
G=F
}
}
*_i32(a,uint32(O))=G
m.G0=b+16
q=1073741824
am=y+q
an=z+q
ao=A-q
if A<q{y=am
z=an
A=ao
continue
}
break
break
}
ap=am
aq=an
r=ao
}else{ap=l1
aq=l2
r=l3
}
if r!=0{e=l0+32
ar=f+12
a2=m.G0
c=a2-16
m.G0=c
as= *_i32(a,uint32(ar))
if as<0{x= -1
}else{at=int32(*_u8(a,uint32(e)+7))
*_u8(a,uint32(c)+15)=uint8(at)
au=int32(*_u8(a,uint32(e)+6))
*_u8(a,uint32(c)+14)=uint8(au)
av=int32(*_u8(a,uint32(e)+5))
*_u8(a,uint32(c)+13)=uint8(av)
aw=int32(*_u8(a,uint32(e)+4))
*_u8(a,uint32(c)+12)=uint8(aw)
ax=int32(*_u8(a,uint32(e)+3))
*_u8(a,uint32(c)+11)=uint8(ax)
ay=int32(*_u8(a,uint32(e)+2))
*_u8(a,uint32(c)+10)=uint8(ay)
az=int32(*_u8(a,uint32(e)+1))
*_u8(a,uint32(c)+9)=uint8(az)
aA=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(c)+8)=uint8(aA)
aB=16
aC=24
aD=8
aE=at|(av<<(uint(aB)%32)|aw<<(uint(aC)%32)|au<<(uint(aD)%32))
*_i32(a,uint32(c)+4)=aE
aF=ax|(az<<(uint(aB)%32)|aA<<(uint(aC)%32)|ay<<(uint(aD)%32))
*_i32(a,uint32(c))=aF
aG=as&7
if r==0{x=aG
}else{H=aq
I=ap
aH=r
aI=aE
aJ=aF
s=aG
J=0
for{if s==0{Fn22690(m,c,N)
a=m.M
t= *_i32(a,uint32(c))
aK=16
aL= -16711936
u=8
*_i32(a,uint32(c)+8)=int32(uint32((t^base.I32_rotr(t,aK))&aL)>>(uint(u)%32))^base.I32_rotr(t,u)
v= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+12)=int32(uint32((v^base.I32_rotr(v,aK))&aL)>>(uint(u)%32))^base.I32_rotr(v,u)
i=v
j=t
K=J+1
}else{i=aI
j=aJ
K=J
}
a3=int32(*_u8(a,uint32(c+8+s)))
a4=int32(*_u8(a,uint32(H)))
a5=a3^a4
*_u8(a,uint32(I))=uint8(a5)
w=1
L=(s+w)&7
aM=aH-w
if aM!=0{H=H+w
I=I+w
aH=aM
aI=i
aJ=j
s=L
J=K
continue
}
break
break
}
if K==0{x=L
}else{*_u8(a,uint32(e)+7)=uint8(i)
*_u8(a,uint32(e)+3)=uint8(j)
aN=8
a6=int32(uint32(i)>>(uint(aN)%32))
*_u8(a,uint32(e)+6)=uint8(a6)
aO=16
a7=int32(uint32(i)>>(uint(aO)%32))
*_u8(a,uint32(e)+5)=uint8(a7)
aP=24
a8=int32(uint32(i)>>(uint(aP)%32))
*_u8(a,uint32(e)+4)=uint8(a8)
a9=int32(uint32(j)>>(uint(aN)%32))
*_u8(a,uint32(e)+2)=uint8(a9)
ba=int32(uint32(j)>>(uint(aO)%32))
*_u8(a,uint32(e)+1)=uint8(ba)
bb=int32(uint32(j)>>(uint(aP)%32))
*_u8(a,uint32(e))=uint8(bb)
x=L
}
}
}
*_i32(a,uint32(ar))=x
m.G0=c+16
}else{}
bc= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l0)+108)=bc
m.G0=f+16
return 1
}
func Fn22720(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aB,f,aC,G,d,n,o,p,H,aD,q,b,aE,I,J,K int32
var L,N,O,P,Q,R,S,T,U,r,s,V,g,t,W,X int32
var Y,Z,u,v,w,aF,aG,aH,h,aa,ab,i,ac,ad,ae,af int32
var ag,j,e,ah,aI,x,c,aJ,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,y,z,av,k,A,aw,ax,ay,az,B,C int32
var D,aK,aL,aM,l,E,aA,F,aN int32
aB=m.G0
f=aB-16
m.G0=f
aC= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(f)+12)=aC
G=l0+128
if 1073741824<=uint32(l3){d=l0+32
n=l1
o=l2
p=l3
for{H=f+12
aD=m.G0
q=16
b=aD-q
m.G0=b
aE= *_i32(a,uint32(H))
I=int32(*_u8(a,uint32(d)+7))
*_u8(a,uint32(b)+15)=uint8(I)
J=int32(*_u8(a,uint32(d)+6))
*_u8(a,uint32(b)+14)=uint8(J)
K=int32(*_u8(a,uint32(d)+5))
*_u8(a,uint32(b)+13)=uint8(K)
L=int32(*_u8(a,uint32(d)+4))
*_u8(a,uint32(b)+12)=uint8(L)
N=int32(*_u8(a,uint32(d)+3))
*_u8(a,uint32(b)+11)=uint8(N)
O=int32(*_u8(a,uint32(d)+2))
*_u8(a,uint32(b)+10)=uint8(O)
P=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(b)+9)=uint8(P)
Q=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(b)+8)=uint8(Q)
R=8
S=24
T=L|K<<(uint(R)%32)|J<<(uint(q)%32)|I<<(uint(S)%32)
*_i32(a,uint32(b)+4)=T
U=Q|P<<(uint(R)%32)|O<<(uint(q)%32)|N<<(uint(S)%32)
*_i32(a,uint32(b))=U
r=o
s=n
V=1073741824
g=aE&7
t=0
W=T
X=U
for{if g==0{Fn22714(m,b,G)
a=m.M
Y= *_i32(a,uint32(b))
*_i32(a,uint32(b)+8)=Y
Z= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+12)=Z
u=t+1
v=Z
w=Y
}else{u=t
v=W
w=X
}
aF=int32(*_u8(a,uint32(b+8+g)))
aG=int32(*_u8(a,uint32(r)))
aH=aF^aG
*_u8(a,uint32(s))=uint8(aH)
h=1
aa=(g+h)&7
ab=V-h
if ab!=0{r=r+h
s=s+h
V=ab
g=aa
t=u
W=v
X=w
continue
}
break
break
}
if u==0{}else{*_i32(a,uint32(d)+4)=v
*_i32(a,uint32(d))=w
}
*_i32(a,uint32(H))=aa
m.G0=b+16
i=1073741824
ac=n+i
ad=o+i
ae=p-i
if p<i{n=ac
o=ad
p=ae
continue
}
break
break
}
af=ac
ag=ad
j=ae
}else{af=l1
ag=l2
j=l3
}
if j!=0{e=l0+32
ah=f+12
aI=m.G0
x=16
c=aI-x
m.G0=c
aJ= *_i32(a,uint32(ah))
ai=int32(*_u8(a,uint32(e)+7))
*_u8(a,uint32(c)+15)=uint8(ai)
aj=int32(*_u8(a,uint32(e)+6))
*_u8(a,uint32(c)+14)=uint8(aj)
ak=int32(*_u8(a,uint32(e)+5))
*_u8(a,uint32(c)+13)=uint8(ak)
al=int32(*_u8(a,uint32(e)+4))
*_u8(a,uint32(c)+12)=uint8(al)
am=int32(*_u8(a,uint32(e)+3))
*_u8(a,uint32(c)+11)=uint8(am)
an=int32(*_u8(a,uint32(e)+2))
*_u8(a,uint32(c)+10)=uint8(an)
ao=int32(*_u8(a,uint32(e)+1))
*_u8(a,uint32(c)+9)=uint8(ao)
ap=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(c)+8)=uint8(ap)
aq=8
ar=24
as=al|ak<<(uint(aq)%32)|aj<<(uint(x)%32)|ai<<(uint(ar)%32)
*_i32(a,uint32(c)+4)=as
at=ap|ao<<(uint(aq)%32)|an<<(uint(x)%32)|am<<(uint(ar)%32)
*_i32(a,uint32(c))=at
au=aJ&7
if j==0{F=au
}else{y=ag
z=af
av=j
k=au
A=0
aw=as
ax=at
for{if k==0{Fn22714(m,c,G)
a=m.M
ay= *_i32(a,uint32(c))
*_i32(a,uint32(c)+8)=ay
az= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+12)=az
B=A+1
C=az
D=ay
}else{B=A
C=aw
D=ax
}
aK=int32(*_u8(a,uint32(c+8+k)))
aL=int32(*_u8(a,uint32(y)))
aM=aK^aL
*_u8(a,uint32(z))=uint8(aM)
l=1
E=(k+l)&7
aA=av-l
if aA!=0{y=y+l
z=z+l
av=aA
k=E
A=B
aw=C
ax=D
continue
}
break
break
}
if B==0{F=E
}else{*_i32(a,uint32(e)+4)=C
*_i32(a,uint32(e))=D
F=E
}
}
*_i32(a,uint32(ah))=F
m.G0=c+16
}else{}
aN= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l0)+108)=aN
m.G0=f+16
return 1
}
func Fn22765(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var o,a,p,h,d,e,f,q,c,i,j,k,l,n,g,r int32
var s int32
o=m.G0
a=o-16
m.G0=a
p= *(*int32)(unsafe.Add(b,uint32(l0)+108))
*(*int32)(unsafe.Add(b,uint32(a)+12))=p
h=l0+128
if 1073741824<=uint32(l3){goto c
}
l=l1
n=l2
g=l3
d:if g!=0{goto e
}
a:s= *(*int32)(unsafe.Add(b,uint32(a)+12))
*(*int32)(unsafe.Add(b,uint32(l0)+108))=s
m.G0=a+16
return 1
c:d=l1
e=l2
f=l3
f:Fn22758(m,e,d,1073741824,h,l0+32,a+12)
b=m.M
q=m.ExcPending
if q!=0{goto b
}
c=1073741824
i=d+c
j=e+c
k=f-c
if f<c{d=i
e=j
f=k
goto f
}
l=i
n=j
g=k
goto d
b:return 0
e:Fn22758(m,n,l,g,h,l0+32,a+12)
b=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
goto a
}
func Fn22877(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,h,a,i,j,k,l,d,n,f,o,g,p,q,r,s int32
var t,c int32
e=0
h=m.G0
a=h-112
m.G0=a
i=Fn22857(m)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{c=e
goto b
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
k=Fn22857(m)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{c=e
goto b
}
d=0
*(*uint16)(unsafe.Add(b,uint32(a)+28))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(a)+24))=d
*(*int64)(unsafe.Add(b,uint32(a)+16))=4294967296000000070
*(*int32)(unsafe.Add(b,uint32(a)+8))=d
*(*int32)(unsafe.Add(b,uint32(a)+12))=a+32
Fn22862(m,a+8,l0,l1)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
if f==0{goto c
}
o= *(*int32)(unsafe.Add(b,uint32(a)+24))
g=0
*(*uint8)(unsafe.Add(b,uint32(f+o)))=uint8(g)
p= *(*int32)(unsafe.Add(b,uint32(a)+20))
if p==g{goto c
}
q=int32(*(*uint8)(unsafe.Add(b,uint32(a)+29)))
if q&4!=0{goto c
}
r=Fn22875(m,a+8)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
c=r
b:m.G0=a+112
return c
a:return 0
c:t= *(*int32)(unsafe.Add(b,uint32(a)+12))
c=t
goto b
}
func Fn23067(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,l,n,f,o,g,c,b,p,h,q,i,r,s,t int32
var j,u,v,k int32
_=r
d=int32(*_u8(a,uint32(l0)))
if 3<=uint32(d){goto c
}
f=d
d:if f&255!=0{goto e
}
o= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(o)+8)
if g!=0{goto f
}
g:q=int32(*_u8(a,uint32(l0)+1))
i=q& -33
*_u8(a,uint32(l0)+1)=uint8(i)
j=i
h:if j&1==0{goto i
}
u=Fn23065(m,l0,l1,l2,l3,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=u
j:return k
c:e=Fn23068(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e!=0{k=e
goto j
}
n=int32(*_u8(a,uint32(l0)))
f=n
goto d
a:return 0
e:return 4
b:r=Fn22964(m,b,c,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(l0)+1))
j=t
goto h
f:c= *_i32(a,uint32(l0)+64)
b=g
k:if l0!=b{goto l
}
m:h= *_i32(a,uint32(b)+24)
if h!=0{b=h
goto k
}
goto g
l:if c==0{goto b
}
p= *_i32(a,uint32(b)+64)
if p==c{goto b
}
goto m
i:return 8
}
func Fn23098(m*base.Module,l0 int32)int32{a:=m.M
var g,b,d,e,f,h,i,j,k,l,c int32
g=m.G0
b=g-32
m.G0=b
d=7
if l0==0{c=d
goto a
}
e=int32(*_u8(a,uint32(l0)+97))
switch e-109{case 0,9:goto b
case 1,2,3,4,5,6,7,8:goto d
default:}
if e==186{goto b
}
d: *_i32(a,uint32(b)+16)=9018971
f=21
Fn22847(m,f,8657264,b+16)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=190208
*_i32(a,uint32(b))=8900726
Fn22847(m,21,9158234,b)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
c=f
a:m.G0=b+32
return c
b:j=int32(*_u8(a,uint32(l0)+87))
if j!=0{c=d
goto a
}
k= *_i32(a,uint32(l0)+72)
l= *_i32(a,uint32(l0)+64)
c=k&l
goto a
c:return 0
}
func Fn23564(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var F,G,H,b,k,e,I,f,l,n,o,J,K,L,c,p int32
var g,N,h,q,r,O,s,t,P,Q,u,R,v,w,S,x int32
var T,U,V,d,y,i,W,j,z,A,X,B,C,Y,Z,D int32
var aa,E,ab int32
F=m.G0
G=m.G4
if F-G<65536{goto e
}
H=m.G0
m.G0=H-32
if l0!=0{goto f
}
g:ab=m.G0
m.G0=ab+32
return
e:base.Wasm_trap_unreachable()
for{}
f:b=l0
h: *_i32(a,uint32(b)+36)=l1
k= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=k|l2
if k&4096!=0{goto a
}
e= *_i32(a,uint32(b)+20)
if e==0{goto a
}
I= *_i32(a,uint32(e))
if I<=0{goto a
}
f=8
l=e
n=0
i:o= *_i32(a,uint32(f+l))
J=m.G0
K=m.G4
if J-K<65536{goto j
}
L=m.G0
m.G0=L-32
if o!=0{goto k
}
l:R=m.G0
m.G0=R+32
v=n+1
w= *_i32(a,uint32(b)+20)
S= *_i32(a,uint32(w))
if v<S{f=f+16
l=w
n=v
goto i
}
a:x= *_i32(a,uint32(b)+12)
T=m.G0
U=m.G4
if T-U<65536{goto m
}
V=m.G0
m.G0=V-32
if x!=0{goto n
}
d:aa=m.G0
m.G0=aa+32
E= *_i32(a,uint32(b)+16)
if E!=0{b=E
goto h
}
goto g
j:base.Wasm_trap_unreachable()
for{}
k:c=o
o: *_i32(a,uint32(c)+36)=l1
p= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=p|l2
if p&4096!=0{goto b
}
g= *_i32(a,uint32(c)+20)
if g==0{goto b
}
N= *_i32(a,uint32(g))
if N<=0{goto b
}
h=8
q=g
r=0
p:O= *_i32(a,uint32(h+q))
Fn23564(m,O,l1,l2)
a=m.M
s=r+1
t= *_i32(a,uint32(c)+20)
P= *_i32(a,uint32(t))
if s<P{h=h+16
q=t
r=s
goto p
}
b:Q= *_i32(a,uint32(c)+12)
Fn23564(m,Q,l1,l2)
a=m.M
u= *_i32(a,uint32(c)+16)
if u!=0{c=u
goto o
}
goto l
m:base.Wasm_trap_unreachable()
for{}
n:d=x
q: *_i32(a,uint32(d)+36)=l1
y= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=y|l2
if y&4096!=0{goto c
}
i= *_i32(a,uint32(d)+20)
if i==0{goto c
}
W= *_i32(a,uint32(i))
if W<=0{goto c
}
j=8
z=i
A=0
r:X= *_i32(a,uint32(j+z))
Fn23564(m,X,l1,l2)
a=m.M
B=A+1
C= *_i32(a,uint32(d)+20)
Y= *_i32(a,uint32(C))
if B<Y{j=j+16
z=C
A=B
goto r
}
c:Z= *_i32(a,uint32(d)+12)
Fn23564(m,Z,l1,l2)
a=m.M
D= *_i32(a,uint32(d)+16)
if D!=0{d=D
goto q
}
goto d
goto d
}
func Fn23630(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,g,h,i,j,e,d,k,l,n,f,o,c,p,q,r int32
var s int32
_=l
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+16)
i= *_i32(a,uint32(h+l1<<4)+12)
j= *_i32(a,uint32(i))
e=j+1
d= *_i32(a,uint32(b)+108)
k= *_i32(a,uint32(b)+112)
if k<=d{goto c
}
f=1
*_i32(a,uint32(b)+108)=d+f
o= *_i32(a,uint32(b)+104)
c=o+d*20
*_i32(a,uint32(c)+16)=0
*_i32(a,uint32(c)+12)=e
*_i32(a,uint32(c)+8)=f
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c))=102
d:p= *_i32(a,uint32(l0)+8)
Fn23498(m,p,l1,0,l2)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if l1==1{goto a
}
r= *_i32(a,uint32(l0)+8)
Fn23498(m,r,1,0,l2)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
a:return
c:l=Fn23055(m,b,102,l1,1,e)
a=m.M
n=m.ExcPending
if n==0{goto d
}
b:return
}
func Fn23675(m*base.Module,l0 int32)int32{a:=m.M
var A,B,C,b,h,i,D,E,j,d,k,F,f,l,n,G int32
var H,I,c,o,p,J,K,q,e,r,L,g,s,t,N,u int32
var v,w,O,x,y,z,P int32
A=m.G0
B=m.G4
if A-B<65536{goto e
}
C=m.G0
m.G0=C-32
b=l0
h=0
f:i= *_i32(a,uint32(b)+4)
if i&131072!=0{d=52
goto a
}
D= *_i32(a,uint32(b)+12)
if D!=0{d=28
goto a
}
E= *_i32(a,uint32(b)+20)
if E!=0{goto g
}
j=12
h:d=j
a:if i&2048!=0{f=d
goto b
}
k= *_i32(a,uint32(b)+8)
if k==0{f=d
goto b
}
F=Fn37997(m,k)
a=m.M
f=F&1073741823+d+1
b:l=(f+7)& -8
n= *_i32(a,uint32(b)+12)
if n!=0{goto i
}
x=l
j:y=x+h
z= *_i32(a,uint32(b)+16)
if z!=0{b=z
h=y
goto f
}
P=m.G0
m.G0=P+32
return y
e:base.Wasm_trap_unreachable()
for{}
g:j=28
goto h
i:G=m.G0
H=m.G4
if G-H<65536{goto k
}
I=m.G0
m.G0=I-32
c=n
o=0
l:p= *_i32(a,uint32(c)+4)
if p&131072!=0{e=52
goto c
}
J= *_i32(a,uint32(c)+12)
if J!=0{e=28
goto c
}
K= *_i32(a,uint32(c)+20)
if K!=0{goto m
}
q=12
n:e=q
c:if p&2048!=0{g=e
goto d
}
r= *_i32(a,uint32(c)+8)
if r==0{g=e
goto d
}
L=Fn37997(m,r)
a=m.M
g=L&1073741823+e+1
d:s=(g+7)& -8
t= *_i32(a,uint32(c)+12)
if t!=0{goto o
}
u=s
p:v=u+o
w= *_i32(a,uint32(c)+16)
if w!=0{c=w
o=v
goto l
}
O=m.G0
m.G0=O+32
x=v+l
goto j
k:base.Wasm_trap_unreachable()
for{}
m:q=28
goto n
o:N=Fn23675(m,t)
a=m.M
u=N+s
goto p
}
func Fn23749(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,j,k,l,c,n,o,d,p,f,q,r,b,g,e,s int32
var t,u,v,w,x,h,y,z int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
l=int32(*_u8(a,uint32(l0)))
if l==44{goto e
}
f=l0
f:q= *_i32(a,uint32(l2)+12)
if 0<q{goto g
}
a:z=m.G0
m.G0=z+32
return
d:base.Wasm_trap_unreachable()
for{}
e:c=l0
h:n= *_i32(a,uint32(c)+12)
Fn23749(m,n,l1,l2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
d= *_i32(a,uint32(c)+16)
p=int32(*_u8(a,uint32(d)))
if p==44{c=d
goto h
}
f=d
goto f
b:return
g:r= *_i32(a,uint32(l2)+24)
b=r
g=0
i:e=b+10
s=int32(*_u8(a,uint32(e)))
if s&4!=0{goto c
}
t= *_i32(a,uint32(b))
u=Fn23652(m,0,t,f,l1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u!=0{goto c
}
w=int32(*_u16(a,uint32(e)))
x=w|4
*_u16(a,uint32(e))=uint16(x)
c:h=g+1
y= *_i32(a,uint32(l2)+12)
if h<y{b=b+48
g=h
goto i
}
goto a
goto a
}
func Fn23840(m*base.Module,l0 int32){a:=m.M
var e,f,g,d,h,i,j,k,b,l,c,n,o,p,q,r int32
var s,t,u,v,w,x int32
_,_=r,t
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
d= *_i32(a,uint32(l0)+8)
h=int32(*_i16(a,uint32(d)+16))
if 0<=h{goto d
}
k= *_i32(a,uint32(d)+8)
b=k
e:if b==0{goto b
}
Fn23791(m,l0,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c= *_i32(a,uint32(b)+32)
if c==0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[154]))
if n!=0{goto f
}
g:v= *(*int32)(unsafe.Add(a,_consts[155]))
m.T0[v].(func(*base.Module,int32))(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:x=m.G0
m.G0=x+32
return
c:base.Wasm_trap_unreachable()
for{}
d:i=Fn23012(m,l0,0)
a=m.M
j=m.ExcPending
if j==0{b=i
goto e
}
a:return
f:o= *(*int32)(unsafe.Add(a,_consts[156]))
p=m.T0[o].(func(*base.Module,int32)int32)(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=28166848
s= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=s-p
t=28166884
u= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[158]))=u-1
goto g
}
func Fn23933(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,f,g,h,i,b,e,j,k,l,n,o,p int32
var c,q int64
d= *_i32(a,uint32(l0)+8)
f=int32(*_i16(a,uint32(d)+16))
if 0<=f{goto c
}
i= *_i32(a,uint32(d)+8)
b=i
d:if b!=0{goto e
}
f:return
c:g=Fn23012(m,l0,128)
a=m.M
h=m.ExcPending
if h==0{b=g
goto d
}
b:return
e:e= *_i32(a,uint32(b)+4)
if e==0{goto g
}
c= *_i64(a,uint32(b)+16)
if uint64(c)<2{goto a
}
q= *_i64(a,uint32(b)+8)
if uint64(q)<=uint64(c){goto h
}
*_i64(a,uint32(b)+16)=c+1
n=44
*_u8(a,uint32(e+base.I32_wrap_i64(c)))=uint8(n)
a: *_i32(a,uint32(b))=l0
o= *_i32(a,uint32(l2))
Fn23918(m,b,o)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto f
g:j=1
*_u8(a,uint32(b)+24)=uint8(j)
*_i64(a,uint32(b)+8)=100
k=23296
*_u16(a,uint32(b)+25)=uint16(k)
*_i64(a,uint32(b)+16)=1
*_i32(a,uint32(b)+4)=b+26
goto a
h:Fn23405(m,b,44)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
goto a
}
func Fn23991(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,i,b,j,k,g,l,n,o,c,h,d int32
var p,q,r,s,t int64
e=0
p=int64(*_u16(a,uint32(l1)+16))
if int64(1)<<(uint(p)%64)&281474976776193==0{d=e
goto a
}
f=Fn22979(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
b=int32(*_u16(a,uint32(l1)+16))
if b&2==0{goto d
}
j=int32(*_u8(a,uint32(l1)+18))
if j!=1{goto d
}
k= *_i32(a,uint32(l1)+12)
c=k
b:if c<17{d=e
goto a
}
q= *_i64(a,uint32(f))
h= *_i32(a,uint32(l0)+4)
r= *_i64(a,uint32(h)+56)
s= *_i64(a,uint32(f+8))
t= *_i64(a,uint32(h- -64))
d=base.B2i32(q^r|(s^t)==0)
a:return d
c:return 0
d:if b&16!=0{goto e
}
if b&1!=0{d=e
goto a
}
n=Fn22983(m,l1,1)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
c=n
goto b
e:g= *_i32(a,uint32(l1)+12)
if b&1024==0{c=g
goto b
}
l= *_i32(a,uint32(l1))
c=l+g
goto b
}
func Fn24098(m*base.Module,l0 int32){a:=m.M
var i,t,u,v,w,x,c,j,b,k,y,z,A,B,C,d int32
var l,D,n,E,e,F,f,o,G,p,H,I,q,J,g,K int32
var h,r,L,s,N,O int32
i=0
t=m.G0
u=m.G4
if t-u<65536{goto c
}
v=m.G0
m.G0=v-32
w= *_i32(a,uint32(l0))
switch w-4{case 0,5:goto d
default:}
x= *_i32(a,uint32(l0)+36)
if x<=0{goto b
}
c=l0+40
j=i
e:b= *_i32(a,uint32(c))
k=0
y=m.G0
z=m.G4
if y-z<65536{goto f
}
A=m.G0
m.G0=A-32
B= *_i32(a,uint32(b))
switch B-4{case 0,5:goto g
default:}
C= *_i32(a,uint32(b)+36)
if C<=0{goto a
}
d=b+40
l=k
h:D= *_i32(a,uint32(d))
Fn24098(m,D)
a=m.M
n=l+1
E= *_i32(a,uint32(b)+36)
if n<E{d=d+4
l=n
goto h
}
a:I=m.G0
m.G0=I+32
q=j+1
J= *_i32(a,uint32(l0)+36)
if q<J{c=c+4
j=q
goto e
}
b:O=m.G0
m.G0=O+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(l0)+32)
K= *_i32(a,uint32(g)+8)
if K<=0{goto b
}
h=g+12
r=i
i:L= *_i32(a,uint32(h))
*_i32(a,uint32(L)+8)=0
s=r+1
N= *_i32(a,uint32(g)+8)
if s<N{h=h+4
r=s
goto i
}
goto b
f:base.Wasm_trap_unreachable()
for{}
g:e= *_i32(a,uint32(b)+32)
F= *_i32(a,uint32(e)+8)
if F<=0{goto a
}
f=e+12
o=k
j:G= *_i32(a,uint32(f))
*_i32(a,uint32(G)+8)=0
p=o+1
H= *_i32(a,uint32(e)+8)
if p<H{f=f+4
o=p
goto j
}
goto a
goto a
}
func Fn24289(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,b,p,q,r,f,g,c,d,h,i,j,s,t int32
var u,e,k,v int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
m.G0=o-32
*_i32(a,uint32(l4))=0
b=Fn24282(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto d
}
g= *_i32(a,uint32(b)+4)
c= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l4))=0
if c==g{e=81
goto b
}
d=g-c
if uint32(d)<uint32(l1){goto e
}
h=l1
f:if l1!=0{goto g
}
i=d
h:j=m.T0[l2].(func(*base.Module,int32,int32,int32,int32)int32)(m,l3,c+b+16,i,l4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if j!=0{e=j
goto b
}
t= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+12)=t+u
e=0
b:k=e
i:v=m.G0
m.G0=v+32
return k
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:q= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(l0)+20)
if uint32(q)<uint32(r){goto j
}
f=81
k:k=f
goto i
j:f=27
goto k
e:h=d
goto f
g:i=h
goto h
}
func Fn24391(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,p,d,h,b,e,i,f,q,r,s,t,u,v int32
var c,j,k,w,x,y,z,g,A int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
p=int32(*_u8(a,uint32(l0)+17))
if p&1==0{goto e
}
k= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(k))
x= *_i32(a,uint32(w)+28)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,k,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=y
b:A=m.G0
m.G0=A+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:d= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(d)+88)
if h!=0{goto f
}
g:g=0
goto b
f:b=d+40
e=h
i=0
h:f= *_i32(a,uint32(b-4))
if f==0{c=e
goto c
}
q= *_i32(a,uint32(b))
if q!=0{c=e
goto c
}
r= *_i32(a,uint32(f))
s= *_i32(a,uint32(r)+28)
t=m.T0[s].(func(*base.Module,int32,int32)int32)(m,f,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto i
}
v= *_i32(a,uint32(d)+88)
c=v
c:j=i+1
if uint32(j)<uint32(c){b=b+28
e=c
i=j
goto h
}
goto g
a:return 0
i:g=1
goto b
}
func Fn24634(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var h,l,d,e,n,o,f,p,j,a,q,r,g,s,k,b int32
var t,i,u int32
h=0
l=m.G0
d=l-32
m.G0=d
e= *(*int32)(unsafe.Add(c,uint32(l0)+8))
n= *(*int32)(unsafe.Add(c,uint32(e)+4))
*(*int32)(unsafe.Add(c,uint32(e)+4))=l1
o= *(*int32)(unsafe.Add(c,uint32(e)))
f=Fn25508(m,o,h,h)
c=m.M
p=m.ExcPending
if p!=0{goto c
}
if f!=0{goto e
}
r= *(*int32)(unsafe.Add(c,uint32(e)))
g=Fn25499(m,r)
c=m.M
s=m.ExcPending
if s!=0{goto c
}
if g==0{i=h
goto d
}
switch g+905{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto k
case 368:goto l
case 369:goto m
case 370:goto n
case 371:goto o
case 372:goto p
case 373:goto q
case 374:goto r
case 375:goto s
case 376:goto t
case 377:goto u
case 378:goto v
case 379:goto w
case 380:goto x
case 381:goto y
case 382:goto z
case 383:goto A
case 384:goto B
case 386:goto C
case 387:goto D
case 388:goto E
case 389:goto F
case 390:goto G
case 391:goto H
case 392:goto I
case 393:goto J
case 394:goto K
case 395:goto L
case 396:goto M
case 397:goto N
case 398:goto O
case 399:goto P
case 400:goto Q
case 401:goto R
case 402:goto S
case 403:goto T
case 404:goto U
default:}
if g==0{k=8546698
goto V
}
k:k=8984268
V:b=k
a: *(*int32)(unsafe.Add(c,uint32(d)+4))=g
*(*int32)(unsafe.Add(c,uint32(d)))=b
Fn24486(m,l1,9535125,d)
c=m.M
t=m.ExcPending
if t!=0{goto c
}
i=55
d:u= *(*int32)(unsafe.Add(c,uint32(l0)+8))
*(*int32)(unsafe.Add(c,uint32(u)+4))=n
m.G0=d+32
return i
c:return 0
e:switch f+905{case 0:goto W
case 1:goto X
case 2:goto Y
case 3:goto Z
case 4:goto aa
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto ab
case 368:goto ac
case 369:goto ad
case 370:goto ae
case 371:goto af
case 372:goto ag
case 373:goto ah
case 374:goto ai
case 375:goto aj
case 376:goto ak
case 377:goto al
case 378:goto am
case 379:goto an
case 380:goto ao
case 381:goto ap
case 382:goto aq
case 383:goto ar
case 384:goto as
case 386:goto at
case 387:goto au
case 388:goto av
case 389:goto aw
case 390:goto ax
case 391:goto ay
case 392:goto az
case 393:goto aA
case 394:goto aB
case 395:goto aC
case 396:goto aD
case 397:goto aE
case 398:goto aF
case 399:goto aG
case 400:goto aH
case 401:goto aI
case 402:goto aJ
case 403:goto aK
case 404:goto aL
default:}
if f==0{j=8546698
goto aM
}
ab:j=8984268
aM:a=j
b: *(*int32)(unsafe.Add(c,uint32(d)+20))=f
*(*int32)(unsafe.Add(c,uint32(d)+16))=a
Fn24486(m,l1,9534977,d+16)
c=m.M
q=m.ExcPending
if q!=0{goto c
}
i=16
goto d
W:a=8933204
goto b
ac:a=8595096
goto b
X:a=9049275
goto b
Y:a=8849130
goto b
Z:a=9060292
goto b
aa:a=8402354
goto b
ad:a=8932834
goto b
ae:a=8799831
goto b
af:a=8647445
goto b
ag:a=9045665
goto b
ah:a=8941492
goto b
ai:a=9026714
goto b
aj:a=8846342
goto b
ak:a=8782736
goto b
al:a=8671278
goto b
am:a=9215392
goto b
an:a=8735527
goto b
ao:a=8720935
goto b
ap:a=8646998
goto b
aq:a=8646745
goto b
ar:a=9018200
goto b
as:a=8647198
goto b
at:a=8892496
goto b
au:a=8809508
goto b
av:a=8484807
goto b
aw:a=9024240
goto b
ax:a=9049827
goto b
ay:a=8892233
goto b
az:a=9018330
goto b
aA:a=8782116
goto b
aB:a=8846373
goto b
aC:a=9018546
goto b
aD:a=8954436
goto b
aE:a=9049804
goto b
aF:a=9285035
goto b
aG:a=8541680
goto b
aH:a=8647063
goto b
aI:a=8809529
goto b
aJ:a=8742246
goto b
aK:a=8994827
goto b
aL:a=8487519
goto b
f:b=8933204
goto a
l:b=8595096
goto a
g:b=9049275
goto a
h:b=8849130
goto a
i:b=9060292
goto a
j:b=8402354
goto a
m:b=8932834
goto a
n:b=8799831
goto a
o:b=8647445
goto a
p:b=9045665
goto a
q:b=8941492
goto a
r:b=9026714
goto a
s:b=8846342
goto a
t:b=8782736
goto a
u:b=8671278
goto a
v:b=9215392
goto a
w:b=8735527
goto a
x:b=8720935
goto a
y:b=8646998
goto a
z:b=8646745
goto a
A:b=9018200
goto a
B:b=8647198
goto a
C:b=8892496
goto a
D:b=8809508
goto a
E:b=8484807
goto a
F:b=9024240
goto a
G:b=9049827
goto a
H:b=8892233
goto a
I:b=9018330
goto a
J:b=8782116
goto a
K:b=8846373
goto a
L:b=9018546
goto a
M:b=8954436
goto a
N:b=9049804
goto a
O:b=9285035
goto a
P:b=8541680
goto a
Q:b=8647063
goto a
R:b=8809529
goto a
S:b=8742246
goto a
T:b=8994827
goto a
U:b=8487519
goto a
}
func Fn24755(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,f,b,e,j,k,l,c,n,d,o,g,p,q,r,s int32
var t,h int32
i=m.G0
f=16
b=i-f
m.G0=b
e=l0+f
j= *_i32(a,uint32(e)+8)
if uint32(l1)<uint32(j){goto c
}
c=0
d:if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+144)
if d==0{goto a
}
o=int32(*_u8(a,uint32(d)+1075))
if o&64==0{goto a
}
g= *_i32(a,uint32(d)+2064)
if g!=0{goto g
}
r= *(*int32)(unsafe.Add(a,_consts[159]))
if r<=0{goto a
}
h: *_i32(a,uint32(b))=l1
Fn24494(m,d,8443834,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
a:Fn25177(m,e,l1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
h=0
i:m.G0=b+16
return h
c:k= *_i32(a,uint32(e))
l= *_i32(a,uint32(k+l1<<2))
c=l
goto d
e:n= *_i32(a,uint32(c))
if n== -1059136595{h=c
goto i
}
goto f
g:p= *_i32(a,uint32(g)+4)
if p<=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[159]))
if 0<q{goto h
}
goto a
b:return 0
}
func Fn24799(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,F,G,o,p,q,r,d,e,s,h,i,t,H,I,J int32
var u,v,w,x,K,j,L,y,N,f,g,z,k,l,A,O int32
var P,Q,B,C,D,E,R,n,b int32
c=0
if l0==l1{goto f
}
if l0==0{b=c
goto a
}
if l1==0{b=c
goto a
}
F=int32(*_u16(a,uint32(l0)+20))
G=int32(*_u16(a,uint32(l1)+20))
if F!=G{b=c
goto a
}
o=int32(*_u8(a,uint32(l0)+22))
p=1
q=o&p
r=int32(*_u8(a,uint32(l1)+22))
if q!=r&p{b=c
goto a
}
if(o^r)&6!=0{b=c
goto a
}
d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l0)+4)
if q==0{goto g
}
L=Fn37990(m,e,d)
a=m.M
if L!=0{b=c
goto a
}
h:y= *_i32(a,uint32(l0)+16)
N= *_i32(a,uint32(l1)+16)
if y!=N{b=c
goto a
}
if y!=0{goto i
}
f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l1)+8)
if f==0{goto b
}
if g==0{goto b
}
z=int32(*_u8(a,uint32(f)))
if z!=0{goto j
}
E=g
k:R=int32(*_u8(a,uint32(E)))
n=base.B2i32(R==0)
c:b=base.B2i32(n!=0)
a:return b
f:return 1
g:if e==0{goto d
}
if d==0{goto d
}
s=int32(*_u8(a,uint32(e)))
if s!=0{goto l
}
x=d
m:K=int32(*_u8(a,uint32(x)))
j=base.B2i32(K==0)
e:if j!=0{goto h
}
b=c
goto a
d:j=base.B2i32(e|d==0)
goto e
l:h=e+1
i=d
t=s
n:H=int32(*_u8(a,uint32(t)+uint32(_consts[160])))
I=int32(*_u8(a,uint32(i)))
J=int32(*_u8(a,uint32(I)+uint32(_consts[160])))
if H!=J{goto o
}
u=1
v=i+u
w=int32(*_u8(a,uint32(h)))
if w!=0{h=h+u
i=v
t=w
goto n
}
x=v
goto m
o:j=0
goto e
i:return 1
b:n=base.B2i32(f|g==0)
goto c
j:k=f+1
l=g
A=z
p:O=int32(*_u8(a,uint32(A)+uint32(_consts[160])))
P=int32(*_u8(a,uint32(l)))
Q=int32(*_u8(a,uint32(P)+uint32(_consts[160])))
if O!=Q{goto q
}
B=1
C=l+B
D=int32(*_u8(a,uint32(k)))
if D!=0{k=k+B
l=C
A=D
goto p
}
E=C
goto k
q:n=0
goto c
}
func Fn24905(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,h,c,i,d,j,k,l,n,f,o,g,p,q,r,s int32
var t,u,v,w,x,b int32
e=0
h=m.G0
c=h-16
m.G0=c
i=int32(*_u8(a,uint32(l1)+143))
if i&2==e{goto d
}
e: *_i32(a,uint32(l1)+128)=0
b=e
a:m.G0=c+16
return b
f:o=int32(*_u8(a,uint32(l1)+143))
g=Fn24885(m,d,l0,int32(uint32(o&16)>>4),c+12)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if g!=0{b=g
goto a
}
q= *_i32(a,uint32(c)+12)
if q==1{goto g
}
r=int32(*_u8(a,uint32(l1)+143))
if r&8!=0{goto c
}
s=int32(*_u8(a,uint32(l1)+141))
if s&1==0{goto c
}
t= *_i32(a,uint32(l0)+16)
u=Fn24906(m,l0,l1,t)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
b=u
goto a
d:d=l1+88
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j)+28)
if k!=0{goto h
}
l=int32(*_u16(a,uint32(d)+12))
n=int32(*_u16(a,uint32(d)+14))
f=int32(uint32(l&n&32)>>5)
i:if f!=0{goto f
}
goto e
h:f=1
goto i
b:return 0
g: *_i32(a,uint32(l1)+128)=5
b=0
goto a
c:w=Fn24889(m,d,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
b=w
goto a
}
func Fn24949(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,c,f,g int32
d=int32(*_u8(a,uint32(l0)+2))
b=int32(*_u8(a,uint32(d)+uint32(_consts[161])))
e=int32(*_u8(a,uint32(l0)+1))
c=int32(*_u8(a,uint32(e)+uint32(_consts[161])))
f=int32(*_u8(a,uint32(l0)))
g=int32(*_u8(a,uint32(f)+uint32(_consts[161])))
switch g-102{case 0:goto c
default:case 13:goto d
case 17:goto e
}
a:return 0
d:if c!=99{goto b
}
if b!=112{goto b
}
return 24604216
e:if c!=115{goto a
}
if b!=115{goto a
}
return 24604632
c:if c!=116{goto a
}
if b!=112{goto a
}
return 24603704
b:if c!=109{goto a
}
if b!=98{goto a
}
return 24604248
}
func Fn24995(m*base.Module,l0 int32){a:=m.M
var b,c,n,o,h,d,e,p,q,r,i,j,k,f,l,g int32
b= *_i32(a,uint32(l0))
c=l0+16
if b==c{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[n].(func(*base.Module,int32))(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0))=c
h=c
c:d= *_i32(a,uint32(l0)+4)
e=l0+24
if d==e{goto d
}
p= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[p].(func(*base.Module,int32))(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+4)=e
r= *_i32(a,uint32(l0))
i=r
j=e
e: *_i64(a,uint32(l0)+8)=8589934592
k=0
f=i
f: *_i32(a,uint32(f))= -1
l=k+1
g= *_i32(a,uint32(l0)+12)
if uint32(l)<uint32(g){k=l
f=f+4
goto f
}
if g!=0{goto g
}
h:return
b:h=b
goto c
a:return
d:i=h
j=d
goto e
g:base.MemoryFill(m,j,int32(0),g)
goto h
}
func Fn25062(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,k,g,h,l,v,w,x,n,o,p,q,y,i,b,r int32
var s,z,c,A,d,t,B,C,D,e,E,u,j int32
var F,G,H int64
*_i64(a,uint32(l1))=0
f=8796765
if l0==0{goto c
}
k=int32(*_u8(a,uint32(l0)))
if k!=0{goto d
}
q=f
e:y=int32(*_u8(a,uint32(q)))
i=base.B2i32(y==0)
a:if i==0{goto f
}
*_i64(a,uint32(l1))= -1
return 0
c:i=base.B2i32(l0|f==0)
goto a
d:g=l0+1
h=f
l=k
g:v=int32(*_u8(a,uint32(l)+uint32(_consts[160])))
w=int32(*_u8(a,uint32(h)))
x=int32(*_u8(a,uint32(w)+uint32(_consts[160])))
if v!=x{goto h
}
n=1
o=h+n
p=int32(*_u8(a,uint32(g)))
if p!=0{g=g+n
h=o
l=p
goto g
}
q=o
goto e
h:i=0
goto a
f:b=l0
i:r=44
s=Fn37989(m,b,r)
a=m.M
z=int32(*_u8(a,uint32(s)))
if z==r{goto j
}
c=0
k:if c!=0{goto l
}
A=Fn37997(m,b)
a=m.M
d=A
m:if d!=0{goto n
}
o:if c!=0{b=c+1
goto i
}
H= *_i64(a,uint32(l1))
if H==0{goto p
}
u=0
q:j=u
b:return j
j:c=s
goto k
l:d=c-b
goto m
n:t=1
if 4294967290<=uint32(d-8){goto r
}
e=0
s:if e==0{j=t
goto b
}
E= *_i32(a,uint32(e)+4)
if E==0{j=t
goto b
}
F= *_i64(a,uint32(l1))
G= *_i64(a,uint32(e)+8)
*_i64(a,uint32(l1))=F|G
goto o
r:B= *_i32(a,uint32(d<<2)+uint32(_consts[163]))
C=m.T0[B].(func(*base.Module,int32)int32)(m,b)
a=m.M
D=m.ExcPending
if D==0{e=C
goto s
}
return 0
p:u=43
goto q
}
func Fn25096(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var C,D,b,c,i,j,d,k,E,F,l,n,o,G,p,q int32
var e,r,H,I,s,t,u,f,J,K,v,L,N,w,x,g int32
var y,O,P,z,A,B,Q,R,h int32
C=0
D=m.G0
b=D-16
m.G0=b
*_u8(a,uint32(l4))=uint8(C)
c=l0+4
e:i=0
j= *_i32(a,uint32(c))
if j==i{goto f
}
d=j
k=i
g:E= *_i32(a,uint32(d)+12)
F= *_i32(a,uint32(d)+8)
l=E+k-F
n= *_i32(a,uint32(d))
if n!=0{d=n
k=l
goto g
}
o=l
h:if uint32(l3)<=uint32(o){goto b
}
G= *_i32(a,uint32(l1)+4)
p=0
q= *_i32(a,uint32(c))
if q==p{goto i
}
e=q
r=p
j:H= *_i32(a,uint32(e)+12)
I= *_i32(a,uint32(e)+8)
s=H+r-I
t= *_i32(a,uint32(e))
if t!=0{e=t
r=s
goto j
}
u=s
k:f=Fn24304(m,G,l2,c,l3-u,b+12)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if f!=0{goto l
}
N= *_i32(a,uint32(b)+12)
if N!=0{goto e
}
w=0
x= *_i32(a,uint32(c))
if x==w{goto m
}
g=x
y=w
n:O= *_i32(a,uint32(g)+12)
P= *_i32(a,uint32(g)+8)
z=O+y-P
A= *_i32(a,uint32(g))
if A!=0{g=A
y=z
goto n
}
B=z
o:if uint32(l3)<=uint32(B){goto b
}
Fn24486(m,l2,8723848,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
h=15
c:m.G0=b+16
return h
d:h=0
goto c
b:R=1
*_u8(a,uint32(l4))=uint8(R)
goto d
f:o=0
goto h
i:u=0
goto k
a:return 0
l:if f==81{goto d
}
if uint32(f)<=101{goto p
}
v=8646096
q: *_i32(a,uint32(b))=v
Fn24486(m,l2,8626711,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h=15
goto c
p:K= *_i32(a,uint32(f<<2)+uint32(_consts[164]))
v=K
goto q
m:B=0
goto o
}
func Fn25097(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,d,e,f,k,g,h,l,n,o,p,i,q,r,s int32
var c int32
j=m.G0
b=j-16
m.G0=b
d= *_i32(a,uint32(l0)+40)
if d!=0{goto c
}
p=0
*_u8(a,uint32(b)+11)=uint8(p)
i=30
q=Fn24281(m,l0+4,b+11,1,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{c=i
goto a
}
s= *_i32(a,uint32(b)+12)
if s!=1{c=i
goto a
}
d:c=0
a:m.G0=b+16
return c
c:e= *_i32(a,uint32(d))
f=Fn37997(m,e)
a=m.M
if 256<=uint32(f){goto e
}
g=30
h=f+1
l=Fn24281(m,l0+4,e,h,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l!=0{c=g
goto a
}
o= *_i32(a,uint32(b)+12)
if o==h{goto d
}
c=g
goto a
e:Fn24486(m,l1,8933897,0)
a=m.M
k=m.ExcPending
if k==0{c=11
goto a
}
b:return 0
}
func Fn25199(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
c= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[c].(func(*base.Module,int32))(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+4)
f= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+8)
Fn25407(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+8)
k= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[k].(func(*base.Module,int32))(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+12)
o= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[o].(func(*base.Module,int32))(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+16)
r= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[r].(func(*base.Module,int32))(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+20)
u= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[u].(func(*base.Module,int32))(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+24)
x= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[x].(func(*base.Module,int32))(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+28)
A= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[A].(func(*base.Module,int32))(m,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+32)
D= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[D].(func(*base.Module,int32))(m,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[F].(func(*base.Module,int32))(m,l0)
a=m.M
G=m.ExcPending
if G==0{goto c
}
a:return
}
func Fn25226(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
Fn24796(m,l0+4)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
Fn24664(m,l0)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+8)
e= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[e].(func(*base.Module,int32))(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
g= *_i32(a,uint32(l0)+12)
h= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[h].(func(*base.Module,int32))(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
j= *_i32(a,uint32(l0)+16)
k= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[k].(func(*base.Module,int32))(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
n= *_i32(a,uint32(l0)+20)
o= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[o].(func(*base.Module,int32))(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
q= *_i32(a,uint32(l0)+24)
r= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[r].(func(*base.Module,int32))(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
t= *_i32(a,uint32(l0)+28)
u= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[u].(func(*base.Module,int32))(m,t)
a=m.M
v=m.ExcPending
if v==0{w=0
*_u8(a,uint32(l0)+36)=uint8(w)
*_i64(a,uint32(l0)+28)=0
x=int32(*_u8(a,uint32(l0)+37))
y=x&252
*_u8(a,uint32(l0)+37)=uint8(y)
return
}
a:return
}
func Fn25320(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,l,b,c,n,o,d,e,p,h,i,f,q,r,s int32
var t,g,u int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
b=l-16
m.G0=b
*_i32(a,uint32(l4))=0
c= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+36)=l1
o= *_i32(a,uint32(c)+108)
if o==1{goto d
}
e:q= *_i32(a,uint32(c))
r= *_i32(a,uint32(q)+80)
s=m.T0[r].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=s
b:u= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(u)+36)=n
m.G0=b+16
return g
c:base.Wasm_trap_unreachable()
for{}
d:d=0
*_u8(a,uint32(b)+15)=uint8(d)
e=Fn25319(m,l0,l1,d,d,b+15)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=int32(*_u8(a,uint32(b)+15))
if h!=0{goto f
}
i=81
g:if e!=0{goto h
}
f=i
i:if e!=0{g=f
goto b
}
if h==0{g=f
goto b
}
goto e
a:return 0
f:i=0
goto g
h:f=e
goto i
}
func Fn25354(m*base.Module,l0 int32){a:=m.M
var z,e,k,l,n,o,b,A,B,c,C,f,D,E,g,p int32
var q,F,G,H,r,s,t,u,h,v,i,j,w,d,x,y int32
var I,J int32
_=C
z=m.G0
e=z-16
m.G0=e
k= *_i32(a,uint32(l0)+40)
if k!=0{goto f
}
g:n= *_i32(a,uint32(l0)+20)
if n==0{goto a
}
o= *_i32(a,uint32(n)+188)
if o==0{goto a
}
b=o
h:A= *_i32(a,uint32(b))
if A!=922961{goto i
}
c=b+20
C=Fn37806(m,c)
a=m.M
f=0
*_i32(a,uint32(b)+44)=f
D=int32(*_u8(a,uint32(b)+48))
E=D&254
*_u8(a,uint32(b)+48)=uint8(E)
g= *_i32(a,uint32(c))
p=g&128
q=g&15
if q==f{i=f
j=f
goto b
}
F=28255056
G= *(*int32)(unsafe.Add(a,_consts[165]))
if G!=F{goto j
}
k:H= *(*int32)(unsafe.Add(a,_consts[166]))
r= *_i32(a,uint32(c)+4)
if H!=r&1073741823{goto c
}
if g&3!=1{goto d
}
s= *_i32(a,uint32(c)+20)
if s==0{goto d
}
*_i32(a,uint32(c)+20)=s-1
l:y= *_i32(a,uint32(l0)+40)
if y==0{goto a
}
I=int32(*_u8(a,uint32(y)+4))
if I&16==0{goto a
}
Fn24449(m,l0,4)
a=m.M
J=m.ExcPending
if J!=0{goto m
}
a:m.G0=e+16
return
f:l= *_i32(a,uint32(k)+160)
if l!=0{b=l
goto h
}
goto g
i: *_i32(a,uint32(e))=b
Fn24486(m,l0,9067878,e)
a=m.M
B=m.ExcPending
if B==0{goto a
}
m:return
c:goto l
b:w=b+24
n:d= *_i32(a,uint32(w))
if d==d{goto o
}
x=d
p: *_i32(a,uint32(w))=x
if d!=d{goto n
}
if q==0{goto e
}
if p==0{goto e
}
*_i32(a,uint32(j)+80)=0
e:goto c
j:Fn37797(m)
a=m.M
goto k
d:if p!=0{goto q
}
r:t=r<<1&(g<<29)>>31&2147483647
u= *_i32(a,uint32(c)+12)
h= *_i32(a,uint32(c)+16)
*_i32(a,uint32(u))=h
v=28255056
if h==28255128{i=t
j=v
goto b
}
*_i32(a,uint32(h-4))=u
i=t
j=v
goto b
q: *(*int32)(unsafe.Add(a,_consts[167]))=b+36
goto r
o:x=i
goto p
}
func Fn25370(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,b,c,g,l,e,h,f,n,i,o,p,j,q,r,s int32
var t,d int32
k=m.G0
b=k-16
m.G0=b
c= *_i32(a,uint32(l4))
if c==0{goto a
}
if l0== -1{goto a
}
g= *_i32(a,uint32(c)+16)
if g==0{goto a
}
l= *_i32(a,uint32(g)+220)
if l0==l{e=1
goto d
}
a:e=0
d:h= *_i32(a,uint32(c)+16)
f=h+e<<2+208
n= *_i32(a,uint32(f))
i=Fn25192(m,h,8746260)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if i==0{d= -1
goto c
}
p= *_i32(a,uint32(i)+72)
*_i32(a,uint32(f))=p
j=Fn24341(m,c,e,l1,l2,0,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(f))=n
if j!=0{goto e
}
r= *_i32(a,uint32(b)+12)
Fn24485(m,c,4,l1,r)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(b)+12)
d=t
c:m.G0=b+16
return d
b:return 0
e:if j==81{d= -6
goto c
}
d= -1
goto c
}
func Fn25429(m*base.Module,l0 int64)int32{b:=m.M
var c,k,a,f,d,h,l,n,e int32
var g,i,j int64
c=0
k=m.G0
a=k-16
m.G0=a
if l0==0{e=c
goto a
}
if l0<0{goto c
}
if a==0{f=c
goto b
}
if l0<0{f=c
goto b
}
if l0!=0{goto d
}
j=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=j
*(*int64)(unsafe.Add(b,uint32(a)))=j
e:f=a
b:d=0
h=Fn14049(m,d,d,d,d,f)
b=m.M
l=m.ExcPending
if l!=0{goto f
}
if h==0{e=c
goto a
}
n= *(*int32)(unsafe.Add(b,_consts[68]))
e=0-(base.B2i32(h!= -1)|base.B2i32(n!=27))
a:m.G0=a+16
return e
c: *(*int32)(unsafe.Add(b,_consts[68]))=28
e= -1
goto a
d:g=1000
i=base.I64_div_u_s(l0,g)
*(*int64)(unsafe.Add(b,uint32(a)))=i
*(*int64)(unsafe.Add(b,uint32(a)+8))=(l0-i*g)*g
goto e
f:return 0
}
func Fn25494(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,h,c,i,j,k,l,t,f,u,n,d,o,p,q int32
var r,s,v,e int32
b= *_i32(a,uint32(l1))
g=16384
h=b+256
if uint32(g)<=uint32(h){goto c
}
c=h
d:if uint32(c)<=uint32(b){goto e
}
i= *_i32(a,uint32(l0)+1284)
if i==0{goto f
}
k=i
g:l= -902
t= *_i32(a,uint32(l0)+1352)
f=m.T0[k].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,c,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if c<f{e=l
goto a
}
n= *_i32(a,uint32(l1))
if f<n{e=l
goto a
}
d=f
o=n
h:if d< -900{e=d
goto a
}
p=d
q=o
i:r=0
s=p-q
Fn25459(m,l0+332,l1,s,r)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(l1)+12)=s
e=r
a:return e
c:c=g
goto d
e:d=b
o=b
goto h
f:j= *_i32(a,uint32(l0)+1280)
if j==0{p=b
q=b
goto i
}
k=j
goto g
b:return 0
}
func Fn25508(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,i,j,f,b,k,g,l,h,n,o,p int32
var c,q int64
d=l1
e=d&1
if e==0{goto b
}
i= *_i32(a,uint32(l0)+1460)
j= *_i32(a,uint32(l0)+1464)
if!(uint32(i)<uint32(j)){return-904
}
b:f=l0+1332
b=Fn25565(m,f,96)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto c
}
c=0
*_i64(a,uint32(b)+85)=c
*_i64(a,uint32(b)+80)=c
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+56)=c
g=0
*_u16(a,uint32(b)+10)=uint16(g)
*_u8(a,uint32(b)+9)=uint8(d)
l=6
*_u8(a,uint32(b)+8)=uint8(l)
*_i64(a,uint32(b))=8
if l2==g{goto d
}
q= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+12)=q
e:h=Fn25482(m,l0,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if h!=0{goto f
}
if e!=0{goto g
}
h:return 0
a:return 0
c:return-901
d: *_i64(a,uint32(b)+12)=0
goto e
f:Fn25566(m,f,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return h
g:p= *_i32(a,uint32(l0)+1460)
*_i32(a,uint32(l0)+1460)=p+1
goto h
}
func Fn25951(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,d,h,e,i,f int32
var c int64
*_i32(a,uint32(l2))=0
g=15
if 1<uint32(l0){f=g
}else{if 3<uint32(l1){f=g
}else{b=Fn38022(m,48)
a=m.M
if b!=0{c=0
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+44)=16704
*_i32(a,uint32(b)+40)=16705
*_i32(a,uint32(b)+36)=16706
*_i32(a,uint32(b)+32)=16707
d=Fn38022(m,984)
a=m.M
*_i32(a,uint32(b)+4)=d
if d==0{Fn38023(m,b)
a=m.M
h=0
}else{base.MemoryFill(m,d,int32(0),int32(984))
h=b
}
e=h
}else{e=0
}
*_i32(a,uint32(l2))=e
if e!=0{i=0
}else{i=26
}
f=i
}
}
return f
}
func Fn26040(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
var l,n,o,p,q,r int64
b= *_i32(a,uint32(l0)+348)
l= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+64)=l
n= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+80)=n
o= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+56)=o
p= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+72)=p
c= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+96)=c
d= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+100)=d
e= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(b)+104)=e
f= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(b)+108)=f
*_i32(a,uint32(b)+404)=b
g= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+448)=g
h= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+452)=h
i= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+456)=i
j= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+460)=j
q= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(b)+132)=q
r= *_i64(a,uint32(l0)+68)
*_i64(a,uint32(b)+124)=r
k= *_i32(a,uint32(l0)+384)
*_i32(a,uint32(b)+440)=k
return
}
func Fn26095(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,d,e,f,g,b,h,k,l,n,o,p,c,i int32
j=m.G0
d=j-16
m.G0=d
if l0==0{goto c
}
if l1==0{c=8
goto b
}
e= *_i32(a,uint32(l0)+4)
if e==0{goto a
}
f= *_i32(a,uint32(l0)+24)
if f==0{goto a
}
g= *_i32(a,uint32(e)+20)
if g==0{goto a
}
b=g
d:h= *_i32(a,uint32(b))
if h==0{goto e
}
f:if l1!=h{goto g
}
*_i32(a,uint32(d)+12)=l2
l= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(b+4))
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l,l2)
a=m.M
p=m.ExcPending
if p!=0{goto h
}
c=o
b: *_i32(a,uint32(l0)+8)=c
i=c
i:m.G0=d+16
return i
c:i=8
goto i
a:c=1
goto b
j: *_i32(a,uint32(f))=9314142
goto a
e:k= *_i32(a,uint32(b+4))
if k==0{goto j
}
goto f
g:b=b+8
goto d
h:return 0
}
func Fn26146(m*base.Module,l0 int32){a:=m.M
var w,c,j,k,x,f,l,y,d,n,b,o,p,q,g,r int32
var h,s,t,i,u,e,v int32
w= *_i32(a,uint32(l0)+uint32(_consts[168]))
c= *_i32(a,uint32(w)+36)
j=c+2
k=int32(base.Ui32(int32(4096))>>(uint(j)%32))
*_i32(a,uint32(l0)+uint32(_consts[169]))=k
x= *_i32(a,uint32(l0)+480)
f= -1
l=int32(int64(f<<(uint(c)%32))^int64(f))
y= *_i32(a,uint32(l0)+484)
d=(l+y)>>(uint(c)%32)
n=f
for{b=n+1
if k<<(uint(b)%32)<d{n=b
continue
}
break
break
}
*_i32(a,uint32(l0)+uint32(_consts[170]))=b
o=64
if o<=d{p=o
}else{p=d
}
q= -1
for{g=q+1
if int32(1)<<(uint(g)%32)<p{q=g
continue
}
break
break
}
*_i32(a,uint32(l0)+uint32(_consts[171]))=g
r=64
h=(x+l)>>(uint(c)%32)
if r<=h{s=r
}else{s=h
}
t= -1
for{i=t+1
if int32(1)<<(uint(i)%32)<s{t=i
continue
}
break
break
}
*_i32(a,uint32(l0)+uint32(_consts[172]))=i
u= -1
for{e=u+1
if int32(base.Ui32(int32(9437184))>>(uint(j<<1)%32))<<(uint(e)%32)<h*d{u=e
continue
}
break
break
}
if b<e{v=e
}else{v=b
}
*_i32(a,uint32(l0)+uint32(_consts[173]))=v
return
}
func Fn26216(m*base.Module,l0 int32){a:=m.M
var b,f,g,p,h,q,i,j,r,c,d,k,s,l,t,e int32
var u,v,n,o int32
b=0
for{if b!=132{f=b+(l0+13856)
g= *_i32(a,uint32(f)+20)
if g!=0{p= *_i32(a,uint32(g-4))
Fn38023(m,p)
a=m.M
}else{}
*_i32(a,uint32(f)+20)=0
b=b+44
continue
}
break
break
}
h= *_i32(a,uint32(l0)+uint32(_consts[174]))
if h!=0{q= *_i32(a,uint32(h-4))
Fn38023(m,q)
a=m.M
}else{}
i=0
*_i32(a,uint32(l0)+uint32(_consts[174]))=i
j= *_i32(a,uint32(l0)+uint32(_consts[175]))
if j!=0{r= *_i32(a,uint32(j-4))
Fn38023(m,r)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[175]))=0
c=i
for{if c!=132{d=l0+c
k= *_i32(a,uint32(d)+uint32(_consts[176]))
if k!=0{s= *_i32(a,uint32(k-4))
Fn38023(m,s)
a=m.M
}else{}
l= *_i32(a,uint32(d)+uint32(_consts[177]))
if l!=0{t= *_i32(a,uint32(l-4))
Fn38023(m,t)
a=m.M
}else{}
*_i64(a,uint32(d)+uint32(_consts[176]))=0
c=c+44
continue
}
break
break
}
e=l0+13996
if e==0{}else{u= *_i32(a,uint32(l0)+uint32(_consts[178]))
if u!=0{v= *_i32(a,uint32(l0)+uint32(_consts[179]))
Fn26114(m,v)
a=m.M
}else{}
n= *_i32(a,uint32(l0)+uint32(_consts[180]))
if n!=0{Fn26177(m,n)
a=m.M
}else{}
o= *_i32(a,uint32(l0)+uint32(_consts[181]))
if o!=0{Fn26180(m,o)
a=m.M
}else{}
Fn26182(m,e)
a=m.M
base.MemoryFill(m,e,int32(0),int32(148))
}
return
}
func Fn27125(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,e,q,r,s,f,g,t,h,i,j,u,k,v,w,x int32
var y,l,b,z,J,A,B,C,D,n,E,F,G,o,c,d int32
var H,I,K,L int32
p=8
e=l0+p
q=int32(*_u16(a,uint32(e)+20))
r=int32(uint32(q)>>(uint(p)%32))
s= *_i32(a,uint32(e)+16)
g=l1
h=l2<<2
j= -1
k=q
f=g
t=h
i=j
u=k
for{v=int32(*_u16(a,uint32(f)))
w=1
x=int32(uint32(r*int32(uint32(v)>>6))>>(uint(w)%32))
y=2
l=i+w
b=t-4
if uint32(int32(uint32(s)>>16))<uint32(x+b){g=f+y
h=b
j=l
k=x+(l2-i)<<(uint(y)%32)-8
f=g
t=h
i=j
u=k
continue
}
break
break
}
z=int32(uint32(r*int32(uint32(v)>>6))>>1)
Fn27038(m,e,s-(z+b)<<16,u-z-b)
a=m.M
J=int32(*_u8(a,uint32(l0)+32))
if J!=0{A=0
B=l2-2
if uint32(B)<=uint32(l2){C=B
}else{C=A
}
D=1
n=l1+l2<<(uint(D)%32)
E=int32(*_u16(a,uint32(n)))
F=4
G=int32(uint32(E)>>(uint(F)%32))+base.B2i32(3<uint32(l2))+F
o=A
c=l1
for{d=int32(*_u16(a,uint32(c)))
if o<base.I32_extend8_s(l){H=d+(32768-d)>>(uint(G)%32)
}else{H=d-int32(uint32(d)>>(uint(G)%32))
}
*_u16(a,uint32(c))=uint16(H)
I=o+1
if C+D!=I{o=I
c=c+2
continue
}
break
break
}
K=int32(*_u16(a,uint32(n)))
L=K+base.B2i32(uint32(E)<32)
*_u16(a,uint32(n))=uint16(L)
}else{}
return l
}
func Fn27158(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,e,r,s,t,f,g,u,h,i,j,v,k,w,x,y int32
var z,l,b,A,I,n,B,C,o,D,E,F,c,p,d,G int32
var H,J,K int32
q=8
e=l0+q
r=int32(*_u16(a,uint32(e)+20))
s=int32(uint32(r)>>(uint(q)%32))
t= *_i32(a,uint32(e)+16)
g=l1
h=l2<<2
j= -1
k=r
f=g
u=h
i=j
v=k
for{w=int32(*_u16(a,uint32(f)))
x=1
y=int32(uint32(s*int32(uint32(w)>>6))>>(uint(x)%32))
z=2
l=i+x
b=u-4
if uint32(int32(uint32(t)>>16))<uint32(y+b){g=f+z
h=b
j=l
k=y+(l2-i)<<(uint(z)%32)-8
f=g
u=h
i=j
v=k
continue
}
break
break
}
A=int32(uint32(s*int32(uint32(w)>>6))>>1)
Fn27038(m,e,t-(A+b)<<16,v-A-b)
a=m.M
I=int32(*_u8(a,uint32(l0)+32))
if I!=0{n=1
B=l2-n
if B<=n{C=n
}else{C=B
}
o=l1+l2<<1
D=int32(*_u16(a,uint32(o)))
E=4
F=int32(uint32(D)>>(uint(E)%32))+base.B2i32(3<l2)+E
c=l1
p=0
for{d=int32(*_u16(a,uint32(c)))
if p<base.I32_extend8_s(l){G=d+(32768-d)>>(uint(F)%32)
}else{G=d-int32(uint32(d)>>(uint(F)%32))
}
*_u16(a,uint32(c))=uint16(G)
H=p+1
if C!=H{c=c+2
p=H
continue
}
break
break
}
J=int32(*_u16(a,uint32(o)))
K=J+base.B2i32(uint32(D)<32)
*_u16(a,uint32(o))=uint16(K)
}else{}
return l
}
func Fn27225(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,i,j,k,l,n,o,p,q,r,s,c,d,f int32
var t,u,v,e int32
_=u
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+8)
i=Fn37980(m,h,b+12,10)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if l1==0{goto d
}
n=0
*_u8(a,uint32(l1))=uint8(n)
o= *_i32(a,uint32(l0)+8)
p=int32(*_u8(a,uint32(o)))
if p!=0{goto b
}
q= *_i32(a,uint32(b)+12)
r=int32(*_u8(a,uint32(q)))
f=r
e:t= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=base.I32_extend8_s(f)
*_i32(a,uint32(b))=t
u=Fn37958(m,l1,200,9828206,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f:e=0
c:m.G0=b+16
return e
a:return 0
b:s= *_i32(a,uint32(b)+12)
c=int32(*_u8(a,uint32(s)))
if c!=0{goto g
}
d=i
h:if l1==0{e=d
goto c
}
if c==0{e=d
goto c
}
f=c
goto e
d:k= *_i32(a,uint32(l0)+8)
l=int32(*_u8(a,uint32(k)))
if l==0{goto f
}
goto b
g:d=0
goto h
}
func Fn27226(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,i,j,k,l,n,o,p,q,r,s,c,d,f int32
var t,u,v,e int32
_=u
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+8)
i=Fn37981(m,h,b+12,10)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if l1==0{goto d
}
n=0
*_u8(a,uint32(l1))=uint8(n)
o= *_i32(a,uint32(l0)+8)
p=int32(*_u8(a,uint32(o)))
if p!=0{goto b
}
q= *_i32(a,uint32(b)+12)
r=int32(*_u8(a,uint32(q)))
f=r
e:t= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=base.I32_extend8_s(f)
*_i32(a,uint32(b))=t
u=Fn37958(m,l1,200,9828206,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f:e=0
c:m.G0=b+16
return e
a:return 0
b:s= *_i32(a,uint32(b)+12)
c=int32(*_u8(a,uint32(s)))
if c!=0{goto g
}
d=i
h:if l1==0{e=d
goto c
}
if c==0{e=d
goto c
}
f=c
goto e
d:k= *_i32(a,uint32(l0)+8)
l=int32(*_u8(a,uint32(k)))
if l==0{goto f
}
goto b
g:d=0
goto h
}
func Fn27556(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,b,j,c,k,l,d,n,o,p,e,q,f,r,g,s int32
var t,h int32
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0))
c=l1+l4*1336
k= *_i32(a,uint32(c+20))
l= *_i32(a,uint32(c+24))
d=int32(*_u8(a,uint32(l3<<2+24791040+k<<1+l)))
n= *_i32(a,uint32(j+d*56)+uint32(_consts[182]))
o= *_i32(a,uint32(l2)+16)
p= *_i32(a,uint32(l2))
e=int32(*_u8(a,uint32(d)+uint32(_consts[183])))
if l5!=0{q= *_i32(a,uint32(l1)+uint32(_consts[184]))
f=1
r= *_i32(a,uint32((q<<(uint(f)%32)-16)&-4)+uint32(_consts[185]))
g=int32(uint32(r)>>(uint(f)%32))
}else{g=25355360
}
s=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,p,o,g,0,b+12)
a=m.M
t=m.ExcPending
if t!=0{return 0
}
m.G0=b+16
h=1
return int32(uint32(s+h<<(uint(e)%32)>>(uint(h)%32))>>(uint(e)%32))
}
func Fn27722(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){j:=m.M
var c,k,l,n,a,o,d,e,f,g,b,h,p,q,i,r int32
c=0
if c<l3{k=l3
}else{k=c
}
l=0
if l<l2{n=l2
}else{n=l
}
a=1
o=l2<<(uint(a)%32)
d=l4<<(uint(a)%32)
e=l1<<(uint(a)%32)
f=l0<<(uint(a)%32)
g=c
for{if base.B2i32(g==k)==0{b=0
h=n
for{if h!=0{p=int32(*(*uint16)(unsafe.Add(j,uint32(b+e))))
q=int32(*(*uint16)(unsafe.Add(j,uint32(d+b))))
i=1
r=int32(uint32(p+q+i)>>(uint(i)%32))
*(*uint16)(unsafe.Add(j,uint32(b+f)))=uint16(r)
b=b+2
h=h-i
continue
}
break
break
}
d=d+l5<<(uint(a)%32)
e=e+o
f=f+o
g=g+1
continue
}
break
break
}
return
}
func Fn29171(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var f,b,g,r,s,c,t,u,v,w,x,h,y,i,j,z int32
var k,A,B,d,l,C,D,e,E,n,F,o,p,G,q int32
f=0
b= *_i32(a,uint32(l6)+4)
g= *_i32(a,uint32(l6))
r=int32(*_u8(a,uint32(g)+28))
s=int32(*_u8(a,uint32(g)+61))
c=b+l0*1336
t=int32(*_u8(a,uint32(c+356)))
u=int32(*_u8(a,uint32(c+357)))
v= *_i32(a,uint32(b)+uint32(_consts[186]))
w= *_i32(a,uint32(v))
x=int32(*_u8(a,uint32(w)+2))
h=b+l0*72
y= *_i32(a,uint32(h)+24)
i= *_i32(a,uint32(h)+40)
j=2
z= *_i32(a,uint32(c+252))
k= *_i32(a,uint32(c+268))
Fn26774(m,b+224,r,s,t,u,l5,x,f,f,5,y+(i*l2+l3)<<(uint(j)%32),i,z+(k*l2+l3)<<(uint(j)%32),k,l3,l2,l0)
a=m.M
A=m.ExcPending
if A!=0{return
}
B=int32(*_u8(a,uint32(l6)+8))
d=2
l=l5<<(uint(d)%32)
C= *_i32(a,uint32(l)+uint32(_consts[187]))
D= *_i32(a,uint32(l)+uint32(_consts[188]))
e=b+l0*72
E= *_i32(a,uint32(e))
n=int32(*_u8(a,uint32(l4)+uint32(_consts[189])))
F= *_i32(a,uint32(e)+24)
o= *_i32(a,uint32(e)+40)
p=b+l0*1336
G= *_i32(a,uint32(p+252))
q= *_i32(a,uint32(p+268))
Fn27598(m,b,C,D,E+(l2*n+l3)<<3,n,F+(o*l2+l3)<<(uint(d)%32),o,G+(q*l2+l3)<<(uint(d)%32),q,l0,l4,l3,l2,0,B)
a=m.M
return
}
func Fn29189(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 int32){a:=m.M
var e,b,c,f,g,j,d,h,i,k int32
var l,n,o,p,q float64
e=l0
b=0
for{if l4!=b{c=e
f=l4
g=l2
for{if f!=0{l= *_f64(a,uint32(l2+b<<3))
n= *_f64(a,uint32(g))
o= *_f64(a,uint32(c))
*_f64(a,uint32(c))=base.F64_add(base.F64_mul(l,n),o)
j=8
c=c+j
f=f-1
g=g+j
continue
}
break
break
}
e=e+l4<<3
b=b+1
continue
}
break
break
}
d=l1
h=l2
i=l4
for{if i!=0{p= *_f64(a,uint32(h))
q= *_f64(a,uint32(d))
*_f64(a,uint32(d))=base.F64_add(base.F64_mul(p,l3),q)
k=8
d=d+k
h=h+k
i=i-1
continue
}
break
break
}
return
}
func Fn29560(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var p,b,q,g,r,s,t,d,u,v,w,c,h,i,x,y int32
var z,A,B,C int32
var e,f,j,k,l,D,E,n,o int64
p=m.G0
b=p-48
m.G0=b
e=0
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+32)=e
q=1
*_u8(a,uint32(b)+40)=uint8(q)
g=l0+224
if l7==0{goto b
}
c:d=0
u= *_i32(a,uint32(l1)+uint32(_consts[190]))
v= *_i32(a,uint32(base.B2i32(u==d)<<2)+uint32(_consts[191]))
m.T0[v].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32))(m,l1,l2,l0,g,l4,l5,b+8,b+16,b+40,b+32,d,d,d)
a=m.M
w=m.ExcPending
if w!=0{goto d
}
c=b+8
h= *_i32(a,uint32(l6))
if h!=2147483647{goto e
}
f:x=0
*_u8(a,uint32(l6)+32)=uint8(x)
f=9223372036854775807
*_i64(a,uint32(l6)+24)=f
*_i64(a,uint32(l6)+16)=f
*_i64(a,uint32(l6)+8)=f
*_i64(a,uint32(l6))=2147483647
g:m.G0=b+48
return
b:r= *_i32(a,uint32(l0)+224)
s= *_i32(a,uint32(l0)+228)
Fn29655(m,l1+243744,g,r,s,l3,l2,l4,l5)
a=m.M
t=m.ExcPending
if t==0{goto c
}
d:return
h:j=2147483647
k=base.I64_extend_i32_s(i)+base.I64_extend_i32_s(h)
if j<=k{goto i
}
l=k
j: *_u32(a,uint32(l6))=uint32(l)
y= *_i32(a,uint32(l6)+4)
if y==0{goto k
}
l:D= *_i64(a,uint32(l6)+8)
E= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l6)+8)=D+E
n= *_i64(a,uint32(l6)+24)
if n==9223372036854775807{goto a
}
o= *_i64(a,uint32(c)+24)
if o==9223372036854775807{goto a
}
*_i64(a,uint32(l6)+24)=n+o
a:A=int32(*_u8(a,uint32(l6)+32))
B=int32(*_u8(a,uint32(c)+32))
C=A&B
*_u8(a,uint32(l6)+32)=uint8(C)
goto g
e:i= *_i32(a,uint32(c))
if i!=2147483647{goto h
}
goto f
i:l=j
goto j
k:z= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l6)+4)=z
goto l
}
func Fn29959(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var u,b,c,j,d,e,f,k,l,g,n,o,p,q,h,r int32
var i,s,t int32
if 0<l2{u= *_i32(a,uint32(l3-4))
b=l0
c=l1
j=l2
d=l3
e=u
for{f=4
k=c+f
l= *_i32(a,uint32(k))
g=1
n=2139062143
o=int32(uint32(l^e)>>(uint(g)%32))&n+e&l
p= *_i32(a,uint32(c))
q=int32(uint32(o^p)>>(uint(g)%32))&n+p&o
h= -16711936
r= *_i32(a,uint32(b))
i=16711935
s=(q&h+r&h)&h|(q&i+r&i)&i
*_i32(a,uint32(d))=s
t=j-g
if t!=0{b=b+f
c=k
j=t
d=d+f
e=s
continue
}
break
break
}
}else{}
return
}
func Fn30037(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int64
b= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l1)+8)=b
c= *_i64(a,uint32(l0))
*_i64(a,uint32(l1))=c
d= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l1)+32)=d
e= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l1)+40)=e
f= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l1)+64)=f
g= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l1)+72)=g
h= *_i64(a,uint32(l0)+96)
*_i64(a,uint32(l1)+96)=h
i= *_i64(a,uint32(l0)+104)
*_i64(a,uint32(l1)+104)=i
j= *_i64(a,uint32(l0)+136)
*_i64(a,uint32(l1)+136)=j
k= *_i64(a,uint32(l0)+128)
*_i64(a,uint32(l1)+128)=k
l= *_i64(a,uint32(l0)+168)
*_i64(a,uint32(l1)+168)=l
n= *_i64(a,uint32(l0)+160)
*_i64(a,uint32(l1)+160)=n
o= *_i64(a,uint32(l0)+200)
*_i64(a,uint32(l1)+200)=o
p= *_i64(a,uint32(l0)+192)
*_i64(a,uint32(l1)+192)=p
q= *_i64(a,uint32(l0)+232)
*_i64(a,uint32(l1)+232)=q
r= *_i64(a,uint32(l0)+224)
*_i64(a,uint32(l1)+224)=r
return
}
func Fn30080(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,j,c,d,l,n,f,o,p,g,h,k,i,q,r int32
e=0
if l3<=e{goto a
}
if l3!=1{goto b
}
k=e
c:i=k<<2
q= *_i32(a,uint32(l1+i))
r= *_i32(a,uint32(l0+i))
*_i32(a,uint32(l2+i))=q+r
a:return
b:b=l2
j=e
c=l1
d=l0
d:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(d))
*_i32(a,uint32(b))=l+n
f=4
o= *_i32(a,uint32(c+f))
p= *_i32(a,uint32(d+f))
*_i32(a,uint32(b+f))=o+p
g=8
h=j+2
if l3&2147483646!=h{b=b+g
j=h
c=c+g
d=d+g
goto d
}
if l3&1==0{goto a
}
k=h
goto c
}
func Fn30105(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,j,o,e,p,k,l,q,c,r,s,b,t,f,g,h int32
var u int32
var i,v,n,w int64
d= *_i32(a,uint32(l0)+20)
if d!=0{goto b
}
c:e= *_i32(a,uint32(l0)+16)
if e==0{goto d
}
s= *_i32(a,uint32(e))
*_i32(a,uint32(l0)+16)=s
b=e
e:t= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(t))=b
f=0
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(b))=f
*_i32(a,uint32(l0)+20)=b
g=b
h=f
f: *_i32(a,uint32(g)+8)=h+1
u= *_i32(a,uint32(g)+4)
w= *_i64(a,uint32(l1))
*_i64(a,uint32(u+h<<3))=w
return
b:j= *_i32(a,uint32(d)+8)
o= *_i32(a,uint32(l0))
if j!=o{g=d
h=j
goto f
}
goto c
d:i=1
p= *_i32(a,uint32(l0))
k=p<<3+12
l=0
v=base.I64_div_u_s(int64(2147418112),i)
n=base.I64_extend_i32_u(k)
if 4294967295<uint64(i*n){c=l
goto a
}
if uint64(v)<uint64(n){c=l
goto a
}
q=Fn38022(m,k*base.I32_wrap_i64(i))
a=m.M
c=q
a:if c!=0{*_i32(a,uint32(c)+4)=c+12
b=c
goto e
}
r= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=r|1
return
}
func Fn30264(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,b,n,d,c,e,f,o,g,p,h,q,r,s int32
var t,u,i,v,w,x int32
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
b=l-16
m.G0=b
n= *_i32(a,uint32(l0)+244)
if 0<n{goto c
}
d:w=Fn30262(m,l0,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
m.G0=b+16
return w
b:base.Wasm_trap_unreachable()
for{}
c:d= *_i32(a,uint32(l0)+344)
c=l0+248
e=0
e:f= *_i32(a,uint32(c))
o= *_i32(a,uint32(f)+4)
g=o<<2
p= *_i32(a,uint32(d+152+g))
h= *_i32(a,uint32(f)+12)
q= *_i32(a,uint32(d)+16)
r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(r)+28)
t=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,p,h*q,h,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b+g))=t
i=e+1
v= *_i32(a,uint32(l0)+244)
if i<v{c=c+4
e=i
goto e
}
goto d
a:return 0
}
func Fn30508(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,b,l,n,c,d,e,o,f,p,g,q,r,s int32
var t,u,h,v,w,x int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+328)
if 0<l{goto c
}
d:w=Fn30509(m,l0,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
m.G0=b+16
return w
b:base.Wasm_trap_unreachable()
for{}
c:n= *_i32(a,uint32(l0)+428)
c=l0+332
d=0
e:e= *_i32(a,uint32(c))
o= *_i32(a,uint32(e)+4)
f=o<<2
p= *_i32(a,uint32(n+136+f))
g= *_i32(a,uint32(e)+12)
q= *_i32(a,uint32(l0)+148)
r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(r)+28)
t=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,p,g*q,g,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b+f))=t
h=d+1
v= *_i32(a,uint32(l0)+328)
if h<v{c=c+4
d=h
goto e
}
goto d
a:return 0
}
func Fn30597(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,w,d,b,e,k,l,n,x,c,f,o,p,q,y,g int32
var r,h,s,i,z,A,t,u,v,B int32
j=0
w= *_i32(a,uint32(l0)+312)
if j<w{d= *_i32(a,uint32(l3))
b=0
e=j
for{k= *_i32(a,uint32(l0)+112)
if k!=0{l=2
n= *_i32(a,uint32(d+b<<(uint(l)%32)))
x= *_i32(a,uint32(l2+e<<(uint(l)%32)))
c=n
f=x
for{o=1
p=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(c+o))=uint8(p)
*_u8(a,uint32(c))=uint8(p)
q=c+2
if uint32(q)<uint32(n+k){c=q
f=f+o
continue
}
break
break
}
y= *_i32(a,uint32(l0)+112)
g=y
}else{g=0
}
r=2
h=d+b<<(uint(r)%32)
s=1
i=d+(b|1)<<(uint(r)%32)
for{if g!=0{z= *_i32(a,uint32(i))
A= *_i32(a,uint32(h))
base.MemoryCopy(m,z,A,g)
}else{}
t=4
u=s-1
if u!=0{h=h+t
s=u
i=i+t
continue
}
break
break
}
v=b+2
B= *_i32(a,uint32(l0)+312)
if v<B{b=v
e=e+1
continue
}
break
break
}
}else{}
return
}
func Fn30793(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,p,q,f,r,s,b,g,h,i,d,e,t,j,k int32
var u,l,c,v int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
if l0==0{goto b
}
q= *_i32(a,uint32(l0))
f= *_i32(a,uint32(q)+32)
if f!=0{goto e
}
b=0
f:if l2==0{c=b
goto a
}
if b!=0{c=b
goto a
}
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g)+16)
if h==0{goto b
}
i=g+20
d=i
g:e= *_i32(a,uint32(d))
if e==l0{goto c
}
t= *_i32(a,uint32(e))
j= *_i32(a,uint32(t)+32)
if j==0{goto c
}
k=m.T0[j].(func(*base.Module,int32,int32)int32)(m,e,l1)
a=m.M
u=m.ExcPending
if u!=0{goto h
}
if k!=0{c=k
goto a
}
c:l=d+4
if uint32(l)<uint32(i+h<<2){d=l
goto g
}
b:c=0
a:v=m.G0
m.G0=v+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:r=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
s=m.ExcPending
if s==0{b=r
goto f
}
h:return 0
}
func Fn30796(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,h,d,i,e,j,k,f,l,n,o,c,g,p,q,r int32
var s int32
if l0==0{}else{if l1==0{}else{b=int32(*_u16(a,uint32(l0)+2))
h=int32(*_u16(a,uint32(l1)+2))
if b!=h{}else{d=int32(*_u16(a,uint32(l0)))
i=int32(*_u16(a,uint32(l1)))
if d!=i{}else{if l0==l1{}else{if b!=0{e=b<<3
if e!=0{j= *_i32(a,uint32(l1)+4)
k= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,j,k,e)
}else{}
f=int32(*_u16(a,uint32(l0)+2))
if f!=0{l= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,l,n,f)
}else{}
o=int32(*_u16(a,uint32(l0)))
c=o
}else{c=d
}
if c==0{}else{g=c<<1
if g==0{}else{p= *_i32(a,uint32(l1)+12)
q= *_i32(a,uint32(l0)+12)
base.MemoryCopy(m,p,q,g)
}
}
r= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=r&-2|s&1
}
}
}
}
}
return
}
func Fn30810(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,l,b,f,g,n,h,o,c,d,p,i,e,q int32
var r,s int64
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
b=Fn37997(m,l2)
a=m.M
f=b+18
if-17<=b{goto c
}
if f!=0{goto d
}
c=0
e:if b!=0{goto f
}
g:d=b+c
p=int32(*(*uint16)(unsafe.Add(a,_consts[192])))
*_u16(a,uint32(d)+16)=uint16(p)
r= *(*int64)(unsafe.Add(a,_consts[193]))
*_i64(a,uint32(d)+8)=r
s= *(*int64)(unsafe.Add(a,_consts[194]))
*_i64(a,uint32(d))=s
*_i32(a,uint32(l3))=c
i=0
*_i32(a,uint32(l4))=i
e=i
a:q=m.G0
m.G0=q+32
return e
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(l0))
n= *_i32(a,uint32(g)+4)
h=m.T0[n].(func(*base.Module,int32,int32)int32)(m,g,f)
a=m.M
o=m.ExcPending
if o!=0{goto h
}
if h!=0{c=h
goto e
}
e=64
goto a
h:return 0
d:e=6
goto a
f:base.MemoryCopy(m,c,l2,b)
goto g
}
func Fn30828(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,o,p,q,c,g,r,b,h,s,t,u,i,j,k,v int32
var l,n,d,e int32
f=0
o=m.G0
p=m.G4
if o-p<65536{goto b
}
q=m.G0
c=q-16
m.G0=c
g=85
r= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+8)
if uint32(r)<=uint32(b+1){d=f
e=g
goto a
}
h= *_i32(a,uint32(l0)+20)
if h!=0{goto c
}
i= *_i32(a,uint32(l0))
if i==0{goto d
}
j=b
k=i+b
e:v=int32(*_u16(a,uint32(k)))
l=j
n=v
f: *_i32(a,uint32(l0)+8)=l+2
d=n
e=0
a: *_i32(a,uint32(l1))=e
m.G0=c+16
return d&65535
b:base.Wasm_trap_unreachable()
for{}
d:l=b
n=0
goto f
c:s=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,c+14,2)
a=m.M
t=m.ExcPending
if t!=0{goto g
}
if s!=2{d=f
e=g
goto a
}
u= *_i32(a,uint32(l0)+8)
j=u
k=c+14
goto e
g:return 0
}
func Fn30829(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,o,c,h,p,b,i,q,r,s,j,k,d,t,u,v int32
var l,n,e,f int32
g=0
o=m.G0
c=o-16
m.G0=c
h=85
p= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+8)
if uint32(p)<=uint32(b+2){e=g
f=h
goto a
}
i= *_i32(a,uint32(l0)+20)
if i!=0{goto b
}
j= *_i32(a,uint32(l0))
if j==0{goto c
}
k=b
d=j+b
d:t=int32(*_u8(a,uint32(d)+2))
u=int32(*_u8(a,uint32(d)+1))
v=int32(*_u8(a,uint32(d)))
l=k
n=t|(u<<8|v<<16)
e: *_i32(a,uint32(l0)+8)=l+3
e=n
f=0
a: *_i32(a,uint32(l1))=f
m.G0=c+16
return e
c:l=b
n=0
goto e
b:q=m.T0[i].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,c+13,3)
a=m.M
r=m.ExcPending
if r!=0{goto f
}
if q!=3{e=g
f=h
goto a
}
s= *_i32(a,uint32(l0)+8)
k=s
d=c+13
goto d
f:return 0
}
func Fn30847(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var an,ao,ap,aq,ar,N,O,as,P,at,Q,b,au,t,c,R int32
var S,T,u,v,j,U,w,V,x,y,k,W,z,X,l,A int32
var n,Y,B,Z,C,aa,d,e,f,i,av,D,o,p,E,ab int32
var F,ac,ad,G,q,r,H,ae,af,ag,I,s,J,ah,K,ai int32
var aj,L,g,h,aw,ax,ak,ay,az,aA,aB,al,am,aC int32
_,_=az,aB
an=m.G0
ao=m.G4
if an-ao<65536{goto h
}
ap=m.G0
m.G0=ap-32
aq=Fn37997(m,l1)
a=m.M
ar=Fn37997(m,l2)
a=m.M
N=aq+ar
O=N+1
if uint32(N)<=2147483646{goto i
}
Q=0
if O!=0{al=Q
goto j
}
b=Q
k:au=Fn37997(m,l1)
a=m.M
t=Fn37984(m,l1,47,au+1)
a=m.M
if t!=0{goto l
}
ax=0
*_u8(a,uint32(b))=uint8(ax)
ak=l1
m:ay=Fn37997(m,b)
a=m.M
az=Fn37991(m,ay+b,l2)
a=m.M
aA=Fn37997(m,b)
a=m.M
aB=Fn37991(m,aA+b,ak)
a=m.M
al=b
j:am=al
n:aC=m.G0
m.G0=aC+32
return am
h:base.Wasm_trap_unreachable()
for{}
i:as= *_i32(a,uint32(l0)+4)
P=m.T0[as].(func(*base.Module,int32,int32)int32)(m,l0,O)
a=m.M
at=m.ExcPending
if at!=0{goto o
}
if P!=0{b=P
goto k
}
am=0
goto n
o:return 0
l:c=t-l1+1
if(b^l1)&3!=0{goto p
}
R=0
S=base.B2i32(c!=R)
if l1&3==R{goto q
}
if c==0{goto r
}
T=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(b))=uint8(T)
if T==0{goto s
}
u=1
v=b+u
j=c-u
U=0
w=l1+u
if w&3==U{goto c
}
if j==0{goto c
}
V=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(v))=uint8(V)
if V==0{g=j
h=v
goto a
}
x=2
y=b+x
k=c-x
W=0
z=l1+x
if z&3==W{goto d
}
if k==0{goto d
}
X=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(y))=uint8(X)
if X==0{g=k
h=y
goto a
}
l=3
A=b+l
n=c-l
Y=0
B=l1+l
if B&l==Y{goto e
}
if n==0{goto e
}
Z=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(A))=uint8(Z)
if Z==0{g=n
h=A
goto a
}
C=4
aa=c-C
d=aa
e=b+C
f=l1+C
i=base.B2i32(aa!=0)
b:if i==0{L=e
goto f
}
av=int32(*_u8(a,uint32(f)))
if av==0{goto t
}
if uint32(d)<4{q=d
r=e
H=f
goto g
}
D=d
o=e
p=f
u:E= *_i32(a,uint32(p))
ab= -2139062144
if(16843008-E|E)&ab!=ab{ae=D
af=o
ag=p
goto v
}
*_i32(a,uint32(o))=E
F=4
ac=o+F
ad=p+F
G=D-F
if 3<uint32(G){D=G
o=ac
p=ad
goto u
}
q=G
r=ac
H=ad
g:if q==0{L=r
goto f
}
ae=q
af=r
ag=H
v:I=ae
s=af
J=ag
w:ah=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(s))=uint8(ah)
if ah==0{goto x
}
K=1
ai=s+K
aj=I-K
if aj!=0{I=aj
s=ai
J=J+K
goto w
}
L=ai
f:g=0
h=L
a:if g!=0{goto y
}
z:aw=0
*_u8(a,uint32(b+c))=uint8(aw)
ak=t+1
goto m
p:q=c
r=b
H=l1
goto g
q:d=c
e=b
f=l1
i=S
goto b
r:d=c
e=b
f=l1
i=S
goto b
s:g=c
h=b
goto a
c:d=j
e=v
f=w
i=base.B2i32(j!=U)
goto b
d:d=k
e=y
f=z
i=base.B2i32(k!=W)
goto b
e:d=n
e=A
f=B
i=base.B2i32(n!=Y)
goto b
t:g=d
h=e
goto a
x:g=I
h=s
goto a
y:base.MemoryFill(m,h,int32(0),g)
goto z
}
func Fn30926(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,e,g,k,h,c,l,i,f,n,o,p,q,r,d int32
j=m.G0
b=j-16
m.G0=b
e= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(b)+12)=0
g= *_i32(a,uint32(l0)+784)
if g!=0{goto c
}
c=Fn30728(m,e,96,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
i= *_i32(a,uint32(b)+12)
if i!=0{d=i
goto b
}
*_i32(a,uint32(l0)+784)=c
*_i32(a,uint32(c))=l1
f=0
n=Fn30732(m,e,4,f,l1,f,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+8)=n
p= *_i32(a,uint32(b)+12)
if p==0{d=f
goto b
}
Fn30730(m,e,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+784)=0
r= *_i32(a,uint32(b)+12)
d=r
b:m.G0=b+16
return d
c:k= *_i32(a,uint32(g))
if k!=l1{goto d
}
h=0
e:d=h
goto b
d:h=8
goto e
a:return 0
}
func Fn30932(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,q,f,r,s,t,g,b,u,v,h,c,i,j,k,l int32
var w,x,y,n,o,p,z,A,d int32
e=0
q=int32(*_u8(a,uint32(l0)+781))
if q==e{d=e
goto a
}
f= *_i32(a,uint32(l0)+784)
if f==0{d=e
goto a
}
r=int32(*_u8(a,uint32(f)+32))
if r==0{goto b
}
b=f
c:u=int32(*_u8(a,uint32(b)+33))
if u==0{goto d
}
h=0
c= *_i32(a,uint32(b)+40)
i= *_i32(a,uint32(c)+36)
if i!=0{goto e
}
n=l1
o=0
f:p=Fn30888(m,l0,c,o,n)
a=m.M
z=m.ExcPending
if z!=0{goto g
}
if p==0{d=h
goto a
}
A= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=A+p
d=h
a:return d
b:s=Fn30887(m,l0,0)
a=m.M
t=m.ExcPending
if t==0{g= *_i32(a,uint32(l0)+784)
*_i32(a,uint32(g)+36)=s
b=g
goto c
}
g:return 0
d:v= *_i32(a,uint32(b)+36)
return v
e:j= *_i32(a,uint32(c)+28)
if uint32(l1)<uint32(j){goto h
}
k=j-1
i:l=k<<2
w= *_i32(a,uint32(i+l))
x= *_i32(a,uint32(c)+32)
y= *_i32(a,uint32(x+l))
n=w
o=y
goto f
h:k=l1
goto i
}
func Fn30933(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,q,f,r,s,t,g,b,u,v,h,c,i,j,k,l int32
var w,x,y,n,o,p,z,A,d int32
e=0
q=int32(*_u8(a,uint32(l0)+781))
if q==e{d=e
goto a
}
f= *_i32(a,uint32(l0)+784)
if f==0{d=e
goto a
}
r=int32(*_u8(a,uint32(f)+44))
if r==0{goto b
}
b=f
c:u=int32(*_u8(a,uint32(b)+45))
if u==0{goto d
}
h=0
c= *_i32(a,uint32(b)+52)
i= *_i32(a,uint32(c)+36)
if i!=0{goto e
}
n=l1
o=0
f:p=Fn30888(m,l0,c,o,n)
a=m.M
z=m.ExcPending
if z!=0{goto g
}
if p==0{d=h
goto a
}
A= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=A+p
d=h
a:return d
b:s=Fn30887(m,l0,1)
a=m.M
t=m.ExcPending
if t==0{g= *_i32(a,uint32(l0)+784)
*_i32(a,uint32(g)+48)=s
b=g
goto c
}
g:return 0
d:v= *_i32(a,uint32(b)+48)
return v
e:j= *_i32(a,uint32(c)+28)
if uint32(l1)<uint32(j){goto h
}
k=j-1
i:l=k<<2
w= *_i32(a,uint32(i+l))
x= *_i32(a,uint32(c)+32)
y= *_i32(a,uint32(x+l))
n=w
o=y
goto f
h:k=l1
goto i
}
func Fn31222(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,j,k,l,e,c,n,o,p,f,q,r,b,g,s int32
var t,u,v,h int32
d=l0+10
i= *_i32(a,uint32(l1)+168)
if uint32(i)<uint32(d){goto d
}
e:k=int32(*_u8(a,uint32(l0)+9))
l=int32(*_u8(a,uint32(l0)+8))
e=8
c=k|l<<(uint(e)%32)
n= *_i32(a,uint32(l1)+168)
o=int32(*_u8(a,uint32(l0)+3))
p=int32(*_u8(a,uint32(l0)+2))
f=o|p<<(uint(e)%32)
if uint32(l0+f)<=uint32(n){goto f
}
g:Fn30746(m,l1,8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h:r= *_i32(a,uint32(l1)+172)
if r==0{goto b
}
if c==0{goto b
}
b=d
g=c
i:s= *_i32(a,uint32(l1)+180)
t=int32(*_u8(a,uint32(b+1)))
u=int32(*_u8(a,uint32(b)))
if uint32(s)<=uint32(t|u<<8){goto j
}
c:h=g-1
if h!=0{b=b+2
g=h
goto i
}
b:return 0
d:Fn30746(m,l1,8)
a=m.M
j=m.ExcPending
if j==0{goto e
}
a:return 0
f:if uint32(c<<1+10)<=uint32(f){goto h
}
goto g
j:Fn30746(m,l1,16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
goto c
}
func Fn31323(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,q,b,r,g,s,c,h,t,u,i,d,e,k,v,l int32
var n,o,j,w,p int32
f=0
q=m.G0
b=q-16
m.G0=b
r= *_i32(a,uint32(l0)+16)
g=1
s=int32(*_u16(a,uint32(l0)+8))
c=int32(uint32(s)>>(uint(g)%32))
h=Fn30786(m,l1,g,f,c+g,f,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u= *_i32(a,uint32(b)+12)
if u==0{goto c
}
p=f
d:m.G0=b+16
return p
b:return 0
c:i=0
if c==i{j=i
goto a
}
d=i
e=r
e:k=int32(*_u8(a,uint32(e+1)))
v=int32(*_u8(a,uint32(e)))
l=k|v<<8
if l==0{j=d
goto a
}
if uint32(l-128)<4294967200{goto f
}
n=k
g: *_u8(a,uint32(d+h))=uint8(n)
o=d+1
if c!=o{d=o
e=e+2
goto e
}
j=c
a:w=0
*_u8(a,uint32(j+h))=uint8(w)
p=h
goto d
f:n=63
goto g
}
func Fn31540(m*base.Module,l0 int32)int32{a:=m.M
var l,r,d,n,o,e,f,s,b,t,g,p,h,q,i,j int32
var u,c,k int32
l=0
r= *_i32(a,uint32(l0)+12)
if l<r{goto c
}
d=3
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l0)+8)
if uint32(o)<=uint32(n){b=d
goto a
}
e=n
f:f=e+1
*_i32(a,uint32(l0))=f
s=int32(*_u8(a,uint32(e)))
switch s-9{case 0,23:goto g
case 1,4:goto h
default:case 17:b=d
goto a
case 50:goto i
}
c:t= *_i32(a,uint32(l0)+12)
if 0<t{k=l
goto d
}
g= *_i32(a,uint32(l0))
p=g-1
h=3
q= *_i32(a,uint32(l0)+8)
if uint32(q)<=uint32(g){c=h
goto b
}
i=g
j:j=i+1
*_i32(a,uint32(l0))=j
u=int32(*_u8(a,uint32(i)))
switch u-9{case 0,23:k=p
goto d
case 1,4:goto e
default:case 17:c=h
goto b
case 50:goto k
}
if uint32(j)<uint32(q){i=j
goto j
}
c=h
b: *_i32(a,uint32(l0)+12)=c
k=p
d:return k
a: *_i32(a,uint32(l0)+12)=b
goto c
i:b=1
goto a
h:b=2
goto a
g:if f!=o{e=f
goto f
}
b=d
goto a
k:c=1
goto b
e:c=2
goto b
goto e
}
func Fn31614(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,r,i,s,j,c,k,l,n,d,o,t,p,h int32
var q,b int32
e=0
if l1<=e{b=e
goto a
}
f= *_i32(a,uint32(l0))
if f==0{b=e
goto a
}
g=l1+f
r= *_i32(a,uint32(l0)+4)
if r<g{goto c
}
c=g
k=f
d: *_i32(a,uint32(l0))=c
l= *_i32(a,uint32(l0)+12)
if 0<k{goto e
}
b:h=0
q=l1<<2
if q==h{b=h
goto a
}
base.MemoryFill(m,l,int32(0),q)
b=h
a:return b
c:i=Fn31607(m,l0,g)
a=m.M
s=m.ExcPending
if s!=0{goto f
}
if i!=0{b=i
goto a
}
j= *_i32(a,uint32(l0))
c=j+l1
k=j
goto d
f:return 0
e:n=2
d=l+c<<(uint(n)%32)-4
o=c
g:t= *_i32(a,uint32(d+(0-l1<<(uint(n)%32))))
*_i32(a,uint32(d))=t
p=o-1
if l1<p{d=d-4
o=p
goto g
}
goto b
goto b
}
func Fn31716(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,c,i,j,k,l,n,o,p,q,r,s,d int32
var t,b,u int32
e=m.G0
f=m.G4
if e-f<65536{goto e
}
g=m.G0
m.G0=g-32
if 22<uint32(l1){goto b
}
if int32(1)<<(uint(l1)%32)&7732864!=0{goto f
}
if l1!=4{goto b
}
switch l2{case 0:goto g
case 1:d=l2
goto c
default:}
if l2==2{goto h
}
c=13
i:i=int32(*_u8(a,uint32(l0)+143))
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+152)
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l0,5,l2)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
o=base.I32_div_s(c-i+l,int32(7))
b=o
a:u=m.G0
m.G0=u+32
return b
e:base.Wasm_trap_unreachable()
for{}
f:t= *_i32(a,uint32(l1<<4+l2<<2)+uint32(_consts[195]))
b=t
goto a
c:b=d
goto a
b:p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p)+152)
r=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
d=r
goto c
g:h=int32(*_u8(a,uint32(l0)+143))
b=base.B2i32(h==1)
goto a
h:c=7
goto i
d:return 0
}
func Fn31944(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,c,d,f,b,k,l,n,o,p,q,g,e,r int32
var s,t,u,v int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
c=j-16
m.G0=c
d= *_i32(a,uint32(l0)+112)
if d!=0{goto d
}
e:m.G0=c+16
return
c:base.Wasm_trap_unreachable()
for{}
d:f= *_i32(a,uint32(d)+40)
if f==0{goto f
}
Fn31899(m,f,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g: *_i32(a,uint32(c)+12)=0
Fn31908(m,l0,c+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto e
f:b=Fn34278(m,20)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto h
}
i:g=0
j:e= *_i32(a,uint32(d)+40)
if e!=0{goto k
}
b: *_i32(a,uint32(d)+40)=g
goto g
a:return
h:Fn31898(m,b,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+16)
if n<=0{g=b
goto j
}
o= *_i32(a,uint32(b))
p= *_i32(a,uint32(o)+4)
m.T0[p].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto i
k:r= *_i32(a,uint32(e))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn31987(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,h,d,i,c,j,k,l,n,e,o,p int32
f= *_i32(a,uint32(l1))
if 0<f{goto a
}
g= *_i32(a,uint32(l0)+uint32(_consts[196]))
if g!=0{goto a
}
b=Fn34278(m,56)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if b!=0{goto e
}
n= *_i32(a,uint32(l1))
if!(0<n){*_i32(a,uint32(l1))=7
return
}
a:return
c:Fn33742(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
d:e= *_i32(a,uint32(b))
if e==0{goto c
}
Fn35245(m,e)
a=m.M
o=m.ExcPending
if o==0{goto c
}
b:return
e:d=0
*_i32(a,uint32(b))=d
i= *_i32(a,uint32(l1))
if d<i{goto c
}
c=b+4
Fn35243(m,c,20637,20638,0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(l1))
if 0<k{goto d
}
*_i32(a,uint32(b))=c
*_i32(a,uint32(c)+16)=20621
l= *_i32(a,uint32(l1))
if 0<l{goto d
}
*_i32(a,uint32(l0)+uint32(_consts[196]))=b
return
}
func Fn32073(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var j,k,l,d,e,f,a,g,n,h,i,c int32
j= *(*int32)(unsafe.Add(b,uint32(l0)+124))
k= *(*int32)(unsafe.Add(b,uint32(l0)+4))
l=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if l!=0{goto b
}
d=l0+4
c:e=j<<1+d
f=e+l1<<1
a=int32(*(*uint16)(unsafe.Add(b,uint32(f))))
if a&63488!=55296{c=a
goto a
}
if a&1024==0{goto d
}
if l1<=0{c=a
goto a
}
i=int32(*(*uint16)(unsafe.Add(b,uint32(f-2))))
if i&64512!=55296{c=a
goto a
}
c=a+i<<10-56613888
a:return c
b:d=k
goto c
d:g=l1+1
n= *(*int32)(unsafe.Add(b,uint32(l0)+128))
if g==n{c=a
goto a
}
h=int32(*(*uint16)(unsafe.Add(b,uint32(e+g<<1))))
if h&64512!=56320{c=a
goto a
}
return a<<10+h-56613888
}
func Fn32123(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var q,a,d,j,r,k,s,g,c,l,n,t,u,o,v,p int32
var h,i,e,f,w int32
q=m.G0
a=q-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
if 12<=uint32(l2){goto d
}
c=l1
e:l=c&3
n= *(*int32)(unsafe.Add(b,uint32(l0)+244))
if c<n{goto c
}
if l!=0{goto c
}
t=base.I32_rem_s(c,int32(100))
if t!=0{goto f
}
o= *(*int32)(unsafe.Add(b,uint32(a)+12))
v=base.I32_rem_s(c,int32(400))
if v==0{i=o
goto a
}
e=o
f=25842996
b:w=int32(*(*int8)(unsafe.Add(b,uint32(e+f))))
m.G0=a+16
return w
d:d=12
j=a+d
if 0<=l2{goto g
}
k=1
s=base.I32_div_s(l2+k,d)
g=s-k
h:if j!=0{goto i
}
j:c=g+l1
goto e
g:r=base.I32_div_s(l2,d)
g=r
goto h
i: *(*int32)(unsafe.Add(b,uint32(j)))=l2-d*g
goto j
a:e=i
f=25842984
goto b
c:p=25842996
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
if n<=c{e=h
f=p
goto b
}
if l!=0{e=h
f=p
goto b
}
i=h
goto a
f:u= *(*int32)(unsafe.Add(b,uint32(a)+12))
i=u
goto a
}
func Fn32239(m*base.Module,l0 int32){a:=m.M
var p,K,L,N,O,e,f,q,h,P,i,r,j,k,Q,s int32
var R,t,b,c,u,v,l,n,d,g,w,x,y,z,A,B int32
var C,D,E,F,o,G,H,S,I,T,U,J,V int32
p=0
K= *_i32(a,uint32(l0))
if p<K{goto c
}
L= *(*int32)(unsafe.Add(a,_consts[197]))
if L==2{goto d
}
N=Fn35370(m,28247208)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto d
}
e=9328904
f=0
Fn37763(m)
a=m.M
q=Fn37989(m,e,61)
a=m.M
if e==q{goto f
}
h=q-e
P=int32(*_u8(a,uint32(h)+uint32(_consts[198])))
if P!=0{b=f
goto b
}
i= *(*int32)(unsafe.Add(a,_consts[148]))
if i==0{b=f
goto b
}
r= *_i32(a,uint32(i))
if r==0{b=f
goto b
}
j=r
k=i+4
g:Q=Fn38000(m,e,j,h)
a=m.M
if Q==0{goto h
}
i:t= *_i32(a,uint32(k))
if t!=0{j=t
k=k+4
goto g
}
b=f
b:c=b
j:if c!=0{goto k
}
G=p
l:H=Fn32235(m,8905990,G,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[199]))=H
I= *_i32(a,uint32(l0))
if I<=0{goto m
}
n: *(*int32)(unsafe.Add(a,_consts[200]))=I
Fn35371(m,28247208)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c:Fn33793(m,7,20821)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return
d:J= *(*int32)(unsafe.Add(a,_consts[200]))
if J<=0{goto c
}
*_i32(a,uint32(l0))=J
goto c
a:return
f:c=0
goto j
o:b=s+1
goto b
h:s=j+h
R=int32(*_u8(a,uint32(s)))
if R==61{goto o
}
goto i
k:if c==0{goto p
}
u=int32(*(*uint8)(unsafe.Add(a,_consts[201])))
v=int32(*_u8(a,uint32(c)))
if v!=0{goto q
}
D=u
r:if D&255!=0{goto s
}
E=0
t:F=E
u:o=F
e:G=base.B2i32(o==0)
goto l
p:o= -1
goto e
q:l=c+1
n=8879607
d=u
g=v
v:if d&255==0{goto w
}
if uint32((g-65)&255)<26{goto x
}
w=g
y:x=255
if uint32((d-65)&x)<26{goto z
}
y=d
A:z=w&x-y&255
if z!=0{F=z
goto u
}
A=int32(*_u8(a,uint32(n)))
B=int32(*_u8(a,uint32(l)))
C=1
if B!=0{l=l+C
n=n+C
d=A
g=B
goto v
}
D=A
goto r
w:o=1
goto e
x:w=g|32
goto y
z:y=d|32
goto A
s:E= -1
goto t
m:T= *_i32(a,uint32(H)+16)
*(*int32)(unsafe.Add(a,_consts[202]))=T
goto n
}
func Fn32459(m*base.Module)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,b int32
c= *(*int32)(unsafe.Add(a,_consts[203]))
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[203]))=0
e= *(*int32)(unsafe.Add(a,_consts[204]))
Fn34280(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[204]))=0
g= *(*int32)(unsafe.Add(a,_consts[205]))
Fn34280(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[205]))=0
i= *(*int32)(unsafe.Add(a,_consts[206]))
Fn34280(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[206]))=0
k= *(*int32)(unsafe.Add(a,_consts[207]))
Fn34280(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[207]))=0
n= *(*int32)(unsafe.Add(a,_consts[208]))
Fn34280(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[208]))=0
p= *(*int32)(unsafe.Add(a,_consts[209]))
Fn34280(m,p)
a=m.M
q=m.ExcPending
if q==0{b=0
*(*int32)(unsafe.Add(a,_consts[210]))=b
*(*int32)(unsafe.Add(a,_consts[209]))=b
*(*int32)(unsafe.Add(a,_consts[211]))=b
return 1
}
a:return 0
}
func Fn32479(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var f,n,c int64
var o,b,p,q,r,s,t,g,h,i,d,j,u,k,v,w int32
var e,l,x,y,z int32
f=0
o=m.G0
b=o+ -64
m.G0=b
Fn32474(m,b,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1))
if 0<q{c=f
goto b
}
r= *_i32(a,uint32(b))
if 2<=uint32(r){goto d
}
n= *_i64(a,uint32(b)+56)
c=n
b:s= *_i32(a,uint32(b)+52)
Fn33742(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g= *_i32(a,uint32(b)+4)
if 0<g{goto e
}
f:x=int32(*_u8(a,uint32(b)+16))
if x!=0{goto g
}
c:m.G0=b- -64
return c
a:return 0
d: *_i32(a,uint32(l1))=1
c=f
goto b
e:h=0
i=h
d=h
j=g
h:u= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(u+d))
if k!=0{goto i
}
e=j
j:l=i+1
if l<e{i=l
d=d+4
j=e
goto h
}
goto f
i:Fn33742(m,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+4)
e=w
goto j
g:y= *_i32(a,uint32(b)+8)
Fn34280(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
goto c
}
func Fn32536(m*base.Module,l0 int32){a:=m.M
var h,i,j,e,c,k,l,n,o,b,f,g,d,p,q,r int32
var s,t int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
*_i32(a,uint32(l0))=25856612
e=l0-4
*_i32(a,uint32(e))=25856588
c= *_i32(a,uint32(l0)+260)
if c!=0{goto d
}
e:Fn32448(m,l0+20)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
if b!=0{goto f
}
g:Fn33742(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=m.G0
m.G0=t+32
return
c:base.Wasm_trap_unreachable()
for{}
d:k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n==0{goto e
}
a:return
f:f=b-4
g= *_i32(a,uint32(f))
if g!=0{goto h
}
b:Fn33742(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto g
h:d=g<<6+b+ -64
i:p=Fn35521(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b!=p{d=d+ -64
goto i
}
goto b
goto b
}
func Fn32541(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aA,bx,b,aB,aC,g,aD,q,r,aE,s,by,bz,aF,t,aG int32
var u,v,aH,bA,w,x,y,h,z,bB,bC,aI,aJ,A,B,C int32
var D,aK,E,aL,bD,aM,bE,bF,aN,c,bG,bH,bI,F,bJ,aO int32
var aP,aQ,aR,i,aS,G,H,aT,I,bK,bL,aU,J,aV,K,L int32
var aW,bM,N,O,P,j,Q,bN,bO,aX,aY,R,S,T,U,aZ int32
var V,a0,bP,a1,bQ,bR,a2,d,bS,bT,a3,a4,a5,a6,k,a7 int32
var W,X,a8,Y,bU,bV,a9,Z,ba,aa,ab,bb,bW,ac,ad,ae int32
var l,af,bX,bY,bc,bd,ag,ah,ai,aj,be,ak,bf,bZ,bg,b0 int32
var b1,bh,e,bi,bj,bk,bl,n,bm,al,am,bn,an,b2,b3,bo int32
var ao,bp,ap,aq,bq,b4,ar,as,at,o,au,b5,b6,br,bs,av int32
var aw,ax,ay,bt,az,bu,b7,bv,b8,b9,bw,f,p int32
var ca,cb,cc int64
aA=0
bx=m.G0
b=bx-32
m.G0=b
aB= *_i32(a,uint32(l1))
if aB!=0{goto k
}
aH= *_i32(a,uint32(l1)+16)
if aH<=0{goto l
}
bA= *_i32(a,uint32(l1)+4)
w= *_i32(a,uint32(l4)+4)
x=aH
y=aA
m:h=int32(uint32(x+y)>>1)
z= *_i32(a,uint32(bA+h<<2))
if 0<=z{goto n
}
bC= *_i32(a,uint32(w)+12)
aI=bC+z&2147483647
o:aJ=Fn37990(m,l2,aI)
a=m.M
if aJ<0{goto p
}
if aJ==0{C=h
D=w
goto f
}
A=x
B=h+1
q:if B<A{x=A
y=B
goto m
}
c=0
a:if c==0{goto r
}
bG= *_i32(a,uint32(l4))
bH= *_i32(a,uint32(bG)+44)
m.T0[bH].(func(*base.Module,int32,int32,int32))(m,b+8,l4,l5)
a=m.M
bI=m.ExcPending
if bI!=0{goto s
}
ca= *_i64(a,uint32(b)+21)
*_i64(a,uint32(l3)+13)=ca
cb= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l3)+8)=cb
cc= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l3))=cc
F= *_i32(a,uint32(l0)+8)
bJ=int32(*_u8(a,uint32(F)))
if bJ==0{goto g
}
aO=1
aP=0
aQ= *_i32(a,uint32(l3))
if aQ!=0{goto t
}
aW= *_i32(a,uint32(l3)+16)
if aW<=0{goto u
}
bM= *_i32(a,uint32(l3)+4)
N= *_i32(a,uint32(l4)+4)
O=aW
P=aP
v:j=int32(uint32(O+P)>>1)
Q= *_i32(a,uint32(bM+j<<2))
if 0<=Q{goto w
}
bO= *_i32(a,uint32(N)+12)
aX=bO+Q&2147483647
x:aY=Fn37990(m,F,aX)
a=m.M
if aY<0{goto y
}
if aY==0{T=j
U=N
goto h
}
R=O
S=j+1
z:if S<R{O=R
P=S
goto v
}
d=0
b:if d!=0{p=aO
goto e
}
bS= *_i32(a,uint32(l0)+8)
bT=Fn37990(m,bS,8876480)
a=m.M
if bT==0{goto g
}
a3=8876480
a4=0
a5= *_i32(a,uint32(l3))
if a5!=0{goto A
}
bb= *_i32(a,uint32(l3)+16)
if bb<=0{goto B
}
bW= *_i32(a,uint32(l3)+4)
ac= *_i32(a,uint32(l4)+4)
ad=bb
ae=a4
C:l=int32(uint32(ad+ae)>>1)
af= *_i32(a,uint32(bW+l<<2))
if 0<=af{goto D
}
bY= *_i32(a,uint32(ac)+12)
bc=bY+af&2147483647
E:bd=Fn37990(m,a3,bc)
a=m.M
if bd<0{goto F
}
if bd==0{ai=l
aj=ac
goto i
}
ag=ad
ah=l+1
G:if ah<ag{ad=ag
ae=ah
goto C
}
e=0
c:if e!=0{p=aO
goto e
}
g:bi=9155648
bj=0
bk= *_i32(a,uint32(l3))
if bk!=0{goto H
}
bq= *_i32(a,uint32(l3)+16)
if bq<=0{goto I
}
b4= *_i32(a,uint32(l3)+4)
ar= *_i32(a,uint32(l4)+4)
as=bq
at=bj
J:o=int32(uint32(as+at)>>1)
au= *_i32(a,uint32(b4+o<<2))
if 0<=au{goto K
}
b6= *_i32(a,uint32(ar)+12)
br=b6+au&2147483647
L:bs=Fn37990(m,bi,br)
a=m.M
if bs<0{goto M
}
if bs==0{ax=o
ay=ar
goto j
}
av=as
aw=o+1
N:if aw<av{as=av
at=aw
goto J
}
f=0
d:p=base.B2i32(f!=0)
e:m.G0=b+32
return p
f:aK= *_i32(a,uint32(l1)+8)
if aK!=0{goto O
}
bE= *_i32(a,uint32(l1)+12)
bF= *_i32(a,uint32(bE+C<<2))
aN=bF
P: *_i32(a,uint32(l4)+12)=aN
c=1
goto a
k:aC= *_i32(a,uint32(l1)+16)
if aC<=0{goto Q
}
g= *_i32(a,uint32(l4)+4)
aD= *_i32(a,uint32(g)+20)
q=aC
r=aA
R:aE=q+r
s=int32(*_u16(a,uint32(aB+aE&-2)))
if s<aD{goto S
}
bz= *_i32(a,uint32(g)+12)
aF=bz+s+(0-aD)
T:t=int32(uint32(aE)>>1)
aG=Fn37990(m,l2,aF)
a=m.M
if aG<0{goto U
}
if aG==0{C=t
D=g
goto f
}
u=q
v=t+1
V:if v<u{q=u
r=v
goto R
}
c=0
goto a
Q:c=0
goto a
S:by= *_i32(a,uint32(g)+4)
aF=by+s
goto T
U:u=t
v=r
goto V
l:c=0
goto a
n:bB= *_i32(a,uint32(w)+4)
aI=bB+z
goto o
p:A=h
B=y
goto q
O:E=int32(*_u16(a,uint32(aK+C<<1)))
aL= *_i32(a,uint32(D)+32)
if aL<=E{goto W
}
aM=E
X:aN=aM|1610612736
goto P
W:bD= *_i32(a,uint32(D)+28)
aM=bD+(E-aL)
goto X
r:p=0
goto e
s:return 0
h:aZ= *_i32(a,uint32(l3)+8)
if aZ!=0{goto Y
}
bQ= *_i32(a,uint32(l3)+12)
bR= *_i32(a,uint32(bQ+T<<2))
a2=bR
Z: *_i32(a,uint32(l4)+12)=a2
d=1
goto b
t:aR= *_i32(a,uint32(l3)+16)
if aR<=0{goto aa
}
i= *_i32(a,uint32(l4)+4)
aS= *_i32(a,uint32(i)+20)
G=aR
H=aP
ab:aT=G+H
I=int32(*_u16(a,uint32(aQ+aT&-2)))
if I<aS{goto ac
}
bL= *_i32(a,uint32(i)+12)
aU=bL+I+(0-aS)
ad:J=int32(uint32(aT)>>1)
aV=Fn37990(m,F,aU)
a=m.M
if aV<0{goto ae
}
if aV==0{T=J
U=i
goto h
}
K=G
L=J+1
af:if L<K{G=K
H=L
goto ab
}
d=0
goto b
aa:d=0
goto b
ac:bK= *_i32(a,uint32(i)+4)
aU=bK+I
goto ad
ae:K=J
L=H
goto af
u:d=0
goto b
w:bN= *_i32(a,uint32(N)+4)
aX=bN+Q
goto x
y:R=j
S=P
goto z
Y:V=int32(*_u16(a,uint32(aZ+T<<1)))
a0= *_i32(a,uint32(U)+32)
if a0<=V{goto ag
}
a1=V
ah:a2=a1|1610612736
goto Z
ag:bP= *_i32(a,uint32(U)+28)
a1=bP+(V-a0)
goto ah
i:be= *_i32(a,uint32(l3)+8)
if be!=0{goto ai
}
b0= *_i32(a,uint32(l3)+12)
b1= *_i32(a,uint32(b0+ai<<2))
bh=b1
aj: *_i32(a,uint32(l4)+12)=bh
e=1
goto c
A:a6= *_i32(a,uint32(l3)+16)
if a6<=0{goto ak
}
k= *_i32(a,uint32(l4)+4)
a7= *_i32(a,uint32(k)+20)
W=a6
X=a4
al:a8=W+X
Y=int32(*_u16(a,uint32(a5+a8&-2)))
if Y<a7{goto am
}
bV= *_i32(a,uint32(k)+12)
a9=bV+Y+(0-a7)
an:Z=int32(uint32(a8)>>1)
ba=Fn37990(m,a3,a9)
a=m.M
if ba<0{goto ao
}
if ba==0{ai=Z
aj=k
goto i
}
aa=W
ab=Z+1
ap:if ab<aa{W=aa
X=ab
goto al
}
e=0
goto c
ak:e=0
goto c
am:bU= *_i32(a,uint32(k)+4)
a9=bU+Y
goto an
ao:aa=Z
ab=X
goto ap
B:e=0
goto c
D:bX= *_i32(a,uint32(ac)+4)
bc=bX+af
goto E
F:ag=l
ah=ae
goto G
ai:ak=int32(*_u16(a,uint32(be+ai<<1)))
bf= *_i32(a,uint32(aj)+32)
if bf<=ak{goto aq
}
bg=ak
ar:bh=bg|1610612736
goto aj
aq:bZ= *_i32(a,uint32(aj)+28)
bg=bZ+(ak-bf)
goto ar
j:bt= *_i32(a,uint32(l3)+8)
if bt!=0{goto as
}
b8= *_i32(a,uint32(l3)+12)
b9= *_i32(a,uint32(b8+ax<<2))
bw=b9
at: *_i32(a,uint32(l4)+12)=bw
f=1
goto d
H:bl= *_i32(a,uint32(l3)+16)
if bl<=0{goto au
}
n= *_i32(a,uint32(l4)+4)
bm= *_i32(a,uint32(n)+20)
al=bl
am=bj
av:bn=al+am
an=int32(*_u16(a,uint32(bk+bn&-2)))
if an<bm{goto aw
}
b3= *_i32(a,uint32(n)+12)
bo=b3+an+(0-bm)
ax:ao=int32(uint32(bn)>>1)
bp=Fn37990(m,bi,bo)
a=m.M
if bp<0{goto ay
}
if bp==0{ax=ao
ay=n
goto j
}
ap=al
aq=ao+1
az:if aq<ap{al=ap
am=aq
goto av
}
f=0
goto d
au:f=0
goto d
aw:b2= *_i32(a,uint32(n)+4)
bo=b2+an
goto ax
ay:ap=ao
aq=am
goto az
I:f=0
goto d
K:b5= *_i32(a,uint32(ar)+4)
br=b5+au
goto L
M:av=o
aw=at
goto N
as:az=int32(*_u16(a,uint32(bt+ax<<1)))
bu= *_i32(a,uint32(ay)+32)
if bu<=az{goto aA
}
bv=az
aB:bw=bv|1610612736
goto at
aA:b7= *_i32(a,uint32(ay)+28)
bv=b7+(az-bu)
goto aB
}
func Fn32584(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,o,g,p,h,q,i,e,r,f,j,k,s,l,t int32
var u,n,v,w,x,y,z,d int32
c=0
b=Fn15043(m,l1,25857320,25857404,c)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if b==0{d=c
goto a
}
g=int32(*_u16(a,uint32(l0)+8))
if g&1!=0{goto c
}
h=int32(*_u16(a,uint32(b)+8))
if h&1!=0{d=c
goto a
}
q= *_i32(a,uint32(l0)+12)
i=base.I32_extend16_s(g)
if i<0{goto d
}
e=i>>5
e:r= *_i32(a,uint32(b)+12)
f=base.I32_extend16_s(h)
if f<0{goto f
}
j=f>>5
g:if e!=j{d=c
goto a
}
k=l0+4
s= *_i32(a,uint32(b)+20)
if f&2!=0{goto h
}
l=s
i:t= *_i32(a,uint32(k)+16)
u=int32(*_u16(a,uint32(k)+4))
if u&2!=0{goto j
}
n=t
k:v=Fn37983(m,n,l,e<<1)
a=m.M
if base.B2i32(v==0)==0{d=c
goto a
}
l:w=int32(*_u8(a,uint32(l0)+68))
x=int32(*_u8(a,uint32(b)+68))
if w!=x{d=c
goto a
}
y=int32(*_u8(a,uint32(l0)+69))
z=int32(*_u8(a,uint32(b)+69))
d=base.B2i32(y==z)
a:return d
b:return 0
c:p=int32(*_u16(a,uint32(b)+8))
if p&1!=0{goto l
}
d=c
goto a
d:e=q
goto e
f:j=r
goto g
h:l=b+10
goto i
j:n=l0+10
goto k
}
func Fn32667(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,g,b,h,o,i,j,p,c,k,q,l,r,n int32
d=1536
if l1&d==d{b=384
goto a
}
if l1&1024!=0{b=224
goto a
}
e=768
if l1&e==e{b=368
goto a
}
if l1&512!=0{goto c
}
f=216
d:if l1&256!=0{goto e
}
g=f
f:b=g
a:if l2<0{goto b
}
h=l0+b
o= *_i32(a,uint32(h)+4)
i= *_i32(a,uint32(h))
if o-i<=l2{goto b
}
j=i+l2
p= *_i32(a,uint32(l0)+12)
c=int32(*_i16(a,uint32(l0)+8))
if c<0{goto g
}
k=c>>5
h:if uint32(j)<uint32(k){goto i
}
n=65535
j:return n&65535
c:f=376
goto d
e:g=208
goto f
b:base.Wasm_trap_unreachable()
for{}
g:k=p
goto h
i:q= *_i32(a,uint32(l0)+20)
if c&2!=0{goto k
}
l=q
l:r=int32(*_u16(a,uint32(j<<1+l)))
n=r
goto j
k:l=l0+10
goto l
}
func Fn32691(m*base.Module,l0 int32,l1 float64){a:=m.M
var B,b,i,C,D,j,p,E,F,k,f,q,G,c,l,n int32
var H,d,I,g,r,J,K,s,t,u int32
var e,v,w,x,y,z,A,o,h int64
_=J
B=m.G0
b=B+ -64
m.G0=b
if base.F64_gt(l1,float64(0))!=0{goto c
}
*_i32(a,uint32(l0)+8)=65810
u=9
d: *_i32(a,uint32(l0)+24)=0
*_i32(a,uint32(l0))=u
m.G0=b- -64
return
c:e=0
*_i64(a,uint32(b)+8)=e
i=0
*_u8(a,uint32(b)+4)=uint8(i)
*_u16(a,uint32(b)+16)=uint16(i)
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+48)=e
*_u16(a,uint32(b)+56)=uint16(i)
*_i32(a,uint32(b))=25855028
Fn32429(m,b,l1)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
Fn32434(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
j= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=0
v=0
p= *_i32(a,uint32(b)+12)
E= *_i32(a,uint32(b)+8)
F= *_i32(a,uint32(b)+44)
k=E+F
f=p+k-1
if 0<=f{goto e
}
o=v
f:I=int32(*_u8(a,uint32(b)+16))
if I&1!=0{goto g
}
h=o
h:g=0
*_i32(a,uint32(l0)+20)=g
*_u16(a,uint32(l0)+16)=uint16(j)
*_i64(a,uint32(l0)+8)=h
if base.I32_extend16_s(j)<=g{goto i
}
r=g
j: *_u16(a,uint32(l0)+18)=uint16(r)
J=Fn32393(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if h==5{goto k
}
s=5
l:if h==1{goto m
}
t=s
n:u=t
goto d
b:return
e:q=2
w= *_i64(a,uint32(b)+48)
G=int32(*_u8(a,uint32(b)+56))
c=f-k
x=v
l=f<<(uint(q)%32)-k<<(uint(q)%32)
y=base.I64_extend_i32_u(f)+1
o:if G&1!=0{goto p
}
if 15<uint32(c){d=0
goto a
}
d=base.I32_wrap_i64(int64(uint64(w)>>(uint(base.I64_extend_i32_u(l))%64)))&15
a:z=base.I64_extend8_s(base.I64_extend_i32_u(d))+x*10
A=y-1
if 0<A{c=c-1
x=z
l=l-4
y=A
goto o
}
o=z
goto f
p:n=0
if c<n{d=n
goto a
}
if p<=c{d=n
goto a
}
H=int32(*_u8(a,uint32(c+base.I32_wrap_i64(w))))
d=H
goto a
g:h=0-o
goto h
i:r=g-j
goto j
k:s=7
goto l
m:t=6
goto n
}
func Fn32715(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,c,j,k,l,f,d,n,g,o,p,q,r,e,s,h int32
var t,u,v,w,b int32
if l0==l1{goto c
}
i= *_i32(a,uint32(l0))
switch i-1{case 0,1:goto e
default:}
d:f= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=f
switch f-1{case 0:goto f
case 1:goto g
default:}
c:return
e:c= *_i32(a,uint32(l0)+4)
if c==0{goto d
}
j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l==0{goto d
}
b:return
a: *_i32(a,uint32(l0)+4)=b
goto c
g:e=0
s= *_i32(a,uint32(l1)+4)
if s==e{b=e
goto a
}
h=Fn34278(m,84)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if h==0{b=e
goto a
}
u= *_i32(a,uint32(l1)+4)
v=Fn32905(m,h,u)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=v
goto a
f:d=0
n= *_i32(a,uint32(l1)+4)
if n==d{b=d
goto a
}
g=Fn34278(m,2436)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if g==0{b=d
goto a
}
p= *_i32(a,uint32(l1)+4)
q=Fn31892(m,g,p)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=q
goto a
}
func Fn32752(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,i,c,j,d,k,l,n,o,e,f,p,g,h int32
var q int64
b=Fn37997(m,l1)
a=m.M
if b<=34{goto c
}
c=Fn34278(m,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d= *_i32(a,uint32(l0))
if c==0{goto d
}
k= *_i32(a,uint32(d)+8)
*_i32(a,uint32(c)+8)=k
q= *_i64(a,uint32(d))
*_i64(a,uint32(c))=q
l=int32(*_u8(a,uint32(l0)+8))
if l!=0{goto e
}
f:o=1
*_u8(a,uint32(l0)+8)=uint8(o)
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
e=c
f=b
b: *_i32(a,uint32(l0)+60)=f
Fn32738(m,e,l1,l0+60)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g= *_i32(a,uint32(l0)+80)
if g&1!=0{goto g
}
if g==0{goto h
}
h=16
i: *_i32(a,uint32(l2))=h
h:return
c:i= *_i32(a,uint32(l0))
e=i
f=34
goto b
a:return
d:e=d
f=b
goto b
e:Fn34280(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto f
g:h=65808
goto i
}
func Fn32793(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,e,f,h,i,s,t,j,k,l,n,g,o,u int32
var c,v,w,x,y,b,z,A,B,C,D,d int32
_=w
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
e=r-48
m.G0=e
f=0
h=12
i=l0+h
s=int32(*_u8(a,uint32(i)+4))
switch s{case 0:l=9844351
goto c
case 1:goto f
case 2:goto g
default:}
base.Wasm_trap_unreachable()
for{}
e:base.Wasm_trap_unreachable()
for{}
d:g=0
o=Fn34401(m,e+h,n,g,g,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=Fn32780(m,o,1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn34397(m,o)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l2))
if 0<y{d=f
goto b
}
b=Fn34278(m,20)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b==0{goto h
}
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b))=25862108
D= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=D+1
d=b
b:m.G0=e+48
return d
c:n=l
goto d
f:l=l0+31
goto c
g:t= *_i32(a,uint32(i)+28)
j= *_i32(a,uint32(t)+4)
if j!=0{goto i
}
k=9844351
j:n=k
goto d
i:k=j
goto j
a:return 0
h: *_i32(a,uint32(l2))=7
if c==0{d=f
goto b
}
A= *_i32(a,uint32(c))
B= *_i32(a,uint32(A)+4)
m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=f
goto b
}
func Fn32844(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,i,j,k,f,l,n,o,g,p,q,r,h int32
var s,t,u,v,w,x,y int32
_,_=v,x
*_i32(a,uint32(l0))=25863604
b= *_i32(a,uint32(l0)+168)
if b!=0{goto c
}
d:f= *_i32(a,uint32(l0)+164)
if f!=0{goto e
}
f:g= *_i32(a,uint32(l0)+160)
if g!=0{goto g
}
h:h= *_i32(a,uint32(l0)+156)
if h!=0{goto i
}
b:v=Fn35521(m,l0+76)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn35521(m,l0+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return l0
c:d=b-4
e= *_i32(a,uint32(d))
if e!=0{goto j
}
k:Fn33742(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto d
j:c=e<<6+b+ -64
l:i=Fn35521(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=i{c=c+ -64
goto l
}
goto k
a:return 0
e:l=Fn35414(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn33742(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto f
g:p=Fn35414(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn33742(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto h
i:s=Fn35414(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn33742(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn32989(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,j,k,e,l,n,o,p,q,r,s,t,f,u int32
var g,d,v,w,x,y,z,A,b,B int32
var C,D int64
c=0
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0))
e=4
l= *_i32(a,uint32(k-e))
n= *_i32(a,uint32(l)+4)
o= *_i32(a,uint32(l1))
p= *_i32(a,uint32(o-e))
q= *_i32(a,uint32(p)+4)
if n!=q{b=c
goto a
}
r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l1)+4)
if r!=s{b=c
goto a
}
t= *_i32(a,uint32(l0)+8)
f=0
u= *_i32(a,uint32(l1)+8)
if base.B2i32(t==f)==base.B2i32(u!=f){b=c
goto a
}
g= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l0)+12)
if d!=0{goto c
}
if g!=0{b=c
goto a
}
d:C= *_i64(a,uint32(l0)+16)
D= *_i64(a,uint32(l1)+16)
if C!=D{b=c
goto a
}
z= *_i32(a,uint32(l0)+24)
A= *_i32(a,uint32(l1)+24)
b=base.B2i32(z==A)
a:B=m.G0
m.G0=B+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:v= *_i32(a,uint32(d))
w= *_i32(a,uint32(v)+12)
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,d,g)
a=m.M
y=m.ExcPending
if y!=0{goto e
}
if x!=0{goto d
}
b=c
goto a
e:return 0
}
func Fn33032(m*base.Module,l0 int32,l1 int64)int32{var a,b,c,d,e,f,g,h,i,j,k,l,n int32
a=base.I32_wrap_i64(l1)
b=255
c=(l0-a>>8)*(a&127)+base.I32_wrap_i64(int64(uint64(l1)>>40))&b-2
d=base.I32_div_s(c,int32(254))
e=d+base.I32_wrap_i64(int64(uint64(l1)>>48))&b
if a&128!=0{f=e-4
g=251
h=base.I32_div_s(f,g)
l=h
n=(f-h*g)<<16+262144
}else{i=e-2
j=254
k=base.I32_div_s(i,j)
l=k
n=(i-k*j)<<16+131072
}
return base.I32_wrap_i64(int64(uint64(l1)>>32))&-16777216+l<<24|(n|((c-d*254)<<8+512))
}
func Fn33136(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var b,f,g,c float64
var d,e,h,i,j int32
var k,l,n,o int64
switch l1{case 0:goto b
case 1:goto c
case 2:goto d
case 3:goto e
case 4:goto f
default:case 6:goto g
case 7:goto h
}
base.Wasm_trap_unreachable()
for{}
a:return c
i:o= *_i64(a,uint32(l0)+40)
g=Fn37887(m,float64(10),base.F64_convert_i32_s(e))
a=m.M
c=base.F64_convert_i64_s(base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(g,base.F64_convert_i64_s(o)))))
goto a
h:j= *_i32(a,uint32(l0)+48)
return base.F64_convert_i32_s(j)
g:i= *_i32(a,uint32(l0)+48)
return base.F64_convert_i32_s(i)
f:h= *_i32(a,uint32(l0)+16)
return base.F64_convert_i32_s(h)
e:n= *_i64(a,uint32(l0)+32)
return base.F64_convert_i64_s(n)
d:l= *_i64(a,uint32(l0)+24)
return base.F64_convert_i64_s(l)
c:e= *_i32(a,uint32(l0)+48)
if e!=0{goto i
}
k= *_i64(a,uint32(l0)+40)
return base.F64_convert_i64_s(k)
b:b= *_f64(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+48)
if d==0{c=b
goto a
}
f=Fn37887(m,float64(10),base.F64_convert_i32_s(d))
a=m.M
return base.F64_mul(f,b)
}
func Fn33172(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,k,l,b,n,o,p,q,c,r,s,t,u,v,d,w int32
var e,x,f,y,z,A,g,B,h,C,D,i int32
_,_=u,C
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
b=l-48
m.G0=b
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+24)
p=m.T0[o].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto c
}
c=Fn34399(m,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1))
t= *_i32(a,uint32(s)+44)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,l1,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=Fn33805(m,c,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=0
x= *_i32(a,uint32(l3))
if x<=e{goto d
}
e:if d==0{h=e
goto f
}
g=e
g:Fn34825(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=g
f:C=Fn34397(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=h
h:m.G0=b+48
return i
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:i=0
goto h
i:z=Fn33365(m,f,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=z
goto g
d:f=Fn34278(m,64)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if f!=0{goto i
}
*_i32(a,uint32(l3))=7
goto e
}
func Fn33226(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,b,i,j,k,c,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D int32
_,_,_,_,_,_,_=p,r,t,v,x,z,B
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25879196
g= *_i32(a,uint32(l0)+16)
Fn35846(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b= *_i32(a,uint32(l0)+612)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+616)
if c!=0{goto f
}
b:p=Fn35414(m,l0+456)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn35414(m,l0+304)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn35521(m,l0+236)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn35414(m,l0+84)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn35874(m,l0+60)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn35905(m,l0+40)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn35896(m,l0+20)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=m.G0
m.G0=D+32
return l0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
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
func Fn33262(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,b,l,n,o,p,d,e,g,h,i,j,q,r,s,t int32
var f,u,v,c int32
var w,x int64
k=m.G0
b=k-256
m.G0=b
l= *_i32(a,uint32(l6))
if 0<l{c=l5
goto a
}
n= *_i32(a,uint32(l0)+36)
o=Fn33244(m,n,l1,l2,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o!=l4{goto c
}
if l4<=0{c=l5
goto a
}
d=b
e=l3
g=l4
d:w= *_i64(a,uint32(e))
x= *_i64(a,uint32(d))
if w!=x{goto c
}
h=8
i=g-1
if i!=0{d=d+h
e=e+h
g=i
goto d
}
c=l5
a:m.G0=b+256
return c
c:if l5== -1{goto e
}
f=l5
f:u= *_i32(a,uint32(l0)+36)
Fn33231(m,u,l1,l2,f,l6)
a=m.M
v=m.ExcPending
if v==0{c=f
goto a
}
b:return 0
e:j= *_i32(a,uint32(l0)+36)
q= *_i32(a,uint32(j))
r= *_i32(a,uint32(q)+16)
s=m.T0[r].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,l3,l4,l6)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
f=s
goto f
}
func Fn33357(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,h,i,c,d,j,k,e,f,l,n,o,p,q,r,s int32
var t,u,v,b,w int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
c=0
if base.B2i32(l1<=l4)&base.B2i32(c<l1)==c{goto d
}
j= *_i32(a,uint32(l0)+16)
if 0<j{goto b
}
k= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+12)
f=k-e
if l1<=f{goto e
}
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+24)
q=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,l0,l2,e)
a=m.M
r=m.ExcPending
if r!=0{goto f
}
if q==0{goto b
}
s= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l5))=s-t
u= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(l0)+12)
b=u+v
a:w=m.G0
m.G0=w+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:d=0
*_i32(a,uint32(l5))=d
b=d
goto a
b: *_i32(a,uint32(l5))=l4
b=l3
goto a
e: *_i32(a,uint32(l5))=f
l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l0)+12)
b=l+n
goto a
f:return 0
}
func Fn33376(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,d,l,n,e,f,g,o,p,b,q,r,h,c int32
i= *_i32(a,uint32(l2))
if 0<i{c= -1
goto b
}
switch l1{case 0:b=2048
goto a
case 1:goto c
case 2:goto d
case 3:goto e
case 4:goto f
case 5:goto g
case 6:c=16
goto b
case 7:goto h
default:}
*_i32(a,uint32(l2))=1
return-1
b:return c
a:q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(q)+16)
if r&b!=0{goto i
}
h=16
j:c=h
goto b
e:b=1024
goto a
h:b=2
goto a
g:o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(o)+16)
return p>>12
f:b=1
goto a
d:l= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l)+16)
e=n&768
if e==512{goto k
}
f=25
l:if e!=0{goto m
}
g=16
n:return g
c:j= *_i32(a,uint32(l0)+8)
k=int32(*_u8(a,uint32(j)+16))
if k&12!=0{goto o
}
d=21
p:return d
o:d=20
goto p
k:f=24
goto l
m:g=f
goto n
i:h=17
goto j
}
func Fn33421(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,b,k,l,n,c,o,p,q,d,r,s,t,f int32
var e,u,v,w,x,y,z,A int32
var g int64
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
*_i32(a,uint32(l0))=25881952
b= *_i32(a,uint32(l0)+120)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+124)
if c!=0{goto f
}
g:d= *_i32(a,uint32(l0)+128)
if d!=0{goto h
}
i:f=l0+120
e= *_i32(a,uint32(l0)+132)
if e!=0{goto j
}
b:g=0
*_i64(a,uint32(f))=g
x=0
*_u8(a,uint32(l0)+116)=uint8(x)
*_i64(a,uint32(f)+8)=g
y=Fn33564(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=m.G0
m.G0=A+32
return y
c:base.Wasm_trap_unreachable()
for{}
d:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n==0{goto e
}
a:return 0
f:o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+4)
m.T0[p].(func(*base.Module,int32))(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto g
h:r= *_i32(a,uint32(d))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto i
j:u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32))(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn33519(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,h,a,i,j,k,c,e,f,l,g,n,o,p,q,r int32
var s int64
_=q
d=0
h=m.G0
a=h-80
m.G0=a
i=25882144
j=2
*(*uint16)(unsafe.Add(b,uint32(a)+12))=uint16(j)
*(*int32)(unsafe.Add(b,uint32(a)+8))=26254004
k=int32(*(*uint16)(unsafe.Add(b,_consts[212])))
if k!=0{goto b
}
g=d
c: *(*int32)(unsafe.Add(b,uint32(a)+76))=g
*(*int32)(unsafe.Add(b,uint32(a)+72))=i
s= *(*int64)(unsafe.Add(b,uint32(a)+72))
*(*int64)(unsafe.Add(b,uint32(a)))=s
Fn35561(m,a+8,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(b,uint32(l0)+320))
Fn33517(m,l0+92,l1,a+8,o+352,l2)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn35521(m,a+8)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
m.G0=a+80
return l1
b:c=25882146
e=d
d:f=e+1
l=int32(*(*uint16)(unsafe.Add(b,uint32(c))))
if l!=0{c=c+2
e=f
goto d
}
g=f
goto c
a:return 0
}
func Fn33714(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,g,h,i,c,j,k,l,d,n,e,o,p int32
f=m.G0
b=f-16
m.G0=b
Fn35503(m,l3)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
h=int32(*_u16(a,uint32(l1)+4))
if uint32(h)<32{goto a
}
Fn35368(m,28249164)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(b)+12)=0
c=Fn33704(m,l0,l1,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(b)+12)
l= *(*int32)(unsafe.Add(a,_consts[213]))
Fn37808(m,l)
a=m.M
if c==0{goto a
}
if 0<k{goto a
}
if base.I32_popcnt(l2)!=1{goto a
}
d=base.I32_ctz(l2)
if 6<uint32(d){goto a
}
n=int32(*_u8(a,uint32(d)+uint32(_consts[214])))
e= *_i32(a,uint32(c+n<<2))
if e==0{goto a
}
*_i32(a,uint32(b)+8)=e
Fn35513(m,l3,1,b+8,-1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=p
a:m.G0=b+16
return l3
b:return 0
}
func Fn33715(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,g,h,i,c,j,k,l,d,n,e,o,p int32
f=m.G0
b=f-16
m.G0=b
Fn35503(m,l3)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
h=int32(*_u16(a,uint32(l1)+4))
if uint32(h)<32{goto a
}
Fn35368(m,28249164)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(b)+12)=0
c=Fn33703(m,l0,l1,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(b)+12)
l= *(*int32)(unsafe.Add(a,_consts[213]))
Fn37808(m,l)
a=m.M
if c==0{goto a
}
if 0<k{goto a
}
if base.I32_popcnt(l2)!=1{goto a
}
d=base.I32_ctz(l2)
if 6<uint32(d){goto a
}
n=int32(*_u8(a,uint32(d)+uint32(_consts[214])))
e= *_i32(a,uint32(c+n<<2))
if e==0{goto a
}
*_i32(a,uint32(b)+8)=e
Fn35513(m,l3,1,b+8,-1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=p
a:m.G0=b+16
return l3
b:return 0
}
func Fn33719(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,c,i,j,k,d,l,e,n,b,o,p,f,g,q,r int32
var s,t int32
Fn35368(m,28249088)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=l0+56
i= *_i32(a,uint32(l0)+76)
if i!=0{goto c
}
d:k= *(*int32)(unsafe.Add(a,_consts[215]))
Fn37808(m,k)
a=m.M
d= *_i32(a,uint32(l0)+64)
if d!=0{goto e
}
f:e=0
n= *_i32(a,uint32(l4))
if e<n{goto b
}
b= *_i32(a,uint32(l1)+12)
o= *_i32(a,uint32(l1)+8)
*_i64(a,uint32(l1)+8)=0
if b==0{goto b
}
p= *_i32(a,uint32(l2)+8)
f=int32(*_i16(a,uint32(l2)+4))
if f<0{goto g
}
g=f>>5
h:if g-l3==o{goto i
}
q=int32(*_u8(a,uint32(l0)+52))
if q!=0{goto j
}
r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:return e
a:return 0
c:Fn33689(m,c,l4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto d
e:Fn33691(m,c,d,l2,l3,l3,l1,l4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto f
g:g=p
goto h
i:return b
j:return b
}
func Fn33722(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,g,h,i,d,b,f,c,j,k,l,n,o,p int32
e=0
g= *_i32(a,uint32(l4))
if e<g{goto a
}
h=int32(*_u8(a,uint32(l0)+28))
if h!=0{goto a
}
i=1
*_u8(a,uint32(l0)+28)=uint8(i)
d=l0
b=e
c:f= *_i32(a,uint32(d))
if f!=0{goto d
}
if 5<uint32(b){goto a
}
e:d=d+4
b=b+1
goto c
a:return
d:c=Fn34278(m,12)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if c==0{goto f
}
*_i32(a,uint32(c)+4)=l2
*_i32(a,uint32(c)+8)=l1
l=int32(*_u8(a,uint32(b)+uint32(_consts[216])))
*_i32(a,uint32(c))=l
Fn33687(m,l3,f,c,l4)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(l4))
Fn34280(m,0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if 0<o{goto a
}
if uint32(b)<6{goto e
}
goto a
b:return
f: *_i32(a,uint32(l4))=7
Fn34280(m,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
return
}
func Fn33767(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ar,as,at,J,d,g,t,au,u,av,aw,b,ax,ay,az,aA int32
var aB,K,aC,aD,h,v,aE,aF,aG,w,aH,L,N,aI,aJ,O int32
var aK,aL,P,x,aM,Q,aN,i,aO,aP,R,e,j,aQ,aR,y int32
var S,aS,aT,T,U,V,z,W,A,X,Y,aU,aV,aW,aX,Z int32
var aY,aZ,k,c,aa,a0,a1,l,B,a2,a3,a4,C,a5,ab,ac int32
var a6,a7,ad,a8,a9,ae,D,ba,af,bb,n,bc,bd,ag,f,o int32
var be,bf,E,ah,bg,bh,ai,aj,ak,F,al,G,am,an,bi,bj int32
var bk,bl,ao,bm,bn,p,q int32
var H,r,ap,bo,bp,I,s,aq,bq,br float64
var bs,bt,bu,bv,bw,bx,by,bz int64
ar=m.G0
as=m.G4
if ar-as<65536{goto l
}
at=m.G0
J=16
d=at-J
m.G0=d
g=0
*_i32(a,uint32(d)+12)=g
t=d+12
au=m.G0
u=au-J
m.G0=u
av= *_i32(a,uint32(t))
if g<av{b=g
goto f
}
H=base.F64_floor(base.F64_div(l1,float64(8.64e+07)))
if base.F64_gt(H,float64(2.147483647e+09))|base.F64_lt(H,float64(-2.147483648e+09))!=0{goto m
}
aw=Fn32145(m,base.I32_trunc_sat_f64_s(H),u+14,t)
a=m.M
b=aw
f:m.G0=u+16
ax= *_i32(a,uint32(l0)+80)
if b<ax{goto n
}
K=0
aC= *_i32(a,uint32(l0)+80)
if b<aC{k=K
goto c
}
aD= *_i32(a,uint32(l0)+84)
if aD<b{k=K
goto c
}
h= *_i32(a,uint32(l0)+76)
v= *_i32(a,uint32(h)+24)
switch v{case 0:goto o
case 1:goto p
default:}
Q= *_i32(a,uint32(h)+4)
aN= *_i32(a,uint32(l0)+76)
i= *_i32(a,uint32(aN)+8)
if v!=3{e=i
goto a
}
if Q!=1{e=i
goto a
}
if i!=29{e=i
goto a
}
if b&3!=0{goto q
}
aO=base.I32_rem_s(b,int32(100))
if aO!=0{goto r
}
aP=base.I32_rem_s(b,int32(400))
if aP!=0{goto s
}
R=29
t:e=R
a:bv=Fn32143(m,b,Q,e)
a=m.M
j=base.B2i32(v==3)
r=base.F64_convert_i64_s(bv)
g:aQ= *_i32(a,uint32(l0)+76)
aR= *_i32(a,uint32(aQ)+12)
y=base.I32_trunc_sat_f64_s(r)
S=y+5
if-5<=y{goto u
}
aT=base.I32_div_u_s(-6-y,int32(7))
T=aT^ -1
v:U=S+T*-7
if U!=0{goto w
}
V=7
x:z=aR-V
if j!=0{goto y
}
W=7
z:A=0
if j!=0{goto A
}
X=base.B2i32(z<A)
B:if X!=0{goto C
}
Y=A
D:ap=base.F64_add(r,base.F64_convert_i32_s(z+Y))
E:aU= *_i32(a,uint32(l0)+76)
aV= *_i32(a,uint32(aU)+20)
*_f64(a,uint32(d))=base.F64_add(base.F64_mul(ap,float64(8.64e+07)),base.F64_convert_i32_s(aV))
aW= *_i32(a,uint32(l0)+76)
aX= *_i32(a,uint32(aW)+28)
if aX!=2{goto F
}
G:Z=1
aY= *_i32(a,uint32(l0)+76)
aZ= *_i32(a,uint32(aY)+28)
if aZ!=0{k=Z
goto c
}
bp= *_f64(a,uint32(d))
*_f64(a,uint32(d))=base.F64_sub(bp,base.F64_convert_i32_s(l3))
k=Z
c:if k==0{q=0
goto d
}
I= *_f64(a,uint32(d))
if base.F64_lt(I,l1)==0{goto H
}
I:c=b+1
aa=0
a0= *_i32(a,uint32(l0)+80)
if c<a0{p=aa
goto e
}
a1= *_i32(a,uint32(l0)+84)
if a1<c{p=aa
goto e
}
l= *_i32(a,uint32(l0)+76)
B= *_i32(a,uint32(l)+24)
switch B{case 0:goto J
case 1:goto K
default:}
af= *_i32(a,uint32(l)+4)
bb= *_i32(a,uint32(l0)+76)
n= *_i32(a,uint32(bb)+8)
if B!=3{f=n
goto b
}
if af!=1{f=n
goto b
}
if n!=29{f=n
goto b
}
if c&3!=0{goto L
}
bc=base.I32_rem_s(c,int32(100))
if bc!=0{goto M
}
bd=base.I32_rem_s(c,int32(400))
if bd!=0{goto N
}
ag=29
O:f=ag
b:bz=Fn32143(m,c,af,f)
a=m.M
o=base.B2i32(B==3)
s=base.F64_convert_i64_s(bz)
h:be= *_i32(a,uint32(l0)+76)
bf= *_i32(a,uint32(be)+12)
E=base.I32_trunc_sat_f64_s(s)
ah=E+5
if-5<=E{goto P
}
bh=base.I32_div_u_s(-6-E,int32(7))
ai=bh^ -1
Q:aj=ah+ai*-7
if aj!=0{goto R
}
ak=7
S:F=bf-ak
if o!=0{goto T
}
al=7
U:G=0
if o!=0{goto V
}
am=base.B2i32(F<G)
W:if am!=0{goto X
}
an=G
Y:aq=base.F64_add(s,base.F64_convert_i32_s(F+an))
Z:bi= *_i32(a,uint32(l0)+76)
bj= *_i32(a,uint32(bi)+20)
*_f64(a,uint32(l5))=base.F64_add(base.F64_mul(aq,float64(8.64e+07)),base.F64_convert_i32_s(bj))
bk= *_i32(a,uint32(l0)+76)
bl= *_i32(a,uint32(bk)+28)
if bl!=2{goto aa
}
ab:ao=1
bm= *_i32(a,uint32(l0)+76)
bn= *_i32(a,uint32(bm)+28)
if bn!=0{p=ao
goto e
}
br= *_f64(a,uint32(l5))
*_f64(a,uint32(l5))=base.F64_sub(br,base.F64_convert_i32_s(l3))
p=ao
e:q=p
d:m.G0=d+16
return q
l:base.Wasm_trap_unreachable()
for{}
m: *_i32(a,uint32(t))=1
b=g
goto f
n:ay= *_i32(a,uint32(l0))
az= *_i32(a,uint32(ay)+28)
aA=m.T0[az].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l2,l3,l5)
a=m.M
aB=m.ExcPending
if aB==0{q=aA
goto d
}
return 0
p:w= *_i32(a,uint32(h)+16)
aH= *_i32(a,uint32(l0)+76)
L= *_i32(a,uint32(aH)+4)
if 0<w{goto ac
}
aI= *_i32(a,uint32(l0)+76)
aJ= *_i32(a,uint32(aI)+4)
O=7
if b&3!=0{x=0
goto i
}
aK=base.I32_rem_s(b,int32(100))
if aK!=0{x=12
goto i
}
aL=base.I32_rem_s(b,int32(400))
if aL!=0{goto ad
}
P=12
ae:x=P
i:aM=int32(*_i8(a,uint32(x+(aJ+25843488))))
bu=Fn32143(m,b,L,aM)
a=m.M
j=1
r=base.F64_add(base.F64_convert_i32_s(w*O+O),base.F64_convert_i64_s(bu))
goto g
o:aE= *_i32(a,uint32(h)+4)
aF= *_i32(a,uint32(l0)+76)
aG= *_i32(a,uint32(aF)+8)
bs=Fn32143(m,b,aE,aG)
a=m.M
ap=base.F64_convert_i64_s(bs)
goto E
ac:N=7
bt=Fn32143(m,b,L,1)
a=m.M
j=0
r=base.F64_add(base.F64_convert_i32_u(w*N-N),base.F64_convert_i64_s(bt))
goto g
ad:P=0
goto ae
q:e=28
goto a
r:e=29
goto a
s:R=28
goto t
u:aS=base.I32_div_u_s(S,int32(7))
T=aS
goto v
w:V=U
goto x
y:W= -7
goto z
A:X=base.B2i32(A<z)
goto B
C:Y=W
goto D
F:bo= *_f64(a,uint32(d))
*_f64(a,uint32(d))=base.F64_sub(bo,base.F64_convert_i32_s(l2))
goto G
j: *_f64(a,uint32(l5))=I
q=1
goto d
H:if l4!=0{goto j
}
if base.F64_ne(l1,I)!=0{goto j
}
goto I
K:C= *_i32(a,uint32(l)+16)
a5= *_i32(a,uint32(l0)+76)
ab= *_i32(a,uint32(a5)+4)
if 0<C{goto af
}
a6= *_i32(a,uint32(l0)+76)
a7= *_i32(a,uint32(a6)+4)
ad=7
if c&3!=0{D=0
goto k
}
a8=base.I32_rem_s(c,int32(100))
if a8!=0{D=12
goto k
}
a9=base.I32_rem_s(c,int32(400))
if a9!=0{goto ag
}
ae=12
ah:D=ae
k:ba=int32(*_i8(a,uint32(D+(a7+25843488))))
by=Fn32143(m,c,ab,ba)
a=m.M
o=1
s=base.F64_add(base.F64_convert_i32_s(C*ad+ad),base.F64_convert_i64_s(by))
goto h
J:a2= *_i32(a,uint32(l)+4)
a3= *_i32(a,uint32(l0)+76)
a4= *_i32(a,uint32(a3)+8)
bw=Fn32143(m,c,a2,a4)
a=m.M
aq=base.F64_convert_i64_s(bw)
goto Z
af:ac=7
bx=Fn32143(m,c,ab,1)
a=m.M
o=0
s=base.F64_add(base.F64_convert_i32_u(C*ac-ac),base.F64_convert_i64_s(bx))
goto h
ag:ae=0
goto ah
L:f=28
goto b
M:f=29
goto b
N:ag=28
goto O
P:bg=base.I32_div_u_s(ah,int32(7))
ai=bg
goto Q
R:ak=aj
goto S
T:al= -7
goto U
V:am=base.B2i32(G<F)
goto W
X:an=al
goto Y
aa:bq= *_f64(a,uint32(l5))
*_f64(a,uint32(l5))=base.F64_sub(bq,base.F64_convert_i32_s(l2))
goto ab
}
func Fn33768(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ar,as,at,J,d,g,t,au,u,av,aw,b,ax,ay,az,aA int32
var aB,K,aC,aD,h,v,aE,aF,aG,w,aH,L,N,aI,aJ,O int32
var aK,aL,P,x,aM,Q,aN,i,aO,aP,R,e,j,aQ,aR,y int32
var S,aS,aT,T,U,V,z,W,A,X,Y,aU,aV,aW,aX,Z int32
var aY,aZ,k,c,aa,a0,a1,l,B,a2,a3,a4,C,a5,ab,ac int32
var a6,a7,ad,a8,a9,ae,D,ba,af,bb,n,bc,bd,ag,f,o int32
var be,bf,E,ah,bg,bh,ai,aj,ak,F,al,G,am,an,bi,bj int32
var bk,bl,ao,bm,bn,p,q int32
var H,r,ap,bo,bp,I,s,aq,bq,br float64
var bs,bt,bu,bv,bw,bx,by,bz int64
ar=m.G0
as=m.G4
if ar-as<65536{goto l
}
at=m.G0
J=16
d=at-J
m.G0=d
g=0
*_i32(a,uint32(d)+12)=g
t=d+12
au=m.G0
u=au-J
m.G0=u
av= *_i32(a,uint32(t))
if g<av{b=g
goto f
}
H=base.F64_floor(base.F64_div(l1,float64(8.64e+07)))
if base.F64_gt(H,float64(2.147483647e+09))|base.F64_lt(H,float64(-2.147483648e+09))!=0{goto m
}
aw=Fn32145(m,base.I32_trunc_sat_f64_s(H),u+14,t)
a=m.M
b=aw
f:m.G0=u+16
ax= *_i32(a,uint32(l0)+84)
if ax<b{goto n
}
K=0
aC= *_i32(a,uint32(l0)+80)
if b<aC{k=K
goto c
}
aD= *_i32(a,uint32(l0)+84)
if aD<b{k=K
goto c
}
h= *_i32(a,uint32(l0)+76)
v= *_i32(a,uint32(h)+24)
switch v{case 0:goto o
case 1:goto p
default:}
Q= *_i32(a,uint32(h)+4)
aN= *_i32(a,uint32(l0)+76)
i= *_i32(a,uint32(aN)+8)
if v!=3{e=i
goto a
}
if Q!=1{e=i
goto a
}
if i!=29{e=i
goto a
}
if b&3!=0{goto q
}
aO=base.I32_rem_s(b,int32(100))
if aO!=0{goto r
}
aP=base.I32_rem_s(b,int32(400))
if aP!=0{goto s
}
R=29
t:e=R
a:bv=Fn32143(m,b,Q,e)
a=m.M
j=base.B2i32(v==3)
r=base.F64_convert_i64_s(bv)
g:aQ= *_i32(a,uint32(l0)+76)
aR= *_i32(a,uint32(aQ)+12)
y=base.I32_trunc_sat_f64_s(r)
S=y+5
if-5<=y{goto u
}
aT=base.I32_div_u_s(-6-y,int32(7))
T=aT^ -1
v:U=S+T*-7
if U!=0{goto w
}
V=7
x:z=aR-V
if j!=0{goto y
}
W=7
z:A=0
if j!=0{goto A
}
X=base.B2i32(z<A)
B:if X!=0{goto C
}
Y=A
D:ap=base.F64_add(r,base.F64_convert_i32_s(z+Y))
E:aU= *_i32(a,uint32(l0)+76)
aV= *_i32(a,uint32(aU)+20)
*_f64(a,uint32(d))=base.F64_add(base.F64_mul(ap,float64(8.64e+07)),base.F64_convert_i32_s(aV))
aW= *_i32(a,uint32(l0)+76)
aX= *_i32(a,uint32(aW)+28)
if aX!=2{goto F
}
G:Z=1
aY= *_i32(a,uint32(l0)+76)
aZ= *_i32(a,uint32(aY)+28)
if aZ!=0{k=Z
goto c
}
bp= *_f64(a,uint32(d))
*_f64(a,uint32(d))=base.F64_sub(bp,base.F64_convert_i32_s(l3))
k=Z
c:if k==0{q=0
goto d
}
I= *_f64(a,uint32(d))
if base.F64_gt(I,l1)==0{goto H
}
I:c=b-1
aa=0
a0= *_i32(a,uint32(l0)+80)
if c<a0{p=aa
goto e
}
a1= *_i32(a,uint32(l0)+84)
if a1<c{p=aa
goto e
}
l= *_i32(a,uint32(l0)+76)
B= *_i32(a,uint32(l)+24)
switch B{case 0:goto J
case 1:goto K
default:}
af= *_i32(a,uint32(l)+4)
bb= *_i32(a,uint32(l0)+76)
n= *_i32(a,uint32(bb)+8)
if B!=3{f=n
goto b
}
if af!=1{f=n
goto b
}
if n!=29{f=n
goto b
}
if c&3!=0{goto L
}
bc=base.I32_rem_s(c,int32(100))
if bc!=0{goto M
}
bd=base.I32_rem_s(c,int32(400))
if bd!=0{goto N
}
ag=29
O:f=ag
b:bz=Fn32143(m,c,af,f)
a=m.M
o=base.B2i32(B==3)
s=base.F64_convert_i64_s(bz)
h:be= *_i32(a,uint32(l0)+76)
bf= *_i32(a,uint32(be)+12)
E=base.I32_trunc_sat_f64_s(s)
ah=E+5
if-5<=E{goto P
}
bh=base.I32_div_u_s(-6-E,int32(7))
ai=bh^ -1
Q:aj=ah+ai*-7
if aj!=0{goto R
}
ak=7
S:F=bf-ak
if o!=0{goto T
}
al=7
U:G=0
if o!=0{goto V
}
am=base.B2i32(F<G)
W:if am!=0{goto X
}
an=G
Y:aq=base.F64_add(s,base.F64_convert_i32_s(F+an))
Z:bi= *_i32(a,uint32(l0)+76)
bj= *_i32(a,uint32(bi)+20)
*_f64(a,uint32(l5))=base.F64_add(base.F64_mul(aq,float64(8.64e+07)),base.F64_convert_i32_s(bj))
bk= *_i32(a,uint32(l0)+76)
bl= *_i32(a,uint32(bk)+28)
if bl!=2{goto aa
}
ab:ao=1
bm= *_i32(a,uint32(l0)+76)
bn= *_i32(a,uint32(bm)+28)
if bn!=0{p=ao
goto e
}
br= *_f64(a,uint32(l5))
*_f64(a,uint32(l5))=base.F64_sub(br,base.F64_convert_i32_s(l3))
p=ao
e:q=p
d:m.G0=d+16
return q
l:base.Wasm_trap_unreachable()
for{}
m: *_i32(a,uint32(t))=1
b=g
goto f
n:ay= *_i32(a,uint32(l0))
az= *_i32(a,uint32(ay)+32)
aA=m.T0[az].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l2,l3,l5)
a=m.M
aB=m.ExcPending
if aB==0{q=aA
goto d
}
return 0
p:w= *_i32(a,uint32(h)+16)
aH= *_i32(a,uint32(l0)+76)
L= *_i32(a,uint32(aH)+4)
if 0<w{goto ac
}
aI= *_i32(a,uint32(l0)+76)
aJ= *_i32(a,uint32(aI)+4)
O=7
if b&3!=0{x=0
goto i
}
aK=base.I32_rem_s(b,int32(100))
if aK!=0{x=12
goto i
}
aL=base.I32_rem_s(b,int32(400))
if aL!=0{goto ad
}
P=12
ae:x=P
i:aM=int32(*_i8(a,uint32(x+(aJ+25843488))))
bu=Fn32143(m,b,L,aM)
a=m.M
j=1
r=base.F64_add(base.F64_convert_i32_s(w*O+O),base.F64_convert_i64_s(bu))
goto g
o:aE= *_i32(a,uint32(h)+4)
aF= *_i32(a,uint32(l0)+76)
aG= *_i32(a,uint32(aF)+8)
bs=Fn32143(m,b,aE,aG)
a=m.M
ap=base.F64_convert_i64_s(bs)
goto E
ac:N=7
bt=Fn32143(m,b,L,1)
a=m.M
j=0
r=base.F64_add(base.F64_convert_i32_u(w*N-N),base.F64_convert_i64_s(bt))
goto g
ad:P=0
goto ae
q:e=28
goto a
r:e=29
goto a
s:R=28
goto t
u:aS=base.I32_div_u_s(S,int32(7))
T=aS
goto v
w:V=U
goto x
y:W= -7
goto z
A:X=base.B2i32(A<z)
goto B
C:Y=W
goto D
F:bo= *_f64(a,uint32(d))
*_f64(a,uint32(d))=base.F64_sub(bo,base.F64_convert_i32_s(l2))
goto G
j: *_f64(a,uint32(l5))=I
q=1
goto d
H:if l4!=0{goto j
}
if base.F64_ne(l1,I)!=0{goto j
}
goto I
K:C= *_i32(a,uint32(l)+16)
a5= *_i32(a,uint32(l0)+76)
ab= *_i32(a,uint32(a5)+4)
if 0<C{goto af
}
a6= *_i32(a,uint32(l0)+76)
a7= *_i32(a,uint32(a6)+4)
ad=7
if c&3!=0{D=0
goto k
}
a8=base.I32_rem_s(c,int32(100))
if a8!=0{D=12
goto k
}
a9=base.I32_rem_s(c,int32(400))
if a9!=0{goto ag
}
ae=12
ah:D=ae
k:ba=int32(*_i8(a,uint32(D+(a7+25843488))))
by=Fn32143(m,c,ab,ba)
a=m.M
o=1
s=base.F64_add(base.F64_convert_i32_s(C*ad+ad),base.F64_convert_i64_s(by))
goto h
J:a2= *_i32(a,uint32(l)+4)
a3= *_i32(a,uint32(l0)+76)
a4= *_i32(a,uint32(a3)+8)
bw=Fn32143(m,c,a2,a4)
a=m.M
aq=base.F64_convert_i64_s(bw)
goto Z
af:ac=7
bx=Fn32143(m,c,ab,1)
a=m.M
o=0
s=base.F64_add(base.F64_convert_i32_u(C*ac-ac),base.F64_convert_i64_s(bx))
goto h
ag:ae=0
goto ah
L:f=28
goto b
M:f=29
goto b
N:ag=28
goto O
P:bg=base.I32_div_u_s(ah,int32(7))
ai=bg
goto Q
R:ak=aj
goto S
T:al= -7
goto U
V:am=base.B2i32(G<F)
goto W
X:an=al
goto Y
aa:bq= *_f64(a,uint32(l5))
*_f64(a,uint32(l5))=base.F64_sub(bq,base.F64_convert_i32_s(l2))
goto ab
}
func Fn33777(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,e,j,k,l,n,o,p,q,r,s,t,u,b,v,w int32
var x,c,f,d,g,h int32
var y,z float64
if l0==l1{goto b
}
i= *_i32(a,uint32(l0))
e=4
j= *_i32(a,uint32(i-e))
k= *_i32(a,uint32(j)+4)
l= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l-e))
o= *_i32(a,uint32(n)+4)
if k!=o{goto a
}
p= *_i32(a,uint32(l0)+68)
q= *_i32(a,uint32(l1)+68)
if p!=q{goto a
}
r= *_i32(a,uint32(l0)+72)
s= *_i32(a,uint32(l1)+72)
if r!=s{goto a
}
t= *_i32(a,uint32(l0)+76)
u= *_i32(a,uint32(l1)+76)
if t!=u{goto a
}
b= *_i32(a,uint32(l0)+80)
v= *_i32(a,uint32(l1)+80)
if b!=v{goto a
}
if b<=0{goto c
}
w= *_i32(a,uint32(l1)+84)
x= *_i32(a,uint32(l0)+84)
c=x
f=b
d=w
d:y= *_f64(a,uint32(c))
z= *_f64(a,uint32(d))
if base.F64_ne(y,z)!=0{goto a
}
g=8
h=f-1
if h!=0{c=c+g
f=h
d=d+g
goto d
}
return 1
b:return 1
a:return 0
c:return 1
}
func Fn33869(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,r,s,t,c,u,l,i,v,w,x,y,z,n,j,o int32
var A,g,b,B,d,C,k,D,h,E,p,q,F,e int32
f=0
r=m.G0
s=m.G4
if r-s<65536{goto f
}
t=m.G0
c=t-16
m.G0=c
if l4==0{goto g
}
u= *_i32(a,uint32(l4))
if 0<u{e=f
goto a
}
if uint32(l1)<29{goto h
}
l=0
i:if l==0{goto j
}
i=Fn15043(m,l0,25862280,25838992,0)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
if i==0{goto k
}
w= *_i32(a,uint32(i))
x= *_i32(a,uint32(w)+156)
y=m.T0[x].(func(*base.Module,int32)int32)(m,i)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
*_i32(a,uint32(c)+12)=l2
n=y+l1<<6
j=n+4
o=c+12
A= *_i32(a,uint32(j)+8)
g=int32(*_i16(a,uint32(j)+4))
if g<0{goto l
}
b=g>>5
m:B= *_i32(a,uint32(l4))
if B<=0{goto n
}
p=b
o:q=p
p:F= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=F
e=q
a:m.G0=c+16
return e
f:base.Wasm_trap_unreachable()
for{}
g:e=f
goto a
h:l=l0
goto i
j: *_i32(a,uint32(l4))=1
e=f
goto a
c:return 0
k: *_i32(a,uint32(l4))=16
e=f
goto a
l:b=A
goto m
n:if l3<0{goto d
}
if g&1!=0{goto d
}
d= *_i32(a,uint32(o))
if l3==0{goto e
}
if d!=0{goto e
}
d: *_i32(a,uint32(l4))=1
q=b
goto p
e:if b<=0{h=d
goto b
}
if l3<b{h=d
goto b
}
C= *_i32(a,uint32(j)+16)
if g&2!=0{goto q
}
k=C
r:if k==d{h=d
goto b
}
Fn35776(m,d,k,b)
a=m.M
D= *_i32(a,uint32(o))
h=D
b:E=Fn35780(m,h,l3,b,l4)
a=m.M
p=E
goto o
q:k=n+10
goto r
}
func Fn33870(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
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
*_i64(a,uint32(l0)+260)=68719476736
*_i32(a,uint32(l0)+256)=l0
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
return l0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn33994(m*base.Module,l0 int32)int32{a:=m.M
var e,k,l,n,o,p,f,b,g,h,q,c,r,s,t,u int32
var d,i,v,w,j,x,y,z,A int32
_=y
e=0
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
o=int32(*_u8(a,uint32(l0)+1108))
if o==0{goto a
}
p= *_i32(a,uint32(l0)+1104)
if p==0{goto a
}
f= *_i32(a,uint32(l0)+1112)
if f<=0{goto a
}
b=e
g=f
h=e
e:q= *_i32(a,uint32(l0)+1104)
c= *_i32(a,uint32(q+b))
if c!=0{goto f
}
d=g
g:i=h+1
if i<d{b=b+4
g=d
h=i
goto e
}
a:v= *_i32(a,uint32(l0)+1104)
Fn34280(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
j= *_i32(a,uint32(l0)+1048)
if j!=0{goto h
}
c:y=Fn33987(m,l0+4)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A=m.G0
m.G0=A+32
return l0
d:base.Wasm_trap_unreachable()
for{}
f:r= *_i32(a,uint32(c))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,c)
a=m.M
t=m.ExcPending
if t==0{u= *_i32(a,uint32(l0)+1112)
d=u
goto g
}
b:return 0
h:Fn35245(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto c
goto c
}
func Fn34008(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,w,x,y,k,l,f,d,z,g,h,A,i,n,b,o int32
var p,q,c,e,B,j,C,D,E,F,G,H,r,s,I,t int32
var u,J int32
_=D
v=m.G0
w=m.G4
if v-w<65536{goto c
}
x=m.G0
m.G0=x-32
y= *_i32(a,uint32(l0)+16)
k=int32(*_i16(a,uint32(l0)+12))
if k<0{goto d
}
l=k>>5
e:if 0<l{goto f
}
g:J=m.G0
m.G0=J+32
return
c:base.Wasm_trap_unreachable()
for{}
d:l=y
goto e
f:f=l0+8
d=0
h:z= *_i32(a,uint32(f)+8)
g=int32(*_i16(a,uint32(f)+4))
if g<0{goto i
}
h=g>>5
j:if uint32(h)<=uint32(d){c=65535
goto a
}
A= *_i32(a,uint32(f)+16)
if g&2!=0{goto k
}
i=A
l:n=i+d<<1
b=int32(*_u16(a,uint32(n)))
if b&63488!=55296{c=b
goto a
}
if b&1024==0{goto m
}
if d<=0{c=b
goto a
}
q=int32(*_u16(a,uint32(n-2)))
if q&64512!=55296{c=b
goto a
}
c=b+q<<10-56613888
a:e=c
n:B= *_i32(a,uint32(l0)+80)
j=Fn33997(m,B,e)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if j==0{goto o
}
F= *_i32(a,uint32(j))
G= *_i32(a,uint32(F)+16)
m.T0[G].(func(*base.Module,int32,int32))(m,j,l1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
p:if uint32(e)<65536{goto q
}
r=2
r:s=r+d
I= *_i32(a,uint32(l0)+16)
t=int32(*_i16(a,uint32(l0)+12))
if t<0{goto s
}
u=t>>5
t:if s<u{d=s
goto h
}
goto g
i:h=z
goto j
k:i=l0+14
goto l
m:o=d+1
if o==h{c=b
goto a
}
p=int32(*_u16(a,uint32(i+o<<1)))
if p&64512!=56320{c=b
goto a
}
e=b<<10+p-56613888
goto n
b:return
o:D=Fn35407(m,l1,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto p
q:r=1
goto r
s:u=I
goto t
}
func Fn34009(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,w,x,y,k,l,f,d,z,g,h,A,i,n,b,o int32
var p,q,c,e,B,j,C,D,E,F,G,H,r,s,I,t int32
var u,J int32
_=D
v=m.G0
w=m.G4
if v-w<65536{goto c
}
x=m.G0
m.G0=x-32
y= *_i32(a,uint32(l0)+12)
k=int32(*_i16(a,uint32(l0)+8))
if k<0{goto d
}
l=k>>5
e:if 0<l{goto f
}
g:J=m.G0
m.G0=J+32
return
c:base.Wasm_trap_unreachable()
for{}
d:l=y
goto e
f:f=l0+4
d=0
h:z= *_i32(a,uint32(f)+8)
g=int32(*_i16(a,uint32(f)+4))
if g<0{goto i
}
h=g>>5
j:if uint32(h)<=uint32(d){c=65535
goto a
}
A= *_i32(a,uint32(f)+16)
if g&2!=0{goto k
}
i=A
l:n=i+d<<1
b=int32(*_u16(a,uint32(n)))
if b&63488!=55296{c=b
goto a
}
if b&1024==0{goto m
}
if d<=0{c=b
goto a
}
q=int32(*_u16(a,uint32(n-2)))
if q&64512!=55296{c=b
goto a
}
c=b+q<<10-56613888
a:e=c
n:B= *_i32(a,uint32(l0)+76)
j=Fn33997(m,B,e)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if j==0{goto o
}
F= *_i32(a,uint32(j))
G= *_i32(a,uint32(F)+16)
m.T0[G].(func(*base.Module,int32,int32))(m,j,l1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
p:if uint32(e)<65536{goto q
}
r=2
r:s=r+d
I= *_i32(a,uint32(l0)+12)
t=int32(*_i16(a,uint32(l0)+8))
if t<0{goto s
}
u=t>>5
t:if s<u{d=s
goto h
}
goto g
i:h=z
goto j
k:i=l0+10
goto l
m:o=d+1
if o==h{c=b
goto a
}
p=int32(*_u16(a,uint32(i+o<<1)))
if p&64512!=56320{c=b
goto a
}
e=b<<10+p-56613888
goto n
b:return
o:D=Fn35407(m,l1,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto p
q:r=1
goto r
s:u=I
goto t
}
func Fn34010(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,z,A,B,o,p,f,d,C,g,h,D,i,q,b,r int32
var s,t,c,j,k,l,E,n,F,G,H,e,I,J,K,L int32
var u,v,N,w,x,O int32
y=m.G0
z=m.G4
if y-z<65536{goto c
}
A=m.G0
m.G0=A-32
*_i32(a,uint32(l0)+80)=l1
B= *_i32(a,uint32(l0)+16)
o=int32(*_i16(a,uint32(l0)+12))
if o<0{goto d
}
p=o>>5
e:if 0<p{goto f
}
g:O=m.G0
m.G0=O+32
return
c:base.Wasm_trap_unreachable()
for{}
d:p=B
goto e
f:f=l0+8
d=0
h:C= *_i32(a,uint32(f)+8)
g=int32(*_i16(a,uint32(f)+4))
if g<0{goto i
}
h=g>>5
j:if uint32(h)<=uint32(d){c=65535
goto a
}
D= *_i32(a,uint32(f)+16)
if g&2!=0{goto k
}
i=D
l:q=i+d<<1
b=int32(*_u16(a,uint32(q)))
if b&63488!=55296{c=b
goto a
}
if b&1024==0{goto m
}
if d<=0{c=b
goto a
}
t=int32(*_u16(a,uint32(q-2)))
if t&64512!=55296{c=b
goto a
}
c=b+t<<10-56613888
a:j=c
n:k= *_i32(a,uint32(l0)+80)
l=0
E=int32(*_u16(a,uint32(k)+1110))
n=j-E
if n<l{e=l
goto b
}
F= *_i32(a,uint32(k)+1112)
if F<=n{e=l
goto b
}
G= *_i32(a,uint32(k)+1104)
H= *_i32(a,uint32(G+n<<2))
e=H
b:if e!=0{goto o
}
p:if uint32(j)<65536{goto q
}
u=2
r:v=u+d
N= *_i32(a,uint32(l0)+16)
w=int32(*_i16(a,uint32(l0)+12))
if w<0{goto s
}
x=w>>5
t:if v<x{d=v
goto h
}
goto g
i:h=C
goto j
k:i=l0+14
goto l
m:r=d+1
if r==h{c=b
goto a
}
s=int32(*_u16(a,uint32(i+r<<1)))
if s&64512!=56320{c=b
goto a
}
j=b<<10+s-56613888
goto n
o:I= *_i32(a,uint32(l0)+80)
J= *_i32(a,uint32(e))
K= *_i32(a,uint32(J)+24)
m.T0[K].(func(*base.Module,int32,int32))(m,e,I)
a=m.M
L=m.ExcPending
if L==0{goto p
}
return
q:u=1
goto r
s:x=N
goto t
}
func Fn34026(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,w,x,y,k,l,f,d,z,g,h,A,i,n,b,o int32
var p,q,c,e,B,j,C,D,E,F,G,H,r,s,I,t int32
var u,J int32
_=D
v=m.G0
w=m.G4
if v-w<65536{goto c
}
x=m.G0
m.G0=x-32
y= *_i32(a,uint32(l0)+20)
k=int32(*_i16(a,uint32(l0)+16))
if k<0{goto d
}
l=k>>5
e:if 0<l{goto f
}
g:J=m.G0
m.G0=J+32
return
c:base.Wasm_trap_unreachable()
for{}
d:l=y
goto e
f:f=l0+12
d=0
h:z= *_i32(a,uint32(f)+8)
g=int32(*_i16(a,uint32(f)+4))
if g<0{goto i
}
h=g>>5
j:if uint32(h)<=uint32(d){c=65535
goto a
}
A= *_i32(a,uint32(f)+16)
if g&2!=0{goto k
}
i=A
l:n=i+d<<1
b=int32(*_u16(a,uint32(n)))
if b&63488!=55296{c=b
goto a
}
if b&1024==0{goto m
}
if d<=0{c=b
goto a
}
q=int32(*_u16(a,uint32(n-2)))
if q&64512!=55296{c=b
goto a
}
c=b+q<<10-56613888
a:e=c
n:B= *_i32(a,uint32(l0)+76)
j=Fn33996(m,B,e)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if j==0{goto o
}
F= *_i32(a,uint32(j))
G= *_i32(a,uint32(F)+20)
m.T0[G].(func(*base.Module,int32,int32))(m,j,l1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
p:if uint32(e)<65536{goto q
}
r=2
r:s=r+d
I= *_i32(a,uint32(l0)+20)
t=int32(*_i16(a,uint32(l0)+16))
if t<0{goto s
}
u=t>>5
t:if s<u{d=s
goto h
}
goto g
i:h=z
goto j
k:i=l0+18
goto l
m:o=d+1
if o==h{c=b
goto a
}
p=int32(*_u16(a,uint32(i+o<<1)))
if p&64512!=56320{c=b
goto a
}
e=b<<10+p-56613888
goto n
b:return
o:D=Fn35407(m,l1,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto p
q:r=1
goto r
s:u=I
goto t
}
func Fn34027(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,w,x,y,k,l,f,d,z,g,h,A,i,n,b,o int32
var p,q,c,e,B,j,C,D,E,F,G,H,r,s,I,t int32
var u,J int32
_=D
v=m.G0
w=m.G4
if v-w<65536{goto c
}
x=m.G0
m.G0=x-32
y= *_i32(a,uint32(l0)+16)
k=int32(*_i16(a,uint32(l0)+12))
if k<0{goto d
}
l=k>>5
e:if 0<l{goto f
}
g:J=m.G0
m.G0=J+32
return
c:base.Wasm_trap_unreachable()
for{}
d:l=y
goto e
f:f=l0+8
d=0
h:z= *_i32(a,uint32(f)+8)
g=int32(*_i16(a,uint32(f)+4))
if g<0{goto i
}
h=g>>5
j:if uint32(h)<=uint32(d){c=65535
goto a
}
A= *_i32(a,uint32(f)+16)
if g&2!=0{goto k
}
i=A
l:n=i+d<<1
b=int32(*_u16(a,uint32(n)))
if b&63488!=55296{c=b
goto a
}
if b&1024==0{goto m
}
if d<=0{c=b
goto a
}
q=int32(*_u16(a,uint32(n-2)))
if q&64512!=55296{c=b
goto a
}
c=b+q<<10-56613888
a:e=c
n:B= *_i32(a,uint32(l0)+72)
j=Fn33996(m,B,e)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if j==0{goto o
}
F= *_i32(a,uint32(j))
G= *_i32(a,uint32(F)+20)
m.T0[G].(func(*base.Module,int32,int32))(m,j,l1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
p:if uint32(e)<65536{goto q
}
r=2
r:s=r+d
I= *_i32(a,uint32(l0)+16)
t=int32(*_i16(a,uint32(l0)+12))
if t<0{goto s
}
u=t>>5
t:if s<u{d=s
goto h
}
goto g
i:h=z
goto j
k:i=l0+14
goto l
m:o=d+1
if o==h{c=b
goto a
}
p=int32(*_u16(a,uint32(i+o<<1)))
if p&64512!=56320{c=b
goto a
}
e=b<<10+p-56613888
goto n
b:return
o:D=Fn35407(m,l1,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto p
q:r=1
goto r
s:u=I
goto t
}
func Fn34032(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,z,A,B,o,p,f,d,C,g,h,D,i,q,b,r int32
var s,t,c,j,k,l,E,n,F,G,H,e,I,J,K,L int32
var u,v,N,w,x,O int32
y=m.G0
z=m.G4
if y-z<65536{goto c
}
A=m.G0
m.G0=A-32
*_i32(a,uint32(l0)+76)=l1
B= *_i32(a,uint32(l0)+20)
o=int32(*_i16(a,uint32(l0)+16))
if o<0{goto d
}
p=o>>5
e:if 0<p{goto f
}
g:O=m.G0
m.G0=O+32
return
c:base.Wasm_trap_unreachable()
for{}
d:p=B
goto e
f:f=l0+12
d=0
h:C= *_i32(a,uint32(f)+8)
g=int32(*_i16(a,uint32(f)+4))
if g<0{goto i
}
h=g>>5
j:if uint32(h)<=uint32(d){c=65535
goto a
}
D= *_i32(a,uint32(f)+16)
if g&2!=0{goto k
}
i=D
l:q=i+d<<1
b=int32(*_u16(a,uint32(q)))
if b&63488!=55296{c=b
goto a
}
if b&1024==0{goto m
}
if d<=0{c=b
goto a
}
t=int32(*_u16(a,uint32(q-2)))
if t&64512!=55296{c=b
goto a
}
c=b+t<<10-56613888
a:j=c
n:k= *_i32(a,uint32(l0)+76)
l=0
E=int32(*_u16(a,uint32(k)+1110))
n=j-E
if n<l{e=l
goto b
}
F= *_i32(a,uint32(k)+1112)
if F<=n{e=l
goto b
}
G= *_i32(a,uint32(k)+1104)
H= *_i32(a,uint32(G+n<<2))
e=H
b:if e!=0{goto o
}
p:if uint32(j)<65536{goto q
}
u=2
r:v=u+d
N= *_i32(a,uint32(l0)+20)
w=int32(*_i16(a,uint32(l0)+16))
if w<0{goto s
}
x=w>>5
t:if v<x{d=v
goto h
}
goto g
i:h=C
goto j
k:i=l0+18
goto l
m:r=d+1
if r==h{c=b
goto a
}
s=int32(*_u16(a,uint32(i+r<<1)))
if s&64512!=56320{c=b
goto a
}
j=b<<10+s-56613888
goto n
o:I= *_i32(a,uint32(l0)+76)
J= *_i32(a,uint32(e))
K= *_i32(a,uint32(J)+24)
m.T0[K].(func(*base.Module,int32,int32))(m,e,I)
a=m.M
L=m.ExcPending
if L==0{goto p
}
return
q:u=1
goto r
s:x=N
goto t
}
func Fn34066(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,R,c,d,r,b,e,f,S,s,t,T,u,g,v,w int32
var l,x,y,z,A,n,B,C,D,U,E,o,F,h,i,V int32
var G,H,W,I,j,J,K,p,L,N,O,P,q,Q,X int32
k=0
R=m.G0
c=R-16
m.G0=c
d= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(d)+68)=l3
*_i32(a,uint32(d)+64)=k
r=l3-15
if k<r{b=r
}else{b=k
}
e=l3-b
f=d+72
S= *_i32(a,uint32(l2)+16)
s=int32(*_u16(a,uint32(l2)+4))
if s&2!=0{t=l2+6
}else{t=S
}
T= *_i32(a,uint32(l2)+8)
u=base.I32_extend16_s(s)
if u<0{g=T
}else{g=u>>5
}
if b<g{v=b
}else{v=g
}
w=0
if w<=b{l=v
}else{l=w
}
x=t+l<<1
if f==x{}else{y=g-l
if e<y{z=e
}else{z=y
}
A=0
if A<=e{n=z
}else{n=A
}
if n<=0{}else{B=n<<1
if B==0{}else{base.MemoryCopy(m,f,x,B)
}
}
}
*_i32(a,uint32(c)+12)=f
C=0
*_u16(a,uint32(f+e<<1))=uint16(C)
D=l3+15
U= *_i32(a,uint32(l2)+8)
E=int32(*_i16(a,uint32(l2)+4))
if E<C{o=U
}else{o=E>>5
}
if D<o{F=D
}else{F=o
}
h=F-l3
i=d+104
V= *_i32(a,uint32(l2)+16)
G=int32(*_u16(a,uint32(l2)+4))
if G&2!=0{H=l2+6
}else{H=V
}
W= *_i32(a,uint32(l2)+8)
I=base.I32_extend16_s(G)
if I<0{j=W
}else{j=I>>5
}
if l3<j{J=l3
}else{J=j
}
K=0
if K<=l3{p=J
}else{p=K
}
L=H+p<<1
if i==L{}else{N=j-p
if h<N{O=h
}else{O=N
}
P=0
if P<=h{q=O
}else{q=P
}
if q<=0{}else{Q=q<<1
if Q==0{}else{base.MemoryCopy(m,i,L,Q)
}
}
}
*_i32(a,uint32(c)+8)=i
*_i32(a,uint32(l4))=l1
X=0
*_u16(a,uint32(i+h<<1))=uint16(X)
m.G0=c+16
return l3
}
func Fn34072(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,Q,c,q,b,d,e,R,r,s,S,t,f,u,v,k int32
var w,x,y,z,l,A,B,C,T,D,n,E,g,h,U,F int32
var G,V,H,i,I,J,o,K,L,N,O,p,P,W int32
j=0
Q=m.G0
c=Q-16
m.G0=c
*_i32(a,uint32(l0)+64)=j
*_i32(a,uint32(l0)+68)=l3
q=l3-15
if j<q{b=q
}else{b=j
}
d=l3-b
e=l0+72
R= *_i32(a,uint32(l2)+16)
r=int32(*_u16(a,uint32(l2)+4))
if r&2!=0{s=l2+6
}else{s=R
}
S= *_i32(a,uint32(l2)+8)
t=base.I32_extend16_s(r)
if t<0{f=S
}else{f=t>>5
}
if b<f{u=b
}else{u=f
}
v=0
if v<=b{k=u
}else{k=v
}
w=s+k<<1
if e==w{}else{x=f-k
if d<x{y=d
}else{y=x
}
z=0
if z<=d{l=y
}else{l=z
}
if l<=0{}else{A=l<<1
if A==0{}else{base.MemoryCopy(m,e,w,A)
}
}
}
*_i32(a,uint32(c)+12)=e
B=0
*_u16(a,uint32(e+d<<1))=uint16(B)
C=l3+15
T= *_i32(a,uint32(l2)+8)
D=int32(*_i16(a,uint32(l2)+4))
if D<B{n=T
}else{n=D>>5
}
if C<n{E=C
}else{E=n
}
g=E-l3
h=l0+104
U= *_i32(a,uint32(l2)+16)
F=int32(*_u16(a,uint32(l2)+4))
if F&2!=0{G=l2+6
}else{G=U
}
V= *_i32(a,uint32(l2)+8)
H=base.I32_extend16_s(F)
if H<0{i=V
}else{i=H>>5
}
if l3<i{I=l3
}else{I=i
}
J=0
if J<=l3{o=I
}else{o=J
}
K=G+o<<1
if h==K{}else{L=i-o
if g<L{N=g
}else{N=L
}
O=0
if O<=g{p=N
}else{p=O
}
if p<=0{}else{P=p<<1
if P==0{}else{base.MemoryCopy(m,h,K,P)
}
}
}
*_i32(a,uint32(c)+8)=h
*_i32(a,uint32(l4))=l1
W=0
*_u16(a,uint32(h+g<<1))=uint16(W)
m.G0=c+16
return l3
}
func Fn34276(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,l,D,c,E,F,b,e,d,r,G,s,f,H,n,I int32
var J,K,L,N,o,g,O,t,u,v,w,x,h,i,y,j int32
var P,z,k,Q,A,p,B,R,C,S,T int32
q=int32(*_u16(a,uint32(l1)+4))
l=base.I32_extend16_s(q)
if q&17!=0{c=0
goto a
}
if l&2!=0{c=l1+6
goto a
}
D= *_i32(a,uint32(l1)+16)
c=D
a:E= *_i32(a,uint32(l2))
if 0<E{goto b
}
F= *_i32(a,uint32(l1)+8)
if l<0{goto f
}
b=l>>5
g:e=c
d=b
h:if d<0{goto i
}
if d==0{goto j
}
G=int32(*_u16(a,uint32(e)))
s=d-1
f=G
k:if uint32(f)<=127{goto l
}
m:n=0
c:if n==0{goto n
}
I= *_i32(a,uint32(l0)+52)
J=Fn34269(m,l0,b+I+1,0,l2)
a=m.M
K=m.ExcPending
if K!=0{goto o
}
if J==0{goto b
}
L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(l0)+52)
o=L+N
if b<=0{goto d
}
if b&1!=0{goto p
}
v=c
w=o
x=b
q:if b==1{goto d
}
h=v
i=w
y=x+2
r:j=int32(*_u16(a,uint32(h)))
if uint32(j)<=127{goto s
}
t:z=0
u: *_u8(a,uint32(i))=uint8(z)
k=int32(*_u16(a,uint32(h+2)))
if uint32(k)<=127{goto v
}
e:A=0
w: *_u8(a,uint32(i+1))=uint8(A)
p=2
B=y-p
if p<B{h=h+4
i=i+p
y=B
goto r
}
d:R= *_i32(a,uint32(l0)+52)
C=R+b
*_i32(a,uint32(l0)+52)=C
S= *_i32(a,uint32(l0))
T=0
*_u8(a,uint32(S+C))=uint8(T)
b:return l0
f:b=F
goto g
i:r=int32(*_u16(a,uint32(e)))
if r!=0{s=d
f=r
goto k
}
n=1
goto c
j:n=1
goto c
l:H= *_i32(a,uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[217]))
if int32(uint32(H)>>(uint(f)%32))&1!=0{e=e+2
d=s
goto h
}
goto m
n: *_i32(a,uint32(l2))=26
return l0
o:return 0
p:g=int32(*_u16(a,uint32(c)))
if uint32(g)<=127{goto x
}
y:t=0
z: *_u8(a,uint32(o))=uint8(t)
u=1
v=c+2
w=o+u
x=b-u
goto q
x:O= *_i32(a,uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[217]))
if int32(uint32(O)>>(uint(g)%32))&1!=0{t=g
goto z
}
goto y
s:P= *_i32(a,uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[217]))
if int32(uint32(P)>>(uint(j)%32))&1!=0{z=j
goto u
}
goto t
v:Q= *_i32(a,uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[217]))
if int32(uint32(Q)>>(uint(k)%32))&1!=0{A=k
goto w
}
goto e
goto e
}
func Fn34355(m*base.Module,l0 int32){a:=m.M
var e,b,f,g,h,i,j,c,k,l,n,o,p,d int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0))
if 0<f{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[218]))
if g==2{goto c
}
h=Fn35370(m,28249812)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto c
}
Fn34999(m,12,22321)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=Fn35679(m,0,8428450,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+12)=25896464
Fn35664(m,c,9844351,b+12,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c!=0{goto e
}
d:o= *_i32(a,uint32(l0))
*(*int32)(unsafe.Add(a,_consts[219]))=o
Fn35371(m,28249812)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:d= *(*int32)(unsafe.Add(a,_consts[219]))
if d<=0{goto b
}
*_i32(a,uint32(l0))=d
goto b
a:return
e:Fn35641(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto d
goto d
}
func Fn34368(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,o,b,p,d,q,r,e,f,g,h,s,t,u,i,v int32
var w,j,x,k,l,y,z,n,A,B,C,D,E int32
_,_,_=y,B,D
c=0
o=m.G0
b=o-80
m.G0=b
*_i32(a,uint32(b)+76)=c
*_i32(a,uint32(b)+72)=c
p= *_i32(a,uint32(l0))
d=l0+4
q=int32(*_u8(a,uint32(d)+4))
switch q{case 0:g=9844351
goto b
case 1:goto e
case 2:goto f
default:}
base.Wasm_trap_unreachable()
for{}
c:s=Fn34460(m,p,h,l1,l2,l3,b+72,b+76)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+76)
if 0<u{goto d
}
i= *_i32(a,uint32(b)+72)
if i<=0{goto d
}
v=int32(*_u8(a,uint32(l4)+4))
if v&1!=0{goto g
}
h:j=0
x= *_i32(a,uint32(l4)+8)
k=int32(*_i16(a,uint32(l4)+4))
if k<j{goto i
}
l=k>>5
j:y=Fn35518(m,l4,j,l,s,0,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k:m.G0=b+80
return
b:h=g
goto c
e:g=l0+23
goto b
f:r= *_i32(a,uint32(d)+28)
e= *_i32(a,uint32(r)+4)
if e!=0{goto l
}
f=9844351
m:h=f
goto c
l:f=e
goto m
a:return
d:n=Fn35512(m,b+8,l3,-1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn35515(m,l4,n,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn35521(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto k
g:w=2
*_u16(a,uint32(l4)+4)=uint16(w)
goto h
i:l=x
goto j
}
func Fn34599(m*base.Module)int32{a:=m.M
var r,s,t,u,c,d,n,f,v,g,o,h,i,w,p,x int32
var q,b,e,y,j,z,k,A,B,l,C,D,E,F,G int32
_=B
r= *(*int32)(unsafe.Add(a,_consts[220]))
if r==2{goto c
}
s=Fn35370(m,28250124)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto c
}
u= *(*int32)(unsafe.Add(a,_consts[221]))
if u!=0{goto d
}
c=9327991
d=0
Fn37763(m)
a=m.M
n=Fn37989(m,c,61)
a=m.M
if c==n{goto g
}
f=n-c
v=int32(*_u8(a,uint32(f)+uint32(_consts[222])))
if v!=0{b=d
goto b
}
g= *(*int32)(unsafe.Add(a,_consts[148]))
if g==0{b=d
goto b
}
o= *_i32(a,uint32(g))
if o==0{b=d
goto b
}
h=o
i=g+4
h:w=Fn38000(m,c,h,f)
a=m.M
if w==0{goto i
}
j:q= *_i32(a,uint32(i))
if q!=0{h=q
i=i+4
goto h
}
b=d
b:e=b
k:if e!=0{goto l
}
e:j=8442951
m:z=Fn37997(m,j)
a=m.M
k=Fn34278(m,z+2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if k==0{goto d
}
B=Fn37985(m,k,j)
a=m.M
l= *(*int32)(unsafe.Add(a,_consts[221]))
if l==0{goto f
}
C=int32(*_u8(a,uint32(l)))
if C==0{goto f
}
Fn34280(m,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f: *(*int32)(unsafe.Add(a,_consts[221]))=k
Fn34999(m,24,22435)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d:Fn35371(m,28250124)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *(*int32)(unsafe.Add(a,_consts[221]))
return G
a:return 0
g:e=0
goto k
n:b=p+1
goto b
i:p=h+f
x=int32(*_u8(a,uint32(p)))
if x==61{goto n
}
goto j
l:y=int32(*_u8(a,uint32(e)))
if y!=0{j=e
goto m
}
goto e
goto e
}
func Fn34715(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j int64
var k,l,n,f,o,p,q,r,g,s,b,c,t,d,u,v int32
var w,e,x,h,i,y int32
*_i64(a,uint32(l0)+16)=0
j= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=j
k= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=k
l=int32(*_u16(a,uint32(l1)+12))
*_u16(a,uint32(l0)+12)=uint16(l)
n= *_i32(a,uint32(l2))
if 0<n{goto a
}
f=Fn34278(m,24)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if f==0{goto d
}
p=Fn35870(m,f,l2)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(l0)+16)=p
r= *_i32(a,uint32(l2))
if 0<r{goto a
}
g= *_i32(a,uint32(l1)+16)
s= *_i32(a,uint32(g)+4)
if s<=0{goto a
}
b=0
c=g
e:t= *_i32(a,uint32(l0)+16)
d=0
if b<d{e=d
goto c
}
u= *_i32(a,uint32(c)+4)
if u<=b{e=d
goto c
}
v= *_i32(a,uint32(c)+12)
w= *_i32(a,uint32(v+b<<2))
e=w
c:Fn35878(m,t,e,l2)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
h=b+1
i= *_i32(a,uint32(l1)+16)
y= *_i32(a,uint32(i)+4)
if h<y{b=h
c=i
goto e
}
a:return l0
b:return 0
d: *_i32(a,uint32(l0)+16)=0
*_i32(a,uint32(l2))=7
return l0
}
func Fn34801(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,c,b,i,j,k,l,n,o,p,q,r,s int32
var t,d int32
e=0
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(c)+12)=0
b=Fn34278(m,144)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{d=e
goto b
}
*_i32(a,uint32(b)+104)=32
j=2
*_u16(a,uint32(b)+8)=uint16(j)
*_i32(a,uint32(b)+100)=b+68
*_i32(a,uint32(b)+4)=26254004
*_i32(a,uint32(b))=26274720
*_i32(a,uint32(b)+108)=l0
*_i32(a,uint32(b))=25988120
k= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+112)=k
l=Fn35873(m,b+116,20621,0,c+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+140)=0
o= *_i32(a,uint32(b)+108)
Fn34759(m,o,l,c+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(c)+12)
if q<=0{goto d
}
r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=e
b:m.G0=c+16
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:d=b
goto b
}
func Fn34883(m*base.Module,l0 int32)int32{a:=m.M
var e,c,f,g,h,b,d,i int32
if uint32(l0)<=55295{e=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[223])))
b=l0&31+e<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
f=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[223])))
b=l0&31+f<<2
}else{if 1114111<uint32(l0){b=3796
}else{g=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[224])))
h=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[223])))
b=l0&31+h<<2
}
}
}
d=1
i=int32(*_u16(a,uint32(b<<(uint(d)%32))+uint32(_consts[223])))
return int32(uint32(i)>>12)&d
}
func Fn34918(m*base.Module,l0 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
if uint32(l0)<=55295{d=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[225])))
b=l0&31+d<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
e=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[225])))
b=l0&31+e<<2
}else{if 1114111<uint32(l0){b=4756
}else{f=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[226])))
g=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[225])))
b=l0&31+g<<2
}
}
}
h=int32(*_u16(a,uint32(b<<1)+uint32(_consts[225])))
return base.B2i32(h&31==2)
}
func Fn34919(m*base.Module,l0 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
if uint32(l0)<=55295{d=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[225])))
b=l0&31+d<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
e=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[225])))
b=l0&31+e<<2
}else{if 1114111<uint32(l0){b=4756
}else{f=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[226])))
g=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[225])))
b=l0&31+g<<2
}
}
}
h=int32(*_u16(a,uint32(b<<1)+uint32(_consts[225])))
return base.B2i32(h&31==9)
}
func Fn34923(m*base.Module,l0 int32)int32{a:=m.M
var e,c,f,g,h,b,d,i int32
if uint32(l0)<=55295{e=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[225])))
b=l0&31+e<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
f=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[225])))
b=l0&31+f<<2
}else{if 1114111<uint32(l0){b=4756
}else{g=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[226])))
h=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[225])))
b=l0&31+h<<2
}
}
}
d=1
i=int32(*_u16(a,uint32(b<<(uint(d)%32))+uint32(_consts[225])))
return int32(base.Ui32(int32(28672))>>(uint(i)%32))&d
}
func Fn34963(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,g,h,i,c,j,k,l,n,d,e,o,p,q,f int32
b=l2
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
c=i-16
m.G0=c
if l1==0{goto c
}
if 16646144<=uint32(b){goto d
}
if uint32(b)<=255{goto e
}
*_u16(a,uint32(c)+12)=uint16(b)
d=int32(uint32(b)>>10)&16320+16448
e=2
a:o=d|l3
*_u16(a,uint32(c)+10)=uint16(o)
p=Fn34958(m,l0,c+10,e)
a=m.M
q=m.ExcPending
if q!=0{goto f
}
f=p
g:m.G0=c+16
return f
b:base.Wasm_trap_unreachable()
for{}
c:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+60)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,l0,l3)
a=m.M
n=m.ExcPending
if n==0{f=l
goto g
}
f:return 0
d: *_i32(a,uint32(c)+12)=base.I32_rotr(b,int32(16))
d=32704
e=3
goto a
e:d=b<<6- -64
e=1
goto a
}
func Fn34964(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,b,l,c,n,o,p,q,d,e,f,g,r,s int32
var h int32
i=m.G0
j=m.G4
if i-j<65536{goto a
}
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+92)
c=l-l1
if c<=64511{goto b
}
d=int32(uint32(c)>>16)
if uint32(c)<=67043327{goto c
}
*_u16(a,uint32(b)+12)=uint16(d)
e=b+14
f=3
g=65535
d: *_u16(a,uint32(e))=uint16(c)
*_u16(a,uint32(b)+10)=uint16(g)
r=Fn34958(m,l0,b+10,f)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
h=r
f:m.G0=b+16
return h
a:base.Wasm_trap_unreachable()
for{}
b:n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+60)
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,l0,c)
a=m.M
q=m.ExcPending
if q==0{h=p
goto f
}
e:return 0
c:e=b+12
f=2
g=d| -1024
goto d
}
func Fn35050(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,g,h,b,c,i,j,d,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+8)
b=4
c:c= *_i32(a,uint32(b+h))
i=int32(*_u8(a,uint32(c)+200))
Fn35158(m,c,l1,l2,base.B2i32(i==219),l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=b+4
if d!=80{b=d
goto c
}
k= *_i32(a,uint32(l1))
l= *_i32(a,uint32(l1)+4)
m.T0[l].(func(*base.Module,int32,int32))(m,k,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l1))
p= *_i32(a,uint32(l1)+4)
m.T0[p].(func(*base.Module,int32,int32))(m,o,9)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l1))
s= *_i32(a,uint32(l1)+4)
m.T0[s].(func(*base.Module,int32,int32))(m,r,10)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l1))
v= *_i32(a,uint32(l1)+8)
m.T0[v].(func(*base.Module,int32,int32,int32))(m,u,32,127)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l1))
y= *_i32(a,uint32(l1)+8)
m.T0[y].(func(*base.Module,int32,int32,int32))(m,x,160,255)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=m.G0
m.G0=A+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn35298(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,n,b,o,p,c,f,i,q,r,s,d,t,u,j,v int32
var k,l,g,h int32
var w int64
e=0
n=m.G0
b=n-48
m.G0=b
o= *_i32(a,uint32(l4))
if e<o{h=e
goto b
}
if l1!=0{goto d
}
e: *_i32(a,uint32(l4))=1
h=e
b:m.G0=b+48
return h
f:c=b+16
*_i64(a,uint32(c)+12)=0
*_i32(a,uint32(c)+4)=l2
f=0
*_u8(a,uint32(c)+20)=uint8(f)
*_i32(a,uint32(c))=25895356
if f<l3{goto g
}
i=f
h: *_i32(a,uint32(c)+8)=i
*_i32(a,uint32(b)+40)=l1
q=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(b)+44)=q
w= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+8)=w
Fn35299(m,l0,b+8,c,l4)
a=m.M
r=m.ExcPending
if r!=0{goto i
}
s= *_i32(a,uint32(l4))
if 0<s{g=e
goto c
}
d= *_i32(a,uint32(c)+16)
t=int32(*_u8(a,uint32(c)+20))
if t!=0{goto j
}
if l4==0{goto a
}
if d<0{goto a
}
u= *_i32(a,uint32(l4))
if 0<u{goto a
}
if d<l3{goto k
}
if l3==d{goto l
}
k=15
m:l=k
n: *_i32(a,uint32(l4))=l
a:g=d
c:h=g
goto b
d:p=int32(*_u8(a,uint32(l1)))
if p!=0{goto f
}
goto e
g:i=l3
goto h
i:return 0
j: *_i32(a,uint32(l4))=15
g=d
goto c
k:j=0
*_u8(a,uint32(l2+d))=uint8(j)
v= *_i32(a,uint32(l4))
if v== -124{l=j
goto n
}
goto a
l:k= -124
goto m
}
func Fn35440(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,s,t,d,i,j,u,e,f,v,g,b,k,c,h int32
var l,w,x,y,n,z,A,o,B,p,C,D int32
_=C
q= *_i32(a,uint32(l0)+24)
r= *_i32(a,uint32(l0)+48)
if q|r!=0{goto a
}
s=int32(*_u8(a,uint32(l0)+20))
if s&1!=0{goto a
}
t= *_i32(a,uint32(l1)+8)
d=int32(*_i16(a,uint32(l1)+4))
if d<0{goto e
}
i=d>>5
f:switch i-1{case 0:goto g
case 1:goto h
default:}
i:l= *_i32(a,uint32(l0)+44)
if l!=0{goto j
}
k:Fn35435(m,l0,l1)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
n= *_i32(a,uint32(l0)+36)
if n==0{goto a
}
Fn34280(m,n)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i64(a,uint32(l0)+36)=0
return
a:return
d:C=Fn35407(m,l0,p)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto a
g:A= *_i32(a,uint32(l1)+16)
if d&2!=0{goto l
}
o=A
m:B=int32(*_u16(a,uint32(o)))
p=B
goto d
h:j=0
u= *_i32(a,uint32(l1)+8)
e=int32(*_i16(a,uint32(l1)+4))
if e<j{goto n
}
f=e>>5
o:if uint32(f)<=uint32(j){c=65535
goto c
}
v= *_i32(a,uint32(l1)+16)
if e&2!=0{goto p
}
g=v
q:b=int32(*_u16(a,uint32(g+0)))
if b&63488!=55296{c=b
goto c
}
if b&1024==0{goto r
}
c=b
c:h=c
s:if 65535<h{p=h
goto d
}
goto i
e:i=t
goto f
n:f=u
goto o
p:g=l1+6
goto q
r:if 1==f{c=b
goto c
}
k=int32(*_u16(a,uint32(g+2)))
if k&64512!=56320{c=b
goto c
}
h=b<<10+k-56613888
goto s
j:w=Fn35887(m,l,l1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if 0<=w{goto a
}
goto k
b:return
l:o=l1+6
goto m
}
func Fn35570(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,d,l,g,b,h,i,n,o,c,p,q,j,r,s int32
var k int32
e=0
if base.B2i32(l1<=l4)&base.B2i32(e<l1)==e{goto b
}
d= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(d)+8)
g=int32(*_i16(a,uint32(d)+4))
if g<0{goto c
}
b=g>>5
d:h=2147483637-b
if h<l1{goto a
}
if h<l2{goto a
}
i=0
n=Fn35509(m,d,l1+b,l2+b,1,i,i)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
if n==0{goto a
}
c= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(c)+12)
q=int32(*_u16(a,uint32(c)+4))
if q&2!=0{goto f
}
j=p
g: *_i32(a,uint32(l5))=j-b
r= *_i32(a,uint32(c)+16)
s=int32(*_u8(a,uint32(c)+4))
if s&2!=0{goto h
}
k=r
i:return b<<1+k
b:f=0
*_i32(a,uint32(l5))=f
return f
a: *_i32(a,uint32(l5))=l4
return l3
c:b=l
goto d
e:return 0
f:j=29
goto g
h:k=c+6
goto i
}
func Fn35572(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,b,p,z,q,A,f,g,B,h,r,C,s,D,t int32
var u,i,j,k,v,w,x,l,y,n,e,o int32
d=0
c= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l1))
if c==b{goto d
}
if c==0{o=d
goto b
}
if b==0{o=d
goto b
}
p=int32(*_u16(a,uint32(c)+4))
if p&1!=0{goto e
}
q=int32(*_u16(a,uint32(b)+4))
if q&1!=0{e=d
goto a
}
A= *_i32(a,uint32(c)+8)
f=base.I32_extend16_s(p)
if f<0{goto f
}
g=f>>5
g:B= *_i32(a,uint32(b)+8)
h=base.I32_extend16_s(q)
if h<0{goto h
}
r=h>>5
i:if g!=r{e=d
goto a
}
C= *_i32(a,uint32(c)+16)
if f&2!=0{goto j
}
s=C
k:D= *_i32(a,uint32(b)+16)
if h&2!=0{goto l
}
t=D
m:u=g<<1
i=0
if u==i{n=i
goto c
}
j=s
k=t
v=u
n:w=int32(*_u8(a,uint32(j)))
x=int32(*_u8(a,uint32(k)))
if w==x{goto o
}
n=w-x
c:e=base.B2i32(n==0)
a:o=e&1
b:return o
d:return 1
e:z=int32(*_u16(a,uint32(b)+4))
e=z
goto a
f:g=A
goto g
h:r=B
goto i
j:s=c+6
goto k
l:t=b+6
goto m
o:l=1
y=v-l
if y!=0{j=j+l
k=k+l
v=y
goto n
}
n=i
goto c
}
func Fn35604(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,f,g,h,b,d,i int32
if uint32(l1)<=55295{e=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[225])))
b=l1&31+e<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{c=640
}else{c=0
}
f=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[225])))
b=l1&31+f<<2
}else{if 1114111<uint32(l1){b=4756
}else{g=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[226])))
h=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[225])))
b=l1&31+h<<2
}
}
}
d=1
i=int32(*_u16(a,uint32(b<<(uint(d)%32))+uint32(_consts[225])))
return int32(base.Ui32(int32(-323586))>>(uint(i)%32))&d
}
func Fn35643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,i,j,b,k,d,l,n,c,o,p,e,q,f,r int32
_,_=p,r
g= *_i32(a,uint32(l0)+84)
h= *_i32(a,uint32(l0)+16)
if h!=0{goto c
}
i=0
*_u8(a,uint32(l0)+20)=uint8(i)
j=l0+20
*_i32(a,uint32(l0)+16)=j
b=j
k=i
d:d=k+l2
*_i32(a,uint32(l0)+84)=d
if d<63{f=b
goto a
}
l=d+1
n=l0+20
if n==b{goto e
}
e=Fn34279(m,b,l)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if e==0{goto f
}
*_i32(a,uint32(l0)+16)=e
f=e
a:r=Fn37985(m,f+g,l1)
a=m.M
return
c:b=h
k=g
goto d
e:c=Fn34278(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(l0)+16)=c
if c==0{goto g
}
p=Fn37985(m,c,n)
a=m.M
f=c
goto a
b:return
g: *_i32(a,uint32(l3))=7
return
f: *_i32(a,uint32(l3))=7
return
}
func Fn35723(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,h,i,j,c,k,d,e,l,n,o,p,q,r,s,f int32
var g int64
b=0
*_i32(a,uint32(l0)+44)=b
*_i32(a,uint32(l0)+16)=l1
*_i32(a,uint32(l0))=26273368
if l1==b{*_i32(a,uint32(l0)+40)=0
g=4294967295
*_i64(a,uint32(l0)+20)=g
*_i64(a,uint32(l0)+28)=g
}else{h= *_i32(a,uint32(l1)+16)
i=base.I32_div_s(h,int32(2))
*_i32(a,uint32(l0)+20)=i-1
j= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(j)+44)
if c==0{d=0
}else{k= *_i32(a,uint32(c)+4)
d=k
}
*_i32(a,uint32(l0)+40)=d
e=0
*_i32(a,uint32(l0)+32)=e
*_i64(a,uint32(l0)+24)= -4294967296
l= *_i32(a,uint32(l0)+20)
if l<e{}else{n= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(n)+8)
p= *_i32(a,uint32(o+0))
*_i32(a,uint32(l0)+32)=p
q= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(q)+8)
s= *_i32(a,uint32(r+4))
*_i32(a,uint32(l0)+28)=s-1
}
}
f=0
*_i32(a,uint32(l0)+12)=f
*_i32(a,uint32(l0)+36)=f
return l0
}
func Fn35927(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,b,l,n,e,o,f,p,q,d,r,g,h,i,s,t int32
var j,u,v,w,c int32
k=m.G0
b=k-16
m.G0=b
l=int32(*(*uint8)(unsafe.Add(a,_consts[227])))
if l&1!=0{goto d
}
e:e=Fn35922(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if e!=0{c=e
goto b
}
f=Fn35926(m,l0,l1,l2,l3,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if f!=0{goto f
}
g=l1
g:h= *_i32(a,uint32(l0)+4)
if h!=0{c=h
goto b
}
i=g
h:s=Fn35910(m,l0,i,0,b+8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!= -1{goto i
}
c:u= *_i32(a,uint32(l0)+4)
c=u
b:m.G0=b+16
return c
d:Fn36001(m,1,9724791,0)
a=m.M
n=m.ExcPending
if n==0{goto e
}
a:return 0
f:q= *_i32(a,uint32(b)+12)
d=Fn35965(m,l0,f,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if 0<=d{i=d
goto h
}
g=d
goto g
j:v=Fn35914(m,l0,j,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=v
goto b
i:j= *_i32(a,uint32(b)+8)
if j!=0{goto j
}
goto c
goto c
}
func Fn36098(m*base.Module,l0 int32){a:=m.M
var f,g,h,i,c,b,j,d,k,l,e,n,o,p,q int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
if l0!=0{goto c
}
Fn37790(m,9260885,9130324,71,8967702)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:base.Wasm_trap_unreachable()
for{}
d:q=m.G0
m.G0=q+32
return
e:Fn37790(m,9560313,9130324,72,8967702)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:i=int32(*_u16(a,uint32(l0)))
if i!=3{goto e
}
c= *_i32(a,uint32(l0)+8)
if c!=0{goto f
}
g: *_i32(a,uint32(l0)+12)= -1
h:Fn36099(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l0!=0{goto i
}
j:goto d
f:b=c
k:j= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(j)+20)
if d!=0{goto l
}
m:e= *_i32(a,uint32(b)+16)
if e!=0{b=e
goto k
}
goto g
l:k=m.T0[d].(func(*base.Module,int32)int32)(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k<0{goto h
}
goto m
a:return
i:Fn38023(m,l0)
a=m.M
goto j
}
func Fn36105(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,e,f,c,b,d,k,g,h,l,n,o,i,p,q int32
if l0!=0{goto d
}
Fn37790(m,9260885,9130324,218,8700958)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
e:Fn37790(m,9560313,9130324,219,8700958)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:j=int32(*_u16(a,uint32(l0)))
if j!=3{goto e
}
e= *_i32(a,uint32(l0)+8)
if e==0{goto a
}
c=l0+8
d=e
f=c
b=d
f:k= *_i32(a,uint32(b))
if k!=20{goto c
}
g= *_i32(a,uint32(b)+8)
if g!=l1{goto c
}
h= *_i32(a,uint32(g)+4)
if h!=0{goto g
}
h:o= *_i32(a,uint32(b)+16)
*_i32(a,uint32(f))=o
if b!=0{goto i
}
a:return
c:i= *_i32(a,uint32(b)+16)
if i!=0{c=b+16
d=i
f=c
b=d
goto f
}
goto a
g:l=m.T0[h].(func(*base.Module,int32)int32)(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l<0{goto a
}
goto h
b:return
i:Fn38023(m,b)
a=m.M
goto a
}
func Fn36501(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var l,b,e,c,f,g,a,h,n,o,i,p,q,j,k int32
l=m.G0
b=l-16
m.G0=b
if l2!=0{goto c
}
d:p=Fn36500(m,l0,1,b+8)
d=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto e
}
j= -1
f:k=j
g:m.G0=b+16
return k
c:e=l1
c=l2
h:f= *(*int32)(unsafe.Add(d,uint32(l0)+108))
g=8196-f
if uint32(g)<uint32(c){goto i
}
a=c
j:if a!=0{goto k
}
l:h=a+f
*(*int32)(unsafe.Add(d,uint32(l0)+108))=h
if h!=8196{goto b
}
n=Fn36500(m,l0,1,b+12)
d=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto b
}
k= -1
goto g
i:a=g
goto j
k:base.MemoryCopy(m,f+(l0+8344),e,a)
goto l
b:i=c-a
if i!=0{e=e+a
c=i
goto h
}
goto d
a:return 0
e:j=l2
goto f
}
func Fn36549(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,j,f,c,h,k,l,n,d,o,p,q,r,i,e int32
var s,t,u int32
if l0!=0{goto c
}
d:return
c:if l1!=0{goto e
}
f:e= *_i32(a,uint32(l0)+128)
if e!=0{goto g
}
Fn38023(m,l0)
a=m.M
goto d
e:g=l1
b=l0
h:Fn36530(m,b,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f= *_i32(a,uint32(b)+112)
if f!=0{goto i
}
j:Fn36467(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(b)))
if n==1{goto k
}
r=0
*_u8(a,uint32(b)+1)=uint8(r)
b:i=g-1
if i!=0{g=i
b=b+16800
goto h
}
goto f
a:return
i:if f!=0{goto l
}
m: *_i64(a,uint32(b)+112)=0
goto j
l:c=f
n:h= *_i32(a,uint32(c)+28)
k= *_i32(a,uint32(c)+24)
Fn38023(m,k)
a=m.M
Fn38023(m,c)
a=m.M
if h!=0{c=h
goto n
}
goto m
k:d= *_i32(a,uint32(b)+128)
if d==0{Fn38023(m,b)
a=m.M
goto b
}
o= *_i32(a,uint32(d)+508)
p= *_i32(a,uint32(d)+496)
m.T0[p].(func(*base.Module,int32,int32,int32))(m,d,b,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
g:s= *_i32(a,uint32(e)+508)
t= *_i32(a,uint32(e)+496)
m.T0[t].(func(*base.Module,int32,int32,int32))(m,e,l0,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
}
func Fn36598(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,h,b,i,j,k,f,l,d,e,n,g int32
_=i
c=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(l1))=c
i=28254668
*(*int32)(unsafe.Add(a,_consts[68]))=c
j=Fn37981(m,l0,b+12,10)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
f= *_i32(a,uint32(b)+12)
if l0==f{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[68]))
if l!=0{goto a
}
d=f
d:e=int32(*_u8(a,uint32(d)))
if uint32(e-9)<5{goto c
}
if e==32{goto c
}
if e!=0{goto a
}
*_i32(a,uint32(l1))=j
g=1
e:m.G0=b+16
return g
b:return 0
a: *_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l0
Fn36713(m,l2,9590165,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
g=c
goto e
c:d=d+1
goto d
}
func Fn36673(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,b,e,f,j,g,h,k,l,n,o,d int32
c=0
i=m.G0
b=i-32
m.G0=b
if l0==c{d=c
goto a
}
e= *_i32(a,uint32(l0))
f=0
if base.B2i32(l1<e)&base.B2i32(f<=l1)==f{goto b
}
g= *_i32(a,uint32(l0)+4)
h=0
if base.B2i32(l2<g)&base.B2i32(h<=l2)==h{goto c
}
l= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l+l1<<2))
o= *_i32(a,uint32(n+l2<<3)+4)
d=o
a:m.G0=b+32
return d
b: *_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+20)=e-1
Fn36630(m,l0+100,9095359,b+16)
a=m.M
j=m.ExcPending
if j==0{d=c
goto a
}
d:return 0
c: *_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+4)=g-1
Fn36630(m,l0+100,9095395,b)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
d=c
goto a
}
func Fn36767(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,h,i,j,k,l,n,c,o,p,q,r,d,e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+16)
if g==0{goto b
}
i= *_i32(a,uint32(l0)+24)
if i==0{goto c
}
j= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b))=j
Fn36745(m,l0+4,8850325,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d:l= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=l
c:n= *_i32(a,uint32(l0)+16)
c=n+1
*_i32(a,uint32(l0)+16)=c
if 9<=c{goto e
}
f:q= *_i32(a,uint32(l0)+12)
if q!=0{goto g
}
e=23
h:m.G0=b+16
return e
b:Fn36745(m,l0+4,8521806,0)
a=m.M
h=m.ExcPending
if h==0{goto d
}
a:return 0
e:Fn36745(m,l0+4,9028173,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=p
goto f
g:r= *_i32(a,uint32(l0))
if r!=0{goto i
}
d=0
j:e=d
goto h
i:d=23
goto j
}
func Fn37008(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var c,e,bD,bE,P,bF,f,Q,R,bG,bH,S,T,U,V,W int32
var X,Y,Z,aa,ab,ac,ad,u,v,p,q,ae,r,bI,af,d int32
var b,w,x,y,z,A,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,g,au,av,h,aw,ax,i,ay,az,j,aA,aB int32
var aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR int32
var aS,aT,aU,aV,aW,B,C,D,aX,aY,aZ,a0,a1,a2,a3,a4 int32
var E,F,G,a5,a6,a7,a8,a9,ba,bb,H,I,J,bc,bd,be int32
var bf,bg,bh,K,L,N,bi,bj,bk,bJ,bl,bK,bm,bL,bn,bM int32
var bo,bN,bp,bO,bq,bP,br,bQ,bs,bR,bt,bS,bu,bT,bv,bU int32
var bw,bV,bx,bW,by,bX,bY,O,bz,s,bZ,bA,bB,b0,o,n int32
var b1,t,b2,b3,b4,bC int32
var b5,b6,b7,b8,l,k int64
c=m.G0
e=c+ -64
m.G0=e
if l1!=0{*_i64(a,uint32(e)+8)=7719281312240119090
*_i64(a,uint32(e))=3684054920433006693
*_i64(a,uint32(e)+48)=0
bD= *_i32(a,uint32(l3))
*_i32(a,uint32(e)+16)=bD
b5= *_i64(a,uint32(l2))
*_i64(a,uint32(e)+56)=b5
b6= *_i64(a,uint32(l3+4))
*_i64(a,uint32(e)+20)=b6
b7= *_i64(a,uint32(l3+12))
*_i64(a,uint32(e)+28)=b7
b8= *_i64(a,uint32(l3+20))
*_i64(a,uint32(e)+36)=b8
bE= *_i32(a,uint32(l3+28))
*_i32(a,uint32(e)+44)=bE
P=base.I32_wrap_i64(l1)
if P!=0{base.MemoryFill(m,l0,int32(0),P)
}else{}
bF=m.G0
f=bF+ -64
Q= *_i32(a,uint32(c+-4))
R= *_i32(a,uint32(c+-8))
bG= *_i32(a,uint32(c+-12))
bH= *_i32(a,uint32(c+-16))
S= *_i32(a,uint32(c+-20))
T= *_i32(a,uint32(c+-24))
U= *_i32(a,uint32(c+-28))
V= *_i32(a,uint32(c+-32))
W= *_i32(a,uint32(c+-36))
X= *_i32(a,uint32(c+-40))
Y= *_i32(a,uint32(c+-44))
Z= *_i32(a,uint32(c+-48))
aa= *_i32(a,uint32(c+-52))
ab= *_i32(a,uint32(c+-56))
ac= *_i32(a,uint32(c+-60))
ad= *_i32(a,uint32(e))
u=l0
v=l0
l=l1
p=bG
q=bH
ae=0
for{if 63<uint64(l){d=u
b=v
w=ae
}else{k=0
*_i64(a,uint32(f)+56)=k
*_i64(a,uint32(f)+48)=k
*_i64(a,uint32(f)+40)=k
*_i64(a,uint32(f)+32)=k
*_i64(a,uint32(f)+24)=k
*_i64(a,uint32(f)+16)=k
*_i64(a,uint32(f)+8)=k
*_i64(a,uint32(f))=k
r=0
for{bI=int32(*_u8(a,uint32(u+r)))
*_u8(a,uint32(r+f))=uint8(bI)
af=r+1
if uint64(base.I64_extend_i32_u(af))<uint64(l){r=af
continue
}
break
break
}
d=f
b=f
w=v
}
x=Y
y=Z
z=X
A=W
ag=ad
ah=ac
ai=ab
aj=V
ak=T
al=Q
am=p
an=q
ao=S
ap=aa
aq=U
ar=R
as= -20
for{at=y+ag
g=16
au=base.I32_rotl(at^an,g)
av=au+aj
h=12
aw=base.I32_rotl(av^y,h)
ax=aw+at
i=8
ay=base.I32_rotl(ax^au,i)
az=ay+av
j=7
aA=base.I32_rotl(az^aw,j)
aB=A+ap
aC=base.I32_rotl(aB^al,g)
aD=aC+ao
aE=base.I32_rotl(aD^A,h)
aF=aE+aB
aG=aA+aF
aH=z+ai
aI=base.I32_rotl(aH^ar,g)
aJ=aI+ak
aK=base.I32_rotl(aJ^z,h)
aL=aK+aH
aM=base.I32_rotl(aL^aI,i)
aN=base.I32_rotl(aG^aM,g)
aO=x+ah
aP=base.I32_rotl(aO^am,g)
aQ=aP+aq
aR=base.I32_rotl(aQ^x,h)
aS=aR+aO
aT=base.I32_rotl(aS^aP,i)
aU=aT+aQ
aV=aN+aU
aW=base.I32_rotl(aV^aA,h)
B=aW+aG
C=base.I32_rotl(B^aN,i)
D=C+aV
aX=base.I32_rotl(D^aW,j)
aY=base.I32_rotl(aC^aF,i)
aZ=aY+aD
a0=base.I32_rotl(aZ^aE,j)
a1=a0+aL
a2=base.I32_rotl(a1^aT,g)
a3=a2+az
a4=base.I32_rotl(a3^a0,h)
E=a4+a1
F=base.I32_rotl(E^a2,i)
G=F+a3
a5=base.I32_rotl(G^a4,j)
a6=aJ+aM
a7=base.I32_rotl(a6^aK,j)
a8=a7+aS
a9=base.I32_rotl(a8^ay,g)
ba=a9+aZ
bb=base.I32_rotl(ba^a7,h)
H=bb+a8
I=base.I32_rotl(H^a9,i)
J=I+ba
bc=base.I32_rotl(J^bb,j)
bd=base.I32_rotl(aR^aU,j)
be=bd+ax
bf=base.I32_rotl(be^aY,g)
bg=bf+a6
bh=base.I32_rotl(bg^bd,h)
K=bh+be
L=base.I32_rotl(K^bf,i)
N=L+bg
bi=base.I32_rotl(N^bh,j)
bj=as+2
if bj!=0{x=bi
y=aX
z=bc
A=a5
ag=K
ah=H
ai=E
aj=G
ak=N
al=L
am=F
an=I
ao=J
ap=B
aq=D
ar=C
as=bj
continue
}
break
break
}
bk=4
bJ= *_i32(a,uint32(d+bk))
bl=8
bK= *_i32(a,uint32(d+bl))
bm=12
bL= *_i32(a,uint32(d+bm))
bn=16
bM= *_i32(a,uint32(d+bn))
bo=20
bN= *_i32(a,uint32(d+bo))
bp=24
bO= *_i32(a,uint32(d+bp))
bq=28
bP= *_i32(a,uint32(d+bq))
br=32
bQ= *_i32(a,uint32(d+br))
bs=36
bR= *_i32(a,uint32(d+bs))
bt=40
bS= *_i32(a,uint32(d+bt))
bu=44
bT= *_i32(a,uint32(d+bu))
bv=48
bU= *_i32(a,uint32(d+bv))
bw=52
bV= *_i32(a,uint32(d+bw))
bx=56
bW= *_i32(a,uint32(d+bx))
by=60
bX= *_i32(a,uint32(d+by))
bY= *_i32(a,uint32(d))
*_i32(a,uint32(b))=bY^(K+ad)
*_i32(a,uint32(b+by))=bX^(L+Q)
*_i32(a,uint32(b+bx))=bW^(C+R)
*_i32(a,uint32(b+bw))=bV^(F+p)
*_i32(a,uint32(b+bv))=bU^(I+q)
*_i32(a,uint32(b+bu))=bT^(J+S)
*_i32(a,uint32(b+bt))=bS^(N+T)
*_i32(a,uint32(b+bs))=bR^(D+U)
*_i32(a,uint32(b+br))=bQ^(G+V)
*_i32(a,uint32(b+bq))=bP^(a5+W)
*_i32(a,uint32(b+bp))=bO^(bc+X)
*_i32(a,uint32(b+bo))=bN^(bi+Y)
*_i32(a,uint32(b+bn))=bM^(aX+Z)
*_i32(a,uint32(b+bm))=bL^(B+aa)
*_i32(a,uint32(b+bl))=bK^(E+ab)
*_i32(a,uint32(b+bk))=bJ^(H+ac)
O=q+1
bz=p+base.B2i32(O==0)
if uint64(l)<=64{break
}
bB= -64
u=d-bB
v=b-bB
l=l+ -64
p=bz
q=O
ae=w
continue
break
}
if uint64(l)<=63{s=0
for{bZ=int32(*_u8(a,uint32(s+b)))
*_u8(a,uint32(s+w))=uint8(bZ)
bA=s+1
if uint32(bA)<uint32(base.I32_wrap_i64(l)){s=bA
continue
}
break
break
}
}else{}
*_i32(a,uint32(c+-12))=bz
*_i32(a,uint32(c+-16))=O
b0=m.G0
o=b0-16
*_i32(a,uint32(o)+12)=e
n=0
for{b1= *_i32(a,uint32(o)+12)
t=0
*_u8(a,uint32(b1+n))=uint8(t)
b2= *_i32(a,uint32(o)+12)
*_u8(a,uint32(b2+n+1))=uint8(t)
b3= *_i32(a,uint32(o)+12)
*_u8(a,uint32(b3+n+2))=uint8(t)
b4= *_i32(a,uint32(o)+12)
*_u8(a,uint32(b4+n+3))=uint8(t)
bC=n+4
if 64!=bC{n=bC
continue
}
break
break
}
}else{}
m.G0=e- -64
return 0
}
func Fn37012(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,e,bC,bD,bE,bF,f,P,Q,bG,bH,R,S,T,U,V int32
var W,X,Y,Z,aa,ab,ac,u,v,p,q,ad,r,bI,ae,d int32
var b,w,x,y,z,A,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,g,at,au,h,av,aw,i,ax,ay,j,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ int32
var aR,aS,aT,aU,aV,B,C,D,aW,aX,aY,aZ,a0,a1,a2,a3 int32
var E,F,G,a4,a5,a6,a7,a8,a9,ba,H,I,J,bb,bc,bd int32
var be,bf,bg,K,L,N,bh,bi,bj,bJ,bk,bK,bl,bL,bm,bM int32
var bn,bN,bo,bO,bp,bP,bq,bQ,br,bR,bs,bS,bt,bT,bu,bU int32
var bv,bV,bw,bW,bx,bX,bY,O,by,s,bZ,bz,bA,b0,o,n int32
var b1,t,b2,b3,b4,bB int32
var b5,b6,b7,b8,l,k int64
c=m.G0
e=c+ -64
m.G0=e
if l2!=0{*_i64(a,uint32(e)+8)=7719281312240119090
*_i64(a,uint32(e))=3684054920433006693
*_i32(a,uint32(e)+48)=l4
bC= *_i32(a,uint32(l5))
*_i32(a,uint32(e)+16)=bC
b5= *_i64(a,uint32(l3))
*_i64(a,uint32(e)+52)=b5
b6= *_i64(a,uint32(l5+4))
*_i64(a,uint32(e)+20)=b6
b7= *_i64(a,uint32(l5+12))
*_i64(a,uint32(e)+28)=b7
b8= *_i64(a,uint32(l5+20))
*_i64(a,uint32(e)+36)=b8
bD= *_i32(a,uint32(l5+28))
*_i32(a,uint32(e)+44)=bD
bE= *_i32(a,uint32(l3+8))
*_i32(a,uint32(e)+60)=bE
bF=m.G0
f=bF+ -64
P= *_i32(a,uint32(c+-4))
Q= *_i32(a,uint32(c+-8))
bG= *_i32(a,uint32(c+-12))
bH= *_i32(a,uint32(c+-16))
R= *_i32(a,uint32(c+-20))
S= *_i32(a,uint32(c+-24))
T= *_i32(a,uint32(c+-28))
U= *_i32(a,uint32(c+-32))
V= *_i32(a,uint32(c+-36))
W= *_i32(a,uint32(c+-40))
X= *_i32(a,uint32(c+-44))
Y= *_i32(a,uint32(c+-48))
Z= *_i32(a,uint32(c+-52))
aa= *_i32(a,uint32(c+-56))
ab= *_i32(a,uint32(c+-60))
ac= *_i32(a,uint32(e))
u=l1
v=l0
l=l2
p=bG
q=bH
ad=0
for{if 63<uint64(l){d=u
b=v
w=ad
}else{k=0
*_i64(a,uint32(f)+56)=k
*_i64(a,uint32(f)+48)=k
*_i64(a,uint32(f)+40)=k
*_i64(a,uint32(f)+32)=k
*_i64(a,uint32(f)+24)=k
*_i64(a,uint32(f)+16)=k
*_i64(a,uint32(f)+8)=k
*_i64(a,uint32(f))=k
r=0
for{bI=int32(*_u8(a,uint32(u+r)))
*_u8(a,uint32(r+f))=uint8(bI)
ae=r+1
if uint64(base.I64_extend_i32_u(ae))<uint64(l){r=ae
continue
}
break
break
}
d=f
b=f
w=v
}
x=X
y=Y
z=W
A=V
af=ac
ag=ab
ah=aa
ai=U
aj=S
ak=P
al=p
am=q
an=R
ao=Z
ap=T
aq=Q
ar= -20
for{as=y+af
g=16
at=base.I32_rotl(as^am,g)
au=at+ai
h=12
av=base.I32_rotl(au^y,h)
aw=av+as
i=8
ax=base.I32_rotl(aw^at,i)
ay=ax+au
j=7
az=base.I32_rotl(ay^av,j)
aA=A+ao
aB=base.I32_rotl(aA^ak,g)
aC=aB+an
aD=base.I32_rotl(aC^A,h)
aE=aD+aA
aF=az+aE
aG=z+ah
aH=base.I32_rotl(aG^aq,g)
aI=aH+aj
aJ=base.I32_rotl(aI^z,h)
aK=aJ+aG
aL=base.I32_rotl(aK^aH,i)
aM=base.I32_rotl(aF^aL,g)
aN=x+ag
aO=base.I32_rotl(aN^al,g)
aP=aO+ap
aQ=base.I32_rotl(aP^x,h)
aR=aQ+aN
aS=base.I32_rotl(aR^aO,i)
aT=aS+aP
aU=aM+aT
aV=base.I32_rotl(aU^az,h)
B=aV+aF
C=base.I32_rotl(B^aM,i)
D=C+aU
aW=base.I32_rotl(D^aV,j)
aX=base.I32_rotl(aB^aE,i)
aY=aX+aC
aZ=base.I32_rotl(aY^aD,j)
a0=aZ+aK
a1=base.I32_rotl(a0^aS,g)
a2=a1+ay
a3=base.I32_rotl(a2^aZ,h)
E=a3+a0
F=base.I32_rotl(E^a1,i)
G=F+a2
a4=base.I32_rotl(G^a3,j)
a5=aI+aL
a6=base.I32_rotl(a5^aJ,j)
a7=a6+aR
a8=base.I32_rotl(a7^ax,g)
a9=a8+aY
ba=base.I32_rotl(a9^a6,h)
H=ba+a7
I=base.I32_rotl(H^a8,i)
J=I+a9
bb=base.I32_rotl(J^ba,j)
bc=base.I32_rotl(aQ^aT,j)
bd=bc+aw
be=base.I32_rotl(bd^aX,g)
bf=be+a5
bg=base.I32_rotl(bf^bc,h)
K=bg+bd
L=base.I32_rotl(K^be,i)
N=L+bf
bh=base.I32_rotl(N^bg,j)
bi=ar+2
if bi!=0{x=bh
y=aW
z=bb
A=a4
af=K
ag=H
ah=E
ai=G
aj=N
ak=L
al=F
am=I
an=J
ao=B
ap=D
aq=C
ar=bi
continue
}
break
break
}
bj=4
bJ= *_i32(a,uint32(d+bj))
bk=8
bK= *_i32(a,uint32(d+bk))
bl=12
bL= *_i32(a,uint32(d+bl))
bm=16
bM= *_i32(a,uint32(d+bm))
bn=20
bN= *_i32(a,uint32(d+bn))
bo=24
bO= *_i32(a,uint32(d+bo))
bp=28
bP= *_i32(a,uint32(d+bp))
bq=32
bQ= *_i32(a,uint32(d+bq))
br=36
bR= *_i32(a,uint32(d+br))
bs=40
bS= *_i32(a,uint32(d+bs))
bt=44
bT= *_i32(a,uint32(d+bt))
bu=48
bU= *_i32(a,uint32(d+bu))
bv=52
bV= *_i32(a,uint32(d+bv))
bw=56
bW= *_i32(a,uint32(d+bw))
bx=60
bX= *_i32(a,uint32(d+bx))
bY= *_i32(a,uint32(d))
*_i32(a,uint32(b))=bY^(K+ac)
*_i32(a,uint32(b+bx))=bX^(L+P)
*_i32(a,uint32(b+bw))=bW^(C+Q)
*_i32(a,uint32(b+bv))=bV^(F+p)
*_i32(a,uint32(b+bu))=bU^(I+q)
*_i32(a,uint32(b+bt))=bT^(J+R)
*_i32(a,uint32(b+bs))=bS^(N+S)
*_i32(a,uint32(b+br))=bR^(D+T)
*_i32(a,uint32(b+bq))=bQ^(G+U)
*_i32(a,uint32(b+bp))=bP^(a4+V)
*_i32(a,uint32(b+bo))=bO^(bb+W)
*_i32(a,uint32(b+bn))=bN^(bh+X)
*_i32(a,uint32(b+bm))=bM^(aW+Y)
*_i32(a,uint32(b+bl))=bL^(B+Z)
*_i32(a,uint32(b+bk))=bK^(E+aa)
*_i32(a,uint32(b+bj))=bJ^(H+ab)
O=q+1
by=p+base.B2i32(O==0)
if uint64(l)<=64{break
}
bA= -64
u=d-bA
v=b-bA
l=l+ -64
p=by
q=O
ad=w
continue
break
}
if uint64(l)<=63{s=0
for{bZ=int32(*_u8(a,uint32(s+b)))
*_u8(a,uint32(s+w))=uint8(bZ)
bz=s+1
if uint32(bz)<uint32(base.I32_wrap_i64(l)){s=bz
continue
}
break
break
}
}else{}
*_i32(a,uint32(c+-12))=by
*_i32(a,uint32(c+-16))=O
b0=m.G0
o=b0-16
*_i32(a,uint32(o)+12)=e
n=0
for{b1= *_i32(a,uint32(o)+12)
t=0
*_u8(a,uint32(b1+n))=uint8(t)
b2= *_i32(a,uint32(o)+12)
*_u8(a,uint32(b2+n+1))=uint8(t)
b3= *_i32(a,uint32(o)+12)
*_u8(a,uint32(b3+n+2))=uint8(t)
b4= *_i32(a,uint32(o)+12)
*_u8(a,uint32(b4+n+3))=uint8(t)
bB=n+4
if 64!=bB{n=bB
continue
}
break
break
}
}else{}
m.G0=e- -64
return 0
}
func Fn37018(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var j,r,J,s,t,d,K,k,e,u,f,v,w,x,b,l int32
var y,g,c,L,h,N,O,z,A,P,Q,R,B,C,S,T int32
var U,D,E,V,W,X,n,o,i,p,F,Y,Z,aa,q,G int32
var ab,H,I int32
j=base.I32_wrap_i64(l2)
r=l0+228
J=int32(*_u8(a,uint32(r)))
if J!=0{goto b
}
t=0
c:if j!=0{goto d
}
e:return t
b:Fn36922(m,l0)
a=m.M
s=0
*_i32(a,uint32(l0+224))=s
*_u8(a,uint32(r))=uint8(s)
t= -1
goto c
d:d=l0+224
K= *_i32(a,uint32(d))
k=K
e=0
f:if k==168{goto g
}
f=k
h:v=l1+e
w=168-f
x=j-e
if uint32(w)<uint32(x){goto i
}
b=x
j:l=0
if b==l{goto a
}
y=b&3
if 4<=uint32(b){goto k
}
o=l
l:i=l0+(f+o)
p=v+o
F=y
m:Y=int32(*_u8(a,uint32(i)))
Z=int32(*_u8(a,uint32(p)))
aa=Y^Z
*_u8(a,uint32(i))=uint8(aa)
q=1
G=F-q
if G!=0{i=i+q
p=p+q
F=G
goto m
}
a:ab= *_i32(a,uint32(d))
H=ab+b
*_i32(a,uint32(d))=H
I=b+e
if uint32(I)<uint32(j){k=H
e=I
goto f
}
goto e
g:Fn36922(m,l0)
a=m.M
u=0
*_i32(a,uint32(d))=u
f=u
goto h
i:b=w
goto j
k:g=l
n:c=g+(l0+f)
L=int32(*_u8(a,uint32(c)))
h=v+g
N=int32(*_u8(a,uint32(h)))
O=L^N
*_u8(a,uint32(c))=uint8(O)
z=1
A=c+z
P=int32(*_u8(a,uint32(A)))
Q=int32(*_u8(a,uint32(h+z)))
R=P^Q
*_u8(a,uint32(A))=uint8(R)
B=2
C=c+B
S=int32(*_u8(a,uint32(C)))
T=int32(*_u8(a,uint32(h+B)))
U=S^T
*_u8(a,uint32(C))=uint8(U)
D=3
E=c+D
V=int32(*_u8(a,uint32(E)))
W=int32(*_u8(a,uint32(h+D)))
X=V^W
*_u8(a,uint32(E))=uint8(X)
n=g+4
if b&-4!=n{g=n
goto n
}
if y==0{goto a
}
o=n
goto l
}
func Fn37023(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var j,r,J,s,t,d,K,k,e,u,f,v,w,x,b,l int32
var y,g,c,L,h,N,O,z,A,P,Q,R,B,C,S,T int32
var U,D,E,V,W,X,n,o,i,p,F,Y,Z,aa,q,G int32
var ab,H,I int32
j=base.I32_wrap_i64(l2)
r=l0+228
J=int32(*_u8(a,uint32(r)))
if J!=0{goto b
}
t=0
c:if j!=0{goto d
}
e:return t
b:Fn36922(m,l0)
a=m.M
s=0
*_i32(a,uint32(l0+224))=s
*_u8(a,uint32(r))=uint8(s)
t= -1
goto c
d:d=l0+224
K= *_i32(a,uint32(d))
k=K
e=0
f:if k==136{goto g
}
f=k
h:v=l1+e
w=136-f
x=j-e
if uint32(w)<uint32(x){goto i
}
b=x
j:l=0
if b==l{goto a
}
y=b&3
if 4<=uint32(b){goto k
}
o=l
l:i=l0+(f+o)
p=v+o
F=y
m:Y=int32(*_u8(a,uint32(i)))
Z=int32(*_u8(a,uint32(p)))
aa=Y^Z
*_u8(a,uint32(i))=uint8(aa)
q=1
G=F-q
if G!=0{i=i+q
p=p+q
F=G
goto m
}
a:ab= *_i32(a,uint32(d))
H=ab+b
*_i32(a,uint32(d))=H
I=b+e
if uint32(I)<uint32(j){k=H
e=I
goto f
}
goto e
g:Fn36922(m,l0)
a=m.M
u=0
*_i32(a,uint32(d))=u
f=u
goto h
i:b=w
goto j
k:g=l
n:c=g+(l0+f)
L=int32(*_u8(a,uint32(c)))
h=v+g
N=int32(*_u8(a,uint32(h)))
O=L^N
*_u8(a,uint32(c))=uint8(O)
z=1
A=c+z
P=int32(*_u8(a,uint32(A)))
Q=int32(*_u8(a,uint32(h+z)))
R=P^Q
*_u8(a,uint32(A))=uint8(R)
B=2
C=c+B
S=int32(*_u8(a,uint32(C)))
T=int32(*_u8(a,uint32(h+B)))
U=S^T
*_u8(a,uint32(C))=uint8(U)
D=3
E=c+D
V=int32(*_u8(a,uint32(E)))
W=int32(*_u8(a,uint32(h+D)))
X=V^W
*_u8(a,uint32(E))=uint8(X)
n=g+4
if b&-4!=n{g=n
goto n
}
if y==0{goto a
}
o=n
goto l
}
func Fn37084(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
c= *(*int32)(unsafe.Add(a,_consts[6]))
b=m.T0[c].(func(*base.Module,int32)int32)(m,52)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
c:return b
a:return 0
b: *_i32(a,uint32(b)+48)=l0
*_i32(a,uint32(b))=0
*_i32(a,uint32(b)+4)=l1
e=Fn15578(m,9582957)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+8)=e
g=Fn15578(m,9360477)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+12)=g
i=Fn15578(m,9510092)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+28)=i
k=Fn15578(m,9510910)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+32)=k
n=Fn15578(m,9582496)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+36)=n
p=Fn15578(m,26753144)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+40)=p
r=Fn15578(m,9436744)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+44)=r
t=Fn15578(m,9510599)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+16)=t
v=Fn15578(m,8397116)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+20)=v
x=Fn15578(m,9242706)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+24)=x
goto c
}
func Fn37195(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,j,b,k,d,l,e,n,f,o,p,q int32
var c int64
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j= *(*int32)(unsafe.Add(a,_consts[6]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,28)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if b==0{goto e
}
c=0
*_i64(a,uint32(b)+8)=c
e=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+8)=l1
if l0==e{goto a
}
if l1==0{goto b
}
n= *_i32(a,uint32(l1)+4)
if n!=9{goto b
}
f= *_i32(a,uint32(l1)+8)
if f==0{goto b
}
o=int32(*_u8(a,uint32(f)))
if o==32{goto a
}
b:p= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b))=p
*_i32(a,uint32(l0)+64)=b
a:q=m.G0
m.G0=q+32
return b
d:base.Wasm_trap_unreachable()
for{}
c:return 0
e:d=0
Fn37099(m,l0,d,l1,9768116,d)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
goto a
goto a
}
func Fn37363(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var c,e,f,b,d,h,i,j,k,l,g int32
if 4294967295<uint64(l1){goto a
}
if l2==0{goto b
}
f=Fn38022(m,24)
a=m.M
if f==0{goto a
}
b=f
d=l2
c: *_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=d
h=1
*_u8(a,uint32(b))=uint8(h)
*_u8(a,uint32(b)+1)=uint8(base.B2i32(l2==0))
i=Fn37434(m,l0,d,l1,l3)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
if i<0{goto e
}
g=b
f:return g
a:if l3!=0{goto g
}
h:return 0
b:c=Fn38022(m,base.I32_wrap_i64(l1))
a=m.M
if c==0{goto a
}
e=Fn38022(m,24)
a=m.M
if e!=0{b=e
d=c
goto c
}
Fn38023(m,c)
a=m.M
goto a
d:return 0
e:k=int32(*_u8(a,uint32(b)+1))
if k==1{goto i
}
j:Fn38023(m,b)
a=m.M
g=0
goto f
i:l= *_i32(a,uint32(b)+4)
Fn38023(m,l)
a=m.M
goto j
g: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=14
goto h
}
func Fn37375(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,d,e,E,f,p,F,q,g,r,G,H,h,s,I,i int64
var t,J,j,u,K,L,v int64
var k,c,N,w,b,l,x,O,P,y,Q,R,S,z,T,U int32
var A,V,W,B,X,Y,C,Z,aa,ab,D,ac,n,ad,ae,af int32
var ag,ah,ai,aj,ak int32
o=24
k=Fn38022(m,base.I32_wrap_i64(o))
a=m.M
if k==0{w=0
goto b
}
c=Fn38022(m,24)
a=m.M
if c!=0{goto n
}
Fn38023(m,k)
a=m.M
b=0
o:if b==0{goto p
}
x=4
O=int32(*_u8(a,uint32(b)))
if O!=1{goto c
}
d= *_i64(a,uint32(b)+16)
e=d+base.I64_extend_i32_u(x)
if uint64(e)<uint64(d){goto c
}
E= *_i64(a,uint32(b)+8)
if uint64(e)<=uint64(E){goto q
}
c:P=0
*_u8(a,uint32(b))=uint8(P)
d:Q= *_i32(a,uint32(l1)+24)
R=int32(*_u8(a,uint32(b)))
if R!=1{goto e
}
f= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(f){goto e
}
p=f+4
F= *_i64(a,uint32(b)+8)
if uint64(p)<=uint64(F){goto r
}
e:S=0
*_u8(a,uint32(b))=uint8(S)
f:q= *_i64(a,uint32(l1)+32)
if l2!=0{goto s
}
X=int32(*_u8(a,uint32(b)))
if X!=1{goto g
}
i= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(i){goto g
}
t=i+4
J= *_i64(a,uint32(b)+8)
if uint64(t)<=uint64(J){goto t
}
g:Y=0
*_u8(a,uint32(b))=uint8(Y)
h:Z= *_i32(a,uint32(l1)+40)
aa=int32(*_u8(a,uint32(b)))
if aa!=1{goto i
}
j= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(j){goto i
}
u=j+4
K= *_i64(a,uint32(b)+8)
if uint64(u)<=uint64(K){goto u
}
i:ab=0
*_u8(a,uint32(b))=uint8(ab)
a:ac=int32(*_u8(a,uint32(b)))
if ac==0{goto v
}
af= *_i32(a,uint32(b)+4)
ag=int32(*_u8(a,uint32(b)))
if ag==1{goto w
}
v=0
x:ah=Fn37437(m,l0,af,v)
a=m.M
ai=m.ExcPending
if ai!=0{goto y
}
if b!=0{goto z
}
A:return ah
b:b=w
goto o
n: *_i64(a,uint32(c)+16)=0
*_i64(a,uint32(c)+8)=o
*_i32(a,uint32(c)+4)=k
N=1
*_u8(a,uint32(c))=uint8(N)
*_u8(a,uint32(c)+1)=uint8(int32(1))
w=c
goto b
p:l=l0+8
if l!=0{goto B
}
C:return-1
B: *_i32(a,uint32(l)+4)=0
*_i32(a,uint32(l))=14
goto C
q:y= *_i32(a,uint32(b)+4)
if y==0{goto d
}
*_i64(a,uint32(b)+16)=e
base.MemoryCopy(m,y+base.I32_wrap_i64(d),int32(9844191),x)
goto d
r:z= *_i32(a,uint32(b)+4)
if z==0{goto f
}
*_i64(a,uint32(b)+16)=p
*_i32(a,uint32(z+base.I32_wrap_i64(f)))=Q
goto f
s:T=int32(*_u8(a,uint32(b)))
if T!=1{goto j
}
g= *_i64(a,uint32(b)+16)
if 18446744073709551607<uint64(g){goto j
}
r=g+8
G= *_i64(a,uint32(b)+8)
if uint64(r)<=uint64(G){goto D
}
j:U=0
*_u8(a,uint32(b))=uint8(U)
k:H= *_i64(a,uint32(l1)+40)
V=int32(*_u8(a,uint32(b)))
if V!=1{goto l
}
h= *_i64(a,uint32(b)+16)
if 18446744073709551607<uint64(h){goto l
}
s=h+8
I= *_i64(a,uint32(b)+8)
if uint64(s)<=uint64(I){goto E
}
l:W=0
*_u8(a,uint32(b))=uint8(W)
m:goto a
D:A= *_i32(a,uint32(b)+4)
if A==0{goto k
}
*_i64(a,uint32(b)+16)=r
*_i64(a,uint32(A+base.I32_wrap_i64(g)))=q
goto k
E:B= *_i32(a,uint32(b)+4)
if B==0{goto m
}
*_i64(a,uint32(b)+16)=s
*_i64(a,uint32(B+base.I32_wrap_i64(h)))=H
goto m
t:C= *_i32(a,uint32(b)+4)
if C==0{goto h
}
*_i64(a,uint32(b)+16)=t
*_i32(a,uint32(C+base.I32_wrap_i64(i)))=base.I32_wrap_i64(q)
goto h
u:D= *_i32(a,uint32(b)+4)
if D==0{goto a
}
*_i64(a,uint32(b)+16)=u
*_i32(a,uint32(D+base.I32_wrap_i64(j)))=Z
goto a
v:n=l0+8
if n!=0{goto F
}
G:if b!=0{goto H
}
I:return-1
F: *_i32(a,uint32(n)+4)=0
*_i32(a,uint32(n))=20
goto G
H:ad=int32(*_u8(a,uint32(b)+1))
if ad==1{goto J
}
K:Fn38023(m,b)
a=m.M
goto I
J:ae= *_i32(a,uint32(b)+4)
Fn38023(m,ae)
a=m.M
goto K
w:L= *_i64(a,uint32(b)+16)
v=L
goto x
y:return 0
z:aj=int32(*_u8(a,uint32(b)+1))
if aj==1{goto L
}
M:Fn38023(m,b)
a=m.M
goto A
L:ak= *_i32(a,uint32(b)+4)
Fn38023(m,ak)
a=m.M
goto M
}
func Fn37417(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var j int64
var k,c,l,d,e,g,h,n,o,b,p,q,i,r,s,f int32
var t,u int32
j= *_i64(a,uint32(l0)+48)
if uint64(l1)<uint64(j){goto b
}
c:c=l0+8
if c!=0{goto d
}
e:return-1
a:l=int32(*_u8(a,uint32(l0)+24))
if l&2!=0{goto f
}
e=0
g=l0+8
h=Fn37387(m,l0,l1,e,g)
a=m.M
if h==e{goto g
}
n= *_i32(a,uint32(h)+48)
o=Fn37517(m,n,0,e,g)
a=m.M
b=o
h:if b==0{goto i
}
if l2!=0{goto j
}
i=0
k:r=Fn37997(m,b)
a=m.M
s=int32(*_u8(a,uint32(r+b-1)))
if i!=base.B2i32(s==47){goto l
}
t=Fn37450(m,l0,l1,l2,0)
a=m.M
u=m.ExcPending
if u!=0{goto m
}
return t
b:if l2==0{goto a
}
k=Fn37997(m,l2)
a=m.M
if uint32(k)<65536{goto a
}
goto c
d: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c))=18
goto e
f:d=l0+8
if d!=0{goto n
}
o:return-1
n: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=25
goto o
g:b=0
goto h
i:return-1
j:p=Fn37997(m,l2)
a=m.M
q=int32(*_u8(a,uint32(p+l2-1)))
i=base.B2i32(q==47)
goto k
l:f=l0+8
if f!=0{goto p
}
q:return-1
p: *_i32(a,uint32(f)+4)=0
*_i32(a,uint32(f))=18
goto q
m:return 0
}
func Fn37486(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,d,h,c,l,i,n,b,f,e int32
var o,j,p,g int64
_=p
k=m.G0
d=k-16
m.G0=d
if l0==0{goto c
}
o= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(d)+8)=o
h=8
c=l0+h
j=m.T0[l2].(func(*base.Module,int32,int32,int32,int64,int32)int64)(m,l1,l3,d+h,8,14)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if j<0{goto d
}
b=Fn38022(m,64)
a=m.M
if b==0{goto e
}
f=0
*_i32(a,uint32(b)+8)=f
g=0
*_i64(a,uint32(b))=g
*_i64(a,uint32(b)+32)=g
*_u8(a,uint32(b)+40)=uint8(f)
*_i64(a,uint32(b)+44)=4294967296
Fn1855(m,b+12)
a=m.M
*_i64(a,uint32(b)+56)=g
*_u16(a,uint32(b)+52)=uint16(f)
f:if b==0{goto g
}
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
*_i64(a,uint32(b)+24)=j&9223372036854726911
e=b
a:m.G0=d+16
return e
c:e=0
goto a
b:return 0
d:i=0
if c!=0{goto h
}
i:p=m.T0[l2].(func(*base.Module,int32,int32,int32,int64,int32)int64)(m,l1,l3,c,12,4)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
e=i
goto a
h: *_i32(a,uint32(c)+4)=i
*_i32(a,uint32(c))=18
goto i
e:Fn37398(m,c,14,0)
a=m.M
goto f
g:e=0
goto a
}
func Fn37493(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,b,c,j,f,d,g,h,k,l,i int32
if l2!=1{goto a
}
if l1==0{goto a
}
if l4!=0{goto c
}
a:e=l0+8
if e!=0{goto d
}
e:return 0
c:b=l0+8
if l3&1!=0{goto f
}
c=Fn38022(m,28)
a=m.M
if c==0{goto g
}
j=Fn37997(m,l4)
a=m.M
f=j+1
d=Fn38022(m,f)
a=m.M
if d==0{goto b
}
if f==0{goto b
}
base.MemoryCopy(m,d,l4,f)
b: *_i32(a,uint32(c))=d
if d==0{goto h
}
g=c+16
*_i32(a,uint32(g)+8)=0
*_i64(a,uint32(g))=0
h=Fn37486(m,l0,l1,23644,c)
a=m.M
k=m.ExcPending
if k!=0{goto i
}
if h!=0{goto j
}
l= *_i32(a,uint32(c))
Fn38023(m,l)
a=m.M
Fn38023(m,c)
a=m.M
i=0
k:return i
d: *_i32(a,uint32(e)+4)=0
*_i32(a,uint32(e))=18
goto e
f:if b!=0{goto l
}
m:return 0
l: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=24
goto m
g:if b!=0{goto n
}
o:return 0
n: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=14
goto o
h:if b!=0{goto p
}
q:Fn38023(m,c)
a=m.M
return 0
p: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=14
goto q
i:return 0
j:i=h
goto k
}
func Fn37778(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,c,d,e,f,g,l,n,o,h,i,j int32
k=m.G0
b=k-16
m.G0=b
c=Fn14097(m,l0,b+8,28254708,28254712,1)
a=m.M
if c== -1{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[228]))
e=Fn14097(m,l1,b+12,28254700,28254704,1)
a=m.M
if e== -1{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[229]))
g=0
l=Fn37997(m,d)
a=m.M
n=Fn37997(m,f)
a=m.M
o=m.Wasi_snapshot_preview1.Path_rename(m,c,d,l,e,f,n)
a=m.M
h=o&65535
if h==g{i=g
goto b
}
*(*int32)(unsafe.Add(a,_consts[68]))=h
i= -1
b:j=i
c:m.G0=b+16
return j
a: *(*int32)(unsafe.Add(a,_consts[68]))=44
j= -1
goto c
}
func Fn37898(m*base.Module,l0 float32)float32{var i,d,U,y,z,V,a,F,W,v,X,Y,Z,o,aa,ab float32
var G,ac,ad,ae,H,j,e,af,A,B,ag,b,I,ah,w,ai float32
var aj,ak,p,al,am,J,an,ao,ap,K,g,f,aq,C,D,ar float32
var c,L,as,x,at,au,av,q,aw,ax,M,ay,az,aA,N,h float32
var r,aB float32
var E,O,s,aC,P,k,aD,Q,t,aE,R,l,aF,S,u,aG int32
var T,n,aH int32
i=base.F32_abs(l0)
E=base.I32_reinterpret_f32(i)
if 1057791829<=uint32(E){goto n
}
if 1048757625<=uint32(E){goto o
}
if uint32(E)<8388608{r=i
goto d
}
f=base.F32_mul(i,float32(-2))
S=base.I32_reinterpret_f32(f)
u=S&2147483647
if 1100331076<=uint32(u){goto p
}
if uint32(u)<1051816473{goto q
}
if 1065686417<uint32(u){goto e
}
if 0<=S{goto r
}
T= -1
C=float32(-9.058001e-06)
D=base.F32_add(f,float32(0.6931381))
f:ar=base.F32_sub(D,C)
c=ar
n=T
L=base.F32_sub(base.F32_sub(D,ar),C)
s:as=base.F32_mul(c,float32(0.5))
x=base.F32_mul(c,as)
at=base.F32_add(base.F32_mul(x,base.F32_add(base.F32_mul(x,float32(0.001580717)),float32(-0.033333212))),float32(1))
au=base.F32_sub(float32(3),base.F32_mul(at,as))
av=base.F32_mul(x,base.F32_div(base.F32_sub(at,au),base.F32_sub(float32(6),base.F32_mul(c,au))))
if n==0{goto t
}
q=base.F32_sub(base.F32_sub(base.F32_mul(c,base.F32_sub(av,L)),L),x)
switch n+1{case 0:goto u
default:case 2:goto v
}
aH=n<<23
ax=base.F32_reinterpret_i32(aH+1065353216)
if 57<=uint32(n){goto w
}
az=base.F32_reinterpret_i32(1065353216-aH)
if uint32(n)<=22{goto x
}
aA=base.F32_add(base.F32_sub(c,base.F32_add(q,az)),float32(1))
y:N=base.F32_mul(aA,ax)
g:h=N
a:r=base.F32_div(base.F32_neg(h),base.F32_add(h,float32(2)))
d:if base.I32_reinterpret_f32(l0)<0{goto z
}
aB=r
A:return aB
n:if 1092616193<=uint32(E){goto B
}
d=base.F32_add(i,i)
O=base.I32_reinterpret_f32(d)
s=O&2147483647
if 1100331076<=uint32(s){goto C
}
if uint32(s)<1051816473{goto D
}
if 1065686417<uint32(s){goto h
}
if 0<=O{goto E
}
P= -1
y=float32(-9.058001e-06)
z=base.F32_add(d,float32(0.6931381))
i:V=base.F32_sub(z,y)
a=V
k=P
F=base.F32_sub(base.F32_sub(z,V),y)
F:W=base.F32_mul(a,float32(0.5))
v=base.F32_mul(a,W)
X=base.F32_add(base.F32_mul(v,base.F32_add(base.F32_mul(v,float32(0.001580717)),float32(-0.033333212))),float32(1))
Y=base.F32_sub(float32(3),base.F32_mul(X,W))
Z=base.F32_mul(v,base.F32_div(base.F32_sub(X,Y),base.F32_sub(float32(6),base.F32_mul(a,Y))))
if k==0{goto G
}
o=base.F32_sub(base.F32_sub(base.F32_mul(a,base.F32_sub(Z,F)),F),v)
switch k+1{case 0:goto H
default:case 2:goto I
}
aD=k<<23
ab=base.F32_reinterpret_i32(aD+1065353216)
if 57<=uint32(k){goto J
}
ad=base.F32_reinterpret_i32(1065353216-aD)
if uint32(k)<=22{goto K
}
ae=base.F32_add(base.F32_sub(a,base.F32_add(o,ad)),float32(1))
L:H=base.F32_mul(ae,ab)
j:j=H
b:r=base.F32_sub(float32(1),base.F32_div(float32(2),base.F32_add(j,float32(2))))
goto d
B:r=base.F32_add(base.F32_div(float32(0),i),float32(1))
goto d
D:if uint32(s)<855638016{H=d
goto j
}
a=d
k=0
F=float32(0)
goto F
h:aC=base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(d,float32(1.442695)),base.F32_copysign(float32(0.5),d)))
U=base.F32_convert_i32_s(aC)
P=aC
y=base.F32_mul(U,float32(9.058001e-06))
z=base.F32_add(d,base.F32_mul(U,float32(-0.6931381)))
goto i
C:if 2139095040<uint32(s){H=d
goto j
}
if O<0{goto M
}
if uint32(s)<1118925336{goto h
}
j=base.F32_mul(d,float32(1.7014118e+38))
goto b
M:j=float32(-1)
goto b
E:P=1
y=float32(9.058001e-06)
z=base.F32_add(d,float32(-0.6931381))
goto i
G:j=base.F32_sub(a,base.F32_sub(base.F32_mul(a,Z),v))
goto b
I:if base.F32_lt(a,float32(-0.25))!=0{goto N
}
aa=base.F32_sub(a,o)
j=base.F32_add(base.F32_add(aa,aa),float32(1))
goto b
H:j=base.F32_add(base.F32_mul(base.F32_sub(a,o),float32(0.5)),float32(-0.5))
goto b
N:j=base.F32_mul(base.F32_sub(o,base.F32_add(a,float32(0.5))),float32(-2))
goto b
J:G=base.F32_add(base.F32_sub(a,o),float32(1))
if k==128{goto O
}
ac=base.F32_mul(G,ab)
P:j=base.F32_add(ac,float32(-1))
goto b
O:ac=base.F32_mul(base.F32_add(G,G),float32(1.7014118e+38))
goto P
K:ae=base.F32_add(base.F32_sub(float32(1),ad),base.F32_sub(a,o))
goto L
o:e=base.F32_add(i,i)
Q=base.I32_reinterpret_f32(e)
t=Q&2147483647
if 1100331076<=uint32(t){goto Q
}
if uint32(t)<1051816473{goto R
}
if 1065686417<uint32(t){goto k
}
if 0<=Q{goto S
}
R= -1
A=float32(-9.058001e-06)
B=base.F32_add(e,float32(0.6931381))
l:ag=base.F32_sub(B,A)
b=ag
l=R
I=base.F32_sub(base.F32_sub(B,ag),A)
T:ah=base.F32_mul(b,float32(0.5))
w=base.F32_mul(b,ah)
ai=base.F32_add(base.F32_mul(w,base.F32_add(base.F32_mul(w,float32(0.001580717)),float32(-0.033333212))),float32(1))
aj=base.F32_sub(float32(3),base.F32_mul(ai,ah))
ak=base.F32_mul(w,base.F32_div(base.F32_sub(ai,aj),base.F32_sub(float32(6),base.F32_mul(b,aj))))
if l==0{goto U
}
p=base.F32_sub(base.F32_sub(base.F32_mul(b,base.F32_sub(ak,I)),I),w)
switch l+1{case 0:goto V
default:case 2:goto W
}
aF=l<<23
am=base.F32_reinterpret_i32(aF+1065353216)
if 57<=uint32(l){goto X
}
ao=base.F32_reinterpret_i32(1065353216-aF)
if uint32(l)<=22{goto Y
}
ap=base.F32_add(base.F32_sub(b,base.F32_add(p,ao)),float32(1))
Z:K=base.F32_mul(ap,am)
m:g=K
c:r=base.F32_div(g,base.F32_add(g,float32(2)))
goto d
R:if uint32(t)<855638016{K=e
goto m
}
b=e
l=0
I=float32(0)
goto T
k:aE=base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(e,float32(1.442695)),base.F32_copysign(float32(0.5),e)))
af=base.F32_convert_i32_s(aE)
R=aE
A=base.F32_mul(af,float32(9.058001e-06))
B=base.F32_add(e,base.F32_mul(af,float32(-0.6931381)))
goto l
Q:if 2139095040<uint32(t){K=e
goto m
}
if Q<0{goto aa
}
if uint32(t)<1118925336{goto k
}
g=base.F32_mul(e,float32(1.7014118e+38))
goto c
aa:g=float32(-1)
goto c
S:R=1
A=float32(9.058001e-06)
B=base.F32_add(e,float32(-0.6931381))
goto l
U:g=base.F32_sub(b,base.F32_sub(base.F32_mul(b,ak),w))
goto c
W:if base.F32_lt(b,float32(-0.25))!=0{goto ab
}
al=base.F32_sub(b,p)
g=base.F32_add(base.F32_add(al,al),float32(1))
goto c
V:g=base.F32_add(base.F32_mul(base.F32_sub(b,p),float32(0.5)),float32(-0.5))
goto c
ab:g=base.F32_mul(base.F32_sub(p,base.F32_add(b,float32(0.5))),float32(-2))
goto c
X:J=base.F32_add(base.F32_sub(b,p),float32(1))
if l==128{goto ac
}
an=base.F32_mul(J,am)
ad:g=base.F32_add(an,float32(-1))
goto c
ac:an=base.F32_mul(base.F32_add(J,J),float32(1.7014118e+38))
goto ad
Y:ap=base.F32_add(base.F32_sub(float32(1),ao),base.F32_sub(b,p))
goto Z
q:if uint32(u)<855638016{N=f
goto g
}
c=f
n=0
L=float32(0)
goto s
e:aG=base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(f,float32(1.442695)),base.F32_copysign(float32(0.5),f)))
aq=base.F32_convert_i32_s(aG)
T=aG
C=base.F32_mul(aq,float32(9.058001e-06))
D=base.F32_add(f,base.F32_mul(aq,float32(-0.6931381)))
goto f
p:if 2139095040<uint32(u){N=f
goto g
}
if S<0{goto ae
}
if uint32(u)<1118925336{goto e
}
h=base.F32_mul(f,float32(1.7014118e+38))
goto a
ae:h=float32(-1)
goto a
r:T=1
C=float32(9.058001e-06)
D=base.F32_add(f,float32(-0.6931381))
goto f
t:h=base.F32_sub(c,base.F32_sub(base.F32_mul(c,av),x))
goto a
v:if base.F32_lt(c,float32(-0.25))!=0{goto af
}
aw=base.F32_sub(c,q)
h=base.F32_add(base.F32_add(aw,aw),float32(1))
goto a
u:h=base.F32_add(base.F32_mul(base.F32_sub(c,q),float32(0.5)),float32(-0.5))
goto a
af:h=base.F32_mul(base.F32_sub(q,base.F32_add(c,float32(0.5))),float32(-2))
goto a
w:M=base.F32_add(base.F32_sub(c,q),float32(1))
if n==128{goto ag
}
ay=base.F32_mul(M,ax)
ah:h=base.F32_add(ay,float32(-1))
goto a
ag:ay=base.F32_mul(base.F32_add(M,M),float32(1.7014118e+38))
goto ah
x:aA=base.F32_add(base.F32_sub(float32(1),az),base.F32_sub(c,q))
goto y
z:aB=base.F32_neg(r)
goto A
}
func Fn37934(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,p,q,b,r,j,s,d,t,e,f,k,u,g,l,n int32
var v,w,c,o,x,y,h int32
_,_=r,y
i=0
p=int32(*_i8(a,uint32(l1)))
q=Fn37982(m,9140770,p,4)
a=m.M
if q==i{goto b
}
b=int32(*_u8(a,uint32(l1)))
r=base.B2i32(b==114)
if b==114{goto c
}
j=268435456
d:s=Fn37988(m,l1,43)
a=m.M
if s!=0{goto e
}
d=j
f:t=Fn37988(m,l1,120)
a=m.M
if t!=0{goto g
}
e=d
h:if b==114{goto i
}
f=e|4096
j:if b==119{goto k
}
k=f
l:u=m.G0
g=u-16
m.G0=g
l=Fn14097(m,l0,g+12,28254700,28254704,1)
a=m.M
n= -1
if l==n{goto m
}
v= *(*int32)(unsafe.Add(a,_consts[229]))
w=Fn37757(m,l,v,k|base.B2i32(b==97))
a=m.M
c=w
n:m.G0=g+16
if c<0{h=i
goto a
}
o=Fn37915(m,c,l1)
a=m.M
x=m.ExcPending
if x!=0{goto o
}
if o!=0{h=o
goto a
}
y=Fn14042(m,c)
a=m.M
h=0
a:return h
b: *(*int32)(unsafe.Add(a,_consts[68]))=28
return 0
c:j=67108864
goto d
e:d=335544320
goto f
g:e=d|16384
goto h
i:f=e
goto j
k:k=f|32768
goto l
m: *(*int32)(unsafe.Add(a,_consts[68]))=44
c=n
goto n
o:return 0
}
func Fn37936(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,c,e,f,b,g,p,q,r,h,s,i,t,j int32
var u,d,k,v int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
m.G0=o-32
c= *_i32(a,uint32(l0)+76)
e= *_i32(a,uint32(c)+8)
if e==0{goto d
}
f= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(l0)+24)
if f!=b{goto e
}
h=e
f:s= *_i32(a,uint32(c))
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,s,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if 0<=i{d=i
goto b
}
j=0
*_i32(a,uint32(l0)+24)=j
*_i64(a,uint32(l0)+16)=0
u= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=u|32
d=j
b:k=d
g:v=m.G0
m.G0=v+32
return k
c:base.Wasm_trap_unreachable()
for{}
d:k=l2
goto g
e: *_i32(a,uint32(l0)+20)=b
g=f-b
p=Fn37936(m,l0,b,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if uint32(p)<uint32(g){d=0
goto b
}
r= *_i32(a,uint32(c)+8)
h=r
goto f
a:return 0
}
func Fn37949(m*base.Module,l0 int32)int32{a:=m.M
var p,I,J,K,L,l,b,n,q,r,g,s,t,d,u,o int32
var v,c,N,e,w,O,P,Q,R,x,S,T,U,h,y,i int32
var z,V,W,X,Y,A,B,Z,C,D,E,F,aa,G,f,H int32
var j,k int64
_=T
p=1
I= *_i32(a,uint32(l0)+68)
if 0<=I{goto d
}
z=p
e:V= *_i32(a,uint32(l0)+36)
W=int32(*_u8(a,uint32(l0)))
if W&128!=0{goto f
}
B=p
g:j=m.T0[V].(func(*base.Module,int32,int64,int32)int64)(m,l0,0,B)
a=m.M
Z=m.ExcPending
if Z!=0{goto h
}
if j<0{k=j
goto c
}
C= *_i32(a,uint32(l0)+8)
if C!=0{goto i
}
D= *_i32(a,uint32(l0)+24)
if D==0{k=j
goto c
}
E=D
F=20
j:aa= *_i32(a,uint32(F+l0))
k=j+base.I64_extend_i32_s(aa-E)
c:if z==0{goto k
}
l:if 2147483648<=k{goto m
}
return base.I32_wrap_i64(k)
d:J= *_i32(a,uint32(l0)+68)
K=28255056
L= *(*int32)(unsafe.Add(a,_consts[165]))
if L!=K{goto n
}
o:l= *(*int32)(unsafe.Add(a,_consts[166]))
if J&-1073741825==l{i=0
goto b
}
b=l0+68
n= *_i32(a,uint32(b))
if n!=0{goto p
}
q=l
q: *_i32(a,uint32(b))=q
r=1
if n==0{i=r
goto b
}
g= *_i32(a,uint32(b))
s=l|1073741824
if g!=0{goto r
}
t=s
s: *_i32(a,uint32(b))=t
if g==0{i=r
goto b
}
d=g
t:if d&1073741824==0{goto u
}
c=d
v:N=m.G0
e=N-16
m.G0=e
w= -100
w:O= *_i32(a,uint32(b))
if O!=c{goto a
}
*_i32(a,uint32(e)+12)=0
P= *_i32(a,uint32(b))
if P!=c{goto a
}
*_i32(a,uint32(e)+12)=0
Q= *_i32(a,uint32(b))
if Q!=c{goto a
}
*_i32(a,uint32(e)+12)=0
R= *_i32(a,uint32(b))
if R!=c{goto a
}
*_i32(a,uint32(e)+12)=0
x=w+4
if x!=0{w=x
goto w
}
S= *_i32(a,uint32(b))
if S!=c{goto a
}
x:T=Fn38010(m,b,c,0)
a=m.M
U= *_i32(a,uint32(b))
if U==c{goto x
}
a:m.G0=e+16
y:h= *_i32(a,uint32(b))
if h!=0{goto z
}
y=s
A: *_i32(a,uint32(b))=y
if h!=0{d=h
goto t
}
i=1
b:z=base.B2i32(i==0)
goto e
n:Fn37797(m)
a=m.M
goto o
p:q=n
goto q
r:t=g
goto s
u:u=d|1073741824
o= *_i32(a,uint32(b))
if d==o{goto B
}
v=o
C: *_i32(a,uint32(b))=v
if d!=o{goto y
}
c=u
goto v
B:v=u
goto C
z:y=h
goto A
f:X= *_i32(a,uint32(l0)+20)
Y= *_i32(a,uint32(l0)+24)
if X==Y{goto D
}
A=2
E:B=A
goto g
D:A=1
goto E
h:return 0
i:E=C
F=4
goto j
k:G=l0+68
F:f= *_i32(a,uint32(G))
if f!=f{goto G
}
H=0
H: *_i32(a,uint32(G))=H
if f!=f{goto F
}
goto l
G:H=f
goto H
m: *(*int32)(unsafe.Add(a,_consts[68]))=61
return-1
}
func Fn37968(m*base.Module,l0 int32)int32{f:=m.M
var b,a,c,g,h,i,v,j,k,l,n,o,d,p,q,r int32
var s,w,t,e,u int32
b=l0
a:a=b+1
c=int32(*(*int8)(unsafe.Add(f,uint32(b))))
g=c&255
if g==32{b=a
goto a
}
if 4294967290<uint32(c-14){b=a
goto a
}
h=1
switch g-43{case 0:i=h
goto b
default:case 2:goto c
}
j=a-1
k=c
l=h
d:n=0
o=k-48
if uint32(o)<=9{goto e
}
e=n
f:if l!=0{goto g
}
u=e
h:return u
b:v=int32(*(*int8)(unsafe.Add(f,uint32(a))))
j=a
k=v
l=i
goto d
c:i=0
goto b
e:d=j+1
p=o
q=n
i:r=10
s=q*r-p
w=int32(*(*int8)(unsafe.Add(f,uint32(d))))
t=w-48
if uint32(t)<uint32(r){d=d+1
p=t
q=s
goto i
}
e=s
goto f
g:u=0-e
goto h
}
func Fn37969(m*base.Module,l0 int32)int64{f:=m.M
var g,h,i,c,j int64
var b,a,d,k,l,n,u,o,p,q,r,e,s,v,t int32
g=0
b=l0
a:a=b+1
d=int32(*(*int8)(unsafe.Add(f,uint32(b))))
k=d&255
if k==32{b=a
goto a
}
if 4294967290<uint32(d-14){b=a
goto a
}
l=1
switch k-43{case 0:n=l
goto b
default:case 2:goto c
}
o=a-1
p=d
q=l
d:r=p-48
if uint32(r)<=9{goto e
}
c=g
f:if q!=0{goto g
}
j=c
h:return j
b:u=int32(*(*int8)(unsafe.Add(f,uint32(a))))
o=a
p=u
q=n
goto d
c:n=0
goto b
e:e=o+1
s=r
h=g
i:i=h*10-base.I64_extend_i32_u(s)
v=int32(*(*int8)(unsafe.Add(f,uint32(e))))
t=v-48
if uint32(t)<10{e=e+1
s=t
h=i
goto i
}
c=i
goto f
g:j=0-c
goto h
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
