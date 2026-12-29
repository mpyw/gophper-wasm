//go:build !arm64 && !amd64

package p218
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p217"
"math"
"unsafe"
)
func Fn264(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,t,g,u,v,h,i,j,k,w,x,d,y,l,z int32
var n,o,c,A,B,b,p,C,D,q,E,r,F,G,H,I int32
var J,s int32
var K,L,N,O int64
e=0
f=1
t= *_i32(a,uint32(l0)+28)
if t!=f{goto d
}
v=int32(*_u8(a,uint32(l0)+56))
if v==7{goto e
}
h=9
i=6
j=1
k=l0+48
f:Fn11503(m,h,j,0,i,k)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
return
e:x= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l0)+48)
Fn261(m,x-16,d)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
l= *_i32(a,uint32(d)+20)
if l!=0{goto g
}
h:return
d:g=1
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{h=f
i=e
j=e
k=0
goto f
}
c:return
g:z= *_i32(a,uint32(d)+16)
n=e
o=l
c=z
i:A=int32(*_u8(a,uint32(d)+8))
if A&4!=0{goto j
}
B= *_i32(a,uint32(c)+24)
b=B
p=c+32
k:if b==0{goto a
}
C=int32(*_u8(a,uint32(c)+8))
switch C{case 0,10:goto a
default:}
D= *_i32(a,uint32(b)+16)
switch D-1{case 0:goto l
default:case 3:goto m
case 5:goto n
case 10:goto o
}
b:I= *_i32(a,uint32(l0)+16)
Fn208(m,I,b,c)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
a:s=o-1
if s!=0{n=b
o=s
c=p
goto i
}
goto h
j:b=n
p=c+16
goto k
m:H= *_i32(a,uint32(b)+20)
if H==1937334628{goto a
}
goto b
n:F= *_i32(a,uint32(b)+20)
G=int32(*_u16(a,uint32(b+24)))
if F^1702260329|(G^29810)!=0{goto b
}
goto a
l:E=int32(*_u8(a,uint32(b)+20))
r=E-100
if 21<uint32(r){goto b
}
if int32(1)<<(uint(r)%32)&2130485==0{goto b
}
goto a
o:K= *_i64(a,uint32(b)+20)
q=b+23
L= *_i64(a,uint32(q))
if K^8247343671183434084|(L^7453010373645655909)==0{goto a
}
N= *_i64(a,uint32(b)+20)
O= *_i64(a,uint32(q))
if N^8247343671317328486|(O^7453010373645655917)!=0{goto b
}
goto a
goto a
}
func Fn575(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,e,t,f,u,v,j,w,b,g,k,h,x,y,z,l int32
var A,c,B,C,D,n,E,F,G,H,I,J,K,L,N,i int32
var O,P,o,Q,p,R,q,S,r,T,d int32
s=m.G0
e=s-16
m.G0=e
t=int32(*_u8(a,uint32(l0)+8))
if t==6{goto f
}
j=Fn13649(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if j==0{d= -1
goto b
}
b=j
d:g= -1
k=b+20
h=Fn19055(m,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if h==0{goto g
}
c=Fn17099(m,24362828)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if c!=0{goto h
}
i:Fn17014(m,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
i=0
e:if i==0{goto j
}
q= *_i32(a,uint32(b)+4)
if q&64!=0{goto c
}
S= *_i32(a,uint32(b))
r=S-1
*_i32(a,uint32(b))=r
if r!=0{goto c
}
if q&128!=0{goto k
}
Fn11415(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c:d=0
b:m.G0=e+16
return d
f:f= *_i32(a,uint32(l0))
u=int32(*_u8(a,uint32(f)+4))
if u&64!=0{b=f
goto d
}
v= *_i32(a,uint32(f))
*_i32(a,uint32(f))=v+1
b=f
goto d
a:return 0
g:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9131783,276,9313448)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
l=0
Fn17930(m,11,109,l,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=0
goto e
l:Fn17014(m,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn19949(m,l1,c,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn19978(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i=K
goto e
h:C= *_i32(a,uint32(c))
Fn17014(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
n=Fn19072(m,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c))=n
if n!=0{goto m
}
n:Fn19978(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto i
m:F=Fn19950(m,c,4096,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto l
}
goto n
j:Fn492(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(e))=l2
*_i32(a,uint32(e)+4)=k
Fn10898(m,0,2,9533081,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
o= *_i32(a,uint32(b)+4)
if o&64!=0{d=g
goto b
}
Q= *_i32(a,uint32(b))
p=Q-1
*_i32(a,uint32(b))=p
if p!=0{d=g
goto b
}
if o&128!=0{goto o
}
Fn11415(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=g
goto b
o:Fn38023(m,b)
a=m.M
d=g
goto b
k:Fn38023(m,b)
a=m.M
goto c
}
func Fn588(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,v,f,g,w,x,h,y,k,l,z,A,B,i,C,n int32
var o,D,E,c,F,G,H,b,I,J,K,L,N,p,O,P int32
var Q,R,q,r,s,S,T,U,t,u,d,e,V,W,X,Y int32
_=T
j=0
v=m.G0
f=v-16
m.G0=f
*_i32(a,uint32(f)+12)=j
g=Fn18877(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+8)=2
if g==0{d=j
e=j
goto b
}
x= *_i32(a,uint32(l2))
h=Fn13251(m,x,8413241,8)
a=m.M
if h==0{goto c
}
y=int32(*_u8(a,uint32(h)+8))
if y!=6{goto c
}
k= *_i32(a,uint32(h))
l= *_i32(a,uint32(k)+16)
if l==0{goto c
}
z=Fn18886(m,g,8438167,k+20,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto e
}
c:B= *_i32(a,uint32(l2))
i=Fn13251(m,B,8414140,7)
a=m.M
if i==0{goto d
}
C=int32(*_u8(a,uint32(i)+8))
if C!=6{goto d
}
n= *_i32(a,uint32(i))
o= *_i32(a,uint32(n)+16)
if o==0{goto d
}
D=Fn18886(m,g,9137268,n+20,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto e
}
d:c=Fn18887(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[0]))
H= *(*int32)(unsafe.Add(a,_consts[1]))
b=Fn18620(m,G,l1,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if c==0{d=b
e=c
goto b
}
if b==0{d=b
e=c
goto b
}
if i|h!=0{goto f
}
O=Fn18611(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O<=0{d=b
e=c
goto b
}
Q=Fn18615(m,b,f+12)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<=0{d=b
e=c
goto b
}
q= *_i32(a,uint32(f)+12)
if q==0{d=b
e=c
goto b
}
r=q
s=1
g:S= *(*int32)(unsafe.Add(a,_consts[2]))
T=Fn11547(m,l0,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
t= *_i32(a,uint32(l0))
*_u8(a,uint32(t-4))=uint8(s)
*_i32(a,uint32(t-8))=r
d=b
e=c
b:Fn492(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn18622(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn18935(m,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn18878(m,g)
a=m.M
Y=m.ExcPending
if Y==0{m.G0=f+16
return
}
a:return
e:u=0
d=u
e=u
goto b
f:J=Fn18616(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<=0{d=b
e=c
goto b
}
L=Fn18617(m,b,f+12,135,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L<=0{d=b
e=c
goto b
}
p= *_i32(a,uint32(f)+12)
if p==0{d=b
e=c
goto b
}
r=p
s=base.B2i32(h!=0)
goto g
}
func Fn626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,f,p,e,q,r,j,s,t,u,v,w,k,x,y int32
var l,z,n,h,A,i,B,c,C,D,g int32
var o,E,F,G,H int64
d=m.G0
b=d+ -64
m.G0=b
if l3!=0{goto c
}
f=9140021
d:if l4!=0{goto e
}
e=0
*_i32(a,uint32(b)+60)=e
*_i32(a,uint32(b)+56)=e
o=0
*_i64(a,uint32(b)+48)=o
*_i64(a,uint32(b)+40)=o
q=Fn11607(m,l2,e,e,e,d+-24,d+-4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto f
}
w= *_i32(a,uint32(l1)+100)
if w==0{goto g
}
h:y= *_i32(a,uint32(b)+40)
if y==28090144{goto i
}
j:h= *_i32(a,uint32(b)+52)
if h!=0{goto k
}
l:i= *_i32(a,uint32(b)+56)
if i!=0{goto m
}
n:c= *_i32(a,uint32(l1)+100)
if l3!=0{goto o
}
D= *_i32(a,uint32(b)+56)
*_i32(a,uint32(c)+40)=D
G= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+32)=G
H= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+24)=H
p:g=0
b:m.G0=b- -64
return g
c:f=9139982
goto d
e: *_i32(a,uint32(b))=f
Fn11193(m,l0,0,2,1,41,8570170,b)
a=m.M
p=m.ExcPending
if p==0{g= -1
goto b
}
a:return 0
f:j= *_i32(a,uint32(b)+60)
if j!=0{goto q
}
*_i32(a,uint32(b)+16)=f
Fn13878(m,8812292,d+-48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g= -1
goto b
q: *_i32(a,uint32(b)+36)=j
*_i32(a,uint32(b)+32)=f
Fn13878(m,8633854,d+-32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+60)
Fn11415(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g= -1
goto b
g:k=Fn11470(m,1,44)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(k))=1
*_i32(a,uint32(l1)+100)=k
goto h
i:l=Fn11446(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
n= *_i32(a,uint32(b)+40)
base.MemoryCopy(m,l,n,int32(156))
*_i32(a,uint32(n)+8)=0
*_i32(a,uint32(b)+40)=l
goto j
k:A= *_i32(a,uint32(h))
*_i32(a,uint32(h))=A+1
goto l
m:B= *_i32(a,uint32(i))
*_i32(a,uint32(i))=B+1
goto n
o:C= *_i32(a,uint32(b)+56)
*_i32(a,uint32(c)+20)=C
E= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+12)=E
F= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+4)=F
goto p
}
func Fn713(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int64)int32{a:=m.M
var c,t,u,v,w,x,y,z,j,A,B,f,b,k,l,g int32
var C,D,n,d,e,E,F,G,H,I,h,J,K,o,L,p int32
var N,q,O,i,r,s int32
if l0!=0{goto e
}
y=int32(*_u8(a,uint32(l4)+4))
if y&64==0{goto f
}
g:j= *_i32(a,uint32(l1)+20)
if j==0{goto h
}
A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(l1)+16)
f=B
b=l4
k=j
i:l=int32(*_u8(a,uint32(f+8)))
if l!=6{goto j
}
D= *_i32(a,uint32(f))
n=D
d=0
k:e=Fn691(m,n,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if e==0{goto l
}
F= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=F+1
G=Fn738(m,e,b,l2,l3,l5,l6,l7)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=I-1
h=G
m:if d==0{goto b
}
J=int32(*_u8(a,uint32(d)+4))
if J&64!=0{goto b
}
K= *_i32(a,uint32(d))
o=K-1
*_i32(a,uint32(d))=o
if o!=0{goto b
}
Fn11415(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:p= *_i32(a,uint32(b)+4)
if p&64!=0{goto c
}
N= *_i32(a,uint32(b))
q=N-1
*_i32(a,uint32(b))=q
if q!=0{goto c
}
if p&128!=0{goto n
}
Fn11415(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c:if h==0{goto d
}
i=h
o:r=k-1
if r!=0{f=f+(32-A<<2&16)
b=i
k=r
goto i
}
s=i
p:return s
d:s=0
goto p
e:c=Fn691(m,l0,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c==0{goto d
}
u= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=u+1
v=Fn738(m,c,l4,l2,l3,l5,l6,l7)
a=m.M
w=m.ExcPending
if w==0{x= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=x-1
return v
}
a:return 0
f:z= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=z+1
goto g
h:return l4
j:if l==0{goto q
}
g=Fn13649(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if g!=0{n=g
d=g
goto k
}
return b
q:i=b
goto o
l:h=0
goto m
n:Fn38023(m,b)
a=m.M
goto c
}
func Fn894(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,y,b,z,o,A,j,B,C,p,q,D,r,s,E,F int32
var t,k,u,v,G,l,H,w,I,J,K,L,N,e,f,g int32
var h,i,O int32
var c,P,x,Q,n int64
d=0
c=0
y=m.G0
b=y-96
m.G0=b
*_i64(a,uint32(b)+88)=c
*_i64(a,uint32(b)+80)=c
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i32(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
P=Fn934(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=0
if o&-2!=2{goto e
}
j=l0+48
B=int32(*_u8(a,uint32(l0)+56))
if B==6{goto f
}
p=1
q=Fn11520(m,j,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if q!=0{r=q
goto c
}
e=9
f=0
g=j
h=p
i=4
b:Fn11503(m,e,h,f,i,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
g:m.G0=b+96
return
a:return
e:Fn11502(m,2,3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=1
f=d
g=d
h=d
i=0
goto b
c:s=l0- -64
E=Fn11608(m,s,b+48,b+24,b+12)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto h
}
Fn11603(m,b+24)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if o==2{goto i
}
l=l0+80
H=int32(*_u8(a,uint32(l0)+88))
if H==4{goto j
}
w=3
I=Fn11526(m,l,b+16,w)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto k
}
Q= *_i64(a,uint32(b)+16)
n=Q
d:K= *(*int32)(unsafe.Add(a,_consts[3]))
Fn921(m,K,r,b+48,b+24,n,P,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto g
f:C= *_i32(a,uint32(j))
r=C
goto c
h:t=2
k= *_i32(a,uint32(b)+12)
if k!=0{goto l
}
u=9
m:if k!=0{goto n
}
v=12
o:e=u
f=k
g=s
h=t
i=v
goto b
l:u=t
goto m
n:v=0
goto o
k:N= *_i32(a,uint32(b)+12)
e=9
f=N
g=l
h=w
i=0
goto b
i:n=c
goto d
j:x= *_i64(a,uint32(l))
*_i64(a,uint32(b)+16)=x
n=x
goto d
}
func Fn1178(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,t,F,h,G,i,b,H,n,j,I,u,J,o,p,v int32
var w,x,k,y,l,z,K,d,q,A,B,c,e,L,C,N int32
var O,r,P,Q,R,S,s,f,g,T,D,U,V int32
E= *_i32(a,uint32(l0)+28)
if E!=1{goto d
}
i=l0+48
b= *(*int32)(unsafe.Add(a,_consts[4]))
H=int32(*_u8(a,uint32(l0)+56))
if H==8{goto e
}
r=b
f:if r==0{goto g
}
Q= *_i32(a,uint32(r)+4)
Fn11503(m,3,1,Q+20,0,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
d:t=1
Fn11502(m,t,t)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h=0
Fn11503(m,1,h,h,h,h)
a=m.M
G=m.ExcPending
if G==0{return
}
a:return
h: *_i32(a,uint32(l1)+8)=6
V= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(l1))=V
return
i:if uint32(q)<=101{goto j
}
s=8646096
k:f=Fn37997(m,s)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
D=g+20
if f!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
U=0
*_u8(a,uint32(f+D))=uint8(U)
return
e:n= *_i32(a,uint32(i))
if b==0{d=n
goto c
}
j= *_i32(a,uint32(n)+16)
if j==b{d=n
goto c
}
I=int32(*_u8(a,uint32(b)+16))
if I&1!=0{goto n
}
x=j
o:k= *_i32(a,uint32(x)+8)
y=base.B2i32(k==b)
if k==b{l=y
goto b
}
if k!=0{x=k
goto o
}
l=y
b:z=l
p:if z==0{goto q
}
K= *_i32(a,uint32(i))
d=K
c:q= *_i32(a,uint32(d-52))
if q==0{goto h
}
A=0
*_u8(a,uint32(d-56))=uint8(A)
B=d-312
c=Fn37997(m,B)
a=m.M
if c==A{goto i
}
e=Fn11462(m,(c+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(e)+16)=c
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
C=e+20
if c!=0{goto r
}
s: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
N=0
*_u8(a,uint32(c+C))=uint8(N)
return
q:O= *(*int32)(unsafe.Add(a,_consts[4]))
r=O
goto f
n:u= *_i32(a,uint32(j)+312)
if u==0{goto t
}
J= *_i32(a,uint32(j)+328)
o=J
p=u-1
u:v= *_i32(a,uint32(o))
w=base.B2i32(v==b)
if v==b{l=w
goto b
}
if p!=0{o=o+4
p=p-1
goto u
}
l=w
goto b
t:z=0
goto p
r:base.MemoryCopy(m,C,B,c)
goto s
g:Fn11503(m,9,1,0,18,i)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return
j:S= *_i32(a,uint32(q<<2)+uint32(_consts[6]))
s=S
goto k
l:base.MemoryCopy(m,D,s,f)
goto m
}
func Fn1272(m*base.Module,l0 int32)int32{a:=m.M
var av,e,aw,z,ax,A,o,ay,az,B,C,aA,Y,aB,D,E int32
var aC,Z,F,p,q,h,aD,aa,aE,G,H,aF,ab,aG,I,J int32
var aH,ac,v,ad,i,w,aI,r,aJ,aK,ae,aL,b,af,c,j int32
var aM,ag,aN,K,L,aO,ah,aP,N,O,aQ,ai,g,aj,aR,aS int32
var P,Q,aT,ak,R,S,aU,al,k,s,t,l,aV,am,aW,T int32
var U,aX,an,aY,V,W,aZ,ao,x,ap,n,y,a0,u,a1,a2 int32
var aq,a3,X,a4,a5,ar,a6,d,a7,a8,a9,as,ba,bb,bc,bd int32
var be,at,bf,bg,bh,au,bi,f int32
av=m.G0
e=av-16
m.G0=e
aw= *_i32(a,uint32(l0)+24)
if aw!=2{goto q
}
A=e+12
o= *_i32(a,uint32(l0)+20)
ay=int32(*_u8(a,uint32(l0)+8))
if ay&4!=0{goto r
}
if o!=0{goto s
}
*_i32(a,uint32(A))=0
j:p=0
q= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(e+12))
aD= *_i32(a,uint32(l0)+8)
aa=aD&4
if aa!=0{goto t
}
if uint32(q)<=uint32(h){i=p
goto c
}
aG= *_i32(a,uint32(l0)+16)
I=h
J=aG+h<<5+8
u:aH=int32(*_u8(a,uint32(J)))
if aH!=0{v=I
goto k
}
ac=I+1
if q!=ac{I=ac
J=J+32
goto u
}
i=p
c:w=i
v:aI=int32(*_u8(a,uint32(w)+8))
if aI==6{goto w
}
ae=Fn13649(m,w)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if ae!=0{b=ae
goto g
}
f=0
a:m.G0=e+16
return f
q:z=0
Fn11514(m,z,1,9594935,z)
a=m.M
ax=m.ExcPending
if ax==0{f=z
goto a
}
b:return 0
h: *_i32(a,uint32(A))=F
goto j
l:F=o
goto h
s:aB= *_i32(a,uint32(l0)+16)
D=0
E=aB+8
x:aC=int32(*_u8(a,uint32(E)))
if aC!=0{F=D
goto h
}
Z=D+1
if o!=Z{D=Z
E=E+32
goto x
}
goto l
y:az= *_i32(a,uint32(l0)+16)
B=0
C=az+8
z:aA=int32(*_u8(a,uint32(C)))
if aA!=0{F=B
goto h
}
Y=B+1
if o!=Y{B=Y
C=C+16
goto z
}
goto l
r:if o!=0{goto y
}
*_i32(a,uint32(A))=0
goto j
g:af=e+12
c= *_i32(a,uint32(l0)+20)
j= *_i32(a,uint32(af))
aM= *_i32(a,uint32(l0)+8)
ag=aM&4
if ag!=0{goto A
}
if uint32(c)<=uint32(j){goto d
}
aP= *_i32(a,uint32(l0)+16)
N=j
O=aP+j<<5+8
B:aQ=int32(*_u8(a,uint32(O)))
if aQ!=0{g=N
goto m
}
ai=N+1
if c!=ai{N=ai
O=O+32
goto B
}
d:s=0
t= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(e+12))
aV= *_i32(a,uint32(l0)+8)
am=aV&4
if am!=0{goto C
}
if uint32(t)<=uint32(l){n=s
goto e
}
aY= *_i32(a,uint32(l0)+16)
V=l
W=aY+l<<5+8
D:aZ=int32(*_u8(a,uint32(W)))
if aZ!=0{x=V
goto n
}
ao=V+1
if t!=ao{V=ao
W=W+32
goto D
}
n=s
e:y=n
E:a0=int32(*_u8(a,uint32(y)+8))
if a0==6{goto F
}
aq=Fn13649(m,y)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if aq!=0{d=aq
goto i
}
X=0
a4=int32(*_u8(a,uint32(b)+4))
if a4&64!=0{f=X
goto a
}
a5= *_i32(a,uint32(b))
ar=a5-1
*_i32(a,uint32(b))=ar
if ar!=0{f=X
goto a
}
Fn11415(m,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
f=X
goto a
k:if uint32(q)<=uint32(v){i=p
goto c
}
ad= *_i32(a,uint32(l0)+16)
if aa!=0{goto G
}
i=ad+v<<5
goto c
t:if uint32(q)<=uint32(h){i=p
goto c
}
aE= *_i32(a,uint32(l0)+16)
G=h
H=aE+h<<4+8
H:aF=int32(*_u8(a,uint32(H)))
if aF!=0{v=G
goto k
}
ab=G+1
if q!=ab{G=ab
H=H+16
goto H
}
i=p
goto c
G:w=ad+v<<4
goto v
w:r= *_i32(a,uint32(w))
aJ=int32(*_u8(a,uint32(r)+4))
if aJ&64!=0{b=r
goto g
}
aK= *_i32(a,uint32(r))
*_i32(a,uint32(r))=aK+1
b=r
goto g
m:if uint32(c)<=uint32(g){goto d
}
aj=c-1
if ag!=0{goto I
}
if g==aj{k=c
goto f
}
aS= *_i32(a,uint32(l0)+16)
R=aS+g<<5+40
S=g+1
J:aU=int32(*_u8(a,uint32(R)))
if aU==0{goto K
}
k=S
f: *_i32(a,uint32(af))=k
goto d
A:if uint32(c)<=uint32(j){goto d
}
aN= *_i32(a,uint32(l0)+16)
K=j
L=aN+j<<4+8
L:aO=int32(*_u8(a,uint32(L)))
if aO!=0{g=K
goto m
}
ah=K+1
if c!=ah{K=ah
L=L+16
goto L
}
goto d
M:P=aR+g<<4+24
Q=g+1
N:aT=int32(*_u8(a,uint32(P)))
if aT==0{goto O
}
k=Q
goto f
I:if g==aj{k=c
goto f
}
aR= *_i32(a,uint32(l0)+16)
goto M
O:ak=Q+1
if ak!=c{P=P+16
Q=ak
goto N
}
k=c
goto f
K:al=S+1
if al!=c{R=R+32
S=al
goto J
}
k=c
goto f
i:a7= *_i32(a,uint32(b)+16)
if a7==0{goto P
}
*_i32(a,uint32(e)+4)=d
*_i32(a,uint32(e))=b
bb=Fn13852(m,0,9198709,e)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
bd=int32(*_u8(a,uint32(b)+4))
if bd&64!=0{goto o
}
be= *_i32(a,uint32(b))
at=be-1
*_i32(a,uint32(b))=at
if at!=0{goto o
}
Fn11415(m,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
o:bg=int32(*_u8(a,uint32(d)+4))
if bg&64!=0{goto p
}
bh= *_i32(a,uint32(d))
au=bh-1
*_i32(a,uint32(d))=au
if au!=0{goto p
}
Fn11415(m,d)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
p:f=bb
goto a
n:if uint32(t)<=uint32(x){n=s
goto e
}
ap= *_i32(a,uint32(l0)+16)
if am!=0{goto Q
}
n=ap+x<<5
goto e
C:if uint32(t)<=uint32(l){n=s
goto e
}
aW= *_i32(a,uint32(l0)+16)
T=l
U=aW+l<<4+8
R:aX=int32(*_u8(a,uint32(U)))
if aX!=0{x=T
goto n
}
an=T+1
if t!=an{T=an
U=U+16
goto R
}
n=s
goto e
Q:y=ap+x<<4
goto E
F:u= *_i32(a,uint32(y))
a1=int32(*_u8(a,uint32(u)+4))
if a1&64!=0{d=u
goto i
}
a2= *_i32(a,uint32(u))
*_i32(a,uint32(u))=a2+1
d=u
goto i
P:a8=int32(*_u8(a,uint32(b)+4))
if a8&64!=0{f=d
goto a
}
a9= *_i32(a,uint32(b))
as=a9-1
*_i32(a,uint32(b))=as
if as!=0{f=d
goto a
}
Fn11415(m,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
f=d
goto a
}
func Fn1625(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var N,b,O,p,P,c,Q,d,R,S,e,T,q,U,j,k int32
var r,s,t,f,u,g,v,V,l,w,x,W,X,Y,y,z int32
var Z,aa,ab,h,i,A,B,C,D,E,ac,ad,ae,af,F,G int32
var ag,H,n,ah,I,J,ai,K,aj,ak,o,al,L,am,an,ao int32
N=m.G0
b=N-32
m.G0=b
O= *_i32(a,uint32(l0)+28)
if O!=1{goto i
}
d=l0+48
R=int32(*_u8(a,uint32(l0)+56))
if R==8{goto j
}
if l2!=0{goto e
}
Fn11503(m,9,1,0,18,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=b+32
return
i:p=1
Fn11502(m,p,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
Q=m.ExcPending
if Q==0{goto b
}
a:return
e:an= *_i32(a,uint32(l2)+4)
Fn11503(m,3,1,an+20,0,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
c:l= *_i32(a,uint32(l0)+16)
w=l-16
x= *_i32(a,uint32(w))
if x==0{goto k
}
y= *_i32(a,uint32(d))
z= *_i32(a,uint32(y-16))
if z==0{goto l
}
h= *_i32(a,uint32(x))
i= *_i32(a,uint32(z))
A=l-12
B= *_i32(a,uint32(A))
if B!=0{goto m
}
n:D=10401464
o:E=int32(*_u8(a,uint32(D)+9))
ac= *_i32(a,uint32(h)+12)
if ac!=0{goto p
}
q:Fn1428(m,8,E)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j:if l2==0{goto c
}
S= *_i32(a,uint32(d))
e= *_i32(a,uint32(S)+16)
if e==l2{goto c
}
T=int32(*_u8(a,uint32(l2)+16))
if T&1!=0{goto r
}
t=e
s:f= *_i32(a,uint32(t)+8)
u=base.B2i32(f==l2)
if f==l2{g=u
goto d
}
if f!=0{t=f
goto s
}
g=u
d:v=g
t:if v!=0{goto c
}
goto e
r:q= *_i32(a,uint32(e)+312)
if q==0{goto u
}
U= *_i32(a,uint32(e)+328)
j=U
k=q-1
v:r= *_i32(a,uint32(j))
s=base.B2i32(r==l2)
if r==l2{g=s
goto d
}
if k!=0{j=j+4
k=k-1
goto v
}
g=s
goto d
u:v=0
goto t
k:W= *_i32(a,uint32(l)+16)
X= *_i32(a,uint32(W)+4)
*_i32(a,uint32(b))=X
Fn13876(m,0,9202913,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
l:Z= *_i32(a,uint32(y)+16)
aa= *_i32(a,uint32(Z)+4)
*_i32(a,uint32(b)+16)=aa
Fn13876(m,0,9202913,b+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
m:C= *_i32(a,uint32(B)+4)
if C!=0{D=C
goto o
}
goto n
w:af= *_i32(a,uint32(h)+4)
F=af-5
if uint32(F)<=13{goto x
}
y:ag= *_i32(a,uint32(h)+32)
H=base.B2i32(ag==0)
z:if H==0{goto A
}
B:Fn1428(m,7,E)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
p:ad= *_i32(a,uint32(i)+20)
if ad==h{goto w
}
goto q
f:Fn15401(m,i)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
o= *_i32(a,uint32(A))
if o==0{goto g
}
al= *_i32(a,uint32(o)+8)
L=al+1
if L==0{goto g
}
*_i32(a,uint32(o)+8)=L
g:Fn1735(m,i,l1,w)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
x:G=1
if int32(base.Ui32(int32(16035))>>(uint(F)%32))&G!=0{H=G
goto z
}
goto y
A:n= *_i32(a,uint32(i)+20)
if n==0{goto f
}
ah= *_i32(a,uint32(n)+4)
I=ah-5
if uint32(I)<=13{goto C
}
h:ai= *_i32(a,uint32(n)+32)
K=base.B2i32(ai==0)
D:if K==0{goto f
}
goto B
C:J=1
if int32(base.Ui32(int32(16035))>>(uint(I)%32))&J!=0{K=J
goto D
}
goto h
goto h
}
func Fn1742(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,q,c,r,s,t,u,e,v,w,f,x,y,b,z int32
var h,i,A,d,j,B,C,D,E,F,G,H,I,J,K,L int32
var N,k,l,O,P,n,Q,R,g int32
var S,T,U int64
_=L
o=m.G0
p=m.G4
if o-p<65536{goto f
}
q=m.G0
c=q-16
m.G0=c
r= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(r)+268)
if s!=0{goto g
}
e= *_i32(a,uint32(l0-8))
*_i32(a,uint32(l1))=1
v=Fn13540(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=Fn13279(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e==0{g=f
goto b
}
y=1
*(*uint8)(unsafe.Add(a,_consts[7]))=uint8(y)
b=Fn11439(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i64(a,uint32(b))=94489280513
h=0
*_u8(a,uint32(b)+42)=uint8(h)
S= *(*int64)(unsafe.Add(a,_consts[8]))
*_i64(a,uint32(b)+34)=S
T= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(b)+28)=T
U= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(b)+20)=U
*_i32(a,uint32(b)+16)=22
*_i64(a,uint32(b)+8)=0
i= *_i32(a,uint32(e)+20)
if i==h{goto h
}
A= *_i32(a,uint32(e)+16)
d=A
j=i<<5
i:B=int32(*_u8(a,uint32(d+8)))
if B==0{goto c
}
C= *_i32(a,uint32(d+24))
D= *_i32(a,uint32(d))
E= *_i32(a,uint32(D))
F=m.T0[E].(func(*base.Module,int32,int32)int32)(m,l0-16,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F== -1{goto c
}
H=int32(*_u8(a,uint32(c)+8))
if H!=8{goto d
}
Fn13803(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(c)+8)=262
*_i32(a,uint32(c))=b
J=int32(*_u8(a,uint32(b)+4))
if J&64!=0{goto d
}
K= *_i32(a,uint32(b))
*_i32(a,uint32(b))=K+1
d:L=Fn13286(m,f,C,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c:k=32
l=j-k
if l!=0{d=d+k
j=l
goto i
}
O=int32(*_u8(a,uint32(b)+4))
if O&64!=0{goto e
}
P= *_i32(a,uint32(b))
n=P-1
*_i32(a,uint32(b))=n
if n!=0{goto e
}
j:Fn11415(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e:R=0
*(*uint8)(unsafe.Add(a,_consts[7]))=uint8(R)
g=f
b:m.G0=c+16
return g
f:base.Wasm_trap_unreachable()
for{}
g:t=Fn13543(m,l0,l1)
a=m.M
u=m.ExcPending
if u==0{g=t
goto b
}
a:return 0
h: *_i32(a,uint32(b))=0
goto j
}
func Fn1937(m*base.Module,l0 int32,l1 int64,l2 int64)int32{a:=m.M
var d,e,g,y,z,A,h,j,B,C,k,D,E,F,l,G int64
var n,o,H,p,q,i,ac,r,I,J,K,L,ad,ae,af,s int64
var ag,f,N,O,P,Q int64
var ah,c,R,b,ai,aj,ak,S,t,T,U,V,W,X,Y,Z int32
var al,aa,am,u,an,ao,v,w,ap,x,ab,aq int32
d=0
ah=m.G0
c=ah-16
m.G0=c
*_i64(a,uint32(c))=l2
*_i64(a,uint32(c)+8)=l1
R=c+8
e= *_i64(a,uint32(l0)+32)
if e==d{n=d
o=d
goto b
}
g= *_i64(a,uint32(R))
if e<=g{n=d
o=0
goto b
}
y=e+g
z=0
if z<y{goto d
}
A=z
e:if g<0{goto f
}
h=g
g:j=e-h
B=0
if B<j{goto h
}
C=B
i:k= *_i64(a,uint32(c))
D=j+k
E=0
if E<D{goto j
}
F=E
k:if k<0{goto l
}
l=k
m:if e<l+h{goto n
}
G=l
o:n=h
o=G
b: *_i64(a,uint32(R))=n
*_i64(a,uint32(c))=o
H= *_i64(a,uint32(c))
b=Fn11470(m,1,48)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if H==0{goto p
}
S=base.I32_wrap_i64(H)
if 8<=uint32(S){goto q
}
Y=8
r:q=base.I64_extend_i32_u(Y)
*_i64(a,uint32(b)+8)=q
Z=Fn1910(m,q)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
i=0
*_i64(a,uint32(b)+16)=i
*_i32(a,uint32(b))=Z
*_i64(a,uint32(b)+24)=i
*_i64(a,uint32(b)+32)=i
ac= *_i64(a,uint32(c))
if ac<=i{goto c
}
r=q
I=0
aa=Z
J=d
s:K= *_i64(a,uint32(c)+8)
L=1
*_i64(a,uint32(c)+8)=K+L
am= *_i32(a,uint32(l0))
ad= *_i64(a,uint32(l0)+8)
ae= *_i64(a,uint32(l0)+16)
u=am+base.I32_wrap_i64((ad-L)&(K+ae))<<4
if r==J{goto t
}
s=I
v=aa
u:w= *_i32(a,uint32(u))
ap= *_i32(a,uint32(u)+4)
x=v+base.I32_wrap_i64(s)<<4
ab= *_i32(a,uint32(u)+8)
*_i32(a,uint32(x)+8)=ab
*_i32(a,uint32(x)+4)=ap
*_i32(a,uint32(x))=w
if ab&65280!=0{goto v
}
w:ag= *_i64(a,uint32(b)+32)
f=1
N=ag+f
*_i64(a,uint32(b)+32)=N
O= *_i64(a,uint32(b)+8)
P=(O-f)&(s+f)
*_i64(a,uint32(b)+24)=P
Q= *_i64(a,uint32(c))
*_i64(a,uint32(c))=Q-f
if f<Q{r=O
I=P
aa=v
J=N
goto s
}
c:m.G0=c+16
return b
d:A=y
goto e
f:h=A
goto g
h:C=j
goto i
j:F=D
goto k
l:l=F
goto m
n:G=C
goto o
a:return 0
p:aj=Fn1910(m,8)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
p=0
*_i64(a,uint32(b)+16)=p
*_i64(a,uint32(b)+8)=8
*_i32(a,uint32(b))=aj
*_i64(a,uint32(b)+24)=p
*_i64(a,uint32(b)+32)=p
goto c
q:t=1
T=S-t
U=int32(uint32(T)>>(uint(t)%32))|T
V=int32(uint32(U)>>2)|U
W=int32(uint32(V)>>4)|V
X=int32(uint32(W)>>8)|W
Y=int32(uint32(X)>>16)|X+t
goto r
t:Fn1925(m,b,r<<1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b))
af= *_i64(a,uint32(b)+24)
s=af
v=ao
goto u
v:aq= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aq+1
goto w
}
func Fn2231(m*base.Module,l0 int32,l1 int32,l2 int32)float64{a:=m.M
var c,A,b float64
var B,C,j,D,E,d,k,F,l,G,e,n,o,f,p,q int32
var r,s,H,g,t,u,h,v,w,x,y,I,J,i,z,K int32
var L float32
c=float64(0)
switch l1-1{case 0:goto b
default:b=c
case 2:goto c
case 3:goto d
case 4:goto e
case 5:goto f
case 7:goto g
case 8:goto h
case 9:goto i
case 10:goto j
case 11:goto k
}
a:return b
k:A= *_f64(a,uint32(l0))
b=A
goto a
j:L= *_f32(a,uint32(l0))
return base.F64_promote_f32(L)
h:if l2!=0{goto l
}
K= *_i32(a,uint32(l0))
return base.F64_convert_i32_u(K)
g:y=0
I=int32(*_u8(a,uint32(l0+base.B2i32(l2!=y))))
J=int32(*_u8(a,uint32(l0+base.B2i32(l2==y))))
return base.F64_convert_i32_s(base.I32_extend16_s(I|J<<8))
i:if l2==0{goto m
}
g= *_i32(a,uint32(l0)+4)
t=8
u=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(t)%32))^base.I32_rotr(g,t)
if u==0{b=c
goto a
}
h= *_i32(a,uint32(l0))
v=8
w=u
x=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(v)%32))^base.I32_rotr(h,v)
n:return base.F64_div(base.F64_convert_i32_u(x),base.F64_convert_i32_s(w))
e:if l2==0{goto o
}
e= *_i32(a,uint32(l0)+4)
n=8
o=int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(n)%32))^base.I32_rotr(e,n)
if o==0{b=c
goto a
}
f= *_i32(a,uint32(l0))
p=8
q=o
r=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(p)%32))^base.I32_rotr(f,p)
p:return base.F64_div(base.F64_convert_i32_u(r),base.F64_convert_i32_u(q))
d:if l2!=0{goto q
}
F= *_i32(a,uint32(l0))
return base.F64_convert_i32_u(F)
c:j=0
D=int32(*_u8(a,uint32(l0+base.B2i32(l2!=j))))
E=int32(*_u8(a,uint32(l0+base.B2i32(l2==j))))
return base.F64_convert_i32_u(D|E<<8)
b:C=int32(*_u8(a,uint32(l0)))
return base.F64_convert_i32_u(C)
f:B=int32(*_i8(a,uint32(l0)))
return base.F64_convert_i32_s(B)
q:d= *_i32(a,uint32(l0))
k=8
return base.F64_convert_i32_u(int32(uint32((d^base.I32_rotr(d,int32(16)))&-16711936)>>(uint(k)%32))^base.I32_rotr(d,k))
o:l= *_i32(a,uint32(l0)+4)
if l==0{b=c
goto a
}
G= *_i32(a,uint32(l0))
q=l
r=G
goto p
m:s= *_i32(a,uint32(l0)+4)
if s==0{b=c
goto a
}
H= *_i32(a,uint32(l0))
w=s
x=H
goto n
l:i= *_i32(a,uint32(l0))
z=8
return base.F64_convert_i32_u(int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(z)%32))^base.I32_rotr(i,z))
}
func Fn2242(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,i,r,s,t,u,v,w,x,y,z,j,k,A,B,C int32
var D,E,F,G,c,P,Q,b,H,l,I,d,n,R,J,S int32
var K,f,o,p,L,N,g,T,O,U,h,V,q,W int32
e=0
if l1!=0{goto b
}
G=32
c:c=Fn11462(m,G)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
Q=126
*_u8(a,uint32(c)+20)=uint8(Q)
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
b=c+20
H=1
if l1!=0{goto e
}
g=H
f:T=126
*_u8(a,uint32(g+b))=uint8(T)
O=g+1
if l2&8!=0{goto g
}
h=O
h:if l2&1024!=0{goto i
}
q=h
j: *_i32(a,uint32(c)+16)=q
W=0
*_u8(a,uint32(q+b))=uint8(W)
return c
b:if l1!=1{goto k
}
A=e
B=e
l:C=int32(*_u8(a,uint32(l0+A)))
if C!=0{goto m
}
D=4
n:if C==126{goto o
}
E=D
p:F=B+E
q:G=F&-8+32
goto c
k:i=e
r=e
r:s=l0+i
t=int32(*_u8(a,uint32(s)))
if t!=0{goto s
}
u=4
t:if t==126{goto u
}
v=u
v:w=1
x=int32(*_u8(a,uint32(s+w)))
if x!=0{goto w
}
y=4
x:if x==126{goto y
}
z=y
z:j=r+v+z
k=i+2
if l1&-2!=k{i=k
r=j
goto r
}
if l1&1==0{F=j
goto q
}
A=k
B=j
goto l
s:u=1
goto t
u:v=2
goto v
w:y=w
goto x
y:z=2
goto z
m:D=1
goto n
o:E=2
goto p
d:return 0
e:l=l0
I=l1
d=H
A:n=int32(*_u8(a,uint32(l)))
if n!=0{goto B
}
J=d+b
S=30812
*_u16(a,uint32(J))=uint16(S)
K=48
*_u8(a,uint32(J+2))=uint8(K)
f=d+3
o=K
a: *_u8(a,uint32(f+b))=uint8(o)
p=1
L=f+p
N=I-p
if N!=0{l=l+p
I=N
d=L
goto A
}
g=L
goto f
B:if n!=126{f=d
o=n
goto a
}
R=92
*_u8(a,uint32(d+b))=uint8(R)
f=d+1
o=126
goto a
g:U=105
*_u8(a,uint32(O+b))=uint8(U)
h=g+2
goto h
i:V=109
*_u8(a,uint32(h+b))=uint8(V)
q=h+1
goto j
}
func Fn2337(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,B,b,n,r,C,o,p,D,s,e,t,u,E,F,G int32
var q,v,w,x,y,z,A,H,d,I,J,f,K,g,h,i int32
var j,L int32
var N,c,k int64
l=0
B=m.G0
b=B-16
m.G0=b
*_i64(a,uint32(b)+8)=516
n= *_i32(a,uint32(l0)+28)
if uint32(n-4)<=4294967292{goto g
}
o=l0+48
p=9
D=int32(*_u8(a,uint32(l0)+56))
if D!=7{goto h
}
s=1
if n==s{goto i
}
e=l0- -64
t=int32(*_u8(a,uint32(l0)+72))
if t!=7{goto j
}
G= *_i32(a,uint32(e))
q=G
k:v=1
if n!=3{d=v
goto e
}
w=int32(*_u8(a,uint32(l0)+88))
if w==3{d=v
goto e
}
x=2
if w!=x{goto l
}
d=0
e:c= *_i64(a,uint32(b)+8)
if q!=0{goto m
}
if uint64(c-512)<12{f=d
k=c
goto b
}
if c==1024{f=d
k=c
goto b
}
if uint64(c-256)<22{f=d
k=c
goto b
}
*_i64(a,uint32(b))=c
Fn10898(m,0,2,9012612,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c:m.G0=b+16
return
d:Fn11503(m,j,i,0,h,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
g:r=1
Fn11502(m,r,3)
a=m.M
C=m.ExcPending
if C==0{g=l
h=l
i=l
j=r
goto d
}
a:return
h:g=o
h=6
i=1
j=p
goto d
b:Fn2336(m,o,0,k,l1,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
i:f=s
k=516
goto b
f:q=0
goto k
j:if t==4{goto n
}
u=2
E=Fn11526(m,e,b+8,u)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto f
}
g=e
h=8
i=u
j=p
goto d
n:N= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=N
goto f
l:y=3
z=l0+80
A=Fn11523(m,z,y)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if A==2{g=z
h=x
i=y
j=p
goto d
}
d=base.B2i32(A!=0)
goto e
m:Fn2336(m,o,q,c,l1,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
goto c
}
func Fn2379(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,q,r,c,s,t,u,e,v,w,d int32
var x,f,y,g,h,z,i,A,B,C,D,E,F,G,j,H int32
var I,J,K,L,N,O int32
_=t
k=m.G0
b=k-32
m.G0=b
l= *_i32(a,uint32(l0)+28)
n= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+20
o=Fn11538(m,l,8603560,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto e
}
q= *_i32(a,uint32(b)+28)
r= *_i32(a,uint32(q))
c= *_i32(a,uint32(r-8))
if c==0{goto f
}
e= *_i32(a,uint32(b)+24)
v= *_i32(a,uint32(b)+20)
w=m.G0
d=w-4112
m.G0=d
if c==0{goto b
}
if e==0{goto b
}
x=Fn37992(m,e,9836296)
a=m.M
f=x+e
y=int32(*_u8(a,uint32(f)))
if y!=0{goto g
}
g=0
h:if uint32(v-4094)<4294963199{goto b
}
if g!=0{goto b
}
*_i32(a,uint32(d))=e
h=Fn11086(m,d+16,4096,9834883,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=0
*_i32(a,uint32(c)+uint32(_consts[12]))=i
*_u8(a,uint32(c)+148)=uint8(i)
A= *_i32(a,uint32(c))
B=Fn2414(m,c,A,d+16,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=h{goto b
}
D=Fn13254(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=D
F=Fn2408(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto c
}
j=c+148
i:Fn11571(m,l1,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(j)))
if 9<uint32((I-48)&255){goto d
}
J=int32(*_u8(a,uint32(c)+149))
if 9<uint32((J-48)&255){goto d
}
K=int32(*_u8(a,uint32(c)+150))
if 9<uint32((K-48)&255){goto d
}
L=int32(*_u8(a,uint32(c)+151))
if L==32{goto c
}
d:N=Fn2408(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto i
}
c:m.G0=d+4112
e:m.G0=b+32
return
a:return
f:s= *(*int32)(unsafe.Add(a,_consts[13]))
t=Fn11970(m,s,9048492,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto e
b: *_i32(a,uint32(l1)+8)=1
goto c
g:g=f
goto h
}
func Fn2509(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,p,D,d,E,e,c,F,G,f,H,q,I,i int32
var j,r,s,t,g,u,h,v,J,k,K,l,L,N,O,w int32
var P,Q,R,n,S,T,U,x,V,o,W,X,Y,y,Z,aa int32
var ab,ac,ad int32
var ae,af,z,ag,A int64
B=m.G0
b=B-32
m.G0=b
C= *_i32(a,uint32(l0)+28)
if C!=4{goto g
}
e=l0+48
c= *(*int32)(unsafe.Add(a,_consts[14]))
F=int32(*_u8(a,uint32(l0)+56))
if F==8{goto h
}
k=c
i:if k!=0{goto j
}
Fn11503(m,9,1,0,18,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=b+32
return
g:p=4
Fn11502(m,p,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
E=m.ExcPending
if E==0{goto b
}
a:return
e:n=l0+80
S=int32(*_u8(a,uint32(l0)+88))
if S==4{goto k
}
T=Fn11526(m,n,b+16,3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto f
}
x=0
Fn11503(m,9,3,x,x,n)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
j:Q= *_i32(a,uint32(k)+4)
Fn11503(m,3,1,Q+20,0,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
c:l=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==4{goto l
}
N=Fn11526(m,l,b+24,2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto e
}
w=0
Fn11503(m,9,2,w,w,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
h:if c==0{goto c
}
G= *_i32(a,uint32(e))
f= *_i32(a,uint32(G)+16)
if f==c{goto c
}
H=int32(*_u8(a,uint32(c)+16))
if H&1!=0{goto m
}
t=f
n:g= *_i32(a,uint32(t)+8)
u=base.B2i32(g==c)
if g==c{h=u
goto d
}
if g!=0{t=g
goto n
}
h=u
d:v=h
o:if v!=0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[14]))
k=J
goto i
m:q= *_i32(a,uint32(f)+312)
if q==0{goto p
}
I= *_i32(a,uint32(f)+328)
i=I
j=q-1
q:r= *_i32(a,uint32(i))
s=base.B2i32(r==c)
if r==c{h=s
goto d
}
if j!=0{i=i+4
j=j-1
goto q
}
h=s
goto d
p:v=0
goto o
l:ae= *_i64(a,uint32(l))
*_i64(a,uint32(b)+24)=ae
goto e
f:o=l0+96
W=int32(*_u8(a,uint32(l0)+104))
if W==4{goto r
}
X=Fn11526(m,o,b+8,4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto s
}
ag= *_i64(a,uint32(b)+8)
A=ag
t:aa= *_i32(a,uint32(e))
ab= *_i32(a,uint32(aa-8))
ac= *_i32(a,uint32(b)+24)
ad= *_i32(a,uint32(b)+16)
Fn2721(m,ab,ac,ad,base.I32_wrap_i64(A))
a=m.M
*_i32(a,uint32(l1)+8)=3
goto b
k:af= *_i64(a,uint32(n))
*_i64(a,uint32(b)+16)=af
goto f
r:z= *_i64(a,uint32(o))
*_i64(a,uint32(b)+8)=z
A=z
goto t
s:y=0
Fn11503(m,9,4,y,y,o)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
goto b
}
func Fn2517(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,p,D,d,E,e,c,F,G,f,H,q,I,i int32
var j,r,s,t,g,u,h,v,J,k,K,l,L,N,O,w int32
var P,Q,R,n,S,T,U,x,V,o,W,X,Y,y,Z,aa int32
var ab,ac,ad,ae int32
var af,ag,z,ah,A int64
B=m.G0
b=B-32
m.G0=b
C= *_i32(a,uint32(l0)+28)
if C!=4{goto g
}
e=l0+48
c= *(*int32)(unsafe.Add(a,_consts[14]))
F=int32(*_u8(a,uint32(l0)+56))
if F==8{goto h
}
k=c
i:if k!=0{goto j
}
Fn11503(m,9,1,0,18,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=b+32
return
g:p=4
Fn11502(m,p,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
E=m.ExcPending
if E==0{goto b
}
a:return
e:n=l0+80
S=int32(*_u8(a,uint32(l0)+88))
if S==4{goto k
}
T=Fn11526(m,n,b+16,3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto f
}
x=0
Fn11503(m,9,3,x,x,n)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
j:Q= *_i32(a,uint32(k)+4)
Fn11503(m,3,1,Q+20,0,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
c:l=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==4{goto l
}
N=Fn11526(m,l,b+24,2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto e
}
w=0
Fn11503(m,9,2,w,w,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
h:if c==0{goto c
}
G= *_i32(a,uint32(e))
f= *_i32(a,uint32(G)+16)
if f==c{goto c
}
H=int32(*_u8(a,uint32(c)+16))
if H&1!=0{goto m
}
t=f
n:g= *_i32(a,uint32(t)+8)
u=base.B2i32(g==c)
if g==c{h=u
goto d
}
if g!=0{t=g
goto n
}
h=u
d:v=h
o:if v!=0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[14]))
k=J
goto i
m:q= *_i32(a,uint32(f)+312)
if q==0{goto p
}
I= *_i32(a,uint32(f)+328)
i=I
j=q-1
q:r= *_i32(a,uint32(i))
s=base.B2i32(r==c)
if r==c{h=s
goto d
}
if j!=0{i=i+4
j=j-1
goto q
}
h=s
goto d
p:v=0
goto o
l:af= *_i64(a,uint32(l))
*_i64(a,uint32(b)+24)=af
goto e
f:o=l0+96
W=int32(*_u8(a,uint32(l0)+104))
if W==4{goto r
}
X=Fn11526(m,o,b+8,4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto s
}
ah= *_i64(a,uint32(b)+8)
A=ah
t:aa= *_i32(a,uint32(e))
ab= *_i32(a,uint32(aa-8))
ac= *_i32(a,uint32(b)+24)
ad= *_i32(a,uint32(b)+16)
Fn2736(m,ab,ac,ad,base.I32_wrap_i64(A))
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
k:ag= *_i64(a,uint32(n))
*_i64(a,uint32(b)+16)=ag
goto f
r:z= *_i64(a,uint32(o))
*_i64(a,uint32(b)+8)=z
A=z
goto t
s:y=0
Fn11503(m,9,4,y,y,o)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
goto b
}
func Fn2771(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,i,j,c,k,d,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E int32
_,_,_,_,_,_,_,_,_=l,o,q,t,v,x,z,B,D
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g-384
m.G0=b
base.MemoryFill(m,b+8,int32(0),int32(376))
h= *(*int32)(unsafe.Add(a,_consts[15]))
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,9238501,3,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+368)=21261088
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=i
c=Fn11597(m,b+8,0,32)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[16]))=c
*_i32(a,uint32(c)+292)=1827
*_i32(a,uint32(c)+308)=1828
*_i32(a,uint32(c)+304)=1829
d=27980956
*_i32(a,uint32(c)+280)=d
base.MemoryCopy(m,d,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[17]))=1830
*(*int32)(unsafe.Add(a,_consts[18]))=1831
*(*int32)(unsafe.Add(a,_consts[19]))=1832
*(*int32)(unsafe.Add(a,_consts[20]))=16
*(*int32)(unsafe.Add(a,_consts[21]))=1833
*(*int32)(unsafe.Add(a,_consts[22]))=1834
*(*int32)(unsafe.Add(a,_consts[23]))=1835
l=Fn11936(m,9240992,14,0,1,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn11936(m,9285214,17,1,1,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn11936(m,9285195,18,2,1,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[24]))
t=Fn11939(m,9247662,11,s,1,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn11936(m,9181802,13,1,1,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn11936(m,9181816,13,2,1,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn11936(m,9252343,17,4,1,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn11936(m,9252294,14,8,1,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn11936(m,9252325,17,16,1,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
m.G0=b+384
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn3165(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,b,k,f,l,n,o,p,d,q,r,s,t,u,v,w int32
var x,y,z,A,B,e,g,C,D,E,F,G,H,I,J,K int32
var h,L,N,O,P,Q,R,i,S,T,c int32
var U,V,W int64
_,_=v,E
j=m.G0
b=j-48
m.G0=b
if l3!=0{goto d
}
e:if l1!=0{goto f
}
g:if l2!=0{goto h
}
i:f=l0-8
if l1!=0{goto j
}
k:e=0
if l2==e{c=e
goto b
}
g= *_i32(a,uint32(f))
if g==0{goto l
}
K= *_i32(a,uint32(g)+212)
if K==0{goto m
}
R= *_i32(a,uint32(g)+216)
i=Fn3164(m,R,f,1,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l2))=i
if i!=0{c=e
goto b
}
Fn3102(m,l3,1,8926301)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c:c= -1
b:m.G0=b+48
return c
d:k= *_i32(a,uint32(l3)+4)
if 0<k{c= -1
goto b
}
goto e
f: *_i64(a,uint32(l1))=9221120237041090560
goto g
h: *_i32(a,uint32(l2))=0
goto i
j:l= *_i32(a,uint32(l0)+16)
n=Fn13251(m,l+48,8691172,12)
a=m.M
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(l0)+16)
d=0
Fn12023(m,o,l0,p,b+24,d,d,d,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(b)+32))
switch r{case 0:goto c
default:case 4:goto n
}
Fn13803(m,b+24)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(t)+4)
*_i32(a,uint32(b)+16)=u+20
v=Fn13850(m,b+44,0,8481981,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+44)
Fn3102(m,l3,5,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+44)
Fn11415(m,z)
a=m.M
A=m.ExcPending
if A==0{goto c
}
a:return 0
n:U= *_i64(a,uint32(b)+24)
B= *_i32(a,uint32(f))
V= *_i64(a,uint32(B)+48)
W=base.I64_div_s(V,int64(1000))
*_f64(a,uint32(l1))=base.F64_add(base.F64_mul(base.F64_convert_i64_s(U),float64(1000)),base.F64_convert_i64_s(W))
goto k
l:C= *_i32(a,uint32(l0)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b))=D+20
E=Fn13850(m,b+44,0,9022303,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+44)
Fn3102(m,l3,1,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+44)
Fn11415(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
m:h=Fn33563(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(h))
O= *_i32(a,uint32(N)+48)
P=m.T0[O].(func(*base.Module,int32)int32)(m,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l2))=P
c=e
goto b
}
func Fn3283(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var R,b,S,T,U,V,W,d,X,x,Y,h,y,z,Z,j int32
var k,aa,e,A,l,B,ab,n,i,o,C,c,ac,D,p,ad int32
var f,ae,q,r,E,F,s,G,t,H,I,J,K,L,g,N int32
var O,af,ag,ah,ai,aj,u,P,ak,al,am,an,ao,v,ap,aq int32
var ar,as,Q,at,au,av,aw,ax,ay,az,w,aA,aB int32
_,_,_,_,_=T,af,ai,ay,aA
R=m.G0
b=R-128
m.G0=b
S=2
*_u16(a,uint32(b)+68)=uint16(S)
*_i32(a,uint32(b)+64)=26254004
T=Fn35527(m,b- -64,l0+4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=int32(*_u8(a,uint32(b)+68))
if V&1!=0{goto e
}
d=Fn35512(m,b,9190804,3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
x=int32(*_u16(a,uint32(d)+4))
if x&1!=0{goto f
}
h=b- -64
y=0
z=3
Z= *_i32(a,uint32(d)+16)
j=base.I32_extend16_s(x)
if j&2!=0{goto g
}
k=Z
h:aa= *_i32(a,uint32(d)+8)
if j<0{goto i
}
e=j>>5
j:A=0
if A<e{goto k
}
l=A
l:B=int32(*_u16(a,uint32(h)+4))
if B&1!=0{g=255
goto b
}
ab= *_i32(a,uint32(h)+8)
n=base.I32_extend16_s(B)
if n<0{goto m
}
i=n>>5
n:if y<i{goto o
}
o=i
p:C=i-o
if z<C{goto q
}
c=C
r:if k==0{goto s
}
ac= *_i32(a,uint32(h)+16)
D=e&(e>>31)<<1
p=k+D
if l<0{goto t
}
f=l
u:ae=base.B2i32(c<f)
q=base.B2i32(f<c)-ae
if c<f{goto v
}
r=f
w:if r<=0{g=q
goto b
}
if n&2!=0{goto x
}
E=ac
y:F=o<<1+E
if F==p{g=q
goto b
}
s=F
G=r+1
t=p
z:H=int32(*_u16(a,uint32(s)))
I=int32(*_u16(a,uint32(t)))
if H==I{goto A
}
g=int32(uint32(H-I)>>15)|1
b:N=base.I32_extend8_s(g)
B:O=N
C:af=Fn35521(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if O==0{goto D
}
v=Fn3116(m,b- -64,l1+4)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if v==0{goto E
}
*_i32(a,uint32(b))=v
as= *_i32(a,uint32(v)+4)
if as&64!=0{goto F
}
Q=262
G: *_i32(a,uint32(b)+8)=Q
at= *(*int32)(unsafe.Add(a,_consts[25]))
au=Fn11548(m,l2,at,1,b,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn13803(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if au!= -1{w=l2
goto c
}
ax= *(*int32)(unsafe.Add(a,_consts[26]))
ay=Fn11970(m,ax,8715293,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
d:w=0
c:aA=Fn35521(m,b- -64)
a=m.M
aB=m.ExcPending
if aB==0{m.G0=b+128
return w
}
a:return 0
e:Fn3102(m,l1,1,9021452)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto d
f:Y=int32(*_u8(a,uint32(b)+68))
O=(Y^ -1)&1
goto C
g:k=d+6
goto h
i:e=aa
goto j
k:l=e
goto l
m:i=ab
goto n
o:o=y
goto p
q:c=z
goto r
s:N=base.I32_extend8_s(base.B2i32(c!=0))
goto B
t:ad=Fn35766(m,p+D)
a=m.M
f=ad
goto u
v:r=c
goto w
x:E=h+6
goto y
A:J=2
K=1
L=G-K
if K<L{s=s+J
G=L
t=t+J
goto z
}
g=q
goto b
D:ah= *(*int32)(unsafe.Add(a,_consts[25]))
ai=Fn11547(m,l2,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
u= *_i32(a,uint32(l2))
P=1
*_i32(a,uint32(u-20))=P
*_u8(a,uint32(u-24))=uint8(P)
ak= *_i32(a,uint32(l0))
al= *_i32(a,uint32(ak)+32)
am=m.T0[al].(func(*base.Module,int32)int32)(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=base.I32_div_s(am,int32(1000))
*_i64(a,uint32(u-16))=base.I64_extend_i32_s(ao)
w=l2
goto c
E:aq= *_i32(a,uint32(l1)+4)
Fn3102(m,l1,aq,9370612)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto d
F:Q=6
goto G
}
func Fn3672(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,p,b,q,r,s,t,u,v,d,h,w,i,x,j,y int32
var z,c,A,B,k,C,D,E,F,l,G,n,H,f,o,e int32
var I,J,K int32
g=0
p=m.G0
b=p-80
m.G0=b
*_i32(a,uint32(b)+72)=g
*_i32(a,uint32(b)+68)=g
q= *_i32(a,uint32(l0)+28)
r= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(b)+20)=r
*_i32(a,uint32(b+32))=b+68
*_i32(a,uint32(b+36))=b+60
*_i32(a,uint32(b)+16)=b+76
*_i32(a,uint32(b)+24)=b+72
*_i32(a,uint32(b)+28)=b- -64
s=Fn11538(m,q,9600543,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto b
}
u= *_i32(a,uint32(b)+76)
v= *_i32(a,uint32(u))
d= *_i32(a,uint32(v-24))
if d==0{goto d
}
i= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+56)=i
x= *_i32(a,uint32(b)+60)
if i!=0{goto e
}
j=0
f: *_i32(a,uint32(b)+52)=j
y= *_i32(a,uint32(b)+72)
z=m.G0
c=z-16
m.G0=c
A=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if A&1!=0{goto g
}
h:k=Fn35934(m,d,y,b+52,0,c+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if k!=0{e=k
goto c
}
D= *_i32(a,uint32(c)+12)
E=Fn35910(m,d,D,0,c+8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!= -1{goto i
}
j:G= *_i32(a,uint32(d)+4)
e=G
c:m.G0=c+16
if e!=0{goto k
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+80
return
a:return
d:h=0
Fn13876(m,h,9048938,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
e:j=x
goto f
g:Fn36001(m,1,9732213,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto h
l: *_i32(a,uint32(c)+4)=0
n=Fn35914(m,d,l,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f= *_i32(a,uint32(c)+4)
if f==0{e=n
goto c
}
if f!=0{goto m
}
n:e=n
goto c
i:l= *_i32(a,uint32(c)+8)
if l!=0{goto l
}
goto j
m:o= *_i32(a,uint32(f)+4)
if o!=0{goto o
}
p:Fn38023(m,f)
a=m.M
goto n
o:Fn38023(m,o)
a=m.M
goto p
k:I=Fn35913(m,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b))=I
Fn10898(m,0,2,8623831,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3820(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,v,w,d,x,y,o,z,A,B,C,D,E,F,G,e int32
var H,I,J,K,L,N,f,p,O,P,q,g,Q,R,S,T int32
var r,U,h,V,W,i,s,X,Y,j,k,l,Z,t,aa,u int32
var n,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,b int32
_,_=C,am
c= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(v)+4)
d=Fn3779(m,w,12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if d==0{goto f
}
o=Fn3862(m,l0,l1,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+164)=o
if o!=0{goto g
}
E= *_i32(a,uint32(c)+4)
F= *_i32(a,uint32(E)+4)
*_i32(a,uint32(F)+28)=d
*_i32(a,uint32(d)+8)=0
d:G= *_i32(a,uint32(l0)+164)
if G!=0{goto h
}
*_i32(a,uint32(c))=0
q= *_i32(a,uint32(c)+4)
g=Fn3864(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if g==0{goto i
}
r= *_i32(a,uint32(g)+56)
if r==10{goto j
}
i=g
s=r
k:if s!=1{goto c
}
X= *_i32(a,uint32(i)+16)
if X!=2{goto c
}
Y= *_i32(a,uint32(i)+12)
j=Y
k=21370736
l=1
l:Z=int32(*_u8(a,uint32(j)))
t=int32(*_u8(a,uint32(Z)+uint32(_consts[29])))
aa=int32(*_u8(a,uint32(k)))
u=int32(*_u8(a,uint32(aa)+uint32(_consts[29])))
if t!=u{goto m
}
n=1
if l!=0{j=j+n
k=k+n
l=l-n
goto l
}
m:if base.B2i32(t==u)==0{goto c
}
ab= *_i32(a,uint32(l0))
Fn3908(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i64(a,uint32(c))=0
ad=Fn3864(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto n
}
ag=Fn3868(m,l0,21370740,2685,q,24)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto o
}
ap= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(ap)+4)=2683
b=1
b:return b
a:return 0
f:y=0
*_u8(a,uint32(l0)+160)=uint8(y)
*_i32(a,uint32(l0)+164)=2
goto d
g:A= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(A)+4)
C=Fn3782(m,B,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto d
h: *_i64(a,uint32(c))=0
e=Fn3864(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if e==0{goto p
}
J= *_i32(a,uint32(e)+56)
if J==28{goto e
}
K=Fn3910(m,l0,e,8549858)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto e
}
N=0
*_u8(a,uint32(l0)+160)=uint8(N)
*_i32(a,uint32(l0)+164)=2
b=1
goto b
p:I=0
*_u8(a,uint32(l0)+160)=uint8(I)
*_i32(a,uint32(l0)+164)=2
b=1
goto b
e:f= *_i32(a,uint32(l0)+20)
p=1
*_u8(a,uint32(f)+51)=uint8(p)
O= *_i32(a,uint32(f)+28)
P= *_i32(a,uint32(O))
*_i32(a,uint32(f)+4)=P
b=p
goto b
i:R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R)+52)
T=0
*_u8(a,uint32(l0)+160)=uint8(T)
*_i32(a,uint32(l0)+164)=S
b=1
goto b
q:ar= *_i32(a,uint32(l0))
as= *_i32(a,uint32(ar)+52)
at=0
*_u8(a,uint32(l0)+160)=uint8(at)
*_i32(a,uint32(l0)+164)=as
b=1
goto b
c:aq= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(aq)+4)=2682
b=1
goto b
j:Fn3865(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
h=Fn3864(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if h==0{goto q
}
W= *_i32(a,uint32(h)+56)
i=h
s=W
goto k
n:af=0
*_u8(a,uint32(l0)+160)=uint8(af)
*_i32(a,uint32(l0)+164)=2
b=1
goto b
o:ai= *_i32(a,uint32(l0)+8)
aj= *_i32(a,uint32(ai)+4)
ak= *_i32(a,uint32(q)+4)
al= *_i32(a,uint32(ak)+28)
am=Fn3782(m,aj,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=0
*_u8(a,uint32(l0)+160)=uint8(ao)
*_i32(a,uint32(l0)+164)=2
b=1
goto b
}
func Fn4378(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var L,b,N,O,P,Q,R,S,T,U,V,p,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,q,aj,ak,al,am,r,an int32
var ao,ap,g,d,s,f,t,u,c,aq,ar,v,as,w,at,k int32
var x,h,au,av,y,z,A,B,aw,ax,ay,az,C,aA,aB,aC int32
var aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS int32
var aT,aU,aV int32
var e,l,aW,D,n,E,F,G,i,H,I,J,j,o,K,aX int64
var aY int64
L=m.G0
b=L-128
m.G0=b
N= *_i32(a,uint32(l1))
O= *_i32(a,uint32(l1)+4)
P=Fn9718(m,N,O,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto b
}
R=Fn9718(m,9362624,1,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto b
}
T= *_i32(a,uint32(l1)+12)
if T!=0{goto g
}
ay=int32(*_u8(a,uint32(l1)+64))
if ay!=0{goto c
}
az= *_i32(a,uint32(l1)+56)
if uint32(az)<2{goto c
}
C= *_i32(a,uint32(l1)+52)
aA=int32(*_u8(a,uint32(C)))
if aA!=47{goto c
}
aB=int32(*_u8(a,uint32(C)+1))
if aB!=47{goto c
}
aC=Fn9718(m,9490443,2,l2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto b
}
c:aE= *_i32(a,uint32(l1)+52)
aF= *_i32(a,uint32(l1)+56)
aG=Fn9718(m,aE,aF,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{goto b
}
aI= *_i32(a,uint32(l1)+68)
if aI!=0{goto h
}
d:if l3!=0{goto b
}
aP= *_i32(a,uint32(l1)+76)
if aP==0{goto b
}
aQ=Fn9718(m,9582957,1,l2)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto b
}
aS= *_i32(a,uint32(l1)+76)
aT= *_i32(a,uint32(l1)+80)
aU=Fn9718(m,aS,aT,l2)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{}
b:m.G0=b+128
return
a:return
g:U=Fn9718(m,9440391,2,l2)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto b
}
p= *_i32(a,uint32(l1)+36)
if p==0{goto i
}
j:X= *_i32(a,uint32(l1)+32)
Y=Fn9718(m,X,p,l2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto b
}
aa= *_i32(a,uint32(l1)+44)
if aa!=0{goto k
}
l:ah=Fn9718(m,9332731,1,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto b
}
m:q=l1+12
if l0!=0{goto n
}
al=Fn4380(m,q,l2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
r=al
o:if r!=0{goto b
}
an=int32(*_u8(a,uint32(l1)+50))
if an!=1{goto c
}
ao=Fn9718(m,9362624,1,l2)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{goto b
}
e=int64(*_u16(a,uint32(l1)+48))
g=128
if e!=0{goto p
}
as=48
*_u8(a,uint32(b))=uint8(as)
B=1
q:aw=Fn9718(m,b,B,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{goto c
}
goto b
i:W= *_i32(a,uint32(l1)+44)
if W==0{goto m
}
goto j
k:ab=Fn9718(m,9362624,1,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto b
}
ad= *_i32(a,uint32(l1)+40)
ae= *_i32(a,uint32(l1)+44)
af=Fn9718(m,ad,ae,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto b
}
goto l
n:aj=Fn4379(m,l0,q,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
r=aj
goto o
e:B=A
goto q
f:if c!=d+v{goto r
}
s:A=c
goto e
t:w=c-1
H=10
I=base.I64_div_u_s(i,H)
at=int32(*_u8(a,uint32(base.I32_wrap_i64(i-I*H))+uint32(_consts[30])))
*_u8(a,uint32(b+w))=uint8(at)
k=w
J=I
goto f
p:d=base.I32_wrap_i64(int64(uint64(e)>>63))
s=d
l=e
u:f=s+1
aW=base.I64_div_s(l,int64(10))
if 19<=uint64(l+9){s=f
l=aW
goto u
}
D=e>>63
n=e^D-D
if uint32(g)<uint32(f){goto v
}
c=f
i=n
w:if e<0{goto x
}
y:ar=0
*_u8(a,uint32(b+c))=uint8(ar)
if c==d{A=d
goto e
}
v=1
if(c-d)&v!=0{goto t
}
k=c
J=i
goto f
v:if g!=f{goto z
}
G=n
A:c=g
i=G
goto w
z:E=n
t=g
B:F=base.I64_div_u_s(E,int64(10))
u=t+1
if f!=u{E=F
t=u
goto B
}
G=F
goto A
x:aq=45
*_u8(a,uint32(b))=uint8(aq)
goto y
r:j=J
x=d-k
h=b+k-2
C:o=10
K=base.I64_div_u_s(j,o)
aX=base.I64_rem_u_s(K,o)
au=int32(*_u8(a,uint32(base.I32_wrap_i64(aX))+uint32(_consts[30])))
*_u8(a,uint32(h))=uint8(au)
av=int32(*_u8(a,uint32(base.I32_wrap_i64(j-K*o))+uint32(_consts[30])))
*_u8(a,uint32(h+1))=uint8(av)
y=2
aY=base.I64_div_u_s(j,int64(100))
z=x+y
if z!=0{j=aY
x=z
h=h-y
goto C
}
goto s
h:aJ=Fn9718(m,9335841,1,l2)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{goto b
}
aL= *_i32(a,uint32(l1)+68)
aM= *_i32(a,uint32(l1)+72)
aN=Fn9718(m,aL,aM,l2)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{goto b
}
goto d
goto d
}
func Fn4630(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,z,A,d,k,l,B,C,c,D,E,n,F,e,o,G int32
var g,p,q,h,H,I,J,K,r,L,N,O,P,f,i,s int32
var t,u,v,j,w,Q,R,S,T,x,U,V,W,X,b int32
y=m.G0
z=m.G4
if y-z<65536{goto e
}
A=m.G0
d=A-256
m.G0=d
k= *_i32(a,uint32(l1)+24)
l= *_i32(a,uint32(l1)+16)
if uint32(l0)<=127{goto f
}
c= -1
D=m.T0[l].(func(*base.Module,int32,int32)int32)(m,38,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D<0{b=c
goto b
}
n= *(*int32)(unsafe.Add(a,_consts[31]))
if n==0{goto c
}
F= *(*int32)(unsafe.Add(a,_consts[32]))
if F!=l0{goto g
}
g=n
h:p=int32(*_u8(a,uint32(g)))
if p==0{goto d
}
q=p
h=g+1
i:H= *_i32(a,uint32(l1)+24)
I= *_i32(a,uint32(l1)+16)
J=m.T0[I].(func(*base.Module,int32,int32)int32)(m,base.I32_extend8_s(q),H)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<0{b=c
goto b
}
r=int32(*_u8(a,uint32(h)))
if r!=0{q=r
h=h+1
goto i
}
d:U= *_i32(a,uint32(l1)+24)
V= *_i32(a,uint32(l1)+16)
W=m.T0[V].(func(*base.Module,int32,int32)int32)(m,59,U)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W<0{b=c
goto b
}
j:b=0
b:m.G0=d+256
return b
e:base.Wasm_trap_unreachable()
for{}
f:B=m.T0[l].(func(*base.Module,int32,int32)int32)(m,l0,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 0<=B{goto j
}
b= -1
goto b
a:return 0
c:L= *_i32(a,uint32(l1)+24)
N= *_i32(a,uint32(l1)+16)
O=m.T0[N].(func(*base.Module,int32,int32)int32)(m,35,L)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O<0{b=c
goto b
}
*_i32(a,uint32(d)+252)=0
f=l0
i=d+256
k:s=10
t=base.I32_div_u_s(f,s)
u=int32(*_i8(a,uint32(f-t*s)+uint32(_consts[30])))
*_i32(a,uint32(i-8))=u
v=i-4
if 9<uint32(f){f=t
i=v
goto k
}
j=v
w=u
l:Q= *_i32(a,uint32(l1)+24)
R= *_i32(a,uint32(l1)+16)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,w,Q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S<0{b=c
goto b
}
x= *_i32(a,uint32(j))
if x!=0{j=j+4
w=x
goto l
}
goto d
g:e=22570812
m:o= *_i32(a,uint32(e-4))
if o==0{goto c
}
G= *_i32(a,uint32(e))
if l0!=G{e=e+8
goto m
}
g=o
goto h
}
func Fn4833(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var C,b,p,D,q,c,E,r,h,F,s,i,t,d,e,u int32
var G,H,v,j,w,k,f,I,J,K,L,N,g,O,P,l int32
var Q,R,x,S,T,U,n,V,W,y,X,Y,Z,aa,ab,ac int32
var z,ad,A,ae int32
var B,af,ag,o,ah,ai int64
var aj float64
_,_=O,af
C=m.G0
b=C-48
m.G0=b
if l0!=0{goto i
}
p=0
j:if l0!=0{goto k
}
q=0
l: *_i32(a,uint32(b)+20)=q&65535
*_i32(a,uint32(b)+16)=p
c=Fn13852(m,0,9094969,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
r= *_i32(a,uint32(l5))
B= *_i64(a,uint32(c)+8)
if B==0{goto m
}
o=B
n:h= *_i32(a,uint32(r)+16)
F= *_i32(a,uint32(r)+12)
s= *_i32(a,uint32(h+(F|base.I32_wrap_i64(o))<<2))
if s== -1{goto o
}
i=s+h
t= *_i32(a,uint32(i)+24)
if t==c{k=i
goto f
}
d=i
e=t
p:ah= *_i64(a,uint32(d)+16)
if ah!=o{goto b
}
if e==0{goto b
}
u= *_i32(a,uint32(e)+16)
G= *_i32(a,uint32(c)+16)
if u!=G{goto b
}
H=Fn37983(m,e+20,c+20,u)
a=m.M
if H==0{k=d
goto f
}
b:v= *_i32(a,uint32(d)+12)
if v== -1{goto q
}
j=v+h
w= *_i32(a,uint32(j)+24)
if w!=c{d=j
e=w
goto p
}
k=j
f:f=k
g:if f==0{goto r
}
g=f
s: *_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l4
O=Fn13850(m,b+44,0,8605243,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[33]))=0
l= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+24)=l
ai=Fn37979(m,l,b+24,10)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[33]))
if R!=0{goto c
}
x= *_i32(a,uint32(b)+24)
if l==x{goto c
}
S=int32(*_u8(a,uint32(x)))
if S!=0{goto c
}
T=Fn37997(m,l1)
a=m.M
Fn11550(m,g,l1,T,ai)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
h:ab= *_i32(a,uint32(b)+44)
Fn11415(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
z= *_i32(a,uint32(c)+4)
if z&64!=0{goto d
}
ad= *_i32(a,uint32(c))
A=ad-1
*_i32(a,uint32(c))=A
if A!=0{goto d
}
if z&128!=0{goto t
}
Fn11415(m,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d:m.G0=b+48
return 0
i:p=l0+16540
goto j
k:D=int32(*_u16(a,uint32(l0)+16))
q=D
goto l
a:return 0
m:af=Fn13772(m,c)
a=m.M
ag= *_i64(a,uint32(c)+8)
o=ag
goto n
o:f=0
goto g
q:f=0
goto g
r:I=Fn13254(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+32)=775
*_i32(a,uint32(b)+24)=I
K= *_i32(a,uint32(l5))
L=Fn13284(m,K,c,b+24)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=L
goto s
c:n= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+24)=n
*(*int32)(unsafe.Add(a,_consts[33]))=0
aj=Fn38019(m,n,b+24)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[33]))
if W!=0{goto e
}
y= *_i32(a,uint32(b)+24)
if n==y{goto e
}
X=int32(*_u8(a,uint32(y)))
if X!=0{goto e
}
Y=Fn37997(m,l1)
a=m.M
Fn11553(m,g,l1,Y,aj)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto h
e:Fn11556(m,g,l1,l2,l3,l4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto h
t:Fn38023(m,c)
a=m.M
goto d
}
func Fn5038(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,u,v,w,l,x,y,z,c,e,A,B,C,D,E int32
var F,G,f,H,I,J,K,L,N,O,P,n,o,p,g,h int32
var d,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,q,i,r int32
var j,s,k int32
var ac int64
_=X
t=m.G0
b=t-80
m.G0=b
u= *_i32(a,uint32(l0)+28)
v=int32(*_u8(a,uint32(l0)+24))
w= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+52)=w
*_i32(a,uint32(b)+48)=b+76
if v==8{goto c
}
l=0
d:x=Fn11539(m,u,l,9242667,b+48)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto b
}
z= *_i32(a,uint32(b)+76)
c= *_i32(a,uint32(z))
e= *_i32(a,uint32(c-8))
if e==0{goto e
}
D= *_i32(a,uint32(e)+8)
if uint32(D)<=1{goto f
}
f= *_i32(a,uint32(e))
H= *_i32(a,uint32(f))
if H==0{goto g
}
L=Fn13254(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=L
O= *_i32(a,uint32(f))
P= *_i32(a,uint32(O))
n= *_i32(a,uint32(P)+136)
o=b+72
if o!=0{goto h
}
p=n+548
i:g= *_i32(a,uint32(n+524))
*_i32(a,uint32(p))=g
if g!=0{goto j
}
h=0
k:if h==0{goto b
}
d=h
l:Q=Fn13254(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+64)=775
*_i32(a,uint32(b)+56)=Q
ac=int64(*_u32(a,uint32(d)+12))
Fn11550(m,b+56,8699358,5,ac)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn11555(m,b+56,8891539,8,d+4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(d))
Fn11555(m,b+56,8649546,5,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l1))
X=Fn13301(m,W,b+56)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(f))
aa= *_i32(a,uint32(Z))
ab= *_i32(a,uint32(aa)+136)
q=b+72
if q!=0{goto m
}
i=ab+548
n:r= *_i32(a,uint32(i))
if r==0{goto o
}
j= *_i32(a,uint32(r))
*_i32(a,uint32(i))=j
if j!=0{goto p
}
s=0
q:k=s
r:if k!=0{d=k
goto l
}
b:m.G0=b+80
return
c:l=l0+16
goto d
a:return
e:A= *_i32(a,uint32(c)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b))=B
Fn13876(m,0,9048228,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
f:E= *_i32(a,uint32(c)+16)
F= *_i32(a,uint32(E)+4)
*_i32(a,uint32(b)+16)=F
Fn13876(m,0,9022407,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
g:I= *_i32(a,uint32(c)+16)
J= *_i32(a,uint32(I)+4)
*_i32(a,uint32(b)+32)=J
Fn13876(m,0,9022407,b+32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
h:p=o
goto i
j:h=g+8
goto k
m:i=q
goto n
o:k=0
goto r
p:s=j+8
goto q
}
func Fn5235(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,A,b,h,o,i,j,p,q,k,B,r,C,D,E,s int32
var F,G,t,u,e,v,f,g,H,I,J,K,L,w,x,l int32
var y,z,N,n,O,P,Q,R,c int32
var S int64
_,_=D,F
d=0
A=m.G0
b=A-352
m.G0=b
h=d
o=d
i=d
j=d
p= -1
d:if p!=1{goto e
}
e=h
v=o
f=i
g=j
f:if v!=0{goto g
}
H= *_i32(a,uint32(e))
*_i32(a,uint32(b)+340)=f
*_i32(a,uint32(b)+344)=g
*_i32(a,uint32(b)+348)=e
I= *_i32(a,uint32(H)+12)
J=m.T0[I].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,e,l0,2,b+192,0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[35]))=f
*(*int32)(unsafe.Add(a,_consts[36]))=g
if J!=0{c= -1
goto a
}
base.MemoryCopy(m,l1,b+192,int32(144))
h:c=0
a:m.G0=b+352
return c
g: *(*int32)(unsafe.Add(a,_consts[35]))=f
*(*int32)(unsafe.Add(a,_consts[36]))=g
c= -1
goto a
b:L=int32(m.ExcTag)
S=int64(m.ExcVals[0])
m.ExcPending=0
if L==0{goto i
}
m.ExcPending=1
j:return 0
e:q= -1
if l0==0{c=q
goto a
}
*_i32(a,uint32(b)+344)=j
*_i32(a,uint32(b)+340)=i
*_i32(a,uint32(b)+348)=h
k=Fn11236(m,l0,0,64)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if k==0{c=q
goto a
}
r= *_i32(a,uint32(k))
if r!=0{goto k
}
l: *_i64(a,uint32(l1)+88)=1
goto h
m:D=28089332
E= *(*int32)(unsafe.Add(a,_consts[36]))
s=0
*(*int32)(unsafe.Add(a,_consts[36]))=s
F=28089328
G= *(*int32)(unsafe.Add(a,_consts[35]))
*(*int32)(unsafe.Add(a,_consts[35]))=b+16
t=b+16
u=b+12
if u==0{goto n
}
*_i32(a,uint32(t)+4)=1
*_i32(a,uint32(t))=u
e=k
v=s
f=G
g=E
goto f
k:C= *_i32(a,uint32(r)+12)
if C!=0{goto m
}
goto l
n:base.Wasm_trap_unreachable()
for{}
i:w=int32(S)
m.G0=b
x= *_i32(a,uint32(w+4))
l= *_i32(a,uint32(w))
y=b+12
z= *_i32(a,uint32(l)+4)
if z==0{goto c
}
if y==0{goto c
}
N= *_i32(a,uint32(l))
if N==y{goto o
}
n=0
p:if n!=0{goto q
}
Fn14365(m,l,x)
a=m.M
R=m.ExcPending
if R!=0{goto j
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
o:n=z
goto p
q:O= *_i32(a,uint32(b)+348)
P= *_i32(a,uint32(b)+344)
Q= *_i32(a,uint32(b)+340)
h=O
o=x
i=Q
j=P
p=n
goto d
}
func Fn5262(m*base.Module,l0 int32)int32{a:=m.M
var e,b,o,H,I,J,K,L,N,O,p,q,r,s,t,P int32
var Q,R,S,T,U,V,f,W,u,v,d,g,X,h,i,j int32
var w,x,y,k,z,l,A,B,C,Y,D,Z,c int32
var E,F,G,n,aa int64
e=m.G0
b=e+ -64
m.G0=b
o= *(*int32)(unsafe.Add(a,_consts[37]))
H= *_i32(a,uint32(o)+152)
if uint32(H)<=uint32(l0){goto g
}
h:J=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if J==0{goto i
}
j:F= *_i64(a,uint32(l0)+8)
if F==0{goto k
}
n=F
l:f= *(*int32)(unsafe.Add(a,_consts[37]))
W= *_i32(a,uint32(f)+144)
u= *_i32(a,uint32(f+W&base.I32_wrap_i64(n))+168)
if u==0{c=l0
goto a
}
v=u
m:d=f+144+v<<3
aa= *_i64(a,uint32(d)+8)
if aa!=n{goto d
}
g= *_i32(a,uint32(d)+16)
X= *_i32(a,uint32(l0)+16)
if g!=X{goto d
}
h=0
if g==h{l=h
goto e
}
i=d+20
j=l0+20
w=g
n:x=int32(*_u8(a,uint32(i)))
y=int32(*_u8(a,uint32(j)))
if x==y{goto o
}
l=x-y
e:if l==0{B=d
goto f
}
d:A= *_i32(a,uint32(d-4))
if A!=0{v=A
goto m
}
c=l0
a:m.G0=b- -64
return c
f:C= *_i32(a,uint32(l0)+4)
if C&64!=0{goto b
}
Y= *_i32(a,uint32(l0))
D=Y-1
*_i32(a,uint32(l0))=D
if D!=0{goto b
}
if C&128!=0{goto p
}
Fn11415(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
b:c=B
goto a
q:if l0!=0{B=l0
goto f
}
c=0
goto a
g:I= *_i32(a,uint32(o)+156)
if uint32(l0)<uint32(I){goto q
}
goto h
i:K=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if K!=1{c=l0
goto a
}
E=1
*_i64(a,uint32(b)+48)=E
*_i64(a,uint32(b)+40)=E
*_i32(a,uint32(b)+16)=e+ -32
*_i32(a,uint32(b)+32)=0
L= *(*int32)(unsafe.Add(a,_consts[40]))
N=Fn14043(m,L,8,e+-48)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
if N== -1{goto r
}
U=1
*(*uint8)(unsafe.Add(a,_consts[38]))=uint8(U)
goto j
c:return 0
r:p= *(*int32)(unsafe.Add(a,_consts[33]))
q= *(*int32)(unsafe.Add(a,_consts[41]))
if q==0{goto s
}
s=q
t:if uint32(p)<=76{goto u
}
t=0
v:P=int32(*_u16(a,uint32(t<<1)+uint32(_consts[42])))
Q= *_i32(a,uint32(s)+20)
R=Fn37851(m,P+26781896,Q)
a=m.M
*_i32(a,uint32(b))=R
S= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(b)+4)=S
Fn5134(m,4,9537038,b)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
c=l0
goto a
s:r=28255024
*(*int32)(unsafe.Add(a,_consts[41]))=r
s=r
goto t
u:t=p
goto v
k:V= *_i32(a,uint32(l0)+16)
G=Fn13773(m,l0+20,V)
a=m.M
*_i64(a,uint32(l0)+8)=G
n=G
goto l
o:k=1
z=w-k
if z!=0{i=i+k
j=j+k
w=z
goto n
}
l=h
goto e
p:Fn38023(m,l0)
a=m.M
goto b
}
func Fn5325(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var L,N,O,b,P,Q,R,S,s,t,u,h,d,v,T,U int32
var V,i,w,c,x,e,y,W,X,z,Y,A,Z,B,C,f int32
var aa,D,j,k,ab,ac,ad,ae,af,E,l,n,ag,F,o,ah int32
var p,G,H,ai,I,q,J,aj,ak,al,K,am int32
var r,an,g,ao,ap,aq int64
_=ac
L=m.G0
N=m.G4
if L-N<65536{goto h
}
O=m.G0
b=O-32
m.G0=b
P=int32(*_u8(a,uint32(l1)+4))
if P&64!=0{goto c
}
Q= *_i32(a,uint32(l1)+64)
R= *_i32(a,uint32(l1)+68)
r=0
*_i64(a,uint32(b)+24)=r
*_i64(a,uint32(b)+16)=r
*_i64(a,uint32(b)+8)=r
Fn11337(m,l0,l1,0,b+8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
s= *_i32(a,uint32(b)+8)
if s==0{goto d
}
t= *_i32(a,uint32(b)+16)
u=s
h=t
d=t
v=0
i:T= *_i32(a,uint32(d)+4)
if T<0{goto j
}
p=u
G=h
k:H=v+1
if uint32(H)<uint32(p){u=p
h=G
d=d+56
v=H
goto i
}
d:ai= *_i32(a,uint32(l1)+120)
if ai==0{goto c
}
I=0
q=I
J=I
l:aj= *_i32(a,uint32(l1)+128)
ak= *_i32(a,uint32(aj+q))
Fn5325(m,l0,ak,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
K=J+1
am= *_i32(a,uint32(l1)+120)
if uint32(K)<uint32(am){q=q+4
J=K
goto l
}
c:m.G0=b+32
return
h:base.Wasm_trap_unreachable()
for{}
a:return
j:U= *_i32(a,uint32(l1)+68)
V= *_i32(a,uint32(d)+8)
i=U+V*28
w= *_i32(a,uint32(d)+12)
if w!=0{goto m
}
F=i
o=h
n:if base.B2i32(o==d)&base.B2i32(F==R+Q*28)!=0{goto d
}
ah= *_i32(a,uint32(b)+8)
p=ah
G=o
goto k
m:c=i
o:x=int32(*_u8(a,uint32(c)+24))
an= *_i64(a,uint32(int32(uint32(x)>>3)&24)+uint32(_consts[43]))
if base.I32_wrap_i64(int64(uint64(an)>>(uint(base.I64_extend_i32_u(x))%64)))&1!=0{l=c
goto e
}
e= *_i32(a,uint32(l2))
g=int64(*_u32(a,uint32(c)+20))
y=0
W=int32(*_u8(a,uint32(e)+8))
if W&4!=0{goto p
}
A= *_i32(a,uint32(e)+16)
Z= *_i32(a,uint32(e)+12)
B= *_i32(a,uint32(A+(Z|base.I32_wrap_i64(g))<<2))
if B== -1{j=y
goto b
}
C=B
q:f=C+A
ap= *_i64(a,uint32(f)+16)
if ap!=g{goto f
}
aa= *_i32(a,uint32(f)+24)
if aa!=0{goto f
}
k=f
g:if k==0{goto r
}
s:ae=int32(*_u8(a,uint32(c)+24))
if ae!=68{l=c
goto e
}
af=int32(*_u8(a,uint32(c)+52))
if af==60{goto t
}
E=0
u:l=c+E
e:n=l+28
if uint32(n)<uint32(i+w*28){c=n
goto o
}
ag= *_i32(a,uint32(b)+16)
F=n
o=ag
goto n
b:k=j
goto g
p:ao=int64(*_u32(a,uint32(e)+20))
if uint64(g)<uint64(ao){goto v
}
w:k=0
goto g
v:X= *_i32(a,uint32(e)+16)
z=X+base.I32_wrap_i64(g)<<4
Y=int32(*_u8(a,uint32(z)+8))
if Y!=0{j=z
goto b
}
goto w
x:j=y
goto b
f:D= *_i32(a,uint32(f)+12)
if D!= -1{C=D
goto q
}
goto x
r:ab= *_i32(a,uint32(l2))
aq=int64(*_u32(a,uint32(c)+20))
ac=Fn13297(m,ab,aq,27990936)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto s
t:E=28
goto u
}
func Fn5457(m*base.Module,l0 int32)int32{a:=m.M
var s,t,u,b,v,d,w,x,h,y,e,i,z,f,A,j int32
var B,k,C,D,l,E,F,G,g,H,I,J,K,L,N,n int32
var O,o,P,Q,R,S,p,T,U,V,W,X,Y,Z,aa,ab int32
var q,r,ac,ad,ae,af,ag,ah,ai,aj,ak,c,al int32
_=I
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
m.G0=u-32
b= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(b))
d= *_i32(a,uint32(b)+4)
if d!=0{goto e
}
f:K=int32(*_u8(a,uint32(b)+44))
L=K&253
*_u8(a,uint32(b)+44)=uint8(L)
N= *_i32(a,uint32(b)+28)
if N!=0{goto g
}
ab= *_i32(a,uint32(v))
q= *_i32(a,uint32(ab))
r= *_i32(a,uint32(l0)+84)
ac= *_i32(a,uint32(r)+16)
ad= *_i32(a,uint32(q)+864)
ae= *_i32(a,uint32(ad)+12)
af=m.T0[ae].(func(*base.Module,int32,int32,int32)int32)(m,q,r+20,ac)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto h
}
aj=Fn5459(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c=aj
b:al=m.G0
m.G0=al+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:w= *_i32(a,uint32(b)+40)
if w!=0{goto i
}
g=d
j:H= *_i32(a,uint32(g)+108)
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,g,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto f
i:x= *_i32(a,uint32(d)+60)
h=m.T0[x].(func(*base.Module,int32)int32)(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if h!=0{goto k
}
l:E= *_i32(a,uint32(b)+40)
Fn11415(m,E)
a=m.M
F=m.ExcPending
if F==0{*_i32(a,uint32(b)+40)=0
G= *_i32(a,uint32(b)+4)
g=G
goto j
}
a:return 0
k:e=0
i=h
m:z= *_i32(a,uint32(b)+40)
f=z+e
A=int32(*_u8(a,uint32(f+9)))
if A==0{goto c
}
j= *_i32(a,uint32(f))
B= *_i32(a,uint32(j))
k=B-1
*_i32(a,uint32(j))=k
if k!=0{goto c
}
C= *_i32(a,uint32(f))
Fn13802(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:l=i-1
if l!=0{e=e+16
i=l
goto m
}
goto l
g:n= *_i32(a,uint32(l0)+16)
if n!=0{goto n
}
o=0
o:P= *_i32(a,uint32(b)+32)
if uint32(o)<uint32(P){goto p
}
S= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(S)+28)
T= *_i32(a,uint32(p)+4)
U= *_i32(a,uint32(T)+8)
V=m.T0[U].(func(*base.Module,int32)int32)(m,p)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto q
}
Z=Fn5458(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=Z
goto b
n:O= *_i32(a,uint32(n)+24)
o=O
goto o
p:Q=int32(*(*uint16)(unsafe.Add(a,_consts[44])))
*_u16(a,uint32(l0)+12)=uint16(Q)
R= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(l0)+8)=R
c=0
goto b
q:X= *_i32(a,uint32(l0)+64)
Fn5440(m,X,l0,9121488,293)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c=0
goto b
h:ah= *_i32(a,uint32(l0)+64)
Fn5440(m,ah,l0,9121488,327)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c=0
goto b
}
func Fn5616(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,G,u,v,H,d,I int64
var J,b,l,K,e,L,f,c,N,O,g,P,w,Q,n,o int32
var x,y,z,h,A,i,B,R,p,S,C,q,D,E,T,U int32
var V,W,X,j,r,Y,Z,aa,F,ab,k,ac,ad int32
s=0
J=m.G0
b=J-16
m.G0=b
*_i64(a,uint32(b)+8)=s
*_i64(a,uint32(b))=2
l= *_i32(a,uint32(l0)+28)
if uint32(l-4)<=4294967292{goto g
}
f=l0+48
c= *(*int32)(unsafe.Add(a,_consts[46]))
N=int32(*_u8(a,uint32(l0)+56))
if N==8{goto h
}
p=c
i:if p!=0{goto j
}
Fn11503(m,9,1,0,18,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:m.G0=b+16
return
g:Fn11502(m,1,3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
L=m.ExcPending
if L==0{goto b
}
a:return
c:I= *_i64(a,uint32(b)+8)
ac=Fn5617(m,l1,f,I,k,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto b
f:if l!=3{k=j
d=t
goto c
}
r=l0+80
Y=int32(*_u8(a,uint32(l0)+88))
if Y==4{goto k
}
Z=Fn11526(m,r,b,3)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto l
}
H= *_i64(a,uint32(b))
k=j
d=H
goto c
j:W= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,W+20,0,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
d:C=1
t=2
if l==C{k=C
d=t
goto c
}
q=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D!=4{goto m
}
G= *_i64(a,uint32(q))
u=G
E=0
n: *_i64(a,uint32(b)+8)=u
j=E
goto f
h:if c==0{goto d
}
O= *_i32(a,uint32(f))
g= *_i32(a,uint32(O)+16)
if g==c{goto d
}
P=int32(*_u8(a,uint32(c)+16))
if P&1!=0{goto o
}
z=g
p:h= *_i32(a,uint32(z)+8)
A=base.B2i32(h==c)
if h==c{i=A
goto e
}
if h!=0{z=h
goto p
}
i=A
e:B=i
q:if B!=0{goto d
}
R= *(*int32)(unsafe.Add(a,_consts[46]))
p=R
goto i
o:w= *_i32(a,uint32(g)+312)
if w==0{goto r
}
Q= *_i32(a,uint32(g)+328)
n=Q
o=w-1
s:x= *_i32(a,uint32(n))
y=base.B2i32(x==c)
if x==c{i=y
goto e
}
if o!=0{n=n+4
o=o-1
goto s
}
i=y
goto e
r:B=0
goto q
t:T=Fn11526(m,q,b+8,2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{j=0
goto f
}
Fn11503(m,9,2,0,1,q)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
m:if D!=1{goto t
}
u=s
E=1
goto n
k:v= *_i64(a,uint32(r))
*_i64(a,uint32(b))=v
k=j
d=v
goto c
l:F=0
Fn11503(m,9,3,F,F,r)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
goto b
}
func Fn5619(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,G,u,v,H,d,I int64
var J,b,l,K,e,L,f,c,N,O,g,P,w,Q,n,o int32
var x,y,z,h,A,i,B,R,p,S,C,q,D,E,T,U int32
var V,W,X,j,r,Y,Z,aa,F,ab,k,ac,ad int32
s=0
J=m.G0
b=J-16
m.G0=b
*_i64(a,uint32(b)+8)=s
*_i64(a,uint32(b))=3
l= *_i32(a,uint32(l0)+28)
if uint32(l-4)<=4294967292{goto g
}
f=l0+48
c= *(*int32)(unsafe.Add(a,_consts[46]))
N=int32(*_u8(a,uint32(l0)+56))
if N==8{goto h
}
p=c
i:if p!=0{goto j
}
Fn11503(m,9,1,0,18,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:m.G0=b+16
return
g:Fn11502(m,1,3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
L=m.ExcPending
if L==0{goto b
}
a:return
c:I= *_i64(a,uint32(b)+8)
ac=Fn5617(m,l1,f,I,k,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto b
f:if l!=3{k=j
d=t
goto c
}
r=l0+80
Y=int32(*_u8(a,uint32(l0)+88))
if Y==4{goto k
}
Z=Fn11526(m,r,b,3)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto l
}
H= *_i64(a,uint32(b))
k=j
d=H
goto c
j:W= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,W+20,0,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
d:C=1
t=3
if l==C{k=C
d=t
goto c
}
q=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D!=4{goto m
}
G= *_i64(a,uint32(q))
u=G
E=0
n: *_i64(a,uint32(b)+8)=u
j=E
goto f
h:if c==0{goto d
}
O= *_i32(a,uint32(f))
g= *_i32(a,uint32(O)+16)
if g==c{goto d
}
P=int32(*_u8(a,uint32(c)+16))
if P&1!=0{goto o
}
z=g
p:h= *_i32(a,uint32(z)+8)
A=base.B2i32(h==c)
if h==c{i=A
goto e
}
if h!=0{z=h
goto p
}
i=A
e:B=i
q:if B!=0{goto d
}
R= *(*int32)(unsafe.Add(a,_consts[46]))
p=R
goto i
o:w= *_i32(a,uint32(g)+312)
if w==0{goto r
}
Q= *_i32(a,uint32(g)+328)
n=Q
o=w-1
s:x= *_i32(a,uint32(n))
y=base.B2i32(x==c)
if x==c{i=y
goto e
}
if o!=0{n=n+4
o=o-1
goto s
}
i=y
goto e
r:B=0
goto q
t:T=Fn11526(m,q,b+8,2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{j=0
goto f
}
Fn11503(m,9,2,0,1,q)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
m:if D!=1{goto t
}
u=s
E=1
goto n
k:v= *_i64(a,uint32(r))
*_i64(a,uint32(b))=v
k=j
d=v
goto c
l:F=0
Fn11503(m,9,3,F,F,r)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
goto b
}
func Fn5867(m*base.Module,l0 int32){a:=m.M
var k,b,l,n,o,p,q,r,s,t,c,u,v,d,w,x int32
var y,z,A,B,e,f,g,C,D,E,F,h,i,j,G,H int32
var I,J,K,L int32
_,_,_,_,_=A,C,E,G,I
k=m.G0
b=k-128
m.G0=b
Fn5844(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn9005(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+116)=9066992
*_i32(a,uint32(b)+112)=8466764
Fn9007(m,2,b+112)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+100)=9425524
*_i32(a,uint32(b)+96)=8742553
Fn9007(m,2,b+96)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+84)=9066992
*_i32(a,uint32(b)+80)=8579324
Fn9007(m,2,b+80)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+68)=9066992
*_i32(a,uint32(b)+64)=8579349
Fn9007(m,2,b- -64)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+52)=9066992
*_i32(a,uint32(b)+48)=8579373
Fn9007(m,2,b+48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+32)=8738998
t=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if t!=0{goto b
}
c=9538850
c: *_i32(a,uint32(b)+36)=c
Fn9007(m,2,b+32)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+16)=8739490
v=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if v!=0{goto d
}
d=9544829
e: *_i32(a,uint32(b)+20)=d
Fn9007(m,2,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+4)=9066992
*_i32(a,uint32(b))=8466960
Fn9007(m,2,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn9008(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn9012(m,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn10962(m,9465365,65)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[49]))
if e!=0{goto f
}
f=9357855
g:if e!=0{goto h
}
g=6
i:C=Fn10962(m,f,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn10962(m,9455177,57)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[49]))
if h!=0{goto j
}
i=9357855
k:if h!=0{goto l
}
j=6
m:G=Fn10962(m,i,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn10962(m,9473678,68)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn9013(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn11006(m,l0)
a=m.M
L=m.ExcPending
if L==0{m.G0=b+128
return
}
a:return
b:c=9066992
goto c
d:d=9066992
goto e
f:f=9843598
goto g
h:g=1
goto i
j:i=9843598
goto k
l:j=1
goto m
}
func Fn6398(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,E,b,F,o,G,i,H,I,p,q,J,r,s,K,j int32
var k,l,n,L,t,u,N,c,O,v,P,Q,R,S,w,T int32
var x,d,y,z,e,U,V,f,A,B,W,X,Y,C,Z,aa int32
var g int32
var ab,D int64
h=0
E=m.G0
b=E-16
m.G0=b
*_i32(a,uint32(b)+8)=h
*_i64(a,uint32(b))=0
F= *_i32(a,uint32(l0)+28)
if F!=2{goto f
}
i=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==6{goto g
}
p=1
q=Fn11520(m,i,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if q!=0{r=q
goto d
}
j=4
k=i
l=p
n=9
e:Fn11503(m,n,l,0,j,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g= -1
b:m.G0=b+16
return g
h:t= -1
u= *_i32(a,uint32(s))
N= *_i32(a,uint32(u)+24)
if N==0{g=t
goto b
}
c=Fn6399(m,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if c==0{goto i
}
Q= *_i32(a,uint32(c)+24)
Fn6483(m,b,Q+1,9195951,5)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn6526(m,b,r,l1,l4)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
w= *_i32(a,uint32(c)+20)
if w!=0{goto j
}
k:Z= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=Z
aa= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=aa
*_i32(a,uint32(l5))=c
g=0
goto b
f:o=2
Fn11502(m,o,o)
a=m.M
G=m.ExcPending
if G==0{j=0
k=h
l=h
n=1
goto e
}
a:return 0
d:s=l0- -64
K=int32(*_u8(a,uint32(l0)+72))
if K==7{goto h
}
j=6
k=s
l=2
n=9
goto e
g:I= *_i32(a,uint32(i))
r=I
goto d
i:v=0
Fn10898(m,v,2,9073767,v)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
g=t
goto b
j:T= *_i32(a,uint32(c)+16)
x=0
d=T
y=w
z=x
e=x
l:U=int32(*_u8(a,uint32(c)+8))
if U&4!=0{goto m
}
V= *_i32(a,uint32(d)+24)
ab= *_i64(a,uint32(d)+16)
f=V
A=e
D=ab
B=d+32
n:W=int32(*_u8(a,uint32(d)+8))
if W==0{goto c
}
if f!=0{goto o
}
Fn6521(m,b,D)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c:C=y-1
if C!=0{d=B
y=C
z=f
e=A
goto l
}
goto k
m:f=z
A=e+1
D=base.I64_extend_i32_u(e)
B=d+16
goto n
o:Fn6524(m,b,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
goto c
}
func Fn6646(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,b,t,u,v,i,w,x,j,y,z,c,d,e,A,k int32
var B,C,D,E,f,l,g,h,F,n,G,H,I,o,J,K int32
var p,L,N,q,O,r,P,Q int32
_=G
s=m.G0
b=s-48
m.G0=b
t= *_i32(a,uint32(l0)+28)
u=int32(*_u8(a,uint32(l0)+24))
v= *(*int32)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=b+28
if u==8{goto d
}
i=0
e:w=Fn11539(m,t,i,9242667,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto f
}
j= *_i32(a,uint32(b)+28)
y=int32(*_u8(a,uint32(j)+8))
if y==8{goto g
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
d:i=l0+16
goto e
a:return
f: *_i32(a,uint32(l1)+8)=2
goto b
i:d=Fn37997(m,l2)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
k=e+20
if d!=0{goto j
}
k:B=0
*_u8(a,uint32(d+k))=uint8(B)
*_i32(a,uint32(b)+16)=262
*_i32(a,uint32(b)+8)=e
C=Fn13254(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=C
E= *_i32(a,uint32(c))
if 0<E{goto l
}
c:q= *_i32(a,uint32(b)+8)
O= *_i32(a,uint32(q))
r=O-1
*_i32(a,uint32(q))=r
if r!=0{goto b
}
P= *_i32(a,uint32(b)+8)
Fn13802(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
g:z= *_i32(a,uint32(j))
c= *_i32(a,uint32(z-8))
if c!=0{goto i
}
goto h
j:base.MemoryCopy(m,k,l2,d)
goto k
l:f=0
l=f
g=f
h=f
m:F= *_i32(a,uint32(c)+8)
n=0
G=Fn12020(m,F+g,b+8,b+32,n,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(c)+4)
o= *_i32(a,uint32(I+h))
J= *_i32(a,uint32(o)+16)
Fn11557(m,l1,o+20,J,b+32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
p=l+1
L= *_i32(a,uint32(c))
if p<L{l=p
g=g+16
h=h+4
goto m
}
N=int32(*_u8(a,uint32(b)+17))
if N==0{goto b
}
goto c
goto c
}
func Fn6882(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,f,G,H,j,I,J,K,g,b,k,h,e,L,l,n int32
var o,p,q,c,r,N,s,t,u,v,O,w,x,y,z,A int32
var B,C,D,i,E,P,F int32
d= *_i32(a,uint32(l0)+16)
f=d-83320
G= *_i32(a,uint32(f))
H=int32(*_u16(a,uint32(G)+148))
if H!=1{goto g
}
J=Fn6972(m,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<0{goto h
}
i:C=d-17756
D= *_i32(a,uint32(C))
if D!=0{goto j
}
b:F=0
*_i32(a,uint32(C))=F
*_i32(a,uint32(d-17752))=F
*_i32(a,uint32(l1)+8)=3
return
g:j=0
Fn10898(m,j,2,8972459,j)
a=m.M
I=m.ExcPending
if I==0{*_i32(a,uint32(l1)+8)=2
return
}
a:return
h:g= *_i32(a,uint32(d-17760))
b= *_i32(a,uint32(g)+20)
if b==0{goto c
}
k= *_i32(a,uint32(g)+8)
h=32-k<<2&16
e= *_i32(a,uint32(g)+16)
if b&1!=0{goto k
}
p=e
q=b
l:if b==1{goto c
}
c=p
r=q
m:N=int32(*_u8(a,uint32(c+8)))
if N==0{goto d
}
s= *_i32(a,uint32(c))
if s==0{goto d
}
t= *_i32(a,uint32(s))
u=0
*_u16(a,uint32(t)+148)=uint16(u)
*_u8(a,uint32(t)+93)=uint8(u)
d:v=c+(0-k<<2&16)
O=int32(*_u8(a,uint32(v+40)))
if O==0{goto e
}
w= *_i32(a,uint32(v+32))
if w==0{goto e
}
x= *_i32(a,uint32(w))
y=0
*_u16(a,uint32(x)+148)=uint16(y)
*_u8(a,uint32(x)+93)=uint8(y)
e:z=r-2
if z!=0{c=c+h+h
r=z
goto m
}
c:A= *_i32(a,uint32(f))
B=0
*_u16(a,uint32(A)+148)=uint16(B)
*_u8(a,uint32(A)+93)=uint8(B)
goto i
k:L=int32(*_u8(a,uint32(e)+8))
if L==0{goto f
}
l= *_i32(a,uint32(e))
if l==0{goto f
}
n= *_i32(a,uint32(l))
o=0
*_u16(a,uint32(n)+148)=uint16(o)
*_u8(a,uint32(n)+93)=uint8(o)
f:p=e+h
q=b-1
goto l
j:i=D
n:E= *_i32(a,uint32(i)+12)
Fn11415(m,i)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if E!=0{i=E
goto n
}
goto b
goto b
}
func Fn7015(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,b,o,p,e,q,r,s,t,u,v,w,h,x,i,c int32
var d,y,j,z,A,B,C,f,D,g,E,k,F,G,H,I int32
var J int32
var l,K int64
_=I
n=m.G0
b=n-16
m.G0=b
o= *_i32(a,uint32(l2)+uint32(_consts[51]))
if o!=36{goto c
}
l= *_i64(a,uint32(l2)+uint32(_consts[52]))
if l<=0{goto c
}
p= *_i32(a,uint32(l2)+uint32(_consts[53]))
e=Fn6495(m,p,base.I32_wrap_i64(l))
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if e!=0{goto d
}
c:r= *_i32(a,uint32(l2))
s=int32(*_u16(a,uint32(r)+148))
if s!=1{goto e
}
Fn11567(m,l2+81960,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+16
return
d:if l3== -559038242{goto f
}
g:c= *_i32(a,uint32(l2)+uint32(_consts[52]))
d=Fn11462(m,(c+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if c!=0{goto h
}
i:z=0
*_u8(a,uint32(c+j))=uint8(z)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=d
j:Fn11415(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l2))
C=int32(*_u16(a,uint32(B)+148))
if C!=1{goto k
}
H= *_i32(a,uint32(l2)+uint32(_consts[54]))
I=Fn13301(m,H,b)
a=m.M
J=m.ExcPending
if J==0{goto b
}
a:return
e: *_i32(a,uint32(l1)+8)=2
goto b
f:u= *_i32(a,uint32(l2)+uint32(_consts[52]))
v=Fn3655(m,b,e,u,1,512)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto l
}
i=0
m:if i==0{goto j
}
goto g
l:h=0
Fn10898(m,h,2,8584657,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i= -1
goto m
h:base.MemoryCopy(m,j,e,c)
goto i
k:f= *_i32(a,uint32(b))
D=int32(*_u8(a,uint32(b)+8))
if D!=10{goto n
}
g= *_i32(a,uint32(f)+8)
E= *_i32(a,uint32(f)+12)
k= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=k
*_i32(a,uint32(l1)+4)=E
*_i32(a,uint32(l1))=g
if k&65280!=0{goto o
}
p:Fn13803(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
n:K= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=K
*_i32(a,uint32(l1))=f
goto b
o:F= *_i32(a,uint32(g))
*_i32(a,uint32(g))=F+1
goto p
}
func Fn7092(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,c,s,t,u,e,j,v,w,k,x,y,z,A,B,C int32
var i,D,E,b,d,F,G,H,f,I,J,g,K,l,n,o int32
var p,L,N,O,h,P,q int32
r=m.G0
c=r-16
m.G0=c
*_i64(a,uint32(c)+8)=0
s= *_i32(a,uint32(l0)+28)
if s!=0{goto e
}
u= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(u-16))
if e==0{goto f
}
y= *_i32(a,uint32(e)+12)
z= *_i32(a,uint32(e)+8)
A= *_i32(a,uint32(e))
B=int32(*_u8(a,uint32(e)+4))
Fn7056(m,c+8,y,z,A,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i= *_i32(a,uint32(c)+8)
if i!=0{goto g
}
O= *(*int32)(unsafe.Add(a,_consts[5]))
h=O
b: *_i32(a,uint32(l1))=h
P= *_i32(a,uint32(h)+4)
if P&64!=0{goto h
}
q=262
i: *_i32(a,uint32(l1)+8)=q
c:m.G0=c+16
return
e:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto c
}
a:return
f:j= *(*int32)(unsafe.Add(a,_consts[55]))
if j!=0{goto j
}
k:k=0
Fn13876(m,k,8521472,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
j:v= *_i32(a,uint32(j)+16)
w= *(*int32)(unsafe.Add(a,_consts[56]))
if v==w{goto c
}
goto k
g:D= *_i32(a,uint32(i)+16)
E=0
*_u8(a,uint32(i+D)+20)=uint8(E)
b= *_i32(a,uint32(c)+8)
d= *_i32(a,uint32(b)+16)
F= *_i32(a,uint32(c)+12)
if uint32(F)<=uint32(d){goto l
}
G=int32(*_u8(a,uint32(b)+4))
if G&64!=0{goto d
}
H= *_i32(a,uint32(b))
if H!=1{goto d
}
f=Fn11467(m,b,1,d,24)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f)+16)=d
J= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=J& -513
*_i32(a,uint32(c)+12)=d
h=f
goto b
l:h=b
goto b
d:g=Fn11462(m,(d+28)&-8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(g)+16)=d
*_i64(a,uint32(g))=94489280513
*_i64(a,uint32(g)+8)=0
l= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(l){goto m
}
n=l
n:o=n+1
if o!=0{goto o
}
p:L=int32(*_u8(a,uint32(b)+4))
if L&64==0{goto q
}
r: *_i32(a,uint32(c)+12)=d
h=g
goto b
m:n=d
goto n
o:p=20
base.MemoryCopy(m,g+p,b+p,o)
goto p
q:N= *_i32(a,uint32(b))
*_i32(a,uint32(b))=N-1
goto r
h:q=6
goto i
}
func Fn7189(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,v,w,g,c,h,x,y,i,z,A,B int32
var j,C,e,k,D,E,F,G,H,l,n,I,o,J,K,p int32
var L,d,N,O,P,Q,R,f,S,T,q,U,V,W int32
var X,Y int64
_,_=G,J
r=m.G0
b=r-48
m.G0=b
s=1
*_u8(a,uint32(b)+39)=uint8(s)
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+40
*_i32(a,uint32(b)+4)=b+39
u=Fn11538(m,t,9600723,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
w=int32(*_u8(a,uint32(b)+39))
if w==1{goto e
}
f:g= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(g-16))
if c==0{goto g
}
A=Fn13254(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=A
j= *_i32(a,uint32(c)+68)
if j!=0{goto h
}
i:I= *(*int32)(unsafe.Add(a,_consts[57]))
if c!=I{goto b
}
o=int32(*_u8(a,uint32(g-24)))
if o!=0{goto j
}
J=Fn11547(m,b+16,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
p=b+16
k:L= *_i32(a,uint32(p))
d=Fn11802(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if d==0{goto c
}
O= *_i32(a,uint32(l1))
Y= *_i64(a,uint32(b)+40)
P=Fn7190(m,d,c,O,Y)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto c
}
R=int32(*_u8(a,uint32(d)+6))
if R&4==0{goto c
}
f= *_i32(a,uint32(d)+8)
S=int32(*_u8(a,uint32(f)+4))
if S&64!=0{goto d
}
T= *_i32(a,uint32(f))
q=T-1
*_i32(a,uint32(f))=q
if q!=0{goto d
}
Fn11415(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d:Fn13573(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:if o!=0{goto b
}
Fn13803(m,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:m.G0=b+48
return
a:return
e: *_i64(a,uint32(b)+40)=119
goto f
g:h= *(*int32)(unsafe.Add(a,_consts[55]))
if h!=0{goto l
}
m:i=0
Fn13876(m,i,8521472,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
l:x= *_i32(a,uint32(h)+16)
y= *(*int32)(unsafe.Add(a,_consts[56]))
if x==y{goto b
}
goto m
h:C= *_i32(a,uint32(c)+64)
e=C
k=j<<5
n:D=int32(*_u8(a,uint32(e+8)))
if D!=0{goto o
}
p:l=32
n=k-l
if n!=0{e=e+l
k=n
goto n
}
goto i
o:E= *_i32(a,uint32(e))
F= *_i32(a,uint32(l1))
X= *_i64(a,uint32(b)+40)
G=Fn7190(m,E,c,F,X)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto p
j:p=g-32
goto k
}
func Fn7259(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,r,E,X,Y,F,Z,aa,G,ab,f,ac,g,s,b,ad int32
var t,h,ae,H,af,u,v,I,J,K,i,L,j,N,ag,d int32
var ah,k,ai,aj,ak,al,l,am,w,e,O,an,c,ao,P,x int32
var ap,Q,y,R,n,o,S,aq,ar,T,z,U,A,p,as,at int32
var B,au,av,aw,q,ax,ay,az,V int32
var aA,W,aB,aC,C,aD int64
_=aB
D= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(D-16))
if r==0{goto j
}
aa= *_i32(a,uint32(l0)+28)
if aa!=1{goto k
}
g=l0+48
s=D-12
b= *_i32(a,uint32(s))
ad=int32(*_u8(a,uint32(l0)+56))
if ad==8{goto l
}
B=b
m:if B==0{goto n
}
av= *_i32(a,uint32(B)+4)
Fn11503(m,3,1,av+20,0,g)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
return
f:return
j:E= *(*int32)(unsafe.Add(a,_consts[55]))
if E!=0{goto o
}
p:F=0
Fn13876(m,F,8521472,F)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return
o:X= *_i32(a,uint32(E)+16)
Y= *(*int32)(unsafe.Add(a,_consts[56]))
if X==Y{goto f
}
goto p
a:return
k:G=1
Fn11502(m,G,G)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return
q:ay= *_i32(a,uint32(q))
az= *_i32(a,uint32(w+ay)+12)
if az&4!=0{goto r
}
V=2
s: *_i32(a,uint32(l1)+8)=V
goto f
b: *_i32(a,uint32(l1)+8)=2
return
c:ax=int32(*_u16(a,uint32(q)+4))
if ax&528==0{goto q
}
goto b
t:if e==0{goto b
}
q=e
goto c
l:t= *_i32(a,uint32(g))
if b==0{d=t
goto g
}
h= *_i32(a,uint32(t)+16)
if h==b{d=t
goto g
}
ae=int32(*_u8(a,uint32(b)+16))
if ae&1!=0{goto u
}
K=h
v:i= *_i32(a,uint32(K)+8)
L=base.B2i32(i==b)
if i==b{j=L
goto d
}
if i!=0{K=i
goto v
}
j=L
d:N=j
w:if N==0{goto x
}
ag= *_i32(a,uint32(g))
d=ag
g:ah= *_i32(a,uint32(d)+12)
if ah&-1073741824==1073741824{goto y
}
w=d
z:e= *_i32(a,uint32(r))
O= *_i32(a,uint32(w)+16)
an= *_i32(a,uint32(s))
if O==an{goto t
}
c= *_i32(a,uint32(r)+4)
if e!=0{goto A
}
B:P=O+104
W= *_i64(a,uint32(c)+8)
if W==0{goto C
}
C=W
D:x= *_i32(a,uint32(P)+16)
ap= *_i32(a,uint32(P)+12)
Q= *_i32(a,uint32(x+(ap|base.I32_wrap_i64(C))<<2))
if Q== -1{goto E
}
y=Q+x
R= *_i32(a,uint32(y)+24)
if R==c{A=y
goto h
}
n=y
o=R
F:aD= *_i64(a,uint32(n)+16)
if aD!=C{goto e
}
if o==0{goto e
}
S= *_i32(a,uint32(o)+16)
aq= *_i32(a,uint32(c)+16)
if S!=aq{goto e
}
ar=Fn37983(m,o+20,c+20,S)
a=m.M
if ar==0{A=n
goto h
}
e:T= *_i32(a,uint32(n)+12)
if T== -1{goto G
}
z=T+x
U= *_i32(a,uint32(z)+24)
if U!=c{n=z
o=U
goto F
}
A=z
h:p=A
i:if p==0{goto b
}
as= *_i32(a,uint32(p))
q=as
goto c
x:at= *_i32(a,uint32(s))
B=at
goto m
u:H= *_i32(a,uint32(h)+312)
if H==0{goto H
}
af= *_i32(a,uint32(h)+328)
u=af
v=H-1
I:I= *_i32(a,uint32(u))
J=base.B2i32(I==b)
if I==b{j=J
goto d
}
if v!=0{u=u+4
v=v-1
goto I
}
j=J
goto d
H:N=0
goto w
y:k=d
J:ai=int32(*_u8(a,uint32(k)+15))
if ai&64!=0{goto K
}
l=k
L:am= *_i32(a,uint32(l)+12)
if am&-1073741824==1073741824{k=l
goto J
}
w=l
goto z
K:aA=int64(*_u32(a,uint32(k)+8))
aj=Fn13327(m,28089768,aA)
a=m.M
ak= *_i32(a,uint32(aj))
al= *_i32(a,uint32(ak))
l=al
goto L
A:ao=int32(*_u8(a,uint32(e)+4))
if ao&4!=0{q=e
goto c
}
goto B
C:aB=Fn13772(m,c)
a=m.M
aC= *_i64(a,uint32(c)+8)
C=aC
goto D
E:p=0
goto i
G:p=0
goto i
n:Fn11503(m,9,1,0,18,g)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
return
r:V=3
goto s
}
func Fn7342(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,u,v,w,b,c,h,i,x,y,z,A,j,B,C,k int32
var D,E,F,l,n,d,o,G,H,I,J,K,L,N,p,O int32
var P,q,r,e,s,t,Q,f,R,S int32
var T int64
_=E
g=0
u=m.G0
v=m.G4
if u-v<65536{goto d
}
w=m.G0
b=w-192
m.G0=b
c=g
h= -1
i=g
e:if h!=1{goto f
}
d=c
o=i
g:if o==0{goto h
}
*(*int32)(unsafe.Add(a,_consts[58]))=1
*(*int32)(unsafe.Add(a,_consts[35]))=d
*_i32(a,uint32(b)+188)=d
Fn13860(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:base.Wasm_trap_unreachable()
for{}
b:m.G0=b+192
return
a:P=int32(m.ExcTag)
T=int64(m.ExcVals[0])
m.ExcPending=0
if P==0{goto i
}
m.ExcPending=1
j:return
f: *_i32(a,uint32(b)+188)=c
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+180
*_i32(a,uint32(b))=b+184
y=Fn11538(m,x,9208792,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[58]))
if A!=2{goto k
}
C= *(*int32)(unsafe.Add(a,_consts[59]))
if C==0{goto l
}
E=28089328
F= *(*int32)(unsafe.Add(a,_consts[35]))
*(*int32)(unsafe.Add(a,_consts[35]))=b+16
l=b+16
n=b+12
if n==0{goto m
}
*_i32(a,uint32(l)+4)=1
*_i32(a,uint32(l))=n
d=F
o=0
goto g
k: *_i32(a,uint32(b)+188)=c
j=0
Fn13876(m,j,8875370,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
l: *_i32(a,uint32(b)+188)=c
k=0
Fn13876(m,k,8664051,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
m:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(b)+188)=d
G= *_i32(a,uint32(b)+184)
H= *_i32(a,uint32(b)+180)
I= *(*int32)(unsafe.Add(a,_consts[59]))
J= *_i32(a,uint32(I)+4)
K=m.T0[J].(func(*base.Module,int32,int32,int32)int32)(m,27996956,G,H)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[35]))=d
if K!=0{goto n
}
N=1
*(*uint8)(unsafe.Add(a,_consts[60]))=uint8(N)
p=3
o: *_i32(a,uint32(l1)+8)=p
goto b
n:p=2
goto o
i:q=int32(T)
m.G0=b
r= *_i32(a,uint32(q+4))
e= *_i32(a,uint32(q))
s=b+12
t= *_i32(a,uint32(e)+4)
if t==0{goto c
}
if s==0{goto c
}
Q= *_i32(a,uint32(e))
if Q==s{goto p
}
f=0
q:if f!=0{goto r
}
Fn14365(m,e,r)
a=m.M
S=m.ExcPending
if S!=0{goto j
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
p:f=t
goto q
r:R= *_i32(a,uint32(b)+188)
c=R
h=f
i=r
goto e
}
func Fn7438(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var H,b,r,e,j,d,s,c,I,t,k,f,g,u,h,l int32
var v,w,J,x,K,y,n,z,A,B,o,C,L,D,N,p int32
var q,E,O,P,F,G,Q,R,S,T,i int32
H=m.G0
b=H-4096
m.G0=b
r= -1
e= *_i32(a,uint32(l1)+16)
j= *_i32(a,uint32(l0))
d= *_i32(a,uint32(j)+8)
if uint32(e)<=uint32(d){i=r
goto a
}
s= *_i32(a,uint32(j)+4)
c= *_i32(a,uint32(s)+16)
if uint32(c+(e+d<<1)-4086)<4294963199{i=r
goto a
}
if c!=0{goto d
}
e:I=47
*_u8(a,uint32(c+b))=uint8(I)
t=c+1
k=l1+20
if d<=0{p=c
q=t
goto b
}
if d==1{goto f
}
f=k
g=c
u=d&2147483646
g:h=g+b
l=2
v=47
*_u8(a,uint32(h+l))=uint8(v)
w=1
J=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(h+w))=uint8(J)
x=4
*_u8(a,uint32(h+x))=uint8(v)
K=int32(*_u8(a,uint32(f+w)))
*_u8(a,uint32(h+3))=uint8(K)
y=f+l
n=g+x
z=u-l
if z!=0{f=y
g=n
u=z
goto g
}
A=g+5
if d&1==0{p=n
q=A
goto b
}
B=y
o=n
C=A
h:L=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(b+C))=uint8(L)
D=o+2
N=47
*_u8(a,uint32(b+D))=uint8(N)
p=D
q=o+3
b:E=b+q
O=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
*_u8(a,uint32(E)+4)=uint8(O)
P= *(*int32)(unsafe.Add(a,_consts[62]))
*_i32(a,uint32(E))=P
F=p+b+6
if e!=0{goto i
}
j:G=0
*_u8(a,uint32(F+e))=uint8(G)
Q=Fn14101(m,b,G)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
if Q!= -1{i=0
goto a
}
S=Fn7432(m,j,l1,l2)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
i=S
a:m.G0=b+4096
return i
d:base.MemoryCopy(m,b,s+20,c)
goto e
f:B=k
o=c
C=t
goto h
i:base.MemoryCopy(m,F,k,e)
goto j
c:return 0
}
func Fn7469(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,y,b,z,A,B,C,D,n,f,o,p,g,E,q,h int32
var r,i,s,F,G,H,t,I,J,c,K,L,N,j,u,O int32
var v,k,P,l,Q,R,d,e,S,w,T int32
x=0
y=m.G0
b=y-16
m.G0=b
*_u8(a,uint32(b)+15)=uint8(x)
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
A=Fn11538(m,z,9136266,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A== -1{goto b
}
C=Fn13254(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=C
n= *_i32(a,uint32(l0)+16)
f=n-72
o= *_i32(a,uint32(f))
if o!=0{goto c
}
d:g=0
Fn13876(m,g,9022258,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q=g
e:h= *_i32(a,uint32(n-44))
if h!=0{goto f
}
c=q
g:if c==0{goto b
}
K= *_i32(a,uint32(c)+4)
switch K-1{case 0:goto h
case 1:goto i
default:}
b:m.G0=b+16
return
a:return
c:p= *_i32(a,uint32(o))
if p!=0{q=p
goto e
}
goto d
f:r= *_i32(a,uint32(f))
if r!=0{goto j
}
k:s=0
Fn13876(m,s,9022258,s)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
l:if uint32(h)<=3{goto m
}
t=i
n:I=Fn7461(m,f,t,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=I
goto g
j:i= *_i32(a,uint32(r))
if i!=0{goto l
}
goto k
m:G=int32(*_u8(a,uint32(h)+uint32(_consts[63])))
H= *_i32(a,uint32(i+G))
t=H
goto n
i:j= *_i32(a,uint32(c)+36)
if j==0{goto b
}
u= *_i32(a,uint32(j)+8)
O= *_i32(a,uint32(l1))
v= *_i32(a,uint32(j)+12)
if v!=0{goto o
}
k=9844351
p:P=Fn37997(m,k)
a=m.M
l=Fn13295(m,O,k,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u8(a,uint32(l)+8))
if R!=1{goto b
}
d=Fn37997(m,u)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
w=e+20
if d!=0{goto q
}
r:T=0
*_u8(a,uint32(d+w))=uint8(T)
*_i32(a,uint32(l)+8)=262
*_i32(a,uint32(l))=e
goto b
h:L=int32(*_u8(a,uint32(b)+15))
Fn7470(m,c,L,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
o:k=v
goto p
q:base.MemoryCopy(m,w,u,d)
goto r
}
func Fn7622(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,c,e,w,h,x,f,y,i,j,b,z,k,A int32
var B,C,l,D,E,F,n,G,H,I,o,J,K,L,N,O int32
var P,Q,R,p,S,T,U,V,W,X,Y,Z,d,aa,q,ab int32
var r,s,ac,ad,ae,g,af,ag int32
t=m.G0
u=m.G4
if t-u<65536{goto h
}
v=m.G0
m.G0=v-32
c= *_i32(a,uint32(l1)+8)
if c!=0{goto i
}
j:ag=m.G0
m.G0=ag+32
return
h:base.Wasm_trap_unreachable()
for{}
i:e= *_i32(a,uint32(l0)+288)
if e==0{goto b
}
w=Fn37997(m,c)
a=m.M
h=Fn13251(m,e,c,w)
a=m.M
if h==0{goto k
}
j=h
l:b= *_i32(a,uint32(j))
Fn7622(m,l0,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k= *_i32(a,uint32(b))
if k==0{goto c
}
A= *_i32(a,uint32(l1))
if A!=0{goto c
}
B=Fn11471(m,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1))=B
c:l= *_i32(a,uint32(b)+4)
if l==0{goto d
}
D= *_i32(a,uint32(l1)+4)
if D!=0{goto d
}
E=Fn11471(m,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+4)=E
d:n= *_i32(a,uint32(b)+12)
if n==0{goto e
}
G= *_i32(a,uint32(l1)+12)
if G!=0{goto e
}
H=Fn11471(m,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+12)=H
e:o= *_i32(a,uint32(b)+16)
if o==0{goto f
}
J= *_i32(a,uint32(l1)+16)
if J!=0{goto f
}
K=Fn11471(m,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+16)=K
f:N= *_i32(a,uint32(l1)+20)
if N==0{goto m
}
n:P= *_i32(a,uint32(l1)+24)
if P==0{goto o
}
p:R= *_i32(a,uint32(b)+28)
if R!=0{goto q
}
r:Z= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l1)+32)=Z
b:d= *_i32(a,uint32(l1)+8)
aa= *_i32(a,uint32(l1))
if aa!=0{g=d
goto g
}
q=0
if d==q{g=q
goto g
}
ab=Fn37997(m,d)
a=m.M
r=Fn37984(m,d,58,ab+1)
a=m.M
if r!=0{goto s
}
s=d
t:ac=Fn11471(m,s)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l1))=ac
ae= *_i32(a,uint32(l1)+8)
g=ae
g:Fn11415(m,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l1)+8)=0
goto j
k:x=Fn37997(m,c)
a=m.M
f=Fn37984(m,c,58,x+1)
a=m.M
if f==0{goto b
}
y=Fn37997(m,f)
a=m.M
i=Fn13251(m,e,f,y)
a=m.M
if i==0{goto b
}
j=i
goto l
a:return
m:O= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+20)=O
goto n
o:Q= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+24)=Q
goto p
q:p=Fn11440(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+28)=p
T= *_i32(a,uint32(b)+28)
U= *_i32(a,uint32(T)+24)
Fn13253(m,p,U,5782,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l1)+28)
X= *_i32(a,uint32(b)+28)
Fn13322(m,W,X,5784)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto r
s:s=r+1
goto t
}
func Fn7678(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,v,k,b,c,w,e,l,x,y,z,A,n,B,C int32
var D,f,o,E,F,d,p,G,H,I,J,K,L,N,q,g int32
var O,h,i,P,j,r,Q,R,S,T int32
var U,s int64
_,_,_=z,L,S
t=m.G0
u=m.G4
if t-u<65536{goto d
}
v=m.G0
k=16
b=v-k
m.G0=b
c=Fn38022(m,k)
a=m.M
U= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(c)+8)=U
s= *_i64(a,uint32(l0))
*_i64(a,uint32(c))=s
switch base.I32_wrap_i64(s){case 0:goto e
case 1,2,3:goto f
case 4:goto g
case 5:goto h
default:}
a:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
h:P= *_i32(a,uint32(c)+12)
if P==0{goto a
}
j=c+12
r=Fn13251(m,l1,j,4)
a=m.M
if r!=0{goto i
}
R= *_i32(a,uint32(j))
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=R
S=Fn13301(m,l2,b)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
goto a
g:g= *_i32(a,uint32(c)+12)
if g==0{goto a
}
O=Fn37997(m,g)
a=m.M
h=O+1
i=Fn38022(m,h)
a=m.M
if i==0{goto c
}
if h==0{goto c
}
base.MemoryCopy(m,i,g,h)
c: *_i32(a,uint32(c)+12)=i
goto a
f:n=Fn38022(m,56)
a=m.M
*_i32(a,uint32(c)+12)=n
B= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(B)+24)
Fn13253(m,n,C,5802,1)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
f= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(f)+20)
if o==0{goto a
}
E= *_i32(a,uint32(f)+8)
F= *_i32(a,uint32(f)+16)
d=F
p=o
j:G=int32(*_u8(a,uint32(d+8)))
if G!=0{goto k
}
l:q=p-1
if q!=0{d=d+(32-E<<2&16)
p=q
goto j
}
goto a
e:w= *_i32(a,uint32(c)+12)
if w==0{goto a
}
e=c+12
l=Fn13251(m,l1,e,4)
a=m.M
if l!=0{goto m
}
y= *_i32(a,uint32(e))
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=y
z=Fn13301(m,l2,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto a
m:x= *_i32(a,uint32(l))
*_i32(a,uint32(e))=x
goto a
b:return 0
k:H= *_i32(a,uint32(d))
I=Fn7678(m,H,l1,l2)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=I
L=Fn13301(m,K,b)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto l
i:Q= *_i32(a,uint32(r))
*_i32(a,uint32(j))=Q
goto a
}
func Fn7777(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,p,C,e,D,f,c,E,F,g,G,q,H,j,k int32
var r,s,t,h,u,i,v,I,l,J,K,L,n,N,O,P int32
var w,Q,x,y,z,R,S,T,U,d,V,W,o,A,X int32
var Y int64
B=m.G0
b=B-32
m.G0=b
*_i64(a,uint32(b)+24)=0
p= *_i32(a,uint32(l0)+28)
if uint32(p-3)<=4294967293{goto g
}
f=l0+48
c= *(*int32)(unsafe.Add(a,_consts[64]))
E=int32(*_u8(a,uint32(l0)+56))
if E==8{goto h
}
l=c
i:if l==0{goto j
}
K= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,K+20,0,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+32
return
g:Fn11502(m,1,2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
D=m.ExcPending
if D==0{goto b
}
a:return
c:if p==1{goto d
}
n=l0- -64
N=int32(*_u8(a,uint32(l0)+72))
if N==4{goto k
}
O=Fn11526(m,n,b+24,2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto d
}
w=0
Fn11503(m,9,2,w,w,n)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
h:if c==0{goto c
}
F= *_i32(a,uint32(f))
g= *_i32(a,uint32(F)+16)
if g==c{goto c
}
G=int32(*_u8(a,uint32(c)+16))
if G&1!=0{goto l
}
t=g
m:h= *_i32(a,uint32(t)+8)
u=base.B2i32(h==c)
if h==c{i=u
goto e
}
if h!=0{t=h
goto m
}
i=u
e:v=i
n:if v!=0{goto c
}
I= *(*int32)(unsafe.Add(a,_consts[64]))
l=I
goto i
l:q= *_i32(a,uint32(g)+312)
if q==0{goto o
}
H= *_i32(a,uint32(g)+328)
j=H
k=q-1
p:r= *_i32(a,uint32(j))
s=base.B2i32(r==c)
if r==c{i=s
goto e
}
if k!=0{j=j+4
k=k-1
goto p
}
i=s
goto e
o:v=0
goto n
j:Fn11503(m,9,1,0,18,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
d:x= *_i32(a,uint32(f))
y= *_i32(a,uint32(x-32))
if y<0{goto q
}
S= *_i32(a,uint32(b)+24)
T=Fn14021(m,y,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto r
}
*_i32(a,uint32(l1)+8)=3
goto b
k:Y= *_i64(a,uint32(n))
*_i64(a,uint32(b)+24)=Y
goto d
q:z=0
Fn11514(m,z,1,9049039,z)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
r:d= *(*int32)(unsafe.Add(a,_consts[33]))
*(*int32)(unsafe.Add(a,_consts[65]))=d
*_i32(a,uint32(x-24))=d
if d==6{goto f
}
if d==26{goto f
}
if d<= -10001{goto s
}
W=Fn37789(m,d)
a=m.M
o=W
t:if o!=0{goto u
}
A=9844351
v: *_i32(a,uint32(b)+8)=A
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=8511845
Fn10898(m,0,2,8631619,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
goto b
s:V=Fn14059(m,-10000-d)
a=m.M
o=V
goto t
u:A=o
goto v
}
func Fn7912(m*base.Module,l0 int32,l1 int32){a:=m.M
var aw,b,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,S int32
var i,aK,T,U,k,d,aL,c,V,aM,W,aN,X,aO,aP,aQ int32
var aR,aS,aT,aU,aV,aW,aX,z,A,n,o,p,q,Y,B,Z int32
var aa,ab,ac,C,ad,ae,af,ag,e,r,f,D,g,ah,s,E int32
var ai,h,F,t,G,u,H,I,aj,ak,J,al,K,L,v,N int32
var am,an,O,w,x,ao,ap,P,Q,R,aq,ar,as,at,aY,aZ int32
var a0,l,j,a1,y,a2,a3,a4,au,a5,a6,a7,a8,a9,ba int32
var av,bb int64
_=a7
aw=m.G0
b=aw-48
m.G0=b
ax= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+28
*_i32(a,uint32(b)+12)=b+44
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+40
*_i32(a,uint32(b))=b+32
ay=Fn11538(m,ax,8543744,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay== -1{goto c
}
av= *_i64(a,uint32(b)+32)
if uint64(av-4294967271)<=18446744069414584345{goto d
}
aE= *_i32(a,uint32(b)+24)
if aE!=24{goto e
}
aH= *_i32(a,uint32(b)+28)
if aH!=32{goto f
}
S=base.I32_wrap_i64(av)
i=Fn11462(m,(S+28)&-8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(i)+16)=S
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
T=20
U=i+T
bb= *_i64(a,uint32(b)+32)
k= *_i32(a,uint32(b)+40)
d= *_i32(a,uint32(b)+44)
aL=m.G0
c=aL-32
m.G0=c
V=12
aM= *_i32(a,uint32(k+V))
W=8
aN= *_i32(a,uint32(k+W))
X=4
aO= *_i32(a,uint32(k+X))
aP= *_i32(a,uint32(d+28))
aQ= *_i32(a,uint32(d+24))
aR= *_i32(a,uint32(d+T))
aS= *_i32(a,uint32(d+16))
aT= *_i32(a,uint32(d+V))
aU= *_i32(a,uint32(d+W))
aV= *_i32(a,uint32(d+X))
aW= *_i32(a,uint32(k))
aX= *_i32(a,uint32(d))
z=aW
A=aX
n=1797285236
o=2036477234
p=857760878
q=1634760805
Y=aO
B=aS
Z=aN
aa=aT
ab=aU
ac=aV
C=aR
ad=aM
ae=aQ
af=aP
ag=22
g:e=7
r=base.I32_rotl(q+C,e)^aa
f=9
D=base.I32_rotl(r+q,f)^Z
g=13
ah=base.I32_rotl(D+r,g)^C
s=base.I32_rotl(n+B,e)^ab
E=base.I32_rotl(s+n,f)^Y
ai=base.I32_rotl(E+s,g)^B
h=18
F=base.I32_rotl(ai+E,h)^n
t=af^base.I32_rotl(z+o,e)
G=ah^base.I32_rotl(F+t,e)
u=ad^base.I32_rotl(A+p,e)
H=ae^base.I32_rotl(u+p,f)
I=base.I32_rotl(G+F,f)^H
aj=base.I32_rotl(I+G,g)^t
ak=base.I32_rotl(aj+I,h)^F
J=base.I32_rotl(o+t,f)^ac
al=base.I32_rotl(t+J,g)^z
K=base.I32_rotl(al+J,h)^o
L=base.I32_rotl(K+u,e)^ai
v=base.I32_rotl(L+K,f)^D
N=base.I32_rotl(v+L,g)^u
am=base.I32_rotl(N+v,h)^K
an=base.I32_rotl(u+H,g)^A
O=base.I32_rotl(H+an,h)^p
w=base.I32_rotl(O+r,e)^al
x=base.I32_rotl(w+O,f)^E
ao=base.I32_rotl(x+w,g)^r
ap=base.I32_rotl(ao+x,h)^O
P=base.I32_rotl(D+ah,h)^q
Q=base.I32_rotl(P+s,e)^an
R=base.I32_rotl(Q+P,f)^J
aq=base.I32_rotl(R+Q,g)^s
ar=base.I32_rotl(aq+R,h)^P
as=2
at=ag-as
if uint32(as)<uint32(at){z=w
A=Q
n=ak
o=am
p=ap
q=ar
Y=x
B=L
Z=v
aa=ao
ab=aq
ac=R
C=G
ad=N
ae=I
af=aj
ag=at
goto g
}
*_i32(a,uint32(c))=ar
*_i32(a,uint32(c+28))=N
*_i32(a,uint32(c+24))=v
*_i32(a,uint32(c+20))=x
*_i32(a,uint32(c+16))=w
*_i32(a,uint32(c+12))=ak
*_i32(a,uint32(c+8))=am
*_i32(a,uint32(c+4))=ap
aY=Fn37013(m,U,bb,k+16,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=m.G0
l=a0-16
*_i32(a,uint32(l)+12)=c
j=0
h:a1= *_i32(a,uint32(l)+12)
y=0
*_u8(a,uint32(a1+j))=uint8(y)
a2= *_i32(a,uint32(l)+12)
*_u8(a,uint32(a2+j+1))=uint8(y)
a3= *_i32(a,uint32(l)+12)
*_u8(a,uint32(a3+j+2))=uint8(y)
a4= *_i32(a,uint32(l)+12)
*_u8(a,uint32(a4+j+3))=uint8(y)
au=j+4
if 32!=au{j=au
goto h
}
m.G0=c+32
if aY!=0{goto i
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
a9= *_i32(a,uint32(b)+32)
ba=0
*_u8(a,uint32(U+a9))=uint8(ba)
b:m.G0=b+48
return
a:return
c:aA= *(*int32)(unsafe.Add(a,_consts[55]))
Fn7880(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
d:aC= *(*int32)(unsafe.Add(a,_consts[66]))
Fn11514(m,aC,1,9435437,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
e:aF= *(*int32)(unsafe.Add(a,_consts[66]))
Fn11514(m,aF,2,8840173,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
f:aI= *(*int32)(unsafe.Add(a,_consts[66]))
Fn11514(m,aI,3,8837946,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
i:Fn11415(m,i)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *(*int32)(unsafe.Add(a,_consts[66]))
a7=Fn11970(m,a6,8647430,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
goto b
}
func Fn7970(m*base.Module,l0 int32,l1 int32){a:=m.M
var b0,q,b1,b2,b3,b4,b5,b6,b7,b8,u,b9,T,U,ca,d int32
var ar,V,as,ag,cb,at,cc,au,W,av,cd,ce,aw,ax,ay,c int32
var cf,az,aA,aB,X,t,aC,ah,aD,r,aE,ai,aF,Y,aG,aH int32
var aI,aJ,aj,ak,aK,aL,aM,aN,aO,aP,aQ,aR,al,am,aS,aT int32
var aU,cg int32
var s,ch,ci,cj,ck,cl,cm,cn,co,v,h,cp,cq,o,an,aV int64
var e,aW,b,w,cr,x,f,y,i,cs,p,ct,z,A,j,cu int64
var cv,B,k,cw,Z,C,l,cx,cy,L,D,n,aX,aY,g,cz int64
var cA,aZ,a0,a1,a2,a3,a4,cB,cC,N,a5,a6,a7,a8,E,cD int64
var cE,a9,ba,bb,bc,F,bd,be,bf,bg,cF,cG,bh,bi,bj,bk int64
var G,H,bl,bm,bn,bo,cH,cI,cJ,bp,bq,I,br,bs,bt,bu int64
var bv,bw,J,cK,cL,cM,bx,by,bz,bA,cN,cO,bB,bC,bD,bE int64
var bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,ao,K,aa,cP,O int64
var bQ,cQ,cR,bR,ap,cS,ab,cT,bS,bT,cU,P,bU,cV,cW,bV int64
var bW,cX,Q,cY,bX,cZ,bY,c0,ac,c1,c2,R,c3,c4,c5,ad int64
var c6,c7,ae,c8,c9,S,da,db,dc,af,dd,de,bZ,aq,df,dg int64
var dh,di,dj,dk,dl,dm int64
b0=m.G0
q=b0-16
m.G0=q
b1= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(q)+4)=q+8
*_i32(a,uint32(q))=q+12
b2=Fn11538(m,b1,8635180,q)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2== -1{goto c
}
b6= *_i32(a,uint32(q)+8)
if b6!=32{goto d
}
u=Fn11440(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(u)+16)=32
s=0
*_i64(a,uint32(u)+8)=s
*_i64(a,uint32(u))=94489280513
T=u+20
U= *_i32(a,uint32(q)+12)
ca=m.G0
d=ca-128
m.G0=d
*_i64(a,uint32(d)+64)=s
*_i64(a,uint32(d)+72)=s
*_i64(a,uint32(d)+80)=s
*_i64(a,uint32(d)+88)=s
*_i64(a,uint32(d)+32)=s
*_i64(a,uint32(d)+40)=s
*_i64(a,uint32(d)+48)=s
*_i64(a,uint32(d)+56)=s
ch= *(*int64)(unsafe.Add(a,_consts[67]))
*_i64(a,uint32(d)+96)=ch
ci= *(*int64)(unsafe.Add(a,_consts[68]))
*_i64(a,uint32(d)+104)=ci
cj= *(*int64)(unsafe.Add(a,_consts[69]))
*_i64(a,uint32(d)+112)=cj
ck= *(*int64)(unsafe.Add(a,_consts[70]))
*_i64(a,uint32(d)+120)=ck
cl= *_i64(a,uint32(U))
*_i64(a,uint32(d))=cl
cm= *_i64(a,uint32(U)+8)
*_i64(a,uint32(d)+8)=cm
cn= *_i64(a,uint32(U)+16)
*_i64(a,uint32(d)+16)=cn
co= *_i64(a,uint32(U)+24)
*_i64(a,uint32(d)+24)=co
ar=0
V=ar
as=ar
e:ag=d- -64+V
cb=int32(*_u8(a,uint32(ag)))
at=d+V
cc=int32(*_u8(a,uint32(at)))
au=cb-(as+cc)
*_u8(a,uint32(ag))=uint8(au)
W=1
av=ag+W
cd=int32(*_u8(a,uint32(av)))
ce=int32(*_u8(a,uint32(at+W)))
aw=8
ax=cd-(ce+int32(uint32(au)>>(uint(aw)%32))&W)
*_u8(a,uint32(av))=uint8(ax)
ay=V+2
if ay!=64{V=ay
as=int32(uint32(ax)>>(uint(aw)%32))&W
goto e
}
c=d- -64
cf= *_i32(a,uint32(c+60))
az=3
v=base.I64_extend_i32_u(int32(uint32(cf)>>(uint(az)%32)))
h= -683901
cp=int64(*_u16(a,uint32(c+42)))
aA=c+44
cq=int64(*_u8(a,uint32(aA)))
o=16
an=2031616
aV=v*h+(cp|cq<<(uint(o)%64)&an)
e= -1048576
aW=aV-e
b=21
aB= *_i32(a,uint32(aA))
X=5
t=2097151
w=aW>>(uint(b)%64)+base.I64_extend_i32_u(int32(uint32(aB)>>(uint(X)%32))&t)
aC=c+49
cr=int64(*_u32(a,uint32(aC)))
x=7
f=2097151
y=int64(uint64(cr)>>(uint(x)%64))&f
i= -997805
ah=c+23
aD= *_i32(a,uint32(ah))
r=24
aE=c+27
cs=int64(*_u8(a,uint32(aE)))
p=8
ai=c+28
ct=int64(*_u8(a,uint32(ai)))
z=2
aF= *_i32(a,uint32(c+52))
Y=4
A=base.I64_extend_i32_u(int32(uint32(aF)>>(uint(Y)%32))&t)
j=654183
cu=int64(*_u8(a,uint32(c+48)))
cv=int64(*_u8(a,uint32(aC)))
B=int64(uint64(base.I64_extend_i32_u(int32(uint32(aB)>>(uint(r)%32)))|cu<<(uint(p)%64)|cv<<(uint(o)%64))>>(uint(z)%64))&f
k=136657
aG=c+57
cw=int64(*_u32(a,uint32(aG)))
Z=6
C=int64(uint64(cw)>>(uint(Z)%64))&f
l=666643
cx=int64(*_u8(a,uint32(c+56)))
cy=int64(*_u8(a,uint32(aG)))
L=1
D=int64(uint64(base.I64_extend_i32_u(int32(uint32(aF)>>(uint(r)%32)))|cx<<(uint(p)%64)|cy<<(uint(o)%64))>>(uint(L)%64))&f
n=470296
aX=y*i+int64(uint64(base.I64_extend_i32_u(int32(uint32(aD)>>(uint(r)%32)))|cs<<(uint(p)%64)|ct<<(uint(o)%64))>>(uint(z)%64))&f+A*j+B*k+C*l+D*n
aY=aX-e
g= -2097152
aH=c+21
cz=int64(*_u16(a,uint32(aH)))
cA=int64(*_u8(a,uint32(ah)))
aZ=y*n+(cz|cA<<(uint(o)%64)&an)+A*l+B*j
a0=aZ-e
a1=base.I64_extend_i32_u(int32(uint32(aD)>>(uint(X)%32))&t)+y*j+A*n+B*i+D*l+int64(uint64(a0)>>(uint(b)%64))
a2=a1-e
a3=w*h+aX-aY&g+a2>>(uint(b)%64)
a4=a3-e
aI=c+36
aJ= *_i32(a,uint32(aI))
cB=int64(*_u8(a,uint32(c+40)))
cC=int64(*_u8(a,uint32(c+41)))
N=3
aj=6
a5=base.I64_extend_i32_u(int32(uint32(aJ)>>(uint(aj)%32))&t)+v*i+C*k+D*h
a6=a5-e
a7=v*k+int64(uint64(base.I64_extend_i32_u(int32(uint32(aJ)>>(uint(r)%32)))|cB<<(uint(p)%64)|cC<<(uint(o)%64))>>(uint(N)%64))+C*h+a6>>(uint(b)%64)
a8=a7-e
E=aV-aW&g+a8>>(uint(b)%64)
ak=c+15
aK= *_i32(a,uint32(ak))
aL=c+19
cD=int64(*_u8(a,uint32(aL)))
aM=c+20
cE=int64(*_u8(a,uint32(aM)))
a9=base.I64_extend_i32_u(int32(uint32(aK)>>(uint(aj)%32))&t)+B*l
ba=a9-e
bb=y*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(aK)>>(uint(r)%32)))|cD<<(uint(p)%64)|cE<<(uint(o)%64))>>(uint(N)%64))+B*n+int64(uint64(ba)>>(uint(b)%64))
bc=bb-e
F=a7-a8&g
bd=aZ-a0&17592183947264+int64(uint64(bc)>>(uint(b)%64))+w*i+E*k+F*h
be=bd-e
bf=a1+w*k-a2&g+E*h+be>>(uint(b)%64)
bg=bf-e
aN=c+31
aO= *_i32(a,uint32(aN))
cF=int64(*_u8(a,uint32(c+35)))
cG=int64(*_u8(a,uint32(aI)))
bh=base.I64_extend_i32_u(int32(uint32(aO)>>(uint(Y)%32))&t)+y*h+A*k+v*n+C*j+D*i
bi=bh-e
bj=A*h+int64(uint64(base.I64_extend_i32_u(int32(uint32(aO)>>(uint(r)%32)))|cF<<(uint(p)%64)|cG<<(uint(o)%64))>>(uint(L)%64))&f+v*j+C*i+D*k+bi>>(uint(b)%64)
bk=bj-e
G=a5-a6&g+bk>>(uint(b)%64)
H=bj-bk&g
bl=a9-ba&8796090925056+w*n+E*j+F*i+G*k+H*h
bm=bl-e
bn=bb-bc&9223372036852678656+w*j+E*i+F*k+G*h+bm>>(uint(b)%64)
bo=bn-e
aP=c+10
aQ= *_i32(a,uint32(aP))
aR=c+14
cH=int64(*_u8(a,uint32(aR)))
cI=int64(*_u8(a,uint32(ak)))
cJ=int64(*_u32(a,uint32(ai)))
bp=y*k+int64(uint64(cJ)>>(uint(x)%64))&f+A*i+B*h+v*l+C*n+D*j+aY>>(uint(b)%64)
bq=bp-e
I=bh-bi&g+bq>>(uint(b)%64)
br=base.I64_extend_i32_u(int32(uint32(aQ)>>(uint(Y)%32))&t)+E*l+F*n+G*j+H*i+I*k
bs=br-e
bt=w*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(aQ)>>(uint(r)%32)))|cH<<(uint(p)%64)|cI<<(uint(o)%64))>>(uint(L)%64))&f+E*n+F*j+G*i+H*k+I*h+bs>>(uint(b)%64)
bu=bt-e
bv=bp-bq&g+a4>>(uint(b)%64)
bw=bv-e
J=bw>>(uint(b)%64)
al=c+7
cK=int64(*_u32(a,uint32(al)))
am=c+2
aS= *_i32(a,uint32(am))
aT=c+aj
cL=int64(*_u8(a,uint32(aT)))
cM=int64(*_u8(a,uint32(al)))
bx=G*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(aS)>>(uint(r)%32)))|cL<<(uint(p)%64)|cM<<(uint(o)%64))>>(uint(z)%64))&f+H*n+I*j
by=bx-e
bz=F*l+int64(uint64(cK)>>(uint(x)%64))&f+G*n+H*j+I*i+by>>(uint(b)%64)
bA=bz-e
cN=int64(*_u16(a,uint32(c)))
cO=int64(*_u8(a,uint32(am)))
bB=I*l+(cN|cO<<(uint(o)%64)&an)
bC=bB-e
bD=base.I64_extend_i32_u(int32(uint32(aS)>>(uint(X)%32))&t)+H*l+I*n+bC>>(uint(b)%64)
bE=bD-e
bF=bB-bC&g+J*l
bG=J*n+bD-bE&g+bF>>(uint(b)%64)
bH=J*j+bx-by&g+bE>>(uint(b)%64)+bG>>(uint(b)%64)
bI=bz+J*i-bA&g+bH>>(uint(b)%64)
bJ=J*k+br-bs&g+bA>>(uint(b)%64)+bI>>(uint(b)%64)
bK=bt+J*h-bu&g+bJ>>(uint(b)%64)
bL=bl-bm&g+bu>>(uint(b)%64)+bK>>(uint(b)%64)
bM=bn-bo&g+bL>>(uint(b)%64)
bN=bd-be&g+bo>>(uint(b)%64)+bM>>(uint(b)%64)
bO=bf-bg&g+bN>>(uint(b)%64)
bP=a3-a4&g+bg>>(uint(b)%64)+bO>>(uint(b)%64)
ao=bP>>(uint(b)%64)+(bv-bw&g)
K=ao>>(uint(b)%64)
aa=K*l+bF&f
*_u8(a,uint32(c))=uint8(aa)
aU=1
cP=int64(uint64(aa)>>(uint(p)%64))
*_u8(a,uint32(c+aU))=uint8(cP)
O=K*n+bG&f+aa>>(uint(b)%64)
bQ=11
cQ=int64(uint64(O)>>(uint(bQ)%64))
*_u8(a,uint32(c+Y))=uint8(cQ)
cR=int64(uint64(O)>>(uint(N)%64))
*_u8(a,uint32(c+az))=uint8(cR)
bR=31
ap=5
cS=int64(uint64(aa)>>(uint(o)%64))&bR|O<<(uint(ap)%64)
*_u8(a,uint32(am))=uint8(cS)
ab=K*j+bH&f+O>>(uint(b)%64)
cT=int64(uint64(ab)>>(uint(Z)%64))
*_u8(a,uint32(aT))=uint8(cT)
bS=1572864
bT=19
cU=ab<<(uint(z)%64)|int64(uint64(O&bS)>>(uint(bT)%64))
*_u8(a,uint32(c+X))=uint8(cU)
P=K*i+bI&f+ab>>(uint(b)%64)
bU=9
cV=int64(uint64(P)>>(uint(bU)%64))
*_u8(a,uint32(c+9))=uint8(cV)
cW=int64(uint64(P)>>(uint(L)%64))
*_u8(a,uint32(c+8))=uint8(cW)
bV=2080768
bW=14
cX=P<<(uint(x)%64)|int64(uint64(ab&bV)>>(uint(bW)%64))
*_u8(a,uint32(al))=uint8(cX)
Q=K*k+bJ&f+P>>(uint(b)%64)
cY=int64(uint64(Q)>>12)
*_u8(a,uint32(c+12))=uint8(cY)
bX=4
cZ=int64(uint64(Q)>>(uint(bX)%64))
*_u8(a,uint32(c+11))=uint8(cZ)
bY=17
c0=Q<<(uint(bX)%64)|int64(uint64(P&1966080)>>(uint(bY)%64))
*_u8(a,uint32(aP))=uint8(c0)
ac=K*h+bK&f+Q>>(uint(b)%64)
c1=int64(uint64(ac)>>(uint(x)%64))
*_u8(a,uint32(aR))=uint8(c1)
c2=ac<<(uint(L)%64)|int64(uint64(Q&1048576)>>20)
*_u8(a,uint32(c+13))=uint8(c2)
R=bL&f+ac>>(uint(b)%64)
c3=int64(uint64(R)>>10)
*_u8(a,uint32(c+17))=uint8(c3)
c4=int64(uint64(R)>>(uint(z)%64))
*_u8(a,uint32(c+16))=uint8(c4)
c5=R<<(uint(Z)%64)|int64(uint64(ac&2064384)>>15)
*_u8(a,uint32(ak))=uint8(c5)
ad=bM&f+R>>(uint(b)%64)
c6=int64(uint64(ad)>>13)
*_u8(a,uint32(aM))=uint8(c6)
c7=int64(uint64(ad)>>(uint(ap)%64))
*_u8(a,uint32(aL))=uint8(c7)
ae=bN&f+ad>>(uint(b)%64)
*_u8(a,uint32(aH))=uint8(ae)
c8=ad<<(uint(N)%64)|int64(uint64(R&1835008)>>18)
*_u8(a,uint32(c+18))=uint8(c8)
c9=int64(uint64(ae)>>(uint(p)%64))
*_u8(a,uint32(c+22))=uint8(c9)
S=bO&f+ae>>(uint(b)%64)
da=int64(uint64(S)>>(uint(bQ)%64))
*_u8(a,uint32(c+25))=uint8(da)
db=int64(uint64(S)>>(uint(N)%64))
*_u8(a,uint32(c+r))=uint8(db)
dc=int64(uint64(ae)>>(uint(o)%64))&bR|S<<(uint(ap)%64)
*_u8(a,uint32(ah))=uint8(dc)
af=bP&f+S>>(uint(b)%64)
dd=int64(uint64(af)>>(uint(Z)%64))
*_u8(a,uint32(aE))=uint8(dd)
de=af<<(uint(z)%64)|int64(uint64(S&bS)>>(uint(bT)%64))
*_u8(a,uint32(c+26))=uint8(de)
bZ=af>>(uint(b)%64)
aq=bZ+ao&f
df=int64(uint64(aq)>>(uint(bY)%64))
*_u8(a,uint32(aN))=uint8(df)
dg=int64(uint64(aq)>>(uint(bU)%64))
*_u8(a,uint32(c+30))=uint8(dg)
dh=aq<<(uint(x)%64)|int64(uint64(af&bV)>>(uint(bW)%64))
*_u8(a,uint32(ai))=uint8(dh)
di=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bZ)+base.I32_wrap_i64(ao))>>(uint(aU)%32)))
*_u8(a,uint32(c+29))=uint8(di)
dj= *_i64(a,uint32(d)+88)
*_i64(a,uint32(T)+24)=dj
dk= *_i64(a,uint32(d)+80)
*_i64(a,uint32(T)+16)=dk
dl= *_i64(a,uint32(d)+72)
*_i64(a,uint32(T)+8)=dl
dm= *_i64(a,uint32(d)+64)
*_i64(a,uint32(T))=dm
m.G0=d+128
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=u
cg=0
*_u8(a,uint32(u)+52)=uint8(cg)
b:m.G0=q+16
return
a:return
c:b4= *(*int32)(unsafe.Add(a,_consts[55]))
Fn7880(m,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto b
d:b7= *(*int32)(unsafe.Add(a,_consts[66]))
Fn11514(m,b7,1,8839874,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto b
goto b
}
func Fn8103(m*base.Module,l0 int32)int32{a:=m.M
var ae,e,q,r,af,ag,c,s,H,ah,ai,I,aj,J,k,l int32
var g,ak,K,al,z,A,am,L,an,B,C,ao,N,t,O,h int32
var n,ap,aq,b,ar,as,at,au,P,av,aw,Q,R,ax,ay,S int32
var o,i,az,T,aA,D,E,aB,U,aC,F,G,aD,V,u,aE int32
var W,X,aF,v,w,aG,Y,aH,Z,aa,aI,aJ,p,x,ab,aK int32
var y,aL,ac,aM,aN,aO,aP,d,aQ,aR,aS,aT,aU,ad,aV,j int32
var aW,aX,aY,f int32
var aZ,a0 int64
_=ax
ae=m.G0
e=ae-16
m.G0=e
q= *_i32(a,uint32(l0)+48)
r=q-56
af=Fn8039(m,r)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
c= *_i32(a,uint32(af))
s=q-36
H= *_i32(a,uint32(s))
if H== -1{goto k
}
I=H
l:aj= *(*int32)(unsafe.Add(a,_consts[71]))
J=4
k=0
l= *_i32(a,uint32(c)+20)
g= *_i32(a,uint32(aj+I*12+J))
ak= *_i32(a,uint32(c)+8)
K=ak&J
if K!=0{goto m
}
if uint32(l)<=uint32(g){h=k
goto e
}
an= *_i32(a,uint32(c)+16)
B=g
C=an+g<<5+8
n:ao=int32(*_u8(a,uint32(C)))
if ao!=0{t=B
goto g
}
N=B+1
if l!=N{B=N
C=C+32
goto n
}
h=k
e:n=h
o:if n==0{goto p
}
ap=int32(*_u8(a,uint32(n)+8))
if ap!=12{b=n
goto h
}
aq= *_i32(a,uint32(n))
b=aq
h:ar=int32(*_u8(a,uint32(l0)+80))
if ar!=1{f=b
goto a
}
as=int32(*_u8(a,uint32(b)+8))
if as==10{f=b
goto a
}
at=int32(*_u8(a,uint32(q-48)))
if at!=8{f=b
goto a
}
au=int32(*_u8(a,uint32(q-29)))
if au&3!=0{f=b
goto a
}
P= *_i32(a,uint32(s))
if P== -1{goto q
}
Q=P
r:R=12
ax=0
ay= *(*int32)(unsafe.Add(a,_consts[71]))
S=4
o= *_i32(a,uint32(c)+20)
i= *_i32(a,uint32(ay+Q*R+S))
az= *_i32(a,uint32(c)+8)
T=az&S
if T!=0{goto s
}
if uint32(o)<=uint32(i){goto c
}
aC= *_i32(a,uint32(c)+16)
F=i
G=aC+i<<5+8
t:aD=int32(*_u8(a,uint32(G)))
if aD!=0{u=F
goto i
}
V=F+1
if o!=V{F=V
G=G+32
goto t
}
c:aF= *_i32(a,uint32(r))
v= *_i32(a,uint32(aF)+16)
w= *_i32(a,uint32(e)+12)
aG=m.G0
Y=aG-16
m.G0=Y
aH= *_i32(a,uint32(v)+128)
if aH!=0{goto u
}
v:aa=0
aI=int32(*_u8(a,uint32(w)+20))
if aI!=0{d=aa
goto d
}
aJ= *_i32(a,uint32(w)+16)
if aJ==0{d=aa
goto d
}
d= -1
d:m.G0=Y+16
if d==0{f=b
goto a
}
aQ= *_i32(a,uint32(d)+28)
if aQ&33554431==0{f=b
goto a
}
aR=int32(*_u8(a,uint32(d)+4))
if aR&128!=0{goto w
}
j=Fn11437(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
*_i64(a,uint32(j))=111669149697
a0= *_i64(a,uint32(b))
aX= *_i32(a,uint32(b)+8)
*_i32(a,uint32(j)+24)=0
*_i32(a,uint32(j)+16)=aX
*_i64(a,uint32(j)+8)=a0
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=j
Fn12096(m,j+24,d)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
f=b
a:m.G0=e+16
return f
b:return 0
k:Fn8050(m,c,r)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
ai= *_i32(a,uint32(s))
I=ai
goto l
g:if uint32(l)<=uint32(t){h=k
goto e
}
O= *_i32(a,uint32(c)+16)
if K!=0{goto x
}
h=O+t<<5
goto e
m:if uint32(l)<=uint32(g){h=k
goto e
}
al= *_i32(a,uint32(c)+16)
z=g
A=al+g<<4+8
y:am=int32(*_u8(a,uint32(A)))
if am!=0{t=z
goto g
}
L=z+1
if l!=L{z=L
A=A+16
goto y
}
h=k
goto e
x:n=O+t<<4
goto o
p:b=0
goto h
q:Fn8050(m,c,r)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
aw= *_i32(a,uint32(s))
Q=aw
goto r
i:if uint32(o)<=uint32(u){goto c
}
if T!=0{goto z
}
aE= *_i32(a,uint32(c)+16)
W=aE+u<<5
X= *_i32(a,uint32(W)+24)
if X!=0{goto A
}
aZ= *_i64(a,uint32(W)+16)
*_i64(a,0)=aZ
B:goto c
s:if uint32(o)<=uint32(i){goto c
}
aA= *_i32(a,uint32(c)+16)
D=i
E=aA+i<<4+8
C:aB=int32(*_u8(a,uint32(E)))
if aB!=0{u=D
goto i
}
U=D+1
if o!=U{D=U
E=E+16
goto C
}
goto c
z: *_i64(a,0)=base.I64_extend_i32_u(u)
goto B
A: *_i32(a,uint32(e+R))=X
goto c
D:p= *_i32(a,uint32(Z))
x= *_i32(a,uint32(p)+4)
if x&14==0{goto f
}
ab= *(*int32)(unsafe.Add(a,_consts[72]))
if ab==0{goto E
}
y=ab
F:aL= *_i32(a,uint32(p)+20)
if aL==y{goto f
}
if x&8!=0{goto G
}
H:if x&4!=0{goto I
}
aN= *_i32(a,uint32(p)+32)
aO= *_i32(a,uint32(aN)+20)
aP=Fn13547(m,aO,y)
a=m.M
if aP==0{goto j
}
f:d=p
goto d
u:Z=Fn13325(m,v+104,w)
a=m.M
if Z!=0{goto D
}
goto v
j:d= -1
goto d
E:aK=Fn12017(m)
a=m.M
y=aK
goto F
G:ac=Fn13546(m,y,v,w)
a=m.M
if ac!=0{goto J
}
if x&1!=0{goto f
}
goto H
J:d=ac
goto d
I:aM= *_i32(a,uint32(p)+20)
if aM!=v{d=0
goto d
}
goto j
w:aS= *_i32(a,uint32(d)+20)
aT= *_i32(a,uint32(aS)+4)
*_i32(a,uint32(e))=aT
aU= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+4)=aU
ad=0
Fn13876(m,ad,9199522,e)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
f=ad
goto a
}
func Fn8933(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,n,b,c,o,p,q,e,h,r,s,i,t,u,v,w int32
var x,y,z,A,B,C,D,f,j,E,g,F,k,G,H,l int32
_=G
d=0
n=m.G0
b=n-592
m.G0=b
*_i32(a,uint32(b)+588)=d
c=Fn8927(m,l0,l1,d,l3,d,b+588,d,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{goto e
}
e= *_i32(a,uint32(b)+588)
h= *_i32(a,uint32(e)+24)
if h==0{goto f
}
*_i32(a,uint32(b)+48)=h
Fn11224(m,c,9835723,b+48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i=0
*_u8(a,uint32(b)+64)=uint8(i)
t=Fn11221(m,c,b- -64,511,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto c
}
g:v=int32(*_u8(a,uint32(b)+64))
if 9<uint32((v-48)&255){goto b
}
w=int32(*_u8(a,uint32(b)+65))
if 9<uint32((w-48)&255){goto b
}
x=int32(*_u8(a,uint32(b)+66))
if 9<uint32((x-48)&255){goto b
}
y=int32(*_u8(a,uint32(b)+67))
if y==32{goto d
}
b:z=Fn11221(m,c,b- -64,511,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto g
}
c: *_i32(a,uint32(b)+32)=b- -64
Fn11192(m,l0,l3,l2,2,1,24,8627484,b+32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=e
h:if f==0{goto i
}
j=f
j:Fn9589(m,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
i:g=0
if c==g{l=g
goto k
}
k=g
l:G=Fn11207(m,c,3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l=k
k:m.G0=b+592
return l
m:Fn9589(m,e)
a=m.M
F=m.ExcPending
if F==0{k=1
goto l
}
a:return 0
e: *_i32(a,uint32(b))=l1
Fn11192(m,l0,l3,l2,2,1,66,8614134,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+588)
f=q
goto h
f: *_i32(a,uint32(b)+16)=l1
Fn11192(m,l0,l3,l2,2,1,19,8616039,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j=e
goto j
d:B=Fn37981(m,b- -64,0,10)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 4294967195<uint32(B-300){goto m
}
goto c
goto d
}
func Fn8936(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,n,b,c,o,p,q,e,h,r,s,i,t,u,v,w int32
var x,y,z,A,B,C,D,f,j,E,g,F,k,G,H,l int32
_=G
d=0
n=m.G0
b=n-592
m.G0=b
*_i32(a,uint32(b)+588)=d
c=Fn8927(m,l0,l1,d,l3,d,b+588,d,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{goto e
}
e= *_i32(a,uint32(b)+588)
h= *_i32(a,uint32(e)+24)
if h==0{goto f
}
*_i32(a,uint32(b)+48)=h
Fn11224(m,c,9835734,b+48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i=0
*_u8(a,uint32(b)+64)=uint8(i)
t=Fn11221(m,c,b- -64,511,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto c
}
g:v=int32(*_u8(a,uint32(b)+64))
if 9<uint32((v-48)&255){goto b
}
w=int32(*_u8(a,uint32(b)+65))
if 9<uint32((w-48)&255){goto b
}
x=int32(*_u8(a,uint32(b)+66))
if 9<uint32((x-48)&255){goto b
}
y=int32(*_u8(a,uint32(b)+67))
if y==32{goto d
}
b:z=Fn11221(m,c,b- -64,511,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto g
}
c: *_i32(a,uint32(b)+32)=b- -64
Fn11192(m,l0,l3,l2,2,1,27,8635152,b+32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=e
h:if f==0{goto i
}
j=f
j:Fn9589(m,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
i:g=0
if c==g{l=g
goto k
}
k=g
l:G=Fn11207(m,c,3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l=k
k:m.G0=b+592
return l
m:Fn9589(m,e)
a=m.M
F=m.ExcPending
if F==0{k=1
goto l
}
a:return 0
e: *_i32(a,uint32(b))=l1
Fn11192(m,l0,l3,l2,2,1,66,8614134,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+588)
f=q
goto h
f: *_i32(a,uint32(b)+16)=l1
Fn11192(m,l0,l3,l2,2,1,19,8616039,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j=e
goto j
d:B=Fn37981(m,b- -64,0,10)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 4294967195<uint32(B-300){goto m
}
goto c
goto d
}
func Fn9195(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,D,d,s,E,t,F,u,n,G,H,v,w,I,x,y int32
var z,A,J,o,B,j,c,k,g,p,h,K,l,b,i,e int32
var q,C,f,L,N,O int32
r=0
D=m.G0
d=D-16
m.G0=d
s=1
E= *_i32(a,uint32(l0)+28)
if E!=s{goto f
}
n=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==6{goto g
}
v=1
w=Fn11520(m,n,v)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if w!=0{o=w
goto c
}
x=v
y=n
z=9
A=4
h:Fn11503(m,z,x,0,A,y)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
i:m.G0=d+16
return
c:B= *_i32(a,uint32(o)+16)
if B==0{goto j
}
j=20
c=0
k= -1
g=r
k:p=int32(*_u8(a,uint32(j+o)))
if uint32(p-97)<26{goto l
}
h=p
m:if 25<uint32(h-65){b=c
i=k
e=g
goto a
}
if c==0{goto n
}
l=int32(*_i8(a,uint32(h)+uint32(_consts[73])))
if k==l{b=c
i=k
e=g
goto a
}
if l==0{goto o
}
*_u8(a,uint32(d+8+c))=uint8(l)
b=c+1
i=l
e=g
a:if uint32(j-19)<uint32(B){goto p
}
d: *_u8(a,uint32(d)+8)=uint8(e)
if 3<uint32(b){goto e
}
q=b
q:C=4-q
if C==0{goto e
}
base.MemoryFill(m,d+8+q,int32(48),C)
e:f=Fn11437(m)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(f)+16)=4
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
N=0
*_u8(a,uint32(f)+24)=uint8(N)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
O= *_i32(a,uint32(d)+8)
*_i32(a,uint32(f)+20)=O
goto i
f:t=1
Fn11502(m,t,t)
a=m.M
F=m.ExcPending
if F==0{u=0
x=u
y=r
z=s
A=u
goto h
}
b:return
g:H= *_i32(a,uint32(n))
o=H
goto c
j:q=0
goto q
l:h=p&95
goto m
n:K=int32(*_i8(a,uint32(h)+uint32(_consts[73])))
b=1
i=K
e=h
goto a
o:b=c
i=0
e=g
goto a
p:if uint32(b)<4{j=j+1
c=b
k=i
g=e
goto k
}
goto d
goto d
}
func Fn9596(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,c,C,p,D,d,E,i,F,G,q,H,I,r,e,b int32
var J,K,f,L,s,N,j,k,t,u,v,g,w,h,x,O int32
var l,P,n,y,z,Q,R,A,S,T,o,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag int32
B=m.G0
c=B-16
m.G0=c
C= *_i32(a,uint32(l0)+28)
if C!=3{goto g
}
i=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==6{goto h
}
q=Fn11520(m,i,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if q!=0{r=q
goto f
}
Fn11503(m,9,1,0,4,i)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:m.G0=c+16
return
g:p=3
Fn11502(m,p,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
E=m.ExcPending
if E==0{goto b
}
a:return
f:e=l0- -64
b= *(*int32)(unsafe.Add(a,_consts[74]))
J=int32(*_u8(a,uint32(l0)+72))
if J==8{goto i
}
l=b
j:if l!=0{goto k
}
Fn11503(m,9,2,0,18,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
h:G= *_i32(a,uint32(i))
r=G
goto f
c:U= *(*int32)(unsafe.Add(a,_consts[75]))
V= *_i32(a,uint32(l0)+16)
Fn11636(m,U,V,8450068,7,r)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[55]))
if X!=0{goto b
}
Y= *(*int32)(unsafe.Add(a,_consts[75]))
Z= *_i32(a,uint32(l0)+16)
aa= *(*int32)(unsafe.Add(a,_consts[76]))
ab= *_i32(a,uint32(aa)+20)
Fn11630(m,Y,Z,ab,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[55]))
if ad!=0{goto b
}
*_i32(a,uint32(c)+8)=o
ae= *(*int32)(unsafe.Add(a,_consts[75]))
af= *_i32(a,uint32(l0)+16)
Fn11631(m,ae,af,8911993,7,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
l:o=2
goto c
k:S= *_i32(a,uint32(l)+4)
Fn11503(m,3,2,S+20,0,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
d:n=int32(*_u8(a,uint32(l0)+88))
if n==3{o=n
goto c
}
if n==2{goto l
}
y=l0+80
z=Fn11523(m,y,3)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if z==2{goto m
}
if z!=0{goto n
}
A=2
o:o=A
goto c
i:if b==0{goto d
}
K= *_i32(a,uint32(e))
f= *_i32(a,uint32(K)+16)
if f==b{goto d
}
L=int32(*_u8(a,uint32(b)+16))
if L&1!=0{goto p
}
v=f
q:g= *_i32(a,uint32(v)+8)
w=base.B2i32(g==b)
if g==b{h=w
goto e
}
if g!=0{v=g
goto q
}
h=w
e:x=h
r:if x!=0{goto d
}
O= *(*int32)(unsafe.Add(a,_consts[74]))
l=O
goto j
p:s= *_i32(a,uint32(f)+312)
if s==0{goto s
}
N= *_i32(a,uint32(f)+328)
j=N
k=s-1
t:t= *_i32(a,uint32(j))
u=base.B2i32(t==b)
if t==b{h=u
goto e
}
if k!=0{j=j+4
k=k-1
goto t
}
h=u
goto e
s:x=0
goto r
m:Fn11503(m,9,3,0,2,y)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
n:A=3
goto o
}
func Fn9690(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,k,t,u,g,v,w,x,y,z,A,B,C,l,h,b int32
var i,c,j,e,D,n,o,d,f,E,p,q,F,r int32
if l1!=0{goto g
}
h=l0
h:b= *_i32(a,uint32(h)+8)
if b==0{goto b
}
i= *_i32(a,uint32(h)+12)
if i==0{goto b
}
c=i-b
j=Fn37982(m,b,58,c)
a=m.M
if i==b{goto c
}
if j!=0{goto c
}
e=Fn11462(m,(c+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(e)+16)=c
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
n=e+20
if c!=0{goto i
}
j: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=e
o=0
*_u8(a,uint32(n+c))=uint8(o)
return o
d:return r
g:s=int32(*_u8(a,uint32(l0)+172))
if s==0{goto k
}
l:C= *_i32(a,uint32(l0)+168)
if C!=0{goto m
}
l=0
n:h=l0+l
goto h
k:k=l0+168
Fn9766(m,l0,k)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+168)
if u==0{goto e
}
g=l0+84
v=Fn9752(m,g,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{r= -1
goto d
}
x= *_i32(a,uint32(k))
y=Fn9770(m,g,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto e
}
Fn9780(m,g,23633176)
a=m.M
A=m.ExcPending
if A==0{base.MemoryFill(m,g,int32(0),int32(84))
return-1
}
a:return 0
e:B=1
*_u8(a,uint32(l0)+172)=uint8(B)
goto l
m:l=84
goto n
b: *_i32(a,uint32(l2)+8)=1
r=0
goto d
c:if j==0{goto f
}
d=j-b
if d<=0{goto f
}
f=Fn11462(m,(d+28)&-8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
p=f+20
if d!=0{goto o
}
p: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=f
q=0
*_u8(a,uint32(d+p))=uint8(q)
return q
i:base.MemoryCopy(m,n,b,c)
goto j
f: *_i32(a,uint32(l2)+8)=6
F= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(l2))=F
return 0
o:base.MemoryCopy(m,p,b,d)
goto p
}
func Fn9767(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,f,g,r,d,h,A,B,U,V,C,W,s,D,X,t int32
var E,F,Y,G,Z,H,b,I,c,i,j,J,K,e,k,L int32
var u,v,N,aa,w,O,P,Q,l,x,n,o,p,ab,R,ac int32
var S,ad,T,ae,y,z int32
q=0
if l0==q{goto c
}
f= *_i32(a,uint32(l1))
if f==0{goto c
}
g=f-l0
if 3<=uint32(g){goto f
}
e=q
k=l0
g:if uint32(g)<=uint32(e){z=k
goto d
}
L=(f-(l0+e))&3
if L==0{goto h
}
u=k
v=e
N=L
i:aa=int32(*_u8(a,uint32(l0+v)))
*_u8(a,uint32(u))=uint8(aa)
w=1
O=v+w
P=u+w
Q=N-w
if Q!=0{u=P
v=O
N=Q
goto i
}
l=P
x=O
j:if 4294967292<uint32(e-f+l0){z=l
goto d
}
n=0
k:o=n+l
p=n+(l0+x)
ab=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(o))=uint8(ab)
R=1
ac=int32(*_u8(a,uint32(p+R)))
*_u8(a,uint32(o+R))=uint8(ac)
S=2
ad=int32(*_u8(a,uint32(p+S)))
*_u8(a,uint32(o+S))=uint8(ad)
T=3
ae=int32(*_u8(a,uint32(p+T)))
*_u8(a,uint32(o+T))=uint8(ae)
y=n+4
if uint32(x+y)<uint32(g){n=y
goto k
}
z=y+l
d: *_i32(a,uint32(l1))=z
c:return
f:r=q
d=l0
h=2
l:A=l0+r
B=int32(*_u8(a,uint32(A)))
if B!=37{goto m
}
U=int32(*_i8(a,uint32(l0+h)))
V=int32(*_i8(a,uint32(A+1)))
C=(V-48)&255
if uint32(C)<=54{goto n
}
s=0
o:D=(U-48)&255
if uint32(D)<=54{goto p
}
t=0
q:E=s<<4+t
F=E-45
if uint32(F)<=81{goto r
}
G=0
s:if G!=0{goto t
}
Z=37
*_u8(a,uint32(d))=uint8(Z)
switch s{case 0:H=48
goto u
case 1:goto v
case 2:goto w
case 3:goto x
case 4:goto y
case 5:goto z
case 6:goto A
case 7:goto B
case 8:goto C
case 9:goto D
case 10:goto E
case 11:goto F
case 12:goto G
case 13:goto H
case 14:goto I
default:}
H=70
u:b=H
a: *_u8(a,uint32(d)+1)=uint8(b)
switch t{case 0:I=48
goto J
case 1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
case 5:goto O
case 6:goto P
case 7:goto Q
case 8:goto R
case 9:goto S
case 10:goto T
case 11:goto U
case 12:goto V
case 13:goto W
case 14:goto X
default:}
I=70
J:c=I
b: *_u8(a,uint32(d)+2)=uint8(c)
i=h
j=d+3
e:J=i+1
K=i+3
if uint32(K)<uint32(g){r=J
d=j
h=K
goto l
}
e=J
k=j
goto g
m: *_u8(a,uint32(d))=uint8(B)
i=r
j=d+1
goto e
n:W=int32(*_u8(a,uint32(C)+uint32(_consts[77])))
s=W
goto o
p:X=int32(*_u8(a,uint32(D)+uint32(_consts[77])))
t=X
goto q
r:Y=int32(*_u8(a,uint32(F)+uint32(_consts[78])))
G=Y
goto s
t: *_u8(a,uint32(d))=uint8(E)
i=h
j=d+1
goto e
I:b=69
goto a
H:b=68
goto a
G:b=67
goto a
F:b=66
goto a
E:b=65
goto a
D:b=57
goto a
C:b=56
goto a
B:b=55
goto a
A:b=54
goto a
z:b=53
goto a
y:b=52
goto a
x:b=51
goto a
w:b=50
goto a
v:b=49
goto a
X:c=69
goto b
W:c=68
goto b
V:c=67
goto b
U:c=66
goto b
T:c=65
goto b
S:c=57
goto b
R:c=56
goto b
Q:c=55
goto b
P:c=54
goto b
O:c=53
goto b
N:c=52
goto b
M:c=51
goto b
L:c=50
goto b
K:c=49
goto b
h:l=k
x=e
goto j
}
func Fn10072(m*base.Module,l0 int32)int32{a:=m.M
var N,O,P,b,r,c,Q,j,s,t,d,R,k,u,l,S int32
var T,v,e,U,n,w,x,V,y,f,W,o,z,X,A,Y int32
var B,g,Z,p,C,aa,D,ab,E,h,ac,q,F,ad,ae,af int32
var ag,G,H,I,ah,ai,i,aj,J,ak,al,am,an,ao,ap,aq int32
var ar,as,at,au,av,aw,ax,ay,az,aA,K,aB,aC,aD,aE int32
var L int64
_,_=O,aD
N=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if N!=1{goto b
}
O=28081976
P= *(*int32)(unsafe.Add(a,_consts[80]))
*(*int64)(unsafe.Add(a,_consts[80]))=2
b=Fn38022(m,24)
a=m.M
L=0
*_i64(a,uint32(b)+4)=L
*_i32(a,uint32(b))=8905105
*_i64(a,uint32(b)+12)=L
*_i32(a,uint32(b)+20)=0
r=0
c=Fn38022(m,20)
a=m.M
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8565601
Q=Fn9952(m,9413470,24)
a=m.M
*_i32(a,uint32(c)+16)=r
*_i32(a,uint32(c)+12)=r
*_i32(a,uint32(c)+8)=Q
j=b+8
e:s= *_i32(a,uint32(j))
if s!=0{j=s+12
goto e
}
*_i32(a,uint32(j))=c
t=0
d=Fn38022(m,20)
a=m.M
*_i32(a,uint32(d)+4)=12
*_i32(a,uint32(d))=8835609
R=Fn9952(m,8835622,30)
a=m.M
*_i32(a,uint32(d)+16)=t
*_i32(a,uint32(d)+12)=t
*_i32(a,uint32(d)+8)=R
k=b+8
f:u= *_i32(a,uint32(k))
if u!=0{k=u+12
goto f
}
*_i32(a,uint32(k))=d
l= *(*int32)(unsafe.Add(a,_consts[81]))
if l==0{goto c
}
S= *(*int32)(unsafe.Add(a,_consts[82]))
if S==0{goto c
}
T=Fn37997(m,l)
a=m.M
v=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=7
*_i32(a,uint32(e))=9008392
U=Fn9952(m,l,T)
a=m.M
*_i32(a,uint32(e)+16)=v
*_i32(a,uint32(e)+12)=v
*_i32(a,uint32(e)+8)=U
n=b+8
g:w= *_i32(a,uint32(n))
if w!=0{n=w+12
goto g
}
*_i32(a,uint32(n))=e
x= *(*int32)(unsafe.Add(a,_consts[82]))
V=Fn37997(m,x)
a=m.M
y=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=14
*_i32(a,uint32(f))=9020201
W=Fn9952(m,x,V)
a=m.M
*_i32(a,uint32(f)+16)=y
*_i32(a,uint32(f)+12)=y
*_i32(a,uint32(f)+8)=W
o=b+8
h:z= *_i32(a,uint32(o))
if z!=0{o=z+12
goto h
}
*_i32(a,uint32(o))=f
c:X= *(*int32)(unsafe.Add(a,_consts[80]))
A= *_i32(a,uint32(X<<2)+uint32(_consts[83]))
Y=Fn37997(m,A)
a=m.M
B=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=6
*_i32(a,uint32(g))=8530283
Z=Fn9952(m,A,Y)
a=m.M
*_i32(a,uint32(g)+16)=B
*_i32(a,uint32(g)+12)=B
*_i32(a,uint32(g)+8)=Z
p=b+8
i:C= *_i32(a,uint32(p))
if C!=0{p=C+12
goto i
}
*_i32(a,uint32(p))=g
aa= *(*int32)(unsafe.Add(a,_consts[84]))
D= *_i32(a,uint32(aa<<2)+uint32(_consts[85]))
ab=Fn37997(m,D)
a=m.M
E=0
h=Fn38022(m,20)
a=m.M
*_i32(a,uint32(h)+4)=6
*_i32(a,uint32(h))=8711517
ac=Fn9952(m,D,ab)
a=m.M
*_i32(a,uint32(h)+16)=E
*_i32(a,uint32(h)+12)=E
*_i32(a,uint32(h)+8)=ac
q=b+8
j:F= *_i32(a,uint32(q))
if F!=0{q=F+12
goto j
}
*_i32(a,uint32(q))=h
Fn10068(m,l0,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=m.G0
af=m.G4
if ae-af<65536{goto k
}
ag=m.G0
m.G0=ag-32
G= *_i32(a,uint32(b)+16)
if G!=0{goto l
}
m:H= *_i32(a,uint32(b)+12)
if H!=0{goto n
}
o:I= *_i32(a,uint32(b)+8)
if I!=0{goto p
}
q:ah= *_i32(a,uint32(b)+20)
if ah!=0{goto r
}
s:i= *_i32(a,uint32(b)+4)
if i!=0{goto t
}
u:Fn38023(m,b)
a=m.M
ak=m.G0
m.G0=ak+32
if P==6{goto b
}
Fn10071(m,l0,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b:am=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if am==1{goto v
}
w:K= *(*int32)(unsafe.Add(a,_consts[82]))
if K!=0{goto x
}
y:aB=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if aB==1{goto z
}
A: *(*int64)(unsafe.Add(a,_consts[86]))=0
aE=0
*(*uint8)(unsafe.Add(a,_consts[79]))=uint8(aE)
return 1
a:return 0
k:base.Wasm_trap_unreachable()
for{}
l:Fn9997(m,G)
a=m.M
goto m
n:Fn9997(m,H)
a=m.M
goto o
p:Fn9998(m,I)
a=m.M
goto q
r:ai= *_i32(a,uint32(b))
Fn38023(m,ai)
a=m.M
goto s
t:aj= *_i32(a,uint32(i)+4)
if aj==0{goto d
}
J= *_i32(a,uint32(i))
if J==0{goto d
}
Fn38023(m,J)
a=m.M
d:Fn38023(m,i)
a=m.M
goto u
v:an= *_i32(a,uint32(l0)+8)
ao= *_i32(a,uint32(an)+28)
Fn38023(m,ao)
a=m.M
ap= *_i32(a,uint32(l0)+8)
Fn38023(m,ap)
a=m.M
aq= *_i32(a,uint32(l0)+28)
Fn9893(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l0)+44)
Fn9893(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l0)+32)
Fn9893(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l0)+40)
Fn9926(m,aw,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l0)+24)
Fn9893(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l0)+16)
Fn38023(m,aA)
a=m.M
*_i32(a,uint32(l0)+16)=0
goto w
x:Fn38023(m,K)
a=m.M
*(*int32)(unsafe.Add(a,_consts[82]))=0
goto y
z:aC= *(*int32)(unsafe.Add(a,_consts[87]))
aD=Fn14042(m,aC)
a=m.M
goto A
}
func Fn10301(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,Z,b,aa,ab,ac,ad,ae,af,ag,ah,f,c,e,o,r int32
var g,ai,G,s,t,H,aj,I,p,J,u,v,K,ak,L,q int32
var al,N,h,i,w,x,O,am,P,j,Q,R,k,y,z,A int32
var S,an,T,l,U,B,C,D,V,ao,W,n,X,d,E,Y int32
F=0
Z=m.G0
b=Z-32
m.G0=b
*_i32(a,uint32(b)+28)=F
*_i32(a,uint32(b)+24)=F
aa= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+16
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+20
ab=Fn11538(m,aa,8549570,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto f
}
if ab== -1{goto b
}
ad= *_i32(a,uint32(b)+28)
if ad==0{goto l
}
af= *_i32(a,uint32(b)+24)
if af==0{goto m
}
ah= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(ah-16))
if f==0{goto j
}
c= *_i32(a,uint32(b)+20)
e= *_i32(a,uint32(b)+16)
o= -1
if f==0{d=o
goto a
}
if c==0{d=o
goto a
}
if e==0{d=o
goto a
}
r= *_i32(a,uint32(f)+64)
if r==0{d=o
goto a
}
g=0
ai= *_i32(a,uint32(r)+4)
if ai!=1{d=g
goto a
}
G=9437078
if e==G{goto n
}
if e==0{goto o
}
s=e
t=G
p:H=int32(*_u8(a,uint32(s)))
aj=int32(*_u8(a,uint32(t)))
if H!=aj{goto q
}
I=1
if H!=0{s=s+I
t=t+I
goto p
}
p=1
g:if p!=0{goto r
}
R= *_i32(a,uint32(r)+44)
if R==0{d=g
goto a
}
k=R
s:y= *_i32(a,uint32(k)+8)
if y==c{goto t
}
if y==0{goto u
}
if c==0{goto v
}
z=y
A=c
w:S=int32(*_u8(a,uint32(z)))
an=int32(*_u8(a,uint32(A)))
if S!=an{goto x
}
T=1
if S!=0{z=z+T
A=A+T
goto w
}
l=1
c:if l==0{goto k
}
U= *_i32(a,uint32(k)+36)
if U==0{goto k
}
B= *_i32(a,uint32(U)+8)
if B==e{goto y
}
if B==0{goto z
}
if e==0{goto A
}
C=B
D=e
B:V=int32(*_u8(a,uint32(C)))
ao=int32(*_u8(a,uint32(D)))
if V!=ao{goto C
}
W=1
if V!=0{C=C+W
D=D+W
goto B
}
n=1
d:if n!=0{E=k
goto h
}
k:X= *_i32(a,uint32(k)+24)
if X!=0{k=X
goto s
}
d=g
a:Y=d
D:if Y!=1{goto j
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
f:return
l:Fn11516(m,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto f
}
goto b
m:Fn11516(m,2)
a=m.M
ag=m.ExcPending
if ag!=0{goto f
}
goto b
j: *_i32(a,uint32(l1)+8)=2
goto b
h: *_i32(a,uint32(f)+68)=E
Y=1
goto D
n:p=1
goto g
o:p=0
goto g
q:p=0
goto g
r:J=8565601
if c==J{goto E
}
if c==0{goto F
}
u=c
v=J
G:K=int32(*_u8(a,uint32(u)))
ak=int32(*_u8(a,uint32(v)))
if K!=ak{goto H
}
L=1
if K!=0{u=u+L
v=v+L
goto G
}
q=1
i:al= *_i32(a,uint32(f)+64)
N= *_i32(a,uint32(al)+48)
if N==0{d=g
goto a
}
h=N
I:i= *_i32(a,uint32(h)+12)
if q!=0{goto J
}
if i==0{goto K
}
L:if i==c{goto M
}
if i==0{goto N
}
if c==0{goto O
}
w=i
x=c
P:O=int32(*_u8(a,uint32(w)))
am=int32(*_u8(a,uint32(x)))
if O!=am{goto Q
}
P=1
if O!=0{w=w+P
x=x+P
goto P
}
j=1
e:if j!=0{E=h
goto h
}
K:Q= *_i32(a,uint32(h))
if Q!=0{h=Q
goto I
}
d=g
goto a
E:q=1
goto i
F:q=0
goto i
H:q=0
goto i
J:if i!=0{goto L
}
E=h
goto h
M:j=1
goto e
N:j=0
goto e
O:j=0
goto e
Q:j=0
goto e
t:l=1
goto c
u:l=0
goto c
v:l=0
goto c
x:l=0
goto c
y:n=1
goto d
z:n=0
goto d
A:n=0
goto d
C:n=0
goto d
}
func Fn10467(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,v,w,d,g,j,x,k,y,z,A,l int32
var c,B,C,h,D,n,e,E,F,G,H,I,J,o,K,p int32
var f,L,N,O,P,Q,R,S,q,T,i int32
var U,V int64
_,_,_=z,H,Q
r=m.G0
b=r-48
m.G0=b
*_i32(a,uint32(b)+44)=0
*_i64(a,uint32(b)+32)=0
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+32
t=Fn11538(m,s,8805093,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+44)
if v==0{goto e
}
f:d= *_i32(a,uint32(l0)+16)
g=d-32
j= *_i32(a,uint32(g))
if j==0{goto c
}
x=int32(*_u8(a,uint32(j)+14))
if x!=1{goto c
}
k=0
Fn13876(m,k,9049254,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+48
return
a:return
e:w= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(b)+44)=w
goto f
c:z=Fn10466(m,g,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
l=b+20
*_i32(a,uint32(l)+8)=0
*_i64(a,uint32(l))=0
c=Fn11470(m,1,16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i64(a,uint32(c))=4294967296
C= *_i32(a,uint32(b)+44)
h=Fn10522(m,C,c+8,b+20)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if h==0{goto g
}
J= *_i32(a,uint32(b)+32)
o=Fn37443(m,h,J,b+20)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if o==0{goto h
}
S=1
*_u8(a,uint32(c)+12)=uint8(S)
*_i32(a,uint32(c))=o
*_i32(a,uint32(g))=c
q=b+20
T= *_i32(a,uint32(q)+8)
Fn38023(m,T)
a=m.M
*_i32(a,uint32(q)+8)=0
i=3
d: *_i32(a,uint32(l1)+8)=i
goto b
g:n=d-8
e=b+20
E= *_i32(a,uint32(e))
*_i32(a,uint32(n))=E
F= *_i32(a,uint32(e)+4)
*_i32(a,uint32(d-4))=F
G= *_i32(a,uint32(e)+8)
Fn38023(m,G)
a=m.M
*_i32(a,uint32(e)+8)=0
H=Fn10433(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
U=int64(*_i32(a,uint32(n)))
*_i64(a,uint32(l1))=U
i=4
goto d
h:p=d-8
f=b+20
L= *_i32(a,uint32(f))
*_i32(a,uint32(p))=L
N= *_i32(a,uint32(f)+4)
*_i32(a,uint32(d-4))=N
O= *_i32(a,uint32(f)+8)
Fn38023(m,O)
a=m.M
*_i32(a,uint32(f)+8)=0
Fn37479(m,h)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn10433(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
V=int64(*_i32(a,uint32(p)))
*_i64(a,uint32(l1))=V
i=4
goto d
}
func Fn10890(m*base.Module,l0 int32){a:=m.M
var s,b,t,u,i,f,v,w,j,x,k,y,z,A,l,g int32
var c,B,n,d,o,C,p,D,E,F,h,q,r,G,H,e int32
var I,J,K,L int32
var N,O,P,Q,R int64
_=J
s=m.G0
b=s-32
m.G0=b
*_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)=0
t= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=t
*_i32(a,uint32(b)+4)=23668816
*_i32(a,uint32(b)+8)=9206813
u=m.G0
i=16
f=u-i
m.G0=f
*_i32(a,uint32(f)+12)=b
v= *(*int32)(unsafe.Add(a,_consts[88]))
m.T0[v].(func(*base.Module,int32,int32,int32))(m,b+i,9824091,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
m.G0=f+16
j= *_i32(a,uint32(b)+16)
if j!=0{goto b
}
c:Fn13748(m,b+16,44)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+16)
A= *_i32(a,uint32(b)+20)
l=z
g=A
d:c=l+g
N= *(*int64)(unsafe.Add(a,_consts[89]))
*_i64(a,uint32(c))=N
B= *(*int32)(unsafe.Add(a,_consts[90]))
*_i32(a,uint32(c)+40)=B
O= *(*int64)(unsafe.Add(a,_consts[91]))
*_i64(a,uint32(c)+32)=O
P= *(*int64)(unsafe.Add(a,_consts[92]))
*_i64(a,uint32(c)+24)=P
Q= *(*int64)(unsafe.Add(a,_consts[93]))
*_i64(a,uint32(c)+16)=Q
R= *(*int64)(unsafe.Add(a,_consts[94]))
*_i64(a,uint32(c)+8)=R
*_i32(a,uint32(b)+20)=g+44
n= *(*int32)(unsafe.Add(a,_consts[95]))
d=Fn37997(m,n)
a=m.M
o= *_i32(a,uint32(b)+16)
if o!=0{goto e
}
f:Fn13748(m,b+16,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+16)
F= *_i32(a,uint32(b)+20)
h=F
q=E
g:if d!=0{goto h
}
i:r= *_i32(a,uint32(b)+16)
if r!=0{goto j
}
e=0
k:m.G0=b+32
I=Fn37997(m,e)
a=m.M
J=Fn10962(m,e,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn11415(m,e)
a=m.M
L=m.ExcPending
if L==0{return
}
a:return
b:x= *_i32(a,uint32(b)+24)
k= *_i32(a,uint32(b)+20)
if 44<uint32(x-k){l=j
g=k
goto d
}
goto c
e:C= *_i32(a,uint32(b)+24)
p= *_i32(a,uint32(b)+20)
if uint32(d)<uint32(C-p){h=p
q=o
goto g
}
goto f
h:base.MemoryCopy(m,h+q,n,d)
goto i
j:G=0
*_u8(a,uint32(h+r+d))=uint8(G)
H= *_i32(a,uint32(b)+16)
e=H
goto k
}
func Fn10913(m*base.Module,l0 int64,l1 int32){a:=m.M
var br,b,c,bs,W,X,Y,n,A,o,B,C,f,Z,bt,bu int32
var aa,p,q,D,ab,E,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var F,am,G,an,ao,ap,aq,bv,ar,g,as,at,au,bw,bx,d int32
var by,av,aw,ax,r,H,s,I,J,h,ay,bz,bA,az,t,u int32
var K,aA,L,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,N,aL,O int32
var aM,aN,aO,aP,bB,aQ,i,aR,aS,aT,bC,bD,e,bE,aU,aV int32
var aW,v,P,w,Q,R,j,aX,bF,bG,aY,x,y,S,aZ,T int32
var a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,U,ba,V,bb,bc,bd int32
var be,bH,bf,k,bg,bI,bJ,bK,l,bL,bh,bi,bM,bj,z,bN int32
var bO,bP,bk,bl,bQ,bR,bm,bn,bS,bT,bU,bV,bW int32
var bo,bp,bX,bY,bq,bZ int64
_,_,_,_=bL,bQ,bS,bV
br=m.G0
b=br-4288
m.G0=b
bo=l0-1
if 5<uint64(bo){goto b
}
switch base.I32_wrap_i64(bo)-1{case 0:goto l
case 1:goto m
case 2,3:goto b
case 4:goto n
default:}
c=Fn11471(m,l1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
W=0
if c==W{goto o
}
X= -4
Y=X-c
n=W
A=c+3
o=c+4
B=X
C=Y
p:f=c+n
Z=int32(*_u8(a,uint32(f)))
if Z!=58{goto q
}
bt=int32(*_u8(a,uint32(f+1)))
if bt!=47{goto c
}
bu=int32(*_u8(a,uint32(f+2)))
if bu!=47{goto c
}
aa=f+3
p=A
q=0
r:D=f+q
ab=int32(*_u8(a,uint32(D+3)))
if ab==0{goto d
}
if ab==64{goto s
}
ar=1
p=p+ar
q=q+ar
goto r
b:m.G0=b+4288
return
n:bK=m.G0
l=bK-16
m.G0=l
*_i64(a,uint32(l)+8)=0
bp=1000000000
bL=Fn37745(m,0,bp,l+8)
a=m.M
bX= *_i64(a,uint32(l)+8)
bY=base.I64_div_u_s(bX,bp)
if b+4232!=0{goto t
}
u:m.G0=l+16
bh=b+4240
bq= *_i64(a,uint32(b)+uint32(_consts[96]))
if 18310926899920143615<=uint64(bq-67908586878892801){goto v
}
w: *(*int32)(unsafe.Add(a,_consts[33]))=61
bj=0
x:z=Fn37810(m,bj,b+4176)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if z!=0{goto y
}
bm= *(*int32)(unsafe.Add(a,_consts[97]))
if bm!=0{goto z
}
bn=9510599
A: *_i32(a,uint32(b)+48)=bn
bS=Fn11088(m,b+80,4096,9827744,b+48)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
B:bU= *(*int32)(unsafe.Add(a,_consts[98]))
bV=Fn37943(m,b+80,bU)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto b
m:e=Fn11471(m,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
aU=0
if e==aU{goto C
}
aV= -4
aW=aV-e
v=aU
P=e+3
w=e+4
Q=aV
R=aW
D:j=e+v
aX=int32(*_u8(a,uint32(j)))
if aX!=58{goto E
}
bF=int32(*_u8(a,uint32(j+1)))
if bF!=47{goto e
}
bG=int32(*_u8(a,uint32(j+2)))
if bG!=47{goto e
}
aY=j+3
x=P
y=0
F:S=j+y
aZ=int32(*_u8(a,uint32(S+3)))
if aZ==0{goto f
}
if aZ==64{goto G
}
bf=1
x=x+bf
y=y+bf
goto F
l:d=Fn11471(m,l1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
av=0
if d==av{goto H
}
aw= -4
ax=aw-d
r=av
H=d+3
s=d+4
I=aw
J=ax
I:h=d+r
ay=int32(*_u8(a,uint32(h)))
if ay!=58{goto J
}
bz=int32(*_u8(a,uint32(h+1)))
if bz!=47{goto g
}
bA=int32(*_u8(a,uint32(h+2)))
if bA!=47{goto g
}
az=h+3
t=H
u=0
K:K=h+u
aA=int32(*_u8(a,uint32(K+3)))
if aA==0{goto h
}
if aA==64{goto L
}
aQ=1
t=t+aQ
u=u+aQ
goto K
a:return
i: *_i32(a,uint32(b))=as
at= *(*int32)(unsafe.Add(a,_consts[99]))
if at!=0{goto M
}
au=9844351
N: *_i32(a,uint32(b)+4)=au
Fn10898(m,8968069,2,9557834,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn11415(m,c)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto b
o:as=9844351
goto i
c:g=1
n=n+g
A=A+g
o=o+g
B=B-g
C=C-g
goto p
d:as=c
goto i
q:if Z==0{goto d
}
goto c
s:if 4<=uint32(q+3){goto O
}
ak=64
al=aa
P:F=D+4
am=ak
G=al
Q: *_u8(a,uint32(G))=uint8(am)
an=1
ao=G+an
ap=int32(*_u8(a,uint32(F)))
if ap!=0{F=F+an
am=ap
G=ao
goto Q
}
aq=ao
R:bv=0
*_u8(a,uint32(aq))=uint8(bv)
goto d
O:if uint32(p)<uint32(o){goto S
}
E=p
T:ac=E+Y-n
if 2<=uint32(ac){goto U
}
ad=ac
V:ae=ad+1
if ae!=0{goto W
}
X:af=2
ag=E+C
if uint32(af)<=uint32(ag){goto Y
}
ah=ag
Z:ai=c+ah-B
aj=int32(*_u8(a,uint32(D+3)))
if aj==0{aq=ai
goto R
}
ak=aj
al=ai
goto P
S:E=o
goto T
U:ad=2
goto V
W:base.MemoryFill(m,aa,int32(46),ae)
goto X
Y:ah=af
goto Z
M:au=at
goto N
j: *_i32(a,uint32(b)+16)=aR
aS= *(*int32)(unsafe.Add(a,_consts[99]))
if aS!=0{goto aa
}
aT=9844351
ab: *_i32(a,uint32(b)+20)=aT
Fn13876(m,0,9557888,b+16)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn11415(m,d)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto b
H:aR=9844351
goto j
g:i=1
r=r+i
H=H+i
s=s+i
I=I-i
J=J-i
goto I
h:aR=d
goto j
J:if ay==0{goto h
}
goto g
L:if 4<=uint32(u+3){goto ac
}
aJ=64
aK=az
ad:N=K+4
aL=aJ
O=aK
ae: *_u8(a,uint32(O))=uint8(aL)
aM=1
aN=O+aM
aO=int32(*_u8(a,uint32(N)))
if aO!=0{N=N+aM
aL=aO
O=aN
goto ae
}
aP=aN
af:bB=0
*_u8(a,uint32(aP))=uint8(bB)
goto h
ac:if uint32(t)<uint32(s){goto ag
}
L=t
ah:aB=L+ax-r
if 2<=uint32(aB){goto ai
}
aC=aB
aj:aD=aC+1
if aD!=0{goto ak
}
al:aE=2
aF=L+J
if uint32(aE)<=uint32(aF){goto am
}
aG=aF
an:aH=d+aG-I
aI=int32(*_u8(a,uint32(K+3)))
if aI==0{aP=aH
goto af
}
aJ=aI
aK=aH
goto ad
ag:L=s
goto ah
ai:aC=2
goto aj
ak:base.MemoryFill(m,az,int32(46),aD)
goto al
am:aG=aE
goto an
aa:aT=aS
goto ab
k: *_i32(a,uint32(b)+32)=bg
Fn10898(m,0,2,8844062,b+32)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn11415(m,e)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto b
C:bg=9844351
goto k
e:k=1
v=v+k
P=P+k
w=w+k
Q=Q-k
R=R-k
goto D
f:bg=e
goto k
E:if aX==0{goto f
}
goto e
G:if 4<=uint32(y+3){goto ao
}
a8=64
a9=aY
ap:U=S+4
ba=a8
V=a9
aq: *_u8(a,uint32(V))=uint8(ba)
bb=1
bc=V+bb
bd=int32(*_u8(a,uint32(U)))
if bd!=0{U=U+bb
ba=bd
V=bc
goto aq
}
be=bc
ar:bH=0
*_u8(a,uint32(be))=uint8(bH)
goto f
ao:if uint32(x)<uint32(w){goto as
}
T=x
at:a0=T+aW-v
if 2<=uint32(a0){goto au
}
a1=a0
av:a2=a1+1
if a2!=0{goto aw
}
ax:a3=2
a4=T+R
if uint32(a3)<=uint32(a4){goto ay
}
a5=a4
az:a6=e+a5-Q
a7=int32(*_u8(a,uint32(S+3)))
if a7==0{be=a6
goto ar
}
a8=a7
a9=a6
goto ap
as:T=w
goto at
au:a1=2
goto av
aw:base.MemoryFill(m,aY,int32(46),a2)
goto ax
ay:a5=a3
goto az
t: *_i64(a,uint32(b)+uint32(_consts[96]))=bY
goto u
v:bi=0
Fn37816(m,b+4272,b+4276,bi,b+4280)
a=m.M
bZ=int64(*_i32(a,uint32(b)+uint32(_consts[100])))
bM=Fn37813(m,bq+bZ,bh)
a=m.M
if bi<=bM{bj=bh
goto x
}
goto w
y:bO=Fn37997(m,z)
a=m.M
bP=0
*_u8(a,uint32(bO+z-1))=uint8(bP)
*_i32(a,uint32(b)+64)=z
bk= *(*int32)(unsafe.Add(a,_consts[97]))
if bk!=0{goto aA
}
bl=9510599
aB: *_i32(a,uint32(b)+68)=bl
bQ=Fn11088(m,b+80,4096,9827723,b- -64)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto B
aA:bl=bk
goto aB
z:bn=bm
goto A
}
func Fn11302(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,f,g,h,i,j,k,l,n,o,p,q,r,s,t int32
var e,u,v,w,x,y,z,A,B,C,b int32
c=0
d=int32(*_u8(a,uint32(l2)+24))
switch d-23{case 0,1,3,4,5:goto f
case 2,6,7,8,9,10,11,12,15,16,17,18,19,20,21,22,23,24,25,26,27,29,30,31,32,33,34,35,36,38,39,40,41,42,43,44,46,47,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105:goto a
case 13,14:goto g
case 28:goto h
case 37,106,107,108:goto i
case 45:b=c
goto b
case 48:goto j
default:}
switch d-205{case 0:goto c
case 1:goto d
case 2:goto k
default:}
a:b=1
b:return b
f:x=int32(*_u8(a,uint32(l2)+25))
if x!=8{goto a
}
y= *_i32(a,uint32(l2)+4)
if y!=l4{goto a
}
z= *_i32(a,uint32(l1)+36)
A= *_i32(a,uint32(l1)+40)
B= *_i32(a,uint32(A+l3<<5)+8)
C=Fn11367(m,l2,z+B*36,l0,l1)
a=m.M
if C!=0{b=c
goto b
}
goto a
h:e=1
u= *_i32(a,uint32(l2)+16)
if uint32(e)<uint32(u-7){goto a
}
v=int32(*_u8(a,uint32(l2)+25))
if v!=8{b=e
goto b
}
w= *_i32(a,uint32(l2)+4)
return base.B2i32(w!=l4)
j:q=int32(*_u8(a,uint32(l2)+25))
if q==8{goto l
}
e:s=int32(*_u8(a,uint32(l2)+26))
if s!=8{goto a
}
t= *_i32(a,uint32(l2)+8)
return base.B2i32(t!=l4)
g:o=int32(*_u8(a,uint32(l2)+25))
if o!=8{goto a
}
p= *_i32(a,uint32(l2)+4)
return base.B2i32(p!=l4)
i:l= *_i32(a,uint32(l1)+44)
n=int32(*_u16(a,uint32(l+l3*40)))
return base.B2i32(n&960==0)
c:j=int32(*_u8(a,uint32(l2)+25))
if j!=8{goto a
}
k= *_i32(a,uint32(l2)+4)
if k!=l4{goto a
}
b=c
goto b
d:h=int32(*_u8(a,uint32(l2)+26))
if h!=8{goto c
}
i= *_i32(a,uint32(l2)+8)
if i==l4{b=c
goto b
}
goto c
k:f=int32(*_u8(a,uint32(l2)+53))
if f!=8{goto d
}
g= *_i32(a,uint32(l2)+32)
if g==l4{b=c
goto b
}
goto d
l:r= *_i32(a,uint32(l2)+4)
if r==l4{b=c
goto b
}
goto e
goto e
}
func Fn11663(m*base.Module,l0 int32)int32{a:=m.M
var f,j,k,q,r,s,l,c,F,t,u,g,b,h,n,v int32
var G,w,o,x,y,i,z,A,H,I,B,C,D,p,d,J int32
var K,e,E int32
f= *(*int32)(unsafe.Add(a,_consts[101]))
j= *_i32(a,uint32(f)+4)
k= *_i32(a,uint32(f))
if 32<=uint32(j-k){goto d
}
r=48
s=j-f
if uint32(s)<=uint32(r){goto e
}
l=s
f:c=Fn11462(m,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(c)+8)=f
*(*int32)(unsafe.Add(a,_consts[101]))=c
t=l+c
*_i32(a,uint32(c)+4)=t
u=c+48
*_i32(a,uint32(c))=u
g=u
b=c+16
h=c
n=t
g: *_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+8)=1
v=0
*_u16(a,uint32(b)+2)=uint16(v)
G=128
*_u16(a,uint32(b))=uint16(G)
if l0==v{goto h
}
o=int32(*_u16(a,uint32(l0)))
if o&65534==64{goto i
}
x=4
j:y= *_i32(a,uint32(l0+x))
i= *(*int32)(unsafe.Add(a,_consts[102]))
if uint32(y)<uint32(i){goto k
}
z=i
l: *_i32(a,uint32(b)+4)=z
if o==4{B=i
goto b
}
if o==549{A=i
goto c
}
return b
d:q=k+32
*_i32(a,uint32(f))=q
g=q
b=k
h=f
n=j
goto g
e:l=r
goto f
a:return 0
b:if 24<=uint32(n-g){goto m
}
C=40
D=n-h
if uint32(D)<=uint32(C){goto n
}
p=D
o:d=Fn11462(m,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(d)+8)=h
*(*int32)(unsafe.Add(a,_consts[101]))=d
*_i32(a,uint32(d)+4)=p+d
*_i32(a,uint32(d))=d+40
K= *(*int32)(unsafe.Add(a,_consts[102]))
e=d+16
E=K
p: *_i32(a,uint32(e)+20)=0
*_i32(a,uint32(e)+16)=b
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+4)=E
*_i32(a,uint32(e))=3
return e
c:H= *_i32(a,uint32(l0)+12)
I=int32(*_u16(a,uint32(H)))
if I==4{B=A
goto b
}
return b
h:w= *(*int32)(unsafe.Add(a,_consts[102]))
*_i32(a,uint32(b)+4)=w
A=w
goto c
i:x=20
goto j
k:z=y
goto l
m: *_i32(a,uint32(h))=g+24
e=g
E=B
goto p
n:p=C
goto o
}
func Fn11719(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,K,L,N,d,v,w,O,x,y,P,e,z,Q,f,g int32
var h,i,R,S,j,A,k,l,n,T,B,b,o,U,V,W int32
var X,c,C,Y,D,E,p,q,F,r,G,H,s,Z,aa,I int32
var ab,J,ac,ad,ae,af,ag,ah,ai,t int32
u=0
K=m.G0
L=m.G4
if K-L<65536{goto h
}
N=m.G0
d=N-32
m.G0=d
v= *_i32(a,uint32(l0)+28)
if uint32(v-3)<=4294967293{goto i
}
x=l0+48
y=9
P=int32(*_u8(a,uint32(l0)+56))
if P!=8{goto j
}
e= *_i32(a,uint32(x))
if v==1{j=23707240
goto d
}
z=l0- -64
Q=int32(*_u8(a,uint32(l0)+72))
if Q==7{goto k
}
f=z
g=6
h=y
i=2
e:Fn11503(m,h,i,0,g,f)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=d+32
return
h:base.Wasm_trap_unreachable()
for{}
d:A= *(*int32)(unsafe.Add(a,_consts[103]))
if A!=0{goto l
}
m:b=0
f:o= *_i32(a,uint32(e)+16)
U= *_i32(a,uint32(e)+20)
V= *_i32(a,uint32(U)+12)
if V==0{goto n
}
c= *_i32(a,uint32(o)+236)
if c==0{goto c
}
C= *_i32(a,uint32(c)+4)
if C&1!=0{goto c
}
Y= *_i32(a,uint32(c)+12)
if Y==b{goto c
}
if C&4==0{goto o
}
p:Z= *_i32(a,uint32(c)+8)
Fn13577(m,c,Z,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
k:S= *_i32(a,uint32(z))
j=S
goto d
i:w=1
Fn11502(m,w,2)
a=m.M
O=m.ExcPending
if O==0{f=u
g=u
h=w
i=0
goto e
}
a:return
j:f=x
g=18
h=y
i=1
goto e
l:k=A
q:l= *_i32(a,uint32(k)+12)
if l!=0{goto r
}
s:B= *_i32(a,uint32(k)+32)
if B!=0{k=B
goto q
}
goto m
r:n= *_i32(a,uint32(l)+12)
T=int32(*_u8(a,uint32(l)))
if T!=1{b=n
goto f
}
if n!=0{b=n
goto f
}
goto s
n:W= *_i32(a,uint32(o)+4)
*_i32(a,uint32(d))=W
Fn13876(m,0,9201462,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
c:I= *_i32(a,uint32(e)+20)
ab= *_i32(a,uint32(j)+24)
if ab!=0{goto t
}
ag= *_i32(a,uint32(I)+12)
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
t=ah
u:if t==0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=t
goto b
o:D= *_i32(a,uint32(c)+16)
if D!=0{goto v
}
E=c
w:p= *_i32(a,uint32(E)+12)
if p!=0{goto x
}
y:if b==0{goto z
}
r=b
A:G=base.B2i32(p==r)
if G==0{goto B
}
C:s=G
g:if s!=0{goto c
}
goto p
v:E=D
goto w
x:q=p
D:if b==q{goto E
}
F= *_i32(a,uint32(q)+8)
if F!=0{q=F
goto D
}
goto y
E:s=1
goto g
z:s=0
goto g
B:H= *_i32(a,uint32(r)+8)
if H!=0{r=H
goto A
}
goto C
t:J= *_i32(a,uint32(I)+16)
if J==0{goto F
}
ae=m.T0[J].(func(*base.Module,int32,int32,int32)int32)(m,e,b,j)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
t=ae
goto u
F:ac= *_i32(a,uint32(o)+4)
*_i32(a,uint32(d)+16)=ac
Fn13876(m,0,9029659,d+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
goto b
}
func Fn11774(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,B,p,C,D,b,j,q,r,E,F,f,c,d,s,t int32
var u,v,G,g,H,I,J,K,L,N,O,h,w,l,P,Q int32
var n,R,o,e,i,x,y,S,k,z,T int32
A= *_i32(a,uint32(l0)+28)
if A!=0{goto e
}
p=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=p
Fn13263(m,p)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
b= *_i32(a,uint32(l1))
j= *_i32(a,uint32(b)+20)
q= *(*int32)(unsafe.Add(a,_consts[104]))
r= *_i32(a,uint32(q)+20)
if r!=0{goto f
}
k=j
z=j
g: *_i32(a,uint32(b)+20)=k
*_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(k)
T= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=T+(k-z)
return
e:Fn11501(m)
a=m.M
B=m.ExcPending
if B==0{return
}
b:return
f:E= *_i32(a,uint32(q)+16)
F= *_i32(a,uint32(b)+16)
f=E
c=j
d=F+j<<4
s=r<<5
h:t=f+8
u=int32(*_u8(a,uint32(t)))
if u==0{e=c
i=d
goto a
}
v= *_i32(a,uint32(f))
G= *_i32(a,uint32(v)+16)
if G&11!=l2{e=c
i=d
goto a
}
g= *_i32(a,uint32(f+24))
if g==0{e=c
i=d
goto a
}
H=int32(*_u8(a,uint32(g)+20))
if H==0{e=c
i=d
goto a
}
I= *_i32(a,uint32(b)+28)
if uint32(I)<=uint32(c){goto i
}
h=d
w=u
j:if w&255==13{goto k
}
*_i32(a,uint32(h))=g
Q=int32(*_u8(a,uint32(g)+4))
if Q&64==0{n=g
goto c
}
o=6
d: *_i32(a,uint32(h)+8)=o
e=c+1
i=h+16
a:x=32
y=s-x
if y!=0{f=f+x
c=e
d=i
s=y
goto h
}
S= *_i32(a,uint32(b)+20)
k=e
z=S
goto g
i: *_i64(a,uint32(b)+40)=base.I64_extend_i32_u(c)
J= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=c
K= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=K+(c-J)
Fn13261(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
N=int32(*_u8(a,uint32(t)))
O= *_i32(a,uint32(b)+16)
h=O+c<<4
w=N
goto j
c:R= *_i32(a,uint32(n))
*_i32(a,uint32(n))=R+1
o=262
goto d
k:l= *_i32(a,uint32(v)+4)
*_i32(a,uint32(h))=l
P=int32(*_u8(a,uint32(l)+4))
if P&64==0{n=l
goto c
}
o=6
goto d
}
func Fn11906(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,c,k,g,l,n,o,p,d,q,r,s,t,u int32
var v,e,w,x,y,z,A,f,B,C,D,E,F,G,H,b int32
var I int32
var J,K,L,N,O,P int64
_,_=x,C
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
c=j-32
m.G0=c
k= *(*int32)(unsafe.Add(a,_consts[105]))
if uint32(k)<uint32(c){goto e
}
Fn11863(m)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:base.Wasm_trap_unreachable()
for{}
e:g=int32(*_u16(a,uint32(l1)))
switch g-512{case 0:goto f
case 1,2:goto g
case 3:goto h
case 4:goto c
case 5:goto i
default:}
switch g-256{case 0:goto j
case 1:goto k
default:}
c:E= *(*int32)(unsafe.Add(a,_consts[106]))
F=Fn11900(m,l0,l1,l2,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
Fn11892(m,E,l0,l1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
b=F
a:m.G0=c+32
return b
i:z=int32(*_i16(a,uint32(l1)+2))
if 0<=z{goto c
}
Fn11913(m,l0,l1,l2)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
f=0
switch l2{case 0,3:b=f
goto a
default:}
B=int32(*_u8(a,uint32(l0)))
if B!=1{b=f
goto a
}
N= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(c)+24)=N
O= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(c)+16)=O
P= *_i64(a,uint32(l0))
*_i64(a,uint32(c)+8)=P
C=Fn11847(m,l0,31,c+8,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
b=f
goto a
k:u=int32(*_i16(a,uint32(l1)+2))
if 0<=u{goto c
}
Fn11912(m,l0,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
e=0
switch l2{case 0,3:b=e
goto a
default:}
w=int32(*_u8(a,uint32(l0)))
if w!=1{b=e
goto a
}
J= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(c)+24)=J
K= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(c)+16)=K
L= *_i64(a,uint32(l0))
*_i64(a,uint32(c)+8)=L
x=Fn11847(m,l0,31,c+8,0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
b=e
goto a
h:s=Fn11899(m,l0,l1,l2,l3,1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=s
goto a
g:d=Fn11898(m,l0,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if l3==0{b=d
goto a
}
r= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=r|1
b=d
goto a
f:o=Fn11896(m,l0,l1,l2,l3)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
b=o
goto a
j:l=Fn11911(m,l0,l1,l2,1)
a=m.M
n=m.ExcPending
if n==0{b=l
goto a
}
b:return 0
}
func Fn11975(m*base.Module,l0 int32,l1 int32){a:=m.M
var as,f,at,au,B,g,b,av,C,aw,t,u,D,E,F,h int32
var G,i,H,I,ax,ay,J,K,az,aA,aB,aC,aD,L,j,c int32
var aE,N,aF,v,w,O,P,Q,k,R,l,S,T,aG,aH,U int32
var V,aI,W,aJ,aK,X,n,d,aL,Y,aM,x,y,Z,aa,ab int32
var o,ac,p,ad,ae,aN,aO,af,ag,aP,aQ,aR,aS,aT,ah,q int32
var e,aU,ai,aV,z,A,aj,ak,al,r,am,s,an,ao,aW,aX int32
var ap,aq,aY,ar,aZ,a0 int32
as=m.G0
f=as-16
m.G0=f
at= *_i32(a,uint32(l0)+28)
if at!=0{goto g
}
B= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(B)+16)
b= *(*int32)(unsafe.Add(a,_consts[107]))
if g!=b{goto h
}
J=b
K=B
i:az= *(*int32)(unsafe.Add(a,_consts[76]))
aA= *_i32(a,uint32(az)+112)
aB=Fn11639(m,J,K,aA,1,f)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=int32(*_u8(a,uint32(aB)+8))
switch aD-1{case 0,5:goto j
default:}
L= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(L)+16)
c= *(*int32)(unsafe.Add(a,_consts[107]))
if j!=c{goto k
}
U=c
V=L
l:aI= *(*int32)(unsafe.Add(a,_consts[76]))
W= *_i32(a,uint32(aI)+112)
aJ= *_i32(a,uint32(W)+16)
Fn11633(m,U,V,W+20,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
j:X= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(X)+16)
d= *(*int32)(unsafe.Add(a,_consts[107]))
if n!=d{goto m
}
af=d
ag=X
n:aP= *(*int32)(unsafe.Add(a,_consts[76]))
aQ= *_i32(a,uint32(aP)+108)
aR=Fn11639(m,af,ag,aQ,1,f)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=int32(*_u8(a,uint32(aR)+8))
switch aT-1{case 0,3:goto f
default:}
ah= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(ah)+16)
e= *(*int32)(unsafe.Add(a,_consts[107]))
if q!=e{goto o
}
ap=e
aq=ah
p:aY= *(*int32)(unsafe.Add(a,_consts[76]))
ar= *_i32(a,uint32(aY)+108)
aZ= *_i32(a,uint32(ar)+16)
Fn11633(m,ap,aq,ar+20,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
f:m.G0=f+16
return
g:Fn11501(m)
a=m.M
au=m.ExcPending
if au==0{goto f
}
a:return
h:av=int32(*_u8(a,uint32(b)+16))
if av&1!=0{goto q
}
F=g
r:h= *_i32(a,uint32(F)+8)
G=base.B2i32(h==b)
if h==b{i=G
goto b
}
if h!=0{F=h
goto r
}
i=G
b:H=i
s:if H&1!=0{goto t
}
I=28091152
u:ax= *_i32(a,uint32(I))
ay= *_i32(a,uint32(l0)+16)
J=ax
K=ay
goto i
q:C= *_i32(a,uint32(g)+312)
if C==0{goto v
}
aw= *_i32(a,uint32(g)+328)
t=aw
u=C-1
w:D= *_i32(a,uint32(t))
E=base.B2i32(D==b)
if D==b{i=E
goto b
}
if u!=0{t=t+4
u=u-1
goto w
}
i=E
goto b
v:H=0
goto s
t:I=28091028
goto u
k:aE=int32(*_u8(a,uint32(c)+16))
if aE&1!=0{goto x
}
Q=j
y:k= *_i32(a,uint32(Q)+8)
R=base.B2i32(k==c)
if k==c{l=R
goto c
}
if k!=0{Q=k
goto y
}
l=R
c:S=l
z:if S&1!=0{goto A
}
T=28091152
B:aG= *_i32(a,uint32(T))
aH= *_i32(a,uint32(l0)+16)
U=aG
V=aH
goto l
x:N= *_i32(a,uint32(j)+312)
if N==0{goto C
}
aF= *_i32(a,uint32(j)+328)
v=aF
w=N-1
D:O= *_i32(a,uint32(v))
P=base.B2i32(O==c)
if O==c{l=P
goto c
}
if w!=0{v=v+4
w=w-1
goto D
}
l=P
goto c
C:S=0
goto z
A:T=28091028
goto B
m:aL=int32(*_u8(a,uint32(d)+16))
if aL&1!=0{goto E
}
ab=n
F:o= *_i32(a,uint32(ab)+8)
ac=base.B2i32(o==d)
if o==d{p=ac
goto d
}
if o!=0{ab=o
goto F
}
p=ac
d:ad=p
G:if ad&1!=0{goto H
}
ae=28091152
I:aN= *_i32(a,uint32(ae))
aO= *_i32(a,uint32(l0)+16)
af=aN
ag=aO
goto n
E:Y= *_i32(a,uint32(n)+312)
if Y==0{goto J
}
aM= *_i32(a,uint32(n)+328)
x=aM
y=Y-1
K:Z= *_i32(a,uint32(x))
aa=base.B2i32(Z==d)
if Z==d{p=aa
goto d
}
if y!=0{x=x+4
y=y-1
goto K
}
p=aa
goto d
J:ad=0
goto G
H:ae=28091028
goto I
o:aU=int32(*_u8(a,uint32(e)+16))
if aU&1!=0{goto L
}
al=q
M:r= *_i32(a,uint32(al)+8)
am=base.B2i32(r==e)
if r==e{s=am
goto e
}
if r!=0{al=r
goto M
}
s=am
e:an=s
N:if an&1!=0{goto O
}
ao=28091152
P:aW= *_i32(a,uint32(ao))
aX= *_i32(a,uint32(l0)+16)
ap=aW
aq=aX
goto p
L:ai= *_i32(a,uint32(q)+312)
if ai==0{goto Q
}
aV= *_i32(a,uint32(q)+328)
z=aV
A=ai-1
R:aj= *_i32(a,uint32(z))
ak=base.B2i32(aj==e)
if aj==e{s=ak
goto e
}
if A!=0{z=z+4
A=A-1
goto R
}
s=ak
goto e
Q:an=0
goto N
O:ao=28091028
goto P
}
func Fn12103(m*base.Module,l0 int32){a:=m.M
var e,f,c,I,J,k,K,L,l,h,n,N,o,p,q,r int32
var b,s,t,g,u,v,w,x,i,y,z,A,B,j,C,D int32
var E,d,F,G,H,O int32
var P,Q,R int64
e= *_i32(a,uint32(l0)+28)
f= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(f)+20)
I=int32(*_u8(a,uint32(f)+5))
if I&1==0{goto b
}
c:k=e<<4
K= *_i32(a,uint32(f)+44)
L= *_i32(a,uint32(f)+60)
l=K+L
if c==l{goto d
}
p=l0+k
q=(l-c)<<4
if c+1==e{goto e
}
r=e-c
b=p
s=0
t=r& -2
f:g=b+q
u=40
v=b+u
w= *_i32(a,uint32(v))
*_i32(a,uint32(g+u))=w
x=0
*_i32(a,uint32(v))=x
i=32
P= *_i64(a,uint32(b+i))
*_i64(a,uint32(g+i))=P
y=24
z=b+y
A= *_i32(a,uint32(z))
*_i32(a,uint32(g+y))=A
B=16
Q= *_i64(a,uint32(b+B))
*_i64(a,uint32(g+B))=Q
*_i32(a,uint32(z))=x
j=A|(s|w)
C=b-i
D=t-2
if D!=0{b=C
s=j
t=D
goto f
}
if r&1==0{H=j
goto g
}
E=j
d=C+32
h:F=q+d
G= *_i32(a,uint32(d)+8)
*_i32(a,uint32(F)+8)=G
R= *_i64(a,uint32(d))
*_i64(a,uint32(F))=R
*_i32(a,uint32(d)+8)=0
H=E|G
g:if H&65280==0{goto a
}
i:O= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=O|524288
a:return
b:J= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=J+c*28
goto c
d:h=l0+k+41
n=c-e
j:N=int32(*_u8(a,uint32(h)))
if N!=0{goto i
}
o=n+1
if o!=0{h=h-16
n=o
goto j
}
goto a
e:E=0
d=p+32
goto h
}
func Fn12201(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,e,s,t,u,c,i,f,v,w,x,d,j,y,z,A int32
var b,B,C,k,D,l,E,F,n,o,G,H,I,p,q,J int32
var r,K,L,g int32
_,_=E,H
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+4)
e=l0+h
s=int32(*_u8(a,uint32(e)+8))
switch s{case 0:goto g
default:c=e
case 10:goto h
}
b:i= *_i32(a,uint32(l1)+8)
f=l0+i
v=int32(*_u8(a,uint32(f)+8))
switch v{case 0:goto i
default:d=f
case 10:goto j
}
c:j=int32(*_u8(a,uint32(c)+8))
y=int32(*_u8(a,uint32(d)+8))
if j!=y{b=0
goto d
}
if uint32(j)<4{b=1
goto d
}
z=Fn13691(m,c,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=z
d:B= *(*int32)(unsafe.Add(a,_consts[55]))
if B!=0{goto k
}
k=int32(*_u8(a,uint32(l1)+27))
if k!=18{goto l
}
if b!=0{goto m
}
E=27830836
F= *(*int32)(unsafe.Add(a,_consts[108]))
n=F-1
*(*int32)(unsafe.Add(a,_consts[108]))=n
o= *_i32(a,uint32(l1)+36)
if n==0{goto n
}
o:G=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if G==1{r=o
goto e
}
g=o
f:return g
h:u= *_i32(a,uint32(e))
c=u+8
goto b
g:Fn12090(m,h,l0)
a=m.M
t=m.ExcPending
if t==0{c=28089048
goto b
}
a:return 0
j:x= *_i32(a,uint32(f))
d=x+8
goto c
i:Fn12090(m,i,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=28089048
goto c
k:C= *_i32(a,uint32(l0))
return C
e:K=Fn12112(m,l0,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g=K
goto f
p:if b==0{goto q
}
H=27830836
I= *(*int32)(unsafe.Add(a,_consts[108]))
p=I-1
*(*int32)(unsafe.Add(a,_consts[108]))=p
q= *_i32(a,uint32(l1)+36)
if p==0{goto r
}
s:J=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if J!=1{g=q
goto f
}
r=q
goto e
l:if k==34{goto p
}
D= *_i32(a,uint32(l1)+12)
if b!=0{goto t
}
l=2
u: *_i32(a,uint32(l0+D)+8)=l
return l1+28
t:l=3
goto u
m:return l1+56
n: *(*int32)(unsafe.Add(a,_consts[108]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
q:return l1+56
r: *(*int32)(unsafe.Add(a,_consts[108]))=65536
m.Gophper.Yield(m)
a=m.M
goto s
}
func Fn12207(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,e,s,t,u,c,i,f,v,w,x,d,j,y,z,A int32
var b,B,C,k,D,l,E,F,n,o,G,H,I,p,q,J int32
var r,K,L,g int32
_,_=E,H
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+4)
e=l0+h
s=int32(*_u8(a,uint32(e)+8))
switch s{case 0:goto g
default:c=e
case 10:goto h
}
b:i= *_i32(a,uint32(l1)+8)
f=l0+i
v=int32(*_u8(a,uint32(f)+8))
switch v{case 0:goto i
default:d=f
case 10:goto j
}
c:j=int32(*_u8(a,uint32(c)+8))
y=int32(*_u8(a,uint32(d)+8))
if j!=y{b=1
goto d
}
if uint32(j)<4{b=0
goto d
}
z=Fn13691(m,c,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=z^1
d:B= *(*int32)(unsafe.Add(a,_consts[55]))
if B!=0{goto k
}
k=int32(*_u8(a,uint32(l1)+27))
if k!=18{goto l
}
if b!=0{goto m
}
E=27830836
F= *(*int32)(unsafe.Add(a,_consts[108]))
n=F-1
*(*int32)(unsafe.Add(a,_consts[108]))=n
o= *_i32(a,uint32(l1)+36)
if n==0{goto n
}
o:G=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if G==1{r=o
goto e
}
g=o
f:return g
h:u= *_i32(a,uint32(e))
c=u+8
goto b
g:Fn12090(m,h,l0)
a=m.M
t=m.ExcPending
if t==0{c=28089048
goto b
}
a:return 0
j:x= *_i32(a,uint32(f))
d=x+8
goto c
i:Fn12090(m,i,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=28089048
goto c
k:C= *_i32(a,uint32(l0))
return C
e:K=Fn12112(m,l0,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g=K
goto f
p:if b==0{goto q
}
H=27830836
I= *(*int32)(unsafe.Add(a,_consts[108]))
p=I-1
*(*int32)(unsafe.Add(a,_consts[108]))=p
q= *_i32(a,uint32(l1)+36)
if p==0{goto r
}
s:J=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if J!=1{g=q
goto f
}
r=q
goto e
l:if k==34{goto p
}
D= *_i32(a,uint32(l1)+12)
if b!=0{goto t
}
l=2
u: *_i32(a,uint32(l0+D)+8)=l
return l1+28
t:l=3
goto u
m:return l1+56
n: *(*int32)(unsafe.Add(a,_consts[108]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
q:return l1+56
r: *(*int32)(unsafe.Add(a,_consts[108]))=65536
m.Gophper.Yield(m)
a=m.M
goto s
}
func Fn12243(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,s,b,t,u,c,d,v,w,x,f,y,g,z,A,B int32
var C,h,D,i,E,F,G,H,j,I,k,J,K,l,n,L int32
var N,O,o,p,P,q,Q,R,e int32
_,_=J,N
*_i32(a,uint32(l0))=l1
r= *_i32(a,uint32(l2)+8)
if r==0{goto f
}
b=l2
g:t= *_i32(a,uint32(l3)+8)
if t==0{goto h
}
c=l3
i:d=Fn13685(m,b,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=int32(*_u8(a,uint32(l1)+25))
if w&6==0{goto b
}
x=int32(*_u8(a,uint32(b)+9))
if x==0{goto b
}
f= *_i32(a,uint32(b))
y= *_i32(a,uint32(f))
g=y-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
z= *_i32(a,uint32(b))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:B=int32(*_u8(a,uint32(l1)+26))
if B&6==0{goto c
}
C=int32(*_u8(a,uint32(c)+9))
if C==0{goto c
}
h= *_i32(a,uint32(c))
D= *_i32(a,uint32(h))
i=D-1
*_i32(a,uint32(h))=i
if i!=0{goto c
}
E= *_i32(a,uint32(c))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *(*int32)(unsafe.Add(a,_consts[55]))
if G!=0{goto j
}
j=int32(*_u8(a,uint32(l1)+27))
if j!=18{goto k
}
if d<0{goto l
}
J=27830836
K= *(*int32)(unsafe.Add(a,_consts[108]))
l=K-1
*(*int32)(unsafe.Add(a,_consts[108]))=l
n= *_i32(a,uint32(l1)+36)
if l==0{goto m
}
n:L=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if L==1{q=n
goto d
}
e=n
e:return e
f:Fn12084(m,l0)
a=m.M
s=m.ExcPending
if s==0{b=28089048
goto g
}
a:return 0
h:Fn12086(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=28089048
goto i
j:H= *_i32(a,uint32(l0))
return H
d:Q=Fn12112(m,l0,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=Q
goto e
o:if 0<=d{goto p
}
N=27830836
O= *(*int32)(unsafe.Add(a,_consts[108]))
o=O-1
*(*int32)(unsafe.Add(a,_consts[108]))=o
p= *_i32(a,uint32(l1)+36)
if o==0{goto q
}
r:P=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if P!=1{e=p
goto e
}
q=p
goto d
k:if j==34{goto o
}
I= *_i32(a,uint32(l1)+12)
if d<0{goto s
}
k=2
t: *_i32(a,uint32(l0+I)+8)=k
return l1+28
s:k=3
goto t
l:return l1+56
m: *(*int32)(unsafe.Add(a,_consts[108]))=65536
m.Gophper.Yield(m)
a=m.M
goto n
p:return l1+56
q: *(*int32)(unsafe.Add(a,_consts[108]))=65536
m.Gophper.Yield(m)
a=m.M
goto r
}
func Fn12254(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,s,b,t,u,c,d,v,w,x,f,y,g,z,A,B int32
var C,h,D,i,E,F,G,H,j,I,k,J,K,l,n,L int32
var N,O,o,p,P,q,Q,R,e int32
_,_=J,N
*_i32(a,uint32(l0))=l1
r= *_i32(a,uint32(l2)+8)
if r==0{goto f
}
b=l2
g:t= *_i32(a,uint32(l3)+8)
if t==0{goto h
}
c=l3
i:d=Fn13685(m,b,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=int32(*_u8(a,uint32(l1)+25))
if w&6==0{goto b
}
x=int32(*_u8(a,uint32(b)+9))
if x==0{goto b
}
f= *_i32(a,uint32(b))
y= *_i32(a,uint32(f))
g=y-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
z= *_i32(a,uint32(b))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:B=int32(*_u8(a,uint32(l1)+26))
if B&6==0{goto c
}
C=int32(*_u8(a,uint32(c)+9))
if C==0{goto c
}
h= *_i32(a,uint32(c))
D= *_i32(a,uint32(h))
i=D-1
*_i32(a,uint32(h))=i
if i!=0{goto c
}
E= *_i32(a,uint32(c))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *(*int32)(unsafe.Add(a,_consts[55]))
if G!=0{goto j
}
j=int32(*_u8(a,uint32(l1)+27))
if j!=18{goto k
}
if d<=0{goto l
}
J=27830836
K= *(*int32)(unsafe.Add(a,_consts[108]))
l=K-1
*(*int32)(unsafe.Add(a,_consts[108]))=l
n= *_i32(a,uint32(l1)+36)
if l==0{goto m
}
n:L=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if L==1{q=n
goto d
}
e=n
e:return e
f:Fn12084(m,l0)
a=m.M
s=m.ExcPending
if s==0{b=28089048
goto g
}
a:return 0
h:Fn12086(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=28089048
goto i
j:H= *_i32(a,uint32(l0))
return H
d:Q=Fn12112(m,l0,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=Q
goto e
o:if 0<d{goto p
}
N=27830836
O= *(*int32)(unsafe.Add(a,_consts[108]))
o=O-1
*(*int32)(unsafe.Add(a,_consts[108]))=o
p= *_i32(a,uint32(l1)+36)
if o==0{goto q
}
r:P=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if P!=1{e=p
goto e
}
q=p
goto d
k:if j==34{goto o
}
I= *_i32(a,uint32(l1)+12)
if d<=0{goto s
}
k=2
t: *_i32(a,uint32(l0+I)+8)=k
return l1+28
s:k=3
goto t
l:return l1+56
m: *(*int32)(unsafe.Add(a,_consts[108]))=65536
m.Gophper.Yield(m)
a=m.M
goto n
p:return l1+56
q: *(*int32)(unsafe.Add(a,_consts[108]))=65536
m.Gophper.Yield(m)
a=m.M
goto r
}
func Fn12325(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,i,j,D,E,d,k,l,n,o,F,G,f,p int32
var H,g,I,J,K,b,q,L,N,r,O,P,c,Q,R,S int32
var s,T,U,t,u,v,V,h,w,W,e,X,x,y,z,Y int32
var Z int32
var aa int64
A=m.G0
B=m.G4
if A-B<65536{goto f
}
C=m.G0
m.G0=C-32
*_i32(a,uint32(l0))=l1
i= *_i32(a,uint32(l1)+32)
j=l0+i
D=int32(*_u8(a,uint32(j)+8))
if D==0{goto g
}
d=j
h:k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l1)+8)
n=l0+l
o=int32(*_u8(a,uint32(n)+8))
if o==0{goto i
}
f=n
p=o
j:if p&255==6{goto k
}
g=Fn13649(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if g!=0{b=g
q=g
goto d
}
J=int32(*_u8(a,uint32(l1)+27))
if J&6==0{goto b
}
K= *_i32(a,uint32(l1)+12)
y=K
z=0
l: *_i32(a,uint32(l0+y)+8)=z
b:Y= *_i32(a,uint32(l0))
Z=m.G0
m.G0=Z+32
return Y+56
f:base.Wasm_trap_unreachable()
for{}
g:Fn12090(m,i,l0)
a=m.M
E=m.ExcPending
if E==0{d=28089048
goto h
}
a:return 0
i:Fn12090(m,l,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=int32(*(*uint8)(unsafe.Add(a,_consts[110])))
f=28089048
p=G
goto j
d:L=int32(*_u8(a,uint32(d)+8))
if L==10{goto m
}
r=d
n:O= *_i32(a,uint32(k)+20)
P= *_i32(a,uint32(O)+24)
c=m.T0[P].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,q,r,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b==0{goto c
}
R=int32(*_u8(a,uint32(b)+4))
if R&64!=0{goto c
}
S= *_i32(a,uint32(b))
s=S-1
*_i32(a,uint32(b))=s
if s!=0{goto c
}
Fn11415(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c:U=int32(*_u8(a,uint32(l1)+27))
if U==0{goto b
}
if c==0{goto b
}
t= *_i32(a,uint32(c)+8)
if t&65280==0{e=c
goto e
}
if t&255==10{goto o
}
h=c
p:w= *_i32(a,uint32(h))
W= *_i32(a,uint32(w))
*_i32(a,uint32(w))=W+1
e=h
e:X= *_i32(a,uint32(e)+8)
x= *_i32(a,uint32(l1)+12)
aa= *_i64(a,uint32(e))
*_i64(a,uint32(l0+x))=aa
y=x
z=X
goto l
k:H= *_i32(a,uint32(f))
b=0
q=H
goto d
m:N= *_i32(a,uint32(d))
r=N+8
goto n
o:u= *_i32(a,uint32(c))
v=u+8
V=int32(*_u8(a,uint32(u)+17))
if V==0{e=v
goto e
}
h=v
goto p
}
func Fn12867(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,F,n,G,H,I,o,p,J,K,g,L,N,O,b,P int32
var d,Q,q,R,h,i,r,s,t,e,u,f,v,c,S,j int32
var T,w,U,x,V,W,X,Y,y,Z,z,aa,ab,A,B,ac int32
var ad,ae,C,D,af,E,ag,ah,k int32
_,_=aa,ad
l=0
*_i32(a,uint32(l0))=l1
F= *_i32(a,uint32(l1)+4)
n=l0+F
G=int32(*_u8(a,uint32(n)+8))
if G!=8{c=l
goto a
}
H= *_i32(a,uint32(l0)+40)
I= *_i32(a,uint32(l1)+16)
o= *_i32(a,uint32(H+I))
if o==0{goto g
}
b=o
h:P= *_i32(a,uint32(n))
d= *_i32(a,uint32(P)+16)
if b==d{goto i
}
Q=int32(*_u8(a,uint32(b)+16))
if Q&1!=0{goto j
}
t=d
k:e= *_i32(a,uint32(t)+8)
u=base.B2i32(e==b)
if e==b{f=u
goto b
}
if e!=0{t=e
goto k
}
f=u
b:v=f
l:c=v
a:S= *_i32(a,uint32(l1)+4)
j=l0+S
T=int32(*_u8(a,uint32(j)+9))
if T==0{goto d
}
w= *_i32(a,uint32(j))
U= *_i32(a,uint32(w))
x=U-1
*_i32(a,uint32(w))=x
if x!=0{goto d
}
V= *_i32(a,uint32(j))
Fn13802(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
d:X= *(*int32)(unsafe.Add(a,_consts[55]))
if X!=0{goto m
}
y=int32(*_u8(a,uint32(l1)+27))
if y!=18{goto n
}
if c!=0{goto o
}
aa=27830836
ab= *(*int32)(unsafe.Add(a,_consts[108]))
A=ab-1
*(*int32)(unsafe.Add(a,_consts[108]))=A
B= *_i32(a,uint32(l1)+36)
if A==0{goto p
}
q:ac=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if ac==1{E=B
goto e
}
k=B
f:return k
g:p= *_i32(a,uint32(l1)+8)
J= *_i32(a,uint32(p))
K= *_i32(a,uint32(p)+16)
g=Fn12027(m,J,K,128)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
if g==0{c=l
goto a
}
N= *_i32(a,uint32(l0)+40)
O= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(N+O))=g
b=g
goto h
c:return 0
i:c=1
goto a
j:q= *_i32(a,uint32(d)+312)
if q==0{goto r
}
R= *_i32(a,uint32(d)+328)
h=R
i=q-1
s:r= *_i32(a,uint32(h))
s=base.B2i32(r==b)
if r==b{f=s
goto b
}
if i!=0{h=h+4
i=i-1
goto s
}
f=s
goto b
r:v=0
goto l
m:Y= *_i32(a,uint32(l0))
return Y
e:ag=Fn12112(m,l0,E)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
k=ag
goto f
t:if c==0{goto u
}
ad=27830836
ae= *(*int32)(unsafe.Add(a,_consts[108]))
C=ae-1
*(*int32)(unsafe.Add(a,_consts[108]))=C
D= *_i32(a,uint32(l1)+36)
if C==0{goto v
}
w:af=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if af!=1{k=D
goto f
}
E=D
goto e
n:if y==34{goto t
}
Z= *_i32(a,uint32(l1)+12)
if c!=0{goto x
}
z=2
y: *_i32(a,uint32(l0+Z)+8)=z
return l1+28
x:z=3
goto y
o:return l1+56
p: *(*int32)(unsafe.Add(a,_consts[108]))=65536
m.Gophper.Yield(m)
a=m.M
goto q
u:return l1+56
v: *(*int32)(unsafe.Add(a,_consts[108]))=65536
m.Gophper.Yield(m)
a=m.M
goto w
}
func Fn12892(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,w,x,d,f,g,y,h,i,z,j,k,A,B int32
var C,D,E,F,G,b,H,I,l,J,n,K,L,o,p,N int32
var O,P,q,r,Q,s,R,S,e,c,T int32
_,_=K,O
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
m.G0=v-32
*_i32(a,uint32(l0))=l1
w= *_i32(a,uint32(l1)+8)
x= *_i32(a,uint32(l1)+4)
d=l0+x
f=int32(*_u8(a,uint32(d)+8))
if f!=8{goto g
}
h=d
h:i= *_i32(a,uint32(h))
z= *_i32(a,uint32(w))
j= *_i32(a,uint32(l1)+16)
k=j&1
A= *_i32(a,uint32(l0)+40)
B= *_i32(a,uint32(i)+20)
C= *_i32(a,uint32(B)+40)
D=m.T0[C].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,z,k,A+j&-2)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
b=D^k
c:H= *(*int32)(unsafe.Add(a,_consts[55]))
if H!=0{goto i
}
l=int32(*_u8(a,uint32(l1)+27))
if l!=18{goto j
}
if b!=0{goto k
}
K=27830836
L= *(*int32)(unsafe.Add(a,_consts[108]))
o=L-1
*(*int32)(unsafe.Add(a,_consts[108]))=o
p= *_i32(a,uint32(l1)+36)
if o==0{goto l
}
m:N=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if N==1{s=p
goto d
}
e=p
e:c=e
a:T=m.G0
m.G0=T+32
return c
f:base.Wasm_trap_unreachable()
for{}
n:G= *_i32(a,uint32(l1)+16)
b=G&1
goto c
o:F= *_i32(a,uint32(l1)+16)
b=F&1
goto c
g:if f!=10{goto n
}
g= *_i32(a,uint32(d))
y=int32(*_u8(a,uint32(g)+16))
if y!=8{goto o
}
h=g+8
goto h
b:return 0
i:I= *_i32(a,uint32(l0))
c=I
goto a
d:R=Fn12112(m,l0,s)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
e=R
goto e
p:if b==0{goto q
}
O=27830836
P= *(*int32)(unsafe.Add(a,_consts[108]))
q=P-1
*(*int32)(unsafe.Add(a,_consts[108]))=q
r= *_i32(a,uint32(l1)+36)
if q==0{goto r
}
s:Q=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if Q!=1{e=r
goto e
}
s=r
goto d
j:if l==34{goto p
}
J= *_i32(a,uint32(l1)+12)
if b!=0{goto t
}
n=2
u: *_i32(a,uint32(l0+J)+8)=n
c=l1+28
goto a
t:n=3
goto u
k:c=l1+56
goto a
l: *(*int32)(unsafe.Add(a,_consts[108]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
q:c=l1+56
goto a
r: *(*int32)(unsafe.Add(a,_consts[108]))=65536
m.Gophper.Yield(m)
a=m.M
goto s
}
func Fn13040(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,b,i,j,A,k,B,C,D,E,F,G,H,o,I,p int32
var J,K,L,d,N,O,e,P,Q,f,q,r,R,S,g,c int32
var T,U,s,t,V,h,u,W,l,X,v,Y,Z,w,x,y int32
var aa,ab,n int32
z=m.G0
b=z-32
m.G0=b
*_i32(a,uint32(l0))=l1
i= *_i32(a,uint32(l1)+8)
j= *_i32(a,uint32(i))
A= *_i32(a,uint32(i)+4)
k= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b)+4)=A
*_i32(a,uint32(b))=j
B= *_i32(a,uint32(l1)+4)
if k&65280!=0{goto h
}
i:if k&255!=11{goto d
}
D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(D)+12)
F=Fn12019(m,b,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto d
}
H=int32(*_u8(a,uint32(b)+9))
if H==0{goto e
}
o= *_i32(a,uint32(b))
I= *_i32(a,uint32(o))
p=I-1
*_i32(a,uint32(o))=p
if p!=0{goto e
}
J= *_i32(a,uint32(b))
Fn13802(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e:L= *_i32(a,uint32(l0))
n=L
f:m.G0=b+32
return n
h:C= *_i32(a,uint32(j))
*_i32(a,uint32(j))=C+1
goto i
d: *_i32(a,uint32(b)+12)=2147483392
d= *_i32(a,uint32(B))
N=int32(*_u8(a,uint32(d)+4))
if N&64==0{goto j
}
k: *_i32(a,uint32(b)+16)=d
e=Fn11933(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if e==0{goto l
}
f= *_i32(a,uint32(l1)+32)
q=int32(*_u8(a,uint32(l1)+53))
if q&6!=0{goto m
}
if q==1{goto n
}
r=l0+f
R=int32(*_u8(a,uint32(r)+8))
if R!=0{g=r
goto b
}
Fn12090(m,f,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
g=28089048
b:c= *_i32(a,uint32(g))
T=int32(*_u8(a,uint32(c)+4))
if T&64==0{goto o
}
p: *_i32(a,uint32(e)+24)=c
s=10
if c==0{goto g
}
t= *_i32(a,uint32(c)+20)
if t==0{goto g
}
V= *_i32(a,uint32(c)+16)
h=V
u=t<<4
q:W=int32(*_u8(a,uint32(h+8)))
if W==0{goto c
}
l= *_i32(a,uint32(h))
X= *_i32(a,uint32(l)+20)
if X!=0{goto c
}
v= *_i32(a,uint32(l)+4)
Y= *_i32(a,uint32(v)+16)
if Y!=s{goto c
}
Z=Fn37983(m,v+20,9045571,s)
a=m.M
if Z==0{y=l
goto r
}
c:w=16
x=u-w
if x!=0{h=h+w
u=x
goto q
}
g:y=0
r:if y!=0{goto s
}
t:ab= *_i32(a,uint32(l0))
n=ab+56
goto f
a:return 0
j:O= *_i32(a,uint32(d))
*_i32(a,uint32(d))=O+1
goto k
l:Q= *_i32(a,uint32(l0))
n=Q+56
goto f
m:g=l0+f
goto b
n:g=f
goto b
o:U= *_i32(a,uint32(c))
*_i32(a,uint32(c))=U+1
goto p
s:aa= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+12)=aa|4
goto t
}
func Fn13192(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,g,c,l,n,o,p,q,r,s,t,u,h,v,w int32
var x,i,y,f,z,A,j,B,C,D,E,F,d,G,H int32
var e,I int64
k=m.G0
b=k-32
m.G0=b
g= *_i32(a,uint32(l0)+28)
if uint32(g)<=1{goto d
}
Fn11502(m,0,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b+32
return
e: *(*int32)(unsafe.Add(a,_consts[111]))=0
Fn13860(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:c= *(*int32)(unsafe.Add(a,_consts[111]))
if c==0{goto f
}
o=int32(*_u8(a,uint32(c)+48))
if o&4!=0{goto g
}
r= *(*int32)(unsafe.Add(a,_consts[113]))
if r!=0{goto h
}
u= *_i32(a,uint32(c)+192)
h=0
*_i32(a,uint32(u)+32)=h
v= *(*int32)(unsafe.Add(a,_consts[114]))
*_i32(a,uint32(c)+112)=v
w= *(*int32)(unsafe.Add(a,_consts[103]))
*_i32(a,uint32(c)+188)=w
x= *_i32(a,uint32(c)+108)
*_i32(a,uint32(c)+108)=h
e=0
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+24)=e
*_i32(a,uint32(b))=x
if g!=0{goto i
}
*_i32(a,uint32(b)+16)=1
c:Fn13187(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=int32(*_u8(a,uint32(b)+24))
if j&2!=0{goto e
}
if j&1!=0{goto j
}
if l1!=0{goto k
}
Fn13803(m,b+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
f:l= *(*int32)(unsafe.Add(a,_consts[112]))
Fn13876(m,l,8681356,0)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
g:p= *(*int32)(unsafe.Add(a,_consts[112]))
Fn13876(m,p,8681317,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
h:s= *(*int32)(unsafe.Add(a,_consts[112]))
Fn13876(m,s,8448998,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
i:i= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+16)=i
y= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(b)+12)=y
f= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(b)+8)=f
if i&65280==0{goto c
}
z= *_i32(a,uint32(f))
*_i32(a,uint32(f))=z+1
goto c
j:B= *_i32(a,uint32(b)+8)
Fn11965(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
k:D= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=D
I= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=I
goto b
}
func Fn13326(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,x,o,e,p,b,c,f,y,g,h,i,q,r,s,j int32
var t,k,u,l,v,n int32
var w,z int64
d= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(l0)+12)
w= *_i64(a,uint32(l1)+8)
o= *_i32(a,uint32(d+(x|base.I32_wrap_i64(w))<<2))
if o== -1{goto d
}
e=o+d
p= *_i32(a,uint32(e)+24)
if p==l1{n=e
goto b
}
b=e
c=p
e:z= *_i64(a,uint32(b)+16)
if z!=w{goto a
}
if c==0{goto a
}
f= *_i32(a,uint32(c)+16)
y= *_i32(a,uint32(l1)+16)
if f!=y{goto a
}
g=0
if f==g{k=g
goto c
}
h=c+20
i=l1+20
q=f
f:r=int32(*_u8(a,uint32(h)))
s=int32(*_u8(a,uint32(i)))
if r==s{goto g
}
k=r-s
c:if k==0{n=b
goto b
}
a:u= *_i32(a,uint32(b)+12)
if u== -1{goto h
}
l=u+d
v= *_i32(a,uint32(l)+24)
if v!=l1{b=l
c=v
goto e
}
n=l
b:return n
d:return 0
g:j=1
t=q-j
if t!=0{h=h+j
i=i+j
q=t
goto f
}
k=g
goto c
h:return 0
}
func Fn13364(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,B,b,c,f,o,p,C,D,E,F,G,q,r,H int32
var g,s,I,h,i,J,t,u,K,L,v,j,k,w,N,O int32
var l,x,P,Q,R,d,y,n,e,S,T,U int32
z=m.G0
A=m.G4
if z-A<65536{goto e
}
B=m.G0
b=B-16
m.G0=b
c= *_i32(a,uint32(l0)+312)
f= *_i32(a,uint32(l1)+312)
o=(c+f)<<2
p= *_i32(a,uint32(l0)+328)
C=int32(*_u8(a,uint32(l0)))
if C==1{goto f
}
F=Fn11463(m,p,o)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
q=F
g: *_i32(a,uint32(l0)+328)=q
if f!=0{goto h
}
i:L= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=L|262144
v= *_i32(a,uint32(l0)+312)
if uint32(c)<uint32(v){goto j
}
k:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
f:D=Fn11469(m,p,o)
a=m.M
E=m.ExcPending
if E==0{q=D
goto g
}
a:return
h:r=f
l:H= *_i32(a,uint32(l1)+328)
g=r-1
s= *_i32(a,uint32(H+g<<2))
if c==0{goto c
}
I= *_i32(a,uint32(l0)+328)
h=I
i=c
m:J= *_i32(a,uint32(h))
if s!=J{goto n
}
if i!=0{goto o
}
c:u= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(l0)+312)=u+1
K= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(K+u<<2))=s
o:if g!=0{r=g
goto l
}
goto i
n:t=i-1
if t!=0{h=h+4
i=t
goto m
}
goto c
p:n= *_i32(a,uint32(l0)+16)
if n&2!=0{goto q
}
if n&1!=0{goto r
}
if n&268435456!=0{goto s
}
e=8549520
b:S= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b)+8)=T
*_i32(a,uint32(b)+4)=S
*_i32(a,uint32(b))=e
Fn13872(m,16,9204460,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:j=c<<2
k=v
w=c
t:N=int32(*_u8(a,uint32(l0)+16))
if N&1!=0{d=k
goto d
}
O= *_i32(a,uint32(l0)+328)
l= *_i32(a,uint32(O+j))
x= *_i32(a,uint32(l)+292)
if x==0{d=k
goto d
}
P=m.T0[x].(func(*base.Module,int32,int32)int32)(m,l,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto p
}
R= *_i32(a,uint32(l0)+312)
d=R
d:y=w+1
if uint32(y)<uint32(d){j=j+4
k=d
w=y
goto t
}
goto k
q:e=8502995
goto b
r:e=8996001
goto b
s:e=8771524
goto b
}
func Fn13861(m*base.Module){a:=m.M
var s,S,b,t,u,v,T,U,h,w,i,x,y,V,c,z int32
var A,B,W,X,Y,j,C,D,d,Z,E,aa,F,ab,ac,e int32
var f,G,k,ad,H,g,l,ae,n,af,I,ag,J,K,o,L int32
var N,ah,p,ai,aj,O,P,q,Q,R,ak,r,al int32
var am,an int64
_,_,_=T,X,ac
s=0
S=m.G0
b=S-192
m.G0=b
t=s
u= -1
v=s
f:if u!=1{goto g
}
i=v
x=t
h:if x==0{goto i
}
j: *(*int32)(unsafe.Add(a,_consts[35]))=i
m.G0=b+192
return
g:T=28089328
U= *(*int32)(unsafe.Add(a,_consts[35]))
h=b+16
*(*int32)(unsafe.Add(a,_consts[35]))=h
w=b+12
if w!=0{*_i32(a,uint32(h)+4)=1
*_i32(a,uint32(h))=w
i=U
x=0
goto h
}
base.Wasm_trap_unreachable()
for{}
i:y=0
V=m.G0
c=V-192
m.G0=c
z=y
A=y
B= -1
k:if B!=1{goto l
}
D=z
d=A
m:if D==0{goto n
}
*(*int32)(unsafe.Add(a,_consts[35]))=d
ac=28089748
e= *(*int32)(unsafe.Add(a,_consts[115]))
if e==0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[116]))
if uint32(f)<2{goto a
}
G=e+4
if f&1==0{goto o
}
H=G
p:if f&1073741823==2{goto a
}
g=H
q:l= *_i32(a,uint32(g))
if l&1==0{goto r
}
s:n= *_i32(a,uint32(g+4))
if n&1==0{goto t
}
u:I=g+8
if I!=e+f<<2{g=I
goto q
}
a: *(*int32)(unsafe.Add(a,_consts[35]))=d
m.G0=c+192
goto j
b:aj=int32(m.ExcTag)
an=int64(m.ExcVals[0])
m.ExcPending=0
if aj==0{goto v
}
m.ExcPending=1
w:return
l:W=int32(*(*uint8)(unsafe.Add(a,_consts[117])))
if W==1{goto x
}
y:X=28089328
Y= *(*int32)(unsafe.Add(a,_consts[35]))
j=c+16
*(*int32)(unsafe.Add(a,_consts[35]))=j
C=c+12
if C==0{goto z
}
*_i32(a,uint32(j)+4)=1
*_i32(a,uint32(j))=C
D=0
d=Y
goto m
x: *(*int32)(unsafe.Add(a,_consts[118]))=8784
goto y
z:base.Wasm_trap_unreachable()
for{}
c:ag=int32(m.ExcTag)
am=int64(m.ExcVals[0])
m.ExcPending=0
if ag==0{goto A
}
m.ExcPending=1
goto b
n:Z= *(*int32)(unsafe.Add(a,_consts[119]))
E=Z
B:Fn13321(m,28089216,8785)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
F= *(*int32)(unsafe.Add(a,_consts[119]))
if E!=F{E=F
goto B
}
Fn13593(m,28089748)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
goto a
o:k= *_i32(a,uint32(G))
if k&1==0{goto C
}
D:H=e+8
goto p
C:ad= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=ad|256
goto D
r:ae= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=ae|256
goto s
t:af= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=af|256
goto u
A:J=int32(am)
m.G0=c
K= *_i32(a,uint32(J+4))
o= *_i32(a,uint32(J))
L=c+12
N= *_i32(a,uint32(o)+4)
if N==0{goto d
}
if L==0{goto d
}
ah= *_i32(a,uint32(o))
if ah==L{goto E
}
p=0
F:if p==0{goto G
}
z=K
A=d
B=p
goto k
d:base.Wasm_trap_unreachable()
for{}
E:p=N
goto F
G:Fn14365(m,o,K)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
v:O=int32(an)
m.G0=b
P= *_i32(a,uint32(O+4))
q= *_i32(a,uint32(O))
Q=b+12
R= *_i32(a,uint32(q)+4)
if R==0{goto e
}
if Q==0{goto e
}
ak= *_i32(a,uint32(q))
if ak==Q{goto H
}
r=0
I:if r==0{goto J
}
t=P
u=r
v=i
goto f
e:base.Wasm_trap_unreachable()
for{}
H:r=R
goto I
J:Fn14365(m,q,P)
a=m.M
al=m.ExcPending
if al!=0{goto w
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14190(m*base.Module,l0 int32,l1 int32){a:=m.M
var ab,c,k,ac,l,z,A,B,C,i,n,ad,o,b,D,ae int32
var af,ag,ah,p,d,E,ai,aj,F,j,ak,G,q,r,H,I int32
var al,J,s,t,am,an,ao,ap,u,aq,ar,K,e,L,N,as int32
var at,v,w,O,P,Q,R,S,f,au,av,T,g,U,V,aw int32
var ax,x,y,W,X,Y,Z,aa,h,ay,az int32
var aA,aB,aC int64
ab=m.G0
c=ab-16
m.G0=c
k= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(l1))
l= *_i32(a,uint32(ac))
if k<l{goto e
}
*_i32(a,uint32(c)+8)=0
z=l-1
A=k-z
*_i32(a,uint32(c)+4)=A
B= *_i32(a,uint32(l0)+12)
C=2
*_i32(a,uint32(c)+12)=B+z<<(uint(C)%32)
i=A
n=B+k<<(uint(C)%32)-4
g:ad= *_i32(a,uint32(n))
if ad!=0{o=i
goto h
}
if base.B2i32(i<2)==0{i=i-1
n=n-4
goto g
}
o=0
h:aA=int64(*_i32(a,uint32(l1)+4))
*_i32(a,uint32(c))=o
if 76695843<=aA+base.I64_extend_i32_s(o){goto b
}
b=l1+20
D=l1+4
if D==c{goto i
}
ag=Fn31618(m,c,D,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
p=ag
j:if p!=0{goto k
}
d=l+1
E=0
if E<d{goto l
}
f:s= *_i32(a,uint32(l1))
aB=int64(*_i32(a,uint32(s)))
aC=int64(*_i32(a,uint32(l1)+20))
if 76695843<=aB+aC{goto b
}
t=l1+36
if b==s{goto m
}
ao=Fn31618(m,b,s,t)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
u=ao
n:if u!=0{goto o
}
Fn14157(m,l0,l0,t)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
K= *_i32(a,uint32(l1))
e= *_i32(a,uint32(l0))
L= *_i32(a,uint32(K))
if L<e{goto p
}
if e<L{goto q
}
if 0<e{goto r
}
s:f=0
c:if f== -1{goto e
}
t:au= *_i32(a,uint32(l1))
Fn14157(m,l0,l0,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
T= *_i32(a,uint32(l1))
g= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T))
if U<g{goto u
}
if g<U{goto v
}
if 0<g{goto w
}
x:h=0
d:if h!= -1{goto t
}
e:m.G0=c+16
return
b:Fn14151(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:Fn14149(m,9722699)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:ae=Fn31622(m,c,b)
a=m.M
af=m.ExcPending
if af==0{p=ae
goto j
}
a:return
k:if p== -2{goto y
}
goto b
l:ai= *_i32(a,uint32(b))
if ai<=d{goto z
}
aj= *_i32(a,uint32(b)+12)
F=E
j=aj
A:ak= *_i32(a,uint32(j+d<<2))
*_i32(a,uint32(j))=ak
G=j+4
q=F+1
r= *_i32(a,uint32(b))
if q<r-d{F=q
j=G
goto A
}
H=r-q
if 0<H{goto B
}
J=r
C: *_i32(a,uint32(b))=J-d
goto f
z:Fn31624(m,b)
a=m.M
goto f
B:I=H<<2
if I!=0{goto D
}
E:al= *_i32(a,uint32(b))
J=al
goto C
D:base.MemoryFill(m,G,int32(0),I)
goto E
m:am=Fn31622(m,b,t)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
u=am
goto n
o:if u!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
p:f=1
goto c
q:f= -1
goto c
r:N=e<<2-4
as= *_i32(a,uint32(l0)+12)
at= *_i32(a,uint32(K)+12)
v=N+as
w=at+N
O=e
F:P= *_i32(a,uint32(v))
Q= *_i32(a,uint32(w))
if uint32(Q)<uint32(P){goto G
}
if uint32(P)<uint32(Q){goto H
}
R=4
S=O-1
if S!=0{v=v-R
w=w-R
O=S
goto F
}
goto s
G:f=1
goto c
H:f= -1
goto c
u:h=1
goto d
v:h= -1
goto d
w:V=g<<2-4
aw= *_i32(a,uint32(l0)+12)
ax= *_i32(a,uint32(T)+12)
x=V+aw
y=ax+V
W=g
I:X= *_i32(a,uint32(x))
Y= *_i32(a,uint32(y))
if uint32(Y)<uint32(X){goto J
}
if uint32(X)<uint32(Y){goto K
}
Z=4
aa=W-1
if aa!=0{x=x-Z
y=y-Z
W=aa
goto I
}
goto x
J:h=1
goto d
K:h= -1
goto d
}
func Fn14978(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,i,j,k,l,e,n,o,p,q,r,s,f,t,g int32
var u,h,v,w int32
var d int64
_=v
b=Fn38022(m,95808)
a=m.M
if b==0{goto e
}
c=0
*_i32(a,uint32(b)+uint32(_consts[120]))=c
*_i32(a,uint32(b)+uint32(_consts[121]))=c
*_i32(a,uint32(b)+uint32(_consts[122]))=c
d=0
*_i64(a,uint32(b)+uint32(_consts[123]))=d
*_i32(a,uint32(b)+uint32(_consts[124]))=c
*_i32(a,uint32(b)+uint32(_consts[125]))=c
*_i64(a,uint32(b)+uint32(_consts[126]))=d
*_i64(a,uint32(b)+uint32(_consts[127]))=d
*_i32(a,uint32(b)+uint32(_consts[128]))=c
*_i32(a,uint32(b)+uint32(_consts[129]))=c
*_i64(a,uint32(b)+uint32(_consts[130]))=d
*_i64(a,uint32(b)+uint32(_consts[131]))=d
*_i32(a,uint32(b)+uint32(_consts[132]))=c
*_i64(a,uint32(b)+uint32(_consts[133]))=1
*_i64(a,uint32(b)+uint32(_consts[134]))=d
*_i32(a,uint32(b)+uint32(_consts[135]))=134217729
*_i64(a,uint32(b)+uint32(_consts[136]))=d
*_i32(a,uint32(b)+uint32(_consts[137]))=c
i= *_i32(a,uint32(b)+uint32(_consts[127]))
if i==c{goto b
}
j= *_i32(a,uint32(b)+uint32(_consts[138]))
if j!=1{goto b
}
k= *_i32(a,uint32(b)+uint32(_consts[139]))
Fn14966(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[138]))=0
*_i64(a,uint32(b)+uint32(_consts[139]))=0
b:e=0
*_i32(a,uint32(b)+uint32(_consts[130]))=e
*_i32(a,uint32(b)+uint32(_consts[127]))=e
*_i32(a,uint32(b)+uint32(_consts[133]))=1
n= *_i32(a,uint32(b)+uint32(_consts[136]))
if n==e{goto c
}
o= *_i32(a,uint32(b)+uint32(_consts[132]))
if o==0{goto c
}
p=Fn14977(m,b,l0,l1,l2,l3,0,1)
a=m.M
h=p
f:v=Fn14974(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return h
e:return-64
a:return 0
c:q= *_i32(a,uint32(b)+uint32(_consts[138]))
switch q+1{case 0:goto d
default:case 2:goto g
}
r= *_i32(a,uint32(b)+uint32(_consts[139]))
Fn14966(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
*_i32(a,uint32(b)+uint32(_consts[138]))=f
*_i64(a,uint32(b)+uint32(_consts[139]))=0
g=f
h:u=Fn14977(m,b,l0,l1,l2,l3,g,0)
a=m.M
h=u
goto f
d:t= *_i32(a,uint32(b)+uint32(_consts[120]))
g=t
goto h
g: *_i32(a,uint32(b)+uint32(_consts[138]))=0
goto d
}
func Fn15270(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var r,b,c,s,t,u,v,w,x,e,y,z,A,B,C,D int32
var E,F,g,G,H,I,J,K,L,h,N,O,P,Q,i,R int32
var j,S,T,U,d,k,V,l int32
var f,n,o,p,q int64
_=v
r=m.G0
b=r-32
m.G0=b
c= *_i32(a,uint32(l1)+36)
s=int32(*_u8(a,uint32(c)+52))
if s&64!=0{e=c
goto c
}
t= *_i32(a,uint32(c)+20)
u= *_i32(a,uint32(c)+16)
if 249<t-u{e=c
goto c
}
v=Fn15280(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l1)+36)
e=x
c:y= *_i32(a,uint32(e)+12)
z= *_i32(a,uint32(e)+16)
Fn15271(m,b+24,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0))=f
n=int64(uint64(f)>>32)
if n!=0{goto e
}
*_i32(a,uint32(l0)+4)=0
J= *_i32(a,uint32(l1)+36)
K= *_i32(a,uint32(J)+16)
L=int32(*_u8(a,uint32(K)))
if L!=58{goto b
}
d:h=Fn15207(m,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if h!=0{goto f
}
g:Q= *_i32(a,uint32(l1)+296)
i= *_i32(a,uint32(l1)+36)
R= *_i32(a,uint32(i)+12)
j=R+(z-y)
S= *_i32(a,uint32(i)+16)
Fn15104(m,b+24,Q,j,S-j)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
p= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0))=p
q=int64(uint64(p)>>32)
if q==0{goto h
}
d=0
*_i32(a,uint32(l1)+356)=d
*_i64(a,uint32(b)+4)=0
k=base.I32_wrap_i64(q)
*_i32(a,uint32(b))=k
Fn15275(m,l1,3,202,2,k,d,d,d,9827285,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l=d
i: *_i32(a,uint32(l2)+4)=l
*_u32(a,uint32(l2))=uint32(f)
b:m.G0=b+32
return
a:return
e:B= *_i32(a,uint32(l1)+36)
C= *_i32(a,uint32(B)+16)
D=int32(*_u8(a,uint32(C)))
if D==58{goto j
}
g=0
k:G= *_i32(a,uint32(l1)+36)
H= *_i32(a,uint32(G)+16)
I=int32(*_u8(a,uint32(H)))
if I==58{goto d
}
l=g
goto i
j:Fn15283(m,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn15271(m,b+24,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0))=o
if uint64(o)<4294967296{goto d
}
g=base.I32_wrap_i64(n)
goto k
f:O= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[O].(func(*base.Module,int32))(m,h)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto g
h:Fn15273(m,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
goto b
}
func Fn15495(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bx,c,z,am,an,by,e,ao,ap,aq,ar,E,as,F,bz,bA int32
var G,t,H,at,au,av,aw,bB,I,f,J,ax,ay,g,bC,az int32
var aA,bD,h,aB,aC,aD,aE,K,aF,L,bE,bF,N,u,O,aG int32
var aH,aI,aJ,bG,P,i,C,bH,aK,aL,bI,j,aM,aN,aO,aP int32
var Q,aQ,R,bJ,bK,S,v,T,aR,aS,aT,aU,bL,U,r,bM int32
var A,d,bN,aV,aW,B,aX,bO,k,aY,aZ,a0,a1,V,a2,W int32
var bP,bQ,X,w,Y,a3,a4,a5,a6,bR,Z,l,aa,a7,n,a8 int32
var a9,ba,bb,bS,o,bc,bd,be,bf,ab,bg,ac,bT,bU,ad,x int32
var ae,bh,bi,bj,bk,bV,af,p,bl,bW,D,bX,bm,ag,bn,bY int32
var q,bo,bp,bq,br,ah,bs,ai,bZ,b0,aj,y,ak,bt,bu,bv int32
var bw,b1,al,s,b2,b int32
if l0!=0{goto o
}
c=0
p:switch l1-2{case 0,1,3,8:goto q
case 2,4:goto r
case 5:goto s
case 6,7:goto t
default:b=1
}
a:return b
o:bx= *_i32(a,uint32(l0)+92)
c=bx&4
goto p
u:return base.B2i32(a7==0)
s:D=0
if l2==D{b=D
goto a
}
bX=int32(*_u8(a,uint32(l2)))
if bX==0{b=D
goto a
}
bm= -1
ag=c|2
bn=0
bY=m.G0
q=bY-16
m.G0=q
bo=(bn-ag&1)&58
bp=int32(*_i8(a,uint32(l2)))
if bp<bn{goto v
}
br=bp&255
if bo==br{s=l2
goto b
}
*_i32(a,uint32(q)+12)=1
ah=br
w:bs=2
ai=int32(uint32(ag)>>(uint(bs)%32))&1
if ag&bs!=0{goto x
}
b0=Fn15206(m,ah,ai)
a=m.M
if b0==0{s=l2
goto b
}
y:aj= *_i32(a,uint32(q)+12)
if uint32(bm)<uint32(aj){goto h
}
y=l2+aj
ak=bm-aj
z:bt=int32(*_i8(a,uint32(y)))
if 0<=bt{goto A
}
*_i32(a,uint32(q)+12)=4
bv=Fn15595(m,y,q+12)
a=m.M
if bv<0{s=y
goto b
}
bw=bv
B:b1=Fn15205(m,bw,ai)
a=m.M
if b1==0{s=y
goto b
}
al= *_i32(a,uint32(q)+12)
if uint32(ak)<uint32(al){goto h
}
y=y+al
ak=ak-al
goto z
t:A=0
if l2==A{b=A
goto a
}
d=l2
C:bN=int32(*_u8(a,uint32(d)))
aV=bN-9
if 23<uint32(aV){goto i
}
if int32(1)<<(uint(aV)%32)&8388627==0{goto i
}
d=d+1
goto C
q:C=0
if l2==C{b=C
goto a
}
bH=int32(*_u8(a,uint32(l2)))
if bH==0{b=C
goto a
}
aK= -1
aL=0
bI=m.G0
j=bI-16
m.G0=j
aM=(aL-c&1)&58
aN=int32(*_i8(a,uint32(l2)))
if aN<aL{goto D
}
aP=aN&255
if aM==aP{r=l2
goto c
}
*_i32(a,uint32(j)+12)=1
Q=aP
E:aQ=2
R=int32(uint32(c)>>(uint(aQ)%32))&1
if c&aQ!=0{goto F
}
bK=Fn15206(m,Q,R)
a=m.M
if bK==0{r=l2
goto c
}
G:S= *_i32(a,uint32(j)+12)
if uint32(aK)<uint32(S){goto j
}
v=l2+S
T=aK-S
H:aR=int32(*_i8(a,uint32(v)))
if 0<=aR{goto I
}
*_i32(a,uint32(j)+12)=4
aT=Fn15595(m,v,j+12)
a=m.M
if aT<0{r=v
goto c
}
aU=aT
J:bL=Fn15205(m,aU,R)
a=m.M
if bL==0{r=v
goto c
}
U= *_i32(a,uint32(j)+12)
if uint32(T)<uint32(U){goto j
}
v=v+U
T=T-U
goto H
r:z=0
if l2==z{b=z
goto a
}
am= -1
an=0
by=m.G0
e=by-16
m.G0=e
ao=(an-c&1)&58
ap=int32(*_i8(a,uint32(l2)))
if ap<an{goto K
}
ar=ap&255
if ao==ar{f=l2
goto d
}
*_i32(a,uint32(e)+12)=1
E=ar
L:as=2
F=int32(uint32(c)>>(uint(as)%32))&1
if c&as!=0{goto M
}
bA=Fn15206(m,E,F)
a=m.M
if bA==0{f=l2
goto d
}
N:G= *_i32(a,uint32(e)+12)
if uint32(am)<uint32(G){goto k
}
t=l2+G
H=am-G
O:at=int32(*_i8(a,uint32(t)))
if 0<=at{goto P
}
*_i32(a,uint32(e)+12)=4
av=Fn15595(m,t,e+12)
a=m.M
if av<0{f=t
goto d
}
aw=av
Q:bB=Fn15205(m,aw,F)
a=m.M
if bB==0{f=t
goto d
}
I= *_i32(a,uint32(e)+12)
if uint32(H)<uint32(I){goto k
}
t=t+I
H=H-I
goto O
R:if f==0{b=z
goto a
}
if f==l2{b=z
goto a
}
J=f
S:ax=int32(*_u8(a,uint32(J)))
if ax==32{goto T
}
return base.B2i32(ax==0)
d:m.G0=e+16
goto R
K: *_i32(a,uint32(e)+12)=4
aq=Fn15595(m,l2,e+12)
a=m.M
if 0<=aq{E=aq
goto L
}
f=l2
goto d
M:bz=Fn15205(m,E,F)
a=m.M
if bz!=0{goto N
}
f=l2
goto d
k:f=0
goto d
P:au=at&255
if ao==au{f=t
goto d
}
*_i32(a,uint32(e)+12)=1
aw=au
goto Q
T:ay=J
U:g=ay+1
bC=int32(*_u8(a,uint32(g)))
if bC==32{ay=g
goto U
}
az= -1
aA=0
bD=m.G0
h=bD-16
m.G0=h
aB=(aA-c&1)&58
aC=int32(*_i8(a,uint32(g)))
if aC<aA{goto V
}
aE=aC&255
if aB==aE{i=g
goto e
}
*_i32(a,uint32(h)+12)=1
K=aE
W:aF=2
L=int32(uint32(c)>>(uint(aF)%32))&1
if c&aF!=0{goto X
}
bF=Fn15206(m,K,L)
a=m.M
if bF==0{i=g
goto e
}
Y:N= *_i32(a,uint32(h)+12)
if uint32(az)<uint32(N){goto l
}
u=g+N
O=az-N
Z:aG=int32(*_i8(a,uint32(u)))
if 0<=aG{goto aa
}
*_i32(a,uint32(h)+12)=4
aI=Fn15595(m,u,h+12)
a=m.M
if aI<0{i=u
goto e
}
aJ=aI
ab:bG=Fn15205(m,aJ,L)
a=m.M
if bG==0{i=u
goto e
}
P= *_i32(a,uint32(h)+12)
if uint32(O)<uint32(P){goto l
}
u=u+P
O=O-P
goto Z
ac:if i==0{b=z
goto a
}
if i!=g{J=i
goto S
}
b=z
goto a
e:m.G0=h+16
goto ac
V: *_i32(a,uint32(h)+12)=4
aD=Fn15595(m,g,h+12)
a=m.M
if 0<=aD{K=aD
goto W
}
i=g
goto e
X:bE=Fn15205(m,K,L)
a=m.M
if bE!=0{goto Y
}
i=g
goto e
l:i=0
goto e
aa:aH=aG&255
if aB==aH{i=u
goto e
}
*_i32(a,uint32(h)+12)=1
aJ=aH
goto ab
ad:if r==0{b=C
goto a
}
bM=int32(*_u8(a,uint32(r)))
return base.B2i32(bM==0)
c:m.G0=j+16
goto ad
D: *_i32(a,uint32(j)+12)=4
aO=Fn15595(m,l2,j+12)
a=m.M
if 0<=aO{Q=aO
goto E
}
r=l2
goto c
F:bJ=Fn15205(m,Q,R)
a=m.M
if bJ!=0{goto G
}
r=l2
goto c
j:r=0
goto c
I:aS=aR&255
if aM==aS{r=v
goto c
}
*_i32(a,uint32(j)+12)=1
aU=aS
goto J
ae:aW= -1
B=c|2
aX=0
bO=m.G0
k=bO-16
m.G0=k
aY=(aX-B&1)&58
aZ=int32(*_i8(a,uint32(d)))
if aZ<aX{goto af
}
a1=aZ&255
if aY==a1{l=d
goto f
}
*_i32(a,uint32(k)+12)=1
V=a1
ag:a2=2
W=int32(uint32(B)>>(uint(a2)%32))&1
if B&a2!=0{goto ah
}
bQ=Fn15206(m,V,W)
a=m.M
if bQ==0{l=d
goto f
}
ai:X= *_i32(a,uint32(k)+12)
if uint32(aW)<uint32(X){goto m
}
w=d+X
Y=aW-X
aj:a3=int32(*_i8(a,uint32(w)))
if 0<=a3{goto ak
}
*_i32(a,uint32(k)+12)=4
a5=Fn15595(m,w,k+12)
a=m.M
if a5<0{l=w
goto f
}
a6=a5
al:bR=Fn15205(m,a6,W)
a=m.M
if bR==0{l=w
goto f
}
Z= *_i32(a,uint32(k)+12)
if uint32(Y)<uint32(Z){goto m
}
w=w+Z
Y=Y-Z
goto aj
i:goto ae
am:if l==0{b=A
goto a
}
if d==l{b=A
goto a
}
aa=l
an:a7=int32(*_u8(a,uint32(aa)))
if a7!=32{goto u
}
n=aa
a8=32
ao:a9=a8&255
if a9!=32{goto ap
}
bl=n+1
bW=int32(*_u8(a,uint32(bl)))
n=bl
a8=bW
goto ao
f:m.G0=k+16
goto am
af: *_i32(a,uint32(k)+12)=4
a0=Fn15595(m,d,k+12)
a=m.M
if 0<=a0{V=a0
goto ag
}
l=d
goto f
ah:bP=Fn15205(m,V,W)
a=m.M
if bP!=0{goto ai
}
l=d
goto f
m:l=0
goto f
ak:a4=a3&255
if aY==a4{l=w
goto f
}
*_i32(a,uint32(k)+12)=1
a6=a4
goto al
ap:if a9==0{b=1
goto a
}
ba= -1
bb=0
bS=m.G0
o=bS-16
m.G0=o
bc=(bb-B&1)&58
bd=int32(*_i8(a,uint32(n)))
if bd<bb{goto aq
}
bf=bd&255
if bc==bf{p=n
goto g
}
*_i32(a,uint32(o)+12)=1
ab=bf
ar:bg=2
ac=int32(uint32(B)>>(uint(bg)%32))&1
if B&bg!=0{goto as
}
bU=Fn15206(m,ab,ac)
a=m.M
if bU==0{p=n
goto g
}
at:ad= *_i32(a,uint32(o)+12)
if uint32(ba)<uint32(ad){goto n
}
x=n+ad
ae=ba-ad
au:bh=int32(*_i8(a,uint32(x)))
if 0<=bh{goto av
}
*_i32(a,uint32(o)+12)=4
bj=Fn15595(m,x,o+12)
a=m.M
if bj<0{p=x
goto g
}
bk=bj
aw:bV=Fn15205(m,bk,ac)
a=m.M
if bV==0{p=x
goto g
}
af= *_i32(a,uint32(o)+12)
if uint32(ae)<uint32(af){goto n
}
x=x+af
ae=ae-af
goto au
ax:if p==0{b=A
goto a
}
if n!=p{aa=p
goto an
}
b=A
goto a
g:m.G0=o+16
goto ax
aq: *_i32(a,uint32(o)+12)=4
be=Fn15595(m,n,o+12)
a=m.M
if 0<=be{ab=be
goto ar
}
p=n
goto g
as:bT=Fn15205(m,ab,ac)
a=m.M
if bT!=0{goto at
}
p=n
goto g
n:p=0
goto g
av:bi=bh&255
if bc==bi{p=x
goto g
}
*_i32(a,uint32(o)+12)=1
bk=bi
goto aw
ay:if s==0{b=D
goto a
}
b2=int32(*_u8(a,uint32(s)))
return base.B2i32(b2==0)
b:m.G0=q+16
goto ay
v: *_i32(a,uint32(q)+12)=4
bq=Fn15595(m,l2,q+12)
a=m.M
if 0<=bq{ah=bq
goto w
}
s=l2
goto b
x:bZ=Fn15205(m,ah,ai)
a=m.M
if bZ!=0{goto y
}
s=l2
goto b
h:s=0
goto b
A:bu=bt&255
if bo==bu{s=y
goto b
}
*_i32(a,uint32(q)+12)=1
bw=bu
goto B
}
func Fn15825(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,n,o,p,b,q,r,g,h,e,s,t,u,i,v,w int32
var x,y,z,A,B,j,k,f,C,D,E,l,F,G,c int32
d=0
n=m.G0
o=m.G4
if n-o<65536{goto f
}
p=m.G0
b=p-208
m.G0=b
base.MemoryFill(m,b+8,int32(0),int32(116))
*_i32(a,uint32(b)+36)=9
q= *_i32(a,uint32(l0))
switch q-2{case 0:goto g
case 1:goto h
case 2,7:goto i
default:c=d
}
a:m.G0=b+208
return c
f:base.Wasm_trap_unreachable()
for{}
c:B= *_i32(a,uint32(l1))
switch B-4{case 0,5:goto j
default:c=d
goto a
}
g:y= *_i32(a,uint32(l0)+24)
z=Fn15825(m,y,l1)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z!=0{c=d
goto a
}
goto c
h:x= *_i32(a,uint32(l1))
c=base.B2i32(x!=3)
goto a
i:r= *_i32(a,uint32(l1))
if r==3{goto k
}
g= *_i32(a,uint32(l0)+8)
if g!=0{goto l
}
h=9844350
m: *_i32(a,uint32(b)+156)=h
e= *_i32(a,uint32(l0)+12)
if e!=0{goto n
}
*_i32(a,uint32(b)+184)=0
d:t=Fn15863(m,b+8,l1,b+148)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{goto c
}
i= *_i32(a,uint32(l0)+40)
if i==0{c=d
goto a
}
v=Fn15825(m,i,l1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v!=0{goto c
}
c=d
goto a
k:c=1
goto a
l:h=g
goto m
n:s=int32(*_u8(a,uint32(e)))
if s!=0{*_i32(a,uint32(b)+132)=e
*_i32(a,uint32(b)+184)=b+124
goto d
}
*_i32(a,uint32(b)+184)=0
goto d
b:return 0
j:j= *_i32(a,uint32(l1)+8)
if j!=0{goto o
}
k=9844350
p: *_i32(a,uint32(b)+156)=k
*_i32(a,uint32(b)+184)=b+124
f= *_i32(a,uint32(l1)+12)
if f!=0{goto q
}
*_i32(a,uint32(b)+132)=9844350
e:D=Fn15863(m,b+8,l0,b+148)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D==0{goto r
}
l= *_i32(a,uint32(l1)+40)
if l==0{c=d
goto a
}
F=Fn15825(m,l,l0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
c=F
goto a
o:k=j
goto p
q:C=int32(*_u8(a,uint32(f)))
if C!=0{*_i32(a,uint32(b)+132)=f
goto e
}
*_i32(a,uint32(b)+184)=0
goto e
r:c=1
goto a
}
func Fn15843(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,E,F,f,s,G,t,u,H,v,I,J,K,L,g int32
var h,N,b,O,P,Q,R,S,T,w,U,V,W,d,e,i int32
var j,x,X,y,c,Y,k,Z,aa,l,n,z,ab,ac,A,B int32
var C,D,o,ad,p,ae int32
q= -1
if l1==0{p=q
goto e
}
if l2==0{p=q
goto e
}
r= *_i32(a,uint32(l1))
E= *_i32(a,uint32(l1)+4)
if E<=r{goto f
}
g=r
g:if 0<g{goto h
}
o=g
i: *_i32(a,uint32(l1))=o+1
ad= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(ad+o<<2))=l2
p=1
e:return p
c:Fn15837(m,l0,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto d
}
return 0
f:F= *_i32(a,uint32(l1)+8)
f=4
s=Fn15576(m,F,f,l1+f,f)
a=m.M
G=m.ExcPending
if G!=0{goto d
}
if s==0{goto j
}
*_i32(a,uint32(l1)+8)=s
L= *_i32(a,uint32(l1))
g=L
goto g
d:return 0
j:t=0
u= *_i32(a,uint32(l0)+12)
if u==t{goto k
}
v=t
l:I= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=I+1
J= *_i32(a,uint32(l0))
Fn15147(m,u,v,J,19,0)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
return-1
k:H= *_i32(a,uint32(l0)+4)
v=H
goto l
h:h=0
m:N= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(N+h<<2))
if b==0{goto a
}
if l2==b{goto c
}
O= *_i32(a,uint32(l2))
P= *_i32(a,uint32(b))
if O!=P{goto a
}
Q= *_i32(a,uint32(l2)+4)
R= *_i32(a,uint32(b)+4)
if Q!=R{goto a
}
S= *_i32(a,uint32(l2)+16)
T= *_i32(a,uint32(b)+16)
if S!=T{goto a
}
w= *_i32(a,uint32(l2)+8)
U= *_i32(a,uint32(b)+8)
if w!=U{goto a
}
V= *_i32(a,uint32(l2)+24)
W= *_i32(a,uint32(b)+24)
if V!=W{goto a
}
d= *_i32(a,uint32(l2)+20)
e= *_i32(a,uint32(b)+20)
if d!=e{goto n
}
k=w
o:if k<=0{goto c
}
Z= *_i32(a,uint32(b)+28)
aa= *_i32(a,uint32(l2)+28)
l=Z
n=aa
z=k
p:ab= *_i32(a,uint32(n))
ac= *_i32(a,uint32(l))
if ab!=ac{goto a
}
A=4
B=z-1
if B!=0{l=l+A
n=n+A
z=B
goto p
}
goto c
q:o=D
goto i
a:C=h+1
D= *_i32(a,uint32(l1))
if C<D{h=C
goto m
}
goto q
n:if d==e{goto r
}
if d==0{goto s
}
if e==0{goto t
}
i=d
j=e
u:x=int32(*_u8(a,uint32(i)))
X=int32(*_u8(a,uint32(j)))
if x!=X{goto v
}
y=1
if x!=0{i=i+y
j=j+y
goto u
}
c=1
b:if c==0{goto a
}
Y= *_i32(a,uint32(l2)+8)
k=Y
goto o
r:c=1
goto b
s:c=0
goto b
t:c=0
goto b
v:c=0
goto b
}
func Fn16008(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,s,t,c,I,j,u,k,l,v,J,w,h,x,d int32
var y,K,L,N,O,P,n,Q,z,R,S,A,B,e,T,o int32
var C,p,q,D,U,E,i,F,f,G,V,W,X,Y,Z,r int32
var aa,H,ab,ac int32
_,_=L,W
g=m.G0
b=g+ -64
m.G0=b
if l2|l3==0{goto a
}
if l3==1073741824{goto a
}
if l3==0{goto i
}
if uint32(l2)<=uint32(l3){goto a
}
A=0
B= *_i32(a,uint32(l1)+44)
if B==A{f=A
goto e
}
e=B
j:T= *_i32(a,uint32(e)+36)
if T!=0{goto f
}
o= *_i32(a,uint32(e)+8)
C=8549618
if o==C{goto k
}
if o==0{goto l
}
p=o
q=C
m:D=int32(*_u8(a,uint32(p)))
U=int32(*_u8(a,uint32(q)))
if D!=U{goto n
}
E=1
if D!=0{p=p+E
q=q+E
goto m
}
i=1
c:if i==0{goto f
}
f=e
e:G=0
*_i32(a,uint32(b)+60)=G
V= *_i32(a,uint32(f)+20)
W=Fn15902(m,g+-4,G,V)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
Y= *_i32(a,uint32(f)+8)
Z= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b))=Z
*_i32(a,uint32(b)+4)=Y
*_i32(a,uint32(b)+8)=9561462
*_i64(a,uint32(b)+12)=0
r=0
Fn15910(m,l0,f,3043,2,r,r,r,9801948,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
H= *_i32(a,uint32(b)+60)
if H==0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[ab].(func(*base.Module,int32))(m,H)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
a:m.G0=b- -64
return
i:s=0
t= *_i32(a,uint32(l1)+44)
if t==s{d=s
goto g
}
c=t
o:I= *_i32(a,uint32(c)+36)
if I!=0{goto h
}
j= *_i32(a,uint32(c)+8)
u=8549608
if j==u{goto p
}
if j==0{goto q
}
k=j
l=u
r:v=int32(*_u8(a,uint32(k)))
J=int32(*_u8(a,uint32(l)))
if v!=J{goto s
}
w=1
if v!=0{k=k+w
l=l+w
goto r
}
h=1
d:if h==0{goto h
}
d=c
g:y=0
*_i32(a,uint32(b)+60)=y
K= *_i32(a,uint32(d)+20)
L=Fn15902(m,g+-4,y,K)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
O= *_i32(a,uint32(d)+8)
P= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+32)=P
*_i32(a,uint32(b)+36)=O
*_i32(a,uint32(b)+40)=9426013
*_i64(a,uint32(b)+44)=0
n=0
Fn15910(m,l0,d,3044,2,n,n,n,9801948,g+-32)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
z= *_i32(a,uint32(b)+60)
if z==0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[R].(func(*base.Module,int32))(m,z)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto a
t:d=0
goto g
h:x= *_i32(a,uint32(c)+24)
if x!=0{c=x
goto o
}
goto t
p:h=1
goto d
q:h=0
goto d
s:h=0
goto d
b:return
u:f=0
goto e
f:F= *_i32(a,uint32(e)+24)
if F!=0{e=F
goto j
}
goto u
k:i=1
goto c
l:i=0
goto c
n:i=0
goto c
}
func Fn16104(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,d,e,A,B,k,C,D,E,F,G,f,l,H,I,n int32
var J,o,K,L,N,g,h,i,O,p,q,r,s,j,P,b int32
var Q,R,t,S,T,U,V,W,u,X,Y,v,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,w,aj,ak,al,am,an,ao,x,y,ap int32
var aq,ar,as,at,c int32
z=m.G0
d=z-16
m.G0=d
e= -1
if l0==0{c=e
goto b
}
if l2==0{c=e
goto b
}
A= *_i32(a,uint32(l0)+8)
if A==0{c=e
goto b
}
B=int32(*_u8(a,uint32(l2)))
if B==0{c=e
goto b
}
if l3==0{goto c
}
k=Fn15578(m,8565601)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if l1!=0{goto e
}
f=k
f: *_i32(a,uint32(d)+8)=l3
*_i32(a,uint32(d)+4)=f
l= *_i32(a,uint32(l0)+4)
if l==0{goto g
}
H= *_i32(a,uint32(l))
I= *_i32(a,uint32(H))
n=I
h: *_i32(a,uint32(d)+12)=n
J= *_i32(a,uint32(l0)+8)
o=Fn15474(m,J,d+4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if o!=0{goto i
}
if f==0{goto c
}
P= *(*int32)(unsafe.Add(a,_consts[141]))
b=m.T0[P].(func(*base.Module,int32)int32)(m,12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b==0{goto j
}
*_i32(a,uint32(b))=f
t=Fn15578(m,l3)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+4)=t
if t==0{goto k
}
u= *_i32(a,uint32(l0)+4)
if u==0{goto l
}
X= *_i32(a,uint32(u))
Y= *_i32(a,uint32(X))
v=Y
m: *_i32(a,uint32(b)+8)=v
Z= *_i32(a,uint32(l0)+8)
aa=Fn15480(m,Z,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto c
}
Fn16086(m,l0,2,9830615)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(b)+4)
ae= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[ae].(func(*base.Module,int32))(m,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b))
ah= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[ah].(func(*base.Module,int32))(m,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
n:w=b
o:aj= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[aj].(func(*base.Module,int32))(m,w)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c=e
b:m.G0=d+16
return c
c:if l1!=0{goto p
}
x=0
q:y=Fn15592(m,x,l2)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=Fn16098(m,l0,y)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[as].(func(*base.Module,int32))(m,y)
a=m.M
at=m.ExcPending
if at==0{c=aq
goto b
}
a:return 0
e:D=Fn15592(m,k,9362624)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn15592(m,D,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=F
goto f
g:n=0
goto h
i:L= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[L].(func(*base.Module,int32))(m,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g= *_i32(a,uint32(o)+4)
if g!=l3{goto r
}
s:s=0
t:j=s
d:if j!=0{c=e
goto b
}
goto c
r:if g==0{goto u
}
if l3==0{goto v
}
h=g
i=l3
w:O=int32(*_u8(a,uint32(h)))
p=int32(*_u8(a,uint32(i)))
q=O-p
if q!=0{s=q
goto t
}
r=1
if p!=0{h=h+r
i=i+r
goto w
}
goto s
u:j= -1
goto d
v:j=1
goto d
j:Fn16086(m,l0,2,9830615)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
w=f
goto o
k:Fn16086(m,l0,2,9830615)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b))
V= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[V].(func(*base.Module,int32))(m,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto n
l:v=0
goto m
p:al=Fn15578(m,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn15592(m,al,9362624)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
x=an
goto q
}
func Fn16647(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,u,b,v,w,k,x,c,y,z,f,d,l,A,n,e int32
var g,B,C,D,E,F,G,H,I,o,p,J,K,h,L,N int32
var O,P,Q,i,R,S,q,T,U,V,W,r,X,Y,Z,s int32
var t,aa,ab int64
j=0
u=m.G0
b=u-176
m.G0=b
v= *_i32(a,uint32(l0)+4)
w=Fn16340(m,l0)
a=m.M
k=w&255
if uint32(k)<=14{goto e
}
c=j
f:y=Fn18080(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+44)=0
if c!=0{goto g
}
s=j
h:m.G0=b+176
return s
e:x= *_i32(a,uint32(v+k<<2)+840)
c=x
goto f
a:return 0
g:f= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(f)+672)
if d!=0{goto i
}
e=b
j:g=b+112
*_i32(a,uint32(g)+16)=0
t=0
*_i64(a,uint32(g)+8)=t
*_i64(a,uint32(g))=t
B= *_i32(a,uint32(b)+128)
*_i32(a,uint32(e)+16)=B
aa= *_i64(a,uint32(b)+120)
*_i64(a,uint32(e)+8)=aa
ab= *_i64(a,uint32(b)+112)
*_i64(a,uint32(e))=ab
C=Fn16497(m,l0,b+112,64,b+40)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto b
}
E= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(E)+116)
G= *_i32(a,uint32(F)+24)
if G==l1{goto k
}
H= *_i32(a,uint32(l0)+464)
if H!=0{goto l
}
c:i=l0+1272
d:R= *_i32(a,uint32(f))
S= *_i32(a,uint32(f)+672)
q= *_i32(a,uint32(b)+40)
T=Fn18467(m,R,S,y,b,i,q,b+112,q,l3,128,b+44)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto b
}
Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9133211,314,9117893)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
m:r=0
Fn16899(m,l0,80,786691,r,r)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:Fn18832(m,b+48,64)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+44)
s=Z
goto h
i:l=0
if d==l{n=l
goto n
}
A=Fn37997(m,d)
a=m.M
n=A
n: *_i32(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+12)=n
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=8594220
e=b+20
goto j
k:i=l0+1336
goto d
o:o=b+48
p= *_i32(a,uint32(l0)+4)
J= *_i32(a,uint32(p))
K= *_i32(a,uint32(p)+672)
h=0
L= *_i32(a,uint32(b)+40)
N=Fn16642(m,J,K,c,l0+1528,24122156,8,h,h,o,L,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{i=o
goto d
}
Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9133211,117,9007613)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto m
l:I= *_i32(a,uint32(l0)+596)
if I!=0{goto o
}
goto c
goto c
}
func Fn16696(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,f,k,l,g,c,v,h,b,w,n,x,y,z int32
var A,d,o,p,B,C,D,q,E,F,G,H,r,i,I,J int32
var K,L,e,N,O,P,j,Q int32
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
m.G0=u-32
f= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(l1)+4)
if k!=21{goto g
}
n=f
h:if 16385<=uint32(n){goto i
}
A=m.G0
d=A-16
m.G0=d
o= *_i32(a,uint32(l1)+4)
p=o-21
if 3<=uint32(p){goto j
}
q= *_i32(a,uint32(l0)+2668)
if q!=0{goto k
}
r=p
l:i=1
if uint32(i)<uint32(r){e=i
goto b
}
I= *_i32(a,uint32(l1)+8)
if I!=0{e=i
goto b
}
Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9125522,1060,8999243)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn16699(m,l0,10,271)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e=0
b:m.G0=d+16
j=base.B2i32(e!=0)
c:Q=m.G0
m.G0=Q+32
return j
f:base.Wasm_trap_unreachable()
for{}
d:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9129127,289,8999276)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn16699(m,l0,10,443)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j=0
goto c
g:if k!=23{goto d
}
if f==0{goto d
}
l= *_i32(a,uint32(l1)+20)
g=f-1
if g==0{b=g
goto e
}
c=g
m:v=int32(*_u8(a,uint32(c+l)))
if v!=0{b=c
goto e
}
h=c-1
if h!=0{c=h
goto m
}
b=h
e: *_i32(a,uint32(l1)+8)=b
w=int32(*_u8(a,uint32(b+l)))
*_i32(a,uint32(l1)+4)=w
n=b
goto h
i:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9129127,302,8999276)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn16699(m,l0,22,146)
a=m.M
z=m.ExcPending
if z==0{j=0
goto c
}
a:return 0
j:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9125522,1043,8999243)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn16699(m,l0,10,443)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=0
goto b
k: *_u8(a,uint32(d)+15)=uint8(o)
E= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(l0)+2660)
m.T0[q].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,0,E,257,d+15,1,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l1)+4)
r=H-21
goto l
}
func Fn17290(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var x,e,y,Z,z,aa,f,A,ab,B,ac,C,o,D,d,E int64
var ad,F,p,G,ae,H,af,g,I,ag,J,ah,K,L,q int64
var b,c,N,h,O,P,Q,R,S,i,r,s,t,j,T,u int32
var v,U,k,V,l,n,w,W,X,Y int32
x=0
if l2<=0{goto b
}
if 4<=uint32(l2){goto c
}
r=l0
s=l1
t=l2
D=x
d:d=base.I64_extend_i32_u(l3)
j=0
E=D
T=t
e:ad=int64(*_u32(a,uint32(s+j)))
F=ad*d+E
*_u32(a,uint32(r+j))=uint32(F)
u=j+4
p=int64(uint64(F)>>32)
v=T-1
if v!=0{j=u
E=p
T=v
goto e
}
if uint32(t)<4{q=p
goto a
}
U=0
k=U
V=U
G=p
f:l=k+(r+u)
n=k+(s+u)
ae=int64(*_u32(a,uint32(n)))
H=ae*d+G
*_u32(a,uint32(l))=uint32(H)
w=4
af=int64(*_u32(a,uint32(n+w)))
g=32
I=af*d+int64(uint64(H)>>(uint(g)%64))
*_u32(a,uint32(l+w))=uint32(I)
W=8
ag=int64(*_u32(a,uint32(n+W)))
J=ag*d+int64(uint64(I)>>(uint(g)%64))
*_u32(a,uint32(l+W))=uint32(J)
X=12
ah=int64(*_u32(a,uint32(n+X)))
K=ah*d+int64(uint64(J)>>(uint(g)%64))
*_u32(a,uint32(l+X))=uint32(K)
L=int64(uint64(K)>>(uint(g)%64))
Y=V+w
if v!=Y{k=k+16
V=Y
G=L
goto f
}
q=L
a:return base.I32_wrap_i64(q)
b:return 0
c:e=base.I64_extend_i32_u(l3)
b=l0
c=l1
N=l2
y=x
g:Z=int64(*_u32(a,uint32(c)))
z=Z*e+y
*_u32(a,uint32(b))=uint32(z)
h=4
aa=int64(*_u32(a,uint32(c+h)))
f=32
A=aa*e+int64(uint64(z)>>(uint(f)%64))
*_u32(a,uint32(b+h))=uint32(A)
O=8
ab=int64(*_u32(a,uint32(c+O)))
B=ab*e+int64(uint64(A)>>(uint(f)%64))
*_u32(a,uint32(b+O))=uint32(B)
P=12
ac=int64(*_u32(a,uint32(c+P)))
C=ac*e+int64(uint64(B)>>(uint(f)%64))
*_u32(a,uint32(b+P))=uint32(C)
o=int64(uint64(C)>>(uint(f)%64))
Q=16
R=b+Q
S=c+Q
i=N-h
if uint32(h)<=uint32(i){b=R
c=S
N=i
y=o
goto g
}
if i==0{q=o
goto a
}
r=R
s=S
t=i
D=o
goto d
}
func Fn17531(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,t,b,j,u,v,w,x,y,z,k,l,c,A,B,C int32
var g,D,d,E,F,G,H,I,n,J,K,o,p,L,N,O int32
var P,q,Q,R,S,f,h,T,U,V,W,X,e,Y,Z,aa int32
var r int32
var s,ab,ac int64
_,_=w,Z
i=0
t=m.G0
b=t-144
m.G0=b
*_i32(a,uint32(b)+76)=i
j=b+140
if j!=0{goto d
}
e:v= *_i32(a,uint32(b)+140)
w=Fn19064(m,b+80,50,v,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l1!=0{goto f
}
k=0
l=i
g:c=Fn18003(m,l,b+80,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c==0{goto h
}
d=Fn17197(m,24170012)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if d!=0{goto i
}
j:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9133598,429,8700713)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
n=0
Fn17930(m,46,119,n,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=d
b:Fn17981(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn17198(m,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
r=0
k:m.G0=b+144
return r
d:u= *_i32(a,uint32(l0))
*_i32(a,uint32(j))=u
goto e
a:return 0
f:y= *_i32(a,uint32(l1))
z= *_i32(a,uint32(l1)+4)
k=z
l=y
goto g
h:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9133598,423,8700713)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=0
Fn17930(m,46,149,g,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=g
goto b
l:if c==0{goto m
}
K= *_i32(a,uint32(c)+12)
o=1
p=int32(uint32(K)>>(uint(o)%32))&o
n:if p==0{goto c
}
L=Fn18072(m,c,9369073)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto o
}
O=Fn18072(m,c,9376737)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto c
}
q=64
p: *_i32(a,uint32(b)+76)=q
Q=Fn17205(m,d,120,0,b+72)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<=0{e=d
goto b
}
S= *_i32(a,uint32(b)+72)
if S==0{e=d
goto b
}
f=b+32
*_i64(a,uint32(f)+12)= -4294967292
*_i32(a,uint32(f)+8)=b+76
*_i32(a,uint32(f)+4)=2
*_i32(a,uint32(f))=8762882
h=b+12
*_i32(a,uint32(h)+16)=0
s=0
*_i64(a,uint32(h)+8)=s
*_i64(a,uint32(h))=s
T= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=T
ab= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=ab
ac= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=ac
U= *_i32(a,uint32(b)+72)
V=Fn17996(m,U,b+32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{e=d
goto b
}
c:Fn17981(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
r=d
goto k
i:F=Fn17205(m,d,111,0,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if 0<F{goto l
}
goto j
m:p=0
goto n
o:q=32
goto p
}
func Fn17905(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,ag,ah,ai,g,J,aj,ak,t,K,al,am,an,ao,ap,u int32
var e,i,aq,ar,as,j,at,au,av,v,aw,ax,d,ay,az,aA int32
var aB,aC,L,N,k,w,aD,x,aE,O,P,aF,Q,aG,l,y int32
var aH,z,aI,R,S,aJ,T,aK,aL,n,A,aM,B,aN,U,V int32
var aO,W,C,aP,D,o,p,X,Y,q,E,F,c,b,h,r int32
var Z,aQ,aa,ab,aR,aS,ac,aT,aU,aV,aW,aX,aY,s,ad,ae int32
var G,H,I,f,aZ,a0,a1,a2,a3,a4,a5,a6,a7 int32
var a8,a9 int64
af=m.G0
ag=m.G4
if af-ag<65536{goto o
}
ah=m.G0
m.G0=ah-32
ai=int32(*_u8(a,uint32(l1)+24))
if ai!=0{goto b
}
g= *_i32(a,uint32(l1)+32)
J=Fn17883(m,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if J==0{goto p
}
ak= *_i32(a,uint32(J)+108)
t=ak
q:K= *_i32(a,uint32(l0)+48)
if K!=0{goto r
}
s:if g==0{goto t
}
ap= *_i32(a,uint32(g))
u=ap
u:if u<=0{goto b
}
e=0
v:i=0
if g==i{j=i
goto e
}
if e<0{j=i
goto e
}
aq= *_i32(a,uint32(g))
if aq<=e{j=i
goto e
}
ar= *_i32(a,uint32(g)+4)
as= *_i32(a,uint32(ar+e<<2))
j=as
e:at= *_i32(a,uint32(j)+4)
au= *_i32(a,uint32(l0)+4)
if at==au{goto w
}
x:a6=int32(*_u8(a,uint32(l1)+24))
if a6!=0{goto b
}
if e!=u-1{e=e+1
goto v
}
b:a7=m.G0
m.G0=a7+32
return
o:base.Wasm_trap_unreachable()
for{}
a:return
p:t=0
goto q
r:al= *_i32(a,uint32(l1)+4)
am= *_i32(a,uint32(al)+8)
an=m.T0[K].(func(*base.Module,int32,int32)int32)(m,t,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{goto b
}
goto s
t:u= -1
goto u
w:av= *_i32(a,uint32(l0)+24)
v=m.T0[av].(func(*base.Module,int32)int32)(m,t)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if v==0{goto y
}
d=Fn17869(m,l0,v)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if d==0{goto z
}
aC= *_i32(a,uint32(l1)+4)
L= *_i32(a,uint32(aC))
if L==0{goto f
}
N= *_i32(a,uint32(d)+8)
if N==0{goto f
}
k=N
w=L
A:aD=int32(*_i8(a,uint32(k)))
x=Fn18778(m,aD)
a=m.M
aE=int32(*_i8(a,uint32(w)))
O=Fn18778(m,aE)
a=m.M
if x!=O{Q=O
goto B
}
P=1
aF=int32(*_u8(a,uint32(k)))
if aF!=0{k=k+P
w=w+P
goto A
}
Q=x
B:if x-Q==0{goto f
}
aG= *_i32(a,uint32(d)+8)
l=aG
y=9234060
C:aH=int32(*_i8(a,uint32(l)))
z=Fn18778(m,aH)
a=m.M
aI=int32(*_i8(a,uint32(y)))
R=Fn18778(m,aI)
a=m.M
if z!=R{T=R
goto D
}
S=1
aJ=int32(*_u8(a,uint32(l)))
if aJ!=0{l=l+S
y=y+S
goto C
}
T=z
D:if z-T!=0{goto g
}
aK= *_i32(a,uint32(l1)+4)
aL= *_i32(a,uint32(aK))
n=aL
A=9254522
E:aM=int32(*_i8(a,uint32(n)))
B=Fn18778(m,aM)
a=m.M
aN=int32(*_i8(a,uint32(A)))
U=Fn18778(m,aN)
a=m.M
if B!=U{W=U
goto F
}
V=1
aO=int32(*_u8(a,uint32(n)))
if aO!=0{n=n+V
A=A+V
goto E
}
W=B
F:if B-W!=0{goto g
}
f:C=Fn17884(m,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
D= *_i32(a,uint32(l1)+28)
if D==0{goto j
}
if C==0{goto j
}
o=0
p= *_i32(a,uint32(D))
if p<=o{goto G
}
X=o
Y=o
q=o
H:E=C+8+q*24
F=X
c=Y
I:b=D+F*24
h=F
J:r= *_i32(a,uint32(b+16))
if r==2{goto K
}
aQ= *_i32(a,uint32(C))
if aQ<=q{goto k
}
aa= *_i32(a,uint32(b+8))
ab= *_i32(a,uint32(E))
if ab<aa{G=h
H=c
goto l
}
if aa!=ab{goto k
}
aR= *_i32(a,uint32(b+12))
aS= *_i32(a,uint32(E)+4)
if aR==aS{goto L
}
ac=1
M:if ac==r{goto N
}
aT=int32(*_u8(a,uint32(b+20)))
if aT&1!=0{ae=c
goto m
}
f= -1
c: *_i32(a,uint32(d)+24)=f
if f<0{goto g
}
j:aZ= *_i32(a,uint32(l1)+4)
a0=Fn17872(m,aZ,d)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto O
}
a4= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=a4+1
goto b
y:ax=1
*_u8(a,uint32(l1)+24)=uint8(ax)
goto b
z:az= *_i32(a,uint32(l0)+28)
m.T0[az].(func(*base.Module,int32))(m,v)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=1
*_u8(a,uint32(l1)+24)=uint8(aB)
goto b
g:Fn17870(m,d)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto x
G:f=0
goto c
P:f=I
goto c
h:goto P
l:if G<p{X=G
Y=H
q=q+1
goto H
}
I=H
goto h
Q:G=h+1
H=ae
goto l
K:Z=h+1
if Z<p{b=b+24
h=Z
goto J
}
I=c
goto h
m:goto Q
k:aU= *_i32(a,uint32(b+12))
switch aU{case 0:goto R
default:case 2:goto S
}
n:aY=int32(*_u8(a,uint32(b+20)))
if aY&1!=0{s=c
goto i
}
f= -1
goto c
L:a8= *_i64(a,uint32(b+24))
a9= *_i64(a,uint32(E)+16)
ac=base.B2i32(a8!=a9)
goto M
N:ae=c+1
goto m
i:ad=h+1
if ad<p{F=ad
c=s
goto I
}
I=s
goto h
d:s=c+1
goto i
R:switch r{case 0:goto T
case 1:goto U
default:goto d
}
S:if r==1{goto d
}
aV=int32(*_u8(a,uint32(b+20)))
if aV&1!=0{s=c
goto i
}
f= -1
goto c
T:aX= *_i32(a,uint32(b+24))
if aX!=2{goto n
}
goto d
U:aW= *_i32(a,uint32(b+24))
if aW!=2{goto d
}
goto n
O:Fn17870(m,d)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=1
*_u8(a,uint32(l1)+24)=uint8(a3)
goto b
}
func Fn18039(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,v,w,x,d,k,y,z,A,l,B,n,C,D,e,E int32
var F,G,H,f,I,g,o,J,c,K,p,L,N,h,O,q int32
var P,r,s,Q,t,R,S,i,T,U,V,u,W,b int32
j=0
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
d=x-16
m.G0=d
if l2!=0{goto e
}
Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9133085,721,8430195)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
u=0
Fn17930(m,6,786690,u,u)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b=j
b:m.G0=d+16
return b
d:base.Wasm_trap_unreachable()
for{}
e:k=0
*_i32(a,uint32(l2))=k
y= *_i32(a,uint32(l0)+4)
if y==k{goto f
}
n= *_i32(a,uint32(l0))
if n==0{goto g
}
F= *_i32(a,uint32(n)+36)
if F==0{goto h
}
g=0
if l0==g{c=g
goto c
}
o= *_i32(a,uint32(l0))
if o==0{c=g
goto c
}
J= *_i32(a,uint32(o)+4)
c=J
c:if 0<c{goto i
}
j:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9133085,743,8430195)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h=0
Fn17930(m,6,188,h,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=h
goto b
f:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9133085,727,8430195)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
l=0
Fn17930(m,6,148,l,l)
a=m.M
B=m.ExcPending
if B==0{b=j
goto b
}
a:return 0
g:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9133085,732,8430195)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=0
Fn17930(m,6,131,e,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=e
goto b
h:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9133085,736,8430195)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=0
Fn17930(m,6,131,f,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b=f
goto b
k:q=0
P= *_i32(a,uint32(l0)+144)
if c!=1{goto l
}
r=q
m:s=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,P,l1,d+12,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if s==0{b=q
goto b
}
t= *_i32(a,uint32(d)+12)
if t<0{goto n
}
*_i32(a,uint32(l2))=t
b=s
goto b
i:K= *_i32(a,uint32(l0))
p= *_i32(a,uint32(K)+60)
if p!=0{goto k
}
goto j
l:r=c
goto m
n:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9133085,752,8430195)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
i=0
Fn17930(m,6,188,i,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=i
goto b
}
func Fn18040(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,u,v,w,d,x,y,z,k,A,l,B,C,e,D,E int32
var F,G,f,H,g,n,I,c,J,o,K,L,h,N,p,O int32
var q,r,P,s,Q,R,i,S,T,U,t,V,b int32
j=0
u=m.G0
v=m.G4
if u-v<65536{goto d
}
w=m.G0
d=w-16
m.G0=d
if l2!=0{goto e
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9133085,832,8430215)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
t=0
Fn17930(m,6,786690,t,t)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b=j
b:m.G0=d+16
return b
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l2))=0
x= *_i32(a,uint32(l0)+4)
if x!=0{goto f
}
l= *_i32(a,uint32(l0))
if l==0{goto g
}
E= *_i32(a,uint32(l)+36)
if E==0{goto h
}
g=0
if l0==g{c=g
goto c
}
n= *_i32(a,uint32(l0))
if n==0{c=g
goto c
}
I= *_i32(a,uint32(n)+4)
c=I
c:if 0<c{goto i
}
j:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9133085,855,8430215)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h=0
Fn17930(m,6,188,h,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b=h
goto b
f:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9133085,838,8430215)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=0
Fn17930(m,6,148,k,k)
a=m.M
A=m.ExcPending
if A==0{b=j
goto b
}
a:return 0
g:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9133085,843,8430215)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=0
Fn17930(m,6,131,e,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=e
goto b
h:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9133085,848,8430215)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=0
Fn17930(m,6,131,f,f)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=f
goto b
k:p=0
O= *_i32(a,uint32(l0)+144)
if c!=1{goto l
}
q=p
m:r=m.T0[o].(func(*base.Module,int32,int32,int32,int32)int32)(m,O,l1,d+12,q)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if r==0{b=p
goto b
}
s= *_i32(a,uint32(d)+12)
if s<0{goto n
}
*_i32(a,uint32(l2))=s
b=r
goto b
i:J= *_i32(a,uint32(l0))
o= *_i32(a,uint32(J)+60)
if o!=0{goto k
}
goto j
l:q=c
goto m
n:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9133085,864,8430215)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
i=0
Fn17930(m,6,188,i,i)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b=i
goto b
}
func Fn18240(m*base.Module,l0 int32)int32{a:=m.M
var b,F,c,t,u,G,H,I,J,K,r,v,L,s,N,O int32
var n,o,P,p,Q,R,S,w,T,U,e,V,x,y,d,W int32
var X,Y,z,l,Z,q,aa,ab,ac,ad,ae,af,ag,ah,A,B int32
var f,g,h,i,j,k,ai,aj,C,ak,al,am,an,D,E,ao int32
var ap int32
b=0
F=m.G0
c=F-32
m.G0=c
t=c+28
u=c+8
if t!=0{goto d
}
e:if u!=0{goto f
}
g:r=c+16
v=c+12
L= *_i32(a,uint32(c)+8)
if r==0{goto c
}
s= *_i32(a,uint32(L)+4)
if s==0{goto h
}
N= *_i32(a,uint32(s))
*_i32(a,uint32(r))=N
if v==0{goto c
}
O= *_i32(a,uint32(s)+4)
*_i32(a,uint32(v))=O
c:n=104
o=184
P= *_i32(a,uint32(c)+20)
p=Fn17110(m,c+28,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if p==0{f=b
g=n
h=o
i=b
j=b
k=b
goto b
}
R= *_i32(a,uint32(p)+4)
if R==258{f=b
g=n
h=o
i=b
j=b
k=b
goto b
}
S= *_i32(a,uint32(c)+16)
if S!=16{f=b
g=n
h=o
i=b
j=b
k=b
goto b
}
w= *_i32(a,uint32(c)+12)
T= *_i32(a,uint32(w)+8)
*_i32(a,uint32(c)+24)=T
U= *_i32(a,uint32(w))
e=Fn18234(m,0,c+24,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if e==0{goto i
}
x=109
y=156
d=Fn17309(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if d==0{f=e
g=x
h=y
i=d
j=b
k=b
goto b
}
X=Fn17003(m,p,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{f=e
g=x
h=y
i=d
j=b
k=b
goto b
}
z=524291
l=Fn17308(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if l==0{goto j
}
q=Fn17282(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if q==0{goto k
}
ab= *_i32(a,uint32(e)+8)
ac= *_i32(a,uint32(e)+16)
ad= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=ad|4
ae=Fn17298(m,l,ac,d,ab,q)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto l
}
ag=Fn18229(m,e,l,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto m
}
A=786691
B=177
n:f=e
g=A
h=B
i=d
j=l
k=q
b:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9132467,h,9365989)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
C=0
Fn17930(m,10,g,C,C)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17307(m,i)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17307(m,j)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn18226(m,f)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
D=k
E=b
o:Fn17285(m,D)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17055(m,p)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
m.G0=c+32
return E
d:G= *_i32(a,uint32(l0)+8)
H= *_i32(a,uint32(G)+8)
*_i32(a,uint32(t))=H
I= *_i32(a,uint32(l0)+8)
J= *_i32(a,uint32(I))
*_i32(a,uint32(c+20))=J
goto e
f:K= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(u))=K
goto g
h: *_i32(a,uint32(r))= -1
goto c
a:return 0
i:f=0
g=n
h=o
i=b
j=b
k=b
goto b
j:f=e
g=z
h=161
i=d
j=0
k=b
goto b
k:f=e
g=z
h=165
i=d
j=l
k=b
goto b
l:A=109
B=173
goto n
m:D=q
E=e
goto o
}
func Fn18897(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,n,d,o,p,k,q,c,e,f,r,s,t,g,u,v int32
var w,l,x,y,z,h,A,B,C,i,D,b int32
j=0
n=m.G0
d=n-16
m.G0=d
*_i32(a,uint32(d)+12)=l1
if l0==j{goto d
}
*_i32(a,uint32(l0)+16)=0
c=1
e= *_i32(a,uint32(l0)+4)
if e==c{goto e
}
if l1<0{goto c
}
if e!=2{goto c
}
*_i32(a,uint32(l0)+16)=4
g= *_i32(a,uint32(l0)+8)
if g==0{b=c
goto a
}
u= *_i32(a,uint32(l0)+12)
switch u-4{case 0:goto f
default:case 4:goto g
}
v=Fn18898(m,l0,d+12,4)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=v
a:m.G0=d+16
return b
d:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
Fn17929(m,9123201,476,9407381)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
k=0
Fn17930(m,15,786690,k,k)
a=m.M
q=m.ExcPending
if q==0{b=j
goto a
}
b:return 0
e: *_i32(a,uint32(l0)+16)=4
f= *_i32(a,uint32(l0)+8)
if f==0{b=c
goto a
}
r= *_i32(a,uint32(l0)+12)
switch r-4{case 0:goto h
default:case 4:goto i
}
s=Fn18898(m,l0,d+12,4)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=s
goto a
i: *_i32(a,uint32(l0)+16)=8
*_i64(a,uint32(f))=base.I64_extend_i32_s(l1)
b=c
goto a
h: *_i32(a,uint32(f))=l1
b=c
goto a
c:if e==3{goto j
}
Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
Fn17929(m,9123201,537,9407381)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
i=0
Fn17930(m,15,129,i,i)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
b=i
goto a
g: *_i32(a,uint32(l0)+16)=8
*_i64(a,uint32(g))=base.I64_extend_i32_u(l1)
b=c
goto a
f: *_i32(a,uint32(g))=l1
b=c
goto a
j: *_i32(a,uint32(l0)+16)=8
l= *_i32(a,uint32(l0)+8)
if l==0{b=c
goto a
}
x= *_i32(a,uint32(l0)+12)
if x==8{goto k
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
Fn17929(m,9123201,533,9407381)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
h=0
Fn17930(m,15,130,h,h)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
b=h
goto a
k: *_f64(a,uint32(l))=base.F64_convert_i32_s(l1)
b=c
goto a
}
func Fn18956(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ah,ai,aj,b,c,ak,al,D,i,k,am,an,ao,l,E,ap int32
var F,aq,ar,G,as,at,au,n,H,I,J,o,K,L,av,aw int32
var t,N,e,O,ax,P,Q,f,R,S,u,v,w,ay,T,az int32
var aA,x,aB,U,j,p,aC,aD,aE,g,aF,aG,y,aH,V,q int32
var W,h,X,aI,Y,Z,r,aa,ab,ac,s,z,A,aJ,ad,aK int32
var aL,ae,aM,af,aN,ag,B,aO,C,aP,aQ,aR,aS,aT,d int32
_,_,_=aw,az,aK
ah=m.G0
ai=m.G4
if ah-ai<65536{goto l
}
aj=m.G0
b=aj-512
m.G0=b
c=Fn17591(m,l4,l3)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if c!=0{goto m
}
if l0!=0{goto n
}
aS=Fn18969(m,l1+12,l2,l3)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
d=aS
b:m.G0=b+512
return d
l:base.Wasm_trap_unreachable()
for{}
a:return 0
m:if l5==0{goto o
}
al= *_i32(a,uint32(l5))
D=al
p:if D<=0{goto e
}
i=0
q:k=0
if l5==k{l=k
goto c
}
if i<0{l=k
goto c
}
am= *_i32(a,uint32(l5))
if am<=i{l=k
goto c
}
an= *_i32(a,uint32(l5)+4)
ao= *_i32(a,uint32(an+i<<2))
l=ao
c:if l!=l3{goto r
}
Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9130436,100,8802022)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
G=0
Fn17930(m,14,126,G,G)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d= -1
goto b
e:at=Fn19448(m,l5,l3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto s
}
if l2!=0{goto t
}
x=0
u:if c==0{goto v
}
aB= *_i32(a,uint32(c))
U=aB
w:if U<=0{goto f
}
j=0
x:p=0
if c==p{g=p
goto d
}
if j<0{g=p
goto d
}
aC= *_i32(a,uint32(c))
if aC<=j{g=p
goto d
}
aD= *_i32(a,uint32(c)+4)
aE= *_i32(a,uint32(aD+j<<2))
g=aE
d:aF= *_i32(a,uint32(g)+4)
aG=Fn37997(m,aF)
a=m.M
if 512<=uint32(aG+x){goto y
}
V=0
*_u8(a,uint32(x+b))=uint8(V)
q= *_i32(a,uint32(g)+4)
W=512
h=V
z:X=b+h
aI=int32(*_u8(a,uint32(X)))
if aI==0{goto A
}
Y=h+1
if W!=Y{h=Y
goto z
}
ad=q
B:aK=Fn37997(m,ad)
a=m.M
aL= *_i32(a,uint32(g)+8)
ae=Fn18956(m,l0,l1,b,aL,l4,l5)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if 0<=ae{goto C
}
if l5==0{goto g
}
B= *_i32(a,uint32(l5))
if B==0{goto g
}
*_i32(a,uint32(l5))=B-1
aO= *_i32(a,uint32(l5)+8)
*_i32(a,uint32(l5)+8)=base.B2i32(aO!=0)|base.B2i32(B<3)
g:d=ae
goto b
o:D= -1
goto p
r:E=i+1
if l5==0{goto D
}
ap= *_i32(a,uint32(l5))
F=ap
E:if E<F{i=E
goto q
}
goto e
D:F= -1
goto E
s:d= -1
goto b
t:n=0
F:H=b+n
I=l2+n
J=int32(*_u8(a,uint32(I)))
if J==0{goto G
}
*_u8(a,uint32(H))=uint8(J)
o=n+1
if 511!=o{n=o
goto F
}
K=b+o
L=l2+o
H:av=0
*_u8(a,uint32(K))=uint8(av)
aw=Fn37997(m,L)
a=m.M
t=9510092
N=512
e=0
I:O=b+e
ax=int32(*_u8(a,uint32(O)))
if ax==0{goto J
}
P=e+1
if N!=P{e=P
goto I
}
T=t
K:az=Fn37997(m,T)
a=m.M
aA=Fn37997(m,b)
a=m.M
x=aA
goto u
G:K=H
L=I
goto H
J:if e==511{goto L
}
Q=b+e
f=0
M:R=f+Q
S=int32(*_u8(a,uint32(f)+uint32(_consts[142])))
if S==0{goto N
}
*_u8(a,uint32(R))=uint8(S)
u=f+1
if e^-1+N!=u{f=u
goto M
}
v=f+9510093
w=u+Q
h:ay=0
*_u8(a,uint32(w))=uint8(ay)
T=v
goto K
L:v=t
w=O
goto h
N:v=t+f
w=R
goto h
f:if l5==0{goto i
}
C= *_i32(a,uint32(l5))
if C==0{goto i
}
*_i32(a,uint32(l5))=C-1
aP= *_i32(a,uint32(l5)+8)
*_i32(a,uint32(l5)+8)=base.B2i32(aP!=0)|base.B2i32(C<3)
i:d=1
goto b
v:U= -1
goto w
y:if l5==0{goto j
}
y= *_i32(a,uint32(l5))
if y==0{goto j
}
*_i32(a,uint32(l5))=y-1
aH= *_i32(a,uint32(l5)+8)
*_i32(a,uint32(l5)+8)=base.B2i32(aH!=0)|base.B2i32(y<3)
j:d= -1
goto b
A:if h==511{goto O
}
Z=b+h
r=0
P:aa=r+Z
ab=q+r
ac=int32(*_u8(a,uint32(ab)))
if ac==0{goto Q
}
*_u8(a,uint32(aa))=uint8(ac)
s=r+1
if h^-1+W!=s{r=s
goto P
}
z=q+s
A=s+Z
k:aJ=0
*_u8(a,uint32(A))=uint8(aJ)
ad=z
goto B
O:z=q
A=X
goto k
Q:z=ab
A=aa
goto k
C:af=j+1
if c==0{goto R
}
aN= *_i32(a,uint32(c))
ag=aN
S:if ag<=af{goto f
}
j=af
goto x
R:ag= -1
goto S
n:aQ=Fn18969(m,l0+36,l2,l3)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=aQ
goto b
}
func Fn19079(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,o,d,p,q,r,c,s,t,u,v,w,i,x,y,z int32
var A,B,C,j,h,D,k,E,l,F,G,n,H,I,J,K int32
var L,N,O,P,Q,f,g,R,e int32
b=0
o=m.G0
d=o-16
m.G0=d
*_i32(a,uint32(d)+12)=b
*_i32(a,uint32(d)+8)=b
if l0==b{e=b
goto b
}
if l2==0{e=b
goto b
}
p=Fn19032(m,28164116,11750)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{e=b
goto b
}
r= *(*int32)(unsafe.Add(a,_consts[143]))
if r==0{e=b
goto b
}
c=Fn18826(m,12,9130578,158)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{e=b
goto b
}
*_i32(a,uint32(c)+8)=l2
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c))=l0
t= *(*int32)(unsafe.Add(a,_consts[144]))
u= *_i32(a,uint32(t))
if base.B2i32(u==1)==0{goto d
}
z=Fn19075(m,l0,d+12,d+8,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto e
}
j= *(*int32)(unsafe.Add(a,_consts[145]))
if j==0{goto f
}
k=j
g:E= *(*int32)(unsafe.Add(a,_consts[146]))
if E!=0{goto h
}
l=Fn19080(m,11753)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[146]))=l
if l==0{f=b
g=c
goto c
}
G= *(*int32)(unsafe.Add(a,_consts[145]))
n=G
i:H=Fn19448(m,n,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto j
}
J= *(*int32)(unsafe.Add(a,_consts[146]))
K=Fn19448(m,J,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto k
}
N= *(*int32)(unsafe.Add(a,_consts[145]))
Fn19455(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[146]))
Fn19455(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f=1
g=0
c:Fn18829(m,g,9130578,204)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=f
b:m.G0=d+16
return e
a:return 0
d:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9130578,165,9019788)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=0
Fn17930(m,8,786704,i,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn18829(m,c,9130578,166)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=b
goto b
e:B= *_i32(a,uint32(d)+12)
C= *_i32(a,uint32(d)+8)
f=base.B2i32(B==l1)&base.B2i32(C==l2)
g=c
goto c
f:h=Fn19080(m,11752)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[145]))=h
if h==0{f=b
g=c
goto c
}
k=h
goto g
h:n=k
goto i
j:f=b
g=c
goto c
k:f=b
g=0
goto c
}
func Fn20596(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,D,b,n,o,p,q,E,d,r,h,s,e,t,f,g int32
var u,v,w,i,x,y,j,k,z,A,B,C,F,G int32
var c,H,I,J,K,L int64
l=0
D=m.G0
b=D+ -64
m.G0=b
*_i64(a,uint32(l1)+80)= -1
c=0
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
n=l1+96
o= *_i32(a,uint32(l1)+228)
p= *_i32(a,uint32(l1)+224)
q=128-p
if q!=0{goto c
}
d:E= *_i32(a,uint32(l1)+224)
Fn20595(m,l1,n,E)
a=m.M
if o&7!=0{goto e
}
d=l0
f:r=o+7
h=int32(uint32(r)>>3)
if h==0{goto a
}
s=h&3
if 32<=uint32(r){goto g
}
x=l
h:y=x<<3
j=d+y
k=l1+y
z=s
i:L= *_i64(a,uint32(k))
*_i64(a,uint32(j))=L
A=8
B=z-1
if B!=0{j=j+A
k=k+A
z=B
goto i
}
a:if l0!=d{goto j
}
k:Fn18832(m,l1,232)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
m.G0=b- -64
return 1
c:base.MemoryFill(m,n+p,int32(0),q)
goto d
e:d=b
goto f
g:e=0
t=l
l:f=e+d
g=l1+e
H= *_i64(a,uint32(g))
*_i64(a,uint32(f))=H
u=8
I= *_i64(a,uint32(g+u))
*_i64(a,uint32(f+u))=I
v=16
J= *_i64(a,uint32(g+v))
*_i64(a,uint32(f+v))=J
w=24
K= *_i64(a,uint32(g+w))
*_i64(a,uint32(f+w))=K
i=t+4
if h&536870908!=i{e=e+32
t=i
goto l
}
if s==0{goto a
}
x=i
goto h
j:C= *_i32(a,uint32(l1)+228)
if C!=0{goto m
}
n:Fn18832(m,d,64)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto k
m:base.MemoryCopy(m,l0,d,C)
goto n
b:return 0
}
func Fn20893(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var j,t,u,e,c,k,d,v,w,x,y,z,b,f,g,A int32
var l,h,n,B,C,D,E,F,G,H,I,J,K,L,N,o int32
var O,p,q,r,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,i,ad,ae,s int32
j=0
t=m.G0
u=m.G4
if t-u<65536{goto c
}
e=m.G0
c=e+ -64
m.G0=c
k= *_i32(a,uint32(l0))
d= *_i32(a,uint32(k)+148)
if l3==0{goto d
}
p=1
q=l2<<(uint(p)%32)
r=l3-p
P=Fn20893(m,l0,l1,q,r,l4,l5,e+-32,32)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{i=j
goto b
}
R=Fn20893(m,l0,l1,q|1,r,l4,l5,c,32)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{i=j
goto b
}
T= *_i32(a,uint32(d)+8)
m.T0[T].(func(*base.Module,int32,int32))(m,l5,2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(d)+24)
m.T0[V].(func(*base.Module,int32,int32))(m,l5,l3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(d)+32)
m.T0[X].(func(*base.Module,int32,int32))(m,l5,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(k)+152)
aa= *_i32(a,uint32(Z)+24)
ab=m.T0[aa].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l4,l5,e+-32,c,l6,l7)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
i=ab
b:Fn18832(m,e+-32,32)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn18832(m,c,32)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
s=i
e:m.G0=c- -64
return s
c:base.Wasm_trap_unreachable()
for{}
d:v= *_i32(a,uint32(d)+8)
m.T0[v].(func(*base.Module,int32,int32))(m,l5,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(d)+12)
m.T0[x].(func(*base.Module,int32,int32))(m,l5,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=m.G0
b=z-2176
m.G0=b
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+148)
A= *_i32(a,uint32(f)+144)
l= *_i32(a,uint32(A)+12)
h=(l<<1+3)*l
n= *_i32(a,uint32(f)+152)
B= *_i32(a,uint32(n)+32)
C=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l4,l5,b+32,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto f
}
o=0
g:Fn18832(m,b+32,h)
a=m.M
O=m.ExcPending
if O==0{m.G0=b+2176
s=base.B2i32(o!=0)
goto e
}
a:return 0
f:E= *_i32(a,uint32(g)+40)
m.T0[E].(func(*base.Module,int32,int32))(m,b,l5)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(g)+8)
m.T0[G].(func(*base.Module,int32,int32))(m,b,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(g)+16)
m.T0[I].(func(*base.Module,int32,int32))(m,b,l5)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(n)+28)
L=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l4,b,b+32,h,l6,l7)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
o=L
goto g
}
func Fn21643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var b,n,e,g,o,d,p,h,q,r,s,t,u,i,k,f int32
var v,w,x,y,z,A,B,C,D,E,F,G,H,I,l,J int32
var K,c,L,N,O,j int32
b=0
n=m.G0
e=n-80
m.G0=e
if 1073741824<uint32(l2){j=b
goto c
}
if 1073741824<uint32(l4){j=b
goto c
}
if uint32(l7-1073741825)<3221225472{j=b
goto c
}
g=Fn18082(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g<=0{j=b
goto c
}
d=Fn17984(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=Fn17984(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d==0{goto e
}
if h==0{goto f
}
r=Fn17990(m,h,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto g
}
*_i32(a,uint32(e)+76)=16777216
t=Fn17999(m,d,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto h
}
i=2
k=l6
f=l7
i:if l5==0{goto j
}
z=Fn17992(m,d,l1,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto k
}
B=Fn17992(m,d,e+76,4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto d
}
c=b
b:Fn17985(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17985(m,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn18832(m,e,64)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
j=c
c:m.G0=e+80
return j
a:return 0
e:c=b
goto b
f:c=b
goto b
g:c=b
goto b
h:c=b
goto b
l:c=b
goto b
d:D=Fn17992(m,d,l3,l4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto m
}
if uint32(g)<=uint32(f){goto n
}
H=Fn17994(m,d,e,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{c=b
goto b
}
if f!=0{goto o
}
p:c=1
goto b
j:v=Fn17992(m,d,e+76,4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto q
}
x=Fn17992(m,d,l1,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto d
}
c=b
goto b
q:c=b
goto b
k:c=b
goto b
m:c=b
goto b
r:l=8
*_i32(a,uint32(e)+76)=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(l)%32))^base.I32_rotr(i,l)
J=Fn17999(m,d,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{i=i+1
k=k+g
f=f-g
goto i
}
goto l
n:F=Fn17994(m,d,k,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{c=b
goto b
}
if f!=g{goto r
}
c=1
goto b
o:base.MemoryCopy(m,k,e,f)
goto p
}
func Fn21844(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,l,c,n,o,p,d,q,r,b,s,t,u,e,v int32
var f,g,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,V,W,X,h,Y,Z int32
var i int32
if l0==0{goto d
}
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+4)
c=Fn18342(m,j,k,0,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto g
}
r=int32(*_u8(a,uint32(l0)+12))
if r&3==0{h=c
goto h
}
b=Fn18344(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{goto i
}
f= *_i32(a,uint32(l0)+16)
if f==0{goto e
}
g= *_i32(a,uint32(l0)+20)
if g==0{goto e
}
w= *_i32(a,uint32(l0)+8)
if w&-2==2{goto c
}
x=Fn21695(m,c,b,f,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto f
}
c:Fn18343(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d:h=0
h:i=h
j:return i
b:Y=int32(*_u8(a,uint32(c)+8))
Z=Y|1
*_u8(a,uint32(c)+8)=uint8(Z)
i=c
goto j
a:return 0
g:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9121762,707,8764982)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
Fn17930(m,57,524304,d,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto d
i:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9121762,716,8764982)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=0
Fn17930(m,57,524304,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
f:D= *_i32(a,uint32(l0)+8)
switch D{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
default:goto b
}
e:z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(c)+72)
B=Fn19278(m,z,b,A,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<=0{goto c
}
goto f
m:T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(l0)+4)
V=Fn18310(m,T,c+9,b,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto b
}
goto c
n:P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(l0)+4)
R=Fn18341(m,P,c+9,b,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto c
}
goto b
l:J=int32(*_u8(a,uint32(b)))
K=J&252
*_u8(a,uint32(b))=uint8(K)
L=int32(*_u8(a,uint32(b)+55))
N=L|128
*_u8(a,uint32(b)+55)=uint8(N)
Fn18338(m,c+9,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
k:E=int32(*_u8(a,uint32(b)))
F=E&248
*_u8(a,uint32(b))=uint8(F)
G=int32(*_u8(a,uint32(b)+31))
H=G&63|64
*_u8(a,uint32(b)+31)=uint8(H)
Fn18311(m,c+9,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
goto b
}
func Fn21886(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,A,b,u,v,f,e,c,g,h,l,n,o,B,C,D int32
var E,w,F,x,G,t,H,I,J,p,q,r,i,j,k,y int32
var z,K,L,s int32
d=0
A=m.G0
b=A-32
m.G0=b
if l0==d{s=d
goto d
}
if l1&1==0{s=d
goto d
}
u=0
*_i32(a,uint32(b)+24)=u
*_i64(a,uint32(b)+16)=0
if l2==u{goto f
}
v= *_i32(a,uint32(l2))
if v==0{goto f
}
f=0
e=l2
c=v
g=d
h=d
l=d
n=d
o=d
g:B=int32(*_u8(a,uint32(c)))
switch B-99{case 0:goto h
default:p=f
q=g
r=h
i=l
j=n
k=o
case 13:goto i
}
a:y=e+20
z= *_i32(a,uint32(y))
if z!=0{f=p
e=y
c=z
g=q
h=r
l=i
n=j
o=k
goto g
}
*_i32(a,uint32(b)+20)=i
*_i32(a,uint32(b)+16)=j
*_i32(a,uint32(b)+24)=k
f:K=Fn21871(m,l0,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
s=K
d:m.G0=b+32
return s
c:p=f
q=g
r=h
i=l
j=n
k=o
goto a
e:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
Fn17929(m,9109628,t,8672150)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
*_i32(a,uint32(b))=c
Fn17930(m,57,252,9040380,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
s=0
goto d
i:D=int32(*_u8(a,uint32(c)+1))
if D!=114{goto c
}
E=int32(*_u8(a,uint32(c)+2))
switch E-105{case 0:goto j
default:p=f
q=g
r=h
i=l
j=n
k=o
goto a
case 6:goto k
}
h:C=Fn37990(m,8667469,c+1)
a=m.M
if C!=0{goto c
}
if f==0{p=e
q=g
r=h
i=e
j=n
k=o
goto a
}
t=111
goto e
k:G=Fn37990(m,8594316,c+3)
a=m.M
if G!=0{goto c
}
if g==0{p=f
q=e
r=h
i=l
j=n
k=e
goto a
}
t=141
goto e
j:w=int32(*_u8(a,uint32(c)+3))
if w!=118{goto l
}
F=int32(*_u8(a,uint32(c)+4))
x=F
m:if x!=0{goto c
}
if h==0{p=f
q=g
r=e
i=l
j=e
k=o
goto a
}
t=130
goto e
l:x=118-w
goto m
b:return 0
}
func Fn21976(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,R,o,d,p,S,q,r,e,s,T,U,V,W,X,t int32
var Y,u,f,v,Z,w,x,g,aa,ab,y,h,z,ac,A,B int32
var i,ad,ae,C,j,D,af,E,F,k,G,ag,ah,H,ai,aj int32
var I,ak,J,l,K,al,L,N,n,O,am,an,P,ao,ap,Q int32
var aq,ar,as,at,au,b int32
c=1
if l1==0{b=c
goto b
}
R= *_i32(a,uint32(l1))
if R==0{b=c
goto b
}
if l1==0{goto e
}
o= *_i32(a,uint32(l1))
if o==0{goto e
}
d=l1
p=o
m:S=Fn37990(m,8541551,p)
a=m.M
if S==0{goto n
}
q=d+20
r= *_i32(a,uint32(q))
if r!=0{d=q
p=r
goto m
}
e:e=0
o:if e==0{goto f
}
s=l0+12
T=Fn18900(m,e,s)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto p
}
V= *_i32(a,uint32(s))
if 511<uint32(V){goto f
}
Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9121947,576,8569291)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
t=0
Fn17930(m,57,171,t,t)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return 0
b:return b
f:if l1==0{goto g
}
u= *_i32(a,uint32(l1))
if u==0{goto g
}
f=l1
v=u
q:Z=Fn37990(m,8590257,v)
a=m.M
if Z==0{goto r
}
w=f+20
x= *_i32(a,uint32(w))
if x!=0{f=w
v=x
goto q
}
g:g=0
s:if g==0{goto h
}
aa=Fn18900(m,g,l0+20)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto h
}
return 0
n:e=d
goto o
a:return 0
p:return 0
h:if l1==0{goto i
}
y= *_i32(a,uint32(l1))
if y==0{goto i
}
h=l1
z=y
t:ac=Fn37990(m,8996497,z)
a=m.M
if ac==0{goto u
}
A=h+20
B= *_i32(a,uint32(A))
if B!=0{h=A
z=B
goto t
}
i:i=0
v:if i==0{goto j
}
ad=Fn18909(m,i,l0+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto j
}
return 0
r:g=f
goto s
j:if l1==0{goto k
}
C= *_i32(a,uint32(l1))
if C==0{goto k
}
j=l1
D=C
w:af=Fn37990(m,9154901,D)
a=m.M
if af==0{goto x
}
E=j+20
F= *_i32(a,uint32(E))
if F!=0{j=E
D=F
goto w
}
k:k=0
y:if k==0{goto c
}
G=l0+56
ag=Fn18900(m,k,G)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto z
}
H= *_i32(a,uint32(G))
if H==0{goto c
}
if H&-7==1{goto c
}
Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9121947,591,8569291)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
I=0
Fn17930(m,57,115,I,I)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
return 0
u:i=h
goto v
c:if l1==0{goto l
}
J= *_i32(a,uint32(l1))
if J==0{goto l
}
l=l1
K=J
A:al=Fn37990(m,9140497,K)
a=m.M
if al==0{goto B
}
L=l+20
N= *_i32(a,uint32(L))
if N!=0{l=L
K=N
goto A
}
l:n=0
C:if n==0{goto d
}
O=l0+60
am=Fn18900(m,n,O)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto D
}
P= *_i32(a,uint32(O))
if P==0{goto d
}
if P&-7==1{goto d
}
Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9121947,600,8569291)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Q=0
Fn17930(m,57,115,Q,Q)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
return 0
x:k=j
goto y
z:return 0
d:ar= *_i32(a,uint32(l0)+8)
if ar!=4096{b=c
goto b
}
as= *_i32(a,uint32(l0))
at=Fn19350(m,l0+24,l0+44,l1,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b=base.B2i32(at!=0)
goto b
B:n=l
goto C
D:return 0
}
func Fn22232(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,x,y,z,f,A,k,B,l,n,C,o,p,i,q,g int32
var c,D,E,F,G,b,j,r,H,s,t,I,J,K,L,N int32
var O,P,Q,R,d,u,S,T,U,V,W,X,Y,v,Z,w int32
var h int32
e=0
x=m.G0
y=m.G4
if x-y<65536{goto d
}
z=m.G0
f=z-16
m.G0=f
A= *_i32(a,uint32(l0)+8)
k=Fn18216(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l= *_i32(a,uint32(l0)+336)
if l!=0{goto e
}
i=e
f:if l1!=0{goto g
}
w=k
h: *_i32(a,uint32(l2))=w
h=1
b:m.G0=f+16
return h
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:n=Fn18082(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
o=0
if o<n{goto i
}
p=o
j:i=p
goto f
i:p=n
goto j
g:if uint32(l3)<uint32(k){h=e
goto b
}
if l5!=i{goto k
}
q=0
l:if q!=0{h=e
goto b
}
g=f+12
c= *_i32(a,uint32(l0)+8)
D= *_i32(a,uint32(l0)+20)
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(l0)+4)
G=m.G0
b=G-16
m.G0=b
*_i32(a,uint32(b)+4)=l1
if l1==0{goto m
}
I= *_i32(a,uint32(c)+100)
if I!=0{goto n
}
o:L= *_i32(a,uint32(c)+92)
N= *_i32(a,uint32(L)+4)
O=m.T0[N].(func(*base.Module,int32,int32,int32)int32)(m,l4,l5,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=O
p:if d==0{goto q
}
S=Fn17707(m,d,b+4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(g))=S
U= *_i32(a,uint32(d))
Fn17305(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(d)+4)
Fn17305(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn18829(m,d,9125948,47)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c:v=1
r:m.G0=b+16
if v<=0{h=e
goto b
}
Z= *_i32(a,uint32(f)+12)
w=Z
goto h
k:q=i
goto l
m:j= *_i32(a,uint32(c)+12)
if j==0{goto s
}
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+12)=j
r=Fn17707(m,b+8,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
s=0
if s<r{goto t
}
t=s
u: *_i32(a,uint32(g))=t
goto c
s: *_i32(a,uint32(g))= -1
goto c
t:t=r
goto u
v:Q=Fn18218(m,l4,l5,c,D,l0+284,E,F)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=Q
goto p
n:J= *(*int32)(unsafe.Add(a,_consts[147]))
K= *_i32(a,uint32(c)+92)
if J==K{goto v
}
goto o
q:u=0
*_i32(a,uint32(g))=u
v=u
goto r
}
func Fn23210(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,c,j,k,w,x,l,y,n,z,A,B,o,f,p,C int32
var q,D,b,r,E,d,F,G,H,I,s,J,g,t,K,e int32
var L,N,O,P,h,u,Q,i int32
v=m.G0
c=v-16
m.G0=c
if 2<=uint32(l1){goto d
}
f=0
e:p= *_i32(a,uint32(l0))
C= *_i32(a,uint32(p)+220)
q=m.T0[C].(func(*base.Module,int32,int32,int32,int32)int32)(m,p,f,c+12,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if q!=0{i=q
goto b
}
b= *_i32(a,uint32(c)+12)
r=(l1+(f^ -1))*5
if r<0{goto f
}
I= *_i32(a,uint32(b)+4)
s=I+r
J=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(l2))=uint8(J)
if l3!=0{goto g
}
h:K=int32(*_u8(a,uint32(b)+28))
if K&32!=0{goto i
}
Fn22906(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
j:P=int32(*_u8(a,uint32(l2)))
if 250<uint32((P-6)&255){i=0
goto b
}
h=74371
c: *_i32(a,uint32(c)+8)=9116851
*_i32(a,uint32(c)+4)=h
*_i32(a,uint32(c))=8713303
u=11
Fn22847(m,u,9158234,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
i=u
b:m.G0=c+16
return i
d:j=2
k=l1-j
w= *_i32(a,uint32(l0)+40)
x=base.I32_div_u_s(w,int32(5))
l=1
y=base.I32_rem_u_s(k,x+l)
n=k-y
z= *(*int32)(unsafe.Add(a,_consts[148]))
A= *_i32(a,uint32(l0)+36)
B=base.I32_div_u_s(z,A)
if n+l==B{goto k
}
o=j
l:f=o+n
goto e
k:o=3
goto l
a:return 0
f:E=int32(*_u8(a,uint32(b)+28))
if E&32!=0{goto m
}
Fn22906(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
h=74363
goto c
m:d= *_i32(a,uint32(b)+20)
F= *_i32(a,uint32(d)+144)
*_i32(a,uint32(d)+144)=b
*_i32(a,uint32(b)+16)=F
G= *_i32(a,uint32(d)+128)
*_i32(a,uint32(d)+128)=G-1
h=74363
goto c
g:g= *_i32(a,uint32(s)+1)
t=8
*_i32(a,uint32(l3))=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(t)%32))^base.I32_rotr(g,t)
goto h
i:e= *_i32(a,uint32(b)+20)
L= *_i32(a,uint32(e)+144)
*_i32(a,uint32(e)+144)=b
*_i32(a,uint32(b)+16)=L
N= *_i32(a,uint32(e)+128)
*_i32(a,uint32(e)+128)=N-1
goto j
}
func Fn23238(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,f,h,i,j,k,l,c,d,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E int32
var e,F,G,H,I,J int64
_,_=y,A
g=m.G0
b=g-80
m.G0=b
e=0
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+72)=e
*_i64(a,uint32(b)+64)=e
*_i32(a,uint32(b)+60)=l0
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+40)=e
f= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+28)=f
h=int32(*_u8(a,uint32(f)+84))
*_u8(a,uint32(b)+76)=uint8(h)
*_i32(a,uint32(b)+52)=b+8
i=1
*_u16(a,uint32(b)+24)=uint16(i)
*_i32(a,uint32(b)+56)=l1
j= *_i32(a,uint32(l1)+20)
m.T0[j].(func(*base.Module,int32))(m,b+52)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *_i32(a,uint32(l0)+24)
if l<=0{goto a
}
c= *_i32(a,uint32(l0)+32)
d= *_i32(a,uint32(l0)+20)
if d==0{goto c
}
n= *_i32(a,uint32(d)+356)
if uint32(n)<=uint32(c){goto d
}
o= *_i32(a,uint32(d)+348)
if uint32(o)<=uint32(c){goto e
}
q= *_i32(a,uint32(d)+352)
if uint32(c)<uint32(q){goto d
}
r= *_i32(a,uint32(d)+336)
*_i32(a,uint32(c))=r
*_i32(a,uint32(d)+336)=c
a:F= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l0)+32)=F
G= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+24)=G
H= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+16)=H
I= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+8)=I
J= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0))=J
E= *_i32(a,uint32(b)+72)
m.G0=b+80
return E
b:return 0
c:if c==0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[149]))
if u!=0{goto f
}
g:C= *(*int32)(unsafe.Add(a,_consts[150]))
m.T0[C].(func(*base.Module,int32))(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto a
d:s= *_i32(a,uint32(d)+528)
if s==0{goto c
}
Fn22852(m,d,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
e:p= *_i32(a,uint32(d)+344)
*_i32(a,uint32(c))=p
*_i32(a,uint32(d)+344)=c
goto a
f:v= *(*int32)(unsafe.Add(a,_consts[151]))
w=m.T0[v].(func(*base.Module,int32)int32)(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y=28166848
z= *(*int32)(unsafe.Add(a,_consts[152]))
*(*int32)(unsafe.Add(a,_consts[152]))=z-w
A=28166884
B= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=B-1
goto g
}
func Fn23314(m*base.Module,l0 int32)int32{a:=m.M
var l,ab,b,g,n,x,y,z,A,o,B,e,C,c,p,h int32
var q,r,D,E,F,G,H,I,J,K,L,N,O,P,i,s int32
var t,Q,f,R,d,u,j,v,w,S,T,U,V,ac,k,W int32
var X,Y,Z,aa int64
l=0
ab=m.G0
b=ab-176
m.G0=b
base.MemoryFill(m,b,l,int32(160))
if l0!=0{goto b
}
P=l
c:i=P
s=1
d:t= *_i32(a,uint32(b+s<<2))
if t==0{k=i
goto a
}
if i==0{goto e
}
Q=t
f=i
R=b+160
f:Z= *_i64(a,uint32(f))
u=Q
v=R
d=u
j=v
g:aa= *_i64(a,uint32(d))
if Z<=aa{goto h
}
*_i32(a,uint32(j)+8)=d
T= *_i32(a,uint32(d)+8)
if T!=0{u=T
v=d
d=u
j=v
goto g
}
U=f
V=d
i: *_i32(a,uint32(V)+8)=U
ac= *_i32(a,uint32(b)+168)
k=ac
a:W=s+1
if W!=40{i=k
s=W
goto d
}
m.G0=b+176
return k
b:g=l0
n=l
j:x= *_i32(a,uint32(g)+8)
y=0
*_i32(a,uint32(g)+8)=y
if n==y{goto k
}
z=g
A=n
o=0
l:B=z
e=A
C=b+160
m:X= *_i64(a,uint32(e))
p=B
q=C
c=p
h=q
n:Y= *_i64(a,uint32(c))
if X<=Y{goto o
}
*_i32(a,uint32(h)+8)=c
E= *_i32(a,uint32(c)+8)
if E!=0{p=E
q=c
c=p
h=q
goto n
}
F=e
G=c
p: *_i32(a,uint32(G)+8)=F
H= *_i32(a,uint32(b)+168)
*_i32(a,uint32(b+o<<2))=0
I=o+1
J=b+I<<2
K= *_i32(a,uint32(J))
if K!=0{z=H
A=K
o=I
goto l
}
L=H
N=J
q: *_i32(a,uint32(N))=L
O= *_i32(a,uint32(b))
if x!=0{g=x
n=O
goto j
}
P=O
goto c
k:L=g
N=b
goto q
o:if X<Y{goto r
}
r=h
s:D= *_i32(a,uint32(e)+8)
if D!=0{B=c
e=D
C=r
goto m
}
F=c
G=r
goto p
r: *_i32(a,uint32(h)+8)=e
r=e
goto s
e:k=t
goto a
h:if Z<aa{goto t
}
w=j
u:S= *_i32(a,uint32(f)+8)
if S!=0{Q=d
f=S
R=w
goto f
}
U=d
V=w
goto i
t: *_i32(a,uint32(j)+8)=f
w=f
goto u
}
func Fn24110(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32){a:=m.M
var d,k,x,U,e,y,V int64
var aC,l,W,X,z,aD,Y,aE,aF,aG,A,aH,aI,Z,aa,b int32
var ab,aJ,aK,aL,n,o,B,r,aM,C,D,aN,aO,ac,ad,h int32
var E,s,ae,aP,af,ag,aQ,aR,aS,ah,t,ai,aj,F,G,ak int32
var aT,H,al,I,f,aU,aV,aW,aX,aY,aZ,a0,a1,am,J,a2 int32
var an,a3,c,ao,i,a4,a5,a6,p,q,K,u,a7,L,N,a8 int32
var a9,ap,aq,j,O,v,ar,ba,as,at,bb,bc,bd,au,w,av int32
var aw,P,Q,ax,be,R,ay,S,g,bf,bg,bh,bi,bj,bk,bl int32
var bm,az,T,bn,aA,bo,bp,bq,aB,br int32
d=l1
aC= *_i32(a,uint32(l0)+44)
if aC==0{goto e
}
f:return
a: *_i32(a,uint32(l0)+44)=7
return
e:l= *_i32(a,uint32(l2)+12)
W= *_i32(a,uint32(l3)+4)
X=l+W+26
z= *_i32(a,uint32(l3)+8)
if uint32(X)<=uint32(z){goto g
}
if z!=0{goto h
}
Y=64
i:k=base.I64_extend_i32_s(Y)
j:if uint64(k)<uint64(base.I64_extend_i32_u(X)){k=k<<1
goto j
}
aE= *_i32(a,uint32(l3))
aF=Fn22857(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if aF!=0{goto a
}
A=Fn22861(m,aE,k)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if A==0{goto a
}
*_i32(a,uint32(l3))=A
*_u32(a,uint32(l3)+8)=uint32(k)
aI= *_i32(a,uint32(l3)+4)
Z=A
aa=aI
k:b=Z+aa
if uint64(d)<=127{goto l
}
if uint64(d)<=16383{goto m
}
if uint64(d)<=72057594037927935{goto n
}
*_u8(a,uint32(b)+8)=uint8(d)
I=base.I32_wrap_i64(d)
f=128
aU=int32(uint32(I)>>8)|f
*_u8(a,uint32(b)+7)=uint8(aU)
aV=int32(uint32(I)>>15)|f
*_u8(a,uint32(b)+6)=uint8(aV)
aW=int32(uint32(I)>>22)|f
*_u8(a,uint32(b)+5)=uint8(aW)
aX=base.I32_wrap_i64(int64(uint64(d)>>29))|f
*_u8(a,uint32(b)+4)=uint8(aX)
aY=base.I32_wrap_i64(int64(uint64(d)>>36))|f
*_u8(a,uint32(b)+3)=uint8(aY)
aZ=base.I32_wrap_i64(int64(uint64(d)>>43))|f
*_u8(a,uint32(b)+2)=uint8(aZ)
a0=base.I32_wrap_i64(int64(uint64(d)>>50))|f
*_u8(a,uint32(b)+1)=uint8(a0)
a1=base.I32_wrap_i64(int64(uint64(d)>>57))|f
*_u8(a,uint32(b))=uint8(a1)
am=9
o:J=am
c:a2= *_i32(a,uint32(l3)+4)
an=J+a2
*_i32(a,uint32(l3)+4)=an
a3= *_i32(a,uint32(l3))
c=a3+an
ao=1
i=l<<(uint(ao)%32)
if uint32(i)<=127{goto p
}
if uint32(i)<=16383{goto q
}
e=base.I64_extend_i32_s(i)
if uint64(e)<=72057594037927935{goto r
}
*_u8(a,uint32(c)+8)=uint8(e)
S=base.I32_wrap_i64(e)
g=128
bf=int32(uint32(S)>>8)|g
*_u8(a,uint32(c)+7)=uint8(bf)
bg=int32(uint32(S)>>15)|g
*_u8(a,uint32(c)+6)=uint8(bg)
bh=int32(uint32(S)>>22)|g
*_u8(a,uint32(c)+5)=uint8(bh)
bi=base.I32_wrap_i64(int64(uint64(e)>>29))|g
*_u8(a,uint32(c)+4)=uint8(bi)
bj=base.I32_wrap_i64(int64(uint64(e)>>36))|g
*_u8(a,uint32(c)+3)=uint8(bj)
bk=base.I32_wrap_i64(int64(uint64(e)>>43))|g
*_u8(a,uint32(c)+2)=uint8(bk)
bl=base.I32_wrap_i64(int64(uint64(e)>>50))|g
*_u8(a,uint32(c)+1)=uint8(bl)
bm=base.I32_wrap_i64(int64(uint64(e)>>57))|g
*_u8(a,uint32(c))=uint8(bm)
az=9
s:T=az
d:bn= *_i32(a,uint32(l3)+4)
aA=bn+T
*_i32(a,uint32(l3)+4)=aA
if l!=0{goto t
}
u:bq= *_i32(a,uint32(l3)+4)
aB=bq+l
*_i32(a,uint32(l3)+4)=aB
br= *_i32(a,uint32(l3))
*_i64(a,uint32(br+aB))=0
goto f
g:aD= *_i32(a,uint32(l3))
Z=aD
aa=W
goto k
h:Y=z
goto i
b:return
l: *_u8(a,uint32(b))=uint8(d)
J=1
goto c
m:ab=base.I32_wrap_i64(d)
aJ=ab&127
*_u8(a,uint32(b)+1)=uint8(aJ)
aK=int32(uint32(ab)>>7)|128
*_u8(a,uint32(b))=uint8(aK)
J=2
goto c
n:aL=m.G0
n=aL-16
x=d
o=1
B=n+3
r=0
v:aM=base.I32_wrap_i64(x)|128
*_u8(a,uint32(r+(n+6)))=uint8(aM)
C=1
D=r+C
U=int64(uint64(x)>>7)
if U!=0{x=U
o=o+C
B=B+C
r=D
goto v
}
aN=int32(*_u8(a,uint32(n)+6))
aO=aN&127
*_u8(a,uint32(n)+6)=uint8(aO)
ac=o&3
ad=0
if 4<=uint32(o){goto w
}
ai=r
aj=ad
x:F=b+aj
G=n+6+ai
ak=ac
y:aT=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(F))=uint8(aT)
H=1
al=ak-H
if al!=0{F=F+H
G=G-H
ak=al
goto y
}
z:am=D
goto o
w:h=B
E=ad
A:s=b+E
ae=3
aP=int32(*_u8(a,uint32(h+ae)))
*_u8(a,uint32(s))=uint8(aP)
af=1
ag=2
aQ=int32(*_u8(a,uint32(h+ag)))
*_u8(a,uint32(s+af))=uint8(aQ)
aR=int32(*_u8(a,uint32(h+af)))
*_u8(a,uint32(s+ag))=uint8(aR)
aS=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(s+ae))=uint8(aS)
ah=4
t=E+ah
if o&-4!=t{h=h-ah
E=t
goto A
}
if ac==0{goto z
}
ai=t^ -1+D
aj=t
goto x
p: *_u8(a,uint32(c))=uint8(i)
T=ao
goto d
q:a4=i&126
*_u8(a,uint32(c)+1)=uint8(a4)
a5=int32(uint32(i)>>7)|128
*_u8(a,uint32(c))=uint8(a5)
T=2
goto d
r:a6=m.G0
p=a6-16
y=e
q=1
K=p+3
u=0
B:a7=base.I32_wrap_i64(y)|128
*_u8(a,uint32(u+(p+6)))=uint8(a7)
L=1
N=u+L
V=int64(uint64(y)>>7)
if V!=0{y=V
q=q+L
K=K+L
u=N
goto B
}
a8=int32(*_u8(a,uint32(p)+6))
a9=a8&127
*_u8(a,uint32(p)+6)=uint8(a9)
ap=q&3
aq=0
if 4<=uint32(q){goto C
}
av=u
aw=aq
D:P=c+aw
Q=p+6+av
ax=ap
E:be=int32(*_u8(a,uint32(Q)))
*_u8(a,uint32(P))=uint8(be)
R=1
ay=ax-R
if ay!=0{P=P+R
Q=Q-R
ax=ay
goto E
}
F:az=N
goto s
C:j=K
O=aq
G:v=c+O
ar=3
ba=int32(*_u8(a,uint32(j+ar)))
*_u8(a,uint32(v))=uint8(ba)
as=1
at=2
bb=int32(*_u8(a,uint32(j+at)))
*_u8(a,uint32(v+as))=uint8(bb)
bc=int32(*_u8(a,uint32(j+as)))
*_u8(a,uint32(v+at))=uint8(bc)
bd=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(v+ar))=uint8(bd)
au=4
w=O+au
if q&-4!=w{j=j-au
O=w
goto G
}
if ap==0{goto F
}
av=w^ -1+N
aw=w
goto D
t:bo= *_i32(a,uint32(l3))
bp= *_i32(a,uint32(l2)+8)
base.MemoryCopy(m,bo+aA,bp,l)
goto u
}
func Fn24201(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,h,q,A,n,c,b,i,j,k,B,C,d,r,s,t int32
var u,v,e,f,g,w,D,E,o,x,F,l,G,y,H,I int32
var z float64
p=0
h= *_i32(a,uint32(l1)+64)
q= *_i32(a,uint32(l1))
if q<=p{*_i64(a,uint32(l1)+40)=4696837146684686336
l=h
}else{A= *_i32(a,uint32(l1)+4)
n= -1
c=A
b=p
i=n
j=n
k=n
for{B=int32(*_u8(a,uint32(c+5)))
if B==0{e=i
f=j
g=k
}else{C= *_i32(a,uint32(c))
if C!=0{e=i
f=j
g=k
}else{d=int32(*_u8(a,uint32(c+4)))
if d==32{r=b
}else{r=j
}
if d==4{s=b
}else{s=r
}
if d==8{t=b
}else{t=i
}
if d==16{u=b
}else{u=t
}
if d==2{v=b
}else{v=k
}
e=u
f=s
g=v
}
}
w=b+1
if q!=w{c=c+12
b=w
i=e
j=f
k=g
continue
}
break
break
}
if 0<=g{*_i64(a,uint32(l1)+40)=4636737291354636288
D= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(D+g<<3))=1
l=h|256
}else{*_i64(a,uint32(l1)+40)=4696837146684686336
if f<0{o=h
z=float64(500000)
x=1
}else{*_i64(a,uint32(l1)+40)=4692333547057315840
E= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(E+f<<3))=1
o=h|512
z=float64(250000)
x=2
}
if e<0{l=o
}else{*_f64(a,uint32(l1)+40)=z
F= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(F+e<<3))=x
l=o|1024
}
}
}
G= *_i32(a,uint32(l1)+8)
if G!=1{}else{y= *_i32(a,uint32(l1)+12)
H= *_i32(a,uint32(y))
if H!=0{}else{I=int32(*_u8(a,uint32(y)+4))
if I!=0{}else{*_i32(a,uint32(l1)+32)=1
}
}
}
*_i32(a,uint32(l1)+20)=l
return 0
}
func Fn24254(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var aJ,aK,aL,b,aM,aN,aO,j,t,K,u,L,N,aP,c,d int32
var O,v,P,Q,R,S,T,U,V,w,W,X,Y,Z,aQ,aR int32
var aS,aT,n,o,aU,x,e,k,aV,aW,aX,l,y,aa,z,ab int32
var ac,aY,f,g,ad,A,ae,af,ag,ah,ai,aj,ak,B,al,am int32
var an,ao,aZ,a0,a1,a2,p,q,a3,ap,aq,a4,h,i,ar,C int32
var as,at,au,av,aw,ax,ay,D,az,aA,aB,aC,a5,a6,a7,a8 int32
var r,s,a9 int32
var ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl float32
var E,aD,aE,F,G,aF,aG,H,I,aH,aI,J float64
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto j
}
aL=m.G0
m.G0=aL-32
if 2<=l2{goto k
}
l:a9=m.G0
m.G0=a9+32
return
j:base.Wasm_trap_unreachable()
for{}
k:b=int32(uint32(l2)>>1)
aM=m.G0
aN=m.G4
if aM-aN<65536{goto m
}
aO=m.G0
m.G0=aO-32
if 2<=b{goto n
}
o:aU=m.G0
m.G0=aU+32
x=b<<2
e=l1+x
k=l2-b
aV=m.G0
aW=m.G4
if aV-aW<65536{goto p
}
aX=m.G0
m.G0=aX-32
if 2<=k{goto q
}
r:a3=m.G0
m.G0=a3+32
if x!=0{goto s
}
t:ap=l3<<3
aq=0
a4=int32(*_u8(a,uint32(l0)+22))
h=aq
i=aq
d:ar=2
C=i<<(uint(ar)%32)
as= *_i32(a,uint32(e+C))
at=48
au=l4+as*at+ap
av=12
aw=au+av
ax=8
ay=au+ax
D=h<<(uint(ar)%32)
az= *_i32(a,uint32(l5+D))
aA=l4+az*at+ap
aB=aA+av
aC=aA+ax
if a4==0{goto u
}
a5= *_i32(a,uint32(aw))
a6= *_i32(a,uint32(aB))
a7= *_i32(a,uint32(aC))
a8= *_i32(a,uint32(ay))
I=base.F64_convert_i32_s(a7)
aH=base.F64_convert_i32_s(a5)
aI=base.F64_convert_i32_s(a6)
J=base.F64_convert_i32_s(a8)
v:if h==b{goto a
}
if i==k{goto e
}
if base.F64_lt(I,J)!=0{goto e
}
if base.F64_ne(I,J)!=0{goto a
}
if base.F64_gt(aH,aI)==0{goto a
}
e: *_i32(a,uint32(l1+D+C))=az
r=h+1
s=i
w:if r<b{h=r
i=s
goto d
}
if s<k{h=r
i=s
goto d
}
goto l
m:base.Wasm_trap_unreachable()
for{}
n:j=int32(uint32(b)>>1)
Fn24254(m,l0,l1,j,l3,l4,l5)
a=m.M
t=j<<2
K=l1+t
u=b-j
Fn24254(m,l0,K,u,l3,l4,l5)
a=m.M
if t!=0{goto x
}
y:L=l3<<3
N=0
aP=int32(*_u8(a,uint32(l0)+22))
c=N
d=N
f:O=2
v=d<<(uint(O)%32)
P= *_i32(a,uint32(K+v))
Q=48
R=l4+P*Q+L
S=12
T=R+S
U=8
V=R+U
w=c<<(uint(O)%32)
W= *_i32(a,uint32(l5+w))
X=l4+W*Q+L
Y=X+S
Z=X+U
if aP==0{goto z
}
aQ= *_i32(a,uint32(T))
aR= *_i32(a,uint32(Y))
aS= *_i32(a,uint32(Z))
aT= *_i32(a,uint32(V))
E=base.F64_convert_i32_s(aS)
aD=base.F64_convert_i32_s(aQ)
aE=base.F64_convert_i32_s(aR)
F=base.F64_convert_i32_s(aT)
A:if c==j{goto b
}
if d==u{goto g
}
if base.F64_lt(E,F)!=0{goto g
}
if base.F64_ne(E,F)!=0{goto b
}
if base.F64_gt(aD,aE)==0{goto b
}
g: *_i32(a,uint32(l1+w+v))=W
n=c+1
o=d
B:if n<j{c=n
d=o
goto f
}
if o<u{c=n
d=o
goto f
}
goto o
x:base.MemoryCopy(m,l5,l1,t)
goto y
z:ba= *_f32(a,uint32(T))
bb= *_f32(a,uint32(Y))
bc= *_f32(a,uint32(Z))
bd= *_f32(a,uint32(V))
E=base.F64_promote_f32(bc)
aD=base.F64_promote_f32(ba)
aE=base.F64_promote_f32(bb)
F=base.F64_promote_f32(bd)
goto A
b: *_i32(a,uint32(l1+w+v))=P
n=c
o=d+1
goto B
p:base.Wasm_trap_unreachable()
for{}
q:l=int32(uint32(k)>>1)
Fn24254(m,l0,e,l,l3,l4,l5)
a=m.M
y=l<<2
aa=e+y
z=k-l
Fn24254(m,l0,aa,z,l3,l4,l5)
a=m.M
if y!=0{goto C
}
D:ab=l3<<3
ac=0
aY=int32(*_u8(a,uint32(l0)+22))
f=ac
g=ac
h:ad=2
A=g<<(uint(ad)%32)
ae= *_i32(a,uint32(aa+A))
af=48
ag=l4+ae*af+ab
ah=12
ai=ag+ah
aj=8
ak=ag+aj
B=f<<(uint(ad)%32)
al= *_i32(a,uint32(l5+B))
am=l4+al*af+ab
an=am+ah
ao=am+aj
if aY==0{goto E
}
aZ= *_i32(a,uint32(ai))
a0= *_i32(a,uint32(an))
a1= *_i32(a,uint32(ao))
a2= *_i32(a,uint32(ak))
G=base.F64_convert_i32_s(a1)
aF=base.F64_convert_i32_s(aZ)
aG=base.F64_convert_i32_s(a0)
H=base.F64_convert_i32_s(a2)
F:if f==l{goto c
}
if g==z{goto i
}
if base.F64_lt(G,H)!=0{goto i
}
if base.F64_ne(G,H)!=0{goto c
}
if base.F64_gt(aF,aG)==0{goto c
}
i: *_i32(a,uint32(e+B+A))=al
p=f+1
q=g
G:if p<l{f=p
g=q
goto h
}
if q<z{f=p
g=q
goto h
}
goto r
C:base.MemoryCopy(m,l5,e,y)
goto D
E:be= *_f32(a,uint32(ai))
bf= *_f32(a,uint32(an))
bg= *_f32(a,uint32(ao))
bh= *_f32(a,uint32(ak))
G=base.F64_promote_f32(bg)
aF=base.F64_promote_f32(be)
aG=base.F64_promote_f32(bf)
H=base.F64_promote_f32(bh)
goto F
c: *_i32(a,uint32(e+B+A))=ae
p=f
q=g+1
goto G
s:base.MemoryCopy(m,l5,l1,x)
goto t
u:bi= *_f32(a,uint32(aw))
bj= *_f32(a,uint32(aB))
bk= *_f32(a,uint32(aC))
bl= *_f32(a,uint32(ay))
I=base.F64_promote_f32(bk)
aH=base.F64_promote_f32(bi)
aI=base.F64_promote_f32(bj)
J=base.F64_promote_f32(bl)
goto v
a: *_i32(a,uint32(l1+D+C))=as
r=h
s=i+1
goto w
}
func Fn24288(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var o,J,c,p,q,f,r,K,v,w,L,N,i,O,P,g int32
var d,j,s,h,Q,x,R,S,T,y,k,z,b,l,A,B int32
var C,D,E,n,F,G,t,u,H,I,e int32
o=0
J=m.G0
c=J-16
m.G0=c
*_i32(a,uint32(l5))=o
if l2==o{e=o
goto a
}
p=l1
q=l2
g:f=0
r= *_i32(a,uint32(l0)+4)
if r==f{g=f
goto b
}
K= *_i32(a,uint32(l0)+8)
if K!=0{g=f
goto b
}
v= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l0)+20)
if uint32(v)<uint32(w){g=f
goto b
}
if uint32(v)<=uint32(w){goto h
}
i:i=Fn24287(m,l0,l3,l4,c+12)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
if i==0{g=i
goto b
}
if i!=81{e=i
goto a
}
P= *_i32(a,uint32(l5))
t=P
u=1
d:if t!=0{goto j
}
H=81
k:if u!=0{goto l
}
I=0
m:e=I
a:m.G0=c+16
return e
n:t=F
u=0
goto d
b:d=g
j=q
s=p
o:h=Fn24282(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
if h==0{goto p
}
y= *_i32(a,uint32(h)+4)
k= *_i32(a,uint32(h)+12)
if y==k{goto q
}
z=y-k
if uint32(z)<uint32(j){goto r
}
b=j
s:if b!=0{goto t
}
u: *_i32(a,uint32(h)+12)=b+k
l=b+d
A=j-b
if A!=0{d=l
j=A
s=b+s
goto o
}
*_i32(a,uint32(c)+12)=l
B= *_i32(a,uint32(l5))
if l!=0{E=B
n=l
goto e
}
t=B
u=1
goto d
h:L= *_i32(a,uint32(r)+12)
N= *_i32(a,uint32(r)+4)
if uint32(L)<uint32(N){g=f
goto b
}
goto i
c:return 0
e:F=E+n
*_i32(a,uint32(l5))=F
G=q-n
if G!=0{p=p+n
q=G
goto g
}
goto n
f:C= *_i32(a,uint32(l5))
if d!=0{E=C
n=d
goto e
}
if C!=0{goto v
}
D=81
w:e=D
goto a
q: *_i32(a,uint32(c)+12)=d
goto f
p: *_i32(a,uint32(c)+12)=d
x=27
R= *_i32(a,uint32(l0)+16)
S= *_i32(a,uint32(l0)+20)
if uint32(R)<uint32(S){e=x
goto a
}
T=int32(*_u8(a,uint32(l0)+28))
if T&1==0{goto f
}
e=x
goto a
r:b=z
goto s
t:base.MemoryCopy(m,h+k+16,s,b)
goto u
v:D=0
goto w
j:H=0
goto k
l:I=H
goto m
}
func Fn24388(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,E,r,n,j,F,G,s,H,I,J,k,K,t,u,L int32
var o,N,f,O,b,P,Q,c,d,v,R,e,w,S,p,l int32
var x,T,U,y,V,W,z,X,Y,Z,i,A,B,aa,ab,ac int32
var g,h int32
var C,D int64
q=2
E= *_i32(a,uint32(l0)+4)
if E!=0{h=q
goto b
}
r= *_i32(a,uint32(l2)+4)
if r==0{h=q
goto b
}
n= *_i32(a,uint32(l0)+8)
j=0
*_i32(a,uint32(l2)+4)=j
*_i32(a,uint32(n))=3
*_i32(a,uint32(l0)+4)=r
F=int32(*_u8(a,uint32(l0)+17))
G=F|1
*_u8(a,uint32(l0)+17)=uint8(G)
s= *_i32(a,uint32(l1)+288)
if s!=0{goto e
}
f:I= *_i32(a,uint32(l1)+2164)
*_i32(a,uint32(l1)+2164)=I& -17
J= *_i32(a,uint32(l0)+4)
k=Fn24327(m,J,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if k==0{h=j
goto b
}
t=int32(*_u8(a,uint32(k)))
if t!=104{goto g
}
u=int32(*_u8(a,uint32(k)+1))
if u!=50{goto h
}
L=int32(*_u8(a,uint32(k)+2))
o=L
d:if o!=0{h=j
goto b
}
N=m.G0
f=N-16
m.G0=f
*_i32(a,uint32(f)+12)=0
O= *(*int32)(unsafe.Add(a,_consts[154]))
b=m.T0[O].(func(*base.Module,int32,int32)int32)(m,1,148)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if b==0{goto i
}
c=b+72
*_i64(a,uint32(c))=0
*_i32(a,uint32(c)+8)=0
*_i32(a,uint32(c)+12)=640
*_i32(a,uint32(c)+4)=16384
d=b+8
v=0
R= *_i32(a,uint32(c)+4)
C=0
*_i64(a,uint32(d)+8)=C
*_i32(a,uint32(d)+20)=640
*_i32(a,uint32(d)+28)=v
*_i32(a,uint32(d)+16)=v
*_i64(a,uint32(d))=C
*_i32(a,uint32(d)+24)=R
*_i32(a,uint32(d)+12)=c
e=b+40
w=0
S= *_i32(a,uint32(c)+4)
D=0
*_i64(a,uint32(e)+8)=D
*_i32(a,uint32(e)+20)=1
*_i32(a,uint32(e)+28)=w
*_i32(a,uint32(e)+16)=w
*_i64(a,uint32(e))=D
*_i32(a,uint32(e)+24)=S
*_i32(a,uint32(e)+12)=c
p=b+88
*_i32(a,uint32(p)+12)=102400
*_i32(a,uint32(p)+8)=0
*_i64(a,uint32(p))=0
l=b+104
x=0
*_i32(a,uint32(l)+12)=x
*_i32(a,uint32(l)+4)=16240
*_i32(a,uint32(l))=x
*_i32(a,uint32(l)+8)=63
*_i32(a,uint32(b)+136)=2147483647
T=int32(*_u8(a,uint32(b)+144))
U=T&252|1
*_u8(a,uint32(b)+144)=uint8(U)
y=Fn24308(m,f+12,27921348,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if y!=0{goto j
}
z= *_i32(a,uint32(f)+12)
X= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=z
Y=int32(*_u8(a,uint32(l0)+16))
Z= *_i32(a,uint32(l0)+12)
i=z
k: *_u8(a,uint32(i)+16)=uint8(Y)
*_i32(a,uint32(i)+12)=Z
A= *_i32(a,uint32(i)+4)
if A!=0{i=A
goto k
}
*_i32(a,uint32(i)+4)=X
B= *_i32(a,uint32(l0)+4)
aa= *_i32(a,uint32(B)+4)
if aa==0{goto l
}
ab=Fn24311(m,B,l1,f+11)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
g=ab
c:m.G0=f+16
if g==0{h=j
goto b
}
*_i32(a,uint32(n)+24)=g
*_i32(a,uint32(n))=4
h=g
b:return h
e:H=0
*_u8(a,uint32(s))=uint8(H)
goto f
a:return 0
g:o=104-t
goto d
h:o=50-u
goto d
i:Fn24606(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
g=27
goto c
j:Fn24606(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
g=y
goto c
l:g=0
goto c
}
func Fn24422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var w,c,x,y,l,n,o,b,z,A,d,e,p,f,B,C int32
var D,g,E,q,F,G,r,h,H,s,i,t,I,u,J,K int32
var j,L,v,N,O,P,Q,R,k,S,T int32
var U,V,W,X,Y,Z,aa int64
w=m.G0
c=w-32
m.G0=c
if l0==0{goto b
}
if l3==0{goto i
}
j:y= *_i32(a,uint32(l1)+4)
if y==0{goto k
}
l= *_i32(a,uint32(l1)+20)
if l!=0{o=l
goto c
}
n= *_i32(a,uint32(l1)+44)
if n!=0{o=n
goto c
}
d=l1
d:e=int32(*_u8(a,uint32(l0)+68))
p=e&1
if p==0{goto l
}
m:q= *_i32(a,uint32(l2)+440)
if q&8388608!=0{goto n
}
r=q
o:h=r|l3
H= *_i32(a,uint32(l1)+1072)
s=H&1073741824
i= *_i32(a,uint32(l1)+20)
if i!=0{goto p
}
if s==0{goto e
}
v= *_i32(a,uint32(l1)+2064)
if v!=0{goto q
}
f:aa= *_i64(a,uint32(l2))
*_i64(a,uint32(c))=aa
Fn24489(m,l1,9011013,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e:Fn24410(m,d,l2,(h^-1)&1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
r:if p!=0{goto b
}
Q=int32(*_u8(a,uint32(l0)+68))
R=Q&254
*_u8(a,uint32(l0)+68)=uint8(R)
k= *_i32(a,uint32(l0)+64)
if k==0{goto b
}
S=int32(*_u8(a,uint32(k)+4))
if S&32==0{goto b
}
Fn24448(m,k,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=c+32
return
i:x= *_i32(a,uint32(l2)+444)
if x!=0{goto b
}
goto j
k:d=l1
goto d
c:b= *_i32(a,uint32(o)+144)
if l1!=b{goto s
}
t:d=b
goto d
s:U= *_i64(a,uint32(l1)+432)
*_i64(a,uint32(b)+432)=U
V= *_i64(a,uint32(l1)+440)
*_i64(a,uint32(b)+440)=V
W= *_i64(a,uint32(l1)+1000)
*_i64(a,uint32(b)+1000)=W
X= *_i64(a,uint32(l1)+952)
*_i64(a,uint32(b)+952)=X
Y= *_i64(a,uint32(l1)+976)
*_i64(a,uint32(b)+976)=Y
z= *_i32(a,uint32(b)+1076)
A= *_i32(a,uint32(l1)+1076)
*_i32(a,uint32(b)+1076)=z&-3|A&2
goto t
l:f= *_i32(a,uint32(l0)+64)
if f==0{g=e
goto g
}
B=int32(*_u8(a,uint32(f)+4))
if B&32==0{g=e
goto g
}
Fn24446(m,f,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u8(a,uint32(l0)+68))
g=D
g:E=g|1
*_u8(a,uint32(l0)+68)=uint8(E)
goto m
a:return
n:Fn24419(m,l0,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l2)+440)
r=G
goto o
p:if s==0{j=i
goto h
}
t= *_i32(a,uint32(l1)+2064)
if t!=0{goto u
}
v:Z= *_i64(a,uint32(l2))
*_i64(a,uint32(c)+24)=Z
if h&1!=0{goto w
}
u=8708463
x: *_i32(a,uint32(c)+16)=u
Fn24489(m,l1,9010928,c+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l1)+20)
j=K
h:Fn24420(m,j+368,l1,l2,h&1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto r
u:I= *_i32(a,uint32(t)+4)
if I<=0{j=i
goto h
}
goto v
w:u=8846383
goto x
q:N= *_i32(a,uint32(v)+4)
if N<=0{goto e
}
goto f
goto f
}
func Fn24631(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,I,J,j,h,c,v,r,w,K,L,x,k,N,O,b int32
var P,e,f,l,s,Q,R,S,y,n,z,A,B,g,T,U int32
var V,C,o,i,W,D,X,Y,Z,aa,ab,ac,p,q,ad,ae int32
var af,ag,ah,ai,aj,ak,al,t,E,am,an,u,d,ao,ap,aq int32
var F,G,ar,as,at int32
_,_,_=af,ai,ak
H=m.G0
I=m.G4
if H-I<65536{goto l
}
J=m.G0
j=J-16
m.G0=j
if l1==0{goto b
}
h= *_i32(a,uint32(l0)+8)
c=h+104
v= *_i32(a,uint32(l1)+4)
r=0
w= *_i32(a,uint32(c))
if w==r{b=r
goto h
}
K= *_i32(a,uint32(c)+8)
L=base.I32_rem_u_s(v,K)
x=w+L<<2
m:k= *_i32(a,uint32(x))
if k==0{b=r
goto h
}
N= *_i32(a,uint32(k)+8)
if v!=N{x=k
goto m
}
O= *_i32(a,uint32(k)+4)
b=O
h:if b==0{goto b
}
P=int32(*_u8(a,uint32(h)+144))
if P&1==0{goto b
}
e= *_i32(a,uint32(h))
if e==0{goto d
}
f= *_i32(a,uint32(b)+140)
l=0
s=Fn25435(m,e,base.I64_extend_i32_s(f))
a=m.M
if s==l{goto i
}
Q=int32(*_u8(a,uint32(s)+92))
if Q&2!=0{goto i
}
*_i32(a,uint32(s)+44)=l
e:o=int32(*_u8(a,uint32(b)+144))
if o&2!=0{goto d
}
i= *_i32(a,uint32(b)+140)
if i<=0{goto d
}
W=int32(*_u8(a,uint32(l1)+1075))
if W&64==0{p=o
q=i
goto f
}
D= *_i32(a,uint32(l1)+2064)
if D!=0{goto n
}
o:Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y)+8)
if Z<=0{p=o
q=i
goto f
}
*_i32(a,uint32(j))=i
Fn24491(m,l1,l0,8783442,j)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+140)
ac=int32(*_u8(a,uint32(b)+144))
p=ac
q=ab
f:ad=p|6
*_u8(a,uint32(b)+144)=uint8(ad)
ae= *_i32(a,uint32(h))
af=Fn25526(m,ae,q,5)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(h))
ai=Fn25499(m,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn24643(m,l0,l1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d:t= *_i32(a,uint32(l1)+4)
E= *_i32(a,uint32(c))
if E==0{goto b
}
am= *_i32(a,uint32(c)+8)
an=base.I32_rem_u_s(t,am)
u=E+an<<2
p:d= *_i32(a,uint32(u))
if d==0{goto b
}
ao= *_i32(a,uint32(d)+8)
if t!=ao{u=d
goto p
}
ap= *_i32(a,uint32(d))
*_i32(a,uint32(u))=ap
aq= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=aq-1
F= *_i32(a,uint32(d)+4)
if F!=0{goto q
}
r:as= *(*int32)(unsafe.Add(a,_consts[155]))
m.T0[as].(func(*base.Module,int32))(m,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:m.G0=j+16
return
l:base.Wasm_trap_unreachable()
for{}
i:if f&1==0{goto c
}
R=int32(*_u8(a,uint32(e)+1623))
if R!=0{goto c
}
S= *_i32(a,uint32(e)+1488)
if uint32(S)<=uint32(f){goto c
}
y= *_i32(a,uint32(e)+56)
if y==0{goto j
}
n=y
s:z= *_i32(a,uint32(n)+4)
if f<=z{goto t
}
A= *_i32(a,uint32(n)+88)
if A!=0{n=A
goto s
}
j:B= *_i32(a,uint32(e)+44)
if B==0{goto c
}
g=B
u:T=int32(*_u8(a,uint32(g)+8))
if T!=1{goto g
}
U= *_i32(a,uint32(g)+36)
if U!=0{goto g
}
V= *_i32(a,uint32(g)+4)
if V!=f{goto g
}
*_i32(a,uint32(g)+68)=l
goto e
c:goto e
t:if f<z{goto j
}
*_i32(a,uint32(n)+68)=l
goto e
g:C= *_i32(a,uint32(g)+88)
if C!=0{g=C
goto u
}
goto c
n:X= *_i32(a,uint32(D)+4)
if X<=0{p=o
q=i
goto f
}
goto o
a:return
q:G= *_i32(a,uint32(c)+4)
if G!=0{goto v
}
k: *_i32(a,uint32(d)+4)=0
goto r
v:m.T0[G].(func(*base.Module,int32,int32))(m,t,F)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto k
goto k
}
func Fn24710(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,i,t,j,f,u,k,v,l,w,x,y,z,n,A int32
var B,o,C,c,D,E,p,d,F,G,H,I,J,K,q,g int32
var L,N,O,P,Q,r,R,S,T,U,V,W,e,h int32
var X,Y int64
s=m.G0
b=s-16
m.G0=b
i=Fn25030(m,b+12,l0,24601264,4)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if i!=0{h=i
goto c
}
*_i32(a,uint32(l1)+100)=0
*_i64(a,uint32(l1)+92)=0
j= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(j)+8)
*_i32(a,uint32(f)+16)=l1
u= *_i32(a,uint32(l1)+12)
k=u<<1&4
v= *_i32(a,uint32(l1)+72)
if uint32(k)<uint32(v){goto e
}
o=l1
f: *_i32(a,uint32(l1)+360)=1
*_i64(a,uint32(l1)+80)=0
*_i32(a,uint32(l1)+76)=0
*_i32(a,uint32(l1)+72)=k
X=Fn24711(m,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i64(a,uint32(f)+24)=X
c= *_i32(a,uint32(b)+12)
D=int32(*_u8(a,uint32(l0)+279))
E=D&223
*_u8(a,uint32(l0)+279)=uint8(E)
p= *_i32(a,uint32(l0)+208)
if p!=0{goto g
}
h: *_i32(a,uint32(l0)+208)=c
g=0
L= *_i32(a,uint32(c))
N= *_i32(a,uint32(L)+20)
Y=m.T0[N].(func(*base.Module,int32,int32)int64)(m,l0,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if Y==0{e=g
goto b
}
P=int32(*_u8(a,uint32(l0)+1073))
if P&1==0{goto i
}
d:r=Fn25033(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if r==0{e=g
goto b
}
S= *_i32(a,uint32(c))
T= *_i32(a,uint32(S)+12)
m.T0[T].(func(*base.Module,int32,int32))(m,l0,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *(*int32)(unsafe.Add(a,_consts[155]))
m.T0[V].(func(*base.Module,int32))(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e=r
b:h=e
c:m.G0=b+16
return h
a:return 0
e:l= *_i32(a,uint32(l1)+24)
if l!=0{goto j
}
n=j
k: *_i32(a,uint32(l1)+360)=1
Fn25031(m,l0,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h=65
goto c
l:B= *_i32(a,uint32(f)+16)
o=B
goto f
j:w= *_i32(a,uint32(l1)+32)
x=m.T0[l].(func(*base.Module,int32,int64,int32)int32)(m,w,0,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto l
}
z= *_i32(a,uint32(b)+12)
n=z
goto k
g:d=p
m:F= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l0)+208)=F
G= *_i32(a,uint32(d))
H= *_i32(a,uint32(G)+12)
m.T0[H].(func(*base.Module,int32,int32))(m,l0,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[155]))
m.T0[J].(func(*base.Module,int32))(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
q= *_i32(a,uint32(l0)+208)
if q!=0{d=q
goto m
}
goto h
i:Q=int32(*_u8(a,uint32(l0)+2165))
if Q&32==0{e=g
goto b
}
goto d
goto d
}
func Fn25851(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,u,b,v,c,d,w,T,U,e,V,x,W,X,Y,y int32
var z,Z,aa,ab,A,B,ac,ad,ae,p,q,r,C,D,E,F int32
var h,s,af,ag,i,ah,G,H,I,j,k,J,K,L,f,l int32
var ai,N,aj,ak,g,al,O,am,an,ao,ap,t,P,Q,R,n int32
var S,aq,ar,as,at int32
o= *_i32(a,uint32(l0)+4)
u=int32(*_u8(a,uint32(l0)+11))
b=int32(uint32(u+7)>>3)
if b==0{j=l1
k=l2
goto a
}
v=b&3
if 25<=uint32(u){goto c
}
D=l1
E=l2
d:F=v
h=D
s=E
e:af=int32(*_u8(a,uint32(h)))
ag=int32(*_u8(a,uint32(s)))
i=1
ah=af+int32(uint32(ag)>>(uint(i)%32))
*_u8(a,uint32(h))=uint8(ah)
G=h+i
H=s+i
I=F-i
if I!=0{F=I
h=G
s=H
goto e
}
j=G
k=H
a:if b==o{goto b
}
J=0-b
if b+1!=o{goto f
}
n=j
S=k
g:aq=int32(*_u8(a,uint32(n)))
ar=int32(*_u8(a,uint32(n+J)))
as=int32(*_u8(a,uint32(S)))
at=aq+int32(uint32(ar+as)>>1)
*_u8(a,uint32(n))=uint8(at)
b:return
c:c=l1
d=l2
w=b&60
h:T=int32(*_u8(a,uint32(c)))
U=int32(*_u8(a,uint32(d)))
e=1
V=T+int32(uint32(U)>>(uint(e)%32))
*_u8(a,uint32(c))=uint8(V)
x=c+e
W=int32(*_u8(a,uint32(x)))
X=int32(*_u8(a,uint32(d+e)))
Y=W+int32(uint32(X)>>(uint(e)%32))
*_u8(a,uint32(x))=uint8(Y)
y=2
z=c+y
Z=int32(*_u8(a,uint32(z)))
aa=int32(*_u8(a,uint32(d+y)))
ab=Z+int32(uint32(aa)>>(uint(e)%32))
*_u8(a,uint32(z))=uint8(ab)
A=3
B=c+A
ac=int32(*_u8(a,uint32(B)))
ad=int32(*_u8(a,uint32(d+A)))
ae=ac+int32(uint32(ad)>>(uint(e)%32))
*_u8(a,uint32(B))=uint8(ae)
p=4
q=d+p
r=c+p
C=w-p
if C!=0{c=r
d=q
w=C
goto h
}
if v==0{j=r
k=q
goto a
}
D=r
E=q
goto d
f:K=o-b
L=K& -2
f=j
l=k
i:ai=int32(*_u8(a,uint32(f)))
N=f+J
aj=int32(*_u8(a,uint32(N)))
ak=int32(*_u8(a,uint32(l)))
g=1
al=ai+int32(uint32(aj+ak)>>(uint(g)%32))
*_u8(a,uint32(f))=uint8(al)
O=f+g
am=int32(*_u8(a,uint32(O)))
an=int32(*_u8(a,uint32(N+g)))
ao=int32(*_u8(a,uint32(l+g)))
ap=am+int32(uint32(an+ao)>>(uint(g)%32))
*_u8(a,uint32(O))=uint8(ap)
t=2
P=l+t
Q=f+t
R=L-t
if R!=0{L=R
f=Q
l=P
goto i
}
if K&1==0{goto b
}
n=Q
S=P
goto g
}
func Fn26130(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){d:=m.M
var a,e,f,w,x,g,h,i,j,k,G,l,n,H,o,p int32
var y,b,z,q,A,B,C,c,r,s,D,E,F,t,u,v int32
a=1
e=l0<<(uint(a)%32)
f=e+l1*l8<<(uint(a)%32)
w=f+l2<<(uint(a)%32)
if l8<l9{x=l9
}else{x=l8
}
g=l8
h=f
i=f-l5<<(uint(a)%32)
j=w
k=w-2
for{if base.B2i32(g==x)==0{G=int32(*(*uint16)(unsafe.Add(d,uint32(h))))
l=i
n=l5
for{if n!=0{*(*uint16)(unsafe.Add(d,uint32(l)))=uint16(G)
l=l+2
n=n-1
continue
}
break
break
}
H=int32(*(*uint16)(unsafe.Add(d,uint32(k))))
o=j
p=l7
for{if p!=0{*(*uint16)(unsafe.Add(d,uint32(o)))=uint16(H)
o=o+2
p=p-1
continue
}
break
break
}
y=1
b=l1<<(uint(y)%32)
g=g+y
h=b+h
i=b+i
j=j+b
k=b+k
continue
}
break
break
}
z=1
q=e+(0-l5)<<(uint(z)%32)
A=0
if A<l4{B=l4
}else{B=A
}
C=1
c=(l2+l5+l7)<<(uint(C)%32)
r=B
s=q-l1*l4<<(uint(z)%32)
for{if r!=0{if c!=0{base.MemoryCopy(m,s,q,c)
}else{}
r=r-1
s=l1<<(uint(C)%32)+s
continue
}
break
break
}
D=1
E=0
if E<l6{F=l6
}else{F=E
}
t=1
u=F
v=e+(l1*l3<<(uint(D)%32)-l5<<(uint(D)%32))
for{if u!=0{if c!=0{base.MemoryCopy(m,v,q+(l3-t)*l1<<(uint(t)%32),c)
}else{}
u=u-1
v=l1<<(uint(t)%32)+v
continue
}
break
break
}
return
}
func Fn26133(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,n,z,A,B,C,D,E,F,G,al,d,H,I,i,J int32
var am,an,o,p,q,ao,ap,K,L,aq,ar,e,N,O,j,P int32
var as,at,r,s,t,au,Q,av,aw,k,u,R,S,T,U,V int32
var W,X,Y,l,ax,v,b,ay,Z,f,az,aa,w,ab,ac,ad int32
var ae,aA,aB,x,c,aC,af,g,aD,ag,y,ah,ai,aj,ak,aE int32
var aF int32
h=0
if h<l2{n=l2
}else{n=h
}
z=32
A=l1+z
B=l0+z
C=8
D=l0+C
E=40
F=l1+E
G=l0+E
al=int32(*_u8(a,uint32(l0)+140))
if al&C!=0{d=h
for{if d==n{break
}
H=0
I=2
i=base.B2i32(d!=H)<<(uint(I)%32)
J=d<<(uint(I)%32)
am= *_i32(a,uint32(F+J))
an= *_i32(a,uint32(J+G))
o=am
p=an
q=H
for{ao= *_i32(a,uint32(i+D))
if ao<=q{break
}
ap= *_i32(a,uint32(l0+i))
K=ap<<1
if K!=0{L=1
base.MemoryCopy(m,o<<(uint(L)%32),p<<(uint(L)%32),K)
}else{}
aq= *_i32(a,uint32(A+i))
ar= *_i32(a,uint32(i+B))
o=o+aq
p=p+ar
q=q+1
continue
break
}
d=d+1
continue
break
}
}else{e=h
for{if e==n{break
}
N=0
O=2
j=base.B2i32(e!=N)<<(uint(O)%32)
P=e<<(uint(O)%32)
as= *_i32(a,uint32(F+P))
at= *_i32(a,uint32(P+G))
r=as
s=at
t=N
for{au= *_i32(a,uint32(j+D))
if au<=t{break
}
Q= *_i32(a,uint32(l0+j))
if Q!=0{base.MemoryCopy(m,r,s,Q)
}else{}
av= *_i32(a,uint32(A+j))
aw= *_i32(a,uint32(j+B))
r=r+av
s=s+aw
t=t+1
continue
break
}
e=e+1
continue
break
}
}
k=0
if k<l2{u=l2
}else{u=k
}
R=l1+32
S=l1+40
T=l1+16
U=l1+24
V=8
W=l1+V
X= *_i32(a,uint32(l1)+96)
Y= *_i32(a,uint32(l1)+92)
l= *_i32(a,uint32(l1)+84)
ax=int32(*_u8(a,uint32(l1)+140))
if ax&V!=0{v=S
b=k
for{if b==u{break
}
ay= *_i32(a,uint32(v))
Z=0
f=base.B2i32(b!=Z)<<2
az= *_i32(a,uint32(R+f))
aa= *_i32(a,uint32(f+T))
w= *_i32(a,uint32(f+U))
if b!=0{ab=X
}else{ab=Z
}
ac=l>>(uint(ab)%32)
if b!=0{ad=Y
}else{ad=0
}
ae=l>>(uint(ad)%32)
aA= *_i32(a,uint32(f+W))
aB= *_i32(a,uint32(l1+f))
Fn26130(m,ay,az,aa,w,ac,ae,ac+aA-w,ae+aB-aa,0,w)
a=m.M
v=v+4
b=b+1
continue
break
}
}else{x=S
c=k
for{if c==u{break
}
aC= *_i32(a,uint32(x))
af=0
g=base.B2i32(c!=af)<<2
aD= *_i32(a,uint32(R+g))
ag= *_i32(a,uint32(g+T))
y= *_i32(a,uint32(g+U))
if c!=0{ah=X
}else{ah=af
}
ai=l>>(uint(ah)%32)
if c!=0{aj=Y
}else{aj=0
}
ak=l>>(uint(aj)%32)
aE= *_i32(a,uint32(g+W))
aF= *_i32(a,uint32(l1+g))
Fn26131(m,aC,aD,ag,y,ai,ak,ai+aE-y,ak+aF-ag,0,y)
a=m.M
x=x+4
c=c+1
continue
break
}
}
return
}
func Fn26867(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var y,d,z,A,B,k,C,e,D,l,n,f,c,E,F,o int32
var p,G,q,r,g,s,b,H,t,I,u,v,J,K,L,h int32
var w,i,x,N,O,P,Q,j int32
y=int32(*_u16(a,uint32(l4)+155))
d=y&7
z= *_i32(a,uint32(l0)+uint32(_consts[156]))
if z!=0{A= *_i32(a,uint32(l0)+uint32(_consts[157]))
if A!=0{B= *_i32(a,uint32(l3<<3+l2<<2)+uint32(_consts[158]))
k=l4+B+151
}else{k=l4+150
}
C=int32(*_i8(a,uint32(k)))
switch l3{case 0:e=l0+l2<<2+13808
case 1:e=l0+13816
default:e=l0+13820
}
D= *_i32(a,uint32(e))
l=C+D
n=0
if n<l{f=l
}else{f=n
}
if 63<=f{c=63
}else{c=f
}
E=int32(*_u8(a,uint32(l0)+uint32(_consts[159])))
if E==0{b=c
}else{F= *_i32(a,uint32(l0+d<<2)+uint32(_consts[160]))
o=1
p=int32(*_u8(a,uint32(l3<<(uint(o)%32)+l2)+uint32(_consts[161])))
if int32(uint32(F)>>(uint(p)%32))&o==0{b=c
}else{G=int32(*_i16(a,uint32(l0+d<<4+p<<1)+uint32(_consts[162])))
q=c+G
r=0
if r<q{g=q
}else{g=r
}
if 63<=g{s=63
}else{s=g
}
b=s
}
}
H=int32(*_u8(a,uint32(l0)+uint32(_consts[163])))
if H==0{j=b
}else{t=int32(*_i8(a,uint32(l4)+16))
I=int32(*_i8(a,uint32(l0+t)+uint32(_consts[164])))
u=int32(uint32(b)>>5)
v=int32(int64(I<<(uint(u)%32))+int64(b))
if 0<t{J=int32(*_u8(a,uint32(l4)+2))
K= *_i32(a,uint32(J<<2)+uint32(_consts[165]))
L=int32(*_i8(a,uint32(l0+K)+uint32(_consts[166])))
h=int32(int64(L<<(uint(u)%32))+int64(v))
}else{h=v
}
w=0
if w<h{i=h
}else{i=w
}
if 63<=i{x=63
}else{x=i
}
j=x
}
}else{N=int32(*_u8(a,uint32(l4)+2))
O= *_i32(a,uint32(N<<2)+uint32(_consts[165]))
P=int32(*_i8(a,uint32(l4)+16))
Q=int32(*_u8(a,uint32(O+(l1+l3<<8+d<<5+l2<<4+P<<1)+3072)))
j=Q
}
return j&255
}
func Fn27018(m*base.Module,l0 int32){b:=m.M
var r,c,e,a,d,s,f,t,g,u,h,v,i,w,j,x int32
var k,y,l,z,A,n,B,o,C,p,D,q int32
r= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
c= *(*int32)(unsafe.Add(b,uint32(l0)+532))
if c<21{a=0
}else{if uint32(c)<61{a=1
}else{if uint32(c)<121{e=2
}else{e=3
}
a=e
}
}
d=390
base.MemoryCopy(m,r,a*d+25027856,d)
s= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
f=540
base.MemoryCopy(m,s+d,a*f+25029424,f)
t= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
g=36
base.MemoryCopy(m,t+930,a*g+25031584,g)
u= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
h=2100
base.MemoryCopy(m,u+5990,a*h+25031728,h)
v= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
i=4200
base.MemoryCopy(m,v+1790,a*i+25040128,i)
w= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
j=320
base.MemoryCopy(m,w+1470,a*j+25056928,j)
x= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
k=48
base.MemoryCopy(m,x+966,a*k+25058208,k)
y= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
l=56
base.MemoryCopy(m,y+1014,a*l+25058400,l)
z= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
base.MemoryCopy(m,z+1070,a<<6+25058624,int32(64))
A= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
n=72
base.MemoryCopy(m,A+1134,a*n+25058880,n)
B= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
o=80
base.MemoryCopy(m,B+1206,a*o+25059168,o)
C= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
p=88
base.MemoryCopy(m,C+1286,a*p+25059488,p)
D= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[167])))
q=96
base.MemoryCopy(m,D+1374,a*q+25059840,q)
return
}
func Fn28528(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,c,i,s,j,t,u,v,w,x,y,k,l,d,n,z int32
var o,b,e,f,g,p,q,A,B,C int32
var D,r,J,K,E,L,F,N,G,O,P,H,Q,R,I float32
h=0
D=float32(0)
c=base.I32_div_s(l2,int32(2))
i=c+1
if h<i{s=i
}else{s=h
}
j=2
t=l2<<(uint(j)%32)
u=c*(t+4)
v=3
w=l2<<(uint(v)%32)
x=c<<(uint(j)%32)
y=l2*c<<(uint(j)%32)
k=l0
l=l1
d=h
n=l1+l2*l2<<(uint(v)%32)
for{if d!=s{z=0
o=base.B2i32(d!=z)&base.B2i32(c+d<l2)
b=k
e=z
f=n
g=l
p=c
for{if e==i{break
}
r=float32(0)
J= *_f32(a,uint32(b))
q=base.B2i32(e!=0)&base.B2i32(p<l2)
A=q&o
if A!=0{K= *_f32(a,uint32(b+u))
E=K
}else{E=r
}
*_f32(a,uint32(g))=base.F32_sub(J,E)
if o!=0{L= *_f32(a,uint32(b+y))
F=L
}else{F=D
}
if q!=0{N= *_f32(a,uint32(b+x))
G=N
}else{G=r
}
*_f32(a,uint32(g+4))=base.F32_add(F,G)
if o!=0{O= *_f32(a,uint32(b))
if A!=0{P= *_f32(a,uint32(b+u))
H=P
}else{H=r
}
*_f32(a,uint32(f))=base.F32_add(O,H)
Q= *_f32(a,uint32(b+y))
if q!=0{R= *_f32(a,uint32(b+x))
I=R
}else{I=D
}
*_f32(a,uint32(f+4))=base.F32_sub(I,Q)
}else{}
B=8
C=1
b=b+4
e=e+C
f=f+B
g=g+B
p=p+C
continue
break
}
k=k+t
l=l+w
d=d+1
n=n+(0-w)
continue
}
break
break
}
return
}
func Fn28596(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var i,j,c,k,l,d,e,n,o,p,q,f,r,s,t,u int32
var v,g,w,h,x,b,y,z,A,B,C,D,E,F,G,H int32
*_i32(a,uint32(l0)+uint32(_consts[168]))=0
switch l2{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
case 6:goto j
default:}
a:t=int32(*_u8(a,uint32(l0)+uint32(_consts[169])))
if t!=1{goto b
}
u= *_i32(a,uint32(l0)+uint32(_consts[170]))
if u==1{goto b
}
v=int32(*_u8(a,uint32(l0)+uint32(_consts[171])))
if v==1{goto b
}
g=int32(*_u8(a,uint32(l0)+uint32(_consts[172])))
*_u8(a,uint32(l1)+2)=uint8(g)
w=int32(*_u8(a,uint32(l0)+uint32(_consts[173])))
*_u8(a,uint32(l1)+1)=uint8(w)
h=int32(*_u8(a,uint32(l0)+uint32(_consts[174])))
*_u8(a,uint32(l1))=uint8(h)
x= *_i32(a,uint32(l0))
b=x+256
if h==1{goto k
}
if g&1==0{goto c
}
l:B=int32(*_u8(a,uint32(l0)+uint32(_consts[175])))
C=3
*_u8(a,uint32(b+B))=uint8(C)
c:D=int32(*_u8(a,uint32(l0)+uint32(_consts[173])))
if D!=1{goto b
}
E=int32(*_u8(a,uint32(l0)+uint32(_consts[175])))
F=6
*_u8(a,uint32(b+E))=uint8(F)
b:if l4!=0{goto m
}
n:return
j:r=0
*_u8(a,uint32(l1)+2)=uint8(r)
s=256
*_u16(a,uint32(l1))=uint16(s)
goto a
i:f=0
*_u8(a,uint32(l1)+2)=uint8(f)
*_u16(a,uint32(l1))=uint16(f)
*_i32(a,uint32(l0)+uint32(_consts[168]))=1
goto a
g:if l3==0{goto o
}
p=1
*_u8(a,uint32(l1)+2)=uint8(p)
q=0
*_u16(a,uint32(l1))=uint16(q)
goto a
h:d=1
*_u8(a,uint32(l1))=uint8(d)
*_i32(a,uint32(l0)+uint32(_consts[168]))=d
e=base.B2i32(l3==0)
*_u8(a,uint32(l1)+2)=uint8(e)
*_u8(a,uint32(l1)+1)=uint8(e)
goto a
f:k=0
*_u8(a,uint32(l1)+2)=uint8(k)
l=1
*_u16(a,uint32(l1))=uint16(l)
goto a
e:c=0
*_u8(a,uint32(l1)+2)=uint8(c)
*_u16(a,uint32(l1))=uint16(c)
goto a
d:i=1
*_u8(a,uint32(l1)+2)=uint8(i)
j=257
*_u16(a,uint32(l1))=uint16(j)
goto a
o:n=1
*_u8(a,uint32(l1)+2)=uint8(n)
o=257
*_u16(a,uint32(l1))=uint16(o)
goto a
k:y=int32(*_u8(a,uint32(l0)+uint32(_consts[175])))
z=2
*_u8(a,uint32(b+y))=uint8(z)
A=int32(*_u8(a,uint32(l0)+uint32(_consts[172])))
if A!=0{goto l
}
goto c
m:G=1
*_u8(a,uint32(l1)+2)=uint8(G)
H=257
*_u16(a,uint32(l1))=uint16(H)
goto n
}
func Fn29437(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,x,y,z,j,k,A,l,B,C,g,D,E,F,n int32
var G,f,H,d,I,o,J,K,p,L,e,q,N,r,O,P int32
var Q,R,S int32
var s,T,t,u int64
var U,V,h,W,v,i,w,X,Y,Z,aa,ab,ac float64
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+uint32(_consts[176]))
x= *_i32(a,uint32(l0)+uint32(_consts[177]))
if x==3{e=c
goto a
}
y= *_i32(a,uint32(l0)+uint32(_consts[178]))
if y!=0{e=c
goto a
}
z=int32(*_u8(a,uint32(l0)+uint32(_consts[175])))
if z!=0{e=c
goto a
}
j= *_i32(a,uint32(c)+12)
if j==0{e=c
goto a
}
k= *_i32(a,uint32(c)+16)
if k==0{e=c
goto a
}
A= *_i32(a,uint32(b)+uint32(_consts[179]))
if A==0{g=b
goto c
}
base.MemoryCopy(m,k,j,int32(240))
l= *_i32(a,uint32(l0))
B= *_i32(a,uint32(l)+uint32(_consts[179]))
if B==0{g=l
goto c
}
C= *_i32(a,uint32(l0)+uint32(_consts[181]))
n=C
d:G= *_i32(a,uint32(b)+uint32(_consts[176]))
f= *_i32(a,uint32(G)+16)
V= *_f64(a,uint32(f)+32)
h= *_f64(a,uint32(f)+184)
W= *_f64(a,uint32(f)+88)
v= *_f64(a,uint32(f)+96)
H= *_i32(a,uint32(l0)+uint32(_consts[182]))
d=Fn29448(m,l0,base.F64_div(V,h),base.F64_add(base.F64_div(W,h),base.F64_div(base.F64_add(v,v),base.F64_mul(h,base.F64_convert_i32_s(H)))),n)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[183]))=d
*_i32(a,uint32(l0)+uint32(_consts[184]))=d
*_i32(a,uint32(b)+uint32(_consts[185]))=d
I= *_i32(a,uint32(l0)+uint32(_consts[186]))
o= *_i32(a,uint32(I)+72)
switch o-8{case 0:i=float64(0.25)
goto b
default:w=float64(-1)
case 2:goto e
case 4:goto f
}
g: *_i32(a,uint32(b)+uint32(_consts[187]))=d
*_f64(a,uint32(b)+uint32(_consts[188]))=w
K= *_i32(a,uint32(l0)+uint32(_consts[189]))
p=base.I32_div_s(d+K,int32(2))
*_i32(a,uint32(b)+uint32(_consts[190]))=p
*_i32(a,uint32(b)+uint32(_consts[191]))=p
L= *_i32(a,uint32(b)+uint32(_consts[176]))
e=L
a:q= *_i32(a,uint32(l0)+uint32(_consts[192]))
N= *_i32(a,uint32(e)+4)
if uint32(q)<uint32(N){goto h
}
i:if l1!=0{goto j
}
k:return
c:s=2147483647
T= *_i64(a,uint32(g)+uint32(_consts[180]))
D= *_i32(a,uint32(g)+uint32(_consts[176]))
E= *_i32(a,uint32(D)+12)
U= *_f64(a,uint32(E)+184)
F= *_i32(a,uint32(l0)+uint32(_consts[178]))
t=base.I64_div_s(T,base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_sub(U,base.F64_convert_i32_u(F)))))
if s<=t{goto l
}
u=t
m:n=base.I32_wrap_i64(u)
goto d
l:u=s
goto m
b:J=Fn27029(m,d,0,o)
a=m.M
w=base.F64_mul(i,base.F64_convert_i32_s(J))
goto g
f:i=float64(0.015625)
goto b
e:i=float64(0.0625)
goto b
h:r=240
base.MemoryCopy(m,l1,q,r)
O= *_i32(a,uint32(l0)+uint32(_consts[192]))
*_i32(a,uint32(l0)+uint32(_consts[192]))=O+r
goto i
j:X= *_f64(a,uint32(l1)+16)
Y=Fn37882(m,X)
a=m.M
*_f64(a,uint32(l0)+uint32(_consts[193]))=Y
P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(P)+uint32(_consts[176]))
R= *_i32(a,uint32(Q)+12)
Z= *_f64(a,uint32(R)+24)
if base.F64_lt(Z,float64(0))==0{goto n
}
o:ac= *_f64(a,uint32(l1)+88)
S=base.F64_ge(ac,float64(0.15))
*_u8(a,uint32(l0)+uint32(_consts[194]))=uint8(S)
goto k
n:aa= *_f64(a,uint32(l1)+24)
ab=Fn37882(m,aa)
a=m.M
*_f64(a,uint32(l0)+uint32(_consts[195]))=ab
goto o
}
func Fn29657(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var z,b,A,B,C,e,k,l,n,D,E,o,p,g,F,q int32
var G,H,I,J,d,f,r,s,K,t,L,c,N,h,i,u int32
var j,O,P,v,w,x,Q,y int32
_=N
z=m.G0
b=z-32
m.G0=b
A=int32(*_u8(a,uint32(l1)+4052))
if A!=1{goto a
}
*_i32(a,uint32(b)+20)=l5
*_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+28)=0
B= *_i32(a,uint32(l1)+4084)
*_i32(a,uint32(b)+24)=B
C=int32(*_u8(a,uint32(l1)+uint32(_consts[196])))
e= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=l0
k=C+e
l= *_i32(a,uint32(l0)+484)
if k<l{goto b
}
n=l
c:D= *_i32(a,uint32(l0)+uint32(_consts[197]))
E=int32(*_u8(a,uint32(D)+77))
if E!=0{goto d
}
o=3
e:p= *_i32(a,uint32(l1)+4048)
g=2
F= *_i32(a,uint32(l1)+8)
q=p-e<<(uint(g)%32)-F<<(uint(g)%32)
G= *_i32(a,uint32(p))
H=int32(*_u8(a,uint32(G)))
I=int32(*_u8(a,uint32(H)+uint32(_consts[198])))
J= *_i32(a,uint32(I<<(uint(g)%32))+uint32(_consts[199]))
d=e
f=0
f:if n<=d{goto a
}
if J<=f{goto a
}
r=d& -2
s=q+d<<2
K= *_i32(a,uint32(s))
t=int32(*_u8(a,uint32(K)))
if int32(1)<<(uint(t)%32)&2033663!=0{goto g
}
c=16
h:N=base.B2i32(c&255==1)
if c&255==1{goto i
}
h=d
j:if c&255==1{goto k
}
i=c
l:if c&255==1{goto m
}
u=s
n:j= *_i32(a,uint32(u))
O=int32(*_u8(a,uint32(j)+155))
if O&128==0{goto o
}
p:v=int32(*_u8(a,uint32(l1)+uint32(_consts[196])))
w=i&255
if uint32(v)<uint32(w){goto q
}
x=w
r:Fn29658(m,l1,0,h-e,x,0,j,b+4,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto s
}
y=f+1
t:d=h+i&255
f=y
goto f
a:m.G0=b+32
return
b:n=k
goto c
d:o=1
goto e
g:L=int32(*_u8(a,uint32(t)+uint32(_consts[200])))
c=L
goto h
i:h=r
goto j
k:i=2
goto l
m:u=q+r<<2+4
goto n
o:P=int32(*_i8(a,uint32(j)+16))
if P<=0{y=f
goto t
}
goto p
q:x=v
goto r
s:return
}
func Fn29924(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var E,r,s,b,t,u,h,v,F,G,i,H,I,j,c,w int32
var J,K,L,k,d,l,n,x,y,z,e,f,A,B,C,N int32
var o,O,P,Q,R,S,p,q,g,T,U,V,D int32
E=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(l4))=uint8(E)
if l1<2{goto a
}
if l1!=2{goto c
}
c=0
d:w=1
J=int32(*_u8(a,uint32(l0+w+c)))
K=int32(*_u8(a,uint32(l0+c)))
L=J-K
*_u8(a,uint32(l4+w+c))=uint8(L)
a:if 2<=l2{goto e
}
f:return
c:r=1
s=l1-r
b=0
g:t=l4+b
u=1
h=l0+b
v=int32(*_u8(a,uint32(h+u)))
F=int32(*_u8(a,uint32(h)))
G=v-F
*_u8(a,uint32(t+u))=uint8(G)
i=2
H=int32(*_u8(a,uint32(h+i)))
I=H-v
*_u8(a,uint32(t+i))=uint8(I)
j=b+i
if s&-2!=j{b=j
goto g
}
if s&r==0{goto a
}
c=j
goto d
e:k=1
d=l0
l=l4
n=l0+k
x=k
h:y=d+l3
z=l+l3
if l1<=0{goto b
}
if l1!=1{goto i
}
g=0
j:T=int32(*_u8(a,uint32(y+g)))
U=int32(*_u8(a,uint32(g+d)))
V=T-U
*_u8(a,uint32(z+g))=uint8(V)
b:D=x+1
if D!=l2{d=y
l=z
n=l3+n
x=D
goto h
}
goto f
i:e=l3
f=n
A=0
k:B=e+l
C=e+d
N=int32(*_u8(a,uint32(C)))
o=1
O=int32(*_u8(a,uint32(f-o)))
P=N-O
*_u8(a,uint32(B))=uint8(P)
Q=int32(*_u8(a,uint32(C+o)))
R=int32(*_u8(a,uint32(f)))
S=Q-R
*_u8(a,uint32(B+o))=uint8(S)
p=2
q=A-p
if 0-l1&2147483646!=q{e=e+p
f=f+p
A=q
goto k
}
if l1&k==0{goto b
}
g=0-q
goto j
}
func Fn29925(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,s,b,c,t,u,i,v,H,I,j,J,K,k,d,w int32
var L,N,O,x,l,n,y,z,o,e,A,P,f,B,C,D int32
var p,E,Q,R,g,S,T,q,h,F,U,V,W,G int32
r=0
s=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(l4))=uint8(s)
b=l1-1
if l1<2{goto a
}
if l1!=2{goto c
}
d=r
d:w=1
L=int32(*_u8(a,uint32(l0+w+d)))
N=int32(*_u8(a,uint32(l0+d)))
O=L-N
*_u8(a,uint32(l4+w+d))=uint8(O)
a:if 2<=l2{goto e
}
f:return
c:c=r
g:t=l4+c
u=1
i=l0+c
v=int32(*_u8(a,uint32(i+u)))
H=int32(*_u8(a,uint32(i)))
I=v-H
*_u8(a,uint32(t+u))=uint8(I)
j=2
J=int32(*_u8(a,uint32(i+j)))
K=J-v
*_u8(a,uint32(t+j))=uint8(K)
k=c+j
if b&-2!=k{c=k
goto g
}
if b&1==0{goto a
}
d=k
goto d
e:x=1
l=l0
n=l4
y=s
z=x
h:o=n+l3
e=l+l3
A=int32(*_u8(a,uint32(e)))
P=A-y
*_u8(a,uint32(o))=uint8(P)
if l1<2{goto b
}
if l1!=2{goto i
}
h=0
j:F=1
U=int32(*_u8(a,uint32(e+F+h)))
V=int32(*_u8(a,uint32(e+h)))
W=U-V
*_u8(a,uint32(o+F+h))=uint8(W)
b:G=z+1
if G!=l2{l=e
n=o
y=A
z=G
goto h
}
goto f
i:f=l3
B=0
k:C=f+n
D=1
p=f+l
E=int32(*_u8(a,uint32(p+D)))
Q=int32(*_u8(a,uint32(p)))
R=E-Q
*_u8(a,uint32(C+D))=uint8(R)
g=2
S=int32(*_u8(a,uint32(p+g)))
T=S-E
*_u8(a,uint32(C+g))=uint8(T)
q=B-g
if 0-b&-2!=q{f=f+g
B=q
goto k
}
if b&x==0{goto b
}
h=0-q
goto j
}
func Fn29968(m*base.Module,l0 int32){a:=m.M
var G,H,b,d,e,l,n,f,c,o,p,q,r,s,g,h int32
var t,u,I,v,w,i,j,k,x,y,z,A,B int32
var J,K,L,N,O,P,Q,C,D,R,S,T,E,F int64
G= *_i32(a,uint32(l0)+8)
H= *_i32(a,uint32(l0)+52)
b=G*H
d= *_i32(a,uint32(l0)+80)
e= *_i32(a,uint32(l0)+68)
l= *_i32(a,uint32(l0)+24)
if l==0{goto b
}
I= *_i32(a,uint32(l0)+76)
v=0
Q=int64(*_i32(a,uint32(l0)+32))
C=base.I64_div_u_s(base.I64_extend_i32_u(v-l)<<32,Q)
if b<=v{goto a
}
D=4294967295
w=b
i=I
j=e
k=d
c:R=int64(*_u32(a,uint32(l0)+16))
S=int64(*_u32(a,uint32(k)))
T=int64(*_u32(a,uint32(i)))
E=2147483648
F=32
x=base.I32_wrap_i64(int64(uint64(R*int64(uint64((0-C)&D*S+C&D*T+E)>>(uint(F)%64))+E)>>(uint(F)%64)))
if 255<x{goto d
}
y=x
e: *_u8(a,uint32(j))=uint8(y)
z=4
A=1
B=w-A
if B!=0{w=B
i=i+z
j=j+A
k=k+z
goto c
}
a:return
b:if b<=0{goto a
}
n=0
if b!=1{goto f
}
h=n
g:O=int64(*_u32(a,uint32(l0)+16))
P=int64(*_u32(a,uint32(d+h<<2)))
t=base.I32_wrap_i64(int64(uint64(O*P+2147483648)>>32))
if 255<t{goto h
}
u=t
i: *_u8(a,uint32(h+e))=uint8(u)
return
f:f=n
c=d
j:o=f+e
J=int64(*_u32(a,uint32(l0)+16))
K=int64(*_u32(a,uint32(c)))
p=base.I32_wrap_i64(int64(uint64(J*K+2147483648)>>32))
if 255<p{goto k
}
q=p
l: *_u8(a,uint32(o))=uint8(q)
L=int64(*_u32(a,uint32(l0)+16))
N=int64(*_u32(a,uint32(c+4)))
r=base.I32_wrap_i64(int64(uint64(L*N+2147483648)>>32))
if 255<r{goto m
}
s=r
n: *_u8(a,uint32(o+1))=uint8(s)
g=f+2
if b&2147483646!=g{f=g
c=c+8
goto j
}
if b&1==0{goto a
}
h=g
goto g
k:q= -1
goto l
m:s= -1
goto n
h:u= -1
goto i
d:y= -1
goto e
}
func Fn29969(m*base.Module,l0 int32){a:=m.M
var F,G,b,e,f,H,I,l,J,n,g,d,h,K,o,p int32
var q,r,s,t,u,i,c,v,w,x,y,z,A,j,k,B int32
var C,D int32
var L,N,E,O,P,Q,R,S,T int64
F= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(l0)+52)
b=F*G
e= *_i32(a,uint32(l0)+76)
f= *_i32(a,uint32(l0)+68)
H= *_i32(a,uint32(l0)+24)
I= *_i32(a,uint32(l0)+16)
l=H*I
if l!=0{goto b
}
if b<=0{goto a
}
u=0
if b!=1{goto c
}
k=u
d:S=int64(*_u32(a,uint32(l0)+20))
B=e+k<<2
T=int64(*_u32(a,uint32(B)))
C=base.I32_wrap_i64(int64(uint64(S*T+2147483648)>>32))
if 255<C{goto e
}
D=C
f: *_u8(a,uint32(k+f))=uint8(D)
*_i32(a,uint32(B))=0
a:return
b:if b<=0{goto a
}
J= *_i32(a,uint32(l0)+80)
n=b
g=J
d=e
h=f
g:L=int64(*_u32(a,uint32(l0)+20))
K= *_i32(a,uint32(d))
N=int64(*_u32(a,uint32(g)))
E=32
o=base.I32_wrap_i64(int64(uint64(N*base.I64_extend_i32_u(0-l))>>(uint(E)%64)))
p=base.I32_wrap_i64(int64(uint64(L*base.I64_extend_i32_u(K-o)+2147483648)>>(uint(E)%64)))
if 255<p{goto h
}
q=p
i: *_u8(a,uint32(h))=uint8(q)
*_i32(a,uint32(d))=o
r=4
s=1
t=n-s
if t!=0{n=t
g=g+r
d=d+r
h=h+s
goto g
}
goto a
h:q= -1
goto i
c:i=u
c=e
j:v=i+f
O=int64(*_u32(a,uint32(l0)+20))
P=int64(*_u32(a,uint32(c)))
w=base.I32_wrap_i64(int64(uint64(O*P+2147483648)>>32))
if 255<w{goto k
}
x=w
l: *_u8(a,uint32(v))=uint8(x)
*_i32(a,uint32(c))=0
Q=int64(*_u32(a,uint32(l0)+20))
y=c+4
R=int64(*_u32(a,uint32(y)))
z=base.I32_wrap_i64(int64(uint64(Q*R+2147483648)>>32))
if 255<z{goto m
}
A=z
n: *_u8(a,uint32(v+1))=uint8(A)
*_i32(a,uint32(y))=0
j=i+2
if b&2147483646!=j{i=j
c=c+8
goto j
}
if b&1==0{goto a
}
k=j
goto d
k:x= -1
goto l
m:A= -1
goto n
e:D= -1
goto f
}
func Fn30059(m*base.Module,l0 int32)int32{a:=m.M
var s,f,b,t,i,u,j,g,c,v,w,k,x,y,z,d int32
var A,l,B,n,C,D,o,E,F,h,G,H,I,p,J,q int32
var r int32
var K,e int64
s= *_i32(a,uint32(l0))
f=s+1
*_i32(a,uint32(l0))=f
b= *_i32(a,uint32(l0)+24)
t= *_i32(a,uint32(b)+40)
if t==f{i=0
*_i32(a,uint32(l0))=i
u= *_i32(a,uint32(b)+uint32(_consts[201]))
*_i32(a,uint32(l0)+40)=u
K= *_i64(a,uint32(b)+uint32(_consts[202]))
*_i64(a,uint32(l0)+320)=K
j= *_i32(a,uint32(l0)+4)
g=1
c=j+g
*_i32(a,uint32(l0)+4)=c
v= *_i32(a,uint32(b)+uint32(_consts[203]))
w= *_i32(a,uint32(b)+48)
k=2
*_i32(a,uint32(l0)+36)=v+c*w<<(uint(k)%32)
x= *_i32(a,uint32(b)+uint32(_consts[204]))
*_i32(a,uint32(l0)+28)=x+c*f<<(uint(k)%32)
y= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l0)+32)=b+(y-g)&c<<5+88
z= *_i32(a,uint32(l0)+316)
if i<=j{d= -127
}else{d=127
}
*_u8(a,uint32(z-g))=uint8(d)
A= *_i32(a,uint32(l0)+312)
l=1
*_u8(a,uint32(A-l))=uint8(d)
B= *_i32(a,uint32(l0)+308)
*_u8(a,uint32(B-l))=uint8(d)
n= *_i32(a,uint32(l0)+308)
e= -9114861777597660799
*_i64(a,uint32(n)+8)=e
*_i64(a,uint32(n))=e
C= *_i32(a,uint32(l0)+312)
*_i64(a,uint32(C))=e
D= *_i32(a,uint32(l0)+316)
*_i64(a,uint32(D))=e
o=0
*_i32(a,uint32(l0)+160)=o
E= *_i32(a,uint32(l0)+304)
if E==o{}else{*_i32(a,uint32(l0)+300)=0
}
}else{F= *_i32(a,uint32(l0)+36)
h=4
*_i32(a,uint32(l0)+36)=F+h
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=G+h
H= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=H+h
I= *_i32(a,uint32(l0)+320)
p=16
*_i32(a,uint32(l0)+320)=I+p
J= *_i32(a,uint32(l0)+324)
*_i32(a,uint32(l0)+324)=J+p
}
q= *_i32(a,uint32(l0)+288)
r=1
*_i32(a,uint32(l0)+288)=q-r
return base.B2i32(r<q)
}
func Fn30151(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,H,I,f,i,j,q,c,J,K,L,g,h,r,k,s int32
var t,u,l,v,w int32
var N,d,x,b,y,z,A,B,C,n,D,O,o,e,E,F int64
var G int64
p=0
if l1<=p{goto b
}
N= *_i64(a,uint32(l0))
H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(l0)+8)
f=H
d=N
i=I
j=l1+1
q=p
c:if 0<=f{g=f
e=d
goto a
}
c= *_i32(a,uint32(l0)+16)
J= *_i32(a,uint32(l0)+24)
if uint32(c)<uint32(J){goto d
}
K= *_i32(a,uint32(l0)+20)
if uint32(c)<uint32(K){goto e
}
L= *_i32(a,uint32(l0)+28)
if L!=0{goto f
}
*_i32(a,uint32(l0)+28)=1
o=d<<8
g: *_i64(a,uint32(l0))=o
g=f+8
e=o
a:h=int32(uint32(i)>>1)&16777215
E=base.I64_extend_i32_u(g)
r=base.I32_wrap_i64(int64(uint64(e)>>(uint(E)%64)))
if uint32(h)<uint32(r){goto h
}
G=e
k=h+1
i:s=int32(int64(base.B2i32(uint32(h)<uint32(r))<<(uint(j-2)%32))|int64(q))
t=base.I32_clz(k)^24
u=g-t
l=1
v=k<<(uint(t)%32)-l
w=j-l
if uint32(l)<uint32(w){f=u
d=G
i=v
j=w
q=s
goto c
}
*_i32(a,uint32(l0)+12)=u
*_i32(a,uint32(l0)+8)=v
return s
b:return 0
d: *_i32(a,uint32(l0)+16)=c+7
x=56
b= *_i64(a,uint32(c))
y=65280
z=40
A=16711680
B=24
C=4278190080
n=8
D=d<<(uint(x)%64)|int64(uint64(b<<(uint(x)%64)|b&y<<(uint(z)%64)|(b&A<<(uint(B)%64)|b&C<<(uint(n)%64))|(int64(uint64(b)>>(uint(z)%64))&y|(int64(uint64(b)>>(uint(n)%64))&C|int64(uint64(b)>>(uint(B)%64))&A)))>>(uint(n)%64))
*_i64(a,uint32(l0))=D
g=f+56
e=D
goto a
e: *_i32(a,uint32(l0)+16)=c+1
O=int64(*_u8(a,uint32(c)))
o=O|d<<8
goto g
f:g=0
e=d
goto a
h:F=e-base.I64_extend_i32_u(h+1)<<(uint(E)%64)
*_i64(a,uint32(l0))=F
G=F
k=i-h
goto i
}
func Fn30331(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,p,q,b,r,s,d,e,f,t,u,c,v,w,x,y int32
var g,z,A,B,C,h,D,E,i,F,G,H,I,J,K,L int32
var N,O,j,P,Q,k,R,l,S,n,T int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
b= *_i32(a,uint32(l0)+336)
r= *_i32(a,uint32(b)+16)
s= *_i32(a,uint32(l0)+240)
if uint32(s)<=uint32(r){goto a
}
d=b+32
e=b+20
f= *_i32(a,uint32(b)+20)
t= *_i32(a,uint32(l0)+332)
u= *_i32(a,uint32(t)+20)
if u!=0{goto e
}
c=8
f:if uint32(f)<uint32(c){goto g
}
g=f
h:if g!=c{goto a
}
z= *_i32(a,uint32(l0)+344)
A= *_i32(a,uint32(z)+4)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l0,d)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
h= *_i32(a,uint32(b)+24)
if B==0{goto i
}
if h!=0{goto j
}
k: *_i32(a,uint32(b)+20)=0
E= *_i32(a,uint32(b)+16)
i=E+1
*_i32(a,uint32(b)+16)=i
F= *_i32(a,uint32(l0)+240)
if uint32(F)<=uint32(i){goto a
}
l:G= *_i32(a,uint32(l0)+340)
H= *_i32(a,uint32(G)+4)
m.T0[H].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,d,e,c)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(e))
if J!=c{goto a
}
K= *_i32(a,uint32(l0)+344)
L= *_i32(a,uint32(K)+4)
N=m.T0[L].(func(*base.Module,int32,int32)int32)(m,l0,d)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
j= *_i32(a,uint32(b)+24)
if N==0{goto m
}
if j!=0{goto n
}
o: *_i32(a,uint32(b)+20)=0
Q= *_i32(a,uint32(b)+16)
k=Q+1
*_i32(a,uint32(b)+16)=k
R= *_i32(a,uint32(l0)+240)
if uint32(k)<uint32(R){goto l
}
a:T=m.G0
m.G0=T+32
return
d:base.Wasm_trap_unreachable()
for{}
e:c=1
goto f
g:v= *_i32(a,uint32(l0)+340)
w= *_i32(a,uint32(v)+4)
m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,d,e,c)
a=m.M
x=m.ExcPending
if x==0{y= *_i32(a,uint32(e))
g=y
goto h
}
b:return
c:if l==0{goto a
}
S= *_i32(a,uint32(l2))
n=1
*_i32(a,uint32(l2))=S-n
*_i32(a,uint32(b)+24)=n
goto a
i:l=base.B2i32(h==0)
goto c
j:D= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=D+1
*_i32(a,uint32(b)+24)=0
goto k
m:l=base.B2i32(j==0)
goto c
n:P= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=P+1
*_i32(a,uint32(b)+24)=0
goto o
}
func Fn30333(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,p,q,b,r,s,d,e,f,t,u,c,v,w,x,y int32
var g,z,A,B,C,h,D,E,i,F,G,H,I,J,K,L int32
var N,O,j,P,Q,k,R,l,S,n,T int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
b= *_i32(a,uint32(l0)+336)
r= *_i32(a,uint32(b)+16)
s= *_i32(a,uint32(l0)+240)
if uint32(s)<=uint32(r){goto a
}
d=b+32
e=b+20
f= *_i32(a,uint32(b)+20)
t= *_i32(a,uint32(l0)+332)
u= *_i32(a,uint32(t)+20)
if u!=0{goto e
}
c=8
f:if uint32(f)<uint32(c){goto g
}
g=f
h:if g!=c{goto a
}
z= *_i32(a,uint32(l0)+344)
A= *_i32(a,uint32(z)+8)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l0,d)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
h= *_i32(a,uint32(b)+24)
if B==0{goto i
}
if h!=0{goto j
}
k: *_i32(a,uint32(b)+20)=0
E= *_i32(a,uint32(b)+16)
i=E+1
*_i32(a,uint32(b)+16)=i
F= *_i32(a,uint32(l0)+240)
if uint32(F)<=uint32(i){goto a
}
l:G= *_i32(a,uint32(l0)+340)
H= *_i32(a,uint32(G)+8)
m.T0[H].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,d,e,c)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(e))
if J!=c{goto a
}
K= *_i32(a,uint32(l0)+344)
L= *_i32(a,uint32(K)+8)
N=m.T0[L].(func(*base.Module,int32,int32)int32)(m,l0,d)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
j= *_i32(a,uint32(b)+24)
if N==0{goto m
}
if j!=0{goto n
}
o: *_i32(a,uint32(b)+20)=0
Q= *_i32(a,uint32(b)+16)
k=Q+1
*_i32(a,uint32(b)+16)=k
R= *_i32(a,uint32(l0)+240)
if uint32(k)<uint32(R){goto l
}
a:T=m.G0
m.G0=T+32
return
d:base.Wasm_trap_unreachable()
for{}
e:c=1
goto f
g:v= *_i32(a,uint32(l0)+340)
w= *_i32(a,uint32(v)+8)
m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,d,e,c)
a=m.M
x=m.ExcPending
if x==0{y= *_i32(a,uint32(e))
g=y
goto h
}
b:return
c:if l==0{goto a
}
S= *_i32(a,uint32(l2))
n=1
*_i32(a,uint32(l2))=S-n
*_i32(a,uint32(b)+24)=n
goto a
i:l=base.B2i32(h==0)
goto c
j:D= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=D+1
*_i32(a,uint32(b)+24)=0
goto k
m:l=base.B2i32(j==0)
goto c
n:P= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=P+1
*_i32(a,uint32(b)+24)=0
goto o
}
func Fn30335(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,p,q,b,r,s,d,e,f,t,u,c,v,w,x,y int32
var g,z,A,B,C,h,D,E,i,F,G,H,I,J,K,L int32
var N,O,j,P,Q,k,R,l,S,n,T int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
b= *_i32(a,uint32(l0)+336)
r= *_i32(a,uint32(b)+16)
s= *_i32(a,uint32(l0)+240)
if uint32(s)<=uint32(r){goto a
}
d=b+32
e=b+20
f= *_i32(a,uint32(b)+20)
t= *_i32(a,uint32(l0)+332)
u= *_i32(a,uint32(t)+20)
if u!=0{goto e
}
c=8
f:if uint32(f)<uint32(c){goto g
}
g=f
h:if g!=c{goto a
}
z= *_i32(a,uint32(l0)+344)
A= *_i32(a,uint32(z)+12)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l0,d)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
h= *_i32(a,uint32(b)+24)
if B==0{goto i
}
if h!=0{goto j
}
k: *_i32(a,uint32(b)+20)=0
E= *_i32(a,uint32(b)+16)
i=E+1
*_i32(a,uint32(b)+16)=i
F= *_i32(a,uint32(l0)+240)
if uint32(F)<=uint32(i){goto a
}
l:G= *_i32(a,uint32(l0)+340)
H= *_i32(a,uint32(G)+12)
m.T0[H].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,d,e,c)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(e))
if J!=c{goto a
}
K= *_i32(a,uint32(l0)+344)
L= *_i32(a,uint32(K)+12)
N=m.T0[L].(func(*base.Module,int32,int32)int32)(m,l0,d)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
j= *_i32(a,uint32(b)+24)
if N==0{goto m
}
if j!=0{goto n
}
o: *_i32(a,uint32(b)+20)=0
Q= *_i32(a,uint32(b)+16)
k=Q+1
*_i32(a,uint32(b)+16)=k
R= *_i32(a,uint32(l0)+240)
if uint32(k)<uint32(R){goto l
}
a:T=m.G0
m.G0=T+32
return
d:base.Wasm_trap_unreachable()
for{}
e:c=1
goto f
g:v= *_i32(a,uint32(l0)+340)
w= *_i32(a,uint32(v)+12)
m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,d,e,c)
a=m.M
x=m.ExcPending
if x==0{y= *_i32(a,uint32(e))
g=y
goto h
}
b:return
c:if l==0{goto a
}
S= *_i32(a,uint32(l2))
n=1
*_i32(a,uint32(l2))=S-n
*_i32(a,uint32(b)+24)=n
goto a
i:l=base.B2i32(h==0)
goto c
j:D= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=D+1
*_i32(a,uint32(b)+24)=0
goto k
m:l=base.B2i32(j==0)
goto c
n:P= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=P+1
*_i32(a,uint32(b)+24)=0
goto o
}
func Fn30337(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,A,B,f,C,D,b,g,h,E,F,i,G,H,I int32
var j,J,K,c,k,l,L,n,N,O,P,o,Q,R,d,p int32
var q,r,S,T,s,U,V,W,t,X,Y,e,u,v,Z,w int32
var aa,ab,ac,x,ad,ae,af int32
y=l1
z=m.G0
A=m.G4
if z-A<65536{goto f
}
B=m.G0
m.G0=B-32
if 65534<=uint32(l2){goto g
}
h:b= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(b))
h=1
*_i32(a,uint32(b))=g+h
E=255
*_u8(a,uint32(g))=uint8(E)
F= *_i32(a,uint32(b)+4)
i=F-h
*_i32(a,uint32(b)+4)=i
if i!=0{goto b
}
G= *_i32(a,uint32(b)+12)
H=m.T0[G].(func(*base.Module,int32)int32)(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto b
}
j= *_i32(a,uint32(l0))
*_i32(a,uint32(j)+20)=24
J= *_i32(a,uint32(j))
m.T0[J].(func(*base.Module,int32))(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:c= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(c))
l=1
*_i32(a,uint32(c))=k+l
*_u8(a,uint32(k))=uint8(y)
L= *_i32(a,uint32(c)+4)
n=L-l
*_i32(a,uint32(c)+4)=n
if n!=0{goto c
}
N= *_i32(a,uint32(c)+12)
O=m.T0[N].(func(*base.Module,int32)int32)(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto c
}
o= *_i32(a,uint32(l0))
*_i32(a,uint32(o)+20)=24
Q= *_i32(a,uint32(o))
m.T0[Q].(func(*base.Module,int32))(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c:d= *_i32(a,uint32(l0)+24)
p= *_i32(a,uint32(d))
q=1
*_i32(a,uint32(d))=p+q
r=l2+2
S=int32(uint32(r)>>8)
*_u8(a,uint32(p))=uint8(S)
T= *_i32(a,uint32(d)+4)
s=T-q
*_i32(a,uint32(d)+4)=s
if s!=0{goto d
}
U= *_i32(a,uint32(d)+12)
V=m.T0[U].(func(*base.Module,int32)int32)(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto d
}
t= *_i32(a,uint32(l0))
*_i32(a,uint32(t)+20)=24
X= *_i32(a,uint32(t))
m.T0[X].(func(*base.Module,int32))(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d:e= *_i32(a,uint32(l0)+24)
u= *_i32(a,uint32(e))
v=1
*_i32(a,uint32(e))=u+v
*_u8(a,uint32(u))=uint8(r)
Z= *_i32(a,uint32(e)+4)
w=Z-v
*_i32(a,uint32(e)+4)=w
if w!=0{goto e
}
aa= *_i32(a,uint32(e)+12)
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto e
}
x= *_i32(a,uint32(l0))
*_i32(a,uint32(x)+20)=24
ad= *_i32(a,uint32(x))
m.T0[ad].(func(*base.Module,int32))(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e:af=m.G0
m.G0=af+32
return
f:base.Wasm_trap_unreachable()
for{}
g:f= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+20)=11
C= *_i32(a,uint32(f))
m.T0[C].(func(*base.Module,int32))(m,l0)
a=m.M
D=m.ExcPending
if D==0{goto h
}
a:return
}
func Fn30771(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,l,n,o,b,p,f,z,h,A,c,B,d,C int32
var D,e,E,q,r,F,k,s,t,G,H,u,v,I,J,K int32
var L,i,g,N int32
var j int64
w=m.G0
x=m.G4
if w-x<65536{goto g
}
y=m.G0
m.G0=y-32
if l0==0{goto h
}
l=6
if l1==0{i=l
goto c
}
n= *_i32(a,uint32(l0)+96)
if n==0{goto i
}
o=0
*_i32(a,uint32(l1))=o
b= *_i32(a,uint32(l0)+100)
p= *_i32(a,uint32(n)+12)
f= *_i32(a,uint32(p)+40)
if f<=o{goto j
}
z= *_i32(a,uint32(b)+4)
h=m.T0[z].(func(*base.Module,int32,int32)int32)(m,b,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if h==0{goto k
}
if f==0{c=h
goto d
}
base.MemoryFill(m,h,int32(0),f)
c=h
d:B= *_i32(a,uint32(b)+4)
d=m.T0[B].(func(*base.Module,int32,int32)int32)(m,b,12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if d!=0{goto l
}
s=64
if c==0{i=s
goto c
}
u=s
m:v= *_i32(a,uint32(c)+40)
if v!=0{goto n
}
e: *_i32(a,uint32(c)+40)=0
K= *_i32(a,uint32(b)+8)
m.T0[K].(func(*base.Module,int32,int32))(m,b,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=u
c:g=i
b:N=m.G0
m.G0=N+32
return g
g:base.Wasm_trap_unreachable()
for{}
h:g=35
goto b
i:g=34
goto b
j:if f==0{c=0
goto d
}
i=l
goto c
a:return 0
k:g=64
goto b
f:G= *_i32(a,uint32(b)+8)
m.T0[G].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
u=t
goto m
l: *_i32(a,uint32(c))=l0
D= *_i32(a,uint32(b)+4)
e=m.T0[D].(func(*base.Module,int32,int32)int32)(m,b,36)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if e==0{goto o
}
*_i32(a,uint32(e)+32)=0
j=0
*_i64(a,uint32(e)+24)=j
*_i64(a,uint32(e)+16)=j
*_i64(a,uint32(e)+8)=j
*_i64(a,uint32(e))=j
*_i32(a,uint32(c)+40)=e
q= *_i32(a,uint32(p)+56)
if q!=0{goto p
}
q: *_i32(a,uint32(d)+8)=c
*_i32(a,uint32(l1))=c
*_i32(a,uint32(d)+4)=0
k= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(d))=k
if k!=0{goto r
}
*_i32(a,uint32(l0)+108)=d
s: *_i32(a,uint32(l0)+112)=d
g=0
goto b
o:t=64
goto f
p:r=m.T0[q].(func(*base.Module,int32)int32)(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if r!=0{t=r
goto f
}
goto q
r: *_i32(a,uint32(k)+4)=d
goto s
n:I= *_i32(a,uint32(b)+8)
m.T0[I].(func(*base.Module,int32,int32))(m,b,v)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto e
goto e
}
func Fn30797(m*base.Module,l0 int32)int32{e:=m.M
var b,r,c,f,s,t,d,u,v,j,w,x,a,k,l,y int32
var z,p,n,o,A,g,q,h,i,J,B,C,D,E,F,G int32
var K,H,I int32
b= *(*int32)(unsafe.Add(e,uint32(l0)+4))
r=b>>31
c=b^r-r
f= *(*int32)(unsafe.Add(e,uint32(l0)))
if f==0{if b==0{return 0
}
if b<0{s= -65536
}else{s=65536
}
*(*int32)(unsafe.Add(e,uint32(l0)+4))=s
return c
}
t=f>>31
d=f^t-t
if b==0{if f<0{u= -65536
}else{u=65536
}
*(*int32)(unsafe.Add(e,uint32(l0)))=u
return d
}
v=1
if uint32(c)<uint32(d){j=int32(uint32(c)>>(uint(v)%32))+d
}else{j=c+int32(uint32(d)>>(uint(v)%32))
}
w=base.I32_clz(j)
if uint32(j)<uint32(int32(base.Ui32(int32(-1431655766))>>(uint(w)%32))){x= -15
}else{x= -16
}
a=x+w
if 0<a{k=d<<(uint(a)%32)
l=c<<(uint(a)%32)
y=1
if uint32(l)<uint32(k){z=int32(int64(k)+int64(int32(uint32(l)>>(uint(y)%32))))
}else{z=int32(int64(int32(uint32(k)>>(uint(y)%32)))+int64(l))
}
n=k
o=l
A=z
}else{p=0-a
n=int32(uint32(d)>>(uint(p)%32))
o=int32(uint32(c)>>(uint(p)%32))
A=int32(uint32(j)>>(uint(p)%32))
}
g=65536-A
for{q=16
h=g*n>>(uint(q)%32)+n
i=g*o>>(uint(q)%32)+o
J=base.I32_div_s(h*h+i*i,int32(-512))
B=(g>>8+256)*J
if 65535<B{g=int32(uint32(B)>>(uint(q)%32))+g
continue
}
break
break
}
C=0
if b<C{D=C-i
}else{D=i
}
*(*int32)(unsafe.Add(e,uint32(l0)+4))=D
E=0
if f<E{F=E-h
}else{F=h
}
*(*int32)(unsafe.Add(e,uint32(l0)))=F
G=65536
K=base.I32_div_s(n*h+o*i,G)
H=K+G
if 0<a{I=1
return int32(uint32(int32(int64(H)+int64(I<<(uint(a-I)%32))))>>(uint(a)%32))
}
return H<<(uint(0-a)%32)
}
func Fn30867(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,c,E,k,l,n,F,o,G,H,I,d,p,q,e,r int32
var f,J,s,t,h,u,K,L,N,v,w,x,O,y,P,Q int32
var R,z,g,A,i,B,S,C,T,U,D,b int32
j=l1
if l0==0{goto e
}
c=6
E=int32(*_u8(a,uint32(l0)+9))
if E&1==0{b=c
goto a
}
k= *_i32(a,uint32(l0)+128)
l= *_i32(a,uint32(k)+32)
switch l+2{case 0:b=c
goto a
default:e=l
case 2:goto f
}
g:if e==0{b=c
goto a
}
r= *_i32(a,uint32(e)+28)
if r==0{b=c
goto a
}
f=m.T0[r].(func(*base.Module,int32,int32)int32)(m,l0,j)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
s=1
if uint32(s)<uint32(f+s){b=f
goto a
}
*_u16(a,uint32(l0+6))=uint16(j)
t= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=t& -32769
h= *_i32(a,uint32(e)+44)
if h!=0{goto h
}
if f!= -1{goto d
}
return 0
e:return 35
a:return b
f:n= *_i32(a,uint32(l0)+96)
F= *_i32(a,uint32(n))
o= *_i32(a,uint32(F)+32)
if o==0{goto i
}
G=m.T0[o].(func(*base.Module,int32,int32)int32)(m,n,8551796)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(l0)+128)
d=G
p=I
j:if d!=0{goto k
}
q= -2
l: *_i32(a,uint32(p)+32)=q
e=d
goto g
i:d=0
p=k
goto j
b:return 0
k:q=d
goto l
d:N=int32(*_u8(a,uint32(l0)+9))
if N&1==0{goto c
}
v= *_i32(a,uint32(l0)+128)
w= *_i32(a,uint32(v)+36)
switch w+2{case 0:goto c
default:i=w
case 2:goto m
}
n:if i==0{goto c
}
B= *_i32(a,uint32(i)+28)
if B==0{goto c
}
m.T0[B].(func(*base.Module,int32))(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
c:C= *_i32(a,uint32(l0)+120)
if C==0{goto o
}
T= *_i32(a,uint32(l0)+116)
m.T0[C].(func(*base.Module,int32))(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
D=0
*_i32(a,uint32(l0)+116)=D
b=D
goto a
p:m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
goto d
h:if f!= -1{goto p
}
u=0
if t&32768==u{b=u
goto a
}
m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
return 0
m:x= *_i32(a,uint32(l0)+96)
O= *_i32(a,uint32(x))
y= *_i32(a,uint32(O)+32)
if y==0{goto q
}
P=m.T0[y].(func(*base.Module,int32,int32)int32)(m,x,8563942)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
R= *_i32(a,uint32(l0)+128)
z=R
g=P
r:if g!=0{goto s
}
A= -2
t: *_i32(a,uint32(z)+36)=A
i=g
goto n
q:z=v
g=0
goto r
s:A=g
goto t
o:return 0
}
func Fn31693(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,F,G,b,H,I,J,K,o,p,L,N,O,P,Q,q int32
var R,r,d,c,f,s,g,h,i,j,t,k,u,l,v,w int32
var x,y,e,z,A,B,C,S,D,n,T,U,V int32
E=m.G0
F=m.G4
if E-F<65536{goto b
}
G=m.G0
b=G-16
m.G0=b
*_i32(a,uint32(b)+8)=l1
H= *_i32(a,uint32(l0))
I= *_i32(a,uint32(H)+136)
J=m.T0[I].(func(*base.Module,int32)int32)(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
o=0-J
p=l1+o
*_i32(a,uint32(b+8))=p
if base.B2i32(o<0)^base.B2i32(p<l1)==0{goto c
}
d:m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c:L= *_i32(a,uint32(b)+8)
N=int32(*_u8(a,uint32(l0)+140))
if N&8!=0{goto e
}
f: *_i32(a,uint32(l0)+80)=L
q=int32(*_u8(a,uint32(l0)+124))
if q==127{goto g
}
n=q
h: *_u8(a,uint32(l0)+119)=uint8(n)
T=n+1
*_u8(a,uint32(l0)+124)=uint8(T)
U=int32(*_u8(a,uint32(l0)+140))
V=U&244
*_u8(a,uint32(l0)+140)=uint8(V)
goto d
e: *_i32(a,uint32(b)+12)=0
O= *_i32(a,uint32(l0))
P= *_i32(a,uint32(O)+128)
m.T0[P].(func(*base.Module,int32,int32))(m,l0,b+12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto f
g:R=1
*_u8(a,uint32(l0)+124)=uint8(R)
r=0
i:d=int32(*_i8(a,uint32(l0)+124))
c=0
f=127
s= -1
j:g=l0+c
h=int32(*_i8(a,uint32(g+102)))
i=int32(*_i8(a,uint32(g+101)))
j=int32(*_i8(a,uint32(g+100)))
t=base.B2i32(d<j)&base.B2i32(j<f)
if t!=0{goto k
}
k=f
l:u=base.B2i32(d<i)&base.B2i32(i<k)
if u!=0{goto m
}
l=k
n:v=base.B2i32(d<h)&base.B2i32(h<l)
if v!=0{goto o
}
w=l
p:if t!=0{goto q
}
x=s
r:if u!=0{goto s
}
y=x
t:if v!=0{goto u
}
e=y
v:z=c+3
if z!=24{c=z
f=w
s=e
goto j
}
if e<0{D=d
goto w
}
A=1
B=d+A
*_u8(a,uint32(l0)+124)=uint8(B)
*_u8(a,uint32(e+(l0+100)))=uint8(B)
C=r+A
if C!=24{r=C
goto i
}
S=int32(*_u8(a,uint32(l0)+124))
D=S
w:n=D+1
goto h
k:k=j
goto l
m:l=i
goto n
o:w=h
goto p
q:x=c
goto r
s:y=c+1
goto t
u:e=c+2
goto v
}
func Fn32435(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,r,s,g,h,i,j,t,u,c,v,e,w,k,l,x int32
var n,y,z,A,B,d,C,f,D,o,p,E,q,F int32
var G,H int64
b=l1
if b==0{goto c
}
g= *_i32(a,uint32(l0)+8)
if 0<g{goto d
}
i=l2
e:j=i+1
Fn32436(m,l0,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u8(a,uint32(l0)+56))
if u==1{goto f
}
G= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=base.I64_extend_i32_s(b)|G&-16
g:if l3!=0{z= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=z+j
return
}
b:return
c:if l3==0{goto b
}
r= *_i32(a,uint32(l0)+12)
if r==0{goto b
}
s= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=l2+s+1
return
h:Fn32436(m,l0,h+1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=int32(*_u8(a,uint32(l0)+56))
if B==1{goto i
}
H= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=base.I64_extend_i32_s(b)|H&-16
goto b
d:h=l2+g
if l3==0{goto h
}
*_i32(a,uint32(l0)+8)=0
i=h
goto e
a:return
f:c= *_i32(a,uint32(l0)+52)
if 0<c{goto j
}
e=Fn34278(m,2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k= *_i32(a,uint32(l0)+48)
if c!=0{goto k
}
l:l=1-c
if l!=0{goto m
}
n:Fn34280(m,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+52)=2
*_i32(a,uint32(l0)+48)=e
n=e
o:y=1
*_u8(a,uint32(l0)+56)=uint8(y)
*_u8(a,uint32(n))=uint8(b)
goto g
j:v= *_i32(a,uint32(l0)+48)
n=v
goto o
k:base.MemoryCopy(m,e,k,c)
goto l
m:base.MemoryFill(m,e+c,int32(0),l)
goto n
i:d= *_i32(a,uint32(l0)+52)
if 0<d{goto p
}
f=Fn34278(m,2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
o= *_i32(a,uint32(l0)+48)
if d!=0{goto q
}
r:p=1-d
if p!=0{goto s
}
t:Fn34280(m,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+52)=2
*_i32(a,uint32(l0)+48)=f
q=f
u:F=1
*_u8(a,uint32(l0)+56)=uint8(F)
*_u8(a,uint32(q))=uint8(b)
return
p:C= *_i32(a,uint32(l0)+48)
q=C
goto u
q:base.MemoryCopy(m,f,o,d)
goto r
s:base.MemoryFill(m,f+d,int32(0),p)
goto t
}
func Fn32449(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,c,p,d,q,g,b,r,s,h,t,u,v,w,i,j int32
var x,k,y,l,z,n,A,B,C,D,E int32
var e,o,F,G,H,I int64
_=C
f=0
*_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=2
c=l0+16
p=17
*_u8(a,uint32(c)+10)=uint8(p)
*_u16(a,uint32(c)+8)=uint16(f)
*_i32(a,uint32(c)+4)=f
*_i32(a,uint32(c))=25849780
d=l0+28
q=17
*_u8(a,uint32(d)+10)=uint8(q)
g=0
*_u16(a,uint32(d)+8)=uint16(g)
*_i32(a,uint32(d)+4)=g
*_i32(a,uint32(d))=25849780
b=0
*_u8(a,uint32(l0)+108)=uint8(b)
*_i32(a,uint32(l0)+88)= -2
r=65533
*_u16(a,uint32(l0)+76)=uint16(r)
*_i32(a,uint32(l0)+72)=4
*_i32(a,uint32(l0)+64)=b
*_i32(a,uint32(l0)+40)=b
e=0
*_i64(a,uint32(l0)+168)=e
*_u16(a,uint32(l0)+164)=uint16(b)
*_i64(a,uint32(l0)+156)=e
*_i32(a,uint32(l0)+132)=2
*_u8(a,uint32(l0)+128)=uint8(b)
*_i64(a,uint32(l0)+120)=38654705671
*_i64(a,uint32(l0)+112)=e
s=65535
*_u16(a,uint32(l0)+100)=uint16(s)
*_i64(a,uint32(l0)+136)=e
*_i64(a,uint32(l0)+144)=e
*_u16(a,uint32(l0)+152)=uint16(b)
*_i64(a,uint32(l0)+176)=12884901888
h=Fn34399(m,l0+184)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
o=0
*_i64(a,uint32(l0)+232)=o
*_i64(a,uint32(l0)+224)=o
F= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l0)+4)=F
u= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=u
Fn32292(m,c,l1+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn32292(m,d,l1+28)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=40
base.MemoryCopy(m,l0+i,l1+i,int32(69))
j=112
Fn32716(m,l0+j,l1+j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
G= *_i64(a,uint32(l1)+128)
*_i64(a,uint32(l0)+128)=G
H= *_i64(a,uint32(l1)+120)
*_i64(a,uint32(l0)+120)=H
k=136
Fn32606(m,l0+k,l1+k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=148
Fn32723(m,l0+l,l1+l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
n=160
Fn32723(m,l0+n,l1+n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l1)+180)
*_i32(a,uint32(l0)+180)=B
I= *_i64(a,uint32(l1)+172)
*_i64(a,uint32(l0)+172)=I
C=Fn34405(m,h,l1+184)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn34404(m,h,l2)
a=m.M
E=m.ExcPending
if E==0{return
}
a:return
}
func Fn33235(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,x,c,l,n,b,f,g,h,i,o,p,q,j,r,d int32
var y,z,A,B,k,C,s,t int32
var u,D,E,v,F,w,G,H int64
e=0
u=0
x= *_i32(a,uint32(l3))
if x<=e{goto c
}
t=e
d:return t
a:return l2<<8|b<<13|198
c:c= *_i32(a,uint32(l0)+44)
if l2<=c{goto e
}
f:if c<=524287{goto g
}
*_i32(a,uint32(l3))=15
return 0
h: *_i32(a,uint32(l3))=15
t=0
goto d
e:D= *_i64(a,uint32(l1))
l=8
n= *_i32(a,uint32(l0)+56)
b=e
f=n+l
i:if b<c{goto j
}
v=u
k:if v!=D{goto b
}
if 524287<uint32(b){goto h
}
if l2==1{goto a
}
g=1
h=l1+l
i=f
l:if g+b<c{goto m
}
w=u
n:G= *_i64(a,uint32(h))
if w!=G{goto b
}
o=8
p=g+1
if p!=l2{g=p
h=h+o
i=i+o
goto l
}
goto a
b:q=b+1
if q!=c-l2+1{b=q
f=f+8
goto i
}
goto f
j:E= *_i64(a,uint32(n+b<<3))
v=E
goto k
m:F= *_i64(a,uint32(i))
w=F
goto n
g:if 0<l2{goto o
}
p:return l2<<8|c<<13|198
o:j=l1
r=l2
q:H= *_i64(a,uint32(j))
d= *_i32(a,uint32(l0)+44)
if-1<=d{goto r
}
s:z=Fn35909(m,l0+40,d+1,l3)
a=m.M
A=m.ExcPending
if A!=0{goto t
}
if z==0{goto u
}
B= *_i32(a,uint32(l0)+44)
k=B
v: *_i32(a,uint32(l0)+44)=k+1
C= *_i32(a,uint32(l0)+56)
*_i64(a,uint32(C+k<<3))=H
u:s=r-1
if s!=0{j=j+8
r=s
goto q
}
goto p
r:y= *_i32(a,uint32(l0)+48)
if d<y{k=d
goto v
}
goto s
t:return 0
}
func Fn33492(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,c,b,q,r,s,f,g,d,t,u,v,h,w,x,y int32
var z,i,A,B,C,D,E,F,G,H,I,J,K,L,N,O int32
var P,Q,R,S,T,U,e,V,W,j,X,k,Y,Z,aa,l int32
var ab,ac,ad,ae,n int32
var o int64
var af float64
_,_,_,_,_=r,y,C,G,K
p=m.G0
c=p-16
m.G0=c
b=Fn31846(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b))=25883752
r=Fn35514(m,b+92,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=2
*_u16(a,uint32(b)+224)=uint16(f)
g=26254004
*_i32(a,uint32(b)+220)=g
*_u16(a,uint32(b)+160)=uint16(f)
*_i32(a,uint32(b)+156)=g
d=Fn34402(m,b+284,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+356)=0
o=0
*_i64(a,uint32(b)+344)=o
*_i64(a,uint32(b)+320)=o
Fn35503(m,b+156)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn35503(m,b+220)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
*_i32(a,uint32(c)+12)=h
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(w)+108)
y=m.T0[x].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,h,1,c+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=1
A= *_i32(a,uint32(b))
B= *_i32(a,uint32(A)+108)
C=m.T0[B].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,i,i,c+12)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b))
F= *_i32(a,uint32(E)+108)
G=m.T0[F].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,2,1,c+12)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b))
J= *_i32(a,uint32(I)+108)
K=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,3,1,c+12)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l3))
if N<=0{goto b
}
c:S=Fn33445(m,d,l3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+320)=S
Fn33489(m,b,d,l3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e= *_i32(a,uint32(b)+76)
if e!=0{goto d
}
e:m.G0=c+16
return b
a:return 0
b:O=Fn33573(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn31670(m,O,d,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+76)=Q
goto c
d:V= *_i32(a,uint32(e))
W= *_i32(a,uint32(V)+208)
j=m.T0[W].(func(*base.Module,int32)int32)(m,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_u8(a,uint32(b)+352)=uint8(j)
if j!=0{goto f
}
*_i64(a,uint32(b)+328)=4503599627370496
n= -1
g: *_i32(a,uint32(b)+340)=n
goto e
f:k= *_i32(a,uint32(b)+76)
Y= *_i32(a,uint32(k))
Z= *_i32(a,uint32(Y)+212)
af=m.T0[Z].(func(*base.Module,int32)float64)(m,k)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_f64(a,uint32(b)+328)=af
l= *_i32(a,uint32(b)+76)
ab= *_i32(a,uint32(l))
ac= *_i32(a,uint32(ab)+216)
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,l)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
n=ad
goto g
}
func Fn33864(m*base.Module,l0 int32,l1 float64)float64{a:=m.M
var e,f,s,l,t,g,h,c,n,i,j,u int32
var o,p,q,v,w,x,y,b,d,z,A,B,C,r,D,E float64
var F,G,k float64
e= *_i32(a,uint32(l0)+144)
f= *_i32(a,uint32(l0)+148)
if e|f!=0{goto c
}
u=int32(*_u8(a,uint32(l0)+184))
if u==1{goto d
}
r=l1
e:D= *_f64(a,uint32(l0)+176)
E= *_f64(a,uint32(l0)+160)
F= *_f64(a,uint32(l0)+152)
G= *_f64(a,uint32(l0)+168)
k=base.F64_sub(base.F64_mul(base.F64_add(r,D),base.F64_div(E,F)),G)
a:return k
c:if f!=0{goto f
}
x= *_f64(a,uint32(l0)+152)
y= *_f64(a,uint32(l0)+160)
b=base.F64_div(base.F64_mul(l1,x),y)
b:if e!=0{goto g
}
B= *_f64(a,uint32(l0)+160)
C= *_f64(a,uint32(l0)+152)
return base.F64_div(base.F64_mul(b,B),C)
f:s=Fn37990(m,f,8469608)
a=m.M
if s!=0{b=l1
goto b
}
if base.F64_lt(l1,float64(0))!=0{goto h
}
o=l1
i:p=base.F64_add(o,float64(0.5))
if base.F64_gt(p,float64(17))!=0{goto j
}
q=p
k:l=base.I32_trunc_sat_f64_s(q)<<3
v= *_f64(a,uint32(l)+uint32(_consts[205]))
w= *_f64(a,uint32(l)+uint32(_consts[206]))
b=base.F64_mul(base.F64_add(v,w),float64(0.5))
goto b
h:o=base.F64_neg(l1)
goto i
j:q=float64(17)
goto k
g:t=Fn37990(m,e,8469608)
a=m.M
if t!=0{k=b
goto a
}
if base.F64_lt(b,float64(0))!=0{goto l
}
d=b
m:if base.F64_ge(d,float64(55.8))!=0{k=float64(17)
goto a
}
g=0
h=18
n:c=int32(uint32(g+h)>>1)
z= *_f64(a,uint32(c<<3)+uint32(_consts[205]))
if base.F64_lt(d,z)==0{goto o
}
i=c
j=g
p:if j<i{g=j
h=i
goto n
}
q:return base.F64_convert_i32_u(c)
l:d=base.F64_neg(b)
goto m
o:n=c+1
A= *_f64(a,uint32(n<<3)+uint32(_consts[205]))
if base.F64_gt(d,A)==0{goto q
}
i=h
j=n
goto p
d:if base.F64_eq(l1,float64(0))==0{r=base.F64_div(float64(1),l1)
goto e
}
return math.Float64frombits(uint64(0x7ff0000000000000))
}
func Fn33971(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var K,L,N,O,P,Q,R,v,S,k,w,l,T,c,U,n int32
var d,V,b,x,y,W,e,z,X,o,f,p,A,B,C,g int32
var h,Y,D,E,q,r,i,F,Z,s,j,G,H,aa,I,ab int32
var ac,ad,ae,af,t,ag,ah,ai,aj,J,ak,al,am,an,ao,u int32
var ap,aq,ar,as,at int32
_,_=ah,aq
K= *_i32(a,uint32(l3))
if 0<K{goto d
}
L= *(*int32)(unsafe.Add(a,_consts[207]))
if L==2{goto e
}
N=Fn35370(m,28249420)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto e
}
Fn33966(m,l3)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l3))
*(*int32)(unsafe.Add(a,_consts[208]))=Q
Fn35371(m,28249420)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h:S= *_i32(a,uint32(l3))
if 0<S{goto d
}
if l2!=0{goto i
}
H=1
j:Fn35368(m,28249428)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
I=Fn34278(m,64)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if I==0{goto k
}
ac=Fn35514(m,I,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *(*int32)(unsafe.Add(a,_consts[209]))
af= *_i32(a,uint32(ae))
t=Fn34278(m,64)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if t!=0{goto l
}
m:Fn35252(m,af,t,ac,l3)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if H!=0{goto b
}
J=Fn34278(m,64)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if J==0{goto n
}
al=Fn35514(m,J,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *(*int32)(unsafe.Add(a,_consts[209]))
ao= *_i32(a,uint32(an))
u=Fn34278(m,64)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if u!=0{goto o
}
f:Fn35252(m,ao,u,al,l3)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b:at= *(*int32)(unsafe.Add(a,_consts[210]))
Fn37808(m,at)
a=m.M
d:return
e:v= *(*int32)(unsafe.Add(a,_consts[208]))
if v<=0{goto h
}
*_i32(a,uint32(l3))=v
return
a:return
i:k=int32(*_i16(a,uint32(l0)+4))
w=int32(*_u16(a,uint32(l1)+4))
if w&1!=0{goto p
}
l=0
T= *_i32(a,uint32(l0)+8)
if k<l{goto q
}
c=k>>5
r:U= *_i32(a,uint32(l1)+16)
n=base.I32_extend16_s(w)
if n&2!=0{goto s
}
d=U
t:V= *_i32(a,uint32(l1)+8)
if n<0{goto u
}
b=n>>5
v:x=0
if x<b{goto w
}
y=x
x:W=m.G0
e=W-16
m.G0=e
z=int32(*_u16(a,uint32(l0)+4))
if z&1!=0{j=255
goto c
}
X= *_i32(a,uint32(l0)+8)
o=base.I32_extend16_s(z)
if o<0{goto y
}
f=o>>5
z:if l<f{goto A
}
p=f
B:A=f-p
if c<A{goto C
}
B=A
D:C=0
if C<=c{goto E
}
g=C
F:if d!=0{goto G
}
h=0
H:Y= *_i32(a,uint32(l0)+16)
if o&2!=0{goto I
}
D=Y
J:E=p<<1+D
if d!=0{goto K
}
q=0
L:r=d+q<<1
if E!=r{goto M
}
if h<0{goto N
}
s=h
O:if g==s{goto g
}
j=int32(uint32(g-s)>>24)|1
c:m.G0=e+16
G=base.I32_extend8_s(j)
P:H=base.B2i32(G==0)
goto j
p:G=(k^ -1)&1
goto P
q:c=T
goto r
s:d=l1+6
goto t
u:b=V
goto v
w:y=b
goto x
y:f=X
goto z
A:p=l
goto B
C:B=c
goto D
E:g=B
goto F
G:h=y
goto H
g:j=0
goto c
I:D=l0+6
goto J
K:q=b&(b>>31)
goto L
M:i=0
*_i32(a,uint32(e)+12)=i
F=Fn35747(m,E,g,r,h,65536,i,i,e+12)
a=m.M
if F==i{goto g
}
j=int32(uint32(F)>>24)|1
goto c
N:Z=Fn35766(m,r+q<<1)
a=m.M
s=Z
goto O
k: *_i32(a,uint32(l3))=7
goto b
l:ah=Fn35514(m,t,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto m
n: *_i32(a,uint32(l3))=7
goto b
o:aq=Fn35514(m,u,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto f
goto f
}
func Fn34022(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,u,v,w,b,i,x,y,z,c,j,A,k,l,B,C int32
var D,E,F,d,n,o,e,p,G,H,q,r,f,I,J,K int32
var L,N,O,P,s,Q,g,t,R,S,T,U,V,W,X,Y int32
var Z int32
_,_,_,_=D,T,W,Y
h=0
u=m.G0
v=m.G4
if u-v<65536{goto d
}
w=m.G0
b=w-144
m.G0=b
i=int32(*_u16(a,uint32(l1)+4))
if i&1!=0{goto e
}
z= *_i32(a,uint32(l1)+8)
c=base.I32_extend16_s(i)
if c<0{goto f
}
j=c>>5
g:if j==0{goto b
}
A=c&30
*_u16(a,uint32(l1)+4)=uint16(A)
b:k=2
*_u16(a,uint32(b)+80)=uint16(k)
l=26254004
*_i32(a,uint32(b)+76)=l
*_u16(a,uint32(b)+16)=uint16(k)
*_i32(a,uint32(b)+12)=l
B= *_i32(a,uint32(l0)+80)
if 0<B{goto h
}
i:F= *_i32(a,uint32(l0)+20)
d=int32(*_i16(a,uint32(l0)+16))
if d<0{goto j
}
n=d>>5
k:if 0<n{goto l
}
m:R= *_i32(a,uint32(l0)+80)
if 0<R{goto n
}
c:Fn35840(m,l1,-1,1,l2,b+12)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn35521(m,b+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn35521(m,b+76)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
m.G0=b+144
return l1
d:base.Wasm_trap_unreachable()
for{}
e:x=int32(*_u8(a,uint32(l1)+4))
if x&1!=0{goto o
}
p:goto b
o:y=2
*_u16(a,uint32(l1)+4)=uint16(y)
goto p
f:j=z
goto g
h:C=40
*_u16(a,uint32(b)+142)=uint16(C)
D=Fn35502(m,l1,b+142,0,1)
a=m.M
E=m.ExcPending
if E==0{goto i
}
a:return 0
j:n=F
goto k
l:o=d
e=h
p=h
q:G= *_i32(a,uint32(l0)+76)
H= *_i32(a,uint32(l0)+28)
if o&2!=0{goto r
}
q=H
s:r=int32(*_u16(a,uint32(q+e)))
f=Fn33996(m,G,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if f==0{goto t
}
K= *_i32(a,uint32(f))
L= *_i32(a,uint32(K)+12)
N=m.T0[L].(func(*base.Module,int32,int32,int32)int32)(m,f,b+76,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn35841(m,l1,N,l2,b+12)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
u:s=p+1
Q= *_i32(a,uint32(l0)+20)
g=int32(*_i16(a,uint32(l0)+16))
if g<0{goto v
}
t=g>>5
w:if s<t{o=g
e=e+2
p=s
goto q
}
goto m
r:q=l0+18
goto s
t:Fn35840(m,l1,r,0,l2,b+12)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto u
v:t=Q
goto w
n:S=41
*_u16(a,uint32(b)+142)=uint16(S)
T=Fn35502(m,l1,b+142,0,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
goto c
}
func Fn34208(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,v,h,w,x,y,z,A,i,B,C,c,b,D,j int32
var E,F,G,H,k,I,J,K,L,e,N,o,f,O,P,Q int32
var R,S,T,U,V,l,d,W,X,g,Y,Z,aa,ab,p,q int32
var r,s,ac,ad,ae,af,ag,ah,ai,n int32
_,_,_=J,R,af
t=m.G0
u=m.G4
if t-u<65536{goto i
}
v=m.G0
h=v-48
m.G0=h
w= *_i32(a,uint32(l2))
if 0<w{n=0
goto c
}
x= *(*int32)(unsafe.Add(a,_consts[211]))
if x==0{goto d
}
y= *(*int32)(unsafe.Add(a,_consts[211]))
if y==2{goto e
}
z=Fn35370(m,28249712)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto e
}
i=Fn34278(m,192)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if i!=0{goto j
}
k: *(*int32)(unsafe.Add(a,_consts[212]))=i
Fn34999(m,2,22225)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn35371(m,28249712)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e:V= *(*int32)(unsafe.Add(a,_consts[212]))
if V==0{goto d
}
l=0
d=Fn34401(m,h+12,9844351,l,l,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[212]))
g=Fn34793(m,X,l0,l1,d,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if g==0{goto b
}
Z= *_i32(a,uint32(l2))
if 0<Z{goto b
}
aa=int32(*_u8(a,uint32(d)+4))
switch aa{case 0:r=9844351
goto f
case 1:goto l
case 2:goto m
default:}
base.Wasm_trap_unreachable()
for{}
i:base.Wasm_trap_unreachable()
for{}
c:m.G0=h+48
return n
d:ah=Fn34210(m,l0,l1,l2)
a=m.M
ai=m.ExcPending
if ai==0{n=ah
goto c
}
a:return 0
j:C=m.G0
c=C-80
m.G0=c
*_i32(a,uint32(c)+12)=25895244
b=c+16
D=8
*_u16(a,uint32(b)+4)=uint16(D)
*_i32(a,uint32(b))=26254004
j= *_i32(a,uint32(c+12))
if j==0{goto n
}
F=int32(*_u16(a,uint32(j+28)))
if F!=0{goto o
}
H=456
*_i32(a,uint32(b)+16)=j
*_u16(a,uint32(b)+4)=uint16(H)
*_i32(a,uint32(b)+12)=15
g:k=Fn34791(m,i,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn35521(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=L
*_i32(a,uint32(k))=25895100
*_i32(a,uint32(c)+16)=0
e=Fn34278(m,136)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if e!=0{goto p
}
q:P= *_i32(a,uint32(k))
Q= *_i32(a,uint32(P)+36)
R=m.T0[Q].(func(*base.Module,int32,int32,int32)int32)(m,k,e,c+16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
m.G0=c+80
goto k
n:E=2
*_u16(a,uint32(b)+4)=uint16(E)
goto g
o:G=1
*_u16(a,uint32(b)+4)=uint16(G)
*_i64(a,uint32(b)+12)=0
goto g
p:o=0
base.MemoryFill(m,e,o,int32(136))
f=Fn34783(m,e,o)
a=m.M
O=2
*_u16(a,uint32(f)+76)=uint16(O)
*_i32(a,uint32(f)+72)=26254004
*_i32(a,uint32(f))=25988368
*_i32(a,uint32(f))=25895008
goto q
b:af=Fn34397(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
n=g
goto c
h:ac=int32(*_u8(a,uint32(s)))
if ac==0{goto b
}
Fn34404(m,g+4,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn34404(m,g+40,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
f:s=r
goto h
l:r=d+19
goto f
m:ab= *_i32(a,uint32(d)+28)
p= *_i32(a,uint32(ab)+4)
if p!=0{goto r
}
q=9844351
s:s=q
goto h
r:q=p
goto s
}
func Fn34578(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var W,c,t,u,X,Y,Z,aa,h,v,ab,w,x,k,y,z int32
var ac,l,A,B,ad,C,ae,D,af,d,n,ag,ah,ai,aj,E int32
var f,ak,al,g,am,F,o,an,ao,ap,p,aq,ar,as,e,at int32
var au,av,aw,ax,i,ay,G,az,H,I,q,J,K,aA,r,L int32
var N,aB,O,aC,P,aD,j,b,Q,aE,aF,aG,aH,aI,aJ,R int32
var S,aK,aL,T,U,V,aM,s,aN int32
_,_,_=ak,ar,aE
W= *_i32(a,uint32(l0)+52)
c= *_i32(a,uint32(W)+4)
if uint32(l1)<128{d=l1
goto b
}
t=int32(*_u8(a,uint32(c)+22))
if t!=0{goto h
}
u=65535
i:if uint32(l1)<=uint32(u){goto j
}
if uint32(l1)<=1114111{goto k
}
af= *_i32(a,uint32(c)+12)
d=af-1
b:n= *_i32(a,uint32(c)+4)
ag=int32(*_u8(a,uint32(c)+23))
switch ag{case 0:goto l
case 1:goto m
case 2:goto n
default:E= -1
}
o:f=E
d:if f&2147483647==0{goto p
}
ak=Fn35438(m,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
g=f&2097151
if f&2097152!=0{goto q
}
if g==0{goto e
}
ar=Fn35407(m,l2,g)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e:if f&1073741824!=0{goto r
}
s:return 1
h:u=4095
goto i
j:X= *_i32(a,uint32(c))
Y=int32(*_u16(a,uint32(X+int32(uint32(l1)>>5)&134217726)))
d=Y+l1&63
goto b
k:Z= *_i32(a,uint32(c)+16)
if Z<=l1{goto t
}
h= *_i32(a,uint32(c))
if t!=0{goto u
}
v=2040
v:ab=int32(*_u16(a,uint32(h+int32(uint32(l1)>>13)&524286+v)))
w=int32(*_i16(a,uint32(h+int32(uint32(l1)>>8)&62+ab<<1)))
x=w&65535
k=int32(uint32(l1)>>4)
y=k&31
if 0<=w{goto w
}
l=1
A=2
B=h+x&32767<<(uint(l)%32)+k&24<<(uint(l)%32)+int32(uint32(y)>>(uint(A)%32))&6
ad=int32(*_u16(a,uint32(B)))
C=k&7<<(uint(l)%32)
ae=int32(*_u16(a,uint32(B+C)+2))
D=ad<<(uint(C+A)%32)&196608|ae
x:d=D+l1&15
goto b
t:aa= *_i32(a,uint32(c)+12)
d=aa-2
goto b
u:v=128
goto v
w:z=1
ac=int32(*_u16(a,uint32(h+y<<(uint(z)%32)+x<<(uint(z)%32))))
D=ac
goto x
n:aj=int32(*_u8(a,uint32(d+n)))
E=aj
goto o
m:ai= *_i32(a,uint32(n+d<<2))
f=ai
goto d
l:ah=int32(*_u16(a,uint32(n+d<<1)))
f=ah
goto d
p:return 0
a:return 0
q:am= *_i32(a,uint32(l0)+52)
F=am+8
o=0
if g<o{p=o
goto f
}
an= *_i32(a,uint32(F)+4)
if an<=g{p=o
goto f
}
ao= *_i32(a,uint32(F)+12)
ap= *_i32(a,uint32(ao+g<<2))
p=ap
f:Fn35434(m,l2,p)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto e
r:e= *_i32(a,uint32(l0)+32)
at= *_i32(a,uint32(e)+4)
if uint32(l1)<=65535{goto y
}
if uint32(l1)<=1114111{goto z
}
aD= *_i32(a,uint32(e)+12)
j=aD-1
c:b=int32(*_u16(a,uint32(at+j<<1)))
if b==2{goto A
}
aG=int32(*_u16(a,uint32(l0)+10))
if uint32(aG)<=uint32(b){goto B
}
C:if uint32((b+1024)&65535)<1026{s=0
goto g
}
aI= *_i32(a,uint32(l0)+36)
aJ=int32(*_u16(a,uint32(l0)+22))
R=int32(*_u16(a,uint32(l0)+26))
if uint32(b)<uint32(R){goto D
}
S=aJ+(b-R)
E:s=aI+S&65534
g:Fn34567(m,l0,s,l2)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto s
y:au= *_i32(a,uint32(e))
av=int32(*_u16(a,uint32(au+int32(uint32(l1)>>5)&134217726)))
j=av+l1&63
goto c
z:aw= *_i32(a,uint32(e)+16)
if aw<=l1{goto F
}
i= *_i32(a,uint32(e))
ay=int32(*_u8(a,uint32(e)+22))
if ay!=0{goto G
}
G=2040
H:az=int32(*_u16(a,uint32(i+l1>>14<<1+G)))
H=int32(*_i16(a,uint32(i+int32(uint32(l1)>>8)&62+az<<1)))
I=H&65535
q=int32(uint32(l1)>>4)
J=q&31
if 0<=H{goto I
}
r=1
L=2
N=i+I&32767<<(uint(r)%32)+q&24<<(uint(r)%32)+int32(uint32(J)>>(uint(L)%32))&6
aB=int32(*_u16(a,uint32(N)))
O=q&7<<(uint(r)%32)
aC=int32(*_u16(a,uint32(N+O)+2))
P=aB<<(uint(O+L)%32)&196608|aC
J:j=P+l1&15
goto c
F:ax= *_i32(a,uint32(e)+12)
j=ax-2
goto c
G:G=128
goto H
I:K=1
aA=int32(*_u16(a,uint32(i+J<<(uint(K)%32)+I<<(uint(K)%32))))
P=aA
goto J
A:Q=l1*588
aE=Fn35404(m,l2,Q-2514944,Q-2514357)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
return 1
K:aK= *_i32(a,uint32(l0)+36)
aL=int32(*_u16(a,uint32(l0)+22))
T=int32(*_u16(a,uint32(l0)+26))
if uint32(b)<uint32(T){goto L
}
U=aL+(b-T)
M:V=aK+U&65534
aM=int32(*_u16(a,uint32(V)))
s=V+aM&31<<1+2
goto g
B:aH=int32(*_u16(a,uint32(l0)+30))
if uint32(b)<uint32(aH){goto K
}
goto C
D:S=b
goto E
L:U=b
goto M
}
func Fn34832(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var s,b,t,k,l,i,u,c,v,d,w,n,x,j,e,f int32
var o,y,p,z,A,B,C,g,h,q,r,D,E,F int32
_,_=B,E
s=m.G0
b=s+ -64
m.G0=b
t= *_i32(a,uint32(l4))
if 0<t{goto b
}
if l2<0{goto d
}
k=0
if base.B2i32(l1==k)&base.B2i32(l2!=k)!=0{goto d
}
l=int32(*_u16(a,uint32(l0)+8))
i=base.I32_extend16_s(l)
if l&17!=0{c=0
goto e
}
if i&2!=0{c=l0+10
goto e
}
u= *_i32(a,uint32(l0)+20)
c=u
e:v= *_i32(a,uint32(l0)+12)
if i<0{goto h
}
d=i>>5
i:if d==0{goto j
}
n=int32(*_u16(a,uint32(c)))
if uint32(l2)<uint32(n){goto k
}
x=2
*_u16(a,uint32(b)+4)=uint16(x)
*_i32(a,uint32(b))=26254004
if n==0{goto c
}
if d<2{goto c
}
j= -1
e=1
l:f=int32(*_u16(a,uint32(c+e<<1)))
if uint32(f)<=255{goto m
}
g=j
h=f+e-255
f:if h<d{j=g
e=h
goto l
}
if 0<=g{goto n
}
c:q=int32(*_u16(a,uint32(l3)+4))
if q&1!=0{goto o
}
r=q&30
p: *_u16(a,uint32(l3)+4)=uint16(r)
n:Fn34830(m,c,d,l1,l3,b,0,l4)
a=m.M
D=m.ExcPending
if D!=0{goto g
}
E=Fn35521(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto g
}
b:m.G0=b- -64
return
d: *_i32(a,uint32(l4))=1
goto b
h:d=v
goto i
j:w=2
*_u16(a,uint32(b)+4)=uint16(w)
*_i32(a,uint32(b))=26254004
goto c
k: *_i32(a,uint32(l4))=1
goto b
a:g=j
h=o
goto f
m:o=e+1
y= *_i32(a,uint32(l1+f<<2))
if y!=l3{goto a
}
p=2
if o==p{g=f
h=p
goto f
}
z=int32(*_u16(a,uint32(b)+4))
if 31<uint32(z){goto a
}
A=int32(*_u16(a,uint32(l3)+4))
if uint32(A)<32{goto a
}
B=Fn35527(m,b,l3)
a=m.M
C=m.ExcPending
if C==0{goto a
}
g:return
o:r=2
goto p
}
func Fn34868(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var n,b,o,d,h,c,i,p,j,e,q,r,s,t,u,k int32
var v,w,l,f,x,y,z,A,B,g,C,D,E,F,G,H int32
var I int32
n=m.G0
b=n-464
m.G0=b
if l6==0{goto b
}
o= *_i32(a,uint32(l6))
if 0<o{goto b
}
if l3==0{goto c
}
if l2<=0{goto c
}
if l1<0{goto c
}
d=0
if base.B2i32(l0==d)&base.B2i32(d<l1)==d{goto f
}
c: *_i32(a,uint32(l6))=1
b:m.G0=b+464
return
f:if uint32(l1)<2{goto b
}
h=l2+31
c=int32(uint32(h)>>5)
i=0
if base.B2i32(l5==i)&base.B2i32(9<=uint32(l1))==i{goto g
}
w=0
*_u8(a,uint32(b)+8)=uint8(w)
*_i32(a,uint32(b)+4)=14
l=b+16
*_i32(a,uint32(b))=l
if 225<=uint32(l2){goto h
}
g=l
i:Fn34870(m,l0,0,l1,l2,l3,l4,g,g+c<<5)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j:D=int32(*_u8(a,uint32(b)+8))
if D==0{goto b
}
E= *_i32(a,uint32(b))
Fn34280(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
d:G=int32(*_u8(a,uint32(b)+8))
if G==0{goto b
}
H= *_i32(a,uint32(b))
Fn34280(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
k: *_i32(a,uint32(l6))=7
goto j
l: *_i32(a,uint32(l6))=7
goto d
g:p=0
*_u8(a,uint32(b)+8)=uint8(p)
*_i32(a,uint32(b)+4)=7
j=b+16
*_i32(a,uint32(b))=j
if 225<=uint32(l2){goto m
}
k=j
n:Fn34869(m,l0,l1,l2,l3,l4,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto d
m:e=Fn34278(m,h&-32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if e==0{goto l
}
r=int32(*_u8(a,uint32(b)+8))
if r!=0{goto o
}
p:u=1
*_u8(a,uint32(b)+8)=uint8(u)
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=e
k=e
goto n
a:return
o:s= *_i32(a,uint32(b))
Fn34280(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto p
h:f=Fn34278(m,c<<6)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f==0{goto k
}
y=int32(*_u8(a,uint32(b)+8))
if y!=0{goto q
}
e:B=1
*_u8(a,uint32(b)+8)=uint8(B)
*_i32(a,uint32(b)+4)=c<<1
*_i32(a,uint32(b))=f
g=f
goto i
q:z= *_i32(a,uint32(b))
Fn34280(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto e
goto e
}
func Fn35114(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,p,b,i,e,q,r,s,t,u,j,k,v,w,x,c int32
var l,f,y,z,A,B,n,o,C,D,E,g,h int32
d= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(d)+48)
switch p-8{case 0:goto e
case 1:goto f
default:h= -9
}
b:return h
a: *_i32(a,uint32(l1))=g
h=65535
goto b
c:g=12
goto a
f:c= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+12)
if uint32(l)<=uint32(c){g=8
goto a
}
f=l-c
if f<=3{goto g
}
z=int32(*_u16(a,uint32(c)))
A=int32(*_u8(a,uint32(c)+2))
B=int32(*_u8(a,uint32(c)+3))
*_i32(a,uint32(l0)+8)=c+4
n=A<<16|B<<24
if uint32(n)<=1114111{goto h
}
d:C= *_i32(a,uint32(c))
*_i32(a,uint32(d)+37)=C
D= *_i32(a,uint32(l0)+4)
E=4
*_u8(a,uint32(D)+36)=uint8(E)
goto c
e:b= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+12)
if uint32(i)<=uint32(b){g=8
goto a
}
e=i-b
if e<=3{goto i
}
r=int32(*_u8(a,uint32(b)+3))
s=int32(*_u8(a,uint32(b)+2))
t=int32(*_u8(a,uint32(b)+1))
u=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(l0)+8)=b+4
j=t<<16|u<<24
if uint32(j)<=1114111{goto j
}
k:v= *_i32(a,uint32(b))
*_i32(a,uint32(d)+37)=v
w= *_i32(a,uint32(l0)+4)
x=4
*_u8(a,uint32(w)+36)=uint8(x)
goto c
i:if e!=0{goto l
}
m: *_i32(a,uint32(l0)+8)=b+e
q= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(q)+36)=uint8(e)
g=11
goto a
l:base.MemoryCopy(m,d+37,b,e)
goto m
j:k=s<<8|r|j
if k&2095104!=55296{h=k
goto b
}
goto k
g:if f!=0{goto n
}
o: *_i32(a,uint32(l0)+8)=c+f
y= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(y)+36)=uint8(f)
g=11
goto a
n:base.MemoryCopy(m,d+37,c,f)
goto o
h:o=n|z
if o&2095104!=55296{h=o
goto b
}
goto d
goto d
}
func Fn35196(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,u,l,e,n,o,g,c,h,b,p,v,w,x,y,q int32
var z,A,r,i,f,j,s,t,d int32
k=0
u= *_i32(a,uint32(l3))
if k<u{d=k
goto a
}
if l2<0{goto b
}
l=int32(*_u8(a,uint32(l0)+22))
if 1<uint32(l){goto b
}
e=int32(*_u8(a,uint32(l0)+23))
if 2<uint32(e){goto b
}
if l2==0{goto c
}
if l1==0{goto b
}
if l1&3==0{goto c
}
b: *_i32(a,uint32(l3))=1
return 0
a:return d
c:n= *_i32(a,uint32(l0)+8)
o=1
g=n<<(uint(o)%32)
c= *_i32(a,uint32(l0)+12)
switch e-o{case 0:goto e
case 1:h=c
goto d
default:}
h=c<<1
d:b=h+(g+16)
if l2<b{goto f
}
*_i32(a,uint32(l1))=1416784179
*_u16(a,uint32(l1)+8)=uint16(c)
*_u16(a,uint32(l1)+6)=uint16(n)
p= *_i32(a,uint32(l0)+32)
*_u16(a,uint32(l1)+12)=uint16(p)
v=int32(*_u16(a,uint32(l0)+30))
*_u16(a,uint32(l1)+10)=uint16(v)
w= *_i32(a,uint32(l0)+16)
x=int32(uint32(w)>>9)
*_u16(a,uint32(l1)+14)=uint16(x)
y=int32(uint32(p)>>8)&3840|(int32(uint32(c)>>4)&61440|(e|l<<6)&255)
*_u16(a,uint32(l1)+4)=uint16(y)
q=l1+16
if g!=0{goto g
}
h:A= *_i32(a,uint32(l0)+8)
r=1
i=q+A<<(uint(r)%32)
f= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(l0)+4)
switch e-r{case 0:goto i
case 1:goto j
default:}
s=f<<1
if s==0{d=b
goto a
}
base.MemoryCopy(m,i,j,s)
return b
e:h=c<<2
goto d
f: *_i32(a,uint32(l3))=15
return b
g:z= *_i32(a,uint32(l0))
base.MemoryCopy(m,q,z,g)
goto h
j:if f==0{d=b
goto a
}
base.MemoryCopy(m,i,j,f)
d=b
goto a
i:t=f<<2
if t==0{d=b
goto a
}
base.MemoryCopy(m,i,j,t)
return b
}
func Fn35663(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var t,u,v,b,w,x,l,c,y,g,z,A,B,C,D,E int32
var h,F,n,i,d,G,H,I,J,K,L,o,e,N,O,p int32
var f,P,q,Q,r,s,j,R,S,T,U,k,V,W,X int32
t=m.G0
u=m.G4
if t-u<65536{goto g
}
v=m.G0
b=v-240
m.G0=b
w= *_i32(a,uint32(l3))
if 0<w{goto c
}
x= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+8)=x
l= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=l+20
c= *_i32(a,uint32(l)+8)
if c!=0{goto h
}
g=0
i:z= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l1)+12)=z
A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(l2))
C= *_i32(a,uint32(B)+12)
m.T0[C].(func(*base.Module,int32,int32,int32,int32,int32))(m,l2,A,l1,g^1,l3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if g==0{goto c
}
base.MemoryFill(m,b+128,int32(0),int32(112))
*_i32(a,uint32(b)+132)=c
E= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+140)=E
h= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+216)=h
F=int32(*_u8(a,uint32(c)+56))
*_u8(a,uint32(b)+220)=uint8(base.B2i32(F==0))
n=1
*_u8(a,uint32(b)+221)=uint8(n)
i=c+20
d=h&268435455
switch int32(uint32(h)>>28){case 0,1,3,6,7,14:o=n
goto j
case 2:goto k
case 4,8:goto l
case 5,9:goto m
default:}
d:o=0
j:e=o
b: *_i32(a,uint32(b)+232)= -1
*_i32(a,uint32(b)+236)=e
Fn35368(m,28252868)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(c)+64)
*_i32(a,uint32(c)+64)=O+1
p= *_i32(a,uint32(c)+8)
if p!=0{goto n
}
e:Q= *(*int32)(unsafe.Add(a,_consts[213]))
Fn37808(m,Q)
a=m.M
base.MemoryFill(m,b+16,int32(0),int32(112))
r=0
*_i32(a,uint32(b)+12)=r
s=b+128
j= *_i32(a,uint32(l0)+16)
if j==r{k=s
goto f
}
R=int32(*_u8(a,uint32(j)))
if R==0{k=s
goto f
}
S=Fn35660(m,b+128,j,b+16,b+12)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+12)
if 0<U{goto o
}
k=S
f:Fn35663(m,k,l1,l2,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
o:Fn35641(m,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn35641(m,b+128)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c:m.G0=b+240
return
g:base.Wasm_trap_unreachable()
for{}
h:y= *_i32(a,uint32(c)+68)
g=base.B2i32(y<=0)
goto i
a:return
m:K= *_i32(a,uint32(i)+8)
L=int32(*_u16(a,uint32(K+d<<1)))
e=L
goto b
k:if d==0{goto d
}
I= *_i32(a,uint32(i)+4)
J=int32(*_u16(a,uint32(I+d<<2)))
e=J
goto b
l:if d==0{goto d
}
G= *_i32(a,uint32(i)+4)
H= *_i32(a,uint32(G+d<<2))
e=H
goto b
n:f=p
p:P= *_i32(a,uint32(f)+64)
*_i32(a,uint32(f)+64)=P+1
q= *_i32(a,uint32(f)+8)
if q!=0{f=q
goto p
}
goto e
goto e
}
func Fn35930(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,d,o,p,q,r,h,s,i,t,b,c,u,j,v,f int32
var w,x,y,z,A,B,C,e,D,k,E,l,F,g,G,H int32
var I,J int32
n=m.G0
d=n-16
m.G0=d
o=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if o&1!=0{goto g
}
h:if l0!=0{goto i
}
Fn37790(m,9260851,9131133,101,8451339)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn36001(m,1,9724825,0)
a=m.M
p=m.ExcPending
if p==0{goto h
}
a:return 0
j:Fn37790(m,9260558,9131133,104,8451339)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
k:Fn37790(m,9260634,9131133,103,8451339)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:Fn37790(m,9560263,9131133,102,8451339)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:q= *_i32(a,uint32(l0))
r=int32(*_u16(a,uint32(q)+48))
if r!=2{goto l
}
if l1==0{goto k
}
if l3==0{goto j
}
h=Fn35922(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if h!=0{g=h
goto b
}
i=0
t=m.G0
b=t-16
m.G0=b
c=Fn35964(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==0{e=i
goto c
}
j= *_i32(a,uint32(l0))
v= *_i32(a,uint32(j)+8)
f=v+1
*_i32(a,uint32(j)+8)=f
*_i32(a,uint32(d+12))=f
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=74
*_i32(a,uint32(b))=f
w=Fn36067(m,c,8540508,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto d
}
y=Fn35917(m,l0,l2,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto e
}
A=Fn36067(m,c,8390571,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A== -1{goto d
}
e=c
c:m.G0=b+16
if e!=0{goto m
}
f:F= *_i32(a,uint32(l0)+4)
g=F
b:m.G0=d+16
return g
e:Fn36070(m,c,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=i
goto c
d: *_i32(a,uint32(l0)+4)= -3
goto e
m:D= *_i32(a,uint32(d)+12)
k=Fn35965(m,l0,e,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l3))=k
l=0
if l<=k{g=l
goto b
}
goto f
goto f
}
func Fn35977(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,u,b,v,j,d,w,k,l,x,n,y,h,c,o,z int32
var A,f,p,q,e,B,C,D,r,E,F,i,s,G,H,t int32
var I,J,K,L,N int32
g=0
u=m.G0
b=u-48
m.G0=b
v= *_i32(a,uint32(l0))
j= *_i32(a,uint32(v)+12)
if j==g{goto e
}
d=j
f:w= *_i32(a,uint32(d))
k=Fn15634(m,l1,w)
a=m.M
if k!=0{goto g
}
y= *_i32(a,uint32(d))
h=y
c:c=h
h:o=1
z=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if z&o!=0{goto i
}
j:if c==0{e=o
goto b
}
if l1!=c{goto k
}
f= *_i32(a,uint32(c)+8)
if 0<f{goto l
}
p=0
if p<=f{e=p
goto b
}
q=f+1
*_i32(a,uint32(c)+8)=q
e=base.B2i32(q==0)
b:B=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if B&1!=0{goto m
}
n:if e!=0{goto o
}
if l2==0{goto d
}
Fn35971(m,l0,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d:m.G0=b+48
return
e:c=0
goto h
g:l=base.B2i32(0<k)
x=int32(*_u8(a,uint32(d+l)+12))
if x!=0{h=g
goto c
}
n= *_i32(a,uint32(d+l<<2)+4)
if n!=0{d=n
goto f
}
h=g
goto c
i: *_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=l1
Fn36001(m,1,9743770,b+32)
a=m.M
A=m.ExcPending
if A==0{goto j
}
a:return
p:Fn37790(m,8651386,9121030,1032,8481200)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
k:Fn37790(m,8425744,9121030,1730,8461667)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l: *_i32(a,uint32(c)+8)=f-1
e=0
goto b
m:C= *_i32(a,uint32(l1))
D= *_i32(a,uint32(l1)+8)
if e!=0{goto q
}
r=8794563
r: *_i32(a,uint32(b)+24)=r
*_i32(a,uint32(b)+20)=D
*_i32(a,uint32(b)+16)=C
Fn36001(m,1,9726078,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto n
q:r=8476252
goto r
o:F= *_i32(a,uint32(l0))
i=Fn36052(m,F+12,l1)
a=m.M
if l1!=i{goto s
}
s=0
t:if s!=0{goto p
}
G=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if G&1!=0{goto u
}
v:Fn35972(m,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto d
s:s=i
goto t
u:H= *_i32(a,uint32(l1))
if i!=0{goto w
}
t=8476251
x: *_i32(a,uint32(b)+8)=t
*_i32(a,uint32(b)+4)=H
*_i32(a,uint32(b))=l1
Fn36001(m,1,9764681,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto v
w:t=9844351
goto x
}
func Fn36184(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,j,k,l,y,z,d,n,o,A,B,e,p,q,f int32
var g,r,s,t,C,u,D,h,v,w,E,x,F,i,G,H int32
var I,J,K,L,N,O int64
b= *_i32(a,uint32(l2)+20)
if b==0{goto a
}
c= *_i32(a,uint32(l1)+20)
if c==0{goto b
}
if 2<c{f=c
g=b
goto c
}
if 2<b{f=c
g=b
goto c
}
j=4
k=int32(*_u8(a,uint32(l1)+24))
l=base.I32_extend8_s(k)
if l<0{d=j
goto d
}
if l==0{goto h
}
i:z=int32(*_i16(a,uint32(k<<1)+uint32(_consts[214])))
d=z
d:n=int32(*_u8(a,uint32(l2)+24))
o=base.I32_extend8_s(n)
if o<0{e=j
goto e
}
if o==0{goto j
}
k:B=int32(*_i16(a,uint32(n<<1)+uint32(_consts[214])))
e=B
e:if 1<b{goto l
}
p=d
m:if 1<c{goto n
}
q=e
o:f=q
g=p
c:if g<=0{goto a
}
if f<=0{goto b
}
r=0
s= *_i32(a,uint32(l1)+4)
if s== -1{h=r
goto f
}
t=f<<1
C= *_i32(a,uint32(l1))
u=s-C
if 99<uint32(u){h=t
goto f
}
D=int32(*_i16(a,uint32(u<<1)+uint32(_consts[215])))
h=t*D
f:v= *_i32(a,uint32(l2)+4)
if v== -1{i=r
goto g
}
w=g<<1
E= *_i32(a,uint32(l2))
x=v-E
if 99<uint32(x){i=w
goto g
}
F=int32(*_i16(a,uint32(x<<1)+uint32(_consts[215])))
i=w*F
g:if h<i{goto b
}
if i<h{goto a
}
G= *_i32(a,uint32(l2))
H= *_i32(a,uint32(l1))
if uint32(H)<=uint32(G){goto a
}
b:I= *_i64(a,uint32(l2)+40)
*_i64(a,uint32(l1)+40)=I
J= *_i64(a,uint32(l2)+32)
*_i64(a,uint32(l1)+32)=J
K= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(l1)+24)=K
L= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(l1)+16)=L
N= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(l1)+8)=N
O= *_i64(a,uint32(l2))
*_i64(a,uint32(l1))=O
a:return
h:y= *_i32(a,uint32(l0)+12)
if 1<y{d=20
goto d
}
goto i
j:A= *_i32(a,uint32(l0)+12)
if 1<A{e=20
goto e
}
goto k
l:p=d+5
goto m
n:q=e+5
goto o
}
func Fn37525(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var q,v,r,J,j,n,a,o,b,w,k,s,K,t,u,p int32
var L,N,x,O,l,f,g,y,z,A,c,d,h,B,C,D int32
var E,F,G,H,i,I int32
_=K
q=0
if l0==q{goto e
}
v= *(*int32)(unsafe.Add(e,uint32(l0)+8))
if v==0{goto f
}
I=v
g:return I
e:return 1
f:r=int32(*(*uint16)(unsafe.Add(e,uint32(l0)+4)))
if r==0{goto h
}
J= *(*int32)(unsafe.Add(e,uint32(l0)))
j=0
n=1
a=q
i:o=j+J
b=int32(*(*uint8)(unsafe.Add(e,uint32(o))))
if 0<=base.I32_extend8_s(b){goto j
}
k=1
s=0
K=base.B2i32(b&224==192)
if b&224==192{t=s
u=k
goto d
}
if b&240==224{goto k
}
if b&248!=240{goto l
}
t=s
u=3
d:p=u+j
if uint32(r)<=uint32(p){goto m
}
L=int32(*(*int8)(unsafe.Add(e,uint32(o)+1)))
if-64<=L{goto n
}
if b&224==192{goto o
}
N=int32(*(*int8)(unsafe.Add(e,uint32(o)+2)))
if-65<N{goto p
}
if t!=0{goto q
}
x=0
O=int32(*(*int8)(unsafe.Add(e,uint32(o)+3)))
if-64<=O{c=x
d=a
h=k
goto a
}
l=p
f=x
g=a
b:y=l+1
if uint32(y)<uint32(r){j=y
n=f
a=g
goto i
}
z=f
A=g
r:c=z
d=A
h=0
a:switch l1{case 0:goto s
case 1:goto t
case 2,3:goto u
default:i=4
case 5:goto v
}
c: *(*int32)(unsafe.Add(e,uint32(l0)+8))=i
I=i
goto g
h:z=1
A=q
goto r
j:if 31<uint32(b){l=j
f=n
g=a
goto b
}
if int32(1)<<(uint(b)%32)&9728!=0{goto w
}
w=0
x:if w!=0{l=j
f=n
g=a
goto b
}
l=j
f=n
g=1
goto b
w:w=base.B2i32(uint32(b)<=13)
goto x
k:t=1
u=2
goto d
l:c=s
d=a
h=k
goto a
m:c=0
d=a
h=k
goto a
n:c=0
d=a
h=k
goto a
o:l=p
f=0
g=a
goto b
p:c=0
d=a
h=k
goto a
q:l=p
f=0
g=a
goto b
v:i=5
goto c
s:E=1
if(c^-1|d)&E==0{i=E
goto c
}
F=4
if c&d!=0{goto y
}
G=3
z:if h!=0{goto A
}
H=G
B:i=H
goto c
t:if d!=0{goto C
}
C=1
D:if c!=0{goto E
}
D=5
F:i=D
goto c
u:if h!=0{goto G
}
B=2
H:i=B
goto c
G:B=5
goto H
C:C=5
goto D
E:D=C
goto F
y:G=F
goto z
A:H=F
goto B
}
func Fn37619(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,d,l,n,o,A,B,e,h,p,b,q,r,s,t,u int32
var v,w,x,i int32
var f,C,D,E,F,y,G,g,z,j,c,H,I,J,K,L int64
var N int64
k=l4& -16
if k==0{return 0
}
d=0
for{l=d+l1
if l2!=0{n=l
}else{n=0-l
}
o=d+l3
A=int32(*_u8(a,uint32(o)))
B= *_i32(a,uint32(A&31<<2)+uint32(_consts[216]))
f=5
e=0
h=5
for{if int32(uint32(B)>>(uint(e)%32))&1==0{}else{p=3
b=o+int32(uint32(h)>>(uint(p)%32))
q=b+4
C=int64(*_u8(a,uint32(q)))
r=b+5
D=int64(*_u8(a,uint32(r)))
s=b+2
E=int64(*_u8(a,uint32(s)))
t=b+p
F=int64(*_u8(a,uint32(t)))
y=int64(*_u8(a,uint32(b)))
u=b+1
G=int64(*_u8(a,uint32(u)))
g=int64(uint64(C<<32|D<<40|(E<<16|F<<24|(y|G<<8)))>>(uint(f)%64))
if g&2061584305664!=687194767360{}else{z=13
j=16
v=int32(uint32(n)>>4)+base.I32_wrap_i64(int64(uint64(g)>>(uint(z)%64))&1048575|int64(uint64(g)>>(uint(j)%64))&1048576)
c=(g&280023277769215|base.I64_extend_i32_u(v&1048575)<<(uint(z)%64)|base.I64_extend_i32_u(v&1048576)<<(uint(j)%64))<<(uint(f)%64)
H=int64(uint64(c)>>40)
*_u8(a,uint32(r))=uint8(H)
I=int64(uint64(c)>>32)
*_u8(a,uint32(q))=uint8(I)
J=int64(uint64(c)>>24)
*_u8(a,uint32(t))=uint8(J)
K=int64(uint64(c)>>(uint(j)%64))
*_u8(a,uint32(s))=uint8(K)
L=int64(uint64(c)>>8)
*_u8(a,uint32(u))=uint8(L)
w= -1
N=c|y&base.I64_extend_i32_u(int32(int64(w<<(uint(e+5)%32))^int64(w)))
*_u8(a,uint32(b))=uint8(N)
}
}
x=e+1
if x!=3{f=f+1
e=x
h=h+41
continue
}
break
break
}
i=d+16
if uint32(i)<uint32(k){d=i
continue
}
break
break
}
return i
}
func Fn37645(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var R,S,T,d,U,k,A,B,e,r,l,f,C,s,V,D int32
var t,n,E,W,X,o,F,G,g,u,p,h,H,v,Y,I int32
var w,q,Z,J,K,b,L,aa,ab,ac,x,y,ad,ae,c int32
var z,i,N,j,O,P,Q int64
R=m.G0
S=m.G4
if R-S<65536{goto i
}
T=m.G0
d=T-16
m.G0=d
z= *_i64(a,uint32(l0))
if 4611686018427387903<uint64(z){c=11
goto b
}
U=m.G0
k=U-16
*_i32(a,uint32(k)+12)=0
A=11
B= *_i32(a,uint32(l2))
if uint32(l3)<=uint32(B){goto j
}
if z<0{t=A
goto c
}
e=k+12
r= *_i32(a,uint32(e))
if 8<uint32(r){t=A
goto c
}
i=int64(uint64(z)>>(uint(base.I64_extend_i32_u(r*7))%64))
l=r+1
f=B
k:if uint64(i)<128{goto l
}
*_i32(a,uint32(e))=l
C=1
s=f+C
*_i32(a,uint32(l2))=s
V=base.I32_wrap_i64(i)|128
*_u8(a,uint32(l1+f))=uint8(V)
if s!=l3{i=int64(uint64(i)>>7)
l=l+C
f=s
goto k
}
if e==k+12{goto m
}
D=0
n:n=D
e:if n!=0{c=n
goto b
}
E=Fn37643(m,d+12,l0)
a=m.M
W=m.ExcPending
if W!=0{goto f
}
if E!=0{c=E
goto b
}
N=int64(*_u32(a,uint32(d)+12))
X=m.G0
o=X-16
*_i32(a,uint32(o)+12)=0
F=11
G= *_i32(a,uint32(l2))
if uint32(l3)<=uint32(G){goto o
}
if N<0{w=F
goto d
}
g=o+12
u= *_i32(a,uint32(g))
if 8<uint32(u){w=F
goto d
}
j=int64(uint64(N)>>(uint(base.I64_extend_i32_u(u*7))%64))
p=u+1
h=G
p:if uint64(j)<128{goto q
}
*_i32(a,uint32(g))=p
H=1
v=h+H
*_i32(a,uint32(l2))=v
Y=base.I32_wrap_i64(j)|128
*_u8(a,uint32(l1+h))=uint8(Y)
if v!=l3{j=int64(uint64(j)>>7)
p=p+H
h=v
goto p
}
if g==o+12{goto r
}
I=0
s:q=I
g:if q!=0{c=q
goto b
}
Z= *_i32(a,uint32(d)+12)
J= *_i32(a,uint32(l2))
if uint32(l3-J)<uint32(Z){c=11
goto b
}
K=11
O= *_i64(a,uint32(l0))
P=O-3
if 30<uint64(P){goto t
}
switch base.I32_wrap_i64(P)-1{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
case 4:goto y
case 5:goto z
case 6:goto A
case 7:goto B
case 8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28:x=K
goto h
case 29:goto C
default:}
b=26772896
a:L= *_i32(a,uint32(b)+28)
if L==0{y=0
goto D
}
aa= *_i32(a,uint32(l0)+8)
ab=m.T0[L].(func(*base.Module,int32,int32)int32)(m,aa,l1+J)
a=m.M
ac=m.ExcPending
if ac!=0{goto f
}
x=ab
h:y=x
D:if y!=0{c=y
goto b
}
ad= *_i32(a,uint32(l2))
ae= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l2))=ad+ae
c=0
b:m.G0=d+16
return c
i:base.Wasm_trap_unreachable()
for{}
j:n=11
goto e
c:n=t
goto e
l: *_i32(a,uint32(e))=l
*_i32(a,uint32(l2))=f+1
*_u8(a,uint32(l1+f))=uint8(i)
t=base.B2i32(e!=k+12)
goto c
m:D=11
goto n
f:return 0
o:q=11
goto g
d:q=w
goto g
q: *_i32(a,uint32(g))=p
*_i32(a,uint32(l2))=h+1
*_u8(a,uint32(l1+h))=uint8(j)
w=base.B2i32(g!=o+12)
goto d
r:I=11
goto s
t:Q=O-4611686018427387905
if 1<uint64(Q){x=K
goto h
}
if base.I32_wrap_i64(Q)-1!=0{b=26772544
goto a
}
b=26772576
goto a
C:b=26772608
goto a
u:b=26772640
goto a
v:b=26772672
goto a
w:b=26772704
goto a
x:b=26772736
goto a
y:b=26772768
goto a
A:b=26772800
goto a
z:b=26772832
goto a
B:b=26772864
goto a
}
func Fn37703(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var J,g,K,h,L,N,O,s,t,i,P,u,v,Q,R,w int32
var j,k,x,l,y,z,c,A,S,n,b,B,o,T,U,C int32
var V,W,D,X,Y,p,d,e int32
var E,q,F,G,Z,r,H,aa,I,ab,f int64
J=m.G0
g=J-16
m.G0=g
if uint64(l2)<=4294967295{goto f
}
g:h= *_i32(a,uint32(l0))
if h!=0{goto h
}
i:e=0
b:m.G0=g+16
return e
j:L=int32(*_u16(a,uint32(l0)+104))
if L!=14{d=l1
f=l2
goto a
}
N=int32(*_u8(a,uint32(l0)+4))
if N!=0{d=l1
f=l2
goto a
}
O= *_i32(a,uint32(l0)+124)
if O!=0{d=l1
f=l2
goto a
}
s=int32(*_u8(a,uint32(l0)+123))
E=9-base.I64_extend_i32_u(s)
if uint64(E)<uint64(l2){goto k
}
q=l2
l:t=base.I32_wrap_i64(q)
i=t&255
if i!=0{goto m
}
n:P=int32(*_u8(a,uint32(l0)+123))
u=P+t
*_u8(a,uint32(l0)+123)=uint8(u)
F=l2-q&255
v=l1+i
if u&255!=9{d=v
f=F
goto a
}
Q=int32(*_u8(a,uint32(l0)+108))
if Q==5{goto o
}
p:w=0
j= *_i32(a,uint32(l0))
if j!=0{goto q
}
r:e=w
goto b
f:K= *_i32(a,uint32(l0)+20)
if K==0{goto j
}
goto g
h: *_i32(a,uint32(h)+4)=0
*_i32(a,uint32(h))=18
goto i
a: *_i32(a,uint32(l0)+16)=d
*_u32(a,uint32(l0)+20)=uint32(f)
e=1
goto b
k:q=E
goto l
m:base.MemoryCopy(m,l0+s+106,l1,i)
goto n
s:k=l0+115
G=8
x=0
if k==0{goto t
}
z=Fn38022(m,24)
a=m.M
if z==0{n=x
goto c
}
c=z
A=k
u: *_i64(a,uint32(c)+16)=0
*_i64(a,uint32(c)+8)=G
*_i32(a,uint32(c)+4)=A
S=1
*_u8(a,uint32(c))=uint8(S)
*_u8(a,uint32(c)+1)=uint8(base.B2i32(k==0))
n=c
c:b=n
v:if b==0{goto w
}
Z= *_i64(a,uint32(l0)+128)
T=int32(*_u8(a,uint32(b)))
if T!=1{goto d
}
r= *_i64(a,uint32(b)+16)
if 18446744073709551607<uint64(r){goto d
}
H=r+8
aa= *_i64(a,uint32(b)+8)
if uint64(H)<=uint64(aa){goto x
}
d:U=0
*_u8(a,uint32(b))=uint8(U)
e:if b!=0{goto y
}
z:I=0
*_i64(a,uint32(l0)+40)=I
*_i32(a,uint32(l0)+36)=1
*_i64(a,uint32(l0)+24)=I
*_i32(a,uint32(l0)+20)=13
*_i32(a,uint32(l0)+16)=l0+110
*_i32(a,uint32(l0)+32)=g+15
D=0
X=Fn37548(m,l0+16,D)
a=m.M
Y=m.ExcPending
if Y!=0{goto A
}
if X==0{goto B
}
C:p= *_i32(a,uint32(l0))
if p!=0{goto D
}
E:e=D
goto b
o:R=int32(*_u8(a,uint32(l0)+109))
if R==0{goto s
}
goto p
q: *_i32(a,uint32(j)+4)=w
*_i32(a,uint32(j))=31
goto r
t:l=Fn38022(m,base.I32_wrap_i64(G))
a=m.M
if l==0{n=x
goto c
}
y=Fn38022(m,24)
a=m.M
if y!=0{c=y
A=l
goto u
}
Fn38023(m,l)
a=m.M
b=0
goto v
w:B=0
o= *_i32(a,uint32(l0))
if o!=0{goto F
}
G:e=B
goto b
F: *_i32(a,uint32(o)+4)=B
*_i32(a,uint32(o))=14
goto G
x:C= *_i32(a,uint32(b)+4)
if C==0{goto e
}
*_i64(a,uint32(b)+16)=H
*_i64(a,uint32(C+base.I32_wrap_i64(r)))=Z
goto e
y:V=int32(*_u8(a,uint32(b)+1))
if V==1{goto H
}
I:Fn38023(m,b)
a=m.M
goto z
H:W= *_i32(a,uint32(b)+4)
Fn38023(m,W)
a=m.M
goto I
J: *_i32(a,uint32(l0)+124)=2
d=v
f=F
goto a
A:return 0
B:ab= *_i64(a,uint32(l0)+40)
if ab==0{goto J
}
goto C
D: *_i32(a,uint32(p)+4)=0
*_i32(a,uint32(p))=31
goto E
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
