//go:build !arm64 && !amd64

package p224
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p223"
"math"
"unsafe"
)
func Fn172(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,ae,c,r,s,af,g,ag,ah,t,u,ai,h,i,v,w int32
var x,aj,ak,y,z,A,B,C,D,E,al,F,j,am,d,an int32
var ao,ap,b,aq,ar,as,at,k,G,H,au,av,aw,I,ax,ay int32
var az,J int32
var aA,K,L,N,aB,aC,l,e,n,O,P,Q,R,S,o,T int64
var U,V,f,aD,aE,W,aF,p,aG,aH,X,Y,Z,aa,ab,ac int64
var ad,aI int64
_=an
q=0
ae=m.G0
c=ae-32
m.G0=c
r= *_i32(a,uint32(l0)+28)
if uint32(r-3)<=4294967293{goto f
}
g=l0+48
ag=int32(*_u8(a,uint32(l0)+56))
if ag==6{goto g
}
t=1
u=Fn11520(m,g,t)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if u!=0{h=u
goto b
}
y=g
z=4
A=t
h:B=9
C=y
D=z
E=A
i:Fn11503(m,B,E,0,D,C)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
j:m.G0=c+32
return
c:ap= *_i32(a,uint32(h)+16)
b=Fn368(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if l2!=0{goto k
}
k=0
*_i32(a,uint32(b)+212)=k
*_i64(a,uint32(b)+204)=4294967297
*_i64(a,uint32(b)+176)=e
*_i32(a,uint32(b)+68)=k
*_i32(a,uint32(b)+56)=k
n=86400
O=base.I64_div_s(e,n)
P=e-O*n
Q=P>>63
R=Q&n+P
G=base.I32_wrap_i64(R)
H=60
au=base.I32_rem_u_s(G,H)
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(au)
av=base.I32_div_u_s(G,int32(3600))
S=base.I64_extend_i32_u(av)
*_i64(a,uint32(b)+24)=S
aw=base.I32_div_s(base.I32_wrap_i64(S*4294963696+R),H)
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(aw)
o=O+Q
T=o+719468
if o< -719468{goto l
}
U=T
m:V=base.I64_div_s(U,int64(146097))
f=V*-146097+T
aD=base.I64_div_u_s(f,int64(36524))
aE=base.I64_div_u_s(f,int64(146096))
W=1460
aF=base.I64_div_u_s(f,W)
p=f+aD-(aE+aF)
aG=base.I64_div_u_s(p,W)
aH=base.I64_div_u_s(p,int64(36500))
X=base.I64_div_u_s(p,int64(365))
Y=f-aG+aH+X*-365
Z=Y*5+2
if uint64(Z)<1530{goto n
}
aa= -9
o:ab=153
ac=base.I64_div_u_s(Z,ab)
ad=aa+ac
*_i64(a,uint32(b)+8)=ad
aI=base.I64_div_u_s(ac*ab+2,int64(5))
*_i64(a,uint32(b)+16)=Y-aI+1
*_i64(a,uint32(b))=base.I64_extend_i32_u(base.B2i32(ad<3))+(X+V*400)
p:I=Fn169(m,h+20,ap,b,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn369(m,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1))=I
az= *_i32(a,uint32(I)+4)
if az&64!=0{goto q
}
J=262
r: *_i32(a,uint32(l1)+8)=J
goto j
d: *_i64(a,uint32(c)+8)=l
e=l
goto c
s:aC= *_i64(a,uint32(i))
l=aC
goto d
e:F=16
j=c+F
am=m.G0
d=am-F
m.G0=d
if j!=0{goto t
}
u:m.G0=d+16
aB= *_i64(a,uint32(c)+16)
l=aB
goto d
f:s=1
Fn11502(m,s,2)
a=m.M
af=m.ExcPending
if af==0{B=s
C=q
D=0
E=q
goto i
}
a:return
b:if r==1{goto e
}
i=l0- -64
v=int32(*_u8(a,uint32(l0)+72))
if v==4{goto s
}
w=1
if v==w{goto e
}
x=2
aj=Fn11526(m,i,c+8,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{y=i
z=w
A=x
goto h
}
aA= *_i64(a,uint32(c)+8)
e=aA
goto c
g:ah= *_i32(a,uint32(g))
h=ah
goto b
t: *_i64(a,uint32(d)+8)=0
an=Fn37745(m,0,1000,d+8)
a=m.M
K= *_i64(a,uint32(d)+8)
L=1000000000
N=base.I64_div_u_s(K,L)
*_i64(a,uint32(j))=N
ao=base.I32_div_u_s(base.I32_wrap_i64(K-N*L),int32(1000))
*_i64(a,uint32(j)+8)=base.I64_extend_i32_u(ao)
goto u
k:ar=Fn166(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+216)=3
*_i32(a,uint32(b)+64)=ar
Fn391(m,b,e)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto p
l:U=o+573372
goto m
n:aa=3
goto o
q:J=6
goto r
}
func Fn516(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,q,H,e,I,c,r,l,b,f,J,s,K,n,o,t int32
var u,v,g,w,h,x,L,N,y,O,z,P,A,Q,R,S int32
var B,i,d,C,D,E,F,T,G,U,j,p,V,W,X,Y int32
var Z,aa int32
k=0
q= *_i32(a,uint32(l0)+28)
if uint32(q-3)<=4294967293{goto g
}
c=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==8{goto h
}
y=r
i:if y&255==6{goto j
}
z=Fn11520(m,c,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if z!=0{B=z
goto e
}
A= *(*int32)(unsafe.Add(a,_consts[0]))
if A==0{goto k
}
R= *_i32(a,uint32(A)+4)
Fn11503(m,5,1,R+20,0,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
g:Fn11502(m,1,2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
I=m.ExcPending
if I==0{return
}
a:return
b:C=1
if q==C{j=C
goto c
}
D=int32(*_u8(a,uint32(l0)+72))
if D==3{j=1
goto c
}
if D!=2{goto l
}
j=0
c:p=Fn576(m,i,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if p==0{goto m
}
W= *_i32(a,uint32(p)+16)
X=Fn13254(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=X
Fn560(m,l1,0,W,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if d!=0{goto n
}
f:return
e:i=0
d=B
goto b
h:l= *_i32(a,uint32(c))
b= *(*int32)(unsafe.Add(a,_consts[0]))
if b==0{i=l
d=k
goto b
}
f= *_i32(a,uint32(l)+16)
if f==b{i=l
d=k
goto b
}
J=int32(*_u8(a,uint32(b)+16))
if J&1!=0{goto o
}
v=f
p:g= *_i32(a,uint32(v)+8)
w=base.B2i32(g==b)
if g==b{h=w
goto d
}
if g!=0{v=g
goto p
}
h=w
d:x=h
q:if x!=0{goto r
}
N=int32(*_u8(a,uint32(l0)+56))
y=N
goto i
o:s= *_i32(a,uint32(f)+312)
if s==0{goto s
}
K= *_i32(a,uint32(f)+328)
n=K
o=s-1
t:t= *_i32(a,uint32(n))
u=base.B2i32(t==b)
if t==b{h=u
goto d
}
if o!=0{n=n+4
o=o-1
goto t
}
h=u
goto d
s:x=0
goto q
r:L= *_i32(a,uint32(c))
i=L
d=k
goto b
j:O= *_i32(a,uint32(c))
B=O
goto e
k:Fn11503(m,9,1,0,34,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
l:E=l0- -64
F=Fn11523(m,E,2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if F!=2{j=base.B2i32(F!=0)
goto c
}
G=2
Fn11503(m,9,G,0,G,E)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return
m: *_i32(a,uint32(l1)+8)=2
return
n:Fn20017(m,p)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto f
goto f
}
func Fn576(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,s,t,e,i,u,v,l,j,w,x,y,z,A,B,f int32
var C,D,c,E,n,b,F,G,H,o,p,I,J,g,q,K int32
var L,r,N,h,O,P,Q,k int32
_=P
d=0
if l0!=0{goto g
}
t=m.G0
e=t-4096
m.G0=e
i= *_i32(a,uint32(l1)+16)
if uint32(i)<8{goto b
}
u= *_i32(a,uint32(l1)+20)
v= *_i32(a,uint32(l1+23))
if u^1701603686|(v^791624293)!=0{goto b
}
l=1
j=0
w=Fn493(m,l1+20,i,e,l,l,j,j,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{k=d
goto c
}
y=Fn17250(m,e,8685424)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=y
h:if f==0{goto i
}
D=m.G0
c=D-16
m.G0=c
E= *(*int32)(unsafe.Add(a,_consts[1]))
n= *(*int32)(unsafe.Add(a,_consts[2]))
b=Fn17099(m,24363356)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if b!=0{goto j
}
k:g=0
d: *_i32(a,uint32(c)+12)=g
if g==0{h=d
goto e
}
q=0
K=Fn19127(m,11768,9183438,f,c+12,q,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
r= *_i32(a,uint32(c)+12)
if K!=0{goto l
}
Fn20017(m,r)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h=d
e:m.G0=c+16
if h==0{goto m
}
f:P=Fn17198(m,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
k=h
c:m.G0=e+4096
return k
g:s= *_i32(a,uint32(l0-8))
return s
b:A=Fn17258(m,l1+20,i)
a=m.M
B=m.ExcPending
if B==0{f=A
goto h
}
a:return 0
i:Fn492(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k=d
goto c
j: *_i32(a,uint32(b)+52)=E
G= *_i32(a,uint32(b)+56)
Fn18829(m,G,9124537,146)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o=0
*_i32(a,uint32(b)+56)=o
if n==o{g=b
goto d
}
p=Fn18840(m,n,9124537,149)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+56)=p
if p!=0{g=b
goto d
}
Fn17094(m,b,24363356)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto k
l:h=r
goto e
m:Fn492(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto f
goto f
}
func Fn636(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,b,t,c,u,i,v,j,k,l,w,d,x,y,g,z int32
var A,h,B,C,n,D,E,o,p,F,G,H,I,q,J,r int32
var K,L,e,f int32
var N int64
s=m.G0
b=s-48
m.G0=b
*_i32(a,uint32(b)+24)=265
t= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(b)+16)=t
if l2!=0{goto d
}
j=1
e:k=0
*_i32(a,uint32(b)+8)=k
l= *_i32(a,uint32(l1))
w=int32(*_u8(a,uint32(l)+6))
if w&4==k{h=l
goto c
}
d=Fn11446(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l1))
base.MemoryCopy(m,d,y,int32(156))
g= *_i32(a,uint32(d)+8)
z=int32(*_u8(a,uint32(g)+4))
if z&64!=0{h=d
goto c
}
A= *_i32(a,uint32(g))
*_i32(a,uint32(g))=A+1
h=d
c:B= *_i32(a,uint32(l1)+12)
C= *_i32(a,uint32(l1)+8)
n=0
Fn12023(m,h,B,C,b,j,b+16,n,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if l2!=0{goto f
}
g:o= -1
p=int32(*_u8(a,uint32(b)+8))
switch p{case 0:e=p
f=o
goto b
case 1:goto h
default:}
F=int32(*_u8(a,uint32(b)+8))
if F==8{goto i
}
q=0
j:if q==0{goto k
}
N= *_i64(a,uint32(b))
*_i64(a,uint32(l4))=N
L= *_i32(a,uint32(b)+8)
e=L
f=0
b: *_i32(a,uint32(l4)+8)=e
m.G0=b+48
return f
d:c=Fn11462(m,(l3+28)&-8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c)+16)=l3
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
i=c+20
if l3!=0{goto l
}
m:v=0
*_u8(a,uint32(l3+i))=uint8(v)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=c
j=2
goto e
a:return 0
l:base.MemoryCopy(m,i,l2,l3)
goto m
f:Fn13803(m,b+32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto g
h:e=1
f=0
goto b
i:G= *_i32(a,uint32(b))
H= *_i32(a,uint32(G)+16)
I= *(*int32)(unsafe.Add(a,_consts[3]))
q=base.B2i32(H==I)
goto j
k:Fn13803(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
r=0
Fn13878(m,8793619,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=r
f=o
goto b
}
func Fn910(m*base.Module,l0 int32){a:=m.M
var k,l,n,h,z,o,p,q,e,b,r,i,A,B,C,f int32
var D,g,E,s,t,u,F,j,v,G,c int32
var H,w,I,x,J,y,K,L,N,d int64
_=D
k= *_i32(a,uint32(l0))
H= *_i64(a,uint32(k)+64)
*_i64(a,uint32(k)+64)=H+1
l= *_i32(a,uint32(l0)+16)
if l!=0{goto b
}
c:N=Fn934(m)
a=m.M
G=m.ExcPending
if G!=0{goto d
}
c= *_i32(a,uint32(l0))
*_i64(a,uint32(c)+88)=N
d=0
*_i64(a,uint32(c)+96)=d
*_i64(a,uint32(c)+72)=d
*_i64(a,uint32(c)+104)=d
*_i64(a,uint32(c)+112)=d
*_i64(a,uint32(c)+120)=d
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+40)=d
return
b:n=l
h=0
e:z= *_i32(a,uint32(l0)+4)
o=z+h<<2
p= *_i32(a,uint32(o))
if p!=0{goto f
}
j=n
g:v=h+1
if uint32(v)<uint32(j){n=j
h=v
goto e
}
goto c
f:q=p
h:e= *_i32(a,uint32(l0))
b=q+e
r= *_i32(a,uint32(b)+4)
i= *_i32(a,uint32(b))
*_i32(a,uint32(r+e))=i
if i!=0{goto i
}
j:w= *_i64(a,uint32(e)+80)
if w!=0{goto k
}
l:x= *_i64(a,uint32(e)+72)
if x!=0{goto m
}
n:J= *_i64(a,uint32(b)+16)
if J<=0{goto o
}
C=m.G0
f=C-16
m.G0=f
*_i64(a,uint32(f)+8)=0
y=1000000000
D=Fn37745(m,0,y,f+8)
a=m.M
K= *_i64(a,uint32(f)+8)
L=base.I64_div_u_s(K,y)
m.G0=f+16
g= *_i32(a,uint32(l0))
E= *_i32(a,uint32(g)+128)
*_i32(a,uint32(b))=E
*_i32(a,uint32(b)+4)=128
s=b-g
*_i32(a,uint32(g)+128)=s
*_i64(a,uint32(b)+48)=L
t= *_i32(a,uint32(b))
if t==0{goto a
}
*_i32(a,uint32(t+g)+4)=s
a:u= *_i32(a,uint32(o))
if u!=0{q=u
goto h
}
F= *_i32(a,uint32(l0)+16)
j=F
goto g
i: *_i32(a,uint32(e+i)+4)=r
goto j
k:I= *_i64(a,uint32(b)+64)
*_i64(a,uint32(e)+80)=w-I
goto l
m: *_i64(a,uint32(e)+72)=x-1
goto n
o:A= *_i32(a,uint32(l0)+8)
Fn924(m,A,b)
a=m.M
B=m.ExcPending
if B==0{goto a
}
d:return
}
func Fn1094(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,v,w,x,c,y int32
var h,i,j,k,z,A,l,n,o,d,B,e,f,p,C,q int64
var g int64
r=m.G0
b=r-80
m.G0=b
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+40)=b+56
*_i32(a,uint32(b)+36)=b- -64
*_i32(a,uint32(b)+32)=b+72
t=Fn11538(m,s,8794555,b+32)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
h= *_i64(a,uint32(b)+72)
if 4<=uint64(h){goto d
}
i= *_i64(a,uint32(b)+64)
if uint64(i-2147483647)<=18446744071562067969{goto e
}
j= *_i64(a,uint32(b)+56)
if 2147483647<=j{goto f
}
c= *_i32(a,uint32(base.I32_wrap_i64(h)<<5)+uint32(_consts[4]))
k=m.T0[c].(func(*base.Module,int64,int64,int64)int64)(m,j,i,1)
a=m.M
if k==0{goto g
}
z= *_i64(a,uint32(b)+56)
A= *_i64(a,uint32(b)+64)
l=1
n=m.T0[c].(func(*base.Module,int64,int64,int64)int64)(m,z,A+l,l)
a=m.M
if n!=0{g=n
goto c
}
o= *_i64(a,uint32(b)+56)
if o== -1{goto h
}
e=1
f=m.T0[c].(func(*base.Module,int64,int64,int64)int64)(m,o+e,e,e)
a=m.M
if f==0{goto i
}
p=f
j:C= *_i64(a,uint32(b)+72)
if C==3{goto k
}
q=f
l:g=q
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=g-k
b:m.G0=b+80
return
a:return
d:Fn11511(m,1,9314091,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
e: *_i32(a,uint32(b))=2147483646
Fn11511(m,2,9101694,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
f: *_i32(a,uint32(b)+16)=2147483646
Fn11511(m,3,9099411,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:Fn13880(m,8897090,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h:d=1
B=m.T0[c].(func(*base.Module,int64,int64,int64)int64)(m,d,d,d)
a=m.M
g=B
goto c
i:p=2380953
goto j
k:q=p
goto l
}
func Fn1222(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,h,o,G,f,H,p,q,I,r,g,J,K,s,i,t int32
var u,v,L,N,c,w,j,x,y,z,O,A,B,k,l,n int32
var C,D,E,F,P,Q,d,e,R,S,T,U,V,W,X,Y int32
var Z int32
b=0
h= *_i32(a,uint32(l0)+28)
if uint32(h-4)<=4294967292{goto g
}
f=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H!=6{goto h
}
r= *_i32(a,uint32(f))
if r!=0{g=r
goto c
}
s=0
i:if h==1{d=b
e=b
goto b
}
i=l0- -64
t=int32(*_u8(a,uint32(l0)+72))
if t!=6{goto j
}
N= *_i32(a,uint32(i))
c=N
d:w=0
if h!=3{d=w
e=c
goto b
}
j=l0+80
x=int32(*_u8(a,uint32(l0)+88))
if x==6{goto k
}
if x==1{d=w
e=c
goto b
}
y=3
z=Fn11520(m,j,y)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if z!=0{d=z
e=c
goto b
}
A=j
B=y
l:k=A
l=B
n=5
e:C=9
D=n
E=k
F=l
m:Fn11503(m,C,F,0,D,E)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return
b:R= *(*int32)(unsafe.Add(a,_consts[5]))
S= *_i32(a,uint32(l1))
Fn11636(m,R,S,8939413,4,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if e!=0{goto n
}
o:if d!=0{goto p
}
f:return
k:Q= *_i32(a,uint32(j))
d=Q
e=c
goto b
g:o=1
Fn11502(m,o,3)
a=m.M
G=m.ExcPending
if G==0{C=o
D=b
E=b
F=b
goto m
}
a:return
c:J= *_i32(a,uint32(g)+16)
K=Fn37997(m,g+20)
a=m.M
if J==K{s=g
goto i
}
k=f
l=1
n=16
goto e
h:p=1
q=Fn11520(m,f,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if q!=0{g=q
goto c
}
k=f
l=p
n=16
goto e
j:if t==1{c=b
goto d
}
u=2
v=Fn11520(m,i,u)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if v!=0{c=v
goto d
}
A=i
B=u
goto l
n:U= *(*int32)(unsafe.Add(a,_consts[5]))
V= *_i32(a,uint32(l1))
Fn11636(m,U,V,8931317,4,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto o
p:X= *(*int32)(unsafe.Add(a,_consts[5]))
Y= *_i32(a,uint32(l1))
Fn11636(m,X,Y,8933533,8,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto f
goto f
}
func Fn1479(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,d,b,F,k,G,r,c,H,I,J,K,e,s,L,N int32
var t,O,u,P,Q,l,v,R,f,n,g,h,w,i,x,S int32
var T,y,o,z,U,p,A,B,q,C,j,V,D,W,X,Y int32
var Z,aa int32
_=Z
E=m.G0
d=E-16
m.G0=d
b= *_i32(a,uint32(l0)+28)
F=int32(*_u8(a,uint32(l0)+27))
if F&8!=0{goto h
}
r= *_i32(a,uint32(l0)+16)
c=r-16
H= *_i32(a,uint32(c))
if H==0{goto i
}
if b!=0{goto j
}
e=0
k:s= *_i32(a,uint32(c)+4)
if s==0{goto l
}
N=int32(*_u8(a,uint32(s)+24))
if N&65535==2{goto m
}
t=27972584
n:O= *_i32(a,uint32(t))
u=O
o:P=Fn1721(m,e,b,u)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto b
}
l=0
if c==l{f=l
goto c
}
v= *_i32(a,uint32(c))
if v==0{f=l
goto c
}
R= *_i32(a,uint32(v))
f=R
c:n= *_i32(a,uint32(f)+20)
if n==0{goto b
}
g= *_i32(a,uint32(f)+24)
if b==0{q=g
goto d
}
if g==0{q=g
goto d
}
h=g
p:w=b
i=e
q:x=8
S=int32(*_u8(a,uint32(i+x)))
if S==x{goto r
}
e:A=w-1
if A!=0{w=A
i=i+16
goto q
}
q=h
d:C=q
s:j= *_i32(a,uint32(c)+4)
if j==0{goto f
}
V= *_i32(a,uint32(j)+8)
D=V+1
if D==0{goto f
}
*_i32(a,uint32(j)+8)=D
f:W=Fn1715(m,j,n,e,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(c)+4)
Z=Fn1717(m,Y,W,n,C)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b:m.G0=d+16
return
h:k=0
Fn11503(m,10,b,k,k,k)
a=m.M
G=m.ExcPending
if G==0{goto b
}
a:return
i:I= *_i32(a,uint32(r)+16)
J= *_i32(a,uint32(I)+4)
*_i32(a,uint32(d))=J
Fn13876(m,0,9202913,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
j:e=l0+48
goto k
l:L= *(*int32)(unsafe.Add(a,_consts[6]))
u=L
goto o
m:t=27972648
goto n
t:C=0
goto s
u:B= *_i32(a,uint32(h)+24)
if B!=0{h=B
goto p
}
goto t
r:T= *_i32(a,uint32(i))
y=T-16
o=0
if y==o{p=o
goto g
}
z= *_i32(a,uint32(y))
if z==0{p=o
goto g
}
U= *_i32(a,uint32(z))
p=U
g:if p==h{goto u
}
goto e
goto e
}
func Fn1687(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,B,e,c,f,C,q,h,r,i,j,D,E,s,g int32
var F,t,u,G,k,l,b,H,v,I,w,J,K,L,N,O int32
var P,Q,R,S,T,U,x,n,y,o,p,V,d int32
z=m.G0
A=m.G4
if z-A<65536{goto g
}
B=m.G0
e=B-16
m.G0=e
c= *_i32(a,uint32(l1)+20)
f= *_i32(a,uint32(l1)+16)
if f!=0{goto h
}
E= *_i32(a,uint32(c)+4)
switch E-9{case 0,4:goto i
default:}
G= *_i32(a,uint32(c)+12)
k=G
j:if k!=0{l=k
goto c
}
d=0
b: *_i32(a,uint32(l1)+16)=d
m.G0=e+16
return
g:base.Wasm_trap_unreachable()
for{}
c:b=l
d:H= *_i32(a,uint32(b)+4)
if H!=1{goto e
}
v=Fn15437(m,b,8549002,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if v!=0{goto k
}
l:U= *_i32(a,uint32(b)+4)
if U!=1{goto e
}
x= *_i32(a,uint32(b)+12)
if x!=0{b=x
goto d
}
e:n=b
m:y= *_i32(a,uint32(n)+24)
if y!=0{b=y
goto d
}
o= *_i32(a,uint32(n)+20)
if c==o{goto n
}
if o!=0{n=o
goto m
}
p=0
Fn13876(m,p,9479599,p)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=p
goto b
h:C= *_i32(a,uint32(f)+4)
if C==1{goto o
}
p:h=f
q:r= *_i32(a,uint32(h)+24)
if r!=0{l=r
goto c
}
i= *_i32(a,uint32(h)+20)
if c==i{goto r
}
if i!=0{h=i
goto q
}
j=0
Fn13876(m,j,9479599,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=j
goto b
o:q= *_i32(a,uint32(f)+12)
if q!=0{l=q
goto c
}
goto p
r:d=0
goto b
a:return
i:if c==0{goto f
}
s= *_i32(a,uint32(c)+12)
if s==0{goto f
}
g=s
s:F= *_i32(a,uint32(g)+4)
if F==1{goto t
}
t= *_i32(a,uint32(g)+24)
if t!=0{g=t
goto s
}
f:u=0
u:k=u
goto j
t:u=g
goto u
k:w=Fn449(m,v,e+15)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0)+16)
L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L)+4)
O=int32(*_u8(a,uint32(N)+25))
P=Fn1808(m,K,w,base.B2i32(O<<8==256))
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u8(a,uint32(e)+15))
if R==1{goto v
}
w:if P!=0{d=b
goto b
}
goto l
v:S= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[S].(func(*base.Module,int32))(m,w)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto w
n:d=0
goto b
}
func Fn2417(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,d,B,l,C,D,E,F,G,H,I,J,K,i,L,N int32
var n,o,b,f,O,P,p,q,g,Q,R,S,r,s,t,T int32
var U,u,h,V,W,X,v,w,x,Y,Z,y,aa,ab,ac,j int32
var c,ad,ae,af,ag,ah,z,ai,k,aj,ak,e int32
_=ad
A=m.G0
d=A-272
m.G0=d
B= *_i32(a,uint32(l0)+uint32(_consts[8]))
l=Fn2413(m,l1,12289,B*1000)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if l<=0{goto h
}
H=int32(*_u8(a,uint32(l0)+uint32(_consts[9])))
if H!=1{goto d
}
I= *_i32(a,uint32(l0))
if l1==I{goto i
}
K=int32(*_u8(a,uint32(l0)+uint32(_consts[10])))
if K!=1{goto d
}
i= *_i32(a,uint32(l0)+uint32(_consts[11]))
L= *_i32(a,uint32(i)+uint32(_consts[12]))
if L==0{goto d
}
N= *_i32(a,uint32(i)+4)
n=N
o=i+4108
j:b= *_i32(a,uint32(o))
if b==0{goto d
}
k:f=Fn16457(m,b,l2,l3)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if b!=0{goto l
}
c=base.B2i32(f<=0)
a:switch c{case 0:e=f
goto c
default:case 2,7:goto m
case 6:goto n
}
z=0
Fn10898(m,z,2,9063137,z)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
e= -1
c:m.G0=d+272
return e
b:return 0
h:if l==0{goto o
}
p:D= *(*int32)(unsafe.Add(a,_consts[13]))
E=Fn10949(m,D,d+16,256)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(d))=E
Fn10898(m,0,2,8635152,d)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
e= -1
goto c
o: *(*int32)(unsafe.Add(a,_consts[13]))=73
goto p
d:k=Fn14031(m,l1,l2,l3,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if k!= -1{e=k
goto c
}
ak= *(*int32)(unsafe.Add(a,_consts[13]))
if ak==27{goto d
}
e=k
goto c
i:J=int32(*_u8(a,uint32(l0)+uint32(_consts[14])))
if J!=1{goto d
}
n=l1
o=l0+4436
goto j
m: *_i32(a,uint32(d)+20)=513
*_i32(a,uint32(d)+16)=n
af=Fn14047(m,d+16,1,300)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if af<=0{e=f
goto c
}
ah=int32(*_i16(a,uint32(d)+22))
if 0<ah{goto k
}
e=f
goto c
n:ad=Fn16462(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
e=f
goto c
l:if 0<f{j=0
goto e
}
P= *_i32(a,uint32(b))
if P!=0{goto q
}
p= *_i32(a,uint32(b)+124)
switch p-1{case 0:j=p
goto e
case 1:goto f
default:}
q= *_i32(a,uint32(b)+52)
if q==3{goto r
}
u=q
s:if u==2{goto t
}
u:Z= *_i32(a,uint32(b)+52)
y=Z-4
if uint32(y)<5{goto v
}
g:aa=int32(*_u8(a,uint32(b)+72))
if aa&2==0{goto f
}
ab= *_i32(a,uint32(b)+304)
if ab!=0{goto f
}
c=6
goto a
e:c=j
goto a
q:c=1
goto a
v:ac=int32(*_u8(a,uint32(y)+uint32(_consts[15])))
j=ac
goto e
f:c=5
goto a
r:g= *_i32(a,uint32(b)+40)
Q=Fn17203(m,g,1)
a=m.M
if Q!=0{goto w
}
R=Fn17203(m,g,2)
a=m.M
if R!=0{goto x
}
S=Fn17203(m,g,4)
a=m.M
if S!=0{goto y
}
T= *_i32(a,uint32(b))
if T!=0{goto g
}
U= *_i32(a,uint32(b)+52)
u=U
goto s
w:c=2
goto a
x:c=3
goto a
y:r= *_i32(a,uint32(g)+32)
if r==3{goto z
}
s=5
A:if r==2{goto B
}
t=s
C:c=t
goto a
z:s=8
goto A
B:t=7
goto C
t:h= *_i32(a,uint32(b)+44)
V=Fn17203(m,h,2)
a=m.M
if V!=0{goto D
}
W=Fn17203(m,h,1)
a=m.M
if W!=0{goto E
}
X=Fn17203(m,h,4)
a=m.M
if X!=0{goto F
}
Y= *_i32(a,uint32(b))
if Y!=0{goto g
}
goto u
D:c=3
goto a
E:c=2
goto a
F:v= *_i32(a,uint32(h)+32)
if v==3{goto G
}
w=5
H:if v==2{goto I
}
x=w
J:c=x
goto a
G:w=8
goto H
I:x=7
goto J
}
func Fn2774(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,b,u,v,w,e,f,g,x,h,y,i,j,k,c,z int32
var l,A,n,o,B,C,D,E,p,F,q,G,H,I,J,K int32
var L,N,O,r,P,Q,R,d,S,T,U,s,V int32
var W float64
t=m.G0
b=t-32
m.G0=b
u= *_i32(a,uint32(l0))
*_i64(a,uint32(b)+24)=0
v=Fn9457(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+4)=v
e=u-16
f=Fn31602(m,e)
a=m.M
if f==0{goto d
}
W=Fn37884(m,base.F64_convert_i32_s(int32(10)))
a=m.M
g=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_s(f),W),float64(1e-06)))+1
e:x= *_i32(a,uint32(e))
if x==0{goto f
}
h=1
y= *_i32(a,uint32(e)+8)
if y==h{goto g
}
i=h
h:j=i
i:k=g+int32(uint32(j)>>31)
c=Fn11462(m,(k+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+16)=k
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
l=c+20
Fn14169(m,l,10,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
n= *_i32(a,uint32(c)+16)
o=l+n
B=int32(*_u8(a,uint32(o-1)))
if B==0{goto j
}
C=0
*_u8(a,uint32(o))=uint8(C)
k: *_i32(a,uint32(b)+16)=262
*_i32(a,uint32(b)+8)=c
Fn9452(m,b+24,b+8,b+4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=int32(*_u8(a,uint32(b)+17))
if E==0{goto b
}
p= *_i32(a,uint32(b)+8)
F= *_i32(a,uint32(p))
q=F-1
*_i32(a,uint32(p))=q
if q!=0{goto b
}
G= *_i32(a,uint32(b)+8)
Fn11415(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:I= *_i32(a,uint32(l0))
J=Fn13540(m,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=J
Fn9452(m,b+24,b+8,b+4)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+4)
Fn9459(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
r= *_i32(a,uint32(b)+24)
P= *_i32(a,uint32(r)+16)
Q=Fn11472(m,r+20,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l1))=Q
d= *_i32(a,uint32(b)+24)
S= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l2))=S
T=int32(*_u8(a,uint32(d)+4))
if T&64!=0{goto c
}
U= *_i32(a,uint32(d))
s=U-1
*_i32(a,uint32(d))=s
if s!=0{goto c
}
Fn11415(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:m.G0=b+32
return 0
a:return 0
d:g=1
goto e
f:j=0
goto i
g:i= -1
goto h
j: *_i32(a,uint32(c)+16)=n-1
goto k
}
func Fn3087(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,k,l,c,n,o,p,q,d,r,s,t,u,e,K,v int32
var w,x,f,g,h,L,y,i,z,A,j,B,C,D,N,E int32
var F,G,O,H,I,P,Q,J int32
var R int64
b= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0))
l=k-1
c=l1*1580030169
n=8
o=l&(int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(n)%32))^base.I32_rotr(c,n))
p=b+o<<3
q= *_i32(a,uint32(p))
if q!=0{goto c
}
e=p
d: *_i32(a,uint32(e)+4)=l2
*_i32(a,uint32(e))=l1
K= *_i32(a,uint32(l0)+4)
v=1
w=K+v
*_i32(a,uint32(l0)+4)=w
if uint32(w)<=uint32(int32(uint32(k)>>(uint(v)%32))){J= -1
goto a
}
x= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0))
g=f<<1
h=Fn11470(m,g,8)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(l0)+8)=h
*_i32(a,uint32(l0))=g
if f!=0{goto e
}
f:Fn11415(m,x)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
return-1
a:return J
g:Q= *_i32(a,uint32(b+d<<3)+4)
J=Q
goto a
c:d=o
r=q
h:if l1==r{goto g
}
s=(d+1)&l
t=b+s<<3
u= *_i32(a,uint32(t))
if u!=0{d=s
r=u
goto h
}
e=t
goto d
b:return 0
e:y=g-1
i=0
i:z=x+i<<3
A= *_i32(a,uint32(z))
if A!=0{goto j
}
k:I=i+1
if I!=f{i=I
goto i
}
goto f
j:j=A*1580030169
B=8
C=(int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(B)%32))^base.I32_rotr(j,B))&y
D=h+C<<3
N= *_i32(a,uint32(D))
if N!=0{goto l
}
H=D
m:R= *_i64(a,uint32(z))
*_i64(a,uint32(H))=R
goto k
l:E=C
n:F=(E+1)&y
G=h+F<<3
O= *_i32(a,uint32(G))
if O!=0{E=F
goto n
}
H=G
goto m
}
func Fn3201(m*base.Module,l0 int32)int32{a:=m.M
var X,e,f,Y,Z,b,aa,h,ab,r,k,p,ac,s,ad,ae int32
var t,l,u,af,i,j,v,ag,q,w,x,ah,y,ai,z,A int32
var B,n,C,o,D,E,F,G,H,I,c,d,J,K,L,N int32
var O,P,Q,R,S,T,aj,ak,al,U,am,an,V,ao,ap,aq int32
var ar,as,at,au,av,aw,W,ax,ay,az,aA,aB,aC,aD,aE int32
var g,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO int64
_,_=az,aC
X=m.G0
e=X-16
m.G0=e
f= *_i32(a,uint32(l0)+16)
Y= *_i32(a,uint32(f)+24)
Z= *_i32(a,uint32(f)+16)
b=Fn11462(m,(Y-int32(uint32(Z^-1)>>30)&1)<<4+104)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
g=0
*_i64(a,uint32(b)+48)=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
h=b+56
Fn13598(m,h,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
r=0
*_i32(a,uint32(h)+24)=r
k= *_i32(a,uint32(f)+24)
if k==r{goto b
}
p=b+88
ac=int32(*_u8(a,uint32(f)+19))
if ac&2==0{goto c
}
s= *_i32(a,uint32(f)+216)
if s==0{goto c
}
ad= *(*int32)(unsafe.Add(a,_consts[16]))
ae= *_i32(a,uint32(ad+s))
t=ae
e:l= *_i32(a,uint32(t))
u=l+k<<4
af=int32(*_u8(a,uint32(f)))
if af!=1{goto f
}
B=k&3
if B!=0{goto g
}
H=p
I=l
h:if uint32((k-1)&268435455)<3{goto b
}
c=H
d=I
i:aH= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aH
aI= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aI
J=24
aJ= *_i64(a,uint32(d+J))
*_i64(a,uint32(c+J))=aJ
K=16
aK= *_i64(a,uint32(d+K))
*_i64(a,uint32(c+K))=aK
L=40
aL= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=aL
N=32
aM= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=aM
O=48
aN= *_i64(a,uint32(d+O))
*_i64(a,uint32(c+O))=aN
P=56
aO= *_i64(a,uint32(d+P))
*_i64(a,uint32(c+P))=aO
Q= -64
R=d-Q
if R!=u{c=c-Q
d=R
goto i
}
b:S=b+48
if S!=0{goto j
}
T=27981276
k: *_i64(a,uint32(T))=0
aj= *_i32(a,uint32(b)+72)
ak=Fn13250(m,aj+48,8812772,11)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+8)=ak
*_i32(a,uint32(b)+24)=0
U= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+16)=U
am=Fn13250(m,U+48,8812784,13)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+40)=h
*_i32(a,uint32(b)+28)=am
V=0
*_i32(a,uint32(b)+44)=V
ao= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+36)=ao
*_i32(a,uint32(e)+12)=V
ap= *_i32(a,uint32(l0-56))
aq=Fn3093(m,ap,e+12)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b))=aq
as= *_i32(a,uint32(e)+12)
if as<=0{goto l
}
d:W=0
Fn13876(m,W,8657073,W)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
m:m.G0=e+16
return h
a:return 0
c:t=f+32
goto e
f:i=p
j=l
n:v=4
ag= *_i32(a,uint32(j+v))
q= *_i32(a,uint32(j))
w=8
x= *_i32(a,uint32(j+w))
*_i32(a,uint32(i+w))=x
*_i32(a,uint32(i+v))=ag
*_i32(a,uint32(i))=q
if x&65280!=0{goto o
}
p:y=12
ai= *_i32(a,uint32(j+y))
*_i32(a,uint32(i+y))=ai
z=16
A=j+z
if A!=u{i=i+z
j=A
goto n
}
goto b
o:ah= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ah+1
goto p
g:n=p
C=B
o=l
q:aF= *_i64(a,uint32(o)+8)
*_i64(a,uint32(n)+8)=aF
aG= *_i64(a,uint32(o))
*_i64(a,uint32(n))=aG
D=16
E=n+D
F=o+D
G=C-1
if G!=0{n=E
C=G
o=F
goto q
}
H=E
I=F
goto h
j:T=S
goto k
r:ay= *_i32(a,uint32(b))
az=Fn3188(m,b,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(b)+4)
aC=Fn3188(m,b,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn13604(m,h,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto m
l: *_i32(a,uint32(e)+12)=0
at= *_i32(a,uint32(l0-52))
au=Fn3093(m,at,e+12)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+4)=au
aw= *_i32(a,uint32(e)+12)
if aw<=0{goto r
}
goto d
goto d
}
func Fn3242(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,r,b,s,t,g,u,h,v,d,w,x,i,j,y,k int32
var l,n,o,z,e,A,B,C,D,E,F,G,H,I,J,p int32
var K,L,N,O,P,q,f,Q,R,S,T int32
_,_,_=B,Q,S
c=0
r=m.G0
b=r-144
m.G0=b
s=2
*_u16(a,uint32(b)+84)=uint16(s)
*_i32(a,uint32(b)+80)=26254004
*_i32(a,uint32(b)+76)=c
Fn3096(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=1
u= *_i32(a,uint32(l0)+28)
if u!=g{goto e
}
d=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==6{goto f
}
i=1
j=Fn11520(m,d,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if j!=0{e=j
goto b
}
k=d
l=i
n=9
o=4
g:Fn11503(m,n,l,0,o,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:S=Fn35521(m,b+80)
a=m.M
T=m.ExcPending
if T==0{m.G0=b+144
return
}
a:return
b:A= *_i32(a,uint32(e)+16)
B=Fn3115(m,b+80,e+20,A,b+76)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+76)
*(*int32)(unsafe.Add(a,_consts[17]))=D
E= *_i32(a,uint32(b)+76)
if 0<E{goto h
}
Fn31997(m,b+12,b+80)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+76)
*(*int32)(unsafe.Add(a,_consts[17]))=H
I= *_i32(a,uint32(b)+76)
if 0<I{goto i
}
p=Fn3116(m,b+12,b+76)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+76)
*(*int32)(unsafe.Add(a,_consts[17]))=L
N= *_i32(a,uint32(b)+76)
if 0<N{goto j
}
*_i32(a,uint32(l1))=p
P=int32(*_u8(a,uint32(p)+4))
if P&64!=0{goto k
}
q=262
l:f=q
d: *_i32(a,uint32(l1)+8)=f
Q=Fn35521(m,b+12)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
e:h=1
Fn11502(m,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=c
l=c
n=g
o=0
goto g
f:x= *_i32(a,uint32(d))
e=x
goto b
h:Fn3097(m,0,8850496)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
i:Fn3097(m,0,8710420)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=2
goto d
j:Fn3097(m,0,9370461)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
f=2
goto d
k:q=6
goto l
}
func Fn3329(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,c,b,g,p,q,r,s,h,t,u,v,i,w,x int32
var j,y,z,d,k,A,e,l,B,C,D,f,E,F,G,H int32
var I,J int32
var K,L int64
n=m.G0
o=m.G4
if n-o<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
g=0
*_i32(a,uint32(b)+44)=g
Fn3096(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b)+20)=s
*_i32(a,uint32(b)+16)=c+ -20
*_i32(a,uint32(b)+24)=c+ -8
*_i32(a,uint32(b)+28)=c+ -16
if r==8{goto d
}
h=0
e:t=Fn11539(m,q,h,8796769,c+-48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
K= *_i64(a,uint32(b)+56)
if 24<=uint64(K){goto f
}
L= *_i64(a,uint32(b)+48)
if uint64(L-2147483648)<=18446744069414584319{goto g
}
z= *_i32(a,uint32(b)+44)
d= *_i32(a,uint32(z))
k=d-16
Fn3096(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e= *_i32(a,uint32(d-8))
if e==0{goto h
}
C= *_i32(a,uint32(b)+56)
D= *_i32(a,uint32(b)+48)
f=d-12
E= *_i32(a,uint32(e))
F= *_i32(a,uint32(E)+28)
m.T0[F].(func(*base.Module,int32,int32,int32,int32))(m,e,C,D,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(f))
*(*int32)(unsafe.Add(a,_consts[17]))=H
I= *_i32(a,uint32(f))
if 0<I{goto i
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:h=l0+16
goto e
f:v=int32(*_u8(a,uint32(l0)+24))
if v==8{goto j
}
i=2
k:Fn11511(m,i,9015892,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
j:i=1
goto k
g:x=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b))=9223372034707292160
if x==8{goto l
}
j=3
m:Fn11511(m,j,9101494,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
l:j=2
goto m
h:l=0
Fn13876(m,l,8684739,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
i:Fn3104(m,k,9063042)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3348(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,c,b,v,w,x,y,j,z,A,B,k,C,D,f,l int32
var E,n,o,F,G,g,H,I,J,K,p,L,N,q,r,s int32
var h,d,e,O,t,P,u,Q,R int32
var S int64
_=Q
i=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+52)=i
Fn3096(m,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+28)
x=int32(*_u8(a,uint32(l0)+24))
y= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b))=c+ -12
*_i32(a,uint32(b)+8)=c+ -8
if x==8{goto f
}
j=0
g:z=Fn11539(m,w,j,8805101,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto b
}
S= *_i64(a,uint32(b)+56)
if 2<=uint64(S){goto h
}
D= *_i32(a,uint32(b)+52)
f= *_i32(a,uint32(D))
l=f-16
Fn3096(m,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n= *_i32(a,uint32(f-8))
if n==0{goto i
}
G= *_i32(a,uint32(b)+56)
g=f-12
Fn31735(m,c+-48,n,G,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(g))
*(*int32)(unsafe.Add(a,_consts[17]))=I
J= *_i32(a,uint32(g))
if 0<J{goto j
}
p=c+ -48
L=int32(*_u8(a,uint32(p)+4))
switch L{case 0:s=9844351
goto c
case 1:goto k
case 2:goto l
default:}
base.Wasm_trap_unreachable()
for{}
a:return
b:m.G0=b- -64
return
f:j=l0+16
goto g
h:B=int32(*_u8(a,uint32(l0)+24))
if B==8{goto m
}
k=2
n:Fn11511(m,k,9304236,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
m:k=1
goto n
i:o=0
Fn13876(m,o,8684739,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=u
Q=Fn34397(m,c+-48)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
j:Fn3104(m,l,9059163)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
u=2
goto d
e:d=Fn37997(m,h)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
t=e+20
if d!=0{goto o
}
p: *_i32(a,uint32(l1))=e
P=0
*_u8(a,uint32(d+t))=uint8(P)
u=262
goto d
c:h=s
goto e
k:s=c+ -29
goto c
l:N= *_i32(a,uint32(p)+28)
q= *_i32(a,uint32(N)+4)
if q!=0{goto q
}
r=9844351
r:h=r
goto e
q:r=q
goto r
o:base.MemoryCopy(m,t,h,d)
goto p
}
func Fn3725(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,b,c,v,k,w,g,x,l,y,d,e,z,n,o,p int32
var A,f,B,C,h,D,E,i,F,G,q,H,r,I,J,s int32
var K,j int32
var L,N,O,t int64
u=m.G0
b=u-48
m.G0=b
c= *_i32(a,uint32(l4))
v= *_i32(a,uint32(c-24))
if v==0{goto d
}
g=c-20
x= *_i32(a,uint32(g))
if x==0{goto e
}
*_i32(a,uint32(b)+16)=c
L= *_i64(a,uint32(l4)+4)
*_i64(a,uint32(b)+20)=L
d=Fn37997(m,l1)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
n=e+20
if d!=0{goto f
}
g:o=0
*_u8(a,uint32(d+n))=uint8(o)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=e
p= *_i32(a,uint32(g))
A=int32(*_u8(a,uint32(p)+6))
if A&4==o{i=p
goto b
}
f=Fn11446(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(g))
base.MemoryCopy(m,f,C,int32(156))
h= *_i32(a,uint32(f)+8)
D=int32(*_u8(a,uint32(h)+4))
if D&64!=0{i=f
goto b
}
E= *_i32(a,uint32(h))
*_i32(a,uint32(h))=E+1
i=f
b:F= *_i32(a,uint32(c-8))
G= *_i32(a,uint32(c-12))
q=0
Fn12023(m,i,F,G,b,2,b+16,q,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
r=int32(*_u8(a,uint32(b)+8))
if r!=4{goto h
}
O= *_i64(a,uint32(b))
t=O
i:Fn13803(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
s=base.I32_wrap_i64(t)
j:Fn13803(m,b+32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
j=s
c:m.G0=b+48
return j
d:k=0
Fn13876(m,k,9048938,k)
a=m.M
w=m.ExcPending
if w==0{j=80
goto c
}
a:return 0
e:l=0
Fn10898(m,l,2,8510078,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=80
goto c
f:base.MemoryCopy(m,n,l1,d)
goto g
h:if r==0{s=80
goto j
}
N=Fn13641(m,b,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
t=N
goto i
}
func Fn4251(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,j,k,l,e,n,o,p,f,q,r,b,s,t int32
var u,v,w,x,y,z,A,c,B int32
var d int64
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j=int32(*_u8(a,uint32(l1)))
switch j{case 0:goto d
default:case 9,10,12,13,32:goto e
case 47:goto f
case 62:goto g
}
h:z= *_i32(a,uint32(l0)+44)
Fn3912(m,z,l1,32)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(l0))=3123
c=l1
a:B=m.G0
m.G0=B+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:v=int32(*_u8(a,uint32(l0)+128))
if v!=1{goto h
}
w= *_i32(a,uint32(l0)+44)
x= *_i32(a,uint32(l0)+80)
Fn3912(m,w,x,16)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c=l2
goto a
g: *_i32(a,uint32(l0))=3087
k=int32(*_u8(a,uint32(l0)+120))
if k&16==0{goto i
}
j:e= *_i32(a,uint32(l0)+32)
n=int32(*_u8(a,uint32(e)+44))
if n&1!=0{goto k
}
f=e
l:q= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l0)+8)
b=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,l0,f,q)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l0)+32)=b
if b==0{goto m
}
d=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
u= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=u
c=l1+1
goto a
f: *_i32(a,uint32(l0))=3124
c=l1+1
goto a
e: *_i32(a,uint32(l0))=3123
c=l1+1
goto a
i:Fn4163(m,l0)
a=m.M
l=m.ExcPending
if l==0{goto j
}
b:return 0
k:Fn4164(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l0)+32)
f=p
goto l
m:t= *_i32(a,uint32(l0)+124)
if t==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto a
}
c=l2
goto a
}
func Fn4254(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,b,d,v,w,n,g,h,o,e,x,p,i,y,z,A int32
var B,q,r,j,c,k,s,f,C,t,l int32
u=base.B2i32(uint32(l2)<=uint32(l1))
if uint32(l2)<=uint32(l1){goto b
}
b=0
c:d=l1+b
v=int32(*_u8(a,uint32(d)))
w= *_i32(a,uint32(v<<2)+uint32(_consts[19]))
if w==255{goto d
}
q=b+1
if l1+q!=l2{b=q
goto c
}
if u==0{goto e
}
f:return l2
b:return l1
g: *_i32(a,uint32(l0)+124)=2
return l2
d:n= *_i32(a,uint32(l0)+72)
g= *_i32(a,uint32(l0)+68)
if uint32(n)<uint32(g+b){goto h
}
i=g
i:if b!=0{goto j
}
k: *_i32(a,uint32(l0)+68)=b+i
y=int32(*_u8(a,uint32(d)))
if y==59{goto l
}
m:B= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=B
return d
h:h= *_i32(a,uint32(l0)+64)
o=n-h
e=Fn4328(m,h,o+b+4096)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+64)=e
if e==0{goto g
}
p=e+(g-h)
*_i32(a,uint32(l0)+68)=p
*_i32(a,uint32(l0)+72)=e+o+b+4096
i=p
goto i
a:return 0
j:base.MemoryCopy(m,i,l1,b)
goto k
l:z= *_i32(a,uint32(l0)+44)
Fn3912(m,z,d,48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto m
e:r= *_i32(a,uint32(l0)+72)
j= *_i32(a,uint32(l0)+68)
c=l2-l1
if uint32(r)<uint32(j+c){goto n
}
l=j
o:if c!=0{goto p
}
q: *_i32(a,uint32(l0)+68)=c+l
return l2
r: *_i32(a,uint32(l0)+124)=2
goto f
n:k= *_i32(a,uint32(l0)+64)
s=c+r-k+4096
f=Fn4328(m,k,s)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+64)=f
if f==0{goto r
}
*_i32(a,uint32(l0)+72)=f+s
t=f+(j-k)
*_i32(a,uint32(l0)+68)=t
l=t
goto o
p:base.MemoryCopy(m,l,l1,c)
goto q
}
func Fn4397(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,h,i,j,k,d,l,n,o,p,q,r,s int32
var t,u,c,v,w,x,y,z,A,B int32
_,_=n,x
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g-352
m.G0=b
Fn9005(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+80)=8467414
*_i32(a,uint32(b)+84)=9066992
Fn9007(m,2,b+80)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+68)=8797651
*_i32(a,uint32(b)+64)=8928642
Fn9007(m,2,b- -64)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+48)=8732582
k=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if k!=0{goto c
}
d=9065878
d: *_i32(a,uint32(b)+52)=d
Fn9007(m,2,b+48)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+32)=1
*_i64(a,uint32(b)+36)=8589934595
n=Fn11088(m,b+96,256,9095149,b+32)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+16)=8741833
*_i32(a,uint32(b)+20)=b+96
Fn9007(m,2,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn9008(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn9005(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b))=9489337
Fn9006(m,1,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn9008(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=m.G0
c=u-80
m.G0=c
Fn9005(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c)+36)=9066992
*_i32(a,uint32(c)+32)=8466173
Fn9007(m,2,c+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+24)=10
*_i64(a,uint32(c)+16)=38654705670
x=Fn11088(m,c+48,32,9095149,c+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c))=8742593
*_i32(a,uint32(c)+4)=c+48
Fn9007(m,2,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn9008(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
m.G0=c+80
Fn11006(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
m.G0=b+352
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c:d=9066992
goto d
}
func Fn4424(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,b,n,o,g,h,t,i,e,d,u,f,v,p,j,w int32
var x,y,k,q,z,r,A,B,c,l,C,D,E int32
var F int64
s=m.G0
b=s-560
m.G0=b
*_i32(a,uint32(b)+552)=l1
*_i32(a,uint32(b)+556)=l0
*_i32(a,uint32(b)+28)=0
*_i64(a,uint32(b)+8)=0
F= *(*int64)(unsafe.Add(a,_consts[21]))
n=l1-l2
if uint32(l3)<uint32(n){goto c
}
o=n
d:if uint32(l2)<=uint32(l1){goto e
}
g=0
f:h=Fn11462(m,g+21)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(b)+16)=base.I64_rotl(F,int64(32))
*_i32(a,uint32(b)+24)=h
i=h+20
*_i32(a,uint32(b))=i
*_i32(a,uint32(b)+4)=i+g
if l1!=0{goto g
}
c=h
l=i
h: *_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
*_i32(a,uint32(c)+16)=l-c-20
C=0
*_u8(a,uint32(l))=uint8(C)
if l4!=23248256{goto b
}
D= *_i32(a,uint32(b)+20)
if D==4{goto b
}
E= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=E|512
b:m.G0=b+560
return c
c:o=l3
goto d
e:g=o
goto f
a:return 0
g:e=l2
d=l3
i:u= *_i32(a,uint32(l4)+32)
f=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+556,b+552,b+32,128,b+28)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if uint32(f)<=uint32(e){goto j
}
p=f-e
if uint32(p)<uint32(d){goto k
}
j=d
l:w= *_i32(a,uint32(b)+552)
x= *_i32(a,uint32(l4)+36)
m.T0[x].(func(*base.Module,int32,int32,int32,int32))(m,b+32+e<<2,j,b,base.B2i32(w==0)|base.B2i32(uint32(d)<=uint32(f)))
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k=d-j
q=0
m:z= *_i32(a,uint32(b)+552)
if k!=0{goto n
}
r=0
o:if r!=0{e=q
d=k
goto i
}
A= *_i32(a,uint32(b))
B= *_i32(a,uint32(b)+24)
c=B
l=A
goto h
j:k=d
q=e-f
goto m
k:j=p
goto l
n:r=z
goto o
}
func Fn4448(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var n,o,p,a,g,q,r,h,s,d,t,e,u,v,w,x int32
var y,z,A,B,i,C,D,j,E,k,f,F,l,G,c int32
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
a=p-544
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+540))=l1
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=0
g= *(*int32)(unsafe.Add(b,uint32(l2)+40))
if g!=0{goto f
}
h=8
s= *(*int32)(unsafe.Add(b,uint32(l2)+32))
d=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,a+12,a+540,a+16,h,a+h)
b=m.M
t=m.ExcPending
if t!=0{goto d
}
if d==0{goto b
}
e=0
u= *(*int32)(unsafe.Add(b,uint32(a)+16))
if u== -1{c=e
goto a
}
if d==1{goto b
}
v= *(*int32)(unsafe.Add(b,uint32(a)+20))
if v== -1{c=e
goto a
}
if d==2{goto b
}
w= *(*int32)(unsafe.Add(b,uint32(a)+24))
if w== -1{c=e
goto a
}
if d==3{goto b
}
x= *(*int32)(unsafe.Add(b,uint32(a)+28))
if x== -1{c=e
goto a
}
if d==4{goto b
}
y= *(*int32)(unsafe.Add(b,uint32(a)+32))
if y== -1{c=e
goto a
}
if d==5{goto b
}
z= *(*int32)(unsafe.Add(b,uint32(a)+36))
if z== -1{c=e
goto a
}
if d==6{goto b
}
A= *(*int32)(unsafe.Add(b,uint32(a)+40))
if A== -1{c=e
goto a
}
if d==7{goto b
}
B= *(*int32)(unsafe.Add(b,uint32(a)+44))
if B== -1{c=e
goto a
}
b:i=1
C= *(*int32)(unsafe.Add(b,uint32(a)+540))
if C==0{c=i
goto a
}
g:D= *(*int32)(unsafe.Add(b,uint32(l2)+32))
j=m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,a+12,a+540,a+16,128,a+8)
b=m.M
E=m.ExcPending
if E!=0{goto d
}
if j==0{goto c
}
k=j
f=a+16
h:F= *(*int32)(unsafe.Add(b,uint32(f)))
if F!= -1{goto i
}
c=0
a:m.G0=a+544
return c
e:base.Wasm_trap_unreachable()
for{}
f:q=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l1)
b=m.M
r=m.ExcPending
if r==0{c=q
goto a
}
d:return 0
j:c=i
goto a
c:G= *(*int32)(unsafe.Add(b,uint32(a)+540))
if G!=0{goto g
}
goto j
i:l=k-1
if l!=0{k=l
f=f+4
goto h
}
goto c
goto c
}
func Fn4707(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,g,u,v,w,x,y,z,o,O,P,A,B,p,q int32
var r,C,b,s,c,d,Q,R,S,T,h,i,D,E,F,G int32
var H,I,t,U,V,J,K,j,k,L,N,l,n int32
e=l1<<2
f= *_i32(a,uint32(l2)+4)
g= *_i32(a,uint32(l2))
if uint32(f-g)<uint32(e){goto d
}
p=g
q=f
e:if l1==0{l=p
n=q
goto a
}
r=l0
C=l1
b=p
s=q
c=e-4
f:d= *_i32(a,uint32(r))
if uint32(d)<=1114111{goto g
}
*_i32(a,uint32(l2)+4)=s
*_i32(a,uint32(l2))=b
Fn4757(m,d,3507,l2)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
h= *_i32(a,uint32(l2)+4)
i= *_i32(a,uint32(l2))
if uint32(c)<=uint32(h-i){j=i
k=h
goto c
}
D= *_i32(a,uint32(l2)+24)
E=1
F=h-D-20
G=int32(uint32(F)>>(uint(E)%32))
if uint32(c)<uint32(G){goto h
}
H=c
i:I=H+F
t=Fn11479(m,D,E,I,21)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if t==0{l=i
n=h
goto a
}
V= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=t
J=20
K=t+J
j=K+(i-V)-J
k=K+I
c:L=4
N=C-1
if N!=0{r=r+L
C=N
b=j
s=k
c=c-L
goto f
}
l=j
n=k
a: *_i32(a,uint32(l2)+4)=n
*_i32(a,uint32(l2))=l
return
d:u= *_i32(a,uint32(l2)+24)
v=1
w=f-u-20
x=int32(uint32(w)>>(uint(v)%32))
if uint32(e)<uint32(x){goto j
}
y=e
k:z=y+w
o=Fn11479(m,u,v,z,21)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if o==0{l=g
n=f
goto a
}
P= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=o
A=20
B=o+A
p=B+(g-P)-A
q=B+z
goto e
j:y=x
goto k
b:return
g: *_u8(a,uint32(b)+3)=uint8(d)
Q=0
*_u8(a,uint32(b))=uint8(Q)
R=int32(uint32(d)>>8)
*_u8(a,uint32(b)+2)=uint8(R)
S=int32(uint32(d)>>16)
*_u8(a,uint32(b)+1)=uint8(S)
j=b+4
k=s
goto c
h:H=G
goto i
}
func Fn4710(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,g,u,v,w,x,y,z,o,O,P,A,B,p,q int32
var r,C,b,s,c,d,Q,R,S,T,h,i,D,E,F,G int32
var H,I,t,U,V,J,K,j,k,L,N,l,n int32
e=l1<<2
f= *_i32(a,uint32(l2)+4)
g= *_i32(a,uint32(l2))
if uint32(f-g)<uint32(e){goto d
}
p=g
q=f
e:if l1==0{l=p
n=q
goto a
}
r=l0
C=l1
b=p
s=q
c=e-4
f:d= *_i32(a,uint32(r))
if uint32(d)<=1114111{goto g
}
*_i32(a,uint32(l2)+4)=s
*_i32(a,uint32(l2))=b
Fn4757(m,d,3508,l2)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
h= *_i32(a,uint32(l2)+4)
i= *_i32(a,uint32(l2))
if uint32(c)<=uint32(h-i){j=i
k=h
goto c
}
D= *_i32(a,uint32(l2)+24)
E=1
F=h-D-20
G=int32(uint32(F)>>(uint(E)%32))
if uint32(c)<uint32(G){goto h
}
H=c
i:I=H+F
t=Fn11479(m,D,E,I,21)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if t==0{l=i
n=h
goto a
}
V= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=t
J=20
K=t+J
j=K+(i-V)-J
k=K+I
c:L=4
N=C-1
if N!=0{r=r+L
C=N
b=j
s=k
c=c-L
goto f
}
l=j
n=k
a: *_i32(a,uint32(l2)+4)=n
*_i32(a,uint32(l2))=l
return
d:u= *_i32(a,uint32(l2)+24)
v=1
w=f-u-20
x=int32(uint32(w)>>(uint(v)%32))
if uint32(e)<uint32(x){goto j
}
y=e
k:z=y+w
o=Fn11479(m,u,v,z,21)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if o==0{l=g
n=f
goto a
}
P= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=o
A=20
B=o+A
p=B+(g-P)-A
q=B+z
goto e
j:y=x
goto k
b:return
g:Q=0
*_u8(a,uint32(b)+3)=uint8(Q)
*_u8(a,uint32(b))=uint8(d)
R=int32(uint32(d)>>16)
*_u8(a,uint32(b)+2)=uint8(R)
S=int32(uint32(d)>>8)
*_u8(a,uint32(b)+1)=uint8(S)
j=b+4
k=s
goto c
h:H=G
goto i
}
func Fn4845(m*base.Module,l0 int32){a:=m.M
var e,b,f,g,h,c,i,j,d,k,l,n,o,p,q,r int32
var s,t int32
e=m.G0
b=e-160
m.G0=b
Fn9005(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+148)=9066992
*_i32(a,uint32(b)+144)=8466821
Fn9006(m,2,b+144)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+132)=9433029
*_i32(a,uint32(b)+128)=8743810
Fn9007(m,2,b+128)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=9396407
i=Fn37990(m,c,c)
a=m.M
if i!=0{goto b
}
d=8741889
c: *_i32(a,uint32(b)+100)=9396407
*_i32(a,uint32(b)+96)=d
Fn9007(m,2,b+96)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+84)=8699616
*_i32(a,uint32(b)+80)=8466983
Fn9007(m,2,b+80)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+68)=8578816
*_i32(a,uint32(b)+64)=8466567
Fn9007(m,2,b- -64)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+52)=8578816
*_i32(a,uint32(b)+48)=8466143
Fn9007(m,2,b+48)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+36)=8578816
*_i32(a,uint32(b)+32)=8466500
Fn9007(m,2,b+32)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+20)=8578816
*_i32(a,uint32(b)+16)=8466704
Fn9007(m,2,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+4)=8699616
*_i32(a,uint32(b))=8466808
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
Fn11006(m,l0)
a=m.M
t=m.ExcPending
if t==0{m.G0=b+160
return
}
a:return
b: *_i32(a,uint32(b)+116)=9396407
*_i32(a,uint32(b)+112)=8741133
Fn9007(m,2,b+112)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=8740961
goto c
}
func Fn4954(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,b,p,q,r,f,s,t,u,d,e,v,w,x int32
var y,z,A,B,c,g,C,D,E,F,G,h,H,I,J,K int32
var i,L,N,O,P,j,Q,R,S,T,k,U,V,W,X,Y int32
var Z int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
b=o-48
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+36)=r
*_i32(a,uint32(b)+32)=b+44
if q==8{goto e
}
f=0
f:s=Fn11539(m,p,f,9242667,b+32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+44)
d= *_i32(a,uint32(u))
e= *_i32(a,uint32(d-8))
if e==0{goto g
}
y= *_i32(a,uint32(e)+8)
if uint32(y)<=1{goto h
}
c= *_i32(a,uint32(e))
g= *_i32(a,uint32(c))
C= *_i32(a,uint32(g)+4)
D= *_i32(a,uint32(C)+52)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,g,b+43)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==1{goto i
}
Z=int32(*_u8(a,uint32(b)+43))
if Z==1{goto j
}
*_i32(a,uint32(l1)+8)=1
b:m.G0=b+48
return
d:base.Wasm_trap_unreachable()
for{}
e:f=l0+16
goto f
a:return
g:v= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9048228,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:z= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+16)=A
Fn13876(m,0,9022407,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
i:G=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
if G&1==0{goto c
}
h= *_i32(a,uint32(c))
H= *_i32(a,uint32(h)+4)
I= *_i32(a,uint32(H)+108)
J=m.T0[I].(func(*base.Module,int32)int32)(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto c
}
i= *_i32(a,uint32(c))
L= *_i32(a,uint32(i)+4)
N= *_i32(a,uint32(L)+116)
O=m.T0[N].(func(*base.Module,int32)int32)(m,i)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j= *_i32(a,uint32(c))
Q= *_i32(a,uint32(j)+4)
R= *_i32(a,uint32(Q)+108)
S=m.T0[R].(func(*base.Module,int32)int32)(m,j)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
k= *_i32(a,uint32(c))
U= *_i32(a,uint32(k)+4)
V= *_i32(a,uint32(U)+112)
W=m.T0[V].(func(*base.Module,int32)int32)(m,k)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn5089(m,O,S,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto b
j: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn4971(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,c,b,q,r,i,s,j,t,u,v,f,g,w,x int32
var y,z,A,B,C,D,k,E,F,G,l,H,I,h,J,d int32
var e,K,n,L int32
o=m.G0
p=m.G4
if o-p<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
i=0
*_i32(a,uint32(b)+60)=i
s= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(b)+52)=s
*_i32(a,uint32(b)+48)=c+ -4
if r==8{goto d
}
j=i
e:t=Fn11539(m,q,j,9242667,c+-16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+60)
f= *_i32(a,uint32(v))
g= *_i32(a,uint32(f-8))
if g==0{goto f
}
z= *_i32(a,uint32(g)+8)
if uint32(z)<=1{goto g
}
D= *_i32(a,uint32(g))
k= *_i32(a,uint32(D))
if k==0{goto h
}
l= *_i32(a,uint32(k))
H= *_i32(a,uint32(l)+864)
I= *_i32(a,uint32(H)+108)
h=m.T0[I].(func(*base.Module,int32)int32)(m,l)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if h==0{goto b
}
d=Fn37997(m,h)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
n=e+20
if d!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
L=0
*_u8(a,uint32(d+n))=uint8(L)
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:j=l0+16
goto e
a:return
f:w= *_i32(a,uint32(f)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b))=x
Fn13876(m,0,9048228,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
g:A= *_i32(a,uint32(f)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+16)=B
Fn13876(m,0,9022407,c+-48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
h:E= *_i32(a,uint32(f)+16)
F= *_i32(a,uint32(E)+4)
*_i32(a,uint32(b)+32)=F
Fn13876(m,0,9022407,c+-32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:base.MemoryCopy(m,n,h,d)
goto j
}
func Fn5155(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,H,b,p,I,q,J,r,g,K,L,s,t,N,u int32
var v,w,x,O,c,f,P,h,i,Q,j,k,l,y,z,A int32
var n,B,o,R,S,T,U,V,C,W,d,X,Y,Z,aa,D int32
var ab,E int32
var e int64
F=m.G0
G=m.G4
if F-G<65536{goto h
}
H=m.G0
b=H-48
m.G0=b
p=1
I= *_i32(a,uint32(l0)+28)
if I!=p{goto i
}
g=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto j
}
s=1
t=Fn11520(m,g,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if t!=0{c=t
goto d
}
u=s
v=g
w=9
x=4
k:Fn11503(m,w,u,0,x,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=b+48
return
h:base.Wasm_trap_unreachable()
for{}
d:f= *(*int32)(unsafe.Add(a,_consts[25]))
if f==0{goto c
}
P=int32(*_u8(a,uint32(f)))
if P==0{goto c
}
h=Fn37997(m,f)
a=m.M
i= *(*int32)(unsafe.Add(a,_consts[26]))
if i==0{goto e
}
Q=Fn37997(m,i)
a=m.M
if uint32(Q)<uint32(h){goto e
}
j=0
if h==j{o=j
goto f
}
k=i
l=f
y=h
l:z=int32(*_u8(a,uint32(k)))
A=int32(*_u8(a,uint32(l)))
if z==A{goto m
}
o=z-A
f:if o==0{goto c
}
e:Fn13870(m,2,8874591,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:q=1
Fn11502(m,q,q)
a=m.M
J=m.ExcPending
if J==0{r=0
u=r
v=0
w=p
x=r
goto k
}
a:return
j:L= *_i32(a,uint32(g))
c=L
goto d
c:S=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if S!=0{goto g
}
T=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if T&1!=0{goto g
}
*_i32(a,uint32(l1)+8)=2
goto b
m:n=1
B=y-n
if B!=0{k=k+n
l=l+n
y=B
goto l
}
o=j
goto f
g:U= *(*int32)(unsafe.Add(a,_consts[29]))
if U==0{goto n
}
V= *(*int32)(unsafe.Add(a,_consts[30]))
C=m.T0[V].(func(*base.Module,int32)int32)(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if C==0{goto o
}
d=b+8
e=0
*_i64(a,uint32(d)+32)=e
*_i64(a,uint32(d)+24)=e
*_i64(a,uint32(d)+16)=e
*_i64(a,uint32(d)+8)=e
*_i64(a,uint32(d))=e
X=int32(*_u8(a,uint32(c)+4))
if X&64==0{goto p
}
q: *_i32(a,uint32(d)+20)=c
*_i32(a,uint32(b)+32)=C
Z=Fn5177(m,b+8,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto r
}
D=2
s:Fn13768(m,b+8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
E=D
t: *_i32(a,uint32(l1)+8)=E
goto b
n: *_i32(a,uint32(l1)+8)=2
goto b
o:E=2
goto t
p:Y= *_i32(a,uint32(c))
*_i32(a,uint32(c))=Y+1
goto q
r:D=3
goto s
}
func Fn5924(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,t,b,u,g,v,c,w,h,x,y,d,z,i,A,B int32
var j,k,l,n,o,p,C,D,E,e,q,F int32
var G,H,r,s int64
f=0
t=m.G0
b=t-48
m.G0=b
u= *_i32(a,uint32(l0)+28)
if u!=2{goto d
}
c=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==4{goto e
}
h=1
x=Fn11526(m,c,b+40,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{j=c
k=h
goto f
}
g:d=l0- -64
z=int32(*_u8(a,uint32(l0)+72))
if z==4{goto h
}
i=2
A=Fn11526(m,d,b+32,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto c
}
j=d
k=i
f:l=j
n=k
o=9
i:p=0
Fn11503(m,o,n,p,p,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+48
return
c:r= *_i64(a,uint32(b)+40)
if 2147483648<=uint64(r){goto j
}
s= *_i64(a,uint32(b)+32)
if 2147483648<=uint64(s){goto k
}
e=m.Gophper.Process_id(m,int32(4),base.I32_wrap_i64(r),base.I32_wrap_i64(s))
a=m.M
if 0<=e{goto l
}
*(*int32)(unsafe.Add(a,_consts[13]))=0-e
q= -1
m:if q>>31<0{goto n
}
*_i32(a,uint32(l1)+8)=3
goto b
d:g=2
Fn11502(m,g,g)
a=m.M
v=m.ExcPending
if v==0{l=f
n=f
o=1
goto i
}
a:return
e:G= *_i64(a,uint32(c))
*_i64(a,uint32(b)+40)=G
goto g
h:H= *_i64(a,uint32(d))
*_i64(a,uint32(b)+32)=H
goto c
j: *_i64(a,uint32(b)+8)=2147483647
*_i32(a,uint32(b))=0
Fn11511(m,1,9012386,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
k: *_i64(a,uint32(b)+24)=2147483647
*_i32(a,uint32(b)+16)=0
Fn11511(m,2,9012386,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
l:q=e
goto m
n: *_i32(a,uint32(l1)+8)=2
F= *(*int32)(unsafe.Add(a,_consts[13]))
*(*int32)(unsafe.Add(a,_consts[31]))=F
goto b
}
func Fn6246(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,f,b,o,p,q,g,r,s,h,t,u,d,v,w,x int32
var y,z,A,i,j,B,C,c,D,E,k,F,e,G,l,H int32
_=w
n=m.G0
f=16
b=n-f
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=b+12
if p==8{goto d
}
g=0
e:r=Fn11539(m,o,g,9242667,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto c
}
h= *_i32(a,uint32(b)+12)
t=int32(*_u8(a,uint32(h)+8))
if t==8{goto f
}
g:v= *(*int32)(unsafe.Add(a,_consts[33]))
w=Fn11970(m,v,8421528,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
h:i=int32(*_u16(a,uint32(d)+148))
if i&1!=0{goto i
}
if i==0{goto j
}
k:c= *_i32(a,uint32(l0)+16)
D=int32(*_u8(a,uint32(l0)+24))
if D!=10{goto l
}
e= *_i32(a,uint32(c)+8)
G= *_i32(a,uint32(c)+12)
l= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=G
*_i32(a,uint32(l1))=e
if l&65280==0{goto b
}
H= *_i32(a,uint32(e))
*_i32(a,uint32(e))=H+1
goto b
d:g=l0+f
goto e
a:return
m:y=Fn6590(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if 0<=y{goto h
}
Fn6055(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
f:u= *_i32(a,uint32(h))
d= *_i32(a,uint32(u-8))
if d!=0{goto m
}
goto g
i:j=0
Fn10898(m,j,1,9601415,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j:C=2
*_u16(a,uint32(d)+148)=uint16(C)
goto k
l:E= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=k
*_i32(a,uint32(l1)+4)=E
*_i32(a,uint32(l1))=c
if k&65280==0{goto b
}
F= *_i32(a,uint32(c))
*_i32(a,uint32(c))=F+1
goto b
}
func Fn6380(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var q,a,r,f,s,t,g,c,h,i,j,k,d,l,n,o int32
var p,u,v,w,x,y,e int32
q=m.G0
a=q-80
m.G0=a
r= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+52)))=a+56
*(*int32)(unsafe.Add(b,uint32(a+48)))=a+68
*(*int32)(unsafe.Add(b,uint32(a)+44))=a+60
*(*int32)(unsafe.Add(b,uint32(a)+40))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+36))=a- -64
*(*int32)(unsafe.Add(b,uint32(a)+32))=a+76
f= -1
s=Fn11538(m,r,8543686,a+32)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{e=f
goto c
}
g= *(*int32)(unsafe.Add(b,uint32(a)+72))
c= *(*int32)(unsafe.Add(b,uint32(a)+60))
if 1<uint32(c){goto e
}
if c!=1{goto b
}
h=43
i=45
f:j=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if base.B2i32(h!=j)&base.B2i32(i!=j)!=0{goto b
}
k= *(*int32)(unsafe.Add(b,uint32(a)+68))
d= *(*int32)(unsafe.Add(b,uint32(a)+56))
if 1<uint32(d){goto g
}
if d!=1{goto b
}
l=45
n=43
h:o=int32(*(*uint8)(unsafe.Add(b,uint32(k))))
if n==o{goto d
}
if o==l{goto d
}
b:p=0
Fn10898(m,p,2,9580834,p)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
e=f
c:m.G0=a+80
return e
a:return 0
d: *(*int32)(unsafe.Add(b,uint32(a+16)))=k
*(*int32)(unsafe.Add(b,uint32(a+20)))=d
v= *(*int32)(unsafe.Add(b,uint32(a)+76))
*(*int32)(unsafe.Add(b,uint32(a)))=v
w= *(*int32)(unsafe.Add(b,uint32(a)+64))
*(*int32)(unsafe.Add(b,uint32(a)+4))=w
*(*int32)(unsafe.Add(b,uint32(a)+8))=g
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
x=Fn6514(m,l1,l5,l3,l2,8543748,a)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l4)))=x
e=0
goto c
e:h=91
i=40
goto f
g:l=40
n=91
goto h
}
func Fn6977(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,b,k,l,n,e,o,p,q,r,s,t,g,u,c,h int32
var v,w,x,y,z,A,B,C,D,E,F,d,G,f,H,i int32
var I,J,K,L,N int32
var O,P int64
_,_,_=w,C,L
j=m.G0
b=j-32
m.G0=b
k= *_i32(a,uint32(l2)+uint32(_consts[34]))
if k==36{goto c
}
d: *_i64(a,uint32(l2)+uint32(_consts[36]))=0
e: *_i32(a,uint32(b)+24)=2
f:g=16
O= *_i64(a,uint32(l2)+uint32(_consts[36]))
u=m.G0
c=u-g
m.G0=c
h=Fn13254(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=h
w=Fn13301(m,h,b+g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn13254(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=y
Fn11550(m,c,8826332,6,O)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b))
C=Fn13301(m,B,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
m.G0=c+16
E= *_i32(a,uint32(l2))
F=int32(*_u16(a,uint32(E)+148))
if F!=1{goto g
}
K= *_i32(a,uint32(l2)+uint32(_consts[37]))
L=Fn13301(m,K,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b+32
return
h:q= *_i32(a,uint32(l2))
r= *_i32(a,uint32(l2)+uint32(_consts[36]))
Fn6502(m,q,e,r,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn11415(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto f
c:l= *_i32(a,uint32(l2)+uint32(_consts[35]))
n= *_i32(a,uint32(l2)+uint32(_consts[36]))
e=Fn6495(m,l,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if e!=0{goto h
}
p= *_i32(a,uint32(l2)+uint32(_consts[34]))
if p==36{goto e
}
goto d
a:return
g:d= *_i32(a,uint32(b))
G=int32(*_u8(a,uint32(b)+8))
if G!=10{goto i
}
f= *_i32(a,uint32(d)+8)
H= *_i32(a,uint32(d)+12)
i= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l1)+8)=i
*_i32(a,uint32(l1)+4)=H
*_i32(a,uint32(l1))=f
if i&65280!=0{goto j
}
k:Fn13803(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
i:P= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=d
goto b
j:I= *_i32(a,uint32(f))
*_i32(a,uint32(f))=I+1
goto k
}
func Fn7052(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C int32
var e,D,c,E,d,F,f,g,G,h,i,H,j int64
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
n=Fn11538(m,l,8805266,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto c
}
p=Fn13254(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=p
e= *_i64(a,uint32(b)+8)
if e&64!=0{goto e
}
c=e
f:if c&32!=0{goto g
}
d=c
h:if d&512!=0{goto i
}
f=d
j:g=f&7-1
if 3<uint64(g){goto b
}
switch base.I32_wrap_i64(g)-1{case 0:goto k
case 1:goto b
case 2:goto l
default:}
Fn11572(m,l1,9114399,6)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:G= *_i64(a,uint32(b)+8)
h=G&7168
if h!=4096{goto m
}
Fn11572(m,l1,9516104,12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d:i= *_i64(a,uint32(b)+8)
if i&16!=0{goto n
}
j=i
o:if j&65664==0{goto c
}
Fn11572(m,l1,8407486,8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:m.G0=b+16
return
a:return
e:Fn11572(m,l1,8524011,8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
D= *_i64(a,uint32(b)+8)
c=D
goto f
g:Fn11572(m,l1,8803499,5)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
E= *_i64(a,uint32(b)+8)
d=E
goto h
i:Fn11572(m,l1,8800949,7)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
F= *_i64(a,uint32(b)+8)
f=F
goto j
k:Fn11572(m,l1,9037322,9)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
l:Fn11572(m,l1,8891405,7)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
m:if h!=2048{goto d
}
Fn11572(m,l1,9516117,14)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
n:z= *(*int32)(unsafe.Add(a,_consts[38]))
A= *_i32(a,uint32(z)+84)
Fn11570(m,l1,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
H= *_i64(a,uint32(b)+8)
j=H
goto o
}
func Fn7209(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,b,r,c,e,s,t,f,u,v,w,x,y,g int32
var z,A,d,B,C,D,E,F,G,H,h,i,I,J,j,k int32
var K,l,L,N,n,O,P,Q,R,S,T int32
_,_,_=x,F,S
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
b=q-32
m.G0=b
r= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(r-16))
if c==0{goto d
}
v=Fn11547(m,l1,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto b
}
x=28089396
y= *(*int32)(unsafe.Add(a,_consts[41]))
*(*int32)(unsafe.Add(a,_consts[41]))=c
g= *_i32(a,uint32(l1))
z= *_i32(a,uint32(g)+20)
A= *_i32(a,uint32(z)+64)
d=m.T0[A].(func(*base.Module,int32)int32)(m,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[41]))=y
if d!=0{goto e
}
P= *_i32(a,uint32(l0)+28)
if P==0{goto b
}
Q= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b))=Q
R= *(*int32)(unsafe.Add(a,_consts[40]))
S=Fn11991(m,R,0,8536616,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
d:e= *(*int32)(unsafe.Add(a,_consts[39]))
if e!=0{goto f
}
g:f=0
Fn13876(m,f,8521472,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f:s= *_i32(a,uint32(e)+16)
t= *(*int32)(unsafe.Add(a,_consts[40]))
if s==t{goto b
}
goto g
a:return
e:C=int32(*_u8(a,uint32(d)+4))
if C&1==0{goto h
}
h= *_i32(a,uint32(l0)+28)
if h!=0{goto i
}
i=0
j:I=int32(*_u8(a,uint32(l0)+27))
if I&8!=0{goto k
}
j=0
l:k= *_i32(a,uint32(l1))
K= *_i32(a,uint32(k)+16)
l=0
Fn12023(m,d,k,K,l,h,i,j,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[39]))
if N==0{goto b
}
n= *_i32(a,uint32(l1))
O= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=O|256
goto b
h:D= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+16)=D
E= *(*int32)(unsafe.Add(a,_consts[40]))
F=Fn11991(m,E,0,9201513,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn13803(m,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
i:i=l0+48
goto j
k:J= *_i32(a,uint32(l0)+44)
j=J
goto l
}
func Fn7220(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,R,b,s,S,T,t,U,u,V,v,W,w,j,X,x int32
var d,Y,y,Z,k,l,z,A,B,e,C,f,D,aa,n,ab int32
var ac,E,F,G,H,ad,ae,I,af,ag,J,ah,K,ai,L,N int32
var g,aj,O,o,p,ak,h,c,al,am,P,an,q,ao,Q,ap int32
var i,aq,ar int64
_=ae
r=0
R= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(R-16))
if b==r{goto i
}
u=1
V= *_i32(a,uint32(l0)+28)
if V!=u{goto j
}
j=l0+48
X=int32(*_u8(a,uint32(l0)+56))
if X!=8{goto e
}
x= *_i32(a,uint32(j))
d= *_i32(a,uint32(x)+16)
if b!=d{goto k
}
n=x
l:ab= *_i32(a,uint32(n)+12)
if ab<0{goto m
}
*_i32(a,uint32(l1)+8)=1
return
a:return
i:s= *(*int32)(unsafe.Add(a,_consts[39]))
if s!=0{goto n
}
o:t=0
Fn13876(m,t,8521472,t)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
return
n:S= *_i32(a,uint32(s)+16)
T= *(*int32)(unsafe.Add(a,_consts[40]))
if S==T{goto a
}
goto o
b:return
m:ae=28089768
i=int64(*_u32(a,uint32(n)+8))
I=0
af=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if af&4!=0{goto p
}
K= *(*int32)(unsafe.Add(a,_consts[43]))
ai= *(*int32)(unsafe.Add(a,_consts[44]))
L= *_i32(a,uint32(K+(ai|base.I32_wrap_i64(i))<<2))
if L== -1{o=I
goto c
}
N=L
q:g=N+K
ar= *_i64(a,uint32(g)+16)
if ar!=i{goto f
}
aj= *_i32(a,uint32(g)+24)
if aj!=0{goto f
}
p=g
g:ak= *_i32(a,uint32(p))
h=ak+24
c= *_i32(a,uint32(h))
al=int32(*_u8(a,uint32(h)+8))
if al!=10{goto r
}
q= *_i32(a,uint32(c)+8)
ao= *_i32(a,uint32(c)+12)
Q= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=Q
*_i32(a,uint32(l1)+4)=ao
*_i32(a,uint32(l1))=q
if Q&65280==0{goto a
}
ap= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ap+1
goto a
h:Fn11503(m,G,H,E,0,F)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
return
j:v=1
Fn11502(m,v,v)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
w=0
E=w
F=r
G=u
H=w
goto h
e:ac= *_i32(a,uint32(b)+4)
E=ac+20
F=j
G=3
H=1
goto h
k:Y=int32(*_u8(a,uint32(b)+16))
if Y&1!=0{goto s
}
B=d
t:e= *_i32(a,uint32(B)+8)
C=base.B2i32(e==b)
if e==b{f=C
goto d
}
if e!=0{B=e
goto t
}
f=C
d:D=f
u:if D==0{goto e
}
aa= *_i32(a,uint32(j))
n=aa
goto l
s:y= *_i32(a,uint32(d)+312)
if y==0{goto v
}
Z= *_i32(a,uint32(d)+328)
k=Z
l=y-1
w:z= *_i32(a,uint32(k))
A=base.B2i32(z==b)
if z==b{f=A
goto d
}
if l!=0{k=k+4
l=l-1
goto w
}
f=A
goto d
v:D=0
goto u
c:p=o
goto g
p:aq=int64(*(*uint32)(unsafe.Add(a,_consts[45])))
if uint64(i)<uint64(aq){goto x
}
y:p=0
goto g
x:ag= *(*int32)(unsafe.Add(a,_consts[43]))
J=ag+base.I32_wrap_i64(i)<<4
ah=int32(*_u8(a,uint32(J)+8))
if ah!=0{o=J
goto c
}
goto y
z:o=I
goto c
f:O= *_i32(a,uint32(g)+12)
if O!= -1{N=O
goto q
}
goto z
r:am= *_i32(a,uint32(h)+4)
P= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l1)+8)=P
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=c
if P&65280==0{goto a
}
an= *_i32(a,uint32(c))
*_i32(a,uint32(c))=an+1
return
}
func Fn7223(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,c,h,v,w,i,x,y,z,A,B,d int32
var j,k,C,l,D,E,e,F,G,n,H,I,J,g,o,f int32
var K,L,p,N,O,P,Q,R,q,S int32
_,_=I,Q
r=m.G0
b=r-16
m.G0=b
s= *_i32(a,uint32(l0)+28)
if s!=0{goto c
}
u= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(u-16))
if c==0{goto d
}
y= *_i32(a,uint32(c)+316)
if y==0{goto e
}
z=Fn13254(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=z
B= *_i32(a,uint32(c)+316)
if B==0{goto b
}
d=0
j=0
f:k=6
C= *_i32(a,uint32(c)+332)
l=C+d
D= *_i32(a,uint32(l))
E= *_i32(a,uint32(l+4))
e=Fn12039(m,D,E,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(e)+16)
if G&268435456!=0{goto g
}
n=27996664
h:H= *_i32(a,uint32(n))
I=Fn11547(m,b,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g= *_i32(a,uint32(b))
*_i32(a,uint32(g-8))=0
*_i32(a,uint32(g-16))=e
*_i32(a,uint32(g-12))=e
o= *_i32(a,uint32(b))
f= *_i32(a,uint32(e)+4)
*_i32(a,uint32(o)+32)=f
K=int32(*_u8(a,uint32(f)+4))
if K&64!=0{goto i
}
L= *_i32(a,uint32(f))
*_i32(a,uint32(f))=L+1
p=262
j: *_i32(a,uint32(o)+40)=p
N= *_i32(a,uint32(l1))
O= *_i32(a,uint32(c)+332)
P= *_i32(a,uint32(O+d))
Q=Fn13286(m,N,P,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
q=j+1
S= *_i32(a,uint32(c)+316)
if uint32(q)<uint32(S){d=d+8
j=q
goto f
}
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto b
}
a:return
d:h= *(*int32)(unsafe.Add(a,_consts[39]))
if h!=0{goto k
}
l:i=0
Fn13876(m,i,8521472,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
k:v= *_i32(a,uint32(h)+16)
w= *(*int32)(unsafe.Add(a,_consts[40]))
if v==w{goto b
}
goto l
e: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
g:n=27996660
goto h
i:p=k
goto j
}
func Fn7256(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,n,o,p,q,i,r,s,t,u,v,w,x,y,z int32
var A,j,B,C,e,D,k,f,c,l,E,g,F,G,H,I int32
var J,h int32
_,_,_,_=p,u,z,I
d=m.G0
b=d+ -64
m.G0=b
if l0==0{goto f
}
i= *_i32(a,uint32(l0)+4)
if i&16!=0{goto g
}
if i&512!=0{goto h
}
j=0
B= *_i32(a,uint32(l3)+20)
C= *_i32(a,uint32(B)+24)
if C==5307{h=j
goto c
}
e= *_i32(a,uint32(l3)+16)
D=int32(*_u8(a,uint32(e)))
k= *(*int32)(unsafe.Add(a,_consts[46]))
if base.B2i32(D==1)&base.B2i32(k!=e)!=0{g=0
goto d
}
f=e
e:c= *_i32(a,uint32(f)+8)
l=base.B2i32(c==0)
if c==0{g=l
goto d
}
E=int32(*_u8(a,uint32(c)))
if E!=1{f=c
goto e
}
if c==k{f=c
goto e
}
g=l
d:if g!=0{h=j
goto c
}
F= *_i32(a,uint32(l3)+16)
G= *_i32(a,uint32(F)+4)
*_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+20)=G
H= *(*int32)(unsafe.Add(a,_consts[40]))
I=Fn11991(m,H,0,9201341,d+-48)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
a:h= -1
c:m.G0=b- -64
return h
f:n= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b))=l4
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b)+8)=l1
o= *(*int32)(unsafe.Add(a,_consts[40]))
p=Fn11991(m,o,0,9200294,b)
a=m.M
q=m.ExcPending
if q==0{goto a
}
b:return 0
g:r= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b)+48)=l4
*_i32(a,uint32(b)+52)=s
*_i32(a,uint32(b)+56)=l1
t= *(*int32)(unsafe.Add(a,_consts[40]))
u=Fn11991(m,t,0,9200202,d+-16)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
h:w= *_i32(a,uint32(l0)+20)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b)+32)=l4
*_i32(a,uint32(b)+36)=x
*_i32(a,uint32(b)+40)=l1
y= *(*int32)(unsafe.Add(a,_consts[40]))
z=Fn11991(m,y,0,9199896,d+-32)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto a
goto a
}
func Fn7354(m*base.Module)int32{a:=m.M
var q,c,r,s,t,j,u,v,w,k,x,y,z,A,h,i int32
var B,b,d,C,D,E,g,F,G,e,H,l,n,o,p,I int32
var J,K,f int32
q=m.G0
c=q-16
m.G0=c
*_i64(a,uint32(c)+8)=0
r=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if r!=10{goto c
}
s= *(*int32)(unsafe.Add(a,_consts[49]))
t=int32(*_u8(a,uint32(s)+16))
if t!=7{goto c
}
j=Fn9457(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c)+4)=j
v=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
if v==1{goto e
}
f:k=8
x= *(*int32)(unsafe.Add(a,_consts[49]))
Fn9452(m,c+k,x+k,c+4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(c)+4)
Fn9459(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h= *_i32(a,uint32(c)+8)
if h==0{goto c
}
i=0
B= *_i32(a,uint32(h)+16)
*_u8(a,uint32(h+B)+20)=uint8(i)
b= *_i32(a,uint32(c)+8)
if b==i{f=i
goto b
}
d= *_i32(a,uint32(b)+16)
C= *_i32(a,uint32(c)+12)
if uint32(C)<=uint32(d){goto g
}
D=int32(*_u8(a,uint32(b)+4))
if D&64!=0{goto d
}
E= *_i32(a,uint32(b))
if E!=1{goto d
}
g=Fn11467(m,b,1,d,24)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=d
G= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=G& -513
f=g
b:m.G0=c+16
return f
c:K= *(*int32)(unsafe.Add(a,_consts[48]))
f=K
goto b
a:return 0
e:w=1
*_u8(a,uint32(j)+60)=uint8(w)
goto f
g:f=b
goto b
d:e=Fn11462(m,(d+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
l= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(l){goto h
}
n=l
i:o=n+1
if o!=0{goto j
}
k:I=int32(*_u8(a,uint32(b)+4))
if I&64!=0{f=e
goto b
}
J= *_i32(a,uint32(b))
*_i32(a,uint32(b))=J-1
f=e
goto b
h:n=d
goto i
j:p=20
base.MemoryCopy(m,e+p,b+p,o)
goto k
}
func Fn7404(m*base.Module){a:=m.M
var r,b,e,s,c,t,u,v,d,w,g,x,h,y,z,A int32
var B,i,C,D,E,f,F,G,j,H,k,I,J,K,L,l int32
var N,n,O,P,Q int32
var o,p,q,R,S,T,U,V,W int64
_,_,_,_=t,I,K,O
r=m.G0
b=r-1168
m.G0=b
e=b- -64
s=m.G0
c=s-16
m.G0=c
if e!=0{goto b
}
c:m.G0=c+16
R= *(*int64)(unsafe.Add(a,_consts[51]))
*_i64(a,uint32(b)+80)=R
v=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
*_u8(a,uint32(b)+88)=uint8(v)
S= *_i64(a,uint32(b)+64)
T= *(*int64)(unsafe.Add(a,_consts[53]))
*_i64(a,uint32(b)+56)=S+T*60
d=b+608
U= *_i64(a,uint32(b+56))
w=Fn37813(m,U,d)
a=m.M
if w<0{goto d
}
*_i32(a,uint32(d)+40)=26783640
*_i64(a,uint32(d)+32)=0
g=d
e:if g==0{goto f
}
h=b+80|9
y= *_i32(a,uint32(b)+616)
*_i32(a,uint32(b+32))=y
V= *_i64(a,uint32(b)+608)
*_i64(a,uint32(b+36))=base.I64_rotl(V,int64(32))
z= *_i32(a,uint32(b)+620)
*_i32(a,uint32(b)+20)=z
A= *_i32(a,uint32(b)+628)
*_i32(a,uint32(b)+28)=A+1900
B= *_i32(a,uint32(b)+632)
i=2
C= *_i32(a,uint32(B<<(uint(i)%32))+uint32(_consts[54]))
*_i32(a,uint32(b)+16)=C
D= *_i32(a,uint32(b)+624)
E= *_i32(a,uint32(D<<(uint(i)%32))+uint32(_consts[55]))
*_i32(a,uint32(b)+24)=E
f=Fn11086(m,b+656,512,9190636,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if f!=0{goto g
}
h:G=0
*_u8(a,uint32(h+f))=uint8(G)
i:j=b+80
H=Fn37997(m,j)
a=m.M
k=1
I=Fn11072(m,j,H,k,k)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
W= *(*int64)(unsafe.Add(a,_consts[53]))
*_i64(a,uint32(b))=W*60
K=Fn11088(m,b+80,513,9010722,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
l=b+80
N=Fn37997(m,l)
a=m.M
n=1
O=Fn11072(m,l,N,n,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn7405(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
m.G0=b+1168
return
b: *_i64(a,uint32(c)+8)=0
t=Fn37745(m,0,1000,c+8)
a=m.M
o= *_i64(a,uint32(c)+8)
p=1000000000
q=base.I64_div_u_s(o,p)
*_i64(a,uint32(e))=q
u=base.I32_div_u_s(base.I32_wrap_i64(o-q*p),int32(1000))
*_i64(a,uint32(e)+8)=base.I64_extend_i32_u(u)
goto c
d: *(*int32)(unsafe.Add(a,_consts[13]))=61
g=0
goto e
f:x=0
*_u8(a,uint32(b)+89)=uint8(x)
goto i
a:return
g:base.MemoryCopy(m,h,b+656,f)
goto h
}
func Fn7429(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var x,b,c,y,i,j,z,A,g,B,e,C,k,D,E,l int32
var F,n,G,o,p,q,r,s,H,I,J,K,L,t,N,f int32
var O,P,u,Q,R,v,S,T,d int32
var h,w,U int64
_=U
x=m.G0
b=x-160
m.G0=b
base.MemoryFill(m,b+16,int32(0),int32(144))
c= *_i32(a,uint32(l0))
Fn7430(m,c,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i= -1
j= *_i32(a,uint32(c)+20)
if j<0{d=i
goto b
}
z=Fn14066(m,j,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{d=i
goto b
}
h= *_i64(a,uint32(b)+64)
g=base.I32_wrap_i64(h)
*_i32(a,uint32(c)+12)=g
if h==0{goto d
}
e=Fn11462(m,(g+28)&-8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i64(a,uint32(e))=94489280513
*_i32(a,uint32(e)+16)=g
w=0
*_i64(a,uint32(e)+8)=w
*_i32(a,uint32(l2))=e
k=0
D= *_i32(a,uint32(c)+20)
U=Fn14067(m,D,w,k)
a=m.M
E= *_i32(a,uint32(c)+20)
l= *_i32(a,uint32(l2))
F= *_i32(a,uint32(l)+16)
n=Fn14034(m,E,l+20,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if base.I64_extend_i32_s(n)!=h{goto e
}
v= *_i32(a,uint32(l2))
S= *_i32(a,uint32(v)+16)
T=0
*_u8(a,uint32(v+S)+20)=uint8(T)
d=k
b:m.G0=b+160
return d
a:return 0
d:B= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(l2))=B
d=0
goto b
e:if n== -1{goto f
}
t=0
Fn10898(m,t,2,9028015,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g:f= *_i32(a,uint32(l2))
O=int32(*_u8(a,uint32(f)+4))
if O&64!=0{goto c
}
P= *_i32(a,uint32(f))
u=P-1
*_i32(a,uint32(f))=u
if u!=0{goto c
}
Fn11415(m,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c:R= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(l2))=R
d= -1
goto b
f:o= *(*int32)(unsafe.Add(a,_consts[13]))
p= *(*int32)(unsafe.Add(a,_consts[56]))
if p==0{goto h
}
r=p
i:if uint32(o)<=76{goto j
}
s=0
k:H=int32(*_u16(a,uint32(s<<1)+uint32(_consts[57])))
I= *_i32(a,uint32(r)+20)
J=Fn37851(m,H+26781896,I)
a=m.M
*_i32(a,uint32(b))=J
K= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(b)+4)=K
Fn10898(m,0,2,9536518,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto g
h:q=28255024
*(*int32)(unsafe.Add(a,_consts[56]))=q
r=q
goto i
j:s=o
goto k
}
func Fn7732(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,b,h,i,j,k,l,n,o,p,q,r,s,e,f int32
var t,g,u,v,w,x,y,z,A,B,C int32
_,_,_=l,p,r
d=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+44)=d
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(b)+36)=d
h= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(b)+32)=h
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -20
*_i32(a,uint32(c+-44))=c+ -24
*_i32(a,uint32(c+-40))=c+ -28
*_i32(a,uint32(c+-36))=c+ -32
*_i32(a,uint32(b))=c+ -4
*_i32(a,uint32(b)+4)=c+ -12
*_i32(a,uint32(b)+8)=c+ -8
*_i32(a,uint32(b)+12)=c+ -16
j=Fn11538(m,i,9237457,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto b
}
c:m.G0=b- -64
return
d:v= *_i32(a,uint32(f)+68)
*(*int32)(unsafe.Add(a,_consts[61]))=v
w= *_i32(a,uint32(b)+60)
x= *_i32(a,uint32(b)+56)
y= *_i32(a,uint32(b)+44)
z= *_i32(a,uint32(b)+40)
A= *_i32(a,uint32(b)+36)
B= *_i32(a,uint32(b)+32)
Fn7727(m,w,x,y,z,A,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
b:l=27997736
n=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
o=1
*(*uint8)(unsafe.Add(a,_consts[58]))=uint8(o)
p=27997712
q= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=8654770
r=27997720
s= *(*int32)(unsafe.Add(a,_consts[60]))
e= *_i32(a,uint32(l0)+16)
*(*int32)(unsafe.Add(a,_consts[60]))=e
f= *_i32(a,uint32(e-8))
if f!=0{goto d
}
t= *(*int32)(unsafe.Add(a,_consts[62]))
g=0
Fn13876(m,g,8520821,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[60]))=s
*(*int32)(unsafe.Add(a,_consts[59]))=q
*(*uint8)(unsafe.Add(a,_consts[58]))=uint8(n)
*(*int32)(unsafe.Add(a,_consts[62]))=t
goto c
}
func Fn7975(m*base.Module,l0 int32,l1 int32){a:=m.M
var cJ,cK,cL,c,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX int32
var cY,cZ,c0,c1,ax,bd,b,ay,e,d,c2,c3,X,c4,c5,be int32
var bf,c6,Y,G,Z,az,bg,bh,c7,aA,aa,aB,aC,c8,bi,ab int32
var bj,aD,i,j,bk,bl,c9,da,bm,bn,db,dc,bo,bp,H,dd int32
var de,bq,I,ac,J,aE,ad,br,bs,df,aF,ae,aG,aH,dg,bt int32
var af,bu,aI,k,l,bv,dh,bw,bx,di,dj,by,dk,bz,bA,K int32
var dl,dm,bB,L,ag,N,aJ,ah,bC,bD,dn,aK,ai,aL,aM,do int32
var bE,aj,bF,aN,n,o,bG,dp,bH,bI,dq,dr,bJ,ds,bK,bL int32
var O,dt,du,bM,P,ak,Q,aO,al,bN,bO,dv,aP,am,aQ,aR int32
var dw,bP,an,bQ,aS,p,q,bR,dx,bS,bT,dy,dz,bU,dA,bV int32
var bW,aT,aU,bX,bY,aV,r,ao,s,dB,dC,dD,bZ,b0,b1,t int32
var aW,u,ap,dE,dF,dG,b2,b3,b4,v,aX,w,aq,dH,dI,dJ int32
var b5,b6,b7,x,aY,y,ar,dK,dL,dM,b8,b9,ca,z,aZ,A int32
var as,dN,dO,dP,cb,cc,cd,B,a0,C,at,dQ,dR,dS,ce,cf int32
var cg,R,ch,S,ci,dT,cj,a1,au,ck,g,h,dU,dV,f,a2 int32
var cl,D,av,a3,cm,cn,co,a4,cp,cq,cr,cs,T,U,ct,cu int32
var a5,a6,cv,dW,a7,cw,cx,cy,a8,cz,E,F,cA,dX,cB,cC int32
var dY,dZ,cD,d0,cE,cF,aw,a9,cG,ba,bb,cH,d1,bc,d2,d3 int32
var d4,V,W,d5,cI,d6 int32
var d7,d8 int64
_,_,_,_,_,_,_,_=dD,dG,dJ,dM,dP,dS,dT,d3
cJ=m.G0
cK=m.G4
if cJ-cK<65536{goto m
}
cL=m.G0
c=cL-112
m.G0=c
cM= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+12)=c+96
*_i32(a,uint32(c)+8)=c+100
*_i32(a,uint32(c)+4)=c+104
*_i32(a,uint32(c))=c+108
cN=Fn11538(m,cM,8549570,c)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN== -1{goto n
}
cR= *_i32(a,uint32(c)+96)
if cR!=16{goto o
}
cU= *_i32(a,uint32(c)+108)
cV= *_i32(a,uint32(c)+104)
cW=Fn37033(m,c+80,cU,cV)
a=m.M
if cW!=0{goto p
}
cZ= *_i32(a,uint32(c)+100)
c0= *(*int32)(unsafe.Add(a,_consts[63]))
m.T0[c0].(func(*base.Module,int32,int32,int32))(m,c- -64,c+80,cZ)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
ax=c+16
bd= -64
b=c-bd
ay=0
e=m.G0
d=e+bd
d7= *_i64(a,uint32(b))
d8=int64(*_u32(a,uint32(b+8)))
if d7|(d8^4294901760)!=0{goto q
}
c6=int32(*_u8(a,uint32(b+12)))
Y=c6
G=ay
Z=d
az=1
r:bg=10
bh=base.I32_div_u_s(Y,bg)
c7=Y-bh*bg|48
*_u8(a,uint32(G+(e+-4)))=uint8(c7)
aA=1
aa=G+aA
if 9<uint32(Y){Y=bh
G=aa
Z=Z+aA
az=az+aA
goto r
}
if 2147483646<uint32(G){H=d
goto d
}
if(Z+1)&3!=0{goto s
}
bj=aa
aD=d
t:if uint32(G)<3{H=aD
goto d
}
i=bj+d+56
j=aD
u:bk=3
bl=j+bk
c9=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(bl))=uint8(c9)
da=int32(*_u8(a,uint32(i+bk)))
*_u8(a,uint32(j))=uint8(da)
bm=1
bn=2
db=int32(*_u8(a,uint32(i+bn)))
*_u8(a,uint32(j+bm))=uint8(db)
dc=int32(*_u8(a,uint32(i+bm)))
*_u8(a,uint32(j+bn))=uint8(dc)
bo=4
bp=j+bo
if bl!=Z{i=i-bo
j=bp
goto u
}
H=bp
d:dd=46
*_u8(a,uint32(H))=uint8(dd)
de=int32(*_u8(a,uint32(b+13)))
bq=1
I=H+bq
ac=de
J=0
aE=bq
ad=I
v:br=10
bs=base.I32_div_u_s(ac,br)
df=ac-bs*br|48
*_u8(a,uint32(J+(e+-4)))=uint8(df)
aF=1
ae=J+aF
if 9<uint32(ac){ac=bs
J=ae
aE=aE+aF
ad=ad+aF
goto v
}
if 2147483646<uint32(J){K=I
goto e
}
if(ad-H)&3!=0{goto w
}
bu=ae
aI=I
x:if uint32(J)<3{K=aI
goto e
}
k=bu+d+56
l=aI
y:bv=3
dh=int32(*_u8(a,uint32(k+bv)))
*_u8(a,uint32(l))=uint8(dh)
bw=1
bx=2
di=int32(*_u8(a,uint32(k+bx)))
*_u8(a,uint32(l+bw))=uint8(di)
dj=int32(*_u8(a,uint32(k+bw)))
*_u8(a,uint32(l+bx))=uint8(dj)
by=l+bv
dk=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(by))=uint8(dk)
bz=4
bA=l+bz
if by!=ad{k=k-bz
l=bA
goto y
}
K=bA
e:dl=46
*_u8(a,uint32(K))=uint8(dl)
dm=int32(*_u8(a,uint32(b+14)))
bB=1
L=K+bB
ag=dm
N=0
aJ=bB
ah=L
z:bC=10
bD=base.I32_div_u_s(ag,bC)
dn=ag-bD*bC|48
*_u8(a,uint32(N+(e+-4)))=uint8(dn)
aK=1
ai=N+aK
if 9<uint32(ag){ag=bD
N=ai
aJ=aJ+aK
ah=ah+aK
goto z
}
if 2147483646<uint32(N){O=L
goto f
}
if(ah-K)&3!=0{goto A
}
bF=ai
aN=L
B:if uint32(N)<3{O=aN
goto f
}
n=bF+d+56
o=aN
C:bG=3
dp=int32(*_u8(a,uint32(n+bG)))
*_u8(a,uint32(o))=uint8(dp)
bH=1
bI=2
dq=int32(*_u8(a,uint32(n+bI)))
*_u8(a,uint32(o+bH))=uint8(dq)
dr=int32(*_u8(a,uint32(n+bH)))
*_u8(a,uint32(o+bI))=uint8(dr)
bJ=o+bG
ds=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(bJ))=uint8(ds)
bK=4
bL=o+bK
if bJ!=ah{n=n-bK
o=bL
goto C
}
O=bL
f:dt=46
*_u8(a,uint32(O))=uint8(dt)
du=int32(*_u8(a,uint32(b+15)))
bM=1
P=O+bM
ak=du
Q=0
aO=bM
al=P
D:bN=10
bO=base.I32_div_u_s(ak,bN)
dv=ak-bO*bN|48
*_u8(a,uint32(Q+(e+-4)))=uint8(dv)
aP=1
am=Q+aP
if 9<uint32(ak){ak=bO
Q=am
aO=aO+aP
al=al+aP
goto D
}
if 2147483646<uint32(Q){aT=P
goto g
}
if(al-O)&3!=0{goto E
}
bQ=am
aS=P
F:if uint32(Q)<3{aT=aS
goto g
}
p=bQ+d+56
q=aS
G:bR=3
dx=int32(*_u8(a,uint32(p+bR)))
*_u8(a,uint32(q))=uint8(dx)
bS=1
bT=2
dy=int32(*_u8(a,uint32(p+bT)))
*_u8(a,uint32(q+bS))=uint8(dy)
dz=int32(*_u8(a,uint32(p+bS)))
*_u8(a,uint32(q+bT))=uint8(dz)
bU=q+bR
dA=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(bU))=uint8(dA)
bV=4
bW=q+bV
if al!=bU{p=p-bV
q=bW
goto G
}
aT=bW
g:aU=aT-d
if uint32(aU)<46{goto H
}
bc=0
h:if bc==0{goto I
}
V=Fn37997(m,c+16)
a=m.M
W=Fn11462(m,(V+28)&-8)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i32(a,uint32(W)+16)=V
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
cI=W+20
if V!=0{goto J
}
K: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=W
d6=0
*_u8(a,uint32(V+cI))=uint8(d6)
b:m.G0=c+112
return
m:base.Wasm_trap_unreachable()
for{}
a:return
n:cP= *(*int32)(unsafe.Add(a,_consts[39]))
Fn7880(m,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto b
o:cS= *(*int32)(unsafe.Add(a,_consts[64]))
Fn11514(m,cS,2,8837896,0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto b
p:cX= *(*int32)(unsafe.Add(a,_consts[64]))
Fn11514(m,cX,1,8545462,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto b
i:if bb!=0{goto L
}
M:d1=0
*_u8(a,uint32(ax+cH))=uint8(d1)
bc=ax
goto h
H:bb=aU+1
cH=aU
goto i
j:dB=int32(*_u8(a,uint32(b+5)))
dC=int32(*_u8(a,uint32(b+4)))
if dB|dC!=0{goto N
}
if ao<0{goto O
}
b1=ao
P:t=s
aW=aV
u=r+1
ap=b1
Q:dE=int32(*_u8(a,uint32(b+7)))
dF=int32(*_u8(a,uint32(b+6)))
if dE|dF!=0{goto R
}
if ap<0{goto S
}
b4=ap
T:v=t
aX=aW
w=u+1
aq=b4
U:dH=int32(*_u8(a,uint32(b+9)))
dI=int32(*_u8(a,uint32(b+8)))
if dH|dI!=0{goto V
}
if aq<0{goto W
}
b7=aq
X:x=v
aY=aX
y=w+1
ar=b7
Y:dK=int32(*_u8(a,uint32(b+11)))
dL=int32(*_u8(a,uint32(b+10)))
if dK|dL!=0{goto Z
}
if ar<0{goto aa
}
ca=ar
ab:z=x
aZ=aY
A=y+1
as=ca
ac:dN=int32(*_u8(a,uint32(b+13)))
dO=int32(*_u8(a,uint32(b+12)))
if dN|dO!=0{goto ad
}
if as<0{goto ae
}
cd=as
af:B=z
a0=aZ
C=A+1
at=cd
ag:dQ=int32(*_u8(a,uint32(b+15)))
dR=int32(*_u8(a,uint32(b+14)))
if dQ|dR!=0{goto ah
}
if at<0{goto ai
}
cg=at
aj:R=B
ch=a0
S=C+1
ci=cg
ak:dT=base.B2i32(uint32(R)<uint32(S))
if uint32(R)<uint32(S){goto al
}
cj=ch
am:if uint32(R)<uint32(S){goto an
}
a1=R
ao:if uint32(a1)<2{goto ap
}
au=cj
aq:ck=au+a1
g=d
h=ay
ar:if au==h{goto as
}
if h==0{f=g
goto k
}
if base.B2i32(h==ck)&base.B2i32(0<=au)!=0{f=g
goto k
}
dV=58
*_u8(a,uint32(g))=uint8(dV)
f=g+1
k:a2=1
cl=b+h<<(uint(a2)%32)
D=int32(*_u8(a,uint32(cl)))
av=int32(*_u8(a,uint32(cl+a2)))
a3=av&15
if uint32(a3)<10{goto at
}
cm=a3+87
au: *_u8(a,uint32(d)+60)=uint8(cm)
if uint32(av|D<<8)<16{T=a2
U=f
goto c
}
cn=int32(uint32(av)>>4)
if uint32(av)<160{goto av
}
co=cn+87
aw: *_u8(a,uint32(d)+61)=uint8(co)
if D==0{goto ax
}
a4=D&15
if uint32(a4)<10{goto ay
}
cp=a4+87
az: *_u8(a,uint32(d)+62)=uint8(cp)
if uint32(D)<16{goto aA
}
cq=4
cr=int32(uint32(D)>>(uint(cq)%32))
if uint32(D)<160{goto aB
}
cs=cr+87
aC: *_u8(a,uint32(d)+63)=uint8(cs)
T=cq
U=f+3
c:ct=U-f
cu=(ct+1)&3
if cu!=0{goto aD
}
a8=f
cz=T
aE:if uint32(ct)<3{aw=a8
a9=h
goto l
}
E=a8
F=cz+(e+ -8)
aF:cA=3
dX=int32(*_u8(a,uint32(F+cA)))
*_u8(a,uint32(E))=uint8(dX)
cB=1
cC=2
dY=int32(*_u8(a,uint32(F+cC)))
*_u8(a,uint32(E+cB))=uint8(dY)
dZ=int32(*_u8(a,uint32(F+cB)))
*_u8(a,uint32(E+cC))=uint8(dZ)
cD=E+cA
d0=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(cD))=uint8(d0)
cE=4
cF=E+cE
if cD!=U{E=cF
F=F-cE
goto aF
}
aw=cF
a9=h
l:cG=a9+1
if cG<8{g=aw
h=cG
goto ar
}
ba=aw-d
if uint32(ba)<46{bb=ba
cH=ba
goto i
}
bc=0
goto h
aG:if X!=0{goto aH
}
bX=2
aI:bY=0
aV= -1
r=bX
ao=base.B2i32(X!=bY)
s=bY
goto j
q:c2=int32(*_u8(a,uint32(b+1)))
c3=int32(*_u8(a,uint32(b)))
X=c2|c3
c4=int32(*_u8(a,uint32(b+3)))
c5=int32(*_u8(a,uint32(b+2)))
if c4|c5==0{goto aG
}
be= -1
if X!=0{goto aJ
}
bf=0
aK:aV=bf
r=ay
ao=be
s=base.B2i32(X==0)
goto j
aJ:bf=be
goto aK
s:aB=0
aC=e+ -5
aL:c8=int32(*_u8(a,uint32(aa+aC)))
*_u8(a,uint32(aB+d))=uint8(c8)
bi=1
ab=aB+bi
if az&3!=ab{aB=ab
aC=aC-bi
goto aL
}
bj=aa-ab
aD=ab+d
goto t
w:aG=0
aH=e+ -5
aM:dg=int32(*_u8(a,uint32(ae+aH)))
*_u8(a,uint32(aG+I))=uint8(dg)
bt=1
af=aG+bt
if aE&3!=af{aG=af
aH=aH-bt
goto aM
}
bu=ae-af
aI=af+I
goto x
A:aL=0
aM=e+ -5
aN:do=int32(*_u8(a,uint32(ai+aM)))
*_u8(a,uint32(aL+L))=uint8(do)
bE=1
aj=aL+bE
if aJ&3!=aj{aL=aj
aM=aM-bE
goto aN
}
bF=ai-aj
aN=aj+L
goto B
E:aQ=0
aR=e+ -5
aO:dw=int32(*_u8(a,uint32(am+aR)))
*_u8(a,uint32(aQ+P))=uint8(dw)
bP=1
an=aQ+bP
if aO&3!=an{aQ=an
aR=aR-bP
goto aO
}
bQ=am-an
aS=an+P
goto F
aH:bX=1
goto aI
N:dD=base.B2i32(uint32(s)<uint32(r))
if uint32(s)<uint32(r){goto aP
}
bZ=s
aQ:if uint32(s)<uint32(r){goto aR
}
b0=aV
aS:t=bZ
aW=b0
u=0
ap= -1
goto Q
aP:bZ=r
goto aQ
aR:b0=ao
goto aS
O:b1=2
goto P
R:dG=base.B2i32(uint32(t)<uint32(u))
if uint32(t)<uint32(u){goto aT
}
b2=t
aU:if uint32(t)<uint32(u){goto aV
}
b3=aW
aW:v=b2
aX=b3
w=0
aq= -1
goto U
aT:b2=u
goto aU
aV:b3=ap
goto aW
S:b4=3
goto T
V:dJ=base.B2i32(uint32(v)<uint32(w))
if uint32(v)<uint32(w){goto aX
}
b5=v
aY:if uint32(v)<uint32(w){goto aZ
}
b6=aX
a0:x=b5
aY=b6
y=0
ar= -1
goto Y
aX:b5=w
goto aY
aZ:b6=aq
goto a0
W:b7=4
goto X
Z:dM=base.B2i32(uint32(x)<uint32(y))
if uint32(x)<uint32(y){goto a1
}
b8=x
a2:if uint32(x)<uint32(y){goto a3
}
b9=aY
a4:z=b8
aZ=b9
A=0
as= -1
goto ac
a1:b8=y
goto a2
a3:b9=ar
goto a4
aa:ca=5
goto ab
ad:dP=base.B2i32(uint32(z)<uint32(A))
if uint32(z)<uint32(A){goto a5
}
cb=z
a6:if uint32(z)<uint32(A){goto a7
}
cc=aZ
a8:B=cb
a0=cc
C=0
at= -1
goto ag
a5:cb=A
goto a6
a7:cc=as
goto a8
ae:cd=6
goto af
ah:dS=base.B2i32(uint32(B)<uint32(C))
if uint32(B)<uint32(C){goto a9
}
ce=B
ba:if uint32(B)<uint32(C){goto bb
}
cf=a0
bc:R=ce
ch=cf
S=0
ci= -1
goto ak
a9:ce=C
goto ba
bb:cf=at
goto bc
ai:cg=7
goto aj
al:cj=ci
goto am
an:a1=S
goto ao
ap:au= -1
goto aq
as:dU=14906
*_u16(a,uint32(g))=uint16(dU)
aw=g+2
a9=ck-1
goto l
at:cm=a3|48
goto au
av:co=cn|48
goto aw
ax:T=2
U=f+1
goto c
ay:cp=a4|48
goto az
aA:T=3
U=f+2
goto c
aB:cs=cr|48
goto aC
aD:a5=f
a6=T
cv=cu
bd:dW=int32(*_u8(a,uint32(a6+(e+-5))))
*_u8(a,uint32(a5))=uint8(dW)
a7=1
cw=a5+a7
cx=a6-a7
cy=cv-a7
if cy!=0{a5=cw
a6=cx
cv=cy
goto bd
}
a8=cw
cz=cx
goto aE
L:base.MemoryCopy(m,ax,d,bb)
goto M
I:d2= *(*int32)(unsafe.Add(a,_consts[64]))
d3=Fn11970(m,d2,8647430,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto b
J:base.MemoryCopy(m,cI,c+16,V)
goto K
}
func Fn7976(m*base.Module,l0 int32,l1 int32){a:=m.M
var cJ,cK,cL,c,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX int32
var cY,cZ,c0,c1,ax,bd,b,ay,e,d,c2,c3,X,c4,c5,be int32
var bf,c6,Y,G,Z,az,bg,bh,c7,aA,aa,aB,aC,c8,bi,ab int32
var bj,aD,i,j,bk,bl,c9,da,bm,bn,db,dc,bo,bp,H,dd int32
var de,bq,I,ac,J,aE,ad,br,bs,df,aF,ae,aG,aH,dg,bt int32
var af,bu,aI,k,l,bv,dh,bw,bx,di,dj,by,dk,bz,bA,K int32
var dl,dm,bB,L,ag,N,aJ,ah,bC,bD,dn,aK,ai,aL,aM,do int32
var bE,aj,bF,aN,n,o,bG,dp,bH,bI,dq,dr,bJ,ds,bK,bL int32
var O,dt,du,bM,P,ak,Q,aO,al,bN,bO,dv,aP,am,aQ,aR int32
var dw,bP,an,bQ,aS,p,q,bR,dx,bS,bT,dy,dz,bU,dA,bV int32
var bW,aT,aU,bX,bY,aV,r,ao,s,dB,dC,dD,bZ,b0,b1,t int32
var aW,u,ap,dE,dF,dG,b2,b3,b4,v,aX,w,aq,dH,dI,dJ int32
var b5,b6,b7,x,aY,y,ar,dK,dL,dM,b8,b9,ca,z,aZ,A int32
var as,dN,dO,dP,cb,cc,cd,B,a0,C,at,dQ,dR,dS,ce,cf int32
var cg,R,ch,S,ci,dT,cj,a1,au,ck,g,h,dU,dV,f,a2 int32
var cl,D,av,a3,cm,cn,co,a4,cp,cq,cr,cs,T,U,ct,cu int32
var a5,a6,cv,dW,a7,cw,cx,cy,a8,cz,E,F,cA,dX,cB,cC int32
var dY,dZ,cD,d0,cE,cF,aw,a9,cG,ba,bb,cH,d1,bc,d2,d3 int32
var d4,V,W,d5,cI,d6 int32
var d7,d8 int64
_,_,_,_,_,_,_,_=dD,dG,dJ,dM,dP,dS,dT,d3
cJ=m.G0
cK=m.G4
if cJ-cK<65536{goto m
}
cL=m.G0
c=cL-112
m.G0=c
cM= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+12)=c+96
*_i32(a,uint32(c)+8)=c+100
*_i32(a,uint32(c)+4)=c+104
*_i32(a,uint32(c))=c+108
cN=Fn11538(m,cM,8549570,c)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN== -1{goto n
}
cR= *_i32(a,uint32(c)+96)
if cR!=16{goto o
}
cU= *_i32(a,uint32(c)+108)
cV= *_i32(a,uint32(c)+104)
cW=Fn37033(m,c+80,cU,cV)
a=m.M
if cW!=0{goto p
}
cZ= *_i32(a,uint32(c)+100)
c0= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[c0].(func(*base.Module,int32,int32,int32))(m,c- -64,c+80,cZ)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
ax=c+16
bd= -64
b=c-bd
ay=0
e=m.G0
d=e+bd
d7= *_i64(a,uint32(b))
d8=int64(*_u32(a,uint32(b+8)))
if d7|(d8^4294901760)!=0{goto q
}
c6=int32(*_u8(a,uint32(b+12)))
Y=c6
G=ay
Z=d
az=1
r:bg=10
bh=base.I32_div_u_s(Y,bg)
c7=Y-bh*bg|48
*_u8(a,uint32(G+(e+-4)))=uint8(c7)
aA=1
aa=G+aA
if 9<uint32(Y){Y=bh
G=aa
Z=Z+aA
az=az+aA
goto r
}
if 2147483646<uint32(G){H=d
goto d
}
if(Z+1)&3!=0{goto s
}
bj=aa
aD=d
t:if uint32(G)<3{H=aD
goto d
}
i=bj+d+56
j=aD
u:bk=3
bl=j+bk
c9=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(bl))=uint8(c9)
da=int32(*_u8(a,uint32(i+bk)))
*_u8(a,uint32(j))=uint8(da)
bm=1
bn=2
db=int32(*_u8(a,uint32(i+bn)))
*_u8(a,uint32(j+bm))=uint8(db)
dc=int32(*_u8(a,uint32(i+bm)))
*_u8(a,uint32(j+bn))=uint8(dc)
bo=4
bp=j+bo
if bl!=Z{i=i-bo
j=bp
goto u
}
H=bp
d:dd=46
*_u8(a,uint32(H))=uint8(dd)
de=int32(*_u8(a,uint32(b+13)))
bq=1
I=H+bq
ac=de
J=0
aE=bq
ad=I
v:br=10
bs=base.I32_div_u_s(ac,br)
df=ac-bs*br|48
*_u8(a,uint32(J+(e+-4)))=uint8(df)
aF=1
ae=J+aF
if 9<uint32(ac){ac=bs
J=ae
aE=aE+aF
ad=ad+aF
goto v
}
if 2147483646<uint32(J){K=I
goto e
}
if(ad-H)&3!=0{goto w
}
bu=ae
aI=I
x:if uint32(J)<3{K=aI
goto e
}
k=bu+d+56
l=aI
y:bv=3
dh=int32(*_u8(a,uint32(k+bv)))
*_u8(a,uint32(l))=uint8(dh)
bw=1
bx=2
di=int32(*_u8(a,uint32(k+bx)))
*_u8(a,uint32(l+bw))=uint8(di)
dj=int32(*_u8(a,uint32(k+bw)))
*_u8(a,uint32(l+bx))=uint8(dj)
by=l+bv
dk=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(by))=uint8(dk)
bz=4
bA=l+bz
if by!=ad{k=k-bz
l=bA
goto y
}
K=bA
e:dl=46
*_u8(a,uint32(K))=uint8(dl)
dm=int32(*_u8(a,uint32(b+14)))
bB=1
L=K+bB
ag=dm
N=0
aJ=bB
ah=L
z:bC=10
bD=base.I32_div_u_s(ag,bC)
dn=ag-bD*bC|48
*_u8(a,uint32(N+(e+-4)))=uint8(dn)
aK=1
ai=N+aK
if 9<uint32(ag){ag=bD
N=ai
aJ=aJ+aK
ah=ah+aK
goto z
}
if 2147483646<uint32(N){O=L
goto f
}
if(ah-K)&3!=0{goto A
}
bF=ai
aN=L
B:if uint32(N)<3{O=aN
goto f
}
n=bF+d+56
o=aN
C:bG=3
dp=int32(*_u8(a,uint32(n+bG)))
*_u8(a,uint32(o))=uint8(dp)
bH=1
bI=2
dq=int32(*_u8(a,uint32(n+bI)))
*_u8(a,uint32(o+bH))=uint8(dq)
dr=int32(*_u8(a,uint32(n+bH)))
*_u8(a,uint32(o+bI))=uint8(dr)
bJ=o+bG
ds=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(bJ))=uint8(ds)
bK=4
bL=o+bK
if bJ!=ah{n=n-bK
o=bL
goto C
}
O=bL
f:dt=46
*_u8(a,uint32(O))=uint8(dt)
du=int32(*_u8(a,uint32(b+15)))
bM=1
P=O+bM
ak=du
Q=0
aO=bM
al=P
D:bN=10
bO=base.I32_div_u_s(ak,bN)
dv=ak-bO*bN|48
*_u8(a,uint32(Q+(e+-4)))=uint8(dv)
aP=1
am=Q+aP
if 9<uint32(ak){ak=bO
Q=am
aO=aO+aP
al=al+aP
goto D
}
if 2147483646<uint32(Q){aT=P
goto g
}
if(al-O)&3!=0{goto E
}
bQ=am
aS=P
F:if uint32(Q)<3{aT=aS
goto g
}
p=bQ+d+56
q=aS
G:bR=3
dx=int32(*_u8(a,uint32(p+bR)))
*_u8(a,uint32(q))=uint8(dx)
bS=1
bT=2
dy=int32(*_u8(a,uint32(p+bT)))
*_u8(a,uint32(q+bS))=uint8(dy)
dz=int32(*_u8(a,uint32(p+bS)))
*_u8(a,uint32(q+bT))=uint8(dz)
bU=q+bR
dA=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(bU))=uint8(dA)
bV=4
bW=q+bV
if al!=bU{p=p-bV
q=bW
goto G
}
aT=bW
g:aU=aT-d
if uint32(aU)<46{goto H
}
bc=0
h:if bc==0{goto I
}
V=Fn37997(m,c+16)
a=m.M
W=Fn11462(m,(V+28)&-8)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i32(a,uint32(W)+16)=V
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
cI=W+20
if V!=0{goto J
}
K: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=W
d6=0
*_u8(a,uint32(V+cI))=uint8(d6)
b:m.G0=c+112
return
m:base.Wasm_trap_unreachable()
for{}
a:return
n:cP= *(*int32)(unsafe.Add(a,_consts[39]))
Fn7880(m,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto b
o:cS= *(*int32)(unsafe.Add(a,_consts[64]))
Fn11514(m,cS,2,8837896,0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto b
p:cX= *(*int32)(unsafe.Add(a,_consts[64]))
Fn11514(m,cX,1,8545462,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto b
i:if bb!=0{goto L
}
M:d1=0
*_u8(a,uint32(ax+cH))=uint8(d1)
bc=ax
goto h
H:bb=aU+1
cH=aU
goto i
j:dB=int32(*_u8(a,uint32(b+5)))
dC=int32(*_u8(a,uint32(b+4)))
if dB|dC!=0{goto N
}
if ao<0{goto O
}
b1=ao
P:t=s
aW=aV
u=r+1
ap=b1
Q:dE=int32(*_u8(a,uint32(b+7)))
dF=int32(*_u8(a,uint32(b+6)))
if dE|dF!=0{goto R
}
if ap<0{goto S
}
b4=ap
T:v=t
aX=aW
w=u+1
aq=b4
U:dH=int32(*_u8(a,uint32(b+9)))
dI=int32(*_u8(a,uint32(b+8)))
if dH|dI!=0{goto V
}
if aq<0{goto W
}
b7=aq
X:x=v
aY=aX
y=w+1
ar=b7
Y:dK=int32(*_u8(a,uint32(b+11)))
dL=int32(*_u8(a,uint32(b+10)))
if dK|dL!=0{goto Z
}
if ar<0{goto aa
}
ca=ar
ab:z=x
aZ=aY
A=y+1
as=ca
ac:dN=int32(*_u8(a,uint32(b+13)))
dO=int32(*_u8(a,uint32(b+12)))
if dN|dO!=0{goto ad
}
if as<0{goto ae
}
cd=as
af:B=z
a0=aZ
C=A+1
at=cd
ag:dQ=int32(*_u8(a,uint32(b+15)))
dR=int32(*_u8(a,uint32(b+14)))
if dQ|dR!=0{goto ah
}
if at<0{goto ai
}
cg=at
aj:R=B
ch=a0
S=C+1
ci=cg
ak:dT=base.B2i32(uint32(R)<uint32(S))
if uint32(R)<uint32(S){goto al
}
cj=ch
am:if uint32(R)<uint32(S){goto an
}
a1=R
ao:if uint32(a1)<2{goto ap
}
au=cj
aq:ck=au+a1
g=d
h=ay
ar:if au==h{goto as
}
if h==0{f=g
goto k
}
if base.B2i32(h==ck)&base.B2i32(0<=au)!=0{f=g
goto k
}
dV=58
*_u8(a,uint32(g))=uint8(dV)
f=g+1
k:a2=1
cl=b+h<<(uint(a2)%32)
D=int32(*_u8(a,uint32(cl)))
av=int32(*_u8(a,uint32(cl+a2)))
a3=av&15
if uint32(a3)<10{goto at
}
cm=a3+87
au: *_u8(a,uint32(d)+60)=uint8(cm)
if uint32(av|D<<8)<16{T=a2
U=f
goto c
}
cn=int32(uint32(av)>>4)
if uint32(av)<160{goto av
}
co=cn+87
aw: *_u8(a,uint32(d)+61)=uint8(co)
if D==0{goto ax
}
a4=D&15
if uint32(a4)<10{goto ay
}
cp=a4+87
az: *_u8(a,uint32(d)+62)=uint8(cp)
if uint32(D)<16{goto aA
}
cq=4
cr=int32(uint32(D)>>(uint(cq)%32))
if uint32(D)<160{goto aB
}
cs=cr+87
aC: *_u8(a,uint32(d)+63)=uint8(cs)
T=cq
U=f+3
c:ct=U-f
cu=(ct+1)&3
if cu!=0{goto aD
}
a8=f
cz=T
aE:if uint32(ct)<3{aw=a8
a9=h
goto l
}
E=a8
F=cz+(e+ -8)
aF:cA=3
dX=int32(*_u8(a,uint32(F+cA)))
*_u8(a,uint32(E))=uint8(dX)
cB=1
cC=2
dY=int32(*_u8(a,uint32(F+cC)))
*_u8(a,uint32(E+cB))=uint8(dY)
dZ=int32(*_u8(a,uint32(F+cB)))
*_u8(a,uint32(E+cC))=uint8(dZ)
cD=E+cA
d0=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(cD))=uint8(d0)
cE=4
cF=E+cE
if cD!=U{E=cF
F=F-cE
goto aF
}
aw=cF
a9=h
l:cG=a9+1
if cG<8{g=aw
h=cG
goto ar
}
ba=aw-d
if uint32(ba)<46{bb=ba
cH=ba
goto i
}
bc=0
goto h
aG:if X!=0{goto aH
}
bX=2
aI:bY=0
aV= -1
r=bX
ao=base.B2i32(X!=bY)
s=bY
goto j
q:c2=int32(*_u8(a,uint32(b+1)))
c3=int32(*_u8(a,uint32(b)))
X=c2|c3
c4=int32(*_u8(a,uint32(b+3)))
c5=int32(*_u8(a,uint32(b+2)))
if c4|c5==0{goto aG
}
be= -1
if X!=0{goto aJ
}
bf=0
aK:aV=bf
r=ay
ao=be
s=base.B2i32(X==0)
goto j
aJ:bf=be
goto aK
s:aB=0
aC=e+ -5
aL:c8=int32(*_u8(a,uint32(aa+aC)))
*_u8(a,uint32(aB+d))=uint8(c8)
bi=1
ab=aB+bi
if az&3!=ab{aB=ab
aC=aC-bi
goto aL
}
bj=aa-ab
aD=ab+d
goto t
w:aG=0
aH=e+ -5
aM:dg=int32(*_u8(a,uint32(ae+aH)))
*_u8(a,uint32(aG+I))=uint8(dg)
bt=1
af=aG+bt
if aE&3!=af{aG=af
aH=aH-bt
goto aM
}
bu=ae-af
aI=af+I
goto x
A:aL=0
aM=e+ -5
aN:do=int32(*_u8(a,uint32(ai+aM)))
*_u8(a,uint32(aL+L))=uint8(do)
bE=1
aj=aL+bE
if aJ&3!=aj{aL=aj
aM=aM-bE
goto aN
}
bF=ai-aj
aN=aj+L
goto B
E:aQ=0
aR=e+ -5
aO:dw=int32(*_u8(a,uint32(am+aR)))
*_u8(a,uint32(aQ+P))=uint8(dw)
bP=1
an=aQ+bP
if aO&3!=an{aQ=an
aR=aR-bP
goto aO
}
bQ=am-an
aS=an+P
goto F
aH:bX=1
goto aI
N:dD=base.B2i32(uint32(s)<uint32(r))
if uint32(s)<uint32(r){goto aP
}
bZ=s
aQ:if uint32(s)<uint32(r){goto aR
}
b0=aV
aS:t=bZ
aW=b0
u=0
ap= -1
goto Q
aP:bZ=r
goto aQ
aR:b0=ao
goto aS
O:b1=2
goto P
R:dG=base.B2i32(uint32(t)<uint32(u))
if uint32(t)<uint32(u){goto aT
}
b2=t
aU:if uint32(t)<uint32(u){goto aV
}
b3=aW
aW:v=b2
aX=b3
w=0
aq= -1
goto U
aT:b2=u
goto aU
aV:b3=ap
goto aW
S:b4=3
goto T
V:dJ=base.B2i32(uint32(v)<uint32(w))
if uint32(v)<uint32(w){goto aX
}
b5=v
aY:if uint32(v)<uint32(w){goto aZ
}
b6=aX
a0:x=b5
aY=b6
y=0
ar= -1
goto Y
aX:b5=w
goto aY
aZ:b6=aq
goto a0
W:b7=4
goto X
Z:dM=base.B2i32(uint32(x)<uint32(y))
if uint32(x)<uint32(y){goto a1
}
b8=x
a2:if uint32(x)<uint32(y){goto a3
}
b9=aY
a4:z=b8
aZ=b9
A=0
as= -1
goto ac
a1:b8=y
goto a2
a3:b9=ar
goto a4
aa:ca=5
goto ab
ad:dP=base.B2i32(uint32(z)<uint32(A))
if uint32(z)<uint32(A){goto a5
}
cb=z
a6:if uint32(z)<uint32(A){goto a7
}
cc=aZ
a8:B=cb
a0=cc
C=0
at= -1
goto ag
a5:cb=A
goto a6
a7:cc=as
goto a8
ae:cd=6
goto af
ah:dS=base.B2i32(uint32(B)<uint32(C))
if uint32(B)<uint32(C){goto a9
}
ce=B
ba:if uint32(B)<uint32(C){goto bb
}
cf=a0
bc:R=ce
ch=cf
S=0
ci= -1
goto ak
a9:ce=C
goto ba
bb:cf=at
goto bc
ai:cg=7
goto aj
al:cj=ci
goto am
an:a1=S
goto ao
ap:au= -1
goto aq
as:dU=14906
*_u16(a,uint32(g))=uint16(dU)
aw=g+2
a9=ck-1
goto l
at:cm=a3|48
goto au
av:co=cn|48
goto aw
ax:T=2
U=f+1
goto c
ay:cp=a4|48
goto az
aA:T=3
U=f+2
goto c
aB:cs=cr|48
goto aC
aD:a5=f
a6=T
cv=cu
bd:dW=int32(*_u8(a,uint32(a6+(e+-5))))
*_u8(a,uint32(a5))=uint8(dW)
a7=1
cw=a5+a7
cx=a6-a7
cy=cv-a7
if cy!=0{a5=cw
a6=cx
cv=cy
goto bd
}
a8=cw
cz=cx
goto aE
L:base.MemoryCopy(m,ax,d,bb)
goto M
I:d2= *(*int32)(unsafe.Add(a,_consts[64]))
d3=Fn11970(m,d2,8647430,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto b
J:base.MemoryCopy(m,cI,c+16,V)
goto K
}
func Fn7981(m*base.Module,l0 int32,l1 int32){a:=m.M
var cJ,cK,cL,c,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX int32
var cY,cZ,c0,c1,ax,bd,b,ay,e,d,c2,c3,X,c4,c5,be int32
var bf,c6,Y,G,Z,az,bg,bh,c7,aA,aa,aB,aC,c8,bi,ab int32
var bj,aD,i,j,bk,bl,c9,da,bm,bn,db,dc,bo,bp,H,dd int32
var de,bq,I,ac,J,aE,ad,br,bs,df,aF,ae,aG,aH,dg,bt int32
var af,bu,aI,k,l,bv,dh,bw,bx,di,dj,by,dk,bz,bA,K int32
var dl,dm,bB,L,ag,N,aJ,ah,bC,bD,dn,aK,ai,aL,aM,do int32
var bE,aj,bF,aN,n,o,bG,dp,bH,bI,dq,dr,bJ,ds,bK,bL int32
var O,dt,du,bM,P,ak,Q,aO,al,bN,bO,dv,aP,am,aQ,aR int32
var dw,bP,an,bQ,aS,p,q,bR,dx,bS,bT,dy,dz,bU,dA,bV int32
var bW,aT,aU,bX,bY,aV,r,ao,s,dB,dC,dD,bZ,b0,b1,t int32
var aW,u,ap,dE,dF,dG,b2,b3,b4,v,aX,w,aq,dH,dI,dJ int32
var b5,b6,b7,x,aY,y,ar,dK,dL,dM,b8,b9,ca,z,aZ,A int32
var as,dN,dO,dP,cb,cc,cd,B,a0,C,at,dQ,dR,dS,ce,cf int32
var cg,R,ch,S,ci,dT,cj,a1,au,ck,g,h,dU,dV,f,a2 int32
var cl,D,av,a3,cm,cn,co,a4,cp,cq,cr,cs,T,U,ct,cu int32
var a5,a6,cv,dW,a7,cw,cx,cy,a8,cz,E,F,cA,dX,cB,cC int32
var dY,dZ,cD,d0,cE,cF,aw,a9,cG,ba,bb,cH,d1,bc,d2,d3 int32
var d4,V,W,d5,cI,d6 int32
var d7,d8 int64
_,_,_,_,_,_,_,_=dD,dG,dJ,dM,dP,dS,dT,d3
cJ=m.G0
cK=m.G4
if cJ-cK<65536{goto m
}
cL=m.G0
c=cL-112
m.G0=c
cM= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+12)=c+96
*_i32(a,uint32(c)+8)=c+100
*_i32(a,uint32(c)+4)=c+104
*_i32(a,uint32(c))=c+108
cN=Fn11538(m,cM,8549570,c)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN== -1{goto n
}
cR= *_i32(a,uint32(c)+96)
if cR!=32{goto o
}
cU= *_i32(a,uint32(c)+108)
cV= *_i32(a,uint32(c)+104)
cW=Fn37033(m,c+80,cU,cV)
a=m.M
if cW!=0{goto p
}
cZ= *_i32(a,uint32(c)+100)
c0= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[c0].(func(*base.Module,int32,int32,int32))(m,c- -64,c+80,cZ)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
ax=c+16
bd= -64
b=c-bd
ay=0
e=m.G0
d=e+bd
d7= *_i64(a,uint32(b))
d8=int64(*_u32(a,uint32(b+8)))
if d7|(d8^4294901760)!=0{goto q
}
c6=int32(*_u8(a,uint32(b+12)))
Y=c6
G=ay
Z=d
az=1
r:bg=10
bh=base.I32_div_u_s(Y,bg)
c7=Y-bh*bg|48
*_u8(a,uint32(G+(e+-4)))=uint8(c7)
aA=1
aa=G+aA
if 9<uint32(Y){Y=bh
G=aa
Z=Z+aA
az=az+aA
goto r
}
if 2147483646<uint32(G){H=d
goto d
}
if(Z+1)&3!=0{goto s
}
bj=aa
aD=d
t:if uint32(G)<3{H=aD
goto d
}
i=bj+d+56
j=aD
u:bk=3
bl=j+bk
c9=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(bl))=uint8(c9)
da=int32(*_u8(a,uint32(i+bk)))
*_u8(a,uint32(j))=uint8(da)
bm=1
bn=2
db=int32(*_u8(a,uint32(i+bn)))
*_u8(a,uint32(j+bm))=uint8(db)
dc=int32(*_u8(a,uint32(i+bm)))
*_u8(a,uint32(j+bn))=uint8(dc)
bo=4
bp=j+bo
if bl!=Z{i=i-bo
j=bp
goto u
}
H=bp
d:dd=46
*_u8(a,uint32(H))=uint8(dd)
de=int32(*_u8(a,uint32(b+13)))
bq=1
I=H+bq
ac=de
J=0
aE=bq
ad=I
v:br=10
bs=base.I32_div_u_s(ac,br)
df=ac-bs*br|48
*_u8(a,uint32(J+(e+-4)))=uint8(df)
aF=1
ae=J+aF
if 9<uint32(ac){ac=bs
J=ae
aE=aE+aF
ad=ad+aF
goto v
}
if 2147483646<uint32(J){K=I
goto e
}
if(ad-H)&3!=0{goto w
}
bu=ae
aI=I
x:if uint32(J)<3{K=aI
goto e
}
k=bu+d+56
l=aI
y:bv=3
dh=int32(*_u8(a,uint32(k+bv)))
*_u8(a,uint32(l))=uint8(dh)
bw=1
bx=2
di=int32(*_u8(a,uint32(k+bx)))
*_u8(a,uint32(l+bw))=uint8(di)
dj=int32(*_u8(a,uint32(k+bw)))
*_u8(a,uint32(l+bx))=uint8(dj)
by=l+bv
dk=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(by))=uint8(dk)
bz=4
bA=l+bz
if by!=ad{k=k-bz
l=bA
goto y
}
K=bA
e:dl=46
*_u8(a,uint32(K))=uint8(dl)
dm=int32(*_u8(a,uint32(b+14)))
bB=1
L=K+bB
ag=dm
N=0
aJ=bB
ah=L
z:bC=10
bD=base.I32_div_u_s(ag,bC)
dn=ag-bD*bC|48
*_u8(a,uint32(N+(e+-4)))=uint8(dn)
aK=1
ai=N+aK
if 9<uint32(ag){ag=bD
N=ai
aJ=aJ+aK
ah=ah+aK
goto z
}
if 2147483646<uint32(N){O=L
goto f
}
if(ah-K)&3!=0{goto A
}
bF=ai
aN=L
B:if uint32(N)<3{O=aN
goto f
}
n=bF+d+56
o=aN
C:bG=3
dp=int32(*_u8(a,uint32(n+bG)))
*_u8(a,uint32(o))=uint8(dp)
bH=1
bI=2
dq=int32(*_u8(a,uint32(n+bI)))
*_u8(a,uint32(o+bH))=uint8(dq)
dr=int32(*_u8(a,uint32(n+bH)))
*_u8(a,uint32(o+bI))=uint8(dr)
bJ=o+bG
ds=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(bJ))=uint8(ds)
bK=4
bL=o+bK
if bJ!=ah{n=n-bK
o=bL
goto C
}
O=bL
f:dt=46
*_u8(a,uint32(O))=uint8(dt)
du=int32(*_u8(a,uint32(b+15)))
bM=1
P=O+bM
ak=du
Q=0
aO=bM
al=P
D:bN=10
bO=base.I32_div_u_s(ak,bN)
dv=ak-bO*bN|48
*_u8(a,uint32(Q+(e+-4)))=uint8(dv)
aP=1
am=Q+aP
if 9<uint32(ak){ak=bO
Q=am
aO=aO+aP
al=al+aP
goto D
}
if 2147483646<uint32(Q){aT=P
goto g
}
if(al-O)&3!=0{goto E
}
bQ=am
aS=P
F:if uint32(Q)<3{aT=aS
goto g
}
p=bQ+d+56
q=aS
G:bR=3
dx=int32(*_u8(a,uint32(p+bR)))
*_u8(a,uint32(q))=uint8(dx)
bS=1
bT=2
dy=int32(*_u8(a,uint32(p+bT)))
*_u8(a,uint32(q+bS))=uint8(dy)
dz=int32(*_u8(a,uint32(p+bS)))
*_u8(a,uint32(q+bT))=uint8(dz)
bU=q+bR
dA=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(bU))=uint8(dA)
bV=4
bW=q+bV
if al!=bU{p=p-bV
q=bW
goto G
}
aT=bW
g:aU=aT-d
if uint32(aU)<46{goto H
}
bc=0
h:if bc==0{goto I
}
V=Fn37997(m,c+16)
a=m.M
W=Fn11462(m,(V+28)&-8)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i32(a,uint32(W)+16)=V
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
cI=W+20
if V!=0{goto J
}
K: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=W
d6=0
*_u8(a,uint32(V+cI))=uint8(d6)
b:m.G0=c+112
return
m:base.Wasm_trap_unreachable()
for{}
a:return
n:cP= *(*int32)(unsafe.Add(a,_consts[39]))
Fn7880(m,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto b
o:cS= *(*int32)(unsafe.Add(a,_consts[64]))
Fn11514(m,cS,2,8837788,0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto b
p:cX= *(*int32)(unsafe.Add(a,_consts[64]))
Fn11514(m,cX,1,8545462,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto b
i:if bb!=0{goto L
}
M:d1=0
*_u8(a,uint32(ax+cH))=uint8(d1)
bc=ax
goto h
H:bb=aU+1
cH=aU
goto i
j:dB=int32(*_u8(a,uint32(b+5)))
dC=int32(*_u8(a,uint32(b+4)))
if dB|dC!=0{goto N
}
if ao<0{goto O
}
b1=ao
P:t=s
aW=aV
u=r+1
ap=b1
Q:dE=int32(*_u8(a,uint32(b+7)))
dF=int32(*_u8(a,uint32(b+6)))
if dE|dF!=0{goto R
}
if ap<0{goto S
}
b4=ap
T:v=t
aX=aW
w=u+1
aq=b4
U:dH=int32(*_u8(a,uint32(b+9)))
dI=int32(*_u8(a,uint32(b+8)))
if dH|dI!=0{goto V
}
if aq<0{goto W
}
b7=aq
X:x=v
aY=aX
y=w+1
ar=b7
Y:dK=int32(*_u8(a,uint32(b+11)))
dL=int32(*_u8(a,uint32(b+10)))
if dK|dL!=0{goto Z
}
if ar<0{goto aa
}
ca=ar
ab:z=x
aZ=aY
A=y+1
as=ca
ac:dN=int32(*_u8(a,uint32(b+13)))
dO=int32(*_u8(a,uint32(b+12)))
if dN|dO!=0{goto ad
}
if as<0{goto ae
}
cd=as
af:B=z
a0=aZ
C=A+1
at=cd
ag:dQ=int32(*_u8(a,uint32(b+15)))
dR=int32(*_u8(a,uint32(b+14)))
if dQ|dR!=0{goto ah
}
if at<0{goto ai
}
cg=at
aj:R=B
ch=a0
S=C+1
ci=cg
ak:dT=base.B2i32(uint32(R)<uint32(S))
if uint32(R)<uint32(S){goto al
}
cj=ch
am:if uint32(R)<uint32(S){goto an
}
a1=R
ao:if uint32(a1)<2{goto ap
}
au=cj
aq:ck=au+a1
g=d
h=ay
ar:if au==h{goto as
}
if h==0{f=g
goto k
}
if base.B2i32(h==ck)&base.B2i32(0<=au)!=0{f=g
goto k
}
dV=58
*_u8(a,uint32(g))=uint8(dV)
f=g+1
k:a2=1
cl=b+h<<(uint(a2)%32)
D=int32(*_u8(a,uint32(cl)))
av=int32(*_u8(a,uint32(cl+a2)))
a3=av&15
if uint32(a3)<10{goto at
}
cm=a3+87
au: *_u8(a,uint32(d)+60)=uint8(cm)
if uint32(av|D<<8)<16{T=a2
U=f
goto c
}
cn=int32(uint32(av)>>4)
if uint32(av)<160{goto av
}
co=cn+87
aw: *_u8(a,uint32(d)+61)=uint8(co)
if D==0{goto ax
}
a4=D&15
if uint32(a4)<10{goto ay
}
cp=a4+87
az: *_u8(a,uint32(d)+62)=uint8(cp)
if uint32(D)<16{goto aA
}
cq=4
cr=int32(uint32(D)>>(uint(cq)%32))
if uint32(D)<160{goto aB
}
cs=cr+87
aC: *_u8(a,uint32(d)+63)=uint8(cs)
T=cq
U=f+3
c:ct=U-f
cu=(ct+1)&3
if cu!=0{goto aD
}
a8=f
cz=T
aE:if uint32(ct)<3{aw=a8
a9=h
goto l
}
E=a8
F=cz+(e+ -8)
aF:cA=3
dX=int32(*_u8(a,uint32(F+cA)))
*_u8(a,uint32(E))=uint8(dX)
cB=1
cC=2
dY=int32(*_u8(a,uint32(F+cC)))
*_u8(a,uint32(E+cB))=uint8(dY)
dZ=int32(*_u8(a,uint32(F+cB)))
*_u8(a,uint32(E+cC))=uint8(dZ)
cD=E+cA
d0=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(cD))=uint8(d0)
cE=4
cF=E+cE
if cD!=U{E=cF
F=F-cE
goto aF
}
aw=cF
a9=h
l:cG=a9+1
if cG<8{g=aw
h=cG
goto ar
}
ba=aw-d
if uint32(ba)<46{bb=ba
cH=ba
goto i
}
bc=0
goto h
aG:if X!=0{goto aH
}
bX=2
aI:bY=0
aV= -1
r=bX
ao=base.B2i32(X!=bY)
s=bY
goto j
q:c2=int32(*_u8(a,uint32(b+1)))
c3=int32(*_u8(a,uint32(b)))
X=c2|c3
c4=int32(*_u8(a,uint32(b+3)))
c5=int32(*_u8(a,uint32(b+2)))
if c4|c5==0{goto aG
}
be= -1
if X!=0{goto aJ
}
bf=0
aK:aV=bf
r=ay
ao=be
s=base.B2i32(X==0)
goto j
aJ:bf=be
goto aK
s:aB=0
aC=e+ -5
aL:c8=int32(*_u8(a,uint32(aa+aC)))
*_u8(a,uint32(aB+d))=uint8(c8)
bi=1
ab=aB+bi
if az&3!=ab{aB=ab
aC=aC-bi
goto aL
}
bj=aa-ab
aD=ab+d
goto t
w:aG=0
aH=e+ -5
aM:dg=int32(*_u8(a,uint32(ae+aH)))
*_u8(a,uint32(aG+I))=uint8(dg)
bt=1
af=aG+bt
if aE&3!=af{aG=af
aH=aH-bt
goto aM
}
bu=ae-af
aI=af+I
goto x
A:aL=0
aM=e+ -5
aN:do=int32(*_u8(a,uint32(ai+aM)))
*_u8(a,uint32(aL+L))=uint8(do)
bE=1
aj=aL+bE
if aJ&3!=aj{aL=aj
aM=aM-bE
goto aN
}
bF=ai-aj
aN=aj+L
goto B
E:aQ=0
aR=e+ -5
aO:dw=int32(*_u8(a,uint32(am+aR)))
*_u8(a,uint32(aQ+P))=uint8(dw)
bP=1
an=aQ+bP
if aO&3!=an{aQ=an
aR=aR-bP
goto aO
}
bQ=am-an
aS=an+P
goto F
aH:bX=1
goto aI
N:dD=base.B2i32(uint32(s)<uint32(r))
if uint32(s)<uint32(r){goto aP
}
bZ=s
aQ:if uint32(s)<uint32(r){goto aR
}
b0=aV
aS:t=bZ
aW=b0
u=0
ap= -1
goto Q
aP:bZ=r
goto aQ
aR:b0=ao
goto aS
O:b1=2
goto P
R:dG=base.B2i32(uint32(t)<uint32(u))
if uint32(t)<uint32(u){goto aT
}
b2=t
aU:if uint32(t)<uint32(u){goto aV
}
b3=aW
aW:v=b2
aX=b3
w=0
aq= -1
goto U
aT:b2=u
goto aU
aV:b3=ap
goto aW
S:b4=3
goto T
V:dJ=base.B2i32(uint32(v)<uint32(w))
if uint32(v)<uint32(w){goto aX
}
b5=v
aY:if uint32(v)<uint32(w){goto aZ
}
b6=aX
a0:x=b5
aY=b6
y=0
ar= -1
goto Y
aX:b5=w
goto aY
aZ:b6=aq
goto a0
W:b7=4
goto X
Z:dM=base.B2i32(uint32(x)<uint32(y))
if uint32(x)<uint32(y){goto a1
}
b8=x
a2:if uint32(x)<uint32(y){goto a3
}
b9=aY
a4:z=b8
aZ=b9
A=0
as= -1
goto ac
a1:b8=y
goto a2
a3:b9=ar
goto a4
aa:ca=5
goto ab
ad:dP=base.B2i32(uint32(z)<uint32(A))
if uint32(z)<uint32(A){goto a5
}
cb=z
a6:if uint32(z)<uint32(A){goto a7
}
cc=aZ
a8:B=cb
a0=cc
C=0
at= -1
goto ag
a5:cb=A
goto a6
a7:cc=as
goto a8
ae:cd=6
goto af
ah:dS=base.B2i32(uint32(B)<uint32(C))
if uint32(B)<uint32(C){goto a9
}
ce=B
ba:if uint32(B)<uint32(C){goto bb
}
cf=a0
bc:R=ce
ch=cf
S=0
ci= -1
goto ak
a9:ce=C
goto ba
bb:cf=at
goto bc
ai:cg=7
goto aj
al:cj=ci
goto am
an:a1=S
goto ao
ap:au= -1
goto aq
as:dU=14906
*_u16(a,uint32(g))=uint16(dU)
aw=g+2
a9=ck-1
goto l
at:cm=a3|48
goto au
av:co=cn|48
goto aw
ax:T=2
U=f+1
goto c
ay:cp=a4|48
goto az
aA:T=3
U=f+2
goto c
aB:cs=cr|48
goto aC
aD:a5=f
a6=T
cv=cu
bd:dW=int32(*_u8(a,uint32(a6+(e+-5))))
*_u8(a,uint32(a5))=uint8(dW)
a7=1
cw=a5+a7
cx=a6-a7
cy=cv-a7
if cy!=0{a5=cw
a6=cx
cv=cy
goto bd
}
a8=cw
cz=cx
goto aE
L:base.MemoryCopy(m,ax,d,bb)
goto M
I:d2= *(*int32)(unsafe.Add(a,_consts[64]))
d3=Fn11970(m,d2,8647430,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto b
J:base.MemoryCopy(m,cI,c+16,V)
goto K
}
func Fn7982(m*base.Module,l0 int32,l1 int32){a:=m.M
var cJ,cK,cL,c,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX int32
var cY,cZ,c0,c1,ax,bd,b,ay,e,d,c2,c3,X,c4,c5,be int32
var bf,c6,Y,G,Z,az,bg,bh,c7,aA,aa,aB,aC,c8,bi,ab int32
var bj,aD,i,j,bk,bl,c9,da,bm,bn,db,dc,bo,bp,H,dd int32
var de,bq,I,ac,J,aE,ad,br,bs,df,aF,ae,aG,aH,dg,bt int32
var af,bu,aI,k,l,bv,dh,bw,bx,di,dj,by,dk,bz,bA,K int32
var dl,dm,bB,L,ag,N,aJ,ah,bC,bD,dn,aK,ai,aL,aM,do int32
var bE,aj,bF,aN,n,o,bG,dp,bH,bI,dq,dr,bJ,ds,bK,bL int32
var O,dt,du,bM,P,ak,Q,aO,al,bN,bO,dv,aP,am,aQ,aR int32
var dw,bP,an,bQ,aS,p,q,bR,dx,bS,bT,dy,dz,bU,dA,bV int32
var bW,aT,aU,bX,bY,aV,r,ao,s,dB,dC,dD,bZ,b0,b1,t int32
var aW,u,ap,dE,dF,dG,b2,b3,b4,v,aX,w,aq,dH,dI,dJ int32
var b5,b6,b7,x,aY,y,ar,dK,dL,dM,b8,b9,ca,z,aZ,A int32
var as,dN,dO,dP,cb,cc,cd,B,a0,C,at,dQ,dR,dS,ce,cf int32
var cg,R,ch,S,ci,dT,cj,a1,au,ck,g,h,dU,dV,f,a2 int32
var cl,D,av,a3,cm,cn,co,a4,cp,cq,cr,cs,T,U,ct,cu int32
var a5,a6,cv,dW,a7,cw,cx,cy,a8,cz,E,F,cA,dX,cB,cC int32
var dY,dZ,cD,d0,cE,cF,aw,a9,cG,ba,bb,cH,d1,bc,d2,d3 int32
var d4,V,W,d5,cI,d6 int32
var d7,d8 int64
_,_,_,_,_,_,_,_=dD,dG,dJ,dM,dP,dS,dT,d3
cJ=m.G0
cK=m.G4
if cJ-cK<65536{goto m
}
cL=m.G0
c=cL-112
m.G0=c
cM= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+12)=c+96
*_i32(a,uint32(c)+8)=c+100
*_i32(a,uint32(c)+4)=c+104
*_i32(a,uint32(c))=c+108
cN=Fn11538(m,cM,8549570,c)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN== -1{goto n
}
cR= *_i32(a,uint32(c)+96)
if cR!=32{goto o
}
cU= *_i32(a,uint32(c)+108)
cV= *_i32(a,uint32(c)+104)
cW=Fn37033(m,c+80,cU,cV)
a=m.M
if cW!=0{goto p
}
cZ= *_i32(a,uint32(c)+100)
c0= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[c0].(func(*base.Module,int32,int32,int32))(m,c- -64,c+80,cZ)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
ax=c+16
bd= -64
b=c-bd
ay=0
e=m.G0
d=e+bd
d7= *_i64(a,uint32(b))
d8=int64(*_u32(a,uint32(b+8)))
if d7|(d8^4294901760)!=0{goto q
}
c6=int32(*_u8(a,uint32(b+12)))
Y=c6
G=ay
Z=d
az=1
r:bg=10
bh=base.I32_div_u_s(Y,bg)
c7=Y-bh*bg|48
*_u8(a,uint32(G+(e+-4)))=uint8(c7)
aA=1
aa=G+aA
if 9<uint32(Y){Y=bh
G=aa
Z=Z+aA
az=az+aA
goto r
}
if 2147483646<uint32(G){H=d
goto d
}
if(Z+1)&3!=0{goto s
}
bj=aa
aD=d
t:if uint32(G)<3{H=aD
goto d
}
i=bj+d+56
j=aD
u:bk=3
bl=j+bk
c9=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(bl))=uint8(c9)
da=int32(*_u8(a,uint32(i+bk)))
*_u8(a,uint32(j))=uint8(da)
bm=1
bn=2
db=int32(*_u8(a,uint32(i+bn)))
*_u8(a,uint32(j+bm))=uint8(db)
dc=int32(*_u8(a,uint32(i+bm)))
*_u8(a,uint32(j+bn))=uint8(dc)
bo=4
bp=j+bo
if bl!=Z{i=i-bo
j=bp
goto u
}
H=bp
d:dd=46
*_u8(a,uint32(H))=uint8(dd)
de=int32(*_u8(a,uint32(b+13)))
bq=1
I=H+bq
ac=de
J=0
aE=bq
ad=I
v:br=10
bs=base.I32_div_u_s(ac,br)
df=ac-bs*br|48
*_u8(a,uint32(J+(e+-4)))=uint8(df)
aF=1
ae=J+aF
if 9<uint32(ac){ac=bs
J=ae
aE=aE+aF
ad=ad+aF
goto v
}
if 2147483646<uint32(J){K=I
goto e
}
if(ad-H)&3!=0{goto w
}
bu=ae
aI=I
x:if uint32(J)<3{K=aI
goto e
}
k=bu+d+56
l=aI
y:bv=3
dh=int32(*_u8(a,uint32(k+bv)))
*_u8(a,uint32(l))=uint8(dh)
bw=1
bx=2
di=int32(*_u8(a,uint32(k+bx)))
*_u8(a,uint32(l+bw))=uint8(di)
dj=int32(*_u8(a,uint32(k+bw)))
*_u8(a,uint32(l+bx))=uint8(dj)
by=l+bv
dk=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(by))=uint8(dk)
bz=4
bA=l+bz
if by!=ad{k=k-bz
l=bA
goto y
}
K=bA
e:dl=46
*_u8(a,uint32(K))=uint8(dl)
dm=int32(*_u8(a,uint32(b+14)))
bB=1
L=K+bB
ag=dm
N=0
aJ=bB
ah=L
z:bC=10
bD=base.I32_div_u_s(ag,bC)
dn=ag-bD*bC|48
*_u8(a,uint32(N+(e+-4)))=uint8(dn)
aK=1
ai=N+aK
if 9<uint32(ag){ag=bD
N=ai
aJ=aJ+aK
ah=ah+aK
goto z
}
if 2147483646<uint32(N){O=L
goto f
}
if(ah-K)&3!=0{goto A
}
bF=ai
aN=L
B:if uint32(N)<3{O=aN
goto f
}
n=bF+d+56
o=aN
C:bG=3
dp=int32(*_u8(a,uint32(n+bG)))
*_u8(a,uint32(o))=uint8(dp)
bH=1
bI=2
dq=int32(*_u8(a,uint32(n+bI)))
*_u8(a,uint32(o+bH))=uint8(dq)
dr=int32(*_u8(a,uint32(n+bH)))
*_u8(a,uint32(o+bI))=uint8(dr)
bJ=o+bG
ds=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(bJ))=uint8(ds)
bK=4
bL=o+bK
if bJ!=ah{n=n-bK
o=bL
goto C
}
O=bL
f:dt=46
*_u8(a,uint32(O))=uint8(dt)
du=int32(*_u8(a,uint32(b+15)))
bM=1
P=O+bM
ak=du
Q=0
aO=bM
al=P
D:bN=10
bO=base.I32_div_u_s(ak,bN)
dv=ak-bO*bN|48
*_u8(a,uint32(Q+(e+-4)))=uint8(dv)
aP=1
am=Q+aP
if 9<uint32(ak){ak=bO
Q=am
aO=aO+aP
al=al+aP
goto D
}
if 2147483646<uint32(Q){aT=P
goto g
}
if(al-O)&3!=0{goto E
}
bQ=am
aS=P
F:if uint32(Q)<3{aT=aS
goto g
}
p=bQ+d+56
q=aS
G:bR=3
dx=int32(*_u8(a,uint32(p+bR)))
*_u8(a,uint32(q))=uint8(dx)
bS=1
bT=2
dy=int32(*_u8(a,uint32(p+bT)))
*_u8(a,uint32(q+bS))=uint8(dy)
dz=int32(*_u8(a,uint32(p+bS)))
*_u8(a,uint32(q+bT))=uint8(dz)
bU=q+bR
dA=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(bU))=uint8(dA)
bV=4
bW=q+bV
if al!=bU{p=p-bV
q=bW
goto G
}
aT=bW
g:aU=aT-d
if uint32(aU)<46{goto H
}
bc=0
h:if bc==0{goto I
}
V=Fn37997(m,c+16)
a=m.M
W=Fn11462(m,(V+28)&-8)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i32(a,uint32(W)+16)=V
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
cI=W+20
if V!=0{goto J
}
K: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=W
d6=0
*_u8(a,uint32(V+cI))=uint8(d6)
b:m.G0=c+112
return
m:base.Wasm_trap_unreachable()
for{}
a:return
n:cP= *(*int32)(unsafe.Add(a,_consts[39]))
Fn7880(m,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto b
o:cS= *(*int32)(unsafe.Add(a,_consts[64]))
Fn11514(m,cS,2,8837788,0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto b
p:cX= *(*int32)(unsafe.Add(a,_consts[64]))
Fn11514(m,cX,1,8545462,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto b
i:if bb!=0{goto L
}
M:d1=0
*_u8(a,uint32(ax+cH))=uint8(d1)
bc=ax
goto h
H:bb=aU+1
cH=aU
goto i
j:dB=int32(*_u8(a,uint32(b+5)))
dC=int32(*_u8(a,uint32(b+4)))
if dB|dC!=0{goto N
}
if ao<0{goto O
}
b1=ao
P:t=s
aW=aV
u=r+1
ap=b1
Q:dE=int32(*_u8(a,uint32(b+7)))
dF=int32(*_u8(a,uint32(b+6)))
if dE|dF!=0{goto R
}
if ap<0{goto S
}
b4=ap
T:v=t
aX=aW
w=u+1
aq=b4
U:dH=int32(*_u8(a,uint32(b+9)))
dI=int32(*_u8(a,uint32(b+8)))
if dH|dI!=0{goto V
}
if aq<0{goto W
}
b7=aq
X:x=v
aY=aX
y=w+1
ar=b7
Y:dK=int32(*_u8(a,uint32(b+11)))
dL=int32(*_u8(a,uint32(b+10)))
if dK|dL!=0{goto Z
}
if ar<0{goto aa
}
ca=ar
ab:z=x
aZ=aY
A=y+1
as=ca
ac:dN=int32(*_u8(a,uint32(b+13)))
dO=int32(*_u8(a,uint32(b+12)))
if dN|dO!=0{goto ad
}
if as<0{goto ae
}
cd=as
af:B=z
a0=aZ
C=A+1
at=cd
ag:dQ=int32(*_u8(a,uint32(b+15)))
dR=int32(*_u8(a,uint32(b+14)))
if dQ|dR!=0{goto ah
}
if at<0{goto ai
}
cg=at
aj:R=B
ch=a0
S=C+1
ci=cg
ak:dT=base.B2i32(uint32(R)<uint32(S))
if uint32(R)<uint32(S){goto al
}
cj=ch
am:if uint32(R)<uint32(S){goto an
}
a1=R
ao:if uint32(a1)<2{goto ap
}
au=cj
aq:ck=au+a1
g=d
h=ay
ar:if au==h{goto as
}
if h==0{f=g
goto k
}
if base.B2i32(h==ck)&base.B2i32(0<=au)!=0{f=g
goto k
}
dV=58
*_u8(a,uint32(g))=uint8(dV)
f=g+1
k:a2=1
cl=b+h<<(uint(a2)%32)
D=int32(*_u8(a,uint32(cl)))
av=int32(*_u8(a,uint32(cl+a2)))
a3=av&15
if uint32(a3)<10{goto at
}
cm=a3+87
au: *_u8(a,uint32(d)+60)=uint8(cm)
if uint32(av|D<<8)<16{T=a2
U=f
goto c
}
cn=int32(uint32(av)>>4)
if uint32(av)<160{goto av
}
co=cn+87
aw: *_u8(a,uint32(d)+61)=uint8(co)
if D==0{goto ax
}
a4=D&15
if uint32(a4)<10{goto ay
}
cp=a4+87
az: *_u8(a,uint32(d)+62)=uint8(cp)
if uint32(D)<16{goto aA
}
cq=4
cr=int32(uint32(D)>>(uint(cq)%32))
if uint32(D)<160{goto aB
}
cs=cr+87
aC: *_u8(a,uint32(d)+63)=uint8(cs)
T=cq
U=f+3
c:ct=U-f
cu=(ct+1)&3
if cu!=0{goto aD
}
a8=f
cz=T
aE:if uint32(ct)<3{aw=a8
a9=h
goto l
}
E=a8
F=cz+(e+ -8)
aF:cA=3
dX=int32(*_u8(a,uint32(F+cA)))
*_u8(a,uint32(E))=uint8(dX)
cB=1
cC=2
dY=int32(*_u8(a,uint32(F+cC)))
*_u8(a,uint32(E+cB))=uint8(dY)
dZ=int32(*_u8(a,uint32(F+cB)))
*_u8(a,uint32(E+cC))=uint8(dZ)
cD=E+cA
d0=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(cD))=uint8(d0)
cE=4
cF=E+cE
if cD!=U{E=cF
F=F-cE
goto aF
}
aw=cF
a9=h
l:cG=a9+1
if cG<8{g=aw
h=cG
goto ar
}
ba=aw-d
if uint32(ba)<46{bb=ba
cH=ba
goto i
}
bc=0
goto h
aG:if X!=0{goto aH
}
bX=2
aI:bY=0
aV= -1
r=bX
ao=base.B2i32(X!=bY)
s=bY
goto j
q:c2=int32(*_u8(a,uint32(b+1)))
c3=int32(*_u8(a,uint32(b)))
X=c2|c3
c4=int32(*_u8(a,uint32(b+3)))
c5=int32(*_u8(a,uint32(b+2)))
if c4|c5==0{goto aG
}
be= -1
if X!=0{goto aJ
}
bf=0
aK:aV=bf
r=ay
ao=be
s=base.B2i32(X==0)
goto j
aJ:bf=be
goto aK
s:aB=0
aC=e+ -5
aL:c8=int32(*_u8(a,uint32(aa+aC)))
*_u8(a,uint32(aB+d))=uint8(c8)
bi=1
ab=aB+bi
if az&3!=ab{aB=ab
aC=aC-bi
goto aL
}
bj=aa-ab
aD=ab+d
goto t
w:aG=0
aH=e+ -5
aM:dg=int32(*_u8(a,uint32(ae+aH)))
*_u8(a,uint32(aG+I))=uint8(dg)
bt=1
af=aG+bt
if aE&3!=af{aG=af
aH=aH-bt
goto aM
}
bu=ae-af
aI=af+I
goto x
A:aL=0
aM=e+ -5
aN:do=int32(*_u8(a,uint32(ai+aM)))
*_u8(a,uint32(aL+L))=uint8(do)
bE=1
aj=aL+bE
if aJ&3!=aj{aL=aj
aM=aM-bE
goto aN
}
bF=ai-aj
aN=aj+L
goto B
E:aQ=0
aR=e+ -5
aO:dw=int32(*_u8(a,uint32(am+aR)))
*_u8(a,uint32(aQ+P))=uint8(dw)
bP=1
an=aQ+bP
if aO&3!=an{aQ=an
aR=aR-bP
goto aO
}
bQ=am-an
aS=an+P
goto F
aH:bX=1
goto aI
N:dD=base.B2i32(uint32(s)<uint32(r))
if uint32(s)<uint32(r){goto aP
}
bZ=s
aQ:if uint32(s)<uint32(r){goto aR
}
b0=aV
aS:t=bZ
aW=b0
u=0
ap= -1
goto Q
aP:bZ=r
goto aQ
aR:b0=ao
goto aS
O:b1=2
goto P
R:dG=base.B2i32(uint32(t)<uint32(u))
if uint32(t)<uint32(u){goto aT
}
b2=t
aU:if uint32(t)<uint32(u){goto aV
}
b3=aW
aW:v=b2
aX=b3
w=0
aq= -1
goto U
aT:b2=u
goto aU
aV:b3=ap
goto aW
S:b4=3
goto T
V:dJ=base.B2i32(uint32(v)<uint32(w))
if uint32(v)<uint32(w){goto aX
}
b5=v
aY:if uint32(v)<uint32(w){goto aZ
}
b6=aX
a0:x=b5
aY=b6
y=0
ar= -1
goto Y
aX:b5=w
goto aY
aZ:b6=aq
goto a0
W:b7=4
goto X
Z:dM=base.B2i32(uint32(x)<uint32(y))
if uint32(x)<uint32(y){goto a1
}
b8=x
a2:if uint32(x)<uint32(y){goto a3
}
b9=aY
a4:z=b8
aZ=b9
A=0
as= -1
goto ac
a1:b8=y
goto a2
a3:b9=ar
goto a4
aa:ca=5
goto ab
ad:dP=base.B2i32(uint32(z)<uint32(A))
if uint32(z)<uint32(A){goto a5
}
cb=z
a6:if uint32(z)<uint32(A){goto a7
}
cc=aZ
a8:B=cb
a0=cc
C=0
at= -1
goto ag
a5:cb=A
goto a6
a7:cc=as
goto a8
ae:cd=6
goto af
ah:dS=base.B2i32(uint32(B)<uint32(C))
if uint32(B)<uint32(C){goto a9
}
ce=B
ba:if uint32(B)<uint32(C){goto bb
}
cf=a0
bc:R=ce
ch=cf
S=0
ci= -1
goto ak
a9:ce=C
goto ba
bb:cf=at
goto bc
ai:cg=7
goto aj
al:cj=ci
goto am
an:a1=S
goto ao
ap:au= -1
goto aq
as:dU=14906
*_u16(a,uint32(g))=uint16(dU)
aw=g+2
a9=ck-1
goto l
at:cm=a3|48
goto au
av:co=cn|48
goto aw
ax:T=2
U=f+1
goto c
ay:cp=a4|48
goto az
aA:T=3
U=f+2
goto c
aB:cs=cr|48
goto aC
aD:a5=f
a6=T
cv=cu
bd:dW=int32(*_u8(a,uint32(a6+(e+-5))))
*_u8(a,uint32(a5))=uint8(dW)
a7=1
cw=a5+a7
cx=a6-a7
cy=cv-a7
if cy!=0{a5=cw
a6=cx
cv=cy
goto bd
}
a8=cw
cz=cx
goto aE
L:base.MemoryCopy(m,ax,d,bb)
goto M
I:d2= *(*int32)(unsafe.Add(a,_consts[64]))
d3=Fn11970(m,d2,8647430,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto b
J:base.MemoryCopy(m,cI,c+16,V)
goto K
}
func Fn8280(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,B,C,D,E,f,F,e,G,b,H,g,I,n int32
var J,K,L,N,o,O,c,p,q,r,P,h,s,t,Q,u int32
var R,S,T,U,V,v,w,d int32
var x,y,i,z,A,W int64
_,_,_=K,S,U
j=0
k=l0-32
l= *_i32(a,uint32(l0)+24)
if l==j{goto f
}
f=l
g:x= *_i64(a,uint32(k))
if x!=0{e=f
i=x
goto d
}
if f==0{d=j
goto a
}
F= *_i32(a,uint32(f)+24)
if F==0{d=j
goto a
}
e=f
i=0
d:G= *_i32(a,uint32(l0-24))
b=Fn13257(m,base.I32_wrap_i64(i))
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if l1==5{goto e
}
if i<=0{goto e
}
g=G
z=i
h:I=int32(*_u8(a,uint32(g+9)))
if I!=0{goto i
}
j:K=Fn13301(m,b,g)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
A=z-1
if A!=0{g=g+16
z=A
goto h
}
e:if e==0{d=b
goto a
}
N= *_i32(a,uint32(e)+24)
if N==0{d=b
goto a
}
o= *_i32(a,uint32(e)+20)
if o==0{d=b
goto a
}
O= *_i32(a,uint32(e)+16)
c=O
p=o<<5
k:q=int32(*_u8(a,uint32(c+8)))
if q==12{goto l
}
h=c
s=q
m:if s&255==0{goto c
}
t= *_i32(a,uint32(c+24))
W= *_i64(a,uint32(c+16))
Q=int32(*_u8(a,uint32(h)+9))
if Q!=0{goto n
}
o:if t!=0{goto p
}
U=Fn13303(m,b,W,h)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
c:v=32
w=p-v
if w!=0{c=c+v
p=w
goto k
}
d=b
a:return d
q:y= *_i64(a,uint32(k))
if y==0{d=j
goto a
}
e=0
i=y
goto d
f:B= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(B)+24)
if C==0{goto q
}
D=Fn13540(m,l0)
a=m.M
E=m.ExcPending
if E==0{f=D
goto g
}
b:return 0
i:n= *_i32(a,uint32(g))
J= *_i32(a,uint32(n))
*_i32(a,uint32(n))=J+1
goto j
l:r= *_i32(a,uint32(c))
P=int32(*_u8(a,uint32(r)+8))
h=r
s=P
goto m
n:u= *_i32(a,uint32(h))
R= *_i32(a,uint32(u))
*_i32(a,uint32(u))=R+1
goto o
p:S=Fn13285(m,b,t,h)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
goto c
goto c
}
func Fn8493(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,b,r,K,L,N,d,s,O,P,t,Q,u,R,v,w int32
var i,S,x,o,e,f,y,T,U,z,V,A,W,B,C,j int32
var X,D,p,g,Y,Z,aa,ab,ac,k,ad,ae,af,ag,E,ah int32
var ai,c,h,F,G,aj,ak,al,am,an,ao,H,ap,aq,q,I int32
var ar,as int32
var l,at,au,n,av,aw int64
_,_,_=ab,af,al
J=m.G0
b=J-16
m.G0=b
r= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
L=Fn11538(m,K,8835491,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L== -1{goto b
}
d= *_i32(a,uint32(b)+12)
l=0
s=0
O=int32(*_u8(a,uint32(d)+8))
if O&4!=0{goto k
}
u= *_i32(a,uint32(d)+16)
R= *_i32(a,uint32(d)+12)
v= *_i32(a,uint32(u+(R|base.I32_wrap_i64(l))<<2))
if v== -1{o=s
goto c
}
w=v
l:i=w+u
au= *_i64(a,uint32(i)+16)
if au!=l{goto f
}
S= *_i32(a,uint32(i)+24)
if S!=0{goto f
}
e=i
g:f= *_i32(a,uint32(b)+12)
n=1
y=0
T=int32(*_u8(a,uint32(f)+8))
if T&4!=0{goto m
}
A= *_i32(a,uint32(f)+16)
W= *_i32(a,uint32(f)+12)
B= *_i32(a,uint32(A+(W|base.I32_wrap_i64(n))<<2))
if B== -1{p=y
goto d
}
C=B
n:j=C+A
aw= *_i64(a,uint32(j)+16)
if aw!=n{goto h
}
X= *_i32(a,uint32(j)+24)
if X!=0{goto h
}
g=j
i:if e==0{goto e
}
if g==0{goto e
}
Y=int32(*_u8(a,uint32(e)+8))
if Y!=7{goto e
}
Z=int32(*_u8(a,uint32(g)+8))
if Z==7{goto o
}
e:aa= *(*int32)(unsafe.Add(a,_consts[68]))
ab=Fn11970(m,aa,9145576,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:m.G0=b+16
return
a:return
c:e=o
goto g
k:at=int64(*_u32(a,uint32(d)+20))
if uint64(l)<uint64(at){goto p
}
q:e=0
goto g
p:P= *_i32(a,uint32(d)+16)
t=P+base.I32_wrap_i64(l)<<4
Q=int32(*_u8(a,uint32(t)+8))
if Q!=0{o=t
goto c
}
goto q
r:o=s
goto c
f:x= *_i32(a,uint32(i)+12)
if x!= -1{w=x
goto l
}
goto r
d:g=p
goto i
m:av=int64(*_u32(a,uint32(f)+20))
if uint64(n)<uint64(av){goto s
}
t:g=0
goto i
s:U= *_i32(a,uint32(f)+16)
z=U+base.I32_wrap_i64(n)<<4
V=int32(*_u8(a,uint32(z)+8))
if V!=0{p=z
goto d
}
goto t
u:p=y
goto d
h:D= *_i32(a,uint32(j)+12)
if D!= -1{C=D
goto n
}
goto u
o:k= *_i32(a,uint32(e))
ad=int32(*_u8(a,uint32(k)+24))
if ad&1!=0{goto v
}
E= *_i32(a,uint32(k)+20)
if E!=0{goto w
}
x:ar= *_i32(a,uint32(g))
Fn11546(m,r,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
v:ae= *(*int32)(unsafe.Add(a,_consts[68]))
af=Fn11970(m,ae,8538348,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
w:ah= *_i32(a,uint32(k)+8)
ai= *_i32(a,uint32(k)+16)
c=ai
h=0
F=E
y:G=int32(*_u8(a,uint32(c+8)))
if G==0{q=h
goto j
}
if h==0{q=c
goto j
}
aj=int32(*_u8(a,uint32(h)+8))
if aj!=8{goto z
}
an= *_i32(a,uint32(h))
if G==10{goto A
}
H=c
B:ap=Fn8469(m,r-88,an,H)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{goto b
}
q=0
j:I=F-1
if I!=0{c=c+(32-ah<<2&16)
h=q
F=I
goto y
}
goto x
z:ak= *(*int32)(unsafe.Add(a,_consts[68]))
al=Fn11970(m,ak,8414474,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
A:ao= *_i32(a,uint32(c))
H=ao+8
goto B
}
func Fn8565(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,n,o,p,q,c,r,g,s,t,u,d,v,w,x int32
var y,z,A,B,h,C,D,i int32
var E,F,G,H,I,J,e,j,K,L,f,k int64
_,_=p,x
l=m.G0
b=l-48
m.G0=b
E= *_i64(a,uint32(l1))
n= *_i32(a,uint32(l1)+8)
F= *_i64(a,uint32(l0))
o= *_i32(a,uint32(l0)+8)
*(*int32)(unsafe.Add(a,_consts[69]))=2
*(*int32)(unsafe.Add(a,_consts[70]))=b
*(*int32)(unsafe.Add(a,_consts[71]))=b+16
*_i32(a,uint32(b)+24)=o
*_i64(a,uint32(b)+16)=F
*_i32(a,uint32(b)+40)=n
*_i64(a,uint32(b)+32)=E
p=Fn12021(m,28000792,28000840)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=int32(*_u8(a,uint32(b)+8))
if c&254!=2{h=c
goto b
}
r=int32(*(*uint8)(unsafe.Add(a,_consts[72])))
if r==0{goto c
}
d=c
d:if d&255!=2{h=d
goto b
}
v= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=v
G= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+16)=G
w= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+40)=w
H= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+32)=H
x=Fn12021(m,28000792,28000840)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(b)+8))
if z==4{goto e
}
J=Fn13641(m,b,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn13803(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=J
f:j=0
i=base.B2i32(e<j)-base.B2i32(j<e)
g:m.G0=b+48
return i
a:return 0
b:if h&255==4{goto h
}
L=Fn13641(m,b,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn13803(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=L
i:k=0
i=base.B2i32(k<f)-base.B2i32(f<k)
goto g
c:g=0
Fn10898(m,g,8192,8698587,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=1
*(*uint8)(unsafe.Add(a,_consts[72]))=uint8(t)
u=int32(*_u8(a,uint32(b)+8))
d=u
goto d
e:I= *_i64(a,uint32(b))
e=I
goto f
h:K= *_i64(a,uint32(b))
f=K
goto i
}
func Fn8597(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,j,l,x,n,o,p,q,y,z,b,A,d,B,C,D int32
var E,F,G,k,H,r,c,s,I,t,J,K,L,N,u,O int32
var v,P,w,Q,R,f,g,h,i,S int32
var T int64
e=0
j= *_i32(a,uint32(l0)+28)
if j==e{goto e
}
n=l0+48
o=1
p=6
q=9
y=int32(*_u8(a,uint32(l0)+56))
if y==10{goto f
}
b=n
g:A=int32(*_u8(a,uint32(b)+8))
if A!=7{f=b
g=q
h=p
i=o
goto a
}
d= *_i32(a,uint32(b))
B= *_i32(a,uint32(d))
if uint32(B)<2{goto c
}
C=Fn13279(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=C
E=int32(*_u8(a,uint32(d)+4))
if E&64!=0{goto c
}
F= *_i32(a,uint32(d))
*_i32(a,uint32(d))=F-1
G=int32(*_u8(a,uint32(b)+8))
if G!=7{f=b
g=q
h=p
i=o
goto a
}
c:k=j-1
H=int32(*_u8(a,uint32(l0)+27))
if H&8!=0{goto h
}
if k==0{goto d
}
c=l0- -64
s=k
i:I=int32(*_u8(a,uint32(c+9)))
if I!=0{goto j
}
k:K= *_i32(a,uint32(b))
L=Fn13301(m,K,c)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L!=0{goto l
}
O=int32(*_u8(a,uint32(c+9)))
if O!=0{goto m
}
n:w=0
Fn13876(m,w,9067687,w)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
return
a:Fn11503(m,g,i,0,h,f)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
return
e:l=1
Fn11502(m,l,-1)
a=m.M
x=m.ExcPending
if x==0{f=e
g=l
h=e
i=e
goto a
}
b:return
f:z= *_i32(a,uint32(n))
b=z+8
goto g
h:if k!=0{goto o
}
r=1
p:f=b
g=10
h=0
i=r
goto a
o:r=j
goto p
d:R= *_i32(a,uint32(b))
T=int64(*_u32(a,uint32(R)+24))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=T
return
j:t= *_i32(a,uint32(c))
J= *_i32(a,uint32(t))
*_i32(a,uint32(t))=J+1
goto k
l:u=s-1
if u==0{goto d
}
c=c+16
s=u
goto i
m:v= *_i32(a,uint32(c))
P= *_i32(a,uint32(v))
*_i32(a,uint32(v))=P-1
goto n
}
func Fn8706(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,t,b,u,f,v,c,w,g,x,y,d,z,h,A,B int32
var i,j,k,l,n,o,C,D,E,p,q,F,G,H,I,J int32
var K int32
var L,N,r,s,O,P int64
e=0
t=m.G0
b=t-48
m.G0=b
u= *_i32(a,uint32(l0)+28)
if u!=2{goto d
}
c=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==4{goto e
}
g=1
x=Fn11526(m,c,b+40,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{i=c
j=g
goto f
}
g:d=l0- -64
z=int32(*_u8(a,uint32(l0)+72))
if z==4{goto h
}
h=2
A=Fn11526(m,d,b+32,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto c
}
i=d
j=h
f:k=i
l=j
n=9
i:o=0
Fn11503(m,n,l,o,o,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+48
return
c:r= *_i64(a,uint32(b)+40)
if r<0{goto j
}
s= *_i64(a,uint32(b)+32)
if s<0{goto k
}
*_u32(a,uint32(b)+24)=uint32(s)
*_i64(a,uint32(b)+16)=r
p=Fn37735(m,b+16)
a=m.M
if p!=0{goto l
}
q=0
m:if q==0{goto n
}
F= *(*int32)(unsafe.Add(a,_consts[13]))
switch F-27{case 0:goto o
case 1:goto p
default:}
*_i32(a,uint32(l1)+8)=2
goto b
d:f=2
Fn11502(m,f,f)
a=m.M
v=m.ExcPending
if v==0{k=e
l=e
n=1
goto i
}
a:return
e:L= *_i64(a,uint32(c))
*_i64(a,uint32(b)+40)=L
goto g
h:N= *_i64(a,uint32(d))
*_i64(a,uint32(b)+32)=N
goto c
j:Fn11511(m,1,9434711,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
k:Fn11511(m,2,9434711,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
l: *(*int32)(unsafe.Add(a,_consts[13]))=p
q= -1
goto m
n: *_i32(a,uint32(l1)+8)=3
goto b
p:Fn13880(m,8876682,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
o:G=Fn13254(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=G
O= *_i64(a,uint32(b))
Fn11550(m,l1,8599886,7,O)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
P=int64(*_i32(a,uint32(b)+8))
Fn11550(m,l1,8599656,11,P)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
goto b
}
func Fn9248(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,c,h,s,i,t,f,u,j,v,w,k,l,n,o,x int32
var y,g,z,d,e,A,p,B int32
var q,C,b int64
r=m.G0
c=r-16
m.G0=c
h=1
s= *_i32(a,uint32(l0)+28)
if s!=h{goto e
}
f=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==4{goto f
}
j=1
v=Fn11526(m,f,c+8,j)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v!=0{goto g
}
k=j
l=f
n=9
h:o=0
Fn11503(m,n,k,o,o,l)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c:m.G0=c+16
return
d:if uint64(b-131072)<45{goto a
}
if b<=262158{goto i
}
if uint64(b-327680)<4{goto a
}
if b==262159{goto a
}
j: *_i64(a,uint32(c))=b
Fn10898(m,0,2,9019430,c)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto c
g:C= *_i64(a,uint32(c)+8)
b=C
goto d
e:i=1
Fn11502(m,i,i)
a=m.M
t=m.ExcPending
if t==0{k=0
l=0
n=h
goto h
}
b:return
f:q= *_i64(a,uint32(f))
*_i64(a,uint32(c)+8)=q
b=q
goto d
a:g=Fn14221(m,base.I32_wrap_i64(b))
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if g==0{goto k
}
d=Fn37997(m,g)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
p=e+20
if d!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
B=0
*_u8(a,uint32(d+p))=uint8(B)
goto c
i:if uint64(b-131118)<4{goto a
}
if uint64(b-65536)<2{goto a
}
if b!=14{goto j
}
goto a
k: *_i32(a,uint32(l1)+8)=2
goto c
l:base.MemoryCopy(m,p,g,d)
goto m
}
func Fn9357(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,F,o,G,p,h,H,I,q,r,J,s,t,u,v,K int32
var i,w,j,b,L,e,d,k,x,f,y,N,z,A,B,g int32
var C,D,O,P,l,c,Q,R,S,E int32
n=1
F= *_i32(a,uint32(l0)+28)
if F!=n{goto c
}
h=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==6{goto d
}
q=1
r=Fn11520(m,h,q)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if r!=0{i=r
goto b
}
s=q
t=9
u=h
v=4
e:Fn11503(m,t,s,0,v,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
b:w=0
j= *_i32(a,uint32(i)+16)
b=Fn11465(m,j,2,24)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
e=b+20
if j!=0{goto f
}
P=0
*_u8(a,uint32(e))=uint8(P)
l=w
g:c=Fn11467(m,b,1,l,24)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i64(a,uint32(c)+8)=0
*_i32(a,uint32(c)+16)=l
R= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=R& -513
*_i32(a,uint32(l1))=c
S= *_i32(a,uint32(c)+4)
if S&64!=0{goto h
}
E=262
i: *_i32(a,uint32(l1)+8)=E
return
c:o=1
Fn11502(m,o,o)
a=m.M
G=m.ExcPending
if G==0{p=0
s=p
t=n
u=0
v=p
goto e
}
a:return
d:I= *_i32(a,uint32(h))
i=I
goto b
f:d=w
k=i+20
x=j
j:f=int32(*_i8(a,uint32(k)))
if 0<=f{goto k
}
y=192
N=int32(uint32(f&y)>>6)|y
*_u8(a,uint32(d+e))=uint8(N)
z=f&191
A=2
B=d+1
l: *_u8(a,uint32(B+e))=uint8(z)
g=d+A
*_i32(a,uint32(b)+16)=g
C=1
D=x-C
if D!=0{d=g
k=k+C
x=D
goto j
}
O=0
*_u8(a,uint32(g+e))=uint8(O)
l=g
goto g
k:z=f
A=1
B=d
goto l
h:E=6
goto i
}
func Fn9541(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,g,e,C,h,r,i,s,j,k,t,u,v,w,D,E int32
var b,c,d,F,x,G,H,l,I,n,y,J,K,o,z,L int32
var f,p,A,N,q int32
if l1==0{goto d
}
B= *_i32(a,uint32(l1)+12)
g=B
e: *_i32(a,uint32(l2))=g
switch g{case 0:goto f
case 1:goto g
default:}
z= *_i32(a,uint32(l0))
if l1==0{goto h
}
L= *_i32(a,uint32(l1))
f=L
i:p=0
if z==p{q=p
goto b
}
if uint32(f)<104{goto j
}
A=0
k:if A==0{q=p
goto b
}
N= *_i32(a,uint32(z+f<<2)+72)
q=N
b:return q
d:g= -1
goto e
g:l= *_i32(a,uint32(l0))
if l1==0{goto l
}
I= *_i32(a,uint32(l1))
n=I
m:y=0
if l==y{o=y
goto c
}
if n==13{goto n
}
K= *_i32(a,uint32(l+n<<2)+72)
o=K
c:return o
f:e= *_i32(a,uint32(l0))
if l1==0{goto o
}
C= *_i32(a,uint32(l1))
h=C
p:r=0
if e==r{b=r
goto a
}
if h==13{goto q
}
E= *_i32(a,uint32(e+h<<2)+72)
b=E
a:if b!=0{goto r
}
H= *(*int32)(unsafe.Add(a,_consts[48]))
return H
o:h=104
goto p
q:i= *_i32(a,uint32(e)+128)
if i==5{D= *_i32(a,uint32(e)+124)
b=D
goto a
}
s= *(*int32)(unsafe.Add(a,_consts[73]))
if s!=0{goto s
}
w=0
t:b=w
goto a
s:j=0
k=s
u:t=j+1
u= *_i32(a,uint32(k))
if uint32(i)<=uint32(j){goto v
}
if u!=0{j=t
k=k+48
goto u
}
v:if i+1==t{goto w
}
v=0
x:w=v
goto t
w:v=u
goto x
r:c=Fn37997(m,b)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto y
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
x=d+20
if c!=0{goto z
}
A:G=0
*_u8(a,uint32(c+x))=uint8(G)
return d
y:return 0
z:base.MemoryCopy(m,x,b,c)
goto A
l:n=104
goto m
n:J= *_i32(a,uint32(l)+128)
o=J
goto c
h:f=104
goto i
j:A=f<<5+24002304
goto k
}
func Fn9764(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,n,o,p,q,r,d,s,t,u,e,v,w,c,x,y int32
var z,f,b,g,h,A,B,C,D,E,i,F,G,H,j,I int32
var J,K,L int32
var k int64
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
if l1&1!=0{goto e
}
f:if l1&2!=0{goto g
}
h:if l1&4==0{goto b
}
e= *_i32(a,uint32(l0)+32)
if e!=0{goto i
}
c= *_i32(a,uint32(l0)+16)
if c==0{goto b
}
x= *_i32(a,uint32(l0)+20)
if x!=c{goto j
}
k: *_i64(a,uint32(l0)+16)=0
b:if l1&8!=0{goto l
}
m:if l1&16!=0{goto n
}
o:if l1&32!=0{goto p
}
q:L=m.G0
m.G0=L+32
return
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l2)+16)
m.T0[q].(func(*base.Module,int32,int32))(m,l2,p)
a=m.M
r=m.ExcPending
if r==0{*_i64(a,uint32(l0))=0
goto f
}
a:return
g:d= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(l0)+12)
if d!=s{goto r
}
s: *_i64(a,uint32(l0)+8)=0
goto h
r:t= *_i32(a,uint32(l2)+16)
m.T0[t].(func(*base.Module,int32,int32))(m,l2,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto s
i:v= *_i32(a,uint32(l2)+16)
m.T0[v].(func(*base.Module,int32,int32))(m,l2,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k=0
*_i64(a,uint32(l0)+16)=k
*_i64(a,uint32(l0)+32)=k
goto b
j:y= *_i32(a,uint32(l2)+16)
m.T0[y].(func(*base.Module,int32,int32))(m,l2,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto k
l:f= *_i32(a,uint32(l0)+48)
if f!=0{goto t
}
u: *_i64(a,uint32(l0)+48)=0
goto m
t:b=f
v:g= *_i32(a,uint32(b)+8)
h= *_i32(a,uint32(b))
A= *_i32(a,uint32(b)+4)
if uint32(h)<uint32(A){goto w
}
x:D= *_i32(a,uint32(l2)+16)
m.T0[D].(func(*base.Module,int32,int32))(m,l2,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if g!=0{b=g
goto v
}
goto u
w:B= *_i32(a,uint32(l2)+16)
m.T0[B].(func(*base.Module,int32,int32))(m,l2,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto x
n:i= *_i32(a,uint32(l0)+56)
F= *_i32(a,uint32(l0)+60)
if i!=F{goto y
}
z: *_i64(a,uint32(l0)+56)=0
goto o
y:G= *_i32(a,uint32(l2)+16)
m.T0[G].(func(*base.Module,int32,int32))(m,l2,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto z
p:j= *_i32(a,uint32(l0)+64)
I= *_i32(a,uint32(l0)+68)
if j!=I{goto A
}
c: *_i64(a,uint32(l0)+64)=0
goto q
A:J= *_i32(a,uint32(l2)+16)
m.T0[J].(func(*base.Module,int32,int32))(m,l2,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
goto c
}
func Fn9801(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var e,i,a,d,j,k,l,f,g,h,b int32
if l0==0{goto d
}
if l1==0{goto e
}
e=1
if l2!=e{goto b
}
if uint32(l1)<=uint32(l0){goto f
}
i=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
if i==47{goto b
}
return 0
d:return 0
e:return 0
b:if uint32(l1)<=uint32(l0){b=e
goto a
}
a=l0
g:d=0
j=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
switch j-33{case 0,3,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,28,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:f=a
goto c
default:b=d
case 4:goto h
}
a:return b
f:return 0
i:b=g
goto a
c:g=1
h=f+g
if uint32(h)<uint32(l1){a=h
goto g
}
goto i
h:if l1-a<3{goto j
}
k=int32(*(*uint8)(unsafe.Add(c,uint32(a)+1)))
switch k-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto k
default:b=d
goto a
}
j:return 0
k:l=int32(*(*uint8)(unsafe.Add(c,uint32(a)+2)))
switch l-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:f=a+2
goto c
default:b=d
goto a
}
}
func Fn10123(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ak,al,am,e,C,an,D,ao,E,f,ap,s,F,aq,ar,G int32
var as,H,g,at,t,I,au,av,aw,ax,ay,az,aA,aB,aC,J int32
var u,o,v,aD,K,c,L,N,O,b,i,P,Q,p,j,h int32
var R,S,T,d,w,U,aE,V,W,aF,X,aG,aH,Y,aI,Z int32
var aJ,aK,aa,aL,aM,k,ab,ac,ad,ae,q,l,r,aN,n,af int32
var x,y,aO,ag,ah,ai,aP,aj,aQ,z,A,B,aR int32
_,_=aw,aA
ak=m.G0
al=m.G4
if ak-al<65536{goto g
}
am=m.G0
e=am-16
m.G0=e
C=6
*(*int32)(unsafe.Add(a,_consts[74]))=C
an= *_i32(a,uint32(l0))
D= *(*int32)(unsafe.Add(a,_consts[75]))
ao=Fn37997(m,D)
a=m.M
E=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=C
*_i32(a,uint32(f))=8530283
ap=Fn9952(m,D,ao)
a=m.M
*_i32(a,uint32(f)+16)=E
*_i32(a,uint32(f)+12)=E
*_i32(a,uint32(f)+8)=ap
s=an+8
h:F= *_i32(a,uint32(s))
if F!=0{s=F+12
goto h
}
*_i32(a,uint32(s))=f
aq= *_i32(a,uint32(l0))
ar= *(*int32)(unsafe.Add(a,_consts[76]))
G= *_i32(a,uint32(ar<<2)+uint32(_consts[77]))
as=Fn37997(m,G)
a=m.M
H=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=6
*_i32(a,uint32(g))=8711517
at=Fn9952(m,G,as)
a=m.M
*_i32(a,uint32(g)+16)=H
*_i32(a,uint32(g)+12)=H
*_i32(a,uint32(g)+8)=at
t=aq+8
i:I= *_i32(a,uint32(t))
if I!=0{t=I+12
goto i
}
*_i32(a,uint32(t))=g
au= *(*int32)(unsafe.Add(a,_consts[78]))
av= *_i32(a,uint32(au)+4)
aw=m.T0[av].(func(*base.Module,int32)int32)(m,28082012)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
ay=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if ay==1{goto j
}
k: *(*int64)(unsafe.Add(a,_consts[80]))=0
aB=0
*(*uint8)(unsafe.Add(a,_consts[79]))=uint8(aB)
aC=1
*(*uint8)(unsafe.Add(a,_consts[81]))=uint8(aC)
J=0
*(*int32)(unsafe.Add(a,_consts[82]))=J
u= *_i32(a,uint32(l2)+104)
if u==J{goto d
}
o= *_i32(a,uint32(u))
if o==0{goto d
}
v=0
*_i32(a,uint32(e)+12)=v
aD= *_i32(a,uint32(u)+8)
K=e+12
c=Fn38022(m,o+1)
a=m.M
L= *_i32(a,uint32(K))
if o!=0{goto l
}
ad=L
ae=v
m:q=ad
l=0
r=ae
e:if r&3==1{goto a
}
if l!=0{goto n
}
o: *_i32(a,uint32(K))=q
aN=0
*_u8(a,uint32(q+c))=uint8(aN)
n=c
p:if n!=0{goto q
}
r:aP= *_i32(a,uint32(l2)+104)
aj= *_i32(a,uint32(aP)+8)
aQ=Fn37997(m,aj)
a=m.M
z=aQ+1
A=Fn38022(m,z)
a=m.M
if A==0{goto f
}
if z==0{goto f
}
base.MemoryCopy(m,A,aj,z)
f:B=A
s: *(*int32)(unsafe.Add(a,_consts[83]))=B
*_i32(a,uint32(e))=B
Fn9927(m,2,3,9277213,8630707,e)
a=m.M
aR=m.ExcPending
if aR!=0{goto c
}
d:m.G0=e+16
return
g:base.Wasm_trap_unreachable()
for{}
c:return
j:az= *(*int32)(unsafe.Add(a,_consts[84]))
aA=Fn14042(m,az)
a=m.M
goto k
a:Fn38023(m,c)
a=m.M
n=0
goto p
l:N=aD
O=o
b=L
i=v
t:P=N
Q=O
p=0
u:j=P
h=1-Q
v:R=int32(*_u8(a,uint32(j)))
if R==61{goto w
}
d=int32(*_u16(a,uint32(R<<1)+uint32(_consts[85])))
if d==65535{goto x
}
if d==65534{goto a
}
if p!=0{goto a
}
switch i&3-1{case 0:goto y
case 1:goto z
case 2:goto A
default:}
aE=d<<2
*_u8(a,uint32(b+c))=uint8(aE)
k=b
b:ab=1
ac=i+ab
if h!=0{N=j+ab
O=0-h
b=k
i=ac
goto t
}
ad=k
ae=ac
goto m
w:S=1
T=p+S
if h!=0{P=j+S
Q=0-h
p=T
goto u
}
q=b
l=T
r=i
goto e
x:w=1
U=h+w
if U==w{q=b
l=p
r=i
goto e
}
j=j+w
h=U
goto v
A:aa=b+c
aL=int32(*_u8(a,uint32(aa)))
aM=aL|d
*_u8(a,uint32(aa))=uint8(aM)
k=b+1
goto b
z:Y=b+1
aI=d<<6
*_u8(a,uint32(c+Y))=uint8(aI)
Z=b+c
aJ=int32(*_u8(a,uint32(Z)))
aK=aJ|int32(uint32(d)>>2)
*_u8(a,uint32(Z))=uint8(aK)
k=Y
goto b
y:V=b+1
W=4
aF=d<<(uint(W)%32)
*_u8(a,uint32(c+V))=uint8(aF)
X=b+c
aG=int32(*_u8(a,uint32(X)))
aH=aG|int32(uint32(d)>>(uint(W)%32))
*_u8(a,uint32(X))=uint8(aH)
k=V
goto b
n:if 2<uint32(l){goto a
}
if(l+r)&3!=0{goto a
}
goto o
q:af= *_i32(a,uint32(e)+12)
if af==0{ai=1
goto B
}
x=n
y=af-1
C:aO=int32(*_i8(a,uint32(x)))
ag=aO-32
if 94<uint32(ag){goto D
}
ah=1
if y!=0{x=x+ah
y=y-ah
goto C
}
D:ai=base.B2i32(uint32(ag)<95)
B:if ai!=0{B=n
goto s
}
Fn38023(m,n)
a=m.M
goto r
}
func Fn10269(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,K,L,N,O,c,P,Q,R,S,T,U,d,e,V,k int32
var r,s,t,W,u,v,w,X,l,b,Y,Z,aa,ab,ac,x int32
var y,ad,z,ae,f,n,af,o,A,B,C,D,ag,ah,ai,aj int32
var E,ak,al,g,am,F,an,h,p,G,H,I,i,j,ao,ap int32
var aq,ar,as,at,au,q,av int32
J=m.G0
K=m.G4
if J-K<65536{goto n
}
L=m.G0
m.G0=L-32
N= *_i32(a,uint32(l0)+12)
O= *_i32(a,uint32(N)+216)
if O!=0{h=0
goto b
}
c=0
if l1==c{d=c
goto a
}
P=int32(*_u8(a,uint32(l1)))
switch P-97{case 0:goto o
default:d=c
case 6:goto p
case 11:goto q
case 16:goto r
}
a:e=d
d:if e==0{goto s
}
b=e
t:Y= *_i32(a,uint32(l0)+12)
Z= *_i32(a,uint32(Y)+172)
if Z!=7{h=b
goto b
}
aa= *_i32(a,uint32(b)+48)
switch aa-1{case 0,3,5:goto u
case 1:goto v
default:h=b
}
b:q=h
g:av=m.G0
m.G0=av+32
return q
n:base.Wasm_trap_unreachable()
for{}
f:if l1==0{goto w
}
G=Fn37997(m,l1)
a=m.M
H=0
if H<G{goto x
}
I=H
y:i=I
z:j=Fn11462(m,i+3)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
ap=38
*_u8(a,uint32(j))=uint8(ap)
if i!=0{goto A
}
B:aq=59
*_u16(a,uint32(i+j+1))=uint16(aq)
ar= *_i32(a,uint32(l0)+8)
as= *_i32(a,uint32(l0)+36)
m.T0[as].(func(*base.Module,int32,int32,int32))(m,ar,j,i+2)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
Fn11415(m,j)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
q=p
goto g
v:ah= *_i32(a,uint32(b)+8)
ai= *_i32(a,uint32(b)+56)
aj= *_i32(a,uint32(b)+52)
E= *_i32(a,uint32(l0)+48)
if E==0{goto h
}
ak=m.T0[E].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,ah,9844351,ai,aj)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
if ak!=0{goto h
}
g= *_i32(a,uint32(l0)+12)
if g==0{goto i
}
*_i32(a,uint32(g)+212)=2
am= *_i32(a,uint32(g)+84)
if am!=0{goto i
}
F=111
*_i32(a,uint32(g)+388)=F
*_i32(a,uint32(g)+84)=F
*_i32(a,uint32(g)+12)=0
i:an= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(an)+84)=21
h:h=b
goto b
j:if f==0{h=f
goto b
}
if n==0{h=f
goto b
}
af= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(f)+40)
if o==0{goto C
}
A=Fn37997(m,o)
a=m.M
B=0
if B<A{goto D
}
C=B
E:D=C
F:m.T0[n].(func(*base.Module,int32,int32,int32))(m,af,o,D)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
q=f
goto g
k:ae= *_i32(a,uint32(l0)+24)
f=z
n=ae
goto j
G:y=0
ad= *_i32(a,uint32(l0)+36)
if ad!=0{p=y
goto f
}
z=y
goto k
r:U=Fn15581(m,l1,8475647)
a=m.M
if U==0{d=c
goto a
}
d=27898944
goto a
o:S=Fn15581(m,l1,8691746)
a=m.M
if S!=0{goto H
}
T=Fn15581(m,l1,8560205)
a=m.M
if T==0{d=c
goto a
}
e=27898864
goto d
p:R=Fn15581(m,l1,8504964)
a=m.M
if R==0{d=c
goto a
}
e=27898704
goto d
q:Q=Fn15581(m,l1,8498095)
a=m.M
if Q==0{d=c
goto a
}
e=27898624
goto d
H:e=27898784
goto d
s:V= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(V)+8)
if k==0{goto e
}
r= *_i32(a,uint32(k)+44)
if r==0{goto l
}
s= *_i32(a,uint32(r)+48)
if s==0{goto l
}
t=Fn15177(m,s,l1)
a=m.M
if t!=0{l=t
goto m
}
l:W= *_i32(a,uint32(k)+40)
if W==1{goto e
}
u= *_i32(a,uint32(k)+48)
if u==0{goto e
}
v= *_i32(a,uint32(u)+48)
if v==0{goto e
}
w=Fn15177(m,v,l1)
a=m.M
if w!=0{l=w
goto m
}
e:X=Fn15111(m,l1)
a=m.M
l=X
m:if l==0{goto G
}
b=l
goto t
u:ab= *_i32(a,uint32(l0)+36)
if ab==0{z=b
goto k
}
ac= *_i32(a,uint32(b)+48)
if ac!=6{p=b
goto f
}
x= *_i32(a,uint32(l0)+24)
if x!=0{f=b
n=x
goto j
}
p=b
goto f
C:D=0
goto F
D:C=A
goto E
c:return 0
w:i=0
goto z
x:I=G
goto y
A:base.MemoryCopy(m,j+1,l1,i)
goto B
}
func Fn10334(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,y,z,A,l,B,C,D,E,e,n,F,i,o,p int32
var j,G,k,q,r,H,I,f,s,J,t,K,u,L,N,g int32
var O,h,P,v,Q,w,R,d,x int32
c=m.G0
b=c+ -64
m.G0=b
y= *_i32(a,uint32(l0)+28)
z=int32(*_u8(a,uint32(l0)+24))
A= *(*int32)(unsafe.Add(a,_consts[86]))
*_i32(a,uint32(b)+20)=A
*_i32(a,uint32(c+-32))=c+ -8
*_i32(a,uint32(c+-28))=c+ -16
*_i32(a,uint32(b)+16)=c+ -20
*_i32(a,uint32(b)+24)=c+ -4
*_i32(a,uint32(b)+28)=c+ -12
if z==8{goto e
}
l=0
f:B=Fn11539(m,y,l,8549569,c+-48)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B== -1{goto c
}
D= *_i32(a,uint32(b)+44)
E= *_i32(a,uint32(D))
e= *_i32(a,uint32(E-8))
if e==0{goto g
}
i= *_i32(a,uint32(b)+60)
if i==0{goto h
}
o=1
p=0
j=Fn15204(m,i,-1,p)
a=m.M
if j==p{k=o
goto d
}
if i==j{k=o
goto d
}
G=int32(*_u8(a,uint32(j)))
k=base.B2i32(G&255!=0)
d:q=k
i:r= *_i32(a,uint32(b)+60)
if q!=0{goto j
}
I= *_i32(a,uint32(b)+56)
f= -1
s=Fn16098(m,e,r)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if s<0{d=f
goto a
}
t=Fn16099(m,e,I)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if e==0{d=f
goto a
}
if t<0{d=f
goto a
}
u= *_i32(a,uint32(e)+4)
if u==0{goto k
}
L= *_i32(a,uint32(u))
N= *_i32(a,uint32(L))
g=N
l:if g==0{d=f
goto a
}
if g==0{goto m
}
O= *_i32(a,uint32(g)+8)
h=O
n:if h==0{d=f
goto a
}
P= *_i32(a,uint32(h)+4)
if P!=2{d=f
goto a
}
v=1
*_i32(a,uint32(h)+4)=v
Q= *_i32(a,uint32(e))
w=Fn15539(m,Q,v,e+28)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if w<0{d=f
goto a
}
d=t+s+w
a:if d== -1{goto o
}
x=3
p: *_i32(a,uint32(l1)+8)=x
c:m.G0=b- -64
return
e:l=l0+16
goto f
b:return
g:n=0
Fn13876(m,n,8520852,n)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto c
h:q= -1
goto i
j: *_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=8938838
Fn11511(m,2,8759905,b)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto c
k:g=0
goto l
m:h=0
goto n
o:x=2
goto p
}
func Fn10340(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,c,b,y,z,A,n,B,C,D,E,d,o,F,f,p int32
var q,g,G,h,r,H,I,s,i,J,K,L,N,j,k,O int32
var t,P,u,v,Q,e,w,x int32
l=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+56)=l
y= *_i32(a,uint32(l0)+28)
z=int32(*_u8(a,uint32(l0)+24))
A= *(*int32)(unsafe.Add(a,_consts[86]))
*_i32(a,uint32(b)+20)=A
*_i32(a,uint32(c+-32))=c+ -8
*_i32(a,uint32(c+-28))=c+ -16
*_i32(a,uint32(b)+16)=c+ -20
*_i32(a,uint32(b)+24)=c+ -4
*_i32(a,uint32(b)+28)=c+ -12
if z==8{goto e
}
n=l
f:B=Fn11539(m,y,n,9599875,c+-48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto b
}
D= *_i32(a,uint32(b)+44)
E= *_i32(a,uint32(D))
d= *_i32(a,uint32(E-8))
if d==0{goto g
}
f= *_i32(a,uint32(b)+60)
if f==0{goto h
}
p=1
q=0
g=Fn15204(m,f,-1,q)
a=m.M
if g==q{h=p
goto d
}
if f==g{h=p
goto d
}
G=int32(*_u8(a,uint32(g)))
h=base.B2i32(G&255!=0)
d:r=h
i:if r!=0{goto j
}
s= *_i32(a,uint32(b)+60)
i= *_i32(a,uint32(b)+56)
if i==0{goto k
}
j= -1
k=Fn16101(m,d,s)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if k== -1{e=j
goto c
}
if i!=0{goto l
}
u=k
m:v=Fn16089(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if v== -1{e=j
goto c
}
e=v+u
c:w=e
n:if w== -1{goto o
}
x=3
p: *_i32(a,uint32(l1)+8)=x
b:m.G0=b- -64
return
e:n=l0+16
goto f
a:return
g:o=0
Fn13876(m,o,8520852,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
h:r= -1
goto i
j: *_i32(a,uint32(b))=8937192
H= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+4)=H
Fn11511(m,2,8759905,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
k:J=Fn16101(m,d,s)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J== -1{goto q
}
L=Fn16089(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
w=L
goto n
q: *_i32(a,uint32(l1)+8)=2
goto b
l:t=Fn16099(m,d,i)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if t== -1{e=j
goto c
}
u=t+k
goto m
o:x=2
goto p
}
func Fn10775(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,h,i,s,t,u,j,k,d,v,e,w,b,x int32
var y,f,z,A,l,g,B,n,C,D,c,E,F,G,H,I int32
var o,J,K,L,N int32
var O,P int64
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
m.G0=r-32
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+136)
s= *_i32(a,uint32(i)+556)
t= *_i32(a,uint32(s))
m.T0[t].(func(*base.Module,int32))(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l1!=0{goto d
}
j=1
e: *_i32(a,uint32(l0)+4)=j
k= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+32)
v= *(*int32)(unsafe.Add(a,_consts[87]))
e=v<<2- -64
w= *_i32(a,uint32(d)+8)
b=m.T0[w].(func(*base.Module,int32,int32)int32)(m,d,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e!=0{goto f
}
g: *_i32(a,uint32(b)+60)=l1
*_i32(a,uint32(b)+52)=k
*_i32(a,uint32(b)+44)=d
y= *(*int32)(unsafe.Add(a,_consts[88]))
f=m.T0[y].(func(*base.Module)int32)(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+16)=A
O= *_i64(a,uint32(f)+8)
*_i64(a,uint32(b)+8)=O
P= *_i64(a,uint32(f))
*_i64(a,uint32(b))=P
if l1!=0{goto h
}
*_i32(a,uint32(b)+4)=8348
g=k<<2
B= *_i32(a,uint32(d)+8)
n=m.T0[B].(func(*base.Module,int32,int32)int32)(m,d,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+40)=n
if g==0{goto b
}
base.MemoryFill(m,n,int32(0),g)
b: *_i32(a,uint32(l0)+28)=b
D= *(*int32)(unsafe.Add(a,_consts[89]))
c=m.T0[D].(func(*base.Module,int32)int32)(m,604)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(h)+8)
G= *_i32(a,uint32(F)+44)
m.T0[G].(func(*base.Module,int32))(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_u8(a,uint32(c)+36)=uint8(base.B2i32(l1!=0))
I= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c)+12)=I
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(o)+48)=c
J= *_i32(a,uint32(o)+44)
*_i32(a,uint32(c)+32)=J
K= *_i32(a,uint32(l0)+20)
L= *_i32(a,uint32(K))
*_i32(a,uint32(c)+40)=L
N=m.G0
m.G0=N+32
return l0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:j=3
goto e
f:base.MemoryFill(m,b,int32(0),e)
goto g
h:l=0
*_i32(a,uint32(b)+40)=l
*_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b)+4)=8347
goto b
}
func Fn11194(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var g,b,h,r,s,t,c,u,d,v,w,x,i,y,j,k int32
var z,A,B,l,C,n,D,f,o,E,p,F,G,H,I,J int32
var e,K,L,N,O,q,P int32
var Q,R,S int64
g=m.G0
b=g+ -64
m.G0=b
*_i32(a,uint32(b)+12)=l5
h=Fn13851(m,0,l4,l5)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if l0!=0{goto b
}
c=9151078
c:if l2&8!=0{goto d
}
d=Fn11470(m,1,28)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(d)+4)=l3
*_i32(a,uint32(d))=h
*_i32(a,uint32(b)+44)=d
if c!=0{goto e
}
i=0
f:y=1
*_u8(a,uint32(d)+20)=uint8(y)
*_i32(a,uint32(d)+16)=2
*_i32(a,uint32(d)+8)=i
j= *(*int32)(unsafe.Add(a,_consts[90]))
if j!=0{goto g
}
k=Fn11440(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[90]))=k
Fn13253(m,k,8,8587,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[90]))
l=B
h:C=Fn37997(m,c)
a=m.M
n=Fn13251(m,l,c,C)
a=m.M
if n!=0{goto i
}
f=g+ -48
o=0
*_u8(a,uint32(f)+20)=uint8(o)
*_i32(a,uint32(f)+16)=8588
*_i32(a,uint32(f)+12)=4
*_i32(a,uint32(f)+8)=o
*_i64(a,uint32(f))=0
E=Fn37997(m,c)
a=m.M
p= *(*int32)(unsafe.Add(a,_consts[90]))
F=int32(*_u8(a,uint32(p)+4))
if F&128!=0{goto j
}
I=Fn11437(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=I
k:K= *_i32(a,uint32(b)+40)
*_i32(a,uint32(e)+24)=K
Q= *_i64(a,uint32(b)+32)
*_i64(a,uint32(e)+16)=Q
R= *_i64(a,uint32(b)+24)
*_i64(a,uint32(e)+8)=R
S= *_i64(a,uint32(b)+16)
*_i64(a,uint32(e))=S
*_i32(a,uint32(b)+56)=13
*_i32(a,uint32(b)+48)=e
L=Fn13293(m,p,c,E,g+-16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(L))
q=O
l:Fn13516(m,q,g+-20)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
m:m.G0=b- -64
return
a:return
b:s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(s)+20)
c=t
goto c
d:Fn11190(m,c,l1,0,2,1,l3,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto m
e:w=Fn11471(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=w
goto f
g:l=j
goto h
i:D= *_i32(a,uint32(n))
q=D
goto l
j:G=Fn11413(m,28)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=G
goto k
}
func Fn11431(m*base.Module,l0 int32)int32{a:=m.M
var b,z,n,o,c,d,g,p,h,q,r,A,i,s,t,u int32
var e,j,B,v,C,k,w,D,E,F,G,H,I,f,x,l int32
var J,K,L,y,N,O int32
b= *(*int32)(unsafe.Add(a,_consts[91]))
z=int32(*_u8(a,uint32(b)+240))
n=z<<1
if uint32(l0)<=uint32(n^-1){goto d
}
Fn11412(m,8734349)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn11412(m,9034478)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:o=8
c=l0+n
if uint32(c)<=uint32(o){goto f
}
d=c
g:if uint32(c)<=3072{goto h
}
if uint32(c)<=2093056{goto i
}
H=Fn11426(m,b,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f=H
b:x=0
if f==x{y=x
goto j
}
l=f
k:J=int32(*_u8(a,uint32(b)+236))
if J!=1{goto c
}
if c==0{goto c
}
K=int32(*_u8(a,uint32(b)+237))
base.MemoryFill(m,l,K,c)
c:L=int32(*_u8(a,uint32(b)+240))
y=l+L
j:return y
f:d=o
goto g
h:g=d-1
if uint32(c)<=64{goto l
}
p=base.I32_clz(g)
h=int32(uint32(g)>>(uint(29-p)%32))-p<<2+104
m:q=h<<2
r= *_i32(a,uint32(q)+uint32(_consts[92]))
A= *_i32(a,uint32(b)+8)
i=r+A
*_i32(a,uint32(b)+8)=i
s= *_i32(a,uint32(b)+12)
if uint32(i)<uint32(s){goto n
}
t=i
o: *_i32(a,uint32(b)+12)=t
u=b+q+20
e= *_i32(a,uint32(u))
if e!=0{goto p
}
D=Fn11424(m,b,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=D
goto b
l:h=int32(uint32(g)>>3)
goto m
n:t=s
goto o
p:j= *_i32(a,uint32(e))
if j!=0{goto q
}
r: *_i32(a,uint32(u))=j
l=e
goto k
q:B= *_i32(a,uint32(b)+16)
v=e+r-4
C= *_i32(a,uint32(v))
k=B^(C^v)
w=8
if j!=int32(uint32((k^base.I32_rotr(k,int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(k,w){goto e
}
goto r
a:return 0
i:F=Fn11425(m,b,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=F
goto b
}
func Fn11525(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,k,g,f,l,i,n,o,p,h,q,r,s,t,j,u int32
var v,b int32
var d,c float64
e=0
k=m.G0
g=k-16
m.G0=g
f=int32(*_u8(a,uint32(l0)+8))
if f!=5{goto e
}
c= *_f64(a,uint32(l0))
if base.F64_ne(c,c)!=0{b=e
goto a
}
if base.F64_ge(c,float64(9.223372036854776e+18))!=0{b=e
goto a
}
if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{b=e
goto a
}
if base.F64_ne(base.F64_trunc(c),c)!=0{goto f
}
g: *_i64(a,uint32(l1))=base.I64_trunc_sat_f64_s(c)
d:b=1
a:m.G0=g+16
return b
h:if uint32(f)<=2{goto i
}
if f!=3{b=e
goto a
}
*_i64(a,uint32(l1))=1
goto d
b:b=0
goto a
e:if f!=6{goto h
}
l= *_i32(a,uint32(l0))
i=Fn13703(m,l,l1,g+8)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
if i==4{goto d
}
if i==0{goto b
}
d= *_f64(a,uint32(g)+8)
if base.F64_ne(d,d)!=0{goto b
}
if base.F64_ge(d,float64(9.223372036854776e+18))!=0{goto b
}
if base.F64_lt(d,float64(-9.223372036854776e+18))!=0{goto b
}
if base.F64_ne(base.F64_trunc(d),d)!=0{goto j
}
k: *_i64(a,uint32(l1))=base.I64_trunc_sat_f64_s(d)
goto d
c:return 0
j:if l2!= -1{goto l
}
m:r= *(*int32)(unsafe.Add(a,_consts[39]))
if r!=0{goto b
}
goto k
l:o= *_i32(a,uint32(l0))
p=m.G0
h=p-16
m.G0=h
*_i32(a,uint32(h))=o
Fn13870(m,8192,8745327,h)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
m.G0=h+16
goto m
f:if l2!= -1{goto n
}
o:t= *(*int32)(unsafe.Add(a,_consts[39]))
if t!=0{b=e
goto a
}
goto g
n:Fn13652(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
goto o
i:j=1
if f!=j{goto p
}
u=Fn11522(m,8482294,l2)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
if u==0{b=0
goto a
}
p: *_i64(a,uint32(l1))=0
b=j
goto a
}
func Fn11657(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,e,h,f,i,j,g,d,l,c,n,o,p,q,r,b int32
var s int32
k=l0
e= *(*int32)(unsafe.Add(a,_consts[93]))
h= *_i32(a,uint32(e)+4)
f= *_i32(a,uint32(e))
if 24<=uint32(h-f){goto b
}
i=40
j=h-e
if uint32(j)<=uint32(i){goto c
}
g=j
d:d=Fn11462(m,g)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
*_i32(a,uint32(d)+8)=e
*(*int32)(unsafe.Add(a,_consts[93]))=d
*_i32(a,uint32(d)+4)=d+g
*_i32(a,uint32(d))=d+40
c=d+16
f: *_i32(a,uint32(c)+20)=l4
*_i32(a,uint32(c)+16)=l3
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
n=0
*_u16(a,uint32(c)+2)=uint16(n)
*_u16(a,uint32(c))=uint16(k)
if l1!=0{goto g
}
if l2!=0{goto h
}
if l3!=0{goto i
}
if l4==0{b=28088592
goto a
}
r=int32(*_u16(a,uint32(l4)))
switch r+ -64{case 0:goto j
case 1:goto k
default:}
b=l4+4
a:s= *_i32(a,uint32(b))
*_i32(a,uint32(c)+4)=s
return c
b: *_i32(a,uint32(e))=f+24
c=f
goto f
c:g=i
goto d
e:return 0
g:o=int32(*_u16(a,uint32(l1)))
switch o+ -64{case 0:goto l
case 1:goto m
default:}
b=l1+4
goto a
m:b=l1+20
goto a
l:b=l1+20
goto a
h:p=int32(*_u16(a,uint32(l2)))
switch p+ -64{case 0:goto n
case 1:goto o
default:}
b=l2+4
goto a
o:b=l2+20
goto a
n:b=l2+20
goto a
i:q=int32(*_u16(a,uint32(l3)))
switch q+ -64{case 0:goto p
case 1:goto q
default:}
b=l3+4
goto a
q:b=l3+20
goto a
p:b=l3+20
goto a
k:b=l4+20
goto a
j:b=l4+20
goto a
}
func Fn12203(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,h,i,t,u,v,w,d,b,e,x,j,y,k,z int32
var A,B,C,l,D,n,E,F,o,p,G,H,I,q,r,J int32
var s,K,L,f int32
_,_=E,H
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
g=l0+c
h=int32(*_u8(a,uint32(g)+8))
i= *_i32(a,uint32(l1)+8)
t=int32(*_u8(a,uint32(i)+8))
if h!=t{goto f
}
if uint32(h)<4{goto g
}
u=Fn13691(m,g,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l1)+4)
d=w
b=u^1
b:e=l0+d
x=int32(*_u8(a,uint32(e)+9))
if x==0{goto c
}
j= *_i32(a,uint32(e))
y= *_i32(a,uint32(j))
k=y-1
*_i32(a,uint32(j))=k
if k!=0{goto c
}
z= *_i32(a,uint32(e))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c:B= *(*int32)(unsafe.Add(a,_consts[39]))
if B!=0{goto h
}
l=int32(*_u8(a,uint32(l1)+27))
if l!=18{goto i
}
if b!=0{goto j
}
E=27830836
F= *(*int32)(unsafe.Add(a,_consts[94]))
o=F-1
*(*int32)(unsafe.Add(a,_consts[94]))=o
p= *_i32(a,uint32(l1)+36)
if o==0{goto k
}
l:G=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if G==1{s=p
goto d
}
f=p
e:return f
f:d=c
b=1
goto b
g:d=c
b=0
goto b
a:return 0
h:C= *_i32(a,uint32(l0))
return C
d:K=Fn12112(m,l0,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f=K
goto e
m:if b==0{goto n
}
H=27830836
I= *(*int32)(unsafe.Add(a,_consts[94]))
q=I-1
*(*int32)(unsafe.Add(a,_consts[94]))=q
r= *_i32(a,uint32(l1)+36)
if q==0{goto o
}
p:J=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if J!=1{f=r
goto e
}
s=r
goto d
i:if l==34{goto m
}
D= *_i32(a,uint32(l1)+12)
if b!=0{goto q
}
n=2
r: *_i32(a,uint32(l0+D)+8)=n
return l1+28
q:n=3
goto r
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[94]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
n:return l1+56
o: *(*int32)(unsafe.Add(a,_consts[94]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
}
func Fn12264(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,s,g,t,u,c,v,w,h,x,y,z,A,l,B,d int32
var i,C,n,e,D,E,o,F,G,H,f,j,I,p,J,K int32
var k,L,q,N,r,O,P,Q int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+8)
s= *_i32(a,uint32(l1)+4)
g=l0+s
t=int32(*_u8(a,uint32(g)+8))
if t==12{goto e
}
c=g
f:v=int32(*_u8(a,uint32(c)+9))
if v==0{f=c
goto c
}
w=int32(*_u8(a,uint32(c)+8))
if w==10{goto g
}
d=c
h:i= *_i32(a,uint32(b))
C= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+8)=n
*_i32(a,uint32(d)+4)=C
e= *_i32(a,uint32(d))
*_i32(a,uint32(d))=i
if n&65280!=0{goto i
}
j:E= *_i32(a,uint32(e))
o=E-1
*_i32(a,uint32(e))=o
if o==0{goto k
}
G= *_i32(a,uint32(e)+4)
if G&-1008!=0{goto a
}
Fn13207(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
a:K= *_i32(a,uint32(l1)+4)
k=l0+K
L=int32(*_u8(a,uint32(k)+9))
if L==0{goto d
}
q= *_i32(a,uint32(k))
N= *_i32(a,uint32(q))
r=N-1
*_i32(a,uint32(q))=r
if r!=0{goto d
}
O= *_i32(a,uint32(k))
Fn13802(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
d:Q= *_i32(a,uint32(l0))
return Q+28
e:u= *_i32(a,uint32(g))
c=u
goto f
c:j= *_i32(a,uint32(b))
I= *_i32(a,uint32(b)+4)
p= *_i32(a,uint32(b)+8)
*_i32(a,uint32(f)+8)=p
*_i32(a,uint32(f)+4)=I
*_i32(a,uint32(f))=j
if p&65280==0{goto a
}
J= *_i32(a,uint32(j))
*_i32(a,uint32(j))=J+1
goto a
g:h= *_i32(a,uint32(c))
x= *_i32(a,uint32(h)+24)
if x!=0{goto l
}
l=h+8
B=int32(*_u8(a,uint32(h)+17))
if B==0{f=l
goto c
}
d=l
goto h
l:y= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(y)+4)
Fn12093(m,c,b,1,int32(uint32(z)>>31))
a=m.M
A=m.ExcPending
if A==0{goto a
}
b:return 0
i:D= *_i32(a,uint32(i))
*_i32(a,uint32(i))=D+1
goto j
k:Fn13802(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto a
goto a
}
func Fn12323(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,h,z,i,j,k,A,B,e,l,C,f,D,E int32
var F,b,n,G,H,c,I,J,K,o,L,N,p,q,r,O int32
var g,s,P,d,Q,t,u,v,R,S int32
var T int64
w=m.G0
x=m.G4
if w-x<65536{goto f
}
y=m.G0
m.G0=y-32
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(l1)+32)
i= *_i32(a,uint32(l1)+8)
j=l0+i
k=int32(*_u8(a,uint32(j)+8))
if k==0{goto g
}
e=j
l=k
h:if l&255==6{goto i
}
f=Fn13649(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if f!=0{b=f
n=f
goto d
}
E=int32(*_u8(a,uint32(l1)+27))
if E&6==0{goto b
}
F= *_i32(a,uint32(l1)+12)
u=F
v=0
j: *_i32(a,uint32(l0+u)+8)=v
b:R= *_i32(a,uint32(l0))
S=m.G0
m.G0=S+32
return R+56
f:base.Wasm_trap_unreachable()
for{}
g:Fn12090(m,i,l0)
a=m.M
A=m.ExcPending
if A==0{B=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
e=28089048
l=B
goto h
}
a:return 0
d:G= *_i32(a,uint32(h)+20)
H= *_i32(a,uint32(G)+24)
c=m.T0[H].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,n,z,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if b==0{goto c
}
J=int32(*_u8(a,uint32(b)+4))
if J&64!=0{goto c
}
K= *_i32(a,uint32(b))
o=K-1
*_i32(a,uint32(b))=o
if o!=0{goto c
}
Fn11415(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c:N=int32(*_u8(a,uint32(l1)+27))
if N==0{goto b
}
if c==0{goto b
}
p= *_i32(a,uint32(c)+8)
if p&65280==0{d=c
goto e
}
if p&255==10{goto k
}
g=c
l:s= *_i32(a,uint32(g))
P= *_i32(a,uint32(s))
*_i32(a,uint32(s))=P+1
d=g
e:Q= *_i32(a,uint32(d)+8)
t= *_i32(a,uint32(l1)+12)
T= *_i64(a,uint32(d))
*_i64(a,uint32(l0+t))=T
u=t
v=Q
goto j
i:C= *_i32(a,uint32(e))
b=0
n=C
goto d
k:q= *_i32(a,uint32(c))
r=q+8
O=int32(*_u8(a,uint32(q)+17))
if O==0{d=r
goto e
}
g=r
goto l
}
func Fn12418(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,j,r,s,t,k,u,l,e,d,v,w,x,y,z int32
var A,B,C,D,n,E,F,c,f,G,o,H,g,I,J,K int32
var L,N,h,O,P,Q,R,S,p,T,U,V,W,X,i int32
_=A
q=m.G0
b=q-32
m.G0=b
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+16)
r=int32(*_u8(a,uint32(l1)+25))
if r!=1{goto b
}
s=int32(*_u8(a,uint32(l1)+26))
switch s{case 0:goto i
case 1:goto c
default:}
b:n=Fn12088(m,b+20,j,2,l1,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if n==0{goto d
}
F= *_i32(a,uint32(b)+20)
c=F
f=n
e:G=int32(*_u8(a,uint32(c)+5))
if G&28==0{goto f
}
o= *(*int32)(unsafe.Add(a,_consts[41]))
if o==0{goto j
}
g=o
k:I= *_i32(a,uint32(c)+20)
if g==I{goto l
}
J=int32(*_u8(a,uint32(c)+5))
if J&8==0{goto m
}
K= *_i32(a,uint32(c)+32)
L= *_i32(a,uint32(K)+20)
N=Fn13547(m,L,g)
a=m.M
h=N
g:if h!=0{goto f
}
Fn12056(m,c,8411317)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=int32(*_u8(a,uint32(l1)+27))
if P&6!=0{goto n
}
o:R= *_i32(a,uint32(l0))
i=R
h:m.G0=b+32
return i
d:V=int32(*_u8(a,uint32(l1)+27))
if V&6!=0{goto p
}
q:X= *_i32(a,uint32(l0))
i=X
goto h
c:u= *_i32(a,uint32(l0)+40)
l=u+j
e= *_i32(a,uint32(l+4))
if e==0{goto b
}
d= *_i32(a,uint32(l+8))
v=int32(*_u8(a,uint32(e)+8))
if v!=0{c=d
f=e
goto e
}
w= *_i32(a,uint32(d)+28)
if w&33554431==0{c=d
f=e
goto e
}
x= *_i32(a,uint32(d)+20)
y= *_i32(a,uint32(x)+4)
z= *_i32(a,uint32(d)+8)
A=Fn11837(m,z,b+28,b+24,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b))=y
C= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+4)=C
Fn13876(m,0,8726332,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto d
i:t= *_i32(a,uint32(l1)+8)
k=1
if uint32(k)<uint32(t&15-k){goto b
}
goto c
a:return 0
f:S= *_i32(a,uint32(c)+28)
if S&33554431!=0{goto r
}
p=0
s:Fn12419(m,f,p,l1,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0))
i=U+28
goto h
j:H=Fn12017(m)
a=m.M
g=H
goto k
l:h=1
goto g
m:h=0
goto g
n:Q= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Q)+8)=0
goto o
r:p=c
goto s
p:W= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+W)+8)=0
goto q
}
func Fn12420(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,j,r,s,t,k,u,l,e,d,v,w,x,y,z int32
var A,B,C,D,n,E,F,c,f,G,o,H,g,I,J,K int32
var L,N,h,O,P,Q,R,S,p,T,U,V,W,X,i int32
_=A
q=m.G0
b=q-32
m.G0=b
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+16)
r=int32(*_u8(a,uint32(l1)+25))
if r!=1{goto b
}
s=int32(*_u8(a,uint32(l1)+26))
switch s{case 0:goto i
case 1:goto c
default:}
b:n=Fn12088(m,b+20,j,2,l1,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if n==0{goto d
}
F= *_i32(a,uint32(b)+20)
c=F
f=n
e:G=int32(*_u8(a,uint32(c)+5))
if G&28==0{goto f
}
o= *(*int32)(unsafe.Add(a,_consts[41]))
if o==0{goto j
}
g=o
k:I= *_i32(a,uint32(c)+20)
if g==I{goto l
}
J=int32(*_u8(a,uint32(c)+5))
if J&8==0{goto m
}
K= *_i32(a,uint32(c)+32)
L= *_i32(a,uint32(K)+20)
N=Fn13547(m,L,g)
a=m.M
h=N
g:if h!=0{goto f
}
Fn12056(m,c,8411317)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=int32(*_u8(a,uint32(l1)+27))
if P&6!=0{goto n
}
o:R= *_i32(a,uint32(l0))
i=R
h:m.G0=b+32
return i
d:V=int32(*_u8(a,uint32(l1)+27))
if V&6!=0{goto p
}
q:X= *_i32(a,uint32(l0))
i=X
goto h
c:u= *_i32(a,uint32(l0)+40)
l=u+j
e= *_i32(a,uint32(l+4))
if e==0{goto b
}
d= *_i32(a,uint32(l+8))
v=int32(*_u8(a,uint32(e)+8))
if v!=0{c=d
f=e
goto e
}
w= *_i32(a,uint32(d)+28)
if w&33554431==0{c=d
f=e
goto e
}
x= *_i32(a,uint32(d)+20)
y= *_i32(a,uint32(x)+4)
z= *_i32(a,uint32(d)+8)
A=Fn11837(m,z,b+28,b+24,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b))=y
C= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+4)=C
Fn13876(m,0,8726332,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto d
i:t= *_i32(a,uint32(l1)+8)
k=1
if uint32(k)<uint32(t&15-k){goto b
}
goto c
a:return 0
f:S= *_i32(a,uint32(c)+28)
if S&33554431!=0{goto r
}
p=0
s:Fn12421(m,f,p,l1,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0))
i=U+28
goto h
j:H=Fn12017(m)
a=m.M
g=H
goto k
l:h=1
goto g
m:h=0
goto g
n:Q= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Q)+8)=0
goto o
r:p=c
goto s
p:W= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+W)+8)=0
goto q
}
func Fn12421(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,e,o,b,p,c,q,r,h,s,t,u,f,v,i,w int32
var x,y,z,A,B,C int32
var D,d,j,k,l,E int64
var n float64
g=int32(*_u8(a,uint32(l0)+8))
if g!=4{goto d
}
D= *_i64(a,uint32(l0))
r= *_i32(a,uint32(l2)+12)
h=l3+r
*_i32(a,uint32(h)+8)=4
*_i64(a,uint32(h))=D
d= *_i64(a,uint32(l0))
s=int32(*_u8(a,uint32(l2)+24))
if s&1==0{goto e
}
k=d-1
if k<d{l=k
goto c
}
n=float64(-9.223372036854776e+18)
f: *_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=n
g:if l1==0{goto b
}
B=int32(*_u8(a,uint32(l1)+28))
if B&32!=0{goto b
}
E=Fn13170(m,l1,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=E
b:return
c: *_i64(a,uint32(l0))=l
A=int32(*_u8(a,uint32(l0)+8))
if A==4{goto b
}
goto g
h:f= *_i32(a,uint32(b))
v= *_i32(a,uint32(b)+4)
i= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=i
*_i32(a,uint32(c)+4)=v
*_i32(a,uint32(c))=f
if i&65280!=0{goto i
}
j:x=int32(*_u8(a,uint32(l2)+24))
if x&1==0{goto k
}
Fn13704(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
l:t= *_i32(a,uint32(l2)+12)
Fn13169(m,e,l3+t,l2,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
d:if g==10{goto m
}
b=l0
n:p= *_i32(a,uint32(l2)+12)
c=l3+p
if l1==0{goto h
}
Fn13171(m,l1,b,c,l2,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
m:e= *_i32(a,uint32(l0))
o= *_i32(a,uint32(e)+24)
if o!=0{goto l
}
b=e+8
goto n
a:return
e:j=d+1
if d<=j{l=j
goto c
}
n=float64(9.223372036854776e+18)
goto f
i:w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
goto j
k:Fn13702(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
}
func Fn12868(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,d,o,E,F,b,G,e,H,p,I,i,j,q,r,s int32
var f,t,g,u,J,c,h,k,K,v,L,w,N,O,P,Q int32
var x,R,y,S,T,z,A,U,V,W,B,C,X,D,Y,Z int32
var l int32
_,_=S,V
n=0
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+4)
o=l0+d
E=int32(*_u8(a,uint32(o)+8))
if E!=8{c=n
h=d
goto a
}
F= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(l0+F))
if b==0{c=n
h=d
goto a
}
G= *_i32(a,uint32(o))
e= *_i32(a,uint32(G)+16)
if b==e{goto g
}
H=int32(*_u8(a,uint32(b)+16))
if H&1!=0{goto h
}
s=e
i:f= *_i32(a,uint32(s)+8)
t=base.B2i32(f==b)
if f==b{g=t
goto b
}
if f!=0{s=f
goto i
}
g=t
b:u=g
j:J= *_i32(a,uint32(l1)+4)
c=u
h=J
a:k=l0+h
K=int32(*_u8(a,uint32(k)+9))
if K==0{goto c
}
v= *_i32(a,uint32(k))
L= *_i32(a,uint32(v))
w=L-1
*_i32(a,uint32(v))=w
if w!=0{goto c
}
N= *_i32(a,uint32(k))
Fn13802(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto d
}
c:P= *(*int32)(unsafe.Add(a,_consts[39]))
if P!=0{goto k
}
x=int32(*_u8(a,uint32(l1)+27))
if x!=18{goto l
}
if c!=0{goto m
}
S=27830836
T= *(*int32)(unsafe.Add(a,_consts[94]))
z=T-1
*(*int32)(unsafe.Add(a,_consts[94]))=z
A= *_i32(a,uint32(l1)+36)
if z==0{goto n
}
o:U=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if U==1{D=A
goto e
}
l=A
f:return l
g:c=1
h=d
goto a
h:p= *_i32(a,uint32(e)+312)
if p==0{goto p
}
I= *_i32(a,uint32(e)+328)
i=I
j=p-1
q:q= *_i32(a,uint32(i))
r=base.B2i32(q==b)
if q==b{g=r
goto b
}
if j!=0{i=i+4
j=j-1
goto q
}
g=r
goto b
p:u=0
goto j
d:return 0
k:Q= *_i32(a,uint32(l0))
return Q
e:Y=Fn12112(m,l0,D)
a=m.M
Z=m.ExcPending
if Z!=0{goto d
}
l=Y
goto f
r:if c==0{goto s
}
V=27830836
W= *(*int32)(unsafe.Add(a,_consts[94]))
B=W-1
*(*int32)(unsafe.Add(a,_consts[94]))=B
C= *_i32(a,uint32(l1)+36)
if B==0{goto t
}
u:X=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if X!=1{l=C
goto f
}
D=C
goto e
l:if x==34{goto r
}
R= *_i32(a,uint32(l1)+12)
if c!=0{goto v
}
y=2
w: *_i32(a,uint32(l0+R)+8)=y
return l1+28
v:y=3
goto w
m:return l1+56
n: *(*int32)(unsafe.Add(a,_consts[94]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
s:return l1+56
t: *(*int32)(unsafe.Add(a,_consts[94]))=65536
m.Gophper.Yield(m)
a=m.M
goto u
}
func Fn12872(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,d,z,A,b,B,C,e,D,k,E,h,i,l,n,o int32
var f,p,g,q,F,G,H,I,c,J,K,r,L,s,N,O int32
var t,u,P,Q,R,v,w,S,x,T,U,j int32
_,_=N,Q
*_i32(a,uint32(l0))=l1
y= *_i32(a,uint32(l1)+4)
d=l0+y
f:z=int32(*_u8(a,uint32(d)+8))
switch z{case 0:goto g
default:case 8:goto h
case 10:goto i
}
j:c=0
c:J= *(*int32)(unsafe.Add(a,_consts[39]))
if J!=0{goto k
}
r=int32(*_u8(a,uint32(l1)+27))
if r!=18{goto l
}
if c!=0{goto m
}
N=27830836
O= *(*int32)(unsafe.Add(a,_consts[94]))
t=O-1
*(*int32)(unsafe.Add(a,_consts[94]))=t
u= *_i32(a,uint32(l1)+36)
if t==0{goto n
}
o:P=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if P==1{x=u
goto d
}
j=u
e:return j
g:Fn12084(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto j
i:H= *_i32(a,uint32(d))
d=H+8
goto f
h:A= *_i32(a,uint32(l1)+8)
b=Fn12035(m,0,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if b!=0{goto p
}
F= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+F)+8)=0
G= *_i32(a,uint32(l0))
return G
a:return 0
p:C= *_i32(a,uint32(d))
e= *_i32(a,uint32(C)+16)
if b==e{c=1
goto c
}
D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto q
}
o=e
r:f= *_i32(a,uint32(o)+8)
p=base.B2i32(f==b)
if f==b{g=p
goto b
}
if f!=0{o=f
goto r
}
g=p
b:q=g
s:c=q
goto c
q:k= *_i32(a,uint32(e)+312)
if k==0{goto t
}
E= *_i32(a,uint32(e)+328)
h=E
i=k-1
u:l= *_i32(a,uint32(h))
n=base.B2i32(l==b)
if l==b{g=n
goto b
}
if i!=0{h=h+4
i=i-1
goto u
}
g=n
goto b
t:q=0
goto s
k:K= *_i32(a,uint32(l0))
return K
d:T=Fn12112(m,l0,x)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
j=T
goto e
v:if c==0{goto w
}
Q=27830836
R= *(*int32)(unsafe.Add(a,_consts[94]))
v=R-1
*(*int32)(unsafe.Add(a,_consts[94]))=v
w= *_i32(a,uint32(l1)+36)
if v==0{goto x
}
y:S=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if S!=1{j=w
goto e
}
x=w
goto d
l:if r==34{goto v
}
L= *_i32(a,uint32(l1)+12)
if c!=0{goto z
}
s=2
A: *_i32(a,uint32(l0+L)+8)=s
return l1+28
z:s=3
goto A
m:return l1+56
n: *(*int32)(unsafe.Add(a,_consts[94]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
w:return l1+56
x: *(*int32)(unsafe.Add(a,_consts[94]))=65536
m.Gophper.Yield(m)
a=m.M
goto y
}
func Fn12911(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,b,f,x,g,q,r,y,z,A,B,h,i,C,s,t int32
var D,E,F,G,j,k,H,u,I,l,J,K,v,L,n,N int32
var c,o,O,d,e,p int32
w=m.G0
b=w-16
m.G0=b
f= *_i32(a,uint32(l1)+4)
x= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(x)+12)
if g==0{goto e
}
switch f-2{case 0:goto f
case 1:goto g
default:}
B= *_i32(a,uint32(l1)+12)
h=l0+B
i= *_i32(a,uint32(g)+4)
*_i32(a,uint32(h))=i
C=int32(*_u8(a,uint32(i)+4))
if C&64==0{c=i
o=h
goto a
}
d=h
e=6
b: *_i32(a,uint32(d)+8)=e
p=l1+28
c:m.G0=b+16
return p
e: *_i32(a,uint32(l0))=l1
if f==2{goto h
}
q=9113645
i:if f==1{goto j
}
r=q
k: *_i32(a,uint32(b))=r
Fn13876(m,0,8925209,b)
a=m.M
y=m.ExcPending
if y!=0{goto d
}
z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+z)+8)=0
A= *_i32(a,uint32(l0))
p=A
goto c
h:q=8486166
goto i
j:r=8866410
goto k
d:return 0
a:O= *_i32(a,uint32(c))
*_i32(a,uint32(c))=O+1
d=o
e=262
goto b
g:u=l0+16
I= *_i32(a,uint32(l1)+12)
l=l0+I
J=int32(*_u8(a,uint32(l0)+24))
if J==8{goto l
}
v=u
m:L= *_i32(a,uint32(v))
n= *_i32(a,uint32(L)+4)
*_i32(a,uint32(l))=n
N=int32(*_u8(a,uint32(n)+4))
if N&64==0{c=n
o=l
goto a
}
d=l
e=6
goto b
f:s= *_i32(a,uint32(g)+8)
if s==0{goto n
}
G= *_i32(a,uint32(l1)+12)
j=l0+G
k= *_i32(a,uint32(s)+4)
*_i32(a,uint32(j))=k
H=int32(*_u8(a,uint32(k)+4))
if H&64==0{c=k
o=j
goto a
}
d=j
e=6
goto b
n: *_i32(a,uint32(l0))=l1
t=0
Fn13876(m,t,8485986,t)
a=m.M
D=m.ExcPending
if D!=0{goto d
}
E= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+E)+8)=0
F= *_i32(a,uint32(l0))
p=F
goto c
l:K= *_i32(a,uint32(u))
v=K+16
goto m
}
func Fn13018(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,g,h,c,i,u,v,w,x,d,b,e,y,j,z,k int32
var A,B,C,D,l,E,n,F,G,o,p,H,I,J,q,r int32
var K,s,L,N,f int32
_,_=F,I
*_i32(a,uint32(l0))=l1
t= *_i32(a,uint32(l1)+4)
g=l0+t
h=int32(*_u8(a,uint32(g)+8))
c= *_i32(a,uint32(l1)+8)
i=l0+c
u=int32(*_u8(a,uint32(i)+8))
if h!=u{goto f
}
if uint32(h)<4{goto g
}
v=Fn13691(m,g,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l1)+8)
d=x
b=v
b:e=l0+d
y=int32(*_u8(a,uint32(e)+9))
if y==0{goto c
}
j= *_i32(a,uint32(e))
z= *_i32(a,uint32(j))
k=z-1
*_i32(a,uint32(j))=k
if k!=0{goto c
}
A= *_i32(a,uint32(e))
Fn13802(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:C= *(*int32)(unsafe.Add(a,_consts[39]))
if C!=0{goto h
}
l=int32(*_u8(a,uint32(l1)+27))
if l!=18{goto i
}
if b!=0{goto j
}
F=27830836
G= *(*int32)(unsafe.Add(a,_consts[94]))
o=G-1
*(*int32)(unsafe.Add(a,_consts[94]))=o
p= *_i32(a,uint32(l1)+36)
if o==0{goto k
}
l:H=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if H==1{s=p
goto d
}
f=p
e:return f
f:d=c
b=0
goto b
g:d=c
b=1
goto b
a:return 0
h:D= *_i32(a,uint32(l0))
return D
d:L=Fn12112(m,l0,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f=L
goto e
m:if b==0{goto n
}
I=27830836
J= *(*int32)(unsafe.Add(a,_consts[94]))
q=J-1
*(*int32)(unsafe.Add(a,_consts[94]))=q
r= *_i32(a,uint32(l1)+36)
if q==0{goto o
}
p:K=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if K!=1{f=r
goto e
}
s=r
goto d
i:if l==34{goto m
}
E= *_i32(a,uint32(l1)+12)
if b!=0{goto q
}
n=2
r: *_i32(a,uint32(l0+E)+8)=n
return l1+28
q:n=3
goto r
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[94]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
n:return l1+56
o: *(*int32)(unsafe.Add(a,_consts[94]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
}
func Fn13662(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,j,k,l,d,n,o,b,p,q,c,r,s,t,u,v int32
var g,w,x,y,z,A,h,B,C,D,E,F,G,H,I,J int32
var K,L,i,N,O,P,e int32
var Q,R int64
_=O
f=0
j=m.G0
k=m.G4
if j-k<65536{goto g
}
l=m.G0
d=l-32
m.G0=d
n=int32(*_u8(a,uint32(l1)+8))
if n==10{goto h
}
b=l1
i:p=int32(*_u8(a,uint32(l2)+8))
if p==10{goto j
}
c=l2
k:r=Fn13663(m,l0,b,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{e=f
goto b
}
t=int32(*_u8(a,uint32(b)+8))
if t!=8{goto d
}
u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+20)
g= *_i32(a,uint32(v)+92)
if g==0{goto d
}
w=m.T0[g].(func(*base.Module,int32,int32,int32,int32)int32)(m,12,l0,b,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto c
}
e=f
b:m.G0=d+32
return e
g:base.Wasm_trap_unreachable()
for{}
h:o= *_i32(a,uint32(l1))
b=o+8
goto i
j:q= *_i32(a,uint32(l2))
c=q+8
goto k
a:return 0
c:D=int32(*_u8(a,uint32(b)+8))
if D&254==4{goto l
}
F=Fn13658(m,b,d+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F== -1{goto m
}
n:H=int32(*_u8(a,uint32(c)+8))
if H&254==4{goto o
}
J=Fn13658(m,c,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!= -1{goto e
}
m:Fn13659(m,9511224,b,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i= -1
if l0==b{e=i
goto b
}
*_i32(a,uint32(l0)+8)=0
e=i
goto b
d:y=int32(*_u8(a,uint32(c)+8))
if y!=8{goto c
}
z= *_i32(a,uint32(c))
A= *_i32(a,uint32(z)+20)
h= *_i32(a,uint32(A)+92)
if h==0{goto c
}
B=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,12,l0,b,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{e=f
goto b
}
goto c
e:if l0==b{goto p
}
f:O=Fn13663(m,l0,d+16,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=f
goto b
l:Q= *_i64(a,uint32(b))
E= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+24)=E
*_i64(a,uint32(d)+16)=Q
goto n
o:R= *_i64(a,uint32(c))
I= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+8)=I
*_i64(a,uint32(d))=R
goto e
p:Fn13803(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto f
goto f
}
func Fn13840(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,c,g,H,I,J,s,K,d,t,L,N,O,P,j,Q int32
var R,b,u,k,S,T,l,n,f,v,h,w,x,o,U,y int32
var z,A,V,e,W,X,Y,Z,aa,B,ab,ac,ad,ae,C,D int32
var p int32
var E,q,F,r,i,af int64
_,_,_,_=T,W,Y,ad
G=m.G0
c=G-16
m.G0=c
if l1!=0{p=0
goto d
}
g=Fn11440(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0-32))
Fn13253(m,g,I,501,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
s= *_i32(a,uint32(l0-36))
if s==0{p=g
goto d
}
K= *_i32(a,uint32(l0-40))
d=K
t=s<<5
e:L=int32(*_u8(a,uint32(d+8)))
if L!=0{goto f
}
g:C=32
D=t-C
if D!=0{d=d+C
t=D
goto e
}
p=g
d:m.G0=c+16
return p
a:return 0
f:N= *_i32(a,uint32(d+16))
O=Fn13254(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=O
j=N<<3
Q= *_i32(a,uint32(j))
*_i32(a,uint32(j))=Q+1
R=m.G0
b=R-32
m.G0=b
*_i32(a,uint32(b)+16)=776
*_i32(a,uint32(b)+8)=j
u= *_i32(a,uint32(c))
k=int32(*(*int8)(unsafe.Add(a,_consts[97])))
if 57<k{goto c
}
if k<=47{goto h
}
i:T=8418371
l=3
n=b+24
f=0
v=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
h=base.B2i32(v==45)
E=int64(*_i8(a,uint32(h)+uint32(_consts[97])))
if 1&base.B2i32(E==48)!=0{e=f
goto b
}
if 19<l-h{e=f
goto b
}
q=E-48
*_i64(a,uint32(n))=q
if v==45{goto j
}
w=1
k:if l!=w{goto l
}
i=q
m:V=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if V==45{goto n
}
if i<0{e=f
goto b
}
o:e=1
b:if e==0{goto c
}
af= *_i64(a,uint32(b)+24)
W=Fn13303(m,u,af,b+8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
p:m.G0=b+32
aa=int32(*_u8(a,uint32(d+9)))
if aa!=0{goto q
}
r:Fn11557(m,c,8884994,5,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn13302(m,g,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto g
c:Y=Fn13293(m,u,8418371,3,b+8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto p
h:if k!=45{goto c
}
S=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if uint32((S-58)&255)<246{goto c
}
goto i
j:w=2
goto k
l:x=h^ -1+l
F=q
o=h+8418372
s:U=int32(*_u8(a,uint32(o)))
y=U-48
if 9<uint32(y&255){e=f
goto b
}
r=F*10+base.I64_extend_i32_u(y)&255
*_i64(a,uint32(n))=r
z=1
A=x-z
if A!=0{x=A
F=r
o=o+z
goto s
}
i=r
goto m
n:if i-1<0{e=f
goto b
}
*_i64(a,uint32(n))=0-i
goto o
q:B= *_i32(a,uint32(d))
ab= *_i32(a,uint32(B))
*_i32(a,uint32(B))=ab+1
goto r
}
func Fn14257(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,o,p,q,r,s,i,t,u,v,w,b,e,x int32
var j,c,y,d,z,k,l,n,A,B,C,D,E,F,G,H int32
var I int32
_,_,_,_,_,_,_=p,r,t,v,C,E,H
f= *(*int32)(unsafe.Add(a,_consts[99]))
if 536870911-f<l1{goto d
}
b= *(*int32)(unsafe.Add(a,_consts[103]))
e=l1+f
if e<0{goto e
}
if b==0{goto c
}
x= *(*int32)(unsafe.Add(a,_consts[104]))
if x<=e{goto c
}
d=b
b:z= *(*int32)(unsafe.Add(a,_consts[99]))
k= *(*int32)(unsafe.Add(a,_consts[105]))
l=z-k+1
if l!=0{goto f
}
g:if l1!=0{goto h
}
i:C=28158652
D= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=D+l1
E=28158648
F= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=F+l1
return
d:g= *(*int32)(unsafe.Add(a,_consts[100]))
h= *(*int32)(unsafe.Add(a,_consts[101]))
if h!=0{goto j
}
k:r=Fn37926(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[106]))
t=Fn37942(m,7,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn37926(m,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
j:o= *(*int32)(unsafe.Add(a,_consts[102]))
p=Fn37951(m,o,1,h,g)
a=m.M
q=m.ExcPending
if q==0{*(*int32)(unsafe.Add(a,_consts[101]))=0
goto k
}
a:return
l:G= *(*int32)(unsafe.Add(a,_consts[106]))
H=Fn37951(m,9722571,24,1,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:d=b
goto b
c:j=e<<1- -64
*(*int32)(unsafe.Add(a,_consts[104]))=j
c=Fn38025(m,b,j)
a=m.M
if c==0{goto l
}
*(*int32)(unsafe.Add(a,_consts[103]))=c
if b!=0{d=c
goto b
}
y=0
*_u8(a,uint32(c))=uint8(y)
d=c
goto b
f:n=d+k
base.MemoryCopy(m,n+l1,n,l)
goto g
h:A= *(*int32)(unsafe.Add(a,_consts[103]))
B= *(*int32)(unsafe.Add(a,_consts[105]))
base.MemoryCopy(m,A+B,l0,l1)
goto i
}
func Fn14306(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,f,z,h,c,l,A,B,n,C,o,D,p,q,g,E int32
var r,i,d,j,F,s,k,G,t,H,I,J,K,L,N,O int32
var P,Q,R,u,S,v,T,U,V,w,W,X,Y,x,Z,aa int32
var ab,ac,b int32
var e,ad,ae int64
_=ab
y=m.G0
f=y-16
m.G0=f
z= *_i32(a,uint32(l1)+28)
h=z+l2*20
e=base.I64_extend_i32_u(h)
c= *(*int32)(unsafe.Add(a,_consts[107]))
if c==0{goto d
}
l=0
A=int32(*_u8(a,uint32(c)+8))
if A&4!=0{goto h
}
o= *_i32(a,uint32(c)+16)
D= *_i32(a,uint32(c)+12)
p= *_i32(a,uint32(o+(D|base.I32_wrap_i64(e))<<2))
if p== -1{i=l
goto c
}
q=p
i:g=q+o
ae= *_i64(a,uint32(g)+16)
if ae!=e{goto e
}
E= *_i32(a,uint32(g)+24)
if E!=0{goto e
}
d=g
f:if d==0{goto d
}
j= *_i32(a,uint32(d))
F= *_i32(a,uint32(d)+4)
s= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l0)+8)=s
*_i32(a,uint32(l0)+4)=F
*_i32(a,uint32(l0))=j
k=0
if s&65280==k{b=k
goto b
}
G= *_i32(a,uint32(j))
*_i32(a,uint32(j))=G+1
b=k
b:m.G0=f+16
return b
d:t= -1
H=Fn11646(m,l0,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{goto j
}
N=int32(*_u8(a,uint32(l0)+8))
if N!=11{b=0
goto b
}
O= *_i32(a,uint32(l1)+12)
P=Fn12019(m,l0,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto k
}
V= *(*int32)(unsafe.Add(a,_consts[107]))
if V==0{goto l
}
m:Y=int32(*_u8(a,uint32(l0)+9))
if Y!=0{goto n
}
o:aa= *(*int32)(unsafe.Add(a,_consts[107]))
ab=Fn13300(m,aa,e,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b=0
goto b
c:d=i
goto f
h:ad=int64(*_u32(a,uint32(c)+20))
if uint64(e)<uint64(ad){goto p
}
q:d=0
goto f
p:B= *_i32(a,uint32(c)+16)
n=B+base.I32_wrap_i64(e)<<4
C=int32(*_u8(a,uint32(n)+8))
if C!=0{i=n
goto c
}
goto q
r:i=l
goto c
e:r= *_i32(a,uint32(g)+12)
if r!= -1{q=r
goto i
}
goto r
a:return 0
j:J= *(*int32)(unsafe.Add(a,_consts[39]))
if J!=0{b=t
goto b
}
K= *_i32(a,uint32(h))
*_i32(a,uint32(f))=K+20
Fn13876(m,0,8610978,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b=t
goto b
k:R=int32(*_u8(a,uint32(l0)+9))
if R==0{goto g
}
u= *_i32(a,uint32(l0))
S= *_i32(a,uint32(u))
v=S-1
*_i32(a,uint32(u))=v
if v!=0{goto g
}
T= *_i32(a,uint32(l0))
Fn13802(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
g: *_i32(a,uint32(l0)+8)=0
b= -1
goto b
l:w=Fn11440(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[107]))=w
Fn13253(m,w,8,501,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto m
n:x= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(x))
*_i32(a,uint32(x))=Z+1
goto o
}
func Fn14474(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,j,k,b,l,n,o,p,q,r,s,t,u,v,w int32
var x,y,z,A,d,B,C,e,f,D,E,g,h,F int32
var G,H,I int64
c=0
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
if l1==0{goto c
}
b=Fn14741(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+24)=n
G= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=G
H= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=H
I= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=I
o= *_i32(a,uint32(l1))
p=Fn14474(m,l0,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b))=p
r= *_i32(a,uint32(l0)+uint32(_consts[108]))
s= *_i32(a,uint32(l1)+20)
t=Fn14437(m,r,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+20)=t
v= *_i32(a,uint32(l0)+uint32(_consts[108]))
w= *_i32(a,uint32(l1)+24)
x=Fn14437(m,v,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+24)=x
z=Fn14627(m,l0,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+4)=z
d= *_i32(a,uint32(l1)+8)
if d!=0{goto d
}
e=c
e: *_i32(a,uint32(b)+8)=e
f= *_i32(a,uint32(l1)+12)
if f!=0{goto f
}
g=c
g: *_i32(a,uint32(b)+12)=g
h=b
h:F=m.G0
m.G0=F+32
return h
b:base.Wasm_trap_unreachable()
for{}
c:h=0
goto h
a:return 0
d:B=Fn14719(m,l0,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=B
goto e
f:D=Fn14719(m,l0,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=D
goto g
}
func Fn14505(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,p,D,q,E,b,g,h,r,c,s,F,G,H,i,I int32
var t,u,v,w,x,y,d,j,e,J,z,K,L,N,k,l int32
var n,o,A,O,B,C int32
f=0
p= *_i32(a,uint32(l0)+12)
if l1==f{b=f
goto a
}
D=int32(*_u8(a,uint32(l1)))
if D==0{b=f
goto a
}
q=1
E=Fn37997(m,l1+q)
a=m.M
b=E+q
a:g=p+b
h= *_i32(a,uint32(l0)+8)
if uint32(g)<uint32(h){goto b
}
if h!=0{goto d
}
r=256
e:c=r
f:if uint32(c)<=uint32(g){c=c<<1
goto f
}
s= *_i32(a,uint32(l0))
F= *_i32(a,uint32(l0)+4)
G= *_i32(a,uint32(s))
H= *_i32(a,uint32(G)+4)
i=m.T0[H].(func(*base.Module,int32,int32,int32)int32)(m,s,F,c<<2)
a=m.M
I=m.ExcPending
if I!=0{goto g
}
if i==0{goto b
}
t= *_i32(a,uint32(l0)+8)
u=(c-t)<<2
if u!=0{goto h
}
i: *_i32(a,uint32(l0)+4)=i
*_i32(a,uint32(l0)+8)=c
b:if b==0{goto c
}
v=b&3
w=p<<2
x= *_i32(a,uint32(l0)+4)
y=0
if 4<=uint32(b){goto j
}
l=y
k:n=x+(l<<2+w)
o=l1+l
A=v
l:O=int32(*_i8(a,uint32(o)))
*_i32(a,uint32(n))=O
B=1
C=A-B
if C!=0{n=n+4
o=o+B
A=C
goto l
}
c: *_i32(a,uint32(l0)+12)=g
return
d:r=h
goto e
g:return
h:base.MemoryFill(m,i+t<<2,int32(0),u)
goto i
j:d=w+x
j=y
m:e=l1+j
J=int32(*_i8(a,uint32(e)))
*_i32(a,uint32(d))=J
z=4
K=int32(*_i8(a,uint32(e+1)))
*_i32(a,uint32(d+z))=K
L=int32(*_i8(a,uint32(e+2)))
*_i32(a,uint32(d+8))=L
N=int32(*_i8(a,uint32(e+3)))
*_i32(a,uint32(d+12))=N
k=j+z
if b&-4!=k{d=d+16
j=k
goto m
}
if v==0{goto c
}
l=k
goto k
}
func Fn14553(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var v,w,x,y,o,p,z,b,A,B,C,D,E,h,c,q int32
var f,F,i,d,G,H,I,j,J,K,k,e,L,r,N,O int32
var l,g,n,s,P,t,Q,R,S,T,u,U,V int32
v=m.G0
w=m.G4
if v-w<65536{goto m
}
x=m.G0
m.G0=x-32
y= *_i32(a,uint32(l0)+68)
o=0
*_i32(a,uint32(y)+100)=o
p=Fn14735(m,l0,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if p!=0{goto n
}
e:V=m.G0
m.G0=V+32
return
m:base.Wasm_trap_unreachable()
for{}
a:return
n:b=p
o:A= *_i32(a,uint32(b)+28)
B= *_i32(a,uint32(l1)+28)
if A!=B{goto f
}
C= *_i32(a,uint32(b)+44)
if C!=6{goto f
}
Fn14716(m,l0,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+56)=1
Fn14541(m,l0,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto e
f:h= *_i32(a,uint32(b)+44)
if 13<uint32(h){goto d
}
if int32(1)<<(uint(h)%32)&7948==0{goto p
}
*_i32(a,uint32(b))=l1
i= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=i
if i==0{goto g
}
*_i32(a,uint32(i)+8)=b
h: *_i32(a,uint32(l1)+16)=b
q:e=1
c:if e!=0{goto b
}
L= *_i32(a,uint32(b)+44)
if L!=5{goto i
}
r= *_i32(a,uint32(b)+28)
if r==0{goto i
}
N= *_i32(a,uint32(r))
switch N-78{case 0:goto r
case 1:goto j
default:}
i:Fn14607(m,l0,l1,b,565,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:u=Fn14735(m,l0,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if u!=0{b=u
goto o
}
goto e
k: *_i32(a,uint32(b))=c
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(c)+12)=b
goto q
s: *_i32(a,uint32(c)+16)=b
goto k
g: *_i32(a,uint32(l1)+12)=b
goto h
d:d=0
G= *_i32(a,uint32(b)+28)
if G==d{e=d
goto c
}
H=Fn14580(m,b)
a=m.M
if H==0{e=d
goto c
}
I=Fn14583(m,b)
a=m.M
if I==0{e=d
goto c
}
j= *_i32(a,uint32(b)+28)
if j!=0{goto t
}
u:K=int32(*_u8(a,uint32(j)+9))
if K&224==0{e=d
goto c
}
*_i32(a,uint32(b))=l1
k= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=k
if k==0{goto g
}
*_i32(a,uint32(k)+8)=b
goto h
p:if h!=13{goto d
}
c=l1
v:if c==0{goto d
}
q= *_i32(a,uint32(c))
if q!=0{c=q
goto v
}
f= *_i32(a,uint32(c)+12)
if f==0{goto s
}
F= *_i32(a,uint32(f)+44)
if F==13{goto d
}
*_i32(a,uint32(f)+4)=b
goto k
t:J= *_i32(a,uint32(j))
if J!=0{e=d
goto c
}
goto u
j: *_i32(a,uint32(b))=l1
l= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=l
if l!=0{goto w
}
*_i32(a,uint32(l1)+12)=b
x: *_i32(a,uint32(l1)+16)=b
g= *_i32(a,uint32(b)+28)
if g==0{goto b
}
n= *_i32(a,uint32(l0)+68)
s= *_i32(a,uint32(g)+16)
if s&1!=0{goto y
}
if s&16!=0{goto l
}
*_i32(a,uint32(n)+16)=0
l:t= *_i32(a,uint32(g)+20)
if t==0{goto b
}
Q= *_i32(a,uint32(b)+44)
if Q==7{goto b
}
*_i32(a,uint32(n)+72)=b
m.T0[t].(func(*base.Module,int32,int32,int32))(m,l0,b,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
r:Fn14607(m,l0,l1,b,561,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto j
w: *_i32(a,uint32(l)+8)=b
goto x
y: *_i32(a,uint32(n)+8)=0
P= *_i32(a,uint32(g)+20)
if P!=0{goto l
}
goto b
goto b
}
func Fn14554(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,A,B,o,p,C,b,D,E,F,G,H,h,c,q int32
var g,I,i,d,J,K,L,j,N,O,k,e,P,f,r,s int32
var t,Q,R,l,n,u,S,v,T,w,U,x,V,W int32
y=m.G0
z=m.G4
if y-z<65536{goto l
}
A=m.G0
m.G0=A-32
B= *_i32(a,uint32(l0)+68)
o=0
*_i32(a,uint32(B)+100)=o
p=Fn14735(m,l0,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if p!=0{goto m
}
n:x=0
Fn14607(m,l0,l1,x,602,x)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
o:W=m.G0
m.G0=W+32
return
l:base.Wasm_trap_unreachable()
for{}
a:return
m:b=p
p:D= *_i32(a,uint32(b)+28)
E= *_i32(a,uint32(l1)+28)
if D!=E{goto e
}
F= *_i32(a,uint32(b)+44)
if F!=6{goto e
}
Fn14716(m,l0,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+56)=1
Fn14541(m,l0,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto o
e:h= *_i32(a,uint32(b)+44)
if 13<uint32(h){goto d
}
if int32(1)<<(uint(h)%32)&7948==0{goto q
}
*_i32(a,uint32(b))=l1
i= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=i
if i==0{goto f
}
*_i32(a,uint32(i)+8)=b
g: *_i32(a,uint32(l1)+16)=b
r:e=1
b:if e!=0{goto c
}
P= *_i32(a,uint32(b)+44)
if P!=5{goto h
}
f= *_i32(a,uint32(b)+28)
if f==0{goto h
}
r= *_i32(a,uint32(f))
s=r-78
if int32(1)<<(uint(s)%32)&65539!=0{goto s
}
t=0
t:if t!=0{goto i
}
if r==130{goto i
}
h:Fn14607(m,l0,l1,b,565,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c:w=Fn14735(m,l0,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if w!=0{b=w
goto p
}
goto n
j: *_i32(a,uint32(b))=c
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(c)+12)=b
goto r
u: *_i32(a,uint32(c)+16)=b
goto j
f: *_i32(a,uint32(l1)+12)=b
goto g
d:d=0
J= *_i32(a,uint32(b)+28)
if J==d{e=d
goto b
}
K=Fn14580(m,b)
a=m.M
if K==0{e=d
goto b
}
L=Fn14583(m,b)
a=m.M
if L==0{e=d
goto b
}
j= *_i32(a,uint32(b)+28)
if j!=0{goto v
}
w:O=int32(*_u8(a,uint32(j)+9))
if O&224==0{e=d
goto b
}
*_i32(a,uint32(b))=l1
k= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=k
if k==0{goto f
}
*_i32(a,uint32(k)+8)=b
goto g
q:if h!=13{goto d
}
c=l1
x:if c==0{goto d
}
q= *_i32(a,uint32(c))
if q!=0{c=q
goto x
}
g= *_i32(a,uint32(c)+12)
if g==0{goto u
}
I= *_i32(a,uint32(g)+44)
if I==13{goto d
}
*_i32(a,uint32(g)+4)=b
goto j
v:N= *_i32(a,uint32(j))
if N!=0{e=d
goto b
}
goto w
i: *_i32(a,uint32(b))=l1
l= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=l
if l!=0{goto y
}
*_i32(a,uint32(l1)+12)=b
z: *_i32(a,uint32(l1)+16)=b
n= *_i32(a,uint32(l0)+68)
u= *_i32(a,uint32(f)+16)
if u&1!=0{goto A
}
if u&16!=0{goto k
}
*_i32(a,uint32(n)+16)=0
k:v= *_i32(a,uint32(f)+20)
if v==0{goto c
}
*_i32(a,uint32(n)+72)=b
m.T0[v].(func(*base.Module,int32,int32,int32))(m,l0,b,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
s:t=base.B2i32(uint32(s)<=16)
goto t
y: *_i32(a,uint32(l)+8)=b
goto z
A: *_i32(a,uint32(n)+8)=0
S= *_i32(a,uint32(f)+20)
if S!=0{goto k
}
goto c
goto c
}
func Fn14555(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,x,o,y,p,h,q,z,b,A,B,C,D,i,c,r int32
var f,E,j,d,F,G,H,k,I,J,l,e,K,s,L,t int32
var N,O,P,n,u,Q,R,S,T,U,V,W,X,v,Y,Z int32
var aa,w,ab int32
g=0
x= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(x)+100)=g
if l1==g{goto e
}
o= *_i32(a,uint32(l1)+28)
if o==0{goto e
}
y= *_i32(a,uint32(o))
if y!=110{goto e
}
p=1
h=2
n:q=Fn14735(m,l0,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if q!=0{goto o
}
p:Z= *_i32(a,uint32(l1)+28)
aa=int32(*_u8(a,uint32(Z)+17))
if aa&128!=0{goto f
}
w=0
Fn14607(m,l0,l1,w,602,w)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f:return
e:p=g
h=1
goto n
a:return
o:b=q
q:A= *_i32(a,uint32(b)+28)
B= *_i32(a,uint32(l1)+28)
if A!=B{goto g
}
C= *_i32(a,uint32(b)+44)
if C!=6{goto g
}
Fn14716(m,l0,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+56)=1
r:Fn14541(m,l0,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto f
c:v=Fn14735(m,l0,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if v!=0{b=v
goto q
}
goto p
h:Fn14716(m,l0,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
g:i= *_i32(a,uint32(b)+44)
if 13<uint32(i){goto d
}
if int32(1)<<(uint(i)%32)&7948==0{goto s
}
*_i32(a,uint32(b))=l1
j= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=j
if j==0{goto i
}
*_i32(a,uint32(j)+8)=b
j: *_i32(a,uint32(l1)+16)=b
t:e=1
b:if e!=0{goto c
}
if b==0{goto u
}
K= *_i32(a,uint32(b)+44)
s=base.B2i32(K==4)
v:if s!=0{goto w
}
u= *_i32(a,uint32(b)+28)
if u==0{goto k
}
Q= *_i32(a,uint32(u)+16)
if Q&1040!=16{goto k
}
Fn14607(m,l0,l1,b,565,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto h
l: *_i32(a,uint32(b))=c
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(c)+12)=b
goto t
x: *_i32(a,uint32(c)+16)=b
goto l
i: *_i32(a,uint32(l1)+12)=b
goto j
d:d=0
F= *_i32(a,uint32(b)+28)
if F==d{e=d
goto b
}
G=Fn14580(m,b)
a=m.M
if G==0{e=d
goto b
}
H=Fn14583(m,b)
a=m.M
if H==0{e=d
goto b
}
k= *_i32(a,uint32(b)+28)
if k!=0{goto y
}
z:J=int32(*_u8(a,uint32(k)+9))
if J&224==0{e=d
goto b
}
*_i32(a,uint32(b))=l1
l= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=l
if l==0{goto i
}
*_i32(a,uint32(l)+8)=b
goto j
s:if i!=13{goto d
}
c=l1
A:if c==0{goto d
}
r= *_i32(a,uint32(c))
if r!=0{c=r
goto A
}
f= *_i32(a,uint32(c)+12)
if f==0{goto x
}
E= *_i32(a,uint32(f)+44)
if E==13{goto d
}
*_i32(a,uint32(f)+4)=b
goto l
y:I= *_i32(a,uint32(k))
if I!=0{e=d
goto b
}
goto z
u:s=0
goto v
w:L= *_i32(a,uint32(l1)+12)
t=0
if p|base.B2i32(L!=t)==t{goto B
}
C:O= *_i32(a,uint32(b)+36)
P= *_i32(a,uint32(b)+40)
if uint32(P)<=uint32(O){goto h
}
*_i32(a,uint32(b))=l1
n= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=n
if n!=0{goto D
}
*_i32(a,uint32(l1)+12)=b
*_i32(a,uint32(l1)+16)=b
goto c
B:Fn14541(m,l0,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto C
D: *_i32(a,uint32(n)+8)=b
*_i32(a,uint32(l1)+16)=b
goto c
k:S= *_i32(a,uint32(l1)+28)
T=int32(*_u8(a,uint32(S)+17))
if T&128==0{goto E
}
m:V= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(V)+12)=1
goto r
E:Fn14607(m,l0,l1,b,601,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto m
goto m
}
func Fn14719(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,f,g,b,h,e,i,j,k,l,n,o,p,q,r int32
var s int32
var t,u int64
c= *_i32(a,uint32(l0)+68)
d= *_i32(a,uint32(c)+124)
f= *_i32(a,uint32(d))
g= *_i32(a,uint32(f))
b=m.T0[g].(func(*base.Module,int32,int32)int32)(m,d,68)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
base.MemoryFill(m,b,int32(0),int32(68))
*_i32(a,uint32(b)+44)=4
t= *_i64(a,uint32(c))
*_i64(a,uint32(b)+48)=t
e= *_i32(a,uint32(c)+92)
*_i32(a,uint32(b)+40)=e
*_i32(a,uint32(b)+36)=e
if l1!=0{goto b
}
c:return b
a:return 0
b:i= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=i
j= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(b)+44)=j
u= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(b)+56)=u
k= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b)+28)=k
l= *_i32(a,uint32(l0)+uint32(_consts[108]))
n= *_i32(a,uint32(l1)+32)
o=Fn14437(m,l,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+32)=o
q= *_i32(a,uint32(l1)+20)
r=Fn14474(m,l0,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+20)=r
goto c
}
func Fn14784(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,s,g,L,t,N,u,v,w,h,x,i,d,O,y,e int32
var j,b,z,A,B,C,D,k,l,n,f,o,E,F,p,q int32
var G,H,r,I,J,K int32
c= *_i32(a,uint32(l1))
s=c<<2+4
if s!=0{goto a
}
b:if l3!=0{goto c
}
K=0
*_i32(a,uint32(l1))=K
return K
a:base.MemoryFill(m,l0,int32(0),s)
goto b
c:g=l2
d:L=int32(*_u8(a,uint32(g)))
t=l0+L<<2
N= *_i32(a,uint32(t))
u=1
*_i32(a,uint32(t))=N+u
v=g+u
if uint32(v)<uint32(l2+l3){g=v
goto d
}
w=2
h=l0+c<<(uint(w)%32)
x=c+w
i=c+1
e:d=x-1
O= *_i32(a,uint32(h))
if O==0{h=h-4
x=d
i=i+3
goto e
}
y=d-1
*_i32(a,uint32(l1))=y
e=0
if 3<=uint32(y){goto f
}
E=e
F=e
g:p=E
q=l0+F<<2
G=i&3
h:H= *_i32(a,uint32(q))
if uint32(p)<uint32(H){goto i
}
r=p
j:I=G-1
if I!=0{p=r
q=q+4
G=I
goto h
}
J=r
k:return J
f:j=e
b=l0
z=e
l:A= *_i32(a,uint32(b+12))
B= *_i32(a,uint32(b+8))
C= *_i32(a,uint32(b+4))
D= *_i32(a,uint32(b))
if uint32(j)<uint32(D){goto m
}
k=j
n:if uint32(k)<uint32(C){goto o
}
l=k
p:if uint32(l)<uint32(B){goto q
}
n=l
r:if uint32(n)<uint32(A){goto s
}
f=n
t:o=z+4
if d&-4!=o{j=f
b=b+16
z=o
goto l
}
if d&3==0{J=f
goto k
}
E=f
F=o
goto g
m:k=D
goto n
o:l=C
goto p
q:n=B
goto r
s:f=A
goto t
i:r=H
goto j
}
func Fn14906(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,f,g,h,D,o,i,j,k,E,l,F,p,G,q int32
var r,s,c,t,H,u,n,v,I,w,x,e,J,y,K,z int32
var A,B,L,C int32
d= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+28)
f=d+b
if uint32(f)<=uint32(l1){g=l1-d
if uint32(g)<=uint32(b){}else{h= -1
D= *_i32(a,uint32(l0)+188)
o=1
i=int32(int64(h<<(uint(D-o)%32))^int64(h))
j= *_i32(a,uint32(l0)+100)
k= *_i32(a,uint32(l0)+92)
E= *_i32(a,uint32(l0)+192)
l=32-E
if(l1-f)&o!=0{F= *_i32(a,uint32(f))
p=k+int32(uint32(F*-1640531535)>>(uint(l)%32))<<2
G= *_i32(a,uint32(p))
*_i32(a,uint32(p))=b
q=j+b&i<<3
r=1
*_i32(a,uint32(q)+4)=r
*_i32(a,uint32(q))=G
s=b+r
}else{s=b
}
if b^h+l1==d{}else{c=s
for{t=c+d
H= *_i32(a,uint32(t))
u= -1640531535
n=2
v=k+int32(uint32(H*u)>>(uint(l)%32))<<(uint(n)%32)
I= *_i32(a,uint32(v))
*_i32(a,uint32(v))=c
w=3
x=j+c&i<<(uint(w)%32)
e=1
*_i32(a,uint32(x)+4)=e
*_i32(a,uint32(x))=I
J= *_i32(a,uint32(t+e))
y=k+int32(uint32(J*u)>>(uint(l)%32))<<(uint(n)%32)
K= *_i32(a,uint32(y))
z=c+e
*_i32(a,uint32(y))=z
A=j+i&z<<(uint(w)%32)
*_i32(a,uint32(A)+4)=e
*_i32(a,uint32(A))=K
B=c+n
if uint32(B)<uint32(g){c=B
continue
}
break
break
}
}
}
*_i32(a,uint32(l0)+28)=g
L=Fn14935(m,l0,l1,l2,l3,4,0)
a=m.M
C=L
}else{C=0
}
return C
}
func Fn14910(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,f,g,h,D,o,i,j,k,E,l,F,p,G,q int32
var r,s,c,t,H,u,n,v,I,w,x,e,J,y,K,z int32
var A,B,L,C int32
d= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+28)
f=d+b
if uint32(f)<=uint32(l1){g=l1-d
if uint32(g)<=uint32(b){}else{h= -1
D= *_i32(a,uint32(l0)+188)
o=1
i=int32(int64(h<<(uint(D-o)%32))^int64(h))
j= *_i32(a,uint32(l0)+100)
k= *_i32(a,uint32(l0)+92)
E= *_i32(a,uint32(l0)+192)
l=32-E
if(l1-f)&o!=0{F= *_i32(a,uint32(f))
p=k+int32(uint32(F*-1640531535)>>(uint(l)%32))<<2
G= *_i32(a,uint32(p))
*_i32(a,uint32(p))=b
q=j+b&i<<3
r=1
*_i32(a,uint32(q)+4)=r
*_i32(a,uint32(q))=G
s=b+r
}else{s=b
}
if b^h+l1==d{}else{c=s
for{t=c+d
H= *_i32(a,uint32(t))
u= -1640531535
n=2
v=k+int32(uint32(H*u)>>(uint(l)%32))<<(uint(n)%32)
I= *_i32(a,uint32(v))
*_i32(a,uint32(v))=c
w=3
x=j+c&i<<(uint(w)%32)
e=1
*_i32(a,uint32(x)+4)=e
*_i32(a,uint32(x))=I
J= *_i32(a,uint32(t+e))
y=k+int32(uint32(J*u)>>(uint(l)%32))<<(uint(n)%32)
K= *_i32(a,uint32(y))
z=c+e
*_i32(a,uint32(y))=z
A=j+i&z<<(uint(w)%32)
*_i32(a,uint32(A)+4)=e
*_i32(a,uint32(A))=K
B=c+n
if uint32(B)<uint32(g){c=B
continue
}
break
break
}
}
}
*_i32(a,uint32(l0)+28)=g
L=Fn14935(m,l0,l1,l2,l3,4,2)
a=m.M
C=L
}else{C=0
}
return C
}
func Fn14932(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,f,g,h,D,o,i,j,k,E,l,F,p,G,q int32
var r,s,c,t,H,u,n,v,I,w,x,e,J,y,K,z int32
var A,B,L,C int32
d= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+28)
f=d+b
if uint32(f)<=uint32(l1){g=l1-d
if uint32(g)<=uint32(b){}else{h= -1
D= *_i32(a,uint32(l0)+188)
o=1
i=int32(int64(h<<(uint(D-o)%32))^int64(h))
j= *_i32(a,uint32(l0)+100)
k= *_i32(a,uint32(l0)+92)
E= *_i32(a,uint32(l0)+192)
l=32-E
if(l1-f)&o!=0{F= *_i32(a,uint32(f))
p=k+int32(uint32(F*-1640531535)>>(uint(l)%32))<<2
G= *_i32(a,uint32(p))
*_i32(a,uint32(p))=b
q=j+b&i<<3
r=1
*_i32(a,uint32(q)+4)=r
*_i32(a,uint32(q))=G
s=b+r
}else{s=b
}
if b^h+l1==d{}else{c=s
for{t=c+d
H= *_i32(a,uint32(t))
u= -1640531535
n=2
v=k+int32(uint32(H*u)>>(uint(l)%32))<<(uint(n)%32)
I= *_i32(a,uint32(v))
*_i32(a,uint32(v))=c
w=3
x=j+c&i<<(uint(w)%32)
e=1
*_i32(a,uint32(x)+4)=e
*_i32(a,uint32(x))=I
J= *_i32(a,uint32(t+e))
y=k+int32(uint32(J*u)>>(uint(l)%32))<<(uint(n)%32)
K= *_i32(a,uint32(y))
z=c+e
*_i32(a,uint32(y))=z
A=j+i&z<<(uint(w)%32)
*_i32(a,uint32(A)+4)=e
*_i32(a,uint32(A))=K
B=c+n
if uint32(B)<uint32(g){c=B
continue
}
break
break
}
}
}
*_i32(a,uint32(l0)+28)=g
L=Fn14935(m,l0,l1,l2,l3,4,1)
a=m.M
C=L
}else{C=0
}
return C
}
func Fn15460(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,c,i,j,e,d,f,k,l,t,u,b,n,o,p,q int32
var v,w,g,r,x,y,z,A,B,h int32
s= *_i32(a,uint32(l1))
c=s
f:i=int32(*_u8(a,uint32(c)))
j=0
if l0==j{goto g
}
e=1
d=int32(*_u8(a,uint32(c)))
if uint32((d-48)&255)<10{b=e
goto a
}
if uint32((d&223-65)&255)<26{b=e
goto a
}
if uint32(d-45)<2{b=e
goto a
}
if d==95{b=e
goto a
}
if d==126{b=e
goto a
}
f=base.I32_extend8_s(d)
k= *_i32(a,uint32(l0)+36)
if k&1!=0{goto h
}
if k&4==0{goto i
}
if f<33{b=1
goto a
}
if f==33{b=0
goto a
}
u=int32(*_u8(a,uint32(d)+uint32(_consts[110])))
b=u
a:if b&255!=0{goto b
}
switch i-33{case 0,3,5,6,7,8,9,10,11,14,25,26,28,30,31,58,60:goto b
default:case 4:goto j
}
c:if l0==0{goto d
}
q= *_i32(a,uint32(l0)+32)
if q!=0{goto k
}
l:g= *_i32(a,uint32(l1))
r=c-g
x=int32(*_u8(a,uint32(l0)+36))
if x&2!=0{goto m
}
A=Fn15458(m,g,r)
a=m.M
B=m.ExcPending
if B!=0{goto e
}
h=A
n: *_i32(a,uint32(l0)+32)=h
if h!=0{goto d
}
return-1
b:if i==37{goto o
}
p=1
p:c=c+p
goto f
g:b=j
goto a
h:l=(f-91)&255
if 35<=uint32(l){b=0
goto a
}
t=int32(*_u8(a,uint32(l)+uint32(_consts[109])))
b=t
goto a
i:b=0
goto a
j:n=int32(*_u8(a,uint32(c)+1))
if uint32((n-48)&255)<10{goto q
}
switch n&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:goto c
}
q:o=int32(*_u8(a,uint32(c)+2))
if uint32((o-48)&255)<10{goto b
}
switch o&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto b
default:goto c
}
o:p=3
goto p
d: *_i32(a,uint32(l1))=c
return 0
k:v= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[v].(func(*base.Module,int32))(m,q)
a=m.M
w=m.ExcPending
if w==0{goto l
}
e:return 0
m:y=Fn15577(m,g,r)
a=m.M
z=m.ExcPending
if z!=0{goto e
}
h=y
goto n
}
func Fn15763(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var Z,aa,ab,l,ac,A,ad,B,b,s,C,ae,t,D,u,E int32
var F,G,af,f,ag,ah,ai,n,aj,H,ak,I,c,v,J,al int32
var w,K,x,L,N,O,am,an,ao,P,ap,aq,g,Q,ar,R int32
var S,as,at,au,h,d,T,o,av,U,aw,ax,i,V,ay,p int32
var q,y,z,W,az,X,j,aA,aB,k,e,Y,r,aC int32
Z=m.G0
aa=m.G4
if Z-aa<65536{goto j
}
ab=m.G0
m.G0=ab-32
l=1
if l1==0{r=l
goto h
}
ac= *_i32(a,uint32(l1)+8)
if ac==2{r=l
goto h
}
A= *_i32(a,uint32(l1)+24)
if A<=0{r=l
goto h
}
ad= *_i32(a,uint32(l0)+80)
B=ad&1
b=l
s=16
C=A
k:ae= *_i32(a,uint32(l1)+28)
t=ae+s
D=t-12
u= *_i32(a,uint32(D))
if u<0{e=b
goto c
}
if l2==u{e=b
goto c
}
E=t-16
F= *_i32(a,uint32(E))
if F==0{goto l
}
aw=Fn15762(m,F,l4,base.B2i32(B==0))
a=m.M
if aw==0{e=b
goto c
}
ax= *_i32(a,uint32(D))
if ax!=l3{goto a
}
i= *_i32(a,uint32(E))
if i==l4{k=b
goto d
}
if l4==0{goto a
}
if i==0{goto a
}
V= *_i32(a,uint32(i)+4)
ay= *_i32(a,uint32(l4)+4)
if V!=ay{goto a
}
switch V-2{case 0:goto m
default:case 3:goto n
}
a:k=0
d: *_i32(a,uint32(t))=1
e=k
c:Y=C-1
if Y!=0{b=e
s=s+20
C=Y
goto k
}
r=e
h:aC=m.G0
m.G0=aC+32
return r
j:base.Wasm_trap_unreachable()
for{}
l:G=2
*_i32(a,uint32(l1)+8)=G
af= *_i32(a,uint32(l0)+56)
f= *_i32(a,uint32(af+u<<(uint(G)%32)))
ag=m.G0
ah=m.G4
if ag-ah<65536{goto o
}
ai=m.G0
m.G0=ai-32
n=1
if f==0{o=n
goto i
}
aj= *_i32(a,uint32(f)+8)
if aj==2{o=n
goto i
}
H= *_i32(a,uint32(f)+24)
if H<=0{o=n
goto i
}
ak= *_i32(a,uint32(l0)+80)
I=ak&1
c=n
v=16
J=H
p:al= *_i32(a,uint32(f)+28)
w=al+v
K=w-12
x= *_i32(a,uint32(K))
if x<0{d=c
goto e
}
if l2==x{d=c
goto e
}
L=w-16
N= *_i32(a,uint32(L))
if N==0{goto q
}
ap=Fn15762(m,N,l4,base.B2i32(I==0))
a=m.M
if ap==0{d=c
goto e
}
aq= *_i32(a,uint32(K))
if aq!=l3{goto b
}
g= *_i32(a,uint32(L))
if g==l4{h=c
goto f
}
if l4==0{goto b
}
if g==0{goto b
}
Q= *_i32(a,uint32(g)+4)
ar= *_i32(a,uint32(l4)+4)
if Q!=ar{goto b
}
switch Q-2{case 0:goto r
default:case 3:goto s
}
b:h=0
f: *_i32(a,uint32(w))=1
d=h
e:T=J-1
if T!=0{c=d
v=v+20
J=T
goto p
}
o=d
i:av=m.G0
m.G0=av+32
if o!=0{goto t
}
U=0
u:e=U
goto c
o:base.Wasm_trap_unreachable()
for{}
q:O=2
*_i32(a,uint32(f)+8)=O
am= *_i32(a,uint32(l0)+56)
an= *_i32(a,uint32(am+x<<(uint(O)%32)))
ao=Fn15763(m,l0,an,l2,l3,l4)
a=m.M
if ao!=0{goto v
}
P=0
w:d=P
goto e
v:P=c
goto w
r:at= *_i32(a,uint32(g)+32)
au= *_i32(a,uint32(l4)+32)
if at==au{h=c
goto f
}
goto b
s:R= *_i32(a,uint32(l4)+20)
S= *_i32(a,uint32(g)+20)
if I!=0{goto x
}
as=Fn15581(m,S,R)
a=m.M
if as==0{goto b
}
h=c
goto f
x:if S!=R{goto b
}
h=c
goto f
t:U=b
goto u
m:aA= *_i32(a,uint32(i)+32)
aB= *_i32(a,uint32(l4)+32)
if aA==aB{k=b
goto d
}
goto a
n:p= *_i32(a,uint32(l4)+20)
q= *_i32(a,uint32(i)+20)
if B!=0{goto y
}
if q==p{goto z
}
if q==0{goto A
}
if p==0{goto B
}
y=q
z=p
C:W=int32(*_u8(a,uint32(y)))
az=int32(*_u8(a,uint32(z)))
if W!=az{goto D
}
X=1
if W!=0{y=y+X
z=z+X
goto C
}
j=1
g:if j==0{goto a
}
k=b
goto d
y:if q!=p{goto a
}
k=b
goto d
z:j=1
goto g
A:j=0
goto g
B:j=0
goto g
D:j=0
goto g
}
func Fn15807(m*base.Module,l0 int32){a:=m.M
var e,x,y,f,z,g,A,h,c,i,B,j,b,k,l,C int32
var D,n,E,o,F,G,H,p,I,J,q,K,L,r,N,s int32
var d,t,O,P,Q,u,R,S,v,T,U,w,V,W,X,Y int32
if l0!=0{goto c
}
d:return
c:e= *_i32(a,uint32(l0)+68)
if e!=0{goto e
}
f:f= *_i32(a,uint32(l0)+96)
if f!=0{goto g
}
h:g= *_i32(a,uint32(l0)+56)
if g!=0{goto i
}
j:h= *_i32(a,uint32(l0)+60)
if h!=0{goto k
}
l:j= *_i32(a,uint32(l0)+64)
if j!=0{goto m
}
n:p= *_i32(a,uint32(l0)+108)
if p!=0{goto o
}
p:q= *_i32(a,uint32(l0)+124)
if q!=0{goto q
}
r:r= *_i32(a,uint32(l0)+84)
if r!=0{goto s
}
t:w= *_i32(a,uint32(l0)+72)
if w==0{goto b
}
V= *_i32(a,uint32(l0)+148)
if V==0{goto b
}
Fn15366(m,w)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:X= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[X].(func(*base.Module,int32))(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto d
e:x= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[x].(func(*base.Module,int32))(m,e)
a=m.M
y=m.ExcPending
if y==0{goto f
}
a:return
g:Fn15792(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto h
i:Fn15165(m,g,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto j
k:c=h
u:i= *_i32(a,uint32(c))
Fn15792(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if i!=0{c=i
goto u
}
goto l
m:b=j
v:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(b)+4)
if l!=0{goto w
}
x:n= *_i32(a,uint32(b)+8)
if n!=0{goto y
}
z:o= *_i32(a,uint32(b)+16)
if o!=0{goto A
}
B:G= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[G].(func(*base.Module,int32))(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if k!=0{b=k
goto v
}
goto n
w:C= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[C].(func(*base.Module,int32))(m,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto x
y:Fn15366(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto z
A:Fn15790(m,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto B
o:I= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[I].(func(*base.Module,int32))(m,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto p
q:K= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[K].(func(*base.Module,int32))(m,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto r
s:N= *_i32(a,uint32(l0)+76)
if 0<N{goto C
}
v=r
D:T= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[T].(func(*base.Module,int32))(m,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto t
C:s=0
d=s
t=s
E:O= *_i32(a,uint32(l0)+84)
P= *_i32(a,uint32(O+d))
Fn15793(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
u=t+1
R= *_i32(a,uint32(l0)+76)
if u<R{d=d+4
t=u
goto E
}
S= *_i32(a,uint32(l0)+84)
v=S
goto D
}
func Fn15814(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,q,f,r,g,s,h,t,u,v,w,x,i,y,j int32
var k,z,l,A,B,C,D,b,E,n,F,o,G,H,I,J int32
var p,K int32
var c int64
d=0
e= *_i32(a,uint32(l0)+80)
if e==d{goto c
}
w= *_i32(a,uint32(l0)+76)
if w<e{goto b
}
x= *_i32(a,uint32(l0)+84)
i=Fn15576(m,x,4,l0+80,16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if i==0{goto d
}
*_i32(a,uint32(l0)+84)=i
b:D= *(*int32)(unsafe.Add(a,_consts[111]))
b=m.T0[D].(func(*base.Module,int32)int32)(m,56)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b==0{goto e
}
c=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
J=65535
*_u16(a,uint32(b)+48)=uint16(J)
*_i32(a,uint32(b)+4)=l1
p= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=p+1
K= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(K+p<<2))=b
return b
c: *_i64(a,uint32(l0)+76)=68719476736
q= *(*int32)(unsafe.Add(a,_consts[111]))
f=m.T0[q].(func(*base.Module,int32)int32)(m,64)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+84)=f
if f!=0{goto b
}
g= *_i32(a,uint32(l0)+12)
if g==0{goto f
}
h=d
g:t= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=t+1
u= *_i32(a,uint32(l0))
Fn15147(m,g,h,u,18,0)
a=m.M
v=m.ExcPending
if v==0{return 0
}
a:return 0
f:s= *_i32(a,uint32(l0)+4)
h=s
goto g
d:j=0
k= *_i32(a,uint32(l0)+12)
if k==j{goto h
}
l=j
i:A= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=A+1
B= *_i32(a,uint32(l0))
Fn15147(m,k,l,B,18,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
h:z= *_i32(a,uint32(l0)+4)
l=z
goto i
e:n= *_i32(a,uint32(l0)+12)
if n==0{goto j
}
o=d
k:G= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=G+1
H= *_i32(a,uint32(l0))
Fn15147(m,n,o,H,18,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
j:F= *_i32(a,uint32(l0)+4)
o=F
goto k
}
func Fn16065(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,s,t,u,i,v,j,k,l,w,x,f,n,o int32
var p,q,g,r,y,h,c int32
d=1
b= *_i32(a,uint32(l1))
e=int32(*_u8(a,uint32(b)))
switch e-43{case 0,2:goto c
case 1:c=d
goto a
default:}
if e!=90{goto d
}
u=int32(*_u16(a,uint32(l0)+16))
i=1
v=u&57344|i
*_u16(a,uint32(l0)+16)=uint16(v)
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
w=int32(*_u8(a,uint32(b)+3))
if w!=58{c=d
goto a
}
x=int32(*_u16(a,uint32(l0)+16))
f=l*120+2176|x&-8191
*_u16(a,uint32(l0)+16)=uint16(f)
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
h:r=g&8190|f&-8191
*_u16(a,uint32(l0)+16)=uint16(r)
if 1680<uint32(base.I32_extend16_s(g<<3)>>4+840){c=2
goto a
}
y=r|1
*_u16(a,uint32(l0)+16)=uint16(y)
h=b+6
goto b
d:if e!=0{c=d
goto a
}
s=int32(*_u16(a,uint32(l0)+16))
t=s&57344
*_u16(a,uint32(l0)+16)=uint16(t)
h=b
goto b
e:return 2
f:return 2
g:g=0-q&8190
goto h
}
func Fn16077(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,o,p,q,h,i,d,e,r,f,E,s,t,u,v int32
var w,c,x,y,z,j,k,l,A,F,B,n,C,D int32
b=l1
c:g=int32(*_u8(a,uint32(b)))
o=g-9
if int32(1)<<(uint(o)%32)&8388627!=0{goto d
}
p=0
e:if p!=0{goto f
}
q=int32(*_u8(a,uint32(l0)))
if q!=0{goto g
}
z=b
j=g
h:k=0
if j==k{n=k
goto a
}
l=z+1
A=j
i:switch A{case 0:n=k
goto a
default:case 9,10,13,32:goto j
}
if l2!=0{goto k
}
B= -1
l:n=B
a:return n
m:if l2!=0{goto n
}
D=1
o:return D
p:if l2!=0{goto q
}
C=1
r:return C
d:p=base.B2i32(uint32(o)<=23)
goto e
f:b=b+1
goto c
g:h=l0
i=b
d=q
e=g
s:switch e{case 0:goto p
default:case 9,10,13,32:goto t
}
v=d&255
if uint32(v)<uint32(e){goto u
}
if v!=e{goto m
}
c=i+1
b:x=int32(*_u8(a,uint32(c)))
y=int32(*_u8(a,uint32(h)+1))
if y!=0{h=h+1
i=c
d=y
e=x
goto s
}
z=c
j=x
goto h
t:if d&255==32{goto v
}
if uint32(d&255)<=31{goto w
}
if l2!=0{goto x
}
u=1
y:return u
v:r=i
z:f=r+1
E=int32(*_u8(a,uint32(f)))
s=E-9
if 23<uint32(s){c=f
goto b
}
if int32(1)<<(uint(s)%32)&8388627!=0{r=f
goto z
}
c=f
goto b
w:if l2!=0{goto A
}
t= -1
B:return t
A:t=1
goto B
x:u= -1
goto y
u:if l2!=0{goto C
}
w= -1
D:return w
C:w=1
goto D
j:F=int32(*_u8(a,uint32(l)))
l=l+1
A=F
goto i
k:B=1
goto l
q:C= -1
goto r
n:D= -1
goto o
}
func Fn16118(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,c,P,p,x,y,z,Q,A,B,C,R,b,S,T,U int32
var V,W,X,h,Y,Z,D,aa,E,F,ab,ac,G,ad,i,j int32
var q,r,H,ae,I,d,k,l,s,t,J,af,K,e,n,o int32
var u,v,L,ag,N,f,ah,w,O,ai,aj int32
_=Y
if l0==0{goto a
}
if l1==0{goto a
}
g= *_i32(a,uint32(l1)+4)
if g==0{goto a
}
c= *_i32(a,uint32(l1))
if c==0{goto a
}
P= *_i32(a,uint32(l0)+48)
if uint32(P-4)<3{goto a
}
p= *_i32(a,uint32(l0)+8)
if c==0{goto b
}
x= *_i32(a,uint32(c)+44)
if x==0{goto h
}
y= *_i32(a,uint32(x)+48)
if y==0{goto h
}
z=Fn15177(m,y,p)
a=m.M
if z!=0{b=z
goto i
}
h:Q= *_i32(a,uint32(c)+40)
if Q==1{goto b
}
A= *_i32(a,uint32(c)+48)
if A==0{goto b
}
B= *_i32(a,uint32(A)+48)
if B==0{goto b
}
C=Fn15177(m,B,p)
a=m.M
if C!=0{b=C
goto i
}
b:R=Fn15111(m,p)
a=m.M
b=R
i:if b==0{goto l
}
G= *_i32(a,uint32(l0)+48)
ad= *_i32(a,uint32(b)+48)
if G==ad{goto m
}
w=G
n:if int32(1)<<(uint(w)%32)&118!=0{goto o
}
O=0
p:if O!=0{goto a
}
ai= *_i32(a,uint32(l0)+8)
Fn16114(m,g,l0,1602,9734049,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
a:return
l:S= *_i32(a,uint32(l0)+8)
T= *_i32(a,uint32(l0)+48)
U= *_i32(a,uint32(l0)+52)
V= *_i32(a,uint32(l0)+56)
W= *_i32(a,uint32(l0)+40)
X=m.G0
h=X-16
m.G0=h
Y=Fn15110(m,c,0,S,T,U,V,W,h+12)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
D= *_i32(a,uint32(h)+12)
m.G0=h+16
if D==0{goto q
}
E= *_i32(a,uint32(l0)+64)
if E==0{goto a
}
F=Fn15578(m,E)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
*_i32(a,uint32(D)+64)=F
if F!=0{goto a
}
Fn16117(m,g)
a=m.M
ac=m.ExcPending
if ac==0{return
}
c:return
q:Fn16117(m,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
return
m:i= *_i32(a,uint32(l0)+56)
if i==0{goto j
}
j= *_i32(a,uint32(b)+56)
if j==0{goto j
}
if i==j{goto r
}
if i==0{goto s
}
if j==0{goto t
}
q=i
r=j
u:H=int32(*_u8(a,uint32(q)))
ae=int32(*_u8(a,uint32(r)))
if H!=ae{goto v
}
I=1
if H!=0{q=q+I
r=r+I
goto u
}
d=1
d:if d!=0{goto a
}
e:ah= *_i32(a,uint32(l0)+48)
w=ah
goto n
j:k= *_i32(a,uint32(l0)+52)
if k==0{goto k
}
l= *_i32(a,uint32(b)+52)
if l==0{goto k
}
if k==l{goto w
}
if k==0{goto x
}
if l==0{goto y
}
s=k
t=l
z:J=int32(*_u8(a,uint32(s)))
af=int32(*_u8(a,uint32(t)))
if J!=af{goto A
}
K=1
if J!=0{s=s+K
t=t+K
goto z
}
e=1
f:if e==0{goto e
}
goto a
r:d=1
goto d
s:d=0
goto d
t:d=0
goto d
v:d=0
goto d
k:n= *_i32(a,uint32(l0)+40)
if n==0{goto e
}
o= *_i32(a,uint32(b)+40)
if o==0{goto e
}
if n==o{goto B
}
if n==0{goto C
}
if o==0{goto D
}
u=n
v=o
E:L=int32(*_u8(a,uint32(u)))
ag=int32(*_u8(a,uint32(v)))
if L!=ag{goto F
}
N=1
if L!=0{u=u+N
v=v+N
goto E
}
f=1
g:if f!=0{goto a
}
goto e
w:e=1
goto f
x:e=0
goto f
y:e=0
goto f
A:e=0
goto f
B:f=1
goto g
C:f=0
goto g
D:f=0
goto g
F:f=0
goto g
o:O=base.B2i32(uint32(w)<=6)
goto p
}
func Fn16140(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,y,g,z,k,d,b,A,B,h,l,n,C,D,o,E int32
var i,j,p,F,q,r,G,s,t,u,v,w,H,c,x,I int32
var J,K,e,L,N,O int32
f=0
y=m.G0
g=y-16
m.G0=g
if l0==f{goto a
}
z= *_i32(a,uint32(l0)+8)
if z!=0{goto a
}
k=27
if uint32(k)<=uint32(l1){goto d
}
d=l1
e: *_i32(a,uint32(l0)+8)=d
b= *_i32(a,uint32(l0)+12)
if b==0{goto f
}
A= *_i32(a,uint32(b)+140)
if A==2{goto a
}
Fn15149(m,b+136)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
*_i32(a,uint32(b)+148)=2
h=d+1200
*_i32(a,uint32(b)+140)=h
*_i32(a,uint32(b)+136)=12
l= *_i32(a,uint32(l0)+4)
if l!=0{goto g
}
o=f
h:E= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+172)=E-o
i= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(i)+188)
*_i32(a,uint32(b)+184)=j
p= *_i32(a,uint32(i)+132)
if p==0{q=j
r=h
goto c
}
s=p
t=j
u=0
v=h
w=i+128
i:H= *_i32(a,uint32(w))
*_i32(a,uint32(g)+12)=l3
c=0
x= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(l0))
J=Fn15150(m,s,u,H,c,t,12,v,2,c,c,x,c,c,I-x,c,l2,l3)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if 0<=J{goto a
}
*_i32(a,uint32(l0)+8)=15
e= *_i32(a,uint32(l0)+12)
if e==0{goto a
}
L= *_i32(a,uint32(e)+132)
N= *_i32(a,uint32(e)+128)
Fn15147(m,L,0,N,12,e+136)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
a:m.G0=g+16
return
d:d=k
goto e
c:G= *(*int32)(unsafe.Add(a,_consts[112]))
s=0
t=q
u=G
v=r
w=28160032
goto i
f:q=f
r=d+1200
goto c
b:return
j:Fn16138(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto a
g:n=Fn15578(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
*_i32(a,uint32(b)+160)=n
if n==0{goto j
}
D= *_i32(a,uint32(l0)+4)
o=D
goto h
}
func Fn16562(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,f,q,r,s,t,u,v,e,w,g,h,x,y,i int32
var j,k,z,c,A,B,C,D,l,E,F,n,o,G,H,d int32
p=m.G0
b=p-816
m.G0=b
f= *_i32(a,uint32(l0)+2596)
q=int32(*_u8(a,uint32(f)+41))
if q&1==0{goto e
}
i=f
f:j=0
k= *_i32(a,uint32(i)+64)
if k==j{d=j
goto b
}
*_i32(a,uint32(b)+8)=1
z= *_i32(a,uint32(l0)+32)
c=m.T0[k].(func(*base.Module,int32,int32,int32,int32)int32)(m,z,l1,l2,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
if c==0{d=c
goto b
}
B= *_i32(a,uint32(c)+664)
if B!=0{goto g
}
l= *_i32(a,uint32(l0)+2596)
E= *_i32(a,uint32(l)+108)
*_i32(a,uint32(l)+108)=E+1
F= *_i32(a,uint32(b)+8)
if F!=0{goto h
}
d:o= *_i32(a,uint32(l0)+2596)
G=int32(*_u8(a,uint32(o)+41))
if G&2!=0{d=c
goto b
}
Fn16563(m,o,c)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
d=c
b:m.G0=b+816
return d
a:d=0
goto b
e:r= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+8)=r
if 32<uint32(l2){goto a
}
if l2!=0{goto i
}
j: *_i32(a,uint32(b)+592)=l2
s= *_i32(a,uint32(f)+604)
t= *_i32(a,uint32(s))
if base.B2i32(t==1)==0{goto a
}
u= *_i32(a,uint32(l0)+2596)
v= *_i32(a,uint32(u)+24)
e=Fn18716(m,v,b+8)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
if e!=0{goto k
}
h= *_i32(a,uint32(l0)+2596)
x= *_i32(a,uint32(h)+92)
*_i32(a,uint32(h)+92)=x+1
y= *_i32(a,uint32(l0)+2596)
i=y
goto f
i:base.MemoryCopy(m,b+596,l1,l2)
goto j
c:return 0
k:g= *_i32(a,uint32(e)+800)
*_i32(a,uint32(e)+800)=g+1
if g<=0{goto a
}
d=e
goto b
g:C= *_i32(a,uint32(b)+8)
if C!=0{goto a
}
Fn16556(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
goto a
h:n= *_i32(a,uint32(c)+800)
*_i32(a,uint32(c)+800)=n+1
if n<=0{goto a
}
goto d
goto d
}
func Fn16635(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,v,b,i,w,x,g,y,j,z,A,k,B,l,n,o int32
var e,p,q,C,D,E,c,r,F,s,G,t,H,f,I,J int32
var K,L,N,O,P,u,d int32
h=0
v=m.G0
b=v-16
m.G0=b
i=1
if l2== -1{d=i
goto b
}
w=Fn19899(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto d
}
if w!=0{d=i
goto b
}
g=Fn20030(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto d
}
if l2!=0{goto f
}
j= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(j)+116)
A=int32(*_u8(a,uint32(z)+40))
if A&8!=0{goto c
}
k= *_i32(a,uint32(j))
if k<772{goto c
}
if k==65536{goto c
}
B= *_i32(a,uint32(l0)+728)
if B==0{goto c
}
l=h
n=736
g:o= *_i32(a,uint32(n+l0))
if o!=0{goto h
}
i:d=0
b:m.G0=b+16
return d
d:return 0
f:d=base.B2i32(l2==g)
goto b
c:l=1
n=4156
goto g
h:e=h
j:if l==0{goto k
}
G= *_i32(a,uint32(l0)+uint32(_consts[113]))
t= *_i32(a,uint32(G+e<<2))
if t==0{goto a
}
f=t
l:I= *_i32(a,uint32(f)+28)
if I!=g{goto m
}
e:d=1
goto b
a:u=e+1
if u!=o{e=u
goto j
}
goto i
n:H= *_i32(a,uint32(c+36))
if H==0{goto a
}
f=c
goto l
k:p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(p)+960)
if q==0{goto a
}
C= *_i32(a,uint32(p)+968)
D= *_i32(a,uint32(l0)+728)
E=int32(*_u16(a,uint32(D+e<<1)))
c=C
r=q
o:F=int32(*_u16(a,uint32(c+8)))
if F==E{goto n
}
s=r-1
if s!=0{c=c+60
r=s
goto o
}
goto a
m:J= *_i32(a,uint32(f)+20)
if J!=912{goto a
}
K=Fn19074(m,g,b+12,b+8)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
if K==0{goto a
}
N= *_i32(a,uint32(b)+8)
if N!=6{goto a
}
O= *_i32(a,uint32(b)+12)
P= *_i32(a,uint32(f)+12)
if O!=P{goto a
}
goto e
goto e
}
func Fn16855(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,t,g,d,u,v,b,h,e,f,i,c,j,w,x,k int32
var y,l,z,A,n,B,o,C,D,E,p,F,q,G,H,r int32
var I int32
s= *_i32(a,uint32(l0)+464)
if s!=0{goto d
}
e:g= *_i32(a,uint32(l1)+8)
if uint32(g)<2{goto b
}
d= *_i32(a,uint32(l1))
u=int32(*_u8(a,uint32(d)))
v=int32(*_u8(a,uint32(d)+1))
b=u<<8|v
if g-2!=b{goto b
}
*_i32(a,uint32(l1)+8)=0
h=2
e=d+h
*_i32(a,uint32(l1))=e+b
if uint32(b)<uint32(h){goto b
}
f=e
i=b
f:c=int32(*_u8(a,uint32(f)))
if c!=0{goto g
}
h:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123752,477,8710153)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=0
Fn16899(m,l0,50,110,k,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
b:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9123752,468,8710153)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
r=0
Fn16899(m,l0,50,110,r,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
c:return q
d:t= *_i32(a,uint32(l0)+596)
if t!=0{q=1
goto c
}
goto e
i:z= *_i32(a,uint32(l0)+916)
Fn18829(m,z,9123752,482)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i64(a,uint32(l0)+916)=0
n=0
Fn18829(m,n,8835380,487)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i64(a,uint32(l0)+916)=0
o=Fn18843(m,e,b,8835380,496)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+916)=o
if o!=0{goto j
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9123752,487,8710153)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p=0
Fn16899(m,l0,80,786691,p,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
q=n
goto c
k:l=j-c
if l!=0{f=c+f+1
i=l
goto f
}
goto i
g:j=i-1
if uint32(c)<=uint32(j){goto k
}
goto h
a:return 0
j: *_i32(a,uint32(l0)+920)=b
return 1
}
func Fn17390(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,k,b,s,d,I,J,e,t,u,v,l,n,w,f,x int32
var o,g,h,i,y,z,A,B,j,C,p,D,E,F,G,q int32
var r,K,H int32
c=0
k= *_i32(a,uint32(l1)+4)
b=base.I32_div_s(l2,int32(32))
if k<=b{goto b
}
d=k-b
if l0!=l1{goto c
}
d:e=l2&31
t= *_i32(a,uint32(l1))
u=2
v=t+b<<(uint(u)%32)
l= *_i32(a,uint32(v))
n= *_i32(a,uint32(l0))
if d<u{q=l
r=c
goto a
}
w=0
f=(w-l2)&31
x=w-f
o=int32(uint32(x)>>8)|x
g=d-1
if b!=k-2{goto e
}
D=l
E=c
f:F=E<<2
G= *_i32(a,uint32(F+v)+4)
*_i32(a,uint32(n+F))=int32(uint32(D)>>(uint(e)%32))|G<<(uint(f)%32)&o
q=G
r=g
a: *_i32(a,uint32(n+r<<2))=int32(uint32(q)>>(uint(e)%32))
*_i32(a,uint32(l0)+4)=d
K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=K
g:H=1
h:return H
b:s=0
*_i32(a,uint32(l0)+4)=s
*_i32(a,uint32(l0)+12)=s
goto g
c:I=Fn17313(m,l0,d)
a=m.M
J=m.ExcPending
if J!=0{goto i
}
if I==0{H=c
goto h
}
goto d
i:return 0
e:h=b<<2+t+4
i=n
y=l
z=c
j:A= *_i32(a,uint32(h))
*_i32(a,uint32(i))=A<<(uint(f)%32)&o|int32(uint32(y)>>(uint(e)%32))
B=4
j= *_i32(a,uint32(h+B))
*_i32(a,uint32(i+B))=j<<(uint(f)%32)&o|int32(uint32(A)>>(uint(e)%32))
C=8
p=z+2
if g&-2!=p{h=h+C
i=i+C
y=j
z=p
goto j
}
if g&1==0{q=j
r=g
goto a
}
D=j
E=p
goto f
}
func Fn17781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var t,u,v,b,e,w,c,j,x,k,y,z,f,A,B,C int32
var l,g,D,E,h,n,o,p,q,r,F,G,H,I,s,J int32
var K,L,i,N,d int32
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
b=v-16
m.G0=b
*_i32(a,uint32(b)+8)=l4
*_i32(a,uint32(b)+12)=l3
e= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l1))
if e!=w{goto c
}
c= *_i32(a,uint32(l0)+16)
if c==0{goto e
}
j= *_i32(a,uint32(l1)+4)
if j==0{goto e
}
if c!=j{goto c
}
e:if l3==0{goto b
}
x= *_i32(a,uint32(l3))
if e!=x{goto c
}
if c==0{goto b
}
k= *_i32(a,uint32(l3)+4)
if k==0{goto b
}
if c==k{goto b
}
c:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9134136,1154,8784693)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=0
Fn17930(m,16,101,f,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=f
d:m.G0=b+16
return d
f:base.Wasm_trap_unreachable()
for{}
b:if l2|l4==0{goto g
}
l=0
if l5==l{goto h
}
h=l5
n=l
o=e
i:p=0
q=base.B2i32(l3!=p)&base.B2i32(l4!=p)
r= *_i32(a,uint32(o)+116)
if r!=0{goto j
}
H=Fn17791(m,l0,l1,l2,q,b+12,b+8,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
s=H
k:Fn17285(m,n)
a=m.M
J=m.ExcPending
if J==0{d=s
goto d
}
a:return 0
g:B=Fn17773(m,l0,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=B
goto d
l:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9134136,1166,8784693)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=0
Fn17930(m,16,786691,i,i)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d=i
goto d
h:g=Fn17284(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if g==0{goto l
}
E= *_i32(a,uint32(l0))
h=g
n=g
o=E
goto i
j:F=m.T0[r].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,q,b+12,b+8,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
s=F
goto k
}
func Fn18185(m*base.Module,l0 int32)int32{a:=m.M
var w,b,k,l,x,y,z,A,B,f,n,C,g,D,E,o int32
var F,G,d,H,p,I,q,J,K,r,L,N,O,P,Q,c int32
var e,R,S,T,U,V,s,W,X,Y,Z,aa,ab,h,ac,ad int32
var t,ae,i,j,af,u,v,ag int32
w=m.G0
b=w-32
m.G0=b
k=b+28
l=b+8
if k!=0{goto g
}
h:if l!=0{goto i
}
j:f=b+16
n=b+12
C= *_i32(a,uint32(b)+8)
if f==0{goto b
}
g= *_i32(a,uint32(C)+4)
if g==0{goto k
}
D= *_i32(a,uint32(g))
*_i32(a,uint32(f))=D
if n==0{goto b
}
E= *_i32(a,uint32(g)+4)
*_i32(a,uint32(n))=E
b:o=0
F= *_i32(a,uint32(b)+16)
if F!=16{h=o
goto c
}
G= *_i32(a,uint32(b)+20)
d=Fn17110(m,b+28,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if d==0{h=o
goto c
}
p= *_i32(a,uint32(b)+12)
I= *_i32(a,uint32(p)+8)
*_i32(a,uint32(b)+24)=I
q= *_i32(a,uint32(p))
J= *_i32(a,uint32(b)+8)
K= *_i32(a,uint32(J))
r=Fn19065(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if r!=920{goto l
}
P=Fn18176(m,0,b+24,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c=P
m:if c==0{goto d
}
e=Fn17309(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if e!=0{goto n
}
e:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9132396,225,9365919)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
s=0
Fn17930(m,5,106,s,s)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17305(m,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
o:i=d
j=c
f:Fn18147(m,j)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
u=i
v=0
p:Fn17055(m,u)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
m.G0=b+32
return v
g:x= *_i32(a,uint32(l0)+8)
y= *_i32(a,uint32(x)+8)
*_i32(a,uint32(k))=y
z= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(z))
*_i32(a,uint32(b+20))=A
goto h
i:B= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l))=B
goto j
k: *_i32(a,uint32(f))= -1
goto b
c:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9132396,238,9365919)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
t=0
Fn17930(m,5,104,t,t)
a=m.M
ae=m.ExcPending
if ae==0{i=h
j=0
goto f
}
a:return 0
d:h=d
goto c
l:if r!=28{goto d
}
N=Fn18174(m,0,b+24,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto m
q:aa=Fn18138(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{u=d
v=c
goto p
}
i=d
j=c
goto f
r:Y=Fn18156(m,c,0,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto q
}
goto o
n:S=Fn17003(m,d,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto r
}
goto e
goto e
}
func Fn18589(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,y,g,z,c,n,o,A,p,B,q,C,D,E,b,r int32
var s,h,F,G,i,H,I,d,J,j,t,K,k,L,u,N int32
var O,v,P,Q,w,R,S,T,U,V,W,X,e,Y,Z,x int32
var aa,ab,ac,ad,f int32
_,_,_,_=H,Y,aa,ac
l= *_i32(a,uint32(l1)+8)
if l!=0{goto e
}
g=0
f:z=m.G0
c=z-16
m.G0=c
n=0
o=Fn17205(m,l0,81,n,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
p=Fn17205(m,l0,80,16,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if p<=0{goto g
}
b=l0
r=0
h:s=0
if s<o{goto i
}
h=s
j:F=Fn17205(m,b,80,16,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<=0{goto k
}
d=Fn18118(m,l1,134,9180593,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j=0
if d==j{k=j
goto d
}
t= *_i32(a,uint32(d)+12)
if t==0{k=j
goto d
}
K=Fn19452(m,t)
a=m.M
k=K
d:if k==0{goto l
}
u=Fn18098(m,d,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn18110(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if u!= -2{e=u
goto b
}
m:if g!=0{goto n
}
w=0
R=Fn17217(m,b,w,128)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{e=w
goto b
}
T= *_i32(a,uint32(l1))
U=Fn19058(m,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(c)+4)=U
*_i32(a,uint32(c))=8419177
W=Fn17237(m,b,9764730,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=base.B2i32(0<W)
b:Y=Fn17205(m,b,80,h,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if r==0{f=e
goto c
}
x=e
o:aa=Fn17221(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn17198(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=x
c:m.G0=c+16
return f
e:y= *_i32(a,uint32(l)+32)
g=y
goto f
a:return 0
g:q=Fn17197(m,24127220)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if q==0{goto p
}
D=Fn17220(m,q,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=D
r=1
goto h
p:f=0
goto c
i:h=o
goto j
k:i=0
H=Fn17205(m,b,80,h,i)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if p<=0{x=i
goto o
}
f=i
goto c
l:Fn18110(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto m
n:v=0
P=m.T0[g].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,l1,v,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e=P
goto b
}
func Fn18903(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,t,b,h,f,i,u,j,k,v,w,x,l,y,c,g int32
var z,n,A,B,o,C,D,E,p,F,q,r,d,G,s int32
e= *_i32(a,uint32(l0)+8)
if e!=0{goto d
}
s=4
e: *_i32(a,uint32(l0)+16)=s
return 1
d:t= *_i32(a,uint32(l0)+4)
switch t-1{case 0:goto f
case 1:goto g
default:}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9123201,262,8479079)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p=0
Fn17930(m,15,124,p,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+16)=4
return 0
b:if d!=0{goto h
}
i:G= *_i32(a,uint32(l0)+12)
s=G
goto e
c:r=q-4
if r!=0{goto j
}
k:d=4
goto b
g:c= *_i32(a,uint32(l0)+12)
if 4<uint32(c){q=c
goto c
}
if c==4{d=c
goto b
}
g=c
l:z=int32(*_u8(a,uint32(l1+g)))
if z==0{goto m
}
Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9123201,156,8668006)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
o=0
Fn17930(m,15,126,o,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+16)=4
return 0
f:b= *_i32(a,uint32(l0)+12)
if 4<uint32(b){q=b
goto c
}
h=l1+b
if b!=4{goto n
}
o:v=int32(*_i8(a,uint32(h-1)))
if 0<=v{d=b
goto b
}
p:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123201,156,8668006)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
l=0
Fn17930(m,15,126,l,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+16)=4
return 0
n:f=h
i=4-b
q:u=int32(*_u8(a,uint32(f)))
if u!=0{goto p
}
j=1
k=i-j
if k!=0{f=f+j
i=k
goto q
}
goto o
a:return 0
m:n=g+1
if n!=4{g=n
goto l
}
d=c
goto b
j:base.MemoryFill(m,e+4,int32(0),r)
goto k
h:base.MemoryCopy(m,e,l1,d)
goto i
}
func Fn19150(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var r,b,c,s,t,u,e,v,i,w,x,f,j,k,l,y int32
var z,A,B,C,g,D,E,n,F,o,G,p,H,I,J,K int32
var h,L,N,q,O,P,Q,R,S,d int32
r=m.G0
b=r-80
m.G0=b
if l4==0{goto d
}
c=Fn17040(m,24237788,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{goto e
}
i= *_i32(a,uint32(c)+4)
if i!=0{goto f
}
f=1
g:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+8)
l= *_i32(a,uint32(j))
y= *_i32(a,uint32(l4)+8)
z=Fn19160(m,l1,l2,k,l,1,f,y,b+16,l5,l7,l8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto h
}
n=0
if l4==n{goto i
}
F= *_i32(a,uint32(l4)+12)
o=F
j:if o<=0{q=n
goto c
}
if l4==0{goto k
}
G= *_i32(a,uint32(l4)+12)
p=G
l:H=Fn19160(m,l1,l2,k,l,2,f,p,b,l5,l7,l8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{q=b
goto c
}
Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9121296,66,8430062)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h=0
Fn17930(m,35,106,h,h)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn18480(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d=h
b:m.G0=b+80
return d
d:d=0
goto b
a:return 0
e:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9121296,43,8430062)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=0
Fn17930(m,35,101,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=e
goto b
f:w=Fn17001(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=w
goto g
h:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9121296,57,8430062)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=0
Fn17930(m,35,107,g,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18480(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=g
goto b
c:Fn18480(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn18031(m,l0,l4,b+16,q,l6)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn18832(m,b+16,64)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn18832(m,b,16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=P
goto b
i:o=0
goto j
k:p=0
goto l
}
func Fn19304(m*base.Module,l0 int32)int32{a:=m.M
var i,b,j,k,l,n,o,p,f,q,r,d,s,g,t,u int32
var v,w,x,h,y,z,A,B,e,C,D,E,F,G,H,I int32
var c int32
_,_,_=u,C,G
i=m.G0
b=i-1232
m.G0=b
j=Fn14104(m,l0,b- -64)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j<0{goto c
}
l= *_i32(a,uint32(b)+88)
if l&61440==32768{goto c
}
Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9131806,194,8943537)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+48)=l0
Fn17930(m,36,122,8607864,b+48)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c= -1
b:m.G0=b+1232
return c
c:f=0
q=Fn19278(m,f,b+208,1024,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=1{c= -1
goto b
}
*_i32(a,uint32(b)+32)=384
d=Fn14064(m,l0,268439552,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if d!= -1{goto e
}
h=Fn18839(m,l0,9136329)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if h!=0{e=h
goto d
}
Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9131806,251,8943537)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b))=l0
Fn17930(m,36,121,8607864,b)
a=m.M
B=m.ExcPending
if B==0{c= -1
goto b
}
a:return 0
d:C=Fn14107(m,l0,384)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn37951(m,b+208,1,1024,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn37923(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn18832(m,b+208,1024)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=E
goto b
e:g=Fn37915(m,d,9136329)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if g!=0{e=g
goto d
}
u=Fn14042(m,d)
a=m.M
Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9131806,219,8943537)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+16)=l0
Fn17930(m,36,121,8607864,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c= -1
goto b
}
func Fn19307(m*base.Module,l0 int32)int32{a:=m.M
var r,b,k,s,t,u,c,v,w,x,l,n,y,z,f,o int32
var g,d,A,B,C,D,p,q,e,h,E,F,i,G,H,I int32
var J,j int32
r=m.G0
b=r-16
m.G0=b
k= *_i32(a,uint32(l0)+64)
s=Fn18634(m,l0,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s<=0{goto b
}
u= *_i32(a,uint32(b)+12)
c=Fn18082(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c<=0{goto b
}
w=Fn19390(m,l0,b+8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w<=0{goto b
}
l= -1
if l0==0{f=l
goto c
}
n= *_i32(a,uint32(l0)+60)
if base.B2i32(n!=912)&base.B2i32(n!=6)!=0{f=l
goto c
}
y=Fn18636(m,l0,-1,49648,4103,0,b+4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=y
c:if f<=0{goto b
}
o= *_i32(a,uint32(b)+4)
switch o+4{case 0:goto f
default:g=o
case 3:goto g
}
h:if 1<uint32(g+3){h=g
goto d
}
d= -1
i:A=Fn18600(m,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+4)=A-c-2
C=Fn18557(m,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
p= *_i32(a,uint32(b)+4)
if C&7==1{goto j
}
e=p
k:if e<0{goto b
}
if uint32(e)<=uint32(d){h=e
goto d
}
*_i32(a,uint32(b)+4)=d
h=d
d:E= *_i32(a,uint32(b)+12)
F= *_i32(a,uint32(b)+8)
i=Fn19306(m,E,F,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if i==0{goto l
}
H=Fn17060(m,i,24342612,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn19337(m,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j=H
e:m.G0=b+16
return j
b:j=0
goto e
a:return 0
g: *_i32(a,uint32(b)+4)=c
g=c
goto h
f: *_i32(a,uint32(b)+4)= -3
d=c
goto i
j:q=p-1
*_i32(a,uint32(b)+4)=q
e=q
goto k
l:j=0
goto e
}
func Fn19788(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,b,h,i,d,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,e,y,z,A,B,f int32
g=m.G0
c=g-16
m.G0=c
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
h=Fn37990(m,b,9289887)
a=m.M
if h==0{goto b
}
i=Fn37990(m,b,8879606)
a=m.M
if i==0{goto b
}
d=int32(*_u8(a,uint32(b)))
if d!=121{goto f
}
k=int32(*_u8(a,uint32(b)+1))
if k==0{goto b
}
e:l=Fn37990(m,b,9215873)
a=m.M
if l==0{goto b
}
n=Fn37990(m,b,8578816)
a=m.M
if n!=0{goto g
}
b: *_i32(a,uint32(l1))=255
h:f=1
i:m.G0=c+16
return f
a:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto d
}
Fn17929(m,9127126,291,8787278)
a=m.M
x=m.ExcPending
if x!=0{goto d
}
e=0
Fn17930(m,34,104,e,e)
a=m.M
y=m.ExcPending
if y!=0{goto d
}
z= *_i32(a,uint32(l0)+4)
A= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c)+12)=A
*_i32(a,uint32(c)+8)=9358681
*_i32(a,uint32(c)+4)=z
*_i32(a,uint32(c))=9358730
Fn17926(m,4,c)
a=m.M
B=m.ExcPending
if B!=0{goto d
}
f=e
goto i
g:o=Fn37990(m,b,9294062)
a=m.M
if o==0{goto c
}
p=Fn37990(m,b,8905609)
a=m.M
if p==0{goto c
}
if d!=110{goto j
}
t=int32(*_u8(a,uint32(b)+1))
if t==0{goto c
}
u=int32(*_u8(a,uint32(b)+1))
if u!=111{goto a
}
v=int32(*_u8(a,uint32(b)+2))
if v!=0{goto a
}
c: *_i32(a,uint32(l1))=0
goto h
f:if d!=89{goto e
}
j=int32(*_u8(a,uint32(b)+1))
if j!=0{goto e
}
goto b
j:if d!=78{goto a
}
q=int32(*_u8(a,uint32(b)+1))
if q==0{goto c
}
r=int32(*_u8(a,uint32(b)+1))
if r!=79{goto a
}
s=int32(*_u8(a,uint32(b)+2))
if s==0{goto c
}
goto a
d:return 0
}
func Fn20518(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,v,h,r,i,s,j,t,u,f,k,w,l,d,e int32
var b,n,o,p,q int32
c=l1+28
g= *_i32(a,uint32(l1)+92)
v=128
*_u8(a,uint32(c+g))=uint8(v)
h=g+1
if uint32(h)<57{i=h
}else{r=63-g
if r!=0{base.MemoryFill(m,c+h,int32(0),r)
}else{}
Fn20516(m,l1,c,1)
a=m.M
i=0
}
s=56-i
if s!=0{base.MemoryFill(m,c+i,int32(0),s)
}else{}
j= *_i32(a,uint32(l1)+24)
t=16
u= -16711936
f=8
*_i32(a,uint32(l1)+84)=int32(uint32((j^base.I32_rotr(j,t))&u)>>(uint(f)%32))^base.I32_rotr(j,f)
k= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+88)=int32(uint32((k^base.I32_rotr(k,t))&u)>>(uint(f)%32))^base.I32_rotr(k,f)
Fn20516(m,l1,c,1)
a=m.M
*_i32(a,uint32(l1)+92)=0
Fn18832(m,c,64)
a=m.M
w=m.ExcPending
if w!=0{return 0
}
l= *_i32(a,uint32(l1))
d=16
e= -16711936
b=8
*_i32(a,uint32(l0))=int32(uint32((l^base.I32_rotr(l,d))&e)>>(uint(b)%32))^base.I32_rotr(l,b)
n= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=int32(uint32((n^base.I32_rotr(n,d))&e)>>(uint(b)%32))^base.I32_rotr(n,b)
o= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=int32(uint32((o^base.I32_rotr(o,d))&e)>>(uint(b)%32))^base.I32_rotr(o,b)
p= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=int32(uint32((p^base.I32_rotr(p,d))&e)>>(uint(b)%32))^base.I32_rotr(p,b)
q= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=int32(uint32((q^base.I32_rotr(q,d))&e)>>(uint(b)%32))^base.I32_rotr(q,b)
return 1
}
func Fn20535(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var j,k,l,d,n,o,p,q,r,s,e,t,u,v,b,w int32
var x,y,f,g,z,A,B,C,h,D,E,F,G,H,I,J int32
var K,L,i,c,N int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
d=0
*_i32(a,uint32(l0)+72)=d
*_i32(a,uint32(l0)+108)=d
n=int32(*_u8(a,uint32(l0)+80))
o=n&237|l6<<1
*_u8(a,uint32(l0)+80)=uint8(o)
if l3!=0{goto e
}
x=int32(*_u8(a,uint32(l0)+80))
if x&4==0{goto b
}
y= *_i32(a,uint32(l0)+56)
f=2
if uint32(f)<uint32(y-f){goto b
}
g= *_i32(a,uint32(l0)+64)
if g==0{goto b
}
base.MemoryCopy(m,l0+32,l0,g)
b:if l1!=0{goto f
}
g:K=Fn20536(m,l0,l5)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=K
h:c=i
c:N=m.G0
m.G0=N+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(l0)+56)
if p==1{goto b
}
if uint32(l4)<=16{goto i
}
j:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9125473,680,8438039)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=0
Fn17930(m,57,109,e,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=0
goto c
k:u=int32(*_u8(a,uint32(l0)+80))
v=u|4
*_u8(a,uint32(l0)+80)=uint8(v)
b=0
w=base.B2i32(l4==b)
if w==b{goto l
}
m:if l4==b{goto b
}
base.MemoryCopy(m,l0,l3,l4)
goto b
i:q= *_i32(a,uint32(l0)+64)
if l4==q{goto k
}
goto j
a:return 0
l:base.MemoryCopy(m,l0+32,l3,l4)
goto m
f:z=int32(*_u8(a,uint32(l0)+80))
if z&32==0{goto n
}
*_i32(a,uint32(l0)+60)=l2
o:E= *_i32(a,uint32(l0)+112)
F= *_i32(a,uint32(E))
G=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{i=0
goto h
}
I=int32(*_u8(a,uint32(l0)+80))
J=I|8
*_u8(a,uint32(l0)+80)=uint8(J)
goto g
n:A= *_i32(a,uint32(l0)+60)
if l2==A{goto o
}
Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9125473,178,8801963)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h=0
Fn17930(m,57,105,h,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=0
goto c
}
func Fn21110(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,c,l,n,e,o,p,q,r,s,f,t,u,d,v,w int32
var x,h,i,y,z,A,j,B,C,D,E,F,G,H,I,J int32
var K,L,N,g,O,b int32
_,_,_=w,C,J
k=m.G0
c=k-16
m.G0=c
if l3!=0{goto c
}
if l4&1!=0{goto d
}
if l4&132!=0{goto e
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9118415,1511,8977993)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=0
Fn17930(m,57,524550,g,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=g
b:m.G0=c+16
return b
c:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9118415,1511,8977993)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
o=m.ExcPending
if o==0{b=e
goto b
}
a:return 0
d:p=Fn21093(m,l0,l1,l2,408,9171568,0,13345,l5,l6,13353,13354)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
goto b
e:if l2==0{goto f
}
u= *_i32(a,uint32(l0))
d=Fn20062(m,u,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d==0{goto g
}
h=0
*_i32(a,uint32(c)+12)=h
i=Fn17701(m,l2,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if i<=0{goto h
}
E= *_i32(a,uint32(c)+12)
F=Fn17210(m,d,E,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(c)+12)
Fn18829(m,H,9118415,396)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn17198(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=base.B2i32(0<F)
goto b
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=f
goto b
g:w=Fn17198(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=0
goto b
h:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9118415,391,8700783)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=0
Fn17930(m,57,524345,j,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn17198(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=h
goto b
}
func Fn21115(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,c,l,n,e,o,p,q,r,s,f,t,u,d,v,w int32
var x,h,i,y,z,A,j,B,C,D,E,F,G,H,I,J int32
var K,L,N,g,O,b int32
_,_,_=w,C,J
k=m.G0
c=k-16
m.G0=c
if l3!=0{goto c
}
if l4&1!=0{goto d
}
if l4&132!=0{goto e
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9118415,1513,8978031)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=0
Fn17930(m,57,524550,g,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=g
b:m.G0=c+16
return b
c:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9118415,1513,8978031)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
o=m.ExcPending
if o==0{b=e
goto b
}
a:return 0
d:p=Fn21093(m,l0,l1,l2,408,9171802,0,13345,l5,l6,13353,13354)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
goto b
e:if l2==0{goto f
}
u= *_i32(a,uint32(l0))
d=Fn20062(m,u,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d==0{goto g
}
h=0
*_i32(a,uint32(c)+12)=h
i=Fn17701(m,l2,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if i<=0{goto h
}
E= *_i32(a,uint32(c)+12)
F=Fn17210(m,d,E,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(c)+12)
Fn18829(m,H,9118415,396)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn17198(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=base.B2i32(0<F)
goto b
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=f
goto b
g:w=Fn17198(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=0
goto b
h:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9118415,391,8700783)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=0
Fn17930(m,57,524345,j,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn17198(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=h
goto b
}
func Fn21348(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,c,l,n,e,o,p,q,r,s,f,t,u,d,v,w int32
var x,h,i,y,z,A,j,B,C,D,E,F,G,H,I,J int32
var K,L,N,g,O,b int32
_,_,_=w,C,J
k=m.G0
c=k-16
m.G0=c
if l3!=0{goto c
}
if l4&1!=0{goto d
}
if l4&132!=0{goto e
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9118415,1739,8978112)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=0
Fn17930(m,57,524550,g,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=g
b:m.G0=c+16
return b
c:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9118415,1739,8978112)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
o=m.ExcPending
if o==0{b=e
goto b
}
a:return 0
d:p=Fn21093(m,l0,l1,l2,408,9171568,0,13345,l5,l6,13353,13354)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
goto b
e:if l2==0{goto f
}
u= *_i32(a,uint32(l0))
d=Fn20062(m,u,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d==0{goto g
}
h=0
*_i32(a,uint32(c)+12)=h
i=Fn17701(m,l2,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if i<=0{goto h
}
E= *_i32(a,uint32(c)+12)
F=Fn17210(m,d,E,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(c)+12)
Fn18829(m,H,9118415,396)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn17198(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=base.B2i32(0<F)
goto b
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=f
goto b
g:w=Fn17198(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=0
goto b
h:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9118415,391,8700783)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=0
Fn17930(m,57,524345,j,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn17198(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=h
goto b
}
func Fn21358(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,c,l,n,e,o,p,q,r,s,f,t,u,d,v,w int32
var x,h,i,y,z,A,j,B,C,D,E,F,G,H,I,J int32
var K,L,N,g,O,b int32
_,_,_=w,C,J
k=m.G0
c=k-16
m.G0=c
if l3!=0{goto c
}
if l4&1!=0{goto d
}
if l4&132!=0{goto e
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9118415,1759,8978199)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=0
Fn17930(m,57,524550,g,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=g
b:m.G0=c+16
return b
c:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9118415,1759,8978199)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
o=m.ExcPending
if o==0{b=e
goto b
}
a:return 0
d:p=Fn21093(m,l0,l1,l2,408,9171568,0,13345,l5,l6,13353,13354)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
goto b
e:if l2==0{goto f
}
u= *_i32(a,uint32(l0))
d=Fn20062(m,u,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d==0{goto g
}
h=0
*_i32(a,uint32(c)+12)=h
i=Fn17701(m,l2,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if i<=0{goto h
}
E= *_i32(a,uint32(c)+12)
F=Fn17210(m,d,E,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(c)+12)
Fn18829(m,H,9118415,396)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn17198(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=base.B2i32(0<F)
goto b
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=f
goto b
g:w=Fn17198(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=0
goto b
h:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9118415,391,8700783)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=0
Fn17930(m,57,524345,j,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn17198(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=h
goto b
}
func Fn21485(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,c,q,r,s,i,t,u,f,v,j,w,x,y,g,z int32
var k,l,A,B,d,e,C,D,E,n,o,F,G,H,I,J int32
var K,L,N,h,O,b int32
p=m.G0
c=p-16
m.G0=c
q= *_i32(a,uint32(l0)+16)
switch q{case 0:goto d
case 1:goto e
default:b=0
}
b:m.G0=c+16
return b
e:i= *_i32(a,uint32(l0)+32)
if l1==0{goto f
}
if uint32(l3)<uint32(i){goto g
}
j= *_i32(a,uint32(l0)+4)
if j!=0{goto h
}
i:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9129421,446,8877483)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=0
Fn17930(m,57,128,g,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=g
goto b
d:r=Fn21486(m,l0,l1,l2,l3)
a=m.M
s=m.ExcPending
if s==0{b=r
goto b
}
a:return 0
f: *_i32(a,uint32(l2))=i
b=1
goto b
g:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9129421,547,8877645)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
Fn17930(m,57,106,f,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=f
goto b
j:k=0
l= *_i32(a,uint32(j)+8)
if l!=0{goto k
}
d=k
l: *_i32(a,uint32(c)+12)=d
e=Fn18826(m,d,9129421,552)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if e==0{b=k
goto b
}
D=Fn21486(m,l0,e,c+12,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n= *_i32(a,uint32(c)+12)
if D==0{goto m
}
o=0
F= *_i32(a,uint32(l0)+32)
G= *_i32(a,uint32(l0)+24)
H= *_i32(a,uint32(l0)+28)
I= *_i32(a,uint32(l0)+20)
J= *_i32(a,uint32(l0))
K=Fn20088(m,l1,F,e,n,G,H,I,J,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{h=o
goto c
}
N= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l2))=N
h=1
c:Fn18836(m,e,n,9129421,569)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=h
goto b
h:w= *_i32(a,uint32(l0)+8)
if w!=0{goto j
}
goto i
k:A=Fn17770(m,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=int32(uint32(A+7)>>3)
goto l
m:h=0
goto c
}
func Fn21601(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,c,h,i,d,e,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D int32
var E,F,G,H int64
f= *_i32(a,uint32(l0))
b=Fn18827(m,64,9121190,68)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e:return 0
a:return 0
d: *_i64(a,uint32(b)+48)=1074790400
*_i64(a,uint32(b)+40)=1
*_i64(a,uint32(b)+32)=8
*_i64(a,uint32(b)+24)=1048576
*_i32(a,uint32(b))=f
c= *_i32(a,uint32(l0)+56)
if c!=0{goto f
}
g:d= *_i32(a,uint32(l0)+4)
if d!=0{goto h
}
b:k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l0)+20)
n=Fn20074(m,k,l,b+16,b+20)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto c
}
p= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0)+12)
r=Fn20074(m,p,q,b+8,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{E= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=E
F= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=F
G= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=G
H= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b)+48)=H
t= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+56)=t
return b
}
c:u= *_i32(a,uint32(b)+4)
Fn18829(m,u,9121190,86)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+56)
Fn17981(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+16)
Fn18829(m,y,9121190,97)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+16)=0
A= *_i32(a,uint32(b)+8)
B= *_i32(a,uint32(b)+12)
Fn18831(m,A,B,9121190,99)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i64(a,uint32(b)+48)=1074790400
*_i64(a,uint32(b)+40)=1
*_i64(a,uint32(b)+32)=8
*_i64(a,uint32(b)+24)=1048576
*_i32(a,uint32(b)+8)=0
Fn18829(m,b,9121190,89)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto e
f:h= *_i32(a,uint32(c)+16)
if h==0{goto i
}
j:goto g
i:i= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=i+1
goto j
h:e=Fn18840(m,d,9121190,114)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+4)=e
if e==0{goto c
}
goto b
goto b
}
func Fn21871(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,o,p,q,e,r,s,t,u,f,v,g,h,b,w,c int32
var i,x,y,j,z,A,B,k,C,D,E,F,G,l,H,I int32
var J,K,L,N,O,P,Q,n,R,S int32
d= *_i32(a,uint32(l1))
if d!=0{goto d
}
e:j= *_i32(a,uint32(l1)+8)
if j==0{goto b
}
z= *_i32(a,uint32(j)+4)
if z!=4{goto f
}
D= *_i32(a,uint32(l0)+24)
Fn18829(m,D,9121663,217)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l1)+8)
G= *_i32(a,uint32(F)+8)
l=Fn18840(m,G,9121663,218)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+24)=l
if l!=0{goto b
}
return 0
d:o= *_i32(a,uint32(d)+4)
if o!=5{goto g
}
s= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+12)
Fn18836(m,s,t,9121663,201)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=1
v= *_i32(a,uint32(l1))
g= *_i32(a,uint32(v)+12)
if uint32(g)<=uint32(f){goto h
}
h=g
i:b=Fn18826(m,h,9121663,205)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+8)=b
if b==0{goto j
}
c= *_i32(a,uint32(l1))
i= *_i32(a,uint32(c)+12)
if i!=0{goto k
}
l:y= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+12)=y
goto e
g:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9121663,198,9141768)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
r=m.ExcPending
if r==0{return 0
}
a:return 0
h:h=f
goto i
j:return 0
k:x= *_i32(a,uint32(c)+8)
base.MemoryCopy(m,b,x,i)
goto l
b:I= *_i32(a,uint32(l0)+28)
if I==0{goto c
}
J= *_i32(a,uint32(l1)+4)
K= *_i32(a,uint32(l1)+8)
L= *_i32(a,uint32(l0))
N=Fn20066(m,l0+16,J,K,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto c
}
Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9121663,224,9141768)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
n=0
Fn17930(m,57,524550,n,n)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return 0
f:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9121663,214,9141768)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k=0
Fn17930(m,57,524550,k,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
c:S= *_i32(a,uint32(l0)+8)
return base.B2i32(S!=0)
}
func Fn21898(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,v,w,x,b,o,p,d,g,j,q,e,y,z,A,c int32
var r,f,B,C,k,D,s,l,t,n,E,F,G,h int32
var H,I,J,K,u,L,N int64
i=0
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
b=x-112
m.G0=b
if l1&3==0{h=i
goto a
}
if l0==0{h=i
goto a
}
if l1&1==0{c=i
goto b
}
o= *_i32(a,uint32(l0)+152)
if o==0{goto e
}
p=32
d=b+p
*_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=p
*_i32(a,uint32(d)+8)=o
*_i32(a,uint32(d)+4)=5
*_i32(a,uint32(d))=9072615
g=b+52
j=1
f:q= *_i32(a,uint32(l0)+148)
if q==0{c=j
goto b
}
e=b+12
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(y)+48)
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=z
*_i32(a,uint32(e)+8)=q
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=8438167
A= *_i32(a,uint32(b)+28)
*_i32(a,uint32(g)+16)=A
H= *_i64(a,uint32(b)+20)
*_i64(a,uint32(g)+8)=H
I= *_i64(a,uint32(b)+12)
*_i64(a,uint32(g))=I
c=j+1
b:if l1&2==0{goto c
}
r= *_i32(a,uint32(l0)+144)
if r==0{goto c
}
f=b+12
B= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(B)+52)
*_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=C
*_i32(a,uint32(f)+8)=r
*_i32(a,uint32(f)+4)=5
*_i32(a,uint32(f))=9137268
k=b+32+c*20
D= *_i32(a,uint32(b)+28)
*_i32(a,uint32(k)+16)=D
J= *_i64(a,uint32(b)+20)
*_i64(a,uint32(k)+8)=J
K= *_i64(a,uint32(b)+12)
*_i64(a,uint32(k))=K
s=c+1
g:l=b+12
*_i32(a,uint32(l)+16)=0
u=0
*_i64(a,uint32(l)+8)=u
*_i64(a,uint32(l))=u
t=b+32
n=t+s*20
E= *_i32(a,uint32(b)+28)
*_i32(a,uint32(n)+16)=E
L= *_i64(a,uint32(b)+20)
*_i64(a,uint32(n)+8)=L
N= *_i64(a,uint32(b)+12)
*_i64(a,uint32(n))=N
F=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,t,l3)
a=m.M
G=m.ExcPending
if G!=0{goto h
}
h=F
a:m.G0=b+112
return h
d:base.Wasm_trap_unreachable()
for{}
e:g=b+32
j=0
goto f
c:if c!=0{s=c
goto g
}
h=0
goto a
h:return 0
}
func Fn22010(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,y,c,p,d,h,k,i,j,l,z,A,B,q,C,D int32
var E,b,n,o,e,r,s,t,u,F,G,v,w,H,I,J int32
var K,x,L,f int32
g=0
y=m.G0
c=y-16
m.G0=c
if l0==g{goto h
}
if l1==0{goto b
}
p= *_i32(a,uint32(l1))
if p==0{goto b
}
d=l1
h=p
k=g
i=g
j=g
l=g
i:z=int32(*_u8(a,uint32(h)))
switch z-112{case 0:goto j
default:b=k
n=i
o=j
e=l
case 3:goto k
}
d:r=d+20
s= *_i32(a,uint32(r))
if s!=0{d=r
h=s
k=b
i=n
j=o
l=e
goto i
}
if e==0{goto e
}
t=12
*_i32(a,uint32(c)+12)=l0+t
u=l0+108
F=Fn18914(m,e,c+t,96,u)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto e
}
v=0
*_i32(a,uint32(u))=v
f=v
c:m.G0=c+16
return f
h:f=0
goto c
b:f=1
goto c
f:b=k
n=i
o=j
e=l
goto d
g:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9109928,q,8675908)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c))=h
Fn17930(m,57,252,9040380,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=0
goto c
k:B=Fn37990(m,9072677,h+1)
a=m.M
if B!=0{goto f
}
if j==0{b=k
n=i
o=d
e=d
goto d
}
q=295
goto g
j:A=Fn37990(m,8594314,h+1)
a=m.M
if A!=0{goto f
}
if i==0{b=d
n=d
o=j
e=l
goto d
}
q=284
goto g
a:return 0
e:if b==0{goto b
}
w=0
H= *_i32(a,uint32(b)+4)
if H!=4{f=w
goto c
}
I= *_i32(a,uint32(l0)+8)
Fn18829(m,I,9122042,408)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+8)
x=Fn18840(m,K,9122042,409)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+8)=x
if x==0{f=w
goto c
}
goto b
goto b
}
func Fn22059(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ak,h,al,am,an,H,t,I,ao,g,ap,J,K,aq,L,N int32
var d,O,ar,P,as,at,au,av,aw,ax,Q,u,R,ay,b,az int32
var e,aA,aB,f,v,i,j,S,k,T,l,U,V,W,aC,X int32
var n,aD,w,Y,x,Z,aE,y,z,aa,aF,A,B,o,p,ab int32
var q,ac,r,ad,ae,af,aG,ag,s,aH,C,ah,D,ai,aI,E int32
var F,aj,aJ,aK,G,aL,aM,aN,c int32
if l1!=0{goto c
}
if l2!=0{goto c
}
if l3!=0{goto c
}
ak= *_i32(a,uint32(l0)+132)
if ak== -1{goto i
}
h=0
al= *_i32(a,uint32(l0))
am=Fn18041(m,al,h,h,24501584)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if am==0{c=h
goto a
}
H= *_i32(a,uint32(l0))
t=0
if H==t{g=t
goto d
}
I= *_i32(a,uint32(H))
if I==0{g=t
goto d
}
ao= *_i32(a,uint32(I)+4)
g=ao
d:if g==0{c=h
goto a
}
if g!=0{goto j
}
k: *_i32(a,uint32(l0)+132)=0
e:c=1
a:return c
c:if l3!=0{goto l
}
if l1==0{goto e
}
m: *_i32(a,uint32(l0)+132)= -1
d=0
O= *_i32(a,uint32(l0))
if O==d{goto n
}
ar= *_i32(a,uint32(O))
P=ar
o:if l2<0{c=d
goto a
}
if P==0{c=d
goto a
}
as= *_i32(a,uint32(l0))
at=Fn18043(m,as,l2)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if at<=0{c=d
goto a
}
av= *_i32(a,uint32(l0))
aw=Fn18041(m,av,0,l1,24501584)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if aw==0{c=d
goto a
}
Q= *_i32(a,uint32(l0))
u=0
if Q==u{b=u
goto f
}
R= *_i32(a,uint32(Q))
if R==0{b=u
goto f
}
ay= *_i32(a,uint32(R)+4)
b=ay
f:if b<0{c=d
goto a
}
az= *_i32(a,uint32(l0))
e=l0+68
aA=Fn18075(m,az,e,24501584,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if aA<=0{c=d
goto a
}
f=l0+4
v=0
i=int32(*_i8(a,uint32(e)))
if uint32(b)<2{y=i
z=v
goto g
}
j=b-1
if b!=2{goto p
}
Y=i
x=v
q:Z=int32(*_u8(a,uint32(e+x)+1))
aE=Y<<1|int32(uint32(Z)>>7)
*_u8(a,uint32(f+x))=uint8(aE)
y=Z
z=j
g:if b==16{goto r
}
aa=27
s:aF=int32(uint32(i)>>7)&aa^y<<1
*_u8(a,uint32(f+z))=uint8(aF)
A=l0+36
B=0
o=int32(*_i8(a,uint32(f)))
if uint32(b)<2{E=o
F=B
goto h
}
p=b-1
if b!=2{goto t
}
ah=o
D=B
u:ai=int32(*_u8(a,uint32(f+D)+1))
aI=ah<<1|int32(uint32(ai)>>7)
*_u8(a,uint32(A+D))=uint8(aI)
E=ai
F=p
h:if b==16{goto v
}
aj=27
w:aJ=int32(uint32(o)>>7)&aj^E<<1
*_u8(a,uint32(A+F))=uint8(aJ)
Fn18832(m,e,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
G=0
aL= *_i32(a,uint32(l0))
aM=Fn18041(m,aL,G,G,24501584)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if aM==0{c=G
goto a
}
if b!=0{goto x
}
y: *_i32(a,uint32(l0)+132)=0
goto e
i:return 0
b:return 0
j:base.MemoryFill(m,l0+68,int32(0),g)
goto k
l: *_i32(a,uint32(l0)+132)= -1
ap= *_i32(a,uint32(l0))
J=0
K=Fn18041(m,ap,l3,J,J)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
L=0
N=base.B2i32(K!=L)
if l1==L{c=N
goto a
}
if K!=0{goto m
}
c=N
goto a
n:P=0
goto o
p:S=i
k=v
z:T=f+k
l=1
U=e+k
V=int32(*_u8(a,uint32(U+l)))
W=7
aC=S<<(uint(l)%32)|int32(uint32(V)>>(uint(W)%32))
*_u8(a,uint32(T))=uint8(aC)
X=2
n=int32(*_u8(a,uint32(U+X)))
aD=V<<(uint(l)%32)|int32(uint32(n)>>(uint(W)%32))
*_u8(a,uint32(T+l))=uint8(aD)
w=k+X
if j&-2!=w{S=n
k=w
goto z
}
if j&1==0{y=n
z=j
goto g
}
Y=n
x=w
goto q
r:aa= -121
goto s
t:ab=o
q=B
A:ac=A+q
r=1
ad=f+q
ae=int32(*_u8(a,uint32(ad+r)))
af=7
aG=ab<<(uint(r)%32)|int32(uint32(ae)>>(uint(af)%32))
*_u8(a,uint32(ac))=uint8(aG)
ag=2
s=int32(*_u8(a,uint32(ad+ag)))
aH=ae<<(uint(r)%32)|int32(uint32(s)>>(uint(af)%32))
*_u8(a,uint32(ac+r))=uint8(aH)
C=q+ag
if p&-2!=C{ab=s
q=C
goto A
}
if p&1==0{E=s
F=p
goto h
}
ah=s
D=C
goto u
v:aj= -121
goto w
x:base.MemoryFill(m,e,int32(0),b)
goto y
}
func Fn22311(m*base.Module,l0 int32)int32{a:=m.M
var o,p,b,q,d,f,r,g,c,s,t,u,h,v,e,w int32
var x,y,z,i,j,A,k,B,l,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S int32
var n int64
o= *_i32(a,uint32(l0)+352)
if o!=0{goto c
}
p= *_i32(a,uint32(l0)+356)
if p!=0{goto c
}
b=Fn18843(m,l0,364,9130021,664)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto c
}
n=0
*_i64(a,uint32(b)+4)=n
*_i32(a,uint32(b)+344)=0
*_i64(a,uint32(b)+332)=n
d= *_i32(a,uint32(l0)+8)
if d!=0{goto d
}
g=0
e: *_i32(a,uint32(b)+8)=g
c= *_i32(a,uint32(l0)+332)
if c!=0{goto f
}
h=0
g: *_i32(a,uint32(b)+332)=h
v= *_i32(a,uint32(l0)+336)
if v!=0{goto h
}
i:i= *_i32(a,uint32(l0)+4)
if i!=0{goto j
}
k:k= *_i32(a,uint32(l0)+344)
if k==0{goto l
}
B= *_i32(a,uint32(l0)+348)
l=Fn18843(m,k,B,9130021,689)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+344)=l
if l==0{goto b
}
return b
c:return 0
a:return 0
b:D= *_i32(a,uint32(b)+336)
Fn17985(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+332)
Fn17981(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+4)
Fn18829(m,H,9130021,647)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+344)
Fn18829(m,J,9130021,648)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+8)
Fn17726(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+352)
Fn17305(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+356)
Fn17305(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn18829(m,b,9130021,652)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
d:f= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=f+1
if base.B2i32(0<f)==0{goto b
}
r= *_i32(a,uint32(l0)+8)
g=r
goto e
f:s= *_i32(a,uint32(c)+16)
if s==0{goto m
}
n:u= *_i32(a,uint32(l0)+332)
h=u
goto g
m:t= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=t+1
goto n
h:e=Fn17984(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+336)=e
if e==0{goto b
}
x= *_i32(a,uint32(l0)+336)
y=Fn17999(m,e,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto b
}
goto i
j:j=Fn18840(m,i,9130021,686)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+4)=j
if j==0{goto b
}
goto k
l:return b
}
func Fn22714(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,b,f,o,h,c,u,p,I,J,i,j,v,w int32
var d,K,L,x,e,y,g,z,k,A,B,q,C,l,n,N int32
var D,O,E,P,F,Q,G,H int32
r= *_i32(a,uint32(l0)+4)
s=16
t= *_i32(a,uint32(l0))
b=int32(uint32(r)>>(uint(s)%32))
f=r
o=t
h=int32(uint32(t)>>(uint(s)%32))
c=l1
u=3
p=5
for{I= *_i32(a,uint32(c+12))
J= *_i32(a,uint32(c))
i= -1
j=65535
v=(J+(h&(b^i)+o+b&f))&j
w=1
d=v<<(uint(w)%32)|int32(uint32(v)>>15)
K= *_i32(a,uint32(c+8))
L= *_i32(a,uint32(c+4))
x=(L+h+f&(d^i)+b&d)&j
e=x<<2|int32(uint32(x)>>14)
y=(K+f+b&(e^i)+d&e)&j
g=y<<3|int32(uint32(y)>>13)
z=(I+b+d&(g^i)+g&e)&j
k=z<<5|int32(uint32(z)>>11)
A=c+16
B=p-w
if B!=0{b=k
f=g
o=d
h=e
c=A
p=B
continue
}
q=u-1
if q!=0{if q==2{C=6
}else{C=5
}
l=63
n=2
N= *_i32(a,uint32(l1+k&l<<(uint(n)%32)))
D=N+d
O= *_i32(a,uint32(l1+D&l<<(uint(n)%32)))
E=O+e
P= *_i32(a,uint32(l1+E&l<<(uint(n)%32)))
F=P+g
Q= *_i32(a,uint32(l1+F&l<<(uint(n)%32)))
b=Q+k
f=F
o=D
h=E
c=A
u=q
p=C
continue
}
break
break
}
G=65535
H=16
*_i32(a,uint32(l0)+4)=g&G|k<<(uint(H)%32)
*_i32(a,uint32(l0))=d&G|e<<(uint(H)%32)
return
}
func Fn23312(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ah,d,o,p,q,g,b,e,h,r,C,D,i,E,F,ai int32
var aj,G,H,ak,f,I,J,j,al,s,t,u,K,am,an,L int32
var k,v,N,ao,ap,O,P,w,Q,R,S,x,T,aq,ar,U int32
var V,W,X,Y,Z,aa,l,as,at,y,z,A,ab,au,av,ac int32
var ad,B,ae,af,n,aw,ag,c,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI int32
ah=m.G0
d=ah-80
m.G0=d
if l2==0{goto a
}
o= *_i32(a,uint32(l2))
if o==0{goto a
}
p= *_i32(a,uint32(l2)+8)
if p==0{goto a
}
q= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+4)
b=Fn23050(m,q,o,g)
a=m.M
if b==0{goto a
}
e= *_i32(a,uint32(l2)+4)
if e==0{goto b
}
h=0
h:r=int32(*_u8(a,uint32(h+o)))
C=int32(*_u8(a,uint32(h+e)))
if r==C{goto i
}
ai=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
aj=int32(*_u8(a,uint32(C)+uint32(_consts[114])))
if ai!=aj{goto j
}
k:h=h+1
goto h
a:m.G0=d+80
return 0
b:aG=int32(*_u16(a,uint32(b)+40))
*_u16(a,uint32(d)+56)=uint16(aG)
Fn23341(m,p,1,b+38,d+8)
a=m.M
aH=int32(*_u16(a,uint32(d)+56))
*_u16(a,uint32(b)+40)=uint16(aH)
aI= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=aI|16
goto a
f:ax=ag&65531
*_u16(a,uint32(c)+55)=uint16(ax)
ay=int32(*_u16(a,uint32(c)+50))
az= *_i32(a,uint32(c)+8)
Fn23341(m,p,ay+1,az,c)
a=m.M
aA=int32(*_u16(a,uint32(c)+55))
aB=aA|128
*_u16(a,uint32(c)+55)=uint16(aB)
aC= *_i32(a,uint32(c)+36)
if aC!=0{goto a
}
aD= *_i32(a,uint32(c)+8)
aE=int32(*_u16(a,uint32(aD)))
*_u16(a,uint32(b)+38)=uint16(aE)
aF= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=aF|16
goto a
j:G=0
H= *_i32(a,uint32(q)+20)
if G<H{goto l
}
m:n=0
n:if n==0{goto b
}
aw=int32(*_u16(a,uint32(n)+55))
ag=aw
c=n
goto f
i:if r!=0{goto k
}
D= *_i32(a,uint32(b)+8)
if D==0{goto b
}
i=D
o:E=int32(*_u16(a,uint32(i)+55))
if E&3==2{ag=E
c=i
goto f
}
F= *_i32(a,uint32(i)+20)
if F!=0{i=F
goto o
}
goto b
l:ak= *_i32(a,uint32(q)+16)
f=G
p:I=base.B2i32(uint32(f)<2)
J=ak+(f^I)<<4
j= *_i32(a,uint32(J)+12)
if g==0{goto c
}
al= *_i32(a,uint32(J))
s=al
t=g
q:u=int32(*_u8(a,uint32(s)))
K=int32(*_u8(a,uint32(t)))
if u==K{goto r
}
am=int32(*_u8(a,uint32(u)+uint32(_consts[114])))
an=int32(*_u8(a,uint32(K)+uint32(_consts[114])))
if am!=an{goto s
}
t:L=1
s=s+L
t=t+L
goto q
d:af=f+1
if af!=H{f=af
goto p
}
goto m
c:O=int32(*_u8(a,uint32(e)))
if O==0{goto u
}
P=O
w=e+1
Q=0
v:R=(Q+P&223)* -1640531535
S=int32(*_u8(a,uint32(w)))
if S!=0{P=S
w=w+1
Q=R
goto v
}
x=R
w:T= *_i32(a,uint32(j)+36)
if T!=0{goto x
}
V=j+28
W=j+32
y:X=28167332
Y= *_i32(a,uint32(V))
if Y==0{B=X
goto e
}
Z=W
aa=Y
z:l= *_i32(a,uint32(Z))
as= *_i32(a,uint32(l)+16)
if x!=as{goto g
}
at= *_i32(a,uint32(l)+12)
y=at
z=e
A:A=int32(*_u8(a,uint32(y)))
ab=int32(*_u8(a,uint32(z)))
if A==ab{goto B
}
au=int32(*_u8(a,uint32(A)+uint32(_consts[114])))
av=int32(*_u8(a,uint32(ab)+uint32(_consts[114])))
if au!=av{goto g
}
C:ac=1
y=y+ac
z=z+ac
goto A
s:if I!=f{goto d
}
k=0
D:v=int32(*_u8(a,uint32(k)+uint32(_consts[115])))
N=int32(*_u8(a,uint32(k+g)))
if v==N{goto E
}
ao=int32(*_u8(a,uint32(v)+uint32(_consts[114])))
ap=int32(*_u8(a,uint32(N)+uint32(_consts[114])))
if ao!=ap{goto d
}
F:k=k+1
goto D
r:if u!=0{goto t
}
goto c
E:if v!=0{goto F
}
goto c
u:x=0
goto w
x:aq= *_i32(a,uint32(j)+24)
ar=base.I32_rem_u_s(x,aq)
U=T+ar<<3
V=U
W=U+4
goto y
e:ae= *_i32(a,uint32(B)+8)
if ae!=0{n=ae
goto n
}
goto d
G:B=X
goto e
g:ad=aa-1
if ad!=0{Z=l
aa=ad
goto z
}
goto G
B:if A!=0{goto C
}
B=l
goto e
}
func Fn23408(m*base.Module,l0 int32){a:=m.M
var f,b,g,h,i,j,k,l,c,n,d,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J int32
var e,K int64
_,_,_=k,z,B
f=m.G0
b=f+ -64
m.G0=b
e=0
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+56)=e
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+8)=e
g= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+20)=g
K= *_i64(a,uint32(l0)+16)
*_u32(a,uint32(b)+28)=uint32(K)
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h))
j= *_i32(a,uint32(i)+20)
*_i32(a,uint32(b)+24)=j
k=Fn23375(m,f+-56,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c= *_i32(a,uint32(b)+8)
n=int32(*_u8(a,uint32(b)+43))
if n!=0{goto e
}
H= *_i32(a,uint32(l0))
I= *_i32(a,uint32(b)+12)
Fn22991(m,H,c,I,0,15567)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f:m.G0=b- -64
return
a:return
e:if c==0{goto b
}
d= *_i32(a,uint32(b)+24)
if d==0{goto c
}
o= *_i32(a,uint32(d)+356)
if uint32(o)<=uint32(c){goto d
}
p= *_i32(a,uint32(d)+348)
if uint32(p)<=uint32(c){goto g
}
r= *_i32(a,uint32(d)+352)
if uint32(c)<uint32(r){goto d
}
s= *_i32(a,uint32(d)+336)
*_i32(a,uint32(c))=s
*_i32(a,uint32(d)+336)=c
b:F= *_i32(a,uint32(l0))
Fn22993(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto f
c:v= *(*int32)(unsafe.Add(a,_consts[116]))
if v!=0{goto h
}
i:D= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[D].(func(*base.Module,int32))(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
d:t= *_i32(a,uint32(d)+528)
if t==0{goto c
}
Fn22852(m,d,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:q= *_i32(a,uint32(d)+344)
*_i32(a,uint32(c))=q
*_i32(a,uint32(d)+344)=c
goto b
h:w= *(*int32)(unsafe.Add(a,_consts[118]))
x=m.T0[w].(func(*base.Module,int32)int32)(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=28166848
A= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=A-x
B=28166884
C= *(*int32)(unsafe.Add(a,_consts[120]))
*(*int32)(unsafe.Add(a,_consts[120]))=C-1
goto i
}
func Fn23527(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,k,b,c,l,n,o,p,q,r,s,t,u,v,w,x int32
var y,z,A,B,C,h,D,i,E,e,F,d,G,j,H,I int32
var J,K,f int32
_,_=x,z
g=int32(*_u8(a,uint32(l1)+15))
if g&1!=0{goto g
}
b= *_i32(a,uint32(l1)+44)
if b==0{goto c
}
c= *_i32(a,uint32(l0))
if c==0{goto d
}
l= *_i32(a,uint32(c)+356)
if uint32(l)<=uint32(b){goto e
}
n= *_i32(a,uint32(c)+348)
if uint32(n)<=uint32(b){goto h
}
p= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(p){goto e
}
q= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=q
*_i32(a,uint32(c)+336)=b
b: *_i32(a,uint32(l1)+44)=0
c:if l3!=0{goto i
}
e=l2
j:F= *_i32(a,uint32(l0))
d=Fn22872(m,F,16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+44)=d
if d==0{goto k
}
J=int32(*_u16(a,uint32(l1)+13))
K=J|4
*_u16(a,uint32(l1)+13)=uint16(K)
*_i64(a,uint32(d)+4)=0
*_i32(a,uint32(d))=e
*_i32(a,uint32(d)+12)=0
f=1
f:return f
g: *_i32(a,uint32(l1)+44)=0
k=g&254
*_u8(a,uint32(l1)+15)=uint8(k)
goto c
d:t= *(*int32)(unsafe.Add(a,_consts[116]))
if t!=0{goto l
}
m:B= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
e:r= *_i32(a,uint32(c)+528)
if r==0{goto d
}
Fn22852(m,c,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
h:o= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=o
*_i32(a,uint32(c)+344)=b
goto b
a:return 0
l:u= *(*int32)(unsafe.Add(a,_consts[118]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=28166848
y= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=y-v
z=28166884
A= *(*int32)(unsafe.Add(a,_consts[120]))
*(*int32)(unsafe.Add(a,_consts[120]))=A-1
goto m
i:h=0
D= *_i32(a,uint32(l0))
i=Fn23513(m,D,l2,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if i==0{f=h
goto f
}
e=i
goto j
k:j=0
if e==j{f=j
goto f
}
H= *_i32(a,uint32(l0))
Fn23322(m,H,e,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
}
func Fn23581(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,G,g,H,I,h,i,j,J,k,K,L,N,O,b,P int32
var f,Q,t,l,u,n,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,v,ah,o,ai,aj,p,q,ak,w,x int32
var r,y,s,al,am,z,A,an,ao,ap,aq,ar,as,B,at,C int32
var au,D,E,e,av,F,d int32
var aw int64
c=0
G= *_i32(a,uint32(l1)+12)
aw=int64(*_u16(a,uint32(l1)+52))
g=Fn22859(m,aw+1)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
*_i32(a,uint32(l1)+16)=g
if g!=0{goto j
}
ap=int32(*_u8(a,uint32(l0)+87))
if ap!=0{d=c
goto a
}
aq=int32(*_u8(a,uint32(l0)+88))
if aq!=0{d=c
goto a
}
ar=1
*_u8(a,uint32(l0)+87)=uint8(ar)
as= *_i32(a,uint32(l0)+200)
if 0<as{goto k
}
l:B=0
*_u16(a,uint32(l0)+308)=uint16(B)
at= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=at+1
C= *_i32(a,uint32(l0)+268)
if C==B{d=c
goto a
}
Fn22913(m,C,8402340,0)
a=m.M
au=m.ExcPending
if au!=0{goto d
}
D= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(D)+12)=7
E= *_i32(a,uint32(D)+168)
if E==0{d=c
goto a
}
e=E
m: *_i32(a,uint32(e)+12)=7
av= *_i32(a,uint32(e)+40)
*_i32(a,uint32(e)+40)=av+1
F= *_i32(a,uint32(e)+168)
if F!=0{e=F
goto m
}
d=c
a:return d
d:return 0
j:I=int32(*_u16(a,uint32(l1)+52))
if I!=0{goto n
}
z=c
A=g
o:an=0
*_u8(a,uint32(A+z))=uint8(an)
ao= *_i32(a,uint32(l1)+16)
d=ao
goto a
n:h=8
i=c
j=0
p:J= *_i32(a,uint32(l1)+4)
k=int32(*_i16(a,uint32(J+j)))
if 0<=k{goto q
}
if k== -1{q=68
goto e
}
N= *_i32(a,uint32(l1)+40)
O= *_i32(a,uint32(N+h))
b=O
b:P=int32(*_u8(a,uint32(b)))
f=P
r:switch f-139{case 0:goto s
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto c
case 29:goto t
case 31:goto u
case 33:goto v
case 38:goto f
case 39:goto w
default:}
if f==36{goto x
}
c:af=int32(*_u16(a,uint32(b)+5))
if af&1056!=0{goto y
}
if f==176{goto z
}
A:ah=int32(*_u8(a,uint32(b)+1))
o=ah
g:p=base.I32_extend8_s(o)
h:q=p
e:ak= *_i32(a,uint32(l1)+16)
w=65
x=base.I32_extend8_s(q)
if x<=w{goto B
}
r=x
C:if 67<=r{goto D
}
y=r
E: *_u8(a,uint32(ak+i))=uint8(y)
s=i+1
al=int32(*_u16(a,uint32(l1)+52))
if uint32(s)<uint32(al){h=h+16
i=s
j=j+2
goto p
}
am= *_i32(a,uint32(l1)+16)
z=s
A=am
goto o
q:K= *_i32(a,uint32(G)+4)
L=int32(*_u8(a,uint32(K+k*12)+5))
q=L
goto e
x:ai= *_i32(a,uint32(b)+8)
aj=Fn23415(m,ai,0)
a=m.M
p=base.I32_extend8_s(aj)
goto h
f:ad= *_i32(a,uint32(b)+20)
ae= *_i32(a,uint32(ad+8))
b=ae
goto b
v:ac=int32(*_u8(a,uint32(b)+1))
if ac!=88{goto c
}
goto f
w:X= *_i32(a,uint32(b)+12)
Y= *_i32(a,uint32(X)+20)
Z= *_i32(a,uint32(Y)+20)
aa=int32(*_i16(a,uint32(b)+32))
ab= *_i32(a,uint32(Z+aa<<4+8))
b=ab
goto b
s:U= *_i32(a,uint32(b)+20)
V= *_i32(a,uint32(U)+20)
W= *_i32(a,uint32(V+8))
b=W
goto b
i:u=68
n=int32(*_i16(a,uint32(b)+32))
if n<0{o=u
goto g
}
R=int32(*_i16(a,uint32(l)+34))
if R<=n{o=u
goto g
}
S= *_i32(a,uint32(l)+4)
T=int32(*_u8(a,uint32(S+n*12)+5))
p=base.I32_extend8_s(T)
goto h
u:t= *_i32(a,uint32(b)+44)
if t==0{goto c
}
l=t
goto i
t:Q= *_i32(a,uint32(b)+44)
l=Q
goto i
y:ag= *_i32(a,uint32(b+12))
b=ag
goto b
z:v=int32(*_u8(a,uint32(b)+2))
if v!=176{f=v
goto r
}
goto A
B:r=w
goto C
D:y=67
goto E
k: *_i32(a,uint32(l0)+296)=1
goto l
}
func Fn23964(m*base.Module,l0 int32){a:=m.M
var j,k,l,d,b,e,f,n,o,p,q,r,s,t,u,v int32
var w,x,y,g,c,h,i,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W int32
_,_,_,_,_,_=t,v,F,H,Q,S
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
d= *_i32(a,uint32(l0)+40)
if d!=0{goto c
}
d:g= *_i32(a,uint32(l0)+44)
if g!=0{goto e
}
f:L= *(*int32)(unsafe.Add(a,_consts[116]))
if L!=0{goto g
}
h:U= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[U].(func(*base.Module,int32))(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
i:W=m.G0
m.G0=W+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b=d
j:e= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(b)+16)
if f!=0{goto k
}
l:p= *(*int32)(unsafe.Add(a,_consts[116]))
if p!=0{goto m
}
n:x= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[x].(func(*base.Module,int32))(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if e!=0{b=e
goto j
}
goto d
k:n= *_i32(a,uint32(b)+8)
m.T0[f].(func(*base.Module,int32))(m,n)
a=m.M
o=m.ExcPending
if o==0{goto l
}
a:return
m:q= *(*int32)(unsafe.Add(a,_consts[118]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=28166848
u= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=u-r
v=28166884
w= *(*int32)(unsafe.Add(a,_consts[120]))
*(*int32)(unsafe.Add(a,_consts[120]))=w-1
goto n
e:c=g
o:h= *_i32(a,uint32(c)+44)
i= *_i32(a,uint32(c)+40)
if i!=0{goto p
}
q:B= *(*int32)(unsafe.Add(a,_consts[116]))
if B!=0{goto r
}
s:J= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[J].(func(*base.Module,int32))(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if h!=0{c=h
goto o
}
if l0==0{goto i
}
goto f
p:z= *_i32(a,uint32(c)+4)
m.T0[i].(func(*base.Module,int32))(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto q
r:C= *(*int32)(unsafe.Add(a,_consts[118]))
D=m.T0[C].(func(*base.Module,int32)int32)(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=28166848
G= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=G-D
H=28166884
I= *(*int32)(unsafe.Add(a,_consts[120]))
*(*int32)(unsafe.Add(a,_consts[120]))=I-1
goto s
g:N= *(*int32)(unsafe.Add(a,_consts[118]))
O=m.T0[N].(func(*base.Module,int32)int32)(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=28166848
R= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=R-O
S=28166884
T= *(*int32)(unsafe.Add(a,_consts[120]))
*(*int32)(unsafe.Add(a,_consts[120]))=T-1
goto h
}
func Fn24024(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var u,v,n,E,g,o,w,p,F,x,y,z,d,q,G,A int32
var i,e,H,r,f,j,s,t,I,k,J,B,h,C,K,L int32
var N,O,b,c,D,l int32
var P,Q int64
u=0
v=1
n= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(l0))
g= *_i32(a,uint32(E)+4)
if l1&v==u{goto e
}
if n!=0{w=n
goto f
}
o=v
g: *_i32(a,uint32(l0)+8)=o
w=o
f:p= *_i32(a,uint32(g))
F= *_i32(a,uint32(g)+12)
P= *_i64(a,uint32(g)+24)
x= *_i32(a,uint32(l0)+4)
y=w-1
z=32768
if z<=l3{goto h
}
d=l3
i:q=Fn24178(m,F,P,x,y,48,l2,d)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
A= *_i32(a,uint32(p)+28)
if A<=0{l=q
goto b
}
if q!=0{l=q
goto b
}
i=u
e=A
j:H= *_i32(a,uint32(p)+32)
r= *_i32(a,uint32(H+i<<2))
if r<=0{goto k
}
f=0
j=f
s=f
l:if d<=j{b=f
c=e
goto a
}
t=j+1
I=int32(*_u8(a,uint32(l2+j)))
if uint32(I)<192{goto m
}
if d<=t{b=f
c=e
goto a
}
k=t
n:J=int32(*_i8(a,uint32(k+l2)))
if-65<J{goto o
}
B=k+1
if d!=B{k=B
goto n
}
if s+1!=r{b=f
c=e
goto a
}
h=d
d:C=s+1
if C!=r{j=h
s=C
goto l
}
if h==0{b=f
c=e
goto a
}
K= *_i32(a,uint32(g)+12)
Q= *_i64(a,uint32(g)+24)
L=Fn24178(m,K,Q,x,y,base.I32_extend8_s(i+49),l2,h)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
O= *_i32(a,uint32(p)+28)
b=L
c=O
a:D=i+1
if c<=D{l=b
goto b
}
if b==0{i=D
e=c
goto j
}
l=b
b:return l
e:o=n+1
goto g
h:d=z
goto i
c:return 0
k:b=0
c=e
goto a
m:h=t
goto d
o:h=k
goto d
}
func Fn24400(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,S,f,i,T,z,A,b,j,U,V,W,X,B,c,C int32
var D,E,k,l,F,n,o,p,G,H,q,I,Y,d,J,K int32
var L,r,s,N,t,u,v,O,P,w,Z,h,Q,aa,g,ab int32
var ac,x,ad,ae,e,af int32
var R,ag int64
y=0
R= *_i64(a,uint32(l0)+1568)
if R!= -1{goto j
}
if l1==0{goto b
}
*_i32(a,uint32(l1))=0
b:return-1
j:S=m.G0
f=S-16
m.G0=f
i= *_i32(a,uint32(l0)+40)
if i==0{goto c
}
T=int32(*_u8(a,uint32(i)+4))
if T&32==0{goto c
}
b=i+56
d:j= *_i32(a,uint32(b)+64)
if j==0{goto e
}
U=int32(*_u8(a,uint32(j)+4))
if U&32==0{goto e
}
Fn24446(m,j,l0)
a=m.M
V=m.ExcPending
if V!=0{goto f
}
e:W=int32(*_u8(a,uint32(b)+68))
X=W|1
*_u8(a,uint32(b)+68)=uint8(X)
B=f+4
*_i64(a,uint32(B)+4)=0
*_i32(a,uint32(B))=b
c=f+4
C= *_i32(a,uint32(c))
D= *_i32(a,uint32(C))
if D==0{goto g
}
E= *_i32(a,uint32(c)+8)
if E!=0{goto k
}
l:l= *_i32(a,uint32(c)+4)
F= *_i32(a,uint32(C)+16)
if uint32(F)<=uint32(l){goto g
}
n=D+l<<2
o=l
m:p= *_i32(a,uint32(n))
if p!=0{goto n
}
G=o+1
if F!=G{n=n+4
o=G
goto m
}
g:H=0
o:q=H
p:if q==0{g=y
goto h
}
I=q
q:Y= *_i32(a,uint32(I)+4)
d=f+4
J= *_i32(a,uint32(d))
K= *_i32(a,uint32(J))
if K==0{goto i
}
L= *_i32(a,uint32(d)+8)
if L!=0{goto r
}
s:s= *_i32(a,uint32(d)+4)
N= *_i32(a,uint32(J)+16)
if uint32(N)<=uint32(s){goto i
}
t=K+s<<2
u=s
t:v= *_i32(a,uint32(t))
if v!=0{goto u
}
O=u+1
if N!=O{t=t+4
u=O
goto t
}
i:P=0
v:w=P
w:Z= *_i32(a,uint32(Y))
h=Z
x:if h!=0{goto y
}
if w!=0{I=w
goto q
}
g=0
h:ab=int32(*_u8(a,uint32(b)+68))
ac=ab&254
*_u8(a,uint32(b)+68)=uint8(ac)
x= *_i32(a,uint32(b)+64)
if x==0{e=g
goto a
}
ad=int32(*_u8(a,uint32(x)+4))
if ad&32==0{e=g
goto a
}
Fn24448(m,x,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto f
}
e=g
a:m.G0=f+16
if e==0{goto z
}
if l1!=0{goto A
}
B:af= *_i32(a,uint32(e)+216)
return af
c:z= *_i32(a,uint32(l0)+44)
if z!=0{goto C
}
A= *_i32(a,uint32(l0)+20)
if A==0{e=y
goto a
}
b=A+368
goto d
C:b=z+368
goto d
f:return 0
k:k= *_i32(a,uint32(E))
*_i32(a,uint32(c)+8)=k
if k!=0{H=k
goto o
}
goto l
n: *_i32(a,uint32(c)+8)=p
*_i32(a,uint32(c)+4)=o+1
q=p
goto p
r:r= *_i32(a,uint32(L))
*_i32(a,uint32(d)+8)=r
if r!=0{P=r
goto v
}
goto s
u: *_i32(a,uint32(d)+8)=v
*_i32(a,uint32(d)+4)=u+1
w=v
goto w
y:Q= *_i32(a,uint32(h)+4)
aa= *_i32(a,uint32(h)+12)
ag= *_i64(a,uint32(Q))
if ag!=R{h=aa
goto x
}
g=Q
goto h
z: *_i64(a,uint32(l0)+1568)= -1
if l1==0{goto b
}
*_i32(a,uint32(l1))=0
return-1
A: *_i32(a,uint32(l1))=e
goto B
}
func Fn24633(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,c,l,i,E,F,G,H,I,g,J,n,K,r,s,b int32
var L,N,O,o,P,Q,t,R,u,S,T,U,v,w,j,x int32
var V,W,y,z,A,X,Y,Z,h,d,aa,ab,B,ac,k,ad int32
var ae,af,p,ag,ah,ai,aj,e,ak,C,al,am,an,ao,f,ap int32
var aq,ar,as,q int32
D=m.G0
c=D-48
m.G0=c
l= *_i32(a,uint32(l0)+8)
i=l+8
E=Fn24285(m,i,c+44,c+40)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
if E==0{goto h
}
k:G= *_i32(a,uint32(l))
H= *_i32(a,uint32(c)+44)
I= *_i32(a,uint32(c)+40)
g=Fn25513(m,G,H,I)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
n=0
K=base.B2i32(n<=g)
if n<=g{goto l
}
r=n
m: *_i32(a,uint32(c+36))=r
if K==0{goto n
}
N= *_i32(a,uint32(c)+36)
Fn24286(m,i,N)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
o= *_i32(a,uint32(i))
if o==0{goto o
}
P= *_i32(a,uint32(o)+8)
Q= *_i32(a,uint32(o)+12)
t=base.B2i32(uint32(Q)<=uint32(P))
p:if t!=0{goto h
}
if l1==0{goto f
}
R=int32(*_u8(a,uint32(l1)+1075))
if R&64==0{goto f
}
u= *_i32(a,uint32(l1)+2064)
if u!=0{goto q
}
r:T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T)+8)
if U<=0{goto f
}
v=0
w= *_i32(a,uint32(i))
if w==v{goto s
}
j=w
x=v
t:V= *_i32(a,uint32(j)+12)
W= *_i32(a,uint32(j)+8)
y=V+x-W
z= *_i32(a,uint32(j))
if z!=0{j=z
x=y
goto t
}
A=y
u: *_i32(a,uint32(c))=A
Fn24491(m,l1,l0,8670381,c)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
f:Y=Fn24285(m,i,c+44,c+40)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
if Y!=0{goto k
}
h:h=0
d= *_i32(a,uint32(l))
aa=int32(*_u8(a,uint32(d)+1623))
if aa!=0{e=h
goto b
}
ab= *_i32(a,uint32(d)+1488)
if ab<0{e=h
goto b
}
B=int32(*_u8(a,uint32(d)+1624))
if B&9!=0{e=h
goto b
}
ac= *_i32(a,uint32(d)+492)
if ac==15{e=h
goto b
}
if B&2!=0{goto g
}
k=1
ad= *_i32(a,uint32(d)+24)
ae= *_i32(a,uint32(d)+1452)
if ad!=ae{e=k
goto b
}
af=int32(*_u8(a,uint32(d)+1623))
p=int32(*_u8(a,uint32(d)+1624))
if af|p&8!=0{goto i
}
ag= *_i32(a,uint32(d)+56)
if ag==0{goto i
}
ah= *_i32(a,uint32(d)+1548)
ai= *_i32(a,uint32(d)+1432)
if uint32(ai)<uint32(ah){e=k
goto b
}
if p&4!=0{goto g
}
e=k
b:if e!=0{q=h
goto j
}
if l1==0{goto d
}
ak=int32(*_u8(a,uint32(l1)+1075))
if ak&64==0{goto d
}
C= *_i32(a,uint32(l1)+2064)
if C!=0{goto v
}
an= *(*int32)(unsafe.Add(a,_consts[121]))
if an<=0{goto d
}
w:Fn24494(m,l1,9024856,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
d:f= *_i32(a,uint32(l0)+12)
if f==0{goto e
}
switch int32(1){case 0:goto x
case 1:goto y
case 2:goto z
default:}
e:q=h
j:m.G0=c+48
return q
c:return 0
l:r=g
goto m
n:switch g+905{case 0:goto A
case 1:goto B
case 2:goto C
case 3:goto D
case 4:goto E
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto F
case 368:goto G
case 369:goto H
case 370:goto I
case 371:goto J
case 372:goto K
case 373:goto L
case 374:goto M
case 375:goto N
case 376:goto O
case 377:goto P
case 378:goto Q
case 379:goto R
case 380:goto S
case 381:goto T
case 382:goto U
case 383:goto V
case 384:goto W
case 386:goto X
case 387:goto Y
case 388:goto Z
case 389:goto aa
case 390:goto ab
case 391:goto ac
case 392:goto ad
case 393:goto ae
case 394:goto af
case 395:goto ag
case 396:goto ah
case 397:goto ai
case 398:goto aj
case 399:goto ak
case 400:goto al
case 401:goto am
case 402:goto an
case 403:goto ao
case 404:goto ap
default:}
if g==0{s=8546698
goto aq
}
F:s=8984268
aq:b=s
a: *_i32(a,uint32(c)+20)=b
*_i32(a,uint32(c)+16)=g
Fn24486(m,l1,8628177,c+16)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
q=16
goto j
A:b=8933204
goto a
G:b=8595096
goto a
B:b=9049275
goto a
C:b=8849130
goto a
D:b=9060292
goto a
E:b=8402354
goto a
H:b=8932834
goto a
I:b=8799831
goto a
J:b=8647445
goto a
K:b=9045665
goto a
L:b=8941492
goto a
M:b=9026714
goto a
N:b=8846342
goto a
O:b=8782736
goto a
P:b=8671278
goto a
Q:b=9215392
goto a
R:b=8735527
goto a
S:b=8720935
goto a
T:b=8646998
goto a
U:b=8646745
goto a
V:b=9018200
goto a
W:b=8647198
goto a
X:b=8892496
goto a
Y:b=8809508
goto a
Z:b=8484807
goto a
aa:b=9024240
goto a
ab:b=9049827
goto a
ac:b=8892233
goto a
ad:b=9018330
goto a
ae:b=8782116
goto a
af:b=8846373
goto a
ag:b=9018546
goto a
ah:b=8954436
goto a
ai:b=9049804
goto a
aj:b=9285035
goto a
ak:b=8541680
goto a
al:b=8647063
goto a
am:b=8809529
goto a
an:b=8742246
goto a
ao:b=8994827
goto a
ap:b=8487519
goto a
o:t=1
goto p
q:S= *_i32(a,uint32(u)+4)
if S<=0{goto f
}
goto r
s:A=0
goto u
g:aj=Fn25489(m,d)
a=m.M
e=aj
goto b
i:if p&12==0{e=k
goto b
}
goto g
v:al= *_i32(a,uint32(C)+4)
if al<=0{goto d
}
am= *(*int32)(unsafe.Add(a,_consts[121]))
if 0<am{goto w
}
goto d
z:ar=Fn24323(m,f)
a=m.M
if ar!=0{goto e
}
as= *_i32(a,uint32(f)+440)
*_i32(a,uint32(f)+440)=as|4
goto e
y:aq= *_i32(a,uint32(f)+440)
*_i32(a,uint32(f)+440)=aq|4
goto e
x:ap= *_i32(a,uint32(f)+440)
*_i32(a,uint32(f)+440)=ap& -5
goto e
}
func Fn25324(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,p,e,q,r,i,s,j,f,k,t,b,u,v,c,w int32
var x,y,l,z,A,B,n,C,D,E,F,G,H,I,J,K int32
var L,N,g,h int32
var o int64
d=0
p=m.G0
e=p-16
m.G0=e
*_i32(a,uint32(e)+12)=d
q=int32(*_u8(a,uint32(l2)+442))
if q&1==d{f=d
goto b
}
r=int32(*_u8(a,uint32(l1)+2107))
i=int32(*_u8(a,uint32(l1)+2105))
s=int32(*_u8(a,uint32(l1)+2108))
if s&8==0{goto d
}
if i&1==0{goto d
}
f=24609280
b:k=27
t= *(*int32)(unsafe.Add(a,_consts[122]))
b=m.T0[t].(func(*base.Module,int32,int32)int32)(m,1,128)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b==0{g=k
h=d
goto c
}
*_i32(a,uint32(b)+28)=f
v= *(*int32)(unsafe.Add(a,_consts[123]))
*_i32(a,uint32(b))=v
c=b+68
*_i32(a,uint32(c)+16)=0
o=0
*_i64(a,uint32(c)+8)=o
*_i64(a,uint32(c))=o
*_i32(a,uint32(c)+24)=65536
*_i32(a,uint32(c)+28)=2
*_i32(a,uint32(c)+20)=1
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(w)+12)
y= *(*int32)(unsafe.Add(a,_consts[122]))
l=m.T0[y].(func(*base.Module,int32,int32)int32)(m,1,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+32)=l
if l==0{goto e
}
n=Fn24308(m,e+12,27921692,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if n!=0{goto f
}
N= *_i32(a,uint32(e)+12)
g=0
h=N
c: *_i32(a,uint32(l0))=h
m.G0=e+16
return g
d:if i&2==0{f=24609424
goto b
}
if i&1==0{f=24609388
goto b
}
if r&255==1{goto g
}
j=24609352
h:f=j
goto b
g:j=24609316
goto h
a:return 0
e:A= *(*int32)(unsafe.Add(a,_consts[124]))
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g=k
h=d
goto c
f:D= *_i32(a,uint32(b)+64)
E= *(*int32)(unsafe.Add(a,_consts[124]))
m.T0[E].(func(*base.Module,int32))(m,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+64)=0
Fn24276(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+32)
I= *(*int32)(unsafe.Add(a,_consts[124]))
m.T0[I].(func(*base.Module,int32))(m,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[124]))
m.T0[K].(func(*base.Module,int32))(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g=n
h=d
goto c
}
func Fn25529(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,ad,c,E,F,n,g,d,h,i,G,H,I,o,J,w int32
var K,t,L,ae,x,N,af,ag,ah,ai,aj,ak,O,p,y,P int32
var al,Q,am,an,ao,ap,z,aq,R,f,A,S,q,j,e,k int32
var l,T,U,V,r,W,B,X,u,Y,ar,C,Z,as,at,au int32
var av,aw,ax,aa,s,D,ab,ay,ac,az,aA,aB,aC,b int32
v=0
ad=m.G0
c=ad-16
m.G0=c
if l2<v{goto g
}
if l1==0{goto h
}
z=Fn25435(m,l0,base.I64_extend_i32_s(l1))
a=m.M
if z==0{goto i
}
aq=int32(*_u8(a,uint32(z)+92))
if aq&2!=0{goto j
}
R=z
k:f=R
l:if f==0{b=v
goto a
}
A= *_i32(a,uint32(f)+76)
if 2147483647<base.I64_extend_i32_u(l2)-base.I64_extend_i32_s(A){goto m
}
S=l2-A
*_i32(a,uint32(c)+12)=S
if l2==A{b=v
goto a
}
q=f+76
j=f+72
e=f- -64
if S<0{goto n
}
ab=Fn25538(m,q,e,j,c+12)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if ab!=0{b=ab
goto a
}
ac= *_i32(a,uint32(c)+12)
if 0<ac{goto o
}
aB=Fn25498(m,l0,f,0,1)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
b=aB
a:m.G0=c+16
return b
g:b= -501
goto a
h:E= *_i32(a,uint32(l0)+1532)
F=l2-E
*_i32(a,uint32(c)+12)=F
if l2==E{goto p
}
n=l0+1532
g=l0+1528
d=l0+1520
if F<0{goto q
}
P=Fn25538(m,n,d,g,c+12)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if P!=0{b=P
goto a
}
Q= *_i32(a,uint32(c)+12)
if 0<Q{goto r
}
ao=Fn25497(m,l0,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
b=ao
goto a
p:b=0
goto a
q:h=c+12
i= *_i32(a,uint32(h))
if 0<i{goto s
}
x= -524
N= *_i32(a,uint32(n))
if base.I64_extend_i32_s(N)+base.I64_extend_i32_s(i)<0{p=x
goto c
}
af= *_i32(a,uint32(d))
if af< -2147483648-i{p=x
goto c
}
ag= *_i32(a,uint32(g))
if i+2147483647<ag{p=x
goto c
}
*_i32(a,uint32(n))=i+N
ah= *_i32(a,uint32(d))
ai= *_i32(a,uint32(h))
*_i32(a,uint32(d))=ah+ai
aj= *_i32(a,uint32(g))
ak= *_i32(a,uint32(h))
*_i32(a,uint32(g))=aj-ak
O=0
*_i32(a,uint32(h))=O
p=O
c:y=p
e:b=y
goto a
s:G= *_i32(a,uint32(d))
H=0
if H<G{goto t
}
I=H
u:o=I-i
if 0<=o{goto v
}
J= *_i32(a,uint32(n))
if o+2147483647<J{p= -524
goto c
}
*_i32(a,uint32(n))=J-o
w= *_i32(a,uint32(g))
K=0-o
if w<K{goto w
}
t=K
x: *_i32(a,uint32(g))=w-t
L= *_i32(a,uint32(d))
*_i32(a,uint32(d))=L&(L>>31)+t
ae= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ae-t
y=0
goto e
t:I=G
goto u
v: *_i32(a,uint32(d))=o
y=0
goto e
w:t=w
goto x
b:return 0
r:am=Fn25512(m,l0,0,Q)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
b=am
goto a
i:f=0
goto l
j:R=0
goto k
m:b= -524
goto a
n:k=c+12
l= *_i32(a,uint32(k))
if 0<l{goto y
}
C= -524
Z= *_i32(a,uint32(q))
if base.I64_extend_i32_s(Z)+base.I64_extend_i32_s(l)<0{s=C
goto d
}
as= *_i32(a,uint32(e))
if as< -2147483648-l{s=C
goto d
}
at= *_i32(a,uint32(j))
if l+2147483647<at{s=C
goto d
}
*_i32(a,uint32(q))=l+Z
au= *_i32(a,uint32(e))
av= *_i32(a,uint32(k))
*_i32(a,uint32(e))=au+av
aw= *_i32(a,uint32(j))
ax= *_i32(a,uint32(k))
*_i32(a,uint32(j))=aw-ax
aa=0
*_i32(a,uint32(k))=aa
s=aa
d:D=s
f:b=D
goto a
y:T= *_i32(a,uint32(e))
U=0
if U<T{goto z
}
V=U
A:r=V-l
if 0<=r{goto B
}
W= *_i32(a,uint32(q))
if r+2147483647<W{s= -524
goto d
}
*_i32(a,uint32(q))=W-r
B= *_i32(a,uint32(j))
X=0-r
if B<X{goto C
}
u=X
D: *_i32(a,uint32(j))=B-u
Y= *_i32(a,uint32(e))
*_i32(a,uint32(e))=Y&(Y>>31)+u
ar= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ar-u
D=0
goto f
z:V=T
goto A
B: *_i32(a,uint32(e))=r
D=0
goto f
C:u=B
goto D
o:az=Fn25512(m,l0,l1,ac)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
b=az
goto a
}
func Fn25682(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ah,G,ai,aj,H,s,I,t,c,ak,J,K,al,j,am,b int32
var an,ao,L,N,o,u,g,ap,aq,O,d,P,v,w,x,ar int32
var Q,R,y,h,z,k,S,A,T,U,p,q,V,W,as,X int32
var Y,Z,B,aa,C,ab,D,E,l,e,at,au,ac,ad,r,F int32
var i,av,aw,ae,n,af,ag,f int32
ah= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(ah))
ai=Fn37990(m,G,8774211)
a=m.M
if ai!=0{goto m
}
s=24641056
n:if s!=0{ag=s
goto h
}
I= *_i32(a,uint32(l0)+44)
if I!=0{goto o
}
C= -1
ab= *(*int32)(unsafe.Add(a,_consts[125]))
if ab==0{f=C
goto c
}
D=ab
E=27922084
p:l= *_i32(a,uint32(D))
if l==0{f=C
goto c
}
e=Fn37997(m,l)
a=m.M
if l1==0{goto a
}
if l==0{goto a
}
if uint32(l2)<=uint32(e-1){goto a
}
at=Fn38000(m,l1,l,e)
a=m.M
if at!=0{goto i
}
if l2==e{goto q
}
au=int32(*_u8(a,uint32(l1+e)))
if au!=44{goto i
}
n=l1
d:if n!=0{ag=D
goto h
}
af= *_i32(a,uint32(E))
if af!=0{D=af
E=E+4
goto p
}
f=C
c:return f
h: *_i32(a,uint32(l0)+20)=ag
f=0
goto c
m:aj=Fn37990(m,G,8774188)
a=m.M
if aj!=0{goto r
}
H=24641056
s:s=H
goto n
r:H=0
goto s
o:t=0
c=I
f:if c==0{goto t
}
ak=int32(*_u8(a,uint32(c)))
if ak==0{goto u
}
J=44
K=Fn37989(m,c,J)
a=m.M
al=int32(*_u8(a,uint32(K)))
if al==J{goto v
}
j=0
w:if j!=0{goto x
}
am=Fn37997(m,c)
a=m.M
b=am
y:if l1==0{goto b
}
if c==0{goto b
}
if uint32(l2)<=uint32(b-1){goto b
}
an=Fn38000(m,l1,c,b)
a=m.M
if an!=0{goto j
}
if l2==b{goto z
}
ao=int32(*_u8(a,uint32(l1+b)))
if ao!=44{goto j
}
d=l1
e:if d!=0{goto A
}
if j!=0{goto B
}
aa=0
C:if d==0{c=aa
goto f
}
f=t
goto c
t:return-1
u:return-1
v:j=K
goto w
x:b=j-c
goto y
b:d=0
goto e
j:L=Fn37982(m,l1,44,l2)
a=m.M
if L==0{goto b
}
N=l1+l2
o=L
D:if o==N{goto b
}
u=N-o
if uint32(l2)<uint32(u){goto b
}
if uint32(u)<=uint32(b){goto b
}
g=o+1
ap=Fn38000(m,g,c,b)
a=m.M
if ap!=0{goto k
}
if l2==g+(b-l1){goto E
}
aq=int32(*_u8(a,uint32(b+g)))
if aq!=44{goto k
}
d=g
goto e
z:d=l1
goto e
k:O=Fn37982(m,g,44,u-1)
a=m.M
if O!=0{o=O
goto D
}
goto b
E:d=g
goto e
A:P= *(*int32)(unsafe.Add(a,_consts[125]))
if P==0{f= -1
goto c
}
v=P
w=27922084
F:x= *_i32(a,uint32(v))
ar=Fn37997(m,x)
a=m.M
if ar==b{goto G
}
H:Y= *_i32(a,uint32(w))
if Y!=0{v=Y
w=w+4
goto F
}
Z= -1
if d==0{t=Z
goto f
}
f=Z
goto c
I: *_i32(a,uint32(l0)+20)=v
B=0
if d==B{t=B
goto f
}
f=B
goto c
G:if b==0{goto J
}
Q=int32(*_u8(a,uint32(x)))
if Q==0{goto K
}
R=1
y=x+R
h=c
z=b-R
k=Q
L:S=int32(*_u8(a,uint32(h)))
if k!=S{p=h
q=k
goto g
}
if S==0{p=h
q=k
goto g
}
if z==0{p=h
q=k
goto g
}
A=1
T=h+A
U=int32(*_u8(a,uint32(y)))
if U!=0{y=y+A
h=T
z=z-A
k=U
goto L
}
p=T
q=0
g:V=p
W=q
M:as=int32(*_u8(a,uint32(V)))
X=W-as
N:if X==0{goto I
}
goto H
J:X=0
goto N
K:V=c
W=0
goto M
B:aa=j+1
goto C
a:n=0
goto d
i:ac=Fn37982(m,l1,44,l2)
a=m.M
if ac==0{goto a
}
ad=l1+l2
r=ac
O:if r==ad{goto a
}
F=ad-r
if uint32(l2)<uint32(F){goto a
}
if uint32(F)<=uint32(e){goto a
}
i=r+1
av=Fn38000(m,i,l,e)
a=m.M
if av!=0{goto l
}
if l2==i+(e-l1){goto P
}
aw=int32(*_u8(a,uint32(e+i)))
if aw!=44{goto l
}
n=i
goto d
q:n=l1
goto d
l:ae=Fn37982(m,i,44,F-1)
a=m.M
if ae!=0{r=ae
goto O
}
goto a
P:n=i
goto d
}
func Fn25754(m*base.Module,l0 int32){a:=m.M
var f,D,g,r,h,s,b,t,E,F,u,v,c,w,G,H int32
var x,I,J,y,z,d,A,K,L,B,N,O,P,p,Q,e int32
var R,S,T,i,j,U,V,W,X,q,k,l,Y,Z,aa,ab int32
var C,ac,ad,n,o,ae,af,ag,ah int32
_=S
f= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(f))
g= *_i32(a,uint32(D)+76)
r= *_i32(a,uint32(l0)+uint32(_consts[126]))
if r!=0{goto d
}
e:return
d:h=f+24
s=f+16
b=r
f:t= *_i32(a,uint32(b))
E= *_i32(a,uint32(b)+36)
F= *_i32(a,uint32(f))
u= *_i32(a,uint32(F)+76)
v= *_i32(a,uint32(s)+4)
if v!=0{goto g
}
h:I= *_i32(a,uint32(b)+36)
J= *_i32(a,uint32(f))
y= *_i32(a,uint32(J)+76)
z= *_i32(a,uint32(s)+4)
if z!=0{goto i
}
j:N= *_i32(a,uint32(b)+28)
if N==0{goto b
}
O= *_i32(a,uint32(b)+36)
P= *_i32(a,uint32(f))
p= *_i32(a,uint32(P)+76)
Q= *_i32(a,uint32(p)+4)
e=m.T0[Q].(func(*base.Module,int32,int32)int32)(m,16,p)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if e!=0{goto k
}
S=Fn25714(m,p,-6,9313944)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:n= *_i32(a,uint32(b))
o= *_i32(a,uint32(b)+4)
if o!=0{goto l
}
ae= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ae)+4)=n
m:if n!=0{goto n
}
af= *_i32(a,uint32(b)+8)
*_i32(a,uint32(af))=o
o:ag= *_i32(a,uint32(g)+12)
m.T0[ag].(func(*base.Module,int32,int32))(m,b,g)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if t!=0{b=t
goto f
}
goto e
c:ac= *_i32(a,uint32(g)+12)
m.T0[ac].(func(*base.Module,int32,int32))(m,C,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
p:k= *_i32(a,uint32(c))
l= *_i32(a,uint32(c)+4)
if l!=0{goto q
}
Y= *_i32(a,uint32(c)+8)
*_i32(a,uint32(Y)+4)=k
r:if k!=0{goto s
}
Z= *_i32(a,uint32(c)+8)
*_i32(a,uint32(Z))=l
t:aa= *_i32(a,uint32(u)+12)
m.T0[aa].(func(*base.Module,int32,int32))(m,c,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
C=w
goto c
g:c=v
u:w= *_i32(a,uint32(c)+16)
G=int32(*_u8(a,uint32(w)))
if G==101{goto v
}
w:x= *_i32(a,uint32(c))
if x!=0{c=x
goto u
}
goto h
v:H= *_i32(a,uint32(c)+12)
if H==E{goto p
}
goto w
k: *_i32(a,uint32(e)+12)=O
*_i32(a,uint32(e))=0
*_i32(a,uint32(e)+8)=h
q= *_i32(a,uint32(h))
*_i32(a,uint32(h))=e
*_i32(a,uint32(e)+4)=q
if q!=0{goto x
}
*_i32(a,uint32(h)+4)=e
y:goto b
z:i= *_i32(a,uint32(d))
j= *_i32(a,uint32(d)+4)
if j!=0{goto A
}
U= *_i32(a,uint32(d)+8)
*_i32(a,uint32(U)+4)=i
B:if i!=0{goto C
}
V= *_i32(a,uint32(d)+8)
*_i32(a,uint32(V))=j
D:W= *_i32(a,uint32(y)+12)
m.T0[W].(func(*base.Module,int32,int32))(m,d,y)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
C=A
goto c
i:d=z
E:A= *_i32(a,uint32(d)+16)
K=int32(*_u8(a,uint32(A)))
if K==103{goto F
}
G:B= *_i32(a,uint32(d))
if B!=0{d=B
goto E
}
goto j
F:L= *_i32(a,uint32(d)+12)
if L==I{goto z
}
goto G
a:return
A: *_i32(a,uint32(j))=i
goto B
C: *_i32(a,uint32(i)+4)=j
goto D
x: *_i32(a,uint32(q))=e
goto y
q: *_i32(a,uint32(l))=k
goto r
s: *_i32(a,uint32(k)+4)=l
goto t
l: *_i32(a,uint32(o))=n
goto m
n: *_i32(a,uint32(n)+4)=o
goto o
}
func Fn25778(m*base.Module,l0 int32)int32{a:=m.M
var g,d,i,c,e,j,f,h int32
var b int64
g=0
*_i32(a,uint32(l0)+92)=g
*_i32(a,uint32(l0)+36)=g
*_i32(a,uint32(l0)+32)=16653
*_i32(a,uint32(l0)+28)=16654
*_i64(a,uint32(l0+8))=0
b=0
*_i64(a,uint32(l0))=b
*_i64(a,uint32(l0)+260)=b
*_i64(a,uint32(l0)+48)=b
d=0
*_i32(a,uint32(l0)+100)=d
*_i64(a,uint32(l0)+596)=b
*_i64(a,uint32(l0)+64)=b
*_i32(a,uint32(l0)+252)=d
*_i64(a,uint32(l0)+140)=b
*_i64(a,uint32(l0)+156)=b
*_i64(a,uint32(l0)+116)=b
*_i64(a,uint32(l0)+124)=b
*_i32(a,uint32(l0)+584)=d
*_i64(a,uint32(l0)+576)=b
*_i64(a,uint32(l0)+568)=b
*_i64(a,uint32(l0)+560)=b
*_i32(a,uint32(l0)+60)=d
*_i64(a,uint32(l0)+76)=64424509456
*_i64(a,uint32(l0)+84)=17179869195
i= *_i32(a,uint32(l0)+588)
*_i32(a,uint32(l0)+588)=i&-4096|16
*_i32(a,uint32(l0)+608)=d
*_i32(a,uint32(l0)+268)=63
*_i64(a,uint32(l0)+172)=b
*_i32(a,uint32(l0)+72)=d
c=Fn38022(m,740)
a=m.M
if c!=0{e=0
base.MemoryFill(m,c,e,int32(740))
*_u8(a,uint32(c)+716)=uint8(e)
j=1
*_u8(a,uint32(c)+192)=uint8(j)
*_i32(a,uint32(c)+196)=24654496
*_i32(a,uint32(c)+736)=e
*_i32(a,uint32(c)+732)=16653
*_i32(a,uint32(c)+728)=16654
*_i32(a,uint32(c)+452)=24778156
f=c
}else{f=0
}
*_i32(a,uint32(l0)+604)=f
if f!=0{*_i32(a,uint32(l0)+552)=0
*_i64(a,uint32(l0)+544)=0
h=1
}else{h=0
}
return h
}
func Fn25867(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,d,p,q,c,r,b,s,g,h,t,i,u,v,j,w int32
var x,e,k,l,y,z,f,A,B,C,D,E,n,F,G,H int32
_=F
o= *_i32(a,uint32(l0)+792)
if uint32(o)<uint32(l2){goto c
}
d= *_i32(a,uint32(l0)+820)
if d!=0{goto f
}
g:c=Fn25827(m,l0,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c==0{goto c
}
if l2!=0{goto h
}
i: *_i32(a,uint32(l0)+824)=l2
*_i32(a,uint32(l0)+820)=c
b=c
j:Fn25836(m,l0,b,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l2==0{goto d
}
g= *_i32(a,uint32(l0)+220)
h=768
t=int32(*_u8(a,uint32(l0)+391))
if t&32!=0{goto k
}
i=base.B2i32(g&2048==0)
l:if i==0{goto d
}
u= *_i32(a,uint32(l0)+416)
v=Fn14991(m,u,b,l2)
a=m.M
*_i32(a,uint32(l0)+416)=v
d:j=0
w=Fn25846(m,l0,j,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto m
}
e= *_i32(a,uint32(b))
k=8
l=int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(k)%32))^base.I32_rotr(e,k)
if l==1229531648{goto e
}
if l==1296891946{goto e
}
Fn25816(m,l0,9018971)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
c:F=Fn25846(m,l0,l2,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn25816(m,l0,8402340)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
f:p= *_i32(a,uint32(l0)+824)
if uint32(l2)<=uint32(p){b=d
goto j
}
*_i64(a,uint32(l0)+820)=0
Fn25824(m,l0,d)
a=m.M
q=m.ExcPending
if q==0{goto g
}
a:return 0
h:base.MemoryFill(m,c,int32(0),l2)
goto i
k:i=base.B2i32(g&h!=h)
goto l
m:n=0
n:return n
e:if l0==0{goto b
}
if l1==0{goto b
}
if b==0{goto b
}
z= *_i32(a,uint32(l0)+216)
if z&16384!=0{goto b
}
f=Fn25829(m,l0,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if f==0{goto o
}
if l2!=0{goto p
}
q:Fn25791(m,l0,l1,32768,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+168)=f
*_i32(a,uint32(l1)+164)=l2
D= *_i32(a,uint32(l1)+200)
*_i32(a,uint32(l1)+200)=D|32768
E= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=E|65536
b:n=3
goto n
o:Fn25808(m,l0,9145954)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
p:base.MemoryCopy(m,f,b,l2)
goto q
}
func Fn26132(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,x,ac,ad,ae,af,ag,ah,ai,aj,p,aK,y,d,aL,ak int32
var h,b,z,i,al,q,am,e,aM,an,aN,ao,r,s,A,B int32
var ap,aq,C,D,E,F,G,aO,H,I,aP,J,K,ar,t,as int32
var L,at,au,av,u,N,O,aw,ax,ay,P,Q,R,S,f,T int32
var az,j,c,U,k,aA,v,aB,g,aQ,aC,aR,V,l,aD,aE int32
var W,n,aS,aF,aT,X,aG,aH,w,Y,Z,aI,aJ,aa,ab int32
o=0
if o<l1{x=l1
}else{x=o
}
ac=l0+32
ad=l0+40
ae=l0+16
af=l0+24
ag=8
ah=l0+ag
ai= *_i32(a,uint32(l0)+96)
aj= *_i32(a,uint32(l0)+92)
p= *_i32(a,uint32(l0)+84)
aK=int32(*_u8(a,uint32(l0)+140))
if aK&ag!=0{y=ad
d=o
for{if d==x{break
}
aL= *_i32(a,uint32(y))
ak=0
h=base.B2i32(d!=ak)<<2
b= *_i32(a,uint32(ac+h))
z= *_i32(a,uint32(h+ae))
i= *_i32(a,uint32(h+af))
if d!=0{al=ai
}else{al=ak
}
q=p>>(uint(al)%32)
if d!=0{am=aj
}else{am=0
}
e=p>>(uint(am)%32)
aM= *_i32(a,uint32(h+ah))
an=q+aM-i
aN= *_i32(a,uint32(l0+h))
ao=e+aN-z
r=0
s=1
A=aL<<(uint(s)%32)
B=A+b*r<<(uint(s)%32)
ap=B+z<<(uint(s)%32)
if r<i{aq=i
}else{aq=r
}
C=r
D=B
E=B-e<<(uint(s)%32)
F=ap
G=ap-2
for{if base.B2i32(C==aq)==0{aO=int32(*_u16(a,uint32(D)))
H=E
I=e
for{if I!=0{*_u16(a,uint32(H))=uint16(aO)
H=H+2
I=I-1
continue
}
break
break
}
aP=int32(*_u16(a,uint32(G)))
J=F
K=ao
for{if K!=0{*_u16(a,uint32(J))=uint16(aP)
J=J+2
K=K-1
continue
}
break
break
}
ar=1
t=b<<(uint(ar)%32)
C=C+ar
D=t+D
E=t+E
F=F+t
G=t+G
continue
}
break
break
}
as=1
L=A+(0-e)<<(uint(as)%32)
at=0
if at<q{au=q
}else{au=at
}
av=1
u=(z+e+ao)<<(uint(av)%32)
N=au
O=L-b*q<<(uint(as)%32)
for{if N!=0{if u!=0{base.MemoryCopy(m,O,L,u)
}else{}
N=N-1
O=b<<(uint(av)%32)+O
continue
}
break
break
}
aw=1
ax=0
if ax<an{ay=an
}else{ay=ax
}
P=1
Q=ay
R=A+(b*i<<(uint(aw)%32)-e<<(uint(aw)%32))
for{if Q!=0{if u!=0{base.MemoryCopy(m,R,L+(i-P)*b<<(uint(P)%32),u)
}else{}
Q=Q-1
R=b<<(uint(P)%32)+R
continue
}
break
break
}
y=y+4
d=d+1
continue
break
}
}else{S=ad
f=o
for{if f==x{break
}
T= *_i32(a,uint32(S))
az=0
j=base.B2i32(f!=az)<<2
c= *_i32(a,uint32(ac+j))
U= *_i32(a,uint32(j+ae))
k= *_i32(a,uint32(j+af))
if f!=0{aA=ai
}else{aA=az
}
v=p>>(uint(aA)%32)
if f!=0{aB=aj
}else{aB=0
}
g=p>>(uint(aB)%32)
aQ= *_i32(a,uint32(j+ah))
aC=v+aQ-k
aR= *_i32(a,uint32(l0+j))
V=g+aR-U
l=0
aD=l-g
if l<k{aE=k
}else{aE=l
}
W=aE-l
n=T+c*l
for{if W!=0{if g!=0{aS=int32(*_u8(a,uint32(n)))
base.MemoryFill(m,n+aD,aS,g)
}else{}
if V!=0{aF=U+n
aT=int32(*_u8(a,uint32(aF-1)))
base.MemoryFill(m,aF,aT,V)
}else{}
W=W-1
n=c+n
continue
}
break
break
}
X=T+aD
aG=0
if aG<v{aH=v
}else{aH=aG
}
w=U+g+V
Y=X-c*v
Z=aH
for{if Z!=0{if w!=0{base.MemoryCopy(m,Y,X,w)
}else{}
Y=c+Y
Z=Z-1
continue
}
break
break
}
aI=0
if aI<aC{aJ=aC
}else{aJ=aI
}
aa=T+(c*k-g)
ab=aJ
for{if ab!=0{if w!=0{base.MemoryCopy(m,aa,X+(k-1)*c,w)
}else{}
aa=c+aa
ab=ab-1
continue
}
break
break
}
S=S+4
f=f+1
continue
break
}
}
return
}
func Fn26831(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,e,aj,n,q,r,s,t,u,o,v,k,w,b,x,c int32
var y,l,z,p,A,B,C,d,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,S,T,ak,f,g,al,am,an,U,ao int32
var V,ap,W,aq,h,i,X,Y,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,ai int32
j=0
for{if j!=4{e=int32(*_u8(a,uint32(l3)))
aj=int32(*_u8(a,uint32(l2)))
n=j+(l0+l1*-7)
q=n+l1
r=q+l1
s=r+l1
t=int32(*_u8(a,uint32(s)))
u=l1+s
o=int32(*_u8(a,uint32(u)))
v=l1+u
k=int32(*_u8(a,uint32(v)))
w=l1+v
b=int32(*_u8(a,uint32(w)))
x=l1+w
c=int32(*_u8(a,uint32(x)))
y=l1+x
l=int32(*_u8(a,uint32(y)))
z=l1+y
p=int32(*_u8(a,uint32(z)))
A=l1+z
B=int32(*_u8(a,uint32(A)))
C=k-l
d=31
D=C>>(uint(d)%32)
E=1
F=b-c
G=F>>(uint(d)%32)
H=t-o
I=H>>(uint(d)%32)
J=o-k
K=J>>(uint(d)%32)
L=k-b
N=L>>(uint(d)%32)
O=l-c
P=O>>(uint(d)%32)
Q=p-l
R=Q>>(uint(d)%32)
S=B-p
T=S>>(uint(d)%32)
ak=int32(*_u8(a,uint32(l4)))
f=1
g=3
al=int32(*_u8(a,uint32(n)))
am=int32(*_u8(a,uint32(q)))
an=int32(*_u8(a,uint32(r)))
U=l1+A
ao=int32(*_u8(a,uint32(U)))
V=l1+U
ap=int32(*_u8(a,uint32(V)))
W=l1+V
aq=int32(*_u8(a,uint32(W)))
h=1
i=3
X=W+l1*-12
Y=l1+X
Z=l1+Y
aa=l1+Z
ab=l1+aa
ac=l1+ab
ad=l1+ac
ae=l1+ad
af=l1+ae
ag=l1+af
ah=l1+ag
ai=l1+ah
Fn26832(m,0-base.B2i32(uint32(int32(uint32(C^D-D)>>(uint(E)%32))+(F^G-G)<<(uint(E)%32))<=uint32(aj))&(base.B2i32(uint32(H^I-I)<=uint32(e))&base.B2i32(uint32(J^K-K)<=uint32(e))&base.B2i32(uint32(L^N-N)<=uint32(e))&base.B2i32(uint32(O^P-P)<=uint32(e))&base.B2i32(uint32(Q^R-R)<=uint32(e))&base.B2i32(uint32(S^T-T)<=uint32(e))),ak,0-base.B2i32(uint32(k-b+f)<uint32(g))&base.B2i32(uint32(l-c+f)<uint32(g))&base.B2i32(uint32(o-b+f)<uint32(g))&base.B2i32(uint32(p-c+f)<uint32(g))&base.B2i32(uint32(t-b+f)<uint32(g))&base.B2i32(uint32(B-c+f)<uint32(g)),0-base.B2i32(uint32(an-b+h)<uint32(i))&base.B2i32(uint32(ao-c+h)<uint32(i))&base.B2i32(uint32(am-b+h)<uint32(i))&base.B2i32(uint32(ap-c+h)<uint32(i))&base.B2i32(uint32(al-b+h)<uint32(i))&base.B2i32(uint32(aq-c+h)<uint32(i)),n,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,l1+ai)
a=m.M
j=j+1
continue
}
break
break
}
return
}
func Fn29102(m*base.Module,l0 int32){a:=m.M
var i,p,q,r,s,d,b,j,c,h,t,u,k,v,w,e int32
var x,y,z,l,A,B,C,n,o,f,g,D int32
base.MemoryCopy(m,l0+381960,l0+257552,int32(48))
base.MemoryCopy(m,l0+382008,l0+257888,int32(204))
base.MemoryCopy(m,l0+382360,l0+383424,int32(712))
i= *_i32(a,uint32(l0))
base.MemoryCopy(m,l0+383072,i+69512,int32(76))
p= *_i32(a,uint32(l0)+uint32(_consts[127]))
*_i32(a,uint32(l0)+uint32(_consts[128]))=p
q= *_i32(a,uint32(l0)+uint32(_consts[129]))
*_i32(a,uint32(l0)+uint32(_consts[130]))=q
r=int32(*_u8(a,uint32(l0)+uint32(_consts[131])))
if r&253==0{goto c
}
s=int32(*_u8(a,uint32(l0)+uint32(_consts[132])))
d=261936
b=1
f:if d==261964{goto c
}
j=l0+d
c= *_i32(a,uint32(j))
if d!=261948{f=1
g=b
goto a
}
h=0
t=Fn27568(m,l0)
a=m.M
if t==h{e=h
goto b
}
u= *_i32(a,uint32(l0)+uint32(_consts[133]))
if u!=0{e=h
goto b
}
k=1
v=int32(*_u8(a,uint32(l0)+uint32(_consts[134])))
if v==k{e=k
goto b
}
w= *_i32(a,uint32(l0)+uint32(_consts[135]))
e=base.B2i32(1<w)
b:if e==0{goto d
}
x= *_i32(a,uint32(i)+uint32(_consts[136]))
if x!=0{goto d
}
if c==0{f=b
g=b
goto a
}
y= *_i32(a,uint32(c)+1244)
z= *_i32(a,uint32(l0)+uint32(_consts[137]))
l= *_i32(a,uint32(l0+244140+z<<2))
A= *_i32(a,uint32(l)+1244)
if y==A{goto g
}
n=0
h:o=n|s
f=o
g=o
a:if c==0{goto e
}
if f&1==0{goto e
}
*_i32(a,uint32(j))=0
D= *_i32(a,uint32(c))
*_i32(a,uint32(c))=D-1
e:d=d+4
b=g
goto f
c:return
d:f=b
g=b
goto a
g:B= *_i32(a,uint32(c)+1252)
C= *_i32(a,uint32(l)+1252)
n=base.B2i32(B==C)
goto h
}
func Fn29506(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,G,H,s,I,t,u,j,k,J,K,c,v,l,w int32
var L,N,n,o,d,x,p,y,O,z,P,A,q,e,B,r int64
var Q,f,g,h,C,i,D,E,F float64
b= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l0)+uint32(_consts[138]))
if G==0{goto c
}
N= *_i64(a,uint32(b)+uint32(_consts[139]))
H= *_i32(a,uint32(l0)+uint32(_consts[140]))
n=N+base.I64_extend_i32_s(H-l1)
d:o= *_i64(a,uint32(b)+uint32(_consts[141]))
if n<o{goto e
}
d=o
f: *_i64(a,uint32(b)+uint32(_consts[139]))=d
s= *_i32(a,uint32(l0)+uint32(_consts[142]))
if s==1{goto g
}
y=d
h: *_i64(a,uint32(b)+uint32(_consts[143]))=y
I= *_i32(a,uint32(b)+uint32(_consts[136]))
if I==0{goto a
}
t= *_i32(a,uint32(l0)+uint32(_consts[144]))
u= *_i32(a,uint32(l0)+uint32(_consts[145]))
j=t+1
k=t*13568+22808
i:if u<=j{goto a
}
J= *_i32(a,uint32(l0)+uint32(_consts[146]))
K= *_i32(a,uint32(l0)+uint32(_consts[147]))
c=J+K*u*13568+k
O= *_i64(a,uint32(c)+uint32(_consts[148]))
Q= *_f64(a,uint32(c)+uint32(_consts[149]))
f=base.F64_div(base.F64_convert_i64_s(O),Q)
z=base.I64_reinterpret_f64(f)
v=base.I32_wrap_i64(int64(uint64(z)>>52))&2047
if uint32(v)<=1074{goto j
}
E=f
k:F=E
l:l=c+216
P= *_i64(a,uint32(l))
A=P+base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(F)-l1)
q= *_i64(a,uint32(c))
if A<q{goto m
}
e=q
n: *_i64(a,uint32(l))=e
w=c+184
*_i64(a,uint32(w))=e
if s==1{goto o
}
p:j=j+1
k=k+13568
goto i
c:L= *_i64(a,uint32(b)+uint32(_consts[139]))
n=L-base.I64_extend_i32_s(l1)
goto d
e:d=n
goto f
g:x=0-o
if x<d{goto q
}
p=x
r: *_i64(a,uint32(b)+uint32(_consts[139]))=p
y=p
goto h
q:p=d
goto r
a:return
j:if uint32(v)<=1021{goto s
}
g=base.F64_abs(f)
h=base.F64_sub(base.F64_add(base.F64_add(g,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),g)
if base.F64_gt(h,float64(0.5))!=0{goto t
}
C=base.F64_add(g,h)
if base.F64_le(h,float64(-0.5))==0{i=C
goto b
}
i=base.F64_add(C,float64(1))
b:if z<0{goto u
}
D=i
v:E=D
goto k
s:F=base.F64_mul(f,float64(0))
goto l
t:i=base.F64_add(base.F64_add(g,h),float64(-1))
goto b
u:D=base.F64_neg(i)
goto v
m:e=A
goto n
o:B=0-q
if B<e{goto w
}
r=B
x: *_i64(a,uint32(w))=r
*_i64(a,uint32(l))=r
goto p
w:r=e
goto x
}
func Fn29626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,g,h,i,j,k,l,E,n,o,p,q,r,s,t,F int32
var u,G,H,v,w,I,J,K,x,L,N,d,y,e,z,A int32
var f,B,C,D,b int32
c=0
g=int32(*_u16(a,uint32(l0)))
if g&7!=0{b=c
goto a
}
h=int32(*_u16(a,uint32(l0)+2))
if h&7!=0{b=c
goto a
}
i=5
j=l3<<(uint(i)%32)
k=base.I32_extend16_s(g)
l=j+k
E= *_i32(a,uint32(l2)+4024)
n=E<<(uint(i)%32)
if l<n{b=c
goto a
}
o=5
p=l4<<(uint(o)%32)
q=base.I32_extend16_s(h)
r=p+q
s= *_i32(a,uint32(l2)+4032)
t=s<<(uint(o)%32)
if r<t{b=c
goto a
}
F=int32(*_u8(a,uint32(l5)+uint32(_consts[150])))
u=F<<3+j+k
G= *_i32(a,uint32(l2)+4028)
if G<<5<u{b=c
goto a
}
H=int32(*_u8(a,uint32(l5)+uint32(_consts[151])))
v=H<<3+p+q
w= *_i32(a,uint32(l2)+4036)
if w<<5<v{b=c
goto a
}
I=int32(*_u8(a,uint32(l2)+12))
if I!=1{goto b
}
J= *_i32(a,uint32(l1)+uint32(_consts[152]))
K=int32(*_u8(a,uint32(J)+77))
if K!=0{goto b
}
x=int32(1)<<(uint(l5)%32)
if x&65539==0{goto c
}
L= *_i32(a,uint32(l2)+1356)
if L==0{goto c
}
if r<t+32{b=c
goto a
}
c:if x&131077==0{goto b
}
N= *_i32(a,uint32(l2)+1360)
if N==0{goto b
}
if l<n+32{b=c
goto a
}
b:d=l3>>(uint(l6)%32)
y=int32(4)<<(uint(l6)%32)
e=base.I32_div_s(u>>3-1,y)
if d<e{b=c
goto a
}
z=1
A=(v>>3-z)>>6
f=4
B=(w+(s^-1))>>(uint(f)%32)+z
C=l4>>(uint(f)%32)-f
if C+d*B<=A+e*B{b=c
goto a
}
if 64<y{goto d
}
D=5
e:b=base.B2i32(A<C+(d-e)*D)
a:return b
d:D=6
goto e
}
func Fn29639(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var an,b,ao,ap,aq,j,ar,as,at,au,av,aw,f,ax,g,u int32
var k,v,w,ay,az,aA,x,l,y,aB,z,aC,aD,aE,aF,A int32
var B,C,D,E,F,G,H,I,aG,J,aH,aI,aJ,K,L,n int32
var N,h,O,P,aK,aL,Q,R,aM,aN,S,T,U,aO,d,aP int32
var aQ,aR,V,aS,aT,W,e,aU,X,Y,aV,o,p,aW,Z,q int32
var aa,c,i,r,ab,ac,ad,aX,ae int64
var s,t,af,ag,aY,ah,aZ,ai,aj,ak,a0,al,am float64
_=aU
an=m.G0
b=an-32
m.G0=b
if l7==0{goto b
}
ao= *_i32(a,uint32(l2)+uint32(_consts[153]))
if ao==0{goto b
}
*_i32(a,uint32(l7))=1
aa=0
*_i64(a,uint32(l4)+24)=aa
*_i64(a,uint32(l4)+8)=aa
*_i32(a,uint32(l4))=0
b:ap= *_i32(a,uint32(l3)+4048)
aq= *_i32(a,uint32(ap))
j=int32(*_i8(a,uint32(aq)+16))
ar= *_i32(a,uint32(l2)+24)
as= *_i32(a,uint32(l2)+40)
at= *_i32(a,uint32(l3)+28)
au= *_i32(a,uint32(l3)+44)
av= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(av+l1*56)+uint32(_consts[154]))
f=m.T0[aw].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ar,as,at,au,b+28)
a=m.M
ax=m.ExcPending
if ax!=0{goto e
}
*_i32(a,uint32(b)+12)=0
g= *_i32(a,uint32(b)+28)
u=2
k=int32(*_u8(a,uint32(l2)+uint32(_consts[155])))
if k==u{goto f
}
K=int32(*_u8(a,uint32(l1)+uint32(_consts[163])))
L=int32(*_u8(a,uint32(k)+uint32(_consts[165])))
if uint32(K)<uint32(L){goto g
}
n=L
h:if 2<=uint32(n){goto i
}
N=n
j:h=N
c:if k!=0{goto k
}
O=h
l:if 9<uint32(l1){goto m
}
P=h
n:aK= *_i32(a,uint32(l3)+4048)
aL= *_i32(a,uint32(aK))
*_u8(a,uint32(aL)+133)=uint8(P)
if l5!=0{goto o
}
p:Q= *_i32(a,uint32(b)+12)
if l6==0{goto d
}
if j!=0{goto q
}
R=0
r:if R!=0{goto d
}
c=base.I64_extend_i32_u(g)
aM=int32(*_u8(a,uint32(l1)+uint32(_consts[150])))
aN=int32(*_u8(a,uint32(l1)+uint32(_consts[151])))
S=b+24
T=16
U=b+T
aO=m.G0
d=aO-T
m.G0=d
aP= *_i32(a,uint32(l2)+uint32(_consts[166]))
aQ=int32(*_u8(a,uint32(aP)+140))
if aQ&8!=0{goto s
}
V=3
t:if c==0{goto u
}
s=base.F64_convert_i32_u(aM*aN)
t=base.F64_div(base.F64_convert_i64_s(c),s)
aS= *_i32(a,uint32(l2)+68)
aT=int32(*_i16(a,uint32(aS)+2))
W=aT>>(uint(V)%32)
af=base.F64_convert_i32_u(W)
if 1<W{goto v
}
ag=float64(1)
w:aY=Fn37884(m,base.F64_div(t,ag))
a=m.M
Fn29535(m,l1,t,aY,d)
a=m.M
ah=float64(0)
aZ= *_f64(a,uint32(d))
ai=base.F64_mul(aZ,s)
if base.F64_lt(ai,ah)!=0{goto x
}
aj=ai
y:e=base.I32_trunc_sat_f64_s(base.F64_add(aj,float64(0.5)))
if e==0{goto z
}
ak=float64(0)
a0= *_f64(a,uint32(d)+8)
al=base.F64_mul(base.F64_mul(t,a0),s)
if base.F64_lt(al,ak)!=0{goto A
}
am=al
B:i=base.I64_trunc_sat_f64_s(base.F64_add(am,float64(0.5)))
r=int64(*_i32(a,uint32(l2)+uint32(_consts[167])))
aU=base.B2i32(i<<7+(r*base.I64_extend_i32_s(e)+256)>>9<c<<11)
if i<<7+(r*base.I64_extend_i32_s(e)+256)>>9<c<<11{goto C
}
ab=c<<4
D:if i<<7+(r*base.I64_extend_i32_s(e)+256)>>9<c<<11{goto E
}
X=0
F:ac=ab
Y=X
G: *_i64(a,uint32(U))=ac
*_i32(a,uint32(S))=Y
H:m.G0=d+16
aV= *_i32(a,uint32(b)+28)
o=aV
I: *_i32(a,uint32(l2+j<<2)+uint32(_consts[168]))=o
ad=base.I64_extend_i32_u(o)
*_i64(a,uint32(l4)+24)=ad
p=0
aW= *_i32(a,uint32(b)+24)
Z=base.B2i32(Q!=p)&base.B2i32(p<j)
if Z!=0{goto J
}
q=aW
K: *_i32(a,uint32(l4))=q
aX= *_i64(a,uint32(b)+16)
if Z!=0{goto L
}
ae=aX
M: *_i64(a,uint32(l4)+8)=ae
*_u8(a,uint32(l4)+32)=uint8(base.B2i32(q==0))
m.G0=b+32
return
e:return
f:v= *_i32(a,uint32(l0)+uint32(_consts[156]))
if v==0{goto N
}
w=1
ay= *_i32(a,uint32(l2)+68)
az=int32(*_i16(a,uint32(ay)+2))
aA= *_i32(a,uint32(l2)+uint32(_consts[157]))
x=az>>(uint(aA-5)%32)
l=x*x
y=l<<(uint(w)%32)
aB= *_i32(a,uint32(l2)+uint32(_consts[158]))
z=2
aC= *_i32(a,uint32(aB>>6<<(uint(z)%32))+uint32(_consts[159]))
if z<=v{goto O
}
A=w
P:B=aC
C=A
D=base.B2i32(uint32(f)<uint32(y))
Q:E=0
if base.B2i32(D==E)&base.B2i32(uint32(g)<=uint32(int32(uint32(f*B)>>2)))==E{goto R
}
I=1
S:aG=int32(*_u8(a,uint32(l0)+uint32(_consts[164])))
if aG==3{goto T
}
U:h=I
goto c
N:B=8
C=1
D=0
goto Q
O:if uint32(l)<=uint32(g){goto a
}
aD= *_i32(a,uint32(l2)+uint32(_consts[160]))
if uint32(l)<=uint32(aD){goto a
}
aE=int32(*_u8(a,uint32(l2)+uint32(_consts[161])))
if aE!=0{goto a
}
aF=int32(*_u8(a,uint32(l2)+uint32(_consts[162])))
if aF!=0{goto a
}
*_i32(a,uint32(b+12))=1
a:A=base.B2i32(uint32(y)<=uint32(f))
goto P
R:F=2
G=int32(*_u8(a,uint32(l1)+uint32(_consts[163])))
if uint32(F)<=uint32(G){goto V
}
H=G
W:I=H
goto S
V:H=F
goto W
T:J=1
aH= *_i32(a,uint32(l2)+uint32(_consts[149]))
aI= *_i32(a,uint32(aH))
aJ=int32(*_u16(a,uint32(aI)+155))
if base.B2i32(uint32(aJ&7-J)<2)&C!=0{h=J
goto c
}
goto U
g:n=K
goto h
i:N=2
goto j
k:O=u
goto l
m:P=O
goto n
o: *_i32(a,uint32(l5))=f
goto p
d: *_i64(a,uint32(b)+16)=2147483647
*_i32(a,uint32(b)+24)=2147483647
o=g
goto I
q:R=Q
goto r
s:aR= *_i32(a,uint32(l2)+uint32(_consts[157]))
V=aR-5
goto t
u: *_i64(a,uint32(U))=0
*_i32(a,uint32(S))=0
goto H
v:ag=base.F64_mul(af,af)
goto w
x:aj=ah
goto y
z:ac=c<<4
Y=0
goto G
A:am=ak
goto B
C:ab=i
goto D
E:X=e
goto F
J:q=p
goto K
L:ae=ad<<4
goto M
}
func Fn29755(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int64{a:=m.M
var ad,b,y,ae,k,z,e,af,ag,ah,ai,A,l,c,d,aj int32
var ak,B,C,D,E,n,o,p,q,r,s,t,f,g,F,al int32
var h,G,am,an,ao,ap,H,aq,ar,as,at,au,av,aw,ax,I int32
var ay,i,u,az,aA,J,j,aB,K,L,N,O,aC,P,Q,v int32
var R,S,w,T,U,V,aD,W,X,x,Y,Z,aa,ab,ac,aE int32
var aF,aG,aH int32
ad=m.G0
b=ad-8208
m.G0=b
y=l1+l2*1336
ae= *_i32(a,uint32(y+252))
k= *_i32(a,uint32(y+268))
z=ae+(k*l5+l6)<<2
e=l1+l2*72
af= *_i32(a,uint32(e)+16)
ag=int32(*_u16(a,uint32(af+l4<<1)))
ah= *_i32(a,uint32(e)+4)
ai= *_i32(a,uint32(e)+24)
A= *_i32(a,uint32(e)+40)
l=int32(*_u8(a,uint32(l7)+uint32(_consts[169])))
c=int32(*_u8(a,uint32(l)+uint32(_consts[170])))
d=int32(*_u8(a,uint32(l)+uint32(_consts[171])))
aj= *_i32(a,uint32(l1)+uint32(_consts[166]))
ak=int32(*_u8(a,uint32(aj)+140))
if ak&8!=0{goto f
}
q=z
r=b
s=c
g:if 0<s{goto h
}
t=b
i:f=l1+224
g=0
F=int32(*_u8(a,uint32(l0)+uint32(_consts[172])))
al= *_i32(a,uint32(l1)+uint32(_consts[149]))
h= *_i32(a,uint32(al))
G=int32(*_u16(a,uint32(h)+155))
am= *_i32(a,uint32(f+G&7<<2)+uint32(_consts[173]))
if am!=0{j=g
goto b
}
if int32(1)<<(uint(l7)%32)&399376!=0{j=g
goto b
}
if base.B2i32(l2!=g)==0{goto j
}
H=G&128
if H!=0{goto c
}
aq=int32(*_i8(a,uint32(h)+16))
if 0<aq{goto c
}
ar=int32(*_u8(a,uint32(h)+3))
as=int32(*_u8(a,uint32(ar)+uint32(_consts[176])))
at=int32(*_u8(a,uint32(as)+uint32(_consts[177])))
i=at
u=g
d:az=Fn29738(m,l7,u,F)
a=m.M
aA= *_i32(a,uint32(az<<6+i&255<<2)+uint32(_consts[178]))
if aA!=0{goto k
}
J=0
l:j=J
b:Fn27063(m,f,ah+l4<<6,j&255,l7,t,64,ag,F)
a=m.M
aB=m.ExcPending
if aB!=0{goto e
}
K=b+8200
L=b+8204
N= *_i32(a,uint32(l1)+uint32(_consts[179]))
if 0<=N{goto m
}
aC=int32(*_u8(a,uint32(l3)+uint32(_consts[170])))
P=1
Q= *_i32(a,uint32(l1+l2*1336+248))
v=aC-(l5<<2+(P<<(uint(Q)%32)>>(uint(P)%32)-N)>>(uint(Q)%32))
if v<c{goto n
}
R=c
o:S=0
if S<=v{goto p
}
w=S
q:T= *_i32(a,uint32(l1)+uint32(_consts[180]))
if 0<=T{ab=w
ac=d
goto r
}
U=w
V=T
s:aD=int32(*_u8(a,uint32(l3)+uint32(_consts[171])))
W=1
X= *_i32(a,uint32(l1+l2*1336+244))
x=aD-(l6<<2+(W<<(uint(X)%32)>>(uint(W)%32)-V)>>(uint(X)%32))
if x<d{goto t
}
Y=d
u:Z=0
if Z<=x{goto v
}
aa=Z
w:ab=U
ac=aa
r:if K==0{goto a
}
if L==0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[181]))=ac
*_i32(a,uint32(b)+uint32(_consts[182]))=ab
a:aE= *_i32(a,uint32(b)+uint32(_consts[182]))
aF= *_i32(a,uint32(b)+uint32(_consts[181]))
aG=Fn29554(m,l0,l1,ai+(l5*A+l6)<<2,A,t,64,l,c,d,aE,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto e
}
m.G0=b+8208
return base.I64_extend_i32_u(aG<<4)
f:B=0
if B<c{goto x
}
C=B
y:D=1
E=d<<(uint(D)%32)
n=z<<1
o=b
p=C
z:if p!=0{goto A
}
t=int32(uint32(b)>>1)
goto i
x:C=c
goto y
A:if E!=0{goto B
}
C:n=n+k<<(uint(D)%32)
o=o+128
p=p-1
goto z
B:base.MemoryCopy(m,o,n,E)
goto C
h:if d!=0{goto D
}
E:q=q+k
r=r+64
s=s-1
goto g
D:base.MemoryCopy(m,r,q,d)
goto E
j:an= *_i32(a,uint32(l1)+uint32(_consts[174]))
ao= *_i32(a,uint32(l1)+uint32(_consts[175]))
ap=int32(*_u8(a,uint32(an+ao*l5+l6)))
j=ap
goto b
c:au= *_i32(a,uint32(l1)+uint32(_consts[174]))
av= *_i32(a,uint32(l1)+uint32(_consts[175]))
aw= *_i32(a,uint32(f)+1360)
ax= *_i32(a,uint32(f)+1356)
I=int32(*_u8(a,uint32(int32(int64(au+av*(l5<<(uint(aw)%32)))+int64(l6<<(uint(ax)%32))))))
if H!=0{i=I
u=1
goto d
}
ay=int32(*_i8(a,uint32(h)+16))
i=I
u=base.B2i32(0<ay)
goto d
k:J=i
goto l
e:return 0
m:O= *_i32(a,uint32(l1)+uint32(_consts[180]))
if O<0{U=c
V=O
goto s
}
if K==0{goto a
}
if L==0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[182]))=c
*_i32(a,uint32(b)+uint32(_consts[181]))=d
goto a
n:R=v
goto o
p:w=R
goto q
t:Y=x
goto u
v:aa=Y
goto w
}
func Fn30049(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,f,g,y,h,b,z,i,A,j,B,k,C,l,D,n int32
var E,o,F,p,G,q,H,r,I,s,J,t,K,u,L,v int32
var N,w,e,x,c int32
a=l0
f=0
g=l1+1
b:y=int32(*(*uint16)(unsafe.Add(d,uint32(a+2))))
h=f+base.B2i32(y!=0)
if l2<h{goto c
}
b=0
z=int32(*(*uint16)(unsafe.Add(d,uint32(a+4))))
i=h+base.B2i32(z!=b)
if l2<i{c=b
goto a
}
A=int32(*(*uint16)(unsafe.Add(d,uint32(a+6))))
j=i+base.B2i32(A!=0)
if l2<j{c=b
goto a
}
B=int32(*(*uint16)(unsafe.Add(d,uint32(a+8))))
k=j+base.B2i32(B!=0)
if l2<k{c=b
goto a
}
C=int32(*(*uint16)(unsafe.Add(d,uint32(a+10))))
l=k+base.B2i32(C!=0)
if l2<l{c=b
goto a
}
D=int32(*(*uint16)(unsafe.Add(d,uint32(a+12))))
n=l+base.B2i32(D!=0)
if l2<n{c=b
goto a
}
E=int32(*(*uint16)(unsafe.Add(d,uint32(a+14))))
o=n+base.B2i32(E!=0)
if l2<o{c=b
goto a
}
F=int32(*(*uint16)(unsafe.Add(d,uint32(a+16))))
p=o+base.B2i32(F!=0)
if l2<p{c=b
goto a
}
G=int32(*(*uint16)(unsafe.Add(d,uint32(a+18))))
q=p+base.B2i32(G!=0)
if l2<q{c=b
goto a
}
H=int32(*(*uint16)(unsafe.Add(d,uint32(a+20))))
r=q+base.B2i32(H!=0)
if l2<r{c=b
goto a
}
I=int32(*(*uint16)(unsafe.Add(d,uint32(a+22))))
s=r+base.B2i32(I!=0)
if l2<s{c=b
goto a
}
J=int32(*(*uint16)(unsafe.Add(d,uint32(a+24))))
t=s+base.B2i32(J!=0)
if l2<t{c=b
goto a
}
K=int32(*(*uint16)(unsafe.Add(d,uint32(a+26))))
u=t+base.B2i32(K!=0)
if l2<u{c=b
goto a
}
L=int32(*(*uint16)(unsafe.Add(d,uint32(a+28))))
v=u+base.B2i32(L!=0)
if l2<v{c=b
goto a
}
N=int32(*(*uint16)(unsafe.Add(d,uint32(a+30))))
w=v+base.B2i32(N!=0)
if l2<w{c=b
goto a
}
e=1
x=g-e
if uint32(e)<uint32(x){a=a+32
f=w
g=x
goto b
}
c=e
a:return c
c:return 0
}
func Fn30314(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var C,D,E,c,o,p,d,q,k,l,F,G,r,e,s,t int32
var u,v,f,b,w,g,x,H,h,I,i,j,J,K,y,L int32
var N,O,P,z,Q,A,n,R,B,S,T,U int32
C=int32(*_i16(a,uint32(l2)))
D=int32(*_i16(a,uint32(l3)))
*_i32(a,uint32(l4))=C-D
E= *_i32(a,uint32(l0)+360)
c=l5-1
if c==0{}else{o=c&3
if o!=0{p=l4
d=0
q=c
for{k=p+4
l=2
F=int32(*_i16(a,uint32(l2+d+l)))
G=int32(*_i16(a,uint32(l3+d+l)))
*_i32(a,uint32(k))=F-G
r=q-1
e=d+l
if o<<1!=e{p=k
d=e
q=r
continue
}
break
break
}
s=l2+e
t=l3+e
u=k
v=r
}else{s=l2
t=l3
u=l4
v=c
}
if uint32(l5-2)<3{}else{f=0
b=u+16
w=v
for{g=s+f
x=2
H=int32(*_i16(a,uint32(g+x)))
h=t+f
I=int32(*_i16(a,uint32(h+x)))
*_i32(a,uint32(b-12))=H-I
i=8
j=4
J=int32(*_i16(a,uint32(g+j)))
K=int32(*_i16(a,uint32(h+j)))
*_i32(a,uint32(b-i))=J-K
y=6
L=int32(*_i16(a,uint32(g+y)))
N=int32(*_i16(a,uint32(h+y)))
*_i32(a,uint32(b-j))=L-N
O=int32(*_i16(a,uint32(g+i)))
P=int32(*_i16(a,uint32(h+i)))
*_i32(a,uint32(b))=O-P
z=w-j
if z!=0{f=f+i
b=b+16
w=z
continue
}
break
break
}
}
}
Q= *_i32(a,uint32(l0)+200)
if Q==0{}else{A=E+l1<<2
n=A+52
R= *_i32(a,uint32(n))
B=R-1
*_i32(a,uint32(n))=B
if B!=0{}else{S= *_i32(a,uint32(l0)+200)
T= *_i32(a,uint32(l0)+264)
U=base.I32_div_u_s(S,T)
*_i32(a,uint32(n))=U
*_i32(a,uint32(A+12))=19174
}
}
return
}
func Fn30324(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var C,D,E,c,o,p,d,q,k,l,F,G,r,e,s,t int32
var u,v,f,b,w,g,x,H,h,I,i,j,J,K,y,L int32
var N,O,P,z,Q,A,n,R,B,S,T,U int32
C=int32(*_u16(a,uint32(l2)))
D=int32(*_u16(a,uint32(l3)))
*_i32(a,uint32(l4))=C-D
E= *_i32(a,uint32(l0)+360)
c=l5-1
if c==0{}else{o=c&3
if o!=0{p=l4
d=0
q=c
for{k=p+4
l=2
F=int32(*_u16(a,uint32(l2+d+l)))
G=int32(*_u16(a,uint32(l3+d+l)))
*_i32(a,uint32(k))=F-G
r=q-1
e=d+l
if o<<1!=e{p=k
d=e
q=r
continue
}
break
break
}
s=l2+e
t=l3+e
u=k
v=r
}else{s=l2
t=l3
u=l4
v=c
}
if uint32(l5-2)<3{}else{f=0
b=u+16
w=v
for{g=s+f
x=2
H=int32(*_u16(a,uint32(g+x)))
h=t+f
I=int32(*_u16(a,uint32(h+x)))
*_i32(a,uint32(b-12))=H-I
i=8
j=4
J=int32(*_u16(a,uint32(g+j)))
K=int32(*_u16(a,uint32(h+j)))
*_i32(a,uint32(b-i))=J-K
y=6
L=int32(*_u16(a,uint32(g+y)))
N=int32(*_u16(a,uint32(h+y)))
*_i32(a,uint32(b-j))=L-N
O=int32(*_u16(a,uint32(g+i)))
P=int32(*_u16(a,uint32(h+i)))
*_i32(a,uint32(b))=O-P
z=w-j
if z!=0{f=f+i
b=b+16
w=z
continue
}
break
break
}
}
}
Q= *_i32(a,uint32(l0)+200)
if Q==0{}else{A=E+l1<<2
n=A+52
R= *_i32(a,uint32(n))
B=R-1
*_i32(a,uint32(n))=B
if B!=0{}else{S= *_i32(a,uint32(l0)+200)
T= *_i32(a,uint32(l0)+264)
U=base.I32_div_u_s(S,T)
*_i32(a,uint32(n))=U
*_i32(a,uint32(A+12))=19185
}
}
return
}
func Fn30366(m*base.Module,l0 int32){a:=m.M
var H,b,l,I,d,n,o,p,q,r,s,e,t,J,K,f int32
var u,L,v,w,x,N,y,O,P,Q,g,z,R,h,i,j int32
var A,S,T,k,B,U,C,D,E,V,F,W,X,Y,c,Z int32
var G int64
H=m.G0
b=H-16
m.G0=b
l= *_i32(a,uint32(l0)+364)
Fn30369(m,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
G=0
*_i64(a,uint32(b))=G
*_i64(a,uint32(b)+8)=G
d= *_i32(a,uint32(l0)+244)
if d<=0{goto b
}
n= *_i32(a,uint32(l0)+316)
if n!=0{goto d
}
o=88
e:p=l0+o
q=l+108
r=l0+248
if n!=0{goto f
}
R= *_i32(a,uint32(l0)+324)
if R!=0{goto b
}
h=d
i=r
j=1
A=0
g:if A!=0{c=h
goto c
}
S= *_i32(a,uint32(i))
T= *_i32(a,uint32(S)+20)
k=T<<2
B=b+k
U= *_i32(a,uint32(B))
if U!=0{c=h
goto c
}
C=k+p
D= *_i32(a,uint32(C))
if D==0{goto h
}
F=D
i:W= *_i32(a,uint32(k+q))
Fn30280(m,l0,F,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(B))=1
Y= *_i32(a,uint32(l0)+244)
c=Y
c:if c<=j{goto b
}
Z= *_i32(a,uint32(l0)+324)
h=c
i=i+4
j=j+1
A=Z
goto g
a:return
b:m.G0=b+16
return
d:o=104
goto e
f:s=d
e=r
t=0
j:J= *_i32(a,uint32(e))
K= *_i32(a,uint32(J)+24)
f=K<<2
u=b+f
L= *_i32(a,uint32(u))
if L==0{goto k
}
g=s
l:z=t+1
if z<g{s=g
e=e+4
t=z
goto j
}
goto b
k:v=f+p
w= *_i32(a,uint32(v))
if w==0{goto m
}
y=w
n:O= *_i32(a,uint32(f+q))
Fn30280(m,l0,y,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(u))=1
Q= *_i32(a,uint32(l0)+244)
g=Q
goto l
m:x=Fn30354(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(v))=x
y=x
goto n
h:E=Fn30354(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(C))=E
F=E
goto i
}
func Fn30425(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var q,f,d,w,x,y,z,g,h,i,e,A,B,C,D,E int32
var F,G,H,I,j,b,k,l,n,r,J,K,o,L,p,s int32
var N,O,c,P,t,Q,R,S,T,U,u,v int32
if l4<=0{}else{q= *_i32(a,uint32(l0)+112)
if q==0{}else{f= *_i32(a,uint32(l0)+324)
d= *_i32(a,uint32(l0)+456)
w= *_i32(a,uint32(d)+32)
x= *_i32(a,uint32(d)+28)
y= *_i32(a,uint32(d)+24)
z= *_i32(a,uint32(d)+20)
g=l2
h=l3
i=l4
for{e=g<<2
A= *_i32(a,uint32(l1)+12)
B= *_i32(a,uint32(e+A))
C= *_i32(a,uint32(l1)+8)
D= *_i32(a,uint32(C+e))
E= *_i32(a,uint32(l1)+4)
F= *_i32(a,uint32(E+e))
G= *_i32(a,uint32(l1))
H= *_i32(a,uint32(G+e))
I= *_i32(a,uint32(h))
j=B
b=I
k=D
l=F
n=H
r=q
for{J=int32(*_u8(a,uint32(l)))
K=int32(*_u8(a,uint32(n)))
o=K^255
L=int32(*_u8(a,uint32(k)))
p=2
s=L<<(uint(p)%32)
N= *_i32(a,uint32(z+s))
O=int32(*_u8(a,uint32(f+(o-N))))
*_u8(a,uint32(b))=uint8(O)
c=1
P= *_i32(a,uint32(x+s))
t=J<<(uint(p)%32)
Q= *_i32(a,uint32(w+t))
R=int32(*_u8(a,uint32(f+(o-(P+Q)>>16))))
*_u8(a,uint32(b+c))=uint8(R)
S= *_i32(a,uint32(t+y))
T=int32(*_u8(a,uint32(f+(o-S))))
*_u8(a,uint32(b+p))=uint8(T)
U=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(b+3))=uint8(U)
u=r-c
if u!=0{j=j+c
b=b+4
k=k+c
l=l+c
n=n+c
r=u
continue
}
break
break
}
v=1
if 2<=i{g=g+v
h=h+4
i=i-v
continue
}
break
break
}
}
}
return
}
func Fn30428(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,h,i,j,k,z,n,A,o,B,p,q,r,c,b,s int32
var C,f,t,D,u,E,v,w,F,G,H,x,l,g,d,I int32
var J,K,L,y int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
h=l2
i=l3
j=l4
b:k=h<<2
z= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(k+z))
A= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(A+k))
B= *_i32(a,uint32(l1))
p= *_i32(a,uint32(B+k))
q= *_i32(a,uint32(i))
r=0
if e!=1{goto c
}
g=r
d=q
d:I=int32(*_u8(a,uint32(g+p)))
*_u8(a,uint32(d))=uint8(I)
J=int32(*_u8(a,uint32(g+o)))
*_u8(a,uint32(d)+1)=uint8(J)
K=int32(*_u8(a,uint32(g+n)))
L=255
*_u8(a,uint32(d)+3)=uint8(L)
*_u8(a,uint32(d)+2)=uint8(K)
e:y=1
if 2<=j{h=h+y
i=i+4
j=j-y
goto b
}
a:return
c:c=r
b=q
f:s=c+p
C=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(b))=uint8(C)
f=1
t=c+o
D=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(b+f))=uint8(D)
u=c+n
E=int32(*_u8(a,uint32(u)))
v=255
*_u8(a,uint32(b+3))=uint8(v)
w=2
*_u8(a,uint32(b+w))=uint8(E)
F=int32(*_u8(a,uint32(s+f)))
*_u8(a,uint32(b+4))=uint8(F)
G=int32(*_u8(a,uint32(t+f)))
*_u8(a,uint32(b+5))=uint8(G)
H=int32(*_u8(a,uint32(u+f)))
*_u8(a,uint32(b+7))=uint8(v)
*_u8(a,uint32(b+6))=uint8(H)
x=b+8
l=c+w
if e&-2!=l{c=l
b=x
goto f
}
if e&1==0{goto e
}
g=l
d=x
goto d
}
func Fn30430(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,h,i,j,k,z,n,A,o,B,p,q,r,c,b,s int32
var t,C,f,u,D,v,E,w,F,G,H,x,l,g,d,I int32
var J,K,L,y int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
h=l2
i=l3
j=l4
b:k=h<<2
z= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(k+z))
A= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(A+k))
B= *_i32(a,uint32(l1))
p= *_i32(a,uint32(B+k))
q= *_i32(a,uint32(i))
r=0
if e!=1{goto c
}
g=r
d=q
d:I=int32(*_u8(a,uint32(g+p)))
*_u8(a,uint32(d)+2)=uint8(I)
J=int32(*_u8(a,uint32(g+o)))
*_u8(a,uint32(d)+1)=uint8(J)
K=int32(*_u8(a,uint32(g+n)))
L=255
*_u8(a,uint32(d)+3)=uint8(L)
*_u8(a,uint32(d))=uint8(K)
e:y=1
if 2<=j{h=h+y
i=i+4
j=j-y
goto b
}
a:return
c:c=r
b=q
f:s=2
t=c+p
C=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(b+s))=uint8(C)
f=1
u=c+o
D=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(b+f))=uint8(D)
v=c+n
E=int32(*_u8(a,uint32(v)))
w=255
*_u8(a,uint32(b+3))=uint8(w)
*_u8(a,uint32(b))=uint8(E)
F=int32(*_u8(a,uint32(t+f)))
*_u8(a,uint32(b+6))=uint8(F)
G=int32(*_u8(a,uint32(u+f)))
*_u8(a,uint32(b+5))=uint8(G)
H=int32(*_u8(a,uint32(v+f)))
*_u8(a,uint32(b+7))=uint8(w)
*_u8(a,uint32(b+4))=uint8(H)
x=b+8
l=c+s
if e&-2!=l{c=l
b=x
goto f
}
if e&1==0{goto e
}
g=l
d=x
goto d
}
func Fn30431(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,h,i,j,k,z,n,A,o,B,p,q,r,c,b,s int32
var C,t,u,D,v,E,w,f,F,G,H,x,l,g,d,I int32
var J,K,L,y int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
h=l2
i=l3
j=l4
b:k=h<<2
z= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(k+z))
A= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(A+k))
B= *_i32(a,uint32(l1))
p= *_i32(a,uint32(B+k))
q= *_i32(a,uint32(i))
r=0
if e!=1{goto c
}
g=r
d=q
d:I=int32(*_u8(a,uint32(g+p)))
*_u8(a,uint32(d)+3)=uint8(I)
J=int32(*_u8(a,uint32(g+o)))
*_u8(a,uint32(d)+2)=uint8(J)
K=int32(*_u8(a,uint32(g+n)))
L=255
*_u8(a,uint32(d))=uint8(L)
*_u8(a,uint32(d)+1)=uint8(K)
e:y=1
if 2<=j{h=h+y
i=i+4
j=j-y
goto b
}
a:return
c:c=r
b=q
f:s=c+p
C=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(b+3))=uint8(C)
t=2
u=c+o
D=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(b+t))=uint8(D)
v=c+n
E=int32(*_u8(a,uint32(v)))
w=255
*_u8(a,uint32(b))=uint8(w)
f=1
*_u8(a,uint32(b+f))=uint8(E)
F=int32(*_u8(a,uint32(s+f)))
*_u8(a,uint32(b+7))=uint8(F)
G=int32(*_u8(a,uint32(u+f)))
*_u8(a,uint32(b+6))=uint8(G)
H=int32(*_u8(a,uint32(v+f)))
*_u8(a,uint32(b+4))=uint8(w)
*_u8(a,uint32(b+5))=uint8(H)
x=b+8
l=c+t
if e&-2!=l{c=l
b=x
goto f
}
if e&1==0{goto e
}
g=l
d=x
goto d
}
func Fn30432(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,h,i,j,k,z,n,A,o,B,p,q,r,c,b,f int32
var s,C,t,u,D,v,E,w,F,G,H,x,l,g,d,I int32
var J,K,L,y int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
h=l2
i=l3
j=l4
b:k=h<<2
z= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(k+z))
A= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(A+k))
B= *_i32(a,uint32(l1))
p= *_i32(a,uint32(B+k))
q= *_i32(a,uint32(i))
r=0
if e!=1{goto c
}
g=r
d=q
d:I=int32(*_u8(a,uint32(g+p)))
*_u8(a,uint32(d)+1)=uint8(I)
J=int32(*_u8(a,uint32(g+o)))
*_u8(a,uint32(d)+2)=uint8(J)
K=int32(*_u8(a,uint32(g+n)))
L=255
*_u8(a,uint32(d))=uint8(L)
*_u8(a,uint32(d)+3)=uint8(K)
e:y=1
if 2<=j{h=h+y
i=i+4
j=j-y
goto b
}
a:return
c:c=r
b=q
f:f=1
s=c+p
C=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(b+f))=uint8(C)
t=2
u=c+o
D=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(b+t))=uint8(D)
v=c+n
E=int32(*_u8(a,uint32(v)))
w=255
*_u8(a,uint32(b))=uint8(w)
*_u8(a,uint32(b+3))=uint8(E)
F=int32(*_u8(a,uint32(s+f)))
*_u8(a,uint32(b+5))=uint8(F)
G=int32(*_u8(a,uint32(u+f)))
*_u8(a,uint32(b+6))=uint8(G)
H=int32(*_u8(a,uint32(v+f)))
*_u8(a,uint32(b+4))=uint8(w)
*_u8(a,uint32(b+7))=uint8(H)
x=b+8
l=c+t
if e&-2!=l{c=l
b=x
goto f
}
if e&1==0{goto e
}
g=l
d=x
goto d
}
func Fn30463(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,f,e,v,w,x,y,z,A,B,g,h,i,j,C,D int32
var E,F,k,l,b,n,q,G,H,d,o,I,c,r,J,K int32
var L,s,N,O,P,Q,R,t,u int32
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
b=F
n=E
q=p
for{G=int32(*_i16(a,uint32(l)))
H=int32(*_i16(a,uint32(n)))
d=1
o=H<<(uint(d)%32)
I=int32(*_i16(a,uint32(k)))
c=2
r=I<<(uint(c)%32)
J= *_i32(a,uint32(y+r))
K=int32(*_u16(a,uint32(o+(f+J<<(uint(d)%32)))))
*_u16(a,uint32(b))=uint16(K)
L= *_i32(a,uint32(w+r))
s=G<<(uint(c)%32)
N= *_i32(a,uint32(v+s))
O=int32(*_u16(a,uint32(f+(L+N)>>16<<(uint(d)%32)+o)))
*_u16(a,uint32(b+c))=uint16(O)
P= *_i32(a,uint32(s+x))
Q=int32(*_u16(a,uint32(f+P<<(uint(d)%32)+o)))
*_u16(a,uint32(b+4))=uint16(Q)
R=4095
*_u16(a,uint32(b+6))=uint16(R)
t=q-d
if t!=0{k=k+c
l=l+c
b=b+8
n=n+c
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
func Fn30465(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,f,e,v,w,x,y,z,A,B,g,h,i,j,C,D int32
var E,F,k,l,b,n,q,G,H,d,o,I,c,r,J,K int32
var L,s,N,O,P,Q,R,t,u int32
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
b=F
n=E
q=p
for{G=int32(*_i16(a,uint32(l)))
H=int32(*_i16(a,uint32(n)))
d=1
o=H<<(uint(d)%32)
I=int32(*_i16(a,uint32(k)))
c=2
r=I<<(uint(c)%32)
J= *_i32(a,uint32(y+r))
K=int32(*_u16(a,uint32(o+(f+J<<(uint(d)%32)))))
*_u16(a,uint32(b+4))=uint16(K)
L= *_i32(a,uint32(w+r))
s=G<<(uint(c)%32)
N= *_i32(a,uint32(v+s))
O=int32(*_u16(a,uint32(f+(L+N)>>16<<(uint(d)%32)+o)))
*_u16(a,uint32(b+c))=uint16(O)
P= *_i32(a,uint32(s+x))
Q=int32(*_u16(a,uint32(f+P<<(uint(d)%32)+o)))
*_u16(a,uint32(b))=uint16(Q)
R=4095
*_u16(a,uint32(b+6))=uint16(R)
t=q-d
if t!=0{k=k+c
l=l+c
b=b+8
n=n+c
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
func Fn30466(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,f,e,v,w,x,y,z,A,B,g,h,i,j,C,D int32
var E,F,k,l,b,n,q,G,H,d,o,I,c,r,J,K int32
var L,s,N,O,P,Q,R,t,u int32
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
b=F
n=E
q=p
for{G=int32(*_i16(a,uint32(l)))
H=int32(*_i16(a,uint32(n)))
d=1
o=H<<(uint(d)%32)
I=int32(*_i16(a,uint32(k)))
c=2
r=I<<(uint(c)%32)
J= *_i32(a,uint32(y+r))
K=int32(*_u16(a,uint32(o+(f+J<<(uint(d)%32)))))
*_u16(a,uint32(b+6))=uint16(K)
L= *_i32(a,uint32(w+r))
s=G<<(uint(c)%32)
N= *_i32(a,uint32(v+s))
O=int32(*_u16(a,uint32(f+(L+N)>>16<<(uint(d)%32)+o)))
*_u16(a,uint32(b+4))=uint16(O)
P= *_i32(a,uint32(s+x))
Q=int32(*_u16(a,uint32(f+P<<(uint(d)%32)+o)))
*_u16(a,uint32(b+c))=uint16(Q)
R=4095
*_u16(a,uint32(b))=uint16(R)
t=q-d
if t!=0{k=k+c
l=l+c
b=b+8
n=n+c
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
func Fn30467(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,f,e,v,w,x,y,z,A,B,g,h,i,j,C,D int32
var E,F,k,l,b,n,q,G,c,H,d,o,I,r,J,K int32
var L,s,N,O,P,Q,R,t,u int32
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
b=F
n=E
q=p
for{G=int32(*_i16(a,uint32(l)))
c=2
H=int32(*_i16(a,uint32(n)))
d=1
o=H<<(uint(d)%32)
I=int32(*_i16(a,uint32(k)))
r=I<<(uint(c)%32)
J= *_i32(a,uint32(y+r))
K=int32(*_u16(a,uint32(o+(f+J<<(uint(d)%32)))))
*_u16(a,uint32(b+c))=uint16(K)
L= *_i32(a,uint32(w+r))
s=G<<(uint(c)%32)
N= *_i32(a,uint32(v+s))
O=int32(*_u16(a,uint32(f+(L+N)>>16<<(uint(d)%32)+o)))
*_u16(a,uint32(b+4))=uint16(O)
P= *_i32(a,uint32(s+x))
Q=int32(*_u16(a,uint32(f+P<<(uint(d)%32)+o)))
*_u16(a,uint32(b+6))=uint16(Q)
R=4095
*_u16(a,uint32(b))=uint16(R)
t=q-d
if t!=0{k=k+c
l=l+c
b=b+8
n=n+c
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
func Fn31920(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,s,t,u,v int64
var w,d,x,y,z,b,A,B,C,c,D,E,F,e,f,G int32
var H,g,I,J,h,K,L,i,N,O,j,P,Q,R,k,S int32
var T,l,U,V,n,W,X,o,Y,Z int32
_,_,_,_,_,_,_,_,_,_=x,G,I,K,N,P,S,U,W,Y
p= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=p
w=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(l0)+8)=uint8(w)
d=12
x=Fn31828(m,l0+d,l1+d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
z= *_i32(a,uint32(l1)+32)
if z!=0{goto c
}
d:e=36
base.MemoryCopy(m,l0+e,l1+e,int32(72))
f=108
G=Fn35514(m,l0+f,l1+f)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=172
I=Fn35514(m,l0+g,l1+g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=236
K=Fn35514(m,l0+h,l1+h)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=300
N=Fn35514(m,l0+i,l1+i)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
q= *_i64(a,uint32(l1)+364)
*_i64(a,uint32(l0)+364)=q
j=372
P=Fn35514(m,l0+j,l1+j)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l1)+452)
*_i32(a,uint32(l0)+452)=R
r= *_i64(a,uint32(l1)+444)
*_i64(a,uint32(l0)+444)=r
s= *_i64(a,uint32(l1)+436)
*_i64(a,uint32(l0)+436)=s
k=456
S=Fn35514(m,l0+k,l1+k)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
l=520
U=Fn35514(m,l0+l,l1+l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
n=584
W=Fn35514(m,l0+n,l1+n)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
o=648
Y=Fn35514(m,l0+o,l1+o)
a=m.M
Z=m.ExcPending
if Z==0{t= *_i64(a,uint32(l1)+725)
*_i64(a,uint32(l0)+725)=t
u= *_i64(a,uint32(l1)+720)
*_i64(a,uint32(l0)+720)=u
v= *_i64(a,uint32(l1)+712)
*_i64(a,uint32(l0)+712)=v
return l0
}
a:return 0
c:b=Fn34278(m,20)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+32)
if c!=0{goto g
}
b: *_i32(a,uint32(l0)+32)=b
goto d
e:B= *_i32(a,uint32(l1)+32)
Fn31898(m,b,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto f
g:D= *_i32(a,uint32(c))
E= *_i32(a,uint32(D)+4)
m.T0[E].(func(*base.Module,int32))(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
goto b
}
func Fn31926(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,b,v,l,w,x,y,z,A,i,c,j,h,B,n,C int32
var D,E,F,o,G,H,I,d,e,p,f,J,q,K,L,N int32
var O,P int32
var r,g int64
var s,k,t float64
_,_,_=A,L,O
u=m.G0
b=u-384
m.G0=b
v= *_i32(a,uint32(l4))
if 0<v{goto d
}
l= *_i32(a,uint32(l0)+112)
if l==0{goto f
}
x= *_i32(a,uint32(l3)+4)
if x!= -1{goto a
}
if base.F64_ne(l1,l1)!=0{goto a
}
y=int32(*_u8(a,uint32(l)+uint32(_consts[183])))
if y&1==0{goto a
}
r=base.I64_reinterpret_f64(l1)
if 9218868437227405312<uint64(r&9223372036854775807){k=math.Float64frombits(uint64(0x7ff8000000000000))
goto e
}
s=math.Float64frombits(uint64(0x7ff0000000000000))
if base.F64_eq(base.F64_abs(l1),s)!=0{k=s
goto e
}
if r<0{goto g
}
k=base.F64_floor(l1)
e:t=k
h:if base.F64_gt(l1,float64(2.147483647e+09))!=0{goto a
}
if base.F64_le(l1,float64(-2.147483648e+09))!=0{goto a
}
if base.F64_ne(l1,t)!=0{goto a
}
Fn31925(m,l0,base.I32_trunc_sat_f64_s(l1),base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l1))>>63)),l2)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
d:m.G0=b+384
return l2
f: *_i32(a,uint32(l4))=7
Fn35503(m,l2)
a=m.M
w=m.ExcPending
if w==0{goto d
}
b:return 0
a: *_i32(a,uint32(b))=25842336
A=Fn32068(m,b+4)
a=m.M
i=0
*_i32(a,uint32(b)+280)=i
*_u8(a,uint32(b)+148)=uint8(i)
*_i32(a,uint32(b)+144)=8
*_i32(a,uint32(b)+140)=b+152
*_u8(a,uint32(b)+136)=uint8(i)
*_i32(a,uint32(b))=25858020
c=b+288
g=0
*_i64(a,uint32(c)+8)=g
j=0
*_u8(a,uint32(c)+4)=uint8(j)
*_u16(a,uint32(c)+16)=uint16(j)
*_i64(a,uint32(c)+24)=g
*_i64(a,uint32(c)+32)=g
*_i64(a,uint32(c)+40)=g
*_i64(a,uint32(c)+48)=g
*_u16(a,uint32(c)+56)=uint16(j)
*_i32(a,uint32(c))=25855028
h=b+352
B=17
*_u8(a,uint32(h)+10)=uint8(B)
n=0
*_u16(a,uint32(h)+8)=uint16(n)
*_i32(a,uint32(h)+4)=n
*_i32(a,uint32(h))=25849780
*_i32(a,uint32(b)+364)=9844351
Fn32429(m,c,l1)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *_i32(a,uint32(l0)+112)
Fn32450(m,D+752,b,l4)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
F= *_i32(a,uint32(l4))
if 0<F{goto c
}
o=int32(*_i16(a,uint32(l2)+4))
G= *_i32(a,uint32(l2)+8)
*_i64(a,uint32(l3)+8)=0
H=Fn32094(m,b,l3,l4)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if o<0{goto i
}
d=o>>5
j:if d==0{goto c
}
if H==0{goto c
}
e=b+368
p=0
*_u16(a,uint32(e)+12)=uint16(p)
*_i32(a,uint32(e)+8)=l3
*_i32(a,uint32(e))=25842484
*_i32(a,uint32(e)+4)=p
if d==0{goto c
}
f= *_i32(a,uint32(e)+8)
J= *_i32(a,uint32(f)+4)
if J== -1{goto c
}
q= *_i32(a,uint32(f)+8)
if q== -1{goto c
}
*_i32(a,uint32(f)+8)=d+q
K= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=K+d
c: *_i32(a,uint32(b)+372)=l2
*_i32(a,uint32(b)+368)=26254056
L=Fn32091(m,b,b+368,l4)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
O=Fn32623(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
goto d
g:t=base.F64_ceil(l1)
goto h
i:d=G
goto j
}
func Fn32380(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var H,d,e,t,b,I,u,J,i,K,aI,L,v,w,c,N int32
var j,O,aJ,P,aK,k,aL,aM,Q,R,S,aN,T,U,f,x int32
var y,l,V,W,g,n,X,Y,Z,aa,aO,aP,ab,ac,aQ,aR int32
var ad,z,ae,af,A,ag,ah,ai,aj,ak,al,aS,aT,am,an,B int32
var o,aU,ao,C,p,aV,ap,aq,aW,ar,aX,aY,as,D,at,q int32
var au,E,av,aZ,aw,ax,ay,az,aA,aB,F,h,G,r,aC,a0 int32
var aD,aE,s,a1,aF,aG,a2 int32
var a3,aH int64
if l2<=2{goto f
}
aX=int32(*_i16(a,uint32(l1)+2))
aY=int32(*_i16(a,uint32(l0)+2))
as=aX-aY
D=int32(*_i16(a,uint32(l1)))
if D<=0{goto g
}
at=4
q=l0+as<<2+at
au=0
E=l1+at
av=D
h:aZ= *_i32(a,uint32(q))
a3=int64(*_u32(a,uint32(E)))
aH=base.I64_extend_i32_u(au)+a3*base.I64_extend_i32_u(l2)
aw=268435455
ax=aZ-base.I32_wrap_i64(aH)&aw
*_i32(a,uint32(q))=ax&aw
ay=base.I32_wrap_i64(int64(uint64(aH)>>28))+int32(uint32(ax)>>31)
az=4
aA=av-1
if aA!=0{q=q+az
au=ay
E=E+az
av=aA
goto h
}
aB=ay
i:F=as+D
h=int32(*_i16(a,uint32(l0)))
if F<h{goto j
}
k:if 0<h{goto l
}
if h!=0{goto a
}
b:a2=0
*_u16(a,uint32(l0)+2)=uint16(a2)
a:return
f:if l2<=0{goto a
}
H=l2
m:d=int32(*_i16(a,uint32(l0)+2))
e=int32(*_i16(a,uint32(l1)+2))
if e<d{goto n
}
T=e
U=d
o:f=int32(*_i16(a,uint32(l1)))
if f<=0{goto c
}
x=base.I32_extend16_s(U)
y=base.I32_extend16_s(T)
l=0
if f!=1{goto p
}
ag=l
ah=l
q:ai=2
aj=ah<<(uint(ai)%32)
ak=4
al=aj+(l0+(y-x)<<(uint(ai)%32)+ak)
aS= *_i32(a,uint32(al))
aT= *_i32(a,uint32(l1+ak+aj))
am=aS-(ag+aT)
*_i32(a,uint32(al))=am&268435455
an=am
r:if 0<=an{goto c
}
B=2
o=y<<(uint(B)%32)+f<<(uint(B)%32)-x<<(uint(B)%32)+l0+4
s:aU= *_i32(a,uint32(o))
ao=aU-1
*_i32(a,uint32(o))=ao&268435455
if ao<0{o=o+4
goto s
}
c:C=int32(*_i16(a,uint32(l0)))
if 0<C{goto t
}
if C!=0{goto d
}
u:aW=0
*_u16(a,uint32(l0)+2)=uint16(aW)
d:ar=H-1
if ar!=0{H=ar
goto m
}
goto a
v:base.Wasm_trap_unreachable()
for{}
n:t=d-e
b=int32(*_i16(a,uint32(l0)))
I=t+b
if 128<I{goto v
}
if b<=0{goto e
}
if b&3==0{goto w
}
u=2
J=b&3
i=l0+b<<(uint(u)%32)
K=J
x:aI= *_i32(a,uint32(i))
*_i32(a,uint32(i+(d<<(uint(u)%32)-e<<(uint(u)%32))))=aI
L=K-1
if L!=0{i=i-4
K=L
goto x
}
v=b-J
y:if uint32(b)<4{goto e
}
w=2
c=v<<(uint(w)%32)+l0-12
N=v+4
z:j=c+(d<<(uint(w)%32)-e<<(uint(w)%32))
O=12
aJ= *_i32(a,uint32(c+O))
*_i32(a,uint32(j+O))=aJ
P=8
aK= *_i32(a,uint32(c+P))
*_i32(a,uint32(j+P))=aK
k=4
aL= *_i32(a,uint32(c+k))
*_i32(a,uint32(j+k))=aL
aM= *_i32(a,uint32(c))
*_i32(a,uint32(j))=aM
Q=N-k
if k<Q{c=c-16
N=Q
goto z
}
e:R=t<<2
if R!=0{goto A
}
B:S=d-t
*_u16(a,uint32(l0)+2)=uint16(S)
*_u16(a,uint32(l0))=uint16(I)
aN=int32(*_u16(a,uint32(l1)+2))
T=aN
U=S
goto o
w:v=b
goto y
A:base.MemoryFill(m,l0+4,int32(0),R)
goto B
p:V=2
W=8
g=y<<(uint(V)%32)-x<<(uint(V)%32)+l0+W
n=l1+W
X=l
Y=l
C:Z=4
aa=g-Z
aO= *_i32(a,uint32(aa))
aP= *_i32(a,uint32(n-Z))
ab=aO-(X+aP)
ac=268435455
*_i32(a,uint32(aa))=ab&ac
aQ= *_i32(a,uint32(g))
aR= *_i32(a,uint32(n))
ad=31
z=aQ-(aR+int32(uint32(ab)>>(uint(ad)%32)))
*_i32(a,uint32(g))=z&ac
ae=int32(uint32(z)>>(uint(ad)%32))
af=8
A=Y+2
if f&32766!=A{g=g+af
n=n+af
X=ae
Y=A
goto C
}
if f&1==0{an=z
goto r
}
ag=ae
ah=A
goto q
t:p=C
D:aV= *_i32(a,uint32(l0+p&65535<<2))
if aV!=0{goto d
}
ap=1
aq=p-ap
*_u16(a,uint32(l0))=uint16(aq)
if ap<base.I32_extend16_s(p){p=aq
goto D
}
goto u
g:aB=0
goto i
j:G=aB
r=F<<2+l0+4
aC=F
E:if G==0{goto a
}
a0= *_i32(a,uint32(r))
aD=a0-G
*_i32(a,uint32(r))=aD&268435455
aE=aC+1
if aE<h{G=int32(uint32(aD)>>31)
r=r+4
aC=aE
goto E
}
goto k
l:s=h
F:a1= *_i32(a,uint32(l0+s&65535<<2))
if a1!=0{goto a
}
aF=1
aG=s-aF
*_u16(a,uint32(l0))=uint16(aG)
if aF<base.I32_extend16_s(s){s=aG
goto F
}
goto b
goto b
}
func Fn32467(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,u,e,g,h,c,v,i,j,w,k,x,l,d int32
var n,y,z,A,o,p,f,q,r,B int32
s=m.G0
b=s-48
m.G0=b
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=u
*_i32(a,uint32(l1))=t
e= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=e
g= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=g
h=int32(*_u8(a,uint32(l0)+12))
*_u8(a,uint32(b)+12)=uint8(h)
c=l0+16
if c!=e{goto e
}
i=b+16
*_i32(a,uint32(b)+4)=i
j=g<<2
if j!=0{goto f
}
g:if h&255==0{goto b
}
Fn34280(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:k= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=k
x=int32(*_u8(a,uint32(l1)+12))
*_u8(a,uint32(l0)+12)=uint8(x)
l= *_i32(a,uint32(l1)+4)
d=l1+16
if l!=d{goto h
}
*_i32(a,uint32(l0)+4)=c
n=k<<2
if n!=0{goto i
}
j:y=int32(*_u8(a,uint32(l1)+12))
if y==0{goto c
}
z= *_i32(a,uint32(l1)+4)
Fn34280(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c:o= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=o
p=int32(*_u8(a,uint32(b)+12))
*_u8(a,uint32(l1)+12)=uint8(p)
f= *_i32(a,uint32(b)+4)
q=b+16
if f!=q{goto k
}
*_i32(a,uint32(l1)+4)=d
r=o<<2
if r!=0{goto l
}
m:if p&255==0{goto d
}
Fn34280(m,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d:m.G0=b+48
return
e:v=0
*_u8(a,uint32(l0)+12)=uint8(v)
*_i32(a,uint32(l0)+8)=8
*_i32(a,uint32(l0)+4)=c
goto b
f:base.MemoryCopy(m,i,c,j)
goto g
a:return
h: *_i32(a,uint32(l0)+4)=l
goto c
i:base.MemoryCopy(m,c,d,n)
goto j
k: *_i32(a,uint32(l1)+4)=f
goto d
l:base.MemoryCopy(m,d,q,r)
goto m
}
func Fn32641(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var y,z,A,b,B,C,c,f,D,o,E,F,G,g,H,p int32
var I,d,J,K,q,L,e,h,N,r,O,P,Q,R,i,S int32
var s,T,t,U,V,W,X,Y,j,Z,aa,ab,ac,k,u,v int32
var w,x,l,ad,ae,n,af,ag int32
_,_=ab,af
y=m.G0
z=m.G4
if y-z<65536{goto j
}
A=m.G0
b=A+ -64
m.G0=b
B= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(l0)+252)
switch C{case 0,3:goto k
case 1,4:goto l
case 2:o=0
goto f
case 5,6:goto m
case 7,8:goto n
default:}
b:base.Wasm_trap_unreachable()
for{}
j:base.Wasm_trap_unreachable()
for{}
o:E=int32(*_u8(a,uint32(l0)+29))
F= *_i32(a,uint32(l0)+256)
G=int32(*_u8(a,uint32(l0)+28))
g=l0+264
Fn32683(m,B,1,o,E,F,G,0,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
p=l0+8
I=int32(*_u8(a,uint32(l0)+20))
d=Fn32356(m,g,l1,l2,p,I,l4)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0)+16)
q=0
L= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(l0)+252)
switch L{case 0,3:goto p
case 1,4:goto q
case 2:r=q
goto g
case 5,6:goto r
case 7,8:goto s
default:}
c:base.Wasm_trap_unreachable()
for{}
f:goto o
d:D=int32(*_u8(a,uint32(f+c)))
o=D
goto f
n:if 4<=uint32(c){goto b
}
f=25859088
goto d
m:if 4<=uint32(c){goto b
}
f=25859084
goto d
l:if 4<=uint32(c){goto b
}
f=25859080
goto d
k:if 4<=uint32(c){goto b
}
f=25859076
goto d
a:return 0
t:O=int32(*_u8(a,uint32(l0)+29))
P= *_i32(a,uint32(l0)+256)
Q=int32(*_u8(a,uint32(l0)+28))
Fn32683(m,K,q,r,O,P,Q,0,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
i=l3+d
S=int32(*_u8(a,uint32(l0)+20))
s=Fn32356(m,g,l1,i,p,S,l4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
t= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(t))
V= *_i32(a,uint32(U)+40)
W=m.T0[V].(func(*base.Module,int32)int32)(m,t)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto u
}
k=0
v:u= *_i32(a,uint32(l0)+32)
v=i+k
w=l2+d
x=v-w
l=0
if d<=l{n=l
goto h
}
if x<=0{n=l
goto h
}
ad=Fn32595(m,l1,w,0,u,l4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
n=ad
h:if s<=0{goto i
}
if x<=0{goto i
}
af=Fn32595(m,l1,n+v,1,u,l4)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
i:m.G0=b- -64
return s+d+k
g:goto t
e:N=int32(*_u8(a,uint32(h+e)))
r=N
goto g
s:if 4<=uint32(e){goto c
}
h=25859088
goto e
r:if 4<=uint32(e){goto c
}
h=25859084
goto e
q:if 4<=uint32(e){goto c
}
h=25859080
goto e
p:if 4<=uint32(e){goto c
}
h=25859076
goto e
u:Y=2
*_u16(a,uint32(b)+4)=uint16(Y)
*_i32(a,uint32(b))=26254004
j=0
Z=Fn32079(m,l1,l2+d,i,b,j,j,j,l4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn35521(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
k=Z
goto v
}
func Fn33042(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,v,b,w,h,x,y,i,j,k,z,A,e,B,p,C int32
var q,D,l,d,f,n,g,E,F,G,H,I,J,c,r,s int32
var t,u,K,L,N,O,P int32
_=O
o=0
v=m.G0
b=v-32
m.G0=b
w= *_i32(a,uint32(l1)+12)
h=w+int32(uint32(l2)>>12)&1048574
x=int32(*_u16(a,uint32(h)+2))
y=int32(*_u16(a,uint32(h)))
i=h+4
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+28)= -1
*_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+20)=i
*_i32(a,uint32(b)+16)=o
j=o
k=x|y<<16
c:z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z)+28)
e=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l0,l3)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if 0<=e{goto d
}
t=j
u=k
e:K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(K)+48)
m.T0[L].(func(*base.Module,int32,int32,int32))(m,l0,t,l3)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
O=Fn32234(m,b+16)
a=m.M
P=m.ExcPending
if P==0{m.G0=b+32
return u
}
b:return 0
d:p=b+16
if 65536<=e{goto f
}
q=e
g:D=Fn34939(m,p,q)
a=m.M
l=D
h:if l<2{c=k
goto a
}
d= *_i32(a,uint32(b)+24)
f=int32(*_i16(a,uint32(d)))
n=f&65535
if f<0{goto i
}
if uint32(f)<=16447{goto j
}
if uint32(f)<=32703{goto k
}
I=int32(*_u16(a,uint32(d)+4))
J=int32(*_u16(a,uint32(d)+2))
c=I|J<<16
a:r=1
s=j+r
if l&r!=0{j=s
k=c
goto c
}
t=s
u=c
goto e
f:C=Fn34939(m,p,(int32(uint32(e)>>10)+55232)&65535)
a=m.M
if C&1==0{l=0
goto h
}
q=e&1023|56320
goto g
i:g=n&32767
if uint32(g)<16384{c=g
goto a
}
if g==32767{F=int32(*_u16(a,uint32(d)+4))
G=int32(*_u16(a,uint32(d)+2))
c=F|G<<16
goto a
}
E=int32(*_u16(a,uint32(d)+2))
c=E|g<<16-1073741824
goto a
j:c=int32(uint32(n)>>6)-1
goto a
k:H=int32(*_u16(a,uint32(d)+2))
c=H|n<<10&33488896-16842752
goto a
}
func Fn33285(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var K,L,N,c,O,k,P,Q,l,R,S,T,U,u,V,W int32
var X,Y,b,Z,n,aa,f,v,w,ab,x,o,y,p,e,z int32
var A,ac,B,ad,d,C,D,E,g,ae,h,F,af,q,i,r int32
var G,H,I,j,ag,J,ah,s,ai,aj,ak,al,am,an,ao,t int32
var ap,aq,ar,as int32
_,_,_,_,_,_,_=P,ah,ai,al,an,ap,ar
K=m.G0
L=m.G4
if K-L<65536{goto f
}
N=m.G0
c=N-160
m.G0=c
O= *_i32(a,uint32(l3))
if 0<O{goto g
}
if l2<0{goto b
}
l= *_i32(a,uint32(l1)+192)
if l==0{goto b
}
R= *_i32(a,uint32(l))
S= *_i32(a,uint32(R)+20)
T=m.T0[S].(func(*base.Module,int32)int32)(m,l)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T<=l2{goto b
}
u= *_i32(a,uint32(l1)+192)
V= *_i32(a,uint32(u))
W= *_i32(a,uint32(V)+24)
X=m.T0[W].(func(*base.Module,int32,int32)int32)(m,u,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(c)+92)=X
b=c+96
Z=8
*_u16(a,uint32(b)+4)=uint16(Z)
*_i32(a,uint32(b))=26254004
n= *_i32(a,uint32(c+92))
if n==0{goto h
}
f=Fn35766(m,n)
a=m.M
v=int32(*_u16(a,uint32(b)+4))
if f<=1023{goto i
}
*_i32(a,uint32(b)+8)=f
w=v| -32
j: *_i32(a,uint32(b)+16)=n
*_u16(a,uint32(b)+4)=uint16(w)
*_i32(a,uint32(b)+12)=f+1
k:ab= *_i32(a,uint32(c)+92)
*_i32(a,uint32(c)+12)=ab
x= *_i32(a,uint32(b)+8)
o=int32(*_i16(a,uint32(b)+4))
y=o>>5
if o<0{goto l
}
p=y
m:e=p+1
z=0
if 64<=p{goto n
}
d=c+16
C=o
D=y
E=x
o:if C<0{goto p
}
g=D
q:ae=m.G0
h=ae-16
m.G0=h
if e<0{goto d
}
if e!=0{goto r
}
F=1
s:if F==0{goto d
}
af= *_i32(a,uint32(b)+8)
q=int32(*_i16(a,uint32(b)+4))
if q<0{goto t
}
i=q>>5
u:if z<i{goto v
}
r=i
w:G=i-r
if g<G{goto x
}
H=G
y:I=0
if I<=g{goto z
}
j=I
A:if j<=e{goto B
}
C: *_i32(a,uint32(h)+12)=0
ah=Fn35781(m,d,e,j,h+12)
a=m.M
d:m.G0=h+16
s=0
ai=Fn34401(m,l0,d,s,s,s)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if c+16!=d{goto D
}
e:al=Fn35521(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c:m.G0=c+160
return
f:base.Wasm_trap_unreachable()
for{}
g:k=0
P=Fn34401(m,l0,9844351,k,k,k)
a=m.M
Q=m.ExcPending
if Q==0{goto c
}
a:return
E: *_i32(a,uint32(l3))=7
t=0
ap=Fn34401(m,l0,9844351,t,t,t)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn35521(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto c
b: *_i32(a,uint32(l3))=1
an=Fn34399(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto c
h:aa=2
*_u16(a,uint32(b)+4)=uint16(aa)
goto k
i:w=v&31|f<<5
goto j
l:p=x
goto m
n:A=Fn34278(m,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if A==0{goto E
}
B=int32(*_i16(a,uint32(b)+4))
ad= *_i32(a,uint32(b)+8)
d=A
C=B
D=B>>5
E=ad
goto o
p:g=E
goto q
r:F=d
goto s
t:i=af
goto u
v:r=z
goto w
x:H=g
goto y
z:j=H
goto A
B:ag= *_i32(a,uint32(b)+16)
if q&2!=0{goto F
}
J=ag
G:Fn35272(m,r<<1+J,d,j)
a=m.M
goto C
F:J=c+102
goto G
D:Fn34280(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto e
goto e
}
func Fn33411(m*base.Module,l0 int32)int32{a:=m.M
var n,h,f,g,o,z,d,e,i,c,p,A,q,r,B,s int32
var j,C,t,u,v,w,k,l,x,D,y,b int32
n= -1
h= *_i32(a,uint32(l0)+28)
f= *_i32(a,uint32(l0)+32)
if h==f{b=n
goto a
}
g= *_i32(a,uint32(l0)+24)
o=g+h
if f<0{goto b
}
c:d=h+1
*_i32(a,uint32(l0)+28)=d
e=int32(*_i8(a,uint32(o)))
i=e&255
if 0<=e{goto d
}
c=65533
if d==f{b=c
goto a
}
if 4294967264<=uint32(e){goto e
}
if uint32(e)<4294967234{b=c
goto a
}
l=d
x=i&31
f:D=int32(*_u8(a,uint32(l+g)))
y=(D^ -128)&255
if 63<uint32(y){b=c
goto a
}
*_i32(a,uint32(l0)+28)=l+1
b=x<<6|y
a:return b
b:z=int32(*_u8(a,uint32(o)))
if z==0{b=n
goto a
}
goto c
d:return i
e:if uint32(e)<=4294967279{goto g
}
if 4294967284<uint32(e){b=c
goto a
}
r=int32(*_u8(a,uint32(d+g)))
B=int32(*_i8(a,uint32(int32(uint32(r)>>4))+uint32(_consts[184])))
s=i-240
if int32(uint32(B)>>(uint(s)%32))&1==0{b=c
goto a
}
j=h+2
*_i32(a,uint32(l0)+28)=j
if j==f{b=c
goto a
}
C=int32(*_u8(a,uint32(j+g)))
t=C^ -128
if 63<uint32(t&255){b=c
goto a
}
u=r&63|s<<6
v=j
w=t
h:k=v+1
*_i32(a,uint32(l0)+28)=k
if k==f{b=c
goto a
}
l=k
x=w&255|u<<6
goto f
g:p=i&15
A=int32(*_u8(a,uint32(p)+uint32(_consts[185])))
q=int32(*_u8(a,uint32(d+g)))
if int32(uint32(A)>>(uint(int32(uint32(q)>>5))%32))&1==0{b=c
goto a
}
u=p
v=d
w=q&63
goto h
}
func Fn33634(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,u,v,w,x,l,y,n,o,c,g,z,h,A,B,C int32
var i,f,D,E,F,p,G,q,H,j,I,J,d,K,r,L int32
var N,O,P,s,t,e,Q,R,S,b,T int32
k=0
u=m.G0
v=m.G4
if u-v<65536{goto f
}
w=m.G0
m.G0=w-32
x= *_i32(a,uint32(l3))
if 0<x{e=k
goto c
}
l= *_i32(a,uint32(l2))
if l==0{goto g
}
y=int32(*_u8(a,uint32(l2)+10))
if y==0{goto h
}
n= *_i32(a,uint32(l)+4)
if n<=0{e=1
goto c
}
o=n
i:c=k
j:g= *_i32(a,uint32(l2))
z=int32(*_u8(a,uint32(l2)+10))
if z!=0{goto k
}
f=g
l:if f==0{goto m
}
D= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(f))
if D&E==0{goto d
}
F= *_i32(a,uint32(l0)+8)
if F==0{goto n
}
o:d=Fn34278(m,12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if d==0{goto p
}
r=0
*_i32(a,uint32(d)+8)=r
*_i32(a,uint32(d)+4)=l1
*_i32(a,uint32(d))=f
L= *_i32(a,uint32(l0)+8)
Fn35879(m,L,d,l3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l3))
if 0<O{e=r
goto c
}
P= *_i32(a,uint32(l0)+12)
if l1<=P{goto d
}
*_i32(a,uint32(l0)+12)=l1
d:s=1
t=c+s
if o!=t{c=t
goto j
}
e=s
c:b=e
b:T=m.G0
m.G0=T+32
return b
f:base.Wasm_trap_unreachable()
for{}
q:Q= *_i32(a,uint32(j))
R= *_i32(a,uint32(Q)+4)
m.T0[R].(func(*base.Module,int32))(m,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b=0
goto b
g:b=1
goto b
h:o=1
goto i
k:h=0
if c<h{i=h
goto e
}
A= *_i32(a,uint32(g)+4)
if A<=c{i=h
goto e
}
B= *_i32(a,uint32(g)+12)
C= *_i32(a,uint32(B+c<<2))
i=C
e:f=i
goto l
m:b=1
goto b
n:p=Fn34278(m,24)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if p==0{goto r
}
j=Fn35873(m,p,21775,0,l3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l3))
if 0<J{goto q
}
*_i32(a,uint32(l0)+8)=j
goto o
a:return 0
r:q=0
H= *_i32(a,uint32(l3))
if q<H{e=q
goto c
}
*_i32(a,uint32(l3))=7
b=0
goto b
p: *_i32(a,uint32(l3))=7
b=0
goto b
}
func Fn34332(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,c,l,n,d,e,o,b,f,g,h,i,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,j,C,D,E int32
k= *_i32(a,uint32(l2))
if 0<k{goto a
}
c=Fn35224(m,0,8772958,l1,22304,l0,l2)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
*_i32(a,uint32(l0)+56)=c
n= *_i32(a,uint32(l2))
if 0<n{goto a
}
d=0
if c==d{b=d
goto c
}
e= *_i32(a,uint32(c)+4)
if e==0{b=d
goto c
}
o=Fn35210(m,e)
a=m.M
b=o+e
c:f= *_i32(a,uint32(b))
if f<=75{goto d
}
g=0
h= *_i32(a,uint32(b)+4)
i=Fn35189(m,g,g,b+f,h-f,l2)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(l0)+60)=i
q= *_i32(a,uint32(l2))
if!(0<q){r= *_i32(a,uint32(b)+8)
s= *_i32(a,uint32(b)+32)
*_u16(a,uint32(l0)+4)=uint16(s)
t= *_i32(a,uint32(b)+36)
*_u16(a,uint32(l0)+6)=uint16(t)
u= *_i32(a,uint32(b)+72)
*_u16(a,uint32(l0)+8)=uint16(u)
v= *_i32(a,uint32(b)+40)
*_u16(a,uint32(l0)+10)=uint16(v)
w= *_i32(a,uint32(b)+56)
*_u16(a,uint32(l0)+12)=uint16(w)
x= *_i32(a,uint32(b)+44)
*_u16(a,uint32(l0)+14)=uint16(x)
y= *_i32(a,uint32(b)+60)
*_u16(a,uint32(l0)+16)=uint16(y)
z= *_i32(a,uint32(b)+64)
*_u16(a,uint32(l0)+18)=uint16(z)
A= *_i32(a,uint32(b)+68)
*_u16(a,uint32(l0)+20)=uint16(A)
B= *_i32(a,uint32(b)+48)
*_u16(a,uint32(l0)+22)=uint16(B)
*_i32(a,uint32(l0)+32)=i
*_i32(a,uint32(l0)+36)=b+h
*_i32(a,uint32(l0)+40)=b+r
j=int32(*_u16(a,uint32(b)+80))
*_u16(a,uint32(l0)+26)=uint16(j)
C= *_i32(a,uint32(b)+84)
*_u16(a,uint32(l0)+28)=uint16(C)
D= *_i32(a,uint32(b)+52)
*_u16(a,uint32(l0)+30)=uint16(D)
E=int32(uint32(j)>>3)-65
*_u16(a,uint32(l0)+24)=uint16(E)
}
a:return
b:return
d: *_i32(a,uint32(l2))=3
return
}
func Fn34462(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ag,b,ah,ai,o,c,F,aj,G,g,f,p,ak,H,q,al int32
var I,h,J,K,r,L,am,s,N,O,P,t,Q,i,an,R int32
var S,j,k,u,ao,d,ap,T,v,l,U,V,w,W,X,Y int32
var x,Z,y,z,aq,ar,as,at,au,av,aw,ax,ay,aa,az,e int32
var aA,ab,A,n,ac,ad,B,ae,C,af,D,E,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR int32
_,_,_,_,_,_,_,_,_=aq,as,au,aw,aB,aD,aF,aL,aN
ag=m.G0
b=ag-128
m.G0=b
ah=int32(*_u8(a,uint32(l0)+4))
if ah&1!=0{goto f
}
o=0
*_i32(a,uint32(b)+124)=o
*_i32(a,uint32(b)+76)=40
*_u16(a,uint32(b)+80)=uint16(o)
*_i32(a,uint32(b)+72)=b+81
*_i32(a,uint32(b)+68)=o
c=0
g:F=64
aj= *_i32(a,uint32(l0)+8)
G=int32(*_i16(a,uint32(l0)+4))
if G<0{goto h
}
g=G>>5
i:if c<g{goto j
}
f=g
k:p=g-f
ak= *_i32(a,uint32(l0)+16)
H=int32(*_u16(a,uint32(l0)+4))
if H&2!=0{goto l
}
q=ak
m:al= *_i32(a,uint32(l0)+8)
I=base.I32_extend16_s(H)
if I<0{goto n
}
h=I>>5
o:if f<h{goto p
}
J=h
q:K=0
if K<=f{goto r
}
r=K
s:L=0
am=m.G0
s=am-16
m.G0=s
*_u16(a,uint32(s)+14)=uint16(F)
N=h-r
if p<N{goto t
}
O=N
u:P=0
if P<=p{goto v
}
t=P
w:if t<=0{j=L
goto b
}
Q=t<<1
i=q+r<<1
x:an=int32(*_u16(a,uint32(i)))
if F==an{goto y
}
R=2
S=Q-R
if S!=0{Q=S
i=i+R
goto x
}
j=L
b:m.G0=s+16
if j!=0{goto z
}
k= -1
A:if 0<=k{goto B
}
aa=2147483647
az=m.G0
e=az-16
m.G0=e
aA= *_i32(a,uint32(l0)+8)
ab=int32(*_u16(a,uint32(l0)+4))
A=base.I32_extend16_s(ab)
if A<0{goto C
}
n=A>>5
D:if c<n{goto E
}
ac=n
F:ad=0
if ad<=c{goto G
}
B=ad
H:if ab&17==0{goto I
}
J:D= -2
E=l0+6
c: *_i32(a,uint32(e)+12)=E+B<<1
aB=Fn35510(m,b+4,0,e+12,D)
a=m.M
aC= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+8)=aC
m.G0=e+16
aD=Fn34276(m,b+72,b+4,b+68)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=Fn35521(m,b+4)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+68)
if aH<=0{goto K
}
L:Fn34409(m,l1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
M:aP=int32(*_u8(a,uint32(b)+80))
if aP==0{goto d
}
aQ= *_i32(a,uint32(b)+72)
Fn34280(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d:m.G0=b+128
return l1
f:Fn34409(m,l1)
a=m.M
ai=m.ExcPending
if ai==0{goto d
}
a:return 0
K:aJ= *_i32(a,uint32(b)+72)
Fn34412(m,b+4,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn34405(m,l1,b+4)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=Fn34397(m,b+4)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto M
h:g=aj
goto i
j:f=c
goto k
l:q=l0+6
goto m
n:h=al
goto o
p:J=f
goto q
r:r=J
goto s
t:O=p
goto u
v:t=O
goto w
y:j=i
goto b
z:k=(j-q)>>1
goto A
B:u=k-c
ao=m.G0
d=ao-16
m.G0=d
ap= *_i32(a,uint32(l0)+8)
T=int32(*_u16(a,uint32(l0)+4))
v=base.I32_extend16_s(T)
if v<0{goto N
}
l=v>>5
O:if c<l{goto P
}
U=l
Q:V=0
if V<=c{goto R
}
w=V
S:if T&17==0{goto T
}
U:y= -2
z=l0+6
e: *_i32(a,uint32(d)+12)=z+w<<1
aq=Fn35510(m,b+4,0,d+12,y)
a=m.M
ar= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+8)=ar
m.G0=d+16
as=Fn34276(m,b+72,b+4,b+68)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn35521(m,b+4)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn34273(m,b+72,64,b+68)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b)+68)
if ay<=0{c=k+1
goto g
}
goto L
N:l=ap
goto O
P:U=c
goto Q
R:w=U
goto S
T:W=l-w
if u<W{goto V
}
X=W
W:Y=0
if Y<=u{goto X
}
x=Y
Y:if v&2!=0{goto Z
}
Z= *_i32(a,uint32(l0)+16)
if Z!=0{y=x
z=Z
goto e
}
goto U
V:X=u
goto W
X:x=X
goto Y
Z:y=x
z=l0+6
goto e
C:n=aA
goto D
E:ac=c
goto F
G:B=ac
goto H
I:ae=n-B
if aa<ae{goto aa
}
C=ae
ab:if A&2!=0{goto ac
}
af= *_i32(a,uint32(l0)+16)
if af!=0{D=C
E=af
goto c
}
goto J
aa:C=aa
goto ab
ac:D=C
E=l0+6
goto c
}
func Fn34546(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,v,w,k,l,p,c,b,q,r,n,x,s,t,e,f int32
var g,h,y,z,u,A,B,o,C,D,i,j int32
d=l2-l1
v=base.I32_div_s(d,int32(3))
w= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+8)
l=(w-k)>>1
if d<l{goto a
}
if l<v{goto a
}
p=0
c=p
b=p
c:if l<=c{goto d
}
if d<=b{goto a
}
q=1
r=c+q
n=int32(*_u16(a,uint32(k+c<<(uint(q)%32))))
if n&64512!=55296{goto e
}
x=int32(*_u16(a,uint32(k+r<<1)))
s=x+n<<10-56613888
t=c+2
f:e=b+1
f=l1+b
g=int32(*_i8(a,uint32(f)))
h=g&255
if 0<=g{i=h
j=e
goto b
}
if uint32(g)<=4294967263{goto g
}
if uint32(g)<=4294967279{goto h
}
B=int32(*_u8(a,uint32(f+3)))
o=63
C=int32(*_u8(a,uint32(l1+e)))
D=int32(*_u8(a,uint32(f+2)))
i=B&o|(h<<18&1835008|C&o<<12|D&o<<6)
j=b+4
b:if i==s{c=t
b=j
goto c
}
a:return 0
d:return base.B2i32(d<=b)
e:s=n
t=r
goto f
g:y=int32(*_u8(a,uint32(l1+e)))
i=h<<6&1984|y&63
j=b+2
goto b
h:z=int32(*_u8(a,uint32(f+2)))
u=63
A=int32(*_u8(a,uint32(l1+e)))
i=z&u|(h<<12&61440|A&u<<6)
j=b+3
goto b
}
func Fn34713(m*base.Module,l0 int32)int32{a:=m.M
var h,U,f,V,w,x,W,p,q,X,r,y,b,z,A,B int32
var e,c,s,C,Y,k,D,l,t,Z,E,F,g,G,H,I int32
var aa,n,d,J,ab,K,L,i,ac,N,o,O,P,u,ad,ae int32
var Q,af,R,ag,S,T,ah,j,v,ai int32
var aj int64
h= *_i32(a,uint32(l0)+12)
U= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(U)+16)
V= *_i32(a,uint32(f)+8)
w=int32(*_i16(a,uint32(f)+4))
if w<0{goto g
}
x=w>>5
h:if x<=h{goto i
}
W= *_i32(a,uint32(f)+8)
p=int32(*_i16(a,uint32(f)+4))
if p<0{goto j
}
q=p>>5
k:if uint32(q)<=uint32(h){e=65535
goto a
}
X= *_i32(a,uint32(f)+16)
if p&2!=0{goto l
}
r=X
m:y=r+h<<1
b=int32(*_u16(a,uint32(y)))
if b&63488!=55296{e=b
goto a
}
if b&1024==0{goto n
}
if h<=0{e=b
goto a
}
B=int32(*_u16(a,uint32(y-2)))
if B&64512!=55296{e=b
goto a
}
e=b+B<<10-56613888
a:c=e
o:s= *_i32(a,uint32(l0)+4)
if c&-2048==55296{goto p
}
l= *_i32(a,uint32(s)+16)
t= *_i32(a,uint32(l0)+12)
Z= *_i32(a,uint32(l)+8)
E=int32(*_u16(a,uint32(l)+4))
F=base.I32_extend16_s(E)
if F<0{goto q
}
g=F>>5
r:if t<g{goto s
}
G=g
t:H=0
if H<=t{goto u
}
I=H
v:aa= *_i32(a,uint32(l)+16)
if E&2!=0{goto w
}
n=aa
x:d=I
J=2
y:if d<g{goto z
}
if 0<=g{u=d
goto d
}
K=int32(*_u16(a,uint32(n+d<<1)))
if K==0{u=d
goto d
}
L=K
A:i=d+1
if L&64512!=55296{o=i
goto e
}
if i==g{o=i
goto e
}
ac=int32(*_u16(a,uint32(n+i<<1)))
if ac&64512==56320{goto B
}
N=i
C:o=N
e:O=1
P=J-O
if O<P{d=o
J=P
goto y
}
u=o
d: *_i32(a,uint32(l0)+12)=u
switch c-10{case 0:goto D
case 1,2:goto E
case 3:goto b
default:}
if c==133{goto b
}
if c==8232{goto b
}
E:ad= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=ad+1
*_i32(a,uint32(l0)+28)=c
return c
g:x=V
goto h
i:return-1
j:q=W
goto k
l:r=f+6
goto m
n:z=h+1
if z==q{e=b
goto a
}
A=int32(*_u16(a,uint32(r+z<<1)))
if A&64512!=56320{e=b
goto a
}
c=b<<10+A-56613888
goto o
p:C= *_i32(a,uint32(s)+8)
Y= *_i32(a,uint32(C))
if 0<Y{goto F
}
*_i32(a,uint32(C))=12
k= *_i32(a,uint32(s)+12)
if k==0{goto G
}
D=0
*_u16(a,uint32(k)+40)=uint16(D)
*_u16(a,uint32(k)+8)=uint16(D)
aj= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(k))=aj
return-1
F:return-1
G:return-1
q:g=Z
goto r
s:G=t
goto t
u:I=G
goto v
w:n=l+6
goto x
z:ab=int32(*_u16(a,uint32(n+d<<1)))
L=ab
goto A
B:N=d+2
goto C
c: *_i32(a,uint32(l0)+28)=c
return c
b:Q=0
*_i32(a,uint32(l0)+24)=Q
af= *_i32(a,uint32(l0)+20)
R=af+1
*_i32(a,uint32(l0)+20)=R
ag=int32(*_u8(a,uint32(l0)+16))
if ag==Q{goto c
}
S= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(S)+8)
ah= *_i32(a,uint32(T))
if 0<ah{goto f
}
*_i32(a,uint32(T))=66056
j= *_i32(a,uint32(S)+12)
if j==0{goto f
}
v=0
*_u16(a,uint32(j)+40)=uint16(v)
*_u16(a,uint32(j)+8)=uint16(v)
*_i32(a,uint32(j)+4)=v
*_i32(a,uint32(j))=R
f:ai=0
*_u8(a,uint32(l0)+16)=uint8(ai)
goto c
D:ae= *_i32(a,uint32(l0)+28)
if ae==13{goto c
}
goto b
goto b
}
func Fn34789(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var af,q,ag,c,ah,ai,aj,ak,b,x,al,y,am,an,ao,r int32
var z,ap,aq,ar,A,B,C,D,as,at,E,F,G,H,au,av int32
var I,J,aw,K,ax,d,j,ay,L,e,az,f,k,aA,s,t int32
var N,l,O,aB,aC,P,aD,Q,aE,aF,aG,u,R,aH,aI,aJ int32
var S,T,U,V,aK,aL,W,X,Y,Z,aM,aN,aa,aO,aP,ab int32
var aQ,g,n,aR,ac,h,aS,i,o,aT,v,w,ad,p,ae,aU int32
var aV,aW,aX int32
_,_=ai,aV
af=m.G0
q=af-48
m.G0=q
ag=int32(*_u8(a,uint32(l0)+68))
if ag&1==0{goto o
}
Fn35503(m,l3)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
p:m.G0=q+48
return l3
o:c=Fn34399(m,q+12)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn34462(m,l1,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=m.G0
b=ak-16
m.G0=b
*_i32(a,uint32(b)+12)=0
x=Fn35525(m,l3,157)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if x==0{goto q
}
aq=int32(*_u8(a,uint32(c)+4))
switch aq{case 0:C=9844351
goto c
case 1:goto r
case 2:goto s
default:}
base.Wasm_trap_unreachable()
for{}
a:return 0
b:m.G0=b+16
aV=Fn34397(m,c)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto p
q:y=int32(*_u16(a,uint32(l3)+4))
if y&1!=0{goto t
}
ao= *_i32(a,uint32(l3)+8)
r=base.I32_extend16_s(y)
if r<0{goto u
}
z=r>>5
v:if z==0{goto b
}
ap=r&30
*_u16(a,uint32(l3)+4)=uint16(ap)
goto b
t:am=int32(*_u8(a,uint32(l3)+4))
if am&1!=0{goto w
}
x:goto b
w:an=2
*_u16(a,uint32(l3)+4)=uint16(an)
goto x
u:z=ao
goto v
d:as=int32(*_u8(a,uint32(l2)+4))
switch as{case 0:G=9844351
goto e
case 1:goto y
case 2:goto z
default:}
base.Wasm_trap_unreachable()
for{}
c:D=C
goto d
r:C=c+19
goto c
s:ar= *_i32(a,uint32(c)+28)
A= *_i32(a,uint32(ar)+4)
if A!=0{goto A
}
B=9844351
B:D=B
goto d
A:B=A
goto B
f:au= *_i32(a,uint32(l3)+12)
av=int32(*_u16(a,uint32(l3)+4))
if av&2!=0{goto C
}
I=au
D:J=Fn34364(m,D,H,x,I,b+12)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
K=0
ax= *_i32(a,uint32(b)+12)
if ax<=K{goto E
}
d=K
F:if d< -1{goto g
}
j=int32(*_u16(a,uint32(l3)+4))
if j&16==0{goto g
}
ay= *_i32(a,uint32(l3)+12)
L=j&2
if L!=0{goto G
}
e=ay
H:if d== -1{goto I
}
if d<e{goto J
}
N=e
K:l=N
L:if l<=1023{goto M
}
*_i32(a,uint32(l3)+8)=l
O=j| -32
N:aB=O&65519
*_u16(a,uint32(l3)+4)=uint16(aB)
g:aC= *_i32(a,uint32(b)+12)
if aC!=15{goto b
}
P=Fn35525(m,l3,J)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if P==0{goto O
}
*_i32(a,uint32(b)+12)=0
aI=int32(*_u8(a,uint32(c)+4))
switch aI{case 0:U=9844351
goto h
case 1:goto P
case 2:goto Q
default:}
base.Wasm_trap_unreachable()
for{}
e:H=G
goto f
y:G=l2+19
goto e
z:at= *_i32(a,uint32(l2)+28)
E= *_i32(a,uint32(at)+4)
if E!=0{goto R
}
F=9844351
S:H=F
goto f
R:F=E
goto S
C:I=29
goto D
E:d=J
goto F
G:e=29
goto H
I:az= *_i32(a,uint32(l3)+16)
if L!=0{goto T
}
f=az
U:if e<=0{t=f
goto i
}
k=f
V:aA=int32(*_u16(a,uint32(k)))
if aA==0{t=k
goto i
}
s=k+2
if uint32(s)<uint32(f+e<<1){k=s
goto V
}
t=s
i:l=(t-f)>>1
goto L
T:f=l3+6
goto U
J:N=d
goto K
M:O=j&31|l<<5
goto N
O:Q=int32(*_u16(a,uint32(l3)+4))
if Q&1!=0{goto W
}
aG= *_i32(a,uint32(l3)+8)
u=base.I32_extend16_s(Q)
if u<0{goto X
}
R=u>>5
Y:if R==0{goto b
}
aH=u&30
*_u16(a,uint32(l3)+4)=uint16(aH)
goto b
W:aE=int32(*_u8(a,uint32(l3)+4))
if aE&1!=0{goto Z
}
aa:goto b
Z:aF=2
*_u16(a,uint32(l3)+4)=uint16(aF)
goto aa
X:R=aG
goto Y
j:aK=int32(*_u8(a,uint32(l2)+4))
switch aK{case 0:Y=9844351
goto k
case 1:goto ab
case 2:goto ac
default:}
base.Wasm_trap_unreachable()
for{}
h:V=U
goto j
P:U=c+19
goto h
Q:aJ= *_i32(a,uint32(c)+28)
S= *_i32(a,uint32(aJ)+4)
if S!=0{goto ad
}
T=9844351
ae:V=T
goto j
ad:T=S
goto ae
l:aM= *_i32(a,uint32(l3)+12)
aN=int32(*_u16(a,uint32(l3)+4))
if aN&2!=0{goto af
}
aa=aM
ag:aO=Fn34364(m,V,Z,P,aa,b+12)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
ab=0
aQ= *_i32(a,uint32(b)+12)
if aQ<=ab{goto ah
}
g=ab
ai:if g< -1{goto m
}
n=int32(*_u16(a,uint32(l3)+4))
if n&16==0{goto m
}
aR= *_i32(a,uint32(l3)+12)
ac=n&2
if ac!=0{goto aj
}
h=aR
ak:if g== -1{goto al
}
if g<h{goto am
}
ad=h
an:p=ad
ao:if p<=1023{goto ap
}
*_i32(a,uint32(l3)+8)=p
ae=n| -32
aq:aU=ae&65519
*_u16(a,uint32(l3)+4)=uint16(aU)
m:goto b
k:Z=Y
goto l
ab:Y=l2+19
goto k
ac:aL= *_i32(a,uint32(l2)+28)
W= *_i32(a,uint32(aL)+4)
if W!=0{goto ar
}
X=9844351
as:Z=X
goto l
ar:X=W
goto as
af:aa=29
goto ag
ah:g=aO
goto ai
aj:h=29
goto ak
al:aS= *_i32(a,uint32(l3)+16)
if ac!=0{goto at
}
i=aS
au:if h<=0{w=i
goto n
}
o=i
av:aT=int32(*_u16(a,uint32(o)))
if aT==0{w=o
goto n
}
v=o+2
if uint32(v)<uint32(i+h<<1){o=v
goto av
}
w=v
n:p=(w-i)>>1
goto ao
at:i=l3+6
goto au
am:ad=g
goto an
ap:ae=n&31|p<<5
goto aq
}
func Fn34869(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){var E,F,G,a,k,e,l,n,x,f,c,H,g,I,d,y int32
var b,o,p,z,q,r,s,A,J,t,B,h,u,i,j,v int32
var K,w,C,D,L int32
_=I
E=m.G0
F=m.G4
if E-F<65536{goto d
}
G=m.G0
m.G0=G-32
if 2<=l1{goto e
}
f:L=m.G0
m.G0=L+32
return
d:base.Wasm_trap_unreachable()
for{}
e:a=1
g:k=l0+l2*a
e=0
if 9<=uint32(a){goto h
}
o=e
p=a
z=e
i:q=o
r=l0+l2*o
s=z
j:A=m.T0[l3].(func(*base.Module,int32,int32,int32)int32)(m,l4,k,r)
J=m.ExcPending
if J!=0{goto a
}
if A==0{goto k
}
if A<0{h=q
u=s
goto b
}
t=s
l:B=q+1
if p!=B{q=B
r=l2+r
s=t
goto j
}
h=p
u=t
b:if u&255!=0{goto m
}
i=h^ -1
n:if i<0{goto o
}
j=i+1
p:if a<=j{goto c
}
v=0
K=base.B2i32(l2==v)
if K==v{goto q
}
r:w=l0+l2*j
C=(a-j)*l2
if C!=0{goto s
}
t:if l2==v{goto c
}
base.MemoryCopy(m,w,l5,l2)
c:D=a+1
if D!=l1{a=D
goto g
}
goto f
h:l=e
n=a
x=e
u:f=base.I32_div_s(l+n,int32(2))
c=m.T0[l3].(func(*base.Module,int32,int32,int32)int32)(m,l4,k,l0+f*l2)
H=m.ExcPending
if H!=0{goto a
}
if c!=0{goto v
}
g=1
w:I=base.B2i32(0<=c)
if 0<=c{goto x
}
d=f
y:if 0<=c{goto z
}
y=l
A:if c!=0{goto B
}
b=f+1
C:if 8<d-b{l=b
n=d
x=g
goto u
}
if d<=b{h=b
u=g
goto b
}
o=b
p=d
z=g
goto i
a:return
v:g=x
goto w
x:d=n
goto y
z:y=f
goto A
B:b=y
goto C
k:t=1
goto l
m:i=h-1
goto n
o:j=i^ -1
goto p
q:base.MemoryCopy(m,l5,k,l2)
goto r
s:base.MemoryCopy(m,l2+w,w,C)
goto t
}
func Fn35200(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,C,b,D,r,E,F,d,G,H,I,e,J,s,f,g int32
var t,h,K,u,i,L,v,o,w,x,N,y,O,z,P,j int32
var Q,R,S,A,T,U,B,V,W,p,k,X,c,Y,l,Z int32
var aa,ab,q int32
var ac int64
n=0
C=m.G0
b=C-80
m.G0=b
D= *_i32(a,uint32(l4))
if n<D{q=n
goto c
}
r=0
*_i32(a,uint32(b)+76)=r
if l1==r{goto g
}
d=l1
h: *_i32(a,uint32(b)+12)=d
G=Fn37997(m,d)
a=m.M
*_i32(a,uint32(b)+16)=G
ac= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b))=ac
Fn35315(m,b+20,b,b+76)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+76)
if 0<I{goto i
}
e=int32(*_u16(a,uint32(l0)))
if uint32(e)<=127{goto j
}
k:s=0
l: *_u8(a,uint32(b+8))=uint8(s)
f=l0+2
g=b+9
t=4
m:h=int32(*_u16(a,uint32(f)))
if uint32(h)<=127{goto n
}
o:u=0
p: *_u8(a,uint32(g))=uint8(u)
i=int32(*_u16(a,uint32(f+2)))
if uint32(i)<=127{goto q
}
r:v=0
s: *_u8(a,uint32(g+1))=uint8(v)
o=2
w=t-o
if o<w{f=f+4
g=g+o
t=w
goto m
}
x=0
*_i32(a,uint32(b)+76)=x
*_u8(a,uint32(b)+11)=uint8(x)
N= *_i32(a,uint32(b)+20)
y=Fn35658(m,8636814,N,b+76)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
z=Fn35666(m,y,26244208,y,b+76)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j=Fn35660(m,z,b+8,z,b+76)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn35659(m,j,l2,l3,b+76)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
A= *_i32(a,uint32(b)+76)
if A<=0{p=A
k=R
goto d
}
*_i32(a,uint32(b)+76)=0
T=Fn35659(m,j,8666857,l3,b+76)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
B= *_i32(a,uint32(b)+76)
if B<=0{p=B
k=T
goto d
}
V=Fn35199(m,l0,d,1,l3,l4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=V
b:if j==0{l=c
goto e
}
Fn35641(m,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
l=c
e:Z=int32(*_u8(a,uint32(b)+28))
if Z==0{q=l
goto c
}
aa= *_i32(a,uint32(b)+20)
Fn34280(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
q=l
c:m.G0=b+80
return q
g:E=Fn34392(m)
a=m.M
F=m.ExcPending
if F==0{d=E
goto h
}
a:return 0
i: *_i32(a,uint32(l4))=1
l=n
goto e
j:J= *_i32(a,uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[186]))
if int32(uint32(J)>>(uint(e)%32))&1!=0{s=e
goto l
}
goto k
n:K= *_i32(a,uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[186]))
if int32(uint32(K)>>(uint(h)%32))&1!=0{u=h
goto p
}
goto o
q:L= *_i32(a,uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[186]))
if int32(uint32(L)>>(uint(i)%32))&1!=0{v=i
goto s
}
goto r
d:switch p+128{case 0:goto t
case 1:default:c=k
goto b
}
f: *_i32(a,uint32(l4))=p
c=k
goto b
t:X= *_i32(a,uint32(l4))
if X== -127{c=k
goto b
}
goto f
goto f
}
func Fn36136(m*base.Module,l0 int32){a:=m.M
var bH,bI,bJ,bK,bL,L,b,bM,bN,bO,bP,bQ,N,O,a7,t int32
var a8,P,u,a9,Q,bR,R,S,ba,T,U,V,j,bS,bb,v int32
var bc,c,bT,bU,bV,bW,bX,W,X,bd,w,be,Y,x,bf,Z int32
var bY,aa,ab,bg,ac,ad,ae,k,bZ,y,bh,d,b0,b1,b2,b3 int32
var b4,af,ag,bi,z,bj,ah,A,bk,ai,b5,aj,ak,bl,al,am int32
var an,l,b6,b7,e,b8,b9,ca,cb,cc,ao,ap,bm,B,bn,aq int32
var C,bo,ar,cd,as,at,bp,au,av,aw,n,ce,f,cf,cg,ch int32
var ci,cj,ax,ay,bq,D,br,az,E,bs,aA,ck,aB,aC,bt,aD int32
var aE,aF,o,cl,bu,g,cm,cn,co,cp,cq,aG,aH,bv,F,bw int32
var aI,G,bx,aJ,cr,aK,aL,by,aM,aN,aO,p,cs,h,ct,cu int32
var cv,cw,cx,aP,aQ,bz,H,bA,aR,I,bB,aS,cy,aT,aU,bC int32
var aV,aW,aX,q,cz,i,cA,cB,cC,cD,cE,aY,aZ,bD,J,bE int32
var a0,K,bF,a1,cF,a2,a3,bG,a4,a5,a6,r,cG,s,cH int32
bH=m.G0
bI=m.G4
if bH-bI<65536{goto s
}
bJ=m.G0
m.G0=bJ-32
if l0==0{goto a
}
bK= *_i32(a,uint32(l0))
switch bK{case 0:goto t
case 1:goto u
default:case 3:goto v
case 4:goto w
case 5:goto x
case 6:goto y
case 7,8:goto z
}
a:cH=m.G0
m.G0=cH+32
return
s:base.Wasm_trap_unreachable()
for{}
j:Fn38023(m,s)
a=m.M
goto a
y:h= *_i32(a,uint32(l0)+12)
if h!=0{goto A
}
B:i= *_i32(a,uint32(l0)+32)
if i==0{goto a
}
cA=m.G0
cB=m.G4
if cA-cB<65536{goto C
}
cC=m.G0
m.G0=cC-32
if i==0{goto b
}
cD= *_i32(a,uint32(i))
switch cD{case 0:goto D
case 1:goto E
default:case 3:goto F
case 4:goto G
case 5:goto H
case 6:goto I
case 7,8:goto J
}
b:cG=m.G0
m.G0=cG+32
s=i
goto j
w:g= *_i32(a,uint32(l0)+12)
if g==0{goto a
}
cm=m.G0
cn=m.G4
if cm-cn<65536{goto K
}
co=m.G0
m.G0=co-32
if g==0{goto c
}
cp= *_i32(a,uint32(g))
switch cp{case 0:goto L
case 1:goto M
default:case 3:goto N
case 4:goto O
case 5:goto P
case 6:goto Q
case 7,8:goto R
}
c:cs=m.G0
m.G0=cs+32
s=g
goto j
v:bu= *_i32(a,uint32(l0)+40)
if bu==0{goto a
}
s=bu
goto j
x:d= *_i32(a,uint32(l0)+12)
if d!=0{goto S
}
T:b7= *_i32(a,uint32(l0)+16)
if b7!=3{goto a
}
e= *_i32(a,uint32(l0)+20)
if e!=0{goto U
}
V:f= *_i32(a,uint32(l0)+24)
if f==0{goto a
}
cf=m.G0
cg=m.G4
if cf-cg<65536{goto W
}
ch=m.G0
m.G0=ch-32
if f==0{goto d
}
ci= *_i32(a,uint32(f))
switch ci{case 0:goto X
case 1:goto Y
default:case 3:goto Z
case 4:goto aa
case 5:goto ab
case 6:goto ac
case 7,8:goto ad
}
d:cl=m.G0
m.G0=cl+32
s=f
goto j
u:y= *_i32(a,uint32(l0)+48)
if y==0{goto a
}
bh= *_i32(a,uint32(y))
if bh==0{s=y
goto j
}
Fn38023(m,bh)
a=m.M
s=y
goto j
z:b= *_i32(a,uint32(l0)+12)
if b!=0{goto ae
}
af:bb= *_i32(a,uint32(l0)+16)
if bb==0{goto a
}
v=bb
ag:bc= *_i32(a,uint32(v)+16)
c= *_i32(a,uint32(v)+12)
if c!=0{goto ah
}
ai:Fn38023(m,v)
a=m.M
if bc!=0{v=bc
goto ag
}
goto a
t:bL= *_i32(a,uint32(l0)+48)
if bL==0{goto a
}
L= *_i32(a,uint32(l0)+12)
if L==0{goto a
}
if L!=l0+24{s=L
goto j
}
goto a
ae:bM=m.G0
bN=m.G4
if bM-bN<65536{goto aj
}
bO=m.G0
m.G0=bO-32
if b==0{goto e
}
bP= *_i32(a,uint32(b))
switch bP{case 0:goto ak
case 1:goto al
default:case 3:goto am
case 4:goto an
case 5:goto ao
case 6:goto ap
case 7,8:goto aq
}
e:bS=m.G0
m.G0=bS+32
Fn38023(m,b)
a=m.M
goto af
aj:base.Wasm_trap_unreachable()
for{}
k:Fn38023(m,j)
a=m.M
goto e
ap:U= *_i32(a,uint32(b)+12)
if U!=0{goto ar
}
as:V= *_i32(a,uint32(b)+32)
if V==0{goto e
}
Fn36136(m,V)
a=m.M
j=V
goto k
an:T= *_i32(a,uint32(b)+12)
if T==0{goto e
}
Fn36136(m,T)
a=m.M
j=T
goto k
am:ba= *_i32(a,uint32(b)+40)
if ba==0{goto e
}
j=ba
goto k
ao:Q= *_i32(a,uint32(b)+12)
if Q!=0{goto at
}
au:bR= *_i32(a,uint32(b)+16)
if bR!=3{goto e
}
R= *_i32(a,uint32(b)+20)
if R!=0{goto av
}
aw:S= *_i32(a,uint32(b)+24)
if S==0{goto e
}
Fn36136(m,S)
a=m.M
j=S
goto k
al:u= *_i32(a,uint32(b)+48)
if u==0{goto e
}
a9= *_i32(a,uint32(u))
if a9==0{j=u
goto k
}
Fn38023(m,a9)
a=m.M
j=u
goto k
aq:O= *_i32(a,uint32(b)+12)
if O!=0{goto ax
}
ay:a7= *_i32(a,uint32(b)+16)
if a7==0{goto e
}
t=a7
az:a8= *_i32(a,uint32(t)+16)
P= *_i32(a,uint32(t)+12)
if P!=0{goto aA
}
aB:Fn38023(m,t)
a=m.M
if a8!=0{t=a8
goto az
}
goto e
ak:bQ= *_i32(a,uint32(b)+48)
if bQ==0{goto e
}
N= *_i32(a,uint32(b)+12)
if N==0{goto e
}
if N!=b+24{j=N
goto k
}
goto e
ax:Fn36136(m,O)
a=m.M
Fn38023(m,O)
a=m.M
goto ay
aA:Fn36136(m,P)
a=m.M
Fn38023(m,P)
a=m.M
goto aB
at:Fn36136(m,Q)
a=m.M
Fn38023(m,Q)
a=m.M
goto au
av:Fn36136(m,R)
a=m.M
Fn38023(m,R)
a=m.M
goto aw
ar:Fn36136(m,U)
a=m.M
Fn38023(m,U)
a=m.M
goto as
ah:bT=m.G0
bU=m.G4
if bT-bU<65536{goto aC
}
bV=m.G0
m.G0=bV-32
if c==0{goto f
}
bW= *_i32(a,uint32(c))
switch bW{case 0:goto aD
case 1:goto aE
default:case 3:goto aF
case 4:goto aG
case 5:goto aH
case 6:goto aI
case 7,8:goto aJ
}
f:bZ=m.G0
m.G0=bZ+32
Fn38023(m,c)
a=m.M
goto ai
aC:base.Wasm_trap_unreachable()
for{}
l:Fn38023(m,k)
a=m.M
goto f
aI:ad= *_i32(a,uint32(c)+12)
if ad!=0{goto aK
}
aL:ae= *_i32(a,uint32(c)+32)
if ae==0{goto f
}
Fn36136(m,ae)
a=m.M
k=ae
goto l
aG:ac= *_i32(a,uint32(c)+12)
if ac==0{goto f
}
Fn36136(m,ac)
a=m.M
k=ac
goto l
aF:bg= *_i32(a,uint32(c)+40)
if bg==0{goto f
}
k=bg
goto l
aH:Z= *_i32(a,uint32(c)+12)
if Z!=0{goto aM
}
aN:bY= *_i32(a,uint32(c)+16)
if bY!=3{goto f
}
aa= *_i32(a,uint32(c)+20)
if aa!=0{goto aO
}
aP:ab= *_i32(a,uint32(c)+24)
if ab==0{goto f
}
Fn36136(m,ab)
a=m.M
k=ab
goto l
aE:x= *_i32(a,uint32(c)+48)
if x==0{goto f
}
bf= *_i32(a,uint32(x))
if bf==0{k=x
goto l
}
Fn38023(m,bf)
a=m.M
k=x
goto l
aJ:X= *_i32(a,uint32(c)+12)
if X!=0{goto aQ
}
aR:bd= *_i32(a,uint32(c)+16)
if bd==0{goto f
}
w=bd
aS:be= *_i32(a,uint32(w)+16)
Y= *_i32(a,uint32(w)+12)
if Y!=0{goto aT
}
aU:Fn38023(m,w)
a=m.M
if be!=0{w=be
goto aS
}
goto f
aD:bX= *_i32(a,uint32(c)+48)
if bX==0{goto f
}
W= *_i32(a,uint32(c)+12)
if W==0{goto f
}
if W!=c+24{k=W
goto l
}
goto f
aQ:Fn36136(m,X)
a=m.M
Fn38023(m,X)
a=m.M
goto aR
aT:Fn36136(m,Y)
a=m.M
Fn38023(m,Y)
a=m.M
goto aU
aM:Fn36136(m,Z)
a=m.M
Fn38023(m,Z)
a=m.M
goto aN
aO:Fn36136(m,aa)
a=m.M
Fn38023(m,aa)
a=m.M
goto aP
aK:Fn36136(m,ad)
a=m.M
Fn38023(m,ad)
a=m.M
goto aL
S:b0=m.G0
b1=m.G4
if b0-b1<65536{goto aV
}
b2=m.G0
m.G0=b2-32
if d==0{goto g
}
b3= *_i32(a,uint32(d))
switch b3{case 0:goto aW
case 1:goto aX
default:case 3:goto aY
case 4:goto aZ
case 5:goto a0
case 6:goto a1
case 7,8:goto a2
}
g:b6=m.G0
m.G0=b6+32
Fn38023(m,d)
a=m.M
goto T
aV:base.Wasm_trap_unreachable()
for{}
m:Fn38023(m,l)
a=m.M
goto g
a1:am= *_i32(a,uint32(d)+12)
if am!=0{goto a3
}
a4:an= *_i32(a,uint32(d)+32)
if an==0{goto g
}
Fn36136(m,an)
a=m.M
l=an
goto m
aZ:al= *_i32(a,uint32(d)+12)
if al==0{goto g
}
Fn36136(m,al)
a=m.M
l=al
goto m
aY:bl= *_i32(a,uint32(d)+40)
if bl==0{goto g
}
l=bl
goto m
a0:ai= *_i32(a,uint32(d)+12)
if ai!=0{goto a5
}
a6:b5= *_i32(a,uint32(d)+16)
if b5!=3{goto g
}
aj= *_i32(a,uint32(d)+20)
if aj!=0{goto a7
}
a8:ak= *_i32(a,uint32(d)+24)
if ak==0{goto g
}
Fn36136(m,ak)
a=m.M
l=ak
goto m
aX:A= *_i32(a,uint32(d)+48)
if A==0{goto g
}
bk= *_i32(a,uint32(A))
if bk==0{l=A
goto m
}
Fn38023(m,bk)
a=m.M
l=A
goto m
a2:ag= *_i32(a,uint32(d)+12)
if ag!=0{goto a9
}
ba:bi= *_i32(a,uint32(d)+16)
if bi==0{goto g
}
z=bi
bb:bj= *_i32(a,uint32(z)+16)
ah= *_i32(a,uint32(z)+12)
if ah!=0{goto bc
}
bd:Fn38023(m,z)
a=m.M
if bj!=0{z=bj
goto bb
}
goto g
aW:b4= *_i32(a,uint32(d)+48)
if b4==0{goto g
}
af= *_i32(a,uint32(d)+12)
if af==0{goto g
}
if af!=d+24{l=af
goto m
}
goto g
a9:Fn36136(m,ag)
a=m.M
Fn38023(m,ag)
a=m.M
goto ba
bc:Fn36136(m,ah)
a=m.M
Fn38023(m,ah)
a=m.M
goto bd
a5:Fn36136(m,ai)
a=m.M
Fn38023(m,ai)
a=m.M
goto a6
a7:Fn36136(m,aj)
a=m.M
Fn38023(m,aj)
a=m.M
goto a8
a3:Fn36136(m,am)
a=m.M
Fn38023(m,am)
a=m.M
goto a4
U:b8=m.G0
b9=m.G4
if b8-b9<65536{goto be
}
ca=m.G0
m.G0=ca-32
if e==0{goto h
}
cb= *_i32(a,uint32(e))
switch cb{case 0:goto bf
case 1:goto bg
default:case 3:goto bh
case 4:goto bi
case 5:goto bj
case 6:goto bk
case 7,8:goto bl
}
h:ce=m.G0
m.G0=ce+32
Fn38023(m,e)
a=m.M
goto V
be:base.Wasm_trap_unreachable()
for{}
n:Fn38023(m,n)
a=m.M
goto h
bk:av= *_i32(a,uint32(e)+12)
if av!=0{goto bm
}
bn:aw= *_i32(a,uint32(e)+32)
if aw==0{goto h
}
Fn36136(m,aw)
a=m.M
n=aw
goto n
bi:au= *_i32(a,uint32(e)+12)
if au==0{goto h
}
Fn36136(m,au)
a=m.M
n=au
goto n
bh:bp= *_i32(a,uint32(e)+40)
if bp==0{goto h
}
n=bp
goto n
bj:ar= *_i32(a,uint32(e)+12)
if ar!=0{goto bo
}
bp:cd= *_i32(a,uint32(e)+16)
if cd!=3{goto h
}
as= *_i32(a,uint32(e)+20)
if as!=0{goto bq
}
br:at= *_i32(a,uint32(e)+24)
if at==0{goto h
}
Fn36136(m,at)
a=m.M
n=at
goto n
bg:C= *_i32(a,uint32(e)+48)
if C==0{goto h
}
bo= *_i32(a,uint32(C))
if bo==0{n=C
goto n
}
Fn38023(m,bo)
a=m.M
n=C
goto n
bl:ap= *_i32(a,uint32(e)+12)
if ap!=0{goto bs
}
bt:bm= *_i32(a,uint32(e)+16)
if bm==0{goto h
}
B=bm
bu:bn= *_i32(a,uint32(B)+16)
aq= *_i32(a,uint32(B)+12)
if aq!=0{goto bv
}
bw:Fn38023(m,B)
a=m.M
if bn!=0{B=bn
goto bu
}
goto h
bf:cc= *_i32(a,uint32(e)+48)
if cc==0{goto h
}
ao= *_i32(a,uint32(e)+12)
if ao==0{goto h
}
if ao!=e+24{n=ao
goto n
}
goto h
bs:Fn36136(m,ap)
a=m.M
Fn38023(m,ap)
a=m.M
goto bt
bv:Fn36136(m,aq)
a=m.M
Fn38023(m,aq)
a=m.M
goto bw
bo:Fn36136(m,ar)
a=m.M
Fn38023(m,ar)
a=m.M
goto bp
bq:Fn36136(m,as)
a=m.M
Fn38023(m,as)
a=m.M
goto br
bm:Fn36136(m,av)
a=m.M
Fn38023(m,av)
a=m.M
goto bn
W:base.Wasm_trap_unreachable()
for{}
o:Fn38023(m,o)
a=m.M
goto d
ac:aE= *_i32(a,uint32(f)+12)
if aE!=0{goto bx
}
by:aF= *_i32(a,uint32(f)+32)
if aF==0{goto d
}
Fn36136(m,aF)
a=m.M
o=aF
goto o
aa:aD= *_i32(a,uint32(f)+12)
if aD==0{goto d
}
Fn36136(m,aD)
a=m.M
o=aD
goto o
Z:bt= *_i32(a,uint32(f)+40)
if bt==0{goto d
}
o=bt
goto o
ab:aA= *_i32(a,uint32(f)+12)
if aA!=0{goto bz
}
bA:ck= *_i32(a,uint32(f)+16)
if ck!=3{goto d
}
aB= *_i32(a,uint32(f)+20)
if aB!=0{goto bB
}
bC:aC= *_i32(a,uint32(f)+24)
if aC==0{goto d
}
Fn36136(m,aC)
a=m.M
o=aC
goto o
Y:E= *_i32(a,uint32(f)+48)
if E==0{goto d
}
bs= *_i32(a,uint32(E))
if bs==0{o=E
goto o
}
Fn38023(m,bs)
a=m.M
o=E
goto o
ad:ay= *_i32(a,uint32(f)+12)
if ay!=0{goto bD
}
bE:bq= *_i32(a,uint32(f)+16)
if bq==0{goto d
}
D=bq
bF:br= *_i32(a,uint32(D)+16)
az= *_i32(a,uint32(D)+12)
if az!=0{goto bG
}
bH:Fn38023(m,D)
a=m.M
if br!=0{D=br
goto bF
}
goto d
X:cj= *_i32(a,uint32(f)+48)
if cj==0{goto d
}
ax= *_i32(a,uint32(f)+12)
if ax==0{goto d
}
if ax!=f+24{o=ax
goto o
}
goto d
bD:Fn36136(m,ay)
a=m.M
Fn38023(m,ay)
a=m.M
goto bE
bG:Fn36136(m,az)
a=m.M
Fn38023(m,az)
a=m.M
goto bH
bz:Fn36136(m,aA)
a=m.M
Fn38023(m,aA)
a=m.M
goto bA
bB:Fn36136(m,aB)
a=m.M
Fn38023(m,aB)
a=m.M
goto bC
bx:Fn36136(m,aE)
a=m.M
Fn38023(m,aE)
a=m.M
goto by
K:base.Wasm_trap_unreachable()
for{}
p:Fn38023(m,p)
a=m.M
goto c
Q:aN= *_i32(a,uint32(g)+12)
if aN!=0{goto bI
}
bJ:aO= *_i32(a,uint32(g)+32)
if aO==0{goto c
}
Fn36136(m,aO)
a=m.M
p=aO
goto p
O:aM= *_i32(a,uint32(g)+12)
if aM==0{goto c
}
Fn36136(m,aM)
a=m.M
p=aM
goto p
N:by= *_i32(a,uint32(g)+40)
if by==0{goto c
}
p=by
goto p
P:aJ= *_i32(a,uint32(g)+12)
if aJ!=0{goto bK
}
bL:cr= *_i32(a,uint32(g)+16)
if cr!=3{goto c
}
aK= *_i32(a,uint32(g)+20)
if aK!=0{goto bM
}
bN:aL= *_i32(a,uint32(g)+24)
if aL==0{goto c
}
Fn36136(m,aL)
a=m.M
p=aL
goto p
M:G= *_i32(a,uint32(g)+48)
if G==0{goto c
}
bx= *_i32(a,uint32(G))
if bx==0{p=G
goto p
}
Fn38023(m,bx)
a=m.M
p=G
goto p
R:aH= *_i32(a,uint32(g)+12)
if aH!=0{goto bO
}
bP:bv= *_i32(a,uint32(g)+16)
if bv==0{goto c
}
F=bv
bQ:bw= *_i32(a,uint32(F)+16)
aI= *_i32(a,uint32(F)+12)
if aI!=0{goto bR
}
bS:Fn38023(m,F)
a=m.M
if bw!=0{F=bw
goto bQ
}
goto c
L:cq= *_i32(a,uint32(g)+48)
if cq==0{goto c
}
aG= *_i32(a,uint32(g)+12)
if aG==0{goto c
}
if aG!=g+24{p=aG
goto p
}
goto c
bO:Fn36136(m,aH)
a=m.M
Fn38023(m,aH)
a=m.M
goto bP
bR:Fn36136(m,aI)
a=m.M
Fn38023(m,aI)
a=m.M
goto bS
bK:Fn36136(m,aJ)
a=m.M
Fn38023(m,aJ)
a=m.M
goto bL
bM:Fn36136(m,aK)
a=m.M
Fn38023(m,aK)
a=m.M
goto bN
bI:Fn36136(m,aN)
a=m.M
Fn38023(m,aN)
a=m.M
goto bJ
A:ct=m.G0
cu=m.G4
if ct-cu<65536{goto bT
}
cv=m.G0
m.G0=cv-32
if h==0{goto i
}
cw= *_i32(a,uint32(h))
switch cw{case 0:goto bU
case 1:goto bV
default:case 3:goto bW
case 4:goto bX
case 5:goto bY
case 6:goto bZ
case 7,8:goto b0
}
i:cz=m.G0
m.G0=cz+32
Fn38023(m,h)
a=m.M
goto B
bT:base.Wasm_trap_unreachable()
for{}
q:Fn38023(m,q)
a=m.M
goto i
bZ:aW= *_i32(a,uint32(h)+12)
if aW!=0{goto b1
}
b2:aX= *_i32(a,uint32(h)+32)
if aX==0{goto i
}
Fn36136(m,aX)
a=m.M
q=aX
goto q
bX:aV= *_i32(a,uint32(h)+12)
if aV==0{goto i
}
Fn36136(m,aV)
a=m.M
q=aV
goto q
bW:bC= *_i32(a,uint32(h)+40)
if bC==0{goto i
}
q=bC
goto q
bY:aS= *_i32(a,uint32(h)+12)
if aS!=0{goto b3
}
b4:cy= *_i32(a,uint32(h)+16)
if cy!=3{goto i
}
aT= *_i32(a,uint32(h)+20)
if aT!=0{goto b5
}
b6:aU= *_i32(a,uint32(h)+24)
if aU==0{goto i
}
Fn36136(m,aU)
a=m.M
q=aU
goto q
bV:I= *_i32(a,uint32(h)+48)
if I==0{goto i
}
bB= *_i32(a,uint32(I))
if bB==0{q=I
goto q
}
Fn38023(m,bB)
a=m.M
q=I
goto q
b0:aQ= *_i32(a,uint32(h)+12)
if aQ!=0{goto b7
}
b8:bz= *_i32(a,uint32(h)+16)
if bz==0{goto i
}
H=bz
b9:bA= *_i32(a,uint32(H)+16)
aR= *_i32(a,uint32(H)+12)
if aR!=0{goto ca
}
cb:Fn38023(m,H)
a=m.M
if bA!=0{H=bA
goto b9
}
goto i
bU:cx= *_i32(a,uint32(h)+48)
if cx==0{goto i
}
aP= *_i32(a,uint32(h)+12)
if aP==0{goto i
}
if aP!=h+24{q=aP
goto q
}
goto i
b7:Fn36136(m,aQ)
a=m.M
Fn38023(m,aQ)
a=m.M
goto b8
ca:Fn36136(m,aR)
a=m.M
Fn38023(m,aR)
a=m.M
goto cb
b3:Fn36136(m,aS)
a=m.M
Fn38023(m,aS)
a=m.M
goto b4
b5:Fn36136(m,aT)
a=m.M
Fn38023(m,aT)
a=m.M
goto b6
b1:Fn36136(m,aW)
a=m.M
Fn38023(m,aW)
a=m.M
goto b2
C:base.Wasm_trap_unreachable()
for{}
r:Fn38023(m,r)
a=m.M
goto b
I:a5= *_i32(a,uint32(i)+12)
if a5!=0{goto cc
}
cd:a6= *_i32(a,uint32(i)+32)
if a6==0{goto b
}
Fn36136(m,a6)
a=m.M
r=a6
goto r
G:a4= *_i32(a,uint32(i)+12)
if a4==0{goto b
}
Fn36136(m,a4)
a=m.M
r=a4
goto r
F:bG= *_i32(a,uint32(i)+40)
if bG==0{goto b
}
r=bG
goto r
H:a1= *_i32(a,uint32(i)+12)
if a1!=0{goto ce
}
cf:cF= *_i32(a,uint32(i)+16)
if cF!=3{goto b
}
a2= *_i32(a,uint32(i)+20)
if a2!=0{goto cg
}
ch:a3= *_i32(a,uint32(i)+24)
if a3==0{goto b
}
Fn36136(m,a3)
a=m.M
r=a3
goto r
E:K= *_i32(a,uint32(i)+48)
if K==0{goto b
}
bF= *_i32(a,uint32(K))
if bF==0{r=K
goto r
}
Fn38023(m,bF)
a=m.M
r=K
goto r
J:aZ= *_i32(a,uint32(i)+12)
if aZ!=0{goto ci
}
cj:bD= *_i32(a,uint32(i)+16)
if bD==0{goto b
}
J=bD
ck:bE= *_i32(a,uint32(J)+16)
a0= *_i32(a,uint32(J)+12)
if a0!=0{goto cl
}
cm:Fn38023(m,J)
a=m.M
if bE!=0{J=bE
goto ck
}
goto b
D:cE= *_i32(a,uint32(i)+48)
if cE==0{goto b
}
aY= *_i32(a,uint32(i)+12)
if aY==0{goto b
}
if aY!=i+24{r=aY
goto r
}
goto b
ci:Fn36136(m,aZ)
a=m.M
Fn38023(m,aZ)
a=m.M
goto cj
cl:Fn36136(m,a0)
a=m.M
Fn38023(m,a0)
a=m.M
goto cm
ce:Fn36136(m,a1)
a=m.M
Fn38023(m,a1)
a=m.M
goto cf
cg:Fn36136(m,a2)
a=m.M
Fn38023(m,a2)
a=m.M
goto ch
cc:Fn36136(m,a5)
a=m.M
Fn38023(m,a5)
a=m.M
goto cd
}
func Fn36672(m*base.Module,l0 int32)int32{a:=m.M
var bl,u,b,an,ao,O,c,P,l,ap,Q,aq,ar,v,w,as int32
var at,bm,x,au,av,aw,R,d,S,n,ax,T,ay,az,y,z int32
var aA,aB,bn,aC,aD,U,e,V,o,aE,W,aF,aG,A,B,aH int32
var aI,bo,aJ,aK,X,f,Y,p,aL,Z,aM,aN,C,D,aO,aP int32
var bp,aQ,aR,aa,g,ab,q,aS,ac,aT,aU,E,F,aV,aW,bq int32
var aX,aY,ad,h,ae,r,aZ,af,a0,a1,G,H,a2,a3,br,a4 int32
var a5,ag,i,ah,s,a6,ai,a7,a8,I,J,a9,ba,bs,bb,bc int32
var aj,j,ak,t,bd,al,be,bf,K,L,bg,bh,bt,k,bi,bj int32
var am,bk,bu,N int32
bl=m.G0
u=bl-16
m.G0=u
if l0==0{goto n
}
b=l0+32
an=9607861
ao=int32(*_u8(a,uint32(b)))
if ao==0{goto o
}
O=l0+33
c=an
P=6
l=ao
p:ap=int32(*_u8(a,uint32(c)))
if l!=ap{v=c
w=l
goto a
}
if ap==0{v=c
w=l
goto a
}
if P==0{v=c
w=l
goto a
}
Q=1
aq=c+Q
ar=int32(*_u8(a,uint32(O)))
if ar!=0{O=O+Q
c=aq
P=P-Q
l=ar
goto p
}
v=aq
w=0
a:as=v
at=w
q:bm=int32(*_u8(a,uint32(as)))
if at-bm==0{goto r
}
av=9607930
aw=int32(*_u8(a,uint32(b)))
if aw==0{goto s
}
R=l0+33
d=av
S=6
n=aw
t:ax=int32(*_u8(a,uint32(d)))
if n!=ax{y=d
z=n
goto b
}
if ax==0{y=d
z=n
goto b
}
if S==0{y=d
z=n
goto b
}
T=1
ay=d+T
az=int32(*_u8(a,uint32(R)))
if az!=0{R=R+T
d=ay
S=S-T
n=az
goto t
}
y=ay
z=0
b:aA=y
aB=z
u:bn=int32(*_u8(a,uint32(aA)))
if aB-bn==0{goto l
}
aC=9608862
aD=int32(*_u8(a,uint32(b)))
if aD==0{goto v
}
U=l0+33
e=aC
V=6
o=aD
w:aE=int32(*_u8(a,uint32(e)))
if o!=aE{A=e
B=o
goto c
}
if aE==0{A=e
B=o
goto c
}
if V==0{A=e
B=o
goto c
}
W=1
aF=e+W
aG=int32(*_u8(a,uint32(U)))
if aG!=0{U=U+W
e=aF
V=V-W
o=aG
goto w
}
A=aF
B=0
c:aH=A
aI=B
x:bo=int32(*_u8(a,uint32(aH)))
if aI-bo==0{goto l
}
aJ=9608878
aK=int32(*_u8(a,uint32(b)))
if aK==0{goto y
}
X=l0+33
f=aJ
Y=6
p=aK
z:aL=int32(*_u8(a,uint32(f)))
if p!=aL{C=f
D=p
goto d
}
if aL==0{C=f
D=p
goto d
}
if Y==0{C=f
D=p
goto d
}
Z=1
aM=f+Z
aN=int32(*_u8(a,uint32(X)))
if aN!=0{X=X+Z
f=aM
Y=Y-Z
p=aN
goto z
}
C=aM
D=0
d:aO=C
aP=D
A:bp=int32(*_u8(a,uint32(aO)))
if aP-bp!=0{goto B
}
l:k=l0+39
e:bi=int32(*_u8(a,uint32(k)))
if bi==0{goto f
}
bj=bi
am=k+1
C:if 9<uint32((bj-48)&255){goto f
}
bk=int32(*_u8(a,uint32(am)))
if bk!=0{bj=bk
am=am+1
goto C
}
N=k
g:m.G0=u+16
return N
n:N=9844351
goto g
f: *_i32(a,uint32(u))=b
Fn36630(m,l0+100,8623894,u)
a=m.M
bu=m.ExcPending
if bu!=0{goto D
}
N=9844351
goto g
o:as=an
at=0
goto q
r:x=l0+40
E:au=int32(*_u8(a,uint32(x-1)))
if au==0{goto f
}
if au==32{k=x
goto e
}
x=x+1
goto E
B:aQ=9608792
aR=int32(*_u8(a,uint32(b)))
if aR==0{goto F
}
aa=l0+33
g=aQ
ab=5
q=aR
G:aS=int32(*_u8(a,uint32(g)))
if q!=aS{E=g
F=q
goto h
}
if aS==0{E=g
F=q
goto h
}
if ab==0{E=g
F=q
goto h
}
ac=1
aT=g+ac
aU=int32(*_u8(a,uint32(aa)))
if aU!=0{aa=aa+ac
g=aT
ab=ab-ac
q=aU
goto G
}
E=aT
F=0
h:aV=E
aW=F
H:bq=int32(*_u8(a,uint32(aV)))
if aW-bq!=0{goto I
}
J:k=l0+38
goto e
s:aA=av
aB=0
goto u
v:aH=aC
aI=0
goto x
y:aO=aJ
aP=0
goto A
K:a4=9608845
a5=int32(*_u8(a,uint32(b)))
if a5==0{goto L
}
ag=l0+33
i=a4
ah=4
s=a5
M:a6=int32(*_u8(a,uint32(i)))
if s!=a6{I=i
J=s
goto i
}
if a6==0{I=i
J=s
goto i
}
if ah==0{I=i
J=s
goto i
}
ai=1
a7=i+ai
a8=int32(*_u8(a,uint32(ag)))
if a8!=0{ag=ag+ai
i=a7
ah=ah-ai
s=a8
goto M
}
I=a7
J=0
i:a9=I
ba=J
N:bs=int32(*_u8(a,uint32(a9)))
if ba-bs==0{goto m
}
bb=9607759
bc=int32(*_u8(a,uint32(b)))
if bc==0{goto O
}
aj=l0+33
j=bb
ak=4
t=bc
P:bd=int32(*_u8(a,uint32(j)))
if t!=bd{K=j
L=t
goto j
}
if bd==0{K=j
L=t
goto j
}
if ak==0{K=j
L=t
goto j
}
al=1
be=j+al
bf=int32(*_u8(a,uint32(aj)))
if bf!=0{aj=aj+al
j=be
ak=ak-al
t=bf
goto P
}
K=be
L=0
j:bg=K
bh=L
Q:bt=int32(*_u8(a,uint32(bg)))
if bh-bt==0{goto m
}
N=9844351
goto g
F:aV=aQ
aW=0
goto H
I:aX=9609231
aY=int32(*_u8(a,uint32(b)))
if aY==0{goto R
}
ad=l0+33
h=aX
ae=5
r=aY
S:aZ=int32(*_u8(a,uint32(h)))
if r!=aZ{G=h
H=r
goto k
}
if aZ==0{G=h
H=r
goto k
}
if ae==0{G=h
H=r
goto k
}
af=1
a0=h+af
a1=int32(*_u8(a,uint32(ad)))
if a1!=0{ad=ad+af
h=a0
ae=ae-af
r=a1
goto S
}
G=a0
H=0
k:a2=G
a3=H
T:br=int32(*_u8(a,uint32(a2)))
if a3-br!=0{goto K
}
goto J
R:a2=aX
a3=0
goto T
m:k=l0+37
goto e
L:a9=a4
ba=0
goto N
O:bg=bb
bh=0
goto Q
D:return 0
}
func Fn36866(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,y,b,c,l,n,g,d,z,o,p,A,B,h,q,r int32
var C,D,E,s,i,t,e,u,v,F,G,j,w,x,H,I int32
var J,K,f int32
k=l0
if l1!=1{goto e
}
e= *_i32(a,uint32(l2))
u= *_i32(a,uint32(l2)+8)
if u==0{f=e
goto c
}
if uint32(e)<uint32(u){f=e
goto c
}
v= *_i32(a,uint32(l2)+12)
if v==0{goto f
}
G=int32(*_u8(a,uint32(l2)+20))
if G!=0{goto a
}
j= *_i32(a,uint32(l2)+4)
if e==j{goto a
}
w=e-j
x=Fn37951(m,j,1,w,v)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
I= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=x+I
if w==x{goto a
}
J=1
*_u8(a,uint32(l2)+20)=uint8(J)
a:K= *_i32(a,uint32(l2)+4)
f=K
c: *_i32(a,uint32(l2))=f+1
*_u8(a,uint32(f))=uint8(k)
return
e:if 0<l1{goto g
}
h:return
g:y= *_i32(a,uint32(l2))
b=l1
c=y
i:l= *_i32(a,uint32(l2)+8)
if l!=0{goto j
}
g=b
k:if uint32(g)<uint32(b){goto l
}
d=b
m:if d!=0{goto n
}
o:z= *_i32(a,uint32(l2))
o=z+d
*_i32(a,uint32(l2))=o
i=b-d
t=o
p:if 0<i{b=i
c=t
goto i
}
goto h
q:p= *_i32(a,uint32(l2)+12)
if p==0{goto r
}
B=int32(*_u8(a,uint32(l2)+20))
if B!=0{goto b
}
h= *_i32(a,uint32(l2)+4)
if c==h{goto b
}
q=c-h
r=Fn37951(m,h,1,q,p)
a=m.M
C=m.ExcPending
if C!=0{goto d
}
D= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=r+D
if r==q{goto b
}
E=1
*_u8(a,uint32(l2)+20)=uint8(E)
b:s= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2))=s
i=b
t=s
goto p
j:n=l-c
if n<=0{goto q
}
g=n
goto k
l:d=g
goto m
n:base.MemoryFill(m,c,k,d)
goto o
r:A= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=A+b
return
d:return
f:F= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=F+1
return
}
func Fn36960(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,r,b,d,j,k,l,f,s,B,C,D,E,F,G,H int32
var I,J,K,t,u,L,N,O,g,P,h,Q,c,i,R,S int32
var v,T,U,w,V,W,X,x,Y,Z,aa,n,o,ab,ac,ad int32
var ae,af,ag,ah,y,z,A,ai,p int32
var e int64
q=0
r=m.G0
b=r+ -64
m.G0=b
*_i32(a,uint32(b)+60)=q
e=0
*_i64(a,uint32(b)+52)=e
*_i64(a,uint32(b)+44)=e
*_i64(a,uint32(b)+36)=e
*_i64(a,uint32(b)+28)=e
*_i64(a,uint32(b)+20)=e
*_i64(a,uint32(b)+12)=e
d=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(b)+24)=d
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(b)+8)=d
j=Fn38022(m,d)
a=m.M
*_i32(a,uint32(b)+36)=j
k=Fn38022(m,d)
a=m.M
*_i32(a,uint32(b)+20)=k
l=Fn38022(m,d)
a=m.M
*_i32(a,uint32(b)+4)=l
if j==q{goto a
}
if k==0{goto a
}
if l==0{goto a
}
f=Fn38022(m,d)
a=m.M
if f==0{goto a
}
s=Fn36957(m,r+-60,l0,l3)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if s!=0{goto e
}
F= *_i32(a,uint32(b)+44)
G= *_i32(a,uint32(b)+48)
H= *_i32(a,uint32(b)+56)
I= *_i32(a,uint32(b)+20)
J= *_i32(a,uint32(b)+24)
K= *_i32(a,uint32(b)+8)
t=0
u=Fn36959(m,F,G,H,l1,l2,I,J,f,K,t,t,l3)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
N= *_i32(a,uint32(b)+36)
Fn38023(m,N)
a=m.M
O= *_i32(a,uint32(b)+20)
Fn38023(m,O)
a=m.M
if u==0{goto f
}
A=u
g:Fn38023(m,f)
a=m.M
ai= *_i32(a,uint32(b)+4)
Fn38023(m,ai)
a=m.M
p=A
c:m.G0=b- -64
return p
a:Fn38023(m,j)
a=m.M
Fn38023(m,k)
a=m.M
Fn38023(m,l)
a=m.M
p= -22
goto c
b:return 0
e:C= *_i32(a,uint32(b)+36)
Fn38023(m,C)
a=m.M
D= *_i32(a,uint32(b)+20)
Fn38023(m,D)
a=m.M
E= *_i32(a,uint32(b)+4)
Fn38023(m,E)
a=m.M
Fn38023(m,f)
a=m.M
p=s
goto c
f:g=0
P= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(b)+8)
Q=m.G0
c=Q-16
*_i32(a,uint32(c)+12)=f
*_i32(a,uint32(c)+8)=P
*_u8(a,uint32(c)+7)=uint8(g)
if h==g{goto d
}
if h!=1{goto h
}
o=g
i:ab=int32(*_u8(a,uint32(c)+7))
ac= *_i32(a,uint32(c)+8)
ad=int32(*_u8(a,uint32(ac+o)))
ae= *_i32(a,uint32(c)+12)
af=int32(*_u8(a,uint32(ae+o)))
ag=ab|(ad^af)
*_u8(a,uint32(c)+7)=uint8(ag)
d:ah=int32(*_u8(a,uint32(c)+7))
y=1
if int32(uint32(ah-y)>>31)-y!=0{goto j
}
z=g
k:A=z
goto g
h:i=g
l:R=int32(*_u8(a,uint32(c)+7))
S= *_i32(a,uint32(c)+8)
v=S+i
T=int32(*_u8(a,uint32(v)))
U= *_i32(a,uint32(c)+12)
w=U+i
V=int32(*_u8(a,uint32(w)))
W=R|(T^V)
*_u8(a,uint32(c)+7)=uint8(W)
X=int32(*_u8(a,uint32(c)+7))
x=1
Y=int32(*_u8(a,uint32(v+x)))
Z=int32(*_u8(a,uint32(w+x)))
aa=X|(Y^Z)
*_u8(a,uint32(c)+7)=uint8(aa)
n=i+2
if h&-2!=n{i=n
goto l
}
if h&1==0{goto d
}
o=n
goto i
j:z= -35
goto k
}
func Fn37149(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,t,u,v,w,d,l,x,n,o,y,p,z,q,f,g int32
var A,B,C,c,D,E,F,b,r,s,G,H,I,h,i,J int32
var j,K int32
var e int64
k=0
t=m.G0
u=m.G4
if t-u<65536{goto d
}
v=m.G0
m.G0=v-32
if l0==0{h=k
goto b
}
if l1==0{h=k
goto b
}
w= *_i32(a,uint32(l1)+4)
if w!=1{h=k
goto b
}
d= *_i32(a,uint32(l1)+52)
if d==0{goto e
}
n= *_i32(a,uint32(d)+68)
if n==0{goto f
}
p= *_i32(a,uint32(d)+100)
if p==0{goto g
}
q=l1
h:f= *_i32(a,uint32(l0)+236)
g= *_i32(a,uint32(f)+8)
if g!=0{goto i
}
C= *(*int32)(unsafe.Add(a,_consts[111]))
c=m.T0[C].(func(*base.Module,int32)int32)(m,48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if c==0{goto j
}
e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
*_i32(a,uint32(c)+40)=l0
E= *_i32(a,uint32(d)+100)
F= *_i32(a,uint32(d)+68)
b=c
r=F
s=E
k: *_i32(a,uint32(b)+20)=s
*_i32(a,uint32(b)+12)=r
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b)+24)=q
G= *_i32(a,uint32(d)+76)
*_i32(a,uint32(b)+16)=G
H=Fn37148(m,l0,b,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+8)=1
*_i32(a,uint32(b)+28)=H
h=b
b:j=h
c:K=m.G0
m.G0=K+32
return j
d:base.Wasm_trap_unreachable()
for{}
j:i=0
Fn37099(m,i,i,i,9768538,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j=0
goto c
e:l=0
Fn37099(m,l0,l,l1,9814965,l)
a=m.M
x=m.ExcPending
if x==0{j=0
goto c
}
a:return 0
f:o=0
Fn37099(m,l0,o,l1,9815556,o)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=0
goto c
g:z= *_i32(a,uint32(l1)+12)
q=z
goto h
i:A= *_i32(a,uint32(g))
*_i32(a,uint32(f)+8)=A
*_i32(a,uint32(g))=0
B= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=B-1
b=g
r=n
s=p
goto k
}
func Fn37558(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var w,j,x,B,y,C,c,k,d,l,n,o,p,D,f,E int32
var g,Q,R,q,z,h,S,T,F,b,G,i,A,e,U,V int32
var H,I,r,s,J,K,L,N,O,t,u,v,P,W,X int32
w=0
j=l5+l6<<3
x=j+4
if l4==w{t=l8
u=j
v=x
goto a
}
B=l1-l3
if uint32(l7)<=uint32(B){t=l8
u=j
v=x
goto a
}
y=l3
C=l4
c=l8
k=l9
d=B
l=j
n=x
o=w
p=w
d:if uint32(l6)<uint32(d){goto e
}
D=0
f:f=l5+(l6-d+D)<<3
E=l2-d
if uint32(p)<uint32(o){goto g
}
g=o
h:Q=int32(*_u8(a,uint32(E+g)))
R=int32(*_u8(a,uint32(l2+g)))
if Q!=R{i=c
A=k
e=g
goto b
}
q=g+1
if uint32(q)<uint32(l0){goto i
}
z=q
j:if uint32(l0)<=uint32(q){b=z
goto c
}
h=q
k:S=int32(*_u8(a,uint32(h+(l2-d))))
T=int32(*_u8(a,uint32(l2+h)))
if S==T{goto l
}
b=h
c:if uint32(b)<=uint32(k){i=c
A=k
e=b
goto b
}
*_i32(a,uint32(c))=b
*_i32(a,uint32(c)+4)=d-1
G=c+8
if l0==b{goto m
}
i=G
A=b
e=b
b:U=int32(*_u8(a,uint32(e+E)))
V=int32(*_u8(a,uint32(l2+e)))
if uint32(U)<uint32(V){goto n
}
*_i32(a,uint32(n))=y
I=f
r=l
s=f
J=o
K=e
o:L=C-1
if L==0{t=i
u=r
v=s
goto a
}
N= *_i32(a,uint32(I))
O=l1-N
if uint32(O)<uint32(l7){y=N
C=L
c=i
k=A
d=O
l=r
n=s
o=J
p=K
goto d
}
t=i
u=r
v=s
a:P=0
*_i32(a,uint32(v))=P
*_i32(a,uint32(u))=P
return t
m:W= *_i32(a,uint32(f))
*_i32(a,uint32(l))=W
X= *_i32(a,uint32(f)+4)
*_i32(a,uint32(n))=X
return G
e:D=l7
goto f
g:g=p
goto h
i:z=l0
goto j
l:F=h+1
if uint32(F)<uint32(l0){h=F
goto k
}
b=z
goto c
n: *_i32(a,uint32(l))=y
H=f+4
I=H
r=H
s=n
J=e
K=p
goto o
}
func Fn37900(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,g,l,n,o,B,p,q,r,h,i,s,t,u int32
var v,c,w,j,x,d,y,z,k,A int32
if l3!=0{goto d
}
b=28255504
e:e= *_i32(a,uint32(b))
if l1==0{goto f
}
if l2==0{k= -2
goto b
}
if e!=0{goto g
}
f=int32(*_u8(a,uint32(l1)))
g=base.I32_extend8_s(f)
if 0<=g{goto h
}
l= *(*int32)(unsafe.Add(a,_consts[56]))
if l!=0{goto i
}
n=28255024
*(*int32)(unsafe.Add(a,_consts[56]))=n
o=n
j:B= *_i32(a,uint32(o))
if B==0{goto k
}
p=f-194
if 50<uint32(p){goto a
}
q= *_i32(a,uint32(p<<2)+uint32(_consts[187]))
r=l2-1
if r==0{A=q
goto c
}
h=l1+1
i=q
s=r
l:t=int32(*_u8(a,uint32(h)))
u=int32(uint32(t)>>3)
if 7<uint32(u-16|(i>>26+u)){goto a
}
v=1
c=s-v
w=i
j=h+v
x=t
m:d=x&255-128|w<<6
if 0<=d{goto n
}
if c==0{A=d
goto c
}
y=1
z=int32(*_i8(a,uint32(j)))
if z< -64{c=c-y
w=d
j=j+y
x=z
goto m
}
a: *(*int32)(unsafe.Add(a,_consts[13]))=25
*_i32(a,uint32(b))=0
k= -1
b:return k
d:b=l3
goto e
c: *_i32(a,uint32(b))=A
return-2
f:if e!=0{goto a
}
return 0
g:h=l1
i=e
s=l2
goto l
h:if l0!=0{goto o
}
p:return base.B2i32(g!=0)
o: *_i32(a,uint32(l0))=f
goto p
i:o=l
goto j
k:if l0==0{k=1
goto b
}
*_i32(a,uint32(l0))=g&57343
return 1
n: *_i32(a,uint32(b))=0
if l0!=0{goto q
}
r:return l2-c
q: *_i32(a,uint32(l0))=d
goto r
}
func Fn37905(m*base.Module,l0 int32){a:=m.M
var b,z,j,k,l,n,e,o,p,q,c,r,g,s,h,t int32
var u,A int32
var v,d,i,f,B,C,D,E,w,x,y,F int64
b= *(*int32)(unsafe.Add(a,_consts[188]))
if b==0{goto b
}
j=3
if b==7{goto c
}
k=1
d:if b==31{goto e
}
l=k
f: *(*int32)(unsafe.Add(a,_consts[190]))=l
n=0
*(*int32)(unsafe.Add(a,_consts[191]))=n
e= *(*int32)(unsafe.Add(a,_consts[189]))
if b<=n{goto a
}
o=b&3
v=base.I64_extend_i32_u(l0)
p=0
if 4<=uint32(b){goto g
}
s=p
w=v
h:h=e+s<<2
x=w
t=o
i:y=x*6364136223846793005+1
F=int64(uint64(y)>>32)
*_u32(a,uint32(h))=uint32(F)
u=t-1
if u!=0{h=h+4
x=y
t=u
goto i
}
a:A= *_i32(a,uint32(e))
*_i32(a,uint32(e))=A|1
return
b:z= *(*int32)(unsafe.Add(a,_consts[189]))
*_i32(a,uint32(z))=l0
return
c:k=j
goto d
e:l=j
goto f
g:q=p
c=e
d=v
j:i=d*-338549647893938671-3767834731638794740
f=32
B=int64(uint64(i)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(B)
C=int64(uint64(d*793875393913628917-4561710125552423657)>>(uint(f)%64))
*_u32(a,uint32(c+8))=uint32(C)
r=4
D=int64(uint64(d*7520897724310334953+6364136223846793006)>>(uint(f)%64))
*_u32(a,uint32(c+r))=uint32(D)
E=int64(uint64(d*6364136223846793005+1)>>(uint(f)%64))
*_u32(a,uint32(c))=uint32(E)
g=q+r
if b&2147483644!=g{q=g
c=c+16
d=i
goto j
}
if o==0{goto a
}
s=g
w=i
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
