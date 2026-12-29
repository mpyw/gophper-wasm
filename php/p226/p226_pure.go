//go:build !arm64 && !amd64

package p226
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p225"
"math"
"unsafe"
)
func Fn189(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,s,O,x,t,P,Q,y,z,R,u,g,h,c,A,B int32
var b,S,j,T,C,U,v,w,D,E,F,k,G,l,H,V int32
var I,J,K,L,W,n,o,p,q,r,X,d,e,f,Y,Z int32
var aa,ab,N,ac,ad,ae int32
_=Z
i=0
s= *_i32(a,uint32(l0)+28)
if 3<=uint32(s){goto g
}
if s==0{goto h
}
t=l0+48
P=int32(*_u8(a,uint32(l0)+56))
if P==6{goto i
}
y=1
z=Fn11520(m,t,y)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if z!=0{u=z
goto e
}
n=0
o=4
p=t
q=y
r=9
c:Fn11503(m,r,q,n,o,p)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
f:return
a:Y= *(*int32)(unsafe.Add(a,_consts[0]))
Z=Fn11547(m,l1,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab= *_i32(a,uint32(l1))
N=0
ac=Fn187(m,ab-8,e,f,N,d,N)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if ac!=0{goto f
}
Fn13803(m,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto f
g:Fn11502(m,0,2)
a=m.M
O=m.ExcPending
if O==0{x=0
n=x
o=x
p=i
q=i
r=1
goto c
}
b:return
h:d=0
e=i
f=i
goto a
e:g=u+20
h= *_i32(a,uint32(u)+16)
if s!=2{goto j
}
c=l0- -64
A=0
B=int32(*_u8(a,uint32(l0)+72))
if B==8{goto k
}
I=B
l:if I&255==1{d=A
e=g
f=h
goto a
}
J=0
K=2
L= *(*int32)(unsafe.Add(a,_consts[1]))
if L==J{goto m
}
W= *_i32(a,uint32(L)+4)
n=W+20
o=A
p=c
q=K
r=4
goto c
i:Q= *_i32(a,uint32(t))
u=Q
goto e
j:d=0
e=g
f=h
goto a
k:b= *(*int32)(unsafe.Add(a,_consts[1]))
if b==0{goto n
}
S= *_i32(a,uint32(c))
j= *_i32(a,uint32(S)+16)
if b==j{goto o
}
T=int32(*_u8(a,uint32(b)+16))
if T&1!=0{goto p
}
F=j
q:k= *_i32(a,uint32(F)+8)
G=base.B2i32(k==b)
if k==b{l=G
goto d
}
if k!=0{F=k
goto q
}
l=G
d:H=l
r:if H!=0{goto s
}
V=int32(*_u8(a,uint32(l0)+72))
I=V
goto l
n:d=c
e=g
f=h
goto a
o:d=c
e=g
f=h
goto a
p:C= *_i32(a,uint32(j)+312)
if C==0{goto t
}
U= *_i32(a,uint32(j)+328)
v=U
w=C-1
u:D= *_i32(a,uint32(v))
E=base.B2i32(D==b)
if D==b{l=E
goto d
}
if w!=0{v=v+4
w=w-1
goto u
}
l=E
goto d
t:H=0
goto r
s:d=c
e=g
f=h
goto a
m:n=J
o=19
p=c
q=K
r=9
goto c
}
func Fn190(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,s,O,x,t,P,Q,y,z,R,u,g,h,c,A,B int32
var b,S,j,T,C,U,v,w,D,E,F,k,G,l,H,V int32
var I,J,K,L,W,n,o,p,q,r,X,d,e,f,Y,Z int32
var aa,ab,N,ac,ad,ae int32
_=Z
i=0
s= *_i32(a,uint32(l0)+28)
if 3<=uint32(s){goto g
}
if s==0{goto h
}
t=l0+48
P=int32(*_u8(a,uint32(l0)+56))
if P==6{goto i
}
y=1
z=Fn11520(m,t,y)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if z!=0{u=z
goto e
}
n=0
o=4
p=t
q=y
r=9
c:Fn11503(m,r,q,n,o,p)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
f:return
a:Y= *(*int32)(unsafe.Add(a,_consts[2]))
Z=Fn11547(m,l1,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab= *_i32(a,uint32(l1))
N=0
ac=Fn187(m,ab-8,e,f,N,d,N)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if ac!=0{goto f
}
Fn13803(m,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto f
g:Fn11502(m,0,2)
a=m.M
O=m.ExcPending
if O==0{x=0
n=x
o=x
p=i
q=i
r=1
goto c
}
b:return
h:d=0
e=i
f=i
goto a
e:g=u+20
h= *_i32(a,uint32(u)+16)
if s!=2{goto j
}
c=l0- -64
A=0
B=int32(*_u8(a,uint32(l0)+72))
if B==8{goto k
}
I=B
l:if I&255==1{d=A
e=g
f=h
goto a
}
J=0
K=2
L= *(*int32)(unsafe.Add(a,_consts[1]))
if L==J{goto m
}
W= *_i32(a,uint32(L)+4)
n=W+20
o=A
p=c
q=K
r=4
goto c
i:Q= *_i32(a,uint32(t))
u=Q
goto e
j:d=0
e=g
f=h
goto a
k:b= *(*int32)(unsafe.Add(a,_consts[1]))
if b==0{goto n
}
S= *_i32(a,uint32(c))
j= *_i32(a,uint32(S)+16)
if b==j{goto o
}
T=int32(*_u8(a,uint32(b)+16))
if T&1!=0{goto p
}
F=j
q:k= *_i32(a,uint32(F)+8)
G=base.B2i32(k==b)
if k==b{l=G
goto d
}
if k!=0{F=k
goto q
}
l=G
d:H=l
r:if H!=0{goto s
}
V=int32(*_u8(a,uint32(l0)+72))
I=V
goto l
n:d=c
e=g
f=h
goto a
o:d=c
e=g
f=h
goto a
p:C= *_i32(a,uint32(j)+312)
if C==0{goto t
}
U= *_i32(a,uint32(j)+328)
v=U
w=C-1
u:D= *_i32(a,uint32(v))
E=base.B2i32(D==b)
if D==b{l=E
goto d
}
if w!=0{v=v+4
w=w-1
goto u
}
l=E
goto d
t:H=0
goto r
s:d=c
e=g
f=h
goto a
m:n=J
o=19
p=c
q=K
r=9
goto c
}
func Fn450(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,C,b,D,r,E,g,F,h,s,j,k,l,G,t,u int32
var n,v,w,H,x,y,I,J,d,i,o,K,L,z,p,N int32
var O,P,Q,R,S,T,U,V,A,B,W,q,X,e,Y,Z int32
var aa,ab,c int32
f=0
C=m.G0
b=C-160
m.G0=b
*_i32(a,uint32(b)+12)=f
D=Fn38006(m,l0,9432372)
a=m.M
if D!=0{goto h
}
g=Fn15461(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if g==0{d=l0
i=f
goto d
}
h= *_i32(a,uint32(g))
if h==0{goto e
}
s=8947381
if h==s{goto f
}
if h==0{goto i
}
j=h
k=s
l=3
j:G=int32(*_u8(a,uint32(j)))
t=int32(*_u8(a,uint32(k)))
u=G-t
if u!=0{v=u
goto k
}
if l==0{goto f
}
n=1
if t!=0{j=j+n
k=k+n
l=l-n
goto j
}
f:v=0
k:w=v
l:if w==0{goto e
}
Fn15450(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=l0
i=f
d:o=Fn11236(m,d,b+12,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if l2==0{goto c
}
if o==0{goto c
}
L= *_i32(a,uint32(o))
z= *_i32(a,uint32(L)+12)
if z==0{goto c
}
p=0
N= *_i32(a,uint32(b)+12)
O=m.T0[z].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,o,N,2,b+16,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!= -1{goto c
}
if i==0{c=p
goto b
}
Q= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[Q].(func(*base.Module,int32))(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=p
b:m.G0=b+160
return c
h:r=0
Fn10898(m,r,2,8583696,r)
a=m.M
E=m.ExcPending
if E==0{c=f
goto b
}
a:return 0
e:x=0
y=Fn15458(m,l0,x)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn15450(m,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if y==0{c=x
goto b
}
d=y
i=1
goto d
i:w= -1
goto l
c:S=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
if S!=0{goto m
}
A= *(*int32)(unsafe.Add(a,_consts[5]))
if A!=0{q=A
goto g
}
B=Fn11243(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=B
q=B
g:X= *_i32(a,uint32(b)+12)
e=Fn11241(m,X,l1,8,0,q)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if e!=0{goto n
}
o:if i==0{c=e
goto b
}
aa= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[aa].(func(*base.Module,int32))(m,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c=e
goto b
m:T= *(*int32)(unsafe.Add(a,_consts[6]))
U=Fn13505(m,27964128,8450230,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
q=U
goto g
n:Z= *_i32(a,uint32(e)+100)
*_i32(a,uint32(e)+100)=Z|128
goto o
}
func Fn454(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,r,e,j,s,t,u,v,w,d,x,y,k,z,A,l int32
var b,f,B,C,D,i,E,F,h,G,n,o,p,q,H,I int32
var J,c int32
g=0
r=m.G0
e=r-16
m.G0=e
*_i64(a,uint32(e)+8)=0
j=Fn15666(m,181,e+8,l2,l1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if j==0{c=g
goto a
}
t=Fn15667(m,j,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v=Fn15681(m,j)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
d= *_i32(a,uint32(e)+8)
if v|t<0{goto d
}
if d!=0{goto e
}
J= *(*int32)(unsafe.Add(a,_consts[7]))
c=J
a:m.G0=e+16
return c
b:return 0
d:if d==0{c=g
goto a
}
x=int32(*_u8(a,uint32(d)+4))
if x&64!=0{c=g
goto a
}
y= *_i32(a,uint32(d))
k=y-1
*_i32(a,uint32(d))=k
if k!=0{c=g
goto a
}
Fn11415(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
c=g
goto a
e:A= *_i32(a,uint32(d)+16)
l=0
*_u8(a,uint32(d+A)+20)=uint8(l)
b= *_i32(a,uint32(e)+8)
if b==l{c=g
goto a
}
f= *_i32(a,uint32(b)+16)
B= *_i32(a,uint32(e)+12)
if uint32(B)<=uint32(f){goto f
}
C=int32(*_u8(a,uint32(b)+4))
if C&64!=0{goto c
}
D= *_i32(a,uint32(b))
if D!=1{goto c
}
i=Fn11467(m,b,1,f,24)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+16)=f
F= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=F& -513
c=i
goto a
f:c=b
goto a
c:h=Fn11462(m,(f+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
*_i32(a,uint32(h)+16)=f
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
n= *_i32(a,uint32(b)+16)
if uint32(f)<uint32(n){goto g
}
o=n
h:p=o+1
if p!=0{goto i
}
j:H=int32(*_u8(a,uint32(b)+4))
if H&64!=0{c=h
goto a
}
I= *_i32(a,uint32(b))
*_i32(a,uint32(b))=I-1
c=h
goto a
g:o=f
goto h
i:q=20
base.MemoryCopy(m,h+q,b+q,p)
goto j
}
func Fn586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var i,v,b,w,j,x,y,k,z,A,B,l,C,n,f,D int32
var o,p,E,F,G,q,H,r,I,s,J,t,g,d,K,L int32
var N,O,h,e,P,Q,u,R,S,c int32
i=0
v=m.G0
b=v-16
m.G0=b
*_i32(a,uint32(b)+12)=i
if l0==i{goto e
}
w= *_i32(a,uint32(l0)+4)
j=w
f:x=int32(*_u8(a,uint32(l2)+4))
y=int32(*_u8(a,uint32(l2)+1))
if y!=1{goto d
}
k=0
z=Fn18035(m,l1,k,b+12,k,l6)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto d
}
Fn492(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l=0
Fn10898(m,l,2,9061952,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c= -1
b:m.G0=b+16
return c
e:j=0
goto f
d:n=(base.B2i32(l7!=0)|x)&1
if n!=0{goto g
}
f=9844351
h:if f==0{goto c
}
D=int32(*_u8(a,uint32(l2)))
if D&1==0{goto c
}
o=0
if n!=0{goto i
}
p=o
j:E=Fn18035(m,l1,o,b+12,f,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto c
}
Fn492(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
q=0
Fn10898(m,q,2,9063181,q)
a=m.M
H=m.ExcPending
if H==0{c= -1
goto b
}
a:return 0
c:r=l6+j
if l0==0{goto k
}
I= *_i32(a,uint32(l0)+16)
s=I&983047
l:if s==65538{goto m
}
g=r
n:d=Fn11462(m,(g+28)&-8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(d)+16)=g
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
*_i32(a,uint32(l3))=d
L=Fn18035(m,l1,d+20,b+12,l5,l6)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto o
}
S= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l4))=S
c=0
goto b
g:f=l7
goto h
i:p=l8
goto j
k:s=0
goto l
m:if l0==0{goto p
}
J= *_i32(a,uint32(l0)+4)
t=J
q:g=t+r
goto n
p:t=0
goto q
o:Fn492(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
h= -1
e= *_i32(a,uint32(l3))
P=int32(*_u8(a,uint32(e)+4))
if P&64!=0{c=h
goto b
}
Q= *_i32(a,uint32(e))
u=Q-1
*_i32(a,uint32(e))=u
if u!=0{c=h
goto b
}
Fn11415(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=h
goto b
}
func Fn1081(m*base.Module,l0 int32)int32{a:=m.M
var f,p,q,r,s,b,k,t,u,v,w,c,x,y,z,A int32
var B,g,l,n,d,h,C,D,i,o,E,F,G,e,H,I int32
var J,j int32
f=l0
if f!=0{goto d
}
r=Fn11470(m,1,76)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=r
e: *_u8(a,uint32(b)+64)=uint8(f)
*_i32(a,uint32(b)+40)=624
*_i32(a,uint32(b)+36)=625
*_i64(a,uint32(b)+56)=8796093024256
*_i32(a,uint32(b)+20)=2048
*_i32(a,uint32(b)+44)=b
if f!=0{goto f
}
c= *(*int32)(unsafe.Add(a,_consts[8]))
x= *_i32(a,uint32(c))
if x!=0{goto g
}
B= *_i32(a,uint32(c)+8)
g=B+2048
*_i32(a,uint32(c)+8)=g
l= *_i32(a,uint32(c)+12)
if uint32(g)<uint32(l){goto h
}
n=g
i: *_i32(a,uint32(c)+12)=n
d= *_i32(a,uint32(c)+128)
if d!=0{goto j
}
E=Fn11424(m,c,27)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=E
b: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=e
*_i32(a,uint32(b)+48)=e
H= *_i32(a,uint32(b)+60)
I=Fn11462(m,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j=I
k: *_i32(a,uint32(b)+16)=j
*_i32(a,uint32(b)+52)=j
return b
d:p=Fn11492(m,1,76)
a=m.M
q=m.ExcPending
if q==0{b=p
goto e
}
a:return 0
f:k=Fn11413(m,2048)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=k
*_i32(a,uint32(b)+48)=k
u= *_i32(a,uint32(b)+60)
v=Fn11413(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=v
goto k
g:y= *_i32(a,uint32(c)+216)
z=m.T0[y].(func(*base.Module,int32)int32)(m,2048)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=z
goto b
h:n=l
goto i
l:Fn11412(m,9034478)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:h= *_i32(a,uint32(d))
if h!=0{goto m
}
c: *_i32(a,uint32(c)+128)=h
e=d
goto b
m:C= *_i32(a,uint32(c)+16)
D= *_i32(a,uint32(d)+2044)
i=C^(D^(d+2044))
o=8
if h!=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(i,o){goto l
}
goto c
goto c
}
func Fn1155(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,v,d,h,i,w,j,g,k,l,n,x,o,p,q,r int32
var y,z,b,s,A,t,B,C,D,E,e,c,F,G,H,I int32
var J,u,K,L,N,O,P,Q,R,S int32
_,_=D,N
f=0
v=m.G0
d=v-16
m.G0=d
h= *_i32(a,uint32(l0)+28)
if 2<=uint32(h){goto e
}
if h==0{b=f
goto b
}
g=l0+48
k=int32(*_u8(a,uint32(l0)+56))
if k==6{goto f
}
l=1
if k==l{b=f
goto b
}
n=Fn11520(m,g,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if n!=0{b=n
goto b
}
o=g
p=9
q=l
r=5
g:Fn11503(m,p,q,0,r,o)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:m.G0=d+16
return
b:s=Fn24520(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if s==0{goto h
}
C= *(*int32)(unsafe.Add(a,_consts[9]))
D=Fn11547(m,l1,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e= *_i32(a,uint32(l1))
c=e-504
Fn1148(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(e-496))
*_i32(a,uint32(G)+32)=0
*_i32(a,uint32(c))=s
H= *_i32(a,uint32(e-488))
*_i32(a,uint32(H)+28)=3
I= *_i32(a,uint32(e-492))
*_i32(a,uint32(I)+32)=7
Fn1156(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if b==0{goto c
}
u= *(*int32)(unsafe.Add(a,_consts[10]))
if u==0{goto d
}
K=int32(*_u8(a,uint32(u)))
if K==0{goto d
}
L= *_i32(a,uint32(c))
*_i32(a,uint32(d))= -1025
N=Fn25061(m,L,181,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d:P= *_i32(a,uint32(b)+16)
Q=Fn1157(m,c,10002,b+20,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!= -1{goto c
}
Fn13803(m,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
f:z= *_i32(a,uint32(g))
b=z
goto b
e:i=1
Fn11502(m,0,i)
a=m.M
w=m.ExcPending
if w==0{j=0
o=j
p=i
q=f
r=j
goto g
}
a:return
h:t=0
Fn10898(m,t,2,8948952,t)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn1195(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,x,P,d,Q,e,b,R,S,f,T,y,U,n,o,z int32
var A,B,g,C,h,D,V,p,W,X,Y,i,c,Z,q,j int32
var aa,E,ab,r,s,F,G,H,k,I,l,J,ac,t,u,ad int32
var ae,v,af,ag,ah,w,ai,K,L,N,aj int32
O= *_i32(a,uint32(l0)+28)
if O!=2{goto f
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[11]))
R=int32(*_u8(a,uint32(l0)+56))
if R==8{goto g
}
p=b
h:if p==0{goto i
}
X= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,X+20,0,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return
f:x=2
Fn11502(m,x,x)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
Q=m.ExcPending
if Q==0{return
}
a:return
b:i=l0- -64
c= *(*int32)(unsafe.Add(a,_consts[9]))
Z=int32(*_u8(a,uint32(l0)+72))
if Z==8{goto j
}
w=c
k:if w==0{goto l
}
ai= *_i32(a,uint32(w)+4)
K=0
L=ai+20
N=3
m:Fn11503(m,N,2,L,K,i)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
return
g:if b==0{goto b
}
S= *_i32(a,uint32(e))
f= *_i32(a,uint32(S)+16)
if f==b{goto b
}
T=int32(*_u8(a,uint32(b)+16))
if T&1!=0{goto n
}
B=f
o:g= *_i32(a,uint32(B)+8)
C=base.B2i32(g==b)
if g==b{h=C
goto c
}
if g!=0{B=g
goto o
}
h=C
c:D=h
p:if D!=0{goto b
}
V= *(*int32)(unsafe.Add(a,_consts[11]))
p=V
goto h
n:y= *_i32(a,uint32(f)+312)
if y==0{goto q
}
U= *_i32(a,uint32(f)+328)
n=U
o=y-1
r:z= *_i32(a,uint32(n))
A=base.B2i32(z==b)
if z==b{h=A
goto c
}
if o!=0{n=n+4
o=o-1
goto r
}
h=A
goto c
q:D=0
goto p
i:Fn11503(m,9,1,0,18,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return
j:q= *_i32(a,uint32(i))
if c==0{t=q
goto e
}
j= *_i32(a,uint32(q)+16)
if j==c{t=q
goto e
}
aa=int32(*_u8(a,uint32(c)+16))
if aa&1!=0{goto s
}
H=j
t:k= *_i32(a,uint32(H)+8)
I=base.B2i32(k==c)
if k==c{l=I
goto d
}
if k!=0{H=k
goto t
}
l=I
d:J=l
u:if J==0{goto v
}
ac= *_i32(a,uint32(i))
t=ac
e:u= *_i32(a,uint32(e))
ad= *_i32(a,uint32(u-56))
ae= *_i32(a,uint32(t-504))
v=Fn24752(m,ad,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(u-4))=v
if v==0{goto w
}
x: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(v)
return
v:ah= *(*int32)(unsafe.Add(a,_consts[9]))
w=ah
goto k
s:E= *_i32(a,uint32(j)+312)
if E==0{goto y
}
ab= *_i32(a,uint32(j)+328)
r=ab
s=E-1
z:F= *_i32(a,uint32(r))
G=base.B2i32(F==c)
if F==c{l=G
goto d
}
if s!=0{r=r+4
s=s-1
goto z
}
l=G
goto d
y:J=0
goto u
w:Fn13517(m,u-52,i,748)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto x
l:K=18
L=0
N=9
goto m
}
func Fn1628(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,c,E,o,F,d,G,e,b,H,I,f,J,p,K,j int32
var k,q,r,s,g,t,h,u,L,l,N,O,P,n,v,w int32
var Q,R,S,x,y,T,U,V,z,A,B,W,i,X,C,Y int32
var Z int32
D=m.G0
c=D-32
m.G0=c
E= *_i32(a,uint32(l0)+28)
if E!=1{goto f
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[12]))
H=int32(*_u8(a,uint32(l0)+56))
if H==8{goto g
}
l=b
h:if l==0{goto i
}
O= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,O+20,0,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:m.G0=c+32
return
f:o=1
Fn11502(m,o,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
G=m.ExcPending
if G==0{goto b
}
a:return
c:n= *_i32(a,uint32(l0)+16)
v=n-16
w= *_i32(a,uint32(v))
if w==0{goto j
}
x= *_i32(a,uint32(e))
y= *_i32(a,uint32(x-16))
if y==0{goto k
}
z= *_i32(a,uint32(y))
A= *_i32(a,uint32(w))
B= *_i32(a,uint32(A)+4)
if(base.B2i32(13<uint32(B))|int32(base.Ui32(int32(5629))>>(uint(B)%32)))&1!=0{goto l
}
i= *_i32(a,uint32(n-12))
if i==0{goto e
}
X= *_i32(a,uint32(i)+8)
C=X+1
if C==0{goto e
}
*_i32(a,uint32(i)+8)=C
e:Fn1719(m,i,z,A)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn1735(m,z,l1,v)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
g:if b==0{goto c
}
I= *_i32(a,uint32(e))
f= *_i32(a,uint32(I)+16)
if f==b{goto c
}
J=int32(*_u8(a,uint32(b)+16))
if J&1!=0{goto m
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
o:if u!=0{goto c
}
L= *(*int32)(unsafe.Add(a,_consts[12]))
l=L
goto h
m:p= *_i32(a,uint32(f)+312)
if p==0{goto p
}
K= *_i32(a,uint32(f)+328)
j=K
k=p-1
q:q= *_i32(a,uint32(j))
r=base.B2i32(q==b)
if q==b{h=r
goto d
}
if k!=0{j=j+4
k=k-1
goto q
}
h=r
goto d
p:u=0
goto o
i:Fn11503(m,9,1,0,18,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
j:Q= *_i32(a,uint32(n)+16)
R= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(c))=R
Fn13876(m,0,9202913,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
k:T= *_i32(a,uint32(x)+16)
U= *_i32(a,uint32(T)+4)
*_i32(a,uint32(c)+16)=U
Fn13876(m,0,9202913,c+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
l:Fn1428(m,3,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
goto b
}
func Fn1655(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,c,E,o,F,d,G,e,p,j,b,f,H,q,I,k int32
var l,r,s,t,g,u,h,v,J,i,w,K,L,N,O,x int32
var y,P,Q,R,z,A,S,T,U,V,W,n,B,C int32
D=m.G0
c=D-32
m.G0=c
E= *_i32(a,uint32(l0)+28)
if E!=1{goto e
}
e=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==8{goto f
}
x=p
g:if x&255!=1{goto h
}
*_i32(a,uint32(l1)+8)=2
a:m.G0=c+32
return
e:o=1
Fn11502(m,o,o)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
G=m.ExcPending
if G==0{goto a
}
b:return
i:z= *_i32(a,uint32(l0)+16)
A= *_i32(a,uint32(z-16))
if A==0{goto j
}
V= *_i32(a,uint32(A))
W= *_i32(a,uint32(w))
n=W
k:if n==V{C=3
goto l
}
B= *_i32(a,uint32(n)+20)
if B!=0{n=B
goto k
}
C=2
l: *_i32(a,uint32(l1)+8)=C
goto a
f:j= *_i32(a,uint32(e))
b= *(*int32)(unsafe.Add(a,_consts[12]))
if b==0{i=j
goto d
}
f= *_i32(a,uint32(j)+16)
if f==b{i=j
goto d
}
H=int32(*_u8(a,uint32(b)+16))
if H&1!=0{goto m
}
t=f
n:g= *_i32(a,uint32(t)+8)
u=base.B2i32(g==b)
if g==b{h=u
goto c
}
if g!=0{t=g
goto n
}
h=u
c:v=h
o:if v==0{goto p
}
J= *_i32(a,uint32(e))
i=J
d:w= *_i32(a,uint32(i-16))
if w!=0{goto i
}
K= *_i32(a,uint32(i)+16)
L= *_i32(a,uint32(K)+4)
*_i32(a,uint32(c))=L
Fn13876(m,0,9202913,c)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto a
p:O=int32(*_u8(a,uint32(l0)+56))
x=O
goto g
m:q= *_i32(a,uint32(f)+312)
if q==0{goto q
}
I= *_i32(a,uint32(f)+328)
k=I
l=q-1
r:r= *_i32(a,uint32(k))
s=base.B2i32(r==b)
if r==b{h=s
goto c
}
if l!=0{k=k+4
l=l-1
goto r
}
h=s
goto c
q:v=0
goto o
h:y= *(*int32)(unsafe.Add(a,_consts[12]))
if y==0{goto s
}
Q= *_i32(a,uint32(y)+4)
Fn11503(m,4,1,Q+20,0,e)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
goto a
s:Fn11503(m,9,1,0,19,e)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
goto a
j:S= *_i32(a,uint32(z)+16)
T= *_i32(a,uint32(S)+4)
*_i32(a,uint32(c)+16)=T
Fn13876(m,0,9202913,c+16)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
goto a
goto a
}
func Fn1672(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var d,p,b,j,c,e,q,r,s,k,t,f,g,u,v,w int32
var l,n,x,y,h,i,z,A,o,B,C,D,E int32
d=1
p= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=p+d
b= *_i32(a,uint32(l1))
j= *_i32(a,uint32(l0)+4)
if j!=0{goto f
}
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+52)=l5
if l3==0{goto g
}
f=0
g=d
d:u=int32(*_u8(a,uint32(l3)+4))
if u&64==0{goto h
}
i:w=1
*_u8(a,uint32(b)+56)=uint8(w)
*_i32(a,uint32(b)+16)=l3+20
l=f
n=g
j:x=Fn13712(m,l3,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+20)=x
h=l
i=n
e:if l4==0{goto b
}
if i!=0{goto c
}
z= *_i32(a,uint32(h)+80)
A= *_i32(a,uint32(l4)+16)
o=Fn15105(m,z,l4+20,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if o==0{goto c
}
*_i32(a,uint32(b)+24)=o
return
b:return
c:C=int32(*_u8(a,uint32(l4)+4))
if C&64==0{goto k
}
l:E=1
*_u8(a,uint32(b)+57)=uint8(E)
*_i32(a,uint32(b)+24)=l4+20
goto b
m: *_i32(a,uint32(b)+16)=k
l=c
n=0
goto j
g:if l4==0{goto b
}
goto c
n:r= *_i32(a,uint32(c)+80)
s= *_i32(a,uint32(l3)+16)
k=Fn15105(m,r,l3+20,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if k!=0{goto m
}
f=c
g=0
goto d
f: *_i32(a,uint32(b)+52)=l5
*_i32(a,uint32(b))=l0
c= *_i32(a,uint32(j))
*_i32(a,uint32(b)+16)=l2
if c==0{goto o
}
e= *_i32(a,uint32(c)+80)
*_i32(a,uint32(b)+48)=e
if e==0{goto p
}
q= *_i32(a,uint32(e))
*_i32(a,uint32(e))=q+1
p:if l3!=0{goto n
}
h=c
i=0
goto e
o:if l3==0{h=c
i=d
goto e
}
f=0
g=d
goto d
a:return
h:v= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=v+1
goto i
k:D= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=D+1
goto l
}
func Fn1811(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var u,v,l,w,n,h,H,e,I,J,c int64
var K,L,i,d,x,j,o,k,N,p,q,g,y,r,z,A int32
var B,s,O,C,D,E,P,f,Q,R,S,T,U,V,W int32
var b,F,t,G float64
u=0
K=0
L=m.G0
i=L-16
m.G0=i
*_u8(a,uint32(l1))=uint8(K)
d=l0
f:x=int32(*_u8(a,uint32(d)+8))
if x!=10{goto g
}
U= *_i32(a,uint32(d))
d=U+8
goto f
a:m.G0=i+16
return c
h:c=1
goto a
i:c=u
goto a
j:Fn12080(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto d
}
W= *_i32(a,uint32(d))
J= *_i64(a,uint32(W)+8)
c=J
goto a
g:switch x-2{case 0:goto i
case 1:goto h
case 2:goto k
case 3:goto l
case 4:goto m
default:case 7:goto j
}
c:Q=1
*_u8(a,uint32(l1))=uint8(Q)
c=u
goto a
k:I= *_i64(a,uint32(d))
c=I
goto a
l:b= *_f64(a,uint32(d))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto n
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto o
}
e=base.I64_trunc_sat_f64_s(b)
e:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{c=e
goto a
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{c=e
goto a
}
if base.F64_eq(b,base.F64_convert_i64_s(e))!=0{c=e
goto a
}
Fn13652(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto d
}
c=e
goto a
m:j= *_i32(a,uint32(d))
o=int32(*_i8(a,uint32(j)+20))
if 57<o{goto c
}
k= *_i32(a,uint32(j)+16)
if o<=47{goto p
}
q:p=j+20
q=i+8
g=0
y=int32(*_u8(a,uint32(p)))
r=base.B2i32(y==45)
z=p+r
v=int64(*_i8(a,uint32(z)))
if base.B2i32(1<uint32(k))&base.B2i32(v==48)!=0{f=g
goto b
}
if 19<k-r{f=g
goto b
}
l=v-48
*_i64(a,uint32(q))=l
if y==45{goto r
}
A=1
s:if k!=A{goto t
}
h=l
u:P=int32(*_u8(a,uint32(p)))
if P==45{goto v
}
if h<0{f=g
goto b
}
w:f=1
b:if f==0{goto c
}
H= *_i64(a,uint32(i)+8)
c=H
goto a
p:if o!=45{goto c
}
N=int32(*_u8(a,uint32(j)+21))
if uint32((N-58)&255)<=245{goto c
}
goto q
r:A=2
goto s
t:B=r^ -1+k
w=l
s=z+1
x:O=int32(*_u8(a,uint32(s)))
C=O-48
if 9<uint32(C&255){f=g
goto b
}
n=w*10+base.I64_extend_i32_u(C)&255
*_i64(a,uint32(q))=n
D=1
E=B-D
if E!=0{B=E
w=n
s=s+D
goto x
}
h=n
goto u
v:if h-1<0{f=g
goto b
}
*_i64(a,uint32(q))=0-h
goto w
n:Fn13653(m,b)
a=m.M
R=m.ExcPending
if R==0{e=0
goto e
}
d:return 0
o:Fn13653(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto d
}
F=float64(1.8446744073709552e+19)
t=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),F)),b)
if base.F64_lt(t,float64(0))!=0{goto y
}
G=t
z:e=base.I64_trunc_sat_f64_u(G)
goto e
y:G=base.F64_add(t,F)
goto z
}
func Fn2319(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var r,c,j,k,l,d,f,s,I,t,u,h,n,v,w,x int32
var g,o,y,z,J,A,e,B,C,D,E,F,p,G,q,i int32
var H,a int32
r=Fn38006(m,l3,8390877)
b=m.M
if r!=0{goto b
}
p=l1
G=l2
q=l3
c:i=Fn37997(m,q)
b=m.M
if uint32(G)<=uint32(i){a= -1
goto a
}
if i!=0{goto d
}
e:H=0
*(*uint8)(unsafe.Add(b,uint32(p+i)))=uint8(H)
a=H
a:return a
b:c= -1
j=l1
k=l2
l=l3
d=r
f:f=d-l
if uint32(k)<=uint32(f){a=c
goto a
}
if f!=0{goto g
}
h:s=int32(*(*uint8)(unsafe.Add(b,uint32(d)+2)))
if s==0{a=c
goto a
}
I=int32(*(*uint8)(unsafe.Add(b,uint32(d)+3)))
if I!=63{a=c
goto a
}
t=k-f
u=j+f
h=5
n=d
i:v=h+d
w=int32(*(*uint8)(unsafe.Add(b,uint32(v-1))))
if w==0{a=c
goto a
}
if w!=58{goto j
}
g=n
o=0
k:y=int32(*(*uint8)(unsafe.Add(b,uint32(g+5))))
if y==0{a=c
goto a
}
if y!=125{goto l
}
if s!=120{a=c
goto a
}
J= *(*int32)(unsafe.Add(b,uint32(l0)+56))
A=J&73
if A!=0{goto m
}
e=o
n:if uint32(t)<=uint32(e){a=c
goto a
}
if e!=0{goto o
}
p:C=t-e
D=e+u
E=g+6
F=Fn38006(m,E,8390877)
b=m.M
if F!=0{j=D
k=C
l=E
d=F
goto f
}
p=D
G=C
q=g+6
goto c
g:base.MemoryCopy(m,j,l,f)
goto h
j:x=1
h=h+x
n=n+x
goto i
l:z=1
g=g+z
o=o+z
goto k
m:e=h-5
goto n
o:if A!=0{goto q
}
B=v
r:base.MemoryCopy(m,u,B,e)
goto p
q:B=d+4
goto r
d:base.MemoryCopy(m,p,q,i)
goto e
}
func Fn2503(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,c,z,p,A,d,B,e,b,C,D,f,E,q,F,k int32
var l,r,s,t,g,u,h,v,G,n,H,I,J,o,K,L int32
var N,w,O,P,i,Q,x,j,R,S int32
var T int64
y=m.G0
c=y-16
m.G0=c
z= *_i32(a,uint32(l0)+28)
if z!=2{goto h
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[13]))
C=int32(*_u8(a,uint32(l0)+56))
if C==8{goto i
}
n=b
j:if n==0{goto k
}
I= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,I+20,0,e)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
a:m.G0=c+16
return
h:p=2
Fn11502(m,p,p)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
B=m.ExcPending
if B==0{goto a
}
b:return
c:o=l0- -64
K=int32(*_u8(a,uint32(l0)+72))
if K==4{goto l
}
L=Fn11526(m,o,c+8,2)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L!=0{goto e
}
w=0
Fn11503(m,9,2,w,w,o)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto a
i:if b==0{goto c
}
D= *_i32(a,uint32(e))
f= *_i32(a,uint32(D)+16)
if f==b{goto c
}
E=int32(*_u8(a,uint32(b)+16))
if E&1!=0{goto m
}
t=f
n:g= *_i32(a,uint32(t)+8)
u=base.B2i32(g==b)
if g==b{h=u
goto d
}
if g!=0{t=g
goto n
}
h=u
d:v=h
o:if v!=0{goto c
}
G= *(*int32)(unsafe.Add(a,_consts[13]))
n=G
goto j
m:q= *_i32(a,uint32(f)+312)
if q==0{goto p
}
F= *_i32(a,uint32(f)+328)
k=F
l=q-1
q:r= *_i32(a,uint32(k))
s=base.B2i32(r==b)
if r==b{h=s
goto d
}
if l!=0{k=k+4
l=l-1
goto q
}
h=s
goto d
p:v=0
goto o
k:Fn11503(m,9,1,0,18,e)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto a
e:P= *_i32(a,uint32(e))
i= *_i32(a,uint32(P-8))
Q= *_i32(a,uint32(i)+uint32(_consts[14]))
if Q!=0{goto r
}
x= *_i32(a,uint32(i)+12)
j= *_i32(a,uint32(c)+8)
if j<0{goto f
}
if x<=j{goto f
}
if 255<uint32(j){goto g
}
R= *_i32(a,uint32(i)+uint32(_consts[14]))
if R!=0{goto g
}
*_i32(a,uint32(i+j<<2)+3088)=1
g: *_i32(a,uint32(l1)+8)=3
goto a
l:T= *_i64(a,uint32(o))
*_i64(a,uint32(c)+8)=T
goto e
r: *_i32(a,uint32(l1)+8)=3
goto a
f: *_i32(a,uint32(c))=x
Fn11511(m,2,9102204,c)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto a
goto a
}
func Fn2815(m*base.Module,l0 int32,l1 int32){a:=m.M
var aj,c,ak,x,al,s,g,am,an,ao,y,z,ap,A,B,aq int32
var ar,as,C,b,at,t,au,D,av,aw,k,l,n,E,ax,ay int32
var f,az,aA,h,aB,u,aC,F,o,v,aD,G,aE,aF,H,p int32
var I,aG,i,j,J,aH,w,K,L,aI,N,aJ,O,P,Q,q int32
var R,r,S,T,U,V,W,X,d,e,Y,Z,aa,ab,ac,ad int32
var ae,af,aK,aL,aM int32
var ag,aN,ah,ai,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY int64
aj=m.G0
c=aj-48
m.G0=c
ak= *_i32(a,uint32(l0)+28)
if ak!=2{goto h
}
s=1
g=l0+48
am=Fn2785(m,g,c+44,s,0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if am==0{goto i
}
t=l0- -64
au=int32(*_u8(a,uint32(l0)+72))
if au==4{goto j
}
D=2
av=Fn11526(m,t,c+32,D)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if av!=0{goto k
}
k=D
l=t
n=9
c:E=0
Fn11503(m,n,k,E,E,l)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
e:m.G0=c+48
return
f:if ah<0{goto l
}
f= *(*int32)(unsafe.Add(a,_consts[15]))
az= *_i32(a,uint32(f)+24)
aA= *_i32(a,uint32(f)+16)
h=Fn11462(m,(az-int32(uint32(aA^-1)>>30)&1)<<4- -64)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
ai=0
*_i64(a,uint32(h)+8)=ai
*_i64(a,uint32(h))=ai
u=h+16
Fn13598(m,u,f)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
F=0
*_i32(a,uint32(u)+24)=F
o= *_i32(a,uint32(f)+24)
if o==F{goto d
}
v=h+48
aD=int32(*_u8(a,uint32(f)+19))
if aD&2==0{goto g
}
G= *_i32(a,uint32(f)+216)
if G==0{goto g
}
aE= *(*int32)(unsafe.Add(a,_consts[16]))
aF= *_i32(a,uint32(aE+G))
H=aF
m:p= *_i32(a,uint32(H))
I=p+o<<4
aG=int32(*_u8(a,uint32(f)))
if aG!=1{goto n
}
Q=o&3
if Q!=0{goto o
}
W=v
X=p
p:if uint32((o-1)&268435455)<3{goto d
}
d=W
e=X
q:aQ= *_i64(a,uint32(e)+8)
*_i64(a,uint32(d)+8)=aQ
aR= *_i64(a,uint32(e))
*_i64(a,uint32(d))=aR
Y=24
aS= *_i64(a,uint32(e+Y))
*_i64(a,uint32(d+Y))=aS
Z=16
aT= *_i64(a,uint32(e+Z))
*_i64(a,uint32(d+Z))=aT
aa=40
aU= *_i64(a,uint32(e+aa))
*_i64(a,uint32(d+aa))=aU
ab=32
aV= *_i64(a,uint32(e+ab))
*_i64(a,uint32(d+ab))=aV
ac=48
aW= *_i64(a,uint32(e+ac))
*_i64(a,uint32(d+ac))=aW
ad=56
aX= *_i64(a,uint32(e+ad))
*_i64(a,uint32(d+ad))=aX
ae= -64
af=e-ae
if af!=I{d=d-ae
e=af
goto q
}
d:Fn14160(m,h)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=u
aL= *_i32(a,uint32(c)+44)
aY= *_i64(a,uint32(c)+32)
Fn14186(m,h,aL,aY)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
goto e
k:aN= *_i64(a,uint32(c)+32)
ah=aN
goto f
h:x=2
Fn11502(m,x,x)
a=m.M
al=m.ExcPending
if al==0{k=0
l=0
n=1
goto c
}
b:return
i:ao= *(*int32)(unsafe.Add(a,_consts[17]))
if ao!=0{goto r
}
y=int32(*_u8(a,uint32(g)+8))
if y==10{goto s
}
A=g
B=y
t:switch B&255-2{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
case 4:goto y
case 5:goto z
case 6:goto A
case 7:goto B
case 8,9,13,15:goto C
case 10:goto D
case 11:goto E
case 12:goto F
case 14:goto G
case 16:goto H
case 17:goto I
default:C=8793884
}
J:b=C
a: *_i32(a,uint32(c)+16)=b
Fn11510(m,1,8752155,c+16)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
k=1
l=g
n=s
goto c
r:k=1
l=g
n=s
goto c
H:C=8787396
goto J
v:b=8879606
goto a
u:b=8905609
goto a
C:base.Wasm_trap_unreachable()
for{}
I:b=8524527
goto a
G:b=9023364
goto a
F:b=9017202
goto a
z:b=8423666
goto a
E:b=8952703
goto a
D:b=8952984
goto a
B:b=8987399
goto a
y:b=8850815
goto a
x:b=8524692
goto a
w:b=8482294
goto a
A:aq= *_i32(a,uint32(A))
ar= *_i32(a,uint32(aq)+16)
as= *_i32(a,uint32(ar)+4)
b=as+20
goto a
s:z= *_i32(a,uint32(g))
ap=int32(*_u8(a,uint32(z)+16))
A=z+8
B=ap
goto t
j:ag= *_i64(a,uint32(t))
*_i64(a,uint32(c)+32)=ag
ah=ag
goto f
l: *_i64(a,uint32(c))= -1
Fn11511(m,2,8442270,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
goto e
g:H=f+32
goto m
n:i=v
j=p
K:J=4
aH= *_i32(a,uint32(j+J))
w= *_i32(a,uint32(j))
K=8
L= *_i32(a,uint32(j+K))
*_i32(a,uint32(i+K))=L
*_i32(a,uint32(i+J))=aH
*_i32(a,uint32(i))=w
if L&65280!=0{goto L
}
M:N=12
aJ= *_i32(a,uint32(j+N))
*_i32(a,uint32(i+N))=aJ
O=16
P=j+O
if P!=I{i=i+O
j=P
goto K
}
goto d
L:aI= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aI+1
goto M
o:q=v
R=Q
r=p
N:aO= *_i64(a,uint32(r)+8)
*_i64(a,uint32(q)+8)=aO
aP= *_i64(a,uint32(r))
*_i64(a,uint32(q))=aP
S=16
T=q+S
U=r+S
V=R-1
if V!=0{q=T
R=V
r=U
goto N
}
W=T
X=U
goto p
}
func Fn2835(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,c,R,t,S,l,d,T,U,V,u,v,W,w,x,X int32
var Y,Z,y,b,aa,n,ab,z,ac,ad,g,h,i,A,ae,af int32
var f,ag,ah,o,ai,p,j,B,q,r,aj,C,k,D,E,s int32
var F,G,ak,H,I,J,K,L int32
var N,al,e,am,O,P int64
Q=m.G0
c=Q-32
m.G0=c
R= *_i32(a,uint32(l0)+28)
if R!=2{goto g
}
l=1
d=l0+48
T=Fn2785(m,d,c+20,l,0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if T==0{goto h
}
n=l0- -64
ab=int32(*_u8(a,uint32(l0)+72))
if ab==4{goto i
}
z=2
ac=Fn11526(m,n,c+24,z)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if ac!=0{goto j
}
g=z
h=n
i=9
c:A=0
Fn11503(m,i,g,A,A,h)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
d:m.G0=c+32
return
e:if 137438953408<=uint64(e){goto k
}
f= *_i32(a,uint32(c)+20)
am=int64(*_i32(a,uint32(f)))
if uint64(e)<uint64(am*28){goto l
}
o=0
m:ai= *_i32(a,uint32(f)+8)
if ai==1{goto n
}
K=o
o:if K&1!=0{goto p
}
L=2
q: *_i32(a,uint32(l1)+8)=L
goto d
j:al= *_i64(a,uint32(c)+24)
e=al
goto e
g:t=2
Fn11502(m,t,t)
a=m.M
S=m.ExcPending
if S==0{g=0
h=0
i=1
goto c
}
b:return
h:V= *(*int32)(unsafe.Add(a,_consts[17]))
if V!=0{goto r
}
u=int32(*_u8(a,uint32(d)+8))
if u==10{goto s
}
w=d
x=u
t:switch x&255-2{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
case 4:goto y
case 5:goto z
case 6:goto A
case 7:goto B
case 8,9,13,15:goto C
case 10:goto D
case 11:goto E
case 12:goto F
case 14:goto G
case 16:goto H
case 17:goto I
default:y=8793884
}
J:b=y
a: *_i32(a,uint32(c)+16)=b
Fn11510(m,1,8752155,c+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
g=1
h=d
i=l
goto c
r:g=1
h=d
i=l
goto c
H:y=8787396
goto J
v:b=8879606
goto a
u:b=8905609
goto a
C:base.Wasm_trap_unreachable()
for{}
I:b=8524527
goto a
G:b=9023364
goto a
F:b=9017202
goto a
z:b=8423666
goto a
E:b=8952703
goto a
D:b=8952984
goto a
B:b=8987399
goto a
y:b=8850815
goto a
x:b=8524692
goto a
w:b=8482294
goto a
A:X= *_i32(a,uint32(w))
Y= *_i32(a,uint32(X)+16)
Z= *_i32(a,uint32(Y)+4)
b=Z+20
goto a
s:v= *_i32(a,uint32(d))
W=int32(*_u8(a,uint32(v)+16))
w=v+8
x=W
goto t
i:N= *_i64(a,uint32(n))
*_i64(a,uint32(c)+24)=N
e=N
goto e
k: *_i64(a,uint32(c))=277025390591
Fn11511(m,2,9106312,c)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto d
l:ag= *_i32(a,uint32(f)+12)
O=28
P=base.I64_div_u_s(e,O)
ah= *_i32(a,uint32(ag+base.I32_wrap_i64(P)<<2))
o=int32(uint32(ah)>>(uint(base.I32_wrap_i64(e-P*O))%32))
goto m
n:p=0
j= *_i32(a,uint32(f))
if j==p{goto K
}
B= *_i32(a,uint32(f)+12)
if j<=0{k=p
goto f
}
q=B
r=p
L:aj= *_i32(a,uint32(q))
if aj!=0{k=r
goto f
}
C=r+1
if j!=C{q=q+4
r=C
goto L
}
k=j
f:D=k*28
E= *_i32(a,uint32(B+k<<2))
if E&1==0{goto M
}
I=D
N:J=I
O:K=o^base.B2i32(uint64(base.I64_extend_i32_s(J))<uint64(e))
goto o
K:J=0
goto O
M:s=E
F=D
P:G=s&15
ak= *_i32(a,uint32(G<<2)+uint32(_consts[18]))
H=ak+F
if G==0{s=int32(uint32(s)>>4)
F=H
goto P
}
I=H
goto N
p:L=3
goto q
}
func Fn3013(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,b,s,t,u,v,w,g,h,x,y,i,z,A int32
var B,j,k,C,d,D,c,E,e,F,l,G,H,I,J,f int32
var K,n,L,N,o int32
_=L
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
b=r-1056
m.G0=b
*_i32(a,uint32(b)+1048)=0
s= *_i32(a,uint32(l0)+28)
t= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b))=b+1052
*_i32(a,uint32(b)+8)=b+1044
*_i32(a,uint32(b)+12)=b+1048
u=Fn11538(m,s,9600429,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
w= *_i32(a,uint32(b)+1052)
g= *_i32(a,uint32(w))
h=g-20
x= *_i32(a,uint32(h))
if x==0{goto e
}
i= *_i32(a,uint32(b)+1048)
if i!=0{goto f
}
j= *(*int32)(unsafe.Add(a,_consts[5]))
if j!=0{d=j
goto c
}
k=Fn11243(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=k
d=k
c:D= *_i32(a,uint32(b)+1044)
c=Fn11241(m,D+20,9137603,8,0,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if c!=0{goto g
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+1056
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:Fn11510(m,1,8450104,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f:z= *(*int32)(unsafe.Add(a,_consts[6]))
A=Fn13505(m,i,8450230,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=A
goto c
g:e=Fn11211(m,c,b+16,1024)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if 0<e{goto h
}
n=e
i:L=Fn11207(m,c,3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if n!=0{goto j
}
o=3
k: *_i32(a,uint32(l1)+8)=o
goto b
h:l=e
l:G= *_i32(a,uint32(h))
H= *_i32(a,uint32(g-24))
I= *_i32(a,uint32(H)+8)
m.T0[I].(func(*base.Module,int32,int32,int32))(m,G,b+16,l)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=Fn11211(m,c,b+16,1024)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if 0<f{l=f
goto l
}
n=f
goto i
j:o=2
goto k
}
func Fn3330(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,E,p,F,e,G,f,b,H,I,g,J,q,K,k,l int32
var r,s,t,h,u,i,v,L,n,N,O,P,j,o,w,Q int32
var x,R,S,T,c,d,y,z,U,A,V,B,W,C,X,Y int32
var Z int32
Fn3096(m,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+28)
if E!=2{goto e
}
f=l0+48
b= *(*int32)(unsafe.Add(a,_consts[20]))
H=int32(*_u8(a,uint32(l0)+56))
if H==8{goto f
}
n=b
g:if n==0{goto h
}
O= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,O+20,0,f)
a=m.M
P=m.ExcPending
if P==0{return
}
a:return
e:p=2
Fn11502(m,p,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
b:j=l0- -64
o=0
w=int32(*_u8(a,uint32(l0)+72))
if w!=8{goto i
}
T= *_i32(a,uint32(j))
c=0
d=T
c:y= *_i32(a,uint32(f))
z=y-16
Fn3096(m,z)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
A=y-8
V= *_i32(a,uint32(A))
if V==0{goto j
}
if c|d==0{goto k
}
C=Fn3284(m,d,c,z,2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if C==0{goto l
}
Y= *_i32(a,uint32(A))
Fn31676(m,Y,C)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
return
f:if b==0{goto b
}
I= *_i32(a,uint32(f))
g= *_i32(a,uint32(I)+16)
if g==b{goto b
}
J=int32(*_u8(a,uint32(b)+16))
if J&1!=0{goto m
}
t=g
n:h= *_i32(a,uint32(t)+8)
u=base.B2i32(h==b)
if h==b{i=u
goto d
}
if h!=0{t=h
goto n
}
i=u
d:v=i
o:if v!=0{goto b
}
L= *(*int32)(unsafe.Add(a,_consts[20]))
n=L
goto g
m:q= *_i32(a,uint32(g)+312)
if q==0{goto p
}
K= *_i32(a,uint32(g)+328)
k=K
l=q-1
q:r= *_i32(a,uint32(k))
s=base.B2i32(r==b)
if r==b{i=s
goto d
}
if l!=0{k=k+4
l=l-1
goto q
}
i=s
goto d
p:v=0
goto o
h:Fn11503(m,9,1,0,18,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return
i:switch w-1{case 0:c=0
d=o
goto c
default:case 5:goto r
}
x=Fn11520(m,j,2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if x!=0{c=x
d=o
goto c
}
Fn11503(m,9,2,0,35,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
r:Q= *_i32(a,uint32(j))
c=Q
d=o
goto c
j:B=0
Fn13876(m,B,8684739,B)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return
k: *_i32(a,uint32(l1)+8)=3
return
l: *_i32(a,uint32(l1)+8)=2
return
}
func Fn3689(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,A,B,C,D,E,F,G,l,n,o,H,I,J,K int32
var L,d,N,O,P,Q,R,S,T,U,f,p,q,V,e,W int32
var X,g,r,s,Y,Z,aa,t,ab,h,u,v,i,ac,j,w int32
var k,x,y,z int32
_=P
c=m.G0
b=c+ -64
m.G0=b
A= *_i32(a,uint32(l0)+28)
B= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(b)+20)=B
C= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+28)=C
*_i32(a,uint32(c+-32))=c+ -16
*_i32(a,uint32(c+-28))=c+ -20
*_i32(a,uint32(b)+16)=c+ -8
*_i32(a,uint32(b)+24)=c+ -12
D=Fn11538(m,A,8696295,c+-48)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto b
}
F= *_i32(a,uint32(b)+56)
G= *_i32(a,uint32(F))
l=G-24
n= *_i32(a,uint32(l))
if n==0{goto c
}
I= *_i32(a,uint32(b)+52)
J= *_i32(a,uint32(I))
K= *_i32(a,uint32(J-24))
L= *_i32(a,uint32(b)+48)
d=Fn35961(m,n,K,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if d==0{goto d
}
if d==0{goto e
}
f=d
p= -1
f:q=p+1
V= *_i32(a,uint32(f))
if V!=0{f=f+4
p=q
goto f
}
e=q
g:W=Fn13254(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=W
if 0<e{goto h
}
i:Fn11550(m,l1,8478461,5,base.I64_extend_i32_s(e))
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if d!=0{goto j
}
b:m.G0=b- -64
return
a:return
c:o=0
Fn13876(m,o,9048938,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
d:O= *_i32(a,uint32(l))
P=Fn35998(m,O,49,c+-4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+60)
S=Fn35913(m,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b))=S
Fn10898(m,0,2,8617248,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e:e=0
goto g
h:g=d
r=e
k:s= *_i32(a,uint32(g))
Y= *_i32(a,uint32(s)+4)
Z= *_i32(a,uint32(s))
Fn11572(m,l1,Y,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
t=r-1
if t!=0{g=g+4
r=t
goto k
}
goto i
j:h=d-8
u=0
l:v=h+4
i=u+1
ac= *_i32(a,uint32(h+8))
if ac!=0{h=v
u=i
goto l
}
if i!=1{goto m
}
n:Fn38023(m,d)
a=m.M
goto b
m:j=v
w=i
o:k= *_i32(a,uint32(j))
if k!=0{goto p
}
q:y=1
z=w-y
if y<z{j=j-4
w=z
goto o
}
goto n
p:x= *_i32(a,uint32(k)+4)
if x!=0{goto r
}
s:Fn38023(m,k)
a=m.M
goto q
r:Fn38023(m,x)
a=m.M
goto s
}
func Fn3761(m*base.Module,l0 int32)int32{a:=m.M
var f,g,H,b,r,j,s,d,t,I,J,c,K,L,u,v int32
var h,w,k,x,N,y,l,O,z,e,A,P,B,n,C,D int32
var Q,i,o,R,E,F,S,T,p,U,q,G int32
f=0
g= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(g)+8)
if H==f{goto d
}
R= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=R+1
E= *_i32(a,uint32(g)+8)
if E==0{goto e
}
F=E-1
*_i32(a,uint32(g)+8)=F
S= *_i32(a,uint32(g))
T= *_i32(a,uint32(S+F<<2))
p=T
f:if p!=0{q=p
goto c
}
return 0
c:G= *_i32(a,uint32(l0)+12)
if G!=0{goto g
}
h:return q
i:U= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=U+1
q=o
goto c
d:b= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l0)+12)
if r==0{i=f
goto a
}
j= *_i32(a,uint32(b))
s= *_i32(a,uint32(j)+4)
d=(r+3)& -4
t=s+d
I= *_i32(a,uint32(j)+8)
if uint32(I)<uint32(t){goto j
}
n=j
C=t
D=s
k: *_i32(a,uint32(n)+4)=C
Q= *_i32(a,uint32(n))
i=Q+D
a:o=i
l:if o!=0{goto i
}
return 0
j:J= *_i32(a,uint32(b)+12)
if J== -1{i=f
goto a
}
c=Fn4329(m,1,20)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if c==0{goto m
}
v=0
*_i32(a,uint32(c)+4)=v
h= *_i32(a,uint32(b)+8)
if uint32(h)<=uint32(d^-1){goto n
}
w=v
o:if uint32(h)<uint32(d){goto p
}
k=h
q: *_i32(a,uint32(c)+8)=k
x=Fn4327(m,k)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i32(a,uint32(c))=x
if x!=0{goto r
}
l=Fn4330(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
z= *_i32(a,uint32(b))
*_i32(a,uint32(z)+12)=l
if l==0{i=f
goto a
}
e=l
A=z
s: *_i32(a,uint32(b))=e
*_i32(a,uint32(e)+16)=A
P= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=P+1
B= *_i32(a,uint32(e)+4)
n=e
C=B+d
D=B
goto k
b:return 0
m:L= *_i32(a,uint32(b))
u=0
*_i32(a,uint32(L)+12)=u
o=u
goto l
n:w=h
goto o
p:k=w+d
goto q
r:y= *_i32(a,uint32(b))
*_i32(a,uint32(y)+12)=c
e=c
A=y
goto s
e:p=0
goto f
g:base.MemoryFill(m,q,int32(0),G)
goto h
}
func Fn4071(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,d,t,j,e,k,u,l,n,v,o,f,g,w,p,h int32
var q,x,r,y,b,c,s int32
if uint32(l3)<=127{goto b
}
if uint32(l3)<=2047{goto c
}
if uint32(l3)<=65535{goto d
}
if 1114111<uint32(l3){goto e
}
o=4
f= *_i32(a,uint32(l1))
if uint32(l2)<uint32(f+o){goto f
}
g=1
*_i32(a,uint32(l1))=f+g
w=int32(uint32(l3)>>18)|240
*_u8(a,uint32(f))=uint8(w)
p= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=p+g
h=63
q=128
x=int32(uint32(l3)>>12)&h|q
*_u8(a,uint32(p))=uint8(x)
r= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=r+g
y=int32(uint32(l3)>>6)&h|q
*_u8(a,uint32(r))=uint8(y)
b=l3&h| -128
c=o
a:s= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=s+1
*_u8(a,uint32(s))=uint8(b)
return base.I32_extend8_s(c)
b:b=l3
c=1
goto a
c:i=2
d= *_i32(a,uint32(l1))
if!(uint32(l2)<uint32(d+i)){*_i32(a,uint32(l1))=d+1
t=int32(uint32(l3)>>6)|192
*_u8(a,uint32(d))=uint8(t)
b=l3&63| -128
c=i
goto a
}
return-2
d:j=3
e= *_i32(a,uint32(l1))
if!(uint32(l2)<uint32(e+j)){k=1
*_i32(a,uint32(l1))=e+k
u=int32(uint32(l3)>>12)|224
*_u8(a,uint32(e))=uint8(u)
l= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=l+k
n=63
v=int32(uint32(l3)>>6)&n|128
*_u8(a,uint32(l))=uint8(v)
b=l3&n| -128
c=j
goto a
}
return-2
e:return-1
f:return-2
}
func Fn4073(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a,k,l,d,e,f,g,h,n,o,p,q,r,i,j,s int32
var t,c int32
a=l3
if uint32(a)<=127{goto c
}
d=255
if 194727<uint32(a){c=d
goto a
}
if uint32(a)<=65517{goto d
}
if uint32(a)<131210{c=d
goto a
}
if uint32(a)<172369{goto e
}
if uint32(a)<194708{c=d
goto a
}
if a==194727{c=d
goto a
}
e=27582848
f= -389416
b:g=int32(*(*uint16)(unsafe.Add(b,uint32(f+(e+a<<1)))))
if g==65535{c=d
goto a
}
h= *(*int32)(unsafe.Add(b,uint32(l1)))
if uint32(l2)<uint32(h+2){c=254
goto a
}
n=1
*(*int32)(unsafe.Add(b,uint32(l1)))=h+n
o=65535
p=157
q=base.I32_div_u_s(g&o,p)
r=q-127
*(*uint8)(unsafe.Add(b,uint32(h)))=uint8(r)
i= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(l1)))=i+n
j=g-q*p
if uint32(j&o)<=62{goto f
}
t=j+98
*(*uint8)(unsafe.Add(b,uint32(i)))=uint8(t)
g:c=2
a:return base.I32_extend8_s(c)
c:k= *(*int32)(unsafe.Add(b,uint32(l1)))
l=1
*(*int32)(unsafe.Add(b,uint32(l1)))=k+l
*(*uint8)(unsafe.Add(b,uint32(k)))=uint8(a)
return l
d:if uint32(a-167)<939{goto h
}
if uint32(a)<8211{c=d
goto a
}
if uint32(a)<40882{goto i
}
if uint32(a)<=64011{c=d
goto a
}
e=27497504
f= -128024
goto b
h:e=27430272
f= -334
goto b
i:e=27432160
f= -16422
goto b
e:e=27500528
f= -262420
goto b
f:s=j|64
*(*uint8)(unsafe.Add(b,uint32(i)))=uint8(s)
goto g
}
func Fn4351(m*base.Module,l0 int32)int32{b:=m.M
var g,h,i,c,j,k,d,a,e,l,f int32
if 1114110<uint32(l0){a=21712432
goto a
}
if uint32(l0)<=210041{goto c
}
if uint32(l0)<917505{goto b
}
if uint32(l0)<=983040{goto d
}
if uint32(l0)<1048573{goto b
}
d=21712656
if uint32(l0)<1048577{a=d
goto a
}
if uint32(l0)<1114109{goto b
}
if l0!=1114110{a=d
goto a
}
b:a=21712432
a:e=int32(*(*uint16)(unsafe.Add(b,uint32(a)+2)))
if e!=0{goto e
}
f=2
f:return f&255
c:if uint32(l0)<=83526{goto g
}
if uint32(l0)<90368{goto b
}
if uint32(l0)<=101874{goto h
}
if uint32(l0)<110576{goto b
}
c=2
j= *(*int32)(unsafe.Add(b,uint32(l0<<(uint(c)%32))+uint32(_consts[25])))
a=j<<(uint(c)%32)+21712432
goto a
g:if uint32(l0)<=57344{goto i
}
if uint32(l0)<63743{goto b
}
h=int32(*(*uint16)(unsafe.Add(b,uint32(l0<<1)+uint32(_consts[24]))))
a=h<<2+21712432
goto a
i:g=int32(*(*uint16)(unsafe.Add(b,uint32(l0<<1)+uint32(_consts[23]))))
a=g<<2+21712432
goto a
h:i=int32(*(*uint16)(unsafe.Add(b,uint32(l0<<1)+uint32(_consts[26]))))
a=i<<2+21712432
goto a
d:if uint32(l0)<=917999{goto j
}
if l0!=983040{goto b
}
a=21712656
goto a
j:k=int32(*(*uint16)(unsafe.Add(b,uint32(l0<<1)+uint32(_consts[27]))))
a=k<<2+21712432
goto a
e:l=int32(*(*uint8)(unsafe.Add(b,uint32(e<<2)+uint32(_consts[28]))))
f=l
goto f
}
func Fn4414(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,e,b,d,x,n,o,p,h,i,q,y,r,z,s,j int32
var t,k,A,l,B,c,C,D,f,E,u,F,v,G,H,I int32
var J,g int32
w=m.G0
e=w-16
m.G0=e
if l0!=0{goto i
}
J= *(*int32)(unsafe.Add(a,_consts[29]))
g=J
b:m.G0=e+16
return g
i:b= *(*int32)(unsafe.Add(a,_consts[30]))
if b==0{goto c
}
if l0!=b{goto j
}
k:A= *(*int32)(unsafe.Add(a,_consts[31]))
g=A
goto b
c:l=l0+20
B=Fn37997(m,l)
a=m.M
c=Fn4760(m,l,B)
a=m.M
if c==0{goto l
}
D= *_i32(a,uint32(c))
if 5<D{goto e
}
if c==22572928{f=9082011
goto d
}
if c==23240528{f=9081907
goto d
}
if c==23240416{f=9078033
goto d
}
if c!=23254368{goto e
}
f=9081815
d:Fn10898(m,0,8192,f,0)
a=m.M
E=m.ExcPending
if E!=0{goto f
}
e:if b==0{goto a
}
u= *_i32(a,uint32(b)+4)
if u&64!=0{goto a
}
F= *_i32(a,uint32(b))
v=F-1
*_i32(a,uint32(b))=v
if v!=0{goto a
}
if u&128!=0{goto m
}
Fn11415(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto f
}
a:H=int32(*_u8(a,uint32(l0)+4))
if H&64==0{goto n
}
o: *(*int32)(unsafe.Add(a,_consts[31]))=c
*(*int32)(unsafe.Add(a,_consts[30]))=l0
g=c
goto b
j:d= *_i32(a,uint32(b)+16)
x= *_i32(a,uint32(l0)+16)
if d!=x{goto c
}
n=20
o=l0+n
p=b+n
if o==p{goto p
}
if d==0{goto g
}
h=o
i=p
q=d
q:y=int32(*_u8(a,uint32(h)))
r=int32(*_u8(a,uint32(y)+uint32(_consts[32])))
z=int32(*_u8(a,uint32(i)))
s=int32(*_u8(a,uint32(z)+uint32(_consts[32])))
if r==s{goto r
}
k=r-s
h:if k!=0{goto c
}
goto k
p:k=0
goto h
g:k=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto h
r:j=1
t=q-j
if t!=0{h=h+j
i=i+j
q=t
goto q
}
goto g
l: *_i32(a,uint32(e))=l
Fn11511(m,l1,8760058,e)
a=m.M
C=m.ExcPending
if C==0{g=0
goto b
}
f:return 0
m:Fn38023(m,b)
a=m.M
goto a
n:I= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=I+1
goto o
}
func Fn4455(m*base.Module,l0 int32)int32{a:=m.M
var y,z,A,B,C,b,h,D,E,n,F,o,p,G,q,f int32
var H,r,I,J,K,L,d,s,N,c,i,t,O,u,P,Q int32
var g,j,R,S,T,k,v,e,U,w,V,l,x,W int32
y=m.G0
z=m.G4
if y-z<65536{goto g
}
A=m.G0
m.G0=A-32
B=int32(*_u8(a,uint32(l0)+8))
if B==10{goto h
}
b=l0
i:h=m.G0
D= *(*int32)(unsafe.Add(a,_consts[33]))
if uint32(h)<=uint32(D){goto j
}
n=int32(*_u8(a,uint32(b)+8))
switch n-6{case 0:l=1
goto a
case 1,2:goto k
default:}
c:m.G0=h
x=0
l:W=m.G0
m.G0=W+32
return x
g:base.Wasm_trap_unreachable()
for{}
h:C= *_i32(a,uint32(l0))
b=C+8
goto i
j:Fn12081(m)
a=m.M
E=m.ExcPending
if E==0{goto c
}
d:return 0
a:m.G0=h
x=l
goto l
k:F=int32(*_u8(a,uint32(b)+9))
if F!=0{goto m
}
q=n
n:f=0
switch q&255-7{case 0:goto o
case 1:goto p
default:e=f
}
b:U=int32(*_u8(a,uint32(b)+9))
if U==0{l=e
goto a
}
w= *_i32(a,uint32(b))
V= *_i32(a,uint32(w)+4)
*_i32(a,uint32(w)+4)=V& -33
l=e
goto a
m:o= *_i32(a,uint32(b))
p= *_i32(a,uint32(o)+4)
if p&32!=0{goto c
}
*_i32(a,uint32(o)+4)=p|32
G=int32(*_u8(a,uint32(b)+8))
q=G
goto n
e:if d==0{e=f
goto b
}
s= *_i32(a,uint32(d)+20)
if s==0{e=f
goto b
}
N= *_i32(a,uint32(d)+16)
c=N
i=f
t=s
q:O=int32(*_u8(a,uint32(d)+8))
if O&4!=0{goto r
}
u=c+32
P=int32(*_u8(a,uint32(c)+8))
if P!=12{g=c
j=u
goto f
}
Q= *_i32(a,uint32(c))
g=Q
j=u
f:R=int32(*_u8(a,uint32(g)+8))
if R!=0{goto s
}
k=i
t:v=t-1
if v!=0{c=j
i=k
t=v
goto q
}
e=k
goto b
p:r= *_i32(a,uint32(b))
I= *_i32(a,uint32(r)+20)
J= *_i32(a,uint32(I)+56)
K=m.T0[J].(func(*base.Module,int32)int32)(m,r)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
d=K
goto e
o:H= *_i32(a,uint32(b))
d=H
goto e
r:g=c
j=c+16
goto f
s:S=Fn4455(m,g)
a=m.M
T=m.ExcPending
if T!=0{goto d
}
k=S+i
goto t
}
func Fn4689(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,u,v,w,x,y,z,o,O,P,A,B,p,q int32
var r,C,s,f,b,g,D,Q,R,h,i,E,F,G,H,I int32
var J,t,S,T,K,L,j,k,N,l,n int32
c=l1<<1
d= *_i32(a,uint32(l2)+4)
e= *_i32(a,uint32(l2))
if uint32(d-e)<uint32(c){goto d
}
p=d
q=e
e:if l1==0{l=p
n=q
goto a
}
r=l0
C=l1
s=p
f=q
b=c-2
f:g= *_i32(a,uint32(r))
if uint32(g)<=65535{goto g
}
*_i32(a,uint32(l2)+4)=s
*_i32(a,uint32(l2))=f
Fn4757(m,g,3489,l2)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
h= *_i32(a,uint32(l2)+4)
i= *_i32(a,uint32(l2))
if uint32(b)<=uint32(h-i){j=h
k=i
goto c
}
E= *_i32(a,uint32(l2)+24)
F=1
G=h-E-20
H=int32(uint32(G)>>(uint(F)%32))
if uint32(b)<uint32(H){goto h
}
I=b
i:J=I+G
t=Fn11479(m,E,F,J,21)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if t==0{l=h
n=i
goto a
}
T= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=t
K=20
L=t+K
j=L+J
k=L+(i-T)-K
c:N=C-1
if N!=0{r=r+4
C=N
s=j
f=k
b=b-2
goto f
}
l=j
n=k
a: *_i32(a,uint32(l2)+4)=l
*_i32(a,uint32(l2))=n
return
d:u= *_i32(a,uint32(l2)+24)
v=1
w=d-u-20
x=int32(uint32(w)>>(uint(v)%32))
if uint32(c)<uint32(x){goto j
}
y=c
k:z=y+w
o=Fn11479(m,u,v,z,21)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if o==0{l=d
n=e
goto a
}
P= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=o
A=20
B=o+A
p=B+z
q=B+(e-P)-A
goto e
j:y=x
goto k
b:return
g:D=8
Q=g<<(uint(D)%32)|int32(uint32(g&65280)>>(uint(D)%32))
*_u16(a,uint32(f))=uint16(Q)
j=s
k=f+2
goto c
h:I=H
goto i
}
func Fn4834(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,c,w,x,e,b,j,k,y,z,l,A,d,n,o,f int32
var p,B,g,C,D,E,q,F,r,h,s,G,i,H,t,I int32
var u,J,K int32
v=m.G0
c=v-16
m.G0=c
w= *_i32(a,uint32(l0)+28)
if w!=0{goto f
}
e= *_i32(a,uint32(l0)+16)
b=e-16
j= *_i32(a,uint32(b))
if j==0{goto g
}
if j!=0{}
z= *_i32(a,uint32(b))
l=Fn36565(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=e-4
*_i32(a,uint32(d))=0
n=e-8
*_i32(a,uint32(n))=l
switch l{case 0,15,21,22,24,32:goto h
default:}
o= *_i32(a,uint32(b))
f=0
if o==f{g=f
goto c
}
p= *_i32(a,uint32(o)+540)
if p==0{g=f
goto c
}
B= *_i32(a,uint32(p)+24)
g=B
c: *_i32(a,uint32(d))=g
*_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
f:Fn11501(m)
a=m.M
x=m.ExcPending
if x==0{goto b
}
a:return
g:k=0
Fn13876(m,k,9058008,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h: *_i32(a,uint32(c)+12)=3557
C=Fn13254(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=C
E= *_i32(a,uint32(b))
q=Fn36492(m,E,c+12,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(d))=0
*_i32(a,uint32(n))=q
switch q{case 0,15,21,22,24,32:goto b
default:}
r= *_i32(a,uint32(b))
h=0
if r==h{i=h
goto d
}
s= *_i32(a,uint32(r)+540)
if s==0{i=h
goto d
}
G= *_i32(a,uint32(s)+24)
i=G
d: *_i32(a,uint32(d))=i
H=int32(*_u8(a,uint32(l1)+9))
if H==0{goto e
}
t= *_i32(a,uint32(l1))
I= *_i32(a,uint32(t))
u=I-1
*_i32(a,uint32(t))=u
if u!=0{goto e
}
J= *_i32(a,uint32(l1))
Fn13802(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn4942(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,c,b,p,q,r,h,s,t,u,f,g,v,w,x int32
var y,z,A,B,C,i,D,E,F,j,G,H,k,I,d,e int32
var J,l,K int32
n=m.G0
o=m.G4
if n-o<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+52)=r
*_i32(a,uint32(b)+48)=c+ -4
if q==8{goto d
}
h=0
e:s=Fn11539(m,p,h,9242667,c+-16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+60)
f= *_i32(a,uint32(u))
g= *_i32(a,uint32(f-8))
if g==0{goto f
}
y= *_i32(a,uint32(g)+8)
if uint32(y)<=1{goto g
}
C= *_i32(a,uint32(g))
i= *_i32(a,uint32(C))
if i==0{goto h
}
j= *_i32(a,uint32(i))
G= *_i32(a,uint32(j)+864)
H= *_i32(a,uint32(G)+112)
k=m.T0[H].(func(*base.Module,int32)int32)(m,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=Fn37997(m,k)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
l=e+20
if d!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
K=0
*_u8(a,uint32(d+l))=uint8(K)
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:h=l0+16
goto e
a:return
f:v= *_i32(a,uint32(f)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9048228,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:z= *_i32(a,uint32(f)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+16)=A
Fn13876(m,0,9022407,c+-48)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
h:D= *_i32(a,uint32(f)+16)
E= *_i32(a,uint32(D)+4)
*_i32(a,uint32(b)+32)=E
Fn13876(m,0,9022407,c+-32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
i:base.MemoryCopy(m,l,k,d)
goto j
}
func Fn4950(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,c,b,p,q,r,h,s,t,u,f,g,v,w,x int32
var y,z,A,B,C,i,D,E,F,j,G,H,k,I,d,e int32
var J,l,K int32
n=m.G0
o=m.G4
if n-o<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+52)=r
*_i32(a,uint32(b)+48)=c+ -4
if q==8{goto d
}
h=0
e:s=Fn11539(m,p,h,9242667,c+-16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+60)
f= *_i32(a,uint32(u))
g= *_i32(a,uint32(f-8))
if g==0{goto f
}
y= *_i32(a,uint32(g)+8)
if uint32(y)<=1{goto g
}
C= *_i32(a,uint32(g))
i= *_i32(a,uint32(C))
if i==0{goto h
}
j= *_i32(a,uint32(i))
G= *_i32(a,uint32(j)+864)
H= *_i32(a,uint32(G)+72)
k=m.T0[H].(func(*base.Module,int32)int32)(m,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=Fn37997(m,k)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
l=e+20
if d!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
K=0
*_u8(a,uint32(d+l))=uint8(K)
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:h=l0+16
goto e
a:return
f:v= *_i32(a,uint32(f)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9048228,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:z= *_i32(a,uint32(f)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+16)=A
Fn13876(m,0,9022407,c+-48)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
h:D= *_i32(a,uint32(f)+16)
E= *_i32(a,uint32(D)+4)
*_i32(a,uint32(b)+32)=E
Fn13876(m,0,9022407,c+-32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
i:base.MemoryCopy(m,l,k,d)
goto j
}
func Fn5001(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,c,b,p,q,r,h,s,t,u,f,g,v,w,x int32
var y,z,A,B,C,i,D,E,F,j,G,H,k,I,d,e int32
var J,l,K int32
n=m.G0
o=m.G4
if n-o<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+52)=r
*_i32(a,uint32(b)+48)=c+ -4
if q==8{goto d
}
h=0
e:s=Fn11539(m,p,h,9242667,c+-16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+60)
f= *_i32(a,uint32(u))
g= *_i32(a,uint32(f-8))
if g==0{goto f
}
y= *_i32(a,uint32(g)+8)
if uint32(y)<=1{goto g
}
C= *_i32(a,uint32(g))
i= *_i32(a,uint32(C))
if i==0{goto h
}
j= *_i32(a,uint32(i))
G= *_i32(a,uint32(j)+864)
H= *_i32(a,uint32(G)+76)
k=m.T0[H].(func(*base.Module,int32)int32)(m,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=Fn37997(m,k)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
l=e+20
if d!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
K=0
*_u8(a,uint32(d+l))=uint8(K)
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:h=l0+16
goto e
a:return
f:v= *_i32(a,uint32(f)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9048228,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:z= *_i32(a,uint32(f)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+16)=A
Fn13876(m,0,9022407,c+-48)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
h:D= *_i32(a,uint32(f)+16)
E= *_i32(a,uint32(D)+4)
*_i32(a,uint32(b)+32)=E
Fn13876(m,0,9022407,c+-32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
i:base.MemoryCopy(m,l,k,d)
goto j
}
func Fn5293(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,d,h,c,i,j,k,b,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,G,H,I,J int64
if l0<=0{goto b
}
if l2==0{goto b
}
e=Fn13254(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=int32(*_u8(a,uint32(l2)+8))
if g==10{goto c
}
c=l2
d:Fn13804(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=e
b=c
e:A=int64(*_i32(a,uint32(l1)))
Fn11550(m,b,8699410,5,A)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
B=int64(*_i32(a,uint32(l1)+4))
Fn11550(m,b,8699358,5,B)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
C=int64(*_i32(a,uint32(l1)+8))
Fn11550(m,b,8984818,4,C)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
switch l0-4{case 0,3,4,7:goto f
default:case 6,8:goto g
case 13:goto h
case 25:goto i
}
b:return
a:return
j:j=Fn11622(m,d,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
b=d+8
goto e
c:d= *_i32(a,uint32(l2))
h= *_i32(a,uint32(d)+24)
if h!=0{goto j
}
c=d+8
goto d
i:J=int64(*_i32(a,uint32(l1)+36))
Fn11550(m,b,9008649,4,J)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
f:I=int64(*_u32(a,uint32(l1)+32))
Fn11550(m,b,8681613,4,I)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
g:G=int64(*_i32(a,uint32(l1)+12))
Fn11550(m,b,9017198,3,G)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
H=int64(*_u32(a,uint32(l1)+16))
Fn11550(m,b,9016816,3,H)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
h:D=int64(*_i32(a,uint32(l1)+20))
Fn11550(m,b,8530283,6,D)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+24)
Fn11553(m,b,8929425,5,base.F64_convert_i32_s(q))
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1)+28)
Fn11553(m,b,8929479,5,base.F64_convert_i32_s(s))
a=m.M
t=m.ExcPending
if t!=0{goto a
}
E=int64(*_i32(a,uint32(l1)+12))
Fn11550(m,b,9017198,3,E)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
F=int64(*_u32(a,uint32(l1)+16))
Fn11550(m,b,9016816,3,F)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
}
func Fn5321(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,Q,w,aw,x,R,y,z,ax,S,ay,T,k,b,az int32
var U,V,W,X,A,d,B,e,C,aA,aB,D,Y,Z,aa,p int32
var q,aC,aD,aE,ab,ac,E,f,F,g,G,aF,aG,H,ad,ae int32
var af,r,s,aH,aI,aJ,ag,ah,I,h,J,i,K,aK,aL,L int32
var ai,aj,ak,t,u,aM,aN,aO,aP,al,aQ,am,aR,an,c,ao int32
var ap,aS,aT,N,aq,aU,aV,ar,as,aW,aX,l,v,aY,aZ,a0 int32
var a1,a2,a3,a4,a5,O,at,a6,j,au,a7,av,a8,P,a9,ba int32
var bb,bc int32
_=bb
n=0
o=9317794
Fn37763(m)
a=m.M
Q=Fn37989(m,o,61)
a=m.M
if o==Q{goto l
}
w=Q-o
aw=int32(*_u8(a,uint32(w)+uint32(_consts[35])))
if aw!=0{k=n
goto c
}
x= *(*int32)(unsafe.Add(a,_consts[36]))
if x==0{k=n
goto c
}
R= *_i32(a,uint32(x))
if R==0{k=n
goto c
}
y=R
z=x+4
m:ax=Fn38000(m,o,y,w)
a=m.M
if ax==0{goto n
}
o:T= *_i32(a,uint32(z))
if T!=0{y=T
z=z+4
goto m
}
k=n
c:b=k
p:if b!=0{goto q
}
aP= *(*int32)(unsafe.Add(a,_consts[37]))
al=Fn13251(m,aP,9066081,12)
a=m.M
if al==0{goto r
}
aQ= *_i32(a,uint32(al))
am= *_i32(a,uint32(20+aQ))
aR= *(*int32)(unsafe.Add(a,_consts[7]))
if am!=0{goto s
}
an=aR
t:c=an
u:if c==0{goto v
}
ao= *_i32(a,uint32(c)+16)
if ao==4{goto w
}
N=ao
x:if N==3{goto y
}
ar=N
z:if ar!=2{goto j
}
as=2
aW=Fn13678(m,c+20,as,8746113,as)
a=m.M
if aW!=0{goto j
}
l=1
d:v=l
f:if v==0{goto b
}
aY=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if aY&1!=0{goto b
}
Fn13313(m,27990608)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn13313(m,27990664)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn13313(m,27990720)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn13313(m,27990776)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn13313(m,27990552)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn13313(m,27990832)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *(*int32)(unsafe.Add(a,_consts[39]))
O=a5
A:at= *_i32(a,uint32(O)+8)
Fn11415(m,O)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if at!=0{O=at
goto A
}
j= *(*int32)(unsafe.Add(a,_consts[40]))
if j==0{goto e
}
au= *_i32(a,uint32(j)+4)
if au&64!=0{goto e
}
a7= *_i32(a,uint32(j))
av=a7-1
*_i32(a,uint32(j))=av
if av!=0{goto e
}
if au&128!=0{goto B
}
Fn11415(m,j)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
e:P= *(*int32)(unsafe.Add(a,_consts[41]))
if P!=0{goto C
}
k:ba= *(*int32)(unsafe.Add(a,_consts[42]))
if ba!=3954{goto b
}
bb=27990520
bc= *(*int32)(unsafe.Add(a,_consts[43]))
*(*int32)(unsafe.Add(a,_consts[42]))=bc
*(*int32)(unsafe.Add(a,_consts[43]))=0
b:return 0
l:b=0
goto p
D:k=S+1
goto c
n:S=y+w
ay=int32(*_u8(a,uint32(S)))
if ay==61{goto D
}
goto o
q:az=Fn37997(m,b)
a=m.M
switch az-1{case 0:goto E
case 1:goto F
case 2:default:goto b
}
ab=8866974
ac=int32(*_u8(a,uint32(b)))
if ac!=0{goto G
}
af=ab
H:r=af
s=0
g:aH=Fn37838(m,s)
a=m.M
aI=int32(*_u8(a,uint32(r)))
aJ=Fn37838(m,aI)
a=m.M
if aH-aJ==0{goto b
}
ag=8578816
ah=int32(*_u8(a,uint32(b)))
if ah!=0{goto I
}
ak=ag
J:t=ak
u=0
h:aM=Fn37838(m,u)
a=m.M
aN=int32(*_u8(a,uint32(t)))
aO=Fn37838(m,aN)
a=m.M
v=base.B2i32(aM-aO==0)
goto f
F:V=8746113
W=int32(*_u8(a,uint32(b)))
if W!=0{goto K
}
aa=V
L:p=aa
q=0
i:aC=Fn37838(m,q)
a=m.M
aD=int32(*_u8(a,uint32(p)))
aE=Fn37838(m,aD)
a=m.M
v=base.B2i32(aC-aE==0)
goto f
E:U=int32(*_u8(a,uint32(b)))
v=base.B2i32(U==49)|base.B2i32(U==121)
goto f
K:X=1
A=b+X
d=V
B=X
e=W
M:C=int32(*_u8(a,uint32(d)))
if C==0{p=d
q=e
goto i
}
if B==0{p=d
q=e
goto i
}
if e!=C{goto N
}
O:D=1
Y=d+D
Z=int32(*_u8(a,uint32(A)))
if Z!=0{A=A+D
d=Y
B=B-D
e=Z
goto M
}
aa=Y
goto L
N:aA=Fn37838(m,e)
a=m.M
aB=Fn37838(m,C)
a=m.M
if aA!=aB{p=d
q=e
goto i
}
goto O
G:E=b+1
f=ab
F=2
g=ac
P:G=int32(*_u8(a,uint32(f)))
if G==0{r=f
s=g
goto g
}
if F==0{r=f
s=g
goto g
}
if g!=G{goto Q
}
R:H=1
ad=f+H
ae=int32(*_u8(a,uint32(E)))
if ae!=0{E=E+H
f=ad
F=F-H
g=ae
goto P
}
af=ad
goto H
Q:aF=Fn37838(m,g)
a=m.M
aG=Fn37838(m,G)
a=m.M
if aF!=aG{r=f
s=g
goto g
}
goto R
I:I=b+1
h=ag
J=2
i=ah
S:K=int32(*_u8(a,uint32(h)))
if K==0{t=h
u=i
goto h
}
if J==0{t=h
u=i
goto h
}
if i!=K{goto T
}
U:L=1
ai=h+L
aj=int32(*_u8(a,uint32(I)))
if aj!=0{I=I+L
h=ai
J=J-L
i=aj
goto S
}
ak=ai
goto J
T:aK=Fn37838(m,i)
a=m.M
aL=Fn37838(m,K)
a=m.M
if aK!=aL{t=h
u=i
goto h
}
goto U
r:c=0
goto u
s:an=am
goto t
v:l=0
goto d
w:ap=4
aS=Fn13678(m,c+20,ap,8879606,ap)
a=m.M
if aS!=0{aT= *_i32(a,uint32(c)+16)
N=aT
goto x
}
l=1
goto d
j:aX=Fn37968(m,c+20)
a=m.M
l=base.B2i32(aX!=0)
goto d
y:aq=3
aU=Fn13678(m,c+20,aq,8578816,aq)
a=m.M
if aU!=0{aV= *_i32(a,uint32(c)+16)
ar=aV
goto z
}
l=1
goto d
a:return 0
B:Fn38023(m,j)
a=m.M
goto e
C:a9= *_i32(a,uint32(P)+24)
*_i32(a,uint32(P)+24)=a9-1
goto k
goto k
}
func Fn5647(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,c,B,p,C,d,D,e,b,E,F,f,G,q,H,j int32
var k,r,s,t,g,u,h,v,I,l,J,K,L,n,N,O int32
var P,w,Q,R,i,x,S,T,y,U int32
var V,o,z int64
A=m.G0
c=A-16
m.G0=c
B= *_i32(a,uint32(l0)+28)
if B!=2{goto f
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[44]))
E=int32(*_u8(a,uint32(l0)+56))
if E==8{goto g
}
l=b
h:if l==0{goto i
}
K= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,K+20,0,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=c+16
return
f:p=2
Fn11502(m,p,p)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
D=m.ExcPending
if D==0{goto b
}
a:return
c:n=l0- -64
N=int32(*_u8(a,uint32(l0)+72))
if N==4{goto j
}
O=Fn11526(m,n,c+8,2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto e
}
w=0
Fn11503(m,9,2,w,w,n)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
g:if b==0{goto c
}
F= *_i32(a,uint32(e))
f= *_i32(a,uint32(F)+16)
if f==b{goto c
}
G=int32(*_u8(a,uint32(b)+16))
if G&1!=0{goto k
}
t=f
l:g= *_i32(a,uint32(t)+8)
u=base.B2i32(g==b)
if g==b{h=u
goto d
}
if g!=0{t=g
goto l
}
h=u
d:v=h
m:if v!=0{goto c
}
I= *(*int32)(unsafe.Add(a,_consts[44]))
l=I
goto h
k:q= *_i32(a,uint32(f)+312)
if q==0{goto n
}
H= *_i32(a,uint32(f)+328)
j=H
k=q-1
o:r= *_i32(a,uint32(j))
s=base.B2i32(r==b)
if r==b{h=s
goto d
}
if k!=0{j=j+4
k=k-1
goto o
}
h=s
goto d
n:v=0
goto m
i:Fn11503(m,9,1,0,18,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
e:R= *_i32(a,uint32(e))
i= *_i32(a,uint32(R-16))
if i==0{goto p
}
o= *_i64(a,uint32(c)+8)
z=0
if base.B2i32(o!=z)&base.B2i32(o&3==z)==0{goto q
}
Fn11511(m,2,9205109,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
j:V= *_i64(a,uint32(n))
*_i64(a,uint32(c)+8)=V
goto e
p:x=0
Fn13876(m,x,9048978,x)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
q:if i==0{y=1
goto r
}
T= *_i32(a,uint32(i)+764)
*_i32(a,uint32(i)+764)=base.I32_wrap_i64(o)
y=T
r: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(y)
goto b
}
func Fn5697(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,E,d,F,c,b,G,H,e,I,r,J,k,l,s,t int32
var u,f,v,g,w,K,n,L,N,O,o,x,y,P,Q,R int32
var h,S,p,T,z,U,A,B,V,C,i,j,W,X,D,Y int32
q= *_i32(a,uint32(l0)+28)
if uint32(q-3)<=4294967293{goto f
}
c=l0+48
b= *(*int32)(unsafe.Add(a,_consts[44]))
G=int32(*_u8(a,uint32(l0)+56))
if G==8{goto g
}
n=b
h:if n==0{goto i
}
N= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,N+20,0,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
f:Fn11502(m,1,2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
F=m.ExcPending
if F==0{return
}
a:return
b:if q!=1{goto j
}
U= *_i32(a,uint32(c))
A= *_i32(a,uint32(U-16))
if A==0{goto c
}
i=A
j=0
d:W=Fn36651(m,i,j)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(W)
return
g:if b==0{goto b
}
H= *_i32(a,uint32(c))
e= *_i32(a,uint32(H)+16)
if e==b{goto b
}
I=int32(*_u8(a,uint32(b)+16))
if I&1!=0{goto k
}
u=e
l:f= *_i32(a,uint32(u)+8)
v=base.B2i32(f==b)
if f==b{g=v
goto e
}
if f!=0{u=f
goto l
}
g=v
e:w=g
m:if w!=0{goto b
}
K= *(*int32)(unsafe.Add(a,_consts[44]))
n=K
goto h
k:r= *_i32(a,uint32(e)+312)
if r==0{goto n
}
J= *_i32(a,uint32(e)+328)
k=J
l=r-1
o:s= *_i32(a,uint32(k))
t=base.B2i32(s==b)
if s==b{g=t
goto e
}
if l!=0{k=k+4
l=l-1
goto o
}
g=t
goto e
n:w=0
goto m
i:Fn11503(m,9,1,0,18,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
c:D=0
Fn13876(m,D,9048978,D)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return
p:B=0
if h==B{i=p
j=B
goto d
}
V= *_i32(a,uint32(h)+16)
if V!=0{goto q
}
C=0
r:i=p
j=C
goto d
j:o=l0- -64
x=int32(*_u8(a,uint32(l0)+72))
if x!=6{goto s
}
R= *_i32(a,uint32(o))
h=R
t:S= *_i32(a,uint32(c))
p= *_i32(a,uint32(S-16))
if p!=0{goto p
}
goto c
u:T= *_i32(a,uint32(c))
z= *_i32(a,uint32(T-16))
if z==0{goto c
}
i=z
j=0
goto d
s:if x==1{goto u
}
y=Fn11520(m,o,2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if y!=0{h=y
goto t
}
Fn11503(m,9,2,0,5,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
q:C=h+20
goto r
}
func Fn5801(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var x,V,j,e,y,W,X,Y,Z,k,z,A,B,aa,C,ab int32
var b,f,D,ac,l,E,F,ad,n,o,p,G,H,I,q,J int32
var r,ae,af,c,K,L,N,s,ag,O,t,P,g,h,Q,ah int32
var ai,R,u,S,v,i,aj,ak,al,T,d int32
var U,am,an,w,ao int64
_=am
if l1==0{goto i
}
B= *_i32(a,uint32(l1)+16)
if B==0{goto e
}
aa=int32(*_u8(a,uint32(l1+B)+19))
if aa!=47{goto e
}
C= *_i32(a,uint32(l0)+60)
if C==0{goto j
}
ab= *_i32(a,uint32(l0)+56)
b=0
f=ab
D=C<<5
k:ac=int32(*_u8(a,uint32(f+8)))
if ac==0{c=b
goto b
}
l= *_i32(a,uint32(l1)+16)
E= *_i32(a,uint32(f))
F= *_i32(a,uint32(E)+48)
ad= *_i32(a,uint32(F)+16)
if uint32(ad)<uint32(l){goto l
}
n=0
if l==n{r=n
goto f
}
o=F+20
p=l1+20
G=l
m:H=int32(*_u8(a,uint32(o)))
I=int32(*_u8(a,uint32(p)))
if H==I{goto n
}
r=H-I
f:if r!=0{goto o
}
ae=Fn5802(m,l3,E,l2,l4)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
if ae== -1{d= -1
goto a
}
c=b+1
b:K=32
L=D-K
if L!=0{b=c
f=f+K
D=L
goto k
}
d=c
a:return d
i:x= *_i32(a,uint32(l0)+60)
if x==0{goto p
}
V= *_i32(a,uint32(l0)+56)
j=0
e=V
y=x<<5
q:W=int32(*_u8(a,uint32(e+8)))
if W!=0{goto r
}
k=j
s:z=32
A=y-z
if A!=0{j=k
e=e+z
y=A
goto q
}
d=k
goto a
p:return 0
r:X= *_i32(a,uint32(e))
Y=Fn5802(m,l3,X,l2,l4)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
if Y== -1{d= -1
goto a
}
k=j+1
goto s
c:return 0
e:N=l0+40
U= *_i64(a,uint32(l1)+8)
if U==0{goto t
}
w=U
u:s= *_i32(a,uint32(N)+16)
ag= *_i32(a,uint32(N)+12)
O= *_i32(a,uint32(s+(ag|base.I32_wrap_i64(w))<<2))
if O== -1{goto v
}
t=O+s
P= *_i32(a,uint32(t)+24)
if P==l1{v=t
goto g
}
g=t
h=P
w:ao= *_i64(a,uint32(g)+16)
if ao!=w{goto d
}
if h==0{goto d
}
Q= *_i32(a,uint32(h)+16)
ah= *_i32(a,uint32(l1)+16)
if Q!=ah{goto d
}
ai=Fn37983(m,h+20,l1+20,Q)
a=m.M
if ai==0{v=g
goto g
}
d:R= *_i32(a,uint32(g)+12)
if R== -1{goto x
}
u=R+s
S= *_i32(a,uint32(u)+24)
if S!=l1{g=u
h=S
goto w
}
v=u
g:i=v
h:if i==0{goto y
}
aj= *_i32(a,uint32(i))
ak=Fn5802(m,l3,aj,l2,l4)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
if ak== -1{goto z
}
T=1
A:d=T
goto a
j:return 0
l:c=b
goto b
n:q=1
J=G-q
if J!=0{o=o+q
p=p+q
G=J
goto m
}
r=n
goto f
o:c=b
goto b
t:am=Fn13772(m,l1)
a=m.M
an= *_i64(a,uint32(l1)+8)
w=an
goto u
v:i=0
goto h
x:i=0
goto h
y:return 0
z:T= -1
goto A
}
func Fn6243(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,g,c,o,p,q,h,e,i,r,s,j,t,u,b,v int32
var w,x,y,z,A,k,l,B,C,D,f,E,F,G,H,I int32
var J,K,L,N,d int32
_=w
n=m.G0
g=16
c=n-g
m.G0=c
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(c)+4)=q
h=8
*_i32(a,uint32(c))=c+h
e=2
if p==h{goto e
}
i=0
f:r=Fn11539(m,o,i,9242667,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{d=e
goto b
}
j= *_i32(a,uint32(c)+8)
t=int32(*_u8(a,uint32(j)+8))
if t==8{goto g
}
h:v= *(*int32)(unsafe.Add(a,_consts[46]))
w=Fn11970(m,v,8421528,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=e
b: *_i32(a,uint32(l1)+8)=d
m.G0=c+16
return
e:i=l0+g
goto f
a:return
i:y=Fn6590(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y<0{goto j
}
k=int32(*_u16(a,uint32(b)+148))
if k&2!=0{goto k
}
if k&1==0{d=e
goto b
}
C=Fn6489(m,b,9835890,17)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C<0{d=e
goto b
}
f=Fn6501(m,b,c+12)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if f==0{d=e
goto b
}
F= *_i32(a,uint32(c)+12)
if F!=3{goto d
}
G=int32(*_u8(a,uint32(f)))
if G!=43{goto d
}
H=int32(*_u8(a,uint32(f)+1))
if H==79{goto l
}
d:Fn11415(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=e
goto b
g:u= *_i32(a,uint32(j))
b= *_i32(a,uint32(u-8))
if b!=0{goto i
}
goto h
j:Fn6055(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=e
goto b
c:Fn6591(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=0
*_u16(a,uint32(b)+148)=uint16(N)
d=3
goto b
k:l= *_i32(a,uint32(b)+164)
if l!=0{goto m
}
n: *_i64(a,uint32(b)+168)=0
goto c
m:Fn11415(m,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+164)=0
goto n
l:J=int32(*_u8(a,uint32(f)+2))
Fn11415(m,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=75{d=e
goto b
}
goto c
goto c
}
func Fn6410(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,b,s,i,t,d,u,v,w,j,x,g,k,y,z,e int32
var l,c,A,B,h,f,n,o,C,D,E,F,G,H,p,I int32
var J,K,q int32
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
s= *_i32(a,uint32(l0)+28)
if s!=1{goto e
}
v=int32(*_u8(a,uint32(l0)+56))
switch v-6{case 0:goto f
case 1:goto g
default:}
o=0
Fn10898(m,o,2,8849931,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:q= -1
h:m.G0=b+16
return q
e:i=1
Fn11502(m,i,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
u=m.ExcPending
if u==0{goto c
}
a:return 0
i:p=0
Fn10898(m,p,2,9599742,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b))
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
b:G= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=G
H= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=H
q=0
goto h
f:Fn6483(m,b,1,9187502,7)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+48)
Fn6526(m,b,E,l1,l4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
g:w= *_i32(a,uint32(l0)+48)
j= *_i32(a,uint32(w)+24)
if j==0{goto c
}
Fn6483(m,b,j,9187502,7)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g= *_i32(a,uint32(l0)+48)
k= *_i32(a,uint32(g)+20)
if k==0{goto b
}
y= *_i32(a,uint32(g)+8)
z= *_i32(a,uint32(g)+16)
e=z
l=k
c=65535
j:A=int32(*_u8(a,uint32(e+8)))
if A==0{f=c
goto d
}
Fn6527(m,b,e,l1,l4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if l4==0{f=c
goto d
}
h=int32(*_u16(a,uint32(l4)))
if c==65535{f=h
goto d
}
if h!=c{goto i
}
f=h
d:n=l-1
if n!=0{e=e+(32-y<<2&16)
l=n
c=f
goto j
}
goto b
goto b
}
func Fn6670(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,f,c,q,r,s,g,t,u,h,v,w,i,j,x,b int32
var d,y,e,z,A,B,C,D,k,E,l,F,G,H,n,I int32
var o,J,K int32
_=B
p=m.G0
f=16
c=p-f
m.G0=c
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(c)+4)=s
*_i32(a,uint32(c))=c+12
if r==8{goto f
}
g=0
g:t=Fn11539(m,q,g,9242667,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto h
}
h= *_i32(a,uint32(c)+12)
v=int32(*_u8(a,uint32(h)+8))
if v!=8{goto b
}
w= *_i32(a,uint32(h))
i= *_i32(a,uint32(w-8))
if i==0{goto b
}
j= *_i32(a,uint32(i)+12)
if j!=0{goto i
}
b: *_i32(a,uint32(l1)+8)=2
c:m.G0=c+16
return
f:g=l0+f
goto g
a:return
h: *_i32(a,uint32(l1)+8)=2
goto c
i:x=m.G0
b=x-32
m.G0=b
d=Fn11437(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d)+16)=7
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
e=0
*_u8(a,uint32(d)+27)=uint8(e)
z= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(d)+20)=z
A= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(d)+23)=A
*_i32(a,uint32(b)+24)=262
*_i32(a,uint32(b)+16)=d
B=Fn12020(m,j,b+16,b,e,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u8(a,uint32(b)+25))
if D==0{goto d
}
k= *_i32(a,uint32(b)+16)
E= *_i32(a,uint32(k))
l=E-1
*_i32(a,uint32(k))=l
if l!=0{goto d
}
F= *_i32(a,uint32(b)+16)
Fn13802(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d:H=int32(*_u8(a,uint32(b)+9))
if H==0{goto e
}
n= *_i32(a,uint32(b))
I= *_i32(a,uint32(n))
o=I-1
*_i32(a,uint32(n))=o
if o!=0{goto e
}
J= *_i32(a,uint32(b))
Fn13802(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e:m.G0=b+32
goto c
}
func Fn6681(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){a:=m.M
var e,b,c,n,o,p,q,d,r,f,s,t,u,v,g,w int32
var h,x,y,z,i,A,j,B,C,D,k,E,l,F,G int32
_=t
e=m.G0
b=e+ -64
m.G0=b
if l3<=0{goto b
}
c=Fn11437(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(c)+16)=6
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
o=0
*_u8(a,uint32(c)+26)=uint8(o)
p= *(*int32)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(c)+20)=p
q=int32(*(*uint16)(unsafe.Add(a,_consts[51])))
*_u16(a,uint32(c)+24)=uint16(q)
*_i32(a,uint32(b)+56)=262
*_i32(a,uint32(b)+48)=c
d=Fn11462(m,(l1+28)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(d)+16)=l1
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if l1!=0{goto e
}
f:s=0
*_u8(a,uint32(l1+f))=uint8(s)
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=l3
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=d
t=Fn12020(m,l2,e+-16,e+-32,2,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=int32(*_u8(a,uint32(b)+57))
if v==0{goto c
}
g= *_i32(a,uint32(b)+48)
w= *_i32(a,uint32(g))
h=w-1
*_i32(a,uint32(g))=h
if h!=0{goto c
}
x= *_i32(a,uint32(b)+48)
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z=int32(*_u8(a,uint32(b)+9))
if z==0{goto d
}
i= *_i32(a,uint32(b))
A= *_i32(a,uint32(i))
j=A-1
*_i32(a,uint32(i))=j
if j!=0{goto d
}
B= *_i32(a,uint32(b))
Fn13802(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d:D=int32(*_u8(a,uint32(b)+41))
if D==0{goto b
}
k= *_i32(a,uint32(b)+32)
E= *_i32(a,uint32(k))
l=E-1
*_i32(a,uint32(k))=l
if l!=0{goto b
}
F= *_i32(a,uint32(b)+32)
Fn13802(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b- -64
return
a:return
e:base.MemoryCopy(m,f,l0,l1)
goto f
}
func Fn7221(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,q,r,s,c,h,t,u,i,v,w,x,y,z,d int32
var j,A,e,B,k,C,D,E,g,l,f,F,G,n,H,I int32
var J,K,L,N,o,O int32
_,_=D,L
p=m.G0
b=p-16
m.G0=b
q= *_i32(a,uint32(l0)+28)
if q!=0{goto c
}
s= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(s-16))
if c==0{goto d
}
w= *_i32(a,uint32(c)+312)
if w!=0{goto e
}
*_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
a:m.G0=b+16
return
c:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{goto a
}
b:return
d:h= *(*int32)(unsafe.Add(a,_consts[17]))
if h!=0{goto f
}
g:i=0
Fn13876(m,i,8521472,i)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
f:t= *_i32(a,uint32(h)+16)
u= *(*int32)(unsafe.Add(a,_consts[52]))
if t==u{goto a
}
goto g
e:x=Fn13254(m)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=x
z= *_i32(a,uint32(c)+312)
if z==0{goto a
}
d=0
j=0
h:A= *_i32(a,uint32(c)+328)
e= *_i32(a,uint32(A+d))
B= *_i32(a,uint32(e)+16)
if B&268435456!=0{goto i
}
k=27996664
j:C= *_i32(a,uint32(k))
D=Fn11547(m,b,C)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
g= *_i32(a,uint32(b))
*_i32(a,uint32(g-8))=0
*_i32(a,uint32(g-16))=e
*_i32(a,uint32(g-12))=e
l= *_i32(a,uint32(b))
f= *_i32(a,uint32(e)+4)
*_i32(a,uint32(l)+32)=f
F=int32(*_u8(a,uint32(f)+4))
if F&64!=0{goto k
}
G= *_i32(a,uint32(f))
*_i32(a,uint32(f))=G+1
n=262
l: *_i32(a,uint32(l)+40)=n
H= *_i32(a,uint32(l1))
I= *_i32(a,uint32(c)+328)
J= *_i32(a,uint32(I+d))
K= *_i32(a,uint32(J)+4)
L=Fn13286(m,H,K,b)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
o=j+1
O= *_i32(a,uint32(c)+312)
if uint32(o)<uint32(O){d=d+4
j=o
goto h
}
goto a
i:k=27996660
goto j
k:n=6
goto l
}
func Fn7355(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,c,j,k,f,l,n,o,g,p,q,r,s,t,u int32
var v,w,x,d,y,z,A,B,C,D,E,h,F,e int32
var G int64
_=B
i=m.G0
b=i-32
m.G0=b
*_i32(a,uint32(b)+28)=l0
c=Fn11437(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=0
*_u8(a,uint32(c)+28)=uint8(k)
*_i64(a,uint32(c)+20)=5642809480346686303
*_i32(a,uint32(c)+16)=8
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
*_i32(a,uint32(b)+16)=1
f=Fn9432(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+4)=f
n=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if n==1{goto c
}
d:g=Fn9440(m,b+8,b+28,l0+l1,b+4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+4)
Fn9433(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g==0{goto e
}
f:t=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if t!=0{goto g
}
h:v=int32(*_u8(a,uint32(b)+16))
if v==1{goto i
}
j:d=Fn11437(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i64(a,uint32(d))=111669149698
*_i32(a,uint32(d)+24)=0
*(*int32)(unsafe.Add(a,_consts[54]))=778
z=27997200
*(*int32)(unsafe.Add(a,_consts[55]))=d
A= *_i32(a,uint32(b)+16)
*_i32(a,uint32(d)+16)=A
G= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d)+8)=G
B=Fn13287(m,28089216,c,z)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u8(a,uint32(c)+4))
if D&64!=0{goto b
}
E= *_i32(a,uint32(c))
h=E-1
*_i32(a,uint32(c))=h
if h!=0{goto b
}
Fn11415(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+32
e=0
return e-base.B2i32(g==e)&base.B2i32(l1!=e)
a:return 0
c:o=1
*_u8(a,uint32(f)+40)=uint8(o)
goto d
e:Fn13803(m,b+8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+16)=1
goto f
g:Fn13803(m,27997200)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto h
i:w=Fn13254(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=w
goto j
}
func Fn7658(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,c,f,z,A,j,B,k,l,d,C,D,e,n,E,o int32
var b,g,F,h,i,p,G,q,r,H,s,I,t,u,v,J int32
var w,K,L,N,O,P,x int32
var Q,R int64
_,_=L,O
y=m.G0
c=y-16
m.G0=c
f=Fn38022(m,56)
a=m.M
z= *_i32(a,uint32(l0)+24)
Fn13253(m,f,z,5801,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j= *_i32(a,uint32(l0)+20)
if j!=0{goto e
}
f:m.G0=c+16
return f
a:return 0
e:B= *_i32(a,uint32(l0)+16)
k=0
l=j
d=B
g:C=int32(*_u8(a,uint32(l0)+8))
if C&4!=0{goto h
}
D= *_i32(a,uint32(d)+24)
e=D
n=d+32
i:E=int32(*_u8(a,uint32(d)+8))
if E==0{goto b
}
o= *_i32(a,uint32(d))
b=Fn38022(m,16)
a=m.M
Q= *_i64(a,uint32(o)+8)
*_i64(a,uint32(b)+8)=Q
R= *_i64(a,uint32(o))
*_i64(a,uint32(b))=R
g= *_i32(a,uint32(b)+12)
if g!=0{goto j
}
k:p= *_i32(a,uint32(b)+8)
if p==0{goto c
}
G= *_i32(a,uint32(p)+16)
if G==0{goto c
}
q=b+8
r=Fn13251(m,l1,q,4)
a=m.M
if r!=0{goto l
}
s=0
m: *_i32(a,uint32(q))=s
c:I= *_i32(a,uint32(b)+4)
if I!=0{goto n
}
o:if e!=0{goto p
}
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=b
O=Fn13301(m,f,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:x=l-1
if x!=0{k=e
l=x
d=n
goto g
}
goto f
h:e=k
n=d+16
goto i
j:F=Fn37997(m,g)
a=m.M
h=F+1
i=Fn38022(m,h)
a=m.M
if i==0{goto d
}
if h==0{goto d
}
base.MemoryCopy(m,i,g,h)
d: *_i32(a,uint32(b)+12)=i
goto k
l:H= *_i32(a,uint32(r))
s=H
goto m
n:t=4
u=b+t
v=Fn13251(m,l1,u,t)
a=m.M
if v!=0{goto q
}
w=0
r: *_i32(a,uint32(u))=w
goto o
q:J= *_i32(a,uint32(v))
w=J
goto r
p:K= *_i32(a,uint32(e)+16)
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=b
L=Fn13291(m,f,e+20,K,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
goto b
}
func Fn7888(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,i,b,j,k,l,n,o,p,q,r,e,s,t,u,f int32
var c,v,g,w,x,y,z,A,B,C,D,E,F,G,H int32
var h,I int64
_,_,_=q,t,E
d=0
i=m.G0
b=i-48
m.G0=b
*_i32(a,uint32(b)+44)=d
*_i64(a,uint32(b)+32)=32
*_i32(a,uint32(b)+28)=d
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+32
*_i32(a,uint32(b)+12)=b+28
*_i32(a,uint32(b)+8)=b+44
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b))=b+40
k=Fn11538(m,j,8785017,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto d
}
h= *_i64(a,uint32(b)+32)
if uint64(h-65)<=18446744073709551566{goto e
}
e= *_i32(a,uint32(b)+28)
if e==0{goto c
}
if 4294967246<uint32(e-65){goto c
}
s= *(*int32)(unsafe.Add(a,_consts[56]))
t=Fn11970(m,s,8824142,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+48
return
a:return
d:n= *(*int32)(unsafe.Add(a,_consts[17]))
Fn7880(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:p= *(*int32)(unsafe.Add(a,_consts[56]))
q=Fn11970(m,p,8824403,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
c:f=base.I32_wrap_i64(h)
c=Fn11462(m,(f+28)&248)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
w= *_i32(a,uint32(b)+32)
x= *_i32(a,uint32(b)+40)
I=int64(*_u32(a,uint32(b)+24))
y= *_i32(a,uint32(b)+44)
z= *_i32(a,uint32(b)+28)
A=Fn36904(m,g,w,x,I,y,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
G= *_i32(a,uint32(b)+32)
H=0
*_u8(a,uint32(g+G))=uint8(H)
goto b
}
Fn11415(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[56]))
E=Fn11970(m,D,8647430,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
goto b
}
func Fn7904(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,g,h,i,j,k,l,n,o,p,q,r,b,s,d int32
var e,t int32
var u,v,w,x,y,z,A,B,C,D,E,F int64
f=m.G0
c=f-32
m.G0=c
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+12)=c+20
*_i32(a,uint32(c)+8)=c+28
*_i32(a,uint32(c)+4)=c+16
*_i32(a,uint32(c))=c+24
h=Fn11538(m,g,8549570,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto c
}
l= *_i32(a,uint32(c)+16)
if l!=64{goto d
}
p= *_i32(a,uint32(c)+20)
if p!=32{goto e
}
b=Fn11445(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+16)=96
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
d= *_i32(a,uint32(c)+24)
u= *_i64(a,uint32(d)+48)
*_i64(a,uint32(b)+68)=u
v= *_i64(a,uint32(d)+40)
*_i64(a,uint32(b)+60)=v
w= *_i64(a,uint32(d)+32)
*_i64(a,uint32(b)+52)=w
x= *_i64(a,uint32(d)+24)
*_i64(a,uint32(b)+44)=x
y= *_i64(a,uint32(d)+16)
*_i64(a,uint32(b)+36)=y
z= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+28)=z
A= *_i64(a,uint32(d))
*_i64(a,uint32(b)+20)=A
B= *_i64(a,uint32(d)+56)
*_i64(a,uint32(b)+76)=B
e= *_i32(a,uint32(c)+28)
C= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+108)=C
D= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+100)=D
E= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+92)=E
F= *_i64(a,uint32(e))
*_i64(a,uint32(b)+84)=F
*_i32(a,uint32(l1))=b
*_i32(a,uint32(l1)+8)=262
t=0
*_u8(a,uint32(b)+116)=uint8(t)
b:m.G0=c+32
return
a:return
c:j= *(*int32)(unsafe.Add(a,_consts[17]))
Fn7880(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
d:n= *(*int32)(unsafe.Add(a,_consts[56]))
Fn11514(m,n,1,8838693,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:q= *(*int32)(unsafe.Add(a,_consts[56]))
Fn11514(m,q,2,8838962,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn7959(m*base.Module,l0 int32,l1 int32){a:=m.M
var aO,b,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,i,d,w int32
var a0,x,a1,y,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,z,j int32
var A,B,C,D,E,k,l,n,F,G,H,I,J,K,L,N int32
var e,O,P,f,Q,R,g,S,T,h,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,o,p,ar,as,at,au,av,aw,ax,ay,q,r,az,aA,aB int32
var aC,aD,aE,aF,s,t,aG,aH,aI,aJ,aK,aL,u,v,aM,aN int32
var c,bc,bd,be int32
var bf,bg,bh,bi,bj,bk,bl int64
aO=m.G0
b=aO-96
m.G0=b
aP= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+28
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b))=b+40
aQ=Fn11538(m,aP,8549570,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ== -1{goto c
}
aU= *_i32(a,uint32(b)+32)
if aU!=24{goto d
}
aX= *_i32(a,uint32(b)+28)
if aX!=32{goto e
}
i= *_i32(a,uint32(b)+40)
d= *_i32(a,uint32(b)+36)
w=12
a0= *_i32(a,uint32(i+w))
x=8
a1= *_i32(a,uint32(i+x))
y=4
a2= *_i32(a,uint32(i+y))
a3= *_i32(a,uint32(d+28))
a4= *_i32(a,uint32(d+24))
a5= *_i32(a,uint32(d+20))
a6= *_i32(a,uint32(d+16))
a7= *_i32(a,uint32(d+w))
a8= *_i32(a,uint32(d+x))
a9= *_i32(a,uint32(d+y))
ba= *_i32(a,uint32(i))
bb= *_i32(a,uint32(d))
z=ba
j=bb
A=857760878
B=1634760805
C=2036477234
D=a0
E=a2
k=a7
l=a8
n=a9
F=a3
G=a4
H=a6
I=1797285236
J=a1
K=a5
L=10
f:N=j+B
e=16
O=base.I32_rotl(z^N,e)
P=O+H
f=12
Q=base.I32_rotl(P^j,f)
R=Q+N
g=8
S=base.I32_rotl(R^O,g)
T=S+P
h=7
U=base.I32_rotl(T^Q,h)
V=k+I
W=base.I32_rotl(D^V,e)
X=W+F
Y=base.I32_rotl(X^k,f)
Z=Y+V
aa=U+Z
ab=C+l
ac=base.I32_rotl(J^ab,e)
ad=ac+G
ae=base.I32_rotl(ad^l,f)
af=ae+ab
ag=base.I32_rotl(af^ac,g)
ah=base.I32_rotl(aa^ag,e)
ai=A+n
aj=base.I32_rotl(E^ai,e)
ak=aj+K
al=base.I32_rotl(ak^n,f)
am=al+ai
an=base.I32_rotl(am^aj,g)
ao=an+ak
ap=ah+ao
aq=base.I32_rotl(ap^U,f)
o=aq+aa
p=base.I32_rotl(o^ah,g)
ar=p+ap
as=base.I32_rotl(W^Z,g)
at=as+X
au=base.I32_rotl(at^Y,h)
av=au+af
aw=base.I32_rotl(av^an,e)
ax=aw+T
ay=base.I32_rotl(ax^au,f)
q=ay+av
r=base.I32_rotl(q^aw,g)
az=r+ax
aA=ad+ag
aB=base.I32_rotl(aA^ae,h)
aC=aB+am
aD=base.I32_rotl(aC^S,e)
aE=aD+at
aF=base.I32_rotl(aE^aB,f)
s=aF+aC
t=base.I32_rotl(s^aD,g)
aG=t+aE
aH=base.I32_rotl(al^ao,h)
aI=aH+R
aJ=base.I32_rotl(aI^as,e)
aK=aJ+aA
aL=base.I32_rotl(aK^aH,f)
u=aL+aI
v=base.I32_rotl(u^aJ,g)
aM=v+aK
aN=L-1
if aN!=0{z=t
j=base.I32_rotl(ar^aq,h)
A=s
B=u
C=q
D=v
E=r
k=base.I32_rotl(az^ay,h)
l=base.I32_rotl(aG^aF,h)
n=base.I32_rotl(aM^aL,h)
F=aG
G=aM
H=az
I=o
J=p
K=ar
L=aN
goto f
}
*_i32(a,uint32(b+44))=u
*_i32(a,uint32(b+72))=v
*_i32(a,uint32(b+68))=p
*_i32(a,uint32(b+64))=r
*_i32(a,uint32(b+60))=t
*_i32(a,uint32(b+56))=o
*_i32(a,uint32(b+52))=q
*_i32(a,uint32(b+48))=s
*_i32(a,uint32(b+76))=1
bf= *_i64(a,uint32(i+16))
*_i64(a,uint32(b+88))=0
*_i64(a,uint32(b+80))=bf
c=Fn11442(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(c)+16)=52
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
bd=0
*_u8(a,uint32(c)+72)=uint8(bd)
bg= *_i64(a,uint32(b)+44)
*_i64(a,uint32(c)+20)=bg
bh= *_i64(a,uint32(b)+52)
*_i64(a,uint32(c)+28)=bh
bi= *_i64(a,uint32(b)+60)
*_i64(a,uint32(c)+36)=bi
bj= *_i64(a,uint32(b)+68)
*_i64(a,uint32(c)+44)=bj
bk= *_i64(a,uint32(b)+76)
*_i64(a,uint32(c)+52)=bk
bl= *_i64(a,uint32(b)+84)
*_i64(a,uint32(c)+60)=bl
be= *_i32(a,uint32(b)+92)
*_i32(a,uint32(c)+68)=be
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
b:m.G0=b+96
return
a:return
c:aS= *(*int32)(unsafe.Add(a,_consts[17]))
Fn7880(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
d:aV= *(*int32)(unsafe.Add(a,_consts[56]))
Fn11514(m,aV,1,8839673,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
e:aY= *(*int32)(unsafe.Add(a,_consts[56]))
Fn11514(m,aY,2,8838509,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
goto b
}
func Fn8298(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,i,u,d,v,j,c,k,l,w,x,y,n,z int32
var e,A,f,B,g,C,D,o,p,q,h,E,F,r,G int32
_=x
s=m.G0
b=s-32
m.G0=b
t= *_i32(a,uint32(l0)+28)
if t!=2{goto d
}
j= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(j-16))
k= *_i32(a,uint32(c)+20)
if k&1!=0{goto e
}
if k&2==0{goto f
}
l=9478948
g:w= *(*int32)(unsafe.Add(a,_consts[57]))
x=Fn11970(m,w,l,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+32
return
d:i=2
Fn11502(m,i,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return
f:n= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+8)=n
z= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(b)+4)=z
e= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(b))=e
if n&65280!=0{goto h
}
i:f= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+24)=f
B= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(b)+20)=B
g= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+16)=g
if f&65280!=0{goto j
}
k:D= *_i32(a,uint32(j-8))
if D!=0{goto c
}
o=6373
p=f&255
if p==5{goto l
}
q=o
m:if p==4{goto n
}
h=q
o:E= *_i32(a,uint32(c)+16)
if E==0{goto p
}
F= *_i32(a,uint32(c)+12)
if h==F{goto c
}
r=o
q: *_i32(a,uint32(c)+12)=r
c:Fn8295(m,c,b,l0+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
e:l=9477748
goto g
h:A= *_i32(a,uint32(e))
*_i32(a,uint32(e))=A+1
goto i
j:C= *_i32(a,uint32(g))
*_i32(a,uint32(g))=C+1
goto k
l:q=6375
goto m
n:h=6374
goto o
p:r=h
goto q
}
func Fn8380(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,u,v,b,w,i,x,j,y,c,k,z,A,B int32
var e,C,f,D,E,F,G,l,H,I,d,J,g,K,n,L int32
var h,o,N,p,O,P,Q,q,R int32
var S,T int64
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
m.G0=t-32
u= *_i32(a,uint32(l0)+28)
if u!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(b-56))
if w== -1{goto f
}
j=b-128
Fn8376(m,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=b-104
k= *_i32(a,uint32(c))
z= *_i32(a,uint32(k)+64)
A= *_i32(a,uint32(z)+16)
m.T0[A].(func(*base.Module,int32))(m,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=b+ -64
S= *_i64(a,uint32(e))
*_i64(a,uint32(e))=S+1
Fn8376(m,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f= *_i32(a,uint32(c))
if f==0{goto b
}
D= *_i32(a,uint32(f)+64)
E= *_i32(a,uint32(D)+4)
F=m.T0[E].(func(*base.Module,int32)int32)(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto b
}
l= *_i32(a,uint32(c))
H= *_i32(a,uint32(l)+64)
I= *_i32(a,uint32(H)+8)
d=m.T0[I].(func(*base.Module,int32)int32)(m,l)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if d==0{goto c
}
g= *_i32(a,uint32(d))
K= *_i32(a,uint32(d)+4)
n= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b-88))=n
*_i32(a,uint32(b-92))=K
*_i32(a,uint32(b-96))=g
if n&65280==0{goto c
}
L= *_i32(a,uint32(g))
*_i32(a,uint32(g))=L+1
c:h=b-80
o= *_i32(a,uint32(c))
N= *_i32(a,uint32(o)+64)
p= *_i32(a,uint32(N)+12)
if p!=0{goto g
}
T= *_i64(a,uint32(e))
*_i64(a,uint32(h))=T
q=4
h: *_i32(a,uint32(b-72))=q
b:R=m.G0
m.G0=R+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return
f:i=0
Fn13876(m,i,9057933,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:m.T0[p].(func(*base.Module,int32,int32))(m,o,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[17]))
if P==0{goto b
}
Fn13803(m,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
q=0
goto h
}
func Fn8401(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,c,o,g,p,q,r,d,s,t,u,v,w int32
var e,x,y,h,f,z,A,B,C,D,E,i,F,j,G,H int32
var I,J,K,L int64
_,_=s,B
k=m.G0
b=k-96
m.G0=b
l= *_i32(a,uint32(l0)+28)
if l!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(c-56))
if o== -1{goto d
}
q= *_i32(a,uint32(c-128))
r= *_i32(a,uint32(c-112))
d=0
s=Fn13433(m,q,r,d,8761118,11,b+80,d,d,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[17]))
if u!=0{goto e
}
w= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+8)=w
I= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b))=I
e= *_i32(a,uint32(c-28))
*_i32(a,uint32(b)+16)=e
x=int32(*_u8(a,uint32(e)+4))
if x&64!=0{goto f
}
y= *_i32(a,uint32(e))
*_i32(a,uint32(e))=y+1
h=262
g: *_i32(a,uint32(b)+24)=h
J=int64(*_u32(a,uint32(c-24)))
f=4
*_i32(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=J
K= *_i64(a,uint32(c-48))
*_i32(a,uint32(b)+56)=f
*_i64(a,uint32(b)+48)=K
L= *_i64(a,uint32(c-40))
*_i32(a,uint32(b)+72)=f
*_i64(a,uint32(b)+64)=L
z= *_i32(a,uint32(l0)+16)
A= *_i32(a,uint32(z)+16)
B=Fn11548(m,l1,A,5,b,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn13803(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=int32(*_u8(a,uint32(b)+25))
if E==0{goto b
}
i= *_i32(a,uint32(b)+16)
F= *_i32(a,uint32(i))
j=F-1
*_i32(a,uint32(i))=j
if j!=0{goto b
}
G= *_i32(a,uint32(b)+16)
Fn11415(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+96
return
c:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
d:g=0
Fn13876(m,g,9057933,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:Fn13803(m,b+80)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
f:h=6
goto g
}
func Fn8447(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,y,n,b,z,A,B,C,D,o,p,d,q,r int32
var s,t,u,E,c,F,e,G,v,H,I,J,K,L,N,O int32
var P,Q,w,x,R,S,f,g,h,i,T int32
_=R
j=0
k= *_i32(a,uint32(l0)+28)
if uint32(k-3)<=4294967293{goto g
}
n=9
b=l0+48
z=int32(*_u8(a,uint32(b)+8))
switch z-7{case 0:o=1
goto h
case 1:goto i
default:}
o=0
h:p=o
j:if p==0{goto k
}
d=1
if k==d{c=d
goto c
}
q=int32(*_u8(a,uint32(l0)+72))
if q==3{c=d
goto c
}
r=2
if q==r{goto l
}
s=2
t=l0- -64
u=Fn11523(m,t,s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if u==2{f=t
g=r
h=s
i=n
goto b
}
c=base.B2i32(u!=0)
c:F=int32(*_u8(a,uint32(l0)+56))
if F!=7{goto m
}
if c==0{goto d
}
e= *_i32(a,uint32(l0)+48)
G= *_i32(a,uint32(l0)+52)
v= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+8)=v
*_i32(a,uint32(l1)+4)=G
*_i32(a,uint32(l1))=e
if v&65280==0{goto e
}
H= *_i32(a,uint32(e))
*_i32(a,uint32(e))=H+1
return
b:Fn11503(m,i,h,0,g,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return
g:l=1
Fn11502(m,l,2)
a=m.M
y=m.ExcPending
if y==0{f=0
g=j
h=j
i=l
goto b
}
a:return
i:A= *_i32(a,uint32(b))
B= *_i32(a,uint32(A)+16)
C= *(*int32)(unsafe.Add(a,_consts[58]))
D=Fn13699(m,B,C)
a=m.M
p=D
goto j
k:f=b
g=10
h=1
i=n
goto b
e:return
f:R=Fn8446(m,b,x,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto e
m:P=Fn13254(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=P
if c!=0{goto n
}
w=6424
o:x=w
goto f
d:L= *_i32(a,uint32(b))
N=Fn13323(m,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=N
return
l:I=int32(*_u8(a,uint32(l0)+56))
if I==7{goto d
}
J=Fn13254(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=J
x=6424
goto f
n:w=6425
goto o
}
func Fn8580(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,c,g,t,e,u,h,v,w,b,i,d,x,y,z,A int32
var B,j,k,C,l,n,D,E,f,o,p,F,G,H,q,I int32
var J,r,K,L int32
_=K
s=m.G0
c=s-80
m.G0=c
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=0
if g&-2!=2{goto d
}
h=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==10{goto e
}
b=h
f:i=int32(*_u8(a,uint32(b)+8))
if i==7{goto g
}
k=i
h:if k==8{goto b
}
Fn11503(m,9,1,0,6,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:m.G0=c+80
return
d:Fn11502(m,2,3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
u=m.ExcPending
if u==0{goto c
}
a:return
e:w= *_i32(a,uint32(h))
b=w+8
goto f
b:l=l0- -64
n=c+56
D=Fn11608(m,l,c+8,n,c+4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto i
}
Fn11603(m,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_u8(a,uint32(b)+8))
if H==8{goto j
}
k:if g!=2{goto l
}
r=0
m:K=Fn8581(m,c+8,b,r,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto c
g:d= *_i32(a,uint32(b))
x= *_i32(a,uint32(d))
if uint32(x)<2{goto b
}
y=Fn13279(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=y
A=int32(*_u8(a,uint32(d)+4))
if A&64!=0{goto b
}
B= *_i32(a,uint32(d))
*_i32(a,uint32(d))=B-1
j=int32(*_u8(a,uint32(b)+8))
if j==7{goto b
}
k=j
goto h
i:f= *_i32(a,uint32(c)+4)
if f!=0{goto n
}
o=9
o:if f!=0{goto p
}
p=12
q:Fn11503(m,o,2,f,p,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
n:o=2
goto o
p:p=0
goto q
j:q=0
Fn10898(m,q,8192,9079214,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[17]))
if J!=0{goto c
}
goto k
l:r=l0+80
goto m
}
func Fn8582(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,c,g,t,e,u,h,v,w,b,i,d,x,y,z,A int32
var B,j,k,C,l,n,D,E,f,o,p,F,G,H,q,I int32
var J,r,K,L int32
_=K
s=m.G0
c=s-80
m.G0=c
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=0
if g&-2!=2{goto d
}
h=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==10{goto e
}
b=h
f:i=int32(*_u8(a,uint32(b)+8))
if i==7{goto g
}
k=i
h:if k==8{goto b
}
Fn11503(m,9,1,0,6,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:m.G0=c+80
return
d:Fn11502(m,2,3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
u=m.ExcPending
if u==0{goto c
}
a:return
e:w= *_i32(a,uint32(h))
b=w+8
goto f
b:l=l0- -64
n=c+56
D=Fn11608(m,l,c+8,n,c+4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto i
}
Fn11603(m,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_u8(a,uint32(b)+8))
if H==8{goto j
}
k:if g!=2{goto l
}
r=0
m:K=Fn8581(m,c+8,b,r,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto c
g:d= *_i32(a,uint32(b))
x= *_i32(a,uint32(d))
if uint32(x)<2{goto b
}
y=Fn13279(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=y
A=int32(*_u8(a,uint32(d)+4))
if A&64!=0{goto b
}
B= *_i32(a,uint32(d))
*_i32(a,uint32(d))=B-1
j=int32(*_u8(a,uint32(b)+8))
if j==7{goto b
}
k=j
goto h
i:f= *_i32(a,uint32(c)+4)
if f!=0{goto n
}
o=9
o:if f!=0{goto p
}
p=12
q:Fn11503(m,o,2,f,p,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
n:o=2
goto o
p:p=0
goto q
j:q=0
Fn10898(m,q,8192,9079323,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[17]))
if J!=0{goto c
}
goto k
l:r=l0+80
goto m
}
func Fn8730(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,v,h,w,e,x,y,i,j,z,k,l,n,o,A int32
var p,B,q,C,r,D,s,b,t,c,E,F,G,H,d,I int32
var u,J int32
f=0
g=1
v= *_i32(a,uint32(l0)+28)
if v!=g{goto c
}
e=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==6{goto d
}
i=1
j=Fn11520(m,e,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if j!=0{p=j
goto b
}
k=e
l=9
n=i
o=4
e:Fn11503(m,l,n,0,o,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
b:B= *(*int32)(unsafe.Add(a,_consts[37]))
q=Fn13325(m,B,p)
a=m.M
if q==0{goto f
}
C= *_i32(a,uint32(q))
r= *_i32(a,uint32(C)+20)
D= *(*int32)(unsafe.Add(a,_consts[7]))
if r!=0{goto g
}
s=D
h:b=s
i:if b==0{goto j
}
t= *_i32(a,uint32(b)+4)
if t&64!=0{goto k
}
c= *_i32(a,uint32(b)+16)
switch c{case 0:goto l
case 1:goto m
default:}
if t&128==0{goto n
}
d=Fn11462(m,(c+28)&-8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
u=d+20
if c!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
J=0
*_u8(a,uint32(c+u))=uint8(J)
return
c:h=1
Fn11502(m,h,h)
a=m.M
w=m.ExcPending
if w==0{k=f
l=g
n=f
o=0
goto e
}
a:return
d:y= *_i32(a,uint32(e))
p=y
goto b
f:b=0
goto i
g:s=r
goto h
j: *_i32(a,uint32(l1)+8)=2
return
k: *_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=b
return
m:F=int32(*_u8(a,uint32(b)+20))
G= *_i32(a,uint32(F<<2)+uint32(_consts[59]))
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=G
return
l: *_i32(a,uint32(l1)+8)=6
E= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(l1))=E
return
n:H= *_i32(a,uint32(b))
*_i32(a,uint32(b))=H+1
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
return
o:base.MemoryCopy(m,u,b+20,c)
goto p
}
func Fn8826(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,w,b,k,x,l,y,z,c,A,B,C,D,n,o,p int32
var q,d,r,E,s,F,G,e,H,t,I,J,u,v,f,g int32
var h,i,K,L,N,O,P,Q int32
var R,S,T int64
j=0
w=m.G0
b=w-16
m.G0=b
*_i64(a,uint32(b))=0
k= *_i32(a,uint32(l0)+28)
if k&-2!=2{goto e
}
l=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==9{goto f
}
g:n=1
o= *(*int32)(unsafe.Add(a,_consts[17]))
if o!=0{goto h
}
p=9
i:if o!=0{goto j
}
q=14
k:f=p
g=l
h=n
i=q
c:Fn11503(m,f,h,0,i,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l:m.G0=b+16
return
b:Fn11185(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
T= *_i64(a,uint32(b)+8)
N= *_i32(a,uint32(b))
O=Fn11225(m,r,T,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(O)
Fn11188(m,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto l
e:Fn11502(m,2,3)
a=m.M
x=m.ExcPending
if x==0{f=1
g=j
h=j
i=0
goto c
}
a:return
d:d=l0- -64
r= *_i32(a,uint32(c)+20)
E=int32(*_u8(a,uint32(l0)+72))
if E==4{goto m
}
s=2
F=Fn11526(m,d,b+8,s)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{u=d
v=s
goto n
}
o:if k==2{goto b
}
e=l0+80
H=int32(*_u8(a,uint32(l0)+88))
if H==4{goto p
}
t=3
I=Fn11526(m,e,b,t)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto b
}
u=e
v=t
n:f=9
g=u
h=v
i=0
goto c
f:z= *(*int32)(unsafe.Add(a,_consts[60]))
c= *_i32(a,uint32(l))
A= *_i32(a,uint32(c)+16)
if z==A{goto d
}
B= *(*int32)(unsafe.Add(a,_consts[61]))
C= *_i32(a,uint32(c)+16)
if B==C{goto d
}
Fn11510(m,1,8987137,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto g
h:p=n
goto i
j:q=0
goto k
m:R= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=R
goto o
p:S= *_i64(a,uint32(e))
*_i64(a,uint32(b))=S
goto b
}
func Fn9007(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,q,h,e,r,d,s,t,u,i,f,b,v,j,w,c int32
var x,k,y,l,z,A,B,C,n,D,E,F,G,H,I,J int32
var K,L,N,o,O,P,Q,p int32
_,_,_,_,_,_,_,_=t,z,B,E,G,J,L,P
g=0
q=m.G0
h=16
e=q-h
m.G0=e
*_i32(a,uint32(e)+12)=l1
r=m.G0
d=r-h
m.G0=d
s= *(*int32)(unsafe.Add(a,_consts[62]))
if s==g{goto e
}
f:if 0<l0{goto g
}
h:O= *(*int32)(unsafe.Add(a,_consts[62]))
if O==0{goto i
}
c:p=16
m.G0=d+p
m.G0=e+p
return
e:t=Fn10962(m,9337670,4)
a=m.M
u=m.ExcPending
if u==0{goto f
}
a:return
g:i=l0-1
f=l1
b=g
j:v= *(*int32)(unsafe.Add(a,_consts[62]))
if v==0{goto k
}
l:c= *_i32(a,uint32(f))
if c==0{goto m
}
k= *(*int32)(unsafe.Add(a,_consts[62]))
y=int32(*_u8(a,uint32(c)))
if y!=0{goto n
}
l=k
o:if l==0{goto p
}
B=Fn10962(m,9718121,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:I= *(*int32)(unsafe.Add(a,_consts[62]))
if I==0{goto q
}
if b!=i{goto d
}
L=Fn10962(m,9843598,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d:o=b+1
if l0!=o{f=f+4
b=o
goto j
}
goto h
k:if b!=0{goto r
}
j=8996497
s: *_i32(a,uint32(d))=j
Fn9004(m,9358088,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto l
r:j=8438777
goto s
n:n=Fn37997(m,c)
a=m.M
if k==0{goto t
}
E=Fn10962(m,c,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if i<=b{goto b
}
G=Fn10962(m,9611024,4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
m:x= *(*int32)(unsafe.Add(a,_consts[62]))
l=x
goto o
p:z=Fn10962(m,9339023,15)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
t:Fn9018(m,c,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
q:J=Fn10962(m,9342618,6)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto d
i:P=Fn10962(m,9782703,6)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto c
goto c
}
func Fn9318(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,J,q,K,r,g,L,N,s,t,O,u,v,w,x,P int32
var c,y,d,Q,h,e,z,A,i,B,C,j,k,R,D,E int32
var l,F,b,n,f,S,T,U,V,G,H,I,o,W int32
p=1
J= *_i32(a,uint32(l0)+28)
if J!=p{goto d
}
g=l0+48
L=int32(*_u8(a,uint32(l0)+56))
if L==6{goto e
}
s=1
t=Fn11520(m,g,s)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if t!=0{c=t
goto b
}
u=s
v=g
w=9
x=4
f:Fn11503(m,w,u,0,x,v)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return
b:y= *_i32(a,uint32(c)+16)
d=Fn11462(m,(y+28)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(d)+16)=y
*_i64(a,uint32(d))=94489280513
*_i64(a,uint32(d)+8)=0
h=d+20
e= *_i32(a,uint32(c)+16)
if e<=0{o=h
goto c
}
z=e+20
A=e&3
if A!=0{goto g
}
l=h
F=z
h:if uint32(e)<4{o=l
goto c
}
b=l
n=F+4
i:f=n+c
S=int32(*_u8(a,uint32(f-5)))
*_u8(a,uint32(b))=uint8(S)
T=int32(*_u8(a,uint32(f-6)))
*_u8(a,uint32(b+1))=uint8(T)
U=int32(*_u8(a,uint32(f-7)))
*_u8(a,uint32(b+2))=uint8(U)
V=int32(*_u8(a,uint32(f-8)))
*_u8(a,uint32(b+3))=uint8(V)
G=4
H=b+G
I=n-G
if 24<I{b=H
n=I
goto i
}
o=H
c:W=0
*_u8(a,uint32(o))=uint8(W)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
return
d:q=1
Fn11502(m,q,q)
a=m.M
K=m.ExcPending
if K==0{r=0
u=r
v=0
w=p
x=r
goto f
}
a:return
e:N= *_i32(a,uint32(g))
c=N
goto b
g:i=h
B=z
C=A
j:j=1
k=B-j
R=int32(*_u8(a,uint32(k+c)))
*_u8(a,uint32(i))=uint8(R)
D=i+j
E=C-j
if E!=0{i=D
B=k
C=E
goto j
}
l=D
F=k
goto h
}
func Fn9351(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,E,n,F,e,G,H,o,p,I,q,r,s,t,J int32
var d,f,K,c,L,u,v,w,g,h,b,x,y,i,z,A int32
var B,C,N,j,O,D int32
k=0
l=1
E= *_i32(a,uint32(l0)+28)
if E!=l{goto d
}
e=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==6{goto e
}
o=1
p=Fn11520(m,e,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if p!=0{d=p
goto b
}
q=e
r=9
s=o
t=4
f:Fn11503(m,r,s,0,t,q)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
b:f= *_i32(a,uint32(d)+16)
if f==0{goto g
}
c=Fn11462(m,(f+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(c)+16)=f
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
u=c+20
v= *_i32(a,uint32(d)+16)
if v!=0{goto h
}
C=u
i:N=0
*_u8(a,uint32(C))=uint8(N)
j=c
j: *_i32(a,uint32(l1))=j
O= *_i32(a,uint32(j)+4)
if O&64!=0{goto k
}
D=262
l: *_i32(a,uint32(l1)+8)=D
return
d:n=1
Fn11502(m,n,n)
a=m.M
F=m.ExcPending
if F==0{q=k
r=l
s=k
t=0
goto f
}
a:return
e:H= *_i32(a,uint32(e))
d=H
goto b
g:K= *(*int32)(unsafe.Add(a,_consts[7]))
j=K
goto j
h:w=d+20
g=u
h=w
m:b=int32(*_u8(a,uint32(h)))
if uint32((b-97)&255)<=25{goto n
}
if 25<uint32((b-65)&255){i=b
goto c
}
if uint32(b&255)<78{goto o
}
y= -78
p:i=b+y+65
c: *_u8(a,uint32(g))=uint8(i)
z=1
A=g+z
B=h+z
if uint32(B)<uint32(w+v){g=A
h=B
goto m
}
C=A
goto i
n:if uint32(b&255)<110{goto q
}
x= -110
r:i=b+x+97
goto c
q:x= -84
goto r
o:y= -52
goto p
k:D=6
goto l
}
func Fn9352(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,x,k,y,l,f,z,A,n,o,B,p,q,r,s,C int32
var g,b,c,D,t,E,F,G,h,i,d,H,I,J,K,u int32
var L int32
var e,v,w int64
j=1
x= *_i32(a,uint32(l0)+28)
if x!=j{goto d
}
f=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto e
}
n=1
o=Fn11520(m,f,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if o!=0{g=o
goto c
}
p=n
q=f
r=9
s=4
f:Fn11503(m,r,p,0,s,q)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:return
c:b= *_i32(a,uint32(g)+16)
c=Fn11462(m,(b+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
t=c+20
if b!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
E=0
*_u8(a,uint32(b+t))=uint8(E)
if uint32(b)<2{goto b
}
F=Fn5987(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(h)+16)
if uint32(i)<2{goto b
}
d=h+i+19
e=base.I64_extend_i32_u(i)-1
i:H= *(*int32)(unsafe.Add(a,_consts[63]))
v=m.T0[H].(func(*base.Module,int32,int64,int64)int64)(m,F,0,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[17]))
if J!=0{goto b
}
if e!=v{goto j
}
k:w=e-1
if w!=0{d=d-1
e=w
goto i
}
goto b
d:k=1
Fn11502(m,k,k)
a=m.M
y=m.ExcPending
if y==0{l=0
p=l
q=0
r=j
s=l
goto f
}
a:return
e:A= *_i32(a,uint32(f))
g=A
goto c
g:base.MemoryCopy(m,t,g+20,b)
goto h
j:K=int32(*_u8(a,uint32(d)))
u=h+20+base.I32_wrap_i64(v)
L=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(d))=uint8(L)
*_u8(a,uint32(u))=uint8(K)
goto k
}
func Fn9411(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,F,p,G,h,H,I,q,r,J,s,t,u,v,K int32
var d,w,b,L,i,x,c,e,j,y,z,f,g,A,B,N int32
var C,k,D,E,l,O int32
n=0
o=1
F= *_i32(a,uint32(l0)+28)
if F!=o{goto d
}
h=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==6{goto e
}
q=1
r=Fn11520(m,h,q)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if r!=0{d=r
goto c
}
s=9
t=h
u=q
v=4
f:Fn11503(m,s,u,0,v,t)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
return
c:w= *_i32(a,uint32(d)+16)
b=Fn11462(m,(w+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(b)+16)=w
*_i64(a,uint32(b))=94489280513
*_i64(a,uint32(b)+8)=0
i=b+20
x= *_i32(a,uint32(d)+16)
if x!=0{goto g
}
l=i
h:O=0
*_u8(a,uint32(l))=uint8(O)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
*_i32(a,uint32(b)+16)=l-i
return
d:p=1
Fn11502(m,p,p)
a=m.M
G=m.ExcPending
if G==0{s=o
t=n
u=n
v=0
goto f
}
b:return
e:I= *_i32(a,uint32(h))
d=I
goto c
g:c=d+20
e=i
j=x
i:y=int32(*_u8(a,uint32(c)))
z=j-1
if uint32(z)<2{goto a
}
if y!=37{goto a
}
f=int32(*_u8(a,uint32(c)+1))
if base.B2i32(uint32(f-48)<10)|base.B2i32(uint32(f|32-97)<6)==0{goto a
}
g=int32(*_u8(a,uint32(c)+2))
if base.B2i32(uint32(g-48)<10)|base.B2i32(uint32(g|32-97)<6)==0{goto a
}
A=6
B=9
N=int32(uint32(g)>>(uint(A)%32))*B+(g&15|(int32(uint32(f)>>(uint(A)%32))*B+f)<<4)
*_u8(a,uint32(e))=uint8(N)
C=c+2
k=j-3
j:D=1
E=e+D
if k!=0{c=C+D
e=E
j=k
goto i
}
l=E
goto h
a: *_u8(a,uint32(e))=uint8(y)
C=c
k=z
goto j
}
func Fn9467(m*base.Module,l0 int32)int32{a:=m.M
var l,d,w,x,n,o,p,f,b,c,g,i,q,r,s,y int32
var z,h,j,A,e,B,t,u,k,v,C,D,E int32
l=Fn37997(m,l0)
a=m.M
d=Fn11465(m,l,2,1)
a=m.M
w=m.ExcPending
if w!=0{goto f
}
if l==0{goto g
}
n=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(d))=uint8(n)
o=d+1
p=int32(*_u8(a,uint32(l0)+1))
if p!=0{goto h
}
k=o
i:v=k-1
C=int32(*_u8(a,uint32(v)))
if C==46{goto j
}
E=0
*_u8(a,uint32(k))=uint8(E)
return d
f:return 0
g:x=0
*_u8(a,uint32(d))=uint8(x)
return d
h:f=l0+1
b=o
c=p
g=n
k:i=int32(*_u8(a,uint32(b-1)))
switch c-43{case 0,2:goto l
case 1:goto c
default:}
if c!=95{goto c
}
l:if i==46{e=b
goto b
}
m:A=46
*_u8(a,uint32(b))=uint8(A)
e=b+1
b:B=int32(*_u8(a,uint32(f)))
t=f+1
u=int32(*_u8(a,uint32(t)))
if u!=0{f=t
b=e
c=u
g=B
goto k
}
k=e
goto i
c:q=48
r=c-q
s=g-q
if uint32(s)<10{goto d
}
if g==46{goto d
}
if uint32(r&255)<10{goto n
}
d:if uint32(r&255)<10{goto a
}
if c==46{goto a
}
if 9<uint32(s){goto a
}
if g==46{goto a
}
n:if i==46{h=b
j=c
goto e
}
y=46
*_u8(a,uint32(b))=uint8(y)
z=int32(*_u8(a,uint32(f)))
h=b+1
j=z
e: *_u8(a,uint32(h))=uint8(j)
e=h+1
goto b
a:if base.B2i32(uint32(c-48)<10)|base.B2i32(uint32(c|32-97)<26)!=0{h=b
j=c
goto e
}
if i!=46{goto m
}
e=b
goto b
j:D=0
*_u8(a,uint32(v))=uint8(D)
return d
}
func Fn9947(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var F,b,d,f,p,G,q,r,H,g,s,t,h,i,u,I int32
var J,v,c,K,w,e,j,x,L,y,z,N,k,A,B,l int32
var n,C,O,P,D,o,Q,E,R int32
F=m.G0
b=F-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
d= *_i32(a,uint32(l0)+4)
if d==0{goto a
}
f= *_i32(a,uint32(l0))
if f==0{goto a
}
p=1
if uint32(f+p)<=uint32(d-p){h=d
i=f
goto b
}
a:G= *_i32(a,uint32(l0)+8)
q=1025
r=Fn38025(m,G,d+q)
a=m.M
*_i32(a,uint32(l0)+8)=r
H= *_i32(a,uint32(l0)+4)
g=H+q
*_i32(a,uint32(l0)+4)=g
s= *_i32(a,uint32(l0))
if s!=0{h=g
i=s
goto b
}
t=0
*_u8(a,uint32(r))=uint8(t)
h=g
i=t
b:u= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=u
I= *_i32(a,uint32(l0)+8)
J= *_i32(a,uint32(l0))
v=h-i
c=Fn11087(m,I+J,v,l1,u)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
w=0
if base.B2i32(w<=c)&base.B2i32(c<v)==w{goto g
}
E=c
h:R= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=R+E
d:m.G0=b+16
return
c:return
g:e= *_i32(a,uint32(l0)+4)
if e==0{goto e
}
j= *_i32(a,uint32(l0))
if j==0{goto e
}
x=1
if uint32(c+x+j)<=uint32(e-x){l=e
n=j
goto f
}
e:L= *_i32(a,uint32(l0)+8)
y=c+1025
z=Fn38025(m,L,e+y)
a=m.M
*_i32(a,uint32(l0)+8)=z
N= *_i32(a,uint32(l0)+4)
k=N+y
*_i32(a,uint32(l0)+4)=k
A= *_i32(a,uint32(l0))
if A!=0{l=k
n=A
goto f
}
B=0
*_u8(a,uint32(z))=uint8(B)
l=k
n=B
f:C= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=C
O= *_i32(a,uint32(l0)+8)
P= *_i32(a,uint32(l0))
D=l-n
o=Fn11087(m,O+P,D,l1,C)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
if o<0{goto d
}
if D<=o{goto d
}
E=o
goto h
}
func Fn9989(m*base.Module,l0 int32,l1 int32){a:=m.M
var bz,bA,bB,o,bC,D,E,aB,bD,bE,aC,p,bF,aD,aE,F int32
var G,bG,bH,aF,bI,bJ,aG,c,H,I,bK,bL,aH,q,bM,aI int32
var aJ,J,K,bN,bO,bP,bQ,aK,bR,aL,j,L,bS,d,aM,N int32
var bT,O,aN,aO,bU,bV,P,Q,aP,bW,bX,aQ,r,bY,aR,aS int32
var R,S,bZ,b0,aT,b1,b2,aU,b3,k,s,T,U,b4,b5,aV int32
var t,b6,aW,aX,V,W,b7,b8,b9,ca,cb,aY,u,aZ,a0,cc int32
var e,l,a1,f,a2,n,cd,a3,X,a4,ce,Y,a5,cf,cg,a6 int32
var a7,Z,aa,ab,b,a8,a9,ch,ba,ci,bb,cj,ck,cl,cm,ac int32
var cn,g,ad,ae,co,cp,bc,v,cq,bd,be,af,ag,cr,cs,ct int32
var cu,bf,h,ah,ai,cv,cw,bg,w,cx,bh,bi,aj,ak,cy,cz int32
var cA,cB,x,al,am,cC,cD,bj,y,cE,bk,bl,an,ao,cF,cG int32
var cH,cI,z,ap,aq,cJ,cK,bm,A,cL,bn,bo,ar,as,cM,cN int32
var cO,cP,bp,i,at,au,cQ,cR,bq,B,cS,br,bs,av,aw,cT int32
var cU,cV,cW,cX,ax,ay,bt,cY,cZ,bu,C,c0,bv,bw,az,aA int32
var c1,c2,bx,c3,c4,by,c5 int32
bz=m.G0
bA=m.G4
if bz-bA<65536{goto x
}
bB=m.G0
o=bB-16
m.G0=o
bC=60
D= *_i32(a,uint32(l1)+4)
if D==0{goto a
}
E= *_i32(a,uint32(l1))
if E==0{goto a
}
aB=1
if uint32(D-aB)<uint32(E+aB){goto a
}
bD= *_i32(a,uint32(l1)+8)
F=bD
G=E
k: *_u8(a,uint32(F+G))=uint8(bC)
bG= *_i32(a,uint32(l1)+8)
bH= *_i32(a,uint32(l1))
aF=1
bI=0
*_u8(a,uint32(bG+bH+aF))=uint8(bI)
bJ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=bJ+aF
aG= *_i32(a,uint32(l0))
c=Fn37997(m,aG)
a=m.M
H= *_i32(a,uint32(l1)+4)
if H==0{goto b
}
I= *_i32(a,uint32(l1))
if I==0{goto b
}
if uint32(H-1)<uint32(c+I){goto b
}
bK= *_i32(a,uint32(l1)+8)
J=bK
K=I
l:if c!=0{goto y
}
z:bN= *_i32(a,uint32(l1)+8)
bO= *_i32(a,uint32(l1))
bP=0
*_u8(a,uint32(bN+bO+c))=uint8(bP)
bQ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=bQ+c
aK= *_i32(a,uint32(l0)+4)
if aK==0{goto m
}
bR= *_i32(a,uint32(aK)+8)
if bR==0{goto m
}
aL=20
j=Fn38022(m,aL)
a=m.M
*_i32(a,uint32(j)+4)=8
*_i32(a,uint32(j))=8857443
L=6
bS=0
d=Fn38022(m,aL)
a=m.M
*_u8(a,uint32(d)+16)=uint8(bS)
*_i32(a,uint32(d)+12)=1
aM=7
*_i32(a,uint32(d)+4)=aM
*_i32(a,uint32(d))=L
N=Fn38022(m,aM)
a=m.M
*_i32(a,uint32(d)+8)=N
base.MemoryCopy(m,N,int32(9393127),L)
bT=0
*_u8(a,uint32(L+N))=uint8(bT)
*_i64(a,uint32(j)+12)=0
*_i32(a,uint32(j)+8)=d
O=l0+8
A:aN= *_i32(a,uint32(O))
if aN!=0{O=aN+12
goto A
}
*_i32(a,uint32(O))=j
m:aO= *_i32(a,uint32(l0)+8)
if aO!=0{goto B
}
C:bV=62
P= *_i32(a,uint32(l1)+4)
if P==0{goto c
}
Q= *_i32(a,uint32(l1))
if Q==0{goto c
}
aP=1
if uint32(P-aP)<uint32(Q+aP){goto c
}
bW= *_i32(a,uint32(l1)+8)
R=bW
S=Q
n: *_u8(a,uint32(R+S))=uint8(bV)
bZ= *_i32(a,uint32(l1)+8)
b0= *_i32(a,uint32(l1))
aT=1
b1=0
*_u8(a,uint32(bZ+b0+aT))=uint8(b1)
b2= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=b2+aT
aU= *_i32(a,uint32(l0)+12)
if aU!=0{goto D
}
E:k= *_i32(a,uint32(l0)+4)
if k!=0{goto F
}
G:z=2
ap= *_i32(a,uint32(l1)+4)
if ap==0{goto d
}
aq= *_i32(a,uint32(l1))
if aq==0{goto d
}
if uint32(ap-1)<uint32(z+aq){goto d
}
cJ= *_i32(a,uint32(l1)+8)
ar=cJ
as=aq
o:base.MemoryCopy(m,ar+as,int32(9437774),z)
cM= *_i32(a,uint32(l1)+8)
cN= *_i32(a,uint32(l1))
cO=0
*_u8(a,uint32(cM+cN+z))=uint8(cO)
cP= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=cP+z
bp= *_i32(a,uint32(l0))
i=Fn37997(m,bp)
a=m.M
at= *_i32(a,uint32(l1)+4)
if at==0{goto e
}
au= *_i32(a,uint32(l1))
if au==0{goto e
}
if uint32(at-1)<uint32(i+au){goto e
}
cQ= *_i32(a,uint32(l1)+8)
av=cQ
aw=au
p:if i!=0{goto H
}
I:cT= *_i32(a,uint32(l1)+8)
cU= *_i32(a,uint32(l1))
cV=0
*_u8(a,uint32(cT+cU+i))=uint8(cV)
cW= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=cW+i
cX=62
ax= *_i32(a,uint32(l1)+4)
if ax==0{goto f
}
ay= *_i32(a,uint32(l1))
if ay==0{goto f
}
bt=1
if uint32(ax-bt)<uint32(ay+bt){goto f
}
cY= *_i32(a,uint32(l1)+8)
az=cY
aA=ay
q: *_u8(a,uint32(az+aA))=uint8(cX)
c1= *_i32(a,uint32(l1)+8)
c2= *_i32(a,uint32(l1))
bx=1
c3=0
*_u8(a,uint32(c1+c2+bx))=uint8(c3)
c4= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=c4+bx
by= *_i32(a,uint32(l0)+16)
if by!=0{goto J
}
r:m.G0=o+16
return
x:base.Wasm_trap_unreachable()
for{}
a:bE= *_i32(a,uint32(l1)+8)
aC=1025
p=Fn38025(m,bE,D+aC)
a=m.M
*_i32(a,uint32(l1)+8)=p
bF= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=bF+aC
aD= *_i32(a,uint32(l1))
if aD!=0{F=p
G=aD
goto k
}
aE=0
*_u8(a,uint32(p))=uint8(aE)
F=p
G=aE
goto k
b:bL= *_i32(a,uint32(l1)+8)
aH=c+1024
q=Fn38025(m,bL,H+aH)
a=m.M
*_i32(a,uint32(l1)+8)=q
bM= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=bM+aH
aI= *_i32(a,uint32(l1))
if aI!=0{J=q
K=aI
goto l
}
aJ=0
*_u8(a,uint32(q))=uint8(aJ)
J=q
K=aJ
goto l
y:base.MemoryCopy(m,J+K,aG,c)
goto z
B:Fn9990(m,aO,l1)
a=m.M
bU=m.ExcPending
if bU==0{goto C
}
s:return
c:bX= *_i32(a,uint32(l1)+8)
aQ=1025
r=Fn38025(m,bX,P+aQ)
a=m.M
*_i32(a,uint32(l1)+8)=r
bY= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=bY+aQ
aR= *_i32(a,uint32(l1))
if aR!=0{R=r
S=aR
goto n
}
aS=0
*_u8(a,uint32(r))=uint8(aS)
R=r
S=aS
goto n
D:Fn9989(m,aU,l1)
a=m.M
b3=m.ExcPending
if b3!=0{goto s
}
goto E
F:s=9
T= *_i32(a,uint32(l1)+4)
if T==0{goto g
}
U= *_i32(a,uint32(l1))
if U==0{goto g
}
if uint32(T-1)<uint32(s+U){goto g
}
b4= *_i32(a,uint32(l1)+8)
V=b4
W=U
t:base.MemoryCopy(m,V+W,int32(9165883),s)
b7= *_i32(a,uint32(l1)+8)
b8= *_i32(a,uint32(l1))
b9=0
*_u8(a,uint32(b7+b8+s))=uint8(b9)
ca= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ca+s
cb= *_i32(a,uint32(k)+8)
if cb!=0{goto K
}
bf= *_i32(a,uint32(k))
h=Fn37997(m,bf)
a=m.M
ah= *_i32(a,uint32(l1)+4)
if ah==0{goto h
}
ai= *_i32(a,uint32(l1))
if ai==0{goto h
}
if uint32(ah-1)<uint32(h+ai){goto h
}
cv= *_i32(a,uint32(l1)+8)
aj=cv
ak=ai
u:if h!=0{goto L
}
M:cy= *_i32(a,uint32(l1)+8)
cz= *_i32(a,uint32(l1))
cA=0
*_u8(a,uint32(cy+cz+h))=uint8(cA)
cB= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=cB+h
N:x=3
al= *_i32(a,uint32(l1)+4)
if al==0{goto i
}
am= *_i32(a,uint32(l1))
if am==0{goto i
}
if uint32(al-1)<uint32(x+am){goto i
}
cC= *_i32(a,uint32(l1)+8)
an=cC
ao=am
v:base.MemoryCopy(m,an+ao,int32(9357596),x)
cF= *_i32(a,uint32(l1)+8)
cG= *_i32(a,uint32(l1))
cH=0
*_u8(a,uint32(cF+cG+x))=uint8(cH)
cI= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=cI+x
goto G
g:b5= *_i32(a,uint32(l1)+8)
aV=1033
t=Fn38025(m,b5,T+aV)
a=m.M
*_i32(a,uint32(l1)+8)=t
b6= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=b6+aV
aW= *_i32(a,uint32(l1))
if aW!=0{V=t
W=aW
goto t
}
aX=0
*_u8(a,uint32(t))=uint8(aX)
V=t
W=aX
goto t
K: *_i32(a,uint32(o)+12)=0
aY= *_i32(a,uint32(k))
u= *_i32(a,uint32(k)+12)
aZ=2
a0=3
cc=base.I32_div_u_s(u+aZ,a0)
e=Fn38022(m,cc<<(uint(aZ)%32)+4)
a=m.M
if uint32(u)<uint32(a0){goto O
}
l=aY
a1=u
f=e
P:a2=int32(*_u8(a,uint32(l)))
n=2
cd=int32(*_u8(a,uint32(int32(uint32(a2)>>(uint(n)%32)))+uint32(_consts[64])))
*_u8(a,uint32(f))=uint8(cd)
a3=1
X=4
a4=int32(*_u8(a,uint32(l+a3)))
ce=int32(*_u8(a,uint32(a2<<(uint(X)%32)&48|int32(uint32(a4)>>(uint(X)%32)))+uint32(_consts[64])))
*_u8(a,uint32(f+a3))=uint8(ce)
Y=3
a5=int32(*_u8(a,uint32(l+n)))
cf=int32(*_u8(a,uint32(a5&63)+uint32(_consts[64])))
*_u8(a,uint32(f+Y))=uint8(cf)
cg=int32(*_u8(a,uint32(a4<<(uint(n)%32)&60|int32(uint32(a5)>>6))+uint32(_consts[64])))
*_u8(a,uint32(f+n))=uint8(cg)
a6=l+Y
a7=f+X
Z=a1-Y
if uint32(n)<uint32(Z){l=a6
a1=Z
f=a7
goto P
}
aa=a6
ab=Z
b=a7
Q:if ab!=0{goto R
}
ac=b
S:cn=0
*_u8(a,uint32(ac))=uint8(cn)
*_i32(a,uint32(o+12))=ac-e
g=Fn37997(m,e)
a=m.M
ad= *_i32(a,uint32(l1)+4)
if ad==0{goto j
}
ae= *_i32(a,uint32(l1))
if ae==0{goto j
}
if uint32(ad-1)<uint32(g+ae){goto j
}
co= *_i32(a,uint32(l1)+8)
af=co
ag=ae
w:if g!=0{goto T
}
U:cr= *_i32(a,uint32(l1)+8)
cs= *_i32(a,uint32(l1))
ct=0
*_u8(a,uint32(cr+cs+g))=uint8(ct)
cu= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=cu+g
Fn38023(m,e)
a=m.M
goto N
O:aa=aY
ab=u
b=e
goto Q
R:a8=int32(*_u8(a,uint32(aa)))
a9=2
ch=int32(*_u8(a,uint32(int32(uint32(a8)>>(uint(a9)%32)))+uint32(_consts[64])))
*_u8(a,uint32(b))=uint8(ch)
ba=a8<<4&48
if ab==a9{goto V
}
cl=15677
*_u16(a,uint32(b)+2)=uint16(cl)
cm=int32(*_u8(a,uint32(ba)+uint32(_consts[64])))
*_u8(a,uint32(b)+1)=uint8(cm)
W:ac=b+4
goto S
V:ci=61
*_u8(a,uint32(b)+3)=uint8(ci)
bb=int32(*_u8(a,uint32(aa)+1))
cj=int32(*_u8(a,uint32(int32(uint32(bb)>>4)|ba)+uint32(_consts[64])))
*_u8(a,uint32(b)+1)=uint8(cj)
ck=int32(*_u8(a,uint32(bb<<2&60)+uint32(_consts[64])))
*_u8(a,uint32(b)+2)=uint8(ck)
goto W
j:cp= *_i32(a,uint32(l1)+8)
bc=g+1024
v=Fn38025(m,cp,ad+bc)
a=m.M
*_i32(a,uint32(l1)+8)=v
cq= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=cq+bc
bd= *_i32(a,uint32(l1))
if bd!=0{af=v
ag=bd
goto w
}
be=0
*_u8(a,uint32(v))=uint8(be)
af=v
ag=be
goto w
T:base.MemoryCopy(m,af+ag,e,g)
goto U
h:cw= *_i32(a,uint32(l1)+8)
bg=h+1024
w=Fn38025(m,cw,ah+bg)
a=m.M
*_i32(a,uint32(l1)+8)=w
cx= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=cx+bg
bh= *_i32(a,uint32(l1))
if bh!=0{aj=w
ak=bh
goto u
}
bi=0
*_u8(a,uint32(w))=uint8(bi)
aj=w
ak=bi
goto u
L:base.MemoryCopy(m,aj+ak,bf,h)
goto M
i:cD= *_i32(a,uint32(l1)+8)
bj=1027
y=Fn38025(m,cD,al+bj)
a=m.M
*_i32(a,uint32(l1)+8)=y
cE= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=cE+bj
bk= *_i32(a,uint32(l1))
if bk!=0{an=y
ao=bk
goto v
}
bl=0
*_u8(a,uint32(y))=uint8(bl)
an=y
ao=bl
goto v
d:cK= *_i32(a,uint32(l1)+8)
bm=1026
A=Fn38025(m,cK,ap+bm)
a=m.M
*_i32(a,uint32(l1)+8)=A
cL= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=cL+bm
bn= *_i32(a,uint32(l1))
if bn!=0{ar=A
as=bn
goto o
}
bo=0
*_u8(a,uint32(A))=uint8(bo)
ar=A
as=bo
goto o
e:cR= *_i32(a,uint32(l1)+8)
bq=i+1024
B=Fn38025(m,cR,at+bq)
a=m.M
*_i32(a,uint32(l1)+8)=B
cS= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=cS+bq
br= *_i32(a,uint32(l1))
if br!=0{av=B
aw=br
goto p
}
bs=0
*_u8(a,uint32(B))=uint8(bs)
av=B
aw=bs
goto p
H:base.MemoryCopy(m,av+aw,bp,i)
goto I
f:cZ= *_i32(a,uint32(l1)+8)
bu=1025
C=Fn38025(m,cZ,ax+bu)
a=m.M
*_i32(a,uint32(l1)+8)=C
c0= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=c0+bu
bv= *_i32(a,uint32(l1))
if bv!=0{az=C
aA=bv
goto q
}
bw=0
*_u8(a,uint32(C))=uint8(bw)
az=C
aA=bw
goto q
J:Fn9989(m,by,l1)
a=m.M
c5=m.ExcPending
if c5!=0{goto s
}
goto r
goto r
}
func Fn10197(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,J,b,e,h,K,k,l,r,s,L,N,O,t,c,P int32
var i,f,n,u,o,Q,v,w,x,R,S,T,U,V,W,p int32
var j,y,X,z,q,g,A,Y,Z,aa,B,ab,ac,ad,C,ae int32
var D,E,F,af,ag,ah,ai,aj,ak,d,al,am,an,ao,ap,aq int32
var ar,G,H int32
var as,at,au int64
_=ap
I=0
J=m.G0
b=J-80
m.G0=b
e=Fn38022(m,20)
a=m.M
*_u8(a,uint32(e)+16)=uint8(I)
*_i64(a,uint32(e)+8)=4294967296
*_i64(a,uint32(e))=0
as= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+64)=as
at= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+56)=at
au= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+48)=au
h=Fn9973(m,b+48,8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
k=Fn38022(m,8)
a=m.M
*_i32(a,uint32(k)+4)=0
l= *(*int32)(unsafe.Add(a,_consts[65]))
r= *_i32(a,uint32(l)+4)
if 2<=uint32(r){goto e
}
f:Fn9948(m,e,h,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c: *_i32(a,uint32(k))=e
aj= *_i32(a,uint32(l1)+24)
ak=0
d=Fn38022(m,20)
a=m.M
*_u8(a,uint32(d)+16)=uint8(ak)
*_i64(a,uint32(d)+8)=4294967296
*_i64(a,uint32(d))=0
*_i32(a,uint32(b))=aj
Fn9948(m,d,9106399,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+8)
an= *_i32(a,uint32(d)+8)
ao= *_i32(a,uint32(d))
ap=Fn9887(m,am,an,ao,k)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(d)+12)
G=ar-1
*_i32(a,uint32(d)+12)=G
if G==0{goto g
}
h:Fn38023(m,h)
a=m.M
m.G0=b+80
return
a:return
i:N= *_i32(a,uint32(l)+8)
O= *_i32(a,uint32(s+N*(r-2))+24)
t=0
*_i32(a,uint32(b)+76)=t
c=Fn38022(m,20)
a=m.M
*_u8(a,uint32(c)+16)=uint8(t)
*_i64(a,uint32(c)+8)=4294967296
*_i64(a,uint32(c))=0
*_i32(a,uint32(b)+32)=O
Fn9948(m,c,9106399,b+32)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
i= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(c)+8)
n= *_i32(a,uint32(c))
if f!=0{goto j
}
U= *_i32(a,uint32(i))
V= *_i32(a,uint32(i)+12)
W=base.I32_rem_u_s(int32(-1237862857),V)
p=0
j=0
y=U+W<<2
k:X= *_i32(a,uint32(y))
z= *_i32(a,uint32(X))
if z==0{goto d
}
q=z
l:g= *_i32(a,uint32(q))
A= *_i32(a,uint32(g)+12)
if f==0{goto m
}
if A==1{goto b
}
Z= *_i32(a,uint32(g)+8)
if p!=Z{goto b
}
aa=int32(*_u8(a,uint32(j)))
B= *_i32(a,uint32(g)+4)
ab=int32(*_u8(a,uint32(B)))
if aa!=ab{goto b
}
ac=Fn37983(m,j,B,p)
a=m.M
if ac!=0{goto b
}
n:ad= *_i32(a,uint32(g))
*_i32(a,uint32(b+76))=ad
d:ae= *_i32(a,uint32(c)+12)
D=ae-1
*_i32(a,uint32(c)+12)=D
if D==0{goto o
}
p:F= *_i32(a,uint32(b)+76)
if F==0{goto q
}
ag= *_i32(a,uint32(F))
ah= *_i32(a,uint32(ag)+8)
*_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+16)=ah
Fn9948(m,e,8607946,b+16)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
e:s= *_i32(a,uint32(l)+12)
if s!=0{goto i
}
goto f
j:if n==0{goto r
}
u=5381
o=f
s:Q=int32(*_i8(a,uint32(o)))
v=Q^u*33
w=o+1
if uint32(w)<uint32(f+n){u=v
o=w
goto s
}
x=v
t:R= *_i32(a,uint32(i))
S= *_i32(a,uint32(i)+12)
T=base.I32_rem_u_s(x,S)
p=n
j=f
y=R+T<<2
goto k
r:x=5381
goto t
b:C= *_i32(a,uint32(q)+8)
if C!=0{q=C
goto l
}
goto d
m:if A==0{goto b
}
Y= *_i32(a,uint32(g)+4)
if Y==j{goto n
}
goto b
o:E= *_i32(a,uint32(c)+8)
if E!=0{goto u
}
v:Fn38023(m,c)
a=m.M
goto p
u:Fn38023(m,E)
a=m.M
goto v
q:Fn9948(m,e,h,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto c
g:H= *_i32(a,uint32(d)+8)
if H!=0{goto w
}
x:Fn38023(m,d)
a=m.M
goto h
w:Fn38023(m,H)
a=m.M
goto x
}
func Fn10357(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,q,a,r,s,t,h,i,u,v,w,x,d,j,y,k int32
var f,z,A,B,g,C,l,D,n,o,E,e,p int32
c=0
q=m.G0
a=q-80
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+72))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
r= *(*int32)(unsafe.Add(b,uint32(l0)+28))
s=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+24)))
t= *(*int32)(unsafe.Add(b,_consts[66]))
*(*int32)(unsafe.Add(b,uint32(a)+4))=t
h=16
*(*int32)(unsafe.Add(b,uint32(a+h)))=a+72
*(*int32)(unsafe.Add(b,uint32(a+20)))=a+56
*(*int32)(unsafe.Add(b,uint32(a+24)))=a+68
*(*int32)(unsafe.Add(b,uint32(a+28)))=a+52
*(*int32)(unsafe.Add(b,uint32(a+32)))=a- -64
*(*int32)(unsafe.Add(b,uint32(a+36)))=a+48
*(*int32)(unsafe.Add(b,uint32(a)))=a+44
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+76
*(*int32)(unsafe.Add(b,uint32(a)+12))=a+60
if s==8{goto d
}
i=c
e:u=Fn11539(m,r,i,9600351,a)
b=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto c
}
w= *(*int32)(unsafe.Add(b,uint32(a)+44))
x= *(*int32)(unsafe.Add(b,uint32(w)))
d= *(*int32)(unsafe.Add(b,uint32(x-8)))
if d==0{goto f
}
k= *(*int32)(unsafe.Add(b,uint32(a)+64))
f= -1
z= *(*int32)(unsafe.Add(b,uint32(a)+76))
A= *(*int32)(unsafe.Add(b,uint32(a)+72))
B= *(*int32)(unsafe.Add(b,uint32(a)+68))
g=Fn16107(m,d,z,A,B)
b=m.M
C=m.ExcPending
if C!=0{goto a
}
if g== -1{e=f
goto b
}
if k!=0{goto g
}
n=g
h:o=Fn16091(m,d)
b=m.M
E=m.ExcPending
if E!=0{goto a
}
if o== -1{e=f
goto b
}
e=o+n
b:if e== -1{goto i
}
p=3
j: *(*int32)(unsafe.Add(b,uint32(l1)+8))=p
c:m.G0=a+80
return
d:i=l0+h
goto e
a:return
f:j=0
Fn13876(m,j,8520852,j)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
goto c
g:l=Fn16099(m,d,k)
b=m.M
D=m.ExcPending
if D!=0{goto a
}
if l== -1{e=f
goto b
}
n=l+g
goto h
i:p=2
goto j
}
func Fn10540(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,b,o,e,f,x,y,h,z,i,A,B,C,p,d,q int32
var D,j,E,F,G,H,g,r,s,t,c,k,I,l,n,J int32
var u,K,L,v,N int32
var O int64
_=A
w=m.G0
b=w-16
m.G0=b
*_i64(a,uint32(b)+8)=0
o=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
e=l0
f=0
d:x=int32(*_u8(a,uint32(e)))
if f!=0{goto e
}
i=1
f:A=Fn13743(m,b+8,i,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+8)
p=C
d=i
g: *_u8(a,uint32(p+d+19))=uint8(x)
q= *_i32(a,uint32(b)+8)
*_i32(a,uint32(q)+16)=d
D=int32(*_u8(a,uint32(e)))
if D!=0{e=e+1
f=q
goto d
}
if o&1!=0{goto h
}
j=d
i:if l1!=0{goto j
}
G=Fn11462(m,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=G
k:r=base.B2i32(g!=0)&o
if r!=0{goto l
}
s=0
m:t=s+g
c= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(c)+16)
if k!=0{goto n
}
o:if r==0{goto b
}
*_i32(a,uint32(g))=k
I=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
if I!=1{goto b
}
l= *(*int32)(unsafe.Add(a,_consts[69]))
if l==0{goto b
}
if l1!=0{goto p
}
n=83
q:J= *_i32(a,uint32(l))
if n==J{goto b
}
u=l+n<<3
O= *_i64(a,uint32(u)+8)
*_i64(a,uint32(u)+8)=O+1
b:K=int32(*_u8(a,uint32(c)+4))
if K&64!=0{goto c
}
L= *_i32(a,uint32(c))
v=L-1
*_i32(a,uint32(c))=v
if v!=0{goto c
}
Fn11415(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c:m.G0=b+16
return t
e:y= *_i32(a,uint32(f)+16)
h=y+1
z= *_i32(a,uint32(b)+12)
if uint32(h)<uint32(z){p=f
d=h
goto g
}
i=h
goto f
a:return 0
h:j=d+8
goto i
j:E=Fn11413(m,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=E
goto k
l:s=8
goto m
n:base.MemoryCopy(m,t,c+20,k)
goto o
p:n=84
goto q
}
func Fn10544(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int64)int32{a:=m.M
var D,P,aA,aB,aC,q,aD,b,i,c,E,Q,R,aE,r,j int32
var S,s,T,U,V,F,W,g,d,k,G,X,H,Y,aF,t int32
var l,Z,u,aa,ab,ac,I,ad,h,e,v,ae,J,af,aG,w int32
var n,ag,x,ah,ai,aj,K,ak,f,y,al,L,am,aH,z,o int32
var an,A,ao,ap,aq,N,ar,B,p,aI,as,C,aJ,aK,at,au int32
var aL,aM,aN,av,aw,aO,aP,aQ,ax,ay,aR,aS,aT,az,aU,O int32
D=0
*_i32(a,uint32(l1))=D
if uint32(l7)<=19{P= *_i32(a,uint32(l2)+136)
aA= *_i32(a,uint32(P)+556)
aB= *_i32(a,uint32(aA)+4)
m.T0[aB].(func(*base.Module,int32,int32,int32,int32))(m,P,2027,9431854,8949793)
a=m.M
aC=m.ExcPending
if aC!=0{return 0
}
return 0
}
if l4==0{O=D
}else{if l5==0{O=D
}else{q=Fn38022(m,33)
a=m.M
*_i32(a,uint32(l1))=32
aD=m.G0
b=aD-176
m.G0=b
i=b+72
*_i64(a,uint32(i)+32)=0
*_i64(a,uint32(i)+24)=6620516960021240235
*_i64(a,uint32(i)+16)= -7276294671082564993
*_i64(a,uint32(i)+8)= -6534734903820487822
*_i64(a,uint32(i))= -4942790177982912921
c=b+72
E= *_i32(a,uint32(c)+32)
Q=3
R=E+l5<<(uint(Q)%32)
*_i32(a,uint32(c)+32)=R
aE= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+36)=aE+base.B2i32(uint32(R)<uint32(E))+int32(uint32(l5)>>29)
r=int32(uint32(E)>>(uint(Q)%32))&63
j=64-r
if uint32(j)<=uint32(l5){S=b+112
if j!=0{base.MemoryCopy(m,S+r,l4,j)
}else{}
Fn2939(m,c,S)
a=m.M
if uint32(r^127)<uint32(l5){s=j
for{Fn2939(m,c,l4+s)
a=m.M
T=s- -64
if uint32(s+127)<uint32(l5){s=T
continue
}
break
break
}
U=T
}else{U=j
}
V=0
F=U
}else{V=r
F=0
}
W=l5-F
if W!=0{base.MemoryCopy(m,c+V+40,l4+F,W)
}else{}
g=b+72
Fn2940(m,b+32,g)
a=m.M
*_i64(a,uint32(g)+32)=0
*_i64(a,uint32(g)+24)=6620516960021240235
*_i64(a,uint32(g)+16)= -7276294671082564993
*_i64(a,uint32(g)+8)= -6534734903820487822
*_i64(a,uint32(g))= -4942790177982912921
d=b+72
k=32
G=b+k
X=0
H= *_i32(a,uint32(d)+32)
Y=H+256
*_i32(a,uint32(d)+32)=Y
aF= *_i32(a,uint32(d)+36)
*_i32(a,uint32(d)+36)=aF+base.B2i32(uint32(Y)<uint32(H))+X
t=int32(uint32(H)>>3)&63
l=64-t
if uint32(l)<=uint32(k){Z=b+112
if l!=0{base.MemoryCopy(m,Z+t,G,l)
}else{}
Fn2939(m,d,Z)
a=m.M
if uint32(t^127)<uint32(k){u=l
for{Fn2939(m,d,G+u)
a=m.M
aa=u- -64
if uint32(u+127)<uint32(k){u=aa
continue
}
break
break
}
ab=aa
}else{ab=l
}
ac=0
I=ab
}else{ac=t
I=X
}
ad=k-I
if ad!=0{base.MemoryCopy(m,d+ac+40,G+I,ad)
}else{}
h=b+72
Fn2940(m,b,h)
a=m.M
*_i64(a,uint32(h)+32)=0
*_i64(a,uint32(h)+24)=6620516960021240235
*_i64(a,uint32(h)+16)= -7276294671082564993
*_i64(a,uint32(h)+8)= -6534734903820487822
*_i64(a,uint32(h))= -4942790177982912921
e=b+72
v=32
ae=0
J= *_i32(a,uint32(e)+32)
af=J+256
*_i32(a,uint32(e)+32)=af
aG= *_i32(a,uint32(e)+36)
*_i32(a,uint32(e)+36)=aG+base.B2i32(uint32(af)<uint32(J))+ae
w=int32(uint32(J)>>3)&63
n=64-w
if uint32(n)<=uint32(v){ag=b+112
if n!=0{base.MemoryCopy(m,ag+w,b,n)
}else{}
Fn2939(m,e,ag)
a=m.M
if uint32(w^127)<uint32(v){x=n
for{Fn2939(m,e,b+x)
a=m.M
ah=x- -64
if uint32(x+127)<uint32(v){x=ah
continue
}
break
break
}
ai=ah
}else{ai=n
}
aj=0
K=ai
}else{aj=w
K=ae
}
ak=v-K
if ak!=0{base.MemoryCopy(m,e+aj+40,b+K,ak)
}else{}
f=b+72
y=20
al=0
L= *_i32(a,uint32(f)+32)
am=L+160
*_i32(a,uint32(f)+32)=am
aH= *_i32(a,uint32(f)+36)
*_i32(a,uint32(f)+36)=aH+base.B2i32(uint32(am)<uint32(L))+al
z=int32(uint32(L)>>3)&63
o=64-z
if uint32(o)<=uint32(y){an=b+112
if o!=0{base.MemoryCopy(m,an+z,l6,o)
}else{}
Fn2939(m,f,an)
a=m.M
if uint32(z^127)<uint32(y){A=o
for{Fn2939(m,f,l6+A)
a=m.M
ao=A- -64
if uint32(A+127)<uint32(y){A=ao
continue
}
break
break
}
ap=ao
}else{ap=o
}
aq=0
N=ap
}else{aq=z
N=al
}
ar=y-N
if ar!=0{base.MemoryCopy(m,f+aq+40,l6+N,ar)
}else{}
Fn2940(m,q,b+72)
a=m.M
B=0
for{p=q+B
aI=int32(*_u8(a,uint32(p)))
as=32
C=b+as+B
aJ=int32(*_u8(a,uint32(C)))
aK=aI^aJ
*_u8(a,uint32(p))=uint8(aK)
at=1
au=p+at
aL=int32(*_u8(a,uint32(au)))
aM=int32(*_u8(a,uint32(C+at)))
aN=aL^aM
*_u8(a,uint32(au))=uint8(aN)
av=2
aw=p+av
aO=int32(*_u8(a,uint32(aw)))
aP=int32(*_u8(a,uint32(C+av)))
aQ=aO^aP
*_u8(a,uint32(aw))=uint8(aQ)
ax=3
ay=p+ax
aR=int32(*_u8(a,uint32(ay)))
aS=int32(*_u8(a,uint32(C+ax)))
aT=aR^aS
*_u8(a,uint32(ay))=uint8(aT)
az=B+4
if az!=as{B=az
continue
}
break
break
}
m.G0=b+176
aU=0
*_u8(a,uint32(q)+32)=uint8(aU)
O=q
}
}
return O
}
func Fn10936(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,b,w,x,e,h,f,y,z,i,A,B,C,j,D,E int32
var F,G,k,c,d,H,l,n,g int32
var o,p,q,r,s,t,u,I int64
v=m.G0
b=v-32
m.G0=b
if l1!=0{goto f
}
r=1073741824
h=1073741824
s= *(*int64)(unsafe.Add(a,_consts[70]))
if s<r{j=h
u=s
goto b
}
f=h
t=r
g:y=Fn11480(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if l5==8{goto c
}
i= -1
if y!=i{goto c
}
A= *(*int32)(unsafe.Add(a,_consts[8]))
B= *_i32(a,uint32(A+140))
*_i32(a,uint32(b)+20)=B
*_i32(a,uint32(b)+16)=f
Fn13870(m,2,9518004,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=i
d:m.G0=b+32
return g
e:E= *(*int32)(unsafe.Add(a,_consts[37]))
F=Fn13251(m,E,8500562,16)
a=m.M
G= *_i32(a,uint32(F))
k= *_i32(a,uint32(G)+20)
c= *_i32(a,uint32(k)+16)
d=Fn11413(m,(c+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=644245094401
l=d+20
if c!=0{goto h
}
i: *_i32(a,uint32(l0)+20)=d
n=0
*_u8(a,uint32(c+l))=uint8(n)
I= *(*int64)(unsafe.Add(a,_consts[70]))
*(*int64)(unsafe.Add(a,_consts[71]))=I
g=n
goto d
b: *_i64(a,uint32(b)+8)=u
*_i32(a,uint32(b))=j
Fn13870(m,2,9518134,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto e
f:w= *_i32(a,uint32(l0))
o=Fn13421(m,l1,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=base.I32_wrap_i64(o)
p= *(*int64)(unsafe.Add(a,_consts[70]))
q=o&4294967295
if q<=p{f=e
t=q
goto g
}
if e== -1{goto e
}
j=e
u=p
goto b
a:return 0
c: *(*int64)(unsafe.Add(a,_consts[71]))=t
g=0
goto d
h:base.MemoryCopy(m,l,k+20,c)
goto i
}
func Fn11122(m*base.Module,l0 int32)int32{a:=m.M
var d,i,e,j,c,k,l,r,s,t,u,v,w,x,b,y int32
var n,z,A,B,C,D,f,g,o,h,E,p,F,G,H,I int32
var J int32
var q,K,L int64
d= *_i32(a,uint32(l0)+4)
if d!=0{goto e
}
e= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+8)
if j==0{c=e
goto b
}
*_i32(a,uint32(j))=e
c=e
b:if c==0{goto f
}
l=c
g: *_i32(a,uint32(l)+4)=d
h: *_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
r= *_i32(a,uint32(l0)+24)
if r!=1{goto c
}
s=int32(*_u8(a,uint32(l0)+20))
if s==0{goto c
}
return l0
e:i= *_i32(a,uint32(l0))
*_i32(a,uint32(d))=i
c=i
goto b
f:k= *_i32(a,uint32(l0)+8)
if k==0{goto h
}
l=k
goto g
c:t=int32(*_u8(a,uint32(l0)+21))
if t==1{goto i
}
w=Fn11437(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=w
j:q= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=q
y= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+24)=y
K= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=K
L= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=L
n=base.I32_wrap_i64(q)
z=int32(*_u8(a,uint32(b)+21))
if z==1{goto k
}
C=Fn11462(m,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=C
l: *_i32(a,uint32(b)+12)=f
g= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(b)+16)
if o!=0{goto m
}
n:h=1
*_u8(a,uint32(b)+20)=uint8(h)
*_i32(a,uint32(b)+24)=h
E= *_i32(a,uint32(l0)+24)
p=E-h
*_i32(a,uint32(l0)+24)=p
if p==0{goto o
}
p:return b
i:u=Fn11413(m,28)
a=m.M
v=m.ExcPending
if v==0{b=u
goto j
}
a:return 0
k:A=Fn11413(m,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=A
goto l
m:base.MemoryCopy(m,f,g,o)
goto n
o:F=int32(*_u8(a,uint32(l0)+20))
if F!=1{goto d
}
G=int32(*_u8(a,uint32(l0)+21))
if G==1{goto q
}
Fn11415(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d:I=int32(*_u8(a,uint32(l0)+21))
if I==1{goto r
}
Fn11415(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto p
q:Fn38023(m,g)
a=m.M
goto d
r:Fn38023(m,l0)
a=m.M
return b
}
func Fn11270(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,c,h,b,s,g,t,u,v,w,x,y,i,z,e,A int32
var B,C,D,j,k,E,F,G,l,n,o,f,p,q,H,d int32
var I int64
r=m.G0
c=r-32
m.G0=c
if l2!=4097{d= -1
goto b
}
h= *_i32(a,uint32(l0)+4)
b=Fn11437(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+16)=11
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
g=0
*_u8(a,uint32(b)+31)=uint8(g)
I= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(b)+20)=I
t= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(b)+27)=t
u= *_i32(a,uint32(h)+8)
v=Fn12025(m,u,b,c+16,g,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*_u8(a,uint32(b)+4))
if x&64!=0{goto c
}
y= *_i32(a,uint32(b))
i=y-1
*_i32(a,uint32(b))=i
if i!=0{goto c
}
Fn11415(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:e= -1
if v==e{goto e
}
j=int32(*_u8(a,uint32(c)+24))
k=2
if uint32(k)<=uint32(j-k){goto f
}
q=0
g:Fn13803(m,c+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=q
b:m.G0=c+32
return d
a:return 0
e:A= *_i32(a,uint32(h))
B= *_i32(a,uint32(A)+12)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(c))=C+20
Fn11193(m,l0,0,2,1,39,9602266,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=e
goto b
f:switch j{case 0:d=e
goto b
default:case 6:goto d
}
E=Fn13648(m,c+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto d
}
Fn13803(m,c+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=e
goto b
d:l=4095
n= *_i32(a,uint32(c)+16)
o= *_i32(a,uint32(n)+16)
if uint32(l)<=uint32(o){goto h
}
f=o
i:if f!=0{goto j
}
k:p=0
*_u8(a,uint32(l1)+uint32(_consts[74]))=uint8(p)
*_u8(a,uint32(l1+f))=uint8(p)
q=4097
goto g
h:f=l
goto i
j:base.MemoryCopy(m,l1,n+20,f)
goto k
}
func Fn11358(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,L,N,O,v,P,w,d,Q,R,S,T,x,e,b,U int32
var V,W,X,Y,y,Z,z,A,aa,ab,f,g,B,ac,h,ad int32
var C,ae,af,ag,ah,c,D,q,ai,E,r,F,i,j,G,aj int32
var ak,H,s,I,t,k,l,al,am,n,an,J,o int32
var K,ao,ap,u,aq int64
_,_=W,ao
p=0
L=int32(*_u8(a,uint32(l2)+26))
if L!=1{goto k
}
N=int32(*_u8(a,uint32(l2)+25))
if N!=0{goto f
}
O=int32(*_u8(a,uint32(l0)+6))
if O&16!=0{goto f
}
w=l0+12
l:d= *_i32(a,uint32(w))
if d==0{goto m
}
Q=int32(*_u8(a,uint32(l0)+7))
if Q&2!=0{goto n
}
S= *_i32(a,uint32(l0)+124)
T= *_i32(a,uint32(l2)+8)
x=S+T<<4
o:e= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(x))
U=int32(*_u8(a,uint32(d)+16))
if U&8==0{goto g
}
if e!=0{goto p
}
q:W=28089396
X= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[75]))=e
Y=m.G0
y=Y-16
m.G0=y
Z= *_i32(a,uint32(d)+128)
if Z!=0{goto r
}
s:A=0
aa=int32(*_u8(a,uint32(b)+20))
if aa!=0{c=A
goto a
}
ab= *_i32(a,uint32(b)+16)
if ab==0{c=A
goto a
}
c= -1
a:m.G0=y+16
*(*int32)(unsafe.Add(a,_consts[75]))=X
if 2<=uint32(c+1){n=c
goto b
}
o=p
c:return o
k:return 0
f:v= *_i32(a,uint32(l3))
if v<0{o=p
goto c
}
P= *_i32(a,uint32(l1)+44)
w=P+v*40+32
goto l
m:return 0
n:R= *_i32(a,uint32(l2)+8)
x=R
goto o
b:an=int32(*_u8(a,uint32(n)+4))
if an&16!=0{goto t
}
J=n
u:o=J
goto c
g:D=d+104
K= *_i64(a,uint32(b)+8)
if K==0{goto v
}
u=K
w:q= *_i32(a,uint32(D)+16)
ai= *_i32(a,uint32(D)+12)
E= *_i32(a,uint32(q+(ai|base.I32_wrap_i64(u))<<2))
if E== -1{goto x
}
r=E+q
F= *_i32(a,uint32(r)+24)
if F==b{t=r
goto h
}
i=r
j=F
y:aq= *_i64(a,uint32(i)+16)
if aq!=u{goto d
}
if j==0{goto d
}
G= *_i32(a,uint32(j)+16)
aj= *_i32(a,uint32(b)+16)
if G!=aj{goto d
}
ak=Fn37983(m,j+20,b+20,G)
a=m.M
if ak==0{t=i
goto h
}
d:H= *_i32(a,uint32(i)+12)
if H== -1{goto z
}
s=H+q
I= *_i32(a,uint32(s)+24)
if I!=b{i=s
j=I
goto y
}
t=s
h:k=t
i:if k==0{goto A
}
l= *_i32(a,uint32(k))
al= *_i32(a,uint32(l)+20)
if al==e{n=l
goto b
}
if e!=0{goto B
}
am=int32(*_u8(a,uint32(l)+4))
if am&1==0{o=p
goto c
}
n=l
goto b
p:V=int32(*_u8(a,uint32(e)+16))
if V&8==0{goto g
}
goto q
C:f= *_i32(a,uint32(z))
g= *_i32(a,uint32(f)+4)
if g&14==0{goto e
}
B= *(*int32)(unsafe.Add(a,_consts[75]))
if B==0{goto D
}
h=B
E:ad= *_i32(a,uint32(f)+20)
if ad==h{goto e
}
if g&8!=0{goto F
}
G:if g&4!=0{goto H
}
af= *_i32(a,uint32(f)+32)
ag= *_i32(a,uint32(af)+20)
ah=Fn13547(m,ag,h)
a=m.M
if ah==0{goto j
}
e:c=f
goto a
r:z=Fn13325(m,d+104,b)
a=m.M
if z!=0{goto C
}
goto s
j:c= -1
goto a
D:ac=Fn12017(m)
a=m.M
h=ac
goto E
F:C=Fn13546(m,h,d,b)
a=m.M
if C!=0{goto I
}
if g&1!=0{goto e
}
goto G
I:c=C
goto a
H:ae= *_i32(a,uint32(f)+20)
if ae!=d{c=0
goto a
}
goto j
v:ao=Fn13772(m,b)
a=m.M
ap= *_i64(a,uint32(b)+8)
u=ap
goto w
x:k=0
goto i
z:k=0
goto i
A:return 0
B:return 0
t:J=0
goto u
}
func Fn11359(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,Y,Z,aa,ab,ac,u,ad,ae,af,ag,ah,ai,C,l,D int32
var aj,ak,v,al,E,h,am,an,ao,ap,aq,ar,F,i,G,H int32
var as,w,I,at,au,f,J,e,av,aw,ax,ay,K,j,d,az int32
var aA,aB,aC,aD,L,aE,N,O,aF,aG,k,n,P,aH,o,aI int32
var Q,aJ,aK,aL,aM,g,R,x,aN,S,y,T,p,q,U,aO int32
var aP,V,z,W,A,r,s,aQ,aR,t,aS,b int32
var X,aT,aU,B,aV int64
_,_=aB,aT
c=0
Y=int32(*_u8(a,uint32(l2)+25))
if Y!=1{b=c
goto a
}
Z=int32(*_u8(a,uint32(l2)+26))
switch Z{case 0:goto n
case 1:goto o
default:b=c
}
a:return b
d:if e==0{b=c
goto a
}
av=int32(*_u8(a,uint32(l1)+7))
if av&2!=0{goto p
}
ax= *_i32(a,uint32(l1)+124)
ay= *_i32(a,uint32(l2)+4)
K=ax+ay<<4
q:j= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(K))
az=int32(*_u8(a,uint32(e)+16))
if az&8==0{goto i
}
if j!=0{goto r
}
s:aB=28089396
aC= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[75]))=j
aD=m.G0
L=aD-16
m.G0=L
aE= *_i32(a,uint32(e)+128)
if aE!=0{goto t
}
u:O=0
aF=int32(*_u8(a,uint32(d)+20))
if aF!=0{g=O
goto c
}
aG= *_i32(a,uint32(d)+16)
if aG==0{g=O
goto c
}
g= -1
c:m.G0=L+16
*(*int32)(unsafe.Add(a,_consts[75]))=aC
if 2<=uint32(g+1){t=g
goto e
}
b=c
goto a
o:af=int32(*_u8(a,uint32(l1)+7))
if af&2!=0{goto v
}
ah= *_i32(a,uint32(l1)+124)
ai= *_i32(a,uint32(l2)+8)
C=ah+ai<<4
w:l= *_i32(a,uint32(C)+16)
if l0==0{goto j
}
D=Fn13325(m,l0+216,l)
a=m.M
if D==0{goto j
}
aj= *_i32(a,uint32(D))
J=aj
x:e=J
goto d
n:aa=int32(*_u8(a,uint32(l1)+6))
if aa&16!=0{b=c
goto a
}
ab= *_i32(a,uint32(l2)+8)
switch ab&15-1{case 0,2:goto y
case 1:default:b=c
goto a
}
u= *_i32(a,uint32(l1)+12)
if u==0{b=c
goto a
}
ad=int32(*_u8(a,uint32(u)+16))
if ad&8==0{b=c
goto a
}
ae= *_i32(a,uint32(u)+8)
e=ae
goto d
y:ac= *_i32(a,uint32(l1)+12)
e=ac
goto d
v:ag= *_i32(a,uint32(l2)+8)
C=ag
goto w
j:ak= *(*int32)(unsafe.Add(a,_consts[76]))
v=Fn13325(m,ak,l)
a=m.M
if v==0{goto f
}
if l1!=0{goto z
}
E=0
A:h= *_i32(a,uint32(v))
am=int32(*_u8(a,uint32(h)+17))
if am&4!=0{goto B
}
C:ar=int32(*_u8(a,uint32(h)))
if ar!=2{f=h
goto b
}
F= *_i32(a,uint32(h)+360)
if F==0{goto f
}
if F==E{f=h
goto b
}
f:i=0
if l1==i{f=i
goto b
}
G= *_i32(a,uint32(l1)+12)
if G==0{f=i
goto b
}
H= *_i32(a,uint32(G)+4)
as= *_i32(a,uint32(H)+16)
w= *_i32(a,uint32(l)+16)
if as!=w{f=i
goto b
}
I=20
at=Fn13678(m,H+I,w,l+I,w)
a=m.M
if at!=0{f=i
goto b
}
au= *_i32(a,uint32(l1)+12)
f=au
b:J=f
goto x
z:al= *_i32(a,uint32(l1)+104)
E=al
goto A
B:an=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
if an&16!=0{goto f
}
ao= *(*int32)(unsafe.Add(a,_consts[78]))
ap= *(*int32)(unsafe.Add(a,_consts[79]))
aq= *_i32(a,uint32(ap)+16)
if uint32((v-aq)>>5)<uint32(ao){f=h
goto b
}
goto C
p:aw= *_i32(a,uint32(l2)+4)
K=aw
goto q
e:aS= *_i32(a,uint32(t)+4)
b=aS<<27>>31&t
goto a
i:R=e+104
X= *_i64(a,uint32(d)+8)
if X==0{goto D
}
B=X
E:x= *_i32(a,uint32(R)+16)
aN= *_i32(a,uint32(R)+12)
S= *_i32(a,uint32(x+(aN|base.I32_wrap_i64(B))<<2))
if S== -1{goto F
}
y=S+x
T= *_i32(a,uint32(y)+24)
if T==d{A=y
goto k
}
p=y
q=T
G:aV= *_i64(a,uint32(p)+16)
if aV!=B{goto g
}
if q==0{goto g
}
U= *_i32(a,uint32(q)+16)
aO= *_i32(a,uint32(d)+16)
if U!=aO{goto g
}
aP=Fn37983(m,q+20,d+20,U)
a=m.M
if aP==0{A=p
goto k
}
g:V= *_i32(a,uint32(p)+12)
if V== -1{goto H
}
z=V+x
W= *_i32(a,uint32(z)+24)
if W!=d{p=z
q=W
goto G
}
A=z
k:r=A
l:if r==0{b=c
goto a
}
s= *_i32(a,uint32(r))
aQ= *_i32(a,uint32(s)+20)
if aQ==j{t=s
goto e
}
if j!=0{b=c
goto a
}
aR=int32(*_u8(a,uint32(s)+4))
if aR&1==0{b=c
goto a
}
t=s
goto e
r:aA=int32(*_u8(a,uint32(j)+16))
if aA&8==0{goto i
}
goto s
I:k= *_i32(a,uint32(N))
n= *_i32(a,uint32(k)+4)
if n&14==0{goto h
}
P= *(*int32)(unsafe.Add(a,_consts[75]))
if P==0{goto J
}
o=P
K:aI= *_i32(a,uint32(k)+20)
if aI==o{goto h
}
if n&8!=0{goto L
}
M:if n&4!=0{goto N
}
aK= *_i32(a,uint32(k)+32)
aL= *_i32(a,uint32(aK)+20)
aM=Fn13547(m,aL,o)
a=m.M
if aM==0{goto m
}
h:g=k
goto c
t:N=Fn13325(m,e+104,d)
a=m.M
if N!=0{goto I
}
goto u
m:g= -1
goto c
J:aH=Fn12017(m)
a=m.M
o=aH
goto K
L:Q=Fn13546(m,o,e,d)
a=m.M
if Q!=0{goto O
}
if n&1!=0{goto h
}
goto M
O:g=Q
goto c
N:aJ= *_i32(a,uint32(k)+20)
if aJ!=e{g=0
goto c
}
goto m
D:aT=Fn13772(m,d)
a=m.M
aU= *_i64(a,uint32(d)+8)
B=aU
goto E
F:r=0
goto l
H:r=0
goto l
}
func Fn11415(m*base.Module,l0 int32){a:=m.M
var o,p,q,b,r,s,t,f,u,e,v,g,d,w,h,i int32
var j,c,k,x,l,y,n,z,A,B,C,D,E int32
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
b= *(*int32)(unsafe.Add(a,_consts[8]))
r= *_i32(a,uint32(b))
if r!=0{goto d
}
f=l0&2097151
if f==0{goto e
}
e=l0& -2097152
v= *_i32(a,uint32(e))
if v!=b{goto f
}
g=int32(uint32(f)>>12)
d= *_i32(a,uint32(e|g<<2)+432)
if d<0{goto g
}
if uint32(d)<=1073741823{goto h
}
if l0&4095!=0{goto i
}
y= *_i32(a,uint32(b)+8)
n=d&1023
*_i32(a,uint32(b)+8)=y-n<<12
Fn11428(m,b,e,g,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:E=m.G0
m.G0=E+32
return
c:base.Wasm_trap_unreachable()
for{}
d:s= *_i32(a,uint32(b)+220)
m.T0[s].(func(*base.Module,int32))(m,l0)
a=m.M
t=m.ExcPending
if t==0{goto b
}
a:return
i:Fn11412(m,9034478)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:Fn11412(m,9034478)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:Fn11412(m,9530259)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:Fn11412(m,9034478)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:if l0==0{goto b
}
Fn11427(m,b,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:w= *_i32(a,uint32(b)+8)
h=d<<2&124
i= *_i32(a,uint32(h)+uint32(_consts[80]))
*_i32(a,uint32(b)+8)=w-i
j=h+b
c= *_i32(a,uint32(j)+20)
if l0==c{goto j
}
*_i32(a,uint32(l0))=c
k=l0+i-4
x= *_i32(a,uint32(b)+16)
l=8
*_i32(a,uint32(k))=x^(k^(int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(l)%32))^base.I32_rotr(c,l)))
*_i32(a,uint32(j+20))=l0
goto b
}
func Fn11694(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,f,C,y,g,D,h,E,i,F,G,H,j,z,b int32
var I,J,k,K,l,L,n,N,o,O,p,P,Q,R,q,A int32
var c,S,T,r,U,s,V,B,d,t,W,X,Y,u,e,v int32
var Z int32
_,_,_=F,P,W
w=0
x= *_i32(a,uint32(l1)+16)
if x==w{goto c
}
f=w
f:C=int32(*_u8(a,uint32(l1+f+20)))
if 31<uint32(C){goto g
}
g= *_i32(a,uint32(l0))
if g==0{goto h
}
D= *_i32(a,uint32(g)+16)
h=D+1
E= *_i32(a,uint32(l0)+4)
if uint32(h)<uint32(E){j=h
z=g
goto i
}
i=h
j:F=Fn13743(m,l0,i,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0))
j=i
z=H
i:b=34
*_u8(a,uint32(j+z+19))=uint8(b)
I= *_i32(a,uint32(l0))
*_i32(a,uint32(I)+16)=j
Fn11686(m,l0,b,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
k= *_i32(a,uint32(l0))
if k==0{B=b
goto d
}
K= *_i32(a,uint32(k)+16)
l=K+1
L= *_i32(a,uint32(l0)+4)
if uint32(L)<=uint32(l){d=l
t=b
goto b
}
u=k
e=l
v=b
e: *_u8(a,uint32(u+e+19))=uint8(v)
Z= *_i32(a,uint32(l0))
*_i32(a,uint32(Z)+16)=e
return
b:W=Fn13743(m,l0,d,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0))
u=Y
e=d
v=t
goto e
d:d=1
t=B
goto b
c:n= *_i32(a,uint32(l0))
if n==0{goto k
}
N= *_i32(a,uint32(n)+16)
o=N+1
O= *_i32(a,uint32(l0)+4)
if uint32(o)<uint32(O){q=o
A=n
goto l
}
p=o
m:P=Fn13743(m,l0,p,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0))
q=p
A=R
l:c=39
*_u8(a,uint32(q+A+19))=uint8(c)
S= *_i32(a,uint32(l0))
*_i32(a,uint32(S)+16)=q
Fn11695(m,l0,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
r= *_i32(a,uint32(l0))
if r==0{B=c
goto d
}
U= *_i32(a,uint32(r)+16)
s=U+1
V= *_i32(a,uint32(l0)+4)
if uint32(s)<uint32(V){u=r
e=s
v=c
goto e
}
d=s
t=c
goto b
g:y=f+1
if y!=x{f=y
goto f
}
goto c
h:i=1
goto j
a:return
k:p=1
goto m
}
func Fn11789(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,b,I,J,K,k,s,t,l,c,n,d,o,L,N,p int32
var u,v,w,g,h,O,P,Q,x,R,y,S,q,z,T,U int32
var A,B,C,V,i,D,e,W,r,X,Y,Z,aa,j,ab,ac int32
var ad,f,E,F,G int32
H=m.G0
b=H-16
m.G0=b
I= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
J=Fn11538(m,I,9223099,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J== -1{goto d
}
k= *_i32(a,uint32(b)+12)
s=9006204
t=int32(*_u8(a,uint32(k+20)))
if t!=0{goto f
}
w=s
g:g=w
h=0
b:O=Fn37838(m,h)
a=m.M
P=int32(*_u8(a,uint32(g)))
Q=Fn37838(m,P)
a=m.M
if O-Q==0{goto h
}
y=Fn13252(m,28088176,k)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if y==0{goto e
}
q=y
i:z= *_i32(a,uint32(q)+24)
if z!=0{goto j
}
k:A=base.B2i32(z!=0)
B= *(*int32)(unsafe.Add(a,_consts[81]))
C= *_i32(a,uint32(B)+20)
if C!=0{goto l
}
G=A
m:if G&1!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=2
d:m.G0=b+16
return
a:return
f:l=k+21
c=s
n=4
d=t
n:o=int32(*_u8(a,uint32(c)))
if o==0{g=c
h=d
goto b
}
if n==0{g=c
h=d
goto b
}
if d!=o{goto o
}
p:p=1
u=c+p
v=int32(*_u8(a,uint32(l)))
if v!=0{l=l+p
c=u
n=n-p
d=v
goto n
}
w=u
goto g
o:L=Fn37838(m,d)
a=m.M
N=Fn37838(m,o)
a=m.M
if L!=N{g=c
h=d
goto b
}
goto p
h:x=Fn13251(m,28088176,8913207,4)
a=m.M
if x==0{goto e
}
R= *_i32(a,uint32(x))
q=R
goto i
j:T=Fn13254(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=T
goto k
l:V= *_i32(a,uint32(B)+16)
i=V
D=C<<5
e=A
q:W=int32(*_u8(a,uint32(i+8)))
if W==0{f=e
goto c
}
r= *_i32(a,uint32(i))
X=int32(*_u8(a,uint32(r)))
if X!=1{f=e
goto c
}
Y= *_i32(a,uint32(r)+60)
if Y!=q{f=e
goto c
}
if e&1==0{goto r
}
s:j= *_i32(a,uint32(r)+8)
ab=int32(*_u8(a,uint32(j)+4))
if ab&64==0{goto t
}
u:Fn11570(m,l1,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=1
c:E=32
F=D-E
if F!=0{i=i+E
D=F
e=f
goto q
}
G=f
goto m
r:Z=Fn13254(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=Z
goto s
t:ac= *_i32(a,uint32(j))
*_i32(a,uint32(j))=ac+1
goto u
}
func Fn11893(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,d,B,k,s,C,D,e,E,F,G,H,I,J,K,b int32
var t,l,L,u,n,v,f,g,w,N,O,x,o,y,p,h int32
var i,P,Q,R,S,T,U,V,W,X,Y,Z,aa,j,ab,ac int32
var ad,z,ae,c int32
var A,af,ag,q,ah,ai,aj,ak int64
_=af
r= -1
d= *_i32(a,uint32(l1)+8)
B=int32(*_u16(a,uint32(d)))
if B!=64{c=r
goto c
}
k=d+8
s= *(*int32)(unsafe.Add(a,_consts[82]))
C=int32(*_u8(a,uint32(d)+16))
if C==6{goto h
}
H=Fn13655(m,k)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=m.T0[s].(func(*base.Module,int32)int32)(m,H)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=J
e:t= *(*int32)(unsafe.Add(a,_consts[83]))
A= *_i64(a,uint32(b)+8)
if A==0{goto i
}
q=A
j:l= *_i32(a,uint32(t)+16)
L= *_i32(a,uint32(t)+12)
u= *_i32(a,uint32(l+(L|base.I32_wrap_i64(q))<<2))
if u== -1{goto k
}
n=u+l
v= *_i32(a,uint32(n)+24)
if v==b{p=n
goto f
}
f=n
g=v
l:ah= *_i64(a,uint32(f)+16)
if ah!=q{goto d
}
if g==0{goto d
}
w= *_i32(a,uint32(g)+16)
N= *_i32(a,uint32(b)+16)
if w!=N{goto d
}
O=Fn37983(m,g+20,b+20,w)
a=m.M
if O==0{p=f
goto f
}
d:x= *_i32(a,uint32(f)+12)
if x== -1{goto m
}
o=x+l
y= *_i32(a,uint32(o)+24)
if y!=b{f=o
g=y
goto l
}
p=o
f:h=p
g:if h!=0{goto n
}
U=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if U!=0{goto b
}
V= *_i32(a,uint32(b)+16)
if V!=20{goto b
}
ai= *_i64(a,uint32(b)+20)
aj= *_i64(a,uint32(b+28))
ak=int64(*_u32(a,uint32(b+36)))
if ai^8315178041243628648|(aj^7307195284741582704)|(ak^1919247457)!=0{goto b
}
switch l2{case 0:goto o
case 1:goto p
default:}
b:Y=8
*_u8(a,uint32(l0))=uint8(Y)
Z=Fn11882(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l0)+8)=Z
j=0
ab=int32(*_u8(a,uint32(d)+16))
if ab==6{c=j
goto c
}
ac=int32(*_u8(a,uint32(b)+4))
if ac&64!=0{c=j
goto c
}
ad= *_i32(a,uint32(b))
z=ad-1
*_i32(a,uint32(b))=z
if z!=0{c=j
goto c
}
Fn11415(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=j
c:return c
h:D= *_i32(a,uint32(k))
e=m.T0[s].(func(*base.Module,int32)int32)(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(k))=e
F=int32(*_u8(a,uint32(e)+4))
if F&64==0{b=e
goto e
}
G=0
*_u8(a,uint32(d)+17)=uint8(G)
b=e
goto e
a:return 0
i:af=Fn13772(m,b)
a=m.M
ag= *_i64(a,uint32(b)+8)
q=ag
goto j
k:h=0
goto g
m:h=0
goto g
n:i= *_i32(a,uint32(h))
P=int32(*_u8(a,uint32(i)+9))
if P!=1{c=r
goto c
}
Q= *_i32(a,uint32(i))
R= *_i32(a,uint32(i)+4)
S=m.T0[R].(func(*base.Module,int32)int32)(m,Q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_u8(a,uint32(i)+9)=uint8(S)
return-1
p:X=1
*(*uint8)(unsafe.Add(a,_consts[84]))=uint8(X)
goto b
o:Fn13870(m,8192,9086237,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
goto b
}
func Fn12199(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,d,q,r,s,c,g,h,t,u,v,b,w,x,i,y int32
var j,z,A,k,l,B,C,D,n,o,E,p,F,G,e int32
_,_=z,C
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+4)
d=l0+f
q=int32(*_u8(a,uint32(d)+8))
switch q{case 0:goto f
default:c=d
case 10:goto g
}
a:g=int32(*_u8(a,uint32(c)+8))
h= *_i32(a,uint32(l1)+8)
t=int32(*_u8(a,uint32(h)+8))
if g!=t{b=0
goto b
}
if uint32(g)<4{b=1
goto b
}
u=Fn13691(m,c,h)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
b=u
b:w= *(*int32)(unsafe.Add(a,_consts[17]))
if w!=0{goto h
}
i=int32(*_u8(a,uint32(l1)+27))
if i!=18{goto i
}
if b!=0{goto j
}
z=27830836
A= *(*int32)(unsafe.Add(a,_consts[85]))
k=A-1
*(*int32)(unsafe.Add(a,_consts[85]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto k
}
l:B=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if B==1{p=l
goto d
}
e=l
e:return e
g:s= *_i32(a,uint32(d))
c=s+8
goto a
f:Fn12090(m,f,l0)
a=m.M
r=m.ExcPending
if r==0{c=28089048
goto a
}
c:return 0
h:x= *_i32(a,uint32(l0))
return x
d:F=Fn12112(m,l0,p)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
e=F
goto e
m:if b==0{goto n
}
C=27830836
D= *(*int32)(unsafe.Add(a,_consts[85]))
n=D-1
*(*int32)(unsafe.Add(a,_consts[85]))=n
o= *_i32(a,uint32(l1)+36)
if n==0{goto o
}
p:E=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if E!=1{e=o
goto e
}
p=o
goto d
i:if i==34{goto m
}
y= *_i32(a,uint32(l1)+12)
if b!=0{goto q
}
j=2
r: *_i32(a,uint32(l0+y)+8)=j
return l1+28
q:j=3
goto r
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
n:return l1+56
o: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
}
func Fn12205(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,d,q,r,s,c,g,h,t,u,v,b,w,x,i,y int32
var j,z,A,k,l,B,C,D,n,o,E,p,F,G,e int32
_,_=z,C
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+4)
d=l0+f
q=int32(*_u8(a,uint32(d)+8))
switch q{case 0:goto f
default:c=d
case 10:goto g
}
a:g=int32(*_u8(a,uint32(c)+8))
h= *_i32(a,uint32(l1)+8)
t=int32(*_u8(a,uint32(h)+8))
if g!=t{b=1
goto b
}
if uint32(g)<4{b=0
goto b
}
u=Fn13691(m,c,h)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
b=u^1
b:w= *(*int32)(unsafe.Add(a,_consts[17]))
if w!=0{goto h
}
i=int32(*_u8(a,uint32(l1)+27))
if i!=18{goto i
}
if b!=0{goto j
}
z=27830836
A= *(*int32)(unsafe.Add(a,_consts[85]))
k=A-1
*(*int32)(unsafe.Add(a,_consts[85]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto k
}
l:B=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if B==1{p=l
goto d
}
e=l
e:return e
g:s= *_i32(a,uint32(d))
c=s+8
goto a
f:Fn12090(m,f,l0)
a=m.M
r=m.ExcPending
if r==0{c=28089048
goto a
}
c:return 0
h:x= *_i32(a,uint32(l0))
return x
d:F=Fn12112(m,l0,p)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
e=F
goto e
m:if b==0{goto n
}
C=27830836
D= *(*int32)(unsafe.Add(a,_consts[85]))
n=D-1
*(*int32)(unsafe.Add(a,_consts[85]))=n
o= *_i32(a,uint32(l1)+36)
if n==0{goto o
}
p:E=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if E!=1{e=o
goto e
}
p=o
goto d
i:if i==34{goto m
}
y= *_i32(a,uint32(l1)+12)
if b!=0{goto q
}
j=2
r: *_i32(a,uint32(l0+y)+8)=j
return l1+28
q:j=3
goto r
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
n:return l1+56
o: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
}
func Fn12271(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,s,c,g,t,d,u,v,h,w,x,y,z,A,o,B int32
var i,C,b,j,D,p,E,f,k,F,G,l,q,H,e,I int32
var r,J,K,L,N int32
n=0
s=m.G0
c=s-16
m.G0=c
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l1)+8)
t= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c)+12)=n
d=l0+t
u=int32(*_u8(a,uint32(d)+9))
if u==n{b=d
goto b
}
v=int32(*_u8(a,uint32(d)+8))
if v==10{goto e
}
i=d
f:C= *_i32(a,uint32(i))
*_i32(a,uint32(c)+12)=C
b=i
b:j= *_i32(a,uint32(g))
D= *_i32(a,uint32(g)+4)
p= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+8)=p
*_i32(a,uint32(b)+4)=D
*_i32(a,uint32(b))=j
if p&65280==0{f=b
goto c
}
E= *_i32(a,uint32(j))
*_i32(a,uint32(j))=E+1
f=b
c:k= *_i32(a,uint32(f))
F= *_i32(a,uint32(f)+4)
G= *_i32(a,uint32(l1)+12)
l=l0+G
q= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l)+8)=q
*_i32(a,uint32(l)+4)=F
*_i32(a,uint32(l))=k
if q&65280!=0{goto g
}
h:e= *_i32(a,uint32(c)+12)
if e==0{goto a
}
I= *_i32(a,uint32(e))
r=I-1
*_i32(a,uint32(e))=r
if r==0{goto i
}
K= *_i32(a,uint32(e)+4)
if K&-1008!=0{goto a
}
Fn13207(m,e)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
a:N= *_i32(a,uint32(l0))
m.G0=c+16
return N+28
e:h= *_i32(a,uint32(d))
w= *_i32(a,uint32(h)+24)
if w!=0{goto j
}
o=h+8
B=int32(*_u8(a,uint32(h)+17))
if B==0{b=o
goto b
}
i=o
goto f
j:x= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(x)+4)
z=Fn12092(m,d,g,1,int32(uint32(y)>>31),c+12)
a=m.M
A=m.ExcPending
if A==0{f=z
goto c
}
d:return 0
g:H= *_i32(a,uint32(k))
*_i32(a,uint32(k))=H+1
goto h
i:Fn13802(m,e)
a=m.M
J=m.ExcPending
if J!=0{goto d
}
goto a
goto a
}
func Fn12416(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,e,k,l,w,b,n,x,o,y,f,z,A,d,B,g int32
var C,c,h,D,E,i,p,F,G,H,I,J,j,K,q,L int32
var r,N,O,P int32
var Q,s,t,u int64
v= *_i32(a,uint32(l1)+4)
e=l0+v
k=int32(*_u8(a,uint32(e)+8))
if k==12{goto c
}
b=e
n=k
d:if n==4{goto e
}
y= *_i32(a,uint32(l1)+4)
f=l0+y
z=int32(*_u8(a,uint32(f)+8))
if z==12{goto f
}
d=f
g: *_i32(a,uint32(l0))=l1
B=int32(*_u8(a,uint32(d)+8))
if B==10{goto h
}
c=d
i:h= *_i32(a,uint32(c))
D= *_i32(a,uint32(c)+4)
E= *_i32(a,uint32(l1)+12)
i=l0+E
p= *_i32(a,uint32(c)+8)
*_i32(a,uint32(i)+8)=p
*_i32(a,uint32(i)+4)=D
*_i32(a,uint32(i))=h
if p&65280!=0{goto j
}
k:Fn13704(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l:J= *_i32(a,uint32(l1)+4)
j=l0+J
K=int32(*_u8(a,uint32(j)+9))
if K==0{goto b
}
q= *_i32(a,uint32(j))
L= *_i32(a,uint32(q))
r=L-1
*_i32(a,uint32(q))=r
if r!=0{goto b
}
N= *_i32(a,uint32(j))
Fn13802(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:P= *_i32(a,uint32(l0))
return P+28
c:l= *_i32(a,uint32(e))
w=int32(*_u8(a,uint32(l)+8))
b=l
n=w
goto d
e:Q= *_i64(a,uint32(b))
x= *_i32(a,uint32(l1)+12)
o=l0+x
*_i32(a,uint32(o)+8)=4
*_i64(a,uint32(o))=Q
s= *_i64(a,uint32(b))
t=s-1
if s<=t{goto m
}
u=t
n: *_i64(a,uint32(b))=u
return l1+28
m: *_i32(a,uint32(b)+8)=5
u= -4332462841530417152
goto n
f:A= *_i32(a,uint32(f))
d=A
goto g
o:H= *_i32(a,uint32(l1)+12)
Fn13169(m,g,l0+H,l1,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto l
h:g= *_i32(a,uint32(d))
C= *_i32(a,uint32(g)+24)
if C!=0{goto o
}
c=g+8
goto i
j:F= *_i32(a,uint32(h))
*_i32(a,uint32(h))=F+1
goto k
a:return 0
}
func Fn12816(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,h,u,i,v,w,j,x,y,k,b,d,z,e,A int32
var l,B,n,C,D,E,F,o,G,H,I,p,q,J,K,L int32
var r,s,N,t,O,P,f int32
var Q int64
_,_=H,K
c=1
g=2
h= *_i32(a,uint32(l1)+16)
u= *_i32(a,uint32(l1)+4)
i=l0+u
v=int32(*_u8(a,uint32(i)+8))
if int32(uint32(h)>>(uint(v)%32))&c==0{b=c
d=g
goto a
}
if h==512{goto f
}
g:b=0
d=3
a: *_i32(a,uint32(l0))=l1
z= *_i32(a,uint32(l1)+4)
e=l0+z
A=int32(*_u8(a,uint32(e)+9))
if A==0{goto b
}
l= *_i32(a,uint32(e))
B= *_i32(a,uint32(l))
n=B-1
*_i32(a,uint32(l))=n
if n!=0{goto b
}
C= *_i32(a,uint32(e))
Fn13802(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
b:E= *(*int32)(unsafe.Add(a,_consts[17]))
if E!=0{goto h
}
o=int32(*_u8(a,uint32(l1)+27))
if o!=18{goto i
}
if b==0{goto j
}
H=27830836
I= *(*int32)(unsafe.Add(a,_consts[85]))
p=I-1
*(*int32)(unsafe.Add(a,_consts[85]))=p
q= *_i32(a,uint32(l1)+36)
if p==0{goto k
}
l:J=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if J==1{t=q
goto d
}
f=q
e:return f
f:w= *_i32(a,uint32(i))
Q=int64(*_i32(a,uint32(w)+16))
j=Fn13327(m,28094152,Q)
a=m.M
if j==0{goto m
}
x= *_i32(a,uint32(j))
y= *_i32(a,uint32(x)+8)
k=y
n:if k==0{b=c
d=g
goto a
}
goto g
m:k=0
goto n
c:return 0
h:F= *_i32(a,uint32(l0))
return F
d:O=Fn12112(m,l0,t)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
f=O
goto e
o:if b!=0{goto p
}
K=27830836
L= *(*int32)(unsafe.Add(a,_consts[85]))
r=L-1
*(*int32)(unsafe.Add(a,_consts[85]))=r
s= *_i32(a,uint32(l1)+36)
if r==0{goto q
}
r:N=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if N!=1{f=s
goto e
}
t=s
goto d
i:if o==34{goto o
}
G= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+G)+8)=d
return l1+28
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
p:return l1+56
q: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto r
}
func Fn12840(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,Z,e,aa,ab,s,t,f,ac,h,i,d,ad,ae,u,af int32
var ag,v,l,w,ah,x,y,z,A,c,B,C,j,D,E,F int32
var G,n,H,I,J,K,o,L,N,O,g,P,Q,R,ai,aj int32
var S,p,T,U,q,ak,al,V,am,r,an,k,ao,ap,W,aq int32
var X,ar,Y,as,at int32
var au,av,aw int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+4)
Z= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=Z
e= *_i32(a,uint32(b)+12)
aa=int32(*_u8(a,uint32(l1)+27))
if aa!=0{goto d
}
s=0
e: *_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+8)=s
*_i32(a,uint32(b)+4)=0
t= *_i32(a,uint32(e)+68)
*_i32(a,uint32(b))=t
f= *_i32(a,uint32(b)+28)
ac= *_i32(a,uint32(e)+20)
if uint32(ac)<uint32(f){goto f
}
aj=int32(*_u8(a,uint32(e)+5))
if aj&1!=0{goto b
}
*_i32(a,uint32(b))=t+f*28
b:S= *_i32(a,uint32(e)+60)
if uint32(f)<uint32(S){goto g
}
h:q= *_i32(a,uint32(e)+36)
if q&1!=0{goto i
}
V=q
j: *(*int32)(unsafe.Add(a,_consts[87]))=b
*_i32(a,uint32(b)+40)=V
am= *_i32(a,uint32(b))
r= *_i32(a,uint32(b)+12)
an=int32(*_u16(a,uint32(r)+6))
if an&260!=0{goto a
}
k= *_i32(a,uint32(r)+36)
if k==0{goto a
}
if k&1!=0{goto k
}
W=k
l:aq=int32(*_u8(a,uint32(r)))
if aq==1{goto m
}
X=28094504
n:ar= *_i32(a,uint32(X))
Y=W+ar<<2
as= *_i32(a,uint32(Y))
if as==3{goto a
}
Fn13607(m,b,Y)
a=m.M
at=m.ExcPending
if at!=0{goto o
}
a:return am|1
d:ab= *_i32(a,uint32(l1)+12)
s=l0+ab
goto e
f:h= *_i32(a,uint32(b)+28)
i= *_i32(a,uint32(b)+12)
d= *_i32(a,uint32(i)+20)
ad=int32(*_u8(a,uint32(i)+5))
if ad&1==0{goto p
}
q:u=h<<4
af= *_i32(a,uint32(i)+44)
ag= *_i32(a,uint32(i)+60)
v=af+ag
if d==v{goto r
}
y=b+u
z=(v-d)<<4
if d+1==h{goto s
}
A=h-d
c=y
B=0
C=A& -2
t:j=c+z
D=40
E=c+D
F= *_i32(a,uint32(E))
*_i32(a,uint32(j+D))=F
G=0
*_i32(a,uint32(E))=G
n=32
au= *_i64(a,uint32(c+n))
*_i64(a,uint32(j+n))=au
H=24
I=c+H
J= *_i32(a,uint32(I))
*_i32(a,uint32(j+H))=J
K=16
av= *_i64(a,uint32(c+K))
*_i64(a,uint32(j+K))=av
*_i32(a,uint32(I))=G
o=J|(B|F)
L=c-n
N=C-2
if N!=0{c=L
B=o
C=N
goto t
}
if A&1==0{R=o
goto u
}
O=o
g=L+32
v:P=z+g
Q= *_i32(a,uint32(g)+8)
*_i32(a,uint32(P)+8)=Q
aw= *_i64(a,uint32(g))
*_i64(a,uint32(P))=aw
*_i32(a,uint32(g)+8)=0
R=O|Q
u:if R&65280==0{goto c
}
w:ai= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=ai|524288
c:goto b
p:ae= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ae+d*28
goto q
r:l=b+u+41
w=d-h
x:ah=int32(*_u8(a,uint32(l)))
if ah!=0{goto w
}
x=w+1
if x!=0{l=l-16
w=x
goto x
}
goto c
s:O=0
g=y+32
goto v
g:p=f<<4+b+56
T=f-S
y: *_i32(a,uint32(p))=0
U=T+1
if U!=0{p=p+16
T=U
goto y
}
goto h
i:ak= *(*int32)(unsafe.Add(a,_consts[16]))
al= *_i32(a,uint32(ak+q))
V=al
goto j
k:ao= *(*int32)(unsafe.Add(a,_consts[16]))
ap= *_i32(a,uint32(ao+k))
W=ap
goto l
m:X=28094508
goto n
o:return 0
}
func Fn12859(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,b,e,s,f,t,u,g,v,w,c,h,x,y int32
var d,z,A,B,i,C,D,k,E,F,G,H,l,I,J,j int32
var K,n,L,o,N,O,P int32
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
e= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l1)+8)
f=l0+s
t=int32(*_u8(a,uint32(f)+8))
if t==6{goto g
}
g=Fn13649(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if g!=0{c=g
h=g
goto d
}
w= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+w)+8)=0
b:J= *_i32(a,uint32(l1)+8)
j=l0+J
K=int32(*_u8(a,uint32(j)+9))
if K==0{goto e
}
n= *_i32(a,uint32(j))
L= *_i32(a,uint32(n))
o=L-1
*_i32(a,uint32(n))=o
if o!=0{goto e
}
N= *_i32(a,uint32(j))
Fn13802(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e:P= *_i32(a,uint32(l0))
m.G0=b+16
return P+28
f:base.Wasm_trap_unreachable()
for{}
d:x= *_i32(a,uint32(e)+20)
y= *_i32(a,uint32(x)+36)
d=m.T0[y].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,h,2,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if d!=0{goto h
}
Fn12855(m,e,h,b,l1,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:if c==0{goto b
}
G=int32(*_u8(a,uint32(c)+4))
if G&64!=0{goto b
}
H= *_i32(a,uint32(c))
l=H-1
*_i32(a,uint32(c))=l
if l!=0{goto b
}
Fn11415(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
g:u= *_i32(a,uint32(f))
c=0
h=u
goto d
a:return 0
h:A=int32(*_u8(a,uint32(d)+8))
if A==15{goto i
}
i= *_i32(a,uint32(b)+8)
if i==0{goto j
}
D= *_i32(a,uint32(i)+28)
if D&33554431!=0{goto k
}
k=0
l:Fn12421(m,d,k,l1,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto c
i:B= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+B)+8)=1
goto c
j:Fn12421(m,d,0,l1,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
k:k=i
goto l
}
func Fn12871(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,d,z,A,b,B,e,C,k,D,h,i,l,n,o,f int32
var p,g,q,E,F,c,G,H,r,I,s,J,K,t,u,L int32
var N,O,v,w,P,x,Q,R,j int32
_,_=J,N
*_i32(a,uint32(l0))=l1
y= *_i32(a,uint32(l1)+4)
d=l0+y
g:z=int32(*_u8(a,uint32(d)+8))
switch z{case 0:goto h
default:case 8:goto i
case 10:goto j
}
b:c=0
c:G= *(*int32)(unsafe.Add(a,_consts[17]))
if G!=0{goto k
}
r=int32(*_u8(a,uint32(l1)+27))
if r!=18{goto l
}
if c!=0{goto m
}
J=27830836
K= *(*int32)(unsafe.Add(a,_consts[85]))
t=K-1
*(*int32)(unsafe.Add(a,_consts[85]))=t
u= *_i32(a,uint32(l1)+36)
if t==0{goto n
}
o:L=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if L==1{x=u
goto d
}
j=u
e:return j
h:Fn12084(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto f
}
goto b
j:E= *_i32(a,uint32(d))
d=E+8
goto g
i:A= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(l0+A))
if b==0{goto b
}
B= *_i32(a,uint32(d))
e= *_i32(a,uint32(B)+16)
if b==e{c=1
goto c
}
C=int32(*_u8(a,uint32(b)+16))
if C&1!=0{goto p
}
o=e
q:f= *_i32(a,uint32(o)+8)
p=base.B2i32(f==b)
if f==b{g=p
goto a
}
if f!=0{o=f
goto q
}
g=p
a:q=g
r:c=q
goto c
p:k= *_i32(a,uint32(e)+312)
if k==0{goto s
}
D= *_i32(a,uint32(e)+328)
h=D
i=k-1
t:l= *_i32(a,uint32(h))
n=base.B2i32(l==b)
if l==b{g=n
goto a
}
if i!=0{h=h+4
i=i-1
goto t
}
g=n
goto a
s:q=0
goto r
f:return 0
k:H= *_i32(a,uint32(l0))
return H
d:Q=Fn12112(m,l0,x)
a=m.M
R=m.ExcPending
if R!=0{goto f
}
j=Q
goto e
u:if c==0{goto v
}
N=27830836
O= *(*int32)(unsafe.Add(a,_consts[85]))
v=O-1
*(*int32)(unsafe.Add(a,_consts[85]))=v
w= *_i32(a,uint32(l1)+36)
if v==0{goto w
}
x:P=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if P!=1{j=w
goto e
}
x=w
goto d
l:if r==34{goto u
}
I= *_i32(a,uint32(l1)+12)
if c!=0{goto y
}
s=2
z: *_i32(a,uint32(l0+I)+8)=s
return l1+28
y:s=3
goto z
m:return l1+56
n: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
v:return l1+56
w: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto x
}
func Fn12966(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,t,h,u,v,w,i,x,j,d,y,f,z,A,B int32
var C,D,E,F,G,k,H,l,c,n,o,p,I,g,q,J int32
var e,K,r,L,N int32
var O int64
_=D
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(l0))=l1
t= *_i32(a,uint32(l1)+16)
h=t& -4
u=int32(*_u8(a,uint32(l1)+25))
if u!=1{goto a
}
v=int32(*_u8(a,uint32(l1)+26))
switch v{case 0:goto f
case 1:goto d
default:}
a:k=Fn12088(m,b+12,h,0,l1,l0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if k!=0{goto g
}
l=28089048
h:c=l
c:n= *_i32(a,uint32(c)+8)
if n&65280==0{e=c
goto e
}
if n&255==10{goto i
}
g=c
j:q= *_i32(a,uint32(g))
J= *_i32(a,uint32(q))
*_i32(a,uint32(q))=J+1
e=g
e:O= *_i64(a,uint32(e))
K= *_i32(a,uint32(l1)+12)
r=l0+K
L= *_i32(a,uint32(e)+8)
*_i32(a,uint32(r)+8)=L
*_i64(a,uint32(r))=O
N= *_i32(a,uint32(l0))
m.G0=b+16
return N+28
d:x= *_i32(a,uint32(l0)+40)
j=x+h
d= *_i32(a,uint32(j+4))
if d==0{goto a
}
y=int32(*_u8(a,uint32(d)+8))
if y!=0{c=d
goto c
}
f= *_i32(a,uint32(j+8))
z= *_i32(a,uint32(f)+28)
if z&33554431==0{c=d
goto c
}
A= *_i32(a,uint32(f)+20)
B= *_i32(a,uint32(A)+4)
C= *_i32(a,uint32(f)+8)
D=Fn11837(m,C,b+12,b+8,0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(b))=B
F= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=F
Fn13876(m,0,8726332,b)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
c=28089048
goto c
f:w= *_i32(a,uint32(l1)+8)
i=1
if uint32(i)<uint32(w&15-i){goto a
}
goto d
b:return 0
g:l=k
goto h
i:o= *_i32(a,uint32(c))
p=o+8
I=int32(*_u8(a,uint32(o)+17))
if I==0{e=p
goto e
}
g=p
goto j
}
func Fn13013(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,f,r,c,s,t,u,v,w,b,x,d,y,g,z,h int32
var A,B,C,D,i,E,j,F,G,k,l,H,I,J,n,o int32
var K,p,L,N,e int32
_,_=F,I
*_i32(a,uint32(l0))=l1
q= *_i32(a,uint32(l1)+4)
f=l0+q
r= *_i32(a,uint32(l1)+8)
c=l0+r
s=int32(*_u8(a,uint32(c)+8))
if s==7{goto e
}
Fn13006(m,c,f,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=0
f:x= *_i32(a,uint32(l1)+8)
d=l0+x
y=int32(*_u8(a,uint32(d)+9))
if y==0{goto b
}
g= *_i32(a,uint32(d))
z= *_i32(a,uint32(g))
h=z-1
*_i32(a,uint32(g))=h
if h!=0{goto b
}
A= *_i32(a,uint32(d))
Fn13802(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:C= *(*int32)(unsafe.Add(a,_consts[17]))
if C!=0{goto g
}
i=int32(*_u8(a,uint32(l1)+27))
if i!=18{goto h
}
if b!=0{goto i
}
F=27830836
G= *(*int32)(unsafe.Add(a,_consts[85]))
k=G-1
*(*int32)(unsafe.Add(a,_consts[85]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto j
}
k:H=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if H==1{p=l
goto c
}
e=l
d:return e
e:t= *_i32(a,uint32(c))
u=Fn13005(m,t,f,l0)
a=m.M
v=m.ExcPending
if v==0{b=u
goto f
}
a:return 0
g:D= *_i32(a,uint32(l0))
return D
c:L=Fn12112(m,l0,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=L
goto d
l:if b==0{goto m
}
I=27830836
J= *(*int32)(unsafe.Add(a,_consts[85]))
n=J-1
*(*int32)(unsafe.Add(a,_consts[85]))=n
o= *_i32(a,uint32(l1)+36)
if n==0{goto n
}
o:K=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if K!=1{e=o
goto d
}
p=o
goto c
h:if i==34{goto l
}
E= *_i32(a,uint32(l1)+12)
if b!=0{goto p
}
j=2
q: *_i32(a,uint32(l0+E)+8)=j
return l1+28
p:j=3
goto q
i:return l1+56
j: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
m:return l1+56
n: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
}
func Fn13019(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,f,g,d,r,s,t,c,h,u,v,w,b,x,y,i int32
var z,j,A,B,k,l,C,D,E,n,o,F,p,G,H,e int32
_,_=A,D
*_i32(a,uint32(l0))=l1
q= *_i32(a,uint32(l1)+4)
f=l0+q
g= *_i32(a,uint32(l1)+8)
d=l0+g
r=int32(*_u8(a,uint32(d)+8))
switch r{case 0:goto f
default:c=d
case 10:goto g
}
a:h=int32(*_u8(a,uint32(f)+8))
u=int32(*_u8(a,uint32(c)+8))
if h!=u{b=0
goto b
}
if uint32(h)<4{b=1
goto b
}
v=Fn13691(m,f,c)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
b=v
b:x= *(*int32)(unsafe.Add(a,_consts[17]))
if x!=0{goto h
}
i=int32(*_u8(a,uint32(l1)+27))
if i!=18{goto i
}
if b!=0{goto j
}
A=27830836
B= *(*int32)(unsafe.Add(a,_consts[85]))
k=B-1
*(*int32)(unsafe.Add(a,_consts[85]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto k
}
l:C=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if C==1{p=l
goto d
}
e=l
e:return e
g:t= *_i32(a,uint32(d))
c=t+8
goto a
f:Fn12090(m,g,l0)
a=m.M
s=m.ExcPending
if s==0{c=28089048
goto a
}
c:return 0
h:y= *_i32(a,uint32(l0))
return y
d:G=Fn12112(m,l0,p)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
e=G
goto e
m:if b==0{goto n
}
D=27830836
E= *(*int32)(unsafe.Add(a,_consts[85]))
n=E-1
*(*int32)(unsafe.Add(a,_consts[85]))=n
o= *_i32(a,uint32(l1)+36)
if n==0{goto o
}
p:F=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if F!=1{e=o
goto e
}
p=o
goto d
i:if i==34{goto m
}
z= *_i32(a,uint32(l1)+12)
if b!=0{goto q
}
j=2
r: *_i32(a,uint32(l0+z)+8)=j
return l1+28
q:j=3
goto r
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
n:return l1+56
o: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
}
func Fn13154(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,C,f,l,n,o,D,i,E,c,F,G,p,H,q,I int32
var r,s,g,J,t,j,d,u,v,w,K,k,x,L,h,N int32
var y,O,z,P,A,Q,R,S,T,U,B int32
var e,V,W,X int64
b= *_i32(a,uint32(l1)+8)
C= *_i32(a,uint32(l1)+4)
f=l0+C
l=int32(*_u8(a,uint32(f)+8))
if l!=7{goto f
}
i=f
g:E=int32(*_u8(a,uint32(b)+8))
if E!=4{goto h
}
e= *_i64(a,uint32(b))
c= *_i32(a,uint32(i))
F=int32(*_u8(a,uint32(c)+8))
if F&4!=0{goto i
}
q= *_i32(a,uint32(c)+16)
I= *_i32(a,uint32(c)+12)
r= *_i32(a,uint32(q+(I|base.I32_wrap_i64(e))<<2))
if r!= -1{goto j
}
k:j=0
l:if j==0{goto a
}
d=j
m:u= *_i32(a,uint32(d)+8)
if u&65280==0{h=d
goto d
}
if u&255==10{goto n
}
k=d
o:x= *_i32(a,uint32(k))
L= *_i32(a,uint32(x))
*_i32(a,uint32(x))=L+1
h=k
d:X= *_i64(a,uint32(h))
N= *_i32(a,uint32(l1)+12)
y=l0+N
O= *_i32(a,uint32(h)+8)
*_i32(a,uint32(y)+8)=O
*_i64(a,uint32(y))=X
B=l1
p:return B+28
b:U= *_i32(a,uint32(l0))
B=U
goto p
a:S= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+S)+8)=1
*_i32(a,uint32(l0))=l1
Fn12073(m,e)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
goto b
h: *_i32(a,uint32(l0))=l1
Fn12572(m,i,b,1,l1,l0)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
goto b
e: *_i32(a,uint32(l0))=l1
P= *_i32(a,uint32(b)+12)
if P==1{goto q
}
A=0
r:Fn12576(m,z,b+A,l1,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
goto b
f:if l!=10{z=f
goto e
}
n= *_i32(a,uint32(f))
o=n+8
D=int32(*_u8(a,uint32(n)+16))
if D!=7{z=o
goto e
}
i=o
goto g
i:V=int64(*_u32(a,uint32(c)+20))
if uint64(V)<=uint64(e){goto a
}
G= *_i32(a,uint32(c)+16)
p=G+base.I32_wrap_i64(e)<<4
H=int32(*_u8(a,uint32(p)+8))
if H!=0{d=p
goto m
}
goto a
j:s=r
s:g=s+q
W= *_i64(a,uint32(g)+16)
if W!=e{goto t
}
J= *_i32(a,uint32(g)+24)
if J==0{j=g
goto l
}
t:t= *_i32(a,uint32(g)+12)
if t!= -1{s=t
goto s
}
goto k
n:v= *_i32(a,uint32(d))
w=v+8
K=int32(*_u8(a,uint32(v)+17))
if K==0{h=w
goto d
}
k=w
goto o
q:A=16
goto r
c:return 0
}
func Fn13214(m*base.Module,l0 int32){a:=m.M
var e,o,h,p,b,q,r,s,t,u,v,w,i,f,d,x int32
var y,j,g,c,z,k,A,l,n,B,C int32
_=B
e= *(*int32)(unsafe.Add(a,_consts[88]))
if e!=0{goto c
}
b= *(*int32)(unsafe.Add(a,_consts[91]))
q= *(*int32)(unsafe.Add(a,_consts[92]))
if b!=q{goto d
}
if uint32(b)<1073741824{goto a
}
r=int32(*(*uint8)(unsafe.Add(a,_consts[93])))
if r&1!=0{goto a
}
Fn13870(m,2,9825061,0)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
t=1
*(*uint8)(unsafe.Add(a,_consts[93]))=uint8(t)
u=257
*(*uint16)(unsafe.Add(a,_consts[94]))=uint16(u)
v= *(*int32)(unsafe.Add(a,_consts[92]))
j=v
f:g= *(*int32)(unsafe.Add(a,_consts[91]))
if g==j{goto g
}
*(*int32)(unsafe.Add(a,_consts[91]))=g+1
c=g
b:z= *(*int32)(unsafe.Add(a,_consts[89]))
k=2
*_i32(a,uint32(z+c<<(uint(k)%32)))=l0|k
A= *_i32(a,uint32(l0)+4)
l=524288
if uint32(l)<=uint32(c){goto h
}
n=c
i: *_i32(a,uint32(l0)+4)=A&1023|n<<10
B=28093232
C= *(*int32)(unsafe.Add(a,_consts[90]))
*(*int32)(unsafe.Add(a,_consts[90]))=C+1
g:return
c:o= *(*int32)(unsafe.Add(a,_consts[89]))
h=2
p= *_i32(a,uint32(o+e<<(uint(h)%32)))
*(*int32)(unsafe.Add(a,_consts[88]))=int32(uint32(p)>>(uint(h)%32))
c=e
goto b
d: *(*int32)(unsafe.Add(a,_consts[91]))=b+1
c=b
goto b
a:w= *(*int32)(unsafe.Add(a,_consts[89]))
i=131072
if uint32(b)<uint32(i){goto j
}
f=b+i
k:if 1073741824<=uint32(f){goto l
}
d=f
m:x=Fn11469(m,w,d<<2)
a=m.M
y=m.ExcPending
if y==0{*(*int32)(unsafe.Add(a,_consts[92]))=d
*(*int32)(unsafe.Add(a,_consts[89]))=x
j=d
goto f
}
e:return
j:f=b<<1
goto k
l:d=1073741824
goto m
h:n=c&524287|l
goto i
}
func Fn13215(m*base.Module)int32{a:=m.M
var j,d,k,l,n,c,o,b,f,p,q,r,s,g,t,u int32
var v,h,w,x,y,i,z,A,B int32
var e int64
j=m.G0
d=j-16
m.G0=d
k= *(*int32)(unsafe.Add(a,_consts[95]))
l=Fn11547(m,d,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto c
}
Fn13872(m,1,8681283,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn13872(m,1,8681250,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
c:c= *_i32(a,uint32(d))
*_i32(a,uint32(c)+168)=27831260
*_i32(a,uint32(c)+120)=48
*(*int32)(unsafe.Add(a,_consts[96]))=c
o=m.G0
b=o-32
m.G0=b
f=c+52
p= *(*int32)(unsafe.Add(a,_consts[95]))
q= *(*int32)(unsafe.Add(a,_consts[97]))
r=Fn13185(m,f,p,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!= -1{goto e
}
i= -1
f:m.G0=b+32
if i== -1{goto d
}
m.G0=d+16
return c
g: *(*int32)(unsafe.Add(a,_consts[98]))=0
Fn13860(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(c)+112)=f
g= *(*int32)(unsafe.Add(a,_consts[98]))
if g!=0{goto h
}
i: *(*int32)(unsafe.Add(a,_consts[98]))=c
u= *(*int32)(unsafe.Add(a,_consts[99]))
*_i32(a,uint32(c)+108)=u
e=0
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b)+24)=e
*_i32(a,uint32(b))=f
*_i32(a,uint32(b)+16)=1
Fn13187(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=int32(*_u8(a,uint32(b)+24))
if h&2!=0{goto g
}
*(*int32)(unsafe.Add(a,_consts[98]))=g
if h&1!=0{goto j
}
Fn13803(m,b+8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:i=0
goto f
h:t= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(g)+188)=t
goto i
j:w= *_i32(a,uint32(b)+8)
Fn11965(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn14035(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,g,h,B,p,q,r,C,i,b,D,E,j,F,G,H int32
var I,J,s,t,u,K,k,c,L,N,v,O,l,P,Q,R int32
var d,n,w,S,x,T,e,U,y,V,o,W,z,X,Y,f int32
A=m.G0
g=A-144
m.G0=g
h= -1
if l0<0{goto j
}
B= *(*int32)(unsafe.Add(a,_consts[100]))
if B<=l0{goto k
}
p= *(*int32)(unsafe.Add(a,_consts[101]))
if p==0{goto l
}
q=p+l0*20
r= *_i32(a,uint32(q))
if 0<=r{i=r
goto f
}
C=int32(*_u8(a,uint32(q)+8))
if C!=1{i=l0
goto f
}
*(*int32)(unsafe.Add(a,_consts[102]))=8
i= -1
f:b=i
b:if b<0{f=h
goto a
}
D= *(*int32)(unsafe.Add(a,_consts[103]))
if b<D{goto m
}
n:if 2<uint32(b){goto c
}
G=Fn14066(m,b,g)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
if G!=0{goto c
}
I= *_i32(a,uint32(g)+24)
if I&61440!=49152{goto c
}
if b<0{goto o
}
J= *(*int32)(unsafe.Add(a,_consts[100]))
if J<=b{goto p
}
s= *(*int32)(unsafe.Add(a,_consts[101]))
if s==0{goto q
}
t=s+b*20
u= *_i32(a,uint32(t))
if 0<=u{k=u
goto g
}
K=int32(*_u8(a,uint32(t)+8))
if K!=1{k=b
goto g
}
*(*int32)(unsafe.Add(a,_consts[102]))=8
k= -1
g:c=k
e:if c<0{f=h
goto a
}
L= *(*int32)(unsafe.Add(a,_consts[103]))
if L<=c{goto h
}
N= *(*int32)(unsafe.Add(a,_consts[104]))
v=N+c*12
O=int32(*_u8(a,uint32(v)))
if O!=1{goto h
}
l=0
P=Fn14036(m,v,c,l1,l2,l,l,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto d
}
f=P
a:m.G0=g+144
return f
j:b=l0
goto b
k:b=l0
goto b
l:b=l0
goto b
r:W=int32(*_u8(a,uint32(j)+2))
if W==1{goto s
}
z=0
X=Fn14036(m,j,b,l1,l2,l3,z,z)
a=m.M
Y=m.ExcPending
if Y!=0{goto d
}
f=X
goto a
m:E= *(*int32)(unsafe.Add(a,_consts[104]))
j=E+b*12
F=int32(*_u8(a,uint32(j)))
if F!=0{goto r
}
goto n
c:T=m.G0
e=T-16
m.G0=e
if l3!=0{goto t
}
*_i32(a,uint32(e)+12)=l2
*_i32(a,uint32(e)+8)=l1
U=m.Wasi_snapshot_preview1.Sock_send(m,b,e+8,int32(1),int32(0),e+4)
a=m.M
y=U&65535
if y!=0{goto u
}
V= *_i32(a,uint32(e)+4)
o=V
i:m.G0=e+16
f=o
goto a
d:return 0
o:c=b
goto e
p:c=b
goto e
q:c=b
goto e
h:R=m.G0
d=R-16
m.G0=d
*_i32(a,uint32(d)+12)=l2
*_i32(a,uint32(d)+8)=l1
n=Fn37750(m,c,d+8,1,d+4)
a=m.M
if n!=0{goto v
}
S= *_i32(a,uint32(d)+4)
x=S
w:m.G0=d+16
f=x
goto a
v:if n==76{goto x
}
w=n
y: *(*int32)(unsafe.Add(a,_consts[102]))=w
x= -1
goto w
x:w=8
goto y
t: *(*int32)(unsafe.Add(a,_consts[102]))=58
o= -1
goto i
u: *(*int32)(unsafe.Add(a,_consts[102]))=y
o= -1
goto i
s: *(*int32)(unsafe.Add(a,_consts[102]))=57
f=h
goto a
}
func Fn14101(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,b,j,k,f,l,y,z,n,g,A,B,h,C,d,D int32
var E,e,F,c,o,p,G,q,H,r,i int32
var s,I,t,J,K,u,v,w,L,N int64
_=D
x=m.G0
b=x-8208
m.G0=b
j=int32(*_u8(a,uint32(l0)))
if j!=47{goto d
}
h=l0
e:C=m.G0
d=C-16
m.G0=d
*_i64(a,uint32(d)+8)=0
s=1000000000
D=Fn37745(m,0,s,d+8)
a=m.M
I= *_i64(a,uint32(d)+8)
t=base.I64_div_u_s(I,s)
m.G0=d+16
E=Fn37997(m,h)
a=m.M
if l1!=0{goto f
}
u=t
v=t
g:e=m.Gophper.Path_times(m,h,E,v,u)
a=m.M
if e==0{i=e
goto b
}
if e==44{goto h
}
*(*int32)(unsafe.Add(a,_consts[102]))=e
a:i= -1
b:m.G0=b+8208
return i
d:if j==0{goto i
}
k=b+4112
f= *(*int32)(unsafe.Add(a,_consts[105]))
if k==0{goto j
}
y=Fn37997(m,f)
a=m.M
if 4096<uint32(y+1){goto k
}
z=Fn37991(m,k,f)
a=m.M
n=z
l:g=n
c:if g==0{goto a
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=b+4112
A=Fn37958(m,b+16,4096,8609615,b)
a=m.M
B=m.ExcPending
if B!=0{goto m
}
if 4096<=uint32(A){goto n
}
h=b+16
goto e
i: *(*int32)(unsafe.Add(a,_consts[102]))=44
goto a
j:l=Fn37993(m,f)
a=m.M
if l!=0{n=l
goto l
}
*(*int32)(unsafe.Add(a,_consts[102]))=48
g=0
goto c
k: *(*int32)(unsafe.Add(a,_consts[102]))=68
g=0
goto c
m:return 0
n: *(*int32)(unsafe.Add(a,_consts[102]))=37
goto a
f:J= *_i64(a,uint32(l1)+8)
K= *_i64(a,uint32(l1))
u=J
v=K
goto g
h:F=m.G0
c=F-48
m.G0=c
o=Fn14097(m,l0,c+44,28254700,28254704,1)
a=m.M
p= -1
if o==p{goto o
}
G= *(*int32)(unsafe.Add(a,_consts[106]))
if l1!=0{goto p
}
q=0
q:H=Fn37759(m,o,G,q)
a=m.M
r=H
r:m.G0=c+48
i=r
goto b
o: *(*int32)(unsafe.Add(a,_consts[102]))=44
r=p
goto r
p:w=0
*_i64(a,uint32(c)+16)=w
*_i64(a,uint32(c)+32)=w
L= *_i64(a,uint32(l1))
*_i64(a,uint32(c)+8)=L
N= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(c)+24)=N
q=c+8
goto q
}
func Fn14296(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,F,l,G,c,n,e,f,H,o,p,g,q,I,J,r int32
var s,K,t,L,N,u,h,O,P,v,i,w,x,y,j,Q int32
var b,R,z,d,A,S,T,B,U,V,W,X,Y,C,Z,aa int32
var k,D,ab,ac int32
m.Gophper.Fn_request(m,int32(1))
a=m.M
E=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if E!=0{goto b
}
F=1
*(*uint8)(unsafe.Add(a,_consts[107]))=uint8(F)
l= *(*int32)(unsafe.Add(a,_consts[108]))
if l!=0{goto c
}
d:x= *(*int32)(unsafe.Add(a,_consts[109]))
if x!=0{goto e
}
f:ab=int32(*(*uint8)(unsafe.Add(a,_consts[110])))
if ab==0{goto b
}
Fn37793(m,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:return 0
c:G= *(*int32)(unsafe.Add(a,_consts[111]))
c=G
n=l
e=0
g:f=e<<5
H= *_i32(a,uint32(c+f)+12)
if H!=0{goto h
}
v=c
i=n
i:w=e+1
if uint32(w)<uint32(i){c=v
n=i
e=w
goto g
}
goto d
h:o=0
p=c
g=o
q=o
j:I= *(*int32)(unsafe.Add(a,_consts[81]))
J= *_i32(a,uint32(p+f)+20)
r=J+g
s= *_i32(a,uint32(r+4))
K=Fn37997(m,s)
a=m.M
t=Fn13250(m,I,s,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if t!=0{goto k
}
l:u=q+1
h= *(*int32)(unsafe.Add(a,_consts[111]))
O= *_i32(a,uint32(h+f)+12)
if uint32(u)<uint32(O){p=h
g=g+40
q=u
goto j
}
P= *(*int32)(unsafe.Add(a,_consts[108]))
v=h
i=P
goto i
a:return 0
k:Fn14304(m,t,r)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto l
e:y=x
j=0
m:Q= *(*int32)(unsafe.Add(a,_consts[112]))
b=Q+j*176
R= *_i32(a,uint32(b)+40)
if R!=0{goto n
}
k=y
o:D=j+1
if uint32(D)<uint32(k){y=k
j=D
goto m
}
goto f
n:z=0
d=z
A=z
p:S= *_i32(a,uint32(b)+68)
T= *_i32(a,uint32(b)+60)
B= *_i32(a,uint32(T+d+4))
U=Fn37997(m,B)
a=m.M
V=Fn13250(m,S+48,B,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+60)
Fn14304(m,V,X+d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
C=A+1
Z= *_i32(a,uint32(b)+40)
if uint32(C)<uint32(Z){d=d+40
A=C
goto p
}
aa= *(*int32)(unsafe.Add(a,_consts[109]))
k=aa
goto o
}
func Fn14327(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,N,O,P,b,c,u,Q,R,v,S,w,T,x,y,g int32
var U,z,l,n,o,V,W,A,X,Y,Z,aa,e,ab,p,B int32
var ac,C,d,D,ad,ae,h,E,af,q,F,ag,ah,ai,G,H int32
var aj,i,I,ak,J,r,s,al,am,j,an,ao,ap,K,aq,ar int32
var as,at,L,f int32
var k,au,av int64
_=ar
t=0
N=m.G0
O=m.G4
if N-O<65536{goto i
}
P=m.G0
b=P-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[113]))
if c!=0{goto j
}
o=t
k:if l1==0{goto l
}
A=1
if o^A|base.B2i32(l1==A)!=0{goto e
}
m:X=Fn13591(m,l0,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
f=X
c:m.G0=b+16
return f
i:base.Wasm_trap_unreachable()
for{}
j:k=int64(*_u32(a,uint32(l0)+8))
u=0
Q=int32(*_u8(a,uint32(c)+8))
if Q&4!=0{goto n
}
w= *_i32(a,uint32(c)+16)
T= *_i32(a,uint32(c)+12)
x= *_i32(a,uint32(w+(T|base.I32_wrap_i64(k))<<2))
if x== -1{l=u
goto d
}
y=x
o:g=y+w
av= *_i64(a,uint32(g)+16)
if av!=k{goto f
}
U= *_i32(a,uint32(g)+24)
if U!=0{goto f
}
n=g
g:o=base.B2i32(n!=0)
goto k
d:n=l
goto g
n:au=int64(*_u32(a,uint32(c)+20))
if uint64(k)<uint64(au){goto p
}
q:n=0
goto g
p:R= *_i32(a,uint32(c)+16)
v=R+base.I32_wrap_i64(k)<<4
S=int32(*_u8(a,uint32(v)+8))
if S!=0{l=v
goto d
}
goto q
r:l=u
goto d
f:z= *_i32(a,uint32(g)+12)
if z!= -1{y=z
goto o
}
goto r
e:Z=Fn13540(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
e=Fn13279(m,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if o==0{f=e
goto c
}
p= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(p)+124)
if B==0{f=e
goto c
}
ac= *_i32(a,uint32(p)+120)
C=B
d=ac
D=t
s:ad=int32(*_u8(a,uint32(p)+112))
if ad&4!=0{goto t
}
ae= *_i32(a,uint32(d)+24)
h=ae
E=d+32
u:af=int32(*_u8(a,uint32(d)+8))
if af==0{goto b
}
q= *_i32(a,uint32(d))
F= *_i32(a,uint32(q)+36)
if F==0{goto b
}
ag=int32(*_u8(a,uint32(q)+4))
if ag&1==0{goto b
}
ah= *_i32(a,uint32(F))
if ah==0{goto b
}
ai= *_i32(a,uint32(q)+20)
G=0
H= *(*int32)(unsafe.Add(a,_consts[109]))
if H==G{r=G
goto h
}
aj= *(*int32)(unsafe.Add(a,_consts[112]))
i=aj
I=H
v:ak= *_i32(a,uint32(i+68))
if ak==ai{r=i
goto h
}
J=I-1
if J!=0{i=i+176
I=J
goto v
}
r=0
h:if r==0{goto b
}
s=0
*_i32(a,uint32(b)+8)=s
al= *_i32(a,uint32(l0)+20)
am= *_i32(a,uint32(al)+20)
j=m.T0[am].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,h,s,s,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[17]))
if ao!=0{f=e
goto c
}
ap=int32(*_u8(a,uint32(j)+9))
if ap!=0{goto w
}
x:ar=Fn13286(m,e,h,j)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if j!=b{goto b
}
Fn13803(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:L=C-1
if L!=0{C=L
d=E
D=h
goto s
}
f=e
goto c
l:V= *_i32(a,uint32(l0)+16)
W= *_i32(a,uint32(V)+268)
if W!=0{goto m
}
goto e
a:return 0
t:h=D
E=d+16
goto u
w:K= *_i32(a,uint32(j))
aq= *_i32(a,uint32(K))
*_i32(a,uint32(K))=aq+1
goto x
}
func Fn14646(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,aO,aP,h,aQ,z,A,i,B,aR,C,D,E,aS,aT,aU int32
var aV,j,F,k,G,aW,H,I,aX,l,aY,b,J,K,aZ,a0 int32
var a1,L,N,O,P,n,Q,a2,o,a3,a4,R,S,a5,a6,T int32
var U,c,V,W,a7,a8,a9,X,Y,Z,aa,p,ab,ba,q,bb int32
var bc,ac,ad,bd,be,ae,af,d,ag,ah,bf,bg,bh,ai,aj,ak int32
var al,r,am,bi,s,bj,bk,an,ao,bl,bm,ap,aq,e,ar,as int32
var bn,bo,bp,at,au,av,aw,t,ax,bq,u,br,bs,ay,az,bt int32
var bu,aA,aB,f,aC,aD,bv,bw,bx,aE,aF,aG,aH,v,aI,by int32
var w,bz,bA,aJ,aK,bB,bC,aL,aM,x,aN,bD,y,bE int32
g= *_i32(a,uint32(l1)+28)
if g==0{goto d
}
aO=int32(*_u8(a,uint32(g)+18))
if aO&1==0{goto d
}
Fn14647(m,l0,l1,l2)
a=m.M
aP=m.ExcPending
if aP!=0{goto c
}
return
d:if l2!=0{goto h
}
i:Fn14611(m,l0,l1,l2,598)
a=m.M
aQ=m.ExcPending
if aQ==0{return
}
c:return
j:z=int32(*_u8(a,uint32(h)))
if z!=0{goto k
}
l=g
l:if l==0{goto e
}
aY= *_i32(a,uint32(l))
if aY==19{goto a
}
e:b= *_i32(a,uint32(l2)+24)
if b==0{goto b
}
J=8505263
K=int32(*_i8(a,uint32(b)))
aZ=Fn14713(m,K)
a=m.M
a0=int32(*(*int8)(unsafe.Add(a,_consts[114])))
a1=Fn14713(m,a0)
a=m.M
if aZ==a1{goto m
}
R=b
S=J
n:a5=int32(*_i8(a,uint32(R)))
a6=int32(*_i8(a,uint32(S)))
if a6<a5{goto o
}
T= -1
p:U=T
q:if U==0{goto a
}
c= *_i32(a,uint32(l2)+24)
if c==0{goto b
}
V=8504015
W=int32(*_i8(a,uint32(c)))
a7=Fn14713(m,W)
a=m.M
a8=int32(*(*int8)(unsafe.Add(a,_consts[115])))
a9=Fn14713(m,a8)
a=m.M
if a7==a9{goto r
}
ac=c
ad=V
s:bd=int32(*_i8(a,uint32(ac)))
be=int32(*_i8(a,uint32(ad)))
if be<bd{goto t
}
ae= -1
u:af=ae
v:if af==0{goto a
}
d= *_i32(a,uint32(l2)+24)
if d==0{goto b
}
ag=8657867
ah=int32(*_i8(a,uint32(d)))
bf=Fn14713(m,ah)
a=m.M
bg=int32(*(*int8)(unsafe.Add(a,_consts[116])))
bh=Fn14713(m,bg)
a=m.M
if bf==bh{goto w
}
an=d
ao=ag
x:bl=int32(*_i8(a,uint32(an)))
bm=int32(*_i8(a,uint32(ao)))
if bm<bl{goto y
}
ap= -1
z:aq=ap
A:if aq==0{goto a
}
e= *_i32(a,uint32(l2)+24)
if e==0{goto b
}
ar=8410221
as=int32(*_i8(a,uint32(e)))
bn=Fn14713(m,as)
a=m.M
bo=int32(*(*int8)(unsafe.Add(a,_consts[117])))
bp=Fn14713(m,bo)
a=m.M
if bn==bp{goto B
}
ay=e
az=ar
C:bt=int32(*_i8(a,uint32(ay)))
bu=int32(*_i8(a,uint32(az)))
if bu<bt{goto D
}
aA= -1
E:aB=aA
F:if aB==0{goto a
}
f= *_i32(a,uint32(l2)+24)
if f==0{goto b
}
aC=8683658
aD=int32(*_i8(a,uint32(f)))
bv=Fn14713(m,aD)
a=m.M
bw=int32(*(*int8)(unsafe.Add(a,_consts[118])))
bx=Fn14713(m,bw)
a=m.M
if bv==bx{goto G
}
aJ=f
aK=aC
H:bB=int32(*_i8(a,uint32(aJ)))
bC=int32(*_i8(a,uint32(aK)))
if bC<bB{goto I
}
aL= -1
J:aM=aL
K:if aM!=0{goto b
}
x=0
if l1==x{y=x
goto f
}
aN= *_i32(a,uint32(l1)+28)
if aN==0{y=x
goto f
}
bD= *_i32(a,uint32(aN)+16)
y=base.B2i32(bD&640!=0)
f:if y!=0{goto a
}
b:Fn14611(m,l0,l1,l2,555)
a=m.M
bE=m.ExcPending
if bE!=0{goto c
}
a:return
h:h= *_i32(a,uint32(l2)+24)
if h!=0{goto j
}
goto i
k:A=z
i=h+1
L:B=base.I32_extend8_s(A)
if uint32(B)<=127{goto M
}
C=0
N:if C==0{goto O
}
E= *_i32(a,uint32(l0)+68)
aS= *_i32(a,uint32(E)+28)
if aS!=0{goto P
}
Q:aV= *_i32(a,uint32(l0)+256)
if aV==0{goto g
}
R:j= *_i32(a,uint32(l2)+24)
F=int32(*_u8(a,uint32(j)))
if F!=0{goto S
}
T: *_i32(a,uint32(l2)+24)=j
g:if l1==0{goto e
}
aX= *_i32(a,uint32(l1)+28)
l=aX
goto l
M:aR= *_i32(a,uint32(B<<2)+uint32(_consts[119]))
C=int32(uint32(aR)>>6)&1
goto N
O:D=int32(*_u8(a,uint32(i)))
if D!=0{A=D
i=i+1
goto L
}
goto g
P:Fn14611(m,l0,l1,l2,550)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
aU= *_i32(a,uint32(E)+28)
if aU!=0{goto R
}
goto Q
S:k=j
G=F
U:aW=Fn14713(m,base.I32_extend8_s(G))
a=m.M
*_u8(a,uint32(k))=uint8(aW)
H=k+1
I=int32(*_u8(a,uint32(H)))
if I!=0{k=H
G=I
goto U
}
goto T
m:L=b
N=J
O=K
V:if O&255==0{goto W
}
P=1
n=L+P
Q=int32(*_i8(a,uint32(n)))
a2=Fn14713(m,Q)
a=m.M
o=N+P
a3=int32(*_i8(a,uint32(o)))
a4=Fn14713(m,a3)
a=m.M
if a2==a4{L=n
N=o
O=Q
goto V
}
R=n
S=o
goto n
W:U=0
goto q
o:T=1
goto p
r:X=c
Y=V
Z=W
X:if Z&255==0{goto Y
}
aa=1
p=X+aa
ab=int32(*_i8(a,uint32(p)))
ba=Fn14713(m,ab)
a=m.M
q=Y+aa
bb=int32(*_i8(a,uint32(q)))
bc=Fn14713(m,bb)
a=m.M
if ba==bc{X=p
Y=q
Z=ab
goto X
}
ac=p
ad=q
goto s
Y:af=0
goto v
t:ae=1
goto u
w:ai=d
aj=ag
ak=ah
Z:if ak&255==0{goto aa
}
al=1
r=ai+al
am=int32(*_i8(a,uint32(r)))
bi=Fn14713(m,am)
a=m.M
s=aj+al
bj=int32(*_i8(a,uint32(s)))
bk=Fn14713(m,bj)
a=m.M
if bi==bk{ai=r
aj=s
ak=am
goto Z
}
an=r
ao=s
goto x
aa:aq=0
goto A
y:ap=1
goto z
B:at=e
au=ar
av=as
ab:if av&255==0{goto ac
}
aw=1
t=at+aw
ax=int32(*_i8(a,uint32(t)))
bq=Fn14713(m,ax)
a=m.M
u=au+aw
br=int32(*_i8(a,uint32(u)))
bs=Fn14713(m,br)
a=m.M
if bq==bs{at=t
au=u
av=ax
goto ab
}
ay=t
az=u
goto C
ac:aB=0
goto F
D:aA=1
goto E
G:aE=f
aF=aC
aG=aD
ad:if aG&255==0{goto ae
}
aH=1
v=aE+aH
aI=int32(*_i8(a,uint32(v)))
by=Fn14713(m,aI)
a=m.M
w=aF+aH
bz=int32(*_i8(a,uint32(w)))
bA=Fn14713(m,bz)
a=m.M
if by==bA{aE=v
aF=w
aG=aI
goto ad
}
aJ=v
aK=w
goto H
ae:aM=0
goto K
I:aL=1
goto J
}
func Fn14685(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,z,A,g,c,q,B,C,l,r,D,e,h,s,E,F int32
var G,n,i,o,t,H,j,k,I,p,J,f,b,K,L,N int32
var O,P,Q,R,S,u,d,v,T,U,V,W,X,Y,Z,aa int32
var ab,w,ac,x int32
var ad int64
y=m.G0
z=m.G4
if y-z<65536{goto h
}
A=m.G0
g=A-48
m.G0=g
if l1!=0{goto i
}
j:m.G0=g+48
return
h:base.Wasm_trap_unreachable()
for{}
i:c=l1
k:q= *_i32(a,uint32(c)+28)
if q==0{goto d
}
B= *_i32(a,uint32(q))
if B!=15{goto d
}
C= *_i32(a,uint32(c)+60)
if C==0{goto d
}
l= *_i32(a,uint32(c)+12)
if l==0{goto l
}
r=1
D= *_i32(a,uint32(l)+8)
if D!=0{j=l
k=r
goto c
}
e=l
h=r
m:s= *_i32(a,uint32(e)+28)
if s==0{j=e
k=h
goto c
}
E= *_i32(a,uint32(s))
if E!=15{j=e
k=h
goto c
}
F= *_i32(a,uint32(c)+60)
if F==0{j=e
k=h
goto c
}
ad= *_i64(a,uint32(e)+12)
*_i64(a,uint32(c)+12)=ad
*_i32(a,uint32(e)+12)=0
Fn14716(m,l0,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=h+1
i= *_i32(a,uint32(c)+12)
if i==0{p=n
goto e
}
o=i
n: *_i32(a,uint32(o))=c
t= *_i32(a,uint32(o)+8)
if t!=0{o=t
goto n
}
H= *_i32(a,uint32(i)+8)
if H==0{e=i
h=n
goto m
}
j=i
k=n
c:Fn14685(m,l0,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
p=k
e: *_i32(a,uint32(g))=p<<1
Fn14450(m,g+16,32,8780051,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=30
b=27832384
o:K= *_i32(a,uint32(b-96))
if K==f{goto p
}
L= *_i32(a,uint32(b+-64))
if L==f{goto q
}
N= *_i32(a,uint32(b-32))
if N==f{goto r
}
O= *_i32(a,uint32(b))
if O==f{u=b
goto f
}
P= *_i32(a,uint32(b+32))
if P==f{goto s
}
Q= *_i32(a,uint32(b- -64))
if Q==f{goto t
}
R= *_i32(a,uint32(b+96))
if R==f{goto u
}
S= *_i32(a,uint32(b+128))
if S==f{goto v
}
if uint32(b+160)<27837152{b=b+256
goto o
}
d=0
b:v= *_i32(a,uint32(l0)+uint32(_consts[120]))
T= *_i32(a,uint32(c)+32)
U= *_i32(a,uint32(v))
V= *_i32(a,uint32(U)+8)
m.T0[V].(func(*base.Module,int32,int32))(m,v,T)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0)+uint32(_consts[120]))
Y= *_i32(a,uint32(d)+4)
Z=Fn14437(m,X,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(c)+28)=d
*_i32(a,uint32(c)+32)=Z
Fn14676(m,l0,c,g+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
g:x= *_i32(a,uint32(c)+8)
if x!=0{c=x
goto k
}
goto j
d:w= *_i32(a,uint32(c)+12)
if w==0{goto g
}
Fn14685(m,l0,w)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto g
l:p=1
goto e
a:return
f:d=u
goto b
p:u=b-96
goto f
q:d=b+ -64
goto b
r:d=b-32
goto b
s:d=b+32
goto b
t:d=b- -64
goto b
u:d=b+96
goto b
v:d=b+128
goto b
}
func Fn15405(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,u,E,n,F,G,H,I,v,J,d,K,w,e,L,x int32
var f,o,p,q,y,N,z,g,O,A,i,r,s,t,B,P int32
var C,h,Q,D,c,R,S,T,U,j,V,W,k,b int32
l=1
if l2==0{b=l
goto a
}
u=0
*_i32(a,uint32(l2))=u
if l0==u{b=l
goto a
}
E= *_i32(a,uint32(l0)+4)
if E==18{b=l
goto a
}
n= *_i32(a,uint32(l0)+32)
if l1==0{goto b
}
if n==0{goto b
}
F=int32(*_u8(a,uint32(l1)))
if F!=120{goto b
}
G=int32(*_u8(a,uint32(l1)+1))
if G!=109{goto b
}
H=int32(*_u8(a,uint32(l1)+2))
if H!=108{goto b
}
I=int32(*_u8(a,uint32(l1)+3))
if I!=0{goto b
}
v=Fn15412(m,n)
a=m.M
J=m.ExcPending
if J!=0{goto g
}
if v!=0{k=v
goto c
}
return-1
a:return b
h:b=0
goto a
c: *_i32(a,uint32(l2))=k
goto h
b:d=l0
i:K= *_i32(a,uint32(d)+4)
if K!=1{goto j
}
e=d
k:L= *_i32(a,uint32(e)+4)
if L==1{goto l
}
m:c=0
if l1==c{b=c
goto a
}
if n!=0{b=c
goto a
}
R=int32(*_u8(a,uint32(l1)))
if R!=120{b=c
goto a
}
S=int32(*_u8(a,uint32(l1)+1))
if S!=109{b=c
goto a
}
T=int32(*_u8(a,uint32(l1)+2))
if T!=108{b=c
goto a
}
U=int32(*_u8(a,uint32(l1)+3))
if U!=0{b=c
goto a
}
j=Fn15413(m)
a=m.M
V=m.ExcPending
if V!=0{goto g
}
if j==0{goto n
}
W= *_i32(a,uint32(d)+48)
*_i32(a,uint32(j))=W
*_i32(a,uint32(d)+48)=j
k=j
goto c
g:return 0
j:w= *_i32(a,uint32(d)+20)
if w!=0{d=w
goto i
}
goto h
l:x= *_i32(a,uint32(e)+48)
if x!=0{goto o
}
p:if l0==e{goto f
}
i= *_i32(a,uint32(e)+36)
if i==0{goto f
}
r= *_i32(a,uint32(i)+12)
if r==l1{goto q
}
if r==0{goto r
}
if l1==0{goto s
}
s=r
t=l1
t:B=int32(*_u8(a,uint32(s)))
P=int32(*_u8(a,uint32(t)))
if B!=P{goto u
}
C=1
if B!=0{s=s+C
t=t+C
goto t
}
h=1
d:if h==0{goto f
}
Q= *_i32(a,uint32(i)+8)
if Q!=0{k=i
goto c
}
f:D= *_i32(a,uint32(e)+20)
if D!=0{e=D
goto k
}
goto m
o:f=x
v:o= *_i32(a,uint32(f)+12)
if o==l1{goto w
}
if o==0{goto x
}
if l1==0{goto y
}
p=o
q=l1
z:y=int32(*_u8(a,uint32(p)))
N=int32(*_u8(a,uint32(q)))
if y!=N{goto A
}
z=1
if y!=0{p=p+z
q=q+z
goto z
}
g=1
e:if g!=0{goto B
}
C:A= *_i32(a,uint32(f))
if A!=0{f=A
goto v
}
goto p
w:g=1
goto e
x:g=0
goto e
y:g=0
goto e
A:g=0
goto e
B:O= *_i32(a,uint32(f)+8)
if O!=0{k=f
goto c
}
goto C
q:h=1
goto d
r:h=0
goto d
s:h=0
goto d
u:h=0
goto d
n:return-1
}
func Fn15782(m*base.Module,l0 int32){a:=m.M
var v,w,x,c,e,f,j,y,k,z,g,l,n,h,A,B int32
var o,C,D,p,E,i,F,q,r,s,b,G,H,d,I,J int32
var t,u int32
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
c=x-16
m.G0=c
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+4)
j=int32(*_u8(a,uint32(f)))
if j==94{goto e
}
g=j
l=f
f:if g&255==93{goto a
}
n=g
h=l
g:A= *_i32(a,uint32(l0)+12)
if A!=0{goto a
}
if n&255!=45{goto c
}
B= *_i32(a,uint32(l0)+8)
o=h+1
C= *_i32(a,uint32(l0))
if uint32(B)<=uint32(o-C){goto c
}
D=int32(*_u8(a,uint32(o)))
if D!=91{goto c
}
p=2
*_i32(a,uint32(l0)+16)=p
*_i32(a,uint32(l0)+4)=h+p
Fn15782(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(l0)+16)=e
i= *_i32(a,uint32(l0)+4)
F=int32(*_u8(a,uint32(i)))
if F==93{goto h
}
q=1450
*_i32(a,uint32(l0)+12)=q
r= *_i32(a,uint32(l0))
s=9038677
*_i32(a,uint32(c))=s
b=0
G=Fn15158(m,b,b,b,b,b,14,q,3,b,s,r,b,i-r,9740734,c)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if 0<=G{goto a
}
*_i32(a,uint32(l0)+12)=2
d=0
Fn15147(m,d,d,d,14,d)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
a:m.G0=c+16
return
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l0)+16)=base.B2i32(e==0)
*_i32(a,uint32(l0)+4)=f+1
Fn15784(m,l0)
a=m.M
y=m.ExcPending
if y==0{*_i32(a,uint32(l0)+16)=e
k= *_i32(a,uint32(l0)+4)
z=int32(*_u8(a,uint32(k)))
g=z
l=k
goto f
}
b:return
c:Fn15784(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
t= *_i32(a,uint32(l0)+4)
u=int32(*_u8(a,uint32(t)))
if u!=93{n=u
h=t
goto g
}
goto a
h: *_i32(a,uint32(l0)+4)=i+1
goto a
}
func Fn15850(m*base.Module,l0 int32){a:=m.M
var k,d,l,v,n,b,o,p,f,q,w,c,e,g,h,i int32
var r,x,s,t,u,j,y int32
k=0
if l0==k{goto a
}
d=k
e:l=l0+d
v=int32(*_u8(a,uint32(l)))
n=v-9
if 23<uint32(n){goto c
}
if int32(1)<<(uint(n)%32)&8388627==0{goto c
}
d=d+1
goto e
a:return
f:if d==0{goto g
}
c=l0
e=l
h:g=int32(*_u8(a,uint32(e)))
switch g{case 0:j=c
goto b
default:s=g
t=e
case 9,10,13,32:goto i
}
j: *_u8(a,uint32(c))=uint8(s)
u=1
c=c+u
e=t+u
goto h
c:goto f
b:y=0
*_u8(a,uint32(j))=uint8(y)
goto a
g:b=l0
d:o=int32(*_u8(a,uint32(b)))
switch o{case 0:goto a
default:case 9,10,13,32:goto k
}
b=b+1
goto d
k:p=o
f=b
l:switch p&255{case 0:j=b
goto b
default:case 9,10,13,32:goto m
}
b=f
goto d
m:q=f+1
w=int32(*_u8(a,uint32(q)))
p=w
f=q
goto l
i:h=g
i=e
n:switch h&255{case 0:j=c
goto b
default:s=h
t=i
goto j
case 9,10,13,32:}
r=i+1
x=int32(*_u8(a,uint32(r)))
h=x
i=r
goto n
}
func Fn16145(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,c,s,t,u,i,b,v,j,k,l,n,f,w int32
var x,g,y,d,z,A,B,C,e,D,E,F,G,H,o,h int32
var I int32
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
if l0==0{goto b
}
if l1==0{goto g
}
i= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(l0)+24)
if i<b{goto h
}
if b<=0{goto i
}
if 999999<uint32(b){goto j
}
j=1000000
k=1
l=int32(uint32(b+k)>>(uint(k)%32))
if uint32(j-l)<uint32(b){goto k
}
n=l+b
l:f=n
m:w= *_i32(a,uint32(l0)+28)
x= *(*int32)(unsafe.Add(a,_consts[121]))
g=m.T0[x].(func(*base.Module,int32,int32)int32)(m,w,f<<2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if g!=0{goto n
}
*_i32(a,uint32(l0)+8)=15
d= *_i32(a,uint32(l0)+12)
if d!=0{goto o
}
p:Fn16142(m,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:I=m.G0
m.G0=I+32
return
f:base.Wasm_trap_unreachable()
for{}
b:goto c
g: *_i32(a,uint32(l0)+8)=15
c= *_i32(a,uint32(l0)+12)
if c==0{goto b
}
s= *_i32(a,uint32(c)+132)
t= *_i32(a,uint32(c)+128)
Fn15147(m,s,0,t,12,c+136)
a=m.M
u=m.ExcPending
if u==0{goto c
}
a:return
d: *_i32(a,uint32(h<<2+o))=l1
*_i32(a,uint32(l0)+20)=h+1
*_i32(a,uint32(l0)+16)=l1
goto b
h:v= *_i32(a,uint32(l0)+28)
o=v
h=i
goto d
n: *_i32(a,uint32(l0)+24)=f
*_i32(a,uint32(l0)+28)=g
H= *_i32(a,uint32(l0)+20)
o=g
h=H
goto d
j: *_i32(a,uint32(l0)+8)=15
e= *_i32(a,uint32(l0)+12)
if e!=0{goto q
}
e:Fn16142(m,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
i:f=10
goto m
k:n=j
goto l
o:z= *_i32(a,uint32(d)+132)
A= *_i32(a,uint32(d)+128)
Fn15147(m,z,0,A,12,d+136)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto p
q:D= *_i32(a,uint32(e)+132)
E= *_i32(a,uint32(e)+128)
Fn15147(m,D,0,E,12,e+136)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto e
goto e
}
func Fn16186(m*base.Module,l0 int32)int32{a:=m.M
var c,E,u,j,F,v,l,w,d,n,x,o,y,G,p,z int32
var H,A,f,g,h,B,q,k,C,e,i,r,I,s,D,t int32
var b int32
c=0
if l0==c{b=c
goto a
}
E= *_i32(a,uint32(l0)+4)
if E!=9{goto g
}
if l0==0{goto c
}
u= *_i32(a,uint32(l0)+12)
if u==0{goto c
}
j=u
h:F= *_i32(a,uint32(j)+4)
if F==1{goto i
}
v= *_i32(a,uint32(j)+24)
if v!=0{j=v
goto h
}
c:l=0
j:if l!=0{d=l
goto d
}
w= *_i32(a,uint32(l0)+12)
if w==0{b=c
goto a
}
d=w
d:n= *_i32(a,uint32(d)+4)
if 18<uint32(n){b=c
goto a
}
x=int32(1)<<(uint(n)%32)
if x&408==0{goto k
}
p= *_i32(a,uint32(d)+40)
if p==0{b=c
goto a
}
z=int32(*_u8(a,uint32(p)))
if z==0{b=c
goto a
}
H=int32(*_u8(a,uint32(p)+1))
return H<<8|z
a:return b
g:d=l0
goto d
i:l=j
goto j
l:A= *_i32(a,uint32(d)+12)
if A==0{b=c
goto a
}
f=A
g=c
h=2
e:B= *_i32(a,uint32(f)+4)
if 1<uint32(B-3){e=g
i=h
goto b
}
q= *_i32(a,uint32(f)+40)
if q==0{e=g
i=h
goto b
}
k=int32(*_u8(a,uint32(q)))
if k==0{e=g
i=h
goto b
}
if h==1{goto m
}
C=int32(*_u8(a,uint32(q)+1))
if C!=0{goto n
}
e=k
i=1
b:r= *_i32(a,uint32(f)+12)
if r==0{goto f
}
switch B-5{case 0,9:goto f
default:}
I= *_i32(a,uint32(r)+4)
if I!=17{f=r
g=e
h=i
goto e
}
f:if f==d{b=e
goto a
}
s=f
o:D= *_i32(a,uint32(s)+24)
if D!=0{f=D
g=e
h=i
goto e
}
t= *_i32(a,uint32(s)+20)
if t==0{b=e
goto a
}
if t!=d{s=t
goto o
}
b=e
goto a
k:if x&6!=0{goto l
}
if n!=18{b=c
goto a
}
o= *_i32(a,uint32(d)+8)
if o==0{b=c
goto a
}
y=int32(*_u8(a,uint32(o)))
if y==0{b=c
goto a
}
G=int32(*_u8(a,uint32(o)+1))
return G<<8|y
n:b=C<<8|k
goto a
m:return k<<8+g
}
func Fn16388(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var c,g,a,e,d,j,k,l,h,n,o,i,f int32
c= *(*int32)(unsafe.Add(b,uint32(l1)+28))
if c<=127{goto f
}
if c<=511{goto g
}
if c==512{goto h
}
if c==1024{goto i
}
if c==2048{goto j
}
b:g=0
*(*int32)(unsafe.Add(b,uint32(l2)))=g
if l3!=0{goto k
}
l:if l4!=0{i=g
goto c
}
d:f=1
e:return f
c: *(*int32)(unsafe.Add(b,uint32(l4)))=i
goto d
a:e=0
d= *(*int32)(unsafe.Add(b,uint32(l0+a<<2)+840))
if d==e{f=e
goto e
}
j= *(*int32)(unsafe.Add(b,uint32(d)+36))
if j!=0{goto m
}
h=1
n:if h==0{f=e
goto e
}
*(*int32)(unsafe.Add(b,uint32(l2)))=d
if l3!=0{goto o
}
p:if l4==0{goto d
}
o= *(*int32)(unsafe.Add(b,uint32(l0+a<<2)+900))
i=o
goto c
j:a=13
goto a
i:a=12
goto a
q:a=9
goto a
h:a=8
goto a
r:a=6
goto a
s:a=5
goto a
t:a=4
goto a
u:a=3
goto a
v:a=2
goto a
w:a=1
goto a
f:switch c{case 0:goto q
case 1:a=0
goto a
case 2:goto w
default:goto b
case 4:goto v
case 8:goto u
case 16:goto t
case 32:goto s
}
g:if c==128{goto r
}
if c!=256{goto b
}
a=7
goto a
k: *(*int32)(unsafe.Add(b,uint32(l3)))=0
goto l
m:k= *(*int32)(unsafe.Add(b,uint32(d)+16))
if k==0{goto x
}
y:h=1
goto n
x:l= *(*int32)(unsafe.Add(b,uint32(d)+40))
*(*int32)(unsafe.Add(b,uint32(d)+40))=l+1
goto y
o:n= *(*int32)(unsafe.Add(b,uint32(l0+a<<2)+676))
*(*int32)(unsafe.Add(b,uint32(l3)))=n
goto p
}
func Fn16798(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,r,s,t,u,l,v,b,w,x,y,z,e,A,c,f int32
var B,n,C,D,g,h,o,E,i,p,F,G,H,I,J,K int32
var j,L,N,k,O,d int32
q=Fn16618(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{d=2
goto b
}
if l2!=128{goto c
}
s= *_i32(a,uint32(l0)+60)
if s!=0{goto c
}
t= *_i32(a,uint32(l0)+2284)
if t==0{goto c
}
u= *_i32(a,uint32(l0)+2436)
if u!=0{goto c
}
l=Fn16749(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if uint32(l)<2{d=l
goto b
}
c:b= *_i32(a,uint32(l0)+1896)
w= *_i32(a,uint32(l0)+64)
if w==0{goto h
}
if b==0{goto d
}
e:e= *_i32(a,uint32(l0)+2188)
if e==0{goto d
}
A= *_i32(a,uint32(e)+4)
if A==0{goto d
}
c=int32(*_u16(a,uint32(e)))
f=Fn18826(m,c,9121362,397)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
n= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(n)+740)=f
if f==0{goto i
}
if c!=0{goto j
}
k: *_i32(a,uint32(n)+744)=c
g=c
l:if g!=0{i=g
goto f
}
d:h=0
o= *_i32(a,uint32(l0)+2188)
if o==h{i=h
goto f
}
E= *_i32(a,uint32(o)+4)
if E==0{d=2
goto b
}
i=h
f:p=414
F=Fn18870(m,l1,35,2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{j=p
goto g
}
H= *_i32(a,uint32(l0)+1896)
I= *_i32(a,uint32(H)+740)
J=Fn18873(m,l1,I,i,2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{d=1
goto b
}
j=p
g:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9121362,j,8512794)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
k=0
Fn16899(m,l0,80,786691,k,k)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=k
b:return d
a:return 0
h:if b==0{goto d
}
x= *_i32(a,uint32(b)+740)
if x==0{goto e
}
y= *_i32(a,uint32(b))
if y==772{goto e
}
z= *_i32(a,uint32(b)+744)
g=z
goto l
i:j=399
goto g
j:C= *_i32(a,uint32(l0)+2188)
D= *_i32(a,uint32(C)+4)
base.MemoryCopy(m,f,D,c)
goto k
}
func Fn17097(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,t,u,d,h,v,i,w,f,j,x,y,k,l,n,b int32
var g,o,z,p,A,q,B,C,D,r,c,E,F,G,H,e int32
var I int32
s=m.G0
t=m.G4
if s-t<65536{goto h
}
u=m.G0
m.G0=u-32
if l1!=0{goto i
}
f= *_i32(a,uint32(l0))
j= *_i32(a,uint32(f)+4)
if j==0{goto a
}
x= *_i32(a,uint32(f))
b=f+4
g=j
o=x
j:switch o+4{case 0:goto k
default:r=b
c=g
case 5:goto l
case 9:e=b
goto d
case 10:goto m
}
n:if c==0{goto e
}
E=int32(*_u8(a,uint32(c)+12))
if E&16==0{goto o
}
f:if l2!=0{goto e
}
Fn18829(m,c,9134288,369)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
e:e=r
d: *_i32(a,uint32(e))=0
a:I=m.G0
m.G0=I+32
return
h:base.Wasm_trap_unreachable()
for{}
k:q=0
Fn17097(m,b,q,q)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C= *_i32(a,uint32(b))
Fn18829(m,C,9131542,204)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
e=b
goto d
g:A= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(p))=A
goto a
c:y=int32(*_u8(a,uint32(l1)))
if y==5{goto p
}
l= *_i32(a,uint32(l1)+4)
if l==1{p=l0
goto g
}
n= *_i32(a,uint32(l0))
if n==0{goto a
}
b=l0
g=n
o=l
goto j
i:d= *_i32(a,uint32(l1)+16)
if l2!=0{goto q
}
if d==0{goto c
}
i= *_i32(a,uint32(d)+12)
if i==0{goto c
}
m.T0[i].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
q:if d==0{goto c
}
h= *_i32(a,uint32(d)+16)
if h==0{goto c
}
m.T0[h].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
v=m.ExcPending
if v==0{goto a
}
b:return
p:k= *_i32(a,uint32(l0))
if k==0{goto a
}
r=l0
c=k
goto n
l:if l1!=0{p=b
goto g
}
*_i32(a,uint32(b))= -1
goto a
m:Fn17014(m,g)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
e=b
goto d
o:F= *_i32(a,uint32(c)+8)
Fn18829(m,F,9134288,367)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto f
goto f
}
func Fn17246(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,G,H,l,e,n,o,c,I,u,J,v,h,K,f,w int32
var d,L,x,p,y,z,N,A,B,i,q,O,P,b,j,k int32
var Q,C,D,r,s,E,F,g int32
t=0
if l2==t{goto c
}
G= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(l0)+8)
l=l1
e=l2
n=H
o=G
c=t
d:I= *_i32(a,uint32(l0)+4)
u=n-o
J= *_i32(a,uint32(l0)+12)
v=n-J
if uint32(u)<uint32(v){goto e
}
h=v
f:if h==0{goto g
}
h:if uint32(h)<uint32(e){goto i
}
b=e
j:if b!=0{goto k
}
l:j= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0)+16)
if uint32(j-k)<uint32(b){s=k
goto b
}
Q= *_i32(a,uint32(l0)+12)
C=Q+b
if uint32(j)<uint32(C){s=k
goto b
}
*_i32(a,uint32(l0)+12)=C
D=b+k
if j!=D{goto m
}
r=0
n: *_i32(a,uint32(l0)+16)=r
s=r
b:E=b+c
F=e-b
if F!=0{l=l+b
e=F
n=j
o=s
c=E
goto d
}
g=E
a:return g
c:return 0
e:h=u
goto f
g:K=int32(*_u8(a,uint32(l0)+44))
if K&8==0{g=c
goto a
}
f= *_i32(a,uint32(l0)+24)
w=e+f
if uint32(f)<uint32(w){goto o
}
if f==0{g=c
goto a
}
q=f
p:O=Fn17247(m,l0+4,q)
a=m.M
P=m.ExcPending
if P!=0{goto q
}
if O==0{g=c
goto a
}
*_i32(a,uint32(l0)+24)=q
goto h
o:d=f
r:if 2147483646<uint32(d){g=c
goto a
}
if uint32(d)<=536870911{goto s
}
x=2147483647
p=5
y=base.I32_div_u_s(d,p)
z=3
N=base.I32_div_u_s((d-y*p)<<(uint(z)%32)&248,p)
A=y<<(uint(z)%32)+N
if uint32(x)<=uint32(A){goto t
}
B=A
u:i=B
v:if uint32(i)<uint32(w){d=i
goto r
}
q=i
goto p
s:L=base.I32_div_u_s(d<<3,int32(5))
i=L
goto v
t:B=x
goto u
q:return 0
i:b=h
goto j
k:base.MemoryCopy(m,o+I,l,b)
goto l
m:r=D
goto n
}
func Fn17843(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var X,Y,Z,aa,b,ab,e,ac,ad,ae,af,c,ag,ah,ai,aj int32
var y,z,ak,al,am,A,B,an,ao,ap,aq,ar,as,at,C,au int32
var av,aw,ax,ay,az,aA,aB,D,aC,aD,aE,aF,d,E,aG,F int32
var j,aH,f,G,g,k,l,H,I,aI,aJ,n,o,p,J,aK int32
var aL,q,aM,aN,K,L,aO,aP,N,aQ,O,aR,P,r,aS,h int32
var Q,i,s,t,R,S,aT,aU,u,v,w,T,aV,aW,x,aX int32
var aY,U,V,W,aZ int32
_,_=ad,ah
X=m.G0
Y=m.G4
if X-Y<65536{goto j
}
Z=m.G0
m.G0=Z-32
Fn17286(m,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b=Fn17288(m,l2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
e=Fn17288(m,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if e!=0{goto c
}
Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9127565,1438,8586204)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
N=0
Fn17930(m,16,524291,N,N)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if l2!=0{goto k
}
d:W=0
l:aZ=m.G0
m.G0=aZ+32
return W
j:base.Wasm_trap_unreachable()
for{}
a:return 0
c:ad=Fn17932(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0)+40)
c=Fn17649(m,b,af,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn17933(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if c==0{goto m
}
aj= *_i32(a,uint32(b)+4)
if aj==0{goto c
}
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+144)
if z!=0{goto n
}
A=y
o:B= *_i32(a,uint32(l1)+16)
an= *_i32(a,uint32(A)+128)
ao=m.T0[an].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,B,B,b,l2)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{d=c
goto b
}
aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(aq)+132)
as=m.T0[ar].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,b,l2)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{d=c
goto b
}
C= *_i32(a,uint32(l1)+8)
au= *_i32(a,uint32(l0))
av= *_i32(a,uint32(au)+128)
aw=m.T0[av].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,C,C,e,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{d=c
goto b
}
ay= *_i32(a,uint32(l0))
az= *_i32(a,uint32(ay)+128)
aA=m.T0[az].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,e,b,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{d=c
goto b
}
D= *_i32(a,uint32(l1)+12)
aC= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(aC)+128)
aE=m.T0[aD].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,D,D,e,l2)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{d=c
goto b
}
*_i32(a,uint32(l1)+20)=0
m:d=1
b:if l2!=0{goto p
}
e:W=d
goto l
n:ak=m.T0[z].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,b,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{d=c
goto b
}
am= *_i32(a,uint32(l0))
A=am
goto o
p:E= *_i32(a,uint32(l2)+36)
if E!=0{goto q
}
aG= *_i32(a,uint32(l2)+24)
F=aG-1
*_i32(a,uint32(l2)+24)=F
j= *_i32(a,uint32(l2)+32)
aH= *_i32(a,uint32(l2)+20)
f= *_i32(a,uint32(aH+F<<2))
if uint32(j)<=uint32(f){goto f
}
G= *_i32(a,uint32(l2)+12)
g=j-f
*_i32(a,uint32(l2)+12)=G-g
k=1
l=(G-k)&15
if g&k==0{n=g
o=l
goto g
}
H=1
I=g-H
if l!=0{n=I
o=l-H
goto g
}
aI= *_i32(a,uint32(l2)+4)
aJ= *_i32(a,uint32(aI)+320)
*_i32(a,uint32(l2)+4)=aJ
n=I
o=15
g:if j==f+k{goto f
}
p=o
J=n
r:if p==0{goto s
}
q=p-1
t:if q!=0{goto u
}
aM= *_i32(a,uint32(l2)+4)
aN= *_i32(a,uint32(aM)+320)
*_i32(a,uint32(l2)+4)=aN
K=15
v:L=J-2
if L!=0{p=K
J=L
goto r
}
f: *_i32(a,uint32(l2)+40)=0
*_i32(a,uint32(l2)+32)=f
goto e
q: *_i32(a,uint32(l2)+36)=E-1
goto e
s:aK= *_i32(a,uint32(l2)+4)
aL= *_i32(a,uint32(aK)+320)
*_i32(a,uint32(l2)+4)=aL
q=15
goto t
u:K=q-1
goto v
k:O= *_i32(a,uint32(l2)+36)
if O!=0{goto w
}
aR= *_i32(a,uint32(l2)+24)
P=aR-1
*_i32(a,uint32(l2)+24)=P
r= *_i32(a,uint32(l2)+32)
aS= *_i32(a,uint32(l2)+20)
h= *_i32(a,uint32(aS+P<<2))
if uint32(r)<=uint32(h){goto h
}
Q= *_i32(a,uint32(l2)+12)
i=r-h
*_i32(a,uint32(l2)+12)=Q-i
s=1
t=(Q-s)&15
if i&s==0{u=i
v=t
goto i
}
R=1
S=i-R
if t!=0{u=S
v=t-R
goto i
}
aT= *_i32(a,uint32(l2)+4)
aU= *_i32(a,uint32(aT)+320)
*_i32(a,uint32(l2)+4)=aU
u=S
v=15
i:if r==h+s{goto h
}
w=v
T=u
x:if w==0{goto y
}
x=w-1
z:if x!=0{goto A
}
aX= *_i32(a,uint32(l2)+4)
aY= *_i32(a,uint32(aX)+320)
*_i32(a,uint32(l2)+4)=aY
U=15
B:V=T-2
if V!=0{w=U
T=V
goto x
}
h: *_i32(a,uint32(l2)+40)=0
*_i32(a,uint32(l2)+32)=h
goto d
w: *_i32(a,uint32(l2)+36)=O-1
goto d
y:aV= *_i32(a,uint32(l2)+4)
aW= *_i32(a,uint32(aV)+320)
*_i32(a,uint32(l2)+4)=aW
x=15
goto z
A:U=x-1
goto B
}
func Fn17972(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,l,c,n,o,f,g,p,q,r,s,t,h,u,i,v int32
var w,x,y,z,j,A,B,C,e,D,E,F,G,k,H,I int32
var d int32
b= *_i32(a,uint32(l0)+40)
if l0==0{goto e
}
l= *_i32(a,uint32(l0)+44)
c=l
f:switch l1-101{case 0:goto c
case 1,2,3,4,5,6,7,8,9,12,13,14,15,16,17,18,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46:goto g
case 10:goto h
case 11:goto i
case 19:goto j
case 47:goto k
default:}
switch l1-1{case 0:goto l
case 1:goto m
default:case 10:goto c
case 11:goto n
}
g:H=Fn17205(m,c,l1,l2,l3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=H
b:return d
e:c=0
goto f
d:k=1
*_i32(a,uint32(l0)+20)=k
return k
j: *_i32(a,uint32(l3))=b
goto d
n:E= *_i32(a,uint32(l3)+40)
F=Fn17999(m,E,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto d
}
return 0
h:e=Fn17991(m,b,l3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e<=0{d=e
goto b
}
*_i32(a,uint32(l0)+20)=1
return e
c:x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=x& -16
y=Fn17205(m,c,l1,l2,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j= *_i32(a,uint32(l0)+44)
A= *_i32(a,uint32(j)+32)
*_i32(a,uint32(l0)+32)=A
B= *_i32(a,uint32(l0)+28)
C= *_i32(a,uint32(j)+28)
*_i32(a,uint32(l0)+28)=B|C&15
return y
m:i=1
if b==0{d=i
goto b
}
if c==0{d=i
goto b
}
v=Fn17205(m,c,2,l2,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return v
k:u= *_i32(a,uint32(l0)+20)
if u==0{goto o
}
*_i32(a,uint32(l0)+40)=l3
return 1
i:s= *_i32(a,uint32(l0)+20)
if s==0{goto p
}
if b==0{goto q
}
t= *_i32(a,uint32(b))
h=t
r: *_i32(a,uint32(l3))=h
return 1
l:n= *_i32(a,uint32(l0)+20)
if n==0{goto s
}
if b==0{goto t
}
o= *_i32(a,uint32(b))
f=o
u:g=Fn17991(m,b,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if g<=0{d=g
goto b
}
q=Fn17205(m,c,1,l2,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
s:return 0
t:f=0
goto u
a:return 0
p:return 0
q:h=0
goto r
o:return 0
}
func Fn18135(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,bC,d,g,h,E,F,G,bD,ap,bE,H,q,aq,ar,as int32
var I,at,au,J,K,av,aw,L,N,ax,O,P,ay,Q,R,az int32
var aA,aB,aC,aD,aE,aF,aG,bF,S,aH,aI,T,aJ,U,V,aK int32
var W,X,aL,Y,Z,aM,aN,aa,bG,bH,aO,bI,aP,e,i,ab int32
var bJ,b,aQ,aR,r,s,bK,bL,j,k,c,ac,aS,ad,aT,l int32
var n,aU,aV,ae,aW,aX,af,aY,aZ,a0,a1,a2,t,bM,a3,ag int32
var a4,ah,a5,ai,a6,a7,a8,a9,ba,u,bb,bN,v,bc,bd,aj int32
var ak,w,be,bf,bO,x,bg,bh,bP,y,bi,bj,bk,bl,o,bm int32
var bQ,z,bn,al,am,A,bo,bp,bR,B,bq,br,bS,C,bs,bt int32
var bu,f,bv,bT,bU,bV,D,bw,bW,bX,bx,bY,bZ,an,b0,b1 int32
var by,b2,b3,ao,b4,b5,bz,b6,b7,bA,bB int32
p=0
bC=m.G0
d=bC-16
m.G0=d
*_i32(a,uint32(d)+12)=p
g=d+12
*_i32(a,uint32(g))=p
h= *_i32(a,uint32(l0)+8)
if h==p{goto g
}
E=0
F= *_i32(a,uint32(h)+4)
G=F-1
bD=int32(*_u8(a,uint32(h)+16))
if bD&4!=0{goto h
}
if F==0{goto i
}
bF= *_i32(a,uint32(h))
S= *_i32(a,uint32(bF+G<<2))
aH=0
aI=16
T=int32(uint32(S)>>(uint(aI)%32))
if T!=0{goto j
}
aJ=aH
k:if T!=0{goto l
}
U=S
m:V=int32(uint32(U)>>8)
if V!=0{goto n
}
aK=0
o:if V!=0{goto p
}
W=U
q:X=int32(uint32(W)>>4)
if X!=0{goto r
}
aL=0
s:if X!=0{goto t
}
Y=W
u:Z=int32(uint32(Y)>>2)
if Z!=0{goto v
}
aM=0
w:if Z!=0{goto x
}
aN=Y
y:aa=G<<5|base.B2i32(S!=aH)|aJ|aK|aL|aM+base.B2i32(1<uint32(aN))
d:if 32769<=aa{goto z
}
aP=l0+8
e= *_i32(a,uint32(l0)+12)
if e==0{goto e
}
i= *_i32(a,uint32(aP))
ab=0
bJ=m.G0
b=bJ-16
if e!=0{goto A
}
aQ=ab
B:if aQ==0{goto C
}
r= *_i32(a,uint32(e))
s= *_i32(a,uint32(i))
bK=int32(*_u8(a,uint32(i)+16))
if bK&4==0{goto D
}
E:j= *_i32(a,uint32(i)+4)
k= *_i32(a,uint32(e)+4)
if j<k{goto F
}
c=k
G:if c<=0{u=ab
goto H
}
ac=s
aS=ab
ad=r
aT=c
I:l= *_i32(a,uint32(ac))
n= *_i32(a,uint32(ad))
aU=l^n
aV=31
ae=(l-n^n|aU^l)>>(uint(aV)%32)
*_i32(a,uint32(b)+12)=ae
aW= -1
aX=ae^aW
*_i32(a,uint32(b)+12)=aX
af=(n^(l^(n-l)|aU))>>(uint(aV)%32)
*_i32(a,uint32(b)+12)=af
aY=af^aW
*_i32(a,uint32(b)+12)=aY
aZ=1
a0=aY&(ae|aS&aX)|af&aZ
a1=4
a2=aT-aZ
if a2!=0{ac=ac+a1
aS=a0
ad=ad+a1
aT=a2
goto I
}
u=a0
H:if j<=k{o=u
goto f
}
bb=j-c
if bb&1!=0{goto J
}
aj=u
ak=c
K:if bb==1{o=aj
goto f
}
w=s+ak<<2
be=j-ak
bf=aj
L:bO= *_i32(a,uint32(w))
if bO!=0{goto M
}
x= -1
N: *_i32(a,uint32(b)+12)=x
bg= -1
bh=x^bg
*_i32(a,uint32(b)+12)=bh
bP= *_i32(a,uint32(w+4))
if bP!=0{goto O
}
y=bg
P: *_i32(a,uint32(b)+12)=y
bi=y^ -1
*_i32(a,uint32(b)+12)=bi
bj=1
bk=bi&bj|y&(bh&bj|bf&x)
bl=be-2
if bl!=0{w=w+8
be=bl
bf=bk
goto L
}
o=bk
f:if k<=j{f=o
goto b
}
bm=k-c
if bm&1!=0{goto Q
}
al=o
am=c
R:if bm==1{f=al
goto b
}
A=r+am<<2
bo=k-am
bp=al
S:bR= *_i32(a,uint32(A))
if bR!=0{goto T
}
B= -1
U: *_i32(a,uint32(b)+12)=B
bq= -1
br=B^bq
*_i32(a,uint32(b)+12)=br
bS= *_i32(a,uint32(A+4))
if bS!=0{goto V
}
C=bq
W: *_i32(a,uint32(b)+12)=C
bs=C^ -1
*_i32(a,uint32(b)+12)=bs
bt=bs|C&(br|bp&B)
bu=bo-2
if bu!=0{A=A+8
bo=bu
bp=bt
goto S
}
f=bt
b:bv=f
X:if 0<=bv{goto e
}
bT= *_i32(a,uint32(g))
*_i32(a,uint32(g))=bT|36
D=1
c:if D!=0{goto Y
}
bB=p
Z:m.G0=d+16
return bB
g: *_i32(a,uint32(g))=4
D=1
goto c
h:ap= *_i32(a,uint32(h)+8)
if 0<ap{goto aa
}
aF=E
ab:if F!=0{goto ac
}
aG=0
ad:aa=aG
goto d
aa:bE= *_i32(a,uint32(h))
H=bE
q=G
aq=E
ar=ap
as=E
ae:if q!=0{goto af
}
I= -1
ag:at=0
au=16
J= *_i32(a,uint32(H))
K=int32(uint32(J)>>(uint(au)%32))
if K!=0{goto ah
}
av=at
ai:aw=0
if K!=0{goto aj
}
L=J
ak:N=int32(uint32(L)>>8)
if N!=0{goto al
}
ax=aw
am:if N!=0{goto an
}
O=L
ao:P=int32(uint32(O)>>4)
if P!=0{goto ap
}
ay=0
aq:if P!=0{goto ar
}
Q=O
as:R=int32(uint32(Q)>>2)
if R!=0{goto at
}
az=0
au:if R!=0{goto av
}
aA=Q
aw:if q!=0{goto ax
}
aB=av|base.B2i32(J!=aw)|ax|ay|az+base.B2i32(1<uint32(aA))
ay:aC=(I^-1)&32+aq+aB
aD=1
aE=ar-aD
if aE!=0{H=H+4
q=q-aD
aq=aC
ar=aE
as=I
goto ae
}
aF=aC
goto ab
af:I=as
goto ag
ah:av=au
goto ai
aj:L=K
goto ak
al:ax=8
goto am
an:O=N
goto ao
ap:ay=4
goto aq
ar:Q=P
goto as
at:az=2
goto au
av:aA=R
goto aw
ax:aB=at
goto ay
ac:aG=aF
goto ad
i:aa=0
goto d
j:aJ=aI
goto k
l:U=T
goto m
n:aK=8
goto o
p:W=V
goto q
r:aL=4
goto s
t:Y=X
goto u
v:aM=2
goto w
x:aN=Z
goto y
z:Fn17928(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn17929(m,9128153,277,8414131)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
aO=0
Fn17930(m,5,103,aO,aO)
a=m.M
bI=m.ExcPending
if bI==0{*_i32(a,uint32(g))=260
D=0
goto c
}
a:return 0
e:bU=Fn18665(m,aP,l1,g)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
D=bU
goto c
A:aQ=i
goto B
C:aR=0
bv=base.B2i32(e==aR)-base.B2i32(i==aR)
goto X
az:t= *_i32(a,uint32(i)+4)
bM= *_i32(a,uint32(e)+4)
a3=t-bM
if a3!=0{f=a3
goto b
}
ag=0
if t<=ag{f=ag
goto b
}
a4=t<<2-4
ah=a4+r
a5=t+1
ai=s+a4
aA:a6= *_i32(a,uint32(ai))
a7= *_i32(a,uint32(ah))
if a6==a7{goto aB
}
if uint32(a7)<uint32(a6){goto aC
}
ba= -1
aD:f=ba
goto b
D:bL=int32(*_u8(a,uint32(e)+16))
if bL&4==0{goto az
}
goto E
F:c=j
goto G
aB:a8=4
a9=a5-1
if 2<=a9{ah=ah-a8
a5=a9
ai=ai-a8
goto aA
}
f=ag
goto b
aC:ba=1
goto aD
J:bN= *_i32(a,uint32(s+c<<2))
if bN!=0{goto aE
}
v= -1
aF: *_i32(a,uint32(b)+12)=v
bc=v^ -1
*_i32(a,uint32(b)+12)=bc
bd=1
aj=bc&bd|v&u
ak=c+bd
goto K
aE:v=0
goto aF
M:x=0
goto N
O:y=0
goto P
Q:bQ= *_i32(a,uint32(r+c<<2))
if bQ!=0{goto aG
}
z= -1
aH: *_i32(a,uint32(b)+12)=z
bn=z^ -1
*_i32(a,uint32(b)+12)=bn
al=bn|z&o
am=c+1
goto R
aG:z=0
goto aH
T:B=0
goto U
V:C=0
goto W
Y:bw= *_i32(a,uint32(d)+12)
if bw&1!=0{goto aI
}
an=bw
aJ:if an&2!=0{goto aK
}
ao=an
aL:if ao&4!=0{goto aM
}
bA=ao
aN:bB=base.B2i32(bA==0)
goto Z
aI:Fn17928(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn17929(m,9128153,252,8429167)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bx=0
Fn17930(m,5,124,bx,bx)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(d)+12)
an=bZ
goto aJ
aK:Fn17928(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn17929(m,9128153,254,8429167)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
by=0
Fn17930(m,5,123,by,by)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(d)+12)
ao=b3
goto aL
aM:Fn17928(m)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn17929(m,9128153,256,8429167)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
bz=0
Fn17930(m,5,122,bz,bz)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(d)+12)
bA=b7
goto aN
}
func Fn18141(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,bc,b,af,ag,bd,e,be,l,n,o,bf,ah,bg,p,h int32
var ai,aj,ak,q,al,am,r,s,an,ao,t,u,ap,v,w,aq int32
var x,y,ar,as,at,au,av,aw,ax,ay,bh,z,az,aA,A,aB int32
var B,C,aC,D,E,aD,F,G,aE,aF,i,c,f,H,I,J int32
var bi,aG,bj,K,j,aH,aI,aJ,L,aK,aL,N,O,aM,aN,P int32
var Q,aO,R,S,aP,T,U,aQ,aR,aS,aT,aU,aV,aW,aX,bk int32
var V,aY,aZ,W,a0,X,Y,a1,Z,aa,a2,ab,ac,a3,a4,ad int32
var a5,bl,bm,a6,bn,ae,bo,bp,a7,bq,k,br,bs,bt,a8,bu int32
var bv,bw,a9,ba,bx,by,bb,bz,g int32
d=0
bc=m.G0
b=bc-16
m.G0=b
af=8
Fn18670(m,l0+af,b+af,d,d)
a=m.M
ag=b+12
if ag!=0{goto h
}
i:e= *_i32(a,uint32(b)+8)
if e==0{goto c
}
be= *_i32(a,uint32(b)+12)
if be==0{goto c
}
l=0
n= *_i32(a,uint32(e)+4)
o=n-1
bf=int32(*_u8(a,uint32(e)+16))
if bf&4!=0{goto j
}
if n==0{goto k
}
bh= *_i32(a,uint32(e))
z= *_i32(a,uint32(bh+o<<2))
az=0
aA=16
A=int32(uint32(z)>>(uint(aA)%32))
if A!=0{goto l
}
aB=az
m:if A!=0{goto n
}
B=z
o:C=int32(uint32(B)>>8)
if C!=0{goto p
}
aC=0
q:if C!=0{goto r
}
D=B
s:E=int32(uint32(D)>>4)
if E!=0{goto t
}
aD=0
u:if E!=0{goto v
}
F=D
w:G=int32(uint32(F)>>2)
if G!=0{goto x
}
aE=0
y:if G!=0{goto z
}
aF=F
A:i=o<<5|base.B2i32(z!=az)|aB|aC|aD|aE+base.B2i32(1<uint32(aF))
e:c=base.I32_div_s(i+7,int32(8))
if uint32(i+14)<15{goto c
}
f= *_i32(a,uint32(b)+12)
H=0
I= *_i32(a,uint32(f)+4)
J=I-1
bi=int32(*_u8(a,uint32(f)+16))
if bi&4!=0{goto B
}
if I==0{goto C
}
bk= *_i32(a,uint32(f))
V= *_i32(a,uint32(bk+J<<2))
aY=0
aZ=16
W=int32(uint32(V)>>(uint(aZ)%32))
if W!=0{goto D
}
a0=aY
E:if W!=0{goto F
}
X=V
G:Y=int32(uint32(X)>>8)
if Y!=0{goto H
}
a1=0
I:if Y!=0{goto J
}
Z=X
K:aa=int32(uint32(Z)>>4)
if aa!=0{goto L
}
a2=0
M:if aa!=0{goto N
}
ab=Z
O:ac=int32(uint32(ab)>>2)
if ac!=0{goto P
}
a3=0
Q:if ac!=0{goto R
}
a4=ab
S:ad=J<<5|base.B2i32(V!=aY)|a0|a1|a2|a3+base.B2i32(1<uint32(a4))
f:a5=14
if uint32(a5)<uint32(ad+a5){goto T
}
c:Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9118804,431,8863796)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
a6=0
Fn17930(m,5,102,a6,a6)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
g=d
b:m.G0=b+16
return g
h:bd= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(ag))=bd
goto i
T:if l1==0{goto d
}
if l3==0{goto U
}
k=Fn18826(m,c,9118804,441)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if k==0{goto V
}
bs= *_i32(a,uint32(b)+12)
if c<0{goto W
}
bt=Fn17320(m,bs,k,c,0,1)
a=m.M
a8=bt
X:if 0<=a8{ba=k
goto g
}
Fn18829(m,k,9118804,453)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Y:Fn17928(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn17929(m,9118804,454,8863796)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bb=0
Fn17930(m,5,106,bb,bb)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
g=d
goto b
j:ah= *_i32(a,uint32(e)+8)
if 0<ah{goto Z
}
ax=l
aa:if n!=0{goto ab
}
ay=0
ac:i=ay
goto e
Z:bg= *_i32(a,uint32(e))
p=bg
h=o
ai=l
aj=ah
ak=l
ad:if h!=0{goto ae
}
q= -1
af:al=0
am=16
r= *_i32(a,uint32(p))
s=int32(uint32(r)>>(uint(am)%32))
if s!=0{goto ag
}
an=al
ah:ao=0
if s!=0{goto ai
}
t=r
aj:u=int32(uint32(t)>>8)
if u!=0{goto ak
}
ap=ao
al:if u!=0{goto am
}
v=t
an:w=int32(uint32(v)>>4)
if w!=0{goto ao
}
aq=0
ap:if w!=0{goto aq
}
x=v
ar:y=int32(uint32(x)>>2)
if y!=0{goto as
}
ar=0
at:if y!=0{goto au
}
as=x
av:if h!=0{goto aw
}
at=an|base.B2i32(r!=ao)|ap|aq|ar+base.B2i32(1<uint32(as))
ax:au=(q^-1)&32+ai+at
av=1
aw=aj-av
if aw!=0{p=p+4
h=h-av
ai=au
aj=aw
ak=q
goto ad
}
ax=au
goto aa
ae:q=ak
goto af
ag:an=am
goto ah
ai:t=s
goto aj
ak:ap=8
goto al
am:v=u
goto an
ao:aq=4
goto ap
aq:x=w
goto ar
as:ar=2
goto at
au:as=y
goto av
aw:at=al
goto ax
ab:ay=ax
goto ac
k:i=0
goto e
l:aB=aA
goto m
n:B=A
goto o
p:aC=8
goto q
r:D=C
goto s
t:aD=4
goto u
v:F=E
goto w
x:aE=2
goto y
z:aF=G
goto A
B:aG= *_i32(a,uint32(f)+8)
if 0<aG{goto ay
}
aW=H
az:if I!=0{goto aA
}
aX=0
aB:ad=aX
goto f
ay:bj= *_i32(a,uint32(f))
K=bj
j=J
aH=H
aI=aG
aJ=H
aC:if j!=0{goto aD
}
L= -1
aE:aK=0
aL=16
N= *_i32(a,uint32(K))
O=int32(uint32(N)>>(uint(aL)%32))
if O!=0{goto aF
}
aM=aK
aG:aN=0
if O!=0{goto aH
}
P=N
aI:Q=int32(uint32(P)>>8)
if Q!=0{goto aJ
}
aO=aN
aK:if Q!=0{goto aL
}
R=P
aM:S=int32(uint32(R)>>4)
if S!=0{goto aN
}
aP=0
aO:if S!=0{goto aP
}
T=R
aQ:U=int32(uint32(T)>>2)
if U!=0{goto aR
}
aQ=0
aS:if U!=0{goto aT
}
aR=T
aU:if j!=0{goto aV
}
aS=aM|base.B2i32(N!=aN)|aO|aP|aQ+base.B2i32(1<uint32(aR))
aW:aT=(L^-1)&32+aH+aS
aU=1
aV=aI-aU
if aV!=0{K=K+4
j=j-aU
aH=aT
aI=aV
aJ=L
goto aC
}
aW=aT
goto az
aD:L=aJ
goto aE
aF:aM=aL
goto aG
aH:P=O
goto aI
aJ:aO=8
goto aK
aL:R=Q
goto aM
aN:aP=4
goto aO
aP:T=S
goto aQ
aR:aQ=2
goto aS
aT:aR=U
goto aU
aV:aS=aK
goto aW
aA:aX=aW
goto aB
C:ad=0
goto f
D:a0=aZ
goto E
F:X=W
goto G
H:a1=8
goto I
J:Z=Y
goto K
L:a2=4
goto M
N:ab=aa
goto O
P:a3=2
goto Q
R:a4=ac
goto S
a:return 0
d:g=c
goto b
g: *_i32(a,uint32(l1))=ba
goto d
aX:bv= *_i32(a,uint32(b)+12)
if c<0{goto aY
}
bw=Fn17320(m,bv,ae,c,0,1)
a=m.M
a9=bw
aZ:if a9<0{goto Y
}
ba=ae
goto g
U:ae= *_i32(a,uint32(l1))
if ae==0{goto d
}
if uint32(c)<=uint32(l2){goto aX
}
Fn17928(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn17929(m,9118804,439,8863796)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
a7=0
Fn17930(m,5,129,a7,a7)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
g=d
goto b
V:g=d
goto b
W:a8= -1
goto X
aY:a9= -1
goto aZ
}
func Fn18457(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,b,c,p,q,g,r,h,s,t,f,u,v,w int32
var d,x,i,y,z,A,B,j,C,D,E,F,G,H,k,I int32
var J,K,L,N,O,P,e int32
_,_=y,J
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
b=o-16
m.G0=b
c= *_i32(a,uint32(l0)+12)
if c==0{goto f
}
h= *_i32(a,uint32(l0)+8)
if h&2048!=0{goto g
}
v= *_i32(a,uint32(c))
if v!=256{goto b
}
w= *_i32(a,uint32(c)+24)
if w==0{goto b
}
d= *_i32(a,uint32(c)+20)
if d==0{goto b
}
x= *_i32(a,uint32(d)+100)
if x==0{goto b
}
*_i32(a,uint32(l0)+8)=h|2048
i= *_i32(a,uint32(d)+8)
y=Fn17932(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(c)+24)
B= *_i32(a,uint32(d)+100)
j=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,A,l1,l2,l3,l4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 0<j{goto d
}
D=Fn17934(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto d
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9124258,570,8411232)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(d)+4)
if i!=0{goto h
}
k=9844351
i: *_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=H
Fn17930(m,6,234,8607952,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d:J=Fn17935(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=j
c:m.G0=b+16
return e
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9124258,549,8411232)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=0
Fn17930(m,6,134,g,g)
a=m.M
r=m.ExcPending
if r==0{e= -1
goto c
}
a:return 0
g:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9124258,554,8411232)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=0
Fn17930(m,6,188,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=f
goto c
b:L=Fn18453(m,l0,l3,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L<=0{goto j
}
O=Fn18456(m,l0,l1,l2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=O
goto c
h:k=i
goto i
j:e= -1
goto c
}
func Fn18624(m*base.Module,l0 int32){a:=m.M
var w,x,y,b,c,k,l,z,A,B,d,C,e,n,o,D int32
var E,F,f,G,g,p,q,H,I,J,h,K,i,r,s,L int32
var N,O,j,P,t,u,v,Q,R int32
w=m.G0
x=m.G4
if w-x<65536{goto g
}
y=m.G0
m.G0=y-32
b= *_i32(a,uint32(l0))
if b&49648!=0{goto h
}
if b&2048!=0{goto i
}
if b&12288!=0{goto j
}
if b&1536!=0{goto k
}
if b&6==0{goto a
}
t= *_i32(a,uint32(l0)+20)
if t==0{goto a
}
u= *_i32(a,uint32(l0)+16)
if u==0{goto a
}
v= *_i32(a,uint32(u)+84)
if v!=0{goto l
}
a:R=m.G0
m.G0=R+32
return
g:base.Wasm_trap_unreachable()
for{}
h:c= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+24)
if k==0{d=c
goto c
}
l=0
if c==l{d=l
goto c
}
z= *_i32(a,uint32(c)+104)
m.T0[z].(func(*base.Module,int32))(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(l0)+20)
d=B
c:Fn18644(m,d)
a=m.M
C=m.ExcPending
if C==0{*_i64(a,uint32(l0)+20)=0
goto a
}
b:return
i:e= *_i32(a,uint32(l0)+20)
n= *_i32(a,uint32(l0)+24)
if n==0{f=e
goto d
}
o=0
if e==o{f=o
goto d
}
D= *_i32(a,uint32(e)+36)
m.T0[D].(func(*base.Module,int32))(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
F= *_i32(a,uint32(l0)+20)
f=F
d:Fn18395(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
*_i64(a,uint32(l0)+20)=0
goto a
j:g= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+24)
if p==0{h=g
goto e
}
q=0
if g==q{h=q
goto e
}
H= *_i32(a,uint32(g)+40)
m.T0[H].(func(*base.Module,int32))(m,p)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(l0)+20)
h=J
e:Fn18412(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i64(a,uint32(l0)+20)=0
goto a
k:i= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+24)
if r==0{j=i
goto f
}
s=0
if i==s{j=s
goto f
}
L= *_i32(a,uint32(i)+40)
m.T0[L].(func(*base.Module,int32))(m,r)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
O= *_i32(a,uint32(l0)+20)
j=O
f:Fn17952(m,j)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i64(a,uint32(l0)+20)=0
goto a
l:m.T0[v].(func(*base.Module,int32))(m,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
goto a
goto a
}
func Fn18631(m*base.Module,l0 int32)int32{a:=m.M
var v,w,x,b,f,y,k,z,l,A,B,C,D,E,g,F int32
var n,G,o,H,I,J,K,L,h,N,p,O,q,P,Q,R int32
var S,T,i,U,r,V,s,W,X,Y,Z,aa,d,j,ab,t int32
var ac,u,ad,ae,af,ag,ah,e,c,ai int32
v=m.G0
w=m.G4
if v-w<65536{goto h
}
x=m.G0
m.G0=x-32
b= *_i32(a,uint32(l0))
if b&2048==0{goto c
}
f= *_i32(a,uint32(l0)+20)
if f==0{goto c
}
y= *_i32(a,uint32(f)+48)
if y==0{goto c
}
k= *_i32(a,uint32(f)+12)
if k==0{goto i
}
z= *_i32(a,uint32(k)+108)
l=z
j:A= *_i32(a,uint32(l0)+24)
B= *_i32(a,uint32(l0)+20)
C= *_i32(a,uint32(B)+48)
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,A,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=D
b:ai=m.G0
m.G0=ai+32
return c
h:base.Wasm_trap_unreachable()
for{}
c:if b&49648==0{goto d
}
g= *_i32(a,uint32(l0)+20)
if g==0{goto d
}
F= *_i32(a,uint32(g)+124)
if F==0{goto d
}
n= *_i32(a,uint32(g)+12)
if n==0{goto k
}
G= *_i32(a,uint32(n)+108)
o=G
l:H= *_i32(a,uint32(l0)+24)
I= *_i32(a,uint32(l0)+20)
J= *_i32(a,uint32(I)+124)
K=m.T0[J].(func(*base.Module,int32,int32)int32)(m,H,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=K
goto b
i:l=0
goto j
a:return 0
d:if b&1536==0{goto e
}
h= *_i32(a,uint32(l0)+20)
if h==0{goto e
}
N= *_i32(a,uint32(h)+60)
if N==0{goto e
}
p= *_i32(a,uint32(h)+12)
if p==0{goto m
}
O= *_i32(a,uint32(p)+108)
q=O
n:P= *_i32(a,uint32(l0)+24)
Q= *_i32(a,uint32(l0)+20)
R= *_i32(a,uint32(Q)+60)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,P,q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=S
goto b
k:o=0
goto l
e:if b&6==0{goto f
}
i= *_i32(a,uint32(l0)+16)
if i==0{goto f
}
U= *_i32(a,uint32(i)+76)
if U==0{goto f
}
r= *_i32(a,uint32(i)+20)
if r==0{goto o
}
V= *_i32(a,uint32(r)+108)
s=V
p:W= *_i32(a,uint32(l0)+20)
X= *_i32(a,uint32(l0)+16)
Y= *_i32(a,uint32(X)+76)
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,W,s)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=Z
goto b
m:q=0
goto n
f:d=0
if b&12288==d{e=d
goto g
}
j= *_i32(a,uint32(l0)+20)
if j==0{e=d
goto g
}
ab= *_i32(a,uint32(j)+60)
if ab==0{e=d
goto g
}
t= *_i32(a,uint32(j)+12)
if t==0{goto q
}
ac= *_i32(a,uint32(t)+108)
u=ac
r:ad= *_i32(a,uint32(l0)+24)
ae= *_i32(a,uint32(l0)+20)
af= *_i32(a,uint32(ae)+60)
ag=m.T0[af].(func(*base.Module,int32,int32)int32)(m,ad,u)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
e=ag
g:c=e
goto b
o:s=0
goto p
q:u=0
goto r
}
func Fn19105(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,o,p,i,e,q,r,f,s,b,c,t,u,v,j,w int32
var x,k,y,l,z,g,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,n,S,T,h int32
if l0!=0{goto d
}
d=24236220
e:if l1!=0{goto f
}
p= *_i32(a,uint32(l2)+40)
i=p
e=0
g:if l2==0{goto h
}
q= *_i32(a,uint32(l2)+44)
r= *_i32(a,uint32(q)+4)
f=r
i:s=m.G0
b=s-80
m.G0=b
c=Fn17099(m,24336368)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c==0{goto b
}
u= *_i32(a,uint32(c))
Fn17014(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j= *_i32(a,uint32(d))
if j==0{goto j
}
l=Fn19055(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c))=l
if l==0{goto b
}
g=Fn17099(m,24126376)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+4)=g
if g==0{goto b
}
*_i32(a,uint32(g))=5
B=Fn19957(m,i,d,b,b+76)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto k
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9133752,86,8436405)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
n=0
Fn17930(m,39,102,n,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:Fn19083(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
h=0
c:m.G0=b+80
return h
d:d=l0
goto e
f:o= *_i32(a,uint32(l1)+28)
i=o
e=l1+4
goto g
h:f=0
goto i
a:return 0
j:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9133752,59,8436405)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=0
Fn17930(m,39,120,k,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
k:D= *_i32(a,uint32(b)+76)
E=Fn17049(m,c+8,b,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto b
}
G= *_i32(a,uint32(f)+8)
H= *_i32(a,uint32(f))
I=Fn18001(m,G,H,b,b+76,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto b
}
K= *_i32(a,uint32(b)+76)
L=Fn17049(m,c+24,b,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto b
}
if e==0{h=c
goto c
}
O=Fn17048(m,c+40,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto b
}
h=c
goto c
}
func Fn19558(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,g,b,u,v,k,w,x,i,y,d,h,z,A,B,e int32
var l,n,o,c,p,C,D,E,F,G,H,I,J,j,K,L int32
var q,N,r,O,s,P,Q,R,S,T,f int32
t=m.G0
g=t-16
m.G0=g
b=Fn17054(m,3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b!=0{goto e
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9120965,76,9279238)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=0
Fn17930(m,34,524301,i,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=i
b:m.G0=g+16
return f
f:d=0
g:h=0
if l2==h{e=h
goto c
}
if d<0{e=h
goto c
}
z= *_i32(a,uint32(l2))
if z<=d{e=h
goto c
}
A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(A+d<<2))
e=B
c:l= *_i32(a,uint32(l0)+52)
n= *_i32(a,uint32(l)+4)
if n==0{goto d
}
o= *_i32(a,uint32(e)+4)
c=l
p=n
h:C= *_i32(a,uint32(c+8))
D=Fn37990(m,C,o)
a=m.M
if D!=0{goto i
}
j:F= *_i32(a,uint32(c))
G=Fn17075(m,b,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto k
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9120965,85,9279238)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j=0
Fn17930(m,34,524301,j,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17052(m,b)
a=m.M
L=m.ExcPending
if L==0{f=j
goto b
}
a:return 0
e:if l2==0{goto l
}
v= *_i32(a,uint32(l2))
k=v
m:if 0<k{goto f
}
f=b
goto b
l:k= -1
goto m
d:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9120965,93,9279238)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(e)+4)
*_i32(a,uint32(g))=R
Fn17930(m,34,111,8635152,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17052(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f=0
goto b
n:f=b
goto b
k:N= *_i32(a,uint32(c+4))
if N==0{goto d
}
r=d+1
if l2==0{goto o
}
O= *_i32(a,uint32(l2))
s=O
p:if r<s{d=r
goto g
}
goto n
q:q= *_i32(a,uint32(c+16))
if q!=0{c=c+12
p=q
goto h
}
goto d
i:E=Fn37990(m,p,o)
a=m.M
if E!=0{goto q
}
goto j
o:s= -1
goto p
}
func Fn20019(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,f,n,o,p,q,r,s,g,t,u,v,d,h,w,i int32
var j,x,e,y,z,A,k,B,C,D,E,F,G,l,H,I int32
var J,c int32
b= *_i32(a,uint32(l1))
f=1
switch l0-f{case 0:goto d
default:c=f
case 2:goto f
case 3:goto g
case 14:goto h
case 15:goto i
case 16:goto j
}
c:return c
b:c=1
goto c
j:J= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l3))=J
goto b
i:I= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l3))=I
goto b
h:if b==0{goto e
}
g= *_i32(a,uint32(l3)+56)
t= *_i32(a,uint32(l3)+52)
*_i32(a,uint32(b)+52)=t
u= *_i32(a,uint32(b)+56)
Fn18829(m,u,9124537,146)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=0
*_i32(a,uint32(b)+56)=d
if g==d{goto e
}
h=Fn18840(m,g,9124537,149)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+56)=h
if h==0{c=d
goto c
}
e:i= *_i32(a,uint32(l3)+20)
if i==0{goto b
}
j=Fn20001(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if j==0{goto b
}
e=Fn18599(m,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if e==0{goto k
}
C=Fn20000(m,b+20,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18570(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if C!=0{c=1
goto c
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9124537,81,9140035)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l=0
Fn17930(m,11,786691,l,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
f:p= *_i32(a,uint32(b)+48)
Fn17052(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+56)
Fn18829(m,r,9124537,63)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
d: *_i32(a,uint32(b)+48)=0
goto b
g:n= *_i32(a,uint32(b)+48)
Fn17052(m,n)
a=m.M
o=m.ExcPending
if o==0{goto d
}
a:return 0
k:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9124537,76,9140035)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k=0
Fn17930(m,11,524294,k,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
}
func Fn20173(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,e,j,k,l,n,o int32
var y,z,f,g,A,p,b,B,c,C,d,D,q,E,F,r int64
var G,s,H,t,I,u,J,v,K,w,L,x,N,O,P,Q int64
var R,S,T,U int64
h=int32(*_u8(a,uint32(l0)+15))
i=l1+h&15<<4
y= *_i64(a,uint32(i)+8)
z= *_i64(a,uint32(i))
f=z
e=14
j=h
g=y
for{k=l1+j&-16
A= *_i64(a,uint32(k)+8)
p=4
b=A^(f<<60|int64(uint64(g)>>(uint(p)%64)))
B= *_i64(a,uint32(k))
c=B^int64(uint64(f)>>(uint(p)%64))
C=int64(*_u32(a,uint32(base.I32_wrap_i64(g)&15<<2)+uint32(_consts[122])))
d=c^C<<32
if base.B2i32(e== -1)==0{l=int32(*_u8(a,uint32(l0+e)))
n=15
o=l1+l&n<<4
D= *_i64(a,uint32(o)+8)
q=4
E= *_i64(a,uint32(o))
F=int64(*_u32(a,uint32(base.I32_wrap_i64(b)&n<<2)+uint32(_consts[122])))
f=E^int64(uint64(d)>>(uint(q)%64))^F<<32
e=e-1
j=l
g=D^(c<<60|int64(uint64(b)>>(uint(q)%64)))
continue
}
break
break
}
*_u8(a,uint32(l0)+15)=uint8(b)
*_u8(a,uint32(l0)+7)=uint8(c)
r=8
G=int64(uint64(b)>>(uint(r)%64))
*_u8(a,uint32(l0)+14)=uint8(G)
s=16
H=int64(uint64(b)>>(uint(s)%64))
*_u8(a,uint32(l0)+13)=uint8(H)
t=24
I=int64(uint64(b)>>(uint(t)%64))
*_u8(a,uint32(l0)+12)=uint8(I)
u=32
J=int64(uint64(b)>>(uint(u)%64))
*_u8(a,uint32(l0)+11)=uint8(J)
v=40
K=int64(uint64(b)>>(uint(v)%64))
*_u8(a,uint32(l0)+10)=uint8(K)
w=48
L=int64(uint64(b)>>(uint(w)%64))
*_u8(a,uint32(l0)+9)=uint8(L)
x=56
N=int64(uint64(b)>>(uint(x)%64))
*_u8(a,uint32(l0)+8)=uint8(N)
O=int64(uint64(c)>>(uint(r)%64))
*_u8(a,uint32(l0)+6)=uint8(O)
P=int64(uint64(c)>>(uint(s)%64))
*_u8(a,uint32(l0)+5)=uint8(P)
Q=int64(uint64(c)>>(uint(t)%64))
*_u8(a,uint32(l0)+4)=uint8(Q)
R=int64(uint64(d)>>(uint(u)%64))
*_u8(a,uint32(l0)+3)=uint8(R)
S=int64(uint64(d)>>(uint(v)%64))
*_u8(a,uint32(l0)+2)=uint8(S)
T=int64(uint64(d)>>(uint(w)%64))
*_u8(a,uint32(l0)+1)=uint8(T)
U=int64(uint64(d)>>(uint(x)%64))
*_u8(a,uint32(l0))=uint8(U)
return
}
func Fn20499(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,c,i,j,k,l,n,d,o,p,e,q,r,s,t int32
var f,u,v,w,x,b,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q int32
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+4)
c=4
i=252645135
j=(g^int32(uint32(h)>>(uint(c)%32)))&i
k=j<<(uint(c)%32)^h
l=65535
n=g^j
d=16
o=k&l^int32(uint32(n)>>(uint(d)%32))
p=o^k
e=2
q=o<<(uint(d)%32)^n
r=858993459
s=(int32(uint32(p)>>(uint(e)%32))^q)&r
t=s^q
f=8
u=s<<(uint(e)%32)^p
v=16711935
w=(int32(uint32(t)>>(uint(f)%32))^u)&v
x=w^u
b=1
y=w<<(uint(f)%32)^t
z=1431655765
A=(int32(uint32(x)>>(uint(b)%32))^y)&z
*_i32(a,uint32(l0))=A^y
*_i32(a,uint32(l0)+4)=A<<(uint(b)%32)^x
Fn20498(m,l0,l1,b)
a=m.M
Fn20498(m,l0,l2,0)
a=m.M
Fn20498(m,l0,l3,b)
a=m.M
B= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l0)+4)
D=(B^int32(uint32(C)>>(uint(b)%32)))&z
E=D^B
F=D<<(uint(b)%32)^C
G=(int32(uint32(E)>>(uint(f)%32))^F)&v
H=G^F
I=G<<(uint(f)%32)^E
J=(int32(uint32(H)>>(uint(e)%32))^I)&r
K=J<<(uint(e)%32)^H
L=I^J
N=K&l^int32(uint32(L)>>(uint(d)%32))
O=N^K
P=N<<(uint(d)%32)^L
Q=(int32(uint32(O)>>(uint(c)%32))^P)&i
*_i32(a,uint32(l0))=Q^P
*_i32(a,uint32(l0)+4)=Q<<(uint(c)%32)^O
return
}
func Fn20500(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,i,c,j,k,l,n,o,d,p,q,e,r,s,t int32
var u,f,v,w,x,y,b,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R int32
g=0
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+4)
c=4
j=252645135
k=(h^int32(uint32(i)>>(uint(c)%32)))&j
l=k<<(uint(c)%32)^i
n=65535
o=h^k
d=16
p=l&n^int32(uint32(o)>>(uint(d)%32))
q=p^l
e=2
r=p<<(uint(d)%32)^o
s=858993459
t=(int32(uint32(q)>>(uint(e)%32))^r)&s
u=t^r
f=8
v=t<<(uint(e)%32)^q
w=16711935
x=(int32(uint32(u)>>(uint(f)%32))^v)&w
y=x^v
b=1
z=x<<(uint(f)%32)^u
A=1431655765
B=(int32(uint32(y)>>(uint(b)%32))^z)&A
*_i32(a,uint32(l0))=B^z
*_i32(a,uint32(l0)+4)=B<<(uint(b)%32)^y
Fn20498(m,l0,l3,g)
a=m.M
Fn20498(m,l0,l2,b)
a=m.M
Fn20498(m,l0,l1,g)
a=m.M
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(l0)+4)
E=(C^int32(uint32(D)>>(uint(b)%32)))&A
F=E^C
G=E<<(uint(b)%32)^D
H=(int32(uint32(F)>>(uint(f)%32))^G)&w
I=H^G
J=H<<(uint(f)%32)^F
K=(int32(uint32(I)>>(uint(e)%32))^J)&s
L=K<<(uint(e)%32)^I
N=K^J
O=L&n^int32(uint32(N)>>(uint(d)%32))
P=O^L
Q=O<<(uint(d)%32)^N
R=(int32(uint32(P)>>(uint(c)%32))^Q)&j
*_i32(a,uint32(l0))=R^Q
*_i32(a,uint32(l0)+4)=R<<(uint(c)%32)^P
return
}
func Fn20542(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var o,p,q,r,s,t,g,u,v,w,h,x,y,z,A,B int32
var C,D,i,E,F,G,H,j,k,e,l,n,c,d,f,b int32
var I int32
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
m.G0=q-32
r=int32(*_u8(a,uint32(l0)+80))
if r&8==0{goto f
}
if l5==0{goto g
}
if uint32(l3)<uint32(l5){goto h
}
y= *_i32(a,uint32(l0)+112)
z= *_i32(a,uint32(y)+4)
A=m.T0[z].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,l5)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto i
}
*_i32(a,uint32(l2))=l5
F=int32(*_u8(a,uint32(l0)+80))
if F&2!=0{goto b
}
G= *_i32(a,uint32(l0)+84)
if G==0{goto b
}
H= *_i32(a,uint32(l0)+100)
if H!=0{goto j
}
e=l5
k:l=0
n= *_i32(a,uint32(l0)+104)
if uint32(e)<uint32(n){f=l
goto d
}
c=e-n
*_i32(a,uint32(l2))=c
d= *_i32(a,uint32(l0)+96)
if d==0{goto b
}
if uint32(c)<uint32(d){f=l
goto d
}
*_i32(a,uint32(l2))=c-d
*_i32(a,uint32(l0)+88)=l1+c-d
b:f=1
d:b=f
c:I=m.G0
m.G0=I+32
return b
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9125473,458,8895835)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
Fn17930(m,57,114,g,g)
a=m.M
u=m.ExcPending
if u==0{b=0
goto c
}
a:return 0
g: *_i32(a,uint32(l2))=0
goto b
h:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9125473,468,8895835)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=0
Fn17930(m,57,106,h,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=0
goto c
i:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9125473,473,8895835)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=0
Fn17930(m,57,102,i,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=0
goto c
j:j=int32(*_u8(a,uint32(l1+l5-1)))
if!(uint32(l5)<=uint32(j)){k=l5+(j^ -1)
*_i32(a,uint32(l2))=k
e=k
goto k
}
b=0
goto c
}
func Fn20591(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,d,b,h,e int32
var c,i,j,k,l,n,o,p,q,r,s,t,u,v,w,x int64
var y int64
f=Fn20584(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
if f!=0{d=int32(*_u8(a,uint32(l0)+232))
b=l0+232
c=0
*_i64(a,uint32(b)+4)=c
*_i32(a,uint32(b))=16842816
*_i64(a,uint32(b)+12)=c
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+28)=c
*_i64(a,uint32(b)+36)=c
*_i64(a,uint32(b)+44)=c
*_i64(a,uint32(b)+52)=c
*_i32(a,uint32(b)+60)=0
if d!=0{*_u8(a,uint32(b))=uint8(d)
}else{}
base.MemoryFill(m,l0- -64,int32(0),int32(168))
i= *(*int64)(unsafe.Add(a,_consts[123]))
*_i64(a,uint32(l0)+56)=i
j= *(*int64)(unsafe.Add(a,_consts[124]))
*_i64(a,uint32(l0)+48)=j
k= *(*int64)(unsafe.Add(a,_consts[125]))
*_i64(a,uint32(l0)+40)=k
l= *(*int64)(unsafe.Add(a,_consts[126]))
*_i64(a,uint32(l0)+32)=l
n= *(*int64)(unsafe.Add(a,_consts[127]))
*_i64(a,uint32(l0)+24)=n
o= *(*int64)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(l0)+16)=o
p= *(*int64)(unsafe.Add(a,_consts[129]))
*_i64(a,uint32(l0)+8)=p
q= *(*int64)(unsafe.Add(a,_consts[130]))
*_i64(a,uint32(l0))=q
h=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(l0)+228)=h
r= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=r^7640891576956012808
s= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+8)=s^ -4942790177534073029
t= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+16)=t^4354685564936845355
u= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+24)=u^ -6534734903238641935
v= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+32)=v^5840696475078001361
w= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l0)+40)=w^ -7276294671716946913
x= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l0)+48)=x^2270897969802886507
y= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l0)+56)=y^6620516959819538809
e=1
}else{e=0
}
return e
}
func Fn20689(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,u,k,q,h,l,d,e,v,w,x,r,y,z,A,f int32
var g,s,t,i,j,n,B,C,D,E,o,F,G,H,I,J int32
var p,K,c int32
b=0
u=m.G0
k=u-16
m.G0=k
if l0==b{goto g
}
if l1==0{i=b
j=b
goto d
}
q= *_i32(a,uint32(l1))
if q==0{i=b
j=b
goto d
}
h=q
l=l1
d=b
e=b
h:v=int32(*_u8(a,uint32(h)))
switch v-115{case 0:goto i
default:f=d
g=e
case 5:goto j
}
c:s=l+20
t= *_i32(a,uint32(s))
if t!=0{h=t
l=s
d=f
e=g
goto h
}
i=f
j=g
d:n=1
if i|j==0{c=n
goto b
}
if i==0{goto e
}
B=Fn18902(m,i,64)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto e
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9119672,258,8568663)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o=0
Fn17930(m,57,103,o,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=o
b:m.G0=k+16
return c
g:c=0
goto b
f:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9108902,r,8674360)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(k))=h
Fn17930(m,57,252,9040380,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=0
goto b
j:x=Fn37990(m,8762883,h+1)
a=m.M
if x!=0{f=d
g=e
goto c
}
if e==0{f=d
g=l
goto c
}
r=67
goto f
i:w=Fn37990(m,8873217,h+1)
a=m.M
if w!=0{f=d
g=e
goto c
}
if d==0{f=l
g=e
goto c
}
r=56
goto f
a:return 0
e:if j==0{c=n
goto b
}
G=Fn18902(m,j,64)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{c=n
goto b
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9119672,262,8568663)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
p=0
Fn17930(m,57,103,p,p)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=p
goto b
}
func Fn20735(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E int32
if l1==0{goto d
}
if l2==0{goto b
}
b= *_i32(a,uint32(l2))
if 120<=uint32(b){goto b
}
return 0
c:return 1
a: *_i32(a,uint32(l2))=120
goto c
d:if l2!=0{goto a
}
return 0
b: *_i64(a,uint32(l1))=3564095757214632019
c= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l1)+8)=c
d= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(l1)+12)=d
e= *_i32(a,uint32(l0))
*_i32(a,uint32(l1)+16)=e
f= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+20)=f
g= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+24)=g
h= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+28)=h
i= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+32)=i
j= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+36)=j
k= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+40)=k
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+44)=l
n= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+48)=n
o= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1)+52)=o
p= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l1)+56)=p
q= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+60)=q
r= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l1)+64)=r
s= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l1)+68)=s
t= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+72)=t
u= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l1)+76)=u
v= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l1)+80)=v
w= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l1)+84)=w
x= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l1)+88)=x
y= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l1)+92)=y
z= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l1)+96)=z
A= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l1)+100)=A
B= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l1)+104)=B
C= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l1)+108)=C
D= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(l1)+112)=D
E= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l1)+116)=E
if l2==0{goto c
}
goto a
goto a
}
func Fn20832(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,v,l,p,q,g,e,h,f,i,w,x,y,r,z,A int32
var B,j,c,d,s,t,C,D,E,F,G,n,H,u,I,J int32
var K,L,N,o,O,b int32
k=0
v=m.G0
l=v-16
m.G0=l
if l0==k{b=k
goto b
}
p=1
if l1==0{b=p
goto b
}
q= *_i32(a,uint32(l1))
if q==0{b=p
goto b
}
g=l1
e=0
h=q
f=k
i=k
f:w=int32(*_u8(a,uint32(h)))
switch w-115{case 0:goto g
default:j=e
c=f
d=i
case 5:goto h
}
c:s=g+20
t= *_i32(a,uint32(s))
if t!=0{g=s
e=j
h=t
f=c
i=d
goto f
}
if d==0{goto d
}
C= *_i32(a,uint32(l0)+372)
D=Fn18902(m,d,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto d
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9120309,682,8568896)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=0
Fn17930(m,57,103,n,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=n
b:m.G0=l+16
return b
e:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9109282,r,8675046)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l))=h
Fn17930(m,57,252,9040380,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=0
goto b
h:y=Fn37990(m,8762883,h+1)
a=m.M
if y!=0{j=e
c=f
d=i
goto c
}
if e==0{j=g
c=f
d=g
goto c
}
r=67
goto e
g:x=Fn37990(m,8873217,h+1)
a=m.M
if x!=0{j=e
c=f
d=i
goto c
}
if f==0{j=e
c=g
d=i
goto c
}
r=56
goto e
a:return 0
d:u=1
if c==0{b=u
goto b
}
I= *_i32(a,uint32(l0)+372)
J=Fn18902(m,c,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{b=u
goto b
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9120309,687,8568896)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
o=0
Fn17930(m,57,103,o,o)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=o
goto b
}
func Fn21051(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,c,o,b,p,q,r,s,f,t,u,g,v,w,h,i int32
var x,y,j,z,A,B,k,C,D,E,l,F,d,G,H,n int32
var I int32
e=0
c= *_i32(a,uint32(l0))
o= *_i32(a,uint32(c))
if o== -1330253538{goto e
}
Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9122138,779,8677825)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=0
Fn17930(m,9,116,n,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
e:b=c+4
p= *_i32(a,uint32(b)+4)
switch p-1{case 0:goto f
case 1:goto g
default:}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9122138,802,8677825)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
l=0
Fn17930(m,9,133,l,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return 0
b:return d
c: *_i32(a,uint32(l0))=c+24
d=1
goto b
h:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9122138,796,8677825)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k=0
Fn17930(m,9,131,k,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
d: *_i32(a,uint32(l1))=g
v= *_i32(a,uint32(b)+8)
w= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l2))=w
h= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=h
if 102400<uint32(h){d=e
goto b
}
i= *_i32(a,uint32(l2))
if 10240<uint32(i){d=e
goto b
}
if v==0{goto c
}
if i!=0{goto c
}
Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9122138,813,8677825)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=0
Fn17930(m,9,121,j,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
g:u= *_i32(a,uint32(l1))
if u==0{goto h
}
g=1
goto d
f:q= *_i32(a,uint32(l1))
if q!=1{g=0
goto d
}
Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9122138,789,8677825)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
Fn17930(m,9,132,f,f)
a=m.M
t=m.ExcPending
if t==0{return 0
}
a:return 0
}
func Fn21131(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var p,q,r,b,i,s,t,u,v,w,x,j,k,d,y,z int32
var A,B,C,D,E,F,G,H,l,n,f,I,g,J,K,h int32
var o,L,N,O,e,P,c int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(b)+4)=0
i= -1
*_i32(a,uint32(b))=i
s= *_i32(a,uint32(l6)+8)
if s!=0{goto e
}
if l4==0{goto f
}
D= *_i32(a,uint32(l6)+4)
E=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,D,b+4,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto g
}
G= *_i32(a,uint32(b))
H= *_i32(a,uint32(b)+4)
l=G
n=H
h:f=Fn21387(m,l1,l2,n,l,l5,l6)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if f!=0{goto i
}
h=0
o= *_i32(a,uint32(b)+4)
L= *_i32(a,uint32(b))
switch L-6{case 0:goto j
default:e=h
case 10:goto k
}
c:Fn17071(m,f)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=e
b:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)= -1
if l4!=0{goto l
}
j=i
k=0
m:d=Fn21386(m,l1,l2,k,j,l5,l6)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d==0{goto n
}
A=Fn19132(m,l0,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn19131(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=A
goto b
l:t= *_i32(a,uint32(l6)+4)
u=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,t,b+12,b+8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto o
}
w= *_i32(a,uint32(b)+8)
x= *_i32(a,uint32(b)+12)
j=w
k=x
goto m
a:return 0
o:c=0
goto b
n:Fn19131(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=0
goto b
f:l= -1
n=0
goto h
g:c=0
goto b
i:g=0
J=Fn19121(m,11781,9171829,l0,f,g,g,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=J
goto c
k:Fn17052(m,o)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e=h
goto c
j:Fn17014(m,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=h
goto c
}
func Fn22859(m*base.Module,l0 int64)int32{a:=m.M
var n,o,p,q,d,r,h,s,t,u,b,v,w,x,y,z int32
var e,A,B,C,f,D,E,F,G,c,g,H int32
var i,j,k,l int64
_=B
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
if uint64(l0-2147483392)<18446744071562068225{c=0
goto b
}
q= *(*int32)(unsafe.Add(a,_consts[131]))
if q!=0{goto f
}
E= *(*int32)(unsafe.Add(a,_consts[135]))
F=m.T0[E].(func(*base.Module,int32)int32)(m,base.I32_wrap_i64(l0))
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=F
b:g=c
d:H=m.G0
m.G0=H+32
return g
e:base.Wasm_trap_unreachable()
for{}
f:d=base.I32_wrap_i64(l0)
r= *(*int32)(unsafe.Add(a,_consts[132]))
h=m.T0[r].(func(*base.Module,int32)int32)(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[133]))
if uint32(t)<uint32(d){goto g
}
h:i= *(*int64)(unsafe.Add(a,_consts[134]))
if i<=0{goto c
}
j=base.I64_extend_i32_s(h)
k=int64(*(*uint32)(unsafe.Add(a,_consts[136])))
if i-j<=k{goto i
}
*(*int32)(unsafe.Add(a,_consts[137]))=0
c:u= *(*int32)(unsafe.Add(a,_consts[135]))
b=m.T0[u].(func(*base.Module,int32)int32)(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{c=0
goto b
}
w= *(*int32)(unsafe.Add(a,_consts[138]))
x=m.T0[w].(func(*base.Module,int32)int32)(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[136]))
e=x+z
*(*int32)(unsafe.Add(a,_consts[136]))=e
A= *(*int32)(unsafe.Add(a,_consts[139]))
if uint32(A)<uint32(e){goto j
}
k:B=28166884
C= *(*int32)(unsafe.Add(a,_consts[140]))
f=C+1
*(*int32)(unsafe.Add(a,_consts[140]))=f
D= *(*int32)(unsafe.Add(a,_consts[141]))
if uint32(f)<=uint32(D){goto l
}
*(*int32)(unsafe.Add(a,_consts[141]))=f
g=b
goto d
a:return 0
g: *(*int32)(unsafe.Add(a,_consts[133]))=d
goto h
i: *(*int32)(unsafe.Add(a,_consts[137]))=1
l= *(*int64)(unsafe.Add(a,_consts[142]))
if l==0{goto c
}
if k<l-j{goto c
}
c=0
goto b
j: *(*int32)(unsafe.Add(a,_consts[139]))=e
goto k
l:g=b
goto d
}
func Fn22890(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,o,p,b,q,r,s,t,e,u,c,f,g,h,i,v int32
var w,x,y,z,A,j,B,C,k,D,E,l,d int32
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
b=p-4192
m.G0=b
*_i32(a,uint32(b)+uint32(_consts[143]))=0
*_i64(a,uint32(b)+uint32(_consts[144]))=0
*_i32(a,uint32(b)+uint32(_consts[145]))=l2
*_i32(a,uint32(b)+uint32(_consts[146]))=l3
q=int32(*_u8(a,uint32(l1)))
if q!=47{goto d
}
e:Fn22891(m,b+4172,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j= *_i32(a,uint32(b)+uint32(_consts[143]))
B=0
*_u8(a,uint32(l3+j))=uint8(B)
if 2<=j{goto f
}
g: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=47226
*_i32(a,uint32(b))=8945188
k=14
Fn22847(m,k,9158234,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=k
b:m.G0=b+4192
return d
c:base.Wasm_trap_unreachable()
for{}
d:r= *(*int32)(unsafe.Add(a,_consts[147]))
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,b- -64,4096)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto h
}
Fn22891(m,b+4172,b- -64)
a=m.M
z=m.ExcPending
if z==0{goto e
}
a:return 0
h: *_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=47220
*_i32(a,uint32(b)+48)=8945188
e=14
Fn22847(m,e,9158234,b+48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[102]))
f= *(*int32)(unsafe.Add(a,_consts[148]))
if f==0{goto i
}
h=f
j:if uint32(c)<=76{goto k
}
i=0
l:v=int32(*_u16(a,uint32(i<<1)+uint32(_consts[149])))
w= *_i32(a,uint32(h)+20)
x=Fn37851(m,v+26781896,w)
a=m.M
*_i32(a,uint32(b+32))=x
*_i32(a,uint32(b)+28)=l1
*_i32(a,uint32(b)+24)=8996796
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=47220
Fn22847(m,14,8633691,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=e
goto b
i:g=28255024
*(*int32)(unsafe.Add(a,_consts[148]))=g
h=g
goto j
k:i=c
goto l
m:E= *_i32(a,uint32(b)+uint32(_consts[150]))
if E!=0{goto n
}
l=0
o:d=l
goto b
f:C= *_i32(a,uint32(b)+uint32(_consts[144]))
if C==0{goto m
}
goto g
n:l=512
goto o
}
func Fn23426(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var s,c,d,f,t,u,v,w,x,y,b,z,A,g,B,C int32
var D,h,e,E,F,n,o,i,p,j,G,H,q,k,l,r int32
var I,J,K,L int32
s=m.G0
c=s-16
m.G0=c
d= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+248)
if f==0{goto c
}
t=int32(*_u8(a,uint32(l0)+220))
if t==1{goto c
}
u= *_i32(a,uint32(d)+16)
v=int32(*_u8(a,uint32(d)+180))
w= *_i32(a,uint32(u+v<<4)+4)
x= *_i32(a,uint32(w)+4)
y=int32(*_u8(a,uint32(x)+24))
if y&1!=0{goto c
}
b= *_i32(a,uint32(f)+16)
if b==0{goto e
}
g= *_i32(a,uint32(b))
B= *_i32(a,uint32(b)+4)
if B<=g{goto f
}
*_i32(a,uint32(b))=g+1
h=b+g<<4
*_i32(a,uint32(h+20))=0
*_i64(a,uint32(h+12))=0
*_i32(a,uint32(h+8))=l1
e=b
d: *_i32(a,uint32(f)+16)=e
E= *_i32(a,uint32(l0)+204)
if E!=0{goto g
}
n=l3-l2+1
o=l2
h:i=1
p=n-i
j=o+i
G=int32(*_u8(a,uint32(j)))
H=int32(*_u8(a,uint32(G)+uint32(_consts[151])))
if H&i!=0{n=p
o=j
goto h
}
q=p
k=l3-1
i:l=1
r=q-l
I=int32(*_u8(a,uint32(k)))
J=int32(*_u8(a,uint32(I)+uint32(_consts[151])))
if J&l!=0{q=r
k=k-l
goto i
}
*_i32(a,uint32(c)+12)=r
*_i32(a,uint32(c)+8)=j
Fn23436(m,l0,e,c+8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=c+16
return
c:if l1==0{goto b
}
Fn22853(m,d,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
e:z=Fn23443(m,d,l1)
a=m.M
A=m.ExcPending
if A==0{e=z
goto d
}
a:return
f:C=Fn23509(m,d,b,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=C
goto d
g:Fn23436(m,l0,e,l0+200)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
goto b
}
func Fn23607(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,h,k,l,c,n,o,p,q,r,s,t,u,v,w int32
var x,y,z,A,B,C,D,f,E,e,i,g,j int32
_,_=y,A
d=l1
b= *_i32(a,uint32(l0))
h=int32(*_u16(a,uint32(l0)+146))
if h==0{goto a
}
k= *_i32(a,uint32(l0)+116)
Fn22855(m,k,h*5)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
c= *_i32(a,uint32(l0)+116)
if c==0{goto a
}
if b==0{goto c
}
n= *_i32(a,uint32(b)+356)
if uint32(n)<=uint32(c){goto d
}
o= *_i32(a,uint32(b)+348)
if uint32(o)<=uint32(c){goto f
}
q= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(q){goto d
}
r= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=r
*_i32(a,uint32(b)+336)=c
a: *_u16(a,uint32(l0)+144)=uint16(d)
*_u16(a,uint32(l0)+146)=uint16(d)
f=Fn22872(m,b,base.I64_extend_i32_u(d*200))
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(l0)+116)=f
if d<=0{goto e
}
if f==0{goto e
}
e=f+24
i=d*5+1
g: *_i32(a,uint32(e))=0
*_i32(a,uint32(e-4))=b
g=1
*_u16(a,uint32(e-8))=uint16(g)
j=i-g
if uint32(g)<uint32(j){e=e+40
i=j
goto g
}
e:return
b:return
c:u= *(*int32)(unsafe.Add(a,_consts[131]))
if u!=0{goto h
}
i:C= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[C].(func(*base.Module,int32))(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto a
d:s= *_i32(a,uint32(b)+528)
if s==0{goto c
}
Fn22852(m,b,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
f:p= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=p
*_i32(a,uint32(b)+344)=c
goto a
h:v= *(*int32)(unsafe.Add(a,_consts[138]))
w=m.T0[v].(func(*base.Module,int32)int32)(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y=28166848
z= *(*int32)(unsafe.Add(a,_consts[136]))
*(*int32)(unsafe.Add(a,_consts[136]))=z-w
A=28166884
B= *(*int32)(unsafe.Add(a,_consts[140]))
*(*int32)(unsafe.Add(a,_consts[140]))=B-1
goto i
}
func Fn23644(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,s,c,b,j,t,u,k,l,v,w,x,y,z,A,h int32
var n,B,o,p,C,d,q,D,e,i,E,f,F,G,r int32
_=y
g=0
s=m.G0
c=s-32
m.G0=c
if l1==g{h=g
goto c
}
b=l1
f:j= *_i32(a,uint32(b)+4)
if j&532480==0{goto d
}
if j&524288!=0{goto g
}
u=int32(*_u8(a,uint32(b)))
if u!=114{goto d
}
k=b+12
h:l= *_i32(a,uint32(k))
if l!=0{b=l
goto f
}
h=g
c:n=int32(*_u8(a,uint32(l0)+19))
if n==0{goto i
}
p=n-1
*_u8(a,uint32(l0)+19)=uint8(p)
C= *_i32(a,uint32(l0+p&255<<2)+136)
d=C
j:q=Fn23601(m,l0,h,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if d==q{goto k
}
e=0
if d==e{f=e
goto b
}
i=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(i){f=e
goto b
}
E=i+1
*_u8(a,uint32(l0)+19)=uint8(E)
*_i32(a,uint32(l0+i<<2)+136)=d
f=e
b: *_i32(a,uint32(l2))=f
r=q
l:m.G0=c+32
return r
m: *_i32(a,uint32(l2))=0
F=Fn23647(m,l0,b,-1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
r=F
goto l
n:v=int32(*_u8(a,uint32(l0)+27))
if v&128==0{goto e
}
w=int32(*_u8(a,uint32(b)))
if w==176{goto e
}
*_i32(a,uint32(c)+12)=15580
*_i32(a,uint32(c)+8)=15581
*_i32(a,uint32(c)+4)=l0
x=2
*_u16(a,uint32(c)+24)=uint16(x)
y=Fn23462(m,c+4,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=int32(*_u16(a,uint32(c)+24))
if A!=0{goto m
}
e:h=b
goto c
d:goto n
g:t= *_i32(a,uint32(b)+20)
k=t+8
goto h
a:return 0
i:B= *_i32(a,uint32(l0)+48)
o=B+1
*_i32(a,uint32(l0)+48)=o
d=o
goto j
k:f=d
goto b
}
func Fn23844(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,p,q,b,r int64
var s,t,u,c,i,v,w,o,d,x,y,z,A,f,B,C int32
var D,E,F,g,j,G,e,H,I,J,K int32
var k,L,N,h,l float64
_=A
n=0
s= *_i32(a,uint32(l2))
t=Fn23035(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
switch t-1{case 0:goto f
case 1:goto g
default:}
d:return
g:E= *_i32(a,uint32(l0)+4)
F= *_i32(a,uint32(E)+8)
g= *_i32(a,uint32(l2))
j=int32(*_u16(a,uint32(g)+16))
if j&8!=0{goto h
}
if j&36!=0{goto i
}
if j&18==0{h=float64(0)
goto c
}
N=Fn22865(m,g)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
h=N
c:l=m.T0[F].(func(*base.Module,float64)float64)(m,h)
a=m.M
e= *_i32(a,uint32(l0))
H=int32(*_u8(a,uint32(e)+17))
if H&144!=0{goto j
}
J=1
*_u16(a,uint32(e)+16)=uint16(J)
e:if base.F64_ne(l,l)!=0{goto d
}
K=8
*_u16(a,uint32(e)+16)=uint16(K)
*_f64(a,uint32(e))=l
goto d
f:c= *_i32(a,uint32(l2))
i=int32(*_u16(a,uint32(c)+16))
if i&36!=0{goto k
}
if i&8!=0{goto l
}
if i&18==0{b=n
goto a
}
v= *_i32(a,uint32(c)+8)
if v==0{b=n
goto a
}
w=m.G0
o=16
d=w-o
m.G0=d
*_i64(a,uint32(d)+8)=0
x= *_i32(a,uint32(c)+8)
y= *_i32(a,uint32(c)+12)
z=int32(*_u8(a,uint32(c)+18))
A=Fn23037(m,x,d+8,y,z)
a=m.M
q= *_i64(a,uint32(d)+8)
m.G0=d+o
b=q
a:f= *_i32(a,uint32(l0))
B=int32(*_u8(a,uint32(f)+17))
if B&144!=0{goto m
}
D=4
*_u16(a,uint32(f)+16)=uint16(D)
*_i64(a,uint32(f))=b
return
b:return
k:p= *_i64(a,uint32(c))
b=p
goto a
l:k= *_f64(a,uint32(c))
if base.F64_lt(k,float64(-9.223372036854775e+18))!=0{goto n
}
if base.F64_gt(k,float64(9.223372036854775e+18))!=0{goto o
}
b=base.I64_trunc_sat_f64_s(k)
goto a
n:b=int64(-9223372036854775807-1)
goto a
o:b=9223372036854775807
goto a
m:Fn22916(m,f,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
return
h:L= *_f64(a,uint32(g))
h=L
goto c
i:r= *_i64(a,uint32(g))
h=base.F64_convert_i64_s(r)
goto c
j:Fn22918(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto e
goto e
}
func Fn23871(m*base.Module,l0 int32)int32{a:=m.M
var dD,h,J,bG,bH,aj,d,b,x,dE,bI,ak,dF,bJ,dG,dH int32
var al,dI,dJ,dK,bK,K,bL,dL,bM,dM,dN,dO,dP,dQ,bN,dR int32
var bO,dS,bP,bQ,dT,dU,dV,am,an,dW,ao,bR,ap,dX,bS,bT int32
var aq,dY,ar,L,bU,dZ,d0,bV,d1,d2,as,bW,d3,d4,d5,bX int32
var bY,bZ,N,at,d6,d7,d8,au,av,d9,ea,b0,b1,eb,ec,b2 int32
var aw,b3,ed,ax,ay,ee,ef,az,eg,eh,O,P,y,b4,b5,b6 int32
var ei,b7,aA,z,aB,aC,b8,aD,aE,b9,aF,ca,A,cb,cc,cd int32
var ej,aG,aH,B,ek,aI,el,em,aJ,aK,aL,Q,e,c,C,en int32
var ce,aM,eo,cf,ep,eq,aN,er,es,et,cg,R,ch,eu,ci,ev int32
var ew,ex,ey,ez,cj,eA,ck,eB,cl,cm,eC,eD,eE,aO,aP,eF int32
var aQ,cn,aR,eG,co,cp,aS,eH,aT,S,cq,eI,eJ,cr,eK,eL int32
var aU,cs,eM,eN,eO,ct,cu,cv,T,aV,eP,eQ,eR,aW,aX,eS int32
var eT,cw,cx,eU,eV,cy,aY,cz,eW,aZ,a0,eX,eY,a1,eZ,e0 int32
var U,V,D,cA,cB,cC,e1,cD,a2,E,a3,a4,cE,a5,a6,cF int32
var a7,cG,F,cH,cI,cJ,e2,a8,a9,G,e3,ba,e4,e5,bb,cK int32
var bc,W,cL,cM,bd int32
var X,H,cN,cO,be,cP,Y,cQ,cR,bf,Z,cS,bg,cT,bh,bi int64
var cU,cV,cW,k,r,bj,cX,cY,cZ,bk,bl,aa,bm,c0,c1,i int64
var e6,e7,e8,e9,c2,c3,c4,ab,c5,bn,c6,c7,l,c8,c9,ac int64
var bo,bp,da,bq,s,br,n,db,dc,t,f,ad,I,dd,de,bs int64
var df,ae,dg,dh,bt,af,di,bu,dj,bv,bw,dk,dl,dm,o,u int64
var bx,dn,do,dp,by,bz,ag,bA,dq,dr,j,fa,fb,fc,fd,ds int64
var dt,du,ah,dv,bB,dw,dx,p,dy,dz,ai,bC,bD,dA,bE,v int64
var bF,q,dB,dC,w,g int64
dD=m.G0
h=dD-16
m.G0=h
J=0
U:bG=0
*_i32(a,uint32(h)+12)=bG
bH=l0+J
aj=bG
V:d=aj+bH
b=h+12
X=0
H=1
x=int32(*_u8(a,uint32(d)))
dE=int32(*_u8(a,uint32(x)+uint32(_consts[153])))
switch dE{case 0:goto W
case 1:goto X
case 2,27:l=H
goto e
case 3:goto s
case 4,5:goto Y
case 6:goto Z
case 7:goto aa
case 8:goto ab
case 9:goto ac
case 10:goto ad
case 11:goto ae
case 12:goto af
case 13:goto ag
case 14:goto ah
case 15:goto ai
case 16:goto aj
case 17:goto ak
case 18:goto al
case 19:goto am
case 20:goto an
case 21:goto ao
case 22:goto ap
case 23:goto aq
case 24:goto ar
case 25:goto as
case 26:goto at
default:case 29:goto au
case 30:goto av
}
*_i32(a,uint32(b))=186
c:t=1
g:f=t
a:aJ=aj+base.I32_wrap_i64(f)
aK= *_i32(a,uint32(h)+12)
if aK&-2==184{aj=aJ
goto V
}
if aK==22{goto aw
}
cM=aJ
bd=aK
ax:switch bd-19{case 0,4,5,6,77,95,101,102,104,105,106,107,114:goto m
case 1,2,3,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,96,97,98,99,100,103,108,109,110,111,112,113:goto ay
default:}
if bd==186{goto m
}
ay:J=cM+J
goto U
az:m.G0=h+16
return J
h:ek=int32(*_u8(a,uint32(B&255)+uint32(_consts[151])))
if ek&70==0{t=n
goto g
}
*_i32(a,uint32(b))=186
aI=base.I32_wrap_i64(n)+d+1
db=n
aA:dc=db+1
el=int32(*_u8(a,uint32(aI)))
em=int32(*_u8(a,uint32(el)+uint32(_consts[151])))
if em&70!=0{aI=aI+1
db=dc
goto aA
}
t=dc
goto g
n:O=0
ac=X
P=bQ
y=bP
aB:if uint32((P-58)&255)<=245{goto aC
}
b6=y
aD:ei=int32(*_u8(a,uint32(O+(d+1))))
O=O+1
ac=ac+1
P=ei
y=b6
goto aB
e:az=d+base.I32_wrap_i64(l)
c8=l-1
aE:c9=c8+1
eg=int32(*_u8(a,uint32(az)))
eh=int32(*_u8(a,uint32(eg)+uint32(_consts[151])))
if eh&70!=0{az=az+1
c8=c9
goto aE
}
*_i32(a,uint32(b))=60
f=c9
goto a
t: *_i32(a,uint32(b))=110
goto c
au: *_i32(a,uint32(b))=186
f=0
goto a
av:ee=int32(*_u8(a,uint32(d)+1))
if ee!=187{l=H
goto e
}
ef=int32(*_u8(a,uint32(d)+2))
if ef!=191{l=H
goto e
}
*_i32(a,uint32(b))=184
f=3
goto a
W:ec=int32(*_u8(a,uint32(d)+1))
if ec!=39{l=H
goto e
}
*_i32(a,uint32(b))=155
b2=d+1
c4=1
aF:ab=c4+1
aw=b2+1
b3=int32(*_u8(a,uint32(aw)))
ed=int32(*_u8(a,uint32(b3)+uint32(_consts[151])))
if ed&8!=0{b2=aw
c4=ab
goto aF
}
if b3==39{goto aG
}
aH: *_i32(a,uint32(b))=186
ax=aw
bn=ab
aI:ay=int32(*_u8(a,uint32(ax)))
if ay==0{goto u
}
if ay==39{goto u
}
ax=ax+1
bn=bn+1
goto aI
X:d1=int32(*_u8(a,uint32(d)+1))
d2=int32(*_u8(a,uint32(d1)+uint32(_consts[153])))
if 2<uint32(d2){l=H
goto e
}
as=d+2
c1=1
aJ:i=c1+1
bW=int32(*_u8(a,uint32(as)))
d3=int32(*_u8(a,uint32(bW)+uint32(_consts[153])))
if uint32(d3)<3{as=as+1
c1=i
goto aJ
}
d4=int32(*_u8(a,uint32(bW)+uint32(_consts[151])))
if d4&70!=0{goto aK
}
*_i32(a,uint32(b))=60
d5=int32(*_u8(a,uint32(d+base.I32_wrap_i64(i)-1)))
e6=int64(*_u8(a,uint32(d5)+uint32(_consts[154])))
bX=int32(*_u8(a,uint32(d)))
e7=int64(*_u8(a,uint32(bX)+uint32(_consts[154])))
e8=base.I64_rem_s(i^(e6*3^e7<<2),int64(127))
bY=int32(*_u8(a,uint32(base.I32_wrap_i64(e8))+uint32(_consts[155])))
if bY!=0{goto aL
}
v:f=i
goto a
Y: *_i32(a,uint32(b))=157
bS=int32(*_u8(a,uint32(d)+1))
if bS==0{goto aM
}
bT=bS
k=1
r=X
aN:aq=bT&255
dY=int32(*_u8(a,uint32(aq)+uint32(_consts[151])))
if dY&70!=0{goto aO
}
if aq!=40{goto w
}
if r<=0{goto w
}
ar=d+base.I32_wrap_i64(k)+1
bj=k+1
aP:L=int32(*_u8(a,uint32(ar)))
if L==0{goto aQ
}
cX=bj+1
if L!=41{goto aR
}
aS:if L==41{t=cX
goto g
}
aQ: *_i32(a,uint32(b))=186
f=bj
goto a
Z: *_i32(a,uint32(b))=157
ap=d+1
cV=X
aT:cW=cV+1
dX=int32(*_u8(a,uint32(ap)))
if 246<=uint32((dX-58)&255){ap=ap+1
cV=cW
goto aT
}
t=cW
goto g
aU:ao=d+1
bi=1
aV:bR=int32(*_u8(a,uint32(ao)))
if bR==0{goto aW
}
cU=bi+1
if bR!=93{ao=ao+1
bi=cU
goto aV
}
*_i32(a,uint32(b))=60
f=cU
goto a
s:bP=156
*_i32(a,uint32(b))=bP
bQ=int32(*_u8(a,uint32(d)))
if bQ!=48{goto n
}
dT=int32(*_u8(a,uint32(d)+1))
if dT|32!=120{goto n
}
dU=int32(*_u8(a,uint32(d)+2))
dV=int32(*_u8(a,uint32(dU)+uint32(_consts[151])))
if dV&8==0{goto n
}
am=d+3
bh=3
aX:an=int32(*_u8(a,uint32(am)))
dW=int32(*_u8(a,uint32(an)+uint32(_consts[151])))
if dW&8==0{goto aY
}
aZ:am=am+1
bh=bh+1
goto aX
at:dS=int32(*_u8(a,uint32(d)+1))
if 245<uint32((dS-58)&255){goto s
}
*_i32(a,uint32(b))=142
goto c
a0:if x==39{goto a1
}
*_i32(a,uint32(b))=60
f=Z
goto a
x: *_i32(a,uint32(b))=186
f=cT
goto a
a2:bf=1
bN=bI
a3:if x==bN&255{goto a4
}
cS=bf
a5:bg=cS+1
bO=int32(*_u8(a,uint32(d+base.I32_wrap_i64(bg))))
if bO!=0{bf=bg
bN=bO
goto a3
}
cT=bg
goto x
as: *_i32(a,uint32(b))=115
goto c
ar: *_i32(a,uint32(b))=103
goto c
aq: *_i32(a,uint32(b))=25
goto c
ad:dQ=int32(*_u8(a,uint32(d)+1))
if dQ!=124{goto a6
}
*_i32(a,uint32(b))=112
f=2
goto a
ai:dP=int32(*_u8(a,uint32(d)+1))
if dP!=61{goto a7
}
*_i32(a,uint32(b))=53
f=2
goto a
ag:dO=int32(*_u8(a,uint32(d)+1))
switch dO-61{case 0:goto a8
case 1:goto a9
default:}
*_i32(a,uint32(b))=55
goto c
af:dN=int32(*_u8(a,uint32(d)+1))
switch dN-60{case 0:goto ba
case 1:goto bb
case 2:goto bc
default:}
*_i32(a,uint32(b))=57
goto c
ah: *_i32(a,uint32(b))=54
dM=int32(*_u8(a,uint32(d)+1))
if dM==61{goto bd
}
cR=1
be:f=cR
goto a
ap: *_i32(a,uint32(b))=111
goto c
aj:dK=int32(*_u8(a,uint32(d)+1))
if dK!=42{goto t
}
bK=int32(*_u8(a,uint32(d)+2))
if bK==0{goto t
}
K=d+3
Y=3
bL=bK
bf:if bL&255==42{goto bg
}
bh:bM=int32(*_u8(a,uint32(K)))
if bM==0{cQ=Y
goto y
}
K=K+1
Y=Y+1
bL=bM
goto bf
ao: *_i32(a,uint32(b))=109
goto c
an: *_i32(a,uint32(b))=107
goto c
am: *_i32(a,uint32(b))=1
goto c
al: *_i32(a,uint32(b))=23
goto c
ak: *_i32(a,uint32(b))=22
goto c
ae:dH=int32(*_u8(a,uint32(d)+1))
switch dH-45{case 0:goto bi
default:case 17:goto bj
}
*_i32(a,uint32(b))=108
goto c
aa:ak=d+1
cN=X
bk:cO=cN+1
dF=int32(*_u8(a,uint32(ak)))
bJ=1
dG=int32(*_u8(a,uint32(dF)+uint32(_consts[151])))
if dG&bJ!=0{ak=ak+bJ
cN=cO
goto bk
}
*_i32(a,uint32(b))=184
f=cO
goto a
ab:bI=int32(*_u8(a,uint32(d)+1))
if bI!=0{goto a2
}
cT=1
goto x
ac:if x!=93{goto aU
}
*_i32(a,uint32(b))=60
f=1
goto a
bj: *_i32(a,uint32(b))=113
dJ=int32(*_u8(a,uint32(d)+2))
if dJ==62{goto bl
}
cP=2
bm:f=cP
goto a
bi:al=d+2
be=2
bn:dI=int32(*_u8(a,uint32(al)))
switch dI{case 0,10:goto bo
default:}
al=al+1
be=be+1
goto bn
bo: *_i32(a,uint32(b))=185
f=be
goto a
bl:cP=3
goto bm
y: *_i32(a,uint32(b))=185
f=cQ
goto a
bp:cQ=Y+1
goto y
bg:dL=int32(*_u8(a,uint32(K)))
if dL==47{goto bp
}
goto bh
bd:cR=2
goto be
ba: *_i32(a,uint32(b))=105
f=2
goto a
bc: *_i32(a,uint32(b))=53
f=2
goto a
bb: *_i32(a,uint32(b))=56
f=2
goto a
a9: *_i32(a,uint32(b))=106
f=2
goto a
a8: *_i32(a,uint32(b))=58
f=2
goto a
a7: *_i32(a,uint32(b))=186
goto c
a6: *_i32(a,uint32(b))=104
goto c
a4:Z=bf+1
dR=int32(*_u8(a,uint32(d+base.I32_wrap_i64(Z))))
if dR!=x{goto a0
}
cS=Z
goto a5
a1: *_i32(a,uint32(b))=118
f=Z
goto a
aY:if an!=95{n=bh
B=an
goto h
}
*_i32(a,uint32(b))=183
goto aZ
aW: *_i32(a,uint32(b))=186
f=bi
goto a
z: *_i32(a,uint32(b))=186
f=c0
goto a
aM:c0=1
goto z
bq:if bm!=0{t=aa
goto g
}
c0=aa
goto z
o:goto bq
A:bl=cZ+1
bV=int32(*_u8(a,uint32(d+base.I32_wrap_i64(bl))))
if bV!=0{bT=bV
k=bl
r=bk
goto aN
}
aa=bl
bm=bk
goto o
aO:cZ=k
bk=r+1
goto A
w:if aq!=58{aa=k
bm=r
goto o
}
cY=k+1
d0=int32(*_u8(a,uint32(d+base.I32_wrap_i64(cY))))
if d0!=58{aa=k
bm=r
goto o
}
cZ=cY
bk=r
goto A
aR:bU=1
dZ=int32(*_u8(a,uint32(L)+uint32(_consts[151])))
if dZ&bU==0{ar=ar+bU
bj=cX
goto aP
}
goto aS
aK:l=i+1
goto e
B:eb=int32(*_u8(a,uint32(N)+uint32(_consts[156])))
*_i32(a,uint32(b))=eb
goto v
aL:bZ=bY
br:N=bZ&255
e9=int64(*_u8(a,uint32(N)+uint32(_consts[157])))
if i!=e9{goto k
}
at=int32(*_u16(a,uint32(N<<1)+uint32(_consts[158])))
d6=int32(*_u8(a,uint32(at)+uint32(_consts[159])))
if bX&223!=d6{goto k
}
d7=int32(*_u8(a,uint32(at)+uint32(_consts[160])))
d8=int32(*_u8(a,uint32(d)+1))
if d7!=d8&223{goto k
}
if i<3{goto B
}
c2=i-2
au=d+2
av=at+24560834
bs:d9=int32(*_u8(a,uint32(av)))
ea=int32(*_u8(a,uint32(au)))
if d9!=ea&223{goto k
}
b0=1
c3=c2-1
if c3!=0{c2=c3
au=au+b0
av=av+b0
goto bs
}
goto B
k:b1=int32(*_u8(a,uint32(N)+uint32(_consts[161])))
if b1!=0{bZ=b1
goto br
}
goto v
C:f=c7+c6
goto a
aG:c5=1
if ab&c5==0{c6=ab
c7=c5
goto C
}
goto aH
bt:c6=bn
c7=base.I64_extend_i32_u(base.B2i32(ay!=0))
goto C
u:goto bt
D:if(A|32)&255!=101{n=s
B=A
goto h
}
cc=d+ca
cd=int32(*_u8(a,uint32(cc+1)))
if uint32((cd-58)&255)<=245{goto bu
}
bv:if cb==156{goto bw
}
bx:aG=base.I32_wrap_i64(s)+d+2
br=s+2
by:aH=int32(*_u8(a,uint32(aG)))
if uint32((aH-58)&255)<=245{goto bz
}
bA:aG=aG+1
br=br+1
goto by
E:z=b7
bp=ac
aC=154
aD=y
aA=z
bo=bp
aB=aC
b8=aD
F:if aA==0{goto bB
}
aE=base.I32_wrap_i64(bo)
da=bo
bC:b9=aE+1
bq=da+1
aF=int32(*_u8(a,uint32(aE+(d+1))))
if 245<uint32((aF-58)&255){aE=b9
da=bq
goto bC
}
if aF&255!=95{ca=b9
s=bq
A=aF
cb=b8
goto D
}
z=0
bp=bq
aC=183
aA=z
bo=bp
aB=aC
goto F
bD:b7=1
goto E
aC:b4=P&255
if b4==95{b5=183
*_i32(a,uint32(b))=b5
b6=b5
goto aD
}
if b4!=46{ca=O
s=ac
A=P
cb=y
goto D
}
if y!=156{goto bD
}
b7=0
goto E
bB: *_i32(a,uint32(b))=aB
z=1
aD=aB
aA=z
b8=aD
goto F
bu:switch cd-43{case 0,2:default:n=s
B=A
goto h
}
ej=int32(*_u8(a,uint32(cc+2)))
if uint32((ej-58)&255)<246{n=s
B=A
goto h
}
goto bv
bw: *_i32(a,uint32(b))=154
goto bx
bz:if aH&255==95{*_i32(a,uint32(b))=183
goto bA
}
n=br
B=aH
goto h
m:goto az
aw:aL=aJ
Q=1
bE:e=aL+bH
c=h+12
ad=0
I=1
C=int32(*_u8(a,uint32(e)))
en=int32(*_u8(a,uint32(C)+uint32(_consts[153])))
switch en{case 0:goto bF
case 1:goto bG
case 2,27:p=I
goto f
case 3:goto G
case 4,5:goto bH
case 6:goto bI
case 7:goto bJ
case 8:goto bK
case 9:goto bL
case 10:goto bM
case 11:goto bN
case 12:goto bO
case 13:goto bP
case 14:goto bQ
case 15:goto bR
case 16:goto bS
case 17:goto bT
case 18:goto bU
case 19:goto bV
case 20:goto bW
case 21:goto bX
case 22:goto bY
case 23:goto bZ
case 24:goto b0
case 25:goto b1
case 26:goto b2
default:case 29:goto b3
case 30:goto b4
}
*_i32(a,uint32(c))=186
d:w=1
i:g=w
b:bb= *_i32(a,uint32(h)+12)
switch bb-22{case 0:goto b5
case 1:goto b6
default:}
if bb!=186{bc=bb
W=Q
goto p
}
goto m
b7:cM=cL
bd=bc
goto ax
j:e3=int32(*_u8(a,uint32(G&255)+uint32(_consts[151])))
if e3&70==0{w=q
goto i
}
*_i32(a,uint32(c))=186
ba=base.I32_wrap_i64(q)+e+1
dB=q
b8:dC=dB+1
e4=int32(*_u8(a,uint32(ba)))
e5=int32(*_u8(a,uint32(e4)+uint32(_consts[151])))
if e5&70!=0{ba=ba+1
dB=dC
goto b8
}
w=dC
goto i
q:U=0
ai=ad
V=cm
D=cl
b9:if uint32((V-58)&255)<=245{goto ca
}
cC=D
cb:e1=int32(*_u8(a,uint32(U+(e+1))))
U=U+1
ai=ai+1
V=e1
D=cC
goto b9
f:a1=e+base.I32_wrap_i64(p)
dy=p-1
cc:dz=dy+1
eZ=int32(*_u8(a,uint32(a1)))
e0=int32(*_u8(a,uint32(eZ)+uint32(_consts[151])))
if e0&70!=0{a1=a1+1
dy=dz
goto cc
}
*_i32(a,uint32(c))=60
g=dz
goto b
H: *_i32(a,uint32(c))=110
goto d
b3: *_i32(a,uint32(c))=186
g=0
goto b
b4:eX=int32(*_u8(a,uint32(e)+1))
if eX!=187{p=I
goto f
}
eY=int32(*_u8(a,uint32(e)+2))
if eY!=191{p=I
goto f
}
*_i32(a,uint32(c))=184
g=3
goto b
bF:eV=int32(*_u8(a,uint32(e)+1))
if eV!=39{p=I
goto f
}
*_i32(a,uint32(c))=155
cy=e+1
du=1
cd:ah=du+1
aY=cy+1
cz=int32(*_u8(a,uint32(aY)))
eW=int32(*_u8(a,uint32(cz)+uint32(_consts[151])))
if eW&8!=0{cy=aY
du=ah
goto cd
}
if cz==39{goto ce
}
cf: *_i32(a,uint32(c))=186
aZ=aY
bB=ah
cg:a0=int32(*_u8(a,uint32(aZ)))
if a0==0{goto I
}
if a0==39{goto I
}
aZ=aZ+1
bB=bB+1
goto cg
bG:eK=int32(*_u8(a,uint32(e)+1))
eL=int32(*_u8(a,uint32(eK)+uint32(_consts[153])))
if 2<uint32(eL){p=I
goto f
}
aU=e+2
dr=1
ch:j=dr+1
cs=int32(*_u8(a,uint32(aU)))
eM=int32(*_u8(a,uint32(cs)+uint32(_consts[153])))
if uint32(eM)<3{aU=aU+1
dr=j
goto ch
}
eN=int32(*_u8(a,uint32(cs)+uint32(_consts[151])))
if eN&70!=0{goto ci
}
*_i32(a,uint32(c))=60
eO=int32(*_u8(a,uint32(e+base.I32_wrap_i64(j)-1)))
fa=int64(*_u8(a,uint32(eO)+uint32(_consts[154])))
ct=int32(*_u8(a,uint32(e)))
fb=int64(*_u8(a,uint32(ct)+uint32(_consts[154])))
fc=base.I64_rem_s(j^(fa*3^fb<<2),int64(127))
cu=int32(*_u8(a,uint32(base.I32_wrap_i64(fc))+uint32(_consts[155])))
if cu!=0{goto cj
}
J:g=j
goto b
bH: *_i32(a,uint32(c))=157
co=int32(*_u8(a,uint32(e)+1))
if co==0{goto ck
}
cp=co
o=1
u=ad
cl:aS=cp&255
eH=int32(*_u8(a,uint32(aS)+uint32(_consts[151])))
if eH&70!=0{goto cm
}
if aS!=40{goto K
}
if u<=0{goto K
}
aT=e+base.I32_wrap_i64(o)+1
bx=o+1
cn:S=int32(*_u8(a,uint32(aT)))
if S==0{goto co
}
dn=bx+1
if S!=41{goto cp
}
cq:if S==41{w=dn
goto i
}
co: *_i32(a,uint32(c))=186
g=bx
goto b
bI: *_i32(a,uint32(c))=157
aR=e+1
dl=ad
cr:dm=dl+1
eG=int32(*_u8(a,uint32(aR)))
if 246<=uint32((eG-58)&255){aR=aR+1
dl=dm
goto cr
}
w=dm
goto i
cs:aQ=e+1
bw=1
ct:cn=int32(*_u8(a,uint32(aQ)))
if cn==0{goto cu
}
dk=bw+1
if cn!=93{aQ=aQ+1
bw=dk
goto ct
}
*_i32(a,uint32(c))=60
g=dk
goto b
G:cl=156
*_i32(a,uint32(c))=cl
cm=int32(*_u8(a,uint32(e)))
if cm!=48{goto q
}
eC=int32(*_u8(a,uint32(e)+1))
if eC|32!=120{goto q
}
eD=int32(*_u8(a,uint32(e)+2))
eE=int32(*_u8(a,uint32(eD)+uint32(_consts[151])))
if eE&8==0{goto q
}
aO=e+3
bv=3
cv:aP=int32(*_u8(a,uint32(aO)))
eF=int32(*_u8(a,uint32(aP)+uint32(_consts[151])))
if eF&8==0{goto cw
}
cx:aO=aO+1
bv=bv+1
goto cv
b2:eB=int32(*_u8(a,uint32(e)+1))
if 245<uint32((eB-58)&255){goto G
}
*_i32(a,uint32(c))=142
goto d
cy:if C==39{goto cz
}
*_i32(a,uint32(c))=60
g=af
goto b
L: *_i32(a,uint32(c))=186
g=dj
goto b
cA:bt=1
cj=ce
cB:if C==cj&255{goto cC
}
di=bt
cD:bu=di+1
ck=int32(*_u8(a,uint32(e+base.I32_wrap_i64(bu))))
if ck!=0{bt=bu
cj=ck
goto cB
}
dj=bu
goto L
b1: *_i32(a,uint32(c))=115
goto d
b0: *_i32(a,uint32(c))=103
goto d
bZ: *_i32(a,uint32(c))=25
goto d
bM:ez=int32(*_u8(a,uint32(e)+1))
if ez!=124{goto cE
}
*_i32(a,uint32(c))=112
g=2
goto b
bR:ey=int32(*_u8(a,uint32(e)+1))
if ey!=61{goto cF
}
*_i32(a,uint32(c))=53
g=2
goto b
bP:ex=int32(*_u8(a,uint32(e)+1))
switch ex-61{case 0:goto cG
case 1:goto cH
default:}
*_i32(a,uint32(c))=55
goto d
bO:ew=int32(*_u8(a,uint32(e)+1))
switch ew-60{case 0:goto cI
case 1:goto cJ
case 2:goto cK
default:}
*_i32(a,uint32(c))=57
goto d
bQ: *_i32(a,uint32(c))=54
ev=int32(*_u8(a,uint32(e)+1))
if ev==61{goto cL
}
dh=1
cM:g=dh
goto b
bY: *_i32(a,uint32(c))=111
goto d
bS:et=int32(*_u8(a,uint32(e)+1))
if et!=42{goto H
}
cg=int32(*_u8(a,uint32(e)+2))
if cg==0{goto H
}
R=e+3
ae=3
ch=cg
cN:if ch&255==42{goto cO
}
cP:ci=int32(*_u8(a,uint32(R)))
if ci==0{dg=ae
goto M
}
R=R+1
ae=ae+1
ch=ci
goto cN
bX: *_i32(a,uint32(c))=109
goto d
bW: *_i32(a,uint32(c))=107
goto d
bV: *_i32(a,uint32(c))=1
goto d
bU: *_i32(a,uint32(c))=23
goto d
bT: *_i32(a,uint32(c))=22
goto d
bN:eq=int32(*_u8(a,uint32(e)+1))
switch eq-45{case 0:goto cQ
default:case 17:goto cR
}
*_i32(a,uint32(c))=108
goto d
bJ:aM=e+1
dd=ad
cS:de=dd+1
eo=int32(*_u8(a,uint32(aM)))
cf=1
ep=int32(*_u8(a,uint32(eo)+uint32(_consts[151])))
if ep&cf!=0{aM=aM+cf
dd=de
goto cS
}
*_i32(a,uint32(c))=184
g=de
goto b
bK:ce=int32(*_u8(a,uint32(e)+1))
if ce!=0{goto cA
}
dj=1
goto L
bL:if C!=93{goto cs
}
*_i32(a,uint32(c))=60
g=1
goto b
cR: *_i32(a,uint32(c))=113
es=int32(*_u8(a,uint32(e)+2))
if es==62{goto cT
}
df=2
cU:g=df
goto b
cQ:aN=e+2
bs=2
cV:er=int32(*_u8(a,uint32(aN)))
switch er{case 0,10:goto cW
default:}
aN=aN+1
bs=bs+1
goto cV
cW: *_i32(a,uint32(c))=185
g=bs
goto b
cT:df=3
goto cU
M: *_i32(a,uint32(c))=185
g=dg
goto b
cX:dg=ae+1
goto M
cO:eu=int32(*_u8(a,uint32(R)))
if eu==47{goto cX
}
goto cP
cL:dh=2
goto cM
cI: *_i32(a,uint32(c))=105
g=2
goto b
cK: *_i32(a,uint32(c))=53
g=2
goto b
cJ: *_i32(a,uint32(c))=56
g=2
goto b
cH: *_i32(a,uint32(c))=106
g=2
goto b
cG: *_i32(a,uint32(c))=58
g=2
goto b
cF: *_i32(a,uint32(c))=186
goto d
cE: *_i32(a,uint32(c))=104
goto d
cC:af=bt+1
eA=int32(*_u8(a,uint32(e+base.I32_wrap_i64(af))))
if eA!=C{goto cy
}
di=af
goto cD
cz: *_i32(a,uint32(c))=118
g=af
goto b
cw:if aP!=95{q=bv
G=aP
goto j
}
*_i32(a,uint32(c))=183
goto cx
cu: *_i32(a,uint32(c))=186
g=bw
goto b
N: *_i32(a,uint32(c))=186
g=dq
goto b
ck:dq=1
goto N
cY:if bA!=0{w=ag
goto i
}
dq=ag
goto N
r:goto cY
O:bz=dp+1
cr=int32(*_u8(a,uint32(e+base.I32_wrap_i64(bz))))
if cr!=0{cp=cr
o=bz
u=by
goto cl
}
ag=bz
bA=by
goto r
cm:dp=o
by=u+1
goto O
K:if aS!=58{ag=o
bA=u
goto r
}
do=o+1
eJ=int32(*_u8(a,uint32(e+base.I32_wrap_i64(do))))
if eJ!=58{ag=o
bA=u
goto r
}
dp=do
by=u
goto O
cp:cq=1
eI=int32(*_u8(a,uint32(S)+uint32(_consts[151])))
if eI&cq==0{aT=aT+cq
bx=dn
goto cn
}
goto cq
ci:p=j+1
goto f
P:eU=int32(*_u8(a,uint32(T)+uint32(_consts[156])))
*_i32(a,uint32(c))=eU
goto J
cj:cv=cu
cZ:T=cv&255
fd=int64(*_u8(a,uint32(T)+uint32(_consts[157])))
if j!=fd{goto l
}
aV=int32(*_u16(a,uint32(T<<1)+uint32(_consts[158])))
eP=int32(*_u8(a,uint32(aV)+uint32(_consts[159])))
if ct&223!=eP{goto l
}
eQ=int32(*_u8(a,uint32(aV)+uint32(_consts[160])))
eR=int32(*_u8(a,uint32(e)+1))
if eQ!=eR&223{goto l
}
if j<3{goto P
}
ds=j-2
aW=e+2
aX=aV+24560834
c0:eS=int32(*_u8(a,uint32(aX)))
eT=int32(*_u8(a,uint32(aW)))
if eS!=eT&223{goto l
}
cw=1
dt=ds-1
if dt!=0{ds=dt
aW=aW+cw
aX=aX+cw
goto c0
}
goto P
l:cx=int32(*_u8(a,uint32(T)+uint32(_consts[161])))
if cx!=0{cv=cx
goto cZ
}
goto J
Q:g=dx+dw
goto b
ce:dv=1
if ah&dv==0{dw=ah
dx=dv
goto Q
}
goto cf
c1:dw=bB
dx=base.I64_extend_i32_u(base.B2i32(a0!=0))
goto Q
I:goto c1
R:if(F|32)&255!=101{q=v
G=F
goto j
}
cI=e+cG
cJ=int32(*_u8(a,uint32(cI+1)))
if uint32((cJ-58)&255)<=245{goto c2
}
c3:if cH==156{goto c4
}
c5:a8=base.I32_wrap_i64(v)+e+2
bF=v+2
c6:a9=int32(*_u8(a,uint32(a8)))
if uint32((a9-58)&255)<=245{goto c7
}
c8:a8=a8+1
bF=bF+1
goto c6
S:E=cD
bD=ai
a4=154
a5=D
a2=E
bC=bD
a3=a4
cE=a5
T:if a2==0{goto c9
}
a6=base.I32_wrap_i64(bC)
dA=bC
da:cF=a6+1
bE=dA+1
a7=int32(*_u8(a,uint32(a6+(e+1))))
if 245<uint32((a7-58)&255){a6=cF
dA=bE
goto da
}
if a7&255!=95{cG=cF
v=bE
F=a7
cH=cE
goto R
}
E=0
bD=bE
a4=183
a2=E
bC=bD
a3=a4
goto T
db:cD=1
goto S
ca:cA=V&255
if cA==95{cB=183
*_i32(a,uint32(c))=cB
cC=cB
goto cb
}
if cA!=46{cG=U
v=ai
F=V
cH=D
goto R
}
if D!=156{goto db
}
cD=0
goto S
c9: *_i32(a,uint32(c))=a3
E=1
a5=a3
a2=E
cE=a5
goto T
c2:switch cJ-43{case 0,2:default:q=v
G=F
goto j
}
e2=int32(*_u8(a,uint32(cI+2)))
if uint32((e2-58)&255)<246{q=v
G=F
goto j
}
goto c3
c4: *_i32(a,uint32(c))=154
goto c5
c7:if a9&255==95{*_i32(a,uint32(c))=183
goto c8
}
q=bF
G=a9
goto j
p:cL=aL+base.I32_wrap_i64(g)
if 0<W{aL=cL
Q=W
goto bE
}
goto b7
b6:cK=22
*_i32(a,uint32(h)+12)=cK
bc=cK
W=Q-1
goto p
b5:bc=22
W=Q+1
goto p
}
func Fn24115(m*base.Module,l0 int32,l1 int32){a:=m.M
var an,ao,ap,A,B,q,b,C,D,h,aq,E,F,G,H,ar int32
var as,d,i,at,I,j,au,k,av,r,s,t,aw,ax,J,K int32
var ay,az,L,u,N,O,e,aA,P,aB,aC,aD,Q,c,aE,R int32
var S,l,aF,T,U,V,W,aG,aH,f,n,aI,X,o,aJ,p int32
var aK,v,w,x,aL,aM,Y,Z,aN,aO,aa,y,ab,ac,g,ad int32
var aP,aQ,aR,ae,af,ag,aS,aT,z,ah,ai,aU,aV,aW,aX,aY int32
var aZ,a0,a1,a2,a3,a4,a5 int32
var aj,ak,al,am,a6 int64
an=m.G0
ao=m.G4
if an-ao<65536{goto i
}
ap=m.G0
m.G0=ap-32
A= *_i32(a,uint32(l1)+52)
if 2<=A{goto j
}
k:ag=l1+80
aS= *_i32(a,uint32(l1)+72)
aT=int32(*_u16(a,uint32(aS)+4))
z=ag+aT*104
a6= *_i64(a,uint32(z)+88)
*_i64(a,uint32(l1)+64)=a6
ah= *_i32(a,uint32(z)+12)
ai=0
*_u8(a,uint32(l1)+16)=uint8(base.B2i32(ah==ai))
aU=int32(*_u8(a,uint32(l1)+60))
if aU==ai{goto b
}
aV= *_i32(a,uint32(l0)+44)
if aV!=0{goto b
}
if ah==0{goto b
}
aW= *_i32(a,uint32(z)+96)
if aW==0{goto l
}
b:aX=Fn24091(m,l1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{goto m
}
l:Fn24078(m,l0,l1,0,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
n:a5=m.G0
m.G0=a5+32
return
i:base.Wasm_trap_unreachable()
for{}
j:B=l1+80
q=A
o:b=q-1
C= *_i32(a,uint32(l1)+72)
D=2
h=C+b<<(uint(D)%32)
aq= *_i32(a,uint32(l1)+52)
E=base.I32_div_s(aq,D)
if E<=b{goto p
}
H=C+b<<3
ar=int32(*_u16(a,uint32(H)+4))
as=int32(*_u16(a,uint32(H)))
d=ar
i=as
q:at=0
*_u8(a,uint32(h)+2)=uint8(at)
I=l1+80
j=I+i*104
au= *_i32(a,uint32(j)+12)
if au!=0{goto r
}
O=d
s: *_u16(a,uint32(h))=uint16(O)
e=0
d:if e==0{goto c
}
aA= *_i32(a,uint32(l0)+44)
if aA==0{goto t
}
u:aD= *_i32(a,uint32(l1)+52)
Q=base.I32_div_s(aD+e,int32(2))
if Q<b{goto c
}
c=Q
v:aE= *_i32(a,uint32(l0)+44)
if aE!=0{goto c
}
R= *_i32(a,uint32(l1)+72)
S=2
l=R+c<<(uint(S)%32)
aF= *_i32(a,uint32(l1)+52)
T=base.I32_div_s(aF,S)
if T<=c{goto w
}
W=R+c<<3
aG=int32(*_u16(a,uint32(W)+4))
aH=int32(*_u16(a,uint32(W)))
f=aG
n=aH
x:aI=0
*_u8(a,uint32(l)+2)=uint8(aI)
X=l1+80
o=X+n*104
aJ= *_i32(a,uint32(o)+12)
if aJ!=0{goto y
}
ac=f
z: *_u16(a,uint32(l))=uint16(ac)
g=0
e:if g!=0{goto A
}
ae=c
B:af=base.I32_div_s(ae,int32(2))
if b<=af{c=af
goto v
}
c:if 2<q{q=b
goto o
}
goto k
p:F=1
G=(b-E)<<(uint(F)%32)
d=G|F
i=G
goto q
r:k=I+d*104
av= *_i32(a,uint32(k)+12)
if av==0{goto C
}
r= *_i32(a,uint32(j)+76)
s= *_i32(a,uint32(k)+76)
if r<s{goto D
}
t=s
E:if 0<t{goto F
}
G:K=r-s
if K!=0{u=K
goto f
}
ay=1
*_u8(a,uint32(h)+2)=uint8(ay)
aj= *_i64(a,uint32(j)+88)
ak= *_i64(a,uint32(k)+88)
if aj==ak{goto H
}
az= *_i32(a,uint32(l1)+56)
if az==base.B2i32(ak<aj){goto I
}
L=1
J:u=L
f:if u<0{goto K
}
N=d
L:O=N
goto s
C: *_u16(a,uint32(h))=uint16(i)
e=0
goto d
D:t=r
goto E
F:aw= *_i32(a,uint32(j)+72)
ax= *_i32(a,uint32(k)+72)
J=Fn37983(m,aw,ax,t)
a=m.M
if J!=0{u=J
goto f
}
goto G
H:e=d
goto d
I:L= -1
goto J
K:N=i
goto L
t:P=B+e*104
aB= *_i32(a,uint32(P)+36)
m.T0[aB].(func(*base.Module,int32,int32,int32))(m,l0,P,0)
a=m.M
aC=m.ExcPending
if aC==0{goto u
}
a:return
w:U=1
V=(c-T)<<(uint(U)%32)
f=V|U
n=V
goto x
y:p=X+f*104
aK= *_i32(a,uint32(p)+12)
if aK==0{goto M
}
v= *_i32(a,uint32(o)+76)
w= *_i32(a,uint32(p)+76)
if v<w{goto N
}
x=w
O:if 0<x{goto P
}
Q:Z=v-w
if Z!=0{y=Z
goto g
}
aN=1
*_u8(a,uint32(l)+2)=uint8(aN)
al= *_i64(a,uint32(o)+88)
am= *_i64(a,uint32(p)+88)
if al==am{goto R
}
aO= *_i32(a,uint32(l1)+56)
if aO==base.B2i32(am<al){goto S
}
aa=1
T:y=aa
g:if y<0{goto U
}
ab=f
V:ac=ab
goto z
M: *_u16(a,uint32(l))=uint16(n)
g=0
goto e
N:x=v
goto O
P:aL= *_i32(a,uint32(o)+72)
aM= *_i32(a,uint32(p)+72)
Y=Fn37983(m,aL,aM,x)
a=m.M
if Y!=0{y=Y
goto g
}
goto Q
R:g=f
goto e
S:aa= -1
goto T
U:ab=n
goto V
A:ad=B+g*104
aP= *_i32(a,uint32(ad)+36)
m.T0[aP].(func(*base.Module,int32,int32,int32))(m,l0,ad,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(l1)+52)
ae=aR+g
goto B
m:a0=int32(*_u8(a,uint32(l1)+16))
if a0==0{goto W
}
h:goto n
W:a1= *_i32(a,uint32(l1)+72)
a2=int32(*_u16(a,uint32(a1)+4))
a3= *_i32(a,uint32(l1)+48)
m.T0[a3].(func(*base.Module,int32,int32))(m,l1,ag+a2*104)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto h
goto h
}
func Fn24212(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,k,l,n,b,o,p,f,q,g,r,h,s,t,u,v int32
var w,c,x,y,i,z,j,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,d int32
_,_=G,I
e=0
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
b=n-112
m.G0=b
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=0
o=Fn22857(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto f
}
y= *_i32(a,uint32(l0)+40)
if y!=0{d=e
goto b
}
i=l0+40
g: *_i32(a,uint32(i))=7
d=e
b:m.G0=b+112
return d
e:base.Wasm_trap_unreachable()
for{}
d:C= *(*int32)(unsafe.Add(a,_consts[131]))
if C!=0{goto h
}
i:K= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[K].(func(*base.Module,int32))(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b))
d=N
goto b
j:z= *_i32(a,uint32(l0))
j=0
A=Fn22900(m,z,c,-1,128,j,b,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+40)=A
goto d
k:if c!=0{goto d
}
d=e
goto b
a:return 0
f:f=0
*_u16(a,uint32(b)+28)=uint16(f)
*_i32(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=4294967296000000070
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+12)=b+32
Fn22862(m,b+8,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g= *_i32(a,uint32(b)+12)
if g==0{goto c
}
r= *_i32(a,uint32(b)+24)
h=0
*_u8(a,uint32(g+r))=uint8(h)
s= *_i32(a,uint32(b)+20)
if s==h{goto c
}
t=int32(*_u8(a,uint32(b)+29))
if t&4!=0{goto c
}
u=Fn22875(m,b+8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=u
l:x= *_i32(a,uint32(l0)+40)
if x!=0{goto k
}
if c!=0{goto j
}
i=l0+40
goto g
c:w= *_i32(a,uint32(b)+12)
c=w
goto l
h:D= *(*int32)(unsafe.Add(a,_consts[138]))
E=m.T0[D].(func(*base.Module,int32)int32)(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=28166848
H= *(*int32)(unsafe.Add(a,_consts[136]))
*(*int32)(unsafe.Add(a,_consts[136]))=H-E
I=28166884
J= *(*int32)(unsafe.Add(a,_consts[140]))
*(*int32)(unsafe.Add(a,_consts[140]))=J-1
goto i
}
func Fn24357(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,c,b,i,j,k,l,n,e,o,p,f,q,r,s,t int32
var u,v,w,x,g,y,d,z,A,B int32
var C,D int64
h=m.G0
c=h-16
m.G0=c
b= *_i32(a,uint32(l0)+8)
switch l2-256{case 0:goto c
case 1:goto d
case 2:goto a
case 3:goto e
default:}
if l2!=4{goto a
}
v=int32(*_u8(a,uint32(l0)+17))
if v&1==0{goto a
}
w=int32(*_u8(a,uint32(l0)+16))
if w!=0{goto a
}
base.MemoryCopy(m,l1+2176,b+164,int32(98))
a:m.G0=c+16
return 0
e:x=int32(*_u8(a,uint32(l0)+17))
if x&1==0{goto a
}
g=int32(*_u8(a,uint32(b)+317))
if g&32!=0{goto a
}
y=int32(*_u8(a,uint32(b)+316))
if y&254==4{goto f
}
d=b+280
g:C= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=C
D= *_i64(a,uint32(d))
*_i64(a,uint32(c))=D
Fn24811(m,l1,5,c)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A=int32(*_u8(a,uint32(b)+317))
B=A|32
*_u8(a,uint32(b)+317)=uint8(B)
goto a
d: *_i32(a,uint32(b)+160)= -1
goto a
c:i= *_i32(a,uint32(l0)+12)
j=int32(*_i8(a,uint32(l0)+16))
k= *_i32(a,uint32(b)+160)
*_i32(a,uint32(i+j<<2+216))=k
Fn24352(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n=int32(*_u8(a,uint32(l0)+16))
if n==0{goto h
}
i:q=int32(*_u8(a,uint32(b)+317))
r=q|16
*_u8(a,uint32(b)+317)=uint8(r)
s=int32(*_u8(a,uint32(l0)+17))
if s&1==0{goto a
}
t=int32(*_u8(a,uint32(l0)+16))
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,l1+2176,u+164,int32(98))
goto a
b:return 0
h:e= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(e)+440)
p= *_i32(a,uint32(b)+16)
if p==2{goto j
}
f=0
k: *_i32(a,uint32(e)+440)=o&-33|f
goto i
j:f=32
goto k
f:if g&1==0{goto a
}
d=b+296
goto g
}
func Fn24963(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var t,B,C,D,E,F,h,G,H,d,I,i,j,J,K,k int64
var u,v,L,l,w,n,e,o,x,y,p,q,z,N,r,O int64
var A,P,f,Q,R,s,S,T,g,U,c int64
var V,b,W,X int32
t=0
V=int32(*_u8(a,uint32(l0)+72))
if V&1!=0{c=t
goto a
}
B= *_i64(a,uint32(l0)+16)
if B==0{c=t
goto a
}
b=l0+56
C= *_i64(a,uint32(l0)+56)
D= *_i64(a,uint32(l1))
if C==D{goto f
}
g:E= *_i64(a,uint32(l1))
F= *_i64(a,uint32(b))
h=E-F
if 9223372036853<h{goto h
}
if h< -9223372036853{goto i
}
G=int64(*_i32(a,uint32(l1)+8))
H=int64(*_i32(a,uint32(b)+8))
d=G+h*1000000-H
c:if d<0{goto b
}
I= *_i64(a,uint32(l0)+48)
i=I+d
j= *_i64(a,uint32(l0)+32)
if i<j{goto b
}
J= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=J
K= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=K
k=base.I64_div_s(i,j)
*_i64(a,uint32(l0)+48)=i-k*j
u=9223372036854775807
v= *_i64(a,uint32(l0)+16)
L=base.I64_div_s(u,k)
if L<v{goto j
}
l=v*k
k:w= *_i64(a,uint32(l0)+40)
n=l+w
if base.B2i32(w<0)^base.B2i32(n<l)!=0{goto l
}
e=n
m:o= *_i64(a,uint32(l0)+24)
if e<o{goto n
}
x=o
o:if o==0{goto p
}
y=x
q: *_i64(a,uint32(l0)+40)=y
b:p=0
q= *_i64(a,uint32(l0)+40)
if p<q{c=p
goto a
}
z= *_i64(a,uint32(l0)+32)
N= *_i64(a,uint32(l0)+48)
r=z-N
if 0<=q{f=r
goto d
}
O= *_i64(a,uint32(l0)+16)
A=base.I64_div_s(q*-100,O)
if A==0{f=r
goto d
}
P=base.I64_div_s(A*z,int64(100))
f=P+r
d:Q= *_i64(a,uint32(l1))
R= *_i64(a,uint32(b))
s=Q-R
if 9223372036853<s{goto r
}
if s< -9223372036853{goto s
}
S=int64(*_i32(a,uint32(l1)+8))
T=int64(*_i32(a,uint32(b)+8))
g=S+s*1000000-T
e:if f<=g{c=p
goto a
}
U=base.I64_div_u_s(f-g+999,int64(1000))
c=U
a:return c
f:W= *_i32(a,uint32(l0)+64)
X= *_i32(a,uint32(l1)+8)
if W==X{goto b
}
goto g
h:d=9223372036854775807
goto c
i:d=int64(-9223372036854775807-1)
goto c
j:l=u
goto k
l:e=n>>63^int64(-9223372036854775807-1)
goto m
n:x=e
goto o
p:y=e
goto q
r:g=9223372036854775807
goto e
s:g=int64(-9223372036854775807-1)
goto e
}
func Fn25084(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,c,k,l,n,o,p,f,q,g,r,s,t,u,v int32
var h,w,x,y,d,z,i,A,B,C,D,e int32
j=m.G0
b=j-32
m.G0=b
c=Fn25192(m,l1,8746156)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if c==0{goto e
}
if l2!=0{goto d
}
l=int32(*_u8(a,uint32(l1)+440))
if l&128==0{goto d
}
n= *_i32(a,uint32(c)+8)
if n!=0{goto d
}
*_i32(a,uint32(b)+16)=9191912
o=Fn24833(m,l0,c,8635152,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
if o!=0{goto d
}
if l0==0{goto a
}
f= *_i32(a,uint32(c)+108)
if f==12{goto a
}
q=int32(*_u8(a,uint32(l0)+1075))
if q&64==0{goto a
}
g= *_i32(a,uint32(l0)+2064)
if g!=0{goto f
}
t= *(*int32)(unsafe.Add(a,_consts[162]))
if t<=0{goto a
}
g: *_i32(a,uint32(b)+4)=9191912
u= *_i32(a,uint32(f<<2)+uint32(_consts[163]))
*_i32(a,uint32(b))=u
Fn24499(m,l0,8614281,b)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
a: *_i32(a,uint32(c)+108)=12
h:h=1
w=Fn24830(m,l0,c,h,h)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
y= *_i32(a,uint32(c)+108)
if y==0{goto d
}
if w==0{goto h
}
d:d=0
if l0==d{e=d
goto b
}
z=int32(*_u8(a,uint32(l0)+1075))
if z&64==0{e=d
goto b
}
i= *_i32(a,uint32(l0)+2064)
if i!=0{goto i
}
C= *(*int32)(unsafe.Add(a,_consts[162]))
if C<=0{e=d
goto b
}
j:Fn24499(m,l0,9070905,0)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
e=d
b:m.G0=b+32
return e
c:return 0
e:e=2
goto b
f:r= *_i32(a,uint32(g)+4)
if r<=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[162]))
if 0<s{goto g
}
goto a
i:A= *_i32(a,uint32(i)+4)
if A<=0{e=d
goto b
}
B= *(*int32)(unsafe.Add(a,_consts[162]))
if 0<B{goto j
}
e=d
goto b
}
func Fn25684(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var F,c,q,ab,G,H,ac,k,ad,b,ae,af,I,J,r,w int32
var f,ag,ah,K,l,L,x,g,y,ai,N,O,z,h,A,n int32
var P,B,Q,R,s,t,S,T,aj,U,V,ak,al,C,W,D int32
var i,o,d,am,an,X,Y,u,E,j,ao,ap,Z,p,aq,ar int32
var aa,v,e int32
F= *_i32(a,uint32(l0)+60)
if F!=0{goto o
}
C= -1
W= *(*int32)(unsafe.Add(a,_consts[164]))
if W==0{e=C
goto c
}
D=27921860
i=W
p:o= *_i32(a,uint32(i))
if o==0{e=C
goto c
}
d=Fn37997(m,o)
a=m.M
if l2==0{goto a
}
if o==0{goto a
}
if uint32(l3)<=uint32(d-1){goto a
}
am=Fn38000(m,l2,o,d)
a=m.M
if am!=0{goto i
}
if l3==d{goto q
}
an=int32(*_u8(a,uint32(l2+d)))
if an!=44{goto i
}
p=l2
d:if p==0{goto j
}
if l1&1!=0{goto r
}
k:if l1&2==0{v=i
goto e
}
ar= *_i32(a,uint32(i)+20)
if ar!=0{v=i
goto e
}
j:aa= *_i32(a,uint32(D))
if aa!=0{D=D+4
i=aa
goto p
}
e=C
c:return e
e: *_i32(a,uint32(l0)+104)=v
e=0
goto c
o:c=F
s:q= -1
ab=int32(*_u8(a,uint32(c)))
if ab==0{e=q
goto c
}
G=44
H=Fn37989(m,c,G)
a=m.M
ac=int32(*_u8(a,uint32(H)))
if ac==G{goto t
}
k=0
u:if k!=0{goto v
}
ad=Fn37997(m,c)
a=m.M
b=ad
w:if l2==0{goto b
}
if c==0{goto b
}
if uint32(l3)<=uint32(b-1){goto b
}
ae=Fn38000(m,l2,c,b)
a=m.M
if ae!=0{goto l
}
if l3==b{goto x
}
af=int32(*_u8(a,uint32(l2+b)))
if af!=44{goto l
}
l=l2
f:if l==0{goto g
}
L= *(*int32)(unsafe.Add(a,_consts[164]))
if L==0{e=q
goto c
}
x=27921860
g=L
y:y= *_i32(a,uint32(g))
ai=Fn37997(m,y)
a=m.M
if ai==b{goto z
}
A:V= *_i32(a,uint32(x))
if V!=0{x=x+4
g=V
goto y
}
e=q
goto c
B:e=q
goto c
g:if k!=0{c=k+1
goto s
}
goto B
t:k=H
goto u
v:b=k-c
goto w
b:l=0
goto f
l:I=Fn37982(m,l2,44,l3)
a=m.M
if I==0{goto b
}
J=l2+l3
r=I
C:if r==J{goto b
}
w=J-r
if uint32(l3)<uint32(w){goto b
}
if uint32(w)<=uint32(b){goto b
}
f=r+1
ag=Fn38000(m,f,c,b)
a=m.M
if ag!=0{goto m
}
if l3==f+(b-l2){goto D
}
ah=int32(*_u8(a,uint32(b+f)))
if ah!=44{goto m
}
l=f
goto f
x:l=l2
goto f
m:K=Fn37982(m,f,44,w-1)
a=m.M
if K!=0{r=K
goto C
}
goto b
D:l=f
goto f
E:if l1&1!=0{goto F
}
G:if l1&2==0{v=g
goto e
}
al= *_i32(a,uint32(g)+20)
if al!=0{v=g
goto e
}
goto g
z:if b==0{goto H
}
N=int32(*_u8(a,uint32(y)))
if N==0{goto I
}
O=1
z=y+O
h=c
A=b-O
n=N
J:P=int32(*_u8(a,uint32(h)))
if n!=P{s=h
t=n
goto h
}
if P==0{s=h
t=n
goto h
}
if A==0{s=h
t=n
goto h
}
B=1
Q=h+B
R=int32(*_u8(a,uint32(z)))
if R!=0{z=z+B
h=Q
A=A-B
n=R
goto J
}
s=Q
t=0
h:S=s
T=t
K:aj=int32(*_u8(a,uint32(S)))
U=T-aj
L:if U==0{goto E
}
goto A
H:U=0
goto L
I:S=c
T=0
goto K
F:ak= *_i32(a,uint32(g)+28)
if ak==0{goto g
}
goto G
a:p=0
goto d
i:X=Fn37982(m,l2,44,l3)
a=m.M
if X==0{goto a
}
Y=l2+l3
u=X
M:if u==Y{goto a
}
E=Y-u
if uint32(l3)<uint32(E){goto a
}
if uint32(E)<=uint32(d){goto a
}
j=u+1
ao=Fn38000(m,j,o,d)
a=m.M
if ao!=0{goto n
}
if l3==j+(d-l2){goto N
}
ap=int32(*_u8(a,uint32(d+j)))
if ap!=44{goto n
}
p=j
goto d
q:p=l2
goto d
n:Z=Fn37982(m,j,44,E-1)
a=m.M
if Z!=0{u=Z
goto M
}
goto a
N:p=j
goto d
r:aq= *_i32(a,uint32(i)+28)
if aq==0{goto j
}
goto k
goto k
}
func Fn25767(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var L,N,O,b,s,t,u,P,Q,i,j,v,w,e,k,l int32
var x,y,z,n,c,o,d,A,p,B,C,f,g,D,E,R int32
var F,G,H,S,I,T,U,V,W,X,Y,h,J,Z,aa,ab int32
var q,K,ac,ad,r int32
_=ac
L=m.G0
N=m.G4
if L-N<65536{goto g
}
O=m.G0
b=O-16
m.G0=b
s= *_i32(a,uint32(l0)+uint32(_consts[165]))
t= *_i32(a,uint32(l0)+uint32(_consts[166]))
u= *_i32(a,uint32(l5))
P= *_i32(a,uint32(u))
Q= *_i32(a,uint32(u)+4)
i=b+12
j=0
*_i32(a,uint32(i))=j
v=b+8
*_i32(a,uint32(v))=j
w= *(*int32)(unsafe.Add(a,_consts[164]))
if w==j{goto b
}
e=w
k=27921860
h:l= *_i32(a,uint32(e))
if l==0{goto b
}
x= *_i32(a,uint32(e)+12)
if x==0{goto d
}
if t==0{goto i
}
y=int32(*_u8(a,uint32(l)))
if y==0{goto j
}
z=1
n=l+z
c=s
o=t-z
d=y
k:A=int32(*_u8(a,uint32(c)))
if d!=A{f=c
g=d
goto c
}
if A==0{f=c
g=d
goto c
}
if o==0{f=c
g=d
goto c
}
p=1
B=c+p
C=int32(*_u8(a,uint32(n)))
if C!=0{n=n+p
c=B
o=o-p
d=C
goto k
}
f=B
g=0
c:D=f
E=g
l:R=int32(*_u8(a,uint32(D)))
F=E-R
m:if F!=0{goto d
}
*_i32(a,uint32(i))=e
I=x
n:T=m.T0[I].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,P,Q,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{h=0
goto e
}
V=Fn25714(m,l0,-16,8945556)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
h=V
e:if h!=0{r=h
goto f
}
*_i32(a,uint32(b)+4)=l4
*_i32(a,uint32(b))=l3
J= *_i32(a,uint32(b)+12)
Z= *_i32(a,uint32(J)+24)
aa=m.T0[Z].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,1,b,b+8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto o
}
q=0
p:K= *_i32(a,uint32(J)+32)
if K==0{r=q
goto f
}
ac=m.T0[K].(func(*base.Module,int32,int32)int32)(m,l0,b+8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
r=q
f:m.G0=b+16
return r
g:base.Wasm_trap_unreachable()
for{}
q:X=Fn25714(m,l0,-17,8415675)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
h=X
goto e
b:H= *_i32(a,uint32(i))
if H==0{goto q
}
S= *_i32(a,uint32(H)+12)
I=S
goto n
d:G= *_i32(a,uint32(k))
if G!=0{e=G
k=k+4
goto h
}
goto b
i:F=0
goto m
j:D=s
E=0
goto l
a:return 0
o:q= -1
goto p
}
func Fn29453(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,i,n,o,p,j,G,q,k,r,s,t,u,v,H float64
var w,x,y,z,A,I,B,C,D float64
var b,l,d,g,c,E,F int32
var h int64
e=float64(0)
b=l2+l1*56
h=0
*_i64(a,uint32(b)+40)=h
*_i64(a,uint32(b)+32)=h
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=h
l= *_i32(a,uint32(b)+4)
d= *_i32(a,uint32(b))
f=base.F64_convert_i32_s(l-d+1)
g=d
c=d*240+l0-208
i=e
n=e
o=e
p=e
for{if g<=l{E=c+240
j= *_f64(a,uint32(E))
F=0
if base.B2i32(l1==F)&base.B2i32(g<=d)==F{G= *_f64(a,uint32(c+248))
q= *_f64(a,uint32(c))
if base.F64_gt(j,q)!=0{k=j
}else{k=q
}
r=float64(0.001)
if base.F64_gt(k,r)!=0{s=k
}else{s=r
}
t=base.F64_add(i,base.F64_div(base.F64_div(G,s),base.F64_convert_i32_s(base.B2i32(l1!=0)-d+l)))
*_f64(a,uint32(b)+24)=t
u=t
}else{u=i
}
v=base.F64_add(o,base.F64_div(j,f))
*_f64(a,uint32(b)+40)=v
H= *_f64(a,uint32(c+224))
w=base.F64_add(p,base.F64_div(H,f))
*_f64(a,uint32(b)+32)=w
x= *_f64(a,uint32(c+424))
y=float64(0.001)
if base.F64_gt(x,y)!=0{z=x
}else{z=y
}
A=base.F64_add(n,base.F64_div(z,f))
*_f64(a,uint32(b)+16)=A
I= *_f64(a,uint32(b)+8)
B= *_f64(a,uint32(c+416))
C=float64(0.001)
if base.F64_gt(B,C)!=0{D=B
}else{D=C
}
*_f64(a,uint32(b)+8)=base.F64_add(I,base.F64_div(D,f))
g=g+1
c=E
i=u
n=A
o=v
p=w
continue
}
break
break
}
return
}
func Fn29772(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var c,l,n,o,p,q,r,d,e,s,f,g,t,u,v,z int32
var w,A,h,b,B,x,y,i,j,k,C int32
c=0
base.MemoryFill(m,l6,c,int32(1024))
if l5==c{}else{l=int32(4)<<(uint(l4)%32)
if l==0{}else{base.MemoryFill(m,l5,int32(0),l)
}
}
n=int32(1)<<(uint(l4)%32)
o=0
if o<l2{p=l2
}else{p=o
}
q=0
if q<l3{r=l3
}else{r=q
}
d=c
e=l0<<1
for{if d==p{break
}
f=e
g=r
for{if g!=0{t=int32(*_u16(a,uint32(f)))
u=int32(uint32(t)>>(uint(l4-8)%32))
if 255<uint32(u){}else{v=l6+u<<2
z= *_i32(a,uint32(v))
*_i32(a,uint32(v))=z+1
if l5==0{}else{w=l5+t<<2
A= *_i32(a,uint32(w))
*_i32(a,uint32(w))=A+1
}
}
f=f+2
g=g-1
continue
}
break
break
}
d=d+1
e=e+l1<<1
continue
break
}
s=0
h=s
b=s
for{if base.B2i32(b==1024)==0{B= *_i32(a,uint32(b+l6))
h=h+base.B2i32(B!=0)
b=b+4
continue
}
break
break
}
*_i32(a,uint32(l7))=h
if l5!=0{x=0
if x<n{y=n
}else{y=x
}
i=0
j=y
k=l5
for{if j!=0{C= *_i32(a,uint32(k))
i=i+base.B2i32(C!=0)
j=j-1
k=k+4
continue
}
break
break
}
*_i32(a,uint32(l8))=i
}else{}
return
}
func Fn29900(m*base.Module,l0 int32){a:=m.M
var e,c,d,i,j,f,k,l,g,h int32
var b int64
e=16
c=l0+31
d= -32
for{i=int32(*_u8(a,uint32(c)))
j=int32(*_u8(a,uint32(c-32)))
f=l0+d
k=int32(*_u8(a,uint32(f)))
l=int32(*_u8(a,uint32(f+1)))
g=i+(e+j+k)+l
h=d+2
if h!= -16{e=g
c=c- -64
d=h
continue
}
break
break
}
b=base.I64_extend_i32_u(int32(uint32(g)>>5))&255*72340172838076673
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+96)=b
*_i64(a,uint32(l0)+104)=b
*_i64(a,uint32(l0)+128)=b
*_i64(a,uint32(l0)+136)=b
*_i64(a,uint32(l0)+160)=b
*_i64(a,uint32(l0)+168)=b
*_i64(a,uint32(l0)+192)=b
*_i64(a,uint32(l0)+200)=b
*_i64(a,uint32(l0)+232)=b
*_i64(a,uint32(l0)+224)=b
*_i64(a,uint32(l0)+264)=b
*_i64(a,uint32(l0)+256)=b
*_i64(a,uint32(l0)+296)=b
*_i64(a,uint32(l0)+288)=b
*_i64(a,uint32(l0)+328)=b
*_i64(a,uint32(l0)+320)=b
*_i64(a,uint32(l0)+360)=b
*_i64(a,uint32(l0)+352)=b
*_i64(a,uint32(l0)+392)=b
*_i64(a,uint32(l0)+384)=b
*_i64(a,uint32(l0)+424)=b
*_i64(a,uint32(l0)+416)=b
*_i64(a,uint32(l0)+456)=b
*_i64(a,uint32(l0)+448)=b
*_i64(a,uint32(l0)+488)=b
*_i64(a,uint32(l0)+480)=b
return
}
func Fn30363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,A,B,f,g,c,h,i,C,O,D,j,k,E,l,n int32
var d,F,G,o,p,e,q,r,H,P,I,s,t,J,K,u int32
var v,w,L,N,x,y,z int32
b=0
if b<l2{A=32
if A<=l2{B=A
}else{B=l2
}
f=b
g=b
c=b
h=l1
i=l4
C=b
for{O= *_i32(a,uint32(h))
D=int32(*_i16(a,uint32(l0+O<<1)))
j=D>>31
k=int32(uint32(D^j-j)>>(uint(l3)%32))
if k!=0{E=1
l=int32(int64((j+E)<<(uint(c)%32))|int64(f))
n=int32(int64(g)|int64(E<<(uint(c)%32)))
}else{l=f
n=g
}
*_u16(a,uint32(i))=uint16(k)
if k==1{d=c
}else{d=C
}
F=c+1
if B!=F{f=l
g=n
c=F
h=h+4
i=i+2
C=d
continue
}
break
break
}
*_i32(a,uint32(l5)+8)=l
*_i32(a,uint32(l5))=n
G=0
if l2<33{x=G
y=0
z=d
}else{o=G
p=0
e=32
q=l4- -64
r=l1+128
H=d
for{P= *_i32(a,uint32(r))
I=int32(*_i16(a,uint32(l0+P<<1)))
s=I>>31
t=int32(uint32(I^s-s)>>(uint(l3)%32))
if t!=0{J=1
K=e-32
u=int32(int64(o)|int64(J<<(uint(K)%32)))
v=int32(int64((s+J)<<(uint(K)%32))|int64(p))
}else{u=o
v=p
}
*_u16(a,uint32(q))=uint16(t)
if t==1{w=e
}else{w=H
}
L=e+1
if l2!=L{o=u
p=v
e=L
q=q+2
r=r+4
H=w
continue
}
break
break
}
x=u
y=v
z=w
}
}else{N=0
*_i32(a,uint32(l5)+8)=N
*_i32(a,uint32(l5))=N
x=b
y=b
z=b
}
*_i32(a,uint32(l5)+12)=y
*_i32(a,uint32(l5)+4)=x
return z
}
func Fn30440(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,f,e,v,w,x,y,z,A,B,g,h,i,j,C,D int32
var E,F,k,l,c,n,q,G,H,d,o,I,b,r,J,K int32
var L,s,N,O,P,Q,t,u int32
if l4<=0{}else{p= *_i32(a,uint32(l0)+112)
if p==0{}else{f= *_i32(a,uint32(l0)+324)
e= *_i32(a,uint32(l0)+456)
v= *_i32(a,uint32(e)+32)
w= *_i32(a,uint32(e)+28)
x= *_i32(a,uint32(e)+24)
y= *_i32(a,uint32(e)+20)
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+4)
B= *_i32(a,uint32(l1))
g=l2
h=l3
i=l4
for{j=g<<2
C= *_i32(a,uint32(z+j))
D= *_i32(a,uint32(j+A))
E= *_i32(a,uint32(j+B))
F= *_i32(a,uint32(h))
k=C
l=D
c=F
n=E
q=p
for{G=int32(*_i16(a,uint32(l)))
H=int32(*_i16(a,uint32(n)))
d=1
o=H<<(uint(d)%32)
I=int32(*_i16(a,uint32(k)))
b=2
r=I<<(uint(b)%32)
J= *_i32(a,uint32(y+r))
K=int32(*_u16(a,uint32(o+(f+J<<(uint(d)%32)))))
*_u16(a,uint32(c))=uint16(K)
L= *_i32(a,uint32(w+r))
s=G<<(uint(b)%32)
N= *_i32(a,uint32(v+s))
O=int32(*_u16(a,uint32(f+(L+N)>>16<<(uint(d)%32)+o)))
*_u16(a,uint32(c+b))=uint16(O)
P= *_i32(a,uint32(s+x))
Q=int32(*_u16(a,uint32(f+P<<(uint(d)%32)+o)))
*_u16(a,uint32(c+4))=uint16(Q)
t=q-d
if t!=0{k=k+b
l=l+b
c=c+6
n=n+b
q=t
continue
}
break
break
}
u=1
if 2<=i{g=g+u
h=h+4
i=i-u
continue
}
break
break
}
}
}
return
}
func Fn30464(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,f,e,v,w,x,y,z,A,B,g,h,i,j,C,D int32
var E,F,k,l,c,n,q,G,H,d,o,I,b,r,J,K int32
var L,s,N,O,P,Q,t,u int32
if l4<=0{}else{p= *_i32(a,uint32(l0)+112)
if p==0{}else{f= *_i32(a,uint32(l0)+324)
e= *_i32(a,uint32(l0)+456)
v= *_i32(a,uint32(e)+32)
w= *_i32(a,uint32(e)+28)
x= *_i32(a,uint32(e)+24)
y= *_i32(a,uint32(e)+20)
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+4)
B= *_i32(a,uint32(l1))
g=l2
h=l3
i=l4
for{j=g<<2
C= *_i32(a,uint32(z+j))
D= *_i32(a,uint32(j+A))
E= *_i32(a,uint32(j+B))
F= *_i32(a,uint32(h))
k=C
l=D
c=F
n=E
q=p
for{G=int32(*_i16(a,uint32(l)))
H=int32(*_i16(a,uint32(n)))
d=1
o=H<<(uint(d)%32)
I=int32(*_i16(a,uint32(k)))
b=2
r=I<<(uint(b)%32)
J= *_i32(a,uint32(y+r))
K=int32(*_u16(a,uint32(o+(f+J<<(uint(d)%32)))))
*_u16(a,uint32(c+4))=uint16(K)
L= *_i32(a,uint32(w+r))
s=G<<(uint(b)%32)
N= *_i32(a,uint32(v+s))
O=int32(*_u16(a,uint32(f+(L+N)>>16<<(uint(d)%32)+o)))
*_u16(a,uint32(c+b))=uint16(O)
P= *_i32(a,uint32(s+x))
Q=int32(*_u16(a,uint32(f+P<<(uint(d)%32)+o)))
*_u16(a,uint32(c))=uint16(Q)
t=q-d
if t!=0{k=k+b
l=l+b
c=c+6
n=n+b
q=t
continue
}
break
break
}
u=1
if 2<=i{g=g+u
h=h+4
i=i-u
continue
}
break
break
}
}
}
return
}
func Fn30656(m*base.Module,l0 int32){a:=m.M
var v,e,d,b,ao,ap,aq,ar,l,p,S,w,as,x,T,y int32
var z,at,U,au,V,n,c,av,i,A,W,B,X,C,Y,D int32
var Z,E,aa,ab,F,ac,G,ad,f,g,j,o,aw,H,q,r int32
var I,ae,J,af,ag,K,s,t,L,ah,ai,aj,N,u,O,ak int32
var P,al,am,Q,h,k,ax,ay,az,aA,aB,aC,an int32
var R int64
v=0
e=m.G0
d=e+ -64
m.G0=d
*_i32(a,uint32(l0)+4)=v
*_i32(a,uint32(d)+60)=v
b=Fn38022(m,84)
a=m.M
if b==v{goto g
}
h:R=0
*_i64(a,uint32(b)+52)=R
*_i64(a,uint32(b)+60)=R
*_i64(a,uint32(b)+68)=R
*_i32(a,uint32(b)+48)=1000000000
*_i32(a,uint32(b)+40)=19570
*_i32(a,uint32(b)+36)=19571
*_i32(a,uint32(b)+32)=19572
*_i32(a,uint32(b)+28)=19573
*_i32(a,uint32(b)+24)=19574
*_i32(a,uint32(b)+20)=19575
*_i32(a,uint32(b)+16)=19576
*_i32(a,uint32(b)+12)=19577
*_i32(a,uint32(b)+8)=19578
*_i32(a,uint32(b)+4)=19579
*_i32(a,uint32(b))=19580
l=0
*_i32(a,uint32(b)+44)=l
*_i32(a,uint32(b)+76)=84
*_i32(a,uint32(l0)+4)=b
p=9254611
Fn37763(m)
a=m.M
S=Fn37989(m,p,61)
a=m.M
if p==S{goto i
}
w=S-p
as=int32(*_u8(a,uint32(w)+uint32(_consts[167])))
if as!=0{n=l
goto b
}
x= *(*int32)(unsafe.Add(a,_consts[36]))
if x==0{n=l
goto b
}
T= *_i32(a,uint32(x))
if T==0{n=l
goto b
}
y=T
z=x+4
j:at=Fn38000(m,p,y,w)
a=m.M
if at==0{goto k
}
l:V= *_i32(a,uint32(z))
if V!=0{y=V
z=z+4
goto j
}
n=l
b:c=n
m:if c==0{goto c
}
av=Fn37997(m,c)
a=m.M
if uint32(av-30)<4294967265{goto c
}
i=e+ -48
A=30
if(i^c)&3!=0{goto n
}
if c&3==0{goto o
}
W=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(i))=uint8(W)
if W==0{goto p
}
B=e+ -47
X=29
C=c+1
if C&3==0{goto q
}
Y=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(B))=uint8(Y)
if Y==0{h=X
k=B
goto a
}
D=e+ -46
Z=28
E=c+2
if E&3==0{goto r
}
aa=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(D))=uint8(aa)
if aa==0{h=Z
k=D
goto a
}
ab=3
F=e+ -45
ac=27
G=c+ab
if G&ab==0{goto s
}
ad=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(F))=uint8(ad)
if ad==0{h=ac
k=F
goto a
}
f=26
g=e+ -44
j=c+4
o=1
d:if o==0{Q=g
goto e
}
aw=int32(*_u8(a,uint32(j)))
if aw==0{goto t
}
if uint32(f)<4{s=f
t=g
L=j
goto f
}
H=f
q=g
r=j
u:I= *_i32(a,uint32(r))
ae= -2139062144
if(16843008-I|I)&ae!=ae{ah=H
ai=q
aj=r
goto v
}
*_i32(a,uint32(q))=I
J=4
af=q+J
ag=r+J
K=H-J
if 3<uint32(K){H=K
q=af
r=ag
goto u
}
s=K
t=af
L=ag
f:if s==0{Q=t
goto e
}
ah=s
ai=t
aj=L
v:N=ah
u=ai
O=aj
w:ak=int32(*_u8(a,uint32(O)))
*_u8(a,uint32(u))=uint8(ak)
if ak==0{goto x
}
P=1
al=u+P
am=N-P
if am!=0{N=am
u=al
O=O+P
goto w
}
Q=al
e:h=0
k=Q
a:if h!=0{goto y
}
z:ax=int32(*_u8(a,uint32(i)))
if ax==0{goto c
}
ay=120
*_u8(a,uint32(d)+15)=uint8(ay)
*_i32(a,uint32(d))=e+ -4
*_i32(a,uint32(d)+4)=e+ -49
az=Fn37960(m,i,9135845,d)
a=m.M
aA=m.ExcPending
if aA!=0{goto A
}
if az<=0{goto c
}
aB= *_i32(a,uint32(d)+60)
aC=int32(*_u8(a,uint32(d)+15))
if aC&223==77{goto B
}
an=1000
C: *_i32(a,uint32(b)+44)=aB*an
c:m.G0=d- -64
return
g:ao= *_i32(a,uint32(l0))
*_i64(a,uint32(ao)+20)=54
ap= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(ap))
m.T0[aq].(func(*base.Module,int32))(m,l0)
a=m.M
ar=m.ExcPending
if ar==0{goto h
}
A:return
i:c=0
goto m
D:n=U+1
goto b
k:U=y+w
au=int32(*_u8(a,uint32(U)))
if au==61{goto D
}
goto l
n:s=A
t=i
L=c
goto f
o:f=A
g=i
j=c
o=1
goto d
p:h=A
k=i
goto a
q:f=X
g=B
j=C
o=1
goto d
r:f=Z
g=D
j=E
o=1
goto d
s:f=ac
g=F
j=G
o=1
goto d
t:h=f
k=g
goto a
x:h=N
k=u
goto a
y:base.MemoryFill(m,k,int32(0),h)
goto z
B:an=1000000
goto C
}
func Fn30734(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,y,z,A,B,C,n,b,o,e,f,c,D,E,F,p int32
var G,q,r,H,k,I,s,t,g,d,u,h,i,v,J,w int32
var x,j,K int32
l=0
y=m.G0
z=m.G4
if y-z<65536{goto f
}
A=m.G0
m.G0=A-32
B= *_i32(a,uint32(l0)+84)
C= *_i32(a,uint32(l0)+48)
n=B+(C+l1)
b= *_i32(a,uint32(l0)+12)
if uint32(n)<=uint32(b){goto g
}
o=n+1
if o|b<0{goto h
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+52)
c=o& -2
if c==0{goto i
}
if 67108863<c{goto j
}
if b==0{goto k
}
r=5
H= *_i32(a,uint32(e)+12)
k=m.T0[H].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,b<<(uint(r)%32),c<<(uint(r)%32),f)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
if k!=0{goto l
}
s=64
m:if k!=0{goto n
}
t=f
o:g=s
d=t
p:if c<=b{goto a
}
if g!=0{goto a
}
if d==0{goto a
}
u=(c-b)<<5
if u==0{h=d
goto d
}
base.MemoryFill(m,d+b<<5,int32(0),u)
h=d
d: *_i32(a,uint32(l0)+52)=h
i=h
e: *_i32(a,uint32(l0)+12)=c
v=0
if i!=0{goto q
}
w=v
r: *_i32(a,uint32(l0)+88)=w
x=v
s:j=x
b:K=m.G0
m.G0=K+32
return j
f:base.Wasm_trap_unreachable()
for{}
g:j=0
goto b
h:j=6
goto b
a: *_i32(a,uint32(l0)+52)=d
if g!=0{x=g
goto s
}
i=d
goto e
i:if f==0{h=l
goto d
}
D= *_i32(a,uint32(e)+8)
m.T0[D].(func(*base.Module,int32,int32))(m,e,f)
a=m.M
E=m.ExcPending
if E==0{*_i32(a,uint32(l0)+52)=0
i=l
goto e
}
c:return 0
j:j=10
goto b
k:F= *_i32(a,uint32(e)+4)
p=m.T0[F].(func(*base.Module,int32,int32)int32)(m,e,c<<5)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if p!=0{goto t
}
q=64
u:g=q
d=p
goto p
t:q=0
goto u
l:s=0
goto m
n:t=k
goto o
q:J= *_i32(a,uint32(l0)+48)
w=i+J<<5
goto r
}
func Fn30993(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,A,f,o,h,c,p,g,q,B,C,i,r,D int32
var j,s,E,t,u,F,G,H,I,k,l,v,w,n,x,y int32
var J,z,K,L,N int32
d=0
b= *_i32(a,uint32(l0)+532)
if b==d{goto b
}
e= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1))=e
A= *_i32(a,uint32(b))
*_i32(a,uint32(l1)+4)=A
if e==0{goto c
}
if e==1{l=d
goto a
}
f=d
o=d
h=d
d:c=l1+f
p=12
g=f+b
q= *_i32(a,uint32(g+92))
B= *_i32(a,uint32(q))
*_i32(a,uint32(c+p))=B
C=int32(*_u8(a,uint32(g+88)))
i=2
r=4
D= *_i32(a,uint32(q+C<<(uint(i)%32)-r))
*_i32(a,uint32(c+16))=D
j=8
s=b+h
E= *_i32(a,uint32(s+j))
*_i32(a,uint32(c+j))=E
t=24
u= *_i32(a,uint32(g+104))
F= *_i32(a,uint32(u))
*_i32(a,uint32(c+t))=F
G= *_i32(a,uint32(s+p))
*_i32(a,uint32(c+20))=G
H=int32(*_u8(a,uint32(g+100)))
I= *_i32(a,uint32(u+H<<(uint(i)%32)-r))
*_i32(a,uint32(c+28))=I
k=o+i
if e&-2!=k{f=f+t
o=k
h=h+j
goto d
}
if e&1!=0{l=k
goto a
}
return 0
b:return 6
c:return 0
a:v=l*12
w=8
n=v+(l1+w)
x=b+88+v
y= *_i32(a,uint32(x)+4)
J= *_i32(a,uint32(y))
*_i32(a,uint32(n)+4)=J
z=2
K= *_i32(a,uint32(b+w+l<<(uint(z)%32)))
*_i32(a,uint32(n))=K
L=int32(*_u8(a,uint32(x)))
N= *_i32(a,uint32(y+L<<(uint(z)%32)-4))
*_i32(a,uint32(n)+8)=N
return 0
}
func Fn31283(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,z,A,b,k,d,l,e,B,f,n,C,o,D,p,g int32
var E,F,q,G,H,r,h,i,I,J,s,K,t,u,L,v int32
var j,w,x,c int32
y=m.G0
z=m.G4
if y-z<65536{goto c
}
A=m.G0
b=A-16
m.G0=b
if l2!=0{goto d
}
k=260
e:d=l0+k
*_i32(a,uint32(d))=0
if l2!=0{goto f
}
l=264
g:e=l0+l
B=0
*_u8(a,uint32(e))=uint8(B)
if l2!=0{goto h
}
f=1212695873
i:n= *_i32(a,uint32(l0)+556)
C=int32(*_u8(a,uint32(l0)+304))
if C!=0{goto j
}
if l2!=0{goto k
}
p=1751672161
l:g=m.T0[n].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,p,l1,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if g&255!=142{goto m
}
F= *_i32(a,uint32(l0)+556)
q=m.T0[F].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,l1,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if q!=0{c=q
goto b
}
n:H=1
*_u8(a,uint32(e))=uint8(H)
o:if l2!=0{goto p
}
r=216
q:h=l0+r
i=Fn30831(m,l1,25741184,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+12)=i
if i!=0{c=i
goto b
}
J=int32(*_u8(a,uint32(e)))
if J!=0{goto r
}
u=Fn30802(m,l1,b+12)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
v= *_i32(a,uint32(b)+12)
if v!=0{c=v
goto b
}
*_i32(a,uint32(d))=u
j=u
s: *_i64(a,uint32(h)+36)=0
w=65535
if uint32(w)<=uint32(j){goto t
}
x=j
u: *_u16(a,uint32(h)+34)=uint16(x)
c=0
b:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
d:k=352
goto e
f:l=356
goto g
h:f=1447576897
goto i
m:if g!=0{c=g
goto b
}
goto o
j:o=m.T0[n].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,l1,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if o==0{goto n
}
c=o
goto b
a:return 0
k:p=1986553185
goto l
p:r=308
goto q
r:s=Fn30806(m,l1,b+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(d))=s
t= *_i32(a,uint32(b)+12)
if t==0{j=s
goto s
}
c=t
goto b
t:x=w
goto u
}
func Fn31458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,e,R,f,u,o,S,g,T,v,U,b,c,d,p,h int32
var q,V,w,r,W,s,x,y,z,X,A,i,B,C,D,E int32
var F,Y,G,H,I,j,J,K,L,N,O,Z,aa,ab,P,Q int32
var k,l,t int32
n= *_i32(a,uint32(l1)+4)
if n<l2{goto a
}
e= *_i32(a,uint32(l1+24)+4)
if l3<e{goto a
}
if n<=l3{goto d
}
f=l3
e:if l2<=e{goto f
}
o=l2
g:if o==e{goto h
}
g=o
i:if f<g{goto a
}
T= *_i32(a,uint32(l0)+28)
v= *_i32(a,uint32(l0)+32)
U= *_i32(a,uint32(l0))
if uint32(T)<=uint32(v+int32(uint32(f-g)>>(uint(U)%32))<<2+4){goto j
}
b=l1
c=g
d=v
k:p= *_i32(a,uint32(b))
h= *_i32(a,uint32(b)+4)
if c<h{goto l
}
if c==h{goto m
}
P=c
Q=d
n:k=P
l=Q
t=b-24
b:if k<=f{b=t
c=k
d=l
goto k
}
*_i32(a,uint32(l0)+32)=l
a:return 0
j: *_i32(a,uint32(l0)+36)=98
return 1
d:R= *_i32(a,uint32(l0)+4)
f=n&(0-R)
goto e
f:u= *_i32(a,uint32(l0)+4)
o=(e+u-1)&(0-u)
goto g
h:S= *_i32(a,uint32(l0)+4)
g=S+e
goto i
l:q=b+24
V= *_i32(a,uint32(q)+4)
w=h-V
r= *_i32(a,uint32(l0)+16)
if r<w{goto c
}
W= *_i32(a,uint32(q))
s=p-W
if r<s{goto c
}
if 0-s<=r{goto o
}
c:x= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+48)=x
y= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+52)=y
z= *_i32(a,uint32(b)+8)
X= *_i32(a,uint32(b))
A=z+X
i=1
*_i32(a,uint32(b)+8)=A>>(uint(i)%32)
B= *_i32(a,uint32(b)+16)
C=x+B
*_i32(a,uint32(b)+40)=C>>(uint(i)%32)
D= *_i32(a,uint32(b)+20)
E=y+D
*_i32(a,uint32(b)+44)=E>>(uint(i)%32)
F= *_i32(a,uint32(b)+12)
Y= *_i32(a,uint32(b)+4)
G=F+Y
*_i32(a,uint32(b)+12)=G>>(uint(i)%32)
H=z+B
I=H+A
j=2
*_i32(a,uint32(b)+16)=I>>(uint(j)%32)
J=H+C
*_i32(a,uint32(b)+32)=J>>(uint(j)%32)
K=D+F
L=E+K
*_i32(a,uint32(b)+36)=L>>(uint(j)%32)
N=K+G
*_i32(a,uint32(b)+20)=N>>(uint(j)%32)
O=3
*_i32(a,uint32(b)+24)=(J+I)>>(uint(O)%32)
*_i32(a,uint32(b)+28)=(N+L)>>(uint(O)%32)
k=c
l=d
t=q
goto b
o:Z=base.I32_div_s(s*(h-c),w)
*_i32(a,uint32(d))=p-Z
aa= *_i32(a,uint32(l0)+4)
k=aa+c
l=d+4
t=b-24
goto b
m: *_i32(a,uint32(d))=p
ab= *_i32(a,uint32(l0)+4)
P=ab+c
Q=d+4
goto n
}
func Fn31770(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{a:=m.M
var d,I,c int64
var J,K,L,b,N,o,u,O,v,P,g,w,Q,R,S,T int32
var U,V,W,X,Y,e,Z,aa,ab,x,p,q,ac,f,ad,ae int32
var h,af,y,ag,r,i,ah,z,ai,j,k,aj,A,ak,s,l int32
var al,B,am,n,C,D,E,t,an,ao,ap,aq,ar,as,at,au int32
var av,F,G,H int32
d=0
J=m.G0
K=m.G4
if J-K<65536{goto e
}
L=m.G0
b=L-48
m.G0=b
*_i32(a,uint32(b)+40)=l2
*_i32(a,uint32(b)+44)=l1
N= *_i32(a,uint32(l4))
if 0<N{c=d
goto a
}
if uint32(l2)<12{goto c
}
o=12
u=b+40
if 0<=l2{goto f
}
v=1
P=base.I32_div_s(l2+v,o)
g=P-v
g:if u!=0{goto h
}
i:w=l1+g
*_i32(a,uint32(b+44))=w
if base.B2i32(g<0)^base.B2i32(w<l1)==0{goto c
}
*_i32(a,uint32(l4))=1
c=d
a:m.G0=b+48
return c
e:base.Wasm_trap_unreachable()
for{}
c:Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+232)
m.T0[R].(func(*base.Module,int32,int32,int32))(m,b+28,l0,l4)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
T= *_i32(a,uint32(l4))
if 0<T{c=d
goto a
}
U= *_i32(a,uint32(b)+44)
V=Fn31772(m,b+28,U,l4)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(b)+28)
Y= *_i32(a,uint32(b)+40)
e=Fn31771(m,X,base.F64_convert_i32_s(V+Y*29),1,l4)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *_i32(a,uint32(l4))
if 0<aa{c=d
goto a
}
ab=m.G0
x=16
p=ab-x
m.G0=p
q=0
ac=m.G0
f=ac-x
m.G0=f
*_i32(a,uint32(f)+12)=e
ad= *_i32(a,uint32(l4))
if q<ad{t=q
goto d
}
ae=Fn34595(m,e,719162,f+12)
a=m.M
if ae!=0{goto j
}
h= *_i32(a,uint32(f)+12)
if 0<=h{goto k
}
y= -1
ag=base.I32_div_u_s(h^y,int32(146097))
r=ag^y
l:i=r*-146097+h
if 0<=i{goto m
}
z= -1
ai=base.I32_div_u_s(i^z,int32(36524))
j=ai^z
n:k=j*-36524+i
if 0<=k{goto o
}
A= -1
ak=base.I32_div_u_s(k^A,int32(1461))
s=ak^A
p:l=s*-1461+k
if 0<=l{goto q
}
B= -1
am=base.I32_div_u_s(l^B,int32(365))
n=am^B
r:C=4
D=base.B2i32(j!=C)&base.B2i32(n!=C)
if D!=0{goto s
}
E=366
t: *_u16(a,uint32(p+14))=uint16(E)
t=j*100+r*400+s<<2+n+D
d:m.G0=f+16
m.G0=p+16
Fn31773(m,b+12,b+28,t,e,l4)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
ao= *_i32(a,uint32(l4))
if 0<ao{c=d
goto a
}
ap= *_i32(a,uint32(b)+40)
aq= *_i32(a,uint32(b)+12)
if ap==aq-1{goto u
}
v:as= *_i32(a,uint32(b)+28)
at=Fn31771(m,as,base.F64_convert_i32_s(e+25),1,l4)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
av= *_i32(a,uint32(l4))
if 0<av{c=d
goto a
}
F=at
w:G=F-1
H=G+2440588
*_i32(a,uint32(b+8))=H
if 0^base.B2i32(H<G)!=0{goto x
}
I=int64(*_i32(a,uint32(b)+8))
c=I
goto a
f:O=base.I32_div_s(l2,o)
g=O
goto g
h: *_i32(a,uint32(u))=l2-o*g
goto i
b:return 0
j: *_i32(a,uint32(l4))=1
t=q
goto d
k:af=base.I32_div_u_s(h,int32(146097))
r=af
goto l
m:ah=base.I32_div_u_s(i,int32(36524))
j=ah
goto n
o:aj=base.I32_div_u_s(k,int32(1461))
s=aj
goto p
q:al=base.I32_div_u_s(l,int32(365))
n=al
goto r
s:E=n*65171+l+1
goto t
u:ar=int32(*_u8(a,uint32(b)+24))
if ar==l3{F=e
goto w
}
goto v
x: *_i32(a,uint32(l4))=1
c=d
goto a
}
func Fn31790(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,b,v,w int32
c= *_i32(a,uint32(l2))
if c<=0{goto d
}
e:return
a:Fn31688(m,l0,2,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
Fn31688(m,l0,22,1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
return
c:Fn31688(m,l0,22,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
Fn31721(m,l0,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
d:d=Fn37997(m,l1)
a=m.M
if d!=4{goto c
}
e=int32(*_u8(a,uint32(l1)))
if e!=77{goto c
}
f=int32(*_u8(a,uint32(l1)+3))
if f!=76{goto c
}
g=Fn37990(m,l1,9266071)
a=m.M
if g==0{goto f
}
h=Fn37990(m,l1,9266061)
a=m.M
if h==0{goto g
}
i=Fn37990(m,l1,9266051)
a=m.M
if i==0{goto h
}
j=Fn37990(m,l1,9266046)
a=m.M
if j==0{goto i
}
k=Fn37990(m,l1,9266041)
a=m.M
if k==0{goto j
}
l=Fn37990(m,l1,9266036)
a=m.M
if l==0{goto k
}
n=Fn37990(m,l1,9266031)
a=m.M
if n==0{goto l
}
o=Fn37990(m,l1,9266026)
a=m.M
if o==0{goto m
}
p=Fn37990(m,l1,9266021)
a=m.M
if p==0{goto n
}
q=Fn37990(m,l1,9266076)
a=m.M
if q==0{goto o
}
r=Fn37990(m,l1,9266066)
a=m.M
if r==0{goto p
}
s=Fn37990(m,l1,9266056)
a=m.M
if s==0{goto q
}
*_i32(a,uint32(l2))=1
goto e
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
b:return
}
func Fn31927(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var t,c,u,k,v,w,x,l,b,y,g,d,h,f,z,n int32
var A,B,C,D,o,E,i,F,p,G,H,I,J,K,L,N int32
var q,e int64
var r,j,s float64
_,_,_,_=y,H,J,L
t=m.G0
c=t-400
m.G0=c
u= *_i32(a,uint32(l4))
if 0<u{goto c
}
k= *_i32(a,uint32(l0)+112)
if k==0{goto f
}
if l3!=0{goto b
}
if base.F64_ne(l1,l1)!=0{goto b
}
w=int32(*_u8(a,uint32(k)+uint32(_consts[168])))
if w&1==0{goto b
}
q=base.I64_reinterpret_f64(l1)
if 9218868437227405312<uint64(q&9223372036854775807){j=math.Float64frombits(uint64(0x7ff8000000000000))
goto d
}
r=math.Float64frombits(uint64(0x7ff0000000000000))
if base.F64_eq(base.F64_abs(l1),r)!=0{j=r
goto d
}
if q<0{goto g
}
j=base.F64_floor(l1)
d:s=j
h:if base.F64_gt(l1,float64(2.147483647e+09))!=0{goto b
}
if base.F64_le(l1,float64(-2.147483648e+09))!=0{goto b
}
if base.F64_ne(l1,s)!=0{goto b
}
Fn31925(m,l0,base.I32_trunc_sat_f64_s(l1),base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l1))>>63)),l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c:m.G0=c+400
return l2
f: *_i32(a,uint32(l4))=7
Fn35503(m,l2)
a=m.M
v=m.ExcPending
if v==0{goto c
}
a:return 0
b:l=8
b=c+l
*_i32(a,uint32(b))=25842336
y=Fn32068(m,c+12)
a=m.M
g=0
*_i32(a,uint32(b)+280)=g
*_u8(a,uint32(b)+148)=uint8(g)
*_i32(a,uint32(b)+144)=l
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
z=17
*_u8(a,uint32(f)+10)=uint8(z)
n=0
*_u16(a,uint32(f)+8)=uint16(n)
*_i32(a,uint32(f)+4)=n
*_i32(a,uint32(f))=25849780
*_i32(a,uint32(b)+364)=9844351
Fn32429(m,d,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+112)
Fn32450(m,B+752,b,l4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if l3==0{goto e
}
D= *_i32(a,uint32(l4))
if 0<D{goto e
}
o=int32(*_i16(a,uint32(l2)+4))
E= *_i32(a,uint32(l2)+8)
i=Fn32104(m,c+376,l3,l4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if o<0{goto i
}
p=o>>5
j: *_i32(a,uint32(i)+4)=p
Fn32095(m,b,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn32105(m,i)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e: *_i32(a,uint32(c)+380)=l2
*_i32(a,uint32(c)+376)=26254056
J=Fn32091(m,b,c+376,l4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn32623(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
g:s=base.F64_ceil(l1)
goto h
i:p=E
goto j
}
func Fn32071(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,s,c,t,u,v,w,x,y,z,A,b,d,e,B int32
var f,C,g,D,E,h,F,G,H,i,I,J,j,K,L,N int32
var k,l,n,O,P,o,Q,R,p int32
var S int64
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
c=s-144
m.G0=c
if l0==l1{goto b
}
t=int32(*_u8(a,uint32(l0)))
if t==1{goto f
}
g:z= *_i32(a,uint32(l1)+8)
A=int32(*_u8(a,uint32(l1)))
if A!=0{goto h
}
b=40
i:d=b<<1
if 41<=b{goto j
}
if d==0{goto c
}
i=4
I= *_i32(a,uint32(l1)+4)
J=int32(*_u8(a,uint32(l1)))
if J!=0{goto k
}
j=l1+i
l:l=l0+i
n=j
m:if d==0{goto c
}
base.MemoryCopy(m,l,n,d)
c:if b==0{goto d
}
if b==0{goto d
}
O= *_i32(a,uint32(l0)+84)
P=int32(*_u8(a,uint32(l0)))
if P!=0{goto n
}
o=l0+84
o:Q= *_i32(a,uint32(l1)+84)
R=int32(*_u8(a,uint32(l1)))
if R!=0{goto p
}
p=l1+84
q:base.MemoryCopy(m,o,p,b)
d:S= *_i64(a,uint32(l1)+124)
*_i64(a,uint32(l0)+124)=S
b:m.G0=c+144
return
e:base.Wasm_trap_unreachable()
for{}
f:u= *_i32(a,uint32(l0)+4)
Fn34280(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+84)
Fn34280(m,w)
a=m.M
x=m.ExcPending
if x==0{y=0
*_u8(a,uint32(l0))=uint8(y)
goto g
}
a:return
h:b=z
goto i
r: *_i32(a,uint32(l0)+8)=b
K=1
*_u8(a,uint32(l0))=uint8(K)
*_i32(a,uint32(l0)+88)=b
*_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(l0)+84)=f
L= *_i32(a,uint32(l1)+4)
N=int32(*_u8(a,uint32(l1)))
if N!=0{goto s
}
k=l1+4
t:l=e
n=k
goto m
j:e=Fn34278(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=Fn34278(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if f!=0{goto u
}
g=0
v:if g!=0{goto r
}
Fn34280(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn34280(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
h=c+12
*_i64(a,uint32(h)+124)=20
F=0
*_u8(a,uint32(h))=uint8(F)
Fn32071(m,l0,c+12)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn32069(m,c+12)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
u:g=e
goto v
k:j=I
goto l
s:k=L
goto t
n:o=O
goto o
p:p=Q
goto q
}
func Fn32967(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var L,N,O,P,Q,u,v,w,i,j,k,x,R,l,b,c int32
var n,S,T,U,V,o,p,W,X,Y,Z,y,z,A,B,q int32
var C,g,D,E,aa,ab,e,f,ac int32
var d,h,F,r,s,G,H,I,J,K,t,ad,ae,af int64
_=R
L=m.G0
N=m.G4
if L-N<65536{goto e
}
O=m.G0
m.G0=O-32
P=int32(*_u8(a,uint32(l0)+120))
if P!=0{goto f
}
if l1<0{goto g
}
d=l1
h:v= *_i32(a,uint32(l0)+72)
if 0<v{goto i
}
ab= *_i32(a,uint32(l0)+92)
e=ab
a:f=e
b:ac=m.G0
m.G0=ac+32
return f
e:base.Wasm_trap_unreachable()
for{}
f:Q=Fn32968(m,l0,base.F64_convert_i64_s(l1))
a=m.M
f=Q
goto b
g:u= *_i32(a,uint32(l0)+80)
if u!=0{e=u
goto a
}
d=0-l1
goto h
i:w= *_i32(a,uint32(l0)+68)
i=0
j=v
j:k=int32(uint32(i+j)>>1)
x= *_i32(a,uint32(w+k<<2))
h= *_i64(a,uint32(x))
if h==d{e=x
goto a
}
R=base.B2i32(d<h)
if d<h{goto k
}
l=k+1
l:if d<h{goto m
}
b=j
n:if l<b{i=l
j=b
goto j
}
if b==0{goto o
}
c= *_i32(a,uint32(w+b<<2-4))
n= *_i32(a,uint32(c)+80)
if n!=0{goto p
}
q:o=0
p= *_i32(a,uint32(c)+84)
if p==o{g=o
goto c
}
W= *_i32(a,uint32(p))
X= *_i32(a,uint32(W)+56)
Y=m.T0[X].(func(*base.Module,int32)int32)(m,p)
a=m.M
Z=m.ExcPending
if Z!=0{goto d
}
if Y==0{g=o
goto c
}
r:y=0
z= *_i32(a,uint32(c)+8)
A=int32(*_u16(a,uint32(c)+12))
if z==y{goto s
}
F=base.I64_extend_i32_u(z)
if A&1!=0{goto t
}
r=1
u:B=int32(uint32(A)>>1)
if B!=0{goto v
}
K=r
w:t=K
x:ad=base.I64_rem_s(d,t)
if ad!=0{g=y
goto c
}
ae= *_i64(a,uint32(c))
af=base.I64_rem_s(ae,t)
g=base.B2i32(af!=0)
c:if g==0{e=c
goto a
}
if b==1{goto y
}
D=0
E= *_i32(a,uint32(l0)+68)
if E==D{e=D
goto a
}
aa= *_i32(a,uint32(E+b<<2-8))
f=aa
goto b
k:l=i
goto l
m:b=k
goto n
o:f=0
goto b
p:S= *_i32(a,uint32(n))
T= *_i32(a,uint32(S)+56)
U=m.T0[T].(func(*base.Module,int32)int32)(m,n)
a=m.M
V=m.ExcPending
if V!=0{goto d
}
if U!=0{goto r
}
goto q
d:return 0
s:t=0
goto x
t:r=F
goto u
v:q=B
s=F
G=r
z:H=s*s
if q&1!=0{goto A
}
I=1
B:J=I*G
C=int32(uint32(q)>>1)&32767
if C!=0{q=C
s=H
G=J
goto z
}
K=J
goto w
A:I=H
goto B
y:f=0
goto b
}
func Fn32982(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var n,b,o,e,p,q,r,s,f,t,u,v,w,g,x,y int32
var z,A,B,C,c,D,h,i,E,F,G,H,I,J,K,L int32
var j,N,O,P,Q,R,S,d,T,k,l,U,V,W,X int32
var Y,Z int64
var aa float64
_,_,_,_,_,_,_,_=y,A,E,G,O,Q,U,W
n=m.G0
b=n-160
m.G0=b
o= *_i32(a,uint32(l5))
if 0<o{goto b
}
e= *_i32(a,uint32(l0)+8)
if e!=0{goto c
}
f= *_i32(a,uint32(l0)+12)
if f==0{goto b
}
if l1<=9007199254740991{goto d
}
I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(I)+32)
Z=m.T0[J].(func(*base.Module,int32,int64)int64)(m,l0,l1)
a=m.M
K=2
*_u16(a,uint32(b)+100)=uint16(K)
*_i32(a,uint32(b)+96)=26254004
L= *_i32(a,uint32(l0)+12)
j=Fn32039(m,b,Z)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn32064(m,L,j,b+96,l5)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn32044(m,j)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0)+4)
d=0
T= *_i32(a,uint32(b)+104)
k=int32(*_i16(a,uint32(b)+100))
if k<d{goto e
}
l=k>>5
f:U=Fn35558(m,l2,S+l3,d,b+96,d,l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn35521(m,b+96)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:m.G0=b+160
return
c:p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p)+32)
Y=m.T0[q].(func(*base.Module,int32,int64)int64)(m,l0,l1)
a=m.M
r= *_i32(a,uint32(l0)+4)
Fn32966(m,e,Y,l2,r+l3,l4,l5)
a=m.M
s=m.ExcPending
if s==0{goto b
}
a:return
d:t=2
*_u16(a,uint32(b)+100)=uint16(t)
*_i32(a,uint32(b)+96)=26254004
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u)+36)
aa=m.T0[v].(func(*base.Module,int32,float64)float64)(m,l0,base.F64_convert_i64_s(l1))
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=Fn32038(m,b,aa)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn32064(m,f,g,b+96,l5)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn32044(m,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+4)
c=0
D= *_i32(a,uint32(b)+104)
h=int32(*_i16(a,uint32(b)+100))
if h<c{goto g
}
i=h>>5
h:E=Fn35558(m,l2,C+l3,c,b+96,c,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn35521(m,b+96)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
g:i=D
goto h
e:l=T
goto f
}
func Fn33065(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,j,b,k,l,n,o,p,q,d,e,r,s,f,t,u int32
var v,w,x,g,D,y,h,z,A,B,i,E,F,G,H,I int32
var J,K,L,N,O,C int64
c=0
if l2<2{goto a
}
j=l2&3
if 4<=uint32(l2){goto c
}
r=c
s=c
d:f=l1+s<<3
t=r
u=j
e:O= *_i64(a,uint32(f))
if O&281470698455103==0{goto f
}
v=2
g:w=v+t
x=u-1
if x!=0{f=f+8
t=w
u=x
goto e
}
g=w
h:D= *_i32(a,uint32(l0)+4)
y=8
C= *_i64(a,uint32(l1+l2<<3-y))
h=base.I32_wrap_i64(C)
z=int32(uint32(h)>>(uint(y)%32))
A=base.I32_wrap_i64(int64(uint64(C)>>32))
B=z&65280|A<<16|h&63
if B==0{goto i
}
i=B|192
j:E=Fn35250(m,D,i)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if g<=E{goto a
}
G= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(l0)+8)
Fn35257(m,G,i,g,H)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
a:return
c:b=l1
k=c
l=c
k:J= *_i64(a,uint32(b))
if J&281470698455103==0{goto l
}
n=2
m:K= *_i64(a,uint32(b+8))
if K&281470698455103==0{goto n
}
o=2
o:L= *_i64(a,uint32(b+16))
if L&281470698455103==0{goto p
}
p=2
q:N= *_i64(a,uint32(b+24))
if N&281470698455103==0{goto r
}
q=2
s:d=n+k+o+p+q
e=l+4
if l2&2147483644!=e{b=b+32
k=d
l=e
goto k
}
if j==0{g=d
goto h
}
r=d
s=e
goto d
l:n=1
goto m
n:o=1
goto o
p:p=1
goto q
r:q=1
goto s
f:v=1
goto g
i:i=z&255|(int32(uint32(h)>>16)&65280|A&-65536)
goto j
b:return
}
func Fn33201(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,ao,q,r,g,s,S,t,T,ap,U,aq,b,u,ar,v int32
var V,w,x,as,y,z,A,h,at,au,av,aw,ax,i,j,d int32
var e,k,ay,B,W,az,X,aA,Y,l,Z,aa,ab,ac,ad,f int32
var aB,C,D,E,ae,af,aC,ag,aD,ah,n,ai,aj,aE,aF,F int32
var aG,G,H,o,I,ak,J,al,aH,am,aI,c,K,aJ,L,an int32
var N,O,aK,P,Q,R int32
p= *_i32(a,uint32(l0)+8)
ao= *_i32(a,uint32(p)+8)
q=int32(*_i16(a,uint32(p)+4))
if q<0{goto h
}
r=q>>5
i:if r<=l1{A=l1
goto b
}
g=l1
s=p
S=q
t=l1<<1
T=r
j:if uint32(g)<uint32(T){goto k
}
b=65535
l:u=0
if b<u{v=u
goto c
}
if uint32(b)<=255{goto m
}
if 27<uint32(b-8206){v=u
goto c
}
v=base.B2i32(uint32(b-8232)<4294967272)
c:V=v
n:if V==0{A=g
goto b
}
w=g+1
x= *_i32(a,uint32(l0)+8)
as= *_i32(a,uint32(x)+8)
y=int32(*_i16(a,uint32(x)+4))
if y<0{goto o
}
z=y>>5
p:if w<z{g=w
s=x
S=y
t=t+2
T=z
goto j
}
A=w
b:h=Fn33202(m,l0,A,l2,l3)
a=m.M
at=m.ExcPending
if at!=0{goto q
}
au= *_i32(a,uint32(l3))
if 0<au{goto a
}
av=int32(*_u16(a,uint32(l2)+4))
if 31<uint32(av){goto a
}
*_i32(a,uint32(l0)+24)=8848730
*_i32(a,uint32(l3))=3
aw= *_i32(a,uint32(l0)+20)
if aw==0{goto a
}
ax=m.G0
i=ax-16
m.G0=i
j= *_i32(a,uint32(l0)+20)
if j!=0{goto r
}
s:m.G0=i+16
a:F= *_i32(a,uint32(l0)+8)
aG= *_i32(a,uint32(F)+8)
G=int32(*_i16(a,uint32(F)+4))
if G<0{goto t
}
H=G>>5
u:if H<=h{R=h
goto d
}
o=h
I=F
ak=G
J=h<<1
al=H
v:if uint32(o)<uint32(al){goto w
}
c=65535
x:K=0
if c<K{L=K
goto e
}
if uint32(c)<=255{goto y
}
if 27<uint32(c-8206){L=K
goto e
}
L=base.B2i32(uint32(c-8232)<4294967272)
e:an=L
z:if an==0{R=o
goto d
}
N=o+1
O= *_i32(a,uint32(l0)+8)
aK= *_i32(a,uint32(O)+8)
P=int32(*_i16(a,uint32(O)+4))
if P<0{goto A
}
Q=P>>5
B:if N<Q{o=N
I=O
ak=P
J=J+2
al=Q
goto v
}
R=N
d:return R
h:r=ao
goto i
k:ap= *_i32(a,uint32(s)+16)
if S&2!=0{goto C
}
U=ap
D:aq=int32(*_u16(a,uint32(U+t)))
b=aq
goto l
C:U=s+6
goto D
m:ar=int32(*_u8(a,uint32(b)+uint32(_consts[169])))
V=int32(uint32(ar)>>2)&1
goto n
o:z=as
goto p
q:return 0
r: *_i32(a,uint32(j))=0
d= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(j)+4)=d
e= *_i32(a,uint32(l0)+8)
if d<16{l=0
goto f
}
k=d-15
ay= *_i32(a,uint32(e)+8)
B=int32(*_i16(a,uint32(e)+4))
if B<0{goto E
}
W=B>>5
F:if uint32(W)<=uint32(k){l=k
goto f
}
az= *_i32(a,uint32(e)+16)
if B&2!=0{goto G
}
X=az
H:aA=int32(*_u16(a,uint32(k<<1+X)))
if aA&64512==56320{goto I
}
Y=k
J:l=Y
f:Z=d-l
aa=8
ab=j+aa
Fn35542(m,e,l,Z,ab)
a=m.M
*_i32(a,uint32(i)+12)=ab
ac= *_i32(a,uint32(l0)+20)
ad=0
*_u16(a,uint32(ac+Z<<1+aa))=uint16(ad)
f= *_i32(a,uint32(l0)+8)
aB= *_i32(a,uint32(f)+8)
C=int32(*_i16(a,uint32(f)+4))
if C<ad{goto K
}
D=C>>5
L:E= *_i32(a,uint32(l0)+36)
ae=D-E
if ae<16{n=ae
goto g
}
af=E+14
if uint32(D)<=uint32(af){n=15
goto g
}
aC= *_i32(a,uint32(f)+16)
if C&2!=0{goto M
}
ag=aC
N:aD=int32(*_u16(a,uint32(af<<1+ag)))
if aD&64512==55296{goto O
}
ah=15
P:n=ah
g:ai=40
aj=ac+ai
Fn35542(m,f,E,n,aj)
a=m.M
*_i32(a,uint32(i)+8)=aj
aE= *_i32(a,uint32(l0)+20)
aF=0
*_u16(a,uint32(aE+n<<1+ai))=uint16(aF)
goto s
E:W=ay
goto F
G:X=e+6
goto H
I:Y=d-14
goto J
K:D=aB
goto L
M:ag=f+6
goto N
O:ah=14
goto P
t:H=aG
goto u
w:aH= *_i32(a,uint32(I)+16)
if ak&2!=0{goto Q
}
am=aH
R:aI=int32(*_u16(a,uint32(am+J)))
c=aI
goto x
Q:am=I+6
goto R
y:aJ=int32(*_u8(a,uint32(c)+uint32(_consts[169])))
an=int32(uint32(aJ)>>2)&1
goto z
A:Q=aK
goto B
}
func Fn33344(m*base.Module,l0 int32)int32{a:=m.M
var p,q,r,c,s,b,t,g,u,v,h,w,x,y,i,z int32
var A,j,B,C,d,D,E,F,G,H,e,I,k,J,K,L int32
var l,n,N,O,o,P,f,Q,R,S,T,U int32
_,_,_,_=u,w,z,K
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
m.G0=r-32
c=Fn34278(m,284)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c!=0{goto d
}
e:U=m.G0
m.G0=U+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:b=Fn31847(m,c,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+92)=0
*_i32(a,uint32(b))=25880400
g=96
u=Fn35514(m,b+g,l0+g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=160
w=Fn35514(m,b+h,l0+h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+224)=0
y= *_i32(a,uint32(l0)+228)
*_i32(a,uint32(b)+228)=y
i=232
z=Fn34402(m,b+i,l0+i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=0
*_i32(a,uint32(b)+272)=j
*_i32(a,uint32(b)+280)=j
B= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(b)+268)=B
C= *_i32(a,uint32(l0)+276)
*_i32(a,uint32(b)+276)=C
d= *_i32(a,uint32(l0)+92)
if d!=0{goto f
}
g:H= *_i32(a,uint32(l0)+224)
if H!=0{goto h
}
i:l= *_i32(a,uint32(b)+268)
if l<=0{goto b
}
n=Fn34278(m,l*12)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+272)=n
O= *_i32(a,uint32(b)+268)
o=O*12
if o==0{goto b
}
P= *_i32(a,uint32(l0)+272)
base.MemoryCopy(m,n,P,o)
b:f= *_i32(a,uint32(l0)+280)
if f!=0{goto j
}
k:goto e
f:D= *_i32(a,uint32(d))
E= *_i32(a,uint32(D)+16)
F=m.T0[E].(func(*base.Module,int32)int32)(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+92)=F
goto g
h:e=Fn34278(m,68)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if e!=0{goto l
}
m: *_i32(a,uint32(b)+224)=e
goto i
l:k=4
J= *_i32(a,uint32(l0)+224)
K=Fn35514(m,e+k,J+k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto m
j:Q= *_i32(a,uint32(f))
R= *_i32(a,uint32(Q)+16)
S=m.T0[R].(func(*base.Module,int32)int32)(m,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+280)=S
goto k
}
func Fn33402(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var o,p,g,b,q,r,c,s,t,h,d,u,v,w,x,y int32
var z,i,A,B,C,D,E,j,F,k,G,H,I,J,l,e int32
var K,f,L,n,N,O,P,Q int32
_,_=N,P
o=m.G0
p=m.G4
if o-p<65536{goto d
}
g=m.G0
b=g+ -64
m.G0=b
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(q)+24)
c=Fn34560(m,r,l1,l2,0,l4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l4))
if 0<t{goto b
}
h= *_i32(a,uint32(l3)+16)
if 0<h{goto e
}
d= *_i32(a,uint32(l3)+12)
u= *_i32(a,uint32(l3)+8)
if u<=d{goto f
}
i=d
g:A= *_i32(a,uint32(l3)+4)
B=1
*_u8(a,uint32(i+A))=uint8(B)
h:C= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(l3)+12)=C+1
i:if l1==c{goto j
}
D=Fn33362(m,0,l1,(c-l1)>>1,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=D
k:if l2!=0{goto l
}
F=int32(*_u16(a,uint32(c)))
if F==0{goto b
}
k= -1
m:G=2
*_u16(a,uint32(b)+4)=uint16(G)
*_i32(a,uint32(b))=26254004
H= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(H)+24)
Fn34561(m,I,c,l2,b,k,l4)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
l=int32(*_u16(a,uint32(b)+4))
e=base.I32_extend16_s(l)
if l&17!=0{f=0
goto c
}
if e&2!=0{f=g+ -58
goto c
}
K= *_i32(a,uint32(b)+16)
f=K
c:L= *_i32(a,uint32(b)+8)
if e<0{goto n
}
n=e>>5
o:N=Fn33362(m,j,f,n,l3)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn35521(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=b- -64
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e: *_i32(a,uint32(l3)+16)=h-1
goto i
f:v= *_i32(a,uint32(l3))
w= *_i32(a,uint32(v)+24)
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,l3,1,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto h
}
z= *_i32(a,uint32(l3)+12)
i=z
goto g
j:j=0
goto k
l:if l2==c{goto b
}
k=(l2-c)>>1
goto m
n:n=L
goto o
}
func Fn33846(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,r,d,f,s,l,g,n,o,t,u,v,w,x,b int32
var y,z,p,h,e,A,B,i,C,D,E,F,G,q,H,j int32
var I float64
_=F
k=0
c= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0))
if c==r{goto e
}
f:b=Fn34278(m,80)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b!=0{goto g
}
h:q= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=q+1
H= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(H+q<<2))=b
j=b
b:return j
e:if c==8{goto i
}
d=c<<1
j:if d<=0{j=k
goto b
}
f=Fn34278(m,d<<2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if f==0{j=k
goto b
}
if c<=0{goto c
}
l= *_i32(a,uint32(l0)+8)
if c<l{goto k
}
g=l
l:if g<d{goto m
}
n=d
n:o=n<<2
if o==0{goto c
}
t= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,f,t,o)
c:u=int32(*_u8(a,uint32(l0)+12))
if u!=0{goto o
}
p:x=1
*_u8(a,uint32(l0)+12)=uint8(x)
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+4)=f
goto f
i:d=32
goto j
a:return 0
k:g=c
goto l
m:n=g
goto n
o:v= *_i32(a,uint32(l0)+4)
Fn34280(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto p
g:z=2
*_u16(a,uint32(b)+20)=uint16(z)
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+16)=26254004
p= *_i32(a,uint32(l1)+4)
if p!=0{goto q
}
h=9844351
r:e=Fn37997(m,h)
a=m.M
if e==0{goto s
}
Fn33742(m,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=Fn34278(m,e+1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+4)=i
if i==0{goto d
}
if e!=0{goto t
}
u:D= *_i32(a,uint32(b)+4)
E=0
*_u8(a,uint32(D+e))=uint8(E)
d:I= *_f64(a,uint32(l1)+8)
*_f64(a,uint32(b)+8)=I
F=Fn35527(m,b+16,l1+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto h
q:h=p
goto r
s:Fn33742(m,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto d
t:base.MemoryCopy(m,i,h,e)
goto u
}
func Fn33858(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,v,e,w,k,l,n,b,x,y,f,o,g,z,p,A int32
var B,c,h,C,q,i,r,s,D,E,F,G,H,d,I,t int32
var J,u,K int32
_=x
j=0
v= *_i32(a,uint32(l1)+4)
if j<v{goto e
}
f:return
e:e=j
g:w= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(w+e<<2))
l= *_i32(a,uint32(k)+8)
n= *_i32(a,uint32(k))
b= *_i32(a,uint32(l0))
x=base.B2i32(b<=0)
if b<=0{goto c
}
y= *_i32(a,uint32(l0)+4)
f=y
o=b
h:g= *_i32(a,uint32(f))
z= *_i32(a,uint32(g))
if n!=z{goto i
}
A= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=A+l2*l
a:u=e+1
K= *_i32(a,uint32(l1)+4)
if u<K{e=u
goto g
}
goto f
c:B= *_i32(a,uint32(l0)+8)
if B==b{goto j
}
k:d=Fn34278(m,8)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if d!=0{goto l
}
m:t= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=t+1
J= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(J+t<<2))=d
goto a
i:p=o-1
if p!=0{f=f+4
o=p
goto h
}
goto c
j:if b==8{goto n
}
c=b<<1
o:if c<=0{goto a
}
h=Fn34278(m,c<<2)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if h==0{goto a
}
if b<=0{goto d
}
q= *_i32(a,uint32(l0)+8)
if b<q{goto p
}
i=q
q:if i<c{goto r
}
r=c
s:s=r<<2
if s==0{goto d
}
D= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,h,D,s)
d:E=int32(*_u8(a,uint32(l0)+12))
if E!=0{goto t
}
u:H=1
*_u8(a,uint32(l0)+12)=uint8(H)
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=h
goto k
n:c=32
goto o
b:return
p:i=b
goto q
r:r=i
goto s
t:F= *_i32(a,uint32(l0)+4)
Fn34280(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto u
l: *_i32(a,uint32(d))=n
*_i32(a,uint32(d)+4)=l2*l
goto m
}
func Fn33970(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var u,b,v,w,x,f,g,y,z,h,A,i,j,B,C,D int32
var E,F,k,G,l,n,H,I,J,o,p,K,L,N,q,O int32
var r,s,P,Q,t,R,S,T,c,d,e,U,V,W,X int32
_,_,_,_,_=v,B,H,P,R
u=m.G0
b=u-16
m.G0=b
v=Fn35527(m,l3,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l3)+8)
f=int32(*_i16(a,uint32(l3)+4))
if f<0{goto d
}
g=f>>5
e:if g==0{goto f
}
g:D=45
*_u16(a,uint32(b)+10)=uint16(D)
E=Fn35502(m,l3,b+10,0,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k=0
G= *_i32(a,uint32(l1)+8)
l=int32(*_i16(a,uint32(l1)+4))
if l<k{goto h
}
n=l>>5
i:H=Fn35560(m,E,l1,k,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l2)+8)
o=int32(*_i16(a,uint32(l2)+4))
if o<0{goto j
}
p=o>>5
k:if p!=0{goto l
}
m:t=0
*_u16(a,uint32(b)+14)=uint16(t)
R=Fn35502(m,l3,b+14,t,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l3)+8)
c=int32(*_i16(a,uint32(l3)+4))
if c<0{goto n
}
d=c>>5
o:e=d-1
if e!=0{goto c
}
if c&1==0{goto c
}
U=int32(*_u8(a,uint32(l3)+4))
if U&1!=0{goto p
}
b:m.G0=b+16
return
a:return
d:g=x
goto e
f:y=int32(*_u8(a,uint32(l3)+4))
if y&1!=0{goto q
}
r:h=0
A= *_i32(a,uint32(l3)+8)
i=int32(*_i16(a,uint32(l3)+4))
if i<h{goto s
}
j=i>>5
t:B=Fn35518(m,l3,h,j,25890002,0,3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto g
q:z=2
*_u16(a,uint32(l3)+4)=uint16(z)
goto r
s:j=A
goto t
h:n=G
goto i
j:p=J
goto k
l:K=47
*_u16(a,uint32(b)+12)=uint16(K)
L=Fn35502(m,l3,b+12,0,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
q=0
O= *_i32(a,uint32(l2)+8)
r=int32(*_i16(a,uint32(l2)+4))
if r<q{goto u
}
s=r>>5
v:P=Fn35560(m,L,l2,q,s)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto m
u:s=O
goto v
c:if d==0{goto b
}
if d<=1024{goto w
}
*_i32(a,uint32(l3)+8)=e
X=c|65504
*_u16(a,uint32(l3)+4)=uint16(X)
goto b
n:d=T
goto o
p:V=2
*_u16(a,uint32(l3)+4)=uint16(V)
goto b
w:W=c&31|e<<5
*_u16(a,uint32(l3)+4)=uint16(W)
goto b
}
func Fn34063(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var x,y,z,A,b,k,B,f,l,C,n,D,g,o,E,p int32
var F,c,q,e,h,r,G,i,s,H,t,I,j,u,J,v int32
var K,w,d,L,N,O,P int32
x=m.G0
y=m.G4
if x-y<65536{goto c
}
z=m.G0
m.G0=z-32
A=2
*_u16(a,uint32(l0)+4)=uint16(A)
*_i32(a,uint32(l0))=26254004
b= *_i32(a,uint32(l3)+4)
if l4<=b{goto a
}
k=l2+6
B= *_i32(a,uint32(l2)+8)
f=int32(*_i16(a,uint32(l2)+4))
if f<0{goto d
}
l=f>>5
e:if uint32(b)<uint32(l){goto f
}
g=65535
g:o=1
E=Fn34921(m,g,o)
a=m.M
if int32(uint32(E)>>24)&o==0{goto a
}
p=1
F=Fn34921(m,g,p)
a=m.M
if int32(uint32(F)>>25)&p==0{goto a
}
if l4<b{goto h
}
c=l4
i:if c==b+1{goto j
}
q=1
e=q
h=b<<(uint(q)%32)+2
k:r=e+b
G= *_i32(a,uint32(l2)+8)
i=int32(*_i16(a,uint32(l2)+4))
if i<0{goto l
}
s=i>>5
m:if uint32(r)<uint32(s){goto n
}
j=65535
o:if e==0{goto p
}
q:v=1
K=Fn34921(m,j,v)
a=m.M
if int32(uint32(K)>>25)&v==0{d=r
goto b
}
w=e+1
if b-c+w!=0{e=w
h=h+2
goto k
}
d=c
b:if d==b{goto a
}
*_i32(a,uint32(l3)+4)=d
L= *_i32(a,uint32(l2))
N= *_i32(a,uint32(L)+12)
m.T0[N].(func(*base.Module,int32,int32,int32,int32))(m,l2,b,d,l0)
a=m.M
O=m.ExcPending
if O!=0{goto r
}
a:P=m.G0
m.G0=P+32
return
c:base.Wasm_trap_unreachable()
for{}
d:l=B
goto e
f:C= *_i32(a,uint32(l2)+16)
if f&2!=0{goto s
}
n=C
t:D=int32(*_u16(a,uint32(b<<1+n)))
g=D
goto g
s:n=k
goto t
h:c=b
goto i
j:d=c
goto b
l:s=G
goto m
n:H= *_i32(a,uint32(l2)+16)
if i&2!=0{goto u
}
t=H
v:I=int32(*_u16(a,uint32(t+h)))
j=I
goto o
u:t=k
goto v
p:u=1
J=Fn34921(m,j,u)
a=m.M
if int32(uint32(J)>>24)&u==0{goto a
}
goto q
r:return
}
func Fn34447(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,z,b,A,B,C,k,D,E,F,G,H,I,l,n,o int32
var p,c,J,K,q,f,r,L,s,d,e,t,u,v,g,N int32
var O,h,w,P,Q,R,i,x,S,T,U,V,W int32
var y int64
_,_,_=J,P,S
j=0
z=m.G0
b=z-80
m.G0=b
*_i32(a,uint32(l0)+52)=j
*_i32(a,uint32(l0)+4)=40
*_u16(a,uint32(l0)+8)=uint16(j)
*_i32(a,uint32(l0))=l0+9
y= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+16)=y
*_i64(a,uint32(b)+8)=y
Fn35300(m,b+24,l1,b+8,l3)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(l3))
if 0<B{goto a
}
C= *_i32(a,uint32(b)+76)
k=3
if uint32(k)<uint32(C-k){goto a
}
D= *_i32(a,uint32(b)+24)
E=int32(*_i8(a,uint32(D)))
if base.B2i32(uint32((E&223-65)&255)<26)==0{goto a
}
F= *_i32(a,uint32(b)+24)
G=int32(*_i8(a,uint32(F)+1))
if base.B2i32(uint32((G&223-65)&255)<26)==0{goto a
}
H=int32(*(*uint8)(unsafe.Add(a,_consts[170])))
if H==0{goto e
}
f:s= *_i32(a,uint32(b)+24)
d=int32(*_i8(a,uint32(s)+1))
e=int32(*_i8(a,uint32(s)))
if base.B2i32(uint32((e&223-65)&255)<26)==0{goto a
}
if base.B2i32(uint32((d&223-65)&255)<26)==0{goto a
}
if uint32((e-97)&255)<26{goto g
}
t=e
h:u=26
if uint32((d-97)&255)<uint32(u){goto i
}
v=d
j:g=base.I32_extend8_s(t)*u+base.I32_extend8_s(v)-1755
if g<0{goto a
}
N= *_i32(a,uint32(int32(uint32(g)>>3)&536870908)+uint32(_consts[171]))
if int32(uint32(N)>>(uint(g)%32))&1==0{goto a
}
O= *_i32(a,uint32(b)+24)
h=int32(*_i8(a,uint32(O)))
if uint32((h-97)&255)<26{goto k
}
w=h
l:P=Fn34273(m,l0,base.I32_extend8_s(w),l3)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
R= *_i32(a,uint32(b)+24)
i=int32(*_i8(a,uint32(R)+1))
if uint32((i-97)&255)<26{goto m
}
x=i
n:S=Fn34273(m,l0,base.I32_extend8_s(x),l3)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
a:U=int32(*_u8(a,uint32(b)+32))
if U!=0{goto o
}
c:m.G0=b+80
return
b:return
e: *(*int32)(unsafe.Add(a,_consts[172]))=25897988
base.MemoryCopy(m,int32(28249948),int32(25898000),int32(88))
I=int32(*(*uint8)(unsafe.Add(a,_consts[173])))
if I!=0{goto d
}
l= *(*int32)(unsafe.Add(a,_consts[174]))
if l==0{goto p
}
o=l
q:p= *(*int32)(unsafe.Add(a,_consts[175]))
if p==32{goto r
}
q=o
f=p
s: *(*int32)(unsafe.Add(a,_consts[175]))=f+1
r=q+f<<2
*_i32(a,uint32(r+132))=0
*_i32(a,uint32(r+4))=22362
d:L=1
*(*uint8)(unsafe.Add(a,_consts[170]))=uint8(L)
goto f
p:n=28254756
*(*int32)(unsafe.Add(a,_consts[174]))=n
o=n
goto q
r:c=Fn38024(m,260,1)
a=m.M
if c==0{goto d
}
J=28254744
K= *(*int32)(unsafe.Add(a,_consts[174]))
*_i32(a,uint32(c))=K
*(*int32)(unsafe.Add(a,_consts[174]))=c
q=c
f=0
goto s
g:t=e-32
goto h
i:v=d-32
goto j
k:w=h-32
goto l
m:x=i-32
goto n
o:V= *_i32(a,uint32(b)+24)
Fn34280(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto c
goto c
}
func Fn35165(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,c,w,x,d,y,z,g,A,k,l,B,n,o,h,p int32
var q,b,C,e,D,i,j,r,s,f,t,u int32
if 65536<=l1{goto d
}
e:c= *_i32(a,uint32(l0)+52)
w=int32(*_u8(a,uint32(l0)+200))
switch w{case 0:goto f
case 1:goto g
default:u= -1
}
h:return u
a:q= *_i32(a,uint32(l0)+224)
if q==0{goto i
}
b=0
C=m.G0
e=C-16
m.G0=e
D=Fn35055(m,q,l1,b,b,b,b,e+12,l3,1)
a=m.M
if D<2{f=b
goto b
}
i= *_i32(a,uint32(e)+12)
j=int32(uint32(i)>>24)&31
if 3<uint32(j){f=b
goto b
}
*_i32(a,uint32(l2))=i&16777215
r=0
if i<r{goto j
}
s=r-j
k:f=s
b:m.G0=e+16
t=f>>31
u=f^t-t
goto h
d:v=int32(*_u8(a,uint32(l0)+201))
if v&1==0{goto a
}
goto e
g:A= *_i32(a,uint32(l0)+188)
k=2
l=1
B=int32(*_u16(a,uint32(c+l1>>10<<(uint(l)%32))))
n= *_i32(a,uint32(c+int32(uint32(l1)>>(uint(k)%32))&252+B<<(uint(k)%32)))
o=l1&15
h=int32(*_u16(a,uint32(A+n<<5&2097120+o<<(uint(l)%32))))
if int32(uint32(n)>>(uint(o)%32))&65536==0{goto l
}
m: *_i32(a,uint32(l2))=h
if uint32(h)<256{goto n
}
p=2
o:return p
f:x= *_i32(a,uint32(l0)+188)
d=1
y=int32(*_u16(a,uint32(c+l1>>10<<(uint(d)%32))))
z=int32(*_u16(a,uint32(c+int32(uint32(l1)>>3)&126+y<<(uint(d)%32))))
g=int32(*_u16(a,uint32(x+l1&15<<(uint(d)%32)+z<<(uint(d)%32))))
if l3!=0{goto p
}
if uint32(g&65535)<3072{goto a
}
q: *_i32(a,uint32(l2))=g&255
return 1
p:if 2047<uint32(g&65535){goto q
}
goto a
l:if l3!=0{goto c
}
if uint32(l1-57344)<6400{goto c
}
if 131071<uint32(l1-983040){goto a
}
c:if h==0{goto a
}
goto m
n:p=1
goto o
i:return 0
j:s=j
goto k
}
func Fn35192(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var J,f,g,K,o,h,e,i,j,c,s,t,u,L,v,k int32
var d,w,N,O,x,y,P,z,p,b,Q,R,S,T,U,l int32
var V,A,W,B,C,q,D,E,X,r,F,G,Y,H,Z,I int32
var aa,n int32
_=K
J=m.G0
f=J-16
m.G0=f
g=l3-l2
K=base.B2i32(g<8)
if g<8{goto e
}
o=7
f: *_i32(a,uint32(f)+12)=o
if g<8{goto g
}
h=l3-7
h:e=f+12
if l1&192!=128{goto a
}
i= *_i32(a,uint32(e))
if i<=0{goto a
}
j=i-1
c=int32(*_u8(a,uint32(h+j)))
if uint32((c+62)&255)<=50{goto i
}
if j<=0{goto a
}
if-65<base.I32_extend8_s(c){goto a
}
v=l1&63
k=i-2
d=int32(*_u8(a,uint32(h+k)))
if uint32((d+32)&255)<=20{goto j
}
if k<=0{goto a
}
if-65<base.I32_extend8_s(d){goto a
}
x=i-3
y=int32(*_u8(a,uint32(h+x)))
if 4<uint32((y+16)&255){goto a
}
P=int32(*_u8(a,uint32(int32(uint32(d)>>4))+uint32(_consts[176])))
z=y&7
if int32(uint32(P)>>(uint(z)%32))&1==0{goto a
}
*_i32(a,uint32(e))=x
p=d<<12&258048|z<<18|(c<<6&4032|v)
d:b=p
b:Q= *_i32(a,uint32(f)+12)
if uint32(b)<=65535{goto k
}
if uint32(b)<=1114111{goto l
}
aa= *_i32(a,uint32(l0)+12)
n=aa-1
c:m.G0=f+16
return o-Q|n<<3
e:o=g
goto f
g:h=l2
goto h
m:p= -1
goto d
a:goto m
i:if uint32(c)<=223{goto n
}
if uint32(c)<=239{goto o
}
t=c&7
u=int32(uint32(l1)>>4)&11+26275337
p:L=int32(*_u8(a,uint32(u)))
if int32(uint32(L)>>(uint(t)%32))&1==0{goto a
}
*_i32(a,uint32(e))=j
b= -1
goto b
n: *_i32(a,uint32(e))=j
b=l1&63|c<<6-12288
goto b
o:s=5
t=int32(uint32(l1)>>(uint(s)%32))&s
u=c&15+9432376
goto p
j:if uint32(d)<=239{goto q
}
O=int32(*_u8(a,uint32(int32(uint32(c)>>4))+uint32(_consts[176])))
if int32(uint32(O)>>(uint(d&7)%32))&1==0{goto a
}
*_i32(a,uint32(e))=k
b= -1
goto b
q:w=d&15
N=int32(*_u8(a,uint32(w)+uint32(_consts[177])))
if int32(uint32(N)>>(uint(int32(uint32(c)>>5))%32))&1==0{goto a
}
*_i32(a,uint32(e))=k
p=c<<6&4032|w<<12|v
goto d
k:R= *_i32(a,uint32(l0))
S=int32(*_u16(a,uint32(R+int32(uint32(b)>>5)&134217726)))
n=S+b&63
goto c
l:T= *_i32(a,uint32(l0)+16)
if T<=b{goto r
}
l= *_i32(a,uint32(l0))
V=int32(*_u8(a,uint32(l0)+22))
if V!=0{goto s
}
A=2040
t:W=int32(*_u16(a,uint32(l+int32(uint32(b)>>13)&524286+A)))
B=int32(*_i16(a,uint32(l+int32(uint32(b)>>8)&62+W<<1)))
C=B&65535
q=int32(uint32(b)>>4)
D=q&31
if 0<=B{goto u
}
r=1
F=2
G=l+C&32767<<(uint(r)%32)+q&24<<(uint(r)%32)+int32(uint32(D)>>(uint(F)%32))&6
Y=int32(*_u16(a,uint32(G)))
H=q&7<<(uint(r)%32)
Z=int32(*_u16(a,uint32(G+H)+2))
I=Y<<(uint(H+F)%32)&196608|Z
v:n=I+b&15
goto c
r:U= *_i32(a,uint32(l0)+12)
n=U-2
goto c
s:A=128
goto t
u:E=1
X=int32(*_u16(a,uint32(l+D<<(uint(E)%32)+C<<(uint(E)%32))))
I=X
goto v
}
func Fn35283(m*base.Module,l0 int32)int32{b:=m.M
var l,g,h,e,d,i,c,f,n,z,o,p,A,q,k,B int32
var r,s,t,u,v,w,j,C,x,y,a int32
l= *(*int32)(unsafe.Add(b,uint32(l0)+20))
if l!=0{goto b
}
g= *(*int32)(unsafe.Add(b,uint32(l0)+8))
h= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if h<=g{a= -1
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(l0)))
d=int32(*(*int8)(unsafe.Add(b,uint32(e+g))))
i=d&255
if 0<=d{goto c
}
c=65533
f=g+1
if f==h{a=c
goto a
}
if 4294967264<=uint32(d){goto d
}
if uint32(d)<4294967234{a=c
goto a
}
w=f
j=i&31
e:C=int32(*(*uint8)(unsafe.Add(b,uint32(w+e))))
x=(C^ -128)&255
if 63<uint32(x){a=c
goto a
}
if uint32(j)<1024{goto f
}
y=int32(uint32(j)>>4)+55232
g:a=y
a:return a
b:return l&1023|56320
c:return i
d:if uint32(d)<=4294967279{goto h
}
if 4294967284<uint32(d){a=c
goto a
}
p=int32(*(*uint8)(unsafe.Add(b,uint32(f+e))))
A=int32(*(*int8)(unsafe.Add(b,uint32(int32(uint32(p)>>4))+uint32(_consts[178]))))
q=i-240
if int32(uint32(A)>>(uint(q)%32))&1==0{a=c
goto a
}
k=g+2
if k==h{a=c
goto a
}
B=int32(*(*uint8)(unsafe.Add(b,uint32(k+e))))
r=B^ -128
if 63<uint32(r&255){a=c
goto a
}
s=r
t=p&63|q<<6
u=k
i:v=u+1
if v==h{a=c
goto a
}
w=v
j=s&255|t<<6
goto e
h:n=i&15
z=int32(*(*uint8)(unsafe.Add(b,uint32(n)+uint32(_consts[177]))))
o=int32(*(*uint8)(unsafe.Add(b,uint32(f+e))))
if int32(uint32(z)>>(uint(int32(uint32(o)>>5))%32))&1==0{a=c
goto a
}
s=o&63
t=n
u=f
goto i
f:y=j<<6|x
goto g
}
func Fn35451(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,A,p,q,k,h,r,c,s,d,t,b,e,u,v,i int32
var f,w,B,g,j,l,C,D,E,F,G,H,I,x,y,z int32
var J,K,n int32
_=H
o=0
A= *_i32(a,uint32(l0)+36)
if A!=0{goto h
}
J=Fn35452(m,l0,l1,l2)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
n=J
f:return n
h:p= *_i32(a,uint32(l0)+40)
if p<=0{n=l1
goto f
}
q=p
k=o
h=o
i:r=1
c=h+r
s= *_i32(a,uint32(l0)+36)
d=int32(*_u16(a,uint32(s+h<<(uint(r)%32))))
if d&64512!=55296{b=d
e=c
goto d
}
if c==q{b=d
e=c
goto d
}
t=int32(*_u16(a,uint32(s+c<<1)))
if t&64512!=56320{b=d
e=c
goto d
}
b=d<<10+t-56613888
e=h+2
d:if l2!=0{goto j
}
u=0
if b<32{goto k
}
if uint32(b)<127{i=u
goto e
}
if uint32(b)<160{goto l
}
if uint32(b)<55296{i=u
goto e
}
v=65534
if b&v==v{goto m
}
if uint32(b)<57344{goto n
}
if uint32(b-64976)<32{i=1
goto e
}
i=base.B2i32(1114111<uint32(b))
e:f=i
b:w=f
o:if w!=0{goto p
}
H=Fn35532(m,l1,b)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
if b==92{goto q
}
x=0
r:y=x
s:z= *_i32(a,uint32(l0)+40)
if e<z{q=z
k=y
h=e
goto i
}
n=l1
goto f
j:w=base.B2i32(uint32(b-127)<4294967201)
goto o
k:f=1
goto b
l:f=1
goto b
m:f=1
goto b
n:f=1
goto b
p:if k&-2147483647!=1{goto a
}
B= *_i32(a,uint32(l1)+8)
g=int32(*_i16(a,uint32(l1)+4))
if g<0{goto t
}
j=g>>5
u:l=j-1
if l!=0{goto g
}
if g&1==0{goto g
}
C=int32(*_u8(a,uint32(l1)+4))
if C&1!=0{goto v
}
a:Fn35836(m,l1,b)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
y=0
goto s
g:if j==0{goto a
}
if j<=1024{goto w
}
*_i32(a,uint32(l1)+8)=l
F=g|65504
*_u16(a,uint32(l1)+4)=uint16(F)
goto a
t:j=B
goto u
v:D=2
*_u16(a,uint32(l1)+4)=uint16(D)
goto a
w:E=g&31|l<<5
*_u16(a,uint32(l1)+4)=uint16(E)
goto a
c:return 0
q:x=k+1
goto r
}
func Fn35541(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var z,o,p,d,l,q,g,A,e,a,r,B,s,t,h,C int32
var u,j,v,w,n,i,x,k,D,E,y,f,c int32
z= *(*int32)(unsafe.Add(b,uint32(l0)+8))
o=int32(*(*uint16)(unsafe.Add(b,uint32(l0)+4)))
p=base.I32_extend16_s(o)
if p<0{goto d
}
d=p>>5
e:if l1<d{goto f
}
l=d
g:q=0
if q<=l1{goto h
}
g=q
i:A= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if o&2!=0{goto j
}
e=A
k:if 0<l2{goto l
}
if l2==0{c=g
goto a
}
if g<=0{c=g
goto a
}
n=0-l2
i=l
m:x=1
k=i-x
D=int32(*(*uint16)(unsafe.Add(b,uint32(e+k<<(uint(x)%32)))))
if D&64512!=56320{goto n
}
if uint32(i)<2{f=k
goto b
}
E=int32(*(*uint16)(unsafe.Add(b,uint32(e+i<<1-4))))
if E&64512==55296{goto o
}
y=k
p:f=y
b:if n<2{c=f
goto a
}
if 0<f{n=n-1
i=f
goto m
}
c=f
a:return c
d:d=z
goto e
f:l=l1
goto g
h:g=l
goto i
j:e=l0+6
goto k
l:a=g
r=l2+1
q:if a<d{goto r
}
if 0<=d{c=a
goto a
}
s=int32(*(*uint16)(unsafe.Add(b,uint32(e+a<<1))))
if s==0{c=a
goto a
}
t=s
s:h=a+1
if t&64512!=55296{j=h
goto c
}
if h==d{j=h
goto c
}
C=int32(*(*uint16)(unsafe.Add(b,uint32(e+h<<1))))
if C&64512==56320{goto t
}
u=h
u:j=u
c:v=1
w=r-v
if v<w{a=j
r=w
goto q
}
c=j
goto a
r:B=int32(*(*uint16)(unsafe.Add(b,uint32(e+a<<1))))
t=B
goto s
t:u=a+2
goto u
n:f=k
goto b
o:y=i-2
goto p
}
func Fn35602(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,o,f,g,h,p,i,j,q,r,k,s,c,l,t,n int32
var u,v,w,x,y,b,z,d int32
if 55296<=uint32(l1){goto c
}
c=1
l=int32(uint32(l1)>>4)&268435454
t=int32(*_u16(a,uint32(l)+uint32(_consts[179])))
n=l1&31
u=int32(*_u16(a,uint32(t<<3+n<<(uint(c)%32))+uint32(_consts[179])))
v=int32(*_u8(a,uint32(u<<2)+uint32(_consts[181])))
if v&c!=0{d=c
goto b
}
w=int32(*_u16(a,uint32(l)+uint32(_consts[182])))
b=w<<2+n
a:z=int32(*_u16(a,uint32(b<<1)+uint32(_consts[182])))
d=base.B2i32(z&31==9)
b:return d
d:if 1114111<uint32(l1){b=4756
goto a
}
x=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[183])))
y=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+x<<1)+uint32(_consts[182])))
b=l1&31+y<<2
goto a
c:if uint32(l1)<=65535{goto e
}
if 1114111<uint32(l1){i=6052
goto f
}
o=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[180])))
f=o
g=int32(uint32(l1)>>5)&63
g:h=1
p=int32(*_u16(a,uint32(g<<(uint(h)%32)+f<<(uint(h)%32))+uint32(_consts[179])))
i=l1&31+p<<2
f:j=1
q=int32(*_u16(a,uint32(i<<(uint(j)%32))+uint32(_consts[179])))
r=int32(*_u8(a,uint32(q<<2)+uint32(_consts[181])))
if r&j!=0{d=1
goto b
}
if 65535<uint32(l1){goto d
}
if uint32(l1)<56320{goto h
}
k=0
i:s=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+k)+uint32(_consts[182])))
b=l1&31+s<<2
goto a
e:if uint32(l1)<56320{goto j
}
e=0
k:f=int32(uint32(l1)>>5)
g=e
goto g
j:e=320
goto k
h:k=640
goto i
}
func Fn35828(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,G,j,d,q,H,I,J,K,g,k,b,l,r,L,N int32
var e,O,h,s,t,u,P,v,Q,w,x,n,o,p,c,y int32
var R,S,z,A,B,C,D int32
var i,E,F int64
_,_=J,R
f=0
G= *_i32(a,uint32(l5))
if G<=f{goto e
}
D=f
f:return D
e:if l4<0{goto c
}
if l2<l1{goto c
}
j=0
if base.B2i32(l3==j)&base.B2i32(l4!=j)==j{goto g
}
c: *_i32(a,uint32(l5))=1
return 0
g:d= *_i32(a,uint32(l0)+60)
i=int64(*_i32(a,uint32(l0)+80))
if l1<i{goto h
}
E=i
i:if 0<=l1{goto j
}
q=0
k:H= *_i32(a,uint32(d))
I= *_i32(a,uint32(H)+64)
J=m.T0[I].(func(*base.Module,int32,int32)int32)(m,d,q)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
g= *_i32(a,uint32(d)+8)
if l2<i{goto l
}
F=i
m:if 0<=l2{goto n
}
k=0
o:if k<=g{goto p
}
b=f
l=g
r=g
q:L= *_i32(a,uint32(d))
N= *_i32(a,uint32(L)+24)
e=m.T0[N].(func(*base.Module,int32)int32)(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if uint32(e)<65536{goto r
}
h=2
s:s=h+b
if s<=l4{goto t
}
*_i32(a,uint32(l5))=15
n=s
o=l+h
p=r
u:if o<k{b=n
l=o
r=p
goto q
}
c=n
y=p
v:R=Fn35827(m,l0,base.I64_extend_i32_s(y),1)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if l5==0{goto a
}
if c<0{goto a
}
z= *_i32(a,uint32(l5))
if 0<z{goto a
}
if c<l4{goto w
}
if l4==c{goto x
}
B=15
y:C=B
z: *_i32(a,uint32(l5))=C
a:D=c
goto f
h:E=l1
goto i
j:q=base.I32_wrap_i64(E)
goto k
b:return 0
l:F=l2
goto m
n:k=base.I32_wrap_i64(F)
goto o
p:c=f
y=g
goto v
d:x=l+h
n=w
o=x
p=x
goto u
r:h=1
goto s
t:if!(uint32(e)<=65535){u=l3+b<<1
P=int32(uint32(e)>>10)-10304
*_u16(a,uint32(u))=uint16(P)
v=2
Q=e&1023|56320
*_u16(a,uint32(u+v))=uint16(Q)
w=b+v
goto d
}
t=1
*_u16(a,uint32(l3+b<<(uint(t)%32)))=uint16(e)
w=b+t
goto d
w:A=0
*_u16(a,uint32(l3+c<<1))=uint16(A)
if z== -124{C=A
goto z
}
goto a
x:B= -124
goto y
}
func Fn35886(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,C,D,E,b,e,F,G,h,i,H,o,j,k,I,p int32
var J,K,L,N,q,O,P,l,c,f,r,Q,s,t,n,u int32
var R,v,w,S,x,y,T,z,A,B,U,d int32
g=0
C=m.G0
D=m.G4
if C-D<65536{goto e
}
E=m.G0
b=E-16
m.G0=b
e= *_i32(a,uint32(l0)+4)
F= *_i32(a,uint32(l0)+20)
if F!=0{goto f
}
if e<=0{goto b
}
G= *_i32(a,uint32(l0)+12)
h=G
i=g
g:H= *_i32(a,uint32(h))
if l1==H{l=e
c=i
goto c
}
o=i+1
if e!=o{h=h+4
i=o
goto g
}
b:d=0
a:m.G0=b+16
return d
e:base.Wasm_trap_unreachable()
for{}
c:f=1
if l<=c{d=f
goto a
}
r=c<<2
Q= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(r+Q))
t=l-1
if uint32(c)<uint32(t){goto h
}
A=t
i: *_i32(a,uint32(l0)+4)=A
if s==0{d=f
goto a
}
B= *_i32(a,uint32(l0)+16)
if B==0{d=f
goto a
}
m.T0[B].(func(*base.Module,int32))(m,s)
a=m.M
U=m.ExcPending
if U!=0{goto d
}
d=f
goto a
j:j=g
k=g
k:I= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(I+j))
*_i32(a,uint32(b)+8)=p
J= *_i32(a,uint32(l0)+20)
K= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=K
*_i32(a,uint32(b))=p
L=m.T0[J].(func(*base.Module,int32,int32)int32)(m,b+4,b)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
if L!=0{goto l
}
q=k+1
O= *_i32(a,uint32(l0)+4)
if q<O{j=j+4
k=q
goto k
}
goto b
f:if e<=0{goto b
}
*_i32(a,uint32(b)+12)=l1
goto j
l:P= *_i32(a,uint32(l0)+4)
l=P
c=k
goto c
d:return 0
h:n=r
u=c
m:R= *_i32(a,uint32(l0)+12)
v=R+n
w=4
S= *_i32(a,uint32(v+w))
*_i32(a,uint32(v))=S
x=1
y=u+x
T= *_i32(a,uint32(l0)+4)
z=T-x
if y<z{n=n+w
u=y
goto m
}
A=z
goto i
}
func Fn35986(m*base.Module,l0 int32){a:=m.M
var b,d,f,c,j,k,g,l,n,e,o,h,p,q,r,i int32
var s int32
b=l0
d=l0
g:f=int32(*_u8(a,uint32(b)))
if f!=37{goto h
}
c=int32(*_u8(a,uint32(b)+1))
j=c-48
if uint32(j&255)<10{goto a
}
switch c&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto a
default:i=l0
}
b:s=0
*_u8(a,uint32(i))=uint8(s)
return
i:i=d
goto b
c:goto i
d: *_u8(a,uint32(d))=uint8(p)
r=1
b=q+r
d=d+r
goto g
h:if f!=0{p=f
q=b
goto d
}
goto c
a:k=int32(*_u8(a,uint32(b)+2))
if uint32((k-48)&255)<10{goto j
}
switch k&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:i=l0
goto b
}
j:if uint32(c&255)<58{g=j
goto e
}
if uint32((c-65)&255)<=5{goto k
}
g=c-87
e:l=g<<4
*_u8(a,uint32(d))=uint8(l)
n=b+2
e=int32(*_i8(a,uint32(n)))
if e==0{goto c
}
o=e-48
if uint32(o)<10{h=o
goto f
}
if uint32(e-65)<=5{goto l
}
h=e-87
f:p=h+l
q=n
goto d
k:g=c-55
goto e
l:h=e-55
goto f
}
func Fn36236(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,B,k,l,C,D,o,b,E,p,e,q,r,F,s,G int32
var n,t,u,H,c,f,I,g,h,J,v,K,w,L,x,i int32
var N,O,j int32
var y,P,z,A int64
d=0
B= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l0)+8)
if k<=d{b=d
goto a
}
l= *_i32(a,uint32(B)+388)
if l==0{b=d
goto a
}
C= *_i32(a,uint32(l)+12)
if C<k{b=d
goto a
}
D= *_i32(a,uint32(l)+20)
o=92
b=D+k*o-o
a:if b==0{goto d
}
E= *_i32(a,uint32(b)+4)
if E!=1{goto e
}
p= -232
e= *_i32(a,uint32(b)+60)
q=e-60
if 28<uint32(q){j=p
goto b
}
if int32(1)<<(uint(q)%32)&268435461==0{j=p
goto b
}
r= *_i32(a,uint32(l0)+8)
if r<=0{goto f
}
F= *_i32(a,uint32(l0)+40)
s= *_i32(a,uint32(F)+40)
G= *_i32(a,uint32(s)+28)
n=G+r<<6
t=n-56
y= *_i64(a,uint32(t))
u=n-60
H= *_i32(a,uint32(u))
if H!=0{goto g
}
c=0
h:f=2
I= *_i32(a,uint32(l0))
if I==f{goto i
}
g=c+base.B2i32(e!=60)
h=1
c: *_i64(a,uint32(t))=y&-4294967296|base.I64_extend_i32_u(g)
*_i32(a,uint32(u))=1
J= *_i32(a,uint32(s)+24)
*_i32(a,uint32(n+-64))=J
v= *_i32(a,uint32(l0)+8)
if v<=0{j= -30
goto b
}
K= *_i32(a,uint32(l0)+40)
w= *_i32(a,uint32(K)+40)
L= *_i32(a,uint32(w)+28)
x=L+v<<6
i=x+h*12-60
P= *_i64(a,uint32(i)+4)
z=1
N= *_i32(a,uint32(i))
if N!=0{goto j
}
A=z
k: *_u32(a,uint32(i)+4)=uint32(A)
*_i32(a,uint32(i))=1
O= *_i32(a,uint32(w)+24)
*_i32(a,uint32(x+-64))=O
j=0
b:return j
d:return-30
e:return-30
f:return-30
g:c=base.I32_wrap_i64(y)
goto h
i:if e==88{g=c-1
h=f
goto c
}
if e!=60{g=c
h=f
goto c
}
g=c+1
h=f
goto c
j:A=P+z
goto k
}
func Fn36269(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
if l0<=7{a=0
goto a
}
if uint32(l0)<16{a=1
goto a
}
if uint32(l0)<32{a=2
goto a
}
if uint32(l0)<64{a=3
goto a
}
if uint32(l0)<128{a=4
goto a
}
if uint32(l0)<256{a=5
goto a
}
if uint32(l0)<512{a=6
goto a
}
if uint32(l0)<1024{a=7
goto a
}
if uint32(l0)<2048{a=8
goto a
}
if uint32(l0)<4096{a=9
goto a
}
if uint32(l0)<8192{a=10
goto a
}
if uint32(l0)<16384{a=11
goto a
}
if uint32(l0)<32768{a=12
goto a
}
if uint32(l0)<65536{a=13
goto a
}
if uint32(l0)<131072{a=14
goto a
}
if uint32(l0)<262144{a=15
goto a
}
if uint32(l0)<524288{a=16
goto a
}
if uint32(l0)<1048576{a=17
goto a
}
if uint32(l0)<2097152{a=18
goto a
}
if uint32(l0)<4194304{a=19
goto a
}
if uint32(l0)<8388608{a=20
goto a
}
if uint32(l0)<16777216{a=21
goto a
}
if uint32(l0)<33554432{a=22
goto a
}
if uint32(l0)<67108864{a=23
goto a
}
if uint32(l0)<134217728{a=24
goto a
}
if uint32(l0)<268435456{a=25
goto a
}
if uint32(l0)<536870912{a=26
goto a
}
if 1073741824<=uint32(l0){b= -1
goto b
}
a=27
a:c= *(*int32)(unsafe.Add(d,uint32(a<<2)+uint32(_consts[184])))
b=c
b:return b
}
func Fn36503(m*base.Module,l0 int32)int32{a:=m.M
var h,B,d,C,o,f,g,D,e,E,F,p,q,G,c,H int32
var r,I,s,i,J,j,K,t,L,u,v,N,O,P,Q,R int32
var S,k,w,T,U,x,l,V,n,W,X,y,Y,z,A,b int32
_=R
h=0
B=m.G0
d=B-800
m.G0=d
if l0==h{goto c
}
C= *_i32(a,uint32(l0)+36)
o=C
d:if o!=0{goto e
}
f:if l0==0{goto g
}
I= *_i32(a,uint32(l0)+36)
s=I
h:if s==0{goto i
}
i=0
j:if l0==0{goto k
}
J= *_i32(a,uint32(l0)+40)
j=J+i*16800
l:K= *_i32(a,uint32(j)+12)
if K!=0{b=j
goto a
}
t=i+1
if l0==0{goto m
}
L= *_i32(a,uint32(l0)+36)
u=L
n:if uint32(t)<uint32(u){i=t
goto j
}
b=0
a:m.G0=d+800
return b
o:v=0
N= *_i32(a,uint32(l0)+80)
O=Fn14047(m,d,c,N)
a=m.M
P=m.ExcPending
if P!=0{goto p
}
switch O+1{case 0:goto q
case 1:b=v
goto a
default:}
k=h
r:w=d+k<<3
T=int32(*_u8(a,uint32(w)+6))
if T&1==0{goto b
}
if l0==0{goto s
}
U= *_i32(a,uint32(l0)+36)
x=U
t:if x==0{goto b
}
l=0
u:if l0==0{goto v
}
V= *_i32(a,uint32(l0)+40)
n=V+l*16800
w:W= *_i32(a,uint32(n)+20)
X= *_i32(a,uint32(w))
if W==X{b=n
goto a
}
y=l+1
if l0==0{goto x
}
Y= *_i32(a,uint32(l0)+36)
z=Y
y:if uint32(y)<uint32(z){l=y
goto u
}
b:A=k+1
if A!=c{k=A
goto r
}
b=0
goto a
c:o=0
goto d
e:f=1
g=h
z:if l0==0{goto A
}
D= *_i32(a,uint32(l0)+40)
e=D+(f-1)*16800
B:E= *_i32(a,uint32(e)+104)
if E!=0{b=e
goto a
}
F= *_i32(a,uint32(e)+12)
if F!=0{goto C
}
c=g
D:if l0==0{goto E
}
H= *_i32(a,uint32(l0)+36)
r=H
F:if uint32(f)<uint32(r){goto G
}
H:if 1<uint32(c){goto o
}
goto f
A:e=0
goto B
C:p=d+g<<3
q=1
*_i32(a,uint32(p)+4)=q
G= *_i32(a,uint32(e)+20)
*_i32(a,uint32(p))=G
c=g+q
goto D
E:r=0
goto F
G:if uint32(c)<100{f=f+1
g=c
goto z
}
goto H
g:s=0
goto h
i:b=0
goto a
k:j=0
goto l
m:u=0
goto n
q:Q= *(*int32)(unsafe.Add(a,_consts[102]))
R=Fn36464(m,l0,Q,9387478)
a=m.M
S=m.ExcPending
if S==0{b=v
goto a
}
p:return 0
s:x=0
goto t
v:n=0
goto w
x:z=0
goto y
}
func Fn36824(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,b,c,f,d,e,o,y,p,z,q,A,r,B,s int32
var C,D,t,E,u,F,i,j,k,v,w,x,g,h int32
l=0
if l2<=l{goto c
}
b=l0
c=l1
f=l2
d=l
d:e=int32(*_u8(a,uint32(b)))
if e==0{g=c
h=d
goto a
}
if uint32((e+127)&255)<=12{goto e
}
p=e&254
if p==154{goto f
}
if uint32((e+112)&255)<=9{goto g
}
if p==156{goto h
}
i=e
j= -1
k=b+1
b: *_i32(a,uint32(c))=i
v=d+1
w=c+4
x=f+j
if 0<x{b=k
c=w
f=x
d=v
goto d
}
g=w
h=v
a: *_i32(a,uint32(g))=0
return h
c:n=0
*_i32(a,uint32(l1))=n
return n
e:if f==1{g=c
h=d
goto a
}
o=e<<16
*_i32(a,uint32(c))=o
y=int32(*_u8(a,uint32(b)+1))
i=o|y
j= -2
k=b+2
goto b
f:if uint32(f)<3{g=c
h=d
goto a
}
z=int32(*_u8(a,uint32(b)+1))
q=z<<16
*_i32(a,uint32(c))=q
A=int32(*_u8(a,uint32(b)+2))
i=q|A
j= -3
k=b+3
goto b
g:if uint32(f)<3{g=c
h=d
goto a
}
r=e<<16
*_i32(a,uint32(c))=r
B=int32(*_u8(a,uint32(b)+1))
s=B<<8|r
*_i32(a,uint32(c))=s
C=int32(*_u8(a,uint32(b)+2))
i=s|C
j= -3
k=b+3
goto b
h:if uint32(f)<4{g=c
h=d
goto a
}
D=int32(*_u8(a,uint32(b)+1))
t=D<<16
*_i32(a,uint32(c))=t
E=int32(*_u8(a,uint32(b)+2))
u=E<<8|t
*_i32(a,uint32(c))=u
F=int32(*_u8(a,uint32(b)+3))
i=u|F
j= -4
k=b+4
goto b
}
func Fn36898(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,c,d,b,n,e,f,o,g,h,p,i,j,k,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F int32
l= *_i32(a,uint32(l2))
c= *_i32(a,uint32(l1)+12)
d=22
b=1020
n= *_i32(a,uint32(int32(uint32(c)>>(uint(d)%32))&b)+uint32(_consts[185]))
e= *_i32(a,uint32(l1)+8)
f=14
o= *_i32(a,uint32(int32(uint32(e)>>(uint(f)%32))&b)+uint32(_consts[186]))
g= *_i32(a,uint32(l1)+4)
h=6
p= *_i32(a,uint32(int32(uint32(g)>>(uint(h)%32))&b)+uint32(_consts[187]))
i= *_i32(a,uint32(l1))
j=255
k=2
q= *_i32(a,uint32(i&j<<(uint(k)%32))+uint32(_consts[188]))
*_i32(a,uint32(l0))=l^(n^(o^(p^q)))
r= *_i32(a,uint32(l2)+4)
s= *_i32(a,uint32(int32(uint32(i)>>(uint(d)%32))&b)+uint32(_consts[185]))
t= *_i32(a,uint32(int32(uint32(c)>>(uint(f)%32))&b)+uint32(_consts[186]))
u= *_i32(a,uint32(int32(uint32(e)>>(uint(h)%32))&b)+uint32(_consts[187]))
v= *_i32(a,uint32(g&j<<(uint(k)%32))+uint32(_consts[188]))
*_i32(a,uint32(l0)+4)=r^(s^(t^(u^v)))
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(int32(uint32(g)>>(uint(d)%32))&b)+uint32(_consts[185]))
y= *_i32(a,uint32(int32(uint32(i)>>(uint(f)%32))&b)+uint32(_consts[186]))
z= *_i32(a,uint32(int32(uint32(c)>>(uint(h)%32))&b)+uint32(_consts[187]))
A= *_i32(a,uint32(e&j<<(uint(k)%32))+uint32(_consts[188]))
*_i32(a,uint32(l0)+8)=w^(x^(y^(z^A)))
B= *_i32(a,uint32(l2)+12)
C= *_i32(a,uint32(int32(uint32(e)>>(uint(d)%32))&b)+uint32(_consts[185]))
D= *_i32(a,uint32(int32(uint32(g)>>(uint(f)%32))&b)+uint32(_consts[186]))
E= *_i32(a,uint32(int32(uint32(i)>>(uint(h)%32))&b)+uint32(_consts[187]))
F= *_i32(a,uint32(c&j<<(uint(k)%32))+uint32(_consts[188]))
*_i32(a,uint32(l0)+12)=B^(C^(D^(E^F)))
return
}
func Fn36899(m*base.Module,l0 int32,l1 int32,l2 int32){e:=m.M
var ct,I,J,E,cu,K,cv,L,N,cw,O,P,cx,o,A,j int32
var Z,a,aa,ab,f,ac,ad,s,ae,af,ag,ah,ai,aj,ak,al int32
var am,t,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,cy,F,cz,Q,cA,R,cB,S int32
var cC,p,B,k,aJ,b,aK,aL,g,aM,aN,u,aO,aP,aQ,aR int32
var aS,aT,aU,aV,aW,v,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6 int32
var a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,cD,G,cE,T int32
var cF,U,cG,V,cH,q,C,l,bj,c,bk,bl,h,bm,bn,w int32
var bo,bp,bq,br,bs,bt,bu,bv,bw,x,bx,by,bz,bA,bB,bC int32
var bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS int32
var cI,H,cJ,W,cK,X,cL,Y,cM,r,D,n,bT,d,bU,bV int32
var i,bW,bX,y,bY,bZ,b0,b1,b2,b3,b4,b5,b6,z,b7,b8 int32
var b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co int32
var cp,cq,cr,cs int32
ct= *(*int32)(unsafe.Add(e,uint32(l2)))
I= *(*int32)(unsafe.Add(e,uint32(l1)+12))
J=8
E=255
cu=int32(*(*uint8)(unsafe.Add(e,uint32(int32(uint32(I)>>(uint(J)%32))&E)+uint32(_consts[189]))))
K= *(*int32)(unsafe.Add(e,uint32(l1)))
cv=int32(*(*uint8)(unsafe.Add(e,uint32(K&E)+uint32(_consts[189]))))
L= *(*int32)(unsafe.Add(e,uint32(l1)+8))
N=16
cw=int32(*(*uint8)(unsafe.Add(e,uint32(int32(uint32(L)>>(uint(N)%32))&E)+uint32(_consts[189]))))
O= *(*int32)(unsafe.Add(e,uint32(l1)+4))
P=24
cx=int32(*(*uint8)(unsafe.Add(e,uint32(int32(uint32(O)>>(uint(P)%32)))+uint32(_consts[189]))))
o=cu<<(uint(J)%32)|cv|cw<<(uint(N)%32)|cx<<(uint(P)%32)
A=int32(uint32(o)>>(uint(P)%32))
j=1
Z=A<<(uint(j)%32)
a=27
aa=Z^o>>31&a
ab=aa^A
f=7
ac=ab<<(uint(j)%32)
ad=int32(uint32(base.I32_extend8_s(ab))>>(uint(f)%32))&a^ac
s=int32(uint32(o)>>(uint(N)%32))
ae=s<<(uint(j)%32)
af=int32(uint32(base.I32_extend8_s(s))>>(uint(f)%32))&a^ae
ag=af<<(uint(j)%32)
ah=ag^int32(uint32(base.I32_extend8_s(ae))>>(uint(f)%32))&a
ai=ah^s
aj=o<<(uint(j)%32)
ak=aj^int32(uint32(base.I32_extend8_s(o))>>(uint(f)%32))&a
al=ak<<(uint(j)%32)
am=al^int32(uint32(base.I32_extend8_s(aj))>>(uint(f)%32))&a
t=int32(uint32(o)>>(uint(J)%32))
an=t<<(uint(j)%32)
ao=int32(uint32(base.I32_extend8_s(t))>>(uint(f)%32))&a^an
ap=ao^t
aq=ap<<(uint(j)%32)
ar=int32(uint32(base.I32_extend8_s(ap))>>(uint(f)%32))&a^aq
as=ar^t
at=o^ak
au=at<<(uint(j)%32)
av=int32(uint32(base.I32_extend8_s(at))>>(uint(f)%32))&a^au
aw=av^o
ax=ao<<(uint(j)%32)
ay=ax^int32(uint32(base.I32_extend8_s(an))>>(uint(f)%32))&a
az=ay^t
aA=s^af
aB=aA<<(uint(j)%32)
aC=int32(uint32(base.I32_extend8_s(aA))>>(uint(f)%32))&a^aB
aD=aa<<(uint(j)%32)
aE=aD^int32(uint32(base.I32_extend8_s(Z))>>(uint(f)%32))&a
aF=A^aE
aG=s^aC
aH=o^am
aI=A^ad
*(*int32)(unsafe.Add(e,uint32(l0)))=ct^(((ad^ai)<<(uint(j)%32)^(int32(uint32(base.I32_extend8_s(ac))>>(uint(f)%32))&a^(int32(uint32(base.I32_extend8_s(al))>>(uint(f)%32))&a^am<<(uint(j)%32)))^int32(uint32(base.I32_extend8_s(ai))>>(uint(f)%32))&a^as<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(as))>>(uint(f)%32))&a^o^A^s)&E<<(uint(J)%32)|((aw^(az^aC))<<(uint(j)%32)^(int32(uint32(base.I32_extend8_s(aB))>>(uint(f)%32))&a^(int32(uint32(base.I32_extend8_s(aD))>>(uint(f)%32))&a^aE<<(uint(j)%32)))^int32(uint32(base.I32_extend8_s(az))>>(uint(f)%32))&a^int32(uint32(base.I32_extend8_s(aw))>>(uint(f)%32))&a^A^s^t)&E|(int32(uint32(base.I32_extend8_s(ax))>>(uint(f)%32))&a^(int32(uint32(base.I32_extend8_s(au))>>(uint(f)%32))&a^aF<<(uint(j)%32))^ay<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aF))>>(uint(f)%32))&a^(av^aG)<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aG))>>(uint(f)%32))&a^o^A^t)&E<<(uint(N)%32)|(int32(uint32(base.I32_extend8_s(aq))>>(uint(f)%32))&a^(int32(uint32(base.I32_extend8_s(ag))>>(uint(f)%32))&a^(ah^aH)<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aH))>>(uint(f)%32))&a)^(aI^ar)<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aI))>>(uint(f)%32))&a^o^s^t)<<(uint(P)%32))
cy= *(*int32)(unsafe.Add(e,uint32(l2)+4))
F=255
cz=int32(*(*uint8)(unsafe.Add(e,uint32(O&F)+uint32(_consts[189]))))
Q=8
cA=int32(*(*uint8)(unsafe.Add(e,uint32(int32(uint32(K)>>(uint(Q)%32))&F)+uint32(_consts[189]))))
R=16
cB=int32(*(*uint8)(unsafe.Add(e,uint32(int32(uint32(I)>>(uint(R)%32))&F)+uint32(_consts[189]))))
S=24
cC=int32(*(*uint8)(unsafe.Add(e,uint32(int32(uint32(L)>>(uint(S)%32)))+uint32(_consts[189]))))
p=cz|cA<<(uint(Q)%32)|cB<<(uint(R)%32)|cC<<(uint(S)%32)
B=int32(uint32(p)>>(uint(S)%32))
k=1
aJ=B<<(uint(k)%32)
b=27
aK=aJ^p>>31&b
aL=aK^B
g=7
aM=aL<<(uint(k)%32)
aN=int32(uint32(base.I32_extend8_s(aL))>>(uint(g)%32))&b^aM
u=int32(uint32(p)>>(uint(R)%32))
aO=u<<(uint(k)%32)
aP=int32(uint32(base.I32_extend8_s(u))>>(uint(g)%32))&b^aO
aQ=aP<<(uint(k)%32)
aR=aQ^int32(uint32(base.I32_extend8_s(aO))>>(uint(g)%32))&b
aS=aR^u
aT=p<<(uint(k)%32)
aU=aT^int32(uint32(base.I32_extend8_s(p))>>(uint(g)%32))&b
aV=aU<<(uint(k)%32)
aW=aV^int32(uint32(base.I32_extend8_s(aT))>>(uint(g)%32))&b
v=int32(uint32(p)>>(uint(Q)%32))
aX=v<<(uint(k)%32)
aY=int32(uint32(base.I32_extend8_s(v))>>(uint(g)%32))&b^aX
aZ=aY^v
a0=aZ<<(uint(k)%32)
a1=int32(uint32(base.I32_extend8_s(aZ))>>(uint(g)%32))&b^a0
a2=a1^v
a3=p^aU
a4=a3<<(uint(k)%32)
a5=int32(uint32(base.I32_extend8_s(a3))>>(uint(g)%32))&b^a4
a6=a5^p
a7=aY<<(uint(k)%32)
a8=a7^int32(uint32(base.I32_extend8_s(aX))>>(uint(g)%32))&b
a9=a8^v
ba=u^aP
bb=ba<<(uint(k)%32)
bc=int32(uint32(base.I32_extend8_s(ba))>>(uint(g)%32))&b^bb
bd=aK<<(uint(k)%32)
be=bd^int32(uint32(base.I32_extend8_s(aJ))>>(uint(g)%32))&b
bf=B^be
bg=u^bc
bh=p^aW
bi=B^aN
*(*int32)(unsafe.Add(e,uint32(l0)+4))=cy^(((aN^aS)<<(uint(k)%32)^(int32(uint32(base.I32_extend8_s(aM))>>(uint(g)%32))&b^(int32(uint32(base.I32_extend8_s(aV))>>(uint(g)%32))&b^aW<<(uint(k)%32)))^int32(uint32(base.I32_extend8_s(aS))>>(uint(g)%32))&b^a2<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(a2))>>(uint(g)%32))&b^p^B^u)&F<<(uint(Q)%32)|((a6^(a9^bc))<<(uint(k)%32)^(int32(uint32(base.I32_extend8_s(bb))>>(uint(g)%32))&b^(int32(uint32(base.I32_extend8_s(bd))>>(uint(g)%32))&b^be<<(uint(k)%32)))^int32(uint32(base.I32_extend8_s(a9))>>(uint(g)%32))&b^int32(uint32(base.I32_extend8_s(a6))>>(uint(g)%32))&b^B^u^v)&F|(int32(uint32(base.I32_extend8_s(a7))>>(uint(g)%32))&b^(int32(uint32(base.I32_extend8_s(a4))>>(uint(g)%32))&b^bf<<(uint(k)%32))^a8<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bf))>>(uint(g)%32))&b^(a5^bg)<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bg))>>(uint(g)%32))&b^p^B^v)&F<<(uint(R)%32)|(int32(uint32(base.I32_extend8_s(a0))>>(uint(g)%32))&b^(int32(uint32(base.I32_extend8_s(aQ))>>(uint(g)%32))&b^(aR^bh)<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bh))>>(uint(g)%32))&b)^(bi^a1)<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bi))>>(uint(g)%32))&b^p^u^v)<<(uint(S)%32))
cD= *(*int32)(unsafe.Add(e,uint32(l2)+8))
G=255
cE=int32(*(*uint8)(unsafe.Add(e,uint32(L&G)+uint32(_consts[189]))))
T=8
cF=int32(*(*uint8)(unsafe.Add(e,uint32(int32(uint32(O)>>(uint(T)%32))&G)+uint32(_consts[189]))))
U=16
cG=int32(*(*uint8)(unsafe.Add(e,uint32(int32(uint32(K)>>(uint(U)%32))&G)+uint32(_consts[189]))))
V=24
cH=int32(*(*uint8)(unsafe.Add(e,uint32(int32(uint32(I)>>(uint(V)%32)))+uint32(_consts[189]))))
q=cE|cF<<(uint(T)%32)|cG<<(uint(U)%32)|cH<<(uint(V)%32)
C=int32(uint32(q)>>(uint(V)%32))
l=1
bj=C<<(uint(l)%32)
c=27
bk=bj^q>>31&c
bl=bk^C
h=7
bm=bl<<(uint(l)%32)
bn=int32(uint32(base.I32_extend8_s(bl))>>(uint(h)%32))&c^bm
w=int32(uint32(q)>>(uint(U)%32))
bo=w<<(uint(l)%32)
bp=int32(uint32(base.I32_extend8_s(w))>>(uint(h)%32))&c^bo
bq=bp<<(uint(l)%32)
br=bq^int32(uint32(base.I32_extend8_s(bo))>>(uint(h)%32))&c
bs=br^w
bt=q<<(uint(l)%32)
bu=bt^int32(uint32(base.I32_extend8_s(q))>>(uint(h)%32))&c
bv=bu<<(uint(l)%32)
bw=bv^int32(uint32(base.I32_extend8_s(bt))>>(uint(h)%32))&c
x=int32(uint32(q)>>(uint(T)%32))
bx=x<<(uint(l)%32)
by=int32(uint32(base.I32_extend8_s(x))>>(uint(h)%32))&c^bx
bz=by^x
bA=bz<<(uint(l)%32)
bB=int32(uint32(base.I32_extend8_s(bz))>>(uint(h)%32))&c^bA
bC=bB^x
bD=q^bu
bE=bD<<(uint(l)%32)
bF=int32(uint32(base.I32_extend8_s(bD))>>(uint(h)%32))&c^bE
bG=bF^q
bH=by<<(uint(l)%32)
bI=bH^int32(uint32(base.I32_extend8_s(bx))>>(uint(h)%32))&c
bJ=bI^x
bK=w^bp
bL=bK<<(uint(l)%32)
bM=int32(uint32(base.I32_extend8_s(bK))>>(uint(h)%32))&c^bL
bN=bk<<(uint(l)%32)
bO=bN^int32(uint32(base.I32_extend8_s(bj))>>(uint(h)%32))&c
bP=C^bO
bQ=w^bM
bR=q^bw
bS=C^bn
*(*int32)(unsafe.Add(e,uint32(l0)+8))=cD^(((bn^bs)<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(bm))>>(uint(h)%32))&c^(int32(uint32(base.I32_extend8_s(bv))>>(uint(h)%32))&c^bw<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(bs))>>(uint(h)%32))&c^bC<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bC))>>(uint(h)%32))&c^q^C^w)&G<<(uint(T)%32)|((bG^(bJ^bM))<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(bL))>>(uint(h)%32))&c^(int32(uint32(base.I32_extend8_s(bN))>>(uint(h)%32))&c^bO<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(bJ))>>(uint(h)%32))&c^int32(uint32(base.I32_extend8_s(bG))>>(uint(h)%32))&c^C^w^x)&G|(int32(uint32(base.I32_extend8_s(bH))>>(uint(h)%32))&c^(int32(uint32(base.I32_extend8_s(bE))>>(uint(h)%32))&c^bP<<(uint(l)%32))^bI<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bP))>>(uint(h)%32))&c^(bF^bQ)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bQ))>>(uint(h)%32))&c^q^C^x)&G<<(uint(U)%32)|(int32(uint32(base.I32_extend8_s(bA))>>(uint(h)%32))&c^(int32(uint32(base.I32_extend8_s(bq))>>(uint(h)%32))&c^(br^bR)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bR))>>(uint(h)%32))&c)^(bS^bB)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bS))>>(uint(h)%32))&c^q^w^x)<<(uint(V)%32))
cI= *(*int32)(unsafe.Add(e,uint32(l2)+12))
H=255
cJ=int32(*(*uint8)(unsafe.Add(e,uint32(I&H)+uint32(_consts[189]))))
W=8
cK=int32(*(*uint8)(unsafe.Add(e,uint32(int32(uint32(L)>>(uint(W)%32))&H)+uint32(_consts[189]))))
X=16
cL=int32(*(*uint8)(unsafe.Add(e,uint32(int32(uint32(O)>>(uint(X)%32))&H)+uint32(_consts[189]))))
Y=24
cM=int32(*(*uint8)(unsafe.Add(e,uint32(int32(uint32(K)>>(uint(Y)%32)))+uint32(_consts[189]))))
r=cJ|cK<<(uint(W)%32)|cL<<(uint(X)%32)|cM<<(uint(Y)%32)
D=int32(uint32(r)>>(uint(Y)%32))
n=1
bT=D<<(uint(n)%32)
d=27
bU=bT^r>>31&d
bV=bU^D
i=7
bW=bV<<(uint(n)%32)
bX=int32(uint32(base.I32_extend8_s(bV))>>(uint(i)%32))&d^bW
y=int32(uint32(r)>>(uint(X)%32))
bY=y<<(uint(n)%32)
bZ=int32(uint32(base.I32_extend8_s(y))>>(uint(i)%32))&d^bY
b0=bZ<<(uint(n)%32)
b1=b0^int32(uint32(base.I32_extend8_s(bY))>>(uint(i)%32))&d
b2=b1^y
b3=r<<(uint(n)%32)
b4=b3^int32(uint32(base.I32_extend8_s(r))>>(uint(i)%32))&d
b5=b4<<(uint(n)%32)
b6=b5^int32(uint32(base.I32_extend8_s(b3))>>(uint(i)%32))&d
z=int32(uint32(r)>>(uint(W)%32))
b7=z<<(uint(n)%32)
b8=int32(uint32(base.I32_extend8_s(z))>>(uint(i)%32))&d^b7
b9=b8^z
ca=b9<<(uint(n)%32)
cb=int32(uint32(base.I32_extend8_s(b9))>>(uint(i)%32))&d^ca
cc=cb^z
cd=r^b4
ce=cd<<(uint(n)%32)
cf=int32(uint32(base.I32_extend8_s(cd))>>(uint(i)%32))&d^ce
cg=cf^r
ch=b8<<(uint(n)%32)
ci=ch^int32(uint32(base.I32_extend8_s(b7))>>(uint(i)%32))&d
cj=ci^z
ck=y^bZ
cl=ck<<(uint(n)%32)
cm=int32(uint32(base.I32_extend8_s(ck))>>(uint(i)%32))&d^cl
cn=bU<<(uint(n)%32)
co=cn^int32(uint32(base.I32_extend8_s(bT))>>(uint(i)%32))&d
cp=D^co
cq=y^cm
cr=r^b6
cs=D^bX
*(*int32)(unsafe.Add(e,uint32(l0)+12))=cI^(((bX^b2)<<(uint(n)%32)^(int32(uint32(base.I32_extend8_s(bW))>>(uint(i)%32))&d^(int32(uint32(base.I32_extend8_s(b5))>>(uint(i)%32))&d^b6<<(uint(n)%32)))^int32(uint32(base.I32_extend8_s(b2))>>(uint(i)%32))&d^cc<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cc))>>(uint(i)%32))&d^r^D^y)&H<<(uint(W)%32)|((cg^(cj^cm))<<(uint(n)%32)^(int32(uint32(base.I32_extend8_s(cl))>>(uint(i)%32))&d^(int32(uint32(base.I32_extend8_s(cn))>>(uint(i)%32))&d^co<<(uint(n)%32)))^int32(uint32(base.I32_extend8_s(cj))>>(uint(i)%32))&d^int32(uint32(base.I32_extend8_s(cg))>>(uint(i)%32))&d^D^y^z)&H|(int32(uint32(base.I32_extend8_s(ch))>>(uint(i)%32))&d^(int32(uint32(base.I32_extend8_s(ce))>>(uint(i)%32))&d^cp<<(uint(n)%32))^ci<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cp))>>(uint(i)%32))&d^(cf^cq)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cq))>>(uint(i)%32))&d^r^D^z)&H<<(uint(X)%32)|(int32(uint32(base.I32_extend8_s(ca))>>(uint(i)%32))&d^(int32(uint32(base.I32_extend8_s(b0))>>(uint(i)%32))&d^(b1^cr)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cr))>>(uint(i)%32))&d)^(cs^cb)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cs))>>(uint(i)%32))&d^r^y^z)<<(uint(Y)%32))
return
}
func Fn37150(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var y,g,z,b,A,h,B,C,D,E,F,G,H,I,J,K int32
var r,d,L,N,O,P,k,l,n,o,s,Q,t,e,i,j int32
var p,q,u,R,v,f,S,T,U,V,w,W,x int32
var c int64
y=m.G0
g=y-16
m.G0=g
if l1==0{goto e
}
z= *(*int32)(unsafe.Add(a,_consts[190]))
b=m.T0[z].(func(*base.Module,int32)int32)(m,48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b==0{goto f
}
c=0
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=l5
C= *_i32(a,uint32(l0)+184)
D=Fn15102(m,C,l1,-1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+12)=D
F= *_i32(a,uint32(l0)+184)
G=Fn15102(m,F,l3,-1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+20)=G
if l2!=0{goto g
}
h: *_i32(a,uint32(b)+24)=l4
r= *_i32(a,uint32(l0)+32)
if r!=0{goto i
}
x=0
j: *_i32(a,uint32(l0)+32)=b
*_i32(a,uint32(b))=x
e:m.G0=g+16
return
a:return
f:h=0
Fn37099(m,h,h,h,9768538,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto e
g:I= *_i32(a,uint32(l0)+184)
J=Fn15102(m,I,l2,-1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+16)=J
goto h
i:d=r
k:L= *_i32(a,uint32(b)+4)
N= *_i32(a,uint32(L)+4)
if N!=20{goto b
}
O= *_i32(a,uint32(d)+4)
P= *_i32(a,uint32(O)+4)
if P!=20{goto b
}
k= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(d)+12)
if k==l{goto l
}
if k==0{goto m
}
if l==0{goto n
}
n=k
o=l
o:s=int32(*_u8(a,uint32(n)))
Q=int32(*_u8(a,uint32(o)))
if s!=Q{goto p
}
t=1
if s!=0{n=n+t
o=o+t
goto o
}
e=1
c:if e==0{goto b
}
i= *_i32(a,uint32(b)+16)
j= *_i32(a,uint32(d)+16)
if i!=j{goto q
}
r:S= *_i32(a,uint32(l5)+12)
T= *_i32(a,uint32(b)+12)
*_i32(a,uint32(g))=T
Fn37099(m,0,l0,S,9738480,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=V+1
b:w= *_i32(a,uint32(d))
if w!=0{d=w
goto k
}
W= *_i32(a,uint32(l0)+32)
x=W
goto j
l:e=1
goto c
m:e=0
goto c
n:e=0
goto c
p:e=0
goto c
q:if i==j{goto s
}
if i==0{goto t
}
if j==0{goto u
}
p=i
q=j
v:u=int32(*_u8(a,uint32(p)))
R=int32(*_u8(a,uint32(q)))
if u!=R{goto w
}
v=1
if u!=0{p=p+v
q=q+v
goto v
}
f=1
d:if f==0{goto b
}
goto r
s:f=1
goto d
t:f=0
goto d
u:f=0
goto d
w:f=0
goto d
}
func Fn37305(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,b,s,j,c,t,u,v,k,w,d,x,l,y int32
var f,g,h,n,z,A,B,C,D,E,F,G,e,i,H,I int32
var J,K,L,N,o,O,P,Q,R,S,T,U,V int32
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
b=r-32
m.G0=b
if 2<=uint32(l1){goto f
}
j=1
if l1==j{goto g
}
h:k=Fn37335(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if k==0{goto i
}
f=0
g=k
h=j
j:n=Fn37331(m,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[A].(func(*base.Module,int32))(m,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if n==0{e=f
i=h
goto c
}
C=Fn16176(m,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn16145(m,l0,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if h==0{o=f
goto d
}
b:m.G0=b+32
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn16139(m,l0,12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
i: *_i32(a,uint32(b))=0
Q= *(*int32)(unsafe.Add(a,_consts[191]))
R= *(*int32)(unsafe.Add(a,_consts[192]))
m.T0[R].(func(*base.Module,int32,int32,int32))(m,Q,9735484,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn16175(m,9844351)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn16145(m,l0,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
d:O= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[O].(func(*base.Module,int32))(m,o)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
c: *_i32(a,uint32(b)+16)=e
H= *(*int32)(unsafe.Add(a,_consts[191]))
I= *(*int32)(unsafe.Add(a,_consts[192]))
m.T0[I].(func(*base.Module,int32,int32,int32))(m,H,9735484,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn16175(m,9844351)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn16145(m,l0,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if i!=0{goto b
}
o=e
goto d
k:F= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[F].(func(*base.Module,int32))(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=c
i=l
goto c
l:d=Fn37328(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if d==0{goto m
}
l=0
y= *_i32(a,uint32(d))
if y&-2!=14{goto k
}
f=c
g=d
h=l
goto j
g:c=Fn16150(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+8)
if u!=0{goto n
}
if c!=0{goto l
}
goto h
n:Fn16139(m,l0,11)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
m:e=c
i=0
goto c
}
func Fn37339(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,r,s,t,i,u,j,k,l,v,w,f,n,o int32
var p,q,g,x,h,c int32
d=1
b= *_i32(a,uint32(l1))
e=int32(*_u8(a,uint32(b)))
switch e-43{case 0,2:goto c
case 1:c=d
goto a
default:}
if e!=90{goto d
}
t=int32(*_u16(a,uint32(l0)+24))
i=1
u=t&57344|i
*_u16(a,uint32(l0)+24)=uint16(u)
h=b+i
b: *_i32(a,uint32(l1))=h
c=0
a:return c
c:j=int32(*_u8(a,uint32(b)+1))
if uint32((j-58)&255)<246{c=d
goto a
}
k=int32(*_u8(a,uint32(b)+2))
if uint32((k-58)&255)<246{c=d
goto a
}
l=j*10+k
if 551<uint32(l){goto e
}
v=int32(*_u8(a,uint32(b)+3))
if v!=58{c=d
goto a
}
w=int32(*_u16(a,uint32(l0)+24))
f=l*120+2176|w&-8191
*_u16(a,uint32(l0)+24)=uint16(f)
n=int32(*_u8(a,uint32(b)+4))
if uint32((n-58)&255)<246{c=d
goto a
}
o=int32(*_u8(a,uint32(b)+5))
if uint32((o-58)&255)<246{c=d
goto a
}
p=n*10+o
if 587<uint32(p){goto f
}
q=f+p<<1-1056
if e==45{goto g
}
g=q
h:x=g&8190|f&57345
*_u16(a,uint32(l0)+24)=uint16(x)
if 2878<uint32(base.I32_extend16_s(g<<3)>>4+1439){c=2
goto a
}
h=b+6
goto b
d:if e!=0{c=d
goto a
}
r=int32(*_u16(a,uint32(l0)+24))
s=r&57344
*_u16(a,uint32(l0)+24)=uint16(s)
h=b
goto b
e:return 2
f:return 2
g:g=0-q&8190
goto h
}
func Fn37597(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,S,d,r,s,o,t,u,g,b,p,T,v,U,V,c int32
var e,w,h,i,x,y,z,A,W,B,C,D,j,k,E,F int32
var G,H,X,I,J,l,K,L,N,Y,Z,f int32
var O,q,P,Q,R,aa,ab,ac,ad int64
n=0
S=m.G0
d=S-96
m.G0=d
r=11
if l2==n{c=r
goto b
}
O= *_i64(a,uint32(l2))
if O== -1{c=r
goto b
}
q=O
s=n
o=l2+16
t=n
u=1
f:g=8
P=q-3
if 30<uint64(P){goto g
}
switch base.I32_wrap_i64(P)-1{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
case 8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28:c=g
goto b
case 29:goto p
default:}
b=26772384
a:if u&1==0{c=g
goto b
}
p=s+1
T=int32(*_u8(a,uint32(b)+14))
v=t+T
R= *_i64(a,uint32(o))
U=int32(*_u8(a,uint32(b)+12))
if R!= -1{q=R
s=p
o=o+16
t=v
u=U
goto f
}
if 4<uint32(p){c=g
goto b
}
V=int32(*_u8(a,uint32(b)+13))
if V&1==0{c=g
goto b
}
if 3<uint32(v){c=g
goto b
}
*_i32(a,uint32(d+92))=p
c=0
b:if c!=0{f=c
goto c
}
e= *_i32(a,uint32(d)+92)
if l4==0{goto q
}
if e==0{goto r
}
w=8
h=l2
i=e<<4+d-16
x=e
s:aa= *_i64(a,uint32(h))
y=m.T0[l3].(func(*base.Module,int64)int32)(m,aa)
a=m.M
if y==0{f=w
goto c
}
z= *_i32(a,uint32(y)+8)
if z==0{f=w
goto c
}
A=8
*_i32(a,uint32(i+A))=z
ab= *_i64(a,uint32(h))
*_i64(a,uint32(i))=ab
W= *_i32(a,uint32(h+A))
*_i32(a,uint32(i+12))=W
B=16
C=x-1
if C!=0{h=h+B
i=i-B
x=C
goto s
}
l=e
d:K=0
L=d+l<<4
*_i32(a,uint32(L)+8)=K
*_i64(a,uint32(L))= -1
N=Fn37544(m,l0,l1,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto e
}
if N==0{f=K
goto c
}
Fn37545(m,l0,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto e
}
f=N
c:m.G0=d+96
return f
g:Q=q-4611686018427387905
if 1<uint64(Q){c=g
goto b
}
if base.I32_wrap_i64(Q)-1!=0{b=26772208
goto a
}
b=26772224
goto a
p:b=26772240
goto a
h:b=26772256
goto a
i:b=26772272
goto a
j:b=26772288
goto a
k:b=26772304
goto a
l:b=26772320
goto a
n:b=26772336
goto a
m:b=26772352
goto a
o:b=26772368
goto a
t:D=8
j=l2
k=d
E=e
u:ac= *_i64(a,uint32(j))
F=m.T0[l3].(func(*base.Module,int64)int32)(m,ac)
a=m.M
if F==0{f=D
goto c
}
G= *_i32(a,uint32(F)+8)
if G==0{f=D
goto c
}
H=8
*_i32(a,uint32(k+H))=G
ad= *_i64(a,uint32(j))
*_i64(a,uint32(k))=ad
X= *_i32(a,uint32(j+H))
*_i32(a,uint32(k+12))=X
I=16
J=E-1
if J!=0{j=j+I
k=k+I
E=J
goto u
}
l=e
goto d
q:if e!=0{goto t
}
l=0
goto d
r:l=0
goto d
e:return 0
}
func Fn37693(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var n,o,f,c,p,b,q,d,r,s,t,u,v,w,h,x int32
var g int32
var y,i,e,j,k,l int64
n= *_i32(a,uint32(l0)+16)
if n!=23772{goto b
}
c: *_i32(a,uint32(l0)+16)=23772
if 63<uint32(l3){goto d
}
f= *_i32(a,uint32(l0))
if f!=0{goto e
}
c=Fn37541(m,1368,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{goto f
}
*_i32(a,uint32(l0)+36)=23773
*_i32(a,uint32(l0)+32)=23774
*_i32(a,uint32(l0)+24)=23775
*_i32(a,uint32(l0)+20)=23776
*_i32(a,uint32(l0))=c
*_i64(a,uint32(c)+16)= -1
i=32768
*_i64(a,uint32(c)+320)=i
*_i32(a,uint32(c)+304)=0
e=0
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+48)=e
b=c
j=i
g:if uint64(l2)<uint64(j){goto h
}
i:d=1
*_u8(a,uint32(b)+333)=uint8(d)
r=l3&d
*_u8(a,uint32(b)+328)=uint8(r)
s=int32(uint32(l3)>>3)&d
*_u8(a,uint32(b)+332)=uint8(s)
t=int32(uint32(l3)>>4)&d
*_u8(a,uint32(b)+331)=uint8(t)
u=int32(uint32(l3)>>2)&d
*_u8(a,uint32(b)+330)=uint8(u)
v=int32(uint32(l3)>>(uint(d)%32))&d
*_u8(a,uint32(b)+329)=uint8(v)
k=1
if uint64(l2)<=uint64(k){goto j
}
l=l2
k: *_i64(a,uint32(b)+312)=l
w= *_i32(a,uint32(b)+304)
h=Fn37678(m,w,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+304)=h
if h==0{goto l
}
g=0
*_i32(a,uint32(b)+336)=g
*_i32(a,uint32(b))=g
return g
b:Fn37545(m,l0,l1)
a=m.M
o=m.ExcPending
if o==0{goto c
}
a:return 0
d:return 8
e:y= *_i64(a,uint32(f)+320)
b=f
j=y
goto g
f:return 5
h:Fn37545(m,b+8,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i64(a,uint32(b)+320)=32768
goto i
j:l=k
goto k
l:return 5
}
func Fn37758(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,b,g,h,e,r,i,s,f int32
var c,t,u,v,w,j,d,k,l,n,o,p,x,y,z int64
q=m.G0
b=q+ -64
m.G0=b
g= -1
h=Fn37751(m,l0,(l3^g)&1,l1,b)
a=m.M
if h!=0{*(*int32)(unsafe.Add(a,_consts[102]))=h
f=g
}else{c=0
*_i64(a,uint32(l2)+24)=c
t= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l2)+16)=t
u= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l2)+8)=u
v= *_i64(a,uint32(b))
*_i64(a,uint32(l2))=v
*_i64(a,uint32(l2)+32)=c
*_i64(a,uint32(l2)+40)=c
*_i64(a,uint32(l2)+56)=c
w= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l2)+48)=w
*_i64(a,uint32(l2)+64)=c
e=0
*_i32(a,uint32(l2)+100)=e
*_i32(a,uint32(l2)+84)=e
j= *_i64(a,uint32(b)+56)
d=1000000000
k=base.I64_div_u_s(j,d)
*_i64(a,uint32(l2)+104)=k
l= *_i64(a,uint32(b)+48)
n=base.I64_div_u_s(l,d)
*_i64(a,uint32(l2)+88)=n
o= *_i64(a,uint32(b)+40)
p=base.I64_div_u_s(o,d)
*_i64(a,uint32(l2)+72)=p
x=o-p*d
*_u32(a,uint32(l2)+80)=uint32(x)
y=l-n*d
*_u32(a,uint32(l2)+96)=uint32(y)
z=j-k*d
*_u32(a,uint32(l2)+112)=uint32(z)
*_i32(a,uint32(l2)+140)=e
*_i64(a,uint32(l2)+132)=c
*_i64(a,uint32(l2)+124)=c
*_i64(a,uint32(l2)+116)=c
r=int32(*_u8(a,uint32(b)+16))
i=(r-2)&255
if 5<uint32(i){f=e
}else{s=int32(*_u16(a,uint32(i<<1)+uint32(_consts[193])))
*_i32(a,uint32(l2+24))=s
f=e
}
}
m.G0=b- -64
return f
}
func Fn37920(m*base.Module,l0 int32)int32{a:=m.M
var y,z,A,i,j,B,k,b,l,o,p,f,q,r,d,s int32
var n,t,c,C,e,u,D,E,F,G,v,H,I,w,J,K int32
var g,x,h int32
y= *_i32(a,uint32(l0)+68)
z=28255056
A= *(*int32)(unsafe.Add(a,_consts[194]))
if A!=z{goto e
}
f:k= *(*int32)(unsafe.Add(a,_consts[195]))
if y&-1073741825==k{h=0
goto b
}
b=l0+68
l= *_i32(a,uint32(b))
if l!=0{goto g
}
o=k
h: *_i32(a,uint32(b))=o
p=1
if l==0{h=p
goto b
}
f= *_i32(a,uint32(b))
q=k|1073741824
if f!=0{goto i
}
r=q
j: *_i32(a,uint32(b))=r
if f==0{h=p
goto b
}
d=f
k:if d&1073741824==0{goto l
}
c=d
m:C=m.G0
e=C-16
m.G0=e
u= -100
n:D= *_i32(a,uint32(b))
if D!=c{goto a
}
*_i32(a,uint32(e)+12)=0
E= *_i32(a,uint32(b))
if E!=c{goto a
}
*_i32(a,uint32(e)+12)=0
F= *_i32(a,uint32(b))
if F!=c{goto a
}
*_i32(a,uint32(e)+12)=0
G= *_i32(a,uint32(b))
if G!=c{goto a
}
*_i32(a,uint32(e)+12)=0
v=u+4
if v!=0{u=v
goto n
}
H= *_i32(a,uint32(b))
if H!=c{goto a
}
o:I=m.G0
w=I-16
m.G0=w
if 0|b&3!=0{goto c
}
J= *_i32(a,uint32(b))
if c!=J{goto c
}
base.Wasm_trap_unreachable()
for{}
e:i=28255056
*(*int32)(unsafe.Add(a,_consts[194]))=i
*(*int32)(unsafe.Add(a,_consts[196]))=0
j=8388608
*(*int32)(unsafe.Add(a,_consts[197]))=j
*(*int32)(unsafe.Add(a,_consts[198]))=j
B= *(*int32)(unsafe.Add(a,_consts[199]))
*(*int32)(unsafe.Add(a,_consts[200]))=B
*(*int32)(unsafe.Add(a,_consts[201]))=j
*(*int32)(unsafe.Add(a,_consts[202]))=i
*(*int32)(unsafe.Add(a,_consts[203]))=i
goto f
b:return h
g:o=l
goto h
i:r=f
goto j
p:h=1
goto b
d:g= *_i32(a,uint32(b))
if g!=0{goto q
}
x=q
r: *_i32(a,uint32(b))=x
if g!=0{d=g
goto k
}
goto p
l:s=d|1073741824
n= *_i32(a,uint32(b))
if d==n{goto s
}
t=n
t: *_i32(a,uint32(b))=t
if d!=n{goto d
}
c=s
goto m
s:t=s
goto t
a:m.G0=e+16
goto d
u:K= *_i32(a,uint32(b))
if K==c{goto o
}
goto a
c:m.G0=w+16
goto u
q:x=g
goto r
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
