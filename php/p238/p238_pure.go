//go:build !arm64 && !amd64

package p238
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p237"
"unsafe"
)
func Fn213(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,q,c,e,r,f,s,t,g,u,v int32
var w,x,y,z,A,d,h,B,i,C,D,j,E,F int32
var G,H,I,J int64
k=m.G0
b=k-16
m.G0=b
G=int64(*_i32(a,uint32(l1)+12))
Fn11550(m,l0,8477917,13,G)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1)+12)
o=Fn13257(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=o
q= *_i32(a,uint32(l1)+12)
if 0<q{goto c
}
d:Fn11557(m,l0,8576604,8,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
I=int64(*_i32(a,uint32(l1)+8))
Fn11550(m,l0,8477685,11,I)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l1)+8)
y=Fn13257(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=y
A= *_i32(a,uint32(l1)+8)
if 0<A{goto e
}
b:Fn11557(m,l0,8551057,6,b)
a=m.M
F=m.ExcPending
if F==0{m.G0=b+16
return
}
a:return
c:c=12
e=0
f:r= *_i32(a,uint32(l1)+4)
f=r+c
H=int64(*_i32(a,uint32(f-8)))
s= *_i32(a,uint32(f))
Fn11563(m,b,H,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=e+1
u= *_i32(a,uint32(l1)+12)
if g<u{c=c+16
e=g
goto f
}
goto d
e:d=12
h=0
g:B= *_i32(a,uint32(l1))
i=B+d
J=int64(*_i32(a,uint32(i-8)))
C= *_i32(a,uint32(i))
Fn11563(m,b,J,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j=h+1
E= *_i32(a,uint32(l1)+8)
if j<E{d=d+16
h=j
goto g
}
goto b
goto b
}
func Fn525(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,l,n,o,d,p,q,r,s,c int32
var t,u,v,w,x,y,z,A,B,C,e int32
f=m.G0
b=f-32
m.G0=b
g= *_i32(a,uint32(l0)+28)
h= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b)+8)=b+28
i=Fn11538(m,g,9240665,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
k= *_i32(a,uint32(b)+20)
if k<0{goto d
}
n= *_i32(a,uint32(b)+28)
o= *_i32(a,uint32(n))
d= *_i32(a,uint32(o-8))
p=Fn18585(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=28{goto e
}
r= *_i32(a,uint32(b)+24)
s= *_i32(a,uint32(b)+20)
c=Fn18566(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c==0{goto c
}
u=Fn18559(m,c,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<=0{goto c
}
w=Fn18595(m,c,r,s)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if 0<w{goto f
}
c:Fn492(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn18570(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=0
g:if e!=0{goto h
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+32
return
a:return
d:Fn11511(m,1,8841234,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=2
goto b
f:A=Fn579(m,d,c,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18570(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=A
goto g
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
goto b
}
func Fn833(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,h,g,l,n,d,o,p,c,q,r,i,j,s,t,e int32
var f,u,v,k,w int32
b= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b)+16)
g=h- -8192
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{goto b
}
n= *_i32(a,uint32(b))
if n!=1{goto b
}
d=Fn11479(m,b,1,g,24)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if d==0{goto c
}
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d)+16)=g
p= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=p& -513
e=d
d: *_i32(a,uint32(l2)+16)=8192
*_i32(a,uint32(l0))=e
*_i32(a,uint32(l2)+12)=l1+e+20
return 1
c:f= *_i32(a,uint32(l0))
u=int32(*_u8(a,uint32(f)+4))
if u&64!=0{goto e
}
v= *_i32(a,uint32(f))
k=v-1
*_i32(a,uint32(f))=k
if k!=0{goto e
}
Fn11415(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e:return 0
b:c=Fn11474(m,(h+8220)&-8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c==0{goto c
}
*_i32(a,uint32(c)+16)=g
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
r= *_i32(a,uint32(b)+16)
i=r+1
if i!=0{goto f
}
g:s=int32(*_u8(a,uint32(b)+4))
if s&64!=0{e=c
goto d
}
t= *_i32(a,uint32(b))
*_i32(a,uint32(b))=t-1
e=c
goto d
a:return 0
f:j=20
base.MemoryCopy(m,c+j,b+j,i)
goto g
}
func Fn853(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,f,j,s,t,g,k,u,v,w,x,e,l,n,h,o int32
var c,y,z,A,B,i,C,D,E,p,F,G,q,H,I,J int32
var K,L,d,N,O,P,Q,R,S,b int32
var T int64
_,_,_,_,_=u,F,H,J,R
r=m.G0
f=r-16
m.G0=f
j= *_i32(a,uint32(l0))
s=Fn812(m)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{goto i
}
w=Fn815(m,j,l1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w!=0{b= -1
goto a
}
e=0
l= *_i32(a,uint32(l1))
if l&9!=1{goto j
}
n=e
k:if n!=0{b=e
goto a
}
h=f+12
o= -1
c= *(*int32)(unsafe.Add(a,_consts[1]))
if c==0{i=o
goto e
}
switch int32(1){case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
default:i=o
}
e:if i!=0{b=e
goto a
}
C=int32(*_u8(a,uint32(f)+13))
if C&16!=0{b=e
goto a
}
D=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if D!=0{goto f
}
T= *(*int64)(unsafe.Add(a,_consts[3]))
if T==0{goto f
}
E= *(*int32)(unsafe.Add(a,_consts[4]))
switch E-15{case 0:goto q
default:case 16:goto r
}
f:R=Fn14995(m,j)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
b= -1
a:m.G0=f+16
return b
b:return 0
i:g= -1
k= *_i32(a,uint32(l1))
if k==11{b=g
goto a
}
if k&1==0{b=g
goto a
}
u=Fn11072(m,8857699,21,1,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
b=g
goto a
j:n=l&2
goto k
c:i=0
goto e
p:B= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=B|8192
goto c
o:A= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=A& -81
goto c
n:z= *_i32(a,uint32(c)+8)
*_i32(a,uint32(h))=z
goto c
m:y= *_i32(a,uint32(c)+4)
*_i32(a,uint32(h))=y
goto c
l: *_i32(a,uint32(h))=c+32
goto c
g:J=Fn11072(m,8857699,21,1,0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
L=0
d= *(*int32)(unsafe.Add(a,_consts[1]))
if d==L{goto h
}
switch int32(3){case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
default:}
h:b=e
goto a
q:q=1
H=Fn11072(m,8894549,25,q,q)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto g
r:p=1
F=Fn11072(m,8692050,22,p,p)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto g
d:goto h
w:Q= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=Q|8192
goto d
v:P= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=P& -81
goto d
u:O= *_i32(a,uint32(d)+8)
*_i32(a,0)=O
goto d
t:N= *_i32(a,uint32(d)+4)
*_i32(a,0)=N
goto d
s: *_i32(a,0)=d+32
goto d
}
func Fn914(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var g,P,Q,R,S,T,b,U,t,u,c,h,V,i,j,k int32
var v,w,x,l,y,n,z,o,W,p,e,A,B,X,Y,Z int32
var C,D,E,F,q,G,r,s,H,d,I,f int32
var J,K,L,aa,ab,ac,ad,N,ae,af,O,ag,ah int64
g=0
if l0==g{f=g
goto a
}
P= *(*int32)(unsafe.Add(a,_consts[5]))
if P==0{goto i
}
j:J= *_i64(a,uint32(l1)+8)
if J==0{goto k
}
L=J
l:b= *_i32(a,uint32(l0))
U= *_i32(a,uint32(l0)+4)
aa=int64(*_u32(a,uint32(l0)+16))
ab=base.I64_rem_u_s(L,aa)
t= *_i32(a,uint32(U+base.I32_wrap_i64(ab)<<2))
if t==0{goto b
}
ac= *_i64(a,uint32(l1)+8)
u=t
m:c=u+b
ad= *_i64(a,uint32(c)+96)
if ad!=ac{goto c
}
h= *_i32(a,uint32(c)+104)
V= *_i32(a,uint32(l1)+16)
if h!=V{goto c
}
i=0
if h==i{n=i
goto e
}
j=c+108
k=l1+20
v=h
n:w=int32(*_u8(a,uint32(j)))
x=int32(*_u8(a,uint32(k)))
if w==x{goto o
}
n=w-x
e:if n!=0{goto c
}
N= *_i64(a,uint32(c)+8)
if N!=0{goto p
}
q: *_i64(a,uint32(c)+56)=l2
af= *_i64(a,uint32(b)+24)
O=1
*_i64(a,uint32(b)+24)=af+O
ag= *_i64(a,uint32(c)+24)
*_i64(a,uint32(c)+24)=ag+O
o=base.B2i32(c!=0)
r:W= *(*int32)(unsafe.Add(a,_consts[5]))
if W!=0{f=o
goto a
}
p=0
e= *_i32(a,uint32(b))
A=e&128
B=e&15
if B==p{r=p
s=p
goto d
}
X=28255056
Y= *(*int32)(unsafe.Add(a,_consts[6]))
if Y!=X{goto s
}
t:Z= *(*int32)(unsafe.Add(a,_consts[7]))
C= *_i32(a,uint32(b)+4)
if Z!=C&1073741823{goto f
}
if e&3!=1{goto g
}
D= *_i32(a,uint32(b)+20)
if D==0{goto g
}
*_i32(a,uint32(b)+20)=D-1
u:f=o
a:return f
i:Q= *_i32(a,uint32(l0))
R=Fn877(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto v
}
if R==0{f=g
goto a
}
goto j
v:return 0
k:T= *_i32(a,uint32(l1)+16)
K=Fn13773(m,l1+20,T)
a=m.M
*_i64(a,uint32(l1)+8)=K
L=K
goto l
b:ah= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+32)=ah+1
o=0
goto r
c:z= *_i32(a,uint32(c))
if z!=0{u=z
goto m
}
goto b
o:l=1
y=v-l
if y!=0{j=j+l
k=k+l
v=y
goto n
}
n=i
goto e
p:ae= *_i64(a,uint32(c)+32)
if ae+N<l2{goto b
}
goto q
f:goto u
d:H=b+4
w:d= *_i32(a,uint32(H))
if d==d{goto x
}
I=d
y: *_i32(a,uint32(H))=I
if d!=d{goto w
}
if B==0{goto h
}
if A==0{goto h
}
*_i32(a,uint32(s)+80)=0
h:goto f
s:Fn37797(m)
a=m.M
goto t
g:if A!=0{goto z
}
A:E=C<<1&(e<<29)>>31&2147483647
F= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(b)+16)
*_i32(a,uint32(F))=q
G=28255056
if q==28255128{r=E
s=G
goto d
}
*_i32(a,uint32(q-4))=F
r=E
s=G
goto d
z: *(*int32)(unsafe.Add(a,_consts[8]))=b+16
goto A
x:I=r
goto y
}
func Fn966(m*base.Module,l0 int32,l1 int32){e:=m.M
var l,d,n,o,p,c,a,f,g,h,i,j,k,b int32
l=m.G0
d=l-16
m.G0=d
n= *(*int32)(unsafe.Add(e,uint32(l0)+28))
*(*int32)(unsafe.Add(e,uint32(d)))=d+8
o=Fn11538(m,n,8805266,d)
e=m.M
p=m.ExcPending
if p!=0{goto d
}
if o!= -1{goto e
}
f:m.G0=d+16
return
d:return
e:c=3
a=int32(*(*uint16)(unsafe.Add(e,uint32(d)+8)))
if uint32(a)<=511{goto g
}
if a<=770{goto h
}
g=a-771
if int32(1)<<(uint(g)%32)&41!=0{goto i
}
h=0
j:if h!=0{b=c
goto a
}
if uint32(a-2048)<2{b=c
goto a
}
if a==1536{b=c
goto a
}
b:if uint32((a-68)&65535)<6{goto k
}
k=2
l:b=k
a: *(*int32)(unsafe.Add(e,uint32(l1)+8))=b
goto f
c:i=a-256
if int32(1)<<(uint(i)%32)&12321!=0{goto m
}
j=0
n:if j!=0{b=c
goto a
}
if uint32(a)<2{b=c
goto a
}
goto b
g:f=a-129
if 14<uint32(f){goto c
}
if int32(1)<<(uint(f)%32)&18945==0{goto c
}
b=c
goto a
h:switch a-512{case 0,8,9,14,31,32,33:b=c
goto a
default:goto b
}
i:h=base.B2i32(uint32(g)<=5)
goto j
m:j=base.B2i32(uint32(i)<=13)
goto n
k:k=3
goto l
}
func Fn1006(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,r,b,f,s,g,t,d,u,v,h,i,w,j,k,l int32
var n,x,e,o,y,p,z,A,B,C,q,D,E,F,G,H int32
c=0
r=m.G0
b=r-272
m.G0=b
*_i32(a,uint32(b)+268)=c
*_i32(a,uint32(b)+264)=c
f=1
s= *_i32(a,uint32(l0)+28)
if s!=f{goto d
}
d=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==6{goto e
}
h=1
i=Fn11520(m,d,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if i!=0{e=i
goto b
}
j=d
k=h
l=9
n=4
f:Fn11503(m,l,k,0,n,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g:m.G0=b+272
return
b: *(*int32)(unsafe.Add(a,_consts[9]))=b
o=e+20
y= *_i32(a,uint32(e)+16)
p=0
z=Fn1060(m,b+268,o,o+y,p,p,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto h
}
C= *_i32(a,uint32(b)+268)
q=Fn1041(m,C,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+264)=q
E=Fn1051(m,q,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=E
c:Fn1045(m,b+268)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn1045(m,b+264)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[9]))=0
goto g
d:g=1
Fn11502(m,g,g)
a=m.M
t=m.ExcPending
if t==0{j=c
k=c
l=f
n=0
goto f
}
a:return
e:v= *_i32(a,uint32(d))
e=v
goto b
h:Fn11511(m,1,9057686,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
goto c
}
func Fn1202(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,Q,d,z,R,A,S,e,b,T,k,f,U,B,V,l int32
var n,C,D,E,g,F,h,G,W,i,j,H,I,o,p,J int32
var X,K,Y,Z,aa,ab,ac,L,q,N,r,O,s,ad,ae,t int32
var P,af,u,v,w,x,y,ag int32
_=ab
c=0
Q=m.G0
d=Q-16
m.G0=d
z=1
R= *_i32(a,uint32(l0)+28)
if R!=z{goto e
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[10]))
T=int32(*_u8(a,uint32(l0)+56))
if T==8{goto f
}
t=b
g:P=1
if t==0{goto h
}
af= *_i32(a,uint32(t)+4)
u=3
v=P
w=e
x=af+20
y=0
c:Fn11503(m,u,v,x,y,w)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
i:m.G0=d+16
return
e:A=1
Fn11502(m,A,A)
a=m.M
S=m.ExcPending
if S==0{u=z
v=c
w=c
x=c
y=0
goto c
}
a:return
f:k= *_i32(a,uint32(e))
if b==0{i=k
goto d
}
f= *_i32(a,uint32(k)+16)
if f==b{i=k
goto d
}
U=int32(*_u8(a,uint32(b)+16))
if U&1!=0{goto j
}
E=f
k:g= *_i32(a,uint32(E)+8)
F=base.B2i32(g==b)
if g==b{h=F
goto b
}
if g!=0{E=g
goto k
}
h=F
b:G=h
l:if G==0{goto m
}
W= *_i32(a,uint32(e))
i=W
d:j=i-52
H=d+12
if H!=0{goto n
}
I=j+24
o:o= *_i32(a,uint32(j))
*_i32(a,uint32(I))=o
if o!=0{goto p
}
p=0
q:if p!=0{goto r
}
s:Fn13518(m,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto i
m:ae= *(*int32)(unsafe.Add(a,_consts[10]))
t=ae
goto g
j:B= *_i32(a,uint32(f)+312)
if B==0{goto t
}
V= *_i32(a,uint32(f)+328)
l=V
n=B-1
u:C= *_i32(a,uint32(l))
D=base.B2i32(C==b)
if C==b{h=D
goto b
}
if n!=0{l=l+4
n=n-1
goto u
}
h=D
goto b
t:G=0
goto l
n:I=H
goto o
p:p=o+8
goto q
r:J=p
v:X= *_i32(a,uint32(J))
K=X-504
Fn1136(m,K,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(i-56))
aa= *_i32(a,uint32(K))
ab=Fn24752(m,Z,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
L=d+12
if L!=0{goto w
}
q=j+24
x:N= *_i32(a,uint32(q))
if N==0{goto y
}
r= *_i32(a,uint32(N))
*_i32(a,uint32(q))=r
if r!=0{goto z
}
O=0
A:s=O
B:if s!=0{J=s
goto v
}
goto s
w:q=L
goto x
y:s=0
goto B
z:O=r+8
goto A
h:u=9
v=P
w=e
x=c
y=18
goto c
}
func Fn1274(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,e,f,q,r,s,t,u,v,d int32
var w,g,h,x,c,i,y,z,A,B,C,D,E,F int32
j=m.G0
b=j-32
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
l=Fn11534(m,k,8391991,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto c
}
o= *_i32(a,uint32(b)+28)
p=int32(*_u8(a,uint32(o)+8))
e=1
if uint32(e)<uint32((p-e)&255){goto c
}
f=0
Fn10898(m,f,8192,9395891,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+32
return
c:r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+24
s=Fn11538(m,r,8635180,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u=Fn13254(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=u
d= *_i32(a,uint32(b)+24)
w=int32(*_u8(a,uint32(d)))
if w!=91{goto d
}
g=93
h=Fn37989(m,d,g)
a=m.M
x=int32(*_u8(a,uint32(h)))
if x==g{goto e
}
c=0
f:if c==0{goto d
}
i=d+1
Fn11572(m,l1,i,c-i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+24)
A= *_i32(a,uint32(b)+20)
Fn11572(m,l1,c+1,z+(A+(c^-1)))
a=m.M
B=m.ExcPending
if B==0{goto b
}
a:return
d:Fn11572(m,l1,9844351,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+24)
E= *_i32(a,uint32(b)+20)
Fn11572(m,l1,D,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
e:c=h
goto f
}
func Fn1446(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Z,i,z,aa,A,e,B,f,C,D,ab,E,ac,j,c,F int32
var G,H,I,J,q,d,r,g,K,s,L,N,k,l,O,P int32
var ad,Q,R,n,t,u,v,S,ae,T,h,w,af,U,ag,ah int32
var ai,aj,ak,al,V,x,y,W,am,X,o,Y,p,an,ao,ap int32
var aq,ar,b int32
Z=m.G0
i=Z-16
m.G0=i
z= *_i32(a,uint32(l0)+4)
if z!=0{goto i
}
j:A=i+12
e=0
if l2==e{j=e
goto c
}
if A==0{j=e
goto c
}
B=int32(*_u8(a,uint32(l2)))
if B==58{j=e
goto c
}
f=e
C=B
k:D=C&255
if D==0{goto g
}
if D!=58{goto l
}
E=l2+f+1
ac=int32(*_u8(a,uint32(E)))
if ac==0{goto g
}
*_i32(a,uint32(A))=f
c=E
m:if c!=0{goto n
}
V=8565601
if l2==V{goto o
}
if l2==0{goto p
}
x=l2
y=V
q:W=int32(*_u8(a,uint32(x)))
am=int32(*_u8(a,uint32(y)))
if W!=am{goto r
}
X=1
if W!=0{x=x+X
y=y+X
goto q
}
o=1
e:if o==0{goto h
}
Y=l1+48
s:p= *_i32(a,uint32(Y))
if p==0{goto t
}
an= *_i32(a,uint32(p)+12)
if an!=0{Y=p
goto s
}
b=p
a:m.G0=i+16
return b
u:aq=Fn1791(m,l1,l2,l3)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
b=aq
goto a
i:aa=int32(*_u8(a,uint32(z)+24))
if aa==2{goto u
}
goto j
h:ao=Fn15437(m,l1,l2,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
b=ao
goto a
c:c=j
goto m
g:j=0
goto c
l:ab=int32(*_u8(a,uint32(f+(l2+1))))
f=f+1
C=ab
goto k
n:F=9361076
G= *_i32(a,uint32(i)+12)
H=G+1
if H==0{goto v
}
I=int32(*_u8(a,uint32(l2)))
if I==0{goto w
}
J=1
q=l2+J
d=F
r=H-J
g=I
x:K=int32(*_u8(a,uint32(d)))
if g!=K{k=d
l=g
goto f
}
if K==0{k=d
l=g
goto f
}
if r==0{k=d
l=g
goto f
}
s=1
L=d+s
N=int32(*_u8(a,uint32(q)))
if N!=0{q=q+s
d=L
r=r-s
g=N
goto x
}
k=L
l=0
f:O=k
P=l
y:ad=int32(*_u8(a,uint32(O)))
Q=P-ad
z:if Q==0{goto A
}
w=Fn15577(m,l2,G)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
U=Fn15433(m,l1,w)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if w!=0{goto B
}
C:if U==0{goto h
}
aj= *_i32(a,uint32(U)+8)
ak=Fn15437(m,l1,c,aj)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
b=ak
goto a
v:Q=0
goto z
w:O=F
P=0
goto y
A:R=l1+48
D:n= *_i32(a,uint32(R))
if n==0{goto E
}
t= *_i32(a,uint32(n)+12)
if t==c{goto F
}
if t==0{goto G
}
if c==0{goto H
}
u=t
v=c
I:S=int32(*_u8(a,uint32(u)))
ae=int32(*_u8(a,uint32(v)))
if S!=ae{goto J
}
T=1
if S!=0{u=u+T
v=v+T
goto I
}
h=1
d:if h==0{R=n
goto D
}
b=n
goto a
E:b=0
goto a
F:h=1
goto d
G:h=0
goto d
H:h=0
goto d
J:h=0
goto d
b:return 0
B:ah= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[ah].(func(*base.Module,int32))(m,w)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
goto C
o:o=1
goto e
p:o=0
goto e
r:o=0
goto e
t:b=0
goto a
}
func Fn1685(m*base.Module,l0 int32)int64{a:=m.M
var j,d,f,e,g int64
var z,A,B,h,p,k,q,C,b,D,r,i,E,s,t,F int32
var l,c,G,u,H,v,I,J,K,L,N,O,P,Q,R,S int32
var T,w,n,x,o,y,U int32
j=0
z=m.G0
A=m.G4
if z-A<65536{goto h
}
B=m.G0
h=B-16
m.G0=h
p= *_i32(a,uint32(l0))
k=0
if p==k{b=k
goto c
}
q= *_i32(a,uint32(p))
if q==0{b=k
goto c
}
C= *_i32(a,uint32(q))
b=C
c:if b==0{g=j
goto b
}
D= *_i32(a,uint32(b)+4)
switch D-9{case 0,4:goto i
default:}
F= *_i32(a,uint32(b)+12)
l=F
j:if l==0{g=j
goto b
}
c=l
d=j
d:G= *_i32(a,uint32(c)+4)
if G!=1{e=d
goto e
}
u=Fn15437(m,c,8549002,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if u!=0{goto k
}
f=d
l:T= *_i32(a,uint32(c)+4)
if T!=1{e=f
goto e
}
w= *_i32(a,uint32(c)+12)
if w!=0{c=w
d=f
goto d
}
e=f
e:n=c
m:x= *_i32(a,uint32(n)+24)
if x!=0{c=x
d=e
goto d
}
o= *_i32(a,uint32(n)+20)
if o==b{g=e
goto b
}
if o!=0{n=o
goto m
}
y=0
Fn13876(m,y,9479599,y)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
g=e
b:m.G0=h+16
return g
h:base.Wasm_trap_unreachable()
for{}
i:if b==0{goto f
}
r= *_i32(a,uint32(b)+12)
if r==0{goto f
}
i=r
n:E= *_i32(a,uint32(i)+4)
if E==1{goto o
}
s= *_i32(a,uint32(i)+24)
if s!=0{i=s
goto n
}
f:t=0
p:l=t
goto j
o:t=i
goto p
a:return 0
k:v=Fn449(m,u,h+15)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(K)+4)
N=int32(*_u8(a,uint32(L)+25))
O=Fn1808(m,J,v,base.B2i32(N<<8==256))
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*_u8(a,uint32(h)+15))
if Q==1{goto q
}
g:f=d+base.I64_extend_i32_u(O)&1
goto l
q:R= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[R].(func(*base.Module,int32))(m,v)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto g
goto g
}
func Fn1774(m*base.Module,l0 int32){a:=m.M
var n,o,p,e,q,r,f,s,g,b,t,h,u,i,v,w int32
var x,j,c,y,k,l,z,A,B,C,D,E,F,d,G int32
_=z
n=m.G0
o=m.G4
if n-o<65536{goto f
}
p=m.G0
m.G0=p-32
e=m.G0
q= *(*int32)(unsafe.Add(a,_consts[12]))
if uint32(e)<=uint32(q){goto g
}
g= *_i32(a,uint32(l0)+12)
if g==0{goto c
}
b=g
h:t= *_i32(a,uint32(b)+4)
switch t-1{case 0:goto i
default:case 2:goto j
}
b:F= *_i32(a,uint32(b)+24)
d=F
d:if d!=0{b=d
goto h
}
c:m.G0=e
k:G=m.G0
m.G0=G+32
return
f:base.Wasm_trap_unreachable()
for{}
g:r= *(*int32)(unsafe.Add(a,_consts[13]))
if r!=0{goto c
}
f=0
Fn13876(m,f,9333652,f)
a=m.M
s=m.ExcPending
if s==0{m.G0=e
goto k
}
a:return
i:Fn1774(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
j:h= *_i32(a,uint32(b)+40)
if h!=0{goto l
}
m:i= *_i32(a,uint32(b)+24)
Fn15401(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b))
if w!=0{d=i
goto d
}
Fn15359(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=i
goto d
n:j= *_i32(a,uint32(b)+24)
if j==0{goto b
}
c=j
o:y= *_i32(a,uint32(c)+4)
if y!=3{goto b
}
k= *_i32(a,uint32(c)+24)
l= *_i32(a,uint32(c)+40)
if l!=0{goto p
}
q:Fn15401(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(c))
if C==0{goto r
}
e:if k!=0{c=k
goto o
}
goto b
l:u=int32(*_u8(a,uint32(h)))
if u!=0{goto n
}
goto m
p:z=Fn15430(m,b,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto q
r:Fn15359(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto e
goto e
}
func Fn1862(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,c,j,d,r,e,f,s,g,k,t,l,u,b,v,w int32
var n,x,h,y,i,z,A,B,C,o int32
var D,p int64
_=A
q=m.G0
c=q-16
m.G0=c
j= *_i32(a,uint32(l3)+16)
if j==0{goto b
}
d=l3+20
r=Fn37997(m,d)
a=m.M
if r!=j{goto b
}
if d==0{goto e
}
e=1
f=Fn15204(m,d,-1,e)
a=m.M
if f==0{g=e
goto c
}
if d==f{g=e
goto c
}
s=int32(*_u8(a,uint32(f)))
g=base.B2i32(s&255!=0)
c:k=g
f:if k==0{goto g
}
b:Fn11511(m,2,8938545,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
o= -1
h:m.G0=c+16
return o
g:l=Fn1861(m,l0,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=Fn11436(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l4)+16)
*_i32(a,uint32(b)+16)=w
D= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(b)+8)=D
p= *_i64(a,uint32(l4))
*_i64(a,uint32(b))=p
if base.I32_wrap_i64(p)==28090144{goto i
}
j:h= *_i32(a,uint32(b)+12)
if h!=0{goto k
}
l:i= *_i32(a,uint32(b)+16)
if i!=0{goto m
}
n: *_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=b
A=Fn13286(m,l,l3,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if l5!=0{goto o
}
d: *_i32(a,uint32(l)+56)=2
o=0
goto h
e:k= -1
goto f
a:return 0
i:n=Fn11446(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.MemoryCopy(m,n,int32(28090144),int32(156))
*_i32(a,uint32(b))=n
*(*int32)(unsafe.Add(a,_consts[14]))=0
goto j
k:y= *_i32(a,uint32(h))
*_i32(a,uint32(h))=y+1
goto l
m:z= *_i32(a,uint32(i))
*_i32(a,uint32(i))=z+1
goto n
o:m.T0[l5].(func(*base.Module,int32,int32,int32))(m,l1,l2,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto d
goto d
}
func Fn1908(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,p,j,k,e,q,r,c,l,s,t,h,u,v,w int32
var f,i,x,y,d,z,A,B,C,n,D,g int32
o= *_i32(a,uint32(l1)+24)
if o==0{goto c
}
b=l1
b:p= *_i32(a,uint32(b)+8)
switch p-1{case 0:goto d
default:case 2:goto e
}
*_i32(a,uint32(l0))=1244
r= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(r))=b
return b
a:l= *_i32(a,uint32(c)+12)
s= *_i32(a,uint32(l)+48)
t= *_i32(a,uint32(s)+12)
if t==0{goto f
}
*_i32(a,uint32(l0))=1244
f= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(c)+28)
if i!=0{goto g
}
y= *_i32(a,uint32(l0)+4)
d=Fn3761(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto h
}
*_i32(a,uint32(c)+28)=d
A= *_i32(a,uint32(f)+16)
*_i32(a,uint32(d)+16)=A
B= *_i32(a,uint32(l)+48)
C= *_i32(a,uint32(B)+12)
n= *_i32(a,uint32(C))
*_i32(a,uint32(d)+12)=n
D= *_i32(a,uint32(n)+4)
*_i32(a,uint32(d)+8)=D
g=d
i: *_i32(a,uint32(f))=g
*_i32(a,uint32(f)+24)=g
return g
c:c=l1
goto a
e:k= *_i32(a,uint32(b)+24)
if k!=0{goto j
}
e=b
k:q= *_i32(a,uint32(e)+24)
if q!=0{b=e
goto b
}
c=e
goto a
d:j= *_i32(a,uint32(b)+24)
if j==0{c=b
goto a
}
b=j
goto b
j:e=k
goto k
f:h= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(h)+20)
if u!=0{v= *_i32(a,uint32(h)+4)
*_i32(a,uint32(l0))=v
w= *_i32(a,uint32(h))
return w
}
return 0
g:x= *_i32(a,uint32(f)+16)
*_i32(a,uint32(i)+16)=x
g=i
goto i
h:return 0
}
func Fn1909(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,h,i,w,j,c,x,k,d,y,l,e,n,o,z,p int32
var A,q,r,B,s,t,u,C,f,v int32
var g float64
b= *_i32(a,uint32(l1)+32)
h= *_i32(a,uint32(b)+16)
i= *_i32(a,uint32(l1)+12)
w= *_i32(a,uint32(i)+24)
if w!=8{goto c
}
k=h
d:d= *_i32(a,uint32(k)+28)
if d==0{goto b
}
y=int32(*_u8(a,uint32(d)+4))
if y!=1{k=d
goto d
}
f=d
e: *_i32(a,uint32(b)+16)=f
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0))=1239
v= *_i32(a,uint32(b))
*_i32(a,uint32(v)+16)=f
return v
b:l= *_i32(a,uint32(b)+32)
e= *_i32(a,uint32(i)+28)
n= *_i32(a,uint32(e))
if n==0{goto f
}
z= *_i32(a,uint32(e)+4)
g=base.F64_div(base.F64_sub(base.F64_convert_i32_u(l),base.F64_convert_i32_s(z)),base.F64_convert_i32_s(n))
if base.F64_ge(g,float64(0))==0{goto a
}
if base.F64_ne(base.F64_sub(g,base.F64_trunc(g)),float64(0))!=0{goto a
}
g:p= *_i32(a,uint32(l0)+12)
A=int32(*_u8(a,uint32(p)+36))
if A!=0{goto h
}
q=1240
i:t=p
u=q
j: *_i32(a,uint32(l0))=u
C= *_i32(a,uint32(t))
return C
c:j=h
k:c= *_i32(a,uint32(j)+24)
if c==0{goto b
}
x=int32(*_u8(a,uint32(c)+4))
if x!=1{j=c
goto k
}
f=c
goto e
a:r= *_i32(a,uint32(l0)+12)
B=int32(*_u8(a,uint32(r)+36))
if B!=0{goto l
}
s=1241
m:t=r
u=s
goto j
f:o= *_i32(a,uint32(e)+4)
if o<0{goto a
}
if o==l{goto g
}
goto a
h:q=1249
goto i
l:s=1250
goto m
}
func Fn1922(m*base.Module,l0 int32){a:=m.M
var b,j,k,t,d,u,l,e,f,v,n,w,c,x int32
var y,o,g,z,h,p,q,r,A,B,s,i int64
b= *_i32(a,uint32(l0))
j= *_i32(a,uint32(b)+40)
if j!=0{goto a
}
b:return
a: *_i32(a,uint32(b)+40)=j-1
y= *_i64(a,uint32(b)+8)
k=Fn1910(m,y)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
o= *_i64(a,uint32(b)+8)
g= *_i64(a,uint32(b)+32)
if 0<g{goto d
}
s=o
i=g
e:c=Fn11470(m,1,48)
a=m.M
x=m.ExcPending
if x==0{*_i64(a,uint32(c)+32)=i
*_i64(a,uint32(c)+24)=i
*_i64(a,uint32(c)+16)=0
*_i64(a,uint32(c)+8)=s
*_i32(a,uint32(c))=k
*_i32(a,uint32(l0))=c
goto b
}
c:return
d:z= *_i64(a,uint32(b)+16)
d=k
h=z
p=g
f:u= *_i32(a,uint32(b))
l=4
e=u+base.I32_wrap_i64(h&(o+4294967295))<<(uint(l)%32)
f= *_i32(a,uint32(e))
v= *_i32(a,uint32(e)+4)
n= *_i32(a,uint32(e)+8)
*_i32(a,uint32(d+8))=n
*_i32(a,uint32(d+l))=v
*_i32(a,uint32(d))=f
if n&65280!=0{goto g
}
h:q=1
r=p-q
if r!=0{d=d+16
h=h+q
p=r
goto f
}
A= *_i64(a,uint32(b)+8)
B= *_i64(a,uint32(b)+32)
s=A
i=B
goto e
g:w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
goto h
}
func Fn2175(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,c,l,n,o,d,p,q,r,s,e,f,g,b,t,h int32
var u,v,w,i,x,y,j,z,A,B,C,D,E,F,G,H int32
var I int32
_,_,_=B,E,H
k=m.G0
c=k-16
m.G0=c
l= *_i32(a,uint32(l0)+28)
if l!=0{goto c
}
o= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(o-8))
p= *_i32(a,uint32(d))
q= *_i32(a,uint32(p)+12)
r=Fn13257(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=r
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+8)
if f==0{goto b
}
g= *_i32(a,uint32(e))
b=g+16
d:t=int32(*_u8(a,uint32(b-8)))
if t!=0{goto e
}
f:if uint32(b+16)<uint32(g+f<<5){b=b+32
goto d
}
b:m.G0=c+16
return
c:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
e:h=b-16
u=Fn13254(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=u
w=int32(*_u8(a,uint32(b-7)))
if w!=0{goto g
}
h:y=int32(*_u8(a,uint32(b+9)))
if y!=0{goto i
}
j:A= *_i32(a,uint32(c))
B=Fn13301(m,A,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(c))
E=Fn13301(m,D,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l1))
H=Fn13301(m,G,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto f
g:i= *_i32(a,uint32(h))
x= *_i32(a,uint32(i))
*_i32(a,uint32(i))=x+1
goto h
i:j= *_i32(a,uint32(b))
z= *_i32(a,uint32(j))
*_i32(a,uint32(j))=z+1
goto j
}
func Fn2210(m*base.Module,l0 int32)int32{a:=m.M
var z,b,j,k,A,B,c,l,C,D,n,E,o,F,p,q int32
var e,G,r,i,f,H,g,s,I,t,h,u,J,v,K,L int32
var N,O,w,x,P,Q,R,y int32
var d,S,T int64
_=Q
z=m.G0
b=z-32
m.G0=b
j= *(*int32)(unsafe.Add(a,_consts[15]))
if j!=0{goto f
}
k=Fn38022(m,56)
a=m.M
*(*int32)(unsafe.Add(a,_consts[15]))=k
Fn13253(m,k,0,1491,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[15]))
c=B
g:d=base.I64_extend_i32_u(l0)
l=0
C=int32(*_u8(a,uint32(c)+8))
if C&4!=0{goto h
}
o= *_i32(a,uint32(c)+16)
F= *_i32(a,uint32(c)+12)
p= *_i32(a,uint32(o+(F|base.I32_wrap_i64(d))<<2))
if p== -1{i=l
goto b
}
q=p
i:e=q+o
T= *_i64(a,uint32(e)+16)
if T!=d{goto c
}
G= *_i32(a,uint32(e)+24)
if G!=0{goto c
}
f=e
d:if f!=0{goto j
}
g=Fn38022(m,56)
a=m.M
s=0
Fn13253(m,g,s,s,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
t=int32(*_u16(a,uint32(l0)))
if t!=65533{goto k
}
l:P= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=g
Q=Fn13300(m,P,d,b+16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
y=g
m:m.G0=b+32
return y
f:c=j
goto g
a:return 0
b:f=i
goto d
h:S=int64(*_u32(a,uint32(c)+20))
if uint64(d)<uint64(S){goto n
}
o:f=0
goto d
n:D= *_i32(a,uint32(c)+16)
n=D+base.I32_wrap_i64(d)<<4
E=int32(*_u8(a,uint32(n)+8))
if E!=0{i=n
goto b
}
goto o
p:i=l
goto b
c:r= *_i32(a,uint32(e)+12)
if r!= -1{q=r
goto i
}
goto p
j:H= *_i32(a,uint32(f))
y=H
goto m
k:h=l0
u=t
q:J= *_i32(a,uint32(h+4))
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=J
v=Fn13297(m,g,base.I64_extend_i32_u(u)&65535,b+16)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if v!=0{goto r
}
e:N=int32(*_u16(a,uint32(h)))
*_i32(a,uint32(b))=N
Fn13870(m,16,8433034,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s:w=h+8
x=int32(*_u16(a,uint32(w)))
if x!=65533{h=w
u=x
goto q
}
goto l
r:L= *_i32(a,uint32(v))
if L!=0{goto s
}
goto e
goto e
}
func Fn2393(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,l,c,n,o,p,q,e,r,s int32
var t,u,v,w,d,x,y,z,A,B int32
_,_=o,z
f=m.G0
b=f-32
m.G0=b
g= *_i32(a,uint32(l0)+28)
h= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+16)=b+28
i=Fn11538(m,g,9242667,b+16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
k= *_i32(a,uint32(b)+28)
l= *_i32(a,uint32(k))
c= *_i32(a,uint32(l-8))
if c==0{goto d
}
q=int32(*_u8(a,uint32(c)+uint32(_consts[18])))
if q==0{goto e
}
s=int32(*_u8(a,uint32(c)+uint32(_consts[19])))
if s==1{goto f
}
v=Fn2428(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=v
g:if d==2{goto c
}
x=int32(*_u8(a,uint32(c)+uint32(_consts[20])))
if x==1{goto h
}
i:if d!=0{goto c
}
*_i32(a,uint32(b))=c+148
Fn10898(m,0,2,8635152,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
b:m.G0=b+32
return
a:return
d:n= *(*int32)(unsafe.Add(a,_consts[17]))
o=Fn11970(m,n,9048492,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:e=0
Fn10898(m,e,2,8879875,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto b
f:t=Fn2430(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=t
goto g
h:y= *_i32(a,uint32(c)+uint32(_consts[21]))
z=Fn11207(m,y,3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+uint32(_consts[21]))=0
goto i
}
func Fn2448(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,c,y,n,z,d,A,e,b,B,C,f,D,o,E,i int32
var j,p,q,r,g,s,h,t,F,k,G,l,H,I,J,u int32
var K,L,N,O,P int32
var v,Q,w int64
x=m.G0
c=x-16
m.G0=c
y= *_i32(a,uint32(l0)+28)
if y!=2{goto f
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[22]))
B=int32(*_u8(a,uint32(l0)+56))
if B==8{goto g
}
k=b
h:if k!=0{goto i
}
Fn11503(m,9,1,0,18,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=c+16
return
f:n=2
Fn11502(m,n,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
A=m.ExcPending
if A==0{goto b
}
a:return
e:O= *_i32(a,uint32(e))
P= *_i32(a,uint32(O-8))
*_u32(a,uint32(P)+uint32(_consts[23]))=uint32(w)
*_i32(a,uint32(l1)+8)=3
goto b
j:Q= *_i64(a,uint32(c)+8)
w=Q
goto e
i:L= *_i32(a,uint32(k)+4)
Fn11503(m,3,1,L+20,0,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
c:l=l0- -64
H=int32(*_u8(a,uint32(l0)+72))
if H==4{goto k
}
I=Fn11526(m,l,c+8,2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto j
}
u=0
Fn11503(m,9,2,u,u,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
g:if b==0{goto c
}
C= *_i32(a,uint32(e))
f= *_i32(a,uint32(C)+16)
if f==b{goto c
}
D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto l
}
r=f
m:g= *_i32(a,uint32(r)+8)
s=base.B2i32(g==b)
if g==b{h=s
goto d
}
if g!=0{r=g
goto m
}
h=s
d:t=h
n:if t!=0{goto c
}
F= *(*int32)(unsafe.Add(a,_consts[22]))
k=F
goto h
l:o= *_i32(a,uint32(f)+312)
if o==0{goto o
}
E= *_i32(a,uint32(f)+328)
i=E
j=o-1
p:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{h=q
goto d
}
if j!=0{i=i+4
j=j-1
goto p
}
h=q
goto d
o:t=0
goto n
k:v= *_i64(a,uint32(l))
*_i64(a,uint32(c)+8)=v
w=v
goto e
}
func Fn2453(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,c,y,n,z,d,A,e,b,B,C,f,D,o,E,i int32
var j,p,q,r,g,s,h,t,F,k,G,l,H,I,J,u int32
var K,L,N,O,P int32
var v,Q,w int64
x=m.G0
c=x-16
m.G0=c
y= *_i32(a,uint32(l0)+28)
if y!=2{goto f
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[22]))
B=int32(*_u8(a,uint32(l0)+56))
if B==8{goto g
}
k=b
h:if k!=0{goto i
}
Fn11503(m,9,1,0,18,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=c+16
return
f:n=2
Fn11502(m,n,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
A=m.ExcPending
if A==0{goto b
}
a:return
e:O= *_i32(a,uint32(e))
P= *_i32(a,uint32(O-8))
*_u32(a,uint32(P)+uint32(_consts[24]))=uint32(w)
*_i32(a,uint32(l1)+8)=3
goto b
j:Q= *_i64(a,uint32(c)+8)
w=Q
goto e
i:L= *_i32(a,uint32(k)+4)
Fn11503(m,3,1,L+20,0,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
c:l=l0- -64
H=int32(*_u8(a,uint32(l0)+72))
if H==4{goto k
}
I=Fn11526(m,l,c+8,2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto j
}
u=0
Fn11503(m,9,2,u,u,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
g:if b==0{goto c
}
C= *_i32(a,uint32(e))
f= *_i32(a,uint32(C)+16)
if f==b{goto c
}
D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto l
}
r=f
m:g= *_i32(a,uint32(r)+8)
s=base.B2i32(g==b)
if g==b{h=s
goto d
}
if g!=0{r=g
goto m
}
h=s
d:t=h
n:if t!=0{goto c
}
F= *(*int32)(unsafe.Add(a,_consts[22]))
k=F
goto h
l:o= *_i32(a,uint32(f)+312)
if o==0{goto o
}
E= *_i32(a,uint32(f)+328)
i=E
j=o-1
p:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{h=q
goto d
}
if j!=0{i=i+4
j=j-1
goto p
}
h=q
goto d
o:t=0
goto n
k:v= *_i64(a,uint32(l))
*_i64(a,uint32(c)+8)=v
w=v
goto e
}
func Fn2485(m*base.Module,l0 int32)int32{a:=m.M
var u,e,v,w,x,h,y,i,z,j,A,k,B,g,l,C int32
var n,o,d,D,f,E,p,q,F,r,s,G,H,I,t,b int32
var J,c int32
u=m.G0
e=u-16
m.G0=e
if l0!=0{goto e
}
f=Fn11470(m,1,32)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(f)+24)=1625
*_i32(a,uint32(f)+12)=1626
*_i32(a,uint32(f)+8)=1627
c=f
c:m.G0=e+16
return c
f:p=int32(*_u8(a,uint32(l0)+8))
if p==10{goto g
}
r=l0
s=p
h:switch s&255-2{case 0:goto i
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
default:t=8793884
}
x:b=t
a: *_i32(a,uint32(e))=b
Fn11510(m,2,8757126,e)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
c=0
goto c
e:v=int32(*_u8(a,uint32(l0)+8))
switch v-6{case 0:goto y
default:goto f
case 3:goto z
}
d:d=Fn11470(m,1,8228)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(d)+28)=n
*_i32(a,uint32(d)+24)=o
*_i32(a,uint32(d)+12)=1623
*_i32(a,uint32(d)+8)=1624
c=d
goto c
y:i= *_i32(a,uint32(l0))
z= *_i32(a,uint32(i)+16)
j=i+20
A=Fn37997(m,j)
a=m.M
if z!=A{goto A
}
g=0
l=Fn11241(m,j,9136329,8,g,g)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if l==0{c=g
goto c
}
n=l
o=1622
goto d
z:w= *(*int32)(unsafe.Add(a,_consts[25]))
x= *(*int32)(unsafe.Add(a,_consts[26]))
h=Fn13506(m,l0,8783558,w,x)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if h!=0{n=h
o=1628
goto d
}
c=0
goto c
b:return 0
A:k=0
Fn11510(m,2,8582618,k)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
c=k
goto c
v:t=8787396
goto x
j:b=8879606
goto a
i:b=8905609
goto a
q:base.Wasm_trap_unreachable()
for{}
w:b=8524527
goto a
u:b=9023364
goto a
t:b=9017202
goto a
n:b=8423666
goto a
s:b=8952703
goto a
r:b=8952984
goto a
p:b=8987399
goto a
m:b=8850815
goto a
l:b=8524692
goto a
k:b=8482294
goto a
o:G= *_i32(a,uint32(r))
H= *_i32(a,uint32(G)+16)
I= *_i32(a,uint32(H)+4)
b=I+20
goto a
g:q= *_i32(a,uint32(l0))
F=int32(*_u8(a,uint32(q)+16))
r=q+8
s=F
goto h
}
func Fn2616(m*base.Module,l0 float64,l1 float64)float64{if base.F64_lt(l0,float64(-2))!=0{return float64(0)
}
if base.F64_lt(l0,float64(-1))!=0{return base.F64_sub(float64(1.7777777910232544),base.F64_mul(l0,base.F64_sub(float64(-3.3333332538604736),base.F64_mul(l0,base.F64_add(base.F64_mul(l0,float64(0.3888888657093048)),float64(2))))))
}
if base.F64_lt(l0,float64(0))!=0{return base.F64_add(base.F64_mul(base.F64_mul(l0,l0),base.F64_add(base.F64_mul(l0,float64(-1.1666666269302368)),float64(-2))),float64(0.8888888955116272))
}
if base.F64_lt(l0,float64(1))!=0{return base.F64_add(base.F64_mul(base.F64_mul(l0,l0),base.F64_add(base.F64_mul(l0,float64(1.1666666269302368)),float64(-2))),float64(0.8888888955116272))
}
if base.F64_lt(l0,float64(2))==0{return float64(0)
}
return base.F64_add(base.F64_mul(l0,base.F64_add(base.F64_mul(l0,base.F64_add(base.F64_mul(l0,float64(-0.3888888657093048)),float64(2))),float64(-3.3333332538604736))),float64(1.7777777910232544))
}
func Fn2844(m*base.Module,l0 int32,l1 int32,l2 int32){d:=m.M
var k,s,a,l,t,b,e,f,g,n,c,h,i,o,j,p int32
var q,r,u int32
_=t
k=l0+l2&-8
s= *(*int32)(unsafe.Add(d,uint32(k)))
a=l2&7
l=a<<3
t=base.B2i32(uint32(a)<4)
if uint32(a)<4{b=l1<<(uint(l)%32)
}else{b=0
}
e=(int32(uint32(b)>>1)^b)&572662306*3^b
f=(int32(uint32(e)>>2)^e)&202116108*5^e
g=(int32(uint32(f)>>4)^f)&15728880*17^f
n=(int32(uint32(g)>>8)^g)&65280*257^g
if uint32(a)<4{c=0
}else{c=l1<<(uint(l-32)%32)
}
h=(int32(uint32(c)>>1)^c)&572662306*3^c
i=(int32(uint32(h)>>2)^h)&202116108*5^h
o=4
j=(int32(uint32(i)>>(uint(o)%32))^i)&15728880*17^i
p=(int32(uint32(j)>>8)^j)&65280*257^j
q=16
*(*int32)(unsafe.Add(d,uint32(k)))=s^(n&65535|p<<(uint(q)%32))
r=l0+(l2|o)&-4
u= *(*int32)(unsafe.Add(d,uint32(r)))
*(*int32)(unsafe.Add(d,uint32(r)))=u^(p&-65536|int32(uint32(n)>>(uint(q)%32)))
return
}
func Fn3052(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,b,k,l,n,o,p,g,q,h,r,s,t,i,u int32
var v,w,x,d,j,y,e int32
f=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+48)=f
*_i32(a,uint32(b)+44)=f
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-32))=c+ -12
*_i32(a,uint32(b)+28)=c+ -20
*_i32(a,uint32(b)+24)=c+ -8
*_i32(a,uint32(b)+20)=c+ -16
*_i32(a,uint32(b)+16)=c+ -4
l=Fn11538(m,k,9198477,c+-48)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto d
}
e:m.G0=b- -64
return
a:return
d:o= *_i32(a,uint32(b)+48)
if uint32(o)<=63{goto f
}
g: *_i32(a,uint32(b))=64
g=2
Fn10898(m,0,g,8553942,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=g
b: *_i32(a,uint32(l1)+8)=e
goto e
h:h= *_i32(a,uint32(b)+52)
r= *_i32(a,uint32(h)+16)
s= *_i32(a,uint32(b)+56)
t= *_i32(a,uint32(b)+60)
i=Fn3037(m,h+20,r,c+-24,s,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+56)
w= *_i32(a,uint32(b)+60)
Fn3040(m,i,v,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d= *_i32(a,uint32(b)+40)
if i!=0{goto c
}
if d==0{goto c
}
*_i32(a,uint32(l1))=d
e=262
goto b
f:p= *_i32(a,uint32(b)+44)
if uint32(p)<64{goto h
}
goto g
c:j=2
if d==0{e=j
goto b
}
Fn11415(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=j
goto b
}
func Fn3088(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,k,b,l,n,e,f,o,p,q,c,r,g,s,t,u int32
var h,v,i,w,x,j int32
d=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(l4))=d
*_i32(a,uint32(b)+12)=d
if l3<d{goto c
}
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l1))
Fn35784(m,l,n,b+12,l2,l3,-1,l4)
a=m.M
e= *_i32(a,uint32(l4))
switch e{case 0:goto d
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto a
case 15:goto e
default:}
if e!= -124{goto a
}
e:q= *_i32(a,uint32(b)+12)
c=Fn11465(m,q+1,2,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
g=0
*_i32(a,uint32(l4))=g
s= *_i32(a,uint32(b)+12)
Fn35784(m,c,s+1,g,l2,l3,-1,l4)
a=m.M
t= *_i32(a,uint32(l4))
if 0<t{goto f
}
h= *_i32(a,uint32(b)+12)
v=0
*_u16(a,uint32(c+h<<1))=uint16(v)
i= *_i32(a,uint32(l0))
if i!=0{goto g
}
j=h
h: *_i32(a,uint32(l1))=j
*_i32(a,uint32(l0))=c
a:m.G0=b+16
return
c: *_i32(a,uint32(l4))=15
goto a
d:f= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1))=f
o= *_i32(a,uint32(l0))
p=0
*_u16(a,uint32(o+f<<1))=uint16(p)
goto a
b:return
f:Fn11415(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto a
g:Fn11415(m,i)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x= *_i32(a,uint32(b)+12)
j=x
goto h
}
func Fn3219(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,w,x,y,z,g,A,h,B,c,f,i,C,j,k,D int32
var l,n,o,p,E,F,d,e,q,r,G,s,H,t,I,u int32
var J,v,K,L,N,O int32
b=0
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
m.G0=y-32
Fn3096(m,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=1
A= *_i32(a,uint32(l0)+28)
if A!=g{goto e
}
c=l0+48
f=0
i=int32(*_u8(a,uint32(l0)+56))
if i==8{goto f
}
switch i-1{case 0:d=f
e=b
goto b
default:case 5:goto g
}
j=1
k=Fn11520(m,c,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if k!=0{d=f
e=k
goto b
}
l=9
n=c
o=j
p=35
h:Fn11503(m,l,o,0,p,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c:O=m.G0
m.G0=O+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
b:q= *_i32(a,uint32(l0)+16)
r=q-32
Fn3096(m,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
s=q-24
H= *_i32(a,uint32(s))
if H==0{goto i
}
u=Fn3284(m,d,e,r,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if u==0{goto j
}
v= *_i32(a,uint32(s))
K= *_i32(a,uint32(v))
L= *_i32(a,uint32(K)+92)
m.T0[L].(func(*base.Module,int32,int32))(m,v,u)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto c
f:F= *_i32(a,uint32(c))
d=F
e=b
goto b
e:h=1
Fn11502(m,h,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l=g
n=b
o=b
p=0
goto h
g:C= *_i32(a,uint32(c))
d=f
e=C
goto b
i:t=0
Fn13876(m,t,8656298,t)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
j: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn3426(m*base.Module,l0 int32)int32{a:=m.M
var n,o,p,q,r,s,b,t,u,d,v,w,f,x,g,y int32
var h,e,i,z,j,k,A,c,B,C,l,D,E int32
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
q= *_i32(a,uint32(l0)+16)
r= *(*int32)(unsafe.Add(a,_consts[27]))
s= *_i32(a,uint32(r)+292)
b=m.T0[s].(func(*base.Module,int32)int32)(m,q)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn13604(m,b,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d= *_i32(a,uint32(l0-32))
if d!=0{goto d
}
l=0
Fn13876(m,l,8641560,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:E=m.G0
m.G0=E+32
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:v= *_i32(a,uint32(d))
w= *_i32(a,uint32(v)+16)
f=m.T0[w].(func(*base.Module,int32)int32)(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f==0{goto e
}
*_i32(a,uint32(b-32))=f
h=24
e= *_i32(a,uint32(l0-h))
i=20
z= *_i32(a,uint32(l0-i))
j=16
k= *_i32(a,uint32(l0-j))
*_i32(a,uint32(b-j))=k
*_i32(a,uint32(b-i))=z
*_i32(a,uint32(b-h))=e
if k&65280!=0{goto f
}
g:c= *_i32(a,uint32(l0-8))
if c==0{goto b
}
B=int32(*_u8(a,uint32(c)+4))
if B&64==0{goto h
}
i: *_i32(a,uint32(b-8))=c
goto b
e:g=0
Fn13876(m,g,8641530,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f:A= *_i32(a,uint32(e))
*_i32(a,uint32(e))=A+1
goto g
h:C= *_i32(a,uint32(c))
*_i32(a,uint32(c))=C+1
goto i
}
func Fn3435(m*base.Module,l0 int32){a:=m.M
var n,o,p,e,q,r,s,g,t,u,d,v,h,w,x,f int32
var y,z,i,A,b,c,B,j,C,D int32
var k,l int64
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
e= *_i32(a,uint32(l0)+124)
q= *_i32(a,uint32(l0)+64)
r= *_i32(a,uint32(q)+24)
m.T0[r].(func(*base.Module,int32))(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g= *_i32(a,uint32(e)+8)
t= *_i32(a,uint32(g))
u= *_i32(a,uint32(t)+56)
d=m.T0[u].(func(*base.Module,int32)int32)(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d== -1{goto b
}
h= *_i32(a,uint32(e)+8)
w= *_i32(a,uint32(h))
x= *_i32(a,uint32(w)+52)
f=m.T0[x].(func(*base.Module,int32)int32)(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if f== -1{goto b
}
z= *_i32(a,uint32(l0)+120)
switch z-1{case 0:goto e
case 1:goto f
default:}
g:A= *_i32(a,uint32(e)+16)
b=f-d
c=Fn11462(m,(b+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
j=c+20
if b!=0{goto h
}
i: *_i32(a,uint32(l0)+88)=262
*_i32(a,uint32(l0)+80)=c
C=0
*_u8(a,uint32(b+j))=uint8(C)
b:D=m.G0
m.G0=D+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
c: *_i64(a,uint32(i+l0))=l
goto g
f:k=base.I64_extend_i32_s(f)
*_i64(a,uint32(l0)+72)=k
l=k
i=128
goto c
e:l=base.I64_extend_i32_s(d)
i=72
goto c
h:base.MemoryCopy(m,j,d+A+20,b)
goto i
}
func Fn3453(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,s,t,u,b,v,f,w,g,x,c,y,h,z,A,i int32
var j,k,l,B,C,n,D,d,o,E,F,G,H,I,J,p int32
var q,K,r int64
e=0
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
b=u-16
m.G0=b
Fn3096(m,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=1
w= *_i32(a,uint32(l0)+28)
if w!=f{goto e
}
c=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==4{goto f
}
h=1
z=Fn11526(m,c,b+8,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto g
}
i=c
j=h
k=9
h:l=0
Fn11503(m,k,j,l,l,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
a:return
c:if uint64(r-2147483648)<=18446744069414584319{goto i
}
n= *_i32(a,uint32(l0)+16)
Fn3096(m,n-40)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d= *_i32(a,uint32(n-32))
if d==0{goto j
}
F= *_i32(a,uint32(b)+8)
G= *_i32(a,uint32(d))
H= *_i32(a,uint32(G)+68)
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,d,F)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto k
}
p=2
l: *_i32(a,uint32(l1)+8)=p
goto b
g:K= *_i64(a,uint32(b)+8)
r=K
goto c
e:g=1
Fn11502(m,g,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=e
j=e
k=f
goto h
f:q= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=q
r=q
goto c
i: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,1,9101494,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
j:o=0
Fn13876(m,o,8641601,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
k:p=3
goto l
}
func Fn3855(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,z,b,A,B,h,f,i,C,l,D,E,F,n,G,H int32
var j,d,I,J,K,o,L,N,p,q,g,r,s,O,P,t int32
var u,k,Q,e,v,R,S,T,w,x,U,V,W,X,Y,Z int32
var y int32
c= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(c)+4)
b=Fn3826(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b==0{goto c
}
h= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(h)+4)
if f!=0{goto d
}
*_i32(a,uint32(h))=b
l=h
e: *_i32(a,uint32(l)+4)=b
*_i32(a,uint32(b))=9
D= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=1
*_i32(a,uint32(b)+4)=D
E= *_i32(a,uint32(l0)+8)
F= *_i32(a,uint32(E)+4)
n=Fn3909(m,l1,b+8,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if n==0{goto f
}
y=n
g:return y
a:return 0
c:B=0
*_u8(a,uint32(l0)+160)=uint8(B)
*_i32(a,uint32(l0)+164)=2
return 1
d:i= *_i32(a,uint32(f)+40)
if i!=0{goto h
}
i: *_i32(a,uint32(b)+40)=i
*_i32(a,uint32(b)+44)=f
*_i32(a,uint32(f)+40)=b
C= *_i32(a,uint32(c)+4)
l=C
goto e
h: *_i32(a,uint32(i)+44)=b
goto i
f:H=21373088
j= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(b)+12)
I=int32(*_u8(a,uint32(j+d-1)))
J=int32(*_u8(a,uint32(I)+uint32(_consts[28])))
K=int32(*_u8(a,uint32(j)))
o=int32(*_u8(a,uint32(K)+uint32(_consts[28])))
L= *(*int32)(unsafe.Add(a,_consts[29]))
N=base.I32_rem_u_s(J*(o*o)+d,L)
p=N<<4
q= *_i32(a,uint32(p)+uint32(_consts[30]))
if q==0{goto b
}
g=p+21373104
r=q
j:s= *_i32(a,uint32(g)+8)
if d==s{goto k
}
if uint32(d)<uint32(s){goto b
}
l:P= *_i32(a,uint32(g)+12)
t=P<<4
u= *_i32(a,uint32(t)+uint32(_consts[31]))
if u!=0{g=H+t
r=u
goto j
}
b:k=0
m:if k!=0{goto n
}
e=0
o:if e==0{goto p
}
T= *_i32(a,uint32(e)+8)
w=0
*_i32(a,uint32(b)+28)=w
*_i32(a,uint32(b)+24)=T
*_i32(a,uint32(c)+8)=b
x= *_i32(a,uint32(e)+16)
*_i32(a,uint32(c)+16)=x
*_i32(a,uint32(c)+12)=x
U= *_i32(a,uint32(c)+4)
V=Fn3905(m,l0,l1,e+20,2717,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto q
}
Fn3865(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
y=w
goto g
k:O=Fn3799(m,r,j,d)
a=m.M
if O==0{goto l
}
k=g
goto m
n:Q= *_i32(a,uint32(k)+4)
e=Q
goto o
p:v=12
*_i32(a,uint32(l0)+164)=v
R= *_i32(a,uint32(l0)+20)
S=1
*_u8(a,uint32(R)+51)=uint8(S)
return v
q:X=0
*_u8(a,uint32(l0)+160)=uint8(X)
*_i32(a,uint32(l0)+164)=2
Y= *_i32(a,uint32(l0)+164)
return Y
}
func Fn4055(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,b,c,o,d,p,i,q,j,r,s,k,t,l int32
var n,u,v,e int32
f= *_i32(a,uint32(l1))
if uint32(f)<uint32(l2){goto a
}
b:return 0
a:g=f
c:h= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(g))
if uint32(c)<=65535{goto d
}
if uint32(h)<uint32(b+4){goto e
}
d=1
*_i32(a,uint32(l0)+12)=b+d
p= *_i32(a,uint32(l0)+4)
i=c-65536
q=int32(uint32(i)>>10)
*_u8(a,uint32(p+b))=uint8(q)
j= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=j+d
r= *_i32(a,uint32(l0)+4)
s=int32(uint32(i)>>18)|216
*_u8(a,uint32(j+r))=uint8(s)
k= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=k+d
t= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(k+t))=uint8(c)
l=int32(uint32(c)>>8)&3| -36
f:n= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=n+1
u= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(n+u))=uint8(l)
v= *_i32(a,uint32(l1))
e=v+4
*_i32(a,uint32(l1))=e
if uint32(e)<uint32(l2){g=e
goto c
}
goto b
d:if!(uint32(h)<uint32(b+2)){*_i32(a,uint32(l0)+12)=b+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+b))=uint8(c)
l=int32(uint32(c)>>8)
goto f
}
return 15
e:return 15
}
func Fn4075(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var f,c,d,e,g,h,i,n,j,k,l,a int32
if uint32(l3)<=127{goto c
}
f= *(*int32)(unsafe.Add(b,uint32(l1)))
if uint32(l2)<uint32(f+2){a=254
goto a
}
c=255
if 65511<uint32(l3){a=c
goto a
}
if uint32(l3)<=13277{goto d
}
if uint32(l3)<19968{a=c
goto a
}
if uint32(l3)<55204{goto e
}
if uint32(l3)<63744{a=c
goto a
}
if l3==65511{a=c
goto a
}
d=27665424
e= -127488
b:g=int32(*(*uint16)(unsafe.Add(b,uint32(e+(d+l3<<1)))))
if g==65535{a=c
goto a
}
*(*int32)(unsafe.Add(b,uint32(l1)))=f+1
h=190
i=base.I32_div_u_s(g&65535,h)
n=i-127
*(*uint8)(unsafe.Add(b,uint32(f)))=uint8(n)
j=g-i*h+65
k=2
f:l= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(l1)))=l+1
*(*uint8)(unsafe.Add(b,uint32(l)))=uint8(j)
a=k
a:return base.I32_extend8_s(a)
c:j=l3
k=1
goto f
d:if uint32(l3-161)<945{goto g
}
if uint32(l3)<=8212{a=c
goto a
}
d=27584800
e= -16426
goto b
g:d=27582896
e= -322
goto b
e:d=27594944
e= -39936
goto b
}
func Fn4270(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,s,c,t,k,l,d,u,v,n,e,b,w,x,y,z int32
var o,A,B,f,C,g,h,D,E,p,q,F,G,r,i int32
j= *_i32(a,uint32(l2)+24)
if j!=0{goto f
}
g:i=0
b:return i
f:s= *_i32(a,uint32(l1)+16)
c=j
h:t= *_i32(a,uint32(c)+16)
k= *_i32(a,uint32(l1)+64)
if k!=0{goto i
}
j:e=0
c:if e==0{goto k
}
l:r= *_i32(a,uint32(c)+28)
if r!=0{c=r
goto h
}
goto g
i:l= *_i32(a,uint32(t)+28)
d=k
m:u= *_i32(a,uint32(d)+4)
if l==u{e=d
goto c
}
v= *_i32(a,uint32(d)+56)
if l==v{e=d
goto c
}
n= *_i32(a,uint32(d)+68)
if n!=0{d=n
goto m
}
goto j
k:b=Fn3916(m,s)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b==0{goto n
}
x= *_i32(a,uint32(c)+8)
if x!=0{goto o
}
p: *_i32(a,uint32(b)+12)=l3
D= *_i32(a,uint32(c)+16)
E= *_i32(a,uint32(D)+28)
*_i32(a,uint32(b)+4)=E
p= *_i32(a,uint32(l0)+56)
if p!=0{goto q
}
d:Fn3935(m,l1,b)
a=m.M
G=m.ExcPending
if G==0{goto l
}
a:return 0
n:return 2
o:y= *_i32(a,uint32(c)+20)
z= *_i32(a,uint32(c)+24)
o= *_i32(a,uint32(b)+60)
if o!=0{g=o
goto e
}
A= *_i32(a,uint32(b)+16)
B= *_i32(a,uint32(A)+84)
f=Fn3779(m,B,8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+60)=f
if f!=0{g=f
goto e
}
h=2
r:if h!=0{i=h
goto b
}
goto p
e: *_i32(a,uint32(g)+4)=z
*_i32(a,uint32(g))=y
h=0
goto r
q:q=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if q!=0{i=q
goto b
}
goto d
goto d
}
func Fn4292(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,j,q,r,s,t,u,v,w,x,y,c,f,e,g int32
var z,k,l,n,h,i,A,B,C,D,E,o,F,d int32
var G,H,I,J,K,L int64
p=m.G0
b=p-48
m.G0=b
j= *_i32(a,uint32(l1)+40)
switch j-1{case 0:goto e
case 1:goto f
case 2:goto c
case 3:goto g
case 4:goto h
default:}
if j!=101{goto c
}
h:w=Fn4303(m,l0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
d=w
a:m.G0=b+48
return d
c:o=0
Fn4265(m,l0,l1,o)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(l0)+48)=3184
d=o
goto a
f:G= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+40)=G
H= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=H
I= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=I
J= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=J
K= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=K
L= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=L
c= *_i32(a,uint32(b)+16)
f= *_i32(a,uint32(b)+20)
if uint32(f)<=uint32(c){goto i
}
e=c
g=c
j:z=int32(*_u8(a,uint32(e)))
k=z-9
if 23<uint32(k){goto k
}
if int32(1)<<(uint(k)%32)&8388627==0{goto l
}
l=1
n=e+l
if n!=f{e=n
g=g+l
goto j
}
h=f
i=f
d: *_i32(a,uint32(b)+16)=i
A= *_i32(a,uint32(b))
*_i32(a,uint32(b))=A+(h-c)
*_i32(a,uint32(l0)+60)=0
B= *_i32(a,uint32(b)+16)
C= *_i32(a,uint32(b)+20)
if B!=C{goto c
}
D=Fn4303(m,l0,l1)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
d=D
goto a
e:y= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(y)+144)=3
*_i32(a,uint32(l0)+60)=0
d=1
goto a
g:q= *_i32(a,uint32(l0)+4)
r=Fn4274(m,l0,l1,q)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r!=0{goto m
}
t= *_i32(a,uint32(l0)+60)
if t==0{goto n
}
o:u= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(u)+8)=0
v= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(v)+144)=3
d=1
goto a
b:return 0
m:d=1
goto a
n: *_i32(a,uint32(l0)+60)=16
goto o
i:h=c
i=c
goto d
k:h=g
i=e
goto d
l:h=g
i=e
goto d
}
func Fn4380(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bw,b,bx,by,bz,bA,bB,A,B,i,aj,t,ak,al,c,bC int32
var bD,am,bE,an,bF,P,ao,C,bG,bH,ap,aq,ar,Q,as,bI int32
var j,u,k,at,v,au,av,d,bJ,bK,aw,bL,ax,bM,R,ay int32
var D,bN,bO,az,aA,aB,S,aC,bP,g,aD,w,l,aE,x,aF int32
var aG,e,bQ,bR,aH,bS,aI,bT,T,aJ,E,bU,bV,aK,aL,aM int32
var U,aN,bW,h,y,n,aO,z,aP,aQ,f,bX,bY,aR,bZ,aS int32
var b0,V,aT,F,b1,b2,aU,aV,aW,W,aX,b3,b4,b5,aY,b6 int32
var aZ,b7,b8,b9,o int32
var p,X,ca,a0,Y,a1,a2,a3,G,a4,a5,a6,H,Z,a7,cb int64
var cc,q,aa,cd,a8,ab,a9,ba,bb,I,bc,bd,be,J,ac,bf int64
var ce,cf,r,ad,cg,bg,ae,bh,bi,bj,K,bk,bl,bm,L,af int64
var bn,ch,ci,s,ag,cj,bo,ah,bp,bq,br,N,bs,bt,bu,O int64
var ai,bv,ck,cl int64
bw=m.G0
b=bw-128
m.G0=b
bx= *_i32(a,uint32(l0))
switch bx-1{case 0,1:goto o
case 2:goto p
case 3:goto q
default:o=0
}
a:m.G0=b+128
return o
q:aY=Fn9718(m,9165946,1,l1)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
if aY!=0{o=aY
goto a
}
aZ=Fn4381(m,l0+4,l1)
a=m.M
b7=m.ExcPending
if b7!=0{goto b
}
if aZ!=0{o=aZ
goto a
}
b8=Fn9718(m,9165802,1,l1)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
o=b8
goto a
p:A= *_i32(a,uint32(l0)+4)
p=base.I64_extend_i32_u(int32(uint32(A)>>24))
B=128
if p!=0{goto r
}
bE=48
*_u8(a,uint32(b))=uint8(bE)
Q=1
s:as=b+Q
bI=46
*_u8(a,uint32(as))=uint8(bI)
q=base.I64_extend_i32_u(int32(uint32(A)>>16)&255)
j=as+1
u=127-Q
if q!=0{goto t
}
if u==0{goto u
}
bL=48
*_u8(a,uint32(j))=uint8(bL)
S=1
c:aC=S+j
bP=46
*_u8(a,uint32(aC))=uint8(bP)
r=base.I64_extend_i32_u(int32(uint32(A)>>8)&255)
g=aC+1
aD=b+128
w=aD-g
if r!=0{goto v
}
if w==0{goto w
}
bS=48
*_u8(a,uint32(g))=uint8(bS)
U=1
d:aN=U+g
bW=46
*_u8(a,uint32(aN))=uint8(bW)
s=base.I64_extend_i32_u(A&255)
h=aN+1
y=aD-h
if s!=0{goto x
}
if y==0{goto y
}
bZ=48
*_u8(a,uint32(h))=uint8(bZ)
W=1
e:aX=W+h
b3=0
*_u8(a,uint32(aX))=uint8(b3)
b4=Fn9718(m,b,aX-b,l1)
a=m.M
b5=m.ExcPending
if b5!=0{goto b
}
o=b4
goto a
o:by= *_i32(a,uint32(l0)+4)
bz= *_i32(a,uint32(l0)+8)
bA=Fn9718(m,by,bz,l1)
a=m.M
bB=m.ExcPending
if bB==0{o=bA
goto a
}
b:return 0
f:Q=ar
goto s
g:if c!=i+am{goto z
}
A:ar=c
goto f
B:an=c-1
a4=10
a5=base.I64_div_u_s(G,a4)
bF=int32(*_u8(a,uint32(base.I32_wrap_i64(G-a5*a4))+uint32(_consts[32])))
*_u8(a,uint32(b+an))=uint8(bF)
P=an
a6=a5
goto g
r:i=base.I32_wrap_i64(int64(uint64(p)>>63))
aj=i
X=p
C:t=aj+1
ca=base.I64_div_s(X,int64(10))
if 19<=uint64(X+9){aj=t
X=ca
goto C
}
a0=p>>63
Y=p^a0-a0
if uint32(B)<uint32(t){goto D
}
c=t
G=Y
E:if p<0{goto F
}
G:bD=0
*_u8(a,uint32(b+c))=uint8(bD)
if c==i{ar=i
goto f
}
am=1
if(c-i)&am!=0{goto B
}
P=c
a6=G
goto g
D:if B!=t{goto H
}
a3=Y
I:c=B
G=a3
goto E
H:a1=Y
ak=B
J:a2=base.I64_div_u_s(a1,int64(10))
al=ak+1
if t!=al{a1=a2
ak=al
goto J
}
a3=a2
goto I
F:bC=45
*_u8(a,uint32(b))=uint8(bC)
goto G
z:H=a6
ao=i-P
C=b+P-2
K:Z=10
a7=base.I64_div_u_s(H,Z)
cb=base.I64_rem_u_s(a7,Z)
bG=int32(*_u8(a,uint32(base.I32_wrap_i64(cb))+uint32(_consts[32])))
*_u8(a,uint32(C))=uint8(bG)
bH=int32(*_u8(a,uint32(base.I32_wrap_i64(H-a7*Z))+uint32(_consts[32])))
*_u8(a,uint32(C+1))=uint8(bH)
ap=2
cc=base.I64_div_u_s(H,int64(100))
aq=ao+ap
if aq!=0{H=cc
ao=aq
C=C-ap
goto K
}
goto A
h:S=aB
goto c
i:if d!=k+aw{goto L
}
M:aB=d
goto h
N:ax=d-1
bc=10
bd=base.I64_div_u_s(I,bc)
bM=int32(*_u8(a,uint32(base.I32_wrap_i64(I-bd*bc))+uint32(_consts[32])))
*_u8(a,uint32(j+ax))=uint8(bM)
R=ax
be=bd
goto i
t:k=base.I32_wrap_i64(int64(uint64(q)>>63))
at=k
aa=q
O:v=at+1
cd=base.I64_div_s(aa,int64(10))
if 19<=uint64(aa+9){at=v
aa=cd
goto O
}
a8=q>>63
ab=q^a8-a8
if uint32(u)<uint32(v){goto P
}
d=v
I=ab
Q:if q<0{goto R
}
S:bK=0
*_u8(a,uint32(j+d))=uint8(bK)
if d==k{aB=k
goto h
}
aw=1
if(d-k)&aw!=0{goto N
}
R=d
be=I
goto i
P:if u!=v{goto T
}
bb=ab
U:d=u
I=bb
goto Q
T:a9=ab
au=u
V:ba=base.I64_div_u_s(a9,int64(10))
av=au+1
if v!=av{a9=ba
au=av
goto V
}
bb=ba
goto U
R:bJ=45
*_u8(a,uint32(j))=uint8(bJ)
goto S
u:S=0
goto c
L:J=be
ay=k-R
D=j+R-2
W:ac=10
bf=base.I64_div_u_s(J,ac)
ce=base.I64_rem_u_s(bf,ac)
bN=int32(*_u8(a,uint32(base.I32_wrap_i64(ce))+uint32(_consts[32])))
*_u8(a,uint32(D))=uint8(bN)
bO=int32(*_u8(a,uint32(base.I32_wrap_i64(J-bf*ac))+uint32(_consts[32])))
*_u8(a,uint32(D+1))=uint8(bO)
az=2
cf=base.I64_div_u_s(J,int64(100))
aA=ay+az
if aA!=0{J=cf
ay=aA
D=D-az
goto W
}
goto M
j:U=aM
goto d
k:if e!=l+aH{goto X
}
Y:aM=e
goto j
Z:aI=e-1
bk=10
bl=base.I64_div_u_s(K,bk)
bT=int32(*_u8(a,uint32(base.I32_wrap_i64(K-bl*bk))+uint32(_consts[32])))
*_u8(a,uint32(g+aI))=uint8(bT)
T=aI
bm=bl
goto k
v:l=base.I32_wrap_i64(int64(uint64(r)>>63))
aE=l
ad=r
aa:x=aE+1
cg=base.I64_div_s(ad,int64(10))
if 19<=uint64(ad+9){aE=x
ad=cg
goto aa
}
bg=r>>63
ae=r^bg-bg
if uint32(w)<uint32(x){goto ab
}
e=x
K=ae
ac:if r<0{goto ad
}
ae:bR=0
*_u8(a,uint32(g+e))=uint8(bR)
if e==l{aM=l
goto j
}
aH=1
if(e-l)&aH!=0{goto Z
}
T=e
bm=K
goto k
ab:if w!=x{goto af
}
bj=ae
ag:e=w
K=bj
goto ac
af:bh=ae
aF=w
ah:bi=base.I64_div_u_s(bh,int64(10))
aG=aF+1
if x!=aG{bh=bi
aF=aG
goto ah
}
bj=bi
goto ag
ad:bQ=45
*_u8(a,uint32(g))=uint8(bQ)
goto ae
w:U=0
goto d
X:L=bm
aJ=l-T
E=g+T-2
ai:af=10
bn=base.I64_div_u_s(L,af)
ch=base.I64_rem_u_s(bn,af)
bU=int32(*_u8(a,uint32(base.I32_wrap_i64(ch))+uint32(_consts[32])))
*_u8(a,uint32(E))=uint8(bU)
bV=int32(*_u8(a,uint32(base.I32_wrap_i64(L-bn*af))+uint32(_consts[32])))
*_u8(a,uint32(E+1))=uint8(bV)
aK=2
ci=base.I64_div_u_s(L,int64(100))
aL=aJ+aK
if aL!=0{L=ci
aJ=aL
E=E-aK
goto ai
}
goto Y
l:W=aW
goto e
m:if f!=n+aR{goto aj
}
n:aW=f
goto l
ak:aS=f-1
bs=10
bt=base.I64_div_u_s(N,bs)
b0=int32(*_u8(a,uint32(base.I32_wrap_i64(N-bt*bs))+uint32(_consts[32])))
*_u8(a,uint32(h+aS))=uint8(b0)
V=aS
bu=bt
goto m
x:n=base.I32_wrap_i64(int64(uint64(s)>>63))
aO=n
ag=s
al:z=aO+1
cj=base.I64_div_s(ag,int64(10))
if 19<=uint64(ag+9){aO=z
ag=cj
goto al
}
bo=s>>63
ah=s^bo-bo
if uint32(y)<uint32(z){goto am
}
f=z
N=ah
an:if s<0{goto ao
}
ap:bY=0
*_u8(a,uint32(h+f))=uint8(bY)
if f==n{aW=n
goto l
}
aR=1
if(f-n)&aR!=0{goto ak
}
V=f
bu=N
goto m
am:if y!=z{goto aq
}
br=ah
ar:f=y
N=br
goto an
aq:bp=ah
aP=y
as:bq=base.I64_div_u_s(bp,int64(10))
aQ=aP+1
if z!=aQ{bp=bq
aP=aQ
goto as
}
br=bq
goto ar
ao:bX=45
*_u8(a,uint32(h))=uint8(bX)
goto ap
y:W=0
goto e
aj:O=bu
aT=n-V
F=h+V-2
at:ai=10
bv=base.I64_div_u_s(O,ai)
ck=base.I64_rem_u_s(bv,ai)
b1=int32(*_u8(a,uint32(base.I32_wrap_i64(ck))+uint32(_consts[32])))
*_u8(a,uint32(F))=uint8(b1)
b2=int32(*_u8(a,uint32(base.I32_wrap_i64(O-bv*ai))+uint32(_consts[32])))
*_u8(a,uint32(F+1))=uint8(b2)
aU=2
cl=base.I64_div_u_s(O,int64(100))
aV=aT+aU
if aV!=0{O=cl
aT=aV
F=F-aU
goto at
}
goto n
goto n
}
func Fn4401(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,o,i,p,j,k,q,r,e,s,t,u,v,w,f,b int32
var x,y,z,g,l,A,B,C,H,D,E,F,c,n,G,h int32
d=0
switch l2+1{case 0:goto d
case 1:h=d
goto b
default:}
g=l0
l=l2
A=d
e:B=int32(*_u8(a,uint32(g)))
if l3!=0{goto f
}
g:c=1
c:if uint32(l)<uint32(c){goto h
}
if B==l1&255{goto i
}
n=A
j:G=l-c
if G!=0{g=g+c
l=G
A=n
goto e
}
h=n
b:return h
d:o=int32(*_u8(a,uint32(l0)))
if o==0{h=d
goto b
}
i=l0
p=o
j=d
k=d
k:if j!=0{f=j
b=k
goto a
}
q=255
r=p&q
if r==l1&q{goto l
}
e=k
m:if l3!=0{goto n
}
o:f=1
b=e
a:x=1
y=i+x
z=int32(*_u8(a,uint32(y)))
if z!=0{i=y
p=z
j=f-x
k=b
goto k
}
h=b
goto b
l:e=i
goto m
p:w=int32(*_u8(a,uint32(s+r)))
if w!=0{f=w
b=e
goto a
}
return 0
n:s= *_i32(a,uint32(l3)+16)
if s!=0{goto p
}
t=2
u= *_i32(a,uint32(l3)+20)
if u&t!=0{f=t
b=e
goto a
}
v=4
if u&v!=0{f=v
b=e
goto a
}
goto o
f:C= *_i32(a,uint32(l3)+16)
if C!=0{goto q
}
D=2
E= *_i32(a,uint32(l3)+20)
if E&D!=0{c=D
goto c
}
F=4
if E&F!=0{c=F
goto c
}
goto g
q:H=int32(*_u8(a,uint32(B+C)))
c=H
goto c
h:return 0
i:n=g
goto j
}
func Fn4708(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,p,c,g,q,k,r,d,l,s,A,B,t,C,D,u int32
var v,w,x,e,y,h,f,b,i,z,j,n int32
o=0
p=base.B2i32(l3!=o)
c= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l1))
q=g& -4
k=c+q
if q==o{goto c
}
if l3==0{f=c
b=l2
i=p
goto a
}
r=l2+l3<<2
d=c
l=l2
d:s= -1
A=int32(*_u8(a,uint32(d+1)))
B=int32(*_u8(a,uint32(d)))
t=A<<16|B<<24
C=int32(*_u8(a,uint32(d+3)))
D=int32(*_u8(a,uint32(d+2)))
u=t|(C|D<<8)
if 4294965248<=uint32(u-57344){goto e
}
v=u
f:if 1114112<=uint32(t){goto g
}
w=v
h: *_i32(a,uint32(l))=w
x=4
e=l+x
y=base.B2i32(uint32(e)<uint32(r))
h=d+x
if uint32(k)<=uint32(h){f=h
b=e
i=y
goto a
}
if uint32(e)<uint32(r){d=h
l=e
goto d
}
f=h
b=e
i=y
a:if f!=k{j=f
n=b
goto b
}
z=0
if i&base.B2i32(g&3!=z)==z{goto i
}
*_i32(a,uint32(b))= -1
j=c+g
n=b+4
b: *_i32(a,uint32(l0))=j
*_i32(a,uint32(l1))=c+g-j
return(n-l2)>>2
c:f=c
b=l2
i=p
goto a
e:v=s
goto f
g:w=s
goto h
i:j=k
n=b
goto b
}
func Fn4923(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,c,j,k,l,n,o,p,q,r,e,s,t,d,u int32
var v,f,w,g,x,h int32
var y int64
i=m.G0
b=i-32
m.G0=b
*_i64(a,uint32(b)+16)=0
c= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+28
k=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
l=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
n=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
o=Fn11538(m,j,8391991,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!= -1{goto b
}
c:m.G0=b+32
return
a:return
b:q=int32(*_u8(a,uint32(c-8)))
*(*uint8)(unsafe.Add(a,_consts[34]))=uint8(q)
r=int32(*_u8(a,uint32(c-7)))
*(*uint8)(unsafe.Add(a,_consts[35]))=uint8(r)
e=16
y= *_i64(a,uint32(c-e))
*(*uint8)(unsafe.Add(a,_consts[33]))=uint8(base.B2i32(y!=0))
s= *_i32(a,uint32(b)+28)
Fn4885(m,b+e,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*(*uint8)(unsafe.Add(a,_consts[35]))=uint8(n)
*(*uint8)(unsafe.Add(a,_consts[34]))=uint8(l)
*(*uint8)(unsafe.Add(a,_consts[33]))=uint8(k)
d= *_i32(a,uint32(b)+16)
if d!=0{goto d
}
x= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(l1))=x
h=6
e: *_i32(a,uint32(l1)+8)=h
goto c
d:u= *_i32(a,uint32(d)+16)
v=0
*_u8(a,uint32(d+u)+20)=uint8(v)
f= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1))=f
w=int32(*_u8(a,uint32(f)+4))
if w&64!=0{goto f
}
g=262
g:h=g
goto e
f:g=6
goto g
}
func Fn4948(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,c,b,l,n,o,f,p,q,r,d,e,s,t,u int32
var v,w,x,y,z,g,A,B,C,h,D,E,F,G,i int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(b)+52)=o
*_i32(a,uint32(b)+48)=c+ -4
if n==8{goto d
}
f=0
e:p=Fn11539(m,l,f,9242667,c+-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(r))
e= *_i32(a,uint32(d-8))
if e==0{goto f
}
v= *_i32(a,uint32(e)+8)
if uint32(v)<=1{goto g
}
z= *_i32(a,uint32(e))
g= *_i32(a,uint32(z))
if g==0{goto h
}
h= *_i32(a,uint32(g))
D= *_i32(a,uint32(h)+864)
E= *_i32(a,uint32(D)+60)
F=m.T0[E].(func(*base.Module,int32)int32)(m,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto i
}
i=3
j: *_i32(a,uint32(l1)+8)=i
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:f=l0+16
goto e
a:return
f:s= *_i32(a,uint32(d)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b))=t
Fn13876(m,0,9048228,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:w= *_i32(a,uint32(d)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b)+16)=x
Fn13876(m,0,9022407,c+-48)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h:A= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+32)=B
Fn13876(m,0,9022407,c+-32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i:i=2
goto j
}
func Fn4970(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,b,j,k,l,g,n,o,p,d,e,q,r,s,t int32
var u,v,w,x,h,y,z,A,i,B,C,D int32
var E int64
f=0
c=m.G0
b=c+ -64
m.G0=b
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
*_i32(a,uint32(b)+60)=f
l= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(b)+52)=l
*_i32(a,uint32(b)+48)=c+ -4
if k==8{goto c
}
g=f
d:n=Fn11539(m,j,g,9242667,c+-16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(p))
e= *_i32(a,uint32(d-8))
if e==0{goto e
}
t= *_i32(a,uint32(e)+8)
if uint32(t)<=1{goto f
}
x= *_i32(a,uint32(e))
h= *_i32(a,uint32(x))
if h==0{goto g
}
i= *_i32(a,uint32(h))
B= *_i32(a,uint32(i)+864)
C= *_i32(a,uint32(B)+88)
E=m.T0[C].(func(*base.Module,int32)int64)(m,i)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=E
b:m.G0=b- -64
return
c:g=l0+16
goto d
a:return
e:q= *_i32(a,uint32(d)+16)
r= *_i32(a,uint32(q)+4)
*_i32(a,uint32(b))=r
Fn13876(m,0,9048228,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f:u= *_i32(a,uint32(d)+16)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b)+16)=v
Fn13876(m,0,9022407,c+-48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:y= *_i32(a,uint32(d)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b)+32)=z
Fn13876(m,0,9022407,c+-32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
goto b
}
func Fn4976(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,c,b,l,n,o,f,p,q,r,d,e,s,t,u int32
var v,w,x,y,z,g,A,B,C,h,D,E,F,G,i int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(b)+52)=o
*_i32(a,uint32(b)+48)=c+ -4
if n==8{goto d
}
f=0
e:p=Fn11539(m,l,f,9242667,c+-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(r))
e= *_i32(a,uint32(d-8))
if e==0{goto f
}
v= *_i32(a,uint32(e)+8)
if uint32(v)<=1{goto g
}
z= *_i32(a,uint32(e))
g= *_i32(a,uint32(z))
if g==0{goto h
}
h= *_i32(a,uint32(g))
D= *_i32(a,uint32(h)+864)
E= *_i32(a,uint32(D)+36)
F=m.T0[E].(func(*base.Module,int32)int32)(m,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto i
}
i=2
j: *_i32(a,uint32(l1)+8)=i
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:f=l0+16
goto e
a:return
f:s= *_i32(a,uint32(d)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b))=t
Fn13876(m,0,9048228,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:w= *_i32(a,uint32(d)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b)+16)=x
Fn13876(m,0,9022407,c+-48)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h:A= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+32)=B
Fn13876(m,0,9022407,c+-32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i:i=3
goto j
}
func Fn4992(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,l,n,o,f,p,q,r,c,d,s,t,u int32
var v,w,x,y,e,g,z,A,B,C,D,E,F,h,G,H int32
_=B
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
b=k-48
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(b)+36)=o
*_i32(a,uint32(b)+32)=b+44
if n==8{goto d
}
f=0
e:p=Fn11539(m,l,f,9242667,b+32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+44)
c= *_i32(a,uint32(r))
d= *_i32(a,uint32(c-8))
if d==0{goto f
}
v= *_i32(a,uint32(d)+8)
if uint32(v)<=1{goto g
}
e= *_i32(a,uint32(d))
g= *_i32(a,uint32(e))
z= *_i32(a,uint32(g)+4)
A= *_i32(a,uint32(z)+48)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,g,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(e))=0
Fn5106(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+44)
F= *_i32(a,uint32(E))
h=F-8
G= *_i32(a,uint32(h))
Fn11415(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(h))=0
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
d:f=l0+16
goto e
a:return
f:s= *_i32(a,uint32(c)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b))=t
Fn13876(m,0,9048228,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:w= *_i32(a,uint32(c)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b)+16)=x
Fn13876(m,0,9022407,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
goto b
}
func Fn5240(m*base.Module)int32{a:=m.M
var r,b,s,d,t,u,v,e,f,g,h,i,w,x,y,z int32
var A,B,C,D,E,F,j,k,l,n,o,G,H,I,J,K int32
var L,c int32
var p,q int64
r=m.G0
b=r-96
m.G0=b
s=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if s!=0{c=0
goto a
}
p=1
*_i64(a,uint32(b)+80)=p
*_i64(a,uint32(b)+72)=p
*_i32(a,uint32(b)+48)=b- -64
*_i32(a,uint32(b)+64)=0
d= -1
t= *(*int32)(unsafe.Add(a,_consts[40]))
u=Fn14043(m,t,8,b+48)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u== -1{goto c
}
B= *(*int32)(unsafe.Add(a,_consts[44]))
C=int32(*_u8(a,uint32(B)+113))
if C==1{goto d
}
L=1
*(*uint8)(unsafe.Add(a,_consts[39]))=uint8(L)
c=0
a:m.G0=b+96
return c
b:return 0
c:e= *(*int32)(unsafe.Add(a,_consts[41]))
f= *(*int32)(unsafe.Add(a,_consts[42]))
if f==0{goto e
}
h=f
f:if uint32(e)<=76{goto g
}
i=0
h:w=int32(*_u16(a,uint32(i<<1)+uint32(_consts[43])))
x= *_i32(a,uint32(h)+20)
y=Fn37851(m,w+26781896,x)
a=m.M
*_i32(a,uint32(b))=y
z= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(b)+4)=z
Fn5134(m,4,9537038,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c=d
goto a
e:g=28255024
*(*int32)(unsafe.Add(a,_consts[42]))=g
h=g
goto f
g:i=e
goto h
d:q=1
*_i64(a,uint32(b)+80)=q
*_i64(a,uint32(b)+72)=q
*_i32(a,uint32(b)+64)=2
*_i32(a,uint32(b)+32)=b- -64
D= *(*int32)(unsafe.Add(a,_consts[40]))
E=Fn14043(m,D,8,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E!= -1{c=d
goto a
}
j= *(*int32)(unsafe.Add(a,_consts[41]))
k= *(*int32)(unsafe.Add(a,_consts[42]))
if k==0{goto i
}
n=k
j:if uint32(j)<=76{goto k
}
o=0
l:G=int32(*_u16(a,uint32(o<<1)+uint32(_consts[43])))
H= *_i32(a,uint32(n)+20)
I=Fn37851(m,G+26781896,H)
a=m.M
*_i32(a,uint32(b)+16)=I
J= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(b)+20)=J
Fn5134(m,4,9536993,b+16)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
c=d
goto a
i:l=28255024
*(*int32)(unsafe.Add(a,_consts[42]))=l
n=l
goto j
k:o=j
goto l
}
func Fn5350(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,c,l,n,d,b,o,p,q,r,e,f,s,t int32
var u,v,w,x,y,g,h,z,A,B,C,D,E,F,G,H int32
_,_=x,A
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
c=k-16
m.G0=c
l= *_i32(a,uint32(l0)+28)
if l!=0{goto f
}
d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
o= *_i32(a,uint32(b)+60)
if o==0{goto g
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e)+56)
if f!=0{goto h
}
v=int32(*_u8(a,uint32(b)+16))
if v&16==0{g=e
goto c
}
i:w= *(*int32)(unsafe.Add(a,_consts[45]))
x=Fn11991(m,w,0,8725181,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=c+16
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
g:p= *_i32(a,uint32(d)+16)
q= *_i32(a,uint32(p)+4)
*_i32(a,uint32(c))=q+20
Fn13876(m,0,9022203,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
c:h= *_i32(a,uint32(g)+16)
if h==0{goto j
}
C=m.T0[h].(func(*base.Module,int32)int32)(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto k
}
G=Fn37990(m,b+32,9432357)
a=m.M
if G!=0{goto l
}
d: *_i32(a,uint32(l1)+8)=2
goto b
h:s=m.T0[f].(func(*base.Module,int32)int32)(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto i
}
u= *_i32(a,uint32(b))
g=u
goto c
j:z= *(*int32)(unsafe.Add(a,_consts[45]))
A=Fn11991(m,z,0,8563261,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
k:E=int32(*_u8(a,uint32(b)+16))
F=E|16
*_u8(a,uint32(b)+16)=uint8(F)
*_i32(a,uint32(l1)+8)=3
goto b
l:Fn5343(m,b,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
goto d
}
func Fn5361(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,T,U,g,V,W,s,b,X,Y,Z,aa,ab,ac,t,ad int32
var u,v,w,l,c,n,e,x,o,y,z,h,i,A,B,ae int32
var C,af,D,E,p,d,q,f,F,r,G,H,j,k,I,J int32
var ag,ah,K,ai,aj,ak,L,N,O,P,Q,al,R int32
S=m.G0
T=m.G4
if S-T<65536{goto f
}
U=m.G0
g=U-16
m.G0=g
V= *_i32(a,uint32(l0)+28)
if V!=0{goto g
}
s= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(s-8))
X= *_i32(a,uint32(b)+60)
if X==0{goto h
}
ab=Fn13254(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ab
t= *_i32(a,uint32(b)+88)
if t!=0{goto i
}
C=b+32
Fn11571(m,l1,C)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
D=9432357
E=int32(*_u8(a,uint32(C)))
if E==0{goto j
}
p=b+33
d=D
q=5
f=E
k:F=int32(*_u8(a,uint32(d)))
if f!=F{j=d
k=f
goto b
}
if F==0{j=d
k=f
goto b
}
if q==0{j=d
k=f
goto b
}
r=1
G=d+r
H=int32(*_u8(a,uint32(p)))
if H!=0{p=p+r
d=G
q=q-r
f=H
goto k
}
j=G
k=0
b:I=j
J=k
l:ag=int32(*_u8(a,uint32(I)))
if J-ag==0{goto c
}
m:ah= *_i32(a,uint32(b))
K= *_i32(a,uint32(ah)+36)
if K==0{goto c
}
ai= *_i32(a,uint32(b)+88)
m.T0[K].(func(*base.Module,int32,int32,int32))(m,b,ai,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c:ak= *_i32(a,uint32(l1))
L= *_i32(a,uint32(ak)+24)
if 2<L{goto d
}
N=1
O=3-L
if O<=N{goto n
}
P=O
o:Q=P
p:Fn11566(m,l1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
R=Q-1
if R!=0{Q=R
goto p
}
d:m.G0=g+16
return
f:base.Wasm_trap_unreachable()
for{}
g:Fn11501(m)
a=m.M
W=m.ExcPending
if W==0{goto d
}
a:return
h:Y= *_i32(a,uint32(s)+16)
Z= *_i32(a,uint32(Y)+4)
*_i32(a,uint32(g))=Z+20
Fn13876(m,0,9022203,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto d
i:Fn11571(m,l1,t+8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
u= *_i32(a,uint32(b)+88)
v=9432357
w=int32(*_u8(a,uint32(u+8)))
if w==0{goto q
}
l=u+9
c=v
n=5
e=w
r:x=int32(*_u8(a,uint32(c)))
if e!=x{h=c
i=e
goto e
}
if x==0{h=c
i=e
goto e
}
if n==0{h=c
i=e
goto e
}
o=1
y=c+o
z=int32(*_u8(a,uint32(l)))
if z!=0{l=l+o
c=y
n=n-o
e=z
goto r
}
h=y
i=0
e:A=h
B=i
s:ae=int32(*_u8(a,uint32(A)))
if B-ae!=0{goto m
}
goto c
q:A=v
B=0
goto s
j:I=D
J=0
goto l
n:P=N
goto o
}
func Fn5381(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var q,B,b,C,D,E,F,G,r,H,I,J,K,L,N,d int32
var h,f,O,i,j,e,s,k,t,u,v,l,P,w,x,y int32
var Q,c,R,S,T,U,V,n int32
var W,z,o,A,p,g,X int64
_,_,_=K,R,T
q=0
B=m.G0
b=B-48
m.G0=b
C=Fn5383(m,l0,l1,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{n=q
goto d
}
E= *_i32(a,uint32(l0)+32)
if E!=2{goto f
}
r=0
Fn5384(m,l0,b+24,r,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn5384(m,l0,b+8,1,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u8(a,uint32(b)+32))
switch J-4{case 0:goto g
default:case 2:goto h
}
Fn13646(m,b+24)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h:d= *_i32(a,uint32(b)+24)
h=int32(*_i8(a,uint32(d)+20))
if 57<h{goto c
}
f= *_i32(a,uint32(d)+16)
if h<=47{goto i
}
j:i=d+20
j=b+40
e=0
s=int32(*_u8(a,uint32(i)))
k=base.B2i32(s==45)
t=i+k
z=int64(*_i8(a,uint32(t)))
if base.B2i32(1<uint32(f))&base.B2i32(z==48)!=0{c=e
goto b
}
if 19<f-k{c=e
goto b
}
o=z-48
*_i64(a,uint32(j))=o
if s==45{goto k
}
u=1
l:if f!=u{goto m
}
g=o
n:Q=int32(*_u8(a,uint32(i)))
if Q==45{goto o
}
if g<0{c=e
goto b
}
p:c=1
b:if c==0{goto c
}
X= *_i64(a,uint32(b)+40)
R=Fn13303(m,l3,X,b+8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e:Fn13803(m,b+24)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
n=1
d:m.G0=b+48
return n
a:return 0
f:F= *_i32(a,uint32(l0)+64)
Fn5342(m,F,l0,9431854,9450080)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=q
goto d
g:W= *_i64(a,uint32(b)+24)
K=Fn13303(m,l3,W,b+8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto e
c:T=Fn13286(m,l3,d,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto e
i:if h!=45{goto c
}
O=int32(*_u8(a,uint32(d)+21))
if uint32((O-58)&255)<246{goto c
}
goto j
k:u=2
goto l
m:v=k^ -1+f
A=o
l=t+1
q:P=int32(*_u8(a,uint32(l)))
w=P-48
if 9<uint32(w&255){c=e
goto b
}
p=A*10+base.I64_extend_i32_u(w)&255
*_i64(a,uint32(j))=p
x=1
y=v-x
if y!=0{v=y
A=p
l=l+x
goto q
}
g=p
goto n
o:if g-1<0{c=e
goto b
}
*_i64(a,uint32(j))=0-g
goto p
}
func Fn5500(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var d,j,b,e,k,l,n,o,p,q,r,s,f,t,u,v int32
var w,x,c int32
var g,h,i int64
d=0
j=m.G0
b=j-32
m.G0=b
e= *_i32(a,uint32(l0)+4)
g=l1-1
if 19<uint64(g){goto d
}
switch base.I32_wrap_i64(g)-1{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:c=d
goto a
case 18:goto e
default:}
r=Fn5355(m,b+31,l2)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r==0{c=d
goto a
}
*_i64(a,uint32(e)+56)=0
f=1
t=int32(*_u8(a,uint32(b)+31))
u=t^f
*_u8(a,uint32(e)+48)=uint8(u)
c=f
a:m.G0=b+32
return c
c:c=1
goto a
d:h=l1-1000
if 2<uint64(h){c=d
goto a
}
switch base.I32_wrap_i64(h)-1{case 0:c=d
goto a
case 1:goto f
default:}
k=Fn5355(m,b+31,l2)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k==0{c=d
goto a
}
n=int32(*_u8(a,uint32(b)+31))
*_u8(a,uint32(e)+33)=uint8(n)
goto c
f:o=Fn5354(m,b+16,l2)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{c=d
goto a
}
i= *_i64(a,uint32(b)+16)
if 2147483648<=uint64(i){goto g
}
*_i64(a,uint32(e)+56)=i
goto c
b:return 0
g: *_i32(a,uint32(b))=2147483647
Fn13880(m,9102075,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=d
goto a
e:v=Fn5355(m,b+31,l2)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{c=d
goto a
}
x=int32(*_u8(a,uint32(b)+31))
*_u8(a,uint32(e)+32)=uint8(x)
goto c
}
func Fn5926(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,g,r,h,s,c,t,i,u,v,j,k,l,n,w int32
var x,o,d,e,y int32
var p,z,f int64
q=m.G0
b=q-32
m.G0=b
g=1
r= *_i32(a,uint32(l0)+28)
if r!=g{goto d
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==4{goto e
}
i=1
u=Fn11526(m,c,b+24,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto f
}
j=i
k=c
l=9
g:n=0
Fn11503(m,l,j,n,n,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+32
return
c:if 2147483648<=uint64(f){goto h
}
o=0
d=m.Gophper.Process_id(m,int32(3),base.I32_wrap_i64(f),o)
a=m.M
if o<=d{goto i
}
*(*int32)(unsafe.Add(a,_consts[41]))=0-d
e= -1
j:if e<0{goto k
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(e)
goto b
f:z= *_i64(a,uint32(b)+24)
f=z
goto c
d:h=1
Fn11502(m,h,h)
a=m.M
s=m.ExcPending
if s==0{j=0
k=0
l=g
goto g
}
a:return
e:p= *_i64(a,uint32(c))
*_i64(a,uint32(b)+24)=p
f=p
goto c
h: *_i64(a,uint32(b)+8)=2147483647
*_i32(a,uint32(b))=0
Fn11511(m,1,9012386,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
i:e=d
goto j
k: *_i32(a,uint32(l1)+8)=2
y= *(*int32)(unsafe.Add(a,_consts[41]))
*(*int32)(unsafe.Add(a,_consts[46]))=y
goto b
}
func Fn5977(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,bl,ac,bm,bn,ad,bo,ae,bp,af,ag,h,bq,ah,z,d int32
var br,A,bs,ai,bt,aj,i,B,ak,C,D,al,am,an,ao,E int32
var ap,aq,ar,bu,F,as,j,at,bv,bw,au,bx,av,by,aw,ax int32
var k,bz,ay,G,e,bA,H,bB,az,aA,bC,aB,l,I,aC,J int32
var K,aD,aE,aF,aG,L,aH,aI,aJ,bD,N,aK,n,aL,bE,bF int32
var aM,bG,aN,bH,aO,aP,o,bI,aQ,O,f,bJ,P,bK,aR,aS int32
var bL,aT,p,Q,aU,R,S,aV,aW,aX,aY,T,aZ,a0,a1,bM int32
var U,a2,q,a3,bN,bO,a4,bP,a5,bQ,a6,a7,r,bR,a8,V int32
var g,bS,W,bT,a9,ba,bU,bb,s,X,bc,Y,Z,bd,be,bf int32
var bg,aa,bh,bi,bj,bV,ab,bk,t,u,b int32
var v,bW,bX,w,bY,bZ,x,b0,b1,y,b2,b3,b4,b5,b6,b7 int64
c=0
bl= *_i32(a,uint32(l1)+24)
if bl!=4{b=c
goto a
}
v=0
ac=0
bm=int32(*_u8(a,uint32(l1)+8))
if bm&4!=0{goto s
}
ae= *_i32(a,uint32(l1)+16)
bp= *_i32(a,uint32(l1)+12)
af= *_i32(a,uint32(ae+(bp|base.I32_wrap_i64(v))<<2))
if af== -1{z=ac
goto b
}
ag=af
t:h=ag+ae
bX= *_i64(a,uint32(h)+16)
if bX!=v{goto j
}
bq= *_i32(a,uint32(h)+24)
if bq!=0{goto j
}
d=h
k:if d==0{b=c
goto a
}
br=int32(*_u8(a,uint32(d)+8))
if br!=6{b=c
goto a
}
A= *_i32(a,uint32(d))
bs= *_i32(a,uint32(A)+16)
if bs!=16{b=c
goto a
}
ai=1
bt= *_i32(a,uint32(A)+16)
aj=int32(uint32(bt)>>(uint(ai)%32))
if aj==0{j=ai
goto c
}
i=A+21
B=l0
ak=aj
u:C=0
D=int32(*_u8(a,uint32(i-1)))
al=D&223
am=al-65^(al-71)
an=31
if int32(uint32(am)>>(uint(an)%32))|(D^48-10)>>(uint(an)%32)==C{j=C
goto c
}
ao=int32(*_u8(a,uint32(i)))
E=ao&223
ap=E-65^(E-71)
aq=31
if int32(uint32(ap)>>(uint(aq)%32))|(ao^48-10)>>(uint(aq)%32)==0{j=C
goto c
}
ar=31
bu=E+ap>>(uint(ar)%32)&217-16|(am>>(uint(ar)%32)&9+D)<<4
*_u8(a,uint32(B))=uint8(bu)
F=1
as=ak-F
if as!=0{i=i+2
B=B+F
ak=as
goto u
}
j=F
c:if j==0{b=c
goto a
}
w=1
at=0
bv=int32(*_u8(a,uint32(l1)+8))
if bv&4!=0{goto v
}
av= *_i32(a,uint32(l1)+16)
by= *_i32(a,uint32(l1)+12)
aw= *_i32(a,uint32(av+(by|base.I32_wrap_i64(w))<<2))
if aw== -1{G=at
goto d
}
ax=aw
w:k=ax+av
bZ= *_i64(a,uint32(k)+16)
if bZ!=w{goto l
}
bz= *_i32(a,uint32(k)+24)
if bz!=0{goto l
}
e=k
m:if e==0{b=c
goto a
}
bA=int32(*_u8(a,uint32(e)+8))
if bA!=6{b=c
goto a
}
H= *_i32(a,uint32(e))
bB= *_i32(a,uint32(H)+16)
if bB!=16{b=c
goto a
}
az=l0+8
aA=1
bC= *_i32(a,uint32(H)+16)
aB=int32(uint32(bC)>>(uint(aA)%32))
if aB==0{n=aA
goto e
}
l=H+21
I=az
aC=aB
x:J=0
K=int32(*_u8(a,uint32(l-1)))
aD=K&223
aE=aD-65^(aD-71)
aF=31
if int32(uint32(aE)>>(uint(aF)%32))|(K^48-10)>>(uint(aF)%32)==J{n=J
goto e
}
aG=int32(*_u8(a,uint32(l)))
L=aG&223
aH=L-65^(L-71)
aI=31
if int32(uint32(aH)>>(uint(aI)%32))|(aG^48-10)>>(uint(aI)%32)==0{n=J
goto e
}
aJ=31
bD=L+aH>>(uint(aJ)%32)&217-16|(aE>>(uint(aJ)%32)&9+K)<<4
*_u8(a,uint32(I))=uint8(bD)
N=1
aK=aC-N
if aK!=0{l=l+2
I=I+N
aC=aK
goto x
}
n=N
e:if n==0{b=c
goto a
}
x=2
aL=0
bE=int32(*_u8(a,uint32(l1)+8))
if bE&4!=0{goto y
}
aN= *_i32(a,uint32(l1)+16)
bH= *_i32(a,uint32(l1)+12)
aO= *_i32(a,uint32(aN+(bH|base.I32_wrap_i64(x))<<2))
if aO== -1{O=aL
goto f
}
aP=aO
z:o=aP+aN
b1= *_i64(a,uint32(o)+16)
if b1!=x{goto n
}
bI= *_i32(a,uint32(o)+24)
if bI!=0{goto n
}
f=o
o:if f==0{b=c
goto a
}
bJ=int32(*_u8(a,uint32(f)+8))
if bJ!=6{b=c
goto a
}
P= *_i32(a,uint32(f))
bK= *_i32(a,uint32(P)+16)
if bK!=16{b=c
goto a
}
aR=l0+16
aS=1
bL= *_i32(a,uint32(P)+16)
aT=int32(uint32(bL)>>(uint(aS)%32))
if aT==0{q=aS
goto g
}
p=P+21
Q=aR
aU=aT
A:R=0
S=int32(*_u8(a,uint32(p-1)))
aV=S&223
aW=aV-65^(aV-71)
aX=31
if int32(uint32(aW)>>(uint(aX)%32))|(S^48-10)>>(uint(aX)%32)==R{q=R
goto g
}
aY=int32(*_u8(a,uint32(p)))
T=aY&223
aZ=T-65^(T-71)
a0=31
if int32(uint32(aZ)>>(uint(a0)%32))|(aY^48-10)>>(uint(a0)%32)==0{q=R
goto g
}
a1=31
bM=T+aZ>>(uint(a1)%32)&217-16|(aW>>(uint(a1)%32)&9+S)<<4
*_u8(a,uint32(Q))=uint8(bM)
U=1
a2=aU-U
if a2!=0{p=p+2
Q=Q+U
aU=a2
goto A
}
q=U
g:if q==0{b=c
goto a
}
y=3
a3=0
bN=int32(*_u8(a,uint32(l1)+8))
if bN&4!=0{goto B
}
a5= *_i32(a,uint32(l1)+16)
bQ= *_i32(a,uint32(l1)+12)
a6= *_i32(a,uint32(a5+(bQ|base.I32_wrap_i64(y))<<2))
if a6== -1{V=a3
goto h
}
a7=a6
C:r=a7+a5
b3= *_i64(a,uint32(r)+16)
if b3!=y{goto p
}
bR= *_i32(a,uint32(r)+24)
if bR!=0{goto p
}
g=r
q:if g==0{b=c
goto a
}
bS=int32(*_u8(a,uint32(g)+8))
if bS!=6{b=c
goto a
}
W= *_i32(a,uint32(g))
bT= *_i32(a,uint32(W)+16)
if bT!=16{b=c
goto a
}
a9=l0+24
ba=1
bU= *_i32(a,uint32(W)+16)
bb=int32(uint32(bU)>>(uint(ba)%32))
if bb==0{t=ba
goto i
}
s=W+21
X=a9
bc=bb
D:Y=0
Z=int32(*_u8(a,uint32(s-1)))
bd=Z&223
be=bd-65^(bd-71)
bf=31
if int32(uint32(be)>>(uint(bf)%32))|(Z^48-10)>>(uint(bf)%32)==Y{t=Y
goto i
}
bg=int32(*_u8(a,uint32(s)))
aa=bg&223
bh=aa-65^(aa-71)
bi=31
if int32(uint32(bh)>>(uint(bi)%32))|(bg^48-10)>>(uint(bi)%32)==0{t=Y
goto i
}
bj=31
bV=aa+bh>>(uint(bj)%32)&217-16|(be>>(uint(bj)%32)&9+Z)<<4
*_u8(a,uint32(X))=uint8(bV)
ab=1
bk=bc-ab
if bk!=0{s=s+2
X=X+ab
bc=bk
goto D
}
t=ab
i:if t==0{b=c
goto a
}
u=1
b4= *_i64(a,uint32(l0))
if b4!=0{b=u
goto a
}
b5= *_i64(a,uint32(az))
if b5!=0{b=u
goto a
}
b6= *_i64(a,uint32(aR))
if b6!=0{b=u
goto a
}
b7= *_i64(a,uint32(a9))
if b7!=0{b=u
goto a
}
b=0
a:return b
b:d=z
goto k
s:bW=int64(*_u32(a,uint32(l1)+20))
if uint64(v)<uint64(bW){goto E
}
F:d=0
goto k
E:bn= *_i32(a,uint32(l1)+16)
ad=bn+base.I32_wrap_i64(v)<<4
bo=int32(*_u8(a,uint32(ad)+8))
if bo!=0{z=ad
goto b
}
goto F
G:z=ac
goto b
j:ah= *_i32(a,uint32(h)+12)
if ah!= -1{ag=ah
goto t
}
goto G
d:e=G
goto m
v:bY=int64(*_u32(a,uint32(l1)+20))
if uint64(w)<uint64(bY){goto H
}
I:e=0
goto m
H:bw= *_i32(a,uint32(l1)+16)
au=bw+base.I32_wrap_i64(w)<<4
bx=int32(*_u8(a,uint32(au)+8))
if bx!=0{G=au
goto d
}
goto I
J:G=at
goto d
l:ay= *_i32(a,uint32(k)+12)
if ay!= -1{ax=ay
goto w
}
goto J
f:f=O
goto o
y:b0=int64(*_u32(a,uint32(l1)+20))
if uint64(x)<uint64(b0){goto K
}
L:f=0
goto o
K:bF= *_i32(a,uint32(l1)+16)
aM=bF+base.I32_wrap_i64(x)<<4
bG=int32(*_u8(a,uint32(aM)+8))
if bG!=0{O=aM
goto f
}
goto L
M:O=aL
goto f
n:aQ= *_i32(a,uint32(o)+12)
if aQ!= -1{aP=aQ
goto z
}
goto M
h:g=V
goto q
B:b2=int64(*_u32(a,uint32(l1)+20))
if uint64(y)<uint64(b2){goto N
}
O:g=0
goto q
N:bO= *_i32(a,uint32(l1)+16)
a4=bO+base.I32_wrap_i64(y)<<4
bP=int32(*_u8(a,uint32(a4)+8))
if bP!=0{V=a4
goto h
}
goto O
r:V=a3
goto h
p:a8= *_i32(a,uint32(r)+12)
if a8!= -1{a7=a8
goto C
}
goto r
goto r
}
func Fn6017(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,h,s,i,j,k,t,u,c,v,l,w,x,d int32
var e,f,g,y,z,A,B,C,n,D,E,F int32
var o,G,p,H,I int64
_=E
q=m.G0
b=q-32
m.G0=b
r= *_i32(a,uint32(l0)+28)
if r!=2{goto e
}
j=l0+48
k=9
t=int32(*_u8(a,uint32(l0)+56))
if t!=7{goto f
}
u= *_i32(a,uint32(l0)+16)
c=l0- -64
v=int32(*_u8(a,uint32(l0)+72))
if v==4{goto g
}
l=2
w=Fn11526(m,c,b+8,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto h
}
d=l
e=c
f=k
g=0
c:Fn11503(m,f,d,0,g,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+32
return
d:H= *_i64(a,uint32(u-16))
*_i64(a,uint32(b))=H
z=Fn8661(m,b,j,p,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto b
}
B=int32(*_u8(a,uint32(l1)+8))
if B==7{goto b
}
C= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=C
I= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+16)=I
n=Fn13254(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=n
E=Fn13301(m,n,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
h:G= *_i64(a,uint32(b)+8)
p=G
goto d
e:h=2
Fn11502(m,h,h)
a=m.M
s=m.ExcPending
if s==0{i=0
d=i
e=0
f=1
g=i
goto c
}
a:return
f:d=1
e=j
f=k
g=6
goto c
g:o= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=o
p=o
goto d
}
func Fn6413(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var F,b,G,t,H,I,c,u,l,v,n,d,e,o,J,K int32
var w,x,y,h,i,L,N,O,z,p,A,q,f,g,r,P int32
var Q,B,C,D,j,k,R,S,T,E,U,V,W,X,Y,Z int32
var aa,ab,s int32
F=m.G0
b=F-80
m.G0=b
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+52))=b+60
*_i32(a,uint32(b+48))=b+56
*_i32(a,uint32(b)+44)=b- -64
*_i32(a,uint32(b)+40)=b+72
*_i32(a,uint32(b)+36)=b+68
*_i32(a,uint32(b)+32)=b+76
t= -1
H=Fn11538(m,G,8391169,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{s=t
goto d
}
c= *_i32(a,uint32(b)+72)
u=8658693
l=0
v=int32(*_u8(a,uint32(c)))
if v==l{h=u
i=l
goto b
}
n=c+1
d=u
e=v
i:o=int32(*_u8(a,uint32(d)))
if o==0{goto j
}
if e==o{goto e
}
J=Fn37838(m,e)
a=m.M
K=Fn37838(m,o)
a=m.M
if J==K{goto e
}
h=d
i=e
b:L=Fn37838(m,i)
a=m.M
N=int32(*_u8(a,uint32(h)))
O=Fn37838(m,N)
a=m.M
if L-O==0{goto f
}
z=8913056
p=0
A=int32(*_u8(a,uint32(c)))
if A==p{j=z
k=p
goto c
}
q=c+1
f=z
g=A
k:r=int32(*_u8(a,uint32(f)))
if r==0{goto l
}
if g==r{goto g
}
P=Fn37838(m,g)
a=m.M
Q=Fn37838(m,r)
a=m.M
if P==Q{goto g
}
j=f
k=g
c:R=Fn37838(m,k)
a=m.M
S=int32(*_u8(a,uint32(j)))
T=Fn37838(m,S)
a=m.M
if R-T==0{goto f
}
E=0
Fn10898(m,E,2,9576568,E)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
s=t
d:m.G0=b+80
return s
a:return 0
f:V= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b+16))=V
W= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b+20))=W
X= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b))=X
Y= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+4)=Y
*_i32(a,uint32(b)+8)=c
Z= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+12)=Z
aa=Fn6514(m,l1,l4,l2,9185132,8437201,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l3))=aa
s=0
goto d
m:h=x
i=l
goto b
j:h=d
i=e
goto b
e:w=1
x=d+w
y=int32(*_u8(a,uint32(n)))
if y!=0{n=n+w
d=x
e=y
goto i
}
goto m
h:j=C
k=p
goto c
l:j=f
k=g
goto c
g:B=1
C=f+B
D=int32(*_u8(a,uint32(q)))
if D!=0{q=q+B
f=C
g=D
goto k
}
goto h
goto h
}
func Fn6423(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,t,b,k,c,u,d,v,w,l,n,x,o,y,f,g int32
var h,i,z,A,B,p,j,q,C,r,D,E,s int32
e=0
t=m.G0
b=t-16
m.G0=b
*_i32(a,uint32(b)+8)=e
*_i64(a,uint32(b))=0
k=1
c= *_i32(a,uint32(l0)+28)
if uint32(c)<=uint32(k){goto e
}
d=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==6{goto f
}
l=1
n=Fn11520(m,d,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if n!=0{o=n
goto b
}
f=9
g=l
h=d
i=4
c:Fn11503(m,f,g,0,i,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
s= -1
g:m.G0=b+16
return s
h:Fn6483(m,b,c,9263301,4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn6526(m,b,o,l1,l4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
p=c-1
if 0<p{goto i
}
d:D= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=D
E= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=E
s=0
goto g
e:Fn11502(m,2,-1)
a=m.M
u=m.ExcPending
if u==0{f=k
g=e
h=e
i=0
goto c
}
a:return 0
b:y=int32(*_u8(a,uint32(l0)+27))
if y&8==0{goto h
}
f=10
g=c
h=d
i=0
goto c
f:w= *_i32(a,uint32(d))
o=w
goto b
i:j=l0- -64
q=p
j:Fn6523(m,b,j,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
r=q-1
if r!=0{j=j+16
q=r
goto j
}
goto d
goto d
}
func Fn6574(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var j,b,k,e,l,n,o,p,q,r,s,g,c,t,u,f int32
var v,w,x,y,z,d,A int32
var h,i int64
var B float64
j=m.G0
b=j-304
m.G0=b
if l2<0{goto c
}
k=int32(*_u8(a,uint32(l1)+8))
if k!=7{goto c
}
if l2!=0{goto g
}
h:d=0
b:m.G0=b+304
return d
c:Fn13872(m,1,8645767,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:h=l2
i:e= -1
l=Fn6494(m,l0,b+300,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<0{d=e
goto b
}
o= *_i32(a,uint32(b)+300)
switch o-36{case 0:goto j
default:d=e
goto b
case 7:goto k
}
l:goto h
a:return 0
d:i=h-1
if i!=0{h=i
goto i
}
goto l
j:g= *_i32(a,uint32(b)+8)
c=Fn6495(m,l0,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c==0{d=e
goto b
}
u=int32(*_i8(a,uint32(c)))
if 57<u{goto e
}
f=0
v=Fn13637(m,c,g,f,b+16,f,f,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=5{goto e
}
B= *_f64(a,uint32(b)+16)
Fn11569(m,l1,B)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f:Fn11415(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto d
k:p=Fn6487(m,l0,b+32,256,b+28)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p<0{d=e
goto b
}
r= *_i32(a,uint32(b)+28)
Fn11572(m,l1,b+32,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto d
e:Fn11572(m,l1,c,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto f
goto f
}
func Fn6614(m*base.Module,l0 int32){a:=m.M
var f,e,g,o,p,q,r,s,t,b,h,u,i,v,c,j int32
var w,k,x,d,l,y,n,z,A int32
_=p
if l0!=0{goto e
}
f:return
e:f= *_i32(a,uint32(l0)+8)
if f!=0{goto g
}
h:b= *_i32(a,uint32(l0)+16)
if b==0{goto b
}
h= *_i32(a,uint32(b)+4)
if h&64!=0{goto b
}
u= *_i32(a,uint32(b))
i=u-1
*_i32(a,uint32(b))=i
if i!=0{goto b
}
if h&128!=0{goto i
}
Fn11415(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:c= *_i32(a,uint32(l0)+24)
if c==0{goto c
}
j= *_i32(a,uint32(c)+4)
if j&64!=0{goto c
}
w= *_i32(a,uint32(c))
k=w-1
*_i32(a,uint32(c))=k
if k!=0{goto c
}
if j&128!=0{goto j
}
Fn11415(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c:d= *_i32(a,uint32(l0)+20)
if d==0{goto d
}
l= *_i32(a,uint32(d)+4)
if l&64!=0{goto d
}
y= *_i32(a,uint32(d))
n=y-1
*_i32(a,uint32(d))=n
if n!=0{goto d
}
if l&128!=0{goto k
}
Fn11415(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d:Fn11415(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto f
g:e=f
l:g= *_i32(a,uint32(e)+8)
o= *_i32(a,uint32(e))
p=Fn6490(m,o,0,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(e))
Fn6596(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn11415(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if g!=0{e=g
goto l
}
goto h
a:return
i:Fn38023(m,b)
a=m.M
goto b
j:Fn38023(m,c)
a=m.M
goto c
k:Fn38023(m,d)
a=m.M
goto d
}
func Fn7101(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,j,k,l,c,g,n,o,p,q,r,s,d,h,e,t int32
var f,u,v int32
var i int64
_,_,_=k,o,r
b= *_i32(a,uint32(l0)+4)
if b&4194304!=0{goto f
}
c=b&262141
g=b&262143
if b&25165824!=0{goto g
}
if c==12{goto a
}
if g==1022{goto a
}
if uint32(base.I32_popcnt(c))<2{goto a
}
c:n= *(*int32)(unsafe.Add(a,_consts[47]))
o=Fn11547(m,l1,n)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
d=0
d:h= *_i32(a,uint32(l1))
e=Fn11435(m)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
i= *_i64(a,uint32(l0))
*_i64(a,uint32(e))=i
*_u8(a,uint32(e)+8)=uint8(d)
*_i32(a,uint32(h-16))=e
*_i32(a,uint32(h-8))=5
if b&16777216==0{goto e
}
f=base.I32_wrap_i64(i)
u=int32(*_u8(a,uint32(f)+4))
if u&64!=0{goto e
}
v= *_i32(a,uint32(f))
*_i32(a,uint32(f))=v+1
e:return
a:q= *(*int32)(unsafe.Add(a,_consts[48]))
r=Fn11547(m,l1,q)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
d=l2&base.B2i32(g!=1022)&base.B2i32(b&25427967!=2)
goto d
f:if b&524288==0{goto c
}
j= *(*int32)(unsafe.Add(a,_consts[49]))
k=Fn11547(m,l1,j)
a=m.M
l=m.ExcPending
if l==0{d=0
goto d
}
b:return
g:if b&2097152!=0{goto a
}
if c!=0{goto c
}
goto a
goto a
}
func Fn7321(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,q,c,e,f,r,d,s,g,t,u,h,i,j,k int32
var v,w,l,x,n,y,z,A,o,B,C,D int32
var E int64
p=m.G0
b=p-16
m.G0=b
q= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(q-32))
*_i64(a,uint32(b)+8)=1
e= *_i32(a,uint32(l0)+28)
if 2<=uint32(e){goto e
}
if e==0{goto b
}
d=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==4{goto f
}
g=1
t=Fn11526(m,d,b+8,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto b
}
h=9
i=d
j=g
g:k=0
Fn11503(m,h,j,k,k,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:m.G0=b+16
return
b:if c==0{goto d
}
w= *_i32(a,uint32(c)+72)
switch w{case 0,3:goto d
default:}
n= *_i32(a,uint32(c)+192)
y= *_i32(a,uint32(n)+32)
*_i32(a,uint32(n)+32)=0
z= *(*int32)(unsafe.Add(a,_consts[50]))
if c!=z{goto h
}
i:o=0
B= *_i32(a,uint32(b)+8)
Fn11786(m,l1,o,B,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[51]))=l0
D= *_i32(a,uint32(c)+192)
*_i32(a,uint32(D)+32)=y
goto c
e:f=1
Fn11502(m,0,f)
a=m.M
r=m.ExcPending
if r==0{h=f
i=0
j=0
goto g
}
a:return
f:E= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=E
goto b
d:l=0
Fn13876(m,l,9039604,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
h:A= *_i32(a,uint32(c)+188)
*(*int32)(unsafe.Add(a,_consts[51]))=A
goto i
}
func Fn7411(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,e,c,r,f,s,t,u,v,w,g,d,x,h,y,z int32
var A,i,B,j,k,l,n,C,o,D,E,p,b int32
q=m.G0
e=16
c=q-e
m.G0=c
if l5!=e{goto d
}
r=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if r&1==0{goto d
}
f=0
Fn13876(m,f,8767830,f)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
b= -1
a:m.G0=c+16
return b
d:t= *(*int32)(unsafe.Add(a,_consts[52]))
if t==2{goto g
}
if l5==8{goto e
}
v=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if v&1==0{goto e
}
Fn7365(m,8485191)
a=m.M
w=m.ExcPending
if w==0{b= -1
goto a
}
b:return 0
g:Fn7367(m,2,8875545)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b= -1
goto a
e:g= *_i32(a,uint32(l1)+16)
if g==0{goto c
}
d=l1+20
x=Fn37997(m,d)
a=m.M
if x!=g{goto c
}
h=0
y=Fn13703(m,l1,h,h)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y!=0{goto c
}
A=Fn37992(m,d,9718172)
a=m.M
i=A+d
B=int32(*_u8(a,uint32(i)))
if B!=0{goto h
}
j=0
i:if j==0{goto j
}
c:k= -1
l=1
n=l5-l
if uint32(n)<=15{goto k
}
o=l
l:if l5==8{b=k
goto a
}
*_i32(a,uint32(c))=l1
Fn10898(m,0,o,9597016,c)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
b=k
goto a
j:if l1==0{goto f
}
E= *_i32(a,uint32(l1)+16)
if E!=0{goto f
}
p= -1
m:b=p
goto a
h:j=i
goto i
k:C=int32(*_u8(a,uint32(n)+uint32(_consts[53])))
o=C
goto l
f: *_i32(a,uint32(l2+l3))=l1
p=0
goto m
}
func Fn7416(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var z,n,e,A,o,B,C,D,E,F,p,h,i,j,q,k int32
var c,d,l,G,H,r,s,t,f,g,I,J,K,u,v,L int32
var w,x,N,y,b int32
z=m.G0
n=16
e=z-n
m.G0=e
if l5!=n{goto d
}
A=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if A&1==0{goto d
}
o=0
Fn13876(m,o,8767830,o)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b= -1
a:m.G0=e+16
return b
d:C= *(*int32)(unsafe.Add(a,_consts[52]))
if C==2{goto h
}
if l5==8{goto e
}
E=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if E&1==0{goto e
}
Fn7365(m,8485191)
a=m.M
F=m.ExcPending
if F==0{b= -1
goto a
}
b:return 0
h:Fn7367(m,2,8875545)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
b= -1
goto a
e:p= *(*int32)(unsafe.Add(a,_consts[55]))
if p!=0{goto i
}
j:L=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if L!=1{y=0
goto f
}
w= -1
if l5==8{b=w
goto a
}
*_i32(a,uint32(e))=l1
if l5==16{goto k
}
x=1
l:Fn10898(m,0,x,9004075,e)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
b=w
goto a
f: *(*int32)(unsafe.Add(a,_consts[57]))=y
b=0
goto a
i:h=27822576
i=p
m:j=0
q=int32(*_u8(a,uint32(l1+20)))
if q==j{f=i
g=j
goto c
}
k=l1+21
c=i
d=q
n:l=int32(*_u8(a,uint32(c)))
if l==0{goto o
}
if d==l{goto g
}
G=Fn37838(m,d)
a=m.M
H=Fn37838(m,l)
a=m.M
if G==H{goto g
}
f=c
g=d
c:I=Fn37838(m,g)
a=m.M
J=int32(*_u8(a,uint32(f)))
K=Fn37838(m,J)
a=m.M
if I-K==0{goto p
}
u=h+12
v= *_i32(a,uint32(u))
if v!=0{h=u
i=v
goto m
}
goto j
q:f=s
g=j
goto c
o:f=c
g=d
goto c
g:r=1
s=c+r
t=int32(*_u8(a,uint32(k)))
if t!=0{k=k+r
c=s
d=t
goto n
}
goto q
p:y=h
goto f
k:x=2
goto l
}
func Fn7598(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,c,b,w,d,j,e,x,f,y,z,k,A,l,n,o int32
var B,C,p,g,q,h,D,i,E,F,r,G,s,t,u,H int32
_,_=y,E
v=m.G0
c=v-16
m.G0=c
if l2!=0{goto b
}
c:g= *_i32(a,uint32(l0))
if g!=0{goto d
}
i=l2
e:E=Fn13743(m,l0,i,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
r= *_i32(a,uint32(l0))
G= *_i32(a,uint32(r)+16)
s=r
t=i
u=G
f:if l2!=0{goto g
}
h:H= *_i32(a,uint32(l0))
*_i32(a,uint32(H)+16)=t
i:m.G0=c+16
return
b:b=0
j:w=int32(*_u8(a,uint32(l1+b)))
switch w-10{case 0,3:goto k
default:}
p=b+1
if l2!=p{b=p
goto j
}
goto c
k:d= *_i32(a,uint32(l0))
if d!=0{goto l
}
f=b
m:y=Fn13743(m,l0,f,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k= *_i32(a,uint32(l0))
A= *_i32(a,uint32(k)+16)
l=f
n=k
o=A
n:if b!=0{goto o
}
p:B= *_i32(a,uint32(l0))
*_i32(a,uint32(B)+16)=l
*_i32(a,uint32(c))=l3
Fn10898(m,0,2,9040795,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto i
l:j= *_i32(a,uint32(d)+16)
e=j+b
x= *_i32(a,uint32(l0)+4)
if uint32(e)<uint32(x){l=e
n=d
o=j
goto n
}
f=e
goto m
a:return
o:base.MemoryCopy(m,n+o+20,l1,b)
goto p
d:q= *_i32(a,uint32(g)+16)
h=q+l2
D= *_i32(a,uint32(l0)+4)
if uint32(h)<uint32(D){s=g
t=h
u=q
goto f
}
i=h
goto e
g:base.MemoryCopy(m,s+u+20,l1,l2)
goto h
}
func Fn7707(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,c,s,t,h,i,u,v,e,w,x,j int32
var k,l,y,z,d,f,g,A,n,B int32
o=m.G0
b=o-16
m.G0=b
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
q=Fn11538(m,p,9198473,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q== -1{goto a
}
c= *_i32(a,uint32(b)+8)
s= *_i32(a,uint32(c)+16)
if s==0{goto c
}
h= *_i32(a,uint32(l0)+16)
i=h+32
u=int32(*_u8(a,uint32(h)+40))
if u==10{goto d
}
e=i
e: *_i32(a,uint32(e))=c
w=int32(*_u8(a,uint32(c)+4))
if w&64!=0{goto f
}
x= *_i32(a,uint32(c))
*_i32(a,uint32(c))=x+1
j=262
g: *_i32(a,uint32(e)+8)=j
k= *_i32(a,uint32(l0)+16)
l=k+48
y=int32(*_u8(a,uint32(k)+56))
if y==10{goto h
}
d=l
i:f= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(f))
A= *_i32(a,uint32(f)+4)
n= *_i32(a,uint32(f)+8)
*_i32(a,uint32(d)+8)=n
*_i32(a,uint32(d)+4)=A
*_i32(a,uint32(d))=g
if n&65280==0{goto a
}
B= *_i32(a,uint32(g))
*_i32(a,uint32(g))=B+1
a:m.G0=b+16
return
b:return
c:Fn11516(m,2)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
d:v= *_i32(a,uint32(i))
e=v+8
goto e
f:j=6
goto g
h:z= *_i32(a,uint32(l))
d=z+8
goto i
}
func Fn7846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,o,b,p,e,c,q,g,r,h,d,i,s,t,u,v int32
var j,w,x,y,k,z,A,B,l,n int32
var C,D int64
_=u
f=0
o=m.G0
b=o-128
m.G0=b
*_i32(a,uint32(b)+108)=l2
p= *_i32(a,uint32(l4))
if p==f{goto b
}
n=f
c:m.G0=b+128
return n
b:e=0
base.MemoryFill(m,b,e,int32(104))
c=b+72
*_u8(a,uint32(c)+20)=uint8(e)
*_i32(a,uint32(c)+16)=e
*_i32(a,uint32(c)+12)=4
*_i32(a,uint32(c)+8)=e
*_i64(a,uint32(c))=0
Fn13516(m,c,b+108)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=0
Fn13253(m,b,8,g,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h= *_i32(a,uint32(l3))
if h!=0{goto d
}
e: *_i32(a,uint32(l5)+8)=1
m.T0[l1].(func(*base.Module,int32,int32,int32))(m,l0,l5,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+56)
if x!=0{goto f
}
g:Fn13518(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn13313(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=int32(*_u8(a,uint32(l5)+8))
if B!=0{goto h
}
l=0
i:n=l
goto c
a:return 0
d:d=l3+12
i=h
j:s= *_i32(a,uint32(d-8))
t= *_i32(a,uint32(d-4))
*_i32(a,uint32(b)+120)=13
*_i32(a,uint32(b)+112)=t
u=Fn13293(m,b,i,s-1,b+112)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j= *_i32(a,uint32(d))
if j!=0{d=d+12
i=j
goto j
}
goto e
f:Fn13803(m,l5)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l5)+8)=0
k=b+56
C= *_i64(a,uint32(k)+8)
*_i64(a,uint32(l4)+8)=C
D= *_i64(a,uint32(k))
*_i64(a,uint32(l4))=D
goto g
h:l=l5
goto i
}
func Fn7857(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,c,n,o,f,p,b,d,e,q,r,s,g,t,u,v int32
var h,i,w,j,x,y,k,z int32
l=m.G0
c=l-32
m.G0=c
n=int32(*_u8(a,uint32(l0)+8))
if n==6{goto d
}
f=Fn13655(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
b=f
d=f
e:e= *_i32(a,uint32(d)+16)
if e==0{goto f
}
if 108<=uint32(e){goto g
}
i=l1+2
if e!=0{goto h
}
i:w= *_i32(a,uint32(d)+16)
j=0
*_u8(a,uint32(i+w))=uint8(j)
if b==j{goto a
}
x=int32(*_u8(a,uint32(b)+4))
if x&64!=0{goto a
}
y= *_i32(a,uint32(b))
k=y-1
*_i32(a,uint32(b))=k
if k!=0{goto a
}
c:Fn11415(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
a:m.G0=c+32
return
d:o= *_i32(a,uint32(l0))
b=0
d=o
goto e
b:return
f: *_i32(a,uint32(c))=8395173
Fn7818(m,l2,8635152,c)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if b==0{goto a
}
r=int32(*_u8(a,uint32(b)+4))
if r&64!=0{goto a
}
s= *_i32(a,uint32(b))
g=s-1
*_i32(a,uint32(b))=g
if g==0{goto c
}
goto a
g: *_i32(a,uint32(c)+16)=107
Fn7818(m,l2,8996531,c+16)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if b==0{goto a
}
u=int32(*_u8(a,uint32(b)+4))
if u&64!=0{goto a
}
v= *_i32(a,uint32(b))
h=v-1
*_i32(a,uint32(b))=h
if h==0{goto c
}
goto a
h:base.MemoryCopy(m,i,d+20,e)
goto i
}
func Fn8478(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,c,j,k,e,l,n,o,t,d,b,u,f,p,v,w int32
var x,y,z,A,q,B,C,D,E,F,g,h,i,G,r int32
s=m.G0
c=s-16
m.G0=c
j= *_i32(a,uint32(l1)+20)
if j!=0{goto c
}
d: *_i64(a,uint32(l0)+56)=0
r=0
e:m.G0=c+16
return r
c:k= *_i32(a,uint32(l1)+16)
e=k
l=j
n=k
o=0
f:t=int32(*_u8(a,uint32(e)+8))
if t!=0{goto g
}
g=l
h=n
h:i=o+1
G= *_i32(a,uint32(l1)+8)
if uint32(i)<uint32(g){e=h+i*(32-G<<2&16)
l=g
n=h
o=i
goto f
}
goto d
g:d= *_i32(a,uint32(e))
b= *_i32(a,uint32(d))
u= *_i32(a,uint32(b))
*_i32(a,uint32(b))=u+1
f= *_i32(a,uint32(d)+8)
p= *_i32(a,uint32(d)+16)
*_i32(a,uint32(c)+8)=p
v= *_i32(a,uint32(d)+12)
*_i32(a,uint32(c)+4)=v
*_i32(a,uint32(c))=f
if p&65280!=0{goto i
}
j:x=Fn8469(m,l0,b,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn13803(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b))
q=A-1
*_i32(a,uint32(b))=q
if q==0{goto k
}
C= *_i32(a,uint32(b)+4)
if C&-1008!=0{goto b
}
Fn13207(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:if x==0{r= -1
goto e
}
E= *_i32(a,uint32(l1)+16)
F= *_i32(a,uint32(l1)+20)
g=F
h=E
goto h
i:w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
goto j
a:return 0
k:Fn13596(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn8510(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,n,h,o,p,b,i,q,c,r,j,s,t,u,d,v int32
var e,w,x,y,z,f,A,B,k,l,C,D,E int32
var F int64
g=28090392
n= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[59]))=n
h= *_i32(a,uint32(l0-68))
if h!=0{goto c
}
d:l= *(*int32)(unsafe.Add(a,_consts[58]))
*_i32(a,uint32(l1))=l
C= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(l2))=(C-l)>>4
D=Fn13540(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return D
c:o= *_i32(a,uint32(l0-80))
p= *_i32(a,uint32(l0-72))
b=p
i=h
e:q=int32(*_u8(a,uint32(b+8)))
if q==0{goto b
}
c= *_i32(a,uint32(b))
r= *_i32(a,uint32(c))
j= *(*int32)(unsafe.Add(a,_consts[59]))
s= *(*int32)(unsafe.Add(a,_consts[60]))
if j==s{goto f
}
d=j
g: *_i32(a,uint32(d)+8)=776
*_i32(a,uint32(d))=r
v= *(*int32)(unsafe.Add(a,_consts[59]))
e=v+16
*(*int32)(unsafe.Add(a,_consts[59]))=e
w=int32(*_u8(a,uint32(c)+17))
if w==0{goto b
}
x= *(*int32)(unsafe.Add(a,_consts[60]))
if x==e{goto h
}
f=e
i:F= *_i64(a,uint32(c)+8)
A= *_i32(a,uint32(c)+16)
*_i32(a,uint32(f)+8)=A
*_i64(a,uint32(f))=F
B= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=B+16
b:k=i-1
if k!=0{b=b+(32-o<<2&16)
i=k
goto e
}
goto d
f:Fn13218(m,g)
a=m.M
t=m.ExcPending
if t==0{u= *(*int32)(unsafe.Add(a,_consts[59]))
d=u
goto g
}
a:return 0
h:Fn13218(m,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[59]))
f=z
goto i
}
func Fn8607(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,r,s,k,f,t,d,g,u,v,l,e,w,x int32
var n,y,z,A,c,o,h,p,B,C,q,D int32
i=0
b= *_i32(a,uint32(l0)+28)
if b==i{goto c
}
s=int32(*_u8(a,uint32(l0)+27))
if s&8==0{goto d
}
k=10
e:f=0
Fn11503(m,k,b,f,f,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
d:d=l0+48
g=i
f:u=int32(*_u8(a,uint32(d+8)))
if u!=7{goto g
}
l=g+1
if b!=l{d=d+16
g=l
goto f
}
e= *_i32(a,uint32(l0+48))
w=int32(*_u8(a,uint32(l0)+57))
if w==0{goto b
}
x=int32(*_u8(a,uint32(e)+4))
if x&192!=0{goto b
}
n=1
y= *_i32(a,uint32(e))
if y==n{c=e
o=n
goto h
}
b:z=Fn13279(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=z
o=0
h: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=c
if b!=1{goto i
}
j:if o!=0{goto k
}
l:return
c:j=1
Fn11502(m,j,-1)
a=m.M
r=m.ExcPending
if r==0{k=j
goto e
}
a:return
g:Fn11508(m,g+1,6,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
i:h=l0- -64
p=b-1
m:B= *_i32(a,uint32(h))
Fn13324(m,c,B,1836,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
q=p-1
if q!=0{h=h+16
p=q
goto m
}
goto j
k:D= *_i32(a,uint32(c))
*_i32(a,uint32(c))=D+1
goto l
}
func Fn8608(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,r,s,k,f,t,d,g,u,v,l,e,w,x int32
var n,y,z,A,c,o,h,p,B,C,D,q,E int32
_=C
i=0
b= *_i32(a,uint32(l0)+28)
if b==i{goto c
}
s=int32(*_u8(a,uint32(l0)+27))
if s&8==0{goto d
}
k=10
e:f=0
Fn11503(m,k,b,f,f,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
d:d=l0+48
g=i
f:u=int32(*_u8(a,uint32(d+8)))
if u!=7{goto g
}
l=g+1
if b!=l{d=d+16
g=l
goto f
}
e= *_i32(a,uint32(l0+48))
w=int32(*_u8(a,uint32(l0)+57))
if w==0{goto b
}
x=int32(*_u8(a,uint32(e)+4))
if x&192!=0{goto b
}
n=1
y= *_i32(a,uint32(e))
if y==n{c=e
o=n
goto h
}
b:z=Fn13279(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=z
o=0
h: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=c
if b!=1{goto i
}
j:if o!=0{goto k
}
l:return
c:j=1
Fn11502(m,j,-1)
a=m.M
r=m.ExcPending
if r==0{k=j
goto e
}
a:return
g:Fn11508(m,g+1,6,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
i:h=l0- -64
p=b-1
m:B= *_i32(a,uint32(h))
C=Fn8604(m,c,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
q=p-1
if q!=0{h=h+16
p=q
goto m
}
goto j
k:E= *_i32(a,uint32(c))
*_i32(a,uint32(c))=E+1
goto l
}
func Fn8613(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,x,i,y,j,k,z,l,n,o,p,A,d,e,B,f int32
var C,q,b,r,D,s,t,u,v,E,g,w,F,c,G int32
var H int64
h=1
x= *_i32(a,uint32(l0)+28)
if x!=h{goto c
}
k=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==7{goto d
}
l=6
n=k
o=9
p=1
e:Fn11503(m,o,p,0,l,n)
a=m.M
A=m.ExcPending
if A!=0{goto f
}
return
d:d= *_i32(a,uint32(k))
e= *_i32(a,uint32(d)+20)
if e==0{goto a
}
B= *_i32(a,uint32(d)+8)
f=B<<2&16
C= *_i32(a,uint32(d)+16)
q=32
b=C+((q-f)*e+f)-q
r=e
g:D=int32(*_u8(a,uint32(b+8)))
if D==0{goto h
}
t= *_i32(a,uint32(b+8))
if t&65280==0{c=b
goto b
}
if t&255==10{goto i
}
g=b
j:w= *_i32(a,uint32(g))
F= *_i32(a,uint32(w))
*_i32(a,uint32(w))=F+1
c=g
b:H= *_i64(a,uint32(c))
G= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=G
*_i64(a,uint32(l1))=H
a:return
c:i=1
Fn11502(m,i,i)
a=m.M
y=m.ExcPending
if y==0{j=0
l=j
n=0
o=h
p=j
goto e
}
f:return
h:s=r-1
if s!=0{b=b+(f| -32)
r=s
goto g
}
goto a
i:u= *_i32(a,uint32(b))
v=u+8
E=int32(*_u8(a,uint32(u)+17))
if E==0{c=v
goto b
}
g=v
goto j
}
func Fn8727(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,u,c,i,v,j,w,g,x,k,l,y,n,f,z,A int32
var o,d,B,C,p,D,E,F,b,G,H,I,J,K,L,N int32
var O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,q int32
var r,s,t,ad int32
var e,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int64
_=L
h=0
u=m.G0
c=u-176
m.G0=c
i=1
v= *_i32(a,uint32(l0)+28)
if v!=i{goto f
}
g=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x!=6{goto g
}
n= *_i32(a,uint32(g))
if n!=0{f=n
goto c
}
d=0
h:B=Fn10972(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto i
}
e=0
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
E=int32(*_u8(a,uint32(d)+4))
if E&64==0{goto j
}
k: *_i32(a,uint32(c)+20)=d
b=c+40
ae= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(b))=ae
af= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(b)+8)=af
ag= *(*int64)(unsafe.Add(a,_consts[63]))
*_i64(a,uint32(b)+16)=ag
ah= *(*int64)(unsafe.Add(a,_consts[64]))
*_i64(a,uint32(b)+36)=ah
G=28094044
ai= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(b)+28)=ai
Fn13752(m,G,4)
a=m.M
aj= *(*int64)(unsafe.Add(a,_consts[66]))
*_i64(a,uint32(b)+72)=aj
H=28094080
ak= *(*int64)(unsafe.Add(a,_consts[67]))
*_i64(a,uint32(b)+64)=ak
Fn13752(m,H,8)
a=m.M
I= *(*int32)(unsafe.Add(a,_consts[68]))
*_i32(a,uint32(b)+60)=I
al= *(*int64)(unsafe.Add(a,_consts[69]))
*_i64(a,uint32(b)+52)=al
am= *(*int64)(unsafe.Add(a,_consts[70]))
*_i64(a,uint32(b)+44)=am
Fn13740(m)
a=m.M
an= *(*int64)(unsafe.Add(a,_consts[71]))
*_i64(a,uint32(b)+104)=an
ao= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(b)+96)=ao
ap= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(b)+112)=ap
J= *(*int32)(unsafe.Add(a,_consts[74]))
*_i32(a,uint32(b)+80)=J
K= *(*int32)(unsafe.Add(a,_consts[75]))
*_i32(a,uint32(b)+24)=K
L=28088588
aq= *(*int64)(unsafe.Add(a,_consts[76]))
*(*int32)(unsafe.Add(a,_consts[76]))=0
N= *(*int32)(unsafe.Add(a,_consts[77]))
*_i32(a,uint32(b)+92)=N
*_i64(a,uint32(b)+84)=base.I64_rotl(aq,int64(32))
O= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(b)+120)=O
P= *(*int32)(unsafe.Add(a,_consts[79]))
*_i32(a,uint32(b)+124)=P
Q= *(*int32)(unsafe.Add(a,_consts[80]))
*_i32(a,uint32(b)+128)=Q
R= *(*int32)(unsafe.Add(a,_consts[81]))
*_i32(a,uint32(b)+132)=R
S=Fn13476(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto l
}
Fn13348(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn13469(m,c+40)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn10971(m,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn10969(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn13768(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:m.G0=c+176
return
d:Fn11503(m,t,s,0,q,r)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
f:j=1
Fn11502(m,j,j)
a=m.M
w=m.ExcPending
if w==0{q=0
r=h
s=h
t=i
goto d
}
a:return
e:q=16
r=g
s=o
t=9
goto d
c:z= *_i32(a,uint32(f)+16)
A=Fn37997(m,f+20)
a=m.M
if z==A{d=f
goto h
}
o=1
goto e
g:k=1
l=Fn11520(m,g,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if l==0{o=k
goto e
}
f=l
goto c
i:p=0
Fn13876(m,p,8663968,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
j:F= *_i32(a,uint32(d))
*_i32(a,uint32(d))=F+1
goto k
l:Fn13469(m,c+40)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn10966(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn13768(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=6
X= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(l1))=X
goto b
}
func Fn8749(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,A,W,X,Y,Z,aa,ab,ac,ad,d,j,ae,af,B,g int32
var ag,ah,k,ai,aj,C,h,D,ak,E,e,F,G,al,H,I int32
var f,J,K,am,an,ao,l,n,L,ap,N,aq,ar,as,O,at int32
var P,au,i,o,p,q,av,aw,ax,ay,az,aA,r,s,t,aB int32
var Q,u,v,w,R,S,T,x,U,y,aC,aD,aE,aF,V,aG int32
var z,aH,b int32
c=0
A= *_i32(a,uint32(l0)+16)
if A==c{goto g
}
h:X= *_i32(a,uint32(l0)+12)
Y= *_i32(a,uint32(l1)+12)
if X!=Y{b=c
goto a
}
Z= *_i32(a,uint32(l0)+4)
aa= *_i32(a,uint32(l1)+4)
if Z!=aa{b=c
goto a
}
ab= *_i32(a,uint32(l0)+8)
ac= *_i32(a,uint32(l1)+8)
if ab!=ac{b=c
goto a
}
ad= *_i32(a,uint32(l1)+16)
if A==ad{goto b
}
d=0
j= *_i32(a,uint32(l0)+16)
if j!=0{goto i
}
g=d
j:ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(l1))
k= *_i32(a,uint32(l1)+16)
if k!=0{goto k
}
h=0
l:D=1
if g!=0{goto m
}
e=ag
F=D
G=d
n:if h!=0{goto o
}
I=D
f=ah
J=d
p:if e==f{o=1
goto d
}
if(J|G)&F&I&1==0{i=d
goto c
}
K=int32(*_u8(a,uint32(e)))
am=int32(*_u8(a,uint32(f)))
if K!=am{i=d
goto c
}
an= *_i32(a,uint32(e)+12)
ao= *_i32(a,uint32(f)+12)
if an!=ao{i=d
goto c
}
l= *_i32(a,uint32(e)+8)
n= *_i32(a,uint32(f)+8)
if l!=n{goto q
}
r:if K==2{goto s
}
if g!=0{goto t
}
O=e+56
u:at= *_i32(a,uint32(O))
if h!=0{goto v
}
P=f+56
w:au= *_i32(a,uint32(P))
i=base.B2i32(at==au)
c:o=i
d:if o!=0{goto b
}
b=c
a:return b
b:V=1
aG=int32(*_u8(a,uint32(l0)+28))
if aG!=V{b=V
goto a
}
z=0
Fn13876(m,z,9027379,z)
a=m.M
aH=m.ExcPending
if aH!=0{goto x
}
b=z
goto a
y:p= *_i32(a,uint32(l1))
q= *_i32(a,uint32(l0))
av=int32(*_u8(a,uint32(q)+6))
if av&4==0{goto e
}
aw=int32(*_u8(a,uint32(p)+6))
if aw&4==0{goto e
}
ax= *_i32(a,uint32(l0)+12)
ay= *_i32(a,uint32(l1)+12)
if ax!=ay{b=c
goto a
}
az= *_i32(a,uint32(l0)+4)
aA= *_i32(a,uint32(l1)+4)
if az!=aA{b=c
goto a
}
r= *_i32(a,uint32(q)+8)
s= *_i32(a,uint32(p)+8)
if r==s{goto b
}
t= *_i32(a,uint32(r)+16)
aB= *_i32(a,uint32(s)+16)
if t!=aB{b=c
goto a
}
Q=20
u=0
if t==u{y=u
goto f
}
v=r+Q
w=s+Q
R=t
z:S=int32(*_u8(a,uint32(v)))
T=int32(*_u8(a,uint32(w)))
if S==T{goto A
}
y=S-T
f:if y==0{goto b
}
b=c
goto a
g:W= *_i32(a,uint32(l1)+16)
if W==0{goto y
}
goto h
i:ae= *_i32(a,uint32(j)+16)
af= *(*int32)(unsafe.Add(a,_consts[82]))
if ae==af{goto B
}
B=0
C:g=B
goto j
B:B=j
goto C
k:ai= *_i32(a,uint32(k)+16)
aj= *(*int32)(unsafe.Add(a,_consts[82]))
if ai==aj{goto D
}
C=0
E:h=C
goto l
D:C=k
goto E
m:ak=int32(*_u8(a,uint32(g)+54))
E=int32(uint32(ak)>>7)
e=g+48
F=E
G=E
goto n
o:al=int32(*_u8(a,uint32(h)+54))
H=int32(uint32(al)>>7)
I=H
f=h+48
J=H
goto p
q:L= *_i32(a,uint32(l)+16)
ap= *_i32(a,uint32(n)+16)
if L!=ap{i=d
goto c
}
N=20
aq=Fn37983(m,l+N,n+N,L)
a=m.M
if aq!=0{i=d
goto c
}
goto r
s:ar= *_i32(a,uint32(e)+68)
as= *_i32(a,uint32(f)+68)
o=base.B2i32(ar==as)
goto d
t:O=g+212
goto u
v:P=h+212
goto w
e:if p!=q{b=c
goto a
}
aC= *_i32(a,uint32(l0)+12)
aD= *_i32(a,uint32(l1)+12)
if aC!=aD{b=c
goto a
}
aE= *_i32(a,uint32(l0)+4)
aF= *_i32(a,uint32(l1)+4)
if aE!=aF{b=c
goto a
}
goto b
A:x=1
U=R-x
if U!=0{v=v+x
w=w+x
R=U
goto z
}
y=u
goto f
x:return 0
}
func Fn8776(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,t,f,g,h,u,b,v,w,x,y,i,j,k,l int32
var n,o,p,z,q,r,A,s,B,C,c,D,E,F,G int32
_=F
d= *_i32(a,uint32(l0)+28)
if 2<=uint32(d){goto e
}
if d==0{goto b
}
g=l0+48
h=int32(*_u8(a,uint32(l0)+56))
if h!=9{goto f
}
u= *(*int32)(unsafe.Add(a,_consts[25]))
b= *_i32(a,uint32(g))
v= *_i32(a,uint32(b)+16)
if u==v{goto c
}
w= *(*int32)(unsafe.Add(a,_consts[26]))
x= *_i32(a,uint32(b)+16)
if w==x{goto c
}
Fn11510(m,1,8987137,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g:i= *(*int32)(unsafe.Add(a,_consts[13]))
if i!=0{goto h
}
j=9
i:if i!=0{goto j
}
k=15
k:l=j
n=g
o=k
p=1
l:Fn11503(m,l,p,0,o,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
d:D=int32(*_u8(a,uint32(c)+100))
if D&64==0{goto m
}
F=Fn11225(m,c,0,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
b:r=0
Fn10898(m,r,8192,9074106,r)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[83]))
if s==0{goto n
}
C= *_i32(a,uint32(s)+20)
c=C
goto d
c:q= *_i32(a,uint32(b)+20)
if q!=0{c=q
goto d
}
goto b
e:e=1
Fn11502(m,0,e)
a=m.M
t=m.ExcPending
if t==0{f=0
l=e
n=f
o=0
p=f
goto l
}
a:return
f:if h!=1{goto g
}
goto b
h:j=1
goto i
j:k=0
goto k
n:Fn13878(m,9068199,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
m:Fn11510(m,1,8986953,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
}
func Fn8863(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,d,A,e,B,l,n,o,p,q,C,b,r,D,f,E int32
var s,t,F,u,G,c,v,H,w,x,g,h,i,j,I,y int32
var z,J int32
k=0
d= *_i32(a,uint32(l0)+28)
if 3<=uint32(d){goto f
}
if d==0{goto g
}
l=int32(*_u8(a,uint32(l0)+56))
if l==3{b=1
goto c
}
n=2
if l!=n{goto h
}
b=0
c:if d!=2{goto i
}
f=l0- -64
E=int32(*_u8(a,uint32(l0)+72))
if E!=6{goto j
}
u= *_i32(a,uint32(f))
if u!=0{c=u
goto d
}
G= *_i32(a,16)
y=0
z=G
k:Fn8856(m,b,y+20,z)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
b:Fn11503(m,g,j,0,h,i)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
f:Fn11502(m,0,2)
a=m.M
A=m.ExcPending
if A==0{g=1
h=0
i=k
j=k
goto b
}
a:return
g:e=0
Fn8856(m,e,e,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
h:o=1
p=l0+48
q=Fn11523(m,p,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if q!=2{b=base.B2i32(q!=0)
goto c
}
g=9
h=n
i=p
j=o
goto b
i:r=0
Fn8856(m,b,r,r)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
e:g=x
h=16
i=f
j=w
goto b
d:v= *_i32(a,uint32(c)+16)
H=Fn37997(m,c+20)
a=m.M
if v==H{y=c
z=v
goto k
}
w=2
x=9
goto e
j:s=2
t=Fn11520(m,f,s)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if t!=0{c=t
goto d
}
w=s
x=9
goto e
}
func Fn8937(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,d,s,i,t,u,v,w,x,j,e,y,k,b,z,A int32
var B,l,C,D,f,n,g,h,o,E,p,F,q,c int32
r=m.G0
d=r-16
m.G0=d
if l2!=4097{c= -1
goto a
}
s= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(s))
t=Fn11213(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t!=0{c=0
goto a
}
v=Fn11221(m,i,l1,4096,d+12)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{c= -1
goto a
}
x= *_i32(a,uint32(d)+12)
j=0
e=Fn9274(m,l1,x,j,j)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
k= *_i32(a,uint32(e)+16)
if 4095<=uint32(k){goto d
}
b=k
e: *_i32(a,uint32(d)+12)=b
if b!=0{goto f
}
g:z=0
*_u8(a,uint32(l1+b))=uint8(z)
A=int32(*_u8(a,uint32(e)+4))
if A&64!=0{f=b
goto c
}
B= *_i32(a,uint32(e))
l=B-1
*_i32(a,uint32(e))=l
if l!=0{f=b
goto c
}
Fn11415(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *_i32(a,uint32(d)+12)
f=D
c:n=0
*_u8(a,uint32(l1)+uint32(_consts[84]))=uint8(n)
g=4097
if f==n{c=g
goto a
}
h=f
h:o=h+(l1-1)
E=int32(*_u8(a,uint32(o)))
p=E-9
if 23<uint32(p){c=g
goto a
}
if int32(1)<<(uint(p)%32)&8388627==0{c=g
goto a
}
F=0
*_u8(a,uint32(o))=uint8(F)
q=h-1
if q!=0{h=q
goto h
}
c=g
a:m.G0=d+16
return c
b:return 0
d:b=4095
goto e
f:base.MemoryCopy(m,l1,e+20,b)
goto g
}
func Fn9045(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,G,o,H,p,q,I,r,s,t,u,J,h,v,K int32
var L,c,i,w,N,x,d,b,O,y,P,j,k,z,A,B int32
var e,C,f,D,Q,E,R,g,F,S,T,U,V int32
_=U
l=0
n=1
G= *_i32(a,uint32(l0)+28)
if G!=n{goto e
}
q=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I==7{goto f
}
r=q
s=6
t=9
u=1
g:Fn11503(m,t,u,0,s,r)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
f:h= *_i32(a,uint32(q))
v= *_i32(a,uint32(h)+20)
if v==0{goto b
}
K= *_i32(a,uint32(h)+8)
L= *_i32(a,uint32(h)+16)
c=L
i=l
w=v
h:N=int32(*_u8(a,uint32(c+8)))
switch N{case 0:g=i
goto d
default:case 8:goto i
}
b:Fn11510(m,1,8566282,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
e:o=1
Fn11502(m,o,o)
a=m.M
H=m.ExcPending
if H==0{p=0
r=p
s=l
t=n
u=p
goto g
}
a:return
j:T= *_i32(a,uint32(l0)+16)
U=Fn9044(m,T-56,g)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return
k:if g!=0{goto j
}
goto b
d:F=w-1
if F!=0{c=c+(32-K<<2&16)
i=g
w=F
goto h
}
goto k
i:x= *_i32(a,uint32(c))
d= *_i32(a,uint32(x)+16)
b= *(*int32)(unsafe.Add(a,_consts[85]))
if d!=b{goto l
}
E=x
m:R= *_i32(a,uint32(E-8))
g=int32(int64(i)|int64(int32(1)<<(uint(R-1)%32)))
goto d
l:O=int32(*_u8(a,uint32(b)+16))
if O&1!=0{goto n
}
B=d
o:e= *_i32(a,uint32(B)+8)
C=base.B2i32(e==b)
if e==b{f=C
goto c
}
if e!=0{B=e
goto o
}
f=C
c:D=f
p:if D==0{goto b
}
Q= *_i32(a,uint32(c))
E=Q
goto m
n:y= *_i32(a,uint32(d)+312)
if y==0{goto q
}
P= *_i32(a,uint32(d)+328)
j=P
k=y-1
r:z= *_i32(a,uint32(j))
A=base.B2i32(z==b)
if z==b{f=A
goto c
}
if k!=0{j=j+4
k=k-1
goto r
}
f=A
goto c
q:D=0
goto p
}
func Fn9179(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,b,o,g,h,c,p,q,r,d,s,t,u,v int32
var w,x,e,y,z,A,B,i,f,C,j,D,E,F int32
var G,H,I,J,K int64
_,_,_,_=q,t,w,z
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
b= *_i32(a,uint32(l0)+4)
o=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if o!=0{goto b
}
G= *(*int64)(unsafe.Add(a,_consts[87]))
H= *_i64(a,uint32(b)+8)
if H+base.I64_extend_i32_u(l2)<=G{goto b
}
g=0
h= *(*int32)(unsafe.Add(a,_consts[88]))
if h==g{d=g
goto d
}
c=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c!=0{goto e
}
f:if uint32(c)<uint32(l2){goto g
}
h:d=c
d:if d==0{goto b
}
s= *_i32(a,uint32(b))
t=Fn11225(m,s,0,2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b))
w=Fn11217(m,v,l1,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:e= *_i32(a,uint32(b))
y= *_i32(a,uint32(e)+8)
if y!=0{goto i
}
J= *_i64(a,uint32(b)+8)
z=Fn11225(m,e,J,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b))
i=B
j:f=Fn11211(m,i,l1,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=1
if uint32(f+j)<=uint32(j){goto k
}
K= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=K+base.I64_extend_i32_s(f)
l:F=m.G0
m.G0=F+32
return f
c:base.Wasm_trap_unreachable()
for{}
a:return 0
e:q=28087264
I= *(*int64)(unsafe.Add(a,_consts[87]))
*(*int64)(unsafe.Add(a,_consts[87]))=I+base.I64_extend_i32_u(c)
goto f
g:r=1
*(*uint8)(unsafe.Add(a,_consts[86]))=uint8(r)
goto h
i:i=e
goto j
k:D=int32(*_u16(a,uint32(l0)+80))
E=D|8
*_u16(a,uint32(l0)+80)=uint16(E)
goto l
}
func Fn9237(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,u,e,v,f,g,w,x,c,y,z,A,B,h,i,j int32
var k,l,n,o,C,p,q,D,b,r,E,F,G,H,s int32
var t int64
d=1
u= *_i32(a,uint32(l0)+28)
if u!=d{goto c
}
g=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==9{goto d
}
e:h= *(*int32)(unsafe.Add(a,_consts[13]))
if h!=0{goto f
}
i=9
g:if h!=0{goto h
}
j=14
i:k=j
l=i
n=g
o=1
j:Fn11503(m,l,o,0,k,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return
b:p= *_i32(a,uint32(c)+20)
q=0
D=m.G0
b=D-32
m.G0=b
t=0
*_i64(a,uint32(b)+16)=t
*_i64(a,uint32(b)+8)=t
*_i32(a,uint32(b)+24)=2
r=8
E=Fn11214(m,p,r,q,b+r)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto k
}
Fn11193(m,p,8697126,2,1,56,8697086,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
s=q
l:m.G0=b+32
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(s)
return
c:e=1
Fn11502(m,e,e)
a=m.M
v=m.ExcPending
if v==0{f=0
k=f
l=d
n=0
o=f
goto j
}
a:return
d:x= *(*int32)(unsafe.Add(a,_consts[25]))
c= *_i32(a,uint32(g))
y= *_i32(a,uint32(c)+16)
if x==y{goto b
}
z= *(*int32)(unsafe.Add(a,_consts[26]))
A= *_i32(a,uint32(c)+16)
if z==A{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto e
f:i=1
goto g
h:j=0
goto i
k:G= *_i32(a,uint32(b)+20)
s=G
goto l
}
func Fn9518(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,b,e,n,o,p,f,q,c,r,d,g,s,t,h,i int32
var u,j int32
var k int64
l=m.G0
b=l-32
m.G0=b
switch l2-4{case 0,15:goto c
case 1:goto d
case 2:goto e
default:j= -1
case 14:goto f
}
g:m.G0=b+32
return j
a:j=0
goto g
e:e=b+12
k=0
*_i64(a,uint32(e)+12)=k
*_i64(a,uint32(e)+4)=k
*_i32(a,uint32(e))=27832196
n= *_i32(a,uint32(l0-4))
o= *_i32(a,uint32(n))
Fn14757(m,o,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
f= *_i32(a,uint32(b)+20)
if f!=0{goto h
}
t= *(*int32)(unsafe.Add(a,_consts[36]))
h=t
i=6
i: *_i32(a,uint32(l1)+8)=i
*_i32(a,uint32(l1))=h
Fn14434(m,b+12)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto a
f: *_i32(a,uint32(l1)+8)=3
goto a
d: *_i32(a,uint32(l1)+8)=5
*_i64(a,uint32(l1))=0
goto a
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto a
b:return 0
h:q= *_i32(a,uint32(b)+16)
c=Fn11462(m,(f+27)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
d=f-1
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if d!=0{goto j
}
k:s=0
*_u8(a,uint32(g+d))=uint8(s)
h=c
i=262
goto i
j:base.MemoryCopy(m,g,q,d)
goto k
}
func Fn9574(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,z,b,j,k,A,e,B,C,l,n,D,o,f,E,p int32
var F,G,q,r,s,t,u,v,w,H,c,g,I,J,h,K int32
var L,x,y,d,N,O,P,Q,R,S int32
var T,U int64
i=0
z=m.G0
b=z-16
m.G0=b
*_i64(a,uint32(b)+8)=0
j= *_i32(a,uint32(l0)+28)
if uint32(j-3)<=4294967293{goto f
}
e=l0+48
B=int32(*_u8(a,uint32(l0)+56))
if B==6{goto g
}
l=1
n=Fn11520(m,e,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if n!=0{o=n
goto e
}
q=e
r=l
s=4
h:t=9
u=q
v=s
w=r
i:Fn11503(m,t,w,0,v,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+16
return
c:if l0==0{goto d
}
c=l0
j:g= *_i32(a,uint32(c)+16)
I=int32(*_u8(a,uint32(c)+24))
if I==8{goto k
}
if g!=0{y=g
goto l
}
h= *_i32(a,uint32(c)+12)
if h!=0{goto m
}
n:x= *_i32(a,uint32(c)+32)
if x!=0{c=x
goto j
}
d:y=0
l:d=y
o:N=int32(*_u8(a,uint32(d)+16))
if N&64!=0{goto p
}
Q=Fn11543(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q== -1{goto b
}
U= *_i64(a,uint32(b)+8)
Fn9575(m,l1,o,U,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
f:k=1
Fn11502(m,k,2)
a=m.M
A=m.ExcPending
if A==0{t=k
u=i
v=0
w=i
goto i
}
a:return
e:if j==1{goto c
}
f=l0- -64
E=int32(*_u8(a,uint32(l0)+72))
if E==4{goto q
}
p=2
F=Fn11526(m,f,b+8,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto c
}
q=f
r=p
s=0
goto h
g:C= *_i32(a,uint32(e))
o=C
goto e
q:T= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=T
goto c
k:J= *_i32(a,uint32(g)+16)
d=J
goto o
m:K=int32(*_u8(a,uint32(h)))
if K!=1{goto d
}
L= *_i32(a,uint32(h)+12)
if L!=0{goto d
}
goto n
p:O= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b))=O+20
Fn13876(m,0,8611679,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
goto b
}
func Fn9833(m*base.Module,l0 int32){a:=m.M
var b,f,o,g,p,c,h,q,i,r,d,j,s,k,t,e int32
var l,u,n,v int32
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
f= *_i32(a,uint32(b)+4)
if f&64!=0{goto a
}
o= *_i32(a,uint32(b))
g=o-1
*_i32(a,uint32(b))=g
if g!=0{goto a
}
if f&128!=0{goto f
}
Fn11415(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
a:c= *_i32(a,uint32(l0))
if c==0{goto c
}
h= *_i32(a,uint32(c)+4)
if h&64!=0{goto c
}
q= *_i32(a,uint32(c))
i=q-1
*_i32(a,uint32(c))=i
if i!=0{goto c
}
if h&128!=0{goto g
}
Fn11415(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
c:d= *_i32(a,uint32(l0)+4)
if d==0{goto d
}
j= *_i32(a,uint32(d)+4)
if j&64!=0{goto d
}
s= *_i32(a,uint32(d))
k=s-1
*_i32(a,uint32(d))=k
if k!=0{goto d
}
if j&128!=0{goto h
}
Fn11415(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
d:e= *_i32(a,uint32(l0)+12)
if e==0{goto e
}
l= *_i32(a,uint32(e)+4)
if l&64!=0{goto e
}
u= *_i32(a,uint32(e))
n=u-1
*_i32(a,uint32(e))=n
if n!=0{goto e
}
if l&128!=0{goto i
}
Fn11415(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
e:return
f:Fn38023(m,b)
a=m.M
goto a
b:return
g:Fn38023(m,c)
a=m.M
goto c
h:Fn38023(m,d)
a=m.M
goto d
i:Fn38023(m,e)
a=m.M
return
}
func Fn9987(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,z,f,A,b,g,B,h,i,j,C,c,k,D,l,n int32
var E,o,p,d,q,F,r,s,G,H,t,u,e,v,I,w int32
var x int32
y= *_i32(a,uint32(l0)+16)
if y==0{goto a
}
z= *_i32(a,uint32(l0)+20)
if z!=0{goto a
}
if l1==0{goto c
}
f= *_i32(a,uint32(l1))
if f==0{goto c
}
A= *_i32(a,uint32(l1)+8)
b=A
g=f
e:B=int32(*_i8(a,uint32(b)))
if B<32{goto b
}
h=1
i=g-h
if i!=0{b=b+h
g=i
goto e
}
c:if l2==0{goto d
}
j= *_i32(a,uint32(l2))
if j==0{goto d
}
C= *_i32(a,uint32(l2)+8)
c=C
k=j
f:D=int32(*_i8(a,uint32(c)))
if D<32{goto b
}
l=1
n=k-l
if n!=0{c=c+l
k=n
goto f
}
d:if l3==0{goto a
}
E=int32(*_u8(a,uint32(l3)+8))
switch E-6{case 0:goto g
default:case 2:goto h
}
a:return
b: *_i32(a,uint32(l0)+20)=1
goto a
h:G= *_i32(a,uint32(l3))
H= *_i32(a,uint32(G)+16)
t= *_i32(a,uint32(H)+4)
u= *_i32(a,uint32(t)+16)
if u==0{goto a
}
e=t+20
v=u
i:I=int32(*_i8(a,uint32(e)))
if I<=31{goto b
}
w=1
x=v-w
if x!=0{e=e+w
v=x
goto i
}
goto a
g:o= *_i32(a,uint32(l3))
p= *_i32(a,uint32(o)+16)
if p==0{goto a
}
d=o+20
q=p
j:F=int32(*_i8(a,uint32(d)))
if F<32{goto b
}
r=1
s=q-r
if s!=0{d=d+r
q=s
goto j
}
goto a
goto a
}
func Fn10117(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var P,k,w,b,c,Q,R,x,S,y,d,T,n,z,U,V int32
var A,W,B,e,X,o,C,p,Y,Z,D,f,aa,q,E,F int32
var ab,r,h,ac,i,l,ad,G,ae,s,H,af,t,I,ag,ah int32
var ai,J,aj,u,j,ak,al,K,g,am,v,L int32
var N,O int64
P=m.G0
k=P-16
m.G0=k
w= *_i32(a,uint32(l2)+8)
if w==0{goto e
}
ag= *_i32(a,uint32(w)+8)
ah=Fn37981(m,ag,0,10)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[93]))=ah
J=9426750
aj=Fn37997(m,J)
a=m.M
u=aj+1
j=Fn38022(m,u)
a=m.M
if j==0{goto b
}
if u==0{goto b
}
base.MemoryCopy(m,j,J,u)
b:ak= *_i32(a,uint32(l0))
al=Fn37997(m,j)
a=m.M
K=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=7
*_i32(a,uint32(g))=8546690
am=Fn9952(m,j,al)
a=m.M
*_i32(a,uint32(g)+16)=K
*_i32(a,uint32(g)+12)=K
*_i32(a,uint32(g)+8)=am
Fn38023(m,j)
a=m.M
v=ak+8
f:L= *_i32(a,uint32(v))
if L!=0{v=L+12
goto f
}
*_i32(a,uint32(v))=g
g:m.G0=k+16
return
e:b=Fn38022(m,24)
a=m.M
N=0
*_i64(a,uint32(b)+4)=N
*_i32(a,uint32(b))=8649546
*_i64(a,uint32(b)+12)=N
*_i32(a,uint32(b)+20)=0
c=Fn38022(m,24)
a=m.M
O=0
*_i64(a,uint32(c)+4)=O
*_i32(a,uint32(c))=8965495
*_i64(a,uint32(c)+12)=O
*_i32(a,uint32(c)+20)=0
Q= *_i32(a,uint32(l0))
R= *(*int32)(unsafe.Add(a,_consts[89]))
x= *_i32(a,uint32(R<<2)+uint32(_consts[90]))
S=Fn37997(m,x)
a=m.M
y=0
d=Fn38022(m,20)
a=m.M
*_i32(a,uint32(d)+4)=6
*_i32(a,uint32(d))=8530283
T=Fn9952(m,x,S)
a=m.M
*_i32(a,uint32(d)+16)=y
*_i32(a,uint32(d)+12)=y
*_i32(a,uint32(d)+8)=T
n=Q+8
h:z= *_i32(a,uint32(n))
if z!=0{n=z+12
goto h
}
*_i32(a,uint32(n))=d
U= *_i32(a,uint32(l0))
V= *(*int32)(unsafe.Add(a,_consts[91]))
A= *_i32(a,uint32(V<<2)+uint32(_consts[92]))
W=Fn37997(m,A)
a=m.M
B=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=6
*_i32(a,uint32(e))=8711517
X=Fn9952(m,A,W)
a=m.M
*_i32(a,uint32(e)+16)=B
*_i32(a,uint32(e)+12)=B
*_i32(a,uint32(e)+8)=X
o=U+8
i:C= *_i32(a,uint32(o))
if C!=0{o=C+12
goto i
}
*_i32(a,uint32(o))=e
*_i32(a,uint32(k))=3
p=Fn9949(m,8447544,k)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn37997(m,p)
a=m.M
D=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=4
*_i32(a,uint32(f))=8984818
aa=Fn9952(m,p,Z)
a=m.M
*_i32(a,uint32(f)+16)=D
*_i32(a,uint32(f)+12)=D
*_i32(a,uint32(f)+8)=aa
Fn38023(m,p)
a=m.M
q=b+8
j:E= *_i32(a,uint32(q))
if E!=0{q=E+12
goto j
}
*_i32(a,uint32(q))=f
F=8561648
ab=Fn37997(m,F)
a=m.M
r=ab+1
h=Fn38022(m,r)
a=m.M
if h==0{goto c
}
if r==0{goto c
}
base.MemoryCopy(m,h,F,r)
c:ac=Fn37997(m,h)
a=m.M
i=Fn38022(m,16)
a=m.M
*_i64(a,uint32(i)+4)=1
l= *_i32(a,uint32(c)+4)
if l!=0{goto k
}
l: *_i32(a,uint32(i)+12)=ac
*_i32(a,uint32(i))=h
*_i32(a,uint32(c)+4)=i
ae=Fn38006(m,h,9357596)
a=m.M
if ae!=0{goto m
}
n:s=b+12
o:H= *_i32(a,uint32(s))
if H!=0{s=H+16
goto o
}
*_i32(a,uint32(s))=c
af= *_i32(a,uint32(l0))
t=af+12
p:I= *_i32(a,uint32(t))
if I!=0{t=I+16
goto p
}
*_i32(a,uint32(t))=b
goto g
a:return
k:ad= *_i32(a,uint32(l)+4)
if ad==0{goto d
}
G= *_i32(a,uint32(l))
if G==0{goto d
}
Fn38023(m,G)
a=m.M
d:Fn38023(m,l)
a=m.M
goto l
m: *_i32(a,uint32(i)+8)=1
goto n
}
func Fn10176(m*base.Module){a:=m.M
var i,b,c,e,j,k,d,f,l,g,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,h int32
var C,D,E int64
i=m.G0
b=i-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[94]))
e= *_i32(a,uint32(c)+4)
if e!=0{goto b
}
c:C=Fn9959(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
D= *(*int64)(unsafe.Add(a,_consts[95]))
q= *(*int32)(unsafe.Add(a,_consts[96]))
r= *_i32(a,uint32(q+12))
*_i32(a,uint32(b)+8)=r
E=base.I64_div_u_s(C-D+5,int64(10))
*_i64(a,uint32(b))=E
Fn9881(m,28084640,9836829,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=0
*(*uint8)(unsafe.Add(a,_consts[97]))=uint8(t)
Fn9882(m,28084640)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[98]))
if v!=0{goto d
}
e:y= *(*int32)(unsafe.Add(a,_consts[99]))
Fn9893(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[100]))
Fn9893(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=0
*(*int32)(unsafe.Add(a,_consts[100]))=h
*(*int32)(unsafe.Add(a,_consts[99]))=h
m.G0=b+16
return
b:j= *_i32(a,uint32(c)+12)
k= *_i32(a,uint32(c)+8)
d=j+k*(e-1)
f=0
f:Fn10178(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
g=f+1
n= *(*int32)(unsafe.Add(a,_consts[94]))
o= *_i32(a,uint32(n)+4)
if uint32(g)<uint32(o){d=d-160
f=g
goto f
}
goto c
a:return
d:Fn9883(m,28084640)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[101]))=0
*(*int64)(unsafe.Add(a,_consts[98]))=0
x= *(*int32)(unsafe.Add(a,_consts[102]))
Fn38023(m,x)
a=m.M
goto e
}
func Fn10300(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,y,z,d,f,i,g,A,o,p,e,q,h int32
var B,j,k,r,s,l,t,n,c,u int32
_=B
v=m.G0
b=v-16
m.G0=b
w= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
x=Fn11538(m,w,8805266,b)
a=m.M
y=m.ExcPending
if y!=0{goto d
}
if x!= -1{goto e
}
f:m.G0=b+16
return
d:return
e:z= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(z-16))
if d!=0{goto g
}
b:u=2
h: *_i32(a,uint32(l1)+8)=u
goto f
g:f= *_i32(a,uint32(b)+8)
i= -1
if d==0{c=i
goto a
}
g= *_i32(a,uint32(d)+64)
if g==0{c=i
goto a
}
A= *_i32(a,uint32(g)+4)
if A!=1{c=i
goto a
}
o=0
*_i32(a,uint32(d)+68)=o
p=g+48
e=o
i:q=e+1
h= *_i32(a,uint32(p))
B=base.B2i32(f<=e)
if f<=e{goto j
}
if h!=0{p=h
e=q
goto i
}
j:if h!=0{n=h
goto c
}
j=0
k= *_i32(a,uint32(g)+44)
if k==j{c=j
goto a
}
if f<=e{n=k
goto c
}
r=k
s=f-q+1
k:l= *_i32(a,uint32(r)+24)
if l==0{c=j
goto a
}
t=s-1
if t!=0{r=l
s=t
goto k
}
n=l
c: *_i32(a,uint32(d)+68)=n
c=1
a:if c==1{u=3
goto h
}
goto b
goto b
}
func Fn10369(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,w,b,h,x,i,y,c,z,j,k,A,B,d,l,n int32
var C,o,p,q,r,s,D,E,t,F,G,e,H,u,I,J int32
var f,K,L,v,N int32
g=0
w=m.G0
b=w-4112
m.G0=b
h=1
x= *_i32(a,uint32(l0)+28)
if x!=h{goto c
}
c=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z!=6{goto d
}
B= *_i32(a,uint32(c))
d=B
e:l= *_i32(a,uint32(d)+16)
n=d+20
C=Fn37997(m,n)
a=m.M
if l==C{goto f
}
o=1
g:p=9
q=o
r=c
s=16
h:Fn11503(m,p,q,0,s,r)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=b+4112
return
f:if l==0{goto i
}
t=Fn10368(m,n,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if t==0{goto j
}
e=Fn16087(m,t)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if e==0{goto k
}
J= *_i32(a,uint32(l0)+16)
f=0
K=Fn11548(m,l1,J,f,f,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto l
}
Fn16088(m,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
c:i=1
Fn11502(m,i,i)
a=m.M
y=m.ExcPending
if y==0{p=h
q=g
r=g
s=0
goto h
}
a:return
d:j=1
k=Fn11520(m,c,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if k!=0{d=k
goto e
}
o=j
goto g
i:Fn11516(m,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
j:Fn11511(m,1,8827686,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
k:u=0
Fn13876(m,u,8658443,u)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
l:v= *_i32(a,uint32(l1))
*_i32(a,uint32(v-4))=0
*_i32(a,uint32(v-8))=e
goto b
}
func Fn10494(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,y,z,A,B,j,c,C,D,s,E,F,G,H,I int32
var t,k,l,J,u,K,h,i,L,N,v,n,d,o,g,O int32
var p,P,w,x,q,f int32
var r int64
e=m.G0
b=e+ -64
m.G0=b
*_i64(a,uint32(b)+48)=0
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(e+-48))=e+ -16
*_i32(a,uint32(b)+12)=e+ -32
*_i32(a,uint32(b)+8)=e+ -24
*_i32(a,uint32(b)+4)=e+ -4
*_i32(a,uint32(b))=e+ -8
z=Fn11538(m,y,8784332,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto b
}
B= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(B-32))
if j!=0{goto f
}
g:Fn13880(m,8521288,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b- -64
return
a:return
h:D=int32(*_u8(a,uint32(j)+14))
if D==1{goto i
}
F= *_i32(a,uint32(b)+60)
if F==0{goto j
}
H= *_i32(a,uint32(b)+56)
r=Fn37439(m,c,H,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 0<=r{goto k
}
l: *_i32(a,uint32(l1)+8)=2
goto b
f:c= *_i32(a,uint32(j))
if c!=0{goto h
}
goto g
i:s=0
Fn13876(m,s,9049254,s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
j:Fn11516(m,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
m: *_i32(a,uint32(l1)+8)=3
goto b
k:t=int32(*_u8(a,uint32(b)+40))
k= *_i32(a,uint32(b)+32)
l=0
J=Fn37387(m,c,r,l,l)
a=m.M
if J==l{q= -1
goto d
}
u= *_i32(a,uint32(c)+24)
if u&2!=0{goto n
}
if u&8!=0{goto o
}
K= *_i32(a,uint32(c)+64)
h=K+base.I32_wrap_i64(r)<<4
i= *_i32(a,uint32(h))
if i==0{goto p
}
L= *_i32(a,uint32(i)+68)
N=int32(*_u8(a,uint32(i)+9))
v=L
n=N
q:d= *_i32(a,uint32(h)+4)
if base.B2i32(t==n)&base.B2i32(k==v)==0{goto r
}
p=0
if d==p{q=p
goto d
}
P= *_i32(a,uint32(d))
w=P& -17
*_i32(a,uint32(d))=w
if w==0{goto s
}
*_i32(a,uint32(d)+68)=k
*_u8(a,uint32(d+9))=uint8(n)
q=p
d:f=q
c:if 0<=f{goto m
}
goto l
n:Fn37398(m,c+8,25,0)
a=m.M
f= -1
goto c
o:Fn37398(m,c+8,34,0)
a=m.M
f= -1
goto c
p:v= -2118778880
n=3
goto q
r:if d!=0{g=d
goto e
}
o=Fn37381(m,i)
a=m.M
*_i32(a,uint32(h)+4)=o
if o!=0{g=o
goto e
}
Fn37398(m,c+8,14,0)
a=m.M
f= -1
goto c
e: *_i32(a,uint32(g)+68)=k
*_u8(a,uint32(g+9))=uint8(t)
O= *_i32(a,uint32(g))
*_i32(a,uint32(g))=O|16
f=0
goto c
s:Fn37383(m,d)
a=m.M
x=0
*_i32(a,uint32(h)+4)=x
f=x
goto c
}
func Fn10499(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,q,r,s,t,i,e,u,v,w,j,k,f,x,g int32
var l,y,n,z,h,c,d,A,o,B int32
var C,D int64
p=m.G0
b=p-96
m.G0=b
*_i64(a,uint32(b)+80)=0
*_i32(a,uint32(b)+76)=0
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+80
*_i32(a,uint32(b))=b+88
r=Fn11538(m,q,8784366,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(t-32))
if i!=0{goto d
}
e:Fn13880(m,8521288,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+96
return
a:return
f:C= *_i64(a,uint32(b)+88)
v=Fn37510(m,e,C,0,b+8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto g
}
D= *_i64(a,uint32(b)+88)
j=b+76
k= *_i32(a,uint32(b)+80)
f=0
x=m.G0
g=x-16
m.G0=g
l=Fn37387(m,e,D,k,f)
a=m.M
if l==f{h=f
goto c
}
y= *_i32(a,uint32(l)+56)
n=Fn37517(m,y,g+12,k,e+8)
a=m.M
if n==0{h=f
goto c
}
if j!=0{goto h
}
i:h=n
c:m.G0=g+16
c= *_i32(a,uint32(b)+76)
d=Fn11462(m,(c+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
o=d+20
if c!=0{goto j
}
k: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
B=0
*_u8(a,uint32(c+o))=uint8(B)
goto b
d:e= *_i32(a,uint32(i))
if e!=0{goto f
}
goto e
g: *_i32(a,uint32(l1)+8)=2
goto b
h:z= *_i32(a,uint32(g)+12)
*_i32(a,uint32(j))=z
goto i
j:base.MemoryCopy(m,o,h,c)
goto k
}
func Fn10591(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,o,p,q,r,s,t,d,u,v,w,e,b,x int32
var c,y,f,z,g,A,h,B,C,D,i,j,E int32
var F,G int64
_=C
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l0)+712)
if o!=0{goto f
}
i=0
g:j=i
h:E=m.G0
m.G0=E+32
return j
e:base.Wasm_trap_unreachable()
for{}
f:p= *_i32(a,uint32(l0)+708)
if p==1{goto i
}
j:d= *_i32(a,uint32(l0)+136)
u= *_i32(a,uint32(d)+556)
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32,int32,int32,int32))(m,d,2014,9431854,8434805)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=0
goto h
k:e=int32(*(*uint8)(unsafe.Add(a,_consts[103])))
if e!=1{goto b
}
b= *(*int32)(unsafe.Add(a,_consts[104]))
if b==0{goto b
}
x= *_i32(a,uint32(b))
if x==26{goto b
}
F= *_i64(a,uint32(b)+216)
*_i64(a,uint32(b)+216)=F+1
b:if e==0{goto c
}
c= *_i32(a,uint32(l0)+788)
if c==0{goto c
}
y= *_i32(a,uint32(c))
if y==26{goto c
}
G= *_i64(a,uint32(c)+216)
*_i64(a,uint32(c)+216)=G+1
c:f= *_i32(a,uint32(l0)+712)
z= *_i32(a,uint32(f)+44)
g=m.T0[z].(func(*base.Module,int32,int32,int32)int32)(m,f,l0,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if g==0{goto l
}
d: *_i32(a,uint32(l0)+712)=0
i=g
goto g
i:q= *_i32(a,uint32(l0)+704)
r= *_i32(a,uint32(q))
s=m.T0[r].(func(*base.Module,int32)int32)(m,l0+700)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==4{goto k
}
goto j
a:return 0
l:h= *_i32(a,uint32(l0)+712)
B= *_i32(a,uint32(h)+108)
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,h,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto d
goto d
}
func Fn10692(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,c,f,l,b,n,o,p,q,d,g,r,s,t int32
var h,e int32
var u,v,w,x,y,z,A int64
_=s
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
c=k-16
m.G0=c
f=1
l= *(*int32)(unsafe.Add(a,_consts[105]))
b=m.T0[l].(func(*base.Module,int32,int32)int32)(m,f,528)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{e=f
goto b
}
*_i32(a,uint32(l0))=b
o= *(*int32)(unsafe.Add(a,_consts[106]))
if o==0{goto c
}
p=Fn10878(m,l1,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!= -1{goto c
}
u= *(*int64)(unsafe.Add(a,_consts[107]))
*_i64(a,uint32(b)+56)=u
v= *(*int64)(unsafe.Add(a,_consts[108]))
*_i64(a,uint32(b)+48)=v
w= *(*int64)(unsafe.Add(a,_consts[109]))
*_i64(a,uint32(b)+40)=w
x= *(*int64)(unsafe.Add(a,_consts[110]))
*_i64(a,uint32(b)+32)=x
y= *(*int64)(unsafe.Add(a,_consts[111]))
*_i64(a,uint32(b)+24)=y
z= *(*int64)(unsafe.Add(a,_consts[112]))
*_i64(a,uint32(b)+16)=z
A= *(*int64)(unsafe.Add(a,_consts[113]))
*_i64(a,uint32(b)+8)=A
h=2000
e: *_i32(a,uint32(b)+4)=h
e=1
b:m.G0=c+16
return e
d:base.Wasm_trap_unreachable()
for{}
a:return 0
c: *_i32(a,uint32(b)+524)=l1
d=0
g=Fn11241(m,l1,8685424,d,d,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b))=g
if g!=0{e=d
goto b
}
*_i32(a,uint32(c))=l1
s=Fn11088(m,b+8,513,9509025,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=7890
goto e
}
func Fn11128(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,l,n,g,o,p,h,q,e,b,r,s,t,u,v,i int32
var j,w,c,x,y,k,z,d int32
var A int64
f=0
*_i32(a,uint32(l1))=3
if l0==f{d=f
goto a
}
l=int32(*_u8(a,uint32(l0)+8))
if l!=7{d=f
goto a
}
n= *_i32(a,uint32(l0))
g=Fn13251(m,n,8969346,15)
a=m.M
if g==0{d=f
goto a
}
o=int32(*_u8(a,uint32(g)+8))
if o==6{goto e
}
h=Fn13655(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
e=h
b=h
f:r= *_i32(a,uint32(b)+16)
switch r-5{case 0:goto g
case 1:goto h
default:case 3:goto i
}
c:j=0
Fn10898(m,j,2,9583662,j)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
c= -1
d:if e==0{d=c
goto a
}
x=int32(*_u8(a,uint32(e)+4))
if x&64!=0{d=c
goto a
}
y= *_i32(a,uint32(e))
k=y-1
*_i32(a,uint32(e))=k
if k!=0{d=c
goto a
}
Fn11415(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
d=c
a:return d
h:u= *_i32(a,uint32(b)+20)
v=int32(*_u16(a,uint32(b+24)))
if u^1769108595|(v^29795)!=0{goto c
}
i=0
*_i32(a,uint32(l1))=i
c=i
goto d
g:s= *_i32(a,uint32(b)+20)
t=int32(*_u8(a,uint32(b+24)))
if s^1702061426|(t^116)!=0{goto c
}
*_i32(a,uint32(l1))=1
c=0
goto d
i:A= *_i64(a,uint32(b)+20)
if A!=7311156825135870576{goto c
}
*_i32(a,uint32(l1))=3
c=0
goto d
e:p= *_i32(a,uint32(g))
e=f
b=p
goto f
b:return 0
}
func Fn11531(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,n,e int64
var o,c,p,h,i,j,q,f,r,s,b,t,u,k,v,w int32
var l,x,y,z,A,d int32
g=0
o=m.G0
c=o-16
m.G0=c
p= *(*int32)(unsafe.Add(a,_consts[51]))
h= *_i32(a,uint32(p)+32)
if h==0{goto e
}
i= *_i32(a,uint32(h)+12)
if i==0{goto e
}
j=0
q= *_i32(a,uint32(i)+4)
if q<j{d=j
goto a
}
e:f=int32(*_u8(a,uint32(l0)+8))
if uint32(f)<=2{goto f
}
switch f-3{case 0:e=1
goto c
default:d=0
case 5:goto g
}
a:m.G0=c+16
return d
c: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=e
*_i32(a,uint32(l1))=l0
d=1
goto a
f:if f!=1{e=g
goto c
}
r=Fn11522(m,8524502,l2)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r!=0{e=g
goto c
}
d=0
goto a
b:return 0
g:b= *_i32(a,uint32(l0))
t= *_i32(a,uint32(b)+20)
u= *_i32(a,uint32(t)+72)
k=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,b,c,6)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if k==0{goto h
}
i:d=base.B2i32(k==0)
goto a
h:w= *_i32(a,uint32(b))
l=w-1
*_i32(a,uint32(b))=l
if l==0{goto j
}
y= *_i32(a,uint32(b)+4)
if y&-1008!=0{goto d
}
Fn13207(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
d:A= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+8)=A
n= *_i64(a,uint32(c))
*_i64(a,uint32(l0))=n
*_i32(a,uint32(l1))=l0
goto i
j:Fn13596(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto d
goto d
}
func Fn11934(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,f,g,h,i,j,k,l,n,d,o,p,q,r,s int32
var b int32
e=int32(*_u8(a,uint32(l0)))
if l1==4{goto d
}
d=0
if e|32!=102{b=d
goto a
}
o=int32(*_u8(a,uint32(l0)+1))
if o|32!=97{b=d
goto a
}
p=int32(*_u8(a,uint32(l0)+2))
if p|32!=108{b=d
goto a
}
q=int32(*_u8(a,uint32(l0)+3))
if q|32!=115{b=d
goto a
}
r=int32(*_u8(a,uint32(l0)+4))
if r|32!=101{b=d
goto a
}
s= *(*int32)(unsafe.Add(a,_consts[114]))
b=s
a:return b
d:c=0
switch e-78{case 0,32:goto e
default:b=c
goto a
case 6,38:}
b:j=int32(*_u8(a,uint32(l0)+1))
if j|32!=114{b=c
goto a
}
k=int32(*_u8(a,uint32(l0)+2))
if k|32!=117{b=c
goto a
}
l=int32(*_u8(a,uint32(l0)+3))
if l|32!=101{b=c
goto a
}
n= *(*int32)(unsafe.Add(a,_consts[115]))
return n
e:f=int32(*_u8(a,uint32(l0)+1))
if f|32!=117{goto c
}
g=int32(*_u8(a,uint32(l0)+2))
if g|32!=108{goto c
}
h=int32(*_u8(a,uint32(l0)+3))
if h|32==108{i= *(*int32)(unsafe.Add(a,_consts[116]))
return i
}
c:if e!=84{b=c
goto a
}
goto b
goto b
}
func Fn12024(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,h,i,j,k,l,n,c,d,o,e,f,p,q,r int32
var s,t int64
g=m.G0
b=g-144
m.G0=b
h= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+24)=h
s= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+16)=s
i= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+40)=i
t= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+32)=t
j= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+112)=l1
*_i32(a,uint32(b)+80)=48
*_i32(a,uint32(b)+116)=2
*_i32(a,uint32(b)+104)=b+128
*_i64(a,uint32(b)+120)=0
*_i32(a,uint32(b)+96)=0
*_i32(a,uint32(b)+72)=l1
*_i32(a,uint32(b)+60)=l0
*_i32(a,uint32(b)+68)=j
*_i32(a,uint32(b)+108)=b+16
k=Fn12021(m,b+80,b+60)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!= -1{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[13]))
if n!=0{goto b
}
c=9844351
d= *_i32(a,uint32(l0)+12)
if d!=0{goto c
}
e=c
f=c
d:p= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=f
*_i32(a,uint32(b)+8)=p+20
Fn13872(m,16,8605961,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:Fn13803(m,b+128)
a=m.M
r=m.ExcPending
if r==0{m.G0=b+144
return
}
a:return
c:o= *_i32(a,uint32(d)+4)
e=9362338
f=o+20
goto d
}
func Fn12733(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,d,l,n,o,p,b,q,r,e,s,h,t,i,u,v int32
var w,x,f,y,z,c,A,B,j,C,D,g int32
var E,F int64
k=m.G0
d=k-16
m.G0=d
*_i32(a,uint32(l0))=l1
l= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(l))
o= *_i32(a,uint32(l0)+40)
p= *_i32(a,uint32(l1)+12)
b=Fn12109(m,l0+4,n,d+12,o+p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto d
}
x= *_i32(a,uint32(l1)+4)
f=l0+x
E= *_i64(a,uint32(f))
y= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=y
*_i64(a,uint32(b))=E
z=int32(*_u8(a,uint32(f)+8))
if z==10{g=l1+28
goto b
}
*_i32(a,uint32(l0))=l1
c=Fn11437(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i64(a,uint32(c))=111669149697
F= *_i64(a,uint32(b))
B= *_i32(a,uint32(b)+8)
j=0
*_i32(a,uint32(c)+24)=j
*_i32(a,uint32(c)+16)=B
*_i64(a,uint32(c)+8)=F
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=c
Fn13870(m,8,8990083,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0))
g=D+28
b:m.G0=d+16
return g
a:return 0
d:r= *_i32(a,uint32(l1)+4)
e=l0+r
s=int32(*_u8(a,uint32(e)+9))
if s==0{goto c
}
h= *_i32(a,uint32(e))
t= *_i32(a,uint32(h))
i=t-1
*_i32(a,uint32(h))=i
if i!=0{goto c
}
u= *_i32(a,uint32(e))
Fn13802(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:w= *_i32(a,uint32(l0))
g=w
goto b
}
func Fn12745(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,d,e,k,x,l,y,z,A,B,b,n,C,c int32
var D,o,p,f,g,q,h,r,s,i,E,F,G,H,I,J int32
var K,t,L,j int32
u=m.G0
v=m.G4
if u-v<65536{goto f
}
w=m.G0
d=w-16
m.G0=d
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(e)+16)
x= *_i32(a,uint32(e)+20)
l= *_i32(a,uint32(x)+12)
if l==0{goto g
}
b= *_i32(a,uint32(k)+236)
if b==0{goto a
}
n= *_i32(a,uint32(b)+4)
if n&1!=0{goto a
}
C= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(C)+12)
D= *_i32(a,uint32(b)+12)
if c==D{goto a
}
if n&4==0{goto h
}
i:E= *_i32(a,uint32(b)+8)
Fn13577(m,b,E,c)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
G= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+G)+8)=0
H= *_i32(a,uint32(l0))
j=H
c:m.G0=d+16
return j
f:base.Wasm_trap_unreachable()
for{}
g:y= *_i32(a,uint32(k)+4)
*_i32(a,uint32(d))=y
Fn13876(m,0,9201462,d)
a=m.M
z=m.ExcPending
if z==0{A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+A)+8)=0
B= *_i32(a,uint32(l0))
j=B
goto c
}
b:return 0
a:I= *_i32(a,uint32(l1)+12)
J=m.T0[l].(func(*base.Module,int32)int32)(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
t=l0+I
*_i32(a,uint32(t)+8)=776
*_i32(a,uint32(t))=J
L= *_i32(a,uint32(l0))
j=L+28
goto c
h:o= *_i32(a,uint32(b)+16)
if o!=0{goto j
}
p=b
k:f= *_i32(a,uint32(p)+12)
if f!=0{goto l
}
m:if c==0{goto n
}
h=c
o:r=base.B2i32(f==h)
if r==0{goto p
}
d:i=r
e:if i!=0{goto a
}
goto i
j:p=o
goto k
l:g=f
q:if c==g{goto r
}
q= *_i32(a,uint32(g)+8)
if q!=0{g=q
goto q
}
goto m
r:i=1
goto e
n:i=0
goto e
p:s= *_i32(a,uint32(h)+8)
if s!=0{h=s
goto o
}
goto d
goto d
}
func Fn12885(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,k,l,n,o,p,b,d,q,r,s,e,f,t,u,v int32
var g,h,w,i,j,x,y int32
_,_=r,u
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+8)
k=int32(*_u8(a,uint32(l0+c)+8))
if k==0{goto b
}
c:n= *(*int32)(unsafe.Add(a,_consts[13]))
if n!=0{goto d
}
p= *_i32(a,uint32(l1)+16)
b=p&1
d=int32(*_u8(a,uint32(l1)+27))
if d!=18{goto e
}
if b!=0{goto f
}
r=27830836
s= *(*int32)(unsafe.Add(a,_consts[117]))
e=s-1
*(*int32)(unsafe.Add(a,_consts[117]))=e
f= *_i32(a,uint32(l1)+36)
if e==0{goto g
}
h:t=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if t!=1{i=f
goto a
}
j=f
i:x=Fn12112(m,l0,j)
a=m.M
y=m.ExcPending
if y!=0{goto j
}
return x
b:Fn12090(m,c,l0)
a=m.M
l=m.ExcPending
if l==0{goto c
}
j:return 0
d:o= *_i32(a,uint32(l0))
return o
a:return i
k:if b==0{goto l
}
u=27830836
v= *(*int32)(unsafe.Add(a,_consts[117]))
g=v-1
*(*int32)(unsafe.Add(a,_consts[117]))=g
h= *_i32(a,uint32(l1)+36)
if g==0{goto m
}
n:w=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if w==1{j=h
goto i
}
i=h
goto a
e:if d==34{goto k
}
q= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+q)+8)=b|2
return l1+28
f:return l1+56
g: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto h
l:return l1+56
m: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto n
}
func Fn12930(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,k,l,n,o,p,q,c,d,r,f,s,t,e,u,g int32
var v,h,w,x,y,z,A,i int32
var j,B int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
k=int32(*_u8(a,uint32(b)+204))
if k&2!=0{goto d
}
Fn13803(m,b+56)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn13803(m,b+72)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+64)=1
q= *_i32(a,uint32(l1)+8)
c=l0+q
d= *_i32(a,uint32(c))
r= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+80)=f
*_i32(a,uint32(b)+76)=r
*_i32(a,uint32(b)+72)=d
if f&65280!=0{goto e
}
f:t= *_i32(a,uint32(l1)+8)
e=l0+t
u=int32(*_u8(a,uint32(e)+9))
if u==0{goto b
}
g= *_i32(a,uint32(e))
v= *_i32(a,uint32(g))
h=v-1
*_i32(a,uint32(g))=h
if h!=0{goto b
}
w= *_i32(a,uint32(e))
Fn13802(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y=int32(*_u8(a,uint32(b)+80))
if y!=4{goto c
}
j= *_i64(a,uint32(b)+72)
B= *_i64(a,uint32(b)+112)
if j<=B{goto c
}
*_i64(a,uint32(b)+112)=j
c:z=int32(*_u8(a,uint32(l1)+27))
if z!=0{goto g
}
*_i32(a,uint32(b)+104)=0
h: *_i32(a,uint32(l0))=l1
return 1
d:l=Fn12917(m,l0,l1)
a=m.M
n=m.ExcPending
if n==0{return l
}
a:return 0
e:s= *_i32(a,uint32(d))
*_i32(a,uint32(d))=s+1
goto f
g:A= *_i32(a,uint32(l1)+12)
i=l0+A
*_i32(a,uint32(b)+104)=i
*_i32(a,uint32(i)+8)=1
goto h
}
func Fn13094(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,d,e,f,p,q,r,b,g,s,h,t,u,i,j,v int32
var w,x,k,l,y,n,z,A,c int32
_,_=t,w
o= *_i32(a,uint32(l1)+4)
d=l0+o
e=int32(*_u8(a,uint32(d)+8))
f= *_i32(a,uint32(l1)+8)
p=int32(*_u8(a,uint32(f)+8))
if e!=p{b=0
goto a
}
if uint32(e)<4{b=1
goto a
}
q=Fn13691(m,d,f)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=q
a:g=int32(*_u8(a,uint32(l1)+27))
if g!=18{goto e
}
if b!=0{goto f
}
t=27830836
u= *(*int32)(unsafe.Add(a,_consts[117]))
i=u-1
*(*int32)(unsafe.Add(a,_consts[117]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto g
}
h:v=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if v==1{n=j
goto c
}
c=j
d:return c
b:return 0
c:z=Fn12112(m,l0,n)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c=z
goto d
i:if b==0{goto j
}
w=27830836
x= *(*int32)(unsafe.Add(a,_consts[117]))
k=x-1
*(*int32)(unsafe.Add(a,_consts[117]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto k
}
l:y=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if y!=1{c=l
goto d
}
n=l
goto c
e:if g==34{goto i
}
s= *_i32(a,uint32(l1)+12)
if b!=0{goto m
}
h=2
n: *_i32(a,uint32(l0+s)+8)=h
return l1+28
m:h=3
goto n
f:return l1+56
g: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto h
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
}
func Fn13095(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,d,e,p,f,q,r,s,b,g,t,h,u,v,i,j int32
var w,x,y,k,l,z,n,A,B,c int32
_,_=u,x
o= *_i32(a,uint32(l1)+4)
d=l0+o
e=int32(*_u8(a,uint32(d)+8))
p= *_i32(a,uint32(l1)+8)
f=l0+p
q=int32(*_u8(a,uint32(f)+8))
if e!=q{b=0
goto a
}
if uint32(e)<4{b=1
goto a
}
r=Fn13691(m,d,f)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
b=r
a:g=int32(*_u8(a,uint32(l1)+27))
if g!=18{goto e
}
if b!=0{goto f
}
u=27830836
v= *(*int32)(unsafe.Add(a,_consts[117]))
i=v-1
*(*int32)(unsafe.Add(a,_consts[117]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto g
}
h:w=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if w==1{n=j
goto c
}
c=j
d:return c
b:return 0
c:A=Fn12112(m,l0,n)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
c=A
goto d
i:if b==0{goto j
}
x=27830836
y= *(*int32)(unsafe.Add(a,_consts[117]))
k=y-1
*(*int32)(unsafe.Add(a,_consts[117]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto k
}
l:z=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if z!=1{c=l
goto d
}
n=l
goto c
e:if g==34{goto i
}
t= *_i32(a,uint32(l1)+12)
if b!=0{goto m
}
h=2
n: *_i32(a,uint32(l0+t)+8)=h
return l1+28
m:h=3
goto n
f:return l1+56
g: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto h
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
}
func Fn13096(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,d,e,f,p,q,r,b,g,s,h,t,u,i,j,v int32
var w,x,k,l,y,n,z,A,c int32
_,_=t,w
o= *_i32(a,uint32(l1)+4)
d=l0+o
e=int32(*_u8(a,uint32(d)+8))
f= *_i32(a,uint32(l1)+8)
p=int32(*_u8(a,uint32(f)+8))
if e!=p{b=0
goto a
}
if uint32(e)<4{b=1
goto a
}
q=Fn13691(m,d,f)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=q
a:g=int32(*_u8(a,uint32(l1)+27))
if g!=18{goto e
}
if b==0{goto f
}
t=27830836
u= *(*int32)(unsafe.Add(a,_consts[117]))
i=u-1
*(*int32)(unsafe.Add(a,_consts[117]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto g
}
h:v=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if v==1{n=j
goto c
}
c=j
d:return c
b:return 0
c:z=Fn12112(m,l0,n)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c=z
goto d
i:if b!=0{goto j
}
w=27830836
x= *(*int32)(unsafe.Add(a,_consts[117]))
k=x-1
*(*int32)(unsafe.Add(a,_consts[117]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto k
}
l:y=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if y!=1{c=l
goto d
}
n=l
goto c
e:if g==34{goto i
}
s= *_i32(a,uint32(l1)+12)
if b!=0{goto m
}
h=3
n: *_i32(a,uint32(l0+s)+8)=h
return l1+28
m:h=2
goto n
f:return l1+56
g: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto h
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
}
func Fn13097(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,d,e,p,f,q,r,s,b,g,t,h,u,v,i,j int32
var w,x,y,k,l,z,n,A,B,c int32
_,_=u,x
o= *_i32(a,uint32(l1)+4)
d=l0+o
e=int32(*_u8(a,uint32(d)+8))
p= *_i32(a,uint32(l1)+8)
f=l0+p
q=int32(*_u8(a,uint32(f)+8))
if e!=q{b=0
goto a
}
if uint32(e)<4{b=1
goto a
}
r=Fn13691(m,d,f)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
b=r
a:g=int32(*_u8(a,uint32(l1)+27))
if g!=18{goto e
}
if b==0{goto f
}
u=27830836
v= *(*int32)(unsafe.Add(a,_consts[117]))
i=v-1
*(*int32)(unsafe.Add(a,_consts[117]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto g
}
h:w=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if w==1{n=j
goto c
}
c=j
d:return c
b:return 0
c:A=Fn12112(m,l0,n)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
c=A
goto d
i:if b!=0{goto j
}
x=27830836
y= *(*int32)(unsafe.Add(a,_consts[117]))
k=y-1
*(*int32)(unsafe.Add(a,_consts[117]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto k
}
l:z=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if z!=1{c=l
goto d
}
n=l
goto c
e:if g==34{goto i
}
t= *_i32(a,uint32(l1)+12)
if b!=0{goto m
}
h=3
n: *_i32(a,uint32(l0+t)+8)=h
return l1+28
m:h=2
goto n
f:return l1+56
g: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto h
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[117]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
}
func Fn13171(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var f,c,d,g,b,e,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
var z int64
f=m.G0
c=f-16
m.G0=c
d= *_i32(a,uint32(l1))
g= *_i32(a,uint32(l1)+4)
if l2!=0{goto d
}
b=c
e:e= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=d
if e&65280!=0{goto f
}
g:i=int32(*_u8(a,uint32(l3)+24))
if i&1==0{goto h
}
Fn13704(m,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
i:l=int32(*_u8(a,uint32(l1)+8))
if l!=5{goto c
}
n=int32(*_u8(a,uint32(b)+8))
if n!=4{goto c
}
o=int32(*_u8(a,uint32(l0)+28))
if o&32!=0{goto b
}
z=Fn13170(m,l0,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=z
b:m.G0=c+16
return
d:b=l2
goto e
f:h= *_i32(a,uint32(d))
*_i32(a,uint32(d))=h+1
goto g
h:Fn13702(m,l1)
a=m.M
j=m.ExcPending
if j==0{goto i
}
a:return
c:q= *_i32(a,uint32(l4)+12)
r= *_i32(a,uint32(q)+4)
s=Fn12057(m,l0,l1,int32(uint32(r)>>31))
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto j
}
if b!=c{goto b
}
Fn13803(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:Fn13803(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b))
w= *_i32(a,uint32(b)+4)
x= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=x
*_i32(a,uint32(l1)+4)=w
*_i32(a,uint32(l1))=v
*_i32(a,uint32(b)+8)=0
goto b
}
func Fn13177(m*base.Module,l0 int32)int32{a:=m.M
var x,y,z,k,A,B,C,b,l,D,n,E,o,F,p,G int32
var q,r,e,c,H,I,J,K,L,f,N,O,s,g,t,d int32
var u,h,v,w,i,P,Q,R,j,S int32
_,_,_=H,J,Q
x=m.G0
y=m.G4
if x-y<65536{goto d
}
z=m.G0
m.G0=z-32
k= *_i32(a,uint32(l0)+20)
if k==0{j=0
goto b
}
A=m.T0[k].(func(*base.Module,int32)int32)(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{j=1
goto b
}
C=m.G0
b=C-16
m.G0=b
l= *_i32(a,uint32(l0))
D=Fn37997(m,l)
a=m.M
n= *_i32(a,uint32(l0)+4)
E=Fn37997(m,n)
a=m.M
o= *_i32(a,uint32(l0)+16)
F=Fn37997(m,o)
a=m.M
p= *_i32(a,uint32(l0)+8)
G=Fn37997(m,p)
a=m.M
q=D+E+F+G
r=q+21
e=Fn38022(m,r)
a=m.M
*_i32(a,uint32(b)+12)=p
*_i32(a,uint32(b)+8)=o
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=l
c=q+20
H=Fn11088(m,e,c,9734206,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=28100256
K= *(*int32)(unsafe.Add(a,_consts[119]))
L= *(*int32)(unsafe.Add(a,_consts[120]))
f=Fn11469(m,K,r+L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[119]))=f
O=Fn37997(m,f)
a=m.M
s=O+f
if c==0{i=s
goto c
}
g=e
t=c
d=s
e:u=int32(*_u8(a,uint32(g)))
if u==0{i=d
goto c
}
*_u8(a,uint32(d))=uint8(u)
h=1
v=d+h
w=t-h
if w!=0{g=g+h
t=w
d=v
goto e
}
i=v
c:P=0
*_u8(a,uint32(i))=uint8(P)
Q=28100260
R= *(*int32)(unsafe.Add(a,_consts[120]))
*(*int32)(unsafe.Add(a,_consts[120]))=R+c
Fn38023(m,e)
a=m.M
m.G0=b+16
j=0
b:S=m.G0
m.G0=S+32
return j
d:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn13185(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,d,l,e,n,b,g,c,t,u,o,v,f,h,w,x int32
var i,y,j,z,p,k,A,B,q,r int32
_,_=t,w
s=m.G0
d=s-16
m.G0=d
l= *(*int32)(unsafe.Add(a,_consts[121]))
if l==0{goto d
}
c=l
e:if uint32(l2)<uint32(c){goto f
}
o=l2+c-1
v=base.I32_rem_u_s(o,c)
f=o-v
h=Fn38022(m,f)
a=m.M
if h!=0{goto g
}
w=Fn11970(m,0,8402311,0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
h: *_i32(a,uint32(l0)+16)=0
r= -1
i:m.G0=d+16
return r
d:e=int32(*(*int16)(unsafe.Add(a,_consts[122])))
if e!=0{goto j
}
*(*int32)(unsafe.Add(a,_consts[41]))=28
b= -1
a:if base.I32_popcnt(b)!=1{goto k
}
g=b
l: *(*int32)(unsafe.Add(a,_consts[121]))=g
c=g
goto e
j:if-2<e{goto m
}
switch e&255-1{case 0:n=200809
goto n
case 1:goto o
default:case 3:goto p
case 5,6:goto q
case 9:goto r
case 10:goto s
}
m:n=e
n:b=n
goto a
r:b=0
goto a
q:b=1
goto a
s:b=2147483647
goto a
p:b=65536
goto a
o:b=131072
goto a
k:g=4096
goto l
g:i=Fn11434(m)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(i)+4)=f
*_i32(a,uint32(i))=h
*_i32(a,uint32(l0)+16)=i
j=0
z=Fn14131(m,h+f,f)
a=m.M
*_i32(a,uint32(l0)+20)=j
*_i32(a,uint32(l0)+8)=9797
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=z
*_i32(a,uint32(l0)+24)=j
p= *(*int32)(unsafe.Add(a,_consts[123]))
if p!=0{goto t
}
c:r=j
goto i
f: *_i32(a,uint32(d))=c
t=Fn11991(m,0,0,8581175,d)
a=m.M
u=m.ExcPending
if u==0{goto h
}
b:return 0
t:k=p
u:A= *_i32(a,uint32(k)+8)
m.T0[A].(func(*base.Module,int32))(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
q= *_i32(a,uint32(k))
if q!=0{k=q
goto u
}
goto c
goto c
}
func Fn13289(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,d,n int64
var o,e,p,q,r,s,t,u,v,w,x,y,z,f,g,A int32
var h,i,b,B,j,C,D,c int32
k= *_i64(a,uint32(l1)+8)
if k==0{goto d
}
e:e= *_i32(a,uint32(l0)+8)
if e&12!=0{goto f
}
g:t= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(l0)+28)
if uint32(t)<uint32(u){goto c
}
v=Fn13288(m,l0,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{c= -1
goto b
}
c:x=int32(*_u8(a,uint32(l1)+4))
if x&64==0{goto h
}
i:f= *_i32(a,uint32(l0)+20)
g=1
*_i32(a,uint32(l0)+20)=f+g
A= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=A+g
h= *_i32(a,uint32(l0)+16)
i=f<<5
b=h+i
B= *_i32(a,uint32(l0)+12)
d= *_i64(a,uint32(l1)+8)
j=h+(B|base.I32_wrap_i64(d))<<2
C= *_i32(a,uint32(j))
*_i32(a,uint32(b)+12)=C
*_i32(a,uint32(b)+24)=l1
*_i64(a,uint32(b)+16)=d
*_i32(a,uint32(j))=i
n= *_i64(a,uint32(l2))
D= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=D
*_i64(a,uint32(b))=n
c=b
b:return c
d:o= *_i32(a,uint32(l1)+16)
l=Fn13773(m,l1+20,o)
a=m.M
*_i64(a,uint32(l1)+8)=l
goto e
f:if e&8!=0{goto j
}
r=Fn13267(m,l0,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{c= -1
goto b
}
goto g
j:p=Fn13266(m,l0,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!= -1{goto c
}
c= -1
goto b
a:return 0
h:y= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=y+1
z= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=z& -17
goto i
}
func Fn14170(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,d,e,f,c,g,h,q,i,j,k,l,n,o,r int32
var s,t,u int32
p=m.G0
b=p-32
m.G0=b
*_i32(a,uint32(l0)+8)=l1
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0))=l1
if uint32(l1)<=16383{goto c
}
d: *_i32(a,uint32(l0)+12)=1
g=l0+16
h=Fn31610(m,g,8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h!=0{goto e
}
i= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=3
j=i&268435455
*_i32(a,uint32(b)+20)=j
k=0
*_i32(a,uint32(b)+28)=k
l=int32(uint32(i)>>28)
*_i32(a,uint32(b)+24)=l
if l!=0{goto f
}
n=base.B2i32(j!=k)
g: *_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b)+16)=b+20
o=Fn31601(m,b+4,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if o!=0{goto h
}
m.G0=b+32
return
c:d=1
e=l1
i:f=d+1
c=l1*e
if uint64(base.I64_extend_i32_u(c)*base.I64_extend_i32_u(l1))<268435456{d=f
e=c
goto i
}
*_i32(a,uint32(l0)+4)=f
*_i32(a,uint32(l0)+8)=c
goto d
b:Fn14151(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:Fn14149(m,9722699)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
e:if h== -2{goto j
}
goto b
f:n=2
goto g
h:if o!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14303(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,s,t,g,b,u,c,v,w,x,h,y,z,i int32
var A,B,j,k,d,e,l,C,D,E,F,n,G,H,I,J int32
var f,o int32
_=H
p= *(*int32)(unsafe.Add(a,_consts[124]))
*_i32(a,uint32(l0+p<<2+68))=l1
q=int32(*_u8(a,uint32(l1)+24))
if q&8==0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[125]))
s= *_i32(a,uint32(r)+336)
t= *_i32(a,uint32(l1)+16)
g=int32(*_u8(a,uint32(t)))
b=0
u=int32(*_u8(a,uint32(l0)))
c=Fn11708(m,l0+32,s,base.B2i32(g!=b),base.B2i32(u!=2),b,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if g==0{goto b
}
w= *(*int32)(unsafe.Add(a,_consts[125]))
x= *_i32(a,uint32(w)+112)
*_i32(a,uint32(c)+32)=x
h= *_i32(a,uint32(l1)+16)
y=Fn37997(m,h)
a=m.M
z= *(*int32)(unsafe.Add(a,_consts[126]))
i=m.T0[z].(func(*base.Module,int32,int32,int32)int32)(m,h,y,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+40)=i
B= *_i32(a,uint32(i)+4)
if B&64!=0{goto c
}
j=262
d: *_i32(a,uint32(c)+48)=j
b:k= *_i32(a,uint32(l1)+32)
if k!=0{goto e
}
f:return
a:return
c:j=6
goto d
e:d=0
e=12
l=k
g:C= *_i32(a,uint32(l1)+36)
D=int32(*_u8(a,uint32(C+e)))
if D&8!=0{goto h
}
f=l
i:o=d+1
if uint32(o)<uint32(f){d=o
e=e+16
l=f
goto g
}
goto f
h:E= *(*int32)(unsafe.Add(a,_consts[125]))
F= *_i32(a,uint32(E)+328)
n=0
G=int32(*_u8(a,uint32(l0)))
H=Fn11708(m,l0+32,F,n,base.B2i32(G!=2),d+1,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l1)+32)
f=J
goto i
}
func Fn14643(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,f,d,g,h,w,ai,aj,ak,x,y,z,A,i,B,al int32
var j,am,an,C,D,ao,ap,E,F,G,c,H,k,e,b,l int32
var I,aq,ar,as,J,K,L,N,n,O,at,o,au,av,P,Q int32
var aw,ax,R,S,T,U,V,W,p,X,Y,q,Z,aa,r,s int32
var ab,ac,t,ad,ae,af,ag,ah,u int32
if l2!=0{goto e
}
p=l1+20
a:X= *_i32(a,uint32(l0)+20)
Y= *_i32(a,uint32(p))
q=int32(*_u8(a,uint32(X)))
Z=int32(*_u8(a,uint32(Y)))
if q==Z{goto f
}
ae=q
af=Z
g:if base.I32_extend8_s(af)<base.I32_extend8_s(ae){goto h
}
ag= -1
i:ah=ag
j:u=ah
b:return u
c:if base.B2i32(V== -1)&base.B2i32(0<=c)!=0{u= -1
goto b
}
if W&base.B2i32(c== -1)!=0{u=1
goto b
}
p=l1+20
goto a
d:V= -1
W=0
goto c
k:if uint32(c)<uint32(b){goto l
}
U=1
m:return U
e:v= *_i32(a,uint32(l2))
if v==0{p=l1+20
goto a
}
f= *_i32(a,uint32(l0)+20)
d=v
g=l2+4
h=0
n:w=int32(*_i8(a,uint32(f)))
ai=Fn14713(m,w)
a=m.M
aj=int32(*_i8(a,uint32(d)))
ak=Fn14713(m,aj)
a=m.M
if ai==ak{goto o
}
C=f
D=d
p:ao=int32(*_i8(a,uint32(C)))
ap=int32(*_i8(a,uint32(D)))
if ap<ao{goto q
}
E= -1
r:F=E
s:if F==0{c=h
goto t
}
G= *_i32(a,uint32(g))
if G!=0{d=G
g=g+4
h=h+1
goto n
}
c= -1
t:H= *_i32(a,uint32(l2))
if H==0{goto d
}
k= *_i32(a,uint32(l1)+20)
e=H
b=0
l=l2+4
u:I=int32(*_i8(a,uint32(k)))
aq=Fn14713(m,I)
a=m.M
ar=int32(*_i8(a,uint32(e)))
as=Fn14713(m,ar)
a=m.M
if aq==as{goto v
}
P=k
Q=e
w:aw=int32(*_i8(a,uint32(P)))
ax=int32(*_i8(a,uint32(Q)))
if ax<aw{goto x
}
R= -1
y:S=R
z:if S!=0{goto A
}
if 0<=b|c{goto k
}
V=b
W=base.B2i32(0<=b)
goto c
o:x=f
y=d
z=w
B:if z&255==0{goto C
}
A=1
i=x+A
B=int32(*_i8(a,uint32(i)))
al=Fn14713(m,B)
a=m.M
j=y+A
am=int32(*_i8(a,uint32(j)))
an=Fn14713(m,am)
a=m.M
if al==an{x=i
y=j
z=B
goto B
}
C=i
D=j
goto p
C:F=0
goto s
q:E=1
goto r
v:J=k
K=e
L=I
D:if L&255==0{goto E
}
N=1
n=J+N
O=int32(*_i8(a,uint32(n)))
at=Fn14713(m,O)
a=m.M
o=K+N
au=int32(*_i8(a,uint32(o)))
av=Fn14713(m,au)
a=m.M
if at==av{J=n
K=o
L=O
goto D
}
P=n
Q=o
goto w
E:S=0
goto z
x:R=1
goto y
A:T= *_i32(a,uint32(l))
if T!=0{e=T
b=b+1
l=l+4
goto u
}
goto d
l:U= -1
goto m
f:aa=1
r=X+aa
s=Y+aa
ab=q
F:if ab==0{goto G
}
ac=int32(*_u8(a,uint32(s)))
t=int32(*_u8(a,uint32(r)))
ad=1
if t==ac{r=r+ad
s=s+ad
ab=t
goto F
}
ae=t
af=ac
goto g
G:ah=0
goto j
h:ag=1
goto i
}
func Fn14674(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Q,b,e,p,d,q,f,r,s,g,h,t,u,i,v,w int32
var x,y,z,A,j,B,C,k,l,D,E,n,F,G,H,I int32
var J,K,L,R,S,c,T,U,V,W,o,X,N,Y,O,Z int32
var aa,ab,ac,ad,ae,af,ag,P,ah int32
Q=m.G0
b=Q-528
m.G0=b
e= *_i32(a,uint32(l0)+68)
p= *_i32(a,uint32(e)+120)
if p!=0{goto c
}
d:L= *_i32(a,uint32(l0)+uint32(_consts[127]))
R= *_i32(a,uint32(L))
S= *_i32(a,uint32(R))
c=m.T0[S].(func(*base.Module,int32,int32)int32)(m,L,16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0)+uint32(_consts[127]))
V=Fn14437(m,U,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(c))=V
o= *_i32(a,uint32(l0)+112)
if o!=0{goto e
}
b:N=9136225
f:Y= *_i32(a,uint32(l0)+uint32(_consts[128]))
O=Y+1
*_i32(a,uint32(l0)+uint32(_consts[128]))=O
*_i32(a,uint32(b)+4)=O
*_i32(a,uint32(b))=N
Fn14450(m,b+16,512,8443646,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+uint32(_consts[127]))
ab=Fn14437(m,aa,b+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(c)+4)=ab
ad= *_i32(a,uint32(l0)+uint32(_consts[127]))
ae=Fn14437(m,ad,l2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(c)+8)=ae
ag= *_i32(a,uint32(e)+120)
*_i32(a,uint32(e)+120)=c
*_i32(a,uint32(c)+12)=ag
P=c+4
g:ah= *_i32(a,uint32(P))
m.G0=b+528
return ah
c:d=p
h:q= *_i32(a,uint32(d))
f=int32(*_u8(a,uint32(q)))
r=int32(*_u8(a,uint32(l1)))
if f==r{goto i
}
w=f
x=r
j:if base.I32_extend8_s(x)<base.I32_extend8_s(w){goto k
}
y= -1
l:z=y
m:if z!=0{goto n
}
A= *_i32(a,uint32(d)+8)
j=int32(*_u8(a,uint32(A)))
B=int32(*_u8(a,uint32(l2)))
if j==B{goto o
}
G=j
H=B
p:if base.I32_extend8_s(H)<base.I32_extend8_s(G){goto q
}
I= -1
r:J=I
s:if J==0{P=d+4
goto g
}
n:K= *_i32(a,uint32(d)+12)
if K!=0{d=K
goto h
}
goto d
i:s=1
g=q+s
h=l1+s
t=f
t:if t==0{goto u
}
u=int32(*_u8(a,uint32(h)))
i=int32(*_u8(a,uint32(g)))
v=1
if i==u{g=g+v
h=h+v
t=i
goto t
}
w=i
x=u
goto j
u:z=0
goto m
k:y=1
goto l
o:C=1
k=A+C
l=l2+C
D=j
v:if D==0{goto w
}
E=int32(*_u8(a,uint32(l)))
n=int32(*_u8(a,uint32(k)))
F=1
if n==E{k=k+F
l=l+F
D=n
goto v
}
G=n
H=E
goto p
w:J=0
goto s
q:I=1
goto r
a:return 0
e:X=int32(*_u8(a,uint32(o)))
if X!=0{N=o
goto f
}
goto b
goto b
}
func Fn14823(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bU,bV,bW,b,c,d,bX,e,aM,p,bY,bZ,aN,q,R,S int32
var aO,r,h,b0,T,b1,aP,aQ,b2,U,b3,aR,s,aS,aT,V int32
var b4,W,b5,aU,t,b6,b7,aV,b8,aW,X,u,aX,Y,b9,Z int32
var aa,ab,aY,aZ,v,i,ca,ac,cb,a0,a1,cc,ad,cd,a2,w int32
var a3,a4,ae,ce,af,cf,a5,x,cg,ch,ci,cj,f,y,ck,cl int32
var a6,z,ag,ah,a7,A,j,cm,ai,cn,a8,a9,co,aj,cp,ba int32
var B,bb,bc,ak,cq,al,cr,bd,C,cs,ct,be,cu,bf,am,D int32
var bg,an,cv,ao,ap,aq,bh,bi,E,k,cw,ar,cx,bj,bk,cy int32
var as,cz,bl,F,bm,bn,at,cA,au,cB,bo,G,cC,cD,cE,cF int32
var H,cG,cH,bp,I,av,aw,bq,J,l,cI,ax,cJ,br,bs,cK int32
var ay,cL,bt,K,bu,bv,az,cM,aA,cN,bw,L,cO,cP,bx,cQ int32
var by,aB,N,bz,aC,cR,aD,aE,aF,bA,bB,O,n,cS,aG,cT int32
var bC,bD,cU,aH,cV,bE,P,bF,bG,aI,cW,aJ,cX,bH,Q,cY int32
var cZ,c0,c1,bI,bJ,bK,c2,c3,c4,bL,bM,bN,c5,o,bO,g int32
var bP,bQ,bR,aK,bS,c6,c7,aL,bT,c8,c9 int32
var da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,do int64
bU=m.G0
bV=m.G4
if bU-bV<65536{goto l
}
bW=m.G0
m.G0=bW-32
if uint32(l2-l1)<300{goto a
}
b=l3+2584
c=l3+2540
d=l3+2496
bX= *_i32(a,uint32(l0)+4)
e=l1
aM=bX
m:if 195<uint32(aM){goto a
}
p=0
bY= *_i32(a,uint32(l4)+40)
*_i32(a,uint32(d)+40)=bY
da= *_i64(a,uint32(l4)+32)
*_i64(a,uint32(d)+32)=da
db= *_i64(a,uint32(l4)+24)
*_i64(a,uint32(d)+24)=db
dc= *_i64(a,uint32(l4)+16)
*_i64(a,uint32(d)+16)=dc
dd= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(d)+8)=dd
de= *_i64(a,uint32(l4))
*_i64(a,uint32(d))=de
if e!=0{goto n
}
o:b7= *_i32(a,uint32(l4)+36)
if b7==0{goto i
}
aV= *_i32(a,uint32(l4)+40)
if base.B2i32(uint32(e)<=uint32(aV))&base.B2i32(uint32(aV)<uint32(l2))==0{goto p
}
b8= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=b8-e
i:aW= *_i32(a,uint32(l4))
X=3
u=aW+e<<(uint(X)%32)
*_i32(a,uint32(d))=u
aX= *_i32(a,uint32(l4))
Y=aX+l2<<(uint(X)%32)
*_i32(a,uint32(d)+4)=Y
b9= *_i32(a,uint32(l4)+4)
if(b9-aX)>>(uint(X)%32)!=l2{goto q
}
r:ch= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=ch+e
ci= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=ci+e
cj= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=cj+e
f=int32(uint32(e+l2)>>1)
y=0
ck= *_i32(a,uint32(l4)+40)
*_i32(a,uint32(c)+40)=ck
df= *_i64(a,uint32(l4)+32)
*_i64(a,uint32(c)+32)=df
dg= *_i64(a,uint32(l4)+24)
*_i64(a,uint32(c)+24)=dg
dh= *_i64(a,uint32(l4)+16)
*_i64(a,uint32(c)+16)=dh
di= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(c)+8)=di
dj= *_i64(a,uint32(l4))
*_i64(a,uint32(c))=dj
if e!=0{goto s
}
t:ct= *_i32(a,uint32(l4)+36)
if ct==0{goto j
}
be= *_i32(a,uint32(l4)+40)
if base.B2i32(uint32(e)<=uint32(be))&base.B2i32(uint32(be)<uint32(f))==0{goto u
}
cu= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=cu-e
j:bf= *_i32(a,uint32(l4))
am=3
D=bf+e<<(uint(am)%32)
*_i32(a,uint32(c))=D
bg= *_i32(a,uint32(l4))
an=bg+f<<(uint(am)%32)
*_i32(a,uint32(c)+4)=an
cv= *_i32(a,uint32(l4)+4)
if(cv-bg)>>(uint(am)%32)!=f{goto v
}
w:cD= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=cD+e
cE= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=cE+e
cF= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=cF+e
H=0
cG= *_i32(a,uint32(l4)+40)
*_i32(a,uint32(b)+40)=cG
dk= *_i64(a,uint32(l4)+32)
*_i64(a,uint32(b)+32)=dk
dl= *_i64(a,uint32(l4)+24)
*_i64(a,uint32(b)+24)=dl
dm= *_i64(a,uint32(l4)+16)
*_i64(a,uint32(b)+16)=dm
dn= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(b)+8)=dn
do= *_i64(a,uint32(l4))
*_i64(a,uint32(b))=do
if f!=0{goto x
}
y:cP= *_i32(a,uint32(l4)+36)
if cP==0{goto k
}
bx= *_i32(a,uint32(l4)+40)
if base.B2i32(uint32(f)<=uint32(bx))&base.B2i32(uint32(bx)<uint32(l2))==0{goto z
}
cQ= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=cQ-f
k:by= *_i32(a,uint32(l4))
aB=3
N=by+f<<(uint(aB)%32)
*_i32(a,uint32(b))=N
bz= *_i32(a,uint32(l4))
aC=bz+l2<<(uint(aB)%32)
*_i32(a,uint32(b)+4)=aC
cR= *_i32(a,uint32(l4)+4)
if(cR-bz)>>(uint(aB)%32)!=l2{goto A
}
B:cZ= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=cZ+f
c0= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=c0+f
c1= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=c1+f
bI=Fn14833(m,d,l3)
a=m.M
bJ=Fn14833(m,c,l3)
a=m.M
bK=Fn14833(m,b,l3)
a=m.M
if 4294967176<uint32(bI){goto a
}
if 4294967176<uint32(bJ){goto a
}
if 4294967176<uint32(bK){goto a
}
if uint32(bI)<=uint32(bJ+bK){goto a
}
c2=m.G0
c3=m.G4
if c2-c3<65536{goto C
}
c4=m.G0
m.G0=c4-32
if uint32(f-e)<300{goto b
}
bL=l3+2584
bM=l3+2540
bN=l3+2496
c5= *_i32(a,uint32(l0)+4)
o=e
bO=c5
D:if 195<uint32(bO){goto b
}
Fn14818(m,bN,l4,o,f)
a=m.M
g=int32(uint32(o+f)>>1)
Fn14818(m,bM,l4,o,g)
a=m.M
Fn14818(m,bL,l4,g,f)
a=m.M
bP=Fn14833(m,bN,l3)
a=m.M
bQ=Fn14833(m,bM,l3)
a=m.M
bR=Fn14833(m,bL,l3)
a=m.M
if 4294967176<uint32(bP){goto b
}
if 4294967176<uint32(bQ){goto b
}
if 4294967176<uint32(bR){goto b
}
if uint32(bP)<=uint32(bQ+bR){goto b
}
Fn14823(m,l0,o,g,l3,l4)
a=m.M
aK= *_i32(a,uint32(l0)+4)
if 195<uint32(aK){goto b
}
bS=aK+1
*_i32(a,uint32(l0)+4)=bS
c6= *_i32(a,uint32(l0))
*_i32(a,uint32(c6+aK<<2))=g
if 299<uint32(f-g){o=g
bO=bS
goto D
}
b:c7=m.G0
m.G0=c7+32
aL= *_i32(a,uint32(l0)+4)
if 195<uint32(aL){goto a
}
bT=aL+1
*_i32(a,uint32(l0)+4)=bT
c8= *_i32(a,uint32(l0))
*_i32(a,uint32(c8+aL<<2))=f
if 299<uint32(l2-f){e=f
aM=bT
goto m
}
a:c9=m.G0
m.G0=c9+32
return
l:base.Wasm_trap_unreachable()
for{}
n:bZ= *_i32(a,uint32(l4))
aN=bZ+e<<3
q= *_i32(a,uint32(d))
if aN==q{goto E
}
R= *_i32(a,uint32(d)+40)
S=aN-q
if S!=8{goto F
}
aT=p
V=p
G:b4=int32(*_u16(a,uint32(q+V<<3)+4))
W=aT+b4
if V!=R{t=W
goto c
}
b5= *_i32(a,uint32(d)+36)
if b5==1{goto H
}
aU=W
I:t=aU
c:b6= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=b6+t
goto o
E:t=p
goto c
F:aO=p
r=q+12
h=0
J:b0=int32(*_u16(a,uint32(r-8)))
T=aO+b0
if h==R{goto K
}
aQ=T
L:b2=int32(*_u16(a,uint32(r)))
U=aQ+b2
if R==h+1{goto M
}
s=U
N:aS=h+2
if aS!=S>>3&-2{aO=s
r=r+16
h=aS
goto J
}
if S&8==0{t=s
goto c
}
aT=s
V=h+2
goto G
K:b1= *_i32(a,uint32(d)+36)
if b1==1{goto O
}
aP=T
P:aQ=aP
goto L
O:aP=T+65536
goto P
M:b3= *_i32(a,uint32(d)+36)
if b3==1{goto Q
}
aR=U
R:s=aR
goto N
Q:aR=U+65536
goto R
H:aU=W+65536
goto I
p: *_i32(a,uint32(d)+36)=0
goto i
q:if Y==u{goto S
}
Z= *_i32(a,uint32(d)+40)
aa=0
ab=Y-u
if ab!=8{goto T
}
a4=aa
ae=aa
U:ce=int32(*_u16(a,uint32(u+ae<<3)+4))
af=a4+ce
if ae!=Z{x=af
goto d
}
cf= *_i32(a,uint32(d)+36)
if cf==1{goto V
}
a5=af
W:x=a5
d:cg= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+12)=cg+x
goto r
S:x=0
goto d
T:aY=3
aZ=aa
v=e<<(uint(aY)%32)+aW+12
i=0
X:ca=int32(*_u16(a,uint32(v-8)))
ac=aZ+ca
if i==Z{goto Y
}
a1=ac
Z:cc=int32(*_u16(a,uint32(v)))
ad=a1+cc
if Z==i+1{goto aa
}
w=ad
ab:a3=i+2
if a3!=ab>>(uint(aY)%32)&-2{aZ=w
v=v+16
i=a3
goto X
}
if ab&8==0{x=w
goto d
}
a4=w
ae=i+2
goto U
Y:cb= *_i32(a,uint32(d)+36)
if cb==1{goto ac
}
a0=ac
ad:a1=a0
goto Z
ac:a0=ac+65536
goto ad
aa:cd= *_i32(a,uint32(d)+36)
if cd==1{goto ae
}
a2=ad
af:w=a2
goto ab
ae:a2=ad+65536
goto af
V:a5=af+65536
goto W
s:cl= *_i32(a,uint32(l4))
a6=cl+e<<3
z= *_i32(a,uint32(c))
if a6==z{goto ag
}
ag= *_i32(a,uint32(c)+40)
ah=a6-z
if ah!=8{goto ah
}
bc=y
ak=y
ai:cq=int32(*_u16(a,uint32(z+ak<<3)+4))
al=bc+cq
if ak!=ag{C=al
goto e
}
cr= *_i32(a,uint32(c)+36)
if cr==1{goto aj
}
bd=al
ak:C=bd
e:cs= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=cs+C
goto t
ag:C=y
goto e
ah:a7=y
A=z+12
j=0
al:cm=int32(*_u16(a,uint32(A-8)))
ai=a7+cm
if j==ag{goto am
}
a9=ai
an:co=int32(*_u16(a,uint32(A)))
aj=a9+co
if ag==j+1{goto ao
}
B=aj
ap:bb=j+2
if bb!=ah>>3&-2{a7=B
A=A+16
j=bb
goto al
}
if ah&8==0{C=B
goto e
}
bc=B
ak=j+2
goto ai
am:cn= *_i32(a,uint32(c)+36)
if cn==1{goto aq
}
a8=ai
ar:a9=a8
goto an
aq:a8=ai+65536
goto ar
ao:cp= *_i32(a,uint32(c)+36)
if cp==1{goto as
}
ba=aj
at:B=ba
goto ap
as:ba=aj+65536
goto at
aj:bd=al+65536
goto ak
u: *_i32(a,uint32(c)+36)=0
goto j
v:if an==D{goto au
}
ao= *_i32(a,uint32(c)+40)
ap=0
aq=an-D
if aq!=8{goto av
}
bn=ap
at=ap
aw:cA=int32(*_u16(a,uint32(D+at<<3)+4))
au=bn+cA
if at!=ao{G=au
goto f
}
cB= *_i32(a,uint32(c)+36)
if cB==1{goto ax
}
bo=au
ay:G=bo
f:cC= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+12)=cC+G
goto w
au:G=0
goto f
av:bh=3
bi=ap
E=e<<(uint(bh)%32)+bf+12
k=0
az:cw=int32(*_u16(a,uint32(E-8)))
ar=bi+cw
if k==ao{goto aA
}
bk=ar
aB:cy=int32(*_u16(a,uint32(E)))
as=bk+cy
if ao==k+1{goto aC
}
F=as
aD:bm=k+2
if bm!=aq>>(uint(bh)%32)&-2{bi=F
E=E+16
k=bm
goto az
}
if aq&8==0{G=F
goto f
}
bn=F
at=k+2
goto aw
aA:cx= *_i32(a,uint32(c)+36)
if cx==1{goto aE
}
bj=ar
aF:bk=bj
goto aB
aE:bj=ar+65536
goto aF
aC:cz= *_i32(a,uint32(c)+36)
if cz==1{goto aG
}
bl=as
aH:F=bl
goto aD
aG:bl=as+65536
goto aH
ax:bo=au+65536
goto ay
x:cH= *_i32(a,uint32(l4))
bp=cH+f<<3
I= *_i32(a,uint32(b))
if bp==I{goto aI
}
av= *_i32(a,uint32(b)+40)
aw=bp-I
if aw!=8{goto aJ
}
bv=H
az=H
aK:cM=int32(*_u16(a,uint32(I+az<<3)+4))
aA=bv+cM
if az!=av{L=aA
goto g
}
cN= *_i32(a,uint32(b)+36)
if cN==1{goto aL
}
bw=aA
aM:L=bw
g:cO= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cO+L
goto y
aI:L=H
goto g
aJ:bq=H
J=I+12
l=0
aN:cI=int32(*_u16(a,uint32(J-8)))
ax=bq+cI
if l==av{goto aO
}
bs=ax
aP:cK=int32(*_u16(a,uint32(J)))
ay=bs+cK
if av==l+1{goto aQ
}
K=ay
aR:bu=l+2
if bu!=aw>>3&-2{bq=K
J=J+16
l=bu
goto aN
}
if aw&8==0{L=K
goto g
}
bv=K
az=l+2
goto aK
aO:cJ= *_i32(a,uint32(b)+36)
if cJ==1{goto aS
}
br=ax
aT:bs=br
goto aP
aS:br=ax+65536
goto aT
aQ:cL= *_i32(a,uint32(b)+36)
if cL==1{goto aU
}
bt=ay
aV:K=bt
goto aR
aU:bt=ay+65536
goto aV
aL:bw=aA+65536
goto aM
z: *_i32(a,uint32(b)+36)=0
goto k
A:if aC==N{goto aW
}
aD= *_i32(a,uint32(b)+40)
aE=0
aF=aC-N
if aF!=8{goto aX
}
bG=aE
aI=aE
aY:cW=int32(*_u16(a,uint32(N+aI<<3)+4))
aJ=bG+cW
if aI!=aD{Q=aJ
goto h
}
cX= *_i32(a,uint32(b)+36)
if cX==1{goto aZ
}
bH=aJ
a0:Q=bH
h:cY= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+12)=cY+Q
goto B
aW:Q=0
goto h
aX:bA=3
bB=aE
O=f<<(uint(bA)%32)+by+12
n=0
a1:cS=int32(*_u16(a,uint32(O-8)))
aG=bB+cS
if n==aD{goto a2
}
bD=aG
a3:cU=int32(*_u16(a,uint32(O)))
aH=bD+cU
if aD==n+1{goto a4
}
P=aH
a5:bF=n+2
if bF!=aF>>(uint(bA)%32)&-2{bB=P
O=O+16
n=bF
goto a1
}
if aF&8==0{Q=P
goto h
}
bG=P
aI=n+2
goto aY
a2:cT= *_i32(a,uint32(b)+36)
if cT==1{goto a6
}
bC=aG
a7:bD=bC
goto a3
a6:bC=aG+65536
goto a7
a4:cV= *_i32(a,uint32(b)+36)
if cV==1{goto a8
}
bE=aH
a9:P=bE
goto a5
a8:bE=aH+65536
goto a9
aZ:bH=aJ+65536
goto a0
C:base.Wasm_trap_unreachable()
for{}
}
func Fn15051(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var h,i,j,b,k,l,n,o,p,q,r,s,c,d,t,e int32
var f,u,v,w,g,x,y,z,A int32
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
m.G0=j-32
b= *_i32(a,uint32(l1)+8)
if l5==0{goto f
}
if l0==b{goto b
}
n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(b)+4)
p=Fn37990(m,n,o)
a=m.M
if p!=0{goto c
}
b:q=1
*_u8(a,uint32(l1)+53)=uint8(q)
r= *_i32(a,uint32(l1)+4)
if l3!=r{goto a
}
s=1
*_u8(a,uint32(l1)+52)=uint8(s)
c= *_i32(a,uint32(l1)+16)
if c==0{goto g
}
if c==l2{goto h
}
v= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=v+1
d:w=1
*_u8(a,uint32(l1)+54)=uint8(w)
a:A=m.G0
m.G0=A+32
return
e:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(l0)+8)
x= *_i32(a,uint32(g))
y= *_i32(a,uint32(x)+20)
m.T0[y].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,g,l1,l2,l3,l4,l5)
a=m.M
z=m.ExcPending
if z!=0{goto i
}
goto a
f:k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(b)+4)
if k==l{goto b
}
goto c
g:d=1
*_i32(a,uint32(l1)+36)=d
*_i32(a,uint32(l1)+24)=l4
*_i32(a,uint32(l1)+16)=l2
if l4!=d{goto a
}
t= *_i32(a,uint32(l1)+48)
if t==1{goto d
}
goto a
h:e= *_i32(a,uint32(l1)+24)
if e==2{goto j
}
f=e
k:if f!=1{goto a
}
u= *_i32(a,uint32(l1)+48)
if u==1{goto d
}
goto a
j: *_i32(a,uint32(l1)+24)=l4
f=l4
goto k
i:return
}
func Fn15257(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,n,o,g,p,b,q,r,s,t,u,v,e,f,w,h int32
var x,y,i,z,A,j,k,B,l,C,D,E,d,F,G,H int32
var I int32
c=Fn15306(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c!=0{goto f
}
g:return 0
a:return 0
f: *_i32(a,uint32(c)+364)=1
o= *_i32(a,uint32(c)+360)
*_i32(a,uint32(c)+360)=o& -4097
g=Fn15547(m,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if g==0{goto c
}
b=Fn15296(m,g,l4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto c
}
r= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=r|64
if l2==0{d=b
goto b
}
if l3<=0{d=b
goto b
}
s= *_i32(a,uint32(b))
t=Fn15570(m,s,l3,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b))
e= *_i32(a,uint32(v)+16)
if e==0{goto d
}
if b==0{goto d
}
f= *_i32(a,uint32(e))
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=f
w= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+20)=f+w
d:if 0<=t{d=b
goto b
}
h= *_i32(a,uint32(b)+4)
if h!=0{goto h
}
i:i= *_i32(a,uint32(b)+48)
if i!=0{goto j
}
k:j= *_i32(a,uint32(b)+40)
if j==0{goto e
}
k= *_i32(a,uint32(b)+12)
if k==0{goto e
}
m.T0[j].(func(*base.Module,int32))(m,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e:l= *_i32(a,uint32(b))
if l!=0{goto l
}
m:D= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[D].(func(*base.Module,int32))(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c:d=0
b:if d!=0{goto n
}
o:Fn15304(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto g
h:x= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[x].(func(*base.Module,int32))(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto i
j:z= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[z].(func(*base.Module,int32))(m,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto k
l:Fn15548(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto m
n:F=Fn15192(m,c,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if 0<=F{goto p
}
Fn15292(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto o
p:return c
}
func Fn15280(m*base.Module,l0 int32)int32{b:=m.M
var f,r,g,c,e,s,t,u,l,v,w,x,y,n,o,p int32
var a,z,q,h,A,i,B,j,k,C,D,E,d int32
f=0
r=m.G0
g=r-16
m.G0=g
c= *(*int32)(unsafe.Add(b,uint32(l0)+36))
e= *(*int32)(unsafe.Add(b,uint32(c)))
if e==f{d=f
goto b
}
s=int32(*(*uint8)(unsafe.Add(b,uint32(c)+52)))
if s&64!=0{d=f
goto b
}
t=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+362)))
u= *(*int32)(unsafe.Add(b,uint32(c)+12))
l= *(*int32)(unsafe.Add(b,uint32(c)+16))
v= *(*int32)(unsafe.Add(b,uint32(c)+20))
w= *(*int32)(unsafe.Add(b,uint32(e)+12))
if w==0{goto f
}
g:y= *(*int32)(unsafe.Add(b,uint32(e)+28))
if y!=0{goto h
}
n=l-u
if t&8!=0{goto i
}
o=10000000
j:if uint32(o)<uint32(n){goto k
}
if 249<uint32(v-l){d=f
goto b
}
i=Fn15571(m,e,250)
b=m.M
B=m.ExcPending
if B!=0{goto c
}
j= *(*int32)(unsafe.Add(b,uint32(e)+16))
if j==0{goto d
}
if c==0{goto d
}
k= *(*int32)(unsafe.Add(b,uint32(j)))
*(*int32)(unsafe.Add(b,uint32(c)+12))=k
*(*int32)(unsafe.Add(b,uint32(c)+16))=n+k
C= *(*int32)(unsafe.Add(b,uint32(j)+8))
*(*int32)(unsafe.Add(b,uint32(c)+20))=k+C
d:if 0<=i{d=i
goto b
}
D= *(*int32)(unsafe.Add(b,uint32(e)+28))
Fn15274(m,l0,D)
b=m.M
E=m.ExcPending
if E!=0{goto c
}
d=i
b:m.G0=g+16
return d
f:x= *(*int32)(unsafe.Add(b,uint32(e)+4))
if x==0{d=f
goto b
}
goto g
h:d= -1
goto b
i:o=1000000000
goto j
k:switch int32(113){case 0:goto l
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto m
case 3:goto n
case 4:goto o
case 5:p=8883099
goto p
case 6:goto q
case 7:goto r
case 8:goto s
case 17:goto t
case 18:goto u
case 19:goto v
case 20:goto w
case 22:goto x
case 23:goto y
case 24:goto z
case 31:goto A
case 32:goto B
case 33:goto C
case 35,36:goto D
case 37:goto E
case 38:goto F
case 42:goto G
case 43:goto H
case 45:goto I
case 47:goto J
case 48:goto K
case 49:goto L
case 50:goto M
case 51:goto N
case 53:goto O
case 54:goto P
case 55:goto Q
case 56:goto R
case 58:goto S
case 59:goto T
case 60:goto U
case 61:goto V
case 63:goto W
case 66:goto X
case 68:goto Y
case 69:goto Z
case 70:goto aa
case 72:goto ab
case 73:goto ac
case 74:goto ad
case 77:goto ae
case 78:goto af
case 79:goto ag
case 80:goto ah
case 81:goto ai
case 82:goto aj
case 83:goto ak
case 84:goto al
case 85:goto am
case 87:goto an
case 88:goto ao
case 91:goto ap
case 94:goto aq
case 95:goto ar
case 109:goto as
case 113:goto at
case 114:goto e
case 115:goto au
case 116:goto av
case 117:goto aw
default:}
switch int32(-1386){case 0:goto ax
case 1:goto ay
case 2:goto az
case 3:goto aA
case 4:goto aB
case 5:goto aC
case 6:goto aD
case 7:goto aE
case 8:goto aF
case 9:goto aG
case 10:goto aH
case 11:goto aI
case 12:goto aJ
case 13:goto aK
case 14:goto aL
case 15:goto e
case 16:goto aM
case 17:goto aN
case 18:goto aO
case 19:goto aP
case 20:goto aQ
case 21:goto aR
case 22:goto aS
case 23:goto aT
case 24:goto aU
case 25:goto aV
case 26:goto aW
case 27:goto aX
case 28:goto aY
case 29:goto aZ
case 30:goto a0
case 31:goto a1
case 32:goto a2
case 33:goto a3
case 34:goto a4
case 35:goto a5
case 36:goto a6
case 37:goto a7
case 38:goto a8
case 39:goto a9
case 40:goto ba
case 41:goto bb
case 42:goto bc
case 43:goto bd
case 44:goto be
case 45:goto bf
case 46:goto bg
case 47:goto bh
case 48:goto bi
case 49:goto bj
case 50:goto bk
case 51:goto bl
case 52:goto bm
case 53:goto bn
case 54:goto bo
case 55:goto bp
case 56:goto bq
case 57:goto br
default:}
m:p=8965022
p:a=p
a:z= *(*int32)(unsafe.Add(b,uint32(l0)+32))
*(*int32)(unsafe.Add(b,uint32(g)+4))=9776947
*(*int32)(unsafe.Add(b,uint32(g)))=a
if z!=0{goto bs
}
q=1
bt:h=0
Fn15275(m,l0,q,114,3,9776947,h,h,h,9740193,g)
b=m.M
A=m.ExcPending
if A!=0{goto c
}
d= -1
goto b
br:a=8787806
goto a
bq:a=8409473
goto a
bp:a=8901728
goto a
bo:a=8901802
goto a
bn:a=8806164
goto a
bm:a=9045684
goto a
bl:a=9039155
goto a
bk:a=8512433
goto a
bj:a=8647886
goto a
bi:a=8794115
goto a
bh:a=8452425
goto a
bg:a=8647964
goto a
bf:a=8647644
goto a
be:a=8645848
goto a
bd:a=8396465
goto a
bc:a=8807967
goto a
bb:a=8453898
goto a
ba:a=8546509
goto a
a9:a=8808976
goto a
a8:a=8778283
goto a
a7:a=8959337
goto a
a6:a=8925436
goto a
a5:a=9027454
goto a
a4:a=8545182
goto a
a3:a=8730351
goto a
a2:a=9032687
goto a
a1:a=8394202
goto a
a0:a=8400999
goto a
aZ:a=9035292
goto a
aY:a=8992767
goto a
aX:a=8994910
goto a
aW:a=8954023
goto a
aV:a=8645244
goto a
aU:a=8400506
goto a
aT:a=8992791
goto a
aS:a=8778210
goto a
aR:a=8842196
goto a
aQ:a=8825046
goto a
aP:a=8572677
goto a
aO:a=8592207
goto a
aN:a=8401125
goto a
aM:a=8644837
goto a
aL:a=8796114
goto a
aK:a=8544986
goto a
aJ:a=8959873
goto a
aI:a=8545393
goto a
aH:a=8533453
goto a
aG:a=8646801
goto a
aF:a=9074315
goto a
aE:a=8586881
goto a
aD:a=9065352
goto a
aC:a=8398486
goto a
aB:a=8965354
goto a
aA:a=8638062
goto a
az:a=8953029
goto a
ay:a=9067831
goto a
ax:a=8649245
goto a
s:a=8661031
goto a
A:a=8857146
goto a
av:a=8396496
goto a
au:a=8597662
goto a
e:a=8487519
goto a
at:a=9074777
goto a
ah:a=8856671
goto a
as:a=8842295
goto a
ar:a=8741849
goto a
am:a=8807405
goto a
al:a=9076110
goto a
o:a=8488001
goto a
n:a=8394469
goto a
ae:a=9572346
goto a
af:a=8938641
goto a
B:a=9599145
goto a
C:a=9581444
goto a
ad:a=9576886
goto a
ac:a=9002826
goto a
U:a=9039574
goto a
x:a=9577189
goto a
ai:a=8926623
goto a
R:a=9038780
goto a
Q:a=9051539
goto a
S:a=9048598
goto a
aq:a=9038396
goto a
T:a=8507841
goto a
aw:a=8507981
goto a
aj:a=9038705
goto a
ab:a=9576873
goto a
w:a=8507920
goto a
P:a=9038859
goto a
O:a=9038897
goto a
Y:a=9038742
goto a
N:a=9038819
goto a
M:a=8730860
goto a
X:a=8730820
goto a
L:a=8730778
goto a
ap:a=9023870
goto a
ak:a=9051353
goto a
K:a=8731552
goto a
J:a=8913724
goto a
W:a=8939402
goto a
I:a=8937370
goto a
ag:a=9525911
goto a
aa:a=8845089
goto a
Z:a=8845402
goto a
V:a=8482982
goto a
H:a=9038962
goto a
G:a=9038932
goto a
E:a=8580054
goto a
F:a=9039038
goto a
an:a=8507878
goto a
D:a=9039009
goto a
ao:a=8690002
goto a
z:a=9577214
goto a
y:a=8938179
goto a
v:a=8836639
goto a
u:a=8836601
goto a
t:a=8487946
goto a
l:a=8647430
goto a
r:a=8884539
goto a
q:a=8883134
goto a
bs:q=5
goto bt
c:return 0
}
func Fn15357(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,k,l,b,n,e,o,f,p,g,q,r,s,t int32
var u,v,d,w int32
var c int64
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
m.G0=j-32
if l0!=0{goto f
}
g:l= *(*int32)(unsafe.Add(a,_consts[129]))
b=m.T0[l].(func(*base.Module,int32)int32)(m,64)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto b
}
c=0
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=14
if l1!=0{goto h
}
i:if l2!=0{goto j
}
k:if l3!=0{goto l
}
m:if l0!=0{goto n
}
o: *_i32(a,uint32(b)+32)=l0
r= *(*int32)(unsafe.Add(a,_consts[130]))
if r==0{goto p
}
s= *(*int32)(unsafe.Add(a,_consts[131]))
if s==0{goto q
}
t= *(*int32)(unsafe.Add(a,_consts[131]))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=b
c:w=m.G0
m.G0=w+32
return d
e:base.Wasm_trap_unreachable()
for{}
b:d=0
goto c
f:k= *_i32(a,uint32(l0)+48)
if k!=0{goto b
}
goto g
a:return 0
d:Fn15358(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
h:e=Fn15578(m,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+8)=e
if e==0{goto d
}
goto i
j:f=Fn15578(m,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+52)=f
if f==0{goto d
}
goto k
l:g=Fn15578(m,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+56)=g
if g==0{goto d
}
goto m
n: *_i32(a,uint32(l0)+48)=b
goto o
p:d=b
goto c
q:d=b
goto c
}
func Fn15590(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,k,l,n,o,p,q,c,r,s,e,t,u,i,f,j int32
var v,d,w,x,y,z,g,b,A int32
h=0
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
if l1==0{goto e
}
if l2==0{goto f
}
if l2<0{goto g
}
if l0==0{goto h
}
e=Fn37997(m,l0)
a=m.M
if l2^2147483647<e{goto i
}
i=0
if i<e{goto j
}
f=i
k:j=f+l2
v= *(*int32)(unsafe.Add(a,_consts[132]))
d=m.T0[v].(func(*base.Module,int32,int32)int32)(m,l0,j+1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if d==0{goto l
}
if l2!=0{goto m
}
n:z=0
*_u8(a,uint32(d+j))=uint8(z)
g=d
c:b=g
a:A=m.G0
m.G0=A+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:b=l0
goto a
f:b=l0
goto a
g:if l0==0{g=h
goto c
}
o= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[o].(func(*base.Module,int32))(m,l0)
a=m.M
p=m.ExcPending
if p==0{b=0
goto a
}
b:return 0
h:q= *(*int32)(unsafe.Add(a,_consts[129]))
c=m.T0[q].(func(*base.Module,int32)int32)(m,l2+1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if c==0{g=h
goto c
}
if l2!=0{goto o
}
p:s=0
*_u8(a,uint32(c+l2))=uint8(s)
b=c
goto a
o:base.MemoryCopy(m,c,l1,l2)
goto p
i:t= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=0
goto a
j:f=e
goto k
l:x= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[x].(func(*base.Module,int32))(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
b=0
goto a
m:base.MemoryCopy(m,d+f,l1,l2)
goto n
}
func Fn15858(m*base.Module,l0 int32)int32{a:=m.M
var R,S,l,z,n,o,A,T,B,e,C,p,D,q,r,E int32
var U,F,f,V,G,W,s,H,t,u,I,X,J,g,Y,v int32
var K,w,x,L,Z,N,h,b,aa,ab,O,ac,P,y,i,ad int32
var c,ae,af,Q,ag,j,k,ah,ai,d int32
R= *_i32(a,uint32(l0)+36)
if R==0{goto a
}
S= *_i32(a,uint32(l0)+4)
if S!=1{goto a
}
l= *_i32(a,uint32(l0)+8)
z=9147760
if l==z{goto i
}
if l==0{goto j
}
n=l
o=z
k:A=int32(*_u8(a,uint32(n)))
T=int32(*_u8(a,uint32(o)))
if A!=T{goto l
}
B=1
if A!=0{n=n+B
o=o+B
goto k
}
e=1
e:C= *_i32(a,uint32(l0)+36)
if e!=0{goto m
}
G=C
n:if G==0{goto a
}
W= *_i32(a,uint32(l0)+4)
if W!=1{goto a
}
s= *_i32(a,uint32(l0)+8)
H=8884994
if s==H{goto o
}
if s==0{goto p
}
t=s
u=H
q:I=int32(*_u8(a,uint32(t)))
X=int32(*_u8(a,uint32(u)))
if I!=X{goto r
}
J=1
if I!=0{t=t+J
u=u+J
goto q
}
g=1
f:if g==0{goto a
}
Y= *_i32(a,uint32(l0)+36)
v= *_i32(a,uint32(Y)+8)
K=9433137
if v==K{goto s
}
if v==0{goto t
}
w=v
x=K
u:L=int32(*_u8(a,uint32(w)))
Z=int32(*_u8(a,uint32(x)))
if L!=Z{goto v
}
N=1
if L!=0{w=w+N
x=x+N
goto u
}
h=1
g:if h==0{goto a
}
w:b=Fn15438(m,l0,8405142)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if b==0{goto a
}
ab=int32(*_u8(a,uint32(b)))
if ab==0{goto x
}
O=Fn15466(m,b,9335531)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if O!=0{j=O
k=b
goto c
}
d=b
d:return d
c:ah= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[ah].(func(*base.Module,int32))(m,k)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
d=j
goto d
a:P=l0
y:y=0
i= *_i32(a,uint32(P)+20)
if i==y{d=y
goto d
}
ad= *_i32(a,uint32(i)+4)
if ad!=1{d=y
goto d
}
c=Fn15438(m,i,8405142)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if c==0{P=i
goto y
}
af=int32(*_u8(a,uint32(c)))
if af==0{goto z
}
Q=Fn15466(m,c,9335531)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if Q==0{d=c
goto d
}
j=Q
k=c
goto c
i:e=1
goto e
j:e=0
goto e
l:e=0
goto e
m:p= *_i32(a,uint32(C)+8)
D=9433137
if p==D{goto A
}
if p==0{goto B
}
q=p
r=D
C:E=int32(*_u8(a,uint32(q)))
U=int32(*_u8(a,uint32(r)))
if E!=U{goto D
}
F=1
if E!=0{q=q+F
r=r+F
goto C
}
f=1
h:if f!=0{goto w
}
V= *_i32(a,uint32(l0)+36)
G=V
goto n
A:f=1
goto h
B:f=0
goto h
D:f=0
goto h
o:g=1
goto f
p:g=0
goto f
r:g=0
goto f
s:h=1
goto g
t:h=0
goto g
v:h=0
goto g
b:return 0
x:j=0
k=b
goto c
z:j=0
k=c
goto c
}
func Fn15957(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,al,am,J,o,p,K,an,L,e,q,N,r,s,O,ao int32
var P,f,Q,t,u,R,ap,S,g,v,T,w,x,U,aq,V int32
var h,W,y,z,X,ar,Y,i,A,Z,B,C,aa,as,ab,j int32
var ac,D,E,ad,at,ae,k,c,af,F,G,ag,au,ah,l,ai int32
var H,I,aj,av,ak,n,d,aw,ax int32
b=Fn16037(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto l
}
if b==0{goto m
}
*_i32(a,uint32(b)+44)=1
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+12)=l3
if l4==0{goto a
}
J=8796988
if l3==J{goto n
}
if l3==0{goto o
}
o=l3
p=J
p:K=int32(*_u8(a,uint32(o)))
an=int32(*_u8(a,uint32(p)))
if K!=an{goto q
}
L=1
if K!=0{o=o+L
p=p+L
goto p
}
e=1
c:if e!=0{goto r
}
Q=8922776
if l3==Q{goto s
}
if l3==0{goto t
}
t=l3
u=Q
u:R=int32(*_u8(a,uint32(t)))
ap=int32(*_u8(a,uint32(u)))
if R!=ap{goto v
}
S=1
if R!=0{t=t+S
u=u+S
goto u
}
g=1
d:if g!=0{goto w
}
W=8734739
if l3==W{goto x
}
if l3==0{goto y
}
y=l3
z=W
z:X=int32(*_u8(a,uint32(y)))
ar=int32(*_u8(a,uint32(z)))
if X!=ar{goto A
}
Y=1
if X!=0{y=y+Y
z=z+Y
goto z
}
i=1
e:if i!=0{goto B
}
ac=8734754
if l3==ac{goto C
}
if l3==0{goto D
}
D=l3
E=ac
E:ad=int32(*_u8(a,uint32(D)))
at=int32(*_u8(a,uint32(E)))
if ad!=at{goto F
}
ae=1
if ad!=0{D=D+ae
E=E+ae
goto E
}
k=1
f:c= *_i32(a,uint32(b)+16)
if k!=0{goto G
}
ai=9437078
if c==ai{goto H
}
if c==0{goto I
}
H=c
I=ai
J:aj=int32(*_u8(a,uint32(H)))
av=int32(*_u8(a,uint32(I)))
if aj!=av{goto K
}
ak=1
if aj!=0{H=H+ak
I=I+ak
goto J
}
n=1
g:if n==0{goto a
}
d=5
b: *_i32(a,uint32(b)+48)=d
a: *_i32(a,uint32(b)+20)=l5
aw= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=aw|2
ax= *_i32(a,uint32(b)+48)
if ax!=0{goto L
}
M:return 0
l:return 0
m:Fn15891(m,l0,8888518,9554891)
a=m.M
am=m.ExcPending
if am!=0{goto l
}
return-1
n:e=1
goto c
o:e=0
goto c
q:e=0
goto c
r:q= *_i32(a,uint32(b)+16)
N=8991167
if q==N{goto N
}
if q==0{goto O
}
r=q
s=N
P:O=int32(*_u8(a,uint32(r)))
ao=int32(*_u8(a,uint32(s)))
if O!=ao{goto Q
}
P=1
if O!=0{r=r+P
s=s+P
goto P
}
f=1
h:if f==0{goto a
}
d=2
goto b
N:f=1
goto h
O:f=0
goto h
Q:f=0
goto h
s:g=1
goto d
t:g=0
goto d
v:g=0
goto d
w:v= *_i32(a,uint32(b)+16)
T=8991167
if v==T{goto R
}
if v==0{goto S
}
w=v
x=T
T:U=int32(*_u8(a,uint32(w)))
aq=int32(*_u8(a,uint32(x)))
if U!=aq{goto U
}
V=1
if U!=0{w=w+V
x=x+V
goto T
}
h=1
i:if h==0{goto a
}
d=1
goto b
R:h=1
goto i
S:h=0
goto i
U:h=0
goto i
x:i=1
goto e
y:i=0
goto e
A:i=0
goto e
B:A= *_i32(a,uint32(b)+16)
Z=8991167
if A==Z{goto V
}
if A==0{goto W
}
B=A
C=Z
X:aa=int32(*_u8(a,uint32(B)))
as=int32(*_u8(a,uint32(C)))
if aa!=as{goto Y
}
ab=1
if aa!=0{B=B+ab
C=C+ab
goto X
}
j=1
j:if j==0{goto a
}
d=3
goto b
V:j=1
goto j
W:j=0
goto j
Y:j=0
goto j
C:k=1
goto f
D:k=0
goto f
F:k=0
goto f
G:af=8991167
if c==af{goto Z
}
if c==0{goto aa
}
F=c
G=af
ab:ag=int32(*_u8(a,uint32(F)))
au=int32(*_u8(a,uint32(G)))
if ag!=au{goto ac
}
ah=1
if ag!=0{F=F+ah
G=G+ah
goto ab
}
l=1
k:if l==0{goto a
}
d=4
goto b
Z:l=1
goto k
aa:l=0
goto k
ac:l=0
goto k
H:n=1
goto g
I:n=0
goto g
K:n=0
goto g
L: *_i32(a,uint32(b)+44)=17
goto M
}
func Fn16251(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,q,d,r,s,b,t,u,v,w,x,h,y,e,i,z int32
var f,j,A,k,l,B,C,n,D,E,o,F,G,p,H,I int32
var J,g int32
c=0
q=m.G0
d=q-16
m.G0=d
if l1==c{g=c
goto b
}
Fn15344(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn15149(m,l1+136)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=Fn16181(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b==0{g=c
goto b
}
Fn16248(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+8)
if v!=0{e=c
goto c
}
w= *_i32(a,uint32(b)+20)
if w!=1{goto e
}
*_i64(a,uint32(b)+16)=0
h= *_i32(a,uint32(b)+28)
y= *_i32(a,uint32(h))
*_i32(a,uint32(h))=0
e=y
c:i= *_i32(a,uint32(b)+28)
if i!=0{goto f
}
g:p= *_i32(a,uint32(b)+32)
if p!=0{goto h
}
d:I= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[I].(func(*base.Module,int32))(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g=e
b:m.G0=d+16
return g
a:return 0
e: *_i32(a,uint32(d))=8648501
Fn16140(m,b,23,9742251,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=c
goto c
f:z= *_i32(a,uint32(b)+20)
if 0<z{goto i
}
o=i
j:F= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[F].(func(*base.Module,int32))(m,o)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto g
i:f=0
j=c
k:A= *_i32(a,uint32(b)+28)
k= *_i32(a,uint32(A+f))
l= *_i32(a,uint32(b)+12)
if l!=0{goto l
}
Fn16142(m,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
m:n=j+1
D= *_i32(a,uint32(b)+20)
if n<D{f=f+4
j=n
goto k
}
E= *_i32(a,uint32(b)+28)
o=E
goto j
l:Fn16146(m,l,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto m
h:Fn16141(m,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
goto d
}
func Fn16271(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,e,u,j,v,w,g,x,f,y,k,z,h,n,o int32
var A,d,B,C,D,p,q,r,s,E,l,t,c int32
b=0
if l0==b{c=b
goto a
}
i= *_i32(a,uint32(l0)+12)
if i==0{c=b
goto a
}
if l1==0{goto c
}
f=l1
d:y= *_i32(a,uint32(f)+4)
switch y-9{case 0,9:c=b
goto a
default:}
k= *_i32(a,uint32(f)+28)
if k!=0{goto e
}
o=f
f:A= *_i32(a,uint32(o)+20)
d=A
g:if d==0{c=b
goto a
}
B= *_i32(a,uint32(i))
C= *_i32(a,uint32(B)+12)
if d==C{c=b
goto a
}
D= *_i32(a,uint32(l0)+40)
if D!=d{goto h
}
p= *_i32(a,uint32(d)+20)
*_i32(a,uint32(l0)+40)=p
q= *_i32(a,uint32(d)+28)
if q==0{d=p
goto g
}
r=d
s=q
i:E= *_i32(a,uint32(r)+4)
if E==9{c=b
goto a
}
l=s
j:t= *_i32(a,uint32(l)+16)
if t!=0{l=t
goto j
}
c=l
a:return c
c:e= *_i32(a,uint32(i)+4)
if e==0{c=b
goto a
}
u= *_i32(a,uint32(e)+4)
switch u-2{case 0:goto k
default:g=e
case 16:goto l
}
b:x= *_i32(a,uint32(g)+20)
*_i32(a,uint32(l0)+40)=x
f=g
goto d
k:w= *_i32(a,uint32(e)+20)
g=w
goto b
l:j= *_i32(a,uint32(e))
if j==0{c=b
goto a
}
v= *_i32(a,uint32(j)+4)
if v!=18{g=j
goto b
}
c=b
goto a
e:z= *_i32(a,uint32(k)+4)
if z==14{goto m
}
h=f
n:n= *_i32(a,uint32(h)+28)
if n!=0{r=h
s=n
goto i
}
o=h
goto f
m:h=k
goto n
h:return d
}
func Fn16278(m*base.Module,l0 int32)int32{a:=m.M
var d,o,p,q,r,i,e,s,j,t,u,k,f,v,w,b int32
var x,y,g,z,l,A,n,B,C,D,E,F,G,H,I,J int32
var c,h,K int32
d=0
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
m.G0=q-32
if l0==0{c=d
goto b
}
r= *_i32(a,uint32(l0))
if r!=0{c=d
goto b
}
i=l0+2708
e=Fn18826(m,8,9135660,24)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if e==0{f=0
goto c
}
*_i32(a,uint32(i)+68)=e
j=Fn16306(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(e)+4)=j
if j!=0{f=1
goto c
}
Fn18829(m,e,9135660,32)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
k=0
*_i32(a,uint32(i)+68)=k
f=k
c:if f==0{c=d
goto b
}
v=Fn16322(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{c=d
goto b
}
b=Fn18827(m,384,9134311,79)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b==0{goto f
}
g=Fn16306(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+272)=g
l=Fn16306(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+276)=l
if l!=0{goto g
}
n=0
h:if n==0{goto i
}
*_i32(a,uint32(l0)+940)=b
G= *_i32(a,uint32(l0)+12)
H= *_i32(a,uint32(G)+32)
I=m.T0[H].(func(*base.Module,int32)int32)(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=base.B2i32(I!=0)
b:h=c
d:K=m.G0
m.G0=K+32
return h
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:Fn16323(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=0
goto d
g:n=g
goto h
i:Fn16307(m,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+276)
Fn16307(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18829(m,b,9134311,90)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn16323(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h=0
goto d
}
func Fn16738(m*base.Module,l0 int32)int32{a:=m.M
var c,j,d,k,l,e,f,g,n,o,p,h,i,q,r,s int32
var t,u,v,w,x,y,z,b int32
c=0
j= *_i32(a,uint32(l0)+20)
if j==1{goto d
}
i= *_i32(a,uint32(l0)+2432)
q= *_i32(a,uint32(l0)+2428)
if uint32(i)<uint32(q){b=c
goto a
}
r= *_i32(a,uint32(l0)+2436)
if i!=r{b=c
goto a
}
s= *_i32(a,uint32(l0)+1008)
if s!=0{b=c
goto a
}
t= *_i32(a,uint32(l0)+2440)
if t==241{b=c
goto a
}
u=int32(*_u8(a,uint32(l0)+48))
if u&2!=0{goto e
}
c:y= *_i32(a,uint32(l0)+992)
Fn18829(m,y,9125522,284)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i64(a,uint32(l0)+2444)=0
*_i32(a,uint32(l0)+992)=0
f:b=1
a:return b
d:d= *_i32(a,uint32(l0)+988)
k= *_i32(a,uint32(l0)+984)
if uint32(k)<uint32(d){goto g
}
if d==0{goto h
}
i:e=d*28+l0+32
f=d
j:g=e+20
n= *_i32(a,uint32(g))
if n!=0{goto k
}
o= *_i32(a,uint32(e))
Fn18829(m,o,9125522,136)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
l: *_i32(a,uint32(e))=0
h=f-1
if h!=0{e=e-28
f=h
goto j
}
h: *_i32(a,uint32(l0)+988)=0
goto f
g:if d!=1{b=c
goto a
}
l= *_i32(a,uint32(l0)+76)
if l==0{goto i
}
b=c
goto a
k: *_i32(a,uint32(g))=0
goto l
b:return 0
e:v= *_i32(a,uint32(l0)+992)
w= *_i32(a,uint32(l0)+1000)
Fn18832(m,v,w)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto c
goto c
}
func Fn16818(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,l,n,b,o,p,f,q,r,s,t,g,u,h,v int32
var w,x,y,z,i,A,j,B,C,D,E,c,F,d int32
e= *_i32(a,uint32(l0)+2092)
k= *_i32(a,uint32(l0)+2284)
if k==0{b=e
goto b
}
l= *_i32(a,uint32(l0)+2424)
if l!=0{b=e
goto b
}
n= *_i32(a,uint32(l0)+2292)
b=n
b:if b==0{goto d
}
r= *_i32(a,uint32(l1)+8)
if r!=0{goto e
}
h=1
v= *_i32(a,uint32(l0)+952)
if v!=0{d=h
goto c
}
w= *_i32(a,uint32(l0)+1896)
x= *_i32(a,uint32(w)+736)
if x!=0{goto f
}
j=Fn18840(m,b,9121362,1704)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(C)+736)=j
if j!=0{d=h
goto c
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9121362,1706,8935622)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=0
Fn16899(m,l0,80,786691,c,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=c
c:return d
d:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9121362,1692,8935622)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn16899(m,l0,80,786691,f,f)
a=m.M
q=m.ExcPending
if q==0{return 0
}
a:return 0
e:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9121362,1696,8935622)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
Fn16899(m,l0,50,110,g,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
f:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9121362,1701,8935622)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=0
Fn16899(m,l0,80,786691,i,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
}
func Fn17011(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,d,j,k,l,b,n,o,p,g,q,h,e,r,s,t int32
var f,u,v,w,x,y,z,A,B,C,D,c int32
_,_,_=s,z,B
i=m.G0
d=i-80
m.G0=d
if l1!=0{goto c
}
d:k=Fn17210(m,l0,9260975,4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=k
b:m.G0=d+80
return c
e:b=Fn19064(m,d,80,l1,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if 80<=b{goto f
}
if 0<b{goto g
}
f=Fn17210(m,l0,9357732,9)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if f<=0{c=f
goto b
}
v= *_i32(a,uint32(l1)+16)
w= *_i32(a,uint32(l1)+12)
x=Fn17194(m,l0,v,w,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x+f
goto b
c:j= *_i32(a,uint32(l1)+16)
if j!=0{goto e
}
goto d
a:return 0
h:z=Fn19064(m,e,h,l1,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn17210(m,l0,e,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn18829(m,e,9122547,214)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=b
goto b
f:if b==2147483647{goto i
}
h=b+1
e=Fn18826(m,h,9122547,202)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if e!=0{goto h
}
c= -1
goto b
i:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9122547,199,9197211)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=0
Fn17930(m,13,231,g,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c= -1
goto b
g:s=Fn17210(m,l0,d,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=b
goto b
}
func Fn17168(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var j,e,k,l int64
var q,b,d,n,f,r,o,s,t,g,u,p,v,w,h,x int32
var y,z,i,A,c int32
j=0
q=m.G0
b=q-32
m.G0=b
*_i32(a,uint32(b)+28)=l1
*_i64(a,uint32(b)+16)=j
d=0
*_i32(a,uint32(b)+12)=d
n= *_i32(a,uint32(l0))
if n==d{goto e
}
o=n
f:if l2!=0{goto g
}
l=j
h: *_i64(a,uint32(o))=l
c=1
b:m.G0=b+32
return c
e:f=Fn18827(m,8,9135051,31)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0))=f
if f==0{c=d
goto b
}
o=f
goto f
a:return 0
g:s=Fn17007(m,b+16,b+12,b+28,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto i
}
g= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(l5)+20)
p=u&2
if p!=0{goto d
}
if g==0{goto d
}
Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9135051,95,8821497)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=0
Fn17930(m,13,226,h,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=h
goto b
i:c=d
goto b
d:e= *_i64(a,uint32(b)+16)
if p==0{goto c
}
if g!=0{goto c
}
if 0<=e{goto c
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9135051,100,8821497)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=0
Fn17930(m,13,223,i,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=i
goto b
c:if g!=0{goto j
}
k=e
k:l=k
goto h
j:k=0-e
goto k
}
func Fn17311(m*base.Module,l0 int32)int32{a:=m.M
var l,b,n,d,o,e,c,p,q,r,f,g,s,t,u,h int32
var v,i,j,w,x,y,z,A,k int32
if l0==0{goto b
}
l= *_i32(a,uint32(l0)+16)
b=Fn18827(m,20,9133880,246)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+16)=l&8|1
if l0==b{k=b
goto d
}
d=4
o=int32(*_u8(a,uint32(l0)+16))
if o&d!=0{goto e
}
e=d
f:c= *_i32(a,uint32(l0+e))
p= *_i32(a,uint32(b)+8)
if p<c{goto g
}
h:f= *_i32(a,uint32(l0)+4)
if 0<f{goto i
}
h=f
j: *_i32(a,uint32(b)+4)=h
v= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=v
return b
d:return k
b:k=0
goto d
a:return 0
k:i= *_i32(a,uint32(b)+16)
if i&2!=0{goto c
}
j= *_i32(a,uint32(b))
if i&8!=0{goto l
}
Fn18829(m,j,9133880,209)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z=int32(*_u8(a,uint32(b)+16))
if z&1==0{goto b
}
Fn18829(m,b,9133880,231)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
e:e=8
goto f
g:q=Fn17310(m,b,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto k
}
goto h
i:g=c<<2
if g!=0{goto m
}
n:u= *_i32(a,uint32(l0)+4)
h=u
goto j
m:s= *_i32(a,uint32(b))
t= *_i32(a,uint32(l0))
base.MemoryCopy(m,s,t,g)
goto n
l:w= *_i32(a,uint32(b)+8)
Fn18836(m,j,w<<2,9133880,205)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
goto c
}
func Fn17613(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var t,u,v,f,d,h,b,i,w,c,x,j,y,z,A,k int32
var l,e,n,o,B,C,g,p,q,D,E,r,F,s,G int32
t=m.G0
u=m.G4
if t-u<65536{goto d
}
v=m.G0
m.G0=v-32
if l0!=0{goto e
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9132328,695,8459405)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
r=0
Fn17930(m,14,115,r,r)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
s=0
f:G=m.G0
m.G0=G+32
return s
d:base.Wasm_trap_unreachable()
for{}
e:f=l0
g:if l2==0{b=f
goto b
}
d=f
h:h=int32(*_u8(a,uint32(d)))
if base.B2i32(5<=uint32(h-9))&base.B2i32(h!=32)!=0{b=d
goto b
}
d=d+1
goto h
i:s=q
goto f
b:i=Fn37989(m,b,l1)
a=m.M
w=int32(*_u8(a,uint32(i)))
if w==l1&255{goto j
}
c=0
k:if b!=c{goto l
}
m:j=0
y=m.T0[l3].(func(*base.Module,int32,int32,int32)int32)(m,j,j,l4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=y
n:if 0<g{goto o
}
q=g
p:goto i
q:if c!=0{goto r
}
A=Fn37997(m,b)
a=m.M
k=A+b
s:l=k-1
if l2==0{o=l
goto c
}
e=l
t:n=int32(*_u8(a,uint32(e)))
if base.B2i32(5<=uint32(n-9))&base.B2i32(n!=32)!=0{o=e
goto c
}
e=e-1
goto t
j:c=i
goto k
l:x=int32(*_u8(a,uint32(b)))
if x!=0{goto q
}
goto m
a:return 0
r:k=c
goto s
c:B=m.T0[l3].(func(*base.Module,int32,int32,int32)int32)(m,b,o-b+1,l4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=B
goto n
o:p=1
if c!=0{f=c+p
goto g
}
q=p
goto p
}
func Fn17979(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,b,f,n,o,p,g,q,r,h,d,e,s,i,t,u int32
var v,j,w,x,c int32
var k,y,z int64
l=m.G0
b=l-80
m.G0=b
f= -1
if l2<0{c=f
goto b
}
if l0!=0{goto d
}
e:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9127447,37,8810271)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=0
Fn17930(m,6,147,g,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c= -2
b:m.G0=b+80
return c
f:r= *_i32(a,uint32(l0)+16)
if r!=0{goto c
}
h= *_i32(a,uint32(l0)+60)
if h==920{goto c
}
if h!=28{c=f
goto b
}
c:d=b+32
*_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=l2
*_i32(a,uint32(d)+8)=l1
*_i32(a,uint32(d)+4)=5
*_i32(a,uint32(d))=8775012
e=b+12
*_i32(a,uint32(e)+16)=0
k=0
*_i64(a,uint32(e)+8)=k
*_i64(a,uint32(e))=k
s= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=s
y= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=y
z= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=z
i=Fn18632(m,l0,b+32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
switch i+2{case 0:goto g
default:c=i
goto b
case 3:goto h
}
d:n=int32(*_u8(a,uint32(l0)+1))
if n&8!=0{goto f
}
goto e
a:return 0
h:Fn18829(m,l1,9127447,315)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=1
goto b
g:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9127447,313,8774983)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=0
Fn17930(m,6,147,j,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c= -2
goto b
}
func Fn17983(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,i,c,j,e,k,l,n,o,p,q,r,s,f,t,u int32
var d,v,g,w,x,y,z,A,B,C,D,E,h,F,G int32
b=Fn18827(m,24,9121063,107)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b!=0{goto b
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9121063,88,8429219)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
h=0
Fn17930(m,13,524294,h,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn18622(m,0)
a=m.M
G=m.ExcPending
if G==0{return 0
}
a:return 0
b:c=Fn18623(m,l2,l0,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c!=0{goto c
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9121063,88,8429219)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=0
Fn17930(m,13,524294,d,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=d
d:Fn18622(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+8)
if x&1024==0{goto e
}
f:Fn17980(m,b,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn18832(m,b,24)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18829(m,b,9121063,116)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
c:if l1!=0{goto g
}
h:p=int32(*_u8(a,uint32(b)+9))
if p&4==0{goto i
}
j: *_i32(a,uint32(b)+12)=c
s= *_i32(a,uint32(b)+8)
if c!=0{goto k
}
f=0
l: *_i32(a,uint32(b)+8)=s&-1025|f
return b
g:e= -1
k= *_i32(a,uint32(l1))
l= *_i32(a,uint32(l1)+8)
n=Fn18636(m,c,e,e,15,k,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n<=0{g=c
goto d
}
goto h
i:q= *_i32(a,uint32(b)+12)
Fn18622(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto j
k:f=1024
goto l
e:y= *_i32(a,uint32(b)+12)
Fn18622(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+12)=0
goto f
}
func Fn18225(m*base.Module,l0 int32)int32{a:=m.M
var l,n,o,b,p,f,q,r,s,g,t,u,h,v,w,x int32
var c,i,y,j,z,A,B,C,k,D,E,e,F int32
var d int64
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
m.G0=o-32
b=Fn18827(m,108,9134197,123)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b!=0{goto d
}
e:e=0
b:F=m.G0
m.G0=F+32
return e
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:f=Fn19029(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+96)=f
if f==0{goto f
}
*_i32(a,uint32(b)+100)=l0
*_i32(a,uint32(b)+80)=1
h= *(*int32)(unsafe.Add(a,_consts[133]))
*_i32(a,uint32(b)+92)=h
v= *_i32(a,uint32(h)+32)
*_i32(a,uint32(b)+72)=v& -1025
w=Fn18784(m,l0,7,b,b+84)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto g
}
h:Fn18226(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto e
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9134197,130,8709816)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,10,524303,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn18829(m,b,9134197,131)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=0
goto b
g:c=b+8
d=0
*_i64(a,uint32(c)+40)=d
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+48)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c))=d
*_i32(a,uint32(c)+40)=3
i= -1
*_i32(a,uint32(c)+32)=i
*_i32(a,uint32(c)+24)=i
y= *_i32(a,uint32(b)+92)
j= *_i32(a,uint32(y)+24)
if j==0{goto i
}
z=m.T0[j].(func(*base.Module,int32)int32)(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto j
}
Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9134197,155,8709816)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k=0
Fn17930(m,10,786693,k,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto h
i:e=b
goto b
j:e=b
goto b
}
func Fn18509(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,i,e,j,k,l,b,n,o,p,q,r,d,c int32
if l0==1{goto f
}
switch l0-4{case 0:goto g
default:case 3:goto h
case 4:goto i
}
b:e=Fn18496(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
if e<=0{c=e
goto a
}
if l0!=1{goto d
}
k= *_i32(a,uint32(l2)+4)
if k!=2{goto d
}
l= *_i32(a,uint32(l2)+20)
if uint32(l-2)<4294967293{c= -2
goto a
}
d:b=Fn18495(m,l0,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
if b<=0{c=b
goto a
}
switch l0-2{case 0:goto j
default:c=b
case 5:goto k
case 6:goto l
}
a:return c
f:f= *_i32(a,uint32(l2)+4)
if f!=0{goto m
}
g= *_i32(a,uint32(l2)+20)
if g== -2{goto n
}
*_i32(a,uint32(l2)+4)=2
goto b
m:return 0
n: *_i32(a,uint32(l2)+4)=1
goto b
i:i= *_i32(a,uint32(l2)+4)
if i!=0{goto b
}
*_i32(a,uint32(l2)+4)=1
goto b
h:h= *_i32(a,uint32(l2)+4)
if h!=0{goto b
}
return 0
g: *_i32(a,uint32(l2)+4)=2
goto b
c:return 0
e: *_i32(a,uint32(l2)+20)=d
c=d
goto a
l:r= *_i32(a,uint32(l2)+4)
if r!=1{c=b
goto a
}
d=b
goto e
k:q= *_i32(a,uint32(l2)+4)
if q!=1{c=b
goto a
}
*_i32(a,uint32(l2)+20)= -2
return b
j:o= *_i32(a,uint32(l2)+4)
if o!=1{c=b
goto a
}
p= *_i32(a,uint32(l2)+20)
if uint32(p)<2{c=b
goto a
}
d= -1
goto e
}
func Fn18745(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,l,c,n,d,e,o,b,p,q,r,f,s,t,u int32
var v,w,x,g,y,h,z,A,B,C,i int32
_,_=p,w
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
c=l-32
m.G0=c
if l2!=0{goto e
}
d=0
f: *_i32(a,uint32(c)+28)=l4
*_i32(a,uint32(c)+24)=l3
e=0
*_i32(a,uint32(c)+20)=e
*_i32(a,uint32(c)+12)=e
o=m.G0
b=o-32
m.G0=b
*_i32(a,uint32(b)+28)=c+8
*_i32(a,uint32(b)+24)=11609
*_i32(a,uint32(b)+20)=11608
*_i32(a,uint32(b)+16)=11607
*_i32(a,uint32(b)+12)=11606
*_i32(a,uint32(b)+8)=11605
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
if d==e{goto g
}
if d==0{goto h
}
r= *_i32(a,uint32(d)+40)
f=r
i:s=Fn18732(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn18732(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if s!=u{goto b
}
*_i32(a,uint32(b))=f
w=Fn18743(m,d,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=b+32
g= *_i32(a,uint32(c)+12)
if g!=0{goto j
}
c:A= *_i32(a,uint32(l3)+12)
B=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,0,l2,l4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i=B
k:m.G0=c+32
return i
d:base.Wasm_trap_unreachable()
for{}
e:n= *_i32(a,uint32(l2))
d=n
goto f
g:p=Fn18977(m,l0,11604,b)
a=m.M
q=m.ExcPending
if q==0{goto b
}
a:return 0
h:f=0
goto i
j:y= *_i32(a,uint32(l3)+12)
h=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,g,l2,l4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if h!=0{i=h
goto k
}
goto c
goto c
}
func Fn18763(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,s,b,t,u,f,g,h,i,j,k,o,l,p,v,n int32
var q,w,r,x,y,e int32
var c int64
d=0
s=m.G0
b=s-80
m.G0=b
if l0==d{goto c
}
f=l0
d:if l1==0{e=d
goto a
}
if f==0{e=d
goto a
}
c=0
*_i64(a,uint32(b+72))=c
*_i64(a,uint32(b- -64))=c
*_i64(a,uint32(b+56))=c
*_i64(a,uint32(b+48))=c
*_i64(a,uint32(b+40))=c
*_i64(a,uint32(b+32))=c
*_i64(a,uint32(b+24))=c
g=b+16
*_i64(a,uint32(g))=c
*_i32(a,uint32(b)+12)=g
h=64
*_i32(a,uint32(b)+8)=h
i=Fn37997(m,l1)
a=m.M
if uint32(h)<=uint32(i){goto e
}
j=i
f:if i==0{goto b
}
k=l1
o=j
l=g
g:p=int32(*_u8(a,uint32(k)))
if p==0{goto b
}
v=p&223
*_u8(a,uint32(l))=uint8(v)
n=1
q=o-n
if q!=0{k=k+n
o=q
l=l+n
goto g
}
b: *_i32(a,uint32(b)+4)=j
w= *_i32(a,uint32(f)+4)
r=Fn18760(m,w,b+4)
a=m.M
x=m.ExcPending
if x!=0{goto h
}
if r==0{e=d
goto a
}
y= *_i32(a,uint32(r))
e=y
a:m.G0=b+80
return e
c:t=Fn18764(m,0)
a=m.M
u=m.ExcPending
if u==0{f=t
goto d
}
h:return 0
e:j=h
goto f
}
func Fn18973(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,q,e,f,r,s,c,t,u,v,g,w,x,y,z,A int32
var h,B,C,D,i,E,j,F,G,H,k,I,l,J,K,L int32
var n,N,o,O,P,Q,p,b int32
if l0==0{goto c
}
if l2!=0{goto d
}
e:e=1
f=Fn18974(m,l0,e,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f<=0{goto f
}
if f!=1{b=e
goto b
}
s= *_i32(a,uint32(l0)+40)
c=Fn18739(m,s,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c==0{goto g
}
x= *_i32(a,uint32(c)+16)
y= *_i32(a,uint32(x))
if base.B2i32(y==1)==0{b=0
goto b
}
z=int32(*_u8(a,uint32(c)+36))
if z&2!=0{b=1
goto b
}
A= *_i32(a,uint32(l0)+40)
h=Fn18739(m,A,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if h!=0{goto h
}
i=1
i:E= *_i32(a,uint32(l0)+40)
j=Fn18739(m,E,10)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if j!=0{goto j
}
k=1
k:I= *_i32(a,uint32(l0)+40)
l=Fn18739(m,I,11)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if l!=0{goto l
}
n=1
m:N= *_i32(a,uint32(l0)+40)
o=Fn18739(m,N,15)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if o!=0{goto n
}
p=1
o:b=base.B2i32(i+k+n+p==4)
b:return b
c:return 0
d:d=1
q=int32(*_u8(a,uint32(l0)+104))
if q&d==0{b=d
goto b
}
goto e
a:return 0
f:return 0
g:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9131519,335,8912418)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=0
Fn17930(m,15,786691,g,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
h:C=Fn19230(m,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=C
goto i
j:G=Fn19230(m,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
k=G
goto k
l:K=Fn19230(m,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
n=K
goto m
n:P=Fn19230(m,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
p=P
goto o
}
func Fn19049(m*base.Module,l0 int32){a:=m.M
var l,n,o,i,j,p,q,c,r,s,t,u,v,w,b,x int32
var g,y,k,d,h,e,z,A,B,f,C,D,E,F,G,H int32
var I int32
l=m.G0
n=m.G4
if l-n<65536{goto f
}
o=m.G0
m.G0=o-32
if l0==0{goto d
}
i= *(*int32)(unsafe.Add(a,_consts[134]))
j= *_i32(a,uint32(l0))
if base.B2i32(0<=i)&base.B2i32(i!=j)!=0{goto d
}
p= *_i32(a,uint32(l0)+8)
q=m.G0
c=q-16
m.G0=c
r=Fn19032(m,28164064,11728)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[135]))
if t==0{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[136]))
v= *_i32(a,uint32(u))
if base.B2i32(v==1)==0{goto b
}
*_i32(a,uint32(c)+8)=p
*_i32(a,uint32(c))=j& -32769
w= *(*int32)(unsafe.Add(a,_consts[137]))
b=Fn18715(m,w,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b!=0{goto g
}
b:m.G0=c+16
d:I=m.G0
m.G0=I+32
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:g= *(*int32)(unsafe.Add(a,_consts[138]))
if g==0{goto e
}
if g==0{goto h
}
y= *_i32(a,uint32(g))
k=y
i:d= *_i32(a,uint32(b))
if k<=d{goto e
}
h= *(*int32)(unsafe.Add(a,_consts[138]))
e=0
if h==e{f=e
goto c
}
if d<0{f=e
goto c
}
z= *_i32(a,uint32(h))
if z<=d{f=e
goto c
}
A= *_i32(a,uint32(h)+4)
B= *_i32(a,uint32(A+d<<2))
f=B
c:C= *_i32(a,uint32(b)+8)
D= *_i32(a,uint32(b))
E= *_i32(a,uint32(b)+12)
F= *_i32(a,uint32(f)+8)
m.T0[F].(func(*base.Module,int32,int32,int32))(m,C,D,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e:Fn18829(m,b,9123421,272)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
h:k= -1
goto i
}
func Fn19055(m*base.Module,l0 int32)int32{a:=m.M
var g,b,h,i,j,k,l,n,o,p,q,r,e,s,t,f int32
var u,v,w,x,d,y,c int32
_=i
g=m.G0
b=g-32
m.G0=b
if l0!=0{goto e
}
f:c=l0*24+24272320
b:m.G0=b+32
return c
c: *_i32(a,uint32(b)+24)=3
*_i32(a,uint32(b)+8)=l0
*_i32(a,uint32(b)+28)=b
i=Fn18804(m,64)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn19032(m,28164096,11739)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto d
}
n= *(*int32)(unsafe.Add(a,_consts[139]))
if n==0{goto d
}
o= *(*int32)(unsafe.Add(a,_consts[140]))
p= *_i32(a,uint32(o))
if p==1{goto g
}
d:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9122570,271,8813540)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=0
Fn17930(m,8,786703,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=0
goto b
e:if 1501<uint32(l0){goto c
}
h= *_i32(a,uint32(l0*24)+uint32(_consts[141]))
if h==0{goto c
}
goto f
a:return 0
g:t= *(*int32)(unsafe.Add(a,_consts[142]))
f=Fn18716(m,t,b+24)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if f!=0{goto h
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9122570,279,8813540)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=0
Fn17930(m,8,101,d,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=d
goto b
h:v= *_i32(a,uint32(f)+4)
c=v
goto b
}
func Fn19159(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var j,b,c,k,l,n,d,o,e,p,f,q,r,g,s,t int32
var u,v,w,h,x,y,z,A,B,C,D,E,i int32
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=0
c=Fn17054(m,4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{goto c
}
e=Fn17089(m,l4,b+12,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f= *_i32(a,uint32(b)+12)
if f==0{goto d
}
t=Fn19157(m,l0,l2,l3,f,e,c+8,c,1,l5,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto e
}
Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9124475,212,8429422)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=0
Fn17930(m,35,103,h,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
Fn18829(m,y,9124475,213)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:Fn17052(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=0
f:m.G0=b+16
return i
e:B= *_i32(a,uint32(b)+12)
Fn18832(m,B,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+12)
Fn18829(m,D,9124475,218)
a=m.M
E=m.ExcPending
if E==0{i=c
goto f
}
a:return 0
c:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9124475,202,8429422)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=0
Fn17930(m,35,524301,d,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9124475,207,8429422)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
Fn17930(m,35,102,g,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn19226(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,i,p,j,w,x,q,y,r,b,z,A,B,C,k,d int32
var f,D,E,F,c,s,G,l,e,n,g,H,I,J,h,K int32
var L,N,t,u,O,v int32
o=0
if l0==o{goto b
}
i=o
e:p= *_i32(a,uint32(l0)+4)
if p==0{goto b
}
j=p+i<<4
w= *_i32(a,uint32(j)+4)
x= *_i32(a,uint32(w))
if base.B2i32(x==1)==0{goto b
}
q= *_i32(a,uint32(j))
if q==0{goto f
}
y= *_i32(a,uint32(q)+16)
r=y
g:b=Fn19436(m,r)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b!=0{goto h
}
i:if b!=0{goto j
}
k:if b==0{goto l
}
A= *_i32(a,uint32(j))
Fn19016(m,A,11835,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if b==0{goto m
}
C= *_i32(a,uint32(b))
k=C
n:if 0<k{goto o
}
p:if b!=0{goto q
}
r:Fn19451(m,b,11836)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
v=i+1
if v!=4{i=v
goto e
}
b:return
f:r=0
goto g
a:return
h: *_i32(a,uint32(b)+20)=11833
goto i
j: *_i32(a,uint32(b)+24)=11834
goto k
l:return
m:k= -1
goto n
o:d=0
s:f=0
if b==f{c=f
goto c
}
if d<0{c=f
goto c
}
D= *_i32(a,uint32(b))
if D<=d{c=f
goto c
}
E= *_i32(a,uint32(b)+4)
F= *_i32(a,uint32(E+d<<2))
c=F
c:s= *_i32(a,uint32(c)+4)
if s==0{goto t
}
G= *_i32(a,uint32(s))
l=G
u:if 0<l{goto v
}
w:u=d+1
if u!=k{d=u
goto s
}
goto p
t:l= -1
goto u
v:e=0
x:n= *_i32(a,uint32(c)+4)
g=0
if n==g{h=g
goto d
}
if e<0{h=g
goto d
}
H= *_i32(a,uint32(n))
if H<=e{h=g
goto d
}
I= *_i32(a,uint32(n)+4)
J= *_i32(a,uint32(I+e<<2))
h=J
d:K= *_i32(a,uint32(c))
L= *_i32(a,uint32(h)+8)
m.T0[l1].(func(*base.Module,int32,int32,int32))(m,K,L,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
t=e+1
if l!=t{e=t
goto x
}
goto w
q: *_i32(a,uint32(b)+24)=11834
goto r
}
func Fn19297(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,d,l,e,f,b,n,o,p,q,r,c,g,i,j,s int32
var t,u,v,w,k,x int32
h= *_i32(a,uint32(l0)+24)
d= *_i32(a,uint32(l0)+4)
if uint32(h-d)<uint32(l1){goto d
}
e:return 1
b:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9127656,204,8434321)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k=0
Fn17930(m,36,786691,k,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
d:l= *_i32(a,uint32(l0)+8)
if l!=0{goto b
}
e= *_i32(a,uint32(l0)+20)
if uint32(e-d)<uint32(l1){goto b
}
f=h
f:if uint32(f)<uint32(int32(uint32(e)>>1)){goto g
}
b=e
h:if uint32(b-d)<uint32(l1){f=b
goto f
}
n= *_i32(a,uint32(l0)+12)
if n!=0{goto i
}
q=Fn18827(m,b,9127656,215)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=q
j:if c==0{goto k
}
g= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+4)
if i!=0{goto l
}
m:j= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(l0)+12)
if s!=0{goto n
}
Fn18831(m,g,j,9127656,222)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c: *_i32(a,uint32(l0)+24)=b
*_i32(a,uint32(l0))=c
goto e
g:b=f<<1
goto h
i:o=Fn18827(m,b,9127656,213)
a=m.M
p=m.ExcPending
if p==0{c=o
goto j
}
a:return 0
k:return 0
l:base.MemoryCopy(m,c,g,i)
goto m
n:Fn18836(m,g,j,9127656,220)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto c
goto c
}
func Fn19573(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,q,r,b,s,t,i,u,v,g,c,w,x,y int32
var j,z,d,e,A,B,C,h,k,D,E,F,l,G,f,H int32
var I,J int32
_=E
n=int32(*_u8(a,uint32(l1)))
if n==64{goto d
}
q=Fn19790(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
e:if b==0{goto f
}
if b==0{goto g
}
v= *_i32(a,uint32(b))
g=v
h:c=Fn19436(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c!=0{goto i
}
j:if c!=0{goto k
}
Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9126157,485,9220312)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=0
Fn17930(m,34,524303,j,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=0
b:H=int32(*_u8(a,uint32(l1)))
if H==64{goto l
}
Fn19451(m,b,11122)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return f
d:o=Fn19531(m,l0,l1+1)
a=m.M
p=m.ExcPending
if p==0{b=o
goto e
}
a:return 0
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9132534,56,8933759)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=0
Fn17930(m,34,150,i,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
m:d=0
n:e=0
if b==e{h=e
goto c
}
if d<0{h=e
goto c
}
A= *_i32(a,uint32(b))
if A<=d{h=e
goto c
}
B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(B+d<<2))
h=C
c:k=Fn19743(m,e,l0,h,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if k==0{goto o
}
E=Fn19448(m,c,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l=d+1
if g!=l{d=l
goto n
}
f=c
goto b
g:g= -1
goto h
i: *_i32(a,uint32(c)+20)=12168
goto j
k:if 0<g{goto m
}
f=c
goto b
o:Fn19451(m,c,301)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=0
goto b
l:Fn19532(m,l0,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return f
}
func Fn19629(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,g,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,d,C,D,c int32
e=m.G0
b=e-48
m.G0=b
f= *_i32(a,uint32(l1))
if f!=0{goto d
}
e:o= *_i32(a,uint32(l1)+4)
if o!=0{goto f
}
g:w= *_i32(a,uint32(l1)+8)
if w==0{goto h
}
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l3
x=Fn17237(m,l2,9613961,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<=0{goto b
}
z= *_i32(a,uint32(l1)+8)
A=Fn17487(m,l2,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto b
}
d=1
C=Fn17210(m,l2,9843598,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<C{c=d
goto c
}
b:c=0
c:m.G0=b+48
return c
d: *_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=l3
g=Fn17237(m,l2,9613515,b+32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g<=0{goto b
}
i= *_i32(a,uint32(l1))
j=Fn19520(m,l2,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
l=Fn17210(m,l2,9843598,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<=0{goto b
}
goto e
a:return 0
f: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l3
p=Fn17237(m,l2,9613362,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p<=0{goto b
}
r= *_i32(a,uint32(l1)+4)
s=Fn17067(m,l2,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s<=0{goto b
}
u=Fn17210(m,l2,9843598,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<=0{goto b
}
goto g
h:c=1
goto c
}
func Fn19635(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,b,q,r,h,s,t,u,i,v,j,d,g,f,w,x int32
var y,e,z,A,B,C,D,E,F,G,H,I,k,l,n,J int32
var o,c int32
p=m.G0
b=p-32
m.G0=b
*_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l3
q=Fn17237(m,l2,9612831,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q<=0{goto d
}
h=0
s= *_i32(a,uint32(l1))
t=Fn17025(m,l2,s,h,8520479)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t<=0{c=h
goto a
}
i= *_i32(a,uint32(l1)+4)
if i==0{goto e
}
v= *_i32(a,uint32(i))
j=v
f:if j<=0{c=1
goto a
}
d=0
g:g= *_i32(a,uint32(l1)+4)
f=0
if g==f{e=f
goto c
}
if d<0{e=f
goto c
}
w= *_i32(a,uint32(g))
if w<=d{e=f
goto c
}
x= *_i32(a,uint32(g)+4)
y= *_i32(a,uint32(x+d<<2))
e=y
c: *_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l3<<1
z=Fn17237(m,l2,8605331,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z<=0{goto h
}
B= *_i32(a,uint32(e))
C=Fn17011(m,l2,B)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C<=0{goto i
}
E=Fn17213(m,l2,9716481)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E<=0{goto j
}
G= *_i32(a,uint32(e)+4)
H=Fn19745(m,l2,G)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H<=0{c=0
goto a
}
k=1
l=d+k
n= *_i32(a,uint32(l1)+4)
if n==0{goto k
}
J= *_i32(a,uint32(n))
o=J
l:if l<o{d=l
goto g
}
c=k
a:m.G0=b+32
return c
b:return 0
d:c=0
goto a
e:j= -1
goto f
h:c=0
goto a
i:c=0
goto a
j:c=0
goto a
k:o= -1
goto l
}
func Fn19683(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,v,f,w,o,g,i,h,x,y,z,d,A,p,B,C int32
var j,c,q,D,r,k,E,s,l,F,n,G,t,u,H,I int32
var J,K,L,N,O,b int32
e=0
v=m.G0
f=v-16
m.G0=f
if l0==e{goto e
}
if l0==0{goto f
}
w= *_i32(a,uint32(l0))
o=w
g:if 0<o{goto h
}
i:k=0
if l2==k{b=k
goto a
}
*_i32(a,uint32(l2))= -1
b=k
a:m.G0=f+16
return b
e:if l2==0{b=e
goto a
}
*_i32(a,uint32(l2))= -1
b=e
goto a
j:if l2!=0{goto k
}
l:l=Fn19680(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if l==0{goto m
}
if c!=0{goto n
}
n=0
o:G= *_i32(a,uint32(n)+8)
*_i32(a,uint32(f)+12)=G
t= *_i32(a,uint32(n))
u= *_i32(a,uint32(l)+8)
if u!=0{goto p
}
L= *_i32(a,uint32(l)+20)
N=m.T0[L].(func(*base.Module,int32,int32,int32)int32)(m,0,f+12,t)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
b=N
goto a
f:o= -1
goto g
h:g=e
i=e
q:h=0
if l0==h{d=h
goto c
}
if g<0{d=h
goto c
}
x= *_i32(a,uint32(l0))
if x<=g{d=h
goto c
}
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(y+g<<2))
d=z
c:if d==0{goto r
}
A= *_i32(a,uint32(d))
p=A
s:B=Fn19065(m,p)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B!=l1{goto t
}
if i==0{c=d
goto d
}
j=0
if l2==j{b=j
goto a
}
*_i32(a,uint32(l2))= -2
b=j
goto a
u:if c!=0{goto j
}
goto i
d:q=g+1
if l0==0{goto v
}
D= *_i32(a,uint32(l0))
r=D
w:if q<r{g=q
i=c
goto q
}
goto u
r:p=0
goto s
b:return 0
t:c=i
goto d
v:r= -1
goto w
k:if c==0{goto x
}
E= *_i32(a,uint32(c)+4)
s=base.B2i32(0<E)
y: *_i32(a,uint32(l2))=s
goto l
x:s=0
goto y
m:b=0
goto a
n:n=c+8
goto o
p:H=m.T0[u].(func(*base.Module)int32)(m)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J=Fn17080(m,0,f+12,t,H)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
b=J
goto a
}
func Fn19751(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,d,l,n,o,p,c,q,r,s,e,t,g,u,v,w int32
var x,y,z,h,i,A,B,f,C,j,D,E,F,b int32
k=m.G0
d=k-16
m.G0=d
l=Fn37990(m,l2,8926596)
a=m.M
if l==0{goto d
}
p=Fn37990(m,l2,8830266)
a=m.M
if p!=0{goto e
}
if l1!=0{goto f
}
g:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9132669,103,9019941)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=0
Fn17930(m,34,125,f,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b=f
b:m.G0=d+16
return b
d:n=Fn17054(m,4)
a=m.M
o=m.ExcPending
if o==0{b=n
goto b
}
a:return 0
e:c=Fn17054(m,4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c==0{goto h
}
g=Fn18849(m,l2,d+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c)+8)=g
if g==0{goto i
}
w= *_i32(a,uint32(d)+12)
*_i32(a,uint32(c))=w
b=c
goto b
h:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9132669,40,9279310)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=0
Fn17930(m,34,524301,e,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=e
goto b
i:Fn17052(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=0
goto b
c:D= *_i32(a,uint32(j))
E=Fn19752(m,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b=E
goto b
j:j=i+20
goto c
k:j=h+44
goto c
f:x=int32(*_u8(a,uint32(l1)))
if x&1!=0{goto l
}
h= *_i32(a,uint32(l1)+8)
if h!=0{goto k
}
i= *_i32(a,uint32(l1)+12)
if i!=0{goto j
}
goto g
l:y=Fn17054(m,4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=y
goto b
}
func Fn20260(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,o,p,q,b,g,h,i,e,c,j,r,s,t,u,v int32
var w,x,y,z,k,l,n,f int32
var A,B,C,D int64
d=0
o=m.G0
p=m.G4
if o-p<65536{goto b
}
q=m.G0
b=q-16
m.G0=b
if l4&7!=0{f=d
goto a
}
if uint32(l4+2147483647)<2147483663{f=d
goto a
}
if l4!=0{goto c
}
d:if l1!=0{goto e
}
g=24405880
f:A= *_i64(a,uint32(g))
*_i64(a,uint32(b))=A
h=1
i=d
g:e=0
c=h
h:j=e+l2+8
B= *_i64(a,uint32(j))
*_i64(a,uint32(b)+8)=B
m.T0[l5].(func(*base.Module,int32,int32,int32))(m,b,b,l0)
a=m.M
r=m.ExcPending
if r!=0{goto i
}
s=int32(*_u8(a,uint32(b)+7))
t=s^c
*_u8(a,uint32(b)+7)=uint8(t)
if 256<=uint32(c){goto j
}
k:C= *_i64(a,uint32(b)+8)
*_i64(a,uint32(j))=C
k=c+1
l=e+8
if uint32(l)<uint32(l4){e=l
c=k
goto h
}
n=i+1
if n!=6{h=k
i=n
goto g
}
D= *_i64(a,uint32(b))
*_i64(a,uint32(l2))=D
f=l4+8
a:m.G0=b+16
return f
b:base.Wasm_trap_unreachable()
for{}
c:base.MemoryCopy(m,l2+8,l3,l4)
goto d
e:g=l1
goto f
i:return 0
j:u=int32(*_u8(a,uint32(b)+6))
v=u^int32(uint32(c)>>8)
*_u8(a,uint32(b)+6)=uint8(v)
w=int32(*_u8(a,uint32(b)+5))
x=w^int32(uint32(c)>>16)
*_u8(a,uint32(b)+5)=uint8(x)
y=int32(*_u8(a,uint32(b)+4))
z=y^int32(uint32(c)>>24)
*_u8(a,uint32(b)+4)=uint8(z)
goto k
}
func Fn20515(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,k,d,g,l,e,f,b,n,p,o,c int32
if l2==0{goto a
}
h= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(l0)+20)
j=i+l2<<3
if uint32(j)<uint32(i){goto b
}
k=h
c: *_i32(a,uint32(l0)+20)=j
*_i32(a,uint32(l0)+24)=k+int32(uint32(l2)>>29)
d= *_i32(a,uint32(l0)+92)
if d!=0{goto d
}
f=l1
b=l2
e:n=int32(uint32(b)>>6)
if n!=0{goto f
}
o=f
c=b
g:if c==0{goto a
}
*_i32(a,uint32(l0)+92)=c
if c==0{goto a
}
base.MemoryCopy(m,l0+28,o,c)
a:return 1
b:k=h+1
goto c
f:Fn20516(m,l0,f,n)
a=m.M
o=f+b&-64
c=b&63
goto g
h:if l2!=0{goto i
}
j:p= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+92)=p+l2
return 1
d:g=l0+28
l=g+d
if uint32(l2+d|l2)<64{goto h
}
e=64-d
if e!=0{goto k
}
l:Fn20516(m,l0,g,1)
a=m.M
base.MemoryFill(m,g,int32(0),int32(68))
f=l1+e
b=l2-e
goto e
k:base.MemoryCopy(m,l,l1,e)
goto l
i:base.MemoryCopy(m,l,l1,l2)
goto j
}
func Fn20621(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var cK,cL,cM,cN,bD,cE,cO,bE,c4,c5,c6,c7,b,cP,cF,f int32
var h,ap,aq,bF,bG,bH,bI,bJ,bK,ar,bL,as,bM,bN,i,at int32
var bO,bP,j,bQ,k,bR,l,n,bS,bT,o,p,q,r,bU,bV int32
var s,t,u,v,bW,bX,au,w,x,bY,y,bZ,z,b0,A,B int32
var C,D,E,F,G,H,I,J,K,av,b1,cQ,aw,ax,b2,ay int32
var az,b3,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,d int32
var b4,aN,b5,aO,b6,aP,b7,aQ,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,cR,b8,cS,cG,cT,cU,cV,b9,a0,cH,c8,c9,da,db,dc int32
var c,cW,cI,g,L,a1,a2,ca,cb,cc,cd,ce,cf,a3,cg,a4 int32
var ch,ci,N,a5,cj,ck,O,cl,P,cm,Q,R,cn,co,S,T int32
var U,V,cp,cq,W,X,Y,Z,cr,cs,a6,aa,ab,ct,ac,cu int32
var ad,cv,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,a7,cw,cX int32
var a8,a9,cx,ba,bb,cy,bc,bd,be,bf,bg,bh,bi,bj,bk,bl int32
var bm,bn,bo,e,cz,bp,cA,bq,cB,br,cC,bs,bt,bu,bv,bw int32
var bx,by,bz,bA,bB,cY,cD,cZ,cJ,c0,c1,c2,c3,bC int32
if l2==0{goto a
}
cK= *_i32(a,uint32(l0)+20)
cL= *_i32(a,uint32(l0)+16)
cM=cL+l2<<3
if uint32(cM)<uint32(cL){goto c
}
cN=cK
d: *_i32(a,uint32(l0)+16)=cM
*_i32(a,uint32(l0)+20)=cN+int32(uint32(l2)>>29)
bD= *_i32(a,uint32(l0)+88)
if bD!=0{goto e
}
b9=l1
a0=l2
f:cH=int32(uint32(a0)>>6)
if cH!=0{goto g
}
c3=b9
bC=a0
h:if bC==0{goto a
}
*_i32(a,uint32(l0)+88)=bC
if bC==0{goto a
}
base.MemoryCopy(m,l0+24,c3,bC)
a:return 1
c:cN=cK+1
goto d
g:if cH!=0{goto i
}
b:c3=b9+a0&-64
bC=a0&63
goto h
j:if l2!=0{goto k
}
l:c8= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=c8+l2
return 1
e:cE=l0+24
cO=cE+bD
if uint32(l2+bD|l2)<64{goto j
}
bE=64-bD
if bE!=0{goto m
}
n:c4= *_i32(a,uint32(l0))
c5= *_i32(a,uint32(l0)+4)
c6= *_i32(a,uint32(l0)+8)
c7= *_i32(a,uint32(l0)+12)
b=cE
cP=1
cF=c4
f=c5
h=c6
ap=c7
o:aq=16
bF= *_i32(a,uint32(b+aq))
bG= *_i32(a,uint32(b+32))
bH= *_i32(a,uint32(b+48))
bI= *_i32(a,uint32(b))
bJ= *_i32(a,uint32(b+36))
bK= *_i32(a,uint32(b+52))
ar=4
bL= *_i32(a,uint32(b+ar))
as=20
bM= *_i32(a,uint32(b+as))
bN=7
i=base.I32_rotl(bI+(cF+((h^ap)&f^ap))-680876936,bN)+f
at=12
bO= *_i32(a,uint32(b+at))
bP= *_i32(a,uint32(b+8))
j=base.I32_rotl(ap+bL+(i&(f^h)^h)-389564586,at)+i
bQ=17
k=base.I32_rotl(h+bP+(j&(i^f)^f)+606105819,bQ)+j
bR=22
l=base.I32_rotl(f+bO+(k&(i^j)^i)-1044525330,bR)+k
n=base.I32_rotl(bF+i+(l&(j^k)^j)-176418897,bN)+l
bS= *_i32(a,uint32(b+28))
bT= *_i32(a,uint32(b+24))
o=base.I32_rotl(j+bM+(n&(l^k)^k)+1200080426,at)+n
p=base.I32_rotl(bT+k+(o&(l^n)^l)-1473231341,bQ)+o
q=base.I32_rotl(bS+l+(p&(o^n)^n)-45705983,bR)+p
r=base.I32_rotl(bG+n+(q&(p^o)^o)+1770035416,bN)+q
bU= *_i32(a,uint32(b+44))
bV= *_i32(a,uint32(b+40))
s=base.I32_rotl(o+bJ+(r&(p^q)^p)-1958414417,at)+r
t=base.I32_rotl(bV+p+(s&(q^r)^q)-42063,bQ)+s
u=base.I32_rotl(bU+q+(t&(s^r)^r)-1990404162,bR)+t
v=base.I32_rotl(bH+r+(u&(s^t)^s)+1804603682,bN)+u
bW= *_i32(a,uint32(b+60))
bX= *_i32(a,uint32(b+56))
au=base.I32_rotl(s+bK+(v&(t^u)^t)-40341101,at)+v
w=base.I32_rotl(bX+t+(au&(u^v)^u)-1502002290,bQ)+au
x=base.I32_rotl(bW+u+(w&(v^au)^v)+1236535329,bR)+w
bY=5
y=base.I32_rotl(bL+v+((x^w)&au^w)-165796510,bY)+x
bZ=9
z=base.I32_rotl(au+bT+((x^y)&w^x)-1069501632,bZ)+y
b0=14
A=base.I32_rotl(w+bU+((z^y)&x^y)+643717713,b0)+z
B=base.I32_rotl(x+bI+((A^z)&y^z)-373897302,as)+A
C=base.I32_rotl(bM+y+((B^A)&z^A)-701558691,bY)+B
D=base.I32_rotl(z+bV+((B^C)&A^B)+38016083,bZ)+C
E=base.I32_rotl(A+bW+((D^C)&B^C)-660478335,b0)+D
F=base.I32_rotl(B+bF+((E^D)&C^D)-405537848,as)+E
G=base.I32_rotl(bJ+C+((F^E)&D^E)+568446438,bY)+F
H=base.I32_rotl(D+bX+((F^G)&E^F)-1019803690,bZ)+G
I=base.I32_rotl(E+bO+((H^G)&F^G)-187363961,b0)+H
J=base.I32_rotl(F+bG+((I^H)&G^H)+1163531501,as)+I
K=base.I32_rotl(bK+G+((J^I)&H^I)-1444681467,bY)+J
av=base.I32_rotl(H+bP+((J^K)&I^J)-51403784,bZ)+K
b1=base.I32_rotl(I+bS+((av^K)&J^K)+1735328473,b0)+av
cQ=b1^av
aw=base.I32_rotl(J+bH+(cQ&K^av)-1926607734,as)+b1
ax=base.I32_rotl(bM+K+(cQ^aw)-378558,ar)+aw
b2=11
ay=base.I32_rotl(av+bG+(aw^b1^ax)-2022574463,b2)+ax
az=base.I32_rotl(b1+bU+(ay^(aw^ax))+1839030562,aq)+ay
b3=23
aA=base.I32_rotl(aw+bX+(ay^ax^az)-35309556,b3)+az
aB=base.I32_rotl(bL+ax+(az^ay^aA)-1530992060,ar)+aA
aC=base.I32_rotl(ay+bF+(aA^az^aB)+1272893353,b2)+aB
aD=base.I32_rotl(az+bS+(aC^(aA^aB))-155497632,aq)+aC
aE=base.I32_rotl(aA+bV+(aC^aB^aD)-1094730640,b3)+aD
aF=base.I32_rotl(bK+aB+(aD^aC^aE)+681279174,ar)+aE
aG=base.I32_rotl(aC+bI+(aE^aD^aF)-358537222,b2)+aF
aH=base.I32_rotl(aD+bO+(aG^(aE^aF))-722521979,aq)+aG
aI=base.I32_rotl(aE+bT+(aG^aF^aH)+76029189,b3)+aH
aJ=base.I32_rotl(bJ+aF+(aH^aG^aI)-640364487,ar)+aI
aK=base.I32_rotl(aG+bH+(aI^aH^aJ)-421815835,b2)+aJ
aL=base.I32_rotl(aH+bW+(aI^aJ^aK)+530742520,aq)+aK
aM=base.I32_rotl(aI+bP+(aK^aJ^aL)-995338651,b3)+aL
d= -1
b4=6
aN=base.I32_rotl(bI+aJ+(aM|(aK^d)^aL)-198630844,b4)+aM
b5=10
aO=base.I32_rotl(aK+bS+(aN|(aL^d)^aM)+1126891415,b5)+aN
b6=15
aP=base.I32_rotl(aL+bX+(aO|(aM^d)^aN)-1416354905,b6)+aO
b7=21
aQ=base.I32_rotl(aM+bM+(aP|(aN^d)^aO)-57434055,b7)+aP
aR=base.I32_rotl(bH+aN+(aQ|(aO^d)^aP)+1700485571,b4)+aQ
aS=base.I32_rotl(aO+bO+(aR|(aP^d)^aQ)-1894986606,b5)+aR
aT=base.I32_rotl(aP+bV+(aS|(aQ^d)^aR)-1051523,b6)+aS
aU=base.I32_rotl(aQ+bL+(aT|(aR^d)^aS)-2054922799,b7)+aT
aV=base.I32_rotl(bG+aR+(aU|(aS^d)^aT)+1873313359,b4)+aU
aW=base.I32_rotl(aS+bW+(aV|(aT^d)^aU)-30611744,b5)+aV
aX=base.I32_rotl(aT+bT+(aW|(aU^d)^aV)-1560198380,b6)+aW
aY=base.I32_rotl(aU+bK+(aX|(aV^d)^aW)+1309151649,b7)+aX
aZ=base.I32_rotl(bF+aV+(aY|(aW^d)^aX)-145523070,b4)+aY
cR=cF+aZ
*_i32(a,uint32(l0))=cR
b8=base.I32_rotl(aW+bU+(aZ|(aX^d)^aY)-1120210379,b5)+aZ
cS=b8+ap
*_i32(a,uint32(l0)+12)=cS
cG=base.I32_rotl(aX+bP+(b8|(aY^d)^aZ)+718787259,b6)+b8
cT=cG+h
*_i32(a,uint32(l0)+8)=cT
cU=cG+f+base.I32_rotl(aY+bJ+(cG|(aZ^d)^b8)-343485551,b7)
*_i32(a,uint32(l0)+4)=cU
cV=cP-1
if cV!=0{b=b- -64
cP=cV
cF=cR
f=cU
h=cT
ap=cS
goto o
}
base.MemoryFill(m,cE,int32(0),int32(68))
b9=l1+bE
a0=l2-bE
goto f
m:base.MemoryCopy(m,cO,l1,bE)
goto n
k:base.MemoryCopy(m,cO,l1,l2)
goto l
i:c9= *_i32(a,uint32(l0))
da= *_i32(a,uint32(l0)+4)
db= *_i32(a,uint32(l0)+8)
dc= *_i32(a,uint32(l0)+12)
c=b9
cW=cH
cI=c9
g=da
L=db
a1=dc
p:a2=16
ca= *_i32(a,uint32(c+a2))
cb= *_i32(a,uint32(c+32))
cc= *_i32(a,uint32(c+48))
cd= *_i32(a,uint32(c))
ce= *_i32(a,uint32(c+36))
cf= *_i32(a,uint32(c+52))
a3=4
cg= *_i32(a,uint32(c+a3))
a4=20
ch= *_i32(a,uint32(c+a4))
ci=7
N=base.I32_rotl(cd+(cI+((L^a1)&g^a1))-680876936,ci)+g
a5=12
cj= *_i32(a,uint32(c+a5))
ck= *_i32(a,uint32(c+8))
O=base.I32_rotl(a1+cg+(N&(g^L)^L)-389564586,a5)+N
cl=17
P=base.I32_rotl(L+ck+(O&(N^g)^g)+606105819,cl)+O
cm=22
Q=base.I32_rotl(g+cj+(P&(N^O)^N)-1044525330,cm)+P
R=base.I32_rotl(ca+N+(Q&(O^P)^O)-176418897,ci)+Q
cn= *_i32(a,uint32(c+28))
co= *_i32(a,uint32(c+24))
S=base.I32_rotl(O+ch+(R&(Q^P)^P)+1200080426,a5)+R
T=base.I32_rotl(co+P+(S&(Q^R)^Q)-1473231341,cl)+S
U=base.I32_rotl(cn+Q+(T&(S^R)^R)-45705983,cm)+T
V=base.I32_rotl(cb+R+(U&(T^S)^S)+1770035416,ci)+U
cp= *_i32(a,uint32(c+44))
cq= *_i32(a,uint32(c+40))
W=base.I32_rotl(S+ce+(V&(T^U)^T)-1958414417,a5)+V
X=base.I32_rotl(cq+T+(W&(U^V)^U)-42063,cl)+W
Y=base.I32_rotl(cp+U+(X&(W^V)^V)-1990404162,cm)+X
Z=base.I32_rotl(cc+V+(Y&(W^X)^W)+1804603682,ci)+Y
cr= *_i32(a,uint32(c+60))
cs= *_i32(a,uint32(c+56))
a6=base.I32_rotl(W+cf+(Z&(X^Y)^X)-40341101,a5)+Z
aa=base.I32_rotl(cs+X+(a6&(Y^Z)^Y)-1502002290,cl)+a6
ab=base.I32_rotl(cr+Y+(aa&(Z^a6)^Z)+1236535329,cm)+aa
ct=5
ac=base.I32_rotl(cg+Z+((ab^aa)&a6^aa)-165796510,ct)+ab
cu=9
ad=base.I32_rotl(a6+co+((ab^ac)&aa^ab)-1069501632,cu)+ac
cv=14
ae=base.I32_rotl(aa+cp+((ad^ac)&ab^ac)+643717713,cv)+ad
af=base.I32_rotl(ab+cd+((ae^ad)&ac^ad)-373897302,a4)+ae
ag=base.I32_rotl(ch+ac+((af^ae)&ad^ae)-701558691,ct)+af
ah=base.I32_rotl(ad+cq+((af^ag)&ae^af)+38016083,cu)+ag
ai=base.I32_rotl(ae+cr+((ah^ag)&af^ag)-660478335,cv)+ah
aj=base.I32_rotl(af+ca+((ai^ah)&ag^ah)-405537848,a4)+ai
ak=base.I32_rotl(ce+ag+((aj^ai)&ah^ai)+568446438,ct)+aj
al=base.I32_rotl(ah+cs+((aj^ak)&ai^aj)-1019803690,cu)+ak
am=base.I32_rotl(ai+cj+((al^ak)&aj^ak)-187363961,cv)+al
an=base.I32_rotl(aj+cb+((am^al)&ak^al)+1163531501,a4)+am
ao=base.I32_rotl(cf+ak+((an^am)&al^am)-1444681467,ct)+an
a7=base.I32_rotl(al+ck+((an^ao)&am^an)-51403784,cu)+ao
cw=base.I32_rotl(am+cn+((a7^ao)&an^ao)+1735328473,cv)+a7
cX=cw^a7
a8=base.I32_rotl(an+cc+(cX&ao^a7)-1926607734,a4)+cw
a9=base.I32_rotl(ch+ao+(cX^a8)-378558,a3)+a8
cx=11
ba=base.I32_rotl(a7+cb+(a8^cw^a9)-2022574463,cx)+a9
bb=base.I32_rotl(cw+cp+(ba^(a8^a9))+1839030562,a2)+ba
cy=23
bc=base.I32_rotl(a8+cs+(ba^a9^bb)-35309556,cy)+bb
bd=base.I32_rotl(cg+a9+(bb^ba^bc)-1530992060,a3)+bc
be=base.I32_rotl(ba+ca+(bc^bb^bd)+1272893353,cx)+bd
bf=base.I32_rotl(bb+cn+(be^(bc^bd))-155497632,a2)+be
bg=base.I32_rotl(bc+cq+(be^bd^bf)-1094730640,cy)+bf
bh=base.I32_rotl(cf+bd+(bf^be^bg)+681279174,a3)+bg
bi=base.I32_rotl(be+cd+(bg^bf^bh)-358537222,cx)+bh
bj=base.I32_rotl(bf+cj+(bi^(bg^bh))-722521979,a2)+bi
bk=base.I32_rotl(bg+co+(bi^bh^bj)+76029189,cy)+bj
bl=base.I32_rotl(ce+bh+(bj^bi^bk)-640364487,a3)+bk
bm=base.I32_rotl(bi+cc+(bk^bj^bl)-421815835,cx)+bl
bn=base.I32_rotl(bj+cr+(bk^bl^bm)+530742520,a2)+bm
bo=base.I32_rotl(bk+ck+(bm^bl^bn)-995338651,cy)+bn
e= -1
cz=6
bp=base.I32_rotl(cd+bl+(bo|(bm^e)^bn)-198630844,cz)+bo
cA=10
bq=base.I32_rotl(bm+cn+(bp|(bn^e)^bo)+1126891415,cA)+bp
cB=15
br=base.I32_rotl(bn+cs+(bq|(bo^e)^bp)-1416354905,cB)+bq
cC=21
bs=base.I32_rotl(bo+ch+(br|(bp^e)^bq)-57434055,cC)+br
bt=base.I32_rotl(cc+bp+(bs|(bq^e)^br)+1700485571,cz)+bs
bu=base.I32_rotl(bq+cj+(bt|(br^e)^bs)-1894986606,cA)+bt
bv=base.I32_rotl(br+cq+(bu|(bs^e)^bt)-1051523,cB)+bu
bw=base.I32_rotl(bs+cg+(bv|(bt^e)^bu)-2054922799,cC)+bv
bx=base.I32_rotl(cb+bt+(bw|(bu^e)^bv)+1873313359,cz)+bw
by=base.I32_rotl(bu+cr+(bx|(bv^e)^bw)-30611744,cA)+bx
bz=base.I32_rotl(bv+co+(by|(bw^e)^bx)-1560198380,cB)+by
bA=base.I32_rotl(bw+cf+(bz|(bx^e)^by)+1309151649,cC)+bz
bB=base.I32_rotl(ca+bx+(bA|(by^e)^bz)-145523070,cz)+bA
cY=cI+bB
*_i32(a,uint32(l0))=cY
cD=base.I32_rotl(by+cp+(bB|(bz^e)^bA)-1120210379,cA)+bB
cZ=cD+a1
*_i32(a,uint32(l0)+12)=cZ
cJ=base.I32_rotl(bz+ck+(cD|(bA^e)^bB)+718787259,cB)+cD
c0=cJ+L
*_i32(a,uint32(l0)+8)=c0
c1=cJ+g+base.I32_rotl(bA+ce+(cJ|(bB^e)^cD)-343485551,cC)
*_i32(a,uint32(l0)+4)=c1
c2=cW-1
if c2!=0{c=c- -64
cW=c2
cI=cY
g=c1
L=c0
a1=cZ
goto p
}
goto b
goto b
}
func Fn20684(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,f,o,p,g,q,h,i,r,s,b,t,j,u,v,w int32
var k,x,c,y,z,d,A,B,C,D,E,F,l,G,H,e int32
n= *_i32(a,uint32(l0)+348)
if n!=0{goto d
}
e:h= *_i32(a,uint32(l0)+8)
if h!=0{goto f
}
i= *_i32(a,uint32(l0)+12)
if i!=0{j=i
goto c
}
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l0)+4)
b=Fn18003(m,r,9376737,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+12)=b
if b!=0{j=b
goto c
}
return 0
d:f= *_i32(a,uint32(l0)+356)
if!(uint32(f)<uint32(l2)){*_i32(a,uint32(l0)+356)=f-l2
goto e
}
Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9119672,298,8895690)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=0
Fn17930(m,57,115,g,g)
a=m.M
q=m.ExcPending
if q==0{return 0
}
a:return 0
b:return e
f:l=h
g:G=Fn17992(m,l,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=base.B2i32(G!=0)
goto b
c:u= *_i32(a,uint32(l0)+340)
if u==0{goto h
}
c=0
y= *_i32(a,uint32(l0)+348)
z= *_i32(a,uint32(l0)+272)
d=Fn20677(m,j,l0+276,1,base.B2i32(y!=c),l0+16,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+8)=d
if d==0{e=c
goto b
}
B= *_i32(a,uint32(l0)+344)
C= *_i32(a,uint32(l0)+348)
D=Fn17992(m,d,B,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{e=c
goto b
}
F= *_i32(a,uint32(l0)+8)
l=F
goto g
h:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9119672,277,8499264)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k=0
Fn17930(m,57,128,k,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
}
func Fn20697(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,k,d,g,l,e,f,b,n,p,o,c int32
if l2==0{goto a
}
h= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(l0)+20)
j=i+l2<<3
if uint32(j)<uint32(i){goto b
}
k=h
c: *_i32(a,uint32(l0)+20)=j
*_i32(a,uint32(l0)+24)=k+int32(uint32(l2)>>29)
d= *_i32(a,uint32(l0)+92)
if d!=0{goto d
}
f=l1
b=l2
e:n=int32(uint32(b)>>6)
if n!=0{goto f
}
o=f
c=b
g:if c==0{goto a
}
*_i32(a,uint32(l0)+92)=c
if c==0{goto a
}
base.MemoryCopy(m,l0+28,o,c)
a:return 1
b:k=h+1
goto c
f:Fn20698(m,l0,f,n)
a=m.M
o=f+b&-64
c=b&63
goto g
h:if l2!=0{goto i
}
j:p= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+92)=p+l2
return 1
d:g=l0+28
l=g+d
if uint32(l2+d|l2)<64{goto h
}
e=64-d
if e!=0{goto k
}
l:Fn20698(m,l0,g,1)
a=m.M
base.MemoryFill(m,g,int32(0),int32(68))
f=l1+e
b=l2-e
goto e
k:base.MemoryCopy(m,l,l1,e)
goto l
i:base.MemoryCopy(m,l,l1,l2)
goto j
}
func Fn20708(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var dh,di,dj,dk,b1,ce,dl,b2,fE,b,fF,fG,fH,fI,fJ,fK int32
var fL,fM,f,dm,G,N,bx,bD,bP,bQ,cf,cg,l,ch,C,d int32
var dn,fN,fO,fP,ci,fQ,do,fR,fS,fT,fU,dp,fV,fW,fX,fY int32
var dq,cj,dr,ck,ds,cl,dt,cm,du,cn,dv,co,dw,cp,dx,cq int32
var dy,cr,dz,cs,dA,ct,dB,cu,dC,q,r,s,dD,t,u,v int32
var X,aN,dE,Y,aO,dF,Z,aP,dG,aa,aQ,dH,ab,aR,dI,ac int32
var aS,dJ,ad,aT,dK,ae,aU,dL,af,aV,dM,ag,aW,dN,ah,aX int32
var dO,ai,aY,dP,aj,aZ,dQ,by,bE,dR,bR,bS,dS,O,b3,dT int32
var b4,bF,ak,P,bT,dU,j,cv,n,fZ,dV,dW,b5,h,f0,cw int32
var dX,D,cx,a0,H,al,Q,b6,I,dY,dZ,f1,cy,f2,f3,b7 int32
var bG,cz,d0,d1,f4,cA,f5,cB,cC,d2,d3,f6,f7,cD,cE,d4 int32
var d5,f8,cF,cG,d6,d7,f9,cH,cI,d8,am,d9,ga,cJ,cK,ea int32
var gb,a1,a2,eb,a3,a4,an,gc,a5,ec,ao,gd,a6,ed,ap,ge int32
var a7,ee,aq,gf,a8,ef,R,gg,ar,eg,a9,gh,bz,eh,bH,gi int32
var bI,ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,b8,bU,eu int32
var gj,gk,c,gl,gm,gn,gp,gq,gr,gs,gt,g,ev,J,S,bA int32
var bJ,bV,bW,cL,cM,o,cN,E,e,ew,gu,gv,gw,cO,gx,ex int32
var gy,gz,gA,gB,ey,gC,gD,gE,gF,ez,cP,eA,cQ,eB,cR,eC int32
var cS,eD,cT,eE,cU,eF,cV,eG,cW,eH,cX,eI,cY,eJ,cZ,eK int32
var c0,eL,w,x,y,eM,z,A,B,as,ba,eN,at,bb,eO,au int32
var bc,eP,av,bd,eQ,aw,be,eR,ax,bf,eS,ay,bg,eT,az,bh int32
var eU,aA,bi,eV,aB,bj,eW,aC,bk,eX,aD,bl,eY,aE,bm,eZ int32
var bB,bK,e0,bX,bY,e1,T,b9,e2,ca,bL,aF,U,bZ,e3,k int32
var c1,p,gG,e4,e5,cb,i,gH,c2,e6,F,c3,bn,K,aG,V int32
var cc,L,e7,e8,gI,c4,gJ,gK,cd,bM,c5,e9,fa,gL,c6,gM int32
var c7,c8,fb,fc,gN,gO,c9,da,fd,fe,gP,db,dc,ff,fg,gQ int32
var dd,de,fh,aH,fi,gR,df,dg,fj,gS,bo,bp,fk,bq,br,aI int32
var gT,bs,fl,aJ,gU,bt,fm,aK,gV,bu,fn,aL,gW,bv,fo,W int32
var gX,aM,fp,bw,gY,bC,fq,bN,gZ,bO,fr,fs,ft,fu,fv,fw int32
var fx,fy,fz,fA,fB,fC,fD,b0 int32
if l2==0{goto a
}
dh= *_i32(a,uint32(l0)+36)
di= *_i32(a,uint32(l0)+32)
dj=di+l2<<3
if uint32(dj)<uint32(di){goto b
}
dk=dh
c: *_i32(a,uint32(l0)+32)=dj
*_i32(a,uint32(l0)+36)=dk+int32(uint32(l2)>>29)
b1= *_i32(a,uint32(l0)+104)
if b1!=0{goto d
}
b8=l1
bU=l2
e:eu=int32(uint32(bU)>>6)
if eu!=0{goto f
}
fD=b8
b0=bU
g:if b0==0{goto a
}
*_i32(a,uint32(l0)+104)=b0
if b0==0{goto a
}
base.MemoryCopy(m,l0+40,fD,b0)
a:return 1
b:dk=dh+1
goto c
f:gk=m.G0
c=gk+ -64
gl= *_i32(a,uint32(l0)+28)
gm= *_i32(a,uint32(l0)+24)
gn= *_i32(a,uint32(l0)+20)
gp= *_i32(a,uint32(l0)+16)
gq= *_i32(a,uint32(l0)+12)
gr= *_i32(a,uint32(l0)+8)
gs= *_i32(a,uint32(l0)+4)
gt= *_i32(a,uint32(l0))
g=b8
ev=eu
J=gt
S=gp
bA=gs
bJ=gn
bV=gm
bW=gr
cL=gl
cM=gq
h:o=16
cN= *_i32(a,uint32(g))
E= -16711936
e=8
ew=int32(uint32((cN^base.I32_rotr(cN,o))&E)>>(uint(e)%32))^base.I32_rotr(cN,e)
*_i32(a,uint32(c))=ew
gu=int32(*_u8(a,uint32(g)+7))
gv=int32(*_u8(a,uint32(g)+5))
gw=int32(*_u8(a,uint32(g)+4))
cO=24
gx=int32(*_u8(a,uint32(g)+6))
ex=gu|(gv<<(uint(o)%32)|gw<<(uint(cO)%32)|gx<<(uint(e)%32))
*_i32(a,uint32(c)+4)=ex
gy=int32(*_u8(a,uint32(g)+11))
gz=int32(*_u8(a,uint32(g)+9))
gA=int32(*_u8(a,uint32(g)+8))
gB=int32(*_u8(a,uint32(g)+10))
ey=gy|(gz<<(uint(o)%32)|gA<<(uint(cO)%32)|gB<<(uint(e)%32))
*_i32(a,uint32(c)+8)=ey
gC=int32(*_u8(a,uint32(g)+15))
gD=int32(*_u8(a,uint32(g)+13))
gE=int32(*_u8(a,uint32(g)+12))
gF=int32(*_u8(a,uint32(g)+14))
ez=gC|(gD<<(uint(o)%32)|gE<<(uint(cO)%32)|gF<<(uint(e)%32))
*_i32(a,uint32(c)+12)=ez
cP= *_i32(a,uint32(g)+16)
eA=int32(uint32((cP^base.I32_rotr(cP,o))&E)>>(uint(e)%32))^base.I32_rotr(cP,e)
*_i32(a,uint32(c)+16)=eA
cQ= *_i32(a,uint32(g)+20)
eB=int32(uint32((cQ^base.I32_rotr(cQ,o))&E)>>(uint(e)%32))^base.I32_rotr(cQ,e)
*_i32(a,uint32(c)+20)=eB
cR= *_i32(a,uint32(g)+24)
eC=int32(uint32((cR^base.I32_rotr(cR,o))&E)>>(uint(e)%32))^base.I32_rotr(cR,e)
*_i32(a,uint32(c)+24)=eC
cS= *_i32(a,uint32(g)+28)
eD=int32(uint32((cS^base.I32_rotr(cS,o))&E)>>(uint(e)%32))^base.I32_rotr(cS,e)
*_i32(a,uint32(c)+28)=eD
cT= *_i32(a,uint32(g)+32)
eE=int32(uint32((cT^base.I32_rotr(cT,o))&E)>>(uint(e)%32))^base.I32_rotr(cT,e)
*_i32(a,uint32(c)+32)=eE
cU= *_i32(a,uint32(g)+36)
eF=int32(uint32((cU^base.I32_rotr(cU,o))&E)>>(uint(e)%32))^base.I32_rotr(cU,e)
*_i32(a,uint32(c)+36)=eF
cV= *_i32(a,uint32(g)+40)
eG=int32(uint32((cV^base.I32_rotr(cV,o))&E)>>(uint(e)%32))^base.I32_rotr(cV,e)
*_i32(a,uint32(c)+40)=eG
cW= *_i32(a,uint32(g)+44)
eH=int32(uint32((cW^base.I32_rotr(cW,o))&E)>>(uint(e)%32))^base.I32_rotr(cW,e)
*_i32(a,uint32(c)+44)=eH
cX= *_i32(a,uint32(g)+48)
eI=int32(uint32((cX^base.I32_rotr(cX,o))&E)>>(uint(e)%32))^base.I32_rotr(cX,e)
*_i32(a,uint32(c)+48)=eI
cY= *_i32(a,uint32(g)+52)
eJ=int32(uint32((cY^base.I32_rotr(cY,o))&E)>>(uint(e)%32))^base.I32_rotr(cY,e)
*_i32(a,uint32(c)+52)=eJ
cZ= *_i32(a,uint32(g)+56)
eK=int32(uint32((cZ^base.I32_rotr(cZ,o))&E)>>(uint(e)%32))^base.I32_rotr(cZ,e)
*_i32(a,uint32(c)+56)=eK
c0= *_i32(a,uint32(g)+60)
eL=int32(uint32((c0^base.I32_rotr(c0,o))&E)>>(uint(e)%32))^base.I32_rotr(c0,e)
*_i32(a,uint32(c)+60)=eL
w=26
x=21
y=7
eM=base.I32_rotl(S,w)^base.I32_rotl(S,x)^base.I32_rotl(S,y)+cL+((bJ^bV)&S^bV)+ew+1116352408
z=30
A=19
B=10
as=eM+((bA^bW)&J^bA&bW+(base.I32_rotl(J,z)^base.I32_rotl(J,A)^base.I32_rotl(J,B)))
ba=eM+cM
eN=bV+(ba&(S^bJ)^bJ)+(base.I32_rotl(ba,w)^base.I32_rotl(ba,x)^base.I32_rotl(ba,y))+ex+1899447441
at=base.I32_rotl(as,z)^base.I32_rotl(as,A)^base.I32_rotl(as,B)+(as&(J^bA)^J&bA)+eN
bb=eN+bW
eO=ey+bJ+(bb&(ba^S)^S)+(base.I32_rotl(bb,w)^base.I32_rotl(bb,x)^base.I32_rotl(bb,y))-1245643825
au=base.I32_rotl(at,z)^base.I32_rotl(at,A)^base.I32_rotl(at,B)+(at&(as^J)^as&J)+eO
bc=eO+bA
eP=ez+S+(bc&(ba^bb)^ba)+(base.I32_rotl(bc,w)^base.I32_rotl(bc,x)^base.I32_rotl(bc,y))-373957723
av=base.I32_rotl(au,z)^base.I32_rotl(au,A)^base.I32_rotl(au,B)+(au&(as^at)^as&at)+eP
bd=J+eP
eQ=ba+eA+(bd&(bb^bc)^bb)+(base.I32_rotl(bd,w)^base.I32_rotl(bd,x)^base.I32_rotl(bd,y))+961987163
aw=base.I32_rotl(av,z)^base.I32_rotl(av,A)^base.I32_rotl(av,B)+(av&(at^au)^at&au)+eQ
be=as+eQ
eR=bb+eB+(be&(bd^bc)^bc)+(base.I32_rotl(be,w)^base.I32_rotl(be,x)^base.I32_rotl(be,y))+1508970993
ax=base.I32_rotl(aw,z)^base.I32_rotl(aw,A)^base.I32_rotl(aw,B)+(aw&(av^au)^av&au)+eR
bf=at+eR
eS=bc+eC+(bf&(bd^be)^bd)+(base.I32_rotl(bf,w)^base.I32_rotl(bf,x)^base.I32_rotl(bf,y))-1841331548
ay=base.I32_rotl(ax,z)^base.I32_rotl(ax,A)^base.I32_rotl(ax,B)+(ax&(aw^av)^aw&av)+eS
bg=au+eS
eT=bd+eD+(bg&(be^bf)^be)+(base.I32_rotl(bg,w)^base.I32_rotl(bg,x)^base.I32_rotl(bg,y))-1424204075
az=base.I32_rotl(ay,z)^base.I32_rotl(ay,A)^base.I32_rotl(ay,B)+(ay&(ax^aw)^ax&aw)+eT
bh=av+eT
eU=be+eE+(bh&(bg^bf)^bf)+(base.I32_rotl(bh,w)^base.I32_rotl(bh,x)^base.I32_rotl(bh,y))-670586216
aA=base.I32_rotl(az,z)^base.I32_rotl(az,A)^base.I32_rotl(az,B)+(az&(ax^ay)^ax&ay)+eU
bi=aw+eU
eV=bf+eF+(bi&(bh^bg)^bg)+(base.I32_rotl(bi,w)^base.I32_rotl(bi,x)^base.I32_rotl(bi,y))+310598401
aB=base.I32_rotl(aA,z)^base.I32_rotl(aA,A)^base.I32_rotl(aA,B)+(aA&(ay^az)^ay&az)+eV
bj=ax+eV
eW=bg+eG+(bj&(bi^bh)^bh)+(base.I32_rotl(bj,w)^base.I32_rotl(bj,x)^base.I32_rotl(bj,y))+607225278
aC=base.I32_rotl(aB,z)^base.I32_rotl(aB,A)^base.I32_rotl(aB,B)+(aB&(aA^az)^aA&az)+eW
bk=ay+eW
eX=bh+eH+(bk&(bi^bj)^bi)+(base.I32_rotl(bk,w)^base.I32_rotl(bk,x)^base.I32_rotl(bk,y))+1426881987
aD=base.I32_rotl(aC,z)^base.I32_rotl(aC,A)^base.I32_rotl(aC,B)+(aC&(aA^aB)^aA&aB)+eX
bl=eX+az
eY=bi+eI+(bl&(bk^bj)^bj)+(base.I32_rotl(bl,w)^base.I32_rotl(bl,x)^base.I32_rotl(bl,y))+1925078388
aE=base.I32_rotl(aD,z)^base.I32_rotl(aD,A)^base.I32_rotl(aD,B)+(aD&(aC^aB)^aC&aB)+eY
bm=eY+aA
eZ=bj+eJ+(bm&(bk^bl)^bk)+(base.I32_rotl(bm,w)^base.I32_rotl(bm,x)^base.I32_rotl(bm,y))-2132889090
bB=base.I32_rotl(aE,z)^base.I32_rotl(aE,A)^base.I32_rotl(aE,B)+(aE&(aC^aD)^aC&aD)+eZ
bK=eZ+aB
e0=bk+eK+(bK&(bl^bm)^bl)+(base.I32_rotl(bK,w)^base.I32_rotl(bK,x)^base.I32_rotl(bK,y))-1680079193
bX=base.I32_rotl(bB,z)^base.I32_rotl(bB,A)^base.I32_rotl(bB,B)+(bB&(aE^aD)^aE&aD)+e0
bY=aC+e0
e1=bl+eL+(bY&(bK^bm)^bm)+(base.I32_rotl(bY,w)^base.I32_rotl(bY,x)^base.I32_rotl(bY,y))-1046744716
T=base.I32_rotl(bX,z)^base.I32_rotl(bX,A)^base.I32_rotl(bX,B)+(bX&(bB^aE)^bB&aE)+e1
b9=bB
e2=aE
ca=bK
bL=bX
aF=e1+aD
U=24440832
bZ=bY
e3=bm
k=o
i:c1=9
p=2
gG= *_i32(a,uint32(c+(k+c1)&c1<<(uint(p)%32)))
e4=1
e5=c+(k+e4)&c1<<(uint(p)%32)
cb= *_i32(a,uint32(e5))
i=10
gH= *_i32(a,uint32(c+(k+i)&i<<(uint(p)%32)))
c2=8
e6=k&c2
F=c+e6<<(uint(p)%32)
c3= *_i32(a,uint32(F)+8)
bn=25
K=14
aG=3
V=15
cc= *_i32(a,uint32(c+(k-e4)&V<<(uint(p)%32)))
L=13
e7=cb+gH+(base.I32_rotl(c3,bn)^base.I32_rotl(c3,K)^int32(uint32(c3)>>(uint(aG)%32)))+(base.I32_rotl(cc,V)^base.I32_rotl(cc,L)^int32(uint32(cc)>>(uint(i)%32)))
*_i32(a,uint32(e5))=e7
e8=c+(k+p)&i<<(uint(p)%32)
gI= *_i32(a,uint32(e8))
c4=11
gJ= *_i32(a,uint32(c+(k+c4)&c4<<(uint(p)%32)))
gK= *_i32(a,uint32(F))
cd= *_i32(a,uint32(c+(k+K)&K<<(uint(p)%32)))
bM=gK+(gG+(base.I32_rotl(cb,bn)^base.I32_rotl(cb,K)^int32(uint32(cb)>>(uint(aG)%32))))+(base.I32_rotl(cd,V)^base.I32_rotl(cd,L)^int32(uint32(cd)>>(uint(i)%32)))
c5= *_i32(a,uint32(F)+12)
e9=gI+(gJ+(base.I32_rotl(bM,V)^base.I32_rotl(bM,L)^int32(uint32(bM)>>(uint(i)%32))))+(base.I32_rotl(c5,bn)^base.I32_rotl(c5,K)^int32(uint32(c5)>>(uint(aG)%32)))
*_i32(a,uint32(e8))=e9
fa=c+(k+aG)&c4<<(uint(p)%32)
gL= *_i32(a,uint32(fa))
c6=12
gM= *_i32(a,uint32(c+(k+c6)&c6<<(uint(p)%32)))
c7= *_i32(a,uint32(F)+16)
c8= *_i32(a,uint32(F)+4)
fb=gL+(gM+(base.I32_rotl(c7,bn)^base.I32_rotl(c7,K)^int32(uint32(c7)>>(uint(aG)%32))))+(base.I32_rotl(c8,V)^base.I32_rotl(c8,L)^int32(uint32(c8)>>(uint(i)%32)))
*_i32(a,uint32(fa))=fb
*_i32(a,uint32(F))=bM
fc=c+(k+4)&c6<<(uint(p)%32)
gN= *_i32(a,uint32(fc))
gO= *_i32(a,uint32(c+(k+L)&L<<(uint(p)%32)))
c9= *_i32(a,uint32(F)+20)
da= *_i32(a,uint32(F)+8)
fd=gN+(gO+(base.I32_rotl(c9,bn)^base.I32_rotl(c9,K)^int32(uint32(c9)>>(uint(aG)%32))))+(base.I32_rotl(da,V)^base.I32_rotl(da,L)^int32(uint32(da)>>(uint(i)%32)))
*_i32(a,uint32(fc))=fd
fe=c+(k+5)&L<<(uint(p)%32)
gP= *_i32(a,uint32(fe))
db= *_i32(a,uint32(F)+24)
dc= *_i32(a,uint32(F)+12)
ff=cd+gP+(base.I32_rotl(db,bn)^base.I32_rotl(db,K)^int32(uint32(db)>>(uint(aG)%32)))+(base.I32_rotl(dc,V)^base.I32_rotl(dc,L)^int32(uint32(dc)>>(uint(i)%32)))
*_i32(a,uint32(fe))=ff
fg=c+(k+6)&K<<(uint(p)%32)
gQ= *_i32(a,uint32(fg))
dd= *_i32(a,uint32(F)+28)
de= *_i32(a,uint32(F)+16)
fh=cc+gQ+(base.I32_rotl(dd,bn)^base.I32_rotl(dd,K)^int32(uint32(dd)>>(uint(aG)%32)))+(base.I32_rotl(de,V)^base.I32_rotl(de,L)^int32(uint32(de)>>(uint(i)%32)))
*_i32(a,uint32(fg))=fh
aH=7
fi=c+(k+aH)&V<<(uint(p)%32)
gR= *_i32(a,uint32(fi))
df= *_i32(a,uint32(c+(e6^c2)<<(uint(p)%32)))
dg= *_i32(a,uint32(F)+20)
fj=gR+bM+(base.I32_rotl(df,bn)^base.I32_rotl(df,K)^int32(uint32(df)>>(uint(aG)%32)))+(base.I32_rotl(dg,V)^base.I32_rotl(dg,L)^int32(uint32(dg)>>(uint(i)%32)))
*_i32(a,uint32(fi))=fj
gS= *_i32(a,uint32(U- -64))
bo=26
bp=21
fk=gS+(e3+(base.I32_rotl(aF,bo)^base.I32_rotl(aF,bp)^base.I32_rotl(aF,aH))+((ca^bZ)&aF^ca))+bM
bq=30
br=19
aI=fk+(base.I32_rotl(T,bq)^base.I32_rotl(T,br)^base.I32_rotl(T,i)+(T&(b9^bL)^b9&bL))
gT= *_i32(a,uint32(U+68))
bs=e2+fk
fl=gT+ca+(bs&(aF^bZ)^bZ)+(base.I32_rotl(bs,bo)^base.I32_rotl(bs,bp)^base.I32_rotl(bs,aH))+e7
aJ=base.I32_rotl(aI,bq)^base.I32_rotl(aI,br)^base.I32_rotl(aI,i)+(aI&(T^bL)^T&bL)+fl
gU= *_i32(a,uint32(U+72))
bt=b9+fl
fm=gU+bZ+e9+(bt&(bs^aF)^aF)+(base.I32_rotl(bt,bo)^base.I32_rotl(bt,bp)^base.I32_rotl(bt,aH))
aK=base.I32_rotl(aJ,bq)^base.I32_rotl(aJ,br)^base.I32_rotl(aJ,i)+(aJ&(aI^T)^aI&T)+fm
gV= *_i32(a,uint32(U+76))
bu=bL+fm
fn=gV+aF+fb+(bu&(bt^bs)^bs)+(base.I32_rotl(bu,bo)^base.I32_rotl(bu,bp)^base.I32_rotl(bu,aH))
aL=base.I32_rotl(aK,bq)^base.I32_rotl(aK,br)^base.I32_rotl(aK,i)+(aK&(aI^aJ)^aI&aJ)+fn
gW= *_i32(a,uint32(U+80))
bv=T+fn
fo=gW+bs+fd+(bv&(bt^bu)^bt)+(base.I32_rotl(bv,bo)^base.I32_rotl(bv,bp)^base.I32_rotl(bv,aH))
W=base.I32_rotl(aL,bq)^base.I32_rotl(aL,br)^base.I32_rotl(aL,i)+(aL&(aJ^aK)^aJ&aK)+fo
gX= *_i32(a,uint32(U+84))
aM=aI+fo
fp=gX+bt+ff+(aM&(bv^bu)^bu)+(base.I32_rotl(aM,bo)^base.I32_rotl(aM,bp)^base.I32_rotl(aM,aH))
bw=base.I32_rotl(W,bq)^base.I32_rotl(W,br)^base.I32_rotl(W,i)+(W&(aL^aK)^aL&aK)+fp
gY= *_i32(a,uint32(U+88))
bC=fp+aJ
fq=gY+bu+fh+(bC&(bv^aM)^bv)+(base.I32_rotl(bC,bo)^base.I32_rotl(bC,bp)^base.I32_rotl(bC,aH))
bN=base.I32_rotl(bw,bq)^base.I32_rotl(bw,br)^base.I32_rotl(bw,i)+(bw&(W^aL)^W&aL)+fq
gZ= *_i32(a,uint32(U+92))
bO=fq+aK
fr=gZ+bv+fj+(bO&(bC^aM)^aM)+(base.I32_rotl(bO,bo)^base.I32_rotl(bO,bp)^base.I32_rotl(bO,aH))
fs=base.I32_rotl(bN,bq)^base.I32_rotl(bN,br)^base.I32_rotl(bN,i)+(bN&(bw^W)^bw&W)+fr
ft=fr+aL
if uint32(k)<56{T=fs
b9=bw
e2=W
ca=bC
bL=bN
aF=ft
U=U+32
bZ=bO
e3=aM
k=k+c2
goto i
}
fu=aM+cL
*_i32(a,uint32(l0)+28)=fu
fv=bC+bV
*_i32(a,uint32(l0)+24)=fv
fw=bO+bJ
*_i32(a,uint32(l0)+20)=fw
fx=ft+S
*_i32(a,uint32(l0)+16)=fx
fy=W+cM
*_i32(a,uint32(l0)+12)=fy
fz=bw+bW
*_i32(a,uint32(l0)+8)=fz
fA=bN+bA
*_i32(a,uint32(l0)+4)=fA
fB=fs+J
*_i32(a,uint32(l0))=fB
fC=ev-1
if fC!=0{g=g- -64
ev=fC
J=fB
S=fx
bA=fA
bJ=fw
bV=fv
bW=fz
cL=fu
cM=fy
goto h
}
fD=b8+bU&-64
b0=bU&63
goto g
j:if l2!=0{goto k
}
l:gj= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(l0)+104)=gj+l2
return 1
d:ce=l0+40
dl=ce+b1
if uint32(l2+b1|l2)<64{goto j
}
b2=64-b1
if b2!=0{goto m
}
n:fE=m.G0
b=fE+ -64
fF= *_i32(a,uint32(l0)+28)
fG= *_i32(a,uint32(l0)+24)
fH= *_i32(a,uint32(l0)+20)
fI= *_i32(a,uint32(l0)+16)
fJ= *_i32(a,uint32(l0)+12)
fK= *_i32(a,uint32(l0)+8)
fL= *_i32(a,uint32(l0)+4)
fM= *_i32(a,uint32(l0))
f=ce
dm=1
G=fM
N=fI
bx=fL
bD=fH
bP=fG
bQ=fK
cf=fF
cg=fJ
o:l=16
ch= *_i32(a,uint32(f))
C= -16711936
d=8
dn=int32(uint32((ch^base.I32_rotr(ch,l))&C)>>(uint(d)%32))^base.I32_rotr(ch,d)
*_i32(a,uint32(b))=dn
fN=int32(*_u8(a,uint32(f)+7))
fO=int32(*_u8(a,uint32(f)+5))
fP=int32(*_u8(a,uint32(f)+4))
ci=24
fQ=int32(*_u8(a,uint32(f)+6))
do=fN|(fO<<(uint(l)%32)|fP<<(uint(ci)%32)|fQ<<(uint(d)%32))
*_i32(a,uint32(b)+4)=do
fR=int32(*_u8(a,uint32(f)+11))
fS=int32(*_u8(a,uint32(f)+9))
fT=int32(*_u8(a,uint32(f)+8))
fU=int32(*_u8(a,uint32(f)+10))
dp=fR|(fS<<(uint(l)%32)|fT<<(uint(ci)%32)|fU<<(uint(d)%32))
*_i32(a,uint32(b)+8)=dp
fV=int32(*_u8(a,uint32(f)+15))
fW=int32(*_u8(a,uint32(f)+13))
fX=int32(*_u8(a,uint32(f)+12))
fY=int32(*_u8(a,uint32(f)+14))
dq=fV|(fW<<(uint(l)%32)|fX<<(uint(ci)%32)|fY<<(uint(d)%32))
*_i32(a,uint32(b)+12)=dq
cj= *_i32(a,uint32(f)+16)
dr=int32(uint32((cj^base.I32_rotr(cj,l))&C)>>(uint(d)%32))^base.I32_rotr(cj,d)
*_i32(a,uint32(b)+16)=dr
ck= *_i32(a,uint32(f)+20)
ds=int32(uint32((ck^base.I32_rotr(ck,l))&C)>>(uint(d)%32))^base.I32_rotr(ck,d)
*_i32(a,uint32(b)+20)=ds
cl= *_i32(a,uint32(f)+24)
dt=int32(uint32((cl^base.I32_rotr(cl,l))&C)>>(uint(d)%32))^base.I32_rotr(cl,d)
*_i32(a,uint32(b)+24)=dt
cm= *_i32(a,uint32(f)+28)
du=int32(uint32((cm^base.I32_rotr(cm,l))&C)>>(uint(d)%32))^base.I32_rotr(cm,d)
*_i32(a,uint32(b)+28)=du
cn= *_i32(a,uint32(f)+32)
dv=int32(uint32((cn^base.I32_rotr(cn,l))&C)>>(uint(d)%32))^base.I32_rotr(cn,d)
*_i32(a,uint32(b)+32)=dv
co= *_i32(a,uint32(f)+36)
dw=int32(uint32((co^base.I32_rotr(co,l))&C)>>(uint(d)%32))^base.I32_rotr(co,d)
*_i32(a,uint32(b)+36)=dw
cp= *_i32(a,uint32(f)+40)
dx=int32(uint32((cp^base.I32_rotr(cp,l))&C)>>(uint(d)%32))^base.I32_rotr(cp,d)
*_i32(a,uint32(b)+40)=dx
cq= *_i32(a,uint32(f)+44)
dy=int32(uint32((cq^base.I32_rotr(cq,l))&C)>>(uint(d)%32))^base.I32_rotr(cq,d)
*_i32(a,uint32(b)+44)=dy
cr= *_i32(a,uint32(f)+48)
dz=int32(uint32((cr^base.I32_rotr(cr,l))&C)>>(uint(d)%32))^base.I32_rotr(cr,d)
*_i32(a,uint32(b)+48)=dz
cs= *_i32(a,uint32(f)+52)
dA=int32(uint32((cs^base.I32_rotr(cs,l))&C)>>(uint(d)%32))^base.I32_rotr(cs,d)
*_i32(a,uint32(b)+52)=dA
ct= *_i32(a,uint32(f)+56)
dB=int32(uint32((ct^base.I32_rotr(ct,l))&C)>>(uint(d)%32))^base.I32_rotr(ct,d)
*_i32(a,uint32(b)+56)=dB
cu= *_i32(a,uint32(f)+60)
dC=int32(uint32((cu^base.I32_rotr(cu,l))&C)>>(uint(d)%32))^base.I32_rotr(cu,d)
*_i32(a,uint32(b)+60)=dC
q=26
r=21
s=7
dD=base.I32_rotl(N,q)^base.I32_rotl(N,r)^base.I32_rotl(N,s)+cf+((bD^bP)&N^bP)+dn+1116352408
t=30
u=19
v=10
X=dD+((bx^bQ)&G^bx&bQ+(base.I32_rotl(G,t)^base.I32_rotl(G,u)^base.I32_rotl(G,v)))
aN=dD+cg
dE=bP+(aN&(N^bD)^bD)+(base.I32_rotl(aN,q)^base.I32_rotl(aN,r)^base.I32_rotl(aN,s))+do+1899447441
Y=base.I32_rotl(X,t)^base.I32_rotl(X,u)^base.I32_rotl(X,v)+(X&(G^bx)^G&bx)+dE
aO=dE+bQ
dF=dp+bD+(aO&(aN^N)^N)+(base.I32_rotl(aO,q)^base.I32_rotl(aO,r)^base.I32_rotl(aO,s))-1245643825
Z=base.I32_rotl(Y,t)^base.I32_rotl(Y,u)^base.I32_rotl(Y,v)+(Y&(X^G)^X&G)+dF
aP=dF+bx
dG=dq+N+(aP&(aN^aO)^aN)+(base.I32_rotl(aP,q)^base.I32_rotl(aP,r)^base.I32_rotl(aP,s))-373957723
aa=base.I32_rotl(Z,t)^base.I32_rotl(Z,u)^base.I32_rotl(Z,v)+(Z&(X^Y)^X&Y)+dG
aQ=G+dG
dH=aN+dr+(aQ&(aO^aP)^aO)+(base.I32_rotl(aQ,q)^base.I32_rotl(aQ,r)^base.I32_rotl(aQ,s))+961987163
ab=base.I32_rotl(aa,t)^base.I32_rotl(aa,u)^base.I32_rotl(aa,v)+(aa&(Y^Z)^Y&Z)+dH
aR=X+dH
dI=aO+ds+(aR&(aQ^aP)^aP)+(base.I32_rotl(aR,q)^base.I32_rotl(aR,r)^base.I32_rotl(aR,s))+1508970993
ac=base.I32_rotl(ab,t)^base.I32_rotl(ab,u)^base.I32_rotl(ab,v)+(ab&(aa^Z)^aa&Z)+dI
aS=Y+dI
dJ=aP+dt+(aS&(aQ^aR)^aQ)+(base.I32_rotl(aS,q)^base.I32_rotl(aS,r)^base.I32_rotl(aS,s))-1841331548
ad=base.I32_rotl(ac,t)^base.I32_rotl(ac,u)^base.I32_rotl(ac,v)+(ac&(ab^aa)^ab&aa)+dJ
aT=Z+dJ
dK=aQ+du+(aT&(aR^aS)^aR)+(base.I32_rotl(aT,q)^base.I32_rotl(aT,r)^base.I32_rotl(aT,s))-1424204075
ae=base.I32_rotl(ad,t)^base.I32_rotl(ad,u)^base.I32_rotl(ad,v)+(ad&(ac^ab)^ac&ab)+dK
aU=aa+dK
dL=aR+dv+(aU&(aT^aS)^aS)+(base.I32_rotl(aU,q)^base.I32_rotl(aU,r)^base.I32_rotl(aU,s))-670586216
af=base.I32_rotl(ae,t)^base.I32_rotl(ae,u)^base.I32_rotl(ae,v)+(ae&(ac^ad)^ac&ad)+dL
aV=ab+dL
dM=aS+dw+(aV&(aU^aT)^aT)+(base.I32_rotl(aV,q)^base.I32_rotl(aV,r)^base.I32_rotl(aV,s))+310598401
ag=base.I32_rotl(af,t)^base.I32_rotl(af,u)^base.I32_rotl(af,v)+(af&(ad^ae)^ad&ae)+dM
aW=ac+dM
dN=aT+dx+(aW&(aV^aU)^aU)+(base.I32_rotl(aW,q)^base.I32_rotl(aW,r)^base.I32_rotl(aW,s))+607225278
ah=base.I32_rotl(ag,t)^base.I32_rotl(ag,u)^base.I32_rotl(ag,v)+(ag&(af^ae)^af&ae)+dN
aX=ad+dN
dO=aU+dy+(aX&(aV^aW)^aV)+(base.I32_rotl(aX,q)^base.I32_rotl(aX,r)^base.I32_rotl(aX,s))+1426881987
ai=base.I32_rotl(ah,t)^base.I32_rotl(ah,u)^base.I32_rotl(ah,v)+(ah&(af^ag)^af&ag)+dO
aY=dO+ae
dP=aV+dz+(aY&(aX^aW)^aW)+(base.I32_rotl(aY,q)^base.I32_rotl(aY,r)^base.I32_rotl(aY,s))+1925078388
aj=base.I32_rotl(ai,t)^base.I32_rotl(ai,u)^base.I32_rotl(ai,v)+(ai&(ah^ag)^ah&ag)+dP
aZ=dP+af
dQ=aW+dA+(aZ&(aX^aY)^aX)+(base.I32_rotl(aZ,q)^base.I32_rotl(aZ,r)^base.I32_rotl(aZ,s))-2132889090
by=base.I32_rotl(aj,t)^base.I32_rotl(aj,u)^base.I32_rotl(aj,v)+(aj&(ah^ai)^ah&ai)+dQ
bE=dQ+ag
dR=aX+dB+(bE&(aY^aZ)^aY)+(base.I32_rotl(bE,q)^base.I32_rotl(bE,r)^base.I32_rotl(bE,s))-1680079193
bR=base.I32_rotl(by,t)^base.I32_rotl(by,u)^base.I32_rotl(by,v)+(by&(aj^ai)^aj&ai)+dR
bS=ah+dR
dS=aY+dC+(bS&(bE^aZ)^aZ)+(base.I32_rotl(bS,q)^base.I32_rotl(bS,r)^base.I32_rotl(bS,s))-1046744716
O=base.I32_rotl(bR,t)^base.I32_rotl(bR,u)^base.I32_rotl(bR,v)+(bR&(by^aj)^by&aj)+dS
b3=by
dT=aj
b4=bE
bF=bR
ak=dS+ai
P=24440832
bT=bS
dU=aZ
j=l
p:cv=9
n=2
fZ= *_i32(a,uint32(b+(j+cv)&cv<<(uint(n)%32)))
dV=1
dW=b+(j+dV)&cv<<(uint(n)%32)
b5= *_i32(a,uint32(dW))
h=10
f0= *_i32(a,uint32(b+(j+h)&h<<(uint(n)%32)))
cw=8
dX=j&cw
D=b+dX<<(uint(n)%32)
cx= *_i32(a,uint32(D)+8)
a0=25
H=14
al=3
Q=15
b6= *_i32(a,uint32(b+(j-dV)&Q<<(uint(n)%32)))
I=13
dY=b5+f0+(base.I32_rotl(cx,a0)^base.I32_rotl(cx,H)^int32(uint32(cx)>>(uint(al)%32)))+(base.I32_rotl(b6,Q)^base.I32_rotl(b6,I)^int32(uint32(b6)>>(uint(h)%32)))
*_i32(a,uint32(dW))=dY
dZ=b+(j+n)&h<<(uint(n)%32)
f1= *_i32(a,uint32(dZ))
cy=11
f2= *_i32(a,uint32(b+(j+cy)&cy<<(uint(n)%32)))
f3= *_i32(a,uint32(D))
b7= *_i32(a,uint32(b+(j+H)&H<<(uint(n)%32)))
bG=f3+(fZ+(base.I32_rotl(b5,a0)^base.I32_rotl(b5,H)^int32(uint32(b5)>>(uint(al)%32))))+(base.I32_rotl(b7,Q)^base.I32_rotl(b7,I)^int32(uint32(b7)>>(uint(h)%32)))
cz= *_i32(a,uint32(D)+12)
d0=f1+(f2+(base.I32_rotl(bG,Q)^base.I32_rotl(bG,I)^int32(uint32(bG)>>(uint(h)%32))))+(base.I32_rotl(cz,a0)^base.I32_rotl(cz,H)^int32(uint32(cz)>>(uint(al)%32)))
*_i32(a,uint32(dZ))=d0
d1=b+(j+al)&cy<<(uint(n)%32)
f4= *_i32(a,uint32(d1))
cA=12
f5= *_i32(a,uint32(b+(j+cA)&cA<<(uint(n)%32)))
cB= *_i32(a,uint32(D)+16)
cC= *_i32(a,uint32(D)+4)
d2=f4+(f5+(base.I32_rotl(cB,a0)^base.I32_rotl(cB,H)^int32(uint32(cB)>>(uint(al)%32))))+(base.I32_rotl(cC,Q)^base.I32_rotl(cC,I)^int32(uint32(cC)>>(uint(h)%32)))
*_i32(a,uint32(d1))=d2
*_i32(a,uint32(D))=bG
d3=b+(j+4)&cA<<(uint(n)%32)
f6= *_i32(a,uint32(d3))
f7= *_i32(a,uint32(b+(j+I)&I<<(uint(n)%32)))
cD= *_i32(a,uint32(D)+20)
cE= *_i32(a,uint32(D)+8)
d4=f6+(f7+(base.I32_rotl(cD,a0)^base.I32_rotl(cD,H)^int32(uint32(cD)>>(uint(al)%32))))+(base.I32_rotl(cE,Q)^base.I32_rotl(cE,I)^int32(uint32(cE)>>(uint(h)%32)))
*_i32(a,uint32(d3))=d4
d5=b+(j+5)&I<<(uint(n)%32)
f8= *_i32(a,uint32(d5))
cF= *_i32(a,uint32(D)+24)
cG= *_i32(a,uint32(D)+12)
d6=b7+f8+(base.I32_rotl(cF,a0)^base.I32_rotl(cF,H)^int32(uint32(cF)>>(uint(al)%32)))+(base.I32_rotl(cG,Q)^base.I32_rotl(cG,I)^int32(uint32(cG)>>(uint(h)%32)))
*_i32(a,uint32(d5))=d6
d7=b+(j+6)&H<<(uint(n)%32)
f9= *_i32(a,uint32(d7))
cH= *_i32(a,uint32(D)+28)
cI= *_i32(a,uint32(D)+16)
d8=b6+f9+(base.I32_rotl(cH,a0)^base.I32_rotl(cH,H)^int32(uint32(cH)>>(uint(al)%32)))+(base.I32_rotl(cI,Q)^base.I32_rotl(cI,I)^int32(uint32(cI)>>(uint(h)%32)))
*_i32(a,uint32(d7))=d8
am=7
d9=b+(j+am)&Q<<(uint(n)%32)
ga= *_i32(a,uint32(d9))
cJ= *_i32(a,uint32(b+(dX^cw)<<(uint(n)%32)))
cK= *_i32(a,uint32(D)+20)
ea=ga+bG+(base.I32_rotl(cJ,a0)^base.I32_rotl(cJ,H)^int32(uint32(cJ)>>(uint(al)%32)))+(base.I32_rotl(cK,Q)^base.I32_rotl(cK,I)^int32(uint32(cK)>>(uint(h)%32)))
*_i32(a,uint32(d9))=ea
gb= *_i32(a,uint32(P- -64))
a1=26
a2=21
eb=gb+(dU+(base.I32_rotl(ak,a1)^base.I32_rotl(ak,a2)^base.I32_rotl(ak,am))+((b4^bT)&ak^b4))+bG
a3=30
a4=19
an=eb+(base.I32_rotl(O,a3)^base.I32_rotl(O,a4)^base.I32_rotl(O,h)+(O&(b3^bF)^b3&bF))
gc= *_i32(a,uint32(P+68))
a5=dT+eb
ec=gc+b4+(a5&(ak^bT)^bT)+(base.I32_rotl(a5,a1)^base.I32_rotl(a5,a2)^base.I32_rotl(a5,am))+dY
ao=base.I32_rotl(an,a3)^base.I32_rotl(an,a4)^base.I32_rotl(an,h)+(an&(O^bF)^O&bF)+ec
gd= *_i32(a,uint32(P+72))
a6=b3+ec
ed=gd+bT+d0+(a6&(a5^ak)^ak)+(base.I32_rotl(a6,a1)^base.I32_rotl(a6,a2)^base.I32_rotl(a6,am))
ap=base.I32_rotl(ao,a3)^base.I32_rotl(ao,a4)^base.I32_rotl(ao,h)+(ao&(an^O)^an&O)+ed
ge= *_i32(a,uint32(P+76))
a7=bF+ed
ee=ge+ak+d2+(a7&(a6^a5)^a5)+(base.I32_rotl(a7,a1)^base.I32_rotl(a7,a2)^base.I32_rotl(a7,am))
aq=base.I32_rotl(ap,a3)^base.I32_rotl(ap,a4)^base.I32_rotl(ap,h)+(ap&(an^ao)^an&ao)+ee
gf= *_i32(a,uint32(P+80))
a8=O+ee
ef=gf+a5+d4+(a8&(a6^a7)^a6)+(base.I32_rotl(a8,a1)^base.I32_rotl(a8,a2)^base.I32_rotl(a8,am))
R=base.I32_rotl(aq,a3)^base.I32_rotl(aq,a4)^base.I32_rotl(aq,h)+(aq&(ao^ap)^ao&ap)+ef
gg= *_i32(a,uint32(P+84))
ar=an+ef
eg=gg+a6+d6+(ar&(a8^a7)^a7)+(base.I32_rotl(ar,a1)^base.I32_rotl(ar,a2)^base.I32_rotl(ar,am))
a9=base.I32_rotl(R,a3)^base.I32_rotl(R,a4)^base.I32_rotl(R,h)+(R&(aq^ap)^aq&ap)+eg
gh= *_i32(a,uint32(P+88))
bz=eg+ao
eh=gh+a7+d8+(bz&(a8^ar)^a8)+(base.I32_rotl(bz,a1)^base.I32_rotl(bz,a2)^base.I32_rotl(bz,am))
bH=base.I32_rotl(a9,a3)^base.I32_rotl(a9,a4)^base.I32_rotl(a9,h)+(a9&(R^aq)^R&aq)+eh
gi= *_i32(a,uint32(P+92))
bI=eh+ap
ei=gi+a8+ea+(bI&(bz^ar)^ar)+(base.I32_rotl(bI,a1)^base.I32_rotl(bI,a2)^base.I32_rotl(bI,am))
ej=base.I32_rotl(bH,a3)^base.I32_rotl(bH,a4)^base.I32_rotl(bH,h)+(bH&(a9^R)^a9&R)+ei
ek=ei+aq
if uint32(j)<56{O=ej
b3=a9
dT=R
b4=bz
bF=bH
ak=ek
P=P+32
bT=bI
dU=ar
j=j+cw
goto p
}
el=ar+cf
*_i32(a,uint32(l0)+28)=el
em=bz+bP
*_i32(a,uint32(l0)+24)=em
en=bI+bD
*_i32(a,uint32(l0)+20)=en
eo=ek+N
*_i32(a,uint32(l0)+16)=eo
ep=R+cg
*_i32(a,uint32(l0)+12)=ep
eq=a9+bQ
*_i32(a,uint32(l0)+8)=eq
er=bH+bx
*_i32(a,uint32(l0)+4)=er
es=ej+G
*_i32(a,uint32(l0))=es
et=dm-1
if et!=0{f=f- -64
dm=et
G=es
N=eo
bx=er
bD=en
bP=em
bQ=eq
cf=el
cg=ep
goto o
}
base.MemoryFill(m,ce,int32(0),int32(68))
b8=l1+b2
bU=l2-b2
goto e
m:base.MemoryCopy(m,dl,l1,b2)
goto n
k:base.MemoryCopy(m,dl,l1,l2)
goto l
}
func Fn20783(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,p,e,f,i,j,c,q,r,s,t,g,d,u int32
var b,v,h,k,w int32
_=s
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
if l2==0{goto a
}
p= *_i32(a,uint32(l0)+396)
if 1<uint32(p){goto e
}
e= *_i32(a,uint32(l0)+368)
f= *_i32(a,uint32(l0)+376)
if f!=0{goto f
}
g=l1
d=l2
g:u= *_i32(a,uint32(l0)+384)
b=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,l0,g,d)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if uint32(e)<=uint32(d){goto h
}
i:if b==0{goto a
}
if b==0{h=b
goto c
}
base.MemoryCopy(m,l0+200,g+d-b,b)
h=b
c: *_i32(a,uint32(l0)+376)=h
a:k=1
j:w=m.G0
m.G0=w+32
return k
d:base.Wasm_trap_unreachable()
for{}
e:k=0
goto j
f:i=l0+200
j=i+f
c=e-f
if uint32(l2)<uint32(c){goto k
}
if c!=0{goto l
}
m:r= *_i32(a,uint32(l0)+384)
s=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,e)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l0)+396)=1
*_i32(a,uint32(l0)+376)=0
g=l1+c
d=l2-c
goto g
k:if l2!=0{goto n
}
o:q= *_i32(a,uint32(l0)+376)
h=q+l2
goto c
n:base.MemoryCopy(m,j,l1,l2)
goto o
l:base.MemoryCopy(m,j,l1,c)
goto m
b:return 0
h: *_i32(a,uint32(l0)+396)=1
goto i
}
func Fn20846(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,k,d,g,l,e,f,b,n,p,o,c int32
if l2==0{goto a
}
h= *_i32(a,uint32(l0)+36)
i= *_i32(a,uint32(l0)+32)
j=i+l2<<3
if uint32(j)<uint32(i){goto b
}
k=h
c: *_i32(a,uint32(l0)+32)=j
*_i32(a,uint32(l0)+36)=k+int32(uint32(l2)>>29)
d= *_i32(a,uint32(l0)+104)
if d!=0{goto d
}
f=l1
b=l2
e:n=int32(uint32(b)>>6)
if n!=0{goto f
}
o=f
c=b
g:if c==0{goto a
}
*_i32(a,uint32(l0)+104)=c
if c==0{goto a
}
base.MemoryCopy(m,l0+40,o,c)
a:return 1
b:k=h+1
goto c
f:Fn20847(m,l0,f,n)
a=m.M
o=f+b&-64
c=b&63
goto g
h:if l2!=0{goto i
}
j:p= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(l0)+104)=p+l2
return 1
d:g=l0+40
l=g+d
if uint32(l2+d|l2)<64{goto h
}
e=64-d
if e!=0{goto k
}
l:Fn20847(m,l0,g,1)
a=m.M
base.MemoryFill(m,g,int32(0),int32(68))
f=l1+e
b=l2-e
goto e
k:base.MemoryCopy(m,l,l1,e)
goto l
i:base.MemoryCopy(m,l,l1,l2)
goto j
}
func Fn21647(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,s,c,k,h,d,e,t,u,b,l,n,v,o,w,x int32
var i,y,p,z,q,r,j,A,B,C,D,E,f int32
g=0
s=m.G0
c=s-16
m.G0=c
if l0==g{f=g
goto c
}
if l1==0{goto b
}
k= *_i32(a,uint32(l1))
if k==0{goto b
}
h=l1
d=k
e=g
f:t=int32(*_u8(a,uint32(d)))
if t!=115{b=e
goto d
}
u=Fn37990(m,8873217,d+1)
a=m.M
if u!=0{b=e
goto d
}
if e!=0{goto g
}
b=h
d:l=h+20
n= *_i32(a,uint32(l))
if n!=0{h=l
d=n
e=b
goto f
}
if b==0{goto b
}
v= *_i32(a,uint32(l0)+44)
if v!=0{j= -1
goto e
}
o= *_i32(a,uint32(l0+8))
if o==0{goto h
}
p=Fn18082(m,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
q=0
if q<p{goto i
}
r=q
j:j=r
e:A=Fn18902(m,b,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto b
}
f=0
c:m.G0=c+16
return f
g:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9111711,242,8674829)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c))=d
Fn17930(m,57,252,9040380,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=0
goto c
b:f=1
goto c
h:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9130650,432,8870331)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=0
Fn17930(m,57,129,i,i)
a=m.M
y=m.ExcPending
if y==0{j=i
goto e
}
a:return 0
i:r=p
goto j
}
func Fn21652(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,s,c,k,h,d,e,t,u,b,l,n,v,o,w,x int32
var i,y,p,z,q,r,j,A,B,C,D,E,f int32
g=0
s=m.G0
c=s-16
m.G0=c
if l0==g{f=g
goto c
}
if l1==0{goto b
}
k= *_i32(a,uint32(l1))
if k==0{goto b
}
h=l1
d=k
e=g
f:t=int32(*_u8(a,uint32(d)))
if t!=115{b=e
goto d
}
u=Fn37990(m,8873217,d+1)
a=m.M
if u!=0{b=e
goto d
}
if e!=0{goto g
}
b=h
d:l=h+20
n= *_i32(a,uint32(l))
if n!=0{h=l
d=n
e=b
goto f
}
if b==0{goto b
}
v= *_i32(a,uint32(l0)+44)
if v!=0{j= -1
goto e
}
o= *_i32(a,uint32(l0+8))
if o==0{goto h
}
p=Fn18082(m,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
q=0
if q<p{goto i
}
r=q
j:j=r
e:A=Fn18902(m,b,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto b
}
f=0
c:m.G0=c+16
return f
g:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9112094,61,8674985)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c))=d
Fn17930(m,57,252,9040380,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=0
goto c
b:f=1
goto c
h:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9130650,432,8870331)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=0
Fn17930(m,57,129,i,i)
a=m.M
y=m.ExcPending
if y==0{j=i
goto e
}
a:return 0
i:r=p
goto j
}
func Fn21671(m*base.Module,l0 int32)int32{a:=m.M
var i,b,j,k,l,n,o,p,q,r,s,t,u,v,w,x int32
var y,z,A,B,C,D,E,F,G,H,I,d,e,c,f,J int32
var K,g,L,h,N,O int32
var P,Q int64
i= *_i32(a,uint32(l0))
b=Fn18827(m,76,9131015,351)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c: *_i32(a,uint32(b)+72)=1
*_i32(a,uint32(b))=i
k= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(l0)+16)
n=Fn20074(m,k,l,b+12,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
p= *_i32(a,uint32(l0)+20)
q= *_i32(a,uint32(l0)+24)
r=Fn20074(m,p,q,b+20,b+24)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
t= *_i32(a,uint32(l0)+28)
u= *_i32(a,uint32(l0)+44)
v=Fn20074(m,t,u,b+28,b+44)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto b
}
x= *_i32(a,uint32(l0)+32)
y= *_i32(a,uint32(l0)+48)
z=Fn20074(m,x,y,b+32,b+48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto b
}
B= *_i32(a,uint32(l0)+36)
C= *_i32(a,uint32(l0)+52)
D=Fn20074(m,B,C,b+36,b+52)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto b
}
F= *_i32(a,uint32(l0)+40)
G= *_i32(a,uint32(l0)+56)
H=Fn20074(m,F,G,b+40,b+56)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto b
}
d=4
e=b+d
c=l0+d
f= *_i32(a,uint32(c)+4)
if f!=0{goto e
}
g=0
f: *_i32(a,uint32(e)+4)=g
L= *_i32(a,uint32(c))
*_i32(a,uint32(e))=L
h=1
g:if h!=0{P= *_i64(a,uint32(l0)+60)
*_i64(a,uint32(b)+60)=P
Q= *_i64(a,uint32(l0)+68)
*_i64(a,uint32(b)+68)=Q
return b
}
b:Fn21672(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn18829(m,b,9131015,384)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
e:J=Fn17989(m,f)
a=m.M
if J!=0{K= *_i32(a,uint32(c)+4)
g=K
goto f
}
h=0
goto g
}
func Fn22217(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,A,B,e,g,h,i,j,k,l,n,o,p,q,r,s int32
var f,t,u,v,w,x,y,z,b,c int32
d=0
A= *_i32(a,uint32(l0)+12)
if uint32(A)<uint32(l2){c=d
goto a
}
B= *_i32(a,uint32(l0)+4)
if B!=0{goto b
}
y= *_i32(a,uint32(l0)+24)
if y==0{c=d
goto a
}
z= *_i32(a,uint32(l0)+36)
if uint32(z)<uint32(l4){goto c
}
b=l4
d:if l1==0{c=b
goto a
}
if b==0{c=b
goto a
}
base.MemoryCopy(m,l1,y,b)
c=b
a:return c
b:if l3==0{c=d
goto a
}
if l3!=1{goto e
}
t=d
f:u= *_i32(a,uint32(l0)+44)
v=u<<13^u
w=int32(uint32(v)>>17)^v
x=w<<5^w
*_i32(a,uint32(l0)+44)=x
*_u8(a,uint32(l1+t))=uint8(x)
g:return l3
e:e=d
h:g= *_i32(a,uint32(l0)+44)
h=13
i=g<<(uint(h)%32)^g
j=17
k=int32(uint32(i)>>(uint(j)%32))^i
l=5
n=k<<(uint(l)%32)^k
*_i32(a,uint32(l0)+44)=n
o=l1+e
*_u8(a,uint32(o))=uint8(n)
p= *_i32(a,uint32(l0)+44)
q=p<<(uint(h)%32)^p
r=int32(uint32(q)>>(uint(j)%32))^q
s=r<<(uint(l)%32)^r
*_i32(a,uint32(l0)+44)=s
*_u8(a,uint32(o+1))=uint8(s)
f=e+2
if l3&-2!=f{e=f
goto h
}
if l3&1==0{goto g
}
t=f
goto f
c:b=z
goto d
}
func Fn22414(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,o,b,h,p,d,q,r,s,t,u,v,w,x,i,e int32
var y,z,A,j,l,B,n,C,k,D,f int32
var g int64
c=0
o=m.G0
b=o-96
m.G0=b
if l0==c{f=c
goto b
}
h= *_i32(a,uint32(l0)+584)
if h==0{f=c
goto b
}
if l1==0{goto e
}
s= *_i32(a,uint32(l0)+300)
if s!=0{i=h
e=l0+268
goto c
}
t= *_i32(a,uint32(l0)+308)
if t==1{goto f
}
u= *_i32(a,uint32(l0)+4)
v=Fn19278(m,u,b- -64,32,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<=0{f=c
goto b
}
x= *_i32(a,uint32(l0)+584)
i=x
e=b- -64
c:y=Fn20678(m,i,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{k=c
goto d
}
A= *_i32(a,uint32(l0))
j=0
l=Fn20679(m,A,1,b,64,j,j,e,j,l1,l2,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if e==l0+268{k=l
goto d
}
n=l
g:Fn18832(m,b- -64,32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k=n
d:Fn18832(m,b,64)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=k
b:m.G0=b+96
return f
e:p= *_i32(a,uint32(l0))
d=0
q=Fn20679(m,p,1,b,64,d,d,d,d,d,l2,l3)
a=m.M
r=m.ExcPending
if r==0{n=q
goto g
}
a:return 0
f:g=0
*_i64(a,uint32(b)+88)=g
*_i64(a,uint32(b)+80)=g
*_i64(a,uint32(b)+72)=g
*_i64(a,uint32(b)+64)=g
i=h
e=b- -64
goto c
}
func Fn22440(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,l,b,n,o,p,g,q,r,e,f,s,t,u,h,i int32
var v,w,j,x,y,z,A,B,C,D,E,c int32
var k,F,G int64
d=0
l=m.G0
b=l-80
m.G0=b
if l0==d{c=d
goto b
}
n=int32(*_u8(a,uint32(l0)+16))
if n&32==0{goto c
}
r= *_i32(a,uint32(l0)+12)
if r==32768{goto d
}
D=Fn22443(m,l0,l1,l2,l3,l4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=D
b:m.G0=b+80
return c
c:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9129927,1203,8410872)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=0
Fn17930(m,57,239,g,g)
a=m.M
q=m.ExcPending
if q==0{c=d
goto b
}
a:return 0
d:e=b+32
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=l2
*_i32(a,uint32(e)+8)=l1
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=8909969
f=b+12
*_i32(a,uint32(f)+16)=0
k=0
*_i64(a,uint32(f)+8)=k
*_i64(a,uint32(f))=k
s= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=s
F= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=F
G= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=G
t=Fn22441(m,l0,b+32)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{c=d
goto b
}
h= *_i32(a,uint32(l0)+24)
if h==0{c=d
goto b
}
i=int32(*_u8(a,uint32(l0)+16))
if i&8==0{goto e
}
y=i&223
*_u8(a,uint32(l0)+16)=uint8(y)
z=Fn17992(m,h,l3,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{c=d
goto b
}
B=Fn22442(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=B
goto b
e:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9129927,847,8895945)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=0
Fn17930(m,57,240,j,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=d
goto b
}
func Fn22629(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ae,f,Z,al,ar,am,as,af,r,an,ag,ao,aa,ah,ab,b int32
var at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI int32
var s,g,d,aJ,h,aK,i,aL,j,k,aM,aN,aO,t,aP,aQ int32
var aR,aS,u,aT,aU,aV,aW,v,aX,aY,aZ,a0,w,a1,a2,a3 int32
var a4,x,a5,a6,a7,a8,y,a9,ba,bb,bc,z,bd,be,bf,bg int32
var A,bh,bi,bj,bk,B,bl,bm,bn,bo,C,bp,bq,br,bs,D int32
var bt,bu,bv,bw,E,bx,by,bz,bA,F,bB,bC,bD,bE,G,bF int32
var bG,bH,bI,H,bJ,bK,bL,bM,bN,bO,ac,c,bP,bQ,bR,bS int32
var bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,I,l,e,b5 int32
var n,b6,o,b7,p,q,b8,b9,ca,J,cb,cc,cd,ce,K,cf int32
var cg,ch,ci,L,cj,ck,cl,cm,N,cn,co,cp,cq,O,cr,cs int32
var ct,cu,P,cv,cw,cx,cy,Q,cz,cA,cB,cC,R,cD,cE,cF int32
var cG,S,cH,cI,cJ,cK,T,cL,cM,cN,cO,U,cP,cQ,cR,cS int32
var V,cT,cU,cV,cW,W,cX,cY,cZ,c0,X,c1,c2,c3,c4,Y int32
var c5,c6,c7,c8,c9,da,ai,aj,ap,ad,ak,aq int32
ae= *_i32(a,uint32(l0)+68)
if uint32(ae)<=uint32(l3){f=l0+128
Z=0
for{al=l1+Z
ar=int32(*_u8(a,uint32(l0)+80))
am=1
as=m.G0
af=16
r=as-af
m.G0=r
an=l2+Z
ag= *_i32(a,uint32(an))
ao= -16711936
aa=8
*_i32(a,uint32(r)+8)=int32(uint32((ag^base.I32_rotr(ag,af))&ao)>>(uint(aa)%32))^base.I32_rotr(ag,aa)
ah= *_i32(a,uint32(an)+4)
*_i32(a,uint32(r)+12)=int32(uint32((ah^base.I32_rotr(ah,af))&ao)>>(uint(aa)%32))^base.I32_rotr(ah,aa)
if int32(uint32(ar)>>(uint(am)%32))&am!=0{ab=r+8
b=l0+200
at= *_i32(a,uint32(f)+60)
au= *_i32(a,uint32(f)+56)
av= *_i32(a,uint32(f)+52)
aw= *_i32(a,uint32(f)+48)
ax= *_i32(a,uint32(f)+44)
ay= *_i32(a,uint32(f)+40)
az= *_i32(a,uint32(f)+36)
aA= *_i32(a,uint32(f)+32)
aB= *_i32(a,uint32(f)+28)
aC= *_i32(a,uint32(f)+24)
aD= *_i32(a,uint32(f)+20)
aE= *_i32(a,uint32(f)+16)
aF= *_i32(a,uint32(f)+12)
aG= *_i32(a,uint32(f)+8)
aH= *_i32(a,uint32(f))
aI= *_i32(a,uint32(ab))
s=aH^aI
g=14
d=1020
aJ= *_i32(a,uint32(b+int32(uint32(s)>>(uint(g)%32))&d)+1024)
h=22
aK= *_i32(a,uint32(b+int32(uint32(s)>>(uint(h)%32))&d))
i=6
aL= *_i32(a,uint32(b+int32(uint32(s)>>(uint(i)%32))&d)+2048)
j=255
k=2
aM= *_i32(a,uint32(b+s&j<<(uint(k)%32))+3072)
aN= *_i32(a,uint32(f)+4)
aO= *_i32(a,uint32(ab)+4)
t=aJ+aK^aL+aM^(aN^aO)
aP= *_i32(a,uint32(b+int32(uint32(t)>>(uint(g)%32))&d)+1024)
aQ= *_i32(a,uint32(b+int32(uint32(t)>>(uint(h)%32))&d))
aR= *_i32(a,uint32(b+int32(uint32(t)>>(uint(i)%32))&d)+2048)
aS= *_i32(a,uint32(b+t&j<<(uint(k)%32))+3072)
u=aG^(aP+aQ^aR+aS)^s
aT= *_i32(a,uint32(b+int32(uint32(u)>>(uint(g)%32))&d)+1024)
aU= *_i32(a,uint32(b+int32(uint32(u)>>(uint(h)%32))&d))
aV= *_i32(a,uint32(b+int32(uint32(u)>>(uint(i)%32))&d)+2048)
aW= *_i32(a,uint32(b+u&j<<(uint(k)%32))+3072)
v=aF^(aT+aU^aV+aW)^t
aX= *_i32(a,uint32(b+int32(uint32(v)>>(uint(g)%32))&d)+1024)
aY= *_i32(a,uint32(b+int32(uint32(v)>>(uint(h)%32))&d))
aZ= *_i32(a,uint32(b+int32(uint32(v)>>(uint(i)%32))&d)+2048)
a0= *_i32(a,uint32(b+v&j<<(uint(k)%32))+3072)
w=aE^(aX+aY^aZ+a0)^u
a1= *_i32(a,uint32(b+int32(uint32(w)>>(uint(g)%32))&d)+1024)
a2= *_i32(a,uint32(b+int32(uint32(w)>>(uint(h)%32))&d))
a3= *_i32(a,uint32(b+int32(uint32(w)>>(uint(i)%32))&d)+2048)
a4= *_i32(a,uint32(b+w&j<<(uint(k)%32))+3072)
x=aD^(a1+a2^a3+a4)^v
a5= *_i32(a,uint32(b+int32(uint32(x)>>(uint(g)%32))&d)+1024)
a6= *_i32(a,uint32(b+int32(uint32(x)>>(uint(h)%32))&d))
a7= *_i32(a,uint32(b+int32(uint32(x)>>(uint(i)%32))&d)+2048)
a8= *_i32(a,uint32(b+x&j<<(uint(k)%32))+3072)
y=aC^(a5+a6^a7+a8)^w
a9= *_i32(a,uint32(b+int32(uint32(y)>>(uint(g)%32))&d)+1024)
ba= *_i32(a,uint32(b+int32(uint32(y)>>(uint(h)%32))&d))
bb= *_i32(a,uint32(b+int32(uint32(y)>>(uint(i)%32))&d)+2048)
bc= *_i32(a,uint32(b+y&j<<(uint(k)%32))+3072)
z=aB^(a9+ba^bb+bc)^x
bd= *_i32(a,uint32(b+int32(uint32(z)>>(uint(g)%32))&d)+1024)
be= *_i32(a,uint32(b+int32(uint32(z)>>(uint(h)%32))&d))
bf= *_i32(a,uint32(b+int32(uint32(z)>>(uint(i)%32))&d)+2048)
bg= *_i32(a,uint32(b+z&j<<(uint(k)%32))+3072)
A=aA^(bd+be^bf+bg)^y
bh= *_i32(a,uint32(b+int32(uint32(A)>>(uint(g)%32))&d)+1024)
bi= *_i32(a,uint32(b+int32(uint32(A)>>(uint(h)%32))&d))
bj= *_i32(a,uint32(b+int32(uint32(A)>>(uint(i)%32))&d)+2048)
bk= *_i32(a,uint32(b+A&j<<(uint(k)%32))+3072)
B=az^(bh+bi^bj+bk)^z
bl= *_i32(a,uint32(b+int32(uint32(B)>>(uint(g)%32))&d)+1024)
bm= *_i32(a,uint32(b+int32(uint32(B)>>(uint(h)%32))&d))
bn= *_i32(a,uint32(b+int32(uint32(B)>>(uint(i)%32))&d)+2048)
bo= *_i32(a,uint32(b+B&j<<(uint(k)%32))+3072)
C=ay^(bl+bm^bn+bo)^A
bp= *_i32(a,uint32(b+int32(uint32(C)>>(uint(g)%32))&d)+1024)
bq= *_i32(a,uint32(b+int32(uint32(C)>>(uint(h)%32))&d))
br= *_i32(a,uint32(b+int32(uint32(C)>>(uint(i)%32))&d)+2048)
bs= *_i32(a,uint32(b+C&j<<(uint(k)%32))+3072)
D=ax^(bp+bq^br+bs)^B
bt= *_i32(a,uint32(b+int32(uint32(D)>>(uint(g)%32))&d)+1024)
bu= *_i32(a,uint32(b+int32(uint32(D)>>(uint(h)%32))&d))
bv= *_i32(a,uint32(b+int32(uint32(D)>>(uint(i)%32))&d)+2048)
bw= *_i32(a,uint32(b+D&j<<(uint(k)%32))+3072)
E=aw^(bt+bu^bv+bw)^C
bx= *_i32(a,uint32(b+int32(uint32(E)>>(uint(g)%32))&d)+1024)
by= *_i32(a,uint32(b+int32(uint32(E)>>(uint(h)%32))&d))
bz= *_i32(a,uint32(b+int32(uint32(E)>>(uint(i)%32))&d)+2048)
bA= *_i32(a,uint32(b+E&j<<(uint(k)%32))+3072)
F=av^(bx+by^bz+bA)^D
bB= *_i32(a,uint32(b+int32(uint32(F)>>(uint(g)%32))&d)+1024)
bC= *_i32(a,uint32(b+int32(uint32(F)>>(uint(h)%32))&d))
bD= *_i32(a,uint32(b+int32(uint32(F)>>(uint(i)%32))&d)+2048)
bE= *_i32(a,uint32(b+F&j<<(uint(k)%32))+3072)
G=au^(bB+bC^bD+bE)^E
bF= *_i32(a,uint32(b+int32(uint32(G)>>(uint(g)%32))&d)+1024)
bG= *_i32(a,uint32(b+int32(uint32(G)>>(uint(h)%32))&d))
bH= *_i32(a,uint32(b+int32(uint32(G)>>(uint(i)%32))&d)+2048)
bI= *_i32(a,uint32(b+G&j<<(uint(k)%32))+3072)
H=at^(bF+bG^bH+bI)^F
bJ= *_i32(a,uint32(b+H&j<<(uint(k)%32))+3072)
bK= *_i32(a,uint32(b+int32(uint32(H)>>(uint(i)%32))&d)+2048)
bL= *_i32(a,uint32(b+int32(uint32(H)>>(uint(g)%32))&d)+1024)
bM= *_i32(a,uint32(b+int32(uint32(H)>>(uint(h)%32))&d))
bN= *_i32(a,uint32(f)+64)
bO= *_i32(a,uint32(f)+68)
*_i32(a,uint32(ab))=bO^H
*_i32(a,uint32(ab)+4)=bN^(bJ+(bK^(bM+bL)))^G
}else{ac=r+8
c=l0+200
bP= *_i32(a,uint32(f)+8)
bQ= *_i32(a,uint32(f)+12)
bR= *_i32(a,uint32(f)+16)
bS= *_i32(a,uint32(f)+20)
bT= *_i32(a,uint32(f)+24)
bU= *_i32(a,uint32(f)+28)
bV= *_i32(a,uint32(f)+32)
bW= *_i32(a,uint32(f)+36)
bX= *_i32(a,uint32(f)+40)
bY= *_i32(a,uint32(f)+44)
bZ= *_i32(a,uint32(f)+48)
b0= *_i32(a,uint32(f)+52)
b1= *_i32(a,uint32(f)+56)
b2= *_i32(a,uint32(f)+60)
b3= *_i32(a,uint32(f)+68)
b4= *_i32(a,uint32(ac))
I=b3^b4
l=14
e=1020
b5= *_i32(a,uint32(c+int32(uint32(I)>>(uint(l)%32))&e)+1024)
n=22
b6= *_i32(a,uint32(c+int32(uint32(I)>>(uint(n)%32))&e))
o=6
b7= *_i32(a,uint32(c+int32(uint32(I)>>(uint(o)%32))&e)+2048)
p=255
q=2
b8= *_i32(a,uint32(c+I&p<<(uint(q)%32))+3072)
b9= *_i32(a,uint32(f)+64)
ca= *_i32(a,uint32(ac)+4)
J=b5+b6^b7+b8^(b9^ca)
cb= *_i32(a,uint32(c+int32(uint32(J)>>(uint(l)%32))&e)+1024)
cc= *_i32(a,uint32(c+int32(uint32(J)>>(uint(n)%32))&e))
cd= *_i32(a,uint32(c+int32(uint32(J)>>(uint(o)%32))&e)+2048)
ce= *_i32(a,uint32(c+J&p<<(uint(q)%32))+3072)
K=b2^(cb+cc^cd+ce)^I
cf= *_i32(a,uint32(c+int32(uint32(K)>>(uint(l)%32))&e)+1024)
cg= *_i32(a,uint32(c+int32(uint32(K)>>(uint(n)%32))&e))
ch= *_i32(a,uint32(c+int32(uint32(K)>>(uint(o)%32))&e)+2048)
ci= *_i32(a,uint32(c+K&p<<(uint(q)%32))+3072)
L=b1^(cf+cg^ch+ci)^J
cj= *_i32(a,uint32(c+int32(uint32(L)>>(uint(l)%32))&e)+1024)
ck= *_i32(a,uint32(c+int32(uint32(L)>>(uint(n)%32))&e))
cl= *_i32(a,uint32(c+int32(uint32(L)>>(uint(o)%32))&e)+2048)
cm= *_i32(a,uint32(c+L&p<<(uint(q)%32))+3072)
N=b0^(cj+ck^cl+cm)^K
cn= *_i32(a,uint32(c+int32(uint32(N)>>(uint(l)%32))&e)+1024)
co= *_i32(a,uint32(c+int32(uint32(N)>>(uint(n)%32))&e))
cp= *_i32(a,uint32(c+int32(uint32(N)>>(uint(o)%32))&e)+2048)
cq= *_i32(a,uint32(c+N&p<<(uint(q)%32))+3072)
O=bZ^(cn+co^cp+cq)^L
cr= *_i32(a,uint32(c+int32(uint32(O)>>(uint(l)%32))&e)+1024)
cs= *_i32(a,uint32(c+int32(uint32(O)>>(uint(n)%32))&e))
ct= *_i32(a,uint32(c+int32(uint32(O)>>(uint(o)%32))&e)+2048)
cu= *_i32(a,uint32(c+O&p<<(uint(q)%32))+3072)
P=bY^(cr+cs^ct+cu)^N
cv= *_i32(a,uint32(c+int32(uint32(P)>>(uint(l)%32))&e)+1024)
cw= *_i32(a,uint32(c+int32(uint32(P)>>(uint(n)%32))&e))
cx= *_i32(a,uint32(c+int32(uint32(P)>>(uint(o)%32))&e)+2048)
cy= *_i32(a,uint32(c+P&p<<(uint(q)%32))+3072)
Q=bX^(cv+cw^cx+cy)^O
cz= *_i32(a,uint32(c+int32(uint32(Q)>>(uint(l)%32))&e)+1024)
cA= *_i32(a,uint32(c+int32(uint32(Q)>>(uint(n)%32))&e))
cB= *_i32(a,uint32(c+int32(uint32(Q)>>(uint(o)%32))&e)+2048)
cC= *_i32(a,uint32(c+Q&p<<(uint(q)%32))+3072)
R=bW^(cz+cA^cB+cC)^P
cD= *_i32(a,uint32(c+int32(uint32(R)>>(uint(l)%32))&e)+1024)
cE= *_i32(a,uint32(c+int32(uint32(R)>>(uint(n)%32))&e))
cF= *_i32(a,uint32(c+int32(uint32(R)>>(uint(o)%32))&e)+2048)
cG= *_i32(a,uint32(c+R&p<<(uint(q)%32))+3072)
S=bV^(cD+cE^cF+cG)^Q
cH= *_i32(a,uint32(c+int32(uint32(S)>>(uint(l)%32))&e)+1024)
cI= *_i32(a,uint32(c+int32(uint32(S)>>(uint(n)%32))&e))
cJ= *_i32(a,uint32(c+int32(uint32(S)>>(uint(o)%32))&e)+2048)
cK= *_i32(a,uint32(c+S&p<<(uint(q)%32))+3072)
T=bU^(cH+cI^cJ+cK)^R
cL= *_i32(a,uint32(c+int32(uint32(T)>>(uint(l)%32))&e)+1024)
cM= *_i32(a,uint32(c+int32(uint32(T)>>(uint(n)%32))&e))
cN= *_i32(a,uint32(c+int32(uint32(T)>>(uint(o)%32))&e)+2048)
cO= *_i32(a,uint32(c+T&p<<(uint(q)%32))+3072)
U=bT^(cL+cM^cN+cO)^S
cP= *_i32(a,uint32(c+int32(uint32(U)>>(uint(l)%32))&e)+1024)
cQ= *_i32(a,uint32(c+int32(uint32(U)>>(uint(n)%32))&e))
cR= *_i32(a,uint32(c+int32(uint32(U)>>(uint(o)%32))&e)+2048)
cS= *_i32(a,uint32(c+U&p<<(uint(q)%32))+3072)
V=bS^(cP+cQ^cR+cS)^T
cT= *_i32(a,uint32(c+int32(uint32(V)>>(uint(l)%32))&e)+1024)
cU= *_i32(a,uint32(c+int32(uint32(V)>>(uint(n)%32))&e))
cV= *_i32(a,uint32(c+int32(uint32(V)>>(uint(o)%32))&e)+2048)
cW= *_i32(a,uint32(c+V&p<<(uint(q)%32))+3072)
W=bR^(cT+cU^cV+cW)^U
cX= *_i32(a,uint32(c+int32(uint32(W)>>(uint(l)%32))&e)+1024)
cY= *_i32(a,uint32(c+int32(uint32(W)>>(uint(n)%32))&e))
cZ= *_i32(a,uint32(c+int32(uint32(W)>>(uint(o)%32))&e)+2048)
c0= *_i32(a,uint32(c+W&p<<(uint(q)%32))+3072)
X=bQ^(cX+cY^cZ+c0)^V
c1= *_i32(a,uint32(c+int32(uint32(X)>>(uint(l)%32))&e)+1024)
c2= *_i32(a,uint32(c+int32(uint32(X)>>(uint(n)%32))&e))
c3= *_i32(a,uint32(c+int32(uint32(X)>>(uint(o)%32))&e)+2048)
c4= *_i32(a,uint32(c+X&p<<(uint(q)%32))+3072)
Y=bP^(c1+c2^c3+c4)^W
c5= *_i32(a,uint32(c+Y&p<<(uint(q)%32))+3072)
c6= *_i32(a,uint32(c+int32(uint32(Y)>>(uint(o)%32))&e)+2048)
c7= *_i32(a,uint32(c+int32(uint32(Y)>>(uint(l)%32))&e)+1024)
c8= *_i32(a,uint32(c+int32(uint32(Y)>>(uint(n)%32))&e))
c9= *_i32(a,uint32(f)+4)
da= *_i32(a,uint32(f))
*_i32(a,uint32(ac))=da^Y
*_i32(a,uint32(ac)+4)=c9^(c5+(c6^(c8+c7)))^X
}
ai= *_i32(a,uint32(r)+8)
aj=16
ap= -16711936
ad=8
*_i32(a,uint32(al))=int32(uint32((ai^base.I32_rotr(ai,aj))&ap)>>(uint(ad)%32))^base.I32_rotr(ai,ad)
ak= *_i32(a,uint32(r)+12)
*_i32(a,uint32(al)+4)=int32(uint32((ak^base.I32_rotr(ak,aj))&ap)>>(uint(ad)%32))^base.I32_rotr(ak,ad)
m.G0=r+aj
aq=Z+ae
if uint32(aq)<=uint32(l3-ae){Z=aq
continue
}
break
break
}
}else{}
return 1
}
func Fn22644(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ao,b,s,az,bb,aA,bc,ap,r,aB,aq,aC,t,ar,u,bd int32
var be,bf,bg,bh,aD,bi,bj,v,e,f,bk,g,c,bl,h,bm int32
var i,bn,aE,bo,bp,w,bq,br,bs,bt,aF,bu,x,bv,bw,bx int32
var by,aG,bz,bA,y,bB,bC,bD,bE,aH,bF,bG,z,bH,bI,bJ int32
var bK,aI,bL,A,bM,bN,bO,bP,aJ,bQ,bR,B,bS,bT,bU,bV int32
var aK,bW,bX,C,bY,bZ,b0,b1,aL,b2,D,b3,b4,b5,b6,aM int32
var b7,b8,E,b9,ca,cb,cc,aN,cd,ce,F,cf,cg,ch,ci,as int32
var cj,G,ck,cl,cm,cn,at,co,cp,cq,cr,H,I,J,cs,K int32
var j,ct,L,cu,N,cv,aO,cw,cx,O,cy,cz,cA,cB,aP,cC int32
var P,cD,cE,cF,cG,aQ,cH,cI,Q,cJ,cK,cL,cM,aR,aS,R int32
var au,aT,cN,cO,cP,cQ,cR,cS,S,T,U,cT,V,k,cU,W int32
var cV,X,cW,aU,cX,Y,cY,cZ,c0,c1,aV,c2,c3,Z,c4,c5 int32
var c6,c7,aW,c8,c9,aa,da,db,dc,dd,av,aX,de,df,dg,dh int32
var di,ab,l,n,dj,o,d,dk,p,dl,q,dm,aY,dn,do,ac int32
var dp,dq,dr,ds,aZ,dt,du,ad,dv,dw,dx,dy,a0,dz,ae,dA int32
var dB,dC,dD,a1,dE,dF,af,dG,dH,dI,dJ,a2,dK,dL,ag,dM int32
var dN,dO,dP,a3,dQ,ah,dR,dS,dT,dU,a4,dV,dW,ai,dX,dY int32
var dZ,d0,a5,d1,d2,aj,d3,d4,d5,d6,a6,d7,ak,d8,d9,ea int32
var eb,a7,ec,ed,al,ee,ef,eg,eh,a8,am,ei,ej,ek,el,aw int32
var ax,a9,an,ay,ba int32
ao= *_i32(a,uint32(l0)+68)
if uint32(ao)<=uint32(l3){b=l0+128
s=0
for{az=l1+s
bb=int32(*_u8(a,uint32(l0)+80))
aA=1
bc=m.G0
ap=16
r=bc-ap
m.G0=r
aB=l2+s
aq= *_i32(a,uint32(aB))
aC= -16711936
t=8
*_i32(a,uint32(r)+8)=int32(uint32((aq^base.I32_rotr(aq,ap))&aC)>>(uint(t)%32))^base.I32_rotr(aq,t)
ar= *_i32(a,uint32(aB)+4)
*_i32(a,uint32(r)+12)=int32(uint32((ar^base.I32_rotr(ar,ap))&aC)>>(uint(t)%32))^base.I32_rotr(ar,t)
if int32(uint32(bb)>>(uint(aA)%32))&aA!=0{u=r+8
bd= *_i32(a,uint32(b)+88)
be= *_i32(a,uint32(b)+64)
bf= *_i32(a,uint32(b)+40)
bg= *_i32(a,uint32(b)+16)
bh= *_i32(a,uint32(u))
aD= *_i32(a,uint32(u)+4)
bi= *_i32(a,uint32(b))
bj= *_i32(a,uint32(b)+4)
v=base.I32_rotl(aD+bi,bj)
e=255
f=2
bk= *_i32(a,uint32(v&e<<(uint(f)%32))+uint32(_consts[143]))
g=6
c=1020
bl= *_i32(a,uint32(int32(uint32(v)>>(uint(g)%32))&c)+uint32(_consts[144]))
h=22
bm= *_i32(a,uint32(int32(uint32(v)>>(uint(h)%32))&c)+uint32(_consts[145]))
i=14
bn= *_i32(a,uint32(int32(uint32(v)>>(uint(i)%32))&c)+uint32(_consts[146]))
aE=bh^(bk^bl-bm+bn)
bo= *_i32(a,uint32(b)+8)
bp= *_i32(a,uint32(b)+12)
w=base.I32_rotl(aE^bo,bp)
bq= *_i32(a,uint32(int32(uint32(w)>>(uint(i)%32))&c)+uint32(_consts[146]))
br= *_i32(a,uint32(int32(uint32(w)>>(uint(h)%32))&c)+uint32(_consts[145]))
bs= *_i32(a,uint32(int32(uint32(w)>>(uint(g)%32))&c)+uint32(_consts[144]))
bt= *_i32(a,uint32(w&e<<(uint(f)%32))+uint32(_consts[143]))
aF=bq^(br+(bs-bt))^aD
bu= *_i32(a,uint32(b)+20)
x=base.I32_rotl(bg-aF,bu)
bv= *_i32(a,uint32(x&e<<(uint(f)%32))+uint32(_consts[143]))
bw= *_i32(a,uint32(int32(uint32(x)>>(uint(g)%32))&c)+uint32(_consts[144]))
bx= *_i32(a,uint32(int32(uint32(x)>>(uint(h)%32))&c)+uint32(_consts[145]))
by= *_i32(a,uint32(int32(uint32(x)>>(uint(i)%32))&c)+uint32(_consts[146]))
aG=bv+bw^bx-by^aE
bz= *_i32(a,uint32(b)+24)
bA= *_i32(a,uint32(b)+28)
y=base.I32_rotl(aG+bz,bA)
bB= *_i32(a,uint32(y&e<<(uint(f)%32))+uint32(_consts[143]))
bC= *_i32(a,uint32(int32(uint32(y)>>(uint(g)%32))&c)+uint32(_consts[144]))
bD= *_i32(a,uint32(int32(uint32(y)>>(uint(h)%32))&c)+uint32(_consts[145]))
bE= *_i32(a,uint32(int32(uint32(y)>>(uint(i)%32))&c)+uint32(_consts[146]))
aH=bB^bC-bD+bE^aF
bF= *_i32(a,uint32(b)+32)
bG= *_i32(a,uint32(b)+36)
z=base.I32_rotl(aH^bF,bG)
bH= *_i32(a,uint32(int32(uint32(z)>>(uint(i)%32))&c)+uint32(_consts[146]))
bI= *_i32(a,uint32(int32(uint32(z)>>(uint(h)%32))&c)+uint32(_consts[145]))
bJ= *_i32(a,uint32(int32(uint32(z)>>(uint(g)%32))&c)+uint32(_consts[144]))
bK= *_i32(a,uint32(z&e<<(uint(f)%32))+uint32(_consts[143]))
aI=bH^(bI+(bJ-bK))^aG
bL= *_i32(a,uint32(b)+44)
A=base.I32_rotl(bf-aI,bL)
bM= *_i32(a,uint32(A&e<<(uint(f)%32))+uint32(_consts[143]))
bN= *_i32(a,uint32(int32(uint32(A)>>(uint(g)%32))&c)+uint32(_consts[144]))
bO= *_i32(a,uint32(int32(uint32(A)>>(uint(h)%32))&c)+uint32(_consts[145]))
bP= *_i32(a,uint32(int32(uint32(A)>>(uint(i)%32))&c)+uint32(_consts[146]))
aJ=bM+bN^bO-bP^aH
bQ= *_i32(a,uint32(b)+48)
bR= *_i32(a,uint32(b)+52)
B=base.I32_rotl(aJ+bQ,bR)
bS= *_i32(a,uint32(B&e<<(uint(f)%32))+uint32(_consts[143]))
bT= *_i32(a,uint32(int32(uint32(B)>>(uint(g)%32))&c)+uint32(_consts[144]))
bU= *_i32(a,uint32(int32(uint32(B)>>(uint(h)%32))&c)+uint32(_consts[145]))
bV= *_i32(a,uint32(int32(uint32(B)>>(uint(i)%32))&c)+uint32(_consts[146]))
aK=bS^bT-bU+bV^aI
bW= *_i32(a,uint32(b)+56)
bX= *_i32(a,uint32(b)+60)
C=base.I32_rotl(aK^bW,bX)
bY= *_i32(a,uint32(int32(uint32(C)>>(uint(i)%32))&c)+uint32(_consts[146]))
bZ= *_i32(a,uint32(int32(uint32(C)>>(uint(h)%32))&c)+uint32(_consts[145]))
b0= *_i32(a,uint32(int32(uint32(C)>>(uint(g)%32))&c)+uint32(_consts[144]))
b1= *_i32(a,uint32(C&e<<(uint(f)%32))+uint32(_consts[143]))
aL=bY^(bZ+(b0-b1))^aJ
b2= *_i32(a,uint32(b)+68)
D=base.I32_rotl(be-aL,b2)
b3= *_i32(a,uint32(D&e<<(uint(f)%32))+uint32(_consts[143]))
b4= *_i32(a,uint32(int32(uint32(D)>>(uint(g)%32))&c)+uint32(_consts[144]))
b5= *_i32(a,uint32(int32(uint32(D)>>(uint(h)%32))&c)+uint32(_consts[145]))
b6= *_i32(a,uint32(int32(uint32(D)>>(uint(i)%32))&c)+uint32(_consts[146]))
aM=b3+b4^b5-b6^aK
b7= *_i32(a,uint32(b)+72)
b8= *_i32(a,uint32(b)+76)
E=base.I32_rotl(aM+b7,b8)
b9= *_i32(a,uint32(E&e<<(uint(f)%32))+uint32(_consts[143]))
ca= *_i32(a,uint32(int32(uint32(E)>>(uint(g)%32))&c)+uint32(_consts[144]))
cb= *_i32(a,uint32(int32(uint32(E)>>(uint(h)%32))&c)+uint32(_consts[145]))
cc= *_i32(a,uint32(int32(uint32(E)>>(uint(i)%32))&c)+uint32(_consts[146]))
aN=b9^ca-cb+cc^aL
cd= *_i32(a,uint32(b)+80)
ce= *_i32(a,uint32(b)+84)
F=base.I32_rotl(aN^cd,ce)
cf= *_i32(a,uint32(int32(uint32(F)>>(uint(i)%32))&c)+uint32(_consts[146]))
cg= *_i32(a,uint32(int32(uint32(F)>>(uint(h)%32))&c)+uint32(_consts[145]))
ch= *_i32(a,uint32(int32(uint32(F)>>(uint(g)%32))&c)+uint32(_consts[144]))
ci= *_i32(a,uint32(F&e<<(uint(f)%32))+uint32(_consts[143]))
as=cf^(cg+(ch-ci))^aM
cj= *_i32(a,uint32(b)+92)
G=base.I32_rotl(bd-as,cj)
ck= *_i32(a,uint32(G&e<<(uint(f)%32))+uint32(_consts[143]))
cl= *_i32(a,uint32(int32(uint32(G)>>(uint(g)%32))&c)+uint32(_consts[144]))
cm= *_i32(a,uint32(int32(uint32(G)>>(uint(h)%32))&c)+uint32(_consts[145]))
cn= *_i32(a,uint32(int32(uint32(G)>>(uint(i)%32))&c)+uint32(_consts[146]))
at=ck+cl^cm-cn^aN
co= *_i32(a,uint32(b)+128)
if co!=0{aR=as
aS=at
}else{cp= *_i32(a,uint32(b)+112)
cq= *_i32(a,uint32(b)+96)
cr= *_i32(a,uint32(b)+100)
H=base.I32_rotl(cq+at,cr)
I=255
J=2
cs= *_i32(a,uint32(H&I<<(uint(J)%32))+uint32(_consts[143]))
K=6
j=1020
ct= *_i32(a,uint32(int32(uint32(H)>>(uint(K)%32))&j)+uint32(_consts[144]))
L=22
cu= *_i32(a,uint32(int32(uint32(H)>>(uint(L)%32))&j)+uint32(_consts[145]))
N=14
cv= *_i32(a,uint32(int32(uint32(H)>>(uint(N)%32))&j)+uint32(_consts[146]))
aO=cs^ct-cu+cv^as
cw= *_i32(a,uint32(b)+104)
cx= *_i32(a,uint32(b)+108)
O=base.I32_rotl(aO^cw,cx)
cy= *_i32(a,uint32(int32(uint32(O)>>(uint(N)%32))&j)+uint32(_consts[146]))
cz= *_i32(a,uint32(int32(uint32(O)>>(uint(L)%32))&j)+uint32(_consts[145]))
cA= *_i32(a,uint32(int32(uint32(O)>>(uint(K)%32))&j)+uint32(_consts[144]))
cB= *_i32(a,uint32(O&I<<(uint(J)%32))+uint32(_consts[143]))
aP=cy^(cz+(cA-cB))^at
cC= *_i32(a,uint32(b)+116)
P=base.I32_rotl(cp-aP,cC)
cD= *_i32(a,uint32(P&I<<(uint(J)%32))+uint32(_consts[143]))
cE= *_i32(a,uint32(int32(uint32(P)>>(uint(K)%32))&j)+uint32(_consts[144]))
cF= *_i32(a,uint32(int32(uint32(P)>>(uint(L)%32))&j)+uint32(_consts[145]))
cG= *_i32(a,uint32(int32(uint32(P)>>(uint(N)%32))&j)+uint32(_consts[146]))
aQ=cD+cE^cF-cG^aO
cH= *_i32(a,uint32(b)+120)
cI= *_i32(a,uint32(b)+124)
Q=base.I32_rotl(aQ+cH,cI)
cJ= *_i32(a,uint32(Q&I<<(uint(J)%32))+uint32(_consts[143]))
cK= *_i32(a,uint32(int32(uint32(Q)>>(uint(K)%32))&j)+uint32(_consts[144]))
cL= *_i32(a,uint32(int32(uint32(Q)>>(uint(L)%32))&j)+uint32(_consts[145]))
cM= *_i32(a,uint32(int32(uint32(Q)>>(uint(N)%32))&j)+uint32(_consts[146]))
aR=aQ
aS=cJ^cK-cL+cM^aP
}
*_i32(a,uint32(u))=aS
*_i32(a,uint32(u)+4)=aR
}else{R=r+8
au= *_i32(a,uint32(R)+4)
aT= *_i32(a,uint32(R))
cN= *_i32(a,uint32(b)+4)
cO= *_i32(a,uint32(b))
cP= *_i32(a,uint32(b)+128)
if cP==0{cQ= *_i32(a,uint32(b)+112)
cR= *_i32(a,uint32(b)+120)
cS= *_i32(a,uint32(b)+124)
S=base.I32_rotl(cR+au,cS)
T=255
U=2
cT= *_i32(a,uint32(S&T<<(uint(U)%32))+uint32(_consts[143]))
V=6
k=1020
cU= *_i32(a,uint32(int32(uint32(S)>>(uint(V)%32))&k)+uint32(_consts[144]))
W=22
cV= *_i32(a,uint32(int32(uint32(S)>>(uint(W)%32))&k)+uint32(_consts[145]))
X=14
cW= *_i32(a,uint32(int32(uint32(S)>>(uint(X)%32))&k)+uint32(_consts[146]))
aU=cT^cU-cV+cW^aT
cX= *_i32(a,uint32(b)+116)
Y=base.I32_rotl(cQ-aU,cX)
cY= *_i32(a,uint32(Y&T<<(uint(U)%32))+uint32(_consts[143]))
cZ= *_i32(a,uint32(int32(uint32(Y)>>(uint(V)%32))&k)+uint32(_consts[144]))
c0= *_i32(a,uint32(int32(uint32(Y)>>(uint(W)%32))&k)+uint32(_consts[145]))
c1= *_i32(a,uint32(int32(uint32(Y)>>(uint(X)%32))&k)+uint32(_consts[146]))
aV=cY+cZ^c0-c1^au
c2= *_i32(a,uint32(b)+104)
c3= *_i32(a,uint32(b)+108)
Z=base.I32_rotl(aV^c2,c3)
c4= *_i32(a,uint32(int32(uint32(Z)>>(uint(X)%32))&k)+uint32(_consts[146]))
c5= *_i32(a,uint32(int32(uint32(Z)>>(uint(W)%32))&k)+uint32(_consts[145]))
c6= *_i32(a,uint32(int32(uint32(Z)>>(uint(V)%32))&k)+uint32(_consts[144]))
c7= *_i32(a,uint32(Z&T<<(uint(U)%32))+uint32(_consts[143]))
aW=c4^(c5+(c6-c7))^aU
c8= *_i32(a,uint32(b)+96)
c9= *_i32(a,uint32(b)+100)
aa=base.I32_rotl(aW+c8,c9)
da= *_i32(a,uint32(aa&T<<(uint(U)%32))+uint32(_consts[143]))
db= *_i32(a,uint32(int32(uint32(aa)>>(uint(V)%32))&k)+uint32(_consts[144]))
dc= *_i32(a,uint32(int32(uint32(aa)>>(uint(W)%32))&k)+uint32(_consts[145]))
dd= *_i32(a,uint32(int32(uint32(aa)>>(uint(X)%32))&k)+uint32(_consts[146]))
av=da^db-dc+dd^aV
aX=aW
}else{av=au
aX=aT
}
de= *_i32(a,uint32(b)+16)
df= *_i32(a,uint32(b)+40)
dg= *_i32(a,uint32(b)+64)
dh= *_i32(a,uint32(b)+88)
di= *_i32(a,uint32(b)+92)
ab=base.I32_rotl(dh-av,di)
l=255
n=2
dj= *_i32(a,uint32(ab&l<<(uint(n)%32))+uint32(_consts[143]))
o=6
d=1020
dk= *_i32(a,uint32(int32(uint32(ab)>>(uint(o)%32))&d)+uint32(_consts[144]))
p=22
dl= *_i32(a,uint32(int32(uint32(ab)>>(uint(p)%32))&d)+uint32(_consts[145]))
q=14
dm= *_i32(a,uint32(int32(uint32(ab)>>(uint(q)%32))&d)+uint32(_consts[146]))
aY=dj+dk^dl-dm^aX
dn= *_i32(a,uint32(b)+80)
do= *_i32(a,uint32(b)+84)
ac=base.I32_rotl(aY^dn,do)
dp= *_i32(a,uint32(int32(uint32(ac)>>(uint(q)%32))&d)+uint32(_consts[146]))
dq= *_i32(a,uint32(int32(uint32(ac)>>(uint(p)%32))&d)+uint32(_consts[145]))
dr= *_i32(a,uint32(int32(uint32(ac)>>(uint(o)%32))&d)+uint32(_consts[144]))
ds= *_i32(a,uint32(ac&l<<(uint(n)%32))+uint32(_consts[143]))
aZ=dp^(dq+(dr-ds))^av
dt= *_i32(a,uint32(b)+72)
du= *_i32(a,uint32(b)+76)
ad=base.I32_rotl(aZ+dt,du)
dv= *_i32(a,uint32(ad&l<<(uint(n)%32))+uint32(_consts[143]))
dw= *_i32(a,uint32(int32(uint32(ad)>>(uint(o)%32))&d)+uint32(_consts[144]))
dx= *_i32(a,uint32(int32(uint32(ad)>>(uint(p)%32))&d)+uint32(_consts[145]))
dy= *_i32(a,uint32(int32(uint32(ad)>>(uint(q)%32))&d)+uint32(_consts[146]))
a0=dv^dw-dx+dy^aY
dz= *_i32(a,uint32(b)+68)
ae=base.I32_rotl(dg-a0,dz)
dA= *_i32(a,uint32(ae&l<<(uint(n)%32))+uint32(_consts[143]))
dB= *_i32(a,uint32(int32(uint32(ae)>>(uint(o)%32))&d)+uint32(_consts[144]))
dC= *_i32(a,uint32(int32(uint32(ae)>>(uint(p)%32))&d)+uint32(_consts[145]))
dD= *_i32(a,uint32(int32(uint32(ae)>>(uint(q)%32))&d)+uint32(_consts[146]))
a1=dA+dB^dC-dD^aZ
dE= *_i32(a,uint32(b)+56)
dF= *_i32(a,uint32(b)+60)
af=base.I32_rotl(a1^dE,dF)
dG= *_i32(a,uint32(int32(uint32(af)>>(uint(q)%32))&d)+uint32(_consts[146]))
dH= *_i32(a,uint32(int32(uint32(af)>>(uint(p)%32))&d)+uint32(_consts[145]))
dI= *_i32(a,uint32(int32(uint32(af)>>(uint(o)%32))&d)+uint32(_consts[144]))
dJ= *_i32(a,uint32(af&l<<(uint(n)%32))+uint32(_consts[143]))
a2=dG^(dH+(dI-dJ))^a0
dK= *_i32(a,uint32(b)+48)
dL= *_i32(a,uint32(b)+52)
ag=base.I32_rotl(a2+dK,dL)
dM= *_i32(a,uint32(ag&l<<(uint(n)%32))+uint32(_consts[143]))
dN= *_i32(a,uint32(int32(uint32(ag)>>(uint(o)%32))&d)+uint32(_consts[144]))
dO= *_i32(a,uint32(int32(uint32(ag)>>(uint(p)%32))&d)+uint32(_consts[145]))
dP= *_i32(a,uint32(int32(uint32(ag)>>(uint(q)%32))&d)+uint32(_consts[146]))
a3=dM^dN-dO+dP^a1
dQ= *_i32(a,uint32(b)+44)
ah=base.I32_rotl(df-a3,dQ)
dR= *_i32(a,uint32(ah&l<<(uint(n)%32))+uint32(_consts[143]))
dS= *_i32(a,uint32(int32(uint32(ah)>>(uint(o)%32))&d)+uint32(_consts[144]))
dT= *_i32(a,uint32(int32(uint32(ah)>>(uint(p)%32))&d)+uint32(_consts[145]))
dU= *_i32(a,uint32(int32(uint32(ah)>>(uint(q)%32))&d)+uint32(_consts[146]))
a4=dR+dS^dT-dU^a2
dV= *_i32(a,uint32(b)+32)
dW= *_i32(a,uint32(b)+36)
ai=base.I32_rotl(a4^dV,dW)
dX= *_i32(a,uint32(int32(uint32(ai)>>(uint(q)%32))&d)+uint32(_consts[146]))
dY= *_i32(a,uint32(int32(uint32(ai)>>(uint(p)%32))&d)+uint32(_consts[145]))
dZ= *_i32(a,uint32(int32(uint32(ai)>>(uint(o)%32))&d)+uint32(_consts[144]))
d0= *_i32(a,uint32(ai&l<<(uint(n)%32))+uint32(_consts[143]))
a5=dX^(dY+(dZ-d0))^a3
d1= *_i32(a,uint32(b)+24)
d2= *_i32(a,uint32(b)+28)
aj=base.I32_rotl(a5+d1,d2)
d3= *_i32(a,uint32(aj&l<<(uint(n)%32))+uint32(_consts[143]))
d4= *_i32(a,uint32(int32(uint32(aj)>>(uint(o)%32))&d)+uint32(_consts[144]))
d5= *_i32(a,uint32(int32(uint32(aj)>>(uint(p)%32))&d)+uint32(_consts[145]))
d6= *_i32(a,uint32(int32(uint32(aj)>>(uint(q)%32))&d)+uint32(_consts[146]))
a6=d3^d4-d5+d6^a4
d7= *_i32(a,uint32(b)+20)
ak=base.I32_rotl(de-a6,d7)
d8= *_i32(a,uint32(ak&l<<(uint(n)%32))+uint32(_consts[143]))
d9= *_i32(a,uint32(int32(uint32(ak)>>(uint(o)%32))&d)+uint32(_consts[144]))
ea= *_i32(a,uint32(int32(uint32(ak)>>(uint(p)%32))&d)+uint32(_consts[145]))
eb= *_i32(a,uint32(int32(uint32(ak)>>(uint(q)%32))&d)+uint32(_consts[146]))
a7=d8+d9^ea-eb^a5
ec= *_i32(a,uint32(b)+8)
ed= *_i32(a,uint32(b)+12)
al=base.I32_rotl(a7^ec,ed)
ee= *_i32(a,uint32(int32(uint32(al)>>(uint(q)%32))&d)+uint32(_consts[146]))
ef= *_i32(a,uint32(int32(uint32(al)>>(uint(p)%32))&d)+uint32(_consts[145]))
eg= *_i32(a,uint32(int32(uint32(al)>>(uint(o)%32))&d)+uint32(_consts[144]))
eh= *_i32(a,uint32(al&l<<(uint(n)%32))+uint32(_consts[143]))
a8=ee^(ef+(eg-eh))^a6
*_i32(a,uint32(R)+4)=a8
am=base.I32_rotl(a8+cO,cN)
ei= *_i32(a,uint32(am&l<<(uint(n)%32))+uint32(_consts[143]))
ej= *_i32(a,uint32(int32(uint32(am)>>(uint(o)%32))&d)+uint32(_consts[144]))
ek= *_i32(a,uint32(int32(uint32(am)>>(uint(p)%32))&d)+uint32(_consts[145]))
el= *_i32(a,uint32(int32(uint32(am)>>(uint(q)%32))&d)+uint32(_consts[146]))
*_i32(a,uint32(R))=ei^ej-ek+el^a7
}
aw= *_i32(a,uint32(r)+8)
ax=16
a9= -16711936
an=8
*_i32(a,uint32(az))=int32(uint32((aw^base.I32_rotr(aw,ax))&a9)>>(uint(an)%32))^base.I32_rotr(aw,an)
ay= *_i32(a,uint32(r)+12)
*_i32(a,uint32(az)+4)=int32(uint32((ay^base.I32_rotr(ay,ax))&a9)>>(uint(an)%32))^base.I32_rotr(ay,an)
m.G0=r+ax
ba=s+ao
if uint32(ba)<=uint32(l3-ao){s=ba
continue
}
break
break
}
}else{}
return 1
}
func Fn22767(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bY,bZ,b0,b1,aF,bi,b2,aG,ck,cl,cm,cn,b,b3,o,bj int32
var q,X,bk,bl,bm,bn,bo,h,Y,aH,Z,j,aa,aI,ab,ac int32
var bp,bq,br,bs,ad,ae,af,ag,bt,bu,bv,bw,ah,ai,aj,ak int32
var bx,by,bz,al,r,s,d,t,aJ,u,k,v,aK,w,x,y int32
var z,A,B,C,D,E,F,am,bA,bB,b4,e,aL,aM,aN,aO int32
var aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,b5,bC,b6,b7,b8,b9 int32
var ca,aZ,an,bD,co,cp,cq,cr,cs,c,cb,p,bE,G,ao,bF int32
var bG,bH,bI,bJ,i,ap,a0,aq,l,ar,a1,as,at,bK,bL,bM int32
var bN,au,av,aw,ax,bO,bP,bQ,bR,ay,az,aA,aB,bS,bT,bU int32
var aC,H,I,f,J,a2,K,n,L,a3,N,O,P,Q,R,S int32
var T,U,V,W,aD,bV,bW,cc,g,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,cd,bX,ce,cf,cg,ch,ci,cj,aE int32
if l2==0{goto a
}
bY= *_i32(a,uint32(l0)+20)
bZ= *_i32(a,uint32(l0)+16)
b0=bZ+l2<<3
if uint32(b0)<uint32(bZ){goto c
}
b1=bY
d: *_i32(a,uint32(l0)+16)=b0
*_i32(a,uint32(l0)+20)=b1+int32(uint32(l2)>>29)
aF= *_i32(a,uint32(l0)+88)
if aF!=0{goto e
}
aZ=l1
an=l2
f:bD=int32(uint32(an)>>6)
if bD!=0{goto g
}
cj=aZ
aE=an
h:if aE==0{goto a
}
*_i32(a,uint32(l0)+88)=aE
if aE==0{goto a
}
base.MemoryCopy(m,l0+24,cj,aE)
a:return 1
c:b1=bY+1
goto d
g:if bD!=0{goto i
}
b:cj=aZ+an&-64
aE=an&63
goto h
j:if l2!=0{goto k
}
l:co= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=co+l2
return 1
e:bi=l0+24
b2=bi+aF
if uint32(l2+aF|l2)<64{goto j
}
aG=64-aF
if aG!=0{goto m
}
n:ck= *_i32(a,uint32(l0))
cl= *_i32(a,uint32(l0)+4)
cm= *_i32(a,uint32(l0)+8)
cn= *_i32(a,uint32(l0)+12)
b=bi
b3=1
o=cl
bj=ck
q=cm
X=cn
o:bk= *_i32(a,uint32(b+12))
bl= *_i32(a,uint32(b+4))
bm= *_i32(a,uint32(b+8))
bn= *_i32(a,uint32(b))
bo= *_i32(a,uint32(b+16))
h=3
Y=base.I32_rotl(bn+((q^X)&o^X+bj),h)
aH=7
Z=base.I32_rotl(X+bl+(Y&(o^q)^q),aH)
j=11
aa=base.I32_rotl(q+bm+(Z&(Y^o)^o),j)
aI=19
ab=base.I32_rotl(o+bk+(aa&(Y^Z)^Y),aI)
ac=base.I32_rotl(bo+Y+(ab&(aa^Z)^Z),h)
bp= *_i32(a,uint32(b+32))
bq= *_i32(a,uint32(b+28))
br= *_i32(a,uint32(b+24))
bs= *_i32(a,uint32(b+20))
ad=base.I32_rotl(Z+bs+(ac&(ab^aa)^aa),aH)
ae=base.I32_rotl(aa+br+(ad&(ab^ac)^ab),j)
af=base.I32_rotl(ab+bq+(ae&(ad^ac)^ac),aI)
ag=base.I32_rotl(ac+bp+(af&(ae^ad)^ad),h)
bt= *_i32(a,uint32(b+48))
bu= *_i32(a,uint32(b+44))
bv= *_i32(a,uint32(b+40))
bw= *_i32(a,uint32(b+36))
ah=base.I32_rotl(ad+bw+(ag&(ae^af)^ae),aH)
ai=base.I32_rotl(ae+bv+(ah&(af^ag)^af),j)
aj=base.I32_rotl(af+bu+(ai&(ah^ag)^ag),aI)
ak=base.I32_rotl(ag+bt+(aj&(ah^ai)^ah),h)
bx= *_i32(a,uint32(b+60))
by= *_i32(a,uint32(b+56))
bz= *_i32(a,uint32(b+52))
al=base.I32_rotl(ah+bz+(ak&(aj^ai)^ai),aH)
r=base.I32_rotl(ai+by+(al&(aj^ak)^aj),j)
s=base.I32_rotl(aj+bx+(r&(ak^al)^ak),aI)
d=1518500249
t=base.I32_rotl(bn+ak+(s&(r|al)|r&al)+d,h)
aJ=5
u=base.I32_rotl(al+bo+(t&(r|s)|r&s)+d,aJ)
k=9
v=base.I32_rotl(r+bp+(u&(t|s)|t&s)+d,k)
aK=13
w=base.I32_rotl(s+bt+(v&(u|t)|u&t)+d,aK)
x=base.I32_rotl(bl+t+(w&(u|v)|u&v)+d,h)
y=base.I32_rotl(u+bs+(x&(w|v)|w&v)+d,aJ)
z=base.I32_rotl(v+bw+(y&(w|x)|w&x)+d,k)
A=base.I32_rotl(w+bz+(z&(y|x)|y&x)+d,aK)
B=base.I32_rotl(bm+x+(A&(y|z)|y&z)+d,h)
C=base.I32_rotl(y+br+(B&(A|z)|A&z)+d,aJ)
D=base.I32_rotl(z+bv+(C&(A|B)|A&B)+d,k)
E=base.I32_rotl(A+by+(D&(C|B)|C&B)+d,aK)
F=base.I32_rotl(bk+B+(E&(C|D)|C&D)+d,h)
am=base.I32_rotl(C+bq+(F&(E|D)|E&D)+d,aJ)
bA=base.I32_rotl(D+bu+(am&(E|F)|E&F)+d,k)
bB=base.I32_rotl(E+bx+(bA&(am|F)|am&F)+d,aK)
b4=bB^bA
e=1859775393
aL=base.I32_rotl(bn+F+(b4^am)+e,h)
aM=base.I32_rotl(am+bp+(aL^b4)+e,k)
aN=base.I32_rotl(bA+bo+(aM^(aL^bB))+e,j)
aO=15
aP=base.I32_rotl(bB+bt+(aM^aL^aN)+e,aO)
aQ=base.I32_rotl(bm+aL+(aN^aM^aP)+e,h)
aR=base.I32_rotl(aM+bv+(aN^aP^aQ)+e,k)
aS=base.I32_rotl(aN+br+(aR^(aP^aQ))+e,j)
aT=base.I32_rotl(aP+by+(aR^aQ^aS)+e,aO)
aU=base.I32_rotl(bl+aQ+(aS^aR^aT)+e,h)
aV=base.I32_rotl(aR+bw+(aS^aT^aU)+e,k)
aW=base.I32_rotl(aS+bs+(aV^(aT^aU))+e,j)
aX=base.I32_rotl(aT+bz+(aV^aU^aW)+e,aO)
aY=base.I32_rotl(bk+aU+(aW^aV^aX)+e,h)
b5=bj+aY
*_i32(a,uint32(l0))=b5
bC=base.I32_rotl(aV+bu+(aW^aX^aY)+e,k)
b6=bC+X
*_i32(a,uint32(l0)+12)=b6
b7=base.I32_rotl(aW+bq+(aX^aY^bC)+e,j)
b8=b7+q
*_i32(a,uint32(l0)+8)=b8
b9=base.I32_rotl(aX+bx+(bC^aY^b7)+e,aO)+o
*_i32(a,uint32(l0)+4)=b9
ca=b3-1
if ca!=0{b=b- -64
b3=ca
o=b9
bj=b5
q=b8
X=b6
goto o
}
base.MemoryFill(m,bi,int32(0),int32(68))
aZ=l1+aG
an=l2-aG
goto f
m:base.MemoryCopy(m,b2,l1,aG)
goto n
k:base.MemoryCopy(m,b2,l1,l2)
goto l
i:cp= *_i32(a,uint32(l0))
cq= *_i32(a,uint32(l0)+4)
cr= *_i32(a,uint32(l0)+8)
cs= *_i32(a,uint32(l0)+12)
c=aZ
cb=bD
p=cq
bE=cp
G=cr
ao=cs
p:bF= *_i32(a,uint32(c+12))
bG= *_i32(a,uint32(c+4))
bH= *_i32(a,uint32(c+8))
bI= *_i32(a,uint32(c))
bJ= *_i32(a,uint32(c+16))
i=3
ap=base.I32_rotl(bI+((G^ao)&p^ao+bE),i)
a0=7
aq=base.I32_rotl(ao+bG+(ap&(p^G)^G),a0)
l=11
ar=base.I32_rotl(G+bH+(aq&(ap^p)^p),l)
a1=19
as=base.I32_rotl(p+bF+(ar&(ap^aq)^ap),a1)
at=base.I32_rotl(bJ+ap+(as&(ar^aq)^aq),i)
bK= *_i32(a,uint32(c+32))
bL= *_i32(a,uint32(c+28))
bM= *_i32(a,uint32(c+24))
bN= *_i32(a,uint32(c+20))
au=base.I32_rotl(aq+bN+(at&(as^ar)^ar),a0)
av=base.I32_rotl(ar+bM+(au&(as^at)^as),l)
aw=base.I32_rotl(as+bL+(av&(au^at)^at),a1)
ax=base.I32_rotl(at+bK+(aw&(av^au)^au),i)
bO= *_i32(a,uint32(c+48))
bP= *_i32(a,uint32(c+44))
bQ= *_i32(a,uint32(c+40))
bR= *_i32(a,uint32(c+36))
ay=base.I32_rotl(au+bR+(ax&(av^aw)^av),a0)
az=base.I32_rotl(av+bQ+(ay&(aw^ax)^aw),l)
aA=base.I32_rotl(aw+bP+(az&(ay^ax)^ax),a1)
aB=base.I32_rotl(ax+bO+(aA&(ay^az)^ay),i)
bS= *_i32(a,uint32(c+60))
bT= *_i32(a,uint32(c+56))
bU= *_i32(a,uint32(c+52))
aC=base.I32_rotl(ay+bU+(aB&(aA^az)^az),a0)
H=base.I32_rotl(az+bT+(aC&(aA^aB)^aA),l)
I=base.I32_rotl(aA+bS+(H&(aB^aC)^aB),a1)
f=1518500249
J=base.I32_rotl(bI+aB+(I&(H|aC)|H&aC)+f,i)
a2=5
K=base.I32_rotl(aC+bJ+(J&(H|I)|H&I)+f,a2)
n=9
L=base.I32_rotl(H+bK+(K&(J|I)|J&I)+f,n)
a3=13
N=base.I32_rotl(I+bO+(L&(K|J)|K&J)+f,a3)
O=base.I32_rotl(bG+J+(N&(K|L)|K&L)+f,i)
P=base.I32_rotl(K+bN+(O&(N|L)|N&L)+f,a2)
Q=base.I32_rotl(L+bR+(P&(N|O)|N&O)+f,n)
R=base.I32_rotl(N+bU+(Q&(P|O)|P&O)+f,a3)
S=base.I32_rotl(bH+O+(R&(P|Q)|P&Q)+f,i)
T=base.I32_rotl(P+bM+(S&(R|Q)|R&Q)+f,a2)
U=base.I32_rotl(Q+bQ+(T&(R|S)|R&S)+f,n)
V=base.I32_rotl(R+bT+(U&(T|S)|T&S)+f,a3)
W=base.I32_rotl(bF+S+(V&(T|U)|T&U)+f,i)
aD=base.I32_rotl(T+bL+(W&(V|U)|V&U)+f,a2)
bV=base.I32_rotl(U+bP+(aD&(V|W)|V&W)+f,n)
bW=base.I32_rotl(V+bS+(bV&(aD|W)|aD&W)+f,a3)
cc=bW^bV
g=1859775393
a4=base.I32_rotl(bI+W+(cc^aD)+g,i)
a5=base.I32_rotl(aD+bK+(a4^cc)+g,n)
a6=base.I32_rotl(bV+bJ+(a5^(a4^bW))+g,l)
a7=15
a8=base.I32_rotl(bW+bO+(a5^a4^a6)+g,a7)
a9=base.I32_rotl(bH+a4+(a6^a5^a8)+g,i)
ba=base.I32_rotl(a5+bQ+(a6^a8^a9)+g,n)
bb=base.I32_rotl(a6+bM+(ba^(a8^a9))+g,l)
bc=base.I32_rotl(a8+bT+(ba^a9^bb)+g,a7)
bd=base.I32_rotl(bG+a9+(bb^ba^bc)+g,i)
be=base.I32_rotl(ba+bR+(bb^bc^bd)+g,n)
bf=base.I32_rotl(bb+bN+(be^(bc^bd))+g,l)
bg=base.I32_rotl(bc+bU+(be^bd^bf)+g,a7)
bh=base.I32_rotl(bF+bd+(bf^be^bg)+g,i)
cd=bE+bh
*_i32(a,uint32(l0))=cd
bX=base.I32_rotl(be+bP+(bf^bg^bh)+g,n)
ce=bX+ao
*_i32(a,uint32(l0)+12)=ce
cf=base.I32_rotl(bf+bL+(bg^bh^bX)+g,l)
cg=cf+G
*_i32(a,uint32(l0)+8)=cg
ch=base.I32_rotl(bg+bS+(bX^bh^cf)+g,a7)+p
*_i32(a,uint32(l0)+4)=ch
ci=cb-1
if ci!=0{c=c- -64
cb=ci
p=ch
bE=cd
G=cg
ao=ce
goto p
}
goto b
goto b
}
func Fn22869(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,b,c,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B int32
_,_=t,v
d=m.G0
e=m.G4
if d-e<65536{goto e
}
f=m.G0
m.G0=f-32
g=int32(*_u8(a,uint32(l0)+21))
if g&4!=0{goto f
}
g: *_i32(a,uint32(l0)+16)=0
*_i64(a,uint32(l0)+4)=0
B=m.G0
m.G0=B+32
return
e:base.Wasm_trap_unreachable()
for{}
f:b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
c= *_i32(a,uint32(l0))
if c==0{goto c
}
h= *_i32(a,uint32(c)+356)
if uint32(h)<=uint32(b){goto d
}
i= *_i32(a,uint32(c)+348)
if uint32(i)<=uint32(b){goto h
}
k= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(k){goto d
}
l= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=l
*_i32(a,uint32(c)+336)=b
a:z=int32(*_u8(a,uint32(l0)+21))
A=z&251
*_u8(a,uint32(l0)+21)=uint8(A)
goto g
c:p= *(*int32)(unsafe.Add(a,_consts[147]))
if p!=0{goto i
}
j:x= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[x].(func(*base.Module,int32))(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto a
d:n= *_i32(a,uint32(c)+528)
if n==0{goto c
}
Fn22852(m,c,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto a
h:j= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=j
*_i32(a,uint32(c)+344)=b
goto a
b:return
i:q= *(*int32)(unsafe.Add(a,_consts[148]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t=28166848
u= *(*int32)(unsafe.Add(a,_consts[149]))
*(*int32)(unsafe.Add(a,_consts[149]))=u-r
v=28166884
w= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=w-1
goto j
}
func Fn22958(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,s,b,j,k,t,u,l,v,n,w,x,y,z,o,f int32
var p,A,B,C,D,q,E,F,G,H,g,c int32
var r,h,d,i,I int64
_=C
e=0
s=m.G0
b=s-16
m.G0=b
j= *_i32(a,uint32(l0)+64)
k= *_i32(a,uint32(j))
if k==e{c=e
goto a
}
t=int32(*_u8(a,uint32(l0)+17))
if 252<uint32((t-4)&255){c=e
goto a
}
r= *_i64(a,uint32(l0)+168)
u= *_i32(a,uint32(k)+24)
l=m.T0[u].(func(*base.Module,int32,int32)int32)(m,j,b+8)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
h=base.I64_extend32_s(r)
d=h*base.I64_extend_i32_u(l1)
*_i64(a,uint32(b))=d
if l!=0{c=l
goto a
}
i= *_i64(a,uint32(b)+8)
if i==d{c=0
goto a
}
if d<i{goto c
}
if d<h+i{goto d
}
o= *_i32(a,uint32(l0)+224)
f=base.I32_wrap_i64(r)
if f!=0{goto e
}
f:p= *_i32(a,uint32(l0)+64)
A= *_i32(a,uint32(p))
B= *_i32(a,uint32(A)+40)
C=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,p,5,b)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
q= *_i32(a,uint32(l0)+64)
I= *_i64(a,uint32(b))
E= *_i32(a,uint32(q))
F= *_i32(a,uint32(E)+12)
G=m.T0[F].(func(*base.Module,int32,int32,int32,int64)int32)(m,q,o,f,I-h)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
g=G
g:if g!=0{c=g
goto a
}
d: *_i32(a,uint32(l0)+36)=l1
c=0
a:m.G0=b+16
return c
b:return 0
c:n= *_i32(a,uint32(l0)+64)
w= *_i32(a,uint32(n))
x= *_i32(a,uint32(w)+16)
y=m.T0[x].(func(*base.Module,int32,int64)int32)(m,n,d)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
g=y
goto g
e:base.MemoryFill(m,o,int32(0),f)
goto f
}
func Fn23068(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,c,l,n,o,f,p,q,r,g,s,e,t,u int32
var v,w,x,y,z,A,B,C,d,h,D,E,F,b int32
var G int64
_,_=x,z
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
c=k-16
m.G0=c
*_i32(a,uint32(c)+12)=0
l=int32(*_u8(a,uint32(l0)))
if l==4{goto d
}
o=1
*_u8(a,uint32(l0))=uint8(o)
f= *(*int32)(unsafe.Add(a,_consts[152]))
if f!=0{goto e
}
f:r= *_i32(a,uint32(l0)+16)
G= *_i64(a,uint32(l0)+56)
g=Fn23298(m,l0,r,G,0,c+12)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if g!=0{b=g
goto a
}
e= *_i32(a,uint32(l0)+16)
if e!=0{goto g
}
h:d=0
*_i32(a,uint32(l0)+16)=d
h= *_i32(a,uint32(c)+12)
if h!=0{goto i
}
D= *_i32(a,uint32(l0)+4)
if D==0{b=d
goto a
}
j:E=int32(*_u8(a,uint32(l0)))
if E!=0{b=d
goto a
}
F=2
*_u8(a,uint32(l0))=uint8(F)
b=d
a:m.G0=c+16
return b
c:base.Wasm_trap_unreachable()
for{}
d:n= *_i32(a,uint32(l0)+4)
b=n
goto a
e:p=m.T0[f].(func(*base.Module,int32)int32)(m,410)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{b=10
goto a
}
goto f
b:return 0
g:t= *(*int32)(unsafe.Add(a,_consts[147]))
if t!=0{goto k
}
l:B= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[B].(func(*base.Module,int32))(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto h
k:u= *(*int32)(unsafe.Add(a,_consts[148]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x=28166848
y= *(*int32)(unsafe.Add(a,_consts[149]))
*(*int32)(unsafe.Add(a,_consts[149]))=y-v
z=28166884
A= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=A-1
goto l
i: *_i32(a,uint32(l0)+4)=h
goto j
}
func Fn23336(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,c,h,n,o,e,f,b,p,q,i,r,s,t,u,v int32
var w,x,y,z,A,B,j,g,k,C,D,E,F,d int32
_,_,_=w,y,D
l=m.G0
c=l-16
m.G0=c
h= *(*int32)(unsafe.Add(a,_consts[152]))
if h!=0{goto c
}
d:e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+4)
b=Fn22859(m,base.I64_extend_i32_s(f))
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto e
}
if f!=0{goto f
}
g:q= *_i32(a,uint32(e)+24)
i=m.T0[q].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,e,0,b,4126,c+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if i==0{goto h
}
s= *(*int32)(unsafe.Add(a,_consts[147]))
if s!=0{goto i
}
j:A= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j=i
k: *_i32(a,uint32(l1))=0
d=j
b:m.G0=c+16
return d
c:n=m.T0[h].(func(*base.Module,int32)int32)(m,202)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{d=3338
goto b
}
goto d
a:return 0
h: *_i32(a,uint32(l1))=b
g=0
*_i32(a,uint32(c)+12)=g
*_i64(a,uint32(c))=0
k= *_i32(a,uint32(b))
if k==g{d=g
goto b
}
C= *_i32(a,uint32(k)+40)
D=m.T0[C].(func(*base.Module,int32,int32,int32)int32)(m,b,18,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(c)+12)
d=F
goto b
e:j=7
goto k
f:base.MemoryFill(m,b,int32(0),f)
goto g
i:t= *(*int32)(unsafe.Add(a,_consts[148]))
u=m.T0[t].(func(*base.Module,int32)int32)(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=28166848
x= *(*int32)(unsafe.Add(a,_consts[149]))
*(*int32)(unsafe.Add(a,_consts[149]))=x-u
y=28166884
z= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=z-1
goto j
}
func Fn23410(m*base.Module,l0 int32){a:=m.M
var f,g,h,i,c,d,j,k,e,l,b,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E int32
_,_=y,A
f=m.G0
g=m.G4
if f-g<65536{goto e
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+4)
if 0<i{goto f
}
g:b= *_i32(a,uint32(l0))
if b==0{goto c
}
n= *_i32(a,uint32(b)+356)
if uint32(n)<=uint32(l0){goto d
}
o= *_i32(a,uint32(b)+348)
if uint32(o)<=uint32(l0){goto h
}
q= *_i32(a,uint32(b)+352)
if uint32(l0)<uint32(q){goto d
}
r= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l0))=r
*_i32(a,uint32(b)+336)=l0
b:E=m.G0
m.G0=E+32
return
e:base.Wasm_trap_unreachable()
for{}
f:c=l0+8
d=0
i:j= *_i32(a,uint32(c))
Fn23411(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=d+1
l= *_i32(a,uint32(l0)+4)
if e<l{c=c+4
d=e
goto i
}
goto g
a:return
c:u= *(*int32)(unsafe.Add(a,_consts[147]))
if u!=0{goto j
}
k:C= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[C].(func(*base.Module,int32))(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
d:s= *_i32(a,uint32(b)+528)
if s==0{goto c
}
Fn22852(m,b,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
h:p= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l0))=p
*_i32(a,uint32(b)+344)=l0
goto b
j:v= *(*int32)(unsafe.Add(a,_consts[148]))
w=m.T0[v].(func(*base.Module,int32)int32)(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=28166848
z= *(*int32)(unsafe.Add(a,_consts[149]))
*(*int32)(unsafe.Add(a,_consts[149]))=z-w
A=28166884
B= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=B-1
goto k
}
func Fn23438(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,c,u,h,l,i,v,b,w,n,j,x,d,e,f,o int32
var p,y,q,r,s,z,g,t,A,B int32
k=0
if l1==k{goto b
}
c= *_i32(a,uint32(l2)+4)
if c==0{goto b
}
u= *_i32(a,uint32(l1))
h=l1+u*48-40
l=1
i= *_i32(a,uint32(l2))
if c==l{goto d
}
if i!=0{goto c
}
g=k
a: *_i32(a,uint32(h)+32)=g
t=2
e:A=int32(*_u16(a,uint32(h)+13))
B=A|t
*_u16(a,uint32(h)+13)=uint16(B)
b:return
c:v= *_i32(a,uint32(l0))
b=Fn22872(m,v,base.I64_extend_i32_u(c)+1)
a=m.M
w=m.ExcPending
if w!=0{goto f
}
if b==0{goto g
}
if c!=0{goto h
}
i:n=0
*_u8(a,uint32(b+c))=uint8(n)
j=int32(*_u8(a,uint32(b)))
x=int32(*_i8(a,uint32(j)+uint32(_consts[153])))
if n<=x{g=b
goto a
}
if j==91{goto j
}
d=j
k:e=1
f=b
l:o=int32(*_u8(a,uint32(e+b)))
if d==o{goto m
}
q=e
r=o
n: *_u8(a,uint32(f))=uint8(r)
s=1
e=q+s
f=f+s
goto l
d:if i==0{t=l
goto e
}
goto c
f:return
g:g=0
goto a
h:base.MemoryCopy(m,b,i,c)
goto i
j:d=93
goto k
o:z=0
*_u8(a,uint32(f))=uint8(z)
g=b
goto a
m:p=e+1
y=int32(*_u8(a,uint32(b+p)))
if d!=y{goto o
}
q=p
r=d
goto n
}
func Fn23490(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,n,b,e,c,o,p,h,i,j,q,k,r,s,t,l int32
var f,u,v,w,x,y,d int32
_=s
g=0
n=m.G0
b=n-32
m.G0=b
if l1==g{d=g
goto a
}
e= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=e& -134254609
c= *_i32(a,uint32(l0))
o= *_i32(a,uint32(c)+228)
p= *_i32(a,uint32(l1)+24)
h=o+p
*_i32(a,uint32(c)+228)=h
*_i32(a,uint32(b)+28)=l0
*_i32(a,uint32(b)+8)=15644
*_i32(a,uint32(b)+4)=c
i=0
*_i32(a,uint32(b)+16)=i
if e&524288!=0{goto b
}
j=15643
c: *_i32(a,uint32(b)+12)=j
q= *_i32(a,uint32(c))
k= *_i32(a,uint32(q)+132)
if k<h{goto d
}
s=Fn23462(m,b+4,l1)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=l|e&134254608
f= *_i32(a,uint32(b)+4)
u= *_i32(a,uint32(f)+228)
v= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(f)+228)=u-v
w= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=w|l&32784
x= *_i32(a,uint32(l0)+20)
if 0<x{d=1
goto a
}
y= *_i32(a,uint32(f)+40)
d=base.B2i32(0<y)
a:m.G0=b+32
return d
b:j=i
goto c
d: *_i32(a,uint32(b))=k
Fn22913(m,c,9538071,b)
a=m.M
r=m.ExcPending
if r==0{d=1
goto a
}
e:return 0
}
func Fn23615(m*base.Module,l0 int32)int32{a:=m.M
var e,o,p,q,r,f,b,j,s,k,t,u,l,v,c,g int32
var h,w,i,x,y,z,d,A int32
var n int64
_,_=p,x
e= *_i32(a,uint32(l0)+108)
o= *_i32(a,uint32(l0)+112)
if o<=e{goto b
}
*_i32(a,uint32(l0)+108)=e+1
r= *_i32(a,uint32(l0)+104)
f=r+e*20
*_i32(a,uint32(f)+16)=0
*_i64(a,uint32(f)+8)=1
*_i64(a,uint32(f))=12884901974
c:b= *_i32(a,uint32(l0)+108)
j=b+2
s= *_i32(a,uint32(l0)+112)
if s<=b{goto d
}
l=1
*_i32(a,uint32(l0)+108)=b+l
v= *_i32(a,uint32(l0)+104)
c=v+b*20
*_i32(a,uint32(c)+16)=0
*_i32(a,uint32(c)+12)=l
*_i32(a,uint32(c)+8)=j
*_i64(a,uint32(c))=4294967357
g=b
e:h= *_i32(a,uint32(l0)+108)
w= *_i32(a,uint32(l0)+112)
if w<=h{goto f
}
*_i32(a,uint32(l0)+108)=h+1
z= *_i32(a,uint32(l0)+104)
d=z+h*20
n=0
*_i64(a,uint32(d)+1)=n
A=72
*_u8(a,uint32(d))=uint8(A)
*_i64(a,uint32(d)+9)=n
*_i32(a,uint32(d)+16)=0
return g
b:p=Fn23055(m,l0,86,3,1,0)
a=m.M
q=m.ExcPending
if q==0{goto c
}
a:return 0
d:k=1
t=Fn23055(m,l0,61,k,j,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=t
goto e
f:i=0
x=Fn23055(m,l0,72,i,i,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return g
}
func Fn23616(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,w,h,c,n,o,x,d,e,f,y,z,A,i,j,p int32
var q,k,r,s,B,t,u,v,g,C,D,l int32
b=0
if l1<b{l=l1
goto a
}
w= *_i32(a,uint32(l0)+28)
if w&32==0{l=l1
goto a
}
h= *_i32(a,uint32(l0)+4)
if l1==0{goto c
}
if 4<=uint32(l1){goto d
}
p=b
q=b
e:k=q*12+h+10
r=p
s=l1&3
f:B=int32(*_u16(a,uint32(k)))
t=1
u=int32(uint32(B^-1)>>5)&t+r
v=s-t
if v!=0{k=k+12
r=u
s=v
goto f
}
g=u
b:C=int32(*_u8(a,uint32(h+l1*12)+10))
if C&32==0{goto g
}
D=int32(*_u16(a,uint32(l0)+36))
l=D+(l1-g)
a:return base.I32_extend16_s(l)
c:g=b
goto b
d:c=h+46
n=b
o=b
h:x=int32(*_u16(a,uint32(c-36)))
d= -1
e=5
f=1
y=int32(*_u16(a,uint32(c-24)))
z=int32(*_u16(a,uint32(c-12)))
A=int32(*_u16(a,uint32(c)))
i=int32(uint32(x^d)>>(uint(e)%32))&f+n+int32(uint32(y^d)>>(uint(e)%32))&f+int32(uint32(z^d)>>(uint(e)%32))&f+int32(uint32(A^d)>>(uint(e)%32))&f
j=o+4
if l1&32764!=j{c=c+48
n=i
o=j
goto h
}
if l1&3==0{g=i
goto b
}
p=i
q=j
goto e
g:return base.I32_extend16_s(g)
}
func Fn23689(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,r,f,d,h,s,t,u,v,w,x,y,i,e,j,k int32
var g,l,z,n,o,A,B,p,C,q,b int32
_=w
c=0
r=m.G0
f=r-16
m.G0=f
d= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l1)+4)
if h&1==c{goto e
}
f:u= *_i32(a,uint32(d)+4)
if u!=0{goto b
}
v= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(d)+4)=v
w=Fn23462(m,l0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
*_i32(a,uint32(d)+4)=0
b=1
a:m.G0=f+16
return b
b:y=int32(*_u8(a,uint32(l1)))
if y!=168{b=c
goto a
}
i= *_i32(a,uint32(l1)+28)
e=d
g:j= *_i32(a,uint32(e))
k= *_i32(a,uint32(j))
if k<=0{goto d
}
g=j+24
l=k
h:z= *_i32(a,uint32(g))
if i!=z{goto i
}
o= *_i32(a,uint32(e)+4)
if o==0{b=c
goto a
}
if i<=o{b=c
goto a
}
A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(e)+8)
if B!=0{goto j
}
p=8901013
k: *_i32(a,uint32(f))=p
Fn22913(m,A,8503987,f)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
b=2
goto a
e:if h&2==0{goto b
}
s= *_i32(a,uint32(d))
t=int32(*_u8(a,uint32(s)+20))
if t&64==0{goto b
}
goto f
c:return 0
l:b=c
goto a
d:q= *_i32(a,uint32(e)+12)
if q!=0{e=q
goto g
}
goto l
i:n=l-1
if n!=0{g=g+48
l=n
goto h
}
goto d
j:p=8487075
goto k
}
func Fn23739(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,b,i,d,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,e,C int32
_,_=w,y
f=m.G0
g=m.G4
if f-g<65536{goto e
}
h=m.G0
m.G0=h-32
c= *_i32(a,uint32(l1))
if c!=0{goto f
}
g:C=m.G0
m.G0=C+32
return
e:base.Wasm_trap_unreachable()
for{}
f:b=c
h:i= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1))=i
d= *_i32(a,uint32(b))
if d!=0{goto i
}
j:if l0==0{goto c
}
k= *_i32(a,uint32(l0)+356)
if uint32(k)<=uint32(b){goto d
}
l= *_i32(a,uint32(l0)+348)
if uint32(l)<=uint32(b){goto k
}
o= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(o){goto d
}
p= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=p
*_i32(a,uint32(l0)+336)=b
a:e= *_i32(a,uint32(l1))
if e!=0{b=e
goto h
}
goto g
i:Fn22853(m,l0,d)
a=m.M
j=m.ExcPending
if j==0{goto j
}
b:return
c:s= *(*int32)(unsafe.Add(a,_consts[147]))
if s!=0{goto l
}
m:A= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto a
d:q= *_i32(a,uint32(l0)+528)
if q==0{goto c
}
Fn22852(m,l0,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
k:n= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=n
*_i32(a,uint32(l0)+344)=b
goto a
l:t= *(*int32)(unsafe.Add(a,_consts[148]))
u=m.T0[t].(func(*base.Module,int32)int32)(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w=28166848
x= *(*int32)(unsafe.Add(a,_consts[149]))
*(*int32)(unsafe.Add(a,_consts[149]))=x-u
y=28166884
z= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=z-1
goto m
}
func Fn23985(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,b,j,k,d,l,f,n,g,o,p,q,r,s,c,h int32
var t,u,v,w,x,y,z,A,B,C,D,E,e int32
_,_=z,B
i=m.G0
b=i-112
m.G0=b
*_i32(a,uint32(b)+4)=l3
j=Fn22857(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto d
}
d=0
*_u16(a,uint32(b)+28)=uint16(d)
*_i32(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=4294967296000000070
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+12)=b+32
Fn22862(m,b+8,l2,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f= *_i32(a,uint32(b)+12)
if f==0{goto b
}
n= *_i32(a,uint32(b)+24)
g=0
*_u8(a,uint32(f+n))=uint8(g)
o= *_i32(a,uint32(b)+20)
if o==g{goto b
}
p=int32(*_u8(a,uint32(b)+29))
if p&4!=0{goto b
}
q=Fn22875(m,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=q
e:if c==0{goto f
}
h=0
t=Fn22904(m,l0,c,h,h,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[147]))
if v!=0{goto g
}
h:D= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[D].(func(*base.Module,int32))(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=t
c:m.G0=b+112
return e
a:return 0
d:e=7
goto c
b:s= *_i32(a,uint32(b)+12)
c=s
goto e
f:e=7
goto c
g:w= *(*int32)(unsafe.Add(a,_consts[148]))
x=m.T0[w].(func(*base.Module,int32)int32)(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=28166848
A= *(*int32)(unsafe.Add(a,_consts[149]))
*(*int32)(unsafe.Add(a,_consts[149]))=A-x
B=28166884
C= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=C-1
goto h
}
func Fn23995(m*base.Module,l0 int32)int32{a:=m.M
var b,l,f,g,h,c,i,j,d,n,o,p,q,r,s,t int32
var u,v,w,x,e,k,y,z,A,B,C,D,E,F,G,H int32
var I int32
_,_,_,_=r,t,C,E
b=Fn24015(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto b
}
f= *_i32(a,uint32(b))
g=1
*_i32(a,uint32(b))=f-g
if g<f{goto b
}
h= *_i32(a,uint32(b)+28)
if 0<h{goto c
}
d:y= *(*int32)(unsafe.Add(a,_consts[147]))
if y!=0{goto e
}
f:G= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[G].(func(*base.Module,int32))(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:I= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=0
return I
a:return 0
c:c=b+40
i=h
j=0
g:d= *_i32(a,uint32(c))
if d!=0{goto h
}
e=i
i:k=j+1
if k<e{c=c+12
i=e
j=k
goto g
}
goto d
h:n= *(*int32)(unsafe.Add(a,_consts[147]))
if n!=0{goto j
}
k:v= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[v].(func(*base.Module,int32))(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+28)
e=x
goto i
j:o= *(*int32)(unsafe.Add(a,_consts[148]))
p=m.T0[o].(func(*base.Module,int32)int32)(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=28166848
s= *(*int32)(unsafe.Add(a,_consts[149]))
*(*int32)(unsafe.Add(a,_consts[149]))=s-p
t=28166884
u= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=u-1
goto k
e:z= *(*int32)(unsafe.Add(a,_consts[148]))
A=m.T0[z].(func(*base.Module,int32)int32)(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=28166848
D= *(*int32)(unsafe.Add(a,_consts[149]))
*(*int32)(unsafe.Add(a,_consts[149]))=D-A
E=28166884
F= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=F-1
goto f
}
func Fn24090(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,c,H,s,t,u,v,I,J,b,d,K,w,e,L int32
var f,N,i,j,g,O,P,k,l,n,x,y,z,o,A,h int32
var B,Q,R,C,p,D,E int32
var F,G int64
q= *_i32(a,uint32(l0)+72)
r=2
c=q+l1<<(uint(r)%32)
H= *_i32(a,uint32(l0)+52)
s=base.I32_div_s(H,r)
if s<=l1{goto c
}
v=q+l1<<3
I=int32(*_u16(a,uint32(v)+4))
J=int32(*_u16(a,uint32(v)))
b=I
d=J
d:K=0
*_u8(a,uint32(c)+2)=uint8(K)
w=l0+80
e=w+d*104
L= *_i32(a,uint32(e)+12)
if L!=0{goto e
}
E=b
f: *_u16(a,uint32(c))=uint16(E)
return 0
c:t=1
u=(l1-s)<<(uint(t)%32)
b=u|t
d=u
goto d
e:f=w+b*104
N= *_i32(a,uint32(f)+12)
if N==0{goto g
}
i= *_i32(a,uint32(e)+76)
j= *_i32(a,uint32(f)+76)
if i<j{goto h
}
g=j
i:if 0<g{goto j
}
k:B=i-j
if B!=0{p=B
goto a
}
Q=1
*_u8(a,uint32(c)+2)=uint8(Q)
F= *_i64(a,uint32(e)+88)
G= *_i64(a,uint32(f)+88)
if F==G{goto l
}
R= *_i32(a,uint32(l0)+56)
if R==base.B2i32(G<F){goto m
}
C=1
n:p=C
a:if p<0{goto o
}
D=b
p:E=D
goto f
g: *_u16(a,uint32(c))=uint16(d)
return 0
h:g=i
goto i
j:O= *_i32(a,uint32(e)+72)
P= *_i32(a,uint32(f)+72)
k=0
if g==k{h=k
goto b
}
l=O
n=P
x=g
q:y=int32(*_u8(a,uint32(l)))
z=int32(*_u8(a,uint32(n)))
if y==z{goto r
}
h=y-z
b:if h!=0{p=h
goto a
}
goto k
r:o=1
A=x-o
if A!=0{l=l+o
n=n+o
x=A
goto q
}
h=k
goto b
l:return b
m:C= -1
goto n
o:D=d
goto p
}
func Fn24120(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,g,b int64
var c,h,r,d,i,j,e,s,k,t,u,v,f,w,x,y int32
var l,n,o,z,A int32
p= *_i64(a,uint32(l1)+88)
*_i64(a,uint32(l0))=p
c= *_i32(a,uint32(l1)+96)
*_i32(a,uint32(l0)+12)=c
h= *_i32(a,uint32(l1)+12)
q=int64(*_i32(a,uint32(h)+8))
g= *_i64(a,uint32(l1)+24)
if g+base.I64_extend_i32_s(c)<=q{goto c
}
*_i32(a,uint32(l0)+36)=0
d=l0+32
i= *_i32(a,uint32(l0)+28)
j=c+8
e= *_i32(a,uint32(l0)+40)
if uint32(j)<=uint32(e){goto d
}
if e!=0{goto e
}
k=64
f:b=base.I64_extend_i32_s(k)
g:if uint64(b)<uint64(base.I64_extend_i32_u(j)){b=b<<1
goto g
}
t= *_i32(a,uint32(d))
u=Fn22857(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto b
}
f=Fn22861(m,t,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if f==0{goto b
}
*_i32(a,uint32(l0)+32)=f
*_u32(a,uint32(l0)+40)=uint32(b)
x= *_i32(a,uint32(l1)+96)
y= *_i32(a,uint32(l0)+36)
l=x
n=f
o=y
h: *_i64(a,uint32(n+o+l))=0
Fn24136(m,i,l1,d,15695)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i:A= *_i32(a,uint32(d))
*_i32(a,uint32(l0)+8)=A
return
c:r= *_i32(a,uint32(h))
*_i32(a,uint32(l0)+8)=r+base.I32_wrap_i64(g)
return
b: *_i32(a,uint32(i)+44)=7
goto i
d:s= *_i32(a,uint32(d))
l=c
n=s
o=0
goto h
e:k=e
goto f
a:return
}
func Fn24172(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var k,as,at,au,av,aw,L,q,N,b,l,ax,ay,az,aA,aB int32
var O,r,P,aC,aD,s,Q,aE,R,aF,aG,aH,aI,t,S,aJ int32
var aK,T,aL,aM,aN,aO,aP,f,u,aQ,v,U,aR,V,aS,aT int32
var aU,aV,w,W,c,n,aW,aX,aY,aZ,a0,X,x,Y,a1,a2 int32
var y,Z,a3,aa,a4,a5,a6,a7,z,ab,a8,a9,ac,ba,bb,bc int32
var bd,be,g,A,bf,ad,bg,d,o,bh,bi,bj,bk,bl,ae,B int32
var af,bm,bn,C,ag,bo,ah,bp,bq,br,bs,D,ai,bt,bu,aj int32
var bv,bw,bx,by,bz,h,E,bA,e,p,bB,bC,bD,bE,bF,ak int32
var F,al,bG,bH,G,am,bI,an,bJ,bK,bL,bM,H,ao,bN,bO int32
var ap,bP,bQ,bR,bS,bT,i,I,bU,j,bV,bW,bX,bY,bZ,J int32
var aq,b0,ar,b1,b2,b3,b4,K,b5 int32
k=0
as=m.G0
at=m.G4
if as-at<65536{goto q
}
au=m.G0
m.G0=au-32
*_i32(a,uint32(l0)+4)=0
*_i64(a,uint32(l0)+24)=l1
av= *_i32(a,uint32(l0))
switch av{case 0,4,9:goto r
case 1:goto s
case 2:goto t
default:}
d= *_i32(a,uint32(l0)+40)
o=0
bh=m.G0
bi=m.G4
if bh-bi<65536{goto u
}
bj=m.G0
m.G0=bj-32
*_i32(a,uint32(d)+4)=0
*_i64(a,uint32(d)+24)=l1
bk= *_i32(a,uint32(d))
switch bk{case 0,4,9:goto v
case 1:goto w
case 2:goto x
default:}
bw= *_i32(a,uint32(d)+40)
bx=Fn24172(m,bw,l1)
a=m.M
if bx==0{goto f
}
by= *_i32(a,uint32(d)+44)
bz=Fn24172(m,by,l1)
a=m.M
if bz!=0{goto f
}
h=1
a:E=h
l:bA=m.G0
m.G0=bA+32
if E==0{goto g
}
e= *_i32(a,uint32(l0)+44)
p=0
bB=m.G0
bC=m.G4
if bB-bC<65536{goto y
}
bD=m.G0
m.G0=bD-32
*_i32(a,uint32(e)+4)=0
*_i64(a,uint32(e)+24)=l1
bE= *_i32(a,uint32(e))
switch bE{case 0,4,9:goto z
case 1:goto A
case 2:goto B
default:}
bQ= *_i32(a,uint32(e)+40)
bR=Fn24172(m,bQ,l1)
a=m.M
if bR==0{goto h
}
bS= *_i32(a,uint32(e)+44)
bT=Fn24172(m,bS,l1)
a=m.M
if bT!=0{goto h
}
i=1
b:I=i
m:bU=m.G0
m.G0=bU+32
if I!=0{goto g
}
j=1
c:K=j
n:b5=m.G0
m.G0=b5+32
return K
q:base.Wasm_trap_unreachable()
for{}
g:bV=m.G0
bW=m.G4
if bV-bW<65536{goto C
}
bX=m.G0
m.G0=bX-32
bY= *_i32(a,uint32(l0))
switch bY-4{case 0,5:goto D
default:}
bZ= *_i32(a,uint32(l0)+36)
if 0<bZ{goto E
}
i:b4=m.G0
m.G0=b4+32
K=0
goto n
F:w=l0+40
W=k
G:c= *_i32(a,uint32(w))
n=0
aW=m.G0
aX=m.G4
if aW-aX<65536{goto H
}
aY=m.G0
m.G0=aY-32
*_i32(a,uint32(c)+4)=0
*_i64(a,uint32(c)+24)=l1
aZ= *_i32(a,uint32(c))
switch aZ{case 0,4,9:goto I
case 1:goto J
case 2:goto K
default:}
bb= *_i32(a,uint32(c)+40)
bc=Fn24172(m,bb,l1)
a=m.M
if bc==0{goto j
}
bd= *_i32(a,uint32(c)+44)
be=Fn24172(m,bd,l1)
a=m.M
if be!=0{goto j
}
g=1
d:A=g
o:bf=m.G0
m.G0=bf+32
if A==0{goto g
}
ad=W+1
bg= *_i32(a,uint32(l0)+36)
if ad<bg{w=w+4
W=ad
goto G
}
j=V
goto c
r:aT= *_i32(a,uint32(l0)+32)
aU= *_i32(a,uint32(aT)+12)
aV= *_i32(a,uint32(aU)+8)
K=base.B2i32(0<aV)
goto n
t:V=1
aS= *_i32(a,uint32(l0)+36)
if aS<=0{j=V
goto c
}
goto F
s:aw= *_i32(a,uint32(l0)+36)
if aw<=0{j=k
goto c
}
L=k
q=l0+40
N=k
L:b= *_i32(a,uint32(q))
l=0
ax=m.G0
ay=m.G4
if ax-ay<65536{goto M
}
az=m.G0
m.G0=az-32
*_i32(a,uint32(b)+4)=0
*_i64(a,uint32(b)+24)=l1
aA= *_i32(a,uint32(b))
switch aA{case 0,4,9:goto N
case 1:goto O
case 2:goto P
default:}
aM= *_i32(a,uint32(b)+40)
aN=Fn24172(m,aM,l1)
a=m.M
if aN==0{goto k
}
aO= *_i32(a,uint32(b)+44)
aP=Fn24172(m,aO,l1)
a=m.M
if aP!=0{goto k
}
f=1
e:u=f
p:aQ=m.G0
m.G0=aQ+32
if u!=0{goto Q
}
v=L
R:U=N+1
aR= *_i32(a,uint32(l0)+36)
if U<aR{L=v
q=q+4
N=U
goto L
}
j=v
goto c
M:base.Wasm_trap_unreachable()
for{}
k:Fn24173(m,b)
a=m.M
u=0
goto p
S:t=b+40
S=l
T:aJ= *_i32(a,uint32(t))
aK=Fn24172(m,aJ,l1)
a=m.M
if aK==0{goto k
}
T=S+1
aL= *_i32(a,uint32(b)+36)
if T<aL{t=t+4
S=T
goto T
}
f=R
goto e
N:aG= *_i32(a,uint32(b)+32)
aH= *_i32(a,uint32(aG)+12)
aI= *_i32(a,uint32(aH)+8)
u=base.B2i32(0<aI)
goto p
P:R=1
aF= *_i32(a,uint32(b)+36)
if aF<=0{f=R
goto e
}
goto S
O:aB= *_i32(a,uint32(b)+36)
if aB<=0{f=l
goto e
}
O=l
r=b+40
P=l
U:aC= *_i32(a,uint32(r))
aD=Fn24172(m,aC,l1)
a=m.M
if aD!=0{goto V
}
s=O
W:Q=P+1
aE= *_i32(a,uint32(b)+36)
if Q<aE{O=s
r=r+4
P=Q
goto U
}
f=s
goto e
V:s=1
goto W
Q:v=1
goto R
H:base.Wasm_trap_unreachable()
for{}
j:Fn24173(m,c)
a=m.M
A=0
goto o
X:z=c+40
ab=n
Y:a8= *_i32(a,uint32(z))
a9=Fn24172(m,a8,l1)
a=m.M
if a9==0{goto j
}
ac=ab+1
ba= *_i32(a,uint32(c)+36)
if ac<ba{z=z+4
ab=ac
goto Y
}
g=aa
goto d
I:a5= *_i32(a,uint32(c)+32)
a6= *_i32(a,uint32(a5)+12)
a7= *_i32(a,uint32(a6)+8)
A=base.B2i32(0<a7)
goto o
K:aa=1
a4= *_i32(a,uint32(c)+36)
if a4<=0{g=aa
goto d
}
goto X
J:a0= *_i32(a,uint32(c)+36)
if a0<=0{g=n
goto d
}
X=n
x=c+40
Y=n
Z:a1= *_i32(a,uint32(x))
a2=Fn24172(m,a1,l1)
a=m.M
if a2!=0{goto aa
}
y=X
ab:Z=Y+1
a3= *_i32(a,uint32(c)+36)
if Z<a3{X=y
x=x+4
Y=Z
goto Z
}
g=y
goto d
aa:y=1
goto ab
u:base.Wasm_trap_unreachable()
for{}
f:Fn24173(m,d)
a=m.M
E=0
goto l
ac:D=d+40
ai=o
ad:bt= *_i32(a,uint32(D))
bu=Fn24172(m,bt,l1)
a=m.M
if bu==0{goto f
}
aj=ai+1
bv= *_i32(a,uint32(d)+36)
if aj<bv{D=D+4
ai=aj
goto ad
}
h=ah
goto a
v:bq= *_i32(a,uint32(d)+32)
br= *_i32(a,uint32(bq)+12)
bs= *_i32(a,uint32(br)+8)
E=base.B2i32(0<bs)
goto l
x:ah=1
bp= *_i32(a,uint32(d)+36)
if bp<=0{h=ah
goto a
}
goto ac
w:bl= *_i32(a,uint32(d)+36)
if bl<=0{h=o
goto a
}
ae=o
B=d+40
af=o
ae:bm= *_i32(a,uint32(B))
bn=Fn24172(m,bm,l1)
a=m.M
if bn!=0{goto af
}
C=ae
ag:ag=af+1
bo= *_i32(a,uint32(d)+36)
if ag<bo{ae=C
B=B+4
af=ag
goto ae
}
h=C
goto a
af:C=1
goto ag
y:base.Wasm_trap_unreachable()
for{}
h:Fn24173(m,e)
a=m.M
I=0
goto m
ah:H=e+40
ao=p
ai:bN= *_i32(a,uint32(H))
bO=Fn24172(m,bN,l1)
a=m.M
if bO==0{goto h
}
ap=ao+1
bP= *_i32(a,uint32(e)+36)
if ap<bP{H=H+4
ao=ap
goto ai
}
i=an
goto b
z:bK= *_i32(a,uint32(e)+32)
bL= *_i32(a,uint32(bK)+12)
bM= *_i32(a,uint32(bL)+8)
I=base.B2i32(0<bM)
goto m
B:an=1
bJ= *_i32(a,uint32(e)+36)
if bJ<=0{i=an
goto b
}
goto ah
A:bF= *_i32(a,uint32(e)+36)
if bF<=0{i=p
goto b
}
ak=p
F=e+40
al=p
aj:bG= *_i32(a,uint32(F))
bH=Fn24172(m,bG,l1)
a=m.M
if bH!=0{goto ak
}
G=ak
al:am=al+1
bI= *_i32(a,uint32(e)+36)
if am<bI{ak=G
F=F+4
al=am
goto aj
}
i=G
goto b
ak:G=1
goto al
C:base.Wasm_trap_unreachable()
for{}
D:b2= *_i32(a,uint32(l0)+32)
b3= *_i32(a,uint32(b2)+12)
*_i32(a,uint32(b3)+8)=0
goto i
E:J=l0+40
aq=0
am:b0= *_i32(a,uint32(J))
Fn24173(m,b0)
a=m.M
ar=aq+1
b1= *_i32(a,uint32(l0)+36)
if ar<b1{J=J+4
aq=ar
goto am
}
goto i
goto i
}
func Fn24181(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,f,b,p,g,q,h,r,i,s,t,u,d,v,w,x int32
var y,z,A,B,C,D,E,j,k,F,l,G,e,H,c int32
var n int64
o=m.G0
f=16
b=o-f
m.G0=b
n=0
*_i64(a,uint32(l3)+20)=n
*_i64(a,uint32(l3)+12)=n
*_i32(a,uint32(l3)+8)=l2
*_i32(a,uint32(l3)+4)=l1
*_i32(a,uint32(l3))=l0
p= *_i32(a,uint32(l0)+32)
g=m.T0[p].(func(*base.Module,int32,int32)int32)(m,l1,l3+f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if g!=0{c=g
goto b
}
*_i64(a,uint32(l3)+20)= -1
h= *_i32(a,uint32(l3)+12)
r= *_i32(a,uint32(l3)+16)
if h<r{goto d
}
e:c=0
b:m.G0=b+16
return c
a:return 0
d:i=h
f:s= *_i32(a,uint32(l3)+4)
t= *_i32(a,uint32(l3))
u= *_i32(a,uint32(t)+36)
d=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,s,i,b+12,b+8,b+4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d!=0{c=d
goto b
}
w= *_i32(a,uint32(b)+8)
x= *_i32(a,uint32(l3)+8)
if w!=x{goto c
}
y= *_i32(a,uint32(b)+4)
z= *_i32(a,uint32(l3)+4)
A= *_i32(a,uint32(b)+12)
B= *_i32(a,uint32(l3))
C= *_i32(a,uint32(B)+28)
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,z,A)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=y+D-1
k= *_i32(a,uint32(b)+4)
F= *_i32(a,uint32(l3)+20)
if F<0{goto g
}
l= *_i32(a,uint32(l3)+24)
if l<k{c=d
goto b
}
if j<=l{goto c
}
h: *_i32(a,uint32(l3)+24)=j
c:G= *_i32(a,uint32(l3)+12)
e=G+1
*_i32(a,uint32(l3)+12)=e
H= *_i32(a,uint32(l3)+16)
if e<H{i=e
goto f
}
goto e
g: *_i32(a,uint32(l3)+20)=k
goto h
}
func Fn24213(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,b,k,l,n,o,p,c,q,e,r,f,s,t,u,v int32
var w,d,g,h,i,x,y int32
j=m.G0
b=j-128
m.G0=b
*_i32(a,uint32(b)+20)=l2
k= *_i32(a,uint32(l0)+40)
if k!=0{goto c
}
l= *_i32(a,uint32(l0)+48)
if 99<l{goto c
}
n= *_i32(a,uint32(b)+20)
o=Fn22857(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto d
}
c=0
*_u16(a,uint32(b)+44)=uint16(c)
*_i32(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=4294967296000000070
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+28)=b+48
Fn22862(m,b+24,l1,n)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e= *_i32(a,uint32(b)+28)
if e==0{goto b
}
r= *_i32(a,uint32(b)+40)
f=0
*_u8(a,uint32(e+r))=uint8(f)
s= *_i32(a,uint32(b)+36)
if s==f{goto b
}
t=int32(*_u8(a,uint32(b)+45))
if t&4!=0{goto b
}
u=Fn22875(m,b+24)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=u
e:if d==0{goto d
}
g= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b))=g
if g!=0{goto f
}
h=9844351
g: *_i32(a,uint32(b)+4)=h
i=Fn22877(m,8391957,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+44)=i
if i!=0{goto h
}
d: *_i32(a,uint32(l0)+40)=7
h:y= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=y+1
c:m.G0=b+128
return
a:return
b:w= *_i32(a,uint32(b)+28)
d=w
goto e
f:h=9843598
goto g
}
func Fn24245(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,b,d,e,c,k,l,n,o,p,f,q,r,s int32
var t,u,v,w,x,y,z,A,B,g int32
_,_,_=n,w,y
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
b=j-48
m.G0=b
d= *_i32(a,uint32(l0)+32)
e= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b+32))=l1
*_i32(a,uint32(b+28))=e
*_i32(a,uint32(b+24))=d
*_i32(a,uint32(b+20))=l1
*_i32(a,uint32(b+16))=e
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=d
c=Fn22877(m,9360321,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{goto c
}
l= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=0
n=Fn23062(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+12)
f=0
q=Fn22904(m,p,c,f,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[147]))
if s!=0{goto d
}
e:A= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[A].(func(*base.Module,int32))(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g=q
f:m.G0=b+48
return g
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:g=7
goto f
d:t= *(*int32)(unsafe.Add(a,_consts[148]))
u=m.T0[t].(func(*base.Module,int32)int32)(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=28166848
x= *(*int32)(unsafe.Add(a,_consts[149]))
*(*int32)(unsafe.Add(a,_consts[149]))=x-u
y=28166884
z= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=z-1
goto e
}
func Fn24256(m*base.Module,l0 int32,l1 int64,l2 int64)int32{a:=m.M
var g,h,n,o,c,p,q,r,i,s,t,d,u,v,w,x int32
var y,z,b,e,A,j,B,f,C,D,E,F,G,k int32
var H,l int64
_=y
g=0
h= *_i32(a,uint32(l0)+100)
n=Fn23021(m,h,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto b
}
c= *_i32(a,uint32(h)+100)
p=int32(*_u8(a,uint32(c)+17))
if p&144!=0{goto e
}
r=4
*_u16(a,uint32(c)+16)=uint16(r)
*_i64(a,uint32(c))=l1
b:i= *_i32(a,uint32(l0)+100)
s=Fn23021(m,i,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto c
}
d= *_i32(a,uint32(i)+100)
u=int32(*_u8(a,uint32(d)+57))
if u&144!=0{goto f
}
w=4
*_u16(a,uint32(d)+56)=uint16(w)
*_i64(a,uint32(d)+40)=l2
c:x= *_i32(a,uint32(l0)+100)
y=Fn22901(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b= *_i32(a,uint32(l0)+100)
if b==0{goto g
}
e= *_i32(a,uint32(b))
H= *_i64(a,uint32(b)+136)
if 0<H{goto h
}
i:j=Fn22911(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=0
*_i32(a,uint32(b)+36)=f
C=1
*_u8(a,uint32(b)+151)=uint8(C)
l=0
*_i64(a,uint32(b)+40)=l
D=65282
*_u16(a,uint32(b)+148)=uint16(D)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=l
*_i32(a,uint32(b)+48)=f
if j==f{goto j
}
d:F=Fn22912(m,e,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k=F
k:return k
a:return 0
e:Fn22916(m,c,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:Fn22916(m,d+40,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
g:return 0
h:Fn22910(m,e,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto i
j:E=int32(*_u8(a,uint32(e)+87))
if E==0{k=g
goto k
}
goto d
goto d
}
func Fn24257(m*base.Module,l0 int32,l1 int64,l2 int64)int32{a:=m.M
var g,h,n,o,c,p,q,r,i,s,t,d,u,v,w,x int32
var y,z,b,e,A,j,B,f,C,D,E,F,G,k int32
var H,l int64
_=y
g=0
h= *_i32(a,uint32(l0)+88)
n=Fn23021(m,h,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto b
}
c= *_i32(a,uint32(h)+100)
p=int32(*_u8(a,uint32(c)+17))
if p&144!=0{goto e
}
r=4
*_u16(a,uint32(c)+16)=uint16(r)
*_i64(a,uint32(c))=l1
b:i= *_i32(a,uint32(l0)+88)
s=Fn23021(m,i,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto c
}
d= *_i32(a,uint32(i)+100)
u=int32(*_u8(a,uint32(d)+57))
if u&144!=0{goto f
}
w=4
*_u16(a,uint32(d)+56)=uint16(w)
*_i64(a,uint32(d)+40)=l2
c:x= *_i32(a,uint32(l0)+88)
y=Fn22901(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b= *_i32(a,uint32(l0)+88)
if b==0{goto g
}
e= *_i32(a,uint32(b))
H= *_i64(a,uint32(b)+136)
if 0<H{goto h
}
i:j=Fn22911(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=0
*_i32(a,uint32(b)+36)=f
C=1
*_u8(a,uint32(b)+151)=uint8(C)
l=0
*_i64(a,uint32(b)+40)=l
D=65282
*_u16(a,uint32(b)+148)=uint16(D)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=l
*_i32(a,uint32(b)+48)=f
if j==f{goto j
}
d:F=Fn22912(m,e,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k=F
k:return k
a:return 0
e:Fn22916(m,c,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:Fn22916(m,d+40,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
g:return 0
h:Fn22910(m,e,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto i
j:E=int32(*_u8(a,uint32(e)+87))
if E==0{k=g
goto k
}
goto d
goto d
}
func Fn24345(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,g,h,q,d,i,e,j,r,k,s,t,u,v,w,f int32
var l,n,o,p,b,x int32
c=l2
g=0
*_u16(a,uint32(l0)+4)=uint16(g)
h=1
if l1==g{b=h
goto a
}
q= *_i32(a,uint32(l1))
if q!=764702{b=h
goto a
}
if 18<uint32(c){goto e
}
d=int32(1)<<(uint(c)%32)
if d&57860!=0{goto c
}
i=int32(*_u16(a,uint32(l1)+84))
if i==0{goto c
}
e=l1+86
j=i
f:r=int32(*_u16(a,uint32(e)))
if r==16406{goto b
}
k=j-1
if k!=0{e=e+2
j=k
goto f
}
c:if d&523789==0{goto b
}
s=int32(*_u16(a,uint32(l1)+84))
if s==0{goto b
}
b=8
a:if l3!=0{goto g
}
h:x=int32(*_u16(a,uint32(l0)+4))
return base.B2i32(x!=0)
e:b=10
goto a
b:if d&400891!=0{goto d
}
t= *_i32(a,uint32(l1)+188)
if t==0{goto d
}
u= *_i32(a,uint32(l1)+144)
v=Fn25355(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto i
}
if v!=0{b=8
goto a
}
d:f=int32(*_u16(a,uint32(l1)+84))
if 14<uint32(f){goto j
}
l=1
*_u16(a,uint32(l1+f<<(uint(l)%32))+86)=uint16(c)
n=f+l
*_u16(a,uint32(l1)+84)=uint16(n)
o=0
if c!=2{goto k
}
p=o
l: *_i32(a,uint32(l0))=p
*_u16(a,uint32(l0)+4)=uint16(n)
b=o
goto a
i:return 0
j:b=8
goto a
k:p=l1
goto l
g: *_i32(a,uint32(l3))=b
goto h
}
func Fn24472(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var q,b,r,s,d,i,f,g,t,u,c,j,k,v,w,h int32
var x,y,l,z,n,A,B,C,D,E,F,o,p,e int32
q=m.G0
b=q-16
m.G0=b
if l6!=0{goto f
}
d=0
g:if l1==0{goto h
}
i= -902
f=0
g=Fn25435(m,l0,base.I64_extend_i32_s(l1))
a=m.M
if g==f{c=f
goto c
}
t=int32(*_u8(a,uint32(g)+92))
if t&2!=0{c=f
goto c
}
u= *_i32(a,uint32(g)+44)
c=u
c:if c==0{e=i
goto b
}
j=c+36
k=Fn24283(m,j,l2,l3,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
if k!=0{goto i
}
w=int32(*_u8(a,uint32(c)+84))
if w&2==0{goto e
}
h= *_i32(a,uint32(j))
if h==0{goto j
}
x= *_i32(a,uint32(h)+8)
y= *_i32(a,uint32(h)+12)
l=base.B2i32(uint32(y)<=uint32(x))
k:if l==0{goto e
}
*_i32(a,uint32(l4))=1
e:if d==0{goto a
}
z=int32(*_u8(a,uint32(d)+1075))
if z&64==0{goto a
}
n= *_i32(a,uint32(d)+2064)
if n!=0{goto l
}
if l6==0{goto a
}
m:B= *_i32(a,uint32(l6))
C= *_i32(a,uint32(B)+8)
if C<=0{goto a
}
D= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b))=D
E= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=E
Fn24491(m,d,l6,8440696,b)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
a:o= *_i32(a,uint32(b)+12)
if o<0{goto n
}
p=o
o:e=p
b:m.G0=b+16
return e
f:r= *_i32(a,uint32(l6)+8)
s= *_i32(a,uint32(r)+4)
d=s
goto g
h:e= -501
goto b
d:return 0
i:if k!=81{e=i
goto b
}
e= -508
goto b
j:l=1
goto k
l:if l6==0{goto a
}
A= *_i32(a,uint32(n)+4)
if 0<A{goto m
}
goto a
n:p= -902
goto o
}
func Fn24600(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,q,r,c,s,t,i,j,d,u,k,e,l,v,w,x int32
var n,y,o,z,A,p,B,C,D,E,F,f int32
var G,H,I,J,K,g,h,L int64
b= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(b)+32)
switch q-1{case 0:goto f
case 1:goto g
case 2:goto h
default:}
b:D= *_i32(a,uint32(l1)+4)
E=Fn25027(m,l0,D,l2,l3,l4,l5)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return E
c:f=0
*_u8(a,uint32(l5))=uint8(f)
*_i32(a,uint32(l4))=f
return f
f:e=l0+1096
Fn25425(m,e)
a=m.M
l=b+16
J= *_i64(a,uint32(e))
K= *_i64(a,uint32(l))
g=J-K
if 9223372036854774<g{goto i
}
if g< -9223372036854774{goto j
}
v= *_i32(a,uint32(e)+8)
w= *_i32(a,uint32(l)+8)
x=base.I32_div_s(v-w,int32(1000))
h=base.I64_extend_i32_s(x)+g*1000
d:L=int64(*_u16(a,uint32(l0)+1046))
if h<L{goto c
}
n= *_i32(a,uint32(l1)+8)
y= *_i32(a,uint32(n)+32)
if y!=0{goto k
}
l:A=int32(*_u8(a,uint32(l0)+1075))
if A&64==0{goto b
}
p= *_i32(a,uint32(l0)+2064)
if p!=0{goto m
}
e:Fn24489(m,l0,8879792,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
h:k=0
*_u8(a,uint32(l5))=uint8(k)
*_i32(a,uint32(l4))=k
return 26
g:r=int32(*_u8(a,uint32(l0)+279))
if r&4!=0{goto n
}
j=1
o:if j==0{goto c
}
*_i32(a,uint32(b)+32)=1
d=l0+1096
Fn25425(m,d)
a=m.M
G= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+24)=G
H= *_i64(a,uint32(d))
*_i64(a,uint32(b)+16)=H
I=int64(*_u16(a,uint32(l0)+1046))
Fn24764(m,l0,0,I,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
n:c= *_i32(a,uint32(l0+212))
if c==0{goto p
}
s= *_i32(a,uint32(c)+8)
t= *_i32(a,uint32(c)+12)
i=base.B2i32(uint32(t)<=uint32(s))
q:j=i
goto o
p:i=1
goto q
a:return 0
i:h=9223372036854775807
goto d
j:h=int64(-9223372036854775807-1)
goto d
k:o=0
*_i32(a,uint32(n)+32)=o
Fn24767(m,l0,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto l
m:B= *_i32(a,uint32(p)+4)
if B<=0{goto b
}
goto e
goto e
}
func Fn25003(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,k,b,c,l,t,n,u,v,o,w,x,y,h,z,p int32
var i,q,A,d,e,B,C,r,f,j,D,E,F,g int32
s=m.G0
k=16
b=s-k
m.G0=b
c=l0+k
l= *_i32(a,uint32(l0)+16)
if l==0{goto d
}
t= *_i32(a,uint32(l)+20)
if l2!=t{goto g
}
h:o=Fn25008(m,l0,l1,l2,l3,l4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if o!=0{e=o
goto b
}
x=Fn25007(m,l0,l1,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=x
e:if d!=0{e=d
goto b
}
g=0
c:m.G0=b+16
return g
b:B=int32(*_u8(a,uint32(l0)+20))
C=B|1
*_u8(a,uint32(l0)+20)=uint8(C)
r= *_i32(a,uint32(l0)+16)
if r==0{g=e
goto c
}
f=r
i:j= *_i32(a,uint32(f))
Fn25153(m,f+4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[154]))
m.T0[E].(func(*base.Module,int32))(m,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(c))=j
if j!=0{f=j
goto i
}
g=e
goto c
d:h=Fn25009(m,l0,l1,l2,l3,l4,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if h!=0{goto j
}
p=0
k:if p!=0{g=h
goto c
}
i= *_i32(a,uint32(b)+12)
if uint32(i)<uint32(l4){goto l
}
f:d=0
goto e
g:n=Fn25007(m,l0,l1,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if n!=0{e=n
goto b
}
v= *_i32(a,uint32(c))
if v==0{goto d
}
goto h
a:return 0
j:p=base.B2i32(h!=81)
goto k
l:q=Fn25008(m,l0,l1,l2,l3+i,l4-i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if q!=0{d=q
goto e
}
goto f
goto f
}
func Fn25318(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var p,q,r,c,b,s,t,u,g,v,j,k,e,l,f,n int32
var o,h,w,x,i,y,z,A,d,B int32
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
c=r-16
m.G0=c
*_i32(a,uint32(l5))=0
b= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=l1
t= *_i32(a,uint32(b)+108)
if t==1{goto d
}
l=0
e:f= *_i32(a,uint32(b)+104)
if f!=0{goto f
}
o=l2
h=l3
g:if h==0{d=l
goto a
}
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(w)+84)
i=m.T0[x].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,o,h,c+8)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if i!=0{d=i
goto a
}
z= *_i32(a,uint32(l5))
A= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l5))=z+A
d=i
a:B= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(B)+36)=s
m.G0=c+16
return d
c:base.Wasm_trap_unreachable()
for{}
d:u=0
*_u8(a,uint32(c)+15)=uint8(u)
g=Fn25319(m,l0,l1,l2,l3,c+15)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
j=int32(*_u8(a,uint32(c)+15))
if j!=0{goto h
}
k=81
i:if g!=0{goto j
}
e=k
k:if g!=0{d=e
goto a
}
if j==0{d=e
goto a
}
l=e
goto e
b:return 0
h:k=0
goto i
j:e=g
goto k
f:if!(uint32(l3)<=uint32(f)){*_i32(a,uint32(l5))=f
n= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+104)=0
o=l2+n
h=l3-n
goto g
}
*_i32(a,uint32(b)+104)=f-l3
*_i32(a,uint32(l5))=l3
d=0
goto a
}
func Fn25416(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var g,h,n,i,o,d,e int64
var p,j,q,k,r,b,s,t,u,c,v,w,f,l int32
g=0
*_i64(a,uint32(l1))=g
p=8
j= *_i32(a,uint32(l0))
q=int32(*_u8(a,uint32(j)))
if uint32((q-103)&255)<201{l=p
goto b
}
k=int32(*_u8(a,uint32(q)+uint32(_consts[155])))
if k==0{l=p
goto b
}
if 16<=l2{goto c
}
u=k
c=j+1
o=g
d:d=base.I64_extend_i32_u(u)&15|o<<4
if l2<d{goto e
}
v=int32(*_u8(a,uint32(c)))
if uint32((v-103)&255)<201{f=c
e=d
goto a
}
w=int32(*_u8(a,uint32(v)+uint32(_consts[155])))
if w!=0{u=w
c=c+1
o=d
goto d
}
f=c
e=d
a: *_i32(a,uint32(l0))=f
*_i64(a,uint32(l1))=e
l=0
b:return l
c:r=k
b=j+1
h=g
f:n=base.I64_extend_i32_u(r)&15
if int64(uint64(l2-n)>>4)<h{goto g
}
i=h<<4|n
s=int32(*_u8(a,uint32(b)))
if uint32((s-103)&255)<201{f=b
e=i
goto a
}
t=int32(*_u8(a,uint32(s)+uint32(_consts[155])))
if t!=0{r=t
b=b+1
h=i
goto f
}
f=b
e=i
goto a
g:return 7
e:return 7
}
func Fn25441(m*base.Module,l0 int32)int32{a:=m.M
var l,h,n,o,e,f,b,p,c,i,d,q,j,r,s,t int32
var k,g,u int32
l= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l))
if h!=0{goto c
}
n= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(l0)+20)
if n==o{g= -502
goto a
}
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+8)
b=Fn25565(m,f,24)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if b==0{g= -901
goto a
}
c=24610599
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=c
i=0
*_i32(a,uint32(b))=i
if e!=0{goto d
}
j=c
e:r= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(r))=b
s= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=s+1
t= *_i32(a,uint32(l0)+28)
k=j+t
*_i32(a,uint32(b)+16)=k
*_i32(a,uint32(b)+12)=k
g=i
a:return g
c: *_i32(a,uint32(l0)+4)=h
return 0
f:Fn25566(m,f,b)
a=m.M
u=m.ExcPending
if u==0{return-901
}
b:return 0
d:d=Fn25568(m,f,0,e)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if d==0{goto f
}
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b)+8)=e+d
j=d
goto e
}
func Fn25474(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,h,l,c,e,n,f,b,o,p,i,g,q,j,r,s int32
var t,u,v int32
var d int64
k=l5
h=0
if l1==h{goto c
}
l=int32(*_u8(a,uint32(l0)+1623))
if base.B2i32(l==0)==l1&1{return-501
}
c:c=l0+1332
if l4==0{f=h
goto b
}
if uint32(l4-16377)<4294950911{goto d
}
e=Fn25565(m,c,l4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e==0{goto e
}
if l4==0{f=e
goto b
}
base.MemoryCopy(m,e,l3,l4)
f=e
b:b=Fn25565(m,c,96)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{goto f
}
d=0
*_i64(a,uint32(b)+85)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+56)=d
i= *_i32(a,uint32(l0)+1508)
if l1<i{goto g
}
g=i
h:q=0
*_u8(a,uint32(b)+28)=uint8(q)
*_i32(a,uint32(b)+24)=l4
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+12)=g
*_i64(a,uint32(b)+4)=30064771072
*_i32(a,uint32(b))=l4+8
*_u8(a,uint32(b)+56)=uint8(k)
j=Fn25482(m,l0,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if j!=0{goto i
}
*_i32(a,uint32(l0)+1508)=g
u=int32(*_u8(a,uint32(l0)+1624))
v=u|16
*_u8(a,uint32(l0)+1624)=uint8(v)
return 0
d:return-501
a:return 0
e:return-901
f:Fn25566(m,c,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return-901
g:g=l1
goto h
i:Fn25450(m,b,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn25566(m,c,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return j
}
func Fn25503(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,e,f,j,u,k,l,v,w,n,x,y,z,o,A int32
var B,p,q,b,C,g,D,r,E,F,s,c int32
var G,H,I,t,d int64
h= -524
G=int64(*_i32(a,uint32(l0)+76))
H=int64(*_i32(a,uint32(l1)+4))
I=int64(*_i32(a,uint32(l1)+8))
t=G+(H-I)
if 18446744069414584320<=uint64(t-2147483648){goto c
}
i= -1
d:if i!=0{c=h
goto a
}
e= *_i32(a,uint32(l0)+76)
f= *_i32(a,uint32(l0)+64)
if 2147483647<base.I64_extend_i32_s(e)-base.I64_extend_i32_s(f){c=h
goto a
}
j=0
u=int32(*_u8(a,uint32(l0)+95))
if u!=0{c=j
goto a
}
k=l0- -64
l= *_i32(a,uint32(l1))
v=int32(*_u8(a,uint32(l)+1604))
if v&1!=0{goto e
}
o=0
if base.B2i32(o<e)&base.B2i32(o<f)&base.B2i32(uint32(int32(uint32(e)>>1))<=uint32(f))==0{c=j
goto a
}
A= *_i32(a,uint32(l0)+64)
B= *_i32(a,uint32(l0)+56)
p= *_i32(a,uint32(l1))
q=p+1332
b=Fn25565(m,q,96)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if b==0{goto f
}
d=0
*_i64(a,uint32(b)+85)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+56)=d
g=0
*_u8(a,uint32(b)+16)=uint8(g)
*_i32(a,uint32(b)+12)=A
*_u16(a,uint32(b)+10)=uint16(g)
*_u8(a,uint32(b)+9)=uint8(g)
D=8
*_u8(a,uint32(b)+8)=uint8(D)
*_i32(a,uint32(b)+4)=B
*_i32(a,uint32(b))=4
r=Fn25482(m,p,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if r!=0{goto g
}
s=0
*_i32(a,uint32(k))=s
c=s
a:return c
c: *_u32(a,uint32(l0)+76)=uint32(t)
i=0
goto d
e:w= *_i32(a,uint32(l0)+72)
n=0
x= *_i32(a,uint32(l0)+56)
y=Fn25517(m,l,l0+68,k,w,n,x,n,e)
a=m.M
z=m.ExcPending
if z==0{return y
}
b:return 0
f:return-901
g:Fn25566(m,q,b)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
return r
}
func Fn25537(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,h,i,j,c,k,f,l,e,n,q,g,o,r,s,t int32
var u,v,w,p,d int32
b= *_i32(a,uint32(l3))
if 0<b{goto b
}
g= -524
o= *_i32(a,uint32(l0))
if base.I64_extend_i32_s(o)+base.I64_extend_i32_s(b)<0{d=g
goto a
}
r= *_i32(a,uint32(l1))
if r< -2147483648-b{d=g
goto a
}
s= *_i32(a,uint32(l2))
if b+2147483647<s{d=g
goto a
}
*_i32(a,uint32(l0))=b+o
t= *_i32(a,uint32(l1))
u= *_i32(a,uint32(l3))
*_i32(a,uint32(l1))=t+u
v= *_i32(a,uint32(l2))
w= *_i32(a,uint32(l3))
*_i32(a,uint32(l2))=v-w
p=0
*_i32(a,uint32(l3))=p
d=p
a:return d
b:h= *_i32(a,uint32(l1))
i=0
if i<h{goto c
}
j=i
d:c=j-b
if 0<=c{goto e
}
k= *_i32(a,uint32(l0))
if c+2147483647<k{d= -524
goto a
}
*_i32(a,uint32(l0))=k-c
f= *_i32(a,uint32(l2))
l=0-c
if f<l{goto f
}
e=l
g: *_i32(a,uint32(l2))=f-e
n= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=n&(n>>31)+e
q= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=q-e
return 0
c:j=h
goto d
e: *_i32(a,uint32(l1))=c
return 0
f:e=f
goto g
}
func Fn25844(m*base.Module,l0 int32)int32{a:=m.M
var o,b,f,p,q,g,c,h,d,r,s,t,e,u,i,j int32
var v,k,w,x,y,l,n,z,A,B int32
o=m.G0
b=o-16
m.G0=b
*_i32(a,uint32(l0)+832)=33
f=8
Fn25836(m,l0,b+f,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=int32(*_u8(a,uint32(b)+8))
g=q<<24
if 0<=g{goto b
}
Fn25806(m,l0,8961372)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
c:Fn25812(m,l0,9529177)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn25812(m,l0,9526945)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:c= *_i32(a,uint32(b)+12)
h=8
d=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(h)%32))^base.I32_rotr(c,h)
*_i32(a,uint32(l0)+388)=d
r=int32(*_u8(a,uint32(b)+11))
s=int32(*_u8(a,uint32(b)+10))
t=int32(*_u8(a,uint32(b)+9))
e=0
u=Fn14991(m,e,e,e)
a=m.M
*_i32(a,uint32(l0)+416)=u
i= *_i32(a,uint32(l0)+220)
j=768
v=int32(*_u8(a,uint32(l0)+391))
if v&32!=0{goto e
}
k=base.B2i32(i&2048==0)
f:if k==0{goto g
}
w= *_i32(a,uint32(l0)+416)
x=Fn14991(m,w,b+12,4)
a=m.M
*_i32(a,uint32(l0)+416)=x
g:y=int32(*_i8(a,uint32(b)+8))
if y<0{goto d
}
l=d& -538968097
if(d&-1061101376^1077952576|(l-1094795585)|(1515870810-l))&-522133280!=0{goto c
}
*_i32(a,uint32(l0)+832)=65
n=16
m.G0=b+n
return t<<(uint(n)%32)|r|s<<8|g
e:k=base.B2i32(i&j!=j)
goto f
}
func Fn25855(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var K,g,h,q,r,i,c,L,N,O,s,t,j,u,k,v int32
var P,w,x,d,b,y,Q,l,z,A,n,B,C,e,o,D int32
var f,R,E,F,G,H,I,S,p,J int32
_=R
K=int32(*_u8(a,uint32(l0)+11))
g=int32(uint32(K+7)>>3)
if g==0{u=l2
k=l1
v=l1
}else{h=l1+g
q=l1+1
if uint32(q)<uint32(h){r=h
}else{r=q
}
i=l2
c=l1
for{L=int32(*_u8(a,uint32(i)))
N=int32(*_u8(a,uint32(c)))
O=L+N
*_u8(a,uint32(c))=uint8(O)
s=1
t=i+s
j=c+s
if uint32(j)<uint32(h){i=t
c=j
continue
}
break
break
}
u=t
k=j
v=r
}
P= *_i32(a,uint32(l0)+4)
w=l1+P
if uint32(k)<uint32(w){x=0-g
d=u
b=k
y=w-v
for{Q=int32(*_u8(a,uint32(b)))
l=int32(*_u8(a,uint32(x+d)))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(x+b)))
n=A-l
B=31
C=n>>(uint(B)%32)
e=n^C-C
o=z-l
D=o>>(uint(B)%32)
f=o^D-D
R=base.B2i32(uint32(e)<uint32(f))
if uint32(e)<uint32(f){E=z
}else{E=A
}
F=n+o
G=F>>31
if uint32(e)<uint32(f){H=e
}else{H=f
}
if uint32(F^G-G)<uint32(H){I=l
}else{I=E
}
S=Q+I
*_u8(a,uint32(b))=uint8(S)
p=1
J=y-p
if J!=0{d=d+p
b=b+p
y=J
continue
}
break
break
}
}else{}
return
}
func Fn25883(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,b,d,l,e,f,n,g,o,p,c,q,r,s,t,h int32
var i,u,v,w,x,y,z,A,B,C,j int32
var D int64
k=m.G0
b=k-16
m.G0=b
d= *_i32(a,uint32(l0)+216)
if d&4!=0{goto d
}
e:Fn25836(m,l0,b+9,7)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
e= *_i32(a,uint32(l0)+220)
f=768
n=int32(*_u8(a,uint32(l0)+391))
if n&32!=0{goto f
}
g=base.B2i32(e&2048==0)
g:if g==0{goto h
}
o= *_i32(a,uint32(l0)+416)
p=Fn14991(m,o,b+9,7)
a=m.M
*_i32(a,uint32(l0)+416)=p
h:c=0
q=Fn25846(m,l0,c,c)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if q==0{goto i
}
j=c
j:m.G0=b+16
return j
d: *_i32(a,uint32(l0)+216)=d|8
goto e
c:return 0
f:g=base.B2i32(e&f!=f)
goto g
i:s=int32(*_u8(a,uint32(b)+15))
*_u8(a,uint32(b)+6)=uint8(s)
t= *_i32(a,uint32(b)+11)
*_i32(a,uint32(b)+2)=t
h=int32(*_u16(a,uint32(b)+9))
i=8
u=h<<(uint(i)%32)|int32(uint32(h)>>(uint(i)%32))
*_u16(a,uint32(b))=uint16(u)
if l0==0{goto a
}
if l1==0{goto a
}
if b==0{goto a
}
v=int32(*_u8(a,uint32(l0)+217))
if v&2!=0{goto a
}
w=int32(*_u8(a,uint32(b)+2))
if uint32((w-13)&255)<244{goto b
}
x=int32(*_u8(a,uint32(b)+3))
if uint32((x-32)&255)<225{goto b
}
y=int32(*_u8(a,uint32(b)+4))
if 23<uint32(y){goto b
}
z=int32(*_u8(a,uint32(b)+5))
if 59<uint32(z){goto b
}
A=int32(*_u8(a,uint32(b)+6))
if uint32(A)<61{goto k
}
b:Fn25808(m,l0,8884268)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
a:j=3
goto j
k:D= *_i64(a,uint32(b))
*_i64(a,uint32(l1)+100)=D
C= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=C|512
goto a
}
func Fn26057(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var k,e,c,C,l,n,o,p,d,f,g,q,a,r,D,s int32
var E,F,G,h,i,t,u,v,j,w,H,x,y,z,I,A int32
var B int32
k=1
e=l3>>16
if e<=k{goto a
}
c=e
b:C=base.I32_div_s(int32(65536),c*l1)
if 0<l0{goto c
}
d:return
a:c=k
goto b
c:l=1
n=c&3
o=0
p=o
d=l4+l2>>16<<(uint(l)%32)
f=l5
e:g=0
if e<4{goto f
}
q=0
a=d
r=g
g:D=int32(*(*uint16)(unsafe.Add(b,uint32(a+6))))
s=4
E=int32(*(*uint16)(unsafe.Add(b,uint32(a+s))))
F=int32(*(*uint16)(unsafe.Add(b,uint32(a+2))))
G=int32(*(*uint16)(unsafe.Add(b,uint32(a))))
h=D+(E+(F+(r+G)))
i=q-s
if o-c&-4!=i{q=i
a=a+8
r=h
goto g
}
if n==0{z=h
goto h
}
t=h
u=0-i
i:v=n
j=d+u<<1
w=t
j:H=int32(*(*uint16)(unsafe.Add(b,uint32(j))))
x=w+H
y=v-1
if y!=0{v=y
j=j+2
w=x
goto j
}
z=x
h:I=int32(uint32(z*C)>>16)
*(*uint8)(unsafe.Add(b,uint32(f)))=uint8(I)
A=1
B=p+A
if B!=l0{p=B
d=d+c<<(uint(l)%32)
f=f+A
goto e
}
goto d
f:t=g
u=g
goto i
}
func Fn26175(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,n,b,d,o,e,p,c,f,g,h,i,j,k int32
var t,q,r,u,s int64
l=0
if l<l2{n=l2
}else{n=l
}
b=l0
d=n
for{if d!=0{o=b-16
t=int64(*_u8(a,uint32(b)))
q=72340172838076673
r=t*q
*_i64(a,uint32(o))=r
*_i64(a,uint32(o)+8)=r
e=l1+b
p=1
u=int64(*_u8(a,uint32(e-p)))
s=u*q
*_i64(a,uint32(e))=s
*_i64(a,uint32(e)+8)=s
b=l3+b
d=d-p
continue
}
break
break
}
c=l1+32
f=16
g=f
h=l0-l3<<4-f
for{if g==0{break
}
if c!=0{base.MemoryCopy(m,h,l0-f,c)
}else{}
g=g-1
h=l3+h
continue
break
}
i=16
j=i
k=l2*l3+l0-i
for{if j==0{break
}
if c!=0{base.MemoryCopy(m,k,l0+(l2-1)*l3-i,c)
}else{}
j=j-1
k=l3+k
continue
break
}
return
}
func Fn26773(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,E,b,l,h,e,i,F,n,o,p,G,q,r,d,f int32
var j,s,t,H,u,v,w,x,c,y,z,A,B,C,D,k int32
g=0
E=m.G0
b=E-48
m.G0=b
l=int32(*_u16(a,uint32(l0-2)))
*_u16(a,uint32(b)+2)=uint16(l)
*_u16(a,uint32(b))=uint16(l)
if g<l1{h=l1
}else{h=g
}
e=g
i=h
for{if i!=0{F=int32(*_u16(a,uint32(l0+e)))
*_u16(a,uint32(e+b+4))=uint16(F)
e=e+2
i=i-1
continue
}
break
break
}
n=l1<<1
o=4
p=l0-2
G=int32(*_u16(a,uint32(p+n)))
*_u16(a,uint32(b+n+o))=uint16(G)
q=int32(*_u16(a,uint32(b)))
*_u16(a,uint32(l0-o))=uint16(q)
r=q
d=b|6
f=p
j=h
for{if j==0{break
}
s=4
t=int32(*_u16(a,uint32(d-s)))
H=int32(*_u16(a,uint32(d)))
u=2
v=int32(*_u16(a,uint32(d-u)))
*_u16(a,uint32(f+u))=uint16(v)
w=((t+v)*9-(H+r&65535)+8)>>(uint(s)%32)
x=0
if x<w{c=w
}else{c=x
}
switch l2-10{case 0:A=1023
if uint32(A)<=uint32(c){B=A
}else{B=c
}
k=B
default:y=255
if uint32(y)<=uint32(c){z=y
}else{z=c
}
k=z
case 2:C=4095
if uint32(C)<=uint32(c){D=C
}else{D=c
}
k=D
}
*_u16(a,uint32(f))=uint16(k)
r=t
d=d+2
f=f+4
j=j-1
continue
break
}
m.G0=b+48
return
}
func Fn26836(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){b:=m.M
var T,U,a,V,W,X,c,Y,k,Z,aa,l,ab,ac,n,ad int32
var o,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,d,aq,p int32
var ar,as,q,at,au,r,av,s,aw,e,ax,t,ay,az,u,aA int32
var aB,v,aC,w,f,aD,x,aE,aF,y,aG,aH,z,aI,A,aJ int32
var g,aK,B,aL,aM,C,aN,aO,D,aP,E,a9,h,aQ,F,aR int32
var aS,G,aT,aU,H,aV,I,ba,aW,J,i,aX,K,aY,aZ,L int32
var a0,a1,N,a2,O,bb,j,a3,P,a4,a5,Q,a6,a7,R,a8 int32
var S,bc int32
T=int32(*(*uint16)(unsafe.Add(b,uint32(l2))))
U=l6-8
a=int32(128)<<(uint(U)%32)
V=base.I32_extend16_s(T-a)
W=int32(*(*uint16)(unsafe.Add(b,uint32(l5))))
X=base.I32_extend16_s(W-a)
c=V-X
switch l6-10{case 0:Y= -512
if c<=Y{k=Y
}else{k=c
}
if 511<=k{Z=511
}else{Z=k
}
o=Z
default:ac= -128
if c<=ac{n=ac
}else{n=c
}
if 127<=n{ad=127
}else{ad=n
}
o=ad
case 2:aa= -2048
if c<=aa{l=aa
}else{l=c
}
if 2047<=l{ab=2047
}else{ab=l
}
o=ab
}
ae=base.I32_extend16_s(l1<<(uint(U)%32))
af=int32(*(*uint16)(unsafe.Add(b,uint32(l3))))
ag=T-af
ah=31
ai=ag>>(uint(ah)%32)
aj=int32(*(*uint16)(unsafe.Add(b,uint32(l4))))
ak=W-aj
al=ak>>(uint(ah)%32)
am=base.B2i32(ag^ai-ai<=ae)&base.B2i32(ak^al-al<=ae)
if am!=0{an=0
}else{an=o
}
ao=base.I32_extend16_s(aj-a)
ap=base.I32_extend16_s(af-a)
d=an+(ao-ap)*3
switch l6-10{case 0:aq= -512
if d<=aq{p=aq
}else{p=d
}
if 511<=p{ar=511
}else{ar=p
}
s=ar
default:au= -128
if d<=au{r=au
}else{r=d
}
if 127<=r{av=127
}else{av=r
}
s=av
case 2:as= -2048
if d<=as{q=as
}else{q=d
}
if 2047<=q{at=2047
}else{at=q
}
s=at
}
aw=s&l0
e=aw+4
switch l6-10{case 0:ax= -512
if e<=ax{t=ax
}else{t=e
}
if 511<=t{ay=511
}else{ay=t
}
w=ay
default:aB= -128
if e<=aB{v=aB
}else{v=e
}
if 127<=v{aC=127
}else{aC=v
}
w=aC
case 2:az= -2048
if e<=az{u=az
}else{u=e
}
if 2047<=u{aA=2047
}else{aA=u
}
w=aA
}
f=aw+3
switch l6-10{case 0:aD= -512
if f<=aD{x=aD
}else{x=f
}
if 511<=x{aE=511
}else{aE=x
}
A=aE
default:aH= -128
if f<=aH{z=aH
}else{z=f
}
if 127<=z{aI=127
}else{aI=z
}
A=aI
case 2:aF= -2048
if f<=aF{y=aF
}else{y=f
}
if 2047<=y{aG=2047
}else{aG=y
}
A=aG
}
aJ=w>>3
g=ao-aJ
switch l6-10{case 0:aK= -512
if g<=aK{B=aK
}else{B=g
}
if 511<=B{aL=511
}else{aL=B
}
E=aL
default:aO= -128
if g<=aO{D=aO
}else{D=g
}
if 127<=D{aP=127
}else{aP=D
}
E=aP
case 2:aM= -2048
if g<=aM{C=aM
}else{C=g
}
if 2047<=C{aN=2047
}else{aN=C
}
E=aN
}
a9=int32(int64(E)+int64(a))
*(*uint16)(unsafe.Add(b,uint32(l4)))=uint16(a9)
h=A>>3+ap
switch l6-10{case 0:aQ= -512
if h<=aQ{F=aQ
}else{F=h
}
if 511<=F{aR=511
}else{aR=F
}
I=aR
default:aU= -128
if h<=aU{H=aU
}else{H=h
}
if 127<=H{aV=127
}else{aV=H
}
I=aV
case 2:aS= -2048
if h<=aS{G=aS
}else{G=h
}
if 2047<=G{aT=2047
}else{aT=G
}
I=aT
}
ba=int32(int64(I)+int64(a))
*(*uint16)(unsafe.Add(b,uint32(l3)))=uint16(ba)
aW=1
if am!=0{J=(aJ+aW)>>(uint(aW)%32)
}else{J=0
}
i=X-J
switch l6-10{case 0:aX= -512
if i<=aX{K=aX
}else{K=i
}
if 511<=K{aY=511
}else{aY=K
}
O=aY
default:a1= -128
if i<=a1{N=a1
}else{N=i
}
if 127<=N{a2=127
}else{a2=N
}
O=a2
case 2:aZ= -2048
if i<=aZ{L=aZ
}else{L=i
}
if 2047<=L{a0=2047
}else{a0=L
}
O=a0
}
bb=int32(int64(O)+int64(a))
*(*uint16)(unsafe.Add(b,uint32(l5)))=uint16(bb)
j=J+V
switch l6-10{case 0:a3= -512
if j<=a3{P=a3
}else{P=j
}
if 511<=P{a4=511
}else{a4=P
}
S=a4
default:a7= -128
if j<=a7{R=a7
}else{R=j
}
if 127<=R{a8=127
}else{a8=R
}
S=a8
case 2:a5= -2048
if j<=a5{Q=a5
}else{Q=j
}
if 2047<=Q{a6=2047
}else{a6=Q
}
S=a6
}
bc=int32(int64(S)+int64(a))
*(*uint16)(unsafe.Add(b,uint32(l2)))=uint16(bc)
return
}
func Fn26881(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,aa,bv,bw,bx,by,ab,bz,bA,bB,bC,bD,bE,bF,ac,dr int32
var b,ad,i,ae,af,bG,bH,bI,v,ag,ah,ai,aj,ak,al,bJ int32
var ds,f,dt,bK,bL,am,bM,du,dv,bN,dw,bO,dx,bP,dy,bQ int32
var dz,bR,dA,p,bS,an,w,ao,ap,bT,bU,bV,bW,x,q,aq int32
var ar,as,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,at,y,au int32
var av,aw,z,j,ax,A,B,dB,b8,b9,ca,dC,C,ay,cb,D int32
var az,aA,aB,dD,cc,cd,ce,aC,dE,aD,dF,c,aE,k,aF,aG int32
var cf,cg,ch,E,aH,aI,aJ,aK,aL,aM,ci,dG,g,dH,cj,ck int32
var aN,cl,dI,dJ,cm,dK,cn,dL,co,dM,cp,dN,cq,dO,r,cr int32
var aO,F,aP,aQ,cs,ct,cu,cv,G,s,aR,aS,aT,cw,cx,cy int32
var cz,cA,cB,cC,cD,cE,cF,cG,aU,H,aV,aW,aX,I,l,aY int32
var J,K,dP,cH,cI,cJ,dQ,L,aZ,cK,N,a0,a1,a2,dR,cL int32
var cM,cN,a3,dS,cO,cP,cQ,cR,a4,dT,d,a5,n,a6,a7,cS int32
var cT,cU,O,a8,a9,ba,bb,bc,bd,cV,dU,h,dV,cW,cX,be int32
var cY,dW,dX,cZ,dY,c0,dZ,c1,d0,c2,d1,c3,d2,t,c4,bf int32
var P,bg,bh,c5,c6,c7,c8,Q,u,bi,bj,bk,c9,da,db,dc int32
var dd,de,df,dg,dh,di,dj,bl,R,bm,bn,bo,S,o,bp,T int32
var U,d3,dk,dl,dm,d4,V,bq,dn,W,br,bs,bt,d5,do,dp int32
var dq,bu,d6 int32
var X,Y,Z int64
_,_,_=dB,dP,d3
e=l1
aa=0
for{if aa<l3-1{bv=int32(*_u8(a,uint32(e)))
bw=2304
bx=int32(*_u8(a,uint32(e+1)))
by=4
ab=2
bz=int32(*_u8(a,uint32(e+ab)))
bA=int32(*_u8(a,uint32(e+3)))
bB=bx<<(uint(ab)%32)
bC=6
bD=bv<<(uint(bC)%32)
bE=bA<<(uint(ab)%32)
bF=bz<<(uint(bC)%32)
ac=0
dr=m.G0
b=dr-512
m.G0=b
X=0
*_i64(a,uint32(b)+504)=X
*_i64(a,uint32(b)+496)=X
*_i64(a,uint32(b)+488)=X
*_i64(a,uint32(b)+480)=X
base.MemoryFill(m,b,ac,int32(480))
ad=l0+bv*bw+bx<<(uint(by)%32)
i=ac
ae=268
af=ac
for{if i!=8{bG=i<<1& -4
bH=i<<2
bI=b+120+bH
v=0
ag=bG+420
ah=312-bG
ai=360
aj=ae
ak=af
al=ad
for{if v!=8{bJ=b+ak
ds=int32(*_u16(a,uint32(al)))
f=int32(uint32(ds)>>(uint(l4)%32))-128
dt= *_i32(a,uint32(bJ))
*_i32(a,uint32(bJ))=f+dt
bK=1
bL=int32(uint32(v)>>(uint(bK)%32))
am=2
bM=bH+(b+60)+bL<<(uint(am)%32)
du= *_i32(a,uint32(bM))
*_i32(a,uint32(bM))=du+f
dv= *_i32(a,uint32(bI))
*_i32(a,uint32(bI))=dv+f
bN=b+180+(i+3-bL)<<(uint(am)%32)
dw= *_i32(a,uint32(bN))
*_i32(a,uint32(bN))=dw+f
bO=b+aj
dx= *_i32(a,uint32(bO))
*_i32(a,uint32(bO))=dx+f
bP=b+ah
dy= *_i32(a,uint32(bP))
*_i32(a,uint32(bP))=dy+f
bQ=b+ai
dz= *_i32(a,uint32(bQ))
*_i32(a,uint32(bQ))=dz+f
bR=b+ag
dA= *_i32(a,uint32(bR))
*_i32(a,uint32(bR))=dA+f
p=4
v=v+bK
ag=ag+p
ah=ah+p
ai=ai+p
aj=aj-p
ak=ak+p
al=al+am
continue
}
break
break
}
bS=4
ad=ad+288
i=i+1
ae=ae+bS
af=af+bS
continue
}
break
break
}
an=0
w=an
ao=an
ap=an
for{if w!=32{bT=w+b
bU= *_i32(a,uint32(bT+360))
bV= *_i32(a,uint32(bT+120))
w=w+4
ao=ao+bU*bU
ap=ap+bV*bV
continue
}
break
break
}
bW=105
*_i32(a,uint32(b)+504)=ao*bW
*_i32(a,uint32(b)+488)=ap*bW
x=0
q=x
aq=x
ar=x
as=x
for{if q!=28{bX=b+aq
bY= *_i32(a,uint32(bX+296))
bZ=q+b
b0= *_i32(a,uint32(bZ+240))
b1= *_i32(a,uint32(q)+uint32(_consts[156]))
b2= *_i32(a,uint32(bX+56))
b3= *_i32(a,uint32(bZ))
b4=4
q=q+b4
aq=aq-b4
ar=(bY*bY+b0*b0)*b1+ar
as=(b2*b2+b3*b3)*b1+as
continue
}
break
break
}
b5= *_i32(a,uint32(b)+28)
b6=105
*_i32(a,uint32(b)+480)=b5*b5*b6+as
b7= *_i32(a,uint32(b)+268)
*_i32(a,uint32(b)+496)=b7*b7*b6+ar
at=b+72
y=1
au=b+100
av=b+60
for{if 8<=uint32(y){break
}
ca=b+480+y<<2
dC= *_i32(a,uint32(ca))
C=0
ay=dC
for{if C!=20{cb= *_i32(a,uint32(C+at))
C=C+4
ay=ay+cb*cb
continue
}
break
break
}
D=8
az=au
aA=av
aB=ay*105
for{if D!=32{dD= *_i32(a,uint32(D)+uint32(_consts[157]))
cc= *_i32(a,uint32(az))
cd= *_i32(a,uint32(aA))
ce=4
D=D+8
az=az-ce
aA=aA+ce
aB=dD*(cc*cc+cd*cd)+aB
continue
}
break
break
}
*_i32(a,uint32(ca))=aB
aC=120
at=at+aC
y=y+2
au=au+aC
av=av+aC
continue
break
}
aw=0
z=aw
j=aw
ax=b+480
A=aw
for{if z==8{break
}
B= *_i32(a,uint32(ax))
dB=base.B2i32(j<B)
if j<B{b8=z
}else{b8=A
}
if j<B{b9=B
}else{b9=j
}
z=z+1
j=b9
ax=ax+4
A=b8
continue
break
}
dE= *_i32(a,uint32(b+480+(A^4)<<2))
*_i32(a,uint32(bB+(l2+bD)))=(j-dE)>>10
m.G0=b+512
*_i32(a,uint32(l5+bD+bB))=A
aD=0
dF=m.G0
c=dF-512
m.G0=c
Y=0
*_i64(a,uint32(c)+504)=Y
*_i64(a,uint32(c)+496)=Y
*_i64(a,uint32(c)+488)=Y
*_i64(a,uint32(c)+480)=Y
base.MemoryFill(m,c,aD,int32(480))
aE=l0+bz*bw+bA<<(uint(by)%32)
k=aD
aF=268
aG=aD
for{if k!=8{cf=k<<1& -4
cg=k<<2
ch=c+120+cg
E=0
aH=cf+420
aI=312-cf
aJ=360
aK=aF
aL=aG
aM=aE
for{if E!=8{ci=c+aL
dG=int32(*_u16(a,uint32(aM)))
g=int32(uint32(dG)>>(uint(l4)%32))-128
dH= *_i32(a,uint32(ci))
*_i32(a,uint32(ci))=g+dH
cj=1
ck=int32(uint32(E)>>(uint(cj)%32))
aN=2
cl=cg+(c+60)+ck<<(uint(aN)%32)
dI= *_i32(a,uint32(cl))
*_i32(a,uint32(cl))=dI+g
dJ= *_i32(a,uint32(ch))
*_i32(a,uint32(ch))=dJ+g
cm=c+180+(k+3-ck)<<(uint(aN)%32)
dK= *_i32(a,uint32(cm))
*_i32(a,uint32(cm))=dK+g
cn=c+aK
dL= *_i32(a,uint32(cn))
*_i32(a,uint32(cn))=dL+g
co=c+aI
dM= *_i32(a,uint32(co))
*_i32(a,uint32(co))=dM+g
cp=c+aJ
dN= *_i32(a,uint32(cp))
*_i32(a,uint32(cp))=dN+g
cq=c+aH
dO= *_i32(a,uint32(cq))
*_i32(a,uint32(cq))=dO+g
r=4
E=E+cj
aH=aH+r
aI=aI+r
aJ=aJ+r
aK=aK-r
aL=aL+r
aM=aM+aN
continue
}
break
break
}
cr=4
aE=aE+288
k=k+1
aF=aF+cr
aG=aG+cr
continue
}
break
break
}
aO=0
F=aO
aP=aO
aQ=aO
for{if F!=32{cs=F+c
ct= *_i32(a,uint32(cs+360))
cu= *_i32(a,uint32(cs+120))
F=F+4
aP=aP+ct*ct
aQ=aQ+cu*cu
continue
}
break
break
}
cv=105
*_i32(a,uint32(c)+504)=aP*cv
*_i32(a,uint32(c)+488)=aQ*cv
G=0
s=G
aR=G
aS=G
aT=G
for{if s!=28{cw=c+aR
cx= *_i32(a,uint32(cw+296))
cy=s+c
cz= *_i32(a,uint32(cy+240))
cA= *_i32(a,uint32(s)+uint32(_consts[156]))
cB= *_i32(a,uint32(cw+56))
cC= *_i32(a,uint32(cy))
cD=4
s=s+cD
aR=aR-cD
aS=(cx*cx+cz*cz)*cA+aS
aT=(cB*cB+cC*cC)*cA+aT
continue
}
break
break
}
cE= *_i32(a,uint32(c)+28)
cF=105
*_i32(a,uint32(c)+480)=cE*cE*cF+aT
cG= *_i32(a,uint32(c)+268)
*_i32(a,uint32(c)+496)=cG*cG*cF+aS
aU=c+72
H=1
aV=c+100
aW=c+60
for{if 8<=uint32(H){break
}
cJ=c+480+H<<2
dQ= *_i32(a,uint32(cJ))
L=0
aZ=dQ
for{if L!=20{cK= *_i32(a,uint32(L+aU))
L=L+4
aZ=aZ+cK*cK
continue
}
break
break
}
N=8
a0=aV
a1=aW
a2=aZ*105
for{if N!=32{dR= *_i32(a,uint32(N)+uint32(_consts[157]))
cL= *_i32(a,uint32(a0))
cM= *_i32(a,uint32(a1))
cN=4
N=N+8
a0=a0-cN
a1=a1+cN
a2=dR*(cL*cL+cM*cM)+a2
continue
}
break
break
}
*_i32(a,uint32(cJ))=a2
a3=120
aU=aU+a3
H=H+2
aV=aV+a3
aW=aW+a3
continue
break
}
aX=0
I=aX
l=aX
aY=c+480
J=aX
for{if I==8{break
}
K= *_i32(a,uint32(aY))
dP=base.B2i32(l<K)
if l<K{cH=I
}else{cH=J
}
if l<K{cI=K
}else{cI=l
}
I=I+1
l=cI
aY=aY+4
J=cH
continue
break
}
dS= *_i32(a,uint32(c+480+(J^4)<<2))
*_i32(a,uint32(bE+(l2+bF)))=(l-dS)>>10
m.G0=c+512
*_i32(a,uint32(l5+bF+bE))=J
e=e+4
aa=aa+2
continue
}
break
break
}
if l3&1!=0{cO=int32(*_u8(a,uint32(e)))
cP=cO<<6
cQ=int32(*_u8(a,uint32(e+1)))
cR=cQ<<2
a4=0
dT=m.G0
d=dT-512
m.G0=d
Z=0
*_i64(a,uint32(d)+504)=Z
*_i64(a,uint32(d)+496)=Z
*_i64(a,uint32(d)+488)=Z
*_i64(a,uint32(d)+480)=Z
base.MemoryFill(m,d,a4,int32(480))
a5=l0+cO*2304+cQ<<4
n=a4
a6=268
a7=a4
for{if n!=8{cS=n<<1& -4
cT=n<<2
cU=d+120+cT
O=0
a8=cS+420
a9=312-cS
ba=360
bb=a6
bc=a7
bd=a5
for{if O!=8{cV=d+bc
dU=int32(*_u16(a,uint32(bd)))
h=int32(uint32(dU)>>(uint(l4)%32))-128
dV= *_i32(a,uint32(cV))
*_i32(a,uint32(cV))=h+dV
cW=1
cX=int32(uint32(O)>>(uint(cW)%32))
be=2
cY=cT+(d+60)+cX<<(uint(be)%32)
dW= *_i32(a,uint32(cY))
*_i32(a,uint32(cY))=dW+h
dX= *_i32(a,uint32(cU))
*_i32(a,uint32(cU))=dX+h
cZ=d+180+(n+3-cX)<<(uint(be)%32)
dY= *_i32(a,uint32(cZ))
*_i32(a,uint32(cZ))=dY+h
c0=d+bb
dZ= *_i32(a,uint32(c0))
*_i32(a,uint32(c0))=dZ+h
c1=d+a9
d0= *_i32(a,uint32(c1))
*_i32(a,uint32(c1))=d0+h
c2=d+ba
d1= *_i32(a,uint32(c2))
*_i32(a,uint32(c2))=d1+h
c3=d+a8
d2= *_i32(a,uint32(c3))
*_i32(a,uint32(c3))=d2+h
t=4
O=O+cW
a8=a8+t
a9=a9+t
ba=ba+t
bb=bb-t
bc=bc+t
bd=bd+be
continue
}
break
break
}
c4=4
a5=a5+288
n=n+1
a6=a6+c4
a7=a7+c4
continue
}
break
break
}
bf=0
P=bf
bg=bf
bh=bf
for{if P!=32{c5=P+d
c6= *_i32(a,uint32(c5+360))
c7= *_i32(a,uint32(c5+120))
P=P+4
bg=bg+c6*c6
bh=bh+c7*c7
continue
}
break
break
}
c8=105
*_i32(a,uint32(d)+504)=bg*c8
*_i32(a,uint32(d)+488)=bh*c8
Q=0
u=Q
bi=Q
bj=Q
bk=Q
for{if u!=28{c9=d+bi
da= *_i32(a,uint32(c9+296))
db=u+d
dc= *_i32(a,uint32(db+240))
dd= *_i32(a,uint32(u)+uint32(_consts[156]))
de= *_i32(a,uint32(c9+56))
df= *_i32(a,uint32(db))
dg=4
u=u+dg
bi=bi-dg
bj=(da*da+dc*dc)*dd+bj
bk=(de*de+df*df)*dd+bk
continue
}
break
break
}
dh= *_i32(a,uint32(d)+28)
di=105
*_i32(a,uint32(d)+480)=dh*dh*di+bk
dj= *_i32(a,uint32(d)+268)
*_i32(a,uint32(d)+496)=dj*dj*di+bj
bl=d+72
R=1
bm=d+100
bn=d+60
for{if 8<=uint32(R){break
}
dm=d+480+R<<2
d4= *_i32(a,uint32(dm))
V=0
bq=d4
for{if V!=20{dn= *_i32(a,uint32(V+bl))
V=V+4
bq=bq+dn*dn
continue
}
break
break
}
W=8
br=bm
bs=bn
bt=bq*105
for{if W!=32{d5= *_i32(a,uint32(W)+uint32(_consts[157]))
do= *_i32(a,uint32(br))
dp= *_i32(a,uint32(bs))
dq=4
W=W+8
br=br-dq
bs=bs+dq
bt=d5*(do*do+dp*dp)+bt
continue
}
break
break
}
*_i32(a,uint32(dm))=bt
bu=120
bl=bl+bu
R=R+2
bm=bm+bu
bn=bn+bu
continue
break
}
bo=0
S=bo
o=bo
bp=d+480
T=bo
for{if S==8{break
}
U= *_i32(a,uint32(bp))
d3=base.B2i32(o<U)
if o<U{dk=S
}else{dk=T
}
if o<U{dl=U
}else{dl=o
}
S=S+1
o=dl
bp=bp+4
T=dk
continue
break
}
d6= *_i32(a,uint32(d+480+(T^4)<<2))
*_i32(a,uint32(l2+cP+cR))=(o-d6)>>10
m.G0=d+512
*_i32(a,uint32(l5+cP+cR))=T
}else{}
return
}
func Fn26913(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var p,g,q,r,s,t,d,a,u,e,h,v,i,D,w,E int32
var F,j,G,H,I,J,k,f,b,x,l,y,z,n,c,A int32
var o,B,C int32
p=0
g=1
q=l1+l2-g
r=l1<<(uint(g)%32)
s=r-g
t=s&65535
d=p
a=p
e:u=3
if d!=0{goto f
}
e=u
g:if t<=int32(int64(u<<(uint(e)%32))+int64(a)){goto h
}
G=Fn26909(m,l0)
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto i
}
I=Fn26910(m,l0,e)
J=m.ExcPending
if J!=0{goto a
}
k=I+a
j:f=q&65535
if uint32(f<<1)<=uint32(t){goto k
}
y=r-2
z=65535
n=(y-q)&z
c=k&z
if uint32(n<<1)<uint32(c){o=c
goto b
}
if c&1==0{goto l
}
A=1
o=n-int32(uint32(c+A)>>(uint(A)%32))
b:B=y-o&65535
m:return base.I32_extend16_s(B-l1+1)
i:C=1
d=d+C
a=int32(int64(C<<(uint(e)%32))+int64(a))
goto e
f:e=d+2
goto g
h:h=(s-a)&65535
if uint32(h)<2{j=0
goto c
}
v=base.I32_clz(h)^31
i=Fn26910(m,l0,v)
D=m.ExcPending
if D!=0{goto a
}
w=int32(2)<<(uint(v)%32)-h
if i<w{j=i
goto c
}
E=Fn26909(m,l0)
F=m.ExcPending
if F!=0{goto a
}
j=E+(i<<1-w)
c:k=j+a
goto j
a:return 0
k:b=k&65535
if uint32(f<<1)<uint32(b){l=b
goto d
}
if b&1==0{goto n
}
x=1
l=f-int32(uint32(b+x)>>(uint(x)%32))
d:B=l&65535
goto m
n:l=int32(uint32(b)>>1)+f
goto d
l:o=int32(uint32(c)>>1)+n
goto b
}
func Fn27516(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var an,A,aW,ao,ap,aX,B,h,i,b,j,C,D,E,F,aq int32
var ar,as,G,aY,H,aZ,at,au,a0,av,k,l,c,n,I,J int32
var K,L,aw,ax,ay,N,a1,O,a2,az,aA,a3,aB,o,p,d int32
var q,P,Q,R,S,aC,aD,aE,T,a4,U,a5,aF,aG,a6,V int32
var r,s,e,t,W,X,Y,Z,aH,aI,aJ,aa,a7,ab,a8,aK int32
var aL,a9,aM,u,v,f,w,ac,ad,ae,af,aN,aO,aP,ag,ba int32
var ah,bb,aQ,aR,bc,aS,x,y,g,z,ai,aj,ak,al,aT,aU int32
var aV,am,bd int32
var be,bf,bg,bh int64
an=base.B2i32(l0!=7)
if an==0{goto g
}
h:H=32
aZ=int32(*_u16(a,uint32(l2)+2))
at=23
au=65535
a0=int32(*_u16(a,uint32(l1)+2))
av=0
k=Fn27485(m,H,(aZ+at)&au,(a0+at)&au)
a=m.M
l=av
c=av
i:if l!=0{goto j
}
n=2
k:if H<=int32(int64(c)+int64(int32(3)<<(uint(n)%32))){goto l
}
ay=1
N=int32(int64(ay<<(uint(n)%32))+int64(c))
a1=base.B2i32(N<=k)
Fn27487(m,l3,a1)
a=m.M
if N<=k{l=l+ay
c=N
goto i
}
Fn27486(m,l3,k-c,n)
a=m.M
a:O=64
a2=int32(*_u16(a,uint32(l2)+4))
az=17
aA=65535
a3=int32(*_u16(a,uint32(l1)+4))
aB=0
o=Fn27485(m,O,(a2+az)&aA,(a3+az)&aA)
a=m.M
p=aB
d=aB
m:if p!=0{goto n
}
q=3
o:if O<=int32(int64(d)+int64(int32(3)<<(uint(q)%32))){goto p
}
aE=1
T=int32(int64(aE<<(uint(q)%32))+int64(d))
a4=base.B2i32(T<=o)
Fn27487(m,l3,a4)
a=m.M
if T<=o{p=p+aE
d=T
goto m
}
Fn27486(m,l3,o-d,q)
a=m.M
b:if an==0{goto q
}
r:ab=32
a8=int32(*_u16(a,uint32(l2)+18))
aK=23
aL=65535
a9=int32(*_u16(a,uint32(l1)+18))
aM=0
u=Fn27485(m,ab,(a8+aK)&aL,(a9+aK)&aL)
a=m.M
v=aM
f=aM
s:if v!=0{goto t
}
w=2
u:if ab<=int32(int64(f)+int64(int32(3)<<(uint(w)%32))){goto v
}
aP=1
ag=int32(int64(aP<<(uint(w)%32))+int64(f))
ba=base.B2i32(ag<=u)
Fn27487(m,l3,ba)
a=m.M
if ag<=u{v=v+aP
f=ag
goto s
}
Fn27486(m,l3,u-f,w)
a=m.M
c:ah=64
bb=int32(*_u16(a,uint32(l2)+20))
aQ=17
aR=65535
bc=int32(*_u16(a,uint32(l1)+20))
aS=0
x=Fn27485(m,ah,(bb+aQ)&aR,(bc+aQ)&aR)
a=m.M
y=aS
g=aS
w:if y!=0{goto x
}
z=3
y:if ah<=int32(int64(g)+int64(int32(3)<<(uint(z)%32))){goto z
}
aV=1
am=int32(int64(aV<<(uint(z)%32))+int64(g))
bd=base.B2i32(am<=x)
Fn27487(m,l3,bd)
a=m.M
if am<=x{y=y+aV
g=am
goto w
}
Fn27486(m,l3,x-g,z)
a=m.M
d:be= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l2)+24)=be
bf= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l2)+16)=bf
bg= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l2)+8)=bg
bh= *_i64(a,uint32(l1))
*_i64(a,uint32(l2))=bh
return
g:A=16
aW=int32(*_u16(a,uint32(l2)))
ao=5
ap=65535
aX=int32(*_u16(a,uint32(l1)))
B=0
h=Fn27485(m,A,(aW+ao)&ap,(aX+ao)&ap)
a=m.M
i=B
b=B
A:if i!=0{goto B
}
j=1
C:if A<=int32(int64(b)+int64(int32(3)<<(uint(j)%32))){goto D
}
as=1
G=int32(int64(as<<(uint(j)%32))+int64(b))
aY=base.B2i32(G<=h)
Fn27487(m,l3,aY)
a=m.M
if G<=h{i=i+as
b=G
goto A
}
Fn27486(m,l3,h-b,j)
a=m.M
e:goto h
B:j=i+B
goto C
D:C=(A-b)&65535
if uint32(C)<2{goto e
}
D=(h-b)&65535
E=base.I32_clz(C)^31
F=int32(2)<<(uint(E)%32)-C
if!(D<F){aq=D-F
ar=1
Fn27486(m,l3,int32(uint32(aq)>>(uint(ar)%32))+F,E)
a=m.M
Fn27487(m,l3,aq&ar)
a=m.M
goto e
}
Fn27486(m,l3,D,E)
a=m.M
goto e
j:n=l+1
goto k
l:I=(H-c)&65535
if uint32(I)<2{goto a
}
J=(k-c)&65535
K=base.I32_clz(I)^31
L=int32(2)<<(uint(K)%32)-I
if!(J<L){aw=J-L
ax=1
Fn27486(m,l3,int32(uint32(aw)>>(uint(ax)%32))+L,K)
a=m.M
Fn27487(m,l3,aw&ax)
a=m.M
goto a
}
Fn27486(m,l3,J,K)
a=m.M
goto a
n:q=p+2
goto o
p:P=(O-d)&65535
if uint32(P)<2{goto b
}
Q=(o-d)&65535
R=base.I32_clz(P)^31
S=int32(2)<<(uint(R)%32)-P
if!(Q<S){aC=Q-S
aD=1
Fn27486(m,l3,int32(uint32(aC)>>(uint(aD)%32))+S,R)
a=m.M
Fn27487(m,l3,aC&aD)
a=m.M
goto b
}
Fn27486(m,l3,Q,R)
a=m.M
goto b
q:U=16
a5=int32(*_u16(a,uint32(l2)+16))
aF=5
aG=65535
a6=int32(*_u16(a,uint32(l1)+16))
V=0
r=Fn27485(m,U,(a5+aF)&aG,(a6+aF)&aG)
a=m.M
s=V
e=V
E:if s!=0{goto F
}
t=1
G:if U<=int32(int64(e)+int64(int32(3)<<(uint(t)%32))){goto H
}
aJ=1
aa=int32(int64(aJ<<(uint(t)%32))+int64(e))
a7=base.B2i32(aa<=r)
Fn27487(m,l3,a7)
a=m.M
if aa<=r{s=s+aJ
e=aa
goto E
}
Fn27486(m,l3,r-e,t)
a=m.M
f:goto r
F:t=s+V
goto G
H:W=(U-e)&65535
if uint32(W)<2{goto f
}
X=(r-e)&65535
Y=base.I32_clz(W)^31
Z=int32(2)<<(uint(Y)%32)-W
if!(X<Z){aH=X-Z
aI=1
Fn27486(m,l3,int32(uint32(aH)>>(uint(aI)%32))+Z,Y)
a=m.M
Fn27487(m,l3,aH&aI)
a=m.M
goto f
}
Fn27486(m,l3,X,Y)
a=m.M
goto f
t:w=v+1
goto u
v:ac=(ab-f)&65535
if uint32(ac)<2{goto c
}
ad=(u-f)&65535
ae=base.I32_clz(ac)^31
af=int32(2)<<(uint(ae)%32)-ac
if!(ad<af){aN=ad-af
aO=1
Fn27486(m,l3,int32(uint32(aN)>>(uint(aO)%32))+af,ae)
a=m.M
Fn27487(m,l3,aN&aO)
a=m.M
goto c
}
Fn27486(m,l3,ad,ae)
a=m.M
goto c
x:z=y+2
goto y
z:ai=(ah-g)&65535
if uint32(ai)<2{goto d
}
aj=(x-g)&65535
ak=base.I32_clz(ai)^31
al=int32(2)<<(uint(ak)%32)-ai
if!(aj<al){aT=aj-al
aU=1
Fn27486(m,l3,int32(uint32(aT)>>(uint(aU)%32))+al,ak)
a=m.M
Fn27487(m,l3,aT&aU)
a=m.M
goto d
}
Fn27486(m,l3,aj,ak)
a=m.M
goto d
}
func Fn29270(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,b,D,E,F,G,H,f,d,I,J,e,g,h,K,i int32
var L,j,k,l,N,O,P,n,o,p,q,r,s,t,u,v int32
var w,x,y,z,A,B,c int32
C=m.G0
b=C-16
m.G0=b
D= *_i32(a,uint32(l1)+28)
E= *_i32(a,uint32(l1)+12)
F=int32(*_u8(a,uint32(l1)+8))
G=int32(*_u16(a,uint32(l0)))
H=int32(*_u16(a,uint32(l1)+4))
f=3
d=(G-H)<<(uint(f)%32)
*_u16(a,uint32(b)+12)=uint16(d)
I=int32(*_u16(a,uint32(l0)+2))
J=int32(*_u16(a,uint32(l1)+6))
e=(I-J)<<(uint(f)%32)
*_u16(a,uint32(b)+14)=uint16(e)
switch F{case 0:g=b+12
h=l1+16
K= *_i32(a,uint32(h))
i=int32(*_i16(a,uint32(g)))
L= *_i32(a,uint32(K+i<<2))
if i!=0{j=8
}else{j=0
}
k=int32(*_i16(a,uint32(g)+2))
l=2
N= *_i32(a,uint32(E+j+base.B2i32(k!=0)<<(uint(l)%32)))
O= *_i32(a,uint32(h)+4)
P= *_i32(a,uint32(O+k<<(uint(l)%32)))
c=int32(uint32((L+N+P)*D+256)>>9)
case 1:n=base.I32_extend16_s(e)
o=31
p=n>>(uint(o)%32)
q=base.I32_extend16_s(d)
r=q>>(uint(o)%32)
c=(n^p-p+(q^r-r))<<2
case 2:s=base.I32_extend16_s(e)
t=31
u=s>>(uint(t)%32)
v=base.I32_extend16_s(d)
w=v>>(uint(t)%32)
c=int32(uint32((s^u-u+(v^w-w))*15)>>3)
case 3:x=base.I32_extend16_s(e)
y=31
z=x>>(uint(y)%32)
A=base.I32_extend16_s(d)
B=A>>(uint(y)%32)
c=x^z-z+(A^B-B)
default:c=0
}
m.G0=b+16
return c
}
func Fn29334(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aI,c,U,d,aJ,x,aK,y,aL,V,aM,aN,aO,aP,W,X int32
var Y,Z,aa,l,aQ,aR,ab,z,ac,aS,A,g,B,ad,aT,C int32
var ae,af,ag,D,ah,n,o,ai,b,h,e,E,aj,p,q,aU int32
var ak,aV,al,F,am,an,ao,i,G,ap,r,aq,H,s,I,ar int32
var as,aW,j,at,J,t,au,u,K,L,av,aw,aX,N,O,P int32
var ax,Q,aY,v,k,ay,R,az,S,aZ,a0,a1,a2,aA,aB,aC int32
var aD,aE,aF,a3,aG,w,a4,f,aH,a5,a6,T int32
aI=m.G0
c=aI-32
m.G0=c
U=int32(*_u8(a,uint32(l2)+3))
d=int32(*_u8(a,uint32(l2)+131))
aJ=int32(*_u8(a,uint32(l0)+uint32(_consts[158])))
x=int32(*_u8(a,uint32(l2)))
if base.B2i32(x&253!=13)&base.B2i32(2<uint32(x))&(base.B2i32(aJ!=0)&base.B2i32(x&254!=14))==0{f=l4
goto a
}
if U!=0{f=l4
goto a
}
aK=int32(*_u8(a,uint32(l2)+130))
y=0
aL= *_i32(a,uint32(l1+base.B2i32(aK!=y)<<3+base.B2i32(d!=y)<<2)+uint32(_consts[159]))
V=aL+l4
if d==y{f=V
goto a
}
aM=int32(*_u8(a,uint32(l3)+uint32(_consts[160])))
aN= *_i32(a,uint32(l1+aM*28+d<<2)+uint32(_consts[161]))
aO= *_i32(a,uint32(l1)+1688)
aP=int32(*_u8(a,uint32(aO)))
if d==0{goto e
}
W=32-base.I32_clz(d)
X=W<<9
if aP<int32(1)<<(uint(W)%32)-d{goto f
}
Y=X
g:Z=Y
h:aa=l2+82
l=0
aQ= *_i32(a,uint32(l1)+uint32(_consts[162]))
if(l-aQ)&504==l{goto i
}
ab= *_i32(a,uint32(l1)+uint32(_consts[163]))
z= *_i32(a,uint32(l1)+uint32(_consts[164]))
if z!=0{goto j
}
ac=ab
k:A=l
g=ac
B=0
l:ad=0
if g!=0{goto m
}
C=l
n:if B|C==0{Q=ad
goto b
}
ae=82
af=8
ag=ad
D=af
ah=B
n=C
o=af
o:ai=1
b=ag
h=D
e=ah
E=A+ae+D<<(uint(ai)%32)
p:if n!=0{goto q
}
aj=0
r:if aj==0{goto s
}
p=int32(*_u16(a,uint32(g+ae+o<<(uint(ai)%32))))
q=int32(*_u16(a,uint32(E)))
if uint32(p)<uint32(q){goto t
}
if 0<b{goto u
}
v:al=1
*_u16(a,uint32(c+b<<(uint(al)%32)))=uint16(q)
F=b+al
w:am=1
an=e-am
ao=h+am
if q!=p{b=F
h=ao
e=an
E=E+2
goto p
}
N=F
O=ao
P=an
c:ax=1
ag=N
D=O
ah=P
n=n-ax
o=o+ax
goto o
a:if uint32(l3)<3{T=f
goto d
}
aH=int32(*_u8(a,uint32(U)+uint32(_consts[165])))
if uint32((aH-9)&255)<248{T=f
goto d
}
a5=int32(*_i8(a,uint32(l2)+77))
a6= *_i32(a,uint32(l1+aH*28+a5<<2)+uint32(_consts[166]))
T=a6+f
d:m.G0=c+32
return T
e:Z=0
goto h
f:Y=X-512
goto g
x:aY= *_i32(a,uint32(l0)+uint32(_consts[167]))
v= *_i32(a,uint32(aY)+72)
k=m.G0
ay= -64
R=k+ay
m.G0=R
az=k+ -32
S=int32(*_u8(a,uint32(aa)+49))
aZ=Fn29319(m,c,Q,l2+98,S,k+-48,az)
a=m.M
a0=Fn29322(m,az,aZ,v,0)
a=m.M
a1=Fn29320(m,aa,v,k+-52,k+-56)
a=m.M
a2= *_i32(a,uint32(R)+12)
m.G0=R-ay
aA=1
aB=v-a2+(a1+aA)*(S-aA)+2
aC=v*S
if aB<aC{goto y
}
aD=aC
z:aE=1
aF=0
a3=m.G0
aG=32
w=a3-aG
m.G0=w
Fn29698(m,l1,aE,l3,w)
a=m.M
a4=Fn29699(m,w,aF,aE,aF)
a=m.M
m.G0=w+aG
f=aN+V+Z+((a0+Q+aD)<<9+512)+a4
goto a
j:aS=int32(*_u8(a,uint32(z+1)+130))
A=z
g=ab
B=aS
goto l
i:aR= *_i32(a,uint32(l1)+uint32(_consts[163]))
ac=aR
goto k
m:aT=int32(*_u8(a,uint32(g+1)+130))
C=aT
goto n
b:goto x
s:i=b
G=h
ap=e
A:r=1
aq=c+i<<(uint(r)%32)
H=A+82+G<<(uint(r)%32)
s=ap-r
I=G+r
B:if s+1<=0{goto C
}
ar=int32(*_u16(a,uint32(H)))
if 0<i{goto D
}
E: *_u16(a,uint32(aq))=uint16(ar)
i=i+1
G=I
ap=s
goto A
q:aj=e
goto r
t:if 0<b{goto F
}
G:ak=1
*_u16(a,uint32(c+b<<(uint(ak)%32)))=uint16(p)
N=b+ak
O=h
P=e
goto c
F:aU=int32(*_u16(a,uint32(c+b<<1-2)))
if p==aU{N=b
O=h
P=e
goto c
}
goto G
u:aV=int32(*_u16(a,uint32(c+b<<1-2)))
if q==aV{F=b
goto w
}
goto v
C:j=i
at=n
J=o
H:t=1
au=c+j<<(uint(t)%32)
u=at-t
K=g+82+J<<(uint(t)%32)
L=J+t
I:if u+1<=0{Q=j
goto b
}
av=int32(*_u16(a,uint32(K)))
if 0<j{goto J
}
K: *_u16(a,uint32(au))=uint16(av)
j=j+1
at=u
J=L
goto H
D:as=1
aW=int32(*_u16(a,uint32(aq-2)))
if aW==ar&65535{H=H+2
s=s-as
I=I+as
goto B
}
goto E
J:aw=1
aX=int32(*_u16(a,uint32(au-2)))
if aX==av&65535{u=u-aw
K=K+2
L=L+aw
goto I
}
goto K
y:aD=aB
goto z
}
func Fn29386(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32)int32{a:=m.M
var d,x,b,y,z,j,k,A,c,l,n,B,o,p,C,q int32
var D,f,E,F,r,G,H,e int32
var s,I,J,g,t,u,K,L,h,v,N,O,P,w,Q,R int64
var i,S,T int64
d=0
x=m.G0
b=x-128
m.G0=b
y= *_i32(a,uint32(l1)+uint32(_consts[168]))
Fn29354(m,l0,l1,l5,l6,l7,d,d)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
j= *_i32(a,uint32(l1)+uint32(_consts[168]))
k= *_i32(a,uint32(l8))
if k==2147483647{goto c
}
s= *_i64(a,uint32(l8)+8)
if s==9223372036854775807{goto c
}
I= *_i64(a,uint32(l8)+16)
if I==9223372036854775807{goto c
}
J=Fn29388(m,j,k,s)
a=m.M
*_i64(a,uint32(l8)+16)=J
f:c=b+88
l= *_i32(a,uint32(l8))
if l==2147483647{goto a
}
n= *_i32(a,uint32(l9))
if n==2147483647{goto a
}
t= *_i64(a,uint32(l8)+8)
if t==9223372036854775807{goto a
}
u= *_i64(a,uint32(l9)+8)
if u==9223372036854775807{goto a
}
K= *_i64(a,uint32(l8)+16)
if K==9223372036854775807{goto a
}
L= *_i64(a,uint32(l9)+16)
if L!=9223372036854775807{goto g
}
a:B=0
*_u8(a,uint32(c)+32)=uint8(B)
h=9223372036854775807
*_i64(a,uint32(c)+24)=h
*_i64(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=h
*_i64(a,uint32(c))=2147483647
h:p=b+8
base.MemoryCopy(m,p,b+88,int32(40))
Fn29355(m,l0,l2,l1,l5,l6,b+48,l10,l7,l11,p)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
q= *_i32(a,uint32(b)+48)
if q==2147483647{goto i
}
D= *_i32(a,uint32(l9))
f=D+q
*_i32(a,uint32(l9))=f
O= *_i64(a,uint32(l9)+8)
P= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l9)+8)=O+P
E= *_i32(a,uint32(l1)+uint32(_consts[168]))
if f==2147483647{goto d
}
w= *_i64(a,uint32(l9)+8)
if w==9223372036854775807{goto d
}
Q= *_i64(a,uint32(l9)+16)
if Q==9223372036854775807{goto d
}
R=Fn29388(m,E,f,w)
a=m.M
*_i64(a,uint32(l9)+16)=R
j:S= *_i64(a,uint32(l9)+16)
T= *_i64(a,uint32(l8)+16)
if T<=S{e=d
goto e
}
r=1
if l4!=0{e=r
goto e
}
Fn27576(m,l0,l1,l11,l5,l6,l7,1)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
Fn29356(m,l0,l2,l1,l3,1,l7)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
e=r
e: *_i32(a,uint32(l1)+uint32(_consts[168]))=y
m.G0=b+128
return e
b:return 0
c:A=0
*_u8(a,uint32(l8)+32)=uint8(A)
g=9223372036854775807
*_i64(a,uint32(l8)+24)=g
*_i64(a,uint32(l8)+16)=g
*_i64(a,uint32(l8)+8)=g
*_i64(a,uint32(l8))=2147483647
goto f
g:v=t-u
*_i64(a,uint32(c)+8)=v
o=l-n
*_i32(a,uint32(c))=o
N=Fn29388(m,j,o,v)
a=m.M
*_i64(a,uint32(c)+16)=N
goto h
i: *_i64(a,uint32(l9)+16)=9223372036854775807
e=d
goto e
d:F=0
*_u8(a,uint32(l9)+32)=uint8(F)
i=9223372036854775807
*_i64(a,uint32(l9)+24)=i
*_i64(a,uint32(l9)+16)=i
*_i64(a,uint32(l9)+8)=i
*_i64(a,uint32(l9))=2147483647
goto j
}
func Fn29782(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aI,c,U,d,aJ,x,aK,y,aL,V,aM,aN,aO,aP,W,X int32
var Y,Z,aa,l,aQ,aR,ab,z,ac,aS,A,g,B,ad,aT,C int32
var ae,af,ag,D,ah,n,o,ai,b,h,e,E,aj,p,q,aU int32
var ak,aV,al,F,am,an,ao,i,G,ap,r,aq,H,s,I,ar int32
var as,aW,j,at,J,t,au,u,K,L,av,aw,aX,N,O,P int32
var ax,Q,aY,v,k,ay,R,az,S,aZ,a0,a1,a2,aA,aB,aC int32
var aD,aE,aF,a3,aG,w,a4,f,aH,a5,a6,T int32
aI=m.G0
c=aI-32
m.G0=c
U=int32(*_u8(a,uint32(l2)+3))
d=int32(*_u8(a,uint32(l2)+131))
aJ=int32(*_u8(a,uint32(l0)+uint32(_consts[158])))
x=int32(*_u8(a,uint32(l2)))
if base.B2i32(x&253!=13)&base.B2i32(2<uint32(x))&(base.B2i32(aJ!=0)&base.B2i32(x&254!=14))==0{f=l4
goto a
}
if U!=0{f=l4
goto a
}
aK=int32(*_u8(a,uint32(l2)+130))
y=0
aL= *_i32(a,uint32(l1+base.B2i32(aK!=y)<<3+base.B2i32(d!=y)<<2)+uint32(_consts[159]))
V=aL+l4
if d==y{f=V
goto a
}
aM=int32(*_u8(a,uint32(l3)+uint32(_consts[169])))
aN= *_i32(a,uint32(l1+aM*28+d<<2)+uint32(_consts[161]))
aO= *_i32(a,uint32(l1)+1688)
aP=int32(*_u8(a,uint32(aO)))
if d==0{goto e
}
W=32-base.I32_clz(d)
X=W<<9
if aP<int32(1)<<(uint(W)%32)-d{goto f
}
Y=X
g:Z=Y
h:aa=l2+82
l=0
aQ= *_i32(a,uint32(l1)+uint32(_consts[162]))
if(l-aQ)&504==l{goto i
}
ab= *_i32(a,uint32(l1)+uint32(_consts[163]))
z= *_i32(a,uint32(l1)+uint32(_consts[164]))
if z!=0{goto j
}
ac=ab
k:A=l
g=ac
B=0
l:ad=0
if g!=0{goto m
}
C=l
n:if B|C==0{Q=ad
goto b
}
ae=82
af=8
ag=ad
D=af
ah=B
n=C
o=af
o:ai=1
b=ag
h=D
e=ah
E=A+ae+D<<(uint(ai)%32)
p:if n!=0{goto q
}
aj=0
r:if aj==0{goto s
}
p=int32(*_u16(a,uint32(g+ae+o<<(uint(ai)%32))))
q=int32(*_u16(a,uint32(E)))
if uint32(p)<uint32(q){goto t
}
if 0<b{goto u
}
v:al=1
*_u16(a,uint32(c+b<<(uint(al)%32)))=uint16(q)
F=b+al
w:am=1
an=e-am
ao=h+am
if q!=p{b=F
h=ao
e=an
E=E+2
goto p
}
N=F
O=ao
P=an
c:ax=1
ag=N
D=O
ah=P
n=n-ax
o=o+ax
goto o
a:if uint32(l3)<3{T=f
goto d
}
aH=int32(*_u8(a,uint32(U)+uint32(_consts[170])))
if uint32((aH-9)&255)<248{T=f
goto d
}
a5=int32(*_i8(a,uint32(l2)+77))
a6= *_i32(a,uint32(l1+aH*28+a5<<2)+uint32(_consts[166]))
T=a6+f
d:m.G0=c+32
return T
e:Z=0
goto h
f:Y=X-512
goto g
x:aY= *_i32(a,uint32(l0)+uint32(_consts[167]))
v= *_i32(a,uint32(aY)+72)
k=m.G0
ay= -64
R=k+ay
m.G0=R
az=k+ -32
S=int32(*_u8(a,uint32(aa)+49))
aZ=Fn29319(m,c,Q,l2+98,S,k+-48,az)
a=m.M
a0=Fn29322(m,az,aZ,v,0)
a=m.M
a1=Fn29320(m,aa,v,k+-52,k+-56)
a=m.M
a2= *_i32(a,uint32(R)+12)
m.G0=R-ay
aA=1
aB=v-a2+(a1+aA)*(S-aA)+2
aC=v*S
if aB<aC{goto y
}
aD=aC
z:aE=1
aF=0
a3=m.G0
aG=32
w=a3-aG
m.G0=w
Fn29698(m,l1,aE,l3,w)
a=m.M
a4=Fn29699(m,w,aF,aE,aF)
a=m.M
m.G0=w+aG
f=aN+V+Z+((a0+Q+aD)<<9+512)+a4
goto a
j:aS=int32(*_u8(a,uint32(z+1)+130))
A=z
g=ab
B=aS
goto l
i:aR= *_i32(a,uint32(l1)+uint32(_consts[163]))
ac=aR
goto k
m:aT=int32(*_u8(a,uint32(g+1)+130))
C=aT
goto n
b:goto x
s:i=b
G=h
ap=e
A:r=1
aq=c+i<<(uint(r)%32)
H=A+82+G<<(uint(r)%32)
s=ap-r
I=G+r
B:if s+1<=0{goto C
}
ar=int32(*_u16(a,uint32(H)))
if 0<i{goto D
}
E: *_u16(a,uint32(aq))=uint16(ar)
i=i+1
G=I
ap=s
goto A
q:aj=e
goto r
t:if 0<b{goto F
}
G:ak=1
*_u16(a,uint32(c+b<<(uint(ak)%32)))=uint16(p)
N=b+ak
O=h
P=e
goto c
F:aU=int32(*_u16(a,uint32(c+b<<1-2)))
if p==aU{N=b
O=h
P=e
goto c
}
goto G
u:aV=int32(*_u16(a,uint32(c+b<<1-2)))
if q==aV{F=b
goto w
}
goto v
C:j=i
at=n
J=o
H:t=1
au=c+j<<(uint(t)%32)
u=at-t
K=g+82+J<<(uint(t)%32)
L=J+t
I:if u+1<=0{Q=j
goto b
}
av=int32(*_u16(a,uint32(K)))
if 0<j{goto J
}
K: *_u16(a,uint32(au))=uint16(av)
j=j+1
at=u
J=L
goto H
D:as=1
aW=int32(*_u16(a,uint32(aq-2)))
if aW==ar&65535{H=H+2
s=s-as
I=I+as
goto B
}
goto E
J:aw=1
aX=int32(*_u16(a,uint32(au-2)))
if aX==av&65535{u=u-aw
K=K+2
L=L+aw
goto I
}
goto K
y:aD=aB
goto z
}
func Fn29838(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,w,b,c,f,i,d,e,j,x,y,g,k,l,n int32
var z,A,o,h,p,q,B,C,r,s,t,D,E,F,G,H int32
var I,J int32
u=m.G0
v=m.G4
if u-v<65536{goto c
}
w=m.G0
m.G0=w-32
b= *_i32(a,uint32(l0)+104)
if b==0{goto a
}
c= *_i32(a,uint32(l1))
f= *_i32(a,uint32(c))
i=base.B2i32(f==4)|base.B2i32(f==9)
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+56)
if x==0{goto d
}
if e==0{goto e
}
y= *_i32(a,uint32(l0))
g=e-1
k=b-y
l=d
f:n=d+e
z= *_i32(a,uint32(l0)+88)
A= *_i32(a,uint32(l0)+84)
if z==n+A{goto g
}
o=l
h:h=o
p=g
q=k
i:B= *_i32(a,uint32(l0))
C= *_i32(a,uint32(c)+16)
r= *_i32(a,uint32(c)+20)
s=C+r*p
if i!=0{goto j
}
t=3
k:D= *(*int32)(unsafe.Add(a,_consts[171]))
E=m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,q,B,j,h,s+t,r)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E==0{goto a
}
if uint32(f-11)<4294967292{goto a
}
G= *_i32(a,uint32(c)+20)
H= *(*int32)(unsafe.Add(a,_consts[172]))
m.T0[H].(func(*base.Module,int32,int32,int32,int32,int32))(m,s,i,j,h,G)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
a:J=m.G0
m.G0=J+32
return 0
c:base.Wasm_trap_unreachable()
for{}
d:h=d
p=e
q=b
goto i
e:g=0
k=b
l=d-1
goto f
g:o=n-g
goto h
j:t=0
goto k
b:return 0
}
func Fn29865(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var n,o,d,e,p,g,b,h,f,v,c,q,w,x,y,i int32
var j,k,l,r,z,s,t,u int32
n=0
if l3<=n{goto a
}
if l2<=0{goto a
}
o=l2&3
d=l0
e=l4
p=n
b:g=0
if base.B2i32(uint32(l2)<4)==g{goto c
}
j=g
d:k=d+j
l=e+j<<2
r=o
e:z=int32(*_u8(a,uint32(k)))
*_i32(a,uint32(l))=z<<8
s=1
t=r-s
if t!=0{k=k+s
l=l+4
r=t
goto e
}
f:u=p+1
if u!=l3{d=d+l1
e=e+l5<<2
p=u
goto b
}
a:return
c:b=e
h=g
g:f=d+h
v=int32(*_u8(a,uint32(f)))
c=8
*_i32(a,uint32(b))=v<<(uint(c)%32)
q=4
w=int32(*_u8(a,uint32(f+1)))
*_i32(a,uint32(b+q))=w<<(uint(c)%32)
x=int32(*_u8(a,uint32(f+2)))
*_i32(a,uint32(b+c))=x<<(uint(c)%32)
y=int32(*_u8(a,uint32(f+3)))
*_i32(a,uint32(b+12))=y<<(uint(c)%32)
i=h+q
if l2&2147483644!=i{b=b+16
h=i
goto g
}
if o==0{goto f
}
j=i
goto d
}
func Fn30028(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,b,u,v,c,w,x,d,y,z,e,A,B,f,C int32
var D,g,E,F,h,G,H,i,I,J,j,K,L,k,N,O int32
var l,P,Q,n,R,S,o,T,U,p,V,W,q,X,Y,r int32
s=int32(*_u8(a,uint32(l0)+99))
t=int32(*_u8(a,uint32(l1)+99))
b=s-t
u=int32(*_u8(a,uint32(l0)+98))
v=int32(*_u8(a,uint32(l1)+98))
c=u-v
w=int32(*_u8(a,uint32(l0)+97))
x=int32(*_u8(a,uint32(l1)+97))
d=w-x
y=int32(*_u8(a,uint32(l0)+96))
z=int32(*_u8(a,uint32(l1)+96))
e=y-z
A=int32(*_u8(a,uint32(l0)+67))
B=int32(*_u8(a,uint32(l1)+67))
f=A-B
C=int32(*_u8(a,uint32(l0)+66))
D=int32(*_u8(a,uint32(l1)+66))
g=C-D
E=int32(*_u8(a,uint32(l0)+65))
F=int32(*_u8(a,uint32(l1)+65))
h=E-F
G=int32(*_u8(a,uint32(l0)+64))
H=int32(*_u8(a,uint32(l1)+64))
i=G-H
I=int32(*_u8(a,uint32(l0)+35))
J=int32(*_u8(a,uint32(l1)+35))
j=I-J
K=int32(*_u8(a,uint32(l0)+34))
L=int32(*_u8(a,uint32(l1)+34))
k=K-L
N=int32(*_u8(a,uint32(l0)+33))
O=int32(*_u8(a,uint32(l1)+33))
l=N-O
P=int32(*_u8(a,uint32(l0)+32))
Q=int32(*_u8(a,uint32(l1)+32))
n=P-Q
R=int32(*_u8(a,uint32(l0)+3))
S=int32(*_u8(a,uint32(l1)+3))
o=R-S
T=int32(*_u8(a,uint32(l0)+2))
U=int32(*_u8(a,uint32(l1)+2))
p=T-U
V=int32(*_u8(a,uint32(l0)+1))
W=int32(*_u8(a,uint32(l1)+1))
q=V-W
X=int32(*_u8(a,uint32(l0)))
Y=int32(*_u8(a,uint32(l1)))
r=X-Y
return b*b+(c*c+(d*d+(e*e+(f*f+(g*g+(h*h+(i*i+(j*j+(k*k+(l*l+(n*n+(o*o+(p*p+(q*q+r*r))))))))))))))
}
func Fn30154(m*base.Module,l0 int32){a:=m.M
var c,b,s,t,i,f,d,e,u,g,h,j,k,l,n,v int32
var o int32
var w,p,q,x,y,r,z int64
c= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(l0)+16)
if uint32(b+8)<uint32(c){goto a
}
i= *_i32(a,uint32(l0)+20)
if 8<=i{goto b
}
l=b
n=1
c:v= *_i32(a,uint32(l0)+24)
if n|base.B2i32(l!=c)!=0{goto d
}
o=1
e:if o!=0{goto f
}
g:return
a:w= *_i64(a,uint32(l0))
p=32
q=int64(uint64(w)>>(uint(p)%64))
*_i64(a,uint32(l0))=q
s= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=s-32
t= *_i32(a,uint32(l0)+8)
x=int64(*_u32(a,uint32(t+b)))
*_i32(a,uint32(l0)+16)=b+4
*_i64(a,uint32(l0))=x<<(uint(p)%64)|q
return
b:if uint32(c)<uint32(b){goto h
}
f=c
i:d=b
e=i
j:if d==f{goto k
}
y= *_i64(a,uint32(l0))
r=int64(uint64(y)>>8)
*_i64(a,uint32(l0))=r
u= *_i32(a,uint32(l0)+8)
z=int64(*_u8(a,uint32(u+d)))
g=e-8
*_i32(a,uint32(l0)+20)=g
h=d+1
*_i32(a,uint32(l0)+16)=h
*_i64(a,uint32(l0))=z<<56|r
if 15<e{d=h
e=g
goto j
}
j=h
k=g
l:l=j
n=base.B2i32(k<65)
goto c
h:f=b
goto i
k:j=f
k=e
goto l
d:o=v
goto e
f: *_i64(a,uint32(l0)+20)=4294967296
goto g
}
func Fn30178(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,e1,h,e2,b,aJ,bT,bU,bV,e3,bW,bX,e4,bY,bZ,Q int32
var b0,R,S,b1,b2,aK,b3,b4,e5,b5,e6,b6,aL,b7,b8,b9 int32
var e7,ca,cb,T,cc,U,cd,ce,cf,e8,aM,aN,cg,ch,aO,V int32
var aP,aQ,ci,cj,aR,ck,cl,cm,v,aS,cn,co,cp,cq,aT,W int32
var aU,cr,aV,cs,aW,e9,ct,cu,cv,cw,cx,cy,aX,aY,w,cz int32
var aZ,cA,cB,cC,a0,cD,fa,cE,cF,cG,cH,cI,o,p,a1,cJ int32
var cK,fb,a2,X,cL,fc,e,a3,cM,cN,fd,q,fe,g,cO,ff int32
var c,a4,cP,cQ,cR,fg,cS,cT,fh,cU,cV,r,cW,Y,Z,cX int32
var cY,a5,cZ,c0,fi,c1,fj,c2,a6,a7,c3,a8,aa,c4,c5,fk int32
var fl,a9,c6,c7,c8,c9,x,da,y,s,ab,ac,db,dc,ba,bb int32
var dd,de,df,bc,ad,fm,bd,dg,dh,z,di,dj,dk,ae,af,dl int32
var dm,dn,do,dp,be,bf,ag,bg,bh,ah,dq,bi,bj,dr,A,bk int32
var ds,dt,du,dv,bl,dw,B,ai,C,aj,D,E,bm,dx,bn,fn int32
var dy,dz,dA,dB,dC,dD,bo,dE,bp,dF,fo,dG,fp,dH,ak,bq int32
var dI,fq,br,dJ,dK,al,am,an,ao,F,dL,bs,dM,dN,dO,dP int32
var dQ,dR,dS,dT,fr,f,fs,i,dU,ft,d,bt,dV,dW,dX,fu int32
var dY,dZ,fv,d0,d1,t,d2,ap,aq,d3,d4,bu,d5,d6,fw,d7 int32
var fx,d8,bv,bw,d9,bx,ar,ea,eb,fy,fz,by,ec,ed,ee,ef int32
var G,eg,H,u,as,at,eh,ei,bz,bA,ej,ek,el,bB,au,fA int32
var bC,em,en,I,eo,ep,eq,av,aw,er,es,et,eu,ev,bD,bE int32
var ax,bF,bG,ay,ew,bH,bI,ex,J,bJ,ey,ez,eA,eB,bK,eC int32
var K,az,L,aA,N,O,bL,eD,bM,fB,eE,eF,eG,eH,eI,eJ int32
var bN,eK,bO,eL,fC,eM,fD,eN,aB,bP,eO,fE,bQ,eP,eQ,aC int32
var aD,aE,aF,P,eR,bR,eS,eT,eU,eV,eW,eX,aG int32
var j,bS,fF,eY,aH,fG,eZ,k,aI,fH,e0,l int64
n=0
e1=m.G0
h=e1-1024
m.G0=h
e2=m.G0
b=e2-128
j=0
*_i64(a,uint32(b)+120)=j
*_i64(a,uint32(b)+112)=j
*_i64(a,uint32(b)+104)=j
*_i64(a,uint32(b)+96)=j
*_i64(a,uint32(b)+88)=j
*_i64(a,uint32(b)+80)=j
*_i64(a,uint32(b)+72)=j
*_i64(a,uint32(b)+64)=j
if n<l3{goto t
}
bY=n
u:if bY==l3{o=n
goto c
}
bZ=1
Q=bZ<<(uint(l1)%32)
b0=0
*_i32(a,uint32(b)+4)=b0
R=b0
S=bZ
v:b1=b- -64+R
b2= *_i32(a,uint32(b1+4))
if int32(1)<<(uint(S)%32)<b2{o=n
goto c
}
aK=R+b
b3=8
b4=aK+b3
e5= *_i32(a,uint32(aK+4))
*_i32(a,uint32(b4))=e5+b2
b5= *_i32(a,uint32(b1+b3))
if int32(2)<<(uint(S)%32)<b5{o=n
goto c
}
e6= *_i32(a,uint32(b4))
*_i32(a,uint32(aK+12))=e6+b5
b6=R+8
if b6!=56{R=b6
S=S+2
goto v
}
if 0<l3{goto w
}
x:cb= *_i32(a,uint32(b)+60)
if cb==1{goto y
}
T=1
cc=0
if l1<=cc{cg=T
ch=T
goto f
}
U=1
cd=T
ce=T
z:cf=ce<<1
e8= *_i32(a,uint32(b- -64+U<<2))
aM=cf-e8
if aM<0{o=n
goto c
}
aN=cd+cf
if l1!=U{U=U+1
cd=aN
ce=aM
goto z
}
if l1<=14{cg=aN
ch=aM
goto f
}
cE=Q
cF=aN
cG=cb
A:cH=1
if cF==cG<<(uint(cH)%32)-cH{goto B
}
cI=0
C:o=cI
c:p=o
D:if l0==0{goto d
}
if p==0{goto d
}
a1= *_i32(a,uint32(l0)+16)
cJ= *_i32(a,uint32(a1)+4)
cK=2
fb= *_i32(a,uint32(a1))
a2= *_i32(a,uint32(a1)+12)
if uint32(fb+a2<<(uint(cK)%32))<=uint32(cJ+p<<(uint(cK)%32)){goto E
}
g=cJ
F:if l3<=512{goto G
}
aI=base.I64_extend_i32_u(l3)
dS=2
dT=0
if aI!=0{goto H
}
I:fr=Fn38022(m,dS*base.I32_wrap_i64(aI))
a=m.M
f=fr
g:if f==0{goto J
}
fs= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(fs)+4)
dU=0
ft=m.G0
d=ft-128
l=0
*_i64(a,uint32(d)+120)=l
*_i64(a,uint32(d)+112)=l
*_i64(a,uint32(d)+104)=l
*_i64(a,uint32(d)+96)=l
*_i64(a,uint32(d)+88)=l
*_i64(a,uint32(d)+80)=l
*_i64(a,uint32(d)+72)=l
*_i64(a,uint32(d)+64)=l
if dU<l3{goto K
}
d0=dU
L:if d0==l3{goto a
}
d1=1
t=d1<<(uint(l1)%32)
d2=0
*_i32(a,uint32(d)+4)=d2
ap=d2
aq=d1
M:d3=d- -64+ap
d4= *_i32(a,uint32(d3+4))
if int32(1)<<(uint(aq)%32)<d4{goto a
}
bu=ap+d
d5=8
d6=bu+d5
fw= *_i32(a,uint32(bu+4))
*_i32(a,uint32(d6))=fw+d4
d7= *_i32(a,uint32(d3+d5))
if int32(2)<<(uint(aq)%32)<d7{goto a
}
fx= *_i32(a,uint32(d6))
*_i32(a,uint32(bu+12))=fx+d7
d8=ap+8
if d8!=56{ap=d8
aq=aq+2
goto M
}
if 0<l3{goto N
}
O:fy= *_i32(a,uint32(d)+60)
if fy==1{goto P
}
ef=1
G=0
if l1<=G{es=G
et=G
eu=ef
goto h
}
eg=2
H=G
u=1
as=G
at=eg
eh=ef
Q:ei=d- -64+u<<2
bz= *_i32(a,uint32(ei))
bA=eh<<1-bz
if bA<0{goto a
}
if i==0{av=H
aw=as
goto i
}
if bz<=0{av=H
aw=as
goto i
}
ej=H+bz
ek=at<<2
el=1
bB=H
au=as
R:fA=int32(*_u16(a,uint32(f+bB<<1)))
bC=i+t<<(uint(eg)%32)-ek+au<<2
em=t
S: *_i32(a,uint32(bC))=fA<<16|u&255
en=em-at
if 0<en{bC=bC+(0-ek)
em=en
goto S
}
I=el<<(uint(u-el)%32)
T:if I&au!=0{I=int32(uint32(I)>>1)
goto T
}
eo=1
ep=(I-eo)&au+I
eq=bB+eo
if eq!=ej{bB=eq
au=ep
goto R
}
*_i32(a,uint32(ei))=0
av=ej
aw=ep
i:er=1
if l1!=u{H=av
u=u+er
as=aw
at=at<<(uint(er)%32)
eh=bA
goto Q
}
if l1<=14{es=av
et=aw
eu=bA
goto h
}
a:Fn38023(m,f)
a=m.M
d:aG=p
e:m.G0=h+1024
return aG
t:aJ=l2
bT=l3
U:bU= *_i32(a,uint32(aJ))
if 15<bU{o=n
goto c
}
bV=b- -64+bU<<2
e3= *_i32(a,uint32(bV))
bW=1
*_i32(a,uint32(bV))=e3+bW
bX=bT-bW
if bX!=0{aJ=aJ+4
bT=bX
goto U
}
e4= *_i32(a,uint32(b)+64)
bY=e4
goto u
w:aL=l2
b7=0
V:b8= *_i32(a,uint32(aL))
if b8<=0{goto W
}
b9=b+b8<<2
e7= *_i32(a,uint32(b9))
*_i32(a,uint32(b9))=e7+1
W:ca=b7+1
if l3!=ca{aL=aL+4
b7=ca
goto V
}
goto x
y:p=Q
goto D
f:aO= -1
V=l1
aP=cc
aQ=Q
ci=cg
cj=ch
aR=l1<<2+b+68
X:ck=0
cl=1
cm=cj<<(uint(cl)%32)
v=V+cl
aS=b- -64+v<<2
cn= *_i32(a,uint32(aS))
co=cm-cn
if co<ck{o=ck
goto c
}
if 0<cn{goto Y
}
cB=aO
cC=aP
a0=aQ
Z:cD=ci+cm
if v!=15{aO=cB
V=v
aP=cC
aQ=a0
ci=cD
cj=co
aR=aR+4
goto X
}
fa= *_i32(a,uint32(b)+60)
cE=a0
cF=cD
cG=fa
goto A
Y:cp=1
cq=cp<<(uint(v-l1)%32)
aT=aO
W=aP
aU=aQ
aa:cr=W&(Q-1)
if aT!=cr{goto ab
}
aX=aT
aY=aU
ac:w=cp<<(uint(V)%32)
ad:if w&W!=0{w=int32(uint32(w)>>1)
goto ad
}
cz= *_i32(a,uint32(aS))
aZ=1
*_i32(a,uint32(aS))=cz-aZ
cA=(w-aZ)&W+w
if aZ<cz{aT=aX
W=cA
aU=aY
goto aa
}
cB=aX
cC=cA
a0=aY
goto Z
ab:if base.B2i32(V==14)==0{goto ae
}
cy=cq
af:aX=cr
aY=cy+aU
goto ac
ae:aV=aR
cs=cq
aW=v
ag:e9= *_i32(a,uint32(aV))
ct=cs-e9
if ct<=0{goto ah
}
cu=1
cv=15
cw=aW+cu
if cw!=cv{aV=aV+4
cs=ct<<(uint(cu)%32)
aW=cw
goto ag
}
cx=cv
ai:cy=int32(1)<<(uint(cx-l1)%32)
goto af
ah:cx=aW
goto ai
B:cI=cE
goto C
E:X=0
bS=1
cL=16
fF=base.I64_div_u_s(int64(2147418112),bS)
eY=base.I64_extend_i32_u(cL)
if 4294967295<uint64(bS*eY){e=X
goto j
}
if uint64(fF)<uint64(eY){e=X
goto j
}
fc=Fn38022(m,cL*base.I32_wrap_i64(bS))
a=m.M
e=fc
j:if e==0{aG=X
goto e
}
if a2<p{goto aj
}
a3=a2
ak: *_i32(a,uint32(e)+12)=a3
aH=base.I64_extend_i32_s(a3)
cM=4
cN=0
if aH!=0{goto al
}
am:fd=Fn38022(m,cM*base.I32_wrap_i64(aH))
a=m.M
q=fd
k: *_i32(a,uint32(e))=q
if q==0{goto an
}
*_i32(a,uint32(e)+8)=0
*_i32(a,uint32(e)+4)=q
fe= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(fe)+8)=e
*_i32(a,uint32(l0)+16)=e
g=q
goto F
aj:a3=p
goto ak
al:fG=base.I64_div_u_s(int64(2147418112),aH)
eZ=base.I64_extend_i32_u(cM)
if 4294967295<uint64(aH*eZ){q=cN
goto k
}
if uint64(fG)<uint64(eZ){q=cN
goto k
}
goto am
an:Fn38023(m,e)
a=m.M
aG=X
goto e
G:cO=0
ff=m.G0
c=ff-128
k=0
*_i64(a,uint32(c)+120)=k
*_i64(a,uint32(c)+112)=k
*_i64(a,uint32(c)+104)=k
*_i64(a,uint32(c)+96)=k
*_i64(a,uint32(c)+88)=k
*_i64(a,uint32(c)+80)=k
*_i64(a,uint32(c)+72)=k
*_i64(a,uint32(c)+64)=k
if cO<l3{goto ao
}
cU=cO
ap:if cU==l3{goto b
}
cV=1
r=cV<<(uint(l1)%32)
cW=0
*_i32(a,uint32(c)+4)=cW
Y=cW
Z=cV
aq:cX=c- -64+Y
cY= *_i32(a,uint32(cX+4))
if int32(1)<<(uint(Z)%32)<cY{goto b
}
a5=Y+c
cZ=8
c0=a5+cZ
fi= *_i32(a,uint32(a5+4))
*_i32(a,uint32(c0))=fi+cY
c1= *_i32(a,uint32(cX+cZ))
if int32(2)<<(uint(Z)%32)<c1{goto b
}
fj= *_i32(a,uint32(c0))
*_i32(a,uint32(a5+12))=fj+c1
c2=Y+8
if c2!=56{Y=c2
Z=Z+2
goto aq
}
if 0<l3{goto ar
}
as:fk= *_i32(a,uint32(c)+60)
if fk==1{goto at
}
c9=1
x=0
if l1<=x{dm=x
dn=x
do=c9
goto l
}
da=2
y=x
s=1
ab=x
ac=da
db=c9
au:dc=c- -64+s<<2
ba= *_i32(a,uint32(dc))
bb=db<<1-ba
if bb<0{goto b
}
if g==0{ae=y
af=ab
goto m
}
if ba<=0{ae=y
af=ab
goto m
}
dd=y+ba
de=ac<<2
df=1
bc=y
ad=ab
av:fm=int32(*_u16(a,uint32(h+bc<<1)))
bd=g+r<<(uint(da)%32)-de+ad<<2
dg=r
aw: *_i32(a,uint32(bd))=fm<<16|s&255
dh=dg-ac
if 0<dh{bd=bd+(0-de)
dg=dh
goto aw
}
z=df<<(uint(s-df)%32)
ax:if z&ad!=0{z=int32(uint32(z)>>1)
goto ax
}
di=1
dj=(z-di)&ad+z
dk=bc+di
if dk!=dd{bc=dk
ad=dj
goto av
}
*_i32(a,uint32(dc))=0
ae=dd
af=dj
m:dl=1
if l1!=s{y=ae
s=s+dl
ab=af
ac=ac<<(uint(dl)%32)
db=bb
goto au
}
if l1<=14{dm=ae
dn=af
do=bb
goto l
}
b:goto d
ao:a4=l2
cP=l3
ay:cQ= *_i32(a,uint32(a4))
if 15<cQ{goto b
}
cR=c- -64+cQ<<2
fg= *_i32(a,uint32(cR))
cS=1
*_i32(a,uint32(cR))=fg+cS
cT=cP-cS
if cT!=0{a4=a4+4
cP=cT
goto ay
}
fh= *_i32(a,uint32(c)+64)
cU=fh
goto ap
ar:a6=l2
a7=0
az:c3= *_i32(a,uint32(a6))
if c3<=0{goto n
}
a8=c+c3<<2
aa= *_i32(a,uint32(a8))
if h!=0{goto aA
}
*_i32(a,uint32(a8))=aa+1
n:c5=a7+1
if l3!=c5{a6=a6+4
a7=c5
goto az
}
goto as
aA:if l3<=aa{goto b
}
c4=1
*_i32(a,uint32(a8))=aa+c4
*_u16(a,uint32(h+aa<<(uint(c4)%32)))=uint16(a7)
goto n
at:if h==0{goto b
}
fl=int32(*_u16(a,uint32(h)))
a9=r<<2+g-4
c6=int32(int64(r)+int64(int32(1)))
aB: *_i32(a,uint32(a9))=fl<<16
c7=1
c8=c6-c7
if c7<c8{a9=a9-4
c6=c8
goto aB
}
goto b
l:dp=2
be=dm
bf= -1
ag=l1
bg=dn
bh=r
ah=dp
dq=do
bi=g
bj=l1<<(uint(dp)%32)+c+68
aC:dr=1
A=ag+dr
bk=c- -64+A<<2
ds= *_i32(a,uint32(bk))
dt=dq<<(uint(dr)%32)-ds
if dt<0{goto b
}
if 0<ds{goto aD
}
dN=be
dO=bf
dP=bg
dQ=bh
dR=bi
aE:if A!=15{be=dN
bf=dO
ag=A
bg=dP
bh=dQ
ah=ah<<1
dq=dt
bi=dR
bj=bj+4
goto aC
}
goto b
aD:du=1
dv=0-ah<<2
bl=A-l1
dw=du<<(uint(bl)%32)
B=be
ai=bf
C=bg
aj=bh
D=bi
aF:E=C&(r-1)
if ai!=E{goto aG
}
if g!=0{dH=ai
ak=aj
bq=D
goto o
}
al=B
am=ai
an=aj
ao=D
p:F=du<<(uint(ag)%32)
aH:if F&C!=0{F=int32(uint32(F)>>1)
goto aH
}
dL= *_i32(a,uint32(bk))
bs=1
*_i32(a,uint32(bk))=dL-bs
dM=(F-bs)&C+F
if bs<dL{B=al
ai=am
C=dM
aj=an
D=ao
goto aF
}
dN=al
dO=am
dP=dM
dQ=an
dR=ao
goto aE
o:dI=2
fq=int32(*_u16(a,uint32(h+B<<1)))
br=dv+bq+(ak<<(uint(dI)%32)+int32(uint32(C)>>(uint(l1)%32))<<(uint(dI)%32))
dJ=ak
aI: *_i32(a,uint32(br))=fq<<16|bl&255
dK=dJ-ah
if 0<dK{br=br+dv
dJ=dK
goto aI
}
al=B+1
am=dH
an=ak
ao=bq
goto p
aJ:bp=2
dF=g+E<<(uint(bp)%32)
fo=l1+dE
*_u8(a,uint32(dF))=uint8(fo)
dG=D+aj<<(uint(bp)%32)
fp=int32(uint32(dG-g)>>(uint(bp)%32))-E
*_u16(a,uint32(dF)+2)=uint16(fp)
dH=E
ak=bo
bq=dG
goto o
aG:if base.B2i32(ag==14)==0{goto aK
}
bo=dw
dE=bl
aL:if g!=0{goto aJ
}
al=B
am=E
an=bo
ao=D
goto p
aK:bm=bj
dx=dw
bn=A
aM:fn= *_i32(a,uint32(bm))
dy=dx-fn
if dy<=0{goto aN
}
dz=1
dA=15
dB=bn+dz
if dB!=dA{bm=bm+4
dx=dy<<(uint(dz)%32)
bn=dB
goto aM
}
dC=dA
aO:dD=dC-l1
bo=int32(1)<<(uint(dD)%32)
dE=dD
goto aL
aN:dC=bn
goto aO
H:fH=base.I64_div_u_s(int64(2147418112),aI)
e0=base.I64_extend_i32_u(dS)
if 4294967295<uint64(aI*e0){f=dT
goto g
}
if uint64(fH)<uint64(e0){f=dT
goto g
}
goto I
J:aG=0
goto e
K:bt=l2
dV=l3
aP:dW= *_i32(a,uint32(bt))
if 15<dW{goto a
}
dX=d- -64+dW<<2
fu= *_i32(a,uint32(dX))
dY=1
*_i32(a,uint32(dX))=fu+dY
dZ=dV-dY
if dZ!=0{bt=bt+4
dV=dZ
goto aP
}
fv= *_i32(a,uint32(d)+64)
d0=fv
goto L
N:bv=l2
bw=0
aQ:d9= *_i32(a,uint32(bv))
if d9<=0{goto q
}
bx=d+d9<<2
ar= *_i32(a,uint32(bx))
if f!=0{goto aR
}
*_i32(a,uint32(bx))=ar+1
q:eb=bw+1
if l3!=eb{bv=bv+4
bw=eb
goto aQ
}
goto O
aR:if l3<=ar{goto a
}
ea=1
*_i32(a,uint32(bx))=ar+ea
*_u16(a,uint32(f+ar<<(uint(ea)%32)))=uint16(bw)
goto q
P:if f==0{goto a
}
fz=int32(*_u16(a,uint32(f)))
by=t<<2+i-4
ec=int32(int64(t)+int64(int32(1)))
aS: *_i32(a,uint32(by))=fz<<16
ed=1
ee=ec-ed
if ed<ee{by=by-4
ec=ee
goto aS
}
goto a
h:ev=2
bD=es
bE= -1
ax=l1
bF=et
bG=t
ay=ev
ew=eu
bH=i
bI=l1<<(uint(ev)%32)+d+68
aT:ex=1
J=ax+ex
bJ=d- -64+J<<2
ey= *_i32(a,uint32(bJ))
ez=ew<<(uint(ex)%32)-ey
if ez<0{goto a
}
if 0<ey{goto aU
}
eT=bD
eU=bE
eV=bF
eW=bG
eX=bH
aV:if J!=15{bD=eT
bE=eU
ax=J
bF=eV
bG=eW
ay=ay<<1
ew=ez
bH=eX
bI=bI+4
goto aT
}
goto a
aU:eA=1
eB=0-ay<<2
bK=J-l1
eC=eA<<(uint(bK)%32)
K=bD
az=bE
L=bF
aA=bG
N=bH
aW:O=L&(t-1)
if az!=O{goto aX
}
if i!=0{eN=az
aB=aA
bP=N
goto r
}
aC=K
aD=az
aE=aA
aF=N
s:P=eA<<(uint(ax)%32)
aY:if P&L!=0{P=int32(uint32(P)>>1)
goto aY
}
eR= *_i32(a,uint32(bJ))
bR=1
*_i32(a,uint32(bJ))=eR-bR
eS=(P-bR)&L+P
if bR<eR{K=aC
az=aD
L=eS
aA=aE
N=aF
goto aW
}
eT=aC
eU=aD
eV=eS
eW=aE
eX=aF
goto aV
r:eO=2
fE=int32(*_u16(a,uint32(f+K<<1)))
bQ=eB+bP+(aB<<(uint(eO)%32)+int32(uint32(L)>>(uint(l1)%32))<<(uint(eO)%32))
eP=aB
aZ: *_i32(a,uint32(bQ))=fE<<16|bK&255
eQ=eP-ay
if 0<eQ{bQ=bQ+eB
eP=eQ
goto aZ
}
aC=K+1
aD=eN
aE=aB
aF=bP
goto s
a0:bO=2
eL=i+O<<(uint(bO)%32)
fC=l1+eK
*_u8(a,uint32(eL))=uint8(fC)
eM=N+aA<<(uint(bO)%32)
fD=int32(uint32(eM-i)>>(uint(bO)%32))-O
*_u16(a,uint32(eL)+2)=uint16(fD)
eN=O
aB=bN
bP=eM
goto r
aX:if base.B2i32(ax==14)==0{goto a1
}
bN=eC
eK=bK
a2:if i!=0{goto a0
}
aC=K
aD=O
aE=bN
aF=N
goto s
a1:bL=bI
eD=eC
bM=J
a3:fB= *_i32(a,uint32(bL))
eE=eD-fB
if eE<=0{goto a4
}
eF=1
eG=15
eH=bM+eF
if eH!=eG{bL=bL+4
eD=eE<<(uint(eF)%32)
bM=eH
goto a3
}
eI=eG
a5:eJ=eI-l1
bN=int32(1)<<(uint(eJ)%32)
eK=eJ
goto a2
a4:eI=bM
goto a5
}
func Fn30187(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,o,p,q,c,d,r,s,t,u,v,h,w,x,y,z int32
var A,B,C,b,e,i,D,E,j,k,F,G,H,l,I,J int32
var n,f,K int32
var L int64
g=0
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
if l1<=0{f=g
goto a
}
c=l2
d=g
d:r= *_i32(a,uint32(l0)+64)
s= *_i32(a,uint32(l0)+56)
if r<s{goto e
}
f:u= *_i32(a,uint32(l0)+4)
if u!=0{goto g
}
h:v= *_i32(a,uint32(l0))
if v!=0{goto i
}
h=28238744
j:w= *_i32(a,uint32(h))
m.T0[w].(func(*base.Module,int32,int32))(m,l0,c)
a=m.M
x=m.ExcPending
if x!=0{goto k
}
y= *_i32(a,uint32(l0)+4)
if y!=0{goto b
}
z= *_i32(a,uint32(l0)+52)
A= *_i32(a,uint32(l0)+8)
if z*A<=0{goto b
}
B= *_i32(a,uint32(l0)+76)
C= *_i32(a,uint32(l0)+80)
b=B
e=C
i=0
l:D= *_i32(a,uint32(b))
E= *_i32(a,uint32(e))
*_i32(a,uint32(b))=D+E
j=4
k=i+1
F= *_i32(a,uint32(l0)+52)
G= *_i32(a,uint32(l0)+8)
if k<F*G{b=b+j
e=e+j
i=k
goto l
}
b:H= *_i32(a,uint32(l0)+60)
l=1
*_i32(a,uint32(l0)+60)=H+l
I= *_i32(a,uint32(l0)+24)
J= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+24)=I-J
n=d+l
if n!=l1{c=c+l3
d=n
goto d
}
f=l1
a:K=m.G0
m.G0=K+32
return f
c:base.Wasm_trap_unreachable()
for{}
e:t= *_i32(a,uint32(l0)+24)
if t<=0{f=d
goto a
}
goto f
g:L= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(l0)+76)=base.I64_rotl(L,int64(32))
goto h
i:h=28238748
goto j
k:return 0
}
func Fn30216(m*base.Module,l0 int32){a:=m.M
var c,q,r,s,t,u,v,n,w,d,e,f,g,h,i,j int32
var k,l,b,o,p,x int32
c=0
q=m.G0
r=m.G4
if q-r<65536{base.Wasm_trap_unreachable()
for{}
}else{s=m.G0
m.G0=s-32
t= *_i32(a,uint32(l0)+352)
u= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(u))
n=m.T0[v].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,8192)
a=m.M
w=m.ExcPending
if w!=0{return
}
*_i32(a,uint32(t)+20)=n
d=c
e=8421375
f=c
g=32768
h=c
i=c
j=c
k=c
l=c
for{b=l+n
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+uint32(_consts[173]))=k
*_i32(a,uint32(b)+uint32(_consts[174]))=j
*_i32(a,uint32(b)+uint32(_consts[175]))=e
*_i32(a,uint32(b)+uint32(_consts[84]))=i
*_i32(a,uint32(b+3072))=h
*_i32(a,uint32(b+2048))=g
o=1024
*_i32(a,uint32(b+o))=f
p=l+4
if p!=o{d=d+19595
e=e+32768
f=f+38470
g=g+7471
h=h-11059
i=i-21709
j=j-27439
k=k-5329
l=p
continue
}
break
break
}
x=m.G0
m.G0=x+32
return
}
}
func Fn30448(m*base.Module,l0 int32){a:=m.M
var b,k,l,n,o,p,q,r,s,t,u,v,w,x,y,h int32
var z,A,B,C,c,d,e,f,g,i,j int32
b= *_i32(a,uint32(l0)+456)
k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(k))
n=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,16384)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+20)=n
p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(p))
r=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,16384)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+24)=r
t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t))
v=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,16384)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+28)=v
x= *_i32(a,uint32(l0)+4)
y= *_i32(a,uint32(x))
h=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,16384)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+32)=h
A= *_i32(a,uint32(b)+28)
B= *_i32(a,uint32(b)+24)
C= *_i32(a,uint32(b)+20)
c=0
d= -188139520
e= -237801472
f=95850496
g=46223360
b:i=16
*_i32(a,uint32(c+C))=d>>(uint(i)%32)
*_i32(a,uint32(c+A))=f
*_i32(a,uint32(c+B))=e>>(uint(i)%32)
*_i32(a,uint32(c+h))=g
j=c+4
if j!=16384{c=j
d=d+91881
e=e+116130
f=f-46802
g=g-22554
goto b
}
return
a:return
}
func Fn30499(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var z,A,B,C,b,n,o,f,g,p,D,h,c,q,i,r int32
var E,F,G,H,d,s,e,t,I,j,k,u,v,l,w,x int32
var y,J,K,L,N,O int32
if l2<l4{goto b
}
b=l1
n=l2
c:o= -1
f=n-l4
g=int32(int64(o<<(uint(l4)%32))^int64(o))&int32(uint32(b)>>(uint(f)%32))
p=l3+l4<<2
D= *_i32(a,uint32(p))
if D<g{goto d
}
u=b
v=f
l=l4
w=g
e: *_i32(a,uint32(l0)+12)=v
*_i32(a,uint32(l0)+8)=u
if 17<=l{goto f
}
L= *_i32(a,uint32(l3+l<<2+72))
N= *_i32(a,uint32(l3)+144)
O=int32(*_u8(a,uint32(L+(N+w)+17)))
return O
b:z=Fn30498(m,l0,l1,l2,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto g
}
B= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(l0)+8)
b=C
n=B
goto c
a:return 0
g:return-1
d:h=b
c=f
q=l4
i=p+4
r=g
h:if c<=0{goto i
}
d=h
s=c
j:e=1
t=q+e
I= *_i32(a,uint32(i))
j=s-e
k=int32(uint32(d)>>(uint(j)%32))&e|r<<(uint(e)%32)
if I<k{h=d
c=j
q=t
i=i+4
r=k
goto h
}
u=d
v=j
l=t
w=k
goto e
i:E=Fn30498(m,l0,h,c,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{G= *_i32(a,uint32(l0)+12)
H= *_i32(a,uint32(l0)+8)
d=H
s=G
goto j
}
return-1
f:x= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(x))
*_i32(a,uint32(y)+20)=118
J= *_i32(a,uint32(y)+4)
m.T0[J].(func(*base.Module,int32,int32))(m,x,-1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return 0
}
func Fn31433(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,f,k,u,g,v,w,x,l,n,o,p,c,d,q int32
var r,s,h,b,y,z,e,t,A int32
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+4)
f=j>>6
k= *_i32(a,uint32(l1)+4)
if f<k{goto b
}
u= *_i32(a,uint32(l1)+12)
if u<=f{goto b
}
g=i>>6
v= *_i32(a,uint32(l1)+8)
if g<v{goto c
}
b:w= *_i32(a,uint32(l1)+24)
e=w
a: *_i32(a,uint32(l1)+28)=e
t=2
*_i32(a,uint32(l1)+44)=j<<(uint(t)%32)
*_i32(a,uint32(l1)+40)=i<<(uint(t)%32)
A= *_i32(a,uint32(l1)+16)
return A
c:x= *_i32(a,uint32(l1)+36)
l=x+(f-k)<<2
n= *_i32(a,uint32(l))
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(l1))
if g<p{goto d
}
c=g
e:if o<=c{goto f
}
h=l
g:b= *_i32(a,uint32(l1)+32)
y= *_i32(a,uint32(l1)+24)
if b==y{goto h
}
*_i32(a,uint32(l1)+32)=b+16
z= *_i32(a,uint32(h))
*_i32(a,uint32(b)+12)=z
*_i32(a,uint32(b))=c
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(h))=b
e=b
goto a
d:c=p-1
goto e
f:d=n
q=o
i:if c==q{e=d
goto a
}
r= *_i32(a,uint32(d)+12)
s= *_i32(a,uint32(r))
if s<=c{d=r
q=s
goto i
}
h=d+12
goto g
h: *_i32(a,uint32(l1)+16)=98
e=b
goto a
}
func Fn31525(m*base.Module,l0 int32){a:=m.M
var f,b,d,v,j,w,x,g,k,y,c,h,l,i,n,o int32
var p,z,q,A,B,C,D,r,E,s,e,t,u,F,G,H int32
f=0
b= *_i32(a,uint32(l0)+20)
if b==f{goto b
}
d=int32(*_u16(a,uint32(b)))
if 2<=uint32(d){goto d
}
if d!=0{g=f
goto c
}
x=int32(*_u16(a,uint32(b)+2))
c=x
h=f
l=1
e:i=c&65535
if uint32(i)<2{e=c
goto a
}
n= *_i32(a,uint32(b)+4)
o=3
p=n+h<<(uint(o)%32)
z= *_i32(a,uint32(p))
q=n+i<<(uint(o)%32)
A= *_i32(a,uint32(q-8))
if z!=A{e=c
goto a
}
B= *_i32(a,uint32(p)+4)
C= *_i32(a,uint32(q-4))
if B!=C{e=c
goto a
}
D= *_i32(a,uint32(b)+8)
r=1
E=int32(*_u8(a,uint32(D+i-r)))
if E!=r{e=c
goto a
}
s=c-1
*_u16(a,uint32(b)+2)=uint16(s)
e=s
a:if l!=0{goto b
}
t=e&65535-1
if t==h{goto f
}
H= *_i32(a,uint32(b)+12)
*_u16(a,uint32(H+d<<1-2))=uint16(t)
b:return
c:k=int32(*_u16(a,uint32(b)+2))
if g!=k{c=k
h=g
l=f
goto e
}
y=d-1
*_u16(a,uint32(b))=uint16(y)
return
d:v= *_i32(a,uint32(b)+12)
j=1
w=int32(*_u16(a,uint32(v+d<<(uint(j)%32)-4)))
g=w+j
goto c
f:u=1
F=e-u
*_u16(a,uint32(b)+2)=uint16(F)
G=d-u
*_u16(a,uint32(b))=uint16(G)
return
}
func Fn31710(m*base.Module,l0 int32,l1 float64,l2 int32)int32{a:=m.M
var c,n,o,p,b,q,r,g,h,s,e,t,i,u,v,w int32
var x,y,z,d,A,B,C,j int32
var k,l,f float64
c=0
n= *_i32(a,uint32(l2))
if n<=c{goto d
}
j=c
e:return j
d:o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+12)
b=m.T0[p].(func(*base.Module,int32)int32)(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if b==0{goto f
}
r= *_i32(a,uint32(l2))
if 0<r{d=c
goto a
}
k=float64(1.838821689216e+17)
if base.F64_gt(l1,k)!=0{goto g
}
l=float64(-1.84303902528e+17)
if base.F64_lt(l1,l)!=0{goto h
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(l1)&9223372036854775807){goto i
}
s=int32(*_u8(a,uint32(b)+140))
f=l1
e=s
c: *_f64(a,uint32(b)+128)=f
t=e&240|9
*_u8(a,uint32(b)+140)=uint8(t)
i=0
base.MemoryFill(m,b+4,i,int32(120))
u=2
*_u8(a,uint32(b)+124)=uint8(u)
v= *_i32(a,uint32(l2))
if i<v{d=c
goto a
}
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(w)+108)
y=m.T0[x].(func(*base.Module,int32)int32)(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
d=y
a:A= *_i32(a,uint32(b))
B= *_i32(a,uint32(A)+4)
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C==0{j=d
goto e
}
b:return 0
f: *_i32(a,uint32(l2))=7
return 0
i: *_i32(a,uint32(l2))=1
d=c
goto a
g:g=int32(*_u8(a,uint32(b)+140))
if g&16!=0{f=k
e=g
goto c
}
*_i32(a,uint32(l2))=1
d=c
goto a
h:h=int32(*_u8(a,uint32(b)+140))
if h&16!=0{f=l
e=h
goto c
}
*_i32(a,uint32(l2))=1
d=c
goto a
}
func Fn32144(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var k,O,v,b,P,c,Q,R,d,S,w,T,l,e,U,x int32
var V,f,g,W,y,X,n,h,Y,z,Z,i,A,B,C,o int32
var aa,D,p,E,ab,F,G,ac,q,H,ad,I,j,ae,J,K int32
var r,s,t,u,L,N,af,ag,ah int32
k=0
O=m.G0
v=16
b=O-v
m.G0=b
*_i32(a,uint32(b)+12)=l0
P=m.G0
c=P-v
m.G0=c
*_i32(a,uint32(c)+12)=l0
Q= *_i32(a,uint32(l6))
if k<Q{o=k
goto a
}
R=Fn34595(m,l0,719162,c+12)
a=m.M
if R!=0{goto d
}
d= *_i32(a,uint32(c)+12)
if 0<=d{goto e
}
w= -1
T=base.I32_div_u_s(d^w,int32(146097))
l=T^w
f:e=l*-146097+d
if 0<=e{goto g
}
x= -1
V=base.I32_div_u_s(e^x,int32(36524))
f=V^x
h:g=f*-36524+e
if 0<=g{goto i
}
y= -1
X=base.I32_div_u_s(g^y,int32(1461))
n=X^y
j:h=n*-1461+g
if 0<=h{goto k
}
z= -1
Z=base.I32_div_u_s(h^z,int32(365))
i=Z^z
l:A=4
B=base.B2i32(f!=A)&base.B2i32(i!=A)
if B!=0{goto m
}
C=366
n: *_u16(a,uint32(l5))=uint16(C)
o=f*100+l*400+n<<2+i+B
a:m.G0=c+16
*_i32(a,uint32(l1))=o
aa= *_i32(a,uint32(l6))
if 0<aa{goto b
}
D=l0+719162
*_i32(a,uint32(b+12))=D
if 0^base.B2i32(D<l0)!=0{goto o
}
p=0
E=1
ab= *_i32(a,uint32(b)+12)
F=base.I32_rem_s(ab+E,int32(7))
if F<p{goto p
}
G=E
q:ac=G+F
*_u8(a,uint32(l4))=uint8(ac)
q= *_i32(a,uint32(l1))
if q&3!=0{goto r
}
ad=base.I32_rem_s(q,int32(100))
if ad!=0{goto s
}
j=int32(*_i16(a,uint32(l5)))
ae=base.I32_rem_s(q,int32(400))
if ae!=0{goto t
}
J=j
K=base.B2i32(60<j)
u:r=12
s=K
t=J
u=1
c:if s!=0{goto v
}
L=0
w:N=base.I32_div_s((L+t)*12-6,int32(367))
*_u8(a,uint32(l2))=uint8(N)
af=int32(*_u8(a,uint32(l5)))
ag=int32(*_u8(a,uint32(r<<1+N<<24>>23)+uint32(_consts[176])))
ah=af-ag
*_u8(a,uint32(l3))=uint8(ah)
b:m.G0=b+16
return
d: *_i32(a,uint32(l6))=1
o=k
goto a
e:S=base.I32_div_u_s(d,int32(146097))
l=S
goto f
g:U=base.I32_div_u_s(e,int32(36524))
f=U
goto h
i:W=base.I32_div_u_s(g,int32(1461))
n=W
goto j
k:Y=base.I32_div_u_s(h,int32(365))
i=Y
goto l
m:C=i*65171+h+1
goto n
o: *_i32(a,uint32(l6))=1
goto b
p:G=8
goto q
r:H=int32(*_i16(a,uint32(l5)))
r=p
s=base.B2i32(59<H)
t=H
u=2
goto c
s:I=int32(*_i16(a,uint32(l5)))
J=I
K=base.B2i32(60<I)
goto u
t:r=p
s=base.B2i32(59<j)
t=j
u=2
goto c
v:L=u
goto w
}
func Fn32396(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,j,k,l,n,d,o,b,e,p,q,r,c,i,s,t int32
var f,u,v,w int32
var g,x,y,z int64
var A float64
h=0
if l0!=l1{goto b
}
c:return l0
b:j=int32(*_u8(a,uint32(l0)+56))
if j==1{goto d
}
e:g=0
*_i64(a,uint32(l0)+48)=g
d=0
*_i32(a,uint32(l0)+44)=d
*_i32(a,uint32(l0)+32)=d
*_i64(a,uint32(l0)+24)=g
*_u8(a,uint32(l0)+17)=uint8(d)
*_i64(a,uint32(l0)+8)=g
o=int32(*_u8(a,uint32(l1)+56))
if o==1{goto f
}
x= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(l0)+48)=x
t= *_i32(a,uint32(l1)+12)
f=t
a: *_i32(a,uint32(l0)+12)=f
u=int32(*_u8(a,uint32(l1)+4))
*_u8(a,uint32(l0)+4)=uint8(u)
v= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=v
A= *_f64(a,uint32(l1)+24)
*_f64(a,uint32(l0)+24)=A
y= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l0)+32)=y
w=int32(*_u16(a,uint32(l1)+16))
*_u16(a,uint32(l0)+16)=uint16(w)
z= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(l0)+40)=z
goto c
d:k= *_i32(a,uint32(l0)+48)
Fn34280(m,k)
a=m.M
l=m.ExcPending
if l==0{n=0
*_u8(a,uint32(l0)+56)=uint8(n)
goto e
}
g:return 0
f:b= *_i32(a,uint32(l1)+12)
if b==0{goto h
}
e=Fn34278(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto g
}
*_i32(a,uint32(l0)+52)=b
*_i32(a,uint32(l0)+48)=e
if b!=0{goto i
}
j:q=1
*_u8(a,uint32(l0)+56)=uint8(q)
r= *_i32(a,uint32(l1)+12)
c=r
i=e
k:if c==0{f=c
goto a
}
s= *_i32(a,uint32(l1)+48)
base.MemoryCopy(m,i,s,c)
f=c
goto a
h:c=h
i=h
goto k
i:base.MemoryFill(m,e,int32(0),b)
goto j
}
func Fn32476(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,c,r,d,f,s,j,g,k,l,t,u,v,w,x,e int32
var y,z,n,b,o,A,B,p,C,h int32
var q int64
_=A
i=0
c= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0))
if c==r{goto e
}
f:e=Fn34278(m,72)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if e!=0{goto g
}
b:p= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=p+1
C= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(C+p<<2))=e
h=e
c:return h
e:if c==8{goto h
}
d=c<<1
i:if d<=0{h=i
goto c
}
f=Fn34278(m,d<<2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if f==0{h=i
goto c
}
if c<=0{goto d
}
j= *_i32(a,uint32(l0)+8)
if c<j{goto j
}
g=j
k:if g<d{goto l
}
k=d
m:l=k<<2
if l==0{goto d
}
t= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,f,t,l)
d:u=int32(*_u8(a,uint32(l0)+12))
if u!=0{goto n
}
o:x=1
*_u8(a,uint32(l0)+12)=uint8(x)
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+4)=f
goto f
h:d=32
goto i
a:return 0
j:g=c
goto k
l:k=g
goto m
n:v= *_i32(a,uint32(l0)+4)
Fn34280(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto o
g:z= *_i32(a,uint32(l1))
*_i32(a,uint32(e))=z
n=8
b=e+n
q=0
*_i64(a,uint32(b)+56)=q
o=0
*_i32(a,uint32(b)+52)=o
*_u8(a,uint32(b)+16)=uint8(o)
*_i32(a,uint32(b)+12)=n
*_i64(a,uint32(b))=q
*_i32(a,uint32(b)+8)=e+28
A=Fn32463(m,b,l2,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn33225(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,n,o,p,q,r,s,t,b,u,j,v,c,d,w,k int32
var e,x,y,z,A,l,B,C int32
var f,g,h int64
i=l1
*_i32(a,uint32(l0))=25879196
n=Fn34499(m,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
*_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=n
p=Fn35894(m,l0+20,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn35904(m,l0+40,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn35870(m,l0+60,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=l0+84
f=0
*_i64(a,uint32(b)+24)=f
u=0
*_u8(a,uint32(b)+20)=uint8(u)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=l0+136
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
j=0
*_i32(a,uint32(l0)+300)=j
v=2
*_u16(a,uint32(l0)+240)=uint16(v)
*_i32(a,uint32(l0)+236)=26254004
c=l0+304
g=0
*_i64(a,uint32(c)+24)=g
*_u8(a,uint32(c)+20)=uint8(j)
*_i64(a,uint32(c)+12)=4294967321
*_i64(a,uint32(c)+32)=g
*_i64(a,uint32(c)+40)=g
*_i64(a,uint32(c)+48)=4785074604081152
*_i32(a,uint32(c)+8)=l0+356
*_i32(a,uint32(c)+4)=26253776
*_i32(a,uint32(c))=26253720
d=l0+456
h=0
*_i64(a,uint32(d)+24)=h
w=0
*_u8(a,uint32(d)+20)=uint8(w)
*_i64(a,uint32(d)+12)=4294967321
*_i64(a,uint32(d)+32)=h
*_i64(a,uint32(d)+40)=h
*_i64(a,uint32(d)+48)=4785074604081152
*_i32(a,uint32(d)+8)=l0+508
*_i32(a,uint32(d)+4)=26253776
*_i32(a,uint32(d))=26253720
*_i64(a,uint32(l0)+612)=0
k=0
*_u8(a,uint32(l0)+610)=uint8(k)
*_u8(a,uint32(l0)+609)=uint8(i)
*_u8(a,uint32(l0)+608)=uint8(k)
if i!=0{goto b
}
e= *_i32(a,uint32(l0)+24)
if-1<=e{goto d
}
c:y=Fn35902(m,p,e+1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto b
}
A= *_i32(a,uint32(l0)+24)
l=A
e:B= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(B+l<<2))=0
C= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=C+1
b: *_i32(a,uint32(s)+16)=21501
return l0
a:return 0
d:x= *_i32(a,uint32(l0)+28)
if e<x{l=e
goto e
}
goto c
goto c
}
func Fn33290(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32){a:=m.M
var j,k,l,c,n,d,o,f,p,b,q,g,r,s,t,u int32
var v,w,x,y,z,A,B,C,i,h,D,E int32
var e int64
_,_=v,A
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
c=l-112
m.G0=c
n= *_i32(a,uint32(l4))
if 0<n{goto b
}
if l1==int64(-9223372036854775807-1){goto d
}
C= *_i32(a,uint32(l3)+8)
i=int32(*_i16(a,uint32(l3)+4))
if i<0{goto e
}
h=i>>5
f:Fn32966(m,l2,l1,l3,h,0,l4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn33291(m,l0,h,l3,l4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=c+112
return
c:base.Wasm_trap_unreachable()
for{}
d:d=Fn32779(m,l0+128,1,l4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if d==0{goto b
}
f=Fn32037(m,c+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+12)=0
*_i64(a,uint32(c)+4)=4294967295
*_i32(a,uint32(c))=25842244
b=Fn34278(m,64)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto g
}
e=0
*_i64(a,uint32(b)+8)=e
g=0
*_u8(a,uint32(b)+4)=uint8(g)
*_u16(a,uint32(b)+16)=uint16(g)
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+48)=e
*_u16(a,uint32(b)+56)=uint16(g)
*_i32(a,uint32(b))=25855028
Fn32409(m,b,int64(-9223372036854775807-1))
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn32058(m,f,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(d))
u= *_i32(a,uint32(t)+20)
v=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,f,l3,c,l4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h:x= *_i32(a,uint32(d))
y= *_i32(a,uint32(x)+4)
m.T0[y].(func(*base.Module,int32))(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn32044(m,f)
a=m.M
B=m.ExcPending
if B==0{goto b
}
a:return
g: *_i32(a,uint32(l4))=7
goto h
e:h=C
goto f
}
func Fn33434(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,g,h,i,j,k,l,n,e,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,b int32
c=0
if l0==l1{goto b
}
f= *_i32(a,uint32(l0))
d=4
g= *_i32(a,uint32(f-d))
h= *_i32(a,uint32(g)+4)
i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(i-d))
k= *_i32(a,uint32(j)+4)
if h!=k{goto c
}
l= *_i32(a,uint32(l0)+96)
n= *_i32(a,uint32(l1)+96)
if l!=n{b=c
goto a
}
e=int32(*_u8(a,uint32(l0)+100))
o=int32(*_u8(a,uint32(l1)+100))
if e!=o{b=c
goto a
}
if e==0{goto d
}
p= *_i32(a,uint32(l0)+112)
q= *_i32(a,uint32(l1)+112)
if p!=q{b=c
goto a
}
r= *_i32(a,uint32(l0)+104)
s= *_i32(a,uint32(l1)+104)
if r!=s{b=c
goto a
}
t=int32(*_u8(a,uint32(l0)+68))
u=int32(*_u8(a,uint32(l1)+68))
if t!=u{b=c
goto a
}
v=int32(*_u8(a,uint32(l0)+69))
w=int32(*_u8(a,uint32(l1)+69))
if v!=w{b=c
goto a
}
x=int32(*_u8(a,uint32(l0)+70))
y=int32(*_u8(a,uint32(l1)+70))
if x!=y{b=c
goto a
}
z= *_i32(a,uint32(l0)+72)
A= *_i32(a,uint32(l1)+72)
if z!=A{b=c
goto a
}
B= *_i32(a,uint32(l0)+76)
C= *_i32(a,uint32(l1)+76)
if B!=C{b=c
goto a
}
D= *_i32(a,uint32(l0)+108)
E= *_i32(a,uint32(l1)+108)
if D!=E{b=c
goto a
}
F=int32(*_u8(a,uint32(l0)+84))
G=int32(*_u8(a,uint32(l1)+84))
if F!=G{b=c
goto a
}
H=int32(*_u8(a,uint32(l0)+85))
I=int32(*_u8(a,uint32(l1)+85))
if H!=I{b=c
goto a
}
J=int32(*_u8(a,uint32(l0)+86))
K=int32(*_u8(a,uint32(l1)+86))
if J!=K{b=c
goto a
}
L= *_i32(a,uint32(l0)+88)
N= *_i32(a,uint32(l1)+88)
if L!=N{b=c
goto a
}
O= *_i32(a,uint32(l0)+80)
P= *_i32(a,uint32(l1)+80)
if O!=P{b=c
goto a
}
Q= *_i32(a,uint32(l0)+92)
R= *_i32(a,uint32(l1)+92)
b=base.B2i32(Q==R)
a:return b
b:return 1
c:return 0
d:return 1
}
func Fn34067(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,b,k,r,s,l,t,d,e,u,v,w,f,g,n,o int32
var h,x,p,y,i,c,z,A,B,C,j int32
_=u
q=m.G0
b=q-16
m.G0=b
k=l0+220
r= *_i32(a,uint32(l0)+56)
s=int32(*_u16(a,uint32(r)+1110))
l=s-1
t= *_i32(a,uint32(l0)+228)
d=int32(*_i16(a,uint32(l0)+224))
if d<0{goto d
}
e=d>>5
e:if e<l1{goto b
}
n=d
o=e
f:h=l1-1
if uint32(h)<uint32(o){goto g
}
i=65535
h:if i!=l&65535{j=i
goto c
}
c=int32(*_u16(a,uint32(l0)+308))
z=int32(*_u16(a,uint32(l0)+310))
if uint32(z)<=uint32(c){goto i
}
A=c+1
*_u16(a,uint32(l0)+308)=uint16(A)
Fn35878(m,l0+140,0,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn35556(m,k,h,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=c
c:m.G0=b+16
return j
d:e=t
goto e
b: *_u16(a,uint32(b)+14)=uint16(l)
u=Fn35502(m,k,b+14,0,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+228)
f=int32(*_i16(a,uint32(l0)+224))
if f<0{goto j
}
g=f>>5
k:if g<l1{goto b
}
n=f
o=g
goto f
a:return 0
j:g=w
goto k
g:x= *_i32(a,uint32(l0)+236)
if n&2!=0{goto l
}
p=x
m:y=int32(*_u16(a,uint32(h<<1+p)))
i=y
goto h
l:p=l0+226
goto m
i: *_i32(a,uint32(l2))=65565
j=0
goto c
}
func Fn34195(m*base.Module)int32{a:=m.M
var j,k,l,e,n,f,o,g,p,b,q,r,s,h,c,t int32
var u,v,d,w,x,y,i,z int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
e= *(*int32)(unsafe.Add(a,_consts[177]))
if e!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[178]))=0
f= *(*int32)(unsafe.Add(a,_consts[179]))
if f!=0{goto f
}
g: *(*int32)(unsafe.Add(a,_consts[180]))=0
g= *(*int32)(unsafe.Add(a,_consts[181]))
if g!=0{goto h
}
i:b= *(*int32)(unsafe.Add(a,_consts[182]))
if b!=0{goto j
}
k:h=0
*(*int32)(unsafe.Add(a,_consts[183]))=h
*(*int32)(unsafe.Add(a,_consts[182]))=h
c= *(*int32)(unsafe.Add(a,_consts[184]))
if c!=0{goto l
}
m: *(*int32)(unsafe.Add(a,_consts[184]))=0
d= *(*int32)(unsafe.Add(a,_consts[185]))
if d!=0{goto n
}
b:i=0
*(*int32)(unsafe.Add(a,_consts[186]))=i
*(*int32)(unsafe.Add(a,_consts[185]))=i
z=m.G0
m.G0=z+32
return 1
c:base.Wasm_trap_unreachable()
for{}
d:Fn35245(m,e)
a=m.M
n=m.ExcPending
if n==0{*(*int32)(unsafe.Add(a,_consts[177]))=0
goto e
}
a:return 0
f:Fn35245(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[179]))=0
goto g
h:Fn35245(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[181]))=0
goto i
j:q= *_i32(a,uint32(b))
r= *_i32(a,uint32(q)+4)
m.T0[r].(func(*base.Module,int32))(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto k
l:t= *_i32(a,uint32(c))
u= *_i32(a,uint32(t)+4)
m.T0[u].(func(*base.Module,int32))(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto m
n:w= *_i32(a,uint32(d))
x= *_i32(a,uint32(w)+4)
m.T0[x].(func(*base.Module,int32))(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
goto b
}
func Fn34658(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,b,k,l,n,o,f,p,c,q,r,s,g,t int32
var u,v,d,w,x,y,e,z,A,B,C,D,E,F,G int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
*_i32(a,uint32(l0))=25985636
b= *_i32(a,uint32(l0)+260)
if b==l0+264{goto b
}
if b==0{goto b
}
k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b: *_i32(a,uint32(l0)+260)=0
Fn35801(m,l0+112)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f= *_i32(a,uint32(l0)+224)
if f!=0{goto e
}
f:c= *_i32(a,uint32(l0)+240)
if c!=0{goto g
}
h: *_i32(a,uint32(l0)+240)=0
g= *_i32(a,uint32(l0)+244)
if g!=0{goto i
}
j: *_i32(a,uint32(l0)+244)=0
d= *_i32(a,uint32(l0)+248)
if d!=0{goto k
}
l: *_i32(a,uint32(l0)+248)=0
e= *_i32(a,uint32(l0)+252)
if e!=0{goto m
}
c: *_i32(a,uint32(l0)+252)=0
C= *_i32(a,uint32(l0)+292)
Fn34280(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+292)=0
E=Fn34215(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=m.G0
m.G0=G+32
return E
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:Fn34698(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+224)=0
goto f
g:q= *_i32(a,uint32(c))
r= *_i32(a,uint32(q)+4)
m.T0[r].(func(*base.Module,int32))(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto h
i:t=Fn34686(m,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn33742(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto j
k:w= *_i32(a,uint32(d))
x= *_i32(a,uint32(w)+4)
m.T0[x].(func(*base.Module,int32))(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto l
m:z= *_i32(a,uint32(e))
A= *_i32(a,uint32(z)+4)
m.T0[A].(func(*base.Module,int32))(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
goto c
}
func Fn34781(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,I,p,b,J,K,w,L,q,c,i,x,f,N,j,r int32
var O,y,k,g,l,P,Q,s,R,n,t,z,A,B,C,D int32
var E,F,e,S,u,v,T,G,o,U,H,V,d,W,X int32
_=W
h=0
I=m.G0
p=I+ -64
m.G0=p
b=Fn35514(m,p,l1)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
Fn34747(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
w=int32(*_u16(a,uint32(l0)+76))
if w&1!=0{goto d
}
L= *_i32(a,uint32(l0)+80)
q=base.I32_extend16_s(w)
if q<0{goto e
}
c=q>>5
f:if c<0{d=h
goto a
}
i=c&(c>>31)
x=c-i
if uint32(c)<uint32(x){goto g
}
f=x
h:if f==0{d=h
goto a
}
N= *_i32(a,uint32(l0)+88)
if q&2!=0{goto i
}
j=N
j:r=0
O= *_i32(a,uint32(b)+8)
y=int32(*_i16(a,uint32(b)+4))
if y<r{goto k
}
k=y>>5
l:g= -1
if f==0{e=g
goto b
}
if i<0{e=g
goto b
}
if j==0{e=g
goto b
}
l=int32(*_i16(a,uint32(b)+4))
if l&1!=0{e=g
goto b
}
if f<0{goto m
}
n:Q= *_i32(a,uint32(b)+16)
if l&2!=0{goto o
}
s=Q
p:R= *_i32(a,uint32(b)+8)
if l<0{goto q
}
n=l>>5
r:if r<n{goto s
}
t=n
t:z=n-t
if k<z{goto u
}
A=z
v:B=0
if B<=k{goto w
}
C=B
x:D=1
E=Fn35764(m,s+t<<1,C,j+i<<(uint(D)%32),f)
a=m.M
if E!=0{goto y
}
F= -1
z:e=F
b:if e!=0{d=h
goto a
}
S= *_i32(a,uint32(b)+8)
u=int32(*_i16(a,uint32(b)+4))
if u<0{goto A
}
v=u>>5
B:T= *_i32(a,uint32(l0)+80)
G=int32(*_i16(a,uint32(l0)+76))
if G<0{goto C
}
o=G>>5
D:if v==o{d=1
goto a
}
if uint32(v)<=uint32(o){d=0
goto a
}
U= *_i32(a,uint32(b)+16)
if u&2!=0{goto E
}
H=U
F:V=int32(*_u16(a,uint32(o<<1+H)))
d=base.B2i32(V==95)
a:W=Fn35521(m,b)
a=m.M
X=m.ExcPending
if X==0{m.G0=p- -64
return d
}
c:return 0
d:d=h
goto a
e:c=L
goto f
g:f=c
goto h
i:j=l0+78
goto j
k:k=O
goto l
m:P=int32(*_u16(a,uint32(j+i<<1)))
if P==0{e=g
goto b
}
goto n
o:s=b+6
goto p
q:n=R
goto r
s:t=r
goto t
u:A=k
goto v
w:C=A
goto x
y:F=(E-s)>>(uint(D)%32)
goto z
A:v=S
goto B
C:o=T
goto D
E:H=b+6
goto F
}
func Fn35245(m*base.Module,l0 int32){a:=m.M
var w,x,y,g,z,A,h,i,j,c,k,l,d,e,f,B int32
var n,o,p,q,C,r,s,D,t,u,v,b,E,F,G,H int32
w=m.G0
x=m.G4
if w-x<65536{goto f
}
y=m.G0
m.G0=y-32
if l0==0{goto c
}
g= *_i32(a,uint32(l0))
if g!=0{goto g
}
h:F=int32(*_u8(a,uint32(l0)+49))
if F==0{goto c
}
Fn34280(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:H=m.G0
m.G0=H+32
return
f:base.Wasm_trap_unreachable()
for{}
g:z= *_i32(a,uint32(l0)+16)
if z==0{goto i
}
j:h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+28)
if i<=0{b=h
goto b
}
j=h
c=0
k=i
k:l=j
d=c*12
e=c
l:f=l+d
B= *_i32(a,uint32(f))
if B<0{goto m
}
p= *_i32(a,uint32(l0)+16)
if p==0{goto d
}
q= *_i32(a,uint32(f+8))
if q==0{goto d
}
m.T0[p].(func(*base.Module,int32))(m,q)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d:r= *_i32(a,uint32(l0)+20)
if r==0{goto e
}
s= *_i32(a,uint32(f+4))
if s==0{goto e
}
m.T0[r].(func(*base.Module,int32))(m,s)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e:t= *_i32(a,uint32(l0))
u=e+1
v= *_i32(a,uint32(l0)+28)
if u<v{j=t
c=u
k=v
goto k
}
b=t
b:Fn34280(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0))=0
goto h
i:A= *_i32(a,uint32(l0)+20)
if A==0{b=g
goto b
}
goto j
m:n= *_i32(a,uint32(l0))
o=e+1
if o<k{l=n
d=d+12
e=o
goto l
}
b=n
goto b
a:return
}
func Fn35275(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,g,h,i,j,k,l,n,o,p,q,r,s,t int64
var u,b,c int32
if l0!=0{goto b
}
c:return
b:if l1==0{goto a
}
if l2< -1{goto a
}
d= *(*int64)(unsafe.Add(a,_consts[195]))
*_i64(a,uint32(l0))=d
e= *(*int64)(unsafe.Add(a,_consts[196]))
*_i64(a,uint32(l0)+56)=e
f= *(*int64)(unsafe.Add(a,_consts[197]))
*_i64(a,uint32(l0)+48)=f
g= *(*int64)(unsafe.Add(a,_consts[198]))
*_i64(a,uint32(l0)+40)=g
h= *(*int64)(unsafe.Add(a,_consts[199]))
*_i64(a,uint32(l0)+32)=h
i= *(*int64)(unsafe.Add(a,_consts[200]))
*_i64(a,uint32(l0)+24)=i
j= *(*int64)(unsafe.Add(a,_consts[201]))
*_i64(a,uint32(l0)+16)=j
k= *(*int64)(unsafe.Add(a,_consts[202]))
*_i64(a,uint32(l0)+8)=k
*_i32(a,uint32(l0))=l1
if l2<0{goto d
}
b=l2
e: *_i32(a,uint32(l0)+16)=b
if 2<=b{goto f
}
c=b
g: *_i32(a,uint32(l0)+4)=c
return
a:l= *(*int64)(unsafe.Add(a,_consts[187]))
*_i64(a,uint32(l0)+56)=l
n= *(*int64)(unsafe.Add(a,_consts[188]))
*_i64(a,uint32(l0)+48)=n
o= *(*int64)(unsafe.Add(a,_consts[189]))
*_i64(a,uint32(l0)+40)=o
p= *(*int64)(unsafe.Add(a,_consts[190]))
*_i64(a,uint32(l0)+32)=p
q= *(*int64)(unsafe.Add(a,_consts[191]))
*_i64(a,uint32(l0)+24)=q
r= *(*int64)(unsafe.Add(a,_consts[192]))
*_i64(a,uint32(l0)+16)=r
s= *(*int64)(unsafe.Add(a,_consts[193]))
*_i64(a,uint32(l0)+8)=s
t= *(*int64)(unsafe.Add(a,_consts[194]))
*_i64(a,uint32(l0))=t
goto c
d:u=Fn37997(m,l1)
a=m.M
b=u
goto e
f:c= -1
goto g
}
func Fn35533(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,g,h,b,c,d,i,j,k,e,l,f int32
n= *_i32(a,uint32(l0)+16)
o=int32(*_u16(a,uint32(l0)+4))
if o&2!=0{goto b
}
g=n
c:h=l2<<1
b=0
if h==b{f=b
goto a
}
c=g
d=l1
i=h
d:j=int32(*_u8(a,uint32(c)))
k=int32(*_u8(a,uint32(d)))
if j==k{goto e
}
f=j-k
a:return base.B2i32(f==0)
b:g=l0+6
goto c
e:e=1
l=i-e
if l!=0{c=c+e
d=d+e
i=l
goto d
}
f=b
goto a
}
func Fn35535(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var o,E,f,e,p,q,g,r,s,t,a,F,u,h,i,v int32
var G,c,H,j,k,w,x,l,y,n,z,A,B,C,D,d int32
o=int32(*(*uint16)(unsafe.Add(b,uint32(l0)+4)))
if o&1!=0{d=255
goto a
}
E= *(*int32)(unsafe.Add(b,uint32(l0)+8))
f=base.I32_extend16_s(o)
if f<0{goto b
}
e=f>>5
c:if l1<e{goto d
}
p=e
e:q=0
if q<=l1{goto f
}
g=q
g:r=e-g
if l2<r{goto h
}
s=r
i:t=0
if t<=l2{goto j
}
a=t
k:if l3==0{goto l
}
F= *(*int32)(unsafe.Add(b,uint32(l0)+16))
u=l4<<1
h=l3+u
if l5<0{goto m
}
c=l5
n:H=base.B2i32(a<c)
j=base.B2i32(c<a)-H
if a<c{goto o
}
k=c
p:if k<=0{d=j
goto a
}
if f&2!=0{goto q
}
w=F
r:x=g<<1+w
if x==h{d=j
goto a
}
l=x
y=k+1
n=h
s:z=int32(*(*uint16)(unsafe.Add(b,uint32(l))))
A=int32(*(*uint16)(unsafe.Add(b,uint32(n))))
if z==A{goto t
}
d=int32(uint32(z-A)>>15)|1
a:return base.I32_extend8_s(d)
b:e=E
goto c
d:p=l1
goto e
f:g=p
goto g
h:s=l2
goto i
j:a=s
goto k
l:return base.I32_extend8_s(base.B2i32(a!=0))
m:i=0
u:v=i+2
G=int32(*(*uint16)(unsafe.Add(b,uint32(h+u+i))))
if G!=0{i=v
goto u
}
c=(v-2)>>1
goto n
o:k=a
goto p
q:w=l0+6
goto r
t:B=2
C=1
D=y-C
if C<D{l=l+B
y=D
n=n+B
goto s
}
d=j
goto a
}
func Fn35833(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var v,a,w,x,y,z,A,B,d,j,k,l,n,o,p,q int32
var e,f,r,C,D,E,s,g,h,c,i,t,u,F,G,H int32
var I int32
_,_,_,_=x,A,D,G
v=m.G0
a=v-16
m.G0=a
if uint32(l2-37)<=4294967260{goto d
}
if l1<0{goto e
}
d=l1
f:j=1
if uint32(l2)<=uint32(d){goto g
}
e=l3
f=j
h:if 2<=e{goto i
}
b:if f==0{goto c
}
h=d
i=f
g=h
c=i
j:t=base.I32_div_s(g,c)
u=1
F=int32(*(*uint16)(unsafe.Add(b,uint32(t<<(uint(u)%32))+uint32(_consts[203]))))
*(*uint16)(unsafe.Add(b,uint32(a)+14))=uint16(F)
G=Fn35502(m,l0,a+14,0,u)
b=m.M
H=m.ExcPending
if H!=0{goto a
}
I=base.I32_div_u_s(c,l2)
if uint32(l2)<=uint32(c){h=g-t*c
i=I
g=h
c=i
goto j
}
c:m.G0=a+16
return
d:w=63
*(*uint16)(unsafe.Add(b,uint32(a)+8))=uint16(w)
x=Fn35502(m,l0,a+8,0,1)
b=m.M
y=m.ExcPending
if y==0{goto c
}
a:return
e:z=45
*(*uint16)(unsafe.Add(b,uint32(a)+10))=uint16(z)
A=Fn35502(m,l0,a+10,0,1)
b=m.M
B=m.ExcPending
if B!=0{goto a
}
d=0-l1
goto f
g:k=l3
l=j
n=d
k:o=k-1
p=l2*l
q=base.I32_div_u_s(n,l2)
if uint32(l2)<=uint32(q){k=o
l=p
n=q
goto k
}
e=o
f=p
goto h
i:r=e+1
l:C=48
*(*uint16)(unsafe.Add(b,uint32(a)+12))=uint16(C)
D=Fn35502(m,l0,a+12,0,1)
b=m.M
E=m.ExcPending
if E!=0{goto a
}
s=r-1
if 2<uint32(s){r=s
goto l
}
goto b
goto b
}
func Fn35876(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,f,b,g,j,d,t,k,u,e,v,l,w,x,y,n int32
var c,o,h,p,q,z,A,i,B,C,r,D int32
s= *_i32(a,uint32(l2))
if 0<s{goto a
}
f=1
b= *_i32(a,uint32(l1)+4)
if b<0{e=f
goto c
}
g= *_i32(a,uint32(l0)+8)
if b<=g{l=b
goto d
}
if 1073741823<g{e=f
goto c
}
j=g<<1
if b<j{goto f
}
d=b
g:if 536870911<uint32(d){e=f
goto c
}
t= *_i32(a,uint32(l0)+12)
k=Fn34279(m,t,d<<2)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if k!=0{goto h
}
e=7
c: *_i32(a,uint32(l2))=e
return
a:return
d:Fn35877(m,l0,l,l2)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x= *_i32(a,uint32(l2))
if 0<x{goto a
}
y= *_i32(a,uint32(l1)+4)
if y<=0{goto a
}
n=0
c=n
o=n
i:h= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(h+c))
if p==0{i=h
goto e
}
q= *_i32(a,uint32(l0)+16)
if q==0{i=h
goto e
}
m.T0[q].(func(*base.Module,int32))(m,p)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A= *_i32(a,uint32(l0)+12)
i=A
e:B= *_i32(a,uint32(l1)+12)
Fn35411(m,c+i,B+c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
r=o+1
D= *_i32(a,uint32(l1)+4)
if r<D{c=c+4
o=r
goto i
}
goto a
h: *_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+12)=k
v= *_i32(a,uint32(l1)+4)
l=v
goto d
f:d=j
goto g
b:return
}
func Fn36247(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var r,s,t,b,e,f,g,h,u,i,v,j,k,d,l,w int32
var x,n,y,z,A,o,B,p,q,C,D,c int32
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
b=t-16
m.G0=b
e= -208
e:f= *_i32(a,uint32(e)+uint32(_consts[204]))
*_i32(a,uint32(b)+12)=f
g= *_i32(a,uint32(e)+uint32(_consts[205]))
h=m.T0[l4].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,b+12,1,l5)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if h!=0{c=h
goto a
}
*_i32(a,uint32(b)+12)=g
i=m.T0[l4].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,b+12,1,l5)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if i!=0{c=i
goto a
}
j=e+8
if j!=0{e=j
goto e
}
if l3&1!=0{c=0
goto a
}
if 0<l0{goto f
}
c:q=0
if l2==q{c=q
goto a
}
C=m.T0[l4].(func(*base.Module,int32,int32,int32,int32)int32)(m,223,27933812,2,l5)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
c=C
a:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
b:return 0
f:k=l0
d=l1
g:l=d+4
w= *_i32(a,uint32(l))
*_i32(a,uint32(b)+8)=w
x= *_i32(a,uint32(d))
n=m.T0[l4].(func(*base.Module,int32,int32,int32,int32)int32)(m,x,b+8,1,l5)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if n!=0{c=n
goto a
}
z= *_i32(a,uint32(d))
*_i32(a,uint32(b)+8)=z
A= *_i32(a,uint32(l))
o=m.T0[l4].(func(*base.Module,int32,int32,int32,int32)int32)(m,A,b+8,1,l5)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if o!=0{c=o
goto a
}
p=k-1
if p!=0{k=p
d=d+8
goto g
}
goto c
goto c
}
func Fn37119(m*base.Module,l0 int32){a:=m.M
var e,n,o,f,p,q,r,d,g,s,c,h,t,u,i,v int32
var w,j,x,y,k,z,l,A,B,C,D,E,F int32
var b int64
e= *_i32(a,uint32(l0)+8)
if e!=0{goto c
}
d:f= *_i32(a,uint32(l0)+40)
if f!=0{goto e
}
f:r= *_i32(a,uint32(l0)+32)
if 0<r{goto g
}
h:B= *_i32(a,uint32(l0)+48)
C= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[C].(func(*base.Module,int32))(m,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+48)= -1
b= -1
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
E= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[E].(func(*base.Module,int32))(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
c:n= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[n].(func(*base.Module,int32))(m,e)
a=m.M
o=m.ExcPending
if o==0{goto d
}
a:return
e:p= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[p].(func(*base.Module,int32))(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto f
g:d=16
g=0
i:s= *_i32(a,uint32(l0)+48)
c=s+d
h= *_i32(a,uint32(c-12))
if h!=0{goto j
}
k:i= *_i32(a,uint32(c-8))
if i!=0{goto l
}
m:j= *_i32(a,uint32(c-4))
if j!=0{goto n
}
o:k= *_i32(a,uint32(c))
if k!=0{goto p
}
b:l=g+1
A= *_i32(a,uint32(l0)+32)
if l<A{d=d+32
g=l
goto i
}
goto h
j:t= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[t].(func(*base.Module,int32))(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto k
l:v= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[v].(func(*base.Module,int32))(m,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto m
n:x= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[x].(func(*base.Module,int32))(m,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto o
p:Fn16141(m,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn37136(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,h,k,b,l,n,o,p,q,r,d,s,t,e,u,v int32
var f,w,x,g,y,z,i,c int32
if l0!=0{goto d
}
e:h=0
Fn37099(m,l0,h,h,9744464,h)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
f:b= *_i32(a,uint32(l0)+88)
l= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=l2
n= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=l3
o= *_i32(a,uint32(b)+4)
p= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+4)=p
q= *_i32(a,uint32(b)+68)
r= *_i32(a,uint32(b)+72)
d=Fn16244(m,l1,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if d!=0{goto g
}
*_i32(a,uint32(l0)+92)=2
i=0
b: *_i32(a,uint32(l0)+100)=j
c= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(c)+72)=r
*_i32(a,uint32(c)+68)=q
*_i32(a,uint32(c)+4)=o
*_i32(a,uint32(c)+60)=l
*_i32(a,uint32(c)+56)=n
return i
d:j= *_i32(a,uint32(l0)+100)
if j!=0{goto f
}
goto e
a:return 0
g:t= *_i32(a,uint32(d))
if t!=4{goto h
}
f=d
i:w= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=0
Fn16142(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=w
goto b
c:g=0
Fn37099(m,l0,g,g,9756577,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn16142(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=g
goto b
h:e=Fn16177(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if e==0{goto c
}
v= *_i32(a,uint32(e))
if v!=4{goto c
}
f=e
goto i
}
func Fn37351(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,s,c,d,g,t,e,h,u,v,w,x,b,y,i int32
var j,k,l,z,A,B,C,D,f,E,n,F,o,G,H,I int32
var J,K,L,p,N,O,P int32
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
c=s-32
m.G0=c
if l0==0{goto b
}
if l1!=1{goto e
}
b=Fn16150(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b!=0{goto f
}
g:B=Fn16163(m,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn16145(m,l0,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=c+32
return
d:base.Wasm_trap_unreachable()
for{}
e:d=0
if l0==d{e=d
goto c
}
g= *_i32(a,uint32(l0)+12)
if g==0{e=d
goto c
}
t= *_i32(a,uint32(g)+100)
e=t
c:h=0
Fn37100(m,e,h,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c)+16)=l1
v= *(*int32)(unsafe.Add(a,_consts[206]))
w= *(*int32)(unsafe.Add(a,_consts[207]))
m.T0[w].(func(*base.Module,int32,int32,int32))(m,v,9770720,c+16)
a=m.M
x=m.ExcPending
if x==0{*_i32(a,uint32(l0)+8)=12
goto b
}
a:return
h:f= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(f)+212)
*_i32(a,uint32(f)+212)=E+5
n=Fn16251(m,b,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(o)+212)
*_i32(a,uint32(o)+212)=G-5
if n!=0{goto i
}
*_i32(a,uint32(c))=b
H= *(*int32)(unsafe.Add(a,_consts[206]))
I= *(*int32)(unsafe.Add(a,_consts[207]))
m.T0[I].(func(*base.Module,int32,int32,int32))(m,H,9826991,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn16163(m,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
p=K
j:Fn16145(m,l0,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[O].(func(*base.Module,int32))(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
f:if b==0{goto k
}
i=Fn37997(m,b)
a=m.M
j=0
if j<i{goto l
}
k=j
m:l=k
n:if l!=0{goto h
}
z= *(*int32)(unsafe.Add(a,_consts[11]))
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto g
k:l=0
goto n
l:k=i
goto m
i:p=n
goto j
}
func Fn37416(m*base.Module,l0 int32,l1 int64,l2 int32)int64{a:=m.M
var A,i,B,C,D,c,j,E,F,k,G,e,l,H,I,n int32
var J,K,o,b,L,p,q,N,r,s,t,O,f,u,v,P int32
var w,Q,R,S,T,d int32
var x,g,y,U,V,W,z,h int64
A= *_i32(a,uint32(l0)+64)
i= *_i32(a,uint32(A+base.I32_wrap_i64(l1)<<4))
if i==0{goto i
}
B= *_i32(a,uint32(l0))
x= *_i64(a,uint32(i)+72)
C=Fn37499(m,B,x,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c= *_i32(a,uint32(l0))
if C<0{goto j
}
G=m.G0
e=G-16
m.G0=e
l= -1
H=Fn37499(m,c,26,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H<0{goto k
}
b=Fn37363(m,c,4,e+10,l2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if b==0{d=l
goto b
}
p=2
q=30
l:N=int32(*_u8(a,uint32(b)))
if N!=1{goto d
}
g= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(g){goto d
}
y=g+2
U= *_i64(a,uint32(b)+8)
if uint64(y)<=uint64(U){goto m
}
d:r=0
*_u8(a,uint32(b))=uint8(r)
f=r
e:u=f&65535+q
v=p-1
if v!=0{p=v
q=u
goto l
}
P=int32(*_u8(a,uint32(b)))
if P==1{goto n
}
w=0
o:if w==0{goto p
}
if b!=0{goto q
}
r:d=u
b:m.G0=e+16
if d<0{h=0
goto f
}
z=x+base.I64_extend_i32_u(d)
if 0<=z{h=z
goto f
}
if l2!=0{goto s
}
c:h=0
f:return h
i:if l2!=0{goto t
}
u:goto c
t: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=20
goto u
a:return 0
j:if c==0{goto v
}
j=Fn37471(m,c)
a=m.M
if l2==0{goto g
}
E= *_i32(a,uint32(j))
*_i32(a,uint32(l2))=E
F= *_i32(a,uint32(j)+4)
k=F
w: *_i32(a,uint32(l2)+4)=k
g:goto c
v:if l2==0{goto g
}
*_i32(a,uint32(l2))=18
k=0
goto w
k:if c==0{goto x
}
n=Fn37471(m,c)
a=m.M
if l2==0{goto h
}
J= *_i32(a,uint32(n))
*_i32(a,uint32(l2))=J
K= *_i32(a,uint32(n)+4)
o=K
y: *_i32(a,uint32(l2)+4)=o
h:d=l
goto b
x:if l2==0{goto h
}
*_i32(a,uint32(l2))=18
o=0
goto y
m:s=0
t= *_i32(a,uint32(b)+4)
if t==s{f=s
goto e
}
*_i64(a,uint32(b)+16)=y
O=int32(*_u16(a,uint32(t+base.I32_wrap_i64(g))))
f=O
goto e
n:V= *_i64(a,uint32(b)+16)
W= *_i64(a,uint32(b)+8)
w=base.B2i32(V==W)
goto o
p:if l2!=0{goto z
}
A:if b!=0{goto B
}
C:d= -1
goto b
z: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=20
goto A
B:Q=int32(*_u8(a,uint32(b)+1))
if Q==1{goto D
}
E:Fn38023(m,b)
a=m.M
goto C
D:R= *_i32(a,uint32(b)+4)
Fn38023(m,R)
a=m.M
goto E
q:S=int32(*_u8(a,uint32(b)+1))
if S==1{goto F
}
G:Fn38023(m,b)
a=m.M
goto r
F:T= *_i32(a,uint32(b)+4)
Fn38023(m,T)
a=m.M
goto G
s: *_i32(a,uint32(l2)+4)=22
*_i32(a,uint32(l2))=4
goto c
}
func Fn37606(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var l,f,g,b,n,h,o,p,c,i,j,k,q,r,e int32
var d int64
l=l7
f= *_i32(a,uint32(l0))
if f==0{goto c
}
c=f
d:i= *_i32(a,uint32(l2)+12)
if i!=0{goto e
}
*_i32(a,uint32(c)+60)=0
f:k=0
*_i32(a,uint32(c)+76)=k
*_i64(a,uint32(c)+68)=0
*_u8(a,uint32(c)+48)=uint8(k)
*_u8(a,uint32(c)+49)=uint8(l)
q=Fn37544(m,c,l1,l2+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=q
b:return e
c:g=l5<<1
b=Fn37541(m,g+80,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{e=5
goto b
}
if l4!=0{goto g
}
*_i32(a,uint32(b)+56)=0
h: *_i32(a,uint32(l0)+40)=23694
*_i32(a,uint32(l0)+24)=23695
*_i32(a,uint32(l0)+20)=23696
*_i32(a,uint32(l0))=b
*_i64(a,uint32(b)+8)= -1
*_i32(a,uint32(b)+64)=g
d=0
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+40)=d
*_i32(a,uint32(b)+52)=l3
c=b
goto d
a:return 0
g:h=Fn37541(m,l4,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+56)=h
if h!=0{goto h
}
Fn37542(m,b,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 5
e:j= *_i32(a,uint32(i))
*_i32(a,uint32(c)+60)=j
if j&(l6-1)==0{goto f
}
e=8
goto b
}
func Fn37727(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,c,e,d,j,f,b int32
var g,h int64
i=m.G0
c=i-32
m.G0=c
switch l1-1{case 0:b=l1
goto a
case 1:goto c
case 2:goto d
case 3:goto e
default:case 6,7,8:goto f
}
*(*int32)(unsafe.Add(a,_consts[41]))=28
b:b= -1
a:m.G0=c+32
return b
f: *(*int32)(unsafe.Add(a,_consts[41]))=58
goto b
e: *_i32(a,uint32(c)+8)=l2+4
j= *_i32(a,uint32(l2))
f=Fn37747(m,l0,j&4095)
a=m.M
if f==0{goto g
}
*(*int32)(unsafe.Add(a,_consts[41]))=f
goto b
d:e=Fn37746(m,l0,c+8)
a=m.M
if e!=0{goto h
}
g= *_i64(a,uint32(c)+16)
h=g&64
d=int32(*_u16(a,uint32(c)+10))
if g&16386!=0{goto i
}
if h!=0{goto j
}
b=d|134217728
goto a
c:b=0
goto a
h: *(*int32)(unsafe.Add(a,_consts[41]))=e
goto b
i:if h==0{b=d|67108864
goto a
}
b=d|335544320
goto a
j:b=d|268435456
goto a
g:b=0
goto a
}
func Fn37937(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,y,c,i,j,k,z,d,A,B,l,e,b,n,C int32
var D,f,E,g,o,F,h,p,q,r,s,t,u,G,v,H int32
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
m.G0=y-32
c= *_i32(a,uint32(l0)+76)
i= *_i32(a,uint32(c)+4)
if i!=0{goto e
}
s=0
t=32
f:u= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+8)=u
*_i32(a,uint32(l0)+4)=u
G= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=G|t
v=s
g:H=m.G0
m.G0=H+32
return v
d:base.Wasm_trap_unreachable()
for{}
e:j= *_i32(a,uint32(l0)+44)
k=l2-base.B2i32(j!=0)
if k!=0{goto h
}
l=l2
e=j
b=0
i:if 1<uint32(l){h=b
goto a
}
if e==0{h=b
goto a
}
n= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+4)=n
C= *_i32(a,uint32(c))
D= *_i32(a,uint32(c)+4)
f=m.T0[D].(func(*base.Module,int32,int32,int32)int32)(m,C,n,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if f<=0{p=b
q=f
goto c
}
g= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+8)=g+f
o=1
*_i32(a,uint32(l0)+4)=g+o
F=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(l1+b))=uint8(F)
h=b+o
a:v=h
goto g
c:if q!=0{goto j
}
r=16
k:s=p
t=r
goto f
h:z= *_i32(a,uint32(c))
d=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,z,l1,k)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if d<=0{goto l
}
B= *_i32(a,uint32(l0)+44)
l=l2-d
e=B
b=d
goto i
b:return 0
l:p=0
q=d
goto c
j:r=32
goto k
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
