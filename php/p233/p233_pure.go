//go:build !arm64 && !amd64

package p233
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p232"
"math"
"unsafe"
)
func Fn269(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,y,b,g,h,z,c,A,B,i,j,C,d,D,e,E int32
var k,F,G,l,n,o,p,q,r,s,H,t,I,u,J,K int32
var v,w,L,N,O,P int32
var x,Q,R,S int64
f=0
y=m.G0
b=y-16
m.G0=b
x=0
*_i64(a,uint32(b)+8)=x
*_i64(a,uint32(b))=x
g= *_i32(a,uint32(l0)+28)
if uint32(g-3)<=4294967293{goto e
}
c=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==6{goto f
}
i=1
j=Fn11520(m,c,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if j!=0{d=j
goto d
}
l=c
n=i
o=4
g:p=9
q=o
r=l
s=n
h:Fn11503(m,p,s,0,q,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+16
return
c:t= *_i32(a,uint32(l0)+16)
I= *(*int32)(unsafe.Add(a,_consts[0]))
if t!=0{goto i
}
u=I
j:J=Fn11547(m,l1,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto b
}
v= *_i32(a,uint32(l1))
*_i32(a,uint32(v-24))=0
w=v-32
L= *(*int32)(unsafe.Add(a,_consts[1]))
N=Fn270(m,w,L,d+20,D,b+8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto b
}
R= *_i64(a,uint32(b))
S= *_i64(a,uint32(b)+8)
Fn271(m,w,R,S)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
e:h=1
Fn11502(m,h,2)
a=m.M
z=m.ExcPending
if z==0{p=h
q=0
r=f
s=f
goto h
}
a:return
d:D= *_i32(a,uint32(d)+16)
if g==1{goto c
}
e=l0- -64
E=int32(*_u8(a,uint32(l0)+72))
if E==4{goto k
}
k=2
F=Fn11526(m,e,b,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto c
}
l=e
n=k
o=0
goto g
f:B= *_i32(a,uint32(c))
d=B
goto d
k:Q= *_i64(a,uint32(e))
*_i64(a,uint32(b))=Q
goto c
i:u=t
goto j
}
func Fn680(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var g,h,i,j,H,t,a,u,v,k,l,w,I,x,n,y int32
var z,o,A,B,c,C,d,e,f,J,K,L,N,p,D,E int32
var q,r,F,s,G,O,P int32
g=0
h= *(*int32)(unsafe.Add(b,_consts[2]))
if h<=g{q=l0
r=g
goto a
}
i=g
j=10256672
b:H= *(*int32)(unsafe.Add(b,uint32(j)))
if l0<=H{a=i
goto c
}
t=i+1
if h!=t{i=t
j=j+4
goto b
}
a=h
c:u=l1+a
if a<=0{F=l0
s=a
G=u
goto d
}
v=a&3
if v==0{goto e
}
k=l0
l=a
w=v
f:I=k&63|128
*(*uint8)(unsafe.Add(b,uint32(l1+l)))=uint8(I)
x=1
n=l-x
y=int32(uint32(k)>>6)
z=w-x
if z!=0{k=y
l=n
w=z
goto f
}
o=y
A=n
B=l1+n
g:if uint32(a)<4{q=o
r=a
goto a
}
c=o
C=A+4
d=B
h:e=63
f=128
J=c&e|f
*(*uint8)(unsafe.Add(b,uint32(d)))=uint8(J)
K=int32(uint32(c)>>6)&e|f
*(*uint8)(unsafe.Add(b,uint32(d-1)))=uint8(K)
L=int32(uint32(c)>>12)&e|f
*(*uint8)(unsafe.Add(b,uint32(d-2)))=uint8(L)
N=int32(uint32(c)>>18)&e|f
*(*uint8)(unsafe.Add(b,uint32(d-3)))=uint8(N)
p=4
D=int32(uint32(c)>>24)
E=C-p
if p<E{c=D
C=E
d=d-p
goto h
}
q=D
r=a
a:F=q
s=r
G=l1
d:O= *(*int32)(unsafe.Add(b,uint32(s<<2)+uint32(_consts[3])))
P=O|F
*(*uint8)(unsafe.Add(b,uint32(G)))=uint8(P)
return s+1
e:o=l0
A=a
B=u
goto g
}
func Fn775(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,j,u,v,c,w,x,k,y,b,l,z,n,A,d,e int32
var o,p,f,B,C,D,E,F,g,h,q,r,G,H,I,i int32
var s,J,K,L int32
t=m.G0
j=t-16
m.G0=j
u= *_i32(a,uint32(l0)+28)
if u!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(c-12))
if w!=0{goto d
}
e:k=0
Fn13876(m,k,9048417,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=j+16
return
c:Fn11501(m)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return
f:b= *_i32(a,uint32(c-16))
if b==0{goto g
}
n=int32(*_i16(a,uint32(b)+16))
if 0<n{goto h
}
i:G= *_i32(a,uint32(b)+220)
if G!=0{goto j
}
k:i=c-4
s= *_i32(a,uint32(i))
if s!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=3
goto b
d:x=int32(*_u8(a,uint32(c-8)))
if x!=0{goto f
}
goto e
g:l=0
Fn13876(m,l,9048257,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
h:A= *_i32(a,uint32(b)+100)
d=16
e=A
o=0
p=n
n:f=d+e
B=int32(*_u8(a,uint32(f)+1))
if B&144==0{goto o
}
p:Fn22978(m,f-16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=int32(*_i16(a,uint32(b)+16))
F= *_i32(a,uint32(b)+100)
g=F
h=E
q:q=1
*_u16(a,uint32(d+g))=uint16(q)
r=o+q
if r<h{d=d+40
e=g
o=r
p=h
goto n
}
goto i
o:C= *_i32(a,uint32(f+8))
if C==0{g=e
h=p
goto q
}
goto p
j:H=int32(*_u16(a,uint32(b)+152))
I=H&65532|1
*_u16(a,uint32(b)+152)=uint16(I)
goto k
l:Fn13313(m,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(i))
Fn11459(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(i))=0
goto m
}
func Fn787(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,g,t,h,u,i,e,v,j,w,x,k,l,n,o int32
var y,z,p,A,q,B,C,D,f,E,c,d,F,r,G int32
var H int64
s=m.G0
b=s-16
m.G0=b
*_i64(a,uint32(b)+8)=0
g=1
t= *_i32(a,uint32(l0)+28)
if t!=g{goto d
}
i= *_i32(a,uint32(l0)+16)
e=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto e
}
j=1
w=Fn11526(m,e,b+8,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto c
}
k=j
l=9
n=e
f:o=0
Fn11503(m,l,k,o,o,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+16
return
c:z= *_i32(a,uint32(i-24))
if z!=0{goto g
}
h:q=0
Fn13876(m,q,9048336,q)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
d:h=1
Fn11502(m,h,h)
a=m.M
u=m.ExcPending
if u==0{k=0
l=g
n=0
goto f
}
a:return
e:H= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=H
goto c
i:C= *_i32(a,uint32(p))
D= *_i32(a,uint32(b)+8)
f=Fn22922(m,C,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if f==0{goto j
}
c=Fn37997(m,f)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
r=d+20
if c!=0{goto k
}
l: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
G=0
*_u8(a,uint32(c+r))=uint8(G)
goto b
g:p= *_i32(a,uint32(i-20))
A=int32(*_u8(a,uint32(p)+8))
if A!=0{goto i
}
goto h
j: *_i32(a,uint32(l1)+8)=2
goto b
k:base.MemoryCopy(m,r,f,c)
goto l
}
func Fn848(m*base.Module){a:=m.M
var k,b,l,n,o,f,p,g,q,r,s,t,e,u,c,d int32
var v,h,w,x,y,z int32
var i,j int64
k=m.G0
b=k-16
m.G0=b
i= *(*int64)(unsafe.Add(a,_consts[4]))
if uint64(i)<=1{goto c
}
d:l=Fn812(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
j= *(*int64)(unsafe.Add(a,_consts[4]))
if j==0{goto e
}
f:o=1
*(*uint8)(unsafe.Add(a,_consts[5]))=uint8(o)
f=Fn10974(m,8738873,23,445,base.I32_wrap_i64(j),112)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if f==0{goto b
}
g=Fn11470(m,1,136)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(g)+36)=435
*_i32(a,uint32(g)+32)=436
Fn10979(m,f,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn10975(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[6]))
if e==0{goto b
}
u=int32(*_u8(a,uint32(e)))
if u==0{goto b
}
c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
if c!=0{goto g
}
h:w=0
*_u8(a,uint32(c+h))=uint8(w)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=d
x= *(*int32)(unsafe.Add(a,_consts[4]))
Fn10976(m,b,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn13803(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
c:if base.I32_wrap_i64(i)-1!=0{goto b
}
*(*int64)(unsafe.Add(a,_consts[4]))=16384
goto d
a:return
e: *(*int64)(unsafe.Add(a,_consts[4]))=16384
goto f
g:base.MemoryCopy(m,h,e,c)
goto h
}
func Fn878(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,J,c,K,L,N,O,P,r,Q,R,e,S,i,s,t int32
var u,j,d,v,k,T,U,g,w,V,b,W,l,h,x,y int32
var X,Y,Z,z,A,B,C,n,D,o,p,E,f,F int32
var G,aa,ab,H,ac,ad,ae,q int64
_=S
I= *_i32(a,uint32(l0)+28)
if I!=0{goto j
}
c= *(*int32)(unsafe.Add(a,_consts[7]))
if c==0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[8]))
if K==0{goto k
}
l:Fn910(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
r= *_i32(a,uint32(c))
Q= *_i32(a,uint32(r)+128)
if Q==0{b=r
goto e
}
R=m.G0
e=R-16
m.G0=e
*_i64(a,uint32(e)+8)=0
G=1000000000
S=Fn37745(m,0,G,e+8)
a=m.M
aa= *_i64(a,uint32(e)+8)
ab=base.I64_div_u_s(aa,G)
m.G0=e+16
i= *_i32(a,uint32(c))
s= *_i32(a,uint32(i)+128)
if s==0{b=i
goto e
}
t=s
u=i+128
m:j= *_i32(a,uint32(c))
d=t+j
H= *_i64(a,uint32(c)+24)
if H!=0{goto n
}
ae= *_i64(a,uint32(d)+16)
if ae<=0{goto c
}
g=d
f:w= *_i32(a,uint32(g))
if w!=0{t=w
u=g
goto m
}
V= *_i32(a,uint32(c))
b=V
e:q=0
*_i64(a,uint32(b)+64)=q
*_i64(a,uint32(b)+56)=q
*_i64(a,uint32(b)+48)=q
W= *(*int32)(unsafe.Add(a,_consts[8]))
if W!=0{goto a
}
l=0
h= *_i32(a,uint32(b))
x=h&128
y=h&15
if y==l{o=l
p=l
goto d
}
X=28255056
Y= *(*int32)(unsafe.Add(a,_consts[9]))
if Y!=X{goto o
}
p:Z= *(*int32)(unsafe.Add(a,_consts[10]))
z= *_i32(a,uint32(b)+4)
if Z!=z&1073741823{goto g
}
if h&3!=1{goto h
}
A= *_i32(a,uint32(b)+20)
if A==0{goto h
}
*_i32(a,uint32(b)+20)=A-1
a: *_i32(a,uint32(l1)+8)=3
return
j:Fn11501(m)
a=m.M
J=m.ExcPending
if J==0{return
}
b:return
k:L= *_i32(a,uint32(c))
N=Fn876(m,L)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N==0{goto a
}
goto l
c:v= *_i32(a,uint32(d)+4)
k= *_i32(a,uint32(d))
*_i32(a,uint32(v+j))=k
if k!=0{goto q
}
r:T= *_i32(a,uint32(c)+8)
Fn924(m,T,d)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
g=u
goto f
n:ac= *_i64(a,uint32(d)+16)
if ac<=0{goto c
}
ad= *_i64(a,uint32(d)+48)
if H<ab-ad{goto c
}
g=d
goto f
q: *_i32(a,uint32(j+k)+4)=v
goto r
g:goto a
d:E=b+4
s:f= *_i32(a,uint32(E))
if f==f{goto t
}
F=f
u: *_i32(a,uint32(E))=F
if f!=f{goto s
}
if y==0{goto i
}
if x==0{goto i
}
*_i32(a,uint32(p)+80)=0
i:goto g
o:Fn37797(m)
a=m.M
goto p
h:if x!=0{goto v
}
w:B=z<<1&(h<<29)>>31&2147483647
C= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+16)
*_i32(a,uint32(C))=n
D=28255056
if n==28255128{o=B
p=D
goto d
}
*_i32(a,uint32(n-4))=C
o=B
p=D
goto d
v: *(*int32)(unsafe.Add(a,_consts[11]))=b+16
goto w
t:F=o
goto u
}
func Fn924(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,f,i,t,N,O,P,Q,b,u,j,k,R,v,d,w int32
var x,S,y,c,g,l,n,z,T,A,o,U,B,V,p,h int32
var C,D,W,X,Y,E,F,G,H,q,I,r,s,J,e,K int32
L=m.G0
f=L-16
m.G0=f
if l1==0{goto a
}
i= *_i32(a,uint32(l0)+20)
if uint32(i)<=uint32(l1){goto g
}
h: *_i32(a,uint32(f))=l1
Fn10898(m,0,1,8696449,f)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
a:m.G0=f+16
return
i:P=Fn876(m,i)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
if P==0{goto a
}
b= *_i32(a,uint32(l0)+20)
u=b+t
j=u-16
k= *_i32(a,uint32(j))
R= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=k+R
v= *_i32(a,uint32(u-12))
if v!=0{goto j
}
c=j
g=k
k:l=c+g
n= *_i32(a,uint32(l)+8)
if n!=0{goto l
}
o=g
m:U= *_i32(a,uint32(b)+40)
*_i32(a,uint32(c)+8)=U
B=c-b
*_i32(a,uint32(b)+40)=B
*_i32(a,uint32(c)+12)=32
*_i32(a,uint32(c+o)+4)=o
V= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b+V)+12)=B
p=0
h= *_i32(a,uint32(b))
C=h&128
D=h&15
if D==p{r=p
s=p
goto b
}
W=28255056
X= *(*int32)(unsafe.Add(a,_consts[9]))
if X!=W{goto n
}
o:Y= *(*int32)(unsafe.Add(a,_consts[10]))
E= *_i32(a,uint32(b)+4)
if Y!=E&1073741823{goto d
}
if h&3!=1{goto e
}
F= *_i32(a,uint32(b)+20)
if F==0{goto e
}
*_i32(a,uint32(b)+20)=F-1
p:goto a
g:t=l1-i
N= *_i32(a,uint32(l0)+12)
if uint32(t)<uint32(N){goto i
}
goto h
c:return
j:d=j-v
w= *_i32(a,uint32(d)+12)
x= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b+w)+8)=x
*_i32(a,uint32(b+x)+12)=w
S= *_i32(a,uint32(d))
y=S+k
*_i32(a,uint32(d))=y
c=d
g=y
goto k
l:z= *_i32(a,uint32(l)+12)
*_i32(a,uint32(b+n)+12)=z
*_i32(a,uint32(b+z)+8)=n
T= *_i32(a,uint32(l))
A=T+g
*_i32(a,uint32(c))=A
o=A
goto m
d:goto p
b:J=b+4
q:e= *_i32(a,uint32(J))
if e==e{goto r
}
K=e
s: *_i32(a,uint32(J))=K
if e!=e{goto q
}
if D==0{goto f
}
if C==0{goto f
}
*_i32(a,uint32(s)+80)=0
f:goto d
n:Fn37797(m)
a=m.M
goto o
e:if C!=0{goto t
}
u:G=E<<1&(h<<29)>>31&2147483647
H= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(b)+16)
*_i32(a,uint32(H))=q
I=28255056
if q==28255128{r=G
s=I
goto b
}
*_i32(a,uint32(q-4))=H
r=G
s=I
goto b
t: *(*int32)(unsafe.Add(a,_consts[11]))=b+16
goto u
r:K=r
goto s
}
func Fn1037(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var F,b,n,G,H,I,o,J,h,i,p,q,r,d,s,K int32
var j,L,N,O,t,e,f,P,u,Q,R,S,T,U,V,W int32
var v,X,Y,Z,aa,ab,ac,c,w,x,y,ad,ae,af,z,ag int32
var k,l,A,B,C,g,D,E int32
_=N
F=m.G0
b=F-16
m.G0=b
n=1
G= *(*int32)(unsafe.Add(a,_consts[12]))
if l1==G{d=n
goto b
}
H= *_i32(a,uint32(l1))
I= *_i32(a,uint32(l1)+4)
o=H+I
if o==0{d=n
goto b
}
J= *_i32(a,uint32(l1)+8)
h=J
i=o-1
e:p=int32(*_u8(a,uint32(h)))
q=base.B2i32(p==0)
if p!=0{d=q
goto b
}
r=1
if i!=0{h=h+r
i=i-r
goto e
}
d=q
b:if d!=0{goto d
}
s= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(l1)+4)
j= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b+12))=j
L= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+12)=L+1
N=Fn1036(m,l0,l1,b+12,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
t=l4+K
if uint32(t)<uint32(s){goto f
}
e=t
g:f= *_i32(a,uint32(b)+12)
if l2!=0{goto h
}
v=Fn1054(m,f,l1,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn1045(m,b+12)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+12)=v
Z=Fn1061(m,l0,v,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn1045(m,l3)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l3))=Z
Fn1045(m,b+12)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
i:c= *_i32(a,uint32(l3))
w= *_i32(a,uint32(c)+4)
if uint32(l4)<uint32(w){goto j
}
x=w
k: *_i32(a,uint32(c)+4)=x
y=1
ad= *(*int32)(unsafe.Add(a,_consts[12]))
if c==ad{g=y
goto c
}
ae= *_i32(a,uint32(c))
af= *_i32(a,uint32(c)+4)
z=ae+af
if z==0{g=y
goto c
}
ag= *_i32(a,uint32(c)+8)
k=ag
l=z-1
l:A=int32(*_u8(a,uint32(k)))
B=base.B2i32(A==0)
if A!=0{g=B
goto c
}
C=1
if l!=0{k=k+C
l=l-C
goto l
}
g=B
c:if g==0{goto d
}
D= *_i32(a,uint32(l3))
E=0
*_i32(a,uint32(D)+16)=E
*_i32(a,uint32(D)+4)=E
d:m.G0=b+16
return d^1
a:return 0
f:e=s
goto g
h:P= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=P+1
u=Fn1054(m,f,l1,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn1045(m,b+12)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+12)=u
S=Fn1061(m,l0,u,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn1045(m,l3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l3))=S
Fn1045(m,b+12)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn1045(m,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l2))=f
goto i
j:x=l4
goto k
}
func Fn1042(m*base.Module,l0 int64)int32{a:=m.M
var l,ab,ac,f,n,h,ad,z,e,o,A,p,q,B,ae,af int32
var r,C,D,E,F,G,b,c,ag,d,ah,H,ai,aj,I,ak int32
var al,J,am,an,K,ao,ap,L,aq,ar,N,as,at,O,au,av int32
var P,Q,s,g,t,u,aw,ax,v,R,S,i,T,U,V,w int32
var ay int32
var W,j,x,az,X,Y,aA,Z,k,y,aa,aB,aC,aD,aE int64
if l0==0{w= *(*int32)(unsafe.Add(a,_consts[12]))
ay= *_i32(a,uint32(w)+12)
*_i32(a,uint32(w)+12)=ay+1
return w
}
if l0==int64(-9223372036854775807-1){goto d
}
W=l0>>63
j=l0^W-W
s= -1
x=j
e:g=s+1
az=base.I64_div_u_s(x,int64(10))
if 9<uint64(x){s=g
x=az
goto e
}
t=s+2
u=Fn1044(m,t,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if t==0{goto b
}
ax= *_i32(a,uint32(u)+8)
v=ax+g
if g&1!=0{goto f
}
X=10
Y=base.I64_div_u_s(j,X)
aA=j-Y*X
*_u8(a,uint32(v))=uint8(aA)
Z=Y
R=g
S=v
g:if g==0{goto b
}
i=S-2
k=Z
T=R
h:y=10
aa=base.I64_div_u_s(k,y)
aB=base.I64_rem_u_s(aa,y)
*_u8(a,uint32(i))=uint8(aB)
aC=k-aa*y
*_u8(a,uint32(i+1))=uint8(aC)
U=2
aD=base.I64_div_u_s(k,int64(100))
V=T-U
if V!=0{i=i-U
k=aD
T=V
goto h
}
b:aE=int64(uint64(l0)>>63)
*_u32(a,uint32(u)+16)=uint32(aE)
return u
d:l=Fn1044(m,19,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l)+8)
f=9369666
n=ac
h=9369647
i:ad= *_i32(a,uint32(h))
*_i32(a,uint32(n))=ad^808464432
z=4
e=h+z
o=n+z
if uint32(h+8)<=uint32(f){n=o
h=e
goto i
}
if uint32(f)<=uint32(e){goto c
}
A=(f-e)&7
if A==0{goto j
}
p=o
q=e
B=A
k:ae=int32(*_u8(a,uint32(q)))
af=ae^48
*_u8(a,uint32(p))=uint8(af)
r=1
C=q+r
D=p+r
E=B-r
if E!=0{p=D
q=C
B=E
goto k
}
F=D
G=C
l:if 4294967288<uint32(e-f){goto c
}
b=F
c=G
m:ag=int32(*_u8(a,uint32(c)))
d=48
ah=ag^d
*_u8(a,uint32(b))=uint8(ah)
H=1
ai=int32(*_u8(a,uint32(c+H)))
aj=ai^d
*_u8(a,uint32(b+H))=uint8(aj)
I=2
ak=int32(*_u8(a,uint32(c+I)))
al=ak^d
*_u8(a,uint32(b+I))=uint8(al)
J=3
am=int32(*_u8(a,uint32(c+J)))
an=am^d
*_u8(a,uint32(b+J))=uint8(an)
K=4
ao=int32(*_u8(a,uint32(c+K)))
ap=ao^d
*_u8(a,uint32(b+K))=uint8(ap)
L=5
aq=int32(*_u8(a,uint32(c+L)))
ar=aq^d
*_u8(a,uint32(b+L))=uint8(ar)
N=6
as=int32(*_u8(a,uint32(c+N)))
at=as^d
*_u8(a,uint32(b+N))=uint8(at)
O=7
au=int32(*_u8(a,uint32(c+O)))
av=au^d
*_u8(a,uint32(b+O))=uint8(av)
P=8
Q=c+P
if Q!=f{b=b+P
c=Q
goto m
}
c: *_i32(a,uint32(l)+16)=1
return l
a:return 0
j:F=o
G=e
goto l
f:Z=j
R=t
S=v+1
goto g
}
func Fn1093(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,c,f,g,h,q,i,r,s,t,j,k,u int32
var d,v,w,x,y,z,A,B,C,D,E,F,G int32
var l,e,H int64
n=m.G0
b=n-32
m.G0=b
o=Fn13254(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=o
c=l0<<5
f= *_i32(a,uint32(c)+uint32(_consts[13]))
g=f+1
h=Fn13257(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=h
i=Fn13257(m,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=i
Fn13263(m,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn13263(m,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
j=1
if f<=j{goto b
}
k=f
c:u= *_i32(a,uint32(c)+uint32(_consts[14]))
d=4
l=0
d:e=l+1
v= *_i32(a,uint32(d+u))
Fn11563(m,b+16,e,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(c)+uint32(_consts[15]))
y= *_i32(a,uint32(x+d))
Fn11563(m,b,e,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e!=base.I64_extend_i32_u(k){d=d+4
l=e
goto d
}
Fn11557(m,l1,8574611,6,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn11557(m,l1,8574605,12,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
H=int64(*_i32(a,uint32(c)+uint32(_consts[16])))
Fn11550(m,l1,8822857,14,H)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(c)+uint32(_consts[17]))
Fn11555(m,l1,8934164,7,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(c)+uint32(_consts[18]))
Fn11555(m,l1,8788231,9,F)
a=m.M
G=m.ExcPending
if G==0{m.G0=b+32
return
}
a:return
b:k=j
goto c
}
func Fn1148(m*base.Module,l0 int32){a:=m.M
var i,j,k,l,n,o,p,q,c,g,r,f,d,s,e,h int32
var t,u int32
var b int64
i=Fn11470(m,1,112)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+184)=i
k=Fn11470(m,1,56)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+8)=k
n=Fn11470(m,1,56)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+12)=n
p=Fn11470(m,1,48)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=0
*_i64(a,uint32(l0)+40)=b
*_i32(a,uint32(l0)+16)=p
*_i64(a,uint32(l0)+48)=b
c=0
*_i32(a,uint32(l0)+56)=c
*_i64(a,uint32(l0)+60)=b
*_i64(a,uint32(l0)+68)=b
*_i32(a,uint32(l0)+76)=c
*_i64(a,uint32(l0)+80)=b
*_i64(a,uint32(l0)+88)=b
*_i32(a,uint32(l0)+96)=c
*_i64(a,uint32(l0)+100)=b
*_i64(a,uint32(l0)+108)=b
*_i32(a,uint32(l0)+116)=c
*_i64(a,uint32(l0)+120)=b
*_i64(a,uint32(l0)+128)=b
*_i32(a,uint32(l0)+136)=c
*_i32(a,uint32(l0)+156)=c
*_i64(a,uint32(l0)+148)=b
*_i64(a,uint32(l0)+140)=b
*_i32(a,uint32(l0)+176)=c
*_i64(a,uint32(l0)+168)=b
*_i64(a,uint32(l0)+160)=b
g=Fn11434(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(g))=1
*_i32(a,uint32(l0)+460)=g
f=0
base.MemoryFill(m,l0+192,f,int32(264))
d= *_i32(a,uint32(l0)+184)
*_u8(a,uint32(d)+20)=uint8(f)
*_i32(a,uint32(d)+16)=691
*_i32(a,uint32(d)+12)=4
*_i32(a,uint32(d)+8)=f
*_i64(a,uint32(d))=0
s= *_i32(a,uint32(l0)+184)
e=s+28
h=0
*_u8(a,uint32(e)+20)=uint8(h)
*_i32(a,uint32(e)+16)=692
*_i32(a,uint32(e)+12)=4
*_i32(a,uint32(e)+8)=h
*_i64(a,uint32(e))=0
t= *_i32(a,uint32(l0)+184)
Fn13253(m,t+56,4,693,0)
a=m.M
u=m.ExcPending
if u==0{*_i32(a,uint32(l0)+472)=0
return
}
a:return
}
func Fn1157(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var X,b,k,Y,l,n,o,w,x,Z,aa,ab,y,ac,p,z int32
var A,B,C,ad,q,D,f,ae,af,E,ag,r,ah,F,s,G int32
var ai,aj,H,I,c,ak,d,J,al,K,am,L,N,t,e,u int32
var g,O,v,P,Q,h,i,R,S,an,T,j,ao,ap,U,aq int32
var V,W int32
var ar int64
X=m.G0
b=X-32
m.G0=b
k=base.I32_wrap_i64(l1)
Y=Fn37997(m,l2)
a=m.M
if Y!=l3{goto g
}
ap= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=l2
U=Fn25061(m,ap,k,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto d
}
*_i32(a,uint32(l0)+452)=U
if U!=0{goto h
}
V=0
i:W=V
j:m.G0=b+32
return W
g:l=0
n= *(*int32)(unsafe.Add(a,_consts[19]))
if n==l{q=l
goto e
}
o= *_i32(a,uint32(n)+12)
w=int32(*_u8(a,uint32(o)))
if w==1{C=o
goto f
}
x= *_i32(a,uint32(n))
Z=int32(*_u8(a,uint32(x)+24))
if Z&252==204{goto k
}
p=o
z=w
l:switch z-1{case 0:C=p
goto f
case 1:goto m
default:q=l
}
e:D=q
n:if k!=0{goto o
}
p:r=0
q:if r!=0{goto r
}
F=9244252
s= *(*int32)(unsafe.Add(a,_consts[20]))
G= *_i32(a,uint32(s)+20)
if G==0{j=F
goto b
}
ai= *_i32(a,uint32(s)+8)
aj= *_i32(a,uint32(s)+16)
H=G
I=0
c=aj
s:if ai&4!=0{goto t
}
ak= *_i32(a,uint32(c)+24)
d=ak
J=c+32
u:al=int32(*_u8(a,uint32(c)+8))
if al==0{goto a
}
if d==0{goto a
}
K= *_i32(a,uint32(c))
am=int32(*_u8(a,uint32(K)+8))
if am!=4{goto a
}
L=9155547
N=int32(*_u8(a,uint32(d+20)))
if N==0{goto v
}
t=d+21
e=L
u=7
g=N
w:O=int32(*_u8(a,uint32(e)))
if g!=O{h=e
i=g
goto c
}
if O==0{h=e
i=g
goto c
}
if u==0{h=e
i=g
goto c
}
v=1
P=e+v
Q=int32(*_u8(a,uint32(t)))
if Q!=0{t=t+v
e=P
u=u-v
g=Q
goto w
}
h=P
i=0
c:R=h
S=i
x:an=int32(*_u8(a,uint32(R)))
if S-an!=0{goto a
}
ar= *_i64(a,uint32(K))
if ar==l1{goto y
}
a:T=H-1
if T!=0{H=T
I=d
c=J
goto s
}
j=F
b: *_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b)+16)=D
Fn13880(m,8582072,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto d
}
W= -1
goto j
f:ad= *_i32(a,uint32(C)+8)
q=ad+20
goto e
m:A= *_i32(a,uint32(p)+8)
if A!=0{goto z
}
B=8749315
A:D=B
goto n
k:aa= *(*int32)(unsafe.Add(a,_consts[21]))
ab= *_i32(a,uint32(x)+16)
y= *_i32(a,uint32(aa+ab<<2))
ac=int32(*_u8(a,uint32(y)))
p=y
z=ac
goto l
z:B=A+20
goto A
o:f=24595216
B:ae= *_i32(a,uint32(f+4))
if ae!=k{goto C
}
af=int32(*_u8(a,uint32(f+12)))
if af&1==0{r=f
goto q
}
C:E=f+16
ag= *_i32(a,uint32(E))
if ag!=0{f=E
goto B
}
goto p
r:ah= *_i32(a,uint32(r))
j=ah
goto b
y:j=d+28
goto b
t:d=I
J=c+16
goto u
v:R=L
S=0
goto x
d:return 0
h:V= -1
goto i
}
func Fn1197(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,S,c,A,T,B,U,C,d,b,V,k,e,W,D,X int32
var l,n,E,F,G,f,H,g,I,Y,o,h,Z,J,aa,ab int32
var K,L,p,q,i,ac,N,ad,ae,af,ag,O,r,P,s,Q int32
var t,ah,u,R,ai,v,w,x,y,z,aj int32
_=af
j=0
S=m.G0
c=S-16
m.G0=c
A=1
T= *_i32(a,uint32(l0)+28)
if T!=A{goto f
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[22]))
V=int32(*_u8(a,uint32(l0)+56))
if V==8{goto g
}
u=b
h:R=1
if u==0{goto i
}
ai= *_i32(a,uint32(u)+4)
v=R
w=3
x=d
y=ai+20
z=0
c:Fn11503(m,w,v,y,z,x)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d:m.G0=c+16
return
f:B=1
Fn11502(m,B,B)
a=m.M
U=m.ExcPending
if U==0{C=0
v=C
w=A
x=j
y=j
z=C
goto c
}
a:return
g:k= *_i32(a,uint32(d))
if b==0{o=k
goto e
}
e= *_i32(a,uint32(k)+16)
if e==b{o=k
goto e
}
W=int32(*_u8(a,uint32(b)+16))
if W&1!=0{goto j
}
G=e
k:f= *_i32(a,uint32(G)+8)
H=base.B2i32(f==b)
if f==b{g=H
goto b
}
if f!=0{G=f
goto k
}
g=H
b:I=g
l:if I==0{goto m
}
Y= *_i32(a,uint32(d))
o=Y
e:h=o-52
Z= *_i32(a,uint32(h)+8)
J=Fn13257(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=J
Fn13263(m,J)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
K=c+12
if K!=0{goto n
}
L=h+24
o:p= *_i32(a,uint32(h))
*_i32(a,uint32(L))=p
if p!=0{goto p
}
q=0
q:if q==0{goto d
}
i=q
r:ac=int32(*_u8(a,uint32(i)+9))
if ac!=0{goto s
}
t:ae= *_i32(a,uint32(l1))
af=Fn13301(m,ae,i)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
O=c+12
if O!=0{goto u
}
r=h+24
v:P= *_i32(a,uint32(r))
if P==0{goto w
}
s= *_i32(a,uint32(P))
*_i32(a,uint32(r))=s
if s!=0{goto x
}
Q=0
y:t=Q
z:if t!=0{i=t
goto r
}
goto d
m:ah= *(*int32)(unsafe.Add(a,_consts[22]))
u=ah
goto h
j:D= *_i32(a,uint32(e)+312)
if D==0{goto A
}
X= *_i32(a,uint32(e)+328)
l=X
n=D-1
B:E= *_i32(a,uint32(l))
F=base.B2i32(E==b)
if E==b{g=F
goto b
}
if n!=0{l=l+4
n=n-1
goto B
}
g=F
goto b
A:I=0
goto l
n:L=K
goto o
p:q=p+8
goto q
s:N= *_i32(a,uint32(i))
ad= *_i32(a,uint32(N))
*_i32(a,uint32(N))=ad+1
goto t
u:r=O
goto v
w:t=0
goto z
x:Q=s+8
goto y
i:v=R
w=9
x=d
y=j
z=18
goto c
}
func Fn1291(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,ak,A,al,am,an,ao,ap,aq,ar,c,n,as,at,au,i int32
var e,o,B,C,D,av,E,F,G,H,I,p,J,K,L,N int32
var aw,O,q,f,P,ax,ay,b,r,Q,az,aA,s,t,u,R int32
var S,T,v,U,w,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL int32
var aM,aN,aO,aP,j,g,x,V,W,X,aQ,Y,Z,aa,ab,ac int32
var y,ad,ae,af,ag,aR,ah,z,h,ai,aS,aT,k,aj,aU,aV int32
var aW,aX,aY,aZ,d,a0 int32
var a1 int64
_,_,_,_,_=an,aC,aH,aK,aV
l= *_i32(a,uint32(l1)+4)
ak= *_i32(a,uint32(l1))
A=Fn11452(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+8)
an=Fn11225(m,am,0,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0)+8)
aq=Fn11213(m,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{d=A
goto b
}
c=A
n=1024
i:as= *_i32(a,uint32(l0)+8)
at=Fn11221(m,as,c,15,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{d=c
goto b
}
i=c
c:e=i+1
o=int32(*_i8(a,uint32(i)))
B=o&255
if B==32{i=e
goto c
}
if 4294967290<uint32(o-14){i=e
goto c
}
C=1
switch B-43{case 0:D=C
goto d
default:case 2:goto j
}
E=e-1
F=o
G=C
k:H=0
I=F-48
if uint32(I)<=9{goto l
}
q=H
m:if G!=0{goto n
}
f=q
o:if uint32(n)<=uint32(f){goto p
}
b=c
r=n
q:Q= *_i32(a,uint32(l0)+8)
a1= *_i64(a,uint32(Q)+120)
az=Fn11211(m,Q,b,f)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=l{goto e
}
s=0
if l==s{w=s
goto f
}
t=b
u=ak
R=l
r:S=int32(*_u8(a,uint32(t)))
T=int32(*_u8(a,uint32(u)))
if S==T{goto s
}
w=S-T
f:if w!=0{goto e
}
aB= *_i32(a,uint32(l0)+8)
aC=Fn11225(m,aB,a1&4294967295,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l0)+8)
Fn11215(m,aE,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l0)+8)
aH=Fn11223(m,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0)+8)
aK=Fn11225(m,aJ,0,2)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn11415(m,b)
a=m.M
aM=m.ExcPending
if aM==0{return 0
}
a:return 0
b:Fn11415(m,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
return-1
t:d=k
goto b
d:av=int32(*_i8(a,uint32(e)))
E=e
F=av
G=D
goto k
j:D=0
goto d
l:p=E+1
J=I
K=H
u:L=10
N=K*L-J
aw=int32(*_i8(a,uint32(p)))
O=aw-48
if uint32(O)<uint32(L){p=p+1
J=O
K=N
goto u
}
q=N
goto m
n:f=0-q
goto o
p:if 4294966271<uint32(f){d=c
goto b
}
P=f+1024
ax=Fn11463(m,c,P)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b=ax
r=P
goto q
e:aN= *_i32(a,uint32(l0)+8)
aO=Fn11221(m,aN,b,15,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{d=b
goto b
}
j=b
g:g=j+1
x=int32(*_i8(a,uint32(j)))
V=x&255
if V==32{j=g
goto g
}
if 4294967290<uint32(x-14){j=g
goto g
}
W=1
switch V-43{case 0:X=W
goto h
default:case 2:goto v
}
Y=g-1
Z=x
aa=W
w:ab=0
ac=Z-48
if uint32(ac)<=9{goto x
}
z=ab
y:if aa!=0{goto z
}
h=z
A:if uint32(r)<=uint32(h){goto B
}
k=b
aj=r
C:aU= *_i32(a,uint32(l0)+8)
aV=Fn11211(m,aU,k,h)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(l0)+8)
aY=Fn11213(m,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{c=k
n=aj
goto i
}
goto t
s:v=1
U=R-v
if U!=0{t=t+v
u=u+v
R=U
goto r
}
w=s
goto f
h:aQ=int32(*_i8(a,uint32(g)))
Y=g
Z=aQ
aa=X
goto w
v:X=0
goto h
x:y=Y+1
ad=ac
ae=ab
D:af=10
ag=ae*af-ad
aR=int32(*_i8(a,uint32(y)))
ah=aR-48
if uint32(ah)<uint32(af){y=y+1
ad=ah
ae=ag
goto D
}
z=ag
goto y
z:h=0-z
goto A
B:if 4294966271<uint32(h){d=b
goto b
}
ai=h+1024
aS=Fn11463(m,b,ai)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
k=aS
aj=ai
goto C
}
func Fn1356(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,C,c,n,D,o,E,d,F,G,p,q,H,r,s,t int32
var u,I,e,v,f,w,J,K,L,g,b,x,y,h,N,i int32
var z,O,P,Q,R,S,j,T,U,V,A,W,X,Y,B,Z int32
var aa,k,ab,ac int32
l=0
C=m.G0
c=C-16
m.G0=c
n=1
D= *_i32(a,uint32(l0)+28)
if D!=n{goto e
}
d=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==6{goto f
}
p=1
q=Fn11520(m,d,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if q!=0{e=q
goto c
}
r=9
s=d
t=p
u=4
g:Fn11503(m,r,t,0,u,s)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:m.G0=c+16
return
c:v= *_i32(a,uint32(l0)+16)
f=v-16
w= *_i32(a,uint32(f))
if w==0{goto h
}
g= *_i32(a,uint32(w))
b=e+20
if b==0{goto i
}
x=1
y=0
h=Fn15204(m,b,-1,y)
a=m.M
if h==y{i=x
goto d
}
if b==h{i=x
goto d
}
N=int32(*_u8(a,uint32(h)))
i=base.B2i32(N&255!=0)
d:z=i
j:if z!=0{goto k
}
P= *_i32(a,uint32(g)+4)
if P==13{goto l
}
B=0
Z=Fn15378(m,g,B,b,B)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
k=Z
m:if k==0{goto n
}
Fn1735(m,k,l1,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:o=1
Fn11502(m,o,o)
a=m.M
E=m.ExcPending
if E==0{r=n
s=l
t=l
u=0
goto g
}
a:return
f:G= *_i32(a,uint32(d))
e=G
goto c
h:J= *_i32(a,uint32(v)+16)
K= *_i32(a,uint32(J)+4)
*_i32(a,uint32(c))=K
Fn13876(m,0,9202913,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
i:z= -1
goto j
k:Fn1428(m,5,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
l:Q= *_i32(a,uint32(f)+4)
R= *_i32(a,uint32(Q)+12)
S= *_i32(a,uint32(e)+16)
j=Fn13711(m,b,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn1570(m,R+8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if j!=0{goto o
}
A=b
p:W=Fn15380(m,g,U,A,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn11415(m,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
k=W
goto m
o:A=j
goto p
n:Fn1428(m,11,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
goto b
}
func Fn1387(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,n,b,o,p,q,r,s,c,e,t,u,v,f,g,h int32
var i,j,w,x,y,z,k,A,B,C,D,E,F,G int32
var l int64
_=y
d=0
n=m.G0
b=n-48
m.G0=b
*_i32(a,uint32(b)+44)=d
*_i64(a,uint32(b)+32)=0
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+40
*_i32(a,uint32(b)+20)=b+44
*_i32(a,uint32(b)+24)=b+32
p=Fn11538(m,o,8784316,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+44)
if r==0{goto c
}
c= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(c-16))
if e==0{goto d
}
f= *_i32(a,uint32(e))
g=c-12
h= *_i32(a,uint32(g))
if h!=0{goto e
}
f:j=10401464
g:w=int32(*_u8(a,uint32(j)+4))
x=int32(*_u8(a,uint32(b)+32))
if x&4!=0{goto h
}
k=d
i:A= *_i32(a,uint32(b)+40)
B= *_i32(a,uint32(f)+60)
C= *_i32(a,uint32(g))
D= *_i32(a,uint32(C)+16)
E= *_i32(a,uint32(D)+12)
l=m.T0[E].(func(*base.Module,int32,int32,int32,int32)int64)(m,A,f,w&1,B)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=int32(*_u8(a,uint32(b)+32))
if G&4!=0{goto j
}
k:if l== -1{goto l
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=l
b:m.G0=b+48
return
a:return
c:Fn11516(m,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
d:t= *_i32(a,uint32(c)+16)
u= *_i32(a,uint32(t)+4)
*_i32(a,uint32(b))=u
Fn13876(m,0,9202913,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
e:i= *_i32(a,uint32(h)+4)
if i!=0{j=i
goto g
}
goto f
h:y=28160024
z= *(*int32)(unsafe.Add(a,_consts[23]))
*(*int32)(unsafe.Add(a,_consts[23]))=1
k=z
goto i
j: *(*int32)(unsafe.Add(a,_consts[23]))=k
goto k
l: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn1465(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,b,E,F,G,c,j,p,H,I,J,d,q,r,s,t int32
var K,f,L,N,u,O,k,v,l,n,w,P,x,g,o,Q int32
var y,e,R,S,z,A,h,B,T,C,i,U,V,W int32
D=m.G0
b=D-48
m.G0=b
E= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=b+40
*_i32(a,uint32(b)+24)=b+32
*_i32(a,uint32(b)+20)=b+44
*_i32(a,uint32(b)+16)=b+36
F=Fn11538(m,E,8635165,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if F== -1{goto a
}
c= *_i32(a,uint32(l0)+16)
j=c-16
p= *_i32(a,uint32(j))
if p==0{goto i
}
d= *_i32(a,uint32(p))
q= *_i32(a,uint32(c-12))
if q==0{goto j
}
r=int32(*_u8(a,uint32(q)+24))
s=2
t=base.B2i32(r==s)
if r!=s{f=t
goto d
}
K= *_i32(a,uint32(b)+44)
if K!=0{f=t
goto d
}
*_i32(a,uint32(b)+36)=0
f=1
d:L= *_i32(a,uint32(b)+32)
N= *_i32(a,uint32(b)+36)
u=Fn15437(m,d,L,N)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
if u==0{goto k
}
Fn1735(m,u,l1,j)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
a:m.G0=b+48
return
c:return
i:H= *_i32(a,uint32(c)+16)
I= *_i32(a,uint32(H)+4)
*_i32(a,uint32(b))=I
Fn13876(m,0,9202913,b)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
goto a
j:f=0
goto d
k:if f!=0{goto a
}
k= *_i32(a,uint32(b)+36)
v=9437078
if k==v{goto l
}
if k==0{goto m
}
l=k
n=v
n:w=int32(*_u8(a,uint32(l)))
P=int32(*_u8(a,uint32(n)))
if w!=P{goto o
}
x=1
if w!=0{l=l+x
n=n+x
goto n
}
g=1
e:if g==0{goto a
}
o= *_i32(a,uint32(b)+32)
if d==0{goto b
}
if o!=0{goto p
}
q:y= *_i32(a,uint32(d)+48)
if y==0{goto b
}
e=y
r:R= *_i32(a,uint32(e)+12)
if R!=0{goto f
}
S= *_i32(a,uint32(e)+8)
if S==0{goto f
}
i=e
g:if i==0{goto a
}
U= *_i32(a,uint32(c))
*_i32(a,uint32(c))=U+1
Fn1783(m,d,i,l1,j)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
goto a
l:g=1
goto e
m:g=0
goto e
o:g=0
goto e
b:i=0
goto g
s:A= *_i32(a,uint32(d)+48)
if A==0{goto b
}
h=A
t:B= *_i32(a,uint32(h)+12)
if B==0{goto h
}
T=Fn15581(m,o,B)
a=m.M
if T==0{goto h
}
i=h
goto g
p:Q=int32(*_u8(a,uint32(o)))
if Q!=0{goto s
}
goto q
f:z= *_i32(a,uint32(e))
if z!=0{e=z
goto r
}
goto b
h:C= *_i32(a,uint32(h))
if C!=0{h=C
goto t
}
goto b
goto b
}
func Fn1472(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,C,D,b,E,F,G,j,o,H,I,J,K,p,L,k int32
var e,f,c,q,r,s,N,t,l,n,u,O,v,g,P,w int32
var d,Q,R,x,y,h,z,S,A,i,T,U,V int32
B=m.G0
C=m.G4
if B-C<65536{goto i
}
D=m.G0
b=D-48
m.G0=b
E= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=b+40
*_i32(a,uint32(b)+24)=b+32
*_i32(a,uint32(b)+20)=b+44
*_i32(a,uint32(b)+16)=b+36
F=Fn11538(m,E,8635165,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F== -1{goto c
}
j= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(j-16))
if o==0{goto j
}
K= *_i32(a,uint32(b)+44)
p= *_i32(a,uint32(j-12))
if p!=0{goto k
}
k=0
l:e= *_i32(a,uint32(o))
f= *_i32(a,uint32(b)+32)
c= *_i32(a,uint32(b)+36)
if k!=0{goto m
}
q=c
n:if K!=0{goto o
}
r=q
p:s=Fn15440(m,e,f,r)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if s==0{goto q
}
U= *(*int32)(unsafe.Add(a,_consts[24]))
m.T0[U].(func(*base.Module,int32))(m,s)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
r: *_i32(a,uint32(l1)+8)=3
c:m.G0=b+48
return
i:base.Wasm_trap_unreachable()
for{}
b:return
j:H= *_i32(a,uint32(j)+16)
I= *_i32(a,uint32(H)+4)
*_i32(a,uint32(b))=I
Fn13876(m,0,9202913,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto c
k:L=int32(*_u8(a,uint32(p)+24))
k=base.B2i32(L==2)
goto l
m:q=0
goto n
o:r=c
goto p
q:if k!=0{goto d
}
t=9437078
if c==t{goto s
}
if c==0{goto t
}
l=c
n=t
u:u=int32(*_u8(a,uint32(l)))
O=int32(*_u8(a,uint32(n)))
if u!=O{goto v
}
v=1
if u!=0{l=l+v
n=n+v
goto u
}
g=1
e:if g==0{goto d
}
if e==0{goto a
}
if f!=0{goto w
}
x:w= *_i32(a,uint32(e)+48)
if w==0{goto a
}
d=w
y:Q= *_i32(a,uint32(d)+12)
if Q!=0{goto f
}
R= *_i32(a,uint32(d)+8)
if R==0{goto f
}
i=d
g:if i==0{goto d
}
T= *_i32(a,uint32(i)+8)
if T!=0{goto r
}
d: *_i32(a,uint32(l1)+8)=2
goto c
s:g=1
goto e
t:g=0
goto e
v:g=0
goto e
a:i=0
goto g
z:y= *_i32(a,uint32(e)+48)
if y==0{goto a
}
h=y
A:z= *_i32(a,uint32(h)+12)
if z==0{goto h
}
S=Fn15581(m,f,z)
a=m.M
if S==0{goto h
}
i=h
goto g
w:P=int32(*_u8(a,uint32(f)))
if P!=0{goto z
}
goto x
f:x= *_i32(a,uint32(d))
if x!=0{d=x
goto y
}
goto a
h:A= *_i32(a,uint32(h))
if A!=0{h=A
goto A
}
goto a
goto a
}
func Fn1995(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,b,s,d,f,t,g,u,v,w,x,y,z,A,h,B int32
var C,i,D,E,F,c,G,j,H,k,I,J,l,K int32
var n,L,N,e,o,p,q int64
r=m.G0
b=r-16
m.G0=b
s= *_i32(a,uint32(l0))
d= *_i32(a,uint32(s-8))
f=Fn9457(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+12)=f
n= *_i64(a,uint32(d)+32)
if n==0{goto c
}
*_i64(a,uint32(b))=0
L= *_i64(a,uint32(d)+8)
N= *_i64(a,uint32(d)+16)
e=N
o=n
d:z= *_i32(a,uint32(d))
Fn9452(m,b,z+base.I32_wrap_i64(e&(L+4294967295))<<4,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
p=1
q=o-p
if q!=0{e=e+p
o=q
goto d
}
h= *_i32(a,uint32(b))
B= *_i32(a,uint32(h)+16)
C=0
*_u8(a,uint32(h+B)+20)=uint8(C)
i= *_i32(a,uint32(b))
D= *_i32(a,uint32(i)+16)
E=Fn11472(m,i+20,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1))=E
c= *_i32(a,uint32(b))
G= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l2))=G
j= *_i32(a,uint32(c)+4)
if j&64!=0{goto b
}
H= *_i32(a,uint32(c))
k=H-1
*_i32(a,uint32(c))=k
if k!=0{goto b
}
if j&128!=0{goto e
}
Fn11415(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:J= *_i32(a,uint32(b)+12)
l=J
f:Fn9459(m,l)
a=m.M
K=m.ExcPending
if K==0{m.G0=b+16
return 0
}
a:return 0
c:g= *(*int32)(unsafe.Add(a,_consts[25]))
u= *_i32(a,uint32(g)+16)
v=Fn11472(m,g+20,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1))=v
x= *(*int32)(unsafe.Add(a,_consts[25]))
y= *_i32(a,uint32(x)+16)
*_i32(a,uint32(l2))=y
l=f
goto f
e:Fn38023(m,c)
a=m.M
goto b
}
func Fn2000(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,q,e,r,b,f,s,t,g,u,v,w,x,y,h,z int32
var d,A,B,C,i,j,D,E,k,F,G,H,c,I,l,J int32
var n,K,L,o,N int32
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p-8))
e= *_i32(a,uint32(q))
r=m.G0
b=r-16
m.G0=b
f=Fn9457(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+12)=f
t= *_i32(a,uint32(e)+12)
if t==0{goto c
}
*_i64(a,uint32(b))=0
h= *_i32(a,uint32(e))
z= *_i32(a,uint32(e)+8)
d=h
d:A=int32(*_u8(a,uint32(d+8)))
if A!=0{goto e
}
f:i=d+32
if uint32(i)<uint32(h+z<<5){d=i
goto d
}
j= *_i32(a,uint32(b))
D= *_i32(a,uint32(j)+16)
E=0
*_u8(a,uint32(j+D)+20)=uint8(E)
k= *_i32(a,uint32(b))
F= *_i32(a,uint32(k)+16)
G=Fn11472(m,k+20,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1))=G
c= *_i32(a,uint32(b))
I= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l2))=I
l= *_i32(a,uint32(c)+4)
if l&64!=0{goto b
}
J= *_i32(a,uint32(c))
n=J-1
*_i32(a,uint32(c))=n
if n!=0{goto b
}
if l&128!=0{goto g
}
Fn11415(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:L= *_i32(a,uint32(b)+12)
o=L
h:Fn9459(m,o)
a=m.M
N=m.ExcPending
if N==0{m.G0=b+16
return 0
}
a:return 0
c:g= *(*int32)(unsafe.Add(a,_consts[25]))
u= *_i32(a,uint32(g)+16)
v=Fn11472(m,g+20,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1))=v
x= *(*int32)(unsafe.Add(a,_consts[25]))
y= *_i32(a,uint32(x)+16)
*_i32(a,uint32(l2))=y
o=f
goto h
e:Fn9452(m,b,d,b+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn9452(m,b,d+16,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto f
g:Fn38023(m,c)
a=m.M
goto b
}
func Fn2105(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,b,j,v,d,w,k,f,g,x,l,y,c,z int32
var A,B int32
var C,n,e,D,h,o,p,q,E,F,r,i int64
s= *_i32(a,uint32(l0)+28)
if s!=0{goto b
}
u= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(u-8))
C= *_i64(a,uint32(b)+8)
j=Fn1910(m,C)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
n= *_i64(a,uint32(b)+8)
e= *_i64(a,uint32(b)+32)
if 0<e{goto c
}
r=n
i=e
d:c=Fn11470(m,1,48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i64(a,uint32(c)+32)=i
*_i64(a,uint32(c)+24)=i
*_i64(a,uint32(c)+16)=0
*_i64(a,uint32(c)+8)=r
*_i32(a,uint32(c))=j
if c!=0{goto e
}
*_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{return
}
a:return
c:D= *_i64(a,uint32(b)+16)
d=base.I32_wrap_i64(e)<<4+j-16
h=D
o=e
f:w= *_i32(a,uint32(b))
k=4
f=w+base.I32_wrap_i64(h&(n+4294967295))<<(uint(k)%32)
g= *_i32(a,uint32(f))
x= *_i32(a,uint32(f)+4)
l= *_i32(a,uint32(f)+8)
*_i32(a,uint32(d+8))=l
*_i32(a,uint32(d+k))=x
*_i32(a,uint32(d))=g
if l&65280!=0{goto g
}
h:p=1
q=o-p
if q!=0{d=d-16
h=h+p
o=q
goto f
}
E= *_i64(a,uint32(b)+32)
F= *_i64(a,uint32(b)+8)
r=F
i=E
goto d
g:y= *_i32(a,uint32(g))
*_i32(a,uint32(g))=y+1
goto h
e:A=Fn1992(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=A
return
}
func Fn2330(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,A,B,C,o,D,E,F,G,H,I,J,K,L,N int32
var O,p,c,P,Q,R,S,q,d,g,T,r,h,s,e,f int32
var t,U,V,u,i,v,j,k,w,l int32
var x,y,W,X,n,Y int64
_,_,_=G,L,W
z=m.G0
b=z-32
m.G0=b
A= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+24
B=Fn11538(m,A,9204983,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B== -1{goto c
}
x= *_i64(a,uint32(b)+24)
if 5<uint64(x){goto e
}
switch base.I32_wrap_i64(x)-1{case 0:c=27975920
goto a
case 1:goto i
case 2:goto e
case 3:goto j
case 4:goto k
default:}
c=27975904
a:P= *(*int32)(unsafe.Add(a,_consts[26]))
if P!=0{goto c
}
Q=int32(*_u8(a,uint32(c)+8))
if Q==7{goto l
}
l=2
f: *_i32(a,uint32(l1)+8)=l
c:m.G0=b+32
return
b:return
l:q= *_i32(a,uint32(c))
d= *_i32(a,uint32(b)+20)
y= *_i64(a,uint32(d)+8)
if y==0{goto m
}
n=y
n:g= *_i32(a,uint32(q)+16)
T= *_i32(a,uint32(q)+12)
r= *_i32(a,uint32(g+(T|base.I32_wrap_i64(n))<<2))
if r== -1{goto o
}
h=r+g
s= *_i32(a,uint32(h)+24)
if s==d{j=h
goto g
}
e=h
f=s
p:Y= *_i64(a,uint32(e)+16)
if Y!=n{goto d
}
if f==0{goto d
}
t= *_i32(a,uint32(f)+16)
U= *_i32(a,uint32(d)+16)
if t!=U{goto d
}
V=Fn37983(m,f+20,d+20,t)
a=m.M
if V==0{j=e
goto g
}
d:u= *_i32(a,uint32(e)+12)
if u== -1{goto q
}
i=u+g
v= *_i32(a,uint32(i)+24)
if v!=d{e=i
f=v
goto p
}
j=i
g:k=j
h:if k!=0{goto r
}
w=2
s:l=w
goto f
e:Fn11511(m,1,8494535,0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
S= *(*int32)(unsafe.Add(a,_consts[26]))
if S!=0{goto c
}
l=2
goto f
j:I=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if I==1{goto t
}
u:O=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if O!=0{goto v
}
p=28086424
w:c=p
goto a
k:o=27975968
D=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if D!=1{c=o
goto a
}
E= *(*int32)(unsafe.Add(a,_consts[29]))
F= *_i32(a,uint32(E)+292)
G=Fn11840(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
c=o
goto a
i:c=27975936
goto a
t:J= *(*int32)(unsafe.Add(a,_consts[29]))
K= *_i32(a,uint32(J)+296)
L=Fn11840(m,K)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto u
v:p=27975952
goto w
m:W=Fn13772(m,d)
a=m.M
X= *_i64(a,uint32(d)+8)
n=X
goto n
o:k=0
goto h
q:k=0
goto h
r:w=3
goto s
}
func Fn2697(m*base.Module,l0 int32){a:=m.M
var o,b,G,H,I,p,c,h,q,r,d,e,s,J,K,t int32
var u,v,w,L,i,x,y,N,z,f,j,O,A,g,k,B int32
var P,Q,l,C,D,R,n,E,F int32
o=0
b= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(l0)+uint32(_consts[30]))
if G!=0{if b<=0{}else{H= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(l0)+uint32(_consts[31]))
p=b
c=H
h=o
for{if 2<=c{q=2
r= *_i32(a,uint32(I+h<<(uint(q)%32)))
d=r
e=r+c<<(uint(q)%32)-4
s=0
for{J= *_i32(a,uint32(d))
K= *_i32(a,uint32(e))
*_i32(a,uint32(d))=K
*_i32(a,uint32(e))=J
t=4
u=1
v=s+u
w= *_i32(a,uint32(l0)+4)
if v<w>>(uint(u)%32){d=d+t
e=e-t
s=v
continue
}
break
break
}
L= *_i32(a,uint32(l0)+8)
i=L
x=w
}else{i=p
x=c
}
y=h+1
if y<i{p=i
c=x
h=y
continue
}
break
break
}
}
}else{if b<=0{}else{N= *_i32(a,uint32(l0)+4)
z=b
f=N
j=o
for{if 2<=f{O= *_i32(a,uint32(l0))
A= *_i32(a,uint32(O+j<<2))
g=A+f-1
k=0
for{B=k+A
P=int32(*_u8(a,uint32(B)))
Q=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(B))=uint8(Q)
*_u8(a,uint32(g))=uint8(P)
l=1
C=k+l
D= *_i32(a,uint32(l0)+4)
if C<D>>(uint(l)%32){g=g-l
k=C
continue
}
break
break
}
R= *_i32(a,uint32(l0)+8)
n=R
E=D
}else{n=z
E=f
}
F=j+1
if F<n{z=n
f=E
j=F
continue
}
break
break
}
}
}
return
}
func Fn3046(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,y,z,A,e,f,g,n,h,B,i,C,j,D,k int32
var o,E,l,p,q,F,G,r,s,t,u,v,H,w,I,J int32
var K,x,d int32
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+60)=0
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=c+ -8
*_i32(a,uint32(b)+24)=c+ -4
*_i32(a,uint32(b)+20)=c+ -16
*_i32(a,uint32(b)+16)=c+ -12
z=Fn11538(m,y,9599886,c+-48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!= -1{goto f
}
g:m.G0=b- -64
return
a:return
f:e=2
f= *_i32(a,uint32(b)+48)
g= *_i32(a,uint32(f)+16)
if g==0{d=e
goto b
}
n= *_i32(a,uint32(b)+60)
if n==0{goto h
}
F= *_i32(a,uint32(b)+56)
if uint32(F)<64{r=n
s=f
t=g
goto c
}
*_i32(a,uint32(b))=64
Fn10898(m,0,2,8553942,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=e
b: *_i32(a,uint32(l1)+8)=d
goto g
c:u= *_i32(a,uint32(b)+52)
v=20
H= *_i32(a,uint32(u)+16)
w=Fn3045(m,c+-20,u+v,H,s+v,t,0,r,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+60)
Fn3040(m,w,21322912,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if w!=0{d=e
goto b
}
x= *_i32(a,uint32(b)+44)
if x== -1{d=e
goto b
}
*_i64(a,uint32(l1))=base.I64_extend_i32_u(x)
d=4
goto b
h:h= *(*int32)(unsafe.Add(a,_consts[32]))
if h!=0{goto i
}
j:i= *(*int32)(unsafe.Add(a,_consts[33]))
if i!=0{goto k
}
l:j= *(*int32)(unsafe.Add(a,_consts[34]))
if j!=0{goto m
}
d:k=9370927
e:o= *_i32(a,uint32(b)+48)
E= *_i32(a,uint32(o)+16)
l=k
p=o
q=E
n: *_i32(a,uint32(b)+60)=l
r=l
s=p
t=q
goto c
i:B=int32(*_u8(a,uint32(h)))
if B!=0{l=h
p=f
q=g
goto n
}
goto j
k:C=int32(*_u8(a,uint32(i)))
if C!=0{k=i
goto e
}
goto l
m:D=int32(*_u8(a,uint32(j)))
if D!=0{k=j
goto e
}
goto d
goto d
}
func Fn3130(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,w,b,x,h,y,i,z,d,A,B,j,k,C,l,n int32
var o,p,D,e,q,E,F,G,H,I,J,f,r,K,s,L int32
var t,N,O,P,u,g,Q,R,S,T,U,v int32
_=E
c=0
w=m.G0
b=w-16
m.G0=b
Fn3096(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=1
y= *_i32(a,uint32(l0)+28)
if y!=h{goto d
}
d=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==6{goto e
}
j=1
k=Fn11520(m,d,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if k!=0{e=k
goto c
}
l=9
n=d
o=j
p=4
f:Fn11503(m,l,o,0,p,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:v= -1
g:m.G0=b+16
return v
a:return 0
c:q= *_i32(a,uint32(e)+16)
if 157<=uint32(q){goto h
}
f= *_i32(a,uint32(l1))
r=f-16
Fn3096(m,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
s=f-8
L= *_i32(a,uint32(s))
if L!=0{goto i
}
if q!=0{goto j
}
O=Fn3107(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
u=O
k:g=f-12
Q=Fn33809(m,u,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(s))=Q
S= *_i32(a,uint32(g))
*(*int32)(unsafe.Add(a,_consts[35]))=S
T= *_i32(a,uint32(g))
if T<=0{v=0
goto g
}
Fn3104(m,r,8643537)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
d:i=1
Fn11502(m,i,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
l=h
n=c
o=c
p=0
goto f
e:B= *_i32(a,uint32(d))
e=B
goto c
h: *_i32(a,uint32(b))=156
E=Fn13850(m,b+12,0,8553833,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+12)
Fn3101(m,1,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+12)
Fn11415(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
i:t=0
Fn13876(m,t,9036822,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
j:u=e+20
goto k
}
func Fn3180(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,c,h,o,b,p,q,r,i,s,t,u,v,w,x,y int32
var z,A,B,C,D,E,F,G,j,d,H,I,J,K,L,N int32
var O,P,Q,k,e,l,R,S,T,U,V,W,X,Y,Z,n int32
var aa,g int32
_,_=s,R
f=m.G0
c=f+ -64
m.G0=c
*_i32(a,uint32(c)+60)=0
h=Fn35000(m,l2,f+-4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b= *_i32(a,uint32(c)+60)
if b== -122{goto g
}
if b<=0{goto e
}
if l0!=0{goto h
}
if uint32(b)<=31{goto i
}
if uint32(b+128)<=8{goto j
}
if uint32(b-65536)<=34{goto k
}
if uint32(b-65792)<=32{goto l
}
if uint32(b-66048)<=13{goto m
}
if uint32(b-66304)<=21{goto n
}
if uint32(b-66560)<=8{goto o
}
if b&-2==66816{goto p
}
k=9160398
q:e=k
b: *_i32(a,uint32(c)+20)=e
*_i32(a,uint32(c)+16)=b
l=0
R=Fn13850(m,f+-8,l,8633659,f+-48)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(c)+60)
U= *_i32(a,uint32(c)+56)
Fn3101(m,T,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(c)+56)
Fn11415(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
g=l
d:m.G0=c- -64
return g
a:return 0
e:if l0!=0{goto r
}
s:n= *_i32(a,uint32(l1))
if n!=0{goto t
}
f: *_i32(a,uint32(l1))=h
g=1
goto d
g: *_i32(a,uint32(c)+56)=0
p=Fn35008(m,h,f+-8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(c)+56)
if 0<r{goto u
}
i=p
v: *_i32(a,uint32(c))=i
s=Fn13850(m,f+-12,0,8616914,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c)+60)
v= *_i32(a,uint32(c)+52)
Fn3101(m,u,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(c)+52)
Fn11415(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto e
u:i=9524458
goto v
h:if uint32(b)<=31{goto w
}
if uint32(b+128)<=8{goto x
}
if uint32(b-65536)<=34{goto y
}
if uint32(b-65792)<=32{goto z
}
if uint32(b-66048)<=13{goto A
}
if uint32(b-66304)<=21{goto B
}
if uint32(b-66560)<=8{goto C
}
if b&-2==66816{goto D
}
j=9160398
E:d=j
c: *_i32(a,uint32(c)+40)=d
*_i64(a,uint32(c)+32)=base.I64_extend_i32_u(b)
Fn3176(m,l0,b,8628445,f+-32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=0
goto d
w:z= *_i32(a,uint32(b<<2)+uint32(_consts[36]))
d=z
goto c
x:A= *_i32(a,uint32(b<<2)+uint32(_consts[37]))
d=A
goto c
y:B= *_i32(a,uint32(b<<2)+uint32(_consts[38]))
d=B
goto c
z:C= *_i32(a,uint32(b<<2)+uint32(_consts[39]))
d=C
goto c
A:D= *_i32(a,uint32(b<<2)+uint32(_consts[40]))
d=D
goto c
B:E= *_i32(a,uint32(b<<2)+uint32(_consts[41]))
d=E
goto c
C:F= *_i32(a,uint32(b<<2)+uint32(_consts[42]))
d=F
goto c
D:G= *_i32(a,uint32(b<<2)+uint32(_consts[43]))
j=G
goto E
i:I= *_i32(a,uint32(b<<2)+uint32(_consts[36]))
e=I
goto b
j:J= *_i32(a,uint32(b<<2)+uint32(_consts[37]))
e=J
goto b
k:K= *_i32(a,uint32(b<<2)+uint32(_consts[38]))
e=K
goto b
l:L= *_i32(a,uint32(b<<2)+uint32(_consts[39]))
e=L
goto b
m:N= *_i32(a,uint32(b<<2)+uint32(_consts[40]))
e=N
goto b
n:O= *_i32(a,uint32(b<<2)+uint32(_consts[41]))
e=O
goto b
o:P= *_i32(a,uint32(b<<2)+uint32(_consts[42]))
e=P
goto b
p:Q= *_i32(a,uint32(b<<2)+uint32(_consts[43]))
k=Q
goto q
r:Y=Fn3188(m,l0,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{g=0
goto d
}
goto s
t:Fn35002(m,n)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto f
goto f
}
func Fn3359(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,b,q,f,r,s,t,u,g,h,v,w,x,d int32
var i,y,c,j,z,A,B,C,D,E,k,e,F,G,H,I int32
var J,K,L,l int32
var N float64
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
b=p-32
m.G0=b
q=1
*_u8(a,uint32(b)+23)=uint8(q)
f=0
*_i32(a,uint32(b)+16)=f
Fn3096(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+28)
t=int32(*_u8(a,uint32(l0)+24))
u= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(b)+4)=u
g=16
*_i32(a,uint32(b))=b+g
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+23
if t==8{goto d
}
h=0
e:v=Fn11539(m,s,h,9601723,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
x= *_i32(a,uint32(b)+16)
d= *_i32(a,uint32(x))
i=d-16
Fn3096(m,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c= *_i32(a,uint32(d-8))
if c==0{goto f
}
A=int32(*_u8(a,uint32(b)+23))
if A==1{goto g
}
N= *_f64(a,uint32(b)+24)
e=d-12
F= *_i32(a,uint32(c))
G= *_i32(a,uint32(F)+104)
H=m.T0[G].(func(*base.Module,int32,float64,int32)int32)(m,c,N,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[35]))=J
K= *_i32(a,uint32(e))
if 0<K{goto h
}
if H!=0{goto i
}
l=2
j: *_i32(a,uint32(l1)+8)=l
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:h=l0+g
goto e
f:j=0
Fn13876(m,j,8684739,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
g:B= *_i32(a,uint32(c))
C= *_i32(a,uint32(B)+108)
D=m.T0[C].(func(*base.Module,int32)int32)(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto k
}
k=2
l: *_i32(a,uint32(l1)+8)=k
goto b
k:k=3
goto l
h:Fn3104(m,i,9001414)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:l=3
goto j
}
func Fn3584(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,w,b,x,g,h,y,d,z,A,i,j,B,k,e,C int32
var l,D,E,n,o,p,q,r,s,t,F,G,H,I,J,u int32
var K int32
var v,L,f int64
c=0
w=m.G0
b=w-16
m.G0=b
Fn3096(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=0
g= *_i32(a,uint32(l0)+28)
if uint32(g-3)<=4294967293{goto e
}
d=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto f
}
i=1
j=Fn11520(m,d,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if j!=0{k=j
goto c
}
n=d
o=i
p=4
g:q=9
r=p
s=n
t=o
h:Fn11503(m,q,t,0,r,s)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d:m.G0=b+16
return
a:return
b:G=Fn35381(m,base.I32_wrap_i64(f),k+20,b+4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+4)
*(*int32)(unsafe.Add(a,_consts[35]))=I
J= *_i32(a,uint32(b)+4)
if 0<J{goto i
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(G)
goto d
j:L= *_i64(a,uint32(b)+8)
f=L
goto b
e:h=1
Fn11502(m,h,2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
q=h
r=0
s=c
t=c
goto h
c:if g==1{goto k
}
e=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==4{goto l
}
l=2
D=Fn11526(m,e,b+8,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto j
}
n=e
o=l
p=0
goto g
f:A= *_i32(a,uint32(d))
k=A
goto c
k:f=0
goto b
l:v= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=v
f=v
goto b
i:u=0
Fn3097(m,u,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto d
}
func Fn3593(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,x,b,y,i,j,z,e,A,k,B,C,f,D,l,E int32
var F,n,o,p,q,r,s,G,c,t,u,g,v int32
var H,w,I,h int64
d=0
x=m.G0
b=x-16
m.G0=b
Fn3096(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i64(a,uint32(b))=10
i= *_i32(a,uint32(l0)+28)
if uint32(i-3)<=4294967293{goto d
}
e=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==4{goto e
}
k=1
B=Fn11526(m,e,b+8,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{n=e
o=k
goto f
}
g:if i==1{goto h
}
f=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D==4{goto i
}
l=2
E=Fn11526(m,f,b,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto j
}
n=f
o=l
f:p=9
q=n
r=o
k:s=0
Fn11503(m,p,r,s,s,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l:m.G0=b+16
return
a:return
b:c= *_i32(a,uint32(b)+8)
t=0
u=base.I32_extend8_s(base.I32_wrap_i64(h))
if 34<uint32((u-2)&255){g=t
goto c
}
if uint32(u)<=uint32(c){g=t
goto c
}
if c<=9{v=c+48
goto m
}
g=c+87
c:v=g
m: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(v)
goto l
j:I= *_i64(a,uint32(b))
h=I
goto b
d:j=1
Fn11502(m,j,2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
p=j
q=d
r=d
goto k
e:H= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=H
goto g
h:h=10
goto b
i:w= *_i64(a,uint32(f))
*_i64(a,uint32(b))=w
h=w
goto b
}
func Fn3683(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,q,r,s,t,f,g,u,v,w,h,i int32
var x,j,y,z,A,B,d,e,C,c,k,D int32
_=A
l=m.G0
b=l-32
m.G0=b
n= *_i32(a,uint32(l0)+28)
o= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(b)+4)=o
p= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(b)+12)=p
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
q=Fn11538(m,n,9241041,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto b
}
s= *_i32(a,uint32(b)+28)
t= *_i32(a,uint32(s))
f= *_i32(a,uint32(t-24))
if f==0{goto c
}
v= *_i32(a,uint32(b)+24)
w= *_i32(a,uint32(v))
h= *_i32(a,uint32(w-8))
if h==0{goto d
}
j=Fn35956(m,f,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if j==0{goto e
}
z= *(*int32)(unsafe.Add(a,_consts[47]))
A=Fn11547(m,l1,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d= *_i32(a,uint32(b)+24)
e= *_i32(a,uint32(d))
C= *_i32(a,uint32(d)+4)
c= *_i32(a,uint32(l1))
k= *_i32(a,uint32(d)+8)
*_i32(a,uint32(c-8))=k
*_i32(a,uint32(c-12))=C
*_i32(a,uint32(c-16))=e
if k&65280!=0{goto f
}
g: *_i32(a,uint32(c-24))=j
*_i32(a,uint32(c-20))=0
b:m.G0=b+32
return
a:return
c:g=0
Fn13876(m,g,9048938,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
d:i=0
Fn13876(m,i,9048812,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=2
goto b
f:D= *_i32(a,uint32(e))
*_i32(a,uint32(e))=D+1
goto g
}
func Fn3751(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,h,u,v,i,w,j,c,x,y,k,l,d,n,z,A int32
var o,B,p,e,C,D,q,r,s,t,f,E,F,g int32
b= *_i32(a,uint32(l0)+8)
if uint32(b)<=uint32(l1){goto d
}
z= *_i32(a,uint32(l0)+4)
if uint32(b)<uint32(z){goto e
}
if 4294967263<uint32(b){goto f
}
o=2
B= *_i32(a,uint32(l0))
p=b+32
e=Fn4328(m,B,p<<(uint(o)%32))
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if e==0{g=o
goto b
}
*_i32(a,uint32(l0)+4)=p
*_i32(a,uint32(l0))=e
D= *_i32(a,uint32(l0)+8)
q=D
r=e
g:s=(q-l1)<<2
if s!=0{goto h
}
i:f=1
c:E= *_i32(a,uint32(l0))
*_i32(a,uint32(E+l1<<2))=l2
F= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=F+f
g=0
b:return g
d:h=l1-b
u= *_i32(a,uint32(l0)+4)
if uint32(l1)<uint32(u){goto j
}
if uint32(-2-h)<uint32(b){goto k
}
i=2
w= *_i32(a,uint32(l0))
j=l1+1
c=Fn4328(m,w,j<<(uint(i)%32))
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{g=i
goto b
}
*_i32(a,uint32(l0)+4)=j
*_i32(a,uint32(l0))=c
y= *_i32(a,uint32(l0)+8)
k=y
l=c
l:d=h+1
n=d<<2
if n==0{f=d
goto c
}
base.MemoryFill(m,l+k<<2,int32(0),n)
f=d
goto c
j:v= *_i32(a,uint32(l0))
k=b
l=v
goto l
k:return 2
a:return 0
e:A= *_i32(a,uint32(l0))
q=b
r=A
goto g
f:return 2
h:t=r+l1<<2
base.MemoryCopy(m,t+4,t,s)
goto i
}
func Fn3771(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,p,q,r,s,t,u,v,g,h,b,i,w,j,x,y int32
var z,k,A,B,c,C,D,E,F,G,l,H,n,I,d,J int32
var K,L,N,O,e,P,f,Q int32
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
m.G0=q-32
r= *_i32(a,uint32(l1))
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,l2,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(l0)+12)
g=base.I32_rem_u_s(s,v)
h= *_i32(a,uint32(u+g<<2))
if h!=0{goto f
}
H= *_i32(a,uint32(l1)+8)
n=0
I= *_i32(a,uint32(l0))
d=Fn3761(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if d==0{e=n
goto c
}
*_i32(a,uint32(d)+20)=l3
K=m.T0[H].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,d,l2,l3)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto g
}
N= *_i32(a,uint32(l0))
Fn3762(m,N,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e=n
c:P= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(P+g<<2))=e
f=e
b:Q=m.G0
m.G0=Q+32
return f
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:b=h
h:i= *_i32(a,uint32(b)+20)
if 17<=uint32(i){goto i
}
j=b
j:if l3!=i{goto d
}
x= *_i32(a,uint32(l1)+4)
y=m.T0[x].(func(*base.Module,int32,int32,int32)int32)(m,j,l2,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto d
}
f=b
goto b
k:A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(l0))
c=Fn3761(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c!=0{goto l
}
m:l=0
*_i32(a,uint32(b)+24)=l
f=l
goto b
i:w= *_i32(a,uint32(b))
j=w
goto j
d:k= *_i32(a,uint32(b)+24)
if k!=0{b=k
goto h
}
goto k
l: *_i32(a,uint32(c)+20)=l3
D=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,c,l2,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto n
}
F= *_i32(a,uint32(l0))
Fn3762(m,F,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto m
n: *_i32(a,uint32(b)+24)=c
f=c
goto b
g:e=d
goto c
}
func Fn3888(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,l,p,q,r,s,C,D,E,F,t,G,H,I,h,n int32
var u,v,i,j,e,J,w,x,f,K,o,y,z,d,c,A int32
var b,g,L,N,B int32
var O float64
k=int32(*_u8(a,uint32(l2)))
switch k-43{case 0,2:goto i
default:}
if uint32((k-48)&255)<10{goto f
}
q=k
r=l2
j:if q&255!=46{goto c
}
s=r+1
if uint32(l3)<=uint32(s){goto c
}
C=int32(*_u8(a,uint32(s)))
if 9<uint32((C-48)&255){goto c
}
f:D=Fn3885(m,l0,l1,l2+1,l3)
a=m.M
E=m.ExcPending
if E!=0{goto g
}
F=1
*_u8(a,uint32(l1)+25)=uint8(F)
O= *_f64(a,uint32(l1)+16)
*_f64(a,uint32(l1)+16)=base.F64_neg(O)
return D
c:t=l2+3
if uint32(l3)<uint32(t){goto d
}
G=int32(*_u8(a,uint32(l2)+1))
if G!=45{goto d
}
H=int32(*_u8(a,uint32(l2)+2))
if H!=62{goto d
}
*_i32(a,uint32(l1)+56)=17
return t
i:l=l2+1
if uint32(l3)<=uint32(l){goto c
}
p=int32(*_u8(a,uint32(l)))
if 10<=uint32((p-48)&255){q=p
r=l
goto j
}
goto f
g:return 0
d:I=m.G0
h=I-16
m.G0=h
*_i32(a,uint32(h)+12)=l2
if uint32(l3)<=uint32(l2){goto k
}
n=int32(*_u8(a,uint32(l2)))
u=base.I32_extend8_s(n)
if 0<=u{goto l
}
d=1
c=Fn3876(m,h+12,l3)
a=m.M
if c==2097151{b=d
goto a
}
if uint32(c)<=12271{goto m
}
if uint32(c)<12289{goto b
}
if uint32(c)<=64975{goto n
}
if uint32(c)<65008{goto b
}
if uint32(c)<65534{b=d
goto a
}
if uint32(c-65536)<1048576{b=d
goto a
}
b:A=c-8204
if 53<=uint32(A){goto o
}
b=base.I32_wrap_i64(int64(base.Ui64(int64(6755399441055747))>>(uint(base.I64_extend_i32_u(A))%64)))
a:m.G0=h+16
if b&1!=0{goto p
}
*_i32(a,uint32(l1)+12)=45
*_i32(a,uint32(l1)+56)=12
B=1
*_i32(a,uint32(l1)+4)=B
return l2+B
k:b=0
goto a
l:if n!=92{goto q
}
o=1
y=l2+o
if uint32(l3)<=uint32(y){b=o
goto a
}
z=int32(*_u8(a,uint32(y)))
if 14<=uint32(z){b=o
goto a
}
b=int32(base.Ui32(int32(3071))>>(uint(z)%32))
goto a
q:if n!=45{f=u
goto e
}
v=l2+1
if uint32(l3)<=uint32(v){goto r
}
i=int32(*_u8(a,uint32(v)))
j=base.I32_extend8_s(i)
if j<0{f=j
goto e
}
if j==45{goto s
}
e=1
J=int32(*_u8(a,uint32(i)+uint32(_consts[48])))
if J==e{b=e
goto a
}
if i==0{b=e
goto a
}
if i!=92{f=j
goto e
}
w=l2+2
if uint32(l3)<=uint32(w){b=e
goto a
}
x=int32(*_u8(a,uint32(w)))
if 13<uint32(x){b=e
goto a
}
if int32(1)<<(uint(x)%32)&13312==0{b=e
goto a
}
f=92
e:K=int32(*_u8(a,uint32(f&255)+uint32(_consts[48])))
b=base.B2i32(f==0)|base.B2i32(K==1)
goto a
r:b=0
goto a
s:b=1
goto a
m:if uint32(c)<=8191{goto t
}
if uint32(c)<8304{goto b
}
if 4294964624<=uint32(c-11264){goto b
}
b=d
goto a
t:if 894<uint32(c){b=d
goto a
}
if 645<=uint32(c-248){goto b
}
b=d
goto a
n:if 4294960896<=uint32(c-63744){goto b
}
b=d
goto a
o:b=0
goto a
p:g=Fn3881(m,l0,l1,l2,l3)
a=m.M
L=m.ExcPending
if L!=0{goto g
}
if g==0{goto u
}
if uint32(l3)<=uint32(g){goto h
}
N=int32(*_u8(a,uint32(g)))
if N!=40{goto h
}
*_i32(a,uint32(l1)+56)=2
return g+1
u:return 0
h: *_i32(a,uint32(l1)+56)=1
return g
}
func Fn4015(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,j,w,k,x,l,n,o,p,e,d,f,g,h,q,i int32
var y,b,r,s,t,u,v int32
c=0
j= *_i32(a,uint32(l0)+40)
if j==c{goto b
}
*_i32(a,uint32(l0)+40)=0
k=1
x= *_i32(a,uint32(l1))
l=x
n=c
o=j-k
p=k
c:e=p
d=l
f=n
g=o
a:if e==0{goto d
}
i=d+1
*_i32(a,uint32(l1))=i
y=int32(*_u8(a,uint32(d)))
b=y<<8+g
r= *_i32(a,uint32(l0)+28)
if r!=0{goto e
}
if b&-2048!=55296{v=b
goto f
}
u=56320
if b&u==u{goto g
}
*_i32(a,uint32(l0)+28)=b
if uint32(i)<uint32(l2){goto h
}
i:v=3145727
f:return v
b:w= *_i32(a,uint32(l1))
l=c
n=w
o=c
p=0
goto c
j:e=1
d=h
g=q
goto a
h:e=0
f=i
goto a
d:h=f+1
*_i32(a,uint32(l1))=h
q=int32(*_u8(a,uint32(f)))
if uint32(h)<uint32(l2){goto j
}
*_i32(a,uint32(l0)+40)=q+1
goto i
e:s=b-56320
if!(uint32(s)<=1023){*_i32(a,uint32(l1))=d
*_i32(a,uint32(l0)+28)=0
*_i32(a,uint32(l0)+40)=g+1
return 2097151
}
*_i32(a,uint32(l0)+28)=0
t=r<<10+s-56557568
*_i32(a,uint32(l0)+24)=t
return t
g:return 2097151
}
func Fn4410(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,v,b,j,w,k,x,g,y,z,l,n,A,o,p,q int32
var r,B,s,f,C,t,D,h,E,c,F,G,d,e,H,u int32
var I int32
i=0
v=m.G0
b=v-32
m.G0=b
j=1
w= *_i32(a,uint32(l0)+28)
if w!=j{goto d
}
g=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==6{goto e
}
l=1
n=Fn11520(m,g,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if n!=0{s=n
goto c
}
o=g
p=9
q=l
r=4
f:Fn11503(m,p,q,0,r,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+32
return
c:f=s+20
C=Fn37997(m,f)
a=m.M
t=Fn4760(m,f,C)
a=m.M
if t==0{goto g
}
h= *_i32(a,uint32(t)+8)
if h!=0{goto h
}
i:c=0
j:if c!=0{goto k
}
l: *_i32(a,uint32(b)+16)=f
Fn10898(m,0,2,9589935,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
d:k=1
Fn11502(m,k,k)
a=m.M
x=m.ExcPending
if x==0{o=i
p=j
q=i
r=0
goto f
}
a:return
e:z= *_i32(a,uint32(g))
s=z
goto c
g: *_i32(a,uint32(b))=f
Fn11511(m,1,8760058,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
m:d=Fn37997(m,c)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
u=e+20
if d!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
I=0
*_u8(a,uint32(d+u))=uint8(I)
goto b
h:E=int32(*_u8(a,uint32(h)))
if E!=0{c=h
goto j
}
goto i
k:F=int32(*_u8(a,uint32(c)))
if F!=0{goto m
}
goto l
n:base.MemoryCopy(m,u,c,d)
goto o
}
func Fn4909(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,j,t,u,k,c,l,n,b,v,o,w,f,e,x,d int32
var y,p,z,q,r,g int32
var A,s,h int64
i= -1
if l2!=0{goto c
}
j=1
d:if j==0{g=i
goto a
}
t= *_i32(a,uint32(l0)+4)
if uint32(t)<uint32(l1+l2){g=i
goto a
}
A= *_i64(a,uint32(l0)+16)
if A==0{goto e
}
k= *_i32(a,uint32(l0)+uint32(_consts[49]))
if k!=0{goto f
}
n=0
g:b=Fn11454(m,16400)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
o=0
*_i32(a,uint32(b)+8)=o
*_i64(a,uint32(b))=0
w= *_i32(a,uint32(l0)+uint32(_consts[50]))
if w==o{goto h
}
*_i32(a,uint32(n)+8)=b
i: *_i32(a,uint32(l0)+uint32(_consts[49]))=b
f=b
h=0
j: *_i64(a,uint32(f))=h+1
e=f+base.I32_wrap_i64(h)<<4+16
k: *_i32(a,uint32(l3))=e
if l2==0{goto l
}
d=Fn11462(m,(l2+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(d)+16)=l2
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
p=d+20
if l2!=0{goto m
}
n:z=0
*_u8(a,uint32(p+l2))=uint8(z)
q=d
r=262
o: *_i32(a,uint32(e)+8)=r
*_i32(a,uint32(e))=q
g=0
a:return g
c:j=l1
goto d
e:u= *_i32(a,uint32(l0))
e=u
goto k
f:c=k
p:s= *_i64(a,uint32(c))
if s!=1024{f=c
h=s
goto j
}
l= *_i32(a,uint32(c)+8)
if l!=0{c=l
goto p
}
n=c
goto g
b:return 0
h: *_i32(a,uint32(l0)+uint32(_consts[50]))=b
goto i
l:x= *(*int32)(unsafe.Add(a,_consts[25]))
q=x
r=6
goto o
m:base.MemoryCopy(m,p,l1,l2)
goto n
}
func Fn4959(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,b,p,q,r,h,s,t,u,d,e,v,w,x int32
var y,z,A,B,c,C,i,D,E,F,G,j,H,f,I int32
var g,J,k int64
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
b=o-48
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(b)+36)=r
*_i32(a,uint32(b)+32)=b+44
if q==8{goto d
}
h=0
e:s=Fn11539(m,p,h,9242667,b+32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+44)
d= *_i32(a,uint32(u))
e= *_i32(a,uint32(d-8))
if e==0{goto f
}
y= *_i32(a,uint32(e)+8)
if uint32(y)<=1{goto g
}
c= *_i32(a,uint32(e))
C= *_i32(a,uint32(c)+96)
i=m.T0[C].(func(*base.Module,int32)int32)(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if i==0{goto h
}
E=Fn13254(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=E
G= *_i32(a,uint32(c)+60)
j=m.T0[G].(func(*base.Module,int32)int32)(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if j==0{goto b
}
f=i
g=0
i:J=int64(*_u32(a,uint32(f)))
Fn11558(m,l1,g,J)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=g+1
if base.I64_extend_i32_u(j)!=k{f=f+4
g=k
goto i
}
b:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
d:h=l0+16
goto e
a:return
f:v= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9048228,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:z= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+16)=A
Fn13876(m,0,9022407,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
h: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn4990(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,e,o,p,q,c,d,r,s,t,u,v int32
var w,x,y,f,z,A,g,B,C,D,E,F,h int32
var i,G int64
j=m.G0
b=j-80
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[52]))
*_i32(a,uint32(b)+36)=n
*_i32(a,uint32(b+48))=b+60
*_i32(a,uint32(b)+32)=b+76
*_i32(a,uint32(b)+40)=b- -64
*_i32(a,uint32(b)+44)=b+72
if l==8{goto c
}
e=0
d:o=Fn11539(m,k,e,8572096,b+32)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+76)
c= *_i32(a,uint32(q))
d= *_i32(a,uint32(c-8))
if d==0{goto e
}
u= *_i32(a,uint32(d)+8)
if uint32(u)<=1{goto f
}
i= *_i64(a,uint32(b)+64)
if i<0{goto g
}
A= *_i32(a,uint32(d))
g= *_i32(a,uint32(A))
B= *_i32(a,uint32(b)+72)
G=int64(*_u32(a,uint32(b)+60))
C= *_i32(a,uint32(g)+4)
D= *_i32(a,uint32(C)+76)
E=m.T0[D].(func(*base.Module,int32,int32,int32,int64)int32)(m,g,base.I32_wrap_i64(i),B,G)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto h
}
h=3
i: *_i32(a,uint32(l1)+8)=h
b:m.G0=b+80
return
c:e=l0+16
goto d
a:return
e:r= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
Fn13876(m,0,9048228,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:v= *_i32(a,uint32(c)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b)+16)=w
Fn13876(m,0,9022407,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:y=int32(*_u8(a,uint32(l0)+24))
if y==8{goto j
}
f=2
k:Fn11511(m,f,9434711,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
j:f=1
goto k
h:h=2
goto i
}
func Fn5006(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,c,b,f,o,p,q,g,r,s,t,d,e,u,v int32
var w,x,y,z,A,B,h,C,D,E,F,G,H,i,I,j int32
var k int32
var J int64
l=m.G0
n=m.G4
if l-n<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
f=0
*_i32(a,uint32(b)+56)=f
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[52]))
*_i32(a,uint32(b)+36)=q
*_i32(a,uint32(b)+32)=c+ -4
*_i32(a,uint32(b)+40)=c+ -16
if p==8{goto d
}
g=f
e:r=Fn11539(m,o,g,8805101,c+-32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(t))
e= *_i32(a,uint32(d-8))
if e==0{goto f
}
x= *_i32(a,uint32(e)+8)
if uint32(x)<=1{goto g
}
B= *_i32(a,uint32(e))
h= *_i32(a,uint32(B))
C= *_i32(a,uint32(b)+48)
D= *_i32(a,uint32(h)+4)
E= *_i32(a,uint32(D)+120)
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,h,C,c+-8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto h
}
*_i32(a,uint32(l1)+8)=4
j= *_i32(a,uint32(b)+56)
J= *_i64(a,uint32(b)+48)
if J==0{goto i
}
k=j
j: *_i64(a,uint32(l1))=base.I64_extend_i32_u(k)
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:g=l0+16
goto e
a:return
f:u= *_i32(a,uint32(d)+16)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b))=v
Fn13876(m,0,9048228,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:y= *_i32(a,uint32(d)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b)+16)=z
Fn13876(m,0,9022407,c+-48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:H=int32(*_u8(a,uint32(l0)+24))
if H==8{goto k
}
i=2
l:Fn11511(m,i,9296133,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
k:i=1
goto l
i:k=base.B2i32(j!=0)
goto j
}
func Fn5112(m*base.Module,l0 int32)int32{a:=m.M
var bf,bg,n,bh,o,bi,Z,bj,e,G,bk,aa,H,ab,p,q int32
var ac,bl,bm,ad,I,ae,J,r,bn,af,K,bo,ag,s,L,bp int32
var ah,bq,br,ai,t,aj,bs,f,g,ak,bt,N,al,am,bu,an int32
var bv,ao,ap,aq,u,ar,v,as,at,au,av,aw,ax,b,c,ay int32
var az,aA,aB,aC,aD,aE,aF,aG,h,bw,aH,bx,O,P,aI,aJ int32
var aK,w,aL,x,aM,aN,i,by,aO,bz,Q,R,aP,aQ,aR,y int32
var aS,z,aT,aU,j,bA,aV,bB,S,T,aW,aX,aY,A,aZ,B int32
var a0,a1,k,bC,a2,bD,U,V,a3,a4,a5,C,a6,D,a7,l int32
var bE,a8,bF,W,X,a9,ba,bb,E,bc,F,bd,d int32
var be,bG,bH,Y,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS int64
_,_=bj,bG
bf= *_i32(a,uint32(l0)+24)
bg= *_i32(a,uint32(l0)+16)
n=Fn11462(m,(bf-int32(uint32(bg^-1)>>30)&1)<<4+56)
a=m.M
bh=m.ExcPending
if bh!=0{goto i
}
*_i64(a,uint32(n))=0
o=l0
m:bi=int32(*_u8(a,uint32(o)))
if bi!=1{goto n
}
o:bj=27984408
e= *_i32(a,uint32(o)+4)
be= *_i64(a,uint32(e)+8)
if be==0{goto p
}
Y=be
q:G= *(*int32)(unsafe.Add(a,_consts[53]))
bk= *(*int32)(unsafe.Add(a,_consts[54]))
aa= *_i32(a,uint32(G+(bk|base.I32_wrap_i64(Y))<<2))
if aa== -1{goto r
}
H=aa+G
ab= *_i32(a,uint32(H)+24)
if ab==e{J=H
goto j
}
p=H
q=ab
s:bI= *_i64(a,uint32(p)+16)
if bI!=Y{goto b
}
if q==0{goto b
}
ac= *_i32(a,uint32(q)+16)
bl= *_i32(a,uint32(e)+16)
if ac!=bl{goto b
}
bm=Fn37983(m,q+20,e+20,ac)
a=m.M
if bm==0{J=p
goto j
}
b:ad= *_i32(a,uint32(p)+12)
if ad== -1{goto t
}
I=ad+G
ae= *_i32(a,uint32(I)+24)
if ae!=e{p=I
q=ae
goto s
}
J=I
j:r=J
k:if r!=0{goto u
}
af=0
v: *_i32(a,uint32(n)+4)=af
K=n+8
Fn13598(m,K,l0)
a=m.M
bo=m.ExcPending
if bo!=0{goto i
}
ag=0
*_i32(a,uint32(K)+24)=ag
s= *_i32(a,uint32(l0)+24)
if s==ag{goto c
}
L=n+40
bp=int32(*_u8(a,uint32(l0)+19))
if bp&2==0{goto l
}
ah= *_i32(a,uint32(l0)+216)
if ah==0{goto l
}
bq= *(*int32)(unsafe.Add(a,_consts[55]))
br= *_i32(a,uint32(bq+ah))
ai=br
w:t= *_i32(a,uint32(ai))
aj=t+s<<4
bs=int32(*_u8(a,uint32(l0)))
if bs!=1{goto x
}
aq=s&3
if aq!=0{goto y
}
aw=L
ax=t
z:if uint32((s-1)&268435455)<3{goto c
}
b=aw
c=ax
A:bL= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=bL
bM= *_i64(a,uint32(c))
*_i64(a,uint32(b))=bM
ay=24
bN= *_i64(a,uint32(c+ay))
*_i64(a,uint32(b+ay))=bN
az=16
bO= *_i64(a,uint32(c+az))
*_i64(a,uint32(b+az))=bO
aA=40
bP= *_i64(a,uint32(c+aA))
*_i64(a,uint32(b+aA))=bP
aB=32
bQ= *_i64(a,uint32(c+aB))
*_i64(a,uint32(b+aB))=bQ
aC=48
bR= *_i64(a,uint32(c+aC))
*_i64(a,uint32(b+aC))=bR
aD=56
bS= *_i64(a,uint32(c+aD))
*_i64(a,uint32(b+aD))=bS
aE= -64
aF=c-aE
if aF!=aj{b=b-aE
c=aF
goto A
}
c:aG=27984468
h= *(*int32)(unsafe.Add(a,_consts[56]))
if l0==h{d=aG
goto a
}
bw=int32(*_u8(a,uint32(h)+16))
if bw&1!=0{goto B
}
aK=l0
C:w= *_i32(a,uint32(aK)+8)
aL=base.B2i32(w==h)
if w==h{x=aL
goto d
}
if w!=0{aK=w
goto C
}
x=aL
d:aM=x
D:if aM!=0{d=aG
goto a
}
aN=27984576
i= *(*int32)(unsafe.Add(a,_consts[57]))
if l0==i{d=aN
goto a
}
by=int32(*_u8(a,uint32(i)+16))
if by&1!=0{goto E
}
aR=l0
F:y= *_i32(a,uint32(aR)+8)
aS=base.B2i32(y==i)
if y==i{z=aS
goto e
}
if y!=0{aR=y
goto F
}
z=aS
e:aT=z
G:if aT!=0{d=aN
goto a
}
aU=27984684
j= *(*int32)(unsafe.Add(a,_consts[52]))
if l0==j{d=aU
goto a
}
bA=int32(*_u8(a,uint32(j)+16))
if bA&1!=0{goto H
}
aY=l0
I:A= *_i32(a,uint32(aY)+8)
aZ=base.B2i32(A==j)
if A==j{B=aZ
goto f
}
if A!=0{aY=A
goto I
}
B=aZ
f:a0=B
J:if a0!=0{d=aU
goto a
}
a1=27984792
k= *(*int32)(unsafe.Add(a,_consts[51]))
if l0==k{d=a1
goto a
}
bC=int32(*_u8(a,uint32(k)+16))
if bC&1!=0{goto K
}
a5=l0
L:C= *_i32(a,uint32(a5)+8)
a6=base.B2i32(C==k)
if C==k{D=a6
goto g
}
if C!=0{a5=C
goto L
}
D=a6
g:a7=D
M:if a7!=0{d=a1
goto a
}
l= *(*int32)(unsafe.Add(a,_consts[58]))
if l!=l0{goto N
}
O:d=27984900
a: *_i32(a,uint32(n)+28)=d
return K
i:return 0
n:Z= *_i32(a,uint32(o)+8)
if Z!=0{o=Z
goto m
}
goto o
p:bG=Fn13772(m,e)
a=m.M
bH= *_i64(a,uint32(e)+8)
Y=bH
goto q
r:r=0
goto k
t:r=0
goto k
u:bn= *_i32(a,uint32(r))
af=bn
goto v
l:ai=l0+32
goto w
x:f=L
g=t
P:ak=4
bt= *_i32(a,uint32(g+ak))
N= *_i32(a,uint32(g))
al=8
am= *_i32(a,uint32(g+al))
*_i32(a,uint32(f+al))=am
*_i32(a,uint32(f+ak))=bt
*_i32(a,uint32(f))=N
if am&65280!=0{goto Q
}
R:an=12
bv= *_i32(a,uint32(g+an))
*_i32(a,uint32(f+an))=bv
ao=16
ap=g+ao
if ap!=aj{f=f+ao
g=ap
goto P
}
goto c
Q:bu= *_i32(a,uint32(N))
*_i32(a,uint32(N))=bu+1
goto R
y:u=L
ar=aq
v=t
S:bJ= *_i64(a,uint32(v)+8)
*_i64(a,uint32(u)+8)=bJ
bK= *_i64(a,uint32(v))
*_i64(a,uint32(u))=bK
as=16
at=u+as
au=v+as
av=ar-1
if av!=0{u=at
ar=av
v=au
goto S
}
aw=at
ax=au
goto z
B:aH= *_i32(a,uint32(l0)+312)
if aH==0{goto T
}
bx= *_i32(a,uint32(l0)+328)
O=bx
P=aH-1
U:aI= *_i32(a,uint32(O))
aJ=base.B2i32(aI==h)
if aI==h{x=aJ
goto d
}
if P!=0{O=O+4
P=P-1
goto U
}
x=aJ
goto d
T:aM=0
goto D
E:aO= *_i32(a,uint32(l0)+312)
if aO==0{goto V
}
bz= *_i32(a,uint32(l0)+328)
Q=bz
R=aO-1
W:aP= *_i32(a,uint32(Q))
aQ=base.B2i32(aP==i)
if aP==i{z=aQ
goto e
}
if R!=0{Q=Q+4
R=R-1
goto W
}
z=aQ
goto e
V:aT=0
goto G
H:aV= *_i32(a,uint32(l0)+312)
if aV==0{goto X
}
bB= *_i32(a,uint32(l0)+328)
S=bB
T=aV-1
Y:aW= *_i32(a,uint32(S))
aX=base.B2i32(aW==j)
if aW==j{B=aX
goto f
}
if T!=0{S=S+4
T=T-1
goto Y
}
B=aX
goto f
X:a0=0
goto J
K:a2= *_i32(a,uint32(l0)+312)
if a2==0{goto Z
}
bD= *_i32(a,uint32(l0)+328)
U=bD
V=a2-1
aa:a3= *_i32(a,uint32(U))
a4=base.B2i32(a3==k)
if a3==k{D=a4
goto g
}
if V!=0{U=U+4
V=V-1
goto aa
}
D=a4
goto g
Z:a7=0
goto M
N:bE=int32(*_u8(a,uint32(l)+16))
if bE&1!=0{goto ab
}
bb=l0
ac:E= *_i32(a,uint32(bb)+8)
bc=base.B2i32(E==l)
if E==l{F=bc
goto h
}
if E!=0{bb=E
goto ac
}
F=bc
h:bd=F
ad:if bd==0{d=27985004
goto a
}
goto O
ab:a8= *_i32(a,uint32(l0)+312)
if a8==0{goto ae
}
bF= *_i32(a,uint32(l0)+328)
W=bF
X=a8-1
af:a9= *_i32(a,uint32(W))
ba=base.B2i32(a9==l)
if a9==l{F=ba
goto h
}
if X!=0{W=W+4
X=X-1
goto af
}
F=ba
goto h
ae:bd=0
goto ad
}
func Fn5123(m*base.Module,l0 int32){b:=m.M
var c,d,e,a,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t int32
var u,v,w int64
_,_,_=i,l,p
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
a=e-160
m.G0=a
Fn9005(m)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+116))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+112))=8467779
Fn9007(m,2,a+112)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+100))=9432956
*(*int32)(unsafe.Add(b,uint32(a)+96))=8740998
Fn9007(m,2,a+96)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
u= *(*int64)(unsafe.Add(b,_consts[59]))
*(*int64)(unsafe.Add(b,uint32(a)+80))=u
i=Fn11088(m,a+128,32,9012999,a+80)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+64))=8572729
*(*int32)(unsafe.Add(b,uint32(a)+68))=a+128
Fn9007(m,2,a- -64)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
v= *(*int64)(unsafe.Add(b,_consts[60]))
*(*int64)(unsafe.Add(b,uint32(a)+48))=v
l=Fn11088(m,a+128,32,9012999,a+48)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+32))=8572703
*(*int32)(unsafe.Add(b,uint32(a)+36))=a+128
Fn9007(m,2,a+32)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
w= *(*int64)(unsafe.Add(b,_consts[61]))
*(*int64)(unsafe.Add(b,uint32(a)+16))=w
p=Fn11088(m,a+128,32,9012999,a+16)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=8572765
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+128
Fn9007(m,2,a)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn9008(m)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn11006(m,l0)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
m.G0=a+160
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn5329(m*base.Module,l0 int32,l1 int32){a:=m.M
var ay,az,o,p,P,w,aA,x,Q,y,z,aB,R,aC,S,k int32
var b,aD,T,U,V,A,d,B,e,C,aE,aF,D,W,X,Y int32
var q,r,aG,aH,aI,Z,aa,E,f,F,g,G,aJ,aK,H,ab int32
var ac,ad,s,t,aL,aM,aN,aO,ae,aP,af,aQ,ag,c,ah,ai int32
var aR,aS,I,aj,aT,aU,ak,al,aV,aW,l,am,an,ao,J,h int32
var K,i,L,aX,aY,N,ap,aq,ar,u,v,aZ,a0,a1,a2,a3 int32
var as,a4,a5,n,at,O,au,a6,j,av,a7,a8,a9,ba,bb,aw int32
var ax int32
ay= *_i32(a,uint32(l0)+28)
if ay!=0{goto j
}
o=9317794
p=0
Fn37763(m)
a=m.M
P=Fn37989(m,o,61)
a=m.M
if o==P{goto k
}
w=P-o
aA=int32(*_u8(a,uint32(w)+uint32(_consts[62])))
if aA!=0{k=p
goto c
}
x= *(*int32)(unsafe.Add(a,_consts[63]))
if x==0{k=p
goto c
}
Q= *_i32(a,uint32(x))
if Q==0{k=p
goto c
}
y=Q
z=x+4
l:aB=Fn38000(m,o,y,w)
a=m.M
if aB==0{goto m
}
n:S= *_i32(a,uint32(z))
if S!=0{y=S
z=z+4
goto l
}
k=p
c:b=k
o:if b!=0{goto p
}
aO= *(*int32)(unsafe.Add(a,_consts[64]))
ae=Fn13251(m,aO,9066081,12)
a=m.M
if ae==0{goto q
}
aP= *_i32(a,uint32(ae))
af= *_i32(a,uint32(20+aP))
aQ= *(*int32)(unsafe.Add(a,_consts[25]))
if af!=0{goto r
}
ag=aQ
s:c=ag
t:if c==0{goto u
}
ah= *_i32(a,uint32(c)+16)
if ah==4{goto v
}
I=ah
w:if I==3{goto x
}
ak=I
y:if ak!=2{goto h
}
al=2
aV=Fn13678(m,c+20,al,8746113,al)
a=m.M
if aV!=0{goto h
}
l=1
d:if l!=0{goto b
}
a:return
j:Fn11501(m)
a=m.M
az=m.ExcPending
if az==0{return
}
i:return
b:a2=Fn13254(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto i
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a2
as= *(*int32)(unsafe.Add(a,_consts[65]))
if as==0{goto a
}
a4= *(*int32)(unsafe.Add(a,_consts[66]))
a5= *(*int32)(unsafe.Add(a,_consts[67]))
n=a5
at=0
O=a4
au=as
z:if O&4!=0{goto A
}
a6= *_i32(a,uint32(n)+24)
j=a6
av=n+32
B:a7=int32(*_u8(a,uint32(n)+8))
if a7!=0{goto C
}
aw=O
D:ax=au-1
if ax!=0{n=av
at=j
O=aw
au=ax
goto z
}
goto a
E:am=8746113
an=int32(*_u8(a,uint32(b)))
if an!=0{goto F
}
ar=am
G:u=ar
v=0
e:aZ=Fn37838(m,v)
a=m.M
a0=int32(*_u8(a,uint32(u)))
a1=Fn37838(m,a0)
a=m.M
if aZ-a1!=0{goto a
}
goto b
k:b=0
goto o
H:k=R+1
goto c
m:R=y+w
aC=int32(*_u8(a,uint32(R)))
if aC==61{goto H
}
goto n
p:aD=Fn37997(m,b)
a=m.M
switch aD-1{case 0:goto I
case 1:goto E
case 2:default:goto a
}
U=8866974
V=int32(*_u8(a,uint32(b)))
if V!=0{goto J
}
Y=U
K:q=Y
r=0
f:aG=Fn37838(m,r)
a=m.M
aH=int32(*_u8(a,uint32(q)))
aI=Fn37838(m,aH)
a=m.M
if aG-aI==0{goto a
}
Z=8578816
aa=int32(*_u8(a,uint32(b)))
if aa!=0{goto L
}
ad=Z
M:s=ad
t=0
g:aL=Fn37838(m,t)
a=m.M
aM=int32(*_u8(a,uint32(s)))
aN=Fn37838(m,aM)
a=m.M
if aL-aN==0{goto b
}
goto a
I:T=int32(*_u8(a,uint32(b)))
if T==49{goto b
}
if T==121{goto b
}
goto a
J:A=b+1
d=U
B=2
e=V
N:C=int32(*_u8(a,uint32(d)))
if C==0{q=d
r=e
goto f
}
if B==0{q=d
r=e
goto f
}
if e!=C{goto O
}
P:D=1
W=d+D
X=int32(*_u8(a,uint32(A)))
if X!=0{A=A+D
d=W
B=B-D
e=X
goto N
}
Y=W
goto K
O:aE=Fn37838(m,e)
a=m.M
aF=Fn37838(m,C)
a=m.M
if aE!=aF{q=d
r=e
goto f
}
goto P
L:E=b+1
f=Z
F=2
g=aa
Q:G=int32(*_u8(a,uint32(f)))
if G==0{s=f
t=g
goto g
}
if F==0{s=f
t=g
goto g
}
if g!=G{goto R
}
S:H=1
ab=f+H
ac=int32(*_u8(a,uint32(E)))
if ac!=0{E=E+H
f=ab
F=F-H
g=ac
goto Q
}
ad=ab
goto M
R:aJ=Fn37838(m,g)
a=m.M
aK=Fn37838(m,G)
a=m.M
if aJ!=aK{s=f
t=g
goto g
}
goto S
q:c=0
goto t
r:ag=af
goto s
u:l=0
goto d
v:ai=4
aR=Fn13678(m,c+20,ai,8879606,ai)
a=m.M
if aR!=0{aS= *_i32(a,uint32(c)+16)
I=aS
goto w
}
l=1
goto d
h:aW=Fn37968(m,c+20)
a=m.M
l=base.B2i32(aW!=0)
goto d
x:aj=3
aT=Fn13678(m,c+20,aj,8578816,aj)
a=m.M
if aT!=0{aU= *_i32(a,uint32(c)+16)
ak=aU
goto y
}
l=1
goto d
F:ao=1
J=b+ao
h=am
K=ao
i=an
T:L=int32(*_u8(a,uint32(h)))
if L==0{u=h
v=i
goto e
}
if K==0{u=h
v=i
goto e
}
if i!=L{goto U
}
V:N=1
ap=h+N
aq=int32(*_u8(a,uint32(J)))
if aq!=0{J=J+N
h=ap
K=K-N
i=aq
goto T
}
ar=ap
goto G
U:aX=Fn37838(m,i)
a=m.M
aY=Fn37838(m,L)
a=m.M
if aX!=aY{u=h
v=i
goto e
}
goto V
A:j=at
av=n+16
goto B
C:a8=int32(*_u8(a,uint32(j)+4))
if a8&64==0{goto W
}
X:Fn11570(m,l1,j)
a=m.M
ba=m.ExcPending
if ba!=0{goto i
}
bb= *(*int32)(unsafe.Add(a,_consts[66]))
aw=bb
goto D
W:a9= *_i32(a,uint32(j))
*_i32(a,uint32(j))=a9+1
goto X
}
func Fn5418(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,c,b,w,x,y,z,A,B,p,C,e,f,g,h,D int32
var i,j,k,q,r,s,l,t,n,u,E,d int32
var F,G,o,H int64
v=m.G0
c=v-16
m.G0=c
b= *_i32(a,uint32(l0-8))
*_i32(a,uint32(l4)+8)=1
w= *_i32(a,uint32(l1)+16)
if w!=11{goto d
}
F= *_i64(a,uint32(l1)+20)
G= *_i64(a,uint32(l1+23))
if F^8247308598697620849|(G^7453010373643565426)!=0{goto d
}
x=Fn13554(m,b+96,l1,l2,l3,l4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=x
c:m.G0=c+16
return d
d:z=Fn13703(m,l1,c+8,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==4{goto g
}
p= *_i32(a,uint32(b)+32)
if p<=0{goto b
}
C= *_i32(a,uint32(b)+28)
e=C
f=0
h:g= *_i32(a,uint32(e))
if g==l1{goto e
}
h= *_i32(a,uint32(g)+16)
D= *_i32(a,uint32(l1)+16)
if h==D{goto i
}
j:u=f+1
if p!=u{e=e+24
f=u
goto h
}
b: *_i32(a,uint32(l4)+8)=1
d=l4
goto c
a:return 0
g:o= *_i64(a,uint32(c)+8)
if o<0{goto b
}
H=int64(*_i32(a,uint32(b)+32))
if H<=o{goto b
}
Fn5384(m,b,l4,base.I32_wrap_i64(o),0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=l4
goto c
k:Fn5384(m,b,l4,f,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l4!=0{d=l4
goto c
}
goto b
e:goto k
i:i=0
if h==i{n=i
goto f
}
j=g+20
k=l1+20
q=h
l:r=int32(*_u8(a,uint32(j)))
s=int32(*_u8(a,uint32(k)))
if r==s{goto m
}
n=r-s
f:if n==0{goto e
}
goto j
m:l=1
t=q-l
if t!=0{j=j+l
k=k+l
q=t
goto l
}
n=i
goto f
}
func Fn5512(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,q,k,r,c,d,s,l,t,i,u,v,w,f,g int32
var x,e,n,o,y,p,z,h,A,B,C,D int32
b= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(b)+4)
if j==0{goto c
}
q= *_i32(a,uint32(l0)+28)
k=Fn36666(m,j,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=Fn37997(m,k)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
l=d+20
if c!=0{goto d
}
e:t=0
*_u8(a,uint32(c+l))=uint8(t)
i=q+l1*24
*_i32(a,uint32(i))=d
u= *_i32(a,uint32(b)+4)
v=Fn36670(m,u,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i64(a,uint32(i)+8)=base.I64_extend_i32_s(v)
f= *_i32(a,uint32(b)+4)
g=0
x=m.G0
e=x-16
m.G0=e
if f==g{h=g
goto b
}
n= *_i32(a,uint32(f)+4)
o=0
if base.B2i32(l1<n)&base.B2i32(o<=l1)==o{goto f
}
p= *_i32(a,uint32(f)+8)
if p==0{h=g
goto b
}
z= *_i32(a,uint32(p+l1*28)+24)
h=z
b:m.G0=e+16
*_i64(a,uint32(i)+16)=base.I64_extend_i32_s(h)
A= *_i32(a,uint32(b)+4)
B=Fn36669(m,A,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+8)
*_i32(a,uint32(D+l1<<2))=B
return 1
c:return 0
a:return 0
d:base.MemoryCopy(m,l,k,c)
goto e
f: *_i32(a,uint32(e))=l1
*_i32(a,uint32(e)+4)=n-1
Fn36630(m,f+100,9095395,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=g
goto b
}
func Fn6466(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,u,b,j,v,e,w,x,k,l,y,n,o,p,q,r int32
var s,z,f,g,h,i,A,c,B,C,D,E,F,G,t int32
d=0
u=m.G0
b=u-16
m.G0=b
*_i32(a,uint32(b)+8)=d
*_i64(a,uint32(b))=0
j= *_i32(a,uint32(l0)+28)
if j&-2!=2{goto f
}
e=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==6{goto g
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
h:m.G0=b+16
return t
b:Fn6483(m,b,c|2,9325767,4)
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
if c!=0{goto i
}
e:F= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=F
G= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=G
t=0
goto h
j:c=base.B2i32(s!=0)
goto b
k:c=0
goto b
f:Fn11502(m,2,3)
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
g:x= *_i32(a,uint32(e))
n=x
goto c
i:Fn6484(m,b,9178245,3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto e
goto e
}
func Fn6468(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,v,b,j,w,e,x,y,k,l,z,n,o,p,q,r int32
var s,A,f,g,h,i,B,d,C,D,E,t,F,G,u int32
c=0
v=m.G0
b=v-16
m.G0=b
*_i32(a,uint32(b)+8)=c
*_i64(a,uint32(b))=0
j= *_i32(a,uint32(l0)+28)
if j&-2!=2{goto e
}
e=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==6{goto f
}
k=1
l=Fn11520(m,e,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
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
B=m.ExcPending
if B!=0{goto a
}
u= -1
g:m.G0=b+16
return u
b:Fn6483(m,b,2,9223660,8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn6526(m,b,n,l1,l4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn6523(m,b,l0- -64,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if d!=0{goto h
}
t= -559038242
i: *_i32(a,uint32(l5))=t
F= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=F
G= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=G
u=c
goto g
j:d=base.B2i32(s!=0)
goto b
k:d=0
goto b
e:Fn11502(m,2,3)
a=m.M
w=m.ExcPending
if w==0{f=c
g=c
h=c
i=1
goto d
}
a:return 0
c:if j==2{d=0
goto b
}
o=int32(*_u8(a,uint32(l0)+88))
if o==3{d=1
goto b
}
p=2
if o==p{goto k
}
q=3
r=l0+80
s=Fn11523(m,r,q)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if s!=2{goto j
}
f=r
g=q
h=p
i=9
goto d
f:y= *_i32(a,uint32(e))
n=y
goto c
h:t=0
goto i
}
func Fn6490(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,k,l,n,o,b,p,q,r,s,g,t,u,v,h,w int32
var x,y,z,A,c,d,i,j,B,C,D,E,e int32
var F int64
_,_=r,C
if l0==0{goto c
}
f= *_i32(a,uint32(l0))
if f!=0{goto d
}
e:if l2!=0{goto f
}
g:e=0
*_u8(a,uint32(l0)+93)=uint8(e)
*_i32(a,uint32(l0)+88)=e
return e
c:return-1
d:k=int32(*_u8(a,uint32(l0)+92))
if k==1{goto h
}
C=Fn11207(m,f,3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b: *_i32(a,uint32(l0))=0
goto e
h:F=Fn13411(m,9065944,30)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if F!=0{goto i
}
b=0
j:if l1==0{goto k
}
l:q= *_i32(a,uint32(l0))
r=Fn11207(m,q,19)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g= *_i32(a,uint32(l0)+152)
if g!=0{goto m
}
n:if b==0{goto b
}
u= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=u-1
goto b
a:return 0
i:n=Fn6493(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=n
goto j
o:if b==0{goto b
}
v= *_i32(a,uint32(b)+12)
h=v+11
w=int32(*_u8(a,uint32(b)+20))
if w!=0{goto p
}
z=Fn11462(m,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=z
q: *_i32(a,uint32(c)+4)=0
d= *_i32(a,uint32(b))
*_i32(a,uint32(c))=d
if d!=0{goto r
}
i=b
s: *_i32(a,uint32(i)+4)=c
*_i32(a,uint32(b))=c
j= *_i32(a,uint32(b)+12)
if j!=0{goto t
}
u:B= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=B+1
goto b
k:p=int32(*_u16(a,uint32(l0)+148))
if p==0{goto o
}
goto l
m:Fn11415(m,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+160)=0
*_i64(a,uint32(l0)+152)=0
goto n
p:x=Fn11413(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
goto q
r:i=d
goto s
t:base.MemoryCopy(m,c+8,l0,j)
goto u
f:E=0
*_u16(a,uint32(l0)+148)=uint16(E)
goto g
}
func Fn6589(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 float64,l5 int32,l6 int32,l7 int64)int32{a:=m.M
var b,l,c,n,j,d,g,e,f,o,k,p,h int32
var i int64
b=Fn11470(m,1,208)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=Fn11462(m,(l1+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(c)+16)=l1
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
j=c+20
if l1!=0{goto c
}
d:d=0
*_i32(a,uint32(b)+88)=d
*_i32(a,uint32(b)+8)=c
*_u8(a,uint32(l1+j))=uint8(d)
*_i32(a,uint32(b)+48)=10
i=l7*1000
*_i64(a,uint32(b)+40)=i
g=b+56
*_i64(a,uint32(g)+24)=0
*_i64(a,uint32(g)+16)=i
*_i64(a,uint32(g)+8)=i
*_i32(a,uint32(g))=d
*_u8(a,uint32(b)+92)=uint8(base.B2i32(l5!=d))
if l5==d{goto b
}
if l6==0{goto b
}
e=Fn37997(m,l6)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
k=f+20
if e!=0{goto e
}
f: *_i32(a,uint32(b)+96)=f
p=0
*_u8(a,uint32(k+e))=uint8(p)
b:h=0
*_u16(a,uint32(b)+148)=uint16(h)
*_i32(a,uint32(b)+120)=h
*_i32(a,uint32(b)+112)=h
*_f64(a,uint32(b)+32)=l4
*_f64(a,uint32(b)+24)=l3
*_i32(a,uint32(b)+12)=l2
return b
a:return 0
c:base.MemoryCopy(m,j,l0,l1)
goto d
e:base.MemoryCopy(m,k,l6,e)
goto f
}
func Fn6616(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,g,h,i,j,k,l,d,n,o,p,q,r,s,t int32
var u,v,w,x,e,y,z,A,B,C,D,f,E int32
var F,G int64
c=m.G0
b=c+ -64
m.G0=b
g=int32(*_u8(a,uint32(l1)))
if g!=1{goto b
}
F= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+36)=4294967336
*_i64(a,uint32(b)+44)=F
*_i32(a,uint32(b)+32)=9406795
h=Fn6514(m,l0,0,c+-4,9330920,9207465,c+-32)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b)+60)
k=Fn6489(m,l0,j,h)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k<0{goto c
}
d=Fn6501(m,l0,c+-8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d==0{goto c
}
o=0
*_u8(a,uint32(l1))=uint8(o)
Fn11415(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c:q= *_i32(a,uint32(b)+60)
Fn11415(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=int32(*_u8(a,uint32(l1)))
if s!=1{goto b
}
G= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+4)=4294967391
*_i64(a,uint32(b)+12)=G
*_i32(a,uint32(b))=9007309
t=Fn6514(m,l0,0,c+-4,9263845,9207465,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+60)
w=Fn6489(m,l0,v,t)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w<0{goto d
}
e=Fn6501(m,l0,c+-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if e==0{goto d
}
z=0
*_u8(a,uint32(l1))=uint8(z)
Fn11415(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d:B= *_i32(a,uint32(b)+60)
Fn11415(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u8(a,uint32(l1)))
if D!=1{goto b
}
f=0
Fn10898(m,f,2,8809688,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b- -64
return
a:return
}
func Fn6644(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,e,p,q,f,r,s,c,t,u,g,v int32
var h,d,i,w,x,y,z,A,B,C,D,E,F,G,j,H int32
var I int32
var J,K int64
_=F
k=m.G0
b=k-32
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[68]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+28
if n==8{goto d
}
e=0
e:p=Fn11539(m,l,e,9242667,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
f= *_i32(a,uint32(b)+28)
r=int32(*_u8(a,uint32(f)+8))
if r!=8{goto b
}
s= *_i32(a,uint32(f))
c= *_i32(a,uint32(s-8))
if c==0{goto b
}
t=Fn13254(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=t
g= *_i32(a,uint32(c)+80)
if g==0{goto c
}
v= *_i32(a,uint32(g))
if v==0{goto c
}
h=0
d=h
i=h
f:w=Fn13254(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=w
y= *_i32(a,uint32(c)+80)
z= *_i32(a,uint32(y)+4)
J=int64(*_i32(a,uint32(z+d+4)))
Fn11550(m,b+8,8428798,5,J)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(c)+80)
C= *_i32(a,uint32(B)+4)
K=int64(*_u32(a,uint32(C+d)))
Fn11550(m,b+8,8884994,5,K)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l1))
F=Fn13301(m,E,b+8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=i+1
H= *_i32(a,uint32(c)+80)
I= *_i32(a,uint32(H))
if uint32(j)<uint32(I){d=d+8
i=j
goto f
}
c:m.G0=b+32
return
b: *_i32(a,uint32(l1)+8)=2
goto c
d:e=l0+16
goto e
a:return
}
func Fn7285(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,R,S,s,t,T,U,u,V,W,X,v,w,Y,d,x int32
var Z,g,aa,y,h,z,A,k,B,l,e,f,n,ab,ac,C int32
var D,E,i,j,ad,ae,af,b,F,ag,G,H,I,o,p,J int32
var ah,K,ai,L,q,N,r,aj,c,ak,al,am,O,P int32
Q= *_i32(a,uint32(l0)+28)
if Q!=0{goto i
}
S= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(S-16))
if s==0{goto j
}
W=Fn13254(m)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=W
v= *(*int32)(unsafe.Add(a,_consts[69]))
w= *_i32(a,uint32(v)+20)
if w==0{goto d
}
Y= *_i32(a,uint32(v)+16)
d=Y
x=w<<5
k:Z=int32(*_u8(a,uint32(d+8)))
if Z==0{goto a
}
g= *_i32(a,uint32(d))
aa=int32(*_u8(a,uint32(g)))
if aa!=1{goto a
}
y= *_i32(a,uint32(g)+364)
if y==0{goto a
}
h= *_i32(a,uint32(d+24))
z= *_i32(a,uint32(y)+20)
A= *_i32(a,uint32(s)+20)
k=0
B=int32(*_u8(a,uint32(z)))
if B==k{i=A
j=k
goto c
}
l=z+1
e=A
f=B
l:n=int32(*_u8(a,uint32(e)))
if n==0{goto m
}
if f==n{goto e
}
ab=Fn37838(m,f)
a=m.M
ac=Fn37838(m,n)
a=m.M
if ab==ac{goto e
}
i=e
j=f
c:ad=Fn37838(m,j)
a=m.M
ae=int32(*_u8(a,uint32(i)))
af=Fn37838(m,ae)
a=m.M
if ad-af!=0{goto a
}
b= *_i32(a,uint32(h)+16)
F= *_i32(a,uint32(g)+4)
ag= *_i32(a,uint32(F)+16)
if b!=ag{c=h
goto f
}
G=20
H=F+G
I=h+G
if H==I{goto n
}
if b==0{goto g
}
o=H
p=I
J=b
o:ah=int32(*_u8(a,uint32(o)))
K=int32(*_u8(a,uint32(ah)+uint32(_consts[70])))
ai=int32(*_u8(a,uint32(p)))
L=int32(*_u8(a,uint32(ai)+uint32(_consts[70])))
if K==L{goto p
}
r=K-L
h:if r!=0{c=h
goto f
}
aj= *_i32(a,uint32(g)+4)
c=aj
f:ak=int32(*_u8(a,uint32(c)+4))
if ak&64==0{goto q
}
r:Fn11570(m,l1,c)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
a:O=32
P=x-O
if P!=0{d=d+O
x=P
goto k
}
d:return
i:Fn11501(m)
a=m.M
R=m.ExcPending
if R==0{return
}
b:return
j:t= *(*int32)(unsafe.Add(a,_consts[26]))
if t!=0{goto s
}
t:u=0
Fn13876(m,u,8521472,u)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
return
s:T= *_i32(a,uint32(t)+16)
U= *(*int32)(unsafe.Add(a,_consts[71]))
if T==U{goto d
}
goto t
u:i=D
j=k
goto c
m:i=e
j=f
goto c
e:C=1
D=e+C
E=int32(*_u8(a,uint32(l)))
if E!=0{l=l+C
e=D
f=E
goto l
}
goto u
n:r=0
goto h
g:r=base.B2i32(uint32(b)<uint32(b))-base.B2i32(uint32(b)<uint32(b))
goto h
p:q=1
N=J-q
if N!=0{o=o+q
p=p+q
J=N
goto o
}
goto g
q:al= *_i32(a,uint32(c))
*_i32(a,uint32(c))=al+1
goto r
}
func Fn7772(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,f,x,g,k,l,y,c,n,o,b,z,A,p,d,q int32
var B,C,e,D,r,s,h,E,t,F,G,H,I,i,u,J int32
var v,K int32
var L,w int64
j=0
f=Fn13254(m)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
g= *_i32(a,uint32(l0))
k= *_i32(a,uint32(g)+20)
if k!=0{goto c
}
d:Fn13803(m,l0)
a=m.M
K=m.ExcPending
if K==0{*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=f
return
}
b:return
c:l=l1+4
y= *_i32(a,uint32(g)+16)
c=j
n=j
o=k
b=y
e:z=int32(*_u8(a,uint32(g)+8))
if z&4!=0{goto f
}
A= *_i32(a,uint32(b)+24)
L= *_i64(a,uint32(b)+16)
p=c
d=A
w=L
q=b+32
g:B=int32(*_u8(a,uint32(b)+8))
switch B{case 0:goto a
default:e=b
case 10:goto h
}
i:D= *_i32(a,uint32(e))
r= *_i32(a,uint32(D-32))
if 1023<uint32(r){goto a
}
s= *_i32(a,uint32(l1))
if s==0{goto a
}
h=l
j:E= *_i32(a,uint32(h))
if r!=E{goto k
}
if d!=0{goto l
}
H=Fn13303(m,f,w,e)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
i=H
m:if i==0{goto a
}
u= *_i32(a,uint32(i))
J= *_i32(a,uint32(u))
*_i32(a,uint32(u))=J+1
a:v=o-1
if v!=0{c=p
n=d
o=v
b=q
goto e
}
goto d
f:p=c+1
d=n
w=base.I64_extend_i32_u(c)
q=b+16
goto g
h:C= *_i32(a,uint32(b))
e=C+8
goto i
k:t=h+4
if uint32(t)<uint32(l+s<<2){h=t
goto j
}
goto a
l:F=Fn13284(m,f,d,e)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
i=F
goto m
}
func Fn7893(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,c,o,p,q,r,s,t,u,v,d,w,g,x,y,e int32
var z,k,b,A,h,f,B,i,C,D,E,l,F,G,H,I int32
var J,K,L int32
var j,N,O,P,Q,R,S,T,U,V,W,X,Y int64
_=J
n=m.G0
c=n-16
m.G0=c
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=c+8
*_i32(a,uint32(c))=c+12
p=Fn11538(m,o,8635180,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto c
}
t= *_i32(a,uint32(c)+8)
if t!=32{goto d
}
d=Fn11443(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(d)+16)=64
j=0
*_i64(a,uint32(d)+8)=j
*_i64(a,uint32(d))=94489280513
g=d+20
x= *_i32(a,uint32(c)+12)
y=m.G0
e=y+ -64
m.G0=e
z=m.G0
k=208
b=z-k
m.G0=b
*_i64(a,uint32(b)+72)=j
*_i64(a,uint32(b)+64)=j
N= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(b))=N
O= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(b)+8)=O
P= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(b)+16)=P
Q= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(b)+24)=Q
R= *(*int64)(unsafe.Add(a,_consts[76]))
*_i64(a,uint32(b)+32)=R
S= *(*int64)(unsafe.Add(a,_consts[77]))
*_i64(a,uint32(b)+40)=S
T= *(*int64)(unsafe.Add(a,_consts[78]))
*_i64(a,uint32(b)+48)=T
U= *(*int64)(unsafe.Add(a,_consts[79]))
*_i64(a,uint32(b)+56)=U
Fn36909(m,b,x,32)
a=m.M
Fn36911(m,b,e)
a=m.M
m.G0=b+k
V= *_i64(a,uint32(e)+24)
*_i64(a,uint32(g)+24)=V
W= *_i64(a,uint32(e)+16)
*_i64(a,uint32(g)+16)=W
X= *_i64(a,uint32(e)+8)
*_i64(a,uint32(g)+8)=X
Y= *_i64(a,uint32(e))
*_i64(a,uint32(g))=Y
A=m.G0
h=A-16
*_i32(a,uint32(h)+12)=e
f=0
e:B= *_i32(a,uint32(h)+12)
i=0
*_u8(a,uint32(B+f))=uint8(i)
C= *_i32(a,uint32(h)+12)
*_u8(a,uint32(C+f+1))=uint8(i)
D= *_i32(a,uint32(h)+12)
*_u8(a,uint32(D+f+2))=uint8(i)
E= *_i32(a,uint32(h)+12)
*_u8(a,uint32(E+f+3))=uint8(i)
l=f+4
if 64!=l{f=l
goto e
}
F=Fn36997(m,d+52,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
m.G0=e- -64
if F!=0{goto f
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
L=0
*_u8(a,uint32(d)+84)=uint8(L)
b:m.G0=c+16
return
a:return
c:r= *(*int32)(unsafe.Add(a,_consts[26]))
Fn7880(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
d:u= *(*int32)(unsafe.Add(a,_consts[80]))
Fn11514(m,u,1,8840285,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
f:Fn11415(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[80]))
J=Fn11970(m,I,8647430,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
goto b
}
func Fn7936(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,q,r,s,t,d,u,v,w,f,g,h int32
var i,e,c,x,y,z,A,B,C,D,j int32
var k int64
_,_=v,B
l=m.G0
b=l-32
m.G0=b
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+16
*_i32(a,uint32(b)+4)=b+12
*_i32(a,uint32(b))=b+28
o=Fn11538(m,n,8785246,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto c
}
k= *_i64(a,uint32(b)+16)
if k&4294967289!=1{goto d
}
d= *_i32(a,uint32(b)+12)
if 3221225447<=uint32(d){goto e
}
f=base.I32_div_u_s(d,int32(3))
g=f*-3+d
if k&2==0{goto f
}
h=g+1
g:if g&3!=0{goto h
}
i=0
i:e=i+f<<2
c=Fn11462(m,(e+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
y= *_i32(a,uint32(b)+28)
z= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(b)+16)
B=Fn37031(m,c+20,e+1,y,z,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1))=c
D= *_i32(a,uint32(c)+4)
if D&64!=0{goto j
}
j=262
k: *_i32(a,uint32(l1)+8)=j
b:m.G0=b+32
return
a:return
c:q= *(*int32)(unsafe.Add(a,_consts[26]))
Fn7880(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
d:s= *(*int32)(unsafe.Add(a,_consts[80]))
Fn11514(m,s,2,8665231,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
e:u= *(*int32)(unsafe.Add(a,_consts[80]))
v=Fn11970(m,u,8435638,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
f:h=4
goto g
h:i=h
goto i
j:j=6
goto k
}
func Fn7986(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,g,h,q,e,i,j,r,s,d,t,u,v,w,c int32
var x,y,z,A,k,l,n,f,B int32
var C,o int64
_=u
p=m.G0
b=p-16
m.G0=b
*_i64(a,uint32(b)+8)= -1
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto e
}
if g==0{d=1
goto c
}
e=l0+48
i=int32(*_u8(a,uint32(l0)+56))
if i!=4{goto f
}
C= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=C
d=0
c:t= *(*int32)(unsafe.Add(a,_consts[81]))
u=Fn11547(m,l1,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l1))
c=w-256
if d!=0{goto g
}
o= *_i64(a,uint32(b)+8)
if uint64(o-128)<=18446744073709551488{goto h
}
A=base.I32_wrap_i64(o)
Fn2843(m,c)
a=m.M
*_u8(a,uint32(c+229))=uint8(A)
k=0
*_u8(a,uint32(c+228))=uint8(k)
*_i32(a,uint32(c+224))=k
b:m.G0=b+16
return
d:Fn11503(m,l,f,0,f,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
e:h=1
Fn11502(m,0,h)
a=m.M
q=m.ExcPending
if q==0{l=h
n=0
f=0
goto d
}
a:return
i:r=Fn11526(m,e,b+8,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{l=9
n=e
f=j
goto d
}
d=0
goto c
f:j=1
if i!=j{goto i
}
*_i64(a,uint32(b)+8)=0
d=1
goto c
g:Fn2843(m,c)
a=m.M
x=7936
*_u16(a,uint32(c+228))=uint16(x)
*_i32(a,uint32(c+224))=0
goto b
h:y= *(*int32)(unsafe.Add(a,_consts[80]))
Fn11514(m,y,1,8868753,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn7990(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,g,h,q,e,i,j,r,s,d,t,u,v,w,c int32
var x,y,z,A,k,l,n,f,B int32
var C,o int64
_=u
p=m.G0
b=p-16
m.G0=b
*_i64(a,uint32(b)+8)= -1
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto e
}
if g==0{d=1
goto c
}
e=l0+48
i=int32(*_u8(a,uint32(l0)+56))
if i!=4{goto f
}
C= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=C
d=0
c:t= *(*int32)(unsafe.Add(a,_consts[82]))
u=Fn11547(m,l1,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l1))
c=w-256
if d!=0{goto g
}
o= *_i64(a,uint32(b)+8)
if uint64(o-128)<=18446744073709551488{goto h
}
A=base.I32_wrap_i64(o)
Fn2843(m,c)
a=m.M
*_u8(a,uint32(c+229))=uint8(A)
k=0
*_u8(a,uint32(c+228))=uint8(k)
*_i32(a,uint32(c+224))=k
b:m.G0=b+16
return
d:Fn11503(m,l,f,0,f,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
e:h=1
Fn11502(m,0,h)
a=m.M
q=m.ExcPending
if q==0{l=h
n=0
f=0
goto d
}
a:return
i:r=Fn11526(m,e,b+8,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{l=9
n=e
f=j
goto d
}
d=0
goto c
f:j=1
if i!=j{goto i
}
*_i64(a,uint32(b)+8)=0
d=1
goto c
g:Fn2843(m,c)
a=m.M
x=7936
*_u16(a,uint32(c+228))=uint16(x)
*_i32(a,uint32(c+224))=0
goto b
h:y= *(*int32)(unsafe.Add(a,_consts[80]))
Fn11514(m,y,1,8868753,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn7994(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,g,h,q,e,i,j,r,s,d,t,u,v,w,c int32
var x,y,z,A,k,l,n,f,B int32
var C,o int64
_=u
p=m.G0
b=p-16
m.G0=b
*_i64(a,uint32(b)+8)= -1
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto e
}
if g==0{d=1
goto c
}
e=l0+48
i=int32(*_u8(a,uint32(l0)+56))
if i!=4{goto f
}
C= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=C
d=0
c:t= *(*int32)(unsafe.Add(a,_consts[83]))
u=Fn11547(m,l1,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l1))
c=w-256
if d!=0{goto g
}
o= *_i64(a,uint32(b)+8)
if uint64(o-128)<=18446744073709551488{goto h
}
A=base.I32_wrap_i64(o)
Fn2843(m,c)
a=m.M
*_u8(a,uint32(c+229))=uint8(A)
k=0
*_u8(a,uint32(c+228))=uint8(k)
*_i32(a,uint32(c+224))=k
b:m.G0=b+16
return
d:Fn11503(m,l,f,0,f,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
e:h=1
Fn11502(m,0,h)
a=m.M
q=m.ExcPending
if q==0{l=h
n=0
f=0
goto d
}
a:return
i:r=Fn11526(m,e,b+8,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{l=9
n=e
f=j
goto d
}
d=0
goto c
f:j=1
if i!=j{goto i
}
*_i64(a,uint32(b)+8)=0
d=1
goto c
g:Fn2843(m,c)
a=m.M
x=7936
*_u16(a,uint32(c+228))=uint16(x)
*_i32(a,uint32(c+224))=0
goto b
h:y= *(*int32)(unsafe.Add(a,_consts[80]))
Fn11514(m,y,1,8868753,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn7998(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,g,h,q,e,i,j,r,s,d,t,u,v,w,c int32
var x,y,z,A,k,l,n,f,B int32
var C,o int64
_=u
p=m.G0
b=p-16
m.G0=b
*_i64(a,uint32(b)+8)= -1
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto e
}
if g==0{d=1
goto c
}
e=l0+48
i=int32(*_u8(a,uint32(l0)+56))
if i!=4{goto f
}
C= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=C
d=0
c:t= *(*int32)(unsafe.Add(a,_consts[84]))
u=Fn11547(m,l1,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l1))
c=w-256
if d!=0{goto g
}
o= *_i64(a,uint32(b)+8)
if uint64(o-128)<=18446744073709551488{goto h
}
A=base.I32_wrap_i64(o)
Fn2843(m,c)
a=m.M
*_u8(a,uint32(c+229))=uint8(A)
k=0
*_u8(a,uint32(c+228))=uint8(k)
*_i32(a,uint32(c+224))=k
b:m.G0=b+16
return
d:Fn11503(m,l,f,0,f,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
e:h=1
Fn11502(m,0,h)
a=m.M
q=m.ExcPending
if q==0{l=h
n=0
f=0
goto d
}
a:return
i:r=Fn11526(m,e,b+8,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{l=9
n=e
f=j
goto d
}
d=0
goto c
f:j=1
if i!=j{goto i
}
*_i64(a,uint32(b)+8)=0
d=1
goto c
g:Fn2843(m,c)
a=m.M
x=7936
*_u16(a,uint32(c+228))=uint16(x)
*_i32(a,uint32(c+224))=0
goto b
h:y= *(*int32)(unsafe.Add(a,_consts[80]))
Fn11514(m,y,1,8868753,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn8189(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,j,b,d,k,l,n,e,o,p,q,f,g,r,s,t int32
var h,u,i,v,w,x int32
c=0
j=m.G0
b=j-48
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+44)=c
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=c
*_i32(a,uint32(b)+28)=c
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+28
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+36
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+12)=b+32
l=Fn11538(m,k,9198476,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
e= *_i32(a,uint32(b)+44)
if e!=0{goto c
}
f=44
d:g= *_i32(a,uint32(b)+40)
if g!=0{goto e
}
h=34
f:u= *_i32(a,uint32(b)+28)
i=Fn8842(m,u,3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i== -500{goto b
}
w= *_i32(a,uint32(b)+28)
if w!=0{goto g
}
h: *_i32(a,uint32(d-4056))=i
*_u8(a,uint32(d-4059))=uint8(h)
*_u8(a,uint32(d-4060))=uint8(f)
b:m.G0=b+48
return
a:return
c:o= *_i32(a,uint32(b)+36)
if o==1{q=int32(*_u8(a,uint32(e)))
f=q
goto d
}
Fn11511(m,1,8660953,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:r= *_i32(a,uint32(b)+32)
if r==1{t=int32(*_u8(a,uint32(g)))
h=t
goto f
}
Fn11511(m,2,8660953,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
g:x=0
*_u8(a,uint32(d-4052))=uint8(x)
goto h
}
func Fn8246(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,c,r,h,s,t,u,i,v,w,d,x,e int32
var y,z,A,B,j,C,f,k,l,D,E,F,n,G,H,I int32
var J,g int64
_=D
o=m.G0
b=o-32
m.G0=b
p= *_i32(a,uint32(l0)+28)
if p!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(c-24))
h= *_i32(a,uint32(r))
s= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(s){goto d
}
i= *_i32(a,uint32(c)+24)
if i!=0{d=i
goto b
}
v=Fn13538(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=v
b:x= *_i32(a,uint32(d)+24)
e=Fn13257(m,x+2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn13322(m,e,d,1836)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
J=int64(*_i32(a,uint32(c-12)))
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=J
A= *(*int32)(unsafe.Add(a,_consts[85]))
Fn8291(m,A,8577833,5,e,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=j
if h!=0{goto e
}
f:H= *(*int32)(unsafe.Add(a,_consts[85]))
Fn8291(m,H,8458132,6,e,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=e
g:m.G0=b+32
return
c:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{goto g
}
a:return
d:t=Fn13497(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=t
goto b
e:f=h
g=0
h:k= *_i32(a,uint32(f)+4)
l=f+8
D=Fn13303(m,j,g,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=int32(*_u8(a,uint32(f)+17))
if F!=0{goto i
}
j:if k!=0{f=k
g=g+1
goto h
}
goto f
i:n= *_i32(a,uint32(l))
G= *_i32(a,uint32(n))
*_i32(a,uint32(n))=G+1
goto j
}
func Fn8264(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,w,h,f,x,g,y,b,z,A,d,B,C,c,i,j int32
var k,l,n,D,o,p,E,q,F,r,G,e,s,H int32
var I,t,J,u,K int64
v= *_i32(a,uint32(l0)+28)
if v!=0{goto c
}
h= *_i32(a,uint32(l0)+16)
f=h-24
x= *_i32(a,uint32(f))
if x!=0{goto d
}
*_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
return
c:Fn11501(m)
a=m.M
w=m.ExcPending
if w==0{return
}
a:return
b: *_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(e)
H= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=H+(e-s)
return
e:G= *_i32(a,uint32(b)+20)
e=r
s=G
goto b
d:g=h-32
y= *_i32(a,uint32(g))
b=Fn13257(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=b
Fn13263(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d= *_i32(a,uint32(b)+20)
I= *_i64(a,uint32(g))
if I<=0{e=d
s=d
goto b
}
B= *_i32(a,uint32(b)+16)
C= *_i32(a,uint32(f))
c=0
i=d
j=C
t=0
f:k=c+j
J= *_i64(a,uint32(k))
l=c+(B+d<<4)
n=8
D= *_i32(a,uint32(k+n))
*_i32(a,uint32(l+n))=D
*_i64(a,uint32(l))=J
o= *_i32(a,uint32(f))
p=o+c
E=int32(*_u8(a,uint32(p+9)))
if E!=0{goto g
}
h:r=i+1
u=t+1
K= *_i64(a,uint32(g))
if u<K{c=c+16
i=r
j=o
t=u
goto f
}
goto e
g:q= *_i32(a,uint32(p))
F= *_i32(a,uint32(q))
*_i32(a,uint32(q))=F+1
goto h
}
func Fn8417(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,b,E,F,G,f,H,r,I,J,K,L,N,O,P,g int32
var Q,s,R,t,d,j,h,S,k,l,e,u,n,v,w,x int32
var o,T,y,z,A,U,c,V,W,X,Y int32
var B,p,C,q,i,Z int64
_,_,_=O,V,X
D=m.G0
b=D-48
m.G0=b
E= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+32
*_i32(a,uint32(b)+16)=b+36
F=Fn11538(m,E,8391940,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F== -1{goto c
}
f= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(f-56))
if H== -1{goto e
}
J=int32(*_u8(a,uint32(f-47)))
if J&1==0{goto f
}
g= *_i32(a,uint32(b)+32)
Q=int32(*_u8(a,uint32(g)+9))
if Q!=0{goto g
}
h:t= *_i32(a,uint32(f-16))
d= *_i32(a,uint32(b)+36)
j=int32(*_i8(a,uint32(d)+20))
if 57<j{goto d
}
h= *_i32(a,uint32(d)+16)
if j<=47{goto i
}
j:k=d+20
l=b+40
e=0
u=int32(*_u8(a,uint32(k)))
n=base.B2i32(u==45)
v=k+n
B=int64(*_i8(a,uint32(v)))
if base.B2i32(1<uint32(h))&base.B2i32(B==48)!=0{c=e
goto b
}
if 19<h-n{c=e
goto b
}
p=B-48
*_i64(a,uint32(l))=p
if u==45{goto k
}
w=1
l:if h!=w{goto m
}
i=p
n:U=int32(*_u8(a,uint32(k)))
if U==45{goto o
}
if i<0{c=e
goto b
}
p:c=1
b:if c==0{goto d
}
Z= *_i64(a,uint32(b)+40)
V=Fn13303(m,t,Z,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c:m.G0=b+48
return
a:return
e:r=0
Fn13876(m,r,9057933,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
f:K= *_i32(a,uint32(f)+16)
L= *_i32(a,uint32(K)+4)
*_i32(a,uint32(b))=L
N= *(*int32)(unsafe.Add(a,_consts[86]))
O=Fn11991(m,N,0,9516328,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto c
g:s= *_i32(a,uint32(g))
R= *_i32(a,uint32(s))
*_i32(a,uint32(s))=R+1
goto h
d:X=Fn13286(m,t,d,g)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
i:if j!=45{goto d
}
S=int32(*_u8(a,uint32(d)+21))
if uint32((S-58)&255)<246{goto d
}
goto j
k:w=2
goto l
m:x=n^ -1+h
C=p
o=v+1
q:T=int32(*_u8(a,uint32(o)))
y=T-48
if 9<uint32(y&255){c=e
goto b
}
q=C*10+base.I64_extend_i32_u(y)&255
*_i64(a,uint32(l))=q
z=1
A=x-z
if A!=0{x=A
C=q
o=o+z
goto q
}
i=q
goto n
o:if i-1<0{c=e
goto b
}
*_i64(a,uint32(l))=0-i
goto p
}
func Fn8589(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,c,d,h,p,q,i,f,r,s,t,b,u,v,w,j int32
var x,k,y,l,z,A,B,C,D,n,E,F,e,g,G,H int32
o=m.G0
c=o-16
m.G0=c
d= *_i32(a,uint32(l0)+28)
if d==0{goto c
}
q=int32(*_u8(a,uint32(l0)+27))
if q&8==0{goto d
}
i=10
e:f=0
Fn11503(m,i,d,f,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=c+16
return
d:s= *(*int32)(unsafe.Add(a,_consts[19]))
t=int32(*_u8(a,uint32(s)+27))
if t&2!=0{goto f
}
l=l0+48
z=Fn12041(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=int32(*_u8(a,uint32(l0)+56))
if B==7{goto g
}
n=d
h:E=Fn13257(m,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=E
e=1
g=l
i:G=Fn8590(m,z,l1,g,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto b
}
if e!=d{e=e+1
g=g+16
goto i
}
goto b
c:h=1
Fn11502(m,h,-1)
a=m.M
p=m.ExcPending
if p==0{i=h
goto e
}
a:return
f:b=Fn12010(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+4)=b+20
*_i32(a,uint32(c))=v
Fn13876(m,0,8409371,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j= *_i32(a,uint32(b)+4)
if j&64!=0{goto b
}
x= *_i32(a,uint32(b))
k=x-1
*_i32(a,uint32(b))=k
if k!=0{goto b
}
if j&128!=0{goto j
}
Fn11415(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:Fn38023(m,b)
a=m.M
goto b
g:C= *_i32(a,uint32(l))
D= *_i32(a,uint32(C)+24)
n=D
goto h
}
func Fn8774(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,w,g,h,i,x,b,y,z,A,B,j,k,l,n int32
var o,p,q,r,C,s,t,D,u,E,F,c,G,H,d,I int32
var v,J int32
e= *_i32(a,uint32(l0)+28)
if 2<=uint32(e){goto f
}
if e==0{goto b
}
h=l0+48
i=int32(*_u8(a,uint32(l0)+56))
if i!=9{goto g
}
x= *(*int32)(unsafe.Add(a,_consts[87]))
b= *_i32(a,uint32(h))
y= *_i32(a,uint32(b)+16)
if x==y{goto c
}
z= *(*int32)(unsafe.Add(a,_consts[88]))
A= *_i32(a,uint32(b)+16)
if z==A{goto c
}
Fn11510(m,1,8987137,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h:j=1
k= *(*int32)(unsafe.Add(a,_consts[26]))
if k!=0{goto i
}
l=9
j:if k!=0{goto k
}
n=15
l:o=l
p=h
q=j
r=n
m:Fn11503(m,o,q,0,r,p)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return
d:G=int32(*_u8(a,uint32(c)+100))
if G&64==0{goto n
}
d= *_i32(a,uint32(c)+104)
Fn13501(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[89]))
if v==d{goto o
}
p:return
b:t=0
Fn10898(m,t,8192,9074106,t)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[89]))
if u==0{goto q
}
F= *_i32(a,uint32(u)+20)
c=F
goto d
c:s= *_i32(a,uint32(b)+20)
if s!=0{c=s
goto d
}
goto b
f:f=1
Fn11502(m,0,f)
a=m.M
w=m.ExcPending
if w==0{g=0
o=f
p=g
q=0
r=g
goto m
}
a:return
g:if i!=1{goto h
}
goto b
i:l=j
goto j
k:n=0
goto l
q:Fn13878(m,9068199,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
n:Fn11510(m,1,8986953,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
o:if d!=0{goto r
}
e: *(*int32)(unsafe.Add(a,_consts[89]))=0
goto p
r:Fn13499(m,v)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto e
goto e
}
func Fn8803(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,y,b,g,z,h,A,e,B,i,j,C,k,D,c,l int32
var E,n,o,p,F,q,r,G,H,s,I,d,J,K,L,N int32
var O,t,u,v,w,x,P int32
_=K
f=0
y=m.G0
b=y-16
m.G0=b
g=1
z= *_i32(a,uint32(l0)+28)
if z!=g{goto f
}
e=l0+48
B=int32(*_u8(a,uint32(l0)+56))
if B!=6{goto g
}
k= *_i32(a,uint32(e))
if k!=0{c=k
goto c
}
D= *_i32(a,16)
o=0
p=D
h:if p==0{goto i
}
q=o+20
r=Fn14082(m,q,8685424)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if r==0{goto j
}
s=Fn11162(m,r,9137603)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=Fn11229(m,s,-1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn11207(m,s,3)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if d==0{goto b
}
N= *_i32(a,uint32(d)+16)
if N==0{goto b
}
*_i32(a,uint32(l1))=d
O= *_i32(a,uint32(d)+4)
if O&64!=0{goto k
}
t=262
l: *_i32(a,uint32(l1)+8)=t
b:m.G0=b+16
return
d:Fn11503(m,w,x,0,u,v)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
f:h=1
Fn11502(m,h,h)
a=m.M
A=m.ExcPending
if A==0{u=0
v=f
w=g
x=f
goto d
}
a:return
e:u=16
v=e
w=9
x=n
goto d
c:l= *_i32(a,uint32(c)+16)
E=Fn37997(m,c+20)
a=m.M
if l==E{o=c
p=l
goto h
}
n=1
goto e
g:i=1
j=Fn11520(m,e,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if j==0{n=i
goto e
}
c=j
goto c
i:Fn11516(m,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
j: *_i32(a,uint32(b))=q
Fn10898(m,0,2,9567955,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
k:t=6
goto l
}
func Fn8815(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,y,i,z,j,k,A,B,d,C,D,E,F,l,n,o int32
var p,q,r,s,G,b,H,t,I,e,u,f,v,J,c,g int32
var K,L,w,N,O,P,Q,R,x int32
h=1
y= *_i32(a,uint32(l0)+28)
if y!=h{goto d
}
k=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==9{goto e
}
f:l= *(*int32)(unsafe.Add(a,_consts[26]))
if l!=0{goto g
}
n=9
h:if l!=0{goto i
}
o=14
j:p=o
q=n
r=k
s=1
k:Fn11503(m,q,s,0,p,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
b:b= *_i32(a,uint32(d)+20)
H=int32(*_u8(a,uint32(b)+100))
if H&128!=0{goto l
}
e=0
u= *_i32(a,uint32(b)+116)
if u==e{c=e
g=1
goto c
}
f= *_i32(a,uint32(u)+20)
if f==0{c=e
g=1
goto c
}
v= *_i32(a,uint32(f)+24)
J= *_i32(a,uint32(v))
*_i32(a,uint32(v))=J+1
c=f
g=0
c:Fn11185(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u16(a,uint32(b)+80))
if L&1!=0{goto m
}
w=67
n:N=Fn11207(m,b,w)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn11186(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if g==0{goto o
}
p:if N!=0{goto q
}
x=3
r: *_i32(a,uint32(l1)+8)=x
return
d:i=1
Fn11502(m,i,i)
a=m.M
z=m.ExcPending
if z==0{j=0
p=j
q=h
r=0
s=j
goto k
}
a:return
e:B= *(*int32)(unsafe.Add(a,_consts[87]))
d= *_i32(a,uint32(k))
C= *_i32(a,uint32(d)+16)
if B==C{goto b
}
D= *(*int32)(unsafe.Add(a,_consts[88]))
E= *_i32(a,uint32(d)+16)
if D==E{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto f
g:n=1
goto h
i:o=0
goto j
l:t=0
Fn10898(m,t,2,9048135,t)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
m:w=83
goto n
o:Q= *_i32(a,uint32(c)+24)
Fn13499(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto p
q:x=2
goto r
}
func Fn8817(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,t,f,u,g,h,v,w,c,x,y,z,A,i,j,k int32
var l,n,o,p,B,d,q,b,r,C,D,E,F,G,H,I int32
var J,K,L,s,N int32
var O int64
e=1
t= *_i32(a,uint32(l0)+28)
if t!=e{goto e
}
h=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==9{goto f
}
g:i= *(*int32)(unsafe.Add(a,_consts[26]))
if i!=0{goto h
}
j=9
i:if i!=0{goto j
}
k=14
k:l=k
n=h
o=j
p=1
l:Fn11503(m,o,p,0,l,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
b:d= *_i32(a,uint32(c)+20)
q= *_i32(a,uint32(d)+116)
if q==0{goto c
}
b= *_i32(a,uint32(q)+20)
if b==0{goto c
}
r= *_i32(a,uint32(b)+24)
C= *_i32(a,uint32(r))
*_i32(a,uint32(r))=C+1
Fn11185(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[90]))=1
E= *_i32(a,uint32(d)+104)
Fn13501(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[90]))=0
Fn11186(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+24)
Fn13499(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=4
O=int64(*(*int32)(unsafe.Add(a,_consts[91])))
*_i64(a,uint32(l1))=O
return
e:f=1
Fn11502(m,f,f)
a=m.M
u=m.ExcPending
if u==0{g=0
l=g
n=0
o=e
p=g
goto l
}
a:return
f:w= *(*int32)(unsafe.Add(a,_consts[87]))
c= *_i32(a,uint32(h))
x= *_i32(a,uint32(c)+16)
if w==x{goto b
}
y= *(*int32)(unsafe.Add(a,_consts[88]))
z= *_i32(a,uint32(c)+16)
if y==z{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto g
h:j=1
goto i
j:k=0
goto k
c:Fn11185(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[90]))=1
K= *_i32(a,uint32(d)+104)
Fn13501(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
s=0
*(*int32)(unsafe.Add(a,_consts[90]))=s
Fn11186(m,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto d
goto d
}
func Fn8981(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,b,n,D,o,E,i,F,p,G,H,q,r,s,t,I int32
var j,J,u,K,L,v,N,w,O,x,y,e,P,z,k,f int32
var Q,R,S,g,c,d,T,A,U int32
var B,V,l,h,W,X int64
_=J
C=m.G0
b=C-16
m.G0=b
n=1
D= *_i32(a,uint32(l0)+28)
if D!=n{goto g
}
i=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==4{goto h
}
p=1
G=Fn11526(m,i,b+8,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto i
}
q=p
r=i
s=9
j:t=0
Fn11503(m,s,q,t,t,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k:m.G0=b+16
return
c:j=base.I32_wrap_i64(l)
if base.B2i32(uint32(j)<=20)&(int32(base.Ui32(int32(2091007))>>(uint(j)%32))&1)==0{goto l
}
S= *_i32(a,uint32(j<<2)+uint32(_consts[92]))
g=S
d:c=Fn37997(m,g)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
A=d+20
if c!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
U=0
*_u8(a,uint32(c+A))=uint8(U)
goto k
i:V= *_i64(a,uint32(b)+8)
l=V
goto c
g:o=1
Fn11502(m,o,o)
a=m.M
E=m.ExcPending
if E==0{q=0
r=0
s=n
goto j
}
a:return
h:B= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=B
l=B
goto c
l:J=28010096
h=base.I64_extend32_s(l)
u=0
K=int32(*(*uint8)(unsafe.Add(a,_consts[93])))
if K&4!=0{goto o
}
w= *(*int32)(unsafe.Add(a,_consts[94]))
O= *(*int32)(unsafe.Add(a,_consts[95]))
x= *_i32(a,uint32(w+(O|base.I32_wrap_i64(h))<<2))
if x== -1{k=u
goto b
}
y=x
p:e=y+w
X= *_i64(a,uint32(e)+16)
if X!=h{goto e
}
P= *_i32(a,uint32(e)+24)
if P!=0{goto e
}
f=e
f:if f==0{g=8781707
goto d
}
Q= *_i32(a,uint32(f))
R= *_i32(a,uint32(Q))
g=R
goto d
b:f=k
goto f
o:W=int64(*(*uint32)(unsafe.Add(a,_consts[96])))
if uint64(h)<uint64(W){goto q
}
r:f=0
goto f
q:L= *(*int32)(unsafe.Add(a,_consts[94]))
v=L+base.I32_wrap_i64(h)<<4
N=int32(*_u8(a,uint32(v)+8))
if N!=0{k=v
goto b
}
goto r
s:k=u
goto b
e:z= *_i32(a,uint32(e)+12)
if z!= -1{y=z
goto p
}
goto s
m:base.MemoryCopy(m,A,g,c)
goto n
}
func Fn9211(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,f,i,u,j,v,e,k,b,l,w,n,x,y,o,z int32
var A,B,c,g,p,h,C,q,D,d,r,s int32
t=m.G0
f=t-16
m.G0=f
i= *_i32(a,uint32(l0)+20)
if i!=0{goto d
}
s=0
e:m.G0=f+16
return s
d:u= *_i32(a,uint32(l0)+8)
j=l1+4
v= *_i32(a,uint32(l0)+16)
e=v
k=i
b=0
f:l=int32(*_u8(a,uint32(e)+8))
if l==0{d=b
goto a
}
if l==10{goto g
}
n=e
h:x= *(*int32)(unsafe.Add(a,_consts[87]))
y= *(*int32)(unsafe.Add(a,_consts[88]))
o=Fn13506(m,n,8783558,x,y)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if o==0{d=b
goto a
}
A=Fn11115(m,o,536870915,f+12,1)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A!=0{d=b
goto a
}
c= *_i32(a,uint32(f)+12)
if c== -1{d=b
goto a
}
if 1023<c{goto c
}
g= *_i32(a,uint32(l1))
p=j+g<<2
if g!=0{goto i
}
j: *_i32(a,uint32(p))=c
*_i32(a,uint32(l1))=g+1
c:D= *_i32(a,uint32(l2))
if D<c{goto k
}
l:d=b+1
a:r=k-1
if r!=0{e=e+(32-u<<2&16)
k=r
b=d
goto f
}
s=base.B2i32(d!=0)
goto e
g:w= *_i32(a,uint32(e))
n=w+8
goto h
b:return 0
i:h=j
m:C= *_i32(a,uint32(h))
if C==c{goto c
}
q=h+4
if uint32(q)<uint32(p){h=q
goto m
}
goto j
k: *_i32(a,uint32(l2))=c
goto l
}
func Fn9239(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,h,x,i,j,k,l,n,o,p,q,y,b,d,z int32
var A,B,r,C,D,E,F,G,H,I,J,s,t,K,e,L int32
var u,N,O,P,f,Q,v,w int32
c=0
g= *_i32(a,uint32(l0)+28)
if uint32(g-3)<=4294967293{goto e
}
if g==1{b=c
goto b
}
j=l0- -64
k=9
l=int32(*_u8(a,uint32(l0)+72))
if l==k{goto f
}
if l==1{b=c
goto b
}
n=j
o=15
p=k
q=2
g:Fn11503(m,p,q,0,o,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
b:d=l0+48
z=int32(*_u8(a,uint32(l0)+56))
switch z-6{case 0:goto h
default:case 3:goto i
}
E=Fn13648(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto c
}
h:Fn11185(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if b!=0{goto j
}
s= *(*int32)(unsafe.Add(a,_consts[97]))
if s!=0{e=s
goto d
}
t=Fn11243(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[97]))=t
e=t
d:L= *_i32(a,uint32(d))
u=0
N=Fn11236(m,L+20,u,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn11186(m,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f=N
k:if f!=0{goto l
}
w=2
m: *_i32(a,uint32(l1)+8)=w
c:return
e:h=1
Fn11502(m,h,2)
a=m.M
x=m.ExcPending
if x==0{i=0
n=i
o=c
p=h
q=i
goto g
}
a:return
f:b=j
goto b
i:A= *(*int32)(unsafe.Add(a,_consts[87]))
B= *(*int32)(unsafe.Add(a,_consts[88]))
r=Fn13506(m,d,8783558,A,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if r==0{goto c
}
D= *_i32(a,uint32(r)+56)
f=D
goto k
j:H= *(*int32)(unsafe.Add(a,_consts[98]))
I=Fn13505(m,b,8450230,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=I
goto d
l:Q= *_i32(a,uint32(f)+8)
if Q!=0{goto n
}
v=3
o:w=v
goto m
n:v=2
goto o
}
func Fn9242(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,i,x,j,k,y,z,c,A,B,C,D,l,n int32
var o,p,d,q,E,r,F,G,e,f,g,h,H,I,J,K int32
var L,N,s,O int32
var t,P,u int64
v=m.G0
b=v-16
m.G0=b
w= *_i32(a,uint32(l0)+28)
if w!=2{goto f
}
k=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==9{goto g
}
h:l=1
n= *(*int32)(unsafe.Add(a,_consts[26]))
if n!=0{goto i
}
o=9
j:if n!=0{goto k
}
p=14
l:e=l
f=o
g=k
h=p
b:Fn11503(m,f,e,0,h,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c:m.G0=b+16
return
d:if 3<=uint64(u){goto m
}
Fn11185(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+8)
L=Fn11256(m,q,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto n
}
s=3
o: *_i32(a,uint32(l1)+8)=s
Fn11188(m,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
p:P= *_i64(a,uint32(b)+8)
u=P
goto d
f:i=2
Fn11502(m,i,i)
a=m.M
x=m.ExcPending
if x==0{j=0
e=j
f=1
g=0
h=j
goto b
}
a:return
e:d=l0- -64
q= *_i32(a,uint32(c)+20)
E=int32(*_u8(a,uint32(l0)+72))
if E==4{goto q
}
r=2
F=Fn11526(m,d,b+8,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto p
}
e=r
f=9
g=d
h=0
goto b
g:z= *(*int32)(unsafe.Add(a,_consts[87]))
c= *_i32(a,uint32(k))
A= *_i32(a,uint32(c)+16)
if z==A{goto e
}
B= *(*int32)(unsafe.Add(a,_consts[88]))
C= *_i32(a,uint32(c)+16)
if B==C{goto e
}
Fn11510(m,1,8987137,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto h
i:o=l
goto j
k:p=0
goto l
q:t= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=t
u=t
goto d
m:Fn11511(m,2,9223303,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
n:s=2
goto o
}
func Fn9306(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,u,i,v,f,w,x,j,k,y,l,n,o,p,z int32
var b,c,A,q,r,B,C,d,D,s,E,e,F,t int32
g=0
h=1
u= *_i32(a,uint32(l0)+28)
if u!=h{goto d
}
f=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==6{goto e
}
j=1
k=Fn11520(m,f,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if k!=0{b=k
goto b
}
l=f
n=9
o=j
p=4
f:Fn11503(m,n,o,0,p,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
b:c= *_i32(a,uint32(b)+16)
if c==0{goto g
}
q=int32(*_u8(a,uint32(b)+20))
r=int32(*_u8(a,uint32(q)+uint32(_consts[99])))
if r==q{goto h
}
d=Fn11462(m,(c+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
s=d+20
if c!=0{goto i
}
j: *_u8(a,uint32(d)+20)=uint8(r)
E=0
*_u8(a,uint32(c+s))=uint8(E)
e=d
c: *_i32(a,uint32(l1))=e
F= *_i32(a,uint32(e)+4)
if F&64!=0{goto k
}
t=262
l: *_i32(a,uint32(l1)+8)=t
return
d:i=1
Fn11502(m,i,i)
a=m.M
v=m.ExcPending
if v==0{l=g
n=h
o=g
p=0
goto f
}
a:return
e:x= *_i32(a,uint32(f))
b=x
goto b
g: *_i32(a,uint32(l1)+8)=6
A= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(l1))=A
return
h:B=int32(*_u8(a,uint32(b)+4))
if B&64==0{C= *_i32(a,uint32(b))
*_i32(a,uint32(b))=C+1
e=b
goto c
}
e=b
goto c
i:base.MemoryCopy(m,s,b+20,c)
goto j
k:t=6
goto l
}
func Fn9307(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,u,i,v,f,w,x,j,k,y,l,n,o,p,z int32
var b,c,A,q,r,B,C,d,D,s,E,e,F,t int32
g=0
h=1
u= *_i32(a,uint32(l0)+28)
if u!=h{goto d
}
f=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==6{goto e
}
j=1
k=Fn11520(m,f,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if k!=0{b=k
goto b
}
l=f
n=9
o=j
p=4
f:Fn11503(m,n,o,0,p,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
b:c= *_i32(a,uint32(b)+16)
if c==0{goto g
}
q=int32(*_i8(a,uint32(b)+20))
r=int32(*_u8(a,uint32(q&255)+uint32(_consts[70])))
if r==q{goto h
}
d=Fn11462(m,(c+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
s=d+20
if c!=0{goto i
}
j: *_u8(a,uint32(d)+20)=uint8(r)
E=0
*_u8(a,uint32(c+s))=uint8(E)
e=d
c: *_i32(a,uint32(l1))=e
F= *_i32(a,uint32(e)+4)
if F&64!=0{goto k
}
t=262
l: *_i32(a,uint32(l1)+8)=t
return
d:i=1
Fn11502(m,i,i)
a=m.M
v=m.ExcPending
if v==0{l=g
n=h
o=g
p=0
goto f
}
a:return
e:x= *_i32(a,uint32(f))
b=x
goto b
g: *_i32(a,uint32(l1)+8)=6
A= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(l1))=A
return
h:B=int32(*_u8(a,uint32(b)+4))
if B&64==0{C= *_i32(a,uint32(b))
*_i32(a,uint32(b))=C+1
e=b
goto c
}
e=b
goto c
i:base.MemoryCopy(m,s,b+20,c)
goto j
k:t=6
goto l
}
func Fn9340(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,v,w,x,y,k,z,c,A,l,n,B,o,C,d,p int32
var D,q,r,s,t,E,F,e,G,b,H,I,J,u,K,L int32
var N,O,f,g,h,i,P,Q int32
j=0
v=m.G0
w=m.G4
if v-w<65536{goto e
}
x=m.G0
m.G0=x-32
y= *_i32(a,uint32(l0)+28)
if y!=2{goto f
}
c=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A!=6{goto g
}
o= *_i32(a,uint32(c))
if o!=0{d=o
goto c
}
C= *_i32(a,16)
q=0
r=C
h:s=l0- -64
t=Fn13254(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=int32(*_u8(a,uint32(l0)+72))
if F==10{goto i
}
b=s
j:Fn13804(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=t
u=b
k:K=Fn11472(m,q+20,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[N].(func(*base.Module,int32,int32,int32))(m,3,K,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d:Q=m.G0
m.G0=Q+32
return
e:base.Wasm_trap_unreachable()
for{}
b:Fn11503(m,f,i,0,h,g)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto d
f:k=2
Fn11502(m,k,k)
a=m.M
z=m.ExcPending
if z==0{f=1
g=0
h=j
i=j
goto b
}
a:return
c:p= *_i32(a,uint32(d)+16)
D=Fn37997(m,d+20)
a=m.M
if p==D{q=d
r=p
goto h
}
f=9
g=c
h=16
i=1
goto b
g:l=1
n=Fn11520(m,c,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if n!=0{d=n
goto c
}
f=9
g=c
h=16
i=l
goto b
l:I=Fn11622(m,e,t)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I== -1{goto d
}
u=e+8
goto k
i:e= *_i32(a,uint32(s))
G= *_i32(a,uint32(e)+24)
if G!=0{goto l
}
b=e+8
goto j
}
func Fn9454(m*base.Module,l0 int32,l1 int32,l2 int32)int64{a:=m.M
var s,t,Q,c,R,S,u,v,T,U,d int64
var V,e,w,W,X,k,Y,x,Z,y,aa,z,ab,f,l,ac int32
var A,n,B,h,i,C,ad,ae,D,o,E,p,q,F,G,af int32
var H,b,I,ag,ah,J,ai,K,aj,L,N,j,ak,O,r,g int32
var al,am,an,ao,ap,P,aq int32
_,_=am,ao
s=0
V=m.G0
e=V-16
m.G0=e
w=int32(*_u8(a,uint32(l1)+8))
W= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=W+1
if w!=10{goto j
}
F= *_i32(a,uint32(l1))
G=8
af=int32(*_u8(a,uint32(F)+16))
if af==G{goto k
}
H=l1
l:b=H
a:c=int64(*_u32(a,uint32(b)))
I=0
ag=int32(*_u8(a,uint32(l0)+8))
if ag&4!=0{goto m
}
K= *_i32(a,uint32(l0)+16)
aj= *_i32(a,uint32(l0)+12)
L= *_i32(a,uint32(K+(aj|base.I32_wrap_i64(c))<<2))
if L== -1{r=I
goto c
}
N=L
n:j=N+K
S= *_i64(a,uint32(j)+16)
if S!=c{goto e
}
ak= *_i32(a,uint32(j)+24)
if ak!=0{goto e
}
g=j
f:if g!=0{goto o
}
*_i32(a,uint32(e)+8)=4
U=int64(*_u32(a,uint32(l0)+56))
*_i64(a,uint32(e))=U
am=Fn13300(m,l0,c,e)
a=m.M
an=m.ExcPending
if an!=0{goto g
}
ao=Fn13300(m,l0,c+1,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto g
}
P= *_i32(a,uint32(b))
aq= *_i32(a,uint32(P))
*_i32(a,uint32(P))=aq+1
d=0
b:m.G0=e+16
return d
j:X=int32(*_u8(a,uint32(l1)+8))
if X!=8{d=s
goto b
}
if l2!=0{b=l1
goto a
}
k= *_i32(a,uint32(l1))
Y= *_i32(a,uint32(k))
if Y!=1{b=l1
goto a
}
x= *_i32(a,uint32(k)+24)
if x!=0{goto p
}
q:y= *_i32(a,uint32(k)+16)
aa= *_i32(a,uint32(y)+272)
if aa!=0{b=l1
goto a
}
z=y+48
ab= *(*int32)(unsafe.Add(a,_consts[29]))
f= *_i32(a,uint32(ab)+268)
l= *_i32(a,uint32(z)+16)
ac= *_i32(a,uint32(z)+12)
t= *_i64(a,uint32(f)+8)
A= *_i32(a,uint32(l+(ac|base.I32_wrap_i64(t))<<2))
if A== -1{goto r
}
n=A+l
B= *_i32(a,uint32(n)+24)
if B==f{p=n
goto h
}
h=n
i=B
s:Q= *_i64(a,uint32(h)+16)
if Q!=t{goto d
}
if i==0{goto d
}
C= *_i32(a,uint32(i)+16)
ad= *_i32(a,uint32(f)+16)
if C!=ad{goto d
}
ae=Fn37983(m,i+20,f+20,C)
a=m.M
if ae==0{p=h
goto h
}
d:D= *_i32(a,uint32(h)+12)
if D== -1{goto t
}
o=D+l
E= *_i32(a,uint32(o)+24)
if E!=f{h=o
i=E
goto s
}
p=o
h:q=p
i:if q!=0{b=l1
goto a
}
d=s
goto b
p:Z= *_i32(a,uint32(x))
if Z!=1{b=l1
goto a
}
goto q
r:q=0
goto i
t:q=0
goto i
k:H=F+G
goto l
c:g=r
goto f
m:R=int64(*_u32(a,uint32(l0)+20))
if uint64(c)<uint64(R){goto u
}
v:g=0
goto f
u:ah= *_i32(a,uint32(l0)+16)
J=ah+base.I32_wrap_i64(c)<<4
ai=int32(*_u8(a,uint32(J)+8))
if ai!=0{r=J
goto c
}
goto v
w:r=I
goto c
e:O= *_i32(a,uint32(j)+12)
if O!= -1{N=O
goto n
}
goto w
o:u= *_i64(a,uint32(g))
if w!=10{goto x
}
v= -1
if u==v{d=v
goto b
}
al= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=al-1
T= *_i64(a,uint32(g))
d=T
goto b
x:d=u
goto b
g:return 0
}
func Fn9983(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var u,aT,d,g,R,S,aU,aV,T,aW,v,h,aX,aY,U,aZ int32
var a0,a1,a2,e,p,w,x,a3,a4,V,q,a5,W,X,y,z int32
var a6,a7,a8,a9,f,j,ba,A,B,bb,bc,Y,r,bd,Z,aa int32
var C,D,be,bf,bg,bh,ab,bi,k,ac,n,ad,E,bj,bk,ae int32
var bl,l,af,o,ag,F,bm,bn,ah,bo,bp,bq,i,b,c,br int32
var bs,ai,bt,G,aj,bu,ak,al,am,bv,H,an,bw,ao,ap,bx int32
var aq,ar,I,as,by,at,au,bz,bA,av,aw,J,ax,bB,ay,az int32
var aA,bC,s,bD,aB,K,L,aC,bE,aD,aE,bF,aF,N,aG,bG int32
var bH,bI,bJ,bK,bL,aH,bM,t,bN,aI,O,P,aJ,bO,aK,aL int32
var bP,aM,Q,aN,bQ,bR,bS,bT,bU,bV,bW,bX,aO,aP,bY,aQ int32
var aR int32
var aS,bZ,b0 int64
u=0
aT=m.G0
d=aT-32
m.G0=d
*_i32(a,uint32(d)+28)=l1
g=Fn38022(m,24)
a=m.M
aS=0
*_i64(a,uint32(g)+4)=aS
*_i32(a,uint32(g))=8394058
*_i64(a,uint32(g)+12)=aS
*_i32(a,uint32(g)+20)=u
R=0
*_i32(a,uint32(l3)+20)=R
if l0==R{goto n
}
switch l2{case 0:goto o
case 1:goto p
case 2:goto q
default:i=l1
b=u
c=u
}
c:br= *_i32(a,uint32(l3)+16)
if br==0{goto a
}
bs= *_i32(a,uint32(l3)+20)
if bs!=0{goto a
}
if c==0{goto i
}
ai= *_i32(a,uint32(c))
if ai==0{goto i
}
bt= *_i32(a,uint32(c)+8)
G=bt
aj=ai
r:bu=int32(*_i8(a,uint32(G)))
if bu<32{goto b
}
ak=1
al=aj-ak
if al!=0{G=G+ak
aj=al
goto r
}
i:if b==0{goto j
}
am= *_i32(a,uint32(b))
if am==0{goto j
}
bv= *_i32(a,uint32(b)+8)
H=bv
an=am
s:bw=int32(*_i8(a,uint32(H)))
if bw<32{goto b
}
ao=1
ap=an-ao
if ap!=0{H=H+ao
an=ap
goto s
}
j:if i==0{goto a
}
bx=int32(*_u8(a,uint32(i)+8))
switch bx-6{case 0:goto t
default:case 2:goto u
}
a:aA=8939413
bC=m.G0
s=bC-16
m.G0=s
bD= *_i32(a,uint32(l3)+20)
if bD==0{goto v
}
w:aF=1
*_i32(a,uint32(l3)+20)=aF
N=Fn9992(m,aA)
a=m.M
aG=0
Fn9991(m,N,8857443,8,9393127,6,aG)
a=m.M
bG= *_i32(a,uint32(c)+8)
bH= *_i32(a,uint32(c))
bI=Fn9871(m,bG,bH,s+12)
a=m.M
bJ= *_i32(a,uint32(s)+12)
Fn9996(m,N,bI,bJ,aF,aG)
a=m.M
Fn9994(m,g,N)
a=m.M
x:m.G0=s+16
aH=8934155
bM=m.G0
t=bM-16
m.G0=t
bN= *_i32(a,uint32(l3)+20)
if bN==0{goto y
}
z:aM=1
*_i32(a,uint32(l3)+20)=aM
Q=Fn9992(m,aH)
a=m.M
aN=0
Fn9991(m,Q,8857443,8,9393127,6,aN)
a=m.M
bQ= *_i32(a,uint32(b)+8)
bR= *_i32(a,uint32(b))
bS=Fn9871(m,bQ,bR,t+12)
a=m.M
bT= *_i32(a,uint32(t)+12)
Fn9996(m,Q,bS,bT,aM,aN)
a=m.M
Fn9994(m,g,Q)
a=m.M
A:m.G0=t+16
Fn9984(m,d+28,b,g,l3,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto B
}
if c!=0{goto C
}
D:if b==0{goto d
}
bY= *_i32(a,uint32(b)+12)
aQ=bY-1
*_i32(a,uint32(b)+12)=aQ
if aQ==0{goto E
}
d:m.G0=d+32
return g
n:S=0
Fn9984(m,d+28,S,g,l3,S)
a=m.M
aU=m.ExcPending
if aU==0{goto d
}
B:return 0
q:bp= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bp+1
bq= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bq+1
i=l1
b=l0
c=l0
goto c
p:a2= *(*int32)(unsafe.Add(a,_consts[101]))
*_i32(a,uint32(d)+24)=a2
bZ= *(*int64)(unsafe.Add(a,_consts[102]))
*_i64(a,uint32(d)+16)=bZ
b0= *(*int64)(unsafe.Add(a,_consts[103]))
*_i64(a,uint32(d)+8)=b0
e=d+8
p=2
w= *_i32(a,uint32(e)+4)
if w==0{goto e
}
x= *_i32(a,uint32(e))
if x==0{goto e
}
if uint32(w-1)<uint32(p+x){goto e
}
a3= *_i32(a,uint32(e)+8)
y=a3
z=x
k:base.MemoryCopy(m,y+z,int32(9362338),p)
a6= *_i32(a,uint32(e)+8)
a7= *_i32(a,uint32(e))
a8=0
*_u8(a,uint32(a6+a7+p))=uint8(a8)
a9= *_i32(a,uint32(e))
*_i32(a,uint32(e))=a9+p
f=d+8
j= *_i32(a,uint32(l0))
ba= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(f)+4)
if A==0{goto f
}
B= *_i32(a,uint32(f))
if B==0{goto f
}
if uint32(A-1)<uint32(B+j){goto f
}
bb= *_i32(a,uint32(f)+8)
C=B
D=bb
l:if j!=0{goto F
}
G:be= *_i32(a,uint32(f)+8)
bf= *_i32(a,uint32(f))
bg=0
*_u8(a,uint32(be+bf+j))=uint8(bg)
bh= *_i32(a,uint32(f))
*_i32(a,uint32(f))=bh+j
ab=d+8
bi=0
k=Fn38022(m,20)
a=m.M
*_u8(a,uint32(k)+16)=uint8(bi)
ac=1
*_i32(a,uint32(k)+12)=ac
n= *_i32(a,uint32(ab))
*_i32(a,uint32(k))=n
ad=n+ac
*_i32(a,uint32(k)+4)=ad
E=Fn38022(m,ad)
a=m.M
*_i32(a,uint32(k)+8)=E
if n!=0{goto H
}
I:bk=0
*_u8(a,uint32(n+E))=uint8(bk)
ae=d+8
bl=0
l=Fn38022(m,20)
a=m.M
*_u8(a,uint32(l)+16)=uint8(bl)
af=1
*_i32(a,uint32(l)+12)=af
o= *_i32(a,uint32(ae))
*_i32(a,uint32(l))=o
ag=o+af
*_i32(a,uint32(l)+4)=ag
F=Fn38022(m,ag)
a=m.M
*_i32(a,uint32(l)+8)=F
if o!=0{goto J
}
K:bn=0
*_u8(a,uint32(o+F))=uint8(bn)
ah= *_i32(a,uint32(d+8)+8)
if ah!=0{goto L
}
M:bo= *_i32(a,uint32(d)+28)
i=bo
b=l
c=k
goto c
o:aV= *_i32(a,uint32(l0)+8)
T=int32(*_u8(a,uint32(aV)))
if base.B2i32(T!=58)&base.B2i32(T!=36)==0{goto N
}
v=Fn9951(m)
a=m.M
Fn9945(m,v,36)
a=m.M
Fn9943(m,v,l0)
a=m.M
h=v
O:aX= *_i32(a,uint32(h)+8)
aY= *_i32(a,uint32(h))
U=aX+aY
aZ=int32(*_u8(a,uint32(U-2)))
if aZ!=58{goto m
}
a0=int32(*_u8(a,uint32(U-1)))
if a0!=58{goto m
}
Fn9950(m,h)
a=m.M
m:a1= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+12)=a1+1
i=l1
b=h
c=h
goto c
N:aW=Fn9955(m,l0)
a=m.M
h=aW
goto O
e:a4= *_i32(a,uint32(e)+8)
V=1026
q=Fn38025(m,a4,w+V)
a=m.M
*_i32(a,uint32(e)+8)=q
a5= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=a5+V
W= *_i32(a,uint32(e))
if W!=0{y=q
z=W
goto k
}
X=0
*_u8(a,uint32(q))=uint8(X)
y=q
z=X
goto k
f:bc= *_i32(a,uint32(f)+8)
Y=j+1024
r=Fn38025(m,bc,A+Y)
a=m.M
*_i32(a,uint32(f)+8)=r
bd= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=bd+Y
Z= *_i32(a,uint32(f))
if Z!=0{C=Z
D=r
goto l
}
aa=0
*_u8(a,uint32(r))=uint8(aa)
C=aa
D=r
goto l
F:base.MemoryCopy(m,C+D,ba,j)
goto G
H:bj= *_i32(a,uint32(ab)+8)
base.MemoryCopy(m,E,bj,n)
goto I
J:bm= *_i32(a,uint32(ae)+8)
base.MemoryCopy(m,F,bm,o)
goto K
L:Fn38023(m,ah)
a=m.M
goto M
b: *_i32(a,uint32(l3)+20)=1
goto a
u:bz= *_i32(a,uint32(i))
bA= *_i32(a,uint32(bz)+16)
av= *_i32(a,uint32(bA)+4)
aw= *_i32(a,uint32(av)+16)
if aw==0{goto a
}
J=av+20
ax=aw
P:bB=int32(*_i8(a,uint32(J)))
if bB<=31{goto b
}
ay=1
az=ax-ay
if az!=0{J=J+ay
ax=az
goto P
}
goto a
t:aq= *_i32(a,uint32(i))
ar= *_i32(a,uint32(aq)+16)
if ar==0{goto a
}
I=aq+20
as=ar
Q:by=int32(*_i8(a,uint32(I)))
if by<32{goto b
}
at=1
au=as-at
if au!=0{I=I+at
as=au
goto Q
}
goto a
g:bK=Fn9988(m,aB,K)
a=m.M
bL= *_i32(a,uint32(c))
Fn9991(m,g,aA,4,bK,bL,1)
a=m.M
goto x
v:aB= *_i32(a,uint32(c)+8)
K= *_i32(a,uint32(c))
if K==0{goto g
}
L=aB
aC=K
R:bE=int32(*_i8(a,uint32(L)))
if 31<bE{goto S
}
bF= *_i32(a,uint32(l3)+16)
if bF==0{goto g
}
goto w
S:aD=1
aE=aC-aD
if aE!=0{L=L+aD
aC=aE
goto R
}
goto g
h:bU=Fn9988(m,aI,O)
a=m.M
bV= *_i32(a,uint32(b))
Fn9991(m,g,aH,8,bU,bV,1)
a=m.M
goto A
y:aI= *_i32(a,uint32(b)+8)
O= *_i32(a,uint32(b))
if O==0{goto h
}
P=aI
aJ=O
T:bO=int32(*_i8(a,uint32(P)))
if 31<bO{goto U
}
bP= *_i32(a,uint32(l3)+16)
if bP==0{goto h
}
goto z
U:aK=1
aL=aJ-aK
if aL!=0{P=P+aK
aJ=aL
goto T
}
goto h
C:bX= *_i32(a,uint32(c)+12)
aO=bX-1
*_i32(a,uint32(c)+12)=aO
if aO==0{goto V
}
W:goto D
V:aP= *_i32(a,uint32(c)+8)
if aP!=0{goto X
}
Y:Fn38023(m,c)
a=m.M
goto W
X:Fn38023(m,aP)
a=m.M
goto Y
E:aR= *_i32(a,uint32(b)+8)
if aR!=0{goto Z
}
aa:Fn38023(m,b)
a=m.M
goto d
Z:Fn38023(m,aR)
a=m.M
goto aa
}
func Fn10137(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,j,b,k,l,n,o,p,q,r,s,t,u,h,e,f int32
var c,v,w,x,y,z,A,B,C,D,E,F,G,i,H,I int32
var J,d int32
var K int64
_=E
g=0
j=m.G0
b=j-16
m.G0=b
*_u8(a,uint32(b)+15)=uint8(g)
k=int32(*(*uint8)(unsafe.Add(a,_consts[104])))
if k&1==g{goto d
}
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
q=Fn11538(m,p,9136266,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s=Fn13254(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=s
u= *(*int32)(unsafe.Add(a,_consts[105]))
h= *_i32(a,uint32(u))
if h!=0{goto e
}
c:H=int32(*_u8(a,uint32(b)+15))
if H!=1{goto b
}
I= *(*int32)(unsafe.Add(a,_consts[105]))
Fn9926(m,I,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=Fn38022(m,16)
a=m.M
*_i32(a,uint32(d)+8)=7756
*_i32(a,uint32(d)+12)=0
*_i64(a,uint32(d))=0
*(*int32)(unsafe.Add(a,_consts[105]))=d
b:m.G0=b+16
return
d:Fn13870(m,2,9572076,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn13254(m)
a=m.M
o=m.ExcPending
if o==0{*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=n
goto b
}
a:return
e:e=h
f:f= *_i32(a,uint32(e))
c=Fn11470(m,1,16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn13254(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=w
y= *_i32(a,uint32(f))
Fn11555(m,c,8721985,8,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(f)+4)
Fn11555(m,c,8934998,8,A+20)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
K=int64(*_i32(a,uint32(f)+8))
Fn11550(m,c,8699416,6,K)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l1))
E=Fn13301(m,D,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn11415(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i= *_i32(a,uint32(e)+8)
if i!=0{e=i
goto f
}
goto c
goto c
}
func Fn10278(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,b,e,u,k,v,f,l,c,n,w,x,y,z,o,g int32
var h,d,p,A,B,C,D,q,i,r,s,E,F,G,H,j int32
t=m.G0
b=t-16
m.G0=b
if l2!=0{goto c
}
G=Fn11471(m,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j=G
b:m.G0=b+16
return j
c: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
e=Fn37997(m,l2)
a=m.M
Fn13748(m,b,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
k= *_i32(a,uint32(b)+4)
if e!=0{goto d
}
e:f=e+k
*_i32(a,uint32(b)+4)=f
l= *_i32(a,uint32(l0)+4)
c=Fn37997(m,l)
a=m.M
n= *_i32(a,uint32(b))
if n!=0{goto f
}
g:Fn13748(m,b,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b))
z= *_i32(a,uint32(b)+4)
o=y
g=z
h:if c!=0{goto i
}
j:h=c+g
*_i32(a,uint32(b)+4)=h
d=Fn37997(m,l1)
a=m.M
p= *_i32(a,uint32(b))
if p!=0{goto k
}
l:Fn13748(m,b,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b))
D= *_i32(a,uint32(b)+4)
q=C
i=D
m:if d!=0{goto n
}
o:r=0
s= *_i32(a,uint32(b))
if s==r{j=r
goto b
}
E=0
*_u8(a,uint32(s+i+d))=uint8(E)
F= *_i32(a,uint32(b))
j=F
goto b
a:return 0
d:v= *_i32(a,uint32(b))
base.MemoryCopy(m,v+k,l2,e)
goto e
f:w= *_i32(a,uint32(b)+8)
if uint32(c)<uint32(w-f){o=n
g=f
goto h
}
goto g
i:base.MemoryCopy(m,o+g,l,c)
goto j
k:A= *_i32(a,uint32(b)+8)
if uint32(d)<uint32(A-h){q=p
i=h
goto m
}
goto l
n:base.MemoryCopy(m,q+i,l1,d)
goto o
}
func Fn10347(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,i,v,w,x,y,c,j,z,k,f,A int32
var l,B,n,o,C,D,e,E,g,F,G,p,H,I,J,h int32
var d,q int32
r=m.G0
b=r-32
m.G0=b
s= *_i32(a,uint32(l0)+28)
t=int32(*_u8(a,uint32(l0)+24))
u= *(*int32)(unsafe.Add(a,_consts[106]))
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+12)=b+24
if t==8{goto e
}
i=0
f:v=Fn11539(m,s,i,8603560,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto c
}
x= *_i32(a,uint32(b)+20)
y= *_i32(a,uint32(x))
c= *_i32(a,uint32(y-8))
if c==0{goto g
}
k= *_i32(a,uint32(b)+28)
f=Fn16106(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if f== -1{d= -1
goto b
}
if k!=0{goto h
}
n=f
i:if c==0{d= -1
goto b
}
o= *_i32(a,uint32(c)+4)
if o==0{goto j
}
C= *_i32(a,uint32(o))
D= *_i32(a,uint32(C))
e=D
k:if e==0{d= -1
goto b
}
if e==0{goto l
}
E= *_i32(a,uint32(e)+8)
g=E
m:if g==0{d= -1
goto b
}
F= *_i32(a,uint32(g)+4)
if F!=6{d= -1
goto b
}
G= *_i32(a,uint32(c))
p=Fn15573(m,G,9357596)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if p<0{h= -1
goto d
}
I= *_i32(a,uint32(c)+4)
Fn15479(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=p+n
d:d=h
b:if d== -1{goto n
}
q=3
o: *_i32(a,uint32(l1)+8)=q
c:m.G0=b+32
return
e:i=l0+16
goto f
a:return
g:j=0
Fn13876(m,j,8520852,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
h:l=Fn16099(m,c,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if l== -1{h= -1
goto d
}
n=l+f
goto i
j:e=0
goto k
l:g=0
goto m
n:q=2
goto o
}
func Fn10393(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,y,b,z,l,A,B,C,D,E,e,F,d,G,H,n int32
var I,c,o,J,p,K,h,i,q,r,s,f,t,g,u,L int32
var v,N,O,w,P,Q,j,R,S,T,U,V,W,x,X int32
_=N
k=0
y=m.G0
b=y-32
m.G0=b
*_i32(a,uint32(b)+28)=k
*_i32(a,uint32(b)+24)=k
z= *_i32(a,uint32(l0)+16)
l=z-56
A= *_i32(a,uint32(l))
B= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
*_i32(a,uint32(b)+20)=b+24
C=Fn11538(m,B,9603046,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto b
}
E= *_i32(a,uint32(b)+28)
e=Fn10394(m,l0+16,l,A,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if e!=0{goto d
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+32
return
a:return
e:Fn15366(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+24)
W= *_i32(a,uint32(V)+4)
x=20
*_i32(a,uint32(b))=I+x
*_i32(a,uint32(b)+4)=W+x
Fn11510(m,2,8754463,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
d:d= *_i32(a,uint32(b)+24)
if d!=0{goto f
}
Fn1735(m,e,l1,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
f:G= *_i32(a,uint32(b)+28)
H= *_i32(a,uint32(G))
n= *_i32(a,uint32(H)+16)
I= *_i32(a,uint32(n)+4)
c=n
g:o= *_i32(a,uint32(c)+8)
if o!=0{c=o
goto g
}
if d!=c{goto h
}
v=d
i:N=Fn11547(m,l1,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
w= *_i32(a,uint32(l1))
P= *_i32(a,uint32(w)+20)
Q= *_i32(a,uint32(P))
j=w-Q
Fn445(m,j,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn443(m,j,e,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
h:J=int32(*_u8(a,uint32(c)+16))
if J&1!=0{goto j
}
s=d
k:f= *_i32(a,uint32(s)+8)
t=base.B2i32(f==c)
if f==c{g=t
goto c
}
if f!=0{s=f
goto k
}
g=t
c:u=g
l:if u==0{goto e
}
L= *_i32(a,uint32(b)+24)
v=L
goto i
j:p= *_i32(a,uint32(d)+312)
if p==0{goto m
}
K= *_i32(a,uint32(d)+328)
h=K
i=p-1
n:q= *_i32(a,uint32(h))
r=base.B2i32(q==c)
if q==c{g=r
goto c
}
if i!=0{h=h+4
i=i-1
goto n
}
g=r
goto c
m:u=0
goto l
}
func Fn10498(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,s,t,u,i,e,v,w,x,y,z,j,k,f int32
var A,g,l,B,n,C,h,c,d,D,o,E int32
var p int64
q=m.G0
b=q-48
m.G0=b
*_i64(a,uint32(b)+32)=0
*_i32(a,uint32(b)+28)=0
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+4)=b+44
*_i32(a,uint32(b))=b+24
s=Fn11538(m,r,8784306,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(u-32))
if i!=0{goto d
}
e:Fn13880(m,8521288,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+48
return
a:return
f:w= *_i32(a,uint32(b)+44)
if w==0{goto g
}
y= *_i32(a,uint32(b)+24)
p=Fn37439(m,e,y,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if p&2147483648!=0{goto h
}
j=b+28
k= *_i32(a,uint32(b)+32)
f=0
A=m.G0
g=A-16
m.G0=g
l=Fn37387(m,e,p&2147483647,k,f)
a=m.M
if l==f{h=f
goto c
}
B= *_i32(a,uint32(l)+56)
n=Fn37517(m,B,g+12,k,e+8)
a=m.M
if n==0{h=f
goto c
}
if j!=0{goto i
}
j:h=n
c:m.G0=g+16
c= *_i32(a,uint32(b)+28)
d=Fn11462(m,(c+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
o=d+20
if c!=0{goto k
}
l: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
E=0
*_u8(a,uint32(c+o))=uint8(E)
goto b
d:e= *_i32(a,uint32(i))
if e!=0{goto f
}
goto e
g:Fn11516(m,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h: *_i32(a,uint32(l1)+8)=2
goto b
i:C= *_i32(a,uint32(g)+12)
*_i32(a,uint32(j))=C
goto j
k:base.MemoryCopy(m,o,h,c)
goto l
}
func Fn10958(m*base.Module,l0 int32){a:=m.M
var e,o,p,g,q,h,r,s,b,c,t,i,u,v,w,x int32
var d,y,j,z,A,B,C,D,k,l,E int32
var n,f int64
e= *_i32(a,uint32(l0))
if e==0{goto c
}
o=int32(*_u8(a,uint32(e)+4))
if o&64!=0{goto c
}
p= *_i32(a,uint32(e))
g=p-1
*_i32(a,uint32(e))=g
if g!=0{goto c
}
Fn11415(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c:h= *_i32(a,uint32(l0)+16)
if h!=0{goto f
}
g:s=int32(*_u8(a,uint32(l0)+4))
if s&1!=0{goto h
}
i:k= *_i32(a,uint32(l0)+36)
if k==0{goto e
}
l= *_i32(a,uint32(l0)+32)
if l==0{goto e
}
m.T0[k].(func(*base.Module,int32))(m,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e: *_i32(a,uint32(l0)+40)=0
f=0
*_i64(a,uint32(l0)+32)=f
*_i64(a,uint32(l0)+24)=f
*_i64(a,uint32(l0)+16)=f
*_i64(a,uint32(l0)+8)=f
*_i64(a,uint32(l0))=f
return
a:return
f:Fn11415(m,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto g
h:b= *_i32(a,uint32(l0)+40)
c= *_i32(a,uint32(b)+12)
if c==0{goto d
}
t= *_i32(a,uint32(c))
i=t-1
*_i32(a,uint32(c))=i
if i==0{goto j
}
v= *_i32(a,uint32(c)+4)
if v&-1008!=0{goto d
}
Fn13207(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:Fn11603(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d= *_i32(a,uint32(b)+16)
if d==0{goto b
}
y= *_i32(a,uint32(d))
j=y-1
*_i32(a,uint32(d))=j
if j==0{goto k
}
A= *_i32(a,uint32(d)+4)
if A&-1008!=0{goto b
}
Fn13207(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b: *_i32(a,uint32(b)+16)=0
n=0
*_i64(a,uint32(b)+8)=n
*_i64(a,uint32(b))=n
C= *_i32(a,uint32(l0)+40)
Fn11415(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto i
j:Fn13596(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto d
k:Fn13596(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn11075(m*base.Module,l0 int32){a:=m.M
var o,c,p,d,q,r,s,e,b,t,i,j,k,u,v,w int32
var x,y,z,f,g,A,B,l,h,n,C int32
var D,E int64
o= *_i32(a,uint32(l0))
if o==0{goto d
}
c=l0
e:p=m.G0
d=p-16
m.G0=d
q=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if q==1{goto f
}
g:s= *_i32(a,uint32(c))
e= *_i32(a,uint32(c)+4)
b=Fn11413(m,(e+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
i=b+20
if e!=0{goto h
}
i:j=0
*_u8(a,uint32(e+i))=uint8(j)
*_i32(a,uint32(d)+8)=13
*_i32(a,uint32(d))=j
k=Fn13284(m,28087456,b,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if k!=0{goto j
}
g= -1
k:A=int32(*_u8(a,uint32(b)+4))
if A&64!=0{h=g
goto b
}
B= *_i32(a,uint32(b))
l=B-1
*_i32(a,uint32(b))=l
if l!=0{h=g
goto b
}
Fn38023(m,b)
a=m.M
h=g
b:m.G0=d+16
if h!= -1{goto l
}
c:return
d:return
f:r= *(*int32)(unsafe.Add(a,_consts[19]))
if r!=0{h= -1
goto b
}
goto g
a:return
h:base.MemoryCopy(m,i,s,e)
goto i
j:v=int32(*(*uint8)(unsafe.Add(a,_consts[108])))
if v&128!=0{goto m
}
y=Fn11435(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=y
n: *_i32(a,uint32(k))=f
D= *_i64(a,uint32(c)+8)
*_i64(a,uint32(f)+8)=D
E= *_i64(a,uint32(c))
*_i64(a,uint32(f))=E
g=0
goto k
m:w=Fn11413(m,16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=w
goto n
l:n=c+16
C= *_i32(a,uint32(n))
if C!=0{c=n
goto e
}
goto c
goto c
}
func Fn11171(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,g,k,l,y,z,n,o,A,h,B,C,p,D,E,c int32
var F,G,H,q,d,r,I,b,J,K,L,s,t,u,N,e int32
var O,i,v,w,j,f int32
x=m.G0
g=x-16
m.G0=g
k= *_i32(a,uint32(l0)+4)
l= -1
y=Fn11115(m,l0,0,g+12,8)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y== -1{f=l
goto c
}
n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(n))
if o!=0{goto g
}
h:c= *_i32(a,uint32(k))
if c!=0{goto i
}
I= *_i32(a,uint32(k)+4)
b=I
j:if l1!=0{goto k
}
K=base.B2i32(b<0)
if b<0{goto d
}
L= *(*int32)(unsafe.Add(a,_consts[110]))
if L<=b{goto d
}
s= *(*int32)(unsafe.Add(a,_consts[111]))
if s==0{goto l
}
t=s+b*20
u= *_i32(a,uint32(t))
if 0<=u{e=u
goto a
}
N=int32(*_u8(a,uint32(t)+8))
if N!=1{e=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[112]))=8
j= -1
e:f=j
c:m.G0=g+16
return f
b:return 0
g:A=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if A==1{goto m
}
p=o
n:D=Fn37926(m,p)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D!=0{f=l
goto c
}
goto h
m:h=0
Fn8856(m,h,h,h)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C= *_i32(a,uint32(n))
p=C
goto n
i:F= *_i32(a,uint32(c)+68)
if F<0{goto o
}
H=Fn37920(m,c)
a=m.M
q= *_i32(a,uint32(c)+56)
if H==0{d=q
goto f
}
Fn37921(m,c)
a=m.M
d=q
f:if d<0{goto p
}
r=d
q:b=r
goto j
o:G= *_i32(a,uint32(c)+56)
d=G
goto f
p: *(*int32)(unsafe.Add(a,_consts[112]))=8
r= -1
goto q
k:J=Fn14070(m,b)
a=m.M
f=J
goto c
a:O=m.Wasi_snapshot_preview1.Fd_sync(m,e)
a=m.M
i=O&65535
if i!=0{goto r
}
w=0
s:j=w
goto e
d:if K==0{e=b
goto a
}
j= -1
goto e
l:e=b
goto a
r:if i==76{goto t
}
v=i
u: *(*int32)(unsafe.Add(a,_consts[112]))=v
w= -1
goto s
t:v=28
goto u
}
func Fn11313(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,p,e,f,h,q,i,r,s,t,j,u,k,v,w int32
var x,l,y,n,z,A,B,C,D,E,d,c int32
var o,F int64
b=0
g= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(g)+44)
e=p+l1*40
f= *_i32(a,uint32(e))
if f&1022==b{c=b
goto a
}
if f&1!=0{c=b
goto a
}
if f&1020==0{goto c
}
if f&1018==0{goto d
}
if f&1014==0{goto e
}
if f&1006!=0{c=b
goto a
}
C=int32(*_u8(a,uint32(e)+4))
if C&1==0{c=b
goto a
}
D=int32(*_u8(a,uint32(e)+25))
if D!=0{c=b
goto a
}
E=int32(*_u8(a,uint32(e)+24))
if E!=0{c=b
goto a
}
o= *_i64(a,uint32(e)+8)
F= *_i64(a,uint32(e)+16)
if o!=F{c=b
goto a
}
*_i64(a,uint32(l2))=o
d=4
b: *_i32(a,uint32(l2)+8)=d
c=l2
a:return c
c:h=1
q= *_i32(a,uint32(g)+40)
i= *_i32(a,uint32(q+l1<<5)+8)
if i<0{d=h
goto b
}
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+68)
t=int32(*_u8(a,uint32(s+i*28)+24))
if t!=124{d=h
goto b
}
c=b
goto a
d:j=2
u= *_i32(a,uint32(g)+40)
k= *_i32(a,uint32(u+l1<<5)+8)
if k<0{d=j
goto b
}
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+68)
x=int32(*_u8(a,uint32(w+k*28)+24))
if x!=124{d=j
goto b
}
c=b
goto a
e:l=3
y= *_i32(a,uint32(g)+40)
n= *_i32(a,uint32(y+l1<<5)+8)
if n<0{d=l
goto b
}
z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z)+68)
B=int32(*_u8(a,uint32(A+n*28)+24))
if B!=124{d=l
goto b
}
c=b
goto a
}
func Fn11494(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,E,d,i,j,e,f,k,l,F,n,o,p,q,r,s int32
var t,b,c,u,v,G,w,x,H,y,z,I,A,B,J,C int32
var D,g int32
var K,L,N,O,P int64
h= *(*int32)(unsafe.Add(a,_consts[19]))
E= *_i32(a,uint32(h)+28)
if uint32(E)<uint32(l0){g= -1
}else{d=0
if l0==d{g=d
}else{i=h+48
j=l0&3
if j==0{r=l1
s=i
t=l0
}else{e=l1
f=i
k=j
for{K= *_i64(a,uint32(f))
l=8
F= *_i32(a,uint32(f+l))
*_i32(a,uint32(e+l))=F
*_i64(a,uint32(e))=K
n=16
o=f+n
p=e+n
q=k-1
if q!=0{e=p
f=o
k=q
continue
}
break
break
}
r=p
s=o
t=l0& -4
}
if uint32(l0)<4{g=d
}else{b=r
c=s
u=t
for{L= *_i64(a,uint32(c))
v=8
G= *_i32(a,uint32(c+v))
*_i32(a,uint32(b+v))=G
*_i64(a,uint32(b))=L
w=16
N= *_i64(a,uint32(c+w))
x=24
H= *_i32(a,uint32(c+x))
*_i32(a,uint32(b+x))=H
*_i64(a,uint32(b+w))=N
y=32
O= *_i64(a,uint32(c+y))
z=40
I= *_i32(a,uint32(c+z))
*_i32(a,uint32(b+z))=I
*_i64(a,uint32(b+y))=O
A=48
P= *_i64(a,uint32(c+A))
B=56
J= *_i32(a,uint32(c+B))
*_i32(a,uint32(b+B))=J
*_i64(a,uint32(b+A))=P
C= -64
D=u-4
if D!=0{b=b-C
c=c-C
u=D
continue
}
break
break
}
g=d
}
}
}
return g
}
func Fn11579(m*base.Module,l0 int32)int32{a:=m.M
var e,o,p,q,b,r,f,h,c,g,s,t,i,u,v,j int32
var k,w,l,x,y,n,z,A,B,C,D,E,F,G,H,d int32
e=0
o=m.G0
p=m.G4
if o-p<65536{goto f
}
q=m.G0
b=q-32
m.G0=b
r= *_i32(a,uint32(l0)+72)
if r!=0{d=e
goto b
}
*_i32(a,uint32(l0)+72)=1
f= *_i32(a,uint32(l0)+16)
if f==0{goto c
}
h= *_i32(a,uint32(f))
if h==0{goto c
}
c=f
g=h
g:s=int32(*_u8(a,uint32(c+12)))
if s==1{goto h
}
i:j=c+16
k= *_i32(a,uint32(j))
if k!=0{c=j
g=k
goto g
}
c:w= *_i32(a,uint32(l0)+52)
if w==0{goto d
}
l= *_i32(a,uint32(l0)+60)
if l==0{goto d
}
x= *_i32(a,uint32(l0)+56)
m.T0[l].(func(*base.Module,int32))(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d:n= *_i32(a,uint32(l0)+28)
if n==0{d=e
goto b
}
*(*int32)(unsafe.Add(a,_consts[113]))=l0
z=int32(*_u8(a,uint32(l0)+76))
A= *_i32(a,uint32(l0)+84)
B=m.T0[n].(func(*base.Module,int32,int32)int32)(m,z,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto j
}
*(*int32)(unsafe.Add(a,_consts[113]))=0
d=e
b:m.G0=b+32
return d
f:base.Wasm_trap_unreachable()
for{}
j:G= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b))=G
Fn13872(m,16,8941561,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:D= *_i32(a,uint32(l0)+20)
E= *_i32(a,uint32(c))
*_i32(a,uint32(b)+20)=E
*_i32(a,uint32(b)+16)=D
Fn13870(m,32,9075794,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+72)=0
d= -1
goto b
h:t=Fn37997(m,g)
a=m.M
i=Fn13250(m,28088176,g,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if i==0{goto e
}
v= *_i32(a,uint32(i)+72)
if v==0{goto e
}
goto i
a:return 0
}
func Fn12100(m*base.Module,l0 int32)int32{a:=m.M
var k,s,t,u,v,w,x,b,y,g,z,A,l,e,d,n int32
var h,o,p,i,c,B,q,C,f,j,r,D int32
k= *(*int32)(unsafe.Add(a,_consts[114]))
s=int32(*_u8(a,uint32(l0)+20))
if s==92{goto c
}
w=Fn13252(m,k,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
b=w
d:if b==0{goto a
}
y=int32(*_u8(a,uint32(b)))
if y!=2{goto a
}
g= *_i32(a,uint32(b)+36)
if g&1==0{goto e
}
z= *(*int32)(unsafe.Add(a,_consts[55]))
A= *_i32(a,uint32(z+g))
if A!=0{goto a
}
f:l= *_i32(a,uint32(b)+56)
e=(l+7)& -8
d= *(*int32)(unsafe.Add(a,_consts[115]))
n= *_i32(a,uint32(d)+4)
h= *_i32(a,uint32(d))
if uint32(e)<=uint32(n-h){goto g
}
o=e+16
p=n-d
if uint32(p)<uint32(o){goto h
}
i=p
i:c=Fn11462(m,i)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
*_i32(a,uint32(c)+8)=d
*(*int32)(unsafe.Add(a,_consts[115]))=c
*_i32(a,uint32(c)+4)=i+c
q=c+16
*_i32(a,uint32(c))=q+e
C= *_i32(a,uint32(b)+56)
f=q
j=C
j:if j!=0{goto k
}
l:r= *_i32(a,uint32(b)+36)
if r&1!=0{goto m
}
*_i32(a,uint32(b)+36)=f
a:return b
c:t= *_i32(a,uint32(l0)+16)
u=Fn13250(m,k,l0+21,t-1)
a=m.M
v=m.ExcPending
if v==0{b=u
goto d
}
b:return 0
e:if g==0{goto f
}
goto a
g: *_i32(a,uint32(d))=h+e
f=h
j=l
goto j
h:i=o
goto i
k:base.MemoryFill(m,f,int32(0),j)
goto l
m:D= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(D+r))=f
return b
}
func Fn12101(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,t,l,u,v,w,x,b,y,g,z,A,n,e,d,o int32
var h,p,q,i,c,B,r,C,f,j,s,D int32
k= *(*int32)(unsafe.Add(a,_consts[114]))
t=int32(*_u8(a,uint32(l0)))
if t==92{goto c
}
w=Fn13250(m,k,l0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
b=w
d:if b==0{goto a
}
y=int32(*_u8(a,uint32(b)))
if y!=2{goto a
}
g= *_i32(a,uint32(b)+36)
if g&1==0{goto e
}
z= *(*int32)(unsafe.Add(a,_consts[55]))
A= *_i32(a,uint32(z+g))
if A!=0{goto a
}
f:n= *_i32(a,uint32(b)+56)
e=(n+7)& -8
d= *(*int32)(unsafe.Add(a,_consts[115]))
o= *_i32(a,uint32(d)+4)
h= *_i32(a,uint32(d))
if uint32(e)<=uint32(o-h){goto g
}
p=e+16
q=o-d
if uint32(q)<uint32(p){goto h
}
i=q
i:c=Fn11462(m,i)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
*_i32(a,uint32(c)+8)=d
*(*int32)(unsafe.Add(a,_consts[115]))=c
*_i32(a,uint32(c)+4)=i+c
r=c+16
*_i32(a,uint32(c))=r+e
C= *_i32(a,uint32(b)+56)
f=r
j=C
j:if j!=0{goto k
}
l:s= *_i32(a,uint32(b)+36)
if s&1!=0{goto m
}
*_i32(a,uint32(b)+36)=f
a:return b
c:l=1
u=Fn13250(m,k,l0+l,l1-l)
a=m.M
v=m.ExcPending
if v==0{b=u
goto d
}
b:return 0
e:if g==0{goto f
}
goto a
g: *_i32(a,uint32(d))=h+e
f=h
j=n
goto j
h:i=p
goto i
k:base.MemoryFill(m,f,int32(0),j)
goto l
m:D= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(D+s))=f
return b
}
func Fn12128(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,c,b,E,d,o,p,q,F,r,G,s,H,t,I,J int32
var j int32
var K,L,f,u,g,e,v,w,h,x,y,z,A,B,k,i int64
var C int64
var N,O,P,Q,l,n float64
_=H
D=m.G0
c=D-16
m.G0=c
b= *_i32(a,uint32(l1)+8)
E= *_i32(a,uint32(l1)+4)
d=l0+E
o= *_i32(a,uint32(d)+8)
if o!=4{goto d
}
p= *_i32(a,uint32(b)+8)
if p==4{goto e
}
if p!=5{goto a
}
K= *_i64(a,uint32(d))
N= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(K)
n=N
b:F= *_i32(a,uint32(l1)+12)
r=l0+F
*_i32(a,uint32(r)+8)=5
*_f64(a,uint32(r))=base.F64_mul(l,n)
j=l1+28
c:m.G0=c+16
return j
a:I=Fn12127(m,l0,l1,d,b)
a=m.M
J=m.ExcPending
if J!=0{goto f
}
j=I
goto c
e:f= *_i64(a,uint32(d))
u=63
g= *_i64(a,uint32(b))
e=32
v=int64(uint64(g)>>(uint(e)%64))
w=int64(uint64(f)>>(uint(e)%64))
h=4294967295
x=g&h
y=f&h
z=x*y
A=int64(uint64(z)>>(uint(e)%64))+x*w
B=y*v+A&h
*_i64(a,uint32(c)+8)=f*(g>>(uint(u)%64))+f>>(uint(u)%64)*g+v*w+int64(uint64(A)>>(uint(e)%64))+int64(uint64(B)>>(uint(e)%64))
*_i64(a,uint32(c))=z&h|B<<(uint(e)%64)
G= *_i32(a,uint32(l1)+12)
s=l0+G
k= *_i64(a,uint32(c)+8)
i= *_i64(a,uint32(c))
H=base.B2i32(k!=i>>63)
if k!=i>>63{goto g
}
t=4
h: *_i32(a,uint32(s)+8)=t
if k!=i>>63{goto i
}
C=i
j: *_i64(a,uint32(s))=C
j=l1+28
goto c
k:q= *_i32(a,uint32(b)+8)
if q!=5{goto l
}
P= *_f64(a,uint32(d))
Q= *_f64(a,uint32(b))
l=P
n=Q
goto b
d:if o==5{goto k
}
goto a
l:if q!=4{goto a
}
O= *_f64(a,uint32(d))
L= *_i64(a,uint32(b))
l=O
n=base.F64_convert_i64_s(L)
goto b
g:t=5
goto h
i:C=base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i64_s(f),base.F64_convert_i64_s(g)))
goto j
f:return 0
}
func Fn12338(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,j,v,d,k,l,w,e,n,f,o,x,y,b int32
var z,A,B,C,c,D,g,E,F,h,p,G,H,i,I,q int32
var J,r,K,L,N,O int32
_=B
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
m.G0=u-32
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+8)
v= *_i32(a,uint32(l1)+4)
d=l0+v
k=int32(*_u8(a,uint32(d)+8))
if k==12{goto f
}
e=d
n=k
g:if n&255!=10{b=e
goto b
}
f= *_i32(a,uint32(e))
o=f+8
x= *_i32(a,uint32(f)+24)
if x==0{b=o
goto b
}
Fn12339(m,f,j,l1,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=o
h:D=int32(*_u8(a,uint32(l1)+27))
if D==0{goto c
}
g= *_i32(a,uint32(c))
E= *_i32(a,uint32(c)+4)
F= *_i32(a,uint32(l1)+12)
h=l0+F
p= *_i32(a,uint32(c)+8)
*_i32(a,uint32(h)+8)=p
*_i32(a,uint32(h)+4)=E
*_i32(a,uint32(h))=g
if p&65280==0{goto c
}
G= *_i32(a,uint32(g))
*_i32(a,uint32(g))=G+1
c:H= *_i32(a,uint32(l1)+4)
i=l0+H
I=int32(*_u8(a,uint32(i)+9))
if I==0{goto d
}
q= *_i32(a,uint32(i))
J= *_i32(a,uint32(q))
r=J-1
*_i32(a,uint32(q))=r
if r!=0{goto d
}
K= *_i32(a,uint32(i))
Fn13802(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d:N= *_i32(a,uint32(l0))
O=m.G0
m.G0=O+32
return N+28
e:base.Wasm_trap_unreachable()
for{}
b:z= *_i32(a,uint32(l1)+16)
A= *_i32(a,uint32(z<<2)+uint32(_consts[116]))
B=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,b,b,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=b
goto h
f:l= *_i32(a,uint32(d))
w=int32(*_u8(a,uint32(l)+8))
e=l
n=w
goto g
a:return 0
}
func Fn12884(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,b,p,d,q,e,r,s,t,u,c,f,v,w,x int32
var g,h,y,z,A,i,j,B,k,l,C,D int32
_,_=w,z
*_i32(a,uint32(l0))=l1
n= *_i32(a,uint32(l1)+16)
o= *_i32(a,uint32(l1)+8)
b=l0+o
p=int32(*_u8(a,uint32(b)+9))
if p==0{goto a
}
d= *_i32(a,uint32(b))
q= *_i32(a,uint32(d))
e=q-1
*_i32(a,uint32(d))=e
if e!=0{goto a
}
r= *_i32(a,uint32(b))
Fn13802(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
a:t= *(*int32)(unsafe.Add(a,_consts[26]))
if t!=0{goto d
}
c=n&1
f=int32(*_u8(a,uint32(l1)+27))
if f!=18{goto e
}
if c!=0{goto f
}
w=27830836
x= *(*int32)(unsafe.Add(a,_consts[117]))
g=x-1
*(*int32)(unsafe.Add(a,_consts[117]))=g
h= *_i32(a,uint32(l1)+36)
if g==0{goto g
}
h:y=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if y!=1{k=h
goto b
}
l=h
i:C=Fn12112(m,l0,l)
a=m.M
D=m.ExcPending
if D==0{return C
}
c:return 0
d:u= *_i32(a,uint32(l0))
return u
b:return k
j:if c==0{goto k
}
z=27830836
A= *(*int32)(unsafe.Add(a,_consts[117]))
i=A-1
*(*int32)(unsafe.Add(a,_consts[117]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto l
}
m:B=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if B==1{l=j
goto i
}
k=j
goto b
e:if f==34{goto j
}
v= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+v)+8)=c|2
return l1+28
f:return l1+56
g: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto h
k:return l1+56
l: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn13092(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,d,o,p,e,q,r,s,b,t,u,v,h,w,x int32
var f,y,i,z,j,A,B,C,D,k,l,E,F,G,n int32
_=C
c= *_i32(a,uint32(l1)+4)
g=int32(*_u8(a,uint32(l1)+25))
if g&6!=0{goto d
}
e=l0+c
q=int32(*_u8(a,uint32(e)+8))
switch q{case 0:goto e
default:b=e
case 10:goto f
}
a:t=int32(*_u8(a,uint32(b)+8))
if t==7{goto g
}
h=1
h:w=int32(*_u8(a,uint32(l1)+25))
if w&6==0{goto b
}
x= *_i32(a,uint32(l1)+4)
f=l0+x
y=int32(*_u8(a,uint32(f)+9))
if y==0{goto b
}
i= *_i32(a,uint32(f))
z= *_i32(a,uint32(i))
j=z-1
*_i32(a,uint32(i))=j
if j!=0{goto b
}
A= *_i32(a,uint32(f))
Fn13802(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
b:if h!=0{goto i
}
C=27830836
D= *(*int32)(unsafe.Add(a,_consts[117]))
k=D-1
*(*int32)(unsafe.Add(a,_consts[117]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto j
}
k:E=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if E==1{goto l
}
n=l
m:return n
d:if g==2{goto n
}
d=l0+c
o=int32(*_u8(a,uint32(d)+8))
if o!=10{b=d
goto a
}
p= *_i32(a,uint32(d))
b=p+8
goto a
n:b=l0+c
goto a
f:s= *_i32(a,uint32(e))
b=s+8
goto a
e:Fn12090(m,c,l0)
a=m.M
r=m.ExcPending
if r==0{b=28089048
goto a
}
c:return 0
g:u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+24)
h=base.B2i32(v!=0)
goto h
i:return l1+56
j: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
l:F=Fn12112(m,l0,l)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
n=F
goto m
}
func Fn13093(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,d,o,p,e,q,r,s,b,t,u,v,h,w,x int32
var f,y,i,z,j,A,B,C,D,k,l,E,F,G,n int32
_=C
c= *_i32(a,uint32(l1)+4)
g=int32(*_u8(a,uint32(l1)+25))
if g&6!=0{goto d
}
e=l0+c
q=int32(*_u8(a,uint32(e)+8))
switch q{case 0:goto e
default:b=e
case 10:goto f
}
a:t=int32(*_u8(a,uint32(b)+8))
if t==7{goto g
}
h=1
h:w=int32(*_u8(a,uint32(l1)+25))
if w&6==0{goto b
}
x= *_i32(a,uint32(l1)+4)
f=l0+x
y=int32(*_u8(a,uint32(f)+9))
if y==0{goto b
}
i= *_i32(a,uint32(f))
z= *_i32(a,uint32(i))
j=z-1
*_i32(a,uint32(i))=j
if j!=0{goto b
}
A= *_i32(a,uint32(f))
Fn13802(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
b:if h==0{goto i
}
C=27830836
D= *(*int32)(unsafe.Add(a,_consts[117]))
k=D-1
*(*int32)(unsafe.Add(a,_consts[117]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto j
}
k:E=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if E==1{goto l
}
n=l
m:return n
d:if g==2{goto n
}
d=l0+c
o=int32(*_u8(a,uint32(d)+8))
if o!=10{b=d
goto a
}
p= *_i32(a,uint32(d))
b=p+8
goto a
n:b=l0+c
goto a
f:s= *_i32(a,uint32(e))
b=s+8
goto a
e:Fn12090(m,c,l0)
a=m.M
r=m.ExcPending
if r==0{b=28089048
goto a
}
c:return 0
g:u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+24)
h=base.B2i32(v!=0)
goto h
i:return l1+56
j: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
l:F=Fn12112(m,l0,l)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
n=F
goto m
}
func Fn13151(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,e,f,x,y,b,z,A,k,B,l,C,n,o,g,D int32
var p,i,c,q,r,s,E,j,t,F,h,G,u,H,I,J int32
var K,L,N,v int32
var d,O,P,Q int64
w= *_i32(a,uint32(l1)+8)
e=l0+w
f= *_i32(a,uint32(l1)+4)
x=int32(*_u8(a,uint32(f)+8))
if x==7{goto e
}
*_i32(a,uint32(l0))=l1
Fn12576(m,f,e,l1,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c:N= *_i32(a,uint32(l0))
v=N
f:return v+28
b:K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+K)+8)=1
*_i32(a,uint32(l0))=l1
Fn12073(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
g: *_i32(a,uint32(l0))=l1
Fn12572(m,f,e,14,l1,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
e:y=int32(*_u8(a,uint32(e)+8))
if y!=4{goto g
}
d= *_i64(a,uint32(e))
b= *_i32(a,uint32(f))
z=int32(*_u8(a,uint32(b)+8))
if z&4!=0{goto h
}
l= *_i32(a,uint32(b)+16)
C= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l+(C|base.I32_wrap_i64(d))<<2))
if n!= -1{goto i
}
j:i=0
k:if i==0{goto b
}
c=i
l:q= *_i32(a,uint32(c)+8)
if q&65280==0{h=c
goto d
}
if q&255==10{goto m
}
j=c
n:t= *_i32(a,uint32(j))
F= *_i32(a,uint32(t))
*_i32(a,uint32(t))=F+1
h=j
d:Q= *_i64(a,uint32(h))
G= *_i32(a,uint32(l1)+12)
u=l0+G
H= *_i32(a,uint32(h)+8)
*_i32(a,uint32(u)+8)=H
*_i64(a,uint32(u))=Q
v=l1
goto f
h:O=int64(*_u32(a,uint32(b)+20))
if uint64(O)<=uint64(d){goto b
}
A= *_i32(a,uint32(b)+16)
k=A+base.I32_wrap_i64(d)<<4
B=int32(*_u8(a,uint32(k)+8))
if B!=0{c=k
goto l
}
goto b
i:o=n
o:g=o+l
P= *_i64(a,uint32(g)+16)
if P!=d{goto p
}
D= *_i32(a,uint32(g)+24)
if D==0{i=g
goto k
}
p:p= *_i32(a,uint32(g)+12)
if p!= -1{o=p
goto o
}
goto j
m:r= *_i32(a,uint32(c))
s=r+8
E=int32(*_u8(a,uint32(r)+17))
if E==0{h=s
goto d
}
j=s
goto n
a:return 0
}
func Fn13158(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,l,n,o,p,q,b,r,h,s,t,c,u,v,i,j int32
var w,e,f,x,y,g,k,z int32
var A int64
d= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(d)+12)
n= *_i32(a,uint32(l))
o= *_i32(a,uint32(l1)+8)
if int32(uint32(n)>>(uint(o<<1+6)%32))&3!=0{goto b
}
w= *_i32(a,uint32(l1)+4)
e=l0+w
f= *_i32(a,uint32(e))
x= *_i32(a,uint32(e)+4)
y= *_i32(a,uint32(l1)+12)
g=d+y
k= *_i32(a,uint32(e)+8)
*_i32(a,uint32(g)+8)=k
*_i32(a,uint32(g)+4)=x
*_i32(a,uint32(g))=f
if k&65280==0{goto a
}
z= *_i32(a,uint32(f))
*_i32(a,uint32(f))=z+1
a:return l1+28
b: *_i32(a,uint32(l0))=l1
p= *_i32(a,uint32(l1)+12)
q= *_i32(a,uint32(l1)+4)
b=l0+q
r=int32(*_u8(a,uint32(b)+8))
switch r{case 0:goto c
default:case 10:goto d
}
e:c=Fn11437(m)
a=m.M
u=m.ExcPending
if u!=0{goto f
}
*_i64(a,uint32(c))=111669149698
*_i32(a,uint32(c)+24)=0
v= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=778
A= *_i64(a,uint32(b))
*_i32(a,uint32(b))=c
*_i32(a,uint32(c)+16)=v
*_i64(a,uint32(c)+8)=A
i=c
g:j=d+p
*_i32(a,uint32(j)+8)=778
*_i32(a,uint32(j))=i
goto a
c: *_i32(a,uint32(b)+8)=1
goto e
d:h= *_i32(a,uint32(b))
s= *_i32(a,uint32(h))
*_i32(a,uint32(h))=s+1
t= *_i32(a,uint32(b))
i=t
goto g
f:return 0
}
func Fn13322(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,r,s,g,t,d,u,h,v,w,x,y,b,i,j,c int32
var z,k,A,e,l,B,C,D,E,n,F,o,G,H int32
var f,p,I,J int64
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
m.G0=s-32
g= *_i32(a,uint32(l1)+20)
t=int32(*_u8(a,uint32(l1)+8))
if t&4!=0{goto f
}
if g==0{goto b
}
b=0
i=0
g:j= *_i32(a,uint32(l1)+16)
c=j+b
z=int32(*_u8(a,uint32(c+8)))
switch z{case 0:goto c
default:case 12:goto h
}
e=c
i:l= *_i32(a,uint32(c+24))
if l!=0{goto j
}
J= *_i64(a,uint32(b+j+16))
D=Fn13303(m,l0,J,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=D
k:if l2==0{goto c
}
m.T0[l2].(func(*base.Module,int32))(m,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:o=i+1
G= *_i32(a,uint32(l1)+20)
if uint32(o)<uint32(G){b=b+32
i=o
goto g
}
b:H=m.G0
m.G0=H+32
return
e:base.Wasm_trap_unreachable()
for{}
f:if g==0{goto b
}
d=8
f=0
l:u= *_i32(a,uint32(l1)+16)
h=u+d
v=int32(*_u8(a,uint32(h)))
if v==0{goto d
}
w=Fn13303(m,l0,f,h-8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l2==0{goto d
}
m.T0[l2].(func(*base.Module,int32))(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d:p=f+1
I=int64(*_u32(a,uint32(l1)+20))
if uint64(p)<uint64(I){d=d+16
f=p
goto l
}
goto b
a:return
h:k= *_i32(a,uint32(c))
A=int32(*_u8(a,uint32(k)+8))
if A==0{goto c
}
e=k
goto i
j:B=Fn13286(m,l0,l,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n=B
goto k
}
func Fn13334(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,r,k,s,f,g,t,l,n,u,h,i,v,o,p int32
var e,w,q,d,x,y,j int32
var z int64
c= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(l2))
r= *_i32(a,uint32(l0)+8)
k=r&4
if k!=0{goto c
}
if uint32(b)<uint32(c){goto d
}
*_i32(a,uint32(l1)+8)=1
return
a: *_i32(a,uint32(l1)+8)=j
return
b:if uint32(c)<=uint32(e){goto e
}
if k!=0{goto f
}
w= *_i32(a,uint32(l0)+16)
q=w+e<<5
d= *_i32(a,uint32(q)+24)
if d!=0{goto g
}
z= *_i64(a,uint32(q)+16)
*_i64(a,uint32(l1))=z
h:j=4
goto a
d:u= *_i32(a,uint32(l0)+16)
h=b
i=u+b<<5+8
i:v=int32(*_u8(a,uint32(i)))
if v!=0{e=h
goto b
}
o=1
p=h+o
if c!=p{h=p
i=i+32
goto i
}
j=o
goto a
j:s= *_i32(a,uint32(l0)+16)
f=b
g=s+b<<4+8
k:t=int32(*_u8(a,uint32(g)))
if t!=0{e=f
goto b
}
l=1
n=f+l
if c!=n{f=n
g=g+16
goto k
}
j=l
goto a
c:if uint32(b)<uint32(c){goto j
}
*_i32(a,uint32(l1)+8)=1
return
e: *_i32(a,uint32(l1)+8)=1
return
f: *_i64(a,uint32(l1))=base.I64_extend_i32_u(e)
goto h
g: *_i32(a,uint32(l1))=d
x=int32(*_u8(a,uint32(d)+4))
if x&64==0{y= *_i32(a,uint32(d))
*_i32(a,uint32(d))=y+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn13488(m*base.Module,l0 int32)int32{a:=m.M
var j,b,k,l,n,o,p,h,q,r,e,c,i,d,s,t int32
var u,v,f,w,x,y,z,A,B,C,g int32
_,_,_,_,_=k,o,w,z,B
j=m.G0
b=j-320
m.G0=b
k=28094080
l= *(*int32)(unsafe.Add(a,_consts[119]))
if l==0{goto f
}
h= *(*int32)(unsafe.Add(a,_consts[119]))
if h<=0{goto g
}
q= *(*int32)(unsafe.Add(a,_consts[121]))
r= *(*int32)(unsafe.Add(a,_consts[122]))
e=q+r*(h-1)
h:c=int32(*_u8(a,uint32(e)))
if base.B2i32(c==123)&base.B2i32(l0!=125)!=0{goto b
}
if base.B2i32(c==91)&base.B2i32(l0!=93)!=0{goto b
}
if l0==41{goto c
}
if c!=40{goto c
}
b:i= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+48)=c
d=Fn37958(m,b- -64,256,9575499,b+48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[123]))
if t!=i{goto i
}
f=d
j:if l0!=0{goto k
}
d:y= *(*int32)(unsafe.Add(a,_consts[120]))
z=Fn11970(m,y,b- -64,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g= -1
e:m.G0=b+320
return g
f: *_i32(a,uint32(b))=l0
n= *(*int32)(unsafe.Add(a,_consts[120]))
o=Fn11991(m,n,0,9575513,b)
a=m.M
p=m.ExcPending
if p==0{g= -1
goto e
}
a:return 0
c:B=28094080
C= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=C-1
g=0
goto e
g:e=0
goto h
i: *_i32(a,uint32(b)+32)=i
u=Fn37958(m,b- -64+d,256-d,9100818,b+32)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=u+d
goto j
k: *_i32(a,uint32(b)+16)=l0
w=Fn37958(m,b- -64+f,256-f,9575420,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
goto d
}
func Fn13654(m*base.Module,l0 int32)float64{a:=m.M
var i,j,k,c,b,e,l,n,o,p,q,f,r,s,t,u int32
var v,w,x,y,z,A,B int32
var C,D int64
var E,F,g,G,h,d float64
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
c=k-32
m.G0=c
b=l0
d:e=int32(*_u8(a,uint32(b)+8))
if e!=10{goto e
}
B= *_i32(a,uint32(b))
b=B+8
goto d
c:base.Wasm_trap_unreachable()
for{}
a:m.G0=c+32
return d
f:d=float64(1)
goto a
g:d=float64(0)
goto a
e:switch e-3{case 0:goto f
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
default:}
goto g
l: *_i32(a,uint32(c)+24)=0
f= *_i32(a,uint32(b))
r= *_i32(a,uint32(f)+20)
s= *_i32(a,uint32(r)+72)
t=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,f,c+16,5)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t== -1{goto n
}
o:G= *_f64(a,uint32(c)+16)
A=int32(*_u8(a,uint32(c)+24))
if A==5{goto p
}
h=float64(1)
q:d=h
goto a
k:p= *_i32(a,uint32(b))
q= *_i32(a,uint32(p)+24)
if q!=0{goto r
}
g=float64(0)
s:d=g
goto a
j:n= *_i32(a,uint32(b))
F=Fn13787(m,n+20,0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
d=F
goto a
i:E= *_f64(a,uint32(b))
d=E
goto a
h:D= *_i64(a,uint32(b))
d=base.F64_convert_i64_s(D)
goto a
m:l= *_i32(a,uint32(b))
C= *_i64(a,uint32(l)+8)
d=base.F64_convert_i64_s(C)
goto a
b:return float64(0)
r:g=float64(1)
goto s
n:v= *_i32(a,uint32(b))
w= *_i32(a,uint32(v)+16)
x= *_i32(a,uint32(w)+4)
y= *(*int32)(unsafe.Add(a,_consts[124]))
*_i32(a,uint32(c)+4)=y
*_i32(a,uint32(c))=x
Fn13870(m,2,8614725,c)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto o
p:h=G
goto q
}
func Fn13680(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,S,f,T,q,C,g,h,U,r,s,t,u,D,E,F int32
var v,G,i,j,V,W,H,I,J,X,Y,k,b,c,l,K int32
var n,o,Z,w,x,y,z,L,N,O,A,P,p,d,aa,ab int32
var Q,ac,ad,ae,R,af,e int32
B=0
S=int32(*_u8(a,uint32(l0)+8))
if S==6{goto g
}
j=Fn13655(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=int32(*_u8(a,uint32(l1)+8))
if W==6{goto h
}
H=j
I=j
i:J=Fn13655(m,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
k=H
b=I
c=J
l=J
j:if k==l{goto k
}
K=20
n= *_i32(a,uint32(k)+16)
o= *_i32(a,uint32(l)+16)
Z=base.B2i32(uint32(n)<uint32(o))
if uint32(n)<uint32(o){goto l
}
w=o
m:x=0
if w==x{p=x
goto d
}
y=k+K
z=l+K
L=w
n:N=int32(*_u8(a,uint32(y)))
O=int32(*_u8(a,uint32(z)))
if N==O{goto o
}
p=N-O
d:if p!=0{d=p
goto e
}
d=base.B2i32(uint32(o)<uint32(n))-Z
e:if b==0{goto c
}
aa=int32(*_u8(a,uint32(b)+4))
if aa&64!=0{goto c
}
ab= *_i32(a,uint32(b))
Q=ab-1
*_i32(a,uint32(b))=Q
if Q!=0{goto c
}
Fn11415(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c:if c==0{e=d
goto b
}
ad=int32(*_u8(a,uint32(c)+4))
if ad&64!=0{e=d
goto b
}
ae= *_i32(a,uint32(c))
R=ae-1
*_i32(a,uint32(c))=R
if R!=0{e=d
goto b
}
Fn11415(m,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
e=d
b:return e
h:Y= *_i32(a,uint32(l1))
k=j
b=j
c=B
l=Y
goto j
g:f= *_i32(a,uint32(l0))
T=int32(*_u8(a,uint32(l1)+8))
if T!=6{H=f
I=0
goto i
}
q= *_i32(a,uint32(l1))
if q==f{goto p
}
C=20
g= *_i32(a,uint32(f)+16)
h= *_i32(a,uint32(q)+16)
U=base.B2i32(uint32(g)<uint32(h))
if uint32(g)<uint32(h){goto q
}
r=h
r:s=0
if r==s{i=s
goto f
}
t=f+C
u=q+C
D=r
s:E=int32(*_u8(a,uint32(t)))
F=int32(*_u8(a,uint32(u)))
if E==F{goto t
}
i=E-F
f:if i!=0{e=i
goto b
}
return base.B2i32(uint32(h)<uint32(g))-U
p:return 0
q:r=g
goto r
t:v=1
G=D-v
if G!=0{t=t+v
u=u+v
D=G
goto s
}
i=s
goto f
a:return 0
k:d=B
goto e
l:w=n
goto m
o:A=1
P=L-A
if P!=0{y=y+A
z=z+A
L=P
goto n
}
p=x
goto d
}
func Fn13824(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,U,V,q,W,X,r,Y,s,Z,t,u,e,aa,v,j int32
var f,w,c,x,ab,g,y,ac,z,d,A,ad,ae,B,af,C int32
var ag,D,E,h,ah,F,k,l,G,ai,aj,ak,H,al,am,I int32
var J,K,an,ao,L,ap,N,aq,O,P,i,ar,Q,n,o,R int32
var as,at,au,S,av,aw,T,ax int32
var b,ay,az,aA,aB,aC,aD int64
_=V
p=28090392
U= *(*int32)(unsafe.Add(a,_consts[125]))
*(*int32)(unsafe.Add(a,_consts[126]))=U
V=28090328
b=base.I64_extend_i32_u(int32(uint32(l0)>>3))
q=0
W=int32(*(*uint8)(unsafe.Add(a,_consts[127])))
if W&4!=0{goto l
}
s= *(*int32)(unsafe.Add(a,_consts[128]))
Z= *(*int32)(unsafe.Add(a,_consts[129]))
t= *_i32(a,uint32(s+(Z|base.I32_wrap_i64(b))<<2))
if t== -1{j=q
goto b
}
u=t
m:e=u+s
az= *_i64(a,uint32(e)+16)
if az!=b{goto e
}
aa= *_i32(a,uint32(e)+24)
if aa!=0{goto e
}
f=e
f:if f==0{goto a
}
w= *_i32(a,uint32(f))
c=w& -4
switch w&3-1{case 0:goto n
case 1:goto o
default:}
a:T= *(*int32)(unsafe.Add(a,_consts[125]))
*_i32(a,uint32(l1))=T
ax= *(*int32)(unsafe.Add(a,_consts[126]))
*_i32(a,uint32(l2))=(ax-T)>>4
return
b:f=j
goto f
l:ay=int64(*(*uint32)(unsafe.Add(a,_consts[130])))
if uint64(b)<uint64(ay){goto p
}
q:f=0
goto f
p:X= *(*int32)(unsafe.Add(a,_consts[128]))
r=X+base.I32_wrap_i64(b)<<4
Y=int32(*_u8(a,uint32(r)+8))
if Y!=0{j=r
goto b
}
goto q
r:j=q
goto b
e:v= *_i32(a,uint32(e)+12)
if v!= -1{u=v
goto m
}
goto r
n:K=0
an=int32(*_u8(a,uint32(c)+8))
if an&4!=0{goto s
}
N= *_i32(a,uint32(c)+16)
aq= *_i32(a,uint32(c)+12)
O= *_i32(a,uint32(N+(aq|base.I32_wrap_i64(b))<<2))
if O== -1{n=K
goto c
}
P=O
t:i=P+N
aD= *_i64(a,uint32(i)+16)
if aD!=b{goto g
}
ar= *_i32(a,uint32(i)+24)
if ar!=0{goto g
}
o=i
h:R= *(*int32)(unsafe.Add(a,_consts[126]))
as= *(*int32)(unsafe.Add(a,_consts[131]))
if R==as{goto u
}
S=R
v: *_i32(a,uint32(S))=o
av= *(*int32)(unsafe.Add(a,_consts[126]))
*_i32(a,uint32(av)+8)=13
aw= *(*int32)(unsafe.Add(a,_consts[126]))
*(*int32)(unsafe.Add(a,_consts[126]))=aw+16
goto a
o:x= *_i32(a,uint32(c)+20)
if x==0{goto a
}
ab= *_i32(a,uint32(c)+16)
g=ab
y=x<<5
w:ac=int32(*_u8(a,uint32(g+8)))
if ac==0{goto i
}
z= *_i32(a,uint32(g))
if z&3!=1{goto i
}
d=z& -4
A=0
ad=int32(*_u8(a,uint32(d)+8))
if ad&4!=0{goto x
}
C= *_i32(a,uint32(d)+16)
ag= *_i32(a,uint32(d)+12)
D= *_i32(a,uint32(C+(ag|base.I32_wrap_i64(b))<<2))
if D== -1{k=A
goto d
}
E=D
y:h=E+C
aB= *_i64(a,uint32(h)+16)
if aB!=b{goto j
}
ah= *_i32(a,uint32(h)+24)
if ah!=0{goto j
}
l=h
k:G= *(*int32)(unsafe.Add(a,_consts[126]))
ai= *(*int32)(unsafe.Add(a,_consts[131]))
if G==ai{goto z
}
H=G
A: *_i32(a,uint32(H))=l
al= *(*int32)(unsafe.Add(a,_consts[126]))
*_i32(a,uint32(al)+8)=13
am= *(*int32)(unsafe.Add(a,_consts[126]))
*(*int32)(unsafe.Add(a,_consts[126]))=am+16
i:I=32
J=y-I
if J!=0{g=g+I
y=J
goto w
}
goto a
d:l=k
goto k
x:aA=int64(*_u32(a,uint32(d)+20))
if uint64(b)<uint64(aA){goto B
}
C:l=0
goto k
B:ae= *_i32(a,uint32(d)+16)
B=ae+base.I32_wrap_i64(b)<<4
af=int32(*_u8(a,uint32(B)+8))
if af!=0{k=B
goto d
}
goto C
D:k=A
goto d
j:F= *_i32(a,uint32(h)+12)
if F!= -1{E=F
goto y
}
goto D
z:Fn13218(m,p)
a=m.M
aj=m.ExcPending
if aj==0{ak= *(*int32)(unsafe.Add(a,_consts[126]))
H=ak
goto A
}
E:return
c:o=n
goto h
s:aC=int64(*_u32(a,uint32(c)+20))
if uint64(b)<uint64(aC){goto F
}
G:o=0
goto h
F:ao= *_i32(a,uint32(c)+16)
L=ao+base.I32_wrap_i64(b)<<4
ap=int32(*_u8(a,uint32(L)+8))
if ap!=0{n=L
goto c
}
goto G
H:n=K
goto c
g:Q= *_i32(a,uint32(i)+12)
if Q!= -1{P=Q
goto t
}
goto H
u:Fn13218(m,p)
a=m.M
at=m.ExcPending
if at!=0{goto E
}
au= *(*int32)(unsafe.Add(a,_consts[126]))
S=au
goto v
}
func Fn13825(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,D,E,e,l,F,n,o,G,p,q,H,I,d int32
var i,r,J,K,s,L,t,N,u,v,f,O,w,j,c,P int32
var Q,R,S,x,y,z,T,k,A,U,g,V int32
var h,W,X,Y int64
B=m.G0
b=B-32
m.G0=b
C= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
D=Fn11538(m,C,8391991,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto b
}
e= *_i32(a,uint32(b)+28)
if e==0{goto g
}
n=int32(*_u8(a,uint32(e)+8))
if n==10{goto h
}
p=e
q=n
i:if q&255!=8{goto j
}
I= *_i32(a,uint32(l0)+16)
d=I-56
i= *_i32(a,uint32(p))
h=base.I64_extend_i32_u(int32(uint32(i)>>3))
r=0
J=int32(*_u8(a,uint32(d)+8))
if J&4!=0{goto k
}
t= *_i32(a,uint32(d)+16)
N= *_i32(a,uint32(d)+12)
u= *_i32(a,uint32(t+(N|base.I32_wrap_i64(h))<<2))
if u== -1{j=r
goto c
}
v=u
l:f=v+t
X= *_i64(a,uint32(f)+16)
if X!=h{goto d
}
O= *_i32(a,uint32(f)+24)
if O!=0{goto d
}
c=f
e:if c==0{goto m
}
x= *_i32(a,uint32(c)+8)
if x&65280==0{g=c
goto f
}
if x&255==10{goto n
}
k=c
o:A= *_i32(a,uint32(k))
U= *_i32(a,uint32(A))
*_i32(a,uint32(A))=U+1
g=k
f:Y= *_i64(a,uint32(g))
V= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l1)+8)=V
*_i64(a,uint32(l1))=Y
b:m.G0=b+32
return
a:return
g:l=0
Fn13876(m,l,8696090,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
h:o= *_i32(a,uint32(e))
G=int32(*_u8(a,uint32(o)+16))
p=o+8
q=G
goto i
j:Fn13878(m,8521776,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
c:c=j
goto e
k:W=int64(*_u32(a,uint32(d)+20))
if uint64(h)<uint64(W){goto p
}
q:c=0
goto e
p:K= *_i32(a,uint32(d)+16)
s=K+base.I32_wrap_i64(h)<<4
L=int32(*_u8(a,uint32(s)+8))
if L!=0{j=s
goto c
}
goto q
r:j=r
goto c
d:w= *_i32(a,uint32(f)+12)
if w!= -1{v=w
goto l
}
goto r
m:P= *_i32(a,uint32(i)+16)
Q= *_i32(a,uint32(P)+4)
R= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+4)=R
*_i32(a,uint32(b))=Q
Fn13876(m,0,8696115,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
n:y= *_i32(a,uint32(c))
z=y+8
T=int32(*_u8(a,uint32(y)+17))
if T==0{g=z
goto f
}
k=z
goto o
}
func Fn13830(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,k,l,z,n,o,A,e,B,p,C,D,q,E,r,F int32
var s,t,g,G,u,i,f,b,v,H,w,x,I,J,K,L int32
var N,O,P,Q,R,S,T,c int32
var h,U,V,W,X int64
var j,Y,y float64
d=0
k=int32(*_u8(a,uint32(l1)+8))
if k==10{goto g
}
n=l1
o=k
h:if o&255!=8{goto i
}
e=l0-56
B= *_i32(a,uint32(n))
h=base.I64_extend_i32_u(int32(uint32(B)>>3))
p=0
C=int32(*_u8(a,uint32(e)+8))
if C&4!=0{goto j
}
r= *_i32(a,uint32(e)+16)
F= *_i32(a,uint32(e)+12)
s= *_i32(a,uint32(r+(F|base.I32_wrap_i64(h))<<2))
if s== -1{i=p
goto c
}
t=s
k:g=t+r
V= *_i64(a,uint32(g)+16)
if V!=h{goto d
}
G= *_i32(a,uint32(g)+24)
if G!=0{goto d
}
f=g
e:if f==0{c=d
goto a
}
if l2!=0{goto l
}
T=int32(*_u8(a,uint32(f)+8))
c=base.B2i32(T!=1)
a:return c
g:l= *_i32(a,uint32(l1))
z=int32(*_u8(a,uint32(l)+16))
n=l+8
o=z
goto h
i:Fn13878(m,8521776,0)
a=m.M
A=m.ExcPending
if A==0{return 0
}
f:return 0
c:f=i
goto e
j:U=int64(*_u32(a,uint32(e)+20))
if uint64(h)<uint64(U){goto m
}
n:f=0
goto e
m:D= *_i32(a,uint32(e)+16)
q=D+base.I32_wrap_i64(h)<<4
E=int32(*_u8(a,uint32(q)+8))
if E!=0{i=q
goto c
}
goto n
o:i=p
goto c
d:u= *_i32(a,uint32(g)+12)
if u!= -1{t=u
goto k
}
goto o
l:b=f
p:v=int32(*_u8(a,uint32(b)+8))
if v==10{S= *_i32(a,uint32(b))
b=S+8
goto p
}
switch v-3{case 0:goto b
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:goto u
case 6:default:c=d
goto a
}
R= *_i32(a,uint32(b))
X= *_i64(a,uint32(R)+8)
return base.B2i32(X!=0)
u:L= *_i32(a,uint32(b))
N= *_i32(a,uint32(L)+20)
O= *_i32(a,uint32(N)+72)
if O==3658{c=1
goto a
}
P=Fn13669(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto f
}
return P
t:J= *_i32(a,uint32(b))
K= *_i32(a,uint32(J)+24)
return base.B2i32(K!=0)
b:return 1
s:w= *_i32(a,uint32(b))
x= *_i32(a,uint32(w)+16)
if 1<uint32(x){goto b
}
if x==0{c=d
goto a
}
I=int32(*_u8(a,uint32(w)+20))
if I==48{c=d
goto a
}
goto b
r:j= *_f64(a,uint32(b))
if base.F64_ne(j,j)!=0{goto v
}
y=j
w:if base.F64_ne(y,float64(0))!=0{goto b
}
c=d
goto a
q:W= *_i64(a,uint32(b))
return base.B2i32(W!=0)
v:Fn13644(m,18)
a=m.M
H=m.ExcPending
if H!=0{goto f
}
Y= *_f64(a,uint32(b))
y=Y
goto w
}
func Fn13938(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,s,b,c,h,i,t,u,v,w,x,y,z,A,B,C int32
var j,k,d,l,D,E,F,G,H,n,o,e,p,q,I,f int32
var J,K,r int32
var L int64
_=B
g=0
s=m.G0
b=s-224
m.G0=b
c=g
h= -1
i=g
c:if h!=1{goto d
}
d=c
l=i
e:if l==0{goto f
}
g: *(*int32)(unsafe.Add(a,_consts[132]))=d
*_i32(a,uint32(b)+220)=d
Fn13768(m,b+180)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+220)=d
F= *(*int32)(unsafe.Add(a,_consts[133]))
Fn13939(m,l1,F,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
r=0
h:m.G0=b+224
return r
a:H=int32(m.ExcTag)
L=int64(m.ExcVals[0])
m.ExcPending=0
if H==0{goto i
}
m.ExcPending=1
j:return 0
d: *_i32(a,uint32(b)+220)=c
t= *_i32(a,uint32(l1)+84)
u=Fn37997(m,t)
a=m.M
v= *_i32(a,uint32(l1)+88)
if u!=v{goto k
}
*_i32(a,uint32(b)+220)=c
y= *(*int32)(unsafe.Add(a,_consts[134]))
Fn13761(m,b+180,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=1
*_u8(a,uint32(b)+209)=uint8(A)
B=28089328
C= *(*int32)(unsafe.Add(a,_consts[132]))
*(*int32)(unsafe.Add(a,_consts[132]))=b+16
j=b+16
k=b+12
if k==0{goto l
}
*_i32(a,uint32(j)+4)=1
*_i32(a,uint32(j))=k
d=C
l=0
goto e
k: *_i32(a,uint32(b)+220)=c
w=Fn13936(m,l0,l1,400)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
r=w
goto h
l:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(b)+220)=d
Fn10919(m,b+180)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto g
i:n=int32(L)
m.G0=b
o= *_i32(a,uint32(n+4))
e= *_i32(a,uint32(n))
p=b+12
q= *_i32(a,uint32(e)+4)
if q==0{goto b
}
if p==0{goto b
}
I= *_i32(a,uint32(e))
if I==p{goto m
}
f=0
n:if f!=0{goto o
}
Fn14365(m,e,o)
a=m.M
K=m.ExcPending
if K!=0{goto j
}
base.Wasm_trap_unreachable()
for{}
b:base.Wasm_trap_unreachable()
for{}
m:f=q
goto n
o:J= *_i32(a,uint32(b)+220)
c=J
h=f
i=o
goto c
}
func Fn14087(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,t,i,j,u,k,g,l,c,n,b,o,d,v,p,w int32
var x,y,h,q,e,r,z,s int32
f=0
t=int32(*(*uint8)(unsafe.Add(a,_consts[135])))
if t==f{goto b
}
c:c= *(*int32)(unsafe.Add(a,_consts[136]))
if l0==0{goto a
}
if l0<c{goto d
}
if c<=0{goto a
}
n=c&3
if 4<=uint32(c){goto e
}
q=f
f:e=q<<2
r=n
g:z= *_i32(a,uint32(e)+uint32(_consts[137]))
*_i32(a,uint32(e+l1))=z
s=r-1
if s!=0{e=e+4
r=s
goto g
}
a:return c
b:i=64
j=m.Gophper.User_ids(m,int32(28120000),i)
a=m.M
u=1
*(*uint8)(unsafe.Add(a,_consts[135]))=uint8(u)
k=0
if k<j{goto h
}
g=k
i:if 64<=g{goto j
}
l=g
k: *(*int32)(unsafe.Add(a,_consts[136]))=l
goto c
h:g=j
goto i
j:l=i
goto k
d: *(*int32)(unsafe.Add(a,_consts[112]))=28
return-1
e:b=0
o=f
l:d=b+l1
v= *_i32(a,uint32(b)+uint32(_consts[137]))
*_i32(a,uint32(d))=v
p=4
w= *_i32(a,uint32(b)+uint32(_consts[138]))
*_i32(a,uint32(d+p))=w
x= *_i32(a,uint32(b)+uint32(_consts[139]))
*_i32(a,uint32(d+8))=x
y= *_i32(a,uint32(b)+uint32(_consts[140]))
*_i32(a,uint32(d+12))=y
h=o+p
if c&2147483644!=h{b=b+16
o=h
goto l
}
if n==0{goto a
}
q=h
goto f
}
func Fn14096(m*base.Module,l0 int32)int32{a:=m.M
var f,k,b,c,g,h,l,n,o,i,j,p,q,r,s,d int32
var t,u,e,v,w,x int32
_,_,_,_=r,t,v,x
f=0
k=m.G0
b=k-1024
m.G0=b
base.MemoryFill(m,l0,f,int32(1536))
c=m.Gophper.Host_name(m,b,int32(255))
a=m.M
if c<f{*(*int32)(unsafe.Add(a,_consts[112]))=0-c
}else{g=0
*_u8(a,uint32(c+b))=uint8(g)
h=c+1
if h==g{}else{base.MemoryCopy(m,l0+256,b,h)
}
}
l=m.Gophper.Host_uname(m,b,int32(1024))
a=m.M
if l<0{n=int32(*(*uint8)(unsafe.Add(a,_consts[141])))
*_u8(a,uint32(l0)+4)=uint8(n)
o= *(*int32)(unsafe.Add(a,_consts[142]))
*_i32(a,uint32(l0))=o
i= *(*int32)(unsafe.Add(a,_consts[143]))
*_i32(a,uint32(l0)+512)=i
j=int32(*(*uint16)(unsafe.Add(a,_consts[144])))
*_u16(a,uint32(l0)+516)=uint16(j)
*_i32(a,uint32(l0)+768)=i
*_u16(a,uint32(l0)+772)=uint16(j)
p= *(*int32)(unsafe.Add(a,_consts[145]))
*_i32(a,uint32(l0)+1024)=p
q= *(*int32)(unsafe.Add(a,_consts[146]))
*_i32(a,uint32(l0)+1027)=q
}else{r=Fn37985(m,l0,b)
a=m.M
s=Fn37997(m,b)
a=m.M
d=s+b+1
t=Fn37985(m,l0+512,d)
a=m.M
u=Fn37997(m,d)
a=m.M
e=u+d+1
v=Fn37985(m,l0+768,e)
a=m.M
w=Fn37997(m,e)
a=m.M
x=Fn37985(m,l0+1024,w+e+1)
a=m.M
}
m.G0=b+1024
return 0
}
func Fn14146(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,d,e,j,k,l,f,g,h,c int32
var n,o,p,q,r,s,t,u,v,w,x,y,z,A,B int64
i=m.G0
b=i-112
m.G0=b
switch l1{case 0:goto c
case 1:goto d
case 2:goto e
default:}
*(*int32)(unsafe.Add(a,_consts[112]))=28
a:c= -1
b:m.G0=b+112
return c
c:g=0
h=m.Gophper.Ipc_remove(m,int32(3),l0)
a=m.M
if h==g{c=g
goto b
}
*(*int32)(unsafe.Add(a,_consts[112]))=h
goto a
d:e=0
j= *_i32(a,uint32(l2)+4)
k= *_i32(a,uint32(l2)+8)
l= *_i32(a,uint32(l2)+20)
B= *_i64(a,uint32(l2)+64)
f=m.Gophper.Ipc_set(m,int32(3),l0,j,k,l,B)
a=m.M
if f==e{c=e
goto b
}
*(*int32)(unsafe.Add(a,_consts[112]))=f
goto a
e:d=m.Gophper.Ipc_stat(m,int32(3),l0,b)
a=m.M
if d==0{n= *_i64(a,uint32(b)+104)
*_u32(a,uint32(l2)+76)=uint32(n)
o= *_i64(a,uint32(b)+96)
*_u32(a,uint32(l2)+72)=uint32(o)
p= *_i64(a,uint32(b)+88)
*_i64(a,uint32(l2)+64)=p
q= *_i64(a,uint32(b)+80)
*_i64(a,uint32(l2)+56)=q
r= *_i64(a,uint32(b)+72)
*_i64(a,uint32(l2)+48)=r
s= *_i64(a,uint32(b)+64)
*_i64(a,uint32(l2)+40)=s
t= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l2)+32)=t
u= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l2)+24)=u
v= *_i64(a,uint32(b)+40)
*_u32(a,uint32(l2)+20)=uint32(v)
w= *_i64(a,uint32(b)+32)
*_u32(a,uint32(l2)+16)=uint32(w)
x= *_i64(a,uint32(b)+24)
*_u32(a,uint32(l2)+12)=uint32(x)
y= *_i64(a,uint32(b)+16)
*_u32(a,uint32(l2)+8)=uint32(y)
z= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l2)+4)=uint32(z)
A= *_i64(a,uint32(b))
*_u32(a,uint32(l2))=uint32(A)
c=0
goto b
}
*(*int32)(unsafe.Add(a,_consts[112]))=d
goto a
}
func Fn14232(m*base.Module,l0 int32){a:=m.M
var e,t,f,u,h,i,j,k,b,g,c,l,n,d,o,v int32
var p,q,r,s,w,x,y,z,A,B,C,D,E int32
_,_,_,_=v,x,A,D
e= *(*int32)(unsafe.Add(a,_consts[147]))
t= *(*int32)(unsafe.Add(a,_consts[148]))
if e<=t+1{goto b
}
c:b=Fn38022(m,12)
a=m.M
if b==0{goto d
}
g=1
c=Fn37997(m,l0)
a=m.M
l=c+g
if uint32(l)<=uint32(g){goto e
}
n=l
f:d=Fn38022(m,n)
a=m.M
if d==0{goto g
}
if c!=0{goto h
}
i: *_i64(a,uint32(b)+4)=0
o=0
*_u8(a,uint32(d+c))=uint8(o)
*_i32(a,uint32(b))=d
v=28158252
p= *(*int32)(unsafe.Add(a,_consts[148]))
q=p+1
*(*int32)(unsafe.Add(a,_consts[148]))=q
r= *(*int32)(unsafe.Add(a,_consts[149]))
s=2
*_i32(a,uint32(r+p<<(uint(s)%32)))=b
*_i32(a,uint32(r+q<<(uint(s)%32)))=o
return
g:C= *(*int32)(unsafe.Add(a,_consts[150]))
D=Fn37951(m,9722571,24,1,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:z= *(*int32)(unsafe.Add(a,_consts[150]))
A=Fn37951(m,9722571,24,1,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:w= *(*int32)(unsafe.Add(a,_consts[150]))
x=Fn37951(m,9722571,24,1,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:if e!=0{goto k
}
f=64
l: *(*int32)(unsafe.Add(a,_consts[147]))=f
u= *(*int32)(unsafe.Add(a,_consts[149]))
h=1
i=f<<2
if uint32(i)<=uint32(h){goto m
}
j=i
n:k=Fn38025(m,u,j)
a=m.M
if k==0{goto j
}
*(*int32)(unsafe.Add(a,_consts[149]))=k
goto c
k:f=e<<1
goto l
m:j=h
goto n
e:n=g
goto f
h:base.MemoryCopy(m,d,l0,c)
goto i
a:return
}
func Fn14319(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,e,A,k,B,f,C,D,l,E,F,G,n,g,o,h int32
var H,i,I,J,p,K,b,q,r,s,c,L,N,O,t,P int32
var u,v,w,x,d,Q,R,S,T,y,U,V,z int32
_,_,_=I,N,R
j=l2+5
e= *_i32(a,uint32(l0))
if e!=0{goto b
}
f=j
c:C=Fn13743(m,l0,f,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if f!= -1{goto d
}
l=0
e:if l==0{goto f
}
n= *_i32(a,uint32(l0))
if n==0{i=4
goto g
}
g=n
h:o= *_i32(a,uint32(g)+16)
h=o+4
H= *_i32(a,uint32(l0)+4)
if uint32(h)<uint32(H){b=h
q=g
r=o
goto i
}
i=h
g:I=Fn13743(m,l0,i,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
p= *_i32(a,uint32(l0))
K= *_i32(a,uint32(p)+16)
b=i
q=p
r=K
i: *_i32(a,uint32(q+r)+20)=l2
s= *_i32(a,uint32(l0))
*_i32(a,uint32(s)+16)=b
c=l2+b
L= *_i32(a,uint32(l0)+4)
if uint32(L)<=uint32(c){goto j
}
u=b
v=s
k:if l2!=0{goto l
}
m:w= *_i32(a,uint32(l0))
*_i32(a,uint32(w)+16)=c
x=1
d=c+x
Q= *_i32(a,uint32(l0)+4)
if uint32(Q)<=uint32(d){goto n
}
y=w
o:U=0
*_u8(a,uint32(d+y+19))=uint8(U)
V= *_i32(a,uint32(l0))
*_i32(a,uint32(V)+16)=d
z=x
p:return z
b:A= *_i32(a,uint32(e)+16)
k=A+j
B= *_i32(a,uint32(l0)+4)
if uint32(k)<uint32(B){g=e
goto h
}
f=k
goto c
a:return 0
d:l=C
goto e
f:Fn11491(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[26]))
if F!=0{z=0
goto p
}
Fn11995(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
j:N=Fn13743(m,l0,c,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
t= *_i32(a,uint32(l0))
P= *_i32(a,uint32(t)+16)
u=P
v=t
goto k
l:base.MemoryCopy(m,u+v+20,l1,l2)
goto m
n:R=Fn13743(m,l0,d,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l0))
y=T
goto o
}
func Fn14392(m*base.Module,l0 int32)int32{a:=m.M
var e,f,b,p,c,q,r,s,t,u,v,g,w,h,i,j int32
var x,k,y,l,z,A,B,d,n,C,D,o int32
e=0
f= *_i32(a,uint32(l0)+140)
if e<f{goto h
}
b=e
i:p= *_i32(a,uint32(l0)+176)
if p==0{goto b
}
c= *_i32(a,uint32(l0)+168)
if b<c{goto b
}
if c!=b{k=c
goto c
}
q= *_i32(a,uint32(l0)+172)
if q!=0{goto a
}
b:r= *_i32(a,uint32(l0)+32)
s= *_i32(a,uint32(l0)+36)
if uint32(s+5)<uint32(r){goto d
}
t=Fn14424(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto e
}
if t!=0{goto d
}
return 0
h:b=f
goto i
a: *_i64(a,uint32(l0)+172)=4294967297
return 1
c:if b<=k{goto a
}
j:y= *_i32(a,uint32(l0)+32)
l= *_i32(a,uint32(l0)+36)
if uint32(y)<=uint32(l+5){goto k
}
d=l
l:n=1
*_i32(a,uint32(l0)+36)=d+n
C=32
*_u8(a,uint32(d))=uint8(C)
D= *_i32(a,uint32(l0)+168)
o=D+n
*_i32(a,uint32(l0)+168)=o
if o<b{goto j
}
goto a
d:v= *_i32(a,uint32(l0)+80)
switch v-1{case 0:h=13
goto f
case 1:goto g
case 2:goto m
default:}
n:j=0
*_i32(a,uint32(l0)+168)=j
x= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=x+1
k=j
goto c
e:return 0
f:i= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=i+1
*_u8(a,uint32(i))=uint8(h)
goto n
g:h=10
goto f
m:g= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=g+1
w=13
*_u8(a,uint32(g))=uint8(w)
goto g
k:z=Fn14424(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto e
}
if z!=0{B= *_i32(a,uint32(l0)+36)
d=B
goto l
}
return 0
}
func Fn14499(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,D,E,e,r,F,f,s,c,g,t,G,h,u,i int32
var v,H,j,w,k,x,y,I,z,l,A,J,n,B,K,d int32
var C,L,o,N,b int32
p= *_i32(a,uint32(l0)+220)
if p==0{goto k
}
q= *_i32(a,uint32(l1)+28)
if q==0{goto c
}
D= *_i32(a,uint32(q))
if D!=110{goto c
}
return 0
k:return 0
c:if p!=2{goto a
}
E= *_i32(a,uint32(l1)+12)
if E==0{goto d
}
e=0
if l1==e{f=e
goto e
}
r= *_i32(a,uint32(l1)+28)
if r==0{f=e
goto e
}
F= *_i32(a,uint32(r)+16)
f=base.B2i32(F&262144!=0)
e:if f==0{goto d
}
s= *_i32(a,uint32(l1)+12)
if s==0{goto l
}
c=s
m:g=0
if c==g{h=g
goto f
}
t= *_i32(a,uint32(c)+28)
if t==0{h=g
goto f
}
G= *_i32(a,uint32(t)+16)
h=base.B2i32(G&8!=0)
f:if h!=0{goto n
}
u= *_i32(a,uint32(c)+8)
if u!=0{c=u
goto m
}
return 0
b:return b
a:z=1
l=0
if l1==l{n=l
goto g
}
A= *_i32(a,uint32(l1)+28)
if A==0{n=l
goto g
}
J= *_i32(a,uint32(A)+16)
n=base.B2i32(J&3072!=0)
g:if n!=0{b=z
goto b
}
B= *_i32(a,uint32(l1)+28)
if B!=0{goto o
}
h:d=0
if l1==d{o=d
goto i
}
C= *_i32(a,uint32(l1)+28)
if C==0{o=d
goto i
}
L= *_i32(a,uint32(C)+16)
o=base.B2i32(L&16!=0)
i:if o!=0{b=d
goto b
}
N= *_i32(a,uint32(l1)+12)
b=base.B2i32(N!=0)
goto b
d:i=0
if l1==i{j=i
goto j
}
v= *_i32(a,uint32(l1)+28)
if v==0{j=i
goto j
}
H= *_i32(a,uint32(v)+16)
j=base.B2i32(H&16384!=0)
j:if j!=0{goto p
}
w= *_i32(a,uint32(l1)+28)
if w==0{goto a
}
k= *_i32(a,uint32(w))
switch k-30{case 0:goto q
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto a
case 18:b=0
goto b
default:}
if k==80{goto r
}
if k!=114{goto a
}
return 0
l:return 0
n:return 1
p:return 0
q:x= *_i32(a,uint32(l1)+16)
if x==0{goto a
}
y= *_i32(a,uint32(x)+28)
if y==0{goto a
}
I= *_i32(a,uint32(y))
if I!=52{goto a
}
return 0
r:return 0
o:K= *_i32(a,uint32(B))
if K==64{b=z
goto b
}
goto h
goto h
}
func Fn14510(m*base.Module,l0 int32)int32{a:=m.M
var ab,ac,ad,C,d,D,e,u,k,E,l,n,F,v,o,G int32
var H,ae,af,ag,I,J,K,L,w,N,ah,x,ai,aj,O,P int32
var ak,al,Q,R,b,S,p,am,an,ao,T,f,U,g,y,q int32
var V,r,s,W,z,X,ap,c,Y,t,A,Z,h,i,aq,aa int32
var j,B,ar int32
ab=m.G0
ac=m.G4
if ab-ac<65536{goto m
}
ad=m.G0
m.G0=ad-32
C= *_i32(a,uint32(l0)+12)
if C==0{goto n
}
d=C
o:D= *_i32(a,uint32(d)+28)
if D==0{goto i
}
e= *_i32(a,uint32(D))
if e<=35{goto p
}
u=1
if e==36{j=u
goto a
}
if e==62{j=u
goto a
}
if e==103{j=u
goto a
}
i:k=1
q:if k==0{p=k
goto e
}
E= *_i32(a,uint32(d)+20)
if E==0{p=k
goto e
}
l=E
r:n=1
F= *_i32(a,uint32(l)+4)
if F==0{b=n
goto b
}
v= *_i32(a,uint32(F))
switch v-124{case 0:goto s
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,22,23,24,26,27,28,29,30,31,32,33,34:b=n
goto b
case 21,25,35:goto g
default:}
if v==8{goto g
}
if v!=78{b=n
goto b
}
g:B=1
j:ar=m.G0
m.G0=ar+32
return B
m:base.Wasm_trap_unreachable()
for{}
n:B=0
goto j
t:B=j
goto j
a:goto t
e:if p==0{goto g
}
am=m.G0
an=m.G4
if am-an<65536{goto u
}
ao=m.G0
m.G0=ao-32
T= *_i32(a,uint32(d)+12)
if T==0{goto v
}
f=T
w:U= *_i32(a,uint32(f)+28)
if U==0{goto k
}
g= *_i32(a,uint32(U))
if g<=35{goto x
}
y=1
if g==36{h=y
goto c
}
if g==62{h=y
goto c
}
if g==103{h=y
goto c
}
k:q=1
y:if q==0{t=q
goto f
}
V= *_i32(a,uint32(f)+20)
if V==0{t=q
goto f
}
r=V
z:s=1
W= *_i32(a,uint32(r)+4)
if W==0{c=s
goto d
}
z= *_i32(a,uint32(W))
switch z-124{case 0:goto A
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,22,23,24,26,27,28,29,30,31,32,33,34:c=s
goto d
case 21,25,35:goto h
default:}
if z==8{goto h
}
if z!=78{c=s
goto d
}
h:i=1
l:aq=m.G0
m.G0=aq+32
if i!=0{j=i
goto a
}
aa= *_i32(a,uint32(d)+8)
if aa!=0{d=aa
goto o
}
j=i
goto a
p:if e!=10{goto i
}
k=0
goto q
B:p=b
goto e
b:if b==0{p=b
goto e
}
S= *_i32(a,uint32(l))
if S!=0{l=S
goto r
}
goto B
s:o= *_i32(a,uint32(l)+24)
if o==0{b=n
goto b
}
G=8515744
H=int32(*_i8(a,uint32(o)))
ae=Fn14713(m,H)
a=m.M
af=int32(*(*int8)(unsafe.Add(a,_consts[151])))
ag=Fn14713(m,af)
a=m.M
if ae==ag{goto C
}
O=o
P=G
D:ak=int32(*_i8(a,uint32(O)))
al=int32(*_i8(a,uint32(P)))
if al<ak{goto E
}
Q= -1
F:R=Q
G:b=base.B2i32(R!=0)
goto b
C:I=o
J=G
K=H
H:if K&255==0{goto I
}
L=1
w=I+L
N=int32(*_i8(a,uint32(w)))
ah=Fn14713(m,N)
a=m.M
x=J+L
ai=int32(*_i8(a,uint32(x)))
aj=Fn14713(m,ai)
a=m.M
if ah==aj{I=w
J=x
K=N
goto H
}
O=w
P=x
goto D
I:R=0
goto G
E:Q=1
goto F
u:base.Wasm_trap_unreachable()
for{}
v:i=0
goto l
J:i=h
goto l
c:goto J
f:if t==0{goto h
}
A=Fn14510(m,f)
a=m.M
if A!=0{h=A
goto c
}
Z= *_i32(a,uint32(f)+8)
if Z!=0{f=Z
goto w
}
h=A
goto c
x:if g!=10{goto k
}
q=0
goto y
K:t=c
goto f
d:if c==0{t=c
goto f
}
Y= *_i32(a,uint32(r))
if Y!=0{r=Y
goto z
}
goto K
A:X= *_i32(a,uint32(r)+24)
if X==0{c=s
goto d
}
ap=Fn14444(m,X,8515744)
a=m.M
c=base.B2i32(ap!=0)
goto d
}
func Fn14608(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var l,n,o,c,b,d,g,h,p,q,r,s,i,f,e,j int32
var t,u,v,w,x,k,y,z int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
c=o-16
m.G0=c
*_i32(a,uint32(c)+12)=l4
b= -3712
d=3
g=0
e:h=g<<4
p= *_i32(a,uint32(b)+uint32(_consts[152]))
if l3==p{goto f
}
if b==0{goto c
}
q= *_i32(a,uint32(b)+uint32(_consts[153]))
if q==l3{goto g
}
r= *_i32(a,uint32(b)+uint32(_consts[154]))
if r==l3{goto h
}
s= *_i32(a,uint32(b)+uint32(_consts[155]))
if l3!=s{goto i
}
f=d
e=b+24019728
a:j= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=j
t= *_i32(a,uint32(e)+4)
u= *_i32(a,uint32(e)+8)
v=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,t,j)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
Fn14609(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if uint32(f-94)<4294967294{goto c
}
k= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=k
y= *_i32(a,uint32(e)+12)
Fn14608(m,l0,l1,l2,y,k)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
c:m.G0=c+16
return
d:base.Wasm_trap_unreachable()
for{}
g:f=d-2
e=h+24015984
goto a
h:f=d-1
e=h+24016000
goto a
f:f=d-3
e=h+24015968
goto a
i:i=4
b=b- -64
d=d+i
g=g+i
goto e
b:return
}
func Fn14628(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,p,e,q,r,s,ab,t,u,d,v,f,w,ac,ad int32
var ae,x,y,z,A,g,B,af,h,ag,ah,C,D,ai,aj,E int32
var F,ak,G,c,b,H,al,am,an,I,J,K,L,i,N,ao int32
var j,ap,aq,O,P,ar,as,Q,R,S,at,au,k,av,T,U int32
var l,V,W,X,aw,Y,Z,ax,aa int32
if l2!=0{goto b
}
c:return 0
b:n=l1+4100
o=int32(*_u8(a,uint32(l2)))
if o!=0{goto d
}
t=0
e:u= *_i32(a,uint32(n+t<<2))
if u==0{goto a
}
d=u
f:v= *_i32(a,uint32(d))
if v==0{goto a
}
f= *_i32(a,uint32(v)+4)
w=int32(*_i8(a,uint32(l2)))
ac=Fn14713(m,w)
a=m.M
ad=int32(*_i8(a,uint32(f)))
ae=Fn14713(m,ad)
a=m.M
if ac==ae{goto g
}
C=l2
D=f
h:ai=int32(*_i8(a,uint32(C)))
aj=int32(*_i8(a,uint32(D)))
if aj<ai{goto i
}
E= -1
j:F=E
k:if F==0{goto l
}
G= *_i32(a,uint32(d)+4)
if G!=0{d=G
goto f
}
a:c=24019712
b=9600591
m:H=int32(*_i8(a,uint32(l2)))
al=Fn14713(m,H)
a=m.M
am=int32(*_i8(a,uint32(b)))
an=Fn14713(m,am)
a=m.M
if al==an{goto n
}
O=l2
P=b
o:ar=int32(*_i8(a,uint32(O)))
as=int32(*_i8(a,uint32(P)))
if as<ar{goto p
}
Q= -1
q:R=Q
r:if R==0{goto s
}
aa= *_i32(a,uint32(c+20))
if aa!=0{c=c+16
b=aa
goto m
}
goto c
d:p=o
e=l2+1
q=0
t:r=base.I32_extend8_s(p)+q*31
s=int32(*_u8(a,uint32(e)))
if s!=0{p=s
e=e+1
q=r
goto t
}
ab=base.I32_rem_u_s(r,int32(178))
t=ab
goto e
g:x=l2
y=f
z=w
u:if z&255==0{goto v
}
A=1
g=x+A
B=int32(*_i8(a,uint32(g)))
af=Fn14713(m,B)
a=m.M
h=y+A
ag=int32(*_i8(a,uint32(h)))
ah=Fn14713(m,ag)
a=m.M
if af==ah{x=g
y=h
z=B
goto u
}
C=g
D=h
goto h
v:F=0
goto k
i:E=1
goto j
l:ak= *_i32(a,uint32(d))
return ak
n:I=l2
J=b
K=H
w:if K&255==0{goto x
}
L=1
i=I+L
N=int32(*_i8(a,uint32(i)))
ao=Fn14713(m,N)
a=m.M
j=J+L
ap=int32(*_i8(a,uint32(j)))
aq=Fn14713(m,ap)
a=m.M
if ao==aq{I=i
J=j
K=N
goto w
}
O=i
P=j
goto o
x:R=0
goto r
p:Q=1
goto q
s:S= *_i32(a,uint32(l0)+uint32(_consts[156]))
at= *_i32(a,uint32(S))
au= *_i32(a,uint32(at))
k=m.T0[au].(func(*base.Module,int32,int32)int32)(m,S,8)
a=m.M
av=m.ExcPending
if av!=0{goto y
}
*_i32(a,uint32(k))=c
T=int32(*_u8(a,uint32(b)))
if T!=0{goto z
}
Y=0
A:Z=n+Y<<2
ax= *_i32(a,uint32(Z))
*_i32(a,uint32(k)+4)=ax
*_i32(a,uint32(Z))=k
return c
y:return 0
z:U=0
l=b+1
V=T
B:W=base.I32_extend8_s(V)+U*31
X=int32(*_u8(a,uint32(l)))
if X!=0{U=W
l=l+1
V=X
goto B
}
aw=base.I32_rem_u_s(W,int32(178))
Y=aw
goto A
}
func Fn14657(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,as,at,au,av,d,aw,D,r,k,ax,ay,az,e,s,E int32
var F,G,H,I,J,t,f,b,l,g,K,aA,n,aB,L,N int32
var h,i,O,aC,P,o,Q,u,R,S,T,U,aD,V,v,W int32
var X,j,aE,w,Y,Z,aF,x,aa,y,ab,aG,ac,ad,p,ae int32
var q,af,z,ag,ah,A,B,ai,aj,C,ak,al,am,an,ao,ap int32
var aH,aI,aJ,aK,aq,aL,aM,aN,ar,aO int32
_=aB
c=0
as=m.G0
at=m.G4
if as-at<65536{goto h
}
au=m.G0
m.G0=au-32
av= *_i32(a,uint32(l0)+uint32(_consts[156]))
d=Fn14437(m,av,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
D= *_i32(a,uint32(l0)+128)
r= *_i32(a,uint32(l0)+68)
k= *_i32(a,uint32(r)+36)
ax= *_i32(a,uint32(l0)+472)
if ax!=0{goto e
}
ay= *_i32(a,uint32(r)+28)
if ay!=0{goto e
}
e=0
i:s=0
E=base.B2i32(k&8188!=s)|base.B2i32(uint32(D-3)<2)
if E!=0{goto j
}
F=base.B2i32(D&-3==s)
k:if k==0{goto l
}
if base.B2i32(k!=393216)|e!=0{goto m
}
P=131072
n:o=P
b:if o==131072{goto o
}
if l1==0{x=c
goto f
}
V=int32(*_u8(a,uint32(l1)))
if V==0{x=c
goto f
}
v=l1+1
W=V
X=c
p:j=base.I32_extend8_s(W)
if 127<uint32(j){w=j
goto g
}
aE= *_i32(a,uint32(j<<2)+uint32(_consts[157]))
if aE&64==0{w=j
goto g
}
w=j+32
g:Y=base.I32_extend8_s(w)+X*31
Z=int32(*_u8(a,uint32(v)))
if Z!=0{v=v+1
W=Z
X=Y
goto p
}
aF=base.I32_rem_u_s(Y,int32(1021))
x=aF
f:aa=int32(*_u8(a,uint32(d)))
if aa!=0{goto q
}
r:p=x
c:ae=l0+1644+p<<2
s:q= *_i32(a,uint32(ae))
if q==0{goto t
}
af= *_i32(a,uint32(q)+8)
z=int32(*_u8(a,uint32(af)))
ag=int32(*_u8(a,uint32(d)))
if z==ag{goto u
}
al=z
am=ag
v:if base.I32_extend8_s(am)<base.I32_extend8_s(al){goto w
}
an= -1
x:ao=an
y:if ao!=0{ae=q
goto s
}
ap= *_i32(a,uint32(l0)+uint32(_consts[156]))
aH= *_i32(a,uint32(ap))
aI= *_i32(a,uint32(aH)+8)
m.T0[aI].(func(*base.Module,int32,int32))(m,ap,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(q)+4)
ar=aK
z:aO=m.G0
m.G0=aO+32
return ar
h:base.Wasm_trap_unreachable()
for{}
a:return 0
e:az= *_i32(a,uint32(l0)+204)
e=base.B2i32(az==0)
goto i
j:F=s
goto k
l:G=131072
if e!=0{goto A
}
H=G
B:if k!=0{goto C
}
I=H
D:o=I
goto b
A:H=262144
goto B
C:I=G
goto D
m:J= *_i32(a,uint32(r)+32)
if F&e==0{goto E
}
if J&393216==262144{o=262144
goto b
}
E:t=0
f=t
b=t
l=24027152
g=t
F:if int32(1)<<(uint(f)%32)&659455!=0{goto G
}
K=0
H:if K!=0{h=b
i=g
goto d
}
if E&base.B2i32(uint32(f-17)<4294967285)!=0{h=b
i=g
goto d
}
aA= *_i32(a,uint32(l+4))
if aA&J==0{h=b
i=g
goto d
}
n= *_i32(a,uint32(l))
aB=base.B2i32(uint32(b-1)<uint32(n))
if uint32(b-1)<uint32(n){goto I
}
L=f
J:if uint32(b-1)<uint32(n){goto K
}
N=n
L:h=N
i=L
d:O=f+1
if O!=19{f=O
b=h
l=l+28
g=i
goto F
}
if h==0{goto M
}
aC= *_i32(a,uint32(i*28)+uint32(_consts[158]))
P=aC
goto n
G:K=e
goto H
I:L=g
goto J
K:N=b
goto L
M:o=0
goto b
o:if l1==0{p=c
goto c
}
Q=int32(*_u8(a,uint32(l1)))
if Q==0{p=c
goto c
}
u=l1+1
R=Q
S=c
N:T=base.I32_extend8_s(R)+S*31
U=int32(*_u8(a,uint32(u)))
if U!=0{u=u+1
R=U
S=T
goto N
}
aD=base.I32_rem_u_s(T,int32(1021))
p=aD
goto c
q:y=d
ab=aa
O:aG=Fn14713(m,base.I32_extend8_s(ab))
a=m.M
*_u8(a,uint32(y))=uint8(aG)
ac=y+1
ad=int32(*_u8(a,uint32(ac)))
if ad!=0{y=ac
ab=ad
goto O
}
goto r
t:aq= *_i32(a,uint32(l0)+uint32(_consts[156]))
aL= *_i32(a,uint32(aq))
aM= *_i32(a,uint32(aL)+8)
m.T0[aM].(func(*base.Module,int32,int32))(m,aq,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
ar=0
goto z
u:ah=1
A=af+ah
B=d+ah
ai=z
P:if ai==0{goto Q
}
aj=int32(*_u8(a,uint32(B)))
C=int32(*_u8(a,uint32(A)))
ak=1
if C==aj{A=A+ak
B=B+ak
ai=C
goto P
}
al=C
am=aj
goto v
Q:ao=0
goto y
w:an=1
goto x
}
func Fn14691(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,f,b,g,F,G,h,H,I,at,au,av,J,K,L,N int32
var i,O,aw,j,ax,ay,P,Q,az,aA,R,S,aB,c,aC,T int32
var k,U,l,n,o,V,p,q,W,X,r,Y,Z,aa,ab,s int32
var ac,ad,t,ae,af,u,ag,aD,ah,d,aE,ai,v,aj,w,x int32
var y,ak,z,A,al,am,B,an,ao,ap,aq,C,ar,as,D,aF int32
var e int32
E= *_i32(a,uint32(l1)+20)
if E!=0{goto i
}
j:return
i:f=0
b=E
k:g= *_i32(a,uint32(b))
F= *_i32(a,uint32(b)+4)
if F==0{goto a
}
G= *_i32(a,uint32(F))
if G==26{goto l
}
u=G
m:switch u-59{case 0:goto d
case 1,2,3,4,5,6,7,8,9,10,11,12,13:goto a
case 14:goto b
default:}
switch u-145{case 0:goto b
default:case 16:goto d
}
a:d= *_i32(a,uint32(b)+20)
if d==0{goto n
}
aE=9360576
ai=2
if d==0{goto o
}
v=int32(*_u8(a,uint32(d)))
aj=int32(*(*uint8)(unsafe.Add(a,_consts[159])))
if v==aj{goto p
}
an=ai
ao=aj
ap=v
q:if an==0{goto r
}
if base.I32_extend8_s(ao)<base.I32_extend8_s(ap){goto s
}
aq= -1
t:C=aq
e:D=C
f:if D==0{goto b
}
e=b
c:if g!=0{f=e
b=g
goto k
}
goto j
b:if f!=0{goto u
}
*_i32(a,uint32(l1)+20)=g
v:Fn14721(m,l0,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto w
}
e=f
goto c
l:h= *_i32(a,uint32(b)+24)
if h!=0{goto x
}
c=0
y:aC=8698047
T=3
if c==0{goto z
}
k=int32(*_u8(a,uint32(c)))
U=int32(*(*uint8)(unsafe.Add(a,_consts[160])))
if k==U{goto A
}
Y=T
Z=U
aa=k
B:if Y==0{goto C
}
if base.I32_extend8_s(Z)<base.I32_extend8_s(aa){goto D
}
ab= -1
E:s=ab
g:t=s
h:if t!=0{goto F
}
ae= *_i32(a,uint32(b)+4)
if ae==0{goto a
}
af= *_i32(a,uint32(ae))
if af==26{goto b
}
u=af
goto m
x:H=8986117
I=int32(*_i8(a,uint32(h)))
at=Fn14713(m,I)
a=m.M
au=int32(*(*int8)(unsafe.Add(a,_consts[161])))
av=Fn14713(m,au)
a=m.M
if at==av{goto G
}
P=h
Q=H
H:az=int32(*_i8(a,uint32(P)))
aA=int32(*_i8(a,uint32(Q)))
if aA<az{goto I
}
R= -1
J:S=R
K:if S==0{goto L
}
aB= *_i32(a,uint32(b)+24)
c=aB
goto y
G:J=h
K=H
L=I
M:if L&255==0{goto N
}
N=1
i=J+N
O=int32(*_i8(a,uint32(i)))
aw=Fn14713(m,O)
a=m.M
j=K+N
ax=int32(*_i8(a,uint32(j)))
ay=Fn14713(m,ax)
a=m.M
if aw==ay{J=i
K=j
L=O
goto M
}
P=i
Q=j
goto H
N:S=0
goto K
I:R=1
goto J
L:e=b
goto c
z:if c!=0{goto O
}
ac= -1
P:if c!=aC{goto Q
}
ad=0
R:t=ad
goto h
A:l=c+1
n=8698048
o=T
V=k
S:p=0
if V==p{s=p
goto g
}
if o==0{s=p
goto g
}
q=1
W=o-q
X=int32(*_u8(a,uint32(n)))
r=int32(*_u8(a,uint32(l)))
if X==r{l=l+q
n=n+q
o=W
V=r
goto S
}
Y=W
Z=X
aa=r
goto B
C:t=0
goto h
D:ab=1
goto E
O:ac=1
goto P
Q:ad=ac
goto R
F:e=b
goto c
d:ag= *_i32(a,uint32(l1)+28)
if ag==0{goto a
}
aD= *_i32(a,uint32(ag))
ah=aD-109
if 6<uint32(ah){goto a
}
if int32(1)<<(uint(ah)%32)&73!=0{goto b
}
goto a
n:e=b
goto c
o:if d!=0{goto T
}
ar= -1
U:if d!=aE{goto V
}
as=0
W:D=as
goto f
p:w=d+1
x=9360577
y=ai
ak=v
X:z=0
if ak==z{C=z
goto e
}
if y==0{C=z
goto e
}
A=1
al=y-A
am=int32(*_u8(a,uint32(x)))
B=int32(*_u8(a,uint32(w)))
if am==B{w=w+A
x=x+A
y=al
ak=B
goto X
}
an=al
ao=am
ap=B
goto q
r:D=0
goto f
s:aq=1
goto t
T:ar=1
goto U
V:as=ar
goto W
u: *_i32(a,uint32(f))=g
goto v
w:return
}
func Fn14752(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,e,k,x,y,z,A,l,f,n,c,g,B,o,C int32
var h,p,q,D,i,E,F,G,r,H,I,J,K,d,s,t int32
var j int32
var u,v int64
if l0==0{goto d
}
w=m.G0
b=w-32
m.G0=b
if uint32(l1)<=103{goto e
}
*_i32(a,uint32(b))=l1
Fn14450(m,b+12,11,8447544,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn14616(m,l0,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=0
b:m.G0=b+32
return j
d:return 0
f:l= *_i32(a,uint32(l0)+uint32(_consts[156]))
f=b+12
u=0
*_i64(a,uint32(f)+12)=u
*_i64(a,uint32(f)+4)=u
if l!=0{goto g
}
n=27832196
h: *_i32(a,uint32(f))=n
c=b+12
g=0
if l2==g{h=g
goto c
}
B=int32(*_u8(a,uint32(l2)))
if B==0{h=g
goto c
}
o=1
C=Fn37997(m,l2+o)
a=m.M
h=C+o
c:p=h+1
*_i32(a,uint32(c)+12)=p
*_i32(a,uint32(c)+4)=l2
q=0
*_i32(a,uint32(c)+16)=q
*_i32(a,uint32(c)+8)=p
D= *_i32(a,uint32(c))
if D==q{goto i
}
j:i=Fn14466(m,l0,b+12,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+920)=i
if i!=0{goto k
}
r= -1
l: *_i32(a,uint32(l0)+916)=r
H=m.T0[k].(func(*base.Module,int32,int32)int32)(m,l0,e+24002304)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+920)
Fn14465(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+920)=0
d=b+12
v=0
*_i64(a,uint32(d)+4)=v
*_i64(a,uint32(d)+12)=v
s= *_i32(a,uint32(d))
if s!=0{goto m
}
t=27832196
n: *_i32(a,uint32(d))=t
j=H
goto b
e:e=l1<<5
if l2!=0{goto o
}
p:x= *_i32(a,uint32(e)+uint32(_consts[163]))
Fn14612(m,l0,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=0
goto b
o:k= *_i32(a,uint32(e)+uint32(_consts[162]))
if k!=0{goto f
}
goto p
a:return 0
g:n=l
goto h
i: *_i32(a,uint32(c))=27832196
goto j
k:F=Fn14467(m,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
r=F
goto l
m:t=s
goto n
}
func Fn15170(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,n,u,e,o,f,p,g,q,b,r,v,w,x,y,h int32
var z,i,A,s,c,j,t,k,l int32
d=0
n= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l0)+4)
e=u-1
o=e&l4
f=n+o*20
p= *_i32(a,uint32(f))
if p==d{goto h
}
g=0
q=p
b=f
i:if q!=l4|-2147483648{goto a
}
r= *_i32(a,uint32(b)+4)
v= *_i32(a,uint32(l0)+12)
if v==0{goto b
}
if l1!=r{goto b
}
w= *_i32(a,uint32(b)+8)
if w!=l2{goto b
}
x= *_i32(a,uint32(b)+12)
if x==l3{goto c
}
b:y=Fn37990(m,r,l1)
a=m.M
if y!=0{goto a
}
h= *_i32(a,uint32(b)+8)
if l2==0{goto d
}
if h==0{goto d
}
z=Fn37990(m,h,l2)
a=m.M
if z==0{goto e
}
a:s=g+(o+1)
if s&e!=0{goto j
}
c=n
k:j= *_i32(a,uint32(c))
if j==0{k=c
l=d
goto f
}
t=g+1
if uint32(t)<=uint32((s-j)&e){g=t
q=j
b=c
goto i
}
k=c
l=d
f: *_i32(a,uint32(l5))=l
return k
h: *_i32(a,uint32(l5))=0
return f
c:k=b
l=1
goto f
e:i= *_i32(a,uint32(b)+12)
if l3==0{goto g
}
if i==0{goto g
}
A=Fn37990(m,i,l3)
a=m.M
if A!=0{goto a
}
goto c
d:if l2|h!=0{goto a
}
goto e
g:if l3|i!=0{goto a
}
goto c
j:c=b+20
goto k
}
func Fn15213(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,f,v,b,w,x,y,z,A,B,c,g,r,s,C,D int32
var E,l,q,F,d,G,H,I,J,K,L,e,k,N,h,n int32
var O,P,Q,i,R,t,o,S,p,T,j int32
u=m.G0
f=u-32
m.G0=f
v=int32(*_u8(a,uint32(l0)+362))
if v&16==0{goto j
}
k:r= *_i32(a,uint32(l0))
if r==0{goto h
}
s= *_i32(a,uint32(r)+20)
if s!=0{goto l
}
l=0
m:q= *_i32(a,uint32(l0)+12)
if q!=1{h=l
n=q
goto g
}
if l!=0{h=l
n=q
goto g
}
F=int32(*_u8(a,uint32(l0)+362))
if F&16==0{goto n
}
d=0
if l1==d{e=d
goto a
}
G=int32(*_u8(a,uint32(l1)))
switch G-97{case 0:goto o
default:e=d
case 6:goto p
case 11:goto q
case 16:goto r
}
a:k=e
d:N= *_i32(a,uint32(l0)+12)
h=k
n=N
g:if n!=1{i=h
goto i
}
if h!=0{i=h
goto i
}
O= *_i32(a,uint32(l0)+4)
if O!=l0{goto h
}
P=Fn15321(m,l0,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto e
}
i=P
i:if i!=0{goto s
}
h:Fn15200(m,l0,l1)
a=m.M
R=m.ExcPending
if R!=0{goto e
}
j=0
c:m.G0=f+32
return j
j:b=0
if l1==b{c=b
goto b
}
w=int32(*_u8(a,uint32(l1)))
switch w-97{case 0:goto t
default:c=b
case 6:goto u
case 11:goto v
case 16:goto w
}
b:g=c
f:if g!=0{j=g
goto c
}
goto k
w:B=Fn15581(m,l1,8475647)
a=m.M
if B==0{c=b
goto b
}
c=27898944
goto b
t:z=Fn15581(m,l1,8691746)
a=m.M
if z!=0{goto x
}
A=Fn15581(m,l1,8560205)
a=m.M
if A==0{c=b
goto b
}
g=27898864
goto f
u:y=Fn15581(m,l1,8504964)
a=m.M
if y==0{c=b
goto b
}
g=27898704
goto f
v:x=Fn15581(m,l1,8498095)
a=m.M
if x==0{c=b
goto b
}
g=27898624
goto f
x:g=27898784
goto f
s:t= *_i32(a,uint32(i)+48)
if t==3{goto y
}
if l2==0{j=i
goto c
}
if t!=2{j=i
goto c
}
*_i32(a,uint32(f)+16)=l1
p=0
Fn15275(m,l0,1,29,3,l1,p,p,p,9826128,f+16)
a=m.M
T=m.ExcPending
if T!=0{goto e
}
j=p
goto c
l:C= *_i32(a,uint32(l0)+4)
D=m.T0[s].(func(*base.Module,int32,int32)int32)(m,C,l1)
a=m.M
E=m.ExcPending
if E==0{l=D
goto m
}
e:return 0
n:h=0
n=1
goto g
r:L=Fn15581(m,l1,8475647)
a=m.M
if L==0{e=d
goto a
}
e=27898944
goto a
o:J=Fn15581(m,l1,8691746)
a=m.M
if J!=0{goto z
}
K=Fn15581(m,l1,8560205)
a=m.M
if K==0{e=d
goto a
}
k=27898864
goto d
p:I=Fn15581(m,l1,8504964)
a=m.M
if I==0{e=d
goto a
}
k=27898704
goto d
q:H=Fn15581(m,l1,8498095)
a=m.M
if H==0{e=d
goto a
}
k=27898624
goto d
z:k=27898784
goto d
y: *_i32(a,uint32(f))=l1
o=0
Fn15275(m,l0,1,28,3,l1,o,o,o,9734088,f)
a=m.M
S=m.ExcPending
if S!=0{goto e
}
j=o
goto c
}
func Fn15256(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,d,F,q,e,j,r,G,s,t,f,u,k,v int32
var b,c,w,x,y,z,H,g,h,I,A,i,B,C,l,D int32
var E,J int32
_=I
n= *_i32(a,uint32(l0)+328)
o=n-l1
if 0<l1{goto b
}
c: *_i32(a,uint32(l0)+328)=o
return
b:p= *_i32(a,uint32(l0)+336)
d= *_i32(a,uint32(l0)+484)
F= *_i32(a,uint32(d))
q=n
d:e=q-1
j=F+e*20
r= *_i32(a,uint32(p+e<<3))
if r==0{goto e
}
s= *_i32(a,uint32(d)+12)
t= *_i32(a,uint32(j)+4)
f= *_i32(a,uint32(d)+4)
u=t&(f-1)
k=s+u<<3
v= *_i32(a,uint32(k))
if v==0{goto f
}
b=k
c=0
w=u
x=v
g:y= *_i32(a,uint32(b)+4)
if y==2147483647{goto h
}
if x!=t{g=c
goto a
}
H= *_i32(a,uint32(p+y<<3))
if H==r{E=b
goto i
}
g=c
a:h=w+1
I=base.B2i32(h==f)
if h==f{goto j
}
A=h
k:if h==f{goto l
}
i=b+8
m:B= *_i32(a,uint32(i))
if B!=0{b=i
c=g
w=A
x=B
goto g
}
C=i
l=g
n:if l!=0{goto o
}
D=C
p:E=D
i:J= *_i32(a,uint32(j)+16)
*_i32(a,uint32(E)+4)=J
q:if o<e{q=e
goto d
}
goto c
e:G= *_i32(a,uint32(j)+16)
*_i32(a,uint32(d)+20)=G
goto q
f:C=k
l=0
goto n
h:if c!=0{goto r
}
z=b
s:g=z
goto a
r:z=c
goto s
j:A=0
goto k
l:i=s
goto m
o:D=l
goto p
}
func Fn15390(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,C,D,E,s,F,t,d,e,j,G,f,k,H,I,J int32
var u,l,v,w,n,K,L,o,x,c,p,N,O,g,q,P int32
var Q,R,y,r,z,A,h,S,T,B,i,U int32
b=0
C=m.G0
D=m.G4
if C-D<65536{goto f
}
E=m.G0
m.G0=E-32
if l0==0{i=b
goto b
}
s= *_i32(a,uint32(l0)+4)
if s==18{i=b
goto b
}
F= *_i32(a,uint32(l0)+32)
if F==l1{i=b
goto b
}
if s!=1{c=b
goto d
}
t= *_i32(a,uint32(l0)+44)
if t==0{c=b
goto d
}
d=b
e=t
g:j= *_i32(a,uint32(e)+12)
if j==0{n=d
goto e
}
G= *_i32(a,uint32(j)+4)
if G==18{n=d
goto e
}
f=j
k=0
h:H= *_i32(a,uint32(f)+32)
if l1!=H{goto i
}
l=k
j:v= *_i32(a,uint32(f)+24)
if v!=0{f=v
k=l
goto h
}
if l<0{goto k
}
w=d
l:n=w
e:K=Fn15391(m,e,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<0{goto m
}
o=n
n:x= *_i32(a,uint32(e)+24)
if x!=0{d=o
e=x
goto g
}
c=o
d:p= *_i32(a,uint32(l0)+12)
if p==0{h=c
goto c
}
N= *_i32(a,uint32(l0)+4)
if N==5{h=c
goto c
}
O= *_i32(a,uint32(p)+4)
if O==18{h=c
goto c
}
g=p
q=0
o:P= *_i32(a,uint32(g)+32)
if l1!=P{goto p
}
r=q
q:z= *_i32(a,uint32(g)+24)
if z!=0{g=z
q=r
goto o
}
if r<0{goto r
}
A=c
s:h=A
c:S=Fn15391(m,l0,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S<0{goto t
}
B=h
u:i=B
b:U=m.G0
m.G0=U+32
return i
f:base.Wasm_trap_unreachable()
for{}
i:I=Fn15390(m,f,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I<0{goto v
}
u=k
w:l=u
goto j
a:return 0
v:u= -1
goto w
k:w= -1
goto l
m:o= -1
goto n
p:Q=Fn15390(m,g,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<0{goto x
}
y=q
y:r=y
goto q
x:y= -1
goto y
r:A= -1
goto s
t:B= -1
goto u
}
func Fn15525(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,bB,i,j,am,an,b,ao,k,r,bC,s,bD,ap,aq,ar int32
var as,D,at,au,av,E,aw,ax,ay,az,t,F,aA,G,aB,aC int32
var aD,H,aE,aF,I,J,K,aG,aH,L,N,O,aI,bE,bF,bG int32
var d,aJ,l,u,v,bH,w,bI,aK,aL,aM,aN,P,aO,aP,aQ int32
var Q,aR,aS,aT,aU,x,R,aV,S,aW,aX,aY,T,aZ,a0,U int32
var V,W,a1,a2,X,Y,Z,a3,bJ,bK,bL,e,a4,n,y,o int32
var bM,z,bN,a5,a6,a7,a8,aa,a9,ba,bb,ab,bc,bd,be,bf int32
var bg,ac,bh,bi,ad,ae,af,bj,bO,bP,bQ,f,bk,p,A,q int32
var bR,B,bS,bl,bm,bn,bo,ag,bp,bq,br,ah,bs,bt,bu,bv int32
var bw,ai,bx,by,aj,ak,al,bz,bT,bU,bV,g,bA,C,bW,bX int32
var c int32
_=bW
h=0
bB=m.G0
i=bB-16
m.G0=i
if l0==h{c=h
goto a
}
if l1==0{c=h
goto a
}
if l2==0{c=h
goto a
}
j= *_i32(a,uint32(l2)+8)
if j==0{c=h
goto a
}
am=0
*_i32(a,uint32(l3))=am
an= *_i32(a,uint32(l2)+36)
if an==am{goto b
}
b= *_i32(a,uint32(an)+12)
if b==0{goto b
}
ao= *_i32(a,uint32(l1)+44)
if ao==0{goto h
}
k= *_i32(a,uint32(ao)+40)
if k==0{goto h
}
r=0
bC=m.G0
s=bC-16
m.G0=s
if k==r{d=r
goto c
}
if j==0{d=r
goto c
}
bD= *_i32(a,uint32(k)+4)
if bD==0{d=r
goto c
}
ap= *_i32(a,uint32(k)+16)
aq=base.I32_rotl(ap,int32(15))
ar=ap^15104
as=int32(*_u8(a,uint32(j)))
if as!=0{goto l
}
ay=aq
az=ar
m:t=az*9
F=base.I32_rotl(ay+t,int32(7))*5
if b==0{I=F
J=t
goto i
}
aA=int32(*_u8(a,uint32(b)))
if aA==0{I=F
J=t
goto i
}
G=b+1
aB=aA
aC=F
aD=t
n:H=(aD+aB&255)*9
aE=base.I32_rotl(H+aC,int32(7))*5
aF=int32(*_u8(a,uint32(G)))
if aF!=0{G=G+1
aB=aF
aC=aE
aD=H
goto n
}
I=aE
J=H
i:K=0
aG=J*9
aH=5
L=base.I32_rotl(I+aG,int32(7))*aH
N=L^aG+base.I32_rotl(L,int32(14))
O=N^L+base.I32_rotl(N,int32(26))
aI=O^N+base.I32_rotl(O,aH)
bE=Fn15170(m,k,j,b,K,aI^O+base.I32_rotl(aI,int32(24)),s+12)
a=m.M
bF= *_i32(a,uint32(s)+12)
if bF==K{d=K
goto c
}
bG= *_i32(a,uint32(bE)+16)
d=bG
c:m.G0=s+16
if d!=0{c=d
goto a
}
h:aJ= *_i32(a,uint32(l1)+48)
if aJ==0{goto b
}
l= *_i32(a,uint32(aJ)+40)
if l==0{goto b
}
u= *_i32(a,uint32(l2)+8)
v=0
bH=m.G0
w=bH-16
m.G0=w
if l==v{e=v
goto d
}
if u==0{e=v
goto d
}
bI= *_i32(a,uint32(l)+4)
if bI==0{e=v
goto d
}
aK= *_i32(a,uint32(l)+16)
aL=base.I32_rotl(aK,int32(15))
aM=aK^15104
aN=int32(*_u8(a,uint32(u)))
if aN!=0{goto o
}
aT=aL
aU=aM
p:x=aU*9
R=base.I32_rotl(aT+x,int32(7))*5
if b==0{U=R
V=x
goto j
}
aV=int32(*_u8(a,uint32(b)))
if aV==0{U=R
V=x
goto j
}
S=b+1
aW=aV
aX=R
aY=x
q:T=(aY+aW&255)*9
aZ=base.I32_rotl(T+aX,int32(7))*5
a0=int32(*_u8(a,uint32(S)))
if a0!=0{S=S+1
aW=a0
aX=aZ
aY=T
goto q
}
U=aZ
V=T
j:W=0
a1=V*9
a2=5
X=base.I32_rotl(U+a1,int32(7))*a2
Y=X^a1+base.I32_rotl(X,int32(14))
Z=Y^X+base.I32_rotl(Y,int32(26))
a3=Z^Y+base.I32_rotl(Z,a2)
bJ=Fn15170(m,l,u,b,W,a3^Z+base.I32_rotl(a3,int32(24)),w+12)
a=m.M
bK= *_i32(a,uint32(w)+12)
if bK==W{e=W
goto d
}
bL= *_i32(a,uint32(bJ)+16)
e=bL
d:m.G0=w+16
if e==0{goto b
}
*_i32(a,uint32(l3))=1
c=e
a:m.G0=i+16
return c
b:a4= *_i32(a,uint32(l1)+44)
if a4==0{goto k
}
n= *_i32(a,uint32(a4)+40)
if n==0{goto k
}
y= *_i32(a,uint32(l2)+8)
o=0
bM=m.G0
z=bM-16
m.G0=z
if n==o{f=o
goto e
}
if y==0{f=o
goto e
}
bN= *_i32(a,uint32(n)+4)
if bN==0{f=o
goto e
}
a5= *_i32(a,uint32(n)+16)
a6=base.I32_rotl(a5,int32(15))
a7=a5^15104
a8=int32(*_u8(a,uint32(y)))
if a8!=0{goto r
}
be=a6
bf=a7
s:bg=bf*9
ac=0
bh=bg*9
bi=5
ad=base.I32_rotl(base.I32_rotl(be+bg,int32(7))*5+bh,int32(7))*bi
ae=ad^bh+base.I32_rotl(ad,int32(14))
af=ae^ad+base.I32_rotl(ae,int32(26))
bj=af^ae+base.I32_rotl(af,bi)
bO=Fn15170(m,n,y,o,ac,bj^af+base.I32_rotl(bj,int32(24)),z+12)
a=m.M
bP= *_i32(a,uint32(z)+12)
if bP==ac{f=ac
goto e
}
bQ= *_i32(a,uint32(bO)+16)
f=bQ
e:m.G0=z+16
if f!=0{c=f
goto a
}
k:bk= *_i32(a,uint32(l1)+48)
if bk==0{goto g
}
p= *_i32(a,uint32(bk)+40)
if p==0{goto g
}
A= *_i32(a,uint32(l2)+8)
q=0
bR=m.G0
B=bR-16
m.G0=B
if p==q{g=q
goto f
}
if A==0{g=q
goto f
}
bS= *_i32(a,uint32(p)+4)
if bS==0{g=q
goto f
}
bl= *_i32(a,uint32(p)+16)
bm=base.I32_rotl(bl,int32(15))
bn=bl^15104
bo=int32(*_u8(a,uint32(A)))
if bo!=0{goto t
}
bu=bm
bv=bn
u:bw=bv*9
ai=0
bx=bw*9
by=5
aj=base.I32_rotl(base.I32_rotl(bu+bw,int32(7))*5+bx,int32(7))*by
ak=aj^bx+base.I32_rotl(aj,int32(14))
al=ak^aj+base.I32_rotl(ak,int32(26))
bz=al^ak+base.I32_rotl(al,by)
bT=Fn15170(m,p,A,q,ai,bz^al+base.I32_rotl(bz,int32(24)),B+12)
a=m.M
bU= *_i32(a,uint32(B)+12)
if bU==ai{g=ai
goto f
}
bV= *_i32(a,uint32(bT)+16)
g=bV
f:m.G0=B+16
if g==0{goto g
}
*_i32(a,uint32(l3))=1
c=g
goto a
l:D=j+1
at=as
au=aq
av=ar
v:E=(av+at&255)*9
aw=base.I32_rotl(E+au,int32(7))*5
ax=int32(*_u8(a,uint32(D)))
if ax!=0{D=D+1
at=ax
au=aw
av=E
goto v
}
ay=aw
az=E
goto m
o:P=u+1
aO=aN
aP=aL
aQ=aM
w:Q=(aQ+aO&255)*9
aR=base.I32_rotl(Q+aP,int32(7))*5
aS=int32(*_u8(a,uint32(P)))
if aS!=0{P=P+1
aO=aS
aP=aR
aQ=Q
goto w
}
aT=aR
aU=Q
goto p
r:aa=y+1
a9=a8
ba=a6
bb=a7
x:ab=(bb+a9&255)*9
bc=base.I32_rotl(ab+ba,int32(7))*5
bd=int32(*_u8(a,uint32(aa)))
if bd!=0{aa=aa+1
a9=bd
ba=bc
bb=ab
goto x
}
be=bc
bf=ab
goto s
g:bA= *_i32(a,uint32(l2)+8)
*_i64(a,uint32(i)+4)=0
*_i32(a,uint32(i))=bA
C=0
bW=Fn15486(m,l0,l2,534,2,bA,C,C,C,9734912,i)
a=m.M
bX=m.ExcPending
if bX!=0{goto y
}
c=C
goto a
t:ag=A+1
bp=bo
bq=bm
br=bn
z:ah=(br+bp&255)*9
bs=base.I32_rotl(ah+bq,int32(7))*5
bt=int32(*_u8(a,uint32(ag)))
if bt!=0{ag=ag+1
bp=bt
bq=bs
br=ah
goto z
}
bu=bs
bv=ah
goto u
y:return 0
}
func Fn15547(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,r,b,s,e,t,u,v,f,w,x,g,y,h int32
var z,i,A,B,C,j,D,E,F,G,H,I,k,l,n,d int32
var J int32
var c int64
_=B
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
r= *(*int32)(unsafe.Add(a,_consts[164]))
b=m.T0[r].(func(*base.Module,int32)int32)(m,36)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b!=0{goto e
}
n=0
f:d=n
b:J=m.G0
m.G0=J+32
return d
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e: *_i32(a,uint32(b)+32)=0
c=0
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
e=Fn15070(m,6000)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+16)=e
if e==0{goto g
}
if l0==0{goto c
}
f=b+12
w=Fn15118(m,l0,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto c
}
g= *_i32(a,uint32(b)+20)
if g!=0{goto h
}
i:h= *_i32(a,uint32(f))
if h!=0{goto j
}
k:i= *_i32(a,uint32(b)+8)
if i!=0{goto l
}
m:j= *_i32(a,uint32(b)+16)
if j!=0{goto n
}
o:E= *(*int32)(unsafe.Add(a,_consts[24]))
m.T0[E].(func(*base.Module,int32))(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=0
goto b
g:u= *(*int32)(unsafe.Add(a,_consts[24]))
m.T0[u].(func(*base.Module,int32))(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=0
goto b
c:G= *_i32(a,uint32(b)+12)
if G!=0{goto p
}
k=0
q:l=0
*_i32(a,uint32(b)+8)=l
*_i32(a,uint32(b)+20)=k
*_i32(a,uint32(b)+32)=l
*_i32(a,uint32(b)+24)= -1
*_i64(a,uint32(b))=0
n=b
goto f
h:Fn15073(m,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+20)=0
goto i
j:Fn15129(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto k
l:A= *_i32(a,uint32(b))
B=m.T0[i].(func(*base.Module,int32)int32)(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto m
n:Fn15073(m,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+16)=0
goto o
p:H=Fn15070(m,6000)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=H
goto q
}
func Fn15747(m*base.Module,l0 int32)int32{a:=m.M
var n,o,p,c,q,k,i,r,s,l,t,d,u,v,b,w int32
var e,x,j,y,f,z,g,A int32
var h int64
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
c= *_i32(a,uint32(l0)+48)
q= *_i32(a,uint32(l0)+52)
if c<=q{goto d
}
e:v= *(*int32)(unsafe.Add(a,_consts[164]))
b=m.T0[v].(func(*base.Module,int32)int32)(m,44)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b==0{goto f
}
*_i32(a,uint32(b)+40)=0
h=0
*_i64(a,uint32(b)+32)=h
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=h
*_i64(a,uint32(b))=3
j= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(b)+16)=j
*_i32(a,uint32(l0)+52)=j+1
y= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(y+j<<2))=b
g=b
b:A=m.G0
m.G0=A+32
return g
c:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l0)+12)=2
f=0
Fn15147(m,f,f,f,14,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=0
goto b
d:if c<=0{goto h
}
if 536870911<uint32(c){goto g
}
k=1
i=int32(uint32(c+k)>>(uint(k)%32))+c
i:r= *_i32(a,uint32(l0)+56)
s= *(*int32)(unsafe.Add(a,_consts[165]))
l=m.T0[s].(func(*base.Module,int32,int32)int32)(m,r,i<<2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if l==0{goto j
}
*_i32(a,uint32(l0)+48)=i
*_i32(a,uint32(l0)+56)=l
goto e
h:i=4
goto i
a:return 0
j: *_i32(a,uint32(l0)+12)=2
d=0
Fn15147(m,d,d,d,14,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
goto b
f: *_i32(a,uint32(l0)+12)=2
e=0
Fn15147(m,e,e,e,14,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
goto b
}
func Fn15945(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,c,j,o,p,q,r,s,k,t,b,d,g,e,l,n int32
var h,u,i,v,w int32
f=0
c=l1
f:if c==0{b=f
goto a
}
j= *_i32(a,uint32(c))
if j!=26{goto g
}
k= *_i32(a,uint32(c)+12)
if k!=0{c=k
goto f
}
b=f
a:d=l1
h:g=0
if d==g{i=g
goto c
}
e= *_i32(a,uint32(d))
if e!=26{goto i
}
n= *_i32(a,uint32(d)+12)
if n!=0{d=n
goto h
}
i=g
c:v=Fn15900(m,l0,b,i)
a=m.M
w=m.ExcPending
if w!=0{goto j
}
return v
k:b=9151943
goto a
d:t= *_i32(a,uint32(c)+16)
b=t
goto a
l:if j!=2000{b=f
goto a
}
goto d
g:switch j-1{case 0:goto k
case 1,2,5,6,7,8,9,10,11,12,18,19,20:b=f
goto a
case 3,4:goto m
case 13:goto n
case 14:goto o
case 15:goto p
case 16,21,22,23:case 17:goto d
default:goto l
}
s= *_i32(a,uint32(c)+20)
b=s
goto a
m:r= *_i32(a,uint32(c)+112)
b=r
goto a
p:q= *_i32(a,uint32(c)+52)
b=q
goto a
o:p= *_i32(a,uint32(c)+56)
b=p
goto a
n:o= *_i32(a,uint32(c)+52)
b=o
goto a
b:u= *_i32(a,uint32(d+h))
i=u
goto c
e:if e!=2000{i=g
goto c
}
h=12
goto b
q:h=16
goto b
r:h=8
goto b
i:if 24<uint32(e){goto e
}
l=int32(1)<<(uint(e)%32)
if l&114738!=0{goto r
}
if l&29491200!=0{goto q
}
if e!=18{goto e
}
h=4
goto b
j:return 0
}
func Fn16736(m*base.Module,l0 int32)int32{a:=m.M
var b,l,u,d,n,v,e,o,w,f,p,x,g,q,y,h int32
var r,z,i,s,A,j,t,B,k,C,D,E,c int32
b=1
l=l0+2459
u=int32(*_u8(a,uint32(l)))
d=u+b
*_u8(a,uint32(l))=uint8(d)
if d&255==d{c=b
goto a
}
n=l0+2458
v=int32(*_u8(a,uint32(n)))
e=v+1
*_u8(a,uint32(n))=uint8(e)
if e&255==e{c=b
goto a
}
o=l0+2457
w=int32(*_u8(a,uint32(o)))
f=w+1
*_u8(a,uint32(o))=uint8(f)
if f&255==f{c=b
goto a
}
p=l0+2456
x=int32(*_u8(a,uint32(p)))
g=x+1
*_u8(a,uint32(p))=uint8(g)
if g&255==g{c=b
goto a
}
q=l0+2455
y=int32(*_u8(a,uint32(q)))
h=y+1
*_u8(a,uint32(q))=uint8(h)
if h&255==h{c=b
goto a
}
r=l0+2454
z=int32(*_u8(a,uint32(r)))
i=z+1
*_u8(a,uint32(r))=uint8(i)
if i&255==i{c=b
goto a
}
s=l0+2453
A=int32(*_u8(a,uint32(s)))
j=A+1
*_u8(a,uint32(s))=uint8(j)
if j&255==j{c=b
goto a
}
t=l0+2452
B=int32(*_u8(a,uint32(t)))
k=B+1
*_u8(a,uint32(t))=uint8(k)
if k&255==k{c=b
goto a
}
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
Fn17929(m,9125522,2075,8636465)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
Fn16699(m,l0,80,327)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
c=0
a:return c
b:return 0
}
func Fn16792(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,o,f,k,p,q,r,s,t,u,l,v,w,g,i,d int32
var e,x,y,z,A,B,C,D,E,F,G,H,I,J,K,L int32
var b,c,N,O,n,P,h int32
j=0
o=m.G0
f=o-16
m.G0=f
k= *_i32(a,uint32(l0)+2092)
*_i32(a,uint32(f)+4)=j
p= *_i32(a,uint32(l0)+2284)
if p==j{g=k
goto c
}
q=Fn16417(m,l0,f+4,f+10)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=1{goto f
}
s= *_i32(a,uint32(l0)+2396)
switch s{case 0:goto g
case 1:goto h
default:g=k
}
c:if g!=0{i=g
goto e
}
h=2
d:m.G0=f+16
return h
b:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9121362,c,8935515)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
n=0
Fn16899(m,l0,80,786691,n,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
h=b
goto d
e:d=0
e=121
x=Fn18870(m,l1,0,2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{b=d
c=e
goto b
}
z=Fn18859(m,l1,2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{b=d
c=e
goto b
}
B=Fn18859(m,l1,2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{b=d
c=e
goto b
}
D=Fn18870(m,l1,0,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{b=d
c=e
goto b
}
F=Fn37997(m,i)
a=m.M
G=Fn18873(m,l1,i,F,2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{b=d
c=e
goto b
}
I=Fn18860(m,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{b=d
c=e
goto b
}
K=Fn18860(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{b=d
c=e
goto b
}
h=1
goto d
a:return 0
f:b=2
c=93
goto b
i:l= *_i32(a,uint32(l0)+2292)
if l!=0{i=l
goto e
}
v= *_i32(a,uint32(f)+4)
w= *_i32(a,uint32(v)+4)
g=w
goto c
h:u= *_i32(a,uint32(l0)+2092)
g=u
goto c
g:t= *_i32(a,uint32(l0)+2288)
if t!=1{goto i
}
h=2
goto d
}
func Fn16807(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,b,i,p,q,r,s,t,j,u,e,h,v,w,x,y int32
var z,A,k,B,C,D,l,E,F,G,H,c,d,I,J,n int32
var K,f int32
var g,L int64
o=m.G0
b=o-16
m.G0=b
i=Fn16940(m,l0,b+12,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if i!=0{goto f
}
q= *_i32(a,uint32(b)+8)
if q<772{goto g
}
if l2!=128{goto c
}
r= *_i32(a,uint32(l0)+60)
if r!=0{goto c
}
s= *_i32(a,uint32(l0)+2284)
if s==0{goto c
}
t= *_i32(a,uint32(l0)+2436)
if t!=0{goto c
}
j=Fn16749(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if uint32(j)<2{f=j
goto d
}
c:e=786691
h=739
v=Fn18870(m,l1,43,2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{c=h
d=e
goto b
}
x=Fn18859(m,l1,2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{c=h
d=e
goto b
}
z=Fn18859(m,l1,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{c=h
d=e
goto b
}
k= *_i32(a,uint32(b)+8)
B= *_i32(a,uint32(b)+12)
if k<B{goto e
}
g=base.I64_extend_i32_s(k)
h:C=Fn18870(m,l1,g,2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto i
}
c=745
d=e
b:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9121362,c,8564249)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=0
Fn16899(m,l0,80,d,n,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f=0
d:m.G0=b+16
return f
a:return 0
f:c=722
d=i
goto b
g:f=2
goto d
e:l=750
E=Fn18860(m,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{c=l
d=e
goto b
}
G=Fn18860(m,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{c=l
d=e
goto b
}
f=1
goto d
i:L=int64(*_i32(a,uint32(b)+12))
if base.B2i32(g<=L)==0{g=g-1
goto h
}
goto e
goto e
}
func Fn17067(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,w,c,x,h,y,z,e,i,j,A,k,B,C,D,E int32
var l,n,F,g,d,o,G,H,I,p,q,J,r,K,L,N int32
var O,s,t,P,u,Q,R,v,b int32
f=0
w=m.G0
c=w-16
m.G0=c
if l1==f{goto d
}
x=int32(*_u8(a,uint32(l1)+5))
if x&1==0{e=f
goto c
}
h=1
y=Fn17210(m,l0,9510599,h)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y==1{e=h
goto c
}
b= -1
a:m.G0=c+16
return b
d:b=f
goto a
c:i= *_i32(a,uint32(l1))
if i!=0{goto e
}
u=2
Q=Fn17210(m,l0,9432390,u)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if Q!=2{goto f
}
v=e|u
g:b=v
goto a
b:return 0
e:if i<=0{b=e
goto a
}
j=c+14
A= *_i32(a,uint32(l1)+8)
k=int32(*_u8(a,uint32(A)))
B=int32(*_u8(a,uint32(k&15)+uint32(_consts[166])))
*_u8(a,uint32(j)+1)=uint8(B)
C=int32(*_u8(a,uint32(int32(uint32(k)>>4))+uint32(_consts[166])))
*_u8(a,uint32(j))=uint8(C)
D=Fn17210(m,l0,c+14,2)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D!=2{goto h
}
l=2
n=e|l
F= *_i32(a,uint32(l1))
if F<l{b=n
goto a
}
g=n
d=1
i:o=35
G=base.I32_div_u_s(d,o)
if d==G*o{goto j
}
p=g
k:q=c+14
J= *_i32(a,uint32(l1)+8)
r=int32(*_u8(a,uint32(J+d)))
K=int32(*_u8(a,uint32(r&15)+uint32(_consts[166])))
*_u8(a,uint32(q)+1)=uint8(K)
L=int32(*_u8(a,uint32(int32(uint32(r)>>4))+uint32(_consts[166])))
*_u8(a,uint32(q))=uint8(L)
N=Fn17210(m,l0,c+14,2)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N!=2{goto l
}
s=p+2
t=d+1
P= *_i32(a,uint32(l1))
if t<P{g=s
d=t
goto i
}
b=s
goto a
h:b= -1
goto a
j:H=Fn17210(m,l0,9774521,2)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H==2{p=g+2
goto k
}
b= -1
goto a
l:b= -1
goto a
f:v= -1
goto g
}
func Fn17180(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,A,B,h,i,e,j,r,C,D,c,k,s,p,l,q int32
var n,d,f,o,t,E,u,v,F,G,H,I,g,J,w,K int32
var L,N,x,y,z int32
b= *_i32(a,uint32(l0)+40)
A= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=A& -16
B= *_i32(a,uint32(b)+12)
h=l1
i=B
e=0
j=l2-1
b:if 0<i{goto c
}
G= *_i32(a,uint32(l0)+44)
H= *_i32(a,uint32(b)+8)
I= *_i32(a,uint32(b))
g=Fn17207(m,G,H,I)
a=m.M
J=m.ExcPending
if J!=0{goto d
}
if g<=0{goto e
}
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=g
i=g
goto b
f:return z
c:if j<=0{goto g
}
C= *_i32(a,uint32(b)+8)
D= *_i32(a,uint32(b)+16)
c=1
h:k=h+c
s=1
p=int32(*_u8(a,uint32(c+(C+D)-s)))
*_u8(a,uint32(k-s))=uint8(p)
l= *_i32(a,uint32(b)+12)
q=base.B2i32(p==10)
if p==10{n=l
d=c
f=k
o=q
goto a
}
if l<=c{n=l
d=c
f=k
o=q
goto a
}
if c<j{c=c+1
goto h
}
n=l
d=c
f=k
o=q
a:t=n-d
*_i32(a,uint32(b)+12)=t
E= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=E+d
u=d+e
if o==0{goto i
}
j:F=0
*_u8(a,uint32(f))=uint8(F)
return u
g:r=0
n=i
d=r
f=h
o=r
goto a
i:v=j-d
if v!=0{h=f
i=t
e=u
j=v
goto b
}
goto j
d:return 0
e:w= *_i32(a,uint32(l0)+44)
K= *_i32(a,uint32(w)+32)
*_i32(a,uint32(l0)+32)=K
L= *_i32(a,uint32(l0)+28)
N= *_i32(a,uint32(w)+28)
*_i32(a,uint32(l0)+28)=L|N&15
x=0
*_u8(a,uint32(h))=uint8(x)
if x<e{goto k
}
y=g
l:if g<0{goto m
}
z=e
n:goto f
k:y=e
goto l
m:z=y
goto n
}
func Fn17205(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,r,s,h,i,t,u,j,v,c,k,l,w,x,y,z int32
var d,A,B,n,e,C,f,o,p,D,E,F,G,g,b,H int32
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
m.G0=s-32
if l0==0{goto e
}
h= *_i32(a,uint32(l0)+4)
if h!=0{goto f
}
g:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9133859,681,8785758)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j=0
Fn17930(m,32,121,j,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b= -2
b:H=m.G0
m.G0=H+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:b= -1
goto b
h:c= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l0)+8)
if k==0{goto i
}
if c==0{goto j
}
k:l=0
w=m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,6,l3,l,l1,l2,1,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=w
l:if d<=0{g=d
goto c
}
A= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(A)+32)
n=B
m:e=m.T0[n].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(l0)+8)
if o==0{goto n
}
if f==0{goto o
}
p:p=0
D=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,134,l3,p,l1,l2,e,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=D
goto b
f:i= *_i32(a,uint32(h)+32)
if i!=0{goto h
}
goto g
a:return 0
c:b=g
goto b
j:y=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,6,l3,l1,l2,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=y
goto l
i:if c!=0{goto k
}
n=i
goto m
o:F=m.T0[o].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,134,l3,l1,l2,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g=F
goto c
n:if f!=0{goto p
}
g=e
goto c
}
func Fn17250(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,g,h,p,i,q,r,e,s,f,t,u,v,j,w int32
var x,y,z,A,k,B,C,l,D,c,E,F,G,H,n,I int32
var J,d int32
_,_=F,I
o=m.G0
b=o-16
m.G0=b
g=98
h=Fn37989(m,l1,g)
a=m.M
p=int32(*_u8(a,uint32(h)))
if p==g{goto c
}
i=0
d:if l0==0{goto e
}
f=Fn18839(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if f==0{goto f
}
c=Fn17197(m,24127332)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if c==0{goto g
}
H= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=H& -1
if i!=0{goto h
}
n=17
i:I=Fn17205(m,c,106,n,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=c
b:m.G0=b+16
return d
c:i=h
goto d
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9131851,67,8943183)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=0
Fn17930(m,15,786690,e,e)
a=m.M
s=m.ExcPending
if s==0{d=e
goto b
}
a:return 0
f:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9131851,73,8943183)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+4)=l1
j=0
w= *(*int32)(unsafe.Add(a,_consts[112]))
Fn17930(m,2,w,9523255,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[112]))
Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y&-17==44{goto j
}
Fn17929(m,9131851,83,8943183)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l=0
Fn17930(m,32,524290,l,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=j
goto b
j:Fn17929(m,9131851,81,8943183)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k=0
Fn17930(m,32,128,k,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=j
goto b
g:F=Fn37923(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=0
goto b
h:n=1
goto i
}
func Fn17376(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,g,f,b,o,h,c,d,p,q,r,s,t,u,v,w int32
var x,y,z,A,B,C,D,E,F,G,H,I,i,e int32
var j,k,l int64
n= *_i32(a,uint32(l1))
if base.B2i32(n==1)==0{e=0
goto b
}
g= *_i32(a,uint32(l0))
if g!=0{e=g
goto b
}
f=0
b=Fn18826(m,76,9121342,231)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{e=f
goto b
}
h=0
*_i32(a,uint32(b)+68)=h
*_i32(a,uint32(b)+16)=h
j=0
*_i64(a,uint32(b)+8)=j
*_i64(a,uint32(b))=j
c=b+20
*_i32(a,uint32(c)+16)=0
k=0
*_i64(a,uint32(c)+8)=k
*_i64(a,uint32(c))=k
d=b+40
*_i32(a,uint32(d)+16)=0
l=0
*_i64(a,uint32(d)+8)=l
*_i64(a,uint32(d))=l
*_i32(a,uint32(b)+72)=1
*_i64(a,uint32(b)+60)=0
p=Fn17374(m,b,l2,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto d
}
w= *_i32(a,uint32(l1))
if base.B2i32(w==1)==0{goto e
}
C= *_i32(a,uint32(l0))
if C!=0{goto f
}
*_i32(a,uint32(l0))=b
i=b
g:e=i
b:return e
a:return 0
d:Fn17305(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17305(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17305(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u8(a,uint32(b)+72))
if u&1==0{e=f
goto b
}
Fn18829(m,b,9121342,257)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
e:Fn17305(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17305(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17305(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=int32(*_u8(a,uint32(b)+72))
if A&1==0{e=f
goto b
}
Fn18829(m,b,9121342,257)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
f:Fn17305(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17305(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17305(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=int32(*_u8(a,uint32(b)+72))
if G&1!=0{goto h
}
c:I= *_i32(a,uint32(l0))
i=I
goto g
h:Fn18829(m,b,9121342,257)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto c
goto c
}
func Fn17402(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,p,i,j,q,r,k,s,l,t,e,u,b,v,f,g int32
var w,x,y,z,c,h,n,o int32
d= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(d){goto a
}
p= *_i32(a,uint32(l0)+8)
if uint32(l1)<=uint32(p){goto e
}
if 1610612733<=uint32(l1){goto f
}
l=3
t=base.I32_div_u_s(l1+l,l)
e=t<<2
u=int32(*_u8(a,uint32(l0)+12))
if u&1!=0{goto g
}
x= *_i32(a,uint32(l0)+4)
y=Fn18828(m,x,e,9124351,95)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
c=y
c:if c!=0{h=c
goto d
}
return 0
a: *_i32(a,uint32(l0))=l1
return l1
e:i= *_i32(a,uint32(l0)+4)
if i==0{goto a
}
j=l1-d
if j==0{goto a
}
base.MemoryFill(m,d+i,int32(0),j)
*_i32(a,uint32(l0))=l1
return l1
f:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
Fn17929(m,9124351,88,8434336)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
k=0
Fn17930(m,7,524550,k,k)
a=m.M
s=m.ExcPending
if s==0{return 0
}
b:return 0
d: *_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0)+4)=h
n= *_i32(a,uint32(l0))
o=l1-n
if o==0{goto a
}
base.MemoryFill(m,h+n,int32(0),o)
goto a
g:b=Fn18826(m,e,9124351,60)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
f= *_i32(a,uint32(l0)+4)
if f==0{c=b
goto c
}
if b==0{c=b
goto c
}
g= *_i32(a,uint32(l0))
if g!=0{goto h
}
i:Fn18836(m,f,g,9124351,64)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
h=b
goto d
h:base.MemoryCopy(m,b,f,g)
goto i
}
func Fn17604(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,h,c,f,i,b,j,k,l,g,n,o,p,q,r,s int32
var e int32
d=0
h=m.G0
c=h-16
m.G0=c
if l0==d{e=d
goto c
}
f=Fn37980(m,l0,c+12,10)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *_i32(a,uint32(c)+12)
if b==0{goto d
}
j=int32(*_u8(a,uint32(b)))
if j==0{goto d
}
if uint32(l0+l1)<uint32(b){e=d
goto c
}
d:if f<0{goto f
}
*_i32(a,uint32(l2))=f
if b==0{goto e
}
if l0-b==0-l1{goto e
}
o=int32(*_u8(a,uint32(b)))
switch o-65{case 0:goto g
default:case 2:goto h
case 15:goto i
case 20:goto j
}
Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9126126,394,8855412)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(c))=r
Fn17930(m,13,186,9135879,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=d
c:m.G0=c+16
return e
a:return 0
f:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9126126,365,8855412)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
g=0
Fn17930(m,13,187,g,g)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=d
goto c
b:e=1
goto c
e: *_i32(a,uint32(l3))=128
goto b
h: *_i32(a,uint32(l3))=128
goto b
i: *_i32(a,uint32(l3))=192
goto b
g: *_i32(a,uint32(l3))=64
goto b
j: *_i32(a,uint32(l3))=0
goto b
}
func Fn17609(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,j,d,k,l,n,f,g,o,p,q,c,b,r,i,s int32
var t,u,v,w,x,y,z,A,B,C,e int32
h=0
j=m.G0
d=j-16
m.G0=d
k=Fn19032(m,28160872,11124)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{e=h
goto b
}
n= *(*int32)(unsafe.Add(a,_consts[167]))
if n==0{e=h
goto b
}
f= *(*int32)(unsafe.Add(a,_consts[168]))
if f==0{goto f
}
p=Fn19434(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=p
g: *_i32(a,uint32(d)+12)=c
if c==0{goto c
}
b=Fn18827(m,24,9132328,318)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b))=l0
i=Fn18840(m,l1,9132328,322)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=i
if i==0{goto d
}
t=Fn19448(m,c,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto d
}
v= *_i32(a,uint32(d+12))
*(*int32)(unsafe.Add(a,_consts[168]))=v
w= *(*int32)(unsafe.Add(a,_consts[169]))
Fn19025(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn19439(m,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=b
b:m.G0=d+16
return e
a:return 0
f:g=Fn19435(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g!=0{goto h
}
i:c=g
goto g
h: *_i32(a,uint32(g)+24)=11126
goto i
e:Fn19439(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=0
goto b
d:z= *_i32(a,uint32(b)+4)
Fn18829(m,z,9132328,341)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn18829(m,b,9132328,342)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto e
c:goto e
}
func Fn18707(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var e,o,b,f,g,d,c,p,q,r,s,t,u,v,w,x int32
var y,z,A,B,C,D,h,E,i,F,G,H,I,j,J,k int32
var K,L,N,l,O,P,n int32
e=0
o=m.G0
b=o-32
m.G0=b
f=Fn37997(m,l5)
a=m.M
g=Fn37997(m,l8)
a=m.M
d=f+(l2+l4+l7+l10)+g+9
*_i32(a,uint32(b)+28)=d
c=Fn18826(m,d,9127827,366)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{goto c
}
q=Fn18862(m,b,c,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
s=Fn18870(m,b,base.I64_extend_i32_u(l2),2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
u=Fn18872(m,b,24243809,7)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto b
}
w=Fn18872(m,b,l5,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto b
}
y=Fn18872(m,b,l6,l7)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto b
}
A=Fn18872(m,b,l8,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto b
}
C=Fn18872(m,b,l9,l10)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto b
}
h=b+28
if h==0{goto d
}
E= *_i32(a,uint32(b)+12)
*_i32(a,uint32(h))=E
i=1
e:if i==0{goto b
}
F=Fn18868(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto f
}
b:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9127827,380,9007631)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
j=0
Fn17930(m,57,106,j,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
l=e
g:Fn18876(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn18829(m,c,9127827,388)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
n=l
h:m.G0=b+32
return n
a:return 0
c:n=e
goto h
f:k=0
K= *_i32(a,uint32(b)+28)
L=Fn18705(m,l0,l1,l2,2,k,k,l3,l4,c,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l=L
goto g
d:i=0
goto e
}
func Fn18813(m*base.Module){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I int32
_,_,_,_,_=d,h,j,o,q
Fn18473(m,24267620)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
Fn18473(m,24267732)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn19044(m,9384796,32769,9385462)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18473(m,24267844)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn18473(m,24236220)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn19044(m,9419174,32769,9420218)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn19044(m,9412728,32769,9420176)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn18473(m,24267956)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn18473(m,24268068)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn19044(m,9008806,32769,9429188)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn19044(m,9429130,32769,9429188)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn18473(m,24236332)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18473(m,24236444)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn18473(m,24236780)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn18473(m,24236892)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn18473(m,24236556)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn18473(m,24236668)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn18473(m,24268180)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn18473(m,24343928)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn18473(m,24268292)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn18473(m,24268404)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18473(m,24237004)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn18473(m,24237116)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18473(m,24237228)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn18473(m,24237340)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn18473(m,24237452)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn18473(m,24237564)
a=m.M
H=m.ExcPending
if H==0{I=1
*(*uint8)(unsafe.Add(a,_consts[170]))=uint8(I)
return
}
a:return
}
func Fn19192(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,c,b,o,p,q,f,r,s,t,u,v,g,w,h,d int32
var x,y,z,i,A,B,C,D,E,j,F,G,H,k,I,J int32
var K,L,l,N,O,P,e int32
_,_=t,O
n=m.G0
c=n+ -64
m.G0=c
b=Fn17197(m,24170012)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{goto d
}
s= *_i32(a,uint32(l1))
t=Fn19064(m,c,50,s,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l2==0{goto e
}
v= *_i32(a,uint32(l2))
g=v
f:if l2==0{goto g
}
w= *_i32(a,uint32(l2)+4)
h=w
h:d=Fn18003(m,g,c,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if d==0{goto i
}
B=Fn17205(m,b,111,0,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<=0{goto j
}
Fn17981(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
k= *_i32(a,uint32(l0))
if k==0{goto k
}
I=Fn17220(m,k,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{e=1
goto c
}
Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9122206,127,8464398)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
l=0
Fn17930(m,33,524320,l,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:O=Fn17198(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=0
c:m.G0=c- -64
return e
a:return 0
d:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9122206,104,8464398)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn17930(m,33,524320,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
e:g=0
goto f
g:h=0
goto h
i:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9122206,114,8464398)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=0
Fn17930(m,33,109,i,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
j:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9122206,119,8464398)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=0
Fn17930(m,33,524320,j,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17981(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
k: *_i32(a,uint32(l0))=b
e=1
goto c
}
func Fn19511(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,u,v,w,l,x,b,y,z,A,B,n,o,i,c,e int32
var C,D,E,d,p,F,G,H,j,q,I,J,K,f,r,L int32
var s,N,O,k,P,g,Q,R,S,t,T int32
_=z
h=Fn17250(m,l1,8685424)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h==0{goto d
}
b=Fn19112(m,h,9844351,l2,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn17198(m,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b!=0{goto e
}
Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9131829,256,8430460)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
t=0
Fn17930(m,11,524297,t,t)
a=m.M
T=m.ExcPending
if T==0{return 0
}
a:return 0
d:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9131829,250,8430460)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
l=0
Fn17930(m,11,524320,l,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
e:if b==0{goto f
}
B= *_i32(a,uint32(b))
n=B
g:if 0<n{goto h
}
i:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9131829,277,8430460)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
k=0
Fn17930(m,11,136,k,k)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
g=k
b:Fn19451(m,b,11963)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return g
f:n= -1
goto g
h:o=0
i=o
c=o
j:e=0
if b==e{d=e
goto c
}
if c<0{d=e
goto c
}
C= *_i32(a,uint32(b))
if C<=c{d=e
goto c
}
D= *_i32(a,uint32(b)+4)
E= *_i32(a,uint32(D+c<<2))
d=E
c:p= *_i32(a,uint32(d))
if p!=0{goto k
}
j=i
l:q= *_i32(a,uint32(d)+4)
if q!=0{goto m
}
f=j
n:r=c+1
if b==0{goto o
}
L= *_i32(a,uint32(b))
s=L
p:if r<s{i=f
c=r
goto j
}
if f!=0{g=f
goto b
}
goto i
k:F= *_i32(a,uint32(l0)+16)
G=Fn19857(m,F,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{j=i+1
goto l
}
g=0
goto b
m:I= *_i32(a,uint32(l0)+16)
J=Fn19859(m,I,q)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{f=j+1
goto n
}
g=0
goto b
o:s= -1
goto p
}
func Fn19704(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,e,b,p,q,i,d,f,r,s,t,c,j,u,v,w int32
var x,y,z,k,A,l,B,C,D,E,n,F,G,H,h,I int32
var J,K,L,N,O,g int32
o=m.G0
e=o-16
m.G0=e
b=Fn17099(m,24357072)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b!=0{goto e
}
Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9123080,64,9206508)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
h=0
Fn17930(m,34,524301,h,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
g=h
c:m.G0=e+16
return g
b:Fn17094(m,b,24357072)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
g=0
goto c
f:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9123080,76,9206508)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(c)+4)
*_i32(a,uint32(e))=L
Fn17930(m,34,106,8635152,e)
a=m.M
N=m.ExcPending
if N==0{goto b
}
a:return 0
e:if l2==0{goto g
}
q= *_i32(a,uint32(l2))
i=q
h:if 0<i{goto i
}
j:B= *_i32(a,uint32(b)+4)
if B!=0{g=b
goto c
}
C= *_i32(a,uint32(b))
if C!=0{g=b
goto c
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9123080,83,9206508)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=0
Fn17930(m,34,151,n,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
g:i= -1
goto h
i:d=0
k:f=0
if l2==f{c=f
goto d
}
if d<0{c=f
goto d
}
r= *_i32(a,uint32(l2))
if r<=d{c=f
goto d
}
s= *_i32(a,uint32(l2)+4)
t= *_i32(a,uint32(s+d<<2))
c=t
d:j= *_i32(a,uint32(c)+4)
u=Fn37990(m,j,8420542)
a=m.M
if u==0{goto l
}
x=Fn37990(m,j,8852021)
a=m.M
if x!=0{goto f
}
y=Fn19789(m,c,b+4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto b
}
m:k=d+1
if l2==0{goto n
}
A= *_i32(a,uint32(l2))
l=A
o:if k<l{d=k
goto k
}
goto j
l:v=Fn19789(m,c,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto m
}
goto b
n:l= -1
goto o
}
func Fn19854(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,c,u,i,d,f,v,w,x,e,y,j,z,k int32
var b,A,l,B,C,D,E,F,n,G,H,I,J,K,L,g int32
var N,o,p,O,P,q,h,Q int32
r=m.G0
s=m.G4
if r-s<65536{goto g
}
t=m.G0
m.G0=t-32
c= *_i32(a,uint32(l0)+12)
if c==0{goto h
}
u= *_i32(a,uint32(c))
i=u
i:if 0<i{goto j
}
k:b=Fn18827(m,20,9120737,24)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b!=0{goto l
}
m:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9120737,314,8688094)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
n=0
Fn17930(m,11,524299,n,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=0
c:Q=m.G0
m.G0=Q+32
return h
g:base.Wasm_trap_unreachable()
for{}
d:h=q
goto c
h:i= -1
goto i
j:d=0
n:f=0
if c==f{e=f
goto b
}
if d<0{e=f
goto b
}
v= *_i32(a,uint32(c))
if v<=d{e=f
goto b
}
w= *_i32(a,uint32(c)+4)
x= *_i32(a,uint32(w+d<<2))
e=x
b:y= *_i32(a,uint32(e)+8)
if l1==y{q=e
goto d
}
j=d+1
if c==0{goto o
}
z= *_i32(a,uint32(c))
k=z
p:if j<k{d=j
goto n
}
goto k
o:k= -1
goto p
e: *_i32(a,uint32(b)+16)=l0
H= *_i32(a,uint32(l0)+12)
I=Fn19448(m,H,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto q
}
Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9120737,322,8688094)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g=0
Fn17930(m,11,524303,g,g)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
o= *_i32(a,uint32(b)+8)
if o==0{goto f
}
p= *_i32(a,uint32(o)+8)
if p==0{goto f
}
m.T0[p].(func(*base.Module,int32))(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
f:Fn18829(m,b,9120737,43)
a=m.M
P=m.ExcPending
if P==0{q=g
goto d
}
a:return 0
l: *_i32(a,uint32(b)+8)=l1
l= *_i32(a,uint32(l1)+4)
if l==0{goto e
}
B=m.T0[l].(func(*base.Module,int32)int32)(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto e
}
Fn18829(m,b,9120737,31)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto m
q:h=b
goto c
}
func Fn19897(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,x,c,k,y,l,z,q,e,h,A,B,C,f,D,E int32
var F,r,G,s,n,H,o,I,t,g,i,J,K,L,b,N int32
var O,p,P,Q,R,S,u,T,U,v,V,w,d int32
var W,X,Y,Z int64
j=0
x=m.G0
c=x-32
m.G0=c
k= *_i32(a,uint32(l1)+4)
y= *_i32(a,uint32(l1))
if y==j{goto f
}
H= *_i32(a,uint32(k))
if H!=20{d=j
goto a
}
o= *_i32(a,uint32(k)+8)
if l0==0{goto g
}
I= *_i32(a,uint32(l0))
t=I
h:if t<=0{d=j
goto a
}
g=0
i:i=0
if l0==i{b=i
goto c
}
if g<0{b=i
goto c
}
J= *_i32(a,uint32(l0))
if J<=g{b=i
goto c
}
K= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(K+g<<2))
b=L
c:if b!=0{goto j
}
k:v=g+1
if l0==0{goto l
}
V= *_i32(a,uint32(l0))
w=V
m:if v<w{g=v
goto i
}
n:d=0
a:m.G0=c+32
return d
f:l=0
if l0==l{goto o
}
z= *_i32(a,uint32(l0))
q=z
p:if q<=0{n=l
goto e
}
e=l
q:h=0
if l0==h{f=h
goto d
}
if e<0{f=h
goto d
}
A= *_i32(a,uint32(l0))
if A<=e{f=h
goto d
}
B= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(B+e<<2))
f=C
d:D= *_i32(a,uint32(f)+40)
E=Fn19817(m,D,k)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E==0{goto r
}
r=e+1
if l0==0{goto s
}
G= *_i32(a,uint32(l0))
s=G
t:if r<s{e=r
goto q
}
n=0
e:d=n
goto a
o:q= -1
goto p
r:n=f
goto e
b:return 0
s:s= -1
goto t
g:t= -1
goto h
j:N= *_i32(a,uint32(b)+216)
O= *_i32(a,uint32(b)+220)
p=Fn18003(m,N,9420218,O)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if p==0{goto n
}
Q=Fn19955(m,b,p,c)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
Fn17981(m,p)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if Q==0{d=0
goto a
}
u=16
T= *_i32(a,uint32(o+u))
U= *_i32(a,uint32(c+u))
W= *_i64(a,uint32(o))
X= *_i64(a,uint32(c))
Y= *_i64(a,uint32(o+8))
Z= *_i64(a,uint32(c)+8)
if base.I64_extend_i32_u(T^U)|(W^X|(Y^Z))==0{d=b
goto a
}
goto k
l:w= -1
goto m
}
func Fn20607(m*base.Module,l0 int32)int32{a:=m.M
var d,r,c,s,t,u,v,w,e,f,j,x,g,h,i,k int32
var l,y,z,A,B,C,n,D,E,F,o,G,H,I,p,J int32
var K,L,N,q,b int32
d=0
r=m.G0
c=r-192
m.G0=c
s= *_i32(a,uint32(l0)+552)
if s!=0{goto d
}
t= *_i32(a,uint32(l0)+536)
if t==0{goto e
}
f:v=Fn20618(m,l0,0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{b=d
goto a
}
base.MemoryFill(m,c+16,int32(0),int32(168))
e= *_i32(a,uint32(l0)+540)
f= *_i32(a,uint32(l0)+536)
j=1
*_u16(a,uint32(c)+14)=uint16(j)
x= *_i32(a,uint32(l0)+544)
g=int32(uint32(1600-x<<(uint(j)%32))>>3)
*_u8(a,uint32(c)+15)=uint8(g)
if f!=0{goto g
}
h=2
h:if e!=0{goto i
}
i=2
j:k=2
l=base.I32_rem_u_s(h+i+k,g)
y= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(l0)+8)
A=Fn17992(m,z,c+14,k)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A==0{b=d
goto a
}
C= *_i32(a,uint32(l0)+8)
if f!=0{goto k
}
n=24438540
l:D=Fn17992(m,C,n,h)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D==0{b=d
goto a
}
F= *_i32(a,uint32(l0)+8)
if e!=0{goto m
}
o=24438540
n:G=Fn17992(m,F,o,i)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G==0{b=d
goto a
}
I= *_i32(a,uint32(l0)+8)
if l!=0{goto o
}
p=0
p:J=Fn17992(m,I,c+16,p)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J!=0{goto c
}
b=d
a:m.G0=c+192
return b
d:b=1
goto a
c:q=1
*_i32(a,uint32(l0)+552)=q
b=q
goto a
q:L=Fn20618(m,l0,1)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L!=0{goto c
}
b=d
goto a
e:u= *_i32(a,uint32(l0)+540)
if u==0{goto q
}
goto f
b:return 0
g:h=f
goto h
i:i=e
goto j
k:n=y
goto l
m:o=l0+20
goto n
o:p=g-l
goto p
}
func Fn20717(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,t int64
var e,g,p,f,u,d,b,h,q,i,r,j,s,k,c,l int32
if l2==0{goto a
}
n= *_i64(a,uint32(l0)+64)
o=n+base.I64_extend_i32_u(l2)<<3
if uint64(o)<uint64(n){goto d
}
e:e=l0+80
*_i64(a,uint32(l0)+64)=o
g= *_i32(a,uint32(l0)+208)
if g!=0{goto f
}
d=l1
b=l2
g:if uint32(b)<128{k=d
c=b
goto b
}
if d&7!=0{goto h
}
Fn20716(m,l0,d,int32(uint32(b)>>7))
a=m.M
s=b&127
k=d+b-s
c=s
b:if c==0{goto a
}
if c==0{l=c
goto c
}
base.MemoryCopy(m,e,k,c)
l=c
c: *_i32(a,uint32(l0)+208)=l
a:return 1
d:t= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l0)+72)=t+1
goto e
f:p=g+e
f=128-g
if uint32(l2)<uint32(f){goto i
}
if f!=0{goto j
}
k: *_i32(a,uint32(l0)+208)=0
Fn20716(m,l0,e,1)
a=m.M
d=l1+f
b=l2-f
goto g
i:if l2!=0{goto l
}
m:u= *_i32(a,uint32(l0)+208)
l=u+l2
goto c
l:base.MemoryCopy(m,p,l1,l2)
goto m
j:base.MemoryCopy(m,p,l1,f)
goto k
h:h=d
q=b
n:i=128
base.MemoryCopy(m,e,h,i)
Fn20716(m,l0,e,1)
a=m.M
r=h+i
j=q-i
if 127<uint32(j){h=r
q=j
goto n
}
k=r
c=j
goto b
}
func Fn20830(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,s,g,l,n,b,e,f,i,t,u,v,o,w,x,y int32
var h,c,p,q,r,z,A,B,C,j,D,d int32
k=0
s=m.G0
g=s-16
m.G0=g
if l0==k{goto d
}
l=1
if l1==0{d=l
goto b
}
n= *_i32(a,uint32(l1))
if n==0{d=l
goto b
}
b=l1
e=0
f=n
i=k
g:t=int32(*_u8(a,uint32(f)))
switch t-115{case 0:goto h
default:h=e
c=i
case 5:goto i
}
c:p=b+20
q= *_i32(a,uint32(p))
if q!=0{b=p
e=h
f=q
i=c
goto g
}
r=1
if c==0{d=r
goto b
}
z=Fn18900(m,c,l0+372)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{d=r
goto b
}
Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9120309,709,8568233)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=0
Fn17930(m,57,103,j,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=j
b:m.G0=g+16
return d
d:d=0
goto b
e:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9109282,o,8673612)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(g))=f
Fn17930(m,57,252,9040380,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto d
j:if e==0{h=b
c=b
goto c
}
o=121
goto e
f:h=e
c=i
goto c
i:v=Fn37990(m,8762883,f+1)
a=m.M
if v==0{goto j
}
goto f
h:u=Fn37990(m,8873217,f+1)
a=m.M
if u!=0{goto f
}
if e==0{h=b
c=b
goto c
}
o=110
goto e
a:return 0
}
func Fn20922(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,b,c,f,g,h,i,j,k,l,n,o,p,q,d,r int32
var s,t,u,v,w,x,y,z,A,B,C,D int64
e=m.G0
b=e-144
m.G0=b
s= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+80)=s
t= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+88)=t
u= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+96)=u
v= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+104)=v
c= *_i32(a,uint32(l5)+28)
w= *_i64(a,uint32(c))
*_i64(a,uint32(b)+112)=w
x= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+120)=x
y= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+128)=y
z= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+136)=z
f=Fn20917(m,b+16,b+80,64,l4,l5)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto c
}
i=Fn20923(m,l0,l2,b+48,l3,l4,l5)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18832(m,b+80,64)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if i==0{goto b
}
A= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l1)+24)=A
B= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l1)+16)=B
C= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l1)+8)=C
D= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1))=D
d=1
d:Fn18832(m,b+16,64)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
m.G0=b+144
return d
b:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9126479,1478,8695849)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l5))
p= *_i32(a,uint32(o))
*_i32(a,uint32(b))=p
Fn17930(m,15,786691,8732454,b)
a=m.M
q=m.ExcPending
if q==0{d=0
goto d
}
a:return 0
c:Fn18832(m,b+80,64)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn21486(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,j,s,t,u,k,v,l,w,x,f,y,n,g,o,z int32
var A,B,C,h,D,E,p,F,b,G,H,I,J,K,L,N int32
var c,q,O,P,r,Q,i,R,S,d int32
e=0
j= *_i32(a,uint32(l0)+4)
if j!=0{goto f
}
g:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9129421,446,8877483)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
k=0
Fn17930(m,57,128,k,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
h:l= *_i32(a,uint32(j)+8)
if l!=0{goto i
}
f=0
j:if l1==0{goto k
}
y= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(y)+8)
if n==0{d=e
goto b
}
g= *_i32(a,uint32(n)+12)
if g==0{d=e
goto b
}
o=0
z= *_i32(a,uint32(g)+4)
if z!=1{h=o
goto d
}
A= *_i32(a,uint32(g))
B= *_i32(a,uint32(A))
if B!=1{h=o
goto d
}
C= *_i32(a,uint32(g)+12)
h=base.B2i32(C==0)
d:D= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(D)+32)
p= *_i32(a,uint32(l0)+12)
if p== -1{goto c
}
if p==int32(uint32(E)>>12)&1{goto c
}
if h!=0{goto c
}
F= *_i32(a,uint32(l0)+4)
b=Fn17727(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if b==0{d=e
goto b
}
H= *_i32(a,uint32(l0)+12)
if H==1{goto l
}
K= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=K& -4097
L= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=L+1
c=b
e:if uint32(l3)<uint32(f){goto m
}
q=f
n:O= *_i32(a,uint32(l0)+8)
P= *_i32(a,uint32(O)+12)
r=Fn17753(m,l1,q,P,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if 0<r{goto o
}
i=e
p:R= *_i32(a,uint32(l0)+4)
if c==R{d=i
goto b
}
Fn17726(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=i
b:return d
f:s= *_i32(a,uint32(l0)+8)
if s!=0{goto h
}
goto g
a:return 0
i:w=Fn17770(m,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=int32(uint32(w+7)>>3)
goto j
k: *_i32(a,uint32(l2))=f
return 1
c:N= *_i32(a,uint32(l0)+4)
c=N
goto e
l:I= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=I|4096
J= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=J+1
c=b
goto e
m:q=l3
goto n
o: *_i32(a,uint32(l2))=r
i=1
goto p
}
func Fn21505(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,s,t,f,d,b,j,g,k,l,u,v,w,x,n,o int32
var y,z,A,p,B,c,C,D,q,E,h,F,G,H,r int32
var e int64
i=0
s=m.G0
t=m.G4
if s-t<65536{goto e
}
f= *_i32(a,uint32(l0)+4)
d=m.G0
b=d+ -64
m.G0=b
e=0
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
j=0
*_i32(a,uint32(b)+12)=j
if f==j{c=i
goto b
}
g=d+ -48
*_i64(a,uint32(g)+12)= -4294967292
*_i32(a,uint32(g)+8)=d+ -52
*_i32(a,uint32(g)+4)=2
*_i32(a,uint32(g))=8872313
k= *_i32(a,uint32(f))
l= *_i32(a,uint32(k)+56)
if l!=0{goto f
}
n=k
g:o= *_i32(a,uint32(n)+52)
if o==0{c=i
goto b
}
y=m.T0[o].(func(*base.Module,int32)int32)(m,d+-48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+12)
if y!=0{goto h
}
p=0
i:c=p
b:m.G0=b- -64
if l1!=0{goto j
}
r=c
k: *_i32(a,uint32(l2))=r
return 1
e:base.Wasm_trap_unreachable()
for{}
l:B= *_i32(a,uint32(b)+12)
c=B
goto b
f:u= *_i32(a,uint32(f)+4)
v=m.T0[l].(func(*base.Module,int32,int32)int32)(m,u,d+-48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto l
}
x= *_i32(a,uint32(f))
n=x
goto g
a:return 0
h:p=A
goto i
c:return 0
j:if c== -1{goto m
}
if uint32(c)<=uint32(l3){h=c
goto d
}
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9129513,117,8877738)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
q=0
Fn17930(m,57,106,q,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto c
d:F= *_i32(a,uint32(l0)+4)
G=Fn18403(m,F,l1,h,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G<=0{goto c
}
r=h
goto k
m:h=l3
goto d
}
func Fn21620(m*base.Module,l0 int32)int32{a:=m.M
var j,b,k,l,n,o,p,q,r,s,t,u,v,w,x,e int32
var f,d,g,y,z,h,A,i,B,C,D,E,F,G,H,I int32
var J,K,L,N,O int32
var P,c int64
j= *_i32(a,uint32(l0))
b=Fn18827(m,48,9130689,87)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c: *_i32(a,uint32(b))=j
l= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+16)
o=Fn20074(m,l,n,b+12,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+24)
s=Fn20074(m,q,r,b+20,b+24)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
u= *_i32(a,uint32(l0)+28)
v= *_i32(a,uint32(l0)+32)
w=Fn20074(m,u,v,b+28,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto b
}
e=4
f=b+e
d=l0+e
g= *_i32(a,uint32(d)+4)
if g!=0{goto e
}
h=0
f: *_i32(a,uint32(f)+4)=h
A= *_i32(a,uint32(d))
*_i32(a,uint32(f))=A
i=1
g:if i!=0{B= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+36)=B
P= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=P
return b
}
b:C= *_i32(a,uint32(b))
Fn20064(m,b+4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+12)
F= *_i32(a,uint32(b)+16)
Fn18831(m,E,F,9130689,134)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+28)
I= *_i32(a,uint32(b)+32)
Fn18831(m,H,I,9130689,135)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+20)
L= *_i32(a,uint32(b)+24)
Fn18831(m,K,L,9130689,136)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+44)=0
c=0
*_i64(a,uint32(b)+36)=c
*_i64(a,uint32(b)+28)=c
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+12)=c
*_i64(a,uint32(b)+4)=c
*_i32(a,uint32(b))=C
Fn18829(m,b,9130689,124)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
e:y=Fn18033(m,g)
a=m.M
if y!=0{z= *_i32(a,uint32(d)+4)
h=z
goto f
}
i=0
goto g
}
func Fn22453(m*base.Module,l0 int32)int32{a:=m.M
var b,r,e,f,h,s,i,c,t,u,v,j,d,w,x,y int32
var k,z,g,A,B,C,D,l,n,E,o,F,p,G,H int32
var q int64
b=Fn18827(m,168,9129927,1371)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c:base.MemoryCopy(m,b,l0,int32(164))
e=0
*_i32(a,uint32(b)+88)=e
q=0
*_i64(a,uint32(b)+4)=q
*_i32(a,uint32(b)+164)=e
*_i64(a,uint32(b)+20)=q
*_i32(a,uint32(b)+156)=e
f= *_i32(a,uint32(l0)+8)
if f!=0{goto e
}
i=0
f: *_i32(a,uint32(b)+8)=i
c= *_i32(a,uint32(l0)+20)
if c!=0{goto g
}
j=0
h: *_i32(a,uint32(b)+20)=j
d= *_i32(a,uint32(l0)+88)
if d!=0{goto i
}
k=0
j: *_i32(a,uint32(b)+88)=k
z= *_i32(a,uint32(l0)+24)
if z!=0{goto k
}
l:l= *_i32(a,uint32(l0)+4)
if l!=0{goto m
}
n:o= *_i32(a,uint32(l0)+156)
if o==0{goto o
}
F= *_i32(a,uint32(l0)+160)
p=Fn18843(m,o,F,9129927,1410)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+156)=p
if p!=0{return b
}
b:Fn22452(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
e:h= *_i32(a,uint32(f)+84)
*_i32(a,uint32(f)+84)=h+1
if base.B2i32(0<h)==0{goto b
}
s= *_i32(a,uint32(l0)+8)
i=s
goto f
g:t= *_i32(a,uint32(c)+16)
if t==0{goto p
}
q:v= *_i32(a,uint32(l0)+20)
j=v
goto h
p:u= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=u+1
goto q
i:w= *_i32(a,uint32(d)+16)
if w==0{goto r
}
s:y= *_i32(a,uint32(l0)+88)
k=y
goto j
r:x= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=x+1
goto s
k:g=Fn17984(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+24)=g
if g==0{goto b
}
B= *_i32(a,uint32(l0)+24)
C=Fn17999(m,g,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto b
}
goto l
m:n=Fn18840(m,l,9129927,1404)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+4)=n
if n==0{goto b
}
goto n
o:return b
}
func Fn22456(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,b,s,t,h,d,u,v,w,x,f,y,z,A,i,j int32
var c,k,l,n,e,o,p,q,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,g int32
r=m.G0
b=r-48
m.G0=b
s= *_i32(a,uint32(l0))
if l2!=0{goto d
}
t= *_i32(a,uint32(l0)+4)
h=t
e:d=Fn18003(m,s,l1,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d==0{goto f
}
f=Fn22431(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if 0<f{goto g
}
Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9129927,494,9009031)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+16)=l1
Fn17930(m,57,174,8607290,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:Fn17981(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g=0
c:m.G0=b+48
return g
d:h=l2
goto e
a:return 0
f:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9129927,486,9009031)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b))=l1
Fn17930(m,57,122,9071018,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
goto c
h:K= *_i32(a,uint32(l0)+88)
Fn17981(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+92)=f
*_i32(a,uint32(l0)+88)=d
N=int32(*_u8(a,uint32(l0)+16))
O=N|4
*_u8(a,uint32(l0)+16)=uint8(O)
g=1
goto c
g:z=Fn22458(m,l0,0,l1,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto b
}
i=l0+96
j=49
c=0
i:k=i+c
l=l1+c
n=int32(*_u8(a,uint32(l)))
if n==0{goto j
}
*_u8(a,uint32(k))=uint8(n)
e=c+1
if j!=e{c=e
goto i
}
o=i+e
p=l1+e
q=j
k:B=0
*_u8(a,uint32(o))=uint8(B)
C=Fn37997(m,p)
a=m.M
if uint32(C+q)<50{goto h
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9129927,501,9009031)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+32)=l1
Fn17930(m,57,122,8825016,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
j:o=k
p=l
q=c
goto k
}
func Fn22886(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aD,h,aE,E,k,aF,aG,aH,d,F,l,G,aI,H,I,r int32
var aJ,J,K,s,aK,L,t,aL,N,O,u,aM,P,Q,v,aN int32
var R,w,aO,S,T,U,x,aP,V,e,f,aQ,aR,i,aS,y int32
var n,W,z,X,c,A,Y,Z,aa,ab,ac,ad,ae,af,ag,aT int32
var ah,aU,aV,B,g,aW,aX,o,C,ai,aj,ak,aY,al,p,am int32
var aZ,a0,an,ao,ap,a1,aq,D,ar int32
var j,q,as,at,au,av,aw,ax,ay,az,aA,aB,b,aC int64
aD=m.G0
h=aD-16
m.G0=h
aE=int32(*_u8(a,uint32(l0)))
if 246<=uint32((aE-58)&255){goto j
}
aV=Fn37997(m,l0)
a=m.M
B=aV&1073741823
g=0
k:aW=int32(*_u8(a,uint32(g)+uint32(_consts[171])))
if B!=aW{goto e
}
if B!=0{goto l
}
g:if l1==0{goto f
}
if uint32(g)<=5{goto f
}
e:aq=g+1
if aq!=8{g=aq
goto k
}
D=l2
h:m.G0=h+16
return D&255
j:E=0
*_i32(a,uint32(h)+12)=E
j=0
k=int32(*_u8(a,uint32(l0)))
if k==45{goto m
}
switch k-43{case 0:goto n
default:y=l0
n=k
as=j
case 5:goto o
}
p:if uint32((n-58)&255)<246{goto c
}
if n&255==48{goto q
}
c=y
A=n
r:if 10<=uint32((A-48)&255){b=j
goto a
}
at=base.I64_extend_i32_u(A)&15
Y=int32(*_u8(a,uint32(c)+1))
if 9<uint32((Y-48)&255){b=at
goto a
}
au=at*10+base.I64_extend_i32_u(Y)&15
Z=int32(*_u8(a,uint32(c)+2))
if 9<uint32((Z-48)&255){b=au
goto a
}
av=au*10+base.I64_extend_i32_u(Z)&15
aa=int32(*_u8(a,uint32(c)+3))
if 9<uint32((aa-48)&255){b=av
goto a
}
aw=av*10+base.I64_extend_i32_u(aa)&15
ab=int32(*_u8(a,uint32(c)+4))
if 9<uint32((ab-48)&255){b=aw
goto a
}
ax=aw*10+base.I64_extend_i32_u(ab)&15
ac=int32(*_u8(a,uint32(c)+5))
if 9<uint32((ac-48)&255){b=ax
goto a
}
ay=ax*10+base.I64_extend_i32_u(ac)&15
ad=int32(*_u8(a,uint32(c)+6))
if 9<uint32((ad-48)&255){b=ay
goto a
}
az=ay*10+base.I64_extend_i32_u(ad)&15
ae=int32(*_u8(a,uint32(c)+7))
if 9<uint32((ae-48)&255){b=az
goto a
}
aA=az*10+base.I64_extend_i32_u(ae)&15
af=int32(*_u8(a,uint32(c)+8))
if 9<uint32((af-48)&255){b=aA
goto a
}
aB=aA*10+base.I64_extend_i32_u(af)&15
ag=int32(*_u8(a,uint32(c)+9))
if 9<uint32((ag-48)&255){b=aB
goto a
}
aT=int32(*_u8(a,uint32(c)+10))
if uint32((aT-48)&255)<10{goto c
}
b=aB*10+base.I64_extend_i32_u(ag)&15
a:if 2147483647<b+as{goto c
}
if k==45{goto s
}
aC=b
t:ah=base.I32_wrap_i64(aC)
u: *_i32(a,uint32(h+12))=ah
c:aU= *_i32(a,uint32(h)+12)
D=aU
goto h
d:aS=int32(*_u8(a,uint32(i)))
y=i
n=aS
as=q
goto p
m:i=l0+1
q= -1
goto d
n:i=l0+1
q=j
goto d
o:aF=int32(*_u8(a,uint32(l0)+1))
if aF|32!=120{i=l0
q=j
goto d
}
aG=int32(*_u8(a,uint32(l0)+2))
aH=int32(*_u8(a,uint32(aG)+uint32(_consts[172])))
if aH&8==0{i=l0
q=j
goto d
}
d=l0
v:F=d+1
l=int32(*_u8(a,uint32(d+2)))
if l==48{d=F
goto v
}
G=0
aI=int32(*_u8(a,uint32(l)+uint32(_consts[172])))
if aI&8==G{e=G
f=E
goto b
}
H=1
I=(int32(uint32(base.I32_extend8_s(l<<(uint(H)%32)))>>7)&9+l)&15
r=int32(*_u8(a,uint32(d+3)))
aJ=int32(*_u8(a,uint32(r)+uint32(_consts[172])))
if aJ&8==0{e=I
f=H
goto b
}
J=4
K=(int32(uint32(base.I32_extend8_s(r<<1))>>7)&9+r)&15|I<<(uint(J)%32)
s=int32(*_u8(a,uint32(d+J)))
aK=int32(*_u8(a,uint32(s)+uint32(_consts[172])))
if aK&8==0{goto w
}
L=(int32(uint32(base.I32_extend8_s(s<<1))>>7)&9+s)&15|K<<4
t=int32(*_u8(a,uint32(d+5)))
aL=int32(*_u8(a,uint32(t)+uint32(_consts[172])))
if aL&8==0{e=L
f=3
goto b
}
N=4
O=(int32(uint32(base.I32_extend8_s(t<<1))>>7)&9+t)&15|L<<(uint(N)%32)
u=int32(*_u8(a,uint32(d+6)))
aM=int32(*_u8(a,uint32(u)+uint32(_consts[172])))
if aM&8==0{e=O
f=N
goto b
}
P=7
Q=(int32(uint32(base.I32_extend8_s(u<<1))>>(uint(P)%32))&9+u)&15|O<<4
v=int32(*_u8(a,uint32(d+P)))
aN=int32(*_u8(a,uint32(v)+uint32(_consts[172])))
if aN&8==0{goto x
}
R=(int32(uint32(base.I32_extend8_s(v<<1))>>7)&9+v)&15|Q<<4
ar=8
w=int32(*_u8(a,uint32(d+ar)))
aO=int32(*_u8(a,uint32(w)+uint32(_consts[172])))
if aO&ar==0{e=R
f=6
goto b
}
S=7
T=9
U=(int32(uint32(base.I32_extend8_s(w<<1))>>(uint(S)%32))&T+w)&15|R<<4
x=int32(*_u8(a,uint32(d+T)))
aP=int32(*_u8(a,uint32(x)+uint32(_consts[172])))
if aP&8==0{e=U
f=S
goto b
}
V=U<<4
if V<0{goto c
}
e=V|(int32(uint32(base.I32_extend8_s(x<<1))>>7)&9+x)&15
f=8
b:aQ=int32(*_u8(a,uint32(F+f+1)))
aR=int32(*_u8(a,uint32(aQ)+uint32(_consts[172])))
if aR&8==0{ah=e
goto u
}
goto c
w:e=K
f=2
goto b
x:e=Q
f=5
goto b
q:W=y
y:z=W+1
X=int32(*_u8(a,uint32(z)))
if X==48{W=z
goto y
}
c=z
A=X
goto r
s:aC=0-b
goto t
f:a1=int32(*_u8(a,uint32(g)+uint32(_consts[173])))
D=a1
goto h
i:if an!=ao{goto e
}
ap=0
if base.B2i32(l1==ap)|base.B2i32(uint32(g)<6)==ap{goto e
}
goto f
z:aZ=int32(*_u8(a,uint32(o)))
a0=int32(*_u8(a,uint32(aZ)+uint32(_consts[174])))
an=0
ao=a0
goto i
l:aX=int32(*_u8(a,uint32(g)+uint32(_consts[175])))
o=l0
C=aX+24582864
ai=B+1
A:aj=int32(*_u8(a,uint32(C)))
if aj==0{goto z
}
ak=int32(*_u8(a,uint32(aj)+uint32(_consts[174])))
aY=int32(*_u8(a,uint32(o)))
al=int32(*_u8(a,uint32(aY)+uint32(_consts[174])))
if ak!=al{an=ak
ao=al
goto i
}
p=1
am=ai-p
if uint32(p)<uint32(am){o=o+p
C=C+p
ai=am
goto A
}
goto g
goto g
}
func Fn23125(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var i,x,y,z,A,B,q,C,b,j,d,k,r,c,l,n int32
var D,E,s,F,e,f,g,t,u,v,h,w,G int32
var o,p int64
i=0
x=m.G0
y=m.G4
if x-y<65536{goto d
}
z=m.G0
m.G0=z-32
A= *_i32(a,uint32(l0)+12)
B= *(*int32)(unsafe.Add(a,_consts[176]))
q=m.T0[B].(func(*base.Module,int32,int32,int32,int64)int32)(m,A,l1,l2,l3)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
if q==l2{e=l2
f=i
goto a
}
o=l3
b=q
j=l2
d=i
k=l1
e:if b<0{goto f
}
if b==0{goto g
}
p=o+base.I64_extend_i32_u(b)
c=j-b
l=b+d
n=b+k
h:D= *_i32(a,uint32(l0)+12)
E= *(*int32)(unsafe.Add(a,_consts[176]))
s=m.T0[E].(func(*base.Module,int32,int32,int32,int64)int32)(m,D,n,c,p)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
if s!=c{o=p
b=s
j=c
d=l
k=n
goto e
}
e=c
f=l
a:g=e+f
if l2==g{h=i
goto b
}
if g<0{goto i
}
*_i32(a,uint32(l0)+20)=0
v=l2-g
if v!=0{goto j
}
k:h=522
b:w=h
l:G=m.G0
m.G0=G+32
return w
d:base.Wasm_trap_unreachable()
for{}
c:return 0
f:r= *(*int32)(unsafe.Add(a,_consts[112]))
if r==27{p=o
c=j
l=d
n=k
goto h
}
*_i32(a,uint32(l0)+20)=r
e=b
f=0
goto a
g:e=0
f=d
goto a
i:t=8458
u= *_i32(a,uint32(l0)+20)
switch u-60{case 0,8:h=t
goto b
case 1,2,3,4,5,6,7:goto m
default:}
if u==29{h=t
goto b
}
m:w=266
goto l
j:base.MemoryFill(m,l1+g,int32(0),v)
goto k
}
func Fn23454(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,e,c,h,f,i,j,k,l,n,o,p,q,r,s,t int32
var u,b,v,w,x,y int32
var d int64
_=j
g=m.G0
e=g-16
m.G0=e
if l2==0{goto a
}
c= *_i32(a,uint32(l0))
if l1==0{goto d
}
f= *_i32(a,uint32(l1)+20)
if f!=0{goto e
}
f:j=Fn23516(m,l0,15625,l2)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
a:m.G0=e+16
return
d:Fn23061(m,c,l2)
a=m.M
h=m.ExcPending
if h==0{goto a
}
b:return
g:l=int32(*_u8(a,uint32(l1)+7))
if l&1==0{goto c
}
n= *_i32(a,uint32(l1)+44)
o=int32(*_u8(a,uint32(n)+16))
if o==167{goto c
}
*_i32(a,uint32(e))=l1
Fn22913(m,l0,9557101,e)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
Fn23061(m,c,l2)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
e:i= *_i32(a,uint32(f))
if i!=0{goto g
}
goto f
c:r= *_i32(a,uint32(l2))
s= *_i32(a,uint32(c)+128)
if s<r{goto h
}
b=Fn22872(m,c,52)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if b==0{goto i
}
d=0
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+24)=d
*_i32(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+8)=d
*_i32(a,uint32(b)+20)=l2
x=65535
*_u16(a,uint32(b)+34)=uint16(x)
y=146
*_u8(a,uint32(b))=uint8(y)
*_i32(a,uint32(b)+24)=1
*_i32(a,uint32(b)+4)=131072
*_i32(a,uint32(l1)+12)=b
goto a
h:Fn22913(m,l0,8900913,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
Fn23061(m,c,l2)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto a
i:Fn23061(m,c,l2)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
goto a
}
func Fn23598(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,p,d,h,q,b,r,i,s,t,u,j,v,w,k,x int32
var l,f,y,n,z,o,A,B,e int32
var c int64
g=l2
p=m.G0
d=p-16
m.G0=d
h=int32(*_u8(a,uint32(l1)))
if h!=177{goto d
}
x= *_i32(a,uint32(l1)+20)
l=x+g<<4+8
f= *_i32(a,uint32(l))
y=int32(*_u8(a,uint32(l0)+220))
if 2<=uint32(y){goto e
}
if f!=0{n=f
goto c
}
f:e=0
a:m.G0=d+16
return e
c:z= *_i32(a,uint32(l0))
o=0
A=Fn23499(m,z,n,o,o)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
e=A
goto a
d:if h!=139{goto g
}
q= *_i32(a,uint32(l0))
b=Fn22872(m,q,52)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if b==0{goto f
}
c=0
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b))=c
i=0
*_i32(a,uint32(b)+48)=i
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+24)=1
s=65535
*_u16(a,uint32(b)+34)=uint16(s)
t=178
*_u8(a,uint32(b))=uint8(t)
u= *_i32(a,uint32(l0))
j= *_i32(a,uint32(u)+132)
if j<=i{goto h
}
k=131072
i: *_u16(a,uint32(b)+32)=uint16(g)
*_i32(a,uint32(b)+28)=l3
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b)+12)=l1
e=b
goto a
g:n=l1
goto c
b:return 0
h: *_i32(a,uint32(d))=j
Fn22913(m,l0,9538071,d)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *_i32(a,uint32(b)+4)
k=w|131072
goto i
e: *_i32(a,uint32(l))=0
e=f
goto a
}
func Fn23828(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,p,q,c,j,f,r int64
var d,g,s,t,k,e,u,v,w,x,b,y,l,z,A,B int32
var C,D,n,o,E,F,G,H,I int32
var h float64
_,_=x,E
i=0
d= *_i32(a,uint32(l2))
g=int32(*_u16(a,uint32(d)+16))
if g&36!=0{goto d
}
if g&8!=0{goto e
}
if g&18==0{c=i
goto a
}
s= *_i32(a,uint32(d)+8)
if s==0{c=i
goto a
}
t=m.G0
k=16
e=t-k
m.G0=e
*_i64(a,uint32(e)+8)=0
u= *_i32(a,uint32(d)+8)
v= *_i32(a,uint32(d)+12)
w=int32(*_u8(a,uint32(d)+18))
x=Fn23037(m,u,e+8,v,w)
a=m.M
q= *_i64(a,uint32(e)+8)
m.G0=e+k
c=q
a:j=0
if j<c{goto f
}
f=j
g:b= *_i32(a,uint32(l0))
y= *_i32(a,uint32(b)+20)
r=int64(*_i32(a,uint32(y)+120))
if uint64(f)<=uint64(r){goto h
}
*_i32(a,uint32(l0)+20)=18
E=Fn22917(m,b,8861223,-1,1,0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(l0)+20)=18
G= *_i32(a,uint32(l0))
H=int32(*_u8(a,uint32(G)+16))
if H&1!=0{goto i
}
c:return
d:p= *_i64(a,uint32(d))
c=p
goto a
e:h= *_f64(a,uint32(d))
if base.F64_lt(h,float64(-9.223372036854775e+18))!=0{goto j
}
if base.F64_gt(h,float64(9.223372036854775e+18))!=0{goto k
}
c=base.I64_trunc_sat_f64_s(h)
goto a
j:c=int64(-9223372036854775807-1)
goto a
k:c=9223372036854775807
goto a
f:f=c
goto g
h:l=base.I32_wrap_i64(f)
z=int32(*_u8(a,uint32(b)+17))
if z&144==0{goto l
}
m:Fn22978(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
n:C=1040
*_u16(a,uint32(b)+16)=uint16(C)
D=1
*_u8(a,uint32(b)+18)=uint8(D)
*_i64(a,uint32(b)+8)=0
n=0
if n<l{goto o
}
o=n
p: *_i32(a,uint32(b))=o
return
l:A= *_i32(a,uint32(b)+24)
if A==0{goto n
}
goto m
b:return
o:o=l
goto p
i:Fn22991(m,l0,8861223,-1,1,0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto c
goto c
}
func Fn23832(m*base.Module,l0 int32){a:=m.M
var h,l,n,o,p,b,q,r,i,s,t,u,c,v,w,x int32
var y,d,z,A,B,C,e,D,E,F int32
var G,j int64
var f,k,g float64
_=t
h= *_i32(a,uint32(l0)+8)
l=int32(*_i16(a,uint32(h)+16))
if 0<=l{goto c
}
p= *_i32(a,uint32(h)+8)
b=p
d:if b==0{goto a
}
G= *_i64(a,uint32(b)+24)
if G<=0{goto a
}
q=int32(*_u8(a,uint32(b)+32))
if q!=0{goto e
}
j= *_i64(a,uint32(b)+16)
e= *_i32(a,uint32(l0))
D=int32(*_u8(a,uint32(e)+17))
if D&144!=0{goto f
}
F=4
*_u16(a,uint32(e)+16)=uint16(F)
*_i64(a,uint32(e))=j
a:return
c:n=Fn23012(m,l0,0)
a=m.M
o=m.ExcPending
if o==0{b=n
goto d
}
b:return
e:r=int32(*_u8(a,uint32(b)+33))
if r!=0{goto g
}
f= *_f64(a,uint32(b))
k= *_f64(a,uint32(b)+8)
if uint64(base.I64_reinterpret_f64(k)<<1)<=18437736874454810623{goto h
}
d= *_i32(a,uint32(l0))
z=int32(*_u8(a,uint32(d)+17))
if z&144!=0{goto i
}
B=1
*_u16(a,uint32(d)+16)=uint16(B)
j:if base.F64_ne(f,f)!=0{goto a
}
C=8
*_u16(a,uint32(d)+16)=uint16(C)
*_f64(a,uint32(d))=f
return
g:i=1
*_i32(a,uint32(l0)+20)=i
s= *_i32(a,uint32(l0))
t=Fn22917(m,s,8435032,-1,i,-1)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
h:g=base.F64_add(k,f)
c= *_i32(a,uint32(l0))
v=int32(*_u8(a,uint32(c)+17))
if v&144!=0{goto k
}
x=1
*_u16(a,uint32(c)+16)=uint16(x)
l:if base.F64_ne(g,g)!=0{goto a
}
y=8
*_u16(a,uint32(c)+16)=uint16(y)
*_f64(a,uint32(c))=g
return
k:Fn22918(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto l
i:Fn22918(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto j
f:Fn22916(m,e,j)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
return
}
func Fn24229(m*base.Module,l0 int32,l1 float64,l2 int32)int32{a:=m.M
var b,e,f,l,n,g,o,h,p,i,d,q,c,r,s,j int32
var t,u,v,w,x,y,z,A,B int32
var k float64
var C,D,E int64
_=x
b=l2
e=int32(*_u8(a,uint32(l0)+5))
if e!=0{goto d
}
n= *_i32(a,uint32(l0)+24)
if n==0{goto e
}
h=l0+b<<2
p= *_i32(a,uint32(h)+84)
*_i32(a,uint32(h)+84)=p+1
i= *_i32(a,uint32(l0)+32)
if i==0{goto a
}
d=i
f:k= *_f64(a,uint32(d))
if base.F64_gt(k,l1)==0{goto g
}
h:if e==0{goto a
}
c=Fn24250(m,l0,l1,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if c==0{goto i
}
s= *_i32(a,uint32(l0)+32)
j=c-s
if j<=95{goto j
}
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l0)+64)
x=Fn24232(m,v,w)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
k: *_i32(a,uint32(l0)+64)=0
C= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(c)+16)=C
D= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(c)+8)=D
E= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(c))=E
a: *_u8(a,uint32(l0)+56)=uint8(b)
*_f64(a,uint32(l0)+40)=l1
z=1
*_u8(a,uint32(l0)+5)=uint8(z)
return l0+40
c:A=Fn24250(m,l0,l1,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
return A
d:f=l0+b<<2
l= *_i32(a,uint32(f)+84)
*_i32(a,uint32(f)+84)=l+1
d=l0+40
goto f
e:g=l0+b<<2
o= *_i32(a,uint32(g)+84)
*_i32(a,uint32(g)+84)=o+1
goto a
g:if base.F64_ne(l1,k)!=0{goto c
}
q=int32(*_u8(a,uint32(d)+16))
if uint32(q)<=uint32(b){goto c
}
goto h
b:return 0
i:return 0
j:t=base.I32_div_s(j,int32(6))
u= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(t+l0+68))=u
goto k
}
func Fn24355(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,o,b,p,q,j,r,s,k,e,t,f,u,l,g,v int32
var w,x,h,c,y,n,z,A,B,C,D,d,E,F int32
_=u
i=0
o=m.G0
b=o-288
m.G0=b
*_i32(a,uint32(l5))=i
p= *_i32(a,uint32(l0)+12)
q=int32(*_i8(a,uint32(l0)+16))
j=p+q<<2+216
r= *_i32(a,uint32(j))
s= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(s)+160)
*_i32(a,uint32(j))=k
e=Fn14035(m,k,l2,l3,16384)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=0
u=base.B2i32(f<=e)
if f<=e{goto e
}
l=f
f: *_i32(a,uint32(l5))=l
if f<=e{h=i
goto c
}
g= *(*int32)(unsafe.Add(a,_consts[112]))
if uint32(g)<=27{goto g
}
h:v=Fn25408(m,g,b+32,256)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+16)=v
Fn24486(m,l1,8626991,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+1620)=g
c=55
i:y=int32(*_u8(a,uint32(l1)+1075))
if y&64==0{d=c
goto b
}
n= *_i32(a,uint32(l1)+2064)
if n!=0{goto j
}
d:A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A)+8)
if B<=0{d=c
goto b
}
C= *_i32(a,uint32(l5))
*_i32(a,uint32(b)+8)=C
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=l3
Fn24491(m,l1,l0,8441247,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=c
b:E= *_i32(a,uint32(l0)+12)
F=int32(*_i8(a,uint32(l0)+16))
*_i32(a,uint32(E+F<<2+216))=r
m.G0=b+288
return d
c:if l1==0{d=h
goto b
}
c=h
goto i
a:return 0
e:l=e
goto f
g:if int32(1)<<(uint(g)%32)&201326656!=0{h=81
goto c
}
goto h
j:z= *_i32(a,uint32(n)+4)
if z<=0{d=c
goto b
}
goto d
goto d
}
func Fn24768(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,n,d,b,o,h,p,q,r,i,s,t,u,v,w,x int32
var j,y,f,k,z,g,A,B,l,C,D,c int32
e=0
n=m.G0
d=n-16
m.G0=d
*_i32(a,uint32(l2))=e
*_i32(a,uint32(l1))=e
b= *_i32(a,uint32(l0)+20)
if b==e{goto c
}
h= *_i32(a,uint32(l0)+736)
if h==0{goto d
}
q=int32(*_u8(a,uint32(b)+488))
if q&32!=0{goto e
}
i= *_i32(a,uint32(b)+232)
if i!=0{goto f
}
g:w= *_i32(a,uint32(l0)+736)
x= *(*int32)(unsafe.Add(a,_consts[177]))
j=m.T0[x].(func(*base.Module,int32)int32)(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(f)+232)=j
k= *_i32(a,uint32(l0)+736)
if j==0{goto h
}
*_i32(a,uint32(f)+236)=k
g=f
i:A=int32(*_u16(a,uint32(g)+488))
B=A|32
*_u16(a,uint32(g)+488)=uint16(B)
l= *_i32(a,uint32(l0)+20)
C= *_i32(a,uint32(l)+232)
*_i32(a,uint32(l1))=C
D= *_i32(a,uint32(l)+236)
*_i32(a,uint32(l2))=D
c=0
b:m.G0=d+16
return c
c:Fn24486(m,l0,8948571,0)
a=m.M
o=m.ExcPending
if o==0{c=2
goto b
}
a:return 0
d:Fn24486(m,l0,9434168,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=2
goto b
e:Fn24486(m,l0,9023632,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=81
goto b
f:s= *_i32(a,uint32(b)+236)
if uint32(h)<=uint32(s){g=b
goto i
}
t= *(*int32)(unsafe.Add(a,_consts[178]))
m.T0[t].(func(*base.Module,int32))(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+20)
*_i64(a,uint32(v)+232)=0
goto g
h: *_i32(a,uint32(d))=k
Fn24486(m,l0,8581963,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=27
goto b
}
func Fn24972(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,z,e,o,A,g,c,d,j,B,C,p,D,E,F,G int32
var q,H,r,s,I,J,h,k,t,K,L,N,O,i,l,P int32
var u,v,Q,R,f,n,S,w,T,x,b int32
var U int64
y=l2
z=m.G0
e=z-16
m.G0=e
o=2
if l0==0{b=o
goto a
}
A= *_i32(a,uint32(l0)+16)
if A==0{b=o
goto a
}
*_u8(a,uint32(l0)+196)=uint8(y)
g= *_i32(a,uint32(l1))
c= *_i32(a,uint32(l1)+4)
d=l0+212
j= *_i32(a,uint32(d))
if j==0{goto g
}
B= *_i32(a,uint32(j)+8)
C= *_i32(a,uint32(j)+12)
p=base.B2i32(uint32(C)<=uint32(B))
h:if p==0{goto f
}
U=Fn25038(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if U!=0{goto f
}
E= *_i32(a,uint32(l0)+236)
if uint32(E)<uint32(c){h=c
k=g
goto e
}
F=int32(*_u16(a,uint32(l0)+277))
G=F|32
*_u16(a,uint32(l0)+277)=uint16(G)
q=Fn24969(m,l0,g,c,c,e+4)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if q!=0{b=q
goto a
}
r= *_i32(a,uint32(e)+4)
s=c-r
if s!=0{goto i
}
I=Fn24970(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
b=I
a:m.G0=e+16
return b
e:t=Fn24281(m,d,k,h,e+8)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if t!=0{b=t
goto a
}
L= *_i32(a,uint32(l0)+244)
*_i32(a,uint32(l0)+244)=L+h
N=int32(*_u16(a,uint32(l0)+277))
if N&544!=0{goto c
}
O=Fn24960(m,l0+1152)
a=m.M
if O!=0{goto c
}
i=0
l= *_i32(a,uint32(d)+4)
if l==i{f=i
goto d
}
P= *_i32(a,uint32(d)+8)
if P!=0{f=i
goto d
}
u= *_i32(a,uint32(d)+16)
v= *_i32(a,uint32(d)+20)
if uint32(u)<uint32(v){f=i
goto d
}
if uint32(v)<uint32(u){f=1
goto d
}
Q= *_i32(a,uint32(l)+12)
R= *_i32(a,uint32(l)+4)
f=base.B2i32(uint32(R)<=uint32(Q))
d:if f!=0{goto c
}
n=Fn24289(m,d,0,16374,l0,e+12)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if n==81{goto c
}
if n!=0{b=n
goto a
}
c:w=Fn24968(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if w!=81{goto j
}
x=0
k:b=x
goto a
f:if c!=0{h=c
k=g
goto e
}
b=0
goto a
g:p=1
goto h
b:return 0
i:h=s
k=g+r
goto e
j:x=w
goto k
}
func Fn25118(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,w,b,x,y,n,z,A,B,h,o,p,C,D,E,F int32
var d,q,i,G,H,e,r,f,g,I,J,K,s,L,N,t int32
var j,O,P,u,c int32
var k,v int64
l=0
w=m.G0
b=w-16
m.G0=b
x= *_i32(a,uint32(l0)+16)
y=Fn37982(m,l2,255,l3)
a=m.M
if y==l{goto d
}
n=l1+7196
z= *_i32(a,uint32(l1)+uint32(_consts[179]))
if z!=0{goto e
}
f: *_i32(a,uint32(l1)+uint32(_consts[179]))=0
h=l
g:o=l2+h
p=Fn25394(m,n,o,1)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if p!=0{i=p
goto c
}
D=int32(*_u8(a,uint32(o)))
if D==255{goto h
}
d=0
i:q=h+1
if uint32(l3)<=uint32(q){i=d
goto c
}
if d==0{h=q
goto g
}
i=d
c:G= *_i32(a,uint32(l1)+uint32(_consts[179]))
H= *_i32(a,uint32(l1)+uint32(_consts[180]))
e=i
r=H
f=G
j:if e!=0{c=e
goto a
}
if f==0{c=e
goto a
}
g=0
k:I=Fn24802(m,l0)
a=m.M
k=Fn24396(m,l0,I)
a=m.M
J=2
*_u16(a,uint32(b)+8)=uint16(J)
K= *_i32(a,uint32(x)+216)
*_i32(a,uint32(b)+4)=K
s=28
if k<0{c=s
goto a
}
if k==0{goto l
}
v=k
m:L=Fn24987(m,b+4,1,v)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
switch L+1{case 0:goto n
case 1:c=s
goto a
default:}
t=0
*_i32(a,uint32(b)+12)=t
j=Fn25145(m,l0,r+g,f-g,t,b+12)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if j!=0{c=j
goto a
}
P= *_i32(a,uint32(b)+12)
u=P+g
if uint32(u)<uint32(f){g=u
goto k
}
c=j
a:m.G0=b+16
return c
d:e=0
r=l2
f=l3
goto j
e:A= *_i32(a,uint32(l1)+uint32(_consts[180]))
B=0
*_u8(a,uint32(A))=uint8(B)
goto f
b:return 0
h:E=Fn25394(m,n,8388608,1)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
d=E
goto i
n:c=55
goto a
l:v= -1
goto m
}
func Fn25224(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,aC,b,E,aD,n,F,G,o,p,aE,f,H,I,J,K int32
var aF,L,N,O,P,aG,Q,q,r,R,S,aH,e,g,T,s int32
var aI,U,V,t,u,W,X,aJ,v,k,w,x,aK,h,Y,Z int32
var aa,ab,aL,ac,ad,ae,y,aM,af,aN,aO,aP,ag,ah,l,ai int32
var aj,i,z,ak,al,aQ,A,aR,am,an,ao,ap,aS,aq,ar,aT int32
var as,at,aU,B,au,av,C,D,aV,j,aw,ax,ay,az,aW,aA int32
var aB,c int32
d=0
aC=m.G0
b=aC-32
m.G0=b
*_i32(a,uint32(b)+28)=l0
E=b+28
aD= *_i32(a,uint32(E))
n=aD
h:F=int32(*_u8(a,uint32(n)))
if base.B2i32(F!=32)&base.B2i32(F!=9)==0{goto i
}
o=b+28
p=b+12
aE= *_i32(a,uint32(o))
*_i64(a,uint32(p))=0
f=0
j:H=f+aE
I=int32(*_u8(a,uint32(H)))
if I==0{goto b
}
if I==61{goto b
}
J=1
K=f+J
if uint32(K)<=64{f=K
goto j
}
L=J
k:N=L
l:if N!=0{c=d
goto a
}
m:O=b+28
P= *_i32(a,uint32(O))
aG=int32(*_u8(a,uint32(P)))
if aG==61{goto n
}
Q=5
o:if Q!=0{c=d
goto a
}
q=b+28
r=b+20
R=256
S= *_i32(a,uint32(q))
*_i64(a,uint32(r))=0
aH=int32(*_u8(a,uint32(S)))
if aH!=34{goto p
}
e=S
g=0
q:T=e+1
s=int32(*_u8(a,uint32(e)+1))
if s!=92{goto r
}
aI=int32(*_u8(a,uint32(e)+2))
if aI==0{t=g
u=T
goto c
}
U=1
V=g+U
if uint32(R)<uint32(V){v=U
goto d
}
t=V
u=e+2
c:W=1
X=t+W
if uint32(X)<=uint32(R){e=u
g=X
goto q
}
v=W
d:k=v
e:if k==3{goto s
}
ae=k
t:if ae!=0{c=d
goto a
}
y=b+12
if l1!=0{goto u
}
aP= *_i32(a,uint32(y)+4)
ag=base.B2i32(aP!=0)
v:ah=ag
w:if ah!=0{goto x
}
aq=b+28
ar= *_i32(a,uint32(aq))
aT=int32(*_u8(a,uint32(ar)))
if aT==44{goto y
}
as=5
z:if as!=0{c=d
goto a
}
at=b+28
aU= *_i32(a,uint32(at))
B=aU
A:au=int32(*_u8(a,uint32(B)))
if base.B2i32(au!=32)&base.B2i32(au!=9)==0{goto B
}
C=b+28
D=b+12
aV= *_i32(a,uint32(C))
*_i64(a,uint32(D))=0
j=0
C:aw=j+aV
ax=int32(*_u8(a,uint32(aw)))
if ax==0{goto f
}
if ax==61{goto f
}
ay=1
az=j+ay
if uint32(az)<=64{j=az
goto C
}
aA=ay
D:aB=aA
E:if aB==0{goto m
}
c=d
a:m.G0=b+32
return c
i:G=n+1
*_i32(a,uint32(E))=G
n=G
goto h
F:if f==0{goto G
}
aF= *_i32(a,uint32(o))
*_i32(a,uint32(p))=aF
*_i32(a,uint32(p)+4)=f
*_i32(a,uint32(o))=H
L=0
goto k
b:goto F
G:N=2
goto l
n: *_i32(a,uint32(O))=P+1
Q=0
goto o
p:k=3
goto e
H:aJ= *_i32(a,uint32(q))
*_i32(a,uint32(r))=aJ+1
*_i32(a,uint32(r)+4)=g
*_i32(a,uint32(q))=e+2
v=0
goto d
r:if s==0{goto I
}
if s==34{goto H
}
t=g
u=T
goto c
I:k=4
goto e
s:w=b+28
x=b+20
aK= *_i32(a,uint32(w))
*_i64(a,uint32(x))=0
h=0
J:Y=h+aK
Z=int32(*_u8(a,uint32(Y)))
if Z==0{goto g
}
if Z==44{goto g
}
aa=1
ab=h+aa
if uint32(ab)<=256{h=ab
goto J
}
ac=aa
K:ad=ac
L:ae=ad
goto t
M:if h==0{goto N
}
aL= *_i32(a,uint32(w))
*_i32(a,uint32(x))=aL
*_i32(a,uint32(x)+4)=h
*_i32(a,uint32(w))=Y
ac=0
goto K
g:goto M
N:ad=2
goto L
u:aM= *_i32(a,uint32(y)+4)
af=Fn37997(m,l1)
a=m.M
if aM!=af{ag=0
goto v
}
aN= *_i32(a,uint32(y))
aO=Fn38000(m,aN,l1,af)
a=m.M
ah=base.B2i32(aO==0)
goto w
x:l= *_i32(a,uint32(b)+24)
if uint32(l3)<=uint32(l){c=d
goto a
}
ai=0
if l!=0{goto O
}
ap=ai
P:aS=0
*_u8(a,uint32(ap+l2))=uint8(aS)
c=1
goto a
O:aj= *_i32(a,uint32(b)+20)
i=0
z=ai
Q:ak=i+1
if uint32(ak)<uint32(l){goto R
}
al=i
S:aQ=int32(*_u8(a,uint32(i+aj)))
if aQ==92{goto T
}
A=i
U:aR=int32(*_u8(a,uint32(aj+A)))
*_u8(a,uint32(z+l2))=uint8(aR)
am=1
an=z+am
ao=A+am
if uint32(ao)<uint32(l){i=ao
z=an
goto Q
}
ap=an
goto P
R:al=ak
goto S
T:A=al
goto U
y: *_i32(a,uint32(aq))=ar+1
as=0
goto z
B:av=B+1
*_i32(a,uint32(at))=av
B=av
goto A
V:if j==0{goto W
}
aW= *_i32(a,uint32(C))
*_i32(a,uint32(D))=aW
*_i32(a,uint32(D)+4)=j
*_i32(a,uint32(C))=aw
aA=0
goto D
f:goto V
W:aB=2
goto E
}
func Fn25351(m*base.Module,l0 int32){a:=m.M
var d,o,p,c,e,q,b,r,f,g,h,s,i,j,t,u int32
var v,k,w,x,y,z,A,B,C,D,l,n,E,F,G,H int32
var I,J int32
d=0
if l0==d{goto b
}
o= *_i32(a,uint32(l0))
if o!=922961{goto b
}
*_i32(a,uint32(l0))=0
p= *_i32(a,uint32(l0)+8)
if p!=0{goto d
}
e:F= *_i32(a,uint32(l0)+4)
G= *(*int32)(unsafe.Add(a,_consts[178]))
m.T0[G].(func(*base.Module,int32))(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[178]))
m.T0[I].(func(*base.Module,int32))(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:return
d:c=108
e=d
f:q= *_i32(a,uint32(l0)+4)
b=q+c
Fn24678(m,b-96)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=b-80
g= *_i32(a,uint32(f))
if g!=0{goto g
}
h:i=b-108
*_i32(a,uint32(b-76))=0
j=b-104
t= *_i32(a,uint32(j))
u= *(*int32)(unsafe.Add(a,_consts[178]))
m.T0[u].(func(*base.Module,int32))(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(j))=0
k=b-100
w= *_i32(a,uint32(k))
x= *(*int32)(unsafe.Add(a,_consts[178]))
m.T0[x].(func(*base.Module,int32))(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(k))=0
z= *_i32(a,uint32(i))
A= *(*int32)(unsafe.Add(a,_consts[178]))
m.T0[A].(func(*base.Module,int32))(m,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(b)))
D=C&254
*_u8(a,uint32(b))=uint8(D)
l=0
*_i32(a,uint32(b-4))=l
*_i32(a,uint32(i))=l
n=e+1
E= *_i32(a,uint32(l0)+8)
if uint32(n)<uint32(E){c=c+112
e=n
goto f
}
goto e
a:return
g:h= *_i32(a,uint32(b-76))
if h!=0{goto i
}
c: *_i32(a,uint32(f))=0
goto h
i:m.T0[h].(func(*base.Module,int32))(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
goto c
}
func Fn25547(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,g,c,h,i,j,k,u,v,l,n,o,w,x,y,b int32
var z,A,p,B,C,q,d,e,f,r,D,E,F,G,H,s int32
var I int32
t=1
*_u8(a,uint32(l0)+556)=uint8(t)
g= *_i32(a,uint32(l0)+548)
if uint32(l1)<uint32(g){goto d
}
c=g
e: *_i32(a,uint32(l0)+24)=c
h= *_i32(a,uint32(l0)+552)
if uint32(h)<uint32(c){goto f
}
i=c
g: *_i32(a,uint32(l0)+552)=i
j=l0+36
k= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(l0)+24)
if uint32(k)<=uint32(u){goto c
}
v= *_i32(a,uint32(l0)+16)
l=k
h:n= *_i32(a,uint32(l0)+12)
if n==0{goto c
}
o=n-1
*_i32(a,uint32(l0)+12)=o
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l0)+4)
y= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(w+x&(y+o)<<2))
z= *_i32(a,uint32(b))
A= *_i32(a,uint32(z)+12)
p= *_i32(a,uint32(b)+4)
B= *_i32(a,uint32(p)+12)
*_i32(a,uint32(l0)+20)=l-(A+B)-32
if j==0{goto a
}
C= *_i32(a,uint32(b)+44)
q=j+C&127<<2
d= *_i32(a,uint32(q))
if d==0{goto a
}
if d!=b{goto i
}
r=q
j:D= *_i32(a,uint32(b)+36)
*_i32(a,uint32(r))=D
*_i32(a,uint32(b)+36)=0
a:Fn25577(m,p)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
F= *_i32(a,uint32(b))
Fn25577(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
Fn25566(m,v,b)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
s= *_i32(a,uint32(l0)+20)
I= *_i32(a,uint32(l0)+24)
if uint32(I)<uint32(s){l=s
goto h
}
c:return 0
d:c=l1
goto e
f:i=h
goto g
i:e=d
k:f= *_i32(a,uint32(e)+36)
if f==0{goto a
}
if f!=b{e=f
goto k
}
r=e+36
goto j
b:return 0
}
func Fn26045(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bA,fA,w,bB,fB,bC,fC,x,aj,c,bD,ak,fD,bE,bF,al int32
var bG,fE,fF,bH,bI,fG,fH,fI,bJ,fJ,am,bK,bL,y,bM,fK int32
var fL,bN,fM,bO,an,bP,fN,bQ,bR,bS,r,fO,z,ao,d,bT int32
var ap,fP,bU,bV,aq,bW,fQ,fR,bX,bY,fS,fT,fU,bZ,fV,ar int32
var b0,b1,A,b2,fW,fX,b3,fY,b4,as,b5,fZ,b6,b7,b8,s int32
var b9,ca,f0,B,at,e,cb,au,f1,cc,cd,av,ce,f2,f3,cf int32
var cg,f4,f5,f6,ch,f7,aw,ci,cj,C,ck,f8,f9,cl,ga,cm int32
var ax,cn,gb,co,cp,cq,D,ay,cr,cs,gc,E,az,f,ct,aA int32
var gd,cu,cv,aB,cw,ge,gf,cx,cy,gg,gh,gi,cz,gj,aC,cA int32
var cB,F,cC,gk,gl,cD,gm,cE,aD,cF,gn,cG,cH,cI,G,aE int32
var cJ,cK,gp,H,aF,g,cL,aG,gq,cM,cN,aH,cO,gr,gs,cP int32
var cQ,gt,gu,gv,cR,gw,aI,cS,cT,I,cU,gx,gy,cV,gz,cW int32
var aJ,cX,gA,cY,cZ,c0,J,aK,c1,c2,gB,K,aL,h,c3,aM int32
var gC,c4,c5,aN,c6,gD,gE,c7,c8,gF,gG,gH,c9,gI,aO,da int32
var db,L,dc,gJ,gK,dd,gL,de,aP,df,gM,dg,dh,di,N,aQ int32
var dj,dk,gN,O,aR,i,dl,aS,gO,dm,dn,aT,do,gP,gQ,dp int32
var dq,gR,gS,gT,dr,gU,aU,ds,dt,P,du,gV,gW,dv,gX,dw int32
var aV,dx,gY,dy,dz,dA,Q,aW,dB,dC,gZ,R,aX,j,dD,aY int32
var g0,dE,dF,aZ,dG,g1,g2,dH,dI,g3,g4,g5,dJ,g6,a0,dK int32
var dL,S,dM,g7,g8,dN,g9,dO,a1,dP,ha,dQ,dR,dS,T,a2 int32
var dT,dU,hb,U,a3,k,dV,a4,hc,dW,dX,a5,dY,hd,he,dZ int32
var d0,hf,hg,hh,d1,hi,a6,d2,d3,V,d4,hj,hk,d5,hl,d6 int32
var a7,d7,hm,d8,d9,ea,W,a8,eb,ec,hn,X,a9,l,ed,ba int32
var ho,ee,ef,bb,eg,hp,hq,eh,ei,hr,hs,ht,ej,hu,bc,ek int32
var el,Y,em,hv,hw,en,hx,eo,bd,ep,hy,eq,er,es,Z,be int32
var et,eu,hz,aa,bf,n,ev,bg,hA,ew,ex,bh,ey,hB,hC,ez int32
var eA,hD,hE,hF,eB,hG,bi,eC,eD,ab,eE,hH,hI,eF,hJ,eG int32
var bj,eH,hK,eI,eJ,eK,ac,bk,hL,ad,bl,o,eL,bm,hM,eM int32
var eN,bn,eO,hN,hO,eP,eQ,hP,hQ,hR,eR,hS,bo,eS,eT,ae int32
var eU,hT,hU,eV,hV,eW,bp,eX,hW,eY,eZ,e0,t,hX,af,bq int32
var p,e1,br,hY,e2,e3,bs,e4,hZ,h0,e5,e6,h1,h2,h3,e7 int32
var h4,bt,e8,e9,ag,fa,h5,h6,fb,h7,fc,bu,fd,h8,fe,ff int32
var fg,u,h9,ah,bv,q,fh,bw,ia,fi,fj,bx,fk,ib,ic,fl int32
var fm,id,ie,ig,fn,ih,by,fo,fp,ai,fq,ii,ij,fr,ik,fs int32
var bz,ft,il,fu,fv,fw,v,im,fx,in,fy,io,ip,iq,fz,b int32
bA=0
fA=m.G0
w=fA-16
m.G0=w
bB=Fn26018(m,l0,l2,bA,-1,bA,w+12)
a=m.M
if bB!=0{b=bB
goto a
}
fB= *_i32(a,uint32(l0)+4)
bC=1
fC= *_i32(a,uint32(l0)+8)
x=bC
aj=fC
p:c= *_i32(a,uint32(l0)+4)
if aj==0{goto q
}
am=aj
bK=c
r:bL=8-am
if uint32(x)<uint32(bL){goto s
}
y=bL
t:bM=y+am
*_i32(a,uint32(l0)+8)=bM
fK= *_i32(a,uint32(l0))
fL= *_i32(a,uint32(fK))
bN=fL+bK-1
fM=int32(*_u8(a,uint32(bN)))
bO= -1
an=x-y
bP=8
fN=int32(int64(fM)|int64(int32(int64(bO<<(uint(y)%32))^int64(bO))&int32(uint32(bC)>>(uint(an)%32))<<(uint(bP-bM)%32)))
*_u8(a,uint32(bN))=uint8(fN)
bQ= *_i32(a,uint32(l0)+8)
if bQ==bP{goto u
}
bS=bQ
v:if an!=0{x=an
aj=bS
goto p
}
r=0
b:if r!=0{b=r
goto a
}
fO= *_i32(a,uint32(l0)+8)
z=7
ao=fO
w:d= *_i32(a,uint32(l0)+4)
if ao==0{goto x
}
ar=ao
b0=d
y:b1=8-ar
if uint32(z)<uint32(b1){goto z
}
A=b1
A:b2=A+ar
*_i32(a,uint32(l0)+8)=b2
fW= *_i32(a,uint32(l0))
fX= *_i32(a,uint32(fW))
b3=fX+b0-1
fY=int32(*_u8(a,uint32(b3)))
b4= -1
as=z-A
b5=8
fZ=int32(int64(fY)|int64(int32(int64(b4<<(uint(A)%32))^int64(b4))&int32(base.Ui32(int32(1))>>(uint(as)%32))<<(uint(b5-b2)%32)))
*_u8(a,uint32(b3))=uint8(fZ)
b6= *_i32(a,uint32(l0)+8)
if b6==b5{goto B
}
b8=b6
C:if as!=0{z=as
ao=b8
goto w
}
s=0
c:if s!=0{b=s
goto a
}
b9=int32(*_u8(a,uint32(l1)))
ca=3
if int32(uint32(b9)>>(uint(ca)%32))==0{goto D
}
ay=24
E:if ay!=0{b=ay
goto a
}
cr=int32(*_u8(a,uint32(l1)+1))
cs=5
if int32(uint32(cr)>>(uint(cs)%32))==0{goto F
}
aE=24
G:if aE!=0{b=aE
goto a
}
cJ=int32(*_u8(a,uint32(l1)+2))
cK=1
if int32(uint32(cJ)>>(uint(cK)%32))==0{goto H
}
aK=24
I:if aK!=0{b=aK
goto a
}
c1=int32(*_u8(a,uint32(l1)+3))
c2=1
if int32(uint32(c1)>>(uint(c2)%32))==0{goto J
}
aQ=24
K:if aQ!=0{b=aQ
goto a
}
dj=int32(*_u8(a,uint32(l1)+4))
dk=1
if int32(uint32(dj)>>(uint(dk)%32))==0{goto L
}
aW=24
M:if aW!=0{b=aW
goto a
}
dB=int32(*_u8(a,uint32(l1)+5))
dC=1
if int32(uint32(dB)>>(uint(dC)%32))==0{goto N
}
a2=24
O:if a2!=0{b=a2
goto a
}
dT=int32(*_u8(a,uint32(l1)+6))
dU=1
if int32(uint32(dT)>>(uint(dU)%32))==0{goto P
}
a8=24
Q:if a8!=0{b=a8
goto a
}
eb=int32(*_u8(a,uint32(l1)+7))
ec=1
if int32(uint32(eb)>>(uint(ec)%32))==0{goto R
}
be=24
S:if be!=0{b=be
goto a
}
et=int32(*_u8(a,uint32(l1)+8))
eu=2
if int32(uint32(et)>>(uint(eu)%32))==0{goto T
}
bk=24
U:if bk!=0{b=bk
goto a
}
hL= *_i32(a,uint32(l0)+8)
ad=3
bl=hL
V:o= *_i32(a,uint32(l0)+4)
if bl==0{goto W
}
bo=bl
eS=o
X:eT=8-bo
if uint32(ad)<uint32(eT){goto Y
}
ae=eT
Z:eU=ae+bo
*_i32(a,uint32(l0)+8)=eU
hT= *_i32(a,uint32(l0))
hU= *_i32(a,uint32(hT))
eV=hU+eS-1
hV=int32(*_u8(a,uint32(eV)))
eW= -1
bp=ad-ae
eX=8
hW=int32(int64(hV)|int64(int32(int64(eW<<(uint(ae)%32))^int64(eW))&int32(base.Ui32(int32(0))>>(uint(bp)%32))<<(uint(eX-eU)%32)))
*_u8(a,uint32(eV))=uint8(hW)
eY= *_i32(a,uint32(l0)+8)
if eY==eX{goto aa
}
e0=eY
ab:if bp!=0{ad=bp
bl=e0
goto V
}
t=0
d:if t!=0{b=t
goto a
}
hX= *_i32(a,uint32(l0)+8)
af=1
bq=hX
ac:p= *_i32(a,uint32(l0)+4)
if bq==0{goto ad
}
bt=bq
e8=p
ae:e9=8-bt
if uint32(af)<uint32(e9){goto af
}
ag=e9
ag:fa=ag+bt
*_i32(a,uint32(l0)+8)=fa
h5= *_i32(a,uint32(l0))
h6= *_i32(a,uint32(h5))
fb=h6+e8-1
h7=int32(*_u8(a,uint32(fb)))
fc= -1
bu=af-ag
fd=8
h8=int32(int64(h7)|int64(int32(int64(fc<<(uint(ag)%32))^int64(fc))&int32(base.Ui32(int32(0))>>(uint(bu)%32))<<(uint(fd-fa)%32)))
*_u8(a,uint32(fb))=uint8(h8)
fe= *_i32(a,uint32(l0)+8)
if fe==fd{goto ah
}
fg=fe
ai:if bu!=0{af=bu
bq=fg
goto ac
}
u=0
e:if u!=0{b=u
goto a
}
h9= *_i32(a,uint32(l0)+8)
ah=4
bv=h9
aj:q= *_i32(a,uint32(l0)+4)
if bv==0{goto ak
}
by=bv
fo=q
al:fp=8-by
if uint32(ah)<uint32(fp){goto am
}
ai=fp
an:fq=ai+by
*_i32(a,uint32(l0)+8)=fq
ii= *_i32(a,uint32(l0))
ij= *_i32(a,uint32(ii))
fr=ij+fo-1
ik=int32(*_u8(a,uint32(fr)))
fs= -1
bz=ah-ai
ft=8
il=int32(int64(ik)|int64(int32(int64(fs<<(uint(ai)%32))^int64(fs))&int32(base.Ui32(int32(0))>>(uint(bz)%32))<<(uint(ft-fq)%32)))
*_u8(a,uint32(fr))=uint8(il)
fu= *_i32(a,uint32(l0)+8)
if fu==ft{goto ao
}
fw=fu
ap:if bz!=0{ah=bz
bv=fw
goto aj
}
v=0
f:if v!=0{b=v
goto a
}
im= *_i32(a,uint32(l0)+4)
if im-fB!=4{b=29
goto a
}
fx= *_i32(a,uint32(w)+12)
in= *_i32(a,uint32(l0)+4)
fy=in-fx
if 8<=uint32(fy){goto aq
}
fz=29
ar:b=fz
a:m.G0=w+16
return b
q:bD=26
if c== -1{r=bD
goto b
}
ak= *_i32(a,uint32(l0))
fD= *_i32(a,uint32(ak)+4)
if uint32(fD)<=uint32(c){goto as
}
bH=ak
bI=c
at:fG= *_i32(a,uint32(bH))
fH=0
*_u8(a,uint32(fG+bI))=uint8(fH)
fI= *_i32(a,uint32(l0)+4)
bJ=fI+1
*_i32(a,uint32(l0)+4)=bJ
fJ= *_i32(a,uint32(l0)+8)
am=fJ
bK=bJ
goto r
as:bE=c+1
bF=bE&1048575
if bF!=0{goto au
}
al=0
av:if uint32(al^-1)<=uint32(c){r=bD
goto b
}
bG=Fn25954(m,ak,al+bE)
a=m.M
if bG!=0{r=bG
goto b
}
fE= *_i32(a,uint32(l0)+4)
fF= *_i32(a,uint32(l0))
bH=fF
bI=fE
goto at
au:al=1048576-bF
goto av
s:y=x
goto t
u:bR=0
*_i32(a,uint32(l0)+8)=bR
bS=bR
goto v
x:bT=26
if d== -1{s=bT
goto c
}
ap= *_i32(a,uint32(l0))
fP= *_i32(a,uint32(ap)+4)
if uint32(fP)<=uint32(d){goto aw
}
bX=ap
bY=d
ax:fS= *_i32(a,uint32(bX))
fT=0
*_u8(a,uint32(fS+bY))=uint8(fT)
fU= *_i32(a,uint32(l0)+4)
bZ=fU+1
*_i32(a,uint32(l0)+4)=bZ
fV= *_i32(a,uint32(l0)+8)
ar=fV
b0=bZ
goto y
aw:bU=d+1
bV=bU&1048575
if bV!=0{goto ay
}
aq=0
az:if uint32(aq^-1)<=uint32(d){s=bT
goto c
}
bW=Fn25954(m,ap,aq+bU)
a=m.M
if bW!=0{s=bW
goto c
}
fQ= *_i32(a,uint32(l0)+4)
fR= *_i32(a,uint32(l0))
bX=fR
bY=fQ
goto ax
ay:aq=1048576-bV
goto az
z:A=z
goto A
B:b7=0
*_i32(a,uint32(l0)+8)=b7
b8=b7
goto C
D:f0= *_i32(a,uint32(l0)+8)
B=ca
at=f0
aA:e= *_i32(a,uint32(l0)+4)
if at==0{goto aB
}
aw=at
ci=e
aC:cj=8-aw
if uint32(B)<uint32(cj){goto aD
}
C=cj
aE:ck=C+aw
*_i32(a,uint32(l0)+8)=ck
f8= *_i32(a,uint32(l0))
f9= *_i32(a,uint32(f8))
cl=f9+ci-1
ga=int32(*_u8(a,uint32(cl)))
cm= -1
ax=B-C
cn=8
gb=int32(int64(ga)|int64(int32(int64(cm<<(uint(C)%32))^int64(cm))&int32(uint32(b9)>>(uint(ax)%32))<<(uint(cn-ck)%32)))
*_u8(a,uint32(cl))=uint8(gb)
co= *_i32(a,uint32(l0)+8)
if co==cn{goto aF
}
cq=co
aG:if ax!=0{B=ax
at=cq
goto aA
}
D=0
g:ay=D
goto E
aB:cb=26
if e== -1{D=cb
goto g
}
au= *_i32(a,uint32(l0))
f1= *_i32(a,uint32(au)+4)
if uint32(f1)<=uint32(e){goto aH
}
cf=au
cg=e
aI:f4= *_i32(a,uint32(cf))
f5=0
*_u8(a,uint32(f4+cg))=uint8(f5)
f6= *_i32(a,uint32(l0)+4)
ch=f6+1
*_i32(a,uint32(l0)+4)=ch
f7= *_i32(a,uint32(l0)+8)
aw=f7
ci=ch
goto aC
aH:cc=e+1
cd=cc&1048575
if cd!=0{goto aJ
}
av=0
aK:if uint32(av^-1)<=uint32(e){D=cb
goto g
}
ce=Fn25954(m,au,av+cc)
a=m.M
if ce!=0{D=ce
goto g
}
f2= *_i32(a,uint32(l0)+4)
f3= *_i32(a,uint32(l0))
cf=f3
cg=f2
goto aI
aJ:av=1048576-cd
goto aK
aD:C=B
goto aE
aF:cp=0
*_i32(a,uint32(l0)+8)=cp
cq=cp
goto aG
F:gc= *_i32(a,uint32(l0)+8)
E=cs
az=gc
aL:f= *_i32(a,uint32(l0)+4)
if az==0{goto aM
}
aC=az
cA=f
aN:cB=8-aC
if uint32(E)<uint32(cB){goto aO
}
F=cB
aP:cC=F+aC
*_i32(a,uint32(l0)+8)=cC
gk= *_i32(a,uint32(l0))
gl= *_i32(a,uint32(gk))
cD=gl+cA-1
gm=int32(*_u8(a,uint32(cD)))
cE= -1
aD=E-F
cF=8
gn=int32(int64(gm)|int64(int32(int64(cE<<(uint(F)%32))^int64(cE))&int32(uint32(cr)>>(uint(aD)%32))<<(uint(cF-cC)%32)))
*_u8(a,uint32(cD))=uint8(gn)
cG= *_i32(a,uint32(l0)+8)
if cG==cF{goto aQ
}
cI=cG
aR:if aD!=0{E=aD
az=cI
goto aL
}
G=0
h:aE=G
goto G
aM:ct=26
if f== -1{G=ct
goto h
}
aA= *_i32(a,uint32(l0))
gd= *_i32(a,uint32(aA)+4)
if uint32(gd)<=uint32(f){goto aS
}
cx=aA
cy=f
aT:gg= *_i32(a,uint32(cx))
gh=0
*_u8(a,uint32(gg+cy))=uint8(gh)
gi= *_i32(a,uint32(l0)+4)
cz=gi+1
*_i32(a,uint32(l0)+4)=cz
gj= *_i32(a,uint32(l0)+8)
aC=gj
cA=cz
goto aN
aS:cu=f+1
cv=cu&1048575
if cv!=0{goto aU
}
aB=0
aV:if uint32(aB^-1)<=uint32(f){G=ct
goto h
}
cw=Fn25954(m,aA,aB+cu)
a=m.M
if cw!=0{G=cw
goto h
}
ge= *_i32(a,uint32(l0)+4)
gf= *_i32(a,uint32(l0))
cx=gf
cy=ge
goto aT
aU:aB=1048576-cv
goto aV
aO:F=E
goto aP
aQ:cH=0
*_i32(a,uint32(l0)+8)=cH
cI=cH
goto aR
H:gp= *_i32(a,uint32(l0)+8)
H=cK
aF=gp
aW:g= *_i32(a,uint32(l0)+4)
if aF==0{goto aX
}
aI=aF
cS=g
aY:cT=8-aI
if uint32(H)<uint32(cT){goto aZ
}
I=cT
a0:cU=I+aI
*_i32(a,uint32(l0)+8)=cU
gx= *_i32(a,uint32(l0))
gy= *_i32(a,uint32(gx))
cV=gy+cS-1
gz=int32(*_u8(a,uint32(cV)))
cW= -1
aJ=H-I
cX=8
gA=int32(int64(gz)|int64(int32(int64(cW<<(uint(I)%32))^int64(cW))&int32(uint32(cJ)>>(uint(aJ)%32))<<(uint(cX-cU)%32)))
*_u8(a,uint32(cV))=uint8(gA)
cY= *_i32(a,uint32(l0)+8)
if cY==cX{goto a1
}
c0=cY
a2:if aJ!=0{H=aJ
aF=c0
goto aW
}
J=0
i:aK=J
goto I
aX:cL=26
if g== -1{J=cL
goto i
}
aG= *_i32(a,uint32(l0))
gq= *_i32(a,uint32(aG)+4)
if uint32(gq)<=uint32(g){goto a3
}
cP=aG
cQ=g
a4:gt= *_i32(a,uint32(cP))
gu=0
*_u8(a,uint32(gt+cQ))=uint8(gu)
gv= *_i32(a,uint32(l0)+4)
cR=gv+1
*_i32(a,uint32(l0)+4)=cR
gw= *_i32(a,uint32(l0)+8)
aI=gw
cS=cR
goto aY
a3:cM=g+1
cN=cM&1048575
if cN!=0{goto a5
}
aH=0
a6:if uint32(aH^-1)<=uint32(g){J=cL
goto i
}
cO=Fn25954(m,aG,aH+cM)
a=m.M
if cO!=0{J=cO
goto i
}
gr= *_i32(a,uint32(l0)+4)
gs= *_i32(a,uint32(l0))
cP=gs
cQ=gr
goto a4
a5:aH=1048576-cN
goto a6
aZ:I=H
goto a0
a1:cZ=0
*_i32(a,uint32(l0)+8)=cZ
c0=cZ
goto a2
J:gB= *_i32(a,uint32(l0)+8)
K=c2
aL=gB
a7:h= *_i32(a,uint32(l0)+4)
if aL==0{goto a8
}
aO=aL
da=h
a9:db=8-aO
if uint32(K)<uint32(db){goto ba
}
L=db
bb:dc=L+aO
*_i32(a,uint32(l0)+8)=dc
gJ= *_i32(a,uint32(l0))
gK= *_i32(a,uint32(gJ))
dd=gK+da-1
gL=int32(*_u8(a,uint32(dd)))
de= -1
aP=K-L
df=8
gM=int32(int64(gL)|int64(int32(int64(de<<(uint(L)%32))^int64(de))&int32(uint32(c1)>>(uint(aP)%32))<<(uint(df-dc)%32)))
*_u8(a,uint32(dd))=uint8(gM)
dg= *_i32(a,uint32(l0)+8)
if dg==df{goto bc
}
di=dg
bd:if aP!=0{K=aP
aL=di
goto a7
}
N=0
j:aQ=N
goto K
a8:c3=26
if h== -1{N=c3
goto j
}
aM= *_i32(a,uint32(l0))
gC= *_i32(a,uint32(aM)+4)
if uint32(gC)<=uint32(h){goto be
}
c7=aM
c8=h
bf:gF= *_i32(a,uint32(c7))
gG=0
*_u8(a,uint32(gF+c8))=uint8(gG)
gH= *_i32(a,uint32(l0)+4)
c9=gH+1
*_i32(a,uint32(l0)+4)=c9
gI= *_i32(a,uint32(l0)+8)
aO=gI
da=c9
goto a9
be:c4=h+1
c5=c4&1048575
if c5!=0{goto bg
}
aN=0
bh:if uint32(aN^-1)<=uint32(h){N=c3
goto j
}
c6=Fn25954(m,aM,aN+c4)
a=m.M
if c6!=0{N=c6
goto j
}
gD= *_i32(a,uint32(l0)+4)
gE= *_i32(a,uint32(l0))
c7=gE
c8=gD
goto bf
bg:aN=1048576-c5
goto bh
ba:L=K
goto bb
bc:dh=0
*_i32(a,uint32(l0)+8)=dh
di=dh
goto bd
L:gN= *_i32(a,uint32(l0)+8)
O=dk
aR=gN
bi:i= *_i32(a,uint32(l0)+4)
if aR==0{goto bj
}
aU=aR
ds=i
bk:dt=8-aU
if uint32(O)<uint32(dt){goto bl
}
P=dt
bm:du=P+aU
*_i32(a,uint32(l0)+8)=du
gV= *_i32(a,uint32(l0))
gW= *_i32(a,uint32(gV))
dv=gW+ds-1
gX=int32(*_u8(a,uint32(dv)))
dw= -1
aV=O-P
dx=8
gY=int32(int64(gX)|int64(int32(int64(dw<<(uint(P)%32))^int64(dw))&int32(uint32(dj)>>(uint(aV)%32))<<(uint(dx-du)%32)))
*_u8(a,uint32(dv))=uint8(gY)
dy= *_i32(a,uint32(l0)+8)
if dy==dx{goto bn
}
dA=dy
bo:if aV!=0{O=aV
aR=dA
goto bi
}
Q=0
k:aW=Q
goto M
bj:dl=26
if i== -1{Q=dl
goto k
}
aS= *_i32(a,uint32(l0))
gO= *_i32(a,uint32(aS)+4)
if uint32(gO)<=uint32(i){goto bp
}
dp=aS
dq=i
bq:gR= *_i32(a,uint32(dp))
gS=0
*_u8(a,uint32(gR+dq))=uint8(gS)
gT= *_i32(a,uint32(l0)+4)
dr=gT+1
*_i32(a,uint32(l0)+4)=dr
gU= *_i32(a,uint32(l0)+8)
aU=gU
ds=dr
goto bk
bp:dm=i+1
dn=dm&1048575
if dn!=0{goto br
}
aT=0
bs:if uint32(aT^-1)<=uint32(i){Q=dl
goto k
}
do=Fn25954(m,aS,aT+dm)
a=m.M
if do!=0{Q=do
goto k
}
gP= *_i32(a,uint32(l0)+4)
gQ= *_i32(a,uint32(l0))
dp=gQ
dq=gP
goto bq
br:aT=1048576-dn
goto bs
bl:P=O
goto bm
bn:dz=0
*_i32(a,uint32(l0)+8)=dz
dA=dz
goto bo
N:gZ= *_i32(a,uint32(l0)+8)
R=dC
aX=gZ
bt:j= *_i32(a,uint32(l0)+4)
if aX==0{goto bu
}
a0=aX
dK=j
bv:dL=8-a0
if uint32(R)<uint32(dL){goto bw
}
S=dL
bx:dM=S+a0
*_i32(a,uint32(l0)+8)=dM
g7= *_i32(a,uint32(l0))
g8= *_i32(a,uint32(g7))
dN=g8+dK-1
g9=int32(*_u8(a,uint32(dN)))
dO= -1
a1=R-S
dP=8
ha=int32(int64(g9)|int64(int32(int64(dO<<(uint(S)%32))^int64(dO))&int32(uint32(dB)>>(uint(a1)%32))<<(uint(dP-dM)%32)))
*_u8(a,uint32(dN))=uint8(ha)
dQ= *_i32(a,uint32(l0)+8)
if dQ==dP{goto by
}
dS=dQ
bz:if a1!=0{R=a1
aX=dS
goto bt
}
T=0
l:a2=T
goto O
bu:dD=26
if j== -1{T=dD
goto l
}
aY= *_i32(a,uint32(l0))
g0= *_i32(a,uint32(aY)+4)
if uint32(g0)<=uint32(j){goto bA
}
dH=aY
dI=j
bB:g3= *_i32(a,uint32(dH))
g4=0
*_u8(a,uint32(g3+dI))=uint8(g4)
g5= *_i32(a,uint32(l0)+4)
dJ=g5+1
*_i32(a,uint32(l0)+4)=dJ
g6= *_i32(a,uint32(l0)+8)
a0=g6
dK=dJ
goto bv
bA:dE=j+1
dF=dE&1048575
if dF!=0{goto bC
}
aZ=0
bD:if uint32(aZ^-1)<=uint32(j){T=dD
goto l
}
dG=Fn25954(m,aY,aZ+dE)
a=m.M
if dG!=0{T=dG
goto l
}
g1= *_i32(a,uint32(l0)+4)
g2= *_i32(a,uint32(l0))
dH=g2
dI=g1
goto bB
bC:aZ=1048576-dF
goto bD
bw:S=R
goto bx
by:dR=0
*_i32(a,uint32(l0)+8)=dR
dS=dR
goto bz
P:hb= *_i32(a,uint32(l0)+8)
U=dU
a3=hb
bE:k= *_i32(a,uint32(l0)+4)
if a3==0{goto bF
}
a6=a3
d2=k
bG:d3=8-a6
if uint32(U)<uint32(d3){goto bH
}
V=d3
bI:d4=V+a6
*_i32(a,uint32(l0)+8)=d4
hj= *_i32(a,uint32(l0))
hk= *_i32(a,uint32(hj))
d5=hk+d2-1
hl=int32(*_u8(a,uint32(d5)))
d6= -1
a7=U-V
d7=8
hm=int32(int64(hl)|int64(int32(int64(d6<<(uint(V)%32))^int64(d6))&int32(uint32(dT)>>(uint(a7)%32))<<(uint(d7-d4)%32)))
*_u8(a,uint32(d5))=uint8(hm)
d8= *_i32(a,uint32(l0)+8)
if d8==d7{goto bJ
}
ea=d8
bK:if a7!=0{U=a7
a3=ea
goto bE
}
W=0
m:a8=W
goto Q
bF:dV=26
if k== -1{W=dV
goto m
}
a4= *_i32(a,uint32(l0))
hc= *_i32(a,uint32(a4)+4)
if uint32(hc)<=uint32(k){goto bL
}
dZ=a4
d0=k
bM:hf= *_i32(a,uint32(dZ))
hg=0
*_u8(a,uint32(hf+d0))=uint8(hg)
hh= *_i32(a,uint32(l0)+4)
d1=hh+1
*_i32(a,uint32(l0)+4)=d1
hi= *_i32(a,uint32(l0)+8)
a6=hi
d2=d1
goto bG
bL:dW=k+1
dX=dW&1048575
if dX!=0{goto bN
}
a5=0
bO:if uint32(a5^-1)<=uint32(k){W=dV
goto m
}
dY=Fn25954(m,a4,a5+dW)
a=m.M
if dY!=0{W=dY
goto m
}
hd= *_i32(a,uint32(l0)+4)
he= *_i32(a,uint32(l0))
dZ=he
d0=hd
goto bM
bN:a5=1048576-dX
goto bO
bH:V=U
goto bI
bJ:d9=0
*_i32(a,uint32(l0)+8)=d9
ea=d9
goto bK
R:hn= *_i32(a,uint32(l0)+8)
X=ec
a9=hn
bP:l= *_i32(a,uint32(l0)+4)
if a9==0{goto bQ
}
bc=a9
ek=l
bR:el=8-bc
if uint32(X)<uint32(el){goto bS
}
Y=el
bT:em=Y+bc
*_i32(a,uint32(l0)+8)=em
hv= *_i32(a,uint32(l0))
hw= *_i32(a,uint32(hv))
en=hw+ek-1
hx=int32(*_u8(a,uint32(en)))
eo= -1
bd=X-Y
ep=8
hy=int32(int64(hx)|int64(int32(int64(eo<<(uint(Y)%32))^int64(eo))&int32(uint32(eb)>>(uint(bd)%32))<<(uint(ep-em)%32)))
*_u8(a,uint32(en))=uint8(hy)
eq= *_i32(a,uint32(l0)+8)
if eq==ep{goto bU
}
es=eq
bV:if bd!=0{X=bd
a9=es
goto bP
}
Z=0
n:be=Z
goto S
bQ:ed=26
if l== -1{Z=ed
goto n
}
ba= *_i32(a,uint32(l0))
ho= *_i32(a,uint32(ba)+4)
if uint32(ho)<=uint32(l){goto bW
}
eh=ba
ei=l
bX:hr= *_i32(a,uint32(eh))
hs=0
*_u8(a,uint32(hr+ei))=uint8(hs)
ht= *_i32(a,uint32(l0)+4)
ej=ht+1
*_i32(a,uint32(l0)+4)=ej
hu= *_i32(a,uint32(l0)+8)
bc=hu
ek=ej
goto bR
bW:ee=l+1
ef=ee&1048575
if ef!=0{goto bY
}
bb=0
bZ:if uint32(bb^-1)<=uint32(l){Z=ed
goto n
}
eg=Fn25954(m,ba,bb+ee)
a=m.M
if eg!=0{Z=eg
goto n
}
hp= *_i32(a,uint32(l0)+4)
hq= *_i32(a,uint32(l0))
eh=hq
ei=hp
goto bX
bY:bb=1048576-ef
goto bZ
bS:Y=X
goto bT
bU:er=0
*_i32(a,uint32(l0)+8)=er
es=er
goto bV
T:hz= *_i32(a,uint32(l0)+8)
aa=eu
bf=hz
b0:n= *_i32(a,uint32(l0)+4)
if bf==0{goto b1
}
bi=bf
eC=n
b2:eD=8-bi
if uint32(aa)<uint32(eD){goto b3
}
ab=eD
b4:eE=ab+bi
*_i32(a,uint32(l0)+8)=eE
hH= *_i32(a,uint32(l0))
hI= *_i32(a,uint32(hH))
eF=hI+eC-1
hJ=int32(*_u8(a,uint32(eF)))
eG= -1
bj=aa-ab
eH=8
hK=int32(int64(hJ)|int64(int32(int64(eG<<(uint(ab)%32))^int64(eG))&int32(uint32(et)>>(uint(bj)%32))<<(uint(eH-eE)%32)))
*_u8(a,uint32(eF))=uint8(hK)
eI= *_i32(a,uint32(l0)+8)
if eI==eH{goto b5
}
eK=eI
b6:if bj!=0{aa=bj
bf=eK
goto b0
}
ac=0
o:bk=ac
goto U
b1:ev=26
if n== -1{ac=ev
goto o
}
bg= *_i32(a,uint32(l0))
hA= *_i32(a,uint32(bg)+4)
if uint32(hA)<=uint32(n){goto b7
}
ez=bg
eA=n
b8:hD= *_i32(a,uint32(ez))
hE=0
*_u8(a,uint32(hD+eA))=uint8(hE)
hF= *_i32(a,uint32(l0)+4)
eB=hF+1
*_i32(a,uint32(l0)+4)=eB
hG= *_i32(a,uint32(l0)+8)
bi=hG
eC=eB
goto b2
b7:ew=n+1
ex=ew&1048575
if ex!=0{goto b9
}
bh=0
ca:if uint32(bh^-1)<=uint32(n){ac=ev
goto o
}
ey=Fn25954(m,bg,bh+ew)
a=m.M
if ey!=0{ac=ey
goto o
}
hB= *_i32(a,uint32(l0)+4)
hC= *_i32(a,uint32(l0))
ez=hC
eA=hB
goto b8
b9:bh=1048576-ex
goto ca
b3:ab=aa
goto b4
b5:eJ=0
*_i32(a,uint32(l0)+8)=eJ
eK=eJ
goto b6
W:eL=26
if o== -1{t=eL
goto d
}
bm= *_i32(a,uint32(l0))
hM= *_i32(a,uint32(bm)+4)
if uint32(hM)<=uint32(o){goto cb
}
eP=bm
eQ=o
cc:hP= *_i32(a,uint32(eP))
hQ=0
*_u8(a,uint32(hP+eQ))=uint8(hQ)
hR= *_i32(a,uint32(l0)+4)
eR=hR+1
*_i32(a,uint32(l0)+4)=eR
hS= *_i32(a,uint32(l0)+8)
bo=hS
eS=eR
goto X
cb:eM=o+1
eN=eM&1048575
if eN!=0{goto cd
}
bn=0
ce:if uint32(bn^-1)<=uint32(o){t=eL
goto d
}
eO=Fn25954(m,bm,bn+eM)
a=m.M
if eO!=0{t=eO
goto d
}
hN= *_i32(a,uint32(l0)+4)
hO= *_i32(a,uint32(l0))
eP=hO
eQ=hN
goto cc
cd:bn=1048576-eN
goto ce
Y:ae=ad
goto Z
aa:eZ=0
*_i32(a,uint32(l0)+8)=eZ
e0=eZ
goto ab
ad:e1=26
if p== -1{u=e1
goto e
}
br= *_i32(a,uint32(l0))
hY= *_i32(a,uint32(br)+4)
if uint32(hY)<=uint32(p){goto cf
}
e5=br
e6=p
cg:h1= *_i32(a,uint32(e5))
h2=0
*_u8(a,uint32(h1+e6))=uint8(h2)
h3= *_i32(a,uint32(l0)+4)
e7=h3+1
*_i32(a,uint32(l0)+4)=e7
h4= *_i32(a,uint32(l0)+8)
bt=h4
e8=e7
goto ae
cf:e2=p+1
e3=e2&1048575
if e3!=0{goto ch
}
bs=0
ci:if uint32(bs^-1)<=uint32(p){u=e1
goto e
}
e4=Fn25954(m,br,bs+e2)
a=m.M
if e4!=0{u=e4
goto e
}
hZ= *_i32(a,uint32(l0)+4)
h0= *_i32(a,uint32(l0))
e5=h0
e6=hZ
goto cg
ch:bs=1048576-e3
goto ci
af:ag=af
goto ag
ah:ff=0
*_i32(a,uint32(l0)+8)=ff
fg=ff
goto ai
ak:fh=26
if q== -1{v=fh
goto f
}
bw= *_i32(a,uint32(l0))
ia= *_i32(a,uint32(bw)+4)
if uint32(ia)<=uint32(q){goto cj
}
fl=bw
fm=q
ck:id= *_i32(a,uint32(fl))
ie=0
*_u8(a,uint32(id+fm))=uint8(ie)
ig= *_i32(a,uint32(l0)+4)
fn=ig+1
*_i32(a,uint32(l0)+4)=fn
ih= *_i32(a,uint32(l0)+8)
by=ih
fo=fn
goto al
cj:fi=q+1
fj=fi&1048575
if fj!=0{goto cl
}
bx=0
cm:if uint32(bx^-1)<=uint32(q){v=fh
goto f
}
fk=Fn25954(m,bw,bx+fi)
a=m.M
if fk!=0{v=fk
goto f
}
ib= *_i32(a,uint32(l0)+4)
ic= *_i32(a,uint32(l0))
fl=ic
fm=ib
goto ck
cl:bx=1048576-fj
goto cm
am:ai=ah
goto an
ao:fv=0
*_i32(a,uint32(l0)+8)=fv
fw=fv
goto ap
aq:io=Fn2322(m,fy)
a=m.M
ip= *_i32(a,uint32(l0))
iq= *_i32(a,uint32(ip))
*_i32(a,uint32(iq+fx))=io
fz=0
goto ar
}
func Fn26217(m*base.Module,l0 int32){a:=m.M
var f,j,g,c,k,b,z,d,h,l,A,e,i,n,o,p int32
var B,C,q,r,s,D,E,t,u,v,F,G,w,H,x,I int32
var y int64
f=0
j= *_i32(a,uint32(l0)+20)
if f<j{g=j
}else{g=f
}
c=l0+16
k=l0+4
b=f
for{z= *_i32(a,uint32(l0)+24)
if z<=b{break
}
e=k
i=g
for{if i==0{break
}
n= *_i32(a,uint32(e))
if n==0{break
}
o=b<<2
p= *_i32(a,uint32(n+o))
if p!=0{B= *_i32(a,uint32(p-4))
Fn38023(m,B)
a=m.M
}else{}
C= *_i32(a,uint32(e))
*_i32(a,uint32(C+o))=0
e=e+4
i=i-1
continue
break
}
q= *_i32(a,uint32(l0))
if q!=0{r=b<<2
s= *_i32(a,uint32(q+r))
if s!=0{D= *_i32(a,uint32(s-4))
Fn38023(m,D)
a=m.M
}else{}
E= *_i32(a,uint32(l0))
*_i32(a,uint32(E+r))=0
}else{}
t= *_i32(a,uint32(c))
if t!=0{u=b<<2
v= *_i32(a,uint32(t+u))
if v!=0{F= *_i32(a,uint32(v-4))
Fn38023(m,F)
a=m.M
}else{}
G= *_i32(a,uint32(c))
*_i32(a,uint32(G+u))=0
}else{}
b=b+1
continue
break
}
d=k
h=g
for{if h==0{break
}
l= *_i32(a,uint32(d))
if l!=0{A= *_i32(a,uint32(l-4))
Fn38023(m,A)
a=m.M
}else{}
*_i32(a,uint32(d))=0
d=d+4
h=h-1
continue
break
}
w= *_i32(a,uint32(l0))
if w!=0{H= *_i32(a,uint32(w-4))
Fn38023(m,H)
a=m.M
}else{}
*_i32(a,uint32(l0))=0
x= *_i32(a,uint32(l0)+16)
if x!=0{I= *_i32(a,uint32(x-4))
Fn38023(m,I)
a=m.M
}else{}
y=0
*_i64(a,uint32(c)+8)=y
*_i64(a,uint32(c))=y
return
}
func Fn26798(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var x,y,z,i,d,A,j,k,l,B,n,C,o,c,e,p int32
var q,D,r,E,b,F,f,g,s,h,G,H,t,u,v,I int32
var w int32
_=F
x=int32(*_u8(a,uint32(l1)+4052))
if x!=1{goto a
}
y= *_i32(a,uint32(l0)+uint32(_consts[181]))
z=int32(*_u8(a,uint32(y)+77))
if z!=0{goto b
}
i=3
c:d= *_i32(a,uint32(l1)+4)
A=int32(*_u8(a,uint32(l1)+uint32(_consts[182])))
j=d+A
k= *_i32(a,uint32(l0)+484)
if j<k{goto d
}
l=k
e:B= *_i32(a,uint32(l1)+4048)
n=2
C= *_i32(a,uint32(l1)+8)
o=B-d<<(uint(n)%32)-C<<(uint(n)%32)
c=d
e=0
f:if l<=c{goto a
}
if l2<=e{goto a
}
p=c& -2
q=o+c<<2
D= *_i32(a,uint32(q))
r=int32(*_u8(a,uint32(D)))
if int32(1)<<(uint(r)%32)&2033663!=0{goto g
}
b=16
h:F=base.B2i32(b&255==1)
if b&255==1{goto i
}
f=c
j:if b&255==1{goto k
}
g=b
l:if b&255==1{goto m
}
s=q
n:h= *_i32(a,uint32(s))
G=int32(*_u8(a,uint32(h)+155))
if G&128==0{goto o
}
p:t=int32(*_u8(a,uint32(l1)+uint32(_consts[182])))
u=g&255
if uint32(t)<uint32(u){goto q
}
v=u
r:m.T0[l3].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32))(m,l1,0,f-d,v,0,h,l4,i)
a=m.M
I=m.ExcPending
if I!=0{goto s
}
w=e+1
t:c=f+g&255
e=w
goto f
a:return
b:i=1
goto c
d:l=j
goto e
g:E=int32(*_u8(a,uint32(r)+uint32(_consts[183])))
b=E
goto h
i:f=p
goto j
k:g=2
goto l
m:s=o+p<<2+4
goto n
o:H=int32(*_i8(a,uint32(h)+16))
if H<=0{w=e
goto t
}
goto p
q:v=t
goto r
s:return
}
func Fn27007(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var p,g,q,f,h,c,b,i,r,s,j,d,k,l,t,u int32
var n,e,o int32
p= *_i32(a,uint32(l1)+76)
g=p+l7
q= *_i32(a,uint32(l1)+72)
f=q+l6
h=l4<<2
c= *_i32(a,uint32(h)+uint32(_consts[184]))
b= *_i32(a,uint32(h)+uint32(_consts[185]))
if l5==0{goto d
}
i= *_i32(a,uint32(l0)+4084)
if i<0{goto e
}
if b==0{goto a
}
base.MemoryFill(m,f,l5,b)
a:l= *_i32(a,uint32(l0)+4092)
if 0<=l{goto b
}
t=int32(*_u8(a,uint32(l3)+uint32(_consts[187])))
u= *_i32(a,uint32(l0+l2*1336+24))
n=(t+l>>(uint(u+3)%32))>>2-l7
if c<n{goto f
}
e=n
g:if e!=0{goto h
}
i:o=c-e
if o==0{goto c
}
base.MemoryFill(m,e+g,int32(0),o)
c:return
b:if c==0{goto c
}
base.MemoryFill(m,g,l5,c)
goto c
d:if b==0{goto b
}
base.MemoryFill(m,f,int32(0),b)
goto b
e:r=int32(*_u8(a,uint32(l3)+uint32(_consts[186])))
s= *_i32(a,uint32(l0+l2*1336+20))
j=(r+i>>(uint(s+3)%32))>>2-l6
if b<j{goto j
}
d=j
k:if d!=0{goto l
}
m:k=b-d
if k==0{goto a
}
base.MemoryFill(m,d+f,int32(0),k)
goto a
j:d=b
goto k
l:base.MemoryFill(m,f,l5,d)
goto m
f:e=c
goto g
h:base.MemoryFill(m,g,l5,e)
goto i
}
func Fn29302(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var r,b,k,s,l,t,u,c,f,v,g,w,x,y,z,h int32
var d,e,A,B,C,D,i,n,o,p,E,q,F,j,G int32
r=m.G0
b=r-48
m.G0=b
k= *_i32(a,uint32(l0)+44)
s= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l)+16)
u= *_i32(a,uint32(l))
c=0
f=k+(l7*136+l9<<3)+4
for{if c==16{break
}
G= *_i32(a,uint32(f))
*_i32(a,uint32(b+32+c))=l4+G
c=c+4
f=f+8
continue
break
}
v= *_i32(a,uint32(s)+16)
if l10!=0{g=l10+4
}else{g=b+16
}
w= *_i32(a,uint32(l0)+136)
m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32))(m,u,t,b+32,v,g)
a=m.M
x=m.ExcPending
if x!=0{return
}
y=int32(*_u16(a,uint32(l3)+2))
z=int32(*_u16(a,uint32(l3)))
h=g
d=k+(l7*136+l9<<3)
e=0
for{if e==4{break
}
A=int32(*_u16(a,uint32(d)))
B=A+z
*_u16(a,uint32(b)+12)=uint16(B)
C=int32(*_u16(a,uint32(d+2)))
D=C+y
*_u16(a,uint32(b)+14)=uint16(D)
i= *_i32(a,uint32(h))
n=b+12
o=0
p= *_i32(a,uint32(l5))
if uint32(p)<=uint32(i){j=o
}else{E=Fn29270(m,n,l1)
a=m.M
q=E+i
if uint32(p)<=uint32(q){j=o
}else{if l6!=0{*_i32(a,uint32(l6))=i
}else{}
*_i32(a,uint32(l5))=q
F= *_i32(a,uint32(n))
*_i32(a,uint32(l2))=F
j=1
}
}
if j!=0{*_i32(a,uint32(l8))=l9+e
}else{}
h=h+4
d=d+8
e=e+1
continue
break
}
m.G0=b+48
return
}
func Fn29408(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var j,b,k,l,f,n,c,o,g,d,p,q,h,r,s,t int32
var i,u,v,w,e,x,y int32
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+uint32(_consts[188]))
if l4<k{goto b
}
c:f=0
*_i32(a,uint32(l9))=f
*_i32(a,uint32(l8))=f
a:m.G0=b+16
return
d: *_i32(a,uint32(l8))=2147483647
n= *_i32(a,uint32(l0)+uint32(_consts[190]))
c= *_i32(a,uint32(l6))
o=int32(*_u8(a,uint32(c)+uint32(_consts[191])))
if n&o==0{goto a
}
g=0
*_i32(a,uint32(b)+12)=g
*_i32(a,uint32(b)+8)=g
d=l2+c<<2+20
p= *_i32(a,uint32(d))
*_i32(a,uint32(b))=p
Fn29347(m,b+4,l0,l1,l3,l4,l5,c,b,1,b+12,b+8)
a=m.M
q=m.ExcPending
if q!=0{goto e
}
h= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(l8))
if uint32(h)<uint32(r){goto f
}
g:if l7==0{goto a
}
t=int32(*_i16(a,uint32(b)+4))
i=8
u=base.I32_div_s(t,i)
*_u16(a,uint32(d))=uint16(u)
v=int32(*_i16(a,uint32(b)+6))
w=base.I32_div_s(v,i)
*_u16(a,uint32(d)+2)=uint16(w)
if uint32(l5)<3{goto a
}
e=0
h:if e==16{goto a
}
x= *_i32(a,uint32(e+(l2+4)))
y= *_i32(a,uint32(d))
*_i32(a,uint32(x+c<<2+20))=y
e=e+4
goto h
b:l= *_i32(a,uint32(l0)+uint32(_consts[189]))
if l3<l{goto d
}
goto c
e:return
f: *_i32(a,uint32(l8))=h
s= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l9))=s
goto g
}
func Fn29491(m*base.Module,l0 int32,l1 int32,l2 int32)float64{a:=m.M
var c,b,j,f,t,u,k,g,l,n,o,h,v,w,x,y int32
var d,z,A,B,C,D,E,F,G,H,I int32
var J,K,p,L,e,q,i,r,s float64
_=t
c=0
b= *_i32(a,uint32(l0))
j=int32(*_u8(a,uint32(l0)+uint32(_consts[192])))
f= *_i32(a,uint32(b+j<<2)+uint32(_consts[193]))
t=base.B2i32(c<f)
u=int32(*_u8(a,uint32(l0)+uint32(_consts[194])))
if u==c{goto d
}
if c<f{goto e
}
g=b+45208
f:K= *_f64(a,uint32(g))
if c<f{goto g
}
l=b+45224
h:p= *_f64(a,uint32(l))
n=1
o= *_i32(a,uint32(l0)+uint32(_consts[195]))
if uint32(n)<uint32(o){d=n
goto a
}
h=0
if o!=0{d=h
goto a
}
v=int32(*_u8(a,uint32(l0)+uint32(_consts[196])))
if v!=0{d=h
goto a
}
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+uint32(_consts[197]))
if x==0{d=h
goto a
}
y=int32(*_u8(a,uint32(l0)+uint32(_consts[198])))
d=base.B2i32(y!=1)
a:if d!=0{goto i
}
B=int32(*_u8(a,uint32(l0)+uint32(_consts[200])))
if B==0{goto j
}
k:D= *_i32(a,uint32(l0)+uint32(_consts[202]))
if D!=0{goto c
}
E= *_i32(a,uint32(b)+uint32(_consts[203]))
if E!=0{goto c
}
F= *_i32(a,uint32(l0)+uint32(_consts[204]))
if F!=1{e=p
goto b
}
G= *_i32(a,uint32(l0)+uint32(_consts[205]))
if 20<uint32(G){e=p
goto b
}
c:e=K
b:q=float64(50)
H= *_i32(a,uint32(l0)+uint32(_consts[206]))
I= *_i32(a,uint32(l0)+uint32(_consts[207]))
i=base.F64_mul(e,base.F64_div(base.F64_convert_i32_s(H*I),base.F64_convert_i32_s(l1*l2)))
if base.F64_gt(i,q)!=0{goto l
}
r=i
m:if base.F64_lt(i,float64(0.005))!=0{goto n
}
s=r
o:return s
d:if c<f{goto p
}
k=b+45232
q:J= *_f64(a,uint32(k))
e=J
goto b
p:k=l0+384104
goto q
e:g=l0+384080
goto f
g:l=l0+384096
goto h
i:z=int32(*_u8(a,uint32(b+j)+256))
A=int32(*_u8(a,uint32(z)+uint32(_consts[199])))
L= *_f64(a,uint32(g+A<<3))
e=L
goto b
j:C=int32(*_u8(a,uint32(l0)+uint32(_consts[201])))
if C!=1{goto c
}
goto k
l:r=q
goto m
n:s=float64(0.005)
goto o
}
func Fn29660(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,D,c,d,g,k,E,F,e,G,s,H,t,I int32
var J,K,u,L,v,w,N,x,O,P,Q,R,S,T,U,i int32
var l,n,y,o,z,h,j,p,q,V,A,r,W,X,Y,Z int32
var aa,ab int32
var f int64
B=m.G0
b=B-128
m.G0=b
C= *_i32(a,uint32(l0)+uint32(_consts[181]))
D=int32(*_u8(a,uint32(C)+77))
c= *(*int32)(unsafe.Add(a,_consts[208]))
*_i32(a,uint32(b)+96)=c
f= *(*int64)(unsafe.Add(a,_consts[209]))
*_i64(a,uint32(b)+88)=f
*_i32(a,uint32(b)+80)=c
*_i64(a,uint32(b)+72)=f
*_i32(a,uint32(b)+64)=c
*_i64(a,uint32(b)+56)=f
*_i32(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=f
*_i32(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=f
*_i32(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=f
d=b+116
g=b+104
k= *_i32(a,uint32(l1)+uint32(_consts[210]))
E= *_i32(a,uint32(l1)+uint32(_consts[211]))
F=int32(*_u8(a,uint32(E)+140))
if F&8!=0{goto c
}
*_i32(a,uint32(d))=k
u=16384
*_i32(a,uint32(d)+4)=k+u
L= *_i32(a,uint32(l1)+uint32(_consts[210]))
v=32768
*_i32(a,uint32(d)+8)=L+v
w= *_i32(a,uint32(l1)+uint32(_consts[212]))
*_i32(a,uint32(g))=w
*_i32(a,uint32(g)+4)=w+u
N= *_i32(a,uint32(l1)+uint32(_consts[212]))
x=N+v
d: *_i32(a,uint32(g)+8)=x
O= *_i32(a,uint32(l1)+4)
P= *_i32(a,uint32(l1))
Fn29657(m,l0,l1,b+116,b+56,b+24,b+88)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn29659(m,l0,l1,b+104,b+40,b+8,b+72)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l1)+4048)
T= *_i32(a,uint32(S))
U=int32(*_u8(a,uint32(T)))
i= *_i32(a,uint32(l0)+216)
l=0
if D!=0{goto e
}
n=3
f:y=3
if y<=n{goto g
}
o=n
h:if o<l{goto i
}
z=o
j:h=l1+24
j=l
p=i+1268
k:if j==z{goto b
}
q=4
V= *_i32(a,uint32(p))
A=0
r=base.B2i32(A<j)<<2
W= *_i32(a,uint32(i+1244+r))
X= *_i32(a,uint32(r+(i+1252)))
Y= *_i32(a,uint32(r+(i+1260)))
Z= *_i32(a,uint32(h-q))
aa= *_i32(a,uint32(h))
Fn26793(m,h+q,U,V,W,X,Y,P,O,A,Z,aa)
a=m.M
h=h+1336
j=j+1
p=p+q
goto k
c:e=1
*_i32(a,uint32(d))=int32(uint32(k)>>(uint(e)%32))
G= *_i32(a,uint32(l1)+uint32(_consts[210]))
s=16384
*_i32(a,uint32(d)+4)=int32(uint32(G)>>(uint(e)%32))+s
H= *_i32(a,uint32(l1)+uint32(_consts[210]))
t=32768
*_i32(a,uint32(d)+8)=int32(uint32(H)>>(uint(e)%32))+t
I= *_i32(a,uint32(l1)+uint32(_consts[212]))
*_i32(a,uint32(g))=int32(uint32(I)>>(uint(e)%32))
J= *_i32(a,uint32(l1)+uint32(_consts[212]))
*_i32(a,uint32(g)+4)=int32(uint32(J)>>(uint(e)%32))+s
K= *_i32(a,uint32(l1)+uint32(_consts[212]))
x=int32(uint32(K)>>(uint(e)%32))+t
goto d
a:return
e:n=1
goto f
b:Fn26801(m,l0,l1,b+116,b+88,b+104,b+72)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
m.G0=b+128
return
g:o=y
goto h
i:z=l
goto j
goto b
}
func Fn29830(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,y,z,A,d,B,C,h,n,r,D,o,s,t,p,E int32
var u,q,v,w,c,F,G,H,x,I,J,K,i,j,k,L int32
var N,O,b,e,f,P,Q,l,R int32
g=0
y=m.G0
z=m.G4
if y-z<65536{goto d
}
A=m.G0
m.G0=A-32
d= *_i32(a,uint32(l0)+36)
B= *_i32(a,uint32(d)+64)
C= *_i32(a,uint32(d)+56)
if C<=B{l=g
goto b
}
h= *_i32(a,uint32(l0))
n= *_i32(a,uint32(h))
r=base.B2i32(n==4)|base.B2i32(n==9)
D= *_i32(a,uint32(h)+16)
o= *_i32(a,uint32(h)+20)
s=D+o*l1
t= *_i32(a,uint32(d)+52)
p=0
E= *_i32(a,uint32(d)+24)
if p<E{goto e
}
if l2<=0{b=p
e=g
f=o
goto a
}
if r!=0{goto f
}
u=3
g:q=s+u
v=d
w=g
c=1
h:Fn29970(m,v)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
G= *_i32(a,uint32(l0)+36)
H= *_i32(a,uint32(G)+68)
x=0
I= *(*int32)(unsafe.Add(a,_consts[213]))
J=m.T0[I].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,H,x,t,1,q,x)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
i=J|w
j= *_i32(a,uint32(h)+20)
k= *_i32(a,uint32(l0)+36)
L= *_i32(a,uint32(k)+64)
N= *_i32(a,uint32(k)+56)
if N<=L{b=c
e=i
f=j
goto a
}
O= *_i32(a,uint32(k)+24)
if 0<O{b=c
e=i
f=j
goto a
}
if c<l2{q=q+j
v=k
w=i
c=c+1
goto h
}
b=c
e=i
f=j
a:if 3<uint32(n-7){l=b
goto b
}
if e==0{l=b
goto b
}
P= *(*int32)(unsafe.Add(a,_consts[214]))
m.T0[P].(func(*base.Module,int32,int32,int32,int32,int32))(m,s,r,t,b,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
l=b
b:R=m.G0
m.G0=R+32
return l
d:base.Wasm_trap_unreachable()
for{}
e:b=p
e=g
f=o
goto a
f:u=0
goto g
c:return 0
}
func Fn29833(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,D,E,n,o,d,e,F,f,G,g,H,p,h,I,i int32
var b,c,j,k,q,r,s,J,t,u,K,l,v,w,x,y int32
var z,A,B,L,N,O int32
C=m.G0
D=m.G4
if C-D<65536{goto c
}
E=m.G0
m.G0=E-32
n= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(l0)+32)
d= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(l0)+28)
F= *_i32(a,uint32(l0)+36)
f= *_i32(a,uint32(l1))
G= *_i32(a,uint32(f)+16)
g= *_i32(a,uint32(f)+20)
H= *_i32(a,uint32(l0)+8)
p=G+g*H
h= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(f))
i= *_i32(a,uint32(I<<2)+uint32(_consts[215]))
b= *_i32(a,uint32(l0)+16)
if b<=0{goto b
}
if b!=1{goto d
}
y=n
z=p
A=d
B=e
e:m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32))(m,y,A,B,z,h)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:N= *_i32(a,uint32(l0)+16)
O=m.G0
m.G0=O+32
return N
c:base.Wasm_trap_unreachable()
for{}
d:c=0
j=n
k=p
q=b&2147483646
f:r=c+d
s=c+e
m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32))(m,j,r,s,k,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
t=j+o
u=k+g
m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32))(m,t,r,s,u,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l=c+F
v=u+g
w=t+o
x=q-2
if x!=0{c=l
j=w
k=v
q=x
goto f
}
if b&1==0{goto b
}
y=w
z=v
A=l+d
B=l+e
goto e
a:return 0
}
func Fn29864(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var p,q,c,d,e,r,h,b,i,s,f,t,u,v,w,x int32
var j,k,l,y,n,z,o,A,B,C,D,E,g,F int32
p=0
if l3<=p{goto b
}
q=l2&3
c=l0
d=l4
e=255
r=p
c:if l2<=0{g=e
goto a
}
h=0
if base.B2i32(uint32(l2)<4)==h{goto d
}
l=h
y=e
e:n=c+l
z=q
o=d+l<<2
A=y
f:B=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(o))=uint8(B)
C=1
D=A&B
E=z-C
if E!=0{n=n+C
z=E
o=o+4
A=D
goto f
}
g=D
a:F=r+1
if F!=l3{c=c+l1
d=d+l5
e=g
r=F
goto c
}
return base.B2i32(g!=255)
b:return 0
d:b=d
i=h
s=e
g:f=c+i
t=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(b))=uint8(t)
u=4
v=int32(*_u8(a,uint32(f+1)))
*_u8(a,uint32(b+u))=uint8(v)
w=int32(*_u8(a,uint32(f+2)))
*_u8(a,uint32(b+8))=uint8(w)
x=int32(*_u8(a,uint32(f+3)))
*_u8(a,uint32(b+12))=uint8(x)
j=x&(w&(v&(s&t)))
k=i+u
if l2&2147483644!=k{b=b+16
i=k
s=j
goto g
}
if q==0{g=j
goto a
}
l=k
y=j
goto e
}
func Fn29893(m*base.Module,l0 int32){a:=m.M
var k,l,b,n,c,d,o,e,p,f,q,g,r,s,h,t int32
var u,v,w,x,i,y,z,A,B,C,j,D,E,F,G int32
k= *(*int32)(unsafe.Add(a,_consts[216]))
l=int32(*_u8(a,uint32(l0-33)))
b=k-l
n=int32(*_u8(a,uint32(l0-1)))
c=b+n
d=int32(*_u8(a,uint32(l0-32)))
o=int32(*_u8(a,uint32(c+d)))
*_u8(a,uint32(l0))=uint8(o)
e=int32(*_u8(a,uint32(l0-31)))
p=int32(*_u8(a,uint32(c+e)))
*_u8(a,uint32(l0)+1)=uint8(p)
f=int32(*_u8(a,uint32(l0-30)))
q=int32(*_u8(a,uint32(c+f)))
*_u8(a,uint32(l0)+2)=uint8(q)
g=int32(*_u8(a,uint32(l0-29)))
r=int32(*_u8(a,uint32(c+g)))
*_u8(a,uint32(l0)+3)=uint8(r)
s=int32(*_u8(a,uint32(l0)+31))
h=b+s
t=int32(*_u8(a,uint32(d+h)))
*_u8(a,uint32(l0)+32)=uint8(t)
u=int32(*_u8(a,uint32(h+e)))
*_u8(a,uint32(l0)+33)=uint8(u)
v=int32(*_u8(a,uint32(h+f)))
*_u8(a,uint32(l0)+34)=uint8(v)
w=int32(*_u8(a,uint32(h+g)))
*_u8(a,uint32(l0)+35)=uint8(w)
x=int32(*_u8(a,uint32(l0)+63))
i=b+x
y=int32(*_u8(a,uint32(d+i)))
*_u8(a,uint32(l0)+64)=uint8(y)
z=int32(*_u8(a,uint32(i+e)))
*_u8(a,uint32(l0)+65)=uint8(z)
A=int32(*_u8(a,uint32(i+f)))
*_u8(a,uint32(l0)+66)=uint8(A)
B=int32(*_u8(a,uint32(i+g)))
*_u8(a,uint32(l0)+67)=uint8(B)
C=int32(*_u8(a,uint32(l0)+95))
j=b+C
D=int32(*_u8(a,uint32(d+j)))
*_u8(a,uint32(l0)+96)=uint8(D)
E=int32(*_u8(a,uint32(j+e)))
*_u8(a,uint32(l0)+97)=uint8(E)
F=int32(*_u8(a,uint32(j+f)))
*_u8(a,uint32(l0)+98)=uint8(F)
G=int32(*_u8(a,uint32(j+g)))
*_u8(a,uint32(l0)+99)=uint8(G)
return
}
func Fn30234(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,v,e,f,g,h,w,i,x,y,z,A,B,C,j,b int32
var k,l,s,d,D,n,E,c,F,o,G,H,p,I,q,J int32
var K,L,N,O,P,Q,R,S,t,u int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+28)
if r==0{}else{v= *_i32(a,uint32(l0)+352)
e= *_i32(a,uint32(v)+20)
f=l1
g=l3
h=l4
for{w= *_i32(a,uint32(f))
i=g<<2
x= *_i32(a,uint32(l2)+8)
y= *_i32(a,uint32(i+x))
z= *_i32(a,uint32(l2)+4)
A= *_i32(a,uint32(z+i))
B= *_i32(a,uint32(l2))
C= *_i32(a,uint32(B+i))
j=y
b=w+3
k=C
l=A
s=r
for{d=2
D=int32(*_u8(a,uint32(b-d)))
n=e+D<<(uint(d)%32)
E= *_i32(a,uint32(n)+2048)
c=1
F=int32(*_u8(a,uint32(b-c)))
o=e+F<<(uint(d)%32)
G= *_i32(a,uint32(o)+1024)
H=int32(*_u8(a,uint32(b)))
p=e+H<<(uint(d)%32)
I= *_i32(a,uint32(p))
q=16
J=int32(uint32(E+(G+I))>>(uint(q)%32))
*_u8(a,uint32(k))=uint8(J)
K= *_i32(a,uint32(n)+uint32(_consts[217]))
L= *_i32(a,uint32(o)+uint32(_consts[218]))
N= *_i32(a,uint32(p)+3072)
O=int32(uint32(K+(L+N))>>(uint(q)%32))
*_u8(a,uint32(l))=uint8(O)
P= *_i32(a,uint32(n)+uint32(_consts[219]))
Q= *_i32(a,uint32(o)+uint32(_consts[220]))
R= *_i32(a,uint32(p)+uint32(_consts[217]))
S=int32(uint32(P+(Q+R))>>(uint(q)%32))
*_u8(a,uint32(j))=uint8(S)
t=s-c
if t!=0{j=j+c
b=b+4
k=k+c
l=l+c
s=t
continue
}
break
break
}
u=1
if 2<=h{f=f+4
g=g+u
h=h-u
continue
}
break
break
}
}
}
return
}
func Fn30235(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,v,e,f,g,h,w,i,x,y,z,A,B,C,j,b int32
var k,l,s,d,D,n,E,c,F,o,G,H,p,I,q,J int32
var K,L,N,O,P,Q,R,S,t,u int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+28)
if r==0{}else{v= *_i32(a,uint32(l0)+352)
e= *_i32(a,uint32(v)+20)
f=l1
g=l3
h=l4
for{w= *_i32(a,uint32(f))
i=g<<2
x= *_i32(a,uint32(l2)+8)
y= *_i32(a,uint32(i+x))
z= *_i32(a,uint32(l2)+4)
A= *_i32(a,uint32(z+i))
B= *_i32(a,uint32(l2))
C= *_i32(a,uint32(B+i))
j=y
b=w+1
k=C
l=A
s=r
for{d=2
D=int32(*_u8(a,uint32(b+d)))
n=e+D<<(uint(d)%32)
E= *_i32(a,uint32(n)+2048)
c=1
F=int32(*_u8(a,uint32(b+c)))
o=e+F<<(uint(d)%32)
G= *_i32(a,uint32(o)+1024)
H=int32(*_u8(a,uint32(b)))
p=e+H<<(uint(d)%32)
I= *_i32(a,uint32(p))
q=16
J=int32(uint32(E+(G+I))>>(uint(q)%32))
*_u8(a,uint32(k))=uint8(J)
K= *_i32(a,uint32(n)+uint32(_consts[217]))
L= *_i32(a,uint32(o)+uint32(_consts[218]))
N= *_i32(a,uint32(p)+3072)
O=int32(uint32(K+(L+N))>>(uint(q)%32))
*_u8(a,uint32(l))=uint8(O)
P= *_i32(a,uint32(n)+uint32(_consts[219]))
Q= *_i32(a,uint32(o)+uint32(_consts[220]))
R= *_i32(a,uint32(p)+uint32(_consts[217]))
S=int32(uint32(P+(Q+R))>>(uint(q)%32))
*_u8(a,uint32(j))=uint8(S)
t=s-c
if t!=0{j=j+c
b=b+4
k=k+c
l=l+c
s=t
continue
}
break
break
}
u=1
if 2<=h{f=f+4
g=g+u
h=h-u
continue
}
break
break
}
}
}
return
}
func Fn30983(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,s,t,b,e,i,c,u,v,w,x,y,j,z,k,A int32
var f,l,g,B,C,D,E,h,F,G,H,I,n,o,p,q int32
var d int32
var J,K,L int64
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
b=t-1536
m.G0=b
if l3&16!=0{goto f
}
c=0
u= *_i32(a,uint32(l0)+424)
v= *_i32(a,uint32(l0)+532)
w= *_i32(a,uint32(l0)+492)
x= *_i32(a,uint32(w)+12)
y= *_i32(a,uint32(x))
j=m.T0[y].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b+8,l0,c,c,u,v,c,c,19734)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if j!=0{d=j
goto b
}
k=0
*_u8(a,uint32(b)+76)=uint8(k)
A=1
*_u8(a,uint32(b)+78)=uint8(A)
J= *_i64(a,uint32(l0)+404)
*_i64(a,uint32(b)+1372)=J
K= *_i64(a,uint32(l0)+412)
*_i64(a,uint32(b)+1380)=K
L= *_i64(a,uint32(l0)+544)
*_i64(a,uint32(b)+1504)=base.I64_rotl(L,int64(32))
if l2==k{goto c
}
f=l1
l=l2
g=l4
g:B=Fn30973(m,b+8,f,b+1528,b+1527)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto h
}
o=0
i: *_i32(a,uint32(g))=o
p=1
q=l-p
if q!=0{f=f+p
l=q
g=g+4
goto g
}
c:d=0
b:m.G0=b+1536
return d
e:base.Wasm_trap_unreachable()
for{}
f:if l2==0{goto c
}
e=0
i=l2<<2
if i==e{d=e
goto b
}
base.MemoryFill(m,l4,int32(0),i)
d=e
goto b
a:return 0
h:D= *_i32(a,uint32(b)+12)
E= *_i32(a,uint32(D)+128)
h= *_i32(a,uint32(E)+52)
if h!=0{goto j
}
d:n= *_i32(a,uint32(b)+48)
o=(n+n>>31+32768)& -65536>>16
goto i
j:F= *_i32(a,uint32(h)+4)
G= *_i32(a,uint32(h))
H= *_i32(a,uint32(G)+4)
m.T0[H].(func(*base.Module,int32,int32))(m,F,b+1528)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto d
goto d
}
func Fn31003(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,b,n,o,c,p,d,e,y,i,z,q,A,r int32
var B,j,s,t,k,l,u,C,v,w,x int32
f=0
g= *_i32(a,uint32(l0)+532)
if g==f{goto b
}
h= *_i32(a,uint32(l1))
b= *_i32(a,uint32(g))
if uint32(h)<uint32(b){goto c
}
if b==0{goto a
}
n=b&3
o= *_i32(a,uint32(g)+136)
if 4<=uint32(b){goto d
}
s=f
e:t=s<<2
k=o+t
l=l2+t
u=n
f:C= *_i32(a,uint32(k))
*_i32(a,uint32(l))=C
v=4
w=u-1
if w!=0{k=k+v
l=l+v
u=w
goto f
}
a:if uint32(h)<=uint32(b){goto g
}
x=(h-b)<<2
if x!=0{goto h
}
i: *_i32(a,uint32(l1))=b
return 0
b:return 6
c: *_i32(a,uint32(l1))=b
return 6
d:c=0
p=f
j:d=c+l2
e=c+o
y= *_i32(a,uint32(e))
*_i32(a,uint32(d))=y
i=4
z= *_i32(a,uint32(e+i))
*_i32(a,uint32(d+i))=z
q=8
A= *_i32(a,uint32(e+q))
*_i32(a,uint32(d+q))=A
r=12
B= *_i32(a,uint32(e+r))
*_i32(a,uint32(d+r))=B
j=p+i
if b&-4!=j{c=c+16
p=j
goto j
}
if n==0{goto a
}
s=j
goto e
g: *_i32(a,uint32(l1))=b
return 0
h:base.MemoryFill(m,l2+b<<2,int32(0),x)
goto i
}
func Fn31083(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,o,g,p,q,r,h,s,i,e,d,j,k,f,l int32
var n,t,u int32
b= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(b)))
if c!=255{goto b
}
q=int32(*_u8(a,uint32(b)+3))
r=int32(*_u8(a,uint32(b)+2))
h=8
s=int32(*_u8(a,uint32(b)+1))
i=16
return((q|(r<<(uint(h)%32)|s<<(uint(i)%32)))<<(uint(h)%32)+32768)>>(uint(i)%32)
c:e=b+1
d= *_i32(a,uint32(l0)+8)
switch c-28{case 0:goto d
case 1:goto e
default:}
if uint32(c)<=246{goto f
}
n=base.B2i32(uint32(d)<uint32(e))|base.B2i32(uint32(b+2)<=uint32(d))
if uint32(c)<=250{goto g
}
if n==0{goto h
}
u=int32(*_u8(a,uint32(e)))
return 64148-(u|c<<8)
b:if c!=30{goto c
}
o= *_i32(a,uint32(l0)+8)
g=0
p=Fn31085(m,b,o,g,g)
a=m.M
return p>>16
e:if uint32(b+5)<=uint32(d){goto a
}
if uint32(d)<uint32(e){goto a
}
return 0
d:if uint32(b+3)<=uint32(d){goto i
}
if!(uint32(d)<uint32(e)){return 0
}
i:j=int32(*_u16(a,uint32(b)+1))
k=8
return base.I32_extend16_s(j<<(uint(k)%32)|int32(uint32(j)>>(uint(k)%32)))
a:f= *_i32(a,uint32(b)+1)
l=8
return int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(l)%32))^base.I32_rotr(f,l)
f:return c-139
g:if n!=0{t=int32(*_u8(a,uint32(e)))
return t|c<<8-63124
}
return 0
h:return 0
}
func Fn31291(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,J,K,L,b,l,N,n,O,o,P,Q,e,p,q,r int32
var s,R,S,f,t,u,v,w,d,T,U,V,x,g,W,X int32
var y,Y,h,z,Z,i,A,B,C,D,aa,ab,j,E,F,G int32
var H,ac,I,ad,c,ae,af int32
k=0
J=m.G0
K=m.G4
if J-K<65536{goto c
}
L=m.G0
b=L-16
m.G0=b
l= *_i32(a,uint32(l1)+28)
N= *_i32(a,uint32(l0)+556)
n=m.T0[N].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1734439792,l1,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+12)=n
if n!=0{c=k
goto b
}
o=Fn30819(m,l1,4)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+12)=o
if o!=0{c=k
goto b
}
Q= *_i32(a,uint32(l1)+36)
e= *_i32(a,uint32(l1)+32)
if uint32(e+1)<uint32(Q){goto d
}
r=0
s=e
e: *_i32(a,uint32(l1)+32)=s
R=r&65535
*_u16(a,uint32(l0)+612)=uint16(R)
S= *_i32(a,uint32(l1)+36)
f= *_i32(a,uint32(l1)+32)
if uint32(f+1)<uint32(S){goto f
}
v=0
w=f
g: *_i32(a,uint32(l1)+32)=w
d=v&65535
Fn30821(m,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=int32(*_u16(a,uint32(l0)+612))
if 2<=uint32(U){goto h
}
x=0
g=Fn30786(m,l,4,x,d,x,b+12)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+12)
if X!=0{c=g
goto b
}
y=Fn30819(m,l1,d<<2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+12)=y
if y!=0{c=g
goto b
}
if d!=0{goto i
}
j: *_u16(a,uint32(l0)+614)=uint16(d)
*_i32(a,uint32(l0)+616)=g
Fn30821(m,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=0
b:Fn30730(m,l,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+12)
m.G0=b+16
return af
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:p=int32(*_u16(a,uint32(e)))
q=8
r=p<<(uint(q)%32)|int32(uint32(p)>>(uint(q)%32))
s=e+2
goto e
f:t=int32(*_u16(a,uint32(f)))
u=8
v=t<<(uint(u)%32)|int32(uint32(t)>>(uint(u)%32))
w=f+2
goto g
h:V=0
*_u16(a,uint32(l0)+614)=uint16(V)
*_i32(a,uint32(b)+12)=8
c=k
goto b
i:h=g
z=d
k:Z= *_i32(a,uint32(l1)+36)
i= *_i32(a,uint32(l1)+32)
if uint32(i+1)<uint32(Z){goto l
}
C=0
D=i
m: *_i32(a,uint32(l1)+32)=D
aa=C&65535
*_u16(a,uint32(h))=uint16(aa)
ab= *_i32(a,uint32(l1)+36)
j= *_i32(a,uint32(l1)+32)
if uint32(j+1)<uint32(ab){goto n
}
G=0
H=j
o: *_i32(a,uint32(l1)+32)=H
ac=G&65535
*_u16(a,uint32(h+2))=uint16(ac)
I=z-1
if I!=0{h=h+4
z=I
goto k
}
goto j
l:A=int32(*_u16(a,uint32(i)))
B=8
C=A<<(uint(B)%32)|int32(uint32(A)>>(uint(B)%32))
D=i+2
goto m
n:E=int32(*_u16(a,uint32(j)))
F=8
G=E<<(uint(F)%32)|int32(uint32(E)>>(uint(F)%32))
H=j+2
goto o
}
func Fn31585(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,u,b,f,d,g,h,v,l,c,e,i,w,n,o,p int32
var x,q,j,y,z int32
var A,r,B,s,C,t int64
k= *_i32(a,uint32(l0)+20)
if k!=0{goto d
}
e:A=int64(*_i32(a,uint32(l0)+16))
r=A*base.I64_extend_i32_s(l1)
return base.I32_wrap_i64(int64(uint64(r+r>>63+32768)>>16))
f:b= *_i32(a,uint32(l0)+24)
f=k-1
if uint32(f)<uint32(b){goto g
}
d=f
h:if uint32(f)<=uint32(b){c=d
goto a
}
g=b*20+l0+56
h=b
i:v= *_i32(a,uint32(g))
if v<=l1{goto j
}
c=h
a:if c!=0{goto k
}
b:o=0
*_i32(a,uint32(l0)+24)=o
p= *_i32(a,uint32(l0)+36)
if p<=l1{q=o
goto c
}
x= *_i32(a,uint32(l0)+40)
B=int64(*_i32(a,uint32(l0)+16))
s=B*base.I64_extend_i32_s(l1-p)
return x+base.I32_wrap_i64(int64(uint64(s+s>>63+32768)>>16))
d:u=int32(*_u8(a,uint32(l0)+13))
if u!=0{goto f
}
goto e
g:d=b
goto h
j:l=h+1
if l!=d{g=g+20
h=l
goto i
}
c=d
goto a
c:j=l0+q*20
y= *_i32(a,uint32(j)+40)
C=int64(*_i32(a,uint32(j)+44))
z= *_i32(a,uint32(j)+36)
t=C*base.I64_extend_i32_s(l1-z)
return y+base.I32_wrap_i64(int64(uint64(t+t>>63+32768)>>16))
l: *_i32(a,uint32(l0)+24)=e
q=e
goto c
k:e=c
i=c*20+l0+36
m:w= *_i32(a,uint32(i))
if w<=l1{goto l
}
n=e-1
if n!=0{e=n
i=i-20
goto m
}
goto b
goto b
}
func Fn31711(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,b,e,f,r,s,t,u,g,h,i,j,v,w int32
var x,k,y,z,A,B,c,C,D,l,E,F,n,G,H,I int32
var J,K,L,d int32
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
b=q-16
m.G0=b
e=0
*_i32(a,uint32(b)+12)=e
f=int32(*_u8(a,uint32(l0)+140))
if f&1==e{goto f
}
j=f
g:if j&2==0{goto h
}
i:B= *_i32(a,uint32(l0)+32)
c=B
b:C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+96)
l=m.T0[D].(func(*base.Module,int32,int32,int32)int32)(m,l0,c,b+12)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+12)
if 0<F{goto c
}
n=1
switch l-n{case 0:d=n
goto d
case 1,2:goto j
default:}
c:d=0
d:m.G0=b+16
return d
e:base.Wasm_trap_unreachable()
for{}
f:r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+124)
m.T0[s].(func(*base.Module,int32,int32))(m,l0,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+12)
if 0<u{c=0
goto b
}
g=int32(*_u8(a,uint32(l0)+140))
if g&20==4{goto k
}
h= -12
l:i=h&g|1
*_u8(a,uint32(l0)+140)=uint8(i)
j=i
goto g
a:return 0
k:h= -10
goto l
h:v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+128)
m.T0[w].(func(*base.Module,int32,int32))(m,l0,b+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=0
y= *_i32(a,uint32(b)+12)
if k<y{c=k
goto b
}
z=int32(*_u8(a,uint32(l0)+140))
A=z|6
*_u8(a,uint32(l0)+140)=uint8(A)
goto i
j:G= *_i32(a,uint32(l0)+88)
H= *_i32(a,uint32(l0))
I= *_i32(a,uint32(H)+100)
J=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,l0,c,b+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+12)
if 0<L{goto c
}
d=base.B2i32(l==2)^base.B2i32(G<J)
goto d
}
func Fn31852(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,w,x,y,z,A,B,e,f,l,C,D,E,c,F,g int32
var G,n,o,H,I,h,J,K,L,N,O,P,Q,R,S,T int32
var b,U,V,p,q,W,X,i,Y,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai int32
var aj,d,r,s,j,t,u,k float64
_,_,_=P,R,ad
v=m.G0
w=m.G4
if v-w<65536{goto j
}
x=m.G0
m.G0=x-32
y= *_i32(a,uint32(l4))
if y<=0{goto k
}
e:ai=m.G0
m.G0=ai+32
return l2
j:base.Wasm_trap_unreachable()
for{}
k:z= *_i32(a,uint32(l1)+24)
switch z{case 0,1:goto l
case 2:goto m
default:}
*_i32(a,uint32(l4))=1
goto e
f:B=m.G0
e=B-272
m.G0=e
f= *_i32(a,uint32(l0)+76)
if f==0{goto d
}
*_i32(a,uint32(e)+268)=0
l= *_i32(a,uint32(f))
C= *_i32(a,uint32(l-4))
D= *_i32(a,uint32(C)+4)
E= *(*int32)(unsafe.Add(a,_consts[221]))
if D==E{goto n
}
T= *_i32(a,uint32(l)+12)
b=m.T0[T].(func(*base.Module,int32)int32)(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if b==0{goto d
}
V= *_i32(a,uint32(l4))
if V<=0{goto o
}
b:aa= *_i32(a,uint32(l4))
if aa<=0{goto p
}
g:af= *_i32(a,uint32(b))
ag= *_i32(a,uint32(af)+4)
m.T0[ag].(func(*base.Module,int32))(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d:m.G0=e+272
goto e
l:aj= *_f64(a,uint32(l1)+8)
d=aj
goto f
m:A= *_i32(a,uint32(l1)+8)
d=base.F64_convert_i32_s(A)
goto f
n:c=Fn32116(m,e+8,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=e+268
G= *_i32(a,uint32(g))
if G<=0{goto q
}
c:L= *_i32(a,uint32(e)+268)
if L<=0{goto r
}
s:R=Fn31667(m,c)
a=m.M
S=m.ExcPending
if S==0{goto d
}
a:return 0
t: *_i32(a,uint32(g))=1
goto c
q:r=float64(1.838821689216e+17)
if base.F64_gt(d,r)!=0{goto u
}
s=float64(-1.84303902528e+17)
if base.F64_lt(d,s)!=0{goto v
}
H=Fn34592(m,d)
a=m.M
if H!=0{goto t
}
I=int32(*_u8(a,uint32(c)+140))
j=d
h=I
h: *_f64(a,uint32(c)+128)=j
J=h&240|9
*_u8(a,uint32(c)+140)=uint8(J)
base.MemoryFill(m,c+4,int32(0),int32(120))
K=2
*_u8(a,uint32(c)+124)=uint8(K)
goto c
u:n=int32(*_u8(a,uint32(c)+140))
if n&16!=0{j=r
h=n
goto h
}
*_i32(a,uint32(g))=1
goto c
v:o=int32(*_u8(a,uint32(c)+140))
if o&16!=0{j=s
h=o
goto h
}
*_i32(a,uint32(g))=1
goto c
r:N= *_i32(a,uint32(l0))
O= *_i32(a,uint32(N)+36)
P=m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,c,l2,l3,l4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto s
w: *_i32(a,uint32(l4))=1
goto b
o:t=float64(1.838821689216e+17)
if base.F64_gt(d,t)!=0{goto x
}
u=float64(-1.84303902528e+17)
if base.F64_lt(d,u)!=0{goto y
}
W=Fn34592(m,d)
a=m.M
if W!=0{goto w
}
X=int32(*_u8(a,uint32(b)+140))
k=d
i=X
i: *_f64(a,uint32(b)+128)=k
Y=i&240|9
*_u8(a,uint32(b)+140)=uint8(Y)
base.MemoryFill(m,b+4,int32(0),int32(120))
Z=2
*_u8(a,uint32(b)+124)=uint8(Z)
goto b
x:p=int32(*_u8(a,uint32(b)+140))
if p&16!=0{k=t
i=p
goto i
}
*_i32(a,uint32(l4))=1
goto b
y:q=int32(*_u8(a,uint32(b)+140))
if q&16!=0{k=u
i=q
goto i
}
*_i32(a,uint32(l4))=1
goto b
p:ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(ab)+36)
ad=m.T0[ac].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b,l2,l3,l4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto g
goto g
}
func Fn32145(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,v,b,w,n,c,x,o,y,j,d,z,p,A,e,f int32
var B,q,C,k,g,D,r,E,h,s,t,u,l int32
i=0
v=m.G0
b=v-16
m.G0=b
*_i32(a,uint32(b)+12)=l0
w= *_i32(a,uint32(l2))
if i<w{l=i
}else{n=l0+719162
*_i32(a,uint32(b+12))=n
if 0^base.B2i32(n<l0)!=0{*_i32(a,uint32(l2))=1
l=i
}else{c= *_i32(a,uint32(b)+12)
if 0<=c{x=base.I32_div_u_s(c,int32(146097))
j=x
}else{o= -1
y=base.I32_div_u_s(c^o,int32(146097))
j=y^o
}
d=j*-146097+c
if 0<=d{z=base.I32_div_u_s(d,int32(36524))
e=z
}else{p= -1
A=base.I32_div_u_s(d^p,int32(36524))
e=A^p
}
f=e*-36524+d
if 0<=f{B=base.I32_div_u_s(f,int32(1461))
k=B
}else{q= -1
C=base.I32_div_u_s(f^q,int32(1461))
k=C^q
}
g=k*-1461+f
if 0<=g{D=base.I32_div_u_s(g,int32(365))
h=D
}else{r= -1
E=base.I32_div_u_s(g^r,int32(365))
h=E^r
}
s=4
t=base.B2i32(e!=s)&base.B2i32(h!=s)
if t!=0{u=h*65171+g+1
}else{u=366
}
*_u16(a,uint32(l1))=uint16(u)
l=e*100+j*400+k<<2+h+t
}
}
m.G0=b+16
return l
}
func Fn32157(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var x,g,y,z,h,A,i int32
var j,e,k,B,l,C,f,n,o,a,d,p,q,r,s,t int64
var u,v,w,b int64
Fn33793(m,10,20726)
c=m.M
x=m.ExcPending
if x!=0{goto b
}
g=Fn31756(m,28247144,l0,l1)
c=m.M
y=m.ExcPending
if y!=0{goto b
}
z= *(*int32)(unsafe.Add(c,uint32(l1)))
if z<=0{goto e
}
f:i=0
g:return i
b:return 0
e:if g!=0{i=g
goto g
}
j=base.I64_extend_i32_s(l0)
e=j*235-234
k=19
if 0<=e{goto h
}
l=1
C=base.I64_div_s(e+l,k)
f=C-l
i:n=f*13753+12084
o=base.I64_div_s(n,int64(25920))
a=o+f*29
d=base.I64_rem_s(a,int64(7))
if 6<uint64(d){goto c
}
if int64(1)<<(uint(d)%64)&84==0{goto c
}
b=a+1
a:if uint64(b+2147483648)<=4294967295{goto j
}
*(*int32)(unsafe.Add(c,uint32(l1)))=1
goto f
c:p=n-o*25920
if p<16405{goto d
}
if d!=1{goto d
}
q=12
r=base.I64_rem_s(j*q+17,int64(19))
if r<0{goto k
}
s=q
l:if r<s{goto m
}
t=a
n:b=t
goto a
h:B=base.I64_div_s(e,k)
f=B
goto i
d:if p<23270{b=a
goto a
}
if d!=0{b=a
goto a
}
u=12
v=base.I64_rem_s(base.I64_extend_i32_s(l0-1)*u+17,int64(19))
if v<0{goto o
}
w=u
p:b=a+base.I64_extend_i32_u(base.B2i32(w<=v))
goto a
k:s= -7
goto l
m:t=a+2
goto n
o:w= -7
goto p
j:h=base.I32_wrap_i64(b)
Fn31757(m,28247144,l0,h,l1)
c=m.M
A=m.ExcPending
if A!=0{goto b
}
return h
}
func Fn32743(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,o,p,f,q,r,d,s,c,t,u,g,b,h,i,j int32
var v,k,w,x,y,l,n,z int32
e=int32(*_u8(a,uint32(l0)+8))
o=int32(*_u8(a,uint32(l0)+9))
if o!=0{goto a
}
p= *_i32(a,uint32(l0))
if p!=1{goto a
}
if e&112!=0{goto a
}
f= *_i32(a,uint32(l1)+4)
q=int32(*_u8(a,uint32(l1)+24))
if q!=0{goto d
}
d=f
e:s= *_i32(a,uint32(l0)+4)
if s<=d{goto f
}
*_i32(a,uint32(l0)+4)=d
n=1024
g:z= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=n|z
f:return
a:c=e& -128
t=0
*_u8(a,uint32(l0)+9)=uint8(t)
*_i64(a,uint32(l0))=1
u= *_i32(a,uint32(l1)+12)
switch u{case 0:goto h
default:case 5,7:goto b
case 6:goto i
}
c:l=c|64
j: *_u8(a,uint32(l0)+8)=uint8(l)
n=2592
goto g
d:r= *_i32(a,uint32(l1))
d=f-r+1
goto e
b:g=l0+9
b= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=b
if 2<=b{goto k
}
i=b
j=g
l:v=int32(*_u8(a,uint32(i<<2)+uint32(_consts[222])))
k=1
w=v-k
*_u8(a,uint32(j))=uint8(w)
x= *_i32(a,uint32(l1)+4)
y= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+4)=x-y+k
l=c
goto j
h:if c&255!=0{goto b
}
goto c
i:if c&255!=0{goto c
}
goto b
k:h=b-1
if h!=0{goto m
}
n:i=1
j=l0+b+8
goto l
m:base.MemoryFill(m,g,int32(9),h)
goto n
}
func Fn32753(m*base.Module,l0 int32,l1 float64,l2 int32){a:=m.M
var l,b,c,n,d,o,e,p,q,r,s,g,h,t,i,j int32
var f,u,v,w,x,y int32
var k,z int64
l=m.G0
b=l-48
m.G0=b
k=base.I64_reinterpret_f64(l1)
if 18437736874454810624<=uint64(k<<1){goto c
}
Fn32391(m,l1,b+16,23,b+15,b+8,b+4)
a=m.M
c= *_i32(a,uint32(b)+8)
if c<=34{goto d
}
d=Fn34278(m,c+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e= *_i32(a,uint32(l0))
if d==0{goto e
}
p= *_i32(a,uint32(e)+8)
*_i32(a,uint32(d)+8)=p
z= *_i64(a,uint32(e))
*_i64(a,uint32(d))=z
q=int32(*_u8(a,uint32(l0)+8))
if q!=0{goto f
}
g:s=1
*_u8(a,uint32(l0)+8)=uint8(s)
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0))=d
g=d
h=c
b: *_i32(a,uint32(l0)+60)=h
Fn32738(m,g,b+16,l0+60)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i= *_i32(a,uint32(l0)+80)
if i&1!=0{goto h
}
if i==0{goto i
}
j=16
j: *_i32(a,uint32(l2))=j
i:f= *_i32(a,uint32(l0))
u= *_i32(a,uint32(f)+4)
v= *_i32(a,uint32(b)+4)
w= *_i32(a,uint32(b)+8)
*_i32(a,uint32(f)+4)=u+(v-w)
x=int32(*_u8(a,uint32(f)+8))
y=x|base.I32_wrap_i64(int64(uint64(k)>>56))&128
*_u8(a,uint32(f)+8)=uint8(y)
k:m.G0=b+48
return
c: *_i32(a,uint32(l2))=16
goto k
d:n= *_i32(a,uint32(l0))
g=n
h=34
goto b
a:return
e:g=e
h=c
goto b
f:Fn34280(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto g
h:j=65808
goto j
}
func Fn33233(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var i,o int64
var j,c,k,b,p,e,f,l,q,r,s,t,g,u,d,n int32
var v,h int32
i=int64(uint64(l1)>>32)
j=base.I32_wrap_i64(i)
c=base.I32_wrap_i64(l1)
if l1&281470698455295!=0{goto d
}
k=int32(uint32(c)>>8)&255|int32(uint32(c)>>16)|j
if k!=1{h=k
goto a
}
b:b= *_i32(a,uint32(l0)+44)
if 0<b{goto e
}
f:if-1<=b{goto g
}
h:r=Fn35909(m,l0+40,b+1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto i
}
if r==0{d=b
goto c
}
t= *_i32(a,uint32(l0)+44)
g=t
j: *_i32(a,uint32(l0)+44)=g+1
u= *_i32(a,uint32(l0)+56)
*_i64(a,uint32(u+g<<3))=l1
d=b
c:n=0
v= *_i32(a,uint32(l2))
if n<v{h=n
goto a
}
if 524288<=d{goto k
}
h=d<<13|454
a:return h
d:if l1&1099511627775==83887360{goto l
}
if i!=0{goto b
}
if c&255!=0{goto b
}
return c|194
l:return j|193
e:p= *_i32(a,uint32(l0)+56)
e=p
f=0
m:o= *_i64(a,uint32(e))
if o==l1{goto n
}
l=f+1
if b!=l{e=e+8
f=l
goto m
}
goto f
n:d=f
goto c
g:q= *_i32(a,uint32(l0)+48)
if b<q{g=b
goto j
}
goto h
i:return 0
k: *_i32(a,uint32(l2))=15
return 0
}
func Fn33248(m*base.Module,l0 int32)int32{a:=m.M
var f,G,p,q,H,r,g,b,c,h,i,s,t,I,d,e int32
var j,k,u,v,J,w,x,y,K,l,n,z,o,A,B,C int32
var D,E,F int32
f= *_i32(a,uint32(l0)+156)
G= *_i32(a,uint32(l0)+160)
if f<G{goto a
}
F= -1
b:return F
a:p=l0+f<<4
q=p+56
H= *_i32(a,uint32(q))
r=H-1
*_i32(a,uint32(q))=r
g=p+44
b= *_i32(a,uint32(g))
if r==0{goto c
}
c= *_i32(a,uint32(g)+8)
h=c<<3
i=32-h
s=int32(uint32(b)>>(uint(i)%32))&255
t=l0+c<<2
I= *_i32(a,uint32(t+24))
if uint32(s)<uint32(I){goto d
}
d=t+20
e=i
j=h
k=c
u=b
e:v=4
J= *_i32(a,uint32(d))
w=j-8
x=k-1
if k<v{goto f
}
y=0
g:K= *_i32(a,uint32(d-16))
l=int32(int64(int32(int64(int32(-256)<<(uint(e)%32))|int64(y))&u)|int64(K<<(uint(e)%32)))
n=e+8
z=int32(uint32(l)>>(uint(n)%32))&255
if uint32(J)<=uint32(z){d=d-v
e=n
j=w
k=x
u=l
goto e
}
o=n
A=w
B=x
C=z
D=l
h:if B<4{goto i
}
E=0
j: *_i32(a,uint32(g))=int32(int64(int32(int64(int32(-256)<<(uint(o)%32))|int64(E))&D)|int64((C+1)<<(uint(o)%32)))
F=b
goto b
c: *_i32(a,uint32(l0)+156)=f+1
return b
d:o=i
A=h
B=c
C=s
D=b
goto h
f:y=int32(base.Ui32(int32(-1))>>(uint(j)%32))
goto g
i:E=int32(base.Ui32(int32(-1))>>(uint(A)%32))
goto j
}
func Fn33385(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var u,v,c,b,w,x,l,g,h,i,n,o,p,j,q,k int32
var r,y,z,s,d,A,B,C,D,E,t,F,f,G,H,I int32
var e,J,K,L,N int32
u= *_i32(a,uint32(l3))
if 0<u{goto b
}
if 0<=l2{goto f
}
g: *_i32(a,uint32(l3))=1
return
h: *_i32(a,uint32(l3))=7
return
b:return
c:if l2==1{goto i
}
c=l2
j:b= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(b)+44)
if w==c{goto k
}
l:r=l0+8
if c!=1{goto d
}
y= *_i32(a,uint32(l1))
if y!= -1{goto d
}
z= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(z)+20)
if b==s{goto b
}
d=Fn33168(m,r)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if d==0{goto m
}
Fn33145(m,d,s,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+4)
D=Fn33162(m,C,d,d+56)
a=m.M
*_i32(a,uint32(d)+52)=D
return
f:if l1!=0{goto c
}
if l2==0{goto c
}
goto g
i:v= *_i32(a,uint32(l1))
c=base.B2i32(v!=103)
goto j
k:x= *_i32(a,uint32(b)+40)
l=c<<2
g=0
if l==g{k=g
goto e
}
h=l1
i=x
n=l
n:o=int32(*_u8(a,uint32(h)))
p=int32(*_u8(a,uint32(i)))
if o==p{goto o
}
k=o-p
e:if k==0{goto b
}
goto l
o:j=1
q=n-j
if q!=0{h=h+j
i=i+j
n=q
goto n
}
k=g
goto e
d:E= *_i32(a,uint32(b)+8)
if E<2{goto p
}
t=Fn34278(m,824)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if t==0{goto h
}
f=Fn33144(m,t,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn34825(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(r))=f
I= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+8)=I+1
e=f
q:J= *_i32(a,uint32(l0)+4)
Fn33148(m,e,J,l1,c,l3)
a=m.M
K=m.ExcPending
if K==0{L= *_i32(a,uint32(l0)+4)
N=Fn33162(m,L,e,e+56)
a=m.M
*_i32(a,uint32(e)+52)=N
goto b
}
a:return
m: *_i32(a,uint32(l3))=7
return
p:e=b
goto q
}
func Fn33562(m*base.Module)int32{a:=m.M
var j,k,l,b,n,o,p,e,q,r,s,t,u,v,w,x int32
var y,z,A,f,g,B,C,c,D,E,d,F,G,h,H int32
var i int64
_,_=u,z
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
b= *(*int32)(unsafe.Add(a,_consts[223]))
if b!=0{goto c
}
d:e=0
*(*int32)(unsafe.Add(a,_consts[224]))=e
*(*int32)(unsafe.Add(a,_consts[223]))=e
q=int32(*(*uint8)(unsafe.Add(a,_consts[225])))
if q!=0{goto e
}
f:i=0
*(*int64)(unsafe.Add(a,_consts[227]))=i
*(*int64)(unsafe.Add(a,_consts[228]))=i
g=0
*(*int32)(unsafe.Add(a,_consts[229]))=g
*(*int32)(unsafe.Add(a,_consts[230]))=g
B= *(*int32)(unsafe.Add(a,_consts[231]))
Fn34280(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=0
*(*int32)(unsafe.Add(a,_consts[232]))=c
*(*int32)(unsafe.Add(a,_consts[231]))=c
*(*int32)(unsafe.Add(a,_consts[233]))=c
D= *(*int32)(unsafe.Add(a,_consts[234]))
Fn34280(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=0
*(*int32)(unsafe.Add(a,_consts[235]))=d
*(*int32)(unsafe.Add(a,_consts[234]))=d
*(*int32)(unsafe.Add(a,_consts[236]))=d
F= *(*int32)(unsafe.Add(a,_consts[237]))
Fn34280(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=0
*(*int32)(unsafe.Add(a,_consts[238]))=h
*(*int32)(unsafe.Add(a,_consts[237]))=h
H=m.G0
m.G0=H+32
return 1
b:base.Wasm_trap_unreachable()
for{}
c:n= *_i32(a,uint32(b))
o= *_i32(a,uint32(n)+4)
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p==0{goto d
}
a:return 0
e:r=28248636
s= *(*int32)(unsafe.Add(a,_consts[226]))
t= *_i32(a,uint32(s))
u=m.T0[t].(func(*base.Module,int32)int32)(m,r)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=28248500
x= *(*int32)(unsafe.Add(a,_consts[239]))
y= *_i32(a,uint32(x))
z=m.T0[y].(func(*base.Module,int32)int32)(m,w)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=0
*(*int32)(unsafe.Add(a,_consts[240]))=f
*(*uint8)(unsafe.Add(a,_consts[225]))=uint8(f)
goto f
}
func Fn34091(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var f,a,c,g,h,i,j,k,l,d,e,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
_,_,_,_=r,t,v,x
f=m.G0
a=f-272
m.G0=a
c=Fn34278(m,84)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if c==0{goto b
}
*(*int32)(unsafe.Add(b,uint32(c)+4))=26254004
*(*int32)(unsafe.Add(b,uint32(c)+72))=0
h=2
*(*uint16)(unsafe.Add(b,uint32(c)+8))=uint16(h)
*(*int32)(unsafe.Add(b,uint32(c)+76))=l1
*(*int32)(unsafe.Add(b,uint32(c)))=3
i= *(*int32)(unsafe.Add(b,uint32(l1)))
j= *(*int32)(unsafe.Add(b,uint32(i)+52))
k=m.T0[j].(func(*base.Module,int32)int32)(m,l1)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
d=2
*(*uint16)(unsafe.Add(b,uint32(a)+212))=uint16(d)
e=26254004
*(*int32)(unsafe.Add(b,uint32(a)+208))=e
*(*uint16)(unsafe.Add(b,uint32(a)+148))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(a)+144))=e
*(*uint16)(unsafe.Add(b,uint32(a)+84))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(a)+80))=e
Fn33969(m,k,a+208,a+144,a+80,a+79)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
o=2
*(*uint16)(unsafe.Add(b,uint32(a)+16))=uint16(o)
*(*int32)(unsafe.Add(b,uint32(a)+12))=26254004
Fn33970(m,a+208,a+144,a+80,a+12)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn34092(m,l0,a+12,a+208,a+144,a+80,c,l2)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn35521(m,a+12)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn35521(m,a+80)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn35521(m,a+144)
b=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn35521(m,a+208)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
c:m.G0=a+272
return
a:return
b: *(*int32)(unsafe.Add(b,uint32(l3)))=7
goto c
}
func Fn34479(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aa,e,s,t,ab,j,u,v,ac,w,ad,x,b,y,c,k int32
var f,ae,z,A,af,B,g,C,D,l,E,F,G,H,n,I int32
var J,ag,o,p,K,L,N,ah,O,ai,P,d,h,aj,Q,R int32
var ak,S,i,T,U,q,V,W,X,Y,r,Z,al int32
aa=m.G0
e=aa-16
m.G0=e
if l1!=0{*_i32(a,uint32(l1)+4)=l2
if l2<16{b=l2
}else{s=15
t=l2-s
ab= *_i32(a,uint32(l0)+16)
j=int32(*_i16(a,uint32(l0)+12))
if j<0{u=ab
}else{u=j>>5
}
if uint32(u)<=uint32(t){b=s
}else{v=14
ac= *_i32(a,uint32(l0)+24)
if j&2!=0{w=l0+v
}else{w=ac
}
ad=int32(*_u16(a,uint32(t<<1+w)))
if ad&64512==56320{x=v
}else{x=15
}
b=x
}
}
y=8
c=l0+y
k=l2-b
f=l1+y
ae= *_i32(a,uint32(c)+16)
z=int32(*_u16(a,uint32(c)+4))
if z&2!=0{A=l0+14
}else{A=ae
}
af= *_i32(a,uint32(c)+8)
B=base.I32_extend16_s(z)
if B<0{g=af
}else{g=B>>5
}
if k<g{C=k
}else{C=g
}
D=0
if D<=k{l=C
}else{l=D
}
E=A+l<<1
if f==E{}else{F=g-l
if b<F{G=b
}else{G=F
}
H=0
if H<=b{n=G
}else{n=H
}
if n<=0{}else{I=n<<1
if I==0{}else{base.MemoryCopy(m,f,E,I)
}
}
}
*_i32(a,uint32(e)+12)=f
J=0
*_u16(a,uint32(f+b<<1))=uint16(J)
ag= *_i32(a,uint32(l0)+16)
o=int32(*_i16(a,uint32(l0)+12))
if o<J{p=ag
}else{p=o>>5
}
K=p-l2
if K<16{d=K
}else{L=l2+14
if uint32(p)<=uint32(L){d=15
}else{N=14
ah= *_i32(a,uint32(l0)+24)
if o&2!=0{O=l0+N
}else{O=ah
}
ai=int32(*_u16(a,uint32(L<<1+O)))
if ai&64512==55296{P=N
}else{P=15
}
d=P
}
}
h=l1+40
aj= *_i32(a,uint32(c)+16)
Q=int32(*_u16(a,uint32(c)+4))
if Q&2!=0{R=l0+14
}else{R=aj
}
ak= *_i32(a,uint32(c)+8)
S=base.I32_extend16_s(Q)
if S<0{i=ak
}else{i=S>>5
}
if l2<i{T=l2
}else{T=i
}
U=0
if U<=l2{q=T
}else{q=U
}
V=R+q<<1
if h==V{}else{W=i-q
if d<W{X=d
}else{X=W
}
Y=0
if Y<=d{r=X
}else{r=Y
}
if r<=0{}else{Z=r<<1
if Z==0{}else{base.MemoryCopy(m,h,V,Z)
}
}
}
*_i32(a,uint32(e)+8)=h
al=0
*_u16(a,uint32(h+d<<1))=uint16(al)
}else{}
m.G0=e+16
return
}
func Fn34567(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,C,D,e,k,l,E,d,n,o,b,c,F,G,H,I int32
var J,f,K,p,L,q,r,h,s,t,N,i,u,v,O,w int32
var P,x,Q,g,R,j,S,y,z,A,T,U,V,W,X int32
_=V
B=m.G0
C=m.G4
if B-C<65536{goto c
}
D=m.G0
m.G0=D-32
e=l1
d:k=int32(*_u16(a,uint32(e)+2))
l=int32(*_u16(a,uint32(e)))
if l&1!=0{goto e
}
d=k
n=4
f:o=1
b=int32(uint32(d)>>(uint(o)%32))
if d&o!=0{goto g
}
h:V=Fn35407(m,l2,b)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if 0<=base.I32_extend16_s(l){e=e+n
goto d
}
X=m.G0
m.G0=X+32
return
c:base.Wasm_trap_unreachable()
for{}
e:E=int32(*_u16(a,uint32(e)+4))
d=E|k&63<<16
n=6
goto f
g:c= *_i32(a,uint32(l0)+32)
F= *_i32(a,uint32(c)+4)
if uint32(d)<=131071{goto i
}
if uint32(d)<=2228223{goto j
}
Q= *_i32(a,uint32(c)+12)
g=Q-1
a:R= *_i32(a,uint32(l0)+36)
j=int32(*_u16(a,uint32(F+g<<1)))
S=int32(*_u16(a,uint32(l0)+22))
y=int32(*_u16(a,uint32(l0)+26))
if uint32(j)<uint32(y){goto k
}
z=S+(j-y)
l:A=R+z&65534
T=int32(*_u16(a,uint32(A)))
Fn34567(m,l0,A+T&31<<1+2,l2)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
goto h
i:G= *_i32(a,uint32(c))
H=int32(*_u16(a,uint32(G+int32(uint32(d)>>6)&65534)))
g=H+b&63
goto a
j:I= *_i32(a,uint32(c)+16)
if I<=b{goto m
}
f= *_i32(a,uint32(c))
K=int32(*_u8(a,uint32(c)+22))
if K!=0{goto n
}
p=2040
o:L=int32(*_u16(a,uint32(f+b>>14<<1+p)))
q=int32(*_i16(a,uint32(f+int32(uint32(b)>>8)&62+L<<1)))
r=q&65535
h=int32(uint32(b)>>4)
s=h&31
if 0<=q{goto p
}
i=1
u=2
v=f+r&32767<<(uint(i)%32)+h&24<<(uint(i)%32)+int32(uint32(s)>>(uint(u)%32))&6
O=int32(*_u16(a,uint32(v)))
w=h&7<<(uint(i)%32)
P=int32(*_u16(a,uint32(v+w)+2))
x=O<<(uint(w+u)%32)&196608|P
q:g=x+b&15
goto a
m:J= *_i32(a,uint32(c)+12)
g=J-2
goto a
n:p=128
goto o
p:t=1
N=int32(*_u16(a,uint32(f+s<<(uint(t)%32)+r<<(uint(t)%32))))
x=N
goto q
k:z=j
goto l
b:return
}
func Fn34708(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,b,n,o,p,e,q,f,c,g,r,s,t,u int32
var d,h,i,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S int32
_,_,_,_,_,_,_,_,_,_,_=v,x,z,B,D,F,H,J,L,O,Q
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
*_i32(a,uint32(l0))=25985944
b= *_i32(a,uint32(l0)+720)
if b!=0{goto c
}
d:e= *_i32(a,uint32(l0)+724)
if e!=0{goto e
}
f:f= *_i32(a,uint32(l0)+712)
if 0<f{goto g
}
h:v=Fn35414(m,l0+2096)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn35414(m,l0+1944)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn35414(m,l0+1792)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn35414(m,l0+1640)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn35414(m,l0+1488)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn35414(m,l0+1336)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn35414(m,l0+1184)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn35414(m,l0+1032)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn35414(m,l0+880)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn35414(m,l0+728)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn35521(m,l0+40)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=m.G0
m.G0=S+32
return l0
b:base.Wasm_trap_unreachable()
for{}
c:n= *_i32(a,uint32(b))
o= *_i32(a,uint32(n)+4)
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p==0{goto d
}
a:return 0
e:Fn35245(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+724)=0
goto f
g:c=f
i:g= *_i32(a,uint32(l0+312+c<<2))
if g!=0{goto j
}
d=c
k:h=1
i=d-h
*_i32(a,uint32(l0)+712)=i
if h<d{c=i
goto i
}
goto h
j:r=Fn34700(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn33742(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+712)
d=u
goto k
}
func Fn35051(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,c,d int32
if 2<l5{goto b
}
if l5!=0{goto d
}
if l4<=8202{goto e
}
switch l4-8203{case 0,1,2,3,4,31,32,33,34,35:goto a
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30:goto c
default:}
if l4==12644{goto a
}
c:b=l4& -16
if b==8288{goto a
}
if b==65024{goto a
}
if l4==65279{goto a
}
if l4==65440{goto a
}
if l4&-4096==917504{goto a
}
if uint32(l4-119155)<8{goto a
}
if uint32(l4-65520)<9{goto a
}
if l4&-4!=113824{goto d
}
a: *_i32(a,uint32(l6))=0
return
b:return
d:if l0!=0{goto f
}
g: *_i32(a,uint32(l6))=0
Fn35039(m,l1,l6)
a=m.M
d=m.ExcPending
if d!=0{goto h
}
goto b
e:if l4<=6067{goto i
}
if uint32(l4-6155)<5{goto a
}
if 2<=uint32(l4-6068){goto c
}
goto a
i:if l4<=4446{goto j
}
if 2<=uint32(l4-4447){goto c
}
goto a
j:if l4==173{goto a
}
if l4==847{goto a
}
if l4!=1564{goto c
}
goto a
f:if l5!=0{goto b
}
c=int32(*_u8(a,uint32(l0)))
if c!=105{goto b
}
goto g
h:return
}
func Fn35183(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b int32
if uint32(l0-192)<=127{goto c
}
if uint32(l0-592)<128{goto d
}
if uint32(l0-880)<128{goto e
}
if uint32(l0-1328)<128{goto f
}
if uint32(l0-12352)<128{goto g
}
if uint32(l0-12448)<128{goto h
}
if uint32(l0-65376)<128{goto i
}
c= -1
if uint32(l0)<128{b=c
goto a
}
if uint32(l0-118784)<12288{goto b
}
if uint32(l0)<13312{goto b
}
if l0&-16384!=65536{goto j
}
b: *_i32(a,uint32(l1))=l0&130944
return int32(uint32(l0)>>7)
c: *_i32(a,uint32(l1))=192
return 249
d: *_i32(a,uint32(l1))=592
return 250
e: *_i32(a,uint32(l1))=880
return 251
f: *_i32(a,uint32(l1))=1328
return 252
g: *_i32(a,uint32(l1))=12352
return 253
h: *_i32(a,uint32(l1))=12448
return 254
i: *_i32(a,uint32(l1))=65376
return 255
a:return b
j:if l0==65279{b=c
goto a
}
if 8175<uint32(l0-57344){b=c
goto a
}
*_i32(a,uint32(l1))=l0&65408
b=int32(uint32(l0-44032)>>7)
goto a
}
func Fn35307(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var c,b,q,d,f,r,g,s,h,t,i,e,u,v,j,k int32
var w,l,x,n,o,y int32
var p int64
c=m.G0
b=c+ -64
m.G0=b
q= *_i32(a,uint32(l6))
if 0<q{goto a
}
d=0
*_u8(a,uint32(b)+60)=uint8(d)
*_u8(a,uint32(b)+52)=uint8(d)
*_u8(a,uint32(b)+48)=uint8(d)
*_u8(a,uint32(b)+40)=uint8(d)
*_u8(a,uint32(b)+36)=uint8(d)
*_u8(a,uint32(b)+28)=uint8(d)
*_u8(a,uint32(b)+24)=uint8(d)
*_u8(a,uint32(b)+16)=uint8(d)
if l1!=0{goto b
}
c:if l2!=0{goto d
}
e:if l3!=0{goto f
}
g:if l4==0{goto h
}
e=c+ -48
*_i32(a,uint32(e)+4)=l4
*_i32(a,uint32(e))=25895284
u=1
*_u8(a,uint32(b)+24)=uint8(u)
v=int32(*_u8(a,uint32(b)+36))
j=e
k=v
i:p= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+8)=p
*_i64(a,uint32(b))=p
w=int32(*_u8(a,uint32(b)+60))
if w!=0{goto j
}
l=0
k:x=int32(*_u8(a,uint32(b)+48))
if x!=0{goto l
}
n=0
m:if k&1!=0{goto n
}
o=0
o:Fn35303(m,b,l,n,o,j,l5,l6)
a=m.M
y=m.ExcPending
if y!=0{goto p
}
a:m.G0=b- -64
return
b:f=c+ -12
*_i32(a,uint32(f)+4)=l1
*_i32(a,uint32(f))=25895284
r=1
*_u8(a,uint32(b)+60)=uint8(r)
goto c
d:g=c+ -24
*_i32(a,uint32(g)+4)=l2
*_i32(a,uint32(g))=25895284
s=1
*_u8(a,uint32(b)+48)=uint8(s)
goto e
f:h=c+ -36
*_i32(a,uint32(h)+4)=l3
*_i32(a,uint32(h))=25895284
t=1
*_u8(a,uint32(b)+36)=uint8(t)
goto g
h:i=0
j=i
k=base.B2i32(l3!=i)
goto i
j:l=c+ -12
goto k
l:n=c+ -24
goto m
n:o=c+ -36
goto o
p:return
}
func Fn35426(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,I,l,x,y,J,n,o,K,p,c,z,d,q,A,L int32
var N,O,B,P,b,C,h,r,D,s,Q,R,S,T,t,U int32
var u,e,V,E,F,i,G,v,W,j,k,H,f,w int32
_=W
g=0
I= *_i32(a,uint32(l1)+8)
l=int32(*_i16(a,uint32(l1)+4))
if l<g{goto f
}
x=l>>5
g:switch x-1{case 0:goto h
case 1:goto i
default:}
j:A= *_i32(a,uint32(l0)+44)
if A==0{w=g
goto c
}
L=Fn35887(m,A,l1)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
return base.B2i32(0<=L)
c:return w
e:C= *_i32(a,uint32(l0)+24)
if C==0{goto k
}
s=C
l:Q= *_i32(a,uint32(s))
R= *_i32(a,uint32(Q)+8)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,s,b)
a=m.M
T=m.ExcPending
if T!=0{goto d
}
return S
h:O= *_i32(a,uint32(l1)+16)
if l&2!=0{goto m
}
B=O
n:P=int32(*_u16(a,uint32(B)))
b=P
goto e
i:y=0
J= *_i32(a,uint32(l1)+8)
n=int32(*_i16(a,uint32(l1)+4))
if n<y{goto o
}
o=n>>5
p:if uint32(o)<=uint32(y){d=65535
goto a
}
K= *_i32(a,uint32(l1)+16)
if n&2!=0{goto q
}
p=K
r:c=int32(*_u16(a,uint32(p+0)))
if c&63488!=55296{d=c
goto a
}
if c&1024==0{goto s
}
d=c
a:q=d
t:if 65535<q{b=q
goto e
}
goto j
f:x=I
goto g
o:o=J
goto p
q:p=l1+6
goto r
s:if 1==o{d=c
goto a
}
z=int32(*_u16(a,uint32(p+2)))
if z&64512!=56320{d=c
goto a
}
q=c<<10+z-56613888
goto t
d:return 0
m:B=l1+6
goto n
u:if 1114111<uint32(b){w=g
goto c
}
t= *_i32(a,uint32(h)+8)
U= *_i32(a,uint32(t))
if b<U{f=g
goto b
}
u= *_i32(a,uint32(h)+16)
e=u-1
if u<2{f=e
goto b
}
V= *_i32(a,uint32(t+u<<2-8))
if V<=b{f=e
goto b
}
E=int32(uint32(e)>>1)
if E==0{f=e
goto b
}
F=0
i=E
G=e
v:v= *_i32(a,uint32(t+i<<2))
W=base.B2i32(b<v)
if b<v{goto w
}
j=i
x:if b<v{goto y
}
k=G
z:H=int32(uint32(j+k)>>1)
if j!=H{F=j
i=H
G=k
goto v
}
f=k
b:w=f&1
goto c
k:h=l0
A:r= *_i32(a,uint32(h)+48)
if r==0{goto u
}
D= *_i32(a,uint32(r)+28)
if D==0{h=r+4
goto A
}
s=D
goto l
w:j=F
goto x
y:k=i
goto z
}
func Fn35937(m*base.Module,l0 int32)int32{g:=m.M
var p,d,e,f,h,u,l,i,a,q,n,r,b,s,o,j int32
var k,t,c int32
p=0
d=p
e=p
f:f= -1
h=int32(*(*uint8)(unsafe.Add(g,uint32(l0+d))))
if h!=92{goto g
}
l=d+1
i=int32(*(*uint8)(unsafe.Add(g,uint32(l0+l))))
if i==0{c=f
goto a
}
a=base.I32_extend8_s(i)
q=a-48
if uint32(q)<10{n=q
goto c
}
if uint32(a-65)<=5{goto h
}
if a<87{goto d
}
if 5<uint32(a-97){goto d
}
n=a-87
c:r=d+2
b=int32(*(*int8)(unsafe.Add(g,uint32(l0+r))))
s=b-48
if uint32(s)<10{o=s
goto e
}
if uint32(b-65)<=5{goto i
}
if b<87{c=f
goto a
}
if uint32(b-103)<4294967290{c=f
goto a
}
o=b-87
e:j=o+n<<4
k=r
b: *(*uint8)(unsafe.Add(g,uint32(l0+e)))=uint8(j)
t=1
d=k+t
e=e+t
goto f
j:return c
a:goto j
g:if uint32(h-40)<3{c=f
goto a
}
if h!=0{j=h
k=d
goto b
}
u=0
*(*uint8)(unsafe.Add(g,uint32(l0+e)))=uint8(u)
c=e
goto a
d:if uint32(i-40)<3{goto k
}
if i!=92{c=f
goto a
}
j=a
k=l
goto b
h:n=a-55
goto c
i:o=b-55
goto e
k:j=a
k=l
goto b
}
func Fn36066(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var v,a,c,i,j,k,l,d,w,e,n,f,o,p,q,g int32
var r,s,t,x,y,z,u,h,A int32
v=m.G0
a=v-16
m.G0=a
if l1!=0{goto d
}
Fn37790(m,9260458,9132107,271,8846852)
b=m.M
A=m.ExcPending
if A!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:c=Fn37997(m,l1)
b=m.M
if 2147483638<uint32(c){h= -1
goto c
}
*(*uint8)(unsafe.Add(b,uint32(a)+15))=uint8(c)
i=a+15
if uint32(c)<128{goto e
}
j=int32(uint32(c)>>8)
if j==0{d=a+14
goto b
}
*(*uint8)(unsafe.Add(b,uint32(a)+14))=uint8(j)
k=int32(uint32(c)>>16)
if k==0{d=a+13
goto b
}
*(*uint8)(unsafe.Add(b,uint32(a)+13))=uint8(k)
l=int32(uint32(c)>>24)
if l==0{d=a+12
goto b
}
*(*uint8)(unsafe.Add(b,uint32(a)+12))=uint8(l)
d=a+11
b:w=i-d^128
*(*uint8)(unsafe.Add(b,uint32(d)))=uint8(w)
e=d
f:if l2== -1{goto g
}
n=l2
h:f=n
o=e
p=a-e+16
i:q=1
g=o-q
*(*uint8)(unsafe.Add(b,uint32(g)))=uint8(f)
r=p+q
s=int32(uint32(f)>>8)
if s!=0{f=s
o=g
p=r
goto i
}
t=Fn36068(m,l0,g,r)
b=m.M
x=m.ExcPending
if x!=0{goto a
}
if t<0{h= -1
goto c
}
y=Fn36068(m,l0,l1,c)
b=m.M
z=m.ExcPending
if z!=0{goto a
}
if y<0{goto j
}
u=t+c
k:h=u
c:m.G0=a+16
return h
e:e=i
goto f
g:n=4
goto h
a:return 0
j:u= -1
goto k
}
func Fn36206(m*base.Module,l0 int32){a:=m.M
var af,ag,ah,b,ai,o,aj,ak,al,am,c,an,p,ao,u,ap int32
var aq,v,ar,as,at,w,x,y,au,z,h,av,aw,ax,ay,az int32
var A,aA,aB,B,aC,aD,aE,aF,d,aG,q,aH,C,aI,aJ,D int32
var aK,aL,aM,E,F,G,aN,H,i,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,e,aY,r,aZ,I,a0,a1,J,a2,a3,a4,K,L int32
var N,a5,O,j,a6,a7,a8,a9,ba,P,bb,bc,bd,f,be,s int32
var bf,Q,bg,bh,R,bi,bj,bk,S,T,U,bl,V,k,bm,bn int32
var bo,bp,bq,W,X,br,Y,l,bs,bt,bu,bv,bw,g,bx,t int32
var by,Z,bz,bA,aa,bB,bC,bD,ab,ac,ad,bE,ae,n,bF,bG int32
var bH,bI,bJ,bK,bL,bM int32
af=m.G0
ag=m.G4
if af-ag<65536{goto s
}
ah=m.G0
m.G0=ah-32
b=l0
m:ai= *_i32(a,uint32(b))
switch ai-4{case 0:goto g
case 1:goto t
case 2:goto u
case 3,4:goto v
case 5:goto w
default:}
a:bM=m.G0
m.G0=bM+32
return
s:base.Wasm_trap_unreachable()
for{}
g:bL= *_i32(a,uint32(b)+12)
b=bL
goto m
w:X= *_i32(a,uint32(b)+4)
if X&8!=0{goto a
}
*_i32(a,uint32(b)+4)=X|8
br= *_i32(a,uint32(b)+32)
Y=1
*_i32(a,uint32(b)+32)=br+Y
l= *_i32(a,uint32(b)+12)
bs= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=bs|128
bt= *_i32(a,uint32(l)+28)
*_i32(a,uint32(l)+28)=bt+Y
bu=m.G0
bv=m.G4
if bu-bv<65536{goto x
}
bw=m.G0
m.G0=bw-32
g=l
n:bx= *_i32(a,uint32(g))
switch bx-4{case 0:goto h
case 1:goto y
case 2:goto z
case 3,4:goto A
case 5:goto B
default:}
b:bJ=m.G0
m.G0=bJ+32
bK= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=bK& -9
goto a
t:aB= *_i32(a,uint32(b)+16)
switch aB{case 0:goto C
default:goto g
case 3:goto D
}
u:aA= *_i32(a,uint32(b)+16)
if 16<=aA{goto a
}
goto g
v:o=b
E:aj= *_i32(a,uint32(o)+12)
ak=m.G0
al=m.G4
if ak-al<65536{goto F
}
am=m.G0
m.G0=am-32
c=aj
o:an= *_i32(a,uint32(c))
switch an-4{case 0:goto i
case 1:goto G
case 2:goto H
case 3,4:goto I
case 5:goto J
default:}
c:az=m.G0
m.G0=az+32
A= *_i32(a,uint32(o)+16)
if A!=0{o=A
goto E
}
goto a
F:base.Wasm_trap_unreachable()
for{}
i:ay= *_i32(a,uint32(c)+12)
c=ay
goto o
J:y= *_i32(a,uint32(c)+4)
if y&8!=0{goto c
}
*_i32(a,uint32(c)+4)=y|8
au= *_i32(a,uint32(c)+32)
z=1
*_i32(a,uint32(c)+32)=au+z
h= *_i32(a,uint32(c)+12)
av= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=av|128
aw= *_i32(a,uint32(h)+28)
*_i32(a,uint32(h)+28)=aw+z
Fn36206(m,h)
a=m.M
ax= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=ax& -9
goto c
G:aq= *_i32(a,uint32(c)+16)
switch aq{case 0:goto K
default:goto i
case 3:goto L
}
H:ap= *_i32(a,uint32(c)+16)
if 16<=ap{goto c
}
goto i
I:p=c
M:ao= *_i32(a,uint32(p)+12)
Fn36206(m,ao)
a=m.M
u= *_i32(a,uint32(p)+16)
if u!=0{p=u
goto M
}
goto c
L:at= *_i32(a,uint32(c)+12)
Fn36206(m,at)
a=m.M
w= *_i32(a,uint32(c)+20)
if w!=0{goto N
}
O:x= *_i32(a,uint32(c)+24)
if x!=0{c=x
goto o
}
goto c
K:v= *_i32(a,uint32(c)+4)
if v&8!=0{goto c
}
*_i32(a,uint32(c)+4)=v|8
ar= *_i32(a,uint32(c)+12)
Fn36206(m,ar)
a=m.M
as= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=as& -9
goto c
N:Fn36206(m,w)
a=m.M
goto O
D:aU= *_i32(a,uint32(b)+12)
aV=m.G0
aW=m.G4
if aV-aW<65536{goto P
}
aX=m.G0
m.G0=aX-32
e=aU
p:aY= *_i32(a,uint32(e))
switch aY-4{case 0:goto j
case 1:goto Q
case 2:goto R
case 3,4:goto S
case 5:goto T
default:}
d:ba=m.G0
m.G0=ba+32
P= *_i32(a,uint32(b)+20)
if P!=0{goto U
}
V:W= *_i32(a,uint32(b)+24)
if W!=0{b=W
goto m
}
goto a
C:B= *_i32(a,uint32(b)+4)
if B&8!=0{goto a
}
*_i32(a,uint32(b)+4)=B|8
aC= *_i32(a,uint32(b)+12)
aD=m.G0
aE=m.G4
if aD-aE<65536{goto W
}
aF=m.G0
m.G0=aF-32
d=aC
q:aG= *_i32(a,uint32(d))
switch aG-4{case 0:goto k
case 1:goto X
case 2:goto Y
case 3,4:goto Z
case 5:goto aa
default:}
e:aS=m.G0
m.G0=aS+32
aT= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aT& -9
goto a
W:base.Wasm_trap_unreachable()
for{}
k:aR= *_i32(a,uint32(d)+12)
d=aR
goto q
aa:G= *_i32(a,uint32(d)+4)
if G&8!=0{goto e
}
*_i32(a,uint32(d)+4)=G|8
aN= *_i32(a,uint32(d)+32)
H=1
*_i32(a,uint32(d)+32)=aN+H
i= *_i32(a,uint32(d)+12)
aO= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=aO|128
aP= *_i32(a,uint32(i)+28)
*_i32(a,uint32(i)+28)=aP+H
Fn36206(m,i)
a=m.M
aQ= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aQ& -9
goto e
X:aJ= *_i32(a,uint32(d)+16)
switch aJ{case 0:goto ab
default:goto k
case 3:goto ac
}
Y:aI= *_i32(a,uint32(d)+16)
if 16<=aI{goto e
}
goto k
Z:q=d
ad:aH= *_i32(a,uint32(q)+12)
Fn36206(m,aH)
a=m.M
C= *_i32(a,uint32(q)+16)
if C!=0{q=C
goto ad
}
goto e
ac:aM= *_i32(a,uint32(d)+12)
Fn36206(m,aM)
a=m.M
E= *_i32(a,uint32(d)+20)
if E!=0{goto ae
}
af:F= *_i32(a,uint32(d)+24)
if F!=0{d=F
goto q
}
goto e
ab:D= *_i32(a,uint32(d)+4)
if D&8!=0{goto e
}
*_i32(a,uint32(d)+4)=D|8
aK= *_i32(a,uint32(d)+12)
Fn36206(m,aK)
a=m.M
aL= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aL& -9
goto e
ae:Fn36206(m,E)
a=m.M
goto af
P:base.Wasm_trap_unreachable()
for{}
j:a9= *_i32(a,uint32(e)+12)
e=a9
goto p
T:N= *_i32(a,uint32(e)+4)
if N&8!=0{goto d
}
*_i32(a,uint32(e)+4)=N|8
a5= *_i32(a,uint32(e)+32)
O=1
*_i32(a,uint32(e)+32)=a5+O
j= *_i32(a,uint32(e)+12)
a6= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=a6|128
a7= *_i32(a,uint32(j)+28)
*_i32(a,uint32(j)+28)=a7+O
Fn36206(m,j)
a=m.M
a8= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=a8& -9
goto d
Q:a1= *_i32(a,uint32(e)+16)
switch a1{case 0:goto ag
default:goto j
case 3:goto ah
}
R:a0= *_i32(a,uint32(e)+16)
if 16<=a0{goto d
}
goto j
S:r=e
ai:aZ= *_i32(a,uint32(r)+12)
Fn36206(m,aZ)
a=m.M
I= *_i32(a,uint32(r)+16)
if I!=0{r=I
goto ai
}
goto d
ah:a4= *_i32(a,uint32(e)+12)
Fn36206(m,a4)
a=m.M
K= *_i32(a,uint32(e)+20)
if K!=0{goto aj
}
ak:L= *_i32(a,uint32(e)+24)
if L!=0{e=L
goto p
}
goto d
ag:J= *_i32(a,uint32(e)+4)
if J&8!=0{goto d
}
*_i32(a,uint32(e)+4)=J|8
a2= *_i32(a,uint32(e)+12)
Fn36206(m,a2)
a=m.M
a3= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=a3& -9
goto d
aj:Fn36206(m,K)
a=m.M
goto ak
U:bb=m.G0
bc=m.G4
if bb-bc<65536{goto al
}
bd=m.G0
m.G0=bd-32
f=P
r:be= *_i32(a,uint32(f))
switch be-4{case 0:goto l
case 1:goto am
case 2:goto an
case 3,4:goto ao
case 5:goto ap
default:}
f:bq=m.G0
m.G0=bq+32
goto V
al:base.Wasm_trap_unreachable()
for{}
l:bp= *_i32(a,uint32(f)+12)
f=bp
goto r
ap:U= *_i32(a,uint32(f)+4)
if U&8!=0{goto f
}
*_i32(a,uint32(f)+4)=U|8
bl= *_i32(a,uint32(f)+32)
V=1
*_i32(a,uint32(f)+32)=bl+V
k= *_i32(a,uint32(f)+12)
bm= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=bm|128
bn= *_i32(a,uint32(k)+28)
*_i32(a,uint32(k)+28)=bn+V
Fn36206(m,k)
a=m.M
bo= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=bo& -9
goto f
am:bh= *_i32(a,uint32(f)+16)
switch bh{case 0:goto aq
default:goto l
case 3:goto ar
}
an:bg= *_i32(a,uint32(f)+16)
if 16<=bg{goto f
}
goto l
ao:s=f
as:bf= *_i32(a,uint32(s)+12)
Fn36206(m,bf)
a=m.M
Q= *_i32(a,uint32(s)+16)
if Q!=0{s=Q
goto as
}
goto f
ar:bk= *_i32(a,uint32(f)+12)
Fn36206(m,bk)
a=m.M
S= *_i32(a,uint32(f)+20)
if S!=0{goto at
}
au:T= *_i32(a,uint32(f)+24)
if T!=0{f=T
goto r
}
goto f
aq:R= *_i32(a,uint32(f)+4)
if R&8!=0{goto f
}
*_i32(a,uint32(f)+4)=R|8
bi= *_i32(a,uint32(f)+12)
Fn36206(m,bi)
a=m.M
bj= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=bj& -9
goto f
at:Fn36206(m,S)
a=m.M
goto au
x:base.Wasm_trap_unreachable()
for{}
h:bI= *_i32(a,uint32(g)+12)
g=bI
goto n
B:ad= *_i32(a,uint32(g)+4)
if ad&8!=0{goto b
}
*_i32(a,uint32(g)+4)=ad|8
bE= *_i32(a,uint32(g)+32)
ae=1
*_i32(a,uint32(g)+32)=bE+ae
n= *_i32(a,uint32(g)+12)
bF= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=bF|128
bG= *_i32(a,uint32(n)+28)
*_i32(a,uint32(n)+28)=bG+ae
Fn36206(m,n)
a=m.M
bH= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=bH& -9
goto b
y:bA= *_i32(a,uint32(g)+16)
switch bA{case 0:goto av
default:goto h
case 3:goto aw
}
z:bz= *_i32(a,uint32(g)+16)
if 16<=bz{goto b
}
goto h
A:t=g
ax:by= *_i32(a,uint32(t)+12)
Fn36206(m,by)
a=m.M
Z= *_i32(a,uint32(t)+16)
if Z!=0{t=Z
goto ax
}
goto b
aw:bD= *_i32(a,uint32(g)+12)
Fn36206(m,bD)
a=m.M
ab= *_i32(a,uint32(g)+20)
if ab!=0{goto ay
}
az:ac= *_i32(a,uint32(g)+24)
if ac!=0{g=ac
goto n
}
goto b
av:aa= *_i32(a,uint32(g)+4)
if aa&8!=0{goto b
}
*_i32(a,uint32(g)+4)=aa|8
bB= *_i32(a,uint32(g)+12)
Fn36206(m,bB)
a=m.M
bC= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=bC& -9
goto b
ay:Fn36206(m,ab)
a=m.M
goto az
}
func Fn37072(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aX,e,k,aY,l,aZ,n,E,a0,F,c,b,a1,d,a2,a3 int32
var a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,G,H,bh int32
var bi,bj,j int32
var bk,I,J,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx int64
var K,o,p,q,r,L,N,O,P,Q,R,S,T,U,V,W int64
var by,bz,bA,bB,X,f,Y,Z,g,aa,ab,bC,bD,ac,ad,ae int64
var af,ag,h,ah,ai,i,aj,ak,bE,bF,al,am,an,ao,ap,aq int64
var ar,bG,bH,as,at,au,av,aw,ax,ay,az,aA,s,t,u,aB int64
var bI,bJ,aC,aD,aE,aF,aG,aH,aI,v,w,x,aJ,bK,bL,aK int64
var aL,aM,aN,aO,aP,y,z,A,aQ,bM,bN,aR,aS,aT,aU,aV int64
var B,C,D,aW,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ int64
var b0,b1,b2,b3 int64
aX=m.G0
e=aX+ -64
m.G0=e
k= -1
if l0==0{j=k
goto a
}
if l1==0{j=k
goto a
}
aY= *_i32(a,uint32(l0)+228)
if uint32(l2)<uint32(aY){j=k
goto a
}
bk= *_i64(a,uint32(l0)+80)
if bk!=0{j=k
goto a
}
I= *_i64(a,uint32(l0)+64)
l= *_i32(a,uint32(l0)+224)
J=I+base.I64_extend_i32_u(l)
*_i64(a,uint32(l0)+64)=J
bl= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l0)+72)=bl+base.I64_extend_i32_u(base.B2i32(uint64(J)<uint64(I)))
aZ=int32(*_u8(a,uint32(l0)+232))
if aZ!=0{goto c
}
d: *_i64(a,uint32(l0)+80)= -1
n=l0+96
E=128-l
if E!=0{goto e
}
f:a0=m.G0
F=128
c=a0-F
base.MemoryCopy(m,c,n,F)
bm= *_i64(a,uint32(l0)+88)
bn= *_i64(a,uint32(l0)+80)
bo= *_i64(a,uint32(l0)+72)
bp= *_i64(a,uint32(l0)+64)
bq= *_i64(a,uint32(l0)+56)
br= *_i64(a,uint32(l0)+48)
bs= *_i64(a,uint32(l0)+40)
bt= *_i64(a,uint32(l0)+32)
bu= *_i64(a,uint32(l0)+24)
bv= *_i64(a,uint32(l0)+16)
bw= *_i64(a,uint32(l0)+8)
bx= *_i64(a,uint32(l0))
b=0
K=bx
o=bq
p=br
q=bs
r=bt
L=bm^6620516959819538809
N=bo^ -7276294671716946913
O=bp^5840696475078001361
P=bu
Q=bv
R=bw
S= -6534734903238641935
T=bn^2270897969802886507
U=4354685564936845355
V= -4942790177534073029
W=7640891576956012808
g:a1= *_i32(a,uint32(b)+uint32(_consts[241]))
d=3
by= *_i64(a,uint32(c+a1<<(uint(d)%32)))
a2= *_i32(a,uint32(b)+uint32(_consts[242]))
bz= *_i64(a,uint32(c+a2<<(uint(d)%32)))
a3= *_i32(a,uint32(b)+uint32(_consts[243]))
bA= *_i64(a,uint32(c+a3<<(uint(d)%32)))
a4= *_i32(a,uint32(b)+uint32(_consts[244]))
bB= *_i64(a,uint32(c+a4<<(uint(d)%32)))
X=bB+(o+P)
f=32
Y=base.I64_rotl(L^X,f)
Z=S+Y
g=40
aa=base.I64_rotl(Z^o,g)
ab=bA+(aa+X)
a5= *_i32(a,uint32(b)+uint32(_consts[245]))
bC= *_i64(a,uint32(c+a5<<(uint(d)%32)))
a6= *_i32(a,uint32(b)+uint32(_consts[246]))
bD= *_i64(a,uint32(c+a6<<(uint(d)%32)))
ac=bD+(K+r)
ad=base.I64_rotl(O^ac,f)
ae=W+ad
af=base.I64_rotl(ae^r,g)
ag=bC+(af+ac)
h=48
ah=base.I64_rotl(ag^ad,h)
ai=ah+ae
i=1
aj=base.I64_rotl(ai^af,i)
ak=bz+(ab+aj)
a7= *_i32(a,uint32(b)+uint32(_consts[247]))
bE= *_i64(a,uint32(c+a7<<(uint(d)%32)))
a8= *_i32(a,uint32(b)+uint32(_consts[248]))
bF= *_i64(a,uint32(c+a8<<(uint(d)%32)))
al=bF+(p+Q)
am=base.I64_rotl(T^al,f)
an=U+am
ao=base.I64_rotl(an^p,g)
ap=bE+(ao+al)
aq=base.I64_rotl(ap^am,h)
ar=base.I64_rotl(ak^aq,f)
a9= *_i32(a,uint32(b)+uint32(_consts[249]))
bG= *_i64(a,uint32(c+a9<<(uint(d)%32)))
ba= *_i32(a,uint32(b)+uint32(_consts[250]))
bH= *_i64(a,uint32(c+ba<<(uint(d)%32)))
as=bH+(q+R)
at=base.I64_rotl(N^as,f)
au=V+at
av=base.I64_rotl(au^q,g)
aw=bG+(av+as)
ax=base.I64_rotl(aw^at,h)
ay=ax+au
az=ar+ay
aA=base.I64_rotl(az^aj,g)
s=by+(aA+ak)
t=base.I64_rotl(s^ar,h)
u=t+az
aB=base.I64_rotl(u^aA,i)
bb= *_i32(a,uint32(b)+uint32(_consts[251]))
bI= *_i64(a,uint32(c+bb<<(uint(d)%32)))
bc= *_i32(a,uint32(b)+uint32(_consts[252]))
bJ= *_i64(a,uint32(c+bc<<(uint(d)%32)))
aC=base.I64_rotl(Y^ab,h)
aD=aC+Z
aE=base.I64_rotl(aD^aa,i)
aF=bJ+(aE+ap)
aG=base.I64_rotl(aF^ax,f)
aH=aG+ai
aI=base.I64_rotl(aH^aE,g)
v=bI+(aI+aF)
w=base.I64_rotl(v^aG,h)
x=w+aH
aJ=base.I64_rotl(x^aI,i)
bd= *_i32(a,uint32(b)+uint32(_consts[253]))
bK= *_i64(a,uint32(c+bd<<(uint(d)%32)))
be= *_i32(a,uint32(b)+uint32(_consts[254]))
bL= *_i64(a,uint32(c+be<<(uint(d)%32)))
aK=an+aq
aL=base.I64_rotl(aK^ao,i)
aM=bL+(aL+aw)
aN=base.I64_rotl(aM^ah,f)
aO=aN+aD
aP=base.I64_rotl(aO^aL,g)
y=bK+(aP+aM)
z=base.I64_rotl(y^aN,h)
A=z+aO
aQ=base.I64_rotl(A^aP,i)
bf= *_i32(a,uint32(b)+uint32(_consts[255]))
bM= *_i64(a,uint32(c+bf<<(uint(d)%32)))
bg= *_i32(a,uint32(b)+uint32(_consts[256]))
bN= *_i64(a,uint32(c+bg<<(uint(d)%32)))
aR=base.I64_rotl(av^ay,i)
aS=bN+(aR+ag)
aT=base.I64_rotl(aS^aC,f)
aU=aT+aK
aV=base.I64_rotl(aU^aR,g)
B=bM+(aV+aS)
C=base.I64_rotl(B^aT,h)
D=C+aU
aW=base.I64_rotl(D^aV,i)
G=b- -64
if G!=768{b=G
K=B
o=aJ
p=aQ
q=aW
r=aB
L=C
N=w
O=z
P=s
Q=v
R=y
S=A
T=t
U=D
V=u
W=x
goto g
}
bO= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=B^bO^x
bP= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=y^bP^u
bQ= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=v^bQ^D
bR= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=s^bR^A
bS= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=aB^bS^z
bT= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=aW^bT^w
bU= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=aQ^bU^t
bV= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=aJ^bV^C
bW= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(e)+56)=bW
bX= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(e)+48)=bX
bY= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(e)+40)=bY
bZ= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(e)+32)=bZ
b0= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(e)+24)=b0
b1= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(e)+16)=b1
b2= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(e)+8)=b2
b3= *_i64(a,uint32(l0))
*_i64(a,uint32(e))=b3
H= *_i32(a,uint32(l0)+228)
if H!=0{goto h
}
i:Fn37068(m,e,64)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
Fn37068(m,n,128)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
Fn37068(m,l0,64)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
j=0
a:m.G0=e- -64
return j
c: *_i64(a,uint32(l0)+88)= -1
goto d
e:base.MemoryFill(m,n+l,int32(0),E)
goto f
h:base.MemoryCopy(m,l1,e,H)
goto i
b:return 0
}
func Fn37217(m*base.Module,l0 int32,l1 int32){a:=m.M
var P,Q,R,b,l,z,S,n,o,T,U,A,V,p,B,W int32
var q,r,X,f,g,C,D,E,Y,F,G,Z,d,aa,s,ab int32
var ac,ad,ae,c,h,i,af,ag,H,j,I,J,ah,K,ai,aj int32
var ak,t,L,al,am,k,an,ao,ap,u,v,N,aq,w,ar,x int32
var as,e,y,at,au,av,aw,ax,ay,az,aA,aB,O,aC,aD int32
P=m.G0
Q=m.G4
if P-Q<65536{goto k
}
R=m.G0
b=R-16
m.G0=b
if l1!=1{goto l
}
Fn16215(m,l0,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
A= *_i32(a,uint32(l0)+16)
if A!=0{goto m
}
n:p=0
if l0==p{q=p
goto d
}
B= *_i32(a,uint32(l0)+12)
if B==0{q=p
goto d
}
W= *_i32(a,uint32(B)+100)
q=W
d:r=0
Fn37099(m,q,r,r,9756522,r)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
b:m.G0=b+16
return
k:base.Wasm_trap_unreachable()
for{}
l:l=0
if l0==l{n=l
goto e
}
z= *_i32(a,uint32(l0)+12)
if z==0{n=l
goto e
}
S= *_i32(a,uint32(z)+100)
n=S
e:o=0
Fn37099(m,n,o,o,9755596,o)
a=m.M
T=m.ExcPending
if T==0{*_i32(a,uint32(l0)+8)=12
goto b
}
a:return
o:f=0
if l0==f{d=f
goto f
}
g= *_i32(a,uint32(l0)+20)
if g<=0{d=f
goto f
}
C=1
D=g-C
*_i32(a,uint32(l0)+20)=D
E= *_i32(a,uint32(l0)+28)
if g!=C{goto p
}
F=f
q: *_i32(a,uint32(l0)+16)=F
G=E+D<<2
Z= *_i32(a,uint32(G))
*_i32(a,uint32(G))=0
d=Z
f:aa= *_i32(a,uint32(d)+24)
s=Fn15347(m,aa,b+12)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if s==0{goto r
}
c= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(b)+12)
i=0
if c==i{k=i
goto c
}
if h==0{k=i
goto c
}
af=Fn15581(m,h,8792038)
a=m.M
if af!=0{k=8994066
goto c
}
ag= *_i32(a,uint32(c)+56)
if ag==0{goto g
}
H= *_i32(a,uint32(c)+60)
if H<=0{goto g
}
j=0
I=H
J=i
s:ah= *_i32(a,uint32(c)+56)
K= *_i32(a,uint32(ah+j))
if K!=0{goto t
}
t=I
u:L=J+1
if L<t{j=j+4
I=t
J=L
goto s
}
g:al= *_i32(a,uint32(c)+88)
am=Fn15177(m,al,h)
a=m.M
k=am
c:u=k
v:if u!=0{e=s
y=u
goto h
}
v=0
if l0==v{w=v
goto i
}
N= *_i32(a,uint32(l0)+12)
if N==0{w=v
goto i
}
aq= *_i32(a,uint32(N)+100)
w=aq
i:ar= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b))=ar
x=0
Fn37099(m,w,x,x,9763451,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e=s
y=x
h:at= *_i32(a,uint32(l0)+12)
au=Fn16168(m,at,e,y)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn16174(m,base.B2i32(au!=0))
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn16145(m,l0,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn16142(m,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if e!=0{goto w
}
j:O= *_i32(a,uint32(b)+12)
if O==0{goto b
}
aC= *(*int32)(unsafe.Add(a,_consts[24]))
m.T0[aC].(func(*base.Module,int32))(m,O)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
m:V= *_i32(a,uint32(A))
if V==4{goto o
}
goto n
p:Y= *_i32(a,uint32(E+g<<2-8))
F=Y
goto q
r:ac= *_i32(a,uint32(d)+24)
ad=Fn15578(m,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=ad
y=0
goto h
x:an= *_i32(a,uint32(c)+56)
ao= *_i32(a,uint32(an+j))
ap= *_i32(a,uint32(ao)+8)
u=ap
goto v
t:ai= *_i32(a,uint32(K)+12)
aj=Fn15581(m,ai,h)
a=m.M
if aj!=0{goto x
}
ak= *_i32(a,uint32(c)+60)
t=ak
goto u
w:aA= *(*int32)(unsafe.Add(a,_consts[24]))
m.T0[aA].(func(*base.Module,int32))(m,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto j
goto j
}
func Fn37336(m*base.Module,l0 int32)float64{a:=m.M
var j,v,c,w,x,y,z,d,b,k,A,f,l,n,B,o int32
var p,e,C,D,q,g,E,h,r,s,F,i,G,H,I,t int32
var J,K int32
var u float64
if l0==0{goto e
}
c=Fn37328(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{u=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
}
x= *_i32(a,uint32(c))
if x&-2==14{d=c
goto c
}
y= *(*int32)(unsafe.Add(a,_consts[24]))
m.T0[y].(func(*base.Module,int32))(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return math.Float64frombits(uint64(0x7ff8000000000000))
b:return u
c:b= *_i32(a,uint32(d)+4)
if b&3==0{goto f
}
g:f=26754208
d:l= *_i32(a,uint32(d)+8)
n=4
B= *_i32(a,uint32(f+l&15<<2-n))
o=int32(uint32(l)>>(uint(n)%32))&31+B
if b<=0{goto h
}
s=7
F=base.I32_rem_u_s(b,s)
i=b-1
G=base.I32_div_u_s(i,int32(100))
H=base.I32_div_u_s(i,int32(400))
I=base.I32_rem_s(F+(G^-1)+int32(uint32(i)>>2)+H+o,s)
t=I
i:J= *(*int32)(unsafe.Add(a,_consts[24]))
m.T0[J].(func(*base.Module,int32))(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
u=base.F64_convert_i32_s(t+1)
goto b
e:j=Fn37335(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if j!=0{d=j
goto c
}
return math.Float64frombits(uint64(0x7ff8000000000000))
a:return float64(0)
f:k=26754160
A=base.I32_rem_s(b,int32(25))
if A!=0{f=k
goto d
}
if b&12==0{f=k
goto d
}
goto g
h:p=0
e=p-b
C=base.I32_div_u_s(e,int32(100))
D=base.I32_div_u_s(e,int32(400))
q=2
g=7
E=base.I32_rem_u_s(e,g)
h=base.I32_rem_s(C-(D+int32(uint32(e)>>(uint(q)%32))+E)+o-q,g)
if h<p{goto j
}
r=h
k:t=r
goto i
j:r=h+g
goto k
}
func Fn37455(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int64{a:=m.M
var q,r,s,b,e,i,j,k,t,u,v,f,l,n,o,w int32
var x,g,h,y,z int32
var A,B,C,c,D,E,p,d int64
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
b=s-16
m.G0=b
A= *_i64(a,uint32(l0)+24)
if base.I32_wrap_i64(int64(uint64(A)>>(uint(base.I64_extend_i32_u(l3))%64)))&1==0{goto d
}
i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l0))
if k==0{goto e
}
C=m.T0[j].(func(*base.Module,int32,int32,int32,int64,int32)int64)(m,k,i,l1,l2,l3)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
c=C
f:if 0<=c{d=c
goto a
}
switch l3-4{case 0,10:d=c
goto a
default:}
v=int32(*_u8(a,uint32(l0)+24))
if v&16==0{goto g
}
l= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l0))
if o==0{goto h
}
E=m.T0[n].(func(*base.Module,int32,int32,int32,int64,int32)int64)(m,o,l,b+8,8,4)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
p=E
i:if 0<=p{goto j
}
k:g=l0+12
if g!=0{goto l
}
m:d=c
a:m.G0=b+16
return d
c:base.Wasm_trap_unreachable()
for{}
d:e=l0+12
if e!=0{goto n
}
o:d= -1
goto a
n: *_i32(a,uint32(e)+4)=0
*_i32(a,uint32(e))=28
goto o
e:B=m.T0[j].(func(*base.Module,int32,int32,int64,int32)int64)(m,i,l1,l2,l3)
a=m.M
t=m.ExcPending
if t==0{c=B
goto f
}
b:return 0
j:h=l0+12
y= *_i32(a,uint32(b)+8)
z= *_i32(a,uint32(b)+12)
if h!=0{goto p
}
q:d=c
goto a
g:f=l0+12
if f!=0{goto r
}
s:goto k
r: *_i32(a,uint32(f)+4)=0
*_i32(a,uint32(f))=28
goto s
h:D=m.T0[n].(func(*base.Module,int32,int32,int64,int32)int64)(m,l,b+8,8,4)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
p=D
goto i
l: *_i32(a,uint32(g)+4)=0
*_i32(a,uint32(g))=20
goto m
p: *_i32(a,uint32(h)+4)=z
*_i32(a,uint32(h))=y
goto q
}
func Fn37786(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,l,b,c,h,i,e,j,f,n,k,g int32
d= *(*int32)(unsafe.Add(a,_consts[257]))
if d!=0{goto c
}
f=l1
d:if f==0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[258]))
k=d<<2
g=Fn38025(m,n,k+4)
a=m.M
if g==0{goto a
}
*(*int32)(unsafe.Add(a,_consts[258]))=g
*(*int32)(unsafe.Add(a,_consts[257]))=d+1
*_i32(a,uint32(g+k))=f
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[258]))
b=l1
c=l
h=d
e:i= *_i32(a,uint32(c))
if l0==i{goto f
}
if i!=0{e=b
goto b
}
if b==0{e=b
goto b
}
*_i32(a,uint32(c))=b
e=0
b:j=h-1
if j!=0{b=e
c=c+4
h=j
goto e
}
f=e
goto d
f: *_i32(a,uint32(c))=b
Fn38023(m,l0)
a=m.M
return
}
func Fn37846(m*base.Module,l0 int32)int32{a:=m.M
var s,G,g,t,b,u,d,v,c,w,h,i,x,e,j,f int32
var k,y,z,A,B,H,I,l,J,n,K,C,L,o,p,D int32
var E,q,N,F,r int32
s=26797216
G=int32(*_u8(a,uint32(l0)))
if G!=0{goto e
}
g=s
f:t=int32(*_u8(a,uint32(g)))
b=s
u=117
g:if t==0{z=b
goto a
}
d=t
v=u
c=g
w=b
b:h=d|32
if 244<uint32((d-59)&255){e=c
j=h
goto c
}
if 228<uint32((h-124)&255){e=c
j=h
goto c
}
i=c+1
x=int32(*_u8(a,uint32(i)))
if x!=0{d=x
c=i
goto b
}
e=i
j=32
c:if j&255!=v{goto d
}
f=w+1
k=int32(*_u8(a,uint32(e)+1))
if k==0{z=f
goto a
}
y=int32(*_u8(a,uint32(f)))
if y!=0{d=k
v=y
c=e+1
w=f
goto b
}
A=k
B=f
h:H=int32(*_u8(a,uint32(B)))
if A!=H{goto d
}
I=int32(*_u8(a,uint32(b)))
if I!=0{goto i
}
C=b
j:return C-26797215
e:g=l0
goto f
k:return-1
d:L=Fn37997(m,b)
a=m.M
o=L+b
p=o+1
D=int32(*_u8(a,uint32(p)))
if D==0{goto l
}
F=p
r=D
m:if r!=0{b=F
u=r
goto g
}
goto k
a:A=0
B=z
goto h
i:l=b
n:J=Fn37997(m,l)
a=m.M
n=J+l+1
K=int32(*_u8(a,uint32(n)))
if K!=0{l=n
goto n
}
C=n
goto j
l:E=int32(*_u8(a,uint32(o+2)))
if 128<uint32(E){goto o
}
q=p+E*-5+322
p:N=int32(*_u8(a,uint32(q)))
F=q
r=N
goto m
o:q=o+3
goto p
}
func Fn37911(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,b,n,e,i,f,j,o,p,c,g,u,q,k,l,v int32
var h,r,w,s,x,d int32
t=m.G0
b=t-16
m.G0=b
n=l2&8
if l2&1!=0{goto f
}
if n==0{goto c
}
h=0
g:r=int32(*_u8(a,uint32(l1+h)))
if r!=47{goto h
}
w=Fn37913(m,l0,-1,l1,h,l2)
a=m.M
if w!=0{goto b
}
d=0
a:m.G0=b+16
return d
f:e=l0
i=l1
i:f=0
j:j=i+f
o=int32(*_u8(a,uint32(j)))
if o!=0{goto k
}
p=0
l:if p!=0{goto m
}
c=e
n:g=Fn37912(m,c,-1,b+12,l2)
a=m.M
if g==0{goto d
}
if g==47{goto d
}
u= *_i32(a,uint32(b)+12)
c=c+u
goto n
k:p=base.B2i32(o!=47)
goto l
m:f=f+1
goto j
o:q=int32(*_i8(a,uint32(j)))
if g==q{goto e
}
k=0
if base.B2i32(n==k)|base.B2i32(q==k)==k{goto e
}
d=1
goto a
d:goto o
e:l=Fn37913(m,e,c-e,i,f,l2)
a=m.M
if g==0{d=l
goto a
}
if l!=0{d=l
goto a
}
v= *_i32(a,uint32(b)+12)
e=c+v
i=j+1
goto i
c:s= -1
x=Fn37913(m,l0,s,l1,s,l2)
a=m.M
d=x
goto a
b:h=h+1
goto g
h:if r==0{goto c
}
goto b
goto b
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
